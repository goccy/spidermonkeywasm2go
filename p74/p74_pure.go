//go:build !arm64 && !amd64

package p74

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p73"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, eA, c, ai, eB, a6, eC, eD, eE, eF, a7, eG, a8, a9, b9, ba int32
	var eH, aj, bb, eI, ca, eJ, eK, eL, eM, eN, eO, eP, q, eQ, ak, bc int32
	var eR, D, eS, eT, eU, cb, eV, eW, eX, eY, g, J, eZ, al, e0, K int32
	var e1, bd, am, cc, L, e2, N, e3, cd, an, ce, cf, x, be, e4, e5 int32
	var e6, O, cg, ch, e7, e8, e9, ci, cj, ck, cl, cm, cn, P, fa, ao int32
	var fb, Q, fc, bf, ap, co, R, fd, S, fe, cp, aq, cq, cr, y, bg int32
	var ff, fg, fh, T, cs, ct, fi, fj, fk, cu, cv, cw, cx, cy, cz, bh int32
	var fl, fm, fn, fo, U, s, fp, ar, fq, bi, fr, cA, as, cB, fs, V int32
	var l, at, ft, cC, fu, bj, bk, cD, r, fv, cE, cF, cG, bl, cH, fw int32
	var E, fx, fy, fz, cI, fA, fB, bm, cJ, au, bn, fC, cK, fD, h, fE int32
	var t, cL, fF, cM, fG, bo, cN, fH, bp, av, fI, fJ, bq, cO, cP, br int32
	var bs, cQ, cR, cS, bt, cT, cU, cV, fK, fL, cW, aw, fM, ax, fN, cX int32
	var fO, cY, fP, ay, cZ, az, fQ, c0, fR, bu, c1, fS, fT, fU, c2, fV int32
	var fW, fX, c3, c4, fY, W, aA, fZ, aB, c5, X, bv, c6, n, Y, bw int32
	var Z, f0, o, f1, f2, aC, aD, f3, f4, aE, f5, c7, c8, f6, c9, da int32
	var db, f7, dc, f8, aF, aG, dd, de, df, aH, aa, dg, dh, di, dj, dk int32
	var aI, aJ, f9, dl, bx, ga, gb, dm, gc, gd, by, ge, F, gf, gg, bz int32
	var dn, gh, gi, bA, bB, gj, gk, do, gl, bC, bD, gm, dp, dq, dr, ds int32
	var aK, gn, gp, dt, bE, du, gq, dv, gr, u, gs, gt, gu, gv, gw, gx int32
	var aL, d, dw, gy, gz, ab, gA, aM, gB, dx, gC, dy, bF, bG, G, gD int32
	var gE, gF, gG, gH, gI, gJ, dz, dA, gK, gL, dB, bH, gM, ac, gN, aN int32
	var gO, z, A, gP, bI, bJ, gQ, gR, gS, aO, gT, ad, gU, aP, gV, dC int32
	var gW, dD, bK, bL, H, gX, gY, gZ, g0, g1, g2, g3, dE, dF, g4, g5 int32
	var dG, bM, g6, ae, g7, aQ, g8, B, C, g9, bN, bO, ha, hb, hc, e int32
	var bP, bQ, hd, he, aR, hf, dH, hg, dI, hh, aS, hi, dJ, hj, dK, dL int32
	var hk, i, hl, dM, hm, f, hn, bR, af, ho, hp, hq, dN, dO, dP, aT int32
	var dQ, bS, dR, dS, dT, bT, bU, hr, dU, hs, ht, hu, hv, aU, hw, v int32
	var dV, w, dW, dX, dY, bV, hx, hy, hz, dZ, bW, d0, hA, bX, hB, hC int32
	var hD, aV, d1, d2, d3, hE, hF, hG, hH, d4, hI, hJ, hK, d5, hL, d6 int32
	var bY, k, bZ, d7, j, hM, aW, hN, aX, hO, b0, hP, hQ, hR, d8, d9 int32
	var b1, b2, hS, ea, hT, aY, eb, ec, ed, hU, hV, hW, hX, b3, hY, hZ int32
	var ee, I, ef, h0, aZ, eg, h1, h2, p, b4, eh, ei, ag, b5, a0, h3 int32
	var b6, h4, h5, h6, h7, a1, h8, h9, ej, ek, el, ia, ib, b7, em, ic int32
	var id, en, eo, ie, ig, ih, ii, ep, ij, ik, eq, il, im, in, io, a2 int32
	var er, es, ip, et, iq, b8, ir, is, it, iu, iv, eu, iw, ix, iy, a3 int32
	var iz, iA, iB, iC int32
	var ev, ew, a4, iD, ah, iE, iF, iG, ex, iH, ey, ez int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eI, eR, e0, fb, fq, fJ, fN, fS, f5, f6, gi, gl, gn, gB, gD, gE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gF, gG, gH, gI, gJ, gK, gL, gN, gV, gX, gY, gZ, g0, g1, g2, g3
	_, _, _, _, _, _, _ = g4, g5, g7, hf, hi, hN, h9
	a5 = 0
	eA = m.G0
	c = eA - 160
	m.G0 = c
	ai = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eB
	if ev&-4294967296 == -498216206336 {
		goto z
	}
	a6 = a5
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	if a6 != 0 {
		goto B
	}
	a7 = a5
C:
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(eG+16)))
	if ew&-4294967296 != -532575944704 {
		goto D
	}
	a8 = 0
E:
	a9 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a8
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b9
	if a8 != 0 {
		goto F
	}
	a2 = a5
	er = b9
	es = a9
G:
	*(*int32)(unsafe.Add(a, uint32(es))) = er
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ai
	ip = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ip
	if a2 == 0 {
		goto H
	}
	b8 = c + 152
	if a7 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	iy = Fn6949(m, l0, l1, l2, l4, b8, 0)
	a = m.M
	b = m.StepsLeft
	a3 = iy
c:
	iz = *(*int32)(unsafe.Add(a, uint32(c)+144))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iC
	m.G0 = c + 160
	m.StepsLeft = b
	return a3
z:
	a6 = base.I32_wrap_i64(ev)
	goto A
B:
	eC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	a7 = base.B2i32(eF == 25380976)
	goto C
D:
	a8 = base.I32_wrap_i64(ew)
	goto E
F:
	ba = c + 96
	eH = m.G0
	aj = eH - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	bb = Fn1103(m, l0, c+116)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bb
	if bb == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	eI = Fn40(m, ba, bb)
	a = m.M
	b = m.StepsLeft
K:
	m.StepsLeft = b - 1
	Fn159(m, aj+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + 16
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if a4&-4294967296 != -498216206336 {
		ah = a4
		goto j
	}
	ca = base.I32_wrap_i64(a4)
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if eL != 25377344 {
		ah = a4
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ca+48)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+36))
	iD = *(*int64)(unsafe.Add(a, uint32(eN+16)))
	ah = iD
j:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ah
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eO
	if ah&-4294967296 == -489626271744 {
		goto L
	}
M:
	g = c + 96
	J = 8579115
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	al = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	e0 = base.B2i32(al < 0)
	if al < 0 {
		goto N
	}
	K = g
O:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al < 0 {
		goto P
	}
	bd = al
Q:
	m.StepsLeft = b - 1
	am = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	if uint32(am) < uint32(bd) {
		goto R
	}
	cc = bd
S:
	L = K + cc
	e2 = m.G0
	N = e2 - 16
	m.G0 = N
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+15)) = uint8(e3)
	cd = N + 4
	an = J + am
	if J == an {
		goto d
	}
	ce = an - J
	if L-K < ce {
		goto d
	}
	cf = 1
	x = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce+K-cf == x {
		goto d
	}
	be = x - 1
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(an-cf))))
	m.StepsLeft = b - 1
	e6 = Fn174(m, e4, e5)
	a = m.M
	b = m.StepsLeft
	if e6 == 0 {
		x = be
		goto k
	}
	O = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = O + an
	if J != cg-1 {
		goto U
	}
	ci = x + O - 1
	cj = x
V:
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(cd))) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.G0 = N + 16
	cl = ck - K
	if ck == L {
		goto W
	}
	cm = cl
X:
	if am != 0 {
		goto Y
	}
	cn = cl
Z:
	if cn == 0 {
		goto l
	}
	P = 8579114
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	fb = base.B2i32(ao < 0)
	if ao < 0 {
		goto aa
	}
	Q = g
ab:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ao < 0 {
		goto ac
	}
	bf = ao
ad:
	m.StepsLeft = b - 1
	ap = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	if uint32(ap) < uint32(bf) {
		goto ae
	}
	co = bf
af:
	R = Q + co
	fd = m.G0
	S = fd - 16
	m.G0 = S
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+15)) = uint8(fe)
	cp = S + 4
	aq = P + ap
	if P == aq {
		goto e
	}
	cq = aq - P
	if R-Q < cq {
		goto e
	}
	cr = 1
	y = R
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq+Q-cr == y {
		goto e
	}
	bg = y - 1
	ff = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	fg = int32(*(*int8)(unsafe.Add(a, uint32(aq-cr))))
	m.StepsLeft = b - 1
	fh = Fn174(m, ff, fg)
	a = m.M
	b = m.StepsLeft
	if fh == 0 {
		y = bg
		goto m
	}
	T = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = T + aq
	if P != cs-1 {
		goto ah
	}
	cu = y + T - 1
	cv = y
ai:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cp))) = cu
	cw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.G0 = S + 16
	cx = cw - Q
	if cw == R {
		goto aj
	}
	cy = cx
ak:
	if ap != 0 {
		goto al
	}
	cz = cx
am:
	if cz == 0 {
		goto l
	}
	bh = c + 48
	fl = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if 0 <= fl {
		goto an
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn618(m, bh, fn, fo)
	a = m.M
	b = m.StepsLeft
n:
	fX = *(*int32)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(fX+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+1208))
	if c4 == 0 {
		goto ao
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c4)))
	W = fY
ap:
	aA = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if aA == 0 {
		goto o
	}
	fZ = m.G0
	aB = fZ - 16
	m.G0 = aB
	c5 = aB + 8
	X = c + 48
	bv = aA + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if c6 == 0 {
		goto aq
	}
	Y = c6
	Z = bv
	n = Y
	bw = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G0
	o = f0 - 32
	m.G0 = o
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	f2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(X)+11)))
	aD = n + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(aD)+11)))
	f5 = base.B2i32(aE < 0)
	if aE < 0 {
		goto ar
	}
	c7 = aE
as:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = c7
	if aE < 0 {
		goto at
	}
	c8 = aD
au:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = c8
	f6 = base.B2i32(aC < 0)
	if aC < 0 {
		goto av
	}
	c9 = aC
aw:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c9
	if aC < 0 {
		goto ax
	}
	da = X
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = da
	iH = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = iH
	db = o + 16
	f7 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = o + 8
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	aF = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if uint32(aF) < uint32(aG) {
		goto az
	}
	dd = aG
aA:
	m.StepsLeft = b - 1
	de = Fn1011(m, f7, f8, dd)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		aH = de
		goto q
	}
	if aF == aG {
		aH = 0
		goto q
	}
	if uint32(aG) < uint32(aF) {
		goto aB
	}
	df = 1
aC:
	aH = df
q:
	m.G0 = o + 32
	aa = 0
	dg = base.I32_extend8_s(base.B2i32(aa < aH) - base.B2i32(aH < aa))
	dh = base.B2i32(aa < dg) - base.B2i32(dg < aa)
	if dh < aa {
		goto aD
	}
	if dh == 0 {
		aI = n
		aJ = bw
		goto f
	}
	dj = n + 4
	dk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dk != 0 {
		Y = dk
		Z = dj
		n = Y
		bw = Z
		goto p
	}
	aI = n
	aJ = dj
f:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c5))) = aI
	f9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.G0 = aB + 16
	if dl != 0 {
		goto aE
	}
	bx = aA + 4
aF:
	ga = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if bx == ga+4 {
		goto o
	}
	m.StepsLeft = b - 1
	gb = Fn110(m, l0, X, bx+28, c3)
	a = m.M
	b = m.StepsLeft
	en = gb
aG:
	eo = c + 48
	ie = int32(*(*int8)(unsafe.Add(a, uint32(eo)+11)))
	if ie < 0 {
		goto aH
	}
aI:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	ep = c + 80
	ij = int32(*(*int8)(unsafe.Add(a, uint32(ep)+11)))
	if ij < 0 {
		goto aJ
	}
aK:
	eq = c + 96
	il = int32(*(*int8)(unsafe.Add(a, uint32(eq)+11)))
	if il < 0 {
		goto aL
	}
aM:
	in = *(*int32)(unsafe.Add(a, uint32(c)+108))
	io = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a2 = en
	er = io
	es = in
	goto G
J:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = a9
	*(*uint32)(unsafe.Add(a, uint32(c)+152)) = uint32(ah)
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eP
	q = c + 132
	eQ = m.G0
	ak = eQ - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	bc = Fn1103(m, l0, c+152)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bc
	if bc == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	eR = Fn40(m, q, bc)
	a = m.M
	b = m.StepsLeft
aO:
	m.StepsLeft = b - 1
	Fn159(m, ak+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + 16
	D = c + 80
	eS = int32(*(*int8)(unsafe.Add(a, uint32(D)+11)))
	if eS < 0 {
		goto aP
	}
aQ:
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = eU
	iE = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(D))) = iE
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cb)
	eV = int32(*(*int8)(unsafe.Add(a, uint32(q)+11)))
	if eV < 0 {
		goto aR
	}
aS:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	goto M
aN:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto aO
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	goto aQ
aR:
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
	goto aS
l:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	s = c + 80
	fp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(s)+11)))
	fq = base.B2i32(ar < U)
	if ar < U {
		goto aT
	}
	bi = ar
aU:
	if bi == 0 {
		V = -1
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if ar < U {
		goto aV
	}
	cA = s
aW:
	as = bi
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		V = -1
		goto r
	}
	cB = as - 1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(as+(cA-1)))))
	if fs != 47 {
		as = cB
		goto aX
	}
	V = cB
r:
	if V != -1 {
		goto aY
	}
aZ:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bm
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 132
	cJ = c + 120
	m.StepsLeft = b - 1
	Fn151(m, cJ, c+144)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn151(m, cJ, c+96)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ex
	au = bm
	bn = U
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	fD = base.I32_div_s(fC-cK, int32(12))
	if uint32(au) < uint32(fD) {
		goto a1
	}
	fP = m.G0
	ay = fP - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c + 132
	cZ = ay + 12
	az = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if fQ != 0 {
		goto a2
	}
a3:
	m.G0 = ay + 16
	c2 = c + 144
	fV = int32(*(*int8)(unsafe.Add(a, uint32(c2)+11)))
	if fV < 0 {
		goto a4
	}
a5:
	goto n
N:
	K = eZ
	goto O
P:
	bd = e1
	goto Q
R:
	cc = am
	goto S
d:
	ci = L
	cj = L
	goto V
U:
	ch = 2
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(x+O-ch))))
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(cg-ch))))
	m.StepsLeft = b - 1
	e9 = Fn174(m, e7, e8)
	a = m.M
	b = m.StepsLeft
	if e9 != 0 {
		O = O - 1
		goto T
	}
	x = be
	goto k
W:
	cm = -1
	goto X
Y:
	cn = cm
	goto Z
aa:
	Q = fa
	goto ab
ac:
	bf = fc
	goto ad
ae:
	co = ap
	goto af
e:
	cu = R
	cv = R
	goto ai
ah:
	ct = 2
	fi = int32(*(*int8)(unsafe.Add(a, uint32(y+T-ct))))
	fj = int32(*(*int8)(unsafe.Add(a, uint32(cs-ct))))
	m.StepsLeft = b - 1
	fk = Fn174(m, fi, fj)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		T = T - 1
		goto ag
	}
	y = bg
	goto m
aj:
	cy = -1
	goto ak
al:
	cz = cy
	goto am
an:
	fm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fm
	iF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = iF
	goto n
aT:
	bi = fp
	goto aU
aV:
	cA = fr
	goto aW
aY:
	l = c + 132
	at = 0
	ft = m.G0
	cC = ft - 16
	m.G0 = cC
	fu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(s)+11)))
	if bj < at {
		goto a6
	}
	bk = bj
a7:
	if uint32(at) <= uint32(bk) {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn115(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	E = c + 144
	fx = int32(*(*int8)(unsafe.Add(a, uint32(E)+11)))
	if fx < 0 {
		goto ba
	}
bb:
	fz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fz
	iG = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(E))) = iG
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cI)
	fA = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if fA < 0 {
		goto bc
	}
bd:
	goto aZ
be:
	m.G0 = cC + 16
	goto a9
bf:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bk = fu
	goto a7
a8:
	cD = bk - at
	if uint32(cD) < uint32(V) {
		goto bg
	}
	r = V
bh:
	if 2147483639 <= uint32(r) {
		goto bf
	}
	fv = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(r) <= 10 {
		goto bi
	}
	cE = 2147483640
	cF = r & cE
	m.StepsLeft = b - 1
	cG = Fn909(m, cF+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cF - cE
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	bl = cG
bj:
	if r != 0 {
		goto bk
	}
bl:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+r))) = uint8(fw)
	goto be
bg:
	r = cD
	goto bh
bi:
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(r)
	bl = l
	goto bj
bk:
	if bj < 0 {
		goto bm
	}
	cH = s
bn:
	base.MemoryCopy(m, bl, cH+at, r)
	goto bl
bm:
	cH = fv
	goto bn
ba:
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn1062(m, fy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	goto bb
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
	goto bd
a1:
	h = c + 48
	if au != 0 {
		goto bo
	}
	cW = cK
bp:
	aw = cW + bn
	fM = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw)+11)))
	fN = base.B2i32(ax < 0)
	if ax < 0 {
		goto bq
	}
	cX = aw
br:
	fO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax < 0 {
		goto bs
	}
	cY = ax
bt:
	m.StepsLeft = b - 1
	Fn614(m, h, cX, cY)
	a = m.M
	b = m.StepsLeft
	au = au + 1
	bn = bn + 12
	goto a0
bo:
	fE = 47
	t = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if 0 <= t {
		goto bu
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = fG & 2147483647
	cN = bo - 1
	if cM != cN {
		goto bv
	}
	if 2147483639 <= uint32(bo) {
		goto bw
	}
	bp = bo
	av = cN
bx:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fJ = base.B2i32(t < 0)
	if t < 0 {
		goto by
	}
	bq = 10
bz:
	cO = bq << 1
	if uint32(cO) < uint32(bp) {
		goto bA
	}
	cP = cO
bB:
	if 1073741811 < uint32(bq) {
		goto bC
	}
	br = cP&2147483640 + 8
bD:
	m.StepsLeft = b - 1
	bs = Fn909(m, br)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if av != 0 {
		goto bE
	}
bF:
	if t < 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = br | -2147483648
	cS = bs
	bt = av
bI:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bt + 1
	cT = cS
	cU = bt
bJ:
	cV = cT + cU
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(cV)+1)) = uint8(fK)
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(fE)
	fL = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cW = fL
	goto bp
bw:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cL = 10
	if t == cL {
		bp = 11
		av = cL
		goto bx
	}
	fF = (t + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(fF)
	cT = h
	cU = t
	goto bJ
bv:
	fH = *(*int32)(unsafe.Add(a, uint32(h)))
	cS = fH
	bt = cM
	goto bI
by:
	bq = fI&2147483647 - 1
	goto bz
bA:
	cP = bp
	goto bB
bC:
	br = 2147483640
	goto bD
bE:
	if t < 0 {
		goto bK
	}
	cR = h
bL:
	base.MemoryCopy(m, bs, cR, av)
	goto bF
bK:
	cR = cQ
	goto bL
bG:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto bH
bq:
	cX = fM
	goto br
bs:
	cY = fO
	goto bt
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(az)))
	fR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bu = fR
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 == bu {
		*(*int32)(unsafe.Add(a, uint32(az)+4)) = c0
		fT = *(*int32)(unsafe.Add(a, uint32(cZ)))
		fU = *(*int32)(unsafe.Add(a, uint32(fT)))
		m.StepsLeft = b - 1
		Fn1062(m, fU)
		a = m.M
		b = m.StepsLeft
		goto a3
	}
	c1 = bu - 12
	m.StepsLeft = b - 1
	fS = Fn610(m, c1)
	a = m.M
	b = m.StepsLeft
	bu = c1
	goto bM
a4:
	fW = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.StepsLeft = b - 1
	Fn1062(m, fW)
	a = m.M
	b = m.StepsLeft
	goto a5
o:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm
	gc = base.AtomicLoad32_8u(m, int32(25937060), dm)
	if gc&1 != 0 {
		goto g
	}
	gd = 25937060
	by = 0
	ge = m.G0
	F = ge - 32
	m.G0 = F
	gf = base.AtomicLoad32_8u(m, gd, by)
	if gf == by {
		goto bN
	}
	do = by
bO:
	m.G0 = F + 32
	if do == 0 {
		goto g
	}
	gl = 25937048
	bC = 12
	m.StepsLeft = b - 1
	bD = Fn909(m, 16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = -2147483632
	*(*int32)(unsafe.Add(a, _consts[1])) = bC
	*(*int32)(unsafe.Add(a, _consts[2])) = bD
	base.MemoryCopy(m, bD, int32(8637764), bC)
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+bC))) = uint8(gm)
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, _consts[3]))
	if dp == 0 {
		goto bP
	}
	dr = dp
bQ:
	ds = *(*int32)(unsafe.Add(a, _consts[4]))
	if ds == 32 {
		goto bR
	}
	dt = dr
	bE = ds
bS:
	*(*int32)(unsafe.Add(a, _consts[4])) = bE + 1
	du = dt + bE<<2
	*(*int32)(unsafe.Add(a, uint32(du+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(du+4))) = 18
bT:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	gq = 25937060
	dv = 0
	gr = m.G0
	u = gr - 48
	m.G0 = u
	gs = 1
	base.AtomicStore32_8(m, gq, dv, gs)
	m.StepsLeft = b - 1
	gt = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gt == dv {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, u+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	W = 0
	goto ap
aq:
	aI = bv
	aJ = bv
	goto f
ar:
	c7 = f4
	goto as
at:
	c8 = f3
	goto au
av:
	c9 = f2
	goto aw
ax:
	da = f1
	goto ay
az:
	dd = aF
	goto aA
aB:
	df = -1
	goto aC
aD:
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if di != 0 {
		Y = di
		Z = n
		n = Y
		bw = Z
		goto p
	}
	aI = n
	aJ = n
	goto f
aE:
	bx = dl
	goto aF
g:
	aL = c + 48
	d = c + 144
	dw = 8627932
	m.StepsLeft = b - 1
	gy = Fn1018(m, dw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, d, dw, gy)
	a = m.M
	b = m.StepsLeft
	gz = m.G0
	ab = gz - 16
	m.G0 = ab
	gA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aL)+11)))
	gB = base.B2i32(aM < 0)
	if aM < 0 {
		goto bV
	}
	dx = aM
bW:
	gC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM < 0 {
		goto bX
	}
	dy = aL
bY:
	bF = dy
	bG = dx
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG != 0 {
		goto b0
	}
	m.G0 = ab + 16
	bH = 8628022
	gM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	gN = base.B2i32(ac < 0)
	if ac < 0 {
		goto b1
	}
	aN = 10
b2:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac < 0 {
		goto b3
	}
	z = ac
b4:
	m.StepsLeft = b - 1
	A = Fn1018(m, bH)
	a = m.M
	b = m.StepsLeft
	if uint32(aN-z) < uint32(A) {
		goto b5
	}
	if A != 0 {
		goto b6
	}
s:
	aO = c + 80
	gT = m.G0
	ad = gT - 16
	m.G0 = ad
	gU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(aO)+11)))
	gV = base.B2i32(aP < 0)
	if aP < 0 {
		goto b7
	}
	dC = aP
b8:
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP < 0 {
		goto b9
	}
	dD = aO
ca:
	bK = dD
	bL = dC
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL != 0 {
		goto cc
	}
	m.G0 = ad + 16
	bM = 8539783
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	g7 = base.B2i32(ae < 0)
	if ae < 0 {
		goto cd
	}
	aQ = 10
ce:
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ae < 0 {
		goto cf
	}
	B = ae
cg:
	m.StepsLeft = b - 1
	C = Fn1018(m, bM)
	a = m.M
	b = m.StepsLeft
	if uint32(aQ-B) < uint32(C) {
		goto ch
	}
	if C != 0 {
		goto ci
	}
t:
	e = c + 132
	bP = 4096
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	bQ = Fn10869(m, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bP + bQ
	m.StepsLeft = b - 1
	Fn157(m, e, bP)
	a = m.M
	b = m.StepsLeft
	hd = 25937048
	he = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = int32(*(*int8)(unsafe.Add(a, _consts[5])))
	hf = base.B2i32(aR < 0)
	if aR < 0 {
		goto cj
	}
	dH = hd
ck:
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	if aR < 0 {
		goto cl
	}
	dI = aR
cm:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	hi = base.B2i32(aS < 0)
	if aS < 0 {
		goto cn
	}
	dJ = d
co:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aS < 0 {
		goto cp
	}
	dK = aS
cq:
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	i = m.Env.Go_host_call(m, dH, dI, dJ, dK, int64(0), dL, hk-dL)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(hl-dM) < uint32(i) {
		goto cr
	}
	if i == 0 {
		goto u
	}
	aU = dM
cs:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if hw == 82 {
		goto ct
	}
	v = c + 120
	dV = 1
	w = i - dV
	if uint32(w) < 2147483639 {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(F))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, F+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	gg = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gg != 0 {
		goto cw
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if bz&2 != 0 {
		goto cx
	}
	bB = bz
cy:
	if bB != 1 {
		goto cz
	}
cA:
	m.StepsLeft = b - 1
	gk = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gk != 0 {
		goto cv
	}
	do = base.B2i32(bB != 1)
	goto bO
cx:
	dn = bz
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = dn | 4
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(gh)
	m.StepsLeft = b - 1
	gi = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if bA&2 != 0 {
		dn = bA
		goto cB
	}
	bB = bA
	goto cy
cz:
	gj = 2
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(gj)
	goto cA
bP:
	dq = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = dq
	dr = dq
	goto bQ
bR:
	m.StepsLeft = b - 1
	aK = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto bT
	}
	gn = 25948588
	gp = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aK))) = gp
	*(*int32)(unsafe.Add(a, _consts[3])) = aK
	dt = aK
	bE = 0
	goto bS
cC:
	*(*int32)(unsafe.Add(a, uint32(u))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, u+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	gv = 1
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(gv)
	m.StepsLeft = b - 1
	gw = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto cD
	}
	if gu&4 != 0 {
		goto cE
	}
cF:
	m.G0 = u + 48
	goto g
cE:
	m.StepsLeft = b - 1
	gx = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto cC
	}
	goto cF
bV:
	dx = gA
	goto bW
bX:
	dy = gC
	goto bY
b0:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	switch G - 8 {
	case 0:
		goto cG
	case 1:
		goto cH
	case 2:
		goto cI
	case 3:
		goto v
	case 4:
		goto cJ
	case 5:
		goto cK
	default:
	}
	if G != 92 {
		goto cL
	}
	m.StepsLeft = b - 1
	gE = Fn612(m, d, 8539786)
	a = m.M
	b = m.StepsLeft
a:
	dB = 1
	bF = bF + dB
	bG = bG - dB
	goto bZ
v:
	if uint32(G) <= 31 {
		goto cM
	}
	m.StepsLeft = b - 1
	Fn615(m, d, base.I32_extend8_s(G))
	a = m.M
	b = m.StepsLeft
	goto a
cJ:
	m.StepsLeft = b - 1
	gJ = Fn612(m, d, 8498136)
	a = m.M
	b = m.StepsLeft
	goto a
cG:
	m.StepsLeft = b - 1
	gI = Fn612(m, d, 8535695)
	a = m.M
	b = m.StepsLeft
	goto a
cH:
	m.StepsLeft = b - 1
	gH = Fn612(m, d, 8430647)
	a = m.M
	b = m.StepsLeft
	goto a
cK:
	m.StepsLeft = b - 1
	gG = Fn612(m, d, 8465210)
	a = m.M
	b = m.StepsLeft
	goto a
cI:
	m.StepsLeft = b - 1
	gF = Fn612(m, d, 8477507)
	a = m.M
	b = m.StepsLeft
	goto a
cL:
	if G != 34 {
		goto v
	}
	m.StepsLeft = b - 1
	gD = Fn612(m, d, 8627929)
	a = m.M
	b = m.StepsLeft
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(ab))) = G
	dz = 8
	dA = ab + dz
	m.StepsLeft = b - 1
	gK = Fn991(m, dA, dz, 8401501, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gL = Fn612(m, d, dA)
	a = m.M
	b = m.StepsLeft
	goto a
b1:
	aN = gM&2147483647 - 1
	goto b2
b3:
	z = gO
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn613(m, d, aN, A+z-aN, z, z, A, bH)
	a = m.M
	b = m.StepsLeft
	goto s
b6:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac < 0 {
		goto cN
	}
	bI = d
cO:
	if A != 0 {
		goto cP
	}
cQ:
	bJ = A + z
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if gQ < 0 {
		goto cR
	}
	gR = bJ & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(gR)
cS:
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ+bI))) = uint8(gS)
	goto s
cN:
	bI = gP
	goto cO
cP:
	base.MemoryCopy(m, bI+z, bH, A)
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bJ
	goto cS
b7:
	dC = gU
	goto b8
b9:
	dD = gW
	goto ca
cc:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	switch H - 8 {
	case 0:
		goto cT
	case 1:
		goto cU
	case 2:
		goto cV
	case 3:
		goto w
	case 4:
		goto cW
	case 5:
		goto cX
	default:
	}
	if H != 92 {
		goto cY
	}
	m.StepsLeft = b - 1
	gY = Fn612(m, d, 8539786)
	a = m.M
	b = m.StepsLeft
b:
	dG = 1
	bK = bK + dG
	bL = bL - dG
	goto cb
w:
	if uint32(H) <= 31 {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn615(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	goto b
cW:
	m.StepsLeft = b - 1
	g3 = Fn612(m, d, 8498136)
	a = m.M
	b = m.StepsLeft
	goto b
cT:
	m.StepsLeft = b - 1
	g2 = Fn612(m, d, 8535695)
	a = m.M
	b = m.StepsLeft
	goto b
cU:
	m.StepsLeft = b - 1
	g1 = Fn612(m, d, 8430647)
	a = m.M
	b = m.StepsLeft
	goto b
cX:
	m.StepsLeft = b - 1
	g0 = Fn612(m, d, 8465210)
	a = m.M
	b = m.StepsLeft
	goto b
cV:
	m.StepsLeft = b - 1
	gZ = Fn612(m, d, 8477507)
	a = m.M
	b = m.StepsLeft
	goto b
cY:
	if H != 34 {
		goto w
	}
	m.StepsLeft = b - 1
	gX = Fn612(m, d, 8627929)
	a = m.M
	b = m.StepsLeft
	goto b
cZ:
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	dE = 8
	dF = ad + dE
	m.StepsLeft = b - 1
	g4 = Fn991(m, dF, dE, 8401501, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g5 = Fn612(m, d, dF)
	a = m.M
	b = m.StepsLeft
	goto b
cd:
	aQ = g6&2147483647 - 1
	goto ce
cf:
	B = g8
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn613(m, d, aQ, C+B-aQ, B, B, C, bM)
	a = m.M
	b = m.StepsLeft
	goto t
ci:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae < 0 {
		goto c0
	}
	bN = d
c1:
	if C != 0 {
		goto c2
	}
c3:
	bO = C + B
	ha = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ha < 0 {
		goto c4
	}
	hb = bO & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(hb)
c5:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+bN))) = uint8(hc)
	goto t
c0:
	bN = g9
	goto c1
c2:
	base.MemoryCopy(m, bN+B, bM, C)
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bO
	goto c5
h:
	em = c + 32
	ic = int32(*(*int8)(unsafe.Add(a, uint32(em)+11)))
	if ic < 0 {
		goto c6
	}
c7:
	en = b7
	goto aG
ct:
	k = c + 32
	bZ = 1
	d7 = aU + bZ
	j = i - bZ
	hM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	hN = base.B2i32(aW < 0)
	if aW < 0 {
		goto c8
	}
	aX = 10
c9:
	if uint32(j) <= uint32(aX) {
		goto da
	}
	if uint32(j) < 2147483639 {
		goto db
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hD = m.G0
	aV = hD - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = e
	d1 = aV + 12
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 != 0 {
		goto dc
	}
dd:
	m.G0 = aV + 16
	hG = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if hG < 0 {
		goto de
	}
df:
	d4 = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < hI {
		b7 = d4
		goto h
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hK = int32(*(*int8)(unsafe.Add(a, uint32(c)+59)))
	if hK < 0 {
		goto dg
	}
	d5 = c + 48
dh:
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	hL = m.G0
	d6 = 16
	bY = hL - d6
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = c
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8452365, 3, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = bY + d6
	b7 = d4
	goto h
cj:
	dH = he
	goto ck
cl:
	dI = hg
	goto cm
cn:
	dJ = hh
	goto co
cp:
	dK = hj
	goto cq
cr:
	hm = m.G0
	f = hm - 16
	m.G0 = f
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	af = hn - bR
	if uint32(af) < uint32(i) {
		goto di
	}
	if uint32(af) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i + bR
i:
	m.G0 = f + 16
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	m.Env.Go_host_result(m, hu)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = hv
	goto cs
di:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(i) <= uint32(ho-bR) {
		goto dj
	}
	if i < 0 {
		goto dk
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	dN = hp - hq
	dO = dN << 1
	if uint32(i) < uint32(dO) {
		goto dl
	}
	dP = i
dm:
	if 1073741823 <= uint32(dN) {
		goto dn
	}
	aT = dP
do:
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ey
	*(*int64)(unsafe.Add(a, uint32(f))) = ey
	if aT != 0 {
		goto dp
	}
	bS = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT + bS
	dR = af + bS
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dR
	dS = i - af
	dT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = dS
	bU = dT
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dS + dT
	m.StepsLeft = b - 1
	Fn158(m, e, f)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
	goto i
dj:
	m.StepsLeft = b - 1
	Fn157(m, e, i-af)
	a = m.M
	b = m.StepsLeft
	goto i
dk:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	dP = dO
	goto dm
dn:
	aT = 2147483647
	goto do
dp:
	m.StepsLeft = b - 1
	dQ = Fn10869(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	bS = dQ
	goto dq
ds:
	hr = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(hr)
	dU = 1
	bT = bT - dU
	bU = bU + dU
	goto dr
dt:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+120))
	hz = int32(*(*int8)(unsafe.Add(a, uint32(c)+131)))
	if hz < 0 {
		goto du
	}
	dZ = v
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dZ
	bW = 16
	d0 = c + bW
	hA = m.G0
	bX = hA - bW
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = d0
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8452465, 3, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = bX + bW
	hB = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if hB < 0 {
		goto dw
	}
dx:
	goto u
cu:
	if uint32(w) <= 10 {
		goto dy
	}
	dW = 2147483640
	dX = w & dW
	m.StepsLeft = b - 1
	dY = Fn909(m, dX+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dX - dW
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	bV = dY
dz:
	if w != 0 {
		goto dA
	}
dB:
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(bV+w))) = uint8(hx)
	goto dt
dy:
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(w)
	bV = v
	goto dz
dA:
	base.MemoryCopy(m, bV, aU+dV, w)
	goto dB
du:
	dZ = hy
	goto dv
dw:
	hC = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn1062(m, hC)
	a = m.M
	b = m.StepsLeft
	goto dx
dc:
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d3
	hE = *(*int32)(unsafe.Add(a, uint32(d1)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	m.StepsLeft = b - 1
	Fn1062(m, hF)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	hH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, hH)
	a = m.M
	b = m.StepsLeft
	goto df
dg:
	d5 = hJ
	goto dh
dC:
	hT = m.G0
	aY = hT - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = e
	eb = aY + 12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed != 0 {
		goto dD
	}
dE:
	m.G0 = aY + 16
	hW = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if hW < 0 {
		goto dF
	}
dG:
	b3 = c + 48
	m.StepsLeft = b - 1
	Fn108(m, W, b3, k)
	a = m.M
	b = m.StepsLeft
	hY = *(*int32)(unsafe.Add(a, uint32(W)+48))
	hZ = m.G0
	ee = 16
	I = hZ - ee
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b3
	ef = I + 8
	h0 = m.G0
	aZ = h0 - ee
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = hY
	eg = I + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	h2 = m.G0
	p = h2 - 32
	m.G0 = p
	b4 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	m.StepsLeft = b - 1
	Fn170(m, p+24, b4, h1)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei != 0 {
		goto dH
	}
	ag = p + 12
	m.StepsLeft = b - 1
	b5 = Fn10869(m, 48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(ag))) = b5
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = a0
	h3 = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.StepsLeft = b - 1
	b6 = Fn44(m, b5+16, h3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+28)) = a0
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(b6)+20)) = ez
	*(*int64)(unsafe.Add(a, uint32(b6)+12)) = ez
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+8)) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	h6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn171(m, b4, h5, eh, h6)
	a = m.M
	b = m.StepsLeft
	h7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0
	if a1 != 0 {
		goto dI
	}
dJ:
	ej = h7
	ek = 1
dK:
	*(*uint8)(unsafe.Add(a, uint32(ef)+4)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(ef))) = ej
	m.G0 = p + 32
	el = 16
	m.G0 = aZ + el
	ia = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + el
	m.StepsLeft = b - 1
	ib = Fn110(m, l0, b3, ia+28, c3)
	a = m.M
	b = m.StepsLeft
	b7 = ib
	goto h
x:
	goto dC
c8:
	aX = hM&2147483647 - bZ
	goto c9
da:
	hO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW < 0 {
		goto dL
	}
	b0 = k
dM:
	if j != 0 {
		goto dN
	}
dO:
	hP = int32(*(*int8)(unsafe.Add(a, uint32(k)+11)))
	if hP < 0 {
		goto dP
	}
	hQ = j & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(hQ)
dQ:
	hR = 0
	*(*uint8)(unsafe.Add(a, uint32(j+b0))) = uint8(hR)
	goto x
dL:
	b0 = hO
	goto dM
dN:
	base.MemoryCopy(m, b0, d7, j)
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	goto dQ
db:
	d8 = aX << 1
	if uint32(d8) < uint32(j) {
		goto dR
	}
	d9 = d8
dS:
	if 1073741811 < uint32(aX) {
		goto dT
	}
	b1 = d9&2147483640 + 8
dU:
	m.StepsLeft = b - 1
	b2 = Fn909(m, b1)
	a = m.M
	b = m.StepsLeft
	hS = *(*int32)(unsafe.Add(a, uint32(k)))
	if j != 0 {
		goto dV
	}
dW:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(j+b2))) = uint8(ea)
	if aW < ea {
		goto dX
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b1 | -2147483648
	goto x
dR:
	d9 = j
	goto dS
dT:
	b1 = 2147483640
	goto dU
dV:
	base.MemoryCopy(m, b2, d7, j)
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn1062(m, hS)
	a = m.M
	b = m.StepsLeft
	goto dY
dD:
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ed
	hU = *(*int32)(unsafe.Add(a, uint32(eb)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.StepsLeft = b - 1
	Fn1062(m, hV)
	a = m.M
	b = m.StepsLeft
	goto dE
dF:
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, hX)
	a = m.M
	b = m.StepsLeft
	goto dG
dH:
	ej = ei
	ek = 0
	goto dK
dI:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+16)+4)))
	if h8 == 1 {
		goto dZ
	}
	if a1 == 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
d0:
	goto dJ
dZ:
	m.StepsLeft = b - 1
	h9 = Fn128(m, a1+16)
	a = m.M
	b = m.StepsLeft
	goto d1
c6:
	id = *(*int32)(unsafe.Add(a, uint32(em)))
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
	goto c7
aH:
	ig = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.StepsLeft = b - 1
	Fn1062(m, ig)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	ik = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	Fn1062(m, ik)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	im = *(*int32)(unsafe.Add(a, uint32(eq)))
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
	goto aM
H:
	et = 0
	if a7 == et {
		a3 = et
		goto c
	}
	m.StepsLeft = b - 1
	iq = Fn6953(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	a3 = iq
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 52
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ir
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(a2) | -498216206336
	m.StepsLeft = b - 1
	is = Fn6959(m, l0, b8, c+72)
	a = m.M
	b = m.StepsLeft
	if is != 0 {
		goto d2
	}
y:
	m.StepsLeft = b - 1
	iu = Fn6953(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	eu = iu
d3:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	a3 = eu
	goto c
d4:
	m.StepsLeft = b - 1
	iv = Fn6949(m, l0, l1, l2, l4, b8, 1)
	a = m.M
	b = m.StepsLeft
	eu = iv
	goto d3
d2:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(1 < it) == 0 {
		goto d4
	}
	goto y
	goto y
}
func Fn337(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, E, o, ai, aj, ak, al, am, an, ao, ap, F, aq, G, t, H int32
	var I, J, q, ar, bI, e, bJ, as, at, f, g, K, au, av, aw, ax int32
	var ay, u, az, aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, aK, v int32
	var aL, aM, bK, h, bL, aN, aO, i, j, aP, aQ, w, aR, aS, aT, aU int32
	var aV, aW, aX, aY, N, aZ, O, P, Q, R, S, r, a0, a1, bM, k int32
	var bN, a2, a3, l, n, a4, c, T, d, s, a5, a6, a7, U, a8, x int32
	var bO, bP, p, V, a9, ba, bb, bc int32
	var bd, W, y, X, be, bf, Y, bg, Z, aa, bh, bi, bj, bk, bl, ab int64
	var bm, ac, z, bQ, bn, bR, bo, bp, bq, br, bs, bt, bu, ad, bv, ae int64
	var A, bw, bx, by, bz, bA, af, bB, ag, B, ah, bC, bS, bD, bE int64
	var bF, C, D, bT, bG float64
	_, _, _ = bJ, bL, bN
	bH = m.G0
	E = bH - 16
	m.G0 = E
	bd = -784362951979
	if l1 <= bd {
		goto n
	}
	W = l1
o:
	if 784360204356 <= W {
		goto p
	}
	y = W
q:
	bF = base.F64_convert_i64_s(y + 1373427)
	C = base.F64_div(bF, float64(365.24682220597794))
	X = base.I64_reinterpret_f64(C)
	be = int64(uint64(X) >> 52)
	bf = be & 2047
	if 1074 < uint64(bf) {
		D = C
		goto e
	}
	if uint64(bf) < 1023 {
		goto r
	}
	Y = int64(base.Ui64(int64(-1)) >> (uint(be+13) % 64))
s:
	if Y&X == 0 {
		D = C
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = base.F64_add(C, float64(1.329227995784916e+36))
	D = base.F64_reinterpret_i64((Y ^ -1) & X)
e:
	m.StepsLeft = b - 1
	bT = Fn578(m, bF, float64(365.24682220597794))
	a = m.M
	b = m.StepsLeft
	if base.F64_lt(bT, float64(0)) != 0 {
		goto t
	}
	bG = D
u:
	bg = base.I64_trunc_sat_f64_s(bG) + 1
	if bg <= -2147483648 {
		goto v
	}
	Z = bg
w:
	if 2147483647 <= Z {
		goto x
	}
	aa = Z
y:
	bh = aa*235 - 234
	bi = 19
	bj = base.I64_div_s(bh, bi)
	bk = 63
	bl = ((bh-bj*bi)>>(uint(bk)%64)+bj)*765433 + 31524
	ab = 181440
	bm = base.I64_div_s(bl, ab)
	ac = bl - bm*ab
	z = ac>>(uint(bk)%64)&ab + ac
	o = base.I32_wrap_i64(aa)
	ai = 19
	aj = base.I32_rem_s(o, ai)
	ak = aj>>31&ai + aj
	if uint32(ak) <= 18 {
		goto z
	}
A:
	G = 45360
	t = 1
	H = 22091
	I = 71280
	J = 90335
	q = 151691
f:
	ar = 7
	bI = base.B2i32(174959 < z)
	if 174959 < z {
		f = ar
		g = 0
		goto a
	}
	e = base.I32_wrap_i64(z)
	if e < H {
		f = ar
		g = 0
		goto a
	}
	if uint32(e) < uint32(G) {
		goto B
	}
	if uint32(e) < uint32(I) {
		goto C
	}
	if uint32(e) < uint32(J) {
		goto D
	}
	if uint64(z) < 123120 {
		goto E
	}
	bJ = base.B2i32(uint32(e) < uint32(q))
	if uint32(e) < uint32(q) {
		goto F
	}
	as = 13
G:
	if uint32(e) < uint32(q) {
		goto H
	}
	at = 6
I:
	f = as
	g = at
a:
	if t != 0 {
		goto J
	}
	K = g
K:
	au = K << 3
	bQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	if t != 0 {
		goto L
	}
	bn = 354
M:
	bR = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	bo = base.I64_extend_i32_u(bI) + (ac>>63 + bm)
	bp = bR + bo*7 - 1373429
	if bQ+bn+bp <= y {
		goto N
	}
	av = 0
O:
	if y < bp {
		goto P
	}
	aw = av
Q:
	switch aw & 255 {
	case 0:
		ah = bo
		c = K
		T = o
		goto g
	case 1:
		goto R
	default:
	}
	ax = 1
	ay = o + ax
	if ay < o {
		goto S
	}
	u = ay
T:
	bq = base.I64_extend_i32_s(u)*235 - 234
	br = 19
	bs = base.I64_div_s(bq, br)
	bt = 63
	bu = ((bq-bs*br)>>(uint(bt)%64)+bs)*765433 + 31524
	ad = 181440
	bv = base.I64_div_s(bu, ad)
	ae = bu - bv*ad
	A = ae>>(uint(bt)%64)&ad + ae
	az = 19
	aA = base.I32_rem_s(u, az)
	aB = aA>>31&az + aA
	if uint32(aB) <= 18 {
		goto U
	}
V:
	aG = 45360
	aH = ax
	aI = 22091
	aJ = 71280
	aK = 90335
	v = 151691
W:
	aL = 7
	aM = 0
	bK = base.B2i32(174959 < A)
	if 174959 < A {
		i = aL
		j = aM
		goto b
	}
	h = base.I32_wrap_i64(A)
	if h < aI {
		i = aL
		j = aM
		goto b
	}
	if uint32(h) < uint32(aG) {
		goto X
	}
	if uint32(h) < uint32(aJ) {
		goto Y
	}
	if uint32(h) < uint32(aK) {
		goto Z
	}
	if uint64(A) < 123120 {
		goto aa
	}
	bL = base.B2i32(uint32(h) < uint32(v))
	if uint32(h) < uint32(v) {
		goto ab
	}
	aN = 13
ac:
	if uint32(h) < uint32(v) {
		goto ad
	}
	aO = 6
ae:
	i = aN
	j = aO
b:
	if aH != 0 {
		goto af
	}
	aP = j
ag:
	ah = base.I64_extend_i32_u(bK) + (ae>>63 + bv)
	c = aP
	T = u
g:
	bC = 65535
	bS = *(*int64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[9])))
	bD = bS + (l1 + ah*-7) + 1373430
	if uint64(bC) <= uint64(bD) {
		goto ah
	}
	bE = bD
ai:
	d = 1
	s = base.I32_wrap_i64(bE)
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < 7 {
		U = d
		goto h
	}
	a5 = 255
	a6 = d & a5
	a7 = 6
	switch (base.B2i32(uint32(a7) < uint32(a6)) - base.B2i32(uint32(a6) < uint32(a7))) & a5 {
	case 0:
		p = 30
		goto d
	case 1:
		goto ak
	default:
	}
	U = d
h:
	a8 = 30
	x = U & 255
	if 12 < uint32(x) {
		p = a8
		goto d
	}
	if int32(1)<<(uint(x)%32)&5456 == 0 {
		goto al
	}
	p = 29
d:
	V = 255
	a9 = p & V
	if base.B2i32(uint32(s&65535) <= uint32(V))&base.B2i32(uint32(s&V) <= uint32(a9)) != 0 {
		bb = s
		bc = d
		goto am
	}
	if uint32(d&255) < 13 {
		d = d + 1
		s = s - a9
		goto aj
	}
	if 6 < uint32(c) {
		goto an
	}
	ba = 12
ao:
	bb = 29
	bc = ba
am:
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = E + 16
	m.StepsLeft = b
	return
n:
	W = bd
	goto o
p:
	y = 784360204356
	goto q
r:
	Y = 9223372036854775807
	goto s
t:
	bG = base.F64_add(D, float64(-1))
	goto u
v:
	Z = -2147483648
	goto w
x:
	aa = 2147483647
	goto y
i:
	G = aq
	t = ap
	H = al
	I = an
	J = ao
	q = 139524
	goto f
ap:
	aq = 45360
	goto i
z:
	al = 9924
	am = 42709
	an = 61764
	ao = 113604
	ap = 0
	F = int32(1) << (uint(ak) % 32)
	if F&37394 != 0 {
		G = am
		t = ap
		H = al
		I = an
		J = ao
		q = 130008
		goto f
	}
	if F&74788 != 0 {
		goto ap
	}
	if F&262272 != 0 {
		aq = am
		goto i
	}
	goto A
B:
	f = 8
	g = 1
	goto a
C:
	f = 9
	g = 2
	goto a
D:
	f = 10
	g = 3
	goto a
E:
	f = 11
	g = 4
	goto a
F:
	as = 12
	goto G
H:
	at = 5
	goto I
R:
	aQ = o - 1
	if o <= aQ {
		goto aq
	}
	w = aQ
ar:
	bw = base.I64_extend_i32_s(w)*235 - 234
	bx = 19
	by = base.I64_div_s(bw, bx)
	bz = 63
	bA = ((bw-by*bx)>>(uint(bz)%64)+by)*765433 + 31524
	af = 181440
	bB = base.I64_div_s(bA, af)
	ag = bA - bB*af
	B = ag>>(uint(bz)%64)&af + ag
	aR = 19
	aS = base.I32_rem_s(w, aR)
	aT = aS>>31&aR + aS
	if uint32(aT) <= 18 {
		goto as
	}
at:
	O = 45360
	P = 1
	Q = 22091
	R = 71280
	S = 90335
	r = 151691
j:
	a0 = 7
	a1 = 0
	bM = base.B2i32(174959 < B)
	if 174959 < B {
		l = a1
		n = a0
		goto c
	}
	k = base.I32_wrap_i64(B)
	if k < Q {
		l = a1
		n = a0
		goto c
	}
	if uint32(k) < uint32(O) {
		goto au
	}
	if uint32(k) < uint32(R) {
		goto av
	}
	if uint32(k) < uint32(S) {
		goto aw
	}
	if uint64(B) < 123120 {
		goto ax
	}
	bN = base.B2i32(uint32(k) < uint32(r))
	if uint32(k) < uint32(r) {
		goto ay
	}
	a2 = 13
az:
	if uint32(k) < uint32(r) {
		goto aA
	}
	a3 = 6
aB:
	l = a3
	n = a2
c:
	if P != 0 {
		goto aC
	}
	a4 = l
aD:
	ah = base.I64_extend_i32_u(bM) + (ag>>63 + bB)
	c = a4
	T = w
	goto g
J:
	K = f
	goto K
L:
	bn = 384
	goto M
N:
	av = -1
	goto O
P:
	aw = 1
	goto Q
S:
	u = 2147483647
	goto T
k:
	aG = aE
	aH = 0
	aI = 9924
	aJ = 61764
	aK = 113604
	v = aF
	goto W
l:
	aE = aD
	aF = 139524
	goto k
aE:
	aD = 45360
	goto l
U:
	aC = 42709
	L = int32(1) << (uint(aB) % 32)
	if L&37394 != 0 {
		aE = aC
		aF = 130008
		goto k
	}
	if L&74788 != 0 {
		goto aE
	}
	if L&262272 != 0 {
		aD = aC
		goto l
	}
	goto V
X:
	i = 8
	j = 1
	goto b
Y:
	i = 9
	j = 2
	goto b
Z:
	i = 10
	j = 3
	goto b
aa:
	i = 11
	j = 4
	goto b
ab:
	aN = 12
	goto ac
ad:
	aO = 5
	goto ae
af:
	aP = i
	goto ag
aq:
	w = -2147483648
	goto ar
m:
	O = aZ
	P = aY
	Q = aU
	R = aW
	S = aX
	r = 139524
	goto j
aF:
	aZ = 45360
	goto m
as:
	aU = 9924
	aV = 42709
	aW = 61764
	aX = 113604
	aY = 0
	N = int32(1) << (uint(aT) % 32)
	if N&37394 != 0 {
		O = aV
		P = aY
		Q = aU
		R = aW
		S = aX
		r = 130008
		goto j
	}
	if N&74788 != 0 {
		goto aF
	}
	if N&262272 != 0 {
		aZ = aV
		goto m
	}
	goto at
au:
	l = 1
	n = 8
	goto c
av:
	l = 2
	n = 9
	goto c
aw:
	l = 3
	n = 10
	goto c
ax:
	l = 4
	n = 11
	goto c
ay:
	a2 = 12
	goto az
aA:
	a3 = 5
	goto aB
aC:
	a4 = n
	goto aD
ah:
	bE = bC
	goto ai
ak:
	U = d - 1
	goto h
aG:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	p = bP
	goto d
al:
	if x == 2 {
		goto aG
	}
	if x != 3 {
		p = a8
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	p = bO
	goto d
an:
	ba = 13
	goto ao
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bY, c, bZ, q, aw, ax, x, ay, az, aA, P, aB, aC, aD, b0 int32
	var aE, aF, aG, aH, Q, R, S, b1, aI, aJ, aK, aL, b2, h, k, f int32
	var j, e, r, b3, s, b4, t, b5, y, b6, z, aM, A, T, aN, aO int32
	var B, U, b7, V, C, W, X, g, b8, Y, b9, ca, Z, aP, aQ, aR int32
	var aS, aT, cb, cc, aU, aV, cd, aW, aa, aX, aY, aZ, a0, a1, ce, cf int32
	var a2, a3, l, a4, cg, ch, ci, a5, a6, cj, u, ck, a7, a8, a9, d int32
	var ab, ba, bb, bc, D, bd, be, ac, cl, cm, bf, ad, bg, ae, af, bh int32
	var bi, cn, ag, v, ah, bj, E, bk, bl, ai, co, bm, cp, cq, cr, F int32
	var cs, G, H, bn, ct, aj, cu, cv, bo, cw, bp, bq, br, bs, bt, I int32
	var bu, bv, bw, bx, ak, by, bz, al, bA, am, an, bB, cx, bC, bD, cy int32
	var ao, bE, bF, bG, cz, bH, bI, bJ, bK, bL, J, bM, bN, bO, bP, ap int32
	var bQ, bR, aq, bS, ar, as, bT, cA, bU, n, o, p, bV, cB, i int32
	var bW, K, cC, cD, cE, at, au, cF, cG, L, w, cH, cI, N, O, bX int64
	_ = b7
	av = 0
	bY = m.G0
	c = bY - 16
	m.G0 = c
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bZ == av {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = -2
	ax = l1 * -1640531527
	if uint32(ax) <= 1 {
		goto n
	}
	x = ax & aw
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	az = int32(uint32(x) >> (uint(ay) % 32))
	aA = az << 2
	P = *(*int32)(unsafe.Add(a, uint32(q+aA)))
	if P == 0 {
		goto d
	}
	aB = 32 - ay
	if q != 0 {
		goto p
	}
	aC = 0
q:
	aD = q + aC<<2
	if x == P&-2 {
		goto r
	}
s:
	aE = -1
	aF = int32(int64(aE<<(uint(aB)%32)) ^ int64(aE))
	aG = aF & (az + 1)
	aH = *(*int32)(unsafe.Add(a, uint32(q+aG<<2)))
	if aH == 0 {
		goto d
	}
	Q = aH
	R = 2
	S = aG
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == Q&-2 {
		goto u
	}
v:
	aI = (R + S) & aF
	aJ = *(*int32)(unsafe.Add(a, uint32(q+aI<<2)))
	if aJ != 0 {
		Q = aJ
		R = R + 1
		S = aI
		goto t
	}
d:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = h + 88
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(k)+532))
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(j) < uint32(e) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
n:
	x = aw
	goto o
p:
	aC = int32(1) << (uint(aB) % 32)
	goto q
e:
	aL = 1
	if uint32(aL) < uint32(aK) {
		i = aL
		goto a
	}
	goto d
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(aD+aA)))
	if b0 == l1 {
		aK = P
		goto e
	}
	goto s
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(aD+S<<2)))
	if b1 == l1 {
		aK = Q
		goto e
	}
	goto v
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+616))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if b2 == 0 {
		goto x
	}
	if uint32(Y) <= uint32(g) {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+92)))
	aW = *(*int32)(unsafe.Add(a, uint32(cd+g<<2)))
	m.StepsLeft = b - 1
	aa = Fn3281(m, h+24, g, f, aW, f-aW, h+1040)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto y
	}
	a0 = 1073741823
	if uint32(aa-a0) < 3221225472 {
		l = a0
		goto b
	}
	a1 = 1073741823
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	a2 = cf + aa
	if uint32(a1) <= uint32(a2) {
		goto z
	}
	a3 = a2
A:
	l = a3
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a4 == cg {
		goto B
	}
	a5 = a4
C:
	a6 = l0 + 48
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	u = cj + a5*28
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	*(*int64)(unsafe.Add(a, uint32(u)+9)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = g + b8
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ck + a7
	a8 = -2
	a9 = l1 * -1640531527
	if uint32(a9) <= uint32(a7) {
		goto D
	}
	d = a9 & a8
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ab == 0 {
		goto F
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ba = base.I32_wrap_i64(K) & 255
	bb = int32(uint32(d) >> (uint(ba) % 32))
	bc = 2
	D = ab + bb<<(uint(bc)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	bd = 32 - ba
	be = D + int32(1)<<(uint(bd)%32)<<(uint(bc)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == 0 {
		goto G
	}
	if ac&-2 != d {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(be)))
	if cl != l1 {
		goto h
	}
	cD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	N = cD
	O = K
i:
	G = base.I32_wrap_i64(int64(uint64(N) >> 32))
	H = base.I32_wrap_i64(N)
	if H != 0 {
		goto H
	}
I:
	aj = 0
	if d == aj {
		i = aj
		goto a
	}
	if H == 0 {
		bX = O
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if cu != 1 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cv - bo
	n = H
	o = G
	p = d | bo
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	bV = 1
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cB + bV
	i = bV
	goto a
K:
	m.StepsLeft = b - 1
	Fn10874(m, B, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn10874(m, y, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, t, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn10874(m, s, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(r+j<<2)))
	if uint32(b3) <= uint32(f) {
		goto O
	}
	z = 0
P:
	aM = e - 2
	if uint32(aM) <= uint32(z) {
		goto Q
	}
	A = z
	T = aM
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 1
	aO = int32(uint32(T-A)>>(uint(aN)%32)) + A
	B = aO + aN
	if uint32(e) <= uint32(B) {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+B<<2)))
	b7 = base.B2i32(uint32(f) < uint32(U))
	if uint32(f) < uint32(U) {
		goto S
	}
	V = T
T:
	if uint32(f) < uint32(U) {
		goto U
	}
	C = B
V:
	if uint32(C) < uint32(V) {
		A = C
		T = V
		goto R
	}
	W = C
W:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = W
	X = W
k:
	g = X
	goto f
O:
	s = j + 1
	if uint32(e) <= uint32(s) {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+s<<2)))
	if uint32(f) < uint32(b4) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = s
	t = j + 2
	if uint32(e) <= uint32(t) {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+t<<2)))
	if uint32(f) < uint32(b5) {
		X = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = t
	y = j + 3
	if uint32(e) <= uint32(y) {
		goto L
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+y<<2)))
	if uint32(f) < uint32(b6) {
		X = t
		goto k
	}
	z = y
	goto P
X:
	g = j
	goto f
Q:
	W = z
	goto W
S:
	V = aO
	goto T
U:
	C = A
	goto V
J:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ao = 32 - base.I32_wrap_i64(O)&255
	if uint32(bD+cy) < uint32(int32(uint32(int32(3)<<(uint(ao)%32))>>2)) {
		n = H
		o = G
		p = d
		goto c
	}
	bE = 2
	bF = int32(1) << (uint(ao) % 32)
	if uint32(bD) < uint32(int32(uint32(bF)>>(uint(bE)%32))) {
		goto Y
	}
	bG = bF
Z:
	m.StepsLeft = b - 1
	cz = Fn1760(m, a6, bG)
	a = m.M
	b = m.StepsLeft
	if cz == 2 {
		i = aj
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bI = 32 - bH
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bK = int32(uint32(d) >> (uint(bH) % 32))
	bL = 2
	J = bJ + bK<<(uint(bL)%32)
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bM) < uint32(bL) {
		goto aa
	}
	bO = -1
	bP = bK
	ap = 1
	bQ = J
	bR = bM
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR | aq
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = int32(int64(bO<<(uint(bI)%32))^int64(bO)) & (bP + ap)
	as = bS + ar<<2
	bT = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(aq) < uint32(bT) {
		bP = ar
		ap = ap + aq
		bQ = as
		bR = bT
		goto ab
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bU = 2
	n = bS + int32(1)<<(uint(32-cA)%32)<<(uint(bU)%32) + ar<<(uint(bU)%32)
	o = as
	p = d
	goto c
j:
	m.StepsLeft = b - 1
	cw = Fn1760(m, a6, int32(1)<<(uint(32-base.I32_wrap_i64(bX)&255)%32))
	a = m.M
	b = m.StepsLeft
	if cw == 2 {
		goto ac
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bq = 32 - bp
	br = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bs = int32(uint32(d) >> (uint(bp) % 32))
	bt = 2
	I = br + bs<<(uint(bt)%32)
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bu) < uint32(bt) {
		goto ad
	}
	bw = -1
	bx = bs
	ak = 1
	by = I
	bz = bu
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz | al
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	am = int32(int64(bw<<(uint(bq)%32))^int64(bw)) & (bx + ak)
	an = bA + am<<2
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(al) < uint32(bB) {
		bx = am
		ak = ak + al
		by = an
		bz = bB
		goto ae
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bC = 2
	n = bA + int32(1)<<(uint(32-cx)%32)<<(uint(bC)%32) + am<<(uint(bC)%32)
	o = an
	p = d
	goto c
F:
	if d == 0 {
		goto af
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bX = cI
	goto j
g:
	cr = m.G0
	F = cr - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	m.StepsLeft = b - 1
	cs = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cs
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32(Y) <= uint32(g) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+g<<2)))
	Z = f - ca
	if g != 0 {
		goto ag
	}
	aS = 1073741823
	if uint32(Z-aS) < 3221225472 {
		l = aS
		goto b
	}
	aT = 1073741823
	cb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+52))
	aU = cc + Z
	if uint32(aT) <= uint32(aU) {
		goto ah
	}
	aV = aU
ai:
	l = aV
	goto b
ag:
	aP = 1073741823
	aQ = Z + 1
	if uint32(aP) <= uint32(aQ) {
		goto aj
	}
	aR = aQ
ak:
	l = aR
	goto b
aj:
	aR = aP
	goto ak
ah:
	aV = aT
	goto ai
y:
	aX = 1073741823
	aY = aa + 1
	if uint32(aX) <= uint32(aY) {
		goto al
	}
	aZ = aY
am:
	l = aZ
	goto b
al:
	aZ = aX
	goto am
z:
	a3 = a1
	goto A
an:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+73)) = uint8(cq)
	i = 0
	goto a
B:
	m.StepsLeft = b - 1
	ch = Fn1745(m, l0+80, 1)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto an
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a5 = ci
	goto C
D:
	d = a8
	goto E
G:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	N = cC
	O = K
	goto i
h:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	bf = -1
	cE = *(*int64)(unsafe.Add(a, uint32(c)))
	ad = ac
	bg = D
	ae = 1
	af = ab
	bh = bb
	bi = av
	at = cE
	au = K
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 0 {
		ag = c
		v = af
		L = at
		w = au
		ah = 1
		goto l
	}
	if ad == 1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad | 1
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = c + 8
	v = cn
	L = at
	w = cG
	ah = 0
l:
	bj = (ae + bh) & int32(int64(bf<<(uint(bd)%32))^int64(bf))
	E = v + bj<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if v != 0 {
		goto aq
	}
	bk = 0
ar:
	bl = E + bk<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if ai != 0 {
		goto as
	}
	bm = ag
at:
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	cH = *(*int64)(unsafe.Add(a, uint32(bm)))
	N = cH
	O = w
	goto i
ap:
	cF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ag = c
	v = af
	L = cF
	w = au
	ah = 1
	goto l
aq:
	bk = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto ar
m:
	ad = ai
	bg = E
	ae = ae + 1
	af = v
	bh = bj
	bi = ah
	at = L
	au = w
	goto ao
as:
	if ai&-2 != d {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(bl)))
	if co != l1 {
		goto m
	}
	bm = c + 8
	goto at
af:
	i = 0
	goto a
H:
	bn = 1
	ct = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bn) < uint32(ct) {
		i = bn
		goto a
	}
	goto I
ac:
	i = 0
	goto a
ad:
	if br != 0 {
		goto au
	}
	bv = 0
av:
	n = I + bv<<2
	o = I
	p = d
	goto c
au:
	bv = int32(1) << (uint(bq) % 32)
	goto av
Y:
	bG = bE << (uint(ao) % 32)
	goto Z
aa:
	if bJ != 0 {
		goto aw
	}
	bN = 0
ax:
	n = J + bN<<2
	o = J
	p = d
	goto c
aw:
	bN = int32(1) << (uint(bI) % 32)
	goto ax
}
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bj, b, v, bk, B, ab, bl, C, bm, ac, bn, bo, bp, ad, bq, br int32
	var D, ae, bs, E, bt, af, bu, bv, bw, ag, bx, F, by, bz, ah, ai int32
	var bA, bB, bC, aj, bD, bE, bF, bG, bH, bI, G, bJ, bK, d, ak, al int32
	var H, bL, am, bM, an, bN, bO, ao, ap, aq, bP, ar, as, at, au, bQ int32
	var av, aw, ax, I, bR, ay, bS, az, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var p, aA, aB, q, w, b1, J, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, e, aC, k, aD, cc, cd, aE, K, L, N, aF, ce, cf, cg, ch int32
	var ci, r, aG, s, x, cj, O, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, f, aH, l, aI, cu, cv, aJ, P, Q, R, aK, cw, cx, cy, cz int32
	var cA, cB, t, aL, u, y, cC, S, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, g, aM, n, aN, cN, cO, aO, T, U, V, aP, cP, cQ, cR int32
	var cS, cT, cU, aQ, cV, cW, aR, i, cX, h, cY, z, o, cZ, c0, c1 int32
	var aS, aT, c2, c3, c4, aU, aV, aW, A, c5, c6, c7, c8, c9, da, db int32
	var dc int32
	var W, X, j, dd, de, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, df int64
	var dg, dh, a7, a8, di, a9, dj, ba, bb, dk, dl, bc, dm, bd, Y, dn int64
	var be, Z, do, bf, bg, bh, bi, aa, dp, dq, dr, ds, dt, du, dv int64
	bj = m.G0
	b = bj - 160
	m.G0 = b
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	v = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	if W&-4294967296 != -498216206336 {
		goto h
	}
	B = base.I32_wrap_i64(W)
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	if base.B2i32(C == 25515568)|base.B2i32(C == 25515592) != 0 {
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if bm&48 == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ad == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if bq != 0 {
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -541165879296
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if X&-4294967296 != -498216206336 {
		goto j
	}
	D = base.I32_wrap_i64(X)
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = *(*int32)(unsafe.Add(a, uint32(bs)))
	if base.B2i32(E == 25515568)|base.B2i32(E == 25515592) != 0 {
		goto k
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if bt&48 == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ag == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if bx != 0 {
		goto k
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -541165879295
k:
	j = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25380848
	F = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	ai = b + 148
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	m.StepsLeft = c - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32, int32) int32)(m, ah, l0, ai, b+152)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj != 0 {
		goto t
	}
	G = 0
u:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -541165879296
	dd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
	if aX == 0 {
		goto v
	}
	aY = aX | -498216206336
w:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	if aZ == 0 {
		goto x
	}
	a0 = aZ | -498216206336
y:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if G != 0 {
		goto z
	}
	a1 = -532575944704
A:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if a2 == 0 {
		goto B
	}
	a3 = a2 | -498216206336
C:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if a4 == 0 {
		goto D
	}
	a5 = a4 | -498216206336
E:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(d+16)))
	ak = base.I32_wrap_i64(a6)
	if ak&1 != 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if az != bV {
		goto a
	}
	di = int64(*(*uint32)(unsafe.Add(a, uint32(d+28))))
	if di<<32 != -523986010112 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(a9&156 == 0) == 0 {
		goto G
	}
H:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bb = ba & -4294967296
	if bb != -532575944704 {
		goto I
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bZ != 0 {
		goto a
	}
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b0 != 0 {
		goto a
	}
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+116)))
	if dl<<32 != -532575944704 {
		goto a
	}
	if bb == -532575944704 {
		goto K
	}
	bc = 768
L:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = (a9<<16|a6)&4294967039 | bc | -541165879296
	dm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dm
	p = 1
	aA = b + 136
	aB = d + 24
	bd = *(*int64)(unsafe.Add(a, uint32(aB)))
	if uint64(bd) < 18446743571198377984 {
		goto e
	}
	q = base.I32_wrap_i64(bd)
	w = q & -1048576
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b1 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+32))
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if b2 == 0 {
		goto e
	}
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(b3)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if b4 == 1 {
		goto M
	}
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	Fn3508(m, b9, q, cb)
	a = m.M
	c = m.StepsLeft
e:
	Y = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if e == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aC != d {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(p) < uint32(k) {
		goto O
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aE = cd + k
	if uint32(aE) < uint32(p) {
		goto l
	}
	K = 2
	L = aE
P:
	if uint32(p) < uint32(k) {
		goto Q
	}
	N = k
R:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = N
	if uint32(K) < uint32(L) {
		goto S
	}
	aF = K
T:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aF - N
U:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dn
	r = 4
	aG = d + 48
	be = *(*int64)(unsafe.Add(a, uint32(aG)))
	if uint64(be) < 18446743571198377984 {
		goto f
	}
	s = base.I32_wrap_i64(be)
	x = s & -1048576
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if cj != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if ck == 0 {
		goto f
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(cl)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if cm == 1 {
		goto V
	}
W:
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	Fn3508(m, cr, s, ct)
	a = m.M
	c = m.StepsLeft
f:
	Z = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = Z
	if uint64(Z) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z)&-1048576)))
	if f == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aH != d {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(r) < uint32(l) {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aJ = cv + l
	if uint32(aJ) < uint32(r) {
		goto m
	}
	P = 5
	Q = aJ
Y:
	if uint32(r) < uint32(l) {
		goto Z
	}
	R = l
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = R
	if uint32(P) < uint32(Q) {
		goto ab
	}
	aK = P
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aK - R
ad:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if cB&156 != 0 {
		goto ae
	}
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if bf == 0 {
		goto af
	}
	bg = bf | -498216206336
ag:
	bh = bg
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	t = 5
	aL = d + 56
	bi = *(*int64)(unsafe.Add(a, uint32(aL)))
	if uint64(bi) < 18446743571198377984 {
		goto g
	}
	u = base.I32_wrap_i64(bi)
	y = u & -1048576
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if cC != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	if cD == 0 {
		goto g
	}
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(cE)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto g
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if cF == 1 {
		goto ai
	}
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	Fn3508(m, cK, u, cM)
	a = m.M
	c = m.StepsLeft
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if g == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aM != d {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(t) < uint32(n) {
		goto ak
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aO = cO + n
	if uint32(aO) < uint32(t) {
		goto n
	}
	T = 6
	U = aO
al:
	if uint32(t) < uint32(n) {
		goto am
	}
	V = n
an:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = V
	if uint32(T) < uint32(U) {
		goto ao
	}
	aP = T
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aP - V
aq:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = cU + 16
	dp = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = dp&4294967291 | -541165879292
	A = 1
o:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	m.G0 = b + 160
	m.StepsLeft = c
	return A
r:
	ac = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+132))
	m.StepsLeft = c - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, ac, B)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		goto h
	}
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+132))
	m.StepsLeft = c - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, af, D)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		goto j
	}
	goto k
a:
	aR = 32
	i = b + aR
	cX = m.G0
	h = cX - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	z = h + aR
	m.StepsLeft = c - 1
	o = Fn6851(m, l0, 25377664, 8637760, z)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto ar
	}
as:
	m.G0 = h + 48
	aS = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	if o == 0 {
		goto at
	}
	m.StepsLeft = c - 1
	c2 = Fn1971(m, l0, l1, b+144)
	a = m.M
	c = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aU = c2
	aV = c4
	aW = c3
au:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	A = aU
	goto o
p:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	A = 0
	goto o
t:
	bD = *(*int32)(unsafe.Add(a, uint32(aj+56)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = c - 1
	bH = Fn6436(m, bG, l0, ai)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	G = bI
	goto u
v:
	aY = -532575944704
	goto w
x:
	a0 = -532575944704
	goto y
z:
	a1 = base.I64_extend_i32_u(G) | -498216206336
	goto A
B:
	a3 = -532575944704
	goto C
D:
	a5 = -532575944704
	goto E
F:
	df = *(*int64)(unsafe.Add(a, uint32(b)+80))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if base.I32_wrap_i64(df|dg) != 0 {
		goto a
	}
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+116)))
	if dh<<32 != -532575944704 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H != 0 {
		goto av
	}
aw:
	ao = 32
	if ak&2 != 0 {
		goto ax
	}
	ap = 40
ay:
	a8 = *(*int64)(unsafe.Add(a, uint32(b+ao+ap)))
	if a8&-4294967296 == -498216206336 {
		goto az
	}
aA:
	m.StepsLeft = c - 1
	bS = Fn1970(m, l0, l1, b+32)
	a = m.M
	c = m.StepsLeft
	A = bS
	goto o
av:
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	am = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if bM != 25380976 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(H+40)))
	if a7&-4294967296 != -498216206336 {
		goto q
	}
	an = base.I32_wrap_i64(a7)
	if an == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if bN != 0 {
		goto a
	}
q:
	bO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bO != al {
		goto a
	}
	goto aw
ax:
	ap = ao
	goto ay
az:
	aq = base.I32_wrap_i64(a8)
	bP = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 25455664 {
		goto aB
	}
	ax = ar
	I = as
aC:
	if I != 25515568 {
		goto aD
	}
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bR
aF:
	if ay != al {
		goto a
	}
	goto aA
aB:
	at = aq
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 25455664 {
		at = au
		goto aG
	}
	ax = av
	I = aw
	goto aC
aD:
	if I != 25515592 {
		ay = 0
		goto aF
	}
	goto aE
G:
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if dj != 0 {
		goto a
	}
	goto H
I:
	bW = *(*int32)(unsafe.Add(a, uint32(az)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+56)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if bY != base.I32_wrap_i64(ba) {
		goto a
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	if dk == 0 {
		goto J
	}
	goto a
K:
	bc = 256
	goto L
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+68))
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+172)))
	if b6 != b8 {
		goto e
	}
	goto N
aH:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto U
l:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ce != 1 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cf != 0 {
		goto b
	}
	if aC != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	ch = *(*int32)(unsafe.Add(a, uint32(e)+172))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(ch) < uint32(ci) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
O:
	aD = 2
	if uint32(aD) < uint32(k) {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+196))
	K = aD
	L = cc + k
	goto P
Q:
	N = p
	goto R
S:
	aF = L
	goto T
aI:
	m.StepsLeft = c - 1
	cg = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if cg == 0 {
		goto aH
	}
	goto aJ
V:
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp+172)))
	if co != cq {
		goto f
	}
	goto W
aK:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ad
m:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cw != 1 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cx != 0 {
		goto c
	}
	if aH != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	cz = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cz) < uint32(cA) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto c
X:
	aI = 5
	if uint32(aI) < uint32(l) {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+196))
	P = aI
	Q = cu + l
	goto Y
Z:
	R = r
	goto aa
ab:
	aK = Q
	goto ac
aL:
	m.StepsLeft = c - 1
	cy = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if cy == 0 {
		goto aK
	}
	goto aM
ae:
	do = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bh = do
	goto ah
af:
	bg = -532575944704
	goto ag
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+68))
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+172)))
	if cH != cJ {
		goto g
	}
	goto aj
aN:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aq
n:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cP != 1 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cQ != 0 {
		goto d
	}
	if aM != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	cS = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cS) < uint32(cT) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto d
ak:
	aN = 6
	if uint32(aN) < uint32(n) {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+196))
	T = aN
	U = cN + n
	goto al
am:
	V = t
	goto an
ao:
	aP = U
	goto ap
aO:
	m.StepsLeft = c - 1
	cR = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if cR == 0 {
		goto aN
	}
	goto aP
ar:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dr
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	ds = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(i)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dt
	m.StepsLeft = c - 1
	Fn2035(m, o, cZ, z, h+24, c0, c1, h+16, h+8)
	a = m.M
	c = m.StepsLeft
	du = int64(*(*uint32)(unsafe.Add(a, uint32(i)+24)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = du | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, o, 9, z)
	a = m.M
	c = m.StepsLeft
	dv = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dv
	m.StepsLeft = c - 1
	Fn1121(m, o, 10, z)
	a = m.M
	c = m.StepsLeft
	goto as
at:
	aU = 0
	aV = aT
	aW = aS
	goto au
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, u, b1, b2, b3, aY, b4, b5, b6, J, b7, b8, b9, ca, cb int32
	var V, cc, cd, ce, cf, cg, ch, aZ, K, aj, ci, cj, ak, ck, al, cl int32
	var a0, cm, cn, co, cp, cq, am, a1, a2, cr, cs, ct, cu, cv, W, X int32
	var cw, v, cx, cy, Y, L, cz, cA, an, cB, cC, a3, cD, a4, Z, ao int32
	var cE, cF, a5, cG, cH, cI, a6, cJ, cK, f, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, a7, cT, a8, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, s, aa, N, a9, ap, c6, g, c7, c8, c9, da, db, dc, dd, de int32
	var ba, df, bb, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, t int32
	var ds, aq, ar, as, dt, e, ab, du, at, dv, bc, dw, bd, be, bf, dx int32
	var dy, dz, bg, dA, bh, bi, bj, dB, dC, l, w, au, dD, c, dE, h int32
	var dF, dG, dH, dI, dJ, x, y, k, av, i, dK, dL, dM, dN, O, bk int32
	var bl, D, ac, dO, bm, dP, bn, dQ, dR, bo, dS, bp, aw, ax, ay, bq int32
	var br, bs, bt, dT, az, dU, bu, dV, dW, bv, aA, aB, aC, bw, bx, by int32
	var bz, ad, P, bA, n, bB, dX, E, o, ae, dY, aD, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, aE, aF, d9, Q, ea, eb, bC, R, ec, F int32
	var p, af, ed, aG, ee, ef, eg, eh, ei, ej, ek, el, em, en, aH, aI int32
	var eo, S, ep, eq, er, G, q, ag, es, aJ, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, aK, aL, eD, T, eE, eF, bD, eG, eH, bE, bF, bG int32
	var eI, bH, bI, bJ, bK, bL, eJ, eK, H, eL, I, r, ah, eM, aM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, aN, aO, eX, U, eY, eZ, e0 int32
	var e1, e2, aP, bM, e3, e4, aQ, bN, bO, e5, e6, e7, bP, bQ, bR, e8 int32
	var e9, bS, bT, bU, fa, fb, aR, aS, aT, aU, fc, fd, fe int32
	var ai, aV, bV, ff, fg, bW, aW, fh, z, B, bX, aX, fi, A, C, fj int64
	var fk, bY, fl, fm, fn, fo, bZ, b0 int64
	_, _, _ = b5, b8, fc
	j = m.G0
	d = j + -64
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = u
	if u != 0 {
		goto E
	}
F:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aV = ai & -4294967296
	if aV != -498216206336 {
		goto G
	}
	V = base.I32_wrap_i64(ai)
	cc = *(*int32)(unsafe.Add(a, uint32(V)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce != 25380952 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[14])))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+32))
	aZ = ch | 4
	K = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if ci&16 == 0 {
		goto l
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if cj&8 != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if al == 0 {
		am = ak
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if cl == 0 {
		am = ak
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if a0 == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[15])))
	m.StepsLeft = b - 1
	co = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, cn, aZ, K)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	am = cq
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if a1 != 0 {
		K = a1
		goto H
	}
I:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[15])))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+1836))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = -523986010112
	W = j + -16
	X = 0
	cw = m.G0
	v = cw - 16
	m.G0 = v
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(X)
	m.StepsLeft = b - 1
	cx = Fn6859(m, l0, V, cv, v+12, v)
	a = m.M
	b = m.StepsLeft
	if cx == X {
		Z = X
		goto n
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cy == 0 {
		goto J
	}
	bV = *(*int64)(unsafe.Add(a, uint32(v)))
	Y = base.I32_wrap_i64(bV)
	L = *(*int32)(unsafe.Add(a, uint32(v)+12))
	switch base.I32_wrap_i64(int64(uint64(bV)>>32))&255 - 3 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if Y&24 != 0 {
		Z = X
		goto n
	}
	an = int32(uint32(Y) >> 8)
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	a3 = int32(uint32(cC)>>6) & 31
	if uint32(an) < uint32(a3) {
		goto M
	}
	cD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a4 = cD + (an-a3)<<3
N:
	fg = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(W))) = fg
t:
	Z = 1
n:
	m.G0 = v + 16
	if Z == 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if bW&-4294967296 != -498216206336 {
		goto a
	}
	ao = base.I32_wrap_i64(bW)
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if base.B2i32(a5 != 25515568)&base.B2i32(a5 != 25515592) != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cG&96 != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	if cH != 1021 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V+16)))
	aa = cI
u:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aa
	N = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = N
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + -16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a9
	if aa == 0 {
		goto O
	}
	if l1 != 0 {
		goto P
	}
	ap = 8637704
Q:
	bX = *(*int64)(unsafe.Add(a, uint32(ap)))
	if bX&-4294967296 == -489626271744 {
		goto R
	}
	c6 = m.G0
	g = c6 - 16
	m.G0 = g
	aX = *(*int64)(unsafe.Add(a, uint32(ap)))
	if aX&-4294967296 == -498216206336 {
		goto S
	}
	A = aX
T:
	C = A & -4294967296
	if C != -541165879296 {
		goto U
	}
	m.StepsLeft = b - 1
	db = Fn1778(m, l0, base.I32_wrap_i64(A), 0)
	a = m.M
	b = m.StepsLeft
	t = db
b:
	m.G0 = g + 16
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = t
	ar = ds
V:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(N))) = j + -28
	if aq == 0 {
		goto W
	}
	if uint32(l1) <= 2 {
		goto X
	}
	as = l2 + 32
Y:
	dt = m.G0
	e = dt - 32
	m.G0 = e
	if uint32(l1) <= 1 {
		goto Z
	}
	ab = l2 + 24
aa:
	fj = *(*int64)(unsafe.Add(a, uint32(ab)))
	if (fj|34359738368)&-4294967296 != -489626271744 {
		goto v
	}
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(as)+4)))
	if fk<<32 != -523986010112 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = du
	bY = *(*int64)(unsafe.Add(a, uint32(ab)))
	if bY&-4294967296 != -489626271744 {
		goto o
	}
	at = base.I32_wrap_i64(bY)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dv&16 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bc = Fn5955(m, at, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bc
	if bc != 0 {
		goto o
	}
	bM = 0
ac:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	aQ = bM
ad:
	m.G0 = e + 32
	bN = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aQ
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -40
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bO
	if aQ == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	e5 = Fn7444(m, l0, j+-32, j+-8, j+-20, l2)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bP = e5
	bQ = e6
	bR = e7
af:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bS = bP
	bT = e9
	bU = e8
ag:
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	fa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aR = bS
	aS = fb
	aT = fa
w:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	aU = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aU != 0 {
		goto ah
	}
ai:
	m.G0 = d - -64
	m.StepsLeft = b
	return aR
E:
	b1 = 8506935
	b2 = 8506081
	b3 = j + -4
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(b4) <= uint32(aY) {
		goto aj
	}
ak:
	b5 = 4
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+4))))
	J = b6 + aY*40
	b7 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(b1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+4)), uint32(b2))
	b8 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+8)), uint32(b3))
	b9 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+32)), uint32(b9))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+24)), uint32(b7))
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	cb = ca + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(cb))
	goto F
aj:
	m.StepsLeft = b - 1
	Fn5250(m, u)
	a = m.M
	b = m.StepsLeft
	goto ak
a:
	cK = m.G0
	f = cK - 16
	m.G0 = f
	aW = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if aW&-4294967296 == -498216206336 {
		goto al
	}
	z = aW
am:
	B = z & -4294967296
	if B != -541165879296 {
		goto an
	}
	m.StepsLeft = b - 1
	cP = Fn1778(m, l0, base.I32_wrap_i64(z), 0)
	a = m.M
	b = m.StepsLeft
	s = cP
c:
	m.G0 = f + 16
	aa = s
	goto u
ao:
	if ai&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8506081
	*(*int32)(unsafe.Add(a, uint32(d))) = 8494651
	if aV == -532575944704 {
		goto ap
	}
	a6 = 8529440
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 1)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + -16
	aR = 0
	aS = cJ
	aT = l0 + 24
	goto w
G:
	if aV != -489626271744 {
		goto ao
	}
	aa = base.I32_wrap_i64(ai)
	goto u
ar:
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(a2)
	m.StepsLeft = b - 1
	cr = Fn6859(m, l0, K, aZ, j+-28, j+-16)
	a = m.M
	b = m.StepsLeft
	if cr == a2 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if cs != 0 {
		goto a
	}
	goto I
l:
	goto ar
J:
	*(*int64)(unsafe.Add(a, uint32(W))) = -523986010112
	goto t
L:
	m.StepsLeft = b - 1
	cA = Fn6155(m, L, Y, W)
	a = m.M
	b = m.StepsLeft
	Z = cA
	goto n
K:
	cz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ff = *(*int64)(unsafe.Add(a, uint32(cz+Y<<3)))
	*(*int64)(unsafe.Add(a, uint32(W))) = ff
	goto t
M:
	a4 = L + an<<3 + 16
	goto N
ap:
	a6 = 8480040
	goto aq
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+1300))
	s = c5
	goto c
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	s = 0
	goto c
al:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cL
	m.StepsLeft = b - 1
	cM = Fn6869(m, l0, 3, f+8)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		goto at
	}
	fh = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	z = fh
	goto am
au:
	if uint64(z) <= 18446743528248705023 {
		goto av
	}
	if B <= -493921239041 {
		goto aw
	}
	if B != -493921239040 {
		goto ax
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(z)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cU
	m.StepsLeft = b - 1
	cV = Fn5390(m, l0, f+8, 10)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	s = cV
	goto c
an:
	if B != -489626271744 {
		goto au
	}
	s = base.I32_wrap_i64(z)
	goto c
av:
	m.StepsLeft = b - 1
	cQ = Fn1790(m, l0, base.F64_reinterpret_i64(z), 10)
	a = m.M
	b = m.StepsLeft
	s = cQ
	goto c
x:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[15])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+2112))
	s = c0
	goto c
aw:
	if B == -532575944704 {
		goto as
	}
	if B != -515396075520 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[15])))
	if base.I32_wrap_i64(z) != 0 {
		goto ay
	}
	a7 = 544
az:
	cT = *(*int32)(unsafe.Add(a, uint32(cS+a7)))
	s = cT
	goto c
ay:
	a7 = 1876
	goto az
ax:
	if B != -485331304448 {
		goto x
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, a8)
	a = m.M
	b = m.StepsLeft
	s = a8
	goto c
O:
	aR = 0
	aS = a9
	aT = N
	goto w
P:
	ap = l2 + 16
	goto Q
R:
	aq = base.I32_wrap_i64(bX)
	ar = j + -16
	goto V
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[15])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+1300))
	t = dr
	goto b
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	t = 0
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c7
	m.StepsLeft = b - 1
	c8 = Fn6869(m, l0, 3, g+8)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto aB
	}
	fi = *(*int64)(unsafe.Add(a, uint32(g)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	da = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	A = fi
	goto T
aC:
	if uint64(A) <= 18446743528248705023 {
		goto aD
	}
	if C <= -493921239041 {
		goto aE
	}
	if C != -493921239040 {
		goto aF
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(A)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dg
	m.StepsLeft = b - 1
	dh = Fn5390(m, l0, g+8, 10)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	t = dh
	goto b
U:
	if C != -489626271744 {
		goto aC
	}
	t = base.I32_wrap_i64(A)
	goto b
aD:
	m.StepsLeft = b - 1
	dc = Fn1790(m, l0, base.F64_reinterpret_i64(A), 10)
	a = m.M
	b = m.StepsLeft
	t = dc
	goto b
y:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[15])))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+2112))
	t = dm
	goto b
aE:
	if C == -532575944704 {
		goto aA
	}
	if C != -515396075520 {
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[15])))
	if base.I32_wrap_i64(A) != 0 {
		goto aG
	}
	ba = 544
aH:
	df = *(*int32)(unsafe.Add(a, uint32(de+ba)))
	t = df
	goto b
aG:
	ba = 1876
	goto aH
aF:
	if C != -485331304448 {
		goto y
	}
	bb = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bb)
	a = m.M
	b = m.StepsLeft
	t = bb
	goto b
W:
	bS = 0
	bT = ar
	bU = N
	goto ag
X:
	as = 8637704
	goto Y
o:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	l = *(*int32)(unsafe.Add(a, uint32(dC+56)))
	w = l + 936
	au = e + 12
	dD = m.G0
	c = dD - 48
	m.G0 = c
	dE = m.G0
	h = dE - 16
	m.G0 = h
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, h+2, dF)
	a = m.M
	b = m.StepsLeft
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(l+944))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(h+10))))
	fl = *(*int64)(unsafe.Add(a, uint32(w)))
	fm = *(*int64)(unsafe.Add(a, uint32(h)+2))
	if base.B2i32(base.I64_extend_i32_u(dG^dH)&65535|(fl^fm) == 0) == 0 {
		goto aI
	}
aJ:
	m.G0 = h + 16
	k = *(*int32)(unsafe.Add(a, uint32(w)+36))
	av = 0
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(k == av)|base.B2i32(i == av) == av {
		goto aK
	}
	if k|i == 0 {
		goto p
	}
q:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA
	n = l + 972
	bB = c + 20
	dX = m.G0
	E = dX - 16
	m.G0 = E
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == bA {
		goto h
	}
	ae = o & -1048576
	dY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dY != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+8))))
	if dZ == 0 {
		goto h
	}
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(d0)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto h
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if d1 == 1 {
		goto aL
	}
aM:
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, d6, o, d8)
	a = m.M
	b = m.StepsLeft
h:
	aE = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE&-1048576)))
	if aF == 0 {
		goto z
	}
	if o != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	m.StepsLeft = b - 1
	Fn1422(m, aF, aF+32, E+8, 28)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = E + 16
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	R = l + 976
	ec = m.G0
	F = ec - 16
	m.G0 = F
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	if p == bC {
		goto i
	}
	af = p & -1048576
	ed = *(*int32)(unsafe.Add(a, uint32(af)))
	if ed != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if ee == 0 {
		goto i
	}
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(ef)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto i
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if eg == 1 {
		goto aP
	}
aQ:
	el = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	en = *(*int32)(unsafe.Add(a, uint32(em<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, el, p, en)
	a = m.M
	b = m.StepsLeft
i:
	aH = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aH
	if aH == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if aI == 0 {
		goto A
	}
	if p != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	m.StepsLeft = b - 1
	Fn1422(m, aI, aI+128, F+8, 20)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = F + 16
	er = m.G0
	G = er - 16
	m.G0 = G
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto j
	}
	ag = q & -1048576
	es = *(*int32)(unsafe.Add(a, uint32(ag)))
	if es != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	et = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	if et == 0 {
		goto j
	}
	eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(eu)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto j
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if ev == 1 {
		goto aT
	}
aU:
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, eA, q, eC)
	a = m.M
	b = m.StepsLeft
j:
	aK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK == 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK&-1048576)))
	if aL == 0 {
		goto B
	}
	if q != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	m.StepsLeft = b - 1
	Fn1422(m, aL, aL+32, G+8, 28)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = G + 16
p:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if bD != 0 {
		aP = bD
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eG
	if bZ == 0 {
		goto aX
	}
	b0 = bZ | -489626271744
aY:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	eH = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(eH)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	bE = Fn6851(m, l0, 25524920, 8637760, c+20)
	a = m.M
	b = m.StepsLeft
	bF = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bE
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bG
	if bE != 0 {
		goto aZ
	}
	bJ = bG
	bK = bF
a0:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ
a1:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	aP = 0
C:
	m.G0 = c + 48
	bM = aP
	goto ac
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	dw = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	bd = Fn6851(m, l0, 25524920, 8637760, e+4)
	a = m.M
	b = m.StepsLeft
	be = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bd
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bf
	if bd != 0 {
		goto a2
	}
	bh = bf
	bi = 0
	bj = be
a3:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	aQ = bi
	goto ad
Z:
	ab = 8637704
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	goto o
a2:
	m.StepsLeft = b - 1
	dx = Fn7442(m, l0, e+28, ab, as)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if dx != 0 {
		goto a4
	}
	bg = 0
a5:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = dA
	bi = bg
	bj = dy
	goto a3
a4:
	bg = dz
	goto a5
aI:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(dI)
	fn = *(*int64)(unsafe.Add(a, uint32(h)+2))
	*(*int64)(unsafe.Add(a, uint32(w))) = fn
	fo = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(w)+10)) = fo
	dJ = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(dJ)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	y = h + 12
	m.StepsLeft = b - 1
	Fn2303(m, l+972, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn1585(m, l+976, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn2303(m, l+980, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn1585(m, l+984, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn2303(m, l+988, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn1585(m, l+992, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn1585(m, l+996, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	m.StepsLeft = b - 1
	Fn1585(m, w - -64, y)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	if k == i {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dK != dL {
		goto q
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dM&8 != 0 {
		goto a6
	}
a7:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = 1024
	bl = O & bk
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac&bk == 0 {
		goto a8
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac&64 != 0 {
		goto a9
	}
	az = dT
ba:
	if bl != 0 {
		goto bb
	}
	if D == 0 {
		goto bc
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if O&64 != 0 {
		goto bd
	}
	bv = dW
be:
	aA = bv
	aB = D - 1
	aC = az
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	by = base.B2i32(bw == bx)
	if bw != bx {
		ad = by
		goto r
	}
	bz = 1
	if aB != 0 {
		aA = aA + 2
		aB = aB - bz
		aC = aC + bz
		goto bf
	}
	ad = by
r:
	P = ad
m:
	if P == 0 {
		goto q
	}
	goto p
a6:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dN&8 != 0 {
		goto q
	}
	goto a7
a8:
	if bl == 0 {
		goto bg
	}
	if D == 0 {
		goto bh
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if O&64 != 0 {
		goto bi
	}
	bo = dR
bj:
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac&64 != 0 {
		goto bk
	}
	bp = dS
bl:
	aw = bp
	ax = D - 1
	ay = bo
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bs = base.B2i32(bq == br)
	if bq != br {
		ad = bs
		goto r
	}
	bt = 1
	if ax != 0 {
		aw = aw + 2
		ax = ax - bt
		ay = ay + bt
		goto bm
	}
	ad = bs
	goto r
bg:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac&64 != 0 {
		goto bn
	}
	bm = dO
bo:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if O&64 != 0 {
		goto bp
	}
	bn = dP
bq:
	m.StepsLeft = b - 1
	dQ = Fn1011(m, bm, bn, D<<1)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(dQ == 0)
	goto m
bn:
	bm = k + 8
	goto bo
bp:
	bn = i + 8
	goto bq
bh:
	P = 1
	goto m
bi:
	bo = i + 8
	goto bj
bk:
	bp = k + 8
	goto bl
a9:
	az = k + 8
	goto ba
bb:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if O&64 != 0 {
		goto br
	}
	bu = dU
bs:
	m.StepsLeft = b - 1
	dV = Fn1011(m, az, bu, D)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(dV == 0)
	goto m
br:
	bu = i + 8
	goto bs
bc:
	P = 1
	goto m
bd:
	bv = i + 8
	goto be
aL:
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+68))
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+172)))
	if d3 != d5 {
		goto h
	}
	goto aM
z:
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if Q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+273)))
	if ea != 1 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	if n == eb {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1413(m, Q+32, E+12)
	a = m.M
	b = m.StepsLeft
	goto d
aN:
	d9 = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if d9 != 0 {
		goto d
	}
	goto aO
bt:
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = 0
	goto d
aP:
	eh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+68))
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej+172)))
	if ei != ek {
		goto i
	}
	goto aQ
A:
	if p == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if S == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if ep != 1 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(S)+156))
	if R == eq {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn1413(m, S+128, F+12)
	a = m.M
	b = m.StepsLeft
	goto e
aR:
	eo = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if eo != 0 {
		goto e
	}
	goto aS
bu:
	*(*int32)(unsafe.Add(a, uint32(S)+156)) = 0
	goto e
aT:
	ew = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+68))
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey+172)))
	if ex != ez {
		goto j
	}
	goto aU
B:
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if eE != 1 {
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(T)+60))
	if n == eF {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn1413(m, T+32, G+12)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	eD = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if eD != 0 {
		goto f
	}
	goto aW
bv:
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = 0
	goto f
aX:
	b0 = -523986010112
	goto aY
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bL
	H = l + 976
	eL = m.G0
	I = eL - 16
	m.G0 = I
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if r == 0 {
		goto k
	}
	ah = r & -1048576
	eM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eM != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+8))))
	if eN == 0 {
		goto k
	}
	eO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(eO)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto k
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if eP == 1 {
		goto bx
	}
by:
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, eU, r, eW)
	a = m.M
	b = m.StepsLeft
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN == 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if aO == 0 {
		goto D
	}
	if r != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	m.StepsLeft = b - 1
	Fn1422(m, aO, aO+128, I+8, 20)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = I + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	aP = e2
	goto C
bB:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bL != 0 {
		goto bw
	}
	goto a1
aZ:
	m.StepsLeft = b - 1
	eI = Fn7442(m, l0, c+44, c+8, 8637704)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eI != 0 {
		goto bB
	}
	bJ = bI
	bK = bH
	goto a0
bx:
	eQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+68))
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS+172)))
	if eR != eT {
		goto k
	}
	goto by
D:
	if r == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if U == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+273)))
	if eY != 1 {
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+156))
	if H == eZ {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn1413(m, U+128, I+12)
	a = m.M
	b = m.StepsLeft
	goto g
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if eX != 0 {
		goto g
	}
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = 0
	goto g
ae:
	bP = 0
	bQ = bN
	bR = bO
	goto af
ah:
	fc = 8
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	fe = fd - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aU)+8)), uint32(fe))
	goto ai
}
func Fn2217(m *base.Module, l0 int32, l1 int32) int32 {
	o := m.StepsLeft
	a := m.M
	var aZ, S, g, a0, u, T, U, a1, a2, a3, a4, V, j, i, D, p int32
	var W, a5, X, a6, a7, a8, Y, Z, a9, ba, bb, bc, aa, ab, bd, be int32
	var bf, bg, bh, ac, ad, bi, bj, bk, bl, ae, d, f, q, E, r, af int32
	var bm, ag, bn, bo, bp, ah, ai, bq, br, bs, bt, aj, bu, bv, bw, bx int32
	var by, ak, al, bz, bA, bB, bC, am, an, bD, bE, bF, bG, ao, ap, bH int32
	var bI, bJ, bK, aq, ar, bL, bM, bN, bO, b, c, l, F, s, as, bP int32
	var at, bQ, bR, bS, au, av, bT, bU, bV, bW, aw, bX, bY, bZ, b0, b1 int32
	var ax, ay, b2, b3, b4, b5, az, aA, b6, b7, b8, b9, aB, aC, ca, cb int32
	var cc, cd, aD, aE, ce, cf, cg, ch, v, aF, aG, ci, cj, ck, cl, aH int32
	var aI, cm, cn, co, cp, aJ, aK, cq, cr, cs, ct, aL, aM, cu, cv, cw int32
	var cx, h, k, G, t, z, aN, aO, cy, cz, cA, aP, cB, cC, cD, A int32
	var aQ, cE, cF, cG, cH, aR, cI, cJ, cK, aS, w, H, B, I, J, K int32
	var n, L, N, x, aT, cL, cM, cN, O, P, C, Q, aU, cO, cP, aV int32
	var y, aW, R, aX, aY, e int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	aZ = m.G0
	S = aZ - 240
	m.G0 = S
	g = 1
	a0 = base.I32_div_s(l1-l0, int32(12))
	switch a0 {
	case 0, 1:
		e = g
		goto a
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	default:
	}
	h = l0 + 12
	k = l0 + 24
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(t) < uint32(z) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if base.B2i32(z == t)&base.B2i32(uint32(aN) < uint32(G)) != 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(t) <= uint32(aO) {
		goto u
	}
v:
	dG = *(*int64)(unsafe.Add(a, uint32(k)))
	dH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dH
	*(*int64)(unsafe.Add(a, uint32(h))) = dG
	cz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(z) <= uint32(aP) {
		goto w
	}
x:
	dI = *(*int64)(unsafe.Add(a, uint32(h)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cC
b:
	aS = l0 + 36
	if aS == l1 {
		e = g
		goto a
	}
	H = k
	I = 0
	K = 0
	L = aS
	w = H
	B = I
	J = K
	n = L
y:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+4)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aT) <= uint32(x) {
		goto z
	}
A:
	dQ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dQ
	cM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cN
	O = J
B:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	P = l0 + O
	C = P + 24
	Q = P + 12
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aU) <= uint32(x) {
		goto C
	}
i:
	cP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cP
	dR = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(C))) = dR
	aV = O - 12
	if aV != -24 {
		O = aV
		goto B
	}
	y = l0
j:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	aW = B + 1
	if aW != 8 {
		R = aW
		goto g
	}
	e = base.B2i32(n+12 == l1)
a:
	m.G0 = S + 240
	m.StepsLeft = o
	return e
t:
	b = l0 + 12
	c = l0 + 24
	l = l0 + 36
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(s) < uint32(as) {
		goto k
	}
	if s == as {
		goto D
	}
E:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(s) <= uint32(at) {
		goto F
	}
G:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	dj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	*(*int64)(unsafe.Add(a, uint32(c))) = di
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(av) <= uint32(au) {
		goto H
	}
I:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bW
	dk = *(*int64)(unsafe.Add(a, uint32(l0)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
c:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aA) <= uint32(az) {
		goto J
	}
K:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9
	ds = *(*int64)(unsafe.Add(a, uint32(c)))
	dt = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dt
	*(*int64)(unsafe.Add(a, uint32(l))) = ds
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b8
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aC) <= uint32(aB) {
		goto L
	}
M:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	du = *(*int64)(unsafe.Add(a, uint32(b)))
	dv = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dv
	*(*int64)(unsafe.Add(a, uint32(c))) = du
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aE) <= uint32(aD) {
		goto N
	}
O:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ch
	dw = *(*int64)(unsafe.Add(a, uint32(l0)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	*(*int64)(unsafe.Add(a, uint32(b))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
e:
	v = l1 - 12
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aG) <= uint32(aF) {
		goto P
	}
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cl
	dy = *(*int64)(unsafe.Add(a, uint32(l)))
	dz = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dz
	*(*int64)(unsafe.Add(a, uint32(v))) = dy
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ck
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aI) <= uint32(aH) {
		goto R
	}
S:
	dA = *(*int64)(unsafe.Add(a, uint32(l)))
	dB = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dB
	*(*int64)(unsafe.Add(a, uint32(c))) = dA
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = co
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aK) <= uint32(aJ) {
		goto T
	}
U:
	dC = *(*int64)(unsafe.Add(a, uint32(c)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dD
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aM) <= uint32(aL) {
		goto V
	}
W:
	dE = *(*int64)(unsafe.Add(a, uint32(b)))
	dF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cw
	e = g
	goto a
s:
	ae = 12
	d = l0 + ae
	f = l0 + 24
	q = l1 - ae
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(r) < uint32(af) {
		goto l
	}
	if r == af {
		goto X
	}
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(r) <= uint32(ag) {
		goto Z
	}
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	c2 = *(*int64)(unsafe.Add(a, uint32(d)))
	c3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = c3
	*(*int64)(unsafe.Add(a, uint32(f))) = c2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bo
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ai) <= uint32(ah) {
		goto ab
	}
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	*(*int64)(unsafe.Add(a, uint32(d))) = c4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
d:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(an) <= uint32(am) {
		goto ad
	}
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bG
	dc = *(*int64)(unsafe.Add(a, uint32(f)))
	dd = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dd
	*(*int64)(unsafe.Add(a, uint32(q))) = dc
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bF
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ap) <= uint32(ao) {
		goto af
	}
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK
	de = *(*int64)(unsafe.Add(a, uint32(d)))
	df = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = df
	*(*int64)(unsafe.Add(a, uint32(f))) = de
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ar) <= uint32(aq) {
		goto ah
	}
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO
	dg = *(*int64)(unsafe.Add(a, uint32(l0)))
	dh = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
	*(*int64)(unsafe.Add(a, uint32(d))) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
f:
	e = g
	goto a
r:
	V = 12
	j = l1 - V
	i = l0 + V
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) < uint32(W) {
		goto m
	}
	if W == p {
		goto aj
	}
ak:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(p) <= uint32(X) {
		goto al
	}
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a8
	cS = *(*int64)(unsafe.Add(a, uint32(i)))
	cT = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cT
	*(*int64)(unsafe.Add(a, uint32(j))) = cS
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(Z) <= uint32(Y) {
		goto an
	}
ao:
	cU = *(*int64)(unsafe.Add(a, uint32(i)))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cV
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	e = g
	goto a
q:
	u = l1 - 12
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(U) <= uint32(T) {
		goto ap
	}
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	cR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	*(*int64)(unsafe.Add(a, uint32(u))) = cQ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a3
	e = g
	goto a
ap:
	if U != T {
		e = g
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(a1) <= uint32(a2) {
		e = g
		goto a
	}
	goto aq
m:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(p) <= uint32(aa) {
		goto ar
	}
as:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf
	cW = *(*int64)(unsafe.Add(a, uint32(l0)))
	cX = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	*(*int64)(unsafe.Add(a, uint32(j))) = cW
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = be
	e = g
	goto a
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(a5) < uint32(D) {
		goto m
	}
	goto ak
al:
	if X != p {
		e = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	if uint32(a6) <= uint32(D) {
		e = g
		goto a
	}
	goto am
an:
	if Z != Y {
		e = g
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(a9) <= uint32(ba) {
		e = g
		goto a
	}
	goto ao
n:
	cY = *(*int64)(unsafe.Add(a, uint32(i)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) <= uint32(ac) {
		goto at
	}
au:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bl
	c0 = *(*int64)(unsafe.Add(a, uint32(i)))
	c1 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = c1
	*(*int64)(unsafe.Add(a, uint32(j))) = c0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bk
	e = g
	goto a
ar:
	ab = l1 - 8
	if aa != p {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(bd) <= uint32(D) {
		goto n
	}
	goto as
at:
	if ad != ac {
		e = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bi) <= uint32(bj) {
		e = g
		goto a
	}
	goto au
l:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(r) <= uint32(aj) {
		goto av
	}
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	*(*int64)(unsafe.Add(a, uint32(f))) = c6
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bv
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bm) < uint32(E) {
		goto l
	}
	goto Y
Z:
	if r != ag {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(bn) <= uint32(E) {
		goto d
	}
	goto aa
ab:
	if ah != ai {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bq) <= uint32(br) {
		goto d
	}
	goto ac
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	*(*int64)(unsafe.Add(a, uint32(d))) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(al) <= uint32(ak) {
		goto ax
	}
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	db = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = db
	*(*int64)(unsafe.Add(a, uint32(f))) = da
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bB
	goto d
av:
	if r != aj {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(bu) <= uint32(E) {
		goto o
	}
	goto aw
ax:
	if ak != al {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bz) <= uint32(bA) {
		goto d
	}
	goto ay
ad:
	if am != an {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(bD) <= uint32(bE) {
		goto f
	}
	goto ae
af:
	if ao != ap {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(bH) <= uint32(bI) {
		goto f
	}
	goto ag
ah:
	if aq != ar {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bL) <= uint32(bM) {
		goto f
	}
	goto ai
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(s) <= uint32(aw) {
		goto az
	}
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bZ
	dm = *(*int64)(unsafe.Add(a, uint32(l0)))
	dn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	*(*int64)(unsafe.Add(a, uint32(c))) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY
	goto c
D:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bP) < uint32(F) {
		goto k
	}
	goto E
F:
	if s != at {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(bQ) <= uint32(F) {
		goto c
	}
	goto G
H:
	if au != av {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bT) <= uint32(bU) {
		goto c
	}
	goto I
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b1
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ay) <= uint32(ax) {
		goto aB
	}
aC:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	dq = *(*int64)(unsafe.Add(a, uint32(b)))
	dr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	*(*int64)(unsafe.Add(a, uint32(c))) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	goto c
az:
	if s != aw {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(bX) <= uint32(F) {
		goto p
	}
	goto aA
aB:
	if ax != ay {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(b2) <= uint32(b3) {
		goto c
	}
	goto aC
J:
	if az != aA {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(b6) <= uint32(b7) {
		goto e
	}
	goto K
L:
	if aB != aC {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(ca) <= uint32(cb) {
		goto e
	}
	goto M
N:
	if aD != aE {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ce) <= uint32(cf) {
		goto e
	}
	goto O
P:
	if aG != aF {
		e = g
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if uint32(ci) <= uint32(cj) {
		e = g
		goto a
	}
	goto Q
R:
	if aI != aH {
		e = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(cm) <= uint32(cn) {
		e = g
		goto a
	}
	goto S
T:
	if aK != aJ {
		e = g
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(cq) <= uint32(cr) {
		e = g
		goto a
	}
	goto U
V:
	if aM != aL {
		e = g
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(cu) <= uint32(cv) {
		e = g
		goto a
	}
	goto W
h:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(t) <= uint32(A) {
		goto aD
	}
aE:
	dK = *(*int64)(unsafe.Add(a, uint32(k)))
	dL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dL
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cE
	goto b
u:
	if aO != t {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(cy) <= uint32(G) {
		goto b
	}
	goto v
w:
	if aP != z {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(cB) <= uint32(aN) {
		goto b
	}
	goto x
aF:
	dM = *(*int64)(unsafe.Add(a, uint32(h)))
	dN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dN
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aR) <= uint32(A) {
		goto aG
	}
aH:
	dO = *(*int64)(unsafe.Add(a, uint32(k)))
	dP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dP
	*(*int64)(unsafe.Add(a, uint32(h))) = dO
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cJ
	goto b
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if base.B2i32(A != t)|base.B2i32(uint32(aQ) <= uint32(G)) != 0 {
		goto aF
	}
	goto aE
aG:
	if aR != A {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(aQ) <= uint32(cI) {
		goto b
	}
	goto aH
aI:
	e = 1
	goto a
g:
	aX = 12
	aY = n + aX
	if aY != l1 {
		H = n
		I = R
		K = J + aX
		L = aY
		w = H
		B = I
		J = K
		n = L
		goto y
	}
	goto aI
z:
	if aT != x {
		R = B
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(N) <= uint32(cL) {
		R = B
		goto g
	}
	goto A
C:
	if aU != x {
		y = C
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if uint32(N) <= uint32(cO) {
		y = C
		goto j
	}
	goto i
	goto i
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, c, bI, f, bJ, s, ap, aq, ar, K, as, at, L, au, F, av int32
	var aw, N, O, P, ax, bK, bL, ay, az, aA, aB, aC, Q, aD, R, S int32
	var T, aE, aF, aG, bM, bN, aH, aI, aJ, U, aK, V, W, G, n, o int32
	var p, bO, bP, bQ, bR, bS, bT, bU, bV, aL, aM, bW, bX, aN, aO, bY int32
	var bZ, H, b0, X, g, t, b1, b2, b3, aP, b4, b5, b6, b7, b8, b9 int32
	var ca, aQ, cb, aR, aS, aT, cc, cd, aU, ce, aV, aW, Y, Z, cf, h int32
	var cg, aX, aa, aY, aZ, a0, ab, ch, ci, a1, cj, ck, a2, cl, cm, cn int32
	var co, a3, ac, cp, cq, cr, a4, ad, cs, u, j, ct, ae, cu, af, cv int32
	var v, a5, w, a6, a7, cw, ag, a8, cx, cy, ah, cz, cA, cB, cC, cD int32
	var cE, cF, cG, d, x, q, k, cH, cI, cJ, cK, cL, cM, cN, I, cO int32
	var a9, cP, ba, bb, cQ, bc, cR, ai, cS, cT, bd, be, bf, bg, J, cU int32
	var bh, aj, ak, bi, cV, bj, bk, bl, cW, r, cX, i, bm, bn, al, bo int32
	var am, cY, bp, cZ, an, c0, c1, c2, e, c3, c4, c5, y, c6, z, bq int32
	var br, bs, c7, bt, c8, c9, da, db, A, B, bu, bv, bw, dc, bx, dd int32
	var de, df, dg, C, D, by, bz, bA, dh, bB, di, dj, dk, bC, dl, dm int32
	var dn, ao, do, dp, bD int32
	var bE, E, bF, l, bG, dq, dr int64
	_, _, _, _ = b0, cp, cz, c1
	bH = m.G0
	c = bH - 1232
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = *(*int32)(unsafe.Add(a, uint32(bI)+1856))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bJ == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	aq = 32 - ap
	if s != 0 {
		goto q
	}
	ar = 0
r:
	K = s + ar<<2
	as = -2
	at = l2 & 255
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = (at ^ base.I32_rotl(L*-1640531527, int32(5))) * -480352335
	if uint32(au) <= 1 {
		goto s
	}
	F = au & as
t:
	av = int32(uint32(F) >> (uint(ap) % 32))
	aw = av << 2
	N = K + aw
	O = aw + s
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		V = N
		W = O
		goto d
	}
	if P&-2 != F {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bK != L {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+28)))
	if at == bL {
		G = P
		n = N
		o = O
		goto f
	}
e:
	ay = -1
	az = int32(int64(ay<<(uint(aq)%32)) ^ int64(ay))
	aA = az & (av + 1)
	aB = aA << 2
	aC = K + aB
	Q = aB + s
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aD == 0 {
		V = aC
		W = Q
		goto d
	}
	R = 2
	S = aD
	T = aC
	aE = Q
	aF = aA
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S&-2 != F {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bM != L {
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+28)))
	if bN == l2&255 {
		G = S
		n = T
		o = aE
		goto f
	}
g:
	aH = (R + aF) & az
	aI = aH << 2
	aJ = K + aI
	U = aI + s
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK != 0 {
		R = R + 1
		S = aK
		T = aJ
		aE = U
		aF = aH
		goto u
	}
	V = aJ
	W = U
d:
	G = 0
	n = V
	o = W
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if p == 0 {
		X = G
		goto c
	}
	if uint32(G) < 2 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(bP)
	if bO == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, p, n, 8487296)
	a = m.M
	b = m.StepsLeft
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(bV)
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if bU != 0 {
		X = aL
		goto c
	}
	if aL&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
x:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aN = 1
	aO = bX - aN
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aO
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bZ != 0 {
		goto y
	}
	H = 0
z:
	if base.B2i32(uint32(H) < 5)|base.B2i32(uint32(int32(uint32(H)>>2)) < uint32(aO)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn2285(m, f+16, int32(uint32(H)>>1), 0)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 36
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b2
A:
	u = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = u
	j = c + 1212
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = bE
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bE
	ct = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ct + 1
	ae = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ae != 0 {
		goto B
	}
C:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if af != 0 {
		goto D
	}
E:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1152)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+1100)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+1164)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1156)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+1172)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+1204)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+1192)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+1180)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+1196)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+1176)) = l0 + 184
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1184)) = a5 + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+1096)) = c + 1096
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w != 0 {
		goto F
	}
G:
	ag = 1
h:
	a8 = l0 + 92
	cx = *(*int32)(unsafe.Add(a, uint32(a8+ag<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+1188)) = cx
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1047)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+1032)) = E
	cy = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+1061)) = uint8(cy)
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+1059)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+1055)) = 16777217
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(c)+1069)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+1092)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = 4294967297
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1061)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cB == 1 {
		goto H
	}
I:
	if w != 0 {
		goto J
	}
K:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if cF&1 != 0 {
		goto L
	}
M:
	d = c + 144
	x = c + 1096
	q = c + 1032
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+56))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+592)) = cJ
	bD = 224
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c + bD
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cI
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+696)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+664)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+632)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+600)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(d)+700)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+668)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+636)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+604)) = l
	cK = *(*int32)(unsafe.Add(a, uint32(q)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = cK
	*(*int64)(unsafe.Add(a, uint32(d)+752)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+744)) = -4294967296
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+740)))
	cM = cL & bD
	*(*uint8)(unsafe.Add(a, uint32(d)+740)) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+760)) = uint8(cN)
	base.MemoryFill(m, c+905, k, int32(126))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+777)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+766)) = uint8(I)
	cO = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+763)) = uint16(cO)
	*(*uint8)(unsafe.Add(a, uint32(d)+775)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+773)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 137438953472
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = bG
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bG
	a9 = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25393424
	cP = *(*int32)(unsafe.Add(a, uint32(c)+1088))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ba != 0 {
		goto N
	}
O:
	ai = 1
i:
	cS = *(*int32)(unsafe.Add(a, uint32(a8+ai<<2)))
	m.StepsLeft = b - 1
	cT = Fn3876(m, l0, cS, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a9 != bd {
		goto P
	}
Q:
	be = *(*int32)(unsafe.Add(a, uint32(c)+900))
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 0
	if be != 0 {
		goto R
	}
S:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+896))
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = 0
	if bf != 0 {
		goto T
	}
U:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if bg != c+224 {
		goto V
	}
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if J != 0 {
		goto X
	}
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+1200))
	if bl != 0 {
		goto Z
	}
aa:
	r = c + 1096
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+84)))
	if cX != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3108(m, i+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, i+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, i)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(i)+140))
	if bm != i+152 {
		goto ab
	}
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if bn != i+12 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
j:
	al = *(*int32)(unsafe.Add(a, uint32(r)+60))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if bo != 0 {
		goto af
	}
	an = al
ag:
	if an != 52 {
		goto ah
	}
ai:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+56)))
	if c0 != 0 {
		goto aj
	}
ak:
	dq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dr
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+1208))
	m.StepsLeft = b - 1
	Fn2614(m, c2, c)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+1208))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c3 != 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(c4) < 52428801 {
		goto k
	}
	c5 = m.G0
	y = c5 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c6 != 0 {
		goto l
	}
al:
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if db != 0 {
		goto am
	}
an:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dg != 0 {
		goto ao
	}
ap:
	m.G0 = y + 16
k:
	bC = 0
	if cT == bC {
		ao = bC
		goto m
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+1856))
	m.StepsLeft = b - 1
	dn = Fn5545(m, dm, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	ao = dn
m:
	do = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	m.G0 = c + 1232
	m.StepsLeft = b
	return ao
b:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	if ad != 0 {
		ao = ad
		goto m
	}
	goto A
n:
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	if b5 != 0 {
		goto aq
	}
	aQ = t - -64
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(g)>>6)&16380-256)))))
	aR = int32(uint32(g) >> 3)
	if int32(uint32(cb)>>(uint(aR)%32))&1 != 0 {
		goto b
	}
	aS = 1
	aT = aR&131071 + aS
	cc = 0
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(aT)>>3)&32764-256)))))
	if int32(uint32(cd)>>(uint(aT)%32))&aS == cc {
		goto b
	}
	aU = 7
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[13])))
	if uint32(aU) <= uint32(aV) {
		goto ar
	}
	aW = aV
as:
	Y = g | aW
	Z = 0
	cf = m.G0
	h = cf - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Z)
	cg = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cg+172)))
	if aX != 0 {
		goto at
	}
	a0 = Z
au:
	ab = Y & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ch == 0 {
		goto av
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y&-8-8)))
	a1 = ci & -4
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(a1)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if ck != 1 {
		goto ax
	}
	a3 = a0
ay:
	if a3 == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ac == 0 {
		goto o
	}
	cp = 8
	cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	cr = cq - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ac)+8)), uint32(cr))
o:
	m.G0 = h + 16
	goto b
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	aP = b3 & -4
	goto n
q:
	ar = int32(1) << (uint(aq) % 32)
	goto r
s:
	F = as
	goto t
c:
	if uint32(X) < 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto a
	}
	t = g & -1048576
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b1 != 0 {
		goto az
	}
	aP = t + 32
	goto n
v:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	X = bR
	goto c
w:
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	bW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bW + aM
	goto x
y:
	H = aN << (uint(32-bY) % 32)
	goto z
aq:
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(b6)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, b8, g, ca)
	a = m.M
	b = m.StepsLeft
	goto b
ar:
	aW = aU
	goto as
at:
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	if aa != 0 {
		goto aA
	}
aB:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aZ)
	a0 = aZ
	goto au
aA:
	aY = 0
	m.StepsLeft = b - 1
	Fn1154(m, aa, 8495374, aY, h+8, 31, aY)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	a4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a4, a4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	a1 = ab + 32
	goto aw
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(a2)+3444))
	if cl == 0 {
		goto aC
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a2)+3440))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.StepsLeft = b - 1
	Fn3524(m, cn, Y)
	a = m.M
	b = m.StepsLeft
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	a3 = co
	goto ay
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	cu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cu
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	cv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cv
	goto E
F:
	a6 = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+568))
	if a7 == 0 {
		ag = a6
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)+296))
	if cw != a7 {
		ag = a6
		goto h
	}
	goto G
H:
	cC = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+1050)) = uint8(cC)
	goto I
J:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+48)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1046)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+66)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1053)) = uint8(cE)
	goto K
L:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1047)) = uint8(cG)
	goto M
N:
	bb = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+568))
	if bc == 0 {
		ai = bb
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba)+296))
	if cR != bc {
		ai = bb
		goto i
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	bh = int32(1) << (uint(32-cU) % 32)
	aj = J
	ak = bh<<2 + J + 8
	bi = bh
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cV) < 2 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bj == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
p:
	bk = bi - 1
	if bk != 0 {
		aj = aj + 4
		ak = ak + 20
		bi = bk
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+1204))
	m.StepsLeft = b - 1
	Fn3111(m, c+1096, bl, cW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = 0
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	am = al
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cY = Fn3110(m, am)
	a = m.M
	b = m.StepsLeft
	bp = 52
	if uint32(cY+bp) < uint32(al+bo*52) {
		am = am + bp
		goto aE
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+60))
	an = cZ
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	c1 = Fn3110(m, c+1100)
	a = m.M
	b = m.StepsLeft
	goto ak
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if bs != 0 {
		goto aF
	}
	bt = br
aG:
	if bt == 0 {
		goto aH
	}
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c8 + (z - c9)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, z)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if da != 0 {
		goto l
	}
	goto al
aF:
	m.StepsLeft = b - 1
	Fn2133(m, bs)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = c7
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto aI
am:
	A = e + 8
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bw != 0 {
		goto aK
	}
	bx = bv
aL:
	if bx == 0 {
		goto aM
	}
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	de = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dd + (B - de)
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, B)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if df != 0 {
		goto aJ
	}
	goto an
aK:
	m.StepsLeft = b - 1
	Fn2133(m, bw)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = dc
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto aN
ao:
	C = e + 16
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bA != 0 {
		goto aP
	}
	bB = bz
aQ:
	if bB == 0 {
		goto aR
	}
aS:
	di = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = di + (D - dj)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, D)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dk != 0 {
		goto aO
	}
	goto ap
aP:
	m.StepsLeft = b - 1
	Fn2133(m, bA)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	bB = dh
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto aS
}
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b4, d, s, aa, t, aC, aD, aE, aF, ab, b5, ac, b6, b, b7, b8 int32
	var ad, p, aG, l, b9, u, v, aH, aI, ca, q, r, cb, w, x, cc int32
	var cd, aJ, ce, y, cf, cg, ch, ci, cj, ck, z, cl, cm, cn, co, cp int32
	var A, B, cq, cr, cs, C, ct, aK, cu, aL, D, cv, cw, cx, cy, ae int32
	var af, E, cz, cA, F, ag, ah, ai, cB, cC, aj, cD, k, n, aM, ak int32
	var aN, al, aO, aP, am, an, cE, aQ, aR, aS, aT, ao, aU, e, f, cF int32
	var aV, cG, aW, cH, aX, cI, aY, cJ, aZ, cK, a0, cL, a1, cM, a2, a3 int32
	var a4, o, a5, a6, ap, a7, aq, a8, a9, ar, as, cN, ba, bb, bc, bd int32
	var at, be, g, h, cO, bf, cP, bg, cQ, bh, cR, bi, cS, bj, cT, bk int32
	var cU, bl, cV, bm, bn, bo, au, av, bp, bq, aw, br, ax, bs, bt, ay int32
	var az, cW, bu, bv, bw, bx, by, bz, i, j, cX, bA, cY, bB, cZ, bC int32
	var c0, bD, c1, bE, c2, bF, c3, bG, c4, bH, bI, bJ, bK, c5, c6, c7 int32
	var bL, bM, aA, G, bN, c8, bO, c9, da, db, bP, dc, dd, bQ, bR, de int32
	var df, dg, dh, di, H, I, dj, dk, J, dl, dm, dn, do, dp, dq, K int32
	var dr, ds, dt, du, dv, L, N, dw, bS, dx, dy, dz, bT, dA, dB, bU int32
	var bV, dC, dD, dE, dF, dG, O, P, dH, dI, Q, dJ, dK, dL, dM, dN int32
	var dO, R, dP, dQ, dR, dS, dT, S, T, dU, bW, dV, dW, dX, bX, dY int32
	var dZ, bY, d0, d1, d2, d3, d4, U, V, d5, d6, W, d7, d8, d9, ea int32
	var eb, ec, X, ed, ee, ef, eg, eh, Y, Z, ei, bZ, b0, b1 int32
	var aB, b2, b3 int64
	_ = b6
	b4 = m.G0
	d = b4 - 160
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = t
	aC = d + 136
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aC
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = t
	aD = d + 96
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aB
	aE = d + 56
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	aF = aa + 8
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = base.B2i32(ab|ac&4096 != 0)
	b = d + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if l2 != b7 {
		goto y
	}
	ad = 1
z:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+392)))
	if aG != 0 {
		goto A
	}
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cd)
	aJ = p + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ + ce<<4
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ad)
	if ad != 0 {
		goto a
	}
	y = base.B2i32(aG == 0)
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y&1 != 0 {
		goto C
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ch == 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ci == cj {
		goto a
	}
E:
	m.StepsLeft = c - 1
	ck = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if ck != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if z == 1 {
		goto F
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cm == 0 {
		goto G
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = cn + 16
	B = co + 4
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if uint32(cp) <= uint32(A) {
		y = z
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cq) <= 1 {
		A = A + 16
		B = B + 4
		goto H
	}
	y = z
	goto f
y:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+92)))
	ad = base.B2i32(s+60 == l2) & base.B2i32(b8 != 0)
	goto z
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cr == 0 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != cv {
		goto J
	}
K:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ae = cw + (cx + cy)
	if ae != 0 {
		goto L
	}
	bJ = 0
M:
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(bK)
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bK)
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aE != bZ {
		goto N
	}
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aD != b0 {
		goto P
	}
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if aC != b1 {
		goto R
	}
S:
	m.G0 = d + 160
	m.StepsLeft = c
	return
A:
	l = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l != 0 {
		goto T
	}
	u = 0
U:
	v = l + u<<2
	aH = v + u<<4
	aI = 0
	if l == aI {
		w = aI
		x = v
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(ca) {
		goto V
	}
	q = u<<2 + l + 16
	r = l + 4
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aH) <= uint32(q) {
		w = r
		x = q
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cb) < 2 {
		q = q + 16
		r = r + 4
		goto W
	}
	w = r
	x = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = 0
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+25)) = 0
	goto B
T:
	u = int32(1) << (uint(32-b9) % 32)
	goto U
V:
	w = l
	x = v
	goto g
a:
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto X
C:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cf != cg {
		goto E
	}
	goto a
F:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl + 16
	y = z
	goto f
Y:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8605043
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto o
p:
	if aA != 0 {
		goto aa
	}
	bN = bM
ab:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+12)))
	switch c8 {
	case 0, 1, 2, 3, 10, 11, 14:
		goto q
	case 4, 8, 12, 13, 15, 16:
		goto ac
	case 5:
		goto ad
	case 6, 7:
		goto ae
	case 9, 17, 18, 19:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab|ac&4096 != 0 {
		goto af
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+13)))
	bL = c7 << 30
ag:
	bM = D
	aA = 0
	G = bL | c6
	goto p
I:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cs == 0 {
		goto ah
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == ct {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if ab|ac&4096 != 0 {
		goto ai
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+13)))
	aL = cu<<30 | aK
aj:
	bM = 0
	aA = C
	G = aL
	goto p
ah:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aL = aK | 1073741824
	goto aj
L:
	af = ae << 2
	E = af + 16
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if uint32(cz) < uint32(E) {
		goto ak
	}
	F = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if F == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ah = (0-ag)&7 + ag
	ai = ah + E
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cB) < uint32(ai))|base.B2i32(uint32(ai) < uint32(ag)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	if ah != 0 {
		k = ah
		goto s
	}
r:
	m.StepsLeft = c - 1
	cC = Fn2611(m, aF, E)
	a = m.M
	c = m.StepsLeft
	aj = cC
al:
	if aj != 0 {
		k = aj
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(cD)
	goto o
s:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(k))) = b3
	n = k + 16
	if af != 0 {
		goto am
	}
an:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aM == 0 {
		o = n
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aN = aM << 2
	al = aN - 4
	aO = 28
	if al&aO != aO {
		goto ao
	}
	ao = n
	aU = ak
ap:
	if uint32(al) < 28 {
		o = ao
		goto t
	}
	e = ao
	f = aU
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	aV = 4
	cG = *(*int32)(unsafe.Add(a, uint32(f+aV)))
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = cG
	aW = 8
	cH = *(*int32)(unsafe.Add(a, uint32(f+aW)))
	*(*int32)(unsafe.Add(a, uint32(e+aW))) = cH
	aX = 12
	cI = *(*int32)(unsafe.Add(a, uint32(f+aX)))
	*(*int32)(unsafe.Add(a, uint32(e+aX))) = cI
	aY = 16
	cJ = *(*int32)(unsafe.Add(a, uint32(f+aY)))
	*(*int32)(unsafe.Add(a, uint32(e+aY))) = cJ
	aZ = 20
	cK = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	*(*int32)(unsafe.Add(a, uint32(e+aZ))) = cK
	a0 = 24
	cL = *(*int32)(unsafe.Add(a, uint32(f+a0)))
	*(*int32)(unsafe.Add(a, uint32(e+a0))) = cL
	a1 = 28
	cM = *(*int32)(unsafe.Add(a, uint32(f+a1)))
	*(*int32)(unsafe.Add(a, uint32(e+a1))) = cM
	a2 = 32
	a3 = e + a2
	a4 = f + a2
	if a4 != ak+aN {
		e = a3
		f = a4
		goto aq
	}
	o = a3
t:
	a5 = int32(uint32(o-n) >> 2)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if a6 != 0 {
		goto ar
	}
	av = o
	bp = a5
as:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bq == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	br = bq << 2
	ax = br - 4
	bs = 28
	if ax&bs == bs {
		goto at
	}
	bt = 0 - (int32(uint32(ax)>>2)+1)&7
	ay = av
	az = aw
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cW
	bu = 4
	bv = ay + bu
	bw = az + bu
	bx = bt + 1
	if bx != 0 {
		bt = bx
		ay = bv
		az = bw
		goto au
	}
	by = bv
	bz = bw
av:
	if uint32(ax) < 28 {
		goto u
	}
	i = by
	j = bz
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	bA = 4
	cY = *(*int32)(unsafe.Add(a, uint32(j+bA)))
	*(*int32)(unsafe.Add(a, uint32(i+bA))) = cY
	bB = 8
	cZ = *(*int32)(unsafe.Add(a, uint32(j+bB)))
	*(*int32)(unsafe.Add(a, uint32(i+bB))) = cZ
	bC = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(j+bC)))
	*(*int32)(unsafe.Add(a, uint32(i+bC))) = c0
	bD = 16
	c1 = *(*int32)(unsafe.Add(a, uint32(j+bD)))
	*(*int32)(unsafe.Add(a, uint32(i+bD))) = c1
	bE = 20
	c2 = *(*int32)(unsafe.Add(a, uint32(j+bE)))
	*(*int32)(unsafe.Add(a, uint32(i+bE))) = c2
	bF = 24
	c3 = *(*int32)(unsafe.Add(a, uint32(j+bF)))
	*(*int32)(unsafe.Add(a, uint32(i+bF))) = c3
	bG = 28
	c4 = *(*int32)(unsafe.Add(a, uint32(j+bG)))
	*(*int32)(unsafe.Add(a, uint32(i+bG))) = c4
	bH = 32
	bI = j + bH
	if bI != aw+br {
		i = i + bH
		j = bI
		goto aw
	}
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	bJ = k
	goto M
ak:
	m.StepsLeft = c - 1
	cA = Fn2612(m, aF, E)
	a = m.M
	c = m.StepsLeft
	aj = cA
	goto al
am:
	base.MemoryFill(m, n, int32(0), af)
	goto an
ao:
	aP = 0 - (int32(uint32(al)>>2)+1)&7
	am = n
	an = ak
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cE
	aQ = 4
	aR = am + aQ
	aS = an + aQ
	aT = aP + 1
	if aT != 0 {
		aP = aT
		am = aR
		an = aS
		goto ax
	}
	ao = aR
	aU = aS
	goto ap
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a7 = a6 << 2
	aq = a7 - 4
	a8 = 28
	if aq&a8 == a8 {
		goto ay
	}
	a9 = 0 - (int32(uint32(aq)>>2)+1)&7
	ar = o
	as = ap
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	ba = 4
	bb = ar + ba
	bc = as + ba
	bd = a9 + 1
	if bd != 0 {
		a9 = bd
		ar = bb
		as = bc
		goto az
	}
	at = bb
	be = bc
aA:
	if 28 <= uint32(aq) {
		goto aB
	}
	au = at
aC:
	av = au
	bp = int32(uint32(au-n) >> 2)
	goto as
ay:
	at = o
	be = ap
	goto aA
aB:
	g = at
	h = be
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	bf = 4
	cP = *(*int32)(unsafe.Add(a, uint32(h+bf)))
	*(*int32)(unsafe.Add(a, uint32(g+bf))) = cP
	bg = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(h+bg)))
	*(*int32)(unsafe.Add(a, uint32(g+bg))) = cQ
	bh = 12
	cR = *(*int32)(unsafe.Add(a, uint32(h+bh)))
	*(*int32)(unsafe.Add(a, uint32(g+bh))) = cR
	bi = 16
	cS = *(*int32)(unsafe.Add(a, uint32(h+bi)))
	*(*int32)(unsafe.Add(a, uint32(g+bi))) = cS
	bj = 20
	cT = *(*int32)(unsafe.Add(a, uint32(h+bj)))
	*(*int32)(unsafe.Add(a, uint32(g+bj))) = cT
	bk = 24
	cU = *(*int32)(unsafe.Add(a, uint32(h+bk)))
	*(*int32)(unsafe.Add(a, uint32(g+bk))) = cU
	bl = 28
	cV = *(*int32)(unsafe.Add(a, uint32(h+bl)))
	*(*int32)(unsafe.Add(a, uint32(g+bl))) = cV
	bm = 32
	bn = g + bm
	bo = h + bm
	if bo != ap+a7 {
		g = bn
		h = bo
		goto aD
	}
	au = bn
	goto aC
at:
	by = av
	bz = aw
	goto av
af:
	bL = 1073741824
	goto ag
h:
	goto Z
q:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bY == 1 {
		goto aE
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if d1 == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = d2 + 16
	V = d3 + 4
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if uint32(d4) <= uint32(U) {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(d5) < 2 {
		U = U + 16
		V = V + 4
		goto aF
	}
v:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if d6 != 0 {
		goto c
	}
	W = bY
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if W&1 != 0 {
		goto aG
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if d9 == 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ea == eb {
		goto c
	}
aH:
	m.StepsLeft = c - 1
	ec = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if ec != 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if X == 1 {
		goto aI
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ee == 0 {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = ef + 16
	Z = eg + 4
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if uint32(eh) <= uint32(Y) {
		W = X
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ei) <= 1 {
		Y = Y + 16
		Z = Z + 4
		goto aJ
	}
	W = X
	goto j
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bW == dV {
		goto aK
	}
	bX = bW
aL:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(dY+bX<<2))) = G
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ + 1
	goto q
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+88))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if bS == dx {
		goto aM
	}
	bT = bS
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(dA+bT<<2))) = G
	dB = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dB + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bV == bU {
		goto aO
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dD == 0 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = dE + 16
	P = dF + 4
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if uint32(dG) <= uint32(O) {
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dH) < 2 {
		O = O + 16
		P = P + 4
		goto aP
	}
w:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if dI != 0 {
		goto d
	}
	Q = bV
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q&1 != 0 {
		goto aQ
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dL == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dM == dN {
		goto d
	}
aR:
	m.StepsLeft = c - 1
	dO = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if dO != 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if R == 1 {
		goto aS
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dQ == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = dR + 16
	T = dS + 4
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if uint32(dT) <= uint32(S) {
		Q = R
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dU) <= 1 {
		S = S + 16
		T = T + 4
		goto aT
	}
	Q = R
	goto l
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+128))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if bO == c9 {
		goto aU
	}
	bP = bO
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(dc+bP<<2))) = G
	dd = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = dd + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bR == bQ {
		goto aW
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if df == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = dg + 16
	I = dh + 4
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if uint32(di) <= uint32(H) {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(dj) < 2 {
		H = H + 16
		I = I + 4
		goto aX
	}
x:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if dk != 0 {
		goto e
	}
	J = bR
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if J&1 != 0 {
		goto aY
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dn == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if do == dp {
		goto e
	}
aZ:
	m.StepsLeft = c - 1
	dq = Fn2621(m, b)
	a = m.M
	c = m.StepsLeft
	if dq != 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if K == 1 {
		goto a0
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ds == 0 {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = dt + 16
	N = du + 4
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if uint32(dv) <= uint32(L) {
		J = K
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(dw) <= 1 {
		L = L + 16
		N = N + 4
		goto a1
	}
	J = K
	goto n
aa:
	bN = aA
	goto ab
aU:
	m.StepsLeft = c - 1
	da = Fn2730(m, d+120, 1)
	a = m.M
	c = m.StepsLeft
	if da == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bP = db
	goto aV
m:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = de + 16
	goto x
e:
	goto b
aY:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dl != dm {
		goto aZ
	}
	goto e
a0:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + 16
	J = K
	goto n
aM:
	m.StepsLeft = c - 1
	dy = Fn2730(m, d+80, 1)
	a = m.M
	c = m.StepsLeft
	if dy == 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bT = dz
	goto aN
k:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dC + 16
	goto w
d:
	goto b
aQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dJ != dK {
		goto aR
	}
	goto d
aS:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP + 16
	Q = R
	goto l
aK:
	m.StepsLeft = c - 1
	dW = Fn2730(m, d+40, 1)
	a = m.M
	c = m.StepsLeft
	if dW == 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bX = dX
	goto aL
i:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0 + 16
	goto v
c:
	goto b
aG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d7 != d8 {
		goto aH
	}
	goto c
aI:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed + 16
	W = X
	goto j
N:
	m.StepsLeft = c - 1
	Fn1062(m, bZ)
	a = m.M
	c = m.StepsLeft
	goto O
P:
	m.StepsLeft = c - 1
	Fn1062(m, b0)
	a = m.M
	c = m.StepsLeft
	goto Q
R:
	m.StepsLeft = c - 1
	Fn1062(m, b1)
	a = m.M
	c = m.StepsLeft
	goto S
}
func Fn2969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, bi, bj, c, O, bk, j, bl, z, P, Q, R, bm, S, bn, bo int32
	var k, A, T, U, V, bp, W, bq, br, l, B, X, Y, Z, bs, aa int32
	var bt, C, bu, bv, bw, ab, ac, ad, ae, af, n, o, bx, ag, ah, by int32
	var bz, ai, aj, ak, al, e, f, bA, am, an, bB, bC, ao, ap, aq, ar int32
	var as, D, E, bD, at, au, bE, bF, av, aw, ax, ay, az, p, q, bG int32
	var aA, aB, bH, bI, aC, aD, aE, bJ, aF, bK, bL, bM, aG, aH, aI, F int32
	var G, aJ, aK, bN, bO, aL, aM, aN, r, s, aO, aP, aQ, aR, bP, bQ int32
	var aS, aT, aU, w, x, aV, aW, bR, bS, bT, bU, bV, bW, aX, bX, aY int32
	var bY, y, bZ, b0, d, b1, g, aZ, b2, b3, h, a0, b4, b5, i, a1 int32
	var b6, b7, H, b8, b9, a2, a3, a4, ca, cb, t, cc, I, a5, a6, a7 int32
	var cd, a8, ce, cf, u, J, a9, ba, bb, cg, bc, ch, ci, v, K, bd int32
	var be, bf, cj, bg, ck, L int32
	var N, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bj
	c = l0 + 8
	O = 512
	bk = m.G0
	j = bk - 16
	m.G0 = j
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bl != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			z = *(*int32)(unsafe.Add(a, uint32(c)))
			P = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = P
			Q = *(*int32)(unsafe.Add(a, uint32(z)))
			*(*int32)(unsafe.Add(a, uint32(z))) = P
			R = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = Q
			if R != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, R)
				a = m.M
				b = m.StepsLeft
				bm = *(*int32)(unsafe.Add(a, uint32(c)))
				S = bm
			} else {
				S = Q
			}
			if S == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, z)
			a = m.M
			b = m.StepsLeft
			bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if bn != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != 0 {
		k = l0 + 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			A = *(*int32)(unsafe.Add(a, uint32(k)))
			T = 0
			*(*int32)(unsafe.Add(a, uint32(k))) = T
			U = *(*int32)(unsafe.Add(a, uint32(A)))
			*(*int32)(unsafe.Add(a, uint32(A))) = T
			V = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = U
			if V != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, V)
				a = m.M
				b = m.StepsLeft
				bp = *(*int32)(unsafe.Add(a, uint32(k)))
				W = bp
			} else {
				W = U
			}
			if W == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, A)
			a = m.M
			b = m.StepsLeft
			bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if bq != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if br != 0 {
		l = l0 + 24
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			B = *(*int32)(unsafe.Add(a, uint32(l)))
			X = 0
			*(*int32)(unsafe.Add(a, uint32(l))) = X
			Y = *(*int32)(unsafe.Add(a, uint32(B)))
			*(*int32)(unsafe.Add(a, uint32(B))) = X
			Z = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = Y
			if Z != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, Z)
				a = m.M
				b = m.StepsLeft
				bs = *(*int32)(unsafe.Add(a, uint32(l)))
				aa = bs
			} else {
				aa = Y
			}
			if aa == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, B)
			a = m.M
			b = m.StepsLeft
			bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if bt != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.G0 = j + 16
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bu
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bw
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ac = l1 + 76
	if ab == ac {
		ad = l0 + 76
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		if ae == 0 {
		} else {
			af = *(*int32)(unsafe.Add(a, uint32(l1)+64))
			n = ad
			o = af
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bx = *(*int32)(unsafe.Add(a, uint32(o)+16))
				*(*int32)(unsafe.Add(a, uint32(n)+16)) = bx
				cl = *(*int64)(unsafe.Add(a, uint32(o)+8))
				*(*int64)(unsafe.Add(a, uint32(n)+8)) = cl
				cm = *(*int64)(unsafe.Add(a, uint32(o)))
				*(*int64)(unsafe.Add(a, uint32(n))) = cm
				ag = 20
				ah = o + ag
				if uint32(ah) < uint32(af+ae*20) {
					n = n + ag
					o = ah
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ab
		*(*int32)(unsafe.Add(a, uint32(l1)+64)) = ac
		*(*int64)(unsafe.Add(a, uint32(l1)+68)) = 4294967296
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bz
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ai == 36 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 36
		aj = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		if aj == 0 {
		} else {
			ak = *(*int32)(unsafe.Add(a, uint32(l1)+96))
			al = 36
			e = ak
			f = al
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
				*(*int32)(unsafe.Add(a, uint32(f)+32)) = bA
				cn = *(*int64)(unsafe.Add(a, uint32(e)+24))
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = cn
				co = *(*int64)(unsafe.Add(a, uint32(e)+16))
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = co
				cp = *(*int64)(unsafe.Add(a, uint32(e)+8))
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
				cq = *(*int64)(unsafe.Add(a, uint32(e)))
				*(*int64)(unsafe.Add(a, uint32(f))) = cq
				am = 36
				an = e + am
				if uint32(an) < uint32(ak+aj*al) {
					e = an
					f = f + am
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ai
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+96)) = 36
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bC
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ap = l1 + 120
	if ao == ap {
		aq = l0 + 120
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aq
		ar = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		if ar == 0 {
		} else {
			as = *(*int32)(unsafe.Add(a, uint32(l1)+108))
			D = aq
			E = as
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bD = *(*int32)(unsafe.Add(a, uint32(E)))
				*(*int32)(unsafe.Add(a, uint32(D))) = bD
				at = 4
				au = E + at
				if uint32(au) < uint32(as+ar<<2) {
					D = D + at
					E = au
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ao
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = ap
		*(*int64)(unsafe.Add(a, uint32(l1)+112)) = 34359738368
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bF
	av = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	aw = l1 + 164
	if av == aw {
		ax = l0 + 164
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = ax
		ay = *(*int32)(unsafe.Add(a, uint32(l1)+156))
		if ay == 0 {
		} else {
			az = *(*int32)(unsafe.Add(a, uint32(l1)+152))
			p = ax
			q = az
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bG = *(*int32)(unsafe.Add(a, uint32(q)+16))
				*(*int32)(unsafe.Add(a, uint32(p)+16)) = bG
				cr = *(*int64)(unsafe.Add(a, uint32(q)+8))
				*(*int64)(unsafe.Add(a, uint32(p)+8)) = cr
				cs = *(*int64)(unsafe.Add(a, uint32(q)))
				*(*int64)(unsafe.Add(a, uint32(p))) = cs
				aA = 20
				aB = q + aA
				if uint32(aB) < uint32(az+ay*20) {
					p = p + aA
					q = aB
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = av
		*(*int32)(unsafe.Add(a, uint32(l1)+152)) = aw
		*(*int64)(unsafe.Add(a, uint32(l1)+156)) = 4294967296
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = bI
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	aD = l1 + 196
	if aC == aD {
		aE = l0 + 196
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aE
		bJ = *(*int32)(unsafe.Add(a, uint32(l1)+188))
		aF = bJ << 2
		if aF == 0 {
		} else {
			bK = *(*int32)(unsafe.Add(a, uint32(l1)+184))
			base.MemoryCopy(m, aE, bK, aF)
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aC
		*(*int32)(unsafe.Add(a, uint32(l1)+184)) = aD
		*(*int64)(unsafe.Add(a, uint32(l1)+188)) = 4294967296
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = bM
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if aG == 8 {
		*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 8
		aH = *(*int32)(unsafe.Add(a, uint32(l1)+204))
		if aH == 0 {
		} else {
			aI = *(*int32)(unsafe.Add(a, uint32(l1)+200))
			F = aI
			G = 8
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ct = *(*int64)(unsafe.Add(a, uint32(F)))
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				aJ = 8
				aK = F + aJ
				if uint32(aK) < uint32(aI+aH<<3) {
					F = aK
					G = G + aJ
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+200)) = aG
		*(*int32)(unsafe.Add(a, uint32(l1)+208)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+200)) = 8
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = bO
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if aL == 16 {
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 16
		aM = *(*int32)(unsafe.Add(a, uint32(l1)+216))
		if aM == 0 {
		} else {
			aN = *(*int32)(unsafe.Add(a, uint32(l1)+212))
			r = aN
			s = 16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aO = 8
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(r+aO))))
				*(*uint8)(unsafe.Add(a, uint32(s+aO))) = uint8(aP)
				if aP == 0 {
					cu = *(*int64)(unsafe.Add(a, uint32(r)))
					*(*int64)(unsafe.Add(a, uint32(s))) = cu
				} else {
					cv = *(*int64)(unsafe.Add(a, uint32(r)))
					*(*int64)(unsafe.Add(a, uint32(s))) = cv
				}
				aQ = 16
				aR = r + aQ
				if uint32(aR) < uint32(aN+aM<<4) {
					r = aR
					s = s + aQ
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = aL
		*(*int32)(unsafe.Add(a, uint32(l1)+220)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+212)) = 16
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bQ
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if aS == 16 {
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 16
		aT = *(*int32)(unsafe.Add(a, uint32(l1)+228))
		if aT == 0 {
		} else {
			aU = *(*int32)(unsafe.Add(a, uint32(l1)+224))
			w = aU
			x = 16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				cw = *(*int64)(unsafe.Add(a, uint32(w)+8))
				*(*int64)(unsafe.Add(a, uint32(x)+8)) = cw
				cx = *(*int64)(unsafe.Add(a, uint32(w)))
				*(*int64)(unsafe.Add(a, uint32(x))) = cx
				aV = 16
				aW = w + aV
				if uint32(aW) < uint32(aU+aT<<4) {
					w = aW
					x = x + aV
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aS
		*(*int32)(unsafe.Add(a, uint32(l1)+232)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 16
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bR
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = cy
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bU
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 0
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = cz&-256 + 286
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = bW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if aX == 4 {
		*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 4
		bX = *(*int32)(unsafe.Add(a, uint32(l1)+276))
		aY = bX << 2
		if aY == 0 {
		} else {
			bY = *(*int32)(unsafe.Add(a, uint32(l1)+272))
			base.MemoryCopy(m, int32(4), bY, aY)
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+272)) = aX
		*(*int32)(unsafe.Add(a, uint32(l1)+280)) = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+272)) = 4
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = y
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l1)+288)) = y
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = b0
	*(*int32)(unsafe.Add(a, uint32(l1)+292)) = y
	d = l1 + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if g != 0 {
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
			aZ = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = 0
			if aZ != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aZ)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b3
	if h != 0 {
		if h != 0 {
			*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
			a0 = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = 0
			if a0 != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, a0)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b5
	if i != 0 {
		if i != 0 {
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
			a1 = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
			if a1 != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, a1)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b9
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(a3) < uint32(a2) {
		a4 = a2
	} else {
		a4 = a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a4
	ca = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	cb = m.G0
	t = cb - 16
	m.G0 = t
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cc != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			I = *(*int32)(unsafe.Add(a, uint32(d)))
			a5 = 0
			*(*int32)(unsafe.Add(a, uint32(d))) = a5
			a6 = *(*int32)(unsafe.Add(a, uint32(I)))
			*(*int32)(unsafe.Add(a, uint32(I))) = a5
			a7 = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = a6
			if a7 != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, a7)
				a = m.M
				b = m.StepsLeft
				cd = *(*int32)(unsafe.Add(a, uint32(d)))
				a8 = cd
			} else {
				a8 = a6
			}
			if a8 == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, I)
			a = m.M
			b = m.StepsLeft
			ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if ce != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cf != 0 {
		u = l1 + 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = *(*int32)(unsafe.Add(a, uint32(u)))
			a9 = 0
			*(*int32)(unsafe.Add(a, uint32(u))) = a9
			ba = *(*int32)(unsafe.Add(a, uint32(J)))
			*(*int32)(unsafe.Add(a, uint32(J))) = a9
			bb = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = ba
			if bb != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, bb)
				a = m.M
				b = m.StepsLeft
				cg = *(*int32)(unsafe.Add(a, uint32(u)))
				bc = cg
			} else {
				bc = ba
			}
			if bc == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, J)
			a = m.M
			b = m.StepsLeft
			ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if ch != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ci != 0 {
		v = l1 + 24
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			K = *(*int32)(unsafe.Add(a, uint32(v)))
			bd = 0
			*(*int32)(unsafe.Add(a, uint32(v))) = bd
			be = *(*int32)(unsafe.Add(a, uint32(K)))
			*(*int32)(unsafe.Add(a, uint32(K))) = bd
			bf = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = be
			if bf != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, bf)
				a = m.M
				b = m.StepsLeft
				cj = *(*int32)(unsafe.Add(a, uint32(v)))
				bg = cj
			} else {
				bg = be
			}
			if bg == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, K)
			a = m.M
			b = m.StepsLeft
			ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
			if ck != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = c
	m.StepsLeft = b
	return l0
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, a6, a7, a8, a9, A, e, dw, dx, ba, B, dy, bb, dz, bc, dA int32
	var j, dB, bd, dC, g, be, bf, bg, bh, ab, dD, u, ac, bi, bj, ad int32
	var bk, bl, ae, dE, af, dF, C, bm, dG, bn, dH, ag, ah, bo, D, E int32
	var bp, bq, F, br, dI, bs, dJ, dK, bt, ai, aj, G, H, bu, bv, bw int32
	var dL, bx, by, bz, ak, v, dM, bA, dN, I, dO, bB, bC, dP, al, dQ int32
	var am, dR, bD, bE, bF, dS, dT, k, bG, w, dU, J, an, dV, dW, bH int32
	var dX, bI, s, x, bJ, ao, bK, ap, aq, bL, bM, bN, ar, bO, bP, bQ int32
	var as, K, bR, bS, bT, bU, L, dY, bV, at, dZ, bW, bX, d, N, d0 int32
	var au, bY, bZ, d1, d2, d3, b0, d4, b1, d5, av, d6, aw, b2, d7, d8 int32
	var d9, b3, ea, eb, ec, ax, ed, ee, O, ef, eg, b4, ay, b5, b6, eh int32
	var ei, f, ej, b7, n, b8, ek, el, em, en, eo, b9, ep, eq, er, es int32
	var az, ca, cb, et, cc, eu, ev, cd, ew, ex, aA, ey, aB, aC, ce, cf int32
	var ez, eA, cg, eB, eC, aD, ch, ci, eD, eE, h, aE, cj, eF, eG, eH int32
	var eI, eJ, ck, eK, eL, eM, aF, eN, cl, eO, P, aG, cm, cn, co, Q int32
	var eP, cp, eQ, cq, eR, l, eS, cr, eT, i, cs, ct, cu, cv, aH, eU int32
	var y, aI, cw, cx, aJ, cy, cz, aK, eV, aL, eW, R, cA, eX, cB, eY int32
	var aM, aN, cC, S, T, cD, cE, U, cF, eZ, cG, e0, e1, cH, aO, aP int32
	var V, W, cI, cJ, cK, e2, cL, cM, cN, aQ, z, e3, cO, e4, X, e5 int32
	var cP, aR, e6, cQ, c, e7, e8, cR, o, cS, e9, fa, fb, fc, fd, cT int32
	var fe, ff, fg, fh, aS, cU, cV, fi, cW, fj, fk, cX, fl, fm, aT, fn int32
	var aU, fo, fp, fq, cY, p, cZ, fr, fs, ft, fu, fv, c0, fw, fx, fy int32
	var fz, aV, c1, c2, fA, c3, fB, fC, c4, fD, fE, aW, fF, aX, fG, aY int32
	var t, c5, fH, c6, c7, c8, fI, fJ, c9, q, da, fK, fL, fM, fN, fO int32
	var db, fP, fQ, fR, fS, aZ, dc, dd, fT, de, fU, fV, df, fW, fX, a0 int32
	var fY, a1, dg, fZ, f0, a2, dh, f1, f2, f3, f4, f5, di, f6, f7, dj int32
	var f8, f9, dk, r, dl, ga, gb, gc, gd, ge, dm, gf, gg, gh, gi, a3 int32
	var dn, do, gj, dp, gk, gl, dq, gm, gn, a4, gp, a5, dr, gq, Y, gr int32
	var gs, Z, gt int32
	var gu, gv, gw, gx, ds, gy, gz, dt, du, dv, gA, gB, gC, gD int64
	_, _, _, _, _ = et, fi, fA, fT, gj
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto x
	}
	a6 = aa + 420
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if l2 != 0 {
		goto z
	}
	a8 = aa + 416
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if l1 != a9 {
		goto B
	}
	P = aa
	aG = a7
C:
	if l1 != 0 {
		goto D
	}
	cm = P + 412
E:
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn != aG {
		goto F
	}
	c = P
G:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch e7 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
b:
	m.StepsLeft = b
	return 1
x:
	a6 = l2 + 12
	goto y
c:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gs = m.G0
	Z = gs - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	m.StepsLeft = b - 1
	gt = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = gt
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dr = 0
	gq = m.G0
	Y = gq - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	m.StepsLeft = b - 1
	gr = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = gr
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
z:
	a8 = l2 + 4
	goto A
B:
	A = a7
	e = a9
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dw != A {
		goto O
	}
	am = A
P:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch dR - 7 {
	case 0:
		goto Q
	default:
	case 3:
		goto R
	case 4:
		goto S
	case 8:
		goto T
	}
f:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cl != l1 {
		A = am
		e = cl
		goto N
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = eO
	aG = am
	goto C
O:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = dx
	B = A
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dy = Fn3103(m, B, ba, 1)
	a = m.M
	b = m.StepsLeft
	if dy == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bb != 0 {
		goto V
	}
	bc = -1
W:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+212))
	dC = *(*int32)(unsafe.Add(a, uint32(j)+216))
	if bd == dC {
		goto X
	}
	bA = bd
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(j)+208))
	I = dN + bA<<4
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	dO = *(*int32)(unsafe.Add(a, uint32(j)+212))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = dO + bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = *(*int32)(unsafe.Add(a, uint32(bC)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dP - bB
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al != dQ {
		ba = bC
		B = al
		goto U
	}
	am = al
	goto P
V:
	dz = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	bc = dz
	goto W
X:
	g = j + 204
	be = 1
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bf == 16 {
		goto Z
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u == 0 {
		goto aa
	}
	if 67108863 < uint32(u) {
		goto ab
	}
	ac = 1
	bi = u << 5
	bj = u
	ad = u<<(uint(ac)%32) | base.B2i32(15 < uint32(ac<<(uint(0-base.I32_clz(bi-ac))%32)-bi))
ac:
	bk = ad << 4
	m.StepsLeft = b - 1
	bl = Fn1061(m, bk)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		bt = bj
		ai = bf
		aj = bl
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae&1 != 0 {
		goto ad
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+73)) = uint8(dE)
	v = 0
d:
	if v == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)+212))
	bA = dM
	goto Y
g:
	v = ak
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	ak = 1
	goto g
k:
	if bt == 0 {
		goto ae
	}
	G = aj
	H = ai
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = gx
	bu = 16
	bv = H + bu
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bv) < uint32(bw+dL<<4) {
		G = G + bu
		H = bv
		goto af
	}
	bx = bw
ag:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	by = aj
	bz = ad
	goto l
ad:
	F = 0
	br = ae & -2
	dI = *(*int32)(unsafe.Add(a, uint32(br)+112))
	m.StepsLeft = b - 1
	bs = Fn5610(m, dI, F, bk, F, br)
	a = m.M
	b = m.StepsLeft
	if bs == F {
		ak = F
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = dJ
	ai = dK
	aj = bs
	goto k
m:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bo != 0 {
		goto ah
	}
ai:
	by = ah
	bz = be
	goto l
aj:
	C = 0
	bm = ab & -2
	dG = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	m.StepsLeft = b - 1
	bn = Fn5610(m, dG, C, 16, C, bm)
	a = m.M
	b = m.StepsLeft
	if bn == C {
		ak = C
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j+208)))
	ag = dH
	ah = bn
	goto m
Z:
	bg = 16
	m.StepsLeft = b - 1
	bh = Fn1061(m, bg)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		ag = bg
		ah = bh
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&1 != 0 {
		goto aj
	}
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+73)) = uint8(dD)
	v = 0
	goto d
ab:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af&1 != 0 {
		goto ak
	}
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+74)) = uint8(dF)
	v = 0
	goto d
aa:
	bj = 0
	ad = be
	goto ac
ak:
	m.StepsLeft = b - 1
	Fn6732(m, af&-2)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto d
ah:
	D = ah
	E = ag
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = gv
	bp = 16
	bq = E + bp
	if uint32(bq) < uint32(ag+bo<<4) {
		D = D + bp
		E = bq
		goto al
	}
	goto ai
ae:
	bx = ai
	goto ag
R:
	dv = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if dv&1095216660480 == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	ci = base.I32_wrap_i64(dv)
	if ch != ci {
		goto am
	}
	h = aD
an:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cj = aE + 1
	if cj < 0 {
		goto ao
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aE == eH {
		goto ap
	}
	ck = cj
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ck
	eK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eL = 99
	*(*uint8)(unsafe.Add(a, uint32(eK+aE))) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(h)+184))
	aF = eM - 2
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = aF
	eN = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(aF) <= uint32(eN) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = aF
	goto f
S:
	du = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if du&1095216660480 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+184))
	cf = base.I32_wrap_i64(du)
	if ce != cf {
		goto ar
	}
	cg = aC
as:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	eC = Fn3106(m, e, cg, l1, eB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return eC
T:
	dt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if dt&1095216660480 == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+184))
	b6 = base.I32_wrap_i64(dt)
	if b5 != b6 {
		goto at
	}
	f = ay
au:
	ej = 153
	b7 = e + 28
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b8 = n + 5
	if b8 < 0 {
		goto av
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(em-n) <= 4 {
		goto aw
	}
	b9 = b8
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b9
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ep&1 != 0 {
		goto ay
	}
az:
	er = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(er+n))) = uint8(ej)
	es = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b7)))
	if az != -1 {
		goto aA
	}
	cb = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(n+es)+1)) = cb
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	et = 25498184
	cc = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= cc {
		cd = cc
		goto aC
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu+n)+1)))
	cd = ev + 2
aC:
	ew = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+184))
	aA = ew + (ex - cd)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aA
	ey = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(ey) < uint32(aA) {
		goto aD
	}
aE:
	aB = 1
n:
	m.StepsLeft = b
	return aB
Q:
	ds = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if ds&1095216660480 == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+184))
	bF = base.I32_wrap_i64(ds)
	if bE != bF {
		goto aF
	}
aG:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if dT != 0 {
		goto f
	}
	k = e + 32
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if w != 0 {
		goto aH
	}
aI:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if dX == w {
		goto aJ
	}
	bV = w
aK:
	at = bV + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = at
	if at == 0 {
		goto M
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	bW = dZ + at<<3
	*(*int32)(unsafe.Add(a, uint32(bW-4))) = bG
	*(*int32)(unsafe.Add(a, uint32(bW-8))) = l1
	bX = w
aL:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 0
	m.StepsLeft = b - 1
	d0 = Fn3000(m, d, base.F64_convert_i32_u(bX+1))
	a = m.M
	b = m.StepsLeft
	if d0 == N {
		O = N
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bY = au + 1
	if bY < 0 {
		goto o
	}
	bZ = d + 12
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if au == d1 {
		goto aM
	}
	b0 = bY
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b0
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d4+au))) = uint8(b1)
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	av = d5 + b1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = av
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(d6) < uint32(av) {
		goto aO
	}
aP:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b2 = aw + 1
	if b2 < 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aw == d7 {
		goto aQ
	}
	b3 = b2
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b3
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eb = 2
	*(*uint8)(unsafe.Add(a, uint32(ea+aw))) = uint8(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(d)+184))
	ax = ec + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ax
	ed = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(ed) < uint32(ax) {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	ee = Fn2990(m, d, 153, e+28)
	a = m.M
	b = m.StepsLeft
	O = ee
h:
	b4 = O
aU:
	m.StepsLeft = b
	return b4
aF:
	m.StepsLeft = b - 1
	dS = Fn2994(m, bD, bE-bF)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto a
	}
	goto aG
aH:
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	J = dU
	an = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if dV != l1 {
		goto aW
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dW == bG {
		bX = an
		goto aL
	}
aW:
	bH = an + 1
	if w != bH {
		J = J + 8
		an = bH
		goto aV
	}
	goto aI
aJ:
	bI = 0
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != e+44 {
		goto aX
	}
	bJ = 0
	m.StepsLeft = b - 1
	ao = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if ao == bJ {
		L = bJ
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bK != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
a0:
	bU = 1
a1:
	L = bU
i:
	if L == 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bV = dY
	goto aK
p:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	goto a0
a2:
	ar = 1
	bO = 0
	bP = x << 4
	bQ = x<<(uint(ar)%32) | base.B2i32(7 < uint32(ar<<(uint(bO-base.I32_clz(bP-ar))%32)-bP))
	m.StepsLeft = b - 1
	as = Fn1061(m, bQ<<3)
	a = m.M
	b = m.StepsLeft
	if as == bO {
		bU = bI
		goto a1
	}
	K = bI
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int64)(unsafe.Add(a, uint32(K+s)))
	*(*int64)(unsafe.Add(a, uint32(K+as))) = gz
	bR = K + 8
	if uint32(s+bR) < uint32(s+x<<3) {
		K = bR
		goto a3
	}
	bS = bQ
	bT = as
	goto p
a4:
	m.StepsLeft = b - 1
	bN = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		bS = 1
		bT = bN
		goto p
	}
	L = 0
	goto i
aX:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x == 0 {
		goto a4
	}
	if uint32(x) < 134217728 {
		goto a2
	}
	L = 0
	goto i
aY:
	ap = ao
	aq = s
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = gy
	bL = 8
	bM = aq + bL
	if uint32(bM) < uint32(s+bK<<3) {
		ap = ap + bL
		aq = bM
		goto a5
	}
	goto aZ
o:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(ef)+74)) = uint8(eg)
	b4 = 0
	goto aU
aM:
	m.StepsLeft = b - 1
	d2 = Fn2959(m, bZ, 1)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		O = N
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = d3 + 1
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = av
	goto aP
aQ:
	m.StepsLeft = b - 1
	d8 = Fn2959(m, bZ, 1)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		O = N
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = d9 + 1
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ax
	goto aT
at:
	m.StepsLeft = b - 1
	eh = Fn2994(m, ay, b5-b6)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ei
	goto au
av:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+4))
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(ek)+74)) = uint8(el)
	aB = 0
	goto n
aw:
	m.StepsLeft = b - 1
	en = Fn2959(m, f+12, 5)
	a = m.M
	b = m.StepsLeft
	if en != 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(f)+20))
		b9 = eo + 5
		goto ax
	}
	aB = 0
	goto n
ay:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = eq + 1
	goto az
a6:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ca = az - n
	if base.B2i32(ca < az) != base.B2i32(0 < n) {
		goto a6
	}
	cb = ca
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = aA
	goto aE
ar:
	m.StepsLeft = b - 1
	ez = Fn2994(m, aC, ce-cf)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = eA
	goto as
am:
	m.StepsLeft = b - 1
	eD = Fn2994(m, aD, ch-ci)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = eE
	goto an
ao:
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(eF)+74)) = uint8(eG)
	goto a
ap:
	m.StepsLeft = b - 1
	eI = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ck = eJ + 1
	goto aq
D:
	cm = l1 + 12
	goto E
F:
	co = P
	Q = aG
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eP = Fn3103(m, Q, co, 1)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if cp != 0 {
		goto a8
	}
	cq = -1
a9:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+212))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if cr == eT {
		goto ba
	}
	cO = cr
bb:
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+208))
	X = e4 + cO<<4
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+212))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(l)+212)) = e5 + cP
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e6 - cP
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if cQ != cn {
		co = aR
		Q = cQ
		goto a7
	}
	c = aR
	goto G
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	cq = eQ
	goto a9
ba:
	i = l + 204
	cs = 1
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ct == 16 {
		goto bc
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if y == 0 {
		goto bd
	}
	if 67108863 < uint32(y) {
		goto be
	}
	aI = 1
	cw = y << 5
	cx = y
	aJ = y<<(uint(aI)%32) | base.B2i32(15 < uint32(aI<<(uint(0-base.I32_clz(cw-aI))%32)-cw))
bf:
	cy = aJ << 4
	m.StepsLeft = b - 1
	cz = Fn1061(m, cy)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		cH = cx
		aO = ct
		aP = cz
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK&1 != 0 {
		goto bg
	}
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+73)) = uint8(eV)
	z = 0
e:
	if z == 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+212))
	cO = e3
	goto bb
j:
	z = aQ
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cM
	aQ = 1
	goto j
q:
	if cH == 0 {
		goto bh
	}
	V = aP
	W = aO
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(V))) = gD
	cI = 16
	cJ = W + cI
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(cJ) < uint32(cK+e2<<4) {
		V = V + cI
		W = cJ
		goto bi
	}
	cL = cK
bj:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	cM = aP
	cN = aJ
	goto r
bg:
	U = 0
	cF = aK & -2
	eZ = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	m.StepsLeft = b - 1
	cG = Fn5610(m, eZ, U, cy, U, cF)
	a = m.M
	b = m.StepsLeft
	if cG == U {
		aQ = U
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cH = e0
	aO = e1
	aP = cG
	goto q
s:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cC != 0 {
		goto bk
	}
bl:
	cM = aN
	cN = cs
	goto r
bm:
	R = 0
	cA = aH & -2
	eX = *(*int32)(unsafe.Add(a, uint32(cA)+112))
	m.StepsLeft = b - 1
	cB = Fn5610(m, eX, R, 16, R, cA)
	a = m.M
	b = m.StepsLeft
	if cB == R {
		aQ = R
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l+208)))
	aM = eY
	aN = cB
	goto s
bc:
	cu = 16
	m.StepsLeft = b - 1
	cv = Fn1061(m, cu)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		aM = cu
		aN = cv
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH&1 != 0 {
		goto bm
	}
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+73)) = uint8(eU)
	z = 0
	goto e
be:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL&1 != 0 {
		goto bn
	}
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+74)) = uint8(eW)
	z = 0
	goto e
bd:
	cx = 0
	aJ = cs
	goto bf
bn:
	m.StepsLeft = b - 1
	Fn6732(m, aL&-2)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto e
bk:
	S = aN
	T = aM
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(S))) = gB
	cD = 16
	cE = T + cD
	if uint32(cE) < uint32(aM+cC<<4) {
		S = S + cD
		T = cE
		goto bo
	}
	goto bl
bh:
	cL = aO
	goto bj
J:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != -1 {
		goto bp
	}
	c6 = 0
bq:
	c7 = 524292
	if aY&c7 != c7 {
		goto br
	}
	f9 = 153
	dk = c + 456
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dl = r + 5
	if dl < 0 {
		goto bs
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(gc-r) <= 4 {
		goto bt
	}
	dm = dl
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dm
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if gf&1 != 0 {
		goto bv
	}
bw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(gh+r))) = uint8(f9)
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if a3 != -1 {
		goto bx
	}
	do = 0
by:
	*(*int32)(unsafe.Add(a, uint32(r+gi)+1)) = do
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	gj = 25498184
	dp = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= dp {
		dq = dp
		goto bz
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(gk+r)+1)))
	dq = gl + 2
bz:
	gm = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+184))
	a4 = gm + (gn - dq)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = a4
	gp = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(gp) < uint32(a4) {
		goto bA
	}
bB:
	a5 = 1
t:
	if a5 != 0 {
		goto b
	}
	goto a
I:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if fo == 11 {
		goto bC
	}
	fq = 153
	cY = l1 + 24
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cZ = p + 5
	if cZ < 0 {
		goto bD
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ft-p) <= 4 {
		goto bE
	}
	c0 = cZ
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c0
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if fw&1 != 0 {
		goto bG
	}
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(fy+p))) = uint8(fq)
	fz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(cY)))
	if aV != -1 {
		goto bI
	}
	c2 = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(p+fz)+1)) = c2
	*(*int32)(unsafe.Add(a, uint32(cY))) = p
	fA = 25498184
	c3 = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= c3 {
		c4 = c3
		goto bK
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(fB+p)+1)))
	c4 = fC + 2
bK:
	fD = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aW = fD + (fE - c4)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aW
	fF = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(fF) < uint32(aW) {
		goto bL
	}
bM:
	aX = 1
u:
	if aX != 0 {
		goto b
	}
	goto a
H:
	e8 = 153
	cR = l1 + 52
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cS = o + 5
	if cS < 0 {
		goto bN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(fb-o) <= 4 {
		goto bO
	}
	cT = cS
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cT
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if fe&1 != 0 {
		goto bQ
	}
bR:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(fg+o))) = uint8(e8)
	fh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if aS != -1 {
		goto bS
	}
	cV = 0
bT:
	*(*int32)(unsafe.Add(a, uint32(o+fh)+1)) = cV
	*(*int32)(unsafe.Add(a, uint32(cR))) = o
	fi = 25498184
	cW = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= cW {
		cX = cW
		goto bU
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj+o)+1)))
	cX = fk + 2
bU:
	fl = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+184))
	aT = fl + (fm - cX)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aT
	fn = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(fn) < uint32(aT) {
		goto bV
	}
bW:
	aU = 1
v:
	if aU != 0 {
		goto b
	}
	goto a
bN:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(e9)+74)) = uint8(fa)
	aU = 0
	goto v
bO:
	m.StepsLeft = b - 1
	fc = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if fc != 0 {
		fd = *(*int32)(unsafe.Add(a, uint32(c)+20))
		cT = fd + 5
		goto bP
	}
	aU = 0
	goto v
bQ:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = ff + 1
	goto bR
bX:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	cU = aS - o
	if base.B2i32(cU < aS) != base.B2i32(0 < o) {
		goto bX
	}
	cV = cU
	goto bT
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aT
	goto bW
bC:
	m.StepsLeft = b - 1
	fp = Fn3106(m, l1, c, l1, 1)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		goto b
	}
	goto a
bD:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(fr)+74)) = uint8(fs)
	aX = 0
	goto u
bE:
	m.StepsLeft = b - 1
	fu = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if fu != 0 {
		fv = *(*int32)(unsafe.Add(a, uint32(c)+20))
		c0 = fv + 5
		goto bF
	}
	aX = 0
	goto u
bG:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = fx + 1
	goto bH
bY:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	c1 = aV - p
	if base.B2i32(c1 < aV) != base.B2i32(0 < p) {
		goto bY
	}
	c2 = c1
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aW
	goto bM
bp:
	c5 = t + 1
	if c5 < t {
		goto L
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = base.B2i32(c5 == fH)
	goto bq
br:
	if int32(uint32(aY)>>2)&base.B2i32(aY&49152 != 0) != 0 {
		goto bZ
	}
	if c6 != 0 {
		goto b0
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dh = a2 + 1
	if dh < 0 {
		goto b1
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a2 == f3 {
		goto b2
	}
	di = dh
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = 165
	*(*uint8)(unsafe.Add(a, uint32(f6+a2))) = uint8(f7)
	dj = *(*int32)(unsafe.Add(a, uint32(c)+184))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(dj) <= uint32(f8) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = dj
	goto b
bZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if 0 < c8 {
		goto b4
	}
b5:
	fJ = 153
	c9 = c + 460
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = q + 5
	if da < 0 {
		goto b6
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(fM-q) <= 4 {
		goto b7
	}
	db = da
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = db
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if fP&1 != 0 {
		goto b9
	}
ca:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(fR+q))) = uint8(fJ)
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if aZ != -1 {
		goto cb
	}
	dd = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(q+fS)+1)) = dd
	*(*int32)(unsafe.Add(a, uint32(c9))) = q
	fT = 25498184
	de = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= de {
		df = de
		goto cd
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU+q)+1)))
	df = fV + 2
cd:
	fW = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+184))
	a0 = fW + (fX - df)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = a0
	fY = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(fY) < uint32(a0) {
		goto ce
	}
cf:
	a1 = 1
w:
	if a1 != 0 {
		goto b
	}
	goto a
b4:
	m.StepsLeft = b - 1
	fI = Fn2994(m, c, c8)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto a
	}
	goto b5
b6:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(fK)+74)) = uint8(fL)
	a1 = 0
	goto w
b7:
	m.StepsLeft = b - 1
	fN = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		fO = *(*int32)(unsafe.Add(a, uint32(c)+20))
		db = fO + 5
		goto b8
	}
	a1 = 0
	goto w
b9:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = fQ + 1
	goto ca
cg:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	dc = aZ - q
	if base.B2i32(dc < aZ) != base.B2i32(0 < q) {
		goto cg
	}
	dd = dc
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = a0
	goto cf
b0:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dg) <= uint32(t) {
		goto K
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f0 = 162
	*(*uint8)(unsafe.Add(a, uint32(fZ+t))) = uint8(f0)
	m.StepsLeft = b
	return 1
b1:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f1)+74)) = uint8(f2)
	goto a
b2:
	m.StepsLeft = b - 1
	f4 = Fn11124(m, c+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if f4 == 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	di = f5 + 1
	goto b3
bs:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ga)+74)) = uint8(gb)
	a5 = 0
	goto t
bt:
	m.StepsLeft = b - 1
	gd = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if gd != 0 {
		ge = *(*int32)(unsafe.Add(a, uint32(c)+20))
		dm = ge + 5
		goto bu
	}
	a5 = 0
	goto t
bv:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = gg + 1
	goto bw
ch:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	dn = a3 - r
	if base.B2i32(dn < a3) != base.B2i32(0 < r) {
		goto ch
	}
	do = dn
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = a4
	goto bB
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var co, f, A, O, cp, cq, F, aG, P, cr, cs, Q, R, aH, ct, cu int32
	var t, S, aI, aJ, aK, aL, T, r, B, v, cv, cw, C, aM, aN, G int32
	var aO, U, V, aP, aQ, aR, aS, cx, aT, aU, aV, aW, W, X, Y, aX int32
	var cy, aY, aZ, a0, H, a1, cz, a2, a3, a4, a5, a6, Z, a7, cA, a8 int32
	var cB, a9, cC, cD, cE, ba, bb, bc, bd, cF, cG, cH, D, cI, cJ, cK int32
	var cL, aa, i, ab, be, cM, cN, cO, bf, cP, cQ, bg, cR, cS, cT, ac int32
	var cU, bh, bi, cV, cW, I, cX, cY, cZ, E, h, bj, bk, c0, ad, bl int32
	var c1, c2, c3, c4, c5, bm, c6, c7, ae, c8, af, c9, ag, bn, da, bo int32
	var db, dc, w, bp, bq, br, bs, dd, de, df, dg, bt, dh, bu, bv, di int32
	var dj, g, dk, dl, bw, dm, x, dn, do, dp, ah, bx, dq, dr, ds, dt int32
	var du, by, dv, dw, bz, bA, dx, u, ai, dy, dz, dA, aj, j, ak, bB int32
	var dB, dC, dD, bC, dE, dF, bD, dG, dH, dI, al, dJ, bE, bF, dK, dL int32
	var J, dM, dN, dO, bG, bH, bI, bJ, dP, bK, dQ, s, dR, dS, dT, dU int32
	var am, k, an, bL, dV, dW, dX, bM, dY, dZ, bN, d0, d1, d2, ao, d3 int32
	var bO, bP, d4, d5, K, bQ, d6, l, ap, bR, d7, d8, d9, ea, eb, bS int32
	var ec, ed, ee, aq, ef, eg, ar, eh, ei, bT, bU, bV, bW, ej, ek, bX int32
	var el, em, bY, as, bZ, en, eo, at, ep, eq, n, au, b0, er, es, et int32
	var b1, eu, ev, ew, av, ex, ey, ez, eA, o, aw, b2, eB, eC, eD, b3 int32
	var eE, eF, eG, ax, eH, L, eI, eJ, eK, ay, b4, eL, eM, y, b5, b6 int32
	var b7, b8, eN, eO, eP, q, eQ, eR, eS, eT, eU, p, az, b9, eV, eW int32
	var eX, eY, eZ, ca, e0, e1, e2, aA, e3, e, cb, e4, z, aB, cc, cd int32
	var e5, e6, e7, e8, ce, e9, fa, cf, fb, fc, cg, fd, fe, aC, aD, ch int32
	var ff, fg, ci, fh, fi, d, fj, fk, fl, fm, fn, fo, cj, fp, ck, cl int32
	var N, fq, fr, fs, ft, fu, aE, fv, fw, c, aF, fx int32
	var fy, fz, fA, fB, fC, fD, cm, cn int64
	co = m.G0
	f = co - 48
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if O == 0 {
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)+104))
	*(*int32)(unsafe.Add(a, uint32(O)+104)) = cq + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+92))
	P = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if P == 0 {
		Q = F
		R = aG
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)+104))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if uint32(cs) <= uint32(cr) {
		aH = F
		goto y
	}
	Q = F
	R = aG
m:
	if uint32(R) < uint32(f) {
		goto z
	}
	aH = Q
y:
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+72)) = uint8(ct)
	c = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if aF != 0 {
		goto A
	}
B:
	m.G0 = f + 48
	m.StepsLeft = b
	return c
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch cu - 1014 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3, 7:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	default:
	case 16:
		goto J
	case 33:
		goto K
	case 95:
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 7
	aE = 0
	m.StepsLeft = b - 1
	fv = Fn3069(m, l0, l1, l3, aE)
	a = m.M
	b = m.StepsLeft
	if fv == aE {
		c = aE
		goto a
	}
b:
	m.StepsLeft = b - 1
	fw = Fn3089(m, l2)
	a = m.M
	b = m.StepsLeft
	c = fw
	goto a
x:
	cp = *(*int32)(unsafe.Add(a, uint32(A)+92))
	Q = A
	R = cp
	goto m
L:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8598741
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fi = m.G0
	d = fi - 32
	m.G0 = d
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 424
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fn
	m.StepsLeft = b - 1
	fo = Fn3071(m, l0, fj, l2, d)
	a = m.M
	b = m.StepsLeft
	if fo != 0 {
		goto M
	}
	ck = 0
N:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cl != 0 {
		goto O
	}
P:
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	m.G0 = d + 32
	c = ck
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 5
	ci = 0
	m.StepsLeft = b - 1
	fh = Fn3069(m, l0, l1, l3, ci)
	a = m.M
	b = m.StepsLeft
	if fh != 0 {
		goto b
	}
	c = ci
	goto a
F:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	b6 = b5 - 117
	if uint32(b6) <= 5 {
		goto Q
	}
R:
	b8 = base.B2i32(b5&252 == 124)
S:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+128)))
	if eN != 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+16))
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = cn
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+104)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = eP
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = b8
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = cn
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 4
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+128)) = uint8(eQ)
	eR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	eT = Fn3069(m, l0, eS, l3, q)
	a = m.M
	b = m.StepsLeft
	if eT == q {
		c = q
		goto a
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if eU == 1021 {
		goto T
	}
U:
	ch = l2 + 92
	m.StepsLeft = b - 1
	ff = Fn3189(m, ch)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		c = q
		goto a
	}
	m.StepsLeft = b - 1
	fg = Fn3190(m, ch)
	a = m.M
	b = m.StepsLeft
	if fg != 0 {
		goto b
	}
	c = q
	goto a
E:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bU = bT - 117
	if uint32(bU) <= 5 {
		goto V
	}
W:
	bW = base.B2i32(bT&252 == 124)
X:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+88)))
	if ej != 0 {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 3
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+88)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = bW
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = em
	bY = 1109
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = base.B2i32(bX != bY)
	as = l2 + 76
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bX == bY {
		goto Y
	}
	at = 0
	m.StepsLeft = b - 1
	ep = Fn3069(m, l0, bZ, l3, at)
	a = m.M
	b = m.StepsLeft
	if ep == at {
		ay = at
		goto h
	}
Z:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if eq != 1020 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b0 = au + 1
	if b0 < 0 {
		b4 = n
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if au == er {
		goto aa
	}
	b1 = b0
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = b1
	eu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ev = 52
	*(*uint8)(unsafe.Add(a, uint32(eu+au))) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(n)+184))
	av = ew + 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = av
	ex = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(ex) < uint32(av) {
		goto ac
	}
ad:
	ey = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	ez = Fn2992(m, ey, 155, l3+20)
	a = m.M
	b = m.StepsLeft
	if ez != 0 {
		goto n
	}
	y = 0
f:
	if y != 0 {
		goto b
	}
	c = 0
	goto a
I:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bH = bG - 117
	if uint32(bH) <= 5 {
		goto ae
	}
af:
	bJ = base.B2i32(bG&252 == 124)
ag:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+88)))
	if dP != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 3
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+88)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = bJ
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = dQ
	s = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	dS = Fn3069(m, l0, dR, l3, s)
	a = m.M
	b = m.StepsLeft
	if dS == s {
		c = s
		goto a
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dT == 1020 {
		goto ah
	}
ai:
	bQ = l2 + 76
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if d6 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bR = ap + 1
	if bR < 0 {
		goto aj
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ap == d9 {
		goto ak
	}
	bS = bR
al:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bS
	ec = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ed = 228
	*(*uint8)(unsafe.Add(a, uint32(ec+ap))) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(l)+184))
	aq = ee + 1
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = aq
	ef = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(aq) <= uint32(ef) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = aq
p:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = 0
	m.StepsLeft = b - 1
	eh = Fn3021(m, l0, eg, ar, ar)
	a = m.M
	b = m.StepsLeft
	if eh == ar {
		c = s
		goto a
	}
	m.StepsLeft = b - 1
	ei = Fn3093(m, bQ)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		goto b
	}
	c = s
	goto a
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bq = bp - 117
	if uint32(bq) <= 5 {
		goto am
	}
an:
	bs = base.B2i32(bp&252 == 124)
ao:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+72)))
	if dd != 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 2
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+72)) = uint8(dg)
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = bs
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = dh
	bu = base.B2i32(df != 1109)
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bu == bt {
		goto ap
	}
	ai = 0
	m.StepsLeft = b - 1
	dy = Fn3069(m, l0, bv, l3, ai)
	a = m.M
	b = m.StepsLeft
	if dy == ai {
		c = ai
		goto a
	}
aq:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dz != 1018 {
		goto q
	}
	dA = m.G0
	aj = dA - 16
	m.G0 = aj
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bB = ak + 1
	if bB < 0 {
		goto ar
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ak == dD {
		goto as
	}
	bD = bB
at:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dH = 52
	*(*uint8)(unsafe.Add(a, uint32(dG+ak))) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(j)+184))
	al = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = al
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(dJ) < uint32(al) {
		goto au
	}
av:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	dK = Fn2990(m, bF, 155, l3+20)
	a = m.M
	b = m.StepsLeft
	if dK == bE {
		J = bE
		goto i
	}
	m.StepsLeft = b - 1
	dL = Fn2991(m, bF, aj+12)
	a = m.M
	b = m.StepsLeft
	J = dL
i:
	m.G0 = aj + 16
	if J != 0 {
		goto q
	}
	c = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 7
	E = m.G0
	h = E + -64
	m.G0 = h
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if base.B2i32(bk&4 == 0)|bk&67112960 != 0 {
		goto r
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+33)))
	if c0&512 == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = ad + 1
	if bl < 0 {
		goto aw
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad == c3 {
		goto ax
	}
	bm = bl
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bm
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = 192
	*(*uint8)(unsafe.Add(a, uint32(c6+ad))) = uint8(c7)
	ae = 1
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	af = c8 + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = af
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(af) <= uint32(c9) {
		w = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = af
	w = ae
g:
	m.G0 = h - -64
	if w != 0 {
		goto b
	}
	c = 0
	goto a
G:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bb = ba - 117
	if uint32(bb) <= 5 {
		goto az
	}
aA:
	bd = base.B2i32(ba&252 == 124)
aB:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+72)))
	if cF != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 2
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+72)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = bd
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = cH
	D = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cJ = Fn3069(m, l0, cI, l3, D)
	a = m.M
	b = m.StepsLeft
	if cJ == D {
		c = D
		goto a
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if cK == 1018 {
		goto aC
	}
aD:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	m.StepsLeft = b - 1
	cZ = Fn3193(m, l2+56, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		goto b
	}
	c = D
	goto a
J:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	aJ = aI - 117
	if uint32(aJ) <= 5 {
		goto aE
	}
aF:
	aL = base.B2i32(aI&252 == 124)
aG:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	r = f + 32
	B = *(*int32)(unsafe.Add(a, uint32(S)+420))
	v = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+392)))
	if cv != 0 {
		goto aH
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a0 == 0 {
		goto c
	}
	H = v + 8
	a1 = a0 << 4
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if cz == t {
		a6 = H
		Z = T
		goto s
	}
	a2 = 16
	a3 = a1 - a2
	if a3 != 0 {
		H = H + a2
		a1 = a3
		goto aI
	}
c:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	a9 = 0
	if base.B2i32(cB == a9)|base.B2i32(t == 536871015) == a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
t:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if cD != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn3088(m, f+24, B, S, t)
	a = m.M
	b = m.StepsLeft
aL:
	m.StepsLeft = b - 1
	cE = Fn3141(m, f+4)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		goto aM
	}
	c = 0
	goto a
aE:
	aK = 1
	if aK<<(uint(aJ)%32)&49 != 0 {
		aL = aK
		goto aG
	}
	goto aF
s:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+9)) = uint16(a7)
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(a7)
	if Z != 0 {
		goto aN
	}
	a8 = a6
aO:
	fy = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = fy
	goto t
u:
	if uint32(a4) < 2 {
		goto c
	}
	a6 = 0
	Z = a5
	goto s
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cw == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aM = -2
	aN = t * -1640531527
	if uint32(aN) <= 1 {
		goto aP
	}
	G = aN & aM
aQ:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = int32(uint32(G) >> (uint(aO) % 32))
	V = *(*int32)(unsafe.Add(a, uint32(C+U<<2)))
	if V == 0 {
		goto c
	}
	aP = 32 - aO
	if C != 0 {
		goto aR
	}
	aQ = 0
aS:
	aR = C + aQ<<2
	if G == V&-2 {
		goto aT
	}
aU:
	aT = -1
	aU = int32(int64(aT<<(uint(aP)%32)) ^ int64(aT))
	aV = aU & (U + 1)
	aW = *(*int32)(unsafe.Add(a, uint32(C+aV<<2)))
	if aW == 0 {
		goto c
	}
	W = 2
	X = aV
	Y = aW
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == Y&-2 {
		goto aW
	}
aX:
	aY = (W + X) & aU
	aZ = *(*int32)(unsafe.Add(a, uint32(C+aY<<2)))
	if aZ != 0 {
		W = W + 1
		X = aY
		Y = aZ
		goto aV
	}
	goto c
aP:
	G = aM
	goto aQ
aR:
	aQ = int32(1) << (uint(aP) % 32)
	goto aS
aT:
	aS = aR + U<<4
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == cx {
		a4 = V
		a5 = aS
		goto u
	}
	goto aU
aW:
	aX = aR + X<<4
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if t == cy {
		a4 = Y
		a5 = aX
		goto u
	}
	goto aX
aN:
	a8 = Z
	goto aO
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cC
	fz = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = fz
	goto t
aK:
	fA = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fA
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = 1
	goto b
az:
	bc = 1
	if bc<<(uint(bb)%32)&49 != 0 {
		bd = bc
		goto aB
	}
	goto aA
aC:
	cL = m.G0
	aa = cL - 16
	m.G0 = aa
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+20))
	be = ab + 1
	if be < 0 {
		goto aY
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ab == cO {
		goto aZ
	}
	bg = be
a0:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bg
	cR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cS = 52
	*(*uint8)(unsafe.Add(a, uint32(cR+ab))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(i)+184))
	ac = cT + 1
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = ac
	cU = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(cU) < uint32(ac) {
		goto a1
	}
a2:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	cV = Fn2990(m, bi, 155, l3+20)
	a = m.M
	b = m.StepsLeft
	if cV == bh {
		I = bh
		goto j
	}
	m.StepsLeft = b - 1
	cW = Fn2991(m, bi, aa+12)
	a = m.M
	b = m.StepsLeft
	I = cW
j:
	m.G0 = aa + 16
	if I == 0 {
		c = D
		goto a
	}
	goto aD
aY:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+74)) = uint8(cN)
	I = 0
	goto j
aZ:
	bf = 0
	m.StepsLeft = b - 1
	cP = Fn2959(m, i+12, 1)
	a = m.M
	b = m.StepsLeft
	if cP == bf {
		I = bf
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bg = cQ + 1
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = ac
	goto a2
r:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 536870925
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, E+-16, bn, 536870925)
	a = m.M
	b = m.StepsLeft
	da = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if da != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn3088(m, E+-40, bn, l0, 536870925)
	a = m.M
	b = m.StepsLeft
a4:
	bo = 0
	m.StepsLeft = b - 1
	db = Fn3141(m, E+-60)
	a = m.M
	b = m.StepsLeft
	if db == bo {
		w = bo
		goto g
	}
	m.StepsLeft = b - 1
	dc = Fn3193(m, E+-32, 536871163)
	a = m.M
	b = m.StepsLeft
	w = dc
	goto g
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+74)) = uint8(c2)
	w = 0
	goto g
ax:
	m.StepsLeft = b - 1
	c4 = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bm = c5 + 1
		goto ay
	}
	w = 0
	goto g
a3:
	fB = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fB
	goto a4
am:
	br = 1
	if br<<(uint(bq)%32)&49 != 0 {
		bs = br
		goto ao
	}
	goto an
ap:
	di = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	dj = m.G0
	g = dj - 48
	m.G0 = g
	dk = *(*int32)(unsafe.Add(a, uint32(di)+4))
	m.StepsLeft = b - 1
	dl = Fn2986(m, l0, dk)
	a = m.M
	b = m.StepsLeft
	if dl == 0 {
		goto a5
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, g+16, bw, 536871021)
	a = m.M
	b = m.StepsLeft
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if dm != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn3088(m, g+8, bw, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	fD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cm = fD
a7:
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = cm
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 536871021
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	m.StepsLeft = b - 1
	dn = Fn3141(m, g+16)
	a = m.M
	b = m.StepsLeft
	if dn == x {
		u = x
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do)+32)))
	if dp != 3 {
		goto a8
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bx = ah + 1
	if bx < 0 {
		goto a9
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah == ds {
		goto ba
	}
	by = bx
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = by
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dw = 183
	*(*uint8)(unsafe.Add(a, uint32(dv+ah))) = uint8(dw)
	bz = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bA) <= uint32(dx) {
		u = bz
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bA
	u = bz
d:
	m.G0 = g + 48
	if u != 0 {
		goto aq
	}
	c = 0
	goto a
a5:
	u = 0
	goto d
a6:
	fC = *(*int64)(unsafe.Add(a, uint32(g)+16))
	cm = fC
	goto a7
a8:
	u = 1
	goto d
a9:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(dq)+74)) = uint8(dr)
	u = x
	goto d
ba:
	m.StepsLeft = b - 1
	dt = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		u = x
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	by = du + 1
	goto bb
q:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	m.StepsLeft = b - 1
	dO = Fn3193(m, l2+56, dN)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		goto b
	}
	c = 0
	goto a
ar:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB)+74)) = uint8(dC)
	J = 0
	goto i
as:
	bC = 0
	m.StepsLeft = b - 1
	dE = Fn2959(m, j+12, 1)
	a = m.M
	b = m.StepsLeft
	if dE == bC {
		J = bC
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bD = dF + 1
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = al
	goto av
ae:
	bI = 1
	if bI<<(uint(bH)%32)&49 != 0 {
		bJ = bI
		goto ag
	}
	goto af
ah:
	dU = m.G0
	am = dU - 16
	m.G0 = am
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bL = an + 1
	if bL < 0 {
		goto bc
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if an == dX {
		goto bd
	}
	bN = bL
be:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bN
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d1 = 52
	*(*uint8)(unsafe.Add(a, uint32(d0+an))) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	ao = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = ao
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(d3) < uint32(ao) {
		goto bf
	}
bg:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	d4 = Fn2990(m, bP, 155, l3+20)
	a = m.M
	b = m.StepsLeft
	if d4 == bO {
		K = bO
		goto k
	}
	m.StepsLeft = b - 1
	d5 = Fn2991(m, bP, am+12)
	a = m.M
	b = m.StepsLeft
	K = d5
k:
	m.G0 = am + 16
	if K == 0 {
		c = s
		goto a
	}
	goto ai
bc:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(dV)+74)) = uint8(dW)
	K = 0
	goto k
bd:
	bM = 0
	m.StepsLeft = b - 1
	dY = Fn2959(m, k+12, 1)
	a = m.M
	b = m.StepsLeft
	if dY == bM {
		K = bM
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bN = dZ + 1
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = ao
	goto bg
aj:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d7)+74)) = uint8(d8)
	c = s
	goto a
ak:
	m.StepsLeft = b - 1
	ea = Fn11124(m, l+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ea == 0 {
		c = s
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bS = eb + 1
	goto al
V:
	bV = 1
	if bV<<(uint(bU)%32)&49 != 0 {
		bW = bV
		goto X
	}
	goto W
o:
	eL = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(eL)+74)) = uint8(eM)
	y = 0
	goto f
h:
	y = ay
	goto f
Y:
	en = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	m.StepsLeft = b - 1
	eo = Fn3025(m, l0, en)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		goto Z
	}
	y = 0
	goto f
n:
	eA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if eA != 1 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b2 = aw + 1
	if b2 < 0 {
		b4 = o
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aw == eB {
		goto bh
	}
	b3 = b2
bi:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b3
	eE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eF = 228
	*(*uint8)(unsafe.Add(a, uint32(eE+aw))) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(o)+184))
	ax = eG + 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = ax
	eH = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(ax) <= uint32(eH) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = ax
v:
	L = 0
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	eJ = Fn3021(m, l0, eI, L, L)
	a = m.M
	b = m.StepsLeft
	if eJ == L {
		ay = L
		goto h
	}
	m.StepsLeft = b - 1
	eK = Fn3093(m, as)
	a = m.M
	b = m.StepsLeft
	ay = eK
	goto h
aa:
	m.StepsLeft = b - 1
	es = Fn2959(m, n+12, 1)
	a = m.M
	b = m.StepsLeft
	if es != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(n)+20))
		b1 = et + 1
		goto ab
	}
	y = 0
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = av
	goto ad
bh:
	m.StepsLeft = b - 1
	eC = Fn2959(m, o+12, 1)
	a = m.M
	b = m.StepsLeft
	if eC != 0 {
		eD = *(*int32)(unsafe.Add(a, uint32(o)+20))
		b3 = eD + 1
		goto bi
	}
	y = 0
	goto f
Q:
	b7 = 1
	if b7<<(uint(b6)%32)&49 != 0 {
		b8 = b7
		goto S
	}
	goto R
T:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b9 = az + 1
	if b9 < 0 {
		goto bj
	}
	eX = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if az == eX {
		goto bk
	}
	ca = b9
bl:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ca
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e1 = 52
	*(*uint8)(unsafe.Add(a, uint32(e0+az))) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aA = e2 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = aA
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(e3) < uint32(aA) {
		goto bm
	}
bn:
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	cb = 0
	m.StepsLeft = b - 1
	e4 = Fn2990(m, e, 155, l3+20)
	a = m.M
	b = m.StepsLeft
	if e4 == cb {
		aC = cb
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if aB != -1 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = z
	cd = z + 5
	if cd < 0 {
		goto bq
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+300))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(e8-z) <= 4 {
		goto br
	}
	cf = cd
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cf
	fb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fc = 151
	*(*uint8)(unsafe.Add(a, uint32(fb+z))) = uint8(fc)
	cg = *(*int32)(unsafe.Add(a, uint32(e)+184))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(fd) < uint32(cg) {
		goto bt
	}
bu:
	fe = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(fe+z)+1)) = e7
	aD = 1
w:
	if aD == 0 {
		c = q
		goto a
	}
	goto U
bj:
	eV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(eV)+74)) = uint8(eW)
	c = q
	goto a
bk:
	m.StepsLeft = b - 1
	eY = Fn11124(m, p+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eY == 0 {
		c = q
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ca = eZ + 1
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = aA
	goto bn
bv:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aD = aC
	goto w
bo:
	cc = aB + 5
	if cc < aB {
		goto bv
	}
	if z == cc {
		aC = 1
		goto l
	}
	goto bp
bq:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e5)+74)) = uint8(e6)
	aD = 0
	goto w
br:
	ce = 0
	m.StepsLeft = b - 1
	e9 = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if e9 == ce {
		aC = ce
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cf = fa + 5
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = cg
	goto bu
M:
	cj = 0
	m.StepsLeft = b - 1
	fp = Fn3149(m, d, cj, cj)
	a = m.M
	b = m.StepsLeft
	ck = fp
	goto N
O:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(N)+140))
	fr = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(fq+fr<<2))) = cl
	fs = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = fs + 1
	goto P
A:
	fx = *(*int32)(unsafe.Add(a, uint32(aF)+104))
	*(*int32)(unsafe.Add(a, uint32(aF)+104)) = fx - 1
	goto B
}
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, j, O, ap, aq, ar, P, bB, y, Q, bC, R, as, at, au, e int32
	var S, av, aw, bD, o, p, bE, h, bF, q, T, ax, bG, U, ay, az int32
	var bH, V, aA, bI, bJ, aB, aC, bK, r, aD, aE, aF, z, l, aG, A int32
	var B, bL, bM, C, W, X, Y, bN, bO, Z, f, bP, bQ, aH, aI, bR int32
	var bS, aJ, bT, bU, bV, bW, bX, aa, aK, aL, s, bY, aM, aN, aO, D int32
	var E, aP, bZ, t, u, ab, aQ, aR, aS, aT, ac, aU, ad, v, ae, aV int32
	var aW, aX, aY, af, aZ, a0, a1, w, ag, a2, a3, a4, a5, ah, a6, F int32
	var x, ai, a7, a8, a9, ba, aj, bb, ak, bc, G, b0, b1, H, al, am int32
	var an, b2, b3, ao, g, b4, bd, b5, be, b6, b7, bf, bg, b8, b9, ca int32
	var cb, cc, cd, ce, cf, I, bh, n, cg, ch, ci, cj, bi, ck, cl, cm int32
	var cn, co, bj, cp, cq, bk, bl int32
	var bm, bn, cr, bo, bp, bq, br, J, bs, K, bt, L, bu, N, bv, cs int64
	var ct int64
	var cu, cv, cw, cx, k, d, c, bw, bx, cy, by, bz, i float64
	bA = m.G0
	j = bA - 48
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = O + 16
	aq = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aq != 0 {
		goto o
	}
	au = ap
p:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = au
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = bn
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = j + 8
	av = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = bD
	p = e + 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bE != 1036 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bF = m.G0
	q = bF - 16
	m.G0 = q
	if h&-268435456 == 268435456 {
		goto s
	}
	V = h & -268238848
	if V != 537001984 {
		goto t
	}
	r = int32(uint32(h) >> 6)
	aD = r & 255
	if uint32(aD) <= 9 {
		goto u
	}
	if uint32(aD) <= 35 {
		z = r + 87
		goto c
	}
	aE = r & 255
	if uint32(aE) <= 61 {
		z = r + 29
		goto c
	}
	if aE == 62 {
		goto v
	}
	aF = 95
w:
	z = aF
c:
	*(*uint8)(unsafe.Add(a, uint32(q)+14)) = uint8(z)
	l = h & 63
	if uint32(l) <= 9 {
		goto x
	}
	if uint32(l) <= 35 {
		A = l + 87
		goto d
	}
	if uint32(l) <= 61 {
		A = l + 29
		goto d
	}
	if l == 62 {
		goto y
	}
	aG = 95
z:
	A = aG
d:
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(A)
	m.StepsLeft = b - 1
	cx = Fn1801(m, q+14, 2)
	a = m.M
	b = m.StepsLeft
	k = cx
b:
	m.G0 = q + 16
	B = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if uint32(bL) <= 31 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = (0-W)&7 + W
	Y = X + 32
	bN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(uint32(bN) < uint32(Y))|base.B2i32(uint32(Y) < uint32(W)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	if X != 0 {
		f = X
		goto h
	}
g:
	m.StepsLeft = b - 1
	bO = Fn2611(m, B, 32)
	a = m.M
	b = m.StepsLeft
	Z = bO
B:
	if Z != 0 {
		f = Z
		goto h
	}
	bj = aw
C:
	cp = *(*int32)(unsafe.Add(a, uint32(bj)))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+73)) = uint8(cq)
	bk = 0
D:
	bl = bk
E:
	m.G0 = j + 48
	m.StepsLeft = b
	return bl
F:
	bl = 0
	goto E
o:
	ar = aq
	P = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = ar
	m.StepsLeft = b - 1
	bB = Fn3105(m, l0, j+44)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if y == Q {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	R = y
I:
	as = R + 12
	at = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if at != 0 {
		ar = at
		P = as
		goto G
	}
	au = as
	goto p
H:
	R = Q
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if bY != 1034 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aM == 0 {
		n = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	D = aM
	E = s
	aP = s + 12
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bZ != 1034 {
		n = E
		goto f
	}
	d = *(*float64)(unsafe.Add(a, uint32(D)+16))
	c = *(*float64)(unsafe.Add(a, uint32(E)+16))
	switch aO - 1141 {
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
	default:
	}
	a1 = 0
	L = base.I64_reinterpret_f64(c)
	w = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if uint32(w) < 1023 {
		F = a1
		goto i
	}
	if 1106 < uint32(w) {
		F = 0
		goto i
	}
	ag = (w - 1023) & 65535
	a2 = 52
	if 1076 <= uint32(w) {
		goto R
	}
	bu = int64(uint64(L) >> (uint(base.I64_extend_i32_u(a2-ag)) % 64))
S:
	a3 = base.I32_wrap_i64(bu)
	a4 = 1
	a5 = a4 << (uint(ag) % 32)
	if uint32(w) < 1055 {
		goto T
	}
	ah = a3
U:
	if L < 0 {
		goto V
	}
	a6 = ah
W:
	F = a6
i:
	N = base.I64_reinterpret_f64(d)
	x = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if base.B2i32(uint32(x) < 1023)|base.B2i32(1106 < uint32(x)) == 0 {
		goto X
	}
	ak = a1
Y:
	if aO == 1139 {
		goto Z
	}
	bc = F >> (uint(ak) % 32)
aa:
	i = base.F64_convert_i32_s(bc)
a:
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(E)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(b0) <= 31 {
		goto ab
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)+4))
	am = (0-al)&7 + al
	an = am + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(b2) < uint32(an))|base.B2i32(uint32(an) < uint32(al)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = an
	if am != 0 {
		g = am
		goto k
	}
j:
	m.StepsLeft = b - 1
	b3 = Fn2611(m, G, 32)
	a = m.M
	b = m.StepsLeft
	ao = b3
ac:
	if ao != 0 {
		g = ao
		goto k
	}
	bj = aN
	goto C
l:
	aK = aa + 12
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aL != 0 {
		o = aL
		p = aK
		goto q
	}
	goto J
r:
	aa = o
	goto l
ad:
	m.StepsLeft = b - 1
	Fn10874(m, T, ax)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	T = h & 268435455
	ax = *(*int32)(unsafe.Add(a, uint32(av)+36))
	if uint32(ax) <= uint32(T) {
		goto ad
	}
	bG = *(*int32)(unsafe.Add(a, uint32(av)+32))
	U = *(*int32)(unsafe.Add(a, uint32(bG+T<<2)))
	ay = U + 12
	az = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if bH&1 != 0 {
		m.StepsLeft = b - 1
		cv = Fn1803(m, ay, az)
		a = m.M
		b = m.StepsLeft
		k = cv
		goto b
	}
	m.StepsLeft = b - 1
	cu = Fn1801(m, ay, az)
	a = m.M
	b = m.StepsLeft
	k = cu
	goto b
ae:
	k = base.F64_convert_i32_u(h & 255)
	goto b
t:
	if V != 536936448 {
		goto af
	}
	aB = 255
	aC = 48
	if uint32((h-aC)&aB) <= 9 {
		k = base.F64_convert_i32_u(h&aB - aC)
		goto b
	}
	if 0 <= base.I32_extend8_s(h) {
		goto ag
	}
	if h&255 != 160 {
		goto m
	}
	k = float64(0)
	goto b
af:
	if V != 536870912 {
		goto ae
	}
	aA = h & 65535 * 12
	bI = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	cw = Fn1801(m, bI, bJ)
	a = m.M
	b = m.StepsLeft
	k = cw
	goto b
m:
	k = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h&127)+uint32(_consts[26]))))
	if bK == 0 {
		goto m
	}
	k = float64(0)
	goto b
u:
	z = r | 48
	goto c
v:
	aF = 36
	goto w
x:
	A = l | 48
	goto d
y:
	aG = 36
	goto z
h:
	bP = 1034
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aH = bQ & -8
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aH)
	cr = *(*int64)(unsafe.Add(a, uint32(o)+4))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aI
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aI
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cr
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
	aJ = bS&1 | aH
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aJ)
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+2)))
	bV = bU&2 | aJ
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	aa = f
	goto l
A:
	m.StepsLeft = b - 1
	bM = Fn2612(m, B, 32)
	a = m.M
	b = m.StepsLeft
	Z = bM
	goto B
e:
	bk = 1
	goto D
f:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cg != 1 {
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	bi = ch&-2 | cj&1
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(bi)
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+2)))
	cm = cl&2 | bi&253
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto e
ah:
	n = I
	goto f
P:
	if base.F64_eq(d, float64(0)) != 0 {
		goto ai
	}
	i = base.F64_div(c, d)
	goto a
L:
	J = base.I64_reinterpret_f64(c)
	u = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if uint32(u) < 1023 {
		ad = 0
		goto n
	}
	if 1106 < uint32(u) {
		ad = 0
		goto n
	}
	ab = (u - 1023) & 65535
	aQ = 52
	if 1076 <= uint32(u) {
		goto aj
	}
	bs = int64(uint64(J) >> (uint(base.I64_extend_i32_u(aQ-ab)) % 64))
ak:
	aR = base.I32_wrap_i64(bs)
	aS = 1
	aT = aS << (uint(ab) % 32)
	if uint32(u) < 1055 {
		goto al
	}
	ac = aR
am:
	if J < 0 {
		goto an
	}
	aU = ac
ao:
	ad = aU
n:
	K = base.I64_reinterpret_f64(d)
	v = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if base.B2i32(uint32(v) < 1023)|base.B2i32(1106 < uint32(v)) != 0 {
		goto ap
	}
	ae = (v - 1023) & 65535
	aV = 52
	if 1076 <= uint32(v) {
		goto aq
	}
	bt = int64(uint64(K) >> (uint(base.I64_extend_i32_u(aV-ae)) % 64))
ar:
	aW = base.I32_wrap_i64(bt)
	aX = 1
	aY = aX << (uint(ae) % 32)
	if uint32(v) < 1055 {
		goto as
	}
	af = aW
at:
	if K < 0 {
		goto au
	}
	aZ = af
av:
	a0 = aZ & 31
aw:
	i = base.F64_convert_i32_u(int32(uint32(ad) >> (uint(a0) % 32)))
	goto a
Q:
	if base.F64_eq(d, float64(0)) != 0 {
		i = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	bw = float64(-9.223372036854776e+18)
	t = 0
	bo = 9223372036854775807
	bp = 9218868437227405311
	bx = float64(9.223372036854775e+18)
	if base.B2i32(base.F64_ge(c, bw) == t)|base.B2i32(uint64(bp) < uint64(base.I64_reinterpret_f64(c)&bo))|(base.B2i32(base.F64_le(c, bx) == t)|base.F64_ne(c, base.F64_trunc(c)))|(base.B2i32(base.F64_ge(d, bw) == t)|base.B2i32(uint64(bp) < uint64(base.I64_reinterpret_f64(d)&bo))|(base.B2i32(base.F64_le(d, bx) == t)|base.F64_ne(d, base.F64_trunc(d)))) == t {
		goto ax
	}
	m.StepsLeft = b - 1
	cy = Fn578(m, c, d)
	a = m.M
	b = m.StepsLeft
	i = cy
	goto a
O:
	i = base.F64_mul(c, d)
	goto a
N:
	i = base.F64_sub(c, d)
	goto a
M:
	i = base.F64_add(c, d)
	goto a
ax:
	bq = base.I64_trunc_sat_f64_s(d)
	if bq == -1 {
		goto ay
	}
	br = base.I64_rem_s(base.I64_trunc_sat_f64_s(c), bq)
	if br != 0 {
		i = base.F64_convert_i64_s(br)
		goto a
	}
ay:
	i = base.F64_copysign(float64(0), c)
	goto a
aj:
	bs = J << (uint(base.I64_extend_i32_u(ab-aQ)) % 64)
	goto ak
al:
	ac = int32(int64(aR&(aT-aS)) + int64(aT))
	goto am
an:
	aU = 0 - ac
	goto ao
ap:
	a0 = 0
	goto aw
aq:
	bt = K << (uint(base.I64_extend_i32_u(ae-aV)) % 64)
	goto ar
as:
	af = int32(int64(aW&(aY-aX)) + int64(aY))
	goto at
au:
	aZ = 0 - af
	goto av
ai:
	by = float64(0)
	if base.F64_lt(c, by)|base.F64_gt(c, by) == 0 {
		i = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	if base.I64_reinterpret_f64(d)^base.I64_reinterpret_f64(c) < 0 {
		goto az
	}
	bz = math.Float64frombits(uint64(0x7ff0000000000000))
aA:
	i = bz
	goto a
az:
	bz = math.Float64frombits(uint64(0xfff0000000000000))
	goto aA
R:
	bu = L << (uint(base.I64_extend_i32_u(ag-a2)) % 64)
	goto S
T:
	ah = int32(int64(a3&(a5-a4)) + int64(a5))
	goto U
V:
	a6 = 0 - ah
	goto W
X:
	ai = (x - 1023) & 65535
	a7 = 52
	if 1076 <= uint32(x) {
		goto aB
	}
	bv = int64(uint64(N) >> (uint(base.I64_extend_i32_u(a7-ai)) % 64))
aC:
	a8 = base.I32_wrap_i64(bv)
	a9 = 1
	ba = a9 << (uint(ai) % 32)
	if uint32(x) < 1055 {
		goto aD
	}
	aj = a8
aE:
	if N < 0 {
		goto aF
	}
	bb = aj
aG:
	ak = bb & 31
	goto Y
aB:
	bv = N << (uint(base.I64_extend_i32_u(ai-a7)) % 64)
	goto aC
aD:
	aj = int32(int64(a8&(ba-a9)) + int64(ba))
	goto aE
aF:
	bb = 0 - aj
	goto aG
Z:
	bc = F << (uint(ak) % 32)
	goto aa
k:
	b4 = 1034
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(b4)
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bd
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bd
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	be = b5 & -8
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = cs<<32 | ct
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+2)))
	bf = 1
	bg = b7&bf | be
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bg)
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
	ca = b9&2 | bg
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cf - bf
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bh != 0 {
		D = bh
		E = I
		aP = I + 12
		goto K
	}
	goto ah
ab:
	m.StepsLeft = b - 1
	b1 = Fn2612(m, G, 32)
	a = m.M
	b = m.StepsLeft
	ao = b1
	goto ac
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, i, j, Z, k, aa, ab, ac, ad, ae, af, ag, l, ah, ai int32
	var n, aj, ak, al, am, an, ao, ap, o, aq, ar, p, as, at, au, av int32
	var aw, ax, ay, q, az, aA, r, aB, aC, aD, aE, aF, aG, aH, s, aI int32
	var e, t, u, aJ, v, aK, w, x, aL, g, y, z, aM, aN, A, aO int32
	var B, aP, aQ, aR, aS, aT, aU, aV, aW, C, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, D, a5, a6, a7, a8, a9, ba, bb, bc, E, bd, be, bf, bg int32
	var bh, bi, bj, bk, F, bl, bm, bn, bo, bp, bq, br, bs, G, bt, bu int32
	var bv, bw, bx, by, bz, bA, H, bB, bC, bD, bE, bF, bG, bH, bI, I int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, J, bR, bS, bT, bU, bV, bW, bX int32
	var bY, K, bZ, b0, b1, b2, b3, b4, b5, b6, L, b7, b8, b9, ca, cb int32
	var cc, cd, ce, N, cf, cg, ch, ci, cj, ck, cl, O, cm, cn, h, co int32
	var f, cp, P, Q, R, S, cq, T, cr, U, cs, ct, V, W, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, d, cD, X int64
	Y = m.G0
	b = Y - 16
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_wrap_i64(int64(uint64(f) >> 32))
	if 18446743528248705024 <= uint64(f) {
		goto d
	}
	j = 0
e:
	switch j {
	case 0, 2, 4, 6, 8, 10:
		goto f
	default:
	case 11:
		goto g
	case 12:
		goto h
	case 13:
		goto i
	case 14:
		goto j
	case 15:
		goto k
	}
	cn = m.G0
	h = cn - 16
	m.G0 = h
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cD
	m.StepsLeft = c - 1
	co = Fn10873(m, 8399843, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = co
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
f:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
g:
	e = base.I32_wrap_i64(f)
	t = 3
	u = i & t
	if u != t {
		g = u
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aJ == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e-8)))
	g = aL & 3
c:
	y = 7
	z = g | e&y
	if z == y {
		goto m
	}
	A = z
n:
	switch A {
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
	default:
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8610817
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(f)
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	m.StepsLeft = c - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, r, b+12, aC)
	a = m.M
	c = m.StepsLeft
	if aF == 0 {
		goto A
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	U = cr | -493921239040
B:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = s
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	goto b
k:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(f)
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	m.StepsLeft = c - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, p, b+12, at)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		goto C
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	T = cq | -485331304448
D:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = q
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	goto b
h:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(f)
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = c - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, n, b+12, ak)
	a = m.M
	c = m.StepsLeft
	if an == 0 {
		goto E
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	if Q == 0 {
		goto F
	}
	R = Q | -498216206336
G:
	S = R
H:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = o
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	goto b
j:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(f)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = c - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, k, b+12, ab)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		goto I
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	P = cp | -489626271744
J:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = l
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	goto b
d:
	j = i & 15
	goto e
I:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	P = -523986010112
	goto J
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	S = -523986010112
	goto H
F:
	R = -532575944704
	goto G
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	T = -523986010112
	goto D
A:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	U = -523986010112
	goto B
l:
	v = 7
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	w = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[27])))
	if uint32(v) <= uint32(w) {
		goto K
	}
	x = w
L:
	g = x
	goto c
K:
	x = v
	goto L
a:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = O
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cm)
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	goto b
M:
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cC | -502511173632
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
	m.StepsLeft = c - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, N, b+12, cg)
	a = m.M
	c = m.StepsLeft
	if cj == 0 {
		goto N
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cB | -502511173632
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	m.StepsLeft = c - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, L, b+12, b8)
	a = m.M
	c = m.StepsLeft
	if cb == 0 {
		goto O
	}
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cA | -502511173632
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+36))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, K, b+12, b0)
	a = m.M
	c = m.StepsLeft
	if b3 == 0 {
		goto P
	}
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cz | -502511173632
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	m.StepsLeft = c - 1
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, J, b+12, bS)
	a = m.M
	c = m.StepsLeft
	if bV == 0 {
		goto Q
	}
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cy | -493921239040
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	m.StepsLeft = c - 1
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, I, b+12, bK)
	a = m.M
	c = m.StepsLeft
	if bN == 0 {
		goto R
	}
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cx | -485331304448
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	m.StepsLeft = c - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, H, b+12, bC)
	a = m.M
	c = m.StepsLeft
	if bF == 0 {
		goto S
	}
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cw | -489626271744
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	m.StepsLeft = c - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, G, b+12, bu)
	a = m.M
	c = m.StepsLeft
	if bx == 0 {
		goto T
	}
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cv | -502511173632
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	m.StepsLeft = c - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, F, b+12, bm)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		goto U
	}
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cu | -502511173632
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	m.StepsLeft = c - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, E, b+12, be)
	a = m.M
	c = m.StepsLeft
	if bh == 0 {
		goto V
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	if V == 0 {
		goto W
	}
	W = V | -498216206336
X:
	d = W
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	m.StepsLeft = c - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, D, b+12, a6)
	a = m.M
	c = m.StepsLeft
	if a9 == 0 {
		goto Y
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = ct | -502511173632
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m.StepsLeft = c - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, C, b+12, aY)
	a = m.M
	c = m.StepsLeft
	if a1 == 0 {
		goto Z
	}
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	d = cs | -502511173632
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e & -8
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = c - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, B, b+12, aQ)
	a = m.M
	c = m.StepsLeft
	if aT != 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	d = -523986010112
	goto a
m:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[13])))
	A = aN
	goto n
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	d = -523986010112
	goto a
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	d = -523986010112
	goto a
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bj)
	d = -523986010112
	goto a
W:
	W = -532575944704
	goto X
U:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(br)
	d = -523986010112
	goto a
T:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(bz)
	d = -523986010112
	goto a
S:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bH)
	d = -523986010112
	goto a
R:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(bP)
	d = -523986010112
	goto a
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(bX)
	d = -523986010112
	goto a
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(b5)
	d = -523986010112
	goto a
O:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(cd)
	d = -523986010112
	goto a
N:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(cl)
	d = -523986010112
	goto a
}
func Fn4068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c5, j, a2, c6, c7, a3, c8, a4, ad, c9, da, a5, db, q, dc, dd int32
	var ae, a6, H, de, df, I, af, ag, ah, dg, dh, ai, n, di, aj, ak int32
	var dj, a7, dk, dl, dm, dn, do, c, al, dp, d, J, a8, dq, a9, am int32
	var y, ba, h, an, z, A, B, g, C, k, ao, bb, bc, bd, r, ap int32
	var aq, be, ar, dr, bf, bg, bh, as, bi, bj, s, ds, bk, bl, bm, dt int32
	var bn, bo, du, bp, bq, dv, br, bs, bt, dw, bu, bv, at, au, bw, bx int32
	var by, bz, bA, bB, bC, bD, D, bE, bF, bG, bH, av, bI, bJ, bK, K int32
	var L, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, N, O, bW, bX int32
	var bY, bZ, aw, b0, ax, b1, b2, dx, P, b3, ay, b4, az, b5, dy, Q int32
	var E, e, b6, dz, t, R, o, b7, aA, S, b8, T, U, dA, b9, ca int32
	var dB, dC, dD, dE, cb, dF, cc, dG, cd, ce, dH, cf, cg, dI, dJ, ch int32
	var dK, aB, dL, ci, aC, cj, dM, l, F, f, ck, cl, V, cm, dN, u int32
	var W, p, cn, aD, X, co, Y, Z, dO, cp, cq, dP, dQ, dR, dS, cr int32
	var dT, cs, dU, ct, cu, dV, cv, cw, dW, dX, cx, dY, aE, dZ, cy, aa int32
	var aF, cz, d0, d1, d2, d3, d4, aG, d5, aH, d6, d7, cA, aI, ab, v int32
	var d8, cB, G, d9, aJ, ea, cC, cD, aK, aL, cE, eb, ec, aM, ed, cF int32
	var cG, aN, aO, cH, ee, ef, aP, cI, eg, eh, ei, ej, cJ, ek, aQ, w int32
	var i, ac, aR, cK, el, cL, cM, em, cN, en, aS, eo, cO, ep, eq, er int32
	var es, et, eu, ev, cP, cQ, aT, aU, ew, ex, aV, cR, ey, ez, cS, cT int32
	var eA, cU, eB, eC, cV, aW, eD, cW, eE, eF, cX, cY, eG, eH, aX, cZ int32
	var c0, c1 int32
	var c2, aY, c3, eI, eJ, eK, eL, eM, c4, eN, eO, eP, eQ, eR, eS, aZ int64
	var a0, x, a1 int64
	_, _, _, _ = dL, dZ, ei, ej
	c5 = m.G0
	j = c5 - 16
	m.G0 = j
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if c6&145 != 1 {
		aQ = a2
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if a3 <= 0 {
		aQ = a2
		goto m
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a4 = a3
	ad = 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a5 = da + ad
	db = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	if db != 1 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	dd = Fn4078(m, q, dc)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a6 == 0 {
		goto y
	}
	c = a6
	al = ae
z:
	dp = m.G0
	d = dp - 304
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J < 2 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = dq
	am = a8 + 8
	y = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(am)))
	if uint32(a9+1) < uint32(base.I32_wrap_i64(c2)) {
		goto B
	}
	if y == J {
		goto i
	}
	h = y
	an = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int64)(unsafe.Add(a, uint32(z+an<<3)))
	A = base.I32_wrap_i64(int64(uint64(aY) >> 32))
	B = base.I32_wrap_i64(aY)
	g = h
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = g << 3
	k = g
	ao = z - 8 + C
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 0
	if k <= bb {
		r = bb
		goto F
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	if uint32(A+1) < uint32(base.I32_wrap_i64(c3)) {
		goto G
	}
	bc = 1
	bd = k - bc
	if uint32(B) <= uint32(base.I32_wrap_i64(int64(uint64(c3)>>32))+bc) {
		k = bd
		ao = ao - 8
		goto E
	}
	r = bd + 1
F:
	if g == r {
		goto H
	}
	bv = r << 3
	at = z + bv
	au = r + 1
	if g == au {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C+z-4)))
	if uint32(A) < uint32(bA) {
		goto J
	}
	bB = A
K:
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(B) < uint32(bC) {
		goto L
	}
	bD = bC
M:
	if h <= g {
		goto d
	}
	D = h - g
	if g <= r {
		goto N
	}
	bS = 0
	if g+1 != h {
		goto O
	}
	b0 = bS
P:
	ax = 3
	b1 = b0 << (uint(ax) % 32)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = *(*int64)(unsafe.Add(a, uint32(b2+g<<(uint(ax)%32)+b1)))
	*(*int64)(unsafe.Add(a, uint32(b1+(b2+au<<(uint(ax)%32))))) = eS
d:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dx+bv))) = base.I64_extend_i32_u(bD) | base.I64_extend_i32_u(bB)<<32
	P = h - g + r + 1
o:
	b3 = an + 1
	if b3 < J {
		h = P
		an = b3
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = aZ
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 204
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = 4785074604081152
	if ay <= b4 {
		goto p
	}
	if c8&1 == 0 {
		goto Q
	}
	aC = 0
	cj = ay
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int64)(unsafe.Add(a, uint32(dM+aC)))
	l = base.I32_wrap_i64(x)
	if 65535 < uint32(l) {
		goto j
	}
	if 281474976710655 < uint64(x) {
		goto S
	}
	F = base.I32_wrap_i64(int64(uint64(x) >> 32))
T:
	if base.B2i32(uint32(F) < 57344)&base.B2i32(55296 <= uint32(l)) != 0 {
		goto j
	}
	f = d + 152
	if base.B2i32(uint32(l) < 377)&base.B2i32(1614907703296 <= uint64(x))|(base.B2i32(uint32(l) < 925)&base.B2i32(3968549781504 <= uint64(x))|base.B2i32(uint32(l) < 957)&base.B2i32(4105988734976 <= uint64(x))) != 0 {
		goto U
	}
	if 255 < uint32(l) {
		goto j
	}
	ck = 255
	if uint32(ck) <= uint32(F) {
		goto V
	}
	cl = F
W:
	V = cl
X:
	cm = 0
	dN = m.G0
	u = dN - 16
	m.G0 = u
	if cm < l {
		goto Y
	}
	W = cm
Z:
	if 1114111 <= W {
		goto aa
	}
	p = W
ab:
	cn = 0
	if cn < V {
		goto ac
	}
	aD = cn
ad:
	if 1114111 <= aD {
		goto ae
	}
	X = aD
af:
	if uint32(W) < uint32(X) {
		goto ag
	}
	if p != X {
		goto e
	}
	m.StepsLeft = b - 1
	dZ = Fn8669(m, f, p)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = u + 16
j:
	cy = cj - 1
	if cy != 0 {
		aC = aC + 8
		cj = cy
		goto R
	}
p:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a1
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	aF = d + 152
	m.StepsLeft = b - 1
	cz = Fn8670(m, d, aF, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4016(m, aF, aa)
	a = m.M
	b = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+176))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if d0|d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+172)))
	if d2&1 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn8696(m, aF, d3, d4, 2)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if aG == 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if d5 == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(cz)+44))
	if aH == 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if d6 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8935(m, aG, aH)
	a = m.M
	b = m.StepsLeft
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if 2 <= d7 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	ei = Fn8674(m, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ej = Fn8674(m, d+152)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 304
n:
	cJ = a4 - 1
	if cJ != 0 {
		a4 = cJ
		ad = ad + 12
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = ek
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aR = ac + 1
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = aR
	cK = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if uint32(cK) <= uint32(aR) {
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if uint32(j) <= uint32(el) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = ac
aj:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if cO&3 != 0 {
		goto r
	}
	ep = cO | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	m.StepsLeft = b - 1
	m.T0[er].(func(*base.Module, int32, int32))(m, w, l0)
	a = m.M
	b = m.StepsLeft
	es = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	et = es&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(et)
r:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eu != 0 {
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if 0 < cP {
		goto ak
	}
al:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if eA != 0 {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	eB = *(*int32)(unsafe.Add(a, uint32(cU)))
	eC = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	cV = 12
	aW = eB + eC*cV
	eD = *(*int32)(unsafe.Add(a, uint32(aW-cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aW-8)))
	switch cW {
	case 0:
		goto am
	case 1:
		cX = cW
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	de = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(de) <= 11 {
		goto ao
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = (0-af)&7 + af
	ah = ag + 12
	dg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(dg) < uint32(ah))|base.B2i32(uint32(ah) < uint32(af)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	if ag != 0 {
		n = ag
		goto ap
	}
t:
	m.StepsLeft = b - 1
	dh = Fn2611(m, H, 12)
	a = m.M
	b = m.StepsLeft
	ai = dh
aq:
	if ai == 0 {
		goto ar
	}
	n = ai
ap:
	di = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak < aj {
		goto as
	}
	a7 = 0
at:
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if dk == 0 {
		goto an
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(q)+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn4079(m, dl, n, 0, dm)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = do
	al = dn
	goto z
ar:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	df = Fn2612(m, H, 12)
	a = m.M
	b = m.StepsLeft
	ai = df
	goto aq
as:
	m.StepsLeft = b - 1
	dj = Fn4037(m, di, aj)
	a = m.M
	b = m.StepsLeft
	a7 = dj
	goto at
B:
	ba = y + 1
	if J != ba {
		a9 = base.I32_wrap_i64(int64(uint64(c2) >> 32))
		am = am + 8
		y = ba
		goto A
	}
	goto i
G:
	g = k - 1
	goto D
H:
	if g < h {
		goto au
	}
	bu = z
av:
	*(*int64)(unsafe.Add(a, uint32(bu+g<<3))) = aY
	P = h + 1
	goto o
au:
	ap = h - g
	aq = ap & 3
	if aq != 0 {
		goto aw
	}
	as = ap
ax:
	if uint32(g-h) <= 4294967292 {
		goto ay
	}
az:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = dw
	goto av
aw:
	be = aq
	ar = h << 3
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = dr + ar
	bg = 8
	eI = *(*int64)(unsafe.Add(a, uint32(bf-bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = eI
	bh = be - 1
	if bh != 0 {
		be = bh
		ar = ar - bg
		goto aA
	}
	as = ap - aq
	goto ax
ay:
	bi = 3
	bj = as + 4
	s = as<<(uint(bi)%32) + g<<(uint(bi)%32) - 32
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = ds + s
	bl = 32
	bm = 24
	eJ = *(*int64)(unsafe.Add(a, uint32(bk+bm)))
	*(*int64)(unsafe.Add(a, uint32(bk+bl))) = eJ
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = dt + s
	bo = 16
	eK = *(*int64)(unsafe.Add(a, uint32(bn+bo)))
	*(*int64)(unsafe.Add(a, uint32(bn+bm))) = eK
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = du + s
	bq = 8
	eL = *(*int64)(unsafe.Add(a, uint32(bp+bq)))
	*(*int64)(unsafe.Add(a, uint32(bp+bo))) = eL
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	br = dv + s
	eM = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(br+bq))) = eM
	bs = 4
	bt = bj - bs
	if bs < bt {
		bj = bt
		s = s - bl
		goto aB
	}
	goto az
I:
	c4 = *(*int64)(unsafe.Add(a, uint32(at)))
	bw = base.I32_wrap_i64(int64(uint64(c4) >> 32))
	if uint32(bw) < uint32(A) {
		goto aC
	}
	bx = bw
aD:
	by = base.I32_wrap_i64(c4)
	if uint32(B) < uint32(by) {
		goto aE
	}
	bz = by
aF:
	*(*int64)(unsafe.Add(a, uint32(at))) = base.I64_extend_i32_u(bx)<<32 | base.I64_extend_i32_u(bz)
	P = h
	goto o
aC:
	bx = A
	goto aD
aE:
	bz = B
	goto aF
J:
	bB = bA
	goto K
L:
	bD = B
	goto M
N:
	if D&1 != 0 {
		goto aG
	}
	av = D
aH:
	if h == g+1 {
		goto d
	}
	bI = av << 3
	bJ = 0
	if bJ < k {
		goto aI
	}
	bK = bJ
aJ:
	K = bI + bK<<3
	L = bI + C - 8
	bL = av + 2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	eO = *(*int64)(unsafe.Add(a, uint32(L+bM)))
	*(*int64)(unsafe.Add(a, uint32(bM+K))) = eO
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = 8
	eP = *(*int64)(unsafe.Add(a, uint32(L+bN-bO)))
	*(*int64)(unsafe.Add(a, uint32(bN+K-bO))) = eP
	bP = 16
	bQ = 2
	bR = bL - bQ
	if bQ < bR {
		K = K - bP
		L = L - bP
		bL = bR
		goto aK
	}
	goto d
aG:
	bE = D - 1
	bF = 3
	bG = bE << (uint(bF) % 32)
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	eN = *(*int64)(unsafe.Add(a, uint32(bH+C+bG)))
	*(*int64)(unsafe.Add(a, uint32(bG+(bH+au<<(uint(bF)%32))))) = eN
	av = bE
	goto aH
aI:
	bK = k
	goto aJ
O:
	bT = 0
	if bT < k {
		goto aL
	}
	bU = bT
aM:
	bV = bS
	N = bU<<3 + 16
	O = C
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = 8
	eQ = *(*int64)(unsafe.Add(a, uint32(bW+O)))
	*(*int64)(unsafe.Add(a, uint32(bW+N-bX))) = eQ
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	eR = *(*int64)(unsafe.Add(a, uint32(bY+O+bX)))
	*(*int64)(unsafe.Add(a, uint32(bY+N))) = eR
	bZ = 16
	aw = bV + 2
	if D&-2 != aw {
		bV = aw
		N = N + bZ
		O = O + bZ
		goto aN
	}
	if D&1 == 0 {
		goto d
	}
	b0 = aw
	goto P
aL:
	bU = k
	goto aM
Q:
	az = 0
	b5 = ay
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int64)(unsafe.Add(a, uint32(dy+az)))
	Q = base.I32_wrap_i64(a0)
	if 65535 < uint32(Q) {
		goto u
	}
	if 281474976710655 < uint64(a0) {
		goto aP
	}
	E = base.I32_wrap_i64(int64(uint64(a0) >> 32))
aQ:
	if base.B2i32(uint32(E) < 57344)&base.B2i32(55296 <= uint32(Q)) != 0 {
		goto u
	}
	e = d + 152
	b6 = 0
	dz = m.G0
	t = dz - 16
	m.G0 = t
	if b6 < Q {
		goto aR
	}
	R = b6
aS:
	if 1114111 <= R {
		goto aT
	}
	o = R
aU:
	b7 = 0
	if b7 < E {
		goto aV
	}
	aA = b7
aW:
	if 1114111 <= aA {
		goto aX
	}
	S = aA
aY:
	if uint32(R) < uint32(S) {
		goto aZ
	}
	if o != S {
		goto f
	}
	m.StepsLeft = b - 1
	dL = Fn8669(m, e, o)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = t + 16
u:
	ci = b5 - 1
	if ci != 0 {
		az = az + 8
		b5 = ci
		goto aO
	}
	goto p
aP:
	E = 65535
	goto aQ
aR:
	R = Q
	goto aS
aT:
	o = 1114111
	goto aU
aV:
	aA = E
	goto aW
aX:
	S = 1114111
	goto aY
aZ:
	b8 = 1
	T = S + b8
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if U&b8 == 0 {
		goto g
	}
	if U != 1 {
		goto a0
	}
	ca = -2
a1:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if dB|dC != 0 {
		goto g
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if dD&1 != 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = dE + U<<2
	if o == ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cb-4))) = o
	cc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E <= 1114110 {
		goto a3
	}
	m.StepsLeft = b - 1
	dJ = Fn8667(m, e, cc+1)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ch + 1
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(dK+ch<<2))) = 1114112
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aB == 0 {
		goto f
	}
	if aB != 25542640 {
		goto a4
	}
a5:
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	m.StepsLeft = b - 1
	Fn8668(m, e, t+4, 2)
	a = m.M
	b = m.StepsLeft
	goto f
a0:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(dA+U<<2-8)))
	if o < b9 {
		goto g
	}
	ca = b9
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(cb-8))) = T
	if T != 1114112 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dF - 1
	goto b
a3:
	m.StepsLeft = b - 1
	dG = Fn8667(m, e, cc+2)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cd + ce
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cf = 2
	*(*int32)(unsafe.Add(a, uint32(dH+cd<<(uint(cf)%32)))) = T
	cg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cg + ce
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(dI+cg<<(uint(cf)%32)))) = 1114112
	goto b
a4:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto a5
S:
	F = 65535
	goto T
U:
	V = F
	goto X
V:
	cl = ck
	goto W
Y:
	W = l
	goto Z
aa:
	p = 1114111
	goto ab
ac:
	aD = V
	goto ad
ae:
	X = 1114111
	goto af
ag:
	co = 1
	Y = X + co
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z&co == 0 {
		goto h
	}
	if Z != 1 {
		goto a6
	}
	cq = -2
a7:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if dP|dQ != 0 {
		goto h
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if dR&1 != 0 {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cr = dS + Z<<2
	if p == cq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cr-4))) = p
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if V <= 1114110 {
		goto a9
	}
	m.StepsLeft = b - 1
	dX = Fn8667(m, f, cs+1)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cx + 1
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dY+cx<<2))) = 1114112
c:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aE == 0 {
		goto e
	}
	if aE != 25542640 {
		goto ba
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	m.StepsLeft = b - 1
	Fn8668(m, f, u+4, 2)
	a = m.M
	b = m.StepsLeft
	goto e
a6:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(dO+Z<<2-8)))
	if p < cp {
		goto h
	}
	cq = cp
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(cr-8))) = Y
	if Y != 1114112 {
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dT - 1
	goto c
a9:
	m.StepsLeft = b - 1
	dU = Fn8667(m, f, cs+2)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ct + cu
	dV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cv = 2
	*(*int32)(unsafe.Add(a, uint32(dV+ct<<(uint(cv)%32)))) = Y
	cw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cw + cu
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dW+cw<<(uint(cv)%32)))) = 1114112
	goto c
ba:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto bb
ah:
	cA = 0
	aI = 4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	cB = d8 + aI
	G = *(*int32)(unsafe.Add(a, uint32(cB-4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	aJ = d9 - 1
	if G == aJ {
		goto bd
	}
	if v < ab {
		goto be
	}
	cF = 1
	cG = ab<<(uint(cF)%32) | cF
	m.StepsLeft = b - 1
	aN = Fn11164(m, al, cG, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aO {
		goto bf
	}
	aP = aO
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP + 1
	*(*int64)(unsafe.Add(a, uint32(aN+aP<<3))) = base.I64_extend_i32_u(G) | base.I64_extend_i32_u(aJ)<<32
l:
	cI = cA + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+168))
	eh = base.I32_div_s(eg, int32(2))
	if cI < eh {
		cA = cI
		aI = aI + 8
		goto bc
	}
	goto ai
bd:
	if v < ab {
		goto bh
	}
	cC = 1
	cD = ab<<(uint(cC)%32) | cC
	m.StepsLeft = b - 1
	aK = Fn11164(m, al, cD, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aL {
		goto bi
	}
	aM = aL
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM + 1
	*(*int64)(unsafe.Add(a, uint32(aK+aM<<3))) = base.I64_extend_i32_u(G) * 4294967297
	goto l
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ea+v<<3))) = base.I64_extend_i32_u(G) * 4294967297
	goto l
bi:
	cE = aL << 3
	if cE != 0 {
		goto bk
	}
bl:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = ec
	goto bj
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aK, eb, cE)
	goto bl
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ed+v<<3))) = base.I64_extend_i32_u(G) | base.I64_extend_i32_u(aJ)<<32
	goto l
bf:
	cH = aO << 3
	if cH != 0 {
		goto bm
	}
bn:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = ef
	goto bg
bm:
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aN, ee, cH)
	goto bn
q:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if cL != 0 {
		goto bo
	}
bp:
	aS = 1
v:
	if uint32(cK) <= uint32(aR) {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i+92+aS<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = ac
	if uint32(eo) < uint32(j) {
		goto aj
	}
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto r
bo:
	cM = 2
	em = *(*int32)(unsafe.Add(a, uint32(i)+112))
	cN = *(*int32)(unsafe.Add(a, uint32(em)+568))
	if cN == 0 {
		aS = cM
		goto v
	}
	en = *(*int32)(unsafe.Add(a, uint32(cL)+296))
	if en != cN {
		aS = cM
		goto v
	}
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = ac
	goto br
k:
	m.G0 = j + 16
	m.StepsLeft = b
	return
ak:
	cQ = cP
	aT = 8
	aU = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aV = ex + aT
	*(*int32)(unsafe.Add(a, uint32(aV-8))) = aU
	cR = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	switch cR {
	case 0:
		goto bt
	case 1:
		cS = cR
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	goto al
w:
	cT = cQ - 1
	if cT != 0 {
		cQ = cT
		aT = aT + 12
		aU = cS + aU
		goto bs
	}
	goto bu
bt:
	ey = *(*int32)(unsafe.Add(a, uint32(aV)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	cS = ez
	goto w
s:
	cY = 255
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+20)))
	aX = eH + (eD + cX)
	if uint32(cY) <= uint32(aX) {
		goto bv
	}
	cZ = aX
bw:
	c0 = 0
	if c0 <= aX {
		goto bx
	}
	c1 = c0
by:
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(c1)
	goto k
am:
	eE = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	cX = eF
	goto s
bv:
	cZ = cY
	goto bw
bx:
	c1 = cZ * 257
	goto by
}
func Fn4723(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, R, g, k, S, T, U, V, l, W, X, n, h, o int32
	var Y, p, Z, aa, q, ab, ac, ad, r, f, ae, af, ag, ah, ai, aj int32
	var ak, al, am, s, an, ao, ap, t, aq, ar, as, u, v, i, e, w int32
	var x, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, y, a2, a3, a4, z, a5, a6, a7, A, a8, a9, ba int32
	var B, bb, bc, bd, C, be, bf, bg, D, bh, bi, bj, E, bk, bl, bm int32
	var F, bn, bo, bp, bq, br, bs, bt, bu, G, H, bv, bw, bx, I, J int32
	var by, bz, bA, K, bB, bC, bD, L, bE, bF, bG, N, bH, bI, bJ, O int32
	var bK, bL, bM, bN, P, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, Q, bW, bX, bY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = V, ah, am, ap, as, av, aA, aH, aL, aP, aT, aX, a1, a4, a7, ba
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bg, bj, bm, bp, bu, bx, bA, bD, bG, bJ, bM, bQ, bU
	j = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if R != 0 {
		goto d
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != 0 {
		goto f
	}
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+968))
	if ad != 3 {
		goto h
	}
i:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	g = j
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l1, S+g, 8425691)
	a = m.M
	b = m.StepsLeft
	l = k + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(l) < uint32(W) {
		g = g + 4
		k = l
		goto j
	}
	goto e
f:
	n = 0
	h = n
	o = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8500713
	p = h + Y
	bV = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bV
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aa == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if Q == bW {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = Q
c:
	q = o + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(q) < uint32(ab) {
		h = h + 8
		o = q
		goto k
	}
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != r {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N != 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 0 {
		goto v
	}
w:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bN
	P = d + -40
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	m.StepsLeft = b - 1
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, l1, P, 8483161)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, l1, P, 8443017)
	a = m.M
	b = m.StepsLeft
	goto i
l:
	f = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8409394)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	switch ai {
	case 0:
		goto b
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto m
b:
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	v = f + 32
	if u != v {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if H != 0 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != l0 {
		f = I
		goto x
	}
	goto A
z:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto F
	}
G:
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8537434)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8425711)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8425615)
	a = m.M
	b = m.StepsLeft
	goto G
B:
	i = u
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if w != 16 {
		goto J
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e = bq
	goto I
a:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != v {
		i = G
		goto H
	}
	goto C
K:
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8425747)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	switch w {
	case 0:
		goto L
	default:
		goto a
	case 2:
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 10:
		goto T
	case 11:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 15:
		goto X
	}
	goto K
X:
	m.StepsLeft = b - 1
	Fn4724(m, e, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if C != 0 {
		goto Y
	}
Z:
	D = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if D != 0 {
		goto aa
	}
ab:
	E = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if E != 0 {
		goto ac
	}
ad:
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if F == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto a
W:
	m.StepsLeft = b - 1
	Fn4724(m, e, l1)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if y != 0 {
		goto ae
	}
af:
	z = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if z != 0 {
		goto ag
	}
ah:
	A = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if A != 0 {
		goto ai
	}
aj:
	B = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if B == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto a
V:
	m.StepsLeft = b - 1
	Fn4724(m, e, l1)
	a = m.M
	b = m.StepsLeft
	goto a
U:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8502484)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8502511)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8502532)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8402768)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508645)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8402839)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if aB != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8495520
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bY
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8402823)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	bX = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8533820
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bX
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8502660)
	a = m.M
	b = m.StepsLeft
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto aj
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508623)
	a = m.M
	b = m.StepsLeft
	goto ad
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8487475)
	a = m.M
	b = m.StepsLeft
	goto E
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8534840)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8534840)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8534840)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8534840)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8534840)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn4785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, v, cr, A, cs, ct, V, cu, aF, aG, aH, W, aI, aJ, aK, aL int32
	var X, aM, aN, B, cv, cw, cx, cy, C, cz, aO, cA, p, w, cB, h int32
	var cC, D, cD, cE, aP, aQ, aR, E, aS, Y, aT, F, cF, aU, Z, aV int32
	var aa, cG, cH, cI, cJ, aW, aX, aY, q, G, aZ, cK, cL, cM, a0, a1 int32
	var a2, cN, ab, cO, o, c, H, a3, I, cP, cQ, a4, cR, cS, cT, a5 int32
	var cU, cV, ac, cW, cX, cY, a6, cZ, c0, c1, c2, c3, a7, J, ad, c4 int32
	var c5, c6, c7, c8, c9, a8, k, a9, ba, da, db, dc, bb, dd, de, df int32
	var bc, dg, dh, bd, be, x, di, i, dj, K, dk, dl, bf, bg, bh, L int32
	var bi, ae, bj, N, dm, bk, af, bl, ag, dn, do, dp, dq, bm, bn, bo int32
	var r, O, bp, dr, ds, dt, bq, br, bs, du, ah, dv, s, f, bt, bu int32
	var dw, dx, dy, bv, dz, dA, dB, bw, dC, dD, ai, dE, dF, dG, bx, dH int32
	var dI, dJ, dK, dL, by, d, aj, bz, dM, dN, dO, bA, dP, dQ, dR, bB int32
	var dS, dT, ak, dU, dV, dW, bC, dX, dY, dZ, bD, d0, d1, al, d2, d3 int32
	var d4, d5, bE, d6, d7, d8, am, d9, ea, bF, eb, ec, ed, bG, ee, ef int32
	var an, eg, eh, ei, bH, ej, ek, el, em, en, bI, P, ao, eo, ep, eq int32
	var er, es, et, bJ, l, bK, bL, eu, ev, ew, bM, ex, ey, ez, bN, eA int32
	var eB, bO, bP, y, eC, j, eD, Q, eE, eF, bQ, bR, bS, R, bT, ap int32
	var bU, S, eG, bV, aq, bW, ar, eH, eI, eJ, eK, bX, bY, bZ, t, T int32
	var b0, eL, eM, eN, b1, b2, b3, eO, as, eP, u, g, b4, b5, eQ, eR int32
	var eS, b6, eT, eU, eV, b7, eW, eX, at, eY, eZ, e0, b8, e1, e2, e3 int32
	var e4, e5, e, au, b9, e6, e7, e8, ca, e9, fa, fb, cb, fc, fd, av int32
	var fe, ff, fg, cc, fh, fi, fj, cd, fk, fl, aw, fm, fn, fo, fp, ce int32
	var fq, fr, fs, ax, cf, cg, n, ay, ch, ft, fu, fv, ci, fw, cj, fx int32
	var fy, fz, fA, ck, z int32
	var cl, cm, cn, fB, az, aA, co, fC, aB, aC, cp, fD, aD, aE, cq int64
	U = l1
	v = 0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cr == v {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	V = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if uint32(cu-5) < 4294967292 {
		z = v
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if aF != 0 {
		goto q
	}
	B = 1
e:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+296))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx<<3)+uint32(_consts[28]))))
	if cy&16 != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	p = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	w = 3
	cB = m.G0
	h = cB - 32
	m.G0 = h
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aP = *(*int32)(unsafe.Add(a, uint32(cE)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aQ == w {
		goto t
	}
	if aP != 25455664 {
		goto i
	}
	aR = D + 16
	E = 0
u:
	az = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if az&4294967294 == 0 {
		q = w
		G = E
		goto f
	}
	if E != 0 {
		goto v
	}
	aS = -3
w:
	Y = aS + w
	aT = base.I32_wrap_i64(az) >> 1
	if uint32(Y) < uint32(aT) {
		aa = Y
		co = az
		goto j
	}
	aW = Y
	aX = aT
	aY = E
x:
	q = aW - aX + 3
	G = aY
f:
	switch aQ - 1 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return z
q:
	aK = 1
	aL = aF
	X = V
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int64)(unsafe.Add(a, uint32(X)))
	if 18446743536838639615 < uint64(cn) {
		z = v
		goto a
	}
	aM = base.B2i32(18446743532543672319 < uint64(cn)) & aK
	aN = aL - 1
	if aN != 0 {
		aK = aM
		aL = aN
		X = X + 8
		goto A
	}
	B = aM
	goto e
B:
	aG = 1
	aH = A
	W = base.I32_wrap_i64(int64(uint64(cl) >> 32))
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int64)(unsafe.Add(a, uint32(W)))
	if 18446743536838639615 < uint64(cm) {
		z = v
		goto a
	}
	aI = base.B2i32(18446743532543672319 < uint64(cm)) & aG
	aJ = aH - 1
	if aJ != 0 {
		aG = aI
		aH = aJ
		W = W + 8
		goto C
	}
	B = aI
	goto e
p:
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	A = base.I32_wrap_i64(cl)
	if base.B2i32(A == 0)|base.B2i32(4 < uint32(A)) != 0 {
		z = v
		goto a
	}
	if A != 0 {
		goto B
	}
	B = 1
	goto e
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+64))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = cz + aO
	cA = *(*int32)(unsafe.Add(a, uint32(C)+72))
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = cA + aO
	goto s
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = c + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B != 0 {
		goto E
	}
	if I == a3 {
		goto F
	}
	bF = I
G:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ec = 10
	*(*uint8)(unsafe.Add(a, uint32(bF+eb))) = uint8(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = ed + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	an = bG
H:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eg == an {
		goto I
	}
	bH = an
J:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(bH+ej))) = uint8(ek)
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = el + 1
K:
	en = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = en + bI
	m.StepsLeft = b - 1
	Fn4706(m, c, o)
	a = m.M
	b = m.StepsLeft
	P = bI
	ao = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if eo == 0 {
		goto M
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es-4)))
	bJ = et
N:
	if uint32(bJ) <= uint32(P) {
		goto O
	}
	bP = 3
	y = (P + bP) & 255
	eC = m.G0
	j = eC - 32
	m.G0 = j
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(Q)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bR == bP {
		goto P
	}
	if bQ != 25455664 {
		goto k
	}
	bS = Q + 16
	R = 0
Q:
	aD = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	if aD&4294967294 == 0 {
		t = y
		T = R
		goto g
	}
	if R != 0 {
		goto R
	}
	bT = -3
S:
	ap = bT + y
	bU = base.I32_wrap_i64(aD) >> 1
	if uint32(ap) < uint32(bU) {
		ar = ap
		cq = aD
		goto l
	}
	bX = ap
	bY = bU
	bZ = R
T:
	t = bX - bY + 3
	T = bZ
g:
	switch bR - 1 {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = h + 32
	goto D
j:
	if co&4294967288 == 0 {
		goto W
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cJ = Fn4829(m, cI, p, aa)
	a = m.M
	b = m.StepsLeft
	o = cJ
	goto b
i:
	F = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if aU == F {
		q = w
		G = F
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(aU+24)))
	if aA&4294967294 == 0 {
		q = w
		G = F
		goto f
	}
	Z = 0
	aV = base.I32_wrap_i64(aA) >> 1
	if uint32(aV) <= uint32(Z) {
		aW = Z
		aX = aV
		aY = F
		goto x
	}
	aa = Z
	co = aA
	goto j
t:
	if aP != 25455664 {
		goto i
	}
	fB = *(*int64)(unsafe.Add(a, uint32(D+24)))
	aR = D + 16
	E = base.B2i32(fB&4294967294 != 0)
	goto u
v:
	aS = -2
	goto w
W:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cH = Fn4759(m, cG, p, aa<<3+40)
	a = m.M
	b = m.StepsLeft
	o = cH
	goto b
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		goto X
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	m.StepsLeft = b - 1
	cO = Fn4830(m, a1, q&255, a0-ab, h+16)
	a = m.M
	b = m.StepsLeft
	o = cO
	goto b
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aZ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	m.StepsLeft = b - 1
	cM = Fn4830(m, cL, q&255, cK, h+8)
	a = m.M
	b = m.StepsLeft
	o = cM
	goto b
X:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a2
	m.StepsLeft = b - 1
	cN = Fn4830(m, a1, q&255, a0, h+12)
	a = m.M
	b = m.StepsLeft
	o = cN
	goto b
m:
	ft = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ft == ay {
		goto Y
	}
	ci = ay
Z:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(ci+fw))) = uint8(cj)
	fx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = fx + cj
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(n)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = fz + 1
	m.StepsLeft = b - 1
	Fn4706(m, n, ch)
	a = m.M
	b = m.StepsLeft
	fA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto ab
	}
	ck = 8476536
ac:
	*(*int32)(unsafe.Add(a, uint32(fA)+308)) = ck
	z = 1
	goto a
E:
	if I == a3 {
		goto ad
	}
	a4 = I
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cS = 11
	*(*uint8)(unsafe.Add(a, uint32(a4+cR))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = cT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	ac = a5
af:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cW == ac {
		goto ag
	}
	a6 = ac
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+cZ))) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1 + 1
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c3 + a7
	m.StepsLeft = b - 1
	Fn4706(m, c, o)
	a = m.M
	b = m.StepsLeft
	J = a7
	ad = o
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if c4 == 0 {
		goto ak
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8-4)))
	a8 = c9
al:
	if uint32(a8) <= uint32(J) {
		goto am
	}
	be = 3
	x = (J + be) & 255
	di = m.G0
	i = di - 32
	m.G0 = i
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bf = *(*int32)(unsafe.Add(a, uint32(dl)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bg == be {
		goto an
	}
	if bf != 25455664 {
		goto n
	}
	bh = K + 16
	L = 0
ao:
	aB = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	if aB&4294967294 == 0 {
		r = x
		O = L
		goto h
	}
	if L != 0 {
		goto ap
	}
	bi = -3
aq:
	ae = bi + x
	bj = base.I32_wrap_i64(aB) >> 1
	if uint32(ae) < uint32(bj) {
		ag = ae
		cp = aB
		goto o
	}
	bm = ae
	bn = bj
	bo = L
ar:
	r = bm - bn + 3
	O = bo
h:
	switch bg - 1 {
	case 0:
		goto as
	default:
	case 2:
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = cV
	goto af
ad:
	m.StepsLeft = b - 1
	cP = Fn11088(m, H, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto au
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = cQ
	goto ae
av:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(c2)
	goto ai
ag:
	m.StepsLeft = b - 1
	cX = Fn11088(m, H, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto av
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = cY
	goto ah
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a8 = c5
	goto al
am:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = k + 16
	ba = *(*int32)(unsafe.Add(a, uint32(k)+20))
	da = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ba == da {
		goto aw
	}
	bb = ba
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	de = 48
	*(*uint8)(unsafe.Add(a, uint32(bb+dd))) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bc = df + 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bc
	bd = bc
ay:
	cg = a9
	n = k
	ay = bd
	ch = ad
	goto m
az:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = dh
	goto ay
aw:
	m.StepsLeft = b - 1
	db = Fn11088(m, a9, 1, 64)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto az
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bb = dc
	goto ax
aA:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = f + 16
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bu == dw {
		goto aB
	}
	bv = bu
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dA = 11
	*(*uint8)(unsafe.Add(a, uint32(bv+dz))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bw = dB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bw
	ai = bw
aD:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if dE == ai {
		goto aE
	}
	bx = ai
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(bx+dH))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dJ + 1
aG:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+68))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dL + by
	m.StepsLeft = b - 1
	Fn4706(m, f, s)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = d + 16
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bz == dM {
		goto aH
	}
	bA = bz
aI:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = 214
	*(*uint8)(unsafe.Add(a, uint32(bA+dP))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bB = dR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bB
	ak = bB
aJ:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dU == ak {
		goto aK
	}
	bC = ak
aL:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+dX))) = uint8(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bD
	al = bD
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = d2 + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if d3 == al {
		goto aN
	}
	bE = al
aO:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(bE+d6))) = uint8(U)
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d7 + 1
aP:
	m.StepsLeft = b - 1
	Fn4706(m, d, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, d, s)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = am + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, am)
	a = m.M
	b = m.StepsLeft
	J = J + by
	ad = am
	goto aj
c:
	m.G0 = i + 32
	goto aA
o:
	if cp&4294967288 == 0 {
		goto aQ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dq = Fn4829(m, dp, p, ag)
	a = m.M
	b = m.StepsLeft
	s = dq
	goto c
n:
	N = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(dm)))
	if bk == N {
		r = x
		O = N
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(bk+24)))
	if aC&4294967294 == 0 {
		r = x
		O = N
		goto h
	}
	af = x - 3
	bl = base.I32_wrap_i64(aC) >> 1
	if uint32(bl) <= uint32(af) {
		bm = af
		bn = bl
		bo = N
		goto ar
	}
	ag = af
	cp = aC
	goto o
an:
	if bf != 25455664 {
		goto n
	}
	fC = *(*int64)(unsafe.Add(a, uint32(K+24)))
	bh = K + 16
	L = base.B2i32(fC&4294967294 != 0)
	goto ao
ap:
	bi = -2
	goto aq
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	do = Fn4759(m, dn, p, ag<<3+40)
	a = m.M
	b = m.StepsLeft
	s = do
	goto c
at:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto aR
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	m.StepsLeft = b - 1
	dv = Fn4830(m, br, r&255, bq-ah, i+16)
	a = m.M
	b = m.StepsLeft
	s = dv
	goto c
as:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bp
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bp
	m.StepsLeft = b - 1
	dt = Fn4830(m, ds, r&255, dr, i+8)
	a = m.M
	b = m.StepsLeft
	s = dt
	goto c
aR:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bs
	m.StepsLeft = b - 1
	du = Fn4830(m, br, r&255, bq, i+12)
	a = m.M
	b = m.StepsLeft
	s = du
	goto c
aS:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = dD
	goto aD
aB:
	m.StepsLeft = b - 1
	dx = Fn11088(m, bt, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto aS
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = dy
	goto aC
aT:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(dK)
	goto aG
aE:
	m.StepsLeft = b - 1
	dF = Fn11088(m, bt, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		goto aT
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bx = dG
	goto aF
aU:
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = dT
	goto aJ
aH:
	m.StepsLeft = b - 1
	dN = Fn1773(m, aj, 1)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		goto aU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = dO
	goto aI
aV:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = d1
	goto aM
aK:
	m.StepsLeft = b - 1
	dV = Fn1773(m, aj, 1)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto aV
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = dW
	goto aL
aW:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(d8)
	goto aP
aN:
	m.StepsLeft = b - 1
	d4 = Fn1773(m, aj, 1)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto aW
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = d5
	goto aO
aX:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = ef
	goto H
F:
	m.StepsLeft = b - 1
	d9 = Fn11088(m, H, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		goto aX
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = ea
	goto G
aY:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(em)
	goto K
I:
	m.StepsLeft = b - 1
	eh = Fn11088(m, H, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto aY
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = ei
	goto J
M:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bJ = ep
	goto N
O:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = l + 16
	bL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if bL == eu {
		goto aZ
	}
	bM = bL
a0:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ey = 49
	*(*uint8)(unsafe.Add(a, uint32(bM+ex))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bN = ez + 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bN
	bO = bN
a1:
	cg = bK
	n = l
	ay = bO
	ch = ao
	goto m
a2:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = eB
	goto a1
aZ:
	m.StepsLeft = b - 1
	ev = Fn11088(m, bK, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto a2
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bM = ew
	goto a0
a3:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = g + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if b5 == eQ {
		goto a4
	}
	b6 = b5
a5:
	eT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eU = 10
	*(*uint8)(unsafe.Add(a, uint32(b6+eT))) = uint8(eU)
	eV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = eV + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b7
	at = b7
a6:
	eY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if eY == at {
		goto a7
	}
	b8 = at
a8:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b8+e1))) = uint8(e2)
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e3 + 1
a9:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = e5 + 1
	m.StepsLeft = b - 1
	Fn4706(m, g, u)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = e + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b9 == e6 {
		goto ba
	}
	ca = b9
bb:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fa = 215
	*(*uint8)(unsafe.Add(a, uint32(ca+e9))) = uint8(fa)
	fb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cb = fb + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cb
	av = cb
bc:
	fe = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if fe == av {
		goto bd
	}
	cc = av
be:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(cc+fh))) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cd = fj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cd
	aw = cd
bf:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = fm + 1
	fn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if fn == aw {
		goto bg
	}
	ce = aw
bh:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(ce+fq))) = uint8(U)
	fr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fr + 1
bi:
	m.StepsLeft = b - 1
	Fn4706(m, e, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, e, u)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ax + cf
	m.StepsLeft = b - 1
	Fn4706(m, e, ax)
	a = m.M
	b = m.StepsLeft
	P = P + cf
	ao = ax
	goto L
d:
	m.G0 = j + 32
	goto a3
l:
	if cq&4294967288 == 0 {
		goto bj
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eK = Fn4829(m, eJ, p, ar)
	a = m.M
	b = m.StepsLeft
	u = eK
	goto d
k:
	S = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bV = *(*int32)(unsafe.Add(a, uint32(eG)))
	if bV == S {
		t = y
		T = S
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(bV+24)))
	if aE&4294967294 == 0 {
		t = y
		T = S
		goto g
	}
	aq = y - 3
	bW = base.I32_wrap_i64(aE) >> 1
	if uint32(bW) <= uint32(aq) {
		bX = aq
		bY = bW
		bZ = S
		goto T
	}
	ar = aq
	cq = aE
	goto l
P:
	if bQ != 25455664 {
		goto k
	}
	fD = *(*int64)(unsafe.Add(a, uint32(Q+24)))
	bS = Q + 16
	R = base.B2i32(fD&4294967294 != 0)
	goto Q
R:
	bT = -2
	goto S
bj:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eI = Fn4759(m, eH, p, ar<<3+40)
	a = m.M
	b = m.StepsLeft
	u = eI
	goto d
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != 0 {
		goto bk
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = as
	m.StepsLeft = b - 1
	eP = Fn4830(m, b2, t&255, b1-as, j+16)
	a = m.M
	b = m.StepsLeft
	u = eP
	goto d
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b0
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b0
	m.StepsLeft = b - 1
	eN = Fn4830(m, eM, t&255, eL, j+8)
	a = m.M
	b = m.StepsLeft
	u = eN
	goto d
bk:
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = b3
	m.StepsLeft = b - 1
	eO = Fn4830(m, b2, t&255, b1, j+12)
	a = m.M
	b = m.StepsLeft
	u = eO
	goto d
bl:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(eW)
	eX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	at = eX
	goto a6
a4:
	m.StepsLeft = b - 1
	eR = Fn11088(m, b4, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto bl
	}
	eS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b6 = eS
	goto a5
bm:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(e4)
	goto a9
a7:
	m.StepsLeft = b - 1
	eZ = Fn11088(m, b4, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eZ == 0 {
		goto bm
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = e0
	goto a8
bn:
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = fd
	goto bc
ba:
	m.StepsLeft = b - 1
	e7 = Fn11088(m, au, 1, 64)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		goto bn
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = e8
	goto bb
bo:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aw = fl
	goto bf
bd:
	m.StepsLeft = b - 1
	ff = Fn11088(m, au, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto bo
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cc = fg
	goto be
bp:
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(fs)
	goto bi
bg:
	m.StepsLeft = b - 1
	fo = Fn11088(m, au, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fo == 0 {
		goto bp
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ce = fp
	goto bh
bq:
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(fy)
	goto aa
Y:
	m.StepsLeft = b - 1
	fu = Fn11088(m, cg, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fu == 0 {
		goto bq
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ci = fv
	goto Z
ab:
	ck = 8401493
	goto ac
}
func Fn4789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ba, bb, bc, bd, Q, R, be, bf, bg, bh, S, bi, bj, bk, bl int32
	var T, j, U, q, bm, bn, V, bo, bp, bq, br, l, W, bs, bt, X int32
	var r, Y, bu, bv, bw, Z, bx, by, bz, bA, bB, bC, s, aa, ab, ac int32
	var C, bD, ad, bE, t, ae, bF, n, o, bG, bH, bI, bJ, v, bK, af int32
	var bL, ag, ah, f, bM, ai, aj, ak, D, al, bN, bO, bP, am, bQ, bR int32
	var bS, an, bT, bU, E, bV, bW, bX, ao, bY, bZ, b0, b1, b2, ap, p int32
	var aq, b3, b4, b5, ar, b6, b7, b8, g, as, at, b9, ca, cb, au, cc int32
	var cd, ce, av, cf, cg, F, ch, ci, cj, aw, ck, cl, cm, cn, co, h int32
	var ax, ay, cp, cq, cr, az, cs, ct, cu, aA, cv, cw, G, cx, cy, cz int32
	var aB, cA, cB, cC, cD, cE, e, cF, w, aC, x, cG, aD, cH, cI, aE int32
	var cJ, cK, cL, aF, cM, cN, H, cO, cP, cQ, aG, cR, cS, cT, cU, cV int32
	var cW, aH, cX, cY, cZ, aI, c0, c1, I, c2, c3, c4, aJ, c5, c6, c7 int32
	var c8, c9, da, db, aK, c, y, aL, z, dc, dd, aM, de, df, dg, aN int32
	var dh, di, J, dj, dk, dl, aO, dm, aP, dn, do, dp, dq, aQ, dr, ds int32
	var dt, aR, du, dv, K, dw, dx, dy, aS, dz, aT, dA, dB, i, aU, aV int32
	var dC, dD, dE, aW, dF, dG, dH, aX, dI, dJ, L, dK, dL, dM, aY, dN int32
	var dO, dP, dQ, dR, d, A, aZ, B, dS, dT, a0, dU, dV, dW, a1, dX int32
	var dY, N, dZ, d0, d1, a2, d2, d3, d4, d5, d6, d7, a3, d8, d9, ea int32
	var a4, eb, ec, O, ed, ee, ef, a5, eg, eh, ei, ej, k, a6, ek, el int32
	var u int32
	var a7, a8, a9 int64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if l1 == 0 {
		goto f
	}
	if P == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Q = bd
h:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if bf&48 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if bh == 25437567 {
		m.StepsLeft = b
		return 0
	}
f:
	S = 0
	if P == S {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	T = bl
j:
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if U != 0 {
		n = U
		o = S
		goto c
	}
	q = 0
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm-16))))
	if bn&8 != 0 {
		l = q
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if a7&-4294967296 == -515396075520 {
		l = q
		goto a
	}
	V = base.I32_wrap_i64(a7)
	if V == 0 {
		l = q
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(V+40)))
	if base.B2i32(a8&8 == 0) == 0 {
		goto k
	}
	if a8&16 == 0 {
		l = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if bo != 0 {
		l = q
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if bp != 0 {
		l = q
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if bq != 0 {
		l = 1
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	l = base.B2i32(br != 0)
a:
	W = l
l:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs-16)))
	X = bt & 8
	if W == 0 {
		goto m
	}
	t = 0
	if X != 0 {
		u = t
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if a9&-4294967296 == -515396075520 {
		u = t
		goto d
	}
	ae = base.I32_wrap_i64(a9)
	if ae == 0 {
		u = t
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+40))))
	if bF&8 == 0 {
		u = t
		goto d
	}
	n = t
	o = 1
c:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+296))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI<<3)+uint32(_consts[28]))))
	if bJ&16 != 0 {
		goto n
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ah = int32(uint32(ag) >> 8)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch ag & 255 {
	case 0, 3, 4, 5, 6:
		goto p
	default:
	case 2:
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = bM
	aj = ah&255 - 1
r:
	ak = aj + ai
	if 256 <= ak {
		goto s
	}
	D = f + 16
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if al == bN {
		goto t
	}
	am = al
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = 107
	*(*uint8)(unsafe.Add(a, uint32(am+bQ))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	an = bS + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = an
	E = an
v:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bV == E {
		goto w
	}
	ao = E
x:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+bY))) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b0 + 1
y:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = b2 + ap
	p = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = p + ap
	m.StepsLeft = b - 1
	Fn4706(m, f, p)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aq == b3 {
		goto z
	}
	ar = aq
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(ar+b6))) = uint8(ak)
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b7 + 1
B:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = g + 16
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if at == b9 {
		goto C
	}
	au = at
D:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(au+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = ce + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = av
	F = av
E:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ch == F {
		goto F
	}
	aw = F
G:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ck))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cm + 1
H:
	co = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = co + 1
	m.StepsLeft = b - 1
	Fn4706(m, g, p)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		goto I
	}
J:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	w = e + 16
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aD = *(*int32)(unsafe.Add(a, uint32(cG)))
	if base.B2i32(25494368 <= uint32(aD))&base.B2i32(uint32(aD) < 25494656) == 0 {
		goto K
	}
	if x == aC {
		goto L
	}
	aH = x
M:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cY = 53
	*(*uint8)(unsafe.Add(a, uint32(aH+cX))) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
	I = aI
N:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c2 == I {
		goto O
	}
	aJ = I
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+c5))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c7 + 1
e:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = c9 + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, p)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aK = *(*int32)(unsafe.Add(a, uint32(db)))
	if base.B2i32(25494368 <= uint32(aK))&base.B2i32(uint32(aK) < 25494656) == 0 {
		goto Q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = i + 16
	aV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aV == dC {
		goto R
	}
	aW = aV
S:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dG = 162
	*(*uint8)(unsafe.Add(a, uint32(aW+dF))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = dH + 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aX
	L = aX
T:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dK == L {
		goto U
	}
	aY = L
V:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+dN))) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dP + 1
W:
	dR = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = dR + 1
	m.StepsLeft = b - 1
	Fn4706(m, i, p)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = d + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if base.B2i32(0 <= n)|o != 0 {
		goto X
	}
	if B == aZ {
		goto Y
	}
	a3 = B
Z:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d9 = 155
	*(*uint8)(unsafe.Add(a, uint32(a3+d8))) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a4 = ea + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a4
	O = a4
aa:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ed == O {
		goto ab
	}
	a5 = O
ac:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+eg))) = uint8(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ei + 1
	k = d
b:
	a6 = 1
	ek = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = ek + a6
	m.StepsLeft = b - 1
	Fn4706(m, k, p)
	a = m.M
	b = m.StepsLeft
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(el)+308)) = 8489201
	u = a6
d:
	m.StepsLeft = b
	return u
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = ba
	goto h
s:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = bi
	goto j
k:
	W = 1
	goto l
m:
	r = 0
	if X == r {
		n = r
		o = r
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw != 25489056 {
		n = r
		o = 0
		goto c
	}
	Z = 0
	bx = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if bx == Z {
		n = r
		o = Z
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)+8))))
	bA = *(*int32)(unsafe.Add(a, uint32(j+32)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto ad
	}
	aa = 25494368
	if uint32(s) < uint32(aa) {
		goto ae
	}
	ab = aa
af:
	if uint32(s) < 25494080 {
		goto ag
	}
	ac = ab
ah:
	C = base.I32_div_s(s-ac, int32(24))
	if base.B2i32(14 < uint32(C))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(C)%32))&1 == 0) != 0 {
		goto ai
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[29])))
	ad = bD
aj:
	bE = base.I32_div_u_s(bz-bA, ad)
	n = bE
	o = 0
	goto c
ai:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ad = 1
	goto aj
ae:
	ab = 25494080
	goto af
ag:
	ac = 25493792
	goto ah
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+64))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bK + af
	bL = *(*int32)(unsafe.Add(a, uint32(v)+72))
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = bL + af
	goto o
q:
	ai = 0
	aj = ah & 255
	goto r
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	E = bU
	goto v
t:
	m.StepsLeft = b - 1
	bO = Fn1773(m, D, 1)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto ak
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	am = bP
	goto u
al:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(b1)
	goto y
w:
	m.StepsLeft = b - 1
	bW = Fn1773(m, D, 1)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto al
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ao = bX
	goto x
am:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(b8)
	goto B
z:
	m.StepsLeft = b - 1
	b4 = Fn1773(m, D, 1)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto am
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = b5
	goto A
an:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = cg
	goto E
C:
	m.StepsLeft = b - 1
	ca = Fn11088(m, as, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = cb
	goto D
ao:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(cn)
	goto H
F:
	m.StepsLeft = b - 1
	ci = Fn11088(m, as, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto ao
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = cj
	goto G
I:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = h + 16
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ay == cp {
		goto ap
	}
	az = ay
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = 48
	*(*uint8)(unsafe.Add(a, uint32(az+cs))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = cu + 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA
	G = aA
ar:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cx == G {
		goto as
	}
	aB = G
at:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+cA))) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cC + 1
au:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cE + 1
	m.StepsLeft = b - 1
	Fn4706(m, h, p)
	a = m.M
	b = m.StepsLeft
	goto J
av:
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = cw
	goto ar
ap:
	m.StepsLeft = b - 1
	cq = Fn11088(m, ax, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto av
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+20))
	az = cr
	goto aq
aw:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(cD)
	goto au
as:
	m.StepsLeft = b - 1
	cy = Fn11088(m, ax, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aB = cz
	goto at
K:
	if x == aC {
		goto ax
	}
	aE = x
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cK = 52
	*(*uint8)(unsafe.Add(a, uint32(aE+cJ))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = cL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aF
	H = aF
az:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cO == H {
		goto aA
	}
	aG = H
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+cR))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cT + 1
	goto e
aC:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = cN
	goto az
ax:
	m.StepsLeft = b - 1
	cH = Fn1773(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto aC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = cI
	goto ay
aD:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cU)
	goto e
aA:
	m.StepsLeft = b - 1
	cP = Fn1773(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = cQ
	goto aB
aE:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = c1
	goto N
L:
	m.StepsLeft = b - 1
	cV = Fn1773(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		goto aE
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = cW
	goto M
aF:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(c8)
	goto e
O:
	m.StepsLeft = b - 1
	c3 = Fn1773(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		goto aF
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = c4
	goto P
Q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = c + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(0 <= n)|o != 0 {
		goto aG
	}
	if z == aL {
		goto aH
	}
	aQ = z
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ds = 33
	*(*uint8)(unsafe.Add(a, uint32(aQ+dr))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = dt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	K = aR
aJ:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dw == K {
		goto aK
	}
	aS = K
aL:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+dz))) = uint8(aT)
	dA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dA + aT
	k = c
	goto b
aG:
	if z == aL {
		goto aM
	}
	aM = z
aN:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = 32
	*(*uint8)(unsafe.Add(a, uint32(aM+de))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = dg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	J = aN
aO:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dj == J {
		goto aP
	}
	aO = J
aQ:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+dm))) = uint8(aP)
	dn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dn + aP
	k = c
	goto b
aR:
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = di
	goto aO
aM:
	m.StepsLeft = b - 1
	dc = Fn11088(m, y, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto aR
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = dd
	goto aN
aS:
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(do)
	k = c
	goto b
aP:
	m.StepsLeft = b - 1
	dk = Fn11088(m, y, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto aS
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = dl
	goto aQ
aT:
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(du)
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = dv
	goto aJ
aH:
	m.StepsLeft = b - 1
	dp = Fn11088(m, y, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto aT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = dq
	goto aI
aU:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dB)
	k = c
	goto b
aK:
	m.StepsLeft = b - 1
	dx = Fn11088(m, y, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto aU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = dy
	goto aL
aV:
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = dJ
	goto T
R:
	m.StepsLeft = b - 1
	dD = Fn11088(m, aU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto aV
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = dE
	goto S
aW:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(dQ)
	goto W
U:
	m.StepsLeft = b - 1
	dL = Fn11088(m, aU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto aW
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aY = dM
	goto V
X:
	if B == aZ {
		goto aX
	}
	a0 = B
aY:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dV = 154
	*(*uint8)(unsafe.Add(a, uint32(a0+dU))) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = dW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a1
	N = a1
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dZ == N {
		goto a0
	}
	a2 = N
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+d2))) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4 + 1
	k = d
	goto b
a2:
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = dY
	goto aZ
aX:
	m.StepsLeft = b - 1
	dS = Fn11088(m, A, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto a2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = dT
	goto aY
a3:
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(d5)
	k = d
	goto b
a0:
	m.StepsLeft = b - 1
	d0 = Fn11088(m, A, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto a3
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = d1
	goto a1
a4:
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = ec
	goto aa
Y:
	m.StepsLeft = b - 1
	d6 = Fn11088(m, A, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		goto a4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = d7
	goto Z
a5:
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ej)
	k = d
	goto b
ab:
	m.StepsLeft = b - 1
	ee = Fn11088(m, A, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto a5
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a5 = ef
	goto ac
}
func Fn4920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aG, R, aH, aI, aJ, aK, S, aL, aM, aN, aO, T, aP, aQ, aR int32
	var aS, U, aT, aU, aV, aW, V, aX, aY, aZ, h, a0, w, G, x, a1 int32
	var l, n, a2, y, o, p, g, H, a3, a4, a5, a6, a7, a8, a9, ba int32
	var W, bb, I, X, bc, Y, z, q, A, bd, Z, aa, be, ab, ac, ad int32
	var bf, J, bg, bh, bi, bj, ae, af, bk, K, bl, bm, bn, c, i, bo int32
	var B, L, C, bp, r, s, bq, t, D, d, u, ag, br, bs, bt, bu int32
	var bv, bw, ah, E, ai, e, f, bx, by, bz, bA, bB, bC, aj, bD, ak int32
	var al, bE, bF, bG, j, am, N, bH, an, ao, ap, aq, bI, ar, as, bJ int32
	var at, bK, au, bL, av, O, v, F, bM, aw, ax, bN, ay, az, aA, bO int32
	var P, bP, bQ, bR, bS, aB, aC, bT, Q, bU, bV, bW, bX, aD, bY, bZ int32
	var b0, b1, aE, b2, b3, b4 int32
	var b5, aF, b6, b7 int64
	_, _, _, _ = bi, bn, bR, bW
	k = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aG == k {
		goto h
	}
	R = l0 + 124
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, l1, R, 8538199)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aK == 0 {
		goto i
	}
	S = l0 + 128
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l1, S, 8538199)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aO == 0 {
		goto j
	}
	T = l0 + 132
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l1, T, 8538199)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aS == 0 {
		goto k
	}
	U = l0 + 136
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l1, U, 8538199)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aW == 0 {
		goto l
	}
	V = l0 + 140
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l1, V, 8538199)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto r
	}
	w = 0
s:
	G = h + w<<2
	x = G + w<<3
	if h == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(a1) {
		y = h
		o = G
		goto b
	}
	l = h + 4
	n = w<<2 + h + 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(n) {
		y = l
		o = n
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(a2) < 2 {
		l = l + 4
		n = n + 8
		goto u
	}
	y = l
	o = n
b:
	if o != x {
		goto v
	}
	Z = k
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == 0 {
		goto x
	}
	ac = aa << 2
	if 12 <= uint32(ac) {
		goto y
	}
	J = 4
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg == 0 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(J)>>(uint(32-bh)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bi = Fn4345(m, l0, J)
	a = m.M
	b = m.StepsLeft
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z == 0 {
		goto d
	}
	ae = bj << 2
	if 12 <= uint32(ae) {
		goto A
	}
	K = 4
B:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bl == 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(K)>>(uint(32-bm)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bn = Fn4345(m, l0, K)
	a = m.M
	b = m.StepsLeft
d:
	c = l0 + 80
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != 0 {
		goto C
	}
	B = 0
D:
	L = i + B<<2
	C = L + B*28
	if i == 0 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(bp) {
		t = L
		D = i
		goto e
	}
	r = i + 4
	s = B<<2 + i + 28
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(s) {
		t = s
		D = r
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bq) < 2 {
		r = r + 4
		s = s + 28
		goto F
	}
	t = s
	D = r
e:
	if t != C {
		goto G
	}
	aw = k
H:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax == 0 {
		goto I
	}
	az = ax << 2
	if 12 <= uint32(az) {
		goto J
	}
	P = 4
K:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 0 {
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(uint32(P)>>(uint(32-bQ)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bR = Fn4918(m, c, P)
	a = m.M
	b = m.StepsLeft
f:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw == 0 {
		goto g
	}
	aB = bS << 2
	if 12 <= uint32(aB) {
		goto L
	}
	Q = 4
M:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bU == 0 {
		goto g
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(uint32(Q)>>(uint(32-bV)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bW = Fn4918(m, c, Q)
	a = m.M
	b = m.StepsLeft
g:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bX == 0 {
		goto m
	}
	aD = l0 + 116
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, l1, aD, 8538291)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b1 == 0 {
		goto n
	}
	aE = l0 + 120
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	m.StepsLeft = b - 1
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, l1, aE, 8538253)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
n:
	m.StepsLeft = b
	return
r:
	w = int32(1) << (uint(32-a0) % 32)
	goto s
t:
	y = 0
	o = G
	goto b
v:
	p = y
	g = o
	H = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a4)
	if a3 == 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l1, g+4, 8487296)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a9)
	if a8 != 0 {
		z = H
		goto o
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ba&1 != 0 {
		goto P
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if X == I {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
p:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc - Y
	z = Y
o:
	q = g + 8
	A = p + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(q) {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bd) < 2 {
		q = q + 8
		A = A + 4
		goto Q
	}
R:
	if q != x {
		p = A
		g = q
		H = z
		goto N
	}
	Z = z
	goto w
O:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a5)
	z = H
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if W != 0 {
		goto S
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bb + 1
	goto p
S:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto T
x:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5&-256 + 286
	goto c
y:
	ad = 1
	bf = base.I32_div_u_s(ac|2, int32(3))
	J = ad << (uint(0-base.I32_clz(bf-ad)) % 32)
	goto z
A:
	af = 1
	bk = base.I32_div_u_s(ae|2, int32(3))
	K = af << (uint(0-base.I32_clz(bk-af)) % 32)
	goto B
C:
	B = int32(1) << (uint(32-bo) % 32)
	goto D
E:
	t = L
	D = 0
	goto e
G:
	d = t
	u = D
	ag = k
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bs)
	if br == 0 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8487296)
	a = m.M
	b = m.StepsLeft
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ah)
	if bw == ah {
		goto W
	}
X:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto Y
	}
	e = E
	f = E
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(by)
	if bx == 0 {
		goto aa
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, 8409288)
	a = m.M
	b = m.StepsLeft
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aj)
	if bC == aj {
		j = f
		goto a
	}
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if ak&3 != 0 {
		j = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if al == 0 {
		j = f
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aF = *(*int64)(unsafe.Add(a, uint32(al)+88))
	if bE != base.I32_wrap_i64(aF) {
		j = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bF != base.I32_wrap_i64(int64(uint64(aF)>>32)) {
		j = f
		goto a
	}
	if e != f {
		goto ac
	}
ad:
	j = f + 12
a:
	am = 12
	N = e + am
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != bH+an*am {
		e = N
		f = j
		goto Z
	}
	ao = N
	ap = an
	aq = j
ae:
	bI = base.I32_div_s(ao-aq, int32(-12))
	ar = bI + ap
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	if ar != 0 {
		O = ag
		goto af
	}
W:
	as = d + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bJ&1 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as == au {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL - av
	O = av
af:
	v = d + 28
	F = u + 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(v) {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bM) < 2 {
		v = v + 28
		F = F + 4
		goto ah
	}
ai:
	if v != C {
		d = v
		u = F
		ag = O
		goto U
	}
	aw = O
	goto H
V:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bt)
	goto X
Y:
	ao = E + ai*12
	ap = 0
	aq = E
	goto ae
aa:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bz)
	goto ab
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bG
	b6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b6
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as != at {
		goto aj
	}
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bK + 1
	goto q
aj:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto ak
I:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	b7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b7&-256 + 286
	goto f
J:
	aA = 1
	bO = base.I32_div_u_s(az|2, int32(3))
	P = aA << (uint(0-base.I32_clz(bO-aA)) % 32)
	goto K
L:
	aC = 1
	bT = base.I32_div_u_s(aB|2, int32(3))
	Q = aC << (uint(0-base.I32_clz(bT-aC)) % 32)
	goto M
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, b, ab, bh, bi, ac, ad, bj, bk, i, ae, bl, bm, J, bn, j int32
	var bo, bp, bq, br, af, ag, bs, bt, bu, r, K, ah, bv, ai, aj, ak int32
	var al, am, an, bw, s, L, ao, t, ap, bx, by, N, bz, bA, bB, bC int32
	var O, bD, bE, aq, ar, bF, bG, bH, as, at, au, bI, bJ, bK, bL, bM int32
	var bN, v, P, bO, n, bP, bQ, bR, bS, av, aw, bT, bU, bV, ax, bW int32
	var bX, bY, bZ, w, Q, ay, az, b0, aA, b1, b2, b3, aB, b4, b5, x int32
	var R, aC, b6, b7, y, aD, b8, aE, b9, ca, cb, aF, cc, aG, e, cd int32
	var k, aH, aI, z, aJ, A, S, u, aK, aL, B, aM, aN, aO, aP, ce int32
	var l, cf, q, cg, aQ, f, h, C, T, aR, aS, aT, aU, aV, aW, U int32
	var ch, ci, cj, ck, cl, d, V, aX, cm, o, D, aY, cn, co, E, W int32
	var aZ, cp, F, X, cq, G, Y, a0, a1, p, cr, cs, g, ct, cu, Z int32
	var cv, cw, cx, cy, a2, cz, cA, H, cB, cC, cD, cE, a3, cF, cG int32
	var cH, cI, a4, a5, a6, cJ, a7, a8, a9, ba, bb, cK, aa, bc, bd, be int64
	var cL, cM, bf, I, cN, cO, cP, cQ, cR int64
	bg = m.G0
	b = bg - 208
	m.G0 = b
	ab = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 132
	if ac == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(bj+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(cH)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 132
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 104
	i = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	ae = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	J = b + 112
	m.StepsLeft = c - 1
	bn = Fn5083(m, l1, b+140, bm+704, J)
	a = m.M
	c = m.StepsLeft
	if bn == ae {
		H = ae
		goto e
	}
	j = b + 128
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+116)))
	if cI<<32 == -523986010112 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r&1 != 0 {
		goto o
	}
	ai = r & 6
	if ai != 0 {
		goto p
	}
	aj = r
q:
	if ai != 0 {
		goto r
	}
	a4 = -489626271744
s:
	ak = aj
	a5 = a4
	al = b + 88
t:
	a6 = a5 | base.I64_extend_i32_u(ak)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+128)))
	a7 = -498216206336
	a8 = cJ | a7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 72
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+140)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if a9 == 0 {
		goto u
	}
	ba = a9 | a7
v:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	am = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + am
	an = 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + an
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 164
	bb = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25358400
	s = l1 + an
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	ao = 16
	t = b + 144
	ap = b + 80
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	cK = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(bx-ao))) = cK
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	*(*int64)(unsafe.Add(a, uint32(by-am))) = aa
	if aa&-4294967296 != -498216206336 {
		goto f
	}
	N = base.I32_wrap_i64(aa)
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+6)))
	if bC&2 == 0 {
		goto f
	}
	bc = *(*int64)(unsafe.Add(a, uint32(J)))
	if bc&-4294967296 != -498216206336 {
		goto d
	}
	O = base.I32_wrap_i64(bc)
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if base.B2i32(aq != 25515568)&base.B2i32(aq != 25515592) != 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(O+16)))
	if bd&96 != 0 {
		goto d
	}
	ar = base.I32_wrap_i64(bd)
	if ar&128|base.B2i32(ar&7 == 6) != 0 {
		goto d
	}
	be = int64(*(*uint32)(unsafe.Add(a, uint32(O+32))))
	if be == 0 {
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(be))+8)))
	if bF&14 == 0 {
		goto f
	}
d:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = *(*int32)(unsafe.Add(a, uint32(N+56)))
	as = *(*int32)(unsafe.Add(a, uint32(bH)+840))
	if as != 0 {
		goto w
	}
	at = N
x:
	*(*int64)(unsafe.Add(a, uint32(bG-8))) = base.I64_extend_i32_u(at) | -498216206336
f:
	m.StepsLeft = c - 1
	au = Fn5155(m, l1, t, 0, L)
	a = m.M
	c = m.StepsLeft
	if au != 0 {
		goto y
	}
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if au == 0 {
		Z = L
		goto g
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	bf = cM << 32
	if base.B2i32(bf == -523986010112)|base.B2i32(bf == -498216206336) == 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b + 144 | 4
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	n = b + 160
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if av != 0 {
		goto B
	}
C:
	m.StepsLeft = c - 1
	bT = Fn7007(m, l1, j, l3, n)
	a = m.M
	c = m.StepsLeft
	if bT != 0 {
		goto h
	}
	g = 0
b:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	Z = g
g:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	a2 = Z
D:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	H = a2
e:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	a3 = H
E:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	m.G0 = b + 208
	m.StepsLeft = c
	return a3
m:
	ad = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, ad, 1)
	a = m.M
	c = m.StepsLeft
	a3 = ad
	goto E
n:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	af = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if af == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ag != 0 {
		m.StepsLeft = c - 1
		bs = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, j, l3, l4)
		a = m.M
		c = m.StepsLeft
		H = bs
		goto e
	}
F:
	m.StepsLeft = c - 1
	bt = Fn7007(m, l1, j, l3, l4)
	a = m.M
	c = m.StepsLeft
	H = bt
	goto e
o:
	K = 0
	m.StepsLeft = c - 1
	ah = Fn1778(m, l1, int32(uint32(r)>>1), K)
	a = m.M
	c = m.StepsLeft
	if ah == K {
		a2 = K
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = ah
	a5 = -489626271744
	al = bv
	goto t
p:
	aj = r ^ 4
	goto q
r:
	a4 = -485331304448
	goto s
u:
	ba = -532575944704
	goto v
w:
	at = as
	goto x
y:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	cL = *(*int64)(unsafe.Add(a, uint32(bI-16)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = cL
	goto z
A:
	bN = m.G0
	v = bN - 32
	m.G0 = v
	m.StepsLeft = c - 1
	P = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		goto G
	}
H:
	m.G0 = v + 32
	Z = 0
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	m.StepsLeft = c - 1
	Fn1071(m, l1, 468, v)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto H
h:
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	if cN<<32 == -523986010112 {
		goto I
	}
	y = 0
	aD = b + 55
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if b9&48 == y {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(base.B2i32(cb&2 == 0))
	aF = 1
K:
	if aF == 0 {
		g = y
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	e = b + 24
	m.StepsLeft = c - 1
	cd = Fn6841(m, l1, ap, e)
	a = m.M
	c = m.StepsLeft
	if cd == aG {
		p = y
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if k&80 != 0 {
		goto L
	}
	aH = k & 464
M:
	if aH == 0 {
		goto N
	}
	if k&128 == 0 {
		goto O
	}
	A = k
P:
	if A&256 != 0 {
		u = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	S = A | 256
Q:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(S)
	u = S
i:
	aK = 4
	aL = u & aK
	if int32(uint32(aL)>>2) != 0 {
		goto R
	}
	B = u&65523 | aK
S:
	aM = B & 1
	if aM != 0 {
		goto T
	}
	aN = 0
U:
	if aN == 0 {
		goto V
	}
W:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	l = b + 4
	cf = m.G0
	q = cf - 16
	m.G0 = q
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if cg == aP {
		goto X
	}
	f = 1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if h&469 == 0 {
		d = f
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	T = C & 2
	if T != 0 {
		goto j
	}
	aR = 3
	if h&aR == aR {
		goto Y
	}
	aS = 0
	if base.B2i32(h&4 == aS)|base.B2i32((h^C)&8 == aS) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25437056
	d = f
a:
	m.G0 = q + 16
	if d == 0 {
		p = y
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		goto Z
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if aY&2 != 0 {
		goto k
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if cn == 0 {
		goto aa
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+160)))
	if aZ&2 != 0 {
		goto ab
	}
	if base.B2i32(aZ&32 == 0)|base.B2i32(aY&48 != 16) != 0 {
		goto k
	}
	cq = m.G0
	G = cq - 32
	m.G0 = G
	m.StepsLeft = c - 1
	Y = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if Y != 0 {
		goto ac
	}
ad:
	m.G0 = G + 32
	p = 0
c:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	g = p
	goto b
ae:
	m.StepsLeft = c - 1
	bU = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, j, l3, n)
	a = m.M
	c = m.StepsLeft
	if bU != 0 {
		goto h
	}
	g = 0
	goto b
B:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if aw != 0 {
		goto ae
	}
	goto C
I:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if bV == 0 {
		goto af
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if bY&2 == 0 {
		goto ag
	}
	ay = 0
	az = b + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if b1&48 == ay {
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(base.B2i32(b3&2 == 0))
	aB = 1
ai:
	if aB == 0 {
		g = ay
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b4 == 0 {
		goto aj
	}
	aC = 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	if b6 == 0 {
		g = aC
		goto b
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(b7)
	g = aC
	goto b
af:
	ax = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	if bW == 0 {
		g = ax
		goto b
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(bX)
	g = ax
	goto b
ag:
	bZ = m.G0
	w = bZ - 32
	m.G0 = w
	m.StepsLeft = c - 1
	Q = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if Q != 0 {
		goto ak
	}
al:
	m.G0 = w + 32
	g = 0
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	m.StepsLeft = c - 1
	Fn1071(m, l1, 455, w)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	goto al
ah:
	m.StepsLeft = c - 1
	b2 = Fn5034(m, l1, j, az)
	a = m.M
	c = m.StepsLeft
	aB = b2
	goto ai
aj:
	b5 = m.G0
	x = b5 - 32
	m.G0 = x
	m.StepsLeft = c - 1
	R = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto am
	}
an:
	m.G0 = x + 32
	g = 0
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	m.StepsLeft = c - 1
	Fn1071(m, l1, 453, x)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	goto an
J:
	m.StepsLeft = c - 1
	ca = Fn5034(m, l1, j, aD)
	a = m.M
	c = m.StepsLeft
	aF = ca
	goto K
L:
	aH = 0
	goto M
N:
	if k&64 == 0 {
		goto ao
	}
	z = k
ap:
	if z&16 != 0 {
		u = z
		goto i
	}
	S = z&65487 | 16
	goto Q
ao:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -523986010112
	aI = k | 64
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aI)
	z = aI
	goto ap
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	aJ = k | 128
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aJ)
	A = aJ
	goto P
R:
	B = u
	goto S
T:
	aN = aL
	goto U
V:
	if aM != 0 {
		goto aq
	}
	aO = B&65532 | 1
ar:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aO)
	goto W
aq:
	aO = B
	goto ar
X:
	aQ = 1
	if ce != 0 {
		d = aQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25436912
	d = aQ
	goto a
j:
	if h&464 == 0 {
		d = f
		goto a
	}
	aT = 80
	aU = 0
	aV = C & aT
	if base.B2i32(h&aT != aU) != base.B2i32(aV != aU) {
		goto as
	}
	if aV != 0 {
		goto at
	}
	if T != 0 {
		d = f
		goto a
	}
	if h&256 == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ci == cj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25437408
	d = f
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25436976
	d = f
	goto a
as:
	if T != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25437152
	d = f
	goto a
at:
	if C&34 != 0 {
		d = f
		goto a
	}
	aW = 48
	if h&aW == aW {
		goto au
	}
	if h&64 == 0 {
		d = f
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = cO
	m.StepsLeft = c - 1
	U = Fn6524(m, l1, b+40, q, q+15)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		d = U
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	if ch == 0 {
		goto av
	}
	d = 1
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25437232
	d = f
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25437312
	d = U
	goto a
l:
	if h&128 == 0 {
		d = f
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ck == cl {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25437488
	d = f
	goto a
Z:
	aX = 454
	cm = m.G0
	o = cm - 32
	m.G0 = o
	m.StepsLeft = c - 1
	D = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto aw
	}
ax:
	m.G0 = o + 32
	p = 0
	goto c
aw:
	if V != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	m.StepsLeft = c - 1
	Fn1071(m, l1, aX, o)
	a = m.M
	c = m.StepsLeft
az:
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	m.StepsLeft = c - 1
	Fn1071(m, l1, aX, o+16)
	a = m.M
	c = m.StepsLeft
	goto az
k:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = a0
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = a0
	cP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cR
	p = a1
	goto c
aa:
	co = m.G0
	E = co - 32
	m.G0 = E
	m.StepsLeft = c - 1
	W = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if W != 0 {
		goto aA
	}
aB:
	m.G0 = E + 32
	p = 0
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	m.StepsLeft = c - 1
	Fn1071(m, l1, 457, E)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto aB
ab:
	cp = m.G0
	F = cp - 32
	m.G0 = F
	m.StepsLeft = c - 1
	X = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		goto aC
	}
aD:
	m.G0 = F + 32
	p = 0
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	m.StepsLeft = c - 1
	Fn1071(m, l1, 452, F)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
	goto aD
ac:
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	m.StepsLeft = c - 1
	Fn1071(m, l1, 458, G)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	goto ad
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cX, q, al, am, j, k, l, cY, bh, bi, cZ, c0, c1, n, bj, e int32
	var E, c2, an, bk, c3, bl, bm, c4, ao, c5, F, bn, ap, bo, bp, c6 int32
	var c7, bq, c8, c9, da, db, r, dc, aq, br, bs, dd, bt, de, ar, bu int32
	var bv, df, dg, bw, bx, dh, S, as, by, di, at, dj, A, dk, f, G int32
	var dl, au, bz, dm, bA, bB, dn, av, do, H, bC, aw, bD, bE, dp, dq int32
	var bF, dr, ds, dt, du, s, dv, ax, bG, bH, dw, bI, dx, ay, bJ, bK int32
	var dy, dz, bL, bM, dA, T, az, bN, dB, aA, dC, B, dD, I, dE, g int32
	var J, dF, aB, bO, dG, bP, bQ, dH, aC, dI, K, bR, aD, bS, bT, dJ int32
	var dK, bU, dL, dM, dN, dO, t, dP, aE, bV, bW, dQ, bX, dR, aF, bY int32
	var bZ, dS, dT, b0, b1, dU, U, aG, b2, dV, aH, dW, d, dX, dY, aI int32
	var dZ, aJ, d0, d1, b3, d2, b4, b5, V, d3, W, b6, aK, d4, L, d5 int32
	var X, d6, d7, Y, aL, aM, aN, d8, d9, aO, N, Z, aa, aP, ea, eb int32
	var ec, ab, b7, ac, b8, ed, b9, ca, cb, ee, ef, cc, eg, eh, o, cd int32
	var ei, ej, ek, el, em, aQ, ce, en, eo, ep, aR, eq, er, aS, cf, cg int32
	var es, p, ch, h, O, et, aT, ci, eu, cj, ck, ev, aU, ew, P, cl int32
	var aV, cm, cn, ex, ey, co, ez, eA, eB, eC, u, eD, aW, cp, cq, eE int32
	var cr, eF, aX, cs, ct, eG, eH, cu, cv, eI, ad, aY, cw, eJ, aZ, eK int32
	var v, eL, cx, i, Q, eM, a0, cy, eN, cz, cA, eO, a1, eP, R, cB int32
	var a2, cC, cD, eQ, eR, cE, eS, eT, eU, eV, w, eW, a3, cF, cG, eX int32
	var cH, eY, a4, cI, cJ, eZ, e0, cK, cL, e1, ae, a5, cM, e2, a6, e3 int32
	var x, e4, cN, af, y, a7, ag, C, a8, e5, cO, D, a9, e6, cP, z int32
	var ba, e7, cQ, e8, e9, cR, fa, ah, cS, bb, ai, bc, bd, fb, cT, fc int32
	var cU, aj, be, cV, ak, bf, bg, fd, cW, c int32
	_, _ = eh, eq
	cX = m.G0
	q = cX - 16
	m.G0 = q
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if j == 0 {
		c = al
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if k == 0 {
		goto F
	}
	l = j + k
	if 1073741823 <= uint32(l) {
		goto G
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if c0&4 == 0 {
		goto t
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if c1&4 == 0 {
		goto t
	}
	if 25 <= uint32(l) {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1312)))
	if uint32(l) <= 8 {
		goto H
	}
	if bj != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	dC = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	B = dC
n:
	if B == 0 {
		goto J
	}
	dD = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(dD))
	af = B
K:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = l
	y = af
	a7 = 1
	ag = af + 8
	C = 0
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if e5&16 != 0 {
		D = a8
		goto w
	}
	m.StepsLeft = b - 1
	cO = Fn5955(m, a8, l0)
	a = m.M
	b = m.StepsLeft
	if cO != 0 {
		D = cO
		goto w
	}
	c = 0
a:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
F:
	c = am
	goto a
G:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cY + bh
	bi = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, bi, bh)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cZ - 1
	c = bi
	goto a
L:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1312)))
	if uint32(l) <= 4 {
		goto M
	}
	if ch != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	e3 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	x = e3
o:
	if x == 0 {
		goto O
	}
	e4 = 208
	cN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(e4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	y = x
	a7 = cN
	ag = cN
	C = x + 8
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1312)))
	if dE != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dW = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	d = dW
p:
	if d == 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if d0&4 != 0 {
		goto Q
	}
	b3 = 0
R:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(b3))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dX
	d2 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if d2 != 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ&-1048576)))
	if b4 == 0 {
		goto S
	}
	V = b4
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(V)+240))
	if d == d3 {
		goto b
	}
	W = d & -4096
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if b6 == 25952916 {
		goto U
	}
	cf = b6
V:
	cg = cf + int32(uint32(d)>>6)&60
	es = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = int32(int64(es) | int64(int32(1)<<(uint(int32(uint32(d)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(V)+240)) = d
b:
	c = d
	goto a
t:
	if uint32(l) < 13 {
		goto L
	}
	goto u
H:
	if bj != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	dj = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	A = dj
q:
	if A == 0 {
		goto X
	}
	dk = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(dk))
	af = A
	goto K
W:
	e = n + 1448
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	bk = an + 24
	if uint32(bk) <= uint32(c2) {
		goto Y
	}
	ao = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bn = Fn3680(m, F)
	a = m.M
	b = m.StepsLeft
	if bn == 99 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c8 != 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, c9+832, bn)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, _consts[30]))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c5+da))))
	if db != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	br = aq + 8
	bs = aq + 24
	if uint32(bs) <= uint32(dc) {
		goto aa
	}
	m.StepsLeft = b - 1
	de = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if de != 99 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = ar + 8
	bv = ar + 24
	df = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(df) < uint32(bv) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao | e
	dg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bw = dg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bw
	if bw != 200 {
		S = bu
		goto d
	}
	bx = bu
ab:
	as = r
	by = bx
ac:
	di = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = e
	at = by
x:
	A = at
	goto q
Y:
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	*(*int32)(unsafe.Add(a, uint32(an))) = e | 2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+1464))
	bl = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+1464)) = bl
	bm = an + 8
	if bl != 200 {
		A = bm
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1456)) = c4
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = e
	A = bm
	goto q
d:
	at = S
	goto x
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	bo = ap + 8
	bp = ap + 24
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(c6) < uint32(bp) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | e
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	if bq != 200 {
		S = bo
		goto d
	}
	as = F
	by = bo
	goto ac
ad:
	at = 0
	goto x
c:
	m.StepsLeft = b - 1
	dh = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	S = dh
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao | e
	dd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bt = dd + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bt
	if bt == 200 {
		bx = br
		goto ab
	}
	S = br
	goto d
X:
	c = 0
	goto a
I:
	f = n + 1448
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	bz = au + 40
	if uint32(bz) <= uint32(dl) {
		goto ae
	}
	av = 2
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bC = Fn3680(m, H)
	a = m.M
	b = m.StepsLeft
	if bC == 99 {
		goto af
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dr != 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, ds+832, bC)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, _consts[30]))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(do+dt))))
	if du != 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = ax + 8
	bH = ax + 40
	if uint32(bH) <= uint32(dv) {
		goto ag
	}
	m.StepsLeft = b - 1
	dx = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if dx != 99 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = ay + 8
	bK = ay + 40
	dy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(dy) < uint32(bK) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	*(*int32)(unsafe.Add(a, uint32(ay))) = av | f
	dz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bL = dz + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bL
	if bL != 200 {
		T = bJ
		goto f
	}
	bM = bJ
ah:
	az = s
	bN = bM
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(az)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(az)+156)) = f
	aA = bN
y:
	B = aA
	goto n
ae:
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	*(*int32)(unsafe.Add(a, uint32(au))) = f | 2
	dm = *(*int32)(unsafe.Add(a, uint32(n)+1464))
	bA = dm + 1
	*(*int32)(unsafe.Add(a, uint32(n)+1464)) = bA
	bB = au + 8
	if bA != 200 {
		B = bB
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1456)) = dn
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = f
	B = bB
	goto n
f:
	aA = T
	goto y
af:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = aw + 8
	bE = aw + 40
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(dp) < uint32(bE) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | f
	dq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = dq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bF
	if bF != 200 {
		T = bD
		goto f
	}
	az = H
	bN = bD
	goto ai
aj:
	aA = 0
	goto y
e:
	m.StepsLeft = b - 1
	dA = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	T = dA
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	*(*int32)(unsafe.Add(a, uint32(ax))) = av | f
	dw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = dw + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI
	if bI == 200 {
		bM = bG
		goto ah
	}
	T = bG
	goto f
J:
	c = 0
	goto a
P:
	g = I + 1448
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	bO = aB + 24
	if uint32(bO) <= uint32(dF) {
		goto ak
	}
	aC = 2
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bR = Fn3680(m, K)
	a = m.M
	b = m.StepsLeft
	if bR == 99 {
		goto al
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dL != 0 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dM+832, bR)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, _consts[30]))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dI+dN))))
	if dO != 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	bV = aE + 8
	bW = aE + 24
	if uint32(bW) <= uint32(dP) {
		goto am
	}
	m.StepsLeft = b - 1
	dR = Fn3680(m, t)
	a = m.M
	b = m.StepsLeft
	if dR != 99 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = aF + 8
	bZ = aF + 24
	dS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(dS) < uint32(bZ) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC | g
	dT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = dT + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b0
	if b0 != 200 {
		U = bY
		goto h
	}
	b1 = bY
an:
	aG = t
	b2 = b1
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(aG)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(aG)+156)) = g
	aH = b2
z:
	d = aH
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	*(*int32)(unsafe.Add(a, uint32(aB))) = g | 2
	dG = *(*int32)(unsafe.Add(a, uint32(I)+1464))
	bP = dG + 1
	*(*int32)(unsafe.Add(a, uint32(I)+1464)) = bP
	bQ = aB + 8
	if bP != 200 {
		d = bQ
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)+156))
	*(*int32)(unsafe.Add(a, uint32(I)+1456)) = dH
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = g
	d = bQ
	goto p
h:
	aH = U
	goto z
al:
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	bS = aD + 8
	bT = aD + 24
	dJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(dJ) < uint32(bT) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC | g
	dK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bU = dK + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bU
	if bU != 200 {
		U = bS
		goto h
	}
	aG = K
	b2 = bS
	goto ao
ap:
	aH = 0
	goto z
g:
	m.StepsLeft = b - 1
	dU = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	U = dU
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC | g
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bX = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bX
	if bX == 200 {
		b1 = bV
		goto an
	}
	U = bV
	goto h
Q:
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	b3 = d1 & 1024
	goto R
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)))
	if b5 == 0 {
		goto b
	}
	V = b5
	goto T
U:
	aK = V + 232
	d4 = *(*int32)(unsafe.Add(a, uint32(W&-1048576)+32))
	L = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	if d5 == 0 {
		goto aq
	}
	X = *(*int32)(unsafe.Add(a, uint32(aK)))
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if uint32(d6) <= 71 {
		goto ar
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aM = (0-aL)&7 + aL
	aN = aM + 72
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(d8) < uint32(aN))|base.B2i32(uint32(aN) < uint32(aL)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	if aM != 0 {
		N = aM
		goto as
	}
A:
	m.StepsLeft = b - 1
	d9 = Fn2611(m, X, 72)
	a = m.M
	b = m.StepsLeft
	aO = d9
at:
	if aO == 0 {
		goto au
	}
	N = aO
as:
	*(*int32)(unsafe.Add(a, uint32(N))) = W
	base.MemoryFill(m, N+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = N
	Z = *(*int32)(unsafe.Add(a, uint32(aK)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto av
	}
aw:
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if eb == 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = ec
B:
	b7 = 0
	if ab != 0 {
		goto ax
	}
	cb = b7
ay:
	ee = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if uint32(cb) < uint32(ee) {
		goto i
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[32]))))
	if ef == 0 {
		goto az
	}
aA:
	o = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	cd = *(*int32)(unsafe.Add(a, uint32(o)+144))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+968))
	if ej == 3 {
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if ek != 99 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = el
	em = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aQ = em - 1
	ce = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ce) <= uint32(aQ) {
		goto aB
	}
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en+aQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(o))) = eo - -1048576
	ep = *(*int32)(unsafe.Add(a, uint32(cd)))
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+68))
	eq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aR)+1260)), base.Ui32(int32(1))))
	er = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aR)+1276)), uint32(er))
	m.StepsLeft = b - 1
	Fn7353(m, aR)
	a = m.M
	b = m.StepsLeft
i:
	aS = N
aC:
	if aS == 0 {
		goto b
	}
	cf = aS
	goto V
aq:
	aS = 0
	goto aC
aB:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, ce)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	d7 = Fn2612(m, X, 72)
	a = m.M
	b = m.StepsLeft
	aO = d7
	goto at
av:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aP != aa {
		ab = aP
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ea != aa+16 {
		ab = aP
		goto B
	}
	goto aw
ax:
	ac = ab
	b8 = b7
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b9 = ed + (b8 - ac) - 16
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ca != 0 {
		ac = ca
		b8 = b9
		goto aD
	}
	cb = b9
	goto ay
az:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[32]))) = uint8(cc)
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	eh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eg)+2284)), base.Ui32(cc)))
	goto aA
M:
	if ch != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	eK = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	v = eK
r:
	if v == 0 {
		goto aF
	}
	eL = 80
	cx = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(eL))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	y = v
	a7 = cx
	ag = cx
	C = v + 8
	goto v
aE:
	h = p + 1448
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	et = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = aT + 24
	if uint32(ci) <= uint32(et) {
		goto aG
	}
	aU = 2
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cl = Fn3680(m, P)
	a = m.M
	b = m.StepsLeft
	if cl == 99 {
		goto aH
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ez != 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eA+832, cl)
	a = m.M
	b = m.StepsLeft
	eB = *(*int32)(unsafe.Add(a, _consts[30]))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ew+eB))))
	if eC != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	cp = aW + 8
	cq = aW + 24
	if uint32(cq) <= uint32(eD) {
		goto aI
	}
	m.StepsLeft = b - 1
	eF = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if eF != 99 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	cs = aX + 8
	ct = aX + 24
	eG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(eG) < uint32(ct) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU | h
	eH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cu = eH + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cu
	if cu != 200 {
		ad = cs
		goto k
	}
	cv = cs
aJ:
	aY = u
	cw = cv
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(aY)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(aY)+156)) = h
	aZ = cw
C:
	v = aZ
	goto r
aG:
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	*(*int32)(unsafe.Add(a, uint32(aT))) = h | 2
	eu = *(*int32)(unsafe.Add(a, uint32(p)+1464))
	cj = eu + 1
	*(*int32)(unsafe.Add(a, uint32(p)+1464)) = cj
	ck = aT + 8
	if cj != 200 {
		v = ck
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1456)) = ev
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = h
	v = ck
	goto r
k:
	aZ = ad
	goto C
aH:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	cm = aV + 8
	cn = aV + 24
	ex = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(ex) < uint32(cn) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cn
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU | h
	ey = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = ey + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = co
	if co != 200 {
		ad = cm
		goto k
	}
	aY = P
	cw = cm
	goto aK
aL:
	aZ = 0
	goto C
j:
	m.StepsLeft = b - 1
	eI = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	ad = eI
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU | h
	eE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cr = eE + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cr
	if cr == 200 {
		cv = cp
		goto aJ
	}
	ad = cp
	goto k
aF:
	c = 0
	goto a
N:
	i = p + 1448
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cy = a0 + 40
	if uint32(cy) <= uint32(eM) {
		goto aM
	}
	a1 = 2
	eP = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cB = Fn3680(m, R)
	a = m.M
	b = m.StepsLeft
	if cB == 99 {
		goto aN
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if eS != 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eT+832, cB)
	a = m.M
	b = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, _consts[30]))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eP+eU))))
	if eV != 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	cF = a3 + 8
	cG = a3 + 40
	if uint32(cG) <= uint32(eW) {
		goto aO
	}
	m.StepsLeft = b - 1
	eY = Fn3680(m, w)
	a = m.M
	b = m.StepsLeft
	if eY != 99 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	cI = a4 + 8
	cJ = a4 + 40
	eZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(eZ) < uint32(cJ) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1 | i
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cK
	if cK != 200 {
		ae = cI
		goto m
	}
	cL = cI
aP:
	a5 = w
	cM = cL
aQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(a5)+156)) = i
	a6 = cM
D:
	x = a6
	goto o
aM:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cy
	*(*int32)(unsafe.Add(a, uint32(a0))) = i | 2
	eN = *(*int32)(unsafe.Add(a, uint32(p)+1464))
	cz = eN + 1
	*(*int32)(unsafe.Add(a, uint32(p)+1464)) = cz
	cA = a0 + 8
	if cz != 200 {
		x = cA
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1456)) = eO
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = i
	x = cA
	goto o
m:
	a6 = ae
	goto D
aN:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	cC = a2 + 8
	cD = a2 + 40
	eQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(eQ) < uint32(cD) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 | i
	eR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cE = eR + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cE
	if cE != 200 {
		ae = cC
		goto m
	}
	a5 = R
	cM = cC
	goto aQ
aR:
	a6 = 0
	goto D
l:
	m.StepsLeft = b - 1
	e1 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	ae = e1
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	*(*int32)(unsafe.Add(a, uint32(a3))) = a1 | i
	eX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = eX + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cH
	if cH == 200 {
		cL = cF
		goto aP
	}
	ae = cF
	goto m
O:
	c = 0
	goto a
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if e6&16 != 0 {
		z = a9
		goto E
	}
	m.StepsLeft = b - 1
	cP = Fn5955(m, a9, l0)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		z = cP
		goto E
	}
	c = 0
	goto a
E:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 != 0 {
		goto aS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ba&64 != 0 {
		goto aT
	}
	ah = fa
aU:
	if ba&1024 == 0 {
		goto aV
	}
	if C != 0 {
		goto aW
	}
	bb = 2
aX:
	if ah != 0 {
		goto aY
	}
	ai = 1
aZ:
	if uint32(j) <= 15 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn316(m, ai, j, bb, j)
	a = m.M
	b = m.StepsLeft
s:
	fc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if cU&64 != 0 {
		goto a1
	}
	aj = fc
a2:
	be = C + j<<1
	if cU&1024 == 0 {
		goto a3
	}
	if aj != 0 {
		goto a4
	}
	ak = 1
a5:
	if uint32(k) <= 15 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn316(m, ak, k, be, k)
	a = m.M
	b = m.StepsLeft
	c = y
	goto a
aS:
	if j != 0 {
		goto a7
	}
a8:
	if k == 0 {
		c = y
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if e9&64 != 0 {
		goto a9
	}
	cR = e8
ba:
	base.MemoryCopy(m, ag+j, cR, k)
	c = y
	goto a
a7:
	e7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ba&64 != 0 {
		goto bb
	}
	cQ = e7
bc:
	base.MemoryCopy(m, ag, cQ, j)
	goto a8
bb:
	cQ = D + 8
	goto bc
a9:
	cR = z + 8
	goto ba
aT:
	ah = D + 8
	goto aU
aV:
	cS = j << 1
	if cS == 0 {
		goto s
	}
	base.MemoryCopy(m, C, ah, cS)
	goto s
aW:
	bb = C
	goto aX
aY:
	ai = ah
	goto aZ
a0:
	bc = ai
	bd = bb
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(fb)
	cT = bc + 1
	if uint32(cT) < uint32(ai+j) {
		bc = cT
		bd = bd + 2
		goto bd
	}
	goto s
a1:
	aj = z + 8
	goto a2
a3:
	cV = k << 1
	if cV == 0 {
		c = y
		goto a
	}
	base.MemoryCopy(m, be, aj, cV)
	c = y
	goto a
a4:
	ak = aj
	goto a5
a6:
	bf = be
	bg = ak
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(fd)
	cW = bg + 1
	if uint32(cW) < uint32(ak+k) {
		bf = bf + 2
		bg = cW
		goto be
	}
	c = y
	goto a
}
func Fn5984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, a2, a3, y, a4, a5, dg, a6, dh, di, dj, ai, aj, a7, a8 int32
	var ak, a9, ba, dk, bb, bc, bd, K, p, L, be, dl, bf, dm, dn, bg int32
	var bh, bi, q, do, dp, dq, r, bj, s, N, bk, dr, bl, ds, dt, bm int32
	var bn, bo, O, du, dv, t, P, bp, dw, bq, dx, dy, br, bs, bt, Q int32
	var dz, dA, F, bu, al, bv, bw, c, bx, dB, e, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, by, bz, am, an, bA, ao int32
	var bB, bC, z, bD, bE, dR, dS, bF, dT, dU, ap, aq, bG, bH, bI, ar int32
	var bJ, bK, dV, bL, bM, as, bN, bO, bP, A, bQ, dW, bR, dX, dY, dZ int32
	var d0, d1, d2, d3, R, at, d4, au, d5, av, bS, aw, d6, ax, bT, bU int32
	var S, G, d7, d8, bV, T, H, B, U, u, V, bW, d9, bX, ea, eb int32
	var bY, bZ, h, ec, b0, l, ed, ee, ef, eg, b1, b2, eh, b3, b4, ay int32
	var az, b5, ei, ej, b6, W, v, X, b7, ek, b8, el, em, b9, ca, cb int32
	var w, en, eo, I, cc, Y, Z, cd, ce, cf, cg, ch, ci, aA, cj, ck int32
	var C, aB, aa, ep, cl, eq, cm, er, es, aC, aD, cn, aE, aF, co, et int32
	var cp, cq, cr, cs, aG, aH, eu, ct, cu, ev, cv, ew, ex, ey, ez, eA int32
	var eB, eC, ab, aI, eD, aJ, eE, aK, cw, aL, eF, aM, cx, J, cy, eG int32
	var cz, i, cA, ac, ad, cB, cC, cD, cE, cF, cG, aN, cH, cI, D, aO int32
	var ae, eH, cJ, eI, cK, eJ, eK, aP, aQ, cL, aR, aS, cM, eL, cN, cO int32
	var af, x, ag, cP, eM, cQ, eN, eO, cR, cS, j, eP, cT, n, eQ, eR int32
	var eS, eT, cU, cV, eU, cW, cX, aT, aU, cY, eV, eW, cZ, f, c0, c1 int32
	var c2, aV, c3, k, eX, eY, aW, eZ, e0, e1, c4, c5, e2, aX, e3, e4 int32
	var e5, c6, ah, e6, c7, aY, c8, aZ, c9, a0, da, e7, db, dc, dd, de int32
	var g, e8, o, e9, fa, fb, fc, fd, fe, ff, df, fg, fh, fi, fj, fk int32
	var a1, fl, fm int32
	_, _, _, _, _, _, _, _, _, _, _ = ed, ee, ef, ej, eQ, eR, eS, eW, e6, fg, fl
	E = 0
	if l1 != 0 {
		goto u
	}
	d = 2
v:
	if uint32(l2) <= 15 {
		goto w
	}
	al = 0
	bv = l2 << 1
	bw = bv & 2147483616
	if bw == al {
		goto i
	}
	c = d
	bx = bw
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	e = 256
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if base.B2i32(uint32(dB) < uint32(e))&base.B2i32(uint32(dC) < uint32(e))&base.B2i32(uint32(dD) < uint32(e))&base.B2i32(uint32(dE) < uint32(e))&base.B2i32(uint32(dF) < uint32(e))&base.B2i32(uint32(dG) < uint32(e))&base.B2i32(uint32(dH) < uint32(e))&base.B2i32(uint32(dI) < uint32(e))&base.B2i32(uint32(dJ) < uint32(e))&base.B2i32(uint32(dK) < uint32(e))&base.B2i32(uint32(dL) < uint32(e))&base.B2i32(uint32(dM) < uint32(e))&base.B2i32(uint32(dN) < uint32(e))&base.B2i32(uint32(dO) < uint32(e))&base.B2i32(uint32(dP) < uint32(e))&base.B2i32(uint32(dQ) < uint32(e)) != 0 {
		goto y
	}
	bO = 0
z:
	if bO != 0 {
		goto A
	}
	if 256 < uint32(l2) {
		goto B
	}
C:
	bP = 0
	A = l2 << 1
	m.StepsLeft = b - 1
	bQ = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		T = bP
		H = A
		B = bQ
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = 0
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX+172)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+968))
	if d0 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, dW+832)
	a = m.M
	b = m.StepsLeft
	switch bR {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d = l1
	goto v
j:
	k = c2 + 832
	eX = 5
	eY = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(eY+172)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+968))
	if e0 != 0 {
		goto e
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	c4 = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(c4)
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(c4)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(c1) | base.I64_extend_i32_u(c0)<<32
	if e1 == c5 {
		goto G
	}
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+2316)) = uint8(fi)
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if fj != 99 {
		goto e
	}
H:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(eX))
	fk = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fk)+68))
	fl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a1)+1260)), base.Ui32(int32(2))))
	fm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a1)+1276)), uint32(fm))
	m.StepsLeft = b - 1
	Fn7353(m, a1)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return c3
a:
	m.StepsLeft = b
	return f
b:
	f = 0
	goto a
I:
	if uint32(l2) <= 513 {
		goto J
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, l2+9)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		f = E
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	cy = 1
	eG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(cy))
	cz = J + 8
	*(*uint8)(unsafe.Add(a, uint32(cz+l2))) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l2 + cy
	i = cz
k:
	if uint32(l2) <= uint32(l2) {
		goto K
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aG = cr
	aH = d
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(eu)
	ct = aH + 2
	if uint32(ct) < uint32(d+l2<<1) {
		aG = aG + 1
		aH = ct
		goto L
	}
	m.StepsLeft = b
	return cs
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = *(*int32)(unsafe.Add(a, uint32(W)+536))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if uint32(X) < uint32(b7) {
		goto M
	}
	if X == 0 {
		goto N
	}
	b8 = b7 + v
	el = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(el)
	em = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+2)))
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(em)
O:
	b9 = X + v
	if b9 != 0 {
		w = b9
		goto P
	}
N:
	ca = 0
	m.StepsLeft = b - 1
	cb = Fn3394(m, W+208, 36, 1)
	a = m.M
	b = m.StepsLeft
	if cb == ca {
		f = ca
		goto a
	}
	w = cb
P:
	en = *(*int32)(unsafe.Add(a, uint32(W)+1736))
	*(*int32)(unsafe.Add(a, uint32(W)+1736)) = en + 1
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l3
	eo = 1240
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(eo))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	I = w + 8
	if uint32(l2) < 16 {
		cr = I
		cs = w
		goto l
	}
	if uint32(l2) <= uint32(l2) {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if 21 <= uint32(l2) {
		goto I
	}
	goto m
c:
	if H != 0 {
		goto R
	}
S:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	u = *(*int32)(unsafe.Add(a, uint32(U)+540))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if uint32(V) < uint32(bW) {
		goto T
	}
	if V == 0 {
		goto U
	}
	bX = bW + u
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ea)
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+2)))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(eb)
V:
	bY = u + V
	if bY != 0 {
		h = bY
		goto W
	}
U:
	m.StepsLeft = b - 1
	bZ = Fn3394(m, U+208, 37, 1)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto X
	}
	h = bZ
W:
	ec = *(*int32)(unsafe.Add(a, uint32(U)+1736))
	*(*int32)(unsafe.Add(a, uint32(U)+1736)) = ec + 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l3
	if T != 0 {
		goto Y
	}
	b0 = 24
Z:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(b0))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ed = 48
	ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	ef = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(H)))
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(eg) < uint32(b1) {
		f = h
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	eh = *(*int32)(unsafe.Add(a, uint32(b2)+968))
	if eh != 0 {
		f = h
		goto a
	}
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if b4 == -1 {
		goto aa
	}
	ay = b4
ab:
	if uint32(b3) < uint32(ay) {
		f = h
		goto a
	}
	c0 = ay
	c1 = b3
	c2 = b2
	aV = l
	c3 = h
	goto j
B:
	bU = 1
	S = l2 << (uint(bU) % 32)
	m.StepsLeft = b - 1
	G = Fn1061(m, S+10)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	d7 = 1
	d8 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(d7))
	bV = G + 8
	*(*uint16)(unsafe.Add(a, uint32(bV+S))) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = S + 2
	T = bU
	H = S
	B = bV
	goto c
w:
	if l2 != 0 {
		goto ac
	}
ad:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = *(*int32)(unsafe.Add(a, uint32(K)+540))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if uint32(L) < uint32(be) {
		goto ae
	}
	if L == 0 {
		goto af
	}
	bf = be + p
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dm)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(dn)
ag:
	bg = L + p
	if bg != 0 {
		q = bg
		goto ah
	}
af:
	bh = 0
	m.StepsLeft = b - 1
	bi = Fn3394(m, K+208, 37, 1)
	a = m.M
	b = m.StepsLeft
	if bi == bh {
		f = bh
		goto a
	}
	q = bi
ah:
	do = *(*int32)(unsafe.Add(a, uint32(K)+1736))
	*(*int32)(unsafe.Add(a, uint32(K)+1736)) = do + 1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l3
	dp = 1112
	dq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(dp))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	if l2 == dq {
		goto ai
	}
	cr = q + 8
	cs = q
	goto l
aj:
	if 10 < uint32(l2) {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bj = r + 208
	if uint32(l2) <= 6 {
		goto ak
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+536))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if uint32(P) < uint32(bp) {
		goto al
	}
	if P == 0 {
		goto am
	}
	bq = bp + t
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(dx)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+2)))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(dy)
an:
	br = t + P
	if br != 0 {
		Q = br
		goto ao
	}
am:
	bs = 0
	m.StepsLeft = b - 1
	bt = Fn3394(m, bj, 36, 1)
	a = m.M
	b = m.StepsLeft
	if bt == bs {
		f = bs
		goto a
	}
	Q = bt
ao:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+1736))
	*(*int32)(unsafe.Add(a, uint32(r)+1736)) = dz + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = l3
	dA = 216
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q))), uint32(dA))
	F = Q
ap:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l2
	bu = l2 << 1
	if bu == 0 {
		goto aq
	}
	base.MemoryCopy(m, F+8, l1, bu)
	m.StepsLeft = b
	return F
ac:
	a2 = 3
	a3 = l2 & a2
	if uint32(a2) <= uint32(l2-1) {
		goto ar
	}
	a7 = E
	a8 = E
as:
	ak = d + a8<<1
	a9 = a3
	ba = a7
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bb = dk | ba
	bc = a9 - 1
	if bc != 0 {
		ak = ak + 2
		a9 = bc
		ba = bb
		goto at
	}
	bd = bb
au:
	if 256 <= uint32(bd&65535) {
		goto aj
	}
	if 12 < uint32(l2) {
		goto m
	}
	goto ad
ar:
	y = d
	a4 = E
	a5 = E
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	a6 = 4
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(y+a6))))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ai = dg | (dh | (di | (dj | a4)))
	aj = a5 + a6
	if l2&12 != aj {
		y = y + 8
		a4 = ai
		a5 = aj
		goto av
	}
	if a3 == 0 {
		bd = ai
		goto au
	}
	a7 = ai
	a8 = aj
	goto as
ae:
	dl = L + 24
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dl)
	goto ag
ai:
	m.StepsLeft = b
	return q
ak:
	s = *(*int32)(unsafe.Add(a, uint32(r)+540))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if uint32(N) < uint32(bk) {
		goto aw
	}
	if N == 0 {
		goto ax
	}
	bl = bk + s
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ds)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+2)))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(dt)
ay:
	bm = s + N
	if bm != 0 {
		O = bm
		goto az
	}
ax:
	bn = 0
	m.StepsLeft = b - 1
	bo = Fn3394(m, bj, 37, 1)
	a = m.M
	b = m.StepsLeft
	if bo == bn {
		f = bn
		goto a
	}
	O = bo
az:
	du = *(*int32)(unsafe.Add(a, uint32(r)+1736))
	*(*int32)(unsafe.Add(a, uint32(r)+1736)) = du + 1
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = l3
	dv = 88
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(dv))
	F = O
	goto ap
aw:
	dr = N + 24
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(dr)
	goto ay
al:
	dw = P + 32
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(dw)
	goto an
aq:
	m.StepsLeft = b
	return F
i:
	am = bv & 30
	if am != 0 {
		goto aA
	}
	bN = 1
aB:
	bO = bN
	goto z
y:
	by = 32
	bz = bx - by
	if bz != 0 {
		c = c + by
		bx = bz
		goto x
	}
	goto i
aA:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d+l2&1073741808<<1))))
	if am == 2 {
		as = an
		goto n
	}
	bA = 1
	ao = int32(uint32(am-2) >> (uint(bA) % 32))
	bB = 3
	bC = ao & bB
	if uint32(bB) <= uint32(ao-bA) {
		goto aC
	}
	bG = an
	bH = al
aD:
	bI = 1
	ar = l2<<(uint(bI)%32)&2147483616 + bH<<(uint(bI)%32) + d + 2
	bJ = bG
	bK = bC
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	bL = dV | bJ
	bM = bK - 1
	if bM != 0 {
		ar = ar + 2
		bJ = bL
		bK = bM
		goto aE
	}
	as = bL
n:
	bN = base.B2i32(uint32(as&65535) < 256)
	goto aB
aC:
	z = l2<<1&2147483616 + d + 8
	bD = an
	bE = al
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	bF = 4
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(z-bF))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(z-6))))
	ap = dR | (dS | (dT | (dU | bD)))
	aq = bE + bF
	if ao&2147483644 != aq {
		z = z + 8
		bD = ap
		bE = aq
		goto aF
	}
	if bC == 0 {
		as = ap
		goto n
	}
	bG = ap
	bH = aq
	goto aD
aG:
	if at != 0 {
		T = bP
		H = A
		B = at
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= d4 {
		goto aH
	}
aI:
	goto b
o:
	goto aG
d:
	at = 0
	goto o
f:
	if R != 0 {
		at = R
		goto o
	}
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	m.StepsLeft = b - 1
	d3 = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	R = d3
	goto f
F:
	m.StepsLeft = b - 1
	d2 = Fn1064(m, bR, A)
	a = m.M
	b = m.StepsLeft
	R = d2
	goto f
E:
	m.StepsLeft = b - 1
	d1 = Fn1063(m, A, 1)
	a = m.M
	b = m.StepsLeft
	R = d1
	goto f
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	au = l0 + 1104
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if au == d5 {
		goto aJ
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aw = l0 + 1128
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aw == d6 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = av + 3936
	bS = *(*int32)(unsafe.Add(a, uint32(av)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bS
	*(*int32)(unsafe.Add(a, uint32(bS))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+3940)) = au
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ax + 3816
	bT = *(*int32)(unsafe.Add(a, uint32(ax)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bT
	*(*int32)(unsafe.Add(a, uint32(bT))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+3820)) = aw
	goto aM
R:
	base.MemoryCopy(m, B, l1, H)
	goto S
X:
	if T != 0 {
		goto aN
	}
	b6 = B
aO:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	d9 = V + 24
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(d9)
	goto V
Y:
	b0 = 4120
	goto Z
aa:
	ay = b1
	goto ab
aN:
	az = B - 8
	b5 = 1
	ei = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(az))), base.Ui32(b5)))
	if ei != b5 {
		goto b
	}
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	b6 = az
	goto aO
M:
	ek = X + 32
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ek)
	goto O
aP:
	m.StepsLeft = b
	return w
Q:
	cc = int32(uint32(l2) >> 5)
	if cc != 0 {
		goto aQ
	}
aR:
	if l2&16 != 0 {
		goto aS
	}
aT:
	ci = l2 & 15
	if ci == 0 {
		goto p
	}
	aA = l2 & 1073741808
	cj = l2 & 3
	ck = 0
	if 4 <= uint32(ci) {
		goto aU
	}
	aD = ck
aV:
	cn = 1
	aE = d + (l2<<(uint(cn)%32)&2147483616 + aD<<(uint(cn)%32))
	aF = I + (aD + aA)
	co = cj
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(et)
	cp = 1
	cq = co - cp
	if cq != 0 {
		aE = aE + 2
		aF = aF + cp
		co = cq
		goto aW
	}
p:
	goto aP
aQ:
	Y = d
	Z = I
	cd = cc
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ce = 32
	m.StepsLeft = b - 1
	Fn321(m, Y+ce, Z+16)
	a = m.M
	b = m.StepsLeft
	cf = cd - 1
	if cf != 0 {
		Y = Y - -64
		Z = Z + ce
		cd = cf
		goto aX
	}
	goto aR
aS:
	cg = 4
	ch = int32(uint32(l2)>>(uint(cg)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, d+ch<<5, I+ch<<(uint(cg)%32))
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	C = d + aA<<1
	aB = ck
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = aB + (I + aA)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ep)
	cl = 2
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(C+cl))))
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(eq)
	cm = 4
	er = int32(*(*uint8)(unsafe.Add(a, uint32(C+cm))))
	*(*uint8)(unsafe.Add(a, uint32(aa+cl))) = uint8(er)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(C+6))))
	*(*uint8)(unsafe.Add(a, uint32(aa+3))) = uint8(es)
	aC = aB + cm
	if l2&12 != aC {
		C = C + 8
		aB = aC
		goto aY
	}
	if cj == 0 {
		goto p
	}
	aD = aC
	goto aV
J:
	m.StepsLeft = b - 1
	cu = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		i = cu
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = 0
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew+172)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+968))
	if ez != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, ev+832)
	a = m.M
	b = m.StepsLeft
	switch cv {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if aI != 0 {
		i = aI
		goto k
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= eD {
		goto a3
	}
a4:
	m.StepsLeft = b
	return 0
q:
	goto a2
g:
	aI = 0
	goto q
h:
	if ab != 0 {
		aI = ab
		goto q
	}
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
aZ:
	m.StepsLeft = b - 1
	eC = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	ab = eC
	goto h
a1:
	m.StepsLeft = b - 1
	eB = Fn1064(m, cv, l2)
	a = m.M
	b = m.StepsLeft
	ab = eB
	goto h
a0:
	m.StepsLeft = b - 1
	eA = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	ab = eA
	goto h
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aJ = l0 + 1104
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aJ == eE {
		goto a5
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aL = l0 + 1128
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aL == eF {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto a4
a5:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aK + 3936
	cw = *(*int32)(unsafe.Add(a, uint32(aK)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+3940)) = aJ
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aM + 3816
	cx = *(*int32)(unsafe.Add(a, uint32(aM)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cx
	*(*int32)(unsafe.Add(a, uint32(cx))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+3820)) = aL
	goto a8
a9:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = *(*int32)(unsafe.Add(a, uint32(af)+540))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if uint32(ag) < uint32(cP) {
		goto ba
	}
	if ag == 0 {
		goto bb
	}
	cQ = cP + x
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(eN)
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+2)))
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(eO)
bc:
	cR = x + ag
	if cR != 0 {
		j = cR
		goto bd
	}
bb:
	m.StepsLeft = b - 1
	cS = Fn3394(m, af+208, 37, 1)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		goto be
	}
	j = cS
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(af)+1736))
	*(*int32)(unsafe.Add(a, uint32(af)+1736)) = eP + 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l3
	if 513 < uint32(l2) {
		goto bf
	}
	cT = 1048
bg:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(cT))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eQ = 48
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	eS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(l2)))
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(eT) < uint32(cU) {
		f = j
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	eU = *(*int32)(unsafe.Add(a, uint32(cV)+968))
	if eU != 0 {
		f = j
		goto a
	}
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if cX == -1 {
		goto bh
	}
	aT = cX
bi:
	if uint32(cW) < uint32(aT) {
		f = j
		goto a
	}
	c0 = aT
	c1 = cW
	c2 = cV
	aV = n
	c3 = j
	goto j
K:
	cA = int32(uint32(l2) >> 5)
	if cA != 0 {
		goto bj
	}
bk:
	if l2&16 != 0 {
		goto bl
	}
bm:
	cG = l2 & 15
	if cG == 0 {
		goto r
	}
	aN = l2 & 1073741808
	cH = l2 & 3
	cI = 0
	if 4 <= uint32(cG) {
		goto bn
	}
	aQ = cI
bo:
	cL = 1
	aR = d + (l2<<(uint(cL)%32)&2147483616 + aQ<<(uint(cL)%32))
	aS = i + (aQ + aN)
	cM = cH
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(eL)
	cN = 1
	cO = cM - cN
	if cO != 0 {
		aR = aR + 2
		aS = aS + cN
		cM = cO
		goto bp
	}
r:
	goto a9
bj:
	ac = d
	ad = i
	cB = cA
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	cC = 32
	m.StepsLeft = b - 1
	Fn321(m, ac+cC, ad+16)
	a = m.M
	b = m.StepsLeft
	cD = cB - 1
	if cD != 0 {
		ac = ac - -64
		ad = ad + cC
		cB = cD
		goto bq
	}
	goto bk
bl:
	cE = 4
	cF = int32(uint32(l2)>>(uint(cE)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, d+cF<<5, i+cF<<(uint(cE)%32))
	a = m.M
	b = m.StepsLeft
	goto bm
bn:
	D = d + aN<<1
	aO = cI
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = aO + (i + aN)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(eH)
	cJ = 2
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(D+cJ))))
	*(*uint8)(unsafe.Add(a, uint32(ae+1))) = uint8(eI)
	cK = 4
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+cK))))
	*(*uint8)(unsafe.Add(a, uint32(ae+cJ))) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(D+6))))
	*(*uint8)(unsafe.Add(a, uint32(ae+3))) = uint8(eK)
	aP = aO + cK
	if l2&12 != aP {
		D = D + 8
		aO = aP
		goto br
	}
	if cH == 0 {
		goto r
	}
	aQ = aP
	goto bo
be:
	if 514 <= uint32(l2) {
		goto bs
	}
	cZ = i
bt:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto b
ba:
	eM = ag + 24
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(eM)
	goto bc
bf:
	cT = 5144
	goto bg
bh:
	aT = cU
	goto bi
bs:
	aU = i - 8
	cY = 1
	eV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aU))), base.Ui32(cY)))
	if eV != cY {
		goto b
	}
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	cZ = aU
	goto bt
G:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(e2)+68))
	if aX != aW {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+968))
	if e4&-2 == 2 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e5)+3668)) = uint8(c6)
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	e6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ah)+4020)), base.Ui32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+944))
	if c7 == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+940))
	c8 = c7 << 2
	aZ = c8 - 4
	c9 = 28
	if aZ&c9 != c9 {
		goto bu
	}
	de = aY
bv:
	if uint32(aZ) < 28 {
		goto t
	}
	g = de
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(e8)+2316)) = uint8(o)
	e9 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(e9)+2316)) = uint8(o)
	fa = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(fa)+2316)) = uint8(o)
	fb = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(fb)+2316)) = uint8(o)
	fc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(fc)+2316)) = uint8(o)
	fd = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(fd)+2316)) = uint8(o)
	fe = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(fe)+2316)) = uint8(o)
	ff = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(ff)+2316)) = uint8(o)
	df = g + 32
	if df != aY+c8 {
		g = df
		goto bw
	}
t:
	fg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah)+4020)), base.Ui32(int32(1))))
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if fh == 99 {
		goto H
	}
	goto e
s:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	a0 = aY
	da = 0 - (int32(uint32(aZ)>>2)+1)&7
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(e7)+2316)) = uint8(db)
	dc = a0 + 4
	dd = da + db
	if dd != 0 {
		a0 = dc
		da = dd
		goto bx
	}
	de = dc
	goto bv
}
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, dZ, c, bA, L, v, bB, d0, d1, bC, d2, bD, n, d3, bE, i int32
	var N, bF, bG, w, ad, d4, bH, d5, bI, d6, d7, bJ, d8, bK, aw, ax int32
	var ay, bL, bM, bN, bO, d9, az, ea, bP, eb, ec, bQ, aA, aB, aC, bR int32
	var bS, bT, bU, ae, O, af, ed, bV, P, Q, bW, x, ee, ef, eg, eh int32
	var ei, aD, bX, ej, aE, bY, aF, aG, aH, bZ, b0, b1, b2, y, ek, b3 int32
	var R, aI, el, em, en, b4, eo, z, b5, ep, eq, er, es, et, eu, g int32
	var aJ, ev, b6, ew, b7, aK, ex, ey, b8, b9, ez, eA, ca, eB, cb, cc int32
	var eC, eD, cd, eE, ag, eF, aL, eG, eH, eI, aM, S, aN, eJ, eK, eL int32
	var ce, eM, A, cf, eN, eO, eP, eQ, eR, eS, h, aO, eT, cg, eU, ch int32
	var aP, eV, eW, ci, cj, eX, eY, ck, eZ, cl, cm, e0, e1, cn, e2, ah int32
	var e3, aQ, e4, e5, e6, co, aR, cp, aS, e7, ai, T, e8, aT, cq, aj int32
	var e9, aU, cr, aV, fa, ak, U, fb, aW, cs, al, fc, fd, s, ct, V int32
	var cu, B, fe, ff, fg, fh, fi, aX, cv, fj, aY, cw, aZ, a0, a1, cx int32
	var cy, cz, cA, C, cB, fk, fl, fm, t, cC, W, cD, D, fn, fo, fp int32
	var fq, fr, a2, cE, fs, a3, cF, a4, a5, a6, cG, cH, cI, cJ, E, cK int32
	var ft, fu, fv, j, fw, fx, fy, a7, cL, cM, a8, fz, X, am, fA, a9 int32
	var cN, fB, fC, an, fD, fE, fF, k, fG, fH, fI, ba, cO, cP, bb, fJ int32
	var Y, ao, fK, bc, cQ, fL, fM, ap, fN, fO, cR, cS, bd, fP, cT, cU int32
	var fQ, fR, cV, fS, fT, cW, fU, cX, cY, fV, fW, cZ, fX, fY, fZ, aq int32
	var o, f0, ar, c0, f1, be, Z, c1, c2, F, bf, c3, c4, c5, c6, c7 int32
	var c8, bg, c9, da, db, bh, aa, dc, dd, bi, de, df, f2, dg, dh, G int32
	var f3, as, p, f4, at, di, f5, bj, ab, dj, dk, H, bk, dl, dm, dn int32
	var do, dp, dq, bl, dr, ds, dt, bm, ac, du, dv, bn, dw, dx, f6, dy int32
	var dz, I, f7, f int32
	var e, d, dA, dB, dC, dD, dE, l, bo, u, bp, dF, J, bq, dG, K int64
	var br, bs, dH, f8, dI, au, dJ, bt, dK, f9, dL, av, dM int64
	var bu, dN, dO, ga, gb, bv, gc, dP, gd, ge, bw, gf, dQ, dR, dS, gg float64
	var gh, bx, dT, dU, dV, gi, gj, by, dW, q, dX, r, dY float64
	_, _, _ = ei, fi, fr
	bz = 0
	dZ = m.G0
	c = dZ - 16
	m.G0 = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	bu = base.F64_reinterpret_i64(e)
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	dA = -549755813889
	if base.B2i32(4294967296 <= uint64(e^d))&(base.B2i32(uint64(dA) < uint64(d))|base.B2i32(uint64(dA) < uint64(e))) == bz {
		goto K
	}
	dC = -536870912001
	if base.B2i32(uint64(dC) < uint64(d))|base.B2i32(uint64(dC) < uint64(e)) == 0 {
		goto L
	}
	dD = -17179869184
	dE = e & dD
	if d&dD == -532575944704 {
		goto M
	}
	if dE == -532575944704 {
		goto N
	}
	l = e & -4294967296
	if base.B2i32(l != -489626271744)|base.B2i32(18446743536838639615 < uint64(d)) == 0 {
		goto O
	}
	u = d & -4294967296
	if u == -489626271744 {
		goto P
	}
	if u != -493921239040 {
		goto Q
	}
	if l != -489626271744 {
		goto t
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 24
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fd
	m.StepsLeft = b - 1
	s = Fn5386(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	ct = s & 1
	if ct == 0 {
		goto R
	}
S:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	f = base.B2i32(ct == 0)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	f = 1
	goto a
K:
	dB = d & -4294967296
	if dB == -489626271744 {
		goto T
	}
	if uint64(d) <= 18446743528248705023 {
		goto U
	}
	if dB == -493921239040 {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(d == e))
	goto b
T:
	bA = 1
	L = base.I32_wrap_i64(d)
	v = base.I32_wrap_i64(e)
	if L == v {
		af = bA
		goto j
	}
	bB = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if d0 != d1 {
		af = bB
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if bC&8 != 0 {
		goto W
	}
X:
	if bC&16 != 0 {
		n = L
		goto u
	}
	m.StepsLeft = b - 1
	bD = Fn5955(m, L, l0)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		n = bD
		goto u
	}
	f = 0
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(af)
	f = bA
	goto a
W:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if d2&8 != 0 {
		af = bB
		goto j
	}
	goto X
u:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if d3&16 != 0 {
		i = v
		goto v
	}
	m.StepsLeft = b - 1
	bE = Fn5955(m, v, l0)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		i = bE
		goto v
	}
	f = 0
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	bF = 1024
	bG = N & bF
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if ad&bF == 0 {
		goto Y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ad&64 != 0 {
		goto Z
	}
	az = d9
aa:
	if bG != 0 {
		goto ab
	}
	if w == 0 {
		goto ac
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&64 != 0 {
		goto ad
	}
	bQ = ec
ae:
	aA = bQ
	aB = w - 1
	aC = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bT = base.B2i32(bR == bS)
	if bR != bS {
		ae = bT
		goto n
	}
	bU = 1
	if aB != 0 {
		aA = aA + 2
		aB = aB - bU
		aC = aC + bU
		goto af
	}
	ae = bT
n:
	O = ae
k:
	af = O
	goto j
Y:
	if bG == 0 {
		goto ag
	}
	if w == 0 {
		goto ah
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&64 != 0 {
		goto ai
	}
	bJ = d7
aj:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ad&64 != 0 {
		goto ak
	}
	bK = d8
al:
	aw = bK
	ax = w - 1
	ay = bJ
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bN = base.B2i32(bL == bM)
	if bL != bM {
		ae = bN
		goto n
	}
	bO = 1
	if ax != 0 {
		aw = aw + 2
		ax = ax - bO
		ay = ay + bO
		goto am
	}
	ae = bN
	goto n
ag:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ad&64 != 0 {
		goto an
	}
	bH = d4
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&64 != 0 {
		goto ap
	}
	bI = d5
aq:
	m.StepsLeft = b - 1
	d6 = Fn1011(m, bH, bI, w<<1)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(d6 == 0)
	goto k
an:
	bH = n + 8
	goto ao
ap:
	bI = i + 8
	goto aq
ah:
	O = 1
	goto k
ai:
	bJ = i + 8
	goto aj
ak:
	bK = n + 8
	goto al
Z:
	az = n + 8
	goto aa
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&64 != 0 {
		goto ar
	}
	bP = ea
as:
	m.StepsLeft = b - 1
	eb = Fn1011(m, az, bP, w)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(eb == 0)
	goto k
ar:
	bP = i + 8
	goto as
ac:
	O = 1
	goto k
ad:
	bQ = i + 8
	goto ae
U:
	ed = base.F64_eq(bu, base.F64_reinterpret_i64(d))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ed)
	goto b
V:
	bV = 1
	P = base.I32_wrap_i64(d)
	Q = base.I32_wrap_i64(e)
	if P == Q {
		y = bV
		goto e
	}
	bW = 0
	x = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if x != ee {
		y = bW
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if (ef^eg)&8 != 0 {
		y = bW
		goto e
	}
	if x == 0 {
		y = 1
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ei = base.B2i32(uint32(x) < 3)
	if uint32(x) < 3 {
		goto at
	}
	aD = eh
au:
	if aD != 0 {
		goto av
	}
	bX = 4
aw:
	ej = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(x) < 3 {
		goto ax
	}
	aE = ej
ay:
	if aE != 0 {
		goto az
	}
	bY = 4
aA:
	aF = x - 1
	aG = bX
	aH = bY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b1 = base.B2i32(bZ == b0)
	if bZ != b0 {
		y = b1
		goto e
	}
	b2 = 4
	if aF != 0 {
		aF = aF - 1
		aG = aG + b2
		aH = aH + b2
		goto aB
	}
	y = b1
e:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	f = bV
	goto a
at:
	aD = Q + 8
	goto au
av:
	bX = aD
	goto aw
ax:
	aE = P + 8
	goto ay
az:
	bY = aE
	goto aA
L:
	if uint64(d) < 18446743528248705024 {
		goto aC
	}
	dN = base.F64_convert_i32_s(base.I32_wrap_i64(d))
aD:
	if uint64(e) < 18446743528248705024 {
		goto aE
	}
	dO = base.F64_convert_i32_s(base.I32_wrap_i64(e))
aF:
	ek = base.F64_eq(dN, dO)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ek)
	goto b
aC:
	dN = base.F64_reinterpret_i64(d)
	goto aD
aE:
	dO = bu
	goto aF
M:
	b3 = 1
	if dE == -532575944704 {
		aM = b3
		goto w
	}
	if e&-4294967296 != -498216206336 {
		aM = 0
		goto w
	}
	R = base.I32_wrap_i64(e)
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if el&48 != 0 {
		aL = aI
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(R)+8))
	en = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if en != 25437567 {
		aL = aI
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	if eo&48 != 0 {
		ag = R
		goto o
	}
	z = R
	b5 = b4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if eq != 25437567 {
		ag = z
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(z&-1048576)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+672))
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if es == eu {
		ag = z
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if g == 0 {
		goto c
	}
	aJ = g & -1048576
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ev != 0 {
		goto c
	}
	b6 = aJ - -64
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6+int32(uint32(g)>>6)&16380-256)))))
	b7 = int32(uint32(g) >> 3)
	if int32(uint32(ew)>>(uint(b7)%32))&1 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if ex != 0 {
		goto aH
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if eB == 1 {
		goto c
	}
	cb = 1
	cc = b7&131071 + cb
	eC = 0
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6+int32(uint32(cc)>>3)&32764-256)))))
	if int32(uint32(eD)>>(uint(cc)%32))&cb == eC {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
c:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	if eE&48 == 0 {
		z = g
		b5 = cd
		goto aG
	}
	ag = g
o:
	eF = *(*int32)(unsafe.Add(a, uint32(ag)))
	aL = eF
x:
	eG = *(*int32)(unsafe.Add(a, uint32(aL)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+4)))
	aM = int32(uint32(eI&64) >> 6)
w:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aM)
	f = b3
	goto a
aH:
	ey = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	b8 = 7
	b9 = g & b8
	if b9 == b8 {
		goto aI
	}
	ca = b9
aJ:
	m.StepsLeft = b - 1
	Fn3508(m, ey, g&-8, ca)
	a = m.M
	b = m.StepsLeft
	goto c
aI:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[13])))
	ca = eA
	goto aJ
N:
	if d&-4294967296 == -498216206336 {
		goto aK
	}
	co = 0
aL:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(co)
	goto b
aK:
	S = base.I32_wrap_i64(d)
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if eJ&48 != 0 {
		aQ = aN
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eL != 25437567 {
		aQ = aN
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+4)))
	if eM&48 != 0 {
		ah = S
		goto p
	}
	A = S
	cf = ce
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO != 25437567 {
		ah = A
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A&-1048576)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+672))
	eR = *(*int32)(unsafe.Add(a, uint32(cf)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eQ == eS {
		ah = A
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if h == 0 {
		goto d
	}
	aO = h & -1048576
	eT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eT != 0 {
		goto d
	}
	cg = aO - -64
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg+int32(uint32(h)>>6)&16380-256)))))
	ch = int32(uint32(h) >> 3)
	if int32(uint32(eU)>>(uint(ch)%32))&1 != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)+8))))
	if eV != 0 {
		goto aN
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if eZ == 1 {
		goto d
	}
	cl = 1
	cm = ch&131071 + cl
	e0 = 0
	e1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg+int32(uint32(cm)>>3)&32764-256)))))
	if int32(uint32(e1)>>(uint(cm)%32))&cl == e0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
d:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	if e2&48 == 0 {
		A = h
		cf = cn
		goto aM
	}
	ah = h
p:
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = e3
y:
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+4)))
	co = int32(uint32(e6&64) >> 6)
	goto aL
aN:
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ci = 7
	cj = h & ci
	if cj == ci {
		goto aO
	}
	ck = cj
aP:
	m.StepsLeft = b - 1
	Fn3508(m, eW, h&-8, ck)
	a = m.M
	b = m.StepsLeft
	goto d
aO:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX<<2)+uint32(_consts[13])))
	ck = eY
	goto aP
O:
	aR = base.I32_wrap_i64(e)
	cp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cp&16 == 0 {
		goto aQ
	}
	ai = aR
	T = cp
aR:
	if T&2048 != 0 {
		bv = base.F64_convert_i32_u(int32(uint32(T) >> 16))
		goto z
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if T&64 != 0 {
		goto aS
	}
	aT = e8
aT:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if T&1024 != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	gb = Fn1803(m, aT, cq)
	a = m.M
	b = m.StepsLeft
	bv = gb
z:
	*(*float64)(unsafe.Add(a, uint32(c))) = bv
	aj = 1
aV:
	if aj == 0 {
		f = aj
		goto a
	}
	gc = *(*float64)(unsafe.Add(a, uint32(c)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(bo) < 18446743528248705024 {
		goto aW
	}
	dP = base.F64_convert_i32_s(base.I32_wrap_i64(bo))
aX:
	e9 = base.F64_eq(gc, dP)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e9)
	f = aj
	goto a
aQ:
	m.StepsLeft = b - 1
	aS = Fn5955(m, aR, l0)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
		ai = aS
		T = e7
		goto aR
	}
	aj = 0
	goto aV
aS:
	aT = ai + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	ga = Fn1801(m, aT, cq)
	a = m.M
	b = m.StepsLeft
	bv = ga
	goto z
aW:
	dP = base.F64_reinterpret_i64(bo)
	goto aX
A:
	if u == -498216206336 {
		goto aY
	}
	if cW^1|base.B2i32(18446743536838639615 < uint64(e)) == 0 {
		goto aZ
	}
	if base.B2i32(l != -493921239040)|base.B2i32(18446743536838639615 < uint64(d)) != 0 {
		goto B
	}
	if uint64(d) < 18446743528248705024 {
		goto a0
	}
	r = base.F64_convert_i32_s(base.I32_wrap_i64(d))
a1:
	if base.F64_ne(r, r) != 0 {
		goto a2
	}
	as = base.I32_wrap_i64(e)
	bt = base.I64_reinterpret_f64(r)
	if 9218868437227405312 <= uint64(bt&9223372036854775807) {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if p == 0 {
		goto a3
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = f4 & 8
	dY = float64(0)
	if base.B2i32(base.B2i32(at != 0) != base.F64_lt(r, dY))|base.F64_eq(r, dY) != 0 {
		goto l
	}
	di = base.I32_wrap_i64(int64(uint64(bt)>>52)) & 2047
	if uint32(di) <= 1022 {
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(p) < 3 {
		goto a4
	}
	bj = f5
a5:
	if bj != 0 {
		goto a6
	}
	ab = 4
a7:
	dj = p - 1
	dk = *(*int32)(unsafe.Add(a, uint32(ab+dj<<2)))
	H = base.I32_clz(dk)
	bk = p<<5 - H
	dl = (di - 1022) & 65535
	if bk < dl {
		goto a8
	}
	if uint32(dl) < uint32(bk) {
		goto l
	}
	dn = 32
	dK = base.I64_extend_i32_u(dk) << (uint(base.I64_extend_i32_u(H+dn)) % 64)
	do = 0
	dp = dn - H
	if uint32(bk) <= uint32(dp) {
		bm = do
		ac = dj
		av = dK
		goto D
	}
	if p == 1 {
		goto a9
	}
	dq = 2
	bl = p - dq
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(ab+bl<<(uint(dq)%32)))))
	dL = f9<<(uint(base.I64_extend_i32_u(H))%64) | dK
	dr = 0
	if base.B2i32(bl == dr)|base.B2i32(H == dr) != 0 {
		bm = do
		ac = bl
		av = dL
		goto D
	}
	ds = p - 3
	dt = *(*int32)(unsafe.Add(a, uint32(ab+ds<<2)))
	bm = base.B2i32(dt<<(uint(H)%32) != 0)
	ac = ds
	av = int64(uint64(base.I64_extend_i32_u(dt))>>(uint(base.I64_extend_i32_u(dp))%64)) | dL
D:
	dM = bt<<11 | int64(-9223372036854775807-1)
	if uint64(av) < uint64(dM) {
		goto ba
	}
	if bm|base.B2i32(uint64(dM) < uint64(av)) != 0 {
		goto l
	}
	dv = 1
	bn = ac<<2 + ab - 4
	dw = ac + dv
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = dw - 1
	if dx == 0 {
		goto bc
	}
	if base.B2i32(uint32(ac-dv) < uint32(p)) == 0 {
		goto bd
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if f6 == 0 {
		bn = bn - 4
		dw = dx
		goto bb
	}
l:
	if at != 0 {
		goto be
	}
	dz = 1
bf:
	I = dz
f:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(I == 0))
	goto b
q:
	if l != -498216206336 {
		cW = bd
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fP
	cT = 0
	cU = c + 8
	m.StepsLeft = b - 1
	fQ = Fn6869(m, l0, cT, cU)
	a = m.M
	b = m.StepsLeft
	if fQ != 0 {
		goto bg
	}
	cV = cT
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	f = cV
	goto a
bi:
	cR = base.B2i32(u == -493921239040)
	if base.B2i32(uint64(d) < 18446743536838639616)|cR|base.B2i32(u == -489626271744) != 0 {
		bd = cR | base.B2i32(18446743536838639615 < uint64(d))
		goto q
	}
	cS = 0
	if u != -485331304448 {
		cW = cS
		goto A
	}
	bd = cS
	goto q
E:
	fF = m.G0
	k = fF - 16
	m.G0 = k
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = fG
	fH = base.B2i32(dG != 0)
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(fH) | -541165879296
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(K) <= 18446743536838639615 {
		goto bj
	}
	if K&-4294967296 == -489626271744 {
		goto bk
	}
	m.StepsLeft = b - 1
	fM = Fn6521(m, l0, k+8, l1, l3)
	a = m.M
	b = m.StepsLeft
	ap = fM
r:
	fN = *(*int32)(unsafe.Add(a, uint32(k)))
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	m.G0 = k + 16
	f = ap
	goto a
t:
	if l != -515396075520 {
		goto bi
	}
	goto E
Q:
	if u != -515396075520 {
		goto t
	}
	fv = m.G0
	j = fv - 16
	m.G0 = j
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fw
	fx = base.B2i32(dF != 0)
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(fx) | -541165879296
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(J) <= 18446743536838639615 {
		goto bl
	}
	if J&-4294967296 == -489626271744 {
		goto bm
	}
	m.StepsLeft = b - 1
	fC = Fn6521(m, l0, j+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	an = fC
s:
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	m.G0 = j + 16
	f = an
	goto a
bn:
	if l == -515396075520 {
		goto E
	}
	if l != -493921239040 {
		bd = bz
		goto q
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 24
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fm
	m.StepsLeft = b - 1
	t = Fn5386(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	cC = t & 1
	if cC == 0 {
		goto bo
	}
bp:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	f = base.B2i32(cC == 0)
	goto a
P:
	if 18446743536838639615 < uint64(e) {
		goto bn
	}
	aU = base.I32_wrap_i64(d)
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cr&16 == 0 {
		goto bq
	}
	ak = aU
	U = cr
br:
	if U&2048 != 0 {
		bw = base.F64_convert_i32_u(int32(uint32(U) >> 16))
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if U&64 != 0 {
		goto bs
	}
	aW = fb
bt:
	cs = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if U&1024 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	ge = Fn1803(m, aW, cs)
	a = m.M
	b = m.StepsLeft
	bw = ge
F:
	*(*float64)(unsafe.Add(a, uint32(c))) = bw
	al = 1
bv:
	if al == 0 {
		f = al
		goto a
	}
	gf = *(*float64)(unsafe.Add(a, uint32(c)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(bp) < 18446743528248705024 {
		goto bw
	}
	dQ = base.F64_convert_i32_s(base.I32_wrap_i64(bp))
bx:
	fc = base.F64_eq(gf, dQ)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fc)
	f = al
	goto a
bq:
	m.StepsLeft = b - 1
	aV = Fn5955(m, aU, l0)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		fa = *(*int32)(unsafe.Add(a, uint32(aV)))
		ak = aV
		U = fa
		goto br
	}
	al = 0
	goto bv
bs:
	aW = ak + 8
	goto bt
bu:
	m.StepsLeft = b - 1
	gd = Fn1801(m, aW, cs)
	a = m.M
	b = m.StepsLeft
	bw = gd
	goto F
bw:
	dQ = base.F64_reinterpret_i64(bp)
	goto bx
R:
	if s != 0 {
		goto by
	}
	cB = 0
bz:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cB)
	goto S
by:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == s {
		C = 1
		goto g
	}
	cu = 0
	B = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if B != fe {
		C = cu
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(s)))
	fg = *(*int32)(unsafe.Add(a, uint32(V)))
	if (ff^fg)&8 != 0 {
		C = cu
		goto g
	}
	if B == 0 {
		C = 1
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fi = base.B2i32(uint32(B) < 3)
	if uint32(B) < 3 {
		goto bA
	}
	aX = fh
bB:
	if aX != 0 {
		goto bC
	}
	cv = 4
bD:
	fj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(B) < 3 {
		goto bE
	}
	aY = fj
bF:
	if aY != 0 {
		goto bG
	}
	cw = 4
bH:
	aZ = cw
	a0 = cv
	a1 = B - 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cy = *(*int32)(unsafe.Add(a, uint32(a0)))
	cz = base.B2i32(cx == cy)
	if cx != cy {
		C = cz
		goto g
	}
	cA = 4
	if a1 != 0 {
		aZ = aZ + cA
		a0 = a0 + cA
		a1 = a1 - 1
		goto bI
	}
	C = cz
g:
	cB = C
	goto bz
bA:
	aX = s + 8
	goto bB
bC:
	cv = aX
	goto bD
bE:
	aY = V + 8
	goto bF
bG:
	cw = aY
	goto bH
bo:
	if t != 0 {
		goto bJ
	}
	cK = 0
bK:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cK)
	goto bp
bJ:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == t {
		E = 1
		goto h
	}
	cD = 0
	D = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if D != fn {
		E = cD
		goto h
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	fp = *(*int32)(unsafe.Add(a, uint32(W)))
	if (fo^fp)&8 != 0 {
		E = cD
		goto h
	}
	if D == 0 {
		E = 1
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fr = base.B2i32(uint32(D) < 3)
	if uint32(D) < 3 {
		goto bL
	}
	a2 = fq
bM:
	if a2 != 0 {
		goto bN
	}
	cE = 4
bO:
	fs = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(D) < 3 {
		goto bP
	}
	a3 = fs
bQ:
	if a3 != 0 {
		goto bR
	}
	cF = 4
bS:
	a4 = cF
	a5 = cE
	a6 = D - 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a4)))
	cH = *(*int32)(unsafe.Add(a, uint32(a5)))
	cI = base.B2i32(cG == cH)
	if cG != cH {
		E = cI
		goto h
	}
	cJ = 4
	if a6 != 0 {
		a4 = a4 + cJ
		a5 = a5 + cJ
		a6 = a6 - 1
		goto bT
	}
	E = cI
h:
	cK = E
	goto bK
bL:
	a2 = t + 8
	goto bM
bN:
	cE = a2
	goto bO
bP:
	a3 = W + 8
	goto bQ
bR:
	cF = a3
	goto bS
bl:
	if uint64(J) < 18446743528248705024 {
		goto bU
	}
	dR = base.F64_convert_i32_s(base.I32_wrap_i64(J))
bV:
	if dF != 0 {
		goto bW
	}
	dS = float64(0)
bX:
	fy = base.F64_eq(dR, dS)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fy)
	an = 1
	goto s
bU:
	dR = base.F64_reinterpret_i64(J)
	goto bV
bW:
	dS = float64(1)
	goto bX
bm:
	a7 = base.I32_wrap_i64(J)
	cL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cL&16 == 0 {
		goto bY
	}
	X = cL
	am = a7
bZ:
	if X&2048 != 0 {
		bx = base.F64_convert_i32_u(int32(uint32(X) >> 16))
		goto G
	}
	fA = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if X&64 != 0 {
		goto b0
	}
	a9 = fA
b1:
	cN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if X&1024 != 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	gh = Fn1803(m, a9, cN)
	a = m.M
	b = m.StepsLeft
	bx = gh
G:
	bq = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if uint64(bq) < 18446743528248705024 {
		goto b3
	}
	dT = base.F64_convert_i32_s(base.I32_wrap_i64(bq))
b4:
	fB = base.F64_eq(bx, dT)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fB)
	an = 1
	goto s
bY:
	cM = 0
	m.StepsLeft = b - 1
	a8 = Fn5955(m, a7, l0)
	a = m.M
	b = m.StepsLeft
	if a8 == cM {
		an = cM
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a8)))
	X = fz
	am = a8
	goto bZ
b0:
	a9 = am + 8
	goto b1
b2:
	m.StepsLeft = b - 1
	gg = Fn1801(m, a9, cN)
	a = m.M
	b = m.StepsLeft
	bx = gg
	goto G
b3:
	dT = base.F64_reinterpret_i64(bq)
	goto b4
bj:
	if uint64(K) < 18446743528248705024 {
		goto b5
	}
	dU = base.F64_convert_i32_s(base.I32_wrap_i64(K))
b6:
	if dG != 0 {
		goto b7
	}
	dV = float64(0)
b8:
	fI = base.F64_eq(dU, dV)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fI)
	ap = 1
	goto r
b5:
	dU = base.F64_reinterpret_i64(K)
	goto b6
b7:
	dV = float64(1)
	goto b8
bk:
	ba = base.I32_wrap_i64(K)
	cO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cO&16 == 0 {
		goto b9
	}
	Y = cO
	ao = ba
ca:
	if Y&2048 != 0 {
		by = base.F64_convert_i32_u(int32(uint32(Y) >> 16))
		goto H
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if Y&64 != 0 {
		goto cb
	}
	bc = fK
cc:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if Y&1024 != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	gj = Fn1803(m, bc, cQ)
	a = m.M
	b = m.StepsLeft
	by = gj
H:
	br = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if uint64(br) < 18446743528248705024 {
		goto ce
	}
	dW = base.F64_convert_i32_s(base.I32_wrap_i64(br))
cf:
	fL = base.F64_eq(by, dW)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fL)
	ap = 1
	goto r
b9:
	cP = 0
	m.StepsLeft = b - 1
	bb = Fn5955(m, ba, l0)
	a = m.M
	b = m.StepsLeft
	if bb == cP {
		ap = cP
		goto r
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	Y = fJ
	ao = bb
	goto ca
cb:
	bc = ao + 8
	goto cc
cd:
	m.StepsLeft = b - 1
	gi = Fn1801(m, bc, cQ)
	a = m.M
	b = m.StepsLeft
	by = gi
	goto H
ce:
	dW = base.F64_reinterpret_i64(br)
	goto cf
bg:
	m.StepsLeft = b - 1
	fR = Fn6521(m, l0, l1, cU, l3)
	a = m.M
	b = m.StepsLeft
	cV = fR
	goto bh
B:
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f7)
	goto b
aY:
	if base.B2i32(base.B2i32(l == -493921239040)|base.B2i32(uint64(e) < 18446743536838639616)|base.B2i32(l == -485331304448) == 0)&base.B2i32(l != -489626271744) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fU
	cX = 0
	cY = c + 8
	m.StepsLeft = b - 1
	fV = Fn6869(m, l0, cX, cY)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		goto cg
	}
	cZ = cX
ch:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	f = cZ
	goto a
cg:
	m.StepsLeft = b - 1
	fW = Fn6521(m, l0, cY, l2, l3)
	a = m.M
	b = m.StepsLeft
	cZ = fW
	goto ch
aZ:
	if uint64(e) < 18446743528248705024 {
		goto ci
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(e))
cj:
	if base.F64_ne(q, q) != 0 {
		goto ck
	}
	aq = base.I32_wrap_i64(d)
	bs = base.I64_reinterpret_f64(q)
	if 9218868437227405312 <= uint64(bs&9223372036854775807) {
		goto I
	}
	o = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if o == 0 {
		goto cl
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = f0 & 8
	dX = float64(0)
	if base.B2i32(base.B2i32(ar != 0) != base.F64_lt(q, dX))|base.F64_eq(q, dX) != 0 {
		goto m
	}
	c0 = base.I32_wrap_i64(int64(uint64(bs)>>52)) & 2047
	if uint32(c0) <= 1022 {
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(o) < 3 {
		goto cm
	}
	be = f1
cn:
	if be != 0 {
		goto co
	}
	Z = 4
cp:
	c1 = o - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(Z+c1<<2)))
	F = base.I32_clz(c2)
	bf = o<<5 - F
	c3 = (c0 - 1022) & 65535
	if bf < c3 {
		goto cq
	}
	if uint32(c3) < uint32(bf) {
		goto m
	}
	c5 = 32
	dH = base.I64_extend_i32_u(c2) << (uint(base.I64_extend_i32_u(F+c5)) % 64)
	c6 = 0
	c7 = c5 - F
	if uint32(bf) <= uint32(c7) {
		bh = c6
		aa = c1
		au = dH
		goto J
	}
	if o == 1 {
		goto cr
	}
	c8 = 2
	bg = o - c8
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(Z+bg<<(uint(c8)%32)))))
	dI = f8<<(uint(base.I64_extend_i32_u(F))%64) | dH
	c9 = 0
	if base.B2i32(bg == c9)|base.B2i32(F == c9) != 0 {
		bh = c6
		aa = bg
		au = dI
		goto J
	}
	da = o - 3
	db = *(*int32)(unsafe.Add(a, uint32(Z+da<<2)))
	bh = base.B2i32(db<<(uint(F)%32) != 0)
	aa = da
	au = int64(uint64(base.I64_extend_i32_u(db))>>(uint(base.I64_extend_i32_u(c7))%64)) | dI
J:
	dJ = bs<<11 | int64(-9223372036854775807-1)
	if uint64(au) < uint64(dJ) {
		goto cs
	}
	if bh|base.B2i32(uint64(dJ) < uint64(au)) != 0 {
		goto m
	}
	dd = 1
	bi = aa<<2 + Z - 4
	de = aa + dd
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = de - 1
	if df == 0 {
		goto cu
	}
	if base.B2i32(uint32(aa-dd) < uint32(o)) == 0 {
		goto cv
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if f2 == 0 {
		bi = bi - 4
		de = df
		goto ct
	}
m:
	if ar != 0 {
		goto cw
	}
	dh = 1
cx:
	G = dh
i:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(G == 0))
	goto b
ci:
	q = bu
	goto cj
ck:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fZ)
	goto b
I:
	if base.F64_gt(q, float64(0)) != 0 {
		goto cy
	}
	dg = 1
cz:
	G = dg
	goto i
cl:
	if base.F64_eq(q, float64(0)) == 0 {
		goto I
	}
	G = 0
	goto i
cm:
	be = aq + 8
	goto cn
co:
	Z = be
	goto cp
cq:
	if ar != 0 {
		goto cA
	}
	c4 = -1
cB:
	G = c4
	goto i
cA:
	c4 = 1
	goto cB
cv:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if ar != 0 {
		goto cC
	}
	dc = -1
cD:
	G = dc
	goto i
cC:
	dc = 1
	goto cD
cu:
	G = 0
	goto i
cy:
	dg = -1
	goto cz
cw:
	dh = -1
	goto cx
a0:
	r = base.F64_reinterpret_i64(d)
	goto a1
a2:
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f3)
	goto b
C:
	if base.F64_gt(r, float64(0)) != 0 {
		goto cE
	}
	dy = 1
cF:
	I = dy
	goto f
a3:
	if base.F64_eq(r, float64(0)) == 0 {
		goto C
	}
	I = 0
	goto f
a4:
	bj = as + 8
	goto a5
a6:
	ab = bj
	goto a7
a8:
	if at != 0 {
		goto cG
	}
	dm = -1
cH:
	I = dm
	goto f
cG:
	dm = 1
	goto cH
bd:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if at != 0 {
		goto cI
	}
	du = -1
cJ:
	I = du
	goto f
cI:
	du = 1
	goto cJ
bc:
	I = 0
	goto f
cE:
	dy = -1
	goto cF
be:
	dz = -1
	goto bf
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bG, b, bH, bI, e, q, i, N, an, O, bJ, C, ao, P, Q, ap int32
	var aq, ar, bK, bL, as, at, bM, t, bN, au, av, bO, bP, bQ, aw, ax int32
	var r, R, bR, bS, ay, az, bT, u, bU, aA, aB, bV, bW, bX, bY, v int32
	var D, bZ, b0, b1, b2, E, aC, b3, b4, b5, aD, b6, b7, b8, b9, aE int32
	var aF, ca, cb, cc, cd, aG, ce, S, aH, T, cf, F, cg, j, U, ch int32
	var ci, cj, ck, cl, aI, w, aJ, cm, cn, aK, aL, aM, co, aN, cp, cq int32
	var cr, aO, aP, aQ, G, cs, V, ct, cu, cv, cw, cx, aR, k, cy, cz int32
	var cA, cB, cC, cD, cE, aS, cF, cG, cH, cI, W, cJ, cK, cL, cM, cN int32
	var cO, aT, cP, cQ, cR, cS, cT, g, X, cU, Y, cV, cW, H, cX, cY int32
	var aU, cZ, c0, aV, Z, aW, c1, c2, aX, c3, c4, aY, c5, aa, c6, c7 int32
	var c8, c9, ab, ac, ad, ae, da, aZ, db, a0, dc, dd, de, df, x, a1 int32
	var I, a2, y, dg, d, af, a3, dh, di, dj, dk, a4, a5, dl, a6, J int32
	var dm, dn, do, dp, a7, a8, a9, dq, dr, ds, ba, dt, o, du, bb, bc int32
	var bd, z, be, A, K, dv, ag, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, f, bf, s, bg, dG, dH, bh, ah, ai, aj, bi, dI, dJ, dK, dL int32
	var dM, bj, bk, dN, dO, ak, dP, dQ, dR, bl, dS, bm, dT, bn, dU, dV int32
	var dW, dX, dY, bo, dZ, h, d0, d1, bp, d2, d3, d4, d5, d6, bq, d7 int32
	var br, bs, n, d8, d9, ea, eb, ec, ed, l, ee, ef, bt int32
	var p, bu, eg, B, bv, eh, L, al, bw, bx, by, bz, bA, am, ei, bB int64
	var bC, bD, ej, bE, bF, ek int64
	_, _ = dY, d6
	bG = m.G0
	b = bG - 96
	m.G0 = b
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bH&7 == 0 {
		goto x
	}
	bt = 1
y:
	m.G0 = b + 96
	m.StepsLeft = c
	return bt
x:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	i = b + 28
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+1480))
	if N == bJ {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(O)+1004))
	if cP != N {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	al = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if base.B2i32(al&16384 == 0) == 0 {
		goto B
	}
	if al&96 == 0 {
		bl = base.I32_wrap_i64(int64(uint64(al) >> 16))
		goto l
	}
	cT = m.G0
	g = cT - 48
	m.G0 = g
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if cU&64 != 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(X+32)))
	dc = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if dc != 0 {
		x = a0
		goto f
	}
	m.StepsLeft = c - 1
	dd = Fn6760(m, l0, i)
	a = m.M
	c = m.StepsLeft
	if dd != 0 {
		goto m
	}
	x = 0
f:
	m.G0 = g + 48
	if x != 0 {
		goto D
	}
	n = 0
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	l = n
a:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	bt = l
	goto y
g:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	l = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
z:
	C = 1
	ao = 16
	P = e + ao
	p = *(*int64)(unsafe.Add(a, uint32(P)))
	Q = base.I32_wrap_i64(p)
	ap = Q & 96
	aq = 0
	if ap != 0 {
		goto G
	}
	ar = aq
H:
	if base.B2i32(ap == aq)&base.B2i32(Q&7 != 6)|ar != 0 {
		l = C
		goto a
	}
	if p&256 != 0 {
		r = e
		R = P
		B = p
		goto h
	}
	if base.B2i32(p&32 == 0) == 0 {
		goto I
	}
	if p&64 == 0 {
		l = C
		goto a
	}
	if p&8 == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	bu = *(*int64)(unsafe.Add(a, uint32(e+48)))
	if bu&-4294967296 == -489626271744 {
		goto J
	}
	at = 0
K:
	bM = m.G0
	t = bM - 16
	m.G0 = t
	m.StepsLeft = c - 1
	Fn5688(m, t+4, as, at)
	a = m.M
	c = m.StepsLeft
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if bN != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ar = Q & ao
	goto H
h:
	if base.B2i32(B&32 == 0) == 0 {
		goto M
	}
	if B&64 == 0 {
		v = r
		D = 0
		goto i
	}
	if B&8 == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(r+48)))
	if bv&-4294967296 == -489626271744 {
		goto N
	}
	az = 0
O:
	bT = m.G0
	u = bT - 16
	m.G0 = u
	m.StepsLeft = c - 1
	Fn5688(m, u+4, ay, az)
	a = m.M
	c = m.StepsLeft
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if bU != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bK = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+41)))
	if bL&128 != 0 {
		r = e
		R = P
		B = p
		goto h
	}
	l = C
	goto a
J:
	at = base.I32_wrap_i64(bu)
	goto K
Q:
	if int32(uint32(bQ)>>7) == 0 {
		l = C
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = aw + 16
	eg = *(*int64)(unsafe.Add(a, uint32(ax)))
	r = aw
	R = ax
	B = eg
	goto h
R:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
L:
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	av = *(*int32)(unsafe.Add(a, uint32(as)+376))
	bO = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if uint32(bO) <= uint32(au) {
		goto R
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+88))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+au*36)+1)))
	m.G0 = t + 16
	goto Q
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	E = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b
	if D != 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E+56)))
	S = ce + 12
n:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	if aH == 0 {
		goto g
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	cf = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	F = b + 56
	cg = m.G0
	j = cg - 16
	m.G0 = j
	U = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if U == T {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+56)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if U != ck {
		goto o
	}
	m.StepsLeft = c - 1
	cl = Fn5435(m, l0, F)
	a = m.M
	c = m.StepsLeft
	G = cl
T:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	V = 0
	if G == V {
		W = V
		goto p
	}
	if D == 0 {
		goto U
	}
	aS = G
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 52
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(aS) | -498216206336
	m.StepsLeft = c - 1
	cG = Fn6838(m, l0, i, l2, b - -64, 12)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	W = cG
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if W == 0 {
		l = T
		goto a
	}
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aT)
	l = aT
	goto a
M:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+41)))
	v = r
	D = int32(uint32(bS) >> 7)
	goto i
N:
	az = base.I32_wrap_i64(bv)
	goto O
W:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = bY
	D = int32(uint32(bX) >> 7)
	goto i
X:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ay)+376))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if uint32(bV) <= uint32(aA) {
		goto X
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aA*36)+1)))
	m.G0 = u + 16
	goto W
S:
	aC = b + 8
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if b3&32 == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+32)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+41)))
	if b5&64 == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(E+56)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+536))
	if b6 != 0 {
		goto Y
	}
	m.StepsLeft = c - 1
	b7 = Fn6632(m, l0, aC, 67, 1)
	a = m.M
	c = m.StepsLeft
	if b7 == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+56)))
	aE = b9
Z:
	S = aE + 800
	goto n
q:
	aF = *(*int32)(unsafe.Add(a, uint32(E+56)))
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+528))
	if ca != 0 {
		goto aa
	}
	m.StepsLeft = c - 1
	cb = Fn6632(m, l0, aC, 66, 1)
	a = m.M
	c = m.StepsLeft
	if cb == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+56)))
	aG = cd
ab:
	S = aG + 788
	goto n
Y:
	aE = aD
	goto Z
aa:
	aG = aF
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aI == 45 {
		goto ad
	}
	w = aI
ae:
	if base.B2i32(28 <= uint32(w))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(w)%32))&1 == 0) != 0 {
		goto ac
	}
	aJ = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cn = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[35])))
	m.StepsLeft = c - 1
	aK = Fn5881(m, l0, 25377512, cm, U, cn, aJ)
	a = m.M
	c = m.StepsLeft
	aL = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM
	if aK != 0 {
		goto af
	}
	aO = aJ
	aP = aM
	aQ = aL
ag:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	G = aO
	goto T
ad:
	w = 2
	goto ae
af:
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	aN = 0
	m.StepsLeft = c - 1
	cp = Fn1633(m, l0, w, base.B2i32(co != aN), j+12, aN)
	a = m.M
	c = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = cp
	aP = cr
	aQ = cq
	goto ag
U:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = F
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[15])))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+236))
	cx = m.G0
	aR = 16
	k = cx - aR
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 48
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cy
	m.StepsLeft = c - 1
	cz = Fn6838(m, l0, b+40, k+12, b - -64, 0)
	a = m.M
	c = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	m.G0 = k + aR
	cC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cz == 0 {
		W = V
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aS = cE
	goto V
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = d7 + 16
	ek = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(br))) = ek&bE | bF
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bs)
	n = bs
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bo = 8
	dZ = m.G0
	h = dZ - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ej = *(*int64)(unsafe.Add(a, uint32(b+bo)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + bo | 4
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ej
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d0
	d1 = 599
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(d1)
	bp = h + 4
	m.StepsLeft = c - 1
	d2 = Fn7000(m, l0, i, l2, h+24, bp)
	a = m.M
	c = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	if d2 != 0 {
		goto ah
	}
ai:
	bq = 0
aj:
	m.G0 = h + 48
	if bq == 0 {
		goto ak
	}
	bE = 4294959103
	bF = -541165871104
	goto r
al:
	bD = base.I64_extend_i32_u(ak) | -489626271744
	goto s
l:
	bC = base.I64_extend_i32_u(bl)&65535 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + bm | 4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	dT = 599
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	bn = b + 44
	m.StepsLeft = c - 1
	dU = Fn7000(m, l0, i, l2, b+72, bn)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	if dU != 0 {
		goto am
	}
an:
	n = 0
	goto b
D:
	dP = *(*int32)(unsafe.Add(a, uint32(x)+52))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(dQ)+28)))
	bl = dR
	goto l
ao:
	if base.B2i32(L&1024 == 0) == 0 {
		goto ap
	}
	if L&4096 != 0 {
		goto t
	}
	bB = *(*int64)(unsafe.Add(a, uint32(e+40)))
	if bB&-4294967296 == -523986010112 {
		goto t
	}
	bk = base.I32_wrap_i64(bB)
	if bk != 0 {
		ak = bk
		goto aq
	}
t:
	dN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+448))
	ak = dO
aq:
	if ak != 0 {
		goto al
	}
	n = 0
	goto b
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+1212))
	if N != cQ {
		l = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	L = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if L&8192 == 0 {
		goto ao
	}
	n = 1
	goto b
B:
	n = 1
	goto b
ar:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
m:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de+32)))
	x = df
	goto f
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	H = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = cX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	cY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cY
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU+16))))
	if cZ&8 != 0 {
		goto as
	}
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + 12
	ab = c0
	ac = l0 + 24
	ad = 0
u:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Y
	if Y != 0 {
		goto au
	}
	aZ = 0
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	if ae != 0 {
		goto aw
	}
ax:
	if ad != 0 {
		goto m
	}
	x = 0
	goto f
ay:
	aV = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV
	Z = base.I32_wrap_i64(bw)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Z
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aW
	if Z == 0 {
		goto az
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn5688(m, g+32, c1, Z)
	a = m.M
	c = m.StepsLeft
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if c2 == 0 {
		goto ar
	}
	bx = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bx
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+376))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)+372))
	*(*int64)(unsafe.Add(a, uint32(g))) = bx
	m.StepsLeft = c - 1
	aY = Fn3242(m, c3, l0, c4+8, g, i)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(c5+32)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+41)))
	if c6&236 != 0 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = c7 | 16384
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = c9
	ac = c8
	ad = aY
	goto u
as:
	bw = *(*int64)(unsafe.Add(a, uint32(aU+48)))
	if bw&-4294967296 == -489626271744 {
		goto ay
	}
	goto at
az:
	ab = aW
	ac = aV
	ad = 0
	goto u
au:
	da = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZ = da
	goto av
aw:
	db = *(*int32)(unsafe.Add(a, uint32(ae)+792))
	*(*int32)(unsafe.Add(a, uint32(ae)+792)) = db - 1
	goto ax
ap:
	a1 = 0
	by = *(*int64)(unsafe.Add(a, uint32(e+40)))
	if by&-4294967296 != -523986010112 {
		goto aA
	}
	I = a1
aB:
	if L&7 == 4 {
		goto aC
	}
	a2 = 2
aD:
	y = 0
	dg = m.G0
	d = dg - 128
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25954156
	af = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 | a3
	if a2 == a3 {
		goto aE
	}
	m.StepsLeft = c - 1
	di = Fn1158(m, d+12, 8628268)
	a = m.M
	c = m.StepsLeft
	if di == 0 {
		o = y
		goto d
	}
aF:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dj&16 == 0 {
		goto aG
	}
	a5 = I
aH:
	m.StepsLeft = c - 1
	dl = Fn1104(m, d+12, a5)
	a = m.M
	c = m.StepsLeft
	if dl == 0 {
		o = y
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if a6 == J {
		goto aI
	}
	a7 = a6 - J
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if dq == 1 {
		goto aJ
	}
	m.StepsLeft = c - 1
	ds = Fn6721(m, a9, a8+J<<1, a7)
	a = m.M
	c = m.StepsLeft
	ba = ds
aK:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dt
	o = ba
d:
	du = *(*int32)(unsafe.Add(a, uint32(d)+116))
	switch du - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
j:
	m.G0 = d + 128
	if o == 0 {
		n = a1
		goto b
	}
	bz = base.I64_extend_i32_u(o) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	z = 3
	be = e + 40
	bA = *(*int64)(unsafe.Add(a, uint32(be)))
	if uint64(bA) < 18446743571198377984 {
		goto e
	}
	A = base.I32_wrap_i64(bA)
	K = A & -1048576
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	if dv != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(K)+32))
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if dw == 0 {
		goto e
	}
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(dx)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if dy == 1 {
		goto aN
	}
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	Fn3508(m, dD, A, dF)
	a = m.M
	c = m.StepsLeft
e:
	am = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, uint32(be))) = am
	if uint64(am) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am)&-1048576)))
	if f == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bf != e {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(z) < uint32(s) {
		goto aP
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bh = dH + s
	if uint32(bh) < uint32(z) {
		goto k
	}
	ah = 4
	ai = bh
aQ:
	if uint32(z) < uint32(s) {
		goto aR
	}
	aj = s
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aj
	if uint32(ah) < uint32(ai) {
		goto aT
	}
	bi = ah
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bi - aj
aV:
	bj = e + 16
	ei = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = ei&4294966271 | -541165879296
	bD = bz
	goto s
aA:
	I = base.I32_wrap_i64(by)
	goto aB
aC:
	a2 = 1
	goto aD
aE:
	m.StepsLeft = c - 1
	dh = Fn1158(m, d+12, 8628273)
	a = m.M
	c = m.StepsLeft
	if dh != 0 {
		goto aF
	}
	o = y
	goto d
aG:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	a4 = Fn5955(m, I, dk)
	a = m.M
	c = m.StepsLeft
	if a4 == 0 {
		o = y
		goto d
	}
	a5 = a4
	goto aH
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[15])))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+448))
	o = dp
	goto d
aJ:
	m.StepsLeft = c - 1
	dr = Fn6720(m, a9, J+a8, a7)
	a = m.M
	c = m.StepsLeft
	ba = dr
	goto aK
w:
	m.StepsLeft = c - 1
	Fn1062(m, bd)
	a = m.M
	c = m.StepsLeft
	goto j
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bc == af {
		goto j
	}
	bd = bc
	goto w
aL:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bb != af {
		bd = bb
		goto w
	}
	goto j
aN:
	dz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+68))
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB+172)))
	if dA != dC {
		goto e
	}
	goto aO
aW:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aV
k:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dI != 1 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dJ != 0 {
		goto c
	}
	if bf != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = e
	dL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dL) < uint32(dM) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto c
aP:
	bg = 4
	if uint32(bg) < uint32(s) {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ah = bg
	ai = dG + s
	goto aQ
aR:
	aj = z
	goto aS
aT:
	bi = ai
	goto aU
aX:
	m.StepsLeft = c - 1
	dK = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if dK == 0 {
		goto aW
	}
	goto aY
aZ:
	bE = 4294950911
	bF = -541165862912
	goto r
am:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dX == 0 {
		goto aZ
	}
	m.StepsLeft = c - 1
	dY = Fn1070(m, bn, l0, i, l2)
	a = m.M
	c = m.StepsLeft
	goto an
ah:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d5 == 0 {
		bq = 1
		goto aj
	}
	m.StepsLeft = c - 1
	d6 = Fn1070(m, bp, l0, i, l2)
	a = m.M
	c = m.StepsLeft
	goto ai
ak:
	n = 0
	goto b
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bO, b, bP, O, an, bQ, bR, P, q, ao, bS, g, bT, ap, bU, bV int32
	var bW, Q, bX, aq, bY, bZ, R, ar, b0, as, k, b1, b2, S, at, b3 int32
	var T, U, au, av, b4, aw, b5, h, b6, ax, V, ay, b7, az, r, aA int32
	var W, aB, b8, b9, aC, aD, X, aE, ca, Y, Z, aF, cb, aG, aH, cc int32
	var s, cd, ce, aa, cf, aI, cg, l, n, d, aJ, ab, aK, aL, aM, ac int32
	var aN, aO, aP, ad, aQ, aR, aS, t, aT, aU, u, v, w, ae, i, aV int32
	var f, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, ch, x, y, z, A, B, j, o, af, ci, bd, ag, p, e int32
	var be, bf, C, bg, bh, bi, bj, bk, ah, bl, bm, bn, bo, bp, ai, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, D, E, F, G, H, bB int32
	var bC, aj, bD, cj, ck, I, cl, cm, bE, cn, co, ak, cp, bF, bG, al int32
	var bH, cq, bI, bJ, bK, am, bL, cr, J, cs, ct, K, cu, cv, L, cw int32
	var cx, bM, cy, bN, N int64
	bO = m.G0
	b = bO - 32
	m.G0 = b
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(bP)+288))
	an = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if uint32(l1) < uint32(an) {
		goto k
	}
	cr = m.G0
	J = cr - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(J))) = l1
	m.StepsLeft = c - 1
	cs = Fn10873(m, 8584077, J)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cs
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cv = m.G0
	L = cv - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(L))) = V
	m.StepsLeft = c - 1
	cw = Fn10873(m, 8584077, L)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cw
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587398
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ct = m.G0
	K = ct - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(K))) = P
	m.StepsLeft = c - 1
	cu = Fn10873(m, 8584077, K)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+l1<<2)))
	P = bR & 16777215
	q = *(*int32)(unsafe.Add(a, uint32(O)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(ao) <= uint32(P) {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	g = *(*int32)(unsafe.Add(a, uint32(bS+P<<2)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if bT != 1 {
		goto n
	}
	ap = g + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)+164))
	switch bU {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	Q = ap | 2
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bX
	aq = Q & 3
	if uint32(aq) < 2 {
		R = 1
		goto f
	}
	if aq != 3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = R
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(b0) < uint32(as+k) {
		goto t
	}
	S = as
u:
	if k != 0 {
		goto v
	}
	aw = S
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aw + k
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b5)+292))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if uint32(l1) < uint32(ax) {
		goto m
	}
	V = l1 - ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if uint32(ay) <= uint32(V) {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	az = b + 24
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aA) <= uint32(l1) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8587398
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bZ
	R = 1
	goto f
q:
	bV = *(*int32)(unsafe.Add(a, uint32(ap)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	Q = bW<<2 | 1
	goto r
s:
	bY = *(*int32)(unsafe.Add(a, uint32(Q&-4)+4))
	R = base.B2i32(uint32(bY) < 2)
	goto f
h:
	m.G0 = b + 32
	m.StepsLeft = c
	return bL
t:
	m.StepsLeft = c - 1
	b1 = Fn11044(m, l2, k, 32)
	a = m.M
	c = m.StepsLeft
	if b1 == 0 {
		bL = 0
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = b2
	goto u
v:
	at = 3
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = ar
	U = b3 + S<<(uint(at)%32)
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cx = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(U))) = cx
	au = 8
	av = T + au
	if uint32(av) < uint32(ar+k<<(uint(at)%32)) {
		T = av
		U = U + au
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = b4
	goto w
z:
	ce = *(*int32)(unsafe.Add(a, uint32(b7+V<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + cf
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aI = 0
	cg = m.G0
	l = cg - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == d {
		i = aI
		goto a
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ab = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aK = aJ & 255
	if 0 <= aJ {
		goto A
	}
	if ab == n {
		i = ab
		goto a
	}
	aL = aK & 127
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ac = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aN = aM & 255
	if 0 <= aM {
		goto B
	}
	if ac == n {
		i = ac
		goto a
	}
	aO = aN<<7&16256 | aL
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	ad = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aQ = aP & 255
	if 0 <= aP {
		goto C
	}
	if ad == n {
		i = ad
		goto a
	}
	aR = aQ<<14&2080768 | aO
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	t = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	aT = aS & 255
	if 0 <= aS {
		goto D
	}
	if t == n {
		i = t
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 5
	if 15 < uint32(aU) {
		i = t
		goto a
	}
	ae = aT<<21&266338304 | aU<<28 | aR
E:
	if ae != 0 {
		i = ae
		goto a
	}
	am = 1
i:
	m.G0 = l + 16
	bL = am
	goto h
F:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8618398
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8612771
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cc = m.G0
	s = cc - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	m.StepsLeft = c - 1
	cd = Fn10873(m, 8584077, s)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cd
	base.Wasm_trap_unreachable()
	for {
	}
x:
	W = l1 - aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if uint32(aB) <= uint32(W) {
		goto I
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+324)))
	if b8 == 0 {
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	aC = b9 + W<<3
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+316))
	if uint32(aD) < uint32(X) {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+320))
	if uint32(ca) < uint32(aE) {
		goto j
	}
	Y = aE - X
	Z = aD - X
	if uint32(Y) < uint32(Z) {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(cb) < uint32(Y) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = Y - Z
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto J
	}
	aH = 1
K:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aH
	goto z
J:
	aH = aG + Z
	goto K
a:
	aV = 0
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aY = aX & 255
	if 0 <= aX {
		goto M
	}
	a0 = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = aY & 127
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	a3 = a2 & 255
	if 0 <= a2 {
		goto N
	}
	a4 = f + 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = a3<<7&16256 | a1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	a7 = a6 & 255
	if 0 <= a6 {
		goto O
	}
	a8 = f + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = a7<<14&2080768 | a5
	ba = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	bb = ba & 255
	if 0 <= ba {
		goto P
	}
	bc = f + 5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	B = bc
	j = bb<<21&266338304 | ch<<28 | a9
Q:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	af = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bM = base.I64_extend_i32_u(o)
	if 12 <= uint32(o-105) {
		goto R
	}
	bN = 1
	N = bM<<(uint(bN)%64) | bN
g:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cm) < uint32(bE+j) {
		goto S
	}
	ak = bE
T:
	if j != 0 {
		goto U
	}
	bI = ak
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bI + j
	bJ = 1
	bK = aV + bJ
	if bK != i {
		aV = bK
		goto L
	}
	am = bJ
	goto i
c:
	ae = int32(int64(v<<(uint(u)%32)) | int64(w))
	goto E
A:
	u = 0
	v = aK
	w = aI
	goto c
B:
	u = 7
	v = aN
	w = aL
	goto c
C:
	u = 14
	v = aQ
	w = aO
	goto c
D:
	u = 21
	v = aT
	w = aR
	goto c
d:
	B = x
	j = int32(int64(y<<(uint(A)%32)) | int64(z))
	goto Q
M:
	aZ = 0
	x = aW
	y = aY
	z = aZ
	A = aZ
	goto d
N:
	x = a0
	y = a3
	z = a1
	A = 7
	goto d
O:
	x = a4
	y = a7
	z = a5
	A = 14
	goto d
P:
	x = a8
	y = bb
	z = a9
	A = 21
	goto d
W:
	ck = m.G0
	I = ck - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	m.StepsLeft = c - 1
	cl = Fn10873(m, 8584077, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = cl
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if !(uint32(o-99) < 2) {
		N = bM << 1
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if af == ci {
		goto X
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bd&192 == 64 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = B + 2
		N = base.I64_extend_i32_u(bd<<1|base.B2i32(o == 99)) & 255
		goto g
	}
X:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == e {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bf = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	C = be & 127
	bg = base.I32_extend8_s(be)
	if 0 <= bg {
		goto Y
	}
	if bf == p {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bi = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = 7
	bk = bh & 127
	ah = bk<<(uint(bj)%32) | C
	bl = base.I32_extend8_s(bh)
	if 0 <= bl {
		goto Z
	}
	if bi == p {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bn = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = 14
	bp = bm & 127
	ai = bp<<(uint(bo)%32) | ah
	bq = base.I32_extend8_s(bm)
	if 0 <= bq {
		goto aa
	}
	if bn == p {
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bs = e + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = 21
	bu = br & 127
	bv = bu<<(uint(bt)%32) | ai
	bw = base.I32_extend8_s(br)
	if 0 <= bw {
		goto ab
	}
	if bs == p {
		goto b
	}
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 5
	if bx < 0 {
		goto b
	}
	by = bx & 255
	bz = 112
	bA = by << 28
	if by&bz != bA>>31&bz {
		goto b
	}
	bC = bA | bv
ac:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bC
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(bD) <= uint32(aj) {
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(cj+aj<<2))))
	N = base.I64_extend_i32_u(base.B2i32(o == 99)) | cy<<9 | 200
	goto g
e:
	if uint32(D) < 64 {
		goto ad
	}
	bB = int32(int64((F|-128)<<(uint(H)%32)) | int64(G))
ae:
	bC = bB
	goto ac
Y:
	D = bg
	E = C
	F = C
	G = ag
	H = ag
	goto e
Z:
	D = bl
	E = ah
	F = bk
	G = C
	H = bj
	goto e
aa:
	D = bq
	E = ai
	F = bp
	G = ah
	H = bo
	goto e
ab:
	D = bw
	E = bv
	F = bu
	G = ai
	H = bt
	goto e
ad:
	bB = E
	goto ae
S:
	m.StepsLeft = c - 1
	cn = Fn11044(m, l2, j, 32)
	a = m.M
	c = m.StepsLeft
	if cn != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		ak = co
		goto T
	}
	am = 0
	goto i
U:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	bF = 3
	bG = cp + ak<<(uint(bF)%32)
	al = bG
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(al))) = N
	bH = al + 8
	if uint32(bH) < uint32(bG+j<<(uint(bF)%32)) {
		al = bH
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bI = cq
	goto V
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, b3, c, b4, f, aM, aN, X, b5, b6, b7, i, aO, b8, aP, b9 int32
	var ca, cb, cc, cd, ce, g, Y, cf, aQ, cg, aR, aS, ch, ci, aT, aU int32
	var cj, ck, p, h, cl, cm, cn, aV, co, aW, aX, cp, aY, aZ, cq, d int32
	var cr, cs, ct, cu, cv, cw, cx, cy, a0, cz, a1, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, j, q, r, a2, Z, cM, aa, ab, s int32
	var a3, cN, a4, D, x, a5, ac, cO, a6, a7, a8, y, t, E, a9, ad int32
	var ba, bb, bc, bd, be, ae, bf, F, L, bg, l, cP, bh, af, cQ, ag int32
	var cR, bi, cS, cT, cU, cV, cW, cX, cY, N, ah, cZ, ai, bj, bk, aj int32
	var G, c0, ak, c1, bl, H, O, bm, bn, al, bo, bp, c2, n, u, I int32
	var z, A, c3, c4, bq, br, c5, c6, c7, c8, c9, bs, P, am, da, db int32
	var dc, bt, bu, dd, e, J, bv, an, ao, de, df, dg, ap, aq, ar, bw int32
	var bx, by, as, bz, at, bA, dh, bB, bC, au, av, di, dj, dk, bD, dl int32
	var k, dm, bE, bF, K, dn, aw, v, ax, do, dp, bG, bH, dq, dr, ds int32
	var dt, du, dv, ay, az, bI, bJ, dw, dx, bK, dy, bL, dz, aA, aB, bM int32
	var bN, B, aC, dA, dB, aD, Q, bO, dC, R, bP, S, bQ, T, aE, bR int32
	var dD, dE, aF, dF, bS, dG, dH, bT, U, bU, bV, dI, bW, bX, aG, bY int32
	var C, dJ, dK, dL, dM, bZ, dN, dO, aH, aI, dP, dQ, V, b0, aJ, dR int32
	var dS, aK int32
	var b1, b2, aL, dT, o, w, dU, dV, dW int64
	W = 0
	b3 = m.G0
	c = b3 - 176
	m.G0 = c
	if uint32(l1) <= 1 {
		goto w
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if b1&-4294967296 != -498216206336 {
		goto x
	}
	X = base.I32_wrap_i64(b1)
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == 25520392 {
		goto y
	}
	i = X
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if b8&48 != 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if b9 != 25437567 {
		goto B
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+672))
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cb == cd {
		goto C
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+9)))
	if ce != 0 {
		p = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if g == 0 {
		p = g
		goto b
	}
	Y = g & -1048576
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cf != 0 {
		p = g
		goto b
	}
	aQ = Y - -64
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(g)>>6)&16380-256)))))
	aR = int32(uint32(g) >> 3)
	if int32(uint32(cg)>>(uint(aR)%32))&1 != 0 {
		p = g
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)+8))))
	if ch != 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if ci == 1 {
		p = g
		goto b
	}
	aT = 1
	aU = aR&131071 + aT
	cj = 0
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(aU)>>3)&32764-256)))))
	if int32(uint32(ck)>>(uint(aU)%32))&aT == cj {
		p = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	p = g
b:
	h = p
c:
	if h != 0 {
		goto E
	}
F:
	if h != 0 {
		goto G
	}
H:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l0 + 12
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = co
	m.StepsLeft = b - 1
	Fn11038(m, l0, 384, aV, 3)
	a = m.M
	b = m.StepsLeft
	aJ = W
i:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	aK = aJ
j:
	m.G0 = c + 176
	m.StepsLeft = b
	return aK
w:
	b4 = m.G0
	f = b4 - 144
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 2
	aM = f + 96
	m.StepsLeft = b - 1
	Fn1068(m, aM, f+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aN = f + 48
	m.StepsLeft = b - 1
	Fn1068(m, aN, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(f))) = 8440739
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 144
	aK = W
	goto j
x:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 384, 0, 3)
	a = m.M
	b = m.StepsLeft
	aK = W
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aW
	aX = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aX
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 34359738368
	aY = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aY
	aZ = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aZ
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if b2&-4294967296 == -489626271744 {
		goto I
	}
	cq = m.G0
	d = cq - 16
	m.G0 = d
	aL = *(*int64)(unsafe.Add(a, uint32(l2+24)))
	if aL&-4294967296 == -498216206336 {
		goto J
	}
	o = aL
K:
	w = o & -4294967296
	if w != -541165879296 {
		goto L
	}
	m.StepsLeft = b - 1
	cv = Fn1778(m, l0, base.I32_wrap_i64(o), 0)
	a = m.M
	b = m.StepsLeft
	j = cv
a:
	m.G0 = d + 16
	q = j
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	if q != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
O:
	V = 0
l:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b0 == aZ {
		aJ = V
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	aJ = V
	goto i
y:
	aW = X
	goto k
A:
	h = i
	goto c
B:
	h = i
	goto c
C:
	h = i
	goto c
D:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	h = g
	goto c
E:
	if h != i {
		i = h
		goto z
	}
	goto F
G:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn == 25520392 {
		aW = h
		goto k
	}
	goto H
I:
	q = base.I32_wrap_i64(b2)
	goto M
P:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[15])))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+1300))
	j = cL
	goto a
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	j = 0
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cr
	m.StepsLeft = b - 1
	cs = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto Q
	}
	dT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	o = dT
	goto K
R:
	if uint64(o) <= 18446743528248705023 {
		goto S
	}
	if w <= -493921239041 {
		goto T
	}
	if w != -493921239040 {
		goto U
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cA
	m.StepsLeft = b - 1
	cB = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	j = cB
	goto a
L:
	if w != -489626271744 {
		goto R
	}
	j = base.I32_wrap_i64(o)
	goto a
S:
	m.StepsLeft = b - 1
	cw = Fn1790(m, l0, base.F64_reinterpret_i64(o), 10)
	a = m.M
	b = m.StepsLeft
	j = cw
	goto a
m:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[15])))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+2112))
	j = cG
	goto a
T:
	if w == -532575944704 {
		goto P
	}
	if w != -515396075520 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[15])))
	if base.I32_wrap_i64(o) != 0 {
		goto V
	}
	a0 = 544
W:
	cz = *(*int32)(unsafe.Add(a, uint32(cy+a0)))
	j = cz
	goto a
V:
	a0 = 1876
	goto W
U:
	if w != -485331304448 {
		goto m
	}
	a1 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, a1)
	a = m.M
	b = m.StepsLeft
	j = a1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	goto O
X:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aH = dN
	aI = dO
	goto e
N:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if cM&16 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aa = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ab
	if aa == 0 {
		aH = r
		aI = ab
		goto e
	}
	s = aa
	a3 = ab
Z:
	cN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a4&64 != 0 {
		goto aa
	}
	D = cN
ab:
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a4&1024 != 0 {
		goto ac
	}
	if x == 0 {
		goto n
	}
	a8 = D + x<<1
	y = x
	t = D
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(E) < 128 {
		F = y
		L = t
		goto f
	}
	if E&63488 != 55296 {
		goto ae
	}
	a9 = 56320
	if E&a9 != a9 {
		goto af
	}
ag:
	F = y + 2
	L = t
f:
	bg = L + 2
	if uint32(bg) < uint32(a8) {
		y = F
		t = bg
		goto ad
	}
	l = F
ah:
	if l != 0 {
		goto ai
	}
n:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bk = 0
	aj = cP
	G = s
aj:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ak = c0 + bk
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ak
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if bl&64 != 0 {
		goto ak
	}
	H = c1
al:
	if aj != 0 {
		goto am
	}
	O = 1
an:
	bm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bl&1024 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ak
	if H != 0 {
		goto ap
	}
	al = 2
aq:
	bo = c + 164
	bp = c + 172
	c2 = m.G0
	n = c2 - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, uint32(bo)))
	I = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.StepsLeft = b - 1
	Fn322(m, n+8, al, u, O, I)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A != u {
		goto ar
	}
	bq = z
	br = u
as:
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = n + 16
at:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + bs | 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bs
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	am = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = P
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)+160))
	dc = *(*int32)(unsafe.Add(a, uint32(db+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if bu != 0 {
		goto au
	}
	bW = am
	bX = P
av:
	aG = 0
	m.StepsLeft = b - 1
	bY = Fn1191(m, l0, bX, bW, aG)
	a = m.M
	b = m.StepsLeft
	if bY == aG {
		C = aG
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bY) | -498216206336
	C = 1
d:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8637672
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bZ == am {
		V = C
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	V = C
	goto l
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Z
	s = q
	a3 = Z
	goto Z
aa:
	D = s + 8
	goto ab
ai:
	m.StepsLeft = b - 1
	bh = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto aw
	}
	ai = bh
	bj = s
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ai
	bk = l
	aj = ai
	G = bj
	goto aj
ac:
	if x == 0 {
		goto n
	}
	a5 = x
	ac = D
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a6 = a5 + int32(uint32(cO)>>7)
	a7 = ac + 1
	if uint32(a7) < uint32(x+D) {
		a5 = a6
		ac = a7
		goto ay
	}
	l = a6
	goto ah
az:
	F = y + 2
	L = t
	goto f
o:
	be = bb
	ae = int32(uint32(bc) >> 11)
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = be + 1
	if ae != 0 {
		be = bf
		ae = int32(uint32(ae) >> 5)
		goto aA
	}
	F = bf
	L = bd
	goto f
ae:
	bb = y
	bc = E
	bd = t
	goto o
aB:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ba&64512 != 56320 {
		goto az
	}
	bb = y - 1
	bc = E<<10 + ba - 56613888
	bd = ad
	goto o
af:
	ad = t + 2
	if ad != a8 {
		goto aB
	}
	goto ag
aw:
	af = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if af&1 == 0 {
		goto aC
	}
	ag = af & -2
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	bi = 0
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS+172)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+968))
	if cV != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, cR+832)
	a = m.M
	b = m.StepsLeft
	switch bi {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+73)) = uint8(cQ)
	aH = r
	aI = a3
	goto e
aG:
	if ah == 0 {
		goto X
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ai = ah
	bj = cZ
	goto ax
p:
	goto aG
g:
	ah = 0
	goto p
h:
	if N != 0 {
		ah = N
		goto p
	}
	if ag == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, ag)
	a = m.M
	b = m.StepsLeft
	goto g
aD:
	m.StepsLeft = b - 1
	cY = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	N = cY
	goto h
aF:
	m.StepsLeft = b - 1
	cX = Fn1064(m, bi, l)
	a = m.M
	b = m.StepsLeft
	N = cX
	goto h
aE:
	m.StepsLeft = b - 1
	cW = Fn1063(m, l, 1)
	a = m.M
	b = m.StepsLeft
	N = cW
	goto h
ak:
	H = G + 8
	goto al
am:
	O = aj
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ak
	if H != 0 {
		goto aH
	}
	bn = 1
aI:
	m.StepsLeft = b - 1
	Fn317(m, bn, c+164, O, c+172)
	a = m.M
	b = m.StepsLeft
	goto at
aH:
	bn = H
	goto aI
ap:
	al = H
	goto aq
aJ:
	m.StepsLeft = b - 1
	Fn226(m, z, I, I, 21522396)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn226(m, A, u, u, 21522412)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if uint32(u) < uint32(A) {
		goto aK
	}
	if uint32(I) < uint32(z) {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn323(m, n, al+A<<1, u-A, O+z, I-z)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = c3 + z
	br = c4 + A
	goto as
au:
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	e = c + 24
	J = dd
	bv = bu << 4
	an = P
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+136))
	de = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ao != de {
		U = an
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = 0
	if ao == ap {
		at = ap
		goto r
	}
	aq = df
	ar = dg
	bw = ao
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bx == by {
		goto aN
	}
	at = bx - by
r:
	if at != 0 {
		U = an
		goto q
	}
	bA = J + 12
	dh = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if bB < 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l0
	au = c + 172
	m.StepsLeft = b - 1
	Fn5282(m, c+164, l0, bB, 8637760)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+164))
	di = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+88))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+796))
	if dk != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = av
	az = 0
	if av == az {
		C = az
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bA)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if bJ != 0 {
		goto aR
	}
aS:
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+124)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bK == dy {
		goto aT
	}
	bS = bK
aU:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(dG+bS<<3))) = dU | -498216206336
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bT = dH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bT
	U = bT
q:
	bU = 16
	bV = bv - bU
	if bV != 0 {
		J = J + bU
		bv = bV
		an = U
		goto aL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bW = dI
	bX = U
	goto av
aN:
	as = 1
	bz = bw - as
	if bz != 0 {
		aq = aq + as
		ar = ar + as
		bw = bz
		goto aM
	}
	at = ap
	goto r
aO:
	bC = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, bC, 1)
	a = m.M
	b = m.StepsLeft
	C = bC
	goto d
aP:
	bD = 0
	dl = m.G0
	k = dl - 16
	m.G0 = k
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	bE = *(*int32)(unsafe.Add(a, uint32(dm)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+248))
	*(*int32)(unsafe.Add(a, uint32(bE)+248)) = bD
	if bF == bD {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(au)))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+1100))
	if 1 < dn {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K)+160))
	*(*int32)(unsafe.Add(a, uint32(K)+160)) = aw + 1
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+84))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1304)))
	if do != 0 {
		ay = aw
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if dp == 4 {
		ay = aw
		goto t
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+1304)) = uint8(bG)
	bH = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v + bH
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bF
	dq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(v)+88))
	m.StepsLeft = b - 1
	Fn5501(m, dr, v, k+bH)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+1304)) = uint8(du)
	dv = *(*int32)(unsafe.Add(a, uint32(K)+160))
	ay = dv - bG
t:
	*(*int32)(unsafe.Add(a, uint32(K)+160)) = ay
s:
	m.G0 = k + 16
	goto aQ
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(av+16)))
	dx = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	base.MemoryCopy(m, dw, dx, bJ)
	goto aS
aT:
	bL = c + 48
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dz == bL {
		aD = 16
		goto aV
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA == 0 {
		goto aW
	}
	if 134217727 < uint32(aA) {
		B = 0
		goto u
	}
	aB = 1
	bM = aA << (uint(aB) % 32)
	bN = bM << 3
	B = base.B2i32(7 < uint32(aB<<(uint(0-base.I32_clz(bN-aB))%32)-bN)) | bM
u:
	if B == 0 {
		goto aX
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dB != bL {
		goto aY
	}
	aD = B
aV:
	m.StepsLeft = b - 1
	Q = Fn163(m, e, aD)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto aZ
	}
a0:
	aF = base.B2i32(Q != 0)
v:
	if aF == 0 {
		C = az
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bS = dF
	goto aU
aY:
	m.StepsLeft = b - 1
	S = Fn163(m, e, B)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto a1
	}
a2:
	aF = base.B2i32(S != 0)
	goto v
aW:
	B = 1
	goto u
aX:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC&1 != 0 {
		goto a3
	}
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+74)) = uint8(dA)
a4:
	aF = 0
	goto v
a3:
	m.StepsLeft = b - 1
	Fn6732(m, aC&-2)
	a = m.M
	b = m.StepsLeft
	goto a4
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = R + bO
	if !(uint32(bP) < uint32(bO+dC<<3)) {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = aD
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
		goto a0
	}
	dV = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(R+Q))) = dV
	R = R + 8
	goto a5
a1:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = 0
	aE = bQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = T + bQ
	dD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(uint32(bR) < uint32(aE+dD<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, aE)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
		goto a2
	}
	dW = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(T+S))) = dW
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = T + 8
	aE = dE
	goto a6
}
func Fn7285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aT, d, aU, h, Z, aa, H, ab, aV, aW, ac, aX, ad, aY, ae int32
	var aZ, af, a0, a1, a2, l, a3, c, i, n, a4, I, ag, a5, J, a6 int32
	var a7, p, ah, a8, ai, a9, K, e, L, ba, bb, N, bc, bd, q, aj int32
	var be, ak, bf, g, al, bg, bh, k, bi, O, P, bj, am, bk, bl, bm int32
	var bn, bo, bp, an, Q, ao, ap, aq, bq, br, R, ar, S, bs, bt, bu int32
	var bv, bw, T, bx, as, U, by, bz, bA, at, bB, bC, bD, bE, j, au int32
	var bF, bG, r, av, bH, bI, v, aw, bJ, bK, bL, bM, w, s, ax, bN int32
	var ay, bO, bP, bQ, bR, bS, bT, bU, x, bV, y, az, bW, aA, z, aB int32
	var bX, aC, A, aD, bY, aE, V, bZ, t, b0, b1, b2, b3, b4, b5, b6 int32
	var W, b7, b8, b9, B, ca, C, aF, cb, aG, D, aH, cc, aI, E, aJ int32
	var cd, aK, F, aL, aM, o, u, aN, ce, aO, G int32
	var aP, X, Y, cf, cg, aQ, aR, aS int64
	_, _, _, _, _, _, _ = a7, bd, bf, bg, bi, bM, bQ
	f = 0
	aT = m.G0
	d = aT - 96
	m.G0 = d
	if l1 == f {
		goto r
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = H
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(H)
	if l1 == 1 {
		goto s
	}
	ab = l2 + 24
t:
	m.StepsLeft = b - 1
	aV = Fn7098(m, d+84, l0, ab)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		o = f
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if aP&-4294967296 != -498216206336 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	X = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = X
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(aW)
	ac = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(aP)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	ad = d + 40
	m.StepsLeft = b - 1
	aY = Fn7190(m, l0, d+36, ad)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	B = d + 40
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(B)+36)))
	if ca != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto l
	}
	aF = 1
	cb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(aF)))
	if cb != aF {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aG != 1 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
l:
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if D == 0 {
		goto m
	}
	aH = 1
	cc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(aH)))
	if cc != aH {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aI != 1 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
m:
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	if E == 0 {
		goto e
	}
	aJ = 1
	cd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(aJ)))
	if cd != aJ {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aK != 1 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
e:
	F = f
n:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aM
	if aL == aM {
		o = F
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	o = F
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u == 0 {
		G = o
		goto f
	}
	aN = 1
	ce = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(aN)))
	if ce != aN {
		G = o
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	if aO != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	G = o
f:
	m.G0 = d + 96
	m.StepsLeft = b
	return G
r:
	aU = m.G0
	h = aU - 144
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	Z = h + 96
	m.StepsLeft = b - 1
	Fn1068(m, Z, h+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aa = h + 48
	m.StepsLeft = b - 1
	Fn1068(m, aa, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503463
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 144
	G = f
	goto f
s:
	ab = 8637704
	goto t
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 383, 0, 3)
	a = m.M
	b = m.StepsLeft
	o = f
	goto d
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	af = 1
	m.StepsLeft = b - 1
	a0 = Fn5321(m, ae, af)
	a = m.M
	b = m.StepsLeft
	a1 = a0 ^ af
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if a2 != 0 {
		goto E
	}
	l = d + 52
F:
	a3 = m.G0
	c = a3 - 112
	m.G0 = c
	i = c + 12
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(i)+7)) = n
	I = d + 84
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ag)
	if ag == n {
		goto G
	}
H:
	K = d + 80
	m.StepsLeft = b - 1
	e = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		w = f
		goto g
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = 25517656
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = Y
	cf = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = cg
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bb
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if N == L {
		goto I
	}
	bc = 0
	bd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(int32(1))))
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = N
	if q == bc {
		goto h
	}
	aj = 1
	be = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(aj)))
	if be != aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	if ak != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
h:
	bf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	g = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		v = f
		goto i
	}
	al = 0
	base.MemoryFill(m, g, al, int32(88))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 16
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 72
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 136
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 20
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 28
	bg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	bh = Fn7065(m, g, e)
	a = m.M
	b = m.StepsLeft
	if bh == al {
		r = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k != 0 {
		goto L
	}
M:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(l)))
	P = base.I32_wrap_i64(int64(uint64(aQ) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = P + base.I32_wrap_i64(aQ)
	m.StepsLeft = b - 1
	bj = Fn7413(m, c+88, k, g)
	a = m.M
	b = m.StepsLeft
	if bj == O {
		j = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if am != 0 {
		goto N
	}
	at = c + 88
	m.StepsLeft = b - 1
	bB = Fn7429(m, at, k)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		j = f
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn7425(m, at, k, g)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		j = f
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bD == bE {
		j = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619612
	base.Wasm_trap_unreachable()
	for {
	}
E:
	l = ad
	goto F
G:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+3)))
	*(*uint16)(unsafe.Add(a, uint32(i)+22)) = uint16(a5)
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J == 0 {
		goto O
	}
	a6 = 0
	a7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(int32(1))))
	p = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	if p == a6 {
		goto j
	}
	ah = 1
	a8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(ah)))
	if a8 != ah {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	if ai != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
j:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(a9)
	goto H
O:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	goto j
P:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto Q
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 0 {
		goto o
	}
	ax = 1
	bN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(ax)))
	if bN != ax {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	if ay != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = c + 112
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bO == 0 {
		goto T
	}
U:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	x = d + 40
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+36)))
	if bV != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto p
	}
	az = 1
	bW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(az)))
	if bW != az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 1 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
p:
	z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if z == 0 {
		goto q
	}
	aB = 1
	bX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(aB)))
	if bX != aB {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aC != 1 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
q:
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if A == 0 {
		goto k
	}
	aD = 1
	bY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(aD)))
	if bY != aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aE != 1 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if w == 0 {
		goto ab
	}
	if V == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	bZ = m.G0
	t = bZ - 16
	m.G0 = t
	b0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b0 == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b1 == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b2 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b3 == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	if b5 < 3 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if b6 == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	m.StepsLeft = b - 1
	W = Fn5133(m, 8452206, d)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	b7 = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, b7, 3, 8452465, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
ac:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(w) | -515396075520
	F = 1
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	goto h
J:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto K
i:
	aw = 1
	bJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(aw)))
	if bJ != aw {
		w = v
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	w = v
	goto g
c:
	av = 1
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(av)))
	if bH != av {
		v = r
		goto i
	}
	m.StepsLeft = b - 1
	bI = Fn7072(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	v = r
	goto i
L:
	bi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(int32(1))))
	goto M
a:
	if k == 0 {
		r = j
		goto c
	}
	au = 1
	bF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(au)))
	if bF != au {
		r = j
		goto c
	}
	m.StepsLeft = b - 1
	bG = Fn7071(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	r = j
	goto c
ae:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619650
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619689
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619612
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+324)))
	if bl == 0 {
		goto aj
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	br = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bq != br {
		goto ai
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(am+R) < uint32(R) {
		goto ah
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	S = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S + base.I32_wrap_i64(aR)
	m.StepsLeft = b - 1
	bs = Fn7429(m, c - -64, k)
	a = m.M
	b = m.StepsLeft
	if bs == ar {
		j = f
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bt != bu {
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	T = bv + bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(T+bx) < uint32(T) {
		goto af
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(l)+16))
	U = base.I32_wrap_i64(int64(uint64(aS) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U + base.I32_wrap_i64(aS)
	m.StepsLeft = b - 1
	by = Fn7425(m, c+40, k, g)
	a = m.M
	b = m.StepsLeft
	if by == as {
		j = f
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bz != bA {
		goto ae
	}
	j = 1
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8471896
	bm = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + bn - bo
	bp = m.G0
	an = 16
	Q = bp - an
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	m.StepsLeft = b - 1
	ao = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + an
	if ao == 0 {
		j = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	if aq == 0 {
		j = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	j = f
	goto a
R:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	bQ = Fn5321(m, bP, 0)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	if V != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	F = f
	goto n
w:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn7504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, fi, c, fj, fk, aO, fl, aP, aQ, d, j, cc, fm, fn, cd, ce int32
	var cf, fo, cg, fp, fq, ch, ci, fr, cj, ck, fs, cl, cm, cn, ft, co int32
	var cp, cq, fu, cr, cs, fv, ct, cu, fw, cv, cw, fx, cx, cy, cz, fy int32
	var cA, cB, fz, cC, cD, fA, cE, fB, cF, fC, fD, cG, fE, fF, cH, aR int32
	var C, cI, fG, aS, fH, e, D, fI, cJ, cK, E, n, cL, o, F, fJ int32
	var aT, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, h, cM, k, cN, fU int32
	var fV, cO, aU, aV, aW, cP, fW, fX, fY, fZ, f0, f1, f2, f3, cQ, f4 int32
	var G, H, aX, cR, aY, f5, I, aZ, J, a0, f6, K, cS, f7, cT, f8 int32
	var a1, L, cU, N, O, cV, cW, a2, f9, P, cX, ga, cY, gb, a3, a4 int32
	var gc, Q, R, cZ, c0, c1, gd, c2, a5, a6, p, ge, c3, a7, gf, c4 int32
	var gg, c5, c6, c7, c8, c9, S, gh, da, gi, db, q, gj, f, gk, dc int32
	var r, dd, de, df, gl, dg, dh, T, s, di, t, U, gm, a8, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, i, dj, l, dk, gy, gz, dl, a9 int32
	var ba, bb, dm, gA, gB, gC, gD, gE, gF, gG, dn, gH, do, gI, V, W int32
	var bc, dp, bd, gJ, X, be, Y, bf, gK, Z, dq, gL, dr, gM, bg, aa int32
	var ds, ab, ac, dt, du, bh, gN, ad, dv, gO, dw, gP, bi, bj, gQ, ae int32
	var af, dx, dy, dz, gR, dA, bk, bl, u, gS, dB, bm, gT, dC, gU, gV int32
	var gW, gX, dD, gY, ag, ah, bn, dE, bo, gZ, ai, bp, aj, bq, g0, ak int32
	var dF, g1, dG, g2, br, al, dH, am, an, dI, dJ, bs, g3, ao, dK, g4 int32
	var dL, g5, bt, bu, g6, ap, aq, dM, dN, dO, g7, dP, bv, bw, v, g8 int32
	var dQ, bx, g9, dR, ha, hb, hc, hd, dS, he, ar, as, by, dT, bz, hf int32
	var at, bA, au, bB, hg, av, dU, hh, dV, hi, bC, aw, dW, ax, ay, dX int32
	var dY, bD, hj, az, dZ, hk, d0, hl, bE, bF, hm, aA, aB, d1, d2, d3 int32
	var hn, d4, bG, bH, w, ho, d5, bI, hp, d6, bJ, d7, bK, hq, hr, d8 int32
	var bL, d9, ea, bM, x, eb, ec, bN, ed, ee, ef, eg, eh, hs, ei, ej int32
	var ht, ek, hu, bO, bP, hv, hw, hx, el, hy, aC, aD, bQ, em, bR, hz int32
	var aE, bS, aF, bT, hA, aG, en, hB, eo, hC, bU, aH, ep, aI, aJ, eq int32
	var er, bV, hD, aK, es, hE, et, hF, bW, bX, hG, aL, aM, eu, ev, ew int32
	var hH, ex, bY, bZ, y, hI, ey, b0, hJ, ez, hK, eA, b1, eB, eC, b2 int32
	var z, eD, eE, b3, eF, eG, eH, eI, eJ, hL, eK, eL, hM, eM, hN, b4 int32
	var b5, hO, hP, hQ, A, eN, hR, hS, hT, eO, b6, hU, eP, hV, eQ, eR int32
	var eS, hW, b7, hX, eT, hY, g, hZ, h0, eU, b8, h1, h2, eV, h3, aN int32
	var h4 int32
	var h5, B, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, b9, h6, h7, h8 int64
	var h9, e6, e7, e8, ia, ib, e9, fa, fb, ca, fc, ic, id, ie, ig, fd int64
	var ih, ii, ij, ik, fe, ff, fg, fh, il, im, in, io, ip, iq, ir, is int64
	var it int64
	cb = 0
	fi = m.G0
	c = fi - 320
	m.G0 = c
	fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	h5 = *(*int64)(unsafe.Add(a, uint32(fj-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+316)) = uint32(h5)
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = l0 + 12
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 308
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = fk
	aO = c + 316
	m.StepsLeft = b - 1
	fl = Fn7515(m, l0, aO)
	a = m.M
	b = m.StepsLeft
	if fl == cb {
		b8 = cb
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+316))
	B = *(*int64)(unsafe.Add(a, uint32(aP+48)))
	if B&-4294967296 == -523986010112 {
		goto L
	}
	d = c + 192
	j = base.I32_wrap_i64(B)
	cc = 3
	fm = j & cc
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fm)
	fn = int32(uint32(j)>>2) & cc
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(fn)
	cd = 4
	ce = int32(uint32(j)>>(uint(cd)%32)) & 7
	if ce == cd {
		goto M
	}
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(cf)
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ce
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(cf)
N:
	cg = int32(uint32(j)>>7) & 3
	if cg == 2 {
		goto O
	}
	fq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(base.B2i32(cg != 0))
P:
	ch = int32(uint32(j)>>9) & 7
	if ch == 4 {
		goto Q
	}
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(ci)
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ch
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(ci)
R:
	cj = int32(uint32(j)>>12) & 7
	if cj == 4 {
		goto S
	}
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+29)) = uint16(ck)
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(fs)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cj
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(ck)
T:
	cl = 3
	cm = int32(uint32(j)>>15) & cl
	if cm == cl {
		goto U
	}
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+37)) = uint16(cn)
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cm
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(cn)
V:
	co = 3
	cp = int32(uint32(j)>>17) & co
	if cp == co {
		goto W
	}
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+45)) = uint16(cq)
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cp
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cq)
X:
	cr = int32(uint32(j)>>19) & 3
	if cr == 2 {
		goto Y
	}
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+53)) = uint16(cs)
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cr
	*(*uint8)(unsafe.Add(a, uint32(d)+55)) = uint8(cs)
Z:
	ct = int32(uint32(j)>>21) & 7
	if ct == 5 {
		goto aa
	}
	cu = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+61)) = uint16(cu)
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ct
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cu)
ab:
	cv = int32(uint32(j)>>24) & 3
	if cv == 2 {
		goto ac
	}
	cw = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+69)) = uint16(cw)
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cv
	*(*uint8)(unsafe.Add(a, uint32(d)+71)) = uint8(cw)
ad:
	cx = 3
	cy = int32(uint32(j)>>26) & cx
	if cy == cx {
		goto ae
	}
	cz = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+77)) = uint16(cz)
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(fy)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cy
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(cz)
af:
	cA = int32(uint32(j)>>28) & 3
	if cA == 2 {
		goto ag
	}
	cB = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+85)) = uint16(cB)
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cA
	*(*uint8)(unsafe.Add(a, uint32(d)+87)) = uint8(cB)
ah:
	cC = int32(uint32(j) >> 30)
	if cC == 2 {
		goto ai
	}
	cD = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+93)) = uint16(cD)
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(fA)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = cC
	*(*uint8)(unsafe.Add(a, uint32(d)+95)) = uint8(cD)
aj:
	eX = int64(uint64(B)>>32) & 3
	if eX == 2 {
		goto ak
	}
	cE = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+101)) = uint16(cE)
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(fB)
	*(*uint32)(unsafe.Add(a, uint32(d)+96)) = uint32(eX)
	*(*uint8)(unsafe.Add(a, uint32(d)+103)) = uint8(cE)
al:
	cF = base.I32_wrap_i64(int64(uint64(B)>>34)) & 3
	if cF != 0 {
		goto am
	}
	fD = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+104)) = uint16(fD)
an:
	eY = int64(uint64(B)>>36) & 7
	if eY == 6 {
		goto ao
	}
	cG = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+113)) = uint16(cG)
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(fE)
	*(*uint32)(unsafe.Add(a, uint32(d)+108)) = uint32(eY)
	*(*uint8)(unsafe.Add(a, uint32(d)+115)) = uint8(cG)
x:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | cH
	aR = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fF
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	cI = aP + 16
	eZ = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cH
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[15])))
	fH = *(*int32)(unsafe.Add(a, uint32(aS)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fH
	e0 = -489626271744
	if eZ&-4294967296 == -523986010112 {
		goto ap
	}
	e1 = eZ&4294967295 | e0
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e1
	e = c + 40
	e2 = *(*int64)(unsafe.Add(a, uint32(aP+32)))
	if e2&-4294967296 != -523986010112 {
		goto ar
	}
	D = 0
as:
	fI = *(*int32)(unsafe.Add(a, uint32(aS)+316))
	if D == fI {
		goto at
	}
	if D == 0 {
		g = C
		goto a
	}
	c4 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c4
	gg = *(*int32)(unsafe.Add(a, uint32(aS)+132))
	c5 = c4
	c6 = gg
	e6 = base.I64_extend_i32_u(D) | -489626271744
	c7 = aR
au:
	c8 = c7 + c5<<4
	*(*int32)(unsafe.Add(a, uint32(c8-8))) = c6
	*(*int64)(unsafe.Add(a, uint32(c8-16))) = e6
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	e7 = *(*int64)(unsafe.Add(a, uint32(c9+24)))
	if e7&-4294967296 != -523986010112 {
		goto av
	}
	S = 0
aw:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	da = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[15])))
	gi = *(*int32)(unsafe.Add(a, uint32(da)+316))
	if S == gi {
		goto ax
	}
	if S == 0 {
		goto ay
	}
	dn = da
	fc = base.I64_extend_i32_u(S) | -489626271744
az:
	gH = *(*int32)(unsafe.Add(a, uint32(dn)+1304))
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if do == gI {
		goto aA
	}
	dB = do
aB:
	bm = dB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bm
	if bm == 0 {
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dC = gT + bm<<4
	*(*int32)(unsafe.Add(a, uint32(dC-8))) = gH
	*(*int64)(unsafe.Add(a, uint32(dC-16))) = fc
	gU = *(*int32)(unsafe.Add(a, uint32(c)+316))
	fd = *(*int64)(unsafe.Add(a, uint32(gU+40)))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[15])))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+1800))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dD == gY {
		goto aC
	}
	dQ = dD
aD:
	bx = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bx
	if bx == 0 {
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dR = g9 + bx<<4
	*(*int32)(unsafe.Add(a, uint32(dR-8))) = gX
	fe = -489626271744
	if fd&-4294967296 == -523986010112 {
		goto aE
	}
	ff = fd&4294967295 | fe
aF:
	*(*int64)(unsafe.Add(a, uint32(dR-16))) = ff
	ha = *(*int32)(unsafe.Add(a, uint32(c)+316))
	fg = *(*int64)(unsafe.Add(a, uint32(ha+56)))
	if fg&-4294967296 == -523986010112 {
		goto y
	}
	fh = fg & 4294967295
	if fh == 0 {
		goto y
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[15])))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+1432))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	he = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dS == he {
		goto aG
	}
	d5 = dS
aH:
	bI = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bI
	if bI == 0 {
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d6 = hp + bI<<4
	*(*int32)(unsafe.Add(a, uint32(d6-8))) = hd
	*(*int64)(unsafe.Add(a, uint32(d6-16))) = fh | -489626271744
y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if bJ|d7 != 0 {
		goto aI
	}
	eS = 0
	m.StepsLeft = b - 1
	hW = Fn7516(m, l0, aO, e, 1)
	a = m.M
	b = m.StepsLeft
	if hW == eS {
		g = eS
		goto a
	}
z:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	hX = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(hX)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	eT = Fn5438(m, l0, e, c)
	a = m.M
	b = m.StepsLeft
	if eT == b7 {
		g = b7
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(hY-16))) = base.I64_extend_i32_u(eT) | -498216206336
	g = 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	eU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eU == aR {
		b8 = g
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	b8 = g
w:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+308))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	m.G0 = c + 320
	m.StepsLeft = b
	return b8
f:
	eV = 0
	h3 = m.G0
	aN = h3 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(aN))) = eV
	m.StepsLeft = b - 1
	h4 = Fn10873(m, 8584077, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = h4
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8601265
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8601265
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
L:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = eW
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(aQ)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(aQ)
	base.MemoryFill(m, c+208, aQ, int32(90))
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = eW
	goto x
M:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	goto N
O:
	fp = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(fp)
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 0
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 0
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 0
	goto al
am:
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+105)) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(d)+104)) = uint8(cF)
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = 0
	goto x
ap:
	e1 = e0
	goto aq
ar:
	D = base.I32_wrap_i64(e2)
	goto as
at:
	e3 = *(*int64)(unsafe.Add(a, uint32(cI)))
	if e3&-4294967296 != -523986010112 {
		goto aN
	}
	cJ = 0
aO:
	m.StepsLeft = b - 1
	cK = Fn7589(m, l0, cJ)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		g = C
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+316))
	e4 = base.I64_extend_i32_u(cK) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c))) = e4
	n = 2
	cL = E + 32
	e5 = *(*int64)(unsafe.Add(a, uint32(cL)))
	if uint64(e5) < 18446743571198377984 {
		goto g
	}
	o = base.I32_wrap_i64(e5)
	F = o & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if fJ != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)+8))))
	if fK == 0 {
		goto g
	}
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(fL)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto g
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if fM == 1 {
		goto aP
	}
aQ:
	fR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, fR, o, fT)
	a = m.M
	b = m.StepsLeft
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = b9
	if uint64(b9) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b9)&-1048576)))
	if h == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cM != E {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(n) < uint32(k) {
		goto aR
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cO = fV + k
	if uint32(cO) < uint32(n) {
		goto n
	}
	aU = 3
	aV = cO
aS:
	if uint32(n) < uint32(k) {
		goto aT
	}
	aW = k
aU:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aW
	if uint32(aU) < uint32(aV) {
		goto aV
	}
	cP = aU
aW:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cP - aW
aX:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[15])))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+132))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cQ == f4 {
		goto aY
	}
	c3 = cQ
aZ:
	a7 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	if a7 == 0 {
		goto f
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c5 = a7
	c6 = f3
	e6 = e4
	c7 = gf
	goto au
aN:
	cJ = base.I32_wrap_i64(e3)
	goto aO
aP:
	fN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+68))
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+172)))
	if fO != fQ {
		goto g
	}
	goto aQ
a0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aX
n:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if fW != 1 {
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if fX != 0 {
		goto d
	}
	if cM != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = E
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+172))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(fZ) < uint32(f0) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aR:
	cN = 3
	if uint32(cN) < uint32(k) {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aU = cN
	aV = fU + k
	goto aS
aT:
	aW = n
	goto aU
aV:
	cP = aV
	goto aW
a1:
	m.StepsLeft = b - 1
	fY = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if fY == 0 {
		goto a0
	}
	goto a2
aY:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == c+64 {
		goto a3
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto a4
	}
	if uint32(H) <= 67108863 {
		goto a5
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY&1 != 0 {
		goto a6
	}
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+74)) = uint8(f5)
	p = 0
i:
	if p == 0 {
		g = C
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c3 = ge
	goto aZ
o:
	aZ = I << 4
	m.StepsLeft = b - 1
	J = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	if c+64 == G {
		goto a7
	}
	if J == 0 {
		goto a8
	}
	a3 = G
	a4 = J
a9:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gc == 0 {
		goto ba
	}
	Q = a4
	R = a3
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = h9
	cZ = 16
	c0 = R + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(c0) < uint32(c1+gd<<4) {
		Q = Q + cZ
		R = c0
		goto bb
	}
	c2 = c1
bc:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	a5 = a4
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a5
	a6 = 1
B:
	p = a6
	goto i
a3:
	I = 16
	goto o
a4:
	I = 1
	goto o
a5:
	aX = 1
	cR = H << 5
	I = H<<(uint(aX)%32) | base.B2i32(15 < uint32(aX<<(uint(0-base.I32_clz(cR-aX))%32)-cR))
	goto o
a6:
	m.StepsLeft = b - 1
	Fn6732(m, aY&-2)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto i
a7:
	if J == 0 {
		goto bd
	}
	a1 = G
	L = J
be:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU == 0 {
		a5 = L
		goto A
	}
	N = L
	O = a1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = h7
	cV = 16
	cW = O + cV
	if uint32(cW) < uint32(a1+cU<<4) {
		N = N + cV
		O = cW
		goto bf
	}
	a5 = L
	goto A
bd:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0&1 == 0 {
		goto bg
	}
	K = 0
	cS = a0 & -2
	f7 = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	m.StepsLeft = b - 1
	cT = Fn5610(m, f7, K, aZ, K, cS)
	a = m.M
	b = m.StepsLeft
	if cT == K {
		a6 = K
		goto B
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = f8
	L = cT
	goto be
bg:
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+73)) = uint8(f6)
	p = 0
	goto i
a8:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2&1 == 0 {
		goto bh
	}
	P = 0
	cX = a2 & -2
	ga = *(*int32)(unsafe.Add(a, uint32(cX)+112))
	m.StepsLeft = b - 1
	cY = Fn5610(m, ga, P, aZ, P, cX)
	a = m.M
	b = m.StepsLeft
	if cY == P {
		a6 = P
		goto B
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = gb
	a4 = cY
	goto a9
bh:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+73)) = uint8(f9)
	p = 0
	goto i
ba:
	c2 = a3
	goto bc
av:
	S = base.I32_wrap_i64(e7)
	goto aw
ax:
	db = 0
	e8 = *(*int64)(unsafe.Add(a, uint32(c9+16)))
	if e8&-4294967296 != -523986010112 {
		goto bi
	}
	q = db
bj:
	gj = m.G0
	f = gj - 80
	m.G0 = f
	gk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if dc&64 != 0 {
		goto bk
	}
	r = gk
bl:
	dd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dc&1024 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = dd
	if r != 0 {
		goto bn
	}
	df = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = df
	ib = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ib
	m.StepsLeft = b - 1
	Fn7590(m, f+52, f+24)
	a = m.M
	b = m.StepsLeft
bp:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if gl == 0 {
		goto bq
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+60)))
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(dg)
	e9 = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = e9
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e9
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(dg)
	m.StepsLeft = b - 1
	dh = Fn7591(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 80
	if dh == 0 {
		g = db
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+316))
	fa = base.I64_extend_i32_u(dh) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c))) = fa
	s = 1
	di = T + 24
	fb = *(*int64)(unsafe.Add(a, uint32(di)))
	if uint64(fb) < 18446743571198377984 {
		goto h
	}
	t = base.I32_wrap_i64(fb)
	U = t & -1048576
	gm = *(*int32)(unsafe.Add(a, uint32(U)))
	if gm != 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)+8))))
	if gn == 0 {
		goto h
	}
	gp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(gp)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto h
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	if gq == 1 {
		goto br
	}
bs:
	gv = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, gv, t, gx)
	a = m.M
	b = m.StepsLeft
h:
	ca = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(di))) = ca
	if uint64(ca) < 18446743571198377984 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ca)&-1048576)))
	if i == 0 {
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if dj != T {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(s) < uint32(l) {
		goto bt
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i)+196))
	dl = gz + l
	if uint32(dl) < uint32(s) {
		goto p
	}
	a9 = 2
	ba = dl
bu:
	if uint32(s) < uint32(l) {
		goto bv
	}
	bb = l
bw:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bb
	if uint32(a9) < uint32(ba) {
		goto bx
	}
	dm = a9
by:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = dm - bb
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[15])))
	dn = gG
	fc = fa
	goto az
bi:
	q = base.I32_wrap_i64(e8)
	goto bj
bk:
	r = q + 8
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = dd
	if r != 0 {
		goto bA
	}
	de = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = de
	ia = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ia
	m.StepsLeft = b - 1
	Fn5128(m, f+52, f+32)
	a = m.M
	b = m.StepsLeft
	goto bp
bA:
	de = r
	goto bB
bn:
	df = r
	goto bo
bq:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8601833
	base.Wasm_trap_unreachable()
	for {
	}
br:
	gr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+68))
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt+172)))
	if gs != gu {
		goto h
	}
	goto bs
bC:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bz
p:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if gA != 1 {
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(T&-1048576)))
	if gB != 0 {
		goto e
	}
	if dj != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = T
	gD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(gD) < uint32(gE) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bt:
	dk = 2
	if uint32(dk) < uint32(l) {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(i)+196))
	a9 = dk
	ba = gy + l
	goto bu
bv:
	bb = s
	goto bw
bx:
	dm = ba
	goto by
bD:
	m.StepsLeft = b - 1
	gC = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if gC == 0 {
		goto bC
	}
	goto bE
ay:
	g = 0
	goto a
aA:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V == c+64 {
		goto bF
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == 0 {
		goto bG
	}
	if uint32(W) <= 67108863 {
		goto bH
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd&1 != 0 {
		goto bI
	}
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+74)) = uint8(gJ)
	u = 0
j:
	if u == 0 {
		goto bJ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dB = gS
	goto aB
q:
	be = X << 4
	m.StepsLeft = b - 1
	Y = Fn1061(m, be)
	a = m.M
	b = m.StepsLeft
	if c+64 == V {
		goto bK
	}
	if Y == 0 {
		goto bL
	}
	bi = V
	bj = Y
bM:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gQ == 0 {
		goto bN
	}
	ae = bj
	af = bi
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = ig
	dx = 16
	dy = af + dx
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dy) < uint32(dz+gR<<4) {
		ae = ae + dx
		af = dy
		goto bO
	}
	dA = dz
bP:
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	bk = bj
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bk
	bl = 1
D:
	u = bl
	goto j
bF:
	X = 16
	goto q
bG:
	X = 1
	goto q
bH:
	bc = 1
	dp = W << 5
	X = W<<(uint(bc)%32) | base.B2i32(15 < uint32(bc<<(uint(0-base.I32_clz(dp-bc))%32)-dp))
	goto q
bI:
	m.StepsLeft = b - 1
	Fn6732(m, bd&-2)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto j
bK:
	if Y == 0 {
		goto bQ
	}
	bg = V
	aa = Y
bR:
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ds == 0 {
		bk = aa
		goto C
	}
	ab = aa
	ac = bg
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = id
	dt = 16
	du = ac + dt
	if uint32(du) < uint32(bg+ds<<4) {
		ab = ab + dt
		ac = du
		goto bS
	}
	bk = aa
	goto C
bQ:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&1 == 0 {
		goto bT
	}
	Z = 0
	dq = bf & -2
	gL = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	m.StepsLeft = b - 1
	dr = Fn5610(m, gL, Z, be, Z, dq)
	a = m.M
	b = m.StepsLeft
	if dr == Z {
		bl = Z
		goto D
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = gM
	aa = dr
	goto bR
bT:
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+73)) = uint8(gK)
	u = 0
	goto j
bL:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh&1 == 0 {
		goto bU
	}
	ad = 0
	dv = bh & -2
	gO = *(*int32)(unsafe.Add(a, uint32(dv)+112))
	m.StepsLeft = b - 1
	dw = Fn5610(m, gO, ad, be, ad, dv)
	a = m.M
	b = m.StepsLeft
	if dw == ad {
		bl = ad
		goto D
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = gP
	bj = dw
	goto bM
bU:
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+73)) = uint8(gN)
	u = 0
	goto j
bN:
	dA = bi
	goto bP
bJ:
	g = 0
	goto a
aC:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag == c+64 {
		goto bV
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto bW
	}
	if uint32(ah) <= 67108863 {
		goto bX
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo&1 != 0 {
		goto bY
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bo)+74)) = uint8(gZ)
	v = 0
k:
	if v == 0 {
		goto bZ
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dQ = g8
	goto aD
r:
	bp = ai << 4
	m.StepsLeft = b - 1
	aj = Fn1061(m, bp)
	a = m.M
	b = m.StepsLeft
	if c+64 == ag {
		goto b0
	}
	if aj == 0 {
		goto b1
	}
	bt = ag
	bu = aj
b2:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g6 == 0 {
		goto b3
	}
	ap = bu
	aq = bt
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = ik
	dM = 16
	dN = aq + dM
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dN) < uint32(dO+g7<<4) {
		ap = ap + dM
		aq = dN
		goto b4
	}
	dP = dO
b5:
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
	bv = bu
E:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv
	bw = 1
F:
	v = bw
	goto k
bV:
	ai = 16
	goto r
bW:
	ai = 1
	goto r
bX:
	bn = 1
	dE = ah << 5
	ai = ah<<(uint(bn)%32) | base.B2i32(15 < uint32(bn<<(uint(0-base.I32_clz(dE-bn))%32)-dE))
	goto r
bY:
	m.StepsLeft = b - 1
	Fn6732(m, bo&-2)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto k
b0:
	if aj == 0 {
		goto b6
	}
	br = ag
	al = aj
b7:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH == 0 {
		bv = al
		goto E
	}
	am = al
	an = br
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(am))) = ii
	dI = 16
	dJ = an + dI
	if uint32(dJ) < uint32(br+dH<<4) {
		am = am + dI
		an = dJ
		goto b8
	}
	bv = al
	goto E
b6:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&1 == 0 {
		goto b9
	}
	ak = 0
	dF = bq & -2
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)+112))
	m.StepsLeft = b - 1
	dG = Fn5610(m, g1, ak, bp, ak, dF)
	a = m.M
	b = m.StepsLeft
	if dG == ak {
		bw = ak
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = g2
	al = dG
	goto b7
b9:
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+73)) = uint8(g0)
	v = 0
	goto k
b1:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs&1 == 0 {
		goto ca
	}
	ao = 0
	dK = bs & -2
	g4 = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	m.StepsLeft = b - 1
	dL = Fn5610(m, g4, ao, bp, ao, dK)
	a = m.M
	b = m.StepsLeft
	if dL == ao {
		bw = ao
		goto F
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = g5
	bu = dL
	goto b2
ca:
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+73)) = uint8(g3)
	v = 0
	goto k
b3:
	dP = bt
	goto b5
bZ:
	g = 0
	goto a
aE:
	ff = fe
	goto aF
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == c+64 {
		goto cb
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as == 0 {
		goto cc
	}
	if uint32(as) <= 67108863 {
		goto cd
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz&1 != 0 {
		goto ce
	}
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+74)) = uint8(hf)
	w = 0
l:
	if w == 0 {
		goto cf
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d5 = ho
	goto aH
s:
	bA = at << 4
	m.StepsLeft = b - 1
	au = Fn1061(m, bA)
	a = m.M
	b = m.StepsLeft
	if c+64 == ar {
		goto cg
	}
	if au == 0 {
		goto ch
	}
	bE = ar
	bF = au
ci:
	hm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hm == 0 {
		goto cj
	}
	aA = bF
	aB = bE
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = io
	d1 = 16
	d2 = aB + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d2) < uint32(d3+hn<<4) {
		aA = aA + d1
		aB = d2
		goto ck
	}
	d4 = d3
cl:
	m.StepsLeft = b - 1
	Fn1062(m, d4)
	a = m.M
	b = m.StepsLeft
	bG = bF
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG
	bH = 1
H:
	w = bH
	goto l
cb:
	at = 16
	goto s
cc:
	at = 1
	goto s
cd:
	by = 1
	dT = as << 5
	at = as<<(uint(by)%32) | base.B2i32(15 < uint32(by<<(uint(0-base.I32_clz(dT-by))%32)-dT))
	goto s
ce:
	m.StepsLeft = b - 1
	Fn6732(m, bz&-2)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto l
cg:
	if au == 0 {
		goto cm
	}
	bC = ar
	aw = au
cn:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dW == 0 {
		bG = aw
		goto G
	}
	ax = aw
	ay = bC
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = im
	dX = 16
	dY = ay + dX
	if uint32(dY) < uint32(bC+dW<<4) {
		ax = ax + dX
		ay = dY
		goto co
	}
	bG = aw
	goto G
cm:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB&1 == 0 {
		goto cp
	}
	av = 0
	dU = bB & -2
	hh = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	m.StepsLeft = b - 1
	dV = Fn5610(m, hh, av, bA, av, dU)
	a = m.M
	b = m.StepsLeft
	if dV == av {
		bH = av
		goto H
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = hi
	aw = dV
	goto cn
cp:
	hg = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+73)) = uint8(hg)
	w = 0
	goto l
ch:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if bD&1 == 0 {
		goto cq
	}
	az = 0
	dZ = bD & -2
	hk = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	m.StepsLeft = b - 1
	d0 = Fn5610(m, hk, az, bA, az, dZ)
	a = m.M
	b = m.StepsLeft
	if d0 == az {
		bH = az
		goto H
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = hl
	bF = d0
	goto ci
cq:
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+73)) = uint8(hj)
	w = 0
	goto l
cj:
	d4 = bE
	goto cl
cf:
	g = 0
	goto a
aI:
	if bJ != 0 {
		goto cr
	}
cs:
	if d7 != 0 {
		goto ct
	}
cu:
	if bJ == 0 {
		goto z
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if hK == 0 {
		goto aK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if 4 <= uint32(eA) {
		goto aJ
	}
	b1 = 0
	eB = 2
	eC = eA << (uint(eB) % 32)
	b2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[41])))
	z = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[42])))
	if uint32(z) <= uint32(eB) {
		goto cv
	}
	if uint32(z) < 1073741823 {
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hL + eK
	eL = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, eL)
	a = m.M
	b = m.StepsLeft
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hM - eK
	b5 = eL
cw:
	if b5 == 0 {
		g = b1
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[15])))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+1796))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hQ
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(b5) | -489626271744
	A = c + 24
	eN = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if eN == hR {
		goto cx
	}
	eO = eN
cy:
	b6 = eO + 1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = b6
	if b6 != 0 {
		goto cz
	}
	eQ = 0
	m.StepsLeft = b - 1
	Fn10874(m, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	bK = 0
	m.StepsLeft = b - 1
	hq = Fn7516(m, l0, aO, e, bK)
	a = m.M
	b = m.StepsLeft
	if hq == bK {
		g = bK
		goto a
	}
	goto cs
ct:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if hr == 0 {
		goto aM
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if 4 <= uint32(d8) {
		goto aL
	}
	bL = 0
	d9 = 2
	ea = d8 << (uint(d9) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[41])))
	x = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[42])))
	if uint32(x) <= uint32(d9) {
		goto cA
	}
	if uint32(x) < 1073741823 {
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hs + ei
	ej = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ej)
	a = m.M
	b = m.StepsLeft
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ht - ei
	bP = ej
cB:
	if bP == 0 {
		g = bL
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[15])))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+280))
	el = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if el == hy {
		goto cC
	}
	ey = el
cD:
	b0 = ey + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0
	if b0 == 0 {
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ez = hJ + b0<<4
	*(*int32)(unsafe.Add(a, uint32(ez-8))) = hx
	*(*int64)(unsafe.Add(a, uint32(ez-16))) = base.I64_extend_i32_u(bP) | -489626271744
	goto cu
t:
	bP = bO
	goto cB
c:
	m.StepsLeft = b - 1
	hu = Fn5977(m, l0, bM, x, bL)
	a = m.M
	b = m.StepsLeft
	bO = hu
	goto t
cE:
	ek = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[43])))
	if ek != 0 {
		bO = ek
		goto t
	}
	goto c
cA:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		goto cE
	}
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[44])))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if x == 1 {
		goto cF
	}
	if base.I32_extend8_s(bN) < 0 {
		goto c
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[45]))))
	if ed == 255 {
		goto c
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(bM)+1)))
	if ee < 0 {
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[45]))))
	if ef == 255 {
		goto c
	}
	eg = ec + ed<<8 + ef<<2
cG:
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if eh == 0 {
		goto c
	}
	bO = eh
	goto t
cF:
	eg = ec + bN<<2 + 16384
	goto cG
cC:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == c+64 {
		goto cH
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto cI
	}
	if uint32(aD) <= 67108863 {
		goto cJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR&1 != 0 {
		goto cK
	}
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+74)) = uint8(hz)
	y = 0
m:
	if y == 0 {
		g = bL
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ey = hI
	goto cD
u:
	bS = aE << 4
	m.StepsLeft = b - 1
	aF = Fn1061(m, bS)
	a = m.M
	b = m.StepsLeft
	if c+64 == aC {
		goto cL
	}
	if aF == 0 {
		goto cM
	}
	bW = aC
	bX = aF
cN:
	hG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hG == 0 {
		goto cO
	}
	aL = bX
	aM = bW
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = is
	eu = 16
	ev = aM + eu
	ew = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ev) < uint32(ew+hH<<4) {
		aL = aL + eu
		aM = ev
		goto cP
	}
	ex = ew
cQ:
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	bY = bX
I:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	bZ = 1
J:
	y = bZ
	goto m
cH:
	aE = 16
	goto u
cI:
	aE = 1
	goto u
cJ:
	bQ = 1
	em = aD << 5
	aE = aD<<(uint(bQ)%32) | base.B2i32(15 < uint32(bQ<<(uint(0-base.I32_clz(em-bQ))%32)-em))
	goto u
cK:
	m.StepsLeft = b - 1
	Fn6732(m, bR&-2)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto m
cL:
	if aF == 0 {
		goto cR
	}
	bU = aC
	aH = aF
cS:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ep == 0 {
		bY = aH
		goto I
	}
	aI = aH
	aJ = bU
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = iq
	eq = 16
	er = aJ + eq
	if uint32(er) < uint32(bU+ep<<4) {
		aI = aI + eq
		aJ = er
		goto cT
	}
	bY = aH
	goto I
cR:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if bT&1 == 0 {
		goto cU
	}
	aG = 0
	en = bT & -2
	hB = *(*int32)(unsafe.Add(a, uint32(en)+112))
	m.StepsLeft = b - 1
	eo = Fn5610(m, hB, aG, bS, aG, en)
	a = m.M
	b = m.StepsLeft
	if eo == aG {
		bZ = aG
		goto J
	}
	hC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = hC
	aH = eo
	goto cS
cU:
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+73)) = uint8(hA)
	y = 0
	goto m
cM:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV&1 == 0 {
		goto cV
	}
	aK = 0
	es = bV & -2
	hE = *(*int32)(unsafe.Add(a, uint32(es)+112))
	m.StepsLeft = b - 1
	et = Fn5610(m, hE, aK, bS, aK, es)
	a = m.M
	b = m.StepsLeft
	if et == aK {
		bZ = aK
		goto J
	}
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = hF
	bX = et
	goto cN
cV:
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(bV)+73)) = uint8(hD)
	y = 0
	goto m
cO:
	ex = bW
	goto cQ
v:
	b5 = b4
	goto cw
b:
	m.StepsLeft = b - 1
	hN = Fn5977(m, l0, b2, z, b1)
	a = m.M
	b = m.StepsLeft
	b4 = hN
	goto v
cW:
	eM = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[43])))
	if eM != 0 {
		b4 = eM
		goto v
	}
	goto b
cv:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z == 0 {
		goto cW
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[44])))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if z == 1 {
		goto cX
	}
	if base.I32_extend8_s(b3) < 0 {
		goto b
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[45]))))
	if eF == 255 {
		goto b
	}
	eG = int32(*(*int8)(unsafe.Add(a, uint32(b2)+1)))
	if eG < 0 {
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[45]))))
	if eH == 255 {
		goto b
	}
	eI = eE + eF<<8 + eH<<2
cY:
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if eJ == 0 {
		goto b
	}
	b4 = eJ
	goto v
cX:
	eI = eE + b3<<2 + 16384
	goto cY
K:
	if eR != 0 {
		goto z
	}
	g = b1
	goto a
cx:
	m.StepsLeft = b - 1
	hS = Fn1550(m, c+40)
	a = m.M
	b = m.StepsLeft
	if hS != 0 {
		hT = *(*int32)(unsafe.Add(a, uint32(A)+24))
		eO = hT
		goto cy
	}
	eR = 0
	goto K
cz:
	it = *(*int64)(unsafe.Add(a, uint32(c)))
	hU = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eP = hU + b6<<4
	hV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(eP-8))) = hV
	*(*int64)(unsafe.Add(a, uint32(eP-16))) = it
	eR = 1
	goto K
}
func Fn7626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, dO, c, dP, aB, dQ, bk, dR, bl, aC, dS, dT, aD, ao, dU, bm int32
	var af, bn, bo, q, G, aE, dV, H, aa, V, dW, bp, bq, ag, aF, dX int32
	var br, bs, dY, bt, ah, aG, dZ, bu, bv, bw, C, o, d0, d1, d2, d3 int32
	var d4, bx, ap, by, p, d, bz, d5, d6, d7, bA, d8, d9, ea, bB, bC int32
	var bD, eb, bE, aq, bF, D, ec, bG, ed, aH, ee, ef, bH, eg, eh, aI int32
	var W, ei, bI, bJ, ej, aJ, bK, ek, ai, ar, el, aK, em, en, eo, ep int32
	var eq, er, es, et, eu, bL, ev, bM, bN, bO, bP, ew, bQ, E, I, aL int32
	var ex, n, ab, s, ey, bR, bS, aM, aN, aO, ez, bT, aP, bU, bV, aQ int32
	var aR, bW, eA, bX, bY, bZ, b0, b1, b2, u, v, eB, b3, eC, b4, eD int32
	var b5, eE, b6, eF, eG, eH, eI, b7, b8, eJ, b9, aS, aT, aU, eK, ca int32
	var aV, cb, cc, aW, aX, cd, eL, ce, cf, cg, ch, ci, cj, w, x, eM int32
	var ck, eN, cl, eO, cm, eP, cn, eQ, eR, eS, eT, co, cp, cq, F, l int32
	var eU, eV, eW, eX, eY, cr, cs, aY, ct, aZ, cu, cv, a0, a1, cw, eZ int32
	var cx, cy, cz, cA, cB, cC, y, z, e0, cD, e1, cE, e2, cF, e3, cG int32
	var e4, e5, e6, e7, cH, cI, g, e, cJ, e8, e9, fa, fb, cK, cL, fc int32
	var fd, cM, cN, cO, fe, ff, fg, fh, cP, cQ, t, fi, cR, fj, fk, fl int32
	var fm, fn, cS, cT, fo, fp, a2, fq, fr, r, ac, fs, i, ft, fu, fv int32
	var fw, fx, J, K, as, cU, fy, fz, fA, fB, fC, fD, fE, cV, cW, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, h, ad, fO, j, fP, fQ, fR, fS int32
	var fT, L, N, a3, cX, fU, fV, fW, fX, fY, fZ, f0, f1, a4, cY, cZ int32
	var c0, c1, c2, f2, f3, f4, f, ae, f5, k, f6, f7, f8, f9, ga, O int32
	var P, c3, gb, gc, c4, gd, c5, ge, gf, gg, gh, gi, a5, at, a6, au int32
	var av, a7, a8, gj, c6, c7, aw, c8, a9, c9, gk, da, db, dc, Q, dd int32
	var gl, de, df, gm, X, dg, aj, dh, gn, di, ba, dj, gp, dk, gq, bb int32
	var ak, dl, dm, bc, dn, do, dp, dq, dr, gr, ds, dt, gs, du, gt, bd int32
	var be, dv, gu, dw, dx, gv, gw, dy, gx, gy, dz, gz, gA, gB, bf, gC int32
	var gD, gE, gF, dA, ax, gG, gH, gI, ay, gJ, gK int32
	var dB, dC, gL, al, az, A, R, bg, dD, Y, S, gM, dE, dF, dG, bh int64
	var gN, am, aA, B, T, bi, dH, Z, U, gO, dI, gP, gQ, gR, gS, gT int64
	var dJ, gU, gV, dK, gW, gX, gY, gZ, g0, dL, g1, g2, g3, g4, g5, g6 int64
	var dM, g7, g8, g9, bj, dN int64
	_, _ = d5, d9
	an = 0
	dO = m.G0
	c = dO - 160
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(dP-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + bk
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0 + bk
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dR
	bl = aB + 16
	dB = *(*int64)(unsafe.Add(a, uint32(aB+32)))
	dC = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = dC
	if dB&-4294967296 == dC {
		aD = bl
		goto n
	}
	aC = base.I32_wrap_i64(dB)
	if aC == 0 {
		aD = bl
		goto n
	}
	m.StepsLeft = b - 1
	Fn7638(m, c+80, aC, 8469226)
	a = m.M
	b = m.StepsLeft
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if dS != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = -523986010112
	dT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aD = dT + 16
n:
	ao = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bm&64 != 0 {
		goto t
	}
	af = dU
u:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bm&1024 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bn
	if af != 0 {
		goto w
	}
	bo = 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bo
	gL = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = gL
	q = c + 80
	G = c + 40
	aE = 0
	dV = m.G0
	H = dV - 16
	*(*uint16)(unsafe.Add(a, uint32(H)+8)) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	al = *(*int64)(unsafe.Add(a, uint32(G)))
	az = int64(uint64(al) >> 32)
	aa = base.I32_wrap_i64(az)
	V = base.I32_wrap_i64(al)
	if az != 2 {
		goto y
	}
	if uint64(al) < 8589934592 {
		goto i
	}
	ag = 2
z:
	aF = aE
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(V+aF))))
	if 26 <= uint32((dX-97)&255) {
		goto i
	}
	br = aF + 1
	if br != ag {
		aF = br
		goto A
	}
	if ag != 0 {
		goto B
	}
C:
	bs = ag + base.B2i32(az != 2)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa - bs
	bw = bs
D:
	*(*int32)(unsafe.Add(a, uint32(G))) = V + bw
	A = *(*int64)(unsafe.Add(a, uint32(G)))
	R = int64(uint64(A) >> 32)
	C = base.I32_wrap_i64(R)
	o = base.I32_wrap_i64(A)
	if A&-4294967296 != 17179869184 {
		goto E
	}
F:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 25 < uint32((d1-65)&255) {
		p = o
		d = C
		Y = A
		S = R
		goto d
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 25 < uint32((d2-97)&255) {
		p = o
		d = C
		Y = A
		S = R
		goto d
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if 25 < uint32((d3-97)&255) {
		p = o
		d = C
		Y = A
		S = R
		goto d
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if 25 < uint32((d4-97)&255) {
		p = o
		d = C
		Y = A
		S = R
		goto d
	}
	bx = 4
	if uint32(bx) <= uint32(C) {
		goto G
	}
	ap = C
H:
	if ap != 0 {
		goto I
	}
J:
	by = ap + base.B2i32(R != 4)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C - by
	*(*int32)(unsafe.Add(a, uint32(G))) = o + by
	bg = *(*int64)(unsafe.Add(a, uint32(G)))
	dD = int64(uint64(bg) >> 32)
	p = base.I32_wrap_i64(bg)
	d = base.I32_wrap_i64(dD)
	Y = bg
	S = dD
d:
	if S != 2 {
		goto K
	}
L:
	d5 = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		D = d
		goto b
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 25 < uint32((d6-65)&255) {
		D = d
		goto b
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 26 <= uint32((d7-65)&255) {
		D = d
		goto b
	}
	if uint32(d) < 2 {
		goto M
	}
	bA = 2
N:
	aq = bA
	bF = 2
O:
	if aq != 0 {
		goto P
	}
Q:
	D = d - aq - base.B2i32(bF != d)
b:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(H)+8)))
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(ec)
	gM = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gM
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+17)) = uint16(bG)
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*uint8)(unsafe.Add(a, uint32(q)+19)) = uint8(bG)
j:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if fk != 0 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	f = *(*int32)(unsafe.Add(a, uint32(f4+56)))
	ae = f + 936
	f5 = m.G0
	k = f5 - 16
	m.G0 = k
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, k+2, f6)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+944))))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(k+10))))
	g3 = *(*int64)(unsafe.Add(a, uint32(ae)))
	g4 = *(*int64)(unsafe.Add(a, uint32(k)+2))
	if base.B2i32(base.I64_extend_i32_u(f7^f8)&65535|(g3^g4) == 0) == 0 {
		goto S
	}
T:
	m.G0 = k + 16
	c3 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(f+954))))
	dM = *(*int64)(unsafe.Add(a, _consts[16]))
	g7 = *(*int64)(unsafe.Add(a, uint32(f)+946))
	if base.I64_extend_i32_u(c3^gb)&65535|(dM^g7) == 0 {
		goto U
	}
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+949))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(f)+955)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+954)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+953)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+948)))
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+946)))
	a5 = gi
	at = gh
	a6 = c5
	au = ge
	av = gg
	a7 = gf
	a8 = c5 & -256
o:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 84
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25494944
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gj
	*(*uint16)(unsafe.Add(a, uint32(c)+75)) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(c)+67)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(at)
	c7 = 255
	aw = at & c7
	c8 = a6 & c7
	if c8 != 0 {
		goto W
	}
	if aw != 0 {
		goto X
	}
	dc = c + 66
Y:
	Q = dc
Z:
	dd = c + 92
	if av != 0 {
		goto aa
	}
	df = Q
ab:
	gm = df - (c - -64)
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(gm)
	m.StepsLeft = b - 1
	X = Fn239(m)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if dg != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	gz = Fn7450(m, l0, dd)
	a = m.M
	b = m.StepsLeft
	bf = gz
ae:
	if X != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25494944
	gE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	dA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if dA == 4 {
		ax = bf
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	ax = bf
p:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	if ax == 0 {
		goto ah
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(gI-16))) = base.I64_extend_i32_u(ax) | -498216206336
	ay = 1
k:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	m.G0 = c + 160
	m.StepsLeft = b
	return ay
v:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bn
	if af != 0 {
		goto ai
	}
	bQ = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bQ
	gN = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gN
	E = c + 80
	I = c + 32
	aL = 0
	ex = m.G0
	n = ex - 16
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	am = *(*int64)(unsafe.Add(a, uint32(I)))
	aA = int64(uint64(am) >> 32)
	ab = base.I32_wrap_i64(aA)
	s = base.I32_wrap_i64(am)
	if aA != 2 {
		goto ak
	}
	if uint64(am) < 8589934592 {
		goto f
	}
	aM = 2
al:
	aN = aM << 1
	aO = aL
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aO+s))))
	if 26 <= uint32((ez-97)&65535) {
		goto f
	}
	bT = aO + 2
	if aN != bT {
		aO = bT
		goto am
	}
	aP = aN - 2
	bU = 14
	if aP&bU == bU {
		goto an
	}
	bV = 1
	aQ = s
	aR = n
	bW = 0 - (int32(uint32(aP)>>(uint(bV)%32))+bV)&7
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(eA)
	bX = 1
	bY = aR + bX
	bZ = aQ + 2
	b0 = bW + bX
	if b0 != 0 {
		aQ = bZ
		aR = bY
		bW = b0
		goto ao
	}
	b1 = bZ
	b2 = bY
ap:
	if 14 <= uint32(aP) {
		goto aq
	}
ar:
	b8 = aM + base.B2i32(aA != 2)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab - b8
	cq = b8
as:
	*(*int32)(unsafe.Add(a, uint32(I))) = s + cq<<1
	B = *(*int64)(unsafe.Add(a, uint32(I)))
	T = int64(uint64(B) >> 32)
	F = base.I32_wrap_i64(T)
	l = base.I32_wrap_i64(B)
	if B&-4294967296 != 17179869184 {
		goto at
	}
au:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if 25 < uint32((eV-65)&65535) {
		g = l
		e = F
		Z = B
		U = T
		goto e
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if 25 < uint32((eW-97)&65535) {
		g = l
		e = F
		Z = B
		U = T
		goto e
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if 25 < uint32((eX-97)&65535) {
		g = l
		e = F
		Z = B
		U = T
		goto e
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if 25 < uint32((eY-97)&65535) {
		g = l
		e = F
		Z = B
		U = T
		goto e
	}
	cr = n | 3
	cs = 4
	if uint32(cs) <= uint32(F) {
		goto av
	}
	aY = F
aw:
	ct = aY << 1
	aZ = ct - 2
	cu = 14
	if aZ&cu == cu {
		goto ax
	}
	cv = 1
	a0 = l
	a1 = cr
	cw = (int32(uint32(aZ)>>(uint(cv)%32)) + cv) & 7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eZ)
	cx = 1
	cy = a1 + cx
	cz = a0 + 2
	cA = cw - cx
	if cA != 0 {
		a0 = cz
		a1 = cy
		cw = cA
		goto ay
	}
	cB = cz
	cC = cy
az:
	if 14 <= uint32(aZ) {
		goto aA
	}
aB:
	cI = aY + base.B2i32(T != 4)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F - cI
	*(*int32)(unsafe.Add(a, uint32(I))) = l + cI<<1
	bi = *(*int64)(unsafe.Add(a, uint32(I)))
	dH = int64(uint64(bi) >> 32)
	g = base.I32_wrap_i64(bi)
	e = base.I32_wrap_i64(dH)
	Z = bi
	U = dH
e:
	if U != 2 {
		goto aC
	}
aD:
	if uint32(e) < 2 {
		t = e
		goto a
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((e8-65)&65535) {
		t = e
		goto a
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 25 < uint32((e9-65)&65535) {
		t = e
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(fb)
	cK = e - 2
	if uint32(cK) <= uint32(e) {
		goto aE
	}
	cL = 0
aF:
	t = cL - base.B2i32(e != 2)
a:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	*(*uint16)(unsafe.Add(a, uint32(E)+8)) = uint16(fi)
	gO = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(E))) = gO
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+17)) = uint16(cR)
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(E)+19)) = uint8(cR)
aG:
	goto j
s:
	aH = 0
	ee = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	bH = Fn5972(m, l0, aC, ee, ef, aH)
	a = m.M
	b = m.StepsLeft
	if bH == aH {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = base.I64_extend_i32_u(bH) | -489626271744
	aI = 0
	m.StepsLeft = b - 1
	W = Fn1181(m, l0, 1, aI, aI)
	a = m.M
	b = m.StepsLeft
	if W == aI {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bI = ei - 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if 2 <= uint32(bJ) {
		goto aI
	}
	bM = bI
aJ:
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bh = *(*int64)(unsafe.Add(a, uint32(c+136)))
	*(*int64)(unsafe.Add(a, uint32(bN))) = bh
	if uint64(bh) < 18446743571198377984 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bh)&-1048576)))
	if bO == 0 {
		goto l
	}
	bP = 1
	ew = *(*int32)(unsafe.Add(a, uint32(bN-16)))
	m.StepsLeft = b - 1
	Fn1174(m, bO, W, bP, int32(uint32(ew)>>21), bP)
	a = m.M
	b = m.StepsLeft
l:
	ax = W
	goto p
t:
	af = ao + 8
	goto u
w:
	bo = af
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(q))) = dF
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(q))) = dE
	goto j
aK:
	if az != 3 {
		goto aL
	}
aM:
	bt = 3
	if uint32(bt) <= uint32(aa) {
		goto aN
	}
	ah = aa
aO:
	aG = aE
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+aG))))
	if uint32((dZ-97)&255) < 26 {
		goto aQ
	}
	goto i
y:
	if uint64(al) < 12884901888 {
		goto q
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if dW != 45 {
		goto aK
	}
	bp = 2
	if uint32(bp) <= uint32(aa) {
		goto aR
	}
	bq = aa
aS:
	ag = bq
	goto z
aR:
	bq = bp
	goto aS
B:
	base.MemoryCopy(m, H, V, ag)
	goto C
aL:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if dY != 45 {
		goto q
	}
	goto aM
aN:
	ah = bt
	goto aO
aT:
	if ah != 0 {
		goto aU
	}
aV:
	bv = ah + base.B2i32(17179869183 < uint64(al))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa - bv
	bw = bv
	goto D
aQ:
	bu = aG + 1
	if bu != ah {
		aG = bu
		goto aP
	}
	goto aT
aU:
	base.MemoryCopy(m, H, V, ah)
	goto aV
E:
	if uint64(A) < 21474836480 {
		p = o
		d = C
		Y = A
		S = R
		goto d
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if d0 != 45 {
		p = o
		d = C
		Y = A
		S = R
		goto d
	}
	goto F
G:
	ap = bx
	goto H
I:
	base.MemoryCopy(m, H|3, o, ap)
	goto J
aW:
	if S != 3 {
		goto aX
	}
aY:
	d9 = base.B2i32(uint32(d) < 3)
	if uint32(d) < 3 {
		D = d
		goto b
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bB = 48
	bC = 255
	bD = 9
	if base.B2i32(uint32(bD) < uint32((ea-bB)&bC))|base.B2i32(uint32(bD) < uint32((bz-bB)&bC)) != 0 {
		D = d
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((eb-48)&255) {
		D = d
		goto b
	}
	if uint32(d) < 3 {
		goto aZ
	}
	bE = 3
a0:
	aq = bE
	bF = 3
	goto O
K:
	if uint64(Y) < 12884901888 {
		D = d
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if bz != 45 {
		goto aW
	}
	goto L
M:
	bA = d
	goto N
aX:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if d8 != 45 {
		D = d
		goto b
	}
	goto aY
aZ:
	bE = d
	goto a0
P:
	base.MemoryCopy(m, H|7, p, aq)
	goto Q
aH:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	ay = aH
	goto k
aI:
	ej = m.G1
	aJ = 8
	bK = bJ - 1
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dG = *(*int64)(unsafe.Add(a, uint32(ek+aJ)))
	if uint64(dG) < 18446743571198377984 {
		goto g
	}
	ai = base.I32_wrap_i64(dG)
	ar = ai & -1048576
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	if el != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if em == 0 {
		goto g
	}
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar+int32(uint32(ai)>>6)&16380-192)))))
	if int32(uint32(en)>>(uint(int32(uint32(ai)>>3))%32))&1 != 0 {
		goto g
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	if eo == 1 {
		goto a2
	}
a3:
	es = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-4096)+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(et<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, es, ai, eu)
	a = m.M
	b = m.StepsLeft
g:
	bL = bK - 1
	if bL != 0 {
		aJ = aJ + 8
		bK = bL
		goto a1
	}
	ev = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bM = ev - 16
	goto aJ
a2:
	ep = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+68))
	er = *(*int32)(unsafe.Add(a, uint32(ej+172)))
	if eq != er {
		goto g
	}
	goto a3
ai:
	bQ = af
	goto aj
f:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(E))) = dI
	goto aG
a4:
	if aA != 3 {
		goto a5
	}
a6:
	b9 = 3
	if uint32(b9) <= uint32(ab) {
		goto a7
	}
	aS = ab
a8:
	aT = aS << 1
	aU = aL
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(aU+s))))
	if 26 <= uint32((eK-97)&65535) {
		goto f
	}
	ca = aU + 2
	if aT != ca {
		aU = ca
		goto a9
	}
	aV = aT - 2
	cb = 14
	if aV&cb == cb {
		goto ba
	}
	cc = 1
	aW = s
	aX = n
	cd = (int32(uint32(aV)>>(uint(cc)%32)) + cc) & 7
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(eL)
	ce = 1
	cf = aX + ce
	cg = aW + 2
	ch = cd - ce
	if ch != 0 {
		aW = cg
		aX = cf
		cd = ch
		goto bb
	}
	ci = cg
	cj = cf
bc:
	if 14 <= uint32(aV) {
		goto bd
	}
be:
	cp = aS + base.B2i32(17179869183 < uint64(am))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab - cp
	cq = cp
	goto as
ak:
	if uint64(am) < 12884901888 {
		goto f
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if ey != 45 {
		goto a4
	}
	bR = 2
	if uint32(bR) <= uint32(ab) {
		goto bf
	}
	bS = ab
bg:
	aM = bS
	goto al
bf:
	bS = bR
	goto bg
an:
	b1 = s
	b2 = n
	goto ap
aq:
	u = b1
	v = b2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eB)
	b3 = 2
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(u+b3))))
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(eC)
	b4 = 4
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(u+b4))))
	*(*uint8)(unsafe.Add(a, uint32(v+b3))) = uint8(eD)
	b5 = 6
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(u+b5))))
	*(*uint8)(unsafe.Add(a, uint32(v+3))) = uint8(eE)
	b6 = 8
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(u+b6))))
	*(*uint8)(unsafe.Add(a, uint32(v+b4))) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(u+10))))
	*(*uint8)(unsafe.Add(a, uint32(v+5))) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	*(*uint8)(unsafe.Add(a, uint32(v+b5))) = uint8(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(u+14))))
	*(*uint8)(unsafe.Add(a, uint32(v+7))) = uint8(eI)
	b7 = u + 16
	if b7 != s+aN {
		u = b7
		v = v + b6
		goto bh
	}
	goto ar
a5:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if eJ != 45 {
		goto f
	}
	goto a6
a7:
	aS = b9
	goto a8
ba:
	ci = s
	cj = n
	goto bc
bd:
	w = ci
	x = cj
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eM)
	ck = 2
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(w+ck))))
	*(*uint8)(unsafe.Add(a, uint32(x+1))) = uint8(eN)
	cl = 4
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(w+cl))))
	*(*uint8)(unsafe.Add(a, uint32(x+ck))) = uint8(eO)
	cm = 6
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(w+cm))))
	*(*uint8)(unsafe.Add(a, uint32(x+3))) = uint8(eP)
	cn = 8
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+cn))))
	*(*uint8)(unsafe.Add(a, uint32(x+cl))) = uint8(eQ)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(w+10))))
	*(*uint8)(unsafe.Add(a, uint32(x+5))) = uint8(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(w+12))))
	*(*uint8)(unsafe.Add(a, uint32(x+cm))) = uint8(eS)
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(w+14))))
	*(*uint8)(unsafe.Add(a, uint32(x+7))) = uint8(eT)
	co = w + 16
	if co != s+aT {
		w = co
		x = x + cn
		goto bi
	}
	goto be
at:
	if uint64(B) < 21474836480 {
		g = l
		e = F
		Z = B
		U = T
		goto e
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if eU != 45 {
		g = l
		e = F
		Z = B
		U = T
		goto e
	}
	goto au
av:
	aY = cs
	goto aw
ax:
	cB = l
	cC = cr
	goto az
aA:
	y = cB
	z = cC
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e0)
	cD = 2
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cD))))
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(e1)
	cE = 4
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cE))))
	*(*uint8)(unsafe.Add(a, uint32(z+cD))) = uint8(e2)
	cF = 6
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cF))))
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(e3)
	cG = 8
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cG))))
	*(*uint8)(unsafe.Add(a, uint32(z+cE))) = uint8(e4)
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+10))))
	*(*uint8)(unsafe.Add(a, uint32(z+5))) = uint8(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+12))))
	*(*uint8)(unsafe.Add(a, uint32(z+cF))) = uint8(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+14))))
	*(*uint8)(unsafe.Add(a, uint32(z+7))) = uint8(e7)
	cH = y + 16
	if cH != l+ct {
		y = cH
		z = z + cG
		goto bj
	}
	goto aB
bk:
	if U != 3 {
		goto bl
	}
	if uint32(e) < 3 {
		t = e
		goto a
	}
bm:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	cM = 48
	cN = 65535
	cO = 9
	if base.B2i32(uint32(cO) < uint32((fd-cM)&cN))|base.B2i32(uint32(cO) < uint32((cJ-cM)&cN)) != 0 {
		t = e
		goto a
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((fe-48)&65535) {
		t = e
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(ff)
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(fg)
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(fh)
	cP = e - 3
	if uint32(cP) <= uint32(e) {
		goto bn
	}
	cQ = 0
bo:
	t = cQ - base.B2i32(e != 3)
	goto a
aC:
	if uint64(Z) < 12884901888 {
		t = e
		goto a
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cJ != 45 {
		goto bk
	}
	goto aD
aE:
	cL = cK
	goto aF
bl:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if fc != 45 {
		t = e
		goto a
	}
	if 2 < uint32(e) {
		goto bm
	}
	t = e
	goto a
bn:
	cQ = cP
	goto bo
r:
	bf = 0
	goto ae
h:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	ay = 0
	goto k
R:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(fl)
	gP = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gP
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+66)))
	if fn == 0 {
		goto bp
	}
	cS = 100
	cT = 28277
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+66)))
	if fo^cT|(fp^cS) == 0 {
		a5 = cT
		at = cS
		a6 = 0
		au = an
		av = an
		a7 = an
		a8 = an
		goto o
	}
bp:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(a2)
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	r = *(*int32)(unsafe.Add(a, uint32(fr+56)))
	ac = r + 936
	fs = m.G0
	i = fs - 16
	m.G0 = i
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, i+2, ft)
	a = m.M
	b = m.StepsLeft
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(r+944))))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(i+10))))
	gQ = *(*int64)(unsafe.Add(a, uint32(ac)))
	gR = *(*int64)(unsafe.Add(a, uint32(i)+2))
	if base.B2i32(base.I64_extend_i32_u(fu^fv)&65535|(gQ^gR) == 0) == a2 {
		goto bq
	}
br:
	m.G0 = i + 16
	as = r + 946
	cU = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(r+954))))
	dJ = *(*int64)(unsafe.Add(a, _consts[16]))
	gU = *(*int64)(unsafe.Add(a, uint32(r)+946))
	if base.I64_extend_i32_u(cU^fy)&65535|(dJ^gU) == 0 {
		goto bs
	}
bt:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(fB)
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(as)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(fC)
	dK = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dK
	gW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gW
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(fD)
	*(*int64)(unsafe.Add(a, uint32(c))) = dK
	fE = *(*int32)(unsafe.Add(a, uint32(c)+87))
	*(*int32)(unsafe.Add(a, uint32(c)+7)) = fE
	cV = 0
	cW = c + 112
	m.StepsLeft = b - 1
	fF = Fn7587(m, l0, cV, c+16, c, cW)
	a = m.M
	b = m.StepsLeft
	if fF == cV {
		goto h
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+122)))
	if fG != 0 {
		goto bu
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	h = *(*int32)(unsafe.Add(a, uint32(fN+56)))
	ad = h + 936
	fO = m.G0
	j = fO - 16
	m.G0 = j
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, j+2, fP)
	a = m.M
	b = m.StepsLeft
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(h+944))))
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(j+10))))
	gX = *(*int64)(unsafe.Add(a, uint32(ad)))
	gY = *(*int64)(unsafe.Add(a, uint32(j)+2))
	if base.B2i32(base.I64_extend_i32_u(fQ^fR)&65535|(gX^gY) == 0) == 0 {
		goto bv
	}
bw:
	m.G0 = j + 16
	a3 = h + 946
	cX = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(h+954))))
	dL = *(*int64)(unsafe.Add(a, _consts[16]))
	g1 = *(*int64)(unsafe.Add(a, uint32(h)+946))
	if base.I64_extend_i32_u(cX^fU)&65535|(dL^g1) == 0 {
		goto bx
	}
by:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+955)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+954)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+953)))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+949))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+948)))
	a4 = f0
	cY = a3
	cZ = fX
	c0 = fZ
	c1 = fY
	c2 = f1
bz:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	a5 = f2
	at = c2
	a6 = a4
	au = cZ
	av = c0
	a7 = c1
	a8 = a4 & -256
	goto o
bq:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	*(*uint16)(unsafe.Add(a, uint32(ac)+8)) = uint16(fw)
	gS = *(*int64)(unsafe.Add(a, uint32(i)+2))
	*(*int64)(unsafe.Add(a, uint32(ac))) = gS
	gT = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(ac)+10)) = gT
	fx = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(ac)+18)) = uint16(fx)
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	K = i + 12
	m.StepsLeft = b - 1
	Fn2303(m, r+972, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn1585(m, r+976, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn2303(m, r+980, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn1585(m, r+984, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn2303(m, r+988, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn1585(m, r+992, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn1585(m, r+996, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	m.StepsLeft = b - 1
	Fn1585(m, ac - -64, K)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dJ
	m.StepsLeft = b - 1
	fz = Fn7586(m, l0, c+144)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto h
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	*(*uint16)(unsafe.Add(a, uint32(as)+8)) = uint16(fA)
	gV = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(as))) = gV
	goto bt
bu:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+119)))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+115))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+114)))
	a4 = fK
	cY = cW
	cZ = fH
	c0 = fJ
	c1 = fI
	c2 = fL
	goto bz
bv:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	*(*uint16)(unsafe.Add(a, uint32(ad)+8)) = uint16(fS)
	gZ = *(*int64)(unsafe.Add(a, uint32(j)+2))
	*(*int64)(unsafe.Add(a, uint32(ad))) = gZ
	g0 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(ad)+10)) = g0
	fT = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(ad)+18)) = uint16(fT)
	L = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	N = j + 12
	m.StepsLeft = b - 1
	Fn2303(m, h+972, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn1585(m, h+976, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn2303(m, h+980, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn1585(m, h+984, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn2303(m, h+988, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn1585(m, h+992, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn1585(m, h+996, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	Fn1585(m, ad - -64, N)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(cX)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dL
	m.StepsLeft = b - 1
	fV = Fn7586(m, l0, c+80)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		goto h
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(a3)+8)) = uint16(fW)
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(a3))) = g2
	goto by
S:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	*(*uint16)(unsafe.Add(a, uint32(ae)+8)) = uint16(f9)
	g5 = *(*int64)(unsafe.Add(a, uint32(k)+2))
	*(*int64)(unsafe.Add(a, uint32(ae))) = g5
	g6 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(ae)+10)) = g6
	ga = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(ae)+18)) = uint16(ga)
	O = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	P = k + 12
	m.StepsLeft = b - 1
	Fn2303(m, f+972, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn1585(m, f+976, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn2303(m, f+980, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn1585(m, f+984, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn2303(m, f+988, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn1585(m, f+992, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn1585(m, f+996, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	m.StepsLeft = b - 1
	Fn1585(m, ae - -64, P)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dM
	m.StepsLeft = b - 1
	gc = Fn7586(m, l0, c+80)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto h
	}
	c4 = f + 946
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(c4)+8)) = uint16(gd)
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c4))) = g8
	goto V
W:
	a9 = c - -64
	if aw != 0 {
		goto bA
	}
	c9 = 2
bB:
	gk = 45
	*(*uint8)(unsafe.Add(a, uint32(a9+c9))) = uint8(gk)
	if aw != 0 {
		goto bC
	}
	da = 3
bD:
	*(*int32)(unsafe.Add(a, uint32(da+a9))) = c8 | a8
	if aw != 0 {
		goto bE
	}
	db = 7
bF:
	Q = db + a9
	goto Z
bA:
	c9 = 3
	goto bB
bC:
	da = 4
	goto bD
bE:
	db = 8
	goto bF
X:
	dc = c + 67
	goto Y
aa:
	*(*uint8)(unsafe.Add(a, uint32(Q)+3)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(Q)+1)) = uint8(av)
	gl = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(gl)
	if au != 0 {
		goto bG
	}
	de = Q + 3
bH:
	df = de
	goto ab
bG:
	de = Q + 4
	goto bH
ac:
	aj = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(aj) < uint32(dh) {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn237(m, aj, dh, 21518956)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	goto ad
bL:
	if ba != 0 {
		goto bM
	}
	dj = 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dj
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+77)))
	bj = *(*int64)(unsafe.Add(a, uint32(c)+112))
	if uint64(bj) < 4294967296 {
		goto bO
	}
	dk = base.I32_wrap_i64(int64(uint64(bj) >> 32))
bP:
	m.StepsLeft = b - 1
	gq = Fn291(m, c - -64, gp, dk, base.I32_wrap_i64(bj))
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto bQ
	}
bR:
	dz = aj + 1
	if dg != dz {
		aj = dz
		goto bI
	}
	goto bK
bJ:
	gn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	di = 3
	ba = gn + aj<<(uint(di)%32)
	g9 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 8 - int32(uint32(base.I32_wrap_i64(base.I64_clz(g9)))>>(uint(di)%32))
	goto bL
bM:
	dj = ba
	goto bN
bO:
	dk = 1
	goto bP
bQ:
	dN = *(*int64)(unsafe.Add(a, uint32(c)+112))
	bb = base.I32_wrap_i64(int64(uint64(dN) >> 32))
	ak = base.I32_wrap_i64(dN)
	if uint32(ak) <= 2 {
		goto bS
	}
	if uint32(ak) < 1073741823 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gr + ds
	dt = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dt)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gs - ds
	be = dt
bT:
	if be == 0 {
		goto r
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+100))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dv == gu {
		goto bU
	}
	dy = dv
bV:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(gx+dy<<2))) = be
	gy = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gy + 1
	goto bR
m:
	be = bd
	goto bT
c:
	m.StepsLeft = b - 1
	gt = Fn5977(m, l0, bb, ak, 0)
	a = m.M
	b = m.StepsLeft
	bd = gt
	goto m
bW:
	du = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[43])))
	if du != 0 {
		bd = du
		goto m
	}
	goto c
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ak == 0 {
		goto bW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[44])))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ak == 1 {
		goto bX
	}
	if base.I32_extend8_s(bc) < 0 {
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[45]))))
	if dn == 255 {
		goto c
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(bb)+1)))
	if do < 0 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do)+uint32(_consts[45]))))
	if dp == 255 {
		goto c
	}
	dq = dm + dn<<8 + dp<<2
bY:
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr == 0 {
		goto c
	}
	bd = dr
	goto m
bX:
	dq = dm + bc<<2 + 16384
	goto bY
bU:
	dw = 1
	dx = 3
	m.StepsLeft = b - 1
	gv = Fn11042(m, dd, dw, 2, dx, dx, 268435455, 4, dw)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dy = gw
	goto bV
af:
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if gC != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto ag
bZ:
	gD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	goto b0
ah:
	ay = 0
	goto k
}
func Fn7759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, by, d, bz, am, bA, an, ao, A, ap, aq, P, B, ar, bB, as int32
	var at, Q, R, au, av, aw, ax, ay, az, aA, S, aB, T, bC, aC, C int32
	var U, bD, aD, s, aE, V, bE, t, G, bF, W, bG, bH, H, aF, aG int32
	var bI, X, aH, bJ, I, aI, bK, aJ, bL, p, bM, bN, aK, J, bO, aL int32
	var q, bP, c, Y, aM, f, bQ, bR, bS, bT, bU, aN, aO, aP, aQ, bV int32
	var aR, bW, bX, bY, bZ, w, b0, aS, aT, aU, u, b1, x, D, b2, b3 int32
	var Z, K, b4, b5, E, aa, aV, ab, aW, aX, L, aY, b6, aZ, h, b7 int32
	var e, b8, a0, a1, b9, a2, a3, ca, a4, cb, a5, a6, ac, cc, cd, ad int32
	var y, ce, a7, g, cf, a8, cg, ch, ci, a9, cj, ba, ck, bb, cl, cm int32
	var bc, cn, co, cp, bd, cq, cr, be, bf, cs, v, ct, cu, bg, cv, k int32
	var cw, cx, cy, cz, bh, bi, cA, bj, bk, ae, l, cB, cC, af, cD, cE int32
	var cF, bl, bm, cG, ag, cH, cI, cJ, bn, N, cK, bo, ah, bp, ai, bq int32
	var aj, br, cL, bs, bt, bu, bv, i, cM, r, cN, cO, cP, cQ, cR, cS int32
	var cT, bw, cU, cV, cW, cX, cY, ak, cZ, c0, n int32
	var bx, o, al, c1, O, F, c2, c3, c4, c5, c6, z, c7, c8, c9, da int64
	_, _, _, _, _, _, _, _, _ = cg, cl, cm, cw, cx, cy, cK, cU, cZ
	j = 0
	by = m.G0
	d = by - 80
	m.G0 = d
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(bz+32)))
	if bx&-4294967296 != -523986010112 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	bA = Fn10933(m, l0, l1, 6, 25531456, 25531448)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(an+24)))
	if o&-4294967296 == -523986010112 {
		goto w
	}
	if o&8796093022208 == 0 {
		goto x
	}
	ao = 4
y:
	A = 1
	ap = 3
	aq = 15
	P = 31
	B = base.I32_wrap_i64(o)
	ar = 127
	bB = int32(*(*int16)(unsafe.Add(a, uint32(B&aq<<(uint(A)%32))+uint32(_consts[46]))))
	as = ao
	at = base.I32_wrap_i64(int64(uint64(o)>>33)) & aq
	Q = int32(uint32(B)>>9)&ar - A
	R = int32(uint32(B)>>23) & P
	au = base.I32_wrap_i64(int64(uint64(o)>>40)) & A
	av = base.I32_wrap_i64(int64(uint64(o)>>37)) & ap
	aw = base.I32_wrap_i64(int64(uint64(o)>>28)) & P
	ax = int32(uint32(B)>>16)&ar - A
	ay = int32(uint32(B)>>4)&P + A
	az = base.I32_wrap_i64(int64(uint64(o&549755813888) >> 39))
	aA = bB
	S = base.I32_wrap_i64(int64(uint64(o)>>41)) & ap
z:
	aB = 16
	T = *(*int32)(unsafe.Add(a, uint32(an+aB)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bC&aB == 0 {
		goto A
	}
	C = T
B:
	U = 0
	bD = m.G0
	aD = 16
	s = bD - aD
	m.G0 = s
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE&aD == U {
		goto C
	}
	t = C
	G = aE
D:
	if G&1024 == 0 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aF = H + 1
	m.StepsLeft = b - 1
	aG = Fn1061(m, aF)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto F
	}
	I = aG
	aI = G
G:
	if H != 0 {
		goto H
	}
I:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(I+H))) = uint8(bL)
	p = I
d:
	m.G0 = s + 16
	if p == 0 {
		goto c
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = al
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	if R != 0 {
		goto J
	}
K:
	if 0 <= Q {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ay
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(az)
	switch S - aK {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		J = S
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	m.StepsLeft = b - 1
	bO = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = c1
	aL = 16
	q = d + aL
	bP = m.G0
	c = bP - 160
	m.G0 = c
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = O
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = F
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Y
	aM = 24
	f = d + aM
	c2 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c2
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bQ
	c3 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = c4
	bR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Y
	bT = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bT
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+44))
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = c5
	aN = c + aM
	m.StepsLeft = b - 1
	Fn2209(m, c+144, c+aL, aN)
	a = m.M
	b = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if aO == Y {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
m:
	m.G0 = c + 160
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	switch co {
	case 0:
		goto R
	default:
	case 2:
		goto S
	case 4:
		goto T
	case 6:
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return n
u:
	am = base.I32_wrap_i64(bx)
	if am != 0 {
		n = am
		goto a
	}
	goto v
c:
	n = 0
	goto a
w:
	as = 3
	at = 6
	Q = j
	R = j
	au = j
	av = j
	aw = j
	ax = j
	ay = j
	az = j
	aA = j
	S = 0
	goto z
x:
	ao = 3
	goto y
A:
	m.StepsLeft = b - 1
	aC = Fn5955(m, T, l0)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto c
	}
	C = aC
	goto B
C:
	m.StepsLeft = b - 1
	V = Fn5955(m, C, l0)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		p = U
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	t = V
	G = bE
	goto D
E:
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if G&64 != 0 {
		goto V
	}
	W = bF
W:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W + bG<<1
	m.StepsLeft = b - 1
	Fn6423(m, s+12, l0, s+4)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	p = bH
	goto d
V:
	W = t + 8
	goto W
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	X = 0
	m.StepsLeft = b - 1
	aH = Fn5610(m, bI, X, aF, X, l0)
	a = m.M
	b = m.StepsLeft
	if aH == X {
		p = U
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	I = aH
	aI = bJ
	goto G
H:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aI&64 != 0 {
		goto X
	}
	aJ = bK
Y:
	base.MemoryCopy(m, I, aJ, H)
	goto I
X:
	aJ = t + 8
	goto Y
J:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aw
	goto K
L:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ax
	goto M
P:
	J = as
	goto e
O:
	J = 2
	goto e
N:
	J = 1
	goto e
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bc == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cn = Fn2210(m, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto m
Z:
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto b
Q:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = z
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aP
	aQ = d + 36
	c7 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c7
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bV
	c8 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = c8
	aR = d + 48
	c9 = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = c9
	bW = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 12884901889
	bY = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = da
	m.StepsLeft = b - 1
	w = Fn909(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	m.StepsLeft = b - 1
	b0 = Fn2272(m, w, c+8, aN)
	a = m.M
	b = m.StepsLeft
	aS = b0 & 255
	if aS&1 != 0 {
		goto aa
	}
	x = w
ab:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b3 = m.G0
	Z = b3 - 48
	m.G0 = Z
	m.StepsLeft = b - 1
	K = Fn8485(m, Z+12, base.I32_wrap_i64(O), D, D, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b4 = Fn9975(m, K, base.B2i32(b2 != D), c+24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K))) = 25543456
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if b5 != 2 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if E == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aV = 0
	if base.B2i32(aa == aV)|base.B2i32(aa == 25542640) == aV {
		goto ac
	}
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aW = 0
	if base.B2i32(ab == aW)|base.B2i32(ab == 25542640) == aW {
		goto ae
	}
af:
	if E == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = Z + 48
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aX <= 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if aX == 7 {
		goto ah
	}
	aZ = 4
ai:
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aZ)
	if x == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if h == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b7 != 1178881536 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	e = h + 24
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(e))) = 25887356
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+408)))
	if b8 == 1 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 25882208
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+344)))
	if b9 == 1 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879664
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if ca == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if a4 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
n:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cb != 1 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 != 25542640 {
		goto an
	}
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if a6 == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25887324
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ac != 0 {
		goto ap
	}
aq:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if h == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
g:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if ce != 1314014720 {
		goto h
	}
	a7 = y + 8
	g = *(*int32)(unsafe.Add(a, uint32(a7)+520))
	if g == 0 {
		goto p
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1488)))
	if cf == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+1480))
	if a8 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	cg = Fn9543(m, g+1016)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+952)) = 25837860
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+956)))
	if ch&4 == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+968))
	a9 = ci - 4
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cj - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+968))
	bb = ck - 4
	if bb == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	cl = Fn9543(m, g+472)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cm = Fn9543(m, g+8)
	a = m.M
	b = m.StepsLeft
	if g == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	Fn9909(m, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if y == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aT != 0 {
		goto ar
	}
as:
	aU = aS & 6
	u = *(*int32)(unsafe.Add(a, uint32(w)))
	if u != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto Z
	}
	x = 0
	goto ab
ar:
	m.StepsLeft = b - 1
	Fn9904(m, aT)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	if u == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b1 != 1314014720 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9910(m, u+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if u == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
j:
	goto au
ac:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	L = Fn909(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aY
	goto b
ah:
	aZ = 2
	goto ai
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+400))
	if a0 != 25542640 {
		goto av
	}
aw:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+408)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(e)+400)) = a1
	goto ak
av:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto aw
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+336))
	if a2 != 25542640 {
		goto ax
	}
ay:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+344)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = a3
	goto am
ax:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto ay
an:
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	goto aq
R:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ct+32))) = base.I64_extend_i32_u(v)
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = cu & -1048576
	cv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cv != 0 {
		n = v
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	cw = 48
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(int32(5736))))
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(cz) < uint32(bh) {
		n = v
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	cA = *(*int32)(unsafe.Add(a, uint32(bi)+968))
	if cA != 0 {
		n = v
		goto a
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if bk == -1 {
		goto aA
	}
	ae = bk
aB:
	if uint32(bj) < uint32(ae) {
		n = v
		goto a
	}
	l = bi + 832
	cB = 5
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC+172)))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+112))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+968))
	if cE != 0 {
		goto k
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(bl)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(bj) | base.I64_extend_i32_u(ae)<<32
	if cF == bm {
		goto aC
	}
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(cW)
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if cX != 99 {
		goto k
	}
aD:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(cB))
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(cY)+68))
	cZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ak)+1260)), base.Ui32(int32(2))))
	c0 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+1276)), uint32(c0))
	m.StepsLeft = b - 1
	Fn7353(m, ak)
	a = m.M
	b = m.StepsLeft
k:
	n = v
	goto a
l:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if cr != 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	if be == bf {
		goto r
	}
	m.StepsLeft = b - 1
	cs = Fn2277(m, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	n = 0
	goto a
S:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto l
U:
	if l0 != 0 {
		goto aE
	}
aF:
	goto l
T:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto l
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cp + bd
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cq - bd
	goto aF
az:
	n = 0
	goto a
aA:
	ae = bh
	goto aB
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(cG)+68))
	if ag != af {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)+112))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+968))
	if cI&-2 == 2 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ)+3668)) = uint8(bn)
	N = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	cK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+944))
	if bo == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(N)+940))
	bp = bo << 2
	ai = bp - 4
	bq = 28
	if ai&bq != bq {
		goto aG
	}
	bv = ah
aH:
	if uint32(ai) < 28 {
		goto t
	}
	i = bv
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+2316)) = uint8(r)
	cN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*uint8)(unsafe.Add(a, uint32(cN)+2316)) = uint8(r)
	cO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*uint8)(unsafe.Add(a, uint32(cO)+2316)) = uint8(r)
	cP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint8)(unsafe.Add(a, uint32(cP)+2316)) = uint8(r)
	cQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*uint8)(unsafe.Add(a, uint32(cQ)+2316)) = uint8(r)
	cR = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*uint8)(unsafe.Add(a, uint32(cR)+2316)) = uint8(r)
	cS = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*uint8)(unsafe.Add(a, uint32(cS)+2316)) = uint8(r)
	cT = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*uint8)(unsafe.Add(a, uint32(cT)+2316)) = uint8(r)
	bw = i + 32
	if bw != ah+bp {
		i = bw
		goto aI
	}
t:
	cU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(int32(1))))
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if cV == 99 {
		goto aD
	}
	goto k
s:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	aj = ah
	br = 0 - (int32(uint32(ai)>>2)+1)&7
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+2316)) = uint8(bs)
	bt = aj + 4
	bu = br + bs
	if bu != 0 {
		aj = bt
		br = bu
		goto aJ
	}
	bv = bt
	goto aH
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ei, c, I, ej, ek, ar, el, D, em, bG, E, d, r, bH, bI int32
	var bJ, as, J, en, eo, ep, eq, at, au, bK, bL, bM, av, bN, er, bO int32
	var bP, bQ, bR, n, bS, bT, s, bU, bV, es, bW, et, eu, ev, aw, ax int32
	var bX, bY, ay, bZ, b0, ew, b1, b2, b3, K, b4, az, ex, b5, b6, L int32
	var b7, aA, b8, b9, ca, cb, aB, cc, N, cd, ey, ez, eA, eB, aC, aD int32
	var ce, cf, cg, aE, ch, eC, ci, cj, ck, aF, aG, aH, cl, cm, aI, cn int32
	var eD, co, cp, aJ, aK, cq, aL, cr, cs, t, ct, cu, eE, eF, cv, eG int32
	var eH, aM, aN, cw, cx, cy, aO, cz, cA, eI, cB, cC, aP, cD, cE, i int32
	var eJ, O, u, j, aQ, aR, cF, k, P, cG, aS, eK, aT, v, eL, cH int32
	var eM, eN, aU, aV, eO, eP, eQ, eR, eS, eT, eU, eV, Q, aW, eW, eX int32
	var aX, aY, cI, cJ, aZ, eY, a0, eZ, e0, e1, e2, e3, e4, e5, e6, R int32
	var a1, cK, cL, a2, F, cM, e7, cN, cO, e8, e9, S, cP, a3, cQ, fa int32
	var cR, fb, a4, o, w, e, a5, a6, fc, cS, cT, T, U, cU, cV, cW int32
	var cX, cY, cZ, a7, c0, c1, x, a8, V, fd, c2, fe, c3, ff, fg, a9 int32
	var ba, c4, bb, bc, c5, fh, c6, c7, W, X, c8, Y, c9, bd, da, db int32
	var dc, dd, de, p, be, df, dg, bf, dh, di, bg, dj, dk, bh, dl, dm int32
	var fi, fj, y, Z, dn, aa, bi, l, do, z, bj, bk, dp, dq, dr, ds int32
	var dt, du, dv, q, dw, dx, G, bl, bm, dy, dz, dA, dB, bn, dC, dD int32
	var fk, dE, fl, h, dF, f, fm, ab, fn, fo, fp, fq, fr, fs, ft, dG int32
	var fu, fv, fw, bo, fx, fy, fz, fA, fB, fC, fD, fE, ac, dH, ad, bp int32
	var ae, dI, fF, bq, dJ, br, dK, dL, bs, dM, A, af, dN, dO, ag, fG int32
	var fH, dP, fI, fJ, dQ, dR, fK, fL, dS, bt, fM, ah, dT, ai, bu, aj int32
	var dU, fN, bv, dV, bw, dW, dX, bx, dY, B, ak, dZ, d0, al, fO, fP int32
	var d1, fQ, fR, d2, d3, fS, fT, d4, by, g, fU, d5, am, bz, d6, d7 int32
	var fV, fW, bA, bB, bC, d8, d9, ea, bD, eb, bE, ec, ed, ee, H, an int32
	var ao, ap, fX, bF, aq, fY, fZ int32
	var f0, ef, f1, f2, f3, f4, f5, f6, f7, f8, eg, eh int64
	C = 0
	ei = m.G0
	c = ei - 112
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ej&16 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ar = Fn5955(m, I, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ar
	el = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = el
	if ar != 0 {
		D = ar
		goto p
	}
	aq = C
j:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	m.G0 = c + 112
	m.StepsLeft = b
	return aq
p:
	em = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if bG&64 != 0 {
		goto K
	}
	E = em
L:
	d = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bG&1024 != 0 {
		goto M
	}
	if E != 0 {
		goto N
	}
	n = 2
O:
	if 15 < uint32(d) {
		goto P
	}
	if d == 0 {
		goto d
	}
	bS = d & 3
	bT = 0
	if 4 <= uint32(d) {
		goto Q
	}
	bX = bT
	bY = C
R:
	ay = n + bY<<1
	bZ = bX
	b0 = bS
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	b1 = ew | bZ
	b2 = b0 - 1
	if b2 != 0 {
		ay = ay + 2
		bZ = b1
		b0 = b2
		goto S
	}
	b3 = b1
T:
	if 127 < uint32(b3&65535) {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eJ == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 103079215104
	O = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 | 1
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u == 0 {
		goto U
	}
	if 25 <= uint32(u) {
		goto V
	}
	cN = O
	cO = 0
W:
	if u != 0 {
		goto X
	}
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	S = e8
	cP = e9 + u
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cP
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a3&1024 != 0 {
		goto aa
	}
	fb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a3&64 != 0 {
		goto ab
	}
	a4 = fb
ac:
	if a4 != 0 {
		goto ad
	}
	o = 2
ae:
	if S != 0 {
		goto af
	}
	w = 1
ag:
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(e) <= 15 {
		goto ah
	}
	if uint32(e) <= uint32(e) {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 + 24
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ek
	D = I
	goto p
K:
	E = D + 8
	goto L
c:
	ap = 0
	fX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	bF = Fn5450(m, l0, fX, ap)
	a = m.M
	b = m.StepsLeft
	if bF == ap {
		aq = ap
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	m.StepsLeft = b - 1
	Fn11038(m, l0, 744, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	aq = ap
	goto j
P:
	aH = 0
	cl = d << 1
	cm = cl & 2147483616
	if cm == aH {
		goto q
	}
	aI = n
	cn = cm
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eD = Fn326(m, aI)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto ak
	}
	cE = 0
al:
	if cE == 0 {
		goto c
	}
	goto d
am:
	K = d & 2147483632
	if K == 0 {
		goto r
	}
	b4 = K
	az = r
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ex = Fn311(m, az)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		goto ao
	}
	aG = 0
s:
	if aG != 0 {
		goto d
	}
	goto c
M:
	if E != 0 {
		goto ap
	}
	r = 1
aq:
	if 15 < uint32(d) {
		goto am
	}
	if d == 0 {
		goto d
	}
	bH = d & 3
	bI = 0
	if 4 <= uint32(d) {
		goto ar
	}
	bK = bI
	bL = C
as:
	bM = bK
	av = r + bL
	bN = bH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bO = er | bM
	bP = 1
	bQ = bN - bP
	if bQ != 0 {
		bM = bO
		av = av + bP
		bN = bQ
		goto at
	}
	bR = bO
au:
	if 0 <= base.I32_extend8_s(bR) {
		goto d
	}
	goto c
ap:
	r = E
	goto aq
ar:
	bJ = bI
	as = C
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = r + as
	en = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	at = en | (eo | (ep | (eq | bJ)))
	au = as + 4
	if d&12 != au {
		bJ = at
		as = au
		goto av
	}
	if bH == 0 {
		bR = at
		goto au
	}
	bK = at
	bL = au
	goto as
N:
	n = E
	goto O
Q:
	s = n
	bU = bT
	bV = C
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	bW = 4
	et = int32(*(*uint16)(unsafe.Add(a, uint32(s+bW))))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	aw = es | (et | (eu | (ev | bU)))
	ax = bV + bW
	if d&12 != ax {
		s = s + 8
		bU = aw
		bV = ax
		goto aw
	}
	if bS == 0 {
		b3 = aw
		goto T
	}
	bX = aw
	bY = ax
	goto R
r:
	L = d & 15
	if L == 0 {
		goto ax
	}
	b7 = r + K
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if L == 1 {
		aF = aA
		goto t
	}
	b8 = L - 1
	b9 = 3
	ca = b8 & b9
	cb = 0
	if uint32(b9) <= uint32(L-2) {
		goto ay
	}
	ce = cb
	cf = aA
az:
	cg = ca
	aE = ce + K + r + 1
	ch = cf
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ci = eC | ch
	cj = 1
	ck = cg - cj
	if ck != 0 {
		cg = ck
		aE = aE + cj
		ch = ci
		goto aA
	}
	aF = ci
t:
	aG = base.B2i32(0 <= base.I32_extend8_s(aF))
	goto s
ao:
	b5 = 16
	b6 = b4 - b5
	if b6 != 0 {
		b4 = b6
		az = az + b5
		goto an
	}
	goto r
ax:
	aG = 1
	goto s
ay:
	aB = cb
	cc = aA
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = aB + b7
	cd = 4
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(N+cd))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	aC = ey | (ez | (eA | (eB | cc)))
	aD = aB + cd
	if b8&-4 != aD {
		aB = aD
		cc = aC
		goto aB
	}
	if ca == 0 {
		aF = aC
		goto t
	}
	ce = aD
	cf = aC
	goto az
q:
	aJ = cl & 30
	if aJ != 0 {
		goto aC
	}
	cD = 1
aD:
	cE = cD
	goto al
ak:
	co = 32
	cp = cn - co
	if cp != 0 {
		aI = aI + co
		cn = cp
		goto aj
	}
	goto q
aC:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(n+d&1073741808<<1))))
	if aJ == 2 {
		aP = aK
		goto u
	}
	cq = 1
	aL = int32(uint32(aJ-2) >> (uint(cq) % 32))
	cr = 3
	cs = aL & cr
	if uint32(cr) <= uint32(aL-cq) {
		goto aE
	}
	cw = aK
	cx = aH
aF:
	cy = 1
	aO = d<<(uint(cy)%32)&2147483616 + cx<<(uint(cy)%32) + n + 2
	cz = cw
	cA = cs
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	cB = eI | cz
	cC = cA - 1
	if cC != 0 {
		aO = aO + 2
		cz = cB
		cA = cC
		goto aG
	}
	aP = cB
u:
	cD = base.B2i32(uint32(aP&65535) < 128)
	goto aD
aE:
	t = d<<1&2147483616 + n + 8
	ct = aK
	cu = aH
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	cv = 4
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(t-cv))))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(t-6))))
	aM = eE | (eF | (eG | (eH | ct)))
	aN = cu + cv
	if aL&2147483644 != aN {
		t = t + 8
		ct = aM
		cu = aN
		goto aH
	}
	if cs == 0 {
		aP = aM
		goto u
	}
	cw = aM
	cx = aN
	goto aF
f:
	if H != O {
		goto aI
	}
aJ:
	switch ao {
	case 0, 2:
		goto c
	default:
		aq = an
		goto j
	}
U:
	S = O
	cP = 0
	goto Z
V:
	j = c + 60
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = u + aQ
	if base.B2i32(uint32(aR) < uint32(aQ))|base.B2i32(1073741823 < uint32(aR)) == 0 {
		goto aK
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if aT&1 != 0 {
		goto aL
	}
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(aT)+74)) = uint8(eN)
	F = 0
g:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if F == 0 {
		goto aM
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cN = cM
	cO = e7
	goto W
k:
	F = a2
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cL
	a2 = 1
	goto k
aN:
	m.StepsLeft = b - 1
	cJ = Fn1064(m, P, k)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto aO
	}
	cK = cJ
aP:
	cL = cK
	goto v
w:
	if aX != 0 {
		goto aQ
	}
aR:
	cL = aY
	goto v
aS:
	aU = 0
	aV = aS & -2
	eO = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+172)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+112))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+968))
	if eS != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3511(m, eO+832)
	a = m.M
	b = m.StepsLeft
	switch aU {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cF = 1
	k = cF << (uint(0-base.I32_clz(aR-cF)) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P != c+76 {
		goto aN
	}
	m.StepsLeft = b - 1
	cG = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		aX = aQ
		aY = cG
		cI = P
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if aS&1 != 0 {
		goto aS
	}
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(eK)
	F = 0
	goto g
aL:
	v = aT & -2
	if v != 0 {
		goto aW
	}
aX:
	F = 0
	goto g
aW:
	eL = *(*int32)(unsafe.Add(a, uint32(v)+160))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = eL + cH
	m.StepsLeft = b - 1
	Fn1069(m, v, 129, 0)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, uint32(v)+160))
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = eM - cH
	goto aX
aY:
	if aW == 0 {
		a2 = aU
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = eW
	aY = aW
	cI = eX
	goto w
x:
	goto aY
l:
	aW = 0
	goto x
m:
	if Q != 0 {
		aW = Q
		goto x
	}
	if aV == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6684(m, aV)
	a = m.M
	b = m.StepsLeft
	goto l
aT:
	m.StepsLeft = b - 1
	eV = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	Q = eV
	goto m
aV:
	m.StepsLeft = b - 1
	eU = Fn1064(m, aU, k)
	a = m.M
	b = m.StepsLeft
	Q = eU
	goto m
aU:
	m.StepsLeft = b - 1
	eT = Fn1063(m, k, 1)
	a = m.M
	b = m.StepsLeft
	Q = eT
	goto m
aQ:
	base.MemoryCopy(m, aY, cI, aX)
	goto aR
aO:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ&1 == 0 {
		goto aZ
	}
	a0 = aZ & -2
	eZ = *(*int32)(unsafe.Add(a, uint32(a0)+112))
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+172)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+112))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+968))
	if e3 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3511(m, eZ+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+73)) = uint8(eY)
	F = 0
	goto g
a3:
	if a1 == 0 {
		a2 = 0
		goto k
	}
	cK = a1
	goto aP
y:
	goto a3
n:
	a1 = 0
	goto y
o:
	if R != 0 {
		a1 = R
		goto y
	}
	if a0 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn6684(m, a0)
	a = m.M
	b = m.StepsLeft
	goto n
a0:
	m.StepsLeft = b - 1
	e6 = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	R = e6
	goto o
a2:
	m.StepsLeft = b - 1
	e5 = Fn1064(m, P, k)
	a = m.M
	b = m.StepsLeft
	R = e5
	goto o
a1:
	m.StepsLeft = b - 1
	e4 = Fn1063(m, k, 1)
	a = m.M
	b = m.StepsLeft
	R = e4
	goto o
aM:
	H = cM
	an = 0
	ao = 1
	goto f
X:
	base.MemoryFill(m, cN+cO, int32(0), u)
	goto Y
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	X = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if X != 0 {
		goto a4
	}
	y = W
	Z = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	dn = 1
	if y != 0 {
		goto a6
	}
	aa = dn
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	f0 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f0
	bi = c + 57
	ef = *(*int64)(unsafe.Add(a, uint32(c+32)))
	l = base.I32_wrap_i64(ef)
	if l != 0 {
		goto a8
	}
a9:
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+2)) = uint8(fk)
ba:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	if fl != 1 {
		H = y
		an = dn
		ao = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	f1 = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f2
	h = c + 16
	dF = 0
	f = *(*int32)(unsafe.Add(a, uint32(c+24)+4))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fm == 24931 {
		goto bb
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fo == 25195 {
		goto h
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fp == 25451 {
		goto h
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fq == 26731 {
		goto h
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fr == 27499 {
		goto h
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fs != 28267 {
		goto bc
	}
h:
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if ft != 3 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(dG+2))))
	if fu^25977|(fv^115) != 0 {
		goto a
	}
	g = 8500503
b:
	if g != 0 {
		goto bd
	}
	d5 = aa
	am = Z
be:
	bz = -16
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[48]))))
	d7 = d6 << 2
	fV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[49])))
	if am != fV {
		goto z
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[50])))
	bA = 0
	if am == bA {
		bE = bA
		goto A
	}
	bB = d5
	bC = fW
	d8 = am
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if d9 == ea {
		goto bh
	}
	bE = d9 - ea
A:
	if bE != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d6) | -541165879296
	ec = 1
	H = y
	an = ec
	ao = ec
	goto f
aa:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cQ == 0 {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a3&64 != 0 {
		goto bi
	}
	cR = fa
bj:
	base.MemoryCopy(m, S, cR, cQ)
	goto e
bi:
	cR = i + 8
	goto bj
ab:
	a4 = i + 8
	goto ac
ad:
	o = a4
	goto ae
af:
	w = S
	goto ag
ah:
	if e == 0 {
		goto e
	}
	a5 = o
	a6 = w
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(fc)
	cS = a5 + 2
	if uint32(cS) < uint32(o+e<<1) {
		a5 = cS
		a6 = a6 + 1
		goto bk
	}
	goto e
ai:
	cT = int32(uint32(e) >> 5)
	if cT != 0 {
		goto bl
	}
bm:
	if e&16 != 0 {
		goto bn
	}
bo:
	cZ = e & 15
	if cZ == 0 {
		goto B
	}
	a7 = e & 1073741808
	c0 = e & 3
	c1 = 0
	if 4 <= uint32(cZ) {
		goto bp
	}
	ba = c1
bq:
	c4 = 1
	bb = o + (e<<(uint(c4)%32)&2147483616 + ba<<(uint(c4)%32))
	bc = w + (ba + a7)
	c5 = c0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(fh)
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		bb = bb + 2
		bc = bc + c6
		c5 = c7
		goto br
	}
B:
	goto e
bl:
	T = o
	U = w
	cU = cT
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, T, U)
	a = m.M
	b = m.StepsLeft
	cV = 32
	m.StepsLeft = b - 1
	Fn321(m, T+cV, U+16)
	a = m.M
	b = m.StepsLeft
	cW = cU - 1
	if cW != 0 {
		T = T - -64
		U = U + cV
		cU = cW
		goto bs
	}
	goto bm
bn:
	cX = 4
	cY = int32(uint32(e)>>(uint(cX)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, o+cY<<5, w+cY<<(uint(cX)%32))
	a = m.M
	b = m.StepsLeft
	goto bo
bp:
	x = o + a7<<1
	a8 = c1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = a8 + (w + a7)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(fd)
	c2 = 2
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(x+c2))))
	*(*uint8)(unsafe.Add(a, uint32(V+1))) = uint8(fe)
	c3 = 4
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(x+c3))))
	*(*uint8)(unsafe.Add(a, uint32(V+c2))) = uint8(ff)
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(x+6))))
	*(*uint8)(unsafe.Add(a, uint32(V+3))) = uint8(fg)
	a9 = a8 + c3
	if e&12 != a9 {
		x = x + 8
		a8 = a9
		goto bt
	}
	if c0 == 0 {
		goto B
	}
	ba = a9
	goto bq
a4:
	c8 = X & 3
	if c8 != 0 {
		goto bu
	}
	de = W
bv:
	if 4 <= uint32(X) {
		goto bw
	}
bx:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	y = fi
	Z = fj
	goto a5
bu:
	Y = W
	c9 = c8
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32((bd-65)&255) < 26 {
		goto bz
	}
	da = bd
bA:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(da)
	db = 1
	dc = Y + db
	dd = c9 - db
	if dd != 0 {
		Y = dc
		c9 = dd
		goto by
	}
	de = dc
	goto bv
bz:
	da = bd + 32
	goto bA
bw:
	p = de
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((be-65)&255) < 26 {
		goto bC
	}
	df = be
bD:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(df)
	dg = p + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if uint32((bf-65)&255) < 26 {
		goto bE
	}
	dh = bf
bF:
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(dh)
	di = p + 2
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if uint32((bg-65)&255) < 26 {
		goto bG
	}
	dj = bg
bH:
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dj)
	dk = p + 3
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if uint32((bh-65)&255) < 26 {
		goto bI
	}
	dl = bh
bJ:
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dl)
	dm = p + 4
	if dm != W+X {
		p = dm
		goto bB
	}
	goto bx
bC:
	df = be + 32
	goto bD
bE:
	dh = bf + 32
	goto bF
bG:
	dj = bg + 32
	goto bH
bI:
	dl = bh + 32
	goto bJ
a6:
	aa = y
	goto a7
i:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(bi)+1)) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(bi)+2)) = uint8(dE)
	goto ba
a8:
	do = base.I32_wrap_i64(int64(uint64(ef) >> 32))
	z = 0
	bj = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(z+do))))
	if uint32((bk&223-65)&255) < 26 {
		dq = 1
		goto C
	}
	if uint32((bk-48)&255) < 10 {
		dq = 2
		goto C
	}
	if base.B2i32(z == 0)|base.B2i32(bk != 45) != 0 {
		goto i
	}
	dp = z + 1
	if uint32(dp) < uint32(l) {
		dt = z
		du = dp
		dv = bj
		goto D
	}
	goto i
E:
	goto a9
D:
	if uint32(dt-3) <= 5 {
		goto bL
	}
	dD = dv
bM:
	if dD&255 != 0 {
		goto i
	}
	goto E
bN:
	dt = l
	du = l + 1
	dv = dr
	goto D
C:
	dr = dq | bj
	ds = z + 1
	if l != ds {
		z = ds
		bj = dr
		goto bK
	}
	goto bN
bL:
	q = du
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(q) {
		goto E
	}
	dw = l - q
	dx = 0
	G = dx
	bl = dx
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(G+(q+do)))))
	if uint32((bm&223-65)&255) < 26 {
		goto bQ
	}
	if 10 <= uint32((bm-48)&255) {
		goto bR
	}
	dy = 2
bS:
	dz = dy | bl
	dA = G + 1
	if dw != dA {
		G = dA
		bl = dz
		goto bP
	}
	bn = dw
	dC = dz
bT:
	if uint32(bn-3) < 6 {
		q = bn + q + 1
		goto bO
	}
	dD = dC
	goto bM
bR:
	dB = G + q
	if base.B2i32(bm != 45)|base.B2i32(uint32(dB) <= uint32(q))|base.B2i32(uint32(l) <= uint32(dB+1)) != 0 {
		goto i
	}
	bn = G
	dC = bl
	goto bT
bQ:
	dy = 1
	goto bS
a:
	g = 0
	goto b
bb:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(h)))
	switch fn - 8 {
	case 0:
	default:
		goto a
	case 11:
		goto bU
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(ab)))
	if f6 != 7161683750956069737 {
		goto a
	}
	g = 8481493
	goto b
bU:
	f3 = *(*int64)(unsafe.Add(a, uint32(ab)))
	f4 = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	f5 = *(*int64)(unsafe.Add(a, uint32(ab+11)))
	if base.B2i32(f3^7163380306121618533|(f4^7002364546223268141)|(f5^7882825887411172453) == 0) == 0 {
		goto a
	}
	g = 8537609
	goto b
bc:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fw == 29547 {
		goto bV
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fA == 29549 {
		goto bW
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fD != 26482 {
		goto bX
	}
bY:
	eg = *(*int64)(unsafe.Add(a, uint32(h)))
	ac = base.I32_wrap_i64(eg)
	if ac != 0 {
		goto bZ
	}
	fI = 25926336
	fJ = *(*int32)(unsafe.Add(a, _consts[51]))
	dQ = fJ
	dR = fI
b0:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+ac))))
	if fK != 0 {
		bt = 0
		goto F
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dR-538896)))
	dS = fL
b1:
	bt = dS
F:
	g = bt
	goto b
bV:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(h)))
	switch fx - 7 {
	case 0:
		goto b2
	case 1:
	default:
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(bo)))
	if f7 != 8751164131487409524 {
		goto a
	}
	g = 8576630
	goto b
b2:
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	fz = *(*int32)(unsafe.Add(a, uint32(bo+3)))
	if fy^1835627120|(fz^2037539181) != 0 {
		goto a
	}
	g = 8578260
	goto b
bW:
	fB = *(*int32)(unsafe.Add(a, uint32(h)))
	if fB != 8 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = *(*int64)(unsafe.Add(a, uint32(fC)))
	if f8 != 7809639168886205801 {
		goto a
	}
	g = 8478183
	goto b
b3:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fM != 31348 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(h)))
	ah = base.I32_wrap_i64(eh)
	if ah != 0 {
		goto b4
	}
	fQ = 25926928
	fR = *(*int32)(unsafe.Add(a, _consts[52]))
	d2 = fR
	d3 = fQ
b5:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d2+ah))))
	if fS != 0 {
		by = 0
		goto G
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d3-538896)))
	d4 = fT
b6:
	by = d4
G:
	g = by
	goto b
bX:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if fE != 25715 {
		goto b3
	}
	goto bY
bZ:
	dH = base.I32_wrap_i64(int64(uint64(eg) >> 32))
	ad = dF
	bp = 147
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(uint32(bp) >> 1)
	dI = ae<<2 + ad
	fF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[51])))
	bq = dH
	dJ = ac
	br = fF
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dK != dL {
		goto b9
	}
	bs = 1
	dM = dJ - bs
	if dM != 0 {
		bq = bq + bs
		dJ = dM
		br = br + bs
		goto b8
	}
	A = ad
	af = ae
H:
	if af != 0 {
		ad = A
		bp = af
		goto b7
	}
	if A == 588 {
		bt = 0
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	dO = 0
	ag = dO
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(dN+ag))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ag+dH))))
	if fG != fH {
		dS = dO
		goto b1
	}
	dP = ag + 1
	if ac != dP {
		ag = dP
		goto ca
	}
	dQ = dN
	dR = A + 25926336
	goto b0
b9:
	if uint32(dL) <= uint32(dK) {
		A = ad
		af = ae
		goto H
	}
	A = dI + 4
	af = bp + (ae ^ -1)
	goto H
b4:
	dT = base.I32_wrap_i64(int64(uint64(eh) >> 32))
	ai = dF
	bu = 50
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(uint32(bu) >> 1)
	dU = aj<<2 + ai
	fN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[52])))
	bv = dT
	dV = ah
	bw = fN
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dW != dX {
		goto cd
	}
	bx = 1
	dY = dV - bx
	if dY != 0 {
		bv = bv + bx
		dV = dY
		bw = bw + bx
		goto cc
	}
	B = ai
	ak = aj
I:
	if ak != 0 {
		ai = B
		bu = ak
		goto cb
	}
	if B == 200 {
		by = 0
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	d0 = 0
	al = d0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+al))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(al+dT))))
	if fO != fP {
		d4 = d0
		goto b6
	}
	d1 = al + 1
	if ah != d1 {
		al = d1
		goto ce
	}
	d2 = dZ
	d3 = B + 25926928
	goto b5
cd:
	if uint32(dX) <= uint32(dW) {
		B = ai
		ak = aj
		goto I
	}
	B = dU + 4
	ak = bu + (aj ^ -1)
	goto I
bd:
	m.StepsLeft = b - 1
	fU = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	d5 = g
	am = fU
	goto be
cf:
	H = y
	an = ed
	ao = 0
	goto f
z:
	ed = 1
	ee = bz + ed
	if ee != 0 {
		bz = ee
		goto bf
	}
	goto cf
bh:
	bD = 1
	eb = d8 - bD
	if eb != 0 {
		bB = bB + bD
		bC = bC + bD
		d8 = eb
		goto bg
	}
	bE = bA
	goto A
aI:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto aJ
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aB, aC, aD, w, x, h, aE, aF, aG, aH, j, y, e, aI, aJ int64
	var aK, aL int64
	var aM, b, aN, z, A, B, k, aO, l, C, aP, aQ, D, E, aR, n int32
	var F, o, G, H, aS, aT, aU, I, aV, J, K, aW, L, N, O, P int32
	var Q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, p, R, S, a6, q, T int32
	var r, a7, a8, U, V, W, X, f, a9, ba, Y, Z, aa, bb, ab, ac int32
	var ad, ae, bc, af, ag, s, ah, bd, ai, be, bf, g, bg, aj, ak, al int32
	var bh, am, an, ao, ap, aq, ar, bi, t, bj, bk, as, at, au, bl, bm int32
	var bn, bo, bp, u, bq, av, aw, d, br, bs, bt, bu int32
	var ax, ay, az, aA, i float64
	v = 0
	aM = m.G0
	b = aM - 336
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 8
	A = *(*int32)(unsafe.Add(a, uint32(aN-z)))
	B = 25536256
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = B
	k = *(*int32)(unsafe.Add(a, uint32(A+16)))
	aB = *(*int64)(unsafe.Add(a, uint32(A+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	l = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = k & 255
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = int32(uint32(k)>>(uint(z)%32)) & 15
	C = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 256 | C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b + 296 | C
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aQ != 0 {
		goto f
	}
	D = 8637704
g:
	E = b + 272
	m.StepsLeft = c - 1
	aR = Fn7953(m, l0, D, 8637704, E)
	a = m.M
	c = m.StepsLeft
	if aR == 0 {
		d = 0
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	n = base.I32_wrap_i64(aC)
	F = 255
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	o = base.I32_wrap_i64(aD)
	if n&F != o&F {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aU) < 2 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(I)+8))
	x = w & -4294967296
	if x == -523986010112 {
		goto c
	}
	if x != -498216206336 {
		goto i
	}
	L = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	N = base.I32_wrap_i64(w)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	if N == 0 {
		av = L
		aw = O
		goto d
	}
	P = 0
	Q = 5
	m.StepsLeft = c - 1
	aX = Fn8059(m, l0, l1, b+168, P, 11, Q, Q, b+240)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aX != 0 {
		goto e
	}
	d = P
a:
	br = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	m.G0 = b + 336
	m.StepsLeft = c
	return d
f:
	D = aP
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 16 <= uint32(n&255) {
		goto k
	}
	if 16 <= uint32(o&255) {
		goto j
	}
	G = 15
	H = 2
	aS = *(*int32)(unsafe.Add(a, uint32(o&G<<(uint(H)%32))+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n&G<<(uint(H)%32))+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	m.StepsLeft = c - 1
	Fn11038(m, l0, 749, b+16, 1)
	a = m.M
	c = m.StepsLeft
	d = 0
	goto a
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if a0 != a1 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if a2 != a3 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a4 != a5 {
		goto b
	}
	p = 0
	R = b + 160
	base.MemoryFill(m, R, p, int32(80))
	m.StepsLeft = c - 1
	S = Fn7832(m, l0, R)
	a = m.M
	c = m.StepsLeft
	if S == p {
		d = p
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(a6-16))) = base.I64_extend_i32_u(S) | -498216206336
	d = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 21474836485
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	aV = Fn6542(m, l0, I+8, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	if l1 != 0 {
		goto l
	}
	J = 8520143
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if K != 0 {
		goto n
	}
o:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = l0 + 12
	aw = aW
	goto d
l:
	J = 8481507
	goto m
n:
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
	goto o
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	q = 0
	T = b + 328
	r = b + 312
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	m.StepsLeft = c - 1
	a8 = Fn7815(m, l0, T, r, E, a7, b+128)
	a = m.M
	c = m.StepsLeft
	if a8 == q {
		d = q
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+240))
	W = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if base.B2i32(V == 5)&base.B2i32(W == 1) == U {
		goto p
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	aI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ax = base.F64_convert_i64_s(aI)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ax
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ay = base.F64_convert_i64_s(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = ay
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	az = base.F64_convert_i64_s(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = az
	aL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aA = base.F64_convert_i64_s(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = aA
	if l1 == 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	u = Fn7832(m, l0, b+160)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto t
	}
u:
	d = base.B2i32(u != 0)
	goto a
p:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = j
	X = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	y = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = base.I32_wrap_i64(y)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ba = base.I32_rem_s(f, int32(100))
	if ba != 0 {
		goto v
	}
	Y = 15
w:
	if Y&f != 0 {
		goto x
	}
	Z = 25534708
y:
	aa = 4
	bb = *(*int32)(unsafe.Add(a, uint32(a9<<2+Z-aa)))
	ab = f - 1601
	ac = 400
	ad = base.I32_div_s(ab, ac)
	ae = f - 1901
	bc = base.I32_div_s(ae, int32(-100))
	af = f - 1969
	ag = base.I32_div_s(af, aa)
	s = 31
	ah = 100
	bd = base.I32_rem_s(ae, ah)
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_s(X+(f*365+bb+ad+bc+ag)+(ab-ad*ac)>>(uint(s)%32)+int32(uint32(bd)>>(uint(s)%32))+(af-ag<<(uint(ai)%32))>>(uint(s)%32)-719051) * 86400
	be = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+280))
	g = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bg = base.I32_rem_s(g, ah)
	if bg != 0 {
		goto z
	}
	aj = 15
A:
	if g&aj != 0 {
		goto B
	}
	ak = 25534708
C:
	al = 4
	bh = *(*int32)(unsafe.Add(a, uint32(be<<(uint(ai)%32)+ak-al)))
	am = g - 1969
	an = base.I32_div_s(am, al)
	ao = g - 1601
	ap = 400
	aq = base.I32_div_s(ao, ap)
	ar = g - 1901
	bi = base.I32_div_s(ar, int32(-100))
	t = 31
	bj = base.I32_rem_s(ar, int32(100))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_s(bh+(bf+(an+(aq+g*365+bi))+(ao-aq*ap)>>(uint(t)%32)+int32(uint32(bj)>>(uint(t)%32))+(am-an<<2)>>(uint(t)%32))-719051) * 86400
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 36
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	at = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	au = b + 80
	bl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	m.StepsLeft = c - 1
	bn = Fn7838(m, l0, au, b - -64, b+48, b+160, b+44, T, bl, W, V, bm, au)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bn == as {
		d = q
		goto a
	}
	goto q
v:
	Y = 3
	goto w
x:
	Z = 25534656
	goto y
z:
	aj = 3
	goto A
B:
	ak = 25534656
	goto C
r:
	i = float64(0)
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = base.F64_sub(i, aA)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_sub(i, az)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = base.F64_sub(i, ay)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_sub(i, ax)
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bq-16))) = base.I64_extend_i32_u(u) | -498216206336
	goto u
}
func Fn8978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bk, f, g, V, W, q, bl, r, X, Y, bm, s, Z, h, aa float64
	var ab, t, ac, ad, ae, af, u, ag, i, ah, ai, v, w, aj, ak, al float64
	var x, am, j, an, ao, y float64
	var bn, ap, bo, bp, bq, aq, ar, as, br, at, bs, bt, bu, bv, bw, bx int32
	var by, bz, z, bA, bB, bC, bD, bE, bF, bG, bH, bI, au, av, bJ, bK int32
	var bL, bM, bN, aw, bO, ax, ay, bP, A, bQ, bR, az, bS, bT, bU, B int32
	var bV, bW, bX, k, aA, c, l, bY, bZ, b0, e, b1, aB, b2, aC, aD int32
	var b3, b4, b5, aE, d, aF, aG, b6, b7, b8, b9, ca, cb, n, C, aH int32
	var D, E, aI, F, G, aJ, H, aK, cc, aL, aM, aN, aO, I, aP, cd int32
	var ce, cf, cg, ch, ci, o, J, aQ, K, L, aR, N, O, aS, P, aT int32
	var cj, aU, aV, aW, aX, Q, aY, ck, cl, cm, cn, co, aZ, a0, cp, R int32
	var cq, cr, cs, ct, a1, S, a2, cu, a3, a4, cv, T, cw, cx, cy, a5 int32
	var a6, a7, cz, cA, cB, cC, cD, cE, a8, a9, cF, U, cG, cH, ba, bb int32
	var cI, cJ, cK, cL int32
	var cM, bc, bd, be, bf, cN, bg, bh, bi, bj int64
	p = float64(0)
	if l2 == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bn {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ap&1 == 0 {
		goto p
	}
	at = ap
q:
	if at&2 == 0 {
		goto r
	}
s:
	if 24 <= uint32(l1) {
		goto c
	}
	switch l1 {
	case 0, 5, 9, 12, 13, 14, 21:
		goto t
	case 1, 17:
		goto u
	case 2, 23:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 6:
		goto y
	case 7, 18:
		goto z
	case 8:
		goto A
	case 10, 11:
		goto B
	default:
	case 19:
		goto C
	case 20:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.StepsLeft = b
	return
i:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+204))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
j:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+204))
	m.StepsLeft = b - 1
	m.T0[cJ].(func(*base.Module, int32, int32, int32))(m, l0, 2, l3)
	a = m.M
	b = m.StepsLeft
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
p:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+124))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bq {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aq&20 == 4 {
		goto F
	}
	ar = -12
G:
	as = ar&aq | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(as)
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < br {
		goto a
	}
	at = as
	goto q
F:
	ar = -10
	goto G
r:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bu {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bw = bv | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bx {
		goto a
	}
	goto s
D:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bb = ba + l2
	if base.B2i32(ba < 0) != base.B2i32(bb < l2) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8970(m, l0, 20, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
A:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a5 = 1
	a6 = 7
	a7 = base.I32_div_s(cy-a5, a6)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l3)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cD = base.I32_div_s(cB-cC, a6)
	w = float64(6.048e+08)
	aj = base.F64_mul(base.F64_convert_i32_s(a7+cD+a5), w)
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	al = base.F64_sub(ak, base.F64_mul(base.F64_convert_i32_s(a7), w))
	m.StepsLeft = b - 1
	x = Fn578(m, base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), w), ak), al), aj)
	a = m.M
	b = m.StepsLeft
	if base.F64_lt(x, float64(0)) != 0 {
		goto H
	}
	am = x
I:
	j = base.F64_add(al, am)
	cE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cE <= 0 {
		goto J
	}
d:
	m.StepsLeft = b
	return
z:
	ac = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if l1 != 7 {
		goto K
	}
	a1 = int32(uint32(ct)>>3) & 15
L:
	S = cs - a1
	if S < 0 {
		goto M
	}
	a2 = S
N:
	ad = float64(8.64e+07)
	ae = base.F64_sub(ac, base.F64_mul(base.F64_convert_i32_s(a2), ad))
	af = float64(6.048e+08)
	m.StepsLeft = b - 1
	u = Fn578(m, base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), ad), ac), ae), af)
	a = m.M
	b = m.StepsLeft
	if base.F64_lt(u, float64(0)) != 0 {
		goto O
	}
	ag = u
P:
	i = base.F64_add(ae, ag)
	cu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cu <= 0 {
		goto Q
	}
e:
	m.StepsLeft = b
	return
y:
	bl = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+88))
	m.StepsLeft = b - 1
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, l0, 6, l3)
	a = m.M
	b = m.StepsLeft
	r = float64(8.64e+07)
	X = base.F64_mul(base.F64_convert_i32_s(cn), r)
	Y = base.F64_sub(bl, base.F64_mul(base.F64_convert_i32_s(ck-1), r))
	bm = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	s = Fn578(m, base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), r), bm), Y), X)
	a = m.M
	b = m.StepsLeft
	if base.F64_lt(s, float64(0)) != 0 {
		goto R
	}
	Z = s
S:
	h = base.F64_add(Y, Z)
	co = *(*int32)(unsafe.Add(a, uint32(l3)))
	if co <= 0 {
		goto T
	}
f:
	m.StepsLeft = b
	return
w:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+88))
	m.StepsLeft = b - 1
	o = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, l0, 6, l3)
	a = m.M
	b = m.StepsLeft
	J = 7
	aQ = o + J
	K = ce - int32(uint32(cd)>>3)&15
	if K < 0 {
		goto U
	}
	L = K
V:
	aR = 7
	N = base.I32_rem_s(L-cf+1, aR)
	if N < 0 {
		goto W
	}
	O = N
X:
	if uint32(J-O) < uint32(cg) {
		goto Y
	}
	aS = 1
Z:
	P = aS - O
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cj = base.I32_rem_s(L+(o-aT), int32(7))
	aU = P + cj
	if aQ == aU {
		goto aa
	}
	aV = 1
	aW = aQ - aU
	bj = base.I64_rem_s(base.I64_extend_i32_s(0-P)+(base.I64_extend_i32_s(aT)+base.I64_extend_i32_s(l2)*7), base.I64_extend_i32_s(aW))
	aX = P + base.I32_wrap_i64(bj) + base.I32_wrap_i64(bj>>63)&aW
	if aX <= aV {
		goto ab
	}
	Q = aX
ac:
	if Q < o {
		goto ad
	}
	aY = o
ae:
	m.StepsLeft = b - 1
	Fn8970(m, l0, 6, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8974(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8974(m, l0, 23)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
x:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	m.StepsLeft = b - 1
	n = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l3)
	a = m.M
	b = m.StepsLeft
	C = 7
	aH = n + C
	D = b7 - int32(uint32(b6)>>3)&15
	if D < 0 {
		goto af
	}
	E = D
ag:
	aI = 7
	F = base.I32_rem_s(E-b8+1, aI)
	if F < 0 {
		goto ah
	}
	G = F
ai:
	if uint32(C-G) < uint32(b9) {
		goto aj
	}
	aJ = 1
ak:
	H = aJ - G
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cc = base.I32_rem_s(E+(n-aK), int32(7))
	aL = H + cc
	if aH == aL {
		goto al
	}
	aM = 1
	aN = aH - aL
	bi = base.I64_rem_s(base.I64_extend_i32_s(0-H)+(base.I64_extend_i32_s(aK)+base.I64_extend_i32_s(l2)*7), base.I64_extend_i32_s(aN))
	aO = H + base.I32_wrap_i64(bi) + base.I32_wrap_i64(bi>>63)&aN
	if aO <= aM {
		goto am
	}
	I = aO
an:
	if I < n {
		goto ao
	}
	aP = n
ap:
	m.StepsLeft = b - 1
	Fn8970(m, l0, 5, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aG = aF + l2
	if base.B2i32(aF < 0) != base.B2i32(aG < l2) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8970(m, l0, 19, aG)
	a = m.M
	b = m.StepsLeft
	goto j
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		k = l2
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+132))
	m.StepsLeft = b - 1
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		k = l2
		goto k
	}
	if l2 == -2147483648 {
		goto E
	}
	k = 0 - l2
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2)))
	c = k + aA
	if base.B2i32(aA < 0) != base.B2i32(c < k) {
		goto c
	}
	l = 0
	bY = base.B2i32(c <= l)
	if bY&base.B2i32(B <= l) == l {
		goto aq
	}
	if B != 0 {
		d = c
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+132))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto ar
	}
	aE = c
as:
	d = aE
b:
	m.StepsLeft = b - 1
	Fn8970(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	goto j
v:
	az = 2
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, l0, az, l3)
	a = m.M
	b = m.StepsLeft
	cN = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	bg = base.I64_extend_i32_s(bU + 1)
	bh = base.I64_rem_s(cN+base.I64_extend_i32_s(l2), bg)
	m.StepsLeft = b - 1
	Fn8970(m, l0, az, base.I32_wrap_i64(bh>>63&bg+bh))
	a = m.M
	b = m.StepsLeft
	goto i
B:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bE {
		f = p
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bF&1 == 0 {
		goto at
	}
au:
	bk = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	f = bk
h:
	be = int64(*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	m.StepsLeft = b - 1
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aw = bN + 1
	bf = base.I64_rem_s(be+base.I64_extend_i32_s(l2), base.I64_extend_i32_s(aw))
	g = base.F64_add(f, base.F64_convert_i64_s((base.I64_extend_i32_s(base.I32_wrap_i64(bf>>63)&aw+base.I32_wrap_i64(bf))-be)*3600000))
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bO <= 0 {
		goto av
	}
g:
	m.StepsLeft = b
	return
t:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+84))
	m.StepsLeft = b - 1
	z = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bD {
		goto a
	}
	cM = int64(*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)))
	bc = base.I64_extend_i32_s(bC - z + 1)
	bd = base.I64_rem_s(cM+(base.I64_extend_i32_s(l2)-base.I64_extend_i32_s(z)), bc)
	m.StepsLeft = b - 1
	Fn8970(m, l0, l1, z+base.I32_wrap_i64(bd>>63&bc+bd))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
at:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+124))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bI {
		f = p
		goto h
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if au&20 == 4 {
		goto aw
	}
	av = -12
ax:
	bJ = av&au | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bK {
		f = p
		goto h
	}
	goto au
aw:
	av = -10
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
av:
	V = float64(1.838821689216e+17)
	if base.F64_gt(g, V) != 0 {
		goto az
	}
	W = float64(-1.84303902528e+17)
	if base.F64_lt(g, W) != 0 {
		goto aA
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto ay
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	q = g
	A = bP
l:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = q
	bQ = A&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bQ)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bR)
	goto g
az:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ax&16 != 0 {
		q = V
		A = ax
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
aA:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ay&16 != 0 {
		q = W
		A = ay
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
aq:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+88))
	m.StepsLeft = b - 1
	e = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	if e <= 32767 {
		goto aB
	}
	aC = 1
	if c <= aC {
		goto aC
	}
	aD = c
aD:
	d = aD
	goto b
aB:
	if c <= l {
		goto aE
	}
	if c <= e {
		d = c
		goto b
	}
	aB = 1
	b2 = base.I32_rem_s(c-aB, e)
	d = b2 + aB
	goto b
aE:
	b1 = base.I32_rem_s(c, e)
	d = b1 + e
	goto b
aC:
	aD = aC
	goto aD
ar:
	aE = 1
	goto as
af:
	E = D + C
	goto ag
ah:
	G = F + aI
	goto ai
aj:
	aJ = 8
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	m.StepsLeft = b
	return
am:
	I = aM
	goto an
ao:
	aP = I
	goto ap
U:
	L = K + J
	goto V
W:
	O = N + aR
	goto X
Y:
	aS = 8
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	m.StepsLeft = b
	return
ab:
	Q = aV
	goto ac
ad:
	aY = Q
	goto ae
R:
	Z = base.F64_add(X, s)
	goto S
aF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
T:
	aa = float64(1.838821689216e+17)
	if base.F64_gt(h, aa) != 0 {
		goto aG
	}
	ab = float64(-1.84303902528e+17)
	if base.F64_lt(h, ab) != 0 {
		goto aH
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		goto aF
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	t = h
	R = cp
m:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = t
	cq = R&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cq)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cr = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cr)
	goto f
aG:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aZ&16 != 0 {
		t = aa
		R = aZ
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
aH:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a0&16 != 0 {
		t = ab
		R = a0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
K:
	a1 = 1
	goto L
M:
	a2 = S + 7
	goto N
O:
	ag = base.F64_add(u, af)
	goto P
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
Q:
	ah = float64(1.838821689216e+17)
	if base.F64_gt(i, ah) != 0 {
		goto aJ
	}
	ai = float64(-1.84303902528e+17)
	if base.F64_lt(i, ai) != 0 {
		goto aK
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		goto aI
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	v = i
	T = cv
n:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = v
	cw = T&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cw)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cx = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cx)
	goto e
aJ:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a3&16 != 0 {
		v = ah
		T = a3
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
aK:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a4&16 != 0 {
		v = ai
		T = a4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
H:
	am = base.F64_add(aj, x)
	goto I
aL:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
J:
	an = float64(1.838821689216e+17)
	if base.F64_gt(j, an) != 0 {
		goto aM
	}
	ao = float64(-1.84303902528e+17)
	if base.F64_lt(j, ao) != 0 {
		goto aN
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto aL
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	y = j
	U = cF
o:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = y
	cG = U&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cG)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cH)
	goto d
aM:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a8&16 != 0 {
		y = an
		U = a8
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
aN:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a9&16 != 0 {
		y = ao
		U = a9
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
}
func Fn10018(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bs, k, bt, bu, d, e, bv, bw, B, aB, al, C, aC, am, D int32
	var E, bx, l, by, t, aD, F, aE, aF, G, aG, g, aH, bz, bA, H int32
	var aI, an, I, aJ, ao, J, K, bB, n, bC, u, aK, L, aL, aM, N int32
	var aN, h, ap, O, aO, aP, c, f, v, aq, P, ar, Q, R, bD, o int32
	var w, aQ, S, T, aR, bE, bF, bG, bH, bI, aS, aT, i, bJ, bK, bL int32
	var U, V, as, W, X, bM, p, aU, x, aV, Y, aW, aX, Z, aY, j int32
	var aZ, at, a0, bN, bO, a1, a2, a3, bP, y, z, a4, bQ, bR, a5, a6 int32
	var a7, aa, a8, ab, bS, au, a9, ac, ba, ad, bT, bU, bV, ae, bb, av int32
	var af, bc, aw, ag, ah, bW, q, bX, r, bY, bZ, ax, bd, ay, be, bf int32
	var b0, az, bg, aA, bh, bi, s, bj, b1, b2, ai, aj, bk, A, b3, b4 int32
	var bl, bm, bn, bo, bp, b5, b6, bq, br float64
	ak = 0
	bs = m.G0
	k = bs - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = ak
	*(*int32)(unsafe.Add(a, uint32(l6))) = ak
	bt = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ak < bt {
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bu == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d == 0 {
		aj = l0 + 68
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e <= 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	B = bw
m:
	bl = *(*float64)(unsafe.Add(a, uint32(B)))
	if l2 != 0 {
		goto n
	}
	bm = bl
o:
	if base.F64_gt(bm, l1) != 0 {
		aj = l0 + 68
		goto i
	}
	aH = e - 1
	if e <= 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+aH<<2)))
	H = bA
q:
	bn = *(*float64)(unsafe.Add(a, uint32(H)))
	if l2 != 0 {
		goto r
	}
	bo = bn
s:
	if base.F64_lt(bo, l1) == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ap == 0 {
		goto u
	}
	O = 1
	aO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if base.B2i32(aO <= 0)|base.B2i32(aO == O) != 0 {
		y = O
		z = d
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	if c == 0 {
		y = O
		z = d
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if f == 0 {
		y = O
		z = d
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if l2 != 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, aq, v, 1, k+8)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bp = l1
	aZ = bH
	at = bG
	a0 = bI
w:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	m.StepsLeft = b - 1
	a1 = m.T0[bO].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, f, bp, a0, aZ, 1, k)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto x
	}
	a2 = 0
y:
	if a2 != 0 {
		goto z
	}
	if at != 0 {
		A = c
		goto j
	}
	if a1 != 0 {
		A = f
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	y = base.B2i32(e <= bP)
	z = a3
f:
	a4 = 0
	if base.B2i32(y == a4)|base.B2i32(e <= a4) != 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+aH<<2)))
	a5 = bR
B:
	aj = a5 + 12
i:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bk == 0 {
		goto h
	}
	A = bk
j:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+68))
	*(*int32)(unsafe.Add(a, uint32(l5))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+72))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b4
h:
	m.G0 = k + 16
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 27
	goto h
l:
	B = 0
	goto m
n:
	aB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	al = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	C = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	am = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	D = base.B2i32(al == C) & base.B2i32(am != C)
	E = base.B2i32(am == C) & base.B2i32(al != C)
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	l = am + bx
	by = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	t = al + by
	if t <= l {
		goto C
	}
	G = l4 & 3
	if E&base.B2i32(G == 1) != 0 {
		goto D
	}
	if D&base.B2i32(G == 3) != 0 {
		goto E
	}
	if base.B2i32(G == 1)&D|base.B2i32(G == 3)&E != 0 {
		g = t
		goto b
	}
	if l4&12 == 4 {
		goto F
	}
	aG = l
G:
	g = aG
b:
	bm = base.F64_add(bl, base.F64_convert_i32_s(g))
	goto o
C:
	aD = 3
	F = l3 & aD
	if base.B2i32(F == 1)&E|base.B2i32(F == aD)&D != 0 {
		g = t
		goto b
	}
	if D&base.B2i32(F == 1) != 0 {
		goto H
	}
	if E&base.B2i32(F == 3) != 0 {
		goto I
	}
	aE = 12
	if l3&aE == aE {
		goto J
	}
	aF = l
K:
	g = aF
	goto b
H:
	g = l
	goto b
I:
	g = l
	goto b
J:
	aF = t
	goto K
D:
	g = l
	goto b
E:
	g = l
	goto b
F:
	aG = t
	goto G
p:
	H = 0
	goto q
g:
	aj = ai + 12
	goto i
L:
	a7 = 3
	aa = l3 & a7
	a8 = 4
	ab = l4 & a7
	bS = base.B2i32(ab == 1)
	au = 12
	a9 = e
	ac = e<<2 - a8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 0
	ad = a9 - 1
	bT = base.B2i32(e <= ad)
	if bT == ba {
		goto N
	}
	ae = ba
O:
	bq = *(*float64)(unsafe.Add(a, uint32(ae)))
	if l2 != 0 {
		goto P
	}
	br = bq
Q:
	if base.F64_le(br, l1) == 0 {
		goto R
	}
	if e <= ad {
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+ac)))
	ai = b2
	goto g
r:
	aI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	an = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	I = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	J = base.B2i32(an == I) & base.B2i32(ao != I)
	K = base.B2i32(ao == I) & base.B2i32(an != I)
	bB = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	n = ao + bB
	bC = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	u = an + bC
	if u <= n {
		goto T
	}
	N = l4 & 3
	if K&base.B2i32(N == 1) != 0 {
		goto U
	}
	if J&base.B2i32(N == 3) != 0 {
		goto V
	}
	if base.B2i32(N == 1)&J|base.B2i32(N == 3)&K != 0 {
		h = u
		goto c
	}
	if l4&12 == 4 {
		goto W
	}
	aN = n
X:
	h = aN
c:
	bo = base.F64_add(bn, base.F64_convert_i32_s(h))
	goto s
T:
	aK = 3
	L = l3 & aK
	if base.B2i32(L == 1)&K|base.B2i32(L == aK)&J != 0 {
		h = u
		goto c
	}
	if J&base.B2i32(L == 1) != 0 {
		goto Y
	}
	if K&base.B2i32(L == 3) != 0 {
		goto Z
	}
	aL = 12
	if l3&aL == aL {
		goto aa
	}
	aM = n
ab:
	h = aM
	goto c
Y:
	h = n
	goto c
Z:
	h = n
	goto c
aa:
	aM = u
	goto ab
U:
	h = n
	goto c
V:
	h = n
	goto c
W:
	aN = u
	goto X
t:
	if 0 < e {
		goto L
	}
	ai = 0
	goto g
z:
	b5 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_gt(b5, b6) != 0 {
		goto ac
	}
	a6 = f
ad:
	A = a6
	goto j
u:
	y = 1
	z = d
	goto f
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+40))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, base.F64_sub(l1, base.F64_convert_i32_s(i)), aq, v, 1, k+8)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+72))
	V = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)+72))
	W = base.B2i32(U == V) & base.B2i32(as != V)
	X = base.B2i32(as == V) & base.B2i32(U != V)
	bM = *(*int32)(unsafe.Add(a, uint32(f)+68))
	p = as + bM
	aU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	x = U + aU
	if x <= p {
		goto ae
	}
	Z = l4 & 3
	if X&base.B2i32(Z == 1) != 0 {
		goto af
	}
	if W&base.B2i32(Z == 3) != 0 {
		goto ag
	}
	if base.B2i32(Z == 1)&W|base.B2i32(Z == 3)&X != 0 {
		j = x
		goto d
	}
	if l4&12 == 4 {
		goto ah
	}
	aY = p
ai:
	j = aY
d:
	bp = base.F64_sub(l1, base.F64_convert_i32_s(j))
	aZ = U
	at = bL
	a0 = aU
	goto w
aj:
	aS = 12
	if l3&aS == aS {
		goto ak
	}
	aT = o
al:
	i = aT
	goto a
v:
	P = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Q = base.B2i32(v == P) & base.B2i32(ar != P)
	R = base.B2i32(ar == P) & base.B2i32(v != P)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o = ar + bD
	w = v + aq
	if w <= o {
		goto am
	}
	T = l4 & 3
	if R&base.B2i32(T == 1) != 0 {
		goto an
	}
	if Q&base.B2i32(T == 3) != 0 {
		goto ao
	}
	if base.B2i32(T == 1)&Q|base.B2i32(T == 3)&R != 0 {
		i = w
		goto a
	}
	if l4&12 == 4 {
		goto ap
	}
	aR = o
aq:
	i = aR
	goto a
am:
	aQ = 3
	S = l3 & aQ
	if base.B2i32(S == 1)&R|base.B2i32(S == aQ)&Q != 0 {
		i = w
		goto a
	}
	if Q&base.B2i32(S == 1) != 0 {
		goto ar
	}
	if base.B2i32(S == 3)&R == 0 {
		goto aj
	}
	i = o
	goto a
ar:
	i = o
	goto a
an:
	i = o
	goto a
ao:
	i = o
	goto a
ap:
	aR = w
	goto aq
ak:
	aT = w
	goto al
ae:
	aV = 3
	Y = l3 & aV
	if base.B2i32(Y == 1)&X|base.B2i32(Y == aV)&W != 0 {
		j = x
		goto d
	}
	if W&base.B2i32(Y == 1) != 0 {
		goto as
	}
	if X&base.B2i32(Y == 3) != 0 {
		goto at
	}
	aW = 12
	if l3&aW == aW {
		goto au
	}
	aX = p
av:
	j = aX
	goto d
as:
	j = p
	goto d
at:
	j = p
	goto d
au:
	aX = x
	goto av
af:
	j = p
	goto d
ag:
	j = p
	goto d
ah:
	aY = x
	goto ai
x:
	a2 = at
	goto y
A:
	a5 = 0
	goto B
ac:
	a6 = c
	goto ad
N:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+ac)))
	ae = bV
	goto O
P:
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	av = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	af = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	ag = base.B2i32(av == af) & base.B2i32(aw != af)
	ah = base.B2i32(aw == af) & base.B2i32(av != af)
	bW = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	q = aw + bW
	bX = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	r = av + bX
	if r <= q {
		goto aw
	}
	if ah&bS != 0 {
		goto ax
	}
	b0 = base.B2i32(ab == 3)
	if ag&b0 != 0 {
		goto ay
	}
	if l4&au == a8 {
		goto az
	}
	az = q
aA:
	if ah != 0 {
		goto aB
	}
	bg = az
aC:
	if ab == 3 {
		goto aD
	}
	aA = az
aE:
	if ag != 0 {
		goto aF
	}
	bh = aA
aG:
	if ab == 1 {
		goto aH
	}
	bi = aA
aI:
	s = bi
e:
	br = base.F64_add(bq, base.F64_convert_i32_s(s))
	goto Q
aw:
	bY = base.B2i32(aa == 1)
	if bY&ah != 0 {
		s = r
		goto e
	}
	bZ = base.B2i32(aa == 3)
	if bZ&ag != 0 {
		s = r
		goto e
	}
	if l3&au == au {
		goto aJ
	}
	ax = q
aK:
	if ah != 0 {
		goto aL
	}
	bd = ax
aM:
	if aa == 3 {
		goto aN
	}
	ay = ax
aO:
	if ag != 0 {
		goto aP
	}
	be = ay
aQ:
	if aa == 1 {
		goto aR
	}
	bf = ay
aS:
	s = bf
	goto e
aJ:
	ax = r
	goto aK
aL:
	bd = q
	goto aM
aN:
	ay = bd
	goto aO
aP:
	be = q
	goto aQ
aR:
	bf = be
	goto aS
ax:
	s = q
	goto e
ay:
	s = q
	goto e
az:
	az = r
	goto aA
aB:
	bg = r
	goto aC
aD:
	aA = bg
	goto aE
aF:
	bh = r
	goto aG
aH:
	bi = bh
	goto aI
R:
	bj = 0
	if bj < ad {
		a9 = ad
		ac = ac - 4
		goto M
	}
	ai = bj
	goto g
S:
	ai = 0
	goto g
}
func Fn10286(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b7, b, b8, b9, an, ca, cb, cc, g, cd, x, ao, O, ap, P, ce int32
	var cf, cg, n, aq, ar, ch, as, at, ci, cj, au, s, ck, cl, cm, av int32
	var aw, cn, co, i, cp, cq, ax, cr, ay, cs, az, Q, aA, aB, ct, cu int32
	var cv, cw, cx, cy, aC, cz, aD, cA, aE, cB, cC, cD, cE, aF, cF, cG int32
	var cH, cI, cJ, cK, aG, cL, aH, cM, aI, aJ, aK, cN, aL, aM, cO, cP int32
	var y, z, R, A, d, aN, o, aO, B, h, cQ, cR, aP, aQ, cS, aR int32
	var C, aS, aT, S, T, aU, aV, aW, aX, cT, cU, cV, aY, aZ, cW, a0 int32
	var D, a1, a2, U, V, a3, a4, a5, a6, cX, cY, a7, a8, cZ, a9, E int32
	var ba, bb, W, X, bc, bd, be, bf, c0, c1, Y, p, c2, bg, bh, bi int32
	var c3, c4, c5, c6, c7, bj, bk, c8, bl, F, bm, bn, Z, aa, bo, bp int32
	var bq, br, c9, da, ab, bs, ac, bt, db, dc, G, dd, H, bu, e, bv int32
	var I, bw, de, t, df, k, u, bx, by, bz, J, j, ad, bA, dg, v int32
	var bB, bC, bD, ae, bE, K, bF, dh, bG, bH, L, l, bI, di, bJ, dj int32
	var bK, bL, af, ag, bM, bN, bO, bP, dk, bQ, bR, bS, ah, ai, bT, bU int32
	var bV, bW, dl, aj, ak, dm, q, dn, do, bX, dp, bY, dq, bZ, f, dr int32
	var ds, b0, b1, dt, b2, du, b3, b4, al int32
	var b5, N, r, dv float64
	var w, am, b6 int64
	_, _, _, _, _, _, _, _, _, _, _ = co, cE, cI, cX, c0, c3, c9, dj, dk, dl, dr
	b7 = m.G0
	b = b7 - 544
	m.G0 = b
	b8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < b8 {
		al = l3
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if b9 == 0 {
		goto o
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 312
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(g)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(b)+464)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	*(*uint16)(unsafe.Add(a, uint32(b)+504)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(g)
	cd = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+522)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 8637602
	N = base.F64_sub(l2, b5)
	x = b + 448
	if base.F64_eq(b5, float64(0)) != 0 {
		goto p
	}
	ao = b + 456
	am = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = am
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(ao)+8)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	if base.I64_reinterpret_f64(N) < am {
		goto q
	}
	P = g
	r = N
r:
	if base.F64_ne(r, r) != 0 {
		goto s
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(r)&9223372036854775807) {
		goto t
	}
	if base.F64_eq(r, float64(0)) != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn9530(m, x, r)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, x)
	a = m.M
	c = m.StepsLeft
c:
	cg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	n = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if n == 0 {
		goto i
	}
	aq = 0
	m.StepsLeft = c - 1
	ar = Fn899(m, n, 25896052, 25895488, aq)
	a = m.M
	c = m.StepsLeft
	if ar == aq {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ch {
		q = l3
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	if as == 0 {
		goto u
	}
	at = b + 160
	m.StepsLeft = c - 1
	Fn9548(m, as+752, at, l5)
	a = m.M
	c = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ci {
		q = l3
		goto b
	}
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	au = 4
	s = at | au
	ck = *(*int32)(unsafe.Add(a, uint32(s)+124))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cm != 0 {
		goto v
	}
	av = s + au
w:
	aw = 0
	cn = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = c - 1
	co = Fn8749(m, b, ck<<1+av, aw, cn)
	a = m.M
	c = m.StepsLeft
	i = b + 96
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cp&4 == aw {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ax = cq - 4
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cr - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = cs - 4
	if az == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
f:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Q)
	aA = base.I32_extend16_s(Q)
	if Q&2 != 0 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cu
	if aA < 0 {
		goto y
	}
z:
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cx&4 == 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = cy - 4
	cz = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cz - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = cA - 4
	if aE == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
a:
	aJ = 0
	m.StepsLeft = c - 1
	aK = Fn10287(m, l0+112, aJ, l0+224, x, l2, l5)
	a = m.M
	c = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aJ < cN {
		q = l3
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aM = aL + aK<<4
	cO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+8)))
	y = l0 + 126
	z = l0 + 120
	R = aK
	A = aL
	d = cO + cP
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = 1
	o = R + aN
	aO = o << 4
	B = A + aO
	h = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	switch cQ - aN {
	case 0:
		goto A
	case 1:
		goto B
	default:
		aj = o
		ak = d
	case 3:
		goto C
	case 4:
		goto D
	}
k:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	R = aj
	A = dm
	d = ak
	goto j
e:
	m.G0 = b + 544
	m.StepsLeft = c
	return al
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = c - 1
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, an, l1, l3, l4, l5)
	a = m.M
	c = m.StepsLeft
	al = cc
	goto e
p:
	m.StepsLeft = c - 1
	Fn9336(m, l1, x, l5)
	a = m.M
	c = m.StepsLeft
	goto c
q:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(ap)
	P = ap
	r = base.F64_neg(N)
	goto r
s:
	ce = P | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(ce)
	goto c
t:
	cf = P | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(cf)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if dn&4 == 0 {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bX = do - 4
	dp = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = dp - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = dq - 4
	if bZ == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bZ)
	a = m.M
	c = m.StepsLeft
h:
	f = b + 160
	*(*int32)(unsafe.Add(a, uint32(f))) = 25887292
	m.StepsLeft = c - 1
	dr = Fn9506(m, b+512)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = 25882208
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f)+344)))
	if ds == 1 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879664
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+148)))
	if dt == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if b2 == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, b2)
	a = m.M
	c = m.StepsLeft
l:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if du != 1 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b3 != 25542640 {
		goto G
	}
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if b4 == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, b4)
	a = m.M
	c = m.StepsLeft
m:
	al = q
	goto e
i:
	dv = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	if base.F64_eq(dv, float64(0)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(aF)
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = N
	cF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cF <= 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cJ&4 == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = cK - 4
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cL - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI = cM - 4
	if aI == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	q = l3
	goto b
v:
	av = cl
	goto w
x:
	if i == b {
		goto g
	}
	aB = aA >> 5 << 1
	if aB == 0 {
		goto g
	}
	base.MemoryCopy(m, b+102, b+6, aB)
	goto g
y:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cv
	goto z
I:
	cB = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872676
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	m.StepsLeft = c - 1
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, l1, b+96, b, l5)
	a = m.M
	c = m.StepsLeft
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 25872676
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	m.StepsLeft = c - 1
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, b, b+96, b+528, l5)
	a = m.M
	c = m.StepsLeft
	goto K
D:
	if d != h {
		goto L
	}
	ab = A
M:
	bs = *(*int32)(unsafe.Add(a, uint32(ab+aO)+12))
	if o < bs {
		goto N
	}
	ac = o
O:
	bt = ab + ac<<4
	db = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+8)))
	G = db + dc
	dd = m.G0
	H = dd - 16
	m.G0 = H
	bu = h
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = bu
	bv = -1
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	bw = I >> 5
	if e < 0 {
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if I < 0 {
		goto S
	}
	k = bw
T:
	if e < k {
		goto U
	}
	u = k
V:
	if u < k {
		goto W
	}
	bx = k
X:
	by = 0
	if by <= u {
		goto Y
	}
	bz = by
Z:
	J = k - u
	j = k
	ad = bz
aa:
	bA = 0
	dg = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if I&2 != 0 {
		goto ab
	}
	v = dg
ac:
	bB = j - ad
	if J < bB {
		goto ad
	}
	bC = bB
ae:
	bD = 0
	if bD <= J {
		goto af
	}
	ae = bD
ag:
	if ae <= 0 {
		L = bA
		goto n
	}
	bE = 1
	K = v + ad<<(uint(bE)%32)
	bF = ae << (uint(bE) % 32)
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if dh == 39 {
		goto ai
	}
	bG = 2
	bH = bF - bG
	if bH != 0 {
		K = K + bG
		bF = bH
		goto ah
	}
	L = bA
n:
	if L != 0 {
		goto aj
	}
	l = -1
ak:
	bI = 0
	if base.B2i32(l < bI)|base.B2i32(G <= l) == bI {
		goto al
	}
	if e != G {
		goto am
	}
an:
	m.G0 = H + 16
	aj = ac
	ak = G
	goto k
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	R = o
	A = c6
	d = c4 + c5
	goto j
C:
	if d != h {
		goto ao
	}
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if Y < 0 {
		goto aq
	}
	p = Y >> 5
ar:
	if p == 0 {
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y&2 != 0 {
		goto as
	}
	bg = c2
at:
	bh = 0
	if bh < p {
		goto au
	}
	bi = bh
av:
	m.StepsLeft = c - 1
	c3 = Fn8749(m, l3, bg, p>>31&p, bi)
	a = m.M
	c = m.StepsLeft
	goto d
B:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if cU != 1 {
		aj = o
		ak = d
		goto k
	}
	if d == h {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if aY&2 != 0 {
		goto aw
	}
	aZ = cV
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a0 = base.I32_extend16_s(aY)
	if a0 < 0 {
		goto ay
	}
	D = a0 >> 5
az:
	if d < D {
		goto aA
	}
	a1 = D
aB:
	a2 = 0
	if a2 <= d {
		goto aC
	}
	U = a2
aD:
	V = h - d
	a3 = D - U
	if V < a3 {
		goto aE
	}
	a4 = a3
aF:
	a5 = 0
	if a5 <= V {
		goto aG
	}
	a6 = a5
aH:
	m.StepsLeft = c - 1
	cX = Fn8749(m, l3, aZ, U, a6)
	a = m.M
	c = m.StepsLeft
	goto d
A:
	if d == h {
		q = l3
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if aP&2 != 0 {
		goto aI
	}
	aQ = cR
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aR = base.I32_extend16_s(aP)
	if aR < 0 {
		goto aK
	}
	C = aR >> 5
aL:
	if d < C {
		goto aM
	}
	aS = C
aN:
	aT = 0
	if aT <= d {
		goto aO
	}
	S = aT
aP:
	T = h - d
	aU = C - S
	if T < aU {
		goto aQ
	}
	aV = aU
aR:
	aW = 0
	if aW <= T {
		goto aS
	}
	aX = aW
aT:
	m.StepsLeft = c - 1
	cT = Fn8749(m, l3, aQ, S, aX)
	a = m.M
	c = m.StepsLeft
	q = cT
	goto b
aI:
	aQ = y
	goto aJ
aK:
	C = cS
	goto aL
aM:
	aS = d
	goto aN
aO:
	S = aS
	goto aP
aQ:
	aV = T
	goto aR
aS:
	aX = aV
	goto aT
aw:
	aZ = y
	goto ax
ay:
	D = cW
	goto az
aA:
	a1 = d
	goto aB
aC:
	U = a1
	goto aD
aE:
	a4 = V
	goto aF
aG:
	a6 = a4
	goto aH
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if a7&2 != 0 {
		goto aU
	}
	a8 = cY
aV:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a9 = base.I32_extend16_s(a7)
	if a9 < 0 {
		goto aW
	}
	E = a9 >> 5
aX:
	if d < E {
		goto aY
	}
	ba = E
aZ:
	bb = 0
	if bb <= d {
		goto a0
	}
	W = bb
a1:
	X = h - d
	bc = E - W
	if X < bc {
		goto a2
	}
	bd = bc
a3:
	be = 0
	if be <= X {
		goto a4
	}
	bf = be
a5:
	m.StepsLeft = c - 1
	c0 = Fn8749(m, l3, a8, W, bf)
	a = m.M
	c = m.StepsLeft
	goto ap
aU:
	a8 = y
	goto aV
aW:
	E = cZ
	goto aX
aY:
	ba = d
	goto aZ
a0:
	W = ba
	goto a1
a2:
	bd = X
	goto a3
a4:
	bf = bd
	goto a5
aq:
	p = c1
	goto ar
as:
	bg = b + 102
	goto at
au:
	bi = p
	goto av
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if bj&2 != 0 {
		goto a6
	}
	bk = c7
a7:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bl = base.I32_extend16_s(bj)
	if bl < 0 {
		goto a8
	}
	F = bl >> 5
a9:
	if d < F {
		goto ba
	}
	bm = F
bb:
	bn = 0
	if bn <= d {
		goto bc
	}
	Z = bn
bd:
	aa = h - d
	bo = F - Z
	if aa < bo {
		goto be
	}
	bp = bo
bf:
	bq = 0
	if bq <= aa {
		goto bg
	}
	br = bq
bh:
	m.StepsLeft = c - 1
	c9 = Fn8749(m, l3, bk, Z, br)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ab = da
	goto M
a6:
	bk = y
	goto a7
a8:
	F = c8
	goto a9
ba:
	bm = d
	goto bb
bc:
	Z = bm
	goto bd
be:
	bp = aa
	goto bf
bg:
	br = bp
	goto bh
N:
	ac = bs
	goto O
R:
	de = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if I < 0 {
		goto bi
	}
	t = bw
bj:
	J = t
	j = t
	ad = t >> 31 & t
	goto aa
bi:
	t = de
	goto bj
S:
	k = df
	goto T
U:
	u = e
	goto V
W:
	bx = u
	goto X
Y:
	bz = bx
	goto Z
ab:
	v = l0 + 126
	goto ac
ad:
	bC = J
	goto ae
af:
	ae = bC
	goto ag
ai:
	L = K
	goto n
aj:
	l = (L - v) >> 1
	goto ak
al:
	if l == bv {
		goto bk
	}
	if e != l {
		goto bl
	}
bm:
	bQ = l + 1
	e = bQ
	bv = bQ
	goto Q
bk:
	di = 39
	*(*uint16)(unsafe.Add(a, uint32(H)+14)) = uint16(di)
	bJ = 1
	m.StepsLeft = c - 1
	dj = Fn8749(m, l3, H+14, 0, bJ)
	a = m.M
	c = m.StepsLeft
	bu = e + bJ
	goto P
bl:
	if e < j {
		goto bn
	}
	bK = j
bo:
	bL = 0
	if bL <= e {
		goto bp
	}
	af = bL
bq:
	ag = l - e
	bM = j - af
	if ag < bM {
		goto br
	}
	bN = bM
bs:
	bO = 0
	if bO <= ag {
		goto bt
	}
	bP = bO
bu:
	m.StepsLeft = c - 1
	dk = Fn8749(m, l3, v, af, bP)
	a = m.M
	c = m.StepsLeft
	goto bm
bn:
	bK = e
	goto bo
bp:
	af = bK
	goto bq
br:
	bN = ag
	goto bs
bt:
	bP = bN
	goto bu
am:
	if e < j {
		goto bv
	}
	bR = j
bw:
	bS = 0
	if bS <= e {
		goto bx
	}
	ah = bS
by:
	ai = G - e
	bT = j - ah
	if ai < bT {
		goto bz
	}
	bU = bT
bA:
	bV = 0
	if bV <= ai {
		goto bB
	}
	bW = bV
bC:
	m.StepsLeft = c - 1
	dl = Fn8749(m, l3, v, ah, bW)
	a = m.M
	c = m.StepsLeft
	goto an
bv:
	bR = e
	goto bw
bx:
	ah = bR
	goto by
bz:
	bU = ai
	goto bA
bB:
	bW = bU
	goto bC
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+336))
	if b0 != 25542640 {
		goto bD
	}
bE:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+344)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = b1
	goto F
bD:
	m.StepsLeft = c - 1
	Fn1062(m, b0)
	a = m.M
	c = m.StepsLeft
	goto bE
G:
	m.StepsLeft = c - 1
	Fn1062(m, b3)
	a = m.M
	c = m.StepsLeft
	goto H
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a8, c, aj, d, ak, al, am, an, ao, H, a9, ap, aq, ar, as int32
	var at, au, f, e, I, J, k, ba, av, v, bb, aw, bc, K, ax, ay int32
	var bd, L, be, l, N, bf, C, bg, w, az, bh, D, E, aA, bi, g int32
	var aB, aC, aD, aE, aF, O, aG, P, Q, bj, n, R, bk, S, bl, aH int32
	var aI, T, U, V, aJ, aK, aL, aM, W, bm, aN, aO, aP, aQ, bn, o int32
	var X, aR, bo, Y, Z, x, p, q, y, r, aS, bp, aa, aT, bq, ab int32
	var F, aU, aV, br, G, z, h, aW, aX, aY, aZ, ac, a0, ad, s, ae int32
	var bs, af, ag, ah, ai, a1, a2, a3, a4, A, bt, bu, bv, bw, i, B int32
	var bx, by, a5, bz, a6, bA, a7, t, u int32
	_, _, _ = bc, bd, bg
	j = 0
	a8 = m.G0
	c = a8 - 144
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < aj {
		t = j
		u = c
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto v
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6398
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25857440
	m.StepsLeft = b - 1
	al = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	if al == ak {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8
	an = aj
x:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - -64
	if H < ao {
		goto y
	}
	aq = H >> 5
z:
	if 0 < aq {
		goto A
	}
	ab = j
	F = ap
	aU = j
	aV = an
B:
	if 0 < aV {
		goto a
	}
	switch ab - 1 {
	case 0:
		goto C
	case 1, 3:
		goto D
	case 2:
		goto d
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if G < 0 {
		goto E
	}
	z = G >> 5
F:
	if z <= 0 {
		goto G
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25906524
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aW)
	aX = h + 4
	aY = z<<1 + 2
	if aY == aW {
		goto I
	}
	m.StepsLeft = b - 1
	ac = Fn1061(m, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX))) = ac
	if ac != 0 {
		ae = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25906524
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(ad == a0)|base.B2i32(ad == 25542640) == a0 {
		goto J
	}
K:
	if h != 25542640 {
		goto L
	}
M:
	A = 0
e:
	m.StepsLeft = b - 1
	Fn8933(m, d, A, l2)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bt {
		goto a
	}
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[53])))
	if aU != bu {
		goto a
	}
	i = c
	B = d
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bx&4 == 0 {
		t = B
		u = i
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = by - 4
	bz = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = bz - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		t = B
		u = i
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a7 = bA - 4
	if a7 == 25542640 {
		t = B
		u = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	t = B
	u = i
c:
	m.G0 = u + 144
	m.StepsLeft = b
	return t
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	t = j
	u = c
	goto c
w:
	am = 7
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	an = am
	goto x
a:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	i = c
	B = 0
	goto N
i:
	if G&17 != 0 {
		af = 0
		goto j
	}
	if G&2 != 0 {
		af = c + 6
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = bs
j:
	ag = af
	ah = ae
	ai = z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(a1)
	if a1 == 0 {
		goto P
	}
	a2 = 2
	a3 = 1
	if uint32(a3) < uint32(ai) {
		ag = ag + a2
		ah = ah + a2
		ai = ai - a3
		goto O
	}
P:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	*(*uint16)(unsafe.Add(a, uint32(ae+z<<1))) = uint16(a4)
	A = h
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
k:
	m.StepsLeft = b - 1
	s = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 25906524
	A = s
	goto e
D:
	if F != 2 {
		goto b
	}
	goto k
d:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aq = a9
	goto z
A:
	ar = 6
	as = 0
	at = as
	au = H
	f = j
	e = ap
	I = j
	J = as
	k = j
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au&2 != 0 {
		goto S
	}
	av = ba
T:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1+av))))
	if v == 39 {
		goto U
	}
	if I&255 != 0 {
		goto V
	}
	switch v - 109 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5:
		goto X
	case 6:
		goto Y
	default:
	}
	if v == 72 {
		w = 1
		goto g
	}
X:
	switch f - 1 {
	case 0:
		goto Z
	case 1, 3:
		goto aa
	case 2:
		goto d
	default:
	}
ab:
	*(*uint16)(unsafe.Add(a, uint32(c)+142)) = uint16(v)
	C = 0
	m.StepsLeft = b - 1
	bg = Fn8749(m, c, c+142, C, 1)
	a = m.M
	b = m.StepsLeft
	x = C
	p = C
	q = e
	y = C
	r = k
f:
	aS = J + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aa < 0 {
		goto ac
	}
	aT = aa >> 5
ad:
	if aS < aT {
		at = x
		au = aa
		f = p
		e = q
		I = y
		J = aS
		k = r
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = p
	F = q
	aU = r
	aV = bq
	goto B
h:
	x = Y
	p = Z
	q = e
	y = base.B2i32(I&255 == 0)
	r = k
	goto f
l:
	aQ = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ < bn {
		X = aQ
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 25906524
	X = o
m:
	m.StepsLeft = b - 1
	Fn8933(m, d, X, l2)
	a = m.M
	b = m.StepsLeft
	aR = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR < bo {
		goto a
	}
	Y = K
	Z = aR
	goto h
g:
	if f == w {
		goto af
	}
	switch f - 1 {
	case 0:
		goto ag
	case 1, 3:
		goto ah
	case 2:
		goto d
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if D < 0 {
		goto ai
	}
	E = D >> 5
aj:
	if E <= 0 {
		goto n
	}
	aA = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA < bi {
		W = aA
		goto o
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25906524
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(aB)
	aC = g + 4
	aD = E << 1
	aE = aD + 2
	if aE == aB {
		goto al
	}
	m.StepsLeft = b - 1
	O = Fn1061(m, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC))) = O
	if O != 0 {
		S = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25906524
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(P == aG)|base.B2i32(P == 25542640) == aG {
		goto am
	}
an:
	if g != 25542640 {
		goto ao
	}
q:
	W = 0
o:
	m.StepsLeft = b - 1
	Fn8933(m, d, W, l2)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bm {
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aN&1 != 0 {
		goto ap
	}
	aO = aN & 30
aq:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aO)
n:
	aP = 0
	x = aP
	p = w
	q = 1
	y = aP
	r = w | k
	goto f
ar:
	if uint32(e-1) < 2 {
		goto l
	}
	goto b
S:
	av = l0 + ar
	goto T
U:
	if at&255 != 0 {
		goto as
	}
	K = 1
	switch f - K {
	case 0:
		goto ar
	case 1, 3:
		goto at
	case 2:
		goto d
	default:
		Y = K
		Z = f
		goto h
	}
as:
	bb = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+142)) = uint16(bb)
	aw = 0
	m.StepsLeft = b - 1
	bc = Fn8749(m, c, c+142, aw, 1)
	a = m.M
	b = m.StepsLeft
	Y = aw
	Z = f
	goto h
at:
	if e != 2 {
		goto b
	}
	goto l
V:
	*(*uint16)(unsafe.Add(a, uint32(c)+142)) = uint16(v)
	ax = 1
	ay = 0
	m.StepsLeft = b - 1
	bd = Fn8749(m, c, c+142, ay, ax)
	a = m.M
	b = m.StepsLeft
	x = ay
	p = f
	q = e
	y = ax
	r = k
	goto f
Y:
	w = 4
	goto g
W:
	w = 2
	goto g
r:
	L = 0
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L < be {
		N = L
		goto s
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto au
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 25906524
	N = l
s:
	m.StepsLeft = b - 1
	Fn8933(m, d, N, l2)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bf {
		goto a
	}
	goto ab
aa:
	if e != 2 {
		goto b
	}
	goto r
Z:
	if uint32(e-1) < 2 {
		goto r
	}
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	N = L
	goto s
af:
	az = 0
	x = az
	p = f
	q = e + 1
	y = az
	r = k
	goto f
p:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D&2 != 0 {
		goto av
	}
	aH = bl
aw:
	if D&17 != 0 {
		goto ax
	}
	aI = aH
ay:
	T = S
	U = E
	V = aI
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(aJ)
	if aJ == 0 {
		goto aA
	}
	aK = 2
	aL = 1
	if uint32(aL) < uint32(U) {
		T = T + aK
		U = U - aL
		V = V + aK
		goto az
	}
aA:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM
	*(*uint16)(unsafe.Add(a, uint32(S+aD))) = uint16(aM)
	W = g
	goto o
t:
	Q = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < bj {
		R = Q
		goto u
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto aB
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25906524
	R = n
u:
	m.StepsLeft = b - 1
	Fn8933(m, d, R, l2)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bk {
		goto a
	}
	goto n
ah:
	if e != 2 {
		goto b
	}
	goto t
ag:
	if uint32(e-1) < 2 {
		goto t
	}
	goto b
ai:
	E = bh
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto q
al:
	aF = 25542640
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
	S = aF
	goto p
am:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto q
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	R = Q
	goto u
av:
	aH = c + ar
	goto aw
ax:
	aI = 0
	goto ay
ap:
	aO = 2
	goto aq
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	X = 0
	goto m
ac:
	aT = bp
	goto ad
C:
	if uint32(F-1) < 2 {
		goto k
	}
	goto b
E:
	z = br
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	A = 0
	goto e
I:
	aZ = 25542640
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ
	ae = aZ
	goto i
J:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto M
Q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	A = 0
	goto e
}
func Fn10735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, cf, f, aT, cg, ch, aU, ci, cj, i, ao, ap, aV, aq, ar, O int32
	var aW, as, ck, cl, P, aX, aY, cm, aZ, a0, a1, a2, a3, a4, cn, at int32
	var B, co, au, a5, a6, a7, a8, av, aw, a9, cp, cq, ba, ax, cr, Q int32
	var J, bb, cs, R, bc, ct, cu, ay, bd, j, be, cv, o, cw, az, bf int32
	var bg, bh, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, e, cJ int32
	var bi, cK, aA, cL, cM, cN, bj, K, cO, aB, bk, cP, aC, S, bl, aD int32
	var bm, T, bn, C, cQ, bo, aE, aF, bp, U, cR, bq, aG, br, cS, aH int32
	var bs, cT, bt, aI, cU, g, cV, p, l, cW, q, cX, aJ, bu, bv, bw int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, c, da, D, V int32
	var bx, db, dc, dd, by, bz, bA, de, df, dg, bB, x, t, dh, r, di int32
	var aK, bC, bD, bE, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var d, aL, aM, dv, y, W, bF, G, bG, X, u, v, Y, w, dw, Z int32
	var dx, dy, L, dz, dA, dB, dC, dD, dE, dF, dG, dH, k, dI, E, bH int32
	var bI, z, aa, dJ, bJ, bK, bL, bM, bN, ab, ac, bO, ad, dK, bP, ae int32
	var dL, bQ, aN, bR, af, dM, bS, bT, bU, s, A, H, bV, ag, dN, bW int32
	var aO, bX, ah, bY, bZ, dO, dP, b0, ai, dQ, b1, aP, b2, aj, b3, b4 int32
	var dR, dS, ak, aQ, b5, b6, b7, I, h, dT, b8, dU, al, aR, dV, dW int32
	var dX, dY, dZ, d0, N, b9, am, d1, ca, aS, cb, an, cc, cd, d2, d3 int32
	var ce, F int32
	n = 0
	cf = m.G0
	f = cf - 432
	m.G0 = f
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < aT {
		F = n
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if cg == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, _consts[55]))
	if aY <= 0 {
		a2 = aT
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	F = 0
c:
	m.G0 = f + 432
	m.StepsLeft = b
	return F
n:
	a3 = 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a4&a3 != 0 {
		av = a3
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = base.I32_extend16_s(a4)
	if at < 0 {
		goto F
	}
	B = at >> 5
G:
	if uint32(B-129) < 4294967168 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at&2 != 0 {
		goto H
	}
	au = co
I:
	a5 = f + 160
	if au == a5 {
		goto p
	}
	a6 = B << 1
	if a6 == 0 {
		goto q
	}
	base.MemoryCopy(m, a5, au, a6)
q:
	if uint32(B) <= 127 {
		goto J
	}
	if B == 128 {
		goto K
	}
	a8 = 15
L:
	av = a8
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
r:
	aw = f + 160
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	a9 = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 < cp {
		F = a9
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ba < 0 {
		goto M
	}
	ax = ba >> 5
N:
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(ax<<1+aw))) = uint16(cr)
	Q = aw
	J = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J < 0 {
		goto P
	}
	if J == 0 {
		goto s
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	R = cs
	bc = J - 1
Q:
	if uint32(R&65535) <= 127 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	F = 0
	goto c
t:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 < a1 {
		F = a0
		goto c
	}
	a2 = a1
	goto n
T:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 6454
	*(*int32)(unsafe.Add(a, _consts[56])) = 6455
	*(*int32)(unsafe.Add(a, _consts[57])) = 1363
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = cm
	goto t
E:
	ch = 1
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ch)
	aU = 0
	ci = 4
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cj <= aU {
		goto U
	}
V:
	P = 0
u:
	*(*int32)(unsafe.Add(a, _consts[58])) = P
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aX <= 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	aZ = aX
	goto t
U:
	m.StepsLeft = b - 1
	i = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1056964608
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ao
	ap = ao * 12
	if ap == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	aq = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq == 0 {
		goto Y
	}
	ar = aq
Z:
	O = ar
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 0
	aW = O + 12
	if uint32(aW) < uint32(ap+ar) {
		O = aW
		goto aa
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = as
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+49)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ao), float32(0.5)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as < cl {
		goto v
	}
	P = i
	goto u
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	P = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto V
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto v
X:
	aV = 25542640
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	ar = aV
	goto Z
p:
	if B < 0 {
		goto r
	}
	goto q
F:
	B = cn
	goto G
H:
	au = l0 + 6
	goto I
J:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(f+160+B<<1))) = uint16(a7)
	if a2 == -124 {
		av = a7
		goto o
	}
	goto r
K:
	a8 = -124
	goto L
M:
	ax = cq
	goto N
s:
	cu = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ay = Fn8593(m, cu, f+160)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto ab
	}
	if ay != 25907828 {
		goto ac
	}
	ce = 0
ad:
	F = ce
	goto c
P:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if bb != 0 {
		R = bb
		bc = J
		goto Q
	}
	goto s
R:
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(ct)>>(uint(R)%32))&1 != 0 {
		Q = Q + 2
		J = bc
		goto O
	}
	goto S
ab:
	bd = 0
	m.StepsLeft = b - 1
	j = Fn8848(m, bd, 8509199, 8445916, 2, l1)
	a = m.M
	b = m.StepsLeft
	be = 25907816
	cv = m.G0
	o = cv - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = be
	if l1 == bd {
		e = j
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cw {
		e = j
		goto d
	}
	if j == 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if base.B2i32(az&-268435456 != 536870912)&base.B2i32(az&-536870912 != 1073741824) == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	e = j
d:
	m.G0 = o + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cJ {
		goto i
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(bi) <= 31 {
		goto ag
	}
	aA = 0
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cL)
	cM = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = base.I32_extend16_s(bi)
	if bj < aA {
		goto ah
	}
	K = bj >> 5
ai:
	if uint32(K-124) <= 4294967165 {
		goto aj
	}
	aB = f + 16 | 5
	bk = 124
	if base.B2i32(aB == 0)|0 != 0 {
		aH = 0
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aC < 0 {
		goto ak
	}
	S = aC >> 5
al:
	bl = 0
	if S <= bl {
		goto am
	}
	aD = bl
an:
	bm = S - aD
	if K < bm {
		goto ao
	}
	T = bm
ap:
	bn = 0
	if bn <= K {
		goto aq
	}
	C = bn
ar:
	if C <= bk {
		goto as
	}
at:
	if C < bk {
		goto au
	}
av:
	aH = C
w:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+f+21))) = uint8(bs)
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bs < cT {
		N = aA
		goto h
	}
aw:
	bt = 16
	aI = f + bt
	cU = m.G0
	g = cU - bt
	m.G0 = g
	if e == 0 {
		h = n
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cV == 0 {
		h = n
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	l = g + 12
	cW = m.G0
	q = cW - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aI
	if l == p {
		c = p
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < cX {
		c = p
		goto e
	}
	if e == 0 {
		goto ax
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(aJ&-268435456 != 536870912)&base.B2i32(aJ&-536870912 != 1073741824) == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	c = p
e:
	m.G0 = q + 16
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < da {
		h = n
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		h = n
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	bx = g + 8
	m.StepsLeft = b - 1
	db = Fn8857(m, c, 8434996, bx, l)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = base.B2i32(dc != V) & base.B2i32(dd <= V)
	if by != 0 {
		goto az
	}
	bz = V
aA:
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bA
	m.StepsLeft = b - 1
	de = Fn8857(m, c, 8521460, bx, l)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bA < df {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = de
aB:
	bB = 8441285
	x = 0
	t = g + 12
	dh = m.G0
	r = dh - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bB
	if t == x {
		d = x
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < di {
		d = x
		goto f
	}
	if c == 0 {
		goto aC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aK&-268435456 != 536870912)&base.B2i32(aK&-536870912 != 1073741824) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 17
	d = x
f:
	m.G0 = r + 16
	if d == 0 {
		goto aE
	}
	aL = 0
	aM = 1
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL < dv {
		s = aL
		A = n
		H = aM
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if y <= 0 {
		s = aL
		A = y
		H = aM
		goto g
	}
	W = y << 2
	if W == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	bF = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		G = bF
		goto y
	}
	s = 0
	A = y
	H = aM
g:
	if d == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bV != 0 {
		goto aG
	}
aH:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = 0
	if base.B2i32(aO == bX)|base.B2i32(aO == 25542640) == bX {
		goto aI
	}
aJ:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bY = 0
	if base.B2i32(ah == 25542640)|base.B2i32(ah == bY)|base.B2i32(ah == d+20) == bY {
		goto aK
	}
aL:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bZ
	dO = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dO != 19700503) != 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dP != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
j:
	if c == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b0 != 0 {
		goto aM
	}
aN:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = 0
	if base.B2i32(aP == b2)|base.B2i32(aP == 25542640) == b2 {
		goto aO
	}
aP:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = 0
	if base.B2i32(aj == 25542640)|base.B2i32(aj == b3)|base.B2i32(aj == c+20) == b3 {
		goto aQ
	}
aR:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b4
	dR = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(dR != 19700503) != 0 {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dS != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
k:
	if H == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(I))) = 25907912
	h = I
a:
	m.G0 = g + 16
	dT = *(*int32)(unsafe.Add(a, _consts[63]))
	if dT == 0 {
		goto aU
	}
aV:
	b8 = *(*int32)(unsafe.Add(a, _consts[64]))
	if b8 != 0 {
		goto aW
	}
	al = 0
aX:
	if al != 0 {
		goto aY
	}
	if h == 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
i:
	N = 0
h:
	if e == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b9 != 0 {
		goto aZ
	}
a0:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = 0
	if base.B2i32(aS == cb)|base.B2i32(aS == 25542640) == cb {
		goto a1
	}
a2:
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cc = 0
	if base.B2i32(an == 25542640)|base.B2i32(an == cc)|base.B2i32(an == e+20) == cc {
		goto a3
	}
a4:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cd
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(d2 != 19700503) != 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if d3 != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
l:
	F = N
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = j
	goto d
af:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bg = o + 8
	m.StepsLeft = b - 1
	bh = Fn8891(m, bf+20, az, o+4, bg)
	a = m.M
	b = m.StepsLeft
	if bh == -1 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cH = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	cI = Fn8846(m, bf, bh, cF, -1, cG, cH, 0, j, l1)
	a = m.M
	b = m.StepsLeft
	e = cI
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	e = j
	goto d
a5:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = be
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+92)))
	if cx == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	cy = Fn8856(m, j, bg, o+12, l1)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cz {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	cE = Fn8846(m, cy, cA, cB, -1, cC, cD, 0, j, l1)
	a = m.M
	b = m.StepsLeft
	e = cE
	goto d
ag:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cK)
	goto aw
ah:
	K = cN
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cO)
	N = aA
	goto h
ak:
	S = cP
	goto al
am:
	aD = S
	goto an
ao:
	T = K
	goto ap
aq:
	C = T
	goto ar
as:
	if 0 < C {
		goto a6
	}
a7:
	if C < 0 {
		aH = T
		goto w
	}
	goto at
a6:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC&2 != 0 {
		goto a8
	}
	bo = cQ
a9:
	aE = aB
	aF = aD<<1 + bo
	bp = T + 1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if uint32(U) <= 127 {
		goto bb
	}
bc:
	bq = 0
bd:
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bq)
	aG = 1
	br = bp - aG
	if aG < br {
		aE = aE + aG
		aF = aF + 2
		bp = br
		goto ba
	}
	goto a7
a8:
	bo = l0 + 6
	goto a9
bb:
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(cR)>>(uint(U)%32))&1 != 0 {
		bq = U
		goto bd
	}
	goto bc
au:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+C))) = uint8(cS)
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	c = p
	goto e
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = q + 8
	m.StepsLeft = b - 1
	bw = Fn8891(m, bu+20, aJ, q+4, bv)
	a = m.M
	b = m.StepsLeft
	if bw == -1 {
		goto be
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	c9 = Fn8846(m, bu, bw, c6, -1, c7, c8, 0, p, l)
	a = m.M
	b = m.StepsLeft
	c = c9
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	c = p
	goto e
be:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aI
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if cY == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	cZ = Fn8856(m, e, bv, q+12, l)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < c0 {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	c5 = Fn8846(m, cZ, c1, c2, -1, c3, c4, 0, p, l)
	a = m.M
	b = m.StepsLeft
	c = c5
	goto e
az:
	bz = db
	goto aA
x:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	if by != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	h = n
	goto a
B:
	s = bT
	A = bU
	H = 1
	goto g
aC:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	d = x
	goto f
aD:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = r + 8
	m.StepsLeft = b - 1
	bE = Fn8891(m, bC+20, aK, r+4, bD)
	a = m.M
	b = m.StepsLeft
	if bE == -1 {
		goto bf
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	du = Fn8846(m, bC, bE, dr, -1, ds, dt, 0, x, t)
	a = m.M
	b = m.StepsLeft
	d = du
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	d = x
	goto f
bf:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bB
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if dj == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	dk = Fn8856(m, c, bD, r+12, t)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < dl {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	do = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	dq = Fn8846(m, dk, dm, dn, -1, do, dp, 0, x, t)
	a = m.M
	b = m.StepsLeft
	d = dq
	goto f
aE:
	bT = 0
	bU = n
	goto B
y:
	if W != 0 {
		goto bg
	}
bh:
	bG = 0
	X = G
	u = n
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	Y = g + 8
	w = g + 12
	dw = m.G0
	Z = dw - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = v
	if w == v {
		k = v
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < dx {
		k = v
		goto b
	}
	if d == 0 {
		goto bj
	}
	if u < 0 {
		goto D
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if dy <= u {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(L) >> 28) {
	case 0, 6:
		goto bk
	case 1, 7, 14:
		goto bl
	case 2, 4, 5:
		goto bm
	case 3:
		goto bn
	case 8, 9:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 5
	k = v
b:
	m.G0 = Z + 16
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < dI {
		s = G
		A = y
		H = bG
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bH = E + 1
	if bH == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, bH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	if z == 0 {
		s = G
		A = y
		H = bG
		goto g
	}
	if E <= 0 {
		af = z
		goto m
	}
	if E&1 == 0 {
		goto bq
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(aa) <= 127 {
		goto br
	}
bs:
	bJ = 0
bt:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bJ)
	bK = 1
	bL = E - bK
	bM = k + 2
	bN = z + bK
bu:
	if E == 1 {
		af = z
		goto m
	}
	ab = bN
	ac = bM
	bO = bL + 2
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if uint32(ad) <= 127 {
		goto bw
	}
bx:
	bP = 0
by:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bP)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac+2))))
	if uint32(ae) <= 127 {
		goto bz
	}
bA:
	bQ = 0
bB:
	*(*uint8)(unsafe.Add(a, uint32(ab+1))) = uint8(bQ)
	aN = 2
	bR = bO - aN
	if aN < bR {
		ab = ab + aN
		ac = ac + 4
		bO = bR
		goto bv
	}
	af = z
m:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(E+af))) = uint8(dM)
	bS = u + 1
	if bS != y {
		X = X + 4
		u = bS
		goto bi
	}
	bT = G
	bU = y
	goto B
aF:
	G = 25542640
	goto y
bg:
	base.MemoryFill(m, G, int32(0), W)
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	k = v
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	k = v
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(w))) = 17
	k = v
	goto b
bn:
	m.StepsLeft = b - 1
	dH = Fn8843(m, d, L, u, Y, w)
	a = m.M
	b = m.StepsLeft
	k = dH
	goto b
bo:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	dF = Fn8894(m, dE+20, L, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dG = Fn8843(m, d, dF, u, Y, w)
	a = m.M
	b = m.StepsLeft
	k = dG
	goto b
bm:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	dC = Fn8892(m, dB+20, L, u, Z+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dD = Fn8843(m, d, dC, u, Y, w)
	a = m.M
	b = m.StepsLeft
	k = dD
	goto b
bk:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	dA = Fn8876(m, dz+20, L, Y)
	a = m.M
	b = m.StepsLeft
	k = dA
	goto b
bp:
	bI = 25542640
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	af = bI
	goto m
bq:
	bL = E
	bM = k
	bN = z
	goto bu
br:
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(dJ)>>(uint(aa)%32))&1 != 0 {
		bJ = aa
		goto bt
	}
	goto bs
bw:
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(dK)>>(uint(ad)%32))&1 != 0 {
		bP = ad
		goto by
	}
	goto bx
bz:
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>3)&8188)+uint32(_consts[60])))
	if int32(uint32(dL)>>(uint(ae)%32))&1 != 0 {
		bQ = ae
		goto bB
	}
	goto bA
aG:
	ag = bV
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+64))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = dN - 1
	bW = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bW != 0 {
		ag = bW
		goto bC
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	ai = b0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = dQ - 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if b1 != 0 {
		ai = b1
		goto bD
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	ak = 0
	if s == ak {
		h = ak
		goto a
	}
	if 0 < A {
		goto bE
	}
bF:
	if s == 25542640 {
		h = ak
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	h = ak
	goto a
bE:
	aQ = s
	b5 = A
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b6 != 25542640 {
		goto bH
	}
bI:
	b7 = b5 - 1
	if b7 != 0 {
		aQ = aQ + 4
		b5 = b7
		goto bG
	}
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto bI
aT:
	h = 0
	goto a
aU:
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	m.StepsLeft = b - 1
	Fn10822(m)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	dU = Fn8593(m, b8, l0)
	a = m.M
	b = m.StepsLeft
	al = dU
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	if h != 0 {
		goto bJ
	}
	aR = 25907828
bK:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aR
	dV = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(f)+424)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+420)) = aR
	m.StepsLeft = b - 1
	Fn8594(m, f+428, dV, f+8, f+4, 3, l1)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		N = h
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dW <= 0 {
		N = h
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto i
bJ:
	aR = h
	goto bK
aZ:
	am = b9
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(am)+64))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = d1 - 1
	ca = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ca != 0 {
		am = ca
		goto bL
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto a4
ac:
	ce = ay
	goto ad
}
func Fn10782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aQ, d, aR, O, P, Q, aS, R, aT, S, T, A, t, u, aU int32
	var l, B, U, C, V, aV, D, W, aW, n, X, aX, c, aY, h, Y int32
	var Z, aa, ab, ac, ad, E, F, ae, aZ, af, a0, ag, G, ah, a1, a2 int32
	var ai, a3, aj, a4, ak, a5, a6, a7, al, a8, am, a9, an, v, i, H int32
	var w, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, I, bq, br, ao, ap, bs, bt, aq, bu, bv, bw, ar, J, x, bx int32
	var by, o, K, as, L, at, bz, bA, au, bB, av, bC, aw, f, bD, bE int32
	var bF, N, ax, bG, p, ay, az, aA, aB, aC, aD, bH, g, bI, bJ, aE int32
	var aF, aG, aH, y, e, bK, q, bL, aI, bM, bN, aJ, bO, aK, bP, aL int32
	var j, bQ, bR, bS, bT, bU, z, bV, bW, aM, bX, aN, bY, aO, bZ, b0 int32
	var b1, b2, r int32
	var aP, s int64
	var b3 float64
	_, _, _, _, _, _, _, _ = aZ, bc, bf, bi, bl, bx, bL, bQ
	k = 0
	aQ = m.G0
	d = aQ - 112
	m.G0 = d
	aR = *(*int32)(unsafe.Add(a, uint32(l7)))
	if k < aR {
		r = k
		goto c
	}
	if l0 != -2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25837860
	if l5 == 0 {
		goto k
	}
	if -1 <= l6 {
		goto l
	}
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(aX)
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	m.StepsLeft = b - 1
	c = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if l2 == 0 {
		goto m
	}
	if c == 0 {
		goto b
	}
	J = 0
	m.StepsLeft = b - 1
	x = Fn8485(m, d+12, l2, J, J, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bx = Fn10466(m, c, d+48, x, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = 25543456
	by = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if by != 2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if o == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = 0
	if base.B2i32(K == as)|base.B2i32(K == 25542640) == as {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = 0
	if base.B2i32(L == at)|base.B2i32(L == 25542640) == at {
		goto p
	}
q:
	if o == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25837860
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if bz&4 == 0 {
		f = c
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	au = bA - 4
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bB - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		f = c
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aw = bC - 4
	if aw == 25542640 {
		f = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	f = c
a:
	if f == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bD {
		goto s
	}
	if l3 != 0 {
		goto t
	}
u:
	r = f
c:
	m.G0 = d + 112
	m.StepsLeft = b
	return r
j:
	if l2 == 0 {
		goto v
	}
	S = -1
	if l1 == S {
		goto w
	}
	T = l1 + 4
x:
	A = 0
	m.StepsLeft = b - 1
	t = Fn8485(m, d+48, l2, A, A, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn9233(m, l0, T, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = 25543456
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aU != 2 {
		f = u
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if l == 0 {
		f = u
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = 0
	if base.B2i32(B == U)|base.B2i32(B == 25542640) == U {
		goto y
	}
z:
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = 0
	if base.B2i32(C == V)|base.B2i32(C == 25542640) == V {
		goto A
	}
B:
	if l == 25542640 {
		f = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	f = u
	goto a
v:
	O = -1
	if l1 == O {
		goto C
	}
	P = l1 + 4
D:
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	if Q != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	m.StepsLeft = b - 1
	aS = Fn8475(m, d+48)
	a = m.M
	b = m.StepsLeft
	R = aS
F:
	m.StepsLeft = b - 1
	aT = Fn9233(m, l0, P, R)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto a
C:
	P = O
	goto D
E:
	R = Q
	goto F
w:
	T = S
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto B
k:
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(aV)
	goto h
l:
	if l6 == -1 {
		goto G
	}
	n = l6
H:
	if n <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	X = 65512
J:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l5
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = n + base.B2i32(l6 == -1)
	goto h
G:
	D = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = D + 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(D+l5))))
	if aW != 0 {
		D = W
		goto K
	}
	n = (W - 2) >> 1
	goto H
I:
	X = n<<5 | 8
	goto J
m:
	if c == 0 {
		goto b
	}
	aY = m.G0
	h = aY - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
	m.StepsLeft = b - 1
	Y = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25543456
	if Y != 0 {
		goto L
	}
	aa = Z
M:
	m.StepsLeft = b - 1
	Fn8478(m, c+8, Y+aa+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25543456
	if ab != 0 {
		goto N
	}
	ad = ac
O:
	m.StepsLeft = b - 1
	Fn8478(m, c+44, ab+ad+4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(E)
	F = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = 25903172
	ae = 0
	m.StepsLeft = b - 1
	aZ = Fn8750(m, c+92, d+48, ae)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = F
	af = *(*int32)(unsafe.Add(a, _consts[65]))
	if af == ae {
		goto P
	}
	ag = af
Q:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 25543456
	ah = 4
	m.StepsLeft = b - 1
	Fn8478(m, c+288, ag+ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = G
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = aP
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if a1&ah == G {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ai = a2 - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ak = a4 - 4
	if ak == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
e:
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if a6&4 == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	al = a7 - 4
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	an = a9 - 4
	if an == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
f:
	v = c + 284
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = 0
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	w = h + 8
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+108))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, H, i, w)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+108))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, i, i, w)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+108))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 2, i, w)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+108))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 3, i, w)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l7)))
	if bm <= H {
		goto R
	}
S:
	m.StepsLeft = b - 1
	bp = Fn10403(m, v, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = bp
	m.StepsLeft = b - 1
	Fn10463(m, c, v, l7)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I != 0 {
		goto T
	}
U:
	m.G0 = h + 16
	goto b
L:
	aa = 648
	goto M
N:
	ad = 648
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	a0 = Fn8475(m, h+12)
	a = m.M
	b = m.StepsLeft
	ag = a0
	goto Q
R:
	m.StepsLeft = b - 1
	bn = Fn10589(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn8961(m, bn, v, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bo
	goto S
T:
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+208))
	m.StepsLeft = b - 1
	ao = m.T0[br].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(ao)
	if ao != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 4503599627370496
	ar = -1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ar
	goto U
V:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+212))
	m.StepsLeft = b - 1
	b3 = m.T0[bt].(func(*base.Module, int32) float64)(m, ap)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = b3
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+216))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = bw
	goto W
n:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	r = k
	goto c
s:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	r = k
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25837860
	if l4 < -1 {
		goto X
	}
	if l4 == -1 {
		goto Y
	}
	p = l4
Z:
	if p <= 1023 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = p
	ay = 65512
ab:
	az = p + base.B2i32(l4 == -1)
	aA = l3
	aB = ay
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aA
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aC = d + 48
	m.StepsLeft = b - 1
	aD = Fn10583(m, aC, d+12)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		z = aD
		goto i
	}
	bH = m.G0
	g = bH - 80
	m.G0 = g
	m.StepsLeft = b - 1
	bI = Fn10585(m, aC, g+76, g+72, g+68, g - -64)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto ad
	}
	bJ = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	aE = *(*int32)(unsafe.Add(a, uint32(g)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+76))
	m.StepsLeft = b - 1
	y = Fn10586(m, aE, aF, aG, int32(uint32(aH)>>31), g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bM&4 == 0 {
		j = e
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aJ = bN - 4
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bO - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		j = e
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aL = bP - 4
	if aL == 25542640 {
		j = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	j = e
d:
	m.G0 = g + 80
	if j != 0 {
		z = j
		goto i
	}
	m.StepsLeft = b - 1
	bQ = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	bR = 25957880
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+48))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, bR)
	a = m.M
	b = m.StepsLeft
	z = bU
i:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25837860
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if bV&4 == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aM = bW - 4
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bX - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aO = bY - 4
	if aO == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	if z == 0 {
		goto ag
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32, int32))(m, f, z)
	a = m.M
	b = m.StepsLeft
	goto u
X:
	az = 0
	aA = k
	aB = 1
	goto ac
Y:
	N = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = N + 2
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(N+l3))))
	if bG != 0 {
		N = ax
		goto ah
	}
	p = (ax - 2) >> 1
	goto Z
aa:
	ay = p<<5 | 8
	goto ab
ad:
	j = 0
	goto d
ae:
	bK = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25906288
	q = 0
	m.StepsLeft = b - 1
	bL = Fn8750(m, e+4, y, q)
	a = m.M
	b = m.StepsLeft
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = s
	*(*uint8)(unsafe.Add(a, uint32(e)+70)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+79)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = s
	*(*uint8)(unsafe.Add(a, uint32(e)+116)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = s
	aI = 60
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aH * ((aE*aI+aF)*aI + aG) * 1000
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.StepsLeft = b - 1
	m.T0[b0].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto c
}
