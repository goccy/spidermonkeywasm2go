//go:build !arm64 && !amd64

package p44

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p43"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn2002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, l, c, cd, aX, fo, u, aY, fp, fq, j, d, y, ce, aZ, a0 int32
	var fr, fs, cf, a1, ft, fu, fv, cg, fw, ch, ac, N, ci, cj, fx, D int32
	var i, r, h, a2, s, O, P, ck, cl, cm, cn, a3, fy, fz, fA, a4 int32
	var aq, a5, co, ar, cp, a6, cq, cr, p, a7, a8, t, fB, E, fC, cs int32
	var ct, fD, fE, fF, a9, Q, fG, cu, cv, fH, cw, cx, fI, cy, cz, cA int32
	var cB, cC, fJ, cD, cE, ba, ad, fK, fL, cF, as, at, fM, fN, fO, bb int32
	var cG, fP, fQ, cH, bc, bd, cI, fR, fS, cJ, fT, fU, cK, au, be, av int32
	var cL, f, bf, aw, bg, cM, ax, cN, bh, cO, cP, q, R, cQ, cR, F int32
	var cS, S, cT, cU, cV, fV, fW, fX, cW, fY, bi, fZ, f0, f1, ae, f2 int32
	var f3, f4, f5, f6, f7, bj, cX, f8, f9, ga, gb, gc, gd, ge, bk, cY int32
	var gf, gg, ay, k, bl, bm, cZ, c0, gh, G, gi, c1, c2, gj, gk, gl int32
	var bn, T, gm, c3, c4, gn, c5, c6, gp, c7, c8, c9, da, bo, gq, db int32
	var af, dc, gr, dd, az, aA, gs, gt, gu, bp, de, gv, gw, df, bq, br int32
	var gx, gy, dg, gz, gA, dh, ag, aB, ah, bs, gB, gC, gD, di, dj, dk int32
	var gE, H, gF, dl, dm, gG, gH, gI, bt, U, gJ, dn, do, gK, dp, dq int32
	var gL, dr, ds, dt, du, dv, gM, dw, dx, bu, ai, gN, gO, dy, aC, aD int32
	var gP, gQ, gR, bv, dz, gS, gT, dA, bw, bx, dB, dC, by, dD, dE, V int32
	var bz, aE, gU, dF, gV, dG, gW, gX, bA, bB, bC, bD, dH, gY, dI, dJ int32
	var gZ, g0, dK, dL, aF, g1, W, bE, z, dM, dN, dO, bF, g2, g3, g4 int32
	var dP, dQ, aG, bG, I, dR, bH, g5, g6, g7, dS, dT, dU, aH, v, dV int32
	var bI, dW, dX, dY, dZ, g8, d0, d1, bJ, bK, X, d2, d3, g9, aI, ha int32
	var hb, hc, d4, d5, d6, aJ, d7, d8, hd, he, hf, aK, hg, Y, bL, A int32
	var d9, ea, eb, bM, hh, hi, hj, ec, ed, bN, bO, J, ee, bP, hk, hl int32
	var hm, ef, eg, eh, aL, B, ei, ej, bQ, ek, el, em, en, hn, eo, ep int32
	var bR, bS, Z, eq, er, ho, aM, hp, hq, hr, es, et, eu, g, e, hs int32
	var o, bT, ht, ev, ew, hu, ex, hv, hw, bU, aa, hx, ey, ez, hy, eA int32
	var eB, hz, eC, eD, eE, eF, bV, hA, hB, hC, hD, hE, hF, hG, hH, aN int32
	var bW, aj, eG, hI, eH, K, aO, hJ, hK, hL, bX, eI, hM, hN, eJ, bY int32
	var eK, hO, hP, hQ, hR, hS, hT, hU, hV, aP, bZ, eL, hW, hX, hY, b0 int32
	var eM, hZ, h0, eN, eO, h1, aQ, b1, eP, h2, h3, eQ, h4, h5, h6, h7 int32
	var b2, eR, h8, h9, eS, ia, ib, ic, b3, ab, id, eT, eU, ie, eV, eW int32
	var ig, eX, eY, eZ, e0, b4, ih, ii, ij, ik, il, im, in, io, aR, b5 int32
	var ak, e1, ip, e2, al, aS, iq, ir, is, it, b6, e3, iu, iv, e4, am int32
	var iw, ix, iy, iz, iA, b7, e5, iB, iC, e6, w, iD, iE, an, b8, aT int32
	var e7, aU, e8, ao, e9, b9, iF, iG, iH, fa, fb, fc, fd, fe, ff, aV int32
	var aW, ap, ca, iI, iJ, iK, fg, fh, fi, C, iL, iM, iN, n, iO, iP int32
	var iQ, iR, iS, iT, cb, fj, iU, iV, iW, iX, iY, iZ, i0, cc, fk, i1 int32
	var i2, x int32
	var fl, fm, fn, i3, i4, i5, i6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fQ, fY, f9, gg, gw, gT, hN, h0, h3, h9, iv, iC, iV, i2
	L = 0
	l = m.G0
	c = l + -64
	m.G0 = c
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cd&16 == L {
		goto an
	}
	u = l1
	aY = cd
ao:
	if aY&1024 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aY&64 != 0 {
		goto aq
	}
	D = fx
ar:
	i = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if i == 0 {
		t = L
		goto e
	}
	r = L
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(D+r<<1))))
	if h&64512 != 55296 {
		goto r
	}
	a2 = r + 1
	if uint32(i) <= uint32(a2) {
		goto r
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(D+a2<<1))))
	if s&64512 != 56320 {
		goto r
	}
	O = base.B2i32(base.B2i32(h != 55297) == 0)
	P = 65535
	if O&base.B2i32(uint32((s+9176)&P) < 40)|O&base.B2i32(uint32((s+9000)&P) < 36)|(O&base.B2i32(uint32((s+8809)&P) < 11)|O&base.B2i32(uint32((s+8797)&P) < 15))|(O&base.B2i32(uint32((s+8781)&P) < 7)|O&base.B2i32(uint32((s+8773)&P) < 2)) != 0 {
		t = r
		goto e
	}
	ck = base.B2i32(base.B2i32(h != 55299) == 0)
	cl = 65535
	if ck&base.B2i32(uint32((s+9024)&cl) < 51)|ck&base.B2i32(uint32((s+8848)&cl) < 22) != 0 {
		t = r
		goto e
	}
	cm = s & 57312
	if base.B2i32(h == 55302)&base.B2i32(cm == 56512) != 0 {
		t = r
		goto e
	}
	cn = base.B2i32(base.B2i32(h != 55323) == 0)
	if cn&base.B2i32(cm == 56928)|cn&base.B2i32(uint32((s+8517)&65535) < 25) != 0 {
		t = r
		goto e
	}
	if base.B2i32(h == 55354)&base.B2i32(uint32((s+8926)&65535) < 34) == 0 {
		a7 = a2
		goto s
	}
	t = r
e:
	if t == i {
		ae = u
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l + -24
	fl = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380908
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fl
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fB
	E = l + -52
	if uint32(i) < 13 {
		bc = 1
		goto I
	}
	if 1073741823 <= uint32(i) {
		goto at
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+1308)))
	if fF != 1 {
		goto k
	}
	a9 = (i<<1 + 7) & -8
	if 1024 < uint32(a9) {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	cv = cu + a9
	if uint32(fG) < uint32(cv) {
		goto au
	}
	cy = cu
	cz = cv
av:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	as = cy
	at = 1
t:
	fM = *(*int32)(unsafe.Add(a, uint32(E)+44))
	switch fM - 2 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = at
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = i
	bc = 1
I:
	bd = bc
K:
	if bd == 0 {
		ae = 0
		goto j
	}
	cI = t << 1
	if cI != 0 {
		goto ay
	}
az:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fU != 0 {
		goto aA
	}
	cK = l + -52
aB:
	m.StepsLeft = b - 1
	au = Fn2003(m, cK, D, t, i, i)
	a = m.M
	b = m.StepsLeft
	if uint32(i) <= uint32(au) {
		goto aC
	}
	be = D + au<<1
	av = i
	cL = i
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if uint32(f) < 128 {
		S = av
		goto L
	}
	bf = 0
	if uint32((f+1256)&65535) < 1479 {
		q = bf
		goto a
	}
	if uint32(f) <= 1415 {
		goto aE
	}
	if uint32(f) <= 8188 {
		goto aF
	}
	if uint32(f) < 64256 {
		q = bf
		goto a
	}
	q = base.B2i32(uint32((f+1261)&65535) < 65524)
a:
	if q == 0 {
		S = av
		goto L
	}
	R = 2
	if uint32(f) <= 1414 {
		goto aG
	}
	switch f - 7830 {
	case 0, 1, 2, 3, 4, 186, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 284, 285, 286, 288, 294, 300, 301, 302, 304, 310, 320, 334, 336, 348, 349, 350, 352, 358:
		F = R
		goto g
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 187, 189, 191, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 282, 283, 287, 290, 291, 292, 293, 295, 296, 297, 298, 299, 303, 306, 307, 308, 309, 311, 312, 313, 314, 315, 318, 319, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 335, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 351, 354, 355, 356, 357:
		goto l
	case 188, 190, 192, 289, 305, 316, 317, 321, 332, 333, 337, 353:
		goto u
	default:
	}
	cQ = f - 64256
	if 23 < uint32(cQ) {
		goto M
	}
	cR = int32(1) << (uint(cQ) % 32)
	if cR&16253031 != 0 {
		F = R
		goto g
	}
	if cR&24 == 0 {
		goto M
	}
u:
	F = 3
g:
	cS = F
aH:
	S = cS + av - 1
L:
	cT = cL - 1
	if au != cT {
		be = be + 2
		av = S
		cL = cT
		goto aD
	}
	cU = 0
	cV = l + -52
	m.StepsLeft = b - 1
	fV = Fn5989(m, cV, l0, i, S)
	a = m.M
	b = m.StepsLeft
	if fV == cU {
		ae = cU
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fX != 0 {
		goto aI
	}
	cW = cV
aJ:
	m.StepsLeft = b - 1
	fY = Fn2003(m, cW, D, au, i, S)
	a = m.M
	b = m.StepsLeft
	bi = S
aK:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fZ == 1 {
		goto aL
	}
	m.StepsLeft = b - 1
	f1 = Fn5991(m, l+-52, l0, bi, 0)
	a = m.M
	b = m.StepsLeft
	ae = f1
j:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	switch f2 - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
i:
	x = ae
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return x
an:
	m.StepsLeft = b - 1
	aX = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		x = L
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = aX
	aY = fo
	goto ao
f:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	switch iO - 1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		x = n
		goto c
	}
v:
	if k == d {
		n = u
		goto f
	}
	bm = k
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bm+j))))
	if base.B2i32(cZ == 181)|base.B2i32(cZ == 255) != 0 {
		goto aR
	}
	c0 = bm + 1
	if d != c0 {
		bm = c0
		goto aQ
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l + -24
	fm = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fm
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380888
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fm
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gh
	G = l + -52
	if uint32(d) < 25 {
		bq = 1
		goto N
	}
	if 1073741823 <= uint32(d) {
		goto aS
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+1308)))
	if gl != 1 {
		goto m
	}
	bn = (d + 7) & 2147483640
	if 1024 < uint32(bn) {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	c4 = c3 + bn
	if uint32(gm) < uint32(c4) {
		goto aT
	}
	c7 = c3
	c8 = c4
aU:
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	az = c7
	aA = 1
w:
	gs = *(*int32)(unsafe.Add(a, uint32(G)+44))
	switch gs - 2 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = d
	bq = 1
N:
	br = bq
P:
	if br == 0 {
		n = 0
		goto f
	}
	if k != 0 {
		goto aX
	}
aY:
	if bl == 0 {
		aL = k
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gA != 0 {
		goto aZ
	}
	dh = l + -52
a0:
	ag = k
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ag+j))))
	if aB == 223 {
		aL = ag
		goto Q
	}
	ah = base.I32_extend8_s(aB)
	if ah < 0 {
		goto a2
	}
	if uint32((ah-97)&255) < 26 {
		goto a3
	}
	di = ah
a4:
	dj = di
a5:
	*(*uint8)(unsafe.Add(a, uint32(ag+dh))) = uint8(dj)
	dk = ag + 1
	if d != dk {
		ag = dk
		goto a1
	}
	C = d
h:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if iL == 1 {
		goto a6
	}
	m.StepsLeft = b - 1
	iN = Fn5991(m, l+-52, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	n = iN
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if fq&64 != 0 {
		goto a7
	}
	j = fp
a8:
	d = *(*int32)(unsafe.Add(a, uint32(u)+4))
	switch d {
	case 0:
		k = d
		bl = L
		goto v
	case 1:
		goto a9
	default:
	}
R:
	ac = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ac+j))))
	if 0 <= base.I32_extend8_s(N) {
		goto bb
	}
	ci = 223
	if base.B2i32(N != 247)&base.B2i32(uint32(ci) < uint32(N))|(base.B2i32(N == 181)|base.B2i32(N == ci)) != 0 {
		k = ac
		bl = 1
		goto v
	}
bc:
	cj = ac + 1
	if d != cj {
		ac = cj
		goto ba
	}
	n = u
	goto f
a7:
	j = u + 8
	goto a8
a9:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ce = base.B2i32(y == 181)
	if ce|base.B2i32(y == 223)|base.B2i32(y == 255) == 0 {
		goto bd
	}
	ch = L
be:
	if ce|base.B2i32(y == 255) != 0 {
		goto R
	}
	if y != 223 {
		n = ch
		goto f
	}
	goto R
bd:
	aZ = base.I32_extend8_s(y)
	a0 = aZ & 255
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[0])))
	if 0 <= aZ {
		goto bf
	}
	a1 = 6
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(a1)%32)))+uint32(_consts[1]))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(y&63|ft<<(uint(a1)%32))+uint32(_consts[2]))))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fu*a1)+uint32(_consts[3]))))
	cg = fv + a0
bg:
	fw = *(*int32)(unsafe.Add(a, uint32(fs+cg&65535<<2)+uint32(_consts[4])))
	ch = fw
	goto be
bf:
	if uint32((aZ-97)&255) < 26 {
		goto bh
	}
	cf = a0
bi:
	cg = cf
	goto bg
bh:
	cf = a0 - 32
	goto bi
bb:
	if 26 <= uint32((N-97)&255) {
		goto bc
	}
	k = ac
	bl = 1
	goto v
aq:
	D = u + 8
	goto ar
bj:
	t = a8
	goto e
s:
	a8 = a7 + 1
	if uint32(a8) < uint32(i) {
		r = a8
		goto as
	}
	goto bj
r:
	if uint32(h) <= 127 {
		goto bk
	}
	a3 = 6
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(a3)%32)))+uint32(_consts[1]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h&63|fy<<(uint(a3)%32))+uint32(_consts[2]))))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(fz*a3)+uint32(_consts[3]))))
	if fA != 0 {
		t = r
		goto e
	}
	a4 = 0
	if uint32((h+1256)&65535) < 1479 {
		p = a4
		goto b
	}
	if uint32(h) <= 1415 {
		goto bl
	}
	if uint32(h) <= 8188 {
		goto bm
	}
	if uint32(h) < 64256 {
		p = a4
		goto b
	}
	p = base.B2i32(uint32((h+1261)&65535) < 65524)
b:
	if p != 0 {
		t = r
		goto e
	}
	a7 = r
	goto s
bk:
	if 26 <= uint32((h-97)&65535) {
		a7 = r
		goto s
	}
	t = r
	goto e
bl:
	aq = 1
	if h&2015 == 912 {
		p = aq
		goto b
	}
	if h <= 495 {
		goto bn
	}
	if base.B2i32(h == 496)|base.B2i32(h == 1415) != 0 {
		p = aq
		goto b
	}
bo:
	p = 0
	goto b
bn:
	if h == 223 {
		p = aq
		goto b
	}
	if h != 329 {
		goto bo
	}
	p = aq
	goto b
bm:
	if uint32(h) <= 7834 {
		goto bp
	}
	if uint32(h) < 8016 {
		p = a4
		goto b
	}
	a5 = 1
	co = 65535
	if base.B2i32(h&8185 == 8016)|base.B2i32(uint32((h-8064)&co) < 48)|base.B2i32(uint32((h-8114)&co) < 3) != 0 {
		p = a5
		goto b
	}
	ar = h & 8190
	if ar == 8118 {
		p = a5
		goto b
	}
	cp = (h - 8124) & 65535
	if base.B2i32(uint32(cp) <= 8)&(int32(base.Ui32(int32(449))>>(uint(cp)%32))&1) != 0 {
		p = a5
		goto b
	}
	a6 = 65535
	cq = h & a6
	cr = 3
	p = base.B2i32(cq == 8188) | (base.B2i32(cq == 8140) | base.B2i32(ar == 8134) | base.B2i32(h&8186 == 8146) | base.B2i32(uint32((h-8162)&a6) < uint32(cr)) | base.B2i32(ar == 8166) | base.B2i32(uint32((h-8178)&a6) < uint32(cr)) | base.B2i32(ar == 8182))
	goto b
bp:
	p = base.B2i32(7829 < uint32(h))
	goto b
at:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fC + cs
	ct = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, ct)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fD - cs
	bd = ct
	goto K
k:
	if uint32(i) <= 256 {
		goto bq
	}
	ba = i << 1
	m.StepsLeft = b - 1
	ad = Fn1061(m, ba+10)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	fK = 1
	fL = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ad))), uint32(fK))
	cF = ad + 8
	*(*uint16)(unsafe.Add(a, uint32(cF+ba))) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ba + 2
	as = cF
	at = 3
	goto t
au:
	m.StepsLeft = b - 1
	fH = Fn3680(m, Q)
	a = m.M
	b = m.StepsLeft
	if fH != 99 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	cx = cw + a9
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(fI) < uint32(cx) {
		goto k
	}
	cy = cw
	cz = cx
	goto av
bq:
	cA = 2
	cB = i << 1
	m.StepsLeft = b - 1
	cC = Fn1061(m, cB)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		as = cC
		at = cA
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cD = 0
	m.StepsLeft = b - 1
	cE = Fn5610(m, fJ, cD, cB, cD, l0)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		as = cE
		at = cA
		goto t
	}
	bc = 0
	goto I
br:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bd = 0
	goto K
S:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto J
ax:
	fO = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bb = fO - 8
	cG = 1
	fP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bb))), base.Ui32(cG)))
	if fP != cG {
		goto J
	}
	fQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	cH = bb
	goto S
aw:
	fN = *(*int32)(unsafe.Add(a, uint32(E)+40))
	cH = fN
	goto S
ay:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fS != 0 {
		goto bs
	}
	cJ = E
bt:
	base.MemoryCopy(m, cJ, D, cI)
	goto az
bs:
	cJ = fR
	goto bt
aA:
	cK = fT
	goto aB
aC:
	bi = i
	goto aK
aE:
	aw = 1
	if f&2015 == 912 {
		q = aw
		goto a
	}
	if f <= 495 {
		goto bu
	}
	if base.B2i32(f == 496)|base.B2i32(f == 1415) != 0 {
		q = aw
		goto a
	}
bv:
	q = 0
	goto a
bu:
	if f == 223 {
		q = aw
		goto a
	}
	if f != 329 {
		goto bv
	}
	q = aw
	goto a
aF:
	if uint32(f) <= 7834 {
		goto bw
	}
	if uint32(f) < 8016 {
		q = bf
		goto a
	}
	bg = 1
	cM = 65535
	if base.B2i32(f&8185 == 8016)|base.B2i32(uint32((f-8064)&cM) < 48)|base.B2i32(uint32((f-8114)&cM) < 3) != 0 {
		q = bg
		goto a
	}
	ax = f & 8190
	if ax == 8118 {
		q = bg
		goto a
	}
	cN = (f - 8124) & 65535
	if base.B2i32(uint32(cN) <= 8)&(int32(base.Ui32(int32(449))>>(uint(cN)%32))&1) != 0 {
		q = bg
		goto a
	}
	bh = 65535
	cO = f & bh
	cP = 3
	q = base.B2i32(cO == 8188) | (base.B2i32(cO == 8140) | base.B2i32(ax == 8134) | base.B2i32(f&8186 == 8146) | base.B2i32(uint32((f-8162)&bh) < uint32(cP)) | base.B2i32(ax == 8166) | base.B2i32(uint32((f-8178)&bh) < uint32(cP)) | base.B2i32(ax == 8182))
	goto a
bw:
	q = base.B2i32(7829 < uint32(f))
	goto a
l:
	cS = 0
	goto aH
M:
	if f == 1415 {
		F = R
		goto g
	}
	goto l
aG:
	if uint32(f) <= 495 {
		goto bx
	}
	if f == 496 {
		F = R
		goto g
	}
	if f == 912 {
		goto u
	}
	if f != 944 {
		goto l
	}
	goto u
bx:
	if f == 223 {
		F = R
		goto g
	}
	if f != 329 {
		goto l
	}
	F = R
	goto g
aI:
	cW = fW
	goto aJ
aL:
	m.StepsLeft = b - 1
	f0 = Fn5990(m, l+-52, l0, bi, 0)
	a = m.M
	b = m.StepsLeft
	ae = f0
	goto j
n:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto i
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380908
	ga = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch gc - 2 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
		goto i
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380888
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch f5 - 2 {
	case 0:
		goto bA
	case 1:
	default:
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bj = f7 - 8
	cX = 1
	f8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bj))), base.Ui32(cX)))
	if f8 != cX {
		goto i
	}
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	ay = bj
	goto n
bA:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ay = f6
	goto n
bz:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bk = ge - 8
	cY = 1
	gf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bk))), base.Ui32(cY)))
	if gf != cY {
		goto i
	}
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	ay = bk
	goto n
by:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ay = gd
	goto n
Q:
	if uint32(d) <= uint32(aL) {
		goto bB
	}
	if uint32(aL) < uint32(d) {
		goto bC
	}
	B = d
bD:
	ei = d - B
	ej = ei & 3
	if ej == 0 {
		goto bE
	}
	bQ = B
	ek = d
	el = ej
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 1
	en = bQ + em
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+j))))
	eo = ek + base.B2i32(hn == 223)
	ep = el - em
	if ep != 0 {
		bQ = en
		ek = eo
		el = ep
		goto bF
	}
	bR = en
	bS = eo
bG:
	if uint32(B-d) <= 4294967292 {
		goto bH
	}
	g = bS
bI:
	e = l + -52
	hs = m.G0
	o = hs - 32
	m.G0 = o
	bT = 1
	if uint32(g) < 25 {
		w = bT
		goto d
	}
	if 1073741823 <= uint32(g) {
		goto bJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch ex {
	case 0:
		goto bK
	default:
	case 2:
		goto bL
	case 3:
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	i6 = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 4294967296
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ex
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = i6
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+1308)))
	if ic != 1 {
		goto o
	}
	b3 = (g + 7) & 2147483640
	if 1024 < uint32(b3) {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	id = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ab)))
	eU = eT + b3
	if uint32(id) < uint32(eU) {
		goto bN
	}
	eX = eT
	eY = eU
bO:
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	al = eX
	aS = 1
x:
	if d != 0 {
		goto bP
	}
bQ:
	ir = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch ir - 2 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g
	am = 1
U:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25380888
	iw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(o)+28))
	switch iy - 2 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
		w = am
	}
d:
	m.G0 = o + 32
	if w == 0 {
		n = 0
		goto f
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if iE != 0 {
		goto bV
	}
	an = e
bW:
	if g != d {
		goto bX
	}
	aV = B
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+j))))
	if aW == 223 {
		goto bZ
	}
	ap = base.I32_extend8_s(aW)
	if ap < 0 {
		goto b0
	}
	if uint32((ap-97)&255) < 26 {
		goto b1
	}
	fg = ap
b2:
	fh = fg
b3:
	*(*uint8)(unsafe.Add(a, uint32(an+aV))) = uint8(fh)
	fi = aV + 1
	if d != fi {
		aV = fi
		goto bY
	}
	C = d
	goto h
aR:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l + -24
	fn = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380908
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gE
	H = l + -52
	if uint32(d) < 13 {
		bw = 1
		goto V
	}
	if 1073741823 <= uint32(d) {
		goto b4
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+1308)))
	if gI != 1 {
		goto p
	}
	bt = (d<<1 + 7) & -8
	if 1024 < uint32(bt) {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	do = dn + bt
	if uint32(gJ) < uint32(do) {
		goto b5
	}
	dr = dn
	ds = do
b6:
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	aC = dr
	aD = 1
y:
	gP = *(*int32)(unsafe.Add(a, uint32(H)+44))
	switch gP - 2 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = d
	bw = 1
V:
	bx = bw
X:
	if bx == 0 {
		n = 0
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if k != 0 {
		goto b9
	}
	dK = dB
	dL = dC
ca:
	if dK != 0 {
		goto cb
	}
	aF = l + -52
cc:
	g1 = m.G0
	W = g1 - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	if uint32(d) <= uint32(k) {
		aH = k
		goto Y
	}
	if d != d {
		goto cd
	}
	aG = k
	bG = aF + k<<1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+aG))))
	if I == 223 {
		aH = aG
		goto Y
	}
	dR = base.I32_extend8_s(I)
	if dR < 0 {
		goto cf
	}
	if uint32((dR-97)&255) < 26 {
		goto cg
	}
	dS = I
ch:
	dT = dS
ci:
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(dT)
	dU = aG + 1
	if d != dU {
		aG = dU
		bG = bG + 2
		goto ce
	}
cj:
	aH = d
Y:
	m.G0 = W + 16
	if uint32(aH) < uint32(d) {
		goto ck
	}
	v = d
cl:
	if uint32(d) <= uint32(v) {
		goto cm
	}
	dV = (d - v) & 3
	if dV == 0 {
		goto cn
	}
	bI = v
	dW = d
	dX = dV
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 1
	dZ = bI + dY
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bI+j))))
	d0 = dW + base.B2i32(g8 == 223)
	d1 = dX - dY
	if d1 != 0 {
		bI = dZ
		dW = d0
		dX = d1
		goto co
	}
	bJ = dZ
	bK = d0
cp:
	if uint32(v-d) <= 4294967292 {
		goto cq
	}
	aJ = bK
cr:
	d7 = 0
	d8 = l + -52
	m.StepsLeft = b - 1
	hd = Fn5989(m, d8, l0, d, aJ)
	a = m.M
	b = m.StepsLeft
	if hd == d7 {
		n = d7
		goto f
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if hf != 0 {
		goto cs
	}
	aK = d8
ct:
	hg = m.G0
	Y = hg - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = v
	if uint32(d) <= uint32(v) {
		goto z
	}
	if d != aJ {
		goto cu
	}
	bN = v
	bO = aK + v<<1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+bN))))
	if J == 223 {
		goto z
	}
	ee = base.I32_extend8_s(J)
	if ee < 0 {
		goto cw
	}
	if uint32((ee-97)&255) < 26 {
		goto cx
	}
	ef = J
cy:
	eg = ef
cz:
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(eg)
	eh = bN + 1
	if d != eh {
		bN = eh
		bO = bO + 2
		goto cv
	}
z:
	m.G0 = Y + 16
	C = aJ
	goto h
aS:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gi + c1
	c2 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, c2)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gj - c1
	br = c2
	goto P
m:
	if uint32(d) <= 513 {
		goto cA
	}
	m.StepsLeft = b - 1
	af = Fn1061(m, d+9)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	dc = 1
	gr = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(af))), uint32(dc))
	dd = af + 8
	*(*uint8)(unsafe.Add(a, uint32(dd+d))) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = d + dc
	az = dd
	aA = 3
	goto w
aT:
	m.StepsLeft = b - 1
	gn = Fn3680(m, T)
	a = m.M
	b = m.StepsLeft
	if gn != 99 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	c6 = c5 + bn
	gp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(gp) < uint32(c6) {
		goto m
	}
	c7 = c5
	c8 = c6
	goto aU
cA:
	c9 = 2
	m.StepsLeft = b - 1
	da = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		az = da
		aA = c9
		goto w
	}
	bo = 0
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	db = Fn5610(m, gq, bo, d, bo, l0)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		az = db
		aA = c9
		goto w
	}
	bq = bo
	goto N
cB:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	br = 0
	goto P
Z:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto O
aW:
	gu = *(*int32)(unsafe.Add(a, uint32(G)+40))
	bp = gu - 8
	de = 1
	gv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bp))), base.Ui32(de)))
	if gv != de {
		goto O
	}
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	df = bp
	goto Z
aV:
	gt = *(*int32)(unsafe.Add(a, uint32(G)+40))
	df = gt
	goto Z
aX:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gy != 0 {
		goto cC
	}
	dg = G
cD:
	base.MemoryCopy(m, dg, j, k)
	goto aY
cC:
	dg = gx
	goto cD
aZ:
	dh = gz
	goto a0
a2:
	bs = 6
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(bs)%32)))+uint32(_consts[1]))))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aB&63|gB<<(uint(bs)%32))+uint32(_consts[2]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC*bs)+uint32(_consts[3]))))
	dj = ah + gD
	goto a5
a3:
	di = ah - 32
	goto a4
b4:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gF + dl
	dm = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dm)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = gG - dl
	bx = dm
	goto X
p:
	if uint32(d) <= 256 {
		goto cE
	}
	bu = d << 1
	m.StepsLeft = b - 1
	ai = Fn1061(m, bu+10)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(ai))) = 0
	gN = 1
	gO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai))), uint32(gN))
	dy = ai + 8
	*(*uint16)(unsafe.Add(a, uint32(dy+bu))) = uint16(gO)
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bu + 2
	aC = dy
	aD = 3
	goto y
b5:
	m.StepsLeft = b - 1
	gK = Fn3680(m, U)
	a = m.M
	b = m.StepsLeft
	if gK != 99 {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(U)))
	dq = dp + bt
	gL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(gL) < uint32(dq) {
		goto p
	}
	dr = dp
	ds = dq
	goto b6
cE:
	dt = 2
	du = d << 1
	m.StepsLeft = b - 1
	dv = Fn1061(m, du)
	a = m.M
	b = m.StepsLeft
	if dv != 0 {
		aC = dv
		aD = dt
		goto y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dw = 0
	m.StepsLeft = b - 1
	dx = Fn5610(m, gM, dw, du, dw, l0)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		aC = dx
		aD = dt
		goto y
	}
	bw = 0
	goto V
cF:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = 0
	goto X
aa:
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	goto W
b8:
	gR = *(*int32)(unsafe.Add(a, uint32(H)+40))
	bv = gR - 8
	dz = 1
	gS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bv))), base.Ui32(dz)))
	if gS != dz {
		goto W
	}
	gT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)))))
	dA = bv
	goto aa
b7:
	gQ = *(*int32)(unsafe.Add(a, uint32(H)+40))
	dA = gQ
	goto aa
b9:
	if dB != 0 {
		goto cG
	}
	by = H
cH:
	dD = k & 3
	dE = 0
	if 4 <= uint32(k) {
		goto cI
	}
	bB = dE
cJ:
	bC = bB + j
	bD = by + bB<<1
	dH = dD
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(gY)
	dI = 1
	dJ = dH - dI
	if dJ != 0 {
		bC = bC + dI
		bD = bD + 2
		dH = dJ
		goto cK
	}
cL:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dK = g0
	dL = gZ
	goto ca
cG:
	by = dC
	goto cH
cI:
	V = by
	bz = dE
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = bz + j
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(gU)
	dF = 2
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aE+1))))
	*(*uint16)(unsafe.Add(a, uint32(V+dF))) = uint16(gV)
	dG = 4
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aE+dF))))
	*(*uint16)(unsafe.Add(a, uint32(V+dG))) = uint16(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aE+3))))
	*(*uint16)(unsafe.Add(a, uint32(V+6))) = uint16(gX)
	bA = bz + dG
	if k&-4 != bA {
		V = V + 8
		bz = bA
		goto cM
	}
	if dD == 0 {
		goto cL
	}
	bB = bA
	goto cJ
cb:
	aF = dL
	goto cc
cd:
	bE = k
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+bE))))
	if z == 223 {
		goto cO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dN = base.I32_extend8_s(z)
	if 0 <= dN {
		goto cP
	}
	bF = 6
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(bF)%32)))+uint32(_consts[1]))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(z&63|g2<<(uint(bF)%32))+uint32(_consts[2]))))
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(g3*bF)+uint32(_consts[3]))))
	dP = g4 + z
cQ:
	*(*uint16)(unsafe.Add(a, uint32(aF+dM<<1))) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dM + 1
cR:
	dQ = bE + 1
	if d != dQ {
		bE = dQ
		goto cN
	}
	goto cj
cO:
	m.StepsLeft = b - 1
	Fn5149(m, z, aF, W+12)
	a = m.M
	b = m.StepsLeft
	goto cR
cP:
	if uint32((dN-97)&255) < 26 {
		goto cS
	}
	dO = z
cT:
	dP = dO
	goto cQ
cS:
	dO = z - 32
	goto cT
cf:
	bH = 6
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(bH)%32)))+uint32(_consts[1]))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(I&63|g5<<(uint(bH)%32))+uint32(_consts[2]))))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g6*bH)+uint32(_consts[3]))))
	dT = g7 + I
	goto ci
cg:
	dS = I - 32
	goto ch
ck:
	v = aH
	goto cl
cm:
	C = d
	goto h
cn:
	bJ = v
	bK = d
	goto cp
cq:
	X = bJ + j
	d2 = bK
	d3 = d - bJ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aI = 223
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	d4 = d2 + base.B2i32(g9 == aI) + base.B2i32(ha == aI) + base.B2i32(hb == aI) + base.B2i32(hc == aI)
	d5 = 4
	d6 = d3 - d5
	if d6 != 0 {
		X = X + d5
		d2 = d4
		d3 = d6
		goto cU
	}
	aJ = d4
	goto cr
cs:
	aK = he
	goto ct
cu:
	bL = v
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+bL))))
	if A == 223 {
		goto cW
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ea = base.I32_extend8_s(A)
	if 0 <= ea {
		goto cX
	}
	bM = 6
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(bM)%32)))+uint32(_consts[1]))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(A&63|hh<<(uint(bM)%32))+uint32(_consts[2]))))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi*bM)+uint32(_consts[3]))))
	ec = hj + A
cY:
	*(*uint16)(unsafe.Add(a, uint32(aK+d9<<1))) = uint16(ec)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d9 + 1
cZ:
	ed = bL + 1
	if d != ed {
		bL = ed
		goto cV
	}
	goto z
cW:
	m.StepsLeft = b - 1
	Fn5149(m, A, aK, Y+12)
	a = m.M
	b = m.StepsLeft
	goto cZ
cX:
	if uint32((ea-97)&255) < 26 {
		goto c0
	}
	eb = A
c1:
	ec = eb
	goto cY
c0:
	eb = A - 32
	goto c1
cw:
	bP = 6
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(bP)%32)))+uint32(_consts[1]))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(J&63|hk<<(uint(bP)%32))+uint32(_consts[2]))))
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(hl*bP)+uint32(_consts[3]))))
	eg = hm + J
	goto cz
cx:
	ef = J - 32
	goto cy
bB:
	C = d
	goto h
bC:
	B = aL
	goto bD
bE:
	bR = B
	bS = d
	goto bG
bH:
	Z = bR + j
	eq = bS
	er = d - bR
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aM = 223
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(Z+3))))
	es = eq + base.B2i32(ho == aM) + base.B2i32(hp == aM) + base.B2i32(hq == aM) + base.B2i32(hr == aM)
	et = 4
	eu = er - et
	if eu != 0 {
		Z = Z + et
		eq = es
		er = eu
		goto c2
	}
	g = es
	goto bI
bJ:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ht + ev
	ew = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, ew, ev)
	a = m.M
	b = m.StepsLeft
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hu - 1
	w = ew
	goto d
A:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto d
bM:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = eO
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 4294967296
	aQ = h1 - 8
	m.StepsLeft = b - 1
	b1 = Fn1064(m, aQ, g+9)
	a = m.M
	b = m.StepsLeft
	if b1 == eO {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = g + 1
	eQ = b1 + 8
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ+g))) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch h5 - 2 {
	case 0:
		goto c4
	case 1:
		goto c5
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = eQ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g
	w = bT
	goto d
bL:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 4294967296
	m.StepsLeft = b - 1
	eK = Fn1064(m, bY, g)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		eL = eK
		goto ac
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+172)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+968))
	if hS != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3511(m, hO+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2:
		goto c8
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+1308)))
	if hw != 1 {
		goto q
	}
	bU = (g + 7) & 2147483640
	if 1024 < uint32(bU) {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)))
	ez = ey + bU
	if uint32(hx) < uint32(ez) {
		goto c9
	}
	eC = ey
	eD = ez
da:
	*(*int32)(unsafe.Add(a, uint32(aa))) = eD
	K = eC
	aO = 1
C:
	i3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(K))) = i5
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch hJ - 2 {
	case 0:
		goto db
	case 1:
		goto dc
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g
	w = 1
	goto d
q:
	if uint32(g) <= 513 {
		goto dd
	}
	m.StepsLeft = b - 1
	aj = Fn1061(m, g+9)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(aj))) = 0
	eG = 1
	hI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aj))), uint32(eG))
	eH = aj + 8
	*(*uint8)(unsafe.Add(a, uint32(eH+g))) = uint8(hI)
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g + eG
	K = eH
	aO = 3
	goto C
c9:
	m.StepsLeft = b - 1
	hy = Fn3680(m, aa)
	a = m.M
	b = m.StepsLeft
	if hy != 99 {
		goto q
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	eB = eA + bU
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(hz) < uint32(eB) {
		goto q
	}
	eC = eA
	eD = eB
	goto da
dd:
	eE = 2
	m.StepsLeft = b - 1
	eF = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if eF != 0 {
		K = eF
		aO = eE
		goto C
	}
	bV = 0
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB+172)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+968))
	if hE != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3511(m, hA+832)
	a = m.M
	b = m.StepsLeft
	switch bV {
	case 0:
		goto de
	case 1:
		goto df
	case 2:
		goto dg
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	if bW != 0 {
		K = bW
		aO = eE
		goto C
	}
	w = bV
	goto d
ae:
	goto dh
D:
	bW = 0
	goto ae
E:
	if aN != 0 {
		bW = aN
		goto ae
	}
	if l0 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto D
de:
	m.StepsLeft = b - 1
	hH = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	aN = hH
	goto E
dg:
	m.StepsLeft = b - 1
	hG = Fn1064(m, bV, g)
	a = m.M
	b = m.StepsLeft
	aN = hG
	goto E
df:
	m.StepsLeft = b - 1
	hF = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	aN = hF
	goto E
af:
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
	goto ad
dc:
	hL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bX = hL - 8
	eI = 1
	hM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bX))), base.Ui32(eI)))
	if hM != eI {
		goto ad
	}
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)))))
	eJ = bX
	goto af
db:
	hK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eJ = hK
	goto af
ac:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch hW - 2 {
	case 0:
		goto di
	case 1:
		goto dj
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = eL
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g
	w = bT
	goto d
dk:
	if bZ != 0 {
		eL = bZ
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto d
ah:
	goto dk
B:
	bZ = 0
	goto ah
F:
	if aP != 0 {
		bZ = aP
		goto ah
	}
	if l0 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto B
c6:
	m.StepsLeft = b - 1
	hV = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	aP = hV
	goto F
c8:
	m.StepsLeft = b - 1
	hU = Fn1064(m, bY, g)
	a = m.M
	b = m.StepsLeft
	aP = hU
	goto F
c7:
	m.StepsLeft = b - 1
	hT = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	aP = hT
	goto F
ai:
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
	goto ag
dj:
	hY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = hY - 8
	eM = 1
	hZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b0))), base.Ui32(eM)))
	if hZ != eM {
		goto ag
	}
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)))))
	eN = b0
	goto ai
di:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eN = hX
	goto ai
c3:
	eP = 1
	h2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aQ))), base.Ui32(eP)))
	if h2 != eP {
		goto A
	}
	h3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto A
aj:
	m.StepsLeft = b - 1
	Fn1062(m, eS)
	a = m.M
	b = m.StepsLeft
	goto ab
c5:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b2 = h7 - 8
	eR = 1
	h8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b2))), base.Ui32(eR)))
	if h8 != eR {
		goto ab
	}
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b2)))))
	eS = b2
	goto aj
c4:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eS = h6
	goto aj
o:
	if uint32(g) <= 513 {
		goto dl
	}
	m.StepsLeft = b - 1
	ak = Fn1061(m, g+9)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	e1 = 1
	ip = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak))), uint32(e1))
	e2 = ak + 8
	*(*uint8)(unsafe.Add(a, uint32(e2+g))) = uint8(ip)
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g + e1
	al = e2
	aS = 3
	goto x
bN:
	m.StepsLeft = b - 1
	ie = Fn3680(m, ab)
	a = m.M
	b = m.StepsLeft
	if ie != 99 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ab)))
	eW = eV + b3
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(ig) < uint32(eW) {
		goto o
	}
	eX = eV
	eY = eW
	goto bO
dl:
	eZ = 2
	m.StepsLeft = b - 1
	e0 = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		al = e0
		aS = eZ
		goto x
	}
	b4 = 0
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii+172)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+112))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+968))
	if il != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3511(m, ih+832)
	a = m.M
	b = m.StepsLeft
	switch b4 {
	case 0:
		goto dn
	case 1:
		goto do
	case 2:
		goto dp
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	if b5 != 0 {
		al = b5
		aS = eZ
		goto x
	}
	am = b4
	goto U
ak:
	goto dq
G:
	b5 = 0
	goto ak
H:
	if aR != 0 {
		b5 = aR
		goto ak
	}
	if l0 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto G
dn:
	m.StepsLeft = b - 1
	io = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	aR = io
	goto H
dp:
	m.StepsLeft = b - 1
	in = Fn1064(m, b4, g)
	a = m.M
	b = m.StepsLeft
	aR = in
	goto H
do:
	m.StepsLeft = b - 1
	im = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	aR = im
	goto H
dm:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	am = 0
	goto U
bP:
	iq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	base.MemoryCopy(m, al, iq, d)
	goto bQ
al:
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	goto T
bS:
	it = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b6 = it - 8
	e3 = 1
	iu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b6))), base.Ui32(e3)))
	if iu != e3 {
		goto T
	}
	iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)))))
	e4 = b6
	goto al
bR:
	is = *(*int32)(unsafe.Add(a, uint32(e)+40))
	e4 = is
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
	w = am
	goto d
bU:
	iA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	b7 = iA - 8
	e5 = 1
	iB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b7))), base.Ui32(e5)))
	if iB != e5 {
		w = am
		goto d
	}
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)))))
	e6 = b7
	goto am
bT:
	iz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	e6 = iz
	goto am
bV:
	an = iD
	goto bW
bX:
	b8 = B + j
	aT = B
	e7 = ei
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if aU == 223 {
		goto ds
	}
	ao = base.I32_extend8_s(aU)
	if 0 <= ao {
		goto dt
	}
	b9 = 6
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(b9)%32)))+uint32(_consts[1]))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aU&63|iF<<(uint(b9)%32))+uint32(_consts[2]))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG*b9)+uint32(_consts[3]))))
	fa = ao + iH
du:
	fb = an
	fc = fa
	fd = 1
dv:
	*(*uint8)(unsafe.Add(a, uint32(fb+aT))) = uint8(fc)
	fe = 1
	ff = e7 - fe
	if ff != 0 {
		b8 = b8 + fe
		aT = aT + fd
		e7 = ff
		goto dr
	}
	C = g
	goto h
ds:
	e8 = 83
	*(*uint8)(unsafe.Add(a, uint32(an+aT))) = uint8(e8)
	fb = an + 1
	fc = e8
	fd = 2
	goto dv
dt:
	if uint32((ao-97)&255) < 26 {
		goto dw
	}
	e9 = ao
dx:
	fa = e9
	goto du
dw:
	e9 = ao - 32
	goto dx
bZ:
	C = d
	goto h
b0:
	ca = 6
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(ca)%32)))+uint32(_consts[1]))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW&63|iI<<(uint(ca)%32))+uint32(_consts[2]))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ*ca)+uint32(_consts[3]))))
	fh = ap + iK
	goto b3
b1:
	fg = ap - 32
	goto b2
a6:
	m.StepsLeft = b - 1
	iM = Fn5990(m, l+-52, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	n = iM
	goto f
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380908
	iW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch iY - 2 {
	case 0:
		goto dy
	case 1:
		goto dz
	default:
		x = n
		goto c
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25380888
	iP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch iR - 2 {
	case 0:
		goto dA
	case 1:
	default:
		x = n
		goto c
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cb = iT - 8
	fj = 1
	iU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cb))), base.Ui32(fj)))
	if iU != fj {
		x = n
		goto c
	}
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)))))
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	x = n
	goto c
dA:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1062(m, iS)
	a = m.M
	b = m.StepsLeft
	x = n
	goto c
dz:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cc = i0 - 8
	fk = 1
	i1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cc))), base.Ui32(fk)))
	if i1 != fk {
		x = n
		goto c
	}
	i2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cc)))))
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	x = n
	goto c
dy:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1062(m, iZ)
	a = m.M
	b = m.StepsLeft
	x = n
	goto c
}
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ih, c, aE, ii, ij, ik, il, V, cO, cP, im, in, br, cQ, bs, cR int32
	var io, bt, ip, iq, bu, cS, ir, cT, is, cU, cV, cW, it, cX, iu, cY int32
	var G, iv, bv, iw, bw, ix, d, cZ, bx, iy, iz, iA, iB, iC, c0, by int32
	var iD, c1, iE, iF, B, iG, iH, c2, iI, c3, c4, iJ, iK, c5, iL, c6 int32
	var O, bz, iM, c7, al, iN, c8, iO, iP, iQ, iR, H, f, P, iS, iT int32
	var iU, iV, iW, iX, iY, aF, iZ, c9, i0, i1, i2, da, i3, i4, i5, i6 int32
	var i7, i8, db, i9, ja, bA, jb, C, jc, jd, je, dc, bB, w, jf, dd int32
	var de, jg, jh, df, dg, dh, ji, bC, di, dj, dk, jj, k, dl, s, jk int32
	var jl, jm, jn, jo, dm, dn, jp, jq, jr, js, do, dp, jt, dq, dr, ju int32
	var jv, ds, jw, jx, jy, jz, jA, dt, du, aG, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, dv, jL, jM, jN, jO, jP, dw, jQ, jR, jS, jT, jU int32
	var dx, dy, am, I, jV, aH, jW, jX, aI, bD, bE, bF, jY, jZ, bG, j0 int32
	var j1, t, j2, j3, j4, dz, j5, j6, j7, j8, j9, ka, W, dA, dB, kb int32
	var kc, bH, dC, bI, dD, kd, bJ, ke, kf, bK, dE, kg, dF, kh, dG, dH int32
	var dI, ki, dJ, kj, dK, g, X, kk, Q, dL, kl, km, dM, kn, dN, dO int32
	var ko, dP, kp, dQ, kq, kr, dR, dS, dT, dU, dV, bL, ks, dW, kt, ku int32
	var dX, kv, aJ, kw, dY, kx, ky, dZ, bM, d0, kz, kA, bN, d1, d2, kB int32
	var kC, bO, d3, d4, kD, d5, d6, r, e, Y, an, aK, Z, kE, kF, kG int32
	var kH, d7, bP, kI, kJ, kK, kL, bQ, kM, kN, bR, kO, d8, d9, kP, bS int32
	var kQ, kR, bT, kS, ea, eb, aL, aa, kT, kU, aM, bU, kV, kW, kX, kY int32
	var kZ, k0, k1, ec, k2, ed, ee, ef, eg, k3, k4, eh, k5, ei, k6, k7 int32
	var ej, ek, k8, k9, la, lb, lc, ld, le, el, bV, lf, em, lg, en, J int32
	var lh, li, lj, lk, ab, eo, ep, ll, lm, bW, eq, bX, er, ln, bY, lo int32
	var lp, bZ, es, lq, et, lr, eu, ev, ew, ls, ex, lt, ey, q, lu, lv int32
	var ez, lw, lx, eA, ly, eB, eC, eD, eE, eF, lz, eG, eH, eI, lA, eJ int32
	var lB, lC, eK, lD, lE, eL, lF, eM, b0, lG, lH, lI, lJ, eN, ac, eO int32
	var eP, aN, lK, lL, lM, eQ, aO, lN, lO, lP, lQ, eR, aP, lR, lS, lT int32
	var eS, aQ, lU, lV, lW, lX, lY, lZ, eT, aR, l9, ma, mb, eU, aS, mc int32
	var md, me, mf, mg, mh, mi, R, mj, aT, mk, ml, aU, mm, mn, aV, mo int32
	var mp, aW, mq, mr, aX, ms, mt, aY, mu, ad, aZ, eV, b1, mv, mw, eW int32
	var mx, eX, b2, eY, eZ, x, e0, my, mz, mA, mB, u, mC, b3, mD, b4 int32
	var mE, mF, mG, mH, mI, a0, mJ, mK, mL, mM, mN, a1, mO, e1, a2, D int32
	var S, mP, n, e2, mQ, mR, e3, ao, mS, y, b5, mT, mU, mV, mW, b6 int32
	var mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, T, e4, m7, m8, m9, ae int32
	var e5, e6, na, nb, b7, e7, b8, e8, nc, b9, nd, ne, ca, e9, nf, fa int32
	var ng, fb, fc, fd, nh, fe, ni, ff, nj, fg, fh, nk, nl, nm, nn, fi int32
	var no, fj, np, nq, nr, fk, fl, ns, fm, fn, nt, fo, nu, fp, fq, cb int32
	var nv, fr, nw, nx, ny, nz, a3, fs, nA, ft, fu, nB, nC, a4, nD, ap int32
	var fv, nE, fw, cc, fx, a5, fy, a6, cd, fz, fA, ce, nF, fB, fC, fD int32
	var fE, cf, a7, cg, nG, fF, fG, fH, fI, nH, ch, fJ, nI, fK, ci, nJ int32
	var fL, aq, nK, nL, fM, fN, cj, nM, ar, nN, nO, fO, fP, nP, ck, cl int32
	var fQ, nQ, nR, cm, fR, fS, fT, nS, fU, nT, cn, nU, fV, fW, nV, fX int32
	var nW, i, fY, fZ, a8, nX, f0, f1, nY, nZ, f2, n0, n1, f3, n2, as int32
	var f4, af, co, f5, a9, f6, ba, cp, f7, f8, cq, n3, f9, ga, gb, gc int32
	var bb, cr, cs, n4, gd, ge, gf, gg, n5, ag, gh, n6, n7, n8, n9, oa int32
	var gi, ob, oc, gj, od, oe, gk, ct, o, of, og, oh, oi, oj, ok, gl int32
	var ol, om, on, gm, gn, bc, oo, gp, op, oq, gq, gr, or, h, gs, cu int32
	var os, ot, cv, p, ou, ov, ow, ox, oy, oz, gt, oA, oB, oC, gu, gv int32
	var cw, gw, oD, oE, cx, gx, oF, oG, cy, gy, gz, gA, gB, oH, gC, gD int32
	var gE, oI, gF, gG, oJ, oK, bd, oL, oM, be, oN, gH, oO, bf, oP, gI int32
	var oQ, bg, oR, gJ, oS, j, gK, gL, bh, oT, gM, gN, oU, oV, gO, oW int32
	var oX, gP, oY, at, gQ, ah, cz, gR, bi, gS, bj, cA, gT, gU, cB, oZ int32
	var gV, gW, gX, gY, bk, cC, cD, o0, gZ, g0, g1, g2, o1, ai, g3, o2 int32
	var o3, o4, o5, o6, g4, o7, o8, g5, o9, pa, g6, bl, pb, g7, pc, pd int32
	var g8, g9, pe, pf, pg, ha, hb, ph, pi, pj, hc, hd, he, pk, z, A int32
	var hf, bm, pl, pm, pn, hg, hh, hi, hj, hk, hl, hm, hn, cE, ho, E int32
	var po, hp, pp, hq, hr, hs, bn, pq, ht, cF, cG, hu, pr, hv, hw, cH int32
	var bo, ps, hx, bp, cI, hy, pt, hz, hA, pu, hB, pv, hC, cJ, hD, pw int32
	var px, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cK, hO, py, pz, cL int32
	var hP, hQ, hR, pA, l, pB, pC, pD, au, pE, av, hS, hT, hU, pF, hV int32
	var pG, pH, pI, pJ, aw, ax, hW, hX, hY, pK, hZ, pL, pM, pN, pO, ay int32
	var az, h0, h1, h2, pP, h3, pQ, pR, pS int32
	var h4, h5, cM, cN, aA, F, bq, pT, h6, U, pU, h7, pV, pW, pX, h8 int64
	var pY, h9, pZ, v, ia, ib, ic, id, p0, p1, p2, ie, ig, p3, p4, p5 int64
	var aj, K, aB, aC, L, aD, ak, N, p6, p7 int64
	_, _, _, _ = iD, n1, ot, oX
	ih = m.G0
	c = ih - 2272
	m.G0 = c
	aE = l3 + 20
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ii == 0 {
		goto X
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if cO == 0 {
		goto Y
	}
	br = cO - 1
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if uint32(cQ) <= uint32(br) {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	cR = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	io = *(*int32)(unsafe.Add(a, uint32(V)+68))
	h4 = *(*int64)(unsafe.Add(a, uint32(io+br<<3)))
	bt = base.I32_wrap_i64(h4)
	if uint32(cR) <= uint32(bt) {
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bs)+80))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip+bt*20)+18)))
	if iq&4 == 0 {
		goto aa
	}
	cU = cR
	cV = bs
ab:
	cW = base.I32_wrap_i64(int64(uint64(h4) >> 32))
	if uint32(cU) <= uint32(cW) {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(cV)+80))
	cX = it + cW*20
ac:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+16)))
	cY = iu
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+2248)) = l2
	G = c + 2252
	h5 = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = h5
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = h5
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = iv + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bv != 0 {
		goto ae
	}
af:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bw != 0 {
		goto ag
	}
ah:
	d = c + 1704
	cZ = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+21)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+22)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+18)))
	iB = (iy | iz ^ -1) & base.B2i32(iA != 4)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iB)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cZ
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cM
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cM
	iC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = iC
	c0 = c + 1712
	m.StepsLeft = b - 1
	Fn2609(m, c0, 512)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = by
	if by != 0 {
		goto ai
	}
aj:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = c1
	cN = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 36
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = 68719476736
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+228)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = c0
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = c1
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+276)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c + 1780
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = c + 1824
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = c + 1868
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = c + 1900
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = 4
	iE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+13)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = B
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+376)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+296)) = uint8(iF)
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+402)) = B
	iG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+401)) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(d)+397)) = B
	iH = 12
	*(*uint8)(unsafe.Add(a, uint32(d)+396)) = uint8(iH)
	*(*uint8)(unsafe.Add(a, uint32(d)+448)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = l3
	bq = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d)+464)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+472)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+480)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = c + 2248
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if iI != 0 {
		goto ak
	}
	c5 = c2 + 16
al:
	iL = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iL + c6
	O = 0
	bz = c + 1944
	m.StepsLeft = b - 1
	iM = Fn3218(m, c+2008, l1, l3, bz, l4, base.B2i32(cY&7 == c6), O)
	a = m.M
	b = m.StepsLeft
	if iM == O {
		cH = O
		goto o
	}
	c7 = c + 2168
	al = *(*int32)(unsafe.Add(a, uint32(d)+460))
	iN = *(*int32)(unsafe.Add(a, uint32(al)))
	if iN == 6 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25396200
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+456))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = iR
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = c + 2112
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = d
	f = c + 672
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 648
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	iS = *(*int32)(unsafe.Add(a, uint32(P)))
	h6 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = h6
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = h6
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	U = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(P)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(P)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+596)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+592)) = iU
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = c + 752
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = iT
	*(*int64)(unsafe.Add(a, uint32(f)+728)) = U
	*(*uint8)(unsafe.Add(a, uint32(f)+696)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+664)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+632)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+600)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(f)+700)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+668)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+636)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+604)) = U
	iV = *(*int32)(unsafe.Add(a, uint32(P)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+736)) = iV
	*(*int64)(unsafe.Add(a, uint32(f)+752)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+744)) = -4294967296
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+740)))
	iX = iW & 224
	*(*uint8)(unsafe.Add(a, uint32(f)+740)) = uint8(iX)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	*(*uint8)(unsafe.Add(a, uint32(f)+760)) = uint8(iY)
	base.MemoryFill(m, c+1433, H, int32(126))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+777)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(f)+766)) = uint8(aF)
	iZ = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+763)) = uint16(iZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+775)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(f)+773)) = uint8(aF)
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = c9
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1564)))
	i1 = i0 & 240
	*(*uint8)(unsafe.Add(a, uint32(c)+1564)) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+652))
	da = *(*int32)(unsafe.Add(a, uint32(i2)+80))
	i3 = *(*int32)(unsafe.Add(a, uint32(da)+840))
	*(*int32)(unsafe.Add(a, uint32(da)+840)) = i3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25396104
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+456))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(c)+1572)) = i5
	*(*int64)(unsafe.Add(a, uint32(c)+1580)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1576)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+1568)) = l1
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+460))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = c9
	*(*uint8)(unsafe.Add(a, uint32(c)+1588)) = uint8(base.B2i32(i7 == 6))
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25396224
	i8 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+1692)) = i8
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+1596)) = 25397320
	db = c + 1620
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+1684)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+1688)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+1696)) = l5 + l6
	*(*int32)(unsafe.Add(a, uint32(c)+1700)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+1612)) = 137438953472
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+676))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+52))
	if 1073741824 <= uint32(ja) {
		goto ao
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	w = c + 648
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jf != 0 {
		goto ap
	}
	dg = bB + 40
	dh = bB + 24
aq:
	ji = *(*int32)(unsafe.Add(a, uint32(dh)))
	bC = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = int32(uint32(bC&256) >> 8)
	dj = int32(uint32(bC&32768) >> 15)
	dk = int32(uint32(bC&16384) >> 14)
	jj = m.G0
	k = jj - 224
	m.G0 = k
	dl = c + 1568
	s = l3 + 20
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jk == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	jo = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dm = jo
as:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if dm&7 == 3 {
		goto at
	}
	if dn == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	jA = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dt = jA
av:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if dt&6 == 2 {
		goto aw
	}
	if du == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	jK = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dv = jK
ay:
	if dv&7 == 4 {
		goto az
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jL == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	jP = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dw = jP
aB:
	if dw&7 == 5 {
		goto aC
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jQ == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	jU = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dx = jU
aE:
	if dx&7 == 1 {
		goto aF
	}
	dy = 1
aG:
	am = dy
g:
	I = am
h:
	jV = *(*int32)(unsafe.Add(a, uint32(w)+752))
	pU = *(*int64)(unsafe.Add(a, uint32(w+jV<<5+628)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+924))
	jW = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	if uint32(jW) <= 27 {
		goto aH
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bE = (0-bD)&7 + bD
	bF = bE + 28
	jY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if base.B2i32(uint32(jY) < uint32(bF))|base.B2i32(uint32(bF) < uint32(bD)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bF
	if bE != 0 {
		t = bE
		goto u
	}
t:
	m.StepsLeft = b - 1
	jZ = Fn2611(m, aH, 28)
	a = m.M
	b = m.StepsLeft
	bG = jZ
aI:
	if bG != 0 {
		t = bG
		goto u
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j0)+73)) = uint8(j1)
	R = 0
v:
	m.G0 = k + 224
	if R == 0 {
		cE = O
		goto p
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = c + 208
	pZ = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = l1
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = v
	ia = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = ia
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = c + 288
	eV = 16
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = eV
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = pZ
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+500)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = ad
	*(*uint8)(unsafe.Add(a, uint32(c)+540)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c + 508
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = ia
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = c + 1596
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = v
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eW = 1048580
	if mw&eW == eW {
		goto aJ
	}
	eX = O
aK:
	ib = 0
	*(*int64)(unsafe.Add(a, uint32(c)+620)) = ib
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 2
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+613)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(c)+612)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(c)+628)) = ib
	*(*uint8)(unsafe.Add(a, uint32(c)+644)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+636)) = -1
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(eY)
	*(*uint8)(unsafe.Add(a, uint32(c)+572)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = c + 648
	ic = *(*int64)(unsafe.Add(a, uint32(R)+4))
	id = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+628)) = int64(uint64(ic)>>32) | id
	*(*int64)(unsafe.Add(a, uint32(c)+620)) = ic&4294967295 | id
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if eZ == b2 {
		goto aL
	}
	x = 0
	e0 = c + 1992
	my = *(*int32)(unsafe.Add(a, uint32(d)+536))
	mz = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(mz)+16)))
	m.StepsLeft = b - 1
	mB = Fn3233(m, e0, l1, my+base.B2i32(mA == x), eZ)
	a = m.M
	b = m.StepsLeft
	if mB == x {
		z = x
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+548))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+144))
	if b3 == 0 {
		goto aM
	}
	mN = *(*int32)(unsafe.Add(a, uint32(u)+140))
	a1 = *(*int32)(unsafe.Add(a, uint32(mN+b3<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = b3 - 1
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+392)))
	if mO == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if e1 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
w:
	base.MemoryFill(m, a1, int32(0), int32(393))
	a2 = a1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = a2
	if a2 == 0 {
		z = x
		goto a
	}
	D = c + 180
	S = 0
	mP = m.G0
	n = mP - 304
	m.G0 = n
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e2)+96))))
	if mQ != 0 {
		goto aN
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)+20))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+444)))
	if mS == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	p1 = int64(*(*uint32)(unsafe.Add(a, uint32(ao)+4)))
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(ao)+8)))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+284)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+240)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+236)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+220)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+216)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+152)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+148)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+80)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e3
	ie = 4294967296
	*(*int64)(unsafe.Add(a, uint32(n)+296)) = p2 | ie
	*(*int64)(unsafe.Add(a, uint32(n)+288)) = p1 | ie
	b5 = n + 8
	m.StepsLeft = b - 1
	mT = Fn3122(m, b5)
	a = m.M
	b = m.StepsLeft
	if mT == y {
		T = S
		goto d
	}
	m.StepsLeft = b - 1
	mU = Fn3042(m, D, ao)
	a = m.M
	b = m.StepsLeft
	if mU == 0 {
		T = S
		goto d
	}
	m.StepsLeft = b - 1
	mV = Fn3123(m, b5)
	a = m.M
	b = m.StepsLeft
	if mV == 0 {
		T = S
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	b6 = 0
	m.StepsLeft = b - 1
	mX = Fn3021(m, D, mW-12, b6, b6)
	a = m.M
	b = m.StepsLeft
	if mX == b6 {
		T = S
		goto d
	}
	m.StepsLeft = b - 1
	mY = Fn3124(m, b5)
	a = m.M
	b = m.StepsLeft
	if mY == 0 {
		T = S
		goto d
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(e3)+64))
	if mZ == 0 {
		goto aQ
	}
aR:
	m3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+64))
	m.StepsLeft = b - 1
	m6 = Fn3041(m, m3, m5)
	a = m.M
	b = m.StepsLeft
	T = m6
d:
	m.StepsLeft = b - 1
	Fn3043(m, n+8)
	a = m.M
	b = m.StepsLeft
	e4 = T
aS:
	m.G0 = n + 304
	if e4 == 0 {
		z = x
		goto a
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if m7 == 0 {
		goto aT
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aE)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if e5 == 0 {
		goto aU
	}
	b7 = e5 - 1
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if uint32(b7) < uint32(e7) {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn10874(m, b7, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if bo != 0 {
		goto aW
	}
aX:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+376)))
	if pu == 0 {
		goto y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if hB == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
y:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if pv == 0 {
		goto z
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if hC == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, hC)
	a = m.M
	b = m.StepsLeft
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+292))
	if cJ == 0 {
		goto A
	}
	hD = 1
	pw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cJ))), base.Ui32(hD)))
	if pw != hD {
		goto A
	}
	m.StepsLeft = b - 1
	px = Fn2132(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, px)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	Fn3245(m, c+1992)
	a = m.M
	b = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if hE != 4 {
		goto aY
	}
aZ:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if hF != 0 {
		goto a0
	}
a1:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if hG != 16 {
		goto a2
	}
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if hH != 16 {
		goto a4
	}
a5:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if hI != 8 {
		goto a6
	}
a7:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if hJ != c+1900 {
		goto a8
	}
a9:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if hK != c+1868 {
		goto ba
	}
bb:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if hL != c+1824 {
		goto bc
	}
bd:
	hM = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if hM != 36 {
		goto be
	}
bf:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if hN != c+1780 {
		goto bg
	}
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cK == 0 {
		goto B
	}
	hO = 1
	py = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cK))), base.Ui32(hO)))
	if py != hO {
		goto B
	}
	m.StepsLeft = b - 1
	pz = Fn1119(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pz)
	a = m.M
	b = m.StepsLeft
B:
	cL = c + 1712
	m.StepsLeft = b - 1
	Fn2610(m, cL)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	if hP != 0 {
		goto bi
	}
bj:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if hQ != 0 {
		goto bk
	}
bl:
	hR = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	if hR != 0 {
		goto bm
	}
bn:
	p6 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p7
	pA = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	m.StepsLeft = b - 1
	Fn2614(m, pA, c)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	pB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if pB != 0 {
		goto C
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(pC) < 52428801 {
		goto C
	}
	pD = m.G0
	au = pD - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 0
	pE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if pE != 0 {
		goto D
	}
bo:
	pJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if pJ != 0 {
		goto bp
	}
bq:
	pO = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if pO != 0 {
		goto br
	}
bs:
	m.G0 = au + 16
C:
	m.G0 = c + 2272
	m.StepsLeft = b
	return cH
p:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25396128
	ho = *(*int32)(unsafe.Add(a, uint32(c)+1608))
	if db != ho {
		goto bt
	}
bu:
	E = c + 648
	*(*int32)(unsafe.Add(a, uint32(E))) = 25396200
	po = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(po)+80))
	pp = *(*int32)(unsafe.Add(a, uint32(hp)+840))
	*(*int32)(unsafe.Add(a, uint32(hp)+840)) = pp - 1
	hq = *(*int32)(unsafe.Add(a, uint32(E)+780))
	*(*int32)(unsafe.Add(a, uint32(E)+780)) = 0
	if hq != 0 {
		goto bv
	}
bw:
	hr = *(*int32)(unsafe.Add(a, uint32(E)+776))
	*(*int32)(unsafe.Add(a, uint32(E)+776)) = 0
	if hr != 0 {
		goto bx
	}
by:
	hs = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if hs != c+752 {
		goto bz
	}
bA:
	bn = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if bn != 0 {
		goto bB
	}
bC:
	cH = cE
	goto o
a:
	A = c + 180
	hf = *(*int32)(unsafe.Add(a, uint32(A)+372))
	if hf != 0 {
		goto bD
	}
bE:
	hg = *(*int32)(unsafe.Add(a, uint32(A)+316))
	if hg != c+508 {
		goto bF
	}
bG:
	hh = *(*int32)(unsafe.Add(a, uint32(A)+256))
	if hh != 4 {
		goto bH
	}
bI:
	hi = *(*int32)(unsafe.Add(a, uint32(A)+240))
	if hi != 4 {
		goto bJ
	}
bK:
	hj = *(*int32)(unsafe.Add(a, uint32(A)+224))
	if hj != 4 {
		goto bL
	}
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+208))
	if hk != 16 {
		goto bN
	}
bO:
	hl = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if hl != 16 {
		goto bP
	}
bQ:
	hm = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if hm != c+288 {
		goto bR
	}
bS:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if hn != c+208 {
		goto bT
	}
bU:
	cE = z
	goto p
E:
	m.StepsLeft = b - 1
	gJ = Fn1061(m, 296)
	a = m.M
	b = m.StepsLeft
	if gJ != 0 {
		goto bV
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l1)))
	pj = 1
	*(*uint8)(unsafe.Add(a, uint32(pi)+73)) = uint8(pj)
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hc
	hd = c + 20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hc
	if he != 0 {
		goto bW
	}
bX:
	z = x
	goto a
bY:
	gI = 0
	oQ = m.G0
	bg = oQ - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI
	m.StepsLeft = b - 1
	oR = Fn10873(m, 8584077, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oR
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gH = 0
	oO = m.G0
	bf = oO - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	m.StepsLeft = b - 1
	oP = Fn10873(m, 8584077, bf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oP
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	oM = m.G0
	be = oM - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(be))) = bu
	m.StepsLeft = b - 1
	oN = Fn10873(m, 8584077, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oN
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	oK = m.G0
	bd = oK - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bd))) = br
	m.StepsLeft = b - 1
	oL = Fn10873(m, 8584077, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oL
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	il = int32(*(*uint16)(unsafe.Add(a, uint32(ik+16))))
	cY = il
	goto ad
Y:
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	im = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	if im == 0 {
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(cP)+80))
	cX = in
	goto ac
aa:
	bu = bt - 1
	cS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(cS) <= uint32(bu) {
		goto bZ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ir+bu<<2)))))
	is = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	cU = is
	cV = cT
	goto ab
ae:
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	iw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = iw
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bw
	ix = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ix
	goto ah
ai:
	iD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(by))), base.Ui32(int32(1))))
	goto aj
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	iJ = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if uint32(iJ) <= uint32(c3) {
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c4)+88))
	c5 = iK + c3*36 + 4
	goto al
am:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(c8)
	if c8 == 0 {
		goto b0
	}
	pT = *(*int64)(unsafe.Add(a, uint32(al)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = pT
b1:
	m.StepsLeft = b - 1
	iP = Fn3229(m, c7, l1, c+1712, bz, al+8, c+648)
	a = m.M
	b = m.StepsLeft
	if iP == 0 {
		cH = O
		goto o
	}
	goto an
b0:
	iO = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = iO
	goto b1
ao:
	bA = 0
	jb = m.G0
	C = jb - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4294967296
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+760)))
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6544(m, je, C+4, bA, 312, C)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if dc != 0 {
		goto b2
	}
b3:
	m.G0 = C + 32
	cE = O
	goto p
b2:
	m.StepsLeft = b - 1
	Fn1062(m, dc)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	jh = *(*int32)(unsafe.Add(a, uint32(de)+88))
	df = jh + dd*36
	dg = df
	dh = df + 12
	goto aq
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	jg = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if uint32(dd) < uint32(jg) {
		goto b4
	}
	goto c
ar:
	jl = *(*int32)(unsafe.Add(a, uint32(s)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(jm+16))))
	dm = jn
	goto as
b5:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if dn == 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	js = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	do = js
b7:
	if do&32 == 0 {
		goto b8
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jt != 0 {
		goto b9
	}
	ds = dp + 40
ca:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+2)))
	if jw&8 != 0 {
		I = 7
		goto h
	}
b8:
	I = 6
	goto h
b6:
	jp = *(*int32)(unsafe.Add(a, uint32(s)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jq+16))))
	do = jr
	goto b7
b9:
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(dp)))
	ju = *(*int32)(unsafe.Add(a, uint32(dr)+84))
	if uint32(ju) <= uint32(dq) {
		goto b5
	}
	jv = *(*int32)(unsafe.Add(a, uint32(dr)+88))
	ds = jv + dq*36
	goto ca
au:
	jx = *(*int32)(unsafe.Add(a, uint32(s)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(jy+16))))
	dt = jz
	goto av
aw:
	aG = 3
	if du == 0 {
		am = aG
		goto g
	}
	m.StepsLeft = b - 1
	jB = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	if jB&32 == 0 {
		am = aG
		goto g
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jC == 0 {
		am = aG
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+84))
	if uint32(jD) < uint32(jG) {
		am = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	jH = *(*int32)(unsafe.Add(a, uint32(s)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+8))
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(jI+16))))
	dv = jJ
	goto ay
az:
	I = 8
	goto h
aA:
	jM = *(*int32)(unsafe.Add(a, uint32(s)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(jN+16))))
	dw = jO
	goto aB
aC:
	I = 9
	goto h
aD:
	jR = *(*int32)(unsafe.Add(a, uint32(s)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(jS+16))))
	dx = jT
	goto aE
aF:
	dy = 2
	goto aG
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	mt = m.G0
	aY = mt - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(aY))) = bZ
	m.StepsLeft = b - 1
	mu = Fn10873(m, 8584077, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mu
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	mr = m.G0
	aX = mr - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(aX))) = bW
	m.StepsLeft = b - 1
	ms = Fn10873(m, 8584077, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ms
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	mp = m.G0
	aW = mp - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO
	m.StepsLeft = b - 1
	mq = Fn10873(m, 8584077, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mq
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	mn = m.G0
	aV = mn - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN
	m.StepsLeft = b - 1
	mo = Fn10873(m, 8584077, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mo
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	ml = m.G0
	aU = ml - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aU))) = bK
	m.StepsLeft = b - 1
	mm = Fn10873(m, 8584077, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mm
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	mj = m.G0
	aT = mj - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(aT))) = bH
	m.StepsLeft = b - 1
	mk = Fn10873(m, 8584077, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mk
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j2 = 1047
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(j2)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	j4 = j3 & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(j4)
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(I)
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dz
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = pU
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = t
	j5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+496))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if j7 == dz {
		goto ch
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if dA == 0 {
		goto ci
	}
	bH = dA - 1
	dC = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if uint32(dC) <= uint32(bH) {
		goto cg
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	dD = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	kd = *(*int32)(unsafe.Add(a, uint32(W)+68))
	h7 = *(*int64)(unsafe.Add(a, uint32(kd+bH<<3)))
	bJ = base.I32_wrap_i64(h7)
	if uint32(dD) <= uint32(bJ) {
		goto e
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bI)+80))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+bJ*20)+18)))
	if kf&4 == 0 {
		goto cj
	}
	dG = dD
	dH = bI
ck:
	dI = base.I32_wrap_i64(int64(uint64(h7) >> 32))
	if uint32(dG) <= uint32(dI) {
		goto e
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dH)+80))
	dJ = ki + dI*20
cl:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(dJ)+16)))
	dK = kj
cm:
	m.StepsLeft = b - 1
	g = Fn2631(m, w, t, j6, dK, ji, di, dj, dk)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto cn
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(X)+500))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kk
	pV = *(*int64)(unsafe.Add(a, uint32(X)+504))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(X)+512))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(X)+520))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = pX
	Q = X + 304
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	if dL&7 == 1 {
		goto co
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	dR = 2
	dS = dL & 6
	if dS == 4 {
		goto cp
	}
	dT = 0
cq:
	if dS == 2 {
		goto cr
	}
	dU = dT
cs:
	dV = kr&-4 | dU
	bL = dV | 1
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(bL)
	if I == 7 {
		goto ct
	}
	ku = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ku)
	if I != 4 {
		aJ = bL
		goto q
	}
	dX = bL & 65527
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dX)
	kv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kv | 1048576
	aJ = dX
q:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+99)))
	dY = aJ&-17 | kw<<4&16
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dY)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+98)))
	ky = dY&65503 | kx<<5&32
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(ky)
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dZ&2097152 == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)+528))
	d0 = 2
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = int32(uint32(bM)>>31) | int32(uint32(bM)>>29)&d0 | bM<<(uint(d0)%32)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if kz&1 == 0 {
		goto i
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if kA&2 == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+100))
	if uint32(d2) <= uint32(bN) {
		goto ce
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d1)+96))
	*(*int32)(unsafe.Add(a, uint32(kB+bN*36))) = dZ
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if kC&2 == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+100))
	if uint32(d4) <= uint32(bO) {
		goto cd
	}
	kD = *(*int32)(unsafe.Add(a, uint32(d3)+96))
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	d6 = base.I32_rotr(d5&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(kD+bO*36)+28)) = d6<<5&1073741824 | d6<<7 | int32(uint32(d5)>>2)
i:
	*(*uint8)(unsafe.Add(a, uint32(k)+203)) = uint8(di)
	r = 0
	e = k + 28
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = c + 664
	aK = c + 1596
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	kE = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = kE
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(r)
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = kH
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = k + 203
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = k + 160
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)+440))
	*(*int32)(unsafe.Add(a, uint32(Z)+440)) = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = r
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = d7
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	if kI&4 != 0 {
		goto cu
	}
cv:
	aL = m.G0
	aa = aL + -64
	m.G0 = aa
	kT = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if kT == -1 {
		goto cw
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if kV&4 != 0 {
		goto cx
	}
cy:
	lg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	m.StepsLeft = b - 1
	en = Fn3154(m, lg+280, bU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = en
	J = base.B2i32(en != 0)
b:
	m.G0 = aa - -64
	if J == 0 {
		ac = r
		goto f
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if lh == 0 {
		goto cz
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if eo == 0 {
		goto cA
	}
	bW = eo - 1
	eq = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if uint32(eq) <= uint32(bW) {
		goto cc
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	er = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	ln = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	h8 = *(*int64)(unsafe.Add(a, uint32(ln+bW<<3)))
	bY = base.I32_wrap_i64(h8)
	if uint32(er) <= uint32(bY) {
		goto e
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bX)+80))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(lo+bY*20)+18)))
	if lp&4 == 0 {
		goto cB
	}
	eu = er
	ev = bX
cC:
	ew = base.I32_wrap_i64(int64(uint64(h8) >> 32))
	if uint32(eu) <= uint32(ew) {
		goto e
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ev)+80))
	ex = ls + ew*20
cD:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+16)))
	ey = lt
cE:
	q = aK - 948
	lu = *(*int32)(unsafe.Add(a, uint32(q)+756))
	if lu != 0 {
		goto cF
	}
	ez = 0
	m.StepsLeft = b - 1
	lw = Fn3324(m, aK, k+208, base.B2i32(dk == ez)&base.B2i32(ey&7 == 1))
	a = m.M
	b = m.StepsLeft
	if lw == ez {
		ac = r
		goto f
	}
	lx = *(*int32)(unsafe.Add(a, uint32(q)+756))
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(q)+756)) = lx + eA
	ly = *(*int32)(unsafe.Add(a, uint32(q)+752))
	eB = (ly - eA) & 3
	*(*int32)(unsafe.Add(a, uint32(q)+752)) = eB
	eC = eB
cG:
	pY = *(*int64)(unsafe.Add(a, uint32(q+(eC<<5+32)&96+628)))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = pY
	eD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eD&1048576 != 0 {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(k)+208)) = 0
	eL = 0
	m.StepsLeft = b - 1
	lF = Fn2716(m, w, eL, dj, k+204, I, k+208)
	a = m.M
	b = m.StepsLeft
	if lF == eL {
		ac = r
		goto f
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	eM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)+96))))
	if lG != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+220)) = dl
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = eM + 212
	*(*int32)(unsafe.Add(a, uint32(k)+212)) = eM + 240
	m.StepsLeft = b - 1
	lI = Fn3105(m, k+208, k+12)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if lI != 0 {
		goto cK
	}
	eN = 0
cL:
	ac = eN
f:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if eO != k+160 {
		goto cM
	}
cN:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if eP != 0 {
		goto cO
	}
cP:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if eQ != 0 {
		goto cQ
	}
cR:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if lQ != 0 {
		goto cS
	}
cT:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if lZ != 0 {
		goto cU
	}
cV:
	mh = *(*int32)(unsafe.Add(a, uint32(e)))
	mi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mi
	R = ac
	goto v
aH:
	m.StepsLeft = b - 1
	jX = Fn2612(m, aH, 28)
	a = m.M
	b = m.StepsLeft
	bG = jX
	goto aI
ch:
	j8 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(j9+16))))
	dK = ka
	goto cm
ci:
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	kb = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if kb == 0 {
		goto e
	}
	kc = *(*int32)(unsafe.Add(a, uint32(dB)+80))
	dJ = kc
	goto cl
cj:
	bK = bJ - 1
	dE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dE) <= uint32(bK) {
		goto cf
	}
	kg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kg+bK<<2)))))
	kh = *(*int32)(unsafe.Add(a, uint32(dF)+76))
	dG = kh
	dH = dF
	goto ck
cn:
	R = 0
	goto v
co:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+94)))
	km = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	dM = kl | km&-2
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dM)
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+95)))
	dN = 2
	dO = dM&-3 | kn<<1&dN
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dO)
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+96)))
	dP = dO&-5 | ko<<(uint(dN)%32)&4
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dP)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+97)))
	dQ = dP&-9 | kp<<3&8
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dQ)
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+93)))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(kq)
	aJ = dQ
	goto q
cp:
	dT = dR
	goto cq
cr:
	dU = dR
	goto cs
ct:
	ks = 3
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ks)
	dW = dV | 5
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dW)
	kt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kt | 524288
	aJ = dW
	goto q
cW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+68)))
	if kJ&6656 != 512 {
		goto F
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bP)+60))
	if kK == 0 {
		goto F
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if kL != 0 {
		goto cX
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bQ + 20
	kM = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kM
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = k + 52
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bR
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = kO
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+444))
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+444)) = d8 + d9
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = d8
F:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if kP != 0 {
		goto cW
	}
	bS = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bS + 20
	kQ = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = kQ
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = k + 88
	kR = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = kS
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+444))
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+444)) = ea + eb
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ea
	goto cv
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	kU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, kU, 133, aa)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
cx:
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+68)))
	if kW&6656 != 512 {
		goto G
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	if kX == 0 {
		goto G
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if kY == 0 {
		goto j
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if kZ == -1 {
		goto cY
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	ec = Fn2640(m, k1, bU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ec
	if ec == 0 {
		goto cZ
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if k2 == 0 {
		goto j
	}
	ed = 0
	ee = aL + -28
	ef = k + 52
	eg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(eg)+60))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+68)))
	if k4&6144 != 0 {
		goto c0
	}
	eh = k3
c1:
	m.StepsLeft = b - 1
	Fn2725(m, ee, ef, eh)
	a = m.M
	b = m.StepsLeft
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if k5 == 0 {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(ei)+60))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+68)))
	if k7&6144 != 0 {
		goto c2
	}
	ej = k6
c3:
	ek = 0
	m.StepsLeft = b - 1
	k8 = Fn2726(m, ef, e, ee, ej, 5, -1, ek)
	a = m.M
	b = m.StepsLeft
	if k8 == ek {
		J = ed
		goto b
	}
G:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if k9 == 0 {
		goto j
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if la == -1 {
		goto c4
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+68))
	ld = *(*int32)(unsafe.Add(a, uint32(e)+8))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	m.StepsLeft = b - 1
	el = Fn2640(m, lc, le)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = el
	bV = 0
	if el == bV {
		J = bV
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(e)+100))
	m.StepsLeft = b - 1
	em = Fn3154(m, lf+280, bU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = em
	if em == 0 {
		J = bV
		goto b
	}
	goto cy
cY:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, k0, 133, aL+-48)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
cZ:
	J = 0
	goto b
c0:
	eh = ed
	goto c1
c2:
	ej = 0
	goto c3
c4:
	lb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, lb, 133, aL+-32)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
cz:
	li = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(lj+16))))
	ey = lk
	goto cE
cA:
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	ll = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if ll == 0 {
		goto e
	}
	lm = *(*int32)(unsafe.Add(a, uint32(ep)+80))
	ex = lm
	goto cD
cB:
	bZ = bY - 1
	es = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(es) <= uint32(bZ) {
		goto cb
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	et = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lq+bZ<<2)))))
	lr = *(*int32)(unsafe.Add(a, uint32(et)+76))
	eu = lr
	ev = et
	goto cC
cF:
	lv = *(*int32)(unsafe.Add(a, uint32(q)+752))
	eC = lv
	goto cG
cH:
	h9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(q)+756))
	if eE != 0 {
		goto c5
	}
	eH = k + 208
	eI = 0
	m.StepsLeft = b - 1
	lA = Fn3324(m, aK, eH, eI)
	a = m.M
	b = m.StepsLeft
	if lA == eI {
		goto H
	}
	eJ = eH
c6:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if lB == 53 {
		goto H
	}
	lC = *(*int32)(unsafe.Add(a, uint32(q)+756))
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(q)+756)) = lC + eK
	lD = *(*int32)(unsafe.Add(a, uint32(q)+752))
	*(*int32)(unsafe.Add(a, uint32(q)+752)) = (lD - eK) & 3
H:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h9
	*(*int64)(unsafe.Add(a, uint32(k))) = h9
	m.StepsLeft = b - 1
	lE = Fn2765(m, w, k, int32(uint32(eD)>>19)&1, t, g)
	a = m.M
	b = m.StepsLeft
	if lE != 0 {
		goto cI
	}
	ac = r
	goto f
c5:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(q)+756)) = eE - eF
	lz = *(*int32)(unsafe.Add(a, uint32(q)+752))
	eG = (lz + eF) & 3
	*(*int32)(unsafe.Add(a, uint32(q)+752)) = eG
	eJ = q + eG<<5 + 624
	goto c6
cJ:
	lH = 1
	*(*uint8)(unsafe.Add(a, uint32(b0)+76)) = uint8(lH)
	ac = r
	goto f
cK:
	eN = lJ
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
	goto cN
cO:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+108))
	lK = *(*int32)(unsafe.Add(a, uint32(aN)+420))
	lL = *(*int32)(unsafe.Add(a, uint32(aN)+424))
	*(*int32)(unsafe.Add(a, uint32(lK+lL<<2))) = eP
	lM = *(*int32)(unsafe.Add(a, uint32(aN)+424))
	*(*int32)(unsafe.Add(a, uint32(aN)+424)) = lM + 1
	goto cP
cQ:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	lN = *(*int32)(unsafe.Add(a, uint32(aO)+420))
	lO = *(*int32)(unsafe.Add(a, uint32(aO)+424))
	*(*int32)(unsafe.Add(a, uint32(lN+lO<<2))) = eQ
	lP = *(*int32)(unsafe.Add(a, uint32(aO)+424))
	*(*int32)(unsafe.Add(a, uint32(aO)+424)) = lP + 1
	goto cR
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if eR != 0 {
		goto c7
	}
c8:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if eS != 0 {
		goto c9
	}
da:
	lX = *(*int32)(unsafe.Add(a, uint32(e)+60))
	lY = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lY
	goto cT
c7:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	lR = *(*int32)(unsafe.Add(a, uint32(aP)+700))
	lS = *(*int32)(unsafe.Add(a, uint32(aP)+704))
	*(*int32)(unsafe.Add(a, uint32(lR+lS<<2))) = eR
	lT = *(*int32)(unsafe.Add(a, uint32(aP)+704))
	*(*int32)(unsafe.Add(a, uint32(aP)+704)) = lT + 1
	goto c8
c9:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	lU = *(*int32)(unsafe.Add(a, uint32(aQ)+140))
	lV = *(*int32)(unsafe.Add(a, uint32(aQ)+144))
	*(*int32)(unsafe.Add(a, uint32(lU+lV<<2))) = eS
	lW = *(*int32)(unsafe.Add(a, uint32(aQ)+144))
	*(*int32)(unsafe.Add(a, uint32(aQ)+144)) = lW + 1
	goto da
cU:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eT != 0 {
		goto db
	}
dc:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if eU != 0 {
		goto dd
	}
de:
	mf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mg
	goto cV
db:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	l9 = *(*int32)(unsafe.Add(a, uint32(aR)+700))
	ma = *(*int32)(unsafe.Add(a, uint32(aR)+704))
	*(*int32)(unsafe.Add(a, uint32(l9+ma<<2))) = eT
	mb = *(*int32)(unsafe.Add(a, uint32(aR)+704))
	*(*int32)(unsafe.Add(a, uint32(aR)+704)) = mb + 1
	goto dc
dd:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	mc = *(*int32)(unsafe.Add(a, uint32(aS)+140))
	md = *(*int32)(unsafe.Add(a, uint32(aS)+144))
	*(*int32)(unsafe.Add(a, uint32(mc+md<<2))) = eU
	me = *(*int32)(unsafe.Add(a, uint32(aS)+144))
	*(*int32)(unsafe.Add(a, uint32(aS)+144)) = me + 1
	goto de
aJ:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+68)))
	eX = base.B2i32(mx&7 == 3)
	goto aK
aM:
	mD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b4 = mD + 1
	mE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(mE) < uint32(b4) {
		goto df
	}
dg:
	mG = *(*int32)(unsafe.Add(a, uint32(u)+148))
	if uint32(mG) < uint32(b4) {
		goto dh
	}
di:
	m.StepsLeft = b - 1
	a0 = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		base.MemoryFill(m, a0, int32(0), int32(400))
		mJ = *(*int32)(unsafe.Add(a, uint32(u)))
		mK = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(mJ+mK<<2))) = a0
		mL = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(u)+4)) = mL + 1
		a2 = a0
		goto x
	}
I:
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(mC)+73)) = uint8(mM)
	a2 = 0
	goto x
df:
	m.StepsLeft = b - 1
	mF = Fn2953(m, u, 1)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		goto I
	}
	goto dg
dh:
	mH = *(*int32)(unsafe.Add(a, uint32(u)+144))
	m.StepsLeft = b - 1
	mI = Fn2953(m, u+140, b4-mH)
	a = m.M
	b = m.StepsLeft
	if mI == 0 {
		goto I
	}
	goto di
aN:
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+76)) = uint8(mR)
	e4 = S
	goto aS
aO:
	p0 = int64(*(*uint32)(unsafe.Add(a, uint32(ao)+4)))
	*(*int64)(unsafe.Add(a, uint32(D)+440)) = p0 | 4294967296
	goto aP
aQ:
	m0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(D)+400))
	m.StepsLeft = b - 1
	m2 = Fn3132(m, m0, m1+240, R)
	a = m.M
	b = m.StepsLeft
	if m2 == 0 {
		T = S
		goto d
	}
	goto aR
r:
	if l7 != 0 {
		goto dj
	}
	if l8 == 0 {
		goto dk
	}
	goto E
J:
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ns != 0 {
		goto dl
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fl)+40))
	if fo&52224 == 0 {
		fq = fo
		goto K
	}
	cb = 0
L:
	if fk|base.B2i32(cb == 0) != 0 {
		goto r
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if nv == 0 {
		goto bY
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+64))
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(fr)+18)))
	nx = nw | 2
	*(*uint16)(unsafe.Add(a, uint32(fr)+18)) = uint16(nx)
	goto r
aT:
	m8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+48))
	fk = base.B2i32(m9 != 0)
	goto J
M:
	ni = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if ni != 0 {
		goto dm
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	no = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if uint32(np) <= uint32(fi) {
		goto c
	}
	nq = *(*int32)(unsafe.Add(a, uint32(fj)+88))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq+fi*36)+2)))
	fk = int32(uint32(nr&32) >> 5)
	goto J
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	na = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if na == 0 {
		goto s
	}
	nb = *(*int32)(unsafe.Add(a, uint32(e6)+80))
	fe = nb
	goto M
dn:
	m.StepsLeft = b - 1
	Fn10874(m, ca, e9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)+76))
	nc = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ig = *(*int64)(unsafe.Add(a, uint32(nc+b7<<3)))
	b9 = base.I32_wrap_i64(ig)
	if uint32(e8) <= uint32(b9) {
		goto s
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b8)+80))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(nd+b9*20)+18)))
	if ne&4 == 0 {
		goto do
	}
	fb = b8
	fc = e8
dp:
	fd = base.I32_wrap_i64(int64(uint64(ig) >> 32))
	if uint32(fc) <= uint32(fd) {
		goto s
	}
	nh = *(*int32)(unsafe.Add(a, uint32(fb)+80))
	fe = nh + fd*20
	goto M
do:
	ca = b9 - 1
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(e9) <= uint32(ca) {
		goto dn
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nf+ca<<2)))))
	ng = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	fb = fa
	fc = ng
	goto dp
dm:
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if nj != 0 {
		goto dq
	}
	nl = *(*int32)(unsafe.Add(a, uint32(ff)+40))
	if nl&52224 == 0 {
		goto N
	}
O:
	goto r
N:
	goto O
dr:
	nm = *(*int32)(unsafe.Add(a, uint32(fh)+88))
	nn = *(*int32)(unsafe.Add(a, uint32(nm+fg*36)))
	if nn&52224 == 0 {
		goto N
	}
	goto O
dq:
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)))
	nk = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if uint32(fg) < uint32(nk) {
		goto dr
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cb = base.B2i32(fq&8192 == 0)
	goto L
ds:
	nu = *(*int32)(unsafe.Add(a, uint32(fn)+88))
	fp = *(*int32)(unsafe.Add(a, uint32(nu+fm*36)))
	if fp&52224 == 0 {
		fq = fp
		goto K
	}
	cb = 0
	goto L
dl:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)))
	nt = *(*int32)(unsafe.Add(a, uint32(fn)+84))
	if uint32(fm) < uint32(nt) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	gF = c + 20
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	if gG != 0 {
		goto du
	}
dv:
	z = x
	goto a
dw:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gC
	gD = c + 20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gC
	if gE != 0 {
		goto dx
	}
dy:
	z = x
	goto a
P:
	z = 1
	goto a
dk:
	h = c + 20
	gs = 0
	cu = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+5)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = gs
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = aC
	os = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = os
	m.StepsLeft = b - 1
	Fn2609(m, c+40, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = cu
	if cu != 0 {
		goto dz
	}
dA:
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 0
	L = 17179869184
	*(*int64)(unsafe.Add(a, uint32(h)+140)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+132)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+124)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(h)+116)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+108)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+100)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+92)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+84)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	m.StepsLeft = b - 1
	Fn3234(m, h, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G0
	p = cv + -64
	m.G0 = p
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ou != 0 {
		goto dB
	}
dC:
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cv + -52
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = aD
	gt = 25396552
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gt
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+44)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = oz
	m.StepsLeft = b - 1
	oA = Fn3236(m, l0, l3, h, cv+-44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gt
	oB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	oC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oC
	gu = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if gu != 0 {
		goto dD
	}
dE:
	gv = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if gv != 0 {
		goto dF
	}
dG:
	m.G0 = p - -64
	cw = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if cw == 0 {
		goto Q
	}
	gw = 1
	oD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cw))), base.Ui32(gw)))
	if oD != gw {
		goto Q
	}
	m.StepsLeft = b - 1
	oE = Fn2132(m, cw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oE)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	Fn3245(m, c+168)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if cx == 0 {
		goto R
	}
	gx = 1
	oF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cx))), base.Ui32(gx)))
	if oF != gx {
		goto R
	}
	m.StepsLeft = b - 1
	oG = Fn1119(m, cx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oG)
	a = m.M
	b = m.StepsLeft
R:
	cy = c + 40
	m.StepsLeft = b - 1
	Fn2610(m, cy)
	a = m.M
	b = m.StepsLeft
	gy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 0
	if gy != 0 {
		goto dH
	}
dI:
	gz = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	if gz != 0 {
		goto dJ
	}
dK:
	gA = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	if gA != 0 {
		goto dL
	}
dM:
	gB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	if gB != 0 {
		goto dN
	}
dO:
	if oA == 0 {
		z = x
		goto a
	}
	goto P
k:
	if l8 != 0 {
		goto E
	}
	fS = 296
	m.StepsLeft = b - 1
	fT = Fn1061(m, fS)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		goto dP
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fU = 0
	m.StepsLeft = b - 1
	nT = Fn5610(m, nS, fU, fS, fU, l0)
	a = m.M
	b = m.StepsLeft
	cn = nT
dQ:
	if cn == 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	nU = Fn2969(m, cn, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nU
	fV = 156
	m.StepsLeft = b - 1
	fW = Fn1061(m, fV)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		goto dR
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fX = 0
	m.StepsLeft = b - 1
	nW = Fn5610(m, nV, fX, fV, fX, l0)
	a = m.M
	b = m.StepsLeft
	i = nW
dS:
	if i == 0 {
		goto dt
	}
	fY = 20
	fZ = c + fY
	a8 = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+5)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = a8
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = aj
	nX = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = nX
	m.StepsLeft = b - 1
	Fn2609(m, i+fY, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = a8
	K = 4
	*(*int64)(unsafe.Add(a, uint32(i)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = 8
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = aj
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = a8
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f0
	if f1 != 0 {
		goto dT
	}
	f2 = f0
dU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	m.StepsLeft = b - 1
	Fn3234(m, i, f2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = i
	n0 = 0
	n1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	f3 = c + 176
	n2 = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if n2 == n0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	f4 = -2
	af = *(*int32)(unsafe.Add(a, uint32(f3)))
	co = *(*int32)(unsafe.Add(a, uint32(af)+16))
	f5 = co * -1640531527
	if uint32(f5) <= 1 {
		goto dV
	}
	a9 = f5 & f4
dW:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	ba = int32(uint32(a9) >> (uint(f6) % 32))
	cp = *(*int32)(unsafe.Add(a, uint32(as+ba<<2)))
	if cp == 0 {
		goto l
	}
	f7 = 32 - f6
	if as != 0 {
		goto dX
	}
	f8 = 0
dY:
	cq = as + f8<<2
	if a9 == cp&-2 {
		goto dZ
	}
d0:
	f9 = -1
	ga = int32(int64(f9<<(uint(f7)%32)) ^ int64(f9))
	gb = ga & (ba + 1)
	gc = *(*int32)(unsafe.Add(a, uint32(as+gb<<2)))
	if gc == 0 {
		goto l
	}
	bb = gb
	cr = gc
	cs = 2
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == cr&-2 {
		goto d2
	}
d3:
	gd = (bb + cs) & ga
	ge = *(*int32)(unsafe.Add(a, uint32(as+gd<<2)))
	if ge != 0 {
		bb = gd
		cr = ge
		cs = cs + 1
		goto d1
	}
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	ny = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny)+18)))
	if nz != 1 {
		goto k
	}
	a3 = c + 20
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if nA != 0 {
		goto d4
	}
	a4 = fs + 16
d5:
	p3 = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = p5
	nD = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if nD == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	fv = -2
	nE = *(*int32)(unsafe.Add(a, uint32(a3)))
	fw = 1
	cc = nE + fw
	fx = cc * -1640531527
	if uint32(fx) <= uint32(fw) {
		goto d6
	}
	a5 = fx & fv
d7:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	a6 = int32(uint32(a5) >> (uint(fy) % 32))
	cd = *(*int32)(unsafe.Add(a, uint32(ap+a6<<2)))
	if cd == 0 {
		goto m
	}
	fz = 32 - fy
	if ap != 0 {
		goto d8
	}
	fA = 0
d9:
	ce = ap + fA<<2
	if a5 == cd&-2 {
		goto ea
	}
eb:
	fB = -1
	fC = int32(int64(fB<<(uint(fz)%32)) ^ int64(fB))
	fD = fC & (a6 + 1)
	fE = *(*int32)(unsafe.Add(a, uint32(ap+fD<<2)))
	if fE == 0 {
		goto m
	}
	cf = 2
	a7 = fD
	cg = fE
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == cg&-2 {
		goto ed
	}
ee:
	fF = (cf + a7) & fC
	fG = *(*int32)(unsafe.Add(a, uint32(ap+fF<<2)))
	if fG != 0 {
		cf = cf + 1
		a7 = fF
		cg = fG
		goto ec
	}
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(fs)))
	nB = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if uint32(nB) <= uint32(ft) {
		goto ef
	}
	nC = *(*int32)(unsafe.Add(a, uint32(fu)+88))
	a4 = nC + ft*36 + 4
	goto d5
eg:
	if fK == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(fK)+148))
	if ci&3 != 0 {
		goto eh
	}
	fL = ci
ei:
	aq = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(aq)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(aq+32))))
	fM = int32(uint32(nL)>>4) & 3
	if fM != 0 {
		goto ej
	}
	fN = aq
ek:
	cj = *(*int32)(unsafe.Add(a, uint32(fN)))
	nM = *(*int32)(unsafe.Add(a, uint32(e0)))
	ar = *(*int32)(unsafe.Add(a, uint32(nM)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(ar)))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ar+32))))
	fO = int32(uint32(nO)>>4) & 3
	if fO != 0 {
		goto el
	}
	fP = ar
em:
	nP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if cj == nP {
		goto en
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8589160
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	a5 = fv
	goto d7
d8:
	fA = int32(1) << (uint(fz) % 32)
	goto d9
S:
	if uint32(fI) <= 1 {
		goto m
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ce+fH<<3)+4))
	ch = nH - 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(ch) < uint32(fJ) {
		goto eo
	}
	m.StepsLeft = b - 1
	Fn10874(m, ch, fJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	nF = *(*int32)(unsafe.Add(a, uint32(ce+a6<<3)))
	if nF == cc {
		fH = a6
		fI = cd
		goto S
	}
	goto eb
ed:
	nG = *(*int32)(unsafe.Add(a, uint32(ce+a7<<3)))
	if nG == cc {
		fH = a7
		fI = cg
		goto S
	}
	goto ee
eo:
	nI = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nI+ch<<2)))))
	goto eg
ep:
	ck = aq
	cl = ar
	fQ = cj
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if nQ == nR {
		goto er
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8589074
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	nJ = *(*int32)(unsafe.Add(a, uint32(ci&-4)))
	fL = nJ
	goto ei
ej:
	fN = nK + aq - fM<<2
	goto ek
el:
	fP = nN + ar - fO<<2
	goto em
en:
	if cj == 0 {
		goto k
	}
	goto ep
er:
	cm = 1
	fR = fQ - cm
	if fR != 0 {
		ck = ck + cm
		cl = cl + cm
		fQ = fR
		goto eq
	}
	goto k
dP:
	cn = fT
	goto dQ
dR:
	i = fW
	goto dS
dT:
	m.StepsLeft = b - 1
	nY = Fn2131(m, f1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, nY)
	a = m.M
	b = m.StepsLeft
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f2 = nZ
	goto dU
es:
	ct = m.G0
	o = ct + -64
	m.G0 = o
	of = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if of != 0 {
		goto et
	}
eu:
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ct + -52
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = aB
	gl = 25396552
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+44)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ok
	m.StepsLeft = b - 1
	ol = Fn3236(m, l0, l3, gk, ct+-44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gl
	om = *(*int32)(unsafe.Add(a, uint32(o)+12))
	on = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(om))) = on
	gm = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if gm != 0 {
		goto ev
	}
ew:
	gn = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if gn != 0 {
		goto ex
	}
ey:
	m.G0 = o - -64
	bc = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bc != 0 {
		goto ez
	}
eA:
	gq = c + 20
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	if gr != 0 {
		goto eB
	}
eC:
	if ol != 0 {
		goto P
	}
	z = x
	goto a
dV:
	a9 = f4
	goto dW
dX:
	f8 = int32(1) << (uint(f7) % 32)
	goto dY
T:
	if uint32(gg) <= 1 {
		goto l
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cq+gf<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	ag = n5 - 1
	gh = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(ag) < uint32(gh) {
		goto eD
	}
	m.StepsLeft = b - 1
	Fn10874(m, ag, gh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	n3 = *(*int32)(unsafe.Add(a, uint32(cq+ba<<3)))
	if n3 == co {
		gf = ba
		gg = cp
		goto T
	}
	goto d0
d2:
	n4 = *(*int32)(unsafe.Add(a, uint32(cq+bb<<3)))
	if n4 == co {
		gf = bb
		gg = cr
		goto T
	}
	goto d3
eE:
	m.StepsLeft = b - 1
	Fn10874(m, ag, gj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	n6 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	n7 = 0
	n8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n6+ag<<2))), base.Ui32(n7), base.Ui32(af)))
	if n8 != 0 {
		goto eG
	}
	gk = af
eH:
	goto es
eG:
	n9 = 0
	oa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	if oa == n9 {
		goto eF
	}
	gi = 1
	ob = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(gi)))
	if ob == gi {
		goto eI
	}
eJ:
	gj = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(gj) <= uint32(ag) {
		goto eE
	}
	od = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	oe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(od+ag<<2)))))
	gk = oe
	goto eH
eI:
	m.StepsLeft = b - 1
	oc = Fn2964(m, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oc)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
et:
	og = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	oh = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+84))
	if uint32(oj) <= uint32(og) {
		goto eK
	}
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn1062(m, gm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn1062(m, gn)
	a = m.M
	b = m.StepsLeft
	goto ey
ez:
	oo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	if oo != 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	goto eA
eL:
	gp = 1
	op = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bc))), base.Ui32(gp)))
	if op == gp {
		goto eN
	}
eO:
	goto eM
eN:
	m.StepsLeft = b - 1
	oq = Fn2964(m, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oq)
	a = m.M
	b = m.StepsLeft
	goto eO
eB:
	m.StepsLeft = b - 1
	or = Fn2131(m, gr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, or)
	a = m.M
	b = m.StepsLeft
	goto eC
dz:
	ot = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cu))), base.Ui32(int32(1))))
	goto dA
eP:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	ov = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ow = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+84))
	if uint32(oy) <= uint32(ov) {
		goto eP
	}
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1062(m, gv)
	a = m.M
	b = m.StepsLeft
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn2133(m, gy)
	a = m.M
	b = m.StepsLeft
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn2133(m, gz)
	a = m.M
	b = m.StepsLeft
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn2133(m, gA)
	a = m.M
	b = m.StepsLeft
	goto dM
dN:
	m.StepsLeft = b - 1
	oH = Fn2131(m, gB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oH)
	a = m.M
	b = m.StepsLeft
	goto dO
dx:
	m.StepsLeft = b - 1
	oI = Fn2131(m, gE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oI)
	a = m.M
	b = m.StepsLeft
	goto dy
du:
	m.StepsLeft = b - 1
	oJ = Fn2131(m, gG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oJ)
	a = m.M
	b = m.StepsLeft
	goto dv
bV:
	m.StepsLeft = b - 1
	oS = Fn2969(m, gJ, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oS
	m.StepsLeft = b - 1
	j = Fn1061(m, 156)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto eQ
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l1)))
	pg = 1
	*(*uint8)(unsafe.Add(a, uint32(pf)+73)) = uint8(pg)
	ha = c + 20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	if hb != 0 {
		goto eR
	}
eS:
	z = x
	goto a
eQ:
	gK = 20
	gL = c + gK
	bh = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+5)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = bh
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ak
	oT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = oT
	m.StepsLeft = b - 1
	Fn2609(m, j+gK, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+152)) = bh
	N = 4
	*(*int64)(unsafe.Add(a, uint32(j)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+128)) = 8
	*(*int64)(unsafe.Add(a, uint32(j)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = ak
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bh
	gN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = gM
	if gN != 0 {
		goto eT
	}
	gO = gM
eU:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	m.StepsLeft = b - 1
	Fn3234(m, j, gO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = j
	oW = 0
	oX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(int32(1))))
	gP = c + 176
	oY = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if oY == oW {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	gQ = -2
	ah = *(*int32)(unsafe.Add(a, uint32(gP)))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	gR = cz * -1640531527
	if uint32(gR) <= 1 {
		goto eV
	}
	bi = gR & gQ
eW:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	bj = int32(uint32(bi) >> (uint(gS) % 32))
	cA = *(*int32)(unsafe.Add(a, uint32(at+bj<<2)))
	if cA == 0 {
		goto n
	}
	gT = 32 - gS
	if at != 0 {
		goto eX
	}
	gU = 0
eY:
	cB = at + gU<<2
	if bi == cA&-2 {
		goto eZ
	}
e0:
	gV = -1
	gW = int32(int64(gV<<(uint(gT)%32)) ^ int64(gV))
	gX = gW & (bj + 1)
	gY = *(*int32)(unsafe.Add(a, uint32(at+gX<<2)))
	if gY == 0 {
		goto n
	}
	bk = gX
	cC = gY
	cD = 2
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == cC&-2 {
		goto e2
	}
e3:
	gZ = (bk + cD) & gW
	g0 = *(*int32)(unsafe.Add(a, uint32(at+gZ<<2)))
	if g0 != 0 {
		bk = gZ
		cC = g0
		cD = cD + 1
		goto e1
	}
n:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.StepsLeft = b - 1
	oU = Fn2131(m, gN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oU)
	a = m.M
	b = m.StepsLeft
	oV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gO = oV
	goto eU
e4:
	*(*int32)(unsafe.Add(a, uint32(l8))) = g6
	bl = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bl != 0 {
		goto e5
	}
e6:
	g8 = c + 20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	if g9 != 0 {
		goto e7
	}
e8:
	z = 1
	goto a
eV:
	bi = gQ
	goto eW
eX:
	gU = int32(1) << (uint(gT) % 32)
	goto eY
U:
	if uint32(g2) <= 1 {
		goto n
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cB+g1<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	ai = o1 - 1
	g3 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(ai) < uint32(g3) {
		goto e9
	}
	m.StepsLeft = b - 1
	Fn10874(m, ai, g3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	oZ = *(*int32)(unsafe.Add(a, uint32(cB+bj<<3)))
	if oZ == cz {
		g1 = bj
		g2 = cA
		goto U
	}
	goto e0
e2:
	o0 = *(*int32)(unsafe.Add(a, uint32(cB+bk<<3)))
	if o0 == cz {
		g1 = bk
		g2 = cC
		goto U
	}
	goto e3
fa:
	m.StepsLeft = b - 1
	Fn10874(m, ai, g5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	o2 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	o3 = 0
	o4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o2+ai<<2))), base.Ui32(o3), base.Ui32(ah)))
	if o4 != 0 {
		goto fc
	}
	g6 = ah
fd:
	goto e4
fc:
	o5 = 0
	o6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if o6 == o5 {
		goto fb
	}
	g4 = 1
	o7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(g4)))
	if o7 == g4 {
		goto fe
	}
ff:
	g5 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(g5) <= uint32(ai) {
		goto fa
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	pa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o9+ai<<2)))))
	g6 = pa
	goto fd
fe:
	m.StepsLeft = b - 1
	o8 = Fn2964(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o8)
	a = m.M
	b = m.StepsLeft
	goto ff
e5:
	pb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)))))
	if pb != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	goto e6
fg:
	g7 = 1
	pc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bl))), base.Ui32(g7)))
	if pc == g7 {
		goto fi
	}
fj:
	goto fh
fi:
	m.StepsLeft = b - 1
	pd = Fn2964(m, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pd)
	a = m.M
	b = m.StepsLeft
	goto fj
e7:
	m.StepsLeft = b - 1
	pe = Fn2131(m, g9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pe)
	a = m.M
	b = m.StepsLeft
	goto e8
eR:
	m.StepsLeft = b - 1
	ph = Fn2131(m, hb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ph)
	a = m.M
	b = m.StepsLeft
	goto eS
bW:
	m.StepsLeft = b - 1
	pk = Fn2131(m, he)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pk)
	a = m.M
	b = m.StepsLeft
	goto bX
bD:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+368))
	pl = *(*int32)(unsafe.Add(a, uint32(bm)+140))
	pm = *(*int32)(unsafe.Add(a, uint32(bm)+144))
	*(*int32)(unsafe.Add(a, uint32(pl+pm<<2))) = hf
	pn = *(*int32)(unsafe.Add(a, uint32(bm)+144))
	*(*int32)(unsafe.Add(a, uint32(bm)+144)) = pn + 1
	*(*int32)(unsafe.Add(a, uint32(A)+372)) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1062(m, hg)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, hi)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn1062(m, hk)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1062(m, hn)
	a = m.M
	b = m.StepsLeft
	goto bU
bt:
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1062(m, hr)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1062(m, hs)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+48)))
	ht = int32(1) << (uint(32-pq) % 32)
	cF = bn
	cG = ht<<2 + bn + 8
	hu = ht
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if uint32(pr) < 2 {
		goto V
	}
	hv = *(*int32)(unsafe.Add(a, uint32(cG)))
	if hv == 5 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, hv)
	a = m.M
	b = m.StepsLeft
V:
	hw = hu - 1
	if hw != 0 {
		cF = cF + 4
		cG = cG + 20
		hu = hw
		goto fk
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	goto bC
aW:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	hx = int32(1) << (uint(32-ps) % 32)
	bp = hx<<2 + bo + 20
	cI = bo
	hy = hx
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(pt) < 2 {
		goto W
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bp-12)))
	if bp == hz {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
W:
	hA = hy - 1
	if hA != 0 {
		bp = bp + 84
		cI = cI + 4
		hy = hA
		goto fl
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, hE)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, hF)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, hG)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, hH)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1062(m, hI)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, hJ)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1062(m, hL)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1062(m, hN)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2133(m, hP)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn2133(m, hQ)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2133(m, hR)
	a = m.M
	b = m.StepsLeft
	goto bn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = hS
	hU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = hT
	if hU != 0 {
		goto fm
	}
	hV = hT
fn:
	if hV == 0 {
		goto fo
	}
fp:
	pG = *(*int32)(unsafe.Add(a, uint32(l)+36))
	pH = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = pG + (av - pH)
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, av)
	a = m.M
	b = m.StepsLeft
	pI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if pI != 0 {
		goto D
	}
	goto bo
fm:
	m.StepsLeft = b - 1
	Fn2133(m, hU)
	a = m.M
	b = m.StepsLeft
	pF = *(*int32)(unsafe.Add(a, uint32(l)))
	hV = pF
	goto fn
fo:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto fp
bp:
	aw = l + 8
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = hW
	hY = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = hX
	if hY != 0 {
		goto fr
	}
	hZ = hX
fs:
	if hZ == 0 {
		goto ft
	}
fu:
	pL = *(*int32)(unsafe.Add(a, uint32(l)+36))
	pM = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = pL + (ax - pM)
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ax)
	a = m.M
	b = m.StepsLeft
	pN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if pN != 0 {
		goto fq
	}
	goto bq
fr:
	m.StepsLeft = b - 1
	Fn2133(m, hY)
	a = m.M
	b = m.StepsLeft
	pK = *(*int32)(unsafe.Add(a, uint32(aw)))
	hZ = pK
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	goto fu
br:
	ay = l + 16
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = h0
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = h1
	if h2 != 0 {
		goto fw
	}
	h3 = h1
fx:
	if h3 == 0 {
		goto fy
	}
fz:
	pQ = *(*int32)(unsafe.Add(a, uint32(l)+36))
	pR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = pQ + (az - pR)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, az)
	a = m.M
	b = m.StepsLeft
	pS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if pS != 0 {
		goto fv
	}
	goto bs
fw:
	m.StepsLeft = b - 1
	Fn2133(m, h2)
	a = m.M
	b = m.StepsLeft
	pP = *(*int32)(unsafe.Add(a, uint32(ay)))
	h3 = pP
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	goto fz
}
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ih, c, aE, ii, ij, ik, il, V, cP, cQ, im, in, bs, cR, bt, cS int32
	var io, bu, ip, iq, bv, cT, ir, cU, is, cV, cW, cX, it, cY, iu, cZ int32
	var G, iv, bw, iw, bx, ix, d, c0, by, iy, iz, iA, iB, iC, c1, bz int32
	var iD, c2, iE, iF, B, iG, iH, c3, iI, c4, c5, iJ, iK, c6, iL, c7 int32
	var O, bA, iM, c8, al, iN, c9, iO, iP, iQ, iR, H, f, P, iS, iT int32
	var iU, iV, iW, iX, iY, aF, iZ, da, i0, i1, i2, db, i3, dc, i4, i5 int32
	var i6, i7, i8, dd, i9, ja, bB, jb, C, jc, jd, je, de, bC, w, jf int32
	var df, dg, jg, jh, dh, di, dj, ji, bD, dk, dl, dm, jj, k, dn, s int32
	var jk, jl, jm, jn, jo, do, dp, jp, jq, jr, js, dq, dr, jt, ds, dt int32
	var ju, jv, du, jw, jx, jy, jz, jA, dv, dw, aG, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, dx, jL, jM, jN, jO, jP, dy, jQ, jR, jS, jT int32
	var jU, dz, dA, am, I, jV, aH, jW, jX, aI, bE, bF, bG, jY, jZ, bH int32
	var j0, j1, t, j2, j3, j4, dB, j5, j6, j7, j8, j9, ka, W, dC, dD int32
	var kb, kc, bI, dE, bJ, dF, kd, bK, ke, kf, bL, dG, kg, dH, kh, dI int32
	var dJ, dK, ki, dL, kj, dM, g, X, kk, Q, dN, kl, km, dO, kn, dP int32
	var dQ, ko, dR, kp, dS, kq, kr, dT, dU, dV, dW, dX, bM, ks, dY, kt int32
	var ku, dZ, kv, aJ, kw, d0, kx, ky, d1, bN, d2, kz, kA, bO, d3, d4 int32
	var kB, kC, bP, d5, d6, kD, d7, d8, r, e, Y, an, aK, Z, kE, kF int32
	var kG, kH, d9, bQ, kI, kJ, kK, kL, bR, kM, kN, bS, kO, ea, eb, kP int32
	var bT, kQ, kR, bU, kS, ec, ed, aL, aa, kT, kU, aM, bV, kV, kW, kX int32
	var kY, kZ, k0, k1, ee, k2, ef, eg, eh, ei, k3, k4, ej, k5, ek, k6 int32
	var k7, el, em, k8, k9, la, lb, lc, ld, le, en, bW, lf, eo, lg, ep int32
	var J, lh, li, lj, lk, ab, eq, er, ll, lm, bX, es, bY, et, ln, bZ int32
	var lo, lp, b0, eu, lq, ev, lr, ew, ex, ey, ls, ez, lt, eA, q, lu int32
	var lv, eB, lw, lx, eC, ly, eD, eE, eF, eG, eH, lz, eI, eJ, eK, lA int32
	var eL, lB, lC, eM, lD, lE, b1, lF, eN, b2, lG, lH, lI, lJ, eO, ac int32
	var eP, eQ, aN, lK, lL, lM, eR, aO, lN, lO, lP, lQ, eS, aP, lR, lS int32
	var lT, eT, aQ, lU, lV, lW, lX, lY, lZ, eU, aR, l9, ma, mb, eV, aS int32
	var mc, md, me, mf, mg, mh, mi, R, mj, aT, mk, ml, aU, mm, mn, aV int32
	var mo, mp, aW, mq, mr, aX, ms, mt, aY, mu, ad, aZ, eW, b3, mv, mw int32
	var eX, mx, eY, a0, my, eZ, x, e0, mz, mA, mB, mC, u, mD, b4, mE int32
	var b5, mF, mG, mH, mI, mJ, a1, mK, mL, mM, mN, mO, a2, mP, e1, a3 int32
	var D, S, mQ, n, e2, mR, mS, e3, ao, mT, y, b6, mU, mV, mW, mX int32
	var b7, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, T, e4, m8, m9, na int32
	var ae, e5, e6, nb, nc, b8, e7, b9, e8, nd, ca, ne, nf, cb, e9, ng int32
	var fa, nh, fb, fc, fd, ni, fe, nj, ff, nk, fg, fh, nl, nm, nn, no int32
	var fi, np, fj, nq, nr, ns, fk, fl, nt, fm, fn, nu, fo, nv, fp, fq int32
	var cc, nw, fr, nx, ny, nz, nA, a4, fs, nB, ft, fu, nC, nD, a5, nE int32
	var ap, fv, nF, fw, cd, fx, a6, fy, a7, ce, fz, fA, cf, nG, fB, fC int32
	var fD, fE, cg, a8, ch, nH, fF, fG, fH, fI, nI, ci, fJ, nJ, fK, cj int32
	var nK, fL, aq, nL, nM, fM, fN, ck, nN, ar, nO, nP, fO, fP, nQ, cl int32
	var cm, fQ, nR, nS, cn, fR, fS, fT, nT, fU, nU, co, nV, fV, fW, nW int32
	var fX, nX, i, fY, fZ, a9, nY, f0, f1, nZ, n0, f2, n1, n2, f3, n3 int32
	var as, f4, af, cp, f5, ba, f6, bb, cq, f7, f8, cr, n4, f9, ga, gb int32
	var gc, bc, cs, ct, n5, gd, ge, gf, gg, n6, ag, gh, n7, n8, n9, oa int32
	var ob, gi, oc, od, gj, oe, of, gk, cu, o, og, oh, oi, oj, ok, ol int32
	var gl, om, on, oo, gm, gn, bd, op, gp, oq, or, gq, gr, os, h, gs int32
	var cv, ot, ou, cw, p, ov, ow, ox, oy, oz, oA, gt, oB, oC, oD, gu int32
	var gv, cx, gw, oE, oF, cy, gx, oG, oH, cz, gy, gz, gA, gB, oI, gC int32
	var gD, gE, oJ, gF, gG, oK, oL, be, oM, oN, bf, oO, gH, oP, bg, oQ int32
	var gI, oR, bh, oS, gJ, oT, j, gK, gL, bi, oU, gM, gN, oV, oW, gO int32
	var oX, oY, gP, oZ, at, gQ, ah, cA, gR, bj, gS, bk, cB, gT, gU, cC int32
	var o0, gV, gW, gX, gY, bl, cD, cE, o1, gZ, g0, g1, g2, o2, ai, g3 int32
	var o3, o4, o5, o6, o7, g4, o8, o9, g5, pa, pb, g6, bm, pc, g7, pd int32
	var pe, g8, g9, pf, pg, ph, ha, hb, pi, pj, pk, hc, hd, he, pl, z int32
	var A, hf, bn, pm, pn, po, hg, hh, hi, hj, hk, hl, hm, hn, cF, ho int32
	var E, pp, hp, pq, hq, hr, hs, bo, pr, ht, cG, cH, hu, ps, hv, hw int32
	var cI, bp, pt, hx, bq, cJ, hy, pu, hz, hA, pv, hB, pw, hC, cK, hD int32
	var px, py, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cL, hO, pz, pA int32
	var cM, hP, hQ, hR, pB, l, pC, pD, pE, au, pF, av, hS, hT, hU, pG int32
	var hV, pH, pI, pJ, pK, aw, ax, hW, hX, hY, pL, hZ, pM, pN, pO, pP int32
	var ay, az, h0, h1, h2, pQ, h3, pR, pS, pT int32
	var h4, h5, cN, cO, aA, F, br, pU, h6, U, pV, h7, pW, pX, pY, h8 int64
	var pZ, h9, p0, v, ia, ib, ic, id, p1, p2, p3, ie, ig, p4, p5, p6 int64
	var aj, K, aB, aC, L, aD, ak, N, p7, p8 int64
	_, _, _, _ = iD, n2, ou, oY
	ih = m.G0
	c = ih - 2272
	m.G0 = c
	aE = l3 + 20
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ii == 0 {
		goto X
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if cP == 0 {
		goto Y
	}
	bs = cP - 1
	cR = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if uint32(cR) <= uint32(bs) {
		goto Z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	cS = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	io = *(*int32)(unsafe.Add(a, uint32(V)+68))
	h4 = *(*int64)(unsafe.Add(a, uint32(io+bs<<3)))
	bu = base.I32_wrap_i64(h4)
	if uint32(cS) <= uint32(bu) {
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bt)+80))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip+bu*20)+18)))
	if iq&4 == 0 {
		goto aa
	}
	cV = cS
	cW = bt
ab:
	cX = base.I32_wrap_i64(int64(uint64(h4) >> 32))
	if uint32(cV) <= uint32(cX) {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(cW)+80))
	cY = it + cX*20
ac:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(cY)+16)))
	cZ = iu
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+2248)) = l2
	G = c + 2252
	h5 = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = h5
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = h5
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = iv + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bw != 0 {
		goto ae
	}
af:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bx != 0 {
		goto ag
	}
ah:
	d = c + 1704
	c0 = 0
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(by)+21)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+22)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(by)+18)))
	iB = (iy | iz ^ -1) & base.B2i32(iA != 4)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iB)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c0
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cN
	iC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = iC
	c1 = c + 1712
	m.StepsLeft = b - 1
	Fn2609(m, c1, 512)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bz
	if bz != 0 {
		goto ai
	}
aj:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = c2
	cO = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = cO
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 36
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = cO
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = cO
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = 68719476736
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+228)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = c1
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = c2
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+276)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c + 1780
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = c + 1824
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = c + 1868
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = c + 1900
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = 4
	iE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+13)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = B
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+376)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+296)) = uint8(iF)
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = F
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+402)) = B
	iG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+401)) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(d)+397)) = B
	iH = 12
	*(*uint8)(unsafe.Add(a, uint32(d)+396)) = uint8(iH)
	*(*uint8)(unsafe.Add(a, uint32(d)+448)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = l3
	br = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d)+464)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+472)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+480)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = c + 2248
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if iI != 0 {
		goto ak
	}
	c6 = c3 + 16
al:
	iL = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iL + c7
	O = 0
	bA = c + 1944
	m.StepsLeft = b - 1
	iM = Fn3218(m, c+2008, l1, l3, bA, l4, base.B2i32(cZ&7 == c7), O)
	a = m.M
	b = m.StepsLeft
	if iM == O {
		cI = O
		goto o
	}
	c8 = c + 2168
	al = *(*int32)(unsafe.Add(a, uint32(d)+460))
	iN = *(*int32)(unsafe.Add(a, uint32(al)))
	if iN == 6 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25396200
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+456))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = iR
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = c + 2112
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = d
	f = c + 672
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 648
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	iS = *(*int32)(unsafe.Add(a, uint32(P)))
	h6 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = h6
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = h6
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	U = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(P)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(P)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+596)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+592)) = iU
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = c + 752
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = iT
	*(*int64)(unsafe.Add(a, uint32(f)+728)) = U
	*(*uint8)(unsafe.Add(a, uint32(f)+696)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+664)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+632)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+600)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 549755813890
	*(*int64)(unsafe.Add(a, uint32(f)+700)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+668)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+636)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+604)) = U
	iV = *(*int32)(unsafe.Add(a, uint32(P)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+736)) = iV
	*(*int64)(unsafe.Add(a, uint32(f)+752)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+744)) = -4294967296
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+740)))
	iX = iW & 224
	*(*uint8)(unsafe.Add(a, uint32(f)+740)) = uint8(iX)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	*(*uint8)(unsafe.Add(a, uint32(f)+760)) = uint8(iY)
	base.MemoryFill(m, c+1433, H, int32(126))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+777)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(f)+766)) = uint8(aF)
	iZ = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+763)) = uint16(iZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+775)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(f)+773)) = uint8(aF)
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = da
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1564)))
	i1 = i0 & 240
	*(*uint8)(unsafe.Add(a, uint32(c)+1564)) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+652))
	db = *(*int32)(unsafe.Add(a, uint32(i2)+80))
	i3 = *(*int32)(unsafe.Add(a, uint32(db)+840))
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(db)+840)) = i3 + dc
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25396104
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+456))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(c)+1572)) = i5
	*(*int64)(unsafe.Add(a, uint32(c)+1580)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1576)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+1568)) = l1
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+460))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = da
	*(*uint8)(unsafe.Add(a, uint32(c)+1588)) = uint8(base.B2i32(i7 == 6))
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25379048
	i8 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+1692)) = i8
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+1596)) = 25397468
	dd = c + 1620
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+1684)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+1688)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+1696)) = l5 + l6<<(uint(dc)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+1700)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+1612)) = 137438953472
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+676))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+52))
	if 1073741824 <= uint32(ja) {
		goto ao
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	w = c + 648
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jf != 0 {
		goto ap
	}
	di = bC + 40
	dj = bC + 24
aq:
	ji = *(*int32)(unsafe.Add(a, uint32(dj)))
	bD = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = int32(uint32(bD&256) >> 8)
	dl = int32(uint32(bD&32768) >> 15)
	dm = int32(uint32(bD&16384) >> 14)
	jj = m.G0
	k = jj - 224
	m.G0 = k
	dn = c + 1568
	s = l3 + 20
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jk == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	jo = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	do = jo
as:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if do&7 == 3 {
		goto at
	}
	if dp == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	jA = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dv = jA
av:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if dv&6 == 2 {
		goto aw
	}
	if dw == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	jK = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dx = jK
ay:
	if dx&7 == 4 {
		goto az
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jL == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	jP = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dy = jP
aB:
	if dy&7 == 5 {
		goto aC
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jQ == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	jU = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dz = jU
aE:
	if dz&7 == 1 {
		goto aF
	}
	dA = 1
aG:
	am = dA
g:
	I = am
h:
	jV = *(*int32)(unsafe.Add(a, uint32(w)+752))
	pV = *(*int64)(unsafe.Add(a, uint32(w+jV<<5+628)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+924))
	jW = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	if uint32(jW) <= 27 {
		goto aH
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bF = (0-bE)&7 + bE
	bG = bF + 28
	jY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if base.B2i32(uint32(jY) < uint32(bG))|base.B2i32(uint32(bG) < uint32(bE)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bG
	if bF != 0 {
		t = bF
		goto u
	}
t:
	m.StepsLeft = b - 1
	jZ = Fn2611(m, aH, 28)
	a = m.M
	b = m.StepsLeft
	bH = jZ
aI:
	if bH != 0 {
		t = bH
		goto u
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dn)))
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j0)+73)) = uint8(j1)
	R = 0
v:
	m.G0 = k + 224
	if R == 0 {
		cF = O
		goto p
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = c + 208
	p0 = *(*int64)(unsafe.Add(a, uint32(aZ)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = l1
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = v
	ia = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = ia
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = c + 288
	eW = 16
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = eW
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = p0
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+500)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = ad
	*(*uint8)(unsafe.Add(a, uint32(c)+540)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c + 508
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = ia
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = c + 1596
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = v
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eX = 1048580
	if mw&eX == eX {
		goto aJ
	}
	eY = O
aK:
	ib = 0
	*(*int64)(unsafe.Add(a, uint32(c)+620)) = ib
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 2
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+613)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(c)+612)) = uint8(eY)
	*(*int64)(unsafe.Add(a, uint32(c)+628)) = ib
	*(*uint8)(unsafe.Add(a, uint32(c)+644)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(c)+636)) = -1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(a0)
	my = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+572)) = uint8(my)
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = c + 648
	ic = *(*int64)(unsafe.Add(a, uint32(R)+4))
	id = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+628)) = int64(uint64(ic)>>32) | id
	*(*int64)(unsafe.Add(a, uint32(c)+620)) = ic&4294967295 | id
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if eZ == a0 {
		goto aL
	}
	x = 0
	e0 = c + 1992
	mz = *(*int32)(unsafe.Add(a, uint32(d)+536))
	mA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(mA)+16)))
	m.StepsLeft = b - 1
	mC = Fn3233(m, e0, l1, mz+base.B2i32(mB == x), eZ)
	a = m.M
	b = m.StepsLeft
	if mC == x {
		z = x
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+548))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+144))
	if b4 == 0 {
		goto aM
	}
	mO = *(*int32)(unsafe.Add(a, uint32(u)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(mO+b4<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = b4 - 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+392)))
	if mP == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if e1 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
w:
	base.MemoryFill(m, a2, int32(0), int32(393))
	a3 = a2
x:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = a3
	if a3 == 0 {
		z = x
		goto a
	}
	D = c + 180
	S = 0
	mQ = m.G0
	n = mQ - 304
	m.G0 = n
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e2)+96))))
	if mR != 0 {
		goto aN
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)+20))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+444)))
	if mT == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(ao)+4)))
	p3 = int64(*(*uint32)(unsafe.Add(a, uint32(ao)+8)))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+284)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+240)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+236)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+220)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+216)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+152)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+148)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+80)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e3
	ie = 4294967296
	*(*int64)(unsafe.Add(a, uint32(n)+296)) = p3 | ie
	*(*int64)(unsafe.Add(a, uint32(n)+288)) = p2 | ie
	b6 = n + 8
	m.StepsLeft = b - 1
	mU = Fn3122(m, b6)
	a = m.M
	b = m.StepsLeft
	if mU == y {
		T = S
		goto d
	}
	m.StepsLeft = b - 1
	mV = Fn3042(m, D, ao)
	a = m.M
	b = m.StepsLeft
	if mV == 0 {
		T = S
		goto d
	}
	m.StepsLeft = b - 1
	mW = Fn3123(m, b6)
	a = m.M
	b = m.StepsLeft
	if mW == 0 {
		T = S
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	b7 = 0
	m.StepsLeft = b - 1
	mY = Fn3021(m, D, mX-12, b7, b7)
	a = m.M
	b = m.StepsLeft
	if mY == b7 {
		T = S
		goto d
	}
	m.StepsLeft = b - 1
	mZ = Fn3124(m, b6)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		T = S
		goto d
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(e3)+64))
	if m0 == 0 {
		goto aQ
	}
aR:
	m4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+64))
	m.StepsLeft = b - 1
	m7 = Fn3041(m, m4, m6)
	a = m.M
	b = m.StepsLeft
	T = m7
d:
	m.StepsLeft = b - 1
	Fn3043(m, n+8)
	a = m.M
	b = m.StepsLeft
	e4 = T
aS:
	m.G0 = n + 304
	if e4 == 0 {
		z = x
		goto a
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if m8 == 0 {
		goto aT
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aE)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if e5 == 0 {
		goto aU
	}
	b8 = e5 - 1
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if uint32(b8) < uint32(e7) {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn10874(m, b8, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if bp != 0 {
		goto aW
	}
aX:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+376)))
	if pv == 0 {
		goto y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if hB == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
y:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if pw == 0 {
		goto z
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if hC == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, hC)
	a = m.M
	b = m.StepsLeft
z:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+292))
	if cK == 0 {
		goto A
	}
	hD = 1
	px = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cK))), base.Ui32(hD)))
	if px != hD {
		goto A
	}
	m.StepsLeft = b - 1
	py = Fn2132(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, py)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	Fn3245(m, c+1992)
	a = m.M
	b = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if hE != 4 {
		goto aY
	}
aZ:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if hF != 0 {
		goto a0
	}
a1:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if hG != 16 {
		goto a2
	}
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if hH != 16 {
		goto a4
	}
a5:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if hI != 8 {
		goto a6
	}
a7:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if hJ != c+1900 {
		goto a8
	}
a9:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if hK != c+1868 {
		goto ba
	}
bb:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if hL != c+1824 {
		goto bc
	}
bd:
	hM = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if hM != 36 {
		goto be
	}
bf:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if hN != c+1780 {
		goto bg
	}
bh:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cL == 0 {
		goto B
	}
	hO = 1
	pz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cL))), base.Ui32(hO)))
	if pz != hO {
		goto B
	}
	m.StepsLeft = b - 1
	pA = Fn1119(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pA)
	a = m.M
	b = m.StepsLeft
B:
	cM = c + 1712
	m.StepsLeft = b - 1
	Fn2610(m, cM)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	if hP != 0 {
		goto bi
	}
bj:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if hQ != 0 {
		goto bk
	}
bl:
	hR = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	if hR != 0 {
		goto bm
	}
bn:
	p7 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p8
	pB = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	m.StepsLeft = b - 1
	Fn2614(m, pB, c)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	pC = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if pC != 0 {
		goto C
	}
	pD = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(pD) < 52428801 {
		goto C
	}
	pE = m.G0
	au = pE - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 0
	pF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if pF != 0 {
		goto D
	}
bo:
	pK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if pK != 0 {
		goto bp
	}
bq:
	pP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if pP != 0 {
		goto br
	}
bs:
	m.G0 = au + 16
C:
	m.G0 = c + 2272
	m.StepsLeft = b
	return cI
p:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25379072
	ho = *(*int32)(unsafe.Add(a, uint32(c)+1608))
	if dd != ho {
		goto bt
	}
bu:
	E = c + 648
	*(*int32)(unsafe.Add(a, uint32(E))) = 25396200
	pp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(pp)+80))
	pq = *(*int32)(unsafe.Add(a, uint32(hp)+840))
	*(*int32)(unsafe.Add(a, uint32(hp)+840)) = pq - 1
	hq = *(*int32)(unsafe.Add(a, uint32(E)+780))
	*(*int32)(unsafe.Add(a, uint32(E)+780)) = 0
	if hq != 0 {
		goto bv
	}
bw:
	hr = *(*int32)(unsafe.Add(a, uint32(E)+776))
	*(*int32)(unsafe.Add(a, uint32(E)+776)) = 0
	if hr != 0 {
		goto bx
	}
by:
	hs = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if hs != c+752 {
		goto bz
	}
bA:
	bo = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if bo != 0 {
		goto bB
	}
bC:
	cI = cF
	goto o
a:
	A = c + 180
	hf = *(*int32)(unsafe.Add(a, uint32(A)+372))
	if hf != 0 {
		goto bD
	}
bE:
	hg = *(*int32)(unsafe.Add(a, uint32(A)+316))
	if hg != c+508 {
		goto bF
	}
bG:
	hh = *(*int32)(unsafe.Add(a, uint32(A)+256))
	if hh != 4 {
		goto bH
	}
bI:
	hi = *(*int32)(unsafe.Add(a, uint32(A)+240))
	if hi != 4 {
		goto bJ
	}
bK:
	hj = *(*int32)(unsafe.Add(a, uint32(A)+224))
	if hj != 4 {
		goto bL
	}
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+208))
	if hk != 16 {
		goto bN
	}
bO:
	hl = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if hl != 16 {
		goto bP
	}
bQ:
	hm = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if hm != c+288 {
		goto bR
	}
bS:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if hn != c+208 {
		goto bT
	}
bU:
	cF = z
	goto p
E:
	m.StepsLeft = b - 1
	gJ = Fn1061(m, 296)
	a = m.M
	b = m.StepsLeft
	if gJ != 0 {
		goto bV
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l1)))
	pk = 1
	*(*uint8)(unsafe.Add(a, uint32(pj)+73)) = uint8(pk)
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hc
	hd = c + 20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hc
	if he != 0 {
		goto bW
	}
bX:
	z = x
	goto a
bY:
	gI = 0
	oR = m.G0
	bh = oR - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(bh))) = gI
	m.StepsLeft = b - 1
	oS = Fn10873(m, 8584077, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oS
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gH = 0
	oP = m.G0
	bg = oP - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(bg))) = gH
	m.StepsLeft = b - 1
	oQ = Fn10873(m, 8584077, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oQ
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	oN = m.G0
	bf = oN - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bf))) = bv
	m.StepsLeft = b - 1
	oO = Fn10873(m, 8584077, bf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oO
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	oL = m.G0
	be = oL - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(be))) = bs
	m.StepsLeft = b - 1
	oM = Fn10873(m, 8584077, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = oM
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	il = int32(*(*uint16)(unsafe.Add(a, uint32(ik+16))))
	cZ = il
	goto ad
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	im = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if im == 0 {
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(cQ)+80))
	cY = in
	goto ac
aa:
	bv = bu - 1
	cT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(cT) <= uint32(bv) {
		goto bZ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ir+bv<<2)))))
	is = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	cV = is
	cW = cU
	goto ab
ae:
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	iw = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = iw
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	ix = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ix
	goto ah
ai:
	iD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bz))), base.Ui32(int32(1))))
	goto aj
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	iJ = *(*int32)(unsafe.Add(a, uint32(c5)+84))
	if uint32(iJ) <= uint32(c4) {
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c5)+88))
	c6 = iK + c4*36 + 4
	goto al
am:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(c9)
	if c9 == 0 {
		goto b0
	}
	pU = *(*int64)(unsafe.Add(a, uint32(al)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = pU
b1:
	m.StepsLeft = b - 1
	iP = Fn3229(m, c8, l1, c+1712, bA, al+8, c+648)
	a = m.M
	b = m.StepsLeft
	if iP == 0 {
		cI = O
		goto o
	}
	goto an
b0:
	iO = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = iO
	goto b1
ao:
	bB = 0
	jb = m.G0
	C = jb - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4294967296
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+760)))
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6544(m, je, C+4, bB, 312, C)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if de != 0 {
		goto b2
	}
b3:
	m.G0 = C + 32
	cF = O
	goto p
b2:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	jh = *(*int32)(unsafe.Add(a, uint32(dg)+88))
	dh = jh + df*36
	di = dh
	dj = dh + 12
	goto aq
ap:
	df = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(bC)))
	jg = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if uint32(df) < uint32(jg) {
		goto b4
	}
	goto c
ar:
	jl = *(*int32)(unsafe.Add(a, uint32(s)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(jm+16))))
	do = jn
	goto as
b5:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if dp == 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	js = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	dq = js
b7:
	if dq&32 == 0 {
		goto b8
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jt != 0 {
		goto b9
	}
	du = dr + 40
ca:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(du)+2)))
	if jw&8 != 0 {
		I = 7
		goto h
	}
b8:
	I = 6
	goto h
b6:
	jp = *(*int32)(unsafe.Add(a, uint32(s)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jq+16))))
	dq = jr
	goto b7
b9:
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)))
	ju = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	if uint32(ju) <= uint32(ds) {
		goto b5
	}
	jv = *(*int32)(unsafe.Add(a, uint32(dt)+88))
	du = jv + ds*36
	goto ca
au:
	jx = *(*int32)(unsafe.Add(a, uint32(s)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(jy+16))))
	dv = jz
	goto av
aw:
	aG = 3
	if dw == 0 {
		am = aG
		goto g
	}
	m.StepsLeft = b - 1
	jB = Fn3228(m, s)
	a = m.M
	b = m.StepsLeft
	if jB&32 == 0 {
		am = aG
		goto g
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if jC == 0 {
		am = aG
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+84))
	if uint32(jD) < uint32(jG) {
		am = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	jH = *(*int32)(unsafe.Add(a, uint32(s)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+8))
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(jI+16))))
	dx = jJ
	goto ay
az:
	I = 8
	goto h
aA:
	jM = *(*int32)(unsafe.Add(a, uint32(s)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(jN+16))))
	dy = jO
	goto aB
aC:
	I = 9
	goto h
aD:
	jR = *(*int32)(unsafe.Add(a, uint32(s)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(jS+16))))
	dz = jT
	goto aE
aF:
	dA = 2
	goto aG
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	mt = m.G0
	aY = mt - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(aY))) = b0
	m.StepsLeft = b - 1
	mu = Fn10873(m, 8584077, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mu
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	mr = m.G0
	aX = mr - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(aX))) = bX
	m.StepsLeft = b - 1
	ms = Fn10873(m, 8584077, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ms
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	mp = m.G0
	aW = mp - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP
	m.StepsLeft = b - 1
	mq = Fn10873(m, 8584077, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mq
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	mn = m.G0
	aV = mn - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO
	m.StepsLeft = b - 1
	mo = Fn10873(m, 8584077, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mo
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	ml = m.G0
	aU = ml - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL
	m.StepsLeft = b - 1
	mm = Fn10873(m, 8584077, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mm
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	mj = m.G0
	aT = mj - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI
	m.StepsLeft = b - 1
	mk = Fn10873(m, 8584077, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = mk
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j2 = 1047
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(j2)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	j4 = j3 & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(j4)
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(I)
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dB
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = t
	j5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+496))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if j7 == dB {
		goto ch
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if dC == 0 {
		goto ci
	}
	bI = dC - 1
	dE = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if uint32(dE) <= uint32(bI) {
		goto cg
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	dF = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	kd = *(*int32)(unsafe.Add(a, uint32(W)+68))
	h7 = *(*int64)(unsafe.Add(a, uint32(kd+bI<<3)))
	bK = base.I32_wrap_i64(h7)
	if uint32(dF) <= uint32(bK) {
		goto e
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+bK*20)+18)))
	if kf&4 == 0 {
		goto cj
	}
	dI = dF
	dJ = bJ
ck:
	dK = base.I32_wrap_i64(int64(uint64(h7) >> 32))
	if uint32(dI) <= uint32(dK) {
		goto e
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dJ)+80))
	dL = ki + dK*20
cl:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+16)))
	dM = kj
cm:
	m.StepsLeft = b - 1
	g = Fn2631(m, w, t, j6, dM, ji, dk, dl, dm)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto cn
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(X)+500))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kk
	pW = *(*int64)(unsafe.Add(a, uint32(X)+504))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(X)+512))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(X)+520))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = pY
	Q = X + 304
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(g)+68)))
	if dN&7 == 1 {
		goto co
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	dT = 2
	dU = dN & 6
	if dU == 4 {
		goto cp
	}
	dV = 0
cq:
	if dU == 2 {
		goto cr
	}
	dW = dV
cs:
	dX = kr&-4 | dW
	bM = dX | 1
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(bM)
	if I == 7 {
		goto ct
	}
	ku = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ku)
	if I != 4 {
		aJ = bM
		goto q
	}
	dZ = bM & 65527
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dZ)
	kv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kv | 1048576
	aJ = dZ
q:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+99)))
	d0 = aJ&-17 | kw<<4&16
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(d0)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+98)))
	ky = d0&65503 | kx<<5&32
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(ky)
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if d1&2097152 == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)+528))
	d2 = 2
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = int32(uint32(bN)>>31) | int32(uint32(bN)>>29)&d2 | bN<<(uint(d2)%32)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if kz&1 == 0 {
		goto i
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if kA&2 == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+100))
	if uint32(d4) <= uint32(bO) {
		goto ce
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d3)+96))
	*(*int32)(unsafe.Add(a, uint32(kB+bO*36))) = d1
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if kC&2 == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+100))
	if uint32(d6) <= uint32(bP) {
		goto cd
	}
	kD = *(*int32)(unsafe.Add(a, uint32(d5)+96))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	d8 = base.I32_rotr(d7&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(kD+bP*36)+28)) = d8<<5&1073741824 | d8<<7 | int32(uint32(d7)>>2)
i:
	*(*uint8)(unsafe.Add(a, uint32(k)+203)) = uint8(dk)
	r = 0
	e = k + 28
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = c + 664
	aK = c + 1596
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	kE = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = kE
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(r)
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = kH
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = k + 203
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = k + 160
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+440))
	*(*int32)(unsafe.Add(a, uint32(Z)+440)) = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = r
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = d9
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+4)))
	if kI&4 != 0 {
		goto cu
	}
cv:
	aL = m.G0
	aa = aL + -64
	m.G0 = aa
	kT = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if kT == -1 {
		goto cw
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(aM)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if kV&4 != 0 {
		goto cx
	}
cy:
	lg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	m.StepsLeft = b - 1
	ep = Fn3154(m, lg+280, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = ep
	J = base.B2i32(ep != 0)
b:
	m.G0 = aa - -64
	if J == 0 {
		ac = r
		goto f
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if lh == 0 {
		goto cz
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if eq == 0 {
		goto cA
	}
	bX = eq - 1
	es = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if uint32(es) <= uint32(bX) {
		goto cc
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	et = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	ln = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	h8 = *(*int64)(unsafe.Add(a, uint32(ln+bX<<3)))
	bZ = base.I32_wrap_i64(h8)
	if uint32(et) <= uint32(bZ) {
		goto e
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bY)+80))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(lo+bZ*20)+18)))
	if lp&4 == 0 {
		goto cB
	}
	ew = et
	ex = bY
cC:
	ey = base.I32_wrap_i64(int64(uint64(h8) >> 32))
	if uint32(ew) <= uint32(ey) {
		goto e
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ex)+80))
	ez = ls + ey*20
cD:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+16)))
	eA = lt
cE:
	q = aK - 948
	lu = *(*int32)(unsafe.Add(a, uint32(q)+756))
	if lu != 0 {
		goto cF
	}
	eB = 0
	m.StepsLeft = b - 1
	lw = Fn3351(m, aK, k+208, base.B2i32(dm == eB)&base.B2i32(eA&7 == 1))
	a = m.M
	b = m.StepsLeft
	if lw == eB {
		ac = r
		goto f
	}
	lx = *(*int32)(unsafe.Add(a, uint32(q)+756))
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(q)+756)) = lx + eC
	ly = *(*int32)(unsafe.Add(a, uint32(q)+752))
	eD = (ly - eC) & 3
	*(*int32)(unsafe.Add(a, uint32(q)+752)) = eD
	eE = eD
cG:
	pZ = *(*int64)(unsafe.Add(a, uint32(q+(eE<<5+32)&96+628)))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = pZ
	eF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eF&1048576 != 0 {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(k)+208)) = 0
	b1 = 0
	m.StepsLeft = b - 1
	lF = Fn2882(m, w, b1, dl, k+204, I, k+208, b1)
	a = m.M
	b = m.StepsLeft
	if lF == b1 {
		ac = r
		goto f
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	eN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b2)+96))))
	if lG != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+220)) = dn
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = b2
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = eN + 212
	*(*int32)(unsafe.Add(a, uint32(k)+212)) = eN + 240
	m.StepsLeft = b - 1
	lI = Fn3105(m, k+208, k+12)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if lI != 0 {
		goto cK
	}
	eO = 0
cL:
	ac = eO
f:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if eP != k+160 {
		goto cM
	}
cN:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if eQ != 0 {
		goto cO
	}
cP:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if eR != 0 {
		goto cQ
	}
cR:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if lQ != 0 {
		goto cS
	}
cT:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if lZ != 0 {
		goto cU
	}
cV:
	mh = *(*int32)(unsafe.Add(a, uint32(e)))
	mi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mi
	R = ac
	goto v
aH:
	m.StepsLeft = b - 1
	jX = Fn2612(m, aH, 28)
	a = m.M
	b = m.StepsLeft
	bH = jX
	goto aI
ch:
	j8 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(j9+16))))
	dM = ka
	goto cm
ci:
	dD = *(*int32)(unsafe.Add(a, uint32(W)))
	kb = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if kb == 0 {
		goto e
	}
	kc = *(*int32)(unsafe.Add(a, uint32(dD)+80))
	dL = kc
	goto cl
cj:
	bL = bK - 1
	dG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dG) <= uint32(bL) {
		goto cf
	}
	kg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kg+bL<<2)))))
	kh = *(*int32)(unsafe.Add(a, uint32(dH)+76))
	dI = kh
	dJ = dH
	goto ck
cn:
	R = 0
	goto v
co:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+94)))
	km = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	dO = kl | km&-2
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dO)
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+95)))
	dP = 2
	dQ = dO&-3 | kn<<1&dP
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dQ)
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+96)))
	dR = dQ&-5 | ko<<(uint(dP)%32)&4
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dR)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+97)))
	dS = dR&-9 | kp<<3&8
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dS)
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+93)))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(kq)
	aJ = dS
	goto q
cp:
	dV = dT
	goto cq
cr:
	dW = dT
	goto cs
ct:
	ks = 3
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ks)
	dY = dX | 5
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(dY)
	kt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kt | 524288
	aJ = dY
	goto q
cW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+68)))
	if kJ&6656 != 512 {
		goto F
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bQ)+60))
	if kK == 0 {
		goto F
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if kL != 0 {
		goto cX
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bR + 20
	kM = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kM
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = k + 52
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bS
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = kO
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+444))
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+444)) = ea + eb
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ea
F:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if kP != 0 {
		goto cW
	}
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bT + 20
	kQ = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = kQ
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = k + 88
	kR = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = kS
	ec = *(*int32)(unsafe.Add(a, uint32(Z)+444))
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+444)) = ec + ed
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ec
	goto cv
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	kU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, kU, 133, aa)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
cx:
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+68)))
	if kW&6656 != 512 {
		goto G
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	if kX == 0 {
		goto G
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if kY == 0 {
		goto j
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if kZ == -1 {
		goto cY
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	ee = Fn2640(m, k1, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ee
	if ee == 0 {
		goto cZ
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if k2 == 0 {
		goto j
	}
	ef = 0
	eg = aL + -28
	eh = k + 52
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(ei)+60))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+68)))
	if k4&6144 != 0 {
		goto c0
	}
	ej = k3
c1:
	m.StepsLeft = b - 1
	Fn2725(m, eg, eh, ej)
	a = m.M
	b = m.StepsLeft
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if k5 == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(ek)+60))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+68)))
	if k7&6144 != 0 {
		goto c2
	}
	el = k6
c3:
	em = 0
	m.StepsLeft = b - 1
	k8 = Fn2726(m, eh, e, eg, el, 5, -1, em)
	a = m.M
	b = m.StepsLeft
	if k8 == em {
		J = ef
		goto b
	}
G:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if k9 == 0 {
		goto j
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if la == -1 {
		goto c4
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+68))
	ld = *(*int32)(unsafe.Add(a, uint32(e)+8))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	m.StepsLeft = b - 1
	en = Fn2640(m, lc, le)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = en
	bW = 0
	if en == bW {
		J = bW
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(e)+100))
	m.StepsLeft = b - 1
	eo = Fn3154(m, lf+280, bV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = eo
	if eo == 0 {
		J = bW
		goto b
	}
	goto cy
cY:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, k0, 133, aL+-48)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
cZ:
	J = 0
	goto b
c0:
	ej = ef
	goto c1
c2:
	el = 0
	goto c3
c4:
	lb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, lb, 133, aL+-32)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
cz:
	li = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(lj+16))))
	eA = lk
	goto cE
cA:
	er = *(*int32)(unsafe.Add(a, uint32(ab)))
	ll = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if ll == 0 {
		goto e
	}
	lm = *(*int32)(unsafe.Add(a, uint32(er)+80))
	ez = lm
	goto cD
cB:
	b0 = bZ - 1
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(eu) <= uint32(b0) {
		goto cb
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lq+b0<<2)))))
	lr = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	ew = lr
	ex = ev
	goto cC
cF:
	lv = *(*int32)(unsafe.Add(a, uint32(q)+752))
	eE = lv
	goto cG
cH:
	h9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(q)+756))
	if eG != 0 {
		goto c5
	}
	eJ = k + 208
	eK = 0
	m.StepsLeft = b - 1
	lA = Fn3351(m, aK, eJ, eK)
	a = m.M
	b = m.StepsLeft
	if lA == eK {
		goto H
	}
	eL = eJ
c6:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if lB == 53 {
		goto H
	}
	lC = *(*int32)(unsafe.Add(a, uint32(q)+756))
	eM = 1
	*(*int32)(unsafe.Add(a, uint32(q)+756)) = lC + eM
	lD = *(*int32)(unsafe.Add(a, uint32(q)+752))
	*(*int32)(unsafe.Add(a, uint32(q)+752)) = (lD - eM) & 3
H:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h9
	*(*int64)(unsafe.Add(a, uint32(k))) = h9
	m.StepsLeft = b - 1
	lE = Fn2900(m, w, k, int32(uint32(eF)>>19)&1, t, g)
	a = m.M
	b = m.StepsLeft
	if lE != 0 {
		goto cI
	}
	ac = r
	goto f
c5:
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(q)+756)) = eG - eH
	lz = *(*int32)(unsafe.Add(a, uint32(q)+752))
	eI = (lz + eH) & 3
	*(*int32)(unsafe.Add(a, uint32(q)+752)) = eI
	eL = q + eI<<5 + 624
	goto c6
cJ:
	lH = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+76)) = uint8(lH)
	ac = r
	goto f
cK:
	eO = lJ
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	goto cN
cO:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+108))
	lK = *(*int32)(unsafe.Add(a, uint32(aN)+420))
	lL = *(*int32)(unsafe.Add(a, uint32(aN)+424))
	*(*int32)(unsafe.Add(a, uint32(lK+lL<<2))) = eQ
	lM = *(*int32)(unsafe.Add(a, uint32(aN)+424))
	*(*int32)(unsafe.Add(a, uint32(aN)+424)) = lM + 1
	goto cP
cQ:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+100))
	lN = *(*int32)(unsafe.Add(a, uint32(aO)+420))
	lO = *(*int32)(unsafe.Add(a, uint32(aO)+424))
	*(*int32)(unsafe.Add(a, uint32(lN+lO<<2))) = eR
	lP = *(*int32)(unsafe.Add(a, uint32(aO)+424))
	*(*int32)(unsafe.Add(a, uint32(aO)+424)) = lP + 1
	goto cR
cS:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if eS != 0 {
		goto c7
	}
c8:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if eT != 0 {
		goto c9
	}
da:
	lX = *(*int32)(unsafe.Add(a, uint32(e)+60))
	lY = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lY
	goto cT
c7:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	lR = *(*int32)(unsafe.Add(a, uint32(aP)+700))
	lS = *(*int32)(unsafe.Add(a, uint32(aP)+704))
	*(*int32)(unsafe.Add(a, uint32(lR+lS<<2))) = eS
	lT = *(*int32)(unsafe.Add(a, uint32(aP)+704))
	*(*int32)(unsafe.Add(a, uint32(aP)+704)) = lT + 1
	goto c8
c9:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	lU = *(*int32)(unsafe.Add(a, uint32(aQ)+140))
	lV = *(*int32)(unsafe.Add(a, uint32(aQ)+144))
	*(*int32)(unsafe.Add(a, uint32(lU+lV<<2))) = eT
	lW = *(*int32)(unsafe.Add(a, uint32(aQ)+144))
	*(*int32)(unsafe.Add(a, uint32(aQ)+144)) = lW + 1
	goto da
cU:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eU != 0 {
		goto db
	}
dc:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if eV != 0 {
		goto dd
	}
de:
	mf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mg
	goto cV
db:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	l9 = *(*int32)(unsafe.Add(a, uint32(aR)+700))
	ma = *(*int32)(unsafe.Add(a, uint32(aR)+704))
	*(*int32)(unsafe.Add(a, uint32(l9+ma<<2))) = eU
	mb = *(*int32)(unsafe.Add(a, uint32(aR)+704))
	*(*int32)(unsafe.Add(a, uint32(aR)+704)) = mb + 1
	goto dc
dd:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	mc = *(*int32)(unsafe.Add(a, uint32(aS)+140))
	md = *(*int32)(unsafe.Add(a, uint32(aS)+144))
	*(*int32)(unsafe.Add(a, uint32(mc+md<<2))) = eV
	me = *(*int32)(unsafe.Add(a, uint32(aS)+144))
	*(*int32)(unsafe.Add(a, uint32(aS)+144)) = me + 1
	goto de
aJ:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+68)))
	eY = base.B2i32(mx&7 == 3)
	goto aK
aM:
	mE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b5 = mE + 1
	mF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(mF) < uint32(b5) {
		goto df
	}
dg:
	mH = *(*int32)(unsafe.Add(a, uint32(u)+148))
	if uint32(mH) < uint32(b5) {
		goto dh
	}
di:
	m.StepsLeft = b - 1
	a1 = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		base.MemoryFill(m, a1, int32(0), int32(400))
		mK = *(*int32)(unsafe.Add(a, uint32(u)))
		mL = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(mK+mL<<2))) = a1
		mM = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(u)+4)) = mM + 1
		a3 = a1
		goto x
	}
I:
	mN = 1
	*(*uint8)(unsafe.Add(a, uint32(mD)+73)) = uint8(mN)
	a3 = 0
	goto x
df:
	m.StepsLeft = b - 1
	mG = Fn2953(m, u, 1)
	a = m.M
	b = m.StepsLeft
	if mG == 0 {
		goto I
	}
	goto dg
dh:
	mI = *(*int32)(unsafe.Add(a, uint32(u)+144))
	m.StepsLeft = b - 1
	mJ = Fn2953(m, u+140, b5-mI)
	a = m.M
	b = m.StepsLeft
	if mJ == 0 {
		goto I
	}
	goto di
aN:
	mS = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+76)) = uint8(mS)
	e4 = S
	goto aS
aO:
	p1 = int64(*(*uint32)(unsafe.Add(a, uint32(ao)+4)))
	*(*int64)(unsafe.Add(a, uint32(D)+440)) = p1 | 4294967296
	goto aP
aQ:
	m1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(D)+400))
	m.StepsLeft = b - 1
	m3 = Fn3132(m, m1, m2+240, R)
	a = m.M
	b = m.StepsLeft
	if m3 == 0 {
		T = S
		goto d
	}
	goto aR
r:
	if l7 != 0 {
		goto dj
	}
	if l8 == 0 {
		goto dk
	}
	goto E
J:
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if nt != 0 {
		goto dl
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fl)+40))
	if fo&52224 == 0 {
		fq = fo
		goto K
	}
	cc = 0
L:
	if fk|base.B2i32(cc == 0) != 0 {
		goto r
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if nw == 0 {
		goto bY
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+64))
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(fr)+18)))
	ny = nx | 2
	*(*uint16)(unsafe.Add(a, uint32(fr)+18)) = uint16(ny)
	goto r
aT:
	m9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)+48))
	fk = base.B2i32(na != 0)
	goto J
M:
	nj = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if nj != 0 {
		goto dm
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	np = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if uint32(nq) <= uint32(fi) {
		goto c
	}
	nr = *(*int32)(unsafe.Add(a, uint32(fj)+88))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr+fi*36)+2)))
	fk = int32(uint32(ns&32) >> 5)
	goto J
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	nb = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if nb == 0 {
		goto s
	}
	nc = *(*int32)(unsafe.Add(a, uint32(e6)+80))
	fe = nc
	goto M
dn:
	m.StepsLeft = b - 1
	Fn10874(m, cb, e9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	nd = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ig = *(*int64)(unsafe.Add(a, uint32(nd+b8<<3)))
	ca = base.I32_wrap_i64(ig)
	if uint32(e8) <= uint32(ca) {
		goto s
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b9)+80))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ne+ca*20)+18)))
	if nf&4 == 0 {
		goto do
	}
	fb = b9
	fc = e8
dp:
	fd = base.I32_wrap_i64(int64(uint64(ig) >> 32))
	if uint32(fc) <= uint32(fd) {
		goto s
	}
	ni = *(*int32)(unsafe.Add(a, uint32(fb)+80))
	fe = ni + fd*20
	goto M
do:
	cb = ca - 1
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(e9) <= uint32(cb) {
		goto dn
	}
	ng = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ng+cb<<2)))))
	nh = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	fb = fa
	fc = nh
	goto dp
dm:
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if nk != 0 {
		goto dq
	}
	nm = *(*int32)(unsafe.Add(a, uint32(ff)+40))
	if nm&52224 == 0 {
		goto N
	}
O:
	goto r
N:
	goto O
dr:
	nn = *(*int32)(unsafe.Add(a, uint32(fh)+88))
	no = *(*int32)(unsafe.Add(a, uint32(nn+fg*36)))
	if no&52224 == 0 {
		goto N
	}
	goto O
dq:
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)))
	nl = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if uint32(fg) < uint32(nl) {
		goto dr
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cc = base.B2i32(fq&8192 == 0)
	goto L
ds:
	nv = *(*int32)(unsafe.Add(a, uint32(fn)+88))
	fp = *(*int32)(unsafe.Add(a, uint32(nv+fm*36)))
	if fp&52224 == 0 {
		fq = fp
		goto K
	}
	cc = 0
	goto L
dl:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)))
	nu = *(*int32)(unsafe.Add(a, uint32(fn)+84))
	if uint32(fm) < uint32(nu) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	gF = c + 20
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	if gG != 0 {
		goto du
	}
dv:
	z = x
	goto a
dw:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gC
	gD = c + 20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gC
	if gE != 0 {
		goto dx
	}
dy:
	z = x
	goto a
P:
	z = 1
	goto a
dk:
	h = c + 20
	gs = 0
	cv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+5)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = gs
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = aC
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = aC
	ot = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ot
	m.StepsLeft = b - 1
	Fn2609(m, c+40, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = cv
	if cv != 0 {
		goto dz
	}
dA:
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 0
	L = 17179869184
	*(*int64)(unsafe.Add(a, uint32(h)+140)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+132)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+124)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(h)+116)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+108)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+100)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+92)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+84)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	m.StepsLeft = b - 1
	Fn3234(m, h, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G0
	p = cw + -64
	m.G0 = p
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ov != 0 {
		goto dB
	}
dC:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cw + -52
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = aD
	gt = 25396552
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gt
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+44)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = oA
	m.StepsLeft = b - 1
	oB = Fn3236(m, l0, l3, h, cw+-44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gt
	oC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oD
	gu = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if gu != 0 {
		goto dD
	}
dE:
	gv = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if gv != 0 {
		goto dF
	}
dG:
	m.G0 = p - -64
	cx = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if cx == 0 {
		goto Q
	}
	gw = 1
	oE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cx))), base.Ui32(gw)))
	if oE != gw {
		goto Q
	}
	m.StepsLeft = b - 1
	oF = Fn2132(m, cx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oF)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	Fn3245(m, c+168)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if cy == 0 {
		goto R
	}
	gx = 1
	oG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cy))), base.Ui32(gx)))
	if oG != gx {
		goto R
	}
	m.StepsLeft = b - 1
	oH = Fn1119(m, cy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oH)
	a = m.M
	b = m.StepsLeft
R:
	cz = c + 40
	m.StepsLeft = b - 1
	Fn2610(m, cz)
	a = m.M
	b = m.StepsLeft
	gy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 0
	if gy != 0 {
		goto dH
	}
dI:
	gz = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	if gz != 0 {
		goto dJ
	}
dK:
	gA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	if gA != 0 {
		goto dL
	}
dM:
	gB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	if gB != 0 {
		goto dN
	}
dO:
	if oB == 0 {
		z = x
		goto a
	}
	goto P
k:
	if l8 != 0 {
		goto E
	}
	fS = 296
	m.StepsLeft = b - 1
	fT = Fn1061(m, fS)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		goto dP
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fU = 0
	m.StepsLeft = b - 1
	nU = Fn5610(m, nT, fU, fS, fU, l0)
	a = m.M
	b = m.StepsLeft
	co = nU
dQ:
	if co == 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	nV = Fn2969(m, co, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nV
	fV = 156
	m.StepsLeft = b - 1
	fW = Fn1061(m, fV)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		goto dR
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fX = 0
	m.StepsLeft = b - 1
	nX = Fn5610(m, nW, fX, fV, fX, l0)
	a = m.M
	b = m.StepsLeft
	i = nX
dS:
	if i == 0 {
		goto dt
	}
	fY = 20
	fZ = c + fY
	a9 = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+5)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = a9
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = aj
	nY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = nY
	m.StepsLeft = b - 1
	Fn2609(m, i+fY, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = a9
	K = 4
	*(*int64)(unsafe.Add(a, uint32(i)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = 8
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = aj
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = a9
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f0
	if f1 != 0 {
		goto dT
	}
	f2 = f0
dU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	m.StepsLeft = b - 1
	Fn3234(m, i, f2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = i
	n1 = 0
	n2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	f3 = c + 176
	n3 = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if n3 == n1 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	f4 = -2
	af = *(*int32)(unsafe.Add(a, uint32(f3)))
	cp = *(*int32)(unsafe.Add(a, uint32(af)+16))
	f5 = cp * -1640531527
	if uint32(f5) <= 1 {
		goto dV
	}
	ba = f5 & f4
dW:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	bb = int32(uint32(ba) >> (uint(f6) % 32))
	cq = *(*int32)(unsafe.Add(a, uint32(as+bb<<2)))
	if cq == 0 {
		goto l
	}
	f7 = 32 - f6
	if as != 0 {
		goto dX
	}
	f8 = 0
dY:
	cr = as + f8<<2
	if ba == cq&-2 {
		goto dZ
	}
d0:
	f9 = -1
	ga = int32(int64(f9<<(uint(f7)%32)) ^ int64(f9))
	gb = ga & (bb + 1)
	gc = *(*int32)(unsafe.Add(a, uint32(as+gb<<2)))
	if gc == 0 {
		goto l
	}
	bc = gb
	cs = gc
	ct = 2
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == cs&-2 {
		goto d2
	}
d3:
	gd = (bc + ct) & ga
	ge = *(*int32)(unsafe.Add(a, uint32(as+gd<<2)))
	if ge != 0 {
		bc = gd
		cs = ge
		ct = ct + 1
		goto d1
	}
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	nz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(nz)+18)))
	if nA != 1 {
		goto k
	}
	a4 = c + 20
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if nB != 0 {
		goto d4
	}
	a5 = fs + 16
d5:
	p4 = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = p6
	nE = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if nE == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	fv = -2
	nF = *(*int32)(unsafe.Add(a, uint32(a4)))
	fw = 1
	cd = nF + fw
	fx = cd * -1640531527
	if uint32(fx) <= uint32(fw) {
		goto d6
	}
	a6 = fx & fv
d7:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	a7 = int32(uint32(a6) >> (uint(fy) % 32))
	ce = *(*int32)(unsafe.Add(a, uint32(ap+a7<<2)))
	if ce == 0 {
		goto m
	}
	fz = 32 - fy
	if ap != 0 {
		goto d8
	}
	fA = 0
d9:
	cf = ap + fA<<2
	if a6 == ce&-2 {
		goto ea
	}
eb:
	fB = -1
	fC = int32(int64(fB<<(uint(fz)%32)) ^ int64(fB))
	fD = fC & (a7 + 1)
	fE = *(*int32)(unsafe.Add(a, uint32(ap+fD<<2)))
	if fE == 0 {
		goto m
	}
	cg = 2
	a8 = fD
	ch = fE
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == ch&-2 {
		goto ed
	}
ee:
	fF = (cg + a8) & fC
	fG = *(*int32)(unsafe.Add(a, uint32(ap+fF<<2)))
	if fG != 0 {
		cg = cg + 1
		a8 = fF
		ch = fG
		goto ec
	}
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(fs)))
	nC = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if uint32(nC) <= uint32(ft) {
		goto ef
	}
	nD = *(*int32)(unsafe.Add(a, uint32(fu)+88))
	a5 = nD + ft*36 + 4
	goto d5
eg:
	if fK == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(fK)+148))
	if cj&3 != 0 {
		goto eh
	}
	fL = cj
ei:
	aq = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(aq)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(aq+32))))
	fM = int32(uint32(nM)>>4) & 3
	if fM != 0 {
		goto ej
	}
	fN = aq
ek:
	ck = *(*int32)(unsafe.Add(a, uint32(fN)))
	nN = *(*int32)(unsafe.Add(a, uint32(e0)))
	ar = *(*int32)(unsafe.Add(a, uint32(nN)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(ar)))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+32))))
	fO = int32(uint32(nP)>>4) & 3
	if fO != 0 {
		goto el
	}
	fP = ar
em:
	nQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ck == nQ {
		goto en
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8589160
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	a6 = fv
	goto d7
d8:
	fA = int32(1) << (uint(fz) % 32)
	goto d9
S:
	if uint32(fI) <= 1 {
		goto m
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cf+fH<<3)+4))
	ci = nI - 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(ci) < uint32(fJ) {
		goto eo
	}
	m.StepsLeft = b - 1
	Fn10874(m, ci, fJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	nG = *(*int32)(unsafe.Add(a, uint32(cf+a7<<3)))
	if nG == cd {
		fH = a7
		fI = ce
		goto S
	}
	goto eb
ed:
	nH = *(*int32)(unsafe.Add(a, uint32(cf+a8<<3)))
	if nH == cd {
		fH = a8
		fI = ch
		goto S
	}
	goto ee
eo:
	nJ = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nJ+ci<<2)))))
	goto eg
ep:
	cl = aq
	cm = ar
	fQ = ck
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if nR == nS {
		goto er
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8589074
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	nK = *(*int32)(unsafe.Add(a, uint32(cj&-4)))
	fL = nK
	goto ei
ej:
	fN = nL + aq - fM<<2
	goto ek
el:
	fP = nO + ar - fO<<2
	goto em
en:
	if ck == 0 {
		goto k
	}
	goto ep
er:
	cn = 1
	fR = fQ - cn
	if fR != 0 {
		cl = cl + cn
		cm = cm + cn
		fQ = fR
		goto eq
	}
	goto k
dP:
	co = fT
	goto dQ
dR:
	i = fW
	goto dS
dT:
	m.StepsLeft = b - 1
	nZ = Fn2131(m, f1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, nZ)
	a = m.M
	b = m.StepsLeft
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f2 = n0
	goto dU
es:
	cu = m.G0
	o = cu + -64
	m.G0 = o
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if og != 0 {
		goto et
	}
eu:
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cu + -52
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = aB
	gl = 25396552
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+44)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ol
	m.StepsLeft = b - 1
	om = Fn3236(m, l0, l3, gk, cu+-44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gl
	on = *(*int32)(unsafe.Add(a, uint32(o)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(on))) = oo
	gm = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if gm != 0 {
		goto ev
	}
ew:
	gn = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if gn != 0 {
		goto ex
	}
ey:
	m.G0 = o - -64
	bd = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bd != 0 {
		goto ez
	}
eA:
	gq = c + 20
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	if gr != 0 {
		goto eB
	}
eC:
	if om != 0 {
		goto P
	}
	z = x
	goto a
dV:
	ba = f4
	goto dW
dX:
	f8 = int32(1) << (uint(f7) % 32)
	goto dY
T:
	if uint32(gg) <= 1 {
		goto l
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(cr+gf<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	ag = n6 - 1
	gh = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(ag) < uint32(gh) {
		goto eD
	}
	m.StepsLeft = b - 1
	Fn10874(m, ag, gh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	n4 = *(*int32)(unsafe.Add(a, uint32(cr+bb<<3)))
	if n4 == cp {
		gf = bb
		gg = cq
		goto T
	}
	goto d0
d2:
	n5 = *(*int32)(unsafe.Add(a, uint32(cr+bc<<3)))
	if n5 == cp {
		gf = bc
		gg = cs
		goto T
	}
	goto d3
eE:
	m.StepsLeft = b - 1
	Fn10874(m, ag, gj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	n7 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	n8 = 0
	n9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n7+ag<<2))), base.Ui32(n8), base.Ui32(af)))
	if n9 != 0 {
		goto eG
	}
	gk = af
eH:
	goto es
eG:
	oa = 0
	ob = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	if ob == oa {
		goto eF
	}
	gi = 1
	oc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(gi)))
	if oc == gi {
		goto eI
	}
eJ:
	gj = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(gj) <= uint32(ag) {
		goto eE
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	of = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oe+ag<<2)))))
	gk = of
	goto eH
eI:
	m.StepsLeft = b - 1
	od = Fn2964(m, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, od)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
et:
	oh = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	oi = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	if uint32(ok) <= uint32(oh) {
		goto eK
	}
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn1062(m, gm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn1062(m, gn)
	a = m.M
	b = m.StepsLeft
	goto ey
ez:
	op = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)))))
	if op != 0 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	goto eA
eL:
	gp = 1
	oq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bd))), base.Ui32(gp)))
	if oq == gp {
		goto eN
	}
eO:
	goto eM
eN:
	m.StepsLeft = b - 1
	or = Fn2964(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, or)
	a = m.M
	b = m.StepsLeft
	goto eO
eB:
	m.StepsLeft = b - 1
	os = Fn2131(m, gr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, os)
	a = m.M
	b = m.StepsLeft
	goto eC
dz:
	ou = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cv))), base.Ui32(int32(1))))
	goto dA
eP:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	ow = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ox = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+84))
	if uint32(oz) <= uint32(ow) {
		goto eP
	}
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1062(m, gv)
	a = m.M
	b = m.StepsLeft
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn2133(m, gy)
	a = m.M
	b = m.StepsLeft
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn2133(m, gz)
	a = m.M
	b = m.StepsLeft
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn2133(m, gA)
	a = m.M
	b = m.StepsLeft
	goto dM
dN:
	m.StepsLeft = b - 1
	oI = Fn2131(m, gB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oI)
	a = m.M
	b = m.StepsLeft
	goto dO
dx:
	m.StepsLeft = b - 1
	oJ = Fn2131(m, gE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oJ)
	a = m.M
	b = m.StepsLeft
	goto dy
du:
	m.StepsLeft = b - 1
	oK = Fn2131(m, gG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oK)
	a = m.M
	b = m.StepsLeft
	goto dv
bV:
	m.StepsLeft = b - 1
	oT = Fn2969(m, gJ, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oT
	m.StepsLeft = b - 1
	j = Fn1061(m, 156)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto eQ
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ph = 1
	*(*uint8)(unsafe.Add(a, uint32(pg)+73)) = uint8(ph)
	ha = c + 20
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	if hb != 0 {
		goto eR
	}
eS:
	z = x
	goto a
eQ:
	gK = 20
	gL = c + gK
	bi = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+5)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = bi
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ak
	oU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = oU
	m.StepsLeft = b - 1
	Fn2609(m, j+gK, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+152)) = bi
	N = 4
	*(*int64)(unsafe.Add(a, uint32(j)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+128)) = 8
	*(*int64)(unsafe.Add(a, uint32(j)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = ak
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bi
	gN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = gM
	if gN != 0 {
		goto eT
	}
	gO = gM
eU:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	m.StepsLeft = b - 1
	Fn3234(m, j, gO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = j
	oX = 0
	oY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(int32(1))))
	gP = c + 176
	oZ = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if oZ == oX {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	gQ = -2
	ah = *(*int32)(unsafe.Add(a, uint32(gP)))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	gR = cA * -1640531527
	if uint32(gR) <= 1 {
		goto eV
	}
	bj = gR & gQ
eW:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	bk = int32(uint32(bj) >> (uint(gS) % 32))
	cB = *(*int32)(unsafe.Add(a, uint32(at+bk<<2)))
	if cB == 0 {
		goto n
	}
	gT = 32 - gS
	if at != 0 {
		goto eX
	}
	gU = 0
eY:
	cC = at + gU<<2
	if bj == cB&-2 {
		goto eZ
	}
e0:
	gV = -1
	gW = int32(int64(gV<<(uint(gT)%32)) ^ int64(gV))
	gX = gW & (bk + 1)
	gY = *(*int32)(unsafe.Add(a, uint32(at+gX<<2)))
	if gY == 0 {
		goto n
	}
	bl = gX
	cD = gY
	cE = 2
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == cD&-2 {
		goto e2
	}
e3:
	gZ = (bl + cE) & gW
	g0 = *(*int32)(unsafe.Add(a, uint32(at+gZ<<2)))
	if g0 != 0 {
		bl = gZ
		cD = g0
		cE = cE + 1
		goto e1
	}
n:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.StepsLeft = b - 1
	oV = Fn2131(m, gN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oV)
	a = m.M
	b = m.StepsLeft
	oW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gO = oW
	goto eU
e4:
	*(*int32)(unsafe.Add(a, uint32(l8))) = g6
	bm = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bm != 0 {
		goto e5
	}
e6:
	g8 = c + 20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	if g9 != 0 {
		goto e7
	}
e8:
	z = 1
	goto a
eV:
	bj = gQ
	goto eW
eX:
	gU = int32(1) << (uint(gT) % 32)
	goto eY
U:
	if uint32(g2) <= 1 {
		goto n
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(cC+g1<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	ai = o2 - 1
	g3 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(ai) < uint32(g3) {
		goto e9
	}
	m.StepsLeft = b - 1
	Fn10874(m, ai, g3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	o0 = *(*int32)(unsafe.Add(a, uint32(cC+bk<<3)))
	if o0 == cA {
		g1 = bk
		g2 = cB
		goto U
	}
	goto e0
e2:
	o1 = *(*int32)(unsafe.Add(a, uint32(cC+bl<<3)))
	if o1 == cA {
		g1 = bl
		g2 = cD
		goto U
	}
	goto e3
fa:
	m.StepsLeft = b - 1
	Fn10874(m, ai, g5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	o3 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	o4 = 0
	o5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o3+ai<<2))), base.Ui32(o4), base.Ui32(ah)))
	if o5 != 0 {
		goto fc
	}
	g6 = ah
fd:
	goto e4
fc:
	o6 = 0
	o7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if o7 == o6 {
		goto fb
	}
	g4 = 1
	o8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(g4)))
	if o8 == g4 {
		goto fe
	}
ff:
	g5 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if uint32(g5) <= uint32(ai) {
		goto fa
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	pb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pa+ai<<2)))))
	g6 = pb
	goto fd
fe:
	m.StepsLeft = b - 1
	o9 = Fn2964(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o9)
	a = m.M
	b = m.StepsLeft
	goto ff
e5:
	pc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	if pc != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	goto e6
fg:
	g7 = 1
	pd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bm))), base.Ui32(g7)))
	if pd == g7 {
		goto fi
	}
fj:
	goto fh
fi:
	m.StepsLeft = b - 1
	pe = Fn2964(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pe)
	a = m.M
	b = m.StepsLeft
	goto fj
e7:
	m.StepsLeft = b - 1
	pf = Fn2131(m, g9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pf)
	a = m.M
	b = m.StepsLeft
	goto e8
eR:
	m.StepsLeft = b - 1
	pi = Fn2131(m, hb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pi)
	a = m.M
	b = m.StepsLeft
	goto eS
bW:
	m.StepsLeft = b - 1
	pl = Fn2131(m, he)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, pl)
	a = m.M
	b = m.StepsLeft
	goto bX
bD:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+368))
	pm = *(*int32)(unsafe.Add(a, uint32(bn)+140))
	pn = *(*int32)(unsafe.Add(a, uint32(bn)+144))
	*(*int32)(unsafe.Add(a, uint32(pm+pn<<2))) = hf
	po = *(*int32)(unsafe.Add(a, uint32(bn)+144))
	*(*int32)(unsafe.Add(a, uint32(bn)+144)) = po + 1
	*(*int32)(unsafe.Add(a, uint32(A)+372)) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1062(m, hg)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, hi)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn1062(m, hk)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1062(m, hn)
	a = m.M
	b = m.StepsLeft
	goto bU
bt:
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1062(m, hr)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1062(m, hs)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(E)+48)))
	ht = int32(1) << (uint(32-pr) % 32)
	cG = bo
	cH = ht<<2 + bo + 8
	hu = ht
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ps = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(ps) < 2 {
		goto V
	}
	hv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if hv == 5 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, hv)
	a = m.M
	b = m.StepsLeft
V:
	hw = hu - 1
	if hw != 0 {
		cG = cG + 4
		cH = cH + 20
		hu = hw
		goto fk
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto bC
aW:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+416)))
	hx = int32(1) << (uint(32-pt) % 32)
	bq = hx<<2 + bp + 20
	cJ = bp
	hy = hx
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(pu) < 2 {
		goto W
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bq-12)))
	if bq == hz {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
W:
	hA = hy - 1
	if hA != 0 {
		bq = bq + 84
		cJ = cJ + 4
		hy = hA
		goto fl
	}
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, hE)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, hF)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, hG)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, hH)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1062(m, hI)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, hJ)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1062(m, hL)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1062(m, hN)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2133(m, hP)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn2133(m, hQ)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2133(m, hR)
	a = m.M
	b = m.StepsLeft
	goto bn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = hS
	hU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = hT
	if hU != 0 {
		goto fm
	}
	hV = hT
fn:
	if hV == 0 {
		goto fo
	}
fp:
	pH = *(*int32)(unsafe.Add(a, uint32(l)+36))
	pI = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = pH + (av - pI)
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, av)
	a = m.M
	b = m.StepsLeft
	pJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if pJ != 0 {
		goto D
	}
	goto bo
fm:
	m.StepsLeft = b - 1
	Fn2133(m, hU)
	a = m.M
	b = m.StepsLeft
	pG = *(*int32)(unsafe.Add(a, uint32(l)))
	hV = pG
	goto fn
fo:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto fp
bp:
	aw = l + 8
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = hW
	hY = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = hX
	if hY != 0 {
		goto fr
	}
	hZ = hX
fs:
	if hZ == 0 {
		goto ft
	}
fu:
	pM = *(*int32)(unsafe.Add(a, uint32(l)+36))
	pN = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = pM + (ax - pN)
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ax)
	a = m.M
	b = m.StepsLeft
	pO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if pO != 0 {
		goto fq
	}
	goto bq
fr:
	m.StepsLeft = b - 1
	Fn2133(m, hY)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(aw)))
	hZ = pL
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	goto fu
br:
	ay = l + 16
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = h0
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = h1
	if h2 != 0 {
		goto fw
	}
	h3 = h1
fx:
	if h3 == 0 {
		goto fy
	}
fz:
	pR = *(*int32)(unsafe.Add(a, uint32(l)+36))
	pS = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = pR + (az - pS)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, az)
	a = m.M
	b = m.StepsLeft
	pT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if pT != 0 {
		goto fv
	}
	goto bs
fw:
	m.StepsLeft = b - 1
	Fn2133(m, h2)
	a = m.M
	b = m.StepsLeft
	pQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	h3 = pQ
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	goto fz
}
func Fn3133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ed, a0, ee, am, a1, mb, mc, av, ef, a2, md, me, a3, a4, eg, mf int32
	var d, mg, eh, mh, ei, mi, ej, mj, ek, mk, aw, el, ml, em, mm, a5 int32
	var en, mn, eo, mo, a6, ep, mp, eq, mq, er, mr, es, ms, et, mt, eu int32
	var mu, ev, mv, ew, mw, a7, ex, mx, ey, my, a8, ez, mz, eA, mA, a9 int32
	var eB, mB, eC, mC, ba, eD, mD, eE, mE, bb, eF, mF, eG, mG, eH, mH int32
	var bc, eI, mI, eJ, mJ, bd, eK, mK, eL, mL, be, eM, eN, r, bf, mM int32
	var bg, mN, bh, eO, eP, eQ, eR, eS, eT, s, bi, mO, bj, mP, bk, eU int32
	var eV, eW, eX, eY, mQ, eZ, e0, t, bl, mR, bm, mS, bn, e1, e2, e3 int32
	var e4, e5, mT, e6, mU, bo, e7, e8, u, bp, mV, bq, mW, br, e9, fa int32
	var fb, fc, fd, mX, fe, ff, v, bs, mY, bt, mZ, bu, fg, fh, fi, fj int32
	var fk, m0, m1, m2, m3, fl, ax, fm, m4, bv, fn, m5, m6, n, an, f int32
	var fo, m7, fp, m8, fq, fr, ay, m9, na, nb, fs, nc, nd, ne, nf, ft int32
	var ng, nh, ni, nj, nk, nl, fu, az, fv, fw, fx, fy, nm, nn, no, bw int32
	var np, nq, nr, fz, fA, aA, ns, nt, nu, fB, nv, nw, nx, ny, fC, nz int32
	var nA, nB, nC, fD, g, h, fE, ao, fF, aB, bx, ap, aC, nD, nE, nF int32
	var fG, o, p, nG, k, by, i, nH, w, aq, bz, nI, nJ, aD, fH, bA int32
	var nK, nL, bB, bC, fI, nM, nN, fJ, nO, nP, fK, nQ, nR, nS, nT, nU int32
	var nV, nW, nX, nY, nZ, n0, n1, fL, n2, fM, n3, fN, n4, n5, fO, n6 int32
	var n7, n8, bD, n9, oa, ob, e, bE, oc, od, ar, fP, bF, fQ, aE, oe int32
	var aF, of, fR, og, as, aG, x, oh, oi, oj, ok, fS, ol, om, on, oo int32
	var op, oq, fT, fU, fV, fW, or, aH, bG, os, ot, fX, aI, ou, ov, ow int32
	var fY, ox, oy, oz, oA, fZ, oB, oC, f0, oD, y, bH, oE, oF, oG, oH int32
	var oI, f1, oJ, at, aJ, z, oK, oL, oM, oN, f2, oO, oP, oQ, oR, oS int32
	var oT, f3, f4, f5, f6, oU, aK, bI, oV, oW, f7, aL, oX, oY, oZ, f8 int32
	var o0, o1, o2, o3, f9, o4, o5, ga, o6, A, l, o7, gb, aM, o8, gc int32
	var o9, pa, pb, pc, pd, gd, ge, pe, gf, pf, pg, ph, pi, pj, gg, gh int32
	var pk, pl, pm, pn, gi, gj, j, bJ, gk, aN, po, gl, pp, pq, pr, ps int32
	var pt, gm, gn, pu, gp, pv, pw, px, py, pz, gq, gr, pA, pB, bK, gs int32
	var aO, B, gt, gu, gv, gw, pC, pD, pE, bL, pF, au, pG, pH, pI, pJ int32
	var bM, aP, gx, pK, gy, aQ, bN, gz, pL, gA, pM, pN, gB, pO, q, pP int32
	var bO, pQ, gC, bP, pR, pS, gD, gE, pT, gF, pU, pV, gG, aR, pW, aS int32
	var pX, pY, pZ, gH, p0, gI, p1, gJ, p2, aT, gK, p3, gL, p4, bQ, gM int32
	var p5, gN, p6, bR, gO, p7, gP, p8, bS, gQ, p9, gR, qa, bT, gS, qb int32
	var gT, qc, bU, gU, gV, C, bV, qd, bW, qe, bX, gW, gX, gY, gZ, g0 int32
	var g1, D, bY, qf, bZ, qg, b0, g2, g3, g4, g5, g6, g7, E, b1, qh int32
	var b2, qi, b3, g8, g9, ha, hb, hc, hd, F, b4, qj, b5, qk, b6, he int32
	var hf, hg, hh, hi, ql, hj, qm, b7, hk, qn, hl, qo, hm, qp, b8, hn int32
	var qq, ho, qr, hp, qs, hq, qt, hr, qu, hs, qv, ht, qw, hu, qx, aU int32
	var hv, qy, hw, qz, b9, hx, qA, hy, qB, hz, qC, hA, qD, qE, qF, hB int32
	var hC, G, ca, qG, cb, qH, cc, hD, hE, hF, hG, hH, qI, hI, qJ, cd int32
	var hJ, qK, hK, qL, ce, hL, qM, hM, hN, H, cf, qN, cg, qO, ch, hO int32
	var hP, hQ, hR, hS, qP, hT, qQ, ci, hU, qR, hV, qS, cj, hW, qT, hX int32
	var qU, hY, qV, ck, hZ, qW, h0, qX, cl, h1, qY, h2, qZ, cm, h3, q0 int32
	var h4, q1, h5, q2, h6, q3, aV, h7, q4, h8, q5, h9, q6, aW, ia, q7 int32
	var ib, q8, ic, q9, aX, id, ie, I, cn, ra, co, rb, cp, ig, ih, ii int32
	var ij, ik, rc, il, rd, im, re, in, rf, io, rg, aY, ip, rh, iq, ri int32
	var cq, rj, rk, ir, rl, is, rm, cr, it, rn, iu, ro, iv, rp, cs, iw int32
	var ix, J, ct, rq, cu, rr, cv, iy, iz, iA, iB, iC, rs, iD, rt, cw int32
	var iE, ru, iF, rv, iG, rw, aZ, iH, rx, iI, ry, iJ, rz, cx, iK, rA int32
	var iL, rB, cy, iM, rC, iN, rD, cz, iO, rE, iP, rF, cA, iQ, rG, iR int32
	var rH, cB, iS, rI, iT, rJ, cC, iU, rK, iV, rL, iW, rM, iX, rN, iY int32
	var rO, iZ, rP, i0, i1, K, cD, rQ, cE, rR, cF, i2, i3, i4, i5, i6 int32
	var i7, L, cG, rS, cH, rT, cI, i8, i9, ja, jb, jc, jd, N, cJ, rU int32
	var cK, rV, cL, je, jf, jg, jh, ji, jj, O, cM, rW, cN, rX, cO, jk int32
	var jl, jm, jn, jo, jp, P, cP, rY, cQ, rZ, cR, jq, jr, js, jt, ju int32
	var jv, Q, cS, r0, cT, r1, cU, jw, jx, jy, jz, jA, jB, R, cV, r2 int32
	var cW, r3, cX, jC, jD, jE, jF, jG, jH, S, cY, r4, cZ, r5, c0, jI int32
	var jJ, jK, jL, jM, jN, T, c1, r6, c2, r7, c3, jO, jP, jQ, jR, jS int32
	var jT, U, c4, r8, c5, r9, c6, jU, jV, jW, jX, jY, jZ, V, c7, sa int32
	var c8, sb, c9, j0, j1, j2, j3, j4, j5, W, da, sc, db, sd, dc, j6 int32
	var j7, j8, j9, ka, kb, X, dd, se, de, sf, df, kc, kd, ke, kf, kg int32
	var kh, Y, dg, sg, dh, sh, di, ki, kj, kk, kl, km, kn, Z, dj, si int32
	var dk, sj, dl, ko, kp, kq, kr, ks, kt, aa, dm, sk, dn, sl, do, ku int32
	var kv, kw, kx, ky, kz, ab, dp, sm, dq, sn, dr, kA, kB, kC, kD, kE int32
	var kF, ac, ds, so, dt, sp, du, kG, kH, kI, kJ, kK, kL, ad, dv, sq int32
	var dw, sr, dx, kM, kN, kO, kP, kQ, kR, ae, dy, ss, dz, st, dA, kS int32
	var kT, kU, kV, kW, kX, af, dB, su, dC, sv, dD, kY, kZ, k0, k1, k2 int32
	var k3, ag, dE, sw, dF, sx, dG, k4, k5, k6, k7, k8, k9, ah, dH, sy int32
	var dI, sz, dJ, la, lb, lc, ld, le, lf, ai, dK, sA, dL, sB, dM, lg int32
	var lh, li, lj, lk, ll, aj, dN, sC, dO, sD, dP, lm, ln, lo, lp, lq int32
	var lr, ak, dQ, sE, dR, sF, dS, ls, lt, lu, lv, lw, sG, lx, sH, dT int32
	var ly, sI, lz, sJ, dU, lA, sK, lB, sL, dV, lC, sM, lD, sN, dW, lE int32
	var sO, lF, sP, dX, lG, sQ, lH, sR, dY, lI, sS, lJ, sT, dZ, lK, sU int32
	var lL, sV, d0, lM, sW, lN, sX, d1, lO, sY, lP, sZ, d2, lQ, s0, lR int32
	var s1, d3, lS, s2, lT, s3, d4, lU, s4, lV, s5, d5, lW, s6, lX, s7 int32
	var d6, lY, s8, lZ, s9, d7, l2, ta, l3, tb, d8, l4, l5, al, d9, tc int32
	var ea, td, eb, l6, l7, l8, l9, c, ec, te, tf, ma int32
	var tg, th, ti float64
	ed = m.G0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(a0) <= 99 {
		goto bC
	}
	ma = 1
bD:
	m.G0 = ed
	m.StepsLeft = b
	return ma
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0 + 1
	ee = l0 + a0<<2
	*(*int32)(unsafe.Add(a, uint32(ee)+20)) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if a1 == 0 {
		goto bE
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a1)+104))
	*(*int32)(unsafe.Add(a, uint32(a1)+104)) = mc + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if a2 == 0 {
		a3 = ef
		a4 = av
		goto w
	}
	md = *(*int32)(unsafe.Add(a, uint32(a2)+104))
	me = *(*int32)(unsafe.Add(a, uint32(a2)+108))
	if uint32(me) <= uint32(md) {
		eg = av
		goto bF
	}
	a3 = ef
	a4 = av
w:
	if uint32(a3) < uint32(ed) {
		goto bG
	}
	eg = a4
bF:
	mf = 1
	*(*uint8)(unsafe.Add(a, uint32(eg)+72)) = uint8(mf)
	c = 0
a:
	ec = *(*int32)(unsafe.Add(a, uint32(am)+100))
	if ec != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(ee+20))) = -1
	tf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = tf - 1
	ma = c
	goto bD
bG:
	d = 1
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch mg - 1001 {
	case 0, 12, 23, 29, 30, 31, 33, 34, 35, 37, 39, 40, 41, 42, 43, 44, 54, 55, 71, 72, 79, 88, 91, 107:
		c = d
		goto a
	case 1:
		goto bJ
	case 2:
		goto bK
	case 3:
		goto bL
	case 4:
		goto bM
	case 5:
		goto bN
	case 6:
		goto bO
	case 7:
		goto bP
	case 8:
		goto bQ
	case 9:
		goto bR
	case 10:
		goto bS
	case 11:
		goto bT
	case 13:
		goto bU
	case 14:
		goto bV
	case 15:
		goto bW
	case 16:
		goto bX
	case 17:
		goto bY
	case 18:
		goto bZ
	case 19:
		goto b0
	case 20:
		goto b1
	case 21:
		goto b2
	case 22:
		goto b3
	case 24:
		goto b4
	case 25:
		goto b5
	case 26:
		goto b6
	case 27:
		goto b7
	case 28:
		goto b8
	case 32:
		goto b9
	case 36:
		goto ca
	case 38:
		goto cb
	case 45:
		goto cc
	case 46:
		goto cd
	case 47:
		goto ce
	case 48:
		goto cf
	case 49:
		goto cg
	case 50:
		goto ch
	case 51:
		goto ci
	case 52:
		goto cj
	case 53:
		goto ck
	case 56:
		goto cl
	case 57:
		goto cm
	case 58:
		goto cn
	case 59:
		goto co
	case 60:
		goto cp
	case 61:
		goto cq
	case 62:
		goto cr
	case 63:
		goto cs
	case 64:
		goto ct
	case 65:
		goto cu
	case 66:
		goto cv
	case 67:
		goto cw
	case 68:
		goto cx
	case 69:
		goto cy
	case 70:
		goto cz
	case 73:
		goto cA
	case 74:
		goto cB
	case 75:
		goto cC
	case 76:
		goto cD
	case 77:
		goto cE
	case 78:
		goto cF
	case 80:
		goto cG
	case 81:
		goto cH
	case 82:
		goto cI
	case 83:
		goto cJ
	case 84:
		goto cK
	case 85:
		goto cL
	case 86:
		goto cM
	case 87:
		goto cN
	case 89:
		goto cO
	case 90:
		goto cP
	case 92:
		goto cQ
	case 93:
		goto cR
	case 94:
		goto cS
	case 95:
		goto cT
	case 96:
		goto cU
	case 97:
		goto cV
	case 98:
		goto cW
	case 99:
		goto cX
	case 100:
		goto cY
	case 101:
		goto cZ
	case 102:
		goto c0
	case 103:
		goto c1
	case 104:
		goto c2
	case 105:
		goto c3
	case 106:
		goto c4
	case 108:
		goto c5
	case 109:
		goto c6
	case 110:
		goto c7
	case 111:
		goto c8
	case 112:
		goto c9
	case 113:
		goto da
	case 114:
		goto db
	case 115:
		goto dc
	case 116:
		goto dd
	case 117:
		goto de
	case 118:
		goto df
	case 119:
		goto dg
	case 120:
		goto dh
	case 121:
		goto di
	case 122:
		goto dj
	case 123:
		goto dk
	case 124:
		goto dl
	case 125:
		goto dm
	case 126:
		goto dn
	case 127:
		goto do
	case 128:
		goto dp
	case 129:
		goto dq
	case 130:
		goto dr
	case 131:
		goto ds
	case 132:
		goto dt
	case 133:
		goto du
	case 134:
		goto dv
	case 135:
		goto dw
	case 136:
		goto dx
	case 137:
		goto dy
	case 138:
		goto dz
	case 139:
		goto dA
	case 140:
		goto dB
	case 141:
		goto dC
	case 142:
		goto dD
	case 143:
		goto dE
	case 144:
		goto dF
	case 145:
		goto dG
	case 146:
		goto dH
	case 147:
		goto dI
	case 148:
		goto dJ
	case 149:
		goto dK
	case 150:
		goto dL
	case 151:
		goto dM
	case 152:
		goto dN
	case 153:
		goto dO
	case 154:
		goto dP
	case 155:
		goto dQ
	case 156:
		goto dR
	case 157:
		goto dS
	case 158:
		goto dT
	case 159:
		goto dU
	case 160:
		goto dV
	case 161:
		goto dW
	case 162:
		goto dX
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604618
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	mb = *(*int32)(unsafe.Add(a, uint32(am)+92))
	a3 = mb
	a4 = am
	goto w
bK:
	l4 = l1 + 16
	l5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l5 != 0 {
		goto dY
	}
	l8 = l4
dZ:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l8
	l9 = 1
d0:
	c = l9
	goto a
dX:
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ta = Fn3133(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if ta != 0 {
		goto x
	}
	d8 = 0
y:
	c = d8
	goto a
dW:
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lY == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	s8 = Fn3133(m, l0, lY)
	a = m.M
	b = m.StepsLeft
	if s8 != 0 {
		goto z
	}
	d7 = 0
A:
	c = d7
	goto a
dV:
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lW == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	s6 = Fn3133(m, l0, lW)
	a = m.M
	b = m.StepsLeft
	if s6 != 0 {
		goto B
	}
	d6 = 0
C:
	c = d6
	goto a
dU:
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lU == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	s4 = Fn3133(m, l0, lU)
	a = m.M
	b = m.StepsLeft
	if s4 != 0 {
		goto D
	}
	d5 = 0
E:
	c = d5
	goto a
dT:
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lS == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	s2 = Fn3133(m, l0, lS)
	a = m.M
	b = m.StepsLeft
	if s2 != 0 {
		goto F
	}
	d4 = 0
G:
	c = d4
	goto a
dS:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lQ == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	s0 = Fn3133(m, l0, lQ)
	a = m.M
	b = m.StepsLeft
	if s0 != 0 {
		goto H
	}
	d3 = 0
I:
	c = d3
	goto a
dR:
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lO == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	sY = Fn3133(m, l0, lO)
	a = m.M
	b = m.StepsLeft
	if sY != 0 {
		goto J
	}
	d2 = 0
K:
	c = d2
	goto a
dQ:
	lM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lM == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	sW = Fn3133(m, l0, lM)
	a = m.M
	b = m.StepsLeft
	if sW != 0 {
		goto L
	}
	d1 = 0
M:
	c = d1
	goto a
dP:
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lK == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	sU = Fn3133(m, l0, lK)
	a = m.M
	b = m.StepsLeft
	if sU != 0 {
		goto N
	}
	d0 = 0
O:
	c = d0
	goto a
dO:
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lI == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	sS = Fn3133(m, l0, lI)
	a = m.M
	b = m.StepsLeft
	if sS != 0 {
		goto P
	}
	dZ = 0
Q:
	c = dZ
	goto a
dN:
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lG == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	sQ = Fn3133(m, l0, lG)
	a = m.M
	b = m.StepsLeft
	if sQ != 0 {
		goto R
	}
	dY = 0
S:
	c = dY
	goto a
dM:
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lE == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	sO = Fn3133(m, l0, lE)
	a = m.M
	b = m.StepsLeft
	if sO != 0 {
		goto T
	}
	dX = 0
U:
	c = dX
	goto a
dL:
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lC == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	sM = Fn3133(m, l0, lC)
	a = m.M
	b = m.StepsLeft
	if sM != 0 {
		goto V
	}
	dW = 0
W:
	c = dW
	goto a
dK:
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lA == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	sK = Fn3133(m, l0, lA)
	a = m.M
	b = m.StepsLeft
	if sK != 0 {
		goto X
	}
	dV = 0
Y:
	c = dV
	goto a
dJ:
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ly == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	sI = Fn3133(m, l0, ly)
	a = m.M
	b = m.StepsLeft
	if sI != 0 {
		goto Z
	}
	dU = 0
aa:
	c = dU
	goto a
dI:
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lw == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	sG = Fn3133(m, l0, lw)
	a = m.M
	b = m.StepsLeft
	if sG != 0 {
		goto ab
	}
	dT = 0
ac:
	c = dT
	goto a
dH:
	lq = l1 + 16
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lr != 0 {
		goto d1
	}
	lu = lq
d2:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = lu
	lv = 1
d3:
	c = lv
	goto a
dG:
	lk = l1 + 16
	ll = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ll != 0 {
		goto d4
	}
	lo = lk
d5:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = lo
	lp = 1
d6:
	c = lp
	goto a
dF:
	le = l1 + 16
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if lf != 0 {
		goto d7
	}
	li = le
d8:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = li
	lj = 1
d9:
	c = lj
	goto a
dE:
	k8 = l1 + 16
	k9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k9 != 0 {
		goto ea
	}
	lc = k8
eb:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = lc
	ld = 1
ec:
	c = ld
	goto a
dD:
	k2 = l1 + 16
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k3 != 0 {
		goto ed
	}
	k6 = k2
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k6
	k7 = 1
ef:
	c = k7
	goto a
dC:
	kW = l1 + 16
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kX != 0 {
		goto eg
	}
	k0 = kW
eh:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k0
	k1 = 1
ei:
	c = k1
	goto a
dB:
	kQ = l1 + 16
	kR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kR != 0 {
		goto ej
	}
	kU = kQ
ek:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kU
	kV = 1
el:
	c = kV
	goto a
dA:
	kK = l1 + 16
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kL != 0 {
		goto em
	}
	kO = kK
en:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kO
	kP = 1
eo:
	c = kP
	goto a
dz:
	kE = l1 + 16
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kF != 0 {
		goto ep
	}
	kI = kE
eq:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kI
	kJ = 1
er:
	c = kJ
	goto a
dy:
	ky = l1 + 16
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kz != 0 {
		goto es
	}
	kC = ky
et:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kC
	kD = 1
eu:
	c = kD
	goto a
dx:
	ks = l1 + 16
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kt != 0 {
		goto ev
	}
	kw = ks
ew:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kw
	kx = 1
ex:
	c = kx
	goto a
dw:
	km = l1 + 16
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kn != 0 {
		goto ey
	}
	kq = km
ez:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kq
	kr = 1
eA:
	c = kr
	goto a
dv:
	kg = l1 + 16
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kh != 0 {
		goto eB
	}
	kk = kg
eC:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = kk
	kl = 1
eD:
	c = kl
	goto a
du:
	ka = l1 + 16
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kb != 0 {
		goto eE
	}
	ke = ka
eF:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ke
	kf = 1
eG:
	c = kf
	goto a
dt:
	j4 = l1 + 16
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j5 != 0 {
		goto eH
	}
	j8 = j4
eI:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j8
	j9 = 1
eJ:
	c = j9
	goto a
ds:
	jY = l1 + 16
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jZ != 0 {
		goto eK
	}
	j2 = jY
eL:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j2
	j3 = 1
eM:
	c = j3
	goto a
dr:
	jS = l1 + 16
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jT != 0 {
		goto eN
	}
	jW = jS
eO:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jW
	jX = 1
eP:
	c = jX
	goto a
dq:
	jM = l1 + 16
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jN != 0 {
		goto eQ
	}
	jQ = jM
eR:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jQ
	jR = 1
eS:
	c = jR
	goto a
dp:
	jG = l1 + 16
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jH != 0 {
		goto eT
	}
	jK = jG
eU:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jK
	jL = 1
eV:
	c = jL
	goto a
do:
	jA = l1 + 16
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jB != 0 {
		goto eW
	}
	jE = jA
eX:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jE
	jF = 1
eY:
	c = jF
	goto a
dn:
	ju = l1 + 16
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jv != 0 {
		goto eZ
	}
	jy = ju
e0:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jy
	jz = 1
e1:
	c = jz
	goto a
dm:
	jo = l1 + 16
	jp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jp != 0 {
		goto e2
	}
	js = jo
e3:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = js
	jt = 1
e4:
	c = jt
	goto a
dl:
	ji = l1 + 16
	jj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jj != 0 {
		goto e5
	}
	jm = ji
e6:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jm
	jn = 1
e7:
	c = jn
	goto a
dk:
	jc = l1 + 16
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jd != 0 {
		goto e8
	}
	jg = jc
e9:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = jg
	jh = 1
fa:
	c = jh
	goto a
dj:
	i6 = l1 + 16
	i7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i7 != 0 {
		goto fb
	}
	ja = i6
fc:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ja
	jb = 1
fd:
	c = jb
	goto a
di:
	i0 = l1 + 16
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i1 != 0 {
		goto fe
	}
	i4 = i0
ff:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = i4
	i5 = 1
fg:
	c = i5
	goto a
dh:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iZ == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rP = Fn3133(m, l0, iZ)
	a = m.M
	b = m.StepsLeft
	if rP != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
dg:
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iY == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rO = Fn3133(m, l0, iY)
	a = m.M
	b = m.StepsLeft
	if rO != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
df:
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iX == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rN = Fn3133(m, l0, iX)
	a = m.M
	b = m.StepsLeft
	if rN != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
de:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iW == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rM = Fn3133(m, l0, iW)
	a = m.M
	b = m.StepsLeft
	if rM != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
dd:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iV == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rL = Fn3133(m, l0, iV)
	a = m.M
	b = m.StepsLeft
	if rL != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
dc:
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iU == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rK = Fn3133(m, l0, iU)
	a = m.M
	b = m.StepsLeft
	if rK != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
db:
	iS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iS == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	rI = Fn3133(m, l0, iS)
	a = m.M
	b = m.StepsLeft
	if rI != 0 {
		goto ad
	}
	cC = 0
ae:
	c = cC
	goto a
da:
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iQ == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	rG = Fn3133(m, l0, iQ)
	a = m.M
	b = m.StepsLeft
	if rG != 0 {
		goto af
	}
	cB = 0
ag:
	c = cB
	goto a
c9:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iO == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	rE = Fn3133(m, l0, iO)
	a = m.M
	b = m.StepsLeft
	if rE != 0 {
		goto ah
	}
	cA = 0
ai:
	c = cA
	goto a
c8:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iM == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	rC = Fn3133(m, l0, iM)
	a = m.M
	b = m.StepsLeft
	if rC != 0 {
		goto aj
	}
	cz = 0
ak:
	c = cz
	goto a
c7:
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iK == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	rA = Fn3133(m, l0, iK)
	a = m.M
	b = m.StepsLeft
	if rA != 0 {
		goto al
	}
	cy = 0
am:
	c = cy
	goto a
c6:
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iI == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	ry = Fn3133(m, l0, iI)
	a = m.M
	b = m.StepsLeft
	if ry != 0 {
		goto an
	}
	cx = 0
ao:
	c = cx
	goto a
c5:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iH == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rx = Fn3133(m, l0, iH)
	a = m.M
	b = m.StepsLeft
	if rx != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
c4:
	iE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iE == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	ru = Fn3133(m, l0, iE)
	a = m.M
	b = m.StepsLeft
	if ru != 0 {
		goto ap
	}
	aZ = 0
j:
	c = aZ
	goto a
c3:
	iC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iC == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	rs = Fn3133(m, l0, iC)
	a = m.M
	b = m.StepsLeft
	if rs != 0 {
		goto aq
	}
	cw = 0
ar:
	c = cw
	goto a
c2:
	iw = l1 + 16
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ix != 0 {
		goto fh
	}
	iA = iw
fi:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = iA
	iB = 1
fj:
	c = iB
	goto a
c1:
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iu == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	ro = Fn3133(m, l0, iu)
	a = m.M
	b = m.StepsLeft
	if ro != 0 {
		goto as
	}
	cs = 0
at:
	c = cs
	goto a
c0:
	it = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if it == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rn = Fn3133(m, l0, it)
	a = m.M
	b = m.StepsLeft
	if rn != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cZ:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ir == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	rl = Fn3133(m, l0, ir)
	a = m.M
	b = m.StepsLeft
	if rl != 0 {
		goto au
	}
	cr = 0
av:
	c = cr
	goto a
cY:
	rj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	rk = Fn3133(m, l0, rj)
	a = m.M
	b = m.StepsLeft
	c = rk
	goto a
cX:
	ip = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ip == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	rh = Fn3133(m, l0, ip)
	a = m.M
	b = m.StepsLeft
	if rh != 0 {
		goto aw
	}
	cq = 0
ax:
	c = cq
	goto a
cW:
	im = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if im == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	re = Fn3133(m, l0, im)
	a = m.M
	b = m.StepsLeft
	if re != 0 {
		goto ay
	}
	aY = 0
k:
	c = aY
	goto a
cV:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if il == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rd = Fn3133(m, l0, il)
	a = m.M
	b = m.StepsLeft
	if rd != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cU:
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ik == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	rc = Fn3133(m, l0, ik)
	a = m.M
	b = m.StepsLeft
	if rc != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cT:
	id = l1 + 16
	ie = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ie != 0 {
		goto fk
	}
	ii = id
fl:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ii
	ij = 1
fm:
	c = ij
	goto a
cS:
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ia == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	q7 = Fn3133(m, l0, ia)
	a = m.M
	b = m.StepsLeft
	if q7 != 0 {
		goto az
	}
	aX = 0
l:
	c = aX
	goto a
cR:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h7 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	q4 = Fn3133(m, l0, h7)
	a = m.M
	b = m.StepsLeft
	if q4 != 0 {
		goto aA
	}
	aW = 0
m:
	c = aW
	goto a
cQ:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h4 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	q1 = Fn3133(m, l0, h4)
	a = m.M
	b = m.StepsLeft
	if q1 != 0 {
		goto aB
	}
	aV = 0
n:
	c = aV
	goto a
cP:
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h3 == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	q0 = Fn3133(m, l0, h3)
	a = m.M
	b = m.StepsLeft
	if q0 != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cO:
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h1 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	qY = Fn3133(m, l0, h1)
	a = m.M
	b = m.StepsLeft
	if qY != 0 {
		goto aC
	}
	cm = 0
aD:
	c = cm
	goto a
cN:
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hZ == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	qW = Fn3133(m, l0, hZ)
	a = m.M
	b = m.StepsLeft
	if qW != 0 {
		goto aE
	}
	cl = 0
aF:
	c = cl
	goto a
cM:
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hX == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	qU = Fn3133(m, l0, hX)
	a = m.M
	b = m.StepsLeft
	if qU != 0 {
		goto aG
	}
	ck = 0
aH:
	c = ck
	goto a
cL:
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hW == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qT = Fn3133(m, l0, hW)
	a = m.M
	b = m.StepsLeft
	if qT != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cK:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hU == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	qR = Fn3133(m, l0, hU)
	a = m.M
	b = m.StepsLeft
	if qR != 0 {
		goto aI
	}
	cj = 0
aJ:
	c = cj
	goto a
cJ:
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hS == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	qP = Fn3133(m, l0, hS)
	a = m.M
	b = m.StepsLeft
	if qP != 0 {
		goto aK
	}
	ci = 0
aL:
	c = ci
	goto a
cI:
	hM = l1 + 16
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hN != 0 {
		goto fn
	}
	hQ = hM
fo:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = hQ
	hR = 1
fp:
	c = hR
	goto a
cH:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hL == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qM = Fn3133(m, l0, hL)
	a = m.M
	b = m.StepsLeft
	if qM != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cG:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hJ == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	qK = Fn3133(m, l0, hJ)
	a = m.M
	b = m.StepsLeft
	if qK != 0 {
		goto aM
	}
	ce = 0
aN:
	c = ce
	goto a
cF:
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hH == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	qI = Fn3133(m, l0, hH)
	a = m.M
	b = m.StepsLeft
	if qI != 0 {
		goto aO
	}
	cd = 0
aP:
	c = cd
	goto a
cE:
	hB = l1 + 16
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hC != 0 {
		goto fq
	}
	hF = hB
fr:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = hF
	hG = 1
fs:
	c = hG
	goto a
cD:
	qE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	qF = Fn3133(m, l0, qE)
	a = m.M
	b = m.StepsLeft
	c = qF
	goto a
cC:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hA == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qD = Fn3133(m, l0, hA)
	a = m.M
	b = m.StepsLeft
	if qD != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cB:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hz == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qC = Fn3133(m, l0, hz)
	a = m.M
	b = m.StepsLeft
	if qC != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cA:
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hy == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qB = Fn3133(m, l0, hy)
	a = m.M
	b = m.StepsLeft
	if qB != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cz:
	hx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hx == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qA = Fn3133(m, l0, hx)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cy:
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hv == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	qy = Fn3133(m, l0, hv)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		goto aQ
	}
	b9 = 0
aR:
	c = b9
	goto a
cx:
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hs == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	qv = Fn3133(m, l0, hs)
	a = m.M
	b = m.StepsLeft
	if qv != 0 {
		goto aS
	}
	aU = 0
o:
	c = aU
	goto a
cw:
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hr == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qu = Fn3133(m, l0, hr)
	a = m.M
	b = m.StepsLeft
	if qu != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cv:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hq == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qt = Fn3133(m, l0, hq)
	a = m.M
	b = m.StepsLeft
	if qt != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cu:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hp == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qs = Fn3133(m, l0, hp)
	a = m.M
	b = m.StepsLeft
	if qs != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
ct:
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ho == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qr = Fn3133(m, l0, ho)
	a = m.M
	b = m.StepsLeft
	if qr != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cs:
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hn == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qq = Fn3133(m, l0, hn)
	a = m.M
	b = m.StepsLeft
	if qq != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cr:
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hl == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	qo = Fn3133(m, l0, hl)
	a = m.M
	b = m.StepsLeft
	if qo != 0 {
		goto aT
	}
	b8 = 0
aU:
	c = b8
	goto a
cq:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hk == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	qn = Fn3133(m, l0, hk)
	a = m.M
	b = m.StepsLeft
	if qn != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cp:
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hi == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	ql = Fn3133(m, l0, hi)
	a = m.M
	b = m.StepsLeft
	if ql != 0 {
		goto aV
	}
	b7 = 0
aW:
	c = b7
	goto a
co:
	hc = l1 + 16
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hd != 0 {
		goto ft
	}
	hg = hc
fu:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = hg
	hh = 1
fv:
	c = hh
	goto a
cn:
	g6 = l1 + 16
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g7 != 0 {
		goto fw
	}
	ha = g6
fx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ha
	hb = 1
fy:
	c = hb
	goto a
cm:
	g0 = l1 + 16
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g1 != 0 {
		goto fz
	}
	g4 = g0
fA:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g4
	g5 = 1
fB:
	c = g5
	goto a
cl:
	gU = l1 + 16
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gV != 0 {
		goto fC
	}
	gY = gU
fD:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = gY
	gZ = 1
fE:
	c = gZ
	goto a
ck:
	gS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gS == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	qb = Fn3133(m, l0, gS)
	a = m.M
	b = m.StepsLeft
	if qb != 0 {
		goto aX
	}
	bU = 0
aY:
	c = bU
	goto a
cj:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gQ == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	p9 = Fn3133(m, l0, gQ)
	a = m.M
	b = m.StepsLeft
	if p9 != 0 {
		goto aZ
	}
	bT = 0
a0:
	c = bT
	goto a
ci:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gO == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	p7 = Fn3133(m, l0, gO)
	a = m.M
	b = m.StepsLeft
	if p7 != 0 {
		goto a1
	}
	bS = 0
a2:
	c = bS
	goto a
ch:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gM == 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	p5 = Fn3133(m, l0, gM)
	a = m.M
	b = m.StepsLeft
	if p5 != 0 {
		goto a3
	}
	bR = 0
a4:
	c = bR
	goto a
cg:
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gK == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	p3 = Fn3133(m, l0, gK)
	a = m.M
	b = m.StepsLeft
	if p3 != 0 {
		goto a5
	}
	bQ = 0
a6:
	c = bQ
	goto a
cf:
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gH == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	p0 = Fn3133(m, l0, gH)
	a = m.M
	b = m.StepsLeft
	if p0 != 0 {
		goto a7
	}
	aT = 0
p:
	c = aT
	goto a
ce:
	pY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	pZ = Fn3133(m, l0, pY)
	a = m.M
	b = m.StepsLeft
	c = pZ
	goto a
cd:
	m6 = m.G0
	n = m6 - 416
	m.G0 = n
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if fo != 0 {
		goto fF
	}
	if an != 0 {
		goto fG
	}
fH:
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fD = nC - 2
	if fD < 0 {
		goto a8
	}
	g = fD
	h = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = g << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l0+20+fE)))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if 16 <= uint32((fF-1148)&65535) {
		goto fJ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	k = nG
fK:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(by)
	i = n + 15
	nH = m.G0
	w = nH - 48
	m.G0 = w
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+100))
	if bz == by {
		goto fL
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bz)+104))
	*(*int32)(unsafe.Add(a, uint32(bz)+104)) = nJ + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+100))
	if bA == 0 {
		bB = fH
		bC = aD
		goto a9
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bA)+104))
	nL = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	if uint32(nL) <= uint32(nK) {
		fI = aD
		goto fM
	}
	bB = fH
	bC = aD
a9:
	if uint32(bB) < uint32(w) {
		goto fN
	}
	fI = bC
fM:
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(fI)+72)) = uint8(nM)
	e = 0
b:
	bE = *(*int32)(unsafe.Add(a, uint32(aq)+100))
	if bE != 0 {
		goto fO
	}
fP:
	m.G0 = w + 48
	if e == 0 {
		goto d
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	if od != 1 {
		q = by
		goto e
	}
	ar = h
ba:
	if ar-1 < 0 {
		goto a8
	}
	fP = l0 + 424
	bF = ar<<2 + n + 12
	fQ = ar
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bF)))
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32((oe-1005)&65535) <= 1 {
		goto fR
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if l == o7 {
		goto c
	}
	gb = 1
	aM = l - gb
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if o8 == gb {
		goto fS
	}
	if l == 0 {
		aR = aM
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(gc+aM<<1))))
	if o9 == 60 {
		goto c
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if pa == l {
		goto fT
	}
	gd = gc
	ge = l
fU:
	pe = 60
	*(*uint16)(unsafe.Add(a, uint32(gd+ge<<1))) = uint16(pe)
fV:
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = pl + 1
c:
	gi = fQ - 1
	if 0 < gi {
		bF = bF - 4
		fQ = gi
		goto fQ
	}
a8:
	gj = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if j == bJ {
		q = gj
		goto e
	}
	gk = 1
	aN = j - gk
	po = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if po == gk {
		goto fW
	}
	if j != 0 {
		goto fX
	}
	aR = aN
q:
	pW = m.G0
	aS = pW - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	m.StepsLeft = b - 1
	pX = Fn10873(m, 8584077, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = pX
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fn == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	m5 = Fn3133(m, l0, fn)
	a = m.M
	b = m.StepsLeft
	if m5 != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
cb:
	fk = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m1 = Fn3133(m, l0, m0)
	a = m.M
	b = m.StepsLeft
	if m1 == fk {
		bv = fk
		goto bb
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+16))
	fl = m3
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fm = base.B2i32(ax == 0)
	if ax == 0 {
		bv = fm
		goto bb
	}
	m.StepsLeft = b - 1
	m4 = Fn3133(m, l0, ax)
	a = m.M
	b = m.StepsLeft
	if m4 != 0 {
		fl = ax
		goto fY
	}
	bv = fm
bb:
	c = bv
	goto a
ca:
	fe = l1 + 16
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ff != 0 {
		goto fZ
	}
	fi = fe
f0:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fi
	fj = 1
f1:
	c = fj
	goto a
b9:
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fd == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mX = Fn3133(m, l0, fd)
	a = m.M
	b = m.StepsLeft
	if mX != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
b8:
	e7 = l1 + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e8 != 0 {
		goto f2
	}
	fb = e7
f3:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fb
	fc = 1
f4:
	c = fc
	goto a
b7:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e5 == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	mT = Fn3133(m, l0, e5)
	a = m.M
	b = m.StepsLeft
	if mT != 0 {
		goto bc
	}
	bo = 0
bd:
	c = bo
	goto a
b6:
	eZ = l1 + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e0 != 0 {
		goto f5
	}
	e3 = eZ
f6:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e3
	e4 = 1
f7:
	c = e4
	goto a
b5:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if eY == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mQ = Fn3133(m, l0, eY)
	a = m.M
	b = m.StepsLeft
	if mQ != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
b4:
	eS = l1 + 16
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eT != 0 {
		goto f8
	}
	eW = eS
f9:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eW
	eX = 1
ga:
	c = eX
	goto a
b3:
	eM = l1 + 16
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eN != 0 {
		goto gb
	}
	eQ = eM
gc:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eQ
	eR = 1
gd:
	c = eR
	goto a
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eK == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	mK = Fn3133(m, l0, eK)
	a = m.M
	b = m.StepsLeft
	if mK != 0 {
		goto be
	}
	be = 0
bf:
	c = be
	goto a
b1:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eI == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	mI = Fn3133(m, l0, eI)
	a = m.M
	b = m.StepsLeft
	if mI != 0 {
		goto bg
	}
	bd = 0
bh:
	c = bd
	goto a
b0:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eG == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	mG = Fn3133(m, l0, eG)
	a = m.M
	b = m.StepsLeft
	if mG != 0 {
		goto bi
	}
	bc = 0
bj:
	c = bc
	goto a
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eF == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mF = Fn3133(m, l0, eF)
	a = m.M
	b = m.StepsLeft
	if mF != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bY:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eD == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	mD = Fn3133(m, l0, eD)
	a = m.M
	b = m.StepsLeft
	if mD != 0 {
		goto bk
	}
	bb = 0
bl:
	c = bb
	goto a
bX:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eB == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	mB = Fn3133(m, l0, eB)
	a = m.M
	b = m.StepsLeft
	if mB != 0 {
		goto bm
	}
	ba = 0
bn:
	c = ba
	goto a
bW:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ez == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	mz = Fn3133(m, l0, ez)
	a = m.M
	b = m.StepsLeft
	if mz != 0 {
		goto bo
	}
	a9 = 0
bp:
	c = a9
	goto a
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ex == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	mx = Fn3133(m, l0, ex)
	a = m.M
	b = m.StepsLeft
	if mx != 0 {
		goto bq
	}
	a8 = 0
br:
	c = a8
	goto a
bU:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ev == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	mv = Fn3133(m, l0, ev)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		goto bs
	}
	a7 = 0
bt:
	c = a7
	goto a
bT:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eu == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mu = Fn3133(m, l0, eu)
	a = m.M
	b = m.StepsLeft
	if mu != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bS:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if et == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mt = Fn3133(m, l0, et)
	a = m.M
	b = m.StepsLeft
	if mt != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bR:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if es == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	ms = Fn3133(m, l0, es)
	a = m.M
	b = m.StepsLeft
	if ms != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bQ:
	er = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if er == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mr = Fn3133(m, l0, er)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bP:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eq == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mq = Fn3133(m, l0, eq)
	a = m.M
	b = m.StepsLeft
	if mq != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ep == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mp = Fn3133(m, l0, ep)
	a = m.M
	b = m.StepsLeft
	if mp != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
bN:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if en == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	mn = Fn3133(m, l0, en)
	a = m.M
	b = m.StepsLeft
	if mn != 0 {
		goto bu
	}
	a6 = 0
bv:
	c = a6
	goto a
bM:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if el == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	ml = Fn3133(m, l0, el)
	a = m.M
	b = m.StepsLeft
	if ml != 0 {
		goto bw
	}
	a5 = 0
bx:
	c = a5
	goto a
bL:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ei == 0 {
		goto by
	}
	m.StepsLeft = b - 1
	mi = Fn3133(m, l0, ei)
	a = m.M
	b = m.StepsLeft
	if mi != 0 {
		goto by
	}
	aw = 0
r:
	c = aw
	goto a
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eh == 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	mh = Fn3133(m, l0, eh)
	a = m.M
	b = m.StepsLeft
	if mh != 0 {
		c = d
		goto a
	}
	c = 0
	goto a
by:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ej == 0 {
		goto ge
	}
	m.StepsLeft = b - 1
	mj = Fn3133(m, l0, ej)
	a = m.M
	b = m.StepsLeft
	if mj == 0 {
		aw = 0
		goto r
	}
ge:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ek == 0 {
		goto gf
	}
	m.StepsLeft = b - 1
	mk = Fn3133(m, l0, ek)
	a = m.M
	b = m.StepsLeft
	if mk == 0 {
		aw = 0
		goto r
	}
gf:
	aw = 1
	goto r
bw:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if em == 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	mm = Fn3133(m, l0, em)
	a = m.M
	b = m.StepsLeft
	if mm == 0 {
		a5 = 0
		goto bx
	}
gg:
	a5 = 1
	goto bx
bu:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eo == 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	mo = Fn3133(m, l0, eo)
	a = m.M
	b = m.StepsLeft
	if mo == 0 {
		a6 = 0
		goto bv
	}
gh:
	a6 = 1
	goto bv
bs:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ew == 0 {
		goto gi
	}
	m.StepsLeft = b - 1
	mw = Fn3133(m, l0, ew)
	a = m.M
	b = m.StepsLeft
	if mw == 0 {
		a7 = 0
		goto bt
	}
gi:
	a7 = 1
	goto bt
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ey == 0 {
		goto gj
	}
	m.StepsLeft = b - 1
	my = Fn3133(m, l0, ey)
	a = m.M
	b = m.StepsLeft
	if my == 0 {
		a8 = 0
		goto br
	}
gj:
	a8 = 1
	goto br
bo:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eA == 0 {
		goto gk
	}
	m.StepsLeft = b - 1
	mA = Fn3133(m, l0, eA)
	a = m.M
	b = m.StepsLeft
	if mA == 0 {
		a9 = 0
		goto bp
	}
gk:
	a9 = 1
	goto bp
bm:
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eC == 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	mC = Fn3133(m, l0, eC)
	a = m.M
	b = m.StepsLeft
	if mC == 0 {
		ba = 0
		goto bn
	}
gl:
	ba = 1
	goto bn
bk:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eE == 0 {
		goto gm
	}
	m.StepsLeft = b - 1
	mE = Fn3133(m, l0, eE)
	a = m.M
	b = m.StepsLeft
	if mE == 0 {
		bb = 0
		goto bl
	}
gm:
	bb = 1
	goto bl
bi:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eH == 0 {
		goto gn
	}
	m.StepsLeft = b - 1
	mH = Fn3133(m, l0, eH)
	a = m.M
	b = m.StepsLeft
	if mH == 0 {
		bc = 0
		goto bj
	}
gn:
	bc = 1
	goto bj
bg:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eJ == 0 {
		goto gp
	}
	m.StepsLeft = b - 1
	mJ = Fn3133(m, l0, eJ)
	a = m.M
	b = m.StepsLeft
	if mJ == 0 {
		bd = 0
		goto bh
	}
gp:
	bd = 1
	goto bh
be:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if eL == 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	mL = Fn3133(m, l0, eL)
	a = m.M
	b = m.StepsLeft
	if mL == 0 {
		be = 0
		goto bf
	}
gq:
	be = 1
	goto bf
gb:
	r = eN
	bf = eM
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mM = Fn3133(m, l0, r)
	a = m.M
	b = m.StepsLeft
	if mM == 0 {
		goto gs
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == r {
		goto gt
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = mN
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	bh = r
gu:
	eO = bh + 12
	eP = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if eP != 0 {
		r = eP
		bf = eO
		goto gr
	}
	eQ = eO
	goto gc
gs:
	eR = 0
	goto gd
gt:
	bh = bg
	goto gu
f8:
	s = eT
	bi = eS
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mO = Fn3133(m, l0, s)
	a = m.M
	b = m.StepsLeft
	if mO == 0 {
		goto gw
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == s {
		goto gx
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = mP
	*(*int32)(unsafe.Add(a, uint32(bi))) = s
	bk = s
gy:
	eU = bk + 12
	eV = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if eV != 0 {
		s = eV
		bi = eU
		goto gv
	}
	eW = eU
	goto f9
gw:
	eX = 0
	goto ga
gx:
	bk = bj
	goto gy
f5:
	t = e0
	bl = eZ
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mR = Fn3133(m, l0, t)
	a = m.M
	b = m.StepsLeft
	if mR == 0 {
		goto gA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == t {
		goto gB
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = mS
	*(*int32)(unsafe.Add(a, uint32(bl))) = t
	bn = t
gC:
	e1 = bn + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if e2 != 0 {
		t = e2
		bl = e1
		goto gz
	}
	e3 = e1
	goto f6
gA:
	e4 = 0
	goto f7
gB:
	bn = bm
	goto gC
bc:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e6 == 0 {
		goto gD
	}
	m.StepsLeft = b - 1
	mU = Fn3133(m, l0, e6)
	a = m.M
	b = m.StepsLeft
	if mU == 0 {
		bo = 0
		goto bd
	}
gD:
	bo = 1
	goto bd
f2:
	u = e8
	bp = e7
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mV = Fn3133(m, l0, u)
	a = m.M
	b = m.StepsLeft
	if mV == 0 {
		goto gF
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == u {
		goto gG
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = mW
	*(*int32)(unsafe.Add(a, uint32(bp))) = u
	br = u
gH:
	e9 = br + 12
	fa = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if fa != 0 {
		u = fa
		bp = e9
		goto gE
	}
	fb = e9
	goto f3
gF:
	fc = 0
	goto f4
gG:
	br = bq
	goto gH
fZ:
	v = ff
	bs = fe
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mY = Fn3133(m, l0, v)
	a = m.M
	b = m.StepsLeft
	if mY == 0 {
		goto gJ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == v {
		goto gK
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = mZ
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	bu = v
gL:
	fg = bu + 12
	fh = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if fh != 0 {
		v = fh
		bs = fg
		goto gI
	}
	fi = fg
	goto f0
gJ:
	fj = 0
	goto f1
gK:
	bu = bt
	goto gL
gM:
	c = gG
	goto a
bz:
	m.G0 = n + 416
	goto gM
s:
	gG = 0
	goto bz
f:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = pV
	goto s
d:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = pU
	goto s
t:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gC = pQ - 2
	if gC < 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+gC<<2)+20))
	if bP == 0 {
		goto u
	}
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if pR != 1028 {
		goto u
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if pS == l1 {
		goto gN
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO
gN:
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gD != 0 {
		goto gO
	}
gP:
	gF = 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	gG = gF
	goto bz
e:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = pP
	bO = q
	goto t
fF:
	if an == 0 {
		q = fo
		goto e
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = l0 + 420
	m.StepsLeft = b - 1
	m8 = Fn3185(m, m7, fp, an)
	a = m.M
	b = m.StepsLeft
	if m8 == 0 {
		goto f
	}
	fq = l0 + 424
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if m9 == 1 {
		goto gR
	}
	if ay == fr {
		goto gS
	}
	ft = ay
gT:
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	nh = 47
	*(*uint16)(unsafe.Add(a, uint32(ng+ft<<1))) = uint16(nh)
gU:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = ni + 1
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	nl = Fn3185(m, nj, fp, nk)
	a = m.M
	b = m.StepsLeft
	if nl == 0 {
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if fu == az {
		bO = 536871024
		goto t
	}
	fv = fu - az
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if nm == 1 {
		goto gV
	}
	m.StepsLeft = b - 1
	no = Fn3179(m, fx, fw, fy+az<<1, fv)
	a = m.M
	b = m.StepsLeft
	bw = no
gW:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = np
	if bw != 0 {
		bO = bw
		goto t
	}
	goto s
gR:
	if ay == fr {
		goto gX
	}
	fs = ay
gY:
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	nd = 47
	*(*uint8)(unsafe.Add(a, uint32(fs+nc))) = uint8(nd)
	goto gU
gX:
	m.StepsLeft = b - 1
	na = Fn1105(m, fq, 1)
	a = m.M
	b = m.StepsLeft
	if na == 0 {
		goto f
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fs = nb
	goto gY
gS:
	m.StepsLeft = b - 1
	ne = Fn1106(m, fq, 1)
	a = m.M
	b = m.StepsLeft
	if ne == 0 {
		goto f
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ft = nf
	goto gT
gV:
	m.StepsLeft = b - 1
	nn = Fn3173(m, fx, fw, fy+az, fv)
	a = m.M
	b = m.StepsLeft
	bw = nn
	goto gW
fG:
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	nr = Fn3185(m, nq, l0+420, an)
	a = m.M
	b = m.StepsLeft
	if nr == 0 {
		goto f
	}
	fz = l0 + 424
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if ns == 1 {
		goto gZ
	}
	if aA == fA {
		goto g0
	}
	fC = aA
g1:
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	nA = 47
	*(*uint16)(unsafe.Add(a, uint32(nz+fC<<1))) = uint16(nA)
g2:
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = nB + 1
	goto fH
gZ:
	if aA == fA {
		goto g3
	}
	fB = aA
g4:
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	nw = 47
	*(*uint8)(unsafe.Add(a, uint32(fB+nv))) = uint8(nw)
	goto g2
g3:
	m.StepsLeft = b - 1
	nt = Fn1105(m, fz, 1)
	a = m.M
	b = m.StepsLeft
	if nt == 0 {
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fB = nu
	goto g4
g0:
	m.StepsLeft = b - 1
	nx = Fn1106(m, fz, 1)
	a = m.M
	b = m.StepsLeft
	if nx == 0 {
		goto f
	}
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fC = ny
	goto g1
fJ:
	switch fF - 1005 {
	case 0, 1:
		goto g5
	default:
		fG = g
	case 25, 27, 41:
		k = ao
		goto fK
	case 42:
		ar = h
		goto ba
	case 57:
		goto g6
	}
g7:
	*(*int32)(unsafe.Add(a, uint32(n+16+h<<2))) = ao
	o = h + 1
	p = fG
g:
	if 0 < p {
		g = p - 1
		h = o
		goto fI
	}
	ar = o
	goto ba
g8:
	o = h
	p = ap - 1
	goto g
g5:
	fG = g - 1
	goto g7
g6:
	if uint32(g) < 2 {
		o = h
		p = g
		goto g
	}
	aB = ao
	bx = fE + (l0 + 16)
	ap = g
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if aC == 0 {
		goto bA
	}
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if nD != 1028 {
		goto bA
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if nE == aB {
		goto g8
	}
bA:
	if aB != 0 {
		goto ha
	}
	if !(3 <= uint32(ap)) {
		o = h
		p = g
		goto g
	}
hb:
	aB = aC
	bx = bx - 4
	ap = ap - 1
	goto g9
ha:
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if nF == 1028 {
		o = h
		p = g
		goto g
	}
	if 2 < uint32(ap) {
		goto hb
	}
	o = h
	p = g
	goto g
fN:
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch nN - 1014 {
	case 0, 1:
		goto hc
	case 2:
		goto hd
	default:
	case 16, 18:
		goto he
	case 20:
		goto hf
	case 32:
		goto hg
	}
	ob = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ob)
	e = 1
	goto b
fL:
	nI = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bB = nI
	bC = aq
	goto a9
hf:
	n8 = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(n8)
	tg = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*float64)(unsafe.Add(a, uint32(w))) = tg
	bD = w + 16
	m.StepsLeft = b - 1
	n9 = Fn3140(m, bD, 8497246, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oa = Fn1520(m, l0+420, bD, n9+bD)
	a = m.M
	b = m.StepsLeft
	e = oa
	goto b
hd:
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	n1 = Fn3137(m, l0, n0, i)
	a = m.M
	b = m.StepsLeft
	if n1 == 0 {
		goto hh
	}
	fL = 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if n2 != fL {
		e = fL
		goto b
	}
	fM = l0 + 420
	m.StepsLeft = b - 1
	n3 = Fn1817(m, fM, 91)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto hi
	}
	fN = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	n5 = Fn3137(m, l0, n4, i)
	a = m.M
	b = m.StepsLeft
	if n5 == fN {
		e = fN
		goto b
	}
	fO = 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if n6 != fO {
		e = fO
		goto b
	}
	m.StepsLeft = b - 1
	n7 = Fn1817(m, fM, 93)
	a = m.M
	b = m.StepsLeft
	e = n7
	goto b
hg:
	nY = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(nY)
	m.StepsLeft = b - 1
	nZ = Fn1158(m, l0+420, 8443122)
	a = m.M
	b = m.StepsLeft
	e = nZ
	goto b
he:
	nU = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(nU)
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	nX = Fn3185(m, nV, l0+420, nW)
	a = m.M
	b = m.StepsLeft
	e = nX
	goto b
hc:
	fJ = 0
	nO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	nP = Fn3137(m, l0, nO, i)
	a = m.M
	b = m.StepsLeft
	if nP == fJ {
		e = fJ
		goto b
	}
	fK = 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if nQ != fK {
		e = fK
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+16))
	m.StepsLeft = b - 1
	nT = Fn3139(m, l0, nS)
	a = m.M
	b = m.StepsLeft
	e = nT
	goto b
hh:
	e = 0
	goto b
hi:
	e = 0
	goto b
fO:
	oc = *(*int32)(unsafe.Add(a, uint32(bE)+104))
	*(*int32)(unsafe.Add(a, uint32(bE)+104)) = oc - 1
	goto fP
hj:
	pm = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	m.StepsLeft = b - 1
	pn = Fn3139(m, l0, pm)
	a = m.M
	b = m.StepsLeft
	if pn != 0 {
		goto c
	}
	goto d
fR:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	of = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	switch of - 1031 {
	case 0, 5:
		goto hj
	default:
		goto c
	case 2:
	case 3:
		goto hk
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	switch oE - 1034 {
	case 0:
		goto hl
	default:
		goto c
	case 2:
		goto hm
	}
hk:
	th = *(*float64)(unsafe.Add(a, uint32(aF)+16))
	fR = 0
	og = m.G0
	as = og - 48
	m.G0 = as
	aG = l0 + 424
	x = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if oh == 1 {
		goto hn
	}
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if oo == x {
		goto ho
	}
	fT = x
hp:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = fU
	if uint32(fU) < uint32(x) {
		goto hq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if fV != 0 {
		goto hr
	}
	fW = 2
hs:
	or = 91
	*(*uint16)(unsafe.Add(a, uint32(x<<1+fW))) = uint16(or)
ht:
	*(*float64)(unsafe.Add(a, uint32(as))) = th
	aH = 0
	bG = as + 16
	m.StepsLeft = b - 1
	os = Fn3140(m, bG, 8497246, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ot = Fn1520(m, l0+420, bG, os+bG)
	a = m.M
	b = m.StepsLeft
	if ot == aH {
		y = aH
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if ou == 1 {
		goto hu
	}
	if aI == fX {
		goto hv
	}
	fZ = aI
hw:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	oC = 93
	*(*uint16)(unsafe.Add(a, uint32(oB+fZ<<1))) = uint16(oC)
hx:
	f0 = 1
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = oD + f0
	y = f0
h:
	m.G0 = as + 48
	if y != 0 {
		goto c
	}
	goto d
hq:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hn:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if uint32(oi) < uint32(x+1) {
		goto hy
	}
	fS = x
hz:
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	om = 91
	*(*uint8)(unsafe.Add(a, uint32(fS+ol))) = uint8(om)
	on = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = on + 1
	goto ht
hy:
	m.StepsLeft = b - 1
	oj = Fn1105(m, aG, 1)
	a = m.M
	b = m.StepsLeft
	if oj == 0 {
		y = fR
		goto h
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fS = ok
	goto hz
ho:
	m.StepsLeft = b - 1
	op = Fn1106(m, aG, 1)
	a = m.M
	b = m.StepsLeft
	if op == 0 {
		y = fR
		goto h
	}
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fT = oq
	goto hp
hr:
	fW = fV
	goto hs
hu:
	if aI == fX {
		goto hA
	}
	fY = aI
hB:
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	oy = 93
	*(*uint8)(unsafe.Add(a, uint32(fY+ox))) = uint8(oy)
	goto hx
hA:
	m.StepsLeft = b - 1
	ov = Fn1105(m, aG, 1)
	a = m.M
	b = m.StepsLeft
	if ov == 0 {
		y = aH
		goto h
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fY = ow
	goto hB
hv:
	m.StepsLeft = b - 1
	oz = Fn1106(m, aG, 1)
	a = m.M
	b = m.StepsLeft
	if oz == 0 {
		y = aH
		goto h
	}
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	fZ = oA
	goto hw
hl:
	oI = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if oI != 0 {
		goto c
	}
	ti = *(*float64)(unsafe.Add(a, uint32(bH)+16))
	f1 = 0
	oJ = m.G0
	at = oJ - 48
	m.G0 = at
	aJ = l0 + 424
	z = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if oK == 1 {
		goto hC
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if oR == z {
		goto hD
	}
	f3 = z
hE:
	f4 = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = f4
	if uint32(f4) < uint32(z) {
		goto hF
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if f5 != 0 {
		goto hG
	}
	f6 = 2
hH:
	oU = 91
	*(*uint16)(unsafe.Add(a, uint32(z<<1+f6))) = uint16(oU)
hI:
	*(*float64)(unsafe.Add(a, uint32(at))) = ti
	aK = 0
	bI = at + 16
	m.StepsLeft = b - 1
	oV = Fn3140(m, bI, 8497246, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oW = Fn1520(m, l0+420, bI, oV+bI)
	a = m.M
	b = m.StepsLeft
	if oW == aK {
		A = aK
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if oX == 1 {
		goto hJ
	}
	if aL == f7 {
		goto hK
	}
	f9 = aL
hL:
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	o5 = 93
	*(*uint16)(unsafe.Add(a, uint32(o4+f9<<1))) = uint16(o5)
hM:
	ga = 1
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = o6 + ga
	A = ga
i:
	m.G0 = at + 48
	if A != 0 {
		goto c
	}
	goto d
hm:
	oF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if oF != 0 {
		goto c
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	m.StepsLeft = b - 1
	oH = Fn3139(m, l0, oG)
	a = m.M
	b = m.StepsLeft
	if oH != 0 {
		goto c
	}
	goto d
hF:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if uint32(oL) < uint32(z+1) {
		goto hN
	}
	f2 = z
hO:
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	oP = 91
	*(*uint8)(unsafe.Add(a, uint32(f2+oO))) = uint8(oP)
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = oQ + 1
	goto hI
hN:
	m.StepsLeft = b - 1
	oM = Fn1105(m, aJ, 1)
	a = m.M
	b = m.StepsLeft
	if oM == 0 {
		A = f1
		goto i
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	f2 = oN
	goto hO
hD:
	m.StepsLeft = b - 1
	oS = Fn1106(m, aJ, 1)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		A = f1
		goto i
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	f3 = oT
	goto hE
hG:
	f6 = f5
	goto hH
hJ:
	if aL == f7 {
		goto hP
	}
	f8 = aL
hQ:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	o1 = 93
	*(*uint8)(unsafe.Add(a, uint32(f8+o0))) = uint8(o1)
	goto hM
hP:
	m.StepsLeft = b - 1
	oY = Fn1105(m, aJ, 1)
	a = m.M
	b = m.StepsLeft
	if oY == 0 {
		A = aK
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	f8 = oZ
	goto hQ
hK:
	m.StepsLeft = b - 1
	o2 = Fn1106(m, aJ, 1)
	a = m.M
	b = m.StepsLeft
	if o2 == 0 {
		A = aK
		goto i
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	f9 = o3
	goto hL
hR:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(aM+gf))))
	if pf == 60 {
		goto c
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if pg == l {
		goto hS
	}
	gg = l
	gh = gf
hT:
	pk = 60
	*(*uint8)(unsafe.Add(a, uint32(gh+gg))) = uint8(pk)
	goto fV
fS:
	if l != 0 {
		goto hR
	}
	aR = aM
	goto q
fT:
	m.StepsLeft = b - 1
	pb = Fn1106(m, fP, 1)
	a = m.M
	b = m.StepsLeft
	if pb == 0 {
		goto d
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	gd = pd
	ge = pc
	goto fU
hS:
	m.StepsLeft = b - 1
	ph = Fn1105(m, fP, 1)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		goto d
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	gg = pi
	gh = pj
	goto hT
v:
	if aO != B {
		goto hU
	}
	au = 536871024
hV:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if pG&2 != 0 {
		q = au
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = au
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	pI = pH | 4096
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(pI)
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+89)))
	if pJ&1 == 0 {
		q = au
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	gx = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	if uint32(bM) < uint32(gx) {
		goto hW
	}
	m.StepsLeft = b - 1
	Fn10874(m, bM, gx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	bK = pB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = bK
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if bK == gs {
		q = gj
		goto e
	}
	aO = bK
	B = gs
	goto v
fX:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(gp+aN<<1))))
	if pv != 47 {
		aO = j
		B = bJ
		goto v
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if pw == j {
		goto hX
	}
	gq = gp
	gr = j
hY:
	pA = 60
	*(*uint16)(unsafe.Add(a, uint32(gr<<1+gq))) = uint16(pA)
	goto bB
hZ:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(gl+aN))))
	if pp != 47 {
		aO = j
		B = bJ
		goto v
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if pq == j {
		goto h0
	}
	gm = gl
	gn = j
h1:
	pu = 60
	*(*uint8)(unsafe.Add(a, uint32(gn+gm))) = uint8(pu)
	goto bB
fW:
	if j != 0 {
		goto hZ
	}
	aR = aN
	goto q
h0:
	m.StepsLeft = b - 1
	pr = Fn1105(m, l0+424, 1)
	a = m.M
	b = m.StepsLeft
	if pr == 0 {
		goto d
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	gm = ps
	gn = pt
	goto h1
hX:
	m.StepsLeft = b - 1
	px = Fn1106(m, l0+424, 1)
	a = m.M
	b = m.StepsLeft
	if px == 0 {
		goto d
	}
	py = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	gq = py
	gr = pz
	goto hY
hU:
	gt = aO - B
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if pC == 1 {
		goto h2
	}
	m.StepsLeft = b - 1
	pE = Fn3179(m, gv, gu, gw+B<<1, gt)
	a = m.M
	b = m.StepsLeft
	bL = pE
h3:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = pF
	if bL == 0 {
		goto d
	}
	au = bL
	goto hV
h2:
	m.StepsLeft = b - 1
	pD = Fn3173(m, gv, gu, gw+B, gt)
	a = m.M
	b = m.StepsLeft
	bL = pD
	goto h3
h4:
	q = au
	goto e
h5:
	m.StepsLeft = b - 1
	Fn10874(m, bN, gz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	pK = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	gy = pK + bM*20
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if aQ != 0 {
		goto h6
	}
h7:
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	*(*uint16)(unsafe.Add(a, uint32(gy)+16)) = uint16(pO)
	goto h4
h6:
	if aQ&-268435456 == 268435456 {
		goto h8
	}
	gB = aQ
h9:
	*(*int32)(unsafe.Add(a, uint32(gy)+8)) = gB
	goto h7
h8:
	bN = aQ & 268435455
	gz = *(*int32)(unsafe.Add(a, uint32(aP)+276))
	if uint32(gz) <= uint32(bN) {
		goto h5
	}
	pL = *(*int32)(unsafe.Add(a, uint32(aP)+272))
	gA = *(*int32)(unsafe.Add(a, uint32(pL+bN<<2)))
	pM = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	*(*int32)(unsafe.Add(a, uint32(gA)+8)) = pM | 6
	pN = *(*int32)(unsafe.Add(a, uint32(f)+60))
	gB = pN
	goto h9
gO:
	gE = 0
	m.StepsLeft = b - 1
	pT = Fn3133(m, l0, gD)
	a = m.M
	b = m.StepsLeft
	if pT == gE {
		gF = gE
		goto gQ
	}
	goto gP
a7:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gI == 0 {
		goto ia
	}
	m.StepsLeft = b - 1
	p1 = Fn3133(m, l0, gI)
	a = m.M
	b = m.StepsLeft
	if p1 == 0 {
		aT = 0
		goto p
	}
ia:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if gJ == 0 {
		goto ib
	}
	m.StepsLeft = b - 1
	p2 = Fn3133(m, l0, gJ)
	a = m.M
	b = m.StepsLeft
	if p2 == 0 {
		aT = 0
		goto p
	}
ib:
	aT = 1
	goto p
a5:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gL == 0 {
		goto ic
	}
	m.StepsLeft = b - 1
	p4 = Fn3133(m, l0, gL)
	a = m.M
	b = m.StepsLeft
	if p4 == 0 {
		bQ = 0
		goto a6
	}
ic:
	bQ = 1
	goto a6
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gN == 0 {
		goto id
	}
	m.StepsLeft = b - 1
	p6 = Fn3133(m, l0, gN)
	a = m.M
	b = m.StepsLeft
	if p6 == 0 {
		bR = 0
		goto a4
	}
id:
	bR = 1
	goto a4
a1:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gP == 0 {
		goto ie
	}
	m.StepsLeft = b - 1
	p8 = Fn3133(m, l0, gP)
	a = m.M
	b = m.StepsLeft
	if p8 == 0 {
		bS = 0
		goto a2
	}
ie:
	bS = 1
	goto a2
aZ:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gR == 0 {
		goto ig
	}
	m.StepsLeft = b - 1
	qa = Fn3133(m, l0, gR)
	a = m.M
	b = m.StepsLeft
	if qa == 0 {
		bT = 0
		goto a0
	}
ig:
	bT = 1
	goto a0
aX:
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gT == 0 {
		goto ih
	}
	m.StepsLeft = b - 1
	qc = Fn3133(m, l0, gT)
	a = m.M
	b = m.StepsLeft
	if qc == 0 {
		bU = 0
		goto aY
	}
ih:
	bU = 1
	goto aY
fC:
	C = gV
	bV = gU
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qd = Fn3133(m, l0, C)
	a = m.M
	b = m.StepsLeft
	if qd == 0 {
		goto ij
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW == C {
		goto ik
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = qe
	*(*int32)(unsafe.Add(a, uint32(bV))) = C
	bX = C
il:
	gW = bX + 12
	gX = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if gX != 0 {
		C = gX
		bV = gW
		goto ii
	}
	gY = gW
	goto fD
ij:
	gZ = 0
	goto fE
ik:
	bX = bW
	goto il
fz:
	D = g1
	bY = g0
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qf = Fn3133(m, l0, D)
	a = m.M
	b = m.StepsLeft
	if qf == 0 {
		goto in
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == D {
		goto io
	}
	qg = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = qg
	*(*int32)(unsafe.Add(a, uint32(bY))) = D
	b0 = D
ip:
	g2 = b0 + 12
	g3 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if g3 != 0 {
		D = g3
		bY = g2
		goto im
	}
	g4 = g2
	goto fA
in:
	g5 = 0
	goto fB
io:
	b0 = bZ
	goto ip
fw:
	E = g7
	b1 = g6
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qh = Fn3133(m, l0, E)
	a = m.M
	b = m.StepsLeft
	if qh == 0 {
		goto ir
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == E {
		goto is
	}
	qi = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = qi
	*(*int32)(unsafe.Add(a, uint32(b1))) = E
	b3 = E
it:
	g8 = b3 + 12
	g9 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if g9 != 0 {
		E = g9
		b1 = g8
		goto iq
	}
	ha = g8
	goto fx
ir:
	hb = 0
	goto fy
is:
	b3 = b2
	goto it
ft:
	F = hd
	b4 = hc
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qj = Fn3133(m, l0, F)
	a = m.M
	b = m.StepsLeft
	if qj == 0 {
		goto iv
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == F {
		goto iw
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = qk
	*(*int32)(unsafe.Add(a, uint32(b4))) = F
	b6 = F
ix:
	he = b6 + 12
	hf = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if hf != 0 {
		F = hf
		b4 = he
		goto iu
	}
	hg = he
	goto fu
iv:
	hh = 0
	goto fv
iw:
	b6 = b5
	goto ix
aV:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hj == 0 {
		goto iy
	}
	m.StepsLeft = b - 1
	qm = Fn3133(m, l0, hj)
	a = m.M
	b = m.StepsLeft
	if qm == 0 {
		b7 = 0
		goto aW
	}
iy:
	b7 = 1
	goto aW
aT:
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hm == 0 {
		goto iz
	}
	m.StepsLeft = b - 1
	qp = Fn3133(m, l0, hm)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		b8 = 0
		goto aU
	}
iz:
	b8 = 1
	goto aU
aS:
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ht == 0 {
		goto iA
	}
	m.StepsLeft = b - 1
	qw = Fn3133(m, l0, ht)
	a = m.M
	b = m.StepsLeft
	if qw == 0 {
		aU = 0
		goto o
	}
iA:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if hu == 0 {
		goto iB
	}
	m.StepsLeft = b - 1
	qx = Fn3133(m, l0, hu)
	a = m.M
	b = m.StepsLeft
	if qx == 0 {
		aU = 0
		goto o
	}
iB:
	aU = 1
	goto o
aQ:
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hw == 0 {
		goto iC
	}
	m.StepsLeft = b - 1
	qz = Fn3133(m, l0, hw)
	a = m.M
	b = m.StepsLeft
	if qz == 0 {
		b9 = 0
		goto aR
	}
iC:
	b9 = 1
	goto aR
fq:
	G = hC
	ca = hB
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qG = Fn3133(m, l0, G)
	a = m.M
	b = m.StepsLeft
	if qG == 0 {
		goto iE
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == G {
		goto iF
	}
	qH = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = qH
	*(*int32)(unsafe.Add(a, uint32(ca))) = G
	cc = G
iG:
	hD = cc + 12
	hE = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if hE != 0 {
		G = hE
		ca = hD
		goto iD
	}
	hF = hD
	goto fr
iE:
	hG = 0
	goto fs
iF:
	cc = cb
	goto iG
aO:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hI == 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	qJ = Fn3133(m, l0, hI)
	a = m.M
	b = m.StepsLeft
	if qJ == 0 {
		cd = 0
		goto aP
	}
iH:
	cd = 1
	goto aP
aM:
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hK == 0 {
		goto iI
	}
	m.StepsLeft = b - 1
	qL = Fn3133(m, l0, hK)
	a = m.M
	b = m.StepsLeft
	if qL == 0 {
		ce = 0
		goto aN
	}
iI:
	ce = 1
	goto aN
fn:
	H = hN
	cf = hM
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qN = Fn3133(m, l0, H)
	a = m.M
	b = m.StepsLeft
	if qN == 0 {
		goto iK
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == H {
		goto iL
	}
	qO = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = qO
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	ch = H
iM:
	hO = ch + 12
	hP = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if hP != 0 {
		H = hP
		cf = hO
		goto iJ
	}
	hQ = hO
	goto fo
iK:
	hR = 0
	goto fp
iL:
	ch = cg
	goto iM
aK:
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hT == 0 {
		goto iN
	}
	m.StepsLeft = b - 1
	qQ = Fn3133(m, l0, hT)
	a = m.M
	b = m.StepsLeft
	if qQ == 0 {
		ci = 0
		goto aL
	}
iN:
	ci = 1
	goto aL
aI:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hV == 0 {
		goto iO
	}
	m.StepsLeft = b - 1
	qS = Fn3133(m, l0, hV)
	a = m.M
	b = m.StepsLeft
	if qS == 0 {
		cj = 0
		goto aJ
	}
iO:
	cj = 1
	goto aJ
aG:
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hY == 0 {
		goto iP
	}
	m.StepsLeft = b - 1
	qV = Fn3133(m, l0, hY)
	a = m.M
	b = m.StepsLeft
	if qV == 0 {
		ck = 0
		goto aH
	}
iP:
	ck = 1
	goto aH
aE:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h0 == 0 {
		goto iQ
	}
	m.StepsLeft = b - 1
	qX = Fn3133(m, l0, h0)
	a = m.M
	b = m.StepsLeft
	if qX == 0 {
		cl = 0
		goto aF
	}
iQ:
	cl = 1
	goto aF
aC:
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h2 == 0 {
		goto iR
	}
	m.StepsLeft = b - 1
	qZ = Fn3133(m, l0, h2)
	a = m.M
	b = m.StepsLeft
	if qZ == 0 {
		cm = 0
		goto aD
	}
iR:
	cm = 1
	goto aD
aB:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h5 == 0 {
		goto iS
	}
	m.StepsLeft = b - 1
	q2 = Fn3133(m, l0, h5)
	a = m.M
	b = m.StepsLeft
	if q2 == 0 {
		aV = 0
		goto n
	}
iS:
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h6 == 0 {
		goto iT
	}
	m.StepsLeft = b - 1
	q3 = Fn3133(m, l0, h6)
	a = m.M
	b = m.StepsLeft
	if q3 == 0 {
		aV = 0
		goto n
	}
iT:
	aV = 1
	goto n
aA:
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h8 == 0 {
		goto iU
	}
	m.StepsLeft = b - 1
	q5 = Fn3133(m, l0, h8)
	a = m.M
	b = m.StepsLeft
	if q5 == 0 {
		aW = 0
		goto m
	}
iU:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h9 == 0 {
		goto iV
	}
	m.StepsLeft = b - 1
	q6 = Fn3133(m, l0, h9)
	a = m.M
	b = m.StepsLeft
	if q6 == 0 {
		aW = 0
		goto m
	}
iV:
	aW = 1
	goto m
az:
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ib == 0 {
		goto iW
	}
	m.StepsLeft = b - 1
	q8 = Fn3133(m, l0, ib)
	a = m.M
	b = m.StepsLeft
	if q8 == 0 {
		aX = 0
		goto l
	}
iW:
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ic == 0 {
		goto iX
	}
	m.StepsLeft = b - 1
	q9 = Fn3133(m, l0, ic)
	a = m.M
	b = m.StepsLeft
	if q9 == 0 {
		aX = 0
		goto l
	}
iX:
	aX = 1
	goto l
fk:
	I = ie
	cn = id
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ra = Fn3133(m, l0, I)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		goto iZ
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co == I {
		goto i0
	}
	rb = *(*int32)(unsafe.Add(a, uint32(co)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = rb
	*(*int32)(unsafe.Add(a, uint32(cn))) = I
	cp = I
i1:
	ig = cp + 12
	ih = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if ih != 0 {
		I = ih
		cn = ig
		goto iY
	}
	ii = ig
	goto fl
iZ:
	ij = 0
	goto fm
i0:
	cp = co
	goto i1
ay:
	in = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if in == 0 {
		goto i2
	}
	m.StepsLeft = b - 1
	rf = Fn3133(m, l0, in)
	a = m.M
	b = m.StepsLeft
	if rf == 0 {
		aY = 0
		goto k
	}
i2:
	io = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if io == 0 {
		goto i3
	}
	m.StepsLeft = b - 1
	rg = Fn3133(m, l0, io)
	a = m.M
	b = m.StepsLeft
	if rg == 0 {
		aY = 0
		goto k
	}
i3:
	aY = 1
	goto k
aw:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iq == 0 {
		goto i4
	}
	m.StepsLeft = b - 1
	ri = Fn3133(m, l0, iq)
	a = m.M
	b = m.StepsLeft
	if ri == 0 {
		cq = 0
		goto ax
	}
i4:
	cq = 1
	goto ax
au:
	is = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if is == 0 {
		goto i5
	}
	m.StepsLeft = b - 1
	rm = Fn3133(m, l0, is)
	a = m.M
	b = m.StepsLeft
	if rm == 0 {
		cr = 0
		goto av
	}
i5:
	cr = 1
	goto av
as:
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iv == 0 {
		goto i6
	}
	m.StepsLeft = b - 1
	rp = Fn3133(m, l0, iv)
	a = m.M
	b = m.StepsLeft
	if rp == 0 {
		cs = 0
		goto at
	}
i6:
	cs = 1
	goto at
fh:
	J = ix
	ct = iw
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rq = Fn3133(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if rq == 0 {
		goto i8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu == J {
		goto i9
	}
	rr = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = rr
	*(*int32)(unsafe.Add(a, uint32(ct))) = J
	cv = J
ja:
	iy = cv + 12
	iz = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if iz != 0 {
		J = iz
		ct = iy
		goto i7
	}
	iA = iy
	goto fi
i8:
	iB = 0
	goto fj
i9:
	cv = cu
	goto ja
aq:
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iD == 0 {
		goto jb
	}
	m.StepsLeft = b - 1
	rt = Fn3133(m, l0, iD)
	a = m.M
	b = m.StepsLeft
	if rt == 0 {
		cw = 0
		goto ar
	}
jb:
	cw = 1
	goto ar
ap:
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iF == 0 {
		goto jc
	}
	m.StepsLeft = b - 1
	rv = Fn3133(m, l0, iF)
	a = m.M
	b = m.StepsLeft
	if rv == 0 {
		aZ = 0
		goto j
	}
jc:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if iG == 0 {
		goto jd
	}
	m.StepsLeft = b - 1
	rw = Fn3133(m, l0, iG)
	a = m.M
	b = m.StepsLeft
	if rw == 0 {
		aZ = 0
		goto j
	}
jd:
	aZ = 1
	goto j
an:
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iJ == 0 {
		goto je
	}
	m.StepsLeft = b - 1
	rz = Fn3133(m, l0, iJ)
	a = m.M
	b = m.StepsLeft
	if rz == 0 {
		cx = 0
		goto ao
	}
je:
	cx = 1
	goto ao
al:
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iL == 0 {
		goto jf
	}
	m.StepsLeft = b - 1
	rB = Fn3133(m, l0, iL)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		cy = 0
		goto am
	}
jf:
	cy = 1
	goto am
aj:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iN == 0 {
		goto jg
	}
	m.StepsLeft = b - 1
	rD = Fn3133(m, l0, iN)
	a = m.M
	b = m.StepsLeft
	if rD == 0 {
		cz = 0
		goto ak
	}
jg:
	cz = 1
	goto ak
ah:
	iP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iP == 0 {
		goto jh
	}
	m.StepsLeft = b - 1
	rF = Fn3133(m, l0, iP)
	a = m.M
	b = m.StepsLeft
	if rF == 0 {
		cA = 0
		goto ai
	}
jh:
	cA = 1
	goto ai
af:
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iR == 0 {
		goto ji
	}
	m.StepsLeft = b - 1
	rH = Fn3133(m, l0, iR)
	a = m.M
	b = m.StepsLeft
	if rH == 0 {
		cB = 0
		goto ag
	}
ji:
	cB = 1
	goto ag
ad:
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if iT == 0 {
		goto jj
	}
	m.StepsLeft = b - 1
	rJ = Fn3133(m, l0, iT)
	a = m.M
	b = m.StepsLeft
	if rJ == 0 {
		cC = 0
		goto ae
	}
jj:
	cC = 1
	goto ae
fe:
	K = i1
	cD = i0
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rQ = Fn3133(m, l0, K)
	a = m.M
	b = m.StepsLeft
	if rQ == 0 {
		goto jl
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == K {
		goto jm
	}
	rR = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = rR
	*(*int32)(unsafe.Add(a, uint32(cD))) = K
	cF = K
jn:
	i2 = cF + 12
	i3 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if i3 != 0 {
		K = i3
		cD = i2
		goto jk
	}
	i4 = i2
	goto ff
jl:
	i5 = 0
	goto fg
jm:
	cF = cE
	goto jn
fb:
	L = i7
	cG = i6
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rS = Fn3133(m, l0, L)
	a = m.M
	b = m.StepsLeft
	if rS == 0 {
		goto jp
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH == L {
		goto jq
	}
	rT = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = rT
	*(*int32)(unsafe.Add(a, uint32(cG))) = L
	cI = L
jr:
	i8 = cI + 12
	i9 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if i9 != 0 {
		L = i9
		cG = i8
		goto jo
	}
	ja = i8
	goto fc
jp:
	jb = 0
	goto fd
jq:
	cI = cH
	goto jr
e8:
	N = jd
	cJ = jc
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rU = Fn3133(m, l0, N)
	a = m.M
	b = m.StepsLeft
	if rU == 0 {
		goto jt
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK == N {
		goto ju
	}
	rV = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = rV
	*(*int32)(unsafe.Add(a, uint32(cJ))) = N
	cL = N
jv:
	je = cL + 12
	jf = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if jf != 0 {
		N = jf
		cJ = je
		goto js
	}
	jg = je
	goto e9
jt:
	jh = 0
	goto fa
ju:
	cL = cK
	goto jv
e5:
	O = jj
	cM = ji
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rW = Fn3133(m, l0, O)
	a = m.M
	b = m.StepsLeft
	if rW == 0 {
		goto jx
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN == O {
		goto jy
	}
	rX = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = rX
	*(*int32)(unsafe.Add(a, uint32(cM))) = O
	cO = O
jz:
	jk = cO + 12
	jl = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if jl != 0 {
		O = jl
		cM = jk
		goto jw
	}
	jm = jk
	goto e6
jx:
	jn = 0
	goto e7
jy:
	cO = cN
	goto jz
e2:
	P = jp
	cP = jo
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rY = Fn3133(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if rY == 0 {
		goto jB
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == P {
		goto jC
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = rZ
	*(*int32)(unsafe.Add(a, uint32(cP))) = P
	cR = P
jD:
	jq = cR + 12
	jr = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if jr != 0 {
		P = jr
		cP = jq
		goto jA
	}
	js = jq
	goto e3
jB:
	jt = 0
	goto e4
jC:
	cR = cQ
	goto jD
eZ:
	Q = jv
	cS = ju
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r0 = Fn3133(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	if r0 == 0 {
		goto jF
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT == Q {
		goto jG
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Q
	cU = Q
jH:
	jw = cU + 12
	jx = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if jx != 0 {
		Q = jx
		cS = jw
		goto jE
	}
	jy = jw
	goto e0
jF:
	jz = 0
	goto e1
jG:
	cU = cT
	goto jH
eW:
	R = jB
	cV = jA
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r2 = Fn3133(m, l0, R)
	a = m.M
	b = m.StepsLeft
	if r2 == 0 {
		goto jJ
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == R {
		goto jK
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r3
	*(*int32)(unsafe.Add(a, uint32(cV))) = R
	cX = R
jL:
	jC = cX + 12
	jD = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if jD != 0 {
		R = jD
		cV = jC
		goto jI
	}
	jE = jC
	goto eX
jJ:
	jF = 0
	goto eY
jK:
	cX = cW
	goto jL
eT:
	S = jH
	cY = jG
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r4 = Fn3133(m, l0, S)
	a = m.M
	b = m.StepsLeft
	if r4 == 0 {
		goto jN
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ == S {
		goto jO
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = r5
	*(*int32)(unsafe.Add(a, uint32(cY))) = S
	c0 = S
jP:
	jI = c0 + 12
	jJ = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if jJ != 0 {
		S = jJ
		cY = jI
		goto jM
	}
	jK = jI
	goto eU
jN:
	jL = 0
	goto eV
jO:
	c0 = cZ
	goto jP
eQ:
	T = jN
	c1 = jM
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r6 = Fn3133(m, l0, T)
	a = m.M
	b = m.StepsLeft
	if r6 == 0 {
		goto jR
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 == T {
		goto jS
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r7
	*(*int32)(unsafe.Add(a, uint32(c1))) = T
	c3 = T
jT:
	jO = c3 + 12
	jP = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if jP != 0 {
		T = jP
		c1 = jO
		goto jQ
	}
	jQ = jO
	goto eR
jR:
	jR = 0
	goto eS
jS:
	c3 = c2
	goto jT
eN:
	U = jT
	c4 = jS
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r8 = Fn3133(m, l0, U)
	a = m.M
	b = m.StepsLeft
	if r8 == 0 {
		goto jV
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == U {
		goto jW
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = r9
	*(*int32)(unsafe.Add(a, uint32(c4))) = U
	c6 = U
jX:
	jU = c6 + 12
	jV = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if jV != 0 {
		U = jV
		c4 = jU
		goto jU
	}
	jW = jU
	goto eO
jV:
	jX = 0
	goto eP
jW:
	c6 = c5
	goto jX
eK:
	V = jZ
	c7 = jY
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sa = Fn3133(m, l0, V)
	a = m.M
	b = m.StepsLeft
	if sa == 0 {
		goto jZ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 == V {
		goto j0
	}
	sb = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = sb
	*(*int32)(unsafe.Add(a, uint32(c7))) = V
	c9 = V
j1:
	j0 = c9 + 12
	j1 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	if j1 != 0 {
		V = j1
		c7 = j0
		goto jY
	}
	j2 = j0
	goto eL
jZ:
	j3 = 0
	goto eM
j0:
	c9 = c8
	goto j1
eH:
	W = j5
	da = j4
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sc = Fn3133(m, l0, W)
	a = m.M
	b = m.StepsLeft
	if sc == 0 {
		goto j3
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db == W {
		goto j4
	}
	sd = *(*int32)(unsafe.Add(a, uint32(db)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = sd
	*(*int32)(unsafe.Add(a, uint32(da))) = W
	dc = W
j5:
	j6 = dc + 12
	j7 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if j7 != 0 {
		W = j7
		da = j6
		goto j2
	}
	j8 = j6
	goto eI
j3:
	j9 = 0
	goto eJ
j4:
	dc = db
	goto j5
eE:
	X = kb
	dd = ka
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	se = Fn3133(m, l0, X)
	a = m.M
	b = m.StepsLeft
	if se == 0 {
		goto j7
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de == X {
		goto j8
	}
	sf = *(*int32)(unsafe.Add(a, uint32(de)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = sf
	*(*int32)(unsafe.Add(a, uint32(dd))) = X
	df = X
j9:
	kc = df + 12
	kd = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if kd != 0 {
		X = kd
		dd = kc
		goto j6
	}
	ke = kc
	goto eF
j7:
	kf = 0
	goto eG
j8:
	df = de
	goto j9
eB:
	Y = kh
	dg = kg
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sg = Fn3133(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		goto kb
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == Y {
		goto kc
	}
	sh = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = sh
	*(*int32)(unsafe.Add(a, uint32(dg))) = Y
	di = Y
kd:
	ki = di + 12
	kj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if kj != 0 {
		Y = kj
		dg = ki
		goto ka
	}
	kk = ki
	goto eC
kb:
	kl = 0
	goto eD
kc:
	di = dh
	goto kd
ey:
	Z = kn
	dj = km
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	si = Fn3133(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	if si == 0 {
		goto kf
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == Z {
		goto kg
	}
	sj = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = sj
	*(*int32)(unsafe.Add(a, uint32(dj))) = Z
	dl = Z
kh:
	ko = dl + 12
	kp = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if kp != 0 {
		Z = kp
		dj = ko
		goto ke
	}
	kq = ko
	goto ez
kf:
	kr = 0
	goto eA
kg:
	dl = dk
	goto kh
ev:
	aa = kt
	dm = ks
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sk = Fn3133(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	if sk == 0 {
		goto kj
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == aa {
		goto kk
	}
	sl = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = sl
	*(*int32)(unsafe.Add(a, uint32(dm))) = aa
	do = aa
kl:
	ku = do + 12
	kv = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if kv != 0 {
		aa = kv
		dm = ku
		goto ki
	}
	kw = ku
	goto ew
kj:
	kx = 0
	goto ex
kk:
	do = dn
	goto kl
es:
	ab = kz
	dp = ky
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sm = Fn3133(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	if sm == 0 {
		goto kn
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq == ab {
		goto ko
	}
	sn = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = sn
	*(*int32)(unsafe.Add(a, uint32(dp))) = ab
	dr = ab
kp:
	kA = dr + 12
	kB = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	if kB != 0 {
		ab = kB
		dp = kA
		goto km
	}
	kC = kA
	goto et
kn:
	kD = 0
	goto eu
ko:
	dr = dq
	goto kp
ep:
	ac = kF
	ds = kE
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	so = Fn3133(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	if so == 0 {
		goto kr
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt == ac {
		goto ks
	}
	sp = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = sp
	*(*int32)(unsafe.Add(a, uint32(ds))) = ac
	du = ac
kt:
	kG = du + 12
	kH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if kH != 0 {
		ac = kH
		ds = kG
		goto kq
	}
	kI = kG
	goto eq
kr:
	kJ = 0
	goto er
ks:
	du = dt
	goto kt
em:
	ad = kL
	dv = kK
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sq = Fn3133(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	if sq == 0 {
		goto kv
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw == ad {
		goto kw
	}
	sr = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = sr
	*(*int32)(unsafe.Add(a, uint32(dv))) = ad
	dx = ad
kx:
	kM = dx + 12
	kN = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if kN != 0 {
		ad = kN
		dv = kM
		goto ku
	}
	kO = kM
	goto en
kv:
	kP = 0
	goto eo
kw:
	dx = dw
	goto kx
ej:
	ae = kR
	dy = kQ
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ss = Fn3133(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	if ss == 0 {
		goto kz
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz == ae {
		goto kA
	}
	st = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = st
	*(*int32)(unsafe.Add(a, uint32(dy))) = ae
	dA = ae
kB:
	kS = dA + 12
	kT = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if kT != 0 {
		ae = kT
		dy = kS
		goto ky
	}
	kU = kS
	goto ek
kz:
	kV = 0
	goto el
kA:
	dA = dz
	goto kB
eg:
	af = kX
	dB = kW
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	su = Fn3133(m, l0, af)
	a = m.M
	b = m.StepsLeft
	if su == 0 {
		goto kD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == af {
		goto kE
	}
	sv = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = sv
	*(*int32)(unsafe.Add(a, uint32(dB))) = af
	dD = af
kF:
	kY = dD + 12
	kZ = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	if kZ != 0 {
		af = kZ
		dB = kY
		goto kC
	}
	k0 = kY
	goto eh
kD:
	k1 = 0
	goto ei
kE:
	dD = dC
	goto kF
ed:
	ag = k3
	dE = k2
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sw = Fn3133(m, l0, ag)
	a = m.M
	b = m.StepsLeft
	if sw == 0 {
		goto kH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == ag {
		goto kI
	}
	sx = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = sx
	*(*int32)(unsafe.Add(a, uint32(dE))) = ag
	dG = ag
kJ:
	k4 = dG + 12
	k5 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	if k5 != 0 {
		ag = k5
		dE = k4
		goto kG
	}
	k6 = k4
	goto ee
kH:
	k7 = 0
	goto ef
kI:
	dG = dF
	goto kJ
ea:
	ah = k9
	dH = k8
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sy = Fn3133(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	if sy == 0 {
		goto kL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI == ah {
		goto kM
	}
	sz = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = sz
	*(*int32)(unsafe.Add(a, uint32(dH))) = ah
	dJ = ah
kN:
	la = dJ + 12
	lb = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	if lb != 0 {
		ah = lb
		dH = la
		goto kK
	}
	lc = la
	goto eb
kL:
	ld = 0
	goto ec
kM:
	dJ = dI
	goto kN
d7:
	ai = lf
	dK = le
kO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sA = Fn3133(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	if sA == 0 {
		goto kP
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL == ai {
		goto kQ
	}
	sB = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = sB
	*(*int32)(unsafe.Add(a, uint32(dK))) = ai
	dM = ai
kR:
	lg = dM + 12
	lh = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	if lh != 0 {
		ai = lh
		dK = lg
		goto kO
	}
	li = lg
	goto d8
kP:
	lj = 0
	goto d9
kQ:
	dM = dL
	goto kR
d4:
	aj = ll
	dN = lk
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sC = Fn3133(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	if sC == 0 {
		goto kT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if dO == aj {
		goto kU
	}
	sD = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = sD
	*(*int32)(unsafe.Add(a, uint32(dN))) = aj
	dP = aj
kV:
	lm = dP + 12
	ln = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	if ln != 0 {
		aj = ln
		dN = lm
		goto kS
	}
	lo = lm
	goto d5
kT:
	lp = 0
	goto d6
kU:
	dP = dO
	goto kV
d1:
	ak = lr
	dQ = lq
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sE = Fn3133(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	if sE == 0 {
		goto kX
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR == ak {
		goto kY
	}
	sF = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = sF
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ak
	dS = ak
kZ:
	ls = dS + 12
	lt = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if lt != 0 {
		ak = lt
		dQ = ls
		goto kW
	}
	lu = ls
	goto d2
kX:
	lv = 0
	goto d3
kY:
	dS = dR
	goto kZ
ab:
	lx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lx == 0 {
		goto k0
	}
	m.StepsLeft = b - 1
	sH = Fn3133(m, l0, lx)
	a = m.M
	b = m.StepsLeft
	if sH == 0 {
		dT = 0
		goto ac
	}
k0:
	dT = 1
	goto ac
Z:
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lz == 0 {
		goto k1
	}
	m.StepsLeft = b - 1
	sJ = Fn3133(m, l0, lz)
	a = m.M
	b = m.StepsLeft
	if sJ == 0 {
		dU = 0
		goto aa
	}
k1:
	dU = 1
	goto aa
X:
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lB == 0 {
		goto k2
	}
	m.StepsLeft = b - 1
	sL = Fn3133(m, l0, lB)
	a = m.M
	b = m.StepsLeft
	if sL == 0 {
		dV = 0
		goto Y
	}
k2:
	dV = 1
	goto Y
V:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lD == 0 {
		goto k3
	}
	m.StepsLeft = b - 1
	sN = Fn3133(m, l0, lD)
	a = m.M
	b = m.StepsLeft
	if sN == 0 {
		dW = 0
		goto W
	}
k3:
	dW = 1
	goto W
T:
	lF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lF == 0 {
		goto k4
	}
	m.StepsLeft = b - 1
	sP = Fn3133(m, l0, lF)
	a = m.M
	b = m.StepsLeft
	if sP == 0 {
		dX = 0
		goto U
	}
k4:
	dX = 1
	goto U
R:
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lH == 0 {
		goto k5
	}
	m.StepsLeft = b - 1
	sR = Fn3133(m, l0, lH)
	a = m.M
	b = m.StepsLeft
	if sR == 0 {
		dY = 0
		goto S
	}
k5:
	dY = 1
	goto S
P:
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lJ == 0 {
		goto k6
	}
	m.StepsLeft = b - 1
	sT = Fn3133(m, l0, lJ)
	a = m.M
	b = m.StepsLeft
	if sT == 0 {
		dZ = 0
		goto Q
	}
k6:
	dZ = 1
	goto Q
N:
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lL == 0 {
		goto k7
	}
	m.StepsLeft = b - 1
	sV = Fn3133(m, l0, lL)
	a = m.M
	b = m.StepsLeft
	if sV == 0 {
		d0 = 0
		goto O
	}
k7:
	d0 = 1
	goto O
L:
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lN == 0 {
		goto k8
	}
	m.StepsLeft = b - 1
	sX = Fn3133(m, l0, lN)
	a = m.M
	b = m.StepsLeft
	if sX == 0 {
		d1 = 0
		goto M
	}
k8:
	d1 = 1
	goto M
J:
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lP == 0 {
		goto k9
	}
	m.StepsLeft = b - 1
	sZ = Fn3133(m, l0, lP)
	a = m.M
	b = m.StepsLeft
	if sZ == 0 {
		d2 = 0
		goto K
	}
k9:
	d2 = 1
	goto K
H:
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lR == 0 {
		goto la
	}
	m.StepsLeft = b - 1
	s1 = Fn3133(m, l0, lR)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		d3 = 0
		goto I
	}
la:
	d3 = 1
	goto I
F:
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lT == 0 {
		goto lb
	}
	m.StepsLeft = b - 1
	s3 = Fn3133(m, l0, lT)
	a = m.M
	b = m.StepsLeft
	if s3 == 0 {
		d4 = 0
		goto G
	}
lb:
	d4 = 1
	goto G
D:
	lV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lV == 0 {
		goto lc
	}
	m.StepsLeft = b - 1
	s5 = Fn3133(m, l0, lV)
	a = m.M
	b = m.StepsLeft
	if s5 == 0 {
		d5 = 0
		goto E
	}
lc:
	d5 = 1
	goto E
B:
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lX == 0 {
		goto ld
	}
	m.StepsLeft = b - 1
	s7 = Fn3133(m, l0, lX)
	a = m.M
	b = m.StepsLeft
	if s7 == 0 {
		d6 = 0
		goto C
	}
ld:
	d6 = 1
	goto C
z:
	lZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lZ == 0 {
		goto le
	}
	m.StepsLeft = b - 1
	s9 = Fn3133(m, l0, lZ)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		d7 = 0
		goto A
	}
le:
	d7 = 1
	goto A
x:
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l3 == 0 {
		goto lf
	}
	m.StepsLeft = b - 1
	tb = Fn3133(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		d8 = 0
		goto y
	}
lf:
	d8 = 1
	goto y
dY:
	al = l5
	d9 = l4
lg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	tc = Fn3133(m, l0, al)
	a = m.M
	b = m.StepsLeft
	if tc == 0 {
		goto lh
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea == al {
		goto li
	}
	td = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = td
	*(*int32)(unsafe.Add(a, uint32(d9))) = al
	eb = al
lj:
	l6 = eb + 12
	l7 = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	if l7 != 0 {
		al = l7
		d9 = l6
		goto lg
	}
	l8 = l6
	goto dZ
lh:
	l9 = 0
	goto d0
li:
	eb = ea
	goto lj
bH:
	te = *(*int32)(unsafe.Add(a, uint32(ec)+104))
	*(*int32)(unsafe.Add(a, uint32(ec)+104)) = te - 1
	goto bI
}
func Fn3559(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cI, aI, cJ, cK, k, aJ, aK, aL, aM, aN, cL, cM, cN, q, cO int32
	var aO, cP, t, N, aP, aQ, aR, aS, aT, aU, cQ, cR, aV, aW, aX, cS int32
	var aY, O, P, aZ, cT, a0, a1, a2, g, e, l, u, Q, cU, cV, cW int32
	var cX, a3, a4, o, R, a5, cY, cZ, c, c0, S, T, a6, a7, U, a8 int32
	var V, a9, ba, c1, bb, bc, W, v, f, j, bd, be, c2, bf, bg, bh int32
	var c3, c4, c5, X, c6, c7, w, c8, bi, c9, da, db, Y, dc, dd, de int32
	var df, Z, dg, dh, bj, di, dj, aa, dk, dl, x, dm, dn, do, dp, dq int32
	var bk, dr, ds, ab, dt, du, y, dv, dw, dx, dy, dz, dA, bl, dB, dC int32
	var bm, dD, dE, dF, bn, dG, dH, ac, dI, dJ, z, dK, dL, ad, dM, dN int32
	var ae, dO, dP, A, bo, dQ, dR, dS, dT, dU, dV, dW, dX, af, bp, bq int32
	var br, ag, bs, bt, bu, r, dY, dZ, d0, bv, d1, d2, d3, bw, d4, d5 int32
	var ah, d6, d7, ai, d8, d9, B, ea, eb, ec, ed, bx, ee, ef, eg, eh int32
	var ei, ej, ek, by, el, em, aj, en, eo, C, bz, ep, eq, er, bA, es int32
	var et, eu, ev, ew, bB, ex, ey, bC, ak, ez, D, al, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, am, eJ, eK, an, eL, eM, E, eN, bD, eO, eP int32
	var eQ, eR, bE, eS, eT, ao, eU, eV, F, eW, eX, eY, eZ, bF, e0, e1 int32
	var e2, e3, bG, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bH, ff int32
	var fg, ap, fh, fi, G, bI, fj, fk, fl, bJ, fm, fn, fo, fp, fq, fr int32
	var fs, bK, ft, fu, aq, fv, fw, H, fx, fy, bL, fz, fA, n, bM, bN int32
	var bO, bP, fB, ar, bQ, fC, as, bR, fD, fE, d, s, fF, fG, bS, fH int32
	var I, at, fI, fJ, fK, bT, fL, fM, fN, fO, fP, fQ, fR, bU, fS, bV int32
	var bW, h, bX, bY, au, bZ, av, b0, fT, fU, fV, b1, b2, fW, b3, aw int32
	var ax, b4, fX, fY, fZ, f0, f1, f2, f3, f4, b5, f5, b6, f6, b7, f7 int32
	var J, ay, f8, f9, ga, b8, gb, gc, gd, ge, gf, gg, gh, b9, gi, ca int32
	var cb, i, cc, cd, az, ce, aA, cf, gj, gk, gl, cg, ch, gm, ci, aB int32
	var aC, cj, gn, gp, gq, gr, gs, gt, gu, gv, ck, gw, cl, gx, cm, gy int32
	var aD, gz, gA, gB, gC, cn, co, gD, cp, gE, aE, gF, gG, gH, gI, cq int32
	var cr, gJ, cs, gK, gL, gM, gN, gO, gP, ct, gQ, K, aF, cu, cv, cw int32
	var cx, cy, gR, gS, cz, gT, cA, aG, aH, cB, gU, cC, cD, cE, cF, cG int32
	var gV, cH, gW, L, gX int32
	var gY, gZ, g0, g1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cT, db, dx, dA, dS, dV, d0, d3, ed, ei, er, eu, eD, eG, eZ, e3
	_, _, _, _, _, _, _, _, _, _, _ = e6, e9, fc, fl, fq, fQ, fV, f3, gg, gl, gu
	p = l1
	cI = m.G0
	aI = cI + -64
	m.G0 = aI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if cJ != 0 {
		goto J
	}
K:
	cH = 0
	gW = m.G0
	L = gW - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	m.StepsLeft = b - 1
	gX = Fn10873(m, 8584077, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = gX
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	k = *(*int32)(unsafe.Add(a, uint32(cK)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+69)))
	if aJ == p {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+69)) = uint8(p)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+68)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if aL|aM != 0 {
		goto L
	}
	if base.B2i32(aK&1 == 0)|base.B2i32(p != 2) != 0 {
		goto j
	}
	aN = 0
M:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aM
	gY = *(*int64)(unsafe.Add(a, uint32(k)+36))
	gZ = *(*int64)(unsafe.Add(a, uint32(k)+52))
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = gZ
	*(*int64)(unsafe.Add(a, uint32(k)+52)) = gY
	cL = aN & 1
	*(*uint8)(unsafe.Add(a, uint32(k)+68)) = uint8(cL)
j:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if cM != 0 {
		goto N
	}
b:
	goto K
L:
	aN = aK ^ 1
	goto M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	q = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if !(uint32(cO) < 5) {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if aO != 0 {
		goto O
	}
P:
	cT = base.B2i32(p == 2)
	if p == 2 {
		goto Q
	}
	a0 = -9
R:
	if p == 2 {
		goto S
	}
	a1 = 8
T:
	if p == 2 {
		goto U
	}
	a2 = 3544
V:
	g = l0
	e = aI
	l = k
	u = q
	Q = aJ
	cU = a0
	cV = a1
	cW = base.B2i32(p == 1)
	cX = l0 + a2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+2628)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+2624))
	if a4 == a3 {
		goto k
	}
	o = a4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if R&cV == 0 {
		as = R
		goto h
	}
	a5 = R & cU
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a5
	cY = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if cY == 0 {
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	c = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if 5 <= uint32(c0) {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[7])))
	if uint32(T) <= 12 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8611787
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+36))
	t = cP
	N = aO
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = N << 2
	aQ = t + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aQ-4)))
	if aR&7 != 0 {
		O = t
		P = -1
		goto l
	}
	aS = aQ - 8
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT&3 != 1 {
		O = t
		P = -2
		goto l
	}
	aU = int32(uint32(aT) >> 2)
	cQ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ-16)))
	aV = aU - int32(uint32(cR)>>21)
	if uint32(aV) <= uint32(aU) {
		goto ac
	}
	aW = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aW<<2 | 1
	aX = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aP-4))))
	if cS&7 != 0 {
		goto ae
	}
	aY = -2
af:
	O = aX
	P = aY
l:
	aZ = P + N
	if aZ != 0 {
		t = O
		N = aZ
		goto ab
	}
	goto P
ac:
	aW = aV
	goto ad
ae:
	aY = -1
	goto af
Q:
	a0 = -5
	goto R
S:
	a1 = 4
	goto T
U:
	a2 = 3540
	goto V
ag:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if uint32(gP) < 5 {
		goto ah
	}
	goto c
k:
	fD = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if fD == 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(fE)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if s == 0 {
		goto ai
	}
aj:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	switch fG {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	default:
		goto c
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto b
h:
	bR = as << 8 & -4096
	if bR != 0 {
		o = bR
		goto X
	}
	goto k
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[8]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[9]))))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 == V&65535 {
		goto as
	}
	bb = a8
	bc = V
at:
	W = bb
	v = bc
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = o + W&65535
	j = f & -1048576
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 != 0 {
		goto av
	}
	if bd != 0 {
		goto n
	}
	c4 = 0
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(c5)>>(uint(int32(uint32(f)>>3))%32))&1 == c4 {
		goto a
	}
n:
	switch T {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	default:
		goto ap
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
	case 12:
		goto aH
	}
aI:
	a7 = cW
	goto m
Z:
	a6 = int32(1) << (uint(T) % 32)
	if a6&8121 != 0 {
		goto aI
	}
	if a6&6 != 0 {
		a7 = 0
		goto m
	}
	goto aa
as:
	a9 = int32(uint32(V) >> 16)
	ba = U + a9
	if ba&65535 == 4096 {
		as = a5
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a9+o)))
	bb = ba
	bc = c1
	goto at
aJ:
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = fC
	goto h
a:
	bM = W + U
	bN = 65535
	bO = bM & bN
	if base.B2i32(4095 < uint32(bO))|base.B2i32(bO != v&bN) == 0 {
		goto aK
	}
	ar = bM
	bQ = v
aL:
	if ar&65535 != 4096 {
		W = ar
		v = bQ
		goto au
	}
	goto aJ
av:
	if bd != 0 {
		goto a
	}
	be = j - -64
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be+int32(uint32(f)>>6)&16380-256)))))
	bf = int32(uint32(f) >> 3)
	if int32(uint32(c2)>>(uint(bf)%32))&1 != 0 {
		goto a
	}
	bg = 1
	bh = bf&131071 + bg
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be+int32(uint32(bh)>>3)&32764-256)))))
	if int32(uint32(c3)>>(uint(bh)%32))&bg != 0 {
		goto n
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = 0
	goto a
aH:
	aq = 0
	if f == aq {
		H = aq
		goto o
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if fv != 0 {
		H = aq
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fw
	H = c
o:
	m.StepsLeft = b - 1
	Fn3446(m, f, c)
	a = m.M
	b = m.StepsLeft
	fx = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if fx == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bL = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+84)))
	if fz == 6 {
		goto aM
	}
aN:
	if H == 0 {
		goto a
	}
	n = H
	goto e
az:
	ap = 0
	if f == ap {
		G = ap
		goto p
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if fh != 0 {
		G = ap
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fi
	G = c
p:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if bI == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	m.StepsLeft = b - 1
	fl = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8457397)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ == fm {
		goto q
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bJ))
q:
	fn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fn != 0 {
		goto aO
	}
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if fr == 0 {
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bK = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+84)))
	if ft == 6 {
		goto aQ
	}
aR:
	if G != 0 {
		n = G
		goto e
	}
	goto a
aG:
	ao = 0
	if f == ao {
		F = ao
		goto r
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eU != 0 {
		F = ao
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eV
	F = c
r:
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+24))
	m.StepsLeft = b - 1
	eZ = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8519920)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if bF != e0 {
		goto aS
	}
aT:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	m.StepsLeft = b - 1
	e3 = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, c, f+20, 8477795)
	a = m.M
	b = m.StepsLeft
	bG = 8519358
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	m.StepsLeft = b - 1
	e6 = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, c, f+4, bG)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, c, f+12, bG)
	a = m.M
	b = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	m.StepsLeft = b - 1
	fc = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, c, f+96, 8502719)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if fd == 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bH = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+84)))
	if ff == 6 {
		goto aU
	}
aV:
	if F != 0 {
		n = F
		goto e
	}
	goto a
ax:
	an = 0
	if f == an {
		E = an
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eL != 0 {
		E = an
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eM
	E = c
s:
	eN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 3 <= uint32(eN) {
		goto aW
	}
aX:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if eQ == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bE = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+84)))
	if eS == 6 {
		goto aY
	}
aZ:
	if E != 0 {
		n = E
		goto e
	}
	goto a
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ak = 0
	if f == ak {
		D = ak
		goto t
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ez != 0 {
		D = ak
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bC
	D = c
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if eA != 1 {
		goto a0
	}
	if al == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+24))
	m.StepsLeft = b - 1
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8470205)
	a = m.M
	b = m.StepsLeft
u:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if eH == 0 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	am = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+84)))
	if eJ == 6 {
		goto a1
	}
a2:
	if D != 0 {
		n = D
		goto e
	}
	goto a
ay:
	aj = 0
	if f == aj {
		C = aj
		goto v
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if en != 0 {
		C = aj
		goto v
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eo
	C = c
v:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz&32 != 0 {
		goto a3
	}
	if bz&16 != 0 {
		goto a4
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+24))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, f+8, 8524488)
	a = m.M
	b = m.StepsLeft
	bA = 8524476
a5:
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+24))
	m.StepsLeft = b - 1
	eu = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, c, f+12, bA)
	a = m.M
	b = m.StepsLeft
a4:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if ev == 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bB = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+84)))
	if ex == 6 {
		goto a6
	}
a7:
	if C != 0 {
		n = C
		goto e
	}
	goto a
aB:
	ai = 0
	if f == ai {
		B = ai
		goto w
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if d8 != 0 {
		B = ai
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d9
	B = c
w:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.StepsLeft = b - 1
	ed = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8505363)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if bx != ee {
		goto a8
	}
a9:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ef&16 != 0 {
		goto ba
	}
bb:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if ej == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(by)+84)))
	if el == 6 {
		goto bc
	}
bd:
	if B != 0 {
		n = B
		goto e
	}
	goto a
aE:
	ae = 0
	if f == ae {
		A = ae
		goto x
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dO != 0 {
		A = ae
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dP
	A = c
x:
	bo = 8
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	m.StepsLeft = b - 1
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, c, f+bo, 8471142)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, c, f+12, 8429445)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+48))
	m.StepsLeft = b - 1
	m.T0[dX].(func(*base.Module, int32, int32, int32, int32))(m, e+bo, c, f+48, 8536707)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af == 0 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if bp == 0 {
		goto y
	}
	bq = af + 8
	if bq != 0 {
		goto be
	}
	br = 4
bf:
	ag = br
	bs = bp
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, c, ag)
	a = m.M
	b = m.StepsLeft
	bt = bs - 1
	if bt != 0 {
		ag = ag + 4
		bs = bt
		goto bg
	}
y:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = bu & -4
	switch bu&3 - 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn4975(m, r, c)
	a = m.M
	b = m.StepsLeft
g:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if d4 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	ah = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+84)))
	if d6 == 6 {
		goto bj
	}
bk:
	if A != 0 {
		n = A
		goto e
	}
	goto a
aw:
	ac = 0
	if f == ac {
		z = ac
		goto z
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dI != 0 {
		z = ac
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dJ
	z = c
z:
	m.StepsLeft = b - 1
	Fn6880(m, f, c)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if dK == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	ad = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+84)))
	if dM == 6 {
		goto bl
	}
bm:
	if z != 0 {
		n = z
		goto e
	}
	goto a
aF:
	ab = 0
	if f == ab {
		y = ab
		goto A
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dt != 0 {
		y = ab
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = du
	y = c
A:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, c, f+8, 8508814)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	m.StepsLeft = b - 1
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, f+12, 8493045)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bl
	if bl != 0 {
		goto bn
	}
bo:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if dE == 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bn = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+84)))
	if dG == 6 {
		goto bp
	}
bq:
	if y != 0 {
		n = y
		goto e
	}
	goto a
aD:
	aa = 0
	if f == aa {
		x = aa
		goto B
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dk != 0 {
		x = aa
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dl
	x = c
B:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if dm&1 == 0 {
		goto br
	}
bs:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if dp == 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bk = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+84)))
	if dr == 6 {
		goto bt
	}
bu:
	if x != 0 {
		n = x
		goto e
	}
	goto a
aC:
	X = 0
	if f == X {
		w = X
		goto C
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if c6 != 0 {
		w = X
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c7
	w = c
C:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bi
	if bi != 0 {
		goto bv
	}
bw:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) < 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8468096)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de != 0 {
		goto bx
	}
	Z = 0
by:
	if Y == Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
D:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+2612))
	if dg == 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+2608))
	bj = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+84)))
	if di == 6 {
		goto bz
	}
bA:
	if w != 0 {
		n = w
		goto e
	}
	goto a
bv:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, e+60, 8483336)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	Z = df
	goto by
bz:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if dj != 2 {
		goto d
	}
	goto bA
br:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dn != 0 {
		goto ar
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if do != 0 {
		goto aq
	}
	goto bs
bt:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+28)))
	if ds != 2 {
		goto d
	}
	goto bu
bn:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+48))
	m.StepsLeft = b - 1
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32))(m, e+8, c, e+60, 8536499)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm != dD {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	m.StepsLeft = b - 1
	Fn3447(m, f, e+8)
	a = m.M
	b = m.StepsLeft
	goto bo
bB:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bm))
	goto bC
bp:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+28)))
	if dH != 2 {
		goto d
	}
	goto bq
bl:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+28)))
	if dN != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3560(m, ad, f)
	a = m.M
	b = m.StepsLeft
	goto bm
be:
	br = bq
	goto bf
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8508424)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == bw {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bw | 2
	goto g
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	m.StepsLeft = b - 1
	d0 = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8409743)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == bv {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bv | 1
	goto g
bj:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+28)))
	if d7 != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3561(m, ah, f)
	a = m.M
	b = m.StepsLeft
	goto bk
a8:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bx))
	goto a9
ba:
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+44))
	m.StepsLeft = b - 1
	ei = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, c, f+16, 8467042)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(by)+28)))
	if em != 2 {
		goto d
	}
	goto bd
a3:
	bA = 8505363
	goto a5
a6:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+28)))
	if ey != 2 {
		goto d
	}
	goto a7
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+28))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, c, e+8, 8479317)
	a = m.M
	b = m.StepsLeft
	goto u
a1:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(am)+28)))
	if eK != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3561(m, am, f)
	a = m.M
	b = m.StepsLeft
	goto a2
aW:
	bD = 8
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+48))
	m.StepsLeft = b - 1
	m.T0[eP].(func(*base.Module, int32, int32, int32, int32))(m, e+bD, c, f+bD, 8538090)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+28)))
	if eT != 2 {
		goto d
	}
	goto aZ
aS:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bF))
	goto aT
aU:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+28)))
	if fg != 2 {
		goto d
	}
	goto aV
aO:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	m.StepsLeft = b - 1
	fq = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, c, f+4, 8457179)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+28)))
	if fu != 2 {
		goto d
	}
	goto aR
aM:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+28)))
	if fA != 2 {
		goto d
	}
	goto aN
aK:
	bP = int32(uint32(v) >> 16)
	fB = *(*int32)(unsafe.Add(a, uint32(bP+o)))
	ar = U + bP
	bQ = fB
	goto aL
f:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2628)))
	if gO != 0 {
		goto W
	}
	goto ag
ai:
	fF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if fF == 0 {
		goto f
	}
	goto aj
ao:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cs
	gK = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(gK)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9223372036854775807
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if gL != 0 {
		goto bE
	}
bF:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if 3 <= uint32(gN) {
		goto c
	}
	goto f
an:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cp
	gE = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cp
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9223372036854775807
	aE = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != 0 {
		goto bG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if gI == 2 {
		goto bH
	}
	cq = 3544
bI:
	m.StepsLeft = b - 1
	Fn3553(m, d, gH+cq+832)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cr != 0 {
		aE = cr
		goto E
	}
bJ:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if uint32(gJ) < 3 {
		goto f
	}
	goto c
am:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cm
	gy = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cm
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9223372036854775807
	aD = s
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto bK
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if gC == 2 {
		goto bL
	}
	cn = 3544
bM:
	m.StepsLeft = b - 1
	Fn3553(m, d, gB+cn+832)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if co != 0 {
		aD = co
		goto F
	}
bN:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if uint32(gD) < 3 {
		goto f
	}
	goto c
al:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = b7
	f7 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(f7)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9223372036854775807
	J = d + 12
	ay = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != 0 {
		goto bO
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if gb == 3 {
		goto bP
	}
bQ:
	if ga == 2 {
		goto bR
	}
	ca = 3544
bS:
	cb = b8 + ca + 832
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	if i != 0 {
		goto bU
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if gn == 4 {
		goto bV
	}
bW:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cl != 0 {
		ay = cl
		goto G
	}
bX:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if uint32(gx) < 3 {
		goto f
	}
	goto c
ak:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bS
	fH = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9223372036854775807
	I = d + 12
	at = s
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto bY
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if fL == 3 {
		goto bZ
	}
b0:
	if fK == 2 {
		goto b1
	}
	bV = 3544
b2:
	bW = bT + bV + 832
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if h != 0 {
		goto b4
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if fX == 4 {
		goto b5
	}
b6:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if b6 != 0 {
		at = b6
		goto H
	}
b7:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if uint32(f6) < 3 {
		goto f
	}
	goto c
bY:
	m.StepsLeft = b - 1
	fI = Fn3562(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto b7
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	at = fJ
	goto H
bZ:
	fM = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fM)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(fN) {
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+52))
	m.StepsLeft = b - 1
	fQ = m.T0[fP].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bT
	fR = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(fR)
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(bU)
	fS = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(fS)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400816
	goto b0
b1:
	bV = 3540
	goto b2
b4:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bX&1 != 0 {
		goto b8
	}
	bY = bX & -2
b9:
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = -2
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(au&bZ)+4)) = av | au&b0
	*(*int32)(unsafe.Add(a, uint32(av&bZ)+8)) = au | av&b0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+32))
	m.StepsLeft = b - 1
	fV = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+1748))
	if b2 != 0 {
		goto ca
	}
	b4 = h | 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b1)+1748)) = h
cb:
	goto b3
b8:
	bY = 0
	goto b9
ca:
	fW = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b3 = -2
	aw = fW & b3
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax&b3)+8)) = ax&1 | h
	goto cb
b5:
	fY = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fY)
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(fZ) {
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+52))
	m.StepsLeft = b - 1
	f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f0
	f4 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(f4)
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(b5)
	f5 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(f5)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400816
	goto b6
bO:
	m.StepsLeft = b - 1
	f8 = Fn3562(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if f8 == 0 {
		goto bX
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ay = f9
	goto G
bP:
	gc = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(gc)
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(gd) {
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+52))
	m.StepsLeft = b - 1
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b8
	gh = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(gh)
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(b9)
	gi = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(gi)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400816
	goto bQ
bR:
	ca = 3540
	goto bS
bU:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cc&1 != 0 {
		goto cc
	}
	cd = cc & -2
cd:
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = -2
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(az&ce)+4)) = aA | az&cf
	*(*int32)(unsafe.Add(a, uint32(aA&ce)+8)) = az | aA&cf
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(i)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+32))
	m.StepsLeft = b - 1
	gl = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, i, d)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+1748))
	if ch != 0 {
		goto ce
	}
	cj = i | 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(cg)+1748)) = i
cf:
	goto bT
cc:
	cd = 0
	goto cd
ce:
	gm = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = -2
	aB = gm & ci
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC&ci)+8)) = aC&1 | i
	goto cf
bV:
	gp = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(gp)
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(gq) {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+52))
	m.StepsLeft = b - 1
	gu = m.T0[gt].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gr
	gv = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(gv)
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(ck)
	gw = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(gw)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400816
	goto bW
bK:
	m.StepsLeft = b - 1
	gz = Fn3563(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		goto bN
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aD = gA
	goto F
bL:
	cn = 3540
	goto bM
bG:
	m.StepsLeft = b - 1
	gF = Fn3554(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		goto bJ
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aE = gG
	goto E
bH:
	cq = 3540
	goto bI
bE:
	m.StepsLeft = b - 1
	gM = Fn3564(m, d, e+8)
	a = m.M
	b = m.StepsLeft
	if gM != 0 {
		goto bD
	}
	goto bF
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if ct != 0 {
		goto cg
	}
ch:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+69)))
	if gU == Q {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+69)) = uint8(Q)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+68)))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if cD|cE != 0 {
		goto ci
	}
	if Q != 2 {
		goto i
	}
	cF = 0
	if cC&1 == cF {
		goto i
	}
	cG = cF
cj:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = cD
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = cE
	g0 = *(*int64)(unsafe.Add(a, uint32(l)+36))
	g1 = *(*int64)(unsafe.Add(a, uint32(l)+52))
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = g1
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = g0
	gV = cG & 1
	*(*uint8)(unsafe.Add(a, uint32(l)+68)) = uint8(gV)
i:
	m.G0 = e - -64
	m.StepsLeft = b
	return
cg:
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+36))
	K = gQ
	aF = ct
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = aF << 2
	cv = K + cu
	cw = *(*int32)(unsafe.Add(a, uint32(cv-4)))
	if cw&7 != 0 {
		aG = K
		aH = -1
		goto I
	}
	cx = cv - 8
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy&3 != 1 {
		aG = K
		aH = -2
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR-16)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = int32(uint32(gS)>>19)&8188 + cy
	cz = *(*int32)(unsafe.Add(a, uint32(u)+36))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cz+cu-4))))
	if gT&7 != 0 {
		goto cl
	}
	cA = -2
cm:
	aG = cz
	aH = cA
I:
	cB = aH + aF
	if cB != 0 {
		K = aG
		aF = cB
		goto ck
	}
	goto ch
cl:
	cA = -1
	goto cm
ci:
	cG = cC ^ 1
	goto cj
}
func Fn4325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fa, fb, d, fc, fd, ap, bC, aq, fe, ff, fg, ar, fh, fi, A, fj int32
	var fk, bD, fl, B, fm, fn, bE, fo, bF, fp, bG, fq, fr, fs, b, as int32
	var ft, u, bH, bI, fu, bJ, bK, h, e, fv, fw, fx, at, fy, k, bL int32
	var fz, fA, fB, bM, fC, fD, fE, bN, fF, fG, au, fH, fI, fJ, bO, fK int32
	var fL, fM, fN, fO, bP, fP, fQ, fR, fS, bQ, fT, fU, fV, bR, fW, fX int32
	var fY, bS, fZ, f0, av, f1, f2, f3, bT, f4, f5, f6, f7, f8, bU, bV int32
	var f9, ga, gb, bW, gc, gd, ge, bX, gf, gg, aw, gh, gi, gj, bY, gk int32
	var bZ, gl, gm, gn, b0, b1, gp, gq, gr, b2, gs, gt, gu, ax, gv, b3 int32
	var b4, n, b5, gw, b6, ay, b7, az, gx, C, D, b8, b9, ca, E, cb int32
	var cc, cd, ce, gy, gz, x, gA, gB, y, g, aA, gC, aB, cf, aC, gD int32
	var aD, cg, ch, F, ci, gE, cj, gF, G, ck, H, gG, cl, gH, gI, cm int32
	var gJ, gK, gL, cn, gM, gN, aE, gO, gP, gQ, co, gR, gS, gT, gU, gV int32
	var gW, cp, gX, gY, gZ, cq, g0, g1, aF, g2, g3, g4, cr, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, I, cs, he, hf, hg, ct, hh, hi, hj, cu int32
	var hk, hl, aG, hm, hn, ho, cv, hp, cw, hq, hr, hs, cx, cy, ht, hu int32
	var hv, cz, hw, cA, cB, aH, cC, cD, hx, hy, o, hz, hA, cE, aI, hB int32
	var hC, hD, hE, hF, cF, hG, hH, hI, hJ, hK, hL, hM, hN, aJ, cG, hO int32
	var hP, hQ, cH, hR, hS, hT, cI, hU, hV, aK, hW, hX, hY, cJ, hZ, h0 int32
	var h1, h2, h3, cK, cL, h4, h5, h6, cM, h7, h8, h9, ia, ib, ic, id int32
	var cN, cO, cP, ie, ig, aL, cQ, ih, ii, ij, cR, ik, il, im, aM, cS int32
	var in, io, ip, cT, iq, ir, is, cU, it, iu, aN, iv, iw, ix, cV, iy int32
	var iz, iA, iB, iC, cW, cX, iD, iE, iF, cY, iG, iH, iI, iJ, cZ, c0 int32
	var iK, iL, iM, iN, iO, c1, aO, c2, J, c3, c4, iP, iQ, iR, c5, iS int32
	var iT, iU, c6, iV, iW, aP, iX, iY, iZ, c7, i0, i1, i2, i3, i4, c8 int32
	var aQ, i5, aR, i6, i7, i8, c9, da, aS, i9, ja, jb, K, L, N, O int32
	var db, dc, jc, dd, jd, je, jf, de, df, jg, jh, ji, dg, jj, jk, jl int32
	var dh, jm, jn, aT, jo, jp, jq, di, jr, js, jt, ju, jv, dj, dk, dl int32
	var jw, jx, jy, dm, jz, jA, jB, dn, jC, jD, aU, jE, jF, jG, do, jH int32
	var dp, jI, jJ, aV, jK, P, Q, R, dq, jL, jM, dr, jN, ds, S, jO int32
	var dt, T, du, jP, aW, jQ, jR, aX, dv, jS, jT, jU, aY, jV, dw, U int32
	var dx, jW, aZ, jX, jY, a0, dy, jZ, j0, j1, j2, j3, V, dz, j4, a1 int32
	var j5, j6, p, j7, j8, j9, dA, dB, r, dC, ka, W, kb, kc, kd, ke int32
	var a2, a3, kf, dD, kg, dE, kh, ki, kj, dF, kk, kl, km, dG, kn, ko int32
	var a4, kp, kq, kr, dH, ks, kt, ku, kv, kw, kx, ky, dI, dJ, dK, kz int32
	var kA, kB, dL, kC, kD, kE, dM, kF, kG, a5, kH, kI, kJ, dN, kK, dO int32
	var kL, kM, a6, kN, X, Y, Z, dP, kO, kP, dQ, dR, dS, aa, dT, kQ int32
	var a7, kR, kS, a8, dU, kT, kU, kV, a9, kW, dV, ab, dW, kX, ba, kY int32
	var kZ, bb, dX, k0, k1, k2, k3, ac, dY, k4, bc, k5, k6, v, ad, dZ int32
	var k7, k8, k9, d0, la, lb, lc, d1, ld, le, bd, lf, lg, lh, d2, li int32
	var lj, lk, ll, lm, d3, ln, lo, d4, ae, d5, af, lp, d6, lq, lr, d7 int32
	var ls, lt, lu, d8, lv, lw, be, lx, ly, lz, d9, lA, lB, lC, lD, lE int32
	var lF, lG, ea, lH, lI, lJ, eb, lK, lL, bf, lM, lN, lO, ec, lP, lQ int32
	var lR, lS, lT, lU, lV, ed, ee, s, ef, lW, ag, lX, lY, lZ, l7, bg int32
	var bh, l8, eg, l9, eh, ma, mb, mc, ei, md, me, mf, ej, mg, mh, bi int32
	var mi, mj, mk, ek, ml, mm, mn, mo, mp, mq, mr, el, em, ms, mt, mu int32
	var en, mv, mw, mx, eo, my, mz, bj, mA, mB, mC, ep, mD, eq, mE, mF int32
	var bk, mG, ah, j, mH, ai, mI, er, aj, mJ, bl, es, mK, mL, mM, bm int32
	var mN, et, ak, eu, mO, bn, mP, mQ, bo, ev, mR, mS, mT, ew, mU, mV int32
	var ex, al, ey, am, mW, ez, mX, mY, eA, mZ, m0, m1, eB, m2, m3, bp int32
	var m4, m5, m6, eC, m7, m8, m9, na, nb, nc, nd, eD, ne, nf, ng, eE int32
	var nh, ni, bq, nj, nk, nl, eF, nm, nn, no, np, nq, nr, ns, eG, eH int32
	var t, eI, nt, an, nu, nv, nw, nx, br, bs, ny, eJ, nz, eK, nA, nB int32
	var nC, eL, nD, nE, nF, eM, nG, nH, bt, nI, nJ, nK, eN, nL, nM, nN int32
	var nO, nP, nQ, nR, eO, eP, eQ, eR, nS, nT, nU, eS, nV, nW, nX, eT int32
	var nY, nZ, bu, n0, n1, n2, eU, n3, eV, n4, n5, bv, n6, i, bw, w int32
	var n7, n8, bx, n9, oa, ob, eW, oc, od, oe, by, bz, of, og, oh, eX int32
	var oi, oj, ok, eY, ol, om, l, on, oo, eZ, op, oq, e0, f, or, os int32
	var ot, ou, ov, ow, e1, e2, e3, ox, oy, oz, oA, bA int32
	var e4, e5, e6, q, z, e7, oB, oC, bB, e8, e9 int64
	var ao float64
	fa = l4
	fb = m.G0
	d = fb - 352
	m.G0 = d
	m.StepsLeft = c - 1
	Fn4323(m, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if fc&3 == 2 {
		bA = d
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if fd&1 != 0 {
		bA = d
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	bC = ap & 3
	if 2 <= uint32(bC) {
		goto M
	}
	ar = ap & -4
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if fh&1 != 0 {
		goto N
	}
	A = ar
O:
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if fj&1 != 0 {
		goto P
	}
	bD = A
Q:
	fl = *(*int32)(unsafe.Add(a, uint32(bD+32)))
	B = fl
q:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = l1 + 16
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = fm
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = B
	fn = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if bE != 0 {
		goto R
	}
	bF = 0
S:
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	fr = *(*int32)(unsafe.Add(a, uint32(l6)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	b = d + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = b | 4
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	e4 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = e4
	ft = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(ft)
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = u
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = e5
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = e4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fs
	bH = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bH
	bI = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bI
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = fr
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(fa)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = bF + fn
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = e5
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = -64512
	bJ = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = bJ
	bK = fq & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+321)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(d)+323)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(d)+322)) = uint8(base.B2i32(bK|bG == u))
	h = m.G0
	e = h + -64
	m.G0 = e
	fv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fv + as
	fw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw + as
	fx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	e6 = *(*int64)(unsafe.Add(a, uint32(fx)))
	if e6&-4294967296 != -498216206336 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = h + -40
	*(*uint32)(unsafe.Add(a, uint32(e)+32)) = uint32(e6)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = at + 12
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fy
	k = d + 32
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bL == fz {
		goto U
	}
	bM = bL
V:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+fC))) = uint8(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = fE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	au = bN
W:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fH == au {
		goto X
	}
	bO = au
Y:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+fK))) = uint8(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM + 1
Z:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO + bP
	m.StepsLeft = c - 1
	Fn4706(m, b, bP)
	a = m.M
	c = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+4)))
	if fR&48 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 2
	ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = h + -52
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax + 48
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gv
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	n = h + -44
	b5 = h + -53
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(gw)
	q = *(*int64)(unsafe.Add(a, uint32(b4)))
	z = q & -4294967296
	if z|4294967296 == -493921239040 {
		goto g
	}
	if z == -541165879296 {
		goto ab
	}
	if 18446743528248705023 < uint64(q) {
		goto j
	}
	ao = base.F64_reinterpret_i64(q)
	b6 = 0
	if base.B2i32(base.F64_ge(ao, float64(-9.223372036854776e+18)) == b6)|base.B2i32(9218868437227405311 < uint64(q&9223372036854775807))|base.B2i32(base.F64_le(ao, float64(9.223372036854775e+18)) == b6) != 0 {
		goto j
	}
	e7 = base.I64_trunc_sat_f64_s(ao)
	if 4294967294 < uint64(e7) {
		goto j
	}
	if base.F64_eq(ao, base.F64_convert_i64_s(e7)) != 0 {
		goto g
	}
j:
	if z == -541165879296 {
		goto r
	}
	if z != -485331304448 {
		goto ac
	}
	cb = base.I32_wrap_i64(q) | 4
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	x = cb
k:
	switch x & 7 {
	case 0:
		goto ad
	default:
	case 4:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	y = 1
h:
	if y == 0 {
		goto ae
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	gE = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(gE)))
	if base.B2i32(uint32(cj) < 25493792)|base.B2i32(25494656 <= uint32(cj)) != 0 {
		goto t
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+316))
	oB = *(*int64)(unsafe.Add(a, uint32(gF)))
	if 18446743536838639615 < uint64(oB) {
		goto t
	}
	G = d + 32
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(ci)))
	cl = *(*int32)(unsafe.Add(a, uint32(gG)))
	if base.B2i32(25494368 <= uint32(cl))&base.B2i32(uint32(cl) < 25494656) == 0 {
		goto af
	}
	if H == ck {
		goto ag
	}
	cp = H
ah:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gY = 53
	*(*uint8)(unsafe.Add(a, uint32(cp+gX))) = uint8(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cq = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	aF = cq
ai:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g2 == aF {
		goto aj
	}
	cr = aF
ak:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cr+g5))) = uint8(g6)
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g7 + 1
l:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g9 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 1)
	a = m.M
	c = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(b)+316))
	m.StepsLeft = c - 1
	hb = Fn4731(m, b, ha, 0, 1)
	a = m.M
	c = m.StepsLeft
	hc = *(*int32)(unsafe.Add(a, uint32(F)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	I = *(*int32)(unsafe.Add(a, uint32(hd)))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cs == he {
		goto al
	}
	ct = cs
am:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hi = 12
	*(*uint8)(unsafe.Add(a, uint32(ct+hh))) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cu = hj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	aG = cu
an:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hm == aG {
		goto ao
	}
	cv = aG
ap:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(cv+hp))) = uint8(cw)
	hq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hq + cw
aq:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs + cx
	m.StepsLeft = c - 1
	Fn4706(m, b, cx)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, hb)
	a = m.M
	c = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cy == ht {
		goto ar
	}
	cz = cy
as:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cA = 2
	if uint32(I) < 25494368 {
		goto at
	}
	cB = cA
au:
	if uint32(I) < 25494080 {
		goto av
	}
	aH = cB
aw:
	if 25494080 <= uint32(I) {
		goto ax
	}
	cC = 0
ay:
	if 25493792 <= uint32(I) {
		goto az
	}
	cD = aH
aA:
	*(*uint8)(unsafe.Add(a, uint32(cz+hw))) = uint8(cD)
	hx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hx + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8428236
	l = 1
d:
	on = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(on))) = oo
	eZ = l
aC:
	op = *(*int32)(unsafe.Add(a, uint32(e)+24))
	oq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(op))) = oq
	e0 = eZ
	f = d
aD:
	m.G0 = e - -64
	if e0 != 1 {
		goto u
	}
	or = *(*int32)(unsafe.Add(a, uint32(f)+344))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	ot = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+350)) = uint16(ot)
	m.StepsLeft = c - 1
	ou = Fn4344(m, l1, b, os, or, fp, l3, 1, f+350)
	a = m.M
	c = m.StepsLeft
	if ou != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, f)
	a = m.M
	c = m.StepsLeft
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25412100
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if bJ != e1 {
		goto aF
	}
aG:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if bI != e2 {
		goto aH
	}
aI:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bH != e3 {
		goto aJ
	}
aK:
	ox = *(*int32)(unsafe.Add(a, uint32(f)+24))
	oy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(f)+336))
	oA = *(*int32)(unsafe.Add(a, uint32(f)+340))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oA
	bA = f
p:
	m.G0 = bA + 352
	m.StepsLeft = c
	return
aL:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if bC == 3 {
		goto aL
	}
	aq = ap & -4
	fe = 0
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if ff&1 == fe {
		B = aq
		goto q
	}
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	B = fg & -8
	goto q
N:
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	A = fi & -8
	goto O
P:
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	bD = fk & -8
	goto Q
R:
	fo = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bF = fo + 33
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8531279
	e0 = u
	f = d
	goto aD
aM:
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = fG
	goto W
U:
	m.StepsLeft = c - 1
	fA = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fA == 0 {
		goto aM
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = fB
	goto V
aN:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fN)
	goto Z
X:
	m.StepsLeft = c - 1
	fI = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fI == 0 {
		goto aN
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = fJ
	goto Y
aa:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bQ == fT {
		goto aO
	}
	bR = bQ
aP:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fX = 47
	*(*uint8)(unsafe.Add(a, uint32(bR+fW))) = uint8(fX)
	fY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = fY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS
	av = bS
aQ:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f1 == av {
		goto aR
	}
	bT = av
aS:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bT+f4))) = uint8(f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f6 + 1
aT:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f8 + bU
	m.StepsLeft = c - 1
	Fn4706(m, b, bU)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bV == f9 {
		goto aU
	}
	bW = bV
aV:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gd = 57
	*(*uint8)(unsafe.Add(a, uint32(bW+gc))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = ge + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	aw = bX
aW:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gh == aw {
		goto aX
	}
	bY = aw
aY:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bY+gk))) = uint8(bZ)
	gl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gl + bZ
aZ:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gn + b0
	m.StepsLeft = c - 1
	Fn4706(m, b, b0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b1 == gp {
		goto a0
	}
	b2 = b1
a1:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(b2+gs))) = uint8(base.B2i32(fS == 11))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8413475
	eZ = 1
	goto aC
a3:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = f0
	goto aQ
aO:
	m.StepsLeft = c - 1
	fU = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fU == 0 {
		goto a3
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = fV
	goto aP
a4:
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(f7)
	goto aT
aR:
	m.StepsLeft = c - 1
	f2 = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if f2 == 0 {
		goto a4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = f3
	goto aS
a5:
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = gg
	goto aW
aU:
	m.StepsLeft = c - 1
	ga = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ga == 0 {
		goto a5
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bW = gb
	goto aV
a6:
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gm)
	goto aZ
aX:
	m.StepsLeft = c - 1
	gi = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gi == 0 {
		goto a6
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = gj
	goto aY
a7:
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gu)
	goto a2
a0:
	m.StepsLeft = c - 1
	gq = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gq == 0 {
		goto a7
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = gr
	goto a1
g:
	y = 1
	goto h
v:
	m.StepsLeft = c - 1
	gy = Fn6727(m, b3, b4, n)
	a = m.M
	c = m.StepsLeft
	if gy == 0 {
		goto a8
	}
	gz = *(*int32)(unsafe.Add(a, uint32(n)))
	x = gz
	goto k
r:
	cc = base.I32_wrap_i64(q)
	if cc < 0 {
		goto v
	}
	cd = 1
	ce = cc<<(uint(cd)%32) | cd
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	x = ce
	goto k
ab:
	if q&2147483648 == 0 {
		goto g
	}
	goto r
ac:
	if z != -489626271744 {
		goto v
	}
	ay = base.I32_wrap_i64(q)
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b7&8 == 0 {
		goto a9
	}
	C = ay
	D = b7
ba:
	if D&512 == 0 {
		E = C
		goto w
	}
	if D&2048 != 0 {
		goto bb
	}
	m.StepsLeft = c - 1
	b8 = Fn5967(m, C)
	a = m.M
	c = m.StepsLeft
	if b8 < 0 {
		E = C
		goto w
	}
	b9 = b8
bc:
	ca = 1
	E = b9<<(uint(ca)%32) | ca
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	x = E
	goto k
a9:
	m.StepsLeft = c - 1
	az = Fn6706(m, b3, ay)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		gx = *(*int32)(unsafe.Add(a, uint32(az)))
		C = az
		D = gx
		goto ba
	}
	y = 0
	goto h
bb:
	b9 = int32(uint32(D) >> 16)
	goto bc
a8:
	y = 0
	goto h
s:
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(gB)
	goto g
ad:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if gA&2 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	y = 1
	goto h
ae:
	g = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(g)+1100)) = 0
	aA = g + 1104
	gC = *(*int32)(unsafe.Add(a, uint32(g)+1104))
	if aA == gC {
		goto bd
	}
be:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	aC = g + 1128
	gD = *(*int32)(unsafe.Add(a, uint32(g)+1128))
	if aC == gD {
		goto bf
	}
bg:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = ch
	l = ch
	goto d
bd:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	aB = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1104)) = aB + 3936
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+3940))
	*(*int32)(unsafe.Add(a, uint32(g)+1108)) = cf
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+3940)) = aA
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1128)) = aD + 3816
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+3820))
	*(*int32)(unsafe.Add(a, uint32(g)+1132)) = cg
	*(*int32)(unsafe.Add(a, uint32(cg))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+3820)) = aC
	goto bg
t:
	o = h + -32
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if hz == 1 {
		goto bh
	}
	i9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(i9)
	ja = *(*int32)(unsafe.Add(a, uint32(b)+316))
	m.StepsLeft = c - 1
	jb = Fn4735(m, b, ja, 0, h+-12, h+-24)
	a = m.M
	c = m.StepsLeft
	if jb != 0 {
		goto bi
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8531279
	l = 0
	goto d
af:
	if H == ck {
		goto bj
	}
	cm = H
bk:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gK = 52
	*(*uint8)(unsafe.Add(a, uint32(cm+gJ))) = uint8(gK)
	gL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = gL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	aE = cn
bl:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gO == aE {
		goto bm
	}
	co = aE
bn:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(co+gR))) = uint8(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + 1
	goto l
bo:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gM)
	gN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = gN
	goto bl
bj:
	m.StepsLeft = c - 1
	gH = Fn1773(m, G, 1)
	a = m.M
	c = m.StepsLeft
	if gH == 0 {
		goto bo
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = gI
	goto bk
bp:
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gU)
	goto l
bm:
	m.StepsLeft = c - 1
	gP = Fn1773(m, G, 1)
	a = m.M
	c = m.StepsLeft
	if gP == 0 {
		goto bp
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	co = gQ
	goto bn
bq:
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = g1
	goto ai
ag:
	m.StepsLeft = c - 1
	gV = Fn1773(m, G, 1)
	a = m.M
	c = m.StepsLeft
	if gV == 0 {
		goto bq
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cp = gW
	goto ah
br:
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(g8)
	goto l
aj:
	m.StepsLeft = c - 1
	g3 = Fn1773(m, G, 1)
	a = m.M
	c = m.StepsLeft
	if g3 == 0 {
		goto br
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cr = g4
	goto ak
bs:
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hk)
	hl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = hl
	goto an
al:
	m.StepsLeft = c - 1
	hf = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hf == 0 {
		goto bs
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = hg
	goto am
bt:
	hr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hr)
	goto aq
ao:
	m.StepsLeft = c - 1
	hn = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hn == 0 {
		goto bt
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cv = ho
	goto ap
bu:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hy)
	goto aB
ar:
	m.StepsLeft = c - 1
	hu = Fn11088(m, k, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hu == 0 {
		goto bu
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cz = hv
	goto as
at:
	cB = 1
	goto au
av:
	aH = cA
	goto aw
ax:
	cC = aH
	goto ay
az:
	cD = cC
	goto aA
bv:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	w = *(*int32)(unsafe.Add(a, uint32(e)+60))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	n8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = c - 1
	Fn4732(m, b, 0, n7, n8)
	a = m.M
	c = m.StepsLeft
	bx = 1
	n9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = c - 1
	Fn4701(m, b, bx, n9)
	a = m.M
	c = m.StepsLeft
	if bw != w {
		goto bw
	}
bx:
	eY = 1
	m.StepsLeft = c - 1
	Fn11172(m, b, eY, eY, 63)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8500052
	ol = *(*int32)(unsafe.Add(a, uint32(e)+52))
	om = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(ol))) = om
	l = bx
	goto d
bh:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cE
	aI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hB = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aI + 12
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = hB
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(cE)
	if hA == 11 {
		goto by
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cF
	hG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = c - 1
	hI = Fn6859(m, hG, F, hH, h+-28, h+-24)
	a = m.M
	c = m.StepsLeft
	if hI == cF {
		goto i
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = hJ
bz:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if hK == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	hL = Fn4802(m, b, o)
	a = m.M
	c = m.StepsLeft
	if hL == 0 {
		goto bA
	}
bB:
	ia = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	l = 1
	goto d
i:
	ic = *(*int32)(unsafe.Add(a, uint32(e)+52))
	id = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if ie == 11 {
		goto bC
	}
	aL = cO
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cQ = 0
	m.StepsLeft = c - 1
	ih = Fn4766(m, cP, aL, cN)
	a = m.M
	c = m.StepsLeft
	if ih == cQ {
		aS = cQ
		goto y
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aL)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cR = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	if cR != 0 {
		aL = cR
		goto bD
	}
bE:
	m.StepsLeft = c - 1
	ik = Fn4802(m, b, o)
	a = m.M
	c = m.StepsLeft
	if ik == 0 {
		goto bF
	}
bG:
	aS = 1
y:
	if aS != 0 {
		l = 1
		goto d
	}
	goto x
by:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = c - 1
	hE = Fn6860(m, hC, F, hD, h+-24)
	a = m.M
	c = m.StepsLeft
	if hE == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = hF
	goto bz
bH:
	oC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if oC<<32 == 4294967296 {
		goto bv
	}
	goto i
bA:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if hM != 1 {
		goto bH
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	aJ = d + 32
	cG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cG == hO {
		goto bI
	}
	cH = cG
bJ:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hS = 117
	*(*uint8)(unsafe.Add(a, uint32(cH+hR))) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cI = hT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI
	aK = cI
bK:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hW == aK {
		goto bL
	}
	cJ = aK
bM:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ+hZ))) = uint8(h0)
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h1 + 1
bN:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h3 + cK
	m.StepsLeft = c - 1
	Fn4706(m, b, cK)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cL == h4 {
		goto bO
	}
	cM = cL
bP:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(cM+h7))) = uint8(base.B2i32(hN == 11))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h8 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8534346
	goto bB
bR:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hU)
	hV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = hV
	goto bK
bI:
	m.StepsLeft = c - 1
	hP = Fn1773(m, aJ, 1)
	a = m.M
	c = m.StepsLeft
	if hP == 0 {
		goto bR
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cH = hQ
	goto bJ
bS:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(h2)
	goto bN
bL:
	m.StepsLeft = c - 1
	hX = Fn1773(m, aJ, 1)
	a = m.M
	c = m.StepsLeft
	if hX == 0 {
		goto bS
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cJ = hY
	goto bM
bT:
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(h9)
	goto bQ
bO:
	m.StepsLeft = c - 1
	h5 = Fn1773(m, aJ, 1)
	a = m.M
	c = m.StepsLeft
	if h5 == 0 {
		goto bT
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cM = h6
	goto bP
bC:
	m.StepsLeft = c - 1
	ig = Fn4766(m, cP, cO, cN)
	a = m.M
	c = m.StepsLeft
	if ig != 0 {
		goto bE
	}
	aS = 0
	goto y
bF:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if il == 1 {
		goto bU
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	c0 = 0
	iK = *(*int32)(unsafe.Add(a, uint32(b)+316))
	iL = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = c - 1
	Fn4732(m, b, c0, iK, iL)
	a = m.M
	c = m.StepsLeft
	iM = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.StepsLeft = c - 1
	Fn11169(m, b, 1, iM, 4, c0, 20)
	a = m.M
	c = m.StepsLeft
	if iJ == 11 {
		goto z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	c1 = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	if c1 == 0 {
		goto z
	}
	aO = 0
	c2 = 1
	J = c1
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aO) <= 3 {
		goto bW
	}
	m.StepsLeft = c - 1
	i5 = Fn11177(m, b, c2, 0, 103)
	a = m.M
	c = m.StepsLeft
	aR = i5
bX:
	i6 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = c - 1
	Fn11169(m, b, aR, i6, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(J)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(i8)+8))
	if c9 != 0 {
		aO = aO + 1
		c2 = aR
		J = c9
		goto bV
	}
z:
	m.StepsLeft = c - 1
	Fn11172(m, b, 0, 1, 63)
	a = m.M
	c = m.StepsLeft
	da = 8407792
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = da
	goto bG
bU:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	aM = d + 32
	cS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	in = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cS == in {
		goto bZ
	}
	cT = cS
b0:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ir = 117
	*(*uint8)(unsafe.Add(a, uint32(cT+iq))) = uint8(ir)
	is = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cU = is + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	aN = cU
b1:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iv == aN {
		goto b2
	}
	cV = aN
b3:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(cV+iy))) = uint8(iz)
	iA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + 1
b4:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iC + cW
	m.StepsLeft = c - 1
	Fn4706(m, b, cW)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cX == iD {
		goto b5
	}
	cY = cX
b6:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(cY+iG))) = uint8(base.B2i32(im == 11))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iH + 1
b7:
	da = 8534346
	goto bY
b8:
	it = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(it)
	iu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = iu
	goto b1
bZ:
	m.StepsLeft = c - 1
	io = Fn1773(m, aM, 1)
	a = m.M
	c = m.StepsLeft
	if io == 0 {
		goto b8
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cT = ip
	goto b0
b9:
	iB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(iB)
	goto b4
b2:
	m.StepsLeft = c - 1
	iw = Fn1773(m, aM, 1)
	a = m.M
	c = m.StepsLeft
	if iw == 0 {
		goto b9
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = ix
	goto b3
ca:
	iI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(iI)
	goto b7
b5:
	m.StepsLeft = c - 1
	iE = Fn1773(m, aM, 1)
	a = m.M
	c = m.StepsLeft
	if iE == 0 {
		goto ca
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = iF
	goto b6
bW:
	c3 = d + 32
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c4 == iP {
		goto cb
	}
	c5 = c4
cc:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iT = 102
	*(*uint8)(unsafe.Add(a, uint32(c5+iS))) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = iU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	aP = c6
cd:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iX == aP {
		goto ce
	}
	c7 = aP
cf:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+i0))) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + 1
cg:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i4 + c8
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + c8
	m.StepsLeft = c - 1
	Fn4706(m, b, aQ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(J), 5)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, 1)
	a = m.M
	c = m.StepsLeft
	aR = aQ
	goto bX
ch:
	iV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(iV)
	iW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = iW
	goto cd
cb:
	m.StepsLeft = c - 1
	iQ = Fn1773(m, c3, 1)
	a = m.M
	c = m.StepsLeft
	if iQ == 0 {
		goto ch
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c5 = iR
	goto cc
ci:
	i3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(i3)
	goto cg
ce:
	m.StepsLeft = c - 1
	iY = Fn1773(m, c3, 1)
	a = m.M
	c = m.StepsLeft
	if iY == 0 {
		goto ci
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c7 = iZ
	goto cf
bi:
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(e)+52))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+40)))
	O = 0
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+4)))
	if jc&16 == O {
		P = O
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(db)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(dd-12)))
	if uint32(jd) <= uint32(L) {
		P = O
		goto m
	}
	bB = *(*int64)(unsafe.Add(a, uint32(dd+L<<3)))
	je = base.B2i32(bB&-4294967296 == -506806140928)
	if je&base.B2i32(base.I32_wrap_i64(bB) != 1) != 0 {
		goto cj
	}
	if bB&-4294967296 == -506806140928 {
		P = O
		goto m
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if jf == 1 {
		goto ck
	}
	m.StepsLeft = c - 1
	Fn11169(m, b, 1, dc, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
cl:
	dk = d + 32
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dl == jw {
		goto cm
	}
	dm = dl
cn:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jA = 11
	*(*uint8)(unsafe.Add(a, uint32(dm+jz))) = uint8(jA)
	jB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dn = jB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	aU = dn
co:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jE == aU {
		goto cp
	}
	do = aU
cq:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(do+jH))) = uint8(dp)
	jI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jI + dp
cr:
	aV = 1
	jK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jK + aV
	m.StepsLeft = c - 1
	Fn4706(m, b, aV)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8504861
	P = aV
m:
	if P != 0 {
		l = K
		goto d
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	dq = *(*int32)(unsafe.Add(a, uint32(R)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+4)))
	if jL&16 == Q {
		X = Q
		goto n
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(dr-12)))
	if uint32(L) < uint32(jN) {
		goto cs
	}
ct:
	ds = base.B2i32(jM == 11)
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if ds == 0 {
		goto cu
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if j2&4 == 0 {
		goto cv
	}
	p = 0
e:
	if p == 0 {
		X = Q
		goto n
	}
	m.StepsLeft = c - 1
	Fn11169(m, b, 1, dq, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	if ds == 0 {
		goto cw
	}
cx:
	dJ = d + 32
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dK == kz {
		goto cy
	}
	dL = dK
cz:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kD = 13
	*(*uint8)(unsafe.Add(a, uint32(dL+kC))) = uint8(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = kE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dM
	a5 = dM
cA:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kH == a5 {
		goto cB
	}
	dN = a5
cC:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(dN+kK))) = uint8(dO)
	kL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kL + dO
cD:
	a6 = 1
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kN + a6
	m.StepsLeft = c - 1
	Fn4706(m, b, a6)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8512981
	X = a6
n:
	if X != 0 {
		l = K
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+4)))
	if kO&16 == Y {
		ah = Y
		goto o
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+8)))
	if kP&4 == 0 {
		ah = Y
		goto o
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if base.B2i32(dQ == 11) == 0 {
		goto cE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	ac = *(*int32)(unsafe.Add(a, uint32(k3)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dY == 0 {
		goto A
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if k4 == 0 {
		goto A
	}
	v = 0
f:
	if v == 0 {
		ah = Y
		goto o
	}
	ad = d + 32
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dZ == k7 {
		goto cF
	}
	d0 = dZ
cG:
	la = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lb = 46
	*(*uint8)(unsafe.Add(a, uint32(d0+la))) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d1 = lc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d1
	bd = d1
cH:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lf == bd {
		goto cI
	}
	d2 = bd
cJ:
	li = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lj = 0
	*(*uint8)(unsafe.Add(a, uint32(d2+li))) = uint8(lj)
	lk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lk + 1
cK:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lm + d3
	m.StepsLeft = c - 1
	Fn4706(m, b, d3)
	a = m.M
	c = m.StepsLeft
	if dQ != 11 {
		goto cL
	}
cM:
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if em == ms {
		goto cN
	}
	en = em
cO:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mw = 58
	*(*uint8)(unsafe.Add(a, uint32(en+mv))) = uint8(mw)
	mx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eo = mx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eo
	bj = eo
cP:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mA == bj {
		goto cQ
	}
	ep = bj
cR:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep+mD))) = uint8(eq)
	mE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mE + eq
cS:
	bk = 1
	mG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mG + bk
	m.StepsLeft = c - 1
	Fn4706(m, b, bk)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8504582
	ah = bk
o:
	if ah != 0 {
		l = K
		goto d
	}
	j = 0
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	mI = *(*int32)(unsafe.Add(a, uint32(ai)))
	er = *(*int32)(unsafe.Add(a, uint32(mI)))
	aj = *(*int32)(unsafe.Add(a, uint32(er)))
	if base.B2i32(aj != 25454128)&base.B2i32(aj != 25454104) != 0 {
		i = j
		goto c
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if mJ&4 != 0 {
		i = j
		goto c
	}
	if mH != 11 {
		goto cT
	}
	if aj == 25454128 {
		goto cU
	}
	eP = 11
cV:
	m.StepsLeft = c - 1
	Fn11171(m, b, 1, eP, 25)
	a = m.M
	c = m.StepsLeft
cW:
	eQ = d + 32
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eR == nS {
		goto cX
	}
	eS = eR
cY:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nW = 21
	*(*uint8)(unsafe.Add(a, uint32(eS+nV))) = uint8(nW)
	nX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eT = nX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eT
	bu = eT
cZ:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n0 == bu {
		goto c0
	}
	eU = bu
c1:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+n3))) = uint8(eV)
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n4 + eV
c2:
	bv = 1
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n6 + bv
	m.StepsLeft = c - 1
	Fn4706(m, b, bv)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4706(m, b, N)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8492157
	i = bv
c:
	if i != 0 {
		l = K
		goto d
	}
	goto x
cj:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	de = d + 32
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if df == jg {
		goto c3
	}
	dg = df
c4:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jk = 46
	*(*uint8)(unsafe.Add(a, uint32(dg+jj))) = uint8(jk)
	jl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dh = jl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh
	aT = dh
c5:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jo == aT {
		goto c6
	}
	di = aT
c7:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(di+jr))) = uint8(js)
	jt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jt + 1
c8:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jv + dj
	m.StepsLeft = c - 1
	Fn4706(m, b, dj)
	a = m.M
	c = m.StepsLeft
	goto cl
c9:
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = jn
	goto c5
c3:
	m.StepsLeft = c - 1
	jh = Fn11088(m, de, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jh == 0 {
		goto c9
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = ji
	goto c4
da:
	ju = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ju)
	goto c8
c6:
	m.StepsLeft = c - 1
	jp = Fn11088(m, de, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jp == 0 {
		goto da
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	di = jq
	goto c7
db:
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jC)
	jD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = jD
	goto co
cm:
	m.StepsLeft = c - 1
	jx = Fn11088(m, dk, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jx == 0 {
		goto db
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dm = jy
	goto cn
dc:
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jJ)
	goto cr
cp:
	m.StepsLeft = c - 1
	jF = Fn11088(m, dk, 1, 64)
	a = m.M
	c = m.StepsLeft
	if jF == 0 {
		goto dc
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	do = jG
	goto cq
dd:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	e8 = *(*int64)(unsafe.Add(a, uint32(dr+L<<3)))
	e9 = e8 & -4294967296
	if base.B2i32(base.I32_wrap_i64(e8) != 1)&base.B2i32(e9 == -506806140928) != 0 {
		goto dd
	}
	if e9 != -506806140928 {
		X = Q
		goto n
	}
	goto ct
a:
	p = 0
	goto e
cu:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if jO&4 != 0 {
		p = 0
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if du == 0 {
		goto de
	}
	jP = *(*int32)(unsafe.Add(a, uint32(du)+16))
	if jP != 0 {
		p = 0
		goto e
	}
de:
	aW = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aW != 0 {
		goto df
	}
dg:
	if base.B2i32(uint32(T) < 25494656)&base.B2i32(25493792 <= uint32(T)) != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if aX == 0 {
		goto dh
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aX)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+4)))
	if jS&16 == 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(jT-12)))
	if jU != 0 {
		goto a
	}
	aY = dv
di:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if jV&4 != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aY)))
	U = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if dx != 0 {
		goto dj
	}
dk:
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aZ != 0 {
		goto dl
	}
dm:
	if base.B2i32(uint32(U) < 25494656)&base.B2i32(25493792 <= uint32(U)) != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if a0 == 0 {
		goto dn
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a0)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+4)))
	if jZ&16 == 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0-12)))
	if j1 == 0 {
		aY = dy
		goto di
	}
	goto a
df:
	jQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if jR != 0 {
		goto a
	}
	goto dg
dh:
	p = 1
	goto e
dj:
	jW = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	if jW != 0 {
		goto a
	}
	goto dk
dl:
	jX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if jX != 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if jY != 0 {
		goto a
	}
	goto dm
dn:
	p = 1
	goto e
cv:
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	V = *(*int32)(unsafe.Add(a, uint32(j3)))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dz == 0 {
		goto do
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if j4 != 0 {
		p = 0
		goto e
	}
do:
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a1 != 0 {
		goto dp
	}
dq:
	p = base.B2i32(uint32(V) < 25493792) | base.B2i32(25494656 <= uint32(V))
	goto e
dp:
	j5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if j6 != 0 {
		goto a
	}
	goto dq
cw:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	j8 = *(*int32)(unsafe.Add(a, uint32(R)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	dA = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	if dA != 0 {
		goto dr
	}
B:
	goto cx
dr:
	dB = d + 32
	r = dA
ds:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j7)+88))
	ka = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	W = *(*int32)(unsafe.Add(a, uint32(ka+56)))
	kb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if kb == r {
		goto dt
	}
	kc = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if kc == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if r != kd {
		goto C
	}
	a2 = 23
	a3 = 1148
D:
	kf = *(*int32)(unsafe.Add(a, uint32(a3+dC)+4))
	if kf == 0 {
		m.StepsLeft = c - 1
		Fn4745(m, b, a2)
		a = m.M
		c = m.StepsLeft
		goto B
	}
du:
	m.StepsLeft = c - 1
	dD = Fn4770(m, b, r, 1)
	a = m.M
	c = m.StepsLeft
	kg = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = c - 1
	Fn4701(m, b, dD, kg)
	a = m.M
	c = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dE == kh {
		goto dv
	}
	dF = dE
dw:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kl = 64
	*(*uint8)(unsafe.Add(a, uint32(dF+kk))) = uint8(kl)
	km = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dG = km + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	a4 = dG
dx:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kp == a4 {
		goto dy
	}
	dH = a4
dz:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(dH+ks))) = uint8(kt)
	ku = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ku + 1
dA:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kw + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, dD)
	a = m.M
	c = m.StepsLeft
	kx = *(*int32)(unsafe.Add(a, uint32(r)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	dI = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	if dI != 0 {
		r = dI
		goto ds
	}
	goto B
dt:
	a2 = 22
	a3 = 1140
	goto D
C:
	ke = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if r != ke {
		goto du
	}
	a2 = 24
	a3 = 1156
	goto D
dB:
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kn)
	ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = ko
	goto dx
dv:
	m.StepsLeft = c - 1
	ki = Fn1773(m, dB, 1)
	a = m.M
	c = m.StepsLeft
	if ki == 0 {
		goto dB
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dF = kj
	goto dw
dC:
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kv)
	goto dA
dy:
	m.StepsLeft = c - 1
	kq = Fn1773(m, dB, 1)
	a = m.M
	c = m.StepsLeft
	if kq == 0 {
		goto dC
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = kr
	goto dz
dD:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kF)
	kG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = kG
	goto cA
cy:
	m.StepsLeft = c - 1
	kA = Fn11088(m, dJ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kA == 0 {
		goto dD
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dL = kB
	goto cz
dE:
	kM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kM)
	goto cD
cB:
	m.StepsLeft = c - 1
	kI = Fn11088(m, dJ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if kI == 0 {
		goto dE
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dN = kJ
	goto cC
b:
	v = 0
	goto f
cE:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aa = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if dT == 0 {
		goto dF
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if kQ != 0 {
		v = 0
		goto f
	}
dF:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if a7 != 0 {
		goto dG
	}
dH:
	if base.B2i32(uint32(aa) < 25494656)&base.B2i32(25493792 <= uint32(aa)) != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if a8 == 0 {
		goto dI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(a8)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+4)))
	if kT&16 == 0 {
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(kU-12)))
	if kV != 0 {
		goto b
	}
	a9 = dU
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if kW&4 != 0 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if dW != 0 {
		goto dK
	}
dL:
	ba = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if ba != 0 {
		goto dM
	}
dN:
	if base.B2i32(uint32(ab) < 25494656)&base.B2i32(25493792 <= uint32(ab)) != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if bb == 0 {
		goto dO
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bb)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+4)))
	if k0&16 == 0 {
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1-12)))
	if k2 == 0 {
		a9 = dX
		goto dJ
	}
	goto b
dG:
	kR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if kR != 0 {
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if kS != 0 {
		goto b
	}
	goto dH
dI:
	v = 1
	goto f
dK:
	kX = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	if kX != 0 {
		goto b
	}
	goto dL
dM:
	kY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kY != 0 {
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if kZ != 0 {
		goto b
	}
	goto dN
dO:
	v = 1
	goto f
A:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bc != 0 {
		goto dP
	}
dQ:
	v = base.B2i32(uint32(ac) < 25493792) | base.B2i32(25494656 <= uint32(ac))
	goto f
dP:
	k5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if k5 != 0 {
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if k6 != 0 {
		goto b
	}
	goto dQ
dR:
	ld = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ld)
	le = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = le
	goto cH
cF:
	m.StepsLeft = c - 1
	k8 = Fn11088(m, ad, 1, 64)
	a = m.M
	c = m.StepsLeft
	if k8 == 0 {
		goto dR
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d0 = k9
	goto cG
dS:
	ll = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ll)
	goto cK
cI:
	m.StepsLeft = c - 1
	lg = Fn11088(m, ad, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lg == 0 {
		goto dS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d2 = lh
	goto cJ
cL:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lo = *(*int32)(unsafe.Add(a, uint32(Z)))
	d4 = 1
	ae = d + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	d6 = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	if d6 != 0 {
		goto dT
	}
	if d5 == af {
		goto dU
	}
	ea = af
dV:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lI = 24
	*(*uint8)(unsafe.Add(a, uint32(ea+lH))) = uint8(lI)
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eb = lJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	bf = eb
dW:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lM == bf {
		goto dX
	}
	ec = bf
dY:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lQ = 0
	*(*uint8)(unsafe.Add(a, uint32(ec+lP))) = uint8(lQ)
	lR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lR + 1
dZ:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lT + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, d4)
	a = m.M
	c = m.StepsLeft
d0:
	lU = *(*int32)(unsafe.Add(a, uint32(Z)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	ed = *(*int32)(unsafe.Add(a, uint32(lV)+8))
	if ed != 0 {
		goto d1
	}
E:
	goto cM
dT:
	if d5 == af {
		goto d2
	}
	d7 = af
d3:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lt = 23
	*(*uint8)(unsafe.Add(a, uint32(d7+ls))) = uint8(lt)
	lu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d8 = lu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	be = d8
d4:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lx == be {
		goto d5
	}
	d9 = be
d6:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lB = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+lA))) = uint8(lB)
	lC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lC + 1
d7:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, d4)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(d6), 6)
	a = m.M
	c = m.StepsLeft
	goto d0
d8:
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = lw
	goto d4
d2:
	m.StepsLeft = c - 1
	lq = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if lq == 0 {
		goto d8
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d7 = lr
	goto d3
d9:
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lD)
	goto d7
d5:
	m.StepsLeft = c - 1
	ly = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if ly == 0 {
		goto d9
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d9 = lz
	goto d6
ea:
	lK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lK)
	lL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = lL
	goto dW
dU:
	m.StepsLeft = c - 1
	lF = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if lF == 0 {
		goto ea
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ea = lG
	goto dV
eb:
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lS)
	goto dZ
dX:
	m.StepsLeft = c - 1
	lN = Fn1773(m, ae, 1)
	a = m.M
	c = m.StepsLeft
	if lN == 0 {
		goto eb
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ec = lO
	goto dY
d1:
	ee = d + 32
	s = ed
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ln)+88))
	lW = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(lW+56)))
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if lX == s {
		goto ed
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if lY == 0 {
		goto F
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	if s != lZ {
		goto F
	}
	bg = 23
	bh = 1148
G:
	l8 = *(*int32)(unsafe.Add(a, uint32(bh+ef)+4))
	if l8 == 0 {
		m.StepsLeft = c - 1
		Fn4745(m, b, bg)
		a = m.M
		c = m.StepsLeft
		goto E
	}
ee:
	m.StepsLeft = c - 1
	eg = Fn4770(m, b, s, 1)
	a = m.M
	c = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = c - 1
	Fn4701(m, b, eg, l9)
	a = m.M
	c = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eh == ma {
		goto ef
	}
	ei = eh
eg:
	md = *(*int32)(unsafe.Add(a, uint32(b)+16))
	me = 64
	*(*uint8)(unsafe.Add(a, uint32(ei+md))) = uint8(me)
	mf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ej = mf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ej
	bi = ej
eh:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mi == bi {
		goto ei
	}
	ek = bi
ej:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(ek+ml))) = uint8(mm)
	mn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mn + 1
ek:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mp + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, eg)
	a = m.M
	c = m.StepsLeft
	mq = *(*int32)(unsafe.Add(a, uint32(s)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	el = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	if el != 0 {
		s = el
		goto ec
	}
	goto E
ed:
	bg = 22
	bh = 1140
	goto G
F:
	l7 = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if s != l7 {
		goto ee
	}
	bg = 24
	bh = 1156
	goto G
el:
	mg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mg)
	mh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = mh
	goto eh
ef:
	m.StepsLeft = c - 1
	mb = Fn1773(m, ee, 1)
	a = m.M
	c = m.StepsLeft
	if mb == 0 {
		goto el
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ei = mc
	goto eg
em:
	mo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mo)
	goto ek
ei:
	m.StepsLeft = c - 1
	mj = Fn1773(m, ee, 1)
	a = m.M
	c = m.StepsLeft
	if mj == 0 {
		goto em
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ek = mk
	goto ej
en:
	my = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bj = mz
	goto cP
cN:
	m.StepsLeft = c - 1
	mt = Fn11088(m, ad, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mt == 0 {
		goto en
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	en = mu
	goto cO
eo:
	mF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(mF)
	goto cS
cQ:
	m.StepsLeft = c - 1
	mB = Fn11088(m, ad, 1, 64)
	a = m.M
	c = m.StepsLeft
	if mB == 0 {
		goto eo
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ep = mC
	goto cR
cT:
	bl = *(*int32)(unsafe.Add(a, uint32(er)+8))
	if bl == 0 {
		goto H
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(es)+4)))
	if mK&16 == 0 {
		i = j
		goto c
	}
	mL = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	mM = *(*int32)(unsafe.Add(a, uint32(mL-12)))
	if mM != 0 {
		i = j
		goto c
	}
	bm = es
ep:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if mN&4 != 0 {
		i = j
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if eu != 0 {
		goto eq
	}
er:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bn != 0 {
		goto es
	}
et:
	if base.B2i32(uint32(ak) < 25494656)&base.B2i32(25493792 <= uint32(ak)) != 0 {
		i = j
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(et)+8))
	if bo == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bo)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+4)))
	if mR&16 == 0 {
		i = j
		goto c
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(mS-12)))
	if mT == 0 {
		bm = ev
		goto ep
	}
	i = j
	goto c
H:
	if aj == 25454128 {
		goto eu
	}
	ew = 11
ev:
	m.StepsLeft = c - 1
	Fn11171(m, b, 1, ew, 25)
	a = m.M
	c = m.StepsLeft
	mU = *(*int32)(unsafe.Add(a, uint32(b)+288))
	mV = *(*int32)(unsafe.Add(a, uint32(ai)))
	ex = 1
	al = d + 32
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	ez = *(*int32)(unsafe.Add(a, uint32(mW)+8))
	if ez != 0 {
		goto ew
	}
	if ey == am {
		goto ex
	}
	eD = am
ey:
	ne = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nf = 24
	*(*uint8)(unsafe.Add(a, uint32(eD+ne))) = uint8(nf)
	ng = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eE = ng + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE
	bq = eE
ez:
	nj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nj == bq {
		goto eA
	}
	eF = bq
eB:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nn = 0
	*(*uint8)(unsafe.Add(a, uint32(eF+nm))) = uint8(nn)
	no = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = no + 1
eC:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nq + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ex)
	a = m.M
	c = m.StepsLeft
eD:
	nr = *(*int32)(unsafe.Add(a, uint32(ai)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	eG = *(*int32)(unsafe.Add(a, uint32(ns)+8))
	if eG != 0 {
		goto eE
	}
I:
	goto cW
eq:
	mO = *(*int32)(unsafe.Add(a, uint32(eu)+16))
	if mO != 0 {
		i = j
		goto c
	}
	goto er
es:
	mP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if mP != 0 {
		i = j
		goto c
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if mQ != 0 {
		i = j
		goto c
	}
	goto et
eu:
	ew = 10
	goto ev
ew:
	if ey == am {
		goto eF
	}
	eA = am
eG:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m0 = 23
	*(*uint8)(unsafe.Add(a, uint32(eA+mZ))) = uint8(m0)
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eB = m1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eB
	bp = eB
eH:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if m4 == bp {
		goto eI
	}
	eC = bp
eJ:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m8 = 0
	*(*uint8)(unsafe.Add(a, uint32(eC+m7))) = uint8(m8)
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = m9 + 1
eK:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nb + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, ex)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(ez), 6)
	a = m.M
	c = m.StepsLeft
	goto eD
eL:
	m2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(m2)
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = m3
	goto eH
eF:
	m.StepsLeft = c - 1
	mX = Fn1773(m, al, 1)
	a = m.M
	c = m.StepsLeft
	if mX == 0 {
		goto eL
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eA = mY
	goto eG
eM:
	na = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(na)
	goto eK
eI:
	m.StepsLeft = c - 1
	m5 = Fn1773(m, al, 1)
	a = m.M
	c = m.StepsLeft
	if m5 == 0 {
		goto eM
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eC = m6
	goto eJ
eN:
	nh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nh)
	ni = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = ni
	goto ez
ex:
	m.StepsLeft = c - 1
	nc = Fn1773(m, al, 1)
	a = m.M
	c = m.StepsLeft
	if nc == 0 {
		goto eN
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = nd
	goto ey
eO:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(np)
	goto eC
eA:
	m.StepsLeft = c - 1
	nk = Fn1773(m, al, 1)
	a = m.M
	c = m.StepsLeft
	if nk == 0 {
		goto eO
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eF = nl
	goto eB
eE:
	eH = d + 32
	t = eG
eP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(mU)+88))
	nt = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	an = *(*int32)(unsafe.Add(a, uint32(nt+56)))
	nu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if nu == t {
		goto eQ
	}
	nv = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if nv == 0 {
		goto J
	}
	nw = *(*int32)(unsafe.Add(a, uint32(an)+36))
	if t != nw {
		goto J
	}
	br = 23
	bs = 1148
K:
	ny = *(*int32)(unsafe.Add(a, uint32(bs+eI)+4))
	if ny == 0 {
		m.StepsLeft = c - 1
		Fn4745(m, b, br)
		a = m.M
		c = m.StepsLeft
		goto I
	}
eR:
	m.StepsLeft = c - 1
	eJ = Fn4770(m, b, t, 1)
	a = m.M
	c = m.StepsLeft
	nz = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	Fn4701(m, b, eJ, nz)
	a = m.M
	c = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eK == nA {
		goto eS
	}
	eL = eK
eT:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nE = 64
	*(*uint8)(unsafe.Add(a, uint32(eL+nD))) = uint8(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eM = nF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	bt = eM
eU:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if nI == bt {
		goto eV
	}
	eN = bt
eW:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nM = 0
	*(*uint8)(unsafe.Add(a, uint32(eN+nL))) = uint8(nM)
	nN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nN + 1
eX:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nP + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, eJ)
	a = m.M
	c = m.StepsLeft
	nQ = *(*int32)(unsafe.Add(a, uint32(t)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	eO = *(*int32)(unsafe.Add(a, uint32(nR)+8))
	if eO != 0 {
		t = eO
		goto eP
	}
	goto I
eQ:
	br = 22
	bs = 1140
	goto K
J:
	nx = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if t != nx {
		goto eR
	}
	br = 24
	bs = 1156
	goto K
eY:
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nG)
	nH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = nH
	goto eU
eS:
	m.StepsLeft = c - 1
	nB = Fn1773(m, eH, 1)
	a = m.M
	c = m.StepsLeft
	if nB == 0 {
		goto eY
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eL = nC
	goto eT
eZ:
	nO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nO)
	goto eX
eV:
	m.StepsLeft = c - 1
	nJ = Fn1773(m, eH, 1)
	a = m.M
	c = m.StepsLeft
	if nJ == 0 {
		goto eZ
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eN = nK
	goto eW
cU:
	eP = 10
	goto cV
e0:
	nY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(nY)
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bu = nZ
	goto cZ
cX:
	m.StepsLeft = c - 1
	nT = Fn11088(m, eQ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if nT == 0 {
		goto e0
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eS = nU
	goto cY
e1:
	n5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n5)
	goto c2
c0:
	m.StepsLeft = c - 1
	n1 = Fn11088(m, eQ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if n1 == 0 {
		goto e1
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eU = n2
	goto c1
bw:
	oa = *(*int32)(unsafe.Add(a, uint32(bw)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	eW = *(*int32)(unsafe.Add(a, uint32(ob)+8))
	if eW == w {
		goto L
	}
	oc = *(*int32)(unsafe.Add(a, uint32(w)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+8))
	if od&64 == 0 {
		goto L
	}
	m.StepsLeft = c - 1
	oe = Fn4764(m, b, bx)
	a = m.M
	c = m.StepsLeft
	by = eW
	bz = oe
e2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	of = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = c - 1
	Fn4701(m, b, bz, of)
	a = m.M
	c = m.StepsLeft
	og = *(*int32)(unsafe.Add(a, uint32(by)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	eX = *(*int32)(unsafe.Add(a, uint32(oh)+8))
	m.StepsLeft = c - 1
	oi = Fn4764(m, b, bz)
	a = m.M
	c = m.StepsLeft
	if eX != w {
		by = eX
		bz = oi
		goto e2
	}
L:
	m.StepsLeft = c - 1
	oj = Fn4738(m, b, w)
	a = m.M
	c = m.StepsLeft
	ok = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = c - 1
	Fn4701(m, b, oj, ok)
	a = m.M
	c = m.StepsLeft
	goto bx
u:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	ow = ov + 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+18)) = uint8(ow)
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn1062(m, e1)
	a = m.M
	c = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn1062(m, e2)
	a = m.M
	c = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = c - 1
	Fn1062(m, e3)
	a = m.M
	c = m.StepsLeft
	goto aK
}
func Fn6958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, fm, bQ, e, bR, A, bS, V, fn, v, bT, fo, fp, fq, bU, fr int32
	var fs, ft, fu, bV, bW, fv, bX, fw, bY, fx, ax, fy, fz, fA, bZ, b0 int32
	var fB, b1, fC, b2, b3, fD, b4, fE, ay, fF, b5, az, fG, fH, b6, b7 int32
	var b8, b9, fI, fJ, ca, cb, cc, cd, aA, ce, cf, fK, fL, aB, fM, B int32
	var aC, aD, fN, cg, ch, fO, ci, aE, aF, cj, W, ck, aG, aH, cl, cm int32
	var aI, cn, co, aJ, cp, fP, fQ, cq, cr, cs, ct, cu, aK, aL, aM, cv int32
	var aN, cw, fR, fS, cx, cy, cz, cA, cB, fT, fU, cC, aO, fV, fW, aP int32
	var fX, fY, cD, cE, cF, cG, fZ, b, J, K, f0, cH, f1, k, f2, cI int32
	var cJ, aQ, cK, f3, cL, cM, cN, f4, X, cO, cP, cQ, Y, aR, f5, f6 int32
	var cR, f7, f8, f9, cS, aS, cT, cU, cV, cW, Z, ga, cX, aa, cY, gb int32
	var cZ, c0, n, c1, L, ab, gc, aT, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, i, c2, C, c3, gn, gp, c4, aU, aV, aW, c5, gq, gr, gs int32
	var gt, gu, c6, gv, gw, gx, c7, c8, c9, N, gy, da, db, dc, dd, de int32
	var df, gz, dg, dh, aX, O, gA, gB, aY, gC, D, aZ, a0, gD, di, dj int32
	var gE, dk, a1, a2, dl, ac, dm, a3, a4, dn, do, a5, dp, dq, a6, dr int32
	var gF, gG, ds, dt, du, dv, dw, a7, a8, a9, dx, ba, dy, gH, gI, dz int32
	var dA, dB, dC, bb, dD, gJ, gK, gL, gM, dE, gN, dF, gO, dG, gP, gQ int32
	var gR, dH, bc, bd, ad, dI, gS, ae, o, dJ, P, af, gT, be, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, j, dK, E, dL, g4, g5, dM, bf int32
	var bg, bh, dN, g6, g7, g8, g9, ha, hb, hc, hd, he, p, F, Q, hf int32
	var w, ag, hg, dO, dP, bi, hh, dQ, dR, hi, dS, dT, bj, hj, dU, dV int32
	var bk, ah, dW, bl, hk, dX, hl, hm, hn, ho, hp, x, bm, R, hq, y int32
	var ai, hr, dY, dZ, bn, hs, d0, d1, ht, d2, d3, bo, hu, d4, d5, bp int32
	var aj, d6, bq, z, hv, hw, l, hx, hy, d7, hz, br, S, ak, hA, bs int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, g, d8, G, d9, hK, hL, ea int32
	var bt, bu, bv, eb, hM, hN, hO, hP, hQ, hR, ec, hS, hT, q, ed, hU int32
	var hV, hW, hX, hY, bw, ee, hZ, h0, h1, bx, h2, h3, ef, h4, d, eg int32
	var T, h5, by, h6, eh, bz, ei, al, h7, am, ej, an, h8, h9, bA, ek int32
	var H, el, ao, ia, bB, bC, bD, bE, em, ib, en, bF, eo, ic, ep, bG int32
	var eq, id, bH, ie, ig, er, ih, ii, ij, ik, bI, il, h, es, im, in int32
	var io, ip, iq, et, eu, ir, ev, is, it, iu, ew, ex, ey, ez, I, eA int32
	var bJ, iv, iw, ix, iy, iz, eB, iA, iB, iC, ap, iD, iE, eC, iF, eD int32
	var bK, iG, eE, iH, iI, iJ, iK, eF, eG, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, eH, eI, eJ, eK, bL, eL, iX, iY, iZ, i0, bM int32
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, eM, r, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, s, bN, jo, U, aq, t, ar int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, eN, jA, jB, bO, jC int32
	var eO, jD, jE, jF, jG, jH, as, u, at, jI, jJ, jK, jL, bP, eP, eQ int32
	var jM, eR, jN, au, jO, av, aw int32
	var eS, jP, eT, eU, eV, eW, jQ, eX, jR, eY, eZ, jS, e0, e1, e2, jT int64
	var e3, e4, e5, e6, e7, jU, e8, jV, e9, fa, fb, fc, jW, fd, jX, fe int64
	var jY, ff, jZ, fg, fh, j0, fi, fj, fk, fl int64
	_, _ = hT, h2
	f = 0
	fm = m.G0
	bQ = 48
	e = fm - bQ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l1
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	eS = *(*int64)(unsafe.Add(a, uint32(bR+bQ)))
	if eS&-4294967296 == -523986010112 {
		goto k
	}
	jP = int64(*(*uint32)(unsafe.Add(a, uint32(bR+60))))
	if jP<<32 != -523986010112 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eS)))))
	if int32(1)<<(uint(A)%32)&44 != 0 {
		goto T
	}
	bS = 0
U:
	if bS|base.B2i32(A&254 == 6) != 0 {
		goto k
	}
	if A != 1 {
		goto V
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+40)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bT == fo {
		goto W
	}
	bU = bT
X:
	fr = *(*int32)(unsafe.Add(a, uint32(v)))
	fs = *(*int32)(unsafe.Add(a, uint32(e+44)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr+bU<<2))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fu + bV
	bW = bV
Y:
	if bW == 0 {
		goto Z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = 48
	fw = *(*int32)(unsafe.Add(a, uint32(fv+bX)))
	bY = 2
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(bY)
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(fx+bX)))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = l3
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	fz = fy | bY
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bZ = 1
	b0 = fA + bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l3 + bZ
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b1 = base.B2i32(uint32(fB) <= uint32(b0))
	if b1 == 0 {
		goto aa
	}
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if b2 != 0 {
		goto ac
	}
ad:
	ay = 1
y:
	if b1 == 0 {
		goto ae
	}
af:
	b5 = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1304)))
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+1304)) = uint8(fH)
	m.StepsLeft = c - 1
	Fn1069(m, l0, 135, b5)
	a = m.M
	c = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(b6 < 2)|base.B2i32(b6 == 3) == b5 {
		goto ag
	}
ah:
	*(*uint8)(unsafe.Add(a, uint32(az)+1304)) = uint8(fG)
	bP = l0
	eP = e
	eQ = f
ai:
	jM = *(*int32)(unsafe.Add(a, uint32(bP)+104))
	*(*int32)(unsafe.Add(a, uint32(bP)+104)) = jM - 1
	av = eP
	aw = eQ
l:
	m.G0 = av + 48
	m.StepsLeft = c
	return aw
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	av = e
	aw = 1
	goto l
T:
	bS = base.B2i32(uint32(A) <= 5)
	goto U
aj:
	eR = 0
	jN = m.G0
	au = jN - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	m.StepsLeft = c - 1
	jO = Fn10873(m, 8584077, au)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = jO
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8587333
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if A == 7 {
		goto al
	}
	V = A
am:
	if base.B2i32(6 < uint32(V))|base.B2i32(int32(base.Ui32(int32(113))>>(uint(V)%32))&1 == 0) != 0 {
		goto ak
	}
	fn = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e))) = fn
	m.StepsLeft = c - 1
	Fn11038(m, l0, 655, e, 3)
	a = m.M
	c = m.StepsLeft
	av = e
	aw = f
	goto l
al:
	V = 6
	goto am
W:
	m.StepsLeft = c - 1
	fp = Fn1587(m, v, 1)
	a = m.M
	c = m.StepsLeft
	if fp != 0 {
		fq = *(*int32)(unsafe.Add(a, uint32(v)+4))
		bU = fq
		goto X
	}
	bW = 0
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	av = e
	aw = f
	goto l
z:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b7
	b8 = 12
	b9 = l0 + b8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b9
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + b8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b7
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(fJ+48)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+40))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 24
	if cc != 0 {
		goto an
	}
ao:
	fZ = m.G0
	b = fZ - 192
	m.G0 = b
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	K = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cH = b + 156
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -523986010112
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f1
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 124
	cI = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cJ+48)))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	f3 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	cM = 28
	cN = (f3 - cL) * cM
	f4 = base.I32_div_s(cN, cM)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 112
	X = b + 144
	if cN == J {
		goto ap
	}
	if cK != 0 {
		goto aq
	}
	cO = 4
ar:
	cP = b + 164
	cQ = b + 84
	Y = cO
	aR = f4
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aR == 0 {
		goto at
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f5
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(cQ))) = eX
	*(*int64)(unsafe.Add(a, uint32(cQ)+5)) = eX
	jR = *(*int64)(unsafe.Add(a, uint32(Y+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = jR
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	cR = 25516912
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f6
	m.StepsLeft = c - 1
	f7 = Fn6965(m, l0, l1, cP, b+180, X, b+76)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	cS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cS != 8 {
		goto au
	}
av:
	if f7 == 0 {
		U = l0
		aq = f
		t = e
		ar = f
		goto n
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if eY&-4294967296 != -498216206336 {
		goto aw
	}
	aS = base.I32_wrap_i64(eY)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	cT = aS + 24
	eZ = *(*int64)(unsafe.Add(a, uint32(cT)))
	if base.B2i32(eZ&-4294967296 == -489626271744)|base.B2i32(eZ&255 == 0) == 0 {
		goto ax
	}
ay:
	c6 = aR - 1
	if c6 != 0 {
		Y = Y + 28
		aR = c6
		goto as
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l1)))
	gw = *(*int32)(unsafe.Add(a, uint32(K)))
	gx = *(*int32)(unsafe.Add(a, uint32(k)))
	c7 = gv + 16
	c8 = gw
	c9 = gx
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	jT = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(jT)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(K))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	gy = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(gy+48)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+80))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	if dc != 0 {
		goto aA
	}
aB:
	h4 = m.G0
	d = h4 - 112
	m.G0 = d
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(eg+48)))
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+144))
	if h5 == 0 {
		goto aC
	}
	ei = 24
	jW = *(*int64)(unsafe.Add(a, uint32(eg+ei)))
	al = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = al
	*(*uint32)(unsafe.Add(a, uint32(d)+72)) = uint32(jW)
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h7
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = al
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d - -64
	ej = 52
	an = l0 + ej
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + ej
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + ei
	bA = *(*int32)(unsafe.Add(a, uint32(T)+144))
	ek = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if ek == am {
		goto aD
	}
	H = d + 28
	el = d + 40
	ao = d + 72
	ia = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = l0 + 48
	bC = d + 88
	bD = d + 108
	bE = ia
	em = ek << 2
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int64)(unsafe.Add(a, uint32(ib+16)))
	if fd&-4294967296 == -523986010112 {
		goto A
	}
	en = base.I32_wrap_i64(fd)
	if en == 0 {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(en)+48))
	if bF == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bE)))
	ic = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(ic) <= uint32(eo) {
		goto B
	}
	ep = bF + 8
	if ep != 0 {
		goto aF
	}
	bG = 4
aG:
	if bG != 0 {
		goto aH
	}
	eq = 4
aI:
	id = *(*int32)(unsafe.Add(a, uint32(eo<<2+eq)))
	bH = id & -8
	ie = *(*int32)(unsafe.Add(a, uint32(bH)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	er = *(*int32)(unsafe.Add(a, uint32(ig)))
	if base.B2i32(er != 25515568)&base.B2i32(er != 25515592) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bH
	ih = *(*int32)(unsafe.Add(a, uint32(bH)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = al
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ik
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 80
	bI = 0
	il = m.G0
	h = il - 32
	m.G0 = h
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(es+16))))
	in = *(*int32)(unsafe.Add(a, uint32(es)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = iq
	et = int32(uint32(im)>>3) & 1
	eu = *(*int32)(unsafe.Add(a, uint32(bC)))
	ir = *(*int32)(unsafe.Add(a, uint32(H)))
	ev = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(ev)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+8))
	if eu == it {
		goto aK
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if et != 0 {
		goto aL
	}
	ew = 4
aM:
	ex = 0
	m.StepsLeft = c - 1
	ey = Fn5881(m, l0, ip, iu, eu, ew, ex)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ey
	if ey == ex {
		goto C
	}
aN:
	ez = 0
	m.StepsLeft = c - 1
	I = Fn3237(m, l0, et, ez, h+16)
	a = m.M
	c = m.StepsLeft
	if I == ez {
		goto C
	}
	eA = 16
	bJ = I + eA
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	jX = int64(*(*uint16)(unsafe.Add(a, uint32(iv+18))))
	fe = jX << 16
	jY = int64(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	ff = -541165879296
	*(*int64)(unsafe.Add(a, uint32(bJ))) = fe | jY | ff
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	jZ = int64(*(*uint16)(unsafe.Add(a, uint32(iw+eA))))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = fe | jZ | ff
	ix = *(*int32)(unsafe.Add(a, uint32(H)))
	fg = *(*int64)(unsafe.Add(a, uint32(ix+40)))
	if fg&-4294967296 == -523986010112 {
		goto D
	}
	fh = fg & 4294967295
	if fh == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fh | -489626271744
	m.StepsLeft = c - 1
	Fn1206(m, I, 3, h+24)
	a = m.M
	c = m.StepsLeft
D:
	iy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	eB = 32
	iA = *(*int32)(unsafe.Add(a, uint32(H)))
	j0 = int64(*(*uint32)(unsafe.Add(a, uint32(iA+eB))))
	*(*int64)(unsafe.Add(a, uint32(I+eB))) = j0
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ao))))
	if fi == 0 {
		goto aO
	}
	fj = fi | -498216206336
aP:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fj
	m.StepsLeft = c - 1
	Fn1206(m, I, 1, h+8)
	a = m.M
	c = m.StepsLeft
	ap = I
aQ:
	m.G0 = h + 32
	iD = *(*int32)(unsafe.Add(a, uint32(d)+80))
	iE = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ap
	if ap == 0 {
		bM = bI
		goto E
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eC+17))))
	if iF&24 == 0 {
		goto aR
	}
	bK = bI
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bK
	fl = -498216206336
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(ap) | fl
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bK
	iG = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = d + 100
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = iG
	eE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = base.I64_extend_i32_u(eE) | fl
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = an
	iH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = iH
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = -1
	iI = *(*int32)(unsafe.Add(a, uint32(eE)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	eF = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	if eF == 0 {
		goto F
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	if eG == 0 {
		goto F
	}
	m.StepsLeft = c - 1
	iL = m.T0[eG].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, ao, bD, el, bC, d+76)
	a = m.M
	c = m.StepsLeft
	if iL != 0 {
		goto G
	}
aT:
	iX = *(*int32)(unsafe.Add(a, uint32(d)+80))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i0
aU:
	bM = 0
E:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ja = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(i9))) = ja
	eM = bM
aV:
	m.G0 = d + 112
	r = eM
a:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	je = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	jf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(jh))) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jm
	U = l0
	aq = r
	t = e
	ar = f
n:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	js = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy
	m.G0 = b + 192
	if aq == 0 {
		as = U
		u = t
		at = ar
		goto o
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(jz+48)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+1)))
	if jA&2 == 0 {
		goto m
	}
	jB = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if l3 == jB {
		goto H
	}
I:
	jH = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(l4))) = jH
	as = U
	u = t
	at = 1
o:
	jI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(u)+24))
	jL = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jL
	bP = as
	eP = u
	eQ = at
	goto ai
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fC) < uint32(e) {
		goto z
	}
	goto ab
ac:
	b3 = 2
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(fD)+568))
	if b4 == 0 {
		ay = b3
		goto y
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b2)+296))
	if fE != b4 {
		ay = b3
		goto y
	}
	goto ad
ae:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+92+ay<<2)))
	if uint32(fF) < uint32(e) {
		goto z
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto ah
an:
	if cb != 0 {
		goto aW
	}
	cd = 4
aX:
	aA = cd
	ce = cc
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cf
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cf+40))))
	if fK == 0 {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(fL+48)))
	fM = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	if fM == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(aB)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(e+32)))
	eT = *(*int64)(unsafe.Add(a, uint32(aC+16)))
	aD = base.I32_wrap_i64(eT)
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	cg = 192
	if fN&cg == cg {
		goto aZ
	}
	ch = 20
a0:
	fO = *(*int32)(unsafe.Add(a, uint32(aD+ch)))
	ci = 5
	aE = *(*int32)(unsafe.Add(a, uint32(aC+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(aC+40)))
	cj = (base.I32_rotl((base.I32_rotl(fO, ci)^aE)*-1640531527, ci) ^ aF&255) * -480352335
	if uint32(cj) <= 1 {
		goto a1
	}
	W = cj & -2
a2:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+56)))
	aG = int32(uint32(W) >> (uint(ck) % 32))
	aH = *(*int32)(unsafe.Add(a, uint32(B+aG<<2)))
	if aH == 0 {
		goto i
	}
	cl = 32 - ck
	cm = int32(1) << (uint(cl) % 32)
	if eT&-4294967296 != -532575944704 {
		goto a3
	}
	aI = 0
a4:
	if aH&-2 != W {
		goto p
	}
	if B != 0 {
		goto a5
	}
	cn = 0
a6:
	co = B + cn<<2 + aG<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(co)))
	eU = *(*int64)(unsafe.Add(a, uint32(aJ+16)))
	if eU&-4294967296 != -532575944704 {
		goto a7
	}
	cp = 0
a8:
	if cp != aI {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aJ+32)))
	if fP != aE {
		goto p
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+40))))
	if fQ == aF&255 {
		cz = aH
		cA = co
		goto J
	}
p:
	cq = -1
	cr = int32(int64(cq<<(uint(cl)%32)) ^ int64(cq))
	cs = cr & (aG + 1)
	ct = *(*int32)(unsafe.Add(a, uint32(B+cs<<2)))
	if ct == 0 {
		goto i
	}
	cu = 2
	aK = cu
	aL = cs
	aM = ct
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aM&-2 != W {
		goto q
	}
	cv = B + cm<<(uint(cu)%32) + aL<<3
	aN = *(*int32)(unsafe.Add(a, uint32(cv)))
	eV = *(*int64)(unsafe.Add(a, uint32(aN+16)))
	if eV&-4294967296 != -532575944704 {
		goto ba
	}
	cw = 0
bb:
	if cw != aI {
		goto q
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	if fR != aE {
		goto q
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aN+40))))
	if fS == aF&255 {
		cz = aM
		cA = cv
		goto J
	}
q:
	cx = (aL + aK) & cr
	cy = *(*int32)(unsafe.Add(a, uint32(B+cx<<2)))
	if cy != 0 {
		aK = aK + 1
		aL = cx
		aM = cy
		goto a9
	}
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cd = cb
	goto aX
c:
	cG = ce - 1
	if cG != 0 {
		aA = aA + 12
		ce = cG
		goto aY
	}
	goto ao
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cB
	if cB == 0 {
		as = l0
		u = e
		at = f
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = c - 1
	fU = Fn6958(m, l0, e+20, l2, fT, e+36)
	a = m.M
	c = m.StepsLeft
	if fU == 0 {
		as = l0
		u = e
		at = f
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eW = *(*int64)(unsafe.Add(a, uint32(cC+48)))
	if eW&-4294967296 == -523986010112 {
		goto c
	}
	jQ = int64(*(*uint32)(unsafe.Add(a, uint32(cC+60))))
	if jQ<<32 != -523986010112 {
		goto c
	}
	aO = base.I32_wrap_i64(eW)
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fV != 2 {
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(fW+48)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if fX&2 == 0 {
		goto m
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if fY&2 == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if uint32(cD) < uint32(cE) {
		goto bd
	}
	cF = cE
be:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cF
	goto c
bf:
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	goto bc
aZ:
	ch = 28
	goto a0
a1:
	W = -2
	goto a2
a3:
	aI = aD
	goto a4
J:
	if 1 < uint32(cz) {
		goto bf
	}
	goto i
a5:
	cn = cm
	goto a6
a7:
	cp = base.I32_wrap_i64(eU)
	goto a8
ba:
	cw = base.I32_wrap_i64(eV)
	goto bb
bd:
	cF = cD
	goto be
at:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c7 = cJ + 16
	c8 = cH
	c9 = cI
	goto az
aq:
	cO = cK + cL*28
	goto ar
au:
	m.StepsLeft = c - 1
	Fn1062(m, cS)
	a = m.M
	c = m.StepsLeft
	goto av
aw:
	m.StepsLeft = c - 1
	Fn7029(m, l0, l1, X, cP, b+76)
	a = m.M
	c = m.StepsLeft
	U = l0
	aq = f
	t = e
	ar = f
	goto n
ax:
	jS = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+120)) = uint32(jS)
	cU = 1
	e0 = *(*int64)(unsafe.Add(a, uint32(cT)))
	if e0&255 == 2 {
		goto bg
	}
	cV = cU
bh:
	if e0&-4294967296 == -489626271744 {
		goto bi
	}
	cW = cV
bj:
	m.StepsLeft = c - 1
	Z = Fn6963(m, l0, b+120, cW)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	if Z == 0 {
		U = l0
		aq = f
		t = e
		ar = f
		goto n
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = 24
	aa = *(*int32)(unsafe.Add(a, uint32(ga+cX)))
	cY = 1
	gb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e1 = *(*int64)(unsafe.Add(a, uint32(gb+cX)))
	if e1&255 == 2 {
		goto bk
	}
	cZ = cY
bl:
	if e1&-4294967296 == -489626271744 {
		goto bm
	}
	c0 = cZ
bn:
	if c0 == 2 {
		goto bo
	}
	n = 3
bp:
	c1 = aa + n<<3 + 16
	e2 = *(*int64)(unsafe.Add(a, uint32(c1)))
	if uint64(e2) < 18446743571198377984 {
		goto d
	}
	L = base.I32_wrap_i64(e2)
	ab = L & -1048576
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gc != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)+8))))
	if gd == 0 {
		goto d
	}
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(ge)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto d
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if gf == 1 {
		goto bq
	}
br:
	gk = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, gk, L, gm)
	a = m.M
	c = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(c1))) = base.I64_extend_i32_u(Z) | -498216206336
	i = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if i == 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if c2 != aa {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(n) < uint32(C) {
		goto bs
	}
	gp = *(*int32)(unsafe.Add(a, uint32(i)+196))
	c4 = gp + C
	if uint32(c4) < uint32(n) {
		goto r
	}
	aU = n + 1
	aV = c4
bt:
	if uint32(n) < uint32(C) {
		goto bu
	}
	aW = C
bv:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aW
	if uint32(aU) < uint32(aV) {
		goto bw
	}
	c5 = aU
bx:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = c5 - aW
by:
	goto ay
bg:
	cV = 2
	goto bh
bi:
	cW = cU
	goto bj
bk:
	cZ = 2
	goto bl
bm:
	c0 = cY
	goto bn
bo:
	n = 4
	goto bp
bq:
	gg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+68))
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi+172)))
	if gh != gj {
		goto d
	}
	goto br
bz:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto by
r:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if gq != 1 {
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if gr != 0 {
		goto e
	}
	if c2 != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aa
	gt = *(*int32)(unsafe.Add(a, uint32(i)+172))
	gu = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(gt) < uint32(gu) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, i, 21)
	a = m.M
	c = m.StepsLeft
	goto e
bs:
	c3 = n + 1
	if uint32(c3) < uint32(C) {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aU = c3
	aV = gn + C
	goto bt
bu:
	aW = n
	goto bv
bw:
	c5 = aV
	goto bx
bA:
	m.StepsLeft = c - 1
	gs = Fn1126(m, i+160, i+188)
	a = m.M
	c = m.StepsLeft
	if gs == 0 {
		goto bz
	}
	goto bB
bC:
	jn = m.G0
	s = jn - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8579281
	bN = s + 32
	m.StepsLeft = c - 1
	Fn3720(m, bN, 8452071, s+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	jo = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = c - 1
	Fn973(m, jo, 8631474, s)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bN
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if db != 0 {
		goto bE
	}
	dd = 4
bF:
	de = b + 36
	df = b + 48
	gz = m.G1
	dg = 172
	dh = b + 84
	aX = f
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = dd + aX*24
	gA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(gB+48)))
	gC = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	if gC == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+60)))
	e3 = *(*int64)(unsafe.Add(a, uint32(aZ+16)))
	a0 = base.I32_wrap_i64(e3)
	gD = *(*int32)(unsafe.Add(a, uint32(a0)))
	di = 192
	if gD&di == di {
		goto bH
	}
	dj = 20
bI:
	gE = *(*int32)(unsafe.Add(a, uint32(a0+dj)))
	dk = 5
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ+40)))
	dl = (base.I32_rotl((base.I32_rotl(gE, dk)^a1)*-1640531527, dk) ^ a2&255) * -480352335
	if uint32(dl) <= 1 {
		goto bJ
	}
	ac = dl & -2
bK:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+56)))
	a3 = int32(uint32(ac) >> (uint(dm) % 32))
	a4 = *(*int32)(unsafe.Add(a, uint32(D+a3<<2)))
	if a4 == 0 {
		goto j
	}
	dn = 32 - dm
	do = int32(1) << (uint(dn) % 32)
	if e3&-4294967296 != -532575944704 {
		goto bL
	}
	a5 = 0
bM:
	if a4&-2 != ac {
		goto s
	}
	if D != 0 {
		goto bN
	}
	dp = 0
bO:
	dq = D + dp<<2 + a3<<3
	a6 = *(*int32)(unsafe.Add(a, uint32(dq)))
	e4 = *(*int64)(unsafe.Add(a, uint32(a6+16)))
	if e4&-4294967296 != -532575944704 {
		goto bP
	}
	dr = 0
bQ:
	if dr != a5 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	if gF != a1 {
		goto s
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(a6+40))))
	if gG == a2&255 {
		dB = a4
		dC = dq
		goto K
	}
s:
	ds = -1
	dt = int32(int64(ds<<(uint(dn)%32)) ^ int64(ds))
	du = dt & (a3 + 1)
	dv = *(*int32)(unsafe.Add(a, uint32(D+du<<2)))
	if dv == 0 {
		goto j
	}
	dw = 2
	a7 = dw
	a8 = du
	a9 = dv
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a9&-2 != ac {
		goto t
	}
	dx = D + do<<(uint(dw)%32) + a8<<3
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	e5 = *(*int64)(unsafe.Add(a, uint32(ba+16)))
	if e5&-4294967296 != -532575944704 {
		goto bS
	}
	dy = 0
bT:
	if dy != a5 {
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	if gH != a1 {
		goto t
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ba+40))))
	if gI == a2&255 {
		dB = a9
		dC = dx
		goto K
	}
t:
	dz = (a8 + a7) & dt
	dA = *(*int32)(unsafe.Add(a, uint32(D+dz<<2)))
	if dA != 0 {
		a7 = a7 + 1
		a8 = dz
		a9 = dA
		goto bR
	}
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dd = db
	goto bF
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	if bb == 0 {
		r = f
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dD
	gJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+12)))
	switch gK - 1 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(dh))) = e7
	*(*int64)(unsafe.Add(a, uint32(dh)+5)) = e7
	jU = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = jU
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + dg
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dG = 25516912
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gO
	m.StepsLeft = c - 1
	gP = Fn6965(m, l0, df, de, b+180, X, b+76)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR
	dH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dH != 8 {
		goto bX
	}
bY:
	if gP == 0 {
		r = f
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if e8&-4294967296 != -498216206336 {
		goto bZ
	}
	bc = base.I32_wrap_i64(e8)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	jV = *(*int64)(unsafe.Add(a, uint32(bc+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(jV)
	e9 = *(*int64)(unsafe.Add(a, uint32(bc+24)))
	if e9&-4294967296 == -489626271744 {
		goto L
	}
	fa = e9 & 255
	if fa == 0 {
		goto L
	}
	if fa == 2 {
		goto b0
	}
	bd = 1
b1:
	m.StepsLeft = c - 1
	ad = Fn6963(m, l0, b+12, bd)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	if ad == 0 {
		goto b2
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(gS+24)))
	if bd == 2 {
		goto b3
	}
	o = 3
b4:
	dJ = ae + o<<3 + 16
	fb = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if uint64(fb) < 18446743571198377984 {
		goto f
	}
	P = base.I32_wrap_i64(fb)
	af = P & -1048576
	gT = *(*int32)(unsafe.Add(a, uint32(af)))
	if gT != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)+32))
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	if gU == 0 {
		goto f
	}
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(P)>>6)&16380-192)))))
	if int32(uint32(gV)>>(uint(int32(uint32(P)>>3))%32))&1 != 0 {
		goto f
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	if gW == 1 {
		goto b5
	}
b6:
	g1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(P&-4096)+4)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, g1, P, g3)
	a = m.M
	c = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(ad) | -498216206336
	j = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if j == 0 {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if dK != ae {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(o) < uint32(E) {
		goto b7
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	dM = g5 + E
	if uint32(dM) < uint32(o) {
		goto u
	}
	bf = o + 1
	bg = dM
b8:
	if uint32(o) < uint32(E) {
		goto b9
	}
	bh = E
ca:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bh
	if uint32(bf) < uint32(bg) {
		goto cb
	}
	dN = bf
cc:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = dN - bh
cd:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
L:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	he = m.G0
	p = he - 16
	m.G0 = p
	F = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if Q&512 == 0 {
		bl = F
		goto M
	}
	if Q&2048 != 0 {
		goto ce
	}
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if Q&64 != 0 {
		goto cf
	}
	w = hf
cg:
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if Q&1024 != 0 {
		goto ch
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	dS = (hi + 208) & 255
	if uint32(ag) < 2 {
		ah = dS
		goto v
	}
	dT = dS
	bj = w + 2
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	dU = dT*10 + (hj+208)&255
	dV = bj + 2
	if uint32(dV) < uint32(w+ag<<1) {
		dT = dU
		bj = dV
		goto ci
	}
	bk = dU
cj:
	if bk < 0 {
		bl = F
		goto M
	}
	ah = bk
v:
	dW = 1
	bl = ah<<(uint(dW)%32) | dW
M:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bl
	dX = 48
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0 + dX
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(hd+32)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl+dX)))
	m.StepsLeft = c - 1
	hn = Fn1701(m, hm+104, l0, p+12, b+132)
	a = m.M
	c = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	m.G0 = p + 16
	if hn != 0 {
		goto b
	}
	r = f
	goto a
ck:
	bb = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	goto bU
bH:
	dj = 28
	goto bI
bJ:
	ac = -2
	goto bK
bL:
	a5 = a0
	goto bM
K:
	if 1 < uint32(dB) {
		goto ck
	}
	goto j
bN:
	dp = do
	goto bO
bP:
	dr = base.I32_wrap_i64(e4)
	goto bQ
bS:
	dy = base.I32_wrap_i64(e5)
	goto bT
b:
	ef = aX + 1
	if ef != dc {
		aX = ef
		goto bG
	}
	goto aB
N:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R&512 == 0 {
		bq = x
		goto O
	}
	if R&2048 != 0 {
		goto cl
	}
	hq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if R&64 != 0 {
		goto cm
	}
	y = hq
cn:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if R&1024 != 0 {
		goto co
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	d2 = (ht + 208) & 255
	if uint32(ai) < 2 {
		aj = d2
		goto w
	}
	d3 = d2
	bo = y + 2
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	d4 = d3*10 + (hu+208)&255
	d5 = bo + 2
	if uint32(d5) < uint32(y+ai<<1) {
		d3 = d4
		bo = d5
		goto cp
	}
	bp = d4
cq:
	if bp < 0 {
		bq = x
		goto O
	}
	aj = bp
w:
	d6 = 1
	bq = aj<<(uint(d6)%32) | d6
O:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	Fn6985(m, b+168, z, l0, bq)
	a = m.M
	c = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if hv == 0 {
		goto bD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l = int32(uint32(hw) >> 8)
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	d7 = int32(uint32(hy)>>6) & 31
	if uint32(l) < uint32(d7) {
		goto cr
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	br = hz + (l-d7)<<3
cs:
	fc = *(*int64)(unsafe.Add(a, uint32(br)))
	if uint64(fc) < 18446743571198377984 {
		goto h
	}
	S = base.I32_wrap_i64(fc)
	ak = S & -1048576
	hA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hA != 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bs)+8))))
	if hB == 0 {
		goto h
	}
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(S)>>6)&16380-192)))))
	if int32(uint32(hC)>>(uint(int32(uint32(S)>>3))%32))&1 != 0 {
		goto h
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if hD == 1 {
		goto ct
	}
cu:
	hH = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(S&-4096)+4)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, hH, S, hJ)
	a = m.M
	c = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(br))) = base.I64_extend_i32_u(bm) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(bm&-1048576)))
	if g == 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if d8 != z {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(l) < uint32(G) {
		goto cv
	}
	hL = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ea = hL + G
	if uint32(ea) < uint32(l) {
		goto x
	}
	bt = l + 1
	bu = ea
cw:
	if uint32(l) < uint32(G) {
		goto cx
	}
	bv = G
cy:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = bv
	if uint32(bt) < uint32(bu) {
		goto cz
	}
	eb = bt
cA:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = eb - bv
	goto b
bW:
	e6 = *(*int64)(unsafe.Add(a, uint32(bb - -64)))
	if e6&-4294967296 != -523986010112 {
		goto cB
	}
cC:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 660, 0, 1)
	a = m.M
	c = m.StepsLeft
	r = f
	goto a
bV:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL+40))))
	m.StepsLeft = c - 1
	dE = Fn6963(m, l0, df, gM)
	a = m.M
	c = m.StepsLeft
	if dE == 0 {
		r = f
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = gN
	bm = dE
	goto N
cB:
	dF = base.I32_wrap_i64(e6)
	if dF != 0 {
		x = dD
		bm = dF
		goto N
	}
	goto cC
bX:
	m.StepsLeft = c - 1
	Fn1062(m, dH)
	a = m.M
	c = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn7029(m, l0, l1, X, de, b+76)
	a = m.M
	c = m.StepsLeft
	r = f
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	r = f
	goto a
b0:
	bd = 2
	goto b1
b3:
	o = 4
	goto b4
b5:
	gX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+68))
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+172)))
	if gY != g0 {
		goto f
	}
	goto b6
cD:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto cd
u:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if g6 != 1 {
		goto g
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	if g7 != 0 {
		goto g
	}
	if dK != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = ae
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(g9) < uint32(ha) {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3388(m, j, 21)
	a = m.M
	c = m.StepsLeft
	goto g
b7:
	dL = o + 1
	if uint32(dL) < uint32(E) {
		goto u
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	bf = dL
	bg = g4 + E
	goto b8
b9:
	bh = o
	goto ca
cb:
	dN = bg
	goto cc
cE:
	m.StepsLeft = c - 1
	g8 = Fn1126(m, j+160, j+188)
	a = m.M
	c = m.StepsLeft
	if g8 == 0 {
		goto cD
	}
	goto cF
ce:
	ah = int32(uint32(Q) >> 16)
	goto v
cf:
	w = F + 8
	goto cg
ch:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	dO = (hg - 48) & 255
	if uint32(ag) < 2 {
		ah = dO
		goto v
	}
	dP = dO
	bi = w + 1
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dQ = dP*10 + (hh-48)&255
	dR = bi + 1
	if uint32(dR) < uint32(w+ag) {
		dP = dQ
		bi = dR
		goto cG
	}
	bk = dQ
	goto cj
cl:
	aj = int32(uint32(R) >> 16)
	goto w
cm:
	y = x + 8
	goto cn
co:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	dY = (hr - 48) & 255
	if uint32(ai) < 2 {
		aj = dY
		goto w
	}
	dZ = dY
	bn = y + 1
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	d0 = dZ*10 + (hs-48)&255
	d1 = bn + 1
	if uint32(d1) < uint32(y+ai) {
		dZ = d0
		bn = d1
		goto cH
	}
	bp = d0
	goto cq
cr:
	br = z + l<<3 + 16
	goto cs
ct:
	hE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+68))
	hG = *(*int32)(unsafe.Add(a, uint32(gz+dg)))
	if hF != hG {
		goto h
	}
	goto cu
x:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if hM != 1 {
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if hN != 0 {
		goto b
	}
	if d8 != 0 {
		goto cI
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = z
	hP = *(*int32)(unsafe.Add(a, uint32(g)+172))
	hQ = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(hP) < uint32(hQ) {
		goto b
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if hR == 0 {
		goto cK
	}
cL:
	q = *(*int32)(unsafe.Add(a, uint32(g)+256))
	ed = *(*int32)(unsafe.Add(a, uint32(q)+144))
	hU = *(*int32)(unsafe.Add(a, uint32(ed)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+968))
	if hV == 3 {
		goto P
	}
	hW = *(*int32)(unsafe.Add(a, uint32(q)+204))
	if hW != 99 {
		goto P
	}
	hX = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bw = hY - 1
	ee = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(ee) <= uint32(bw) {
		goto cM
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+bw<<2)))
	*(*int32)(unsafe.Add(a, uint32(q)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(q))) = h0 - -1048576
	h1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	bx = *(*int32)(unsafe.Add(a, uint32(h1)+68))
	h2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bx)+1260)), base.Ui32(int32(1))))
	h3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bx)+1276)), uint32(h3))
	m.StepsLeft = c - 1
	Fn7353(m, bx)
	a = m.M
	c = m.StepsLeft
P:
	goto b
cv:
	d9 = l + 1
	if uint32(d9) < uint32(G) {
		goto x
	}
	hK = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bt = d9
	bu = hK + G
	goto cw
cx:
	bv = l
	goto cy
cz:
	eb = bu
	goto cA
cI:
	m.StepsLeft = c - 1
	hO = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if hO == 0 {
		goto bC
	}
	goto cJ
cK:
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(ec)
	hS = *(*int32)(unsafe.Add(a, uint32(g)+252))
	hT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hS)+2284)), base.Ui32(ec)))
	goto cL
cM:
	m.StepsLeft = c - 1
	Fn10874(m, bw, ee)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	by = 0
	h6 = m.G0
	eh = 16
	bz = h6 - eh
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = by
	m.StepsLeft = c - 1
	Fn6549(m, l0, 8527342, 1, by)
	a = m.M
	c = m.StepsLeft
	m.G0 = bz + eh
	eM = by
	goto aV
Q:
	bM = 1
	goto E
R:
	eL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if eL != 4 {
		goto cN
	}
cO:
	m.StepsLeft = c - 1
	Fn1062(m, bL)
	a = m.M
	c = m.StepsLeft
	goto Q
aD:
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = 0
	bL = bA
	goto R
cP:
	eJ = *(*int32)(unsafe.Add(a, uint32(T)+144))
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = eK
	if eJ == eK {
		goto Q
	}
	bL = eJ
	goto R
S:
	eH = 4
	eI = em - eH
	if eI != 0 {
		bE = bE + eH
		em = eI
		goto aE
	}
	goto cP
aJ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8592872
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bG = ep
	goto aG
aH:
	eq = bG
	goto aI
C:
	iB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iC
	ap = 0
	goto aQ
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ev
	goto aN
aL:
	ew = 7
	goto aM
aO:
	fj = -532575944704
	goto aP
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(eC+40)))
	if fk&-4294967296 != -523986010112 {
		goto cQ
	}
	eD = 0
cR:
	bK = eD
	goto aS
cQ:
	eD = base.I32_wrap_i64(fk)
	goto cR
G:
	iN = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if iN == 0 {
		goto cS
	}
	m.StepsLeft = c - 1
	iS = Fn1070(m, d+76, l0, ao, bD)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d)+100))
	iW = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iW
	if iS != 0 {
		goto S
	}
	goto aU
F:
	m.StepsLeft = c - 1
	iM = Fn7013(m, l0, ao, bD, el, bC, d+76)
	a = m.M
	c = m.StepsLeft
	if iM == 0 {
		goto aT
	}
	goto G
cS:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+80))
	iP = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iR
	goto S
cN:
	m.StepsLeft = c - 1
	Fn1062(m, eL)
	a = m.M
	c = m.StepsLeft
	goto cO
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bO == 0 {
		goto aj
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l2)))
	eO = *(*int32)(unsafe.Add(a, uint32(jC+bO<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bO - 1
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = eO
	jD = *(*int32)(unsafe.Add(a, uint32(eO+48)))
	jE = 3
	*(*uint8)(unsafe.Add(a, uint32(jD))) = uint8(jE)
	jF = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jF != jG {
		goto H
	}
	goto I
	goto I
}
func Fn7885(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d6, b, d7, i, bp, d8, bq, o, R, br, bs, ap, S, d9, ea, bt int32
	var eb, ec, bu, ed, ee, ef, bv, eg, eh, bw, ei, bx, ej, by, ek, el int32
	var em, en, eo, T, ep, eq, er, bz, es, et, bA, eu, ev, ew, bB, ex int32
	var ey, h, bC, ez, y, z, eA, bD, bE, bF, eB, g, bG, bH, U, aq int32
	var eC, ar, bI, bJ, bK, bL, eD, bM, eE, j, as, bN, at, bO, V, au int32
	var eF, av, bP, aw, bQ, bR, bS, bT, bU, bV, bW, bX, ax, eG, eH, bY int32
	var bZ, eI, ay, A, az, aA, eJ, W, aB, b0, aC, r, b1, X, b2, b3 int32
	var b4, Y, b5, b6, Z, aD, aE, eK, eL, eM, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, aa, eN, d, e, B, f, C, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, aF, cg, ch, ci, e4, e5 int32
	var e6, e7, e8, e9, cj, fa, aG, ck, cl, cm, fb, fc, fd, fe, ff, fg int32
	var cn, fh, co, aH, fi, cp, cq, cr, aI, aJ, fj, aK, fk, s, fl, fm int32
	var cs, ct, cu, fn, cv, cw, cx, cy, fo, cz, cA, aL, fp, cB, cC, fq int32
	var fr, cD, cE, aM, cF, ab, fs, cG, ft, t, fu, fv, cH, cI, cJ, fw int32
	var cK, cL, cM, cN, fx, cO, cP, aN, fy, cQ, cR, fz, fA, cS, cT, aO int32
	var cU, ac, fB, cV, fC, cW, fD, fE, u, cX, v, k, fF, D, aP, aQ int32
	var fG, cY, fH, p, cZ, c0, c1, fI, c2, fJ, fK, l, fL, fM, fN, fO int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, w, c3, c4, c5, fP, c6 int64
	var c7, E, a1, c8, c9, F, a2, da, db, a3, fQ, G, ad, fR, fS, dc int64
	var dd, de, a4, df, dg, H, a5, dh, di, dj, a6, q, dk, x, dl, dm int64
	var dn, do, dp, dq, dr, ds, fT, dt, fU, du, dv, I, a7, dw, dx, a8 int64
	var dy, ae, dz, a9, af, dA, dB, ba, dC, dD, dE, bb, bc, dF, bd, fV int64
	var fW, J, ag, be, dG, dH, bf, fX, fY, dI, dJ, K, bg, dK, dL, L int64
	var bh, dM, dN, bi, fZ, f0, f1, f2, dO, dP, dQ, bj, f3, f4, f5, f6 int64
	var dR, dS, dT, bk, dU, dV, N, bl, dW, dX, dY, ah, bm, dZ, d0, bn int64
	var f7, d1, d2, d3, d4 int64
	var O, P, Q, ai, aj, ak, al, am, an, ao, f8, f9, ga, gb, gc, gd float64
	var bo, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, n, d5 float64
	d6 = m.G0
	b = d6 - 384
	m.G0 = b
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d7-8)))
	aR = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if uint64(aR) < 18446743528248705024 {
		goto u
	}
	O = base.F64_convert_i32_s(base.I32_wrap_i64(aR))
v:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(i+24)))
	if uint64(aS) < 18446743528248705024 {
		goto w
	}
	P = base.F64_convert_i32_s(base.I32_wrap_i64(aS))
x:
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(i+32)))
	if uint64(aT) < 18446743528248705024 {
		goto y
	}
	Q = base.F64_convert_i32_s(base.I32_wrap_i64(aT))
z:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Q
	aU = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if uint64(aU) < 18446743528248705024 {
		goto A
	}
	ai = base.F64_convert_i32_s(base.I32_wrap_i64(aU))
B:
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = ai
	aV = *(*int64)(unsafe.Add(a, uint32(i+48)))
	if uint64(aV) < 18446743528248705024 {
		goto C
	}
	aj = base.F64_convert_i32_s(base.I32_wrap_i64(aV))
D:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aj
	aW = *(*int64)(unsafe.Add(a, uint32(i+56)))
	if uint64(aW) < 18446743528248705024 {
		goto E
	}
	ak = base.F64_convert_i32_s(base.I32_wrap_i64(aW))
F:
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = ak
	aX = *(*int64)(unsafe.Add(a, uint32(i - -64)))
	if uint64(aX) < 18446743528248705024 {
		goto G
	}
	al = base.F64_convert_i32_s(base.I32_wrap_i64(aX))
H:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = al
	aY = *(*int64)(unsafe.Add(a, uint32(i+72)))
	if uint64(aY) < 18446743528248705024 {
		goto I
	}
	am = base.F64_convert_i32_s(base.I32_wrap_i64(aY))
J:
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = am
	aZ = *(*int64)(unsafe.Add(a, uint32(i+80)))
	if uint64(aZ) < 18446743528248705024 {
		goto K
	}
	an = base.F64_convert_i32_s(base.I32_wrap_i64(aZ))
L:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = an
	a0 = *(*int64)(unsafe.Add(a, uint32(i+88)))
	if uint64(a0) < 18446743528248705024 {
		goto M
	}
	ao = base.F64_convert_i32_s(base.I32_wrap_i64(a0))
N:
	*(*float64)(unsafe.Add(a, uint32(b)+376)) = ao
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	c3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	bp = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bp
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d8
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 208 | bq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25536176
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 264 | bq
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	o = b + 224
	R = b + 280
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs != 0 {
		goto O
	}
	ap = 8637704
P:
	c4 = *(*int64)(unsafe.Add(a, uint32(ap)))
	c5 = c4 & -4294967296
	if c5 == -489626271744 {
		goto Q
	}
	if c5 != -498216206336 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 12
	bx = base.I32_wrap_i64(c4)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	if bx == 0 {
		goto g
	}
	by = b + 72
	m.StepsLeft = c - 1
	ek = Fn7856(m, l0, by, R, o)
	a = m.M
	c = m.StepsLeft
	if ek == 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	eo = Fn8046(m, l0, by, en+1916, b+152)
	a = m.M
	c = m.StepsLeft
	if eo != 0 {
		goto S
	}
T:
	es = *(*int32)(unsafe.Add(a, uint32(b)+144))
	et = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
g:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
U:
	l = 0
c:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	m.G0 = b + 384
	m.StepsLeft = c
	return l
u:
	O = base.F64_reinterpret_i64(aR)
	goto v
w:
	P = base.F64_reinterpret_i64(aS)
	goto x
y:
	Q = base.F64_reinterpret_i64(aT)
	goto z
A:
	ai = base.F64_reinterpret_i64(aU)
	goto B
C:
	aj = base.F64_reinterpret_i64(aV)
	goto D
E:
	ak = base.F64_reinterpret_i64(aW)
	goto F
G:
	al = base.F64_reinterpret_i64(aX)
	goto H
I:
	am = base.F64_reinterpret_i64(aY)
	goto J
K:
	an = base.F64_reinterpret_i64(aZ)
	goto L
M:
	ao = base.F64_reinterpret_i64(a0)
	goto N
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = 0
	if base.B2i32(h == bC)|base.B2i32(4294967285 < uint32(h-12)) == bC {
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ez == 0 {
		goto l
	}
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+252)))
	if fP<<32 == -523986010112 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_trunc_sat_f64_s(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_trunc_sat_f64_s(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_trunc_sat_f64_s(P)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_trunc_sat_f64_s(O)
	m.StepsLeft = c - 1
	Fn7823(m, b+176, aj, ak, al, am, an, ao)
	a = m.M
	c = m.StepsLeft
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	z = b - -64
	m.StepsLeft = c - 1
	eA = Fn8308(m, l0, o, b+144, y, z)
	a = m.M
	c = m.StepsLeft
	if eA == y {
		l = y
		goto c
	}
	bD = 192
	bE = b + bD
	bF = 0
	eB = m.G0
	g = eB - bD
	m.G0 = g
	if 6 <= h {
		goto X
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = bK
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = G
	bL = g + 48
	m.StepsLeft = c - 1
	eD = Fn8310(m, l0, o, z, h, bL)
	a = m.M
	c = m.StepsLeft
	if eD == bK {
		A = bF
		goto h
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bM
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ad
	fR = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = fS
	m.StepsLeft = c - 1
	eE = Fn8290(m, l0, o, g+104)
	a = m.M
	c = m.StepsLeft
	if eE == bM {
		A = bF
		goto h
	}
	j = g + 8
	as = g + 112
	dc = *(*int64)(unsafe.Add(a, uint32(g)+104))
	dd = 1000000000
	de = base.I64_div_s(dc, dd)
	a4 = dc - de*dd
	bN = base.I32_wrap_i64(a4)
	if a4 < 0 {
		goto Y
	}
	at = bN
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(as)+8))
	V = bO + at
	if base.B2i32(at < 0) == base.B2i32(V < bO) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ap = br
	goto P
Q:
	if bs == 0 {
		goto V
	}
	S = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ea&16 != 0 {
		bu = S
		goto m
	}
	m.StepsLeft = c - 1
	bt = Fn5955(m, S, l0)
	a = m.M
	c = m.StepsLeft
	if bt != 0 {
		bu = bt
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	l = 0
	goto c
m:
	m.StepsLeft = c - 1
	ed = Fn8047(m, l0, bu, 2, b+204)
	a = m.M
	c = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	bv = 0
	if ed == bv {
		l = bv
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	h = eg
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	m.StepsLeft = c - 1
	eh = Fn6542(m, l0, ap, b+144)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8482294
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8498293
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+48, 2)
	a = m.M
	c = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if bw != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 12
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ei
	goto g
ab:
	m.StepsLeft = c - 1
	Fn1062(m, bw)
	a = m.M
	c = m.StepsLeft
	goto ac
ad:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	h = bB
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8422196
	m.StepsLeft = c - 1
	Fn11038(m, l0, 726, b+32, 1)
	a = m.M
	c = m.StepsLeft
	goto g
o:
	m.StepsLeft = c - 1
	eu = Fn8047(m, l0, bA, 2, b+204)
	a = m.M
	c = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	if eu == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bB != 0 {
		goto ad
	}
	goto n
S:
	T = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if T == 0 {
		goto ae
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if er&16 != 0 {
		bA = T
		goto o
	}
	m.StepsLeft = c - 1
	bz = Fn5955(m, T, l0)
	a = m.M
	c = m.StepsLeft
	if bz != 0 {
		bA = bz
		goto o
	}
	goto T
ae:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	goto n
W:
	if h != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8468080
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422196
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	l = 0
	goto c
p:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(n, n) != 0 {
		goto af
	}
	d5 = n
ag:
	c2 = 0
	d1 = base.I64_reinterpret_f64(n)
	d2 = d1 & 9223372036854775807
	d3 = 9218868437227405312
	if base.B2i32(base.F64_ge(n, float64(-2.147483648e+09)) == c2)|(base.B2i32(d1 == int64(-9223372036854775807-1))|base.B2i32(d2 == d3)|base.B2i32(uint64(d3) < uint64(d2)))|(base.B2i32(base.F64_le(n, float64(2.147483647e+09)) == c2)|base.F64_ne(n, base.F64_trunc(n))) != 0 {
		goto ah
	}
	d4 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(n)) | -541165879296
ai:
	*(*int64)(unsafe.Add(a, uint32(fI-16))) = d4
	l = 1
	goto c
aj:
	bo = float64(0)
	cX = 0
	if base.B2i32(base.F64_ne(O, bo)|base.F64_ne(P, bo)|base.F64_ne(Q, bo) == cX)&base.B2i32(4 < uint32(h)) == cX {
		goto ak
	}
	v = b + 144
	k = b + 304
	fF = m.G0
	D = fF - 16
	m.G0 = D
	ge = *(*float64)(unsafe.Add(a, uint32(k)+32))
	gf = *(*float64)(unsafe.Add(a, uint32(k)+40))
	gg = *(*float64)(unsafe.Add(a, uint32(k)+48))
	gh = *(*float64)(unsafe.Add(a, uint32(k)+56))
	gi = *(*float64)(unsafe.Add(a, uint32(k)+64))
	gj = *(*float64)(unsafe.Add(a, uint32(k)+72))
	m.StepsLeft = c - 1
	Fn7823(m, D, ge, gf, gg, gh, gi, gj)
	a = m.M
	c = m.StepsLeft
	gk = *(*float64)(unsafe.Add(a, uint32(k)+24))
	dU = base.I64_trunc_sat_f64_s(gk) * 86400
	dV = *(*int64)(unsafe.Add(a, uint32(D)))
	N = dV + dU
	aP = base.B2i32(dU < 0) ^ base.B2i32(N < dV)
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1000000000 <= aQ {
		goto al
	}
	if aP == 0 {
		dY = N
		cY = aQ
		goto q
	}
am:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+192))
	n = gd
	goto p
l:
	fU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+300)))
	if fU<<32 == -523986010112 {
		goto aj
	}
	m.StepsLeft = c - 1
	Fn7823(m, b+144, aj, ak, al, am, an, ao)
	a = m.M
	c = m.StepsLeft
	du = base.I64_trunc_sat_f64_s(ai) * 86400
	dv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	I = du + dv
	az = base.B2i32(du < 0) ^ base.B2i32(I < dv)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if 1000000000 <= aA {
		goto an
	}
	if az != 0 {
		goto f
	}
	W = aA
	a8 = I
ao:
	aB = 0
	b0 = base.B2i32(aB < W) & base.B2i32(a8 < 0)
	if b0 != 0 {
		goto ap
	}
	aC = W
aq:
	r = 1000
	b1 = base.I32_div_s(aC, r)
	X = aC - b1*r
	b2 = 31
	b3 = X>>(uint(b2)%32) + b1
	b4 = base.I32_div_s(b3, r)
	Y = b3 - b4*r
	b5 = Y>>(uint(b2)%32) + b4
	b6 = base.I32_div_s(base.I32_extend16_s(b5), r)
	Z = base.I32_extend16_s(b5 - b6*r)
	dy = a8 + base.I64_extend_i32_u(b0) + base.I64_extend16_s(base.I64_extend_i32_u(b6)) + base.I64_extend_i32_s(Z>>15)
	ae = 60
	dz = base.I64_div_s(dy, ae)
	a9 = dy - dz*ae
	af = 63
	dA = a9>>(uint(af)%64) + dz
	dB = base.I64_div_s(dA, ae)
	ba = dA - dB*ae
	dC = ba>>(uint(af)%64) + dB
	dD = 24
	dE = base.I64_div_s(dC, dD)
	bb = dC - dE*dD
	bc = bb>>(uint(af)%64) + dE
	dF = bc >> (uint(af) % 64)
	if 104249991375 <= uint64(bc^dF-dF) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_trunc_sat_f64_s(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_trunc_sat_f64_s(P)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_trunc_sat_f64_s(O)
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	aE = b + 296
	m.StepsLeft = c - 1
	eK = Fn7809(m, l0, aE, R, b+112, aD, b+100)
	a = m.M
	c = m.StepsLeft
	if eK == aD {
		goto U
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bd
	eL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eL
	fV = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fV
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eM
	fW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if X < 0 {
		goto as
	}
	b7 = X
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	if Y < 0 {
		goto au
	}
	b8 = Y
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	if Z < 0 {
		goto aw
	}
	b9 = Z
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = base.I32_wrap_i64(a9)
	if a9 < 0 {
		goto ay
	}
	cb = ca
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	cc = base.I32_wrap_i64(ba)
	if ba < 0 {
		goto aA
	}
	cd = cc
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = base.I32_wrap_i64(bb)
	if bb < 0 {
		goto aC
	}
	cf = ce
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	aa = b + 192
	eN = m.G0
	d = eN - 176
	m.G0 = d
	e = b + 144
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = b - -64
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != C {
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eO != eP {
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eQ != eR {
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eS != eT {
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if eU != eV {
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eW != eX {
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eY != eZ {
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if e0 != e1 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if e2 != e3 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	u = 1
i:
	m.G0 = d + 176
	if u == 0 {
		l = aB
		goto c
	}
	goto r
aE:
	if A != 0 {
		goto r
	}
	l = y
	goto c
h:
	m.G0 = g + 192
	goto aE
X:
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	U = bH - bG
	if base.B2i32(0 < bG) != base.B2i32(U < bH) {
		goto f
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(o)))
	c7 = *(*int64)(unsafe.Add(a, uint32(z)))
	E = c7 - c6
	aq = base.B2i32(0 < c6) ^ base.B2i32(E < c7)
	if U < 0 {
		goto aF
	}
	if aq != 0 {
		goto f
	}
	ar = U
	F = E
aG:
	a2 = 1000000000
	da = F * a2
	db = da + base.I64_extend_i32_s(ar)
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = db
	a3 = 32
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = base.I64_extend_i32_u(base.B2i32(uint64(db) < uint64(da))) + (base.I64_extend_i32_s(ar>>31) + F>>63&-1000000000) + int64(uint64(int64(uint64(F)>>(uint(a3)%64))*a2+int64(uint64(F&4294967295*a2)>>(uint(a3)%64)))>>(uint(a3)%64))
	bI = 6
	bJ = h - bI
	if uint32(bI) <= uint32(bJ) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 0
	fQ = *(*int64)(unsafe.Add(a, uint32(bJ<<3)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = fQ
	m.StepsLeft = c - 1
	f8 = Fn8030(m, g+112, g+48)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bE))) = f8
	A = 1
	goto h
aF:
	a1 = E - 1
	eC = base.B2i32(E <= a1)
	if aq|eC != 0 {
		goto f
	}
	if E <= a1 {
		goto aH
	}
	c8 = a1
aI:
	if aq != 0 {
		goto aJ
	}
	c9 = c8
aK:
	ar = U + 1000000000
	F = c9
	goto aG
aH:
	c8 = 0
	goto aI
aJ:
	c9 = -1
	goto aK
aL:
	*(*int64)(unsafe.Add(a, uint32(g)+176)) = 0
	m.StepsLeft = c - 1
	ay = Fn7839(m, l0, bL, o, z, j, b+240, b+248, 1, h, 3, as)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		A = ay
		goto h
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(g)+176))
	*(*float64)(unsafe.Add(a, uint32(bE))) = f9
	A = ay
	goto h
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	at = bN + 1000000000
	goto Z
aa:
	df = a4>>63 + de
	dg = *(*int64)(unsafe.Add(a, uint32(as)))
	H = dg + df
	au = base.B2i32(df < 0) ^ base.B2i32(H < dg)
	if 1000000000 <= V {
		goto aM
	}
	if au != 0 {
		goto s
	}
	dj = H
	av = V
aN:
	bP = 1000000
	aw = base.I32_div_s(av, bP)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aw
	bQ = av - aw*bP
	bR = 1000
	bS = base.I32_div_s(bQ, bR)
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bS
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bQ - bS*bR
	a6 = 1000
	q = base.I64_extend_i32_s(aw) + dj*a6
	dk = base.I64_div_s(q, a6)
	x = 63
	dl = 60
	dm = base.I64_rem_s((q-dk*a6)>>(uint(x)%64)+dk, dl)
	bT = 60
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = base.I32_wrap_i64(dm>>(uint(x)%64))&bT + base.I32_wrap_i64(dm)
	dn = 60000
	do = base.I64_div_s(q, dn)
	dp = base.I64_rem_s((q-do*dn)>>(uint(x)%64)+do, dl)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = base.I32_wrap_i64(dp>>(uint(x)%64))&bT + base.I32_wrap_i64(dp)
	dq = 3600000
	dr = base.I64_div_s(q, dq)
	ds = base.I64_rem_s((q-dr*dq)>>(uint(x)%64)+dr, int64(24))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = base.I32_wrap_i64(ds>>(uint(x)%64))&24 + base.I32_wrap_i64(ds)
	fT = base.I64_div_u_s(q+46387767571200000, int64(86400000))
	bU = 3
	bV = base.I32_wrap_i64(fT)<<2 | bU
	bW = 146097
	bX = base.I32_div_u_s(bV, bW)
	dt = base.I64_extend_i32_u(bV-bX*bW|bU) * 2939745
	ax = base.I32_wrap_i64(dt)
	eG = base.B2i32(3598247879 < uint32(ax))
	*(*int32)(unsafe.Add(a, uint32(j))) = bX*100 + base.I32_wrap_i64(int64(uint64(dt)>>32)) + eG - 1468000
	eH = base.I32_div_u_s(ax, int32(11758980))
	bY = eH*2141 + 132377
	if 3598247879 < uint32(ax) {
		goto aO
	}
	bZ = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = int32(uint32(bY)>>16) + bZ
	eI = base.I32_div_u_s(bY&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eI + 1
	goto aL
aM:
	a5 = H + 1
	eF = base.B2i32(a5 < H)
	if au|eF != 0 {
		goto s
	}
	if a5 < H {
		goto aQ
	}
	dh = a5
aR:
	if au != 0 {
		goto aS
	}
	di = dh
aT:
	dj = di
	av = V - 1000000000
	goto aN
aQ:
	dh = 0
	goto aR
aS:
	di = 1
	goto aT
aO:
	bZ = -11
	goto aP
an:
	a7 = I + 1
	eJ = base.B2i32(a7 < I)
	if az|eJ != 0 {
		goto f
	}
	if a7 < I {
		goto aU
	}
	dw = a7
aV:
	if az != 0 {
		goto aW
	}
	dx = dw
aX:
	W = aA - 1000000000
	a8 = dx
	goto ao
aU:
	dw = 0
	goto aV
aW:
	dx = 1
	goto aX
ap:
	aC = W - 1000000000
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, 0, 1)
	a = m.M
	c = m.StepsLeft
	l = aB
	goto c
as:
	b7 = X + 1000
	goto at
au:
	b8 = Y + 1000
	goto av
aw:
	b9 = Z + 1000
	goto ax
ay:
	cb = ca + 60
	goto az
aA:
	cd = cc + 60
	goto aB
aC:
	cf = ce + 24
	goto aD
t:
	goto f
d:
	if uint32(B+271820) < 547580 {
		goto e
	}
	if B < 0 {
		goto aY
	}
	if B != 275760 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cj == 9 {
		goto aZ
	}
	if 9 < cj {
		goto a
	}
e:
	if uint32(C+271820) < 547580 {
		goto b
	}
	if C < 0 {
		goto a0
	}
	if C != 275760 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cn == 9 {
		goto a1
	}
	if cn < 10 {
		goto b
	}
a:
	co = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, co, 1)
	a = m.M
	c = m.StepsLeft
	u = co
	goto i
b:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aH
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = J
	m.StepsLeft = c - 1
	fi = Fn8029(m, l0, e, f, aE, h, d+32)
	a = m.M
	c = m.StepsLeft
	if fi == aH {
		u = aH
		goto i
	}
	if 6 <= h {
		goto a2
	}
	if h == 5 {
		goto a3
	}
	fZ = int64(*(*int32)(unsafe.Add(a, uint32(e)+24)))
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	f1 = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	f2 = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	fl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fm = base.I32_rem_s(s, int32(100))
	if fm != 0 {
		goto a4
	}
	cs = 15
a5:
	if cs&s != 0 {
		goto a6
	}
	ct = 25534708
a7:
	cu = 4
	fn = *(*int32)(unsafe.Add(a, uint32(fl<<2+ct-cu)))
	cv = s - 1601
	cw = 400
	cx = base.I32_div_s(cv, cw)
	cy = s - 1901
	fo = base.I32_div_s(cy, int32(-100))
	cz = s - 1969
	cA = base.I32_div_s(cz, cu)
	aL = 31
	fp = base.I32_rem_s(cy, int32(100))
	dO = fZ + (f0*60000 + f1*3600000 + f2*1000) + base.I64_extend_i32_s(fk+(s*365+fn+cx+fo+cA)+(cv-cx*cw)>>(uint(aL)%32)+int32(uint32(fp)>>(uint(aL)%32))+(cz-cA<<2)>>(uint(aL)%32)-719051)*86400000
	dP = 1000
	dQ = base.I64_div_s(dO, dP)
	bj = dO - dQ*dP
	cB = base.I32_wrap_i64(bj)
	if bj < 0 {
		goto a8
	}
	cC = cB
a9:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cD = fq + fr*1000
	cE = 0
	if cE < cD {
		goto ba
	}
	aM = cE
bb:
	if 999999 <= aM {
		goto bc
	}
	cF = aM
bd:
	ab = cC*1000000 + cF
	fs = base.B2i32(999999999 < uint32(ab))
	if 999999999 < uint32(ab) {
		goto be
	}
	cG = ab
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = cG
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = base.I64_extend_i32_u(fs) + (bj>>63 + dQ)
	f3 = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	f4 = int64(*(*int32)(unsafe.Add(a, uint32(f)+16)))
	f5 = int64(*(*int32)(unsafe.Add(a, uint32(f)+12)))
	f6 = int64(*(*int32)(unsafe.Add(a, uint32(f)+20)))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fv = base.I32_rem_s(t, int32(100))
	if fv != 0 {
		goto bg
	}
	cH = 15
bh:
	if cH&t != 0 {
		goto bi
	}
	cI = 25534708
bj:
	cJ = 4
	fw = *(*int32)(unsafe.Add(a, uint32(fu<<2+cI-cJ)))
	cK = t - 1601
	cL = 400
	cM = base.I32_div_s(cK, cL)
	cN = t - 1901
	fx = base.I32_div_s(cN, int32(-100))
	cO = t - 1969
	cP = base.I32_div_s(cO, cJ)
	aN = 31
	fy = base.I32_rem_s(cN, int32(100))
	dR = f3 + (f4*60000 + f5*3600000 + f6*1000) + base.I64_extend_i32_s(ft+(t*365+fw+cM+fx+cP)+(cK-cM*cL)>>(uint(aN)%32)+int32(uint32(fy)>>(uint(aN)%32))+(cO-cP<<2)>>(uint(aN)%32)-719051)*86400000
	dS = 1000
	dT = base.I64_div_s(dR, dS)
	bk = dR - dT*dS
	cQ = base.I32_wrap_i64(bk)
	if bk < 0 {
		goto bk
	}
	cR = cQ
bl:
	fz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cS = fz + fA*1000
	cT = 0
	if cT < cS {
		goto bm
	}
	aO = cT
bn:
	if 999999 <= aO {
		goto bo
	}
	cU = aO
bp:
	ac = cR*1000000 + cU
	fB = base.B2i32(999999999 < uint32(ac))
	if 999999999 < uint32(ac) {
		goto bq
	}
	cV = ac
br:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(fB) + (bk>>63 + dT)
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25536236
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fC
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = 0
	m.StepsLeft = c - 1
	cW = Fn7839(m, l0, d+32, d+80, d+16, e, d+12, aE, 1, h, 3, d+96)
	a = m.M
	c = m.StepsLeft
	if cW != 0 {
		goto bs
	}
bt:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	u = cW
	goto i
aY:
	if B != -271821 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(aF == 4)&base.B2i32(cg == 19) == 0 {
		goto bu
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if e4 != 0 {
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if e5 != 0 {
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if e6 != 0 {
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e7 != 0 {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if e8 != 0 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if e9 != 0 {
		goto e
	}
	goto a
bu:
	ch = 4
	if aF == ch {
		goto bv
	}
	ci = base.B2i32(ch < aF)
bw:
	if ci != 0 {
		goto e
	}
	goto a
bv:
	ci = base.B2i32(19 < cg)
	goto bw
aZ:
	fa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fa < 14 {
		goto e
	}
	goto a
a0:
	if C != -271821 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(aG == 4)&base.B2i32(ck == 19) == 0 {
		goto bx
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fb != 0 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if fc != 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if fd != 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if fe != 0 {
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ff != 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if fg != 0 {
		goto b
	}
	goto a
bx:
	cl = 4
	if aG == cl {
		goto by
	}
	cm = base.B2i32(cl < aG)
bz:
	if cm != 0 {
		goto b
	}
	goto a
by:
	cm = base.B2i32(19 < ck)
	goto bz
a1:
	fh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 14 <= fh {
		goto a
	}
	goto b
a2:
	ag = *(*int64)(unsafe.Add(a, uint32(d)+64))
	be = 1000000000
	dG = ag * be
	cp = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dH = dG + base.I64_extend_i32_s(cp)
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = dH
	bf = 32
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = base.I64_extend_i32_u(base.B2i32(uint64(dH) < uint64(dG))) + (base.I64_extend_i32_s(cp>>31) + ag>>63&-1000000000 + int64(uint64(int64(uint64(ag)>>(uint(bf)%64))*be+int64(uint64(ag&4294967295*be)>>(uint(bf)%64)))>>(uint(bf)%64)))
	cq = 6
	cr = h - cq
	if uint32(cq) <= uint32(cr) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 0
	fX = *(*int64)(unsafe.Add(a, uint32(cr<<3)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = fX
	m.StepsLeft = c - 1
	ga = Fn8030(m, d+96, d+80)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aa))) = ga
	u = 1
	goto i
a3:
	fY = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	dI = fY * 86400
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	K = dI + dJ
	aI = base.B2i32(dI < 0) ^ base.B2i32(K < dJ)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 1000000000 <= aJ {
		goto bA
	}
	if aI != 0 {
		goto t
	}
	aK = aJ
	L = K
bB:
	bh = 1000000000
	dM = L * bh
	dN = dM + base.I64_extend_i32_s(aK)
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = dN
	bi = 32
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = base.I64_extend_i32_u(base.B2i32(uint64(dN) < uint64(dM))) + (base.I64_extend_i32_s(aK>>31) + L>>63&-1000000000) + int64(uint64(int64(uint64(L)>>(uint(bi)%64))*bh+int64(uint64(L&4294967295*bh)>>(uint(bi)%64)))>>(uint(bi)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 86400000000000
	m.StepsLeft = c - 1
	gb = Fn8030(m, d+96, d+80)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aa))) = gb
	u = 1
	goto i
bA:
	bg = K + 1
	fj = base.B2i32(bg < K)
	if aI|fj != 0 {
		goto t
	}
	if bg < K {
		goto bC
	}
	dK = bg
bD:
	if aI != 0 {
		goto bE
	}
	dL = dK
bF:
	aK = aJ - 1000000000
	L = dL
	goto bB
bC:
	dK = 0
	goto bD
bE:
	dL = 1
	goto bF
a4:
	cs = 3
	goto a5
a6:
	ct = 25534656
	goto a7
a8:
	cC = cB + 1000
	goto a9
ba:
	aM = cD
	goto bb
bc:
	cF = 999999
	goto bd
be:
	cG = ab - 1000000000
	goto bf
bg:
	cH = 3
	goto bh
bi:
	cI = 25534656
	goto bj
bk:
	cR = cQ + 1000
	goto bl
bm:
	aO = cS
	goto bn
bo:
	cU = 999999
	goto bp
bq:
	cV = ac - 1000000000
	goto br
bs:
	gc = *(*float64)(unsafe.Add(a, uint32(d)+160))
	*(*float64)(unsafe.Add(a, uint32(aa))) = gc
	goto bt
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8469294
	m.StepsLeft = c - 1
	Fn11038(m, l0, 743, b+16, 1)
	a = m.M
	c = m.StepsLeft
	l = 0
	goto c
bG:
	fH = m.G0
	p = fH - 32
	m.G0 = p
	cZ = b + 176
	ah = *(*int64)(unsafe.Add(a, uint32(cZ)))
	bm = 1000000000
	dZ = ah * bm
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	d0 = dZ + base.I64_extend_i32_s(c0)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d0
	bn = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(base.B2i32(uint64(d0) < uint64(dZ))) + (base.I64_extend_i32_s(c0>>31) + ah>>63&-1000000000 + int64(uint64(int64(uint64(ah)>>(uint(bn)%64))*bm+int64(uint64(ah&4294967295*bm)>>(uint(bn)%64)))>>(uint(bn)%64)))
	c1 = h - 5
	if 7 <= uint32(c1) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	f7 = *(*int64)(unsafe.Add(a, uint32(c1<<3)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(p))) = f7
	m.StepsLeft = c - 1
	gp = Fn8030(m, p+16, p)
	a = m.M
	c = m.StepsLeft
	m.G0 = p + 32
	n = gp
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dY
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = cY
	gl = *(*float64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_trunc_sat_f64_s(gl)
	gm = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_trunc_sat_f64_s(gm)
	gn = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_trunc_sat_f64_s(gn)
	m.G0 = D + 16
	goto bG
al:
	bl = N + 1
	fG = base.B2i32(bl < N)
	if aP|fG != 0 {
		goto am
	}
	if bl < N {
		goto bH
	}
	dW = bl
bI:
	if aP != 0 {
		goto bJ
	}
	dX = dW
bK:
	dY = dX
	cY = aQ - 1000000000
	goto q
bH:
	dW = 0
	goto bI
bJ:
	dX = 1
	goto bK
af:
	d5 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ag
ah:
	d4 = base.I64_reinterpret_f64(d5)
	goto ai
}
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, aC, d, r, s, I, z, t, J, c, u, K, g, aD, L, aE int32
	var N, aF, aG, aH, O, P, aI, Q, A, aJ, aK, aL, aM, aN, n, v int32
	var aO, aP, aQ, aR, aS, aT, aU, f, aV, b, B, R, aW, S, aX, T int32
	var aY, aZ, a0, U, V, C, a1, a2, a3, a4, W, a5, a6, a7, D, a8 int32
	var j, X, Y, a9, ba, E, bb, Z, aa, o, ab, F, p, bc, ac, w int32
	var ad, ae, x, bd, af, ag, G, H, ah, ai, aj, k, ak, be, al, am int32
	var an, ao, ap, bf, y, l, bg, aq, ar, as, bh, bi, at, bj, au, bk int32
	var av, bl, aw, bm, bn, ax, bo, ay, bp, az, bq, aA, aB int32
	var h, i int64
	_, _, _, _ = aQ, a3, a8, bh
	q = 0
	aC = m.G0
	d = aC - 288
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d)+156)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if base.B2i32(r < q)|base.B2i32(s < r)|base.B2i32(s <= q) == q {
		goto j
	}
	z = r
k:
	if l1 != 0 {
		goto l
	}
	t = 3
m:
	J = 0
	if base.B2i32(z != s)|base.B2i32(s <= J) == J {
		goto n
	}
	if 0 <= z {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	O = aH
o:
	P = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P < aI {
		j = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+444))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aJ == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m.StepsLeft = e - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, A, t, 5)
	a = m.M
	e = m.StepsLeft
	n = aN
q:
	v = 0
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m.StepsLeft = e - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, d+156, v, v, l3)
	a = m.M
	e = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < aR {
		j = v
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = e - 1
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e = m.StepsLeft
	j = aU
a:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if X&1 != 0 {
		goto r
	}
	Y = X & 30
s:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25837860
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+156)))
	if ba != 0 {
		goto t
	}
	E = d + 160
u:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+280))
	Z = E + bb<<1
	if E == 0 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if o < 0 {
		goto w
	}
	if uint32(o) <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	F = 65512
y:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	p = F
e:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ac = base.I32_extend16_s(p)
	if ac < 0 {
		goto z
	}
	w = ac >> 5
A:
	if j < w {
		goto B
	}
	ad = w
C:
	ae = 0
	if ae <= j {
		goto D
	}
	x = ae
E:
	if p&17 == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 25837860
	ak = x<<1 + d + 34
H:
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(be)
	al = 0
	an = ak
	ao = al
	ap = al
I:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	bf = *(*int32)(unsafe.Add(a, uint32(d)+100))
	y = int32(*(*int16)(unsafe.Add(a, uint32(d)+96)))
	if y < 0 {
		goto J
	}
	l = y >> 5
K:
	if l != 0 {
		goto L
	}
	at = y
M:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 25837860
	if at&4 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	au = bj - 4
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bk - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aw = bl - 4
	if aw == 25542640 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn1062(m, aw)
	a = m.M
	e = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25837860
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if bm&4 == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ax = bn - 4
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bo - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	az = bp - 4
	if az == 25542640 {
		goto c
	}
	m.StepsLeft = e - 1
	Fn1062(m, az)
	a = m.M
	e = m.StepsLeft
c:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+156)))
	if bq != 1 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if aA != 25542640 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+240))
	if aB == 25542640 {
		goto f
	}
	m.StepsLeft = e - 1
	Fn1062(m, aB)
	a = m.M
	e = m.StepsLeft
f:
	m.G0 = d + 288
	m.StepsLeft = e
	return
j:
	I = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = I
	z = I
	goto k
l:
	t = 0
	goto m
d:
	f = 0
	aV = m.G0
	b = aV - 464
	m.G0 = b
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(B)
	R = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	aW = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25882588
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+408)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(f)
	S = 2
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = S
	aX = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+354)) = uint8(aX)
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 25879776
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25886640
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 25887160
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(B)
	T = 25882712
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = T
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25888440
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	aY = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 376
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	m.StepsLeft = e - 1
	aZ = Fn9553(m, b, l0, f, l3)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < a0 {
		D = f
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(U)+256)) = 5
	*(*int32)(unsafe.Add(a, uint32(U)+252)) = t
	V = *(*int32)(unsafe.Add(a, uint32(b)+440))
	C = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	m.StepsLeft = e - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, V, d+156, C, C, l3)
	a = m.M
	e = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < a4 {
		D = f
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+440))
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	m.StepsLeft = e - 1
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	e = m.StepsLeft
	D = a7
g:
	m.StepsLeft = e - 1
	a8 = Fn9543(m, b)
	a = m.M
	e = m.StepsLeft
	m.G0 = b + 464
	j = D
	goto a
n:
	m.StepsLeft = e - 1
	c = Fn1061(m, 464)
	a = m.M
	e = m.StepsLeft
	if c != 0 {
		u = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(u)
		K = 25837860
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
		g = 0
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(g)
		aD = 65533
		*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aD)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25882588
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = -2
		*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
		h = 0
		*(*int64)(unsafe.Add(a, uint32(c)+100)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
		*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(g)
		*(*int64)(unsafe.Add(a, uint32(c)+400)) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(c)+392)) = g
		*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(g)
		L = 2
		*(*int32)(unsafe.Add(a, uint32(c)+364)) = L
		aE = 17
		*(*uint8)(unsafe.Add(a, uint32(c)+354)) = uint8(aE)
		*(*uint16)(unsafe.Add(a, uint32(c)+352)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(c)+348)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+344)) = 25879776
		*(*int64)(unsafe.Add(a, uint32(c)+328)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+320)) = -4294967296
		*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(g)
		*(*uint16)(unsafe.Add(a, uint32(c)+256)) = uint16(L)
		*(*int32)(unsafe.Add(a, uint32(c)+252)) = K
		*(*int32)(unsafe.Add(a, uint32(c)+248)) = 25886640
		*(*int32)(unsafe.Add(a, uint32(c)+240)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+232)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+228)) = 25887160
		*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(u)
		N = 25882712
		*(*int32)(unsafe.Add(a, uint32(c)+220)) = N
		*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(c)+212)) = N
		*(*int64)(unsafe.Add(a, uint32(c)+204)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+200)) = 25888440
		*(*int32)(unsafe.Add(a, uint32(c)+192)) = g
		aF = 65535
		*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(aF)
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = c + 376
		*(*int64)(unsafe.Add(a, uint32(c)+456)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+448)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+440)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+432)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+424)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+416)) = h
		m.StepsLeft = e - 1
		aG = Fn9553(m, c, l0, u, l3)
		a = m.M
		e = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
		*(*int32)(unsafe.Add(a, uint32(c))) = aG
		O = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
p:
	aK = *(*int32)(unsafe.Add(a, uint32(A+t<<2)+108))
	n = aK
	goto q
r:
	Y = 2
	goto s
t:
	E = a9
	goto u
v:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(aa)
	p = aa
	goto e
w:
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	p = ab
	goto e
x:
	F = o<<5 | 8
	goto y
z:
	w = bc
	goto A
B:
	ad = j
	goto C
D:
	x = ad
	goto E
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(am)
	an = G
	ao = k
	ap = G
	goto I
P:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = k
	am = 65512
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 25837860
	G = ag + x<<1
	H = bd - j
	ah = w - x
	if H < ah {
		goto Q
	}
	ai = ah
R:
	aj = 0
	if aj <= H {
		goto S
	}
	k = aj
T:
	if k < 0 {
		ak = G
		goto H
	}
	if 1023 < uint32(k) {
		goto P
	}
	am = k<<5 | 8
	goto h
F:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if p&2 != 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if af != 0 {
		ag = af
		goto i
	}
	goto G
U:
	ag = d + 34
	goto i
Q:
	ai = H
	goto R
S:
	k = ai
	goto T
J:
	l = bf
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if y&2 != 0 {
		goto V
	}
	aq = bg
W:
	ar = 0
	if ar < l {
		goto X
	}
	as = ar
Y:
	m.StepsLeft = e - 1
	bh = Fn8749(m, l2, aq, l>>31&l, as)
	a = m.M
	e = m.StepsLeft
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	at = bi
	goto M
V:
	aq = d + 98
	goto W
X:
	as = l
	goto Y
N:
	m.StepsLeft = e - 1
	Fn1062(m, aA)
	a = m.M
	e = m.StepsLeft
	goto O
}
func Fn10051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cL, fZ, N, f0, f1, f2, f3, o, d, i, k, p, t, cM, T, cN int32
	var aZ, f4, f5, ap, f6, a0, f7, f8, U, e, cO, a1, cP, f9, cQ, ga int32
	var gb, cR, gc, gd, ge, aq, cS, a2, cT, a3, a4, a5, ar, cU, a6, a7 int32
	var cV, a8, cW, a9, ba, bb, as, cX, bc, bd, at, cY, gf, gg, V, gh int32
	var gi, au, be, cZ, gj, gk, gl, av, c0, bf, c1, bg, bh, bi, aw, c2 int32
	var bj, bk, c3, bl, c4, bm, bn, bo, ax, c5, bp, bq, c6, br, bs, gm int32
	var gn, gp, gq, c7, gr, gs, gt, gu, c8, gv, gw, gx, gy, gz, gA, gB int32
	var c9, da, bt, ay, bu, bv, db, dc, bw, dd, de, df, dg, dh, di, gC int32
	var dj, dk, bx, az, by, bz, dl, dm, bA, dn, do, dp, dq, dr, ds, gD int32
	var dt, du, bB, aA, bC, bD, dv, dw, bE, dx, dy, dz, dA, dB, dC, gE int32
	var dD, dE, bF, aB, bG, bH, dF, dG, bI, dH, dI, dJ, dK, dL, dM, gF int32
	var dN, dO, bJ, aC, bK, bL, dP, dQ, bM, dR, dS, dT, dU, dV, dW, gG int32
	var dX, dY, bN, aD, bO, bP, dZ, d0, bQ, d1, d2, d3, d4, d5, d6, gH int32
	var d7, d8, bR, aE, bS, bT, d9, ea, bU, eb, ec, ed, ee, ef, eg, gI int32
	var l, gJ, gK, gL, gM, h, c, f, j, n, v, w, eh, W, ei, bV int32
	var gN, gO, aF, gP, bW, gQ, gR, X, x, ej, bX, ek, gS, el, gT, gU int32
	var em, gV, gW, gX, gY, gZ, g0, g1, g2, en, g3, g4, g5, eo, g6, ep int32
	var g7, g8, Y, g9, ha, aG, bY, eq, hb, hc, hd, Z, er, he, hf, hg int32
	var es, hh, et, hi, eu, hj, hk, hl, bZ, ev, b0, b1, b2, aH, ew, b3 int32
	var b4, hm, hn, ho, hp, P, ex, aa, ey, b5, hq, hr, aI, hs, b6, ht int32
	var hu, ab, y, ez, b7, eA, hv, eB, hw, hx, eC, hy, hz, hA, eD, hB int32
	var hC, hD, eE, hE, hF, eF, aJ, b8, eG, hG, eH, eI, eJ, hH, hI, eK int32
	var hJ, eL, hK, hL, ac, hM, hN, aK, b9, eM, hO, hP, hQ, ad, eN, hR int32
	var hS, hT, eO, hU, eP, hV, eQ, hW, ca, cb, eR, hX, hY, hZ, eS, h0 int32
	var eT, h1, h2, ae, h3, h4, aL, cc, eU, h5, h6, h7, af, eV, h8, h9 int32
	var ia, eW, ib, eX, ic, eY, eZ, id, cd, e0, ce, cf, cg, aM, e1, ch int32
	var ci, ie, ig, ih, e2, e3, ii, ag, g, q, Q, e4, R, ij, ik, il int32
	var im, e5, ah, e6, cj, in, io, aN, ip, ck, iq, ir, ai, O, e7, cl int32
	var e8, is, e9, it, iu, fa, cm, fb, cn, co, cp, aO, fc, cq, cr, cs int32
	var fd, ct, cu, cv, aP, fe, cw, cx, ff, iv, iw, ix, iy, S, fg, aj int32
	var fh, cy, iz, iA, aQ, iB, cz, iC, iD, ak, r, fi, cA, fj, iE, fk int32
	var iF, iG, fl, iH, iI, iJ, F, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, s, i2, i3, i4, aR, i5, al int32
	var fm, i6, i7, am, i8, i9, aS, cB, fn, ja, jb, jc, an, fo, jd, fp int32
	var fq, je, jf, fr, jg, fs, jh, ft, ji, fu, jj, jk, cC, fv, z, u int32
	var A, B, G, C, D, fw, jl, ao, fx, jm, jn, jo, fy, jp, cD, aT int32
	var fz, cE, fA, fB, fC, jq, cF, fD, fE, fF, aU, jr, js, fG, cG, fH int32
	var jt, cH, aV, fI, cI, fJ, fK, fL, ju, cJ, fM, fN, fO, aW, jv, jw int32
	var fP, aX, aY, jx, jy, fQ, jz, fR, jA, fS, jB, fT, fU, jC, jD, fV int32
	var jE, fW, jF, fX, H, E, I, J, K, L, fY, jG, cK int32
	_, _, _ = he, hR, h8
	cL = 0
	fZ = m.G0
	N = fZ - 240
	m.G0 = N
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+44))
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32, int32, int32))(m, N+36, l2, l4)
	a = m.M
	b = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cL < f2 {
		cK = N
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if f3 <= 0 {
		cK = N
		goto x
	}
	o = l0
	d = N
	i = l2
	k = l4
	p = cL
	t = N + 66
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cM != 0 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(f6+p<<2)))
	if 0 <= a0 {
		goto Y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	U = ap
	e = f8 + a0&2147483647
j:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cO != 0 {
		goto Z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+p<<2)))
	cR = gb
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cR
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	m.StepsLeft = b - 1
	ge = m.T0[gd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if ge == 3 {
		goto ab
	}
	m.StepsLeft = b - 1
	av = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	if 7 <= av {
		goto ac
	}
	if av != 6 {
		goto y
	}
ad:
	c3 = e + av - 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if base.B2i32(bl == 0)|base.B2i32(bl != c4) != 0 {
		bp = bl
		bq = c4
		goto z
	}
	bm = c3 + 1
	bn = 8408911
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if ax == 0 {
		bp = ax
		bq = bo
		goto z
	}
	c5 = 1
	if ax == bo {
		bm = bm + c5
		bn = bn + c5
		goto ae
	}
	bp = ax
	bq = bo
z:
	if bp-bq != 0 {
		goto y
	}
	br = -6
	bs = 1
A:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bs
	m.StepsLeft = b - 1
	gm = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	switch gm + br - 3 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	H = o
	E = d
	I = i
	J = k
	K = p
	L = t
h:
	fY = K + 1
	jG = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if fY < jG {
		o = H
		d = E
		i = I
		k = J
		p = fY
		t = L
		goto W
	}
	cK = E
x:
	m.G0 = cK + 240
	m.StepsLeft = b
	return
X:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(cM+p<<1))))
	if !(aZ < cN) {
		f5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
		U = T
		e = f5 + aZ - cN
		goto j
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = T
	e = f4 + aZ
	goto j
Y:
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	U = ap
	e = f7 + a0
	goto j
Z:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(cO+p<<1))))
	cP = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if cP <= a1 {
		goto ak
	}
	cQ = a1
al:
	cR = cQ | 1610612736
	goto aa
ak:
	f9 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	cQ = f9 + (a1 - cP)
	goto al
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	jm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < jm {
		goto l
	}
	jn = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(jn)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 25837860
	m.StepsLeft = b - 1
	jo = Fn8750(m, d+60, d+172, 0)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	if fy&1 != 0 {
		goto m
	}
	jp = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cD = base.I32_extend16_s(fy)
	if cD < 0 {
		goto am
	}
	aT = cD >> 5
an:
	fz = 7
	if aT <= fz {
		goto ao
	}
	cE = aT
ap:
	fA = 7
	fB = cE - fA
	fC = aT - fB
	if fC < fA {
		goto m
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cD&2 != 0 {
		goto aq
	}
	cF = jq
ar:
	fD = cF + fB<<1
	if fD != 25894788 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25894788
	aY = 2
au:
	*(*int32)(unsafe.Add(a, uint32(jo))) = 25837860
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if jx&4 == 0 {
		goto n
	}
	jy = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fQ = jy - 4
	jz = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = jz - 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	if fR != 0 {
		goto n
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fS = jA - 4
	if fS == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
n:
	if aY == at {
		goto av
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fT = jB + at<<2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18])))
	if base.B2i32(fU == -1)|base.B2i32(aY == fU) == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18]))) = aY
l:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 25837860
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if jC&4 == 0 {
		H = o
		E = d
		I = i
		J = k
		K = p
		L = t
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)+188))
	fV = jD - 4
	jE = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = jE - 1
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if fW != 0 {
		H = o
		E = d
		I = i
		J = k
		K = p
		L = t
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d)+188))
	fX = jF - 4
	if fX == 25542640 {
		H = o
		E = d
		I = i
		J = k
		K = p
		L = t
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, fX)
	a = m.M
	b = m.StepsLeft
	H = o
	E = d
	I = i
	J = k
	K = p
	L = t
	goto h
B:
	if ao <= 1023 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = ao
	fx = 65512
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = V
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = ao + 1
	goto k
ab:
	m.StepsLeft = b - 1
	aq = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	if 7 <= aq {
		goto az
	}
	if aq != 6 {
		goto C
	}
aA:
	cV = aq + e - 6
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if base.B2i32(a8 == 0)|base.B2i32(a8 != cW) != 0 {
		bc = a8
		bd = cW
		goto D
	}
	a9 = cV + 1
	ba = 8408911
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if as == 0 {
		bc = as
		bd = bb
		goto D
	}
	cX = 1
	if as == bb {
		a9 = a9 + cX
		ba = ba + cX
		goto aB
	}
	bc = as
	bd = bb
D:
	if bc-bd != 0 {
		goto C
	}
	at = 1
E:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = cY
	gf = *(*int32)(unsafe.Add(a, uint32(i)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+20))
	m.StepsLeft = b - 1
	V = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, i, d+148, k)
	a = m.M
	b = m.StepsLeft
	gh = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(gh)
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 25837860
	if V == cY {
		goto aC
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if -1 <= au {
		goto aD
	}
aE:
	gl = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(gl)
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = 0
	goto k
C:
	at = 0
	goto E
az:
	cS = aq + e - 7
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != cT) != 0 {
		a6 = a2
		a7 = cT
		goto F
	}
	a3 = cS + 1
	a4 = 8401855
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ar == 0 {
		a6 = ar
		a7 = a5
		goto F
	}
	cU = 1
	if ar == a5 {
		a3 = a3 + cU
		a4 = a4 + cU
		goto aF
	}
	a6 = ar
	a7 = a5
F:
	if a6-a7 != 0 {
		goto aA
	}
	at = 2
	goto E
aC:
	gi = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(gi)
	goto k
aD:
	if au == -1 {
		goto aG
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(V+au<<1))))
	if gk == 0 {
		ao = au
		goto B
	}
	goto aE
aG:
	be = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = be + 2
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(V+be))))
	if gj != 0 {
		be = cZ
		goto aH
	}
	ao = (cZ - 2) >> 1
	goto B
y:
	c6 = 0
	br = c6
	bs = c6
	goto A
ac:
	c0 = e + av - 7
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if base.B2i32(bf == 0)|base.B2i32(bf != c1) != 0 {
		bj = bf
		bk = c1
		goto G
	}
	bg = c0 + 1
	bh = 8401855
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if aw == 0 {
		bj = aw
		bk = bi
		goto G
	}
	c2 = 1
	if aw == bi {
		bg = bg + c2
		bh = bh + c2
		goto aI
	}
	bj = aw
	bk = bi
G:
	if bj-bk != 0 {
		goto ad
	}
	br = -7
	bs = 2
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	m.StepsLeft = b - 1
	m.T0[gK].(func(*base.Module, int32, int32, int32))(m, d+124, i, k)
	a = m.M
	b = m.StepsLeft
	gL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < gL {
		H = o
		E = d
		I = i
		J = k
		K = p
		L = t
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if gM <= 0 {
		H = o
		E = d
		I = i
		J = k
		K = p
		L = t
		goto h
	}
	h = o
	c = d
	f = i
	j = k
	n = 0
	v = p
	w = t
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if eh != 0 {
		goto aK
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bW = *(*int32)(unsafe.Add(a, uint32(gP+n<<2)))
	if 0 <= bW {
		goto aL
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = aF
	x = gR + bW&2147483647
o:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ej != 0 {
		goto aM
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+n<<2)))
	em = gU
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = em
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if gV != 100 {
		goto e
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if gW != 110 {
		goto e
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if gX != 0 {
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(f)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	m.StepsLeft = b - 1
	g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if g0 != 0 {
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < g1 {
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	en = g2 - 1
	if 13 < uint32(en) {
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(en<<2)+uint32(_consts[20])))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eo = g3 + (g4 + g5*5760)
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(eo+340))))
	if 31 < uint32(g6) {
		goto e
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ep
	g7 = *(*int32)(unsafe.Add(a, uint32(f)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+16))
	m.StepsLeft = b - 1
	Y = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, f, c+60, j)
	a = m.M
	b = m.StepsLeft
	g9 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 25837860
	if Y == ep {
		goto aO
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if -1 <= aG {
		goto aP
	}
aQ:
	hd = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(hd)
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	m.StepsLeft = b - 1
	he = Fn8750(m, eo+336, c+172, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 25837860
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if hf&4 == 0 {
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+188))
	es = hg - 4
	hh = *(*int32)(unsafe.Add(a, uint32(es)))
	et = hh - 1
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	if et != 0 {
		goto e
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eu = hi - 4
	if eu == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, eu)
	a = m.M
	b = m.StepsLeft
e:
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	m.StepsLeft = b - 1
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if hl != 2 {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if base.B2i32(bZ == 0)|base.B2i32(bZ != ev) != 0 {
		b3 = bZ
		b4 = ev
		goto I
	}
	b0 = x + 1
	b1 = 8499651
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if aH == 0 {
		b3 = aH
		b4 = b2
		goto I
	}
	ew = 1
	if aH == b2 {
		b0 = b0 + ew
		b1 = b1 + ew
		goto aR
	}
	b3 = aH
	b4 = b2
I:
	if b3-b4 == 0 {
		goto aS
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if base.B2i32(cd == 0)|base.B2i32(cd != e0) != 0 {
		ch = cd
		ci = e0
		goto J
	}
	ce = x + 1
	cf = 8510931
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if aM == 0 {
		ch = aM
		ci = cg
		goto J
	}
	e1 = 1
	if aM == cg {
		ce = ce + e1
		cf = cf + e1
		goto aT
	}
	ch = aM
	ci = cg
J:
	if ch-ci != 0 {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(f)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+44))
	m.StepsLeft = b - 1
	m.T0[ig].(func(*base.Module, int32, int32, int32))(m, c+148, f, j)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < ih {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 14 < uint32(e2) {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if e3 <= 0 {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(e2<<2)+uint32(_consts[23])))
	ag = h
	g = c
	q = f
	Q = j
	e4 = e3
	R = 0
	ij = n
	ik = v
	il = w
	im = ii << 6
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if e5 != 0 {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(g)+152))
	ck = *(*int32)(unsafe.Add(a, uint32(ip+R<<2)))
	if 0 <= ck {
		goto aW
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ai = aN
	O = ir + ck&2147483647
p:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if e7 != 0 {
		goto aX
	}
	it = *(*int32)(unsafe.Add(a, uint32(g)+160))
	iu = *(*int32)(unsafe.Add(a, uint32(it+R<<2)))
	fa = iu
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fa
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if base.B2i32(cm == 0)|base.B2i32(cm != fb) != 0 {
		cq = cm
		cr = fb
		goto K
	}
	cn = O + 1
	co = 8408536
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if aO == 0 {
		cq = aO
		cr = cp
		goto K
	}
	fc = 1
	if aO == cp {
		cn = cn + fc
		co = co + fc
		goto aZ
	}
	cq = aO
	cr = cp
K:
	if cq-cr != 0 {
		goto a0
	}
	ff = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ff
	iv = *(*int32)(unsafe.Add(a, uint32(q)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
	m.StepsLeft = b - 1
	m.T0[iw].(func(*base.Module, int32, int32, int32))(m, g+60, q, Q)
	a = m.M
	b = m.StepsLeft
	ix = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 0 < ix {
		goto L
	}
	iy = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if iy <= 0 {
		goto L
	}
	S = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if fg != 0 {
		goto a3
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(g)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(iB+S<<2)))
	if 0 <= cz {
		goto a4
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ak = aQ
	r = iD + cz&2147483647
q:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if fi != 0 {
		goto a5
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)+72))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+S<<2)))
	fl = iG
a6:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fl
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	m.StepsLeft = b - 1
	iJ = m.T0[iI].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	if iJ != 0 {
		goto i
	}
	F = r + 1
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch iK - 48 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	case 13:
		goto a9
	case 54:
		goto ba
	case 61:
		goto bb
	case 63:
		goto bc
	case 68:
		goto bd
	case 74:
		goto be
	}
b:
	s = -1
f:
	if s < 0 {
		goto i
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aR = i2 + i3*960 + im + i4<<5 + s<<2
	i5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
	if i5 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn1061(m, 68)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto bf
	}
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = fm
	i6 = *(*int32)(unsafe.Add(a, uint32(q)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+16))
	m.StepsLeft = b - 1
	am = m.T0[i7].(func(*base.Module, int32, int32, int32) int32)(m, q, g+236, Q)
	a = m.M
	b = m.StepsLeft
	i8 = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+176)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint32(g)+172)) = 25837860
	if am == fm {
		goto bg
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+236))
	if -1 <= aS {
		goto bh
	}
bi:
	jc = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+176)) = uint16(jc)
	*(*int64)(unsafe.Add(a, uint32(g)+184)) = 0
M:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = am
	jd = 2
	*(*uint16)(unsafe.Add(a, uint32(al)+8)) = uint16(jd)
	fp = 25837860
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = fp
	fq = 0
	m.StepsLeft = b - 1
	Fn8545(m, al, g+172, fq, 1, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25]))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+172)) = fp
	je = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	if je&4 == fq {
		goto r
	}
	jf = *(*int32)(unsafe.Add(a, uint32(g)+188))
	fr = jf - 4
	jg = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = jg - 1
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	if fs != 0 {
		goto r
	}
	jh = *(*int32)(unsafe.Add(a, uint32(g)+188))
	ft = jh - 4
	if ft == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
r:
	ji = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
	if ji != 0 {
		goto i
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 7
i:
	fu = S + 1
	jj = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if fu < jj {
		S = fu
		goto a2
	}
L:
	jk = *(*int32)(unsafe.Add(a, uint32(g)+164))
	cC = jk
bk:
	fv = R + 1
	if fv < cC {
		e4 = cC
		R = fv
		goto aU
	}
	z = ag
	u = g
	A = q
	B = Q
	G = ij
	C = ik
	D = il
g:
	fw = G + 1
	jl = *(*int32)(unsafe.Add(a, uint32(u)+140))
	if fw < jl {
		h = z
		c = u
		f = A
		j = B
		n = fw
		v = C
		w = D
		goto aJ
	}
	H = z
	E = u
	I = A
	J = B
	K = C
	L = D
	goto h
ah:
	d7 = 8488334
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d8 == 0 {
		goto bl
	}
	bR = e + 1
	aE = d7
	bS = 4
	bT = d8
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 0
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if base.B2i32(bS == d9)|(base.B2i32(bT != ea)|base.B2i32(ea == d9)) != 0 {
		ed = aE
		ee = bT
		goto bn
	}
	bU = 1
	eb = aE + bU
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if ec != 0 {
		bR = bR + bU
		aE = eb
		bS = bS - bU
		bT = ec
		goto bm
	}
	ed = eb
	ee = 0
bn:
	ef = ed
	eg = ee
bo:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if eg-gI != 0 {
		goto a
	}
	l = 5
	goto c
aj:
	dX = 8458726
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dY == 0 {
		goto bp
	}
	bN = e + 1
	aD = dX
	bO = 6
	bP = dY
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if base.B2i32(bO == dZ)|(base.B2i32(bP != d0)|base.B2i32(d0 == dZ)) != 0 {
		d3 = aD
		d4 = bP
		goto br
	}
	bQ = 1
	d1 = aD + bQ
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if d2 != 0 {
		bN = bN + bQ
		aD = d1
		bO = bO - bQ
		bP = d2
		goto bq
	}
	d3 = d1
	d4 = 0
br:
	d5 = d3
	d6 = d4
bs:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if d6-gH != 0 {
		goto a
	}
	l = 6
	goto c
ai:
	dD = 8502130
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dE == 0 {
		goto bt
	}
	bF = e + 1
	aB = dD
	bG = 5
	bH = dE
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 0
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if base.B2i32(bG == dF)|(base.B2i32(bH != dG)|base.B2i32(dG == dF)) != 0 {
		dJ = aB
		dK = bH
		goto bv
	}
	bI = 1
	dH = aB + bI
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dI != 0 {
		bF = bF + bI
		aB = dH
		bG = bG - bI
		bH = dI
		goto bu
	}
	dJ = dH
	dK = 0
bv:
	dL = dJ
	dM = dK
bw:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if dM-gF == 0 {
		goto bx
	}
	dN = 8522771
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dO == 0 {
		goto by
	}
	bJ = e + 1
	aC = dN
	bK = 5
	bL = dO
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = 0
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(bK == dP)|(base.B2i32(bL != dQ)|base.B2i32(dQ == dP)) != 0 {
		dT = aC
		dU = bL
		goto bA
	}
	bM = 1
	dR = aC + bM
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dS != 0 {
		bJ = bJ + bM
		aC = dR
		bK = bK - bM
		bL = dS
		goto bz
	}
	dT = dR
	dU = 0
bA:
	dV = dT
	dW = dU
bB:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if dW-gG != 0 {
		goto a
	}
	l = 0
	goto c
ag:
	c9 = 8452592
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if da == 0 {
		goto bC
	}
	bt = e + 1
	ay = c9
	bu = 3
	bv = da
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(bu == db)|(base.B2i32(bv != dc)|base.B2i32(dc == db)) != 0 {
		df = ay
		dg = bv
		goto bE
	}
	bw = 1
	dd = ay + bw
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if de != 0 {
		bt = bt + bw
		ay = dd
		bu = bu - bw
		bv = de
		goto bD
	}
	df = dd
	dg = 0
bE:
	dh = df
	di = dg
bF:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if di-gC == 0 {
		goto bG
	}
	dj = 8484506
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dk == 0 {
		goto bH
	}
	bx = e + 1
	az = dj
	by = 3
	bz = dk
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(by == dl)|(base.B2i32(bz != dm)|base.B2i32(dm == dl)) != 0 {
		dp = az
		dq = bz
		goto bJ
	}
	bA = 1
	dn = az + bA
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if do != 0 {
		bx = bx + bA
		az = dn
		by = by - bA
		bz = do
		goto bI
	}
	dp = dn
	dq = 0
bJ:
	dr = dp
	ds = dq
bK:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if ds-gD == 0 {
		l = 4
		goto c
	}
	dt = 8464644
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if du == 0 {
		goto bL
	}
	bB = e + 1
	aA = dt
	bC = 3
	bD = du
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(bC == dv)|(base.B2i32(bD != dw)|base.B2i32(dw == dv)) != 0 {
		dz = aA
		dA = bD
		goto bN
	}
	bE = 1
	dx = aA + bE
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dy != 0 {
		bB = bB + bE
		aA = dx
		bC = bC - bE
		bD = dy
		goto bM
	}
	dz = dx
	dA = 0
bN:
	dB = dz
	dC = dA
bO:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC-gE != 0 {
		goto a
	}
	l = 7
	goto c
af:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch gn - 100 {
	case 0:
		goto bP
	default:
		goto a
	case 2:
		goto bQ
	case 9:
		goto bR
	case 15:
		goto bS
	case 16:
		goto bT
	case 19:
		goto bU
	}
bV:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gB != 116 {
		goto a
	}
	l = 14
	goto c
bQ:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gz != 114 {
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gA != 105 {
		goto a
	}
	l = 13
	goto c
bW:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gy != 117 {
		goto a
	}
	l = 12
	goto c
bU:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gw != 101 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gx != 100 {
		goto a
	}
	l = 11
	goto c
bT:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	c8 = gu - 104
	if c8 == 0 {
		goto bW
	}
	if c8 != 13 {
		goto a
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gv != 101 {
		goto a
	}
	l = 10
	goto c
bR:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gs != 111 {
		goto a
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gt != 110 {
		goto a
	}
	l = 9
	goto c
bS:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c7 == 97 {
		goto bV
	}
	if c7 != 117 {
		goto a
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gr != 110 {
		goto a
	}
	l = 8
	goto c
bP:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gp != 97 {
		goto a
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gq != 121 {
		goto a
	}
	l = 3
	goto c
bC:
	dh = c9
	di = 0
	goto bF
bG:
	l = 2
	goto c
bH:
	dr = dj
	ds = 0
	goto bK
bL:
	dB = dt
	dC = 0
	goto bO
bt:
	dL = dD
	dM = 0
	goto bw
bx:
	l = 1
	goto c
by:
	dV = dN
	dW = 0
	goto bB
bp:
	d5 = dX
	d6 = 0
	goto bs
bl:
	ef = d7
	eg = 0
	goto bo
aK:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(eh+n<<1))))
	if !(bV < ei) {
		gO = *(*int32)(unsafe.Add(a, uint32(W)+12))
		X = W
		x = gO + bV - ei
		goto o
	}
	gN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = W
	x = gN + bV
	goto o
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	X = aF
	x = gQ + bW
	goto o
aM:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ej+n<<1))))
	ek = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if ek <= bX {
		goto bX
	}
	el = bX
bY:
	em = el | 1610612736
	goto aN
bX:
	gS = *(*int32)(unsafe.Add(a, uint32(X)+28))
	el = gS + (bX - ek)
	goto bY
aO:
	ha = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(ha)
	goto H
N:
	if Z <= 1023 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = Z
	er = 65512
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = Y
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Z + 1
	goto H
aP:
	if aG == -1 {
		goto b1
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(Y+aG<<1))))
	if hc == 0 {
		Z = aG
		goto N
	}
	goto aQ
b1:
	bY = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = bY + 2
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(bY+Y))))
	if hb != 0 {
		bY = eq
		goto b2
	}
	Z = (eq - 2) >> 1
	goto N
bZ:
	er = Z<<5 | 8
	goto b0
aS:
	hm = *(*int32)(unsafe.Add(a, uint32(f)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+44))
	m.StepsLeft = b - 1
	m.T0[hn].(func(*base.Module, int32, int32, int32))(m, c+60, f, j)
	a = m.M
	b = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < ho {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if hp <= 0 {
		z = h
		u = c
		A = f
		B = j
		G = n
		C = v
		D = w
		goto g
	}
	P = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ex != 0 {
		goto b4
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b6 = *(*int32)(unsafe.Add(a, uint32(hs+P<<2)))
	if 0 <= b6 {
		goto b5
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ab = aI
	y = hu + b6&2147483647
s:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ez != 0 {
		goto b6
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+P<<2)))
	eC = hx
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eC
	hy = *(*int32)(unsafe.Add(a, uint32(f)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	m.StepsLeft = b - 1
	hA = m.T0[hz].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto d
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch eD - 45 {
	case 0:
		goto b8
	default:
	case 3:
		goto b9
	case 4:
		goto ca
	case 5:
		goto cb
	}
d:
	eZ = P + 1
	id = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if eZ < id {
		P = eZ
		goto b3
	}
	z = h
	u = c
	A = f
	B = j
	G = n
	C = v
	D = w
	goto g
b4:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(ex+P<<1))))
	if !(b5 < ey) {
		hr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ab = aa
		y = hr + b5 - ey
		goto s
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	y = hq + b5
	goto s
b5:
	ht = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ab = aI
	y = ht + b6
	goto s
b6:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ez+P<<1))))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if eA <= b7 {
		goto cc
	}
	eB = b7
cd:
	eC = eB | 1610612736
	goto b7
cc:
	hv = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	eB = hv + (b7 - eA)
	goto cd
t:
	eR = ca - 1
	if 13 < uint32(eR) {
		goto d
	}
	hX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(eR<<2)+uint32(_consts[26])))
	eS = hX + hY*5760 + hZ*384 + cb<<6
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(eS)+20)))
	if 31 < uint32(h0) {
		goto d
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eT
	h1 = *(*int32)(unsafe.Add(a, uint32(f)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, f, c+148, j)
	a = m.M
	b = m.StepsLeft
	h3 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 25837860
	if ae == eT {
		goto ce
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if -1 <= aL {
		goto cf
	}
cg:
	h7 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(h7)
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	m.StepsLeft = b - 1
	h8 = Fn8750(m, eS+16, c+172, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 25837860
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if h9&4 == 0 {
		goto d
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eW = ia - 4
	ib = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = ib - 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	if eX != 0 {
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eY = ic - 4
	if eY == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	goto d
P:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eK = hH + hI*5760
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+uint32(_consts[27]))))
	if 31 < uint32(hJ) {
		goto d
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eL
	hK = *(*int32)(unsafe.Add(a, uint32(f)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+16))
	m.StepsLeft = b - 1
	ac = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, f, c+148, j)
	a = m.M
	b = m.StepsLeft
	hM = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(hM)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 25837860
	if ac == eL {
		goto ch
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if -1 <= aK {
		goto ci
	}
cj:
	hQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(hQ)
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	m.StepsLeft = b - 1
	hR = Fn8750(m, eK+4560, c+172, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 25837860
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if hS&4 == 0 {
		goto u
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eO = hT - 4
	hU = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = hU - 1
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	if eP != 0 {
		goto u
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eQ = hV - 4
	if eQ == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, eQ)
	a = m.M
	b = m.StepsLeft
u:
	hW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ca = hW
	cb = eJ
	goto t
b9:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if hG != 0 {
		goto d
	}
	eH = 2
	eI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eI != 0 {
		ca = eI
		cb = eH
		goto t
	}
	eJ = eH
	goto P
v:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eG != 0 {
		ca = eG
		cb = aJ
		goto t
	}
	if base.B2i32(eD != 48)|b8 == 0 {
		eJ = aJ
		goto P
	}
	goto d
R:
	aJ = eF
	b8 = 0
	goto v
cb:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if hF != 0 {
		goto d
	}
	eF = 4
	goto R
ca:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if hE != 0 {
		goto d
	}
	eF = 3
	goto R
b8:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch hB - 49 {
	case 0:
	case 1:
		goto ck
	default:
		goto d
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if hD != 0 {
		goto d
	}
	eE = 1
	aJ = eE
	b8 = eE
	goto v
ck:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if hC != 0 {
		goto d
	}
	aJ = 0
	b8 = 1
	goto v
ch:
	hN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(hN)
	goto Q
S:
	if ad <= 1023 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ad
	eN = 65512
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ac
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(eN)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ad + 1
	goto Q
ci:
	if aK == -1 {
		goto cn
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(ac+aK<<1))))
	if hP == 0 {
		ad = aK
		goto S
	}
	goto cj
cn:
	b9 = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = b9 + 2
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(b9+ac))))
	if hO != 0 {
		b9 = eM
		goto co
	}
	ad = (eM - 2) >> 1
	goto S
cl:
	eN = ad<<5 | 8
	goto cm
ce:
	h4 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(h4)
	goto O
T:
	if af <= 1023 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = af
	eV = 65512
cq:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ae
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = af + 1
	goto O
cf:
	if aL == -1 {
		goto cr
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(ae+aL<<1))))
	if h6 == 0 {
		af = aL
		goto T
	}
	goto cg
cr:
	cc = 0
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = cc + 2
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(cc+ae))))
	if h5 != 0 {
		cc = eU
		goto cs
	}
	af = (eU - 2) >> 1
	goto T
cp:
	eV = af<<5 | 8
	goto cq
aV:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(e5+R<<1))))
	if !(cj < e6) {
		io = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		ai = ah
		O = io + cj - e6
		goto p
	}
	in = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = ah
	O = in + cj
	goto p
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ai = aN
	O = iq + ck
	goto p
aX:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(e7+R<<1))))
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if e8 <= cl {
		goto ct
	}
	e9 = cl
cu:
	fa = e9 | 1610612736
	goto aY
ct:
	is = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	e9 = is + (cl - e8)
	goto cu
a0:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(cs == 0)|base.B2i32(cs != fd) != 0 {
		cw = cs
		cx = fd
		goto U
	}
	ct = O + 1
	cu = 8505652
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if aP == 0 {
		cw = aP
		cx = cv
		goto U
	}
	fe = 1
	if aP == cv {
		ct = ct + fe
		cu = cu + fe
		goto cv
	}
	cw = aP
	cx = cv
U:
	if cw-cx != 0 {
		cC = e4
		goto bk
	}
	ff = 1
	goto a1
a3:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(fg+S<<1))))
	if !(cy < fh) {
		iA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		ak = aj
		r = iA + cy - fh
		goto q
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	r = iz + cy
	goto q
a4:
	iC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ak = aQ
	r = iC + cz
	goto q
a5:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(fi+S<<1))))
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if fj <= cA {
		goto cw
	}
	fk = cA
cx:
	fl = fk | 1610612736
	goto a6
cw:
	iE = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	fk = iE + (cA - fj)
	goto cx
a8:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if i1 != 0 {
		goto b
	}
	s = 7
	goto f
a7:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if i0 != 0 {
		goto b
	}
	s = 6
	goto f
a9:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch iX - 48 {
	case 0:
		goto cy
	case 1:
		goto cz
	default:
		goto b
	}
be:
	m.StepsLeft = b - 1
	iW = Fn1015(m, F, 8468815)
	a = m.M
	b = m.StepsLeft
	if iW != 0 {
		goto b
	}
	s = 0
	goto f
bd:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if iT != 119 {
		goto b
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iU != 111 {
		goto b
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if iV != 0 {
		goto b
	}
	s = 2
	goto f
bc:
	m.StepsLeft = b - 1
	iP = Fn1015(m, F, 8461303)
	a = m.M
	b = m.StepsLeft
	if iP == 0 {
		goto cA
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if iQ != 110 {
		goto b
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iR != 101 {
		goto b
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if iS != 0 {
		goto b
	}
	s = 1
	goto f
bb:
	m.StepsLeft = b - 1
	iO = Fn1015(m, F, 8396718)
	a = m.M
	b = m.StepsLeft
	if iO != 0 {
		goto b
	}
	s = 4
	goto f
ba:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if iL != 101 {
		goto b
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iM != 119 {
		goto b
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if iN != 0 {
		goto b
	}
	s = 3
	goto f
cA:
	s = 5
	goto f
cz:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iZ != 0 {
		goto b
	}
	s = 7
	goto f
cy:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iY != 0 {
		goto b
	}
	s = 6
	goto f
bf:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25]))) = 0
	goto bj
bg:
	i9 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+176)) = uint16(i9)
	goto M
V:
	if an <= 1023 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = an
	fo = 65512
cC:
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = am
	*(*uint16)(unsafe.Add(a, uint32(g)+176)) = uint16(fo)
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = an + 1
	goto M
bh:
	if aS == -1 {
		goto cD
	}
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(am+aS<<1))))
	if jb == 0 {
		an = aS
		goto V
	}
	goto bi
cD:
	cB = 0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = cB + 2
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(cB+am))))
	if ja != 0 {
		cB = fn
		goto cE
	}
	an = (fn - 2) >> 1
	goto V
cB:
	fo = an<<5 | 8
	goto cC
ax:
	fx = ao<<5 | 8
	goto ay
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25894788
	cG = 0
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	if fH&1 != 0 {
		aX = cG
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cH = base.I32_extend16_s(fH)
	if cH < 0 {
		goto cF
	}
	aV = cH >> 5
cG:
	fI = 6
	if aV <= fI {
		goto cH
	}
	cI = aV
cI:
	fJ = 6
	fK = cI - fJ
	fL = aV - fK
	if fL < fJ {
		aX = cG
		goto w
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cH&2 != 0 {
		goto cJ
	}
	cJ = ju
cK:
	fM = cJ + fK<<1
	if fM != 25894802 {
		goto cL
	}
cM:
	aX = 1
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25894802
	aY = aX
	goto au
am:
	aT = jp
	goto an
ao:
	cE = fz
	goto ap
aq:
	cF = t
	goto ar
as:
	fE = 1
	fF = cF + cE<<(uint(fE)%32)
	aU = -14
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(fF+aU))))
	js = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+uint32(_consts[29]))))
	if jr != js {
		goto m
	}
	fG = aU + 2
	if uint32(fF+fG) < uint32(fD+fC<<(uint(fE)%32)) {
		aU = fG
		goto cN
	}
	goto at
cF:
	aV = jt
	goto cG
cH:
	cI = fI
	goto cI
cJ:
	cJ = t
	goto cK
cL:
	fN = 1
	fO = cJ + cI<<(uint(fN)%32)
	aW = -12
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(aW+fO))))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+uint32(_consts[30]))))
	if jv != jw {
		aX = cG
		goto w
	}
	fP = aW + 2
	if uint32(fO+fP) < uint32(fM+fL<<(uint(fN)%32)) {
		aW = fP
		goto cO
	}
	goto cM
av:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto l
aw:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto l
}
func Fn10376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j4, c, cD, j5, eU, cE, eV, aY, eW, cF, eX, eY, cG, eZ, aZ int32
	var a0, cH, ar, A, e0, g, q, f, j, r, u, e1, a1, j6, cI, cJ int32
	var j7, cK, s, cL, cM, j8, as, j9, ka, e2, e3, a2, kb, d, at, kc int32
	var e4, kd, e5, ke, kf, kg, a3, e6, e7, e8, cN, e9, au, fa, cO, av int32
	var t, fb, kh, ki, cP, kj, cQ, fc, kk, cR, a4, a5, kl, fd, a6, km int32
	var fe, ff, fg, O, cS, cT, fh, kn, fi, ko, a7, kp, a8, fj, fk, kq int32
	var kr, fl, fm, P, ks, fn, fo, kt, ku, kv, aw, a9, kw, ba, kx, cU int32
	var ky, cV, fp, kz, cW, bb, bc, kA, fq, bd, kB, fr, fs, ft, Q, cX int32
	var cY, fu, kC, fv, kD, be, kE, bf, fw, fx, kF, kG, fy, fz, R, kH int32
	var fA, fB, kI, kJ, ax, ay, kK, cZ, kL, c0, kM, c1, fC, kN, c2, bg int32
	var bh, kO, fD, bi, kP, fE, fF, fG, S, c3, c4, fH, kQ, fI, kR, bj int32
	var kS, bk, fJ, fK, kT, kU, fL, fM, T, kV, fN, fO, kW, kX, az, aA int32
	var kY, c5, kZ, c6, k0, c7, fP, k1, c8, bl, bm, k2, fQ, bn, k3, fR int32
	var fS, fT, U, c9, da, fU, k4, fV, k5, bo, k6, bp, fW, fX, k7, k8 int32
	var fY, fZ, V, k9, f0, f1, la, lb, aB, aC, lc, db, ld, dc, le, dd int32
	var f2, lf, de, bq, br, lg, f3, bs, lh, f4, f5, f6, W, df, dg, f7 int32
	var li, f8, lj, bt, lk, bu, f9, ga, ll, lm, gb, gc, X, ln, gd, ge int32
	var lo, lp, aD, aE, lq, gf, dh, lr, di, ls, dj, gg, lt, dk, bv, bw int32
	var lu, gh, bx, lv, gi, gj, gk, Y, dl, dm, gl, lw, gm, lx, by, ly int32
	var bz, gn, gp, lz, lA, gq, gr, Z, lB, gs, gt, lC, lD, aF, aG, lE int32
	var dn, lF, do, lG, dp, gu, lH, dq, bA, bB, lI, gv, bC, lJ, gw, gx int32
	var gy, aa, dr, ds, gz, lK, gA, lL, bD, lM, bE, gB, gC, lN, lO, gD int32
	var gE, ab, lP, gF, gG, lQ, lR, aH, aI, lS, dt, lT, du, lU, dv, gH int32
	var lV, dw, bF, bG, lW, gI, bH, lX, gJ, gK, gL, ac, dx, dy, gM, lY int32
	var gN, lZ, bI, l4, bJ, gO, gP, l5, l6, gQ, gR, ad, l7, gS, gT, l8 int32
	var l9, aJ, aK, ma, dz, mb, dA, mc, dB, gU, md, dC, bK, bL, me, gV int32
	var bM, mf, gW, gX, gY, ae, dD, dE, gZ, mg, g0, mh, bN, mi, bO, g1 int32
	var g2, mj, mk, g3, g4, af, ml, g5, g6, mm, mn, aL, aM, mo, dF, mp int32
	var dG, mq, dH, g7, mr, dI, bP, bQ, ms, g8, bR, mt, g9, ha, hb, ag int32
	var dJ, dK, hc, mu, hd, mv, bS, mw, bT, he, hf, mx, my, hg, hh, ah int32
	var mz, hi, hj, mA, mB, ai, mC, mD, mE, dL, mF, dM, hk, mG, dN, bU int32
	var bV, mH, hl, bW, mI, hm, hn, ho, aj, dO, dP, hp, mJ, hq, mK, bX int32
	var mL, bY, hr, hs, mM, mN, ht, hu, aN, mO, mP, hv, mQ, hw, hx, mR int32
	var aO, v, hy, mS, dQ, mT, dR, mU, dS, hz, mV, dT, bZ, b0, mW, hA int32
	var b1, mX, hB, hC, hD, ak, dU, dV, hE, mY, hF, mZ, b2, m0, b3, hG int32
	var hH, m1, m2, hI, hJ, aP, m3, hK, hL, hM, m4, m5, hN, hO, aQ, m6 int32
	var m7, m8, m9, dW, na, dX, hP, nb, dY, b4, b5, nc, hQ, b6, nd, hR int32
	var hS, hT, al, dZ, d0, hU, ne, hV, nf, b7, ng, b8, hW, hX, nh, ni int32
	var hY, hZ, aR, nj, nk, h0, nl, h1, h2, nm, w, aS, nn, h3, h4, b9 int32
	var d1, h5, d2, no, np, nq, d3, nr, ca, cb, h6, ns, cc, h7, h8, d4 int32
	var nt, cd, ce, h9, cf, ia, nu, ib, ic, id, d5, nv, nw, ie, nx, ig int32
	var ny, ih, ii, k, h, x, nz, nA, nB, ij, ik, cg, d6, il, d7, nC int32
	var nD, nE, d8, nF, ch, ci, im, nG, cj, in, io, d9, nH, ck, cl, ip int32
	var cm, iq, nI, ir, is, it, ea, nJ, nK, iu, nL, iv, nM, iw, ix, y int32
	var nN, iy, iz, eb, iA, nO, nP, cn, nQ, co, ec, ed, iB, iC, nR, nS int32
	var iD, nT, ee, nU, iE, iF, ef, iG, nV, iH, iI, iJ, nW, iK, iL, iM int32
	var iN, iO, l, n, o, nX, iP, iQ, nY, iR, nZ, iS, n0, eg, e, eh int32
	var n1, n2, iT, iU, iV, iW, n3, aT, n4, cp, ei, iX, iY, n5, n6, n7 int32
	var iZ, n8, ej, i0, ek, el, em, en, eo, ep, eq, i1, am, B, C, D int32
	var E, F, G, H, i2, er, I, J, es, an, aU, aV, cq, i3, n9, oa int32
	var ob, cr, oc, i4, i5, i6, i7, et, eu, i8, cs, i9, od, aW, ev, ew int32
	var oe, ex, of, ja, og, ey, jb, ez, eA, eB, oh, oi, jc, jd, eC, ao int32
	var je, oj, ok, ol, eD, om, on, oo, op, oq, K, or, ct, os, ot, ap int32
	var p, ou, eE, jf, jg, jh, L, ji, jj, jk, eF, jl, jm, jn, eG, jo int32
	var cu, cv, jp, ov, eH, jq, eI, cw, jr, js, jt, ow, ox, ju, oy, eJ int32
	var oz, oA, oB, jv, oC, cx, oD, z, jw, jx, jy, cy, aX, oE, jz, oF int32
	var jA, oG, oH, eK, oI, oJ, oK, jB, oL, jC, oM, jD, cz, oN, jE, oO int32
	var jF, oP, jG, oQ, oR, jH, oS, jI, oT, jJ, oU, jK, cA int32
	var N, eL, eM, oV, oW, cB, cC, eN, jL, oX, eO, jM, oY, jN, eP, jO int64
	var oZ, jP, jQ, jR, jS, jT, jU, jV, jW, eQ, jX, jY, jZ, j0, j1, j2 int64
	var aq, eR, eS, eT, j3, o0, o1, o2 int64
	var o3 float64
	_, _, _, _ = mR, nm, nt, nH
	i = 0
	j4 = m.G0
	c = j4 - 256
	m.G0 = c
	cD = 1
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j5 != cD {
		cE = cD
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if eU&64 != 0 {
		cE = cD
		goto I
	}
	cE = int32(uint32(eU&128) >> 7)
I:
	if cE != 0 {
		goto ag
	}
	eV = 1
ah:
	if eV == 0 {
		cA = i
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25882208
	eW = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+208)) = uint16(eW)
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = N
	*(*uint16)(unsafe.Add(a, uint32(c)+248)) = uint16(eW)
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(cF)
	eX = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eX
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eX
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = N
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eY <= aY {
		goto ai
	}
	eZ = c + 8
	aZ = l0 + 12
	a0 = l0 + 76
	cH = -1
	ar = aY
	A = cH
	e0 = eY
	g = cH
	q = cH
	f = i
	j = i
	r = i
	u = i
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	j6 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(a1)+4)))
	if cI < e1 {
		goto ak
	}
	cJ = cI >> 5
al:
	if uint32(ar) < uint32(cJ) {
		goto am
	}
	e3 = e1
	a2 = 65535
an:
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a2)>>4)&4094+e3<<1)+uint32(_consts[31]))))
	d = a2
	at = a2&31 + kb<<2
f:
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[31]))))
	if kc&31 == 9 {
		goto ao
	}
ap:
	av = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if t == av {
		ai = av
		goto l
	}
	fb = 0
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if 32 <= uint32(kh) {
		goto aq
	}
	aw = t
	a9 = fb
ar:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+68)))
	if uint32(kw) < 32 {
		ax = a9
		goto J
	}
	ba = aw - -64
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cU = 0
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = ky - cV
	kz = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	cW = int32(*(*int16)(unsafe.Add(a, uint32(ba)+4)))
	if cW < cU {
		goto as
	}
	bb = cW >> 5
at:
	if fp < bb {
		goto au
	}
	bc = bb
av:
	if bc <= 0 {
		R = cU
		goto m
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if cW&2 != 0 {
		goto aw
	}
	fq = kA
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	kB = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	fs = base.I32_extend16_s(fr)
	if fs < 0 {
		goto ay
	}
	ft = fs >> 5
az:
	Q = cU
	cX = fq
	cY = cV << 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = 65535
	if uint32(Q+cV) < uint32(ft) {
		goto aB
	}
	be = fu
aC:
	if uint32(Q) < uint32(bb) {
		goto aD
	}
	bf = fu
aE:
	fw = 0
	if base.B2i32(kx == fw)|base.B2i32(be == bf) == fw {
		goto aF
	}
	if be != bf {
		R = Q
		goto m
	}
aG:
	fy = 2
	fz = Q + 1
	if bc != fz {
		Q = fz
		cX = cX + fy
		cY = cY + fy
		goto aA
	}
	R = bc
m:
	kH = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	fA = int32(*(*int16)(unsafe.Add(a, uint32(aw)+68)))
	if fA < 0 {
		goto aH
	}
	fB = fA >> 5
aI:
	if R == fB {
		goto aJ
	}
	if a9 != 0 {
		ax = 1
		goto J
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = base.B2i32(R == kI-kJ)
J:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+132)))
	if uint32(kK) < 32 {
		az = ax
		goto K
	}
	cZ = ay + 128
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c0 = 0
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fC = kM - c1
	kN = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(cZ)+4)))
	if c2 < c0 {
		goto aK
	}
	bg = c2 >> 5
aL:
	if fC < bg {
		goto aM
	}
	bh = bg
aN:
	if bh <= 0 {
		T = c0
		goto n
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if c2&2 != 0 {
		goto aO
	}
	fD = kO
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	kP = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+4)))
	fF = base.I32_extend16_s(fE)
	if fF < 0 {
		goto aQ
	}
	fG = fF >> 5
aR:
	S = c0
	c3 = fD
	c4 = c1 << 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = 65535
	if uint32(S+c1) < uint32(fG) {
		goto aT
	}
	bj = fH
aU:
	if uint32(S) < uint32(bg) {
		goto aV
	}
	bk = fH
aW:
	fJ = 0
	if base.B2i32(kL == fJ)|base.B2i32(bj == bk) == fJ {
		goto aX
	}
	if bj != bk {
		T = S
		goto n
	}
aY:
	fL = 2
	fM = S + 1
	if bh != fM {
		S = fM
		c3 = c3 + fL
		c4 = c4 + fL
		goto aS
	}
	T = bh
n:
	kV = *(*int32)(unsafe.Add(a, uint32(ay)+136))
	fN = int32(*(*int16)(unsafe.Add(a, uint32(ay)+132)))
	if fN < 0 {
		goto aZ
	}
	fO = fN >> 5
a0:
	if T == fO {
		goto a1
	}
	if ax != 0 {
		az = 1
		goto K
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = base.B2i32(T == kW-kX)
K:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+196)))
	if uint32(kY) < 32 {
		aB = az
		goto L
	}
	c5 = aA + 192
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c6 = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fP = k0 - c7
	k1 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	c8 = int32(*(*int16)(unsafe.Add(a, uint32(c5)+4)))
	if c8 < c6 {
		goto a2
	}
	bl = c8 >> 5
a3:
	if fP < bl {
		goto a4
	}
	bm = bl
a5:
	if bm <= 0 {
		V = c6
		goto o
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	if c8&2 != 0 {
		goto a6
	}
	fQ = k2
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+4)))
	fS = base.I32_extend16_s(fR)
	if fS < 0 {
		goto a8
	}
	fT = fS >> 5
a9:
	U = c6
	c9 = fQ
	da = c7 << 1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 65535
	if uint32(U+c7) < uint32(fT) {
		goto bb
	}
	bo = fU
bc:
	if uint32(U) < uint32(bl) {
		goto bd
	}
	bp = fU
be:
	fW = 0
	if base.B2i32(kZ == fW)|base.B2i32(bo == bp) == fW {
		goto bf
	}
	if bo != bp {
		V = U
		goto o
	}
bg:
	fY = 2
	fZ = U + 1
	if bm != fZ {
		U = fZ
		c9 = c9 + fY
		da = da + fY
		goto ba
	}
	V = bm
o:
	k9 = *(*int32)(unsafe.Add(a, uint32(aA)+200))
	f0 = int32(*(*int16)(unsafe.Add(a, uint32(aA)+196)))
	if f0 < 0 {
		goto bh
	}
	f1 = f0 >> 5
bi:
	if V == f1 {
		goto bj
	}
	if az != 0 {
		aB = 1
		goto L
	}
	la = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = base.B2i32(V == la-lb)
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+260)))
	if uint32(lc) < 32 {
		aD = aB
		goto M
	}
	db = aC + 256
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dc = 0
	le = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f2 = le - dd
	lf = *(*int32)(unsafe.Add(a, uint32(db)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(db)+4)))
	if de < dc {
		goto bk
	}
	bq = de >> 5
bl:
	if f2 < bq {
		goto bm
	}
	br = bq
bn:
	if br <= 0 {
		X = dc
		goto p
	}
	lg = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if de&2 != 0 {
		goto bo
	}
	f3 = lg
bp:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	lh = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+4)))
	f5 = base.I32_extend16_s(f4)
	if f5 < 0 {
		goto bq
	}
	f6 = f5 >> 5
br:
	W = dc
	df = f3
	dg = dd << 1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = 65535
	if uint32(W+dd) < uint32(f6) {
		goto bt
	}
	bt = f7
bu:
	if uint32(W) < uint32(bq) {
		goto bv
	}
	bu = f7
bw:
	f9 = 0
	if base.B2i32(ld == f9)|base.B2i32(bt == bu) == f9 {
		goto bx
	}
	if bt != bu {
		X = W
		goto p
	}
by:
	gb = 2
	gc = W + 1
	if br != gc {
		W = gc
		df = df + gb
		dg = dg + gb
		goto bs
	}
	X = br
p:
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+264))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(aC)+260)))
	if gd < 0 {
		goto bz
	}
	ge = gd >> 5
bA:
	if X == ge {
		goto bB
	}
	if aB != 0 {
		aD = 1
		goto M
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = base.B2i32(X == lo-lp)
M:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+324)))
	if uint32(lq) < 32 {
		aF = aD
		goto N
	}
	gf = 5
	dh = aE + 320
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	di = 0
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gg = ls - dj
	lt = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(dh)+4)))
	if dk < di {
		goto bC
	}
	bv = dk >> (uint(gf) % 32)
bD:
	if gg < bv {
		goto bE
	}
	bw = bv
bF:
	if bw <= 0 {
		Z = di
		goto q
	}
	lu = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if dk&2 != 0 {
		goto bG
	}
	gh = lu
bH:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	lv = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+4)))
	gj = base.I32_extend16_s(gi)
	if gj < 0 {
		goto bI
	}
	gk = gj >> 5
bJ:
	Y = di
	dl = gh
	dm = dj << 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = 65535
	if uint32(Y+dj) < uint32(gk) {
		goto bL
	}
	by = gl
bM:
	if uint32(Y) < uint32(bv) {
		goto bN
	}
	bz = gl
bO:
	gn = 0
	if base.B2i32(lr == gn)|base.B2i32(by == bz) == gn {
		goto bP
	}
	if by != bz {
		Z = Y
		goto q
	}
bQ:
	gq = 2
	gr = Y + 1
	if bw != gr {
		Y = gr
		dl = dl + gq
		dm = dm + gq
		goto bK
	}
	Z = bw
q:
	lB = *(*int32)(unsafe.Add(a, uint32(aE)+328))
	gs = int32(*(*int16)(unsafe.Add(a, uint32(aE)+324)))
	if gs < 0 {
		goto bR
	}
	gt = gs >> 5
bS:
	if Z == gt {
		l = gf
		n = Z
		o = aD
		goto a
	}
	if aD != 0 {
		aF = 1
		goto N
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = base.B2i32(Z == lC-lD)
N:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+388)))
	if uint32(lE) < 32 {
		aH = aF
		goto O
	}
	dn = aG + 384
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	do = 0
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gu = lG - dp
	lH = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	dq = int32(*(*int16)(unsafe.Add(a, uint32(dn)+4)))
	if dq < do {
		goto bT
	}
	bA = dq >> 5
bU:
	if gu < bA {
		goto bV
	}
	bB = bA
bW:
	if bB <= 0 {
		ab = do
		goto r
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	if dq&2 != 0 {
		goto bX
	}
	gv = lI
bY:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
	gx = base.I32_extend16_s(gw)
	if gx < 0 {
		goto bZ
	}
	gy = gx >> 5
b0:
	aa = do
	dr = gv
	ds = dp << 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = 65535
	if uint32(aa+dp) < uint32(gy) {
		goto b2
	}
	bD = gz
b3:
	if uint32(aa) < uint32(bA) {
		goto b4
	}
	bE = gz
b5:
	gB = 0
	if base.B2i32(lF == gB)|base.B2i32(bD == bE) == gB {
		goto b6
	}
	if bD != bE {
		ab = aa
		goto r
	}
b7:
	gD = 2
	gE = aa + 1
	if bB != gE {
		aa = gE
		dr = dr + gD
		ds = ds + gD
		goto b1
	}
	ab = bB
r:
	lP = *(*int32)(unsafe.Add(a, uint32(aG)+392))
	gF = int32(*(*int16)(unsafe.Add(a, uint32(aG)+388)))
	if gF < 0 {
		goto b8
	}
	gG = gF >> 5
b9:
	if ab == gG {
		goto ca
	}
	if aF != 0 {
		aH = 1
		goto O
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = base.B2i32(ab == lQ-lR)
O:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+452)))
	if uint32(lS) < 32 {
		aJ = aH
		goto P
	}
	dt = aI + 448
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	du = 0
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gH = lU - dv
	lV = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	dw = int32(*(*int16)(unsafe.Add(a, uint32(dt)+4)))
	if dw < du {
		goto cb
	}
	bF = dw >> 5
cc:
	if gH < bF {
		goto cd
	}
	bG = bF
ce:
	if bG <= 0 {
		ad = du
		goto s
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	if dw&2 != 0 {
		goto cf
	}
	gI = lW
cg:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	lX = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(bH)+4)))
	gK = base.I32_extend16_s(gJ)
	if gK < 0 {
		goto ch
	}
	gL = gK >> 5
ci:
	ac = du
	dx = gI
	dy = dv << 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = 65535
	if uint32(ac+dv) < uint32(gL) {
		goto ck
	}
	bI = gM
cl:
	if uint32(ac) < uint32(bF) {
		goto cm
	}
	bJ = gM
cn:
	gO = 0
	if base.B2i32(lT == gO)|base.B2i32(bI == bJ) == gO {
		goto co
	}
	if bI != bJ {
		ad = ac
		goto s
	}
cp:
	gQ = 2
	gR = ac + 1
	if bG != gR {
		ac = gR
		dx = dx + gQ
		dy = dy + gQ
		goto cj
	}
	ad = bG
s:
	l7 = *(*int32)(unsafe.Add(a, uint32(aI)+456))
	gS = int32(*(*int16)(unsafe.Add(a, uint32(aI)+452)))
	if gS < 0 {
		goto cq
	}
	gT = gS >> 5
cr:
	if ad == gT {
		goto cs
	}
	if aH != 0 {
		aJ = 1
		goto P
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = base.B2i32(ad == l8-l9)
P:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+516)))
	if uint32(ma) < 32 {
		aL = aJ
		goto Q
	}
	dz = aK + 512
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dA = 0
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gU = mc - dB
	md = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	dC = int32(*(*int16)(unsafe.Add(a, uint32(dz)+4)))
	if dC < dA {
		goto ct
	}
	bK = dC >> 5
cu:
	if gU < bK {
		goto cv
	}
	bL = bK
cw:
	if bL <= 0 {
		af = dA
		goto t
	}
	me = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if dC&2 != 0 {
		goto cx
	}
	gV = me
cy:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	mf = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+4)))
	gX = base.I32_extend16_s(gW)
	if gX < 0 {
		goto cz
	}
	gY = gX >> 5
cA:
	ae = dA
	dD = gV
	dE = dB << 1
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = 65535
	if uint32(ae+dB) < uint32(gY) {
		goto cC
	}
	bN = gZ
cD:
	if uint32(ae) < uint32(bK) {
		goto cE
	}
	bO = gZ
cF:
	g1 = 0
	if base.B2i32(mb == g1)|base.B2i32(bN == bO) == g1 {
		goto cG
	}
	if bN != bO {
		af = ae
		goto t
	}
cH:
	g3 = 2
	g4 = ae + 1
	if bL != g4 {
		ae = g4
		dD = dD + g3
		dE = dE + g3
		goto cB
	}
	af = bL
t:
	ml = *(*int32)(unsafe.Add(a, uint32(aK)+520))
	g5 = int32(*(*int16)(unsafe.Add(a, uint32(aK)+516)))
	if g5 < 0 {
		goto cI
	}
	g6 = g5 >> 5
cJ:
	if af == g6 {
		goto cK
	}
	if aJ != 0 {
		aL = 1
		goto Q
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = base.B2i32(af == mm-mn)
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+580)))
	if uint32(mo) < 32 {
		ai = aL
		goto l
	}
	dF = aM + 576
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dG = 0
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g7 = mq - dH
	mr = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dI = int32(*(*int16)(unsafe.Add(a, uint32(dF)+4)))
	if dI < dG {
		goto cL
	}
	bP = dI >> 5
cM:
	if g7 < bP {
		goto cN
	}
	bQ = bP
cO:
	if bQ <= 0 {
		ah = dG
		goto u
	}
	ms = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	if dI&2 != 0 {
		goto cP
	}
	g8 = ms
cQ:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	mt = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+4)))
	ha = base.I32_extend16_s(g9)
	if ha < 0 {
		goto cR
	}
	hb = ha >> 5
cS:
	ag = dG
	dJ = g8
	dK = dH << 1
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = 65535
	if uint32(ag+dH) < uint32(hb) {
		goto cU
	}
	bS = hc
cV:
	if uint32(ag) < uint32(bP) {
		goto cW
	}
	bT = hc
cX:
	he = 0
	if base.B2i32(mp == he)|base.B2i32(bS == bT) == he {
		goto cY
	}
	if bS != bT {
		ah = ag
		goto u
	}
cZ:
	hg = 2
	hh = ag + 1
	if bQ != hh {
		ag = hh
		dJ = dJ + hg
		dK = dK + hg
		goto cT
	}
	ah = bQ
u:
	mz = *(*int32)(unsafe.Add(a, uint32(aM)+584))
	hi = int32(*(*int16)(unsafe.Add(a, uint32(aM)+580)))
	if hi < 0 {
		goto c0
	}
	hj = hi >> 5
c1:
	if ah == hj {
		goto c2
	}
	if aL != 0 {
		ai = 1
		goto l
	}
	mA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = base.B2i32(ah == mA-mB)
l:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if mC&1 == 0 {
		aO = ai
		v = av
		goto v
	}
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if uint32(mD) < 32 {
		aO = ai
		v = av
		goto v
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dL = 0
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hk = mF - dM
	mG = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(a0)+4)))
	if dN < dL {
		goto c3
	}
	bU = dN >> 5
c4:
	if hk < bU {
		goto c5
	}
	bV = bU
c6:
	if bV <= 0 {
		aN = dL
		goto w
	}
	mH = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if dN&2 != 0 {
		goto c7
	}
	hl = mH
c8:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	mI = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+4)))
	hn = base.I32_extend16_s(hm)
	if hn < 0 {
		goto c9
	}
	ho = hn >> 5
da:
	aj = dL
	dO = hl
	dP = dM << 1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = 65535
	if uint32(aj+dM) < uint32(ho) {
		goto dc
	}
	bX = hp
dd:
	if uint32(aj) < uint32(bU) {
		goto de
	}
	bY = hp
df:
	hr = 0
	if base.B2i32(mE == hr)|base.B2i32(bX == bY) == hr {
		goto dg
	}
	if bX != bY {
		aN = aj
		goto w
	}
dh:
	ht = 2
	hu = aj + 1
	if bV != hu {
		aj = hu
		dO = dO + ht
		dP = dP + ht
		goto db
	}
	aN = bV
w:
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hv = ai | base.B2i32(aN == mO-mP)
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if hw < 0 {
		goto di
	}
	hx = hw >> 5
dj:
	if aN != hx {
		aO = hv
		v = av
		goto v
	}
	m.StepsLeft = b - 1
	mR = Fn8750(m, c - -64, a0, 0)
	a = m.M
	b = m.StepsLeft
	aO = hv
	v = 1
v:
	hy = 0
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if mS&1 == hy {
		goto dk
	}
	hN = hy
	hO = 0
	aQ = aO
dl:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if m6|hN != 0 {
		w = aQ
		goto g
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if m7&1 == 0 {
		w = aQ
		goto g
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(m8) < 32 {
		w = aQ
		goto g
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dW = 0
	na = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hP = na - dX
	nb = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(aZ)+4)))
	if dY < dW {
		goto dm
	}
	b4 = dY >> 5
dn:
	if hP < b4 {
		goto do
	}
	b5 = b4
dp:
	if b5 <= 0 {
		aR = dW
		goto x
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if dY&2 != 0 {
		goto dq
	}
	hQ = nc
dr:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	nd = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+4)))
	hS = base.I32_extend16_s(hR)
	if hS < 0 {
		goto ds
	}
	hT = hS >> 5
dt:
	al = dW
	dZ = hQ
	d0 = dX << 1
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = 65535
	if uint32(al+dX) < uint32(hT) {
		goto dv
	}
	b7 = hU
dw:
	if uint32(al) < uint32(b4) {
		goto dx
	}
	b8 = hU
dy:
	hW = 0
	if base.B2i32(m9 == hW)|base.B2i32(b7 == b8) == hW {
		goto dz
	}
	if b7 != b8 {
		aR = al
		goto x
	}
dA:
	hY = 2
	hZ = al + 1
	if b5 != hZ {
		al = hZ
		dZ = dZ + hY
		d0 = d0 + hY
		goto du
	}
	aR = b5
x:
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h0 = aQ | base.B2i32(aR == nj-nk)
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if h1 < 0 {
		goto dB
	}
	h2 = h1 >> 5
dC:
	if aR != h2 {
		w = h0
		goto g
	}
	m.StepsLeft = b - 1
	nm = Fn8750(m, c+128, aZ, 0)
	a = m.M
	b = m.StepsLeft
	k = 1
	h = h0
	x = v
b:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if nz != 0 {
		y = k
		goto c
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if nA&1 == 0 {
		y = k
		goto c
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if nB&1 == 0 {
		y = k
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+24))
	if ik == 0 {
		goto dD
	}
	d7 = ik
dE:
	nC = *(*int32)(unsafe.Add(a, uint32(d7)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+8))
	m.StepsLeft = b - 1
	nE = m.T0[nD].(func(*base.Module, int32, int32) int32)(m, d7, d)
	a = m.M
	b = m.StepsLeft
	iq = nE
dF:
	if iq == 0 {
		y = k
		goto c
	}
	if uint32(d) <= 65535 {
		goto dG
	}
	if 1114111 < uint32(d) {
		ea = 2
		goto dH
	}
	nI = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(nI)
	ir = 66
	is = d&1023 | -9216
	it = eZ
dI:
	*(*uint16)(unsafe.Add(a, uint32(it))) = uint16(is)
	ea = ir
dH:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if nJ&4 == 0 {
		goto y
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	iu = nK - 4
	nL = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = nL - 1
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	if iv != 0 {
		goto y
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	iw = nM - 4
	if iw == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(ea)
	ix = int32(uint32(ea)>>4) & 6
	if ix != 0 {
		goto dJ
	}
dK:
	y = 1
c:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	iy = y ^ 1
	if x != 0 {
		goto dL
	}
	iz = iy
dM:
	if iz&1 != 0 {
		am = h
		B = A
		C = g
		D = q
		E = f
		F = j
		G = r
		H = u
		goto d
	}
	if y&base.B2i32(j == 2) != 0 {
		goto dN
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if eb == 1 {
		goto dO
	}
	co = 1
	ec = base.B2i32(f != co) | base.B2i32(j != co)
	ed = base.B2i32(g != co) | base.B2i32(q != co)
R:
	if ec|(x^1) != 0 {
		goto dP
	}
	iB = 0
dQ:
	if iB == 0 {
		goto dR
	}
	iE = 0
	if base.B2i32(eb == iE)|f|base.B2i32(j != 1) == iE {
		goto dS
	}
	if x != 0 {
		goto dT
	}
	iF = j
dU:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto dV
	}
	iG = r
dW:
	if y != 0 {
		goto dX
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iK = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if iK < 0 {
		goto dY
	}
	iL = iK >> 5
dZ:
	iM = ef + iL
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iM
	iN = iM
	iO = 2
d0:
	ej = iN
	i0 = h
	ek = r
	el = f
	em = iF
	en = iO
	eo = iG
	ep = u
	eq = 0
d1:
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ej < i1 {
		ar = ej
		A = ek
		e0 = i1
		g = el
		q = em
		f = eq
		j = en
		r = eo
		u = ep
		goto aj
	}
	am = i0
	B = ek
	C = el
	D = em
	E = eq
	F = en
	G = eo
	H = ep
d:
	if base.B2i32(F == 2)|E == 0 {
		goto d2
	}
	er = B
	I = C
	J = am
	es = G
	an = E
	aU = D
	aV = F
	cq = H
S:
	i3 = 1
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n9 == i3 {
		goto d3
	}
	i6 = 1
	if base.B2i32(I == i6)&base.B2i32(aU == i6) == 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = er
	if an == -1 {
		ao = J
		goto h
	}
	et = J
	eu = an ^ -1
d5:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cs != 0 {
		goto d6
	}
	aW = i8
d7:
	if 0 <= aW {
		ao = et
		goto h
	}
	ev = 0
	ew = ev - aW
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if oe == 1 {
		goto d8
	}
	oW = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = int64(uint64(oW) >> (uint(base.I64_extend_i32_u(ew<<2)) % 64))
	eC = cs
T:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = eC + aW
	m.StepsLeft = b - 1
	Fn9517(m, c+192)
	a = m.M
	b = m.StepsLeft
	ao = et
h:
	je = 1
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if oj != je {
		goto d9
	}
	if ao != 0 {
		eD = je
		goto U
	}
ea:
	ok = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = base.B2i32(ok == ol)
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aY
	om = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	jD = om
	cz = eD
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	if jD&4 == 0 {
		goto z
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jE = oN - 4
	oO = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = oO - 1
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF
	if jF != 0 {
		goto z
	}
	oP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jG = oP - 4
	if jG == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, jG)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if oQ&4 == 0 {
		goto A
	}
	oR = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jH = oR - 4
	oS = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = oS - 1
	*(*int32)(unsafe.Add(a, uint32(jH))) = jI
	if jI != 0 {
		goto A
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jJ = oT - 4
	if jJ == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, jJ)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25882208
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if oU != 1 {
		cA = cz
		goto k
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if jK == 25542640 {
		cA = cz
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, jK)
	a = m.M
	b = m.StepsLeft
	cA = cz
k:
	m.G0 = c + 256
	m.StepsLeft = b
	return cA & 1
ag:
	eV = l3
	goto ah
ai:
	cG = -1
	am = i
	B = cG
	C = cG
	D = cG
	E = i
	F = i
	G = i
	H = i
	goto d
V:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if nY == 1 {
		goto ec
	}
ed:
	e = c + 192
	eh = base.I32_extend8_s(iP)
	if eh == 0 {
		goto ee
	}
	iT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < iT {
		goto ef
	}
	iU = 0
eg:
	iV = 1
	iW = iU + iV
	m.StepsLeft = b - 1
	Fn9537(m, e, iW)
	a = m.M
	b = m.StepsLeft
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if n3 == iV {
		goto eh
	}
	oV = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_extend_i32_s(eh) | oV&-16
ei:
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n6 + iW
W:
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	iZ = 1
	n8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = n8
	i0 = iQ
	ek = A
	el = g
	em = q
	en = j
	eo = r
	ep = u + (n7^-1)&iZ
	eq = f + iZ
	goto d1
a:
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nX + n
	iP = l
	iQ = o
	goto V
dk:
	dQ = c + 128
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	dR = 0
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hz = mU - dS
	mV = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(dQ)+4)))
	if dT < dR {
		goto ej
	}
	bZ = dT >> 5
ek:
	if hz < bZ {
		goto el
	}
	b0 = bZ
em:
	if b0 <= 0 {
		aP = dR
		goto B
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	if dT&2 != 0 {
		goto en
	}
	hA = mW
eo:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	mX = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+4)))
	hC = base.I32_extend16_s(hB)
	if hC < 0 {
		goto ep
	}
	hD = hC >> 5
eq:
	ak = dR
	dU = hA
	dV = dS << 1
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = 65535
	if uint32(ak+dS) < uint32(hD) {
		goto es
	}
	b2 = hE
et:
	if uint32(ak) < uint32(bZ) {
		goto eu
	}
	b3 = hE
ev:
	hG = 0
	if base.B2i32(mT == hG)|base.B2i32(b2 == b3) == hG {
		goto ew
	}
	if b2 != b3 {
		aP = ak
		goto B
	}
ex:
	hI = 2
	hJ = ak + 1
	if b0 != hJ {
		ak = hJ
		dU = dU + hI
		dV = dV + hI
		goto er
	}
	aP = b0
B:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	hL = base.I32_extend16_s(hK)
	if hL < 0 {
		goto ey
	}
	hM = hL >> 5
ez:
	m4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hN = base.B2i32(hK&1 == 0)
	hO = base.B2i32(aP == hM)
	aQ = aO | base.B2i32(aP == m4-m5)
	goto dl
eA:
	iP = cO
	iQ = 0
	goto V
ak:
	cJ = j6
	goto al
am:
	j7 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if cI&2 != 0 {
		goto eB
	}
	cK = j7
eC:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(cK+ar<<1))))
	if s&64512 != 55296 {
		goto X
	}
	cL = ar + 1
	if e0 <= cL {
		goto X
	}
	if cL == cJ {
		goto Y
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cK+cL<<1))))
	if cM&64512 == 56320 {
		goto eD
	}
Y:
	if uint32(s) < 56320 {
		goto eE
	}
	e2 = 0
eF:
	e3 = e2
	a2 = s
	goto an
eD:
	as = s<<10 + cM - 56613888
	if 1114111 < uint32(as) {
		d = as
		at = 4756
		goto f
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>10)&4194302)+uint32(_consts[32]))))
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>4)&126+j9<<1)+uint32(_consts[31]))))
	d = as
	at = cM&31 + ka<<2
	goto f
X:
	if s&63488 == 55296 {
		goto eG
	}
	if 55295 < uint32(s) {
		goto Y
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&4094)+uint32(_consts[31]))))
	d = s
	at = s&31 + j8<<2
	goto f
eB:
	cK = a1 + 6
	goto eC
eG:
	d = -1
	at = 4756
	goto f
eE:
	e2 = 320
	goto eF
ao:
	if uint32(d) < 65536 {
		goto eH
	}
	e4 = 2
eI:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e4 + ar
	if uint32(d) <= 55295 {
		goto eJ
	}
	if uint32(d) <= 65535 {
		goto eK
	}
	if 1114111 < uint32(d) {
		a3 = 4756
		goto C
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[32]))))
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+kf<<1)+uint32(_consts[31]))))
	a3 = d&31 + kg<<2
C:
	e6 = 1
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(e6)%32))+uint32(_consts[31]))))
	e8 = int32(uint32(e7)>>6) - e6
	if 704 <= uint32(e7) {
		goto eL
	}
	cN = e8
eM:
	if cN&128 == 0 {
		au = e8
		goto i
	}
	if uint32(d-97) <= 25 {
		goto eN
	}
	if uint32(d-65) <= 25 {
		goto eO
	}
	if uint32(d-65345) <= 25 {
		goto eP
	}
	if uint32(d-65313) < 26 {
		goto eQ
	}
	e9 = cN
eR:
	au = e9
i:
	fa = base.I32_extend8_s(au)
	if 10 <= fa {
		goto eS
	}
	cO = fa
eT:
	if cO != -1 {
		goto eA
	}
	goto ap
eH:
	e4 = 1
	goto eI
eJ:
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[31]))))
	a3 = d&31 + kd<<2
	goto C
eK:
	if uint32(d) < 56320 {
		goto eU
	}
	e5 = 0
eV:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+e5)+uint32(_consts[31]))))
	a3 = d&31 + ke<<2
	goto C
eU:
	e5 = 640
	goto eV
eL:
	cN = -1
	goto eM
eN:
	au = d - 87
	goto i
eO:
	au = d - 55
	goto i
eP:
	au = d - 55
	goto i
eQ:
	e9 = d - 23
	goto eR
eS:
	cO = -1
	goto eT
aq:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cP = 0
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = kj - cQ
	kk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if cR < cP {
		goto eW
	}
	a4 = cR >> 5
eX:
	if fc < a4 {
		goto eY
	}
	a5 = a4
eZ:
	if a5 <= 0 {
		P = cP
		goto D
	}
	kl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cR&2 != 0 {
		goto e0
	}
	fd = kl
e1:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	km = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	ff = base.I32_extend16_s(fe)
	if ff < 0 {
		goto e2
	}
	fg = ff >> 5
e3:
	O = cP
	cS = fd
	cT = cQ << 1
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 65535
	if uint32(O+cQ) < uint32(fg) {
		goto e5
	}
	a7 = fh
e6:
	if uint32(O) < uint32(a4) {
		goto e7
	}
	a8 = fh
e8:
	fj = 0
	if base.B2i32(ki == fj)|base.B2i32(a7 == a8) == fj {
		goto e9
	}
	if a7 != a8 {
		P = O
		goto D
	}
fa:
	fl = 2
	fm = O + 1
	if a5 != fm {
		O = fm
		cS = cS + fl
		cT = cT + fl
		goto e4
	}
	P = a5
D:
	ks = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fn = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if fn < 0 {
		goto fb
	}
	fo = fn >> 5
fc:
	if P == fo {
		goto fd
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aw = kv
	a9 = base.B2i32(P == kt-ku)
	goto ar
eW:
	a4 = kk
	goto eX
eY:
	a5 = fc
	goto eZ
e0:
	fd = t + 6
	goto e1
e2:
	fg = km
	goto e3
e5:
	kn = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if fe&2 != 0 {
		goto fe
	}
	fi = kn
ff:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(fi+cT))))
	a7 = ko
	goto e6
fe:
	fi = a6 + 6
	goto ff
e7:
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	a8 = kp
	goto e8
e9:
	fk = 1
	m.StepsLeft = b - 1
	kq = Fn8555(m, a7, fk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kr = Fn8555(m, a8, fk)
	a = m.M
	b = m.StepsLeft
	if kq == kr {
		goto fa
	}
	P = O
	goto D
fb:
	fo = ks
	goto fc
fd:
	l = 0
	n = P
	o = fb
	goto a
as:
	bb = kz
	goto at
au:
	bc = fp
	goto av
aw:
	fq = ba + 6
	goto ax
ay:
	ft = kB
	goto az
aB:
	kC = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if fr&2 != 0 {
		goto fg
	}
	fv = kC
fh:
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(fv+cY))))
	be = kD
	goto aC
fg:
	fv = bd + 6
	goto fh
aD:
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	bf = kE
	goto aE
aF:
	fx = 1
	m.StepsLeft = b - 1
	kF = Fn8555(m, be, fx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kG = Fn8555(m, bf, fx)
	a = m.M
	b = m.StepsLeft
	if kF == kG {
		goto aG
	}
	R = Q
	goto m
aH:
	fB = kH
	goto aI
aJ:
	l = 1
	n = R
	o = a9
	goto a
aK:
	bg = kN
	goto aL
aM:
	bh = fC
	goto aN
aO:
	fD = ay + 134
	goto aP
aQ:
	fG = kP
	goto aR
aT:
	kQ = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if fE&2 != 0 {
		goto fi
	}
	fI = kQ
fj:
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(fI+c4))))
	bj = kR
	goto aU
fi:
	fI = bi + 6
	goto fj
aV:
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	bk = kS
	goto aW
aX:
	fK = 1
	m.StepsLeft = b - 1
	kT = Fn8555(m, bj, fK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kU = Fn8555(m, bk, fK)
	a = m.M
	b = m.StepsLeft
	if kT == kU {
		goto aY
	}
	T = S
	goto n
aZ:
	fO = kV
	goto a0
a1:
	l = 2
	n = T
	o = ax
	goto a
a2:
	bl = k1
	goto a3
a4:
	bm = fP
	goto a5
a6:
	fQ = aA + 198
	goto a7
a8:
	fT = k3
	goto a9
bb:
	k4 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if fR&2 != 0 {
		goto fk
	}
	fV = k4
fl:
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(fV+da))))
	bo = k5
	goto bc
fk:
	fV = bn + 6
	goto fl
bd:
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	bp = k6
	goto be
bf:
	fX = 1
	m.StepsLeft = b - 1
	k7 = Fn8555(m, bo, fX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k8 = Fn8555(m, bp, fX)
	a = m.M
	b = m.StepsLeft
	if k7 == k8 {
		goto bg
	}
	V = U
	goto o
bh:
	f1 = k9
	goto bi
bj:
	l = 3
	n = V
	o = az
	goto a
bk:
	bq = lf
	goto bl
bm:
	br = f2
	goto bn
bo:
	f3 = aC + 262
	goto bp
bq:
	f6 = lh
	goto br
bt:
	li = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if f4&2 != 0 {
		goto fm
	}
	f8 = li
fn:
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(f8+dg))))
	bt = lj
	goto bu
fm:
	f8 = bs + 6
	goto fn
bv:
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	bu = lk
	goto bw
bx:
	ga = 1
	m.StepsLeft = b - 1
	ll = Fn8555(m, bt, ga)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lm = Fn8555(m, bu, ga)
	a = m.M
	b = m.StepsLeft
	if ll == lm {
		goto by
	}
	X = W
	goto p
bz:
	ge = ln
	goto bA
bB:
	l = 4
	n = X
	o = aB
	goto a
bC:
	bv = lt
	goto bD
bE:
	bw = gg
	goto bF
bG:
	gh = aE + 326
	goto bH
bI:
	gk = lv
	goto bJ
bL:
	lw = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if gi&2 != 0 {
		goto fo
	}
	gm = lw
fp:
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(gm+dm))))
	by = lx
	goto bM
fo:
	gm = bx + 6
	goto fp
bN:
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	bz = ly
	goto bO
bP:
	gp = 1
	m.StepsLeft = b - 1
	lz = Fn8555(m, by, gp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lA = Fn8555(m, bz, gp)
	a = m.M
	b = m.StepsLeft
	if lz == lA {
		goto bQ
	}
	Z = Y
	goto q
bR:
	gt = lB
	goto bS
bT:
	bA = lH
	goto bU
bV:
	bB = gu
	goto bW
bX:
	gv = aG + 390
	goto bY
bZ:
	gy = lJ
	goto b0
b2:
	lK = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if gw&2 != 0 {
		goto fq
	}
	gA = lK
fr:
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(gA+ds))))
	bD = lL
	goto b3
fq:
	gA = bC + 6
	goto fr
b4:
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	bE = lM
	goto b5
b6:
	gC = 1
	m.StepsLeft = b - 1
	lN = Fn8555(m, bD, gC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lO = Fn8555(m, bE, gC)
	a = m.M
	b = m.StepsLeft
	if lN == lO {
		goto b7
	}
	ab = aa
	goto r
b8:
	gG = lP
	goto b9
ca:
	l = 6
	n = ab
	o = aF
	goto a
cb:
	bF = lV
	goto cc
cd:
	bG = gH
	goto ce
cf:
	gI = aI + 454
	goto cg
ch:
	gL = lX
	goto ci
ck:
	lY = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if gJ&2 != 0 {
		goto fs
	}
	gN = lY
ft:
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(gN+dy))))
	bI = lZ
	goto cl
fs:
	gN = bH + 6
	goto ft
cm:
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	bJ = l4
	goto cn
co:
	gP = 1
	m.StepsLeft = b - 1
	l5 = Fn8555(m, bI, gP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l6 = Fn8555(m, bJ, gP)
	a = m.M
	b = m.StepsLeft
	if l5 == l6 {
		goto cp
	}
	ad = ac
	goto s
cq:
	gT = l7
	goto cr
cs:
	l = 7
	n = ad
	o = aH
	goto a
ct:
	bK = md
	goto cu
cv:
	bL = gU
	goto cw
cx:
	gV = aK + 518
	goto cy
cz:
	gY = mf
	goto cA
cC:
	mg = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if gW&2 != 0 {
		goto fu
	}
	g0 = mg
fv:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(g0+dE))))
	bN = mh
	goto cD
fu:
	g0 = bM + 6
	goto fv
cE:
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	bO = mi
	goto cF
cG:
	g2 = 1
	m.StepsLeft = b - 1
	mj = Fn8555(m, bN, g2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mk = Fn8555(m, bO, g2)
	a = m.M
	b = m.StepsLeft
	if mj == mk {
		goto cH
	}
	af = ae
	goto t
cI:
	g6 = ml
	goto cJ
cK:
	l = 8
	n = af
	o = aJ
	goto a
cL:
	bP = mr
	goto cM
cN:
	bQ = g7
	goto cO
cP:
	g8 = aM + 582
	goto cQ
cR:
	hb = mt
	goto cS
cU:
	mu = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if g9&2 != 0 {
		goto fw
	}
	hd = mu
fx:
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(hd+dK))))
	bS = mv
	goto cV
fw:
	hd = bR + 6
	goto fx
cW:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	bT = mw
	goto cX
cY:
	hf = 1
	m.StepsLeft = b - 1
	mx = Fn8555(m, bS, hf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	my = Fn8555(m, bT, hf)
	a = m.M
	b = m.StepsLeft
	if mx == my {
		goto cZ
	}
	ah = ag
	goto u
c0:
	hj = mz
	goto c1
c2:
	l = 9
	n = ah
	o = aL
	goto a
c3:
	bU = mG
	goto c4
c5:
	bV = hk
	goto c6
c7:
	hl = l0 + 82
	goto c8
c9:
	ho = mI
	goto da
dc:
	mJ = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if hm&2 != 0 {
		goto fy
	}
	hq = mJ
fz:
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(hq+dP))))
	bX = mK
	goto dd
fy:
	hq = bW + 6
	goto fz
de:
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	bY = mL
	goto df
dg:
	hs = 1
	m.StepsLeft = b - 1
	mM = Fn8555(m, bX, hs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mN = Fn8555(m, bY, hs)
	a = m.M
	b = m.StepsLeft
	if mM == mN {
		goto dh
	}
	aN = aj
	goto w
di:
	hx = mQ
	goto dj
ej:
	bZ = mV
	goto ek
el:
	b0 = hz
	goto em
en:
	hA = c + 134
	goto eo
ep:
	hD = mX
	goto eq
es:
	mY = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if hB&2 != 0 {
		goto fA
	}
	hF = mY
fB:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(hF+dV))))
	b2 = mZ
	goto et
fA:
	hF = b1 + 6
	goto fB
eu:
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	b3 = m0
	goto ev
ew:
	hH = 1
	m.StepsLeft = b - 1
	m1 = Fn8555(m, b2, hH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m2 = Fn8555(m, b3, hH)
	a = m.M
	b = m.StepsLeft
	if m1 == m2 {
		goto ex
	}
	aP = ak
	goto B
ey:
	hM = m3
	goto ez
g:
	if hO != 0 {
		k = 1
		h = w
		x = v
		goto b
	}
	aS = 0
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if nn&1 == aS {
		k = aS
		h = w
		x = v
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+24))
	if h4 == 0 {
		goto fC
	}
	d2 = h4
fD:
	no = *(*int32)(unsafe.Add(a, uint32(d2)))
	np = *(*int32)(unsafe.Add(a, uint32(no)+8))
	m.StepsLeft = b - 1
	nq = m.T0[np].(func(*base.Module, int32, int32) int32)(m, d2, d)
	a = m.M
	b = m.StepsLeft
	ia = nq
fE:
	if ia == 0 {
		k = aS
		h = w
		x = v
		goto b
	}
	if uint32(d) <= 65535 {
		goto fF
	}
	if 1114111 < uint32(d) {
		d5 = 2
		goto fG
	}
	nu = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(nu)
	ib = eZ
	ic = 66
	id = d&1023 | -9216
fH:
	*(*uint16)(unsafe.Add(a, uint32(ib))) = uint16(id)
	d5 = ic
fG:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if nv&4 == 0 {
		goto E
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ie = nw - 4
	nx = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = nx - 1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	if ig != 0 {
		goto E
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ih = ny - 4
	if ih == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, ih)
	a = m.M
	b = m.StepsLeft
E:
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(d5)
	ii = int32(uint32(d5)>>4) & 6
	if ii != 0 {
		goto fI
	}
fJ:
	k = aS
	h = w
	x = 1
	goto b
dm:
	b4 = nb
	goto dn
do:
	b5 = hP
	goto dp
dq:
	hQ = l0 + 18
	goto dr
ds:
	hT = nd
	goto dt
dv:
	ne = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if hR&2 != 0 {
		goto fK
	}
	hV = ne
fL:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(hV+d0))))
	b7 = nf
	goto dw
fK:
	hV = b6 + 6
	goto fL
dx:
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	b8 = ng
	goto dy
dz:
	hX = 1
	m.StepsLeft = b - 1
	nh = Fn8555(m, b7, hX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ni = Fn8555(m, b8, hX)
	a = m.M
	b = m.StepsLeft
	if nh == ni {
		goto dA
	}
	aR = al
	goto x
dB:
	h2 = nl
	goto dC
fM:
	if 1114111 < d {
		k = aS
		h = w
		x = v
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d < nr {
		cf = 0
		goto F
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	cb = ca - 1
	h6 = 2
	if base.B2i32(ca == h6)|base.B2i32(ca < h6) != 0 {
		cf = cb
		goto F
	}
	ns = *(*int32)(unsafe.Add(a, uint32(d3+ca<<2-8)))
	if ns <= d {
		cf = cb
		goto F
	}
	cc = int32(uint32(cb) >> 1)
	h7 = 0
	h8 = cb
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+cc<<2)))
	nt = base.B2i32(d < d4)
	if d < d4 {
		goto fO
	}
	cd = cc
fP:
	if d < d4 {
		goto fQ
	}
	ce = h8
fR:
	h9 = int32(uint32(cd+ce) >> 1)
	if cd != h9 {
		cc = h9
		h7 = cd
		h8 = ce
		goto fN
	}
	cf = ce
F:
	ia = cf & 1
	goto fE
fC:
	b9 = h3
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	if d1 == 0 {
		goto fM
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(d1)+28))
	if h5 == 0 {
		b9 = d1 + 4
		goto fS
	}
	d2 = h5
	goto fD
fO:
	cd = h7
	goto fP
fQ:
	ce = cc
	goto fR
fF:
	ib = c + 6
	ic = 34
	id = d
	goto fH
fI:
	base.MemoryCopy(m, c+70, c+6, ii)
	goto fJ
fT:
	if 1114111 < d {
		y = k
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d < nF {
		cm = 0
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ci = ch - 1
	im = 2
	if base.B2i32(ch == im)|base.B2i32(ch < im) != 0 {
		cm = ci
		goto G
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d8+ch<<2-8)))
	if nG <= d {
		cm = ci
		goto G
	}
	cj = int32(uint32(ci) >> 1)
	in = 0
	io = ci
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+cj<<2)))
	nH = base.B2i32(d < d9)
	if d < d9 {
		goto fV
	}
	ck = cj
fW:
	if d < d9 {
		goto fX
	}
	cl = io
fY:
	ip = int32(uint32(ck+cl) >> 1)
	if ck != ip {
		cj = ip
		in = ck
		io = cl
		goto fU
	}
	cm = cl
G:
	iq = cm & 1
	goto dF
dD:
	cg = ij
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cg)+48))
	if d6 == 0 {
		goto fT
	}
	il = *(*int32)(unsafe.Add(a, uint32(d6)+28))
	if il == 0 {
		cg = d6 + 4
		goto fZ
	}
	d7 = il
	goto dE
fV:
	ck = in
	goto fW
fX:
	cl = cj
	goto fY
dG:
	ir = 34
	is = d
	it = c + 6
	goto dI
dJ:
	base.MemoryCopy(m, c+134, c+6, ix)
	goto dK
dL:
	iz = nN
	goto dM
dN:
	er = A
	I = g
	J = h
	es = r
	an = f
	aU = q
	aV = 2
	cq = u
	goto S
dO:
	iA = 1
	switch q {
	case 0:
		goto f0
	case 1:
		goto f1
	default:
		cn = iA
	}
Z:
	if j != 1 {
		ec = iA
		ed = cn
		goto R
	}
	nQ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	ec = base.B2i32(f == nQ)
	ed = cn
	goto R
f1:
	nP = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	cn = base.B2i32(g == nP)
	goto Z
f0:
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	cn = base.B2i32(g != 0) & base.B2i32(g <= base.I32_extend16_s(nO))
	goto Z
dP:
	iB = ed
	goto dQ
dR:
	iC = 0
	if base.B2i32(eb == iC)|base.B2i32(iy|base.B2i32(f != iC) != 1) != 0 {
		am = h
		B = A
		C = g
		D = q
		E = f
		F = j
		G = r
		H = u
		goto d
	}
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(nR)
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = 0
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if nS == 1 {
		goto f2
	}
f3:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ee
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = eL
	*(*uint8)(unsafe.Add(a, uint32(c)+209)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = eL
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = eL
	nU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(nU)
	am = h
	B = A
	C = g
	D = q
	E = f
	F = j
	G = r
	H = u
	goto d
f2:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if iD != 25542640 {
		goto f4
	}
f5:
	nT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(nT)
	goto f3
f4:
	m.StepsLeft = b - 1
	Fn1062(m, iD)
	a = m.M
	b = m.StepsLeft
	goto f5
dS:
	am = h
	B = A
	C = g
	D = q
	E = 0
	F = 1
	G = r
	H = u
	goto d
dT:
	iF = -1
	goto dU
dV:
	iG = ef
	goto dW
dX:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iH = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if iH < 0 {
		goto f6
	}
	iI = iH >> 5
f7:
	iJ = ef + iI
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iJ
	iN = iJ
	iO = 1
	goto d0
f6:
	iI = nV
	goto f7
dY:
	iL = nW
	goto dZ
ec:
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = 0
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(iR)
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(iR)
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if nZ == 1 {
		goto f8
	}
f9:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = eg
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = eM
	*(*uint8)(unsafe.Add(a, uint32(c)+209)) = uint8(eg)
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = eM
	goto ed
f8:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if iS != 25542640 {
		goto ga
	}
gb:
	n0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(n0)
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn1062(m, iS)
	a = m.M
	b = m.StepsLeft
	goto gb
ee:
	n1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n1 == 0 {
		goto W
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n2 + 1
	goto W
ef:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	iU = iT
	goto eg
eh:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if 0 < aT {
		goto gc
	}
	m.StepsLeft = b - 1
	cp = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if aT != 0 {
		goto gd
	}
ge:
	iX = 1 - aT
	if iX != 0 {
		goto gf
	}
gg:
	if ei != 25542640 {
		goto gh
	}
gi:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cp
	iY = cp
gj:
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(n5)
	*(*uint8)(unsafe.Add(a, uint32(iY))) = uint8(eh)
	goto ei
gc:
	n4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	iY = n4
	goto gj
gd:
	base.MemoryCopy(m, cp, ei, aT)
	goto ge
gf:
	base.MemoryFill(m, cp+aT, int32(0), iX)
	goto gg
gh:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto gi
d2:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	i2 = 1
	er = -1
	I = i2
	J = i2
	es = B
	an = C
	aU = 0
	aV = D
	cq = H
	goto S
d9:
	on = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if on != 0 {
		goto gk
	}
gl:
	if l3 == 0 {
		goto aa
	}
	oq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if oq == aY {
		goto aa
	}
	K = c + 192
	m.StepsLeft = b - 1
	or = Fn9533(m, K)
	a = m.M
	b = m.StepsLeft
	if or == 0 {
		goto H
	}
	cB = 0
	ct = *(*int32)(unsafe.Add(a, uint32(K)+12))
	os = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(K)+44))
	ap = os + ot
	p = ct + ap - 1
	if p < 0 {
		aq = cB
		goto j
	}
	cC = *(*int64)(unsafe.Add(a, uint32(K)+48))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(K)+56)))
	if ou == 1 {
		goto gm
	}
	eN = base.I64_extend_i32_u(p)
	if p != 0 {
		goto gn
	}
	j0 = cB
	j1 = eN
gp:
	jp = base.I32_wrap_i64(j1) - ap
	if uint32(jp) <= 15 {
		goto gq
	}
	j2 = 0
gr:
	aq = j0*10 + j2
j:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if ov&1 != 0 {
		goto gs
	}
	eR = aq
gt:
	if 2147483647 < eR {
		goto H
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eH == 0 {
		goto e
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eI = base.I32_wrap_i64(eR) * l3
	cw = jq + eI
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cw
	jr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	js = jr + eI
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = js
	jt = base.B2i32(eI < 0)
	if jt^base.B2i32(js < jr)|(jt^base.B2i32(cw < jq)) != 0 {
		goto H
	}
	if base.B2i32(eH < 0) == base.B2i32(cw+eH < cw) {
		goto e
	}
H:
	if l3 == -1 {
		goto gu
	}
	oz = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(oz)
	oA = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = oA | 128
e:
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if jB&1 == 0 {
		goto gv
	}
gw:
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = jC
	oM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jD = jB
	cz = base.B2i32(jC == oM) | ao
	goto eb
d3:
	switch aU {
	case 0:
		goto gx
	case 1:
		goto gy
	default:
		cr = i3
	}
ab:
	if aV == 1 {
		goto gz
	}
	i4 = cr
gA:
	if i4|base.B2i32(aV == 2) != 0 {
		ao = J
		goto h
	}
	i5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(i5)
	if J == 0 {
		goto ea
	}
	eD = i5
	goto U
gy:
	ob = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	cr = base.B2i32(I == ob)
	goto ab
gx:
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	cr = base.B2i32(I != 0) & base.B2i32(I <= base.I32_extend16_s(oa))
	goto ab
gz:
	oc = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	i4 = cr & base.B2i32(an == oc)
	goto gA
d4:
	i7 = 1
	if base.B2i32(I|aU == 0)|base.B2i32(an != i7)|base.B2i32(aV != i7) != 0 {
		ao = J
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = es
	et = 1
	eu = -1
	goto d5
d6:
	i9 = i8 + eu
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = i9
	od = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = od + eu
	aW = i9
	goto d7
d8:
	if ew < cs {
		goto gB
	}
	ez = cs
	eA = ev
gC:
	if ez <= eA {
		eC = ez
		goto T
	}
	eB = eA
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c)+240))
	oi = 0
	*(*uint8)(unsafe.Add(a, uint32(oh+eB))) = uint8(oi)
	jc = eB + 1
	jd = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if jc < jd {
		eB = jc
		goto gD
	}
	eC = jd
	goto T
gB:
	ex = ev
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ja = of + ex
	og = int32(*(*uint8)(unsafe.Add(a, uint32(ja+ew))))
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(og)
	ey = ex + 1
	jb = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if ey < jb+aW {
		ex = ey
		goto gE
	}
	ez = jb
	eA = ey
	goto gC
gk:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = oo - cq
	op = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = op - cq
	goto gl
aa:
	if l2 == c+192 {
		goto e
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+56)))
	if oB == 1 {
		goto gF
	}
gG:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = cx
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cx
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eT
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eT
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = eT
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if oD == 1 {
		goto gH
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = o0
	oH = *(*int32)(unsafe.Add(a, uint32(c)+204))
	eK = oH
ac:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(oI)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eK
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = oJ
	o3 = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(l2)+24)) = o3
	o1 = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = o1
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+208)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(oK)
	o2 = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = o2
	goto e
gn:
	jQ = 1
	jR = eN + jQ
	jo = 2
	cu = p - ap
	cv = p<<(uint(jo)%32) - ap<<(uint(jo)%32)
	jS = 0
	jT = eN
	jU = jR & 4294967294
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cu) <= 15 {
		goto gJ
	}
	jV = 0
gK:
	if uint32(cu-1) <= 15 {
		goto gL
	}
	jW = 0
gM:
	eQ = (jS*10+jV)*10 + jW
	jX = 2
	jY = jT - jX
	jZ = jU - jX
	if base.B2i32(jZ == 0) == 0 {
		cu = cu - 2
		cv = cv - 8
		jS = eQ
		jT = jY
		jU = jZ
		goto gI
	}
	if jR&jQ == 0 {
		aq = eQ
		goto j
	}
	j0 = eQ
	j1 = jY
	goto gp
ad:
	eG = jn - ap
	if base.B2i32(eG < 0)|base.B2i32(ct <= eG) != 0 {
		goto gN
	}
	oZ = int64(*(*int8)(unsafe.Add(a, uint32(eG+eE))))
	jP = oZ
gO:
	aq = jP + jO*10
	goto j
gP:
	jf = 1
	jg = p + jf
	jh = p
	L = ap ^ -1 + p
	ji = jg & -2
	jL = cB
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = L + 1
	if jj < 0 {
		eO = 0
		goto ae
	}
	if ct <= jj {
		eO = 0
		goto ae
	}
	oX = int64(*(*int8)(unsafe.Add(a, uint32(L+eE+1))))
	eO = oX
ae:
	jM = 10
	jk = 0
	if base.B2i32(L < jk)|base.B2i32(ct <= L) == jk {
		goto gR
	}
	jN = 0
gS:
	eF = 2
	jl = jh - eF
	eP = jN + (eO+jL*jM)*jM
	jm = ji - eF
	if jm != 0 {
		jh = jl
		L = L - eF
		ji = jm
		jL = eP
		goto gQ
	}
	if jg&jf == 0 {
		aq = eP
		goto j
	}
	jn = jl
	jO = eP
	goto ad
gm:
	eE = base.I32_wrap_i64(cC)
	if p != 0 {
		goto gP
	}
	jn = p
	jO = cB
	goto ad
gR:
	oY = int64(*(*int8)(unsafe.Add(a, uint32(L+eE))))
	jN = oY
	goto gS
gN:
	jP = 0
	goto gO
gJ:
	jV = int64(uint64(cC)>>(uint(base.I64_extend_i32_u(cv))%64)) & 15
	goto gK
gL:
	jW = int64(uint64(cC)>>(uint(base.I64_extend_i32_u(cv-4))%64)) & 15
	goto gM
gq:
	j2 = int64(uint64(cC)>>(uint(base.I64_extend_i32_u(jp<<2))%64)) & 15
	goto gr
gs:
	eR = 0 - aq
	goto gt
gu:
	ow = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+16)) = uint8(ow)
	*(*int64)(unsafe.Add(a, uint32(l2)+36)) = 0
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+56)))
	if ox == 1 {
		goto gT
	}
gU:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = eJ
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eS
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(eJ)
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = eS
	goto e
gT:
	ju = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if ju != 25542640 {
		goto gV
	}
gW:
	oy = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+56)) = uint8(oy)
	goto gU
gV:
	m.StepsLeft = b - 1
	Fn1062(m, ju)
	a = m.M
	b = m.StepsLeft
	goto gW
gF:
	jv = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if jv != 25542640 {
		goto gX
	}
gY:
	oC = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+56)) = uint8(oC)
	goto gG
gX:
	m.StepsLeft = b - 1
	Fn1062(m, jv)
	a = m.M
	b = m.StepsLeft
	goto gY
gH:
	z = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if z != 0 {
		goto gZ
	}
	jA = cx
g0:
	if z == 0 {
		eK = z
		goto ac
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+240))
	base.MemoryCopy(m, jA, oG, z)
	eK = z
	goto ac
gZ:
	jw = 1
	j3 = base.I64_extend_i32_u(jw) * base.I64_extend_i32_u(z)
	jx = base.I32_wrap_i64(j3)
	if uint32(jw|z) < 65536 {
		cy = jx
		goto g1
	}
	if base.I32_wrap_i64(int64(uint64(j3)>>32)) != 0 {
		goto g2
	}
	jy = jx
g3:
	cy = jy
g1:
	m.StepsLeft = b - 1
	aX = Fn1061(m, cy)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto af
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(aX-4))))
	jz = 0
	if base.B2i32(oE&3 == jz)|base.B2i32(cy == jz) != 0 {
		goto af
	}
	base.MemoryFill(m, aX, int32(0), cy)
af:
	oF = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+56)) = uint8(oF)
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = aX
	jA = aX
	goto g0
g2:
	jy = -1
	goto g3
gv:
	oL = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = oL | 32
	goto gw
}
func Fn10512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dE, gl, r, gm, gn, gp, gq, F, j, k, d, G, q, H, I, A int32
	var dF, R, dG, bc, gr, gs, az, gt, bd, gu, gv, S, B, dH, be, dI int32
	var gw, dJ, gx, gy, dK, bf, dL, bg, bh, bi, aA, dM, bj, bk, gz, gA int32
	var gB, gC, J, dN, T, dO, bl, gD, gE, aB, gF, bm, gG, gH, U, V int32
	var dP, bn, dQ, gI, dR, gJ, gK, dS, dT, gL, gM, W, gN, gO, aC, bo int32
	var dU, gP, gQ, gR, X, dV, bp, u, bq, dW, br, gS, K, gT, gU, s int32
	var aD, Y, dX, gV, aE, dY, gW, gX, dZ, gY, d0, d1, bs, aF, gZ, d2 int32
	var d3, d4, d5, d6, aG, aH, d7, aI, g0, d8, aJ, g1, d9, bt, ea, g2 int32
	var g3, eb, ec, ed, g4, C, g5, g6, g7, g8, ee, bu, ef, bv, bw, eg int32
	var aK, g9, eh, ha, hb, hc, hd, ei, he, ej, hf, ek, el, hg, bx, em int32
	var by, bz, bA, aL, en, bB, bC, bD, eo, bE, bF, ep, Z, eq, er, es int32
	var et, aM, eu, hh, ev, ew, ex, l, v, w, x, ey, hi, hj, hk, hl int32
	var o, f, h, c, L, y, bG, aa, ab, bH, ez, ac, eA, bI, hm, hn int32
	var aN, ho, bJ, hp, hq, ad, z, eB, bK, eC, hr, eD, hs, ht, eE, hu int32
	var hv, hw, hx, eF, bL, eG, bM, bN, eH, bO, hy, hz, hA, hB, N, eI int32
	var ae, eJ, bP, hC, hD, aO, hE, bQ, hF, hG, af, e, eK, bR, eL, hH int32
	var eM, hI, hJ, eN, bS, eO, bT, bU, bV, aP, eP, bW, bX, bY, eQ, bZ int32
	var b0, b1, aQ, eR, b2, b3, b4, eS, b5, b6, b7, aR, eT, b8, b9, ca int32
	var eU, cb, cc, cd, aS, eV, ce, cf, cg, eW, ch, ci, cj, aT, eX, ck int32
	var cl, cm, eY, cn, co, cp, aU, eZ, cq, cr, cs, e0, ct, cu, cv, aV int32
	var e1, cw, cx, cy, e2, cz, cA, cB, aW, e3, cC, cD, cE, e4, cF, cG int32
	var cH, aX, e5, cI, cJ, cK, e6, cL, cM, cN, aY, e7, cO, cP, hK, e8 int32
	var hL, hM, e9, hN, p, hO, hP, hQ, hR, O, fa, ag, fb, cQ, hS, hT int32
	var aZ, hU, cR, hV, hW, ah, i, fc, cS, fd, hX, fe, hY, hZ, ff, h0 int32
	var h1, h2, cT, fg, cU, cV, cW, a0, fh, cX, cY, fi, cZ, fj, c0, c1 int32
	var c2, a1, fk, c3, c4, c5, fl, c6, c7, c8, a2, fm, c9, da, fn, h3 int32
	var h4, h5, fo, D, fp, h6, h7, ai, fq, a3, db, fr, h8, h9, fs, dc int32
	var ft, dd, de, df, a4, fu, dg, dh, di, fv, dj, dk, dl, a5, fw, dm int32
	var dn, fx, ia, ib, ic, fy, P, id, ie, ig, fz, aj, ih, fA, do, fB int32
	var fC, ii, fD, ij, ik, fE, fF, fG, il, im, ak, fH, a6, dp, fI, in int32
	var io, fJ, al, dq, am, ip, iq, fK, a7, fL, fM, a8, fN, ir, fO, is int32
	var it, fP, fQ, fR, fS, fT, fU, fV, iu, iv, dr, iw, fW, ix, fX, an int32
	var ds, ao, iy, iz, fY, a9, fZ, f0, ba, f1, iA, f2, iB, iC, f3, f4 int32
	var f5, f6, f7, f8, f9, iD, iE, dt, iF, ga, iG, gb, iH, iI, iJ, iK int32
	var du, t, gc, iL, gd, iM, iN, iO, ge, dv, ap, iP, iQ, dw, dx, gf int32
	var gg, gh, iR, bb, dy, aq, Q, dz, dA, dB, dC, dD, iS, iT, iU, g int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, gi, jj, jk, ar, as, at, E, au int32
	var av, aw, ax, ay, gj, jl, n int32
	var gk int64
	dE = 0
	gl = m.G0
	r = gl - 240
	m.G0 = r
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+44))
	m.StepsLeft = b - 1
	m.T0[gn].(func(*base.Module, int32, int32, int32))(m, r+52, l2, l4)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dE < gp {
		n = r
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if gq <= 0 {
		n = r
		goto b
	}
	F = l0
	j = l2
	k = l4
	d = r
	G = l0 + 4
	q = dE
	H = r + 154
	I = r + 156
	A = r + 85
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dF != 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(gt+q<<2)))
	if 0 <= bd {
		goto ah
	}
	gv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	S = az
	B = gv + bd&2147483647
k:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dH != 0 {
		goto ai
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+q<<2)))
	dK = gy
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dK
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if base.B2i32(bf == 0)|base.B2i32(bf != dL) != 0 {
		bj = bf
		bk = dL
		goto v
	}
	bg = B + 1
	bh = 8446350
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if aA == 0 {
		bj = aA
		bk = bi
		goto v
	}
	dM = 1
	if aA == bi {
		bg = bg + dM
		bh = bh + dM
		goto ak
	}
	bj = aA
	bk = bi
v:
	if bj-bk == 0 {
		goto al
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	em = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if base.B2i32(bx == 0)|base.B2i32(bx != em) != 0 {
		bB = bx
		bC = em
		goto w
	}
	by = B + 1
	bz = 8445927
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if aL == 0 {
		bB = aL
		bC = bA
		goto w
	}
	en = 1
	if aL == bA {
		by = by + en
		bz = bz + en
		goto am
	}
	bB = aL
	bC = bA
w:
	if bB-bC != 0 {
		ar = F
		as = j
		at = k
		E = d
		au = G
		av = q
		aw = H
		ax = I
		ay = A
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
	eo = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bE = eo + 1
	gk = base.I64_extend_i32_u(bE) * 100
	if base.I32_wrap_i64(int64(uint64(gk)>>32)) != 0 {
		goto an
	}
	bF = base.I32_wrap_i64(gk)
ao:
	if bF == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	ep = Fn1061(m, bF)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto aq
	}
	Z = ep
ar:
	if bE == 0 {
		goto x
	}
	eq = 100
	er = eo * eq
	es = base.I32_div_u_s(er, eq)
	et = 7
	if es&et != et {
		goto as
	}
	ex = Z
at:
	if uint32(er) < 700 {
		goto x
	}
	l = ex
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(v)
	w = 255
	x = 96
	base.MemoryFill(m, l+4, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+100))) = uint16(v)
	base.MemoryFill(m, l+104, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+200))) = uint16(v)
	base.MemoryFill(m, l+204, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+300))) = uint16(v)
	base.MemoryFill(m, l+304, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+400))) = uint16(v)
	base.MemoryFill(m, l+404, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+500))) = uint16(v)
	base.MemoryFill(m, l+504, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+600))) = uint16(v)
	base.MemoryFill(m, l+604, w, x)
	*(*uint16)(unsafe.Add(a, uint32(l+700))) = uint16(v)
	base.MemoryFill(m, l+704, w, x)
	ey = l + 800
	if ey != Z+bE*100 {
		l = ey
		goto au
	}
x:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = Z
	hi = *(*int32)(unsafe.Add(a, uint32(j)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+44))
	m.StepsLeft = b - 1
	m.T0[hj].(func(*base.Module, int32, int32, int32))(m, d+28, j, k)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < hk {
		n = d
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hl <= 0 {
		ar = F
		as = j
		at = k
		E = d
		au = G
		av = q
		aw = H
		ax = I
		ay = A
		goto f
	}
	o = F
	f = j
	h = k
	c = d
	L = 0
	y = G
	bG = q
	aa = H
	ab = I
	bH = A
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ez != 0 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(ho+L<<2)))
	if 0 <= bJ {
		goto ax
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ad = aN
	z = hq + bJ&2147483647
l:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eB != 0 {
		goto ay
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+L<<2)))
	eE = ht
az:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eE
	hu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < hu {
		bO = -1
		goto y
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if hv != 115 {
		goto g
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if hw != 101 {
		goto g
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if hx != 116 {
		goto g
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if eF == 0 {
		goto g
	}
	bL = z + 4
	eG = 0
	bM = eF
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((bM-48)&255) {
		goto g
	}
	bN = eG*10 + bM&255 - 48
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eH != 0 {
		bL = bL + 1
		eG = bN
		bM = eH
		goto aA
	}
	if bN != 0 {
		bO = bN
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	bO = -1
y:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = bO
	hy = *(*int32)(unsafe.Add(a, uint32(f)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	m.StepsLeft = b - 1
	m.T0[hz].(func(*base.Module, int32, int32, int32))(m, c+76, f, h)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < hA {
		n = c
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < hB {
		goto aB
	}
	bb = o
	dy = f
	aq = h
	Q = c
	dz = y
	dA = bG
	dB = aa
	dC = ab
	dD = bH
aC:
	iS = *(*int32)(unsafe.Add(a, _consts[35]))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(bb)+104))
	g = iT + iU*100
	iV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if iV == -1 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iW == -1 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if iX == -1 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if iY == -1 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if iZ == -1 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i0 == -1 {
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if i1 == -1 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if i2 == -1 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if i3 == -1 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if i4 == -1 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if i5 == -1 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if i6 == -1 {
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if i7 == -1 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if i8 == -1 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if i9 == -1 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if ja == -1 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if jb == -1 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if jc == -1 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if jd == -1 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if je == -1 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if jf == -1 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if jg == -1 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if jh == -1 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if ji != -1 {
		goto aD
	}
a:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	n = Q
b:
	m.G0 = n + 240
	m.StepsLeft = b
	return
aq:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	n = d
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(R)+20))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(dF+q<<1))))
	if !(bc < dG) {
		gs = *(*int32)(unsafe.Add(a, uint32(R)+12))
		S = R
		B = gs + bc - dG
		goto k
	}
	gr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = R
	B = gr + bc
	goto k
ah:
	gu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	S = az
	B = gu + bd
	goto k
ai:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(dH+q<<1))))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if dI <= be {
		goto aE
	}
	dJ = be
aF:
	dK = dJ | 1610612736
	goto aj
aE:
	gw = *(*int32)(unsafe.Add(a, uint32(S)+28))
	dJ = gw + (be - dI)
	goto aF
f:
	gj = av + 1
	jl = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if gj < jl {
		F = ar
		j = as
		k = at
		d = E
		G = au
		q = gj
		H = aw
		I = ax
		A = ay
		goto af
	}
	n = E
	goto b
al:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+44))
	m.StepsLeft = b - 1
	m.T0[gA].(func(*base.Module, int32, int32, int32))(m, d+212, j, k)
	a = m.M
	b = m.StepsLeft
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < gB {
		n = d
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if gC <= 0 {
		ar = F
		as = j
		at = k
		E = d
		au = G
		av = q
		aw = H
		ax = I
		ay = A
		goto f
	}
	J = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if dN != 0 {
		goto aH
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+216))
	bm = *(*int32)(unsafe.Add(a, uint32(gF+J<<2)))
	if 0 <= bm {
		goto aI
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = aB
	V = gH + bm&2147483647
m:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if dP != 0 {
		goto aJ
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+J<<2)))
	dS = gK
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dS
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dT
	gL = *(*int32)(unsafe.Add(a, uint32(j)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+16))
	m.StepsLeft = b - 1
	W = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, j, d+76, k)
	a = m.M
	b = m.StepsLeft
	gN = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(gN)
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 25837860
	if W == dT {
		goto aL
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if -1 <= aC {
		goto aM
	}
aN:
	gR = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(gR)
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = 0
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(bp)
	u = d + 76
	bq = d + 148
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+4)))
	br = base.I32_extend16_s(dW)
	if dW&17 != 0 {
		K = bp
		goto A
	}
	if br&2 != 0 {
		K = d + 154
		goto A
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	K = gS
A:
	gT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < gT {
		goto n
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if br < 0 {
		goto aO
	}
	s = br >> 5
aP:
	aD = K
	Y = s
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y < 0 {
		goto aR
	}
	if Y == 0 {
		goto B
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	aE = gV
	dY = Y - 1
aS:
	if uint32(aE&65535) <= 127 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(k))) = 26
aV:
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	g5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < g5 {
		aK = -1
		goto C
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if g6 != 115 {
		goto h
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if g7 != 101 {
		goto h
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if g8 != 116 {
		goto h
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	if ee == 0 {
		goto h
	}
	bu = ee
	ef = 0
	bv = C + 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((bu-48)&255) {
		goto h
	}
	bw = ef*10 + bu&255 - 48
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if eg != 0 {
		bu = eg
		ef = bw
		bv = bv + 1
		goto aW
	}
	if bw != 0 {
		aK = bw
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	aK = -1
C:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	eh = 0
	if base.B2i32(g9 == eh)|base.B2i32(C == 25542640) == eh {
		goto aX
	}
aY:
	ha = *(*int32)(unsafe.Add(a, _consts[35]))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aK
	m.StepsLeft = b - 1
	Fn8594(m, d+76, hb, d+12, d+8, 1, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 25837860
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	if hc&4 == 0 {
		goto o
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)+164))
	ei = hd - 4
	he = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = he - 1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	if ej != 0 {
		goto o
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+164))
	ek = hf - 4
	if ek == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
o:
	el = J + 1
	hg = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if el < hg {
		J = el
		goto aG
	}
	ar = F
	as = j
	at = k
	E = d
	au = G
	av = q
	aw = H
	ax = I
	ay = A
	goto f
aH:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(dN+J<<1))))
	if !(bl < dO) {
		gE = *(*int32)(unsafe.Add(a, uint32(T)+12))
		U = T
		V = gE + bl - dO
		goto m
	}
	gD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = T
	V = gD + bl
	goto m
aI:
	gG = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	U = aB
	V = gG + bm
	goto m
aJ:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(dP+J<<1))))
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if dQ <= bn {
		goto aZ
	}
	dR = bn
a0:
	dS = dR | 1610612736
	goto aK
aZ:
	gI = *(*int32)(unsafe.Add(a, uint32(U)+28))
	dR = gI + (bn - dQ)
	goto a0
aL:
	gO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(gO)
	goto z
D:
	if X <= 1023 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = X
	dV = 65512
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = W
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = X + 1
	goto z
aM:
	if aC == -1 {
		goto a3
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(W+aC<<1))))
	if gQ == 0 {
		X = aC
		goto D
	}
	goto aN
a3:
	bo = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = bo + 2
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(W+bo))))
	if gP != 0 {
		bo = dU
		goto a4
	}
	X = (dU - 2) >> 1
	goto D
a1:
	dV = X<<5 | 8
	goto a2
n:
	goto aV
aO:
	s = gU
	goto aP
B:
	gX = *(*int32)(unsafe.Add(a, uint32(u)+52))
	dZ = 0
	m.StepsLeft = b - 1
	gY = Fn8438(m, u, s+gX+1, dZ, k)
	a = m.M
	b = m.StepsLeft
	if gY == dZ {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+52))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < s {
		goto a5
	}
	eb = d1
	ec = d0
a6:
	ed = ec + s
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = ed
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ed+eb))) = uint8(g4)
	goto n
aR:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if dX != 0 {
		aE = dX
		dY = Y
		goto aS
	}
	goto B
aT:
	gW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>3)&8188)+uint32(_consts[36])))
	if int32(uint32(gW)>>(uint(aE)%32))&1 != 0 {
		aD = aD + 2
		Y = dY
		goto aQ
	}
	goto aU
a5:
	bs = d0 + d1
	if s&1 != 0 {
		goto a7
	}
	d4 = bs
	d5 = K
	d6 = s
a8:
	if s != 1 {
		goto a9
	}
ba:
	g2 = *(*int32)(unsafe.Add(a, uint32(u)))
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+52))
	eb = g2
	ec = g3
	goto a6
a7:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(aF) <= 127 {
		goto bb
	}
bc:
	d2 = 0
bd:
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(d2)
	d3 = 1
	d4 = bs + d3
	d5 = K + 2
	d6 = s - d3
	goto a8
bb:
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>3)&8188)+uint32(_consts[36])))
	if int32(uint32(gZ)>>(uint(aF)%32))&1 != 0 {
		d2 = aF
		goto bd
	}
	goto bc
a9:
	aG = d4
	aH = d5
	d7 = d6 + 2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if uint32(aI) <= 127 {
		goto bf
	}
bg:
	d8 = 0
bh:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(d8)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH+2))))
	if uint32(aJ) <= 127 {
		goto bi
	}
bj:
	d9 = 0
bk:
	*(*uint8)(unsafe.Add(a, uint32(aG+1))) = uint8(d9)
	bt = 2
	ea = d7 - bt
	if bt < ea {
		aG = aG + bt
		aH = aH + 4
		d7 = ea
		goto be
	}
	goto ba
bf:
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>3)&8188)+uint32(_consts[36])))
	if int32(uint32(g0)>>(uint(aI)%32))&1 != 0 {
		d8 = aI
		goto bh
	}
	goto bg
bi:
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3)&8188)+uint32(_consts[36])))
	if int32(uint32(g1)>>(uint(aJ)%32))&1 != 0 {
		d9 = aJ
		goto bk
	}
	goto bj
aX:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto aY
an:
	bF = -1
	goto ao
ap:
	Z = 25542640
	goto ar
as:
	aM = Z
	eu = (es + 1) & 7
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = 0
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(hh)
	base.MemoryFill(m, aM+4, int32(255), int32(96))
	ev = aM + 100
	ew = eu - 1
	if ew != 0 {
		aM = ev
		eu = ew
		goto bl
	}
	ex = ev
	goto at
E:
	jk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 < jk {
		n = Q
		goto b
	}
	ar = bb
	as = dy
	at = aq
	E = Q
	au = dz
	av = dA
	aw = dB
	ax = dC
	ay = dD
	goto f
aw:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ez+L<<1))))
	if !(bI < eA) {
		hn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		ad = ac
		z = hn + bI - eA
		goto l
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ac
	z = hm + bI
	goto l
ax:
	hp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ad = aN
	z = hp + bJ
	goto l
ay:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(eB+L<<1))))
	eC = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if eC <= bK {
		goto bm
	}
	eD = bK
bn:
	eE = eD | 1610612736
	goto az
bm:
	hr = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	eD = hr + (bK - eC)
	goto bn
aB:
	N = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if eI != 0 {
		goto bp
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bQ = *(*int32)(unsafe.Add(a, uint32(hE+N<<2)))
	if 0 <= bQ {
		goto bq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	af = aO
	e = hG + bQ&2147483647
p:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if eK != 0 {
		goto br
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+N<<2)))
	eN = hJ
bs:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eN
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if base.B2i32(bS == 0)|base.B2i32(bS != eO) != 0 {
		bW = bS
		bX = eO
		goto F
	}
	bT = e + 1
	bU = 8423051
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if aP == 0 {
		bW = aP
		bX = bV
		goto F
	}
	eP = 1
	if aP == bV {
		bT = bT + eP
		bU = bU + eP
		goto bt
	}
	bW = aP
	bX = bV
F:
	if bW-bX == 0 {
		goto bu
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eQ = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if base.B2i32(bY == 0)|base.B2i32(bY != eQ) != 0 {
		b2 = bY
		b3 = eQ
		goto G
	}
	bZ = e + 1
	b0 = 8470091
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if aQ == 0 {
		b2 = aQ
		b3 = b1
		goto G
	}
	eR = 1
	if aQ == b1 {
		bZ = bZ + eR
		b0 = b0 + eR
		goto bv
	}
	b2 = aQ
	b3 = b1
G:
	if b2-b3 == 0 {
		goto bw
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(b4 == 0)|base.B2i32(b4 != eS) != 0 {
		b8 = b4
		b9 = eS
		goto H
	}
	b5 = e + 1
	b6 = 8578268
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if aR == 0 {
		b8 = aR
		b9 = b7
		goto H
	}
	eT = 1
	if aR == b7 {
		b5 = b5 + eT
		b6 = b6 + eT
		goto bx
	}
	b8 = aR
	b9 = b7
H:
	if b8-b9 == 0 {
		goto by
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if base.B2i32(ca == 0)|base.B2i32(ca != eU) != 0 {
		ce = ca
		cf = eU
		goto I
	}
	cb = e + 1
	cc = 8578244
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if aS == 0 {
		ce = aS
		cf = cd
		goto I
	}
	eV = 1
	if aS == cd {
		cb = cb + eV
		cc = cc + eV
		goto bz
	}
	ce = aS
	cf = cd
I:
	if ce-cf == 0 {
		goto bA
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if base.B2i32(cg == 0)|base.B2i32(cg != eW) != 0 {
		ck = cg
		cl = eW
		goto J
	}
	ch = e + 1
	ci = 8578277
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if aT == 0 {
		ck = aT
		cl = cj
		goto J
	}
	eX = 1
	if aT == cj {
		ch = ch + eX
		ci = ci + eX
		goto bB
	}
	ck = aT
	cl = cj
J:
	if ck-cl == 0 {
		goto bC
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if base.B2i32(cm == 0)|base.B2i32(cm != eY) != 0 {
		cq = cm
		cr = eY
		goto K
	}
	cn = e + 1
	co = 8578227
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if aU == 0 {
		cq = aU
		cr = cp
		goto K
	}
	eZ = 1
	if aU == cp {
		cn = cn + eZ
		co = co + eZ
		goto bD
	}
	cq = aU
	cr = cp
K:
	if cq-cr == 0 {
		goto bE
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if base.B2i32(cs == 0)|base.B2i32(cs != e0) != 0 {
		cw = cs
		cx = e0
		goto L
	}
	ct = e + 1
	cu = 8577003
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if aV == 0 {
		cw = aV
		cx = cv
		goto L
	}
	e1 = 1
	if aV == cv {
		ct = ct + e1
		cu = cu + e1
		goto bF
	}
	cw = aV
	cx = cv
L:
	if cw-cx == 0 {
		goto bG
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(cy == 0)|base.B2i32(cy != e2) != 0 {
		cC = cy
		cD = e2
		goto M
	}
	cz = e + 1
	cA = 8576935
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if aW == 0 {
		cC = aW
		cD = cB
		goto M
	}
	e3 = 1
	if aW == cB {
		cz = cz + e3
		cA = cA + e3
		goto bH
	}
	cC = aW
	cD = cB
M:
	if cC-cD == 0 {
		goto bI
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(cE == 0)|base.B2i32(cE != e4) != 0 {
		cI = cE
		cJ = e4
		goto N
	}
	cF = e + 1
	cG = 8577012
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if aX == 0 {
		cI = aX
		cJ = cH
		goto N
	}
	e5 = 1
	if aX == cH {
		cF = cF + e5
		cG = cG + e5
		goto bJ
	}
	cI = aX
	cJ = cH
N:
	if cI-cJ == 0 {
		goto bK
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(cK == 0)|base.B2i32(cK != e6) != 0 {
		cO = cK
		cP = e6
		goto O
	}
	cL = e + 1
	cM = 8576879
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if aY == 0 {
		cO = aY
		cP = cN
		goto O
	}
	e7 = 1
	if aY == cN {
		cL = cL + e7
		cM = cM + e7
		goto bL
	}
	cO = aY
	cP = cN
O:
	if cO-cP == 0 {
		goto bM
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e8 = hK - 97
	if e8 != 0 {
		goto bN
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hL != 109 {
		goto q
	}
	e9 = 10
bO:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hN == 0 {
		p = e9
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	n = c
	goto b
bP:
	bb = o
	dy = f
	aq = h
	Q = c
	dz = y
	dA = bG
	dB = aa
	dC = ab
	dD = bH
	goto aC
bp:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(eI+N<<1))))
	if !(bP < eJ) {
		hD = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		af = ae
		e = hD + bP - eJ
		goto p
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	e = hC + bP
	goto p
bq:
	hF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	af = aO
	e = hF + bQ
	goto p
br:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(eK+N<<1))))
	eL = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if eL <= bR {
		goto bQ
	}
	eM = bR
bR:
	eN = eM | 1610612736
	goto bs
bQ:
	hH = *(*int32)(unsafe.Add(a, uint32(af)+28))
	eM = hH + (bR - eL)
	goto bR
c:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = p
	hO = *(*int32)(unsafe.Add(a, uint32(f)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
	m.StepsLeft = b - 1
	m.T0[hP].(func(*base.Module, int32, int32, int32))(m, c+212, f, h)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < hQ {
		n = c
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if 0 < hR {
		goto bS
	}
bT:
	iI = *(*int32)(unsafe.Add(a, _consts[35]))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+104))
	du = iJ + iK*100
	t = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = y + t<<2
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if iL&8 == 0 {
		goto P
	}
	gd = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if t|gd == 0 {
		goto bV
	}
	if base.B2i32(t != 12)|base.B2i32(gd != 1) != 0 {
		goto Q
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(du)+1)) = uint8(iN)
P:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if iO&6 == 0 {
		goto R
	}
	ge = t
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = ge + 1
	if dv == t {
		goto Q
	}
	if dv != 25 {
		goto bX
	}
	ap = 0
bY:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(y+ap<<2))))
	if iP&1 == 0 {
		ge = ap
		goto bW
	}
	if t == ap {
		goto R
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(o)+108))
	dw = t
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw != 24 {
		goto b0
	}
	dx = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(du+4+dx<<2))) = iQ
	gf = dx + 1
	if gf != ap {
		dw = gf
		goto bZ
	}
R:
	gg = t + 1
	if gg != 25 {
		t = gg
		goto bU
	}
b2:
	base.MemoryFill(m, y, int32(0), int32(100))
	gh = N + 1
	iR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if gh < iR {
		N = gh
		goto bo
	}
	goto bP
bu:
	p = 0
	goto c
bw:
	p = 1
	goto c
by:
	p = 2
	goto c
bA:
	p = 3
	goto c
bC:
	p = 4
	goto c
bE:
	p = 5
	goto c
bG:
	p = 6
	goto c
bI:
	p = 7
	goto c
bK:
	p = 8
	goto c
bM:
	p = 9
	goto c
b3:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hM != 109 {
		goto q
	}
	e9 = 11
	goto bO
bN:
	if e8 == 15 {
		goto b3
	}
	goto q
bS:
	O = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if fa != 0 {
		goto b5
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+216))
	cR = *(*int32)(unsafe.Add(a, uint32(hU+O<<2)))
	if 0 <= cR {
		goto b6
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ah = aZ
	i = hW + cR&2147483647
r:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if fc != 0 {
		goto b7
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+O<<2)))
	ff = hZ
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ff
	h0 = *(*int32)(unsafe.Add(a, uint32(f)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	m.StepsLeft = b - 1
	h2 = m.T0[h1].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if base.B2i32(cT == 0)|base.B2i32(cT != fg) != 0 {
		cX = cT
		cY = fg
		goto S
	}
	cU = i + 1
	cV = 8477869
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if a0 == 0 {
		cX = a0
		cY = cW
		goto S
	}
	fh = 1
	if a0 == cW {
		cU = cU + fh
		cV = cV + fh
		goto b9
	}
	cX = a0
	cY = cW
S:
	fi = cX - cY
	if h2 == 0 {
		goto ca
	}
	if fi == 0 {
		goto cb
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(dc == 0)|base.B2i32(dc != ft) != 0 {
		dg = dc
		dh = ft
		goto T
	}
	dd = i + 1
	de = 8505970
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if a4 == 0 {
		dg = a4
		dh = df
		goto T
	}
	fu = 1
	if a4 == df {
		dd = dd + fu
		de = de + fu
		goto cc
	}
	dg = a4
	dh = df
T:
	if dg-dh == 0 {
		goto cd
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(di == 0)|base.B2i32(di != fv) != 0 {
		dm = di
		dn = fv
		goto U
	}
	dj = i + 1
	dk = 8459053
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if a5 == 0 {
		dm = a5
		dn = dl
		goto U
	}
	fw = 1
	if a5 == dl {
		dj = dj + fw
		dk = dk + fw
		goto ce
	}
	dm = a5
	dn = dl
U:
	if dm-dn == 0 {
		goto cf
	}
	fx = -1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ia != 97 {
		P = fx
		goto i
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ib != 116 {
		P = fx
		goto i
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if ic != 0 {
		goto cg
	}
	fy = 3
ch:
	P = fy
i:
	*(*int32)(unsafe.Add(a, uint32(o)+112)) = P
	id = *(*int32)(unsafe.Add(a, uint32(f)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+40))
	m.StepsLeft = b - 1
	m.T0[ie].(func(*base.Module, int32, int32, int32))(m, c+132, f, h)
	a = m.M
	b = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ig {
		n = c
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if fz <= 0 {
		goto V
	}
	aj = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aj < ih {
		goto cj
	}
ck:
	fF = *(*int32)(unsafe.Add(a, uint32(o)+112))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = fG
	il = *(*int32)(unsafe.Add(a, uint32(f)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+16))
	m.StepsLeft = b - 1
	ak = m.T0[im].(func(*base.Module, int32, int32, int32) int32)(m, f, c+236, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25837860
	if ak == fG {
		goto cl
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if -1 <= a6 {
		goto cm
	}
cn:
	fJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(fJ)
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 0
	am = fJ
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	ip = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ip {
		goto s
	}
	if fF == -1 {
		goto co
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	fK = base.I32_extend16_s(am)
	if fK < 0 {
		goto cp
	}
	a7 = fK >> 5
cq:
	if a7&-2 != 4 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+164))
	fM = am & 2
	if fM != 0 {
		goto cr
	}
	a8 = fL
cs:
	fN = a7 - 3
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fN<<1))))
	if ir != 58 {
		goto d
	}
	fO = a8 + a7<<1
	is = int32(*(*uint16)(unsafe.Add(a, uint32(fO-4))))
	if is != 48 {
		goto d
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(fO-2))))
	if it != 48 {
		goto d
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if uint32((fP-58)&65535) < 65526 {
		goto d
	}
	fQ = fP - 48
	if fN != 2 {
		fU = fQ
		goto X
	}
	if fM != 0 {
		goto ct
	}
	fR = fL + 2
cu:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(fR))))
	if uint32((fS-58)&65535) < 65526 {
		goto d
	}
	fT = fQ*10 + fS - 48
	if uint32(fT) < 25 {
		fU = fT
		goto X
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
s:
	if am&4 == 0 {
		goto Y
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dr = iv - 4
	iw = *(*int32)(unsafe.Add(a, uint32(dr)))
	fW = iw - 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = fW
	if fW != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
Y:
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ix {
		n = c
		goto b
	}
	fX = aj + 1
	if fz != fX {
		aj = fX
		goto ci
	}
V:
	gb = O + 1
	iH = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if gb < iH {
		O = gb
		goto b4
	}
	goto bT
b5:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(fa+O<<1))))
	if !(cQ < fb) {
		hT = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		ah = ag
		i = hT + cQ - fb
		goto r
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = ag
	i = hS + cQ
	goto r
b6:
	hV = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ah = aZ
	i = hV + cR
	goto r
b7:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(fc+O<<1))))
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if fd <= cS {
		goto cv
	}
	fe = cS
cw:
	ff = fe | 1610612736
	goto b8
cv:
	hX = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	fe = hX + (cS - fd)
	goto cw
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	iy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < iy {
		goto u
	}
	if D == -1 {
		goto cx
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+156))
	fY = base.I32_extend16_s(ao)
	if fY < 0 {
		goto cy
	}
	a9 = fY >> 5
cz:
	if a9&-2 != 4 {
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	f0 = ao & 2
	if f0 != 0 {
		goto cA
	}
	ba = fZ
cB:
	f1 = a9 - 3
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(ba+f1<<1))))
	if iA != 58 {
		goto e
	}
	f2 = ba + a9<<1
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(f2-4))))
	if iB != 48 {
		goto e
	}
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(f2-2))))
	if iC != 48 {
		goto e
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if uint32((f3-58)&65535) < 65526 {
		goto e
	}
	f4 = f3 - 48
	if f1 != 2 {
		f8 = f4
		goto Z
	}
	if f0 != 0 {
		goto cC
	}
	f5 = fZ + 2
cD:
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(f5))))
	if uint32((f6-58)&65535) < 65526 {
		goto e
	}
	f7 = f4*10 + f6 - 48
	if uint32(f7) < 25 {
		f8 = f7
		goto Z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
u:
	if ao&4 == 0 {
		goto aa
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dt = iE - 4
	iF = *(*int32)(unsafe.Add(a, uint32(dt)))
	ga = iF - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ga
	if ga != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
aa:
	iG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < iG {
		n = c
		goto b
	}
	goto V
ab:
	if an <= 1023 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = an
	ds = 65512
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ai
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(ds)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = an + 1
	ao = ds
	goto t
ca:
	if fi == 0 {
		goto cG
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(cZ == 0)|base.B2i32(cZ != fj) != 0 {
		c3 = cZ
		c4 = fj
		goto ac
	}
	c0 = i + 1
	c1 = 8505970
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if a1 == 0 {
		c3 = a1
		c4 = c2
		goto ac
	}
	fk = 1
	if a1 == c2 {
		c0 = c0 + fk
		c1 = c1 + fk
		goto cH
	}
	c3 = a1
	c4 = c2
ac:
	if c3-c4 == 0 {
		goto cI
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(c5 == 0)|base.B2i32(c5 != fl) != 0 {
		c9 = c5
		da = fl
		goto ad
	}
	c6 = i + 1
	c7 = 8459053
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if a2 == 0 {
		c9 = a2
		da = c8
		goto ad
	}
	fm = 1
	if a2 == c8 {
		c6 = c6 + fm
		c7 = c7 + fm
		goto cJ
	}
	c9 = a2
	da = c8
ad:
	if c9-da == 0 {
		goto cK
	}
	fn = -1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if h3 != 97 {
		D = fn
		goto j
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if h4 != 116 {
		D = fn
		goto j
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if h5 != 0 {
		goto cL
	}
	fo = 3
cM:
	D = fo
j:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = fp
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	m.StepsLeft = b - 1
	ai = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, f, c+132, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25837860
	if ai == fp {
		goto cN
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if -1 <= a3 {
		goto cO
	}
cP:
	fs = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(fs)
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 0
	ao = fs
	goto t
cG:
	D = 2
	goto j
cI:
	D = 0
	goto j
cK:
	D = 1
	goto j
cL:
	fo = -1
	goto cM
cN:
	fq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(fq)
	ao = fq
	goto t
cO:
	if a3 == -1 {
		goto cQ
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+a3<<1))))
	if h9 == 0 {
		an = a3
		goto ab
	}
	goto cP
cQ:
	db = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = db + 2
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+db))))
	if h8 != 0 {
		db = fr
		goto cR
	}
	an = (fr - 2) >> 1
	goto ab
cb:
	P = 2
	goto i
cd:
	P = 0
	goto i
cf:
	P = 1
	goto i
cg:
	fy = -1
	goto ch
cj:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fA != 0 {
		goto cS
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+aj<<2)))
	fE = ik
cT:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fE
	goto ck
cS:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(fA+aj<<1))))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	if fC <= do {
		goto cU
	}
	fD = do
cV:
	fE = fD | 1610612736
	goto cT
cU:
	ii = *(*int32)(unsafe.Add(a, uint32(fB)+28))
	fD = ii + (do - fC)
	goto cV
cl:
	fH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(fH)
	am = fH
	goto W
ae:
	if al <= 1023 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = al
	dq = 65512
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ak
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(dq)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = al + 1
	am = dq
	goto W
cm:
	if a6 == -1 {
		goto cY
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(ak+a6<<1))))
	if io == 0 {
		al = a6
		goto ae
	}
	goto cn
cY:
	dp = 0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = dp + 2
	in = int32(*(*uint16)(unsafe.Add(a, uint32(ak+dp))))
	if in != 0 {
		dp = fI
		goto cZ
	}
	al = (fI - 2) >> 1
	goto ae
cW:
	dq = al<<5 | 8
	goto cX
co:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	goto s
X:
	fV = y + fU<<2
	iu = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = int32(int64(iu) | int64(int32(1)<<(uint(fF)%32)))
	goto s
cp:
	a7 = iq
	goto cq
cr:
	a8 = aa
	goto cs
ct:
	fR = ab
	goto cu
cE:
	ds = an<<5 | 8
	goto cF
cx:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	goto u
Z:
	f9 = y + f8<<2
	iD = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = int32(int64(iD) | int64(int32(1)<<(uint(D)%32)))
	goto u
cy:
	a9 = iz
	goto cz
cA:
	ba = aa
	goto cB
cC:
	f5 = ab
	goto cD
c0:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	goto b2
Q:
	goto c0
bV:
	iM = 1
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(iM)
	goto P
bX:
	ap = dv
	goto bY
b0:
	dx = dw
	goto b1
aD:
	gi = L + 1
	jj = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	if gi < jj {
		o = bb
		f = dy
		h = aq
		c = Q
		L = gi
		y = dz
		bG = dA
		aa = dB
		ab = dC
		bH = dD
		goto av
	}
	goto E
	goto E
}
func Fn10873(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, b, i, j, f, d, g, k int32
	_ = j
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	i = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[50])), base.Ui32(e), base.Ui32(int32(1))))
	if i == e {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25958560
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25355336
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1024
		m.StepsLeft = c - 1
		j = Fn10906(m, b+16, l0, l1)
		a = m.M
		c = m.StepsLeft
		f = 1023
		d = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if uint32(f) <= uint32(d) {
			g = f
		} else {
			g = d
		}
		k = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = uint8(k)
		if 1024 <= uint32(d) {
			*(*int32)(unsafe.Add(a, _consts[5])) = 8623262
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.G0 = b + 32
			m.StepsLeft = c
			return 25958560
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[5])) = 8598557
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn10874(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, i, c, j, b, k, l, g, e, h, n int32
	_ = l
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[50])), base.Ui32(f), base.Ui32(int32(1))))
	if k == f {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25958560
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25355336
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1024
		m.StepsLeft = d - 1
		l = Fn10906(m, b+16, 8584077, c)
		a = m.M
		d = m.StepsLeft
		g = 1023
		e = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if uint32(g) <= uint32(e) {
			h = g
		} else {
			h = e
		}
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = uint8(n)
		if 1024 <= uint32(e) {
			*(*int32)(unsafe.Add(a, _consts[5])) = 8623262
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.G0 = b + 32
			*(*int32)(unsafe.Add(a, _consts[5])) = 25958560
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[5])) = 8598557
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bB, d5, c, bC, r, P, aF, G, bD, bE, aG, ad, bF, d6, bG, t int32
	var bH, bI, d7, ae, aH, Q, d8, d9, aI, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, u, bJ, bK, bL, af, aJ, aK, aL, R, aM, aN, aO int32
	var aP, bM, bN, el, bO, f, bP, h, em, bQ, en, S, aQ, aR, aS, bR int32
	var bS, aT, ag, aU, bT, aV, bU, bV, g, ah, bW, eo, bX, bY, ep, eq int32
	var bZ, er, es, b0, et, b1, b2, eu, ev, b3, ew, ex, b4, ey, ez, b5 int32
	var eA, eB, v, w, b6, eC, b7, eD, b8, eE, b9, eF, ca, eG, cb, eH int32
	var cc, eI, cd, eJ, ce, eK, eL, eM, ai, eN, cf, cg, H, ch, aW, ci int32
	var eO, cj, eP, eQ, eR, aX, aY, eS, ck, eT, eU, eV, aZ, a0, a1, a2 int32
	var a3, T, a4, cl, cm, eW, a5, eX, cn, eY, eZ, e0, co, aj, cp, I int32
	var B, U, V, a6, a7, a8, a9, cq, e1, ak, al, cr, ba, cs, ct, cu int32
	var cv, cw, cx, cy, bb, cz, cA, cB, cC, cD, cE, bc, C, D, am, o int32
	var i, an, cF, cG, bd, cH, cI, cJ, cK, cL, cM, cN, be, e2, ao, e3 int32
	var e4, e5, e, d, W, p, bf, bg, cO, cP, e6, e7, cQ, cR, e8, e9 int32
	var fa, fb, q, x, y, l, X, cS, Y, cT, cU, cV, s, J, z, ap int32
	var fc, aq, fd, ar, as, fe, at, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, au, av, c7, c8, bh, ff, c9, da, db, dc, dd, bi, fg, bj int32
	var de, fh, df, dg, dh, fi, Z, K, fj, fk, di, dj, fl, dk, fm, fn int32
	var fo, bk, dl, fp, aa, dm, fq, fr, dn, do, dp, dq, dr, fs, ds, ft int32
	var fu, fv, dt, fw, fx, du, fy, fz, fA, bl, dv, dw, fB, dx, fC, fD int32
	var fE, bm, dy, fF, L, aw, dz, N, fG, dA, dB, fH, dC, dD, fI, dE int32
	var fJ, fK, fL, bn, fM, fN, fO, fP, dF, dG, bo, dH, fQ, dI, fR, fS int32
	var fT, E, bp, dJ, fU, fV, dK, bq, fW, fX, fY, fZ, br, f0, f1, f2 int32
	var f3, dL, dM, dN, dO, dP, f4, ax, dQ, A, F, dR, bs, f5, ay, bt int32
	var dS, f6, bu, f7, dT, dU, f8, n, dV, bv, dW, k, dX, bw, bx, by int32
	var ab, dY, dZ, d0, d1, f9, az, ga, j, gb, aA, gc int32
	var aB, d2, gd, ge, bz, aC, d3, bA, aD, d4, aE int64
	var O, ac float64
	_, _ = fh, fi
	bB = 0
	d5 = m.G0
	c = d5 - 656
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
	bC = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 85899345920
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l2
	r = bB
	P = l1
	aF = bB
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD != 37 {
		goto I
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	bx = G + 2
	if bw == 37 {
		G = bx
		goto s
	}
	if bw == 0 {
		P = bx
		goto k
	}
	by = bw
	ab = bx
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((by-58)&255) <= 245 {
		goto K
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	d0 = ab + 1
	if dZ != 0 {
		by = dZ
		ab = d0
		goto J
	}
	P = d0
	goto k
a:
	gb = m.G0
	aA = gb - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	m.StepsLeft = b - 1
	gc = Fn10873(m, 8584077, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = gc
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596448
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f9 = m.G0
	az = f9 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(az))) = Q
	m.StepsLeft = b - 1
	ga = Fn10873(m, 8584077, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ga
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto g
I:
	if bD != 0 {
		G = G + 1
		goto s
	}
	if r == 0 {
		goto u
	}
	if uint32(r) < 21 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609353
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cf == 0 {
		goto N
	}
	cg = c + 307
	H = l1
	ch = l2
	aW = cf
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = H + 1
	if aW&255 != 37 {
		goto O
	}
	aX = H + 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if aY == 37 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aZ == 0 {
		goto Q
	}
	a1 = 0
	a3 = aY
	a4 = aX
	a0 = a1
	a2 = a3
	T = a4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = a2 & 255
	cm = 0
	if base.B2i32(cl == cm)|base.B2i32(cl == 36) == cm {
		goto S
	}
	a5 = a0 - 1
	if uint32(aZ) <= uint32(a5) {
		goto T
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = eX + a5<<3
	eY = *(*int32)(unsafe.Add(a, uint32(cn)))
	if eY == 20 {
		goto g
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = eZ
	aj = e0
	cp = T + 1
U:
	I = 0
	B = cp
	U = co
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U & 255
	a6 = V - 32
	if 16 < uint32(a6) {
		goto w
	}
	if int32(1)<<(uint(a6)%32)&67593 == 0 {
		goto W
	}
	a7 = I
X:
	if V == 43 {
		goto Y
	}
	a8 = a7
Z:
	if V == 32 {
		goto aa
	}
	a9 = a8
ab:
	if V == 48 {
		goto ac
	}
	cq = a9
ad:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = cq
	B = B + 1
	U = e1
	goto V
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bE = 0
	aG = bE
	ad = bE
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bF) <= uint32(ad) {
		goto af
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d6+aG))) = 20
	bG = ad + 1
	if r != bG {
		aG = aG + 8
		ad = bG
		goto ae
	}
	t = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bH != 37 {
		goto ag
	}
	bK = t + 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bL == 37 {
		t = bK
		goto l
	}
	aJ = bK
	aL = bL
	aM = 0
	aO = t + 3
	af = aJ
	aK = aL
	R = aM
	aN = aO
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aK & 255
	bM = 0
	if base.B2i32(aP == bM)|base.B2i32(aP == 36) == bM {
		goto ai
	}
	bO = 0
	if base.B2i32(aP == bO)|base.B2i32(R == bO)|base.B2i32(uint32(r) < uint32(R)) != 0 {
		goto aj
	}
	f = R - 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bP) <= uint32(f) {
		j = bP
		goto a
	}
	h = f << 3
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = h + em
	en = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if en != 20 {
		t = af
		goto l
	}
	S = aN
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	aR = aQ - 32
	if uint32(aR) <= 16 {
		goto al
	}
am:
	if uint32((aQ-48)&255) <= 9 {
		goto an
	}
	aT = aQ
	ag = S
ao:
	if aT&255 != 46 {
		goto ap
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aU == 42 {
		goto g
	}
	bT = ag + 1
	if 9 < uint32((aU-48)&255) {
		g = bT
		ah = aU
		goto x
	}
	aV = bT
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = aV + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((bV-48)&255) < 10 {
		aV = bU
		goto aq
	}
	g = bU
	ah = bV
x:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 2
	switch ah&255 - 73 {
	case 0, 49:
		goto ar
	default:
		v = g
		w = ah
	case 3:
		goto as
	case 31:
		goto at
	case 33:
		goto au
	case 35:
		goto av
	case 43:
		goto aw
	}
e:
	switch w&255 - 69 {
	case 0, 1, 2, 32, 33, 34:
		goto ax
	default:
	case 14:
		goto ay
	case 19, 42, 48, 51:
		goto az
	case 30, 31, 36:
		goto h
	case 41:
		goto aA
	case 43:
		goto aB
	case 46:
		goto aC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cd) <= uint32(f) {
		j = cd
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eJ+h))) = 20
h:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ce) <= uint32(f) {
		j = ce
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+h)))
	if eL != 20 {
		t = v
		goto l
	}
	goto g
af:
	eM = m.G0
	ai = eM - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ai))) = ad
	m.StepsLeft = b - 1
	eN = Fn10873(m, 8584077, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = eN
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	goto g
ag:
	if bH != 0 {
		t = t + 1
		goto l
	}
	bI = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = bI
	aH = d7
	Q = bI
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aH) <= uint32(Q) {
		d1 = aH
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(d8+ae+4))) = d9
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aI) <= uint32(Q) {
		d1 = aI
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+ae)))
	switch eb {
	case 0, 1, 2, 3, 14, 15:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	case 6:
		goto aH
	case 7:
		goto aI
	case 8:
		goto aJ
	case 9:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = u
	bJ = Q + 1
	if r != bJ {
		ae = ae + 8
		aH = aI
		Q = bJ
		goto aD
	}
	goto aN
aE:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = ek + 4
	goto d
aM:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = ej + 4
	goto d
aJ:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = (ei+7)&-8 + 8
	goto d
aL:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = eh + 4
	goto d
aK:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = eg + 4
	goto d
aI:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = (ef+7)&-8 + 8
	goto d
aH:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = (ee+7)&-8 + 8
	goto d
aG:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = ed + 4
	goto d
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+208))
	u = ec + 4
	goto d
ai:
	bN = 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aJ = af + bN
	aL = el
	aM = base.I32_extend8_s(aK) + R*10 - 48
	aO = aN + bN
	af = aJ
	aK = aL
	R = aM
	aN = aO
	goto ah
aO:
	S = S + 1
	goto ak
al:
	if int32(1)<<(uint(aR)%32)&75777 != 0 {
		goto aO
	}
	if aR == 10 {
		goto g
	}
	goto am
an:
	aS = S
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bS = aS + 1
	if uint32((bR-48)&255) < 10 {
		aS = bS
		goto aP
	}
	aT = bR
	ag = bS
	goto ao
ap:
	g = ag
	ah = aT
	goto x
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b5) <= uint32(f) {
		j = b5
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eA+h))) = 6
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = g + 1
	w = eB
	goto e
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b4) <= uint32(f) {
		j = b4
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ey+h))) = 2
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = g + 1
	w = ez
	goto e
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b3) <= uint32(f) {
		j = b3
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+h))) = 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = g + 1
	w = ex
	goto e
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b0) <= uint32(f) {
		j = b0
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(et+h))) = 4
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b1 != 108 {
		goto aQ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b2) <= uint32(f) {
		j = b2
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eu+h))) = 6
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	v = g + 2
	w = ev
	goto e
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bZ) <= uint32(f) {
		j = bZ
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(er+h))) = 6
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = g + 1
	w = es
	goto e
at:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bW) <= uint32(f) {
		j = bW
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eo+h))) = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bX != 104 {
		goto aR
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bY) <= uint32(f) {
		j = bY
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ep+h))) = 14
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	v = g + 2
	w = eq
	goto e
aR:
	v = g + 1
	w = bX
	goto e
aQ:
	v = g + 1
	w = b1
	goto e
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cc) <= uint32(f) {
		j = cc
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eI+h))) = 10
	goto h
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cb) <= uint32(f) {
		j = cb
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eH+h))) = 9
	goto h
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ca) <= uint32(f) {
		j = ca
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eG+h))) = 20
	goto h
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b9) <= uint32(f) {
		j = b9
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+h))) = 11
	goto h
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b8) <= uint32(f) {
		j = b8
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eE+h))) = 8
	goto h
az:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b6) <= uint32(f) {
		j = b6
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = eC + h
	eD = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = eD | 1
	goto h
b:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC != dX {
		goto aS
	}
aT:
	m.G0 = c + 656
	m.StepsLeft = b
	return k
N:
	k = 1
	goto b
aU:
	k = 1
	goto b
y:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dW != 0 {
		H = bv
		aW = dW
		goto v
	}
	goto aU
O:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eO + cj
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	m.StepsLeft = b - 1
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, cj)
	a = m.M
	b = m.StepsLeft
	if eR != 0 {
		bv = ci
		goto y
	}
	k = 0
	goto b
P:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eS + ck
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	m.StepsLeft = b - 1
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, l0, ci, ck)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		bv = aX
		goto y
	}
	k = 0
	goto b
m:
	bf = 2
	bg = 1
	switch W&255 - 73 {
	case 0, 49:
		goto aV
	default:
		q = e
		x = bg
		y = W
		l = bf
	case 3:
		goto aW
	case 31:
		goto aX
	case 33:
		goto aY
	case 35:
		goto aZ
	case 43:
		goto a0
	}
f:
	X = 25925504
	cS = 10
	Y = y & 255
	cT = Y - 69
	switch cT {
	case 0, 1, 2, 32, 33, 34:
		goto a1
	default:
	case 14:
		n = d
		goto c
	case 19:
		goto a2
	case 30:
		goto a3
	case 31, 36:
		s = cS
		J = l
		z = X
		goto n
	case 41:
		goto a4
	case 42:
		goto a5
	case 43:
		cZ = 16
		c0 = X
		goto z
	case 46:
		goto a6
	case 48:
		goto a7
	case 51:
		goto a8
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fV + dK
	bq = 0
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	m.StepsLeft = b - 1
	fY = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8627206, dK)
	a = m.M
	b = m.StepsLeft
	if fY == bq {
		k = bq
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fZ + br
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	m.StepsLeft = b - 1
	f2 = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, l0, q-br, br)
	a = m.M
	b = m.StepsLeft
	if f2 == 0 {
		k = bq
		goto b
	}
	n = d
c:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dV != 0 {
		H = q
		ch = n
		aW = dV
		goto v
	}
	k = 1
	goto b
a9:
	e4 = *(*int32)(unsafe.Add(a, uint32(D)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	e = C + 2
	d = D + 4
	W = e5
	p = e4
	goto m
T:
	e2 = m.G0
	ao = e2 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5
	m.StepsLeft = b - 1
	e3 = Fn10873(m, 8584077, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = e3
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	co = aY
	aj = ch
	cp = aX
	goto U
S:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a1 = base.I32_extend8_s(a2) + a0*10 - 48
	a3 = eW
	a4 = T + 1
	a0 = a1
	a2 = a3
	T = a4
	goto R
ba:
	if I&2 != 0 {
		goto bb
	}
	ak = I
bc:
	if ak&1 != 0 {
		goto bd
	}
	al = ak
be:
	if V != 42 {
		goto bf
	}
	cC = aj + 4
	cD = B + 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 0 <= bc {
		C = cD
		D = cC
		am = cE
		o = bc
		i = al
		goto A
	}
	C = cD
	D = cC
	am = cE
	o = 0 - bc
	i = al&-10 | 1
A:
	if am&255 != 46 {
		goto bg
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if an == 42 {
		goto a9
	}
	cF = C + 1
	cG = 0
	if 9 < uint32((an-48)&255) {
		e = cF
		d = D
		W = an
		p = cG
		goto m
	}
	bd = cF
	cH = an
	cI = cG
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 10
	cK = 255
	cL = 48
	cM = cI*cJ + cH&cK - cL
	cN = bd + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32((be-cL)&cK) < uint32(cJ) {
		bd = cN
		cH = be
		cI = cM
		goto bh
	}
	e = cN
	d = D
	W = be
	p = cM
	goto m
w:
	goto ba
W:
	if a6 != 13 {
		goto w
	}
	a7 = I | 1
	goto X
Y:
	a8 = a7 | 2
	goto Z
aa:
	a9 = a8 | 4
	goto ab
ac:
	cq = a9 | 8
	goto ad
bb:
	ak = I & -5
	goto bc
bd:
	al = ak & -9
	goto be
bf:
	cr = 0
	if uint32((U-48)&255) <= 9 {
		goto bi
	}
	cz = B
	cA = U
	cB = cr
bj:
	C = cz
	D = aj
	am = cA
	o = cB
	i = al
	goto A
bi:
	ba = B
	cs = U
	ct = cr
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 10
	cv = 255
	cw = 48
	cx = ct*cu + cs&cv - cw
	cy = ba + 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((bb-cw)&cv) < uint32(cu) {
		ba = cy
		cs = bb
		ct = cx
		goto bk
	}
	cz = cy
	cA = bb
	cB = cx
	goto bj
bg:
	e = C
	d = D
	W = am
	p = -1
	goto m
aY:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = e + 1
	x = 0
	y = fb
	l = 6
	goto f
a0:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = e + 1
	x = bg
	y = fa
	l = bf
	goto f
aV:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = e + 1
	x = bg
	y = e9
	l = bf
	goto f
aZ:
	cQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cR != 108 {
		goto bl
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 2
	x = cQ
	y = e8
	l = 6
	goto f
aW:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = e + 1
	x = 0
	y = e7
	l = 6
	goto f
aX:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cO == 104 {
		e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		q = e + 2
		x = 0
		y = e6
		l = 14
		goto f
	}
	cP = 0
	q = e + 1
	x = cP
	y = cO
	l = cP
	goto f
bl:
	q = e + 1
	x = cQ
	y = cR
	l = 4
	goto f
i:
	dR = d + 4
	if A|p == 0 {
		goto bm
	}
	if A != 0 {
		goto bn
	}
	f7 = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+307)) = uint8(f7)
	dT = 1
	dU = cg
bo:
	m.StepsLeft = b - 1
	f8 = Fn10905(m, l0, dU, dT, o, p, J, F)
	a = m.M
	b = m.StepsLeft
	if f8 != 0 {
		n = dR
		goto c
	}
	k = 0
	goto b
o:
	dQ = 0 - ax
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = dQ
	A = dQ
	F = i | 16
	goto i
B:
	m.StepsLeft = b - 1
	f4 = Fn10905(m, l0, dM, dN, o, p, dO, dP)
	a = m.M
	b = m.StepsLeft
	if f4 != 0 {
		n = dL
		goto c
	}
	k = 0
	goto b
bp:
	k = 0
	goto b
bq:
	f3 = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+307)) = uint8(f3)
	dL = av
	dM = cg
	dN = 1
	dO = au
	dP = i
	goto B
a4:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bp
	dJ = d + 4
	if bp == 0 {
		n = dJ
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	n = dJ
	goto c
a6:
	if x == 0 {
		n = d
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bm
	dy = 0
	fF = m.G0
	L = fF - 16
	m.G0 = L
	if p == dy {
		goto br
	}
	if bm != 0 {
		goto bs
	}
	aw = 8593826
bt:
	m.StepsLeft = b - 1
	dz = Fn1010(m, aw, 0, p)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto bu
	}
	N = p
bv:
	if N < 0 {
		E = dy
		goto j
	}
	fG = 32
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(fG)
	dA = i & 1
	dB = o - N
	if dA|base.B2i32(dB <= 0) != 0 {
		bn = dB
		goto C
	}
	if 8 <= uint32(i) {
		goto bw
	}
bx:
	dC = o - N + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = dC - 1
	if dD <= 0 {
		bn = -1
		goto C
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fI + dE
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	m.StepsLeft = b - 1
	fL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, l0, L+15, dE)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		dC = dD
		goto by
	}
	E = 0
j:
	m.G0 = L + 16
	if E != 0 {
		goto bz
	}
	k = 0
	goto b
a3:
	dn = i & 1
	if dn != 0 {
		dt = o
		goto D
	}
	do = 1
	if 0 < o {
		goto bA
	}
	dp = o
bB:
	dq = o + do
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = dq - 1
	if dr < 2 {
		dt = dp - 1
		goto D
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fs + ds
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	m.StepsLeft = b - 1
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8629913, ds)
	a = m.M
	b = m.StepsLeft
	if fv != 0 {
		dq = dr
		goto bC
	}
	k = 0
	goto b
a1:
	de = (d + 7) & -8
	O = *(*float64)(unsafe.Add(a, uint32(de)))
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+644)) = 4
	fh = base.B2i32(uint32(Y-97) < 26)
	if uint32(Y-97) < 26 {
		goto bD
	}
	df = 69
bE:
	*(*uint8)(unsafe.Add(a, uint32(c)+632)) = uint8(df)
	if uint32(Y-97) < 26 {
		goto bF
	}
	dg = 8555919
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+628)) = dg
	if uint32(Y-97) < 26 {
		goto bH
	}
	dh = 8561165
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = 25
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+636)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 411
	fi = base.B2i32(base.I64_reinterpret_f64(O) < aE)
	if base.I64_reinterpret_f64(O) < aE {
		goto bJ
	}
	ac = O
bK:
	Z = 0
	if p < Z {
		goto bL
	}
	K = p
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = c + 208
	switch cT {
	case 0, 32:
		goto bN
	case 1, 33:
		goto bO
	case 2, 34:
		goto bP
	default:
		aa = Z
	}
p:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if 0 <= dm {
		goto bQ
	}
bR:
	if aa != 0 {
		goto bS
	}
	k = 0
	goto b
E:
	bA = base.I64_extend_i32_u(da)
	bi = 0
	aD = d3
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = base.I64_div_u_s(aD, bA)
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(dd+base.I32_wrap_i64(aD-d4*bA)))))
	*(*uint8)(unsafe.Add(a, uint32(bi+c+307))) = uint8(fg)
	bj = bi - 1
	if base.B2i32(uint64(aD) < uint64(bA)) == 0 {
		bi = bj
		aD = d4
		goto bT
	}
	dL = c9
	dM = bj + c + 308
	dN = 0 - bj
	dO = db
	dP = dc
	goto B
F:
	if p|base.B2i32(aC != 0) == 0 {
		goto bU
	}
	if aC == 0 {
		goto bq
	}
	c9 = av
	da = c7
	db = au
	dc = i
	dd = c8
	d3 = aC
	goto E
G:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bz
	au = c6
	av = c3
	c7 = c4
	c8 = c5
	aC = bz
	goto F
bV:
	c1 = 7
	c2 = (d + c1) & -8
	ge = *(*int64)(unsafe.Add(a, uint32(c2)))
	c3 = c2 + 8
	c4 = s
	c5 = z
	bz = ge
	c6 = c1
	goto G
z:
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	c3 = d + 4
	c4 = cZ
	c5 = c0
	bz = gd
	c6 = 11
	goto G
n:
	switch J {
	case 0:
		goto bW
	case 1:
		goto bX
	case 2:
		goto bY
	case 3, 5:
		goto bZ
	case 4:
		goto b0
	case 6:
		goto b1
	case 7:
		goto bV
	default:
		n = d
		goto c
	case 11:
		cZ = s
		c0 = z
		goto z
	case 14:
		goto b2
	case 15:
		goto b3
	}
H:
	s = 16
	J = cV
	z = cU
	goto n
a2:
	cU = 25925536
	cV = l | 1
	goto H
a8:
	cU = X
	cV = l | 1
	goto H
a7:
	s = cS
	J = l | 1
	z = X
	goto n
a5:
	s = 8
	J = l | 1
	z = X
	goto n
b1:
	cW = (d + 7) & -8
	aB = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aB
	cX = cW + 8
	cY = 6
	if 0 <= aB {
		goto b4
	}
	d2 = 0 - aB
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = d2
	c9 = cX
	da = s
	db = cY
	dc = i | 16
	dd = z
	d3 = d2
	goto E
q:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = at
	A = at
	F = i
	goto i
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	at = fe
	goto q
b0:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = as
	if as < 0 {
		ax = as
		goto o
	}
	A = as
	F = i
	goto i
bY:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ar
	if ar < 0 {
		ax = ar
		goto o
	}
	A = ar
	F = i
	goto i
bX:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	at = fd
	goto q
bW:
	aq = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aq
	if aq < 0 {
		ax = aq
		goto o
	}
	A = aq
	F = i
	goto i
b3:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = fc
	goto q
b2:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ap
	if 0 <= ap {
		A = ap
		F = i
		goto i
	}
	ax = ap
	goto o
b4:
	au = cY
	av = cX
	c7 = s
	c8 = z
	aC = aB
	goto F
bU:
	bh = 0
	m.StepsLeft = b - 1
	ff = Fn10905(m, l0, 8637602, bh, o, bh, au, i)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		n = av
		goto c
	}
	k = bh
	goto b
bD:
	df = 101
	goto bE
bF:
	dg = 8477138
	goto bG
bH:
	dh = 8497340
	goto bI
bJ:
	ac = base.F64_abs(O)
	goto bK
bL:
	K = 6
	goto bM
r:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+204))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+196))
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(dk+fm))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = -1
	fo = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if base.I64_reinterpret_f64(O) < aE {
		goto b5
	}
	bk = i
b6:
	if base.F64_lt(ac, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b7
	}
	dl = bk & 23
b8:
	m.StepsLeft = b - 1
	fp = Fn10905(m, l0, fo, dk, o, K, 8, dl)
	a = m.M
	b = m.StepsLeft
	aa = fp
	goto p
bP:
	di = 1
	if uint32(K) <= uint32(di) {
		goto b9
	}
	dj = K
ca:
	m.StepsLeft = b - 1
	fl = Fn10890(m, c+620, ac, dj, c+196)
	a = m.M
	b = m.StepsLeft
	if fl == 0 {
		aa = Z
		goto p
	}
	goto r
bO:
	m.StepsLeft = b - 1
	fk = Fn10888(m, c+620, ac, K, c+196)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		goto r
	}
	aa = Z
	goto p
bN:
	m.StepsLeft = b - 1
	fj = Fn10889(m, c+620, ac, K, c+196)
	a = m.M
	b = m.StepsLeft
	if fj != 0 {
		goto r
	}
	aa = Z
	goto p
b9:
	dj = di
	goto ca
b5:
	bk = i | 16
	goto b6
b7:
	dl = bk
	goto b8
bQ:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+196))
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(fq+dm))) = uint8(fr)
	goto bR
bS:
	n = de + 8
	goto c
D:
	switch l {
	case 0, 2:
		goto cb
	default:
		bl = d
	}
cc:
	if dn == 0 {
		n = bl
		goto c
	}
	dv = dt + 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = dv - 1
	if dw < 2 {
		n = bl
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fB + dx
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	m.StepsLeft = b - 1
	fE = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, l0, 8629913, dx)
	a = m.M
	b = m.StepsLeft
	if fE != 0 {
		dv = dw
		goto cd
	}
	k = 0
	goto b
bA:
	dp = do
	goto bB
cb:
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx + du
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(fw)
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	m.StepsLeft = b - 1
	fA = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+184, du)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		goto bp
	}
	bl = d + 4
	goto cc
br:
	E = 1
	goto j
bs:
	aw = bm
	goto bt
bu:
	N = dz - aw
	goto bv
C:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fM + N
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	m.StepsLeft = b - 1
	fP = m.T0[fO].(func(*base.Module, int32, int32, int32) int32)(m, l0, aw, N)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		goto ce
	}
	dF = 0
	if base.B2i32(dA == dF)|base.B2i32(bn <= dF) != 0 {
		E = 1
		goto j
	}
	dG = bn + 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = dG - 1
	dH = base.B2i32(bo <= 0)
	if bo <= 0 {
		E = dH
		goto j
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fQ + dI
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	m.StepsLeft = b - 1
	fT = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, l0, L+15, dI)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		dG = bo
		goto cf
	}
	E = dH
	goto j
bw:
	fH = 48
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(fH)
	goto bx
ce:
	E = 0
	goto j
bz:
	n = d + 4
	goto c
bm:
	bs = 0
	m.StepsLeft = b - 1
	f5 = Fn10905(m, l0, 8637602, bs, o, bs, J, F)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		n = dR
		goto c
	}
	k = bs
	goto b
bn:
	ay = A
	bt = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = base.I32_div_u_s(ay, s)
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+(ay-dS*s)))))
	*(*uint8)(unsafe.Add(a, uint32(c+bt+307))) = uint8(f6)
	bu = bt - 1
	if base.B2i32(uint32(ay) < uint32(s)) == 0 {
		ay = dS
		bt = bu
		goto cg
	}
	dT = 0 - bu
	dU = c + bu + 308
	goto bo
aS:
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto aT
K:
	if by&255 == 36 {
		goto ch
	}
	dY = 0
	if r == dY {
		r = dY
		P = ab
		aF = 1
		goto k
	}
	goto g
ch:
	if aF != 0 {
		goto L
	}
	r = r + 1
	P = ab
	aF = 0
	goto k
}
func Fn11065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var o uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bb, aa, P, gf, c, gg, w, c9, da, D, Q, gh, ab, gi, gj int32
	var gk, bc, E, db, gl, gm, bd, ac, be, ad, dc, gn, gp, dd, gq, de int32
	var gr, bf, df, dg, dh, gs, di, dj, ae, gt, gu, gv, gw, af, x, dk int32
	var gx, ag, gy, gz, dl, gA, gB, gC, gD, gE, gF, gG, gH, gI, R, dm int32
	var gJ, dn, do, ah, gK, gL, gM, bg, dp, dq, dr, gN, S, bh, ds, dt int32
	var du, dv, bi, dw, ai, gO, gP, gQ, dx, gR, gS, y, gT, bj, dy, gU int32
	var gV, dz, gW, gX, gY, aj, q, dA, ak, bk, gZ, d, g0, g1, dB, g2 int32
	var dC, bl, al, g3, h, g4, am, g5, dD, dE, dF, g6, g7, g8, bm, g9 int32
	var ha, hb, hc, hd, dG, an, dH, bn, he, hf, hg, hh, bo, bp, ao, hi int32
	var dI, dJ, dK, f, dL, hj, dM, hk, dN, j, bq, br, ap, dO, hl, dP int32
	var dQ, aq, hm, dR, dS, dT, dU, bs, bt, bu, bv, bw, hn, bx, ar, ho int32
	var by, bz, F, hp, bA, as, dV, l, G, hq, at, hr, au, hs, ht, hu int32
	var bB, bC, dW, dX, av, dY, hv, hw, hx, T, bD, aw, dZ, hy, d0, d1 int32
	var ax, hz, d2, d3, d4, d5, bE, bF, bG, bH, bI, hA, bJ, ay, hB, bK int32
	var bL, bM, hC, hD, hE, d6, bN, az, d7, hF, d8, d9, aA, hG, ea, eb int32
	var ec, ed, bO, bP, bQ, bR, bS, hH, bT, aB, hI, bU, bV, bW, ee, hJ int32
	var hK, hL, hM, aC, ef, hN, hO, hP, H, s, bX, aD, eg, hQ, eh, ei int32
	var aE, hR, ej, ek, el, em, bY, bZ, b0, b1, b2, hS, b3, aF, hT, b4 int32
	var b5, hU, en, b6, eo, hV, hW, hX, hY, ep, hZ, eq, er, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, U, ih, ii int32
	var b7, es, ij, et, aG, eu, ik, il, ev, im, ew, in, ex, ey, io, ez int32
	var eA, ip, eB, iq, aH, ir, is, it, eC, b8, iu, iv, I, eD, eE, b9 int32
	var iw, ca, ix, iy, iz, iA, eF, iB, iC, z, iD, cb, eG, iE, iF, eH int32
	var iG, iH, iI, aI, r, eI, aJ, cc, iJ, e, iK, iL, eJ, iM, eK, cd int32
	var aK, iN, i, iO, aL, iP, eL, eM, eN, iQ, iR, iS, ce, iT, iU, iV int32
	var iW, iX, eO, aM, eP, cf, iY, iZ, i0, i1, cg, ch, aN, i2, eQ, eR int32
	var eS, g, eT, i3, eU, eV, k, ci, cj, aO, eW, i4, eX, eY, aP, i5 int32
	var eZ, e0, e1, e2, ck, cl, cm, cn, co, i6, cp, aQ, i7, cq, cr, J int32
	var i8, cs, aR, e3, n, K, i9, aS, ja, aT, jb, jc, jd, ct, cu, e4 int32
	var e5, aU, e6, je, jf, jg, V, cv, aV, e7, jh, e8, e9, aW, ji, fa int32
	var fb, fc, fd, cw, cx, cy, cz, cA, jj, cB, aX, jk, cC, cD, cE, jl int32
	var jm, jn, fe, cF, aY, ff, jo, fg, fh, aZ, jp, fi, fj, fk, fl, cG int32
	var cH, cI, cJ, cK, jq, cL, a0, jr, cM, cN, cO, fm, js, jt, ju, jv int32
	var a1, fn, jw, jx, jy, L, t, cP, a2, fo, jz, fp, fq, a3, jA, fr int32
	var fs, ft, fu, cQ, cR, cS, cT, cU, jB, cV, a4, jC, cW, cX, jD, fv int32
	var cY, fw, jE, jF, jG, jH, fx, jI, fy, fz, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, W, jZ, j0, cZ, fA, j1 int32
	var fB, a5, fC, j2, j3, fD, fE, j4, fF, fG, j5, fH, fI, j6, fJ, j7 int32
	var a6, j8, j9, ka, fK, c0, kb, kc, c1, kd, ke, fL, fM, fN, u, kf int32
	var kg, v, kh, fO, fP, ki, kj, fQ, kk, kl, fR, km, kn, ko, kp, c2 int32
	var kq, kr, fS, ks, fT, kt, fU, fV, ku, kv, fW, kw, kx, fX, ky, kz int32
	var kA, kB, c3, kC, kD, fY, kE int32
	var fZ, f0, A, c4, a7, a8, kF, X, f1, Y, a9, f2, f3, f4, kG, kH int64
	var kI, kJ, kK, f5, f6, kL, c5, f7, c6, Z, ba, f8, f9, ga, kM, kN int64
	var kO, kP, kQ, kR, kS, gb int64
	var kT, B, gc, C, gd, kU, N, c7, ge, kV, O, c8 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ho, hu, hx, hB, hE, hI, hM, hP, hT, i7, jd, jg, jk, jn, jr, jv
	_, _, _, _, _, _ = jy, jC, kq, ks, kC, kE
	p = 0
	if uint32(l1) <= 1 {
		goto as
	}
	bb = l2 + 24
at:
	if uint32(l1) <= 2 {
		goto au
	}
	aa = l2 + 32
av:
	if uint32(l1) <= 3 {
		goto aw
	}
	P = l2 + 40
ax:
	gf = m.G0
	c = gf - 96
	m.G0 = c
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	w = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gg
	if l1 != 0 {
		goto ay
	}
	c9 = 8637704
az:
	fZ = *(*int64)(unsafe.Add(a, uint32(c9)))
	da = c + 32
	if fZ&-4294967296 != -498216206336 {
		goto o
	}
	D = base.I32_wrap_i64(fZ)
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	gh = *(*int32)(unsafe.Add(a, uint32(Q)))
	ab = *(*int32)(unsafe.Add(a, uint32(gh)))
	if base.B2i32(25493792 <= uint32(ab))&base.B2i32(uint32(ab) < 25494656) != 0 {
		ad = D
		dc = Q
		goto O
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if gi&48 != 0 {
		bd = D
		ac = ab
		be = Q
		goto P
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk != 25437567 {
		bd = D
		ac = ab
		be = Q
		goto P
	}
	bc = D
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn5120(m, bc)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto aB
	}
aC:
	if E == 0 {
		goto aD
	}
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	gl = *(*int32)(unsafe.Add(a, uint32(db)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	bd = E
	ac = gm
	be = db
P:
	if uint32(ac) < 25493792 {
		goto o
	}
	if uint32(ac) < 25494656 {
		ad = bd
		dc = be
		goto O
	}
o:
	dj = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, dj)
	a = m.M
	b = m.StepsLeft
	ae = dj
p:
	if ae == 0 {
		u = p
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu-16))))
	if gv&8 == 0 {
		goto aE
	}
	gw = m.G0
	af = gw - 16
	m.G0 = af
	x = *(*int32)(unsafe.Add(a, uint32(da)))
	dk = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if dk != 0 {
		R = dk
		goto j
	}
	m.StepsLeft = b - 1
	gx = Fn5319(m, x)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto aF
	}
	ag = 0
	gy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy-16))))
	if gz&8 == ag {
		R = ag
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x+16)))
	gA = *(*int32)(unsafe.Add(a, uint32(dl)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gC != 25489056 {
		R = ag
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(x+48)))
	if gD == 0 {
		R = ag
		goto j
	}
	gE = *(*int32)(unsafe.Add(a, uint32(dl+16)))
	gF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gE)+8))))
	gG = *(*int32)(unsafe.Add(a, uint32(x+32)))
	m.StepsLeft = b - 1
	gH = Fn5317(m, x)
	a = m.M
	b = m.StepsLeft
	gI = base.I32_div_u_s(gF-gG, gH)
	R = gI
j:
	A = *(*int64)(unsafe.Add(a, uint32(bb)))
	if A&-2147483648 == -541165879296 {
		goto aG
	}
	c4 = A & -4294967296
	if c4 == -523986010112 {
		a7 = 0
		goto q
	}
	if c4 == -541165879296 {
		C = base.F64_convert_i32_s(base.I32_wrap_i64(A))
		goto k
	}
	if uint64(A) < 18446743528248705024 {
		goto aH
	}
	if c4 != -489626271744 {
		goto Q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A))))
	if dm&2048 == 0 {
		goto Q
	}
	C = base.F64_convert_i32_u(int32(uint32(dm) >> 16))
k:
	if base.F64_lt(C, float64(0))|base.F64_ge(C, float64(9.007199254740992e+15)) == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
aJ:
	ah = 0
r:
	m.G0 = af + 16
	if ah == 0 {
		u = p
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	bg = *(*int32)(unsafe.Add(a, uint32(gM)))
	dp = 25494368
	if uint32(bg) < uint32(dp) {
		goto aK
	}
	dq = dp
aL:
	if uint32(bg) < 25494080 {
		goto aM
	}
	dr = dq
aN:
	if bg-dr == 96 {
		goto aO
	}
	m.StepsLeft = b - 1
	I = Fn5385(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	eD = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eE
	if I != 0 {
		goto aP
	}
	fL = eE
	fM = p
	fN = eD
aQ:
	*(*int32)(unsafe.Add(a, uint32(fN))) = fL
	u = fM
c:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	m.G0 = c + 96
	m.StepsLeft = b
	return u
as:
	bb = 8637704
	goto at
au:
	aa = 8637704
	goto av
aw:
	P = 8637704
	goto ax
R:
	kt = m.G1
	fU = 40
	*(*int32)(unsafe.Add(a, uint32(kt+fU))) = fT
	fV = 8530256
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku+fU)))
	m.StepsLeft = b - 1
	fW = Fn927(m, kv)
	a = m.M
	b = m.StepsLeft
	kw = *(*int32)(unsafe.Add(a, _consts[52]))
	if kw < 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	kx = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fX = kx
aS:
	ky = *(*int32)(unsafe.Add(a, _consts[53]))
	kz = *(*int32)(unsafe.Add(a, _consts[54]))
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if kA == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	kB = Fn1018(m, fV)
	a = m.M
	b = m.StepsLeft
	c3 = 25925896
	m.StepsLeft = b - 1
	kC = Fn985(m, fV, kB, 1, c3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, c3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, c3)
	a = m.M
	b = m.StepsLeft
aT:
	m.StepsLeft = b - 1
	kD = Fn1018(m, fW)
	a = m.M
	b = m.StepsLeft
	fY = 25925896
	m.StepsLeft = b - 1
	kE = Fn985(m, fW, kD, 1, fY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = kz
	*(*int32)(unsafe.Add(a, _consts[53])) = ky
	if base.B2i32(fX == 0) == 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
a:
	kh = m.G1
	fO = 40
	*(*int32)(unsafe.Add(a, uint32(kh+fO))) = v
	fP = 8530192
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki+fO)))
	m.StepsLeft = b - 1
	fQ = Fn927(m, kj)
	a = m.M
	b = m.StepsLeft
	kk = *(*int32)(unsafe.Add(a, _consts[52]))
	if kk < 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	kl = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fR = kl
aX:
	km = *(*int32)(unsafe.Add(a, _consts[53]))
	kn = *(*int32)(unsafe.Add(a, _consts[54]))
	ko = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ko == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	kp = Fn1018(m, fP)
	a = m.M
	b = m.StepsLeft
	c2 = 25925896
	m.StepsLeft = b - 1
	kq = Fn985(m, fP, kp, 1, c2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, c2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, c2)
	a = m.M
	b = m.StepsLeft
aY:
	m.StepsLeft = b - 1
	kr = Fn1018(m, fQ)
	a = m.M
	b = m.StepsLeft
	fS = 25925896
	m.StepsLeft = b - 1
	ks = Fn985(m, fQ, kr, 1, fS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = kn
	*(*int32)(unsafe.Add(a, _consts[53])) = km
	if base.B2i32(fR == 0) == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	c9 = l2 + 16
	goto az
aD:
	di = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, di)
	a = m.M
	b = m.StepsLeft
	ae = di
	goto p
O:
	gn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn-16))))
	if gp&8 != 0 {
		goto l
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(ad+16)))
	if f0&-4294967296 == -515396075520 {
		goto l
	}
	dd = base.I32_wrap_i64(f0)
	if dd == 0 {
		goto l
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dd+40))))
	if gq&8 == 0 {
		goto l
	}
	de = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, de)
	a = m.M
	b = m.StepsLeft
	ae = de
	goto p
aB:
	if bc != E {
		bc = E
		goto aA
	}
	goto aC
l:
	gr = *(*int32)(unsafe.Add(a, uint32(dc)))
	bf = *(*int32)(unsafe.Add(a, uint32(gr)))
	df = 25494368
	if uint32(bf) < uint32(df) {
		goto a1
	}
	dg = df
a2:
	if uint32(bf) < 25494080 {
		goto a3
	}
	dh = dg
a4:
	gs = base.I32_div_s(bf-dh, int32(24))
	switch gs - 4 {
	case 0, 5:
		goto a5
	default:
		goto o
	}
a1:
	dg = 25494080
	goto a2
a3:
	dh = 25493792
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(da))) = ad
	ae = 1
	goto p
aE:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 636, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = p
	goto c
aF:
	do = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, do)
	a = m.M
	b = m.StepsLeft
	ah = do
	goto r
q:
	if uint64(base.I64_extend_i32_u(R)) <= uint64(a7) {
		goto a6
	}
	*(*uint32)(unsafe.Add(a, uint32(c+20))) = uint32(a7)
	ah = 1
	goto r
aG:
	a7 = A & 2147483647
	goto q
aI:
	a7 = base.I64_trunc_sat_f64_u(C)
	goto q
aH:
	B = base.F64_reinterpret_i64(A)
a7:
	if base.F64_eq(B, float64(0)) != 0 {
		C = float64(0)
		goto k
	}
	if base.F64_eq(B, B) != 0 {
		goto a8
	}
	gc = float64(0)
a9:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(B)&9223372036854775807) {
		C = gc
		goto k
	}
	C = base.F64_add(base.F64_trunc(B), float64(0))
	goto k
Q:
	m.StepsLeft = b - 1
	gJ = Fn1672(m, l0, bb, af+8)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto aJ
	}
	kT = *(*float64)(unsafe.Add(a, uint32(af)+8))
	B = kT
	goto a7
a8:
	gc = B
	goto a9
a6:
	dn = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, dn)
	a = m.M
	b = m.StepsLeft
	ah = dn
	goto r
aK:
	dq = 25494080
	goto aL
aM:
	dr = 25493792
	goto aN
aO:
	a8 = *(*int64)(unsafe.Add(a, uint32(aa)))
	if a8&-4294967296 == -541165879296 {
		goto ba
	}
	if 18446743528248705024 <= uint64(a8) {
		goto bb
	}
	X = a8
bc:
	S = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if base.B2i32(uint32(S) < 1023)|base.B2i32(1106 < uint32(S)) != 0 {
		ai = 0
		goto S
	}
	bh = (S - 1023) & 65535
	ds = 52
	if 1076 <= uint32(S) {
		goto bd
	}
	f1 = int64(uint64(X) >> (uint(base.I64_extend_i32_u(ds-bh)) % 64))
be:
	dt = base.I32_wrap_i64(f1)
	du = 1
	dv = du << (uint(bh) % 32)
	if uint32(S) < 1055 {
		goto bf
	}
	bi = dt
bg:
	if X < 0 {
		goto bh
	}
	dw = bi
bi:
	ai = dw
S:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(gP)
	Y = *(*int64)(unsafe.Add(a, uint32(P)))
	if Y&-4294967296 == -523986010112 {
		goto s
	}
	if uint64(Y) <= 18446743536838639615 {
		goto bj
	}
	m.StepsLeft = b - 1
	gQ = Fn1672(m, l0, P, c - -64)
	a = m.M
	b = m.StepsLeft
	if gQ == 0 {
		goto bk
	}
	kU = *(*float64)(unsafe.Add(a, uint32(c)+64))
	N = kU
bl:
	if base.F64_ne(N, N) != 0 {
		goto s
	}
	if base.F64_lt(N, float64(0)) != 0 {
		a9 = 0
		goto t
	}
	if base.F64_eq(base.F64_abs(N), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	c7 = base.F64_mul(N, float64(1e+06))
	if base.F64_ge(c7, float64(9.223372036854776e+18)) != 0 {
		a9 = 9223372036854775807
		goto t
	}
	if base.F64_le(c7, float64(-9.223372036854776e+18)) != 0 {
		a9 = int64(-9223372036854775807 - 1)
		goto t
	}
	a9 = base.I64_trunc_sat_f64_s(c7)
t:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+57)) = dx
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(gR)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a9
s:
	if l3 != 0 {
		goto T
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1272)))
	if gS != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 637, 0, 1)
	a = m.M
	b = m.StepsLeft
	u = p
	goto c
ba:
	ai = base.I32_wrap_i64(a8)
	goto S
bb:
	m.StepsLeft = b - 1
	gN = Fn1672(m, l0, aa, c - -64)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		u = p
		goto c
	}
	kF = *(*int64)(unsafe.Add(a, uint32(c)+64))
	X = kF
	goto bc
bd:
	f1 = X << (uint(base.I64_extend_i32_u(bh-ds)) % 64)
	goto be
bf:
	bi = int32(int64(dt&(dv-du)) + int64(dv))
	goto bg
bh:
	dw = 0 - bi
	goto bi
bk:
	u = p
	goto c
bj:
	if uint64(Y) < 18446743528248705024 {
		goto bm
	}
	gd = base.F64_convert_i32_s(base.I32_wrap_i64(Y))
bn:
	N = gd
	goto bl
bm:
	gd = base.F64_reinterpret_i64(Y)
	goto bn
T:
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f2 = *(*int64)(unsafe.Add(a, uint32(y+16)))
	gT = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gT
	if f2&-4294967296 != -515396075520 {
		goto bo
	}
	bj = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	dy = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if dy != 0 {
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU-16))))
	if gV&8 != 0 {
		goto d
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if f3&-4294967296 == -515396075520 {
		goto d
	}
	dz = base.I32_wrap_i64(f3)
	if dz == 0 {
		goto d
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(dz+40)))
	if f4&8 != 0 {
		goto b
	}
	if f4&16 == 0 {
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if gW != 0 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y+56)))
	if gX != 0 {
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(y - -64)))
	if gY != 0 {
		goto b
	}
d:
	aj = gO<<2 + dy
	q = *(*int32)(unsafe.Add(a, uint32(bj+16)))
	if l3 != 0 {
		goto bq
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(et)
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[57]))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	m.StepsLeft = b - 1
	eu = Fn1044(m, aG)
	a = m.M
	b = m.StepsLeft
	if eu != 0 {
		goto br
	}
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(il)
	if ij != 0 {
		goto bs
	}
	ev = 24
bt:
	im = *(*int32)(unsafe.Add(a, uint32(q+ev+aj&-4)))
	if ai != im {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q + 12
	ex = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ex
	ey = c - -64
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ey
	m.StepsLeft = b - 1
	io = Fn1214(m, l0+1264, l0, c+8, c+48)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ez != 0 {
		goto bv
	}
bw:
	m.StepsLeft = b - 1
	eB = Fn1046(m, aG)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		goto bx
	}
	switch io - 1 {
	case 0:
		aH = 1284
		goto m
	case 1:
		goto by
	case 2:
		goto bz
	default:
		b8 = p
	}
U:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	u = b8
	goto c
bo:
	bj = base.I32_wrap_i64(f2)
	goto bp
V:
	*(*int64)(unsafe.Add(a, uint32(l2))) = f5 | base.I64_extend_i32_u(eC)
	b8 = 1
	goto U
bq:
	dA = 48
	ak = c + dA
	bk = 0
	gZ = m.G0
	d = gZ - dA
	m.G0 = d
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+88))
	if g1 == bk {
		goto bA
	}
	al = 0
	g3 = m.G0
	h = g3 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = al
	g4 = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(g4)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	m.StepsLeft = b - 1
	am = Fn6851(m, l0, 25380976, 8637760, h+16)
	a = m.M
	b = m.StepsLeft
	if am == al {
		goto bB
	}
	dD = am + 16
	*(*int64)(unsafe.Add(a, uint32(dD))) = -541165879296
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if dE&512 != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g8
	bn = dD
bE:
	he = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = base.I64_extend_i32_u(al|he) | -541165879288
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = hg
	bp = hf
	ao = hh
W:
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hi
	if ao == 0 {
		U = bk
		goto h
	}
	dI = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dI
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4294967296
	dJ = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dJ
	m.StepsLeft = b - 1
	dK = Fn1044(m, dI)
	a = m.M
	b = m.StepsLeft
	if dK != 0 {
		es = dK
		goto X
	}
	f = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[57]))))
	m.StepsLeft = b - 1
	dL = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		es = dL
		goto X
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if hj != 0 {
		goto bF
	}
	dM = 24
bG:
	hk = *(*int32)(unsafe.Add(a, uint32(q+dM+aj&-4)))
	if ai != hk {
		bq = 1
		goto Y
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if dN == 0 {
		goto Z
	}
	kG = *(*int64)(unsafe.Add(a, uint32(ak)))
	if base.B2i32(kG == 0) == 0 {
		goto Z
	}
	bq = 3
Y:
	br = 0
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	dO = ap & 128
	hl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dP = ap & 15
	if dP == br {
		bt = br
		bu = br
		goto u
	}
	dQ = m.G1
	aq = dQ + 52
	hm = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hm != dR&1073741823 {
		by = 63
		goto v
	}
	if ap&3 != 1 {
		goto aa
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dS == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dS - 1
	bz = 0
bH:
	if bz == 0 {
		H = bq
		goto e
	}
	v = bz
	goto a
bI:
	if b7 != 0 {
		eC = b7
		f5 = -498216206336
		goto V
	}
	b8 = 0
	goto U
X:
	fT = es
	goto R
ab:
	m.G0 = d + 48
	goto bI
bA:
	dB = 0
	g2 = m.G0
	dC = 16
	bl = g2 - dC
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dB
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8581953, 1, dB)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + dC
	b7 = bk
	goto ab
bB:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	bo = g5
	bp = l0 + 12
	ao = al
	goto W
w:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = am
	bm = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bm
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g9
	m.StepsLeft = b - 1
	ha = Fn1962(m, l0, h+24)
	a = m.M
	b = m.StepsLeft
	hb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	dG = 0
	if ha != 0 {
		goto bJ
	}
	an = dG
bK:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bm
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dH
	if an == 0 {
		bo = dH
		bp = bm
		ao = dG
		goto W
	}
	bn = an + 16
	goto bE
bC:
	if dE&1024 == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+832)))
	if g6&1 != 0 {
		goto w
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+961)))
	if g7 != 0 {
		goto w
	}
	goto bD
bJ:
	an = hb
	goto bK
h:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	b7 = U
	goto ab
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bX = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	eg = aD & 128
	hQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eh = aD & 15
	if eh == bX {
		bZ = bX
		b0 = bX
		goto x
	}
	ei = m.G1
	aE = ei + 52
	hR = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hR != ej&1073741823 {
		b4 = 63
		goto y
	}
	if aD&3 != 1 {
		goto ac
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ek == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ek - 1
	b5 = 0
bL:
	if b5 != 0 {
		v = b5
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if hU != 0 {
		goto bM
	}
bN:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dJ != er {
		goto bO
	}
bP:
	switch H {
	case 0:
		U = eq
		goto h
	case 1:
		goto bQ
	default:
	case 3:
		goto bR
	}
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = kK | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 52
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ic
	m.StepsLeft = b - 1
	id = Fn1215(m, l0, 1, d+32)
	a = m.M
	b = m.StepsLeft
	ie = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	U = id
	goto h
bS:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25455728
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(F)
	hp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hp
	bA = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bA
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as + 3816
	dV = *(*int32)(unsafe.Add(a, uint32(as)+3820))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(dV))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+3820)) = bA
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 25356784
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(F)
	m.StepsLeft = b - 1
	l = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if l == F {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = j
	if dN != 0 {
		goto bU
	}
	at = F
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	m.StepsLeft = b - 1
	hr = Fn5420(m, l0, d+20)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if au != 0 {
		goto bW
	}
bX:
	if hr != 0 {
		goto bY
	}
	bB = 0
	bC = at
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if dW != 0 {
		goto b0
	}
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if dX != 0 {
		goto b2
	}
b3:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		T = bC
		goto b4
	}
	av = bB
	dY = bC
b5:
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	m.StepsLeft = b - 1
	hx = m.T0[hw].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	T = dY
b4:
	bD = 0
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	dZ = aw & 128
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d0 = aw & 15
	if d0 == bD {
		bF = bD
		bG = bD
		goto z
	}
	d1 = m.G1
	ax = d1 + 52
	hz = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hz != d2&1073741823 {
		bK = 63
		goto A
	}
	if aw&3 != 1 {
		goto ad
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if d3 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d3 - 1
	bL = 0
b6:
	if bL != 0 {
		v = bL
		goto a
	}
	bM = 0
	if T == bM {
		H = bM
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(T)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	m.StepsLeft = b - 1
	hE = m.T0[hD].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	H = bM
	goto e
bF:
	dM = 96
	goto bG
Z:
	m.StepsLeft = b - 1
	j = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = 0
	goto Y
v:
	bz = by
	goto bH
u:
	bv = f + 4
b7:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	hn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bv))), base.Ui32(bw), base.Ui32(bt)))
	if bw != hn {
		goto b7
	}
	bx = 0
	if base.B2i32(dP == bx)|base.B2i32(dO == bx) == bx {
		goto b8
	}
b9:
	ar = 0
	if base.B2i32(hl == ar)&base.B2i32(ar <= bw) != 0 {
		by = ar
		goto v
	}
	ho = base.AtomicNotify(m, bv, int32(0), int32(1))
	by = ar
	goto v
aa:
	if dO != 0 {
		goto ca
	}
cb:
	dT = dR << 1 & (ap << 29) >> 31 & 2147483647
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bs
	if bs == dQ+124 {
		bt = dT
		bu = aq
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bs-4))) = dU
	bt = dT
	bu = aq
	goto u
ca:
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = f + 16
	goto cb
b8:
	*(*int32)(unsafe.Add(a, uint32(bu)+80)) = 0
	goto b9
bY:
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(d6))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	bN = 0
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	d7 = az & 128
	hF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d8 = az & 15
	if d8 == bN {
		bP = bN
		bQ = bN
		goto B
	}
	d9 = m.G1
	aA = d9 + 52
	hG = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hG != ea&1073741823 {
		bU = 63
		goto C
	}
	if az&3 != 1 {
		goto ae
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eb == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eb - 1
	bV = 0
cc:
	if bV != 0 {
		v = bV
		goto a
	}
	bW = 2
	if at == 0 {
		H = bW
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if hJ == 0 {
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ee)+104))
	kH = *(*int64)(unsafe.Add(a, uint32(ak)))
	hL = *(*int32)(unsafe.Add(a, uint32(ee)+92))
	m.StepsLeft = b - 1
	hM = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, hK, d+20, base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i64_s(kH), float64(1e+09)), float64(1000))))
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ef
	if aC == ef {
		H = bW
		goto e
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aC)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.StepsLeft = b - 1
	hP = m.T0[hO].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	H = bW
	goto e
bT:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	av = j
	dY = F
	goto b5
bU:
	m.StepsLeft = b - 1
	G = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(G))) = 25356816
		hq = 0
		*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(hq)
		*(*int32)(unsafe.Add(a, uint32(l)+24)) = G
		at = G
		goto bV
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = j
	bC = 0
	goto bZ
bW:
	hs = *(*int32)(unsafe.Add(a, uint32(au)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.StepsLeft = b - 1
	hu = m.T0[ht].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto bX
b0:
	*(*int32)(unsafe.Add(a, uint32(dW)+36)) = 0
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = 0
	goto b3
A:
	bL = bK
	goto b6
z:
	bH = f + 4
cd:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	hA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bH))), base.Ui32(bI), base.Ui32(bF)))
	if bI != hA {
		goto cd
	}
	bJ = 0
	if base.B2i32(d0 == bJ)|base.B2i32(dZ == bJ) == bJ {
		goto ce
	}
cf:
	ay = 0
	if base.B2i32(hy == ay)&base.B2i32(ay <= bI) != 0 {
		bK = ay
		goto A
	}
	hB = base.AtomicNotify(m, bH, int32(0), int32(1))
	bK = ay
	goto A
ad:
	if dZ != 0 {
		goto cg
	}
ch:
	d4 = d2 << 1 & (aw << 29) >> 31 & 2147483647
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bE
	if bE == d1+124 {
		bF = d4
		bG = ax
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bE-4))) = d5
	bF = d4
	bG = ax
	goto z
cg:
	*(*int32)(unsafe.Add(a, uint32(ax)+80)) = f + 16
	goto ch
ce:
	*(*int32)(unsafe.Add(a, uint32(bG)+80)) = 0
	goto cf
C:
	bV = bU
	goto cc
B:
	bR = f + 4
ci:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	hH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bR))), base.Ui32(bS), base.Ui32(bP)))
	if bS != hH {
		goto ci
	}
	bT = 0
	if base.B2i32(d8 == bT)|base.B2i32(d7 == bT) == bT {
		goto cj
	}
ck:
	aB = 0
	if base.B2i32(hF == aB)&base.B2i32(aB <= bS) != 0 {
		bU = aB
		goto C
	}
	hI = base.AtomicNotify(m, bR, int32(0), int32(1))
	bU = aB
	goto C
ae:
	if d7 != 0 {
		goto cl
	}
cm:
	ec = ea << 1 & (az << 29) >> 31 & 2147483647
	ed = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bO
	if bO == d9+124 {
		bP = ec
		bQ = aA
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bO-4))) = ed
	bP = ec
	bQ = aA
	goto B
cl:
	*(*int32)(unsafe.Add(a, uint32(aA)+80)) = f + 16
	goto cm
cj:
	*(*int32)(unsafe.Add(a, uint32(bQ)+80)) = 0
	goto ck
y:
	b5 = b4
	goto bL
x:
	b1 = s + 4
cn:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	hS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b1))), base.Ui32(b2), base.Ui32(bZ)))
	if b2 != hS {
		goto cn
	}
	b3 = 0
	if base.B2i32(eh == b3)|base.B2i32(eg == b3) == b3 {
		goto co
	}
cp:
	aF = 0
	if base.B2i32(hQ == aF)&base.B2i32(aF <= b2) != 0 {
		b4 = aF
		goto y
	}
	hT = base.AtomicNotify(m, b1, int32(0), int32(1))
	b4 = aF
	goto y
ac:
	if eg != 0 {
		goto cq
	}
cr:
	el = ej << 1 & (aD << 29) >> 31 & 2147483647
	em = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(em))) = bY
	if bY == ei+124 {
		bZ = el
		b0 = aE
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bY-4))) = em
	bZ = el
	b0 = aE
	goto x
cq:
	*(*int32)(unsafe.Add(a, uint32(aE)+80)) = s + 16
	goto cr
co:
	*(*int32)(unsafe.Add(a, uint32(b0)+80)) = 0
	goto cp
bM:
	en = 0
	b6 = en
	eo = en
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(hV+b6)))
	hX = *(*int32)(unsafe.Add(a, _consts[58]))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+324))
	m.StepsLeft = b - 1
	m.T0[hY].(func(*base.Module, int32))(m, hW)
	a = m.M
	b = m.StepsLeft
	ep = eo + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(ep) < uint32(hZ) {
		b6 = b6 + 4
		eo = ep
		goto cs
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	goto bP
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 52
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[13])))
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(h8)+1788)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 24
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = kJ | -489626271744
	m.StepsLeft = b - 1
	h9 = Fn1215(m, l0, 0, d+32)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	U = h9
	goto h
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 52
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[13])))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(h2)+1284)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 24
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = kI | -489626271744
	m.StepsLeft = b - 1
	h3 = Fn1215(m, l0, 0, d+32)
	a = m.M
	b = m.StepsLeft
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	U = h3
	goto h
br:
	ik = m.G1
	*(*int32)(unsafe.Add(a, uint32(ik+40))) = eu
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[13])))
	it = *(*int32)(unsafe.Add(a, uint32(is+aH)))
	eC = it
	f5 = -489626271744
	goto V
bs:
	ev = 96
	goto bt
bu:
	m.StepsLeft = b - 1
	ew = Fn1046(m, aG)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		aH = 1284
		goto m
	}
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in+40))) = ew
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	ip = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = ip
	goto bw
bx:
	iq = m.G1
	*(*int32)(unsafe.Add(a, uint32(iq+40))) = eB
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	aH = 1788
	goto m
by:
	aH = 1384
	goto m
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if b9 != 0 {
		goto ct
	}
	c6 = 0
cu:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(iz)
	Z = *(*int64)(unsafe.Add(a, uint32(P)))
	if Z&-4294967296 == -523986010112 {
		goto D
	}
	if uint64(Z) <= 18446743536838639615 {
		goto cv
	}
	m.StepsLeft = b - 1
	iA = Fn1672(m, l0, P, c - -64)
	a = m.M
	b = m.StepsLeft
	if iA == 0 {
		c1 = p
		goto af
	}
	kV = *(*float64)(unsafe.Add(a, uint32(c)+64))
	O = kV
cw:
	if base.F64_ne(O, O) != 0 {
		goto D
	}
	if base.F64_lt(O, float64(0)) != 0 {
		ba = 0
		goto E
	}
	if base.F64_eq(base.F64_abs(O), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	c8 = base.F64_mul(O, float64(1e+06))
	if base.F64_ge(c8, float64(9.223372036854776e+18)) != 0 {
		ba = 9223372036854775807
		goto E
	}
	if base.F64_le(c8, float64(-9.223372036854776e+18)) != 0 {
		ba = int64(-9223372036854775807 - 1)
		goto E
	}
	ba = base.I64_trunc_sat_f64_s(c8)
E:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eF
	*(*int32)(unsafe.Add(a, uint32(c)+57)) = eF
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(iB)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ba
D:
	if l3 != 0 {
		goto ag
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1272)))
	if iC != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 637, 0, 1)
	a = m.M
	b = m.StepsLeft
	c1 = p
af:
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fL = kd
	fM = c1
	fN = ke
	goto aQ
ct:
	iw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(b9) < 3 {
		goto cx
	}
	ca = iw
cy:
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(ca))))
	if b9 != 1 {
		goto cz
	}
	c5 = f6
cA:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ix&8 != 0 {
		goto cB
	}
	f7 = c5
cC:
	c6 = f7
	goto cu
cx:
	ca = I + 8
	goto cy
cz:
	kL = int64(*(*uint32)(unsafe.Add(a, uint32(ca)+4)))
	c5 = kL<<32 | f6
	goto cA
cB:
	f7 = 0 - c5
	goto cC
cv:
	if uint64(Z) < 18446743528248705024 {
		goto cD
	}
	ge = base.F64_convert_i32_s(base.I32_wrap_i64(Z))
cE:
	O = ge
	goto cw
cD:
	ge = base.F64_reinterpret_i64(Z)
	goto cE
ag:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f8 = *(*int64)(unsafe.Add(a, uint32(z+16)))
	iD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iD
	if f8&-4294967296 != -515396075520 {
		goto cF
	}
	cb = 0
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cb
	eG = *(*int32)(unsafe.Add(a, uint32(z+32)))
	if eG != 0 {
		goto f
	}
	iE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 != 0 {
		goto f
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(z+16)))
	if f9&-4294967296 == -515396075520 {
		goto f
	}
	eH = base.I32_wrap_i64(f9)
	if eH == 0 {
		goto f
	}
	ga = *(*int64)(unsafe.Add(a, uint32(eH+40)))
	if ga&8 != 0 {
		goto b
	}
	if ga&16 == 0 {
		goto f
	}
	iG = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if iG != 0 {
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, uint32(z+56)))
	if iH != 0 {
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	if iI != 0 {
		goto b
	}
f:
	aI = iy<<3 + eG
	r = *(*int32)(unsafe.Add(a, uint32(cb+16)))
	if l3 != 0 {
		goto cH
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(fB)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(fB)
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[57]))))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a5
	m.StepsLeft = b - 1
	fC = Fn1044(m, a5)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		goto cI
	}
	j3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(j3)
	if j1 != 0 {
		goto cJ
	}
	fD = 24
cK:
	kS = *(*int64)(unsafe.Add(a, uint32(r+fD+aI&-8)))
	if c6 != kS {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r + 12
	fF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fF
	fG = c - -64
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = fG
	m.StepsLeft = b - 1
	j5 = Fn1214(m, l0+1264, l0, c+88, c+48)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fH != 0 {
		goto cM
	}
cN:
	m.StepsLeft = b - 1
	fJ = Fn1046(m, a5)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		goto cO
	}
	switch j5 - 1 {
	case 0:
		a6 = 1284
		goto n
	case 1:
		goto cP
	case 2:
		goto cQ
	default:
		c0 = p
	}
ah:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kc
	c1 = c0
	goto af
cF:
	cb = base.I32_wrap_i64(f8)
	goto cG
ai:
	*(*int64)(unsafe.Add(a, uint32(l2))) = gb | base.I64_extend_i32_u(fK)
	c0 = 1
	goto ah
cH:
	eI = 48
	aJ = c + eI
	cc = 0
	iJ = m.G0
	e = iJ - eI
	m.G0 = e
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+88))
	if iL == cc {
		goto cR
	}
	aK = 0
	iN = m.G0
	i = iN - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aK
	iO = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(iO)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	m.StepsLeft = b - 1
	aL = Fn6851(m, l0, 25380976, 8637760, i+16)
	a = m.M
	b = m.StepsLeft
	if aL == aK {
		goto cS
	}
	eL = aL + 16
	*(*int64)(unsafe.Add(a, uint32(eL))) = -541165879296
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if eM&512 != 0 {
		goto cT
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = iS
	cf = eL
cV:
	iY = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = base.I64_extend_i32_u(aK|iY) | -541165879288
	iZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cg = i0
	ch = iZ
	aN = i1
aj:
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	m.G0 = i + 32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aN
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i2
	if aN == 0 {
		W = cc
		goto i
	}
	eQ = 25954296
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = eQ
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 4294967296
	eR = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eR
	m.StepsLeft = b - 1
	eS = Fn1044(m, eQ)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		fA = eS
		goto ak
	}
	g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[57]))))
	m.StepsLeft = b - 1
	eT = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		fA = eT
		goto ak
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if i3 != 0 {
		goto cW
	}
	eU = 24
cX:
	kM = *(*int64)(unsafe.Add(a, uint32(r+eU+aI&-8)))
	if c6 != kM {
		ci = 1
		goto al
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if eV == 0 {
		goto am
	}
	kN = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(kN == 0) == 0 {
		goto am
	}
	ci = 3
al:
	cj = 0
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	eW = aO & 128
	i4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eX = aO & 15
	if eX == cj {
		cl = cj
		cm = cj
		goto F
	}
	eY = m.G1
	aP = eY + 52
	i5 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i5 != eZ&1073741823 {
		cq = 63
		goto G
	}
	if aO&3 != 1 {
		goto an
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if e0 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e0 - 1
	cr = 0
cY:
	if cr == 0 {
		L = ci
		goto g
	}
	v = cr
	goto a
cZ:
	if cZ != 0 {
		fK = cZ
		gb = -498216206336
		goto ai
	}
	c0 = 0
	goto ah
ak:
	fT = fA
	goto R
ao:
	m.G0 = e + 48
	goto cZ
cR:
	eJ = 0
	iM = m.G0
	eK = 16
	cd = iM - eK
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = eJ
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8581953, 1, eJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = cd + eK
	cZ = cc
	goto ao
cS:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	cg = iP
	ch = l0 + 12
	aN = aK
	goto aj
H:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aL
	ce = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ce
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = iT
	m.StepsLeft = b - 1
	iU = Fn1962(m, l0, i+24)
	a = m.M
	b = m.StepsLeft
	iV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	iW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	eO = 0
	if iU != 0 {
		goto c0
	}
	aM = eO
c1:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ce
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eP
	if aM == 0 {
		cg = eP
		ch = ce
		aN = eO
		goto aj
	}
	cf = aM + 16
	goto cV
cT:
	if eM&1024 == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+832)))
	if iQ&1 != 0 {
		goto H
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+961)))
	if iR != 0 {
		goto H
	}
	goto cU
c0:
	aM = iV
	goto c1
i:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j0
	cZ = W
	goto ao
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cP = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	fo = a2 & 128
	jz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fp = a2 & 15
	if fp == cP {
		cR = cP
		cS = cP
		goto I
	}
	fq = m.G1
	a3 = fq + 52
	jA = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if jA != fr&1073741823 {
		cW = 63
		goto J
	}
	if a2&3 != 1 {
		goto ap
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if fs == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = fs - 1
	cX = 0
c2:
	if cX != 0 {
		v = cX
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if jD != 0 {
		goto c3
	}
c4:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if eR != fz {
		goto c5
	}
c6:
	switch L {
	case 0:
		W = fy
		goto i
	case 1:
		goto c7
	default:
	case 3:
		goto c8
	}
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = kR | -498216206336
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0 + 52
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jV
	m.StepsLeft = b - 1
	jW = Fn1215(m, l0, 1, e+32)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jY
	W = jW
	goto i
c9:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25455728
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(J)
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i8
	cs = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cs
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aR + 3816
	e3 = *(*int32)(unsafe.Add(a, uint32(aR)+3820))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(e3))) = cs
	*(*int32)(unsafe.Add(a, uint32(aR)+3820)) = cs
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 25356784
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(J)
	m.StepsLeft = b - 1
	n = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if n == J {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = k
	if eV != 0 {
		goto db
	}
	aS = J
dc:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	m.StepsLeft = b - 1
	ja = Fn5420(m, l0, e+20)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT != 0 {
		goto dd
	}
de:
	if ja != 0 {
		goto df
	}
	ct = 0
	cu = aS
dg:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if e4 != 0 {
		goto dh
	}
di:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if e5 != 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		V = cu
		goto dl
	}
	aU = ct
	e6 = cu
dm:
	je = *(*int32)(unsafe.Add(a, uint32(aU)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.StepsLeft = b - 1
	jg = m.T0[jf].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	V = e6
dl:
	cv = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	e7 = aV & 128
	jh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e8 = aV & 15
	if e8 == cv {
		cx = cv
		cy = cv
		goto K
	}
	e9 = m.G1
	aW = e9 + 52
	ji = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ji != fa&1073741823 {
		cC = 63
		goto L
	}
	if aV&3 != 1 {
		goto aq
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if fb == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fb - 1
	cD = 0
dn:
	if cD != 0 {
		v = cD
		goto a
	}
	cE = 0
	if V == cE {
		L = cE
		goto g
	}
	jl = *(*int32)(unsafe.Add(a, uint32(V)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	m.StepsLeft = b - 1
	jn = m.T0[jm].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	L = cE
	goto g
cW:
	eU = 96
	goto cX
am:
	m.StepsLeft = b - 1
	k = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = 0
	goto al
G:
	cr = cq
	goto cY
F:
	cn = g + 4
do:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	i6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cn))), base.Ui32(co), base.Ui32(cl)))
	if co != i6 {
		goto do
	}
	cp = 0
	if base.B2i32(eX == cp)|base.B2i32(eW == cp) == cp {
		goto dp
	}
dq:
	aQ = 0
	if base.B2i32(i4 == aQ)&base.B2i32(aQ <= co) != 0 {
		cq = aQ
		goto G
	}
	i7 = base.AtomicNotify(m, cn, int32(0), int32(1))
	cq = aQ
	goto G
an:
	if eW != 0 {
		goto dr
	}
ds:
	e1 = eZ << 1 & (aO << 29) >> 31 & 2147483647
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ck
	if ck == eY+124 {
		cl = e1
		cm = aP
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ck-4))) = e2
	cl = e1
	cm = aP
	goto F
dr:
	*(*int32)(unsafe.Add(a, uint32(aP)+80)) = g + 16
	goto ds
dp:
	*(*int32)(unsafe.Add(a, uint32(cm)+80)) = 0
	goto dq
df:
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 12
	fe = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(fe))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	cF = 0
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	ff = aY & 128
	jo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fg = aY & 15
	if fg == cF {
		cH = cF
		cI = cF
		goto M
	}
	fh = m.G1
	aZ = fh + 52
	jp = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if jp != fi&1073741823 {
		cM = 63
		goto N
	}
	if aY&3 != 1 {
		goto ar
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if fj == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fj - 1
	cN = 0
dt:
	if cN != 0 {
		v = cN
		goto a
	}
	cO = 2
	if aS == 0 {
		L = cO
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	js = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if js == 0 {
		goto b
	}
	jt = *(*int32)(unsafe.Add(a, uint32(fm)+104))
	kO = *(*int64)(unsafe.Add(a, uint32(aJ)))
	ju = *(*int32)(unsafe.Add(a, uint32(fm)+92))
	m.StepsLeft = b - 1
	jv = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, jt, e+20, base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i64_s(kO), float64(1e+09)), float64(1000))))
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fn
	if a1 == fn {
		L = cO
		goto g
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a1)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	m.StepsLeft = b - 1
	jy = m.T0[jx].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	L = cO
	goto g
da:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = k
	e6 = J
	goto dm
db:
	m.StepsLeft = b - 1
	K = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(K))) = 25356816
		i9 = 0
		*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(i9)
		*(*int32)(unsafe.Add(a, uint32(n)+24)) = K
		aS = K
		goto dc
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ct = k
	cu = 0
	goto dg
dd:
	jb = *(*int32)(unsafe.Add(a, uint32(aT)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	m.StepsLeft = b - 1
	jd = m.T0[jc].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto de
dh:
	*(*int32)(unsafe.Add(a, uint32(e4)+36)) = 0
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = 0
	goto dk
L:
	cD = cC
	goto dn
K:
	cz = g + 4
du:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	jj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cz))), base.Ui32(cA), base.Ui32(cx)))
	if cA != jj {
		goto du
	}
	cB = 0
	if base.B2i32(e8 == cB)|base.B2i32(e7 == cB) == cB {
		goto dv
	}
dw:
	aX = 0
	if base.B2i32(jh == aX)&base.B2i32(aX <= cA) != 0 {
		cC = aX
		goto L
	}
	jk = base.AtomicNotify(m, cz, int32(0), int32(1))
	cC = aX
	goto L
aq:
	if e7 != 0 {
		goto dx
	}
dy:
	fc = fa << 1 & (aV << 29) >> 31 & 2147483647
	fd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cw
	if cw == e9+124 {
		cx = fc
		cy = aW
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(cw-4))) = fd
	cx = fc
	cy = aW
	goto K
dx:
	*(*int32)(unsafe.Add(a, uint32(aW)+80)) = g + 16
	goto dy
dv:
	*(*int32)(unsafe.Add(a, uint32(cy)+80)) = 0
	goto dw
N:
	cN = cM
	goto dt
M:
	cJ = g + 4
dz:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	jq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cJ))), base.Ui32(cK), base.Ui32(cH)))
	if cK != jq {
		goto dz
	}
	cL = 0
	if base.B2i32(fg == cL)|base.B2i32(ff == cL) == cL {
		goto dA
	}
dB:
	a0 = 0
	if base.B2i32(jo == a0)&base.B2i32(a0 <= cK) != 0 {
		cM = a0
		goto N
	}
	jr = base.AtomicNotify(m, cJ, int32(0), int32(1))
	cM = a0
	goto N
ar:
	if ff != 0 {
		goto dC
	}
dD:
	fk = fi << 1 & (aY << 29) >> 31 & 2147483647
	fl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(fl))) = cG
	if cG == fh+124 {
		cH = fk
		cI = aZ
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(cG-4))) = fl
	cH = fk
	cI = aZ
	goto M
dC:
	*(*int32)(unsafe.Add(a, uint32(aZ)+80)) = g + 16
	goto dD
dA:
	*(*int32)(unsafe.Add(a, uint32(cI)+80)) = 0
	goto dB
J:
	cX = cW
	goto c2
I:
	cT = t + 4
dE:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	jB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cT))), base.Ui32(cU), base.Ui32(cR)))
	if cU != jB {
		goto dE
	}
	cV = 0
	if base.B2i32(fp == cV)|base.B2i32(fo == cV) == cV {
		goto dF
	}
dG:
	a4 = 0
	if base.B2i32(jz == a4)&base.B2i32(a4 <= cU) != 0 {
		cW = a4
		goto J
	}
	jC = base.AtomicNotify(m, cT, int32(0), int32(1))
	cW = a4
	goto J
ap:
	if fo != 0 {
		goto dH
	}
dI:
	ft = fr << 1 & (a2 << 29) >> 31 & 2147483647
	fu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(fu))) = cQ
	if cQ == fq+124 {
		cR = ft
		cS = a3
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cQ-4))) = fu
	cR = ft
	cS = a3
	goto I
dH:
	*(*int32)(unsafe.Add(a, uint32(a3)+80)) = t + 16
	goto dI
dF:
	*(*int32)(unsafe.Add(a, uint32(cS)+80)) = 0
	goto dG
c3:
	fv = 0
	cY = fv
	fw = fv
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jF = *(*int32)(unsafe.Add(a, uint32(jE+cY)))
	jG = *(*int32)(unsafe.Add(a, _consts[58]))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+324))
	m.StepsLeft = b - 1
	m.T0[jH].(func(*base.Module, int32))(m, jF)
	a = m.M
	b = m.StepsLeft
	fx = fw + 1
	jI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(fx) < uint32(jI) {
		cY = cY + 4
		fw = fx
		goto dJ
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn1062(m, fz)
	a = m.M
	b = m.StepsLeft
	goto c6
c8:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0 + 52
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[13])))
	kQ = int64(*(*uint32)(unsafe.Add(a, uint32(jR)+1788)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 24
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = kQ | -489626271744
	m.StepsLeft = b - 1
	jS = Fn1215(m, l0, 0, e+32)
	a = m.M
	b = m.StepsLeft
	jT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	W = jS
	goto i
c7:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0 + 52
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[13])))
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(jL)+1284)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 24
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = kP | -489626271744
	m.StepsLeft = b - 1
	jM = Fn1215(m, l0, 0, e+32)
	a = m.M
	b = m.StepsLeft
	jN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jO
	W = jM
	goto i
cI:
	j2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j2+40))) = fC
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[13])))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+a6)))
	fK = ka
	gb = -489626271744
	goto ai
cJ:
	fD = 96
	goto cK
cL:
	m.StepsLeft = b - 1
	fE = Fn1046(m, a5)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		a6 = 1284
		goto n
	}
	j4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j4+40))) = fE
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = j6
	goto cN
cO:
	j7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j7+40))) = fJ
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	a6 = 1788
	goto n
cP:
	a6 = 1384
	goto n
aW:
	fR = 0
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto a0
aR:
	fX = 0
	goto aS
aU:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aV
}
