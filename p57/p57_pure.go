//go:build !arm64 && !amd64

package p57

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p56"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn23(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, d8, bo, e, bp, aj, d9, ea, eb, ak, ec, n, ed, ee, al, bq int32
	var ef, eg, am, an, eh, ei, br, ej, ao, ek, el, em, en, ap, eo, ep int32
	var bs, eq, c, aq, er, es, et, eu, ev, F, ew, bt, ex, ey, ez, eA int32
	var ar, eB, bu, as, eC, bv, eD, f, bw, eE, eF, bx, eG, by, G, eH int32
	var eI, eJ, eK, at, eL, bz, eM, eN, eO, eP, au, eQ, H, av, eR, bA int32
	var eS, g, bB, eT, eU, bC, eV, bD, I, eW, eX, eY, eZ, aw, e0, bE int32
	var e1, e2, e3, e4, ax, e5, ay, e6, bF, e7, h, bG, e8, e9, bH, fa int32
	var bI, J, fb, fc, fd, fe, az, ff, bJ, fg, bK, fh, bL, fi, bM, bN int32
	var fj, fk, fl, fm, fn, fo, aA, fp, fq, fr, aB, fs, ft, fu, fv, fw int32
	var K, fx, bO, fy, fz, fA, fB, aC, fC, aD, fD, bP, fE, i, bQ, fF int32
	var fG, bR, fH, bS, L, fI, fJ, fK, fL, aE, fM, bT, fN, fO, fP, fQ int32
	var aF, fR, aG, fS, bU, fT, j, bV, fU, fV, bW, fW, bX, N, fX, fY int32
	var fZ, f0, aH, f1, bY, f2, f3, f4, f5, aI, f6, aJ, f7, bZ, f8, k int32
	var b0, f9, ga, b1, gb, b2, O, gc, gd, ge, gf, aK, gg, b3, gh, b4 int32
	var gi, b5, gj, b6, b7, gk, gl, b8, b9, ca, cb, P, gm, gn, cc, aL int32
	var cd, gp, ce, gq, l, gr, gs, gt, gu, gv, gw, cf, cg, ch, ci, Q int32
	var gx, gy, cj, aM, ck, cl, cm, cn, co, R, gz, gA, cp, aN, cq, gB int32
	var aO, aP, gC, cr, cs, ct, cu, S, gD, gE, cv, aQ, cw, gF, aR, aS int32
	var gG, cx, cy, cz, cA, T, gH, gI, cB, aT, cC, cD, cE, cF, cG, U int32
	var gJ, gK, cH, aU, cI, gL, gM, o, cJ, cK, cL, cM, V, gN, gO, cN int32
	var aV, cO, cP, aW, cQ, cR, cS, cT, W, gP, gQ, cU, aX, cV, gR, gS int32
	var p, aY, cW, cX, cY, cZ, X, gT, gU, c0, aZ, c1, gV, gW, gX, q int32
	var gY, gZ, r, c2, c3, c4, c5, Y, g0, g1, c6, a0, c7, g2, g3, g4 int32
	var s, c8, c9, da, db, Z, g5, g6, dc, a1, dd, g7, de, df, dg, dh int32
	var di, aa, g8, g9, dj, a2, dk, ha, hb, t, dl, dm, dn, do, ab, hc int32
	var hd, dp, a3, dq, he, hf, u, dr, ds, dt, du, ac, hg, hh, dv, a4 int32
	var dw, dx, dy, dz, dA, dB, ad, hi, hj, dC, a5, dD, hk, hl, v, dE int32
	var dF, dG, dH, ae, hm, hn, dI, a6, dJ, ho, d, hp, dK, a7, hq, af int32
	var hr, dL, hs, dM, dN, ht, dO, w, hu, ag, hv, dP, hw, hx, hy, hz int32
	var ah, hA, dQ, hB, dR, dS, dT, dU, dV, hC, hD int32
	var a8, x, a9, y, ba, z, bb, A, bc, B, bd, C, be, D, bf, E int64
	var bg, hE, hF, hG, bh, hH, hI, hJ, bi, hK, hL, hM, bj, hN, hO, hP int64
	var bk, hQ, hR, hS, bl, hT, hU, hV, bm, hW, hX, hY, dW, dX, dY, dZ int64
	var d0, hZ, d1, d2, d3, h0, h1, h2, ai, d4, d5, d6, h3, h4, h5, h6 int64
	var d7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eg, en, eo, er, ew, eA, eB, eC, eL, eP, eQ, eR, e0, e4, e5, e6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ff, fo, fp, fs, fx, fB, fC, fD, fM, fQ, fR, fS, f1, f5, f6, f7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gg, gm, gx, gz, gB, gD, gF, gH, gJ, gL, gN, gP, gR, gT, gV, gW
	_, _, _, _, _, _, _, _, _, _, _ = g0, g3, g5, g8, ha, hc, he, hg, hi, hk, hm
	bn = 0
	d8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[0])), base.Ui32(bn), base.Ui32(int32(1))))
	if d8 != 0 {
		goto j
	}
	bo = m.G1
	e = bo + 52
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 2
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bp
	aj = 8388608
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 25948868
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1073741823
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bo + 124
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d9
	*(*int32)(unsafe.Add(a, _consts[2])) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	ea = base.AtomicLoad32_8u(m, int32(25946572), bp)
	if ea&1 != 0 {
		goto a
	}
	eb = 25946572
	ak = 0
	ec = m.G0
	n = ec - 32
	m.G0 = n
	ed = base.AtomicLoad32_8u(m, eb, ak)
	if ed == ak {
		goto k
	}
	br = ak
l:
	m.G0 = n + 32
	if br == 0 {
		goto a
	}
	ej = m.G0
	ao = ej - 16
	m.G0 = ao
	*(*int64)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = 25341500
	ek = base.AtomicLoad32_8u(m, int32(25946912), int32(0))
	if ek&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	el = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	em = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	en = Fn805(m, 25946908, em)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
b:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[8])) = ap
	if ap != 25946744 {
		goto m
	}
n:
	a8 = 0
	*(*int64)(unsafe.Add(a, _consts[9])) = a8
	*(*int64)(unsafe.Add(a, _consts[10])) = a8
	*(*int64)(unsafe.Add(a, _consts[11])) = a8
	ep = 0
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(ep)
	*(*int32)(unsafe.Add(a, _consts[13])) = -1
	*(*int32)(unsafe.Add(a, _consts[14])) = 25945540
	bs = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bs
	eq = 25945484
	*(*int32)(unsafe.Add(a, _consts[6])) = 25342324
	c = ao + 12
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 25946744 {
		goto o
	}
p:
	es = 25945484
	et = *(*int32)(unsafe.Add(a, _consts[6]))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+8))
	m.StepsLeft = b - 1
	m.T0[eu].(func(*base.Module, int32, int32))(m, eq, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	ev = 25945428
	F = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = F
	ew = 25945400
	*(*int32)(unsafe.Add(a, _consts[18])) = 25341588
	*(*int32)(unsafe.Add(a, _consts[19])) = 25341568
	*(*int32)(unsafe.Add(a, _consts[20])) = F
	*(*int32)(unsafe.Add(a, _consts[21])) = F
	*(*int32)(unsafe.Add(a, _consts[22])) = es
	*(*int32)(unsafe.Add(a, _consts[23])) = F
	x = 0
	*(*int64)(unsafe.Add(a, _consts[24])) = x
	*(*int64)(unsafe.Add(a, _consts[25])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[26])) = x
	*(*int64)(unsafe.Add(a, _consts[27])) = x
	*(*int64)(unsafe.Add(a, _consts[28])) = x
	*(*int64)(unsafe.Add(a, _consts[29])) = x
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	m.StepsLeft = b - 1
	Fn804(m, ev)
	a = m.M
	b = m.StepsLeft
	bt = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(bt)
	*(*int64)(unsafe.Add(a, _consts[32])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[33])) = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = 25341500
	ex = base.AtomicLoad32_8u(m, int32(25946912), bt)
	if ex&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ey = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ez = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eA = Fn805(m, 25946908, ez)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
c:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[35])) = ar
	if ar != 25946744 {
		goto q
	}
r:
	a9 = 0
	*(*int64)(unsafe.Add(a, _consts[36])) = a9
	*(*int64)(unsafe.Add(a, _consts[37])) = a9
	*(*int64)(unsafe.Add(a, _consts[38])) = a9
	bu = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[40])) = bu
	*(*int32)(unsafe.Add(a, _consts[34])) = 25342424
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 25946744 {
		goto s
	}
t:
	bv = 25946936
	eD = m.G0
	f = eD - 16
	m.G0 = f
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bv
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[41]))))
	if eE != -1 {
		goto u
	}
v:
	eF = *(*int32)(unsafe.Add(a, _consts[42]))
	bx = eF - 1
	eG = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(bx) < uint32((eG-by)>>2) {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	if cf == 0 {
		goto y
	}
	ch = cf
z:
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	if ci == 32 {
		goto A
	}
	cj = ch
	aM = ci
B:
	*(*int32)(unsafe.Add(a, _consts[4])) = aM + 1
	ck = cj + aM<<2
	*(*int32)(unsafe.Add(a, uint32(ck+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = 165
C:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	if cl == 0 {
		goto D
	}
	cn = cl
E:
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	if co == 32 {
		goto F
	}
	cp = cn
	aN = co
G:
	*(*int32)(unsafe.Add(a, _consts[4])) = aN + 1
	cq = cp + aN<<2
	*(*int32)(unsafe.Add(a, uint32(cq+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cq+4))) = 19
H:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	gB = 25937020
	aO = 11
	m.StepsLeft = b - 1
	aP = Fn909(m, 16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[43])) = -2147483632
	*(*int32)(unsafe.Add(a, _consts[44])) = aO
	*(*int32)(unsafe.Add(a, _consts[45])) = aP
	base.MemoryCopy(m, aP, int32(8637632), aO)
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+aO))) = uint8(gC)
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	if cr == 0 {
		goto I
	}
	ct = cr
J:
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	if cu == 32 {
		goto K
	}
	cv = ct
	aQ = cu
L:
	*(*int32)(unsafe.Add(a, _consts[4])) = aQ + 1
	cw = cv + aQ<<2
	*(*int32)(unsafe.Add(a, uint32(cw+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = 20
M:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	gF = 25937032
	aR = 16
	m.StepsLeft = b - 1
	aS = Fn909(m, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = -2147483624
	*(*int32)(unsafe.Add(a, _consts[47])) = aR
	*(*int32)(unsafe.Add(a, _consts[48])) = aS
	base.MemoryCopy(m, aS, int32(8637644), aR)
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aR))) = uint8(gG)
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	if cx == 0 {
		goto N
	}
	cz = cx
O:
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	if cA == 32 {
		goto P
	}
	cB = cz
	aT = cA
Q:
	*(*int32)(unsafe.Add(a, _consts[4])) = aT + 1
	cC = cB + aT<<2
	*(*int32)(unsafe.Add(a, uint32(cC+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = 21
R:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, _consts[3]))
	if cD == 0 {
		goto S
	}
	cF = cD
T:
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	if cG == 32 {
		goto U
	}
	cH = cF
	aU = cG
V:
	*(*int32)(unsafe.Add(a, _consts[4])) = aU + 1
	cI = cH + aU<<2
	*(*int32)(unsafe.Add(a, uint32(cI+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cI+4))) = 1488
W:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	gL = 25953488
	gM = m.G0
	o = gM - 32
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bg
	hE = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, _consts[49])) = hE
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bg
	hF = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, _consts[50])) = hF
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg
	hG = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, _consts[51])) = hG
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if cJ == 0 {
		goto X
	}
	cL = cJ
Y:
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	if cM == 32 {
		goto Z
	}
	cN = cL
	aV = cM
aa:
	*(*int32)(unsafe.Add(a, _consts[4])) = aV + 1
	cO = cN + aV<<2
	*(*int32)(unsafe.Add(a, uint32(cO+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cO+4))) = 2336
ab:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cP = 25953516
	*(*int32)(unsafe.Add(a, _consts[52])) = cP
	*(*int32)(unsafe.Add(a, _consts[53])) = cP
	*(*int32)(unsafe.Add(a, _consts[54])) = 25412844
	*(*int64)(unsafe.Add(a, _consts[55])) = 4
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(aW)
	*(*int32)(unsafe.Add(a, _consts[57])) = aW
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if cQ == aW {
		goto ac
	}
	cS = cQ
ad:
	cT = *(*int32)(unsafe.Add(a, _consts[4]))
	if cT == 32 {
		goto ae
	}
	cU = cS
	aX = cT
af:
	*(*int32)(unsafe.Add(a, _consts[4])) = aX + 1
	cV = cU + aX<<2
	*(*int32)(unsafe.Add(a, uint32(cV+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = 2337
ag:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	gR = 25953548
	gS = m.G0
	p = gS - 32
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bh
	hH = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, _consts[59])) = hH
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh
	hI = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, _consts[60])) = hI
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bh
	hJ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, _consts[61])) = hJ
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	aY = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(aY)
	base.MemoryFill(m, int32(25953600), aY, int32(288))
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, _consts[3]))
	if cW == aY {
		goto ah
	}
	cY = cW
ai:
	cZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if cZ == 32 {
		goto aj
	}
	c0 = cY
	aZ = cZ
ak:
	*(*int32)(unsafe.Add(a, _consts[4])) = aZ + 1
	c1 = c0 + aZ<<2
	*(*int32)(unsafe.Add(a, uint32(c1+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(c1+4))) = 2338
al:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gV = Fn4962(m, 25953888)
	a = m.M
	b = m.StepsLeft
	gW = 25954080
	gX = m.G0
	q = gX - 32
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bi
	hK = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, _consts[64])) = hK
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bi
	hL = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, _consts[65])) = hL
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bi
	hM = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, _consts[66])) = hM
	*(*int64)(unsafe.Add(a, _consts[67])) = 0
	gY = 25954104
	*(*int32)(unsafe.Add(a, _consts[68])) = gY
	gZ = 256
	*(*uint16)(unsafe.Add(a, _consts[69])) = uint16(gZ)
	*(*int32)(unsafe.Add(a, _consts[70])) = 25456220
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[72])) = r
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[74])) = r
	*(*int32)(unsafe.Add(a, _consts[75])) = r
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if c2 == r {
		goto am
	}
	c4 = c2
an:
	c5 = *(*int32)(unsafe.Add(a, _consts[4]))
	if c5 == 32 {
		goto ao
	}
	c6 = c4
	a0 = c5
ap:
	*(*int32)(unsafe.Add(a, _consts[4])) = a0 + 1
	c7 = c6 + a0<<2
	*(*int32)(unsafe.Add(a, uint32(c7+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(c7+4))) = 2813
aq:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	g2 = m.G0
	*(*int32)(unsafe.Add(a, _consts[76])) = g2
	g3 = 25954216
	g4 = m.G0
	s = g4 - 32
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bj
	hN = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, _consts[77])) = hN
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bj
	hO = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, _consts[78])) = hO
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bj
	hP = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, _consts[79])) = hP
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if c8 == 0 {
		goto ar
	}
	da = c8
as:
	db = *(*int32)(unsafe.Add(a, _consts[4]))
	if db == 32 {
		goto at
	}
	dc = da
	a1 = db
au:
	*(*int32)(unsafe.Add(a, _consts[4])) = a1 + 1
	dd = dc + a1<<2
	*(*int32)(unsafe.Add(a, uint32(dd+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dd+4))) = 3432
av:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	*(*int64)(unsafe.Add(a, _consts[81])) = 27
	g7 = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(g7)
	de = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = de
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, _consts[3]))
	if df == de {
		goto aw
	}
	dh = df
ax:
	di = *(*int32)(unsafe.Add(a, _consts[4]))
	if di == 32 {
		goto ay
	}
	dj = dh
	a2 = di
az:
	*(*int32)(unsafe.Add(a, _consts[4])) = a2 + 1
	dk = dj + a2<<2
	*(*int32)(unsafe.Add(a, uint32(dk+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dk+4))) = 3433
aA:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	ha = 25954296
	hb = m.G0
	t = hb - 32
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bk
	hQ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, _consts[84])) = hQ
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bk
	hR = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, _consts[85])) = hR
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bk
	hS = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, _consts[86])) = hS
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, _consts[3]))
	if dl == 0 {
		goto aB
	}
	dn = dl
aC:
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	if do == 32 {
		goto aD
	}
	dp = dn
	a3 = do
aE:
	*(*int32)(unsafe.Add(a, _consts[4])) = a3 + 1
	dq = dp + a3<<2
	*(*int32)(unsafe.Add(a, uint32(dq+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dq+4))) = 3714
aF:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	he = 25954592
	hf = m.G0
	u = hf - 32
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bl
	hT = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, _consts[87])) = hT
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bl
	hU = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, _consts[88])) = hU
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bl
	hV = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, _consts[89])) = hV
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	if dr == 0 {
		goto aG
	}
	dt = dr
aH:
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	if du == 32 {
		goto aI
	}
	dv = dt
	a4 = du
aJ:
	*(*int32)(unsafe.Add(a, _consts[4])) = a4 + 1
	dw = dv + a4<<2
	*(*int32)(unsafe.Add(a, uint32(dw+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dw+4))) = 3836
aK:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[90])) = 8
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = dx
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, _consts[3]))
	if dy == dx {
		goto aL
	}
	dA = dy
aM:
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	if dB == 32 {
		goto aN
	}
	dC = dA
	a5 = dB
aO:
	*(*int32)(unsafe.Add(a, _consts[4])) = a5 + 1
	dD = dC + a5<<2
	*(*int32)(unsafe.Add(a, uint32(dD+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dD+4))) = 3999
aP:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	hk = 25954640
	hl = m.G0
	v = hl - 32
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bm
	hW = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, _consts[92])) = hW
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bm
	hX = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, _consts[93])) = hX
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bm
	hY = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, _consts[94])) = hY
	dW = 0
	*(*int64)(unsafe.Add(a, _consts[95])) = dW
	*(*int64)(unsafe.Add(a, _consts[96])) = 27
	*(*int64)(unsafe.Add(a, _consts[97])) = dW
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	if dE == 0 {
		goto aQ
	}
	dG = dE
aR:
	dH = *(*int32)(unsafe.Add(a, _consts[4]))
	if dH == 32 {
		goto aS
	}
	dI = dG
	a6 = dH
aT:
	*(*int32)(unsafe.Add(a, _consts[4])) = a6 + 1
	dJ = dI + a6<<2
	*(*int32)(unsafe.Add(a, uint32(dJ+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(dJ+4))) = 4006
aU:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	ho = m.G0
	d = ho - 32
	m.G0 = d
	dX = 0
	*(*int64)(unsafe.Add(a, _consts[98])) = dX
	*(*int64)(unsafe.Add(a, _consts[99])) = dX
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if hp == 0 {
		goto aV
	}
aW:
	dO = 16
	w = d + dO
	hu = m.G0
	ag = hu - dO
	m.G0 = ag
	hv = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	dP = Fn918(m, hv, 1, ag+8)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	d2 = 1000000000
	d3 = base.I64_div_u_s(d1, d2)
	*(*int64)(unsafe.Add(a, uint32(w))) = d3
	h0 = d1 - d3*d2
	*(*uint32)(unsafe.Add(a, uint32(w)+8)) = uint32(h0)
aY:
	m.G0 = ag + 16
	h1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	h2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[99])) = h1 + h2*1000000000
	hx = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if hx|hy != 0 {
		goto aZ
	}
	ai = 0
	*(*int64)(unsafe.Add(a, _consts[102])) = ai
	*(*int64)(unsafe.Add(a, _consts[104])) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	hz = m.G0
	ah = hz - 16
	m.G0 = ah
	hA = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	dQ = Fn918(m, hA, 1, ah+8)
	a = m.M
	b = m.StepsLeft
	if dQ != 0 {
		goto a0
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dR
	d4 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	d5 = 1000000000
	d6 = base.I64_div_u_s(d4, d5)
	*(*int64)(unsafe.Add(a, uint32(w))) = d6
	h3 = d4 - d6*d5
	*(*uint32)(unsafe.Add(a, uint32(w)+8)) = uint32(h3)
	dS = dR
a1:
	m.G0 = ah + 16
	if dS != 0 {
		goto a2
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(d)+11)) = dU
	h4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	h5 = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	h6 = base.I64_div_u_s(h5, int64(1000000))
	dV = 1
	d7 = h4*1000 + h6
a3:
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(dV)
	*(*int64)(unsafe.Add(a, _consts[105])) = d7
	hC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[106])) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(d)+11))
	*(*int32)(unsafe.Add(a, _consts[107])) = hD
	m.G0 = d + 32
	m.StepsLeft = b
	return
a4:
	*(*int32)(unsafe.Add(a, uint32(n))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, n+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	ee = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		goto a5
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if al&2 != 0 {
		goto a6
	}
	an = al
a7:
	if an != 1 {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	ei = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		goto a4
	}
	br = base.B2i32(an != 1)
	goto l
a6:
	bq = al
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = bq | 4
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(ef)
	m.StepsLeft = b - 1
	eg = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if am&2 != 0 {
		bq = am
		goto ba
	}
	an = am
	goto a7
a8:
	eh = 2
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(eh)
	goto a9
m:
	eo = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ap)+4)), base.Ui32(int32(1))))
	goto n
o:
	er = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aq)+4)), base.Ui32(int32(1))))
	goto p
q:
	eB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ar)+4)), base.Ui32(int32(1))))
	goto r
s:
	eC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(as)+4)), base.Ui32(int32(1))))
	goto t
bb:
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[109])) = 25945684
	*(*int32)(unsafe.Add(a, _consts[110])) = G
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+28))
	m.StepsLeft = b - 1
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eK = 25945580
	at = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = at
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(eJ)
	eL = 25945552
	*(*int32)(unsafe.Add(a, _consts[113])) = 25341628
	*(*int32)(unsafe.Add(a, _consts[114])) = 25341608
	*(*int32)(unsafe.Add(a, _consts[115])) = at
	*(*int32)(unsafe.Add(a, _consts[116])) = 25945636
	*(*int32)(unsafe.Add(a, _consts[117])) = at
	y = 0
	*(*int64)(unsafe.Add(a, _consts[118])) = y
	*(*int64)(unsafe.Add(a, _consts[119])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[120])) = y
	*(*int64)(unsafe.Add(a, _consts[121])) = y
	*(*int64)(unsafe.Add(a, _consts[122])) = y
	*(*int64)(unsafe.Add(a, _consts[123])) = y
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
	m.StepsLeft = b - 1
	Fn804(m, eK)
	a = m.M
	b = m.StepsLeft
	bz = 0
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(bz)
	*(*int64)(unsafe.Add(a, _consts[126])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[127])) = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = 25341500
	eM = base.AtomicLoad32_8u(m, int32(25946912), bz)
	if eM&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	eN = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	eO = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eP = Fn805(m, 25946908, eO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
d:
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[129])) = au
	if au != 25946744 {
		goto bc
	}
bd:
	ba = 0
	*(*int64)(unsafe.Add(a, _consts[130])) = ba
	*(*int64)(unsafe.Add(a, _consts[131])) = ba
	*(*int64)(unsafe.Add(a, _consts[132])) = ba
	H = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[134])) = H
	*(*int32)(unsafe.Add(a, _consts[128])) = 25342424
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 25946744 {
		goto be
	}
bf:
	bA = 25946936
	eS = m.G0
	g = eS - 16
	m.G0 = g
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bA
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[41]))))
	if eT != -1 {
		goto bg
	}
bh:
	eU = *(*int32)(unsafe.Add(a, _consts[42]))
	bC = eU - 1
	eV = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if uint32(bC) < uint32((eV-bD)>>2) {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.StepsLeft = b - 1
	Fn605(m, bv, f+8, 186)
	a = m.M
	b = m.StepsLeft
	goto v
bk:
	m.G0 = f + 16
	goto bb
w:
	G = *(*int32)(unsafe.Add(a, uint32(by+bx<<2)))
	if G != 0 {
		goto bk
	}
	goto x
bc:
	eQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(au)+4)), base.Ui32(int32(1))))
	goto bd
be:
	eR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(av)+4)), base.Ui32(int32(1))))
	goto bf
bl:
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[135])) = 25945828
	*(*int32)(unsafe.Add(a, _consts[136])) = I
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+28))
	m.StepsLeft = b - 1
	eY = m.T0[eX].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	eZ = 25945724
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = aw
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(eY)
	e0 = 25945696
	*(*int32)(unsafe.Add(a, _consts[139])) = 25341628
	*(*int32)(unsafe.Add(a, _consts[140])) = 25341608
	*(*int32)(unsafe.Add(a, _consts[141])) = aw
	*(*int32)(unsafe.Add(a, _consts[142])) = 25945780
	*(*int32)(unsafe.Add(a, _consts[143])) = aw
	z = 0
	*(*int64)(unsafe.Add(a, _consts[144])) = z
	*(*int64)(unsafe.Add(a, _consts[145])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[146])) = z
	*(*int64)(unsafe.Add(a, _consts[147])) = z
	*(*int64)(unsafe.Add(a, _consts[148])) = z
	*(*int64)(unsafe.Add(a, _consts[149])) = z
	*(*int32)(unsafe.Add(a, _consts[150])) = 0
	m.StepsLeft = b - 1
	Fn804(m, eZ)
	a = m.M
	b = m.StepsLeft
	bE = 0
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(bE)
	*(*int64)(unsafe.Add(a, _consts[152])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[153])) = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = 25341500
	e1 = base.AtomicLoad32_8u(m, int32(25946912), bE)
	if e1&1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e2 = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e3 = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e4 = Fn805(m, 25946908, e3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
e:
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[155])) = ax
	if ax != 25946744 {
		goto bm
	}
bn:
	bb = 0
	*(*int64)(unsafe.Add(a, _consts[156])) = bb
	*(*int64)(unsafe.Add(a, _consts[157])) = bb
	*(*int64)(unsafe.Add(a, _consts[158])) = bb
	*(*int32)(unsafe.Add(a, _consts[159])) = H
	*(*int32)(unsafe.Add(a, _consts[154])) = 25342424
	ay = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 25946744 {
		goto bo
	}
bp:
	bF = 25946936
	e7 = m.G0
	h = e7 - 16
	m.G0 = h
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bF
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[41]))))
	if e8 != -1 {
		goto bq
	}
br:
	e9 = *(*int32)(unsafe.Add(a, _consts[42]))
	bH = e9 - 1
	fa = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if uint32(bH) < uint32((fa-bI)>>2) {
		goto bs
	}
bt:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.StepsLeft = b - 1
	Fn605(m, bA, g+8, 186)
	a = m.M
	b = m.StepsLeft
	goto bh
bu:
	m.G0 = g + 16
	goto bl
bi:
	I = *(*int32)(unsafe.Add(a, uint32(bD+bC<<2)))
	if I != 0 {
		goto bu
	}
	goto bj
bm:
	e5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ax)+4)), base.Ui32(int32(1))))
	goto bn
bo:
	e6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ay)+4)), base.Ui32(int32(1))))
	goto bp
bv:
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[160])) = 25945972
	*(*int32)(unsafe.Add(a, _consts[161])) = J
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+28))
	m.StepsLeft = b - 1
	fd = m.T0[fc].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	fe = 25945868
	az = 0
	*(*int32)(unsafe.Add(a, _consts[162])) = az
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(fd)
	ff = 25945840
	*(*int32)(unsafe.Add(a, _consts[164])) = 25341628
	*(*int32)(unsafe.Add(a, _consts[165])) = 25341608
	*(*int32)(unsafe.Add(a, _consts[166])) = az
	*(*int32)(unsafe.Add(a, _consts[167])) = 25945924
	*(*int32)(unsafe.Add(a, _consts[168])) = az
	A = 0
	*(*int64)(unsafe.Add(a, _consts[169])) = A
	*(*int64)(unsafe.Add(a, _consts[170])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[171])) = A
	*(*int64)(unsafe.Add(a, _consts[172])) = A
	*(*int64)(unsafe.Add(a, _consts[173])) = A
	*(*int64)(unsafe.Add(a, _consts[174])) = A
	*(*int32)(unsafe.Add(a, _consts[175])) = 0
	m.StepsLeft = b - 1
	Fn804(m, fe)
	a = m.M
	b = m.StepsLeft
	bJ = 0
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(bJ)
	*(*int64)(unsafe.Add(a, _consts[177])) = -4294967296
	fg = *(*int32)(unsafe.Add(a, _consts[19]))
	bK = 12
	fh = *(*int32)(unsafe.Add(a, uint32(fg-bK)))
	bL = 25945548
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[29]))) = bL
	fi = *(*int32)(unsafe.Add(a, _consts[140]))
	bM = fi - bK
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	fj = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[139]))) = fj | 8192
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, _consts[178])) = 25341644
	*(*int64)(unsafe.Add(a, _consts[179])) = 0
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[180]))) = bL
	fl = base.AtomicLoad32_8u(m, int32(25946912), bJ)
	if fl&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	fm = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	fn = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fo = Fn805(m, 25946908, fn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
f:
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[181])) = aA
	if aA != 25946744 {
		goto bw
	}
bx:
	bc = 0
	*(*int64)(unsafe.Add(a, _consts[182])) = bc
	*(*int64)(unsafe.Add(a, _consts[183])) = bc
	*(*int64)(unsafe.Add(a, _consts[184])) = bc
	fq = 0
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(fq)
	*(*int32)(unsafe.Add(a, _consts[186])) = -1
	*(*int32)(unsafe.Add(a, _consts[187])) = 25946128
	*(*int32)(unsafe.Add(a, _consts[188])) = bs
	fr = 25946072
	*(*int32)(unsafe.Add(a, _consts[178])) = 25342528
	aB = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 25946744 {
		goto by
	}
bz:
	ft = 25946072
	fu = *(*int32)(unsafe.Add(a, _consts[178]))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32, int32))(m, fr, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	fw = 25946016
	K = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = K
	fx = 25945988
	*(*int32)(unsafe.Add(a, _consts[190])) = 25341732
	*(*int32)(unsafe.Add(a, _consts[191])) = 25341712
	*(*int32)(unsafe.Add(a, _consts[192])) = K
	*(*int32)(unsafe.Add(a, _consts[193])) = K
	*(*int32)(unsafe.Add(a, _consts[194])) = ft
	*(*int32)(unsafe.Add(a, _consts[195])) = K
	B = 0
	*(*int64)(unsafe.Add(a, _consts[196])) = B
	*(*int64)(unsafe.Add(a, _consts[197])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[198])) = B
	*(*int64)(unsafe.Add(a, _consts[199])) = B
	*(*int64)(unsafe.Add(a, _consts[200])) = B
	*(*int64)(unsafe.Add(a, _consts[201])) = B
	*(*int32)(unsafe.Add(a, _consts[202])) = 0
	m.StepsLeft = b - 1
	Fn804(m, fw)
	a = m.M
	b = m.StepsLeft
	bO = 0
	*(*uint8)(unsafe.Add(a, _consts[203])) = uint8(bO)
	*(*int64)(unsafe.Add(a, _consts[204])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[205])) = 0
	*(*int32)(unsafe.Add(a, _consts[206])) = 25341644
	fy = base.AtomicLoad32_8u(m, int32(25946912), bO)
	if fy&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	fz = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	fA = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fB = Fn805(m, 25946908, fA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
g:
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[207])) = aC
	if aC != 25946744 {
		goto bA
	}
bB:
	bd = 0
	*(*int64)(unsafe.Add(a, _consts[208])) = bd
	*(*int64)(unsafe.Add(a, _consts[209])) = bd
	*(*int64)(unsafe.Add(a, _consts[210])) = bd
	*(*int32)(unsafe.Add(a, _consts[211])) = bu
	*(*int32)(unsafe.Add(a, _consts[206])) = 25342628
	aD = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 25946744 {
		goto bC
	}
bD:
	bP = 25946944
	fE = m.G0
	i = fE - 16
	m.G0 = i
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bP
	fF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[212]))))
	if fF != -1 {
		goto bE
	}
bF:
	fG = *(*int32)(unsafe.Add(a, _consts[213]))
	bR = fG - 1
	fH = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if uint32(bR) < uint32((fH-bS)>>2) {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.StepsLeft = b - 1
	Fn605(m, bF, h+8, 186)
	a = m.M
	b = m.StepsLeft
	goto br
bI:
	m.G0 = h + 16
	goto bv
bs:
	J = *(*int32)(unsafe.Add(a, uint32(bI+bH<<2)))
	if J != 0 {
		goto bI
	}
	goto bt
bw:
	fp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aA)+4)), base.Ui32(int32(1))))
	goto bx
by:
	fs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aB)+4)), base.Ui32(int32(1))))
	goto bz
bA:
	fC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aC)+4)), base.Ui32(int32(1))))
	goto bB
bC:
	fD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aD)+4)), base.Ui32(int32(1))))
	goto bD
bJ:
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[214])) = 25946272
	*(*int32)(unsafe.Add(a, _consts[215])) = L
	fI = *(*int32)(unsafe.Add(a, uint32(L)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+28))
	m.StepsLeft = b - 1
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	fL = 25946168
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = aE
	*(*uint8)(unsafe.Add(a, _consts[217])) = uint8(fK)
	fM = 25946140
	*(*int32)(unsafe.Add(a, _consts[218])) = 25341772
	*(*int32)(unsafe.Add(a, _consts[219])) = 25341752
	*(*int32)(unsafe.Add(a, _consts[220])) = aE
	*(*int32)(unsafe.Add(a, _consts[221])) = 25946224
	*(*int32)(unsafe.Add(a, _consts[222])) = aE
	C = 0
	*(*int64)(unsafe.Add(a, _consts[223])) = C
	*(*int64)(unsafe.Add(a, _consts[224])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[225])) = C
	*(*int64)(unsafe.Add(a, _consts[226])) = C
	*(*int64)(unsafe.Add(a, _consts[227])) = C
	*(*int64)(unsafe.Add(a, _consts[228])) = C
	*(*int32)(unsafe.Add(a, _consts[229])) = 0
	m.StepsLeft = b - 1
	Fn804(m, fL)
	a = m.M
	b = m.StepsLeft
	bT = 0
	*(*uint8)(unsafe.Add(a, _consts[230])) = uint8(bT)
	*(*int64)(unsafe.Add(a, _consts[231])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[232])) = 0
	*(*int32)(unsafe.Add(a, _consts[233])) = 25341644
	fN = base.AtomicLoad32_8u(m, int32(25946912), bT)
	if fN&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	fO = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	fP = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fQ = Fn805(m, 25946908, fP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
h:
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[234])) = aF
	if aF != 25946744 {
		goto bK
	}
bL:
	be = 0
	*(*int64)(unsafe.Add(a, _consts[235])) = be
	*(*int64)(unsafe.Add(a, _consts[236])) = be
	*(*int64)(unsafe.Add(a, _consts[237])) = be
	*(*int32)(unsafe.Add(a, _consts[238])) = H
	*(*int32)(unsafe.Add(a, _consts[233])) = 25342628
	aG = *(*int32)(unsafe.Add(a, _consts[234]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 25946744 {
		goto bM
	}
bN:
	bU = 25946944
	fT = m.G0
	j = fT - 16
	m.G0 = j
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bU
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[212]))))
	if fU != -1 {
		goto bO
	}
bP:
	fV = *(*int32)(unsafe.Add(a, _consts[213]))
	bW = fV - 1
	fW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if uint32(bW) < uint32((fW-bX)>>2) {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.StepsLeft = b - 1
	Fn605(m, bP, i+8, 186)
	a = m.M
	b = m.StepsLeft
	goto bF
bS:
	m.G0 = i + 16
	goto bJ
bG:
	L = *(*int32)(unsafe.Add(a, uint32(bS+bR<<2)))
	if L != 0 {
		goto bS
	}
	goto bH
bK:
	fR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aF)+4)), base.Ui32(int32(1))))
	goto bL
bM:
	fS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aG)+4)), base.Ui32(int32(1))))
	goto bN
bT:
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[239])) = 25946416
	*(*int32)(unsafe.Add(a, _consts[240])) = N
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+28))
	m.StepsLeft = b - 1
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	f0 = 25946312
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[241])) = aH
	*(*uint8)(unsafe.Add(a, _consts[242])) = uint8(fZ)
	f1 = 25946284
	*(*int32)(unsafe.Add(a, _consts[243])) = 25341772
	*(*int32)(unsafe.Add(a, _consts[244])) = 25341752
	*(*int32)(unsafe.Add(a, _consts[245])) = aH
	*(*int32)(unsafe.Add(a, _consts[246])) = 25946368
	*(*int32)(unsafe.Add(a, _consts[247])) = aH
	D = 0
	*(*int64)(unsafe.Add(a, _consts[248])) = D
	*(*int64)(unsafe.Add(a, _consts[249])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[250])) = D
	*(*int64)(unsafe.Add(a, _consts[251])) = D
	*(*int64)(unsafe.Add(a, _consts[252])) = D
	*(*int64)(unsafe.Add(a, _consts[253])) = D
	*(*int32)(unsafe.Add(a, _consts[254])) = 0
	m.StepsLeft = b - 1
	Fn804(m, f0)
	a = m.M
	b = m.StepsLeft
	bY = 0
	*(*uint8)(unsafe.Add(a, _consts[255])) = uint8(bY)
	*(*int64)(unsafe.Add(a, _consts[256])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[257])) = 0
	*(*int32)(unsafe.Add(a, _consts[258])) = 25341644
	f2 = base.AtomicLoad32_8u(m, int32(25946912), bY)
	if f2&1 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f3 = Fn894(m, 25946912)
	a = m.M
	b = m.StepsLeft
	if f3 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f4 = Fn801(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f5 = Fn805(m, 25946908, f4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn895(m, 25946912)
	a = m.M
	b = m.StepsLeft
i:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[259])) = aI
	if aI != 25946744 {
		goto bU
	}
bV:
	bf = 0
	*(*int64)(unsafe.Add(a, _consts[260])) = bf
	*(*int64)(unsafe.Add(a, _consts[261])) = bf
	*(*int64)(unsafe.Add(a, _consts[262])) = bf
	*(*int32)(unsafe.Add(a, _consts[263])) = H
	*(*int32)(unsafe.Add(a, _consts[258])) = 25342628
	aJ = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 25946744 {
		goto bW
	}
bX:
	bZ = 25946944
	f8 = m.G0
	k = f8 - 16
	m.G0 = k
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bZ
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[212]))))
	if f9 != -1 {
		goto bY
	}
bZ:
	ga = *(*int32)(unsafe.Add(a, _consts[213]))
	b1 = ga - 1
	gb = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(b1) < uint32((gb-b2)>>2) {
		goto b0
	}
b1:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.StepsLeft = b - 1
	Fn605(m, bU, j+8, 186)
	a = m.M
	b = m.StepsLeft
	goto bP
b2:
	m.G0 = j + 16
	goto bT
bQ:
	N = *(*int32)(unsafe.Add(a, uint32(bX+bW<<2)))
	if N != 0 {
		goto b2
	}
	goto bR
bU:
	f6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aI)+4)), base.Ui32(int32(1))))
	goto bV
bW:
	f7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aJ)+4)), base.Ui32(int32(1))))
	goto bX
b3:
	m.StepsLeft = b - 1
	Fn806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[264])) = 25946560
	*(*int32)(unsafe.Add(a, _consts[265])) = O
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+28))
	m.StepsLeft = b - 1
	ge = m.T0[gd].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	gf = 25946456
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[266])) = aK
	*(*uint8)(unsafe.Add(a, _consts[267])) = uint8(ge)
	gg = 25946428
	*(*int32)(unsafe.Add(a, _consts[268])) = 25341772
	*(*int32)(unsafe.Add(a, _consts[269])) = 25341752
	*(*int32)(unsafe.Add(a, _consts[270])) = aK
	*(*int32)(unsafe.Add(a, _consts[271])) = 25946512
	*(*int32)(unsafe.Add(a, _consts[272])) = aK
	E = 0
	*(*int64)(unsafe.Add(a, _consts[273])) = E
	*(*int64)(unsafe.Add(a, _consts[274])) = 25769807874
	*(*int64)(unsafe.Add(a, _consts[275])) = E
	*(*int64)(unsafe.Add(a, _consts[276])) = E
	*(*int64)(unsafe.Add(a, _consts[277])) = E
	*(*int64)(unsafe.Add(a, _consts[278])) = E
	*(*int32)(unsafe.Add(a, _consts[279])) = 0
	m.StepsLeft = b - 1
	Fn804(m, gf)
	a = m.M
	b = m.StepsLeft
	b3 = 0
	*(*uint8)(unsafe.Add(a, _consts[280])) = uint8(b3)
	*(*int64)(unsafe.Add(a, _consts[281])) = -4294967296
	gh = *(*int32)(unsafe.Add(a, _consts[191]))
	b4 = 12
	gi = *(*int32)(unsafe.Add(a, uint32(gh-b4)))
	b5 = 25946136
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[201]))) = b5
	gj = *(*int32)(unsafe.Add(a, _consts[244]))
	b6 = gj - b4
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	gk = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[243]))) = gk | 8192
	gl = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[282]))) = b5
	m.G0 = ao + 16
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b8 == b3 {
		goto b4
	}
	ca = b8
b5:
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	if cb == 32 {
		goto b6
	}
	cc = ca
	aL = cb
b7:
	*(*int32)(unsafe.Add(a, _consts[4])) = aL + 1
	cd = cc + aL<<2
	*(*int32)(unsafe.Add(a, uint32(cd+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(cd+4))) = 164
b8:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	gp = 25946572
	ce = 0
	gq = m.G0
	l = gq - 48
	m.G0 = l
	gr = 1
	base.AtomicStore32_8(m, gp, ce, gr)
	m.StepsLeft = b - 1
	gs = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gs == ce {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, l+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.StepsLeft = b - 1
	Fn605(m, bZ, k+8, 186)
	a = m.M
	b = m.StepsLeft
	goto bZ
ca:
	m.G0 = k + 16
	goto b3
b0:
	O = *(*int32)(unsafe.Add(a, uint32(b2+b1<<2)))
	if O != 0 {
		goto ca
	}
	goto b1
b4:
	b9 = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = b9
	ca = b9
	goto b5
b6:
	m.StepsLeft = b - 1
	P = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b8
	}
	gm = 25948588
	gn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(P))) = gn
	*(*int32)(unsafe.Add(a, _consts[3])) = P
	cc = P
	aL = 0
	goto b7
cb:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, l+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	gu = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(gu)
	m.StepsLeft = b - 1
	gv = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gv != 0 {
		goto cc
	}
	if gt&4 != 0 {
		goto cd
	}
ce:
	m.G0 = l + 48
	goto a
cd:
	m.StepsLeft = b - 1
	gw = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto cb
	}
	goto ce
y:
	cg = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cg
	ch = cg
	goto z
A:
	m.StepsLeft = b - 1
	Q = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto C
	}
	gx = 25948588
	gy = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Q))) = gy
	*(*int32)(unsafe.Add(a, _consts[3])) = Q
	cj = Q
	aM = 0
	goto B
D:
	cm = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cm
	cn = cm
	goto E
F:
	m.StepsLeft = b - 1
	R = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto H
	}
	gz = 25948588
	gA = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	*(*int32)(unsafe.Add(a, _consts[3])) = R
	cp = R
	aN = 0
	goto G
I:
	cs = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cs
	ct = cs
	goto J
K:
	m.StepsLeft = b - 1
	S = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto M
	}
	gD = 25948588
	gE = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	*(*int32)(unsafe.Add(a, _consts[3])) = S
	cv = S
	aQ = 0
	goto L
N:
	cy = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cy
	cz = cy
	goto O
P:
	m.StepsLeft = b - 1
	T = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto R
	}
	gH = 25948588
	gI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(T))) = gI
	*(*int32)(unsafe.Add(a, _consts[3])) = T
	cB = T
	aT = 0
	goto Q
S:
	cE = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cE
	cF = cE
	goto T
U:
	m.StepsLeft = b - 1
	U = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto W
	}
	gJ = 25948588
	gK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(U))) = gK
	*(*int32)(unsafe.Add(a, _consts[3])) = U
	cH = U
	aU = 0
	goto V
X:
	cK = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cK
	cL = cK
	goto Y
Z:
	m.StepsLeft = b - 1
	V = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto ab
	}
	gN = 25948588
	gO = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(V))) = gO
	*(*int32)(unsafe.Add(a, _consts[3])) = V
	cN = V
	aV = 0
	goto aa
ac:
	cR = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cR
	cS = cR
	goto ad
ae:
	m.StepsLeft = b - 1
	W = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto ag
	}
	gP = 25948588
	gQ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(W))) = gQ
	*(*int32)(unsafe.Add(a, _consts[3])) = W
	cU = W
	aX = 0
	goto af
ah:
	cX = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = cX
	cY = cX
	goto ai
aj:
	m.StepsLeft = b - 1
	X = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto al
	}
	gT = 25948588
	gU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(X))) = gU
	*(*int32)(unsafe.Add(a, _consts[3])) = X
	c0 = X
	aZ = 0
	goto ak
am:
	c3 = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = c3
	c4 = c3
	goto an
ao:
	m.StepsLeft = b - 1
	Y = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto aq
	}
	g0 = 25948588
	g1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g1
	*(*int32)(unsafe.Add(a, _consts[3])) = Y
	c6 = Y
	a0 = 0
	goto ap
ar:
	c9 = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = c9
	da = c9
	goto as
at:
	m.StepsLeft = b - 1
	Z = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto av
	}
	g5 = 25948588
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g6
	*(*int32)(unsafe.Add(a, _consts[3])) = Z
	dc = Z
	a1 = 0
	goto au
aw:
	dg = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = dg
	dh = dg
	goto ax
ay:
	m.StepsLeft = b - 1
	aa = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto aA
	}
	g8 = 25948588
	g9 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g9
	*(*int32)(unsafe.Add(a, _consts[3])) = aa
	dj = aa
	a2 = 0
	goto az
aB:
	dm = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = dm
	dn = dm
	goto aC
aD:
	m.StepsLeft = b - 1
	ab = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto aF
	}
	hc = 25948588
	hd = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ab))) = hd
	*(*int32)(unsafe.Add(a, _consts[3])) = ab
	dp = ab
	a3 = 0
	goto aE
aG:
	ds = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = ds
	dt = ds
	goto aH
aI:
	m.StepsLeft = b - 1
	ac = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto aK
	}
	hg = 25948588
	hh = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ac))) = hh
	*(*int32)(unsafe.Add(a, _consts[3])) = ac
	dv = ac
	a4 = 0
	goto aJ
aL:
	dz = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = dz
	dA = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	ad = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto aP
	}
	hi = 25948588
	hj = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ad))) = hj
	*(*int32)(unsafe.Add(a, _consts[3])) = ad
	dC = ad
	a5 = 0
	goto aO
aQ:
	dF = 25948596
	*(*int32)(unsafe.Add(a, _consts[3])) = dF
	dG = dF
	goto aR
aS:
	m.StepsLeft = b - 1
	ae = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto aU
	}
	hm = 25948588
	hn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ae))) = hn
	*(*int32)(unsafe.Add(a, _consts[3])) = ae
	dI = ae
	a6 = 0
	goto aT
aZ:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8603240
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8623030
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dK = 16
	a7 = d + dK
	hq = m.G0
	af = hq - dK
	m.G0 = af
	hr = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	dL = Fn918(m, hr, 1, af+8)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		goto cg
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dM
	dY = *(*int64)(unsafe.Add(a, uint32(af)+8))
	dZ = 1000000000
	d0 = base.I64_div_u_s(dY, dZ)
	*(*int64)(unsafe.Add(a, uint32(a7))) = d0
	hZ = dY - d0*dZ
	*(*uint32)(unsafe.Add(a, uint32(a7)+8)) = uint32(hZ)
	dN = dM
ch:
	m.G0 = af + 16
	if dN != 0 {
		goto cf
	}
	ht = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(ht)
	goto aW
cg:
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(hs+40))) = dL
	dN = -1
	goto ch
aX:
	hw = m.G1
	*(*int32)(unsafe.Add(a, uint32(hw+40))) = dP
	goto aY
a0:
	hB = m.G1
	*(*int32)(unsafe.Add(a, uint32(hB+40))) = dQ
	dS = -1
	goto a1
a2:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+11)) = dT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dT
	dV = bn
	d7 = 0
	goto a3
}
func Fn211(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var H, i, k, x, y, z, A, B, c, e, I, f, g, J, n, h float64
	var K, L, o, M, b, at, p, au, av, q, j, C, aw, N, ax, ay float64
	var az, D, O, aA, P, aB, aC, r, Q, aD, s, R, aE, aF, E, S float64
	var aG, T, aH, aI, aJ, l, U, aK, V, t, W, aL, X, aM, Y, Z float64
	var aN, aO, F, aa, aP, ab, aQ, aR, aS, aT, ac, ad, aU, ae, aV, aW float64
	var af, aX, ag, aY, aZ, ah, a0, ai, a1, a2, a3, a4, a5, aj, a6, a7 float64
	var a8, a9, ak, ba, bb, bc, al, bd, be, bf, bg, am, bh, bi, bj, bk float64
	var an, bl, bm, bn, bo, bp, bq, ao, br, bs, ap, G, u, v, bt, bu float64
	var bv, bw, w, d, aq, ar, as float64
	H = base.F64_mul(l0, l0)
	i = base.F64_mul(l0, H)
	k = float64(360)
	m.StepsLeft = a - 1
	x = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(35999.0502909)), float64(357.5291092)), base.F64_mul(l0, base.F64_mul(l0, float64(-0.0001536)))), base.F64_div(i, float64(2.449e+07))), k)
	a = m.StepsLeft
	y = base.F64_mul(l0, i)
	m.StepsLeft = a - 1
	z = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(445267.1114034)), float64(297.85019021)), base.F64_mul(l0, base.F64_mul(l0, float64(-0.0018819)))), base.F64_div(i, float64(545868))), base.F64_div(y, float64(-1.13065e+08))), k)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(477198.8675055)), float64(134.9633964)), base.F64_mul(l0, base.F64_mul(l0, float64(0.0087414)))), base.F64_div(i, float64(69699))), base.F64_div(y, float64(-1.4712e+07))), k)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn578(m, base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(483202.0175233)), float64(93.272095)), base.F64_mul(l0, base.F64_mul(l0, float64(-0.0036539)))), base.F64_div(i, float64(-3.526e+06))), base.F64_div(y, float64(8.6331e+08))), k)
	a = m.StepsLeft
	if base.F64_lt(B, float64(0)) != 0 {
		c = base.F64_add(B, k)
	} else {
		c = B
	}
	if base.F64_lt(A, float64(0)) != 0 {
		e = base.F64_add(A, float64(360))
	} else {
		e = A
	}
	I = float64(0)
	f = base.F64_mul(e, I)
	if base.F64_lt(x, I) != 0 {
		g = base.F64_add(x, float64(360))
	} else {
		g = x
	}
	J = float64(0)
	n = base.F64_mul(g, J)
	if base.F64_lt(z, J) != 0 {
		h = base.F64_add(z, float64(360))
	} else {
		h = z
	}
	K = float64(0)
	L = base.F64_mul(h, K)
	o = base.F64_add(n, L)
	M = base.F64_add(f, o)
	b = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	at = Fn209(m, base.F64_mul(base.F64_add(c, M), b))
	a = m.StepsLeft
	p = base.F64_add(e, o)
	m.StepsLeft = a - 1
	au = Fn209(m, base.F64_mul(base.F64_add(c, p), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	av = Fn209(m, base.F64_mul(base.F64_sub(p, c), b))
	a = m.StepsLeft
	q = base.F64_add(h, h)
	j = base.F64_add(n, q)
	C = base.F64_add(f, j)
	m.StepsLeft = a - 1
	aw = Fn209(m, base.F64_mul(base.F64_sub(C, c), b))
	a = m.StepsLeft
	N = base.F64_sub(j, e)
	m.StepsLeft = a - 1
	ax = Fn209(m, base.F64_mul(base.F64_add(c, N), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn209(m, base.F64_mul(base.F64_sub(N, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn209(m, base.F64_mul(base.F64_add(c, C), b))
	a = m.StepsLeft
	D = base.F64_add(e, e)
	O = base.F64_add(D, o)
	m.StepsLeft = a - 1
	aA = Fn209(m, base.F64_mul(base.F64_add(c, O), b))
	a = m.StepsLeft
	P = base.F64_add(e, j)
	m.StepsLeft = a - 1
	aB = Fn209(m, base.F64_mul(base.F64_sub(P, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aC = Fn209(m, base.F64_mul(base.F64_sub(O, c), b))
	a = m.StepsLeft
	r = base.F64_sub(q, g)
	Q = base.F64_add(f, r)
	m.StepsLeft = a - 1
	aD = Fn209(m, base.F64_mul(base.F64_sub(Q, c), b))
	a = m.StepsLeft
	s = base.F64_mul(e, float64(-2))
	R = base.F64_add(s, j)
	m.StepsLeft = a - 1
	aE = Fn209(m, base.F64_mul(base.F64_sub(R, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aF = Fn209(m, base.F64_mul(base.F64_add(c, P), b))
	a = m.StepsLeft
	E = base.F64_add(g, q)
	S = base.F64_add(f, E)
	m.StepsLeft = a - 1
	aG = Fn209(m, base.F64_mul(base.F64_sub(S, c), b))
	a = m.StepsLeft
	T = base.F64_sub(r, e)
	m.StepsLeft = a - 1
	aH = Fn209(m, base.F64_mul(base.F64_add(c, T), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aI = Fn209(m, base.F64_mul(base.F64_add(c, Q), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aJ = Fn209(m, base.F64_mul(base.F64_sub(T, c), b))
	a = m.StepsLeft
	l = base.F64_add(g, L)
	U = base.F64_sub(l, e)
	m.StepsLeft = a - 1
	aK = Fn209(m, base.F64_mul(base.F64_sub(U, c), b))
	a = m.StepsLeft
	V = base.F64_mul(h, float64(4))
	t = base.F64_add(n, V)
	W = base.F64_sub(t, e)
	m.StepsLeft = a - 1
	aL = Fn209(m, base.F64_mul(base.F64_sub(W, c), b))
	a = m.StepsLeft
	X = base.F64_add(f, l)
	m.StepsLeft = a - 1
	aM = Fn209(m, base.F64_mul(base.F64_add(c, X), b))
	a = m.StepsLeft
	Y = float64(3)
	Z = base.F64_mul(c, Y)
	m.StepsLeft = a - 1
	aN = Fn209(m, base.F64_mul(base.F64_add(Z, M), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aO = Fn209(m, base.F64_mul(base.F64_add(c, U), b))
	a = m.StepsLeft
	F = base.F64_add(h, n)
	aa = base.F64_add(F, f)
	m.StepsLeft = a - 1
	aP = Fn209(m, base.F64_mul(base.F64_add(c, aa), b))
	a = m.StepsLeft
	ab = base.F64_add(e, l)
	m.StepsLeft = a - 1
	aQ = Fn209(m, base.F64_mul(base.F64_add(c, ab), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aR = Fn209(m, base.F64_mul(base.F64_sub(ab, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aS = Fn209(m, base.F64_mul(base.F64_sub(X, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aT = Fn209(m, base.F64_mul(base.F64_sub(aa, c), b))
	a = m.StepsLeft
	ac = base.F64_mul(e, Y)
	ad = base.F64_add(ac, o)
	m.StepsLeft = a - 1
	aU = Fn209(m, base.F64_mul(base.F64_add(c, ad), b))
	a = m.StepsLeft
	ae = base.F64_add(f, t)
	m.StepsLeft = a - 1
	aV = Fn209(m, base.F64_mul(base.F64_sub(ae, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aW = Fn209(m, base.F64_mul(base.F64_add(c, W), b))
	a = m.StepsLeft
	af = base.F64_mul(c, float64(-3))
	m.StepsLeft = a - 1
	aX = Fn209(m, base.F64_mul(base.F64_add(af, p), b))
	a = m.StepsLeft
	ag = base.F64_add(s, t)
	m.StepsLeft = a - 1
	aY = Fn209(m, base.F64_mul(base.F64_add(c, ag), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aZ = Fn209(m, base.F64_mul(base.F64_add(af, C), b))
	a = m.StepsLeft
	ah = base.F64_add(D, j)
	m.StepsLeft = a - 1
	a0 = Fn209(m, base.F64_mul(base.F64_sub(ah, c), b))
	a = m.StepsLeft
	ai = base.F64_add(e, r)
	m.StepsLeft = a - 1
	a1 = Fn209(m, base.F64_mul(base.F64_sub(ai, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn209(m, base.F64_mul(base.F64_add(c, R), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a3 = Fn209(m, base.F64_mul(base.F64_sub(ad, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a4 = Fn209(m, base.F64_mul(base.F64_add(c, ah), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a5 = Fn209(m, base.F64_mul(base.F64_sub(base.F64_sub(j, ac), c), b))
	a = m.StepsLeft
	aj = base.F64_sub(E, e)
	m.StepsLeft = a - 1
	a6 = Fn209(m, base.F64_mul(base.F64_add(c, aj), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a7 = Fn209(m, base.F64_mul(base.F64_add(c, S), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a8 = Fn209(m, base.F64_mul(base.F64_add(c, ae), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a9 = Fn209(m, base.F64_mul(base.F64_add(c, ai), b))
	a = m.StepsLeft
	ak = base.F64_add(f, base.F64_sub(q, base.F64_add(g, g)))
	m.StepsLeft = a - 1
	ba = Fn209(m, base.F64_mul(base.F64_sub(ak, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bb = Fn209(m, base.F64_mul(base.F64_add(Z, p), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bc = Fn209(m, base.F64_mul(base.F64_sub(base.F64_add(e, E), c), b))
	a = m.StepsLeft
	al = base.F64_add(base.F64_add(g, h), f)
	m.StepsLeft = a - 1
	bd = Fn209(m, base.F64_mul(base.F64_sub(al, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	be = Fn209(m, base.F64_mul(base.F64_add(c, al), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bf = Fn209(m, base.F64_mul(base.F64_sub(base.F64_add(s, l), c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bg = Fn209(m, base.F64_mul(base.F64_sub(aj, c), b))
	a = m.StepsLeft
	am = base.F64_add(e, F)
	m.StepsLeft = a - 1
	bh = Fn209(m, base.F64_mul(base.F64_add(c, am), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bi = Fn209(m, base.F64_mul(base.F64_sub(base.F64_add(s, r), c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bj = Fn209(m, base.F64_mul(base.F64_add(c, base.F64_add(D, l)), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bk = Fn209(m, base.F64_mul(base.F64_sub(ag, c), b))
	a = m.StepsLeft
	an = base.F64_sub(V, g)
	m.StepsLeft = a - 1
	bl = Fn209(m, base.F64_mul(base.F64_sub(base.F64_sub(an, e), c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bm = Fn209(m, base.F64_mul(base.F64_sub(am, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bn = Fn209(m, base.F64_mul(base.F64_sub(base.F64_add(e, t), c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bo = Fn209(m, base.F64_mul(base.F64_sub(base.F64_sub(F, e), c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bp = Fn209(m, base.F64_mul(base.F64_sub(base.F64_add(f, an), c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bq = Fn209(m, base.F64_mul(base.F64_add(c, ak), b))
	a = m.StepsLeft
	ao = base.F64_add(base.F64_mul(l0, float64(131.849)), float64(119.75))
	m.StepsLeft = a - 1
	br = Fn209(m, base.F64_mul(base.F64_add(ao, c), b))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bs = Fn209(m, base.F64_mul(base.F64_sub(ao, c), b))
	a = m.StepsLeft
	ap = float64(360)
	m.StepsLeft = a - 1
	G = Fn578(m, base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(l0, float64(-0.0015786)), float64(481267.88123421)), base.F64_div(H, float64(538841))), base.F64_div(i, float64(-6.5194e+07)))), float64(218.3164477)), ap)
	a = m.StepsLeft
	if base.F64_lt(G, K) != 0 {
		u = base.F64_add(G, ap)
	} else {
		u = G
	}
	v = float64(0.017453292519943295)
	m.StepsLeft = a - 1
	bt = Fn209(m, base.F64_mul(u, v))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bu = Fn209(m, base.F64_mul(base.F64_sub(u, e), v))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bv = Fn209(m, base.F64_mul(base.F64_add(e, u), v))
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bw = Fn209(m, base.F64_mul(base.F64_add(base.F64_mul(l0, float64(481266.484)), float64(313.45)), v))
	a = m.StepsLeft
	w = float64(1e+06)
	d = base.F64_add(base.F64_add(base.F64_mul(l0, float64(-0.002516)), float64(1)), base.F64_mul(l0, base.F64_mul(l0, float64(-7.4e-06))))
	aq = base.F64_mul(d, float64(223))
	ar = base.F64_mul(d, float64(-220))
	as = float64(115)
	m.StepsLeft = a
	return base.F64_add(base.F64_div(base.F64_mul(bw, float64(382)), w), base.F64_add(base.F64_add(base.F64_div(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(at, float64(5.128122e+06)), base.F64_mul(au, float64(280602))), base.F64_mul(av, float64(277693))), base.F64_mul(aw, float64(173237))), base.F64_mul(ax, float64(55413))), base.F64_mul(ay, float64(46271))), base.F64_mul(az, float64(32573))), base.F64_mul(aA, float64(17198))), base.F64_mul(aB, float64(9266))), base.F64_mul(aC, float64(8822))), base.F64_mul(aD, base.F64_mul(d, float64(8216)))), base.F64_mul(aE, float64(4324))), base.F64_mul(aF, float64(4200))), base.F64_mul(aG, base.F64_mul(d, float64(-3359)))), base.F64_mul(aH, base.F64_mul(d, float64(2463)))), base.F64_mul(aI, base.F64_mul(d, float64(2211)))), base.F64_mul(aJ, base.F64_mul(d, float64(2065)))), base.F64_mul(aK, base.F64_mul(d, float64(-1870)))), base.F64_mul(aL, float64(1828))), base.F64_mul(aM, base.F64_mul(d, float64(-1794)))), base.F64_mul(aN, float64(-1749))), base.F64_mul(aO, base.F64_mul(d, float64(-1565)))), base.F64_mul(aP, float64(-1491))), base.F64_mul(aQ, base.F64_mul(d, float64(-1475)))), base.F64_mul(aR, base.F64_mul(d, float64(-1410)))), base.F64_mul(aS, base.F64_mul(d, float64(-1344)))), base.F64_mul(aT, float64(-1335))), base.F64_mul(aU, float64(1107))), base.F64_mul(aV, float64(1021))), base.F64_mul(aW, float64(833))), base.F64_mul(aX, float64(777))), base.F64_mul(aY, float64(671))), base.F64_mul(aZ, float64(607))), base.F64_mul(a0, float64(596))), base.F64_mul(a1, base.F64_mul(d, float64(491)))), base.F64_mul(a2, float64(-451))), base.F64_mul(a3, float64(439))), base.F64_mul(a4, float64(422))), base.F64_mul(a5, float64(421))), base.F64_mul(a6, base.F64_mul(d, float64(-366)))), base.F64_mul(a7, base.F64_mul(d, float64(-351)))), base.F64_mul(a8, float64(331))), base.F64_mul(a9, base.F64_mul(d, float64(315)))), base.F64_mul(ba, base.F64_mul(d, base.F64_mul(d, float64(302))))), base.F64_mul(bb, float64(-283))), base.F64_mul(bc, base.F64_mul(d, float64(-229)))), base.F64_mul(bd, aq)), base.F64_mul(aq, be)), base.F64_mul(bf, ar)), base.F64_mul(ar, bg)), base.F64_mul(bh, float64(-185))), base.F64_mul(bi, base.F64_mul(d, float64(181)))), base.F64_mul(bj, base.F64_mul(d, float64(-177)))), base.F64_mul(bk, float64(176))), base.F64_mul(bl, base.F64_mul(d, float64(166)))), base.F64_mul(bm, float64(-164))), base.F64_mul(bn, float64(132))), base.F64_mul(bo, float64(-119))), base.F64_mul(bp, base.F64_mul(d, as))), base.F64_mul(bq, base.F64_mul(d, base.F64_mul(d, float64(107))))), w), base.F64_div(base.F64_mul(base.F64_add(br, bs), float64(175)), w)), base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(bu, float64(127)), base.F64_mul(bt, float64(-2235))), base.F64_mul(bv, as)), w)))
}
func Fn777(m *base.Module, l0 int32) int32 {
	return 127
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, du, d, H, bE, x, aF, aG, bF, dv, bG, bH, bI, ad, aH, dw int32
	var dx, dy, dz, dA, i, h, bJ, bK, c, dB, dC, e, y, aI, aJ, z int32
	var bL, bM, aK, dD, ae, bN, I, aL, aM, bO, bP, bQ, bR, af, aN, bS int32
	var J, aO, bT, bU, bV, aP, p, bW, bX, K, aQ, aR, bY, bZ, b0, b1 int32
	var aS, b2, b3, aT, aU, ag, aV, b4, b5, b6, b7, dE, b8, t, ah, f int32
	var ai, b9, aW, ca, aX, q, aY, cb, aZ, cc, aj, a0, ak, dF, cd, ce int32
	var L, a1, a2, cf, cg, ch, ci, cj, al, a3, ck, cl, cm, cn, N, a4 int32
	var a5, co, cp, cq, cr, O, a6, a7, cs, u, am, A, a8, a9, ct, cu int32
	var cv, an, ba, s, cw, cx, P, bb, bc, cy, cz, cA, cB, ao, cC, cD int32
	var ap, r, bd, cE, be, aq, cF, Q, bf, bg, cG, cH, cI, cJ, ar, bh int32
	var cK, B, C, D, E, o, bi, cL, bj, cM, bk, cN, bl, cO, F, as int32
	var R, dG, cP, cQ, S, bm, bn, cR, cS, cT, cU, cV, at, bo, bp, au int32
	var T, U, av, cW, dH, dI, v, cX, V, bq, cY, cZ, c0, br, j, bs int32
	var c1, c2, W, bt, bu, c3, c4, c5, c6, X, aw, Y, dJ, dK, dL, bv int32
	var c7, k, l, n, g, dM, bw, Z, bx, c8, c9, dN, da, dO, G, ax int32
	var by, db, dc, ay, aa, dd, bz, az, dP, de, df, dg, dh, aA, di, dj int32
	var dQ, aB, bA, dR, dk, dl, bB, dm, dn, aC, do, dp, dS, bC, aD, dT int32
	var dq, dU, dV, dr, aE, ab, dW, dX, dY, w int32
	var ds, bD, dt int64
	ac = 0
	du = m.G0
	d = du - 32
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = ac
	ds = *(*int64)(unsafe.Add(b, uint32(l1)))
	H = base.I32_wrap_i64(ds)
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = H
	bE = base.I32_wrap_i64(int64(uint64(ds) >> 32))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = bE
	if H == ac {
		goto B
	}
	x = 0
	aF = ac
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(x+bE))))
	if uint32((aG&223-65)&255) < 26 {
		bG = 1
		goto k
	}
	if uint32((aG-48)&255) < 10 {
		bG = 2
		goto k
	}
	bF = 0
	if base.B2i32(base.B2i32(x == bF)|base.B2i32(aG != 45) == bF)&base.B2i32(uint32(x+1) < uint32(H)) != 0 {
		ad = x
		aH = aF
		goto f
	}
	dv = 4
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(dv)
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
D:
	m.StepsLeft = a - 1
	Fn2198(m, d+5, d+20, l2, d+8)
	b = m.M
	a = m.StepsLeft
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	if dw&1 == 0 {
		goto E
	}
	dz = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if dz != 1 {
		goto F
	}
	i = l2 + 52
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bJ = 1
	bK = h + bJ
	c = *(*int32)(unsafe.Add(b, uint32(d)+24))
	dB = *(*int32)(unsafe.Add(b, uint32(d)+8))
	dC = *(*int32)(unsafe.Add(b, uint32(d)+28))
	e = dC
	y = dB
	bD = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = h + y
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if uint32((aJ-65)&255) < 26 {
		goto H
	}
	z = aJ
I:
	bL = z & 255
	if bL != 120 {
		goto J
	}
	if uint32(c) <= uint32(e) {
		goto c
	}
	bS = c - e
	J = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(J+(e+h)))))
	bT = 255
	if base.B2i32(uint32((aO-48)&bT) < 10)|base.B2i32(uint32((aO&-33-65)&bT) < 26) == 0 {
		goto L
	}
	bV = J + 1
	if bS != bV {
		J = bV
		goto K
	}
	aP = bS
M:
	if 7 < uint32(aP-1) {
		goto c
	}
	p = aP + e + 1
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(p) {
		goto O
	}
	bW = c - p
	bX = 0
	K = bX
	aQ = bX
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(K+(p+h)))))
	if uint32((aR&223-65)&255) < 26 {
		goto Q
	}
	if 10 <= uint32((aR-48)&255) {
		goto R
	}
	bY = 2
S:
	bZ = bY | aQ
	b0 = K + 1
	if bW != b0 {
		K = b0
		aQ = bZ
		goto P
	}
	aS = bW
	b2 = bZ
T:
	b3 = 1
	if uint32(aS-b3) < 8 {
		p = aS + p + b3
		goto N
	}
	aT = b2
U:
	if uint32(p) <= uint32(e) {
		goto c
	}
	aU = p - y
	m.StepsLeft = a - 1
	ag = Fn909(m, aU)
	b = m.M
	a = m.StepsLeft
	if aU != 0 {
		goto V
	}
W:
	aV = p + (y ^ -1)
	b4 = 0
	b5 = base.B2i32(aV == b4)
	if b5|b5 == b4 {
		goto X
	}
Y:
	b6 = 0
	*(*uint8)(unsafe.Add(b, uint32(aV+ag))) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(b, uint32(l2)+72))
	*(*int32)(unsafe.Add(b, uint32(l2)+72)) = ag
	if b7 == b6 {
		aE = aT
		ab = d
		goto g
	}
	m.StepsLeft = a - 1
	Fn1062(m, b7)
	b = m.M
	a = m.StepsLeft
	aE = aT
	ab = d
g:
	if aE&255 != 0 {
		goto Z
	}
	dX = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(dX)
	w = ab
b:
	m.G0 = w + 32
	m.StepsLeft = a
	return
f:
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(aH)
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = ad + 1
	goto D
B:
	ad = 0
	aH = ac
	goto f
aa:
	ad = H
	aH = bH
	goto f
k:
	bH = bG | aF
	bI = x + 1
	if H != bI {
		x = bI
		aF = bH
		goto C
	}
	goto aa
E:
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	dy = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(dy)
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(dx)
	w = d
	goto b
ab:
	dY = 1
	*(*uint16)(unsafe.Add(b, uint32(l0)+1)) = uint16(dY)
	m.StepsLeft = a - 1
	Fn1062(m, Z)
	b = m.M
	a = m.StepsLeft
	w = d
	goto b
F:
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aE = dA
	ab = d
	goto g
ac:
	aE = n
	ab = d
	goto g
l:
	switch bL - 116 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	if 6 < uint32(t-2) {
		goto h
	}
	s = f
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(s) {
		bv = s
		goto m
	}
	cw = c - s
	cx = 0
	P = cx
	bb = cx
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(P+(s+h)))))
	if uint32((bc&223-65)&255) < 26 {
		goto ah
	}
	if 10 <= uint32((bc-48)&255) {
		goto ai
	}
	cy = 2
aj:
	cz = cy | bb
	cA = P + 1
	if cw != cA {
		P = cA
		bb = cz
		goto ag
	}
	ao = cw
	cC = cz
ak:
	cD = ao + s + 1
	if uint32(ao-2) < 7 {
		s = cD
		goto af
	}
	k = ao
	l = cD
	n = cC
	g = s
a:
	if uint32(ai) < uint32(g) {
		goto al
	}
h:
	dM = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+1)) = uint16(dM)
	w = d
	goto b
am:
	b8 = 0
	t = b8
	ah = 4
	f = e
	ai = b8
	goto l
H:
	z = aJ + 32
	goto I
J:
	bM = z - 48
	if uint32(bM&255) < 10 {
		aK = bM
		goto n
	}
	if uint32((z-65)&255) <= 25 {
		goto an
	}
	aK = z - 87
n:
	dt = int64(2) << (uint(base.I64_extend_i32_u(aK)) % 64)
	if base.B2i32(dt&bD == 0) == 0 {
		goto ao
	}
	ae = 0
	if uint32(c) <= uint32(e) {
		af = ae
		aN = ae
		goto o
	}
	bN = c - e
	I = ae
	aL = ae
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(I+(e+h)))))
	if uint32((aM&223-65)&255) < 26 {
		goto aq
	}
	if 10 <= uint32((aM-48)&255) {
		goto ar
	}
	bO = 2
as:
	bP = bO | aL
	bQ = I + 1
	if bN != bQ {
		I = bQ
		aL = bP
		goto ap
	}
	af = bN
	aN = bP
o:
	t = af
	ah = aN
	f = af + e + 1
	ai = e
	goto l
an:
	aK = z - 55
	goto n
ao:
	dD = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+1)) = uint16(dD)
	w = d
	goto b
ar:
	bR = I + e
	if base.B2i32(aM != 45)|base.B2i32(uint32(bR) <= uint32(e))|base.B2i32(uint32(c) <= uint32(bR+1)) != 0 {
		goto am
	}
	af = I
	aN = aL
	goto o
aq:
	bO = 1
	goto as
c:
	dE = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+1)) = uint16(dE)
	w = d
	goto b
L:
	bU = J + e
	if base.B2i32(aO != 45)|base.B2i32(uint32(bU) <= uint32(e)) != 0 {
		goto c
	}
	if uint32(bU+1) < uint32(c) {
		aP = J
		goto M
	}
	goto c
O:
	aT = 0
	goto U
R:
	b1 = K + p
	if base.B2i32(aR != 45)|base.B2i32(uint32(b1) <= uint32(p))|base.B2i32(uint32(c) <= uint32(b1+1)) != 0 {
		goto c
	}
	aS = K
	b2 = aQ
	goto T
Q:
	bY = 1
	goto S
V:
	base.MemoryFill(m, ag, int32(0), aU)
	goto W
X:
	base.MemoryCopy(m, ag, aI, aV)
	goto Y
al:
	bw = g - y
	m.StepsLeft = a - 1
	Z = Fn909(m, bw)
	b = m.M
	a = m.StepsLeft
	if bw != 0 {
		goto at
	}
au:
	bx = g + (y ^ -1)
	c8 = 0
	c9 = base.B2i32(bx == c8)
	if c9|c9 == c8 {
		goto av
	}
aw:
	dN = 0
	*(*uint8)(unsafe.Add(b, uint32(bx+Z))) = uint8(dN)
	da = *(*int32)(unsafe.Add(b, uint32(l2)+56))
	dO = *(*int32)(unsafe.Add(b, uint32(l2)+60))
	if da == dO {
		goto ax
	}
	dq = da
ay:
	dU = *(*int32)(unsafe.Add(b, uint32(l2)+52))
	*(*int32)(unsafe.Add(b, uint32(dU+dq<<2))) = Z
	dV = *(*int32)(unsafe.Add(b, uint32(l2)+56))
	dr = 1
	*(*int32)(unsafe.Add(b, uint32(l2)+56)) = dV + dr
	if k == dr {
		e = l
		y = g
		bD = dt | bD
		goto G
	}
	goto ac
m:
	c7 = 0
	k = c7
	l = bv + 1
	n = c7
	g = bv
	goto a
p:
	if bp != 2 {
		goto az
	}
	av = 2
	cW = U + h
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	if 25 < uint32((dH&223-65)&255) {
		goto aA
	}
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(cW+1))))
	if 9 < uint32((dI-48)&255) {
		goto aB
	}
	v = T
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(v) {
		goto d
	}
	cX = c - v
	V = 0
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(V+(v+h)))))
	cY = 255
	if base.B2i32(uint32((bq-48)&cY) < 10)|base.B2i32(uint32((bq&-33-65)&cY) < 26) == 0 {
		goto aE
	}
	c0 = V + 1
	if cX != c0 {
		V = c0
		goto aD
	}
	br = cX
aF:
	if 5 < uint32(br-3) {
		goto d
	}
	j = br + v + 1
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(j) {
		bv = j
		goto m
	}
	bs = j + h
	c1 = c - j
	c2 = 0
	W = c2
	bt = c2
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(W+bs))))
	if uint32((bu&223-65)&255) < 26 {
		goto aI
	}
	if 10 <= uint32((bu-48)&255) {
		goto aJ
	}
	c3 = 2
aK:
	c4 = c3 | bt
	c5 = W + 1
	if c1 != c5 {
		W = c5
		bt = c4
		goto aH
	}
	X = c1
	aw = c4
aL:
	Y = X + j + 1
	if uint32(X-3) < 6 {
		j = Y
		goto aG
	}
	if uint32(j) <= uint32(v) {
		goto d
	}
	if X != 2 {
		goto aM
	}
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if 25 < uint32((dJ&223-65)&255) {
		goto aN
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(bs+1))))
	if uint32((dK-48)&255) <= 9 {
		v = Y
		goto aC
	}
	k = av
	l = Y
	n = aw
	g = j
	goto a
aO:
	bp = t
	au = ah
	T = f
	U = ai
	goto p
e:
	bi = B
	bj = C
	bk = D
	bl = E
	o = bi
	cL = bj
	cM = bk
	cN = bl
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cO = c - o
	F = cL
	as = cN
	R = cM
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) <= 4 {
		goto aR
	}
	if uint32(F) <= 8 {
		goto q
	}
	k = F
	l = o
	n = as
	g = R
	goto a
aS:
	B = f
	C = 0
	D = 0
	E = 4
	goto e
r:
	switch bd&255 - 1 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		be = bd
	}
s:
	B = r
	C = ap
	D = cE
	E = be
	goto e
aV:
	ap = O
	r = u
	bd = a6
	cE = f
	goto r
aW:
	B = u
	C = 0
	D = 0
	E = 4
	goto e
ad:
	if base.B2i32(ah&255 != 1)|base.B2i32(uint32(t) < 2) != 0 {
		goto aO
	}
	ck = 4
	if (base.B2i32(t == ck)|base.B2i32(8 < uint32(t)))&base.B2i32(uint32(ck) <= uint32(t)) != 0 {
		goto h
	}
	if uint32(c) <= uint32(f) {
		goto aX
	}
	cm = c - f
	cn = 0
	N = cn
	a4 = cn
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(N+(f+h)))))
	if uint32((a5&223-65)&255) < 26 {
		goto aZ
	}
	if 10 <= uint32((a5-48)&255) {
		goto a0
	}
	co = 2
a1:
	cp = co | a4
	cq = N + 1
	if cm != cq {
		N = cq
		a4 = cp
		goto aY
	}
	O = cm
	a6 = cp
a2:
	a7 = O + f
	cs = 1
	u = a7 + cs
	if base.B2i32(a6&255 != cs)|base.B2i32(O != 4) != 0 {
		goto aV
	}
	am = 0
	if uint32(c) <= uint32(u) {
		an = am
		ba = am
		goto t
	}
	A = am
	a8 = am
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(A+(a7+bK)))))
	if uint32((a9&223-65)&255) < 26 {
		goto a4
	}
	if 10 <= uint32((a9-48)&255) {
		goto a5
	}
	ct = 2
a6:
	cu = ct | a8
	cv = A + 1
	if c-bJ-f-O != cv {
		A = cv
		a8 = cu
		goto a3
	}
	an = c - u
	ba = cu
t:
	ap = an
	r = an + u + 1
	bd = ba
	cE = u
	goto r
ae:
	aW = t
	aX = ah
	aY = f
	aZ = ai
	b9 = aW
	ca = aX
	q = aY
	cb = aZ
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = c - q
	aj = b9
	a0 = ca
	ak = cb
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aj == 2 {
		goto a9
	}
	if uint32(aj-3) <= 5 {
		goto u
	}
	k = aj
	l = q
	n = a0
	g = ak
	goto a
ba:
	aW = al
	aX = a3
	aY = al + q + 1
	aZ = q
	b9 = aW
	ca = aX
	q = aY
	cb = aZ
	goto a7
u:
	if uint32(c) <= uint32(q) {
		goto bb
	}
	ce = 0
	L = ce
	a1 = ce
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(L+(h+q)))))
	if uint32((a2&223-65)&255) < 26 {
		goto bd
	}
	if 10 <= uint32((a2-48)&255) {
		goto be
	}
	cf = 2
bf:
	cg = cf | a1
	ch = L + 1
	if cc != ch {
		L = ch
		a1 = cg
		goto bc
	}
	al = cc
	a3 = cg
v:
	goto ba
a9:
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(ak+bK))))
	if uint32((dF&223-65)&255) < 26 {
		goto u
	}
	k = 2
	l = q
	n = a0
	g = ak
	goto a
bb:
	cd = 0
	al = cd
	a3 = cd
	goto v
be:
	ci = 0
	cj = L + q
	if base.B2i32(a2 != 45)|base.B2i32(uint32(cj) <= uint32(q))|base.B2i32(uint32(c) <= uint32(cj+1)) != 0 {
		aj = ci
		a0 = 4
		ak = ci
		goto a8
	}
	al = L
	a3 = a1
	goto v
bd:
	cf = 1
	goto bf
aX:
	cl = 0
	B = f + 1
	C = cl
	D = f
	E = cl
	goto e
a0:
	cr = N + f
	if base.B2i32(a5 != 45)|base.B2i32(uint32(cr) <= uint32(f))|base.B2i32(uint32(c) <= uint32(cr+1)) != 0 {
		goto aS
	}
	O = N
	a6 = a4
	goto a2
aZ:
	co = 1
	goto a1
a5:
	if base.B2i32(a9 != 45)|base.B2i32(uint32(A+u) <= uint32(u))|base.B2i32(uint32(c) <= uint32(A+a7+2)) != 0 {
		goto aW
	}
	an = A
	ba = a8
	goto t
a4:
	ct = 1
	goto a6
ai:
	cB = P + s
	if base.B2i32(bc != 45)|base.B2i32(uint32(cB) <= uint32(s))|base.B2i32(uint32(c) <= uint32(cB+1)) != 0 {
		goto h
	}
	ao = P
	cC = bb
	goto ak
ah:
	cy = 1
	goto aj
w:
	aq = 0
	if uint32(c) <= uint32(r) {
		ar = aq
		bh = aq
		goto x
	}
	cF = c - r
	Q = aq
	bf = aq
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(Q+(r+h)))))
	if uint32((bg&223-65)&255) < 26 {
		goto bh
	}
	if 10 <= uint32((bg-48)&255) {
		goto bi
	}
	cG = 2
bj:
	cH = cG | bf
	cI = Q + 1
	if cF != cI {
		Q = cI
		bf = cH
		goto bg
	}
	ar = cF
	bh = cH
x:
	B = ar + r + 1
	C = ar
	D = r
	E = bh
	goto e
aT:
	if ap == 2 {
		goto w
	}
	be = 1
	goto s
aU:
	if ap == 3 {
		goto w
	}
	be = 2
	goto s
bk:
	cK = 0
	B = r
	C = cK
	D = cK
	E = 4
	goto e
bi:
	cJ = Q + r
	if base.B2i32(bg != 45)|base.B2i32(uint32(cJ) <= uint32(r))|base.B2i32(uint32(c) <= uint32(cJ+1)) != 0 {
		goto bk
	}
	ar = Q
	bh = bf
	goto x
bh:
	cG = 1
	goto bj
bl:
	bi = at + o + 1
	bj = at
	bk = o
	bl = bo
	o = bi
	cL = bj
	cM = bk
	cN = bl
	goto aP
q:
	if uint32(c) <= uint32(o) {
		goto bm
	}
	cQ = 0
	S = cQ
	bm = cQ
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(S+(h+o)))))
	if uint32((bn&223-65)&255) < 26 {
		goto bo
	}
	if 10 <= uint32((bn-48)&255) {
		goto bp
	}
	cR = 2
bq:
	cS = cR | bm
	cT = S + 1
	if cO != cT {
		S = cT
		bm = cS
		goto bn
	}
	at = cO
	bo = cS
y:
	goto bl
aR:
	if F != 4 {
		goto br
	}
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(R+h))))
	if uint32((dG-48)&255) < 10 {
		goto q
	}
	k = 4
	l = o
	n = as
	g = R
	goto a
br:
	bp = F
	au = as
	T = o
	U = R
	goto p
bm:
	cP = 0
	at = cP
	bo = cP
	goto y
bp:
	cU = 0
	cV = S + o
	if base.B2i32(bn != 45)|base.B2i32(uint32(cV) <= uint32(o))|base.B2i32(uint32(c) <= uint32(cV+1)) != 0 {
		F = cU
		as = 4
		R = cU
		goto aQ
	}
	at = S
	bo = bm
	goto y
bo:
	cR = 1
	goto bq
az:
	k = bp
	l = T
	n = au
	g = U
	goto a
aA:
	k = av
	l = T
	n = au
	g = U
	goto a
aB:
	k = av
	l = T
	n = au
	g = U
	goto a
d:
	dL = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+1)) = uint16(dL)
	w = d
	goto b
aE:
	cZ = V + v
	if base.B2i32(bq != 45)|base.B2i32(uint32(cZ) <= uint32(v)) != 0 {
		goto d
	}
	if uint32(cZ+1) < uint32(c) {
		br = V
		goto aF
	}
	goto d
aJ:
	c6 = W + j
	if base.B2i32(bu != 45)|base.B2i32(uint32(c6) <= uint32(j))|base.B2i32(uint32(c) <= uint32(c6+1)) != 0 {
		goto d
	}
	X = W
	aw = bt
	goto aL
aI:
	c3 = 1
	goto aK
aM:
	k = X
	l = Y
	n = aw
	g = j
	goto a
aN:
	k = av
	l = Y
	n = aw
	g = j
	goto a
at:
	base.MemoryFill(m, Z, int32(0), bw)
	goto au
av:
	base.MemoryCopy(m, Z, aI, bx)
	goto aw
ax:
	G = *(*int32)(unsafe.Add(b, uint32(i)))
	if G == i+12 {
		ay = 4
		goto z
	}
	ax = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if ax == 0 {
		ay = 1
		goto z
	}
	if 268435455 < uint32(ax) {
		goto bs
	}
	by = 1
	db = 3
	dc = ax << (uint(db) % 32)
	ay = ax<<(uint(by)%32) | base.B2i32(uint32(db) < uint32(by<<(uint(0-base.I32_clz(dc-by))%32)-dc))
z:
	m.StepsLeft = a - 1
	aa = Fn1061(m, ay<<2)
	b = m.M
	a = m.StepsLeft
	if i+12 == G {
		goto bt
	}
	if aa == 0 {
		goto bu
	}
	dQ = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if dQ == 0 {
		bC = G
		goto A
	}
	aB = G
	bA = aa
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dR = *(*int32)(unsafe.Add(b, uint32(aB)))
	*(*int32)(unsafe.Add(b, uint32(aB))) = 0
	*(*int32)(unsafe.Add(b, uint32(bA))) = dR
	dk = 4
	dl = aB + dk
	bB = *(*int32)(unsafe.Add(b, uint32(i)))
	dm = *(*int32)(unsafe.Add(b, uint32(i)+4))
	dn = bB + dm<<2
	if uint32(dl) < uint32(dn) {
		aB = dl
		bA = bA + dk
		goto bv
	}
	if dm == 0 {
		goto bw
	}
	aC = bB
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	do = *(*int32)(unsafe.Add(b, uint32(aC)))
	*(*int32)(unsafe.Add(b, uint32(aC))) = 0
	if do != 0 {
		goto by
	}
bz:
	dp = aC + 4
	if uint32(dp) < uint32(dn) {
		aC = dp
		goto bx
	}
	dS = *(*int32)(unsafe.Add(b, uint32(i)))
	bC = dS
A:
	m.StepsLeft = a - 1
	Fn1062(m, bC)
	b = m.M
	a = m.StepsLeft
i:
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = ay
	*(*int32)(unsafe.Add(b, uint32(i))) = aa
	aD = 1
j:
	if aD == 0 {
		goto ab
	}
	dT = *(*int32)(unsafe.Add(b, uint32(l2)+56))
	dq = dT
	goto ay
bs:
	aD = 0
	goto j
bt:
	if aa == 0 {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if dd == 0 {
		goto i
	}
	bz = aa
	az = G
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dP = *(*int32)(unsafe.Add(b, uint32(az)))
	*(*int32)(unsafe.Add(b, uint32(az))) = 0
	*(*int32)(unsafe.Add(b, uint32(bz))) = dP
	de = 4
	df = az + de
	if uint32(df) < uint32(G+dd<<2) {
		bz = bz + de
		az = df
		goto bB
	}
	dg = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if dg == 0 {
		goto i
	}
	dh = *(*int32)(unsafe.Add(b, uint32(i)))
	aA = dh
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	di = *(*int32)(unsafe.Add(b, uint32(aA)))
	*(*int32)(unsafe.Add(b, uint32(aA))) = 0
	if di != 0 {
		goto bD
	}
bE:
	dj = aA + 4
	if uint32(dj) < uint32(dh+dg<<2) {
		aA = dj
		goto bC
	}
	goto i
bA:
	aD = 0
	goto j
bD:
	m.StepsLeft = a - 1
	Fn1062(m, di)
	b = m.M
	a = m.StepsLeft
	goto bE
bu:
	aD = 0
	goto j
bw:
	bC = bB
	goto A
by:
	m.StepsLeft = a - 1
	Fn1062(m, do)
	b = m.M
	a = m.StepsLeft
	goto bz
Z:
	dW = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+1)) = uint16(dW)
	w = ab
	goto b
}
func Fn2801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dm, c, p, a5, a6, dn, a7, a8, do, dp, a9, ba, dq, dr, aw, ds int32
	var ax, dt, du, e, bb, bc, bd, j, be, dv, dw, dx, ay, dy, az, dz int32
	var dA, dB, dC, dD, R, dE, dF, dG, dH, dI, S, dJ, bf, T, dK, dL int32
	var bg, bh, dM, bi, bj, dN, dO, bk, s, bl, U, dP, dQ, dR, bm, V int32
	var dS, dT, dU, dV, dW, dX, dY, bn, bo, bp, dZ, bq, br, aA, d0, d1 int32
	var aB, d2, aC, d3, aD, d4, d5, f, bs, bt, bu, i, bv, d6, d7, d8 int32
	var aE, d9, aF, ea, eb, ec, ed, ee, W, ef, eg, eh, ei, ej, X, ek int32
	var bw, Y, bx, by, el, bz, bA, bB, em, bC, en, bD, eo, bE, bF, ep int32
	var z, eq, A, bG, bH, er, bI, bJ, es, et, bK, bL, aG, bM, B, bN int32
	var aH, eu, bO, ev, ew, bP, q, bQ, ex, ey, bR, bS, aI, bT, bU, ez int32
	var C, eA, w, bV, bW, bX, Z, aa, eB, eC, ab, aJ, bY, bZ, eD, eE int32
	var eF, aK, eG, D, b0, b1, eH, eI, b2, b3, E, aL, eJ, b4, eK, eL int32
	var eM, eN, eO, k, b5, eP, eQ, eR, aM, b6, aN, aO, b7, eS, b8, b9 int32
	var ca, eT, F, cb, cc, eU, cd, ce, eV, eW, cf, cg, aP, eX, G, ch int32
	var ci, eY, cj, ck, eZ, e0, cl, cm, aQ, aR, x, d, e1, aS, e2, cn int32
	var aT, e3, e4, g, co, cp, cq, l, cr, e5, e6, e7, aU, e8, aV, e9 int32
	var fa, fb, fc, fd, ac, fe, ff, fg, fh, fi, ad, fj, cs, ae, af, ct int32
	var fk, ag, H, fl, cu, cv, t, fm, ah, aW, ai, fn, I, J, fo, aj int32
	var K, cw, L, fp, fq, cx, cy, cz, aX, ak, N, fr, cA, O, aY, cB int32
	var fs, ft, cC, cD, cE, aZ, cF, y, fu, cG, cH, fv, cI, cJ, fw, fx int32
	var cK, cL, fy, cM, u, cN, al, fz, fA, fB, cO, am, fC, fD, fE, fF int32
	var fG, fH, fI, cP, fJ, cQ, P, cR, a0, fK, cS, fL, fM, cT, n, o int32
	var cU, an, fN, fO, fP, cV, ao, fQ, fR, fS, fT, fU, fV, fW, fX, cW int32
	var cX, cY, cZ, fY, c0, c1, fZ, f0, c2, f1, f2, f3, a1, f4, a2, f5 int32
	var f6, h, c3, c4, c5, v, c6, f7, f8, f9, a3, ga, a4, gb, gc, gd int32
	var ge, gf, ap, gg, gh, gi, gj, gk, aq, gl, c7, ar, gm, gn, gp, Q int32
	var c8, c9, gq, da, db, gr, gs, dc, dd, as, at, de, au, gt, gu, gv int32
	var df, av, gw, gx, gy, gz, gA, gB, gC, gD, dg, gE, dh, di, r int32
	var gF, dj, dk, gG, gH, dl int64
	dm = m.G0
	c = dm - 96
	m.G0 = c
	p = l0 + 936
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a5 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	do = Fn3341(m, p, c+48, 2)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto D
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	a9 = dp
E:
	if a9&255 == 13 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 202, 0, 1)
	a = m.M
	b = m.StepsLeft
D:
	r = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return r
F:
	ba = l0 + 628
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gF = *(*int64)(unsafe.Add(a, uint32(ba+dq<<5)))
	dr = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(dr)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aw + 16
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ds
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = c + 48
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(du)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(bb)+36)) = bd
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == j {
		goto G
	}
	dw = *(*int32)(unsafe.Add(a, uint32(be)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if ay == 0 {
		goto H
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+140))
	S = *(*int32)(unsafe.Add(a, uint32(dI+ay<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ay - 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+392)))
	if dJ == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bf == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
l:
	base.MemoryFill(m, S, int32(0), int32(393))
	T = S
m:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	if T == 0 {
		s = j
		goto c
	}
	m.StepsLeft = b - 1
	dK = Fn2775(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		s = j
		goto c
	}
	m.StepsLeft = b - 1
	dL = Fn2633(m, l0, c+48)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		s = j
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bg != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	dN = Fn3341(m, p, c+95, 2)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		s = j
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	bk = dO
J:
	if bk&255 != 14 {
		goto K
	}
	s = 1
c:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bl != 0 {
		goto L
	}
M:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bm != 0 {
		goto N
	}
O:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	bn = 0
	if s == bn {
		r = bn
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bo != 0 {
		goto P
	}
	aA = 0
	m.StepsLeft = b - 1
	d0 = Fn3341(m, p, c+47, aA)
	a = m.M
	b = m.StepsLeft
	if d0 == aA {
		r = aA
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	aB = d1
Q:
	if aB&255 == 47 {
		goto R
	}
	cW = 0
	cX = aB
S:
	if cX&255 == 48 {
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gD + dg
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gE - dg) & 3
	dh = 0
U:
	if dh|cW != 0 {
		goto V
	}
	di = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 184, di, 1)
	a = m.M
	b = m.StepsLeft
	r = di
	goto b
C:
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a5 - a6
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a7 = (dn + a6) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a7<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a8)
	a9 = a8
	goto E
G:
	dv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, dv, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	s = j
	goto c
H:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = dy + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dz) < uint32(az) {
		goto W
	}
X:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(dB) < uint32(az) {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	R = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		base.MemoryFill(m, R, int32(0), int32(400))
		dE = *(*int32)(unsafe.Add(a, uint32(e)))
		dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(dE+dF<<2))) = R
		dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = dG + 1
		T = R
		goto m
	}
n:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+73)) = uint8(dH)
	T = 0
	goto m
W:
	m.StepsLeft = b - 1
	dA = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		goto n
	}
	goto X
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	dD = Fn2953(m, e+140, az-dC)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto n
	}
	goto Z
I:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bg - bh
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bi = (dM + bh) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bi
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bi<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(bj)
	bk = bj
	goto J
K:
	m.StepsLeft = b - 1
	Fn11116(m, l0, 196, 192, base.I32_wrap_i64(gF), 1028)
	a = m.M
	b = m.StepsLeft
	s = j
	goto c
L:
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dP = *(*int32)(unsafe.Add(a, uint32(U)+700))
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+704))
	*(*int32)(unsafe.Add(a, uint32(dP+dQ<<2))) = bl
	dR = *(*int32)(unsafe.Add(a, uint32(U)+704))
	*(*int32)(unsafe.Add(a, uint32(U)+704)) = dR + 1
	goto M
N:
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(V)+140))
	dT = *(*int32)(unsafe.Add(a, uint32(V)+144))
	*(*int32)(unsafe.Add(a, uint32(dS+dT<<2))) = bm
	dU = *(*int32)(unsafe.Add(a, uint32(V)+144))
	*(*int32)(unsafe.Add(a, uint32(V)+144)) = dU + 1
	goto O
P:
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bo - bp
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bq = (dZ + bp) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bq<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(br)
	aB = br
	goto Q
R:
	d2 = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(d2)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aC + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d3
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c + 48
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d5)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+36))
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(bs)+36)) = bu
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bu == i {
		goto aa
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if aE == 0 {
		goto ab
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+140))
	X = *(*int32)(unsafe.Add(a, uint32(ej+aE<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = aE - 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(X)+392)))
	if ek == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if bw == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
o:
	base.MemoryFill(m, X, int32(0), int32(393))
	Y = X
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	if Y == 0 {
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bx != 0 {
		goto ad
	}
	bA = c + 95
	bB = 0
	m.StepsLeft = b - 1
	em = Fn3341(m, p, bA, bB)
	a = m.M
	b = m.StepsLeft
	if em == bB {
		goto ae
	}
	bC = bA
af:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if en != 13 {
		goto ag
	}
ah:
	aR = c + 48
	x = m.G0
	d = x + -64
	m.G0 = d
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gG = *(*int64)(unsafe.Add(a, uint32(l0+e1<<5+628)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aS + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = x + -16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e2
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(cn)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = x + -48
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e4)+80))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+36))
	cq = cp + cn
	*(*int32)(unsafe.Add(a, uint32(co)+36)) = cq
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT + 20
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e3
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cq == l {
		goto ai
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if aU == 0 {
		goto aj
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+140))
	ad = *(*int32)(unsafe.Add(a, uint32(fi+aU<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = aU - 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+392)))
	if fj == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cs == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
q:
	base.MemoryFill(m, ad, int32(0), int32(393))
	ae = ad
r:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	if ae == 0 {
		u = l
		goto d
	}
	af = x + -48
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fk = m.G0
	ag = fk - 32
	m.G0 = ag
	H = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(H)+392)))
	if fl != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if cA == 0 {
		goto al
	}
	O = H + 20
	aY = cA<<4 - 16
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 4
	fs = *(*int32)(unsafe.Add(a, uint32(O-cB)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cC = ag + cB
	cD = *(*int32)(unsafe.Add(a, uint32(O-12)))
	m.StepsLeft = b - 1
	Fn2725(m, cC, af, cD)
	a = m.M
	b = m.StepsLeft
	cE = 0
	m.StepsLeft = b - 1
	aZ = Fn2726(m, af, ct, cC, cD, ft, fs, cE)
	a = m.M
	b = m.StepsLeft
	if aZ == cE {
		y = aZ
		goto e
	}
	cF = 16
	if aY != 0 {
		O = O + cF
		aY = aY - cF
		goto am
	}
	y = aZ
e:
	m.G0 = ag + 32
	if y == 0 {
		u = l
		goto d
	}
	m.StepsLeft = b - 1
	fu = Fn2775(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if fu == 0 {
		u = l
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cG != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	fw = Fn3341(m, l0+936, x+-1, 2)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		u = l
		goto d
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	cK = fx
ao:
	if cK != 14 {
		goto ap
	}
	cL = x + -48
	m.StepsLeft = b - 1
	Fn3160(m, cL, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fy = Fn2633(m, l0, cL)
	a = m.M
	b = m.StepsLeft
	if fy != 0 {
		goto aq
	}
	cM = 0
ar:
	u = cM
d:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cN != 0 {
		goto as
	}
at:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cO != 0 {
		goto au
	}
av:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	m.G0 = d - -64
	if u == 0 {
		goto f
	}
	cP = 0
	m.StepsLeft = b - 1
	fJ = Fn2633(m, l0, aR)
	a = m.M
	b = m.StepsLeft
	if fJ == cP {
		n = cP
		o = i
		goto a
	}
	cQ = c + 47
	P = p - 936
	cR = *(*int32)(unsafe.Add(a, uint32(P)+756))
	if cR != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	fM = Fn3341(m, p, cQ, 1)
	a = m.M
	b = m.StepsLeft
	cT = fM
ax:
	n = cT
	o = 9
a:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cU != 0 {
		goto ay
	}
az:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cV != 0 {
		goto aA
	}
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if n == 0 {
		goto aC
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	cW = o
	cX = fX
	goto S
f:
	n = 0
	o = i
	goto a
aa:
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, d6, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto f
ab:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = d9 + 1
	ea = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ea) < uint32(aF) {
		goto aD
	}
aE:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(ec) < uint32(aF) {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	W = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		base.MemoryFill(m, W, int32(0), int32(400))
		ef = *(*int32)(unsafe.Add(a, uint32(f)))
		eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(ef+eg<<2))) = W
		eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = eh + 1
		Y = W
		goto p
	}
s:
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+73)) = uint8(ei)
	Y = 0
	goto p
aD:
	m.StepsLeft = b - 1
	eb = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto s
	}
	goto aE
aF:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	ee = Fn2953(m, f+140, aF-ed)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto s
	}
	goto aG
ac:
	n = 0
	o = i
	goto a
ae:
	n = 0
	o = i
	goto a
ad:
	by = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bx - by
	el = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bz = (el + by) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bz
	bC = l0 + bz<<5 + 624
	goto af
ag:
	bD = l0 + 756
	eo = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eo + bE
	bF = l0 + 752
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = (ep - bE) & 3
	z = 0
	eq = m.G0
	A = eq - 16
	m.G0 = A
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bG != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	es = Fn3341(m, l0+936, A+15, 2)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto aI
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(A)+15)))
	bK = et
aJ:
	if 15 == bK {
		goto aK
	}
	bL = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 267, bL)
	a = m.M
	b = m.StepsLeft
	aG = bL
t:
	m.G0 = A + 16
	if aG == 0 {
		n = z
		o = i
		goto a
	}
	bM = c + 47
	B = p - 936
	bN = *(*int32)(unsafe.Add(a, uint32(B)+756))
	if bN != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	ew = Fn3341(m, p, bM, 0)
	a = m.M
	b = m.StepsLeft
	bP = ew
aM:
	if bP == 0 {
		n = z
		o = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	switch q - 11 {
	case 0, 2:
		goto aN
	default:
	}
	bS = 28
	aI = 255
	if base.B2i32(uint32((q-bS)&aI) < uint32(bS))|base.B2i32(uint32((q-73)&aI) < 6)|(base.B2i32(q == 17)|base.B2i32(uint32((q-56)&aI) < 16)) == 0 {
		goto aO
	}
aP:
	bU = 1
aQ:
	if bU == 0 {
		goto aR
	}
	ez = m.G0
	C = ez - 16
	m.G0 = C
	eA = m.G0
	w = eA - 32
	m.G0 = w
	bV = l0 + 624
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bX = bW << 5
	Z = bV + bX
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((aa-17)&255) <= 1 {
		goto aS
	}
	m.StepsLeft = b - 1
	eI = Fn3364(m, aa&255)
	a = m.M
	b = m.StepsLeft
	b2 = aa
	b3 = bX
	E = eI
aT:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+b3+628)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+5)))
	if eK&1 == 0 {
		goto aU
	}
aV:
	if E == 536871040 {
		goto aW
	}
	if E != 536870925 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 8432773
	m.StepsLeft = b - 1
	eM = Fn2688(m, l0, aL, 171, w)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		goto h
	}
	k = 536870925
i:
	m.G0 = w + 32
	if k != 0 {
		goto aX
	}
	b9 = k
aY:
	m.G0 = C + 16
	if b9 == 0 {
		goto f
	}
aZ:
	ca = 16
	eT = m.G0
	F = eT - ca
	m.G0 = F
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cb != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	eV = Fn3341(m, l0+936, F+15, 2)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		goto a1
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+15)))
	cf = eW
a2:
	if ca == cf {
		goto a3
	}
	cg = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 260, cg)
	a = m.M
	b = m.StepsLeft
	aP = cg
v:
	m.G0 = F + 16
	if aP == 0 {
		n = z
		o = i
		goto a
	}
	eX = m.G0
	G = eX - 16
	m.G0 = G
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ch != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	eZ = Fn3341(m, l0+936, G+15, 2)
	a = m.M
	b = m.StepsLeft
	if eZ == 0 {
		goto a5
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	cl = e0
a6:
	if 13 == cl {
		goto a7
	}
	cm = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 198, cm)
	a = m.M
	b = m.StepsLeft
	aQ = cm
w:
	m.G0 = G + 16
	if aQ == 0 {
		n = z
		o = i
		goto a
	}
	goto ah
aH:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bG - bH
	er = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bI = (er + bH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bI<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(bJ)
	bK = bJ
	goto aJ
aI:
	aG = 0
	goto t
aK:
	aG = 1
	goto t
aL:
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(B)+756)) = bN - aH
	eu = *(*int32)(unsafe.Add(a, uint32(B)+752))
	bO = (eu + aH) & 3
	*(*int32)(unsafe.Add(a, uint32(B)+752)) = bO
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(B+bO<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(ev)
	bP = aH
	goto aM
aN:
	bQ = 16
	if q == 11 {
		goto a8
	}
	m.StepsLeft = b - 1
	ey = Fn2816(m, l0, bQ, l1)
	a = m.M
	b = m.StepsLeft
	bR = ey
a9:
	if bR != 0 {
		goto aZ
	}
	goto f
a8:
	m.StepsLeft = b - 1
	ex = Fn2815(m, l0, bQ, l1)
	a = m.M
	b = m.StepsLeft
	bR = ex
	goto a9
ba:
	bU = base.B2i32(uint32((q-25)&255) < 3)
	goto aQ
aO:
	bT = q - 72
	if base.B2i32(35 <= uint32(bT&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(bT))%64)))&1 == 0) != 0 {
		goto ba
	}
	goto aP
aR:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 183, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = z
	o = i
	goto a
bb:
	m.StepsLeft = b - 1
	Fn10874(m, aJ, bZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	eB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if ab&-268435456 == 268435456 {
		goto bc
	}
	aK = ab & -268238848
	if aK != 537001984 {
		goto bd
	}
	D = 2
g:
	if D != eC-eB {
		goto be
	}
	b0 = aa
bf:
	b1 = bW << 5
	eH = *(*int32)(unsafe.Add(a, uint32(bV+b1)+16))
	b2 = b0
	b3 = b1
	E = eH
	goto aT
bc:
	aJ = ab & 268435455
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+276))
	if uint32(bZ) <= uint32(aJ) {
		goto bb
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bY)+272))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+aJ<<2)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	D = eF
	goto g
bg:
	D = 3
	goto g
bd:
	if aK == 536936448 {
		D = 1
		goto g
	}
	if aK != 536870912 {
		goto bg
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ab&65535*12)+uint32(_consts[284])))
	D = eG
	goto g
be:
	b0 = 126
	goto bf
h:
	k = 0
	goto i
aW:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 8482065
	m.StepsLeft = b - 1
	eO = Fn2688(m, l0, aL, 171, w+16)
	a = m.M
	b = m.StepsLeft
	if eO != 0 {
		k = 536871040
		goto i
	}
	goto h
u:
	m.StepsLeft = b - 1
	eN = Fn2679(m, l0, E, aL, l1, b2&255)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		goto h
	}
	k = E
	goto i
aU:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+33)))
	if eL&64 == 0 {
		goto u
	}
	goto aV
aX:
	if k == 536870925 {
		goto bh
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aM = eR << 5
	dj = *(*int64)(unsafe.Add(a, uint32(l0+aM+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = k
	if k == 536870934 {
		goto bi
	}
bj:
	if k == 536871040 {
		goto bk
	}
	b6 = 15
bl:
	aN = aM
	aO = b6
x:
	dk = *(*int64)(unsafe.Add(a, uint32(l0+aN+628)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(C))) = dk
	b7 = 0
	m.StepsLeft = b - 1
	eS = Fn2806(m, l0, k, 15, C, b7)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		goto bm
	}
	b8 = b7
bn:
	b9 = b8
	goto aY
bh:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(b5)+168))
	*(*int32)(unsafe.Add(a, uint32(b5)+168)) = eP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aN = eQ << 5
	aO = 16
	goto x
bi:
	if base.I32_wrap_i64(int64(uint64(dj)>>32)) == base.I32_wrap_i64(dj)+5 {
		aN = aM
		aO = 19
		goto x
	}
	goto bj
bk:
	b6 = 18
	goto bl
bm:
	b8 = aO
	goto bn
a0:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cb - cc
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = (eU + cc) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cd<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(F)+15)) = uint8(ce)
	cf = ce
	goto a2
a1:
	aP = 0
	goto v
a3:
	aP = 1
	goto v
a4:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ch - ci
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cj = (eY + ci) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cj<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(ck)
	cl = ck
	goto a6
a5:
	aQ = 0
	goto w
a7:
	aQ = 1
	goto w
ai:
	e5 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, e5, 133, d, 2)
	a = m.M
	b = m.StepsLeft
	u = l
	goto d
aj:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = e8 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(e9) < uint32(aV) {
		goto bo
	}
bp:
	fb = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(fb) < uint32(aV) {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	ac = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		base.MemoryFill(m, ac, int32(0), int32(400))
		fe = *(*int32)(unsafe.Add(a, uint32(g)))
		ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(fe+ff<<2))) = ac
		fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = fg + 1
		ae = ac
		goto r
	}
y:
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(e7)+73)) = uint8(fh)
	ae = 0
	goto r
bo:
	m.StepsLeft = b - 1
	fa = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if fa == 0 {
		goto y
	}
	goto bp
bq:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	fd = Fn2953(m, g+140, aV-fc)
	a = m.M
	b = m.StepsLeft
	if fd == 0 {
		goto y
	}
	goto br
ak:
	cu = 1
	cv = 0
	t = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if t != 0 {
		goto bs
	}
	ah = cv
bt:
	aW = t + ah<<2
	ai = aW + ah<<4
	if t == 0 {
		aj = cv
		K = aW
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1 < uint32(fn) {
		goto bu
	}
	I = ah<<2 + t + 16
	J = t + 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(I) {
		aj = J
		K = I
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(fo) <= 1 {
		I = I + 16
		J = J + 4
		goto bv
	}
	aj = J
	K = I
j:
	if K == ai {
		y = cu
		goto e
	}
	cw = aj
	L = K
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	cx = ag + 4
	cy = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn2725(m, cx, af, cy)
	a = m.M
	b = m.StepsLeft
	cz = 0
	m.StepsLeft = b - 1
	aX = Fn2726(m, af, ct, cx, cy, fq, fp, cz)
	a = m.M
	b = m.StepsLeft
	if aX == cz {
		y = aX
		goto e
	}
	ak = cw + 4
	N = L + 16
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(N) {
		goto by
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(fr) < 2 {
		ak = ak + 4
		N = N + 16
		goto bx
	}
by:
	if N != ai {
		cw = ak
		L = N
		goto bw
	}
	y = aX
	goto e
bs:
	ah = cu << (uint(32-fm) % 32)
	goto bt
bu:
	aj = t
	K = aW
	goto j
al:
	y = 1
	goto e
an:
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cG - cH
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cI = (fv + cH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cI
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cI<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(cJ)
	cK = cJ
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11116(m, l0, 193, 192, base.I32_wrap_i64(gG), 1028)
	a = m.M
	b = m.StepsLeft
	u = l
	goto d
aq:
	cM = 9
	goto ar
as:
	al = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fz = *(*int32)(unsafe.Add(a, uint32(al)+700))
	fA = *(*int32)(unsafe.Add(a, uint32(al)+704))
	*(*int32)(unsafe.Add(a, uint32(fz+fA<<2))) = cN
	fB = *(*int32)(unsafe.Add(a, uint32(al)+704))
	*(*int32)(unsafe.Add(a, uint32(al)+704)) = fB + 1
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fC = *(*int32)(unsafe.Add(a, uint32(am)+140))
	fD = *(*int32)(unsafe.Add(a, uint32(am)+144))
	*(*int32)(unsafe.Add(a, uint32(fC+fD<<2))) = cO
	fE = *(*int32)(unsafe.Add(a, uint32(am)+144))
	*(*int32)(unsafe.Add(a, uint32(am)+144)) = fE + 1
	goto av
aw:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(P)+756)) = cR - a0
	fK = *(*int32)(unsafe.Add(a, uint32(P)+752))
	cS = (fK + a0) & 3
	*(*int32)(unsafe.Add(a, uint32(P)+752)) = cS
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(P+cS<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fL)
	cT = a0
	goto ax
ay:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fN = *(*int32)(unsafe.Add(a, uint32(an)+700))
	fO = *(*int32)(unsafe.Add(a, uint32(an)+704))
	*(*int32)(unsafe.Add(a, uint32(fN+fO<<2))) = cU
	fP = *(*int32)(unsafe.Add(a, uint32(an)+704))
	*(*int32)(unsafe.Add(a, uint32(an)+704)) = fP + 1
	goto az
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)+140))
	fR = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	*(*int32)(unsafe.Add(a, uint32(fQ+fR<<2))) = cV
	fS = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	*(*int32)(unsafe.Add(a, uint32(ao)+144)) = fS + 1
	goto aB
aC:
	r = 0
	goto b
T:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cY != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	fZ = Fn3341(m, p, c+48, 2)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		goto bA
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	c2 = f0
bB:
	if c2&255 == 13 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 200, 0, 1)
	a = m.M
	b = m.StepsLeft
bA:
	r = 0
	goto b
bC:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f2 = *(*int32)(unsafe.Add(a, uint32(ba+f1<<5)))
	f3 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(f3)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a1 + 16
	f4 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f4
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = c + 48
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(f6)+80))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+36))
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(c3)+36)) = c5
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c5 == v {
		goto bD
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if a3 == 0 {
		goto bE
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+140))
	aq = *(*int32)(unsafe.Add(a, uint32(gk+a3<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = a3 - 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+392)))
	if gl == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if c7 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
z:
	base.MemoryFill(m, aq, int32(0), int32(393))
	ar = aq
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	if ar == 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	gm = Fn2775(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto bG
	}
bH:
	as = 0
	at = v
k:
	de = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if de != 0 {
		goto bI
	}
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if df != 0 {
		goto bK
	}
bL:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	if at != 0 {
		dh = as
		goto U
	}
	r = 0
	goto b
bz:
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cY - cZ
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c0 = (fY + cZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c0
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(c1)
	c2 = c1
	goto bB
bG:
	m.StepsLeft = b - 1
	gn = Fn2633(m, l0, c+48)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	gH = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gH
	gp = m.G0
	Q = gp - 16
	m.G0 = Q
	dl = *(*int64)(unsafe.Add(a, uint32(c+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c8 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	gr = Fn3341(m, l0+936, Q+15, 2)
	a = m.M
	b = m.StepsLeft
	if gr == 0 {
		goto bO
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+15)))
	dc = gs
bP:
	if dc == 14 {
		dd = 1
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn11116(m, base.I32_wrap_i64(dl), 194, 192, base.I32_wrap_i64(int64(uint64(dl)>>32)), 1028)
	a = m.M
	b = m.StepsLeft
bO:
	dd = 0
bQ:
	m.G0 = Q + 16
	as = 9
	at = dd
	goto k
bD:
	f7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, f7, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	goto bH
bE:
	ga = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = ga + 1
	gb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(gb) < uint32(a4) {
		goto bR
	}
bS:
	gd = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(gd) < uint32(a4) {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	ap = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		base.MemoryFill(m, ap, int32(0), int32(400))
		gg = *(*int32)(unsafe.Add(a, uint32(h)))
		gh = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(gg+gh<<2))) = ap
		gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = gi + 1
		ar = ap
		goto A
	}
B:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(f9)+73)) = uint8(gj)
	ar = 0
	goto A
bR:
	m.StepsLeft = b - 1
	gc = Fn2953(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto B
	}
	goto bS
bT:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+144))
	m.StepsLeft = b - 1
	gf = Fn2953(m, h+140, a4-ge)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		goto B
	}
	goto bU
bF:
	as = 0
	at = v
	goto k
bM:
	as = 1
	at = v
	goto k
bN:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c8 - c9
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	da = (gq + c9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = da
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0+da<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(db)
	dc = db
	goto bP
bI:
	au = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gt = *(*int32)(unsafe.Add(a, uint32(au)+700))
	gu = *(*int32)(unsafe.Add(a, uint32(au)+704))
	*(*int32)(unsafe.Add(a, uint32(gt+gu<<2))) = de
	gv = *(*int32)(unsafe.Add(a, uint32(au)+704))
	*(*int32)(unsafe.Add(a, uint32(au)+704)) = gv + 1
	goto bJ
bK:
	av = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gw = *(*int32)(unsafe.Add(a, uint32(av)+140))
	gx = *(*int32)(unsafe.Add(a, uint32(av)+144))
	*(*int32)(unsafe.Add(a, uint32(gw+gx<<2))) = df
	gy = *(*int32)(unsafe.Add(a, uint32(av)+144))
	*(*int32)(unsafe.Add(a, uint32(av)+144)) = gy + 1
	goto bL
V:
	r = 1
	goto b
}
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, d, E, aO, dv, dw, Z, b2, aP, dx, dy, aQ, aR, b3, dz, x int32
	var b4, b5, dA, b6, b7, dB, dC, aS, b8, b9, y, F, aT, aa, dD, dE int32
	var ab, aU, aV, aW, dF, dG, aX, dH, dI, n, dJ, dK, dL, G, aY, ac int32
	var dM, dN, ad, aZ, a0, a1, dO, dP, a2, dQ, dR, o, dS, dT, dU, H int32
	var a3, ae, dV, dW, af, a4, a5, a6, dX, dY, a7, dZ, d0, p, d1, d2 int32
	var d3, I, a8, ag, d4, d5, ah, a9, ba, bb, d6, d7, bc, d8, d9, q int32
	var ea, eb, ec, J, bd, ai, ed, ee, aj, be, bf, bg, ef, eg, bh, eh int32
	var ei, r, ej, ek, el, K, ak, em, al, en, eo, am, bi, bj, bk, ep int32
	var eq, bl, er, es, s, et, eu, ca, cb, cc, ev, cd, ce, cf, ew, ex int32
	var cg, ey, L, N, bm, ez, an, bn, ch, ci, cj, eA, ck, eB, cl, eC int32
	var cm, eD, eE, ao, eF, ap, eG, eH, aq, bo, bp, bq, eI, eJ, br, eK int32
	var eL, t, cn, eM, eN, co, cp, cq, eO, f, cr, eP, ar, eQ, eR, as int32
	var bs, bt, bu, eS, eT, bv, eU, eV, j, eW, O, eX, eY, eZ, cs, e0 int32
	var e1, e2, ct, e3, e4, e5, e6, e7, bw, cu, e8, bx, e9, g, cv, fa int32
	var at, fb, fc, au, by, bz, bA, fd, fe, bB, ff, fg, k, fh, P, fi int32
	var fj, fk, cw, fl, fm, fn, cx, fo, fp, fq, fr, fs, bC, cy, ft, fu int32
	var fv, fw, cz, fx, cA, cB, cC, Q, R, cD, bD, fy, u, fz, fA, fB int32
	var cE, fC, fD, av, cF, cG, cH, fE, cI, fF, fG, fH, fI, fJ, bE, cJ int32
	var S, cK, fK, fL, fM, fN, cL, fO, cM, fP, cN, fQ, fR, cO, cP, cQ int32
	var cR, fS, cS, D, fT, cT, bF, cU, fU, fV, aw, bG, cV, cW, fW, fX int32
	var ax, cX, bH, bI, cY, fY, fZ, f0, cZ, f1, bJ, f2, f3, f4, f5, v int32
	var bK, c0, e, z, h, T, f6, U, f7, V, f8, ay, f9, az, c1, aA int32
	var bL, c2, c3, aB, bM, ga, bN, aC, bO, bP, c4, c5, A, B, i, W int32
	var gb, X, gc, Y, gd, aD, ge, aE, c6, aF, bQ, c7, c8, aG, bR, gf int32
	var bS, aH, bT, bU, c9, gg, da, aI, db, gh, bV, l, dc, dd, gi, de int32
	var df, gj, dg, gk, gl, dh, gm, gn, aJ, bW, di, dj, dk, gp, dl, gq int32
	var dm, gr, dn, gs, gt, aK, do, gu, dp, aL, gv, gw, aM, bX, bY, bZ int32
	var gx, gy, b0, gz, gA, w, gB, gC, dq, gD, aN, gE, dr, ds, c, b1 int32
	var gF int32
	var dt, C, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU int64
	_, _ = ga, gf
	du = m.G0
	d = du - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aO == 0 {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aO)+104))
	*(*int32)(unsafe.Add(a, uint32(aO)+104)) = dw + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if aP == 0 {
		aQ = b2
		aR = Z
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aP)+104))
	dy = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	if uint32(dy) <= uint32(dx) {
		b3 = Z
		goto L
	}
	aQ = b2
	aR = Z
f:
	if uint32(aQ) < uint32(d) {
		goto M
	}
	b3 = aR
L:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+72)) = uint8(dz)
	c = 0
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if b1 != 0 {
		goto N
	}
O:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
M:
	x = l0 + 948
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b4 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dB = Fn3351(m, x, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto Q
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aS = dC
R:
	b8 = l0 + 628
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dt = *(*int64)(unsafe.Add(a, uint32(b8+b9<<5)))
	C = dt & 4294967295
	y = base.I32_wrap_i64(dt)
	switch aS&255 - 6 {
	case 0, 1:
		goto S
	default:
		cS = aS
	case 12:
		goto T
	case 39:
		goto U
	case 52:
		goto V
	case 93:
		goto W
	case 94:
		goto X
	case 99:
		goto Y
	case 100:
		goto Z
	case 101:
		goto aa
	case 102:
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	D = Fn2873(m, l0, l1, l2, cS&255, l3, l4)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto ad
	}
	c = 0
	goto a
K:
	dv = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aQ = dv
	aR = E
	goto f
P:
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b4 - b5
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b6 = (dA + b5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b7)
	aS = b7
	goto R
Q:
	c = 0
	goto a
g:
	ds = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, cC, 228, ds)
	a = m.M
	b = m.StepsLeft
	c = ds
	goto a
ae:
	dr = 0
	m.StepsLeft = b - 1
	Fn11114(m, x, 134, dr, 1)
	a = m.M
	b = m.StepsLeft
	c = dr
	goto a
af:
	gD = m.G0
	aN = gD - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aN))) = ax
	m.StepsLeft = b - 1
	gE = Fn10873(m, 8584077, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[283])) = gE
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c = 0
	goto a
ad:
	aw = l0 + 624
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cV = aw + bG<<5
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cW != 0 {
		goto ah
	}
	bJ = 0
	m.StepsLeft = b - 1
	f2 = Fn3351(m, x, d+14, bJ)
	a = m.M
	b = m.StepsLeft
	if f2 == bJ {
		c = bJ
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f4 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = f4
	bK = f5
	c0 = f3 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bK - 1) & 3
	e = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(e)+532))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) < uint32(h) {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn10874(m, z, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	if fT&8 != 0 {
		goto al
	}
	bF = 0
	m.StepsLeft = b - 1
	cU = Fn2892(m, l0, l1, l2, l3, l4, bF)
	a = m.M
	b = m.StepsLeft
	if cU == bF {
		c = bF
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(fU)+156)) = y
	m.StepsLeft = b - 1
	fV = Fn11118(m, l0+920, y, cU, 1121)
	a = m.M
	b = m.StepsLeft
	c = fV
	goto a
V:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	cJ = bE & 16384
	S = 0
	cK = bE & 6
	if base.B2i32(bE&2 == S)|base.B2i32(base.B2i32(cK == S)|base.B2i32(cJ == S) == S) == S {
		goto am
	}
	cP = cK
	cQ = cJ
an:
	if cP != 0 {
		goto ao
	}
	cR = 0
ap:
	if cR != 0 {
		goto ak
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	cS = fS
	goto ac
U:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ft != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	fv = Fn3351(m, x, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		goto ag
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fw + cz
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cA = (fx - cz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cA
	cB = cA
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+(cB<<5+32)&96+628)))
	Q = 0
	m.StepsLeft = b - 1
	R = Fn2892(m, l0, l1, 1, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	if R == Q {
		c = Q
		goto a
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if cD == 1030 {
		goto as
	}
	av = cD
at:
	if av&65535 == 1019 {
		goto au
	}
	if av&65531 == 1017 {
		goto g
	}
	if av&65535 != 1015 {
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+33)))
	fG = fF & 65023
	*(*uint16)(unsafe.Add(a, uint32(cI)+33)) = uint16(fG)
h:
	m.StepsLeft = b - 1
	fH = Fn2751(m, l0+920, y, R)
	a = m.M
	b = m.StepsLeft
	c = fH
	goto a
T:
	if l5 != 0 {
		goto av
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 320, cy, 1)
	a = m.M
	b = m.StepsLeft
	c = cy
	goto a
S:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cb != 0 {
		goto aw
	}
	cf = 0
	m.StepsLeft = b - 1
	ew = Fn3351(m, x, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if ew == cf {
		c = cf
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	cg = ex
ax:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gM = *(*int64)(unsafe.Add(a, uint32(b8+ey<<5)))
	L = 0
	m.StepsLeft = b - 1
	N = Fn2873(m, l0, l1, 1, cg, L, L)
	a = m.M
	b = m.StepsLeft
	if N == L {
		c = L
		goto a
	}
	bm = base.I32_wrap_i64(gM)
	ez = m.G0
	an = ez - 16
	m.G0 = an
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	ch = bn - 1015
	if ch != 0 {
		goto ay
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+33)))
	eE = eD & 65023
	*(*uint16)(unsafe.Add(a, uint32(cm)+33)) = uint16(eE)
b:
	ao = 1
d:
	m.G0 = an + 16
	if ao == 0 {
		c = L
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(N)+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(eG) <= 19 {
		goto az
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bp = (0-bo)&7 + bo
	bq = bp + 20
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(eI) < uint32(bq))|base.B2i32(uint32(bq) < uint32(bo)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bq
	if bp != 0 {
		t = bp
		goto j
	}
i:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, ap, 20)
	a = m.M
	b = m.StepsLeft
	br = eJ
aA:
	if br != 0 {
		t = br
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+73)) = uint8(eL)
	c = 0
	goto a
Y:
	K = 0
	m.StepsLeft = b - 1
	ak = Fn2892(m, l0, l1, 1, K, K, K)
	a = m.M
	b = m.StepsLeft
	if ak == K {
		c = K
		goto a
	}
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(ak)+8)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	en = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if uint32(en) <= 19 {
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bj = (0-bi)&7 + bi
	bk = bj + 20
	ep = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.B2i32(uint32(ep) < uint32(bk))|base.B2i32(uint32(bk) < uint32(bi)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bk
	if bj != 0 {
		s = bj
		goto l
	}
k:
	m.StepsLeft = b - 1
	eq = Fn2611(m, al, 20)
	a = m.M
	b = m.StepsLeft
	bl = eq
aC:
	if bl != 0 {
		s = bl
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(er)+73)) = uint8(es)
	c = 0
	goto a
X:
	J = 0
	m.StepsLeft = b - 1
	bd = Fn2892(m, l0, l1, 1, J, J, J)
	a = m.M
	b = m.StepsLeft
	if bd == J {
		c = J
		goto a
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(bd)+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ed = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if uint32(ed) <= 19 {
		goto aD
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bf = (0-be)&7 + be
	bg = bf + 20
	ef = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if base.B2i32(uint32(ef) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bg
	if bf != 0 {
		r = bf
		goto n
	}
m:
	m.StepsLeft = b - 1
	eg = Fn2611(m, ai, 20)
	a = m.M
	b = m.StepsLeft
	bh = eg
aE:
	if bh != 0 {
		r = bh
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh)+73)) = uint8(ei)
	c = 0
	goto a
W:
	I = 0
	m.StepsLeft = b - 1
	a8 = Fn2892(m, l0, l1, 1, I, I, I)
	a = m.M
	b = m.StepsLeft
	if a8 == I {
		c = I
		goto a
	}
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(a8)+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if uint32(d4) <= 19 {
		goto aF
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ba = (0-a9)&7 + a9
	bb = ba + 20
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if base.B2i32(uint32(d6) < uint32(bb))|base.B2i32(uint32(bb) < uint32(a9)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bb
	if ba != 0 {
		q = ba
		goto p
	}
o:
	m.StepsLeft = b - 1
	d7 = Fn2611(m, ag, 20)
	a = m.M
	b = m.StepsLeft
	bc = d7
aG:
	if bc != 0 {
		q = bc
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+73)) = uint8(d9)
	c = 0
	goto a
ab:
	H = 0
	m.StepsLeft = b - 1
	a3 = Fn2892(m, l0, l1, 1, H, H, H)
	a = m.M
	b = m.StepsLeft
	if a3 == H {
		c = H
		goto a
	}
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(a3)+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(dV) <= 19 {
		goto aH
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a5 = (0-a4)&7 + a4
	a6 = a5 + 20
	dX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(uint32(dX) < uint32(a6))|base.B2i32(uint32(a6) < uint32(a4)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a6
	if a5 != 0 {
		p = a5
		goto r
	}
q:
	m.StepsLeft = b - 1
	dY = Fn2611(m, ae, 20)
	a = m.M
	b = m.StepsLeft
	a7 = dY
aI:
	if a7 != 0 {
		p = a7
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ)+73)) = uint8(d0)
	c = 0
	goto a
aa:
	G = 0
	m.StepsLeft = b - 1
	aY = Fn2892(m, l0, l1, 1, G, G, G)
	a = m.M
	b = m.StepsLeft
	if aY == G {
		c = G
		goto a
	}
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(aY)+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dM = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(dM) <= 19 {
		goto aJ
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a0 = (0-aZ)&7 + aZ
	a1 = a0 + 20
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(dO) < uint32(a1))|base.B2i32(uint32(a1) < uint32(aZ)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a1
	if a0 != 0 {
		o = a0
		goto t
	}
s:
	m.StepsLeft = b - 1
	dP = Fn2611(m, ac, 20)
	a = m.M
	b = m.StepsLeft
	a2 = dP
aK:
	if a2 != 0 {
		o = a2
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ)+73)) = uint8(dR)
	c = 0
	goto a
Z:
	F = 0
	m.StepsLeft = b - 1
	aT = Fn2892(m, l0, l1, 1, F, F, F)
	a = m.M
	b = m.StepsLeft
	if aT == F {
		c = F
		goto a
	}
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(aT)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(dD) <= 19 {
		goto aL
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aV = (0-aU)&7 + aU
	aW = aV + 20
	dF = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(dF) < uint32(aW))|base.B2i32(uint32(aW) < uint32(aU)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	if aV != 0 {
		n = aV
		goto v
	}
u:
	m.StepsLeft = b - 1
	dG = Fn2611(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	aX = dG
aM:
	if aX != 0 {
		n = aX
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+73)) = uint8(dI)
	c = 0
	goto a
v:
	dJ = 1118
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	dL = dK & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = gG<<32 | C
	c = n
	goto a
aL:
	m.StepsLeft = b - 1
	dE = Fn2612(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	aX = dE
	goto aM
t:
	dS = 1119
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dS)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dU = dT & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = gH<<32 | C
	c = o
	goto a
aJ:
	m.StepsLeft = b - 1
	dN = Fn2612(m, ac, 20)
	a = m.M
	b = m.StepsLeft
	a2 = dN
	goto aK
r:
	d1 = 1120
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(d1)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	d3 = d2 & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = gI<<32 | C
	c = p
	goto a
aH:
	m.StepsLeft = b - 1
	dW = Fn2612(m, ae, 20)
	a = m.M
	b = m.StepsLeft
	a7 = dW
	goto aI
p:
	ea = 1007
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	ec = eb & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gJ<<32 | C
	c = q
	goto a
aF:
	m.StepsLeft = b - 1
	d5 = Fn2612(m, ag, 20)
	a = m.M
	b = m.StepsLeft
	bc = d5
	goto aG
n:
	ej = 1008
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ej)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	el = ek & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = gK<<32 | C
	c = r
	goto a
aD:
	m.StepsLeft = b - 1
	ee = Fn2612(m, ai, 20)
	a = m.M
	b = m.StepsLeft
	bh = ee
	goto aE
l:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	eu = et & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(eu)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = gL<<32 | C
	if em == 1030 {
		goto aN
	}
	ca = 1117
aO:
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ca)
	c = s
	goto a
aB:
	m.StepsLeft = b - 1
	eo = Fn2612(m, al, 20)
	a = m.M
	b = m.StepsLeft
	bl = eo
	goto aC
aN:
	ca = 1116
	goto aO
aw:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cb - cc
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = (ev + cc) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cd<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ce)
	cg = ce
	goto ax
ay:
	if ch == 15 {
		goto aP
	}
	if uint32((bn-1014)&65535) < 4 {
		goto b
	}
	if bn == 1028 {
		goto aQ
	}
	cl = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, bm, 165, cl)
	a = m.M
	b = m.StepsLeft
	ao = cl
	goto d
aP:
	ci = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ci == 536871040 {
		goto aR
	}
	if ci != 536870925 {
		goto b
	}
	cj = 8432773
aS:
	*(*int32)(unsafe.Add(a, uint32(an))) = cj
	m.StepsLeft = b - 1
	eA = Fn2688(m, l0, bm, 171, an)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto b
	}
	ao = 0
	goto d
aR:
	cj = 8482065
	goto aS
aQ:
	ck = 0
	m.StepsLeft = b - 1
	eB = Fn2688(m, l0, bm, 165, ck)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		goto b
	}
	ao = ck
	goto d
j:
	if eF == 6 {
		goto aT
	}
	cn = 1011
aU:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eN = eM & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = gN<<32 | C
	c = t
	goto a
az:
	m.StepsLeft = b - 1
	eH = Fn2612(m, ap, 20)
	a = m.M
	b = m.StepsLeft
	br = eH
	goto aA
aT:
	cn = 1009
	goto aU
av:
	co = l0 + b9<<5
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+624)))
	if uint32((cp-17)&255) <= 1 {
		goto aV
	}
	cu = (cp - 25) & 255
	if uint32(cu) <= 81 {
		goto aW
	}
	bx = 0
aX:
	e9 = m.G0
	g = e9 - 32
	m.G0 = g
	cv = l0 + 628
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gR = *(*int64)(unsafe.Add(a, uint32(cv+fa<<5)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fb = *(*int32)(unsafe.Add(a, uint32(at)+32))
	if uint32(fb) <= 23 {
		goto aY
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bz = (0-by)&7 + by
	bA = bz + 24
	fd = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if base.B2i32(uint32(fd) < uint32(bA))|base.B2i32(uint32(bA) < uint32(by)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bA
	if bz != 0 {
		k = bz
		goto x
	}
w:
	m.StepsLeft = b - 1
	fe = Fn2611(m, at, 24)
	a = m.M
	b = m.StepsLeft
	bB = fe
aZ:
	if bB != 0 {
		k = bB
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(ff)+73)) = uint8(fg)
	bC = 0
y:
	m.G0 = g + 32
	c = bC
	goto a
aV:
	cq = *(*int32)(unsafe.Add(a, uint32(co+624)+16))
	eO = m.G0
	f = eO - 32
	m.G0 = f
	cr = l0 + 628
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gO = *(*int64)(unsafe.Add(a, uint32(cr+eP<<5)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(eQ) <= 23 {
		goto a0
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bt = (0-bs)&7 + bs
	bu = bt + 24
	eS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(eS) < uint32(bu))|base.B2i32(uint32(bu) < uint32(bs)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bu
	if bt != 0 {
		j = bt
		goto A
	}
z:
	m.StepsLeft = b - 1
	eT = Fn2611(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bv = eT
a1:
	if bv != 0 {
		j = bv
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU)+73)) = uint8(eV)
	bw = 0
B:
	m.G0 = f + 32
	c = bw
	goto a
A:
	eW = 1032
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(eW)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = gO
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	eY = eX & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gP = *(*int64)(unsafe.Add(a, uint32(cr+eZ<<5)))
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gP
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(cs)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if e0 != cs {
		goto a2
	}
a3:
	bw = j
	goto B
a0:
	m.StepsLeft = b - 1
	eR = Fn2612(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bv = eR
	goto a1
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(ct)+160))
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e6
	gQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = gQ
	m.StepsLeft = b - 1
	e7 = Fn3150(m, e2, e1, cq, 1, e3, e5, f)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		bw = O
		goto B
	}
	goto a3
aW:
	e8 = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[285])))
	bx = e8
	goto aX
x:
	fh = 1032
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(fh)
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = gR
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	fj = fi & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gS = *(*int64)(unsafe.Add(a, uint32(cv+fk<<5)))
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gS
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(cw)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if fl != cw {
		goto a4
	}
a5:
	bC = k
	goto y
aY:
	m.StepsLeft = b - 1
	fc = Fn2612(m, at, 24)
	a = m.M
	b = m.StepsLeft
	bB = fc
	goto aZ
a4:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(cx)+160))
	fp = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fr
	gT = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = gT
	m.StepsLeft = b - 1
	fs = Fn3150(m, fn, fm, bx, 1, fo, fq, g)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		bC = P
		goto y
	}
	goto a5
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cB = fu
	goto ar
as:
	bD = 0
	fy = m.G0
	u = fy - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cC
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(bD)
	m.StepsLeft = b - 1
	fz = Fn2739(m, l0, u+4, 207, u+12)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if 3 <= uint32(fA) {
		goto a6
	}
	m.G0 = u + 16
	if fz == 0 {
		c = bD
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = fC | 4096
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	av = fD
	goto at
a6:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cF = R
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if cH == 1019 {
		cF = cG
		goto a7
	}
	if cH&65531 != 1017 {
		goto h
	}
	goto g
am:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	m.StepsLeft = b - 1
	fM = m.T0[fL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+26)))
	if fN != 0 {
		fO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cM = *(*int32)(unsafe.Add(a, uint32(fO)+8))
		fP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
		cN = 16384
		*(*int32)(unsafe.Add(a, uint32(cM)+4)) = fP | cN
		fQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		fR = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
		cO = *(*int32)(unsafe.Add(a, uint32(fR)+4))
		cP = cO & 6
		cQ = cO & cN
		goto an
	}
	cL = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, cL, 1)
	a = m.M
	b = m.StepsLeft
	c = cL
	goto a
ao:
	cR = cQ
	goto ap
al:
	cT = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 145, cT, 1)
	a = m.M
	b = m.StepsLeft
	c = cT
	goto a
C:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aI)
	if uint32((aI-8)&255) < 254 {
		goto a8
	}
	db = 0
	gh = m.G0
	bV = gh - 16
	m.G0 = bV
	l = x - 948
	dc = *(*int32)(unsafe.Add(a, uint32(l)+756))
	if dc != 0 {
		goto a9
	}
	df = bV + 15
	m.StepsLeft = b - 1
	gj = Fn3351(m, x, df, db)
	a = m.M
	b = m.StepsLeft
	if gj == 0 {
		goto D
	}
	dg = df
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if gk == aI&255 {
		goto D
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l)+756))
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(l)+756)) = gl + dh
	gm = *(*int32)(unsafe.Add(a, uint32(l)+752))
	*(*int32)(unsafe.Add(a, uint32(l)+752)) = (gm - dh) & 3
D:
	m.G0 = bV + 16
	gn = m.G0
	aJ = gn - 16
	m.G0 = aJ
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	di = bW - 1015
	if di != 0 {
		goto bb
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(dn)+33)))
	gt = gs & 65023
	*(*uint16)(unsafe.Add(a, uint32(dn)+33)) = uint16(gt)
c:
	aK = 1
e:
	m.G0 = aJ + 16
	if aK == 0 {
		c = db
		goto a
	}
	do = l0 + 920
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if gu == 6 {
		goto bc
	}
	dp = 1012
bd:
	gU = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(do)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(gv) <= 19 {
		goto be
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bY = (0-bX)&7 + bX
	bZ = bY + 20
	gx = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(gx) < uint32(bZ))|base.B2i32(uint32(bZ) < uint32(bX)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bZ
	if bY != 0 {
		w = bY
		goto F
	}
E:
	m.StepsLeft = b - 1
	gy = Fn2611(m, aL, 20)
	a = m.M
	b = m.StepsLeft
	b0 = gy
bf:
	if b0 != 0 {
		w = b0
		goto F
	}
	gz = *(*int32)(unsafe.Add(a, uint32(do)))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz)+73)) = uint8(gA)
	dq = 0
bg:
	c = dq
	goto a
ah:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	ax = fW - fX
	cX = ax + 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bH) <= uint32(cX) {
		goto ae
	}
	if uint32(bH) <= uint32(ax) {
		goto af
	}
	bI = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fY = *(*int32)(unsafe.Add(a, uint32(cY+ax<<2)))
	if uint32(bI) < uint32(fY) {
		goto bh
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cY+cX<<2)))
	if !(uint32(fZ) <= uint32(bI)) {
		f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+(bG+1)&3<<5))))
		aI = f0
		goto C
	}
bh:
	cZ = (bG + 1) & 3
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+cZ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(f1)
	v = bI
	bK = cZ
	c0 = cW
	goto ai
G:
	c5 = aw + bK<<5
	A = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+532))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(B) < uint32(i) {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn10874(m, aB, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	Fn10874(m, ay, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn10874(m, V, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn10874(m, U, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(T+z<<2)))
	if uint32(f6) <= uint32(v) {
		goto bn
	}
	az = 0
bo:
	c1 = h - 2
	if uint32(c1) <= uint32(az) {
		goto bp
	}
	aA = az
	bL = c1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = 1
	c3 = int32(uint32(bL-aA)>>(uint(c2)%32)) + aA
	aB = c3 + c2
	if uint32(h) <= uint32(aB) {
		goto bj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T+aB<<2)))
	ga = base.B2i32(uint32(v) < uint32(bM))
	if uint32(v) < uint32(bM) {
		goto br
	}
	bN = bL
bs:
	if uint32(v) < uint32(bM) {
		goto bt
	}
	aC = aB
bu:
	if uint32(aC) < uint32(bN) {
		aA = aC
		bL = bN
		goto bq
	}
	bO = aC
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bO
	bP = bO
H:
	c4 = bP
	goto G
bn:
	U = z + 1
	if uint32(h) <= uint32(U) {
		goto bm
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if uint32(v) < uint32(f7) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = U
	V = z + 2
	if uint32(h) <= uint32(V) {
		goto bl
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(T+V<<2)))
	if uint32(v) < uint32(f8) {
		bP = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = V
	ay = z + 3
	if uint32(h) <= uint32(ay) {
		goto bk
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(T+ay<<2)))
	if uint32(v) < uint32(f9) {
		bP = V
		goto H
	}
	az = ay
	goto bo
bw:
	c4 = z
	goto G
bp:
	bO = az
	goto bv
br:
	bN = c3
	goto bs
bt:
	aC = aA
	goto bu
I:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if c4 != c9 {
		goto bx
	}
	da = gg
by:
	aI = da
	goto C
bz:
	m.StepsLeft = b - 1
	Fn10874(m, aG, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	Fn10874(m, aD, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn10874(m, Y, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.StepsLeft = b - 1
	Fn10874(m, X, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(W+B<<2)))
	if uint32(gb) <= uint32(A) {
		goto bD
	}
	aE = 0
bE:
	c6 = i - 2
	if uint32(c6) <= uint32(aE) {
		goto bF
	}
	aF = aE
	bQ = c6
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 1
	c8 = int32(uint32(bQ-aF)>>(uint(c7)%32)) + aF
	aG = c8 + c7
	if uint32(i) <= uint32(aG) {
		goto bz
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W+aG<<2)))
	gf = base.B2i32(uint32(A) < uint32(bR))
	if uint32(A) < uint32(bR) {
		goto bH
	}
	bS = bQ
bI:
	if uint32(A) < uint32(bR) {
		goto bJ
	}
	aH = aG
bK:
	if uint32(aH) < uint32(bS) {
		aF = aH
		bQ = bS
		goto bG
	}
	bT = aH
bL:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = bT
	bU = bT
J:
	c9 = bU
	goto I
bD:
	X = B + 1
	if uint32(i) <= uint32(X) {
		goto bC
	}
	gc = *(*int32)(unsafe.Add(a, uint32(W+X<<2)))
	if uint32(A) < uint32(gc) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = X
	Y = B + 2
	if uint32(i) <= uint32(Y) {
		goto bB
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W+Y<<2)))
	if uint32(A) < uint32(gd) {
		bU = X
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = Y
	aD = B + 3
	if uint32(i) <= uint32(aD) {
		goto bA
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W+aD<<2)))
	if uint32(A) < uint32(ge) {
		bU = Y
		goto J
	}
	aE = aD
	goto bE
bM:
	c9 = B
	goto I
bF:
	bT = aE
	goto bL
bH:
	bS = c8
	goto bI
bJ:
	aH = aF
	goto bK
bx:
	da = 1
	goto by
a8:
	c = D
	goto a
a9:
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(l)+756)) = dc - dd
	gi = *(*int32)(unsafe.Add(a, uint32(l)+752))
	de = (gi + dd) & 3
	*(*int32)(unsafe.Add(a, uint32(l)+752)) = de
	dg = l + de<<5 + 624
	goto ba
bb:
	if di == 15 {
		goto bN
	}
	if uint32((bW-1014)&65535) < 4 {
		goto c
	}
	if bW == 1028 {
		goto bO
	}
	dm = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, y, 165, dm)
	a = m.M
	b = m.StepsLeft
	aK = dm
	goto e
bN:
	dj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dj == 536871040 {
		goto bP
	}
	if dj != 536870925 {
		goto c
	}
	dk = 8432773
bQ:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dk
	m.StepsLeft = b - 1
	gp = Fn2688(m, l0, y, 171, aJ)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto c
	}
	aK = 0
	goto e
bP:
	dk = 8482065
	goto bQ
bO:
	dl = 0
	m.StepsLeft = b - 1
	gq = Fn2688(m, l0, y, 165, dl)
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto c
	}
	aK = dl
	goto e
bc:
	dp = 1010
	goto bd
F:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dp)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	gC = gB & 248
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = base.I64_extend_i32_u(y) | gU<<32
	dq = w
	goto bg
be:
	m.StepsLeft = b - 1
	gw = Fn2612(m, aL, 20)
	a = m.M
	b = m.StepsLeft
	b0 = gw
	goto bf
N:
	gF = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	*(*int32)(unsafe.Add(a, uint32(b1)+104)) = gF - 1
	goto O
}
func Fn2927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eD, c, s, bA, bB, eE, bC, bD, eF, eG, bE, bF, eH, eI, aS, eJ int32
	var aT, eK, eL, e, bG, bH, bI, n, bJ, eM, eN, eO, aU, eP, aV, eQ int32
	var eR, eS, eT, eU, ae, eV, eW, eX, eY, eZ, af, e0, bK, ag, e1, e2 int32
	var bL, bM, e3, bN, bO, e4, e5, bP, bQ, G, w, j, e6, e7, bR, H int32
	var bS, e8, bT, e9, fa, aW, bU, bV, bW, bX, bY, fb, fc, bZ, b0, ah int32
	var b1, b2, b3, fd, fe, ff, aX, b4, ai, aj, fg, fh, b5, fi, aY, x int32
	var b6, ak, fj, fk, fl, b7, al, fm, fn, fo, fp, fq, fr, fs, b8, b9 int32
	var ca, ft, cb, cc, aZ, fu, fv, a0, fw, a1, fx, a2, fy, fz, f, cd int32
	var ce, cf, i, cg, fA, fB, fC, a3, fD, a4, fE, fF, fG, fH, fI, am int32
	var fJ, fK, fL, fM, fN, an, fO, ch, ao, ci, cj, fP, ck, cl, cm, fQ int32
	var cn, fR, co, fS, cp, cq, fT, I, fU, J, cr, cs, fV, ct, cu, fW int32
	var fX, cv, cw, a5, cx, K, cy, a6, fY, cz, fZ, f0, cA, u, cB, f1 int32
	var f2, cC, cD, a7, cE, cF, f3, L, f4, D, cG, cH, cI, ap, aq, f5 int32
	var f6, ar, a8, cJ, cK, f7, f8, f9, a9, ga, N, cL, cM, gb, gc, cN int32
	var cO, O, ba, gd, cP, ge, gf, gg, gh, gi, o, cQ, gj, gk, gl, bb int32
	var cR, bc, bd, cS, gm, cT, cU, cV, gn, P, cW, cX, gp, cY, cZ, gq int32
	var gr, c0, c1, be, gs, Q, c2, c3, gt, c4, c5, gu, gv, c6, c7, bf int32
	var bg, E, d, gw, bh, gx, c8, bi, gy, gz, g, c9, da, db, p, dc int32
	var gA, gB, gC, bj, gD, bk, gE, gF, gG, gH, gI, as, gJ, gK, gL, gM int32
	var gN, at, gO, dd, au, av, de, gP, aw, R, gQ, df, dg, y, gR, ax int32
	var bl, ay, gS, S, T, gT, az, U, dh, V, gU, gV, di, dj, dk, bm int32
	var aA, W, gW, dl, X, bn, dm, gX, gY, dn, do, dp, bo, dq, F, gZ int32
	var dr, ds, g0, dt, du, g1, g2, dv, dw, Y, z, k, g3, g4, dx, Z int32
	var dy, g5, dz, g6, g7, bp, dA, dB, dC, dD, dE, g8, g9, dF, dG, aB int32
	var dH, dI, dJ, ha, hb, hc, bq, dK, aC, aD, hd, he, dL, hf, br, dM int32
	var hg, dN, A, dO, aE, hh, hi, hj, dP, aF, hk, hl, hm, hn, ho, hp int32
	var hq, dQ, hr, dR, aa, dS, bs, hs, dT, ht, hu, dU, q, r, dV, aG int32
	var hv, hw, hx, dW, aH, hy, hz, hA, hB, hC, hD, hE, hF, dX, dY, dZ int32
	var d0, hG, d1, d2, hH, hI, d3, hJ, hK, hL, bt, hM, bu, hN, hO, h int32
	var d4, d5, d6, B, d7, hP, hQ, hR, bv, hS, bw, hT, hU, hV, hW, hX int32
	var aI, hY, hZ, h0, h1, h2, aJ, h3, d8, aK, h4, h5, h6, ab, d9, ea int32
	var h7, eb, ec, h8, h9, ed, t, ee, ac, C, l, ia, ib, ef, ad, eg int32
	var ic, eh, id, ie, bx, ei, ej, ek, el, em, ig, ih, en, eo, aL, ep int32
	var eq, er, ii, ij, ik, by, es, aM, aN, il, im, et, in, bz, eu, aO int32
	var aP, ev, aQ, io, ip, iq, ew, aR, ir, is, it, iu, iv, iw, ix, iy int32
	var ex, iz, ey, ez, v int32
	var iA, eA, eB, iB, iC, eC int64
	eD = m.G0
	c = eD - 96
	m.G0 = c
	s = l0 + 936
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bA != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	eF = Fn3359(m, s, c+48, 2)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto J
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bE = eG
K:
	if bE&255 == 13 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 202, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	v = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return v
L:
	bF = l0 + 628
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iA = *(*int64)(unsafe.Add(a, uint32(bF+eH<<5)))
	eI = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(eI)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aS + 16
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eJ
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = c + 48
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(eL)+80))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+36))
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(bG)+36)) = bI
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bI == n {
		goto M
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if aU == 0 {
		goto N
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+140))
	af = *(*int32)(unsafe.Add(a, uint32(eZ+aU<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = aU - 1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+392)))
	if e0 == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bK == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
l:
	base.MemoryFill(m, af, int32(0), int32(393))
	ag = af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	if ag == 0 {
		x = n
		goto c
	}
	m.StepsLeft = b - 1
	e1 = Fn2902(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		x = n
		goto c
	}
	m.StepsLeft = b - 1
	e2 = Fn2633(m, l0, c+48)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		x = n
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bL != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	e4 = Fn3359(m, s, c+95, 2)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		x = n
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	bP = e5
P:
	if bP&255 != 14 {
		goto Q
	}
	x = 1
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b6 != 0 {
		goto R
	}
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b7 != 0 {
		goto T
	}
U:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	b8 = 0
	if x == b8 {
		v = b8
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b9 != 0 {
		goto V
	}
	aZ = 0
	m.StepsLeft = b - 1
	fu = Fn3359(m, s, c+47, aZ)
	a = m.M
	b = m.StepsLeft
	if fu == aZ {
		v = aZ
		goto b
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	a0 = fv
W:
	if a0&255 == 47 {
		goto X
	}
	dX = 0
	dY = a0
Y:
	if dY&255 == 48 {
		goto Z
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ex = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iy + ex
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iz - ex) & 3
	ey = 0
aa:
	if ey|dX != 0 {
		goto ab
	}
	ez = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 184, ez, 1)
	a = m.M
	b = m.StepsLeft
	v = ez
	goto b
I:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bA - bB
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bC = (eE + bB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bC<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bD)
	bE = bD
	goto K
M:
	eM = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, eM, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	x = n
	goto c
N:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = eP + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eQ) < uint32(aV) {
		goto ac
	}
ad:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(eS) < uint32(aV) {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	ae = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		base.MemoryFill(m, ae, int32(0), int32(400))
		eV = *(*int32)(unsafe.Add(a, uint32(e)))
		eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(eV+eW<<2))) = ae
		eX = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = eX + 1
		ag = ae
		goto m
	}
n:
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(eO)+73)) = uint8(eY)
	ag = 0
	goto m
ac:
	m.StepsLeft = b - 1
	eR = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto n
	}
	goto ad
ae:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	eU = Fn2953(m, e+140, aV-eT)
	a = m.M
	b = m.StepsLeft
	if eU == 0 {
		goto n
	}
	goto af
O:
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bL - bM
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bN = (e3 + bM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bN<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(bO)
	bP = bO
	goto P
Q:
	bQ = base.I32_wrap_i64(iA)
	G = m.G0
	w = G + -64
	m.G0 = w
	m.StepsLeft = b - 1
	j = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	bR = j + 12
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	m.StepsLeft = b - 1
	H = Fn3273(m, l0+88, bQ)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bS) <= uint32(H) {
		goto ah
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bT = e8 + H
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+H<<2)))
	aW = bQ - fa
	if H != 0 {
		goto ai
	}
	bX = 1073741823
	if uint32(aW-bX) < 3221225472 {
		ah = bX
		goto o
	}
	bY = 1073741823
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+52))
	bZ = fc + aW
	if uint32(bY) <= uint32(bZ) {
		goto aj
	}
	b0 = bZ
ak:
	ah = b0
o:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = ah
	b1 = G + -11
	b2 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, b1, b2, G+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bT
	b3 = G + -22
	m.StepsLeft = b - 1
	Fn2728(m, b3, b2, G+-48)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	m.StepsLeft = b - 1
	ff = Fn1116(m, j, fe, fd, bT, ah, 192, w)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b4 != 0 {
		goto am
	}
	aY = aX
an:
	if aY != bR {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = w - -64
	x = n
	goto c
ah:
	m.StepsLeft = b - 1
	Fn10874(m, H, bS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e6)+73)) = uint8(e7)
	goto p
ai:
	bU = 1073741823
	bV = aW + 1
	if uint32(bU) <= uint32(bV) {
		goto aq
	}
	bW = bV
ar:
	ah = bW
	goto o
aq:
	bW = bU
	goto ar
aj:
	b0 = bY
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2729(m, l0, j, 196)
	a = m.M
	b = m.StepsLeft
	goto p
am:
	ai = aX
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	if aj != 0 {
		goto at
	}
au:
	b5 = ai + 4
	if uint32(b5) < uint32(aX+b4<<2) {
		ai = b5
		goto as
	}
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = fi
	goto an
at:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	if fg&1 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	fh = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	Fn1062(m, fh)
	a = m.M
	b = m.StepsLeft
	goto aw
ao:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto ap
R:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+700))
	fk = *(*int32)(unsafe.Add(a, uint32(ak)+704))
	*(*int32)(unsafe.Add(a, uint32(fj+fk<<2))) = b6
	fl = *(*int32)(unsafe.Add(a, uint32(ak)+704))
	*(*int32)(unsafe.Add(a, uint32(ak)+704)) = fl + 1
	goto S
T:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fm = *(*int32)(unsafe.Add(a, uint32(al)+140))
	fn = *(*int32)(unsafe.Add(a, uint32(al)+144))
	*(*int32)(unsafe.Add(a, uint32(fm+fn<<2))) = b7
	fo = *(*int32)(unsafe.Add(a, uint32(al)+144))
	*(*int32)(unsafe.Add(a, uint32(al)+144)) = fo + 1
	goto U
V:
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b9 - ca
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cb = (ft + ca) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cb<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cc)
	a0 = cc
	goto W
X:
	fw = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(fw)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a1 + 16
	fx = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fx
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = c + 48
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(fz)+80))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+36))
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(cd)+36)) = cf
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cf == i {
		goto ax
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if a3 == 0 {
		goto ay
	}
	fN = *(*int32)(unsafe.Add(a, uint32(f)+140))
	an = *(*int32)(unsafe.Add(a, uint32(fN+a3<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = a3 - 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+392)))
	if fO == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ch == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
q:
	base.MemoryFill(m, an, int32(0), int32(393))
	ao = an
r:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	if ao == 0 {
		goto az
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ci != 0 {
		goto aA
	}
	cl = c + 95
	cm = 0
	m.StepsLeft = b - 1
	fQ = Fn3359(m, s, cl, cm)
	a = m.M
	b = m.StepsLeft
	if fQ == cm {
		goto aB
	}
	cn = cl
aC:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fR != 13 {
		goto aD
	}
aE:
	bg = c + 48
	E = m.G0
	d = E + -64
	m.G0 = d
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iB = *(*int64)(unsafe.Add(a, uint32(l0+gw<<5+628)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh + 16
	gx = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = E + -16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gx
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(c8)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = E + -48
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(gz)+80))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	db = da + c8
	*(*int32)(unsafe.Add(a, uint32(c9)+36)) = db
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bi + 20
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gy
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if db == p {
		goto aF
	}
	gB = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if bj == 0 {
		goto aG
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+140))
	at = *(*int32)(unsafe.Add(a, uint32(gN+bj<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = bj - 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(at)+392)))
	if gO == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if dd == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
s:
	base.MemoryFill(m, at, int32(0), int32(393))
	au = at
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = au
	if au == 0 {
		A = p
		goto d
	}
	av = E + -48
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = m.G0
	aw = gP - 32
	m.G0 = aw
	R = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+392)))
	if gQ != 0 {
		goto aH
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if dl == 0 {
		goto aI
	}
	X = R + 20
	bn = dl<<4 - 16
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 4
	gX = *(*int32)(unsafe.Add(a, uint32(X-dm)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	dn = aw + dm
	do = *(*int32)(unsafe.Add(a, uint32(X-12)))
	m.StepsLeft = b - 1
	Fn2725(m, dn, av, do)
	a = m.M
	b = m.StepsLeft
	dp = 0
	m.StepsLeft = b - 1
	bo = Fn2726(m, av, de, dn, do, gY, gX, dp)
	a = m.M
	b = m.StepsLeft
	if bo == dp {
		F = bo
		goto e
	}
	dq = 16
	if bn != 0 {
		X = X + dq
		bn = bn - dq
		goto aJ
	}
	F = bo
e:
	m.G0 = aw + 32
	if F == 0 {
		A = p
		goto d
	}
	m.StepsLeft = b - 1
	gZ = Fn2902(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		A = p
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dr != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	g1 = Fn3359(m, l0+936, E+-1, 2)
	a = m.M
	b = m.StepsLeft
	if g1 == 0 {
		A = p
		goto d
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	dv = g2
aL:
	if dv != 14 {
		goto aM
	}
	dM = E + -48
	m.StepsLeft = b - 1
	Fn3160(m, dM, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hg = Fn2633(m, l0, dM)
	a = m.M
	b = m.StepsLeft
	if hg != 0 {
		goto aN
	}
	dN = 0
aO:
	A = dN
d:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dO != 0 {
		goto aP
	}
aQ:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dP != 0 {
		goto aR
	}
aS:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	m.G0 = d - -64
	if A == 0 {
		goto f
	}
	dQ = 0
	m.StepsLeft = b - 1
	hr = Fn2633(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	if hr == dQ {
		q = dQ
		r = i
		goto a
	}
	dR = c + 47
	aa = s - 936
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+756))
	if dS != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	hu = Fn3359(m, s, dR, 1)
	a = m.M
	b = m.StepsLeft
	dU = hu
aU:
	q = dU
	r = 9
a:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if dV != 0 {
		goto aV
	}
aW:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dW != 0 {
		goto aX
	}
aY:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	if q == 0 {
		goto aZ
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	dX = r
	dY = hF
	goto Y
f:
	q = 0
	r = i
	goto a
ax:
	fA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, fA, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto f
ay:
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = fD + 1
	fE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(fE) < uint32(a4) {
		goto a0
	}
a1:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(fG) < uint32(a4) {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	am = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		base.MemoryFill(m, am, int32(0), int32(400))
		fJ = *(*int32)(unsafe.Add(a, uint32(f)))
		fK = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(fJ+fK<<2))) = am
		fL = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = fL + 1
		ao = am
		goto r
	}
u:
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fC)+73)) = uint8(fM)
	ao = 0
	goto r
a0:
	m.StepsLeft = b - 1
	fF = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if fF == 0 {
		goto u
	}
	goto a1
a2:
	fH = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	fI = Fn2953(m, f+140, a4-fH)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto u
	}
	goto a3
az:
	q = 0
	r = i
	goto a
aB:
	q = 0
	r = i
	goto a
aA:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ci - cj
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ck = (fP + cj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ck
	cn = l0 + ck<<5 + 624
	goto aC
aD:
	co = l0 + 756
	fS = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(co))) = fS + cp
	cq = l0 + 752
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = (fT - cp) & 3
	I = 0
	fU = m.G0
	J = fU - 16
	m.G0 = J
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cr != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	fW = Fn3359(m, l0+936, J+15, 2)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto a5
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+15)))
	cv = fX
a6:
	if 15 == cv {
		goto a7
	}
	cw = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 267, cw)
	a = m.M
	b = m.StepsLeft
	a5 = cw
v:
	m.G0 = J + 16
	if a5 == 0 {
		q = I
		r = i
		goto a
	}
	cx = c + 47
	K = s - 936
	cy = *(*int32)(unsafe.Add(a, uint32(K)+756))
	if cy != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	f0 = Fn3359(m, s, cx, 0)
	a = m.M
	b = m.StepsLeft
	cA = f0
a9:
	if cA == 0 {
		q = I
		r = i
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	switch u - 11 {
	case 0, 2:
		goto ba
	default:
	}
	cD = 28
	a7 = 255
	if base.B2i32(uint32((u-cD)&a7) < uint32(cD))|base.B2i32(uint32((u-73)&a7) < 6)|(base.B2i32(u == 17)|base.B2i32(uint32((u-56)&a7) < 16)) == 0 {
		goto bb
	}
bc:
	cF = 1
bd:
	if cF == 0 {
		goto be
	}
	f3 = m.G0
	L = f3 - 16
	m.G0 = L
	f4 = m.G0
	D = f4 - 32
	m.G0 = D
	cG = l0 + 624
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cI = cH << 5
	ap = cG + cI
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((aq-17)&255) <= 1 {
		goto bf
	}
	m.StepsLeft = b - 1
	gc = Fn3364(m, aq&255)
	a = m.M
	b = m.StepsLeft
	cN = aq
	cO = cI
	O = gc
bg:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+cO+628)))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	if ge&1 == 0 {
		goto bh
	}
bi:
	if O == 536871040 {
		goto bj
	}
	if O != 536870925 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 8432773
	m.StepsLeft = b - 1
	gg = Fn2688(m, l0, ba, 171, D)
	a = m.M
	b = m.StepsLeft
	if gg == 0 {
		goto h
	}
	o = 536870925
i:
	m.G0 = D + 32
	if o != 0 {
		goto bk
	}
	cU = o
bl:
	m.G0 = L + 16
	if cU == 0 {
		goto f
	}
bm:
	cV = 16
	gn = m.G0
	P = gn - cV
	m.G0 = P
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cW != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	gq = Fn3359(m, l0+936, P+15, 2)
	a = m.M
	b = m.StepsLeft
	if gq == 0 {
		goto bo
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+15)))
	c0 = gr
bp:
	if cV == c0 {
		goto bq
	}
	c1 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 260, c1)
	a = m.M
	b = m.StepsLeft
	be = c1
x:
	m.G0 = P + 16
	if be == 0 {
		q = I
		r = i
		goto a
	}
	gs = m.G0
	Q = gs - 16
	m.G0 = Q
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c2 != 0 {
		goto br
	}
	m.StepsLeft = b - 1
	gu = Fn3359(m, l0+936, Q+15, 2)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		goto bs
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+15)))
	c6 = gv
bt:
	if 13 == c6 {
		goto bu
	}
	c7 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 198, c7)
	a = m.M
	b = m.StepsLeft
	bf = c7
y:
	m.G0 = Q + 16
	if bf == 0 {
		q = I
		r = i
		goto a
	}
	goto aE
a4:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cr - cs
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ct = (fV + cs) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ct<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(cu)
	cv = cu
	goto a6
a5:
	a5 = 0
	goto v
a7:
	a5 = 1
	goto v
a8:
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(K)+756)) = cy - a6
	fY = *(*int32)(unsafe.Add(a, uint32(K)+752))
	cz = (fY + a6) & 3
	*(*int32)(unsafe.Add(a, uint32(K)+752)) = cz
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+cz<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(fZ)
	cA = a6
	goto a9
ba:
	cB = 16
	if u == 11 {
		goto bv
	}
	m.StepsLeft = b - 1
	f2 = Fn2939(m, l0, cB, l1)
	a = m.M
	b = m.StepsLeft
	cC = f2
bw:
	if cC != 0 {
		goto bm
	}
	goto f
bv:
	m.StepsLeft = b - 1
	f1 = Fn2938(m, l0, cB, l1)
	a = m.M
	b = m.StepsLeft
	cC = f1
	goto bw
bx:
	cF = base.B2i32(uint32((u-25)&255) < 3)
	goto bd
bb:
	cE = u - 72
	if base.B2i32(35 <= uint32(cE&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(cE))%64)))&1 == 0) != 0 {
		goto bx
	}
	goto bc
be:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 183, 0, 1)
	a = m.M
	b = m.StepsLeft
	q = I
	r = i
	goto a
by:
	m.StepsLeft = b - 1
	Fn10874(m, a8, cK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if ar&-268435456 == 268435456 {
		goto bz
	}
	a9 = ar & -268238848
	if a9 != 537001984 {
		goto bA
	}
	N = 2
g:
	if N != f6-f5 {
		goto bB
	}
	cL = aq
bC:
	cM = cH << 5
	gb = *(*int32)(unsafe.Add(a, uint32(cG+cM)+16))
	cN = cL
	cO = cM
	O = gb
	goto bg
bz:
	a8 = ar & 268435455
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+276))
	if uint32(cK) <= uint32(a8) {
		goto by
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+272))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+a8<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	N = f9
	goto g
bD:
	N = 3
	goto g
bA:
	if a9 == 536936448 {
		N = 1
		goto g
	}
	if a9 != 536870912 {
		goto bD
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ar&65535*12)+uint32(_consts[284])))
	N = ga
	goto g
bB:
	cL = 126
	goto bC
h:
	o = 0
	goto i
bj:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 8482065
	m.StepsLeft = b - 1
	gi = Fn2688(m, l0, ba, 171, D+16)
	a = m.M
	b = m.StepsLeft
	if gi != 0 {
		o = 536871040
		goto i
	}
	goto h
w:
	m.StepsLeft = b - 1
	gh = Fn2679(m, l0, O, ba, l1, cN&255)
	a = m.M
	b = m.StepsLeft
	if gh == 0 {
		goto h
	}
	o = O
	goto i
bh:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cP)+33)))
	if gf&64 == 0 {
		goto w
	}
	goto bi
bk:
	if o == 536870925 {
		goto bE
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = gl << 5
	eA = *(*int64)(unsafe.Add(a, uint32(l0+bb+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = o
	if o == 536870934 {
		goto bF
	}
bG:
	if o == 536871040 {
		goto bH
	}
	cR = 15
bI:
	bc = bb
	bd = cR
z:
	eB = *(*int64)(unsafe.Add(a, uint32(l0+bc+628)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(L))) = eB
	cS = 0
	m.StepsLeft = b - 1
	gm = Fn2867(m, l0, o, 15, L, cS)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto bJ
	}
	cT = cS
bK:
	cU = cT
	goto bl
bE:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(cQ)+168))
	*(*int32)(unsafe.Add(a, uint32(cQ)+168)) = gj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bc = gk << 5
	bd = 16
	goto z
bF:
	if base.I32_wrap_i64(int64(uint64(eA)>>32)) == base.I32_wrap_i64(eA)+5 {
		bc = bb
		bd = 19
		goto z
	}
	goto bG
bH:
	cR = 18
	goto bI
bJ:
	cT = bd
	goto bK
bn:
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cW - cX
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cY = (gp + cX) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cY
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(P)+15)) = uint8(cZ)
	c0 = cZ
	goto bp
bo:
	be = 0
	goto x
bq:
	be = 1
	goto x
br:
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c2 - c3
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c4 = (gt + c3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c4<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(c5)
	c6 = c5
	goto bt
bs:
	bf = 0
	goto y
bu:
	bf = 1
	goto y
aF:
	gA = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, gA, 133, d, 2)
	a = m.M
	b = m.StepsLeft
	A = p
	goto d
aG:
	gD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = gD + 1
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(gE) < uint32(bk) {
		goto bL
	}
bM:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(gG) < uint32(bk) {
		goto bN
	}
bO:
	m.StepsLeft = b - 1
	as = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		base.MemoryFill(m, as, int32(0), int32(400))
		gJ = *(*int32)(unsafe.Add(a, uint32(g)))
		gK = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(gJ+gK<<2))) = as
		gL = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = gL + 1
		au = as
		goto t
	}
A:
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(gC)+73)) = uint8(gM)
	au = 0
	goto t
bL:
	m.StepsLeft = b - 1
	gF = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		goto A
	}
	goto bM
bN:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	gI = Fn2953(m, g+140, bk-gH)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		goto A
	}
	goto bO
aH:
	df = 1
	dg = 0
	y = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if y != 0 {
		goto bP
	}
	ax = dg
bQ:
	bl = y + ax<<2
	ay = bl + ax<<4
	if y == 0 {
		az = dg
		U = bl
		goto j
	}
	gS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(gS) {
		goto bR
	}
	S = ax<<2 + y + 16
	T = y + 4
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(S) {
		az = T
		U = S
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(gT) <= 1 {
		S = S + 16
		T = T + 4
		goto bS
	}
	az = T
	U = S
j:
	if U == ay {
		F = df
		goto e
	}
	dh = az
	V = U
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+12)))
	di = aw + 4
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn2725(m, di, av, dj)
	a = m.M
	b = m.StepsLeft
	dk = 0
	m.StepsLeft = b - 1
	bm = Fn2726(m, av, de, di, dj, gV, gU, dk)
	a = m.M
	b = m.StepsLeft
	if bm == dk {
		F = bm
		goto e
	}
	aA = dh + 4
	W = V + 16
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(W) {
		goto bV
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(gW) < 2 {
		aA = aA + 4
		W = W + 16
		goto bU
	}
bV:
	if W != ay {
		dh = aA
		V = W
		goto bT
	}
	F = bm
	goto e
bP:
	ax = df << (uint(32-gR) % 32)
	goto bQ
bR:
	az = y
	U = bl
	goto j
aI:
	F = 1
	goto e
aK:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dr - ds
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dt = (g0 + ds) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dt
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dt<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(du)
	dv = du
	goto aL
aM:
	dw = base.I32_wrap_i64(iB)
	Y = m.G0
	z = Y + -64
	m.G0 = z
	m.StepsLeft = b - 1
	k = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	dx = k + 12
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	m.StepsLeft = b - 1
	Z = Fn3273(m, l0+88, dw)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(dy) <= uint32(Z) {
		goto bX
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	dz = g5 + Z
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+Z<<2)))
	bp = dw - g7
	if Z != 0 {
		goto bY
	}
	dD = 1073741823
	if uint32(bp-dD) < 3221225472 {
		aB = dD
		goto B
	}
	dE = 1073741823
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+52))
	dF = g9 + bp
	if uint32(dE) <= uint32(dF) {
		goto bZ
	}
	dG = dF
b0:
	aB = dG
B:
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = aB
	dH = Y + -11
	dI = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, dH, dI, Y+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dz
	dJ = Y + -22
	m.StepsLeft = b - 1
	Fn2728(m, dJ, dI, Y+-48)
	a = m.M
	b = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ
	m.StepsLeft = b - 1
	hc = Fn1116(m, k, hb, ha, dz, aB, 192, z)
	a = m.M
	b = m.StepsLeft
	if hc != 0 {
		goto b1
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dK != 0 {
		goto b2
	}
	br = bq
b3:
	if br != dx {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
C:
	m.G0 = z - -64
	A = p
	goto d
bX:
	m.StepsLeft = b - 1
	Fn10874(m, Z, dy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g3)+73)) = uint8(g4)
	goto C
bY:
	dA = 1073741823
	dB = bp + 1
	if uint32(dA) <= uint32(dB) {
		goto b6
	}
	dC = dB
b7:
	aB = dC
	goto B
b6:
	dC = dA
	goto b7
bZ:
	dG = dE
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn2729(m, l0, k, 193)
	a = m.M
	b = m.StepsLeft
	goto C
b2:
	aC = bq
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	if aD != 0 {
		goto b9
	}
ca:
	dL = aC + 4
	if uint32(dL) < uint32(bq+dK<<2) {
		aC = dL
		goto b8
	}
	hf = *(*int32)(unsafe.Add(a, uint32(k)))
	br = hf
	goto b3
b9:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+28)))
	if hd&1 != 0 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	he = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	Fn1062(m, he)
	a = m.M
	b = m.StepsLeft
	goto cc
b4:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto b5
aN:
	dN = 9
	goto aO
aP:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hh = *(*int32)(unsafe.Add(a, uint32(aE)+700))
	hi = *(*int32)(unsafe.Add(a, uint32(aE)+704))
	*(*int32)(unsafe.Add(a, uint32(hh+hi<<2))) = dO
	hj = *(*int32)(unsafe.Add(a, uint32(aE)+704))
	*(*int32)(unsafe.Add(a, uint32(aE)+704)) = hj + 1
	goto aQ
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hk = *(*int32)(unsafe.Add(a, uint32(aF)+140))
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+144))
	*(*int32)(unsafe.Add(a, uint32(hk+hl<<2))) = dP
	hm = *(*int32)(unsafe.Add(a, uint32(aF)+144))
	*(*int32)(unsafe.Add(a, uint32(aF)+144)) = hm + 1
	goto aS
aT:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+756)) = dS - bs
	hs = *(*int32)(unsafe.Add(a, uint32(aa)+752))
	dT = (hs + bs) & 3
	*(*int32)(unsafe.Add(a, uint32(aa)+752)) = dT
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dT<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(ht)
	dU = bs
	goto aU
aV:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hv = *(*int32)(unsafe.Add(a, uint32(aG)+700))
	hw = *(*int32)(unsafe.Add(a, uint32(aG)+704))
	*(*int32)(unsafe.Add(a, uint32(hv+hw<<2))) = dV
	hx = *(*int32)(unsafe.Add(a, uint32(aG)+704))
	*(*int32)(unsafe.Add(a, uint32(aG)+704)) = hx + 1
	goto aW
aX:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hy = *(*int32)(unsafe.Add(a, uint32(aH)+140))
	hz = *(*int32)(unsafe.Add(a, uint32(aH)+144))
	*(*int32)(unsafe.Add(a, uint32(hy+hz<<2))) = dW
	hA = *(*int32)(unsafe.Add(a, uint32(aH)+144))
	*(*int32)(unsafe.Add(a, uint32(aH)+144)) = hA + 1
	goto aY
aZ:
	v = 0
	goto b
Z:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dZ != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	hH = Fn3359(m, s, c+48, 2)
	a = m.M
	b = m.StepsLeft
	if hH == 0 {
		goto ce
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	d3 = hI
cf:
	if d3&255 == 13 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 200, 0, 1)
	a = m.M
	b = m.StepsLeft
ce:
	v = 0
	goto b
cg:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hK = *(*int32)(unsafe.Add(a, uint32(bF+hJ<<5)))
	hL = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(hL)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bt + 16
	hM = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hM
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = c + 48
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(hO)+80))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+36))
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(d4)+36)) = d6
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bu + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d6 == B {
		goto ch
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if bv == 0 {
		goto ci
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+140))
	aJ = *(*int32)(unsafe.Add(a, uint32(h2+bv<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = bv - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+392)))
	if h3 == 0 {
		goto D
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if d8 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
D:
	base.MemoryFill(m, aJ, int32(0), int32(393))
	aK = aJ
E:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aK
	if aK == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	h4 = Fn2902(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		goto ck
	}
cl:
	aO = 0
	aP = B
k:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ev != 0 {
		goto cm
	}
cn:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ew != 0 {
		goto co
	}
cp:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	if aP != 0 {
		ey = aO
		goto aa
	}
	v = 0
	goto b
cd:
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dZ - d0
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d1 = (hG + d0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d1<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(d2)
	d3 = d2
	goto cf
ck:
	m.StepsLeft = b - 1
	h5 = Fn2633(m, l0, c+48)
	a = m.M
	b = m.StepsLeft
	if h5 == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	iC = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iC
	h6 = m.G0
	ab = h6 - 16
	m.G0 = ab
	eC = *(*int64)(unsafe.Add(a, uint32(c+8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d9 != 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	h8 = Fn3359(m, l0+936, ab+15, 2)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto cs
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+15)))
	ed = h9
ct:
	if ed == 14 {
		eu = 1
		goto cu
	}
	t = base.I32_wrap_i64(eC)
	ee = base.I32_wrap_i64(int64(uint64(eC) >> 32))
	ac = m.G0
	C = ac + -64
	m.G0 = C
	m.StepsLeft = b - 1
	l = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	ef = l + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	m.StepsLeft = b - 1
	ad = Fn3273(m, t+88, ee)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if uint32(eg) <= uint32(ad) {
		goto cw
	}
	ic = *(*int32)(unsafe.Add(a, uint32(t)+616))
	eh = ic + ad
	id = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ie = *(*int32)(unsafe.Add(a, uint32(id+ad<<2)))
	bx = ee - ie
	if ad != 0 {
		goto cx
	}
	el = 1073741823
	if uint32(bx-el) < 3221225472 {
		aL = el
		goto F
	}
	em = 1073741823
	ig = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+52))
	en = ih + bx
	if uint32(em) <= uint32(en) {
		goto cy
	}
	eo = en
cz:
	aL = eo
F:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aL
	ep = ac + -11
	eq = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, ep, eq, ac+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = eh
	er = ac + -22
	m.StepsLeft = b - 1
	Fn2728(m, er, eq, ac+-48)
	a = m.M
	b = m.StepsLeft
	ii = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ij = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(C))) = er
	m.StepsLeft = b - 1
	ik = Fn1116(m, l, ij, ii, eh, aL, 192, C)
	a = m.M
	b = m.StepsLeft
	if ik != 0 {
		goto cA
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if es != 0 {
		goto cB
	}
	bz = by
cC:
	if bz != ef {
		goto cD
	}
cE:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = C - -64
cs:
	eu = 0
cu:
	m.G0 = ab + 16
	aO = 9
	aP = eu
	goto k
ch:
	hP = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, hP, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	goto cl
ci:
	hS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = hS + 1
	hT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(hT) < uint32(bw) {
		goto cF
	}
cG:
	hV = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(hV) < uint32(bw) {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	aI = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		base.MemoryFill(m, aI, int32(0), int32(400))
		hY = *(*int32)(unsafe.Add(a, uint32(h)))
		hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(hY+hZ<<2))) = aI
		h0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = h0 + 1
		aK = aI
		goto E
	}
H:
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(hR)+73)) = uint8(h1)
	aK = 0
	goto E
cF:
	m.StepsLeft = b - 1
	hU = Fn2953(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if hU == 0 {
		goto H
	}
	goto cG
cH:
	hW = *(*int32)(unsafe.Add(a, uint32(h)+144))
	m.StepsLeft = b - 1
	hX = Fn2953(m, h+140, bw-hW)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		goto H
	}
	goto cI
cj:
	aO = 0
	aP = B
	goto k
cq:
	aO = 1
	aP = B
	goto k
cr:
	ea = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d9 - ea
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eb = (h7 + ea) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eb<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ab)+15)) = uint8(ec)
	ed = ec
	goto ct
cw:
	m.StepsLeft = b - 1
	Fn10874(m, ad, eg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	ia = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(ia)+73)) = uint8(ib)
	goto G
cx:
	ei = 1073741823
	ej = bx + 1
	if uint32(ei) <= uint32(ej) {
		goto cJ
	}
	ek = ej
cK:
	aL = ek
	goto F
cJ:
	ek = ei
	goto cK
cy:
	eo = em
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn2729(m, t, l, 194)
	a = m.M
	b = m.StepsLeft
	goto G
cB:
	aM = by
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	if aN != 0 {
		goto cM
	}
cN:
	et = aM + 4
	if uint32(et) < uint32(by+es<<2) {
		aM = et
		goto cL
	}
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = in
	goto cC
cM:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+28)))
	if il&1 != 0 {
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto cN
cO:
	im = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
	goto cP
cD:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto cE
cm:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	io = *(*int32)(unsafe.Add(a, uint32(aQ)+700))
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)+704))
	*(*int32)(unsafe.Add(a, uint32(io+ip<<2))) = ev
	iq = *(*int32)(unsafe.Add(a, uint32(aQ)+704))
	*(*int32)(unsafe.Add(a, uint32(aQ)+704)) = iq + 1
	goto cn
co:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ir = *(*int32)(unsafe.Add(a, uint32(aR)+140))
	is = *(*int32)(unsafe.Add(a, uint32(aR)+144))
	*(*int32)(unsafe.Add(a, uint32(ir+is<<2))) = ew
	it = *(*int32)(unsafe.Add(a, uint32(aR)+144))
	*(*int32)(unsafe.Add(a, uint32(aR)+144)) = it + 1
	goto cp
ab:
	v = 1
	goto b
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cq, ez, c, eA, cr, cs, ct, cu, cv, a0, ah, cw, cx, ai, eB, aj int32
	var a1, ak, cy, eC, eD, cz, cA, cB, al, eE, cC, cD, h, eF, F, G int32
	var e, a2, am, cE, eG, eH, eI, cF, cG, a3, a4, cH, cI, an, cJ, a5 int32
	var cK, a6, ao, eJ, ap, t, a7, cL, i, aq, H, a8, I, f, cM, eK int32
	var a9, ar, ba, bb, bc, cN, bd, cO, as, eL, cP, be, cQ, cR, bf, cS int32
	var cT, cU, bg, cV, cW, cX, u, bh, J, bi, bj, j, k, K, v, w int32
	var L, cY, cZ, c0, bk, eM, l, c1, c2, x, bl, c3, bm, c4, bn, c5 int32
	var c6, c7, at, N, c8, eN, eO, au, n, g, c9, O, eP, o, bo, bp int32
	var da, db, eQ, av, p, dc, dd, eR, bq, br, bs, aw, de, df, dg, bt int32
	var dh, di, bu, dj, dk, bv, P, Q, dl, R, S, ax, dm, dn, eS, do int32
	var ay, T, dp, dq, az, bw, bx, by, dr, ds, dt, bz, du, dv, bA, dw int32
	var dx, aA, aB, bB, bC, aC, y, bD, dy, aD, eT, q, dz, dA, eU, bE int32
	var bF, bG, aE, dB, dC, dD, bH, dE, dF, bI, dG, dH, aF, bJ, aG, dI int32
	var bK, dJ, dK, aH, aI, U, eV, dL, dM, dN, dO, dP, bL, bM, dQ, dR int32
	var bN, bO, bP, bQ, bR, eW, dS, dT, dU, eX, eY, eZ, e0, dV, e1, dW int32
	var e2, e3, dX, z, dY, dZ, aJ, d0, d1, A, e4, bS, bT, aK, bU, d2 int32
	var d3, d4, bV, d5, d6, bW, d7, d8, bX, aL, aM, d9, V, W, X, ea int32
	var e5, e6, bY, eb, ec, bZ, aN, aO, e7, e8, aP, b0, b1, b2, e9, fa int32
	var b3, fb, B, ed, C, b4, b5, aQ, r, ee, ef, fc, b6, aR, b7, b8 int32
	var eg, eh, ei, b9, ej, ek, ca, el, em, Y, cb, Z, en, aa, aS, ab int32
	var fd, eo, cc, aT, aU, fe, ff, aV, cd, ce, cf, fg, fh, cg, fi, D int32
	var E, ch, ci, aW, s, ep, eq, fj, cj, aX, ck, cl, er, es, et, cm int32
	var eu, ev, cn, ew, ex, ac, co, ad, ey, ae, aY, af, fk, d int32
	var fl, fm, cp, fn, aZ, fo, fp, ag int64
	_, _, _, _, _, _ = eK, eR, eU, e4, fc, fj
	cq = 0
	ez = m.G0
	c = ez - 48
	m.G0 = c
	switch l3 {
	case 0:
		d = 536871024
		goto b
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
	}
d:
	if l2 != 0 {
		goto X
	}
	ai = 1
Y:
	eB = m.G0
	aj = eB - 16
	m.G0 = aj
	a1 = l3 & 2147483632
	if a1 != 0 {
		goto Z
	}
aa:
	cA = l3 & 15
	if cA == 0 {
		h = l3
		goto j
	}
	cB = cA
	al = a1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*int8)(unsafe.Add(a, uint32(ai+al))))
	if eE < 0 {
		goto ac
	}
	cC = 1
	cD = cB - cC
	if cD != 0 {
		cB = cD
		al = al + cC
		goto ab
	}
	h = l3
j:
	m.G0 = aj + 16
	if h != l3 {
		goto ad
	}
	m.StepsLeft = b - 1
	e1 = Fn3173(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	d = e1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a0 = base.I32_extend8_s(cv)
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	if base.B2i32(cv&254 == 194)&base.B2i32(ah < -64) == 0 {
		goto ae
	}
	d = (ah|a0<<6)&255 | 536936448
	goto b
W:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 1 < uint32((cr-49)&255) {
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 9 < uint32((cs-48)&255) {
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if 9 < uint32((ct-48)&255) {
		goto d
	}
	cu = cr*100 + cs*10 + ct - 5328
	if 255 < uint32(cu) {
		goto d
	}
	d = cu | 537067520
	goto b
U:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	d = eA | 536936448
	goto b
ae:
	if ah|a0 < 0 {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[286]))))
	if cw == 255 {
		goto d
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[286]))))
	if cx == 255 {
		goto d
	}
	d = cw<<6 + cx | 537001984
	goto b
s:
	aT = cc<<1 + 12
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	fe = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	if uint32(fe) < uint32(aT) {
		goto af
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ce = (0-cd)&7 + cd
	cf = ce + aT
	fg = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if base.B2i32(uint32(fg) < uint32(cf))|base.B2i32(uint32(cf) < uint32(cd)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cf
	if ce != 0 {
		D = ce
		goto u
	}
t:
	m.StepsLeft = b - 1
	fh = Fn2611(m, aU, aT)
	a = m.M
	b = m.StepsLeft
	cg = fh
ag:
	if cg != 0 {
		D = cg
		goto u
	}
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(fi)
	d = 0
	goto b
v:
	aN = bZ + 12
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(e7) < uint32(aN) {
		goto ah
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	b1 = (0-b0)&7 + b0
	b2 = b1 + aN
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(e9) < uint32(b2))|base.B2i32(uint32(b2) < uint32(b0)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b2
	if b1 != 0 {
		B = b1
		goto x
	}
w:
	m.StepsLeft = b - 1
	fa = Fn2611(m, aO, aN)
	a = m.M
	b = m.StepsLeft
	b3 = fa
ai:
	if b3 != 0 {
		B = b3
		goto x
	}
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(fb)
	d = 0
	goto b
aj:
	bY = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == bY {
		eo = eb
		cc = bY
		goto s
	}
	ec = eb
	bZ = bY
	goto v
y:
	dX = 0
	z = l2
	dY = dX
	dZ = dX
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dY&65535 != 0 {
		V = z
		W = 0
		goto k
	}
	aJ = z + 1
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if 0 <= d0 {
		goto al
	}
	d1 = 0
	A = d0 & 255
	e4 = base.B2i32(A&224 == 192)
	if A&224 == 192 {
		goto am
	}
	if A&240 == 224 {
		goto an
	}
	if A&248 != 240 {
		goto a
	}
	bS = d1
	bT = 65536
	aK = 3
	bU = 7
z:
	if l-aJ < aK {
		goto a
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if -65 < d2 {
		goto a
	}
	d3 = bU & A
	d4 = d3 << 6
	bV = d4 | d2&63
	if A&224 == 192 {
		goto ao
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -65 < d5 {
		goto a
	}
	d6 = bV << 6
	bW = d6 | d5&63
	if bS != 0 {
		goto ap
	}
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	if -65 < d7 {
		goto a
	}
	d8 = bW << 6
	bX = bW
	aL = d8
	aM = d8 | d7&63
A:
	if base.B2i32(bX&32736 == 864)|base.B2i32(1114111 < uint32(aL))|base.B2i32(uint32(aM) < uint32(bT)) != 0 {
		goto a
	}
	d9 = aJ + aK
	if uint32(aL) < 65536 {
		V = d9
		W = 0
		goto k
	}
	V = d9
	W = aM&1023 | -9216
k:
	X = dZ + 1
	if W|base.B2i32(uint32(V) < uint32(l)) != 0 {
		z = V
		dY = W
		dZ = X
		goto ak
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == 0 {
		goto aq
	}
	if uint32(X) < 1073741823 {
		ec = ea
		bZ = X
		goto v
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(e6)
	d = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ag
	dW = base.I32_wrap_i64(ag)
	if dW == 0 {
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>32)))))
	if uint32(e2) < 2 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	d = e3
	goto b
ar:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ai = l2
	goto Y
Z:
	ak = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = ai + ak
	m.StepsLeft = b - 1
	eC = Fn311(m, cy)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto at
	}
	cz = ak + 16
	if a1 != cz {
		ak = cz
		goto as
	}
	goto aa
at:
	m.StepsLeft = b - 1
	Fn312(m, aj+8, cy)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	h = eD + ak
	goto j
ac:
	h = al
	goto j
ad:
	if uint32(l3) < uint32(h) {
		goto ar
	}
	eF = m.G0
	F = eF - 16
	m.G0 = F
	G = ai + h
	e = l3 - h
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = e & -16
	if a2 != 0 {
		goto av
	}
aw:
	cG = e & 15
	if cG != 0 {
		goto ax
	}
	t = 1
h:
	m.G0 = F + 16
	a7 = 0
	if l3 == a7 {
		bk = a7
		goto ay
	}
	cL = l3 + l2
	i = l2
	aq = a7
	H = cq
	a8 = cq
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = i + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 0 <= base.I32_extend8_s(f) {
		goto aA
	}
	cM = 0
	eK = base.B2i32(f&224 == 192)
	if f&224 == 192 {
		goto aB
	}
	if f&240 == 224 {
		goto aC
	}
	if f&248 != 240 {
		goto m
	}
	a9 = cM
	ar = 3
	ba = 65536
	bb = 7
C:
	bc = cL - I
	if ar <= bc {
		goto aD
	}
	bd = 1
	cO = (bc + bd) & 255
	if uint32(cO) < 2 {
		be = bd
		goto D
	}
	as = bd
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(as+i))))
	if -64 <= eL {
		be = as
		goto D
	}
	cP = as + 1
	if cO != cP {
		as = cP
		goto aE
	}
	be = (bc-1)&255 + 2
D:
	j = 65533
	k = be + i
g:
	if a8 == 0 {
		goto aF
	}
	K = k
	v = aq
	w = (aq&65535 | j<<16 ^ base.I32_rotl(H, int32(5))) * -1640531527
	L = 0
n:
	if uint32(K) < uint32(cL) {
		i = K
		aq = v
		H = w
		a8 = L
		goto az
	}
	cY = 5
	cZ = -1640531527
	if L != 0 {
		goto aG
	}
	c0 = w
aH:
	bk = c0
ay:
	eM = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(eM)
	l = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25397020
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	c1 = -2
	c2 = bk * -1640531527
	if uint32(c2) <= 1 {
		goto aI
	}
	x = c2 & c1
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl == 0 {
		goto aK
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bm = int32(uint32(x) >> (uint(c3) % 32))
	c4 = 2
	bn = bl + bm<<(uint(c4)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	c5 = 32 - c3
	c6 = bl + int32(1)<<(uint(c5)%32)<<(uint(c4)%32) + bm<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if c7 == 0 {
		goto aL
	}
	if x == c7&-2 {
		goto aM
	}
	dL = c5
aN:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(dM)
	dN = -1
	fm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dO = bm
	dP = dM
	bL = 1
	bM = bn
	cp = fm
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = c + 8
	if dP != 0 {
		bN = dQ
		aZ = cp
		bO = 1
		goto E
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if dR == 1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dR | 1
	bN = c + 40
	aZ = cp
	bO = 0
E:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = (dO + bL) & int32(int64(dN<<(uint(dL)%32))^int64(dN))
	bR = bP + bQ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bR
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bP != 0 {
		goto aQ
	}
	dS = 0
aR:
	dT = bP + dS<<2 + bQ<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dU != 0 {
		goto aS
	}
	dV = bN
aT:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	fo = *(*int64)(unsafe.Add(a, uint32(dV)))
	ag = fo
	goto l
aU:
	m.StepsLeft = b - 1
	Fn237(m, ao, e, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn226(m, ap, e, e, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a6 = 0
	if cK&254 != 194 {
		t = a6
		goto h
	}
	ao = a5 + 1
	if ao == e {
		t = a6
		goto h
	}
	if uint32(e) <= uint32(ao) {
		goto aU
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(G+ao))))
	if -64 <= eJ {
		t = a6
		goto h
	}
	ap = a5 + 2
	if uint32(ap) <= uint32(e) {
		goto aW
	}
	goto aV
av:
	am = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = G + am
	m.StepsLeft = b - 1
	eG = Fn311(m, cE)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto aY
	}
	cF = am + 16
	if a2 != cF {
		am = cF
		goto aX
	}
	goto aw
aY:
	m.StepsLeft = b - 1
	Fn312(m, F+8, cE)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	a5 = eH + am
	cK = eI
	goto F
ax:
	a3 = G + e&2147483632
	a4 = a2
	cH = cG
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if cI < 0 {
		a5 = a4
		cK = cI
		goto F
	}
	an = 1
	cJ = cH - an
	if cJ != 0 {
		a3 = a3 + an
		a4 = a4 + an
		cH = cJ
		goto aZ
	}
	t = an
	goto h
aW:
	G = G + ap
	e = e - ap
	goto au
aA:
	j = f
	k = I
	goto g
m:
	j = 65533
	k = I
	goto g
aB:
	a9 = cM
	ar = 1
	ba = 128
	bb = 31
	goto C
aC:
	a9 = 1
	ar = 2
	ba = 2048
	bb = 15
	goto C
a0:
	cQ = f & bb
	cR = cQ << 6
	bf = cR | cN&63
	if f&224 == 192 {
		goto a1
	}
	cS = i + 2
	cT = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	if -65 < cT {
		goto a2
	}
	cU = bf << 6
	bg = cU | cT&63
	if a9 != 0 {
		goto a3
	}
	cV = i + 3
	cW = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	if -65 < cW {
		goto a4
	}
	cX = bg << 6
	u = cX | cW&63
	bh = bg
	J = cX
G:
	if base.B2i32(bh&32736 == 864)|base.B2i32(1114111 < uint32(J))|base.B2i32(uint32(u) < uint32(ba)) != 0 {
		goto m
	}
	bi = I + ar
	if uint32(J) <= 65535 {
		j = u
		k = bi
		goto g
	}
	bj = int32(uint32(J)>>10) - 10304
	if a8 != 0 {
		goto a5
	}
	K = bi
	v = bj
	w = (u<<16&67043328 | bj&65535 | -603979776 ^ base.I32_rotl(H, int32(5))) * -1640531527
	L = 0
	goto n
aD:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if cN < -64 {
		goto a0
	}
	goto m
a1:
	u = bf
	bh = cQ
	J = cR
	goto G
a2:
	j = 65533
	k = cS
	goto g
a3:
	u = bg
	bh = bf
	J = cU
	goto G
a4:
	j = 65533
	k = cV
	goto g
a5:
	K = bi
	v = u&1023 | -9216
	w = (aq&65535 | bj<<16 ^ base.I32_rotl(H, int32(5))) * -1640531527
	L = 1
	goto n
aF:
	K = k
	v = j
	w = H
	L = 1
	goto n
aG:
	c0 = (int32(uint32(v&65280)>>8) ^ base.I32_rotl((v&255^base.I32_rotl(w, cY))*cZ, cY)) * cZ
	goto aH
aI:
	x = c1
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto y
aL:
	fl = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ag = fl
	goto l
a6:
	fp = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ag = fp
	goto l
aM:
	at = c + 20
	N = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = 0
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	eO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if eN != eO {
		goto e
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at)+16)))
	n = *(*int32)(unsafe.Add(a, uint32(at)+12))
	g = *(*int32)(unsafe.Add(a, uint32(at)+8))
	c9 = N + 12
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if eP&1 != 0 {
		goto a7
	}
	if O == 0 {
		goto H
	}
	dn = au & 65535
	if base.B2i32(dn == 0)&base.B2i32(uint32(n) <= uint32(g)) != 0 {
		goto e
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if dn != 0 {
		bC = au
		aC = g
		goto I
	}
	do = 1
	ay = g + do
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dp = base.I32_extend8_s(T)
	if 0 <= dp {
		bC = dp
		aC = ay
		goto I
	}
	dq = T & 224
	if dq == 192 {
		goto a8
	}
	if T&240 == 224 {
		goto a9
	}
	if T&248 != 240 {
		goto c
	}
	az = 3
	bw = 65536
	bx = c8
	by = 7
J:
	if n-ay < az {
		goto c
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if -65 < dr {
		goto c
	}
	ds = T & by
	dt = ds << 6
	bz = dt | dr&63
	if dq == 192 {
		goto ba
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -65 < du {
		goto c
	}
	dv = bz << 6
	bA = dv | du&63
	if bx != 0 {
		goto bb
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	if -65 < dw {
		goto c
	}
	dx = bA << 6
	aA = dx
	aB = dx | dw&63
	bB = bA
K:
	if base.B2i32(bB&32736 == 864)|base.B2i32(1114111 < uint32(aA))|base.B2i32(uint32(aB) < uint32(bw)) != 0 {
		goto c
	}
	if 65535 < uint32(aA) {
		goto bc
	}
	bC = aB
	aC = az + ay
I:
	if bC&65535 != eS {
		goto e
	}
	if O == 1 {
		aH = aC
		aI = 0
		goto o
	}
	y = aC
	bD = N + 13
	dy = O - 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(y) {
		goto e
	}
	aD = y + 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	dz = base.I32_extend8_s(q)
	if 0 <= dz {
		goto be
	}
	dA = 0
	eU = base.B2i32(q&224 == 192)
	if q&224 == 192 {
		goto bf
	}
	if q&240 == 224 {
		goto bg
	}
	if q&248 != 240 {
		goto c
	}
	bE = 7
	bF = 65536
	bG = dA
	aE = 3
L:
	if n-aD < aE {
		goto c
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if -65 < dB {
		goto c
	}
	dC = q & bE
	dD = dC << 6
	bH = dD | dB&63
	if q&224 == 192 {
		goto bh
	}
	dE = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	if -65 < dE {
		goto c
	}
	dF = bH << 6
	bI = dF | dE&63
	if bG != 0 {
		goto bi
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(y+3))))
	if -65 < dG {
		goto c
	}
	dH = bI << 6
	aF = dH | dG&63
	bJ = bI
	aG = dH
M:
	if base.B2i32(bJ&32736 == 864)|base.B2i32(1114111 < uint32(aG))|base.B2i32(uint32(aF) < uint32(bF)) != 0 {
		goto c
	}
	if 65535 < uint32(aG) {
		goto bj
	}
	dI = aF
	bK = aD + aE
bk:
	if dI&65535 != eT {
		goto e
	}
	dJ = 1
	dK = dy - dJ
	if dK != 0 {
		y = bK
		bD = bD + dJ
		dy = dK
		goto bd
	}
	aH = bK
	aI = 0
o:
	U = base.B2i32(aI&65535 == 0) & base.B2i32(uint32(n) <= uint32(aH))
i:
	if U != 0 {
		goto a6
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	dL = 32 - eV
	goto aN
H:
	aH = g
	aI = au
	goto o
c:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = 0
	goto i
a7:
	if O == 0 {
		goto H
	}
	o = g
	bo = au
	bp = c9
	da = O
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = bo & 65535
	if db|base.B2i32(uint32(o) < uint32(n)) == 0 {
		goto bm
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if db != 0 {
		goto bn
	}
	av = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dc = base.I32_extend8_s(p)
	if 0 <= dc {
		goto bo
	}
	dd = 0
	eR = base.B2i32(p&224 == 192)
	if p&224 == 192 {
		goto bp
	}
	if p&240 == 224 {
		goto bq
	}
	if p&248 != 240 {
		goto f
	}
	bq = 7
	br = 65536
	bs = dd
	aw = 3
N:
	if n-av < aw {
		goto f
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if -65 < de {
		goto f
	}
	df = p & bq
	dg = df << 6
	bt = dg | de&63
	if p&224 == 192 {
		goto br
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if -65 < dh {
		goto f
	}
	di = bt << 6
	bu = di | dh&63
	if bs != 0 {
		goto bs
	}
	dj = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	if -65 < dj {
		goto f
	}
	dk = bu << 6
	bv = bu
	P = dk | dj&63
	Q = dk
O:
	if base.B2i32(bv&32736 == 864)|base.B2i32(1114111 < uint32(Q))|base.B2i32(uint32(P) < uint32(br)) != 0 {
		goto f
	}
	dl = av + aw
	if uint32(Q) <= 65535 {
		goto bt
	}
	R = dl
	S = P&1023 | -9216
	ax = int32(uint32(Q)>>10) - 10304
p:
	if eQ != ax&65535 {
		goto e
	}
	dm = da - 1
	if dm != 0 {
		o = R
		bo = S
		bp = bp + 2
		da = dm
		goto bl
	}
	aH = R
	aI = S
	goto o
bm:
	U = 0
	goto i
bn:
	R = o
	S = 0
	ax = bo
	goto p
bo:
	R = av
	S = 0
	ax = dc
	goto p
bp:
	bq = 31
	br = 128
	bs = dd
	aw = 1
	goto N
bq:
	bq = 15
	br = 2048
	bs = 1
	aw = 2
	goto N
br:
	bv = df
	P = bt
	Q = dg
	goto O
bs:
	bv = bt
	P = bu
	Q = di
	goto O
bt:
	R = dl
	S = 0
	ax = P
	goto p
a8:
	az = do
	bw = 128
	bx = c8
	by = 31
	goto J
a9:
	az = 2
	bw = 2048
	bx = 1
	by = 15
	goto J
ba:
	aA = dt
	aB = bz
	bB = ds
	goto K
bb:
	aA = dv
	aB = bA
	bB = bz
	goto K
bc:
	U = 0
	goto i
be:
	dI = dz
	bK = aD
	goto bk
bf:
	bE = 31
	bF = 128
	bG = dA
	aE = 1
	goto L
bg:
	bE = 15
	bF = 2048
	bG = 1
	aE = 2
	goto L
bh:
	aF = bH
	bJ = dC
	aG = dD
	goto M
bi:
	aF = bI
	bJ = bH
	aG = dF
	goto M
bj:
	U = 0
	goto i
aP:
	fn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bN = dQ
	aZ = fn
	bO = 1
	goto E
aQ:
	dS = int32(1) << (uint(32-eW) % 32)
	goto aR
P:
	dO = bQ
	dP = bO
	bL = bL + 1
	bM = bR
	cp = aZ
	goto aO
aS:
	if dU&-2 != x {
		goto P
	}
	eX = *(*int32)(unsafe.Add(a, uint32(dT)))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.StepsLeft = b - 1
	e0 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, c+20, eX)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		goto P
	}
	dV = c + 40
	goto aT
B:
	if l3 == 0 {
		goto aj
	}
	goto y
al:
	V = aJ
	W = 0
	goto k
am:
	bS = d1
	bT = 128
	aK = 1
	bU = 31
	goto z
an:
	bS = 1
	bT = 2048
	aK = 2
	bU = 15
	goto z
ao:
	bX = d3
	aL = d4
	aM = bV
	goto A
ap:
	bX = bV
	aL = d6
	aM = bW
	goto A
aq:
	if uint32(X) < 1073741823 {
		eo = ea
		cc = X
		goto s
	}
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(e5)
	d = 0
	goto b
x:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if l3 != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	fd = Fn3172(m, l0, l1, c+8, B)
	a = m.M
	b = m.StepsLeft
	d = fd
	goto b
ah:
	m.StepsLeft = b - 1
	e8 = Fn2612(m, aO, aN)
	a = m.M
	b = m.StepsLeft
	b3 = e8
	goto ai
bu:
	C = l2
	b4 = ed
	b5 = B + 12
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4&65535 != 0 {
		goto bx
	}
	aQ = C + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ee = base.I32_extend8_s(r)
	if 0 <= ee {
		goto by
	}
	ef = 0
	fc = base.B2i32(r&224 == 192)
	if r&224 == 192 {
		goto bz
	}
	if r&240 == 224 {
		goto bA
	}
	if r&248 != 240 {
		goto a
	}
	b6 = 65536
	aR = 3
	b7 = ef
	b8 = 7
Q:
	if l-aQ < aR {
		goto a
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if -65 < eg {
		goto a
	}
	eh = b8 & r
	ei = eh << 6
	b9 = ei | eg&63
	if r&224 == 192 {
		goto bB
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(C+2))))
	if -65 < ej {
		goto a
	}
	ek = b9 << 6
	ca = ek | ej&63
	if b7 != 0 {
		goto bC
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(C+3))))
	if -65 < el {
		goto a
	}
	em = ca << 6
	Y = em | el&63
	cb = ca
	Z = em
R:
	if base.B2i32(cb&32736 == 864)|base.B2i32(1114111 < uint32(Z))|base.B2i32(uint32(Y) < uint32(b6)) != 0 {
		goto a
	}
	en = aQ + aR
	if uint32(Z) <= 65535 {
		goto bD
	}
	aa = en
	aS = int32(uint32(Z)>>10) + -64
	ab = Y&1023 | -9216
q:
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(aS)
	if ab|base.B2i32(uint32(aa) < uint32(l)) != 0 {
		C = aa
		b4 = ab
		b5 = b5 + 1
		goto bw
	}
	goto bv
bx:
	aa = C
	aS = b4
	ab = 0
	goto q
by:
	aa = aQ
	aS = ee
	ab = 0
	goto q
bz:
	b6 = 128
	aR = 1
	b7 = ef
	b8 = 31
	goto Q
bA:
	b6 = 2048
	aR = 2
	b7 = 1
	b8 = 15
	goto Q
bB:
	Y = b9
	cb = eh
	Z = ei
	goto R
bC:
	Y = ca
	cb = b9
	Z = ek
	goto R
bD:
	aa = en
	aS = Y
	ab = 0
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(D))) = eo
	if l3 != 0 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	fk = Fn3172(m, l0, l1, c+8, D)
	a = m.M
	b = m.StepsLeft
	d = fk
	goto b
af:
	m.StepsLeft = b - 1
	ff = Fn2612(m, aU, aT)
	a = m.M
	b = m.StepsLeft
	cg = ff
	goto ag
bE:
	E = l2
	ch = 0
	ci = D + 12
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch&65535 != 0 {
		goto bH
	}
	aW = E + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ep = base.I32_extend8_s(s)
	if 0 <= ep {
		goto bI
	}
	eq = 0
	fj = base.B2i32(s&224 == 192)
	if s&224 == 192 {
		goto bJ
	}
	if s&240 == 224 {
		goto bK
	}
	if s&248 != 240 {
		goto a
	}
	cj = 65536
	aX = 3
	ck = eq
	cl = 7
S:
	if l-aW < aX {
		goto a
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if -65 < er {
		goto a
	}
	es = cl & s
	et = es << 6
	cm = et | er&63
	if s&224 == 192 {
		goto bL
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(E+2))))
	if -65 < eu {
		goto a
	}
	ev = cm << 6
	cn = ev | eu&63
	if ck != 0 {
		goto bM
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(E+3))))
	if -65 < ew {
		goto a
	}
	ex = cn << 6
	ac = ex | ew&63
	co = cn
	ad = ex
T:
	if base.B2i32(co&32736 == 864)|base.B2i32(1114111 < uint32(ad))|base.B2i32(uint32(ac) < uint32(cj)) != 0 {
		goto a
	}
	ey = aW + aX
	if uint32(ad) <= 65535 {
		goto bN
	}
	ae = ey
	aY = int32(uint32(ad)>>10) - 10304
	af = ac&1023 | -9216
r:
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(aY)
	if af|base.B2i32(uint32(ae) < uint32(l)) != 0 {
		E = ae
		ch = af
		ci = ci + 2
		goto bG
	}
	goto bF
bH:
	ae = E
	aY = ch
	af = 0
	goto r
bI:
	ae = aW
	aY = ep
	af = 0
	goto r
bJ:
	cj = 128
	aX = 1
	ck = eq
	cl = 31
	goto S
bK:
	cj = 2048
	aX = 2
	ck = 1
	cl = 15
	goto S
bL:
	ac = cm
	co = es
	ad = et
	goto T
bM:
	ac = cn
	co = cm
	ad = ev
	goto T
bN:
	ae = ey
	aY = ac
	af = 0
	goto r
}
func Fn3492(m *base.Module, l0 int32, l1 int32) {
	var g uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, eY, d, n, S, ch, eZ, ci, cj, T, e0, ck, cl, cm, cn, aN int32
	var aO, aP, aQ, aR, e1, aS, U, e2, aT, aU, e3, aV, co, e4, e5, e6 int32
	var e7, cp, e8, c, cq, h, e9, fa, fb, fc, aW, V, cr, fd, cs, ct int32
	var W, fe, cu, cv, cw, cx, aX, aY, aZ, cy, a0, ff, a1, X, fg, a2 int32
	var a3, Y, p, Z, cz, fh, fi, cA, fj, fk, fl, a4, aa, cB, fm, cC int32
	var cD, ab, fn, cE, cF, cG, cH, a5, a6, a7, cI, a8, fo, a9, ac, fp int32
	var ba, bb, cJ, bc, ad, cK, fq, cL, cM, ae, fr, cN, cO, cP, cQ, bd int32
	var be, bf, cR, bg, fs, bh, af, ft, bi, bj, cS, l, ag, cT, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, f, ah, cU, ai, fD, cV, cW, bk, bl int32
	var q, bm, cX, cY, cZ, bn, fE, v, c0, aj, bo, c1, c2, c3, c4, fF int32
	var fG, fH, fI, fJ, fK, fL, bp, c5, c6, c7, c8, c9, da, ak, fM, bq int32
	var br, al, db, r, w, am, fN, fO, fP, fQ, bs, an, bt, dc, dd, fR int32
	var ao, de, bu, ap, bv, df, dg, fS, fT, i, fU, dh, di, s, A, B int32
	var aq, fV, fW, fX, dj, t, dk, ar, bw, fY, dl, dm, bx, dn, do, by int32
	var dp, C, fZ, f0, bz, dq, f1, dr, D, bA, ds, bB, bC, e, dt, as int32
	var f2, f3, at, f4, du, f5, f6, bD, au, dv, f7, dw, dx, av, f8, dy int32
	var dz, dA, dB, bE, bF, bG, dC, bH, f9, bI, aw, ga, bJ, bK, dD, gb int32
	var gc, dE, bL, gd, dF, bM, j, dG, E, dH, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, ax, gs, dI, dJ, dK, bN, gt, dL, F int32
	var dM, G, dN, ay, dO, dP, dQ, gu, dR, gv, dS, dT, gw, dU, dV, gx int32
	var gy, bO, o, gz, H, gA, dW, dX, bP, gB, dY, az, gC, dZ, gD, d0 int32
	var u, d1, aA, bQ, gE, d2, d3, bR, d4, d5, bS, d6, I, gF, bT, gG int32
	var d7, d8, gH, aB, d9, ea, bU, J, gI, gJ, eb, K, ec, aC, ed, ee int32
	var ef, gK, eg, gL, eh, gM, gN, ei, ej, gO, bV, k, ek, L, el, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, aD, g2, em, en int32
	var eo, bW, g3, ep, N, eq, O, er, aE, es, et, eu, g4, ev, g5, ew int32
	var ex, g6, ey, ez, g7, g8, g9, aF, bX, aG, eA, ha, eB, eC, aH, hb int32
	var eD, eE, eF, eG, bY, bZ, b0, b1, b2, hc, b3, aI, hd, b4, b5, he int32
	var eH, P, hf, hg, hh, hi, hj, b6, hk, hl, b7, eI, eJ, x, hm, eK int32
	var b8, b9, aJ, hn, y, ca, ho, aK, Q, eL, cb, hp, hq, eM, R, aL int32
	var eN, hr, eO, hs, ht, hu, cc, hv, cd, hw, eP, hx, eQ, hy, hz, eR int32
	var hA, hB, eS, hC, hD, hE, hF, ce, hG, hH, eT, hI, eU, hJ, hK, eV int32
	var hL, hM, eW, hN, hO, hP, hQ, cf, hR, hS, eX, hT int32
	var cg, aM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e2, fg, fj, fp, ft, fD, fS, ga, gs, gx, gA, gH, g2, g7, g8, hd
	_, _, _, _, _ = hk, hG, hI, hR, hT
	z = 0
	eY = m.G0
	d = eY - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	ch = S & 128
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ci = S & 15
	if ci == z {
		aO = z
		aP = z
		goto f
	}
	cj = m.G1
	T = cj + 52
	e0 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if e0 != ck&1073741823 {
		aT = 63
		goto g
	}
	if S&3 != 1 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cl == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cl - 1
	aU = 0
Z:
	if aU == 0 {
		goto aa
	}
	cc = aU
D:
	hv = m.G1
	*(*int32)(unsafe.Add(a, uint32(hv+40))) = cc
ab:
	eU = 8530192
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+40)))
	m.StepsLeft = b - 1
	eV = Fn927(m, hK)
	a = m.M
	b = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, _consts[287]))
	if hL < 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	hM = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	eW = hM
ad:
	hN = *(*int32)(unsafe.Add(a, _consts[288]))
	hO = *(*int32)(unsafe.Add(a, _consts[289]))
	hP = int32(*(*uint8)(unsafe.Add(a, _consts[290])))
	if hP == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	hQ = Fn1018(m, eU)
	a = m.M
	b = m.StepsLeft
	cf = 25925896
	m.StepsLeft = b - 1
	hR = Fn985(m, eU, hQ, 1, cf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, cf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, cf)
	a = m.M
	b = m.StepsLeft
ae:
	m.StepsLeft = b - 1
	hS = Fn1018(m, eV)
	a = m.M
	b = m.StepsLeft
	eX = 25925896
	m.StepsLeft = b - 1
	hT = Fn985(m, eV, hS, 1, eX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, eX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[289])) = hO
	*(*int32)(unsafe.Add(a, _consts[288])) = hN
	if base.B2i32(eW == 0) == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eQ = 8530256
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy+40)))
	m.StepsLeft = b - 1
	eR = Fn927(m, hz)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, _consts[287]))
	if hA < 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	hB = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	eS = hB
ai:
	hC = *(*int32)(unsafe.Add(a, _consts[288]))
	hD = *(*int32)(unsafe.Add(a, _consts[289]))
	hE = int32(*(*uint8)(unsafe.Add(a, _consts[291])))
	if hE == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	hF = Fn1018(m, eQ)
	a = m.M
	b = m.StepsLeft
	ce = 25925896
	m.StepsLeft = b - 1
	hG = Fn985(m, eQ, hF, 1, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ce)
	a = m.M
	b = m.StepsLeft
aj:
	m.StepsLeft = b - 1
	hH = Fn1018(m, eR)
	a = m.M
	b = m.StepsLeft
	eT = 25925896
	m.StepsLeft = b - 1
	hI = Fn985(m, eR, hH, 1, eT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, eT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[289])) = hD
	*(*int32)(unsafe.Add(a, _consts[288])) = hC
	if base.B2i32(eS == 0) == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hx = m.G1
	*(*int32)(unsafe.Add(a, uint32(hx+40))) = eP
	goto h
j:
	hw = m.G1
	*(*int32)(unsafe.Add(a, uint32(hw+40))) = cd
	goto ab
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = f + 4472
	m.StepsLeft = b - 1
	cU = Fn1044(m, ah)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto am
	}
	eP = cU
	goto E
an:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = aT
	goto Z
f:
	aQ = n + 4
ao:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aQ))), base.Ui32(aR), base.Ui32(aO)))
	if aR != e1 {
		goto ao
	}
	aS = 0
	if base.B2i32(ci == aS)|base.B2i32(ch == aS) == aS {
		goto ap
	}
aq:
	U = 0
	if base.B2i32(eZ == U)&base.B2i32(U <= aR) != 0 {
		aT = U
		goto g
	}
	e2 = base.AtomicNotify(m, aQ, int32(0), int32(1))
	aT = U
	goto g
C:
	if ch != 0 {
		goto ar
	}
as:
	cm = ck << 1 & (S << 29) >> 31 & 2147483647
	cn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aN
	if aN == cj+124 {
		aO = cm
		aP = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aN-4))) = cn
	aO = cm
	aP = T
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = n + 16
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(aP)+80)) = 0
	goto aq
aa:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e3 != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cq = Fn1044(m, c+4472)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		eP = cq
		goto E
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3248)))
	if e9 == 0 {
		goto an
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)+3244))
	if fa != 1 {
		goto av
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+2936))
	*(*int64)(unsafe.Add(a, uint32(h)+2936)) = 0
	bc = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	cK = ad & 128
	fq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	cL = ad & 15
	if cL == bc {
		be = bc
		bf = bc
		goto l
	}
	cM = m.G1
	ae = cM + 52
	fr = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	if fr != cN&1073741823 {
		bi = 63
		goto m
	}
	if ad&3 != 1 {
		goto F
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	if cO == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295]))) = cO - 1
	bj = 0
aw:
	if bj != 0 {
		cd = bj
		goto j
	}
	if cJ == 0 {
		goto k
	}
	cS = cJ
ax:
	l = cS
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cT != 0 {
		goto az
	}
aA:
	if ag == 0 {
		goto aB
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = fy
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	fz = *(*int32)(unsafe.Add(a, _consts[296]))
	fA = base.I32_rem_u_s(l, fz)
	if fA != 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, _consts[297]))
	fC = base.I32_rem_u_s(int32(1048576), fB)
	if fC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	l = ag
	goto ay
at:
	aV = 0
	co = z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+aV)))
	e6 = *(*int32)(unsafe.Add(a, _consts[298]))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+324))
	m.StepsLeft = b - 1
	m.T0[e7].(func(*base.Module, int32))(m, e5)
	a = m.M
	b = m.StepsLeft
	cp = co + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cp) < uint32(e8) {
		aV = aV + 4
		co = cp
		goto aC
	}
	goto au
av:
	fb = *(*int32)(unsafe.Add(a, uint32(h)+2940))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+2944))
	if uint32(fb) <= uint32(fc) {
		goto aD
	}
	Y = z
aE:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+2936))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+2936)) = Z
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cz != 0 {
		goto aF
	}
aG:
	if Z != 0 {
		goto aH
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(h)+2940))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(h)+2940)) = fi - cA
	fj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+2276)), base.Ui32(cA)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	if Y != 0 {
		goto aJ
	}
aK:
	fk = *(*int32)(unsafe.Add(a, uint32(h)+2940))
	fl = *(*int32)(unsafe.Add(a, uint32(h)+2944))
	if uint32(fl) < uint32(fk) {
		Y = p
		goto aE
	}
	a4 = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	cB = aa & 128
	fm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	cC = aa & 15
	if cC == a4 {
		a6 = a4
		a7 = a4
		goto n
	}
	cD = m.G1
	ab = cD + 52
	fn = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	if fn != cE&1073741823 {
		ba = 63
		goto o
	}
	if aa&3 != 1 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	if cF == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295]))) = cF - 1
	bb = 0
aL:
	if bb == 0 {
		cS = p
		goto ax
	}
	cd = bb
	goto j
aD:
	aW = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	cr = V & 128
	fd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	cs = V & 15
	if cs == aW {
		aY = aW
		aZ = aW
		goto p
	}
	ct = m.G1
	W = ct + 52
	fe = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	if fe != cu&1073741823 {
		a2 = 63
		goto q
	}
	if V&3 != 1 {
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	if cv == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295]))) = cv - 1
	a3 = 0
aM:
	if a3 == 0 {
		goto k
	}
	cc = a3
	goto D
q:
	a3 = a2
	goto aM
p:
	cy = c + 4476
aN:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	ff = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cy))), base.Ui32(a0), base.Ui32(aY)))
	if a0 != ff {
		goto aN
	}
	a1 = 0
	if base.B2i32(cs == a1)|base.B2i32(cr == a1) == a1 {
		goto aO
	}
aP:
	X = 0
	if base.B2i32(fd == X)&base.B2i32(X <= a0) != 0 {
		a2 = X
		goto q
	}
	fg = base.AtomicNotify(m, cy, int32(0), int32(1))
	a2 = X
	goto q
H:
	if cr != 0 {
		goto aQ
	}
aR:
	cw = cu << 1 & (V << 29) >> 31 & 2147483647
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aX
	if aX == ct+124 {
		aY = cw
		aZ = W
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aX-4))) = cx
	aY = cw
	aZ = W
	goto p
aQ:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = c + 4488
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(aZ)+80)) = 0
	goto aP
aF:
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = Z
	goto aG
aH:
	fh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = fh
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = p
	goto aK
o:
	bb = ba
	goto aL
n:
	cI = c + 4476
aS:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	fo = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cI))), base.Ui32(a8), base.Ui32(a6)))
	if a8 != fo {
		goto aS
	}
	a9 = 0
	if base.B2i32(cC == a9)|base.B2i32(cB == a9) == a9 {
		goto aT
	}
aU:
	ac = 0
	if base.B2i32(fm == ac)&base.B2i32(ac <= a8) != 0 {
		ba = ac
		goto o
	}
	fp = base.AtomicNotify(m, cI, int32(0), int32(1))
	ba = ac
	goto o
G:
	if cB != 0 {
		goto aV
	}
aW:
	cG = cE << 1 & (aa << 29) >> 31 & 2147483647
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a5
	if a5 == cD+124 {
		a6 = cG
		a7 = ab
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a5-4))) = cH
	a6 = cG
	a7 = ab
	goto n
aV:
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = c + 4488
	goto aW
aT:
	*(*int32)(unsafe.Add(a, uint32(a7)+80)) = 0
	goto aU
m:
	bj = bi
	goto aw
l:
	cR = c + 4476
aX:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	fs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cR))), base.Ui32(bg), base.Ui32(be)))
	if bg != fs {
		goto aX
	}
	bh = 0
	if base.B2i32(cL == bh)|base.B2i32(cK == bh) == bh {
		goto aY
	}
aZ:
	af = 0
	if base.B2i32(fq == af)&base.B2i32(af <= bg) != 0 {
		bi = af
		goto m
	}
	ft = base.AtomicNotify(m, cR, int32(0), int32(1))
	bi = af
	goto m
F:
	if cK != 0 {
		goto a0
	}
a1:
	cP = cN << 1 & (ad << 29) >> 31 & 2147483647
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bd
	if bd == cM+124 {
		be = cP
		bf = ae
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bd-4))) = cQ
	be = cP
	bf = ae
	goto l
a0:
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = c + 4488
	goto a1
aY:
	*(*int32)(unsafe.Add(a, uint32(bf)+80)) = 0
	goto aZ
az:
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = ag
	goto aA
aB:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	fu = *(*int32)(unsafe.Add(a, _consts[296]))
	fv = base.I32_rem_u_s(l, fu)
	if fv != 0 {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, _consts[297]))
	fx = base.I32_rem_u_s(int32(1048576), fw)
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto k
r:
	bX = 0
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	eA = aG & 128
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	eB = aG & 15
	if eB == bX {
		bZ = bX
		b0 = bX
		goto s
	}
	eC = m.G1
	aH = eC + 52
	hb = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	if hb != eD&1073741823 {
		b4 = 63
		goto t
	}
	if aG&3 != 1 {
		goto I
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	if eE == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295]))) = eE - 1
	b5 = 0
a2:
	if b5 == 0 {
		goto a3
	}
	cc = b5
	goto D
u:
	if aF == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto r
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+2936))
	if bV == 0 {
		goto J
	}
	k = bV
	ek = bV
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if k == ek {
		goto a6
	}
a7:
	el = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if el != 0 {
		goto a8
	}
a9:
	if L == 0 {
		goto ba
	}
	gU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = gU
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(o)+2940))
	*(*int32)(unsafe.Add(a, uint32(o)+2940)) = gV - 1
	gW = *(*int32)(unsafe.Add(a, _consts[296]))
	gX = base.I32_rem_u_s(k, gW)
	if gX != 0 {
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, _consts[297]))
	gZ = base.I32_rem_u_s(int32(1048576), gY)
	if gZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+2936))
	k = L
	ek = g0
	goto a5
bb:
	gO = m.G1
	*(*int32)(unsafe.Add(a, uint32(gO+40))) = dE
	goto h
bc:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ai)+3188)), base.Ui32(int32(1))))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	if cV != 0 {
		goto bd
	}
be:
	fS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ai)+3188)), base.Ui32(int32(1))))
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[301])))
	if fT == 0 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+56))))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dh
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4
	di = *(*int32)(unsafe.Add(a, uint32(i)+2936))
	if di == dh {
		goto K
	}
	s = i + 2936
	A = di
	B = 0
	aq = 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if fV != 252 {
		D = B
		bA = aq
		goto L
	}
	fW = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if fW == 0 {
		D = B
		bA = aq
		goto L
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fX == B {
		goto bg
	}
	bz = aq
	dq = B
bh:
	*(*int32)(unsafe.Add(a, uint32(dq<<2+bz))) = A
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dr
	D = dr
	bA = bz
L:
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ds != 0 {
		A = ds
		B = D
		aq = bA
		goto bf
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D == 0 {
		bO = bB
		goto bi
	}
	if fU != 0 {
		goto v
	}
	bC = bB
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	dt = s
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(dt)))
	if e != as {
		goto bl
	}
bm:
	if as == 0 {
		goto w
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f2 != 252 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f3 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == f4 {
		goto bn
	}
bo:
	du = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if du != 0 {
		goto bp
	}
bq:
	if at != 0 {
		goto br
	}
bs:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+2940))
	*(*int32)(unsafe.Add(a, uint32(i)+2940)) = f6 - 1
	bD = 0
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	dv = au & 128
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	dw = au & 15
	if dw == bD {
		bF = bD
		bG = bD
		goto x
	}
	dx = m.G1
	av = dx + 52
	f8 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	if f8 != dy&1073741823 {
		bJ = 63
		goto y
	}
	if au&3 != 1 {
		goto M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	if dz == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295]))) = dz - 1
	bK = 0
bt:
	if bK != 0 {
		cd = bK
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, _consts[297]))
	gb = base.I32_rem_u_s(e+16384, dD)
	if gb != 0 {
		goto i
	}
	gc = base.I32_rem_u_s(int32(1032192), dD)
	if gc != 0 {
		goto bc
	}
	cg = -1
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[302]))) = cg
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[303]))) = cg
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[304]))) = cg
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[305]))) = 1152921504606846975
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[306]))) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[307]))) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[308]))) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[309]))) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 252
	m.StepsLeft = b - 1
	dE = Fn1044(m, ah)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto bb
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bL
	if bL != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(i)+2936)) = e
	gd = *(*int32)(unsafe.Add(a, uint32(i)+2940))
	*(*int32)(unsafe.Add(a, uint32(i)+2940)) = gd + 1
w:
	dF = bC + 4
	if dF != bB+D<<2 {
		bC = dF
		goto bj
	}
v:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = gy
bi:
	if bO == 4 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
K:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+56))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	gA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(int32(1))))
	dW = *(*int32)(unsafe.Add(a, uint32(H)+944))
	if dW != 0 {
		goto bw
	}
bx:
	gH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(int32(1))))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d9 == 0 {
		aF = aB
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, _consts[297]))
	bU = aB
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bU)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+28)))
	if gI != 0 {
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if base.B2i32(gJ == 0)|gz != 0 {
		goto c
	}
	eb = J + 16192
	K = 1
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = 1
	aC = K - ec
	ed = ec << (uint(aC&30) % 32)
	ee = int32(uint32(aC)>>5) << 2
	ef = *(*int32)(unsafe.Add(a, uint32(J+16224+ee)))
	if ed&ef == 0 {
		goto bA
	}
bB:
	eg = int32(1) << (uint(K) % 32)
	if eg&ef != 0 {
		goto N
	}
	gL = *(*int32)(unsafe.Add(a, uint32(eb+int32(uint32(aC)>>3)&536870908)))
	if gL&eg == 0 {
		goto N
	}
	eh = K
bC:
	gM = base.I32_rem_u_s(J+16384+eh<<12, ea)
	if gM != 0 {
		goto i
	}
	gN = base.I32_rem_u_s(int32(4096), ea)
	if gN == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cW = *(*int32)(unsafe.Add(a, uint32(ai)+108))
	bk = cW
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = *(*int32)(unsafe.Add(a, uint32(bl)+944))
	if q == 0 {
		goto z
	}
	bm = q
	cX = 1
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if uint32(cX) <= uint32(cY) {
		goto bF
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+948))
	fE = m.G0
	v = fE - 16
	m.G0 = v
	if 2 <= uint32(bn) {
		goto bG
	}
	ao = q
bH:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(bl)+944)) = ao
	if ao == 0 {
		goto z
	}
	bu = 0
	bv = ao
	de = bu
	ap = bv
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = de
	df = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if df != 0 {
		bu = ap
		bv = df
		de = bu
		ap = bv
		goto bI
	}
z:
	dg = bk + 4
	if dg != cW+cV<<2 {
		bk = dg
		goto bD
	}
	goto be
bF:
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if cZ != 0 {
		bm = cZ
		cX = cY
		goto bE
	}
	goto z
bG:
	c0 = 1
	aj = int32(uint32(bn) >> (uint(c0) % 32))
	bo = aj - c0
	if bo == 0 {
		ak = q
		goto O
	}
	c1 = 7
	c2 = bo & c1
	if uint32(c1) <= uint32(aj-2) {
		goto bJ
	}
	c6 = q
bK:
	c7 = c6
	c8 = c2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	da = c8 - 1
	if da != 0 {
		c7 = c9
		c8 = da
		goto bL
	}
	ak = c9
O:
	fM = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bq
	m.StepsLeft = b - 1
	br = Fn3493(m, q, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn3493(m, fM, bn-aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bq
	if br|al == bq {
		goto P
	}
	if br == 0 {
		goto bM
	}
	db = base.B2i32(al != 0)
	r = br
	w = al
	am = v + 12
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db&1 == 0 {
		goto bO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(fN) <= uint32(fO) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	fQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bs = r
	an = fQ
	bt = w + 12
bQ:
	if bs != 0 {
		db = base.B2i32(an != 0)
		r = bs
		w = an
		am = bt
		goto bN
	}
	dc = an
	dd = bt
bR:
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc
P:
	fR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = fR
	goto bH
bJ:
	c3 = q
	c4 = bo & -8
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	c5 = c4 - 8
	if c5 != 0 {
		c3 = bp
		c4 = c5
		goto bS
	}
	if c2 == 0 {
		ak = bp
		goto O
	}
	c6 = bp
	goto bK
bM:
	dc = al
	dd = v + 12
	goto bR
bO:
	*(*int32)(unsafe.Add(a, uint32(am))) = r
	goto P
bP:
	*(*int32)(unsafe.Add(a, uint32(am))) = r
	fP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = fP
	an = w
	bt = r + 12
	goto bQ
bT:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if bM != 0 {
		goto bU
	}
bV:
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[301])))
	if gr != 1 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	gs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ax)+4020)), base.Ui32(int32(1))))
	dI = *(*int32)(unsafe.Add(a, uint32(ax)+944))
	if dI != 0 {
		goto bW
	}
bX:
	gx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ax)+4020)), base.Ui32(int32(1))))
	goto v
bg:
	dj = 4
	t = d + dj
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if dk != dj {
		goto bY
	}
	m.StepsLeft = b - 1
	bw = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto bZ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = fY << 2
	if dl != 0 {
		goto b0
	}
b1:
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	C = dm
d:
	if C == 0 {
		goto bT
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = fZ
	dq = f0
	goto bh
Q:
	m.StepsLeft = b - 1
	dp = Fn1064(m, dk, by<<2)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	C = 1
	goto d
b3:
	bx = 1
	dn = 3
	do = ar << (uint(dn) % 32)
	by = ar<<(uint(bx)%32) | base.B2i32(uint32(dn) < uint32(bx<<(uint(0-base.I32_clz(do-bx))%32)-do))
	goto Q
bY:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ar == 0 {
		by = 1
		goto Q
	}
	if uint32(ar) <= 268435455 {
		goto b3
	}
	C = 0
	goto d
bZ:
	C = 0
	goto d
b0:
	base.MemoryCopy(m, bw, int32(4), dl)
	goto b1
b2:
	C = 0
	goto d
bl:
	if as != 0 {
		dt = as + 12
		goto bk
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = at
	goto bq
br:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = f5
	goto bs
y:
	bK = bJ
	goto bt
x:
	dC = f + 4476
b4:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	f9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dC))), base.Ui32(bH), base.Ui32(bF)))
	if bH != f9 {
		goto b4
	}
	bI = 0
	if base.B2i32(dw == bI)|base.B2i32(dv == bI) == bI {
		goto b5
	}
b6:
	aw = 0
	if base.B2i32(f7 == aw)&base.B2i32(aw <= bH) != 0 {
		bJ = aw
		goto y
	}
	ga = base.AtomicNotify(m, dC, int32(0), int32(1))
	bJ = aw
	goto y
M:
	if dv != 0 {
		goto b7
	}
b8:
	dA = dy << 1 & (au << 29) >> 31 & 2147483647
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bE
	if bE == dx+124 {
		bF = dA
		bG = av
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bE-4))) = dB
	bF = dA
	bG = av
	goto x
b7:
	*(*int32)(unsafe.Add(a, uint32(av)+80)) = f + 4488
	goto b8
b5:
	*(*int32)(unsafe.Add(a, uint32(bG)+80)) = 0
	goto b6
bu:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e
	goto bv
bU:
	j = bM
	dG = bM
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if j == dG {
		goto ca
	}
cb:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if dH != 0 {
		goto cc
	}
cd:
	if E != 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(i)+2940))
	*(*int32)(unsafe.Add(a, uint32(i)+2940)) = gl - 1
	if j == 0 {
		goto R
	}
	gm = *(*int32)(unsafe.Add(a, _consts[296]))
	gn = base.I32_rem_u_s(j, gm)
	if gn != 0 {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, _consts[297]))
	gq = base.I32_rem_u_s(int32(1048576), gp)
	if gq != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto bV
ca:
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = E
	goto cd
ce:
	ge = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ge
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(i)+2940))
	*(*int32)(unsafe.Add(a, uint32(i)+2940)) = gf - 1
	gg = *(*int32)(unsafe.Add(a, _consts[296]))
	gh = base.I32_rem_u_s(j, gg)
	if gh != 0 {
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, _consts[297]))
	gj = base.I32_rem_u_s(int32(1048576), gi)
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	gk = *(*int32)(unsafe.Add(a, uint32(s)))
	j = E
	dG = gk
	goto b9
cf:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8609941
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8610234
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+940))
	dK = *(*int32)(unsafe.Add(a, _consts[297]))
	bN = dJ
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bN)))
	dL = *(*int32)(unsafe.Add(a, uint32(gt)+944))
	if dL == 0 {
		goto S
	}
	F = dL
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = F + 16192
	G = 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 1
	ay = G - dN
	dO = dN << (uint(ay&30) % 32)
	dP = int32(uint32(ay)>>5) << 2
	dQ = *(*int32)(unsafe.Add(a, uint32(F+16224+dP)))
	if dO&dQ == 0 {
		goto cj
	}
ck:
	dR = int32(1) << (uint(G) % 32)
	if dR&dQ != 0 {
		goto T
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dM+int32(uint32(ay)>>3)&536870908)))
	if gv&dR == 0 {
		goto T
	}
	dT = G
cl:
	if dK == 0 {
		goto cm
	}
	gw = base.I32_rem_u_s(F+16384+dT<<12, dK)
	if gw == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	goto bX
S:
	dV = bN + 4
	if dV != dJ+dI<<2 {
		bN = dV
		goto cg
	}
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	goto co
U:
	dU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dU == 0 {
		goto S
	}
	F = dU
	goto ch
cj:
	gu = *(*int32)(unsafe.Add(a, uint32(dM+dP)))
	if gu&dO != 0 {
		dT = ay
		goto cl
	}
	goto ck
T:
	dS = G + 2
	if dS != 253 {
		G = dS
		goto ci
	}
	goto U
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(H)+940))
	bP = dX
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bP)))
	dY = *(*int32)(unsafe.Add(a, uint32(gB)+944))
	if dY != 0 {
		goto cq
	}
cr:
	d8 = bP + 4
	if d8 != dX+dW<<2 {
		bP = d8
		goto cp
	}
	goto bx
cq:
	az = dY
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if gC != 0 {
		goto ct
	}
cu:
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if d7 != 0 {
		az = d7
		goto cs
	}
	goto cr
ct:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dZ == gD {
		goto cv
	}
	bT = dZ
cw:
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(gG+bT<<2))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT + 1
	goto cu
cv:
	d0 = 4
	u = d + d0
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if d1 != d0 {
		goto cx
	}
	m.StepsLeft = b - 1
	bQ = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto cy
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = gE << 2
	if d2 != 0 {
		goto cz
	}
cA:
	d3 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	I = d3
e:
	if I == 0 {
		goto a4
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = gF
	goto cw
V:
	m.StepsLeft = b - 1
	d6 = Fn1064(m, d1, bS<<2)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(u))) = d6
	I = 1
	goto e
cC:
	bR = 1
	d4 = 3
	d5 = aA << (uint(d4) % 32)
	bS = aA<<(uint(bR)%32) | base.B2i32(uint32(d4) < uint32(bR<<(uint(0-base.I32_clz(d5-bR))%32)-d5))
	goto V
cx:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aA == 0 {
		bS = 1
		goto V
	}
	if uint32(aA) <= 268435455 {
		goto cC
	}
	I = 0
	goto e
cy:
	I = 0
	goto e
cz:
	base.MemoryCopy(m, bQ, int32(4), d2)
	goto cA
cB:
	I = 0
	goto e
cD:
	aF = aB
	goto u
c:
	ej = bU + 4
	if ej != aB+d9<<2 {
		bU = ej
		goto by
	}
	goto cD
N:
	ei = K + 2
	if ei != 253 {
		K = ei
		goto bz
	}
	goto c
bA:
	gK = *(*int32)(unsafe.Add(a, uint32(eb+ee)))
	if gK&ed != 0 {
		eh = aC
		goto bC
	}
	goto bB
J:
	g1 = int32(*(*uint8)(unsafe.Add(a, _consts[301])))
	if g1 == 1 {
		goto cE
	}
cF:
	g8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(int32(1))))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = g9
	goto u
a6:
	*(*int32)(unsafe.Add(a, uint32(o)+2936)) = L
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = L
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(o)+2940))
	*(*int32)(unsafe.Add(a, uint32(o)+2940)) = gP - 1
	gQ = *(*int32)(unsafe.Add(a, _consts[296]))
	gR = base.I32_rem_u_s(k, gQ)
	if gR != 0 {
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, _consts[297]))
	gT = base.I32_rem_u_s(int32(1048576), gS)
	if gT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto J
cE:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	g2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aD)+4020)), base.Ui32(int32(1))))
	em = *(*int32)(unsafe.Add(a, uint32(aD)+944))
	if em != 0 {
		goto cG
	}
cH:
	g7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aD)+4020)), base.Ui32(int32(1))))
	goto cF
cG:
	en = *(*int32)(unsafe.Add(a, uint32(aD)+940))
	eo = *(*int32)(unsafe.Add(a, _consts[297]))
	bW = en
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	ep = *(*int32)(unsafe.Add(a, uint32(g3)+944))
	if ep == 0 {
		goto W
	}
	N = ep
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = N + 16192
	O = 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 1
	aE = O - er
	es = er << (uint(aE&30) % 32)
	et = int32(uint32(aE)>>5) << 2
	eu = *(*int32)(unsafe.Add(a, uint32(N+16224+et)))
	if es&eu == 0 {
		goto cL
	}
cM:
	ev = int32(1) << (uint(O) % 32)
	if ev&eu != 0 {
		goto X
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(eq+int32(uint32(aE)>>3)&536870908)))
	if g5&ev == 0 {
		goto X
	}
	ex = O
cN:
	if eo == 0 {
		goto cO
	}
	g6 = base.I32_rem_u_s(N+16384+ex<<12, eo)
	if g6 == 0 {
		goto Y
	}
	goto i
W:
	ez = bW + 4
	if ez != en+em<<2 {
		bW = ez
		goto cI
	}
	goto cH
cP:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8609515
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	goto cP
Y:
	ey = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ey == 0 {
		goto W
	}
	N = ey
	goto cJ
cL:
	g4 = *(*int32)(unsafe.Add(a, uint32(eq+et)))
	if g4&es != 0 {
		ex = aE
		goto cN
	}
	goto cM
X:
	ew = O + 2
	if ew != 253 {
		O = ew
		goto cK
	}
	goto Y
cQ:
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(hu+40))) = eH
	goto h
t:
	b5 = b4
	goto a2
s:
	b1 = ah + 4
cR:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	hc = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b1))), base.Ui32(b2), base.Ui32(bZ)))
	if b2 != hc {
		goto cR
	}
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(eA == b3) == b3 {
		goto cS
	}
cT:
	aI = 0
	if base.B2i32(ha == aI)&base.B2i32(aI <= b2) != 0 {
		b4 = aI
		goto t
	}
	hd = base.AtomicNotify(m, b1, int32(0), int32(1))
	b4 = aI
	goto t
I:
	if eA != 0 {
		goto cU
	}
cV:
	eF = eD << 1 & (aG << 29) >> 31 & 2147483647
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bY
	if bY == eC+124 {
		bZ = eF
		b0 = aH
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bY-4))) = eG
	bZ = eF
	b0 = aH
	goto s
cU:
	*(*int32)(unsafe.Add(a, uint32(aH)+80)) = ah + 16
	goto cV
cS:
	*(*int32)(unsafe.Add(a, uint32(b0)+80)) = 0
	goto cT
a3:
	he = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	eH = Fn1044(m, he)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		goto cQ
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3292)))
	if hf != 1 {
		goto A
	}
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+3292)) = uint8(hg)
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+3196))))
	if hh != 99 {
		goto A
	}
	hi = 15
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+3196)), uint32(hi))
	hj = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = *(*int32)(unsafe.Add(a, uint32(hj)+68))
	hk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b6)+1260)), base.Ui32(int32(2))))
	hl = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b6)+1276)), uint32(hl))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	eI = b7 + 24168
	m.StepsLeft = b - 1
	eJ = Fn1044(m, eI)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto cW
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(hs+40))) = eJ
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[283])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return
cX:
	ht = m.G1
	*(*int32)(unsafe.Add(a, uint32(ht+40))) = eO
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[283])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	x = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[310])))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[311]))))
	if x != 0 {
		goto cY
	}
	eK = 0
cZ:
	b8 = eK << 2
	b9 = x + b8
	aJ = b9 + b8
	if x == 0 {
		goto c0
	}
	hn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1 < uint32(hn) {
		aK = x
		Q = b9
		goto B
	}
	y = x + 4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = y + b8
	if uint32(aJ) <= uint32(ca) {
		aK = y
		Q = ca
		goto B
	}
	ho = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ho) < 2 {
		y = y + 4
		goto c1
	}
	aK = y
	Q = ca
B:
	if Q != aJ {
		goto c2
	}
c3:
	m.StepsLeft = b - 1
	eO = Fn1046(m, eI)
	a = m.M
	b = m.StepsLeft
	if eO != 0 {
		goto cX
	}
	goto A
cY:
	eK = int32(1) << (uint(32-hm) % 32)
	goto cZ
c0:
	aK = 0
	Q = b9
	goto B
c2:
	eL = aK
	cb = Q
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cb)))
	hq = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hp)+28)), uint32(hq))
	eM = 4
	R = cb + eM
	aL = eL + eM
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aJ) <= uint32(R) {
		goto c6
	}
	eN = 4
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(hr) < 2 {
		R = R + eN
		aL = aL + eN
		goto c5
	}
c6:
	if R != aJ {
		eL = aL
		cb = R
		goto c4
	}
	goto c3
ah:
	eS = 0
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto al
ac:
	eW = 0
	goto ad
af:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ag
}
func Fn4365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, l, f, c, d, n, g, h, i, j, o, p, q, r, k, a int32
	e = l1
	l = m.G0
	f = 16
	c = l - f
	m.G0 = c
	*(*uint16)(unsafe.Add(b, uint32(c)+8)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = int32(uint32(e) >> (uint(f) % 32))
	d = c + 8
	n = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch n {
	case 0:
		k = 8515613
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 13:
		goto o
	case 14:
		goto p
	case 15:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	default:
	case 24:
		goto x
	case 25:
		goto y
	case 26:
		goto z
	case 27, 28:
		goto A
	case 31:
		goto B
	case 32:
		goto C
	case 33:
		goto D
	case 34:
		goto E
	case 35:
		goto F
	case 36:
		goto G
	case 37:
		goto H
	case 38:
		goto I
	case 40:
		goto J
	case 41:
		goto K
	case 42:
		goto L
	case 43:
		goto M
	case 44:
		goto N
	case 45:
		goto O
	case 46:
		goto P
	case 47:
		goto Q
	case 48:
		goto R
	case 49:
		goto S
	case 50:
		goto T
	case 51:
		goto U
	case 52:
		goto V
	case 53:
		goto W
	case 54:
		goto X
	case 55:
		goto Y
	case 56:
		goto Z
	case 57:
		goto aa
	case 58:
		goto ab
	case 59:
		goto ac
	case 60:
		goto ad
	case 61:
		goto ae
	case 62:
		goto af
	case 63:
		goto ag
	case 64:
		goto ah
	case 65:
		goto ai
	case 66:
		goto aj
	case 67:
		goto ak
	case 68:
		goto al
	case 69:
		goto am
	case 70:
		goto an
	case 71:
		goto ao
	case 72:
		goto ap
	case 73:
		goto aq
	case 74:
		goto ar
	case 75:
		goto as
	case 76:
		goto at
	case 77:
		goto au
	case 78:
		goto av
	case 79:
		goto aw
	case 80:
		goto ax
	case 81:
		goto ay
	case 82:
		goto az
	case 83:
		goto aA
	case 84:
		goto aB
	case 85:
		goto aC
	case 86:
		goto aD
	case 87:
		goto aE
	case 88:
		goto aF
	case 89:
		goto aG
	case 90:
		goto aH
	case 91:
		goto aI
	case 92:
		goto aJ
	case 93:
		goto aK
	case 94:
		goto aL
	case 95:
		goto aM
	case 96:
		goto aN
	case 97:
		goto aO
	case 98:
		goto aP
	case 99:
		goto aQ
	case 100:
		goto aR
	case 101:
		goto aS
	case 102:
		goto aT
	case 103:
		goto aU
	case 104:
		goto aV
	case 105:
		goto aW
	case 106:
		goto aX
	case 107:
		goto aY
	case 108:
		goto aZ
	case 109:
		goto a0
	case 110:
		goto a1
	case 111:
		goto a2
	case 112:
		goto a3
	case 113:
		goto a4
	case 114:
		goto a5
	case 115:
		goto a6
	case 116:
		goto a7
	case 117:
		goto a8
	case 118:
		goto a9
	case 119:
		goto ba
	case 120:
		goto bb
	case 121:
		goto bc
	case 122:
		goto bd
	case 123:
		goto be
	case 124:
		goto bf
	case 125:
		goto bg
	case 126:
		goto bh
	case 127:
		goto bi
	case 128:
		goto bj
	case 129:
		goto bk
	case 130:
		goto bl
	case 131:
		goto bm
	case 132:
		goto bn
	case 133:
		goto bo
	case 134:
		goto bp
	case 135:
		goto bq
	case 136:
		goto br
	case 137:
		goto bs
	case 138:
		goto bt
	case 139:
		goto bu
	case 140:
		goto bv
	case 141:
		goto bw
	case 142:
		goto bx
	case 143:
		goto by
	case 144:
		goto bz
	case 145:
		goto bA
	case 146:
		goto bB
	case 147:
		goto bC
	case 148:
		goto bD
	case 149:
		goto bE
	case 150:
		goto bF
	case 151:
		goto bG
	case 152:
		goto bH
	case 153:
		goto bI
	case 154:
		goto bJ
	case 155:
		goto bK
	case 156:
		goto bL
	case 157:
		goto bM
	case 158:
		goto bN
	case 159:
		goto bO
	case 160:
		goto bP
	case 161:
		goto bQ
	case 162:
		goto bR
	case 163:
		goto bS
	case 164:
		goto bT
	case 165:
		goto bU
	case 166:
		goto bV
	case 167:
		goto bW
	case 168:
		goto bX
	case 169:
		goto bY
	case 170:
		goto bZ
	case 171:
		goto b0
	case 172:
		goto b1
	case 173:
		goto b2
	case 174:
		goto b3
	case 175:
		goto b4
	case 176:
		goto b5
	case 177:
		goto b6
	case 178:
		goto b7
	case 179:
		goto b8
	case 180:
		goto b9
	case 181:
		goto ca
	case 182:
		goto cb
	case 183:
		goto cc
	case 184:
		goto cd
	case 185:
		goto ce
	case 186:
		goto cf
	case 187:
		goto cg
	case 188:
		goto ch
	case 189:
		goto ci
	case 190:
		goto cj
	case 191:
		goto ck
	case 192:
		goto cl
	case 193:
		goto cm
	case 194:
		goto cn
	case 195:
		goto co
	case 196:
		goto cp
	case 208:
		goto cq
	case 209:
		goto cr
	case 210:
		goto cs
	case 211:
		goto ct
	case 212:
		goto cu
	case 213:
		goto cv
	case 214:
		goto cw
	case 251:
		goto cx
	case 252:
		goto cy
	case 253:
		goto cz
	case 254:
		goto cA
	}
	a = 8469386
a:
	m.G0 = c + 16
	return a
b:
	a = k
	goto a
cB:
	r = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[315])))
	k = r
	goto b
cC:
	q = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[314])))
	a = q
	goto a
cD:
	p = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[313])))
	a = p
	goto a
cE:
	o = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[312])))
	a = o
	goto a
cA:
	j = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(j) < 79 {
		goto cB
	}
	a = 8469386
	goto a
cz:
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(i) < 276 {
		goto cC
	}
	a = 8469386
	goto a
cy:
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(h) < 19 {
		goto cD
	}
	a = 8469386
	goto a
cx:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(g) < 31 {
		goto cE
	}
	a = 8469386
	goto a
cw:
	a = 8479728
	goto a
ct:
	a = 8465393
	goto a
cv:
	a = 8479743
	goto a
cu:
	a = 8479712
	goto a
cs:
	a = 8533523
	goto a
cr:
	a = 8479700
	goto a
cq:
	a = 8479754
	goto a
cp:
	a = 8451299
	goto a
co:
	a = 8450755
	goto a
cn:
	a = 8450539
	goto a
cm:
	a = 8450770
	goto a
cl:
	a = 8450553
	goto a
ck:
	a = 8575850
	goto a
cj:
	a = 8577928
	goto a
ci:
	a = 8575883
	goto a
ch:
	a = 8577948
	goto a
cg:
	a = 8577968
	goto a
cf:
	a = 8405951
	goto a
ce:
	a = 8451050
	goto a
cd:
	a = 8406075
	goto a
cc:
	a = 8451174
	goto a
cb:
	a = 8575903
	goto a
ca:
	a = 8405969
	goto a
b9:
	a = 8451068
	goto a
b8:
	a = 8406093
	goto a
b7:
	a = 8451192
	goto a
b6:
	a = 8406027
	goto a
b5:
	a = 8451126
	goto a
b4:
	a = 8406168
	goto a
b3:
	a = 8451267
	goto a
b2:
	a = 8406111
	goto a
b1:
	a = 8451210
	goto a
b0:
	a = 8406043
	goto a
bZ:
	a = 8451142
	goto a
bY:
	a = 8406184
	goto a
bX:
	a = 8451283
	goto a
bW:
	a = 8575870
	goto a
bV:
	a = 8476586
	goto a
bU:
	a = 8401428
	goto a
bT:
	a = 8476246
	goto a
bS:
	a = 8403131
	goto a
bR:
	a = 8478752
	goto a
bQ:
	a = 8535261
	goto a
bP:
	a = 8531838
	goto a
bO:
	a = 8408647
	goto a
bN:
	a = 8408401
	goto a
bM:
	a = 8533464
	goto a
bL:
	a = 8456227
	goto a
bK:
	a = 8481542
	goto a
bJ:
	a = 8496617
	goto a
bI:
	a = 8449487
	goto a
bH:
	a = 8476599
	goto a
bG:
	a = 8401446
	goto a
bF:
	a = 8476264
	goto a
bE:
	a = 8403149
	goto a
bD:
	a = 8478788
	goto a
bC:
	a = 8535297
	goto a
bB:
	a = 8531874
	goto a
bA:
	a = 8408667
	goto a
bz:
	a = 8408427
	goto a
by:
	a = 8533486
	goto a
bx:
	a = 8456249
	goto a
bw:
	a = 8481562
	goto a
bv:
	a = 8496645
	goto a
bu:
	a = 8449515
	goto a
bt:
	a = 8452802
	goto a
bs:
	a = 8478975
	goto a
br:
	a = 8404392
	goto a
bq:
	a = 8450063
	goto a
bp:
	a = 8481645
	goto a
bo:
	a = 8453217
	goto a
bn:
	a = 8456570
	goto a
bm:
	a = 8523647
	goto a
bl:
	a = 8404486
	goto a
bk:
	a = 8450131
	goto a
bj:
	a = 8403914
	goto a
bi:
	a = 8449740
	goto a
bh:
	a = 8478744
	goto a
bg:
	a = 8535253
	goto a
bf:
	a = 8531830
	goto a
be:
	a = 8414221
	goto a
bd:
	a = 8394255
	goto a
bc:
	a = 8394304
	goto a
bb:
	a = 8452811
	goto a
ba:
	a = 8478984
	goto a
a9:
	a = 8404414
	goto a
a8:
	a = 8450085
	goto a
a7:
	a = 8481663
	goto a
a6:
	a = 8453225
	goto a
a5:
	a = 8456577
	goto a
a4:
	a = 8523655
	goto a
a3:
	a = 8404496
	goto a
a2:
	a = 8450141
	goto a
a1:
	a = 8403924
	goto a
a0:
	a = 8449750
	goto a
aZ:
	a = 8478780
	goto a
aY:
	a = 8535289
	goto a
aX:
	a = 8531866
	goto a
aW:
	a = 8414232
	goto a
aV:
	a = 8394263
	goto a
aU:
	a = 8394312
	goto a
aT:
	a = 8517775
	goto a
aS:
	a = 8515884
	goto a
aR:
	a = 8423126
	goto a
aQ:
	a = 8421971
	goto a
aP:
	a = 8510364
	goto a
aO:
	a = 8465443
	goto a
aN:
	a = 8517791
	goto a
aM:
	a = 8515900
	goto a
aL:
	a = 8423142
	goto a
aK:
	a = 8421987
	goto a
aJ:
	a = 8510396
	goto a
aI:
	a = 8465475
	goto a
aH:
	a = 8404883
	goto a
aG:
	a = 8450288
	goto a
aF:
	a = 8404832
	goto a
aE:
	a = 8450226
	goto a
aD:
	a = 8404018
	goto a
aC:
	a = 8449855
	goto a
aB:
	a = 8403967
	goto a
aA:
	a = 8449793
	goto a
az:
	a = 8510357
	goto a
ay:
	a = 8465436
	goto a
ax:
	a = 8394275
	goto a
aw:
	a = 8404892
	goto a
av:
	a = 8450308
	goto a
au:
	a = 8404841
	goto a
at:
	a = 8450246
	goto a
as:
	a = 8404027
	goto a
ar:
	a = 8449875
	goto a
aq:
	a = 8403976
	goto a
ap:
	a = 8449813
	goto a
ao:
	a = 8510389
	goto a
an:
	a = 8465468
	goto a
am:
	a = 8394283
	goto a
al:
	a = 8407744
	goto a
ak:
	a = 8407764
	goto a
aj:
	a = 8407734
	goto a
ai:
	a = 8407754
	goto a
ah:
	a = 8401961
	goto a
ag:
	a = 8498713
	goto a
af:
	a = 8577984
	goto a
ae:
	a = 8574880
	goto a
ad:
	a = 8573823
	goto a
ac:
	a = 8574892
	goto a
ab:
	a = 8573834
	goto a
aa:
	a = 8505916
	goto a
Z:
	a = 8505936
	goto a
Y:
	a = 8505906
	goto a
X:
	a = 8505926
	goto a
W:
	a = 8406241
	goto a
V:
	a = 8451314
	goto a
U:
	a = 8405686
	goto a
T:
	a = 8450785
	goto a
S:
	a = 8405448
	goto a
R:
	a = 8450567
	goto a
Q:
	a = 8405699
	goto a
P:
	a = 8450798
	goto a
O:
	a = 8405460
	goto a
N:
	a = 8450579
	goto a
M:
	a = 8532163
	goto a
L:
	a = 8532181
	goto a
K:
	a = 8532154
	goto a
J:
	a = 8532172
	goto a
I:
	a = 8424177
	goto a
H:
	a = 8424827
	goto a
G:
	a = 8424137
	goto a
F:
	a = 8424787
	goto a
E:
	a = 8517897
	goto a
D:
	a = 8424127
	goto a
C:
	a = 8424777
	goto a
B:
	a = 8514632
	goto a
A:
	a = 8425510
	goto a
z:
	a = 8466284
	goto a
y:
	a = 8481159
	goto a
x:
	a = 8502888
	goto a
w:
	a = 8497894
	goto a
v:
	a = 8497901
	goto a
u:
	a = 8425265
	goto a
t:
	a = 8480420
	goto a
s:
	a = 8425315
	goto a
r:
	a = 8481132
	goto a
q:
	a = 8469615
	goto a
p:
	a = 8514666
	goto a
o:
	a = 8497390
	goto a
n:
	a = 8464435
	goto a
m:
	a = 8523506
	goto a
l:
	a = 8497884
	goto a
k:
	a = 8401869
	goto a
j:
	a = 8401871
	goto a
i:
	a = 8490919
	goto a
h:
	a = 8396079
	goto a
g:
	a = 8504875
	goto a
f:
	a = 8497428
	goto a
e:
	a = 8466592
	goto a
d:
	a = 8485017
	goto a
c:
	a = 8466671
	goto a
}
func Fn4939(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, bH, c, bI, ap, bJ, aq, bK, ar, as, bL, at, bM, R, bN, S int32
	var bO, au, av, aw, C, bP, bQ, l, ax, ay, az, aA, T, n, bR, bS int32
	var bT, bU, bV, bW, U, V, bX, bY, bZ, aB, b0, b1, D, E, F, G int32
	var b2, b3, aC, aD, b4, aE, aF, aG, f, aH, j, H, aI, aJ, aK, b5 int32
	var b6, b7, q, b8, b9, ca, aL, cb, aM, r, cc, cd, aN, aO, o, ce int32
	var aP, cf, aQ, cg, ch, W, aR, aS, p, ci, aT, aU, cj, ck, cl, cm int32
	var aV, cn, co, cp, s, cq, b, cr, e, t, aW, I, u, cs, ct, cu int32
	var cv, aX, cw, aY, v, cx, aZ, w, a0, X, a1, g, a2, a3, J, a4 int32
	var a5, a6, a7, Y, a8, K, a9, Z, ba, bb, bc, L, x, y, aa, ab int32
	var bd, N, ac, be, bf, bg, ad, bh, bi, ae, bj, z, bk, bl, bm, cy int32
	var bn, bo, cz, bp, bq, br, cA, bs, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, af, bt int32
	var dd, de, ag, bu, ah, df, bv, dg, ai, dh, di, dj, dk, dl, k, dm int32
	var aj, ak, bw, dn, do, bx, dp, dq, al, by, dr, bz, ds, dt, du, dv int32
	var dw, dx, dy, am, dz, dA, A, dB int32
	var O, bA, bB, dC, dD, dE, bC, bD, bE, bF, dF, P, B, dG, h, dH int64
	var dI, dJ, dK, dL, an, ao, bG, Q int64
	i = 0
	bH = m.G0
	c = bH - 256
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ap = bI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ap
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aq = base.B2i32(uint32(bJ) <= uint32(ap))
	if aq == i {
		goto l
	}
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ar != 0 {
		goto n
	}
o:
	R = 1
d:
	if aq == 0 {
		goto p
	}
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1304)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+1304)) = uint8(au)
	av = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 135, av, au)
	a = m.M
	d = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(aw < 2)|base.B2i32(aw == 3) == 0 {
		goto r
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(S)+1304)) = uint8(bO)
	A = av
a:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dB - 1
	m.G0 = c + 256
	m.StepsLeft = d
	return A
t:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = O
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bP - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 0
	E = b0 | 2
	F = i
	G = b1
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = b2
	f = D
	aH = l1 + 12
	j = E
	H = F
	aI = G
	aJ = i
	bF = -541165879296
	aK = 128
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if (b8-b9)>>3 < aK+b7 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l0 + 52
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 208
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ca
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aL != 0 {
		goto y
	}
	aM = 0
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != 0 {
		goto A
	}
	aO = 0
B:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	o = l0 + 1212
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+1212))
	if o == ce {
		goto C
	}
	aQ = 0
D:
	cg = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+33)) = uint16(cg)
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+1224))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dF
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1232)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ch)
	if aQ != 0 {
		goto E
	}
F:
	aS = l0 + 1224
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+8)) = uint8(p)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = P
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 80
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0 | aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aU == 2 {
		goto G
	}
	aV = aU
H:
	if aV == 1 {
		goto I
	}
	s = 0
J:
	cq = m.G0
	b = cq - 256
	m.G0 = b
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	B = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	t = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	aW = 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	u = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 220
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 184
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	aX = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0 + 8
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 244
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(aY)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	if j&aX != 0 {
		z = v
		goto c
	}
	if j&1 != 0 {
		goto K
	}
	w = v
L:
	if uint32(f) < uint32(s) {
		goto M
	}
	if f == -1 {
		z = w
		goto c
	}
	K = w
g:
	a9 = f + 1
	Z = 3
	ba = a9 & Z
	bb = f << (uint(Z) % 32)
	bc = 0
	if uint32(Z) <= uint32(f) {
		goto N
	}
	be = K
	bf = bc
O:
	bg = be
	ad = bb - bf<<3 + H - 8
	bh = ba
P:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bi = 8
	ae = bg - bi
	dL = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = dL
	bj = bh - 1
	if bj != 0 {
		bg = ae
		ad = ad - bi
		bh = bj
		goto P
	}
	z = ae
c:
	*(*int32)(unsafe.Add(a, uint32(z-4))) = j
	bk = z - 8
	bl = 3
	*(*int32)(unsafe.Add(a, uint32(bk))) = f<<7 | bl
	bm = j & bl
	if 2 <= uint32(bm) {
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j&-4+32)))
	bn = cy
R:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	if bo == 0 {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bq = bp
	br = bp + 33
T:
	m.StepsLeft = d - 1
	cA = Fn5212(m, l0, b+32, b+12, bk, aI, c+216, br, bq)
	a = m.M
	d = m.StepsLeft
	switch cA - 1 {
	case 0, 2:
		bs = 0
		goto U
	case 1:
		goto V
	default:
	}
	bs = 1
U:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	m.G0 = b + 256
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c9)+136)) = da
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(db)+124)) = dc
	af = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if af == 0 {
		goto h
	}
	bt = 1
	dd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(bt)))
	if dd != bt {
		goto h
	}
	m.StepsLeft = d - 1
	de = Fn7094(m, af)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, de)
	a = m.M
	d = m.StepsLeft
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bu != 0 {
		goto W
	}
	ai = ag
X:
	if c+80 != ai {
		goto Y
	}
Z:
	m.StepsLeft = d - 1
	Fn6919(m, c+48, 0)
	a = m.M
	d = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(dh)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dj)+1228)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+1212))
	aj = k + 1212
	if dm == aj {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+1224)) = dl
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(dn)+1232)) = uint8(do)
	m.StepsLeft = d - 1
	Fn5188(m, c+20)
	a = m.M
	d = m.StepsLeft
	bx = 0
	if bs == bx {
		am = bx
		goto i
	}
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[317])))
	if dp == 0 {
		goto ac
	}
ad:
	an = *(*int64)(unsafe.Add(a, uint32(c)+216))
	ao = an & -4294967296
	dr = base.B2i32(ao == -506806140928)
	if dr&base.B2i32(base.I32_wrap_i64(an) != 7) != 0 {
		goto t
	}
	if ao == -506806140928 {
		am = 0
		goto i
	}
	bz = 0
	if base.B2i32(aJ == bz)|base.B2i32(ao == -498216206336) == bz {
		goto ae
	}
	Q = an
af:
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch du {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(dy))) = Q
j:
	am = 1
i:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+208))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	A = am
	goto a
l:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(bK) < uint32(c) {
		goto f
	}
	goto m
n:
	as = 2
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+568))
	if at == 0 {
		R = as
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+296))
	if bM != at {
		R = as
		goto d
	}
	goto o
p:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+92+R<<2)))
	if uint32(bN) < uint32(c) {
		goto f
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto s
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = base.B2i32(b3 != 0)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b4+18))))
	if uint32(aE) < uint32(l) {
		goto aj
	}
	aF = aE
ak:
	aG = aD
	f = l
	aH = l1 + 12
	j = aC | ay
	H = ax
	aI = i
	aJ = aC
	bF = base.I64_extend_i32_u(l) | -541165879296
	aK = aF + 128
	goto w
v:
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	bA = *(*int64)(unsafe.Add(a, uint32(T+16)))
	n = base.I32_wrap_i64(bA)
	bB = bA & -4294967296
	if bB == -498216206336 {
		goto al
	}
am:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(n+18))))
	bV = *(*int32)(unsafe.Add(a, _consts[316]))
	if uint32(bU) <= uint32(bV) {
		goto k
	}
	A = 2
	goto a
u:
	bQ = *(*int32)(unsafe.Add(a, _consts[316]))
	l = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax-16)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay+18))))
	if uint32(az) < uint32(l) {
		goto an
	}
	aA = az
ao:
	if uint32(aA) <= uint32(bQ) {
		goto ai
	}
	A = 2
	goto a
an:
	aA = l
	goto ao
k:
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(T+48))))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dD = *(*int64)(unsafe.Add(a, uint32(bW)))
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	bC = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = dE | bC
	bD = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = base.I64_extend_i32_u(T) | bD
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = dC | bC
	U = 4
	V = c + 224
	if bB != bD {
		D = U
		E = n
		F = V
		G = i
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 25377344 {
		D = U
		E = n
		F = V
		G = i
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if bE&-4294967296 == -523986010112 {
		goto e
	}
	aB = base.I32_wrap_i64(bE)
	if aB == 0 {
		goto e
	}
	D = U
	E = aB | 2
	F = V
	G = i
	goto b
al:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT == 25377344 {
		goto k
	}
	goto am
aj:
	aF = l
	goto ak
x:
	A = 2
	goto a
y:
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cb
	goto z
A:
	cc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+34)))
	if cd != 0 {
		goto ap
	}
	aN = cc
aq:
	aO = aN
	goto B
ap:
	aN = r
	goto aq
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = q + 3816
	aP = *(*int32)(unsafe.Add(a, uint32(q)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+3820)) = o
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1212))
	aQ = base.B2i32(cf == o)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = W + 3816
	aR = *(*int32)(unsafe.Add(a, uint32(W)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	*(*int32)(unsafe.Add(a, uint32(W)+3820)) = o
	goto F
G:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(cl+48))) = -539018395649
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = cm
	goto H
I:
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co+18))))
	s = cp
	goto J
K:
	aZ = v - 8
	dG = *(*int64)(unsafe.Add(a, uint32(H+f<<3)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = dG
	w = aZ
	goto L
M:
	a0 = s - f
	if uint32(a0) <= uint32(s) {
		goto ar
	}
	X = 0
as:
	a1 = X & 7
	if uint32(f-s) <= 4294967288 {
		goto at
	}
	a5 = w
au:
	a6 = a5
	a7 = a1
av:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Y = a6 - 8
	*(*int64)(unsafe.Add(a, uint32(Y))) = -523986010112
	a8 = a7 - 1
	if a8 != 0 {
		a6 = Y
		a7 = a8
		goto av
	}
	K = Y
	goto g
ar:
	X = a0
	goto as
at:
	g = w
	a2 = X & -8
aw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g-16))) = h
	a3 = 8
	*(*int64)(unsafe.Add(a, uint32(g-a3))) = h
	*(*int64)(unsafe.Add(a, uint32(g-24))) = h
	*(*int64)(unsafe.Add(a, uint32(g-32))) = h
	*(*int64)(unsafe.Add(a, uint32(g-40))) = h
	*(*int64)(unsafe.Add(a, uint32(g-48))) = h
	*(*int64)(unsafe.Add(a, uint32(g-56))) = h
	J = g + -64
	*(*int64)(unsafe.Add(a, uint32(J))) = h
	a4 = a2 - a3
	if a4 != 0 {
		g = J
		a2 = a4
		goto aw
	}
	if a1 == 0 {
		K = J
		goto g
	}
	a5 = J
	goto au
N:
	L = H + bb
	x = K
	y = bc
	aa = L - 8
ax:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dH = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(x-8))) = dH
	ab = 3
	dI = *(*int64)(unsafe.Add(a, uint32(L+(y^536870910)<<(uint(ab)%32))))
	*(*int64)(unsafe.Add(a, uint32(x-16))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(L+(y^536870909)<<(uint(ab)%32))))
	*(*int64)(unsafe.Add(a, uint32(x-24))) = dJ
	bd = 32
	N = x - bd
	dK = *(*int64)(unsafe.Add(a, uint32(L+(y^536870908)<<(uint(ab)%32))))
	*(*int64)(unsafe.Add(a, uint32(N))) = dK
	ac = y + 4
	if a9&-4 != ac {
		x = N
		y = ac
		aa = aa - bd
		goto ax
	}
	if ba == 0 {
		z = N
		goto c
	}
	be = N
	bf = ac
	goto O
V:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8600703
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bn = j & -4
	goto R
az:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if bm-3 != 0 {
		goto ay
	}
	goto az
S:
	cz = *(*int32)(unsafe.Add(a, 8))
	bq = cz
	br = 0
	goto T
W:
	ah = ag
aA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	df = Fn4944(m, ah)
	a = m.M
	d = m.StepsLeft
	bv = 40
	if uint32(df+bv) < uint32(ag+bu*40) {
		ah = ah + bv
		goto aA
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = dg
	goto X
Y:
	m.StepsLeft = d - 1
	Fn1062(m, ai)
	a = m.M
	d = m.StepsLeft
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+1224)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+1212)) = ak + 3816
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+3820))
	*(*int32)(unsafe.Add(a, uint32(k)+1216)) = bw
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+3820)) = aj
	goto ab
ac:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(dq)+776))
	by = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	if by != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	goto ad
aB:
	m.StepsLeft = d - 1
	Fn1062(m, by)
	a = m.M
	d = m.StepsLeft
	goto aC
ae:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bG = *(*int64)(unsafe.Add(a, uint32(dt-8)))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = bG
	Q = bG
	goto af
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(dx))) = Q
	goto j
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int64)(unsafe.Add(a, uint32(dw-16))) = Q
	goto j
}
func Fn5146(m *base.Module, l0 int32) int32 {
	var a, r, h, i, b, j, s, t, u, v, w, x, y, k, z, l int32
	var A, B, C, D, E, F, G, H, f, c, n, I, e, g, J, K int32
	var L, o, M, d, p, N, q, O, P, Q, R, S int32
	if base.B2i32(uint32(l0-69891) < 36)|base.B2i32(uint32(l0-69840) < 25)|(base.B2i32(l0 == 69749)|base.B2i32(uint32(l0-69763) < 45))|(base.B2i32(uint32(l0-69745) < 2)|base.B2i32(uint32(l0-69635) < 53)|(base.B2i32(uint32(l0-69600) < 23)|base.B2i32(uint32(l0-69552) < 21)))|(base.B2i32(uint32(l0-69488) < 18)|base.B2i32(uint32(l0-69424) < 22)|(base.B2i32(l0 == 69415)|base.B2i32(uint32(l0-69376) < 29))|base.B2i32(uint32(l0-69314) < 6)) != 0 {
		goto a
	}
	a = l0 & -2
	r = 28
	if base.B2i32(a == 69296)|base.B2i32(uint32(l0-69248) < 42)|(base.B2i32(uint32(l0-68975) < 23)|base.B2i32(uint32(l0-68938) < uint32(r)))|(base.B2i32(uint32(l0-68864) < 36)|base.B2i32(uint32(l0&-65-68736) < 51)|(base.B2i32(uint32(l0-68608) < 73)|base.B2i32(uint32(l0-68480) < 18)))|(base.B2i32(uint32(l0-68448) < 19)|base.B2i32(uint32(l0-68416) < 22)|(base.B2i32(uint32(l0-68352) < 54)|base.B2i32(uint32(l0-68297) < uint32(r)))) != 0 {
		goto a
	}
	h = l0 & -8
	i = 29
	if base.B2i32(h == 68288)|base.B2i32(uint32(l0-68224) < uint32(i))|(base.B2i32(uint32(l0-68192) < uint32(i))|base.B2i32(uint32(l0-68121) < uint32(i)))|base.B2i32(uint32(l0-68117) < 3) != 0 {
		goto a
	}
	b = l0 & -4
	j = 26
	s = 22
	t = 19
	u = 23
	v = 2
	w = 6
	x = 52
	y = 7
	k = 15
	z = 11
	l = 36
	A = 30
	if base.B2i32(b == 68112)|base.B2i32(l0 == 68096)|(base.B2i32(a == 68030)|base.B2i32(uint32(l0-67968) < 56))|(base.B2i32(uint32(l0-67904) < uint32(j))|base.B2i32(uint32(l0-67872) < uint32(j))|(base.B2i32(a == 67828)|base.B2i32(uint32(l0-67840) < uint32(s))))|(base.B2i32(uint32(l0-67808) < uint32(t))|base.B2i32(uint32(l0-67712) < 31)|(base.B2i32(uint32(l0-67680) < uint32(u))|base.B2i32(uint32(l0-67647) < uint32(u)))|(base.B2i32(l0 == 67644)|base.B2i32(uint32(l0-67639) < uint32(v))|(base.B2i32(l0 == 67592)|base.B2i32(uint32(l0-67594) < 44))))|(base.B2i32(uint32(l0-67584) < uint32(w))|base.B2i32(uint32(l0-67506) < 9)|(base.B2i32(uint32(l0-67463) < 42)|base.B2i32(uint32(l0-67456) < uint32(w)))|(base.B2i32(h == 67424)|base.B2i32(uint32(l0-67392) < uint32(s))|(base.B2i32(uint32(l0-67072) < 311)|base.B2i32(uint32(l0-67008) < uint32(x))))|(base.B2i32(uint32(l0-67003) < uint32(v))|base.B2i32(uint32(l0-66995) < uint32(y))|(base.B2i32(uint32(l0-66979) < uint32(k))|base.B2i32(uint32(l0-66967) < uint32(z)))|(base.B2i32(a == 66964)|base.B2i32(uint32(l0-66956) < uint32(y))|(base.B2i32(uint32(l0-66940) < uint32(k))|base.B2i32(uint32(l0-66928) < uint32(z))))))|(base.B2i32(uint32(l0-66864) < uint32(x))|base.B2i32(uint32(l0-66816) < 40)|(base.B2i32(uint32(l0-66776) < uint32(l))|base.B2i32(uint32(l0-66736) < uint32(l)))|(base.B2i32(uint32(l0-66560) < 158)|base.B2i32(uint32(l0-66513) < 5)|(base.B2i32(h == 66504)|base.B2i32(uint32(l0-66464) < uint32(l))))|(base.B2i32(uint32(l0-66432) < uint32(A))|base.B2i32(uint32(l0-66384) < 38)|(base.B2i32(l0&-32 == 66304)|base.B2i32(uint32(l0-66349) < uint32(A)))|(base.B2i32(uint32(l0-66208) < 49)|base.B2i32(uint32(l0-66176) < 29)|(base.B2i32(uint32(l0-65856) < 53)|base.B2i32(uint32(l0-65664) < 123))))|(base.B2i32(uint32(l0-65616) < 14)|base.B2i32(uint32(l0-65599) < uint32(k))|(base.B2i32(a == 65596)|base.B2i32(uint32(l0-65576) < uint32(t)))|(base.B2i32(uint32(l0-65536) < 12)|base.B2i32(uint32(l0-65549) < uint32(j))))) != 0 {
		goto a
	}
	switch l0 - 69956 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(uint32(l0-70081) < 4)|base.B2i32(uint32(l0-70019) < 48)|(base.B2i32(l0 == 70006)|base.B2i32(uint32(l0-69968) < 35)) != 0 {
		goto a
	}
	switch l0 - 70106 {
	case 0, 2:
		goto b
	default:
	}
	B = 7
	C = 2
	if base.B2i32(a == 70450)|base.B2i32(uint32(l0-70453) < 5)|(base.B2i32(uint32(l0-70442) < uint32(B))|base.B2i32(uint32(l0-70419) < 22))|(base.B2i32(uint32(l0-70415) < uint32(C))|base.B2i32(uint32(l0-70405) < 8)|(base.B2i32(uint32(l0-70320) < 47)|base.B2i32(uint32(l0-70303) < 10)))|(base.B2i32(uint32(l0-70287) < 15)|base.B2i32(uint32(l0-70282) < 4)|(base.B2i32(l0 == 70280)|base.B2i32(uint32(l0-70272) < uint32(B)))|(base.B2i32(uint32(l0-70207) < uint32(C))|base.B2i32(uint32(l0-70144) < 18)|base.B2i32(uint32(l0-70163) < 25))) != 0 {
		goto a
	}
	D = l0 - 70461
	if base.B2i32(D == 0)|base.B2i32(D == 19) != 0 {
		goto b
	}
	if base.B2i32(uint32(l0-70493) < 5)|base.B2i32(uint32(l0-70528) < 10) != 0 {
		goto a
	}
	switch l0 - 70539 {
	case 0, 3:
		goto b
	default:
	}
	if uint32(l0-70544) < 38 {
		goto a
	}
	E = l0 - 70583
	F = 0
	G = 8
	H = 48
	if base.B2i32(base.B2i32(28 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&335544321 == F) == F)|base.B2i32(uint32(l0-71960) < 24)|(base.B2i32(uint32(l0-71957) < 2)|base.B2i32(uint32(l0-71948) < uint32(G)))|(base.B2i32(l0 == 71945)|base.B2i32(uint32(l0-71935) < uint32(G))|(base.B2i32(uint32(l0-71840) < 64)|base.B2i32(uint32(l0-71680) < 44)))|(base.B2i32(uint32(l0-71488) < 7)|base.B2i32(uint32(l0-71424) < 27)|(base.B2i32(l0 == 71352)|base.B2i32(uint32(l0-71296) < 43))|(base.B2i32(l0 == 71236)|base.B2i32(uint32(l0-71168) < uint32(H))|(base.B2i32(b == 71128)|base.B2i32(uint32(l0-71040) < 47))))|(base.B2i32(l0 == 70855)|base.B2i32(a == 70852)|(base.B2i32(uint32(l0-70784) < uint32(H))|base.B2i32(uint32(l0-70751) < 3))|(base.B2i32(uint32(l0-70656) < 53)|base.B2i32(uint32(l0-70727) < 4))) != 0 {
		goto a
	}
	switch l0 - 71999 {
	case 0, 2:
		goto b
	default:
	}
	if base.B2i32(h == 72096)|base.B2i32(uint32(l0-72106) < 39) != 0 {
		goto a
	}
	switch l0 - 72161 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if l0 != 72192 {
		goto c
	}
a:
	return 1
b:
	return 1
c:
	f = 2
	c = 7
	n = 5
	I = 3
	e = 31
	g = 30
	J = 28
	K = 44
	L = 45
	o = 6
	M = 8
	d = 25
	p = 4
	N = 9
	q = 13
	O = 32
	P = 19
	if base.B2i32(l0 == 72250)|base.B2i32(uint32(l0-72203) < 40)|(base.B2i32(l0 == 72272)|base.B2i32(uint32(l0-126497) < uint32(f)))|(base.B2i32(b == 126464)|base.B2i32(uint32(l0-126469) < 27)|(base.B2i32(l0 == 125259)|base.B2i32(uint32(l0-125184) < 68)))|(base.B2i32(uint32(l0-124928) < 197)|base.B2i32(uint32(l0-124912) < 15)|(base.B2i32(b == 124904)|base.B2i32(uint32(l0-124909) < uint32(f)))|(base.B2i32(a == 124670)|base.B2i32(uint32(l0-124896) < uint32(c))|(base.B2i32(uint32(l0-124656) < uint32(n))|base.B2i32(uint32(l0-124647) < uint32(c)))))|(base.B2i32(a == 124644)|base.B2i32(uint32(l0-124640) < uint32(I))|(base.B2i32(l0 == 124400)|base.B2i32(uint32(l0-124608) < uint32(e)))|(base.B2i32(uint32(l0-124368) < uint32(g))|base.B2i32(uint32(l0-124112) < uint32(J))|(base.B2i32(uint32(l0-123584) < uint32(K))|base.B2i32(uint32(l0-123536) < uint32(g))))|(base.B2i32(l0 == 123214)|base.B2i32(uint32(l0-123191) < uint32(c))|(base.B2i32(uint32(l0-123136) < uint32(L))|base.B2i32(uint32(l0-122928) < 62))|(base.B2i32(uint32(l0-122661) < uint32(o))|base.B2i32(uint32(l0-122624) < uint32(e))|(base.B2i32(uint32(l0-120772) < uint32(M))|base.B2i32(uint32(l0-120746) < uint32(d))))))|(base.B2i32(uint32(l0-120714) < uint32(e))|base.B2i32(uint32(l0-120688) < uint32(d))|(base.B2i32(uint32(l0-120656) < uint32(e))|base.B2i32(uint32(l0-120630) < uint32(d)))|(base.B2i32(uint32(l0-120598) < uint32(e))|base.B2i32(uint32(l0-120572) < uint32(d))|(base.B2i32(uint32(l0-120540) < uint32(e))|base.B2i32(uint32(l0-120514) < uint32(d))))|(base.B2i32(uint32(l0-120488) < uint32(d))|base.B2i32(uint32(l0-120146) < 340)|(base.B2i32(l0 == 120134)|base.B2i32(uint32(l0-120138) < uint32(c)))|(base.B2i32(uint32(l0-120128) < uint32(n))|base.B2i32(uint32(l0-120123) < uint32(p))|(base.B2i32(uint32(l0-120094) < uint32(J))|base.B2i32(uint32(l0-120086) < uint32(c)))))|(base.B2i32(uint32(l0-120077) < uint32(M))|base.B2i32(uint32(l0-120071) < uint32(p))|(base.B2i32(uint32(l0-120005) < 65)|base.B2i32(uint32(l0-119997) < uint32(c)))|(base.B2i32(l0 == 119995)|base.B2i32(uint32(l0-119982) < 12)|(base.B2i32(uint32(l0-119977) < uint32(p))|base.B2i32(uint32(l0-119973) < uint32(f))))|(base.B2i32(l0 == 119970)|base.B2i32(a == 119966)|(base.B2i32(uint32(l0-119894) < 71)|base.B2i32(uint32(l0-119808) < 85))|(base.B2i32(uint32(l0-113808) < 10)|base.B2i32(uint32(l0-113792) < uint32(N))|(base.B2i32(uint32(l0-113776) < uint32(q))|base.B2i32(uint32(l0-113664) < 107))))))|(base.B2i32(b == 110948)|base.B2i32(uint32(l0-110960) < 396)|(base.B2i32(l0 == 110933)|base.B2i32(uint32(l0-110928) < uint32(I)))|(base.B2i32(l0 == 110898)|base.B2i32(uint32(l0-110592) < 291)|(base.B2i32(uint32(l0-110589) < uint32(f))|base.B2i32(uint32(l0-110581) < uint32(c))))|(base.B2i32(b == 110576)|base.B2i32(uint32(l0-101760) < 115)|(base.B2i32(uint32(l0-101631) < uint32(O))|base.B2i32(uint32(l0-94208) < 7382))|(base.B2i32(l0 == 94179)|base.B2i32(uint32(l0-94194) < uint32(n))|(base.B2i32(a == 94176)|base.B2i32(uint32(l0-94099) < uint32(q)))))|(base.B2i32(l0 == 94032)|base.B2i32(uint32(l0-93952) < 75)|(base.B2i32(uint32(l0-93883) < uint32(d))|base.B2i32(uint32(l0-93856) < uint32(d)))|(base.B2i32(l0&-64 == 93760)|base.B2i32(uint32(l0-93504) < uint32(L))|(base.B2i32(uint32(l0-93053) < uint32(P))|base.B2i32(uint32(l0-93027) < 21)))|(base.B2i32(b == 92992)|base.B2i32(uint32(l0-92928) < 48)|(base.B2i32(uint32(l0-92880) < uint32(g))|base.B2i32(uint32(l0-92784) < 79))|(base.B2i32(uint32(l0-92736) < uint32(e))|base.B2i32(uint32(l0-92160) < 569)|(base.B2i32(uint32(l0-90368) < uint32(g))|base.B2i32(uint32(l0-82944) < 583)))))|(base.B2i32(uint32(l0-78944) < 3995)|base.B2i32(uint32(l0-78913) < uint32(o))|(base.B2i32(uint32(l0-77824) < 1072)|base.B2i32(uint32(l0-77712) < 97))|(base.B2i32(uint32(l0-74880) < 196)|base.B2i32(uint32(l0-74752) < 111)|(base.B2i32(l0 == 73648)|base.B2i32(uint32(l0-73728) < 922)))|(base.B2i32(uint32(l0-73490) < 34)|base.B2i32(uint32(l0-73476) < uint32(q))|(base.B2i32(l0 == 73474)|base.B2i32(uint32(l0-73440) < uint32(P)))|(base.B2i32(l0 == 73112)|base.B2i32(uint32(l0-73136) < uint32(K))|(base.B2i32(uint32(l0-73066) < uint32(O))|base.B2i32(uint32(l0-73063) < uint32(f)))))|(base.B2i32(l0 == 73030)|base.B2i32(uint32(l0-73056) < uint32(o))|(base.B2i32(a == 72968)|base.B2i32(uint32(l0-72971) < 38))|(base.B2i32(uint32(l0-72960) < uint32(c))|base.B2i32(uint32(l0-72818) < uint32(g))|(base.B2i32(l0 == 72768)|base.B2i32(uint32(l0-72714) < 37)))|(base.B2i32(uint32(l0-72704) < uint32(N))|base.B2i32(uint32(l0-72640) < 33)|(base.B2i32(l0 == 72349)|base.B2i32(uint32(l0-72368) < 73))|base.B2i32(uint32(l0-72284) < 46))))) != 0 {
		goto a
	}
	switch l0 - 126500 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(b == 126516)|base.B2i32(uint32(l0-126505) < 10) != 0 {
		goto a
	}
	Q = l0 - 126521
	if base.B2i32(uint32(Q) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(Q))%64)))&1) != 0 {
		goto b
	}
	R = 17
	S = 4
	if base.B2i32(uint32(l0-196608) < 4939)|base.B2i32(uint32(l0-194560) < 542)|(base.B2i32(uint32(l0-191472) < 622)|base.B2i32(uint32(l0-183984) < 7473))|(base.B2i32(uint32(l0-178208) < 5774)|base.B2i32(uint32(l0-173824) < 4382)|(base.B2i32(uint32(l0-131072) < 42720)|base.B2i32(uint32(l0-126635) < uint32(R))))|(base.B2i32(uint32(l0-126629) < 5)|base.B2i32(uint32(l0-126625) < 3)|(base.B2i32(uint32(l0-126603) < uint32(R))|base.B2i32(uint32(l0-126592) < 10))|(base.B2i32(l0 == 126590)|base.B2i32(uint32(l0-126585) < uint32(S))|(base.B2i32(b == 126580)|base.B2i32(uint32(l0-126572) < 7))))|(base.B2i32(l0 == 126564)|base.B2i32(uint32(l0-126567) < uint32(S))) != 0 {
		goto a
	}
	if uint32(l0-126561) < 2 {
		goto b
	}
	return base.B2i32(uint32(l0-201552) < 8490)
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, fa, c, o, g, fb, bU, fc, Y, fd, fe, q, L, ff, fg int32
	var bV, fh, fi, fj, fk, fl, fm, fn, fo, bW, fp, bX, bY, bZ, fq, fr int32
	var b0, fs, b1, b2, aA, aB, ft, u, fu, b3, aC, b4, b5, b6, aD, fv int32
	var fw, b7, fx, fy, b8, fz, fA, fB, fC, b9, aE, fD, fE, fF, ca, fG int32
	var fH, fI, j, fJ, fK, fL, e, fM, aF, fN, fO, fP, cb, fQ, fR, cc int32
	var cd, ce, fS, fT, fU, fV, z, cf, aG, fW, N, Z, aH, cg, ch, ci int32
	var aa, cj, ck, aI, ab, fX, fY, fZ, f0, cl, f1, cm, cn, aJ, aK, co int32
	var aL, cp, cq, f2, aM, O, aN, cr, ac, cs, ct, aO, ad, f3, f4, f5 int32
	var f6, cu, cv, r, cw, cx, aP, F, aQ, cy, k, P, cz, f7, f8, cA int32
	var cB, f9, aR, cC, cD, ga, cE, aS, aT, cF, aU, cG, cH, gb, gc, cI int32
	var cJ, cK, cL, cM, aV, cN, cO, ae, cP, cQ, af, aW, cR, cS, aX, cT int32
	var cU, cV, aY, cW, aZ, a0, a1, gd, cX, cY, cZ, c0, c1, ge, c2, c3 int32
	var gf, gg, c4, gh, gi, c5, gj, c6, gk, ag, ah, a2, c7, gl, c8, gm int32
	var gn, gp, gq, gr, c9, da, db, dc, gs, dd, G, a3, gt, gu, i, de int32
	var gv, Q, R, df, dg, a4, gw, gx, dh, a5, gy, gz, a6, gA, gB, gC int32
	var gD, a7, a8, di, gE, gF, dj, gG, gH, gI, h, dk, dl, gJ, dm, dn int32
	var gK, gL, a9, ba, do, gM, gN, dp, dq, gO, gP, ai, bb, dr, bc, ds int32
	var gQ, dt, gR, gS, gT, du, dv, A, gU, gV, bd, dw, dx, gW, gX, gY int32
	var gZ, g0, dy, g1, dz, be, g2, l, g3, g4, g5, f, g6, bf, g7, g8 int32
	var g9, dA, ha, hb, dB, dC, dD, hc, hd, he, hf, s, hg, hh, v, hi int32
	var H, dE, hj, hk, dF, hl, hm, bg, hn, dG, ho, hp, hq, hr, hs, ht int32
	var hu, hv, bh, hw, dH, I, n, S, dI, hx, hy, dJ, dK, hz, bi, dL int32
	var dM, hA, dN, bj, bk, dO, bl, dP, dQ, hB, hC, dR, dS, dT, dU, dV int32
	var bm, dW, dX, aj, dY, dZ, ak, bn, d0, d1, bo, d2, d3, d4, bp, d5 int32
	var bq, br, bs, hD, d6, d7, d8, d9, ea, hE, eb, ec, hF, hG, bt, hH int32
	var hI, ed, bu, hJ, ee, hK, ef, hL, hM, w, hN, hO, hP, eg, eh, hQ int32
	var ei, ej, bv, x, hR, hS, bw, hT, hU, hV, ek, el, hW, bx, hX, hY int32
	var hZ, em, al, h0, en, by, eo, bz, ep, bA, eq, h1, er, es, et, eu int32
	var t, h2, y, h3, h4, h5, h6, h7, h8, h9, ev, ia, ib, ic, id, ie int32
	var bB, ig, ih, ii, bC, ij, bD, ew, bE, ik, bF, ex, am, an, ey, B int32
	var il, ez, eA, im, bG, eB, eC, eD, in, eE, eF, eG, eH, eI, ao, eJ int32
	var eK, eL, eM, eN, bH, eO, bI, eP, bJ, bK, eQ, io, eR, eS, ap, ip int32
	var eT, eU, eV, eW, eX, aq, eY, eZ, e0, e1, e2, bL, e3, bM, e4, bN int32
	var bO, e5, iq, e6, C, D, E, ir, J, e7, p int32
	var e8, bP, ar, as, T, is, U, it, iu, iv, bQ, bR, iw, ix, at, V int64
	var iy, bS, au, av, W, bT, aw, ax, X, ay, az, e9 int64
	_, _, _, _, _, _, _, _, _ = fD, fH, hL, hM, hN, hO, h0, ia, ig
	d = l4
	K = 0
	fa = m.G0
	c = fa - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == K {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(r) <= 7 {
		goto E
	}
	m.StepsLeft = b - 1
	dz = Fn5456(m, o, r, l3, d)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto F
	}
	be = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g2|base.B2i32(63743 < uint32(d)) == be {
		goto G
	}
	m.StepsLeft = b - 1
	f = Fn3396(m, l0, 33)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto H
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bf = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(bf))
	ax = 8589934594
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ax
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g7
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bf
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g8 == bf {
		goto n
	}
	g9 = 16
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(g9))
	dA = 126
	ha = *(*int32)(unsafe.Add(a, uint32(l1)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dB = int32(uint32(hb)>>9) & 127
	if uint32(dA) <= uint32(dB) {
		goto I
	}
	dC = dB
J:
	dD = dC<<9 + 528
	hc = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(dD))
	hd = *(*int32)(unsafe.Add(a, uint32(l1)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if he&16 == hc {
		goto n
	}
	hf = dD | 64
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(hf))
n:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g6
	s = f
h:
	if s == 0 {
		p = be
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	hh = Fn5458(m, hg, l0, s|7, l3, d)
	a = m.M
	b = m.StepsLeft
	if hh == 0 {
		p = be
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if hi&64 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if H == 0 {
		goto f
	}
	dE = v & -1048576
	hj = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hj == 0 {
		goto K
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v-8)))
	dF = hk & -4
L:
	hl = *(*int32)(unsafe.Add(a, uint32(dF)))
	hm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hl)+8))))
	if hm != 0 {
		goto M
	}
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	hw = m.G0
	dH = 16
	I = hw - dH
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bh
	n = H + dH
	S = *(*int32)(unsafe.Add(a, uint32(I+12)))
	dI = S & 7
	if dI != 0 {
		goto O
	}
	hy = *(*int32)(unsafe.Add(a, uint32(S)))
	dJ = 192
	if hy&dJ == dJ {
		goto P
	}
	dK = 20
Q:
	hz = *(*int32)(unsafe.Add(a, uint32(S+dK)))
	bi = hz
o:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bj = 32 - dN
	bk = int32(1) << (uint(bj) % 32)
	dO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dO != 0 {
		goto R
	}
	bl = dL
S:
	if uint32(int32(uint32(bl*3)>>2)) <= uint32(dM+hA) {
		goto T
	}
	dT = dN
	dU = bj
	dV = bk
	bm = dO
U:
	dW = -2
	dX = bi * -1640531527
	if uint32(dX) <= 1 {
		goto V
	}
	aj = dX & dW
W:
	dY = int32(uint32(aj) >> (uint(dT) % 32))
	dZ = 2
	ak = bm + dY<<(uint(dZ)%32)
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bn) < uint32(dZ) {
		goto X
	}
	d1 = -1
	bo = 1
	d2 = ak
	d3 = dY
	d4 = bn
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 | bp
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = (bo + d3) & int32(int64(d1<<(uint(dU)%32))^int64(d1))
	br = d5 + bq<<2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(bp) < uint32(bs) {
		bo = bo + bp
		d2 = br
		d3 = bq
		d4 = bs
		goto Y
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	d6 = 2
	d7 = br
	d8 = bs
	d9 = d5 + int32(1)<<(uint(32-hD)%32)<<(uint(d6)%32) + bq<<(uint(d6)%32)
Z:
	ea = 1
	if d8 == ea {
		goto aa
	}
	ec = aj
ab:
	*(*int32)(unsafe.Add(a, uint32(d7))) = ec
	hF = *(*int32)(unsafe.Add(a, uint32(I+8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = hG + 1
	bt = ea
ac:
	if bt == 0 {
		goto ad
	}
	hH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bh != hH {
		goto ae
	}
	ed = H
af:
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = s
p:
	m.G0 = I + 16
	if bt != 0 {
		goto ag
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= ii {
		goto ah
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
q:
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e7
	p = e7
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		goto q
	}
	p = 0
	goto a
e:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	ir = *(*int32)(unsafe.Add(a, uint32(g)+2076))
	*(*int32)(unsafe.Add(a, uint32(g)+2076)) = ir + 1
	J = z
	goto d
r:
	m.StepsLeft = b - 1
	ip = Fn3768(m, Z, int32(1)<<(uint(32-base.I32_wrap_i64(e9)&255)%32))
	a = m.M
	b = m.StepsLeft
	if ip == 2 {
		goto e
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2064)))
	eU = 32 - eT
	eV = *(*int32)(unsafe.Add(a, uint32(g)+2072))
	eW = int32(uint32(ap) >> (uint(eT) % 32))
	eX = 2
	aq = eV + eW<<(uint(eX)%32)
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(eY) < uint32(eX) {
		goto ai
	}
	e0 = -1
	e1 = eW
	e2 = aq
	bL = 1
	e3 = eY
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3 | bM
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+2072))
	bN = (e1 + bL) & int32(int64(e0<<(uint(eU)%32))^int64(e0))
	bO = e4 + bN<<2
	e5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(bM) < uint32(e5) {
		e1 = bN
		e2 = bO
		bL = bL + bM
		e3 = e5
		goto aj
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e6 = 2
	C = bO
	D = e4 + int32(1)<<(uint(32-iq)%32)<<(uint(e6)%32) + bN<<(uint(e6)%32)
	E = ap
	goto b
i:
	am = base.I32_wrap_i64(ay)
	if am != 0 {
		goto ak
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(eS) <= 1 {
		goto e
	}
	ap = eS
	e9 = az
	goto r
D:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	fb = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fb
	bU = g + 2048
	m.StepsLeft = b - 1
	Fn5462(m, c+8, bU, c+40)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e8 = *(*int64)(unsafe.Add(a, uint32(fc)+4048))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e8
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if uint32(fe) < 2 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q == 0 {
		goto g
	}
	L = q & -1048576
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if ff == 0 {
		goto al
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q-8)))
	bV = fg & -4
am:
	fh = *(*int32)(unsafe.Add(a, uint32(bV)))
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fh)+8))))
	if fi != 0 {
		goto an
	}
	bW = L - -64
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW+int32(uint32(q)>>6)&16380-256)))))
	bX = int32(uint32(q) >> 3)
	if int32(uint32(fp)>>(uint(bX)%32))&1 != 0 {
		goto g
	}
	bY = 1
	bZ = bX&131071 + bY
	fq = 0
	fr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW+int32(uint32(bZ)>>3)&32764-256)))))
	if int32(uint32(fr)>>(uint(bZ)%32))&bY == fq {
		goto g
	}
	b0 = 7
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(fs<<2)+uint32(_consts[318])))
	if uint32(b0) <= uint32(b1) {
		goto ao
	}
	b2 = b1
ap:
	aA = q | b2
	aB = 0
	ft = m.G0
	u = ft - 16
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(aB)
	fu = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fu+172)))
	if b3 != 0 {
		goto aq
	}
	b6 = aB
ar:
	aD = aA & -1048576
	fv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fv == 0 {
		goto as
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aA&-8-8)))
	b7 = fw & -4
at:
	fx = *(*int32)(unsafe.Add(a, uint32(b7)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	if fy != 1 {
		goto au
	}
	b9 = b6
av:
	if b9 == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aE == 0 {
		goto t
	}
	fD = 8
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	fF = fE - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aE)+8)), uint32(fF))
t:
	m.G0 = u + 16
g:
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	J = fG
	goto d
s:
	fH = 25456084
	fI = *(*int32)(unsafe.Add(a, _consts[319]))
	if fI|base.B2i32(63743 < uint32(d)) == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	e = Fn3396(m, l0, 33)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto ax
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l3)))
	aF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aF))
	as = 8589934594
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = as
	fN = *(*int32)(unsafe.Add(a, _consts[319]))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = fN
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aF
	fO = *(*int32)(unsafe.Add(a, _consts[319]))
	if fO == aF {
		goto u
	}
	fP = 16
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(fP))
	cb = 126
	fQ = *(*int32)(unsafe.Add(a, _consts[319]))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cc = int32(uint32(fR)>>9) & 127
	if uint32(cb) <= uint32(cc) {
		goto ay
	}
	cd = cc
az:
	ce = cd<<9 + 528
	fS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ce))
	fT = *(*int32)(unsafe.Add(a, _consts[319]))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if fU&16 == fS {
		goto u
	}
	fV = ce | 64
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(fV))
u:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fM
	z = e
j:
	if z == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	is = *(*int64)(unsafe.Add(a, uint32(fW)+4048))
	if is != e8 {
		goto aB
	}
aC:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(N) < 2 {
		goto e
	}
	Z = g + 2064
	U = *(*int64)(unsafe.Add(a, uint32(g)+2064))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+2072))
	if aH == 0 {
		ap = N
		e9 = U
		goto r
	}
	cg = base.I32_wrap_i64(U) & 255
	ch = int32(uint32(N) >> (uint(cg) % 32))
	ci = 2
	aa = aH + ch<<(uint(ci)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aa
	cj = 32 - cg
	ck = aa + int32(1)<<(uint(cj)%32)<<(uint(ci)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ck
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aI == 0 {
		goto aD
	}
	if aI&-2 != N {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ck)))
	fX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if fX != aG {
		goto k
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fY&8 != 0 {
		goto aE
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	cl = f0
aF:
	if cl != d {
		goto k
	}
	iu = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ay = iu
	az = U
	goto i
al:
	bV = L + 32
	goto am
an:
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(fj)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(L)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm<<2)+uint32(_consts[318])))
	m.StepsLeft = b - 1
	Fn3508(m, fl, q, fn)
	a = m.M
	b = m.StepsLeft
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	J = fo
	goto d
ao:
	b2 = b0
	goto ap
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aC
	if aC != 0 {
		goto aG
	}
aH:
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(b5)
	b6 = b5
	goto ar
aG:
	b4 = 0
	m.StepsLeft = b - 1
	Fn1154(m, aC, 8495374, b4, u+8, 31, b4)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	ca = 0
	m.StepsLeft = b - 1
	Fn10874(m, ca, ca)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	b7 = aD + 32
	goto at
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(b8)+3444))
	if fz == 0 {
		goto aI
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b8)+3440))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.StepsLeft = b - 1
	Fn3524(m, fB, aA)
	a = m.M
	b = m.StepsLeft
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	b9 = fC
	goto av
aw:
	m.StepsLeft = b - 1
	j = Fn3396(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		fJ = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(fJ))
		bP = 0
		*(*int64)(unsafe.Add(a, uint32(j)+36)) = bP
		ar = 8589934594
		*(*int64)(unsafe.Add(a, uint32(j)+28)) = ar
		*(*int64)(unsafe.Add(a, uint32(j)+20)) = ar
		*(*int64)(unsafe.Add(a, uint32(j)+12)) = ar
		*(*int64)(unsafe.Add(a, uint32(j)+4)) = ar
		*(*int64)(unsafe.Add(a, uint32(j)+44)) = bP
		*(*int64)(unsafe.Add(a, uint32(j)+52)) = bP
		fK = 8
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(fK))
		fL = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*uint16)(unsafe.Add(a, uint32(j)+36)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = fL
		z = j
		goto j
	}
	z = 0
	goto j
ax:
	z = 0
	goto j
ay:
	cd = cb
	goto az
aA:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = cf
	p = cf
	goto a
aB:
	m.StepsLeft = b - 1
	Fn5462(m, c+8, bU, c)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	it = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ay = it
	az = U
	goto i
k:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(f1)
	cm = -1
	iv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cn = aa
	aJ = aI
	aK = 1
	co = ch
	aL = aH
	cp = K
	bQ = iv
	bR = U
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = c + 32
	if cp != 0 {
		aM = cq
		O = aL
		at = bQ
		V = bR
		aN = 1
		goto v
	}
	if aJ == 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = aJ | 1
	ix = *(*int64)(unsafe.Add(a, uint32(g)+2064))
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+2072))
	aM = c + 40
	O = f2
	at = bQ
	V = ix
	aN = 0
v:
	cr = (aK + co) & int32(int64(cm<<(uint(cj)%32))^int64(cm))
	ac = O + cr<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	if O != 0 {
		goto aL
	}
	cs = 0
aM:
	ct = ac + cs<<2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ct
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aO != 0 {
		goto aN
	}
	cv = aM
aO:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	iy = *(*int64)(unsafe.Add(a, uint32(cv)))
	ay = iy
	az = V
	goto i
aE:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+36)))
	cl = fZ
	goto aF
aK:
	iw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aM = cq
	O = aL
	at = iw
	V = bR
	aN = 1
	goto v
aL:
	cs = int32(1) << (uint(32-base.I32_wrap_i64(V)&255) % 32)
	goto aM
l:
	cn = ac
	aJ = aO
	aK = aK + 1
	co = cr
	aL = O
	cp = aN
	bQ = at
	bR = V
	goto aJ
aN:
	if aO&-2 != N {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ct)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if f3 != aG {
		goto l
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if f4&8 != 0 {
		goto aP
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	cu = f6
aQ:
	if cu != d {
		goto l
	}
	cv = c + 40
	goto aO
aP:
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+36)))
	cu = f5
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto a
E:
	cw = 2
	cx = *(*int32)(unsafe.Add(a, uint32(o+r<<(uint(cw)%32))+4))
	if cx == cw {
		goto aS
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cx != gn {
		goto w
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gp&8 != 0 {
		goto aT
	}
	gr = *(*int32)(unsafe.Add(a, uint32(o+r<<2)+44))
	c9 = gr
aU:
	if c9 != d {
		goto w
	}
	da = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + da
	p = da
	goto a
aS:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if aP&64 == 0 {
		ag = r
		ah = o
		a2 = aP
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if F == 0 {
		ag = r
		ah = o
		a2 = aP
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	cy = r | o
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cy
	k = F + 16
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cz = P & 7
	if cz != 0 {
		goto aV
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(P)))
	cA = 192
	if f8&cA == cA {
		goto aW
	}
	cB = 20
aX:
	f9 = *(*int32)(unsafe.Add(a, uint32(P+cB)))
	aR = f9
y:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aS = 32 - cE
	aT = int32(1) << (uint(aS) % 32)
	cF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cF != 0 {
		goto aY
	}
	aU = cC
aZ:
	if uint32(int32(uint32(aU*3)>>2)) <= uint32(cD+ga) {
		goto a0
	}
	cK = cE
	cL = aS
	cM = aT
	aV = cF
a1:
	cN = -2
	cO = aR * -1640531527
	if uint32(cO) <= 1 {
		goto a2
	}
	ae = cO & cN
a3:
	cP = int32(uint32(ae) >> (uint(cK) % 32))
	cQ = 2
	af = aV + cP<<(uint(cQ)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(aW) < uint32(cQ) {
		goto a4
	}
	cS = -1
	aX = 1
	cT = af
	cU = cP
	cV = aW
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV | aY
	cW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = (aX + cU) & int32(int64(cS<<(uint(cL)%32))^int64(cS))
	a0 = cW + aZ<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(aY) < uint32(a1) {
		aX = aX + aY
		cT = a0
		cU = aZ
		cV = a1
		goto a5
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cX = 2
	cY = a0
	cZ = a1
	c0 = cW + int32(1)<<(uint(32-gd)%32)<<(uint(cX)%32) + aZ<<(uint(cX)%32)
a6:
	c1 = 1
	if cZ == c1 {
		goto a7
	}
	c3 = ae
a8:
	*(*int32)(unsafe.Add(a, uint32(cY))) = c3
	gf = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gg + 1
	c4 = c1
a9:
	if c4 == 0 {
		goto aR
	}
	gh = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ != gh {
		goto ba
	}
	c5 = F
bb:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = cy
bc:
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gk = *(*int32)(unsafe.Add(a, uint32(c6)))
	ag = gj
	ah = c6
	a2 = gk
x:
	c7 = ah + ag<<2
	gl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = gl
	if a2&8 != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c7)+44)) = d
be:
	c8 = 1
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gm + c8
	p = c8
	goto a
aV:
	if cz != 4 {
		aR = P * -1640531527
		goto y
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(P^4)+8))
	aR = f7
	goto y
aW:
	cB = 28
	goto aX
aY:
	aU = aT
	goto aZ
a0:
	cG = 2
	if uint32(cD) < uint32(int32(uint32(aU)>>(uint(cG)%32))) {
		goto bf
	}
	cH = aT
bg:
	m.StepsLeft = b - 1
	gb = Fn1135(m, k, cH)
	a = m.M
	b = m.StepsLeft
	if gb == 2 {
		c4 = cC
		goto a9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cJ = 32 - cI
	cK = cI
	cL = cJ
	cM = int32(1) << (uint(cJ) % 32)
	aV = gc
	goto a1
bf:
	cH = cG << (uint(aS) % 32)
	goto bg
a2:
	ae = cN
	goto a3
a4:
	if aV != 0 {
		goto bh
	}
	cR = 0
bi:
	cY = af
	cZ = aW
	c0 = af + cR<<2
	goto a6
bh:
	cR = cM
	goto bi
a7:
	ge = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ge - c2
	c3 = ae | c2
	goto a8
ba:
	gi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if gi != aQ {
		goto bc
	}
	c5 = F + 8
	goto bb
bd:
	*(*uint16)(unsafe.Add(a, uint32(ah+ag<<1)+36)) = uint16(d)
	goto be
w:
	m.StepsLeft = b - 1
	db = Fn5456(m, o, r, l3, d)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto bj
	}
	dd = l0 + 44
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gt&8 != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gI
	m.StepsLeft = b - 1
	h = Fn3396(m, l0, 33)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto z
	}
	dk = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(dk))
	av = 8589934594
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = av
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dl)+36))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = gJ
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = dk
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm&16 != 0 {
		goto bl
	}
	a9 = dm
	ba = K
bm:
	if a9&64 != 0 {
		goto bn
	}
	dp = a9
	dq = ba
bo:
	gO = dp&65024 | dq
	gP = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(gO))
	if G == gP {
		goto z
	}
	ai = 44
	bb = 36
	dr = G
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ds = bc + ai
	gQ = *(*int32)(unsafe.Add(a, uint32(ds-40)))
	dt = h + ai
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if gR&8 != 0 {
		goto bq
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = gT
br:
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	*(*int32)(unsafe.Add(a, uint32(dt-40))) = gQ
	dv = dr - 1
	if dv != 0 {
		ai = ai + 4
		bb = bb + 2
		dr = dv
		goto bp
	}
z:
	A = h
bs:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	bd = 0
	if A == bd {
		p = bd
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	dx = A + dw<<2
	gW = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(A)))
	if gX&8 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+44)) = d
bu:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	g0 = Fn5458(m, gY, l0, gZ-1|A, l3, d)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		p = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	dy = 1
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g1 + dy
	p = dy
	goto a
aT:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(o+r<<1)+36)))
	c9 = gq
	goto aU
bj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = db
	dc = 1
	gs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gs + dc
	p = dc
	goto a
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gu
	m.StepsLeft = b - 1
	i = Fn3396(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto m
	}
	de = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(de))
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = bS
	au = 8589934594
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = au
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = au
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = au
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = au
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = bS
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = bS
	gv = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(gv))
	if G == de {
		goto m
	}
	if G != 1 {
		goto bv
	}
	a8 = K
bw:
	di = a8 << 2
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+di)+4))
	*(*int32)(unsafe.Add(a, uint32(di+(i+4)))) = gF
	dj = a8 << 1
	gG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+dj)+36)))
	*(*uint16)(unsafe.Add(a, uint32(dj+(i+36)))) = uint16(gH)
m:
	A = i
	goto bs
bv:
	Q = 0
	R = 38
	df = K
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = i + Q
	a4 = 4
	gw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+Q+a4)))
	*(*int32)(unsafe.Add(a, uint32(dg+a4))) = gx
	dh = i + R
	a5 = 2
	gy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(gy+R-a5))))
	*(*uint16)(unsafe.Add(a, uint32(dh-a5))) = uint16(gz)
	a6 = 8
	gA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+Q+a6)))
	*(*int32)(unsafe.Add(a, uint32(dg+a6))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(gC+R))))
	*(*uint16)(unsafe.Add(a, uint32(dh))) = uint16(gD)
	a7 = df + a5
	if G&-2 != a7 {
		Q = Q + a6
		R = R + a4
		df = a7
		goto bx
	}
	if G&1 == 0 {
		goto m
	}
	a8 = a7
	goto bw
bl:
	dn = 16
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(dn))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	a9 = gL
	ba = dn
	goto bm
bn:
	do = ba | 64
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(do))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	dp = gN
	dq = do
	goto bo
bq:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(bb+bc))))
	du = gS
	goto br
bt:
	*(*uint16)(unsafe.Add(a, uint32(A+dw<<1)+36)) = uint16(d)
	goto bu
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = dz
	goto q
G:
	m.StepsLeft = b - 1
	l = Fn3396(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		g3 = 0
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(g3))
		bT = 0
		*(*int64)(unsafe.Add(a, uint32(l)+36)) = bT
		aw = 8589934594
		*(*int64)(unsafe.Add(a, uint32(l)+28)) = aw
		*(*int64)(unsafe.Add(a, uint32(l)+20)) = aw
		*(*int64)(unsafe.Add(a, uint32(l)+12)) = aw
		*(*int64)(unsafe.Add(a, uint32(l)+4)) = aw
		*(*int64)(unsafe.Add(a, uint32(l)+44)) = bT
		*(*int64)(unsafe.Add(a, uint32(l)+52)) = bT
		g4 = 8
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(g4))
		g5 = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*uint16)(unsafe.Add(a, uint32(l)+36)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = g5
		s = l
		goto h
	}
	s = 0
	goto h
H:
	s = 0
	goto h
I:
	dC = dA
	goto J
K:
	dF = dE + 32
	goto L
M:
	bg = v & -1048576
	hn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg|int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(hn)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+16)))
	if ho == 1 {
		goto by
	}
bz:
	ht = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu<<2)+uint32(_consts[318])))
	m.StepsLeft = b - 1
	Fn3508(m, ht, v, hv)
	a = m.M
	b = m.StepsLeft
A:
	goto N
by:
	hp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+68))
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr+172)))
	if hq != hs {
		goto A
	}
	goto bz
O:
	if dI != 4 {
		bi = S * -1640531527
		goto o
	}
	hx = *(*int32)(unsafe.Add(a, uint32(S^4)+8))
	bi = hx
	goto o
P:
	dK = 28
	goto Q
R:
	bl = bk
	goto S
T:
	dP = 2
	if uint32(dM) < uint32(int32(uint32(bl)>>(uint(dP)%32))) {
		goto bA
	}
	dQ = bk
bB:
	m.StepsLeft = b - 1
	hB = Fn1135(m, n, dQ)
	a = m.M
	b = m.StepsLeft
	if hB == 2 {
		bt = dL
		goto ac
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dS = 32 - dR
	dT = dR
	dU = dS
	dV = int32(1) << (uint(dS) % 32)
	bm = hC
	goto U
bA:
	dQ = dP << (uint(bj) % 32)
	goto bB
V:
	aj = dW
	goto W
X:
	if bm != 0 {
		goto bC
	}
	d0 = 0
bD:
	d7 = ak
	d8 = bn
	d9 = ak + d0<<2
	goto Z
bC:
	d0 = dV
	goto bD
aa:
	hE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = hE - eb
	ec = aj | eb
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto p
ae:
	hI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hI != bh {
		goto p
	}
	ed = H + 8
	goto af
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bu)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = hJ
	*(*int32)(unsafe.Add(a, uint32(bu)+40)) = 0
	ee = -1048576
	hK = *(*int32)(unsafe.Add(a, uint32(bu&ee)+32))
	ef = 40
	hL = 48
	hM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hK)+48)), base.Ui32(ef)))
	w = *(*int32)(unsafe.Add(a, uint32(s&ee)+32))
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	hO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+48)), base.Ui32(ef)))
	hP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	eg = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if uint32(hP) < uint32(eg) {
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(w)))
	hQ = *(*int32)(unsafe.Add(a, uint32(eh)+968))
	if hQ != 0 {
		goto c
	}
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+48))))
	ej = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if ej == -1 {
		goto bE
	}
	bv = ej
bF:
	if uint32(ei) < uint32(bv) {
		goto c
	}
	x = eh + 832
	hR = 5
	hS = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(hS+172)))
	hT = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+968))
	if hU != 0 {
		goto c
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	ek = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+2349)) = uint16(ek)
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+2348)) = uint8(el)
	*(*uint8)(unsafe.Add(a, uint32(x)+2351)) = uint8(ek)
	*(*int64)(unsafe.Add(a, uint32(x)+2340)) = base.I64_extend_i32_u(ei) | base.I64_extend_i32_u(bv)<<32
	if hV == el {
		goto bG
	}
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+2316)) = uint8(ic)
	id = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+3196))))
	if id != 99 {
		goto c
	}
bH:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+3196)), uint32(hR))
	ie = *(*int32)(unsafe.Add(a, uint32(x)))
	bB = *(*int32)(unsafe.Add(a, uint32(ie)+68))
	ig = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bB)+1260)), base.Ui32(int32(2))))
	ih = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bB)+1276)), uint32(ih))
	m.StepsLeft = b - 1
	Fn7353(m, bB)
	a = m.M
	b = m.StepsLeft
c:
	goto f
bE:
	bv = eg
	goto bF
bG:
	hW = *(*int32)(unsafe.Add(a, uint32(x)))
	bx = *(*int32)(unsafe.Add(a, uint32(hW)+68))
	if bx != bw {
		goto B
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+968))
	if hY&-2 == 2 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(hZ)+3668)) = uint8(em)
	al = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	h0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(al)+4020)), base.Ui32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(al)+944))
	if en == 0 {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(al)+940))
	eo = en << 2
	bz = eo - 4
	ep = 28
	if bz&ep != ep {
		goto bI
	}
	eu = by
bJ:
	if uint32(bz) < 28 {
		goto C
	}
	t = eu
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(t)))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(h2)+2316)) = uint8(y)
	h3 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*uint8)(unsafe.Add(a, uint32(h3)+2316)) = uint8(y)
	h4 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*uint8)(unsafe.Add(a, uint32(h4)+2316)) = uint8(y)
	h5 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*uint8)(unsafe.Add(a, uint32(h5)+2316)) = uint8(y)
	h6 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*uint8)(unsafe.Add(a, uint32(h6)+2316)) = uint8(y)
	h7 = *(*int32)(unsafe.Add(a, uint32(t+20)))
	*(*uint8)(unsafe.Add(a, uint32(h7)+2316)) = uint8(y)
	h8 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*uint8)(unsafe.Add(a, uint32(h8)+2316)) = uint8(y)
	h9 = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*uint8)(unsafe.Add(a, uint32(h9)+2316)) = uint8(y)
	ev = t + 32
	if ev != by+eo {
		t = ev
		goto bK
	}
C:
	ia = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(al)+4020)), base.Ui32(int32(1))))
	ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+3196))))
	if ib == 99 {
		goto bH
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bA = by
	eq = 0 - (int32(uint32(bz)>>2)+1)&7
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(h1)+2316)) = uint8(er)
	es = bA + 4
	et = eq + er
	if et != 0 {
		bA = es
		eq = et
		goto bL
	}
	eu = es
	goto bJ
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bC = l0 + 1104
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bC == ij {
		goto bM
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bE = l0 + 1128
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bE == ik {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto f
bM:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bD + 3936
	ew = *(*int32)(unsafe.Add(a, uint32(bD)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ew
	*(*int32)(unsafe.Add(a, uint32(ew))) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+3940)) = bC
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bF + 3816
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ex
	*(*int32)(unsafe.Add(a, uint32(ex))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF)+3820)) = bE
	goto bP
ak:
	an = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	ey = *(*int32)(unsafe.Add(a, uint32(an)))
	if 2 <= uint32(ey) {
		J = z
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(B) <= 1 {
		goto e
	}
	if ey == 1 {
		goto bQ
	}
	eA = *(*int32)(unsafe.Add(a, uint32(g)+2080))
	im = *(*int32)(unsafe.Add(a, uint32(g)+2076))
	bG = 32 - base.I32_wrap_i64(az)&255
	if uint32(eA+im) < uint32(int32(uint32(int32(3)<<(uint(bG)%32))>>2)) {
		C = an
		D = am
		E = B
		goto b
	}
	eB = 2
	eC = int32(1) << (uint(bG) % 32)
	if uint32(eA) < uint32(int32(uint32(eC)>>(uint(eB)%32))) {
		goto bR
	}
	eD = eC
bS:
	m.StepsLeft = b - 1
	in = Fn3768(m, Z, eD)
	a = m.M
	b = m.StepsLeft
	switch in - 1 {
	case 0:
		goto bT
	case 1:
		goto e
	default:
		C = an
		D = am
		E = B
		goto b
	}
bQ:
	il = *(*int32)(unsafe.Add(a, uint32(g)+2080))
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(g)+2080)) = il - ez
	C = an
	D = am
	E = B | ez
	goto b
bT:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2064)))
	eF = 32 - eE
	eG = *(*int32)(unsafe.Add(a, uint32(g)+2072))
	eH = int32(uint32(B) >> (uint(eE) % 32))
	eI = 2
	ao = eG + eH<<(uint(eI)%32)
	eJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(eJ) < uint32(eI) {
		goto bU
	}
	eL = -1
	eM = eH
	eN = ao
	bH = 1
	eO = eJ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO | bI
	eP = *(*int32)(unsafe.Add(a, uint32(g)+2072))
	bJ = (eM + bH) & int32(int64(eL<<(uint(eF)%32))^int64(eL))
	bK = eP + bJ<<2
	eQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(bI) < uint32(eQ) {
		eM = bJ
		eN = bK
		bH = bH + bI
		eO = eQ
		goto bV
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	eR = 2
	C = bK
	D = eP + int32(1)<<(uint(32-io)%32)<<(uint(eR)%32) + bJ<<(uint(eR)%32)
	E = B
	goto b
bR:
	eD = eB << (uint(bG) % 32)
	goto bS
bU:
	if eG != 0 {
		goto bW
	}
	eK = 0
bX:
	C = ao
	D = ao + eK<<2
	E = B
	goto b
bW:
	eK = int32(1) << (uint(eF) % 32)
	goto bX
ai:
	if eV != 0 {
		goto bY
	}
	eZ = 0
bZ:
	C = aq
	D = aq + eZ<<2
	E = ap
	goto b
bY:
	eZ = int32(1) << (uint(eU) % 32)
	goto bZ
}
func Fn5629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ed, b, ee, ef, aP, eg, aQ, bk, eh, ei, bl, ah, ej, ek, el, u int32
	var bm, em, bn, en, eo, ep, eq, er, es, l, aR, et, bo, eu, bp, bq int32
	var ev, ew, br, bs, ex, ey, I, t, ez, eA, eB, bt, eC, aS, eD, eE int32
	var d, bu, ai, A, bv, bw, aj, eF, bx, eG, ak, by, eH, eI, bz, S int32
	var bA, eJ, eK, bB, v, e, aT, eL, bC, eM, eN, bD, T, eO, eP, bE int32
	var eQ, bF, eR, eS, eT, bG, al, J, o, eU, eV, eW, bH, aU, am, bI int32
	var bJ, bK, aV, aW, eX, bL, eY, eZ, e0, bM, bN, e1, e2, B, bO, an int32
	var e3, e4, e5, bP, e6, e7, e8, e9, bQ, fa, fb, fc, w, f, aX, fd int32
	var bR, fe, ff, bS, U, fg, fh, bT, fi, bU, fj, fk, fl, bV, ao, K int32
	var p, fm, fn, fo, bW, aY, ap, bX, bY, bZ, aZ, a0, fp, b0, fq, fr int32
	var fs, b1, b2, ft, fu, C, b3, aq, fv, fw, fx, b4, fy, fz, fA, fB int32
	var b5, fC, fD, fE, b6, g, fF, D, a1, fG, b7, fH, fI, b8, V, fJ int32
	var fK, b9, fL, ca, fM, fN, fO, cb, ar, L, q, fP, fQ, fR, cc, a2 int32
	var as, cd, ce, cf, a3, a4, fS, cg, fT, fU, fV, ch, ci, fW, fX, E int32
	var cj, at, fY, fZ, f0, ck, f1, f2, f3, f4, cl, f5, f6, f7, f8, cm int32
	var au, f9, ga, gb, cn, gc, gd, ge, gf, co, gg, gh, gi, j, gj, x int32
	var cp, av, W, aw, cq, a5, gk, cr, cs, ct, ax, a6, cu, gl, gm, cv int32
	var Q, gn, gp, cw, gq, gr, cx, gs, gt, gu, gv, gw, cy, gx, gy, cz int32
	var cA, cB, cC, gz, gA, X, cD, ay, gB, gC, gD, cE, gE, gF, gG, gH int32
	var cF, gI, gJ, gK, gL, gM, gN, gO, cG, n, N, cH, gP, gQ, cI, gR int32
	var gS, a7, cJ, cK, a8, cL, cM, cN, gT, gU, cO, gV, gW, cP, gX, cQ int32
	var a9, gY, cR, gZ, az, cS, aA, g0, g1, g2, cT, g3, g4, g5, g6, cU int32
	var g7, g8, g9, cV, Y, cW, ha, hb, hc, cX, hd, he, hf, hg, cY, hh int32
	var hi, hj, cZ, Z, c0, hk, hl, hm, c1, hn, ho, hp, hq, c2, hr, hs int32
	var ht, y, h, ba, hu, c3, hv, hw, c4, aa, hx, hy, c5, hz, c6, hA int32
	var hB, hC, c7, aB, O, r, hD, hE, hF, c8, bb, aC, c9, da, db, bc int32
	var bd, hG, dc, hH, hI, hJ, dd, de, hK, hL, F, df, aD, hM, hN, hO int32
	var dg, hP, hQ, hR, hS, dh, hT, hU, hV, di, ab, dj, hW, hX, hY, dk int32
	var hZ, h0, h1, h2, dl, h3, h4, h5, i, h6, G, be, h7, dm, h8, h9 int32
	var dn, ac, ia, ib, do, ic, dp, id, ie, ig, dq, aE, P, s, ih, ii int32
	var ij, dr, bf, aF, ds, dt, du, bg, bh, ik, dv, il, im, in, dw, dx int32
	var io, ip, H, dy, aG, iq, ir, is, dz, it, iu, iv, iw, dA, ix, iy int32
	var iz, iA, dB, aH, iB, iC, iD, dC, iE, iF, iG, iH, dD, iI, iJ, iK int32
	var k, iL, z, dE, aI, ad, aJ, dF, bi, iM, dG, dH, dI, aK, bj, dJ int32
	var iN, iO, dK, R, iP, iQ, dL, iR, iS, dM, iT, iU, iV, iW, iX, dN int32
	var iY, iZ, dO, dP, dQ, dR, i0, i1, ae, i2, dS, aL, i3, i4, i5, dT int32
	var i6, i7, i8, i9, dU, ja, jb, jc, dV, jd, af, dW, je, jf, jg, dX int32
	var jh, ji, jj, jk, dY, jl, jm, jn, jo, jp, jq, aM, jr, js, jt, dZ int32
	var d0, ju, jv, jw, jx, ag, jy, d1, d2, jz, d3, jA, jB, jC, aN, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, aO, jN, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec int64
	ed = m.G0
	b = ed - 176
	m.G0 = b
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ee != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	switch jN - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
j:
	m.G0 = b + 176
	m.StepsLeft = c
	return aO
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25487524
	jL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jM
	aO = 1
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0 + 12
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eC
	m.StepsLeft = c - 1
	aS = Fn5631(m, l0, l1, b+172, 1, b+35)
	a = m.M
	c = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	if aS == 0 {
		goto o
	}
	d = b + 40
	bu = 24
	ai = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	A = l0 + bu
	bv = aS
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(bv - -64)))
	if d7&-4294967296 == -498216206336 {
		goto E
	}
	bw = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	m.StepsLeft = c - 1
	aj = Fn5631(m, l0, l1, b+bu, 1, b+7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	switch eh {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		aM = aj
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(jr)
	if aM != 0 {
		bv = aM
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25487524
	js = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if dZ == d0 {
		goto K
	}
	if 1073741823 <= uint32(dZ-d0) {
		goto L
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jA == 1 {
		goto M
	}
	m.StepsLeft = c - 1
	jC = Fn5138(m, b+36, d3, 0)
	a = m.M
	c = m.StepsLeft
	aN = jC
r:
	if aN == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN
	aO = 1
	goto i
A:
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25954168
	ef = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(ef)
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 343597383688
	aP = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 | 1
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = eg
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if bk != 0 {
		aQ = bk
		goto N
	}
	eh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[321])))))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25487524
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ei
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah == bl {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ah)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el == 25488168 {
		goto O
	}
	u = ah
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if em&48 != 0 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if en != 25437567 {
		goto R
	}
	eo = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+672))
	eq = *(*int32)(unsafe.Add(a, uint32(bm)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if ep == er {
		goto S
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+9)))
	if es != 0 {
		I = 0
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if l == 0 {
		I = l
		goto h
	}
	aR = l & -1048576
	et = *(*int32)(unsafe.Add(a, uint32(aR)))
	if et != 0 {
		I = l
		goto h
	}
	bo = aR - -64
	eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo+int32(uint32(l)>>6)&16380-256)))))
	bp = int32(uint32(l) >> 3)
	if int32(uint32(eu)>>(uint(bp)%32))&1 != 0 {
		I = l
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aR)+32))
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)+8))))
	if ev != 0 {
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if ew == 1 {
		I = l
		goto h
	}
	br = 1
	bs = bp&131071 + br
	ex = 0
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo+int32(uint32(bs)>>3)&32764-256)))))
	if int32(uint32(ey)>>(uint(bs)%32))&br == ex {
		I = l
		goto h
	}
	m.StepsLeft = c - 1
	Fn3593(m, l)
	a = m.M
	c = m.StepsLeft
	I = l
h:
	t = I
k:
	if t != 0 {
		goto U
	}
V:
	if t != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto o
O:
	bt = ah
	goto q
Q:
	t = u
	goto k
R:
	t = u
	goto k
S:
	t = u
	goto k
T:
	m.StepsLeft = c - 1
	Fn3537(m, l)
	a = m.M
	c = m.StepsLeft
	t = l
	goto k
U:
	if t != u {
		u = t
		goto P
	}
	goto V
W:
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 25488168 {
		bt = t
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aO = 0
	goto i
a:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25487524
	jH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jI
	goto s
b:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jE
	goto a
E:
	bw = base.I32_wrap_i64(d7)
	goto F
l:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = jq
	goto J
I:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8597843
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eb = *(*int64)(unsafe.Add(a, uint32(gO+48)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b + 164
	if eb&-4294967296 != -532575944704 {
		goto X
	}
	cG = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	n = b + 36
	N = 4
	cH = b + 40
	gP = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if gP == 1 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(gU) < uint32(cO+N) {
		goto aa
	}
	cP = cO
ab:
	gX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = gX + cP<<1
	a9 = cQ
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gY = 32
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(gY)
	cR = a9 + 2
	if uint32(cR) < uint32(cQ+8) {
		a9 = cR
		goto ac
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gZ + N
	az = 1
p:
	if az == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g0 == 1 {
		goto ad
	}
	if aA == cS {
		goto ae
	}
	cU = aA
af:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g8 = 97
	*(*uint16)(unsafe.Add(a, uint32(g7+cU<<1))) = uint16(g8)
ag:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cV = 1
	Y = g9 + cV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ha == cV {
		goto ah
	}
	if Y == cW {
		goto ai
	}
	cY = Y
aj:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hi = 116
	*(*uint16)(unsafe.Add(a, uint32(hh+cY<<1))) = uint16(hi)
ak:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cZ = 1
	Z = hj + cZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hk == cZ {
		goto al
	}
	if Z == c0 {
		goto am
	}
	c2 = Z
an:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hs = 32
	*(*uint16)(unsafe.Add(a, uint32(hr+c2<<1))) = uint16(hs)
ao:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ht + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y != 0 {
		goto ap
	}
aq:
	i = b + 36
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(h6+16)))
	be = b + 40
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if h7 != 1 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)))
	if dm&1024 != 0 {
		goto ar
	}
	m.StepsLeft = c - 1
	ie = Fn5134(m, i)
	a = m.M
	c = m.StepsLeft
	if ie != 0 {
		goto t
	}
	H = 0
c:
	if H == 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iq == 1 {
		goto as
	}
	if aG == dy {
		goto at
	}
	dA = aG
au:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iy = 58
	*(*uint16)(unsafe.Add(a, uint32(ix+dA<<1))) = uint16(iy)
av:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz + 1
	m.StepsLeft = c - 1
	iA = Fn5645(m, b+36, ai)
	a = m.M
	c = m.StepsLeft
	if iA == 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iB == 1 {
		goto aw
	}
	if aH == dB {
		goto ax
	}
	dD = aH
ay:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iJ = 58
	*(*uint16)(unsafe.Add(a, uint32(iI+dD<<1))) = uint16(iJ)
az:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iK + 1
	k = b + 36
	iL = m.G0
	z = iL - 16
	m.G0 = z
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	ec = *(*int64)(unsafe.Add(a, uint32(dE+40)))
	if base.B2i32(ec&2147483648 == 0) == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = ec&2147483647 | -541165879296
	m.StepsLeft = c - 1
	i1 = Fn1798(m, z, k)
	a = m.M
	c = m.StepsLeft
	ae = i1
m:
	m.G0 = z + 16
	if ae == 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if i2 != 0 {
		goto aB
	}
	if aj == 0 {
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = jd
aC:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	je = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if je == 1 {
		goto aD
	}
	if af == dW {
		goto aE
	}
	dY = af
aF:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jm = 10
	*(*uint16)(unsafe.Add(a, uint32(jl+dY<<1))) = uint16(jm)
aG:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jn + 1
	goto l
G:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d8 = *(*int64)(unsafe.Add(a, uint32(bx+56)))
	eG = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	if d8&-4294967296 != -532575944704 {
		goto aH
	}
	ak = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	by = 0
	if ak|base.B2i32(eF&1 == by) == by {
		goto aJ
	}
	S = ak
aK:
	d9 = *(*int64)(unsafe.Add(a, uint32(bx+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = b + 152
	if d9&-4294967296 != -532575944704 {
		goto aL
	}
	bA = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 164
	if S != 0 {
		goto aN
	}
aO:
	w = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if w != 0 {
		goto aP
	}
aQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fv == 1 {
		goto aR
	}
	if b3 == aq {
		goto aS
	}
	b5 = aq
aT:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fD = 64
	*(*uint16)(unsafe.Add(a, uint32(fC+b5<<1))) = uint16(fD)
aU:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + b6
	g = b + 36
	fF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(fF+16)))
	a1 = b + 40
	fG = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if fG != b6 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b7&1024 != 0 {
		goto aV
	}
	m.StepsLeft = c - 1
	fN = Fn5134(m, g)
	a = m.M
	c = m.StepsLeft
	if fN != 0 {
		goto u
	}
	E = 0
d:
	if E == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fY == 1 {
		goto aW
	}
	if cj == at {
		goto aX
	}
	cl = at
aY:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f6 = 58
	*(*uint16)(unsafe.Add(a, uint32(f5+cl<<1))) = uint16(f6)
aZ:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f7 + 1
	m.StepsLeft = c - 1
	f8 = Fn5645(m, b+36, ai)
	a = m.M
	c = m.StepsLeft
	if f8 == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if f9 == 1 {
		goto a0
	}
	if cm == au {
		goto a1
	}
	co = au
a2:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gh = 58
	*(*uint16)(unsafe.Add(a, uint32(gg+co<<1))) = uint16(gh)
a3:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi + 1
	j = b + 36
	gj = m.G0
	x = gj - 16
	m.G0 = x
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	ea = *(*int64)(unsafe.Add(a, uint32(cp+40)))
	if base.B2i32(ea&2147483648 == 0) == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = ea&2147483647 | -541165879296
	m.StepsLeft = c - 1
	gA = Fn1798(m, x, j)
	a = m.M
	c = m.StepsLeft
	X = gA
n:
	m.G0 = x + 16
	if X == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gB == 1 {
		goto a5
	}
	if cD == ay {
		goto a6
	}
	cF = ay
a7:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gJ = 10
	*(*uint16)(unsafe.Add(a, uint32(gI+cF<<1))) = uint16(gJ)
a8:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gK + 1
	gL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM
	goto l
aH:
	ak = base.I32_wrap_i64(d8)
	goto aI
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[322])))
	bz = *(*int32)(unsafe.Add(a, uint32(eI)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	S = bz
	goto aK
aL:
	bA = base.I32_wrap_i64(d9)
	goto aM
aN:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if eJ&16 == 0 {
		goto a9
	}
	v = S
ba:
	e = b + 36
	aT = b + 40
	eL = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if eL != 1 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if bC&1024 != 0 {
		goto bb
	}
	m.StepsLeft = c - 1
	eS = Fn5134(m, e)
	a = m.M
	c = m.StepsLeft
	if eS != 0 {
		goto v
	}
	B = 0
e:
	if B == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e3 == 1 {
		goto bc
	}
	if bO == an {
		goto bd
	}
	bQ = an
be:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fb = 42
	*(*uint16)(unsafe.Add(a, uint32(fa+bQ<<1))) = uint16(fb)
bf:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc + 1
	goto aO
a9:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	bB = Fn5955(m, S, eK)
	a = m.M
	c = m.StepsLeft
	if bB == 0 {
		goto b
	}
	v = bB
	goto ba
v:
	eT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG&64 != 0 {
		goto bg
	}
	al = eT
bh:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bG&1024 != 0 {
		goto bi
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(eY) < uint32(o+J) {
		goto bj
	}
	bM = J
bk:
	bN = o << 1
	if bN != 0 {
		goto bl
	}
bm:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e2 + o
bn:
	B = 1
	goto e
bb:
	eM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(eN) < uint32(bD+T) {
		goto bo
	}
	bE = bD
bp:
	if T != 0 {
		goto bq
	}
br:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eR + T
	B = 1
	goto e
bo:
	m.StepsLeft = c - 1
	eO = Fn1105(m, aT, T)
	a = m.M
	c = m.StepsLeft
	if eO != 0 {
		eP = *(*int32)(unsafe.Add(a, uint32(e)+16))
		bE = eP
		goto bp
	}
	B = 0
	goto e
bq:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bC&64 != 0 {
		goto bs
	}
	bF = eM
bt:
	base.MemoryCopy(m, eQ+bE, bF, T)
	goto br
bs:
	bF = v + 8
	goto bt
bg:
	al = v + 8
	goto bh
bu:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(eU-J) < uint32(o) {
		goto bv
	}
	bH = J
bw:
	aU = bH + o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	if uint32(aU) < uint32(J) {
		goto bu
	}
	if al != 0 {
		goto bx
	}
	am = 1
by:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bI != 0 {
		goto bz
	}
	bJ = 2
bA:
	bK = J<<1 + bJ
	if uint32(o) <= 15 {
		goto bB
	}
	m.StepsLeft = c - 1
	Fn315(m, am, o, bK, aU-J)
	a = m.M
	c = m.StepsLeft
	B = 1
	goto e
bv:
	m.StepsLeft = c - 1
	eV = Fn1106(m, aT, o)
	a = m.M
	c = m.StepsLeft
	if eV != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(e)+16))
		bH = eW
		goto bw
	}
	B = 0
	goto e
bx:
	am = al
	goto by
bz:
	bJ = bI
	goto bA
bB:
	if o == 0 {
		goto bC
	}
	aV = bK
	aW = am
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(eX)
	bL = aW + 1
	if uint32(bL) < uint32(am+o) {
		aV = aV + 2
		aW = bL
		goto bD
	}
	goto bn
bC:
	B = 1
	goto e
bj:
	m.StepsLeft = c - 1
	eZ = Fn1106(m, aT, o)
	a = m.M
	c = m.StepsLeft
	if eZ != 0 {
		e0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
		bM = e0
		goto bk
	}
	B = 0
	goto e
bl:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, e1+bM<<1, al, bN)
	goto bm
bc:
	if bO == an {
		goto bE
	}
	bP = an
bF:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e7 = 42
	*(*uint8)(unsafe.Add(a, uint32(bP+e6))) = uint8(e7)
	goto bf
bE:
	m.StepsLeft = c - 1
	e4 = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if e4 == 0 {
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bP = e5
	goto bF
bd:
	m.StepsLeft = c - 1
	e8 = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if e8 == 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQ = e9
	goto be
aP:
	f = b + 36
	aX = b + 40
	fd = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if fd != 1 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if bR&1024 != 0 {
		goto bG
	}
	m.StepsLeft = c - 1
	fk = Fn5134(m, f)
	a = m.M
	c = m.StepsLeft
	if fk != 0 {
		goto w
	}
	C = 0
f:
	if C == 0 {
		goto b
	}
	goto aQ
w:
	fl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if bV&64 != 0 {
		goto bH
	}
	ao = fl
bI:
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bV&1024 != 0 {
		goto bJ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(fq) < uint32(p+K) {
		goto bK
	}
	b1 = K
bL:
	b2 = p << 1
	if b2 != 0 {
		goto bM
	}
bN:
	fu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fu + p
bO:
	C = 1
	goto f
bG:
	fe = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(ff) < uint32(bS+U) {
		goto bP
	}
	bT = bS
bQ:
	if U != 0 {
		goto bR
	}
bS:
	fj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fj + U
	C = 1
	goto f
bP:
	m.StepsLeft = c - 1
	fg = Fn1105(m, aX, U)
	a = m.M
	c = m.StepsLeft
	if fg != 0 {
		fh = *(*int32)(unsafe.Add(a, uint32(f)+16))
		bT = fh
		goto bQ
	}
	C = 0
	goto f
bR:
	fi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bR&64 != 0 {
		goto bT
	}
	bU = fe
bU:
	base.MemoryCopy(m, fi+bT, bU, U)
	goto bS
bT:
	bU = w + 8
	goto bU
bH:
	ao = w + 8
	goto bI
bV:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(fm-K) < uint32(p) {
		goto bW
	}
	bW = K
bX:
	aY = bW + p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	if uint32(aY) < uint32(K) {
		goto bV
	}
	if ao != 0 {
		goto bY
	}
	ap = 1
bZ:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bX != 0 {
		goto b0
	}
	bY = 2
b1:
	bZ = K<<1 + bY
	if uint32(p) <= 15 {
		goto b2
	}
	m.StepsLeft = c - 1
	Fn315(m, ap, p, bZ, aY-K)
	a = m.M
	c = m.StepsLeft
	C = 1
	goto f
bW:
	m.StepsLeft = c - 1
	fn = Fn1106(m, aX, p)
	a = m.M
	c = m.StepsLeft
	if fn != 0 {
		fo = *(*int32)(unsafe.Add(a, uint32(f)+16))
		bW = fo
		goto bX
	}
	C = 0
	goto f
bY:
	ap = ao
	goto bZ
b0:
	bY = bX
	goto b1
b2:
	if p == 0 {
		goto b3
	}
	aZ = bZ
	a0 = ap
b4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(fp)
	b0 = a0 + 1
	if uint32(b0) < uint32(ap+p) {
		aZ = aZ + 2
		a0 = b0
		goto b4
	}
	goto bO
b3:
	C = 1
	goto f
bK:
	m.StepsLeft = c - 1
	fr = Fn1106(m, aX, p)
	a = m.M
	c = m.StepsLeft
	if fr != 0 {
		fs = *(*int32)(unsafe.Add(a, uint32(f)+16))
		b1 = fs
		goto bL
	}
	C = 0
	goto f
bM:
	ft = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ft+b1<<1, ao, b2)
	goto bN
aR:
	if b3 == aq {
		goto b5
	}
	b4 = aq
b6:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fz = 64
	*(*uint8)(unsafe.Add(a, uint32(b4+fy))) = uint8(fz)
	goto aU
b5:
	m.StepsLeft = c - 1
	fw = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if fw == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b4 = fx
	goto b6
aS:
	m.StepsLeft = c - 1
	fA = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if fA == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b5 = fB
	goto aT
u:
	fO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if cb&64 != 0 {
		goto b7
	}
	ar = fO
b8:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cb&1024 != 0 {
		goto b9
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fT) < uint32(q+L) {
		goto ca
	}
	ch = L
cb:
	ci = q << 1
	if ci != 0 {
		goto cc
	}
cd:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fX + q
ce:
	E = 1
	goto d
aV:
	fH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(fI) < uint32(b8+V) {
		goto cf
	}
	b9 = b8
cg:
	if V != 0 {
		goto ch
	}
ci:
	fM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fM + V
	E = 1
	goto d
cf:
	m.StepsLeft = c - 1
	fJ = Fn1105(m, a1, V)
	a = m.M
	c = m.StepsLeft
	if fJ != 0 {
		fK = *(*int32)(unsafe.Add(a, uint32(g)+16))
		b9 = fK
		goto cg
	}
	E = 0
	goto d
ch:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b7&64 != 0 {
		goto cj
	}
	ca = fH
ck:
	base.MemoryCopy(m, fL+b9, ca, V)
	goto ci
cj:
	ca = D + 8
	goto ck
b7:
	ar = D + 8
	goto b8
cl:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	fP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fP-L) < uint32(q) {
		goto cm
	}
	cc = L
cn:
	a2 = cc + q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a2
	if uint32(a2) < uint32(L) {
		goto cl
	}
	if ar != 0 {
		goto co
	}
	as = 1
cp:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cd != 0 {
		goto cq
	}
	ce = 2
cr:
	cf = L<<1 + ce
	if uint32(q) <= 15 {
		goto cs
	}
	m.StepsLeft = c - 1
	Fn315(m, as, q, cf, a2-L)
	a = m.M
	c = m.StepsLeft
	E = 1
	goto d
cm:
	m.StepsLeft = c - 1
	fQ = Fn1106(m, a1, q)
	a = m.M
	c = m.StepsLeft
	if fQ != 0 {
		fR = *(*int32)(unsafe.Add(a, uint32(g)+16))
		cc = fR
		goto cn
	}
	E = 0
	goto d
co:
	as = ar
	goto cp
cq:
	ce = cd
	goto cr
cs:
	if q == 0 {
		goto ct
	}
	a3 = cf
	a4 = as
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(fS)
	cg = a4 + 1
	if uint32(cg) < uint32(as+q) {
		a3 = a3 + 2
		a4 = cg
		goto cu
	}
	goto ce
ct:
	E = 1
	goto d
ca:
	m.StepsLeft = c - 1
	fU = Fn1106(m, a1, q)
	a = m.M
	c = m.StepsLeft
	if fU != 0 {
		fV = *(*int32)(unsafe.Add(a, uint32(g)+16))
		ch = fV
		goto cb
	}
	E = 0
	goto d
cc:
	fW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, fW+ch<<1, ar, ci)
	goto cd
aW:
	if cj == at {
		goto cv
	}
	ck = at
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f2 = 58
	*(*uint8)(unsafe.Add(a, uint32(ck+f1))) = uint8(f2)
	goto aZ
cv:
	m.StepsLeft = c - 1
	fZ = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if fZ == 0 {
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ck = f0
	goto cw
aX:
	m.StepsLeft = c - 1
	f3 = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if f3 == 0 {
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cl = f4
	goto aY
a0:
	if cm == au {
		goto cx
	}
	cn = au
cy:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gd = 58
	*(*uint8)(unsafe.Add(a, uint32(cn+gc))) = uint8(gd)
	goto a3
cx:
	m.StepsLeft = c - 1
	ga = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if ga == 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cn = gb
	goto cy
a1:
	m.StepsLeft = c - 1
	ge = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if ge == 0 {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	co = gf
	goto a2
cz:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(cp+32)))
	W = x + int32(uint32(35-base.I32_clz(av|1))>>2)
	if uint32(av) < 257 {
		goto cA
	}
	aw = av
	cq = W
cB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = cq - 2
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1&510)+uint32(_consts[323]))))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(gk)
	cr = int32(uint32(aw) >> 8)
	if 65791 < uint32(aw) {
		aw = cr
		cq = a5
		goto cB
	}
	cs = cr
	ct = a5
cC:
	ax = cs
	a6 = ct - 1
cD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cu = 15
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ax&cu)+uint32(_consts[324]))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(gl)
	if uint32(cu) < uint32(ax) {
		ax = int32(uint32(ax) >> 4)
		a6 = a6 - 1
		goto cD
	}
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(gm)
	cv = b + 40
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if gn == 1 {
		goto cE
	}
	gw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(gw-Q) <= 1 {
		goto cF
	}
	cz = Q
cG:
	cA = cz + 2
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cA
	if uint32(cA) < uint32(Q) {
		goto cz
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cB != 0 {
		goto cH
	}
	cC = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(Q<<1+cC))) = 7864368
	m.StepsLeft = c - 1
	gz = Fn1520(m, j, x, W)
	a = m.M
	c = m.StepsLeft
	X = gz
	goto n
cA:
	cs = av
	ct = W
	goto cC
cE:
	gp = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(gp) < uint32(Q+2) {
		goto cJ
	}
	cx = Q
cK:
	gs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gt = 30768
	*(*uint16)(unsafe.Add(a, uint32(cx+gs))) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = gu + 2
	m.StepsLeft = c - 1
	gv = Fn1520(m, j, x, W)
	a = m.M
	c = m.StepsLeft
	X = gv
	goto n
cJ:
	cw = 0
	m.StepsLeft = c - 1
	gq = Fn1105(m, cv, 2)
	a = m.M
	c = m.StepsLeft
	if gq == cw {
		X = cw
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cx = gr
	goto cK
cF:
	cy = 0
	m.StepsLeft = c - 1
	gx = Fn1106(m, cv, 2)
	a = m.M
	c = m.StepsLeft
	if gx == cy {
		X = cy
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cz = gy
	goto cG
cH:
	cC = cB
	goto cI
a5:
	if cD == ay {
		goto cL
	}
	cE = ay
cM:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gF = 10
	*(*uint8)(unsafe.Add(a, uint32(cE+gE))) = uint8(gF)
	goto a8
cL:
	m.StepsLeft = c - 1
	gC = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if gC == 0 {
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cE = gD
	goto cM
a6:
	m.StepsLeft = c - 1
	gG = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if gG == 0 {
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cF = gH
	goto a7
X:
	cG = base.I32_wrap_i64(eb)
	goto Y
Z:
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(gQ) < uint32(cI+N) {
		goto cN
	}
	a7 = cI
cO:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = cJ + (N + a7)
	a8 = a7 + cJ
	cL = a8 + 1
	if uint32(cL) < uint32(cK) {
		goto cP
	}
	cM = cL
cQ:
	cN = cM - a8
	if cN != 0 {
		goto cR
	}
cS:
	gT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gT + N
	az = 1
	goto p
cN:
	m.StepsLeft = c - 1
	gR = Fn1105(m, cH, N)
	a = m.M
	c = m.StepsLeft
	if gR != 0 {
		gS = *(*int32)(unsafe.Add(a, uint32(n)+16))
		a7 = gS
		goto cO
	}
	az = 0
	goto p
cP:
	cM = cK
	goto cQ
cR:
	base.MemoryFill(m, a8, int32(32), cN)
	goto cS
aa:
	m.StepsLeft = c - 1
	gV = Fn1106(m, cH, N)
	a = m.M
	c = m.StepsLeft
	if gV != 0 {
		gW = *(*int32)(unsafe.Add(a, uint32(n)+16))
		cP = gW
		goto ab
	}
	az = 0
	goto p
ad:
	if aA == cS {
		goto cT
	}
	cT = aA
cU:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g4 = 97
	*(*uint8)(unsafe.Add(a, uint32(cT+g3))) = uint8(g4)
	goto ag
cT:
	m.StepsLeft = c - 1
	g1 = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if g1 == 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cT = g2
	goto cU
ae:
	m.StepsLeft = c - 1
	g5 = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if g5 == 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cU = g6
	goto af
ah:
	if Y == cW {
		goto cV
	}
	cX = Y
cW:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	he = 116
	*(*uint8)(unsafe.Add(a, uint32(cX+hd))) = uint8(he)
	goto ak
cV:
	m.StepsLeft = c - 1
	hb = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hb == 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cX = hc
	goto cW
ai:
	m.StepsLeft = c - 1
	hf = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hf == 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cY = hg
	goto aj
al:
	if Z == c0 {
		goto cX
	}
	c1 = Z
cY:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ho = 32
	*(*uint8)(unsafe.Add(a, uint32(c1+hn))) = uint8(ho)
	goto ao
cX:
	m.StepsLeft = c - 1
	hl = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hl == 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c1 = hm
	goto cY
am:
	m.StepsLeft = c - 1
	hp = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hp == 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c2 = hq
	goto an
ap:
	h = b + 36
	ba = b + 40
	hu = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if hu != 1 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c3&1024 != 0 {
		goto cZ
	}
	m.StepsLeft = c - 1
	hB = Fn5134(m, h)
	a = m.M
	c = m.StepsLeft
	if hB != 0 {
		goto x
	}
	F = 0
g:
	if F == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hM == 1 {
		goto c0
	}
	if aD == df {
		goto c1
	}
	dh = aD
c2:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hU = 32
	*(*uint16)(unsafe.Add(a, uint32(hT+dh<<1))) = uint16(hU)
c3:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	di = 1
	ab = hV + di
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hW == di {
		goto c4
	}
	if ab == dj {
		goto c5
	}
	dl = ab
c6:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h4 = 40
	*(*uint16)(unsafe.Add(a, uint32(h3+dl<<1))) = uint16(h4)
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + 1
	goto aq
x:
	hC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c7&64 != 0 {
		goto c8
	}
	aB = hC
c9:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if c7&1024 != 0 {
		goto da
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(hH) < uint32(r+O) {
		goto db
	}
	dd = O
dc:
	de = r << 1
	if de != 0 {
		goto dd
	}
de:
	hL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hL + r
df:
	F = 1
	goto g
cZ:
	hv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(hw) < uint32(c4+aa) {
		goto dg
	}
	c5 = c4
dh:
	if aa != 0 {
		goto di
	}
dj:
	hA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hA + aa
	F = 1
	goto g
dg:
	m.StepsLeft = c - 1
	hx = Fn1105(m, ba, aa)
	a = m.M
	c = m.StepsLeft
	if hx != 0 {
		hy = *(*int32)(unsafe.Add(a, uint32(h)+16))
		c5 = hy
		goto dh
	}
	F = 0
	goto g
di:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c3&64 != 0 {
		goto dk
	}
	c6 = hv
dl:
	base.MemoryCopy(m, hz+c5, c6, aa)
	goto dj
dk:
	c6 = y + 8
	goto dl
c8:
	aB = y + 8
	goto c9
dm:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
da:
	hD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(hD-O) < uint32(r) {
		goto dn
	}
	c8 = O
do:
	bb = c8 + r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bb
	if uint32(bb) < uint32(O) {
		goto dm
	}
	if aB != 0 {
		goto dp
	}
	aC = 1
dq:
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c9 != 0 {
		goto dr
	}
	da = 2
ds:
	db = O<<1 + da
	if uint32(r) <= 15 {
		goto dt
	}
	m.StepsLeft = c - 1
	Fn315(m, aC, r, db, bb-O)
	a = m.M
	c = m.StepsLeft
	F = 1
	goto g
dn:
	m.StepsLeft = c - 1
	hE = Fn1106(m, ba, r)
	a = m.M
	c = m.StepsLeft
	if hE != 0 {
		hF = *(*int32)(unsafe.Add(a, uint32(h)+16))
		c8 = hF
		goto do
	}
	F = 0
	goto g
dp:
	aC = aB
	goto dq
dr:
	da = c9
	goto ds
dt:
	if r == 0 {
		goto du
	}
	bc = db
	bd = aC
dv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(hG)
	dc = bd + 1
	if uint32(dc) < uint32(aC+r) {
		bc = bc + 2
		bd = dc
		goto dv
	}
	goto df
du:
	F = 1
	goto g
db:
	m.StepsLeft = c - 1
	hI = Fn1106(m, ba, r)
	a = m.M
	c = m.StepsLeft
	if hI != 0 {
		hJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
		dd = hJ
		goto dc
	}
	F = 0
	goto g
dd:
	hK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, hK+dd<<1, aB, de)
	goto de
c0:
	if aD == df {
		goto dw
	}
	dg = aD
dx:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hQ = 32
	*(*uint8)(unsafe.Add(a, uint32(dg+hP))) = uint8(hQ)
	goto c3
dw:
	m.StepsLeft = c - 1
	hN = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hN == 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dg = hO
	goto dx
c1:
	m.StepsLeft = c - 1
	hR = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hR == 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dh = hS
	goto c2
c4:
	if ab == dj {
		goto dy
	}
	dk = ab
dz:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h0 = 40
	*(*uint8)(unsafe.Add(a, uint32(dk+hZ))) = uint8(h0)
	goto c7
dy:
	m.StepsLeft = c - 1
	hX = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if hX == 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dk = hY
	goto dz
c5:
	m.StepsLeft = c - 1
	h1 = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if h1 == 0 {
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dl = h2
	goto c6
t:
	ig = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if dq&64 != 0 {
		goto dA
	}
	aE = ig
dB:
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dq&1024 != 0 {
		goto dC
	}
	il = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(il) < uint32(s+P) {
		goto dD
	}
	dw = P
dE:
	dx = s << 1
	if dx != 0 {
		goto dF
	}
dG:
	ip = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ip + s
dH:
	H = 1
	goto c
ar:
	h8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(h9) < uint32(dn+ac) {
		goto dI
	}
	do = dn
dJ:
	if ac != 0 {
		goto dK
	}
dL:
	id = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = id + ac
	H = 1
	goto c
dI:
	m.StepsLeft = c - 1
	ia = Fn1105(m, be, ac)
	a = m.M
	c = m.StepsLeft
	if ia != 0 {
		ib = *(*int32)(unsafe.Add(a, uint32(i)+16))
		do = ib
		goto dJ
	}
	H = 0
	goto c
dK:
	ic = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dm&64 != 0 {
		goto dM
	}
	dp = h8
dN:
	base.MemoryCopy(m, ic+do, dp, ac)
	goto dL
dM:
	dp = G + 8
	goto dN
dA:
	aE = G + 8
	goto dB
dO:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	ih = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(ih-P) < uint32(s) {
		goto dP
	}
	dr = P
dQ:
	bf = dr + s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bf
	if uint32(bf) < uint32(P) {
		goto dO
	}
	if aE != 0 {
		goto dR
	}
	aF = 1
dS:
	ds = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ds != 0 {
		goto dT
	}
	dt = 2
dU:
	du = P<<1 + dt
	if uint32(s) <= 15 {
		goto dV
	}
	m.StepsLeft = c - 1
	Fn315(m, aF, s, du, bf-P)
	a = m.M
	c = m.StepsLeft
	H = 1
	goto c
dP:
	m.StepsLeft = c - 1
	ii = Fn1106(m, be, s)
	a = m.M
	c = m.StepsLeft
	if ii != 0 {
		ij = *(*int32)(unsafe.Add(a, uint32(i)+16))
		dr = ij
		goto dQ
	}
	H = 0
	goto c
dR:
	aF = aE
	goto dS
dT:
	dt = ds
	goto dU
dV:
	if s == 0 {
		goto dW
	}
	bg = du
	bh = aF
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(ik)
	dv = bh + 1
	if uint32(dv) < uint32(aF+s) {
		bg = bg + 2
		bh = dv
		goto dX
	}
	goto dH
dW:
	H = 1
	goto c
dD:
	m.StepsLeft = c - 1
	im = Fn1106(m, be, s)
	a = m.M
	c = m.StepsLeft
	if im != 0 {
		in = *(*int32)(unsafe.Add(a, uint32(i)+16))
		dw = in
		goto dE
	}
	H = 0
	goto c
dF:
	io = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, io+dw<<1, aE, dx)
	goto dG
as:
	if aG == dy {
		goto dY
	}
	dz = aG
dZ:
	it = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iu = 58
	*(*uint8)(unsafe.Add(a, uint32(dz+it))) = uint8(iu)
	goto av
dY:
	m.StepsLeft = c - 1
	ir = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if ir == 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dz = is
	goto dZ
at:
	m.StepsLeft = c - 1
	iv = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if iv == 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dA = iw
	goto au
aw:
	if aH == dB {
		goto d0
	}
	dC = aH
d1:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iF = 58
	*(*uint8)(unsafe.Add(a, uint32(dC+iE))) = uint8(iF)
	goto az
d0:
	m.StepsLeft = c - 1
	iC = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if iC == 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dC = iD
	goto d1
ax:
	m.StepsLeft = c - 1
	iG = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if iG == 0 {
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dD = iH
	goto ay
d2:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(dE+32)))
	ad = z + int32(uint32(35-base.I32_clz(aI|1))>>2)
	if uint32(aI) < 257 {
		goto d3
	}
	aJ = aI
	dF = ad
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bi = dF - 2
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1&510)+uint32(_consts[323]))))
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(iM)
	dG = int32(uint32(aJ) >> 8)
	if 65791 < uint32(aJ) {
		aJ = dG
		dF = bi
		goto d4
	}
	dH = dG
	dI = bi
d5:
	aK = dH
	bj = dI - 1
d6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dJ = 15
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(aK&dJ)+uint32(_consts[324]))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(iN)
	if uint32(dJ) < uint32(aK) {
		aK = int32(uint32(aK) >> 4)
		bj = bj - 1
		goto d6
	}
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(iO)
	dK = b + 40
	R = *(*int32)(unsafe.Add(a, uint32(k)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if iP == 1 {
		goto d7
	}
	iX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(iX-R) <= 1 {
		goto d8
	}
	dO = R
d9:
	dP = dO + 2
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dP
	if uint32(dP) < uint32(R) {
		goto d2
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dQ != 0 {
		goto ea
	}
	dR = 2
eb:
	*(*int32)(unsafe.Add(a, uint32(R<<1+dR))) = 7864368
	m.StepsLeft = c - 1
	i0 = Fn1520(m, k, z, ad)
	a = m.M
	c = m.StepsLeft
	ae = i0
	goto m
d3:
	dH = aI
	dI = ad
	goto d5
d7:
	iQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(iQ) < uint32(R+2) {
		goto ec
	}
	dM = R
ed:
	iT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iU = 30768
	*(*uint16)(unsafe.Add(a, uint32(dM+iT))) = uint16(iU)
	iV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iV + 2
	m.StepsLeft = c - 1
	iW = Fn1520(m, k, z, ad)
	a = m.M
	c = m.StepsLeft
	ae = iW
	goto m
ec:
	dL = 0
	m.StepsLeft = c - 1
	iR = Fn1105(m, dK, 2)
	a = m.M
	c = m.StepsLeft
	if iR == dL {
		ae = dL
		goto m
	}
	iS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dM = iS
	goto ed
d8:
	dN = 0
	m.StepsLeft = c - 1
	iY = Fn1106(m, dK, 2)
	a = m.M
	c = m.StepsLeft
	if iY == dN {
		ae = dN
		goto m
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dO = iZ
	goto d9
ea:
	dR = dQ
	goto eb
y:
	goto a
aB:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i3 == 1 {
		goto ee
	}
	if aL == dS {
		goto ef
	}
	dU = aL
eg:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jb = 41
	*(*uint16)(unsafe.Add(a, uint32(ja+dU<<1))) = uint16(jb)
eh:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dV = jc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	if aj != 0 {
		af = dV
		goto aC
	}
	goto l
ee:
	if aL == dS {
		goto ei
	}
	dT = aL
ej:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i7 = 41
	*(*uint8)(unsafe.Add(a, uint32(dT+i6))) = uint8(i7)
	goto eh
ei:
	m.StepsLeft = c - 1
	i4 = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if i4 == 0 {
		goto y
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dT = i5
	goto ej
ef:
	m.StepsLeft = c - 1
	i8 = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if i8 == 0 {
		goto y
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dU = i9
	goto eg
aD:
	if af == dW {
		goto ek
	}
	dX = af
el:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ji = 10
	*(*uint8)(unsafe.Add(a, uint32(dX+jh))) = uint8(ji)
	goto aG
ek:
	m.StepsLeft = c - 1
	jf = Fn1105(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if jf == 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dX = jg
	goto el
aE:
	m.StepsLeft = c - 1
	jj = Fn1106(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if jj == 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dY = jk
	goto aF
K:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+112))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[322])))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+448))
	aN = jx
	goto r
L:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jy = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(ag)+160)) = jy + d1
	d2 = 0
	m.StepsLeft = c - 1
	Fn11038(m, ag, 129, d2, d1)
	a = m.M
	c = m.StepsLeft
	jz = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	*(*int32)(unsafe.Add(a, uint32(ag)+160)) = jz - 1
	aO = d2
	goto i
M:
	m.StepsLeft = c - 1
	jB = Fn5137(m, b+36, d3, 0)
	a = m.M
	c = m.StepsLeft
	aN = jB
	goto r
z:
	m.StepsLeft = c - 1
	Fn1062(m, d6)
	a = m.M
	c = m.StepsLeft
	goto j
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d5 == aP {
		goto j
	}
	d6 = d5
	goto z
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d4 != aP {
		d6 = d4
		goto z
	}
	goto j
	goto j
}
func Fn6414(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, b3, b4, B, q, C, b5, b6, D, X, Y, Z, b7, b8, w, x int32
	var b9, ca, E, aa, ab, ac, cb, cc, ad, i, aC, cd, ce, aD, cf, cg int32
	var aE, F, G, ch, ci, H, ae, af, ag, cj, ck, c, cl, cm, aF, cn int32
	var co, cp, e, cq, aG, cr, aH, r, j, cs, ah, ct, g, aI, cu, aJ int32
	var I, aK, cv, aL, cw, cx, cy, y, cz, ai, cA, aM, k, l, cB, aN int32
	var aj, s, cC, aO, cD, n, o, d, h, aP, cE, cF, aQ, aR, aS, f int32
	var z, J, aT, ak, cG, aU, cH, aV, al, K, am, an, ao, cI, aW, cJ int32
	var aX, L, aY, aZ, cK, ap, a0, N, a1, O, a2, a3, aq, a4, a5, a6 int32
	var t, a7, a8, a9, ba, bb, bc, ar, P, bd, be, Q, bf, bg, bh, bi int32
	var bj, bk, as, p, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, cL, bv int32
	var cM, bw, cN, cO, R, S, cP, cQ, T, at, au, av, cR, cS, U, cT int32
	var bx, V, by, cU, bz, cV, cW, cX, cY, bA, cZ, bB, aw, c0, bC, c1 int32
	var c2, W, bD, ax, c3, bE, bF, c4, ay, bG, bH, c5, bI, c6, c7, u int32
	var c8, bJ, bK, bL, bM, bN, bO, bP, bQ, az, bR, bS, aA, bT, bU, bV int32
	var v, A, bW, c9, da, bX, db, dc, aB, dd, de, df, bY, dg, dh, bZ int32
	var di, b0, dj int32
	var b1, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG int64
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+52))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if 1073741824 <= uint32(B) {
		goto w
	}
	q = B << 2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(b5) < uint32(q) {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Y = (0-X)&7 + X
	Z = Y + q
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(b7) < uint32(Z))|base.B2i32(uint32(Z) < uint32(X)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	if Y != 0 {
		w = Y
		goto k
	}
j:
	m.StepsLeft = b - 1
	b8 = Fn2611(m, C, q)
	a = m.M
	b = m.StepsLeft
	w = b8
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	if w == 0 {
		goto b
	}
	if q != 0 {
		goto y
	}
z:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(b9) <= 35 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if E == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = (0-aa)&7 + aa
	ac = ab + 36
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(cb) < uint32(ac))|base.B2i32(uint32(ac) < uint32(aa)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ac
	if ab != 0 {
		i = ab
		goto B
	}
l:
	m.StepsLeft = b - 1
	cc = Fn2611(m, x, 36)
	a = m.M
	b = m.StepsLeft
	ad = cc
C:
	if ad == 0 {
		goto b
	}
	i = ad
B:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = b1
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 8
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+52)))
	aD = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	cg = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aE = cf - cg
	if 536870911 < uint32(aE) {
		c = 0
		goto f
	}
	F = aE << 3
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(ch) < uint32(F) {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)+4))
	af = (0-ae)&7 + ae
	ag = af + F
	cj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(cj) < uint32(ag))|base.B2i32(uint32(ag) < uint32(ae)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ag
	if af != 0 {
		c = af
		goto f
	}
m:
	m.StepsLeft = b - 1
	ck = Fn2611(m, G, F)
	a = m.M
	b = m.StepsLeft
	c = ck
f:
	if c == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(cp))) = i
	if B != 0 {
		goto G
	}
H:
	b0 = 1
I:
	m.StepsLeft = b
	return b0
c:
	m.StepsLeft = b
	return 0
b:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, dj)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
x:
	m.StepsLeft = b - 1
	b6 = Fn2612(m, C, q)
	a = m.M
	b = m.StepsLeft
	w = b6
	goto k
y:
	base.MemoryFill(m, w, int32(0), q)
	goto z
A:
	m.StepsLeft = b - 1
	ca = Fn2612(m, x, 36)
	a = m.M
	b = m.StepsLeft
	ad = ca
	goto C
D:
	m.StepsLeft = b - 1
	ci = Fn2612(m, G, F)
	a = m.M
	b = m.StepsLeft
	c = ci
	goto f
E:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+52)))
	aF = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	co = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if cn != co {
		goto b
	}
	goto F
J:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8617836
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8589936
	base.Wasm_trap_unreachable()
	for {
	}
G:
	e = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	if aG != 0 {
		goto N
	}
	aH = 0
O:
	r = aH + e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(j) < 239 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = 8607659
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto H
d:
	if uint32(ah) < uint32(B) {
		e = ah
		goto M
	}
	goto Q
g:
	if uint32(y) < uint32(n) {
		goto L
	}
	d = y - n
	h = d + o
	aP = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	cF = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if uint32(cE-cF) < uint32(h) {
		goto K
	}
	switch j - 52 {
	case 0, 45, 46, 95:
		goto R
	default:
	case 26, 27, 149, 150, 151, 152:
		goto S
	case 35:
		goto T
	case 40, 41:
		goto U
	case 42, 43:
		goto V
	case 50, 51, 61, 62, 85, 104, 105, 106, 107, 126, 127, 128, 129, 130, 131, 153, 154, 155, 156, 185:
		goto a
	case 96:
		goto W
	case 176:
		goto X
	case 177:
		goto Y
	case 178:
		goto Z
	case 179:
		goto aa
	case 180:
		goto ab
	case 181:
		goto ac
	case 184:
		goto ad
	}
	if o == 0 {
		goto a
	}
	aQ = o & 3
	aR = 0
	if 4 <= uint32(o) {
		goto ae
	}
	al = aR
af:
	K = 3
	am = al
	an = aR
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = c + (al<<(uint(K)%32) + y<<(uint(K)%32) - n<<(uint(K)%32)) + an
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+5))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(ao+4))) = uint8(am)
	aW = an + 8
	if aQ<<(uint(K)%32) != aW {
		am = am + 1
		an = aW
		goto ag
	}
a:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cO != 1 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		goto h
	}
	if 536870912 <= uint32(h) {
		goto ah
	}
	S = h << 3
	cP = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if uint32(cP) < uint32(S) {
		goto ai
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if T == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(T)+4))
	au = (0-at)&7 + at
	av = au + S
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if base.B2i32(uint32(cR) < uint32(av))|base.B2i32(uint32(av) < uint32(at)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = av
	if au != 0 {
		U = au
		goto o
	}
n:
	m.StepsLeft = b - 1
	cS = Fn2611(m, R, S)
	a = m.M
	b = m.StepsLeft
	U = cS
o:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	if U == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cT == 0 {
		goto h
	}
	bx = 0
	V = bx
	by = bx
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dG = *(*int64)(unsafe.Add(a, uint32(V+c)))
	*(*int64)(unsafe.Add(a, uint32(cU+V))) = dG
	bz = by + 1
	cV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(bz) < uint32(cV) {
		V = V + 8
		by = bz
		goto aj
	}
h:
	switch j - 161 {
	case 0:
		goto ak
	default:
	case 11:
		goto al
	}
p:
	if uint32((j+103)&255) <= 7 {
		goto am
	}
q:
	bZ = j - 141
	if 30 < uint32(bZ) {
		goto r
	}
	if int32(1)<<(uint(bZ)%32)&1832390657 != 0 {
		goto d
	}
r:
	m.StepsLeft = b - 1
	di = Fn6415(m, l0, ah, c, h)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		goto c
	}
	goto d
s:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[325]))))
	n = aO
	o = cD
	goto g
e:
	if uint32(l-156) < 3 {
		n = s
		o = 1
		goto g
	}
	if 2 <= uint32(l-232) {
		aO = s
		goto s
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	n = s
	o = cC + 1
	goto g
an:
	s = aj + 3
	goto e
N:
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = cr + 33
	goto O
P:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[326]))))
	ah = e + cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(ct+e<<2)))
	if g == 0 {
		goto d
	}
	aI = j - 140
	if base.B2i32(12 < uint32(aI))|base.B2i32(int32(1)<<(uint(aI)%32)&6145 == 0) != 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cu == 0 {
		goto t
	}
	aJ = 0
	I = aJ
	aK = aJ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(cv+I)))
	*(*int64)(unsafe.Add(a, uint32(I+c))) = dk
	aL = aK + 1
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aL) < uint32(cw) {
		I = I + 8
		aK = aL
		goto ao
	}
t:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cx != 0 {
		goto d
	}
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cy)
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(cz+52)))
	if ai != 0 {
		goto ap
	}
	aM = 0
aq:
	k = aM + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l&254 == 232 {
		goto ar
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[327]))))
	if 0 <= aN {
		s = aN
		goto e
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k)+1)))
	if uint32(l-131) < 3 {
		goto an
	}
	if l == 227 {
		aO = aj
		goto s
	}
	s = aj + 2
	goto e
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aM = cA + 33
	goto aq
ar:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	s = cB + 1
	goto e
T:
	bw = c + d<<3
	cN = 2
	*(*uint16)(unsafe.Add(a, uint32(bw+20))) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(bw+16))) = e
	goto a
W:
	bv = c + d<<3
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(bv)+4)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(bv))) = e
	goto a
R:
	bu = c + d<<3
	cL = 1
	*(*uint16)(unsafe.Add(a, uint32(bu+12))) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(bu+8))) = e
	goto a
V:
	bt = c + d<<3
	dF = *(*int64)(unsafe.Add(a, uint32(bt+24)))
	*(*int64)(unsafe.Add(a, uint32(bt))) = dF
	goto a
U:
	bs = c + d<<3
	dE = *(*int64)(unsafe.Add(a, uint32(bs+16)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = dE
	goto a
S:
	br = c + d<<3
	dD = *(*int64)(unsafe.Add(a, uint32(br+8)))
	*(*int64)(unsafe.Add(a, uint32(br))) = dD
	goto a
ac:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	P = d + ar
	bd = P << 3
	dx = *(*int64)(unsafe.Add(a, uint32(c+bd)))
	if uint32(P) <= uint32(d) {
		goto u
	}
	be = ar & 3
	if be != 0 {
		goto as
	}
	as = P
at:
	if uint32((ar-1)&255) < 3 {
		goto u
	}
	p = c - 32 + as<<3
	bl = as
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 32
	bn = p + 24
	dz = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(p+bm))) = dz
	bo = p + 16
	dA = *(*int64)(unsafe.Add(a, uint32(bo)))
	bp = p + 8
	dB = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = dB
	*(*int64)(unsafe.Add(a, uint32(bn))) = dA
	dC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = dC
	bq = bl - 4
	if uint32(d) < uint32(bq) {
		p = p - bm
		bl = bq
		goto au
	}
u:
	*(*int64)(unsafe.Add(a, uint32(c+d<<3))) = dx
	goto a
ab:
	dr = *(*int64)(unsafe.Add(a, uint32(c+d<<3)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	a1 = d + N
	if uint32(a1) <= uint32(d) {
		goto v
	}
	O = N & 3
	if O != 0 {
		goto av
	}
	a6 = d
aw:
	if uint32((N-1)&255) < 3 {
		goto v
	}
	t = c + a6<<3
	a7 = N - O
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = t + 8
	dt = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dt
	a9 = t + 16
	du = *(*int64)(unsafe.Add(a, uint32(a9)))
	ba = t + 24
	dv = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = dv
	*(*int64)(unsafe.Add(a, uint32(a8))) = du
	bb = t + 32
	dw = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = dw
	bc = a7 - 4
	if bc != 0 {
		t = bb
		a7 = bc
		goto ax
	}
v:
	*(*int64)(unsafe.Add(a, uint32(c+a1<<3))) = dr
	goto a
aa:
	ap = c + d<<3
	a0 = ap + 8
	dp = *(*int64)(unsafe.Add(a, uint32(a0)))
	dq = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = dq
	*(*int64)(unsafe.Add(a, uint32(ap))) = dp
	goto a
Z:
	aY = 3
	aZ = c + d<<(uint(aY)%32)
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	do = *(*int64)(unsafe.Add(a, uint32(aZ+(int32(uint32(cK)>>8)^-1)<<(uint(aY)%32))))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = do
	goto a
Y:
	L = c + d<<3
	dm = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(L+8)))
	*(*int64)(unsafe.Add(a, uint32(L+24))) = dn
	goto a
X:
	aX = c + d<<3
	dl = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(aX+8))) = dl
	goto a
ad:
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c-3+d<<3))) = uint8(cJ)
	goto a
ae:
	aS = 3
	f = c + d<<(uint(aS)%32)
	z = aS
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f+29))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(f+28))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e
	*(*uint8)(unsafe.Add(a, uint32(f+21))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*uint8)(unsafe.Add(a, uint32(f+13))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	*(*uint8)(unsafe.Add(a, uint32(f+5))) = uint8(J)
	aT = 4
	ak = z - 3
	*(*uint8)(unsafe.Add(a, uint32(f+aT))) = uint8(ak)
	cG = ak + 2
	*(*uint8)(unsafe.Add(a, uint32(f+20))) = uint8(cG)
	aU = 1
	cH = ak + aU
	*(*uint8)(unsafe.Add(a, uint32(f+12))) = uint8(cH)
	aV = z + aT
	if z+aU != o&-4 {
		f = f + 32
		z = aV
		goto ay
	}
	if aQ == 0 {
		goto a
	}
	al = aV - 3
	goto af
av:
	a2 = 3
	a3 = O
	aq = c + (y<<(uint(a2)%32) - n<<(uint(a2)%32))
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = aq + 8
	ds = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = ds
	a5 = a3 - 1
	if a5 != 0 {
		a3 = a5
		aq = a4
		goto az
	}
	a6 = O + y - n
	goto aw
as:
	Q = bd + (c - 8)
	bf = P
	bg = be
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 8
	dy = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q+bh))) = dy
	bi = 1
	bj = bf - bi
	bk = bg - bi
	if bk != 0 {
		Q = Q - bh
		bf = bj
		bg = bk
		goto aA
	}
	as = bj
	goto at
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	goto b
ai:
	m.StepsLeft = b - 1
	cQ = Fn2612(m, R, S)
	a = m.M
	b = m.StepsLeft
	U = cQ
	goto o
al:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	u = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	bJ = c8 + u
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(u+32))))
	bL = int32(uint32(bK)>>4) & 3
	if bL != 0 {
		goto aB
	}
	bM = u
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = 2
	bP = int32(uint32(bK)>>(uint(bO)%32)) & 3
	if bP != 0 {
		goto aD
	}
	bQ = u
aE:
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bN == az {
		goto r
	}
	bR = 4
	bS = az + u
	if bS != 0 {
		goto aF
	}
	aA = bR
aG:
	if aA != 0 {
		goto aH
	}
	bT = 4
aI:
	bU = 3
	bV = e + 1
	v = c + h<<(uint(bU)%32)
	A = bT
	bW = (bN - az) >> (uint(bR) % 32)
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c9 != bV {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+12)))
	bX = da + bV
	db = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch db {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
i:
	bY = bW - 1
	if bY != 0 {
		A = A + 16
		bW = bY
		goto aJ
	}
	goto p
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+9))
	cX = *(*int32)(unsafe.Add(a, uint32(r)+5))
	cY = *(*int32)(unsafe.Add(a, uint32(r)+1))
	bA = cY + e
	m.StepsLeft = b - 1
	cZ = Fn6415(m, l0, bA, c, h)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto c
	}
	bB = cW - cX
	if bB == -1 {
		goto d
	}
	aw = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bC = aw + int32(uint32(c0)>>8)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	W = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	ax = bD + W
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+32))))
	bE = c3 & 3
	if bE != 0 {
		goto aN
	}
	bF = W
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32((c4-bD)>>2) <= uint32(bC) {
		goto J
	}
	if ax != 0 {
		goto aP
	}
	ay = 4
aQ:
	if ay != 0 {
		goto aR
	}
	bG = 4
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(bC<<2+bG)))
	if bA != bH {
		goto aT
	}
aU:
	bI = aw + 1
	if bB+1 != bI {
		aw = bI
		goto aM
	}
	goto p
aN:
	bF = ax - bE<<2
	goto aO
aP:
	ay = ax
	goto aQ
aR:
	bG = ay
	goto aS
aT:
	m.StepsLeft = b - 1
	c5 = Fn6415(m, l0, bH, c, h)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto c
	}
	goto aU
aB:
	bM = bJ - bL<<2
	goto aC
aD:
	bQ = bJ - bP<<(uint(bO)%32)
	goto aE
aF:
	aA = bS
	goto aG
aH:
	bT = aA
	goto aI
aL:
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	dd = 2
	*(*uint16)(unsafe.Add(a, uint32(v+20))) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(v+16))) = e
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(v+12))) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(v+8))) = e
	m.StepsLeft = b - 1
	df = Fn6415(m, l0, bX, c, h+bU)
	a = m.M
	b = m.StepsLeft
	if df == aB {
		b0 = aB
		goto I
	}
	goto i
aK:
	m.StepsLeft = b - 1
	dc = Fn6415(m, l0, bX, c, h)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto c
	}
	goto i
am:
	dg = *(*int32)(unsafe.Add(a, uint32(r)+1))
	m.StepsLeft = b - 1
	dh = Fn6415(m, l0, dg+e, c, h-base.B2i32(j == 159))
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto c
	}
	goto q
	goto q
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d6, c, bq, aF, br, bs, aG, d7, bt, d8, bu, d9, bv, bw, ea, bx int32
	var eb, aH, ec, aI, ed, by, bz, bA, ee, bB, ef, eg, eh, bC, ei, ej int32
	var aJ, ah, bD, ek, bE, el, em, bF, en, eo, ep, eq, bG, ai, er, es int32
	var bH, bI, aj, bJ, et, bK, ak, bL, bM, bN, bO, eu, ev, ew, aK, ex int32
	var bP, ey, aL, aM, bQ, bR, ez, eA, eB, p, bS, bT, eC, aN, eD, bU int32
	var aO, aP, eE, aQ, bV, eF, eG, eH, eI, bW, eJ, f, eK, eL, eM, eN int32
	var e, O, al, eO, eP, eQ, P, bX, bY, aR, bZ, eR, eS, eT, b0, eU int32
	var eV, j, b1, b2, q, eW, b3, am, aS, an, eX, Q, R, eY, ao, S int32
	var b4, aT, b5, T, ap, eZ, e0, e1, aq, aU, ar, as, b6, e2, b7, b8 int32
	var e3, y, J, e4, e5, e6, b9, e7, e8, e9, ca, fa, r, z, fb, fc int32
	var cb, cc, fd, fe, ff, aV, fg, aW, fh, aX, cd, fi, fj, fk, ce, fl int32
	var fm, k, cf, cg, s, fn, ch, at, aY, au, fo, U, V, fp, av, W int32
	var ci, aZ, cj, X, aw, fq, fr, fs, ax, a0, ay, az, ck, ft, cl, cm int32
	var fu, fv, fw, cn, fx, fy, fz, fA, fB, co, fC, A, fD, aA, fE, fF int32
	var fG, fH, cp, cq, B, Y, fI, fJ, cr, fK, fL, fM, cs, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, a1, fV, fW, fX, a2, fY, fZ, a3, f0, a4, a5 int32
	var t, u, ct, f1, a6, f2, a7, a8, v, w, cu, a9, cv, cw, h, f3 int32
	var cx, f4, cy, f5, f6, f7, cz, f8, Z, cA, f9, C, cB, ga, l, cC int32
	var gb, aa, cD, ba, cE, bb, gc, gd, ge, gf, gg, cF, gh, gi, gj, cG int32
	var gk, cH, gl, cI, cJ, cK, cL, cM, cN, cO, gm, cP, gn, gp, cQ, cR int32
	var cS, cT, gq, gr, bc, cU, i, cV, cW, gs, cX, gt, gu, gv, cY, gw int32
	var ab, cZ, gx, D, c0, gy, n, c1, gz, ac, c2, bd, c3, be, gA, gB int32
	var gC, gD, gE, c4, gF, gG, gH, c5, gI, c6, gJ, c7, c8, c9, da, db int32
	var dc, dd, gK, de, gL, gM, df, dg, gN, aB, bf, bg, gO, gP, dh, K int32
	var gQ, gR, gS, gT, di, gU, ad, dj, gV, E, dk, gW, o, dl, gX, ae int32
	var dm, bh, dn, bi, gY, gZ, g0, g1, g2, do, g3, g4, g5, dp, g6, dq int32
	var g7, dr, ds, dt, du, dv, dw, dx, dy, g8, L, af, g9, ha, dz, dA int32
	var hb, g, ag, hc, dB, hd, aC, dC, he, dD, dE, hf, hg, hh, bj, hi int32
	var x, dF, hj, d, hk, dG, dH, dI, dJ, hl, bk, dK, hm, dL, hn, bl int32
	var dM, ho, hp, hq, hr, hs, ht, hu, hv, hw, F, dN, hx, hy, hz, dO int32
	var hA, hB, dP, hC, N, hD, hE, hF, hG, dQ, dR, dS, hH, hI, bm, aD int32
	var hJ, hK, dT, hL, hM, hN, hO, hP, bn, dU, hQ, hR, hS, hT, dV, dW int32
	var hU, hV, hW, hX, dX, hY, hZ, dY, dZ, h0, aE, bo, h1, h2, bp, G int32
	var h3, h4, h5, h6, H, I int32
	var d0, d1, d2, d3, d4, d5, h7, h8 int64
	d6 = m.G0
	c = d6 - 48
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if bs == 1 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs == ej {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aJ&128 != 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	bD = 0
	if base.B2i32(base.B2i32(ah == 25520512)|base.B2i32(ah == 25520464) == bD)&base.B2i32(ah != 25520488) == bD {
		goto L
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if ek&48 == 0 {
		goto M
	}
	eq = base.B2i32(aJ&2 == 0)
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(eq)
	if aJ&2 == 0 {
		bG = ah
		ai = bq
		goto r
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 74
	H = 1
	I = c
d:
	m.G0 = I + 48
	m.StepsLeft = b
	return H
I:
	aG = m.G0
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bt = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bt
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bu = base.B2i32(uint32(d8) <= uint32(bt))
	if bu == 0 {
		goto O
	}
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv != 0 {
		goto Q
	}
R:
	aH = 1
s:
	if bu == 0 {
		goto S
	}
T:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1304)))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+1304)) = uint8(by)
	bz = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, bz, by)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(bA < 2)|base.B2i32(bA == 3) == 0 {
		goto U
	}
V:
	*(*uint8)(unsafe.Add(a, uint32(aI)+1304)) = uint8(ed)
	bC = bz
W:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ei - 1
	m.G0 = aG
	H = bC
	I = c
	goto d
t:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bB)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+32))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bB, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bC = eh
	goto W
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(d9) < uint32(aG) {
		goto t
	}
	goto P
Q:
	bw = 2
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(ea)+568))
	if bx == 0 {
		aH = bw
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bv)+296))
	if eb != bx {
		aH = bw
		goto s
	}
	goto R
S:
	ec = *(*int32)(unsafe.Add(a, uint32(l0+92+aH<<2)))
	if uint32(ec) < uint32(aG) {
		goto t
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto V
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	H = 1
	I = c
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 74
	H = 1
	I = c
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 74
	H = 1
	I = c
	goto d
r:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+6)))
	if er&2 != 0 {
		goto X
	}
	aj = ai
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aj
	bJ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bJ
	et = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = c + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bK
	if ak == 0 {
		goto i
	}
	if ak != aj {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 76
	bp = 1
	G = c
u:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	h6 = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h6
	H = bp
	I = G
	goto d
M:
	bE = 0
	m.StepsLeft = b - 1
	el = Fn5034(m, l0, l1, c+47)
	a = m.M
	b = m.StepsLeft
	if el == bE {
		H = bE
		I = c
		goto d
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if em != 1 {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(bF)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bG = ep
	ai = bF
	goto r
X:
	es = *(*int32)(unsafe.Add(a, uint32(ai+56)))
	bH = *(*int32)(unsafe.Add(a, uint32(es)+840))
	if bH != 0 {
		goto ab
	}
	bI = ai
ac:
	aj = bI
	goto Y
ab:
	bI = bH
	goto ac
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ez = *(*int32)(unsafe.Add(a, uint32(bR)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+4)))
	if eB&16 == 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(bR&-1048576)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+2328))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+2332))
	if uint32(bS) < uint32(bT) {
		goto ad
	}
	aN = bT << 1
	if 8192 < uint32(aN) {
		goto w
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+2324))
	bU = 8
	if uint32(aN) <= uint32(bU) {
		goto ae
	}
	aO = aN
af:
	m.StepsLeft = b - 1
	aP = Fn1064(m, eD, aO<<2)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+2324)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+2332)) = aO
	eE = *(*int32)(unsafe.Add(a, uint32(p)+2328))
	aQ = eE
	bV = aP
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+2328)) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(bV+aQ<<2))) = bQ
v:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eH
	bW = c + 16
	eJ = m.G0
	f = eJ - 32
	m.G0 = f
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL)+8)))
	if eM&18433 != 0 {
		goto ah
	}
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(aD) < 2 {
		goto j
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+8)))
	if hK&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD
	dT = 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + dT
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + dT
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hL
	m.StepsLeft = b - 1
	hM = Fn1423(m, aD, f+24)
	a = m.M
	b = m.StepsLeft
	if hM == 0 {
		goto aj
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(hP)))
	dU = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if dU&1 != 0 {
		goto ak
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bn)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dW = 31
	m.StepsLeft = b - 1
	hU = Fn5878(m, l0, f+20, dU|1, hT, int32(uint32(dV)>>6)&(dV<<27>>(uint(dW)%32))&dW)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	if hU != 0 {
		goto j
	}
x:
	aE = c
	bo = 0
al:
	m.G0 = f + 32
	if bo != 0 {
		goto am
	}
an:
	h1 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	bp = bo
	G = aE
	goto u
Z:
	bL = c + 28
	bM = ak
	bN = aj
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if eu&48 == 0 {
		goto ap
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bO)))
	aK = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	if aK == 0 {
		goto i
	}
	aL = aK
	aM = bN
aq:
	if aL != aM {
		bM = aL
		bN = aM
		goto ao
	}
	goto aa
ar:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ex != 1 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bP == 0 {
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = bP
	aM = ey
	goto aq
ap:
	m.StepsLeft = b - 1
	ev = Fn5029(m, l0, bL, c+4, bL)
	a = m.M
	b = m.StepsLeft
	if ev != 0 {
		goto ar
	}
	bp = 0
	G = c
	goto u
w:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+576))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto v
ad:
	eC = *(*int32)(unsafe.Add(a, uint32(p)+2324))
	aQ = bS
	bV = eC
	goto ag
ae:
	aO = bU
	goto af
j:
	hX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	dZ = 31
	m.StepsLeft = b - 1
	h0 = Fn5878(m, l0, l1, hY, hZ, int32(uint32(dY)>>6)&(dY<<27>>(uint(dZ)%32))&dZ)
	a = m.M
	b = m.StepsLeft
	aE = c
	bo = h0
	goto al
ah:
	eN = m.G0
	e = eN - 32
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if eO&16 == 0 {
		bj = al
		goto y
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if eP&1 == 0 {
		L = O
		af = al
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eQ
	P = e + 16
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+2300)))
	if 5001 <= uint32(bY) {
		goto as
	}
	fh = bY + 1
	*(*uint16)(unsafe.Add(a, uint32(bX)+2300)) = uint16(fh)
	aX = O
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	if fi&16 == 0 {
		goto o
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+9)))
	if fj&128 == 0 {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aX
	m.StepsLeft = b - 1
	Fn7027(m, e+24, fk+2448, e+20)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ce == 0 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if uint32(fm) <= 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	cf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cf != -1 {
		goto au
	}
av:
	cg = 0
	s = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	ch = int32(1) << (uint(32-fn) % 32)
	if s != 0 {
		goto aw
	}
	at = cg
ax:
	aY = s + at<<2
	au = aY + at<<5
	if s == 0 {
		av = cg
		W = aY
		goto p
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1 < uint32(fo) {
		av = s
		W = aY
		goto p
	}
	U = at<<2 + s + 32
	V = s + 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(U) {
		av = V
		W = U
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(fp) < 2 {
		U = U + 32
		V = V + 4
		goto ay
	}
	av = V
	W = U
p:
	if W != au {
		goto az
	}
	ax = s
	a0 = ch
aA:
	if ax != 0 {
		goto aB
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 0
k:
	fu = *(*int32)(unsafe.Add(a, _consts[328]))
	if fu == 0 {
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, _consts[329]))
	if fv == 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, _consts[330]))
	if fw == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, _consts[331]))
	if cn == 0 {
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, _consts[332]))
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fx)))))
	if fy < 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25928808, cn, 4, 8492559, 0)
	a = m.M
	b = m.StepsLeft
e:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	co = 48
	if fB&co != co {
		goto aD
	}
	m.StepsLeft = b - 1
	A = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto aE
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	aA = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(aA)))
	cp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(fH))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fG
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = fE&1999 | 48
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	B = *(*int32)(unsafe.Add(a, uint32(cq)))
	if B == cp {
		goto l
	}
	Y = B & -1048576
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fI == 0 {
		goto aF
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(B-8)))
	cr = fJ & -4
aG:
	fK = *(*int32)(unsafe.Add(a, uint32(cr)))
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fK)+8))))
	if fL == 0 {
		goto l
	}
	fM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(fM)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	if fN == 1 {
		goto aH
	}
aI:
	fS = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT<<2)+uint32(_consts[318])))
	m.StepsLeft = b - 1
	Fn3508(m, fS, B, fU)
	a = m.M
	b = m.StepsLeft
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cq))), uint32(A))
	a1 = 1
z:
	if a1 == 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	a2 = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a2
	if a2 != 0 {
		aX = a2
		goto at
	}
o:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+uint32(_consts[333]))))
	a4 = f0 + 1
	*(*uint16)(unsafe.Add(a, uint32(a3)+uint32(_consts[333]))) = uint16(a4)
	if a4 != a4&65535 {
		goto aJ
	}
aK:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[334])))
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+uint32(_consts[335]))))
	a7 = f2 + 1
	*(*uint16)(unsafe.Add(a, uint32(a6)+uint32(_consts[335]))) = uint16(a7)
	if a7 != a7&65535 {
		goto aL
	}
aM:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	cx = *(*int32)(unsafe.Add(a, uint32(f3+56)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cx)+776))
	if a9 == f4 {
		goto aN
	}
	bc = a9
	cU = cv
	i = h
	cV = cw
	cW = cx
aO:
	gs = *(*int32)(unsafe.Add(a, uint32(cW)+660))
	if gs == bc {
		goto aP
	}
	aB = bc
	bf = cU
	bg = cV
aQ:
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO+4)))
	dh = int32(uint32(gP) >> 25)
	if 11 < uint32(dh-28) {
		L = aB
		af = bf
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(K)+72))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+56)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+dh<<3)+4))
	if aB != gS {
		L = aB
		af = bf
		goto n
	}
	gT = *(*int32)(unsafe.Add(a, uint32(K)+1072))
	if gT != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K)+1072)) = 2056
	di = *(*int32)(unsafe.Add(a, uint32(K)+1168))
	if di == 0 {
		goto B
	}
	gU = *(*int32)(unsafe.Add(a, uint32(K)+1164))
	ad = gU
	dj = di * 48
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if K+1068 == gV {
		goto aS
	}
aT:
	dw = 48
	dx = dj - dw
	if dx != 0 {
		ad = ad + dw
		dj = dx
		goto aR
	}
B:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dy)))
	L = dy
	af = g8
n:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if g9&64 == 0 {
		bj = af
		goto y
	}
	ha = *(*int32)(unsafe.Add(a, uint32(L)))
	dz = *(*int32)(unsafe.Add(a, uint32(ha)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if base.B2i32(dA != 25515568)&base.B2i32(dA != 25515592) != 0 {
		goto f
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if hb&96 != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(L+24)))
	if base.B2i32(base.B2i32(g == 2789)|base.B2i32(g == 2788)|(base.B2i32(g == 2787)|base.B2i32(g == 2786))|(base.B2i32(g == 2785)|base.B2i32(g == 2784)|(base.B2i32(g == 2783)|base.B2i32(g == 2782)))|(base.B2i32(g == 2781)|base.B2i32(g == 2780)|base.B2i32(g == 2778)) == 0)&base.B2i32(g != 2779) != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(ag)+1072))
	if hc != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+1072)) = 2056
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+1168))
	if dB == 0 {
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ag)+1164))
	aC = hd
	dC = dB * 48
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ag+1068 == he {
		goto aV
	}
aW:
	dD = 48
	dE = dC - dD
	if dE != 0 {
		aC = aC + dD
		dC = dE
		goto aU
	}
f:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6407(m, l0, hf)
	a = m.M
	b = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(l1)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bj = hh
y:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+9)))
	if hi&8 != 0 {
		goto aX
	}
aY:
	bm = 1
C:
	m.G0 = e + 32
	if bm == 0 {
		goto x
	}
	goto ai
A:
	hH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	bm = 0
	goto C
as:
	aR = O
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	if eR&16 == 0 {
		goto o
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+9)))
	if eS&128 == 0 {
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	m.StepsLeft = b - 1
	Fn7027(m, e+24, eT+2448, e+20)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b0 == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if uint32(eV) <= 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if b1 != -1 {
		goto a0
	}
a1:
	b2 = 0
	q = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	b3 = int32(1) << (uint(32-eW) % 32)
	if q != 0 {
		goto a2
	}
	am = b2
a3:
	aS = q + am<<2
	an = aS + am<<5
	if q == 0 {
		ao = b2
		S = aS
		goto q
	}
	eX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1 < uint32(eX) {
		ao = q
		S = aS
		goto q
	}
	Q = am<<2 + q + 32
	R = q + 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) <= uint32(Q) {
		ao = R
		S = Q
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(eY) < 2 {
		Q = Q + 32
		R = R + 4
		goto a4
	}
	ao = R
	S = Q
q:
	if S != an {
		goto a5
	}
	aq = q
	aU = b3
a6:
	if aq != 0 {
		goto a7
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 0
m:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e3)))
	J = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if J&64 != 0 {
		aV = y
		goto D
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[328]))
	if e4 == 0 {
		r = y
		z = J
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[329]))
	if e5 == 0 {
		r = y
		z = J
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[330]))
	if e6 == 0 {
		r = y
		z = J
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[331]))
	if b9 == 0 {
		r = y
		z = J
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[332]))
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e7)))))
	if e8 < 3 {
		r = y
		z = J
		goto g
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25928808, b9, 3, 8492662, 0)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	r = ca
	z = fa
g:
	if z&64 != 0 {
		aV = r
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cc = 31
	m.StepsLeft = b - 1
	fd = Fn5878(m, l0, P, z|64, fc, int32(uint32(cb)>>6)&(cb<<27>>(uint(cc)%32))&cc)
	a = m.M
	b = m.StepsLeft
	if fd == 0 {
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aV = ff
D:
	fg = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aW
	if aW != 0 {
		aR = aW
		goto aZ
	}
	goto o
a0:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b1 + 1
	goto a1
a2:
	am = b3
	goto a3
a5:
	b4 = ao
	aT = S
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 4
	m.StepsLeft = b - 1
	Fn6677(m, aT+b5, l0, 8472548)
	a = m.M
	b = m.StepsLeft
	T = aT + 32
	ap = b4 + b5
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) <= uint32(T) {
		goto bb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(eZ) < 2 {
		T = T + 32
		ap = ap + 4
		goto ba
	}
bb:
	if T != an {
		b4 = ap
		aT = T
		goto a9
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aq = e1
	aU = int32(1) << (uint(32-e0) % 32)
	goto a6
a7:
	ar = aq
	as = aU<<2 + aq + 16
	b6 = aU
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(e2) < 2 {
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(as-12)))
	if as == b7 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	b8 = b6 - 1
	if b8 != 0 {
		ar = ar + 4
		as = as + 32
		b6 = b8
		goto bc
	}
	goto a8
au:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cf + 1
	goto av
aw:
	at = ch
	goto ax
az:
	ci = av
	aZ = W
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 4
	m.StepsLeft = b - 1
	Fn6677(m, aZ+cj, l0, 8472548)
	a = m.M
	b = m.StepsLeft
	X = aZ + 32
	aw = ci + cj
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(X) {
		goto bf
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(fq) < 2 {
		X = X + 32
		aw = aw + 4
		goto be
	}
bf:
	if X != au {
		ci = aw
		aZ = X
		goto bd
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	fs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ax = fs
	a0 = int32(1) << (uint(32-fr) % 32)
	goto aA
aB:
	ay = ax
	az = a0<<2 + ax + 16
	ck = a0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(ft) < 2 {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(az-12)))
	if az == cl {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	cm = ck - 1
	if cm != 0 {
		ay = ay + 4
		az = az + 32
		ck = cm
		goto bg
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	fC = Fn5890(m, l0, P)
	a = m.M
	b = m.StepsLeft
	a1 = fC
	goto z
aE:
	a1 = 0
	goto z
aF:
	cr = Y + 32
	goto aG
aH:
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+68))
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+172)))
	if fP != fR {
		goto l
	}
	goto aI
aJ:
	a5 = -16384
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = a5 + a3
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[336]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[337]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[338]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[339]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[340]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[341]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[342]))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[333]))) = u
	ct = a5 + 128
	if ct != 0 {
		a5 = ct
		goto bh
	}
	goto aK
aL:
	a8 = -20480
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = a8 + a6
	w = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[343]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[344]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[345]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[346]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[347]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[348]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[349]))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[335]))) = w
	cu = a8 + 160
	if cu != 0 {
		a8 = cu
		goto bi
	}
	goto aM
aN:
	cy = 2056
	*(*int32)(unsafe.Add(a, uint32(h)+984)) = cy
	*(*int32)(unsafe.Add(a, uint32(h)+1024)) = cy
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+964))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	m.StepsLeft = b - 1
	m.T0[f6].(func(*base.Module, int32, int32))(m, h+964, l0)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+976))
	if f7 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+976)) = 2056
	cz = *(*int32)(unsafe.Add(a, uint32(h)+1168))
	if cz == 0 {
		goto G
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+1164))
	Z = f8
	cA = cz * 48
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if h+972 == f9 {
		goto bk
	}
bl:
	cN = 48
	cO = cA - cN
	if cO != 0 {
		Z = Z + cN
		cA = cO
		goto bj
	}
G:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cP = *(*int32)(unsafe.Add(a, uint32(gm)+84))
	if cP != 0 {
		goto bm
	}
bn:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+56)))
	bc = cQ
	cU = cR
	i = cT
	cV = cS
	cW = gr
	goto aO
bk:
	C = Z + 20
	cB = 8503668
	ga = m.G0
	l = ga - 32
	m.G0 = l
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cC == 0 {
		goto bo
	}
	gb = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = gb
	cD = cC * 12
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	cE = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if cE&3 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cE)+28))
	if bb == 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	d0 = *(*int64)(unsafe.Add(a, uint32(bb)+88))
	if gc != base.I32_wrap_i64(d0) {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if gd != base.I32_wrap_i64(int64(uint64(d0)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bb
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, l+16)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, _consts[350]))
	if ge == 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, _consts[351]))
	if gf == 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, _consts[352]))
	if gg == 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, _consts[353]))
	if cF == 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, _consts[354]))
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gh)))))
	if gi < 4 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	d1 = *(*int64)(unsafe.Add(a, uint32(gj+24)))
	if d1&-4294967296 == -523986010112 {
		goto bq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d1))+60))
	if cG != 0 {
		goto br
	}
	cH = 0
bs:
	gl = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, cF, 4, 8451795, l)
	a = m.M
	b = m.StepsLeft
a:
	cI = 12
	cJ = cD - cI
	if cJ != 0 {
		aa = aa + cI
		cD = cJ
		goto bp
	}
bo:
	cK = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, C, cK, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	cM = Z + 32
	if cL != cM {
		goto bt
	}
bu:
	m.G0 = l + 32
	goto bl
bv:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	goto bv
br:
	gk = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = gk
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = cM
	goto bu
bm:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	m.StepsLeft = b - 1
	m.T0[cP].(func(*base.Module, int32, int32))(m, gp, 3)
	a = m.M
	b = m.StepsLeft
	goto bn
aP:
	cX = 2056
	*(*int32)(unsafe.Add(a, uint32(i)+984)) = cX
	*(*int32)(unsafe.Add(a, uint32(i)+1032)) = cX
	gt = *(*int32)(unsafe.Add(a, uint32(i)+964))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	m.StepsLeft = b - 1
	m.T0[gu].(func(*base.Module, int32, int32))(m, i+964, l0)
	a = m.M
	b = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, uint32(i)+976))
	if gv != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+976)) = 2056
	cY = *(*int32)(unsafe.Add(a, uint32(i)+1168))
	if cY == 0 {
		goto H
	}
	gw = *(*int32)(unsafe.Add(a, uint32(i)+1164))
	ab = gw
	cZ = cY * 48
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if i+972 == gx {
		goto bx
	}
by:
	dc = 48
	dd = cZ - dc
	if dd != 0 {
		ab = ab + dc
		cZ = dd
		goto bw
	}
H:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	de = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if de != 0 {
		goto bz
	}
bA:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	gN = *(*int32)(unsafe.Add(a, uint32(dg)))
	aB = df
	bf = dg
	bg = gN
	goto aQ
bx:
	D = ab + 20
	c0 = 8503668
	gy = m.G0
	n = gy - 32
	m.G0 = n
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if c1 == 0 {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = gz
	c2 = c1 * 12
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if c3&3 != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	if be == 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	d2 = *(*int64)(unsafe.Add(a, uint32(be)+88))
	if gA != base.I32_wrap_i64(d2) {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if gB != base.I32_wrap_i64(int64(uint64(d2)>>32)) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = c0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = be
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, n+16)
	a = m.M
	b = m.StepsLeft
	gC = *(*int32)(unsafe.Add(a, _consts[350]))
	if gC == 0 {
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, _consts[351]))
	if gD == 0 {
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, _consts[352]))
	if gE == 0 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[353]))
	if c4 == 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, _consts[354]))
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gF)))))
	if gG < 4 {
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	d3 = *(*int64)(unsafe.Add(a, uint32(gH+24)))
	if d3&-4294967296 == -523986010112 {
		goto bD
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d3))+60))
	if c5 != 0 {
		goto bE
	}
	c6 = 0
bF:
	gJ = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, c4, 4, 8451795, n)
	a = m.M
	b = m.StepsLeft
b:
	c7 = 12
	c8 = c2 - c7
	if c8 != 0 {
		ac = ac + c7
		c2 = c8
		goto bC
	}
bB:
	c9 = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, D, c9, c9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	db = ab + 32
	if da != db {
		goto bG
	}
bH:
	m.G0 = n + 32
	goto by
bI:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	goto bI
bE:
	gI = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gI
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	goto bH
bz:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	m.StepsLeft = b - 1
	m.T0[de].(func(*base.Module, int32, int32))(m, gM, 3)
	a = m.M
	b = m.StepsLeft
	goto bA
aS:
	E = ad + 20
	dk = 8503668
	gW = m.G0
	o = gW - 32
	m.G0 = o
	dl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dl == 0 {
		goto bJ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = gX
	dm = dl * 12
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	dn = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if dn&3 != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(dn)+28))
	if bi == 0 {
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	d4 = *(*int64)(unsafe.Add(a, uint32(bi)+88))
	if gY != base.I32_wrap_i64(d4) {
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if gZ != base.I32_wrap_i64(int64(uint64(d4)>>32)) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bi
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, o+16)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, _consts[350]))
	if g0 == 0 {
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[351]))
	if g1 == 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[352]))
	if g2 == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, _consts[353]))
	if do == 0 {
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[354]))
	g4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g3)))))
	if g4 < 4 {
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	d5 = *(*int64)(unsafe.Add(a, uint32(g5+24)))
	if d5&-4294967296 == -523986010112 {
		goto bL
	}
	dp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d5))+60))
	if dp != 0 {
		goto bM
	}
	dq = 0
bN:
	g7 = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g7
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, do, 4, 8451795, o)
	a = m.M
	b = m.StepsLeft
c:
	dr = 12
	ds = dm - dr
	if ds != 0 {
		ae = ae + dr
		dm = ds
		goto bK
	}
bJ:
	dt = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, E, dt, dt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	dv = ad + 32
	if du != dv {
		goto bO
	}
bP:
	m.G0 = o + 32
	goto aT
bQ:
	*(*int32)(unsafe.Add(a, _consts[283])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	goto bQ
bM:
	g6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = g6
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	goto bP
aV:
	m.StepsLeft = b - 1
	Fn6677(m, aC+20, l0, 8503668)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	x = 0
	dF = 8517387
	hj = m.G0
	d = hj - 48
	m.G0 = d
	m.StepsLeft = b - 1
	hk = Fn1018(m, dF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dG = Fn5980(m, l0, dF, hk, x)
	a = m.M
	b = m.StepsLeft
	dH = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dG
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dI
	if dG != 0 {
		goto bR
	}
	dQ = dI
	dR = dH
	dS = x
bS:
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ
	m.G0 = d + 48
	if dS == 0 {
		bm = x
		goto C
	}
	goto aY
bR:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ
	hl = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(hl)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	bk = d + 32
	m.StepsLeft = b - 1
	dK = Fn5436(m, l0, 8637760, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dK
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hm
	if dK == dJ {
		N = x
		goto h
	}
	h7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h7 | -489626271744
	dL = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dL
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hn
	bl = d + 16
	dM = d + 40
	m.StepsLeft = b - 1
	ho = Fn5491(m, l0, bl, 8523187, dM)
	a = m.M
	b = m.StepsLeft
	hp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	if ho == 0 {
		N = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dL
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hr
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h8 | -498216206336
	m.StepsLeft = b - 1
	hs = Fn5491(m, l0, bl, 8428180, dM)
	a = m.M
	b = m.StepsLeft
	ht = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	if hs == 0 {
		N = x
		goto h
	}
	m.StepsLeft = b - 1
	hv = Fn5491(m, l0, bl, 8536946, 8637704)
	a = m.M
	b = m.StepsLeft
	if hv == 0 {
		N = x
		goto h
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(hw)+748))
	dN = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if dN == hx {
		goto bT
	}
	dO = dN
bU:
	hA = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(hA+dO<<2))) = hB
	dP = 1
	hC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = hC + dP
	N = dP
h:
	hD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dQ = hG
	dR = hF
	dS = N
	goto bS
bV:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	N = x
	goto h
bT:
	m.StepsLeft = b - 1
	hy = Fn1539(m, F+16)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto bV
	}
	hz = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dO = hz
	goto bU
aj:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	hN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	goto x
ak:
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto an
}
func Fn7751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fv, c, fw, r, fx, cC, fy, fz, a7, a8, fA, R, fB, cD, s int32
	var fC, fD, fE, cE, fF, cF, cG, cH, ab, ac, ad, cI, cJ, fG, t, fH int32
	var l, cK, a9, p, fI, cL, cM, fJ, S, fK, fL, fM, fN, u, fO, fP int32
	var fQ, n, cN, fR, cO, cP, ba, cQ, cR, cS, fS, bb, fT, cT, fU, cU int32
	var ae, fV, bc, fW, fX, fY, fZ, f0, cV, cW, cX, cY, cZ, D, c0, f1 int32
	var f2, c1, c2, f3, c3, bd, f4, c4, f5, f6, c5, f7, v, T, be, e int32
	var f8, c6, c7, f9, bf, c8, ga, U, af, gb, bg, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, c9, gl, da, db, gm, gn, dc, f, V, gp, w, dd int32
	var bh, E, de, gq, gr, df, bi, bj, bk, dg, gs, gt, gu, gv, gw, F int32
	var dh, gx, gy, gz, di, dj, g, ag, x, dk, bl, G, dl, gA, gB, dm int32
	var bm, bn, bo, dn, gC, gD, gE, gF, gG, H, do, gH, gI, gJ, dp, dq int32
	var h, ah, y, dr, bp, I, ds, gK, gL, dt, bq, br, bs, du, gM, gN int32
	var gO, gP, gQ, J, dv, gR, gS, gT, dw, dx, i, ai, z, dy, bt, K int32
	var dz, gU, gV, dA, bu, bv, bw, dB, gW, gX, gY, gZ, g0, L, dC, g1 int32
	var g2, g3, dD, dE, j, aj, A, dF, bx, N, dG, g4, g5, dH, by, bz int32
	var bA, dI, g6, g7, g8, g9, ha, ak, dJ, hb, hc, hd, dK, k, al, B int32
	var dL, bB, O, dM, he, hf, dN, bC, bD, bE, dO, hg, hh, hi, hj, hk int32
	var hl, hm, bF, dP, dQ, hn, ho, hp, hq, am, P, dR, dS, bG, dT, dU int32
	var dV, dW, dX, hr, dY, dZ, hs, d0, ht, bH, bI, d, hu, hv, hw, d1 int32
	var hx, an, ao, bJ, d2, bK, hy, ap, bL, aq, bM, hz, ar, d3, hA, d4 int32
	var hB, bN, as, d5, at, au, d6, d7, bO, hC, av, d8, hD, d9, hE, bP int32
	var bQ, hF, aw, ax, ea, eb, ec, hG, ed, bR, bS, W, hH, ee, bT, hI int32
	var ef, eg, eh, bU, X, ei, ej, bV, ek, el, em, en, eo, hJ, ep, eq int32
	var hK, er, hL, bW, bX, hM, hN, hO, hP, es, hQ, ay, az, bY, et, bZ int32
	var hR, aA, b0, aB, b1, hS, aC, eu, hT, ev, hU, b2, aD, ew, aE, aF int32
	var ex, ey, b3, hV, aG, ez, hW, eA, hX, b4, b5, hY, aH, aI, eB, eC int32
	var eD, hZ, eE, b6, b7, Y, h0, eF, b8, h1, eG, eH, aJ, Q, eI, eJ int32
	var b9, eK, eL, eM, eN, eO, h2, eP, eQ, h3, eR, h4, ca, cb, h5, h6 int32
	var h7, eS, h8, aK, aL, cc, eT, cd, h9, aM, ce, aN, cf, ia, aO, eU int32
	var ib, eV, ic, cg, aP, eW, aQ, aR, eX, eY, ch, id, aS, eZ, ie, e0 int32
	var ig, ci, cj, ih, aT, aU, e1, e2, e3, ii, e4, ck, cl, Z, ij, e5 int32
	var cm, ik, e6, il, im, in, io, e7, ip, aV, aW, cn, e8, co, iq, aX int32
	var cp, aY, cq, ir, aZ, e9, is, fa, it, cr, a0, fb, a1, a2, fc, fd int32
	var cs, iu, a3, fe, iv, ff, iw, ct, cu, ix, a4, a5, fg, fh, fi, iy int32
	var fj, cv, cw, aa, iz, fk, cx, iA, fl, cy, iB, fm, iC, fn, iD, o int32
	var iE, iF, fo, iG, iH, cz, cA, cB, fp, iI, iJ, fq, iK, a6, iL int32
	var iM, q, iN, iO, iP, iQ, fr, fs, ft, fu, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int64
	C = 0
	fv = m.G0
	c = fv - 240
	m.G0 = c
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	iM = *(*int64)(unsafe.Add(a, uint32(fw-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+236)) = uint32(iM)
	r = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = r
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = fx
	cC = c + 236
	m.StepsLeft = b - 1
	fy = Fn10933(m, l0, cC, 6, 25531456, 25531448)
	a = m.M
	b = m.StepsLeft
	if fy != 0 {
		goto Z
	}
	fp = C
aa:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+228))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iJ
	m.G0 = c + 240
	m.StepsLeft = b
	return fp
h:
	fq = 0
	iK = m.G0
	a6 = iK - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(a6))) = fq
	m.StepsLeft = b - 1
	iL = Fn10873(m, 8584077, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[283])) = iL
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+236))
	q = *(*int64)(unsafe.Add(a, uint32(fz+24)))
	if q&-4294967296 == -523986010112 {
		goto ab
	}
	a8 = 31
	fA = base.I32_wrap_i64(int64(uint64(q)>>28)) & a8
	*(*uint8)(unsafe.Add(a, uint32(c)+210)) = uint8(fA)
	R = base.I32_wrap_i64(q)
	fB = int32(uint32(R)>>23) & a8
	*(*uint8)(unsafe.Add(a, uint32(c)+209)) = uint8(fB)
	cD = 127
	s = 1
	fC = int32(uint32(R)>>16)&cD - s
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(fC)
	fD = int32(uint32(R)>>9)&cD - s
	*(*uint8)(unsafe.Add(a, uint32(c)+207)) = uint8(fD)
	fE = int32(uint32(R)>>4)&a8 + s
	*(*uint8)(unsafe.Add(a, uint32(c)+206)) = uint8(fE)
	cE = 15
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(R&cE<<(uint(s)%32))+uint32(_consts[355]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(fF)
	cF = 3
	cG = base.I32_wrap_i64(int64(uint64(q)>>33)) & cE
	cH = base.I32_wrap_i64(int64(uint64(q)>>39)) & s
	ab = base.I32_wrap_i64(int64(uint64(q)>>43)) & s
	ac = base.I32_wrap_i64(int64(uint64(q)>>41)) & cF
	ad = base.I32_wrap_i64(int64(uint64(q)>>40)) & s
	cI = base.I32_wrap_i64(int64(uint64(q)>>37)) & cF
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+226)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+225)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+220)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = cG
	m.StepsLeft = b - 1
	cJ = Fn7759(m, l0, cC)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto ad
	}
	t = c + 24
	fH = m.G0
	l = fH - 32
	m.G0 = l
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cK
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	p = l + 28
	fI = *(*int32)(unsafe.Add(a, uint32(p)))
	if cK < fI {
		goto J
	}
	if a9 == 0 {
		goto ae
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if 0 < cL {
		goto af
	}
	m.StepsLeft = b - 1
	cM = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		goto ag
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	S = Fn9979(m, cM, fJ, p)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < fK {
		goto ah
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 7
	fP = *(*int32)(unsafe.Add(a, uint32(S)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	m.StepsLeft = b - 1
	m.T0[fQ].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
J:
	n = 0
e:
	cN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cN <= 0 {
		goto aj
	}
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(f2)
	if cN == 7 {
		goto ak
	}
	c1 = 4
al:
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(c1)
i:
	m.G0 = l + 32
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	switch f5 {
	case 0:
		goto am
	default:
	case 2:
		goto an
	case 4:
		goto ao
	case 6:
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+207)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = a7
	cG = 6
	cH = C
	ab = C
	ac = C
	ad = C
	cI = a7
	goto ac
o:
	*(*int32)(unsafe.Add(a, uint32(cB))) = cz
	fp = cA
	goto aa
ad:
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 192
	cz = fG
	cA = 0
	cB = r
	goto o
ae:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	n = 0
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	n = 0
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(p))) = 7
	n = 0
	goto e
ah:
	fL = *(*int32)(unsafe.Add(a, uint32(S)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	m.StepsLeft = b - 1
	m.T0[fM].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < fN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 7
	n = 0
	goto e
ai:
	iN = *(*int64)(unsafe.Add(a, _consts[356]))
	*(*int64)(unsafe.Add(a, uint32(u))) = iN
	fO = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fO
	iO = *(*int64)(unsafe.Add(a, _consts[358]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = iO
	iP = *(*int64)(unsafe.Add(a, _consts[359]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = iP
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = S
	n = u
	goto e
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c3 != 0 {
		goto aq
	}
	if n == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto i
L:
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(c2)
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(f3)
	goto K
aj:
	if n == 0 {
		goto ar
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cO != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 16
	c2 = 4
	goto L
ar:
	fR = 0
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fR)
	goto i
au:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(f1)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ba)
	goto K
as:
	cP = cO
	ba = C
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, n, l+24, l+28)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if 0 < cR {
		goto aw
	}
	if cQ == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cQ
	fS = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fS
	iQ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = iQ
	bb = l + 8
	fT = *(*int32)(unsafe.Add(a, uint32(bb)))
	switch fT - 3 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
az:
	D = 3
f:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if c0 != 0 {
		cP = c0
		ba = int32(int64(int32(1)<<(uint(D)%32)) | int64(ba))
		goto av
	}
	goto at
aw:
	if cR == 7 {
		goto aA
	}
	cS = 4
aB:
	c2 = cS
	goto L
aA:
	cS = 2
	goto aB
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(cT)))
	cW = 16711935
	cX = base.I32_rotr(cV&cW, int32(8)) | base.I32_rotr(cV, int32(24))&cW
	cY = 1835101817
	if base.B2i32(uint32(cY) < uint32(cX))-base.B2i32(uint32(cX) < uint32(cY)) != 0 {
		goto aD
	}
	cZ = 1
aE:
	D = cZ
	goto f
ax:
	cU = 2
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bc = ae + cU
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fV^28271|(fW^101) == 0 {
		D = cU
		goto f
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fX^30580|(fY^111) == 0 {
		D = 4
		goto f
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fZ^25958|(f0^119) != 0 {
		goto az
	}
	D = 0
	goto f
ay:
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fU != 1869768058 {
		goto aC
	}
	D = 5
	goto f
aD:
	cZ = 3
	goto aE
ak:
	c1 = 2
	goto al
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(bd == 0)|base.B2i32(bd == 25542640) != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = f4
aG:
	m.StepsLeft = b - 1
	m.T0[c4].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	goto i
aF:
	c4 = c3
	goto aG
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	iE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	fo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dQ != fo {
		goto aH
	}
aI:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+192))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+196))
	cz = iH
	cA = o
	cB = iG
	goto o
aJ:
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[322])))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+1288))
	es = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if es == hQ {
		goto aK
	}
	eF = es
aL:
	b8 = eF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	if b8 == 0 {
		goto h
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eG = h1 + b8<<4
	*(*int32)(unsafe.Add(a, uint32(eG-8))) = hP
	*(*int64)(unsafe.Add(a, uint32(eG-16))) = base.I64_extend_i32_u(bX) | -489626271744
	if ac == 3 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	il = Fn7699(m, l0, c+204, d)
	a = m.M
	b = m.StepsLeft
	if il == 0 {
		goto aO
	}
	i3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+200)))
	im = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[322])))
	io = *(*int32)(unsafe.Add(a, uint32(in)+1452))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if e7 == ip {
		goto aP
	}
	fk = e7
aQ:
	cx = fk + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cx
	if cx == 0 {
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fl = iA + cx<<4
	*(*int32)(unsafe.Add(a, uint32(fl-8))) = io
	*(*int64)(unsafe.Add(a, uint32(fl-16))) = i3 | -498216206336
	cy = 0
	m.StepsLeft = b - 1
	iB = Fn7700(m, l0, c+204, d)
	a = m.M
	b = m.StepsLeft
	if iB == cy {
		o = cy
		goto a
	}
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fm
	iC = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(iC)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	fn = Fn5438(m, l0, d, c+8)
	a = m.M
	b = m.StepsLeft
	if fn == fm {
		o = cy
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(iD-16))) = base.I64_extend_i32_u(fn) | -498216206336
	o = 1
	goto a
j:
	hM = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 192
	cz = hM
	cA = 0
	cB = r
	goto o
an:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto j
am:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	T = base.I32_popcnt(v)
	be = 0
	m.StepsLeft = b - 1
	e = Fn1181(m, l0, T, be, be)
	a = m.M
	b = m.StepsLeft
	if e == be {
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = f8 - 16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if uint32(T) < uint32(c7) {
		goto aR
	}
	da = c6
aS:
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = T
	if v&32 == 0 {
		goto aT
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[322])))
	dc = *(*int32)(unsafe.Add(a, uint32(gn)+2100))
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(dc) | -489626271744
	f = *(*int32)(unsafe.Add(a, uint32(dc&-1048576)))
	if f == 0 {
		goto aU
	}
	V = 1
	gp = *(*int32)(unsafe.Add(a, uint32(db-16)))
	w = int32(uint32(gp) >> 21)
	dd = *(*int32)(unsafe.Add(a, uint32(f)+188))
	bh = e | V
	if dd != bh {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(w) < uint32(E) {
		goto aV
	}
	gr = *(*int32)(unsafe.Add(a, uint32(f)+196))
	df = gr + E
	if uint32(df) < uint32(w) {
		goto p
	}
	bi = w + V
	bj = df
aW:
	if uint32(w) < uint32(E) {
		goto aX
	}
	bk = E
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bk
	if uint32(bi) < uint32(bj) {
		goto aZ
	}
	dg = bi
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = dg - bk
a1:
	F = V
M:
	if v&4 == 0 {
		goto a2
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(dh-16)))
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[322])))
	di = *(*int32)(unsafe.Add(a, uint32(gz)+1392))
	*(*int64)(unsafe.Add(a, uint32(dh+F<<3))) = base.I64_extend_i32_u(di) | -489626271744
	dj = F + 1
	g = *(*int32)(unsafe.Add(a, uint32(di&-1048576)))
	if g == 0 {
		H = dj
		goto N
	}
	ag = 1
	x = int32(uint32(gx)>>21) + F
	dk = *(*int32)(unsafe.Add(a, uint32(g)+188))
	bl = e | ag
	if dk != bl {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(x) < uint32(G) {
		goto a3
	}
	gB = *(*int32)(unsafe.Add(a, uint32(g)+196))
	dm = gB + G
	if uint32(dm) < uint32(x) {
		goto q
	}
	bm = x + ag
	bn = dm
a4:
	if uint32(x) < uint32(G) {
		goto a5
	}
	bo = G
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = bo
	if uint32(bm) < uint32(bn) {
		goto a7
	}
	dn = bm
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = dn - bo
a9:
	H = dj
N:
	if v&16 == 0 {
		goto ba
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(do-16)))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[322])))
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+1884))
	*(*int64)(unsafe.Add(a, uint32(do+H<<3))) = base.I64_extend_i32_u(dp) | -489626271744
	dq = H + 1
	h = *(*int32)(unsafe.Add(a, uint32(dp&-1048576)))
	if h == 0 {
		J = dq
		goto O
	}
	ah = 1
	y = int32(uint32(gH)>>21) + H
	dr = *(*int32)(unsafe.Add(a, uint32(h)+188))
	bp = e | ah
	if dr != bp {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(y) < uint32(I) {
		goto bb
	}
	gL = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dt = gL + I
	if uint32(dt) < uint32(y) {
		goto r
	}
	bq = y + ah
	br = dt
bc:
	if uint32(y) < uint32(I) {
		goto bd
	}
	bs = I
be:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bs
	if uint32(bq) < uint32(br) {
		goto bf
	}
	du = bq
bg:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = du - bs
bh:
	J = dq
O:
	if v&1 == 0 {
		goto bi
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(dv-16)))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[322])))
	dw = *(*int32)(unsafe.Add(a, uint32(gT)+548))
	*(*int64)(unsafe.Add(a, uint32(dv+J<<3))) = base.I64_extend_i32_u(dw) | -489626271744
	dx = J + 1
	i = *(*int32)(unsafe.Add(a, uint32(dw&-1048576)))
	if i == 0 {
		L = dx
		goto P
	}
	ai = 1
	z = int32(uint32(gR)>>21) + J
	dy = *(*int32)(unsafe.Add(a, uint32(i)+188))
	bt = e | ai
	if dy != bt {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(z) < uint32(K) {
		goto bj
	}
	gV = *(*int32)(unsafe.Add(a, uint32(i)+196))
	dA = gV + K
	if uint32(dA) < uint32(z) {
		goto s
	}
	bu = z + ai
	bv = dA
bk:
	if uint32(z) < uint32(K) {
		goto bl
	}
	bw = K
bm:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bw
	if uint32(bu) < uint32(bv) {
		goto bn
	}
	dB = bu
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = dB - bw
bp:
	L = dx
P:
	if v&2 == 0 {
		goto bq
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dC-16)))
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[322])))
	dD = *(*int32)(unsafe.Add(a, uint32(g3)+1044))
	*(*int64)(unsafe.Add(a, uint32(dC+L<<3))) = base.I64_extend_i32_u(dD) | -489626271744
	dE = L + 1
	j = *(*int32)(unsafe.Add(a, uint32(dD&-1048576)))
	if j == 0 {
		ak = dE
		goto Q
	}
	aj = 1
	A = int32(uint32(g1)>>21) + L
	dF = *(*int32)(unsafe.Add(a, uint32(j)+188))
	bx = e | aj
	if dF != bx {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(A) < uint32(N) {
		goto br
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	dH = g5 + N
	if uint32(dH) < uint32(A) {
		goto t
	}
	by = A + aj
	bz = dH
bs:
	if uint32(A) < uint32(N) {
		goto bt
	}
	bA = N
bu:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bA
	if uint32(by) < uint32(bz) {
		goto bv
	}
	dI = by
bw:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = dI - bA
bx:
	ak = dE
Q:
	if v&8 == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(dJ-16)))
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[322])))
	dK = *(*int32)(unsafe.Add(a, uint32(hd)+1400))
	*(*int64)(unsafe.Add(a, uint32(dJ+ak<<3))) = base.I64_extend_i32_u(dK) | -489626271744
	k = *(*int32)(unsafe.Add(a, uint32(dK&-1048576)))
	if k == 0 {
		goto u
	}
	al = 1
	B = int32(uint32(hb)>>21) + ak
	dL = *(*int32)(unsafe.Add(a, uint32(k)+188))
	bB = e | al
	if dL != bB {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(B) < uint32(O) {
		goto by
	}
	hf = *(*int32)(unsafe.Add(a, uint32(k)+196))
	dN = hf + O
	if uint32(dN) < uint32(B) {
		goto v
	}
	bC = B + al
	bD = dN
bz:
	if uint32(B) < uint32(O) {
		goto bA
	}
	bE = O
bB:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = bE
	if uint32(bC) < uint32(bD) {
		goto bC
	}
	dO = bC
bD:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = dO - bE
u:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = r
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bF
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | dP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	dQ = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	fs = *(*int64)(unsafe.Add(a, uint32(hn+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dP
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[322])))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hq
	ft = -489626271744
	if fs&-4294967296 == -523986010112 {
		goto bE
	}
	fu = fs&4294967295 | ft
bF:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fu
	if ad != 0 {
		goto bG
	}
	am = 8482808
bH:
	if ad != 0 {
		goto bI
	}
	P = 8
bJ:
	if uint32(P) <= 2 {
		goto bK
	}
	if uint32(P) < 1073741823 {
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hr + dY
	dZ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dZ)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hs - dY
	bI = dZ
bL:
	if bI == 0 {
		o = bF
		goto a
	}
	d = c + 40
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[322])))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+1888))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d1 == hx {
		goto bM
	}
	ee = d1
bN:
	bT = ee + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bT
	if bT == 0 {
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ef = hI + bT<<4
	*(*int32)(unsafe.Add(a, uint32(ef-8))) = hw
	*(*int64)(unsafe.Add(a, uint32(ef-16))) = base.I64_extend_i32_u(bI) | -489626271744
	eg = 2
	eh = ac << (uint(eg) % 32)
	bU = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[360])))
	X = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[361])))
	if uint32(X) <= uint32(eg) {
		goto bO
	}
	if uint32(X) < 1073741823 {
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hJ + ep
	eq = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, eq)
	a = m.M
	b = m.StepsLeft
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hK - ep
	bX = eq
bP:
	if bX != 0 {
		goto aJ
	}
	o = 0
	goto a
ap:
	if l0 != 0 {
		goto bQ
	}
bR:
	goto j
ao:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto j
bQ:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = f6 + c5
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = f7 - c5
	goto bR
aR:
	f9 = m.G1
	bf = T << 3
	c8 = c7 - T
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fr = *(*int64)(unsafe.Add(a, uint32(ga+bf)))
	if uint64(fr) < 18446743571198377984 {
		goto g
	}
	U = base.I32_wrap_i64(fr)
	af = U & -1048576
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	if gb != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(af)+32))
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)+8))))
	if gc == 0 {
		goto g
	}
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(U)>>6)&16380-192)))))
	if int32(uint32(gd)>>(uint(int32(uint32(U)>>3))%32))&1 != 0 {
		goto g
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if ge == 1 {
		goto bT
	}
bU:
	gi = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(U&-4096)+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj<<2)+uint32(_consts[318])))
	m.StepsLeft = b - 1
	Fn3508(m, gi, U, gk)
	a = m.M
	b = m.StepsLeft
g:
	c9 = c8 - 1
	if c9 != 0 {
		bf = bf + 8
		c8 = c9
		goto bS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = gl - 16
	goto aS
bT:
	gf = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	gh = *(*int32)(unsafe.Add(a, uint32(f9+172)))
	if gg != gh {
		goto g
	}
	goto bU
aT:
	F = 0
	goto M
aU:
	F = 1
	goto M
p:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if gs != 1 {
		goto w
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bh&-1048576)))
	if gt != 0 {
		goto w
	}
	if dd != 0 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = bh
	gv = *(*int32)(unsafe.Add(a, uint32(f)+172))
	gw = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(gv) < uint32(gw) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
w:
	goto a1
aV:
	de = w + V
	if uint32(de) < uint32(E) {
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bi = de
	bj = gq + E
	goto aW
aX:
	bk = w
	goto aY
aZ:
	dg = bj
	goto a0
bX:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	gu = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		goto bX
	}
	goto bW
a2:
	H = F
	goto N
q:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if gC != 1 {
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bl&-1048576)))
	if gD != 0 {
		goto x
	}
	if dk != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = bl
	gF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	gG = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(gF) < uint32(gG) {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
x:
	goto a9
a3:
	dl = x + ag
	if uint32(dl) < uint32(G) {
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bm = dl
	bn = gA + G
	goto a4
a5:
	bo = x
	goto a6
a7:
	dn = bn
	goto a8
b0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	gE = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		goto b0
	}
	goto bZ
ba:
	J = H
	goto O
r:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if gM != 1 {
		goto y
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bp&-1048576)))
	if gN != 0 {
		goto y
	}
	if dr != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = bp
	gP = *(*int32)(unsafe.Add(a, uint32(h)+172))
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(gP) < uint32(gQ) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
y:
	goto bh
bb:
	ds = y + ah
	if uint32(ds) < uint32(I) {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bq = ds
	br = gK + I
	goto bc
bd:
	bs = y
	goto be
bf:
	du = br
	goto bg
b3:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.StepsLeft = b - 1
	gO = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto b3
	}
	goto b2
bi:
	L = J
	goto P
s:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if gW != 1 {
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bt&-1048576)))
	if gX != 0 {
		goto z
	}
	if dy != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = bt
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+172))
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(gZ) < uint32(g0) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
z:
	goto bp
bj:
	dz = z + ai
	if uint32(dz) < uint32(K) {
		goto s
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bu = dz
	bv = gU + K
	goto bk
bl:
	bw = z
	goto bm
bn:
	dB = bv
	goto bo
b6:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	gY = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		goto b6
	}
	goto b5
bq:
	ak = L
	goto Q
t:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if g6 != 1 {
		goto A
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bx&-1048576)))
	if g7 != 0 {
		goto A
	}
	if dF != 0 {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = bx
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(g9) < uint32(ha) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
A:
	goto bx
br:
	dG = A + aj
	if uint32(dG) < uint32(N) {
		goto t
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	by = dG
	bz = g4 + N
	goto bs
bt:
	bA = A
	goto bu
bv:
	dI = bz
	goto bw
b9:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	m.StepsLeft = b - 1
	g8 = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if g8 == 0 {
		goto b9
	}
	goto b8
v:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if hg != 1 {
		goto B
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bB&-1048576)))
	if hh != 0 {
		goto B
	}
	if dL != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = bB
	hj = *(*int32)(unsafe.Add(a, uint32(k)+172))
	hk = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(hj) < uint32(hk) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
B:
	goto u
by:
	dM = B + al
	if uint32(dM) < uint32(O) {
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bC = dM
	bD = he + O
	goto bz
bA:
	bE = B
	goto bB
bC:
	dO = bD
	goto bD
cc:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	hi = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if hi == 0 {
		goto cc
	}
	goto cb
bE:
	fu = ft
	goto bF
bG:
	am = 8482800
	goto bH
bI:
	P = 7
	goto bJ
C:
	bI = bH
	goto bL
b:
	m.StepsLeft = b - 1
	ht = Fn5977(m, l0, am, P, 0)
	a = m.M
	b = m.StepsLeft
	bH = ht
	goto C
cd:
	d0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[320])))
	if d0 != 0 {
		bH = d0
		goto C
	}
	goto b
bK:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if P == 0 {
		goto cd
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[362])))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if P == 1 {
		goto ce
	}
	if base.I32_extend8_s(bG) < 0 {
		goto b
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[286]))))
	if dT == 255 {
		goto b
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(am)+1)))
	if dU < 0 {
		goto b
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[286]))))
	if dV == 255 {
		goto b
	}
	dW = dS + dT<<8 + dV<<2
cf:
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX == 0 {
		goto b
	}
	bH = dX
	goto C
ce:
	dW = dS + bG<<2 + 16384
	goto cf
bM:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an == c+64 {
		goto cg
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao == 0 {
		goto ch
	}
	if uint32(ao) <= 67108863 {
		goto ci
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK&1 != 0 {
		goto cj
	}
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+74)) = uint8(hy)
	W = 0
k:
	if W == 0 {
		o = bF
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ee = hH
	goto bN
D:
	bL = ap << 4
	m.StepsLeft = b - 1
	aq = Fn1061(m, bL)
	a = m.M
	b = m.StepsLeft
	if c+64 == an {
		goto ck
	}
	if aq == 0 {
		goto cl
	}
	bP = an
	bQ = aq
cm:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hF == 0 {
		goto cn
	}
	aw = bQ
	ax = bP
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = iU
	ea = 16
	eb = ax + ea
	ec = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eb) < uint32(ec+hG<<4) {
		aw = aw + ea
		ax = eb
		goto co
	}
	ed = ec
cp:
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	bR = bQ
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	bS = 1
S:
	W = bS
	goto k
cg:
	ap = 16
	goto D
ch:
	ap = 1
	goto D
ci:
	bJ = 1
	d2 = ao << 5
	ap = ao<<(uint(bJ)%32) | base.B2i32(15 < uint32(bJ<<(uint(0-base.I32_clz(d2-bJ))%32)-d2))
	goto D
cj:
	m.StepsLeft = b - 1
	Fn6732(m, bK&-2)
	a = m.M
	b = m.StepsLeft
	W = 0
	goto k
ck:
	if aq == 0 {
		goto cq
	}
	bN = an
	as = aq
cr:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d5 == 0 {
		bR = as
		goto R
	}
	at = as
	au = bN
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(at))) = iS
	d6 = 16
	d7 = au + d6
	if uint32(d7) < uint32(bN+d5<<4) {
		at = at + d6
		au = d7
		goto cs
	}
	bR = as
	goto R
cq:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM&1 == 0 {
		goto ct
	}
	ar = 0
	d3 = bM & -2
	hA = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	m.StepsLeft = b - 1
	d4 = Fn5610(m, hA, ar, bL, ar, d3)
	a = m.M
	b = m.StepsLeft
	if d4 == ar {
		bS = ar
		goto S
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = hB
	as = d4
	goto cr
ct:
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+73)) = uint8(hz)
	W = 0
	goto k
cl:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&1 == 0 {
		goto cu
	}
	av = 0
	d8 = bO & -2
	hD = *(*int32)(unsafe.Add(a, uint32(d8)+112))
	m.StepsLeft = b - 1
	d9 = Fn5610(m, hD, av, bL, av, d8)
	a = m.M
	b = m.StepsLeft
	if d9 == av {
		bS = av
		goto S
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = hE
	bQ = d9
	goto cm
cu:
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+73)) = uint8(hC)
	W = 0
	goto k
cn:
	ed = bP
	goto cp
E:
	bX = bW
	goto bP
c:
	m.StepsLeft = b - 1
	hL = Fn5977(m, l0, bU, X, 0)
	a = m.M
	b = m.StepsLeft
	bW = hL
	goto E
cv:
	er = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[320])))
	if er != 0 {
		bW = er
		goto E
	}
	goto c
bO:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X == 0 {
		goto cv
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[362])))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if X == 1 {
		goto cw
	}
	if base.I32_extend8_s(bV) < 0 {
		goto c
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[286]))))
	if ek == 255 {
		goto c
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(bU)+1)))
	if el < 0 {
		goto c
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[286]))))
	if em == 255 {
		goto c
	}
	en = ej + ek<<8 + em<<2
cx:
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if eo == 0 {
		goto c
	}
	bW = eo
	goto E
cw:
	en = ej + bV<<2 + 16384
	goto cx
aK:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay == c+64 {
		goto cy
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az == 0 {
		goto cz
	}
	if uint32(az) <= 67108863 {
		goto cA
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ&1 != 0 {
		goto cB
	}
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ)+74)) = uint8(hR)
	Y = 0
l:
	if Y == 0 {
		goto cC
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eF = h0
	goto aL
F:
	b0 = aA << 4
	m.StepsLeft = b - 1
	aB = Fn1061(m, b0)
	a = m.M
	b = m.StepsLeft
	if c+64 == ay {
		goto cD
	}
	if aB == 0 {
		goto cE
	}
	b4 = ay
	b5 = aB
cF:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hY == 0 {
		goto cG
	}
	aH = b5
	aI = b4
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = iY
	eB = 16
	eC = aI + eB
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eC) < uint32(eD+hZ<<4) {
		aH = aH + eB
		aI = eC
		goto cH
	}
	eE = eD
cI:
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
	b6 = b5
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	b7 = 1
U:
	Y = b7
	goto l
cy:
	aA = 16
	goto F
cz:
	aA = 1
	goto F
cA:
	bY = 1
	et = az << 5
	aA = az<<(uint(bY)%32) | base.B2i32(15 < uint32(bY<<(uint(0-base.I32_clz(et-bY))%32)-et))
	goto F
cB:
	m.StepsLeft = b - 1
	Fn6732(m, bZ&-2)
	a = m.M
	b = m.StepsLeft
	Y = 0
	goto l
cD:
	if aB == 0 {
		goto cJ
	}
	b2 = ay
	aD = aB
cK:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ew == 0 {
		b6 = aD
		goto T
	}
	aE = aD
	aF = b2
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = iW
	ex = 16
	ey = aF + ex
	if uint32(ey) < uint32(b2+ew<<4) {
		aE = aE + ex
		aF = ey
		goto cL
	}
	b6 = aD
	goto T
cJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&1 == 0 {
		goto cM
	}
	aC = 0
	eu = b1 & -2
	hT = *(*int32)(unsafe.Add(a, uint32(eu)+112))
	m.StepsLeft = b - 1
	ev = Fn5610(m, hT, aC, b0, aC, eu)
	a = m.M
	b = m.StepsLeft
	if ev == aC {
		b7 = aC
		goto U
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = hU
	aD = ev
	goto cK
cM:
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(hS)
	Y = 0
	goto l
cE:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3&1 == 0 {
		goto cN
	}
	aG = 0
	ez = b3 & -2
	hW = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	m.StepsLeft = b - 1
	eA = Fn5610(m, hW, aG, b0, aG, ez)
	a = m.M
	b = m.StepsLeft
	if eA == aG {
		b7 = aG
		goto U
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = hX
	b5 = eA
	goto cF
cN:
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+73)) = uint8(hV)
	Y = 0
	goto l
cG:
	eE = b4
	goto cI
cC:
	o = 0
	goto a
aM:
	eH = 0
	if ab != 0 {
		goto cO
	}
	aJ = 8408969
cP:
	if ab != 0 {
		goto cQ
	}
	Q = 5
cR:
	if uint32(Q) <= 2 {
		goto cS
	}
	if uint32(Q) < 1073741823 {
		goto d
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = h2 + eP
	eQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, eQ)
	a = m.M
	b = m.StepsLeft
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = h3 - eP
	cb = eQ
cT:
	if cb == 0 {
		o = eH
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[322])))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+212))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if eS == h8 {
		goto cU
	}
	e5 = eS
cV:
	cm = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cm
	if cm == 0 {
		goto h
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e6 = ik + cm<<4
	*(*int32)(unsafe.Add(a, uint32(e6-8))) = h7
	*(*int64)(unsafe.Add(a, uint32(e6-16))) = base.I64_extend_i32_u(cb) | -489626271744
	goto aN
cO:
	aJ = 8492390
	goto cP
cQ:
	Q = 4
	goto cR
G:
	cb = ca
	goto cT
d:
	m.StepsLeft = b - 1
	h4 = Fn5977(m, l0, aJ, Q, 0)
	a = m.M
	b = m.StepsLeft
	ca = h4
	goto G
cW:
	eR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[320])))
	if eR != 0 {
		ca = eR
		goto G
	}
	goto d
cS:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Q == 0 {
		goto cW
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[362])))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if Q == 1 {
		goto cX
	}
	if base.I32_extend8_s(b9) < 0 {
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[286]))))
	if eK == 255 {
		goto d
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+1)))
	if eL < 0 {
		goto d
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[286]))))
	if eM == 255 {
		goto d
	}
	eN = eJ + eK<<8 + eM<<2
cY:
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO == 0 {
		goto d
	}
	ca = eO
	goto G
cX:
	eN = eJ + b9<<2 + 16384
	goto cY
cU:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aK == c+64 {
		goto cZ
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL == 0 {
		goto c0
	}
	if uint32(aL) <= 67108863 {
		goto c1
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if cd&1 != 0 {
		goto c2
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+74)) = uint8(h9)
	Z = 0
m:
	if Z == 0 {
		o = eH
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e5 = ij
	goto cV
H:
	ce = aM << 4
	m.StepsLeft = b - 1
	aN = Fn1061(m, ce)
	a = m.M
	b = m.StepsLeft
	if c+64 == aK {
		goto c3
	}
	if aN == 0 {
		goto c4
	}
	ci = aK
	cj = aN
c5:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ih == 0 {
		goto c6
	}
	aT = cj
	aU = ci
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = i2
	e1 = 16
	e2 = aU + e1
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e2) < uint32(e3+ii<<4) {
		aT = aT + e1
		aU = e2
		goto c7
	}
	e4 = e3
c8:
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	ck = cj
V:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ck
	cl = 1
W:
	Z = cl
	goto m
cZ:
	aM = 16
	goto H
c0:
	aM = 1
	goto H
c1:
	cc = 1
	eT = aL << 5
	aM = aL<<(uint(cc)%32) | base.B2i32(15 < uint32(cc<<(uint(0-base.I32_clz(eT-cc))%32)-eT))
	goto H
c2:
	m.StepsLeft = b - 1
	Fn6732(m, cd&-2)
	a = m.M
	b = m.StepsLeft
	Z = 0
	goto m
c3:
	if aN == 0 {
		goto c9
	}
	cg = aK
	aP = aN
da:
	eW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eW == 0 {
		ck = aP
		goto V
	}
	aQ = aP
	aR = cg
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = i0
	eX = 16
	eY = aR + eX
	if uint32(eY) < uint32(cg+eW<<4) {
		aQ = aQ + eX
		aR = eY
		goto db
	}
	ck = aP
	goto V
c9:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if cf&1 == 0 {
		goto dc
	}
	aO = 0
	eU = cf & -2
	ib = *(*int32)(unsafe.Add(a, uint32(eU)+112))
	m.StepsLeft = b - 1
	eV = Fn5610(m, ib, aO, ce, aO, eU)
	a = m.M
	b = m.StepsLeft
	if eV == aO {
		cl = aO
		goto W
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = ic
	aP = eV
	goto da
dc:
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+73)) = uint8(ia)
	Z = 0
	goto m
c4:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch&1 == 0 {
		goto dd
	}
	aS = 0
	eZ = ch & -2
	ie = *(*int32)(unsafe.Add(a, uint32(eZ)+112))
	m.StepsLeft = b - 1
	e0 = Fn5610(m, ie, aS, ce, aS, eZ)
	a = m.M
	b = m.StepsLeft
	if e0 == aS {
		cl = aS
		goto W
	}
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = ig
	cj = e0
	goto c5
dd:
	id = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+73)) = uint8(id)
	Z = 0
	goto m
c6:
	e4 = ci
	goto c8
aO:
	o = 0
	goto a
aP:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV == c+64 {
		goto de
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == 0 {
		goto df
	}
	if uint32(aW) <= 67108863 {
		goto dg
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if co&1 != 0 {
		goto dh
	}
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+74)) = uint8(iq)
	aa = 0
n:
	if aa == 0 {
		goto di
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fk = iz
	goto aQ
I:
	cp = aX << 4
	m.StepsLeft = b - 1
	aY = Fn1061(m, cp)
	a = m.M
	b = m.StepsLeft
	if c+64 == aV {
		goto dj
	}
	if aY == 0 {
		goto dk
	}
	ct = aV
	cu = aY
dl:
	ix = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ix == 0 {
		goto dm
	}
	a4 = cu
	a5 = ct
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = i7
	fg = 16
	fh = a5 + fg
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(fh) < uint32(fi+iy<<4) {
		a4 = a4 + fg
		a5 = fh
		goto dn
	}
	fj = fi
do:
	m.StepsLeft = b - 1
	Fn1062(m, fj)
	a = m.M
	b = m.StepsLeft
	cv = cu
X:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cv
	cw = 1
Y:
	aa = cw
	goto n
de:
	aX = 16
	goto I
df:
	aX = 1
	goto I
dg:
	cn = 1
	e8 = aW << 5
	aX = aW<<(uint(cn)%32) | base.B2i32(15 < uint32(cn<<(uint(0-base.I32_clz(e8-cn))%32)-e8))
	goto I
dh:
	m.StepsLeft = b - 1
	Fn6732(m, co&-2)
	a = m.M
	b = m.StepsLeft
	aa = 0
	goto n
dj:
	if aY == 0 {
		goto dp
	}
	cr = aV
	a0 = aY
dq:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fb == 0 {
		cv = a0
		goto X
	}
	a1 = a0
	a2 = cr
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = i5
	fc = 16
	fd = a2 + fc
	if uint32(fd) < uint32(cr+fb<<4) {
		a1 = a1 + fc
		a2 = fd
		goto dr
	}
	cv = a0
	goto X
dp:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq&1 == 0 {
		goto ds
	}
	aZ = 0
	e9 = cq & -2
	is = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	m.StepsLeft = b - 1
	fa = Fn5610(m, is, aZ, cp, aZ, e9)
	a = m.M
	b = m.StepsLeft
	if fa == aZ {
		cw = aZ
		goto Y
	}
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = it
	a0 = fa
	goto dq
ds:
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+73)) = uint8(ir)
	aa = 0
	goto n
dk:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if cs&1 == 0 {
		goto dt
	}
	a3 = 0
	fe = cs & -2
	iv = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	m.StepsLeft = b - 1
	ff = Fn5610(m, iv, a3, cp, a3, fe)
	a = m.M
	b = m.StepsLeft
	if ff == a3 {
		cw = a3
		goto Y
	}
	iw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = iw
	cu = ff
	goto dl
dt:
	iu = 1
	*(*uint8)(unsafe.Add(a, uint32(cs)+73)) = uint8(iu)
	aa = 0
	goto n
dm:
	fj = ct
	goto do
di:
	o = 0
	goto a
aH:
	m.StepsLeft = b - 1
	Fn1062(m, fo)
	a = m.M
	b = m.StepsLeft
	goto aI
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var k4, ec, fX, bS, k5, k6, k7, k8, ed, fY, bT, k9, la, lb, lc, ld int64
	var A, bU, le, lf, lg, L, fZ, lh, aR, li, f0, ee, lj, aS, lk, ll int64
	var lm, ln, lo, lp, f1, bV, lq, lr, f2, f3, ls, bW, f4, lt, lu, f5 int64
	var lv, f6, bX, q, lw, ef, aT, lx, g, ly, lz, lA, lB, lC, eg, f7 int64
	var bY, lD, lE, f8, f9, lF, bZ, ga, lG, lH, gb, lI, lJ, lK, lL, lM int64
	var lN, gc, lO, lP, lQ, lR, gd, b0, lS, lT, ge, gf, lU, b1, gg, lV int64
	var lW, gh, lX, gi, aU, yB, eh, gj, lY, gk, lZ, b2, l4, gl, gm, l5 int64
	var aV, l6, l7, l8, l9, ma, gn, b3, mb, mc, gp, md, me, b4, gq, mf int64
	var mg, mh, gr, ei, mi, mj, N, aW, mk, b5, gs, ml, mm, b6, mn, mo int64
	var mp, ej, mq, mr, ms, mt, O, P, Q, R, gt, yC, mu, ek, el, yD int64
	var yE, mv, gu, gv, gw, yF, mw, mx, my, em, gx, b7, mz, mA, mB, mC int64
	var en, gy, b8, mD, mE, mF, mG, mH, B, b9, mI, mJ, mK, S, gz, mL int64
	var aX, mM, gA, eo, mN, aY, mO, mP, mQ, mR, mS, mT, gB, ca, mU, mV int64
	var gC, gD, mW, cb, gE, mX, mY, gF, mZ, gG, cc, r, m0, ep, aZ, m1 int64
	var h, m2, m3, m4, m5, m6, eq, gH, cd, m7, m8, gI, gJ, m9, ce, gK int64
	var na, nb, gL, nc, nd, ne, nf, ng, nh, gM, ni, nj, nk, nl, gN, cf int64
	var nm, nn, gO, gP, no, cg, gQ, np, nq, gR, nr, gS, a0, yG, er, gT int64
	var ns, gU, nt, ch, nu, gV, gW, nv, a1, nw, nx, ny, nz, nA, gX, ci int64
	var nB, nC, gY, nD, nE, cj, gZ, nF, nG, nH, g0, es, nI, nJ, T, a2 int64
	var nK, ck, g1, nL, nM, cl, nN, nO, nP, et, nQ, nR, nS, nT, U, V int64
	var W, X, g2, yH, nU, g3, eu, nV, nW, ev, yI, g4, yJ, nX, nY, nZ int64
	var n0, n1, ew, g5, cm, n2, n3, n4, n5, ex, g6, cn, n6, n7, n8, n9 int64
	var oa, C, co, ob, oc, od, Y, g7, oe, a3, of, g8, ey, og, a4, oh int64
	var oi, oj, ok, ol, om, g9, cp, on, oo, ha, hb, op, cq, hc, oq, or int64
	var hd, os, he, cr, s, ot, ez, a5, ou, i, ov, ow, ox, oy, oz, eA int64
	var hf, cs, oA, oB, hg, hh, oC, ct, hi, oD, oE, hj, oF, oG, oH, oI int64
	var oJ, oK, hk, oL, oM, oN, oO, hl, cu, oP, oQ, hm, hn, oR, cv, ho int64
	var oS, oT, hp, oU, hq, a6, yK, eB, hr, oV, hs, oW, cw, oX, ht, hu int64
	var oY, a7, oZ, o0, o1, o2, o3, hv, cx, o4, o5, hw, o6, o7, cy, hx int64
	var o8, o9, pa, hy, eC, pb, pc, Z, a8, pd, cz, hz, pe, pf, cA, pg int64
	var ph, pi, eD, pj, pk, pl, pm, aa, ab, ac, ad, yL, yM, pn, po, eE int64
	var yN, yO, pp, eF, hA, cB, pq, pr, ps, pt, eG, hB, cC, pu, pv, pw int64
	var px, py, D, cD, pz, pA, pB, ae, hC, pC, a9, pD, hD, eH, pE, ba int64
	var pF, pG, pH, pI, pJ, pK, hE, cE, pL, pM, hF, hG, pN, cF, hH, pO int64
	var pP, hI, pQ, hJ, cG, t, pR, eI, bb, pS, j, pT, pU, pV, pW, pX int64
	var eJ, hK, cH, pY, pZ, hL, hM, p0, cI, hN, p1, p2, hO, p3, p4, p5 int64
	var p6, p7, p8, hP, p9, qa, qb, qc, hQ, cJ, qd, qe, hR, hS, qf, cK int64
	var hT, qg, qh, hU, qi, hV, bc, yP, eK, hW, qj, hX, qk, cL, ql, hY int64
	var hZ, qm, bd, qn, qo, qp, qq, qr, h0, cM, qs, qt, h1, qu, qv, cN int64
	var h2, qw, qx, qy, h3, eL, qz, qA, af, be, qB, cO, h4, qC, qD, cP int64
	var qE, qF, qG, eM, qH, qI, qJ, qK, ag, ah, ai, aj, cQ, h5, qL, eN int64
	var eO, yQ, yR, qM, ak, h6, eP, qN, h7, J, yS, eQ, qO, qP, qQ, qR int64
	var yT, eR, h8, cR, qS, qT, qU, qV, eS, h9, cS, qW, qX, qY, qZ, q0 int64
	var E, cT, q1, q2, q3, al, ia, q4, bf, q5, ib, eT, q6, bg, q7, q8 int64
	var q9, ra, rb, rc, ic, cU, rd, re, id, ie, rf, cV, ig, rg, rh, ih int64
	var ri, ii, cW, u, rj, eU, bh, rk, k, rl, rm, rn, ro, rp, eV, ij int64
	var cX, rq, rr, ik, il, rs, cY, im, rt, ru, in, rv, rw, rx, ry, rz int64
	var rA, io, rB, rC, rD, rE, ip, cZ, rF, rG, iq, ir, rH, c0, is, rI int64
	var rJ, it, rK, iu, bi, yU, eW, iv, rL, iw, rM, c1, rN, ix, iy, rO int64
	var bj, rP, rQ, rR, rS, rT, iz, c2, rU, rV, iA, rW, rX, c3, iB, rY int64
	var rZ, r0, iC, eX, r1, r2, am, bk, r3, c4, iD, r4, r5, c5, r6, r7 int64
	var r8, eY, r9, sa, sb, sc, an, ao, ap, aq, c6, iE, sd, eZ, e0, yV int64
	var yW, se, ar, iF, e1, sf, iG, K, yX, e2, sg, sh, si, sj, yY, sk int64
	var yZ, sl, e3, iH, c7, sm, sn, so, sp, e4, iI, c8, sq, sr, ss, st int64
	var su, F, c9, sv, sw, sx, as, iJ, sy, bl, sz, iK, e5, sA, bm, sB int64
	var sC, sD, sE, sF, sG, iL, da, sH, sI, iM, iN, sJ, db, iO, sK, sL int64
	var iP, sM, iQ, dc, v, sN, e6, bn, sO, l, sP, sQ, sR, sS, sT, e7 int64
	var iR, dd, sU, sV, iS, iT, sW, de, iU, sX, sY, iV, sZ, s0, s1, s2 int64
	var s3, s4, iW, s5, s6, s7, s8, iX, df, s9, ta, iY, iZ, tb, dg, i0 int64
	var tc, td, i1, te, i2, bo, y0, e8, i3, tf, i4, tg, dh, th, i5, i6 int64
	var ti, bp, tj, tk, tl, tm, tn, i7, di, to, tp, i8, tq, tr, dj, i9 int64
	var ts, tt, tu, ja, e9, tv, tw, at, bq, tx, dk, jb, ty, tz, dl, tA int64
	var tB, tC, fa, tD, tE, tF, tG, au, av, aw, ax, jc, dm, tH, tI, fb int64
	var y1, y2, tJ, jd, je, tK, tL, tM, tN, fc, y3, tO, dn, tP, tQ, jf int64
	var tR, y4, tS, tT, y5, tU, jg, fd, tV, fe, jh, do, tW, tX, tY, tZ int64
	var ff, ji, dp, t0, t1, t2, t3, t4, G, dq, t5, t6, t7, ay, jj, t8 int64
	var br, t9, jk, fg, ua, bs, ub, uc, ud, ue, uf, ug, jl, dr, uh, ui int64
	var jm, jn, uj, ds, jo, uk, ul, jp, um, jq, dt, w, un, fh, bt, uo int64
	var n, up, uq, ur, us, ut, fi, jr, du, uu, uv, js, jt, uw, dv, ju int64
	var ux, uy, jv, uz, uA, uB, uC, uD, uE, jw, uF, uG, uH, uI, jx, dw int64
	var uJ, uK, jy, jz, uL, dx, jA, uM, uN, jB, uO, jC, bu, y6, fj, jD int64
	var uP, jE, uQ, dy, uR, jF, jG, uS, bv, uT, uU, uV, uW, uX, jH, dz int64
	var uY, uZ, jI, u0, u1, dA, jJ, u2, u3, u4, jK, fk, u5, u6, az, bw int64
	var u7, dB, jL, u8, u9, dC, va, vb, vc, fl, vd, ve, vf, vg, aA, aB int64
	var aC, aD, jM, dD, vh, vi, fm, y7, y8, vj, jN, jO, vk, vl, vm, vn int64
	var fn, y9, vo, dE, vp, vq, jP, vr, za, vs, vt, zb, vu, jQ, fo, vv int64
	var fp, jR, dF, vw, vx, vy, vz, fq, jS, dG, vA, vB, vC, vD, vE, H int64
	var dH, vF, vG, vH, aE, jT, vI, bx, vJ, jU, fr, vK, by, vL, vM, vN int64
	var vO, vP, vQ, jV, dI, vR, vS, jW, jX, vT, dJ, jY, vU, vV, jZ, vW int64
	var j0, dK, x, vX, fs, bz, vY, o, vZ, v0, v1, v2, v3, ft, j1, dL int64
	var v4, v5, j2, j3, v6, dM, j4, v7, v8, j5, v9, wa, wb, wc, wd, we int64
	var j6, wf, wg, wh, wi, j7, dN, wj, wk, j8, j9, wl, dO, ka, wm, wn int64
	var kb, wo, kc, bA, zc, fu, kd, wp, ke, wq, dP, wr, kf, kg, ws, bB int64
	var wt, wu, wv, ww, wx, kh, dQ, wy, wz, ki, wA, wB, dR, kj, wC, wD int64
	var wE, kk, fv, wF, wG, aF, bC, wH, dS, kl, wI, wJ, dT, wK, wL, wM int64
	var fw, wN, wO, wP, wQ, aG, aH, aI, aJ, aK, fx, fy, zd, km, wR, y int64
	var fz, wS, fA, ze, zf, wT, kn, fB, fC, zg, fD, ko, kp, wU, wV, wW int64
	var zh, wX, kq, fE, wY, kr, dU, dV, wZ, w0, w1, ks, w2, zi, w3, w4 int64
	var zj, w5, kt, fF, w6, fG, ku, dW, w7, w8, w9, xa, fH, kv, dX, xb int64
	var xc, xd, xe, xf, I, dY, xg, xh, xi, aL, kw, xj, bD, xk, kx, fI int64
	var xl, bE, xm, xn, xo, xp, xq, xr, ky, dZ, xs, xt, kz, kA, xu, d0 int64
	var kB, xv, xw, kC, xx, kD, d1, z, xy, fJ, bF, xz, p, xA, xB, xC int64
	var xD, xE, fK, kE, d2, xF, xG, kF, kG, xH, d3, kH, xI, xJ, kI, xK int64
	var xL, xM, xN, xO, xP, kJ, xQ, xR, xS, xT, kK, d4, xU, xV, kL, kM int64
	var xW, d5, kN, xX, xY, kO, xZ, kP, bG, zk, fL, kQ, x0, kR, x1, d6 int64
	var x2, kS, kT, x3, bH, x4, x5, x6, x7, x8, kU, d7, x9, ya, kV, yb int64
	var yc, d8, kW, yd, ye, yf, kX, fM, yg, yh, aM, bI, yi, d9, kY, yj int64
	var yk, ea, yl, ym, yn, fN, yo, yp, yq, yr, aN, aO, aP, aQ, kZ, zl int64
	var ys, eb, k0, zm, yt, yu, yv, yw, k1, zn, zo, yx, yy, zp, yz, k2 int64
	var k3, d, e int64
	var f, c, zq, zr, fO, bJ, zs, zt, zu, zv, fP, bK, zw, zx, zy, zz int32
	var fQ, bL, zA, zB, zC, zD, fR, bM, zE, zF, zG, zH, fS, bN, zI, zJ int32
	var zK, zL, fT, bO, zM, zN, zO, zP, zQ, fU, bP, zR, zS, zT, zU, zV int32
	var fV, bQ, zW, zX, zY, zZ, z0, z1, fW, bR, z2, z3, yA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zq, zr, zs, zu, zv, zw, zy, zz, zA, zC, zD, zE, zG, zH, zI, zK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zL, zM, zO, zP, zQ, zR, zT, zU, zV, zW, zY, zZ, z0, z1, z2
	k4 = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	switch l3 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8:
		goto Z
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[283])) = 8602373
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = c - -64
	m.StepsLeft = a
	return
k:
	d = k2
	e = eu ^ yI + int64(uint64(nU)>>63) - base.I64_extend_i32_u(base.B2i32(uint64(nW) < uint64(eu))) + k3
	goto a
l:
	yy = eQ<<1 | int64(uint64(h7)>>63)
	if cQ != yy {
		goto aa
	}
	zp = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(zp) <= uint64(h7<<1) {
		goto m
	}
	d = J
	e = ak
	goto a
ab:
	yA = base.B2i32(nX != 0)
	k2 = ev + base.I64_extend_i32_u(yA)
	k3 = base.I64_extend_i32_u(yA & base.B2i32(ev == -1))
	goto k
S:
	fG = 0
	ku = *(*int64)(unsafe.Add(b, uint32(l1)))
	dW = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	z0 = base.B2i32(dW < fG)
	if dW < fG {
		goto ac
	}
	w7 = ku
ad:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = w7
	w8 = 0
	if ku != w8 {
		goto ae
	}
	w9 = w8
af:
	if dW < fG {
		goto ag
	}
	xa = dW
ah:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = xa
	fH = 0
	kv = *(*int64)(unsafe.Add(b, uint32(l2)))
	dX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	z1 = base.B2i32(dX < fH)
	if dX < fH {
		goto ai
	}
	xb = kv
aj:
	*(*int64)(unsafe.Add(b, uint32(c))) = xb
	xc = 0
	if kv != xc {
		goto ak
	}
	xd = xc
al:
	if dX < fH {
		goto am
	}
	xe = dX
an:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = xe
	fW = f + -32
	bR = f + -48
	xf = 0
	I = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if I == xf {
		goto ao
	}
	kP = *(*int64)(unsafe.Add(b, uint32(bR)))
	bG = base.I64_clz(I)
	z3 = base.B2i32(bG == 0)
	if z3 == 0 {
		goto ap
	}
	fL = I
aq:
	kQ = *(*int64)(unsafe.Add(b, uint32(bR)+8))
	x0 = int64(uint64(kQ) >> 1)
	if uint64(x0) < uint64(fL) {
		goto ar
	}
	kX = -1
as:
	fM = 0
	if bG == 0 {
		goto at
	}
	yg = int64(uint64(kX) >> (uint(64-bG) % 64))
au:
	yh = yg<<1 | int64(uint64(kX<<(uint(bG)%64))>>63)
	aM = yh - base.I64_extend_i32_u(base.B2i32(yh != 0))
	bI = *(*int64)(unsafe.Add(b, uint32(c)))
	yi = aM * bI
	d9 = kP - yi
	kY = 4294967295
	yj = aM & kY
	yk = bI & kY
	ea = 32
	yl = int64(uint64(aM) >> (uint(ea) % 64))
	ym = int64(uint64(yj*yk)>>(uint(ea)%64)) + yk*yl
	yn = int64(uint64(bI) >> (uint(ea) % 64))
	fN = kQ - base.I64_extend_i32_u(base.B2i32(uint64(kP) < uint64(yi))) - (int64(uint64(ym)>>(uint(ea)%64)) + (yl*yn + aM*I) + int64(uint64(yj*yn+ym&kY)>>(uint(ea)%64)))
	if I != fN {
		goto av
	}
	if uint64(bI) <= uint64(d9) {
		goto n
	}
	aN = I
	aO = d9
	aP = aM
	aQ = fM
b:
	*(*int64)(unsafe.Add(b, uint32(fW)+24)) = aN
	*(*int64)(unsafe.Add(b, uint32(fW)+16)) = aO
	*(*int64)(unsafe.Add(b, uint32(fW)+8)) = aQ
	*(*int64)(unsafe.Add(b, uint32(fW))) = aP
	kZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ys = kZ ^ zl
	eb = 63
	k0 = ys >> (uint(eb) % 64)
	zm = *(*int64)(unsafe.Add(b, uint32(c)+40))
	yt = int64(uint64(ys) >> (uint(eb) % 64))
	yu = *(*int64)(unsafe.Add(b, uint32(c)+32))
	yv = k0 ^ yu
	yw = 0
	k1 = kZ >> (uint(eb) % 64)
	zn = *(*int64)(unsafe.Add(b, uint32(c)+56))
	zo = *(*int64)(unsafe.Add(b, uint32(c)+48))
	yx = k1 ^ zn + int64(uint64(kZ)>>(uint(eb)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(zo^k1) < uint64(k1)))
	d = yt + yv + yx>>(uint(eb)%64)
	e = k0 ^ zm + yt - base.I64_extend_i32_u(base.B2i32(uint64(yv) < uint64(k0))) - base.I64_extend_i32_u(base.B2i32(yu == yw)&base.B2i32(yx < yw))
	goto a
Z:
	fp = 0
	jR = *(*int64)(unsafe.Add(b, uint32(l1)))
	dF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zU = base.B2i32(dF < fp)
	if dF < fp {
		goto aw
	}
	vw = jR
ax:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = vw
	vx = 0
	if jR != vx {
		goto ay
	}
	vy = vx
az:
	if dF < fp {
		goto aA
	}
	vz = dF
aB:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = vz
	fq = 0
	jS = *(*int64)(unsafe.Add(b, uint32(l2)))
	dG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zV = base.B2i32(dG < fq)
	if dG < fq {
		goto aC
	}
	vA = jS
aD:
	*(*int64)(unsafe.Add(b, uint32(c))) = vA
	vB = 0
	if jS != vB {
		goto aE
	}
	vC = vB
aF:
	if dG < fq {
		goto aG
	}
	vD = dG
aH:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = vD
	fV = f + -32
	bQ = f + -48
	vE = 0
	H = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if H == vE {
		goto aI
	}
	kc = *(*int64)(unsafe.Add(b, uint32(bQ)))
	bA = base.I64_clz(H)
	zX = base.B2i32(bA == 0)
	if zX == 0 {
		goto aJ
	}
	fu = H
aK:
	kd = *(*int64)(unsafe.Add(b, uint32(bQ)+8))
	wp = int64(uint64(kd) >> 1)
	if uint64(wp) < uint64(fu) {
		goto aL
	}
	kk = -1
aM:
	fv = 0
	if bA == 0 {
		goto aN
	}
	wF = int64(uint64(kk) >> (uint(64-bA) % 64))
aO:
	wG = wF<<1 | int64(uint64(kk<<(uint(bA)%64))>>63)
	aF = wG - base.I64_extend_i32_u(base.B2i32(wG != 0))
	bC = *(*int64)(unsafe.Add(b, uint32(c)))
	wH = aF * bC
	dS = kc - wH
	kl = 4294967295
	wI = aF & kl
	wJ = bC & kl
	dT = 32
	wK = int64(uint64(aF) >> (uint(dT) % 64))
	wL = int64(uint64(wI*wJ)>>(uint(dT)%64)) + wJ*wK
	wM = int64(uint64(bC) >> (uint(dT) % 64))
	fw = kd - base.I64_extend_i32_u(base.B2i32(uint64(kc) < uint64(wH))) - (int64(uint64(wL)>>(uint(dT)%64)) + (wK*wM + aF*H) + int64(uint64(wI*wM+wL&kl)>>(uint(dT)%64)))
	if H != fw {
		goto aP
	}
	if uint64(bC) <= uint64(dS) {
		goto o
	}
	aG = H
	aH = dS
	aI = aF
	aJ = fv
c:
	*(*int64)(unsafe.Add(b, uint32(fV)+24)) = aG
	*(*int64)(unsafe.Add(b, uint32(fV)+16)) = aH
	*(*int64)(unsafe.Add(b, uint32(fV)+8)) = aJ
	*(*int64)(unsafe.Add(b, uint32(fV))) = aI
	aK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	fx = 63
	fy = aK >> (uint(fx) % 64)
	zd = *(*int64)(unsafe.Add(b, uint32(c)+56))
	km = *(*int64)(unsafe.Add(b, uint32(c)+48))
	wR = km ^ fy
	y = fy ^ zd + int64(uint64(aK)>>(uint(fx)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(wR) < uint64(fy)))
	fz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	wS = fz ^ aK
	fA = wS >> (uint(fx) % 64)
	ze = *(*int64)(unsafe.Add(b, uint32(c)+40))
	zf = *(*int64)(unsafe.Add(b, uint32(c)+32))
	wT = fA ^ zf
	kn = fA ^ ze + int64(uint64(wS)>>(uint(fx)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(wT) < uint64(fA)))
	fB = wR - fy
	fC = wT - fA
	if base.I32_wrap_i64(fC)&1 == 0 {
		goto aQ
	}
	zg = *(*int64)(unsafe.Add(b, uint32(l2)))
	fD = 0
	ko = fD - fB
	zY = base.B2i32(y < fD)
	if y < fD {
		goto aR
	}
	kp = fB
aS:
	wU = 0
	if km != wU {
		goto aT
	}
	wV = wU
aU:
	if y < fD {
		goto aV
	}
	wW = y
aW:
	if base.B2i32(zg != kp<<1)|base.B2i32(wW<<1|int64(uint64(kp)>>63) != fz) != 0 {
		kr = ko
		dU = fC
		dV = kn
		goto p
	}
	if base.B2i32(aK == 0) == 0 {
		goto aX
	}
	zh = *(*int64)(unsafe.Add(b, uint32(l1)))
	if zh == 0 {
		goto q
	}
	kq = k4
	fE = 1
r:
	wY = fC + fE
	kr = ko
	dU = wY
	dV = base.I64_extend_i32_u(base.B2i32(uint64(wY) < uint64(fE))) + (kn + kq)
p:
	wZ = 0
	if km != wZ {
		goto aY
	}
	w0 = wZ
aZ:
	zZ = base.B2i32(y < 0)
	if y < 0 {
		goto a0
	}
	w1 = y
a1:
	if y < 0 {
		goto a2
	}
	ks = fB
a3:
	w2 = w1<<1 | int64(uint64(ks)>>63)
	if fz != w2 {
		goto a4
	}
	zi = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(ks<<1) <= uint64(zi) {
		d = dU
		e = dV
		goto a
	}
a5:
	if base.B2i32(aK == 0) == 0 {
		goto a6
	}
	w4 = 0
	zj = *(*int64)(unsafe.Add(b, uint32(l1)))
	if zj == w4 {
		goto s
	}
	kt = w4
	fF = 1
t:
	w6 = dU + fF
	d = w6
	e = base.I64_extend_i32_u(base.B2i32(uint64(w6) < uint64(fF))) + (kt + dV)
	goto a
Y:
	fe = 0
	jh = *(*int64)(unsafe.Add(b, uint32(l1)))
	do = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zP = base.B2i32(do < fe)
	if do < fe {
		goto a7
	}
	tW = jh
a8:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = tW
	tX = 0
	if jh != tX {
		goto a9
	}
	tY = tX
ba:
	if do < fe {
		goto bb
	}
	tZ = do
bc:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = tZ
	ff = 0
	ji = *(*int64)(unsafe.Add(b, uint32(l2)))
	dp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zQ = base.B2i32(dp < ff)
	if dp < ff {
		goto bd
	}
	t0 = ji
be:
	*(*int64)(unsafe.Add(b, uint32(c))) = t0
	t1 = 0
	if ji != t1 {
		goto bf
	}
	t2 = t1
bg:
	if dp < ff {
		goto bh
	}
	t3 = dp
bi:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t3
	fU = f + -32
	bP = f + -48
	t4 = 0
	G = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if G == t4 {
		goto bj
	}
	jC = *(*int64)(unsafe.Add(b, uint32(bP)))
	bu = base.I64_clz(G)
	zS = base.B2i32(bu == 0)
	if zS == 0 {
		goto bk
	}
	fj = G
bl:
	jD = *(*int64)(unsafe.Add(b, uint32(bP)+8))
	uP = int64(uint64(jD) >> 1)
	if uint64(uP) < uint64(fj) {
		goto bm
	}
	jK = -1
bn:
	fk = 0
	if bu == 0 {
		goto bo
	}
	u5 = int64(uint64(jK) >> (uint(64-bu) % 64))
bp:
	u6 = u5<<1 | int64(uint64(jK<<(uint(bu)%64))>>63)
	az = u6 - base.I64_extend_i32_u(base.B2i32(u6 != 0))
	bw = *(*int64)(unsafe.Add(b, uint32(c)))
	u7 = az * bw
	dB = jC - u7
	jL = 4294967295
	u8 = az & jL
	u9 = bw & jL
	dC = 32
	va = int64(uint64(az) >> (uint(dC) % 64))
	vb = int64(uint64(u8*u9)>>(uint(dC)%64)) + u9*va
	vc = int64(uint64(bw) >> (uint(dC) % 64))
	fl = jD - base.I64_extend_i32_u(base.B2i32(uint64(jC) < uint64(u7))) - (int64(uint64(vb)>>(uint(dC)%64)) + (va*vc + az*G) + int64(uint64(u8*vc+vb&jL)>>(uint(dC)%64)))
	if G != fl {
		goto bq
	}
	if uint64(bw) <= uint64(dB) {
		goto u
	}
	aA = G
	aB = dB
	aC = az
	aD = fk
d:
	*(*int64)(unsafe.Add(b, uint32(fU)+24)) = aA
	*(*int64)(unsafe.Add(b, uint32(fU)+16)) = aB
	*(*int64)(unsafe.Add(b, uint32(fU)+8)) = aD
	*(*int64)(unsafe.Add(b, uint32(fU))) = aC
	jM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	vh = jM ^ dD
	vi = 63
	fm = vh >> (uint(vi) % 64)
	y7 = *(*int64)(unsafe.Add(b, uint32(c)+40))
	y8 = *(*int64)(unsafe.Add(b, uint32(c)+32))
	vj = fm ^ y8
	jN = fm ^ y7 + int64(uint64(vh)>>(uint(vi)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(vj) < uint64(fm)))
	jO = vj - fm
	vk = 0
	vl = *(*int64)(unsafe.Add(b, uint32(c)+48))
	if vl != vk {
		goto br
	}
	vm = vk
bs:
	vn = 63
	fn = dD >> (uint(vn) % 64)
	y9 = *(*int64)(unsafe.Add(b, uint32(c)+56))
	vo = fn ^ vl
	dE = fn ^ y9 + int64(uint64(dD)>>(uint(vn)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(vo) < uint64(fn)))
	zT = base.B2i32(dE < 0)
	if dE < 0 {
		goto bt
	}
	vp = dE
bu:
	vq = vo - fn
	if dE < 0 {
		goto bv
	}
	jP = vq
bw:
	vr = vp<<1 | int64(uint64(jP)>>63)
	if jM != vr {
		goto bx
	}
	za = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(jP<<1) <= uint64(za) {
		d = jO
		e = jN
		goto a
	}
by:
	if base.B2i32(dD == 0) == 0 {
		goto bz
	}
	vt = 0
	zb = *(*int64)(unsafe.Add(b, uint32(l1)))
	if zb == vt {
		goto v
	}
	jQ = vt
	fo = 1
w:
	vv = jO + fo
	d = vv
	e = base.I64_extend_i32_u(base.B2i32(uint64(vv) < uint64(fo))) + (jQ + jN)
	goto a
X:
	e3 = 0
	iH = *(*int64)(unsafe.Add(b, uint32(l1)))
	c7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zK = base.B2i32(c7 < e3)
	if c7 < e3 {
		goto bA
	}
	sm = iH
bB:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = sm
	sn = 0
	if iH != sn {
		goto bC
	}
	so = sn
bD:
	if c7 < e3 {
		goto bE
	}
	sp = c7
bF:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = sp
	e4 = 0
	iI = *(*int64)(unsafe.Add(b, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zL = base.B2i32(c8 < e4)
	if c8 < e4 {
		goto bG
	}
	sq = iI
bH:
	*(*int64)(unsafe.Add(b, uint32(c))) = sq
	sr = 0
	if iI != sr {
		goto bI
	}
	ss = sr
bJ:
	if c8 < e4 {
		goto bK
	}
	st = c8
bL:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = st
	fT = f + -32
	bO = f + -48
	su = 0
	F = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if F == su {
		goto bM
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(bO)))
	bo = base.I64_clz(F)
	zN = base.B2i32(bo == 0)
	if zN == 0 {
		goto bN
	}
	e8 = F
bO:
	i3 = *(*int64)(unsafe.Add(b, uint32(bO)+8))
	tf = int64(uint64(i3) >> 1)
	if uint64(tf) < uint64(e8) {
		goto bP
	}
	ja = -1
bQ:
	e9 = 0
	if bo == 0 {
		goto bR
	}
	tv = int64(uint64(ja) >> (uint(64-bo) % 64))
bS:
	tw = tv<<1 | int64(uint64(ja<<(uint(bo)%64))>>63)
	at = tw - base.I64_extend_i32_u(base.B2i32(tw != 0))
	bq = *(*int64)(unsafe.Add(b, uint32(c)))
	tx = at * bq
	dk = i2 - tx
	jb = 4294967295
	ty = at & jb
	tz = bq & jb
	dl = 32
	tA = int64(uint64(at) >> (uint(dl) % 64))
	tB = int64(uint64(ty*tz)>>(uint(dl)%64)) + tz*tA
	tC = int64(uint64(bq) >> (uint(dl) % 64))
	fa = i3 - base.I64_extend_i32_u(base.B2i32(uint64(i2) < uint64(tx))) - (int64(uint64(tB)>>(uint(dl)%64)) + (tA*tC + at*F) + int64(uint64(ty*tC+tB&jb)>>(uint(dl)%64)))
	if F != fa {
		goto bT
	}
	if uint64(bq) <= uint64(dk) {
		goto x
	}
	au = F
	av = dk
	aw = at
	ax = e9
e:
	*(*int64)(unsafe.Add(b, uint32(fT)+24)) = au
	*(*int64)(unsafe.Add(b, uint32(fT)+16)) = av
	*(*int64)(unsafe.Add(b, uint32(fT)+8)) = ax
	*(*int64)(unsafe.Add(b, uint32(fT))) = aw
	jc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	tH = jc ^ dm
	tI = 63
	fb = tH >> (uint(tI) % 64)
	y1 = *(*int64)(unsafe.Add(b, uint32(c)+40))
	y2 = *(*int64)(unsafe.Add(b, uint32(c)+32))
	tJ = fb ^ y2
	jd = fb ^ y1 + int64(uint64(tH)>>(uint(tI)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(tJ) < uint64(fb)))
	je = tJ - fb
	tK = 0
	tL = *(*int64)(unsafe.Add(b, uint32(c)+48))
	if tL != tK {
		goto bU
	}
	tM = tK
bV:
	tN = 63
	fc = dm >> (uint(tN) % 64)
	y3 = *(*int64)(unsafe.Add(b, uint32(c)+56))
	tO = fc ^ tL
	dn = fc ^ y3 + int64(uint64(dm)>>(uint(tN)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(tO) < uint64(fc)))
	zO = base.B2i32(dn < 0)
	if dn < 0 {
		goto bW
	}
	tP = dn
bX:
	tQ = tO - fc
	if dn < 0 {
		goto bY
	}
	jf = tQ
bZ:
	tR = tP<<1 | int64(uint64(jf)>>63)
	if jc != tR {
		goto b0
	}
	y4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(jf<<1) < uint64(y4) {
		d = je
		e = jd
		goto a
	}
b1:
	if base.B2i32(dm == 0) == 0 {
		goto b2
	}
	tT = 0
	y5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	if y5 == tT {
		goto y
	}
	jg = tT
	fd = 1
z:
	tV = je + fd
	d = tV
	e = base.I64_extend_i32_u(base.B2i32(uint64(tV) < uint64(fd))) + (jg + jd)
	goto a
W:
	eR = 0
	h8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	cR = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zG = base.B2i32(cR < eR)
	if cR < eR {
		goto b3
	}
	qS = h8
b4:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = qS
	qT = 0
	if h8 != qT {
		goto b5
	}
	qU = qT
b6:
	if cR < eR {
		goto b7
	}
	qV = cR
b8:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = qV
	eS = 0
	h9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	cS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zH = base.B2i32(cS < eS)
	if cS < eS {
		goto b9
	}
	qW = h9
ca:
	*(*int64)(unsafe.Add(b, uint32(c))) = qW
	qX = 0
	if h9 != qX {
		goto cb
	}
	qY = qX
cc:
	if cS < eS {
		goto cd
	}
	qZ = cS
ce:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = qZ
	fS = f + -32
	bN = f + -48
	q0 = 0
	E = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if E == q0 {
		goto cf
	}
	iu = *(*int64)(unsafe.Add(b, uint32(bN)))
	bi = base.I64_clz(E)
	zJ = base.B2i32(bi == 0)
	if zJ == 0 {
		goto cg
	}
	eW = E
ch:
	iv = *(*int64)(unsafe.Add(b, uint32(bN)+8))
	rL = int64(uint64(iv) >> 1)
	if uint64(rL) < uint64(eW) {
		goto ci
	}
	iC = -1
cj:
	eX = 0
	if bi == 0 {
		goto ck
	}
	r1 = int64(uint64(iC) >> (uint(64-bi) % 64))
cl:
	r2 = r1<<1 | int64(uint64(iC<<(uint(bi)%64))>>63)
	am = r2 - base.I64_extend_i32_u(base.B2i32(r2 != 0))
	bk = *(*int64)(unsafe.Add(b, uint32(c)))
	r3 = am * bk
	c4 = iu - r3
	iD = 4294967295
	r4 = am & iD
	r5 = bk & iD
	c5 = 32
	r6 = int64(uint64(am) >> (uint(c5) % 64))
	r7 = int64(uint64(r4*r5)>>(uint(c5)%64)) + r5*r6
	r8 = int64(uint64(bk) >> (uint(c5) % 64))
	eY = iv - base.I64_extend_i32_u(base.B2i32(uint64(iu) < uint64(r3))) - (int64(uint64(r7)>>(uint(c5)%64)) + (r6*r8 + am*E) + int64(uint64(r4*r8+r7&iD)>>(uint(c5)%64)))
	if E != eY {
		goto cm
	}
	if uint64(bk) <= uint64(c4) {
		goto A
	}
	an = E
	ao = c4
	ap = am
	aq = eX
f:
	*(*int64)(unsafe.Add(b, uint32(fS)+24)) = an
	*(*int64)(unsafe.Add(b, uint32(fS)+16)) = ao
	*(*int64)(unsafe.Add(b, uint32(fS)+8)) = aq
	*(*int64)(unsafe.Add(b, uint32(fS))) = ap
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	iE = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	sd = c6 ^ iE
	eZ = 63
	e0 = sd >> (uint(eZ) % 64)
	yV = *(*int64)(unsafe.Add(b, uint32(c)+40))
	yW = *(*int64)(unsafe.Add(b, uint32(c)+32))
	se = e0 ^ yW
	ar = e0 ^ yV + int64(uint64(sd)>>(uint(eZ)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(se) < uint64(e0)))
	iF = *(*int64)(unsafe.Add(b, uint32(c)+48))
	e1 = iE >> (uint(eZ) % 64)
	sf = iF ^ e1
	iG = sf - e1
	K = se - e0
	yX = *(*int64)(unsafe.Add(b, uint32(c)+56))
	e2 = yX ^ e1 + int64(uint64(iE)>>(uint(eZ)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(sf) < uint64(e1)))
	if base.B2i32(e2 == 0) == 0 {
		goto cn
	}
	if base.B2i32(iF == 0) == 0 {
		goto B
	}
	d = K
	e = ar
	goto a
V:
	eF = 0
	hA = *(*int64)(unsafe.Add(b, uint32(l1)))
	cB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zC = base.B2i32(cB < eF)
	if cB < eF {
		goto co
	}
	pq = hA
cp:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = pq
	pr = 0
	if hA != pr {
		goto cq
	}
	ps = pr
cr:
	if cB < eF {
		goto cs
	}
	pt = cB
ct:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = pt
	eG = 0
	hB = *(*int64)(unsafe.Add(b, uint32(l2)))
	cC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zD = base.B2i32(cC < eG)
	if cC < eG {
		goto cu
	}
	pu = hB
cv:
	*(*int64)(unsafe.Add(b, uint32(c))) = pu
	pv = 0
	if hB != pv {
		goto cw
	}
	pw = pv
cx:
	if cC < eG {
		goto cy
	}
	px = cC
cz:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = px
	fR = f + -32
	bM = f + -48
	py = 0
	D = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if D == py {
		goto cA
	}
	hV = *(*int64)(unsafe.Add(b, uint32(bM)))
	bc = base.I64_clz(D)
	zF = base.B2i32(bc == 0)
	if zF == 0 {
		goto cB
	}
	eK = D
cC:
	hW = *(*int64)(unsafe.Add(b, uint32(bM)+8))
	qj = int64(uint64(hW) >> 1)
	if uint64(qj) < uint64(eK) {
		goto cD
	}
	h3 = -1
cE:
	eL = 0
	if bc == 0 {
		goto cF
	}
	qz = int64(uint64(h3) >> (uint(64-bc) % 64))
cG:
	qA = qz<<1 | int64(uint64(h3<<(uint(bc)%64))>>63)
	af = qA - base.I64_extend_i32_u(base.B2i32(qA != 0))
	be = *(*int64)(unsafe.Add(b, uint32(c)))
	qB = af * be
	cO = hV - qB
	h4 = 4294967295
	qC = af & h4
	qD = be & h4
	cP = 32
	qE = int64(uint64(af) >> (uint(cP) % 64))
	qF = int64(uint64(qC*qD)>>(uint(cP)%64)) + qD*qE
	qG = int64(uint64(be) >> (uint(cP) % 64))
	eM = hW - base.I64_extend_i32_u(base.B2i32(uint64(hV) < uint64(qB))) - (int64(uint64(qF)>>(uint(cP)%64)) + (qE*qG + af*D) + int64(uint64(qC*qG+qF&h4)>>(uint(cP)%64)))
	if D != eM {
		goto cH
	}
	if uint64(be) <= uint64(cO) {
		goto C
	}
	ag = D
	ah = cO
	ai = af
	aj = eL
g:
	*(*int64)(unsafe.Add(b, uint32(fR)+24)) = ag
	*(*int64)(unsafe.Add(b, uint32(fR)+16)) = ah
	*(*int64)(unsafe.Add(b, uint32(fR)+8)) = aj
	*(*int64)(unsafe.Add(b, uint32(fR))) = ai
	cQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	h5 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	qL = cQ ^ h5
	eN = 63
	eO = qL >> (uint(eN) % 64)
	yQ = *(*int64)(unsafe.Add(b, uint32(c)+40))
	yR = *(*int64)(unsafe.Add(b, uint32(c)+32))
	qM = eO ^ yR
	ak = eO ^ yQ + int64(uint64(qL)>>(uint(eN)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(qM) < uint64(eO)))
	h6 = *(*int64)(unsafe.Add(b, uint32(c)+48))
	eP = h5 >> (uint(eN) % 64)
	qN = h6 ^ eP
	h7 = qN - eP
	J = qM - eO
	yS = *(*int64)(unsafe.Add(b, uint32(c)+56))
	eQ = yS ^ eP + int64(uint64(h5)>>(uint(eN)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(qN) < uint64(eP)))
	if base.B2i32(eQ == 0) == 0 {
		goto cI
	}
	if base.B2i32(h6 == 0) == 0 {
		goto l
	}
	d = J
	e = ak
	goto a
U:
	ew = 0
	g5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	cm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zy = base.B2i32(cm < ew)
	if cm < ew {
		goto cJ
	}
	n2 = g5
cK:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = n2
	n3 = 0
	if g5 != n3 {
		goto cL
	}
	n4 = n3
cM:
	if cm < ew {
		goto cN
	}
	n5 = cm
cO:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = n5
	ex = 0
	g6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	cn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zz = base.B2i32(cn < ex)
	if cn < ex {
		goto cP
	}
	n6 = g6
cQ:
	*(*int64)(unsafe.Add(b, uint32(c))) = n6
	n7 = 0
	if g6 != n7 {
		goto cR
	}
	n8 = n7
cS:
	if cn < ex {
		goto cT
	}
	n9 = cn
cU:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = n9
	fQ = f + -32
	bL = f + -48
	oa = 0
	C = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if C == oa {
		goto cV
	}
	hq = *(*int64)(unsafe.Add(b, uint32(bL)))
	a6 = base.I64_clz(C)
	zB = base.B2i32(a6 == 0)
	if zB == 0 {
		goto cW
	}
	eB = C
cX:
	hr = *(*int64)(unsafe.Add(b, uint32(bL)+8))
	oV = int64(uint64(hr) >> 1)
	if uint64(oV) < uint64(eB) {
		goto cY
	}
	hy = -1
cZ:
	eC = 0
	if a6 == 0 {
		goto c0
	}
	pb = int64(uint64(hy) >> (uint(64-a6) % 64))
c1:
	pc = pb<<1 | int64(uint64(hy<<(uint(a6)%64))>>63)
	Z = pc - base.I64_extend_i32_u(base.B2i32(pc != 0))
	a8 = *(*int64)(unsafe.Add(b, uint32(c)))
	pd = Z * a8
	cz = hq - pd
	hz = 4294967295
	pe = Z & hz
	pf = a8 & hz
	cA = 32
	pg = int64(uint64(Z) >> (uint(cA) % 64))
	ph = int64(uint64(pe*pf)>>(uint(cA)%64)) + pf*pg
	pi = int64(uint64(a8) >> (uint(cA) % 64))
	eD = hr - base.I64_extend_i32_u(base.B2i32(uint64(hq) < uint64(pd))) - (int64(uint64(ph)>>(uint(cA)%64)) + (pg*pi + Z*C) + int64(uint64(pe*pi+ph&hz)>>(uint(cA)%64)))
	if C != eD {
		goto c2
	}
	if uint64(a8) <= uint64(cz) {
		goto D
	}
	aa = C
	ab = cz
	ac = Z
	ad = eC
h:
	*(*int64)(unsafe.Add(b, uint32(fQ)+24)) = aa
	*(*int64)(unsafe.Add(b, uint32(fQ)+16)) = ab
	*(*int64)(unsafe.Add(b, uint32(fQ)+8)) = ad
	*(*int64)(unsafe.Add(b, uint32(fQ))) = ac
	yL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	yM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	pn = yL ^ yM
	po = 63
	eE = pn >> (uint(po) % 64)
	yN = *(*int64)(unsafe.Add(b, uint32(c)+40))
	yO = *(*int64)(unsafe.Add(b, uint32(c)+32))
	pp = eE ^ yO
	d = pp - eE
	e = eE ^ yN + int64(uint64(pn)>>(uint(po)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(pp) < uint64(eE)))
	goto a
T:
	em = 0
	gx = *(*int64)(unsafe.Add(b, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zu = base.B2i32(b7 < em)
	if b7 < em {
		goto c3
	}
	mz = gx
c4:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = mz
	mA = 0
	if gx != mA {
		goto c5
	}
	mB = mA
c6:
	if b7 < em {
		goto c7
	}
	mC = b7
c8:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = mC
	en = 0
	gy = *(*int64)(unsafe.Add(b, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zv = base.B2i32(b8 < en)
	if b8 < en {
		goto c9
	}
	mD = gy
da:
	*(*int64)(unsafe.Add(b, uint32(c))) = mD
	mE = 0
	if gy != mE {
		goto db
	}
	mF = mE
dc:
	if b8 < en {
		goto dd
	}
	mG = b8
de:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = mG
	fP = f + -32
	bK = f + -48
	mH = 0
	B = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if B == mH {
		goto df
	}
	gS = *(*int64)(unsafe.Add(b, uint32(bK)))
	a0 = base.I64_clz(B)
	zx = base.B2i32(a0 == 0)
	if zx == 0 {
		goto dg
	}
	er = B
dh:
	gT = *(*int64)(unsafe.Add(b, uint32(bK)+8))
	ns = int64(uint64(gT) >> 1)
	if uint64(ns) < uint64(er) {
		goto di
	}
	g0 = -1
dj:
	es = 0
	if a0 == 0 {
		goto dk
	}
	nI = int64(uint64(g0) >> (uint(64-a0) % 64))
dl:
	nJ = nI<<1 | int64(uint64(g0<<(uint(a0)%64))>>63)
	T = nJ - base.I64_extend_i32_u(base.B2i32(nJ != 0))
	a2 = *(*int64)(unsafe.Add(b, uint32(c)))
	nK = T * a2
	ck = gS - nK
	g1 = 4294967295
	nL = T & g1
	nM = a2 & g1
	cl = 32
	nN = int64(uint64(T) >> (uint(cl) % 64))
	nO = int64(uint64(nL*nM)>>(uint(cl)%64)) + nM*nN
	nP = int64(uint64(a2) >> (uint(cl) % 64))
	et = gT - base.I64_extend_i32_u(base.B2i32(uint64(gS) < uint64(nK))) - (int64(uint64(nO)>>(uint(cl)%64)) + (nN*nP + T*B) + int64(uint64(nL*nP+nO&g1)>>(uint(cl)%64)))
	if B != et {
		goto dm
	}
	if uint64(a2) <= uint64(ck) {
		goto E
	}
	U = B
	V = ck
	W = T
	X = es
i:
	*(*int64)(unsafe.Add(b, uint32(fP)+24)) = U
	*(*int64)(unsafe.Add(b, uint32(fP)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(fP)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(fP))) = W
	g2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	yH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	nU = g2 ^ yH
	g3 = 63
	eu = nU >> (uint(g3) % 64)
	nV = *(*int64)(unsafe.Add(b, uint32(c)+32))
	nW = eu ^ nV
	ev = nW - eu
	yI = *(*int64)(unsafe.Add(b, uint32(c)+40))
	g4 = g2 >> (uint(g3) % 64)
	yJ = *(*int64)(unsafe.Add(b, uint32(c)+56))
	nX = *(*int64)(unsafe.Add(b, uint32(c)+48))
	nY = g4 ^ yJ + int64(uint64(g2)>>(uint(g3)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(nX^g4) < uint64(g4)))
	if nY == 0 {
		goto ab
	}
	if 0 <= nY {
		goto dn
	}
	n0 = 0
	if nV == n0 {
		goto do
	}
	n1 = n0
dp:
	k2 = ev - 1
	k3 = n1
	goto k
R:
	ec = 0
	fX = *(*int64)(unsafe.Add(b, uint32(l1)))
	bS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	zq = base.B2i32(bS < ec)
	if bS < ec {
		goto dq
	}
	k5 = fX
dr:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = k5
	k6 = 0
	if fX != k6 {
		goto ds
	}
	k7 = k6
dt:
	if bS < ec {
		goto du
	}
	k8 = bS
dv:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = k8
	ed = 0
	fY = *(*int64)(unsafe.Add(b, uint32(l2)))
	bT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	zr = base.B2i32(bT < ed)
	if bT < ed {
		goto dw
	}
	k9 = fY
dx:
	*(*int64)(unsafe.Add(b, uint32(c))) = k9
	la = 0
	if fY != la {
		goto dy
	}
	lb = la
dz:
	if bT < ed {
		goto dA
	}
	lc = bT
dB:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = lc
	fO = f + -32
	bJ = f + -48
	ld = 0
	A = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if A == ld {
		goto dC
	}
	gi = *(*int64)(unsafe.Add(b, uint32(bJ)))
	aU = base.I64_clz(A)
	zt = base.B2i32(aU == 0)
	if zt == 0 {
		goto dD
	}
	eh = A
dE:
	gj = *(*int64)(unsafe.Add(b, uint32(bJ)+8))
	lY = int64(uint64(gj) >> 1)
	if uint64(lY) < uint64(eh) {
		goto dF
	}
	gr = -1
dG:
	ei = 0
	if aU == 0 {
		goto dH
	}
	mi = int64(uint64(gr) >> (uint(64-aU) % 64))
dI:
	mj = mi<<1 | int64(uint64(gr<<(uint(aU)%64))>>63)
	N = mj - base.I64_extend_i32_u(base.B2i32(mj != 0))
	aW = *(*int64)(unsafe.Add(b, uint32(c)))
	mk = N * aW
	b5 = gi - mk
	gs = 4294967295
	ml = N & gs
	mm = aW & gs
	b6 = 32
	mn = int64(uint64(N) >> (uint(b6) % 64))
	mo = int64(uint64(ml*mm)>>(uint(b6)%64)) + mm*mn
	mp = int64(uint64(aW) >> (uint(b6) % 64))
	ej = gj - base.I64_extend_i32_u(base.B2i32(uint64(gi) < uint64(mk))) - (int64(uint64(mo)>>(uint(b6)%64)) + (mn*mp + N*A) + int64(uint64(ml*mp+mo&gs)>>(uint(b6)%64)))
	if A != ej {
		goto dJ
	}
	if uint64(aW) <= uint64(b5) {
		goto F
	}
	O = A
	P = b5
	Q = N
	R = ei
j:
	*(*int64)(unsafe.Add(b, uint32(fO)+24)) = O
	*(*int64)(unsafe.Add(b, uint32(fO)+16)) = P
	*(*int64)(unsafe.Add(b, uint32(fO)+8)) = R
	*(*int64)(unsafe.Add(b, uint32(fO))) = Q
	gt = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	yC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	mu = gt ^ yC
	ek = 63
	el = mu >> (uint(ek) % 64)
	yD = *(*int64)(unsafe.Add(b, uint32(c)+40))
	yE = *(*int64)(unsafe.Add(b, uint32(c)+32))
	mv = el ^ yE
	gu = el ^ yD + int64(uint64(mu)>>(uint(ek)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(mv) < uint64(el)))
	gv = mv - el
	gw = gt >> (uint(ek) % 64)
	yF = *(*int64)(unsafe.Add(b, uint32(c)+56))
	mw = *(*int64)(unsafe.Add(b, uint32(c)+48))
	mx = gw ^ yF + int64(uint64(gt)>>(uint(ek)%64)) - base.I64_extend_i32_u(base.B2i32(uint64(mw^gw) < uint64(gw)))
	if base.B2i32(mx == 0) == 0 {
		goto dK
	}
	if mw == 0 {
		d = gv
		e = gu
		goto a
	}
dL:
	my = gv + 1
	d = my
	e = gu + base.I64_extend_i32_u(base.B2i32(my == 0))
	goto a
dq:
	k5 = ec - fX
	goto dr
ds:
	k7 = -1
	goto dt
du:
	k8 = k7 - bS
	goto dv
dw:
	k9 = ed - fY
	goto dx
dy:
	lb = -1
	goto dz
dA:
	lc = lb - bT
	goto dB
G:
	mt = 0
	O = mt
	P = mr
	Q = ms
	R = mt
	goto j
dC:
	bU = *(*int64)(unsafe.Add(b, uint32(bJ)+8))
	if bU == 0 {
		goto dM
	}
	L = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(bU) < uint64(L) {
		goto dN
	}
	if L == 0 {
		goto dO
	}
	bX = 0
	q = base.I64_clz(L)
	lw = bX - q
	zs = base.B2i32(q == bX)
	if q == bX {
		goto dP
	}
	ef = int64(uint64(bU) >> (uint(lw) % 64))
dQ:
	aT = L << (uint(q) % 64)
	lx = 32
	g = int64(uint64(aT) >> (uint(lx) % 64))
	ly = base.I64_div_u_s(ef, g)
	lz = bU << (uint(q) % 64)
	lA = 4294967295
	lB = lz & lA
	lC = int64(uint64(lz) >> (uint(lx) % 64))
	eg = aT & lA
	f7 = ef - ly*g
	bY = ly
dR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(bY) <= 4294967295)&base.B2i32(uint64(bY*eg) <= uint64(f7<<32|lC)) == 0 {
		goto dS
	}
	f8 = bY
dT:
	f9 = ef<<32 | lC - f8*aT
	lF = base.I64_div_u_s(f9, g)
	bZ = lF
	ga = f9 - lF*g
dU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(bZ) <= 4294967295)&base.B2i32(uint64(bZ*eg) <= uint64(ga<<32|lB)) == 0 {
		goto dV
	}
	gb = bZ
dW:
	lI = 32
	lJ = gb + f8<<(uint(lI)%64)
	lK = int64(uint64(f9<<(uint(lI)%64)|lB-gb*aT) >> (uint(q) % 64))
	if uint64(L) <= uint64(lK) {
		goto dX
	}
	lM = *(*int64)(unsafe.Add(b, uint32(bJ)))
	if q == bX {
		goto dY
	}
	lN = int64(uint64(lM) >> (uint(lw) % 64))
dZ:
	gc = lK<<(uint(q)%64) | lN
	lO = base.I64_div_u_s(gc, g)
	lP = lM << (uint(q) % 64)
	lQ = lP & 4294967295
	lR = int64(uint64(lP) >> 32)
	gd = gc - lO*g
	b0 = lO
d0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(b0) <= 4294967295)&base.B2i32(uint64(b0*eg) <= uint64(gd<<32|lR)) == 0 {
		goto d1
	}
	ge = b0
d2:
	gf = gc<<32 | lR - ge*aT
	lU = base.I64_div_u_s(gf, g)
	b1 = lU
	gg = gf - lU*g
d3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(b1) <= 4294967295)&base.B2i32(uint64(b1*eg) <= uint64(gg<<32|lQ)) == 0 {
		goto d4
	}
	gh = b1
d5:
	lX = 32
	O = 0
	P = int64(uint64(gf<<(uint(lX)%64)|lQ-gh*aT) >> (uint(q) % 64))
	Q = gh + ge<<(uint(lX)%64)
	R = lJ
	goto j
dM:
	le = *(*int64)(unsafe.Add(b, uint32(bJ)))
	lf = *(*int64)(unsafe.Add(b, uint32(c)))
	lg = base.I64_div_u_s(le, lf)
	mr = le - lg*lf
	ms = lg
	goto G
dN:
	fZ = 0
	lh = *(*int64)(unsafe.Add(b, uint32(bJ)))
	aR = base.I64_clz(L)
	if aR == fZ {
		goto d6
	}
	li = int64(uint64(lh) >> (uint(fZ-aR) % 64))
d7:
	f0 = li | bU<<(uint(aR)%64)
	ee = L << (uint(aR) % 64)
	lj = 32
	aS = int64(uint64(ee) >> (uint(lj) % 64))
	lk = base.I64_div_u_s(f0, aS)
	ll = lh << (uint(aR) % 64)
	lm = 4294967295
	ln = ll & lm
	lo = int64(uint64(ll) >> (uint(lj) % 64))
	lp = ee & lm
	f1 = f0 - lk*aS
	bV = lk
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(bV) <= 4294967295)&base.B2i32(uint64(bV*lp) <= uint64(f1<<32|lo)) == 0 {
		goto d9
	}
	f2 = bV
ea:
	f3 = f0<<32 | lo - f2*ee
	ls = base.I64_div_u_s(f3, aS)
	bW = ls
	f4 = f3 - ls*aS
eb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(bW) <= 4294967295)&base.B2i32(uint64(bW*lp) <= uint64(f4<<32|ln)) == 0 {
		goto ec
	}
	f5 = bW
ed:
	lv = 32
	mr = int64(uint64(f3<<(uint(lv)%64)|ln-f5*ee) >> (uint(aR) % 64))
	ms = f5 + f2<<(uint(lv)%64)
	goto G
d6:
	li = fZ
	goto d7
d9:
	lq = bV - 1
	lr = f1 + aS
	if uint64(lr) < 4294967296 {
		f1 = lr
		bV = lq
		goto d8
	}
	f2 = lq
	goto ea
ec:
	lt = bW - 1
	lu = f4 + aS
	if uint64(lu) < 4294967296 {
		bW = lt
		f4 = lu
		goto eb
	}
	f5 = lt
	goto ed
dO:
	f6 = -1
	O = ld
	P = f6
	Q = f6
	R = f6
	goto j
dP:
	ef = bX
	goto dQ
dS:
	lD = bY - 1
	lE = f7 + g
	if uint64(lE) < 4294967296 {
		f7 = lE
		bY = lD
		goto dR
	}
	f8 = lD
	goto dT
dV:
	lG = bZ - 1
	lH = g + ga
	if uint64(lH) < 4294967296 {
		bZ = lG
		ga = lH
		goto dU
	}
	gb = lG
	goto dW
dX:
	lL = -1
	O = 0
	P = lL
	Q = lL
	R = lJ
	goto j
dY:
	lN = 0
	goto dZ
d1:
	lS = b0 - 1
	lT = gd + g
	if uint64(lT) < 4294967296 {
		gd = lT
		b0 = lS
		goto d0
	}
	ge = lS
	goto d2
d4:
	lV = b1 - 1
	lW = g + gg
	if uint64(lW) < 4294967296 {
		b1 = lV
		gg = lW
		goto d3
	}
	gh = lV
	goto d5
dD:
	yB = *(*int64)(unsafe.Add(b, uint32(c)))
	eh = A<<(uint(aU)%64) | int64(uint64(int64(uint64(yB)>>1))>>(uint(aU^-1)%64))
	goto dE
dF:
	gk = 0
	lZ = gj<<63 | int64(uint64(gi)>>1)
	b2 = base.I64_clz(eh)
	if b2 == gk {
		goto ee
	}
	l4 = int64(uint64(lZ) >> (uint(gk-b2) % 64))
ef:
	gl = l4 | lY<<(uint(b2)%64)
	gm = eh << (uint(b2) % 64)
	l5 = 32
	aV = int64(uint64(gm) >> (uint(l5) % 64))
	l6 = base.I64_div_u_s(gl, aV)
	l7 = lZ << (uint(b2) % 64)
	l8 = 4294967295
	l9 = int64(uint64(l7) >> (uint(l5) % 64))
	ma = gm & l8
	gn = gl - l6*aV
	b3 = l6
eg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(b3) <= 4294967295)&base.B2i32(uint64(b3*ma) <= uint64(gn<<32|l9)) == 0 {
		goto eh
	}
	gp = b3
ei:
	md = gl<<32 | l9 - gp*gm
	me = base.I64_div_u_s(md, aV)
	b4 = me
	gq = md - me*aV
ej:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(b4) <= 4294967295)&base.B2i32(uint64(b4*ma) <= uint64(gq<<32|l7&l8)) == 0 {
		goto ek
	}
	mh = b4
el:
	gr = mh + gp<<32
	goto dG
ee:
	l4 = gk
	goto ef
eh:
	mb = b3 - 1
	mc = gn + aV
	if uint64(mc) < 4294967296 {
		gn = mc
		b3 = mb
		goto eg
	}
	gp = mb
	goto ei
ek:
	mf = b4 - 1
	mg = gq + aV
	if uint64(mg) < 4294967296 {
		b4 = mf
		gq = mg
		goto ej
	}
	mh = mf
	goto el
dH:
	mi = ei
	goto dI
F:
	if uint64(b5) < uint64(aW) {
		goto em
	}
	mq = 0
en:
	O = mq - A + ej
	P = b5 - aW
	Q = N + 1
	R = ei
	goto j
dJ:
	if uint64(A) <= uint64(ej) {
		goto F
	}
	O = ej
	P = b5
	Q = N
	R = ei
	goto j
em:
	mq = -1
	goto en
dK:
	if 0 <= mx {
		goto dL
	}
	d = gv
	e = gu
	goto a
c3:
	mz = em - gx
	goto c4
c5:
	mB = -1
	goto c6
c7:
	mC = mB - b7
	goto c8
c9:
	mD = en - gy
	goto da
db:
	mF = -1
	goto dc
dd:
	mG = mF - b8
	goto de
H:
	nT = 0
	U = nT
	V = nR
	W = nS
	X = nT
	goto i
df:
	b9 = *(*int64)(unsafe.Add(b, uint32(bK)+8))
	if b9 == 0 {
		goto eo
	}
	S = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(b9) < uint64(S) {
		goto ep
	}
	if S == 0 {
		goto eq
	}
	cc = 0
	r = base.I64_clz(S)
	m0 = cc - r
	zw = base.B2i32(r == cc)
	if r == cc {
		goto er
	}
	ep = int64(uint64(b9) >> (uint(m0) % 64))
es:
	aZ = S << (uint(r) % 64)
	m1 = 32
	h = int64(uint64(aZ) >> (uint(m1) % 64))
	m2 = base.I64_div_u_s(ep, h)
	m3 = b9 << (uint(r) % 64)
	m4 = 4294967295
	m5 = m3 & m4
	m6 = int64(uint64(m3) >> (uint(m1) % 64))
	eq = aZ & m4
	gH = ep - m2*h
	cd = m2
et:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cd) <= 4294967295)&base.B2i32(uint64(cd*eq) <= uint64(gH<<32|m6)) == 0 {
		goto eu
	}
	gI = cd
ev:
	gJ = ep<<32 | m6 - gI*aZ
	m9 = base.I64_div_u_s(gJ, h)
	ce = m9
	gK = gJ - m9*h
ew:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ce) <= 4294967295)&base.B2i32(uint64(ce*eq) <= uint64(gK<<32|m5)) == 0 {
		goto ex
	}
	gL = ce
ey:
	nc = 32
	nd = gL + gI<<(uint(nc)%64)
	ne = int64(uint64(gJ<<(uint(nc)%64)|m5-gL*aZ) >> (uint(r) % 64))
	if uint64(S) <= uint64(ne) {
		goto ez
	}
	ng = *(*int64)(unsafe.Add(b, uint32(bK)))
	if r == cc {
		goto eA
	}
	nh = int64(uint64(ng) >> (uint(m0) % 64))
eB:
	gM = ne<<(uint(r)%64) | nh
	ni = base.I64_div_u_s(gM, h)
	nj = ng << (uint(r) % 64)
	nk = nj & 4294967295
	nl = int64(uint64(nj) >> 32)
	gN = gM - ni*h
	cf = ni
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cf) <= 4294967295)&base.B2i32(uint64(cf*eq) <= uint64(gN<<32|nl)) == 0 {
		goto eD
	}
	gO = cf
eE:
	gP = gM<<32 | nl - gO*aZ
	no = base.I64_div_u_s(gP, h)
	cg = no
	gQ = gP - no*h
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cg) <= 4294967295)&base.B2i32(uint64(cg*eq) <= uint64(gQ<<32|nk)) == 0 {
		goto eG
	}
	gR = cg
eH:
	nr = 32
	U = 0
	V = int64(uint64(gP<<(uint(nr)%64)|nk-gR*aZ) >> (uint(r) % 64))
	W = gR + gO<<(uint(nr)%64)
	X = nd
	goto i
eo:
	mI = *(*int64)(unsafe.Add(b, uint32(bK)))
	mJ = *(*int64)(unsafe.Add(b, uint32(c)))
	mK = base.I64_div_u_s(mI, mJ)
	nR = mI - mK*mJ
	nS = mK
	goto H
ep:
	gz = 0
	mL = *(*int64)(unsafe.Add(b, uint32(bK)))
	aX = base.I64_clz(S)
	if aX == gz {
		goto eI
	}
	mM = int64(uint64(mL) >> (uint(gz-aX) % 64))
eJ:
	gA = mM | b9<<(uint(aX)%64)
	eo = S << (uint(aX) % 64)
	mN = 32
	aY = int64(uint64(eo) >> (uint(mN) % 64))
	mO = base.I64_div_u_s(gA, aY)
	mP = mL << (uint(aX) % 64)
	mQ = 4294967295
	mR = mP & mQ
	mS = int64(uint64(mP) >> (uint(mN) % 64))
	mT = eo & mQ
	gB = gA - mO*aY
	ca = mO
eK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ca) <= 4294967295)&base.B2i32(uint64(ca*mT) <= uint64(gB<<32|mS)) == 0 {
		goto eL
	}
	gC = ca
eM:
	gD = gA<<32 | mS - gC*eo
	mW = base.I64_div_u_s(gD, aY)
	cb = mW
	gE = gD - mW*aY
eN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cb) <= 4294967295)&base.B2i32(uint64(cb*mT) <= uint64(gE<<32|mR)) == 0 {
		goto eO
	}
	gF = cb
eP:
	mZ = 32
	nR = int64(uint64(gD<<(uint(mZ)%64)|mR-gF*eo) >> (uint(aX) % 64))
	nS = gF + gC<<(uint(mZ)%64)
	goto H
eI:
	mM = gz
	goto eJ
eL:
	mU = ca - 1
	mV = gB + aY
	if uint64(mV) < 4294967296 {
		gB = mV
		ca = mU
		goto eK
	}
	gC = mU
	goto eM
eO:
	mX = cb - 1
	mY = gE + aY
	if uint64(mY) < 4294967296 {
		cb = mX
		gE = mY
		goto eN
	}
	gF = mX
	goto eP
eq:
	gG = -1
	U = mH
	V = gG
	W = gG
	X = gG
	goto i
er:
	ep = cc
	goto es
eu:
	m7 = cd - 1
	m8 = gH + h
	if uint64(m8) < 4294967296 {
		gH = m8
		cd = m7
		goto et
	}
	gI = m7
	goto ev
ex:
	na = ce - 1
	nb = h + gK
	if uint64(nb) < 4294967296 {
		ce = na
		gK = nb
		goto ew
	}
	gL = na
	goto ey
ez:
	nf = -1
	U = 0
	V = nf
	W = nf
	X = nd
	goto i
eA:
	nh = 0
	goto eB
eD:
	nm = cf - 1
	nn = gN + h
	if uint64(nn) < 4294967296 {
		gN = nn
		cf = nm
		goto eC
	}
	gO = nm
	goto eE
eG:
	np = cg - 1
	nq = h + gQ
	if uint64(nq) < 4294967296 {
		cg = np
		gQ = nq
		goto eF
	}
	gR = np
	goto eH
dg:
	yG = *(*int64)(unsafe.Add(b, uint32(c)))
	er = B<<(uint(a0)%64) | int64(uint64(int64(uint64(yG)>>1))>>(uint(a0^-1)%64))
	goto dh
di:
	gU = 0
	nt = gT<<63 | int64(uint64(gS)>>1)
	ch = base.I64_clz(er)
	if ch == gU {
		goto eQ
	}
	nu = int64(uint64(nt) >> (uint(gU-ch) % 64))
eR:
	gV = nu | ns<<(uint(ch)%64)
	gW = er << (uint(ch) % 64)
	nv = 32
	a1 = int64(uint64(gW) >> (uint(nv) % 64))
	nw = base.I64_div_u_s(gV, a1)
	nx = nt << (uint(ch) % 64)
	ny = 4294967295
	nz = int64(uint64(nx) >> (uint(nv) % 64))
	nA = gW & ny
	gX = gV - nw*a1
	ci = nw
eS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ci) <= 4294967295)&base.B2i32(uint64(ci*nA) <= uint64(gX<<32|nz)) == 0 {
		goto eT
	}
	gY = ci
eU:
	nD = gV<<32 | nz - gY*gW
	nE = base.I64_div_u_s(nD, a1)
	cj = nE
	gZ = nD - nE*a1
eV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cj) <= 4294967295)&base.B2i32(uint64(cj*nA) <= uint64(gZ<<32|nx&ny)) == 0 {
		goto eW
	}
	nH = cj
eX:
	g0 = nH + gY<<32
	goto dj
eQ:
	nu = gU
	goto eR
eT:
	nB = ci - 1
	nC = gX + a1
	if uint64(nC) < 4294967296 {
		gX = nC
		ci = nB
		goto eS
	}
	gY = nB
	goto eU
eW:
	nF = cj - 1
	nG = gZ + a1
	if uint64(nG) < 4294967296 {
		cj = nF
		gZ = nG
		goto eV
	}
	nH = nF
	goto eX
dk:
	nI = es
	goto dl
E:
	if uint64(ck) < uint64(a2) {
		goto eY
	}
	nQ = 0
eZ:
	U = nQ - B + et
	V = ck - a2
	W = T + 1
	X = es
	goto i
dm:
	if uint64(B) <= uint64(et) {
		goto E
	}
	U = et
	V = ck
	W = T
	X = es
	goto i
eY:
	nQ = -1
	goto eZ
dn:
	nZ = ev + 1
	k2 = nZ
	k3 = base.I64_extend_i32_u(base.B2i32(nZ == 0))
	goto k
do:
	n1 = -1
	goto dp
cJ:
	n2 = ew - g5
	goto cK
cL:
	n4 = -1
	goto cM
cN:
	n5 = n4 - cm
	goto cO
cP:
	n6 = ex - g6
	goto cQ
cR:
	n8 = -1
	goto cS
cT:
	n9 = n8 - cn
	goto cU
I:
	pm = 0
	aa = pm
	ab = pk
	ac = pl
	ad = pm
	goto h
cV:
	co = *(*int64)(unsafe.Add(b, uint32(bL)+8))
	if co == 0 {
		goto e0
	}
	Y = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(co) < uint64(Y) {
		goto e1
	}
	if Y == 0 {
		goto e2
	}
	cr = 0
	s = base.I64_clz(Y)
	ot = cr - s
	zA = base.B2i32(s == cr)
	if s == cr {
		goto e3
	}
	ez = int64(uint64(co) >> (uint(ot) % 64))
e4:
	a5 = Y << (uint(s) % 64)
	ou = 32
	i = int64(uint64(a5) >> (uint(ou) % 64))
	ov = base.I64_div_u_s(ez, i)
	ow = co << (uint(s) % 64)
	ox = 4294967295
	oy = ow & ox
	oz = int64(uint64(ow) >> (uint(ou) % 64))
	eA = a5 & ox
	hf = ez - ov*i
	cs = ov
e5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cs) <= 4294967295)&base.B2i32(uint64(cs*eA) <= uint64(hf<<32|oz)) == 0 {
		goto e6
	}
	hg = cs
e7:
	hh = ez<<32 | oz - hg*a5
	oC = base.I64_div_u_s(hh, i)
	ct = oC
	hi = hh - oC*i
e8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ct) <= 4294967295)&base.B2i32(uint64(ct*eA) <= uint64(hi<<32|oy)) == 0 {
		goto e9
	}
	hj = ct
fa:
	oF = 32
	oG = hj + hg<<(uint(oF)%64)
	oH = int64(uint64(hh<<(uint(oF)%64)|oy-hj*a5) >> (uint(s) % 64))
	if uint64(Y) <= uint64(oH) {
		goto fb
	}
	oJ = *(*int64)(unsafe.Add(b, uint32(bL)))
	if s == cr {
		goto fc
	}
	oK = int64(uint64(oJ) >> (uint(ot) % 64))
fd:
	hk = oH<<(uint(s)%64) | oK
	oL = base.I64_div_u_s(hk, i)
	oM = oJ << (uint(s) % 64)
	oN = oM & 4294967295
	oO = int64(uint64(oM) >> 32)
	hl = hk - oL*i
	cu = oL
fe:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cu) <= 4294967295)&base.B2i32(uint64(cu*eA) <= uint64(hl<<32|oO)) == 0 {
		goto ff
	}
	hm = cu
fg:
	hn = hk<<32 | oO - hm*a5
	oR = base.I64_div_u_s(hn, i)
	cv = oR
	ho = hn - oR*i
fh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cv) <= 4294967295)&base.B2i32(uint64(cv*eA) <= uint64(ho<<32|oN)) == 0 {
		goto fi
	}
	hp = cv
fj:
	oU = 32
	aa = 0
	ab = int64(uint64(hn<<(uint(oU)%64)|oN-hp*a5) >> (uint(s) % 64))
	ac = hp + hm<<(uint(oU)%64)
	ad = oG
	goto h
e0:
	ob = *(*int64)(unsafe.Add(b, uint32(bL)))
	oc = *(*int64)(unsafe.Add(b, uint32(c)))
	od = base.I64_div_u_s(ob, oc)
	pk = ob - od*oc
	pl = od
	goto I
e1:
	g7 = 0
	oe = *(*int64)(unsafe.Add(b, uint32(bL)))
	a3 = base.I64_clz(Y)
	if a3 == g7 {
		goto fk
	}
	of = int64(uint64(oe) >> (uint(g7-a3) % 64))
fl:
	g8 = of | co<<(uint(a3)%64)
	ey = Y << (uint(a3) % 64)
	og = 32
	a4 = int64(uint64(ey) >> (uint(og) % 64))
	oh = base.I64_div_u_s(g8, a4)
	oi = oe << (uint(a3) % 64)
	oj = 4294967295
	ok = oi & oj
	ol = int64(uint64(oi) >> (uint(og) % 64))
	om = ey & oj
	g9 = g8 - oh*a4
	cp = oh
fm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cp) <= 4294967295)&base.B2i32(uint64(cp*om) <= uint64(g9<<32|ol)) == 0 {
		goto fn
	}
	ha = cp
fo:
	hb = g8<<32 | ol - ha*ey
	op = base.I64_div_u_s(hb, a4)
	cq = op
	hc = hb - op*a4
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cq) <= 4294967295)&base.B2i32(uint64(cq*om) <= uint64(hc<<32|ok)) == 0 {
		goto fq
	}
	hd = cq
fr:
	os = 32
	pk = int64(uint64(hb<<(uint(os)%64)|ok-hd*ey) >> (uint(a3) % 64))
	pl = hd + ha<<(uint(os)%64)
	goto I
fk:
	of = g7
	goto fl
fn:
	on = cp - 1
	oo = g9 + a4
	if uint64(oo) < 4294967296 {
		g9 = oo
		cp = on
		goto fm
	}
	ha = on
	goto fo
fq:
	oq = cq - 1
	or = hc + a4
	if uint64(or) < 4294967296 {
		cq = oq
		hc = or
		goto fp
	}
	hd = oq
	goto fr
e2:
	he = -1
	aa = oa
	ab = he
	ac = he
	ad = he
	goto h
e3:
	ez = cr
	goto e4
e6:
	oA = cs - 1
	oB = hf + i
	if uint64(oB) < 4294967296 {
		hf = oB
		cs = oA
		goto e5
	}
	hg = oA
	goto e7
e9:
	oD = ct - 1
	oE = i + hi
	if uint64(oE) < 4294967296 {
		ct = oD
		hi = oE
		goto e8
	}
	hj = oD
	goto fa
fb:
	oI = -1
	aa = 0
	ab = oI
	ac = oI
	ad = oG
	goto h
fc:
	oK = 0
	goto fd
ff:
	oP = cu - 1
	oQ = hl + i
	if uint64(oQ) < 4294967296 {
		hl = oQ
		cu = oP
		goto fe
	}
	hm = oP
	goto fg
fi:
	oS = cv - 1
	oT = i + ho
	if uint64(oT) < 4294967296 {
		cv = oS
		ho = oT
		goto fh
	}
	hp = oS
	goto fj
cW:
	yK = *(*int64)(unsafe.Add(b, uint32(c)))
	eB = C<<(uint(a6)%64) | int64(uint64(int64(uint64(yK)>>1))>>(uint(a6^-1)%64))
	goto cX
cY:
	hs = 0
	oW = hr<<63 | int64(uint64(hq)>>1)
	cw = base.I64_clz(eB)
	if cw == hs {
		goto fs
	}
	oX = int64(uint64(oW) >> (uint(hs-cw) % 64))
ft:
	ht = oX | oV<<(uint(cw)%64)
	hu = eB << (uint(cw) % 64)
	oY = 32
	a7 = int64(uint64(hu) >> (uint(oY) % 64))
	oZ = base.I64_div_u_s(ht, a7)
	o0 = oW << (uint(cw) % 64)
	o1 = 4294967295
	o2 = int64(uint64(o0) >> (uint(oY) % 64))
	o3 = hu & o1
	hv = ht - oZ*a7
	cx = oZ
fu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cx) <= 4294967295)&base.B2i32(uint64(cx*o3) <= uint64(hv<<32|o2)) == 0 {
		goto fv
	}
	hw = cx
fw:
	o6 = ht<<32 | o2 - hw*hu
	o7 = base.I64_div_u_s(o6, a7)
	cy = o7
	hx = o6 - o7*a7
fx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cy) <= 4294967295)&base.B2i32(uint64(cy*o3) <= uint64(hx<<32|o0&o1)) == 0 {
		goto fy
	}
	pa = cy
fz:
	hy = pa + hw<<32
	goto cZ
fs:
	oX = hs
	goto ft
fv:
	o4 = cx - 1
	o5 = hv + a7
	if uint64(o5) < 4294967296 {
		hv = o5
		cx = o4
		goto fu
	}
	hw = o4
	goto fw
fy:
	o8 = cy - 1
	o9 = hx + a7
	if uint64(o9) < 4294967296 {
		cy = o8
		hx = o9
		goto fx
	}
	pa = o8
	goto fz
c0:
	pb = eC
	goto c1
D:
	if uint64(cz) < uint64(a8) {
		goto fA
	}
	pj = 0
fB:
	aa = pj - C + eD
	ab = cz - a8
	ac = Z + 1
	ad = eC
	goto h
c2:
	if uint64(C) <= uint64(eD) {
		goto D
	}
	aa = eD
	ab = cz
	ac = Z
	ad = eC
	goto h
fA:
	pj = -1
	goto fB
co:
	pq = eF - hA
	goto cp
cq:
	ps = -1
	goto cr
cs:
	pt = ps - cB
	goto ct
cu:
	pu = eG - hB
	goto cv
cw:
	pw = -1
	goto cx
cy:
	px = pw - cC
	goto cz
J:
	qK = 0
	ag = qK
	ah = qI
	ai = qJ
	aj = qK
	goto g
cA:
	cD = *(*int64)(unsafe.Add(b, uint32(bM)+8))
	if cD == 0 {
		goto fC
	}
	ae = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(cD) < uint64(ae) {
		goto fD
	}
	if ae == 0 {
		goto fE
	}
	cG = 0
	t = base.I64_clz(ae)
	pR = cG - t
	zE = base.B2i32(t == cG)
	if t == cG {
		goto fF
	}
	eI = int64(uint64(cD) >> (uint(pR) % 64))
fG:
	bb = ae << (uint(t) % 64)
	pS = 32
	j = int64(uint64(bb) >> (uint(pS) % 64))
	pT = base.I64_div_u_s(eI, j)
	pU = cD << (uint(t) % 64)
	pV = 4294967295
	pW = pU & pV
	pX = int64(uint64(pU) >> (uint(pS) % 64))
	eJ = bb & pV
	hK = eI - pT*j
	cH = pT
fH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cH) <= 4294967295)&base.B2i32(uint64(cH*eJ) <= uint64(hK<<32|pX)) == 0 {
		goto fI
	}
	hL = cH
fJ:
	hM = eI<<32 | pX - hL*bb
	p0 = base.I64_div_u_s(hM, j)
	cI = p0
	hN = hM - p0*j
fK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cI) <= 4294967295)&base.B2i32(uint64(cI*eJ) <= uint64(hN<<32|pW)) == 0 {
		goto fL
	}
	hO = cI
fM:
	p3 = 32
	p4 = hO + hL<<(uint(p3)%64)
	p5 = int64(uint64(hM<<(uint(p3)%64)|pW-hO*bb) >> (uint(t) % 64))
	if uint64(ae) <= uint64(p5) {
		goto fN
	}
	p7 = *(*int64)(unsafe.Add(b, uint32(bM)))
	if t == cG {
		goto fO
	}
	p8 = int64(uint64(p7) >> (uint(pR) % 64))
fP:
	hP = p5<<(uint(t)%64) | p8
	p9 = base.I64_div_u_s(hP, j)
	qa = p7 << (uint(t) % 64)
	qb = qa & 4294967295
	qc = int64(uint64(qa) >> 32)
	hQ = hP - p9*j
	cJ = p9
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cJ) <= 4294967295)&base.B2i32(uint64(cJ*eJ) <= uint64(hQ<<32|qc)) == 0 {
		goto fR
	}
	hR = cJ
fS:
	hS = hP<<32 | qc - hR*bb
	qf = base.I64_div_u_s(hS, j)
	cK = qf
	hT = hS - qf*j
fT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cK) <= 4294967295)&base.B2i32(uint64(cK*eJ) <= uint64(hT<<32|qb)) == 0 {
		goto fU
	}
	hU = cK
fV:
	qi = 32
	ag = 0
	ah = int64(uint64(hS<<(uint(qi)%64)|qb-hU*bb) >> (uint(t) % 64))
	ai = hU + hR<<(uint(qi)%64)
	aj = p4
	goto g
fC:
	pz = *(*int64)(unsafe.Add(b, uint32(bM)))
	pA = *(*int64)(unsafe.Add(b, uint32(c)))
	pB = base.I64_div_u_s(pz, pA)
	qI = pz - pB*pA
	qJ = pB
	goto J
fD:
	hC = 0
	pC = *(*int64)(unsafe.Add(b, uint32(bM)))
	a9 = base.I64_clz(ae)
	if a9 == hC {
		goto fW
	}
	pD = int64(uint64(pC) >> (uint(hC-a9) % 64))
fX:
	hD = pD | cD<<(uint(a9)%64)
	eH = ae << (uint(a9) % 64)
	pE = 32
	ba = int64(uint64(eH) >> (uint(pE) % 64))
	pF = base.I64_div_u_s(hD, ba)
	pG = pC << (uint(a9) % 64)
	pH = 4294967295
	pI = pG & pH
	pJ = int64(uint64(pG) >> (uint(pE) % 64))
	pK = eH & pH
	hE = hD - pF*ba
	cE = pF
fY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cE) <= 4294967295)&base.B2i32(uint64(cE*pK) <= uint64(hE<<32|pJ)) == 0 {
		goto fZ
	}
	hF = cE
f0:
	hG = hD<<32 | pJ - hF*eH
	pN = base.I64_div_u_s(hG, ba)
	cF = pN
	hH = hG - pN*ba
f1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cF) <= 4294967295)&base.B2i32(uint64(cF*pK) <= uint64(hH<<32|pI)) == 0 {
		goto f2
	}
	hI = cF
f3:
	pQ = 32
	qI = int64(uint64(hG<<(uint(pQ)%64)|pI-hI*eH) >> (uint(a9) % 64))
	qJ = hI + hF<<(uint(pQ)%64)
	goto J
fW:
	pD = hC
	goto fX
fZ:
	pL = cE - 1
	pM = hE + ba
	if uint64(pM) < 4294967296 {
		hE = pM
		cE = pL
		goto fY
	}
	hF = pL
	goto f0
f2:
	pO = cF - 1
	pP = hH + ba
	if uint64(pP) < 4294967296 {
		cF = pO
		hH = pP
		goto f1
	}
	hI = pO
	goto f3
fE:
	hJ = -1
	ag = py
	ah = hJ
	ai = hJ
	aj = hJ
	goto g
fF:
	eI = cG
	goto fG
fI:
	pY = cH - 1
	pZ = hK + j
	if uint64(pZ) < 4294967296 {
		hK = pZ
		cH = pY
		goto fH
	}
	hL = pY
	goto fJ
fL:
	p1 = cI - 1
	p2 = j + hN
	if uint64(p2) < 4294967296 {
		cI = p1
		hN = p2
		goto fK
	}
	hO = p1
	goto fM
fN:
	p6 = -1
	ag = 0
	ah = p6
	ai = p6
	aj = p4
	goto g
fO:
	p8 = 0
	goto fP
fR:
	qd = cJ - 1
	qe = hQ + j
	if uint64(qe) < 4294967296 {
		hQ = qe
		cJ = qd
		goto fQ
	}
	hR = qd
	goto fS
fU:
	qg = cK - 1
	qh = j + hT
	if uint64(qh) < 4294967296 {
		cK = qg
		hT = qh
		goto fT
	}
	hU = qg
	goto fV
cB:
	yP = *(*int64)(unsafe.Add(b, uint32(c)))
	eK = D<<(uint(bc)%64) | int64(uint64(int64(uint64(yP)>>1))>>(uint(bc^-1)%64))
	goto cC
cD:
	hX = 0
	qk = hW<<63 | int64(uint64(hV)>>1)
	cL = base.I64_clz(eK)
	if cL == hX {
		goto f4
	}
	ql = int64(uint64(qk) >> (uint(hX-cL) % 64))
f5:
	hY = ql | qj<<(uint(cL)%64)
	hZ = eK << (uint(cL) % 64)
	qm = 32
	bd = int64(uint64(hZ) >> (uint(qm) % 64))
	qn = base.I64_div_u_s(hY, bd)
	qo = qk << (uint(cL) % 64)
	qp = 4294967295
	qq = int64(uint64(qo) >> (uint(qm) % 64))
	qr = hZ & qp
	h0 = hY - qn*bd
	cM = qn
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cM) <= 4294967295)&base.B2i32(uint64(cM*qr) <= uint64(h0<<32|qq)) == 0 {
		goto f7
	}
	h1 = cM
f8:
	qu = hY<<32 | qq - h1*hZ
	qv = base.I64_div_u_s(qu, bd)
	cN = qv
	h2 = qu - qv*bd
f9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cN) <= 4294967295)&base.B2i32(uint64(cN*qr) <= uint64(h2<<32|qo&qp)) == 0 {
		goto ga
	}
	qy = cN
gb:
	h3 = qy + h1<<32
	goto cE
f4:
	ql = hX
	goto f5
f7:
	qs = cM - 1
	qt = h0 + bd
	if uint64(qt) < 4294967296 {
		h0 = qt
		cM = qs
		goto f6
	}
	h1 = qs
	goto f8
ga:
	qw = cN - 1
	qx = h2 + bd
	if uint64(qx) < 4294967296 {
		cN = qw
		h2 = qx
		goto f9
	}
	qy = qw
	goto gb
cF:
	qz = eL
	goto cG
C:
	if uint64(cO) < uint64(be) {
		goto gc
	}
	qH = 0
gd:
	ag = qH - D + eM
	ah = cO - be
	ai = af + 1
	aj = eL
	goto g
cH:
	if uint64(D) <= uint64(eM) {
		goto C
	}
	ag = eM
	ah = cO
	ai = af
	aj = eL
	goto g
gc:
	qH = -1
	goto gd
ge:
	qO = 0
	if h6 != qO {
		goto gf
	}
	qP = qO
gg:
	qQ = 0 - h7
	qR = (qP-eQ)<<1 | int64(uint64(qQ)>>63)
	if cQ != qR {
		goto gh
	}
	yT = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(yT) < uint64(qQ<<1) {
		goto K
	}
	d = J
	e = ak
	goto a
cI:
	if eQ < 0 {
		goto ge
	}
	goto l
K:
	d = J - 1
	e = ak - base.I64_extend_i32_u(base.B2i32(J == 0))
	goto a
gf:
	qP = -1
	goto gg
gh:
	if uint64(cQ) <= uint64(qR) {
		goto K
	}
	d = J
	e = ak
	goto a
b3:
	qS = eR - h8
	goto b4
b5:
	qU = -1
	goto b6
b7:
	qV = qU - cR
	goto b8
b9:
	qW = eS - h9
	goto ca
cb:
	qY = -1
	goto cc
cd:
	qZ = qY - cS
	goto ce
L:
	sc = 0
	an = sc
	ao = sa
	ap = sb
	aq = sc
	goto f
cf:
	cT = *(*int64)(unsafe.Add(b, uint32(bN)+8))
	if cT == 0 {
		goto gi
	}
	al = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(cT) < uint64(al) {
		goto gj
	}
	if al == 0 {
		goto gk
	}
	cW = 0
	u = base.I64_clz(al)
	rj = cW - u
	zI = base.B2i32(u == cW)
	if u == cW {
		goto gl
	}
	eU = int64(uint64(cT) >> (uint(rj) % 64))
gm:
	bh = al << (uint(u) % 64)
	rk = 32
	k = int64(uint64(bh) >> (uint(rk) % 64))
	rl = base.I64_div_u_s(eU, k)
	rm = cT << (uint(u) % 64)
	rn = 4294967295
	ro = rm & rn
	rp = int64(uint64(rm) >> (uint(rk) % 64))
	eV = bh & rn
	ij = eU - rl*k
	cX = rl
gn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cX) <= 4294967295)&base.B2i32(uint64(cX*eV) <= uint64(ij<<32|rp)) == 0 {
		goto gp
	}
	ik = cX
gq:
	il = eU<<32 | rp - ik*bh
	rs = base.I64_div_u_s(il, k)
	cY = rs
	im = il - rs*k
gr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cY) <= 4294967295)&base.B2i32(uint64(cY*eV) <= uint64(im<<32|ro)) == 0 {
		goto gs
	}
	in = cY
gt:
	rv = 32
	rw = in + ik<<(uint(rv)%64)
	rx = int64(uint64(il<<(uint(rv)%64)|ro-in*bh) >> (uint(u) % 64))
	if uint64(al) <= uint64(rx) {
		goto gu
	}
	rz = *(*int64)(unsafe.Add(b, uint32(bN)))
	if u == cW {
		goto gv
	}
	rA = int64(uint64(rz) >> (uint(rj) % 64))
gw:
	io = rx<<(uint(u)%64) | rA
	rB = base.I64_div_u_s(io, k)
	rC = rz << (uint(u) % 64)
	rD = rC & 4294967295
	rE = int64(uint64(rC) >> 32)
	ip = io - rB*k
	cZ = rB
gx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cZ) <= 4294967295)&base.B2i32(uint64(cZ*eV) <= uint64(ip<<32|rE)) == 0 {
		goto gy
	}
	iq = cZ
gz:
	ir = io<<32 | rE - iq*bh
	rH = base.I64_div_u_s(ir, k)
	c0 = rH
	is = ir - rH*k
gA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(c0) <= 4294967295)&base.B2i32(uint64(c0*eV) <= uint64(is<<32|rD)) == 0 {
		goto gB
	}
	it = c0
gC:
	rK = 32
	an = 0
	ao = int64(uint64(ir<<(uint(rK)%64)|rD-it*bh) >> (uint(u) % 64))
	ap = it + iq<<(uint(rK)%64)
	aq = rw
	goto f
gi:
	q1 = *(*int64)(unsafe.Add(b, uint32(bN)))
	q2 = *(*int64)(unsafe.Add(b, uint32(c)))
	q3 = base.I64_div_u_s(q1, q2)
	sa = q1 - q3*q2
	sb = q3
	goto L
gj:
	ia = 0
	q4 = *(*int64)(unsafe.Add(b, uint32(bN)))
	bf = base.I64_clz(al)
	if bf == ia {
		goto gD
	}
	q5 = int64(uint64(q4) >> (uint(ia-bf) % 64))
gE:
	ib = q5 | cT<<(uint(bf)%64)
	eT = al << (uint(bf) % 64)
	q6 = 32
	bg = int64(uint64(eT) >> (uint(q6) % 64))
	q7 = base.I64_div_u_s(ib, bg)
	q8 = q4 << (uint(bf) % 64)
	q9 = 4294967295
	ra = q8 & q9
	rb = int64(uint64(q8) >> (uint(q6) % 64))
	rc = eT & q9
	ic = ib - q7*bg
	cU = q7
gF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cU) <= 4294967295)&base.B2i32(uint64(cU*rc) <= uint64(ic<<32|rb)) == 0 {
		goto gG
	}
	id = cU
gH:
	ie = ib<<32 | rb - id*eT
	rf = base.I64_div_u_s(ie, bg)
	cV = rf
	ig = ie - rf*bg
gI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(cV) <= 4294967295)&base.B2i32(uint64(cV*rc) <= uint64(ig<<32|ra)) == 0 {
		goto gJ
	}
	ih = cV
gK:
	ri = 32
	sa = int64(uint64(ie<<(uint(ri)%64)|ra-ih*eT) >> (uint(bf) % 64))
	sb = ih + id<<(uint(ri)%64)
	goto L
gD:
	q5 = ia
	goto gE
gG:
	rd = cU - 1
	re = ic + bg
	if uint64(re) < 4294967296 {
		ic = re
		cU = rd
		goto gF
	}
	id = rd
	goto gH
gJ:
	rg = cV - 1
	rh = ig + bg
	if uint64(rh) < 4294967296 {
		cV = rg
		ig = rh
		goto gI
	}
	ih = rg
	goto gK
gk:
	ii = -1
	an = q0
	ao = ii
	ap = ii
	aq = ii
	goto f
gl:
	eU = cW
	goto gm
gp:
	rq = cX - 1
	rr = ij + k
	if uint64(rr) < 4294967296 {
		ij = rr
		cX = rq
		goto gn
	}
	ik = rq
	goto gq
gs:
	rt = cY - 1
	ru = k + im
	if uint64(ru) < 4294967296 {
		cY = rt
		im = ru
		goto gr
	}
	in = rt
	goto gt
gu:
	ry = -1
	an = 0
	ao = ry
	ap = ry
	aq = rw
	goto f
gv:
	rA = 0
	goto gw
gy:
	rF = cZ - 1
	rG = ip + k
	if uint64(rG) < 4294967296 {
		ip = rG
		cZ = rF
		goto gx
	}
	iq = rF
	goto gz
gB:
	rI = c0 - 1
	rJ = k + is
	if uint64(rJ) < 4294967296 {
		c0 = rI
		is = rJ
		goto gA
	}
	it = rI
	goto gC
cg:
	yU = *(*int64)(unsafe.Add(b, uint32(c)))
	eW = E<<(uint(bi)%64) | int64(uint64(int64(uint64(yU)>>1))>>(uint(bi^-1)%64))
	goto ch
ci:
	iw = 0
	rM = iv<<63 | int64(uint64(iu)>>1)
	c1 = base.I64_clz(eW)
	if c1 == iw {
		goto gL
	}
	rN = int64(uint64(rM) >> (uint(iw-c1) % 64))
gM:
	ix = rN | rL<<(uint(c1)%64)
	iy = eW << (uint(c1) % 64)
	rO = 32
	bj = int64(uint64(iy) >> (uint(rO) % 64))
	rP = base.I64_div_u_s(ix, bj)
	rQ = rM << (uint(c1) % 64)
	rR = 4294967295
	rS = int64(uint64(rQ) >> (uint(rO) % 64))
	rT = iy & rR
	iz = ix - rP*bj
	c2 = rP
gN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(c2) <= 4294967295)&base.B2i32(uint64(c2*rT) <= uint64(iz<<32|rS)) == 0 {
		goto gO
	}
	iA = c2
gP:
	rW = ix<<32 | rS - iA*iy
	rX = base.I64_div_u_s(rW, bj)
	c3 = rX
	iB = rW - rX*bj
gQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(c3) <= 4294967295)&base.B2i32(uint64(c3*rT) <= uint64(iB<<32|rQ&rR)) == 0 {
		goto gR
	}
	r0 = c3
gS:
	iC = r0 + iA<<32
	goto cj
gL:
	rN = iw
	goto gM
gO:
	rU = c2 - 1
	rV = iz + bj
	if uint64(rV) < 4294967296 {
		iz = rV
		c2 = rU
		goto gN
	}
	iA = rU
	goto gP
gR:
	rY = c3 - 1
	rZ = iB + bj
	if uint64(rZ) < 4294967296 {
		c3 = rY
		iB = rZ
		goto gQ
	}
	r0 = rY
	goto gS
ck:
	r1 = eX
	goto cl
A:
	if uint64(c4) < uint64(bk) {
		goto gT
	}
	r9 = 0
gU:
	an = r9 - E + eY
	ao = c4 - bk
	ap = am + 1
	aq = eX
	goto f
cm:
	if uint64(E) <= uint64(eY) {
		goto A
	}
	an = eY
	ao = c4
	ap = am
	aq = eX
	goto f
gT:
	r9 = -1
	goto gU
B:
	sk = e2<<1 | int64(uint64(iG)>>63)
	if c6 != sk {
		goto gV
	}
	yZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(yZ) < uint64(iG<<1) {
		goto M
	}
	d = K
	e = ar
	goto a
cn:
	if 0 <= e2 {
		goto B
	}
	sg = 0
	if iF != sg {
		goto gW
	}
	sh = sg
gX:
	si = 0 - iG
	sj = (sh-e2)<<1 | int64(uint64(si)>>63)
	if c6 != sj {
		goto gY
	}
	yY = *(*int64)(unsafe.Add(b, uint32(l2)))
	if !(uint64(yY) <= uint64(si<<1)) {
		d = K
		e = ar
		goto a
	}
gZ:
	d = K - 1
	e = ar - base.I64_extend_i32_u(base.B2i32(K == 0))
	goto a
gW:
	sh = -1
	goto gX
gY:
	if uint64(c6) <= uint64(sj) {
		goto gZ
	}
	d = K
	e = ar
	goto a
M:
	sl = K + 1
	d = sl
	e = ar + base.I64_extend_i32_u(base.B2i32(sl == 0))
	goto a
gV:
	if uint64(c6) <= uint64(sk) {
		goto M
	}
	d = K
	e = ar
	goto a
bA:
	sm = e3 - iH
	goto bB
bC:
	so = -1
	goto bD
bE:
	sp = so - c7
	goto bF
bG:
	sq = e4 - iI
	goto bH
bI:
	ss = -1
	goto bJ
bK:
	st = ss - c8
	goto bL
N:
	tG = 0
	au = tG
	av = tE
	aw = tF
	ax = tG
	goto e
bM:
	c9 = *(*int64)(unsafe.Add(b, uint32(bO)+8))
	if c9 == 0 {
		goto g0
	}
	as = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(c9) < uint64(as) {
		goto g1
	}
	if as == 0 {
		goto g2
	}
	dc = 0
	v = base.I64_clz(as)
	sN = dc - v
	zM = base.B2i32(v == dc)
	if v == dc {
		goto g3
	}
	e6 = int64(uint64(c9) >> (uint(sN) % 64))
g4:
	bn = as << (uint(v) % 64)
	sO = 32
	l = int64(uint64(bn) >> (uint(sO) % 64))
	sP = base.I64_div_u_s(e6, l)
	sQ = c9 << (uint(v) % 64)
	sR = 4294967295
	sS = sQ & sR
	sT = int64(uint64(sQ) >> (uint(sO) % 64))
	e7 = bn & sR
	iR = e6 - sP*l
	dd = sP
g5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dd) <= 4294967295)&base.B2i32(uint64(dd*e7) <= uint64(iR<<32|sT)) == 0 {
		goto g6
	}
	iS = dd
g7:
	iT = e6<<32 | sT - iS*bn
	sW = base.I64_div_u_s(iT, l)
	de = sW
	iU = iT - sW*l
g8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(de) <= 4294967295)&base.B2i32(uint64(de*e7) <= uint64(iU<<32|sS)) == 0 {
		goto g9
	}
	iV = de
ha:
	sZ = 32
	s0 = iV + iS<<(uint(sZ)%64)
	s1 = int64(uint64(iT<<(uint(sZ)%64)|sS-iV*bn) >> (uint(v) % 64))
	if uint64(as) <= uint64(s1) {
		goto hb
	}
	s3 = *(*int64)(unsafe.Add(b, uint32(bO)))
	if v == dc {
		goto hc
	}
	s4 = int64(uint64(s3) >> (uint(sN) % 64))
hd:
	iW = s1<<(uint(v)%64) | s4
	s5 = base.I64_div_u_s(iW, l)
	s6 = s3 << (uint(v) % 64)
	s7 = s6 & 4294967295
	s8 = int64(uint64(s6) >> 32)
	iX = iW - s5*l
	df = s5
he:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(df) <= 4294967295)&base.B2i32(uint64(df*e7) <= uint64(iX<<32|s8)) == 0 {
		goto hf
	}
	iY = df
hg:
	iZ = iW<<32 | s8 - iY*bn
	tb = base.I64_div_u_s(iZ, l)
	dg = tb
	i0 = iZ - tb*l
hh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dg) <= 4294967295)&base.B2i32(uint64(dg*e7) <= uint64(i0<<32|s7)) == 0 {
		goto hi
	}
	i1 = dg
hj:
	te = 32
	au = 0
	av = int64(uint64(iZ<<(uint(te)%64)|s7-i1*bn) >> (uint(v) % 64))
	aw = i1 + iY<<(uint(te)%64)
	ax = s0
	goto e
g0:
	sv = *(*int64)(unsafe.Add(b, uint32(bO)))
	sw = *(*int64)(unsafe.Add(b, uint32(c)))
	sx = base.I64_div_u_s(sv, sw)
	tE = sv - sx*sw
	tF = sx
	goto N
g1:
	iJ = 0
	sy = *(*int64)(unsafe.Add(b, uint32(bO)))
	bl = base.I64_clz(as)
	if bl == iJ {
		goto hk
	}
	sz = int64(uint64(sy) >> (uint(iJ-bl) % 64))
hl:
	iK = sz | c9<<(uint(bl)%64)
	e5 = as << (uint(bl) % 64)
	sA = 32
	bm = int64(uint64(e5) >> (uint(sA) % 64))
	sB = base.I64_div_u_s(iK, bm)
	sC = sy << (uint(bl) % 64)
	sD = 4294967295
	sE = sC & sD
	sF = int64(uint64(sC) >> (uint(sA) % 64))
	sG = e5 & sD
	iL = iK - sB*bm
	da = sB
hm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(da) <= 4294967295)&base.B2i32(uint64(da*sG) <= uint64(iL<<32|sF)) == 0 {
		goto hn
	}
	iM = da
ho:
	iN = iK<<32 | sF - iM*e5
	sJ = base.I64_div_u_s(iN, bm)
	db = sJ
	iO = iN - sJ*bm
hp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(db) <= 4294967295)&base.B2i32(uint64(db*sG) <= uint64(iO<<32|sE)) == 0 {
		goto hq
	}
	iP = db
hr:
	sM = 32
	tE = int64(uint64(iN<<(uint(sM)%64)|sE-iP*e5) >> (uint(bl) % 64))
	tF = iP + iM<<(uint(sM)%64)
	goto N
hk:
	sz = iJ
	goto hl
hn:
	sH = da - 1
	sI = iL + bm
	if uint64(sI) < 4294967296 {
		iL = sI
		da = sH
		goto hm
	}
	iM = sH
	goto ho
hq:
	sK = db - 1
	sL = iO + bm
	if uint64(sL) < 4294967296 {
		db = sK
		iO = sL
		goto hp
	}
	iP = sK
	goto hr
g2:
	iQ = -1
	au = su
	av = iQ
	aw = iQ
	ax = iQ
	goto e
g3:
	e6 = dc
	goto g4
g6:
	sU = dd - 1
	sV = iR + l
	if uint64(sV) < 4294967296 {
		iR = sV
		dd = sU
		goto g5
	}
	iS = sU
	goto g7
g9:
	sX = de - 1
	sY = l + iU
	if uint64(sY) < 4294967296 {
		de = sX
		iU = sY
		goto g8
	}
	iV = sX
	goto ha
hb:
	s2 = -1
	au = 0
	av = s2
	aw = s2
	ax = s0
	goto e
hc:
	s4 = 0
	goto hd
hf:
	s9 = df - 1
	ta = iX + l
	if uint64(ta) < 4294967296 {
		iX = ta
		df = s9
		goto he
	}
	iY = s9
	goto hg
hi:
	tc = dg - 1
	td = l + i0
	if uint64(td) < 4294967296 {
		dg = tc
		i0 = td
		goto hh
	}
	i1 = tc
	goto hj
bN:
	y0 = *(*int64)(unsafe.Add(b, uint32(c)))
	e8 = F<<(uint(bo)%64) | int64(uint64(int64(uint64(y0)>>1))>>(uint(bo^-1)%64))
	goto bO
bP:
	i4 = 0
	tg = i3<<63 | int64(uint64(i2)>>1)
	dh = base.I64_clz(e8)
	if dh == i4 {
		goto hs
	}
	th = int64(uint64(tg) >> (uint(i4-dh) % 64))
ht:
	i5 = th | tf<<(uint(dh)%64)
	i6 = e8 << (uint(dh) % 64)
	ti = 32
	bp = int64(uint64(i6) >> (uint(ti) % 64))
	tj = base.I64_div_u_s(i5, bp)
	tk = tg << (uint(dh) % 64)
	tl = 4294967295
	tm = int64(uint64(tk) >> (uint(ti) % 64))
	tn = i6 & tl
	i7 = i5 - tj*bp
	di = tj
hu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(di) <= 4294967295)&base.B2i32(uint64(di*tn) <= uint64(i7<<32|tm)) == 0 {
		goto hv
	}
	i8 = di
hw:
	tq = i5<<32 | tm - i8*i6
	tr = base.I64_div_u_s(tq, bp)
	dj = tr
	i9 = tq - tr*bp
hx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dj) <= 4294967295)&base.B2i32(uint64(dj*tn) <= uint64(i9<<32|tk&tl)) == 0 {
		goto hy
	}
	tu = dj
hz:
	ja = tu + i8<<32
	goto bQ
hs:
	th = i4
	goto ht
hv:
	to = di - 1
	tp = i7 + bp
	if uint64(tp) < 4294967296 {
		i7 = tp
		di = to
		goto hu
	}
	i8 = to
	goto hw
hy:
	ts = dj - 1
	tt = i9 + bp
	if uint64(tt) < 4294967296 {
		dj = ts
		i9 = tt
		goto hx
	}
	tu = ts
	goto hz
bR:
	tv = e9
	goto bS
x:
	if uint64(dk) < uint64(bq) {
		goto hA
	}
	tD = 0
hB:
	au = tD - F + fa
	av = dk - bq
	aw = at + 1
	ax = e9
	goto e
bT:
	if uint64(F) <= uint64(fa) {
		goto x
	}
	au = fa
	av = dk
	aw = at
	ax = e9
	goto e
hA:
	tD = -1
	goto hB
bU:
	tM = -1
	goto bV
bW:
	tP = tM - dn
	goto bX
bY:
	jf = 0 - tQ
	goto bZ
b0:
	if uint64(jc) <= uint64(tR) {
		goto b1
	}
	d = je
	e = jd
	goto a
y:
	tU = -1
	jg = tU
	fd = tU
	goto z
b2:
	tS = 0
	if dm < tS {
		goto y
	}
	jg = tS
	fd = 1
	goto z
a7:
	tW = fe - jh
	goto a8
a9:
	tY = -1
	goto ba
bb:
	tZ = tY - do
	goto bc
bd:
	t0 = ff - ji
	goto be
bf:
	t2 = -1
	goto bg
bh:
	t3 = t2 - dp
	goto bi
O:
	vg = 0
	aA = vg
	aB = ve
	aC = vf
	aD = vg
	goto d
bj:
	dq = *(*int64)(unsafe.Add(b, uint32(bP)+8))
	if dq == 0 {
		goto hC
	}
	ay = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(dq) < uint64(ay) {
		goto hD
	}
	if ay == 0 {
		goto hE
	}
	dt = 0
	w = base.I64_clz(ay)
	un = dt - w
	zR = base.B2i32(w == dt)
	if w == dt {
		goto hF
	}
	fh = int64(uint64(dq) >> (uint(un) % 64))
hG:
	bt = ay << (uint(w) % 64)
	uo = 32
	n = int64(uint64(bt) >> (uint(uo) % 64))
	up = base.I64_div_u_s(fh, n)
	uq = dq << (uint(w) % 64)
	ur = 4294967295
	us = uq & ur
	ut = int64(uint64(uq) >> (uint(uo) % 64))
	fi = bt & ur
	jr = fh - up*n
	du = up
hH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(du) <= 4294967295)&base.B2i32(uint64(du*fi) <= uint64(jr<<32|ut)) == 0 {
		goto hI
	}
	js = du
hJ:
	jt = fh<<32 | ut - js*bt
	uw = base.I64_div_u_s(jt, n)
	dv = uw
	ju = jt - uw*n
hK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dv) <= 4294967295)&base.B2i32(uint64(dv*fi) <= uint64(ju<<32|us)) == 0 {
		goto hL
	}
	jv = dv
hM:
	uz = 32
	uA = jv + js<<(uint(uz)%64)
	uB = int64(uint64(jt<<(uint(uz)%64)|us-jv*bt) >> (uint(w) % 64))
	if uint64(ay) <= uint64(uB) {
		goto hN
	}
	uD = *(*int64)(unsafe.Add(b, uint32(bP)))
	if w == dt {
		goto hO
	}
	uE = int64(uint64(uD) >> (uint(un) % 64))
hP:
	jw = uB<<(uint(w)%64) | uE
	uF = base.I64_div_u_s(jw, n)
	uG = uD << (uint(w) % 64)
	uH = uG & 4294967295
	uI = int64(uint64(uG) >> 32)
	jx = jw - uF*n
	dw = uF
hQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dw) <= 4294967295)&base.B2i32(uint64(dw*fi) <= uint64(jx<<32|uI)) == 0 {
		goto hR
	}
	jy = dw
hS:
	jz = jw<<32 | uI - jy*bt
	uL = base.I64_div_u_s(jz, n)
	dx = uL
	jA = jz - uL*n
hT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dx) <= 4294967295)&base.B2i32(uint64(dx*fi) <= uint64(jA<<32|uH)) == 0 {
		goto hU
	}
	jB = dx
hV:
	uO = 32
	aA = 0
	aB = int64(uint64(jz<<(uint(uO)%64)|uH-jB*bt) >> (uint(w) % 64))
	aC = jB + jy<<(uint(uO)%64)
	aD = uA
	goto d
hC:
	t5 = *(*int64)(unsafe.Add(b, uint32(bP)))
	t6 = *(*int64)(unsafe.Add(b, uint32(c)))
	t7 = base.I64_div_u_s(t5, t6)
	ve = t5 - t7*t6
	vf = t7
	goto O
hD:
	jj = 0
	t8 = *(*int64)(unsafe.Add(b, uint32(bP)))
	br = base.I64_clz(ay)
	if br == jj {
		goto hW
	}
	t9 = int64(uint64(t8) >> (uint(jj-br) % 64))
hX:
	jk = t9 | dq<<(uint(br)%64)
	fg = ay << (uint(br) % 64)
	ua = 32
	bs = int64(uint64(fg) >> (uint(ua) % 64))
	ub = base.I64_div_u_s(jk, bs)
	uc = t8 << (uint(br) % 64)
	ud = 4294967295
	ue = uc & ud
	uf = int64(uint64(uc) >> (uint(ua) % 64))
	ug = fg & ud
	jl = jk - ub*bs
	dr = ub
hY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dr) <= 4294967295)&base.B2i32(uint64(dr*ug) <= uint64(jl<<32|uf)) == 0 {
		goto hZ
	}
	jm = dr
h0:
	jn = jk<<32 | uf - jm*fg
	uj = base.I64_div_u_s(jn, bs)
	ds = uj
	jo = jn - uj*bs
h1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ds) <= 4294967295)&base.B2i32(uint64(ds*ug) <= uint64(jo<<32|ue)) == 0 {
		goto h2
	}
	jp = ds
h3:
	um = 32
	ve = int64(uint64(jn<<(uint(um)%64)|ue-jp*fg) >> (uint(br) % 64))
	vf = jp + jm<<(uint(um)%64)
	goto O
hW:
	t9 = jj
	goto hX
hZ:
	uh = dr - 1
	ui = jl + bs
	if uint64(ui) < 4294967296 {
		jl = ui
		dr = uh
		goto hY
	}
	jm = uh
	goto h0
h2:
	uk = ds - 1
	ul = jo + bs
	if uint64(ul) < 4294967296 {
		ds = uk
		jo = ul
		goto h1
	}
	jp = uk
	goto h3
hE:
	jq = -1
	aA = t4
	aB = jq
	aC = jq
	aD = jq
	goto d
hF:
	fh = dt
	goto hG
hI:
	uu = du - 1
	uv = jr + n
	if uint64(uv) < 4294967296 {
		jr = uv
		du = uu
		goto hH
	}
	js = uu
	goto hJ
hL:
	ux = dv - 1
	uy = n + ju
	if uint64(uy) < 4294967296 {
		dv = ux
		ju = uy
		goto hK
	}
	jv = ux
	goto hM
hN:
	uC = -1
	aA = 0
	aB = uC
	aC = uC
	aD = uA
	goto d
hO:
	uE = 0
	goto hP
hR:
	uJ = dw - 1
	uK = jx + n
	if uint64(uK) < 4294967296 {
		jx = uK
		dw = uJ
		goto hQ
	}
	jy = uJ
	goto hS
hU:
	uM = dx - 1
	uN = n + jA
	if uint64(uN) < 4294967296 {
		dx = uM
		jA = uN
		goto hT
	}
	jB = uM
	goto hV
bk:
	y6 = *(*int64)(unsafe.Add(b, uint32(c)))
	fj = G<<(uint(bu)%64) | int64(uint64(int64(uint64(y6)>>1))>>(uint(bu^-1)%64))
	goto bl
bm:
	jE = 0
	uQ = jD<<63 | int64(uint64(jC)>>1)
	dy = base.I64_clz(fj)
	if dy == jE {
		goto h4
	}
	uR = int64(uint64(uQ) >> (uint(jE-dy) % 64))
h5:
	jF = uR | uP<<(uint(dy)%64)
	jG = fj << (uint(dy) % 64)
	uS = 32
	bv = int64(uint64(jG) >> (uint(uS) % 64))
	uT = base.I64_div_u_s(jF, bv)
	uU = uQ << (uint(dy) % 64)
	uV = 4294967295
	uW = int64(uint64(uU) >> (uint(uS) % 64))
	uX = jG & uV
	jH = jF - uT*bv
	dz = uT
h6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dz) <= 4294967295)&base.B2i32(uint64(dz*uX) <= uint64(jH<<32|uW)) == 0 {
		goto h7
	}
	jI = dz
h8:
	u0 = jF<<32 | uW - jI*jG
	u1 = base.I64_div_u_s(u0, bv)
	dA = u1
	jJ = u0 - u1*bv
h9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dA) <= 4294967295)&base.B2i32(uint64(dA*uX) <= uint64(jJ<<32|uU&uV)) == 0 {
		goto ia
	}
	u4 = dA
ib:
	jK = u4 + jI<<32
	goto bn
h4:
	uR = jE
	goto h5
h7:
	uY = dz - 1
	uZ = jH + bv
	if uint64(uZ) < 4294967296 {
		jH = uZ
		dz = uY
		goto h6
	}
	jI = uY
	goto h8
ia:
	u2 = dA - 1
	u3 = jJ + bv
	if uint64(u3) < 4294967296 {
		dA = u2
		jJ = u3
		goto h9
	}
	u4 = u2
	goto ib
bo:
	u5 = fk
	goto bp
u:
	if uint64(dB) < uint64(bw) {
		goto ic
	}
	vd = 0
id:
	aA = vd - G + fl
	aB = dB - bw
	aC = az + 1
	aD = fk
	goto d
bq:
	if uint64(G) <= uint64(fl) {
		goto u
	}
	aA = fl
	aB = dB
	aC = az
	aD = fk
	goto d
ic:
	vd = -1
	goto id
br:
	vm = -1
	goto bs
bt:
	vp = vm - dE
	goto bu
bv:
	jP = 0 - vq
	goto bw
bx:
	if uint64(jM) <= uint64(vr) {
		goto by
	}
	d = jO
	e = jN
	goto a
v:
	vu = -1
	jQ = vu
	fo = vu
	goto w
bz:
	vs = 0
	if dD < vs {
		goto v
	}
	jQ = vs
	fo = 1
	goto w
aw:
	vw = fp - jR
	goto ax
ay:
	vy = -1
	goto az
aA:
	vz = vy - dF
	goto aB
aC:
	vA = fq - jS
	goto aD
aE:
	vC = -1
	goto aF
aG:
	vD = vC - dG
	goto aH
P:
	wQ = 0
	aG = wQ
	aH = wO
	aI = wP
	aJ = wQ
	goto c
aI:
	dH = *(*int64)(unsafe.Add(b, uint32(bQ)+8))
	if dH == 0 {
		goto ie
	}
	aE = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(dH) < uint64(aE) {
		goto ig
	}
	if aE == 0 {
		goto ih
	}
	dK = 0
	x = base.I64_clz(aE)
	vX = dK - x
	zW = base.B2i32(x == dK)
	if x == dK {
		goto ii
	}
	fs = int64(uint64(dH) >> (uint(vX) % 64))
ij:
	bz = aE << (uint(x) % 64)
	vY = 32
	o = int64(uint64(bz) >> (uint(vY) % 64))
	vZ = base.I64_div_u_s(fs, o)
	v0 = dH << (uint(x) % 64)
	v1 = 4294967295
	v2 = v0 & v1
	v3 = int64(uint64(v0) >> (uint(vY) % 64))
	ft = bz & v1
	j1 = fs - vZ*o
	dL = vZ
ik:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dL) <= 4294967295)&base.B2i32(uint64(dL*ft) <= uint64(j1<<32|v3)) == 0 {
		goto il
	}
	j2 = dL
im:
	j3 = fs<<32 | v3 - j2*bz
	v6 = base.I64_div_u_s(j3, o)
	dM = v6
	j4 = j3 - v6*o
in:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dM) <= 4294967295)&base.B2i32(uint64(dM*ft) <= uint64(j4<<32|v2)) == 0 {
		goto io
	}
	j5 = dM
ip:
	v9 = 32
	wa = j5 + j2<<(uint(v9)%64)
	wb = int64(uint64(j3<<(uint(v9)%64)|v2-j5*bz) >> (uint(x) % 64))
	if uint64(aE) <= uint64(wb) {
		goto iq
	}
	wd = *(*int64)(unsafe.Add(b, uint32(bQ)))
	if x == dK {
		goto ir
	}
	we = int64(uint64(wd) >> (uint(vX) % 64))
is:
	j6 = wb<<(uint(x)%64) | we
	wf = base.I64_div_u_s(j6, o)
	wg = wd << (uint(x) % 64)
	wh = wg & 4294967295
	wi = int64(uint64(wg) >> 32)
	j7 = j6 - wf*o
	dN = wf
it:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dN) <= 4294967295)&base.B2i32(uint64(dN*ft) <= uint64(j7<<32|wi)) == 0 {
		goto iu
	}
	j8 = dN
iv:
	j9 = j6<<32 | wi - j8*bz
	wl = base.I64_div_u_s(j9, o)
	dO = wl
	ka = j9 - wl*o
iw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dO) <= 4294967295)&base.B2i32(uint64(dO*ft) <= uint64(ka<<32|wh)) == 0 {
		goto ix
	}
	kb = dO
iy:
	wo = 32
	aG = 0
	aH = int64(uint64(j9<<(uint(wo)%64)|wh-kb*bz) >> (uint(x) % 64))
	aI = kb + j8<<(uint(wo)%64)
	aJ = wa
	goto c
ie:
	vF = *(*int64)(unsafe.Add(b, uint32(bQ)))
	vG = *(*int64)(unsafe.Add(b, uint32(c)))
	vH = base.I64_div_u_s(vF, vG)
	wO = vF - vH*vG
	wP = vH
	goto P
ig:
	jT = 0
	vI = *(*int64)(unsafe.Add(b, uint32(bQ)))
	bx = base.I64_clz(aE)
	if bx == jT {
		goto iz
	}
	vJ = int64(uint64(vI) >> (uint(jT-bx) % 64))
iA:
	jU = vJ | dH<<(uint(bx)%64)
	fr = aE << (uint(bx) % 64)
	vK = 32
	by = int64(uint64(fr) >> (uint(vK) % 64))
	vL = base.I64_div_u_s(jU, by)
	vM = vI << (uint(bx) % 64)
	vN = 4294967295
	vO = vM & vN
	vP = int64(uint64(vM) >> (uint(vK) % 64))
	vQ = fr & vN
	jV = jU - vL*by
	dI = vL
iB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dI) <= 4294967295)&base.B2i32(uint64(dI*vQ) <= uint64(jV<<32|vP)) == 0 {
		goto iC
	}
	jW = dI
iD:
	jX = jU<<32 | vP - jW*fr
	vT = base.I64_div_u_s(jX, by)
	dJ = vT
	jY = jX - vT*by
iE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dJ) <= 4294967295)&base.B2i32(uint64(dJ*vQ) <= uint64(jY<<32|vO)) == 0 {
		goto iF
	}
	jZ = dJ
iG:
	vW = 32
	wO = int64(uint64(jX<<(uint(vW)%64)|vO-jZ*fr) >> (uint(bx) % 64))
	wP = jZ + jW<<(uint(vW)%64)
	goto P
iz:
	vJ = jT
	goto iA
iC:
	vR = dI - 1
	vS = jV + by
	if uint64(vS) < 4294967296 {
		jV = vS
		dI = vR
		goto iB
	}
	jW = vR
	goto iD
iF:
	vU = dJ - 1
	vV = jY + by
	if uint64(vV) < 4294967296 {
		dJ = vU
		jY = vV
		goto iE
	}
	jZ = vU
	goto iG
ih:
	j0 = -1
	aG = vE
	aH = j0
	aI = j0
	aJ = j0
	goto c
ii:
	fs = dK
	goto ij
il:
	v4 = dL - 1
	v5 = j1 + o
	if uint64(v5) < 4294967296 {
		j1 = v5
		dL = v4
		goto ik
	}
	j2 = v4
	goto im
io:
	v7 = dM - 1
	v8 = o + j4
	if uint64(v8) < 4294967296 {
		dM = v7
		j4 = v8
		goto in
	}
	j5 = v7
	goto ip
iq:
	wc = -1
	aG = 0
	aH = wc
	aI = wc
	aJ = wa
	goto c
ir:
	we = 0
	goto is
iu:
	wj = dN - 1
	wk = j7 + o
	if uint64(wk) < 4294967296 {
		j7 = wk
		dN = wj
		goto it
	}
	j8 = wj
	goto iv
ix:
	wm = dO - 1
	wn = o + ka
	if uint64(wn) < 4294967296 {
		dO = wm
		ka = wn
		goto iw
	}
	kb = wm
	goto iy
aJ:
	zc = *(*int64)(unsafe.Add(b, uint32(c)))
	fu = H<<(uint(bA)%64) | int64(uint64(int64(uint64(zc)>>1))>>(uint(bA^-1)%64))
	goto aK
aL:
	ke = 0
	wq = kd<<63 | int64(uint64(kc)>>1)
	dP = base.I64_clz(fu)
	if dP == ke {
		goto iH
	}
	wr = int64(uint64(wq) >> (uint(ke-dP) % 64))
iI:
	kf = wr | wp<<(uint(dP)%64)
	kg = fu << (uint(dP) % 64)
	ws = 32
	bB = int64(uint64(kg) >> (uint(ws) % 64))
	wt = base.I64_div_u_s(kf, bB)
	wu = wq << (uint(dP) % 64)
	wv = 4294967295
	ww = int64(uint64(wu) >> (uint(ws) % 64))
	wx = kg & wv
	kh = kf - wt*bB
	dQ = wt
iJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dQ) <= 4294967295)&base.B2i32(uint64(dQ*wx) <= uint64(kh<<32|ww)) == 0 {
		goto iK
	}
	ki = dQ
iL:
	wA = kf<<32 | ww - ki*kg
	wB = base.I64_div_u_s(wA, bB)
	dR = wB
	kj = wA - wB*bB
iM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dR) <= 4294967295)&base.B2i32(uint64(dR*wx) <= uint64(kj<<32|wu&wv)) == 0 {
		goto iN
	}
	wE = dR
iO:
	kk = wE + ki<<32
	goto aM
iH:
	wr = ke
	goto iI
iK:
	wy = dQ - 1
	wz = kh + bB
	if uint64(wz) < 4294967296 {
		kh = wz
		dQ = wy
		goto iJ
	}
	ki = wy
	goto iL
iN:
	wC = dR - 1
	wD = kj + bB
	if uint64(wD) < 4294967296 {
		dR = wC
		kj = wD
		goto iM
	}
	wE = wC
	goto iO
aN:
	wF = fv
	goto aO
o:
	if uint64(dS) < uint64(bC) {
		goto iP
	}
	wN = 0
iQ:
	aG = wN - H + fw
	aH = dS - bC
	aI = aF + 1
	aJ = fv
	goto c
aP:
	if uint64(H) <= uint64(fw) {
		goto o
	}
	aG = fw
	aH = dS
	aI = aF
	aJ = fv
	goto c
iP:
	wN = -1
	goto iQ
aQ:
	kr = 0 - fB
	dU = fC
	dV = kn
	goto p
aR:
	kp = ko
	goto aS
aT:
	wV = -1
	goto aU
aV:
	wW = wV - y
	goto aW
q:
	wX = -1
	kq = wX
	fE = wX
	goto r
aX:
	if aK < 0 {
		goto q
	}
	kq = k4
	fE = 1
	goto r
aY:
	w0 = -1
	goto aZ
a0:
	w1 = w0 - y
	goto a1
a2:
	ks = kr
	goto a3
a4:
	if uint64(fz) <= uint64(w2) {
		goto a5
	}
	d = dU
	e = dV
	goto a
s:
	w5 = -1
	kt = w5
	fF = w5
	goto t
a6:
	w3 = 0
	if aK < w3 {
		goto s
	}
	kt = w3
	fF = 1
	goto t
ac:
	w7 = fG - ku
	goto ad
ae:
	w9 = -1
	goto af
ag:
	xa = w9 - dW
	goto ah
ai:
	xb = fH - kv
	goto aj
ak:
	xd = -1
	goto al
am:
	xe = xd - dX
	goto an
Q:
	yr = 0
	aN = yr
	aO = yp
	aP = yq
	aQ = yr
	goto b
ao:
	dY = *(*int64)(unsafe.Add(b, uint32(bR)+8))
	if dY == 0 {
		goto iR
	}
	aL = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(dY) < uint64(aL) {
		goto iS
	}
	if aL == 0 {
		goto iT
	}
	d1 = 0
	z = base.I64_clz(aL)
	xy = d1 - z
	z2 = base.B2i32(z == d1)
	if z == d1 {
		goto iU
	}
	fJ = int64(uint64(dY) >> (uint(xy) % 64))
iV:
	bF = aL << (uint(z) % 64)
	xz = 32
	p = int64(uint64(bF) >> (uint(xz) % 64))
	xA = base.I64_div_u_s(fJ, p)
	xB = dY << (uint(z) % 64)
	xC = 4294967295
	xD = xB & xC
	xE = int64(uint64(xB) >> (uint(xz) % 64))
	fK = bF & xC
	kE = fJ - xA*p
	d2 = xA
iW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d2) <= 4294967295)&base.B2i32(uint64(d2*fK) <= uint64(kE<<32|xE)) == 0 {
		goto iX
	}
	kF = d2
iY:
	kG = fJ<<32 | xE - kF*bF
	xH = base.I64_div_u_s(kG, p)
	d3 = xH
	kH = kG - xH*p
iZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d3) <= 4294967295)&base.B2i32(uint64(d3*fK) <= uint64(kH<<32|xD)) == 0 {
		goto i0
	}
	kI = d3
i1:
	xK = 32
	xL = kI + kF<<(uint(xK)%64)
	xM = int64(uint64(kG<<(uint(xK)%64)|xD-kI*bF) >> (uint(z) % 64))
	if uint64(aL) <= uint64(xM) {
		goto i2
	}
	xO = *(*int64)(unsafe.Add(b, uint32(bR)))
	if z == d1 {
		goto i3
	}
	xP = int64(uint64(xO) >> (uint(xy) % 64))
i4:
	kJ = xM<<(uint(z)%64) | xP
	xQ = base.I64_div_u_s(kJ, p)
	xR = xO << (uint(z) % 64)
	xS = xR & 4294967295
	xT = int64(uint64(xR) >> 32)
	kK = kJ - xQ*p
	d4 = xQ
i5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d4) <= 4294967295)&base.B2i32(uint64(d4*fK) <= uint64(kK<<32|xT)) == 0 {
		goto i6
	}
	kL = d4
i7:
	kM = kJ<<32 | xT - kL*bF
	xW = base.I64_div_u_s(kM, p)
	d5 = xW
	kN = kM - xW*p
i8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d5) <= 4294967295)&base.B2i32(uint64(d5*fK) <= uint64(kN<<32|xS)) == 0 {
		goto i9
	}
	kO = d5
ja:
	xZ = 32
	aN = 0
	aO = int64(uint64(kM<<(uint(xZ)%64)|xS-kO*bF) >> (uint(z) % 64))
	aP = kO + kL<<(uint(xZ)%64)
	aQ = xL
	goto b
iR:
	xg = *(*int64)(unsafe.Add(b, uint32(bR)))
	xh = *(*int64)(unsafe.Add(b, uint32(c)))
	xi = base.I64_div_u_s(xg, xh)
	yp = xg - xi*xh
	yq = xi
	goto Q
iS:
	kw = 0
	xj = *(*int64)(unsafe.Add(b, uint32(bR)))
	bD = base.I64_clz(aL)
	if bD == kw {
		goto jb
	}
	xk = int64(uint64(xj) >> (uint(kw-bD) % 64))
jc:
	kx = xk | dY<<(uint(bD)%64)
	fI = aL << (uint(bD) % 64)
	xl = 32
	bE = int64(uint64(fI) >> (uint(xl) % 64))
	xm = base.I64_div_u_s(kx, bE)
	xn = xj << (uint(bD) % 64)
	xo = 4294967295
	xp = xn & xo
	xq = int64(uint64(xn) >> (uint(xl) % 64))
	xr = fI & xo
	ky = kx - xm*bE
	dZ = xm
jd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(dZ) <= 4294967295)&base.B2i32(uint64(dZ*xr) <= uint64(ky<<32|xq)) == 0 {
		goto je
	}
	kz = dZ
jf:
	kA = kx<<32 | xq - kz*fI
	xu = base.I64_div_u_s(kA, bE)
	d0 = xu
	kB = kA - xu*bE
jg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d0) <= 4294967295)&base.B2i32(uint64(d0*xr) <= uint64(kB<<32|xp)) == 0 {
		goto jh
	}
	kC = d0
ji:
	xx = 32
	yp = int64(uint64(kA<<(uint(xx)%64)|xp-kC*fI) >> (uint(bD) % 64))
	yq = kC + kz<<(uint(xx)%64)
	goto Q
jb:
	xk = kw
	goto jc
je:
	xs = dZ - 1
	xt = ky + bE
	if uint64(xt) < 4294967296 {
		ky = xt
		dZ = xs
		goto jd
	}
	kz = xs
	goto jf
jh:
	xv = d0 - 1
	xw = kB + bE
	if uint64(xw) < 4294967296 {
		d0 = xv
		kB = xw
		goto jg
	}
	kC = xv
	goto ji
iT:
	kD = -1
	aN = xf
	aO = kD
	aP = kD
	aQ = kD
	goto b
iU:
	fJ = d1
	goto iV
iX:
	xF = d2 - 1
	xG = kE + p
	if uint64(xG) < 4294967296 {
		kE = xG
		d2 = xF
		goto iW
	}
	kF = xF
	goto iY
i0:
	xI = d3 - 1
	xJ = p + kH
	if uint64(xJ) < 4294967296 {
		d3 = xI
		kH = xJ
		goto iZ
	}
	kI = xI
	goto i1
i2:
	xN = -1
	aN = 0
	aO = xN
	aP = xN
	aQ = xL
	goto b
i3:
	xP = 0
	goto i4
i6:
	xU = d4 - 1
	xV = kK + p
	if uint64(xV) < 4294967296 {
		kK = xV
		d4 = xU
		goto i5
	}
	kL = xU
	goto i7
i9:
	xX = d5 - 1
	xY = p + kN
	if uint64(xY) < 4294967296 {
		d5 = xX
		kN = xY
		goto i8
	}
	kO = xX
	goto ja
ap:
	zk = *(*int64)(unsafe.Add(b, uint32(c)))
	fL = I<<(uint(bG)%64) | int64(uint64(int64(uint64(zk)>>1))>>(uint(bG^-1)%64))
	goto aq
ar:
	kR = 0
	x1 = kQ<<63 | int64(uint64(kP)>>1)
	d6 = base.I64_clz(fL)
	if d6 == kR {
		goto jj
	}
	x2 = int64(uint64(x1) >> (uint(kR-d6) % 64))
jk:
	kS = x2 | x0<<(uint(d6)%64)
	kT = fL << (uint(d6) % 64)
	x3 = 32
	bH = int64(uint64(kT) >> (uint(x3) % 64))
	x4 = base.I64_div_u_s(kS, bH)
	x5 = x1 << (uint(d6) % 64)
	x6 = 4294967295
	x7 = int64(uint64(x5) >> (uint(x3) % 64))
	x8 = kT & x6
	kU = kS - x4*bH
	d7 = x4
jl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d7) <= 4294967295)&base.B2i32(uint64(d7*x8) <= uint64(kU<<32|x7)) == 0 {
		goto jm
	}
	kV = d7
jn:
	yb = kS<<32 | x7 - kV*kT
	yc = base.I64_div_u_s(yb, bH)
	d8 = yc
	kW = yb - yc*bH
jo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(d8) <= 4294967295)&base.B2i32(uint64(d8*x8) <= uint64(kW<<32|x5&x6)) == 0 {
		goto jp
	}
	yf = d8
jq:
	kX = yf + kV<<32
	goto as
jj:
	x2 = kR
	goto jk
jm:
	x9 = d7 - 1
	ya = kU + bH
	if uint64(ya) < 4294967296 {
		kU = ya
		d7 = x9
		goto jl
	}
	kV = x9
	goto jn
jp:
	yd = d8 - 1
	ye = kW + bH
	if uint64(ye) < 4294967296 {
		d8 = yd
		kW = ye
		goto jo
	}
	yf = yd
	goto jq
at:
	yg = fM
	goto au
n:
	if uint64(d9) < uint64(bI) {
		goto jr
	}
	yo = 0
js:
	aN = yo - I + fN
	aO = d9 - bI
	aP = aM + 1
	aQ = fM
	goto b
av:
	if uint64(I) <= uint64(fN) {
		goto n
	}
	aN = fN
	aO = d9
	aP = aM
	aQ = fM
	goto b
jr:
	yo = -1
	goto js
m:
	yz = J + 1
	d = yz
	e = ak + base.I64_extend_i32_u(base.B2i32(yz == 0))
	goto a
aa:
	if uint64(cQ) <= uint64(yy) {
		goto m
	}
	d = J
	e = ak
	goto a
}
func Fn9204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cF, b, cG, cH, cI, X, cJ, ap, cK, s, cL, o, aq, cM, p, ar int32
	var cN, Y, cO, cP, Z, aa, as, ab, t, at, au, cQ, cR, av, aw, ac int32
	var cS, ax, cT, cU, cV, u, v, cW, w, x, ad, ay, cX, y, z, ae int32
	var az, cY, cZ, aA, c0, aB, c1, aC, aD, af, aE, aF, aG, d, aH, c2 int32
	var aI, aJ, aK, aL, aM, c3, A, e, c4, aN, aO, aP, c5, c6, aQ, c7 int32
	var aR, c8, aS, c9, aT, aU, da, db, dc, dd, de, B, df, C, D, aV int32
	var aW, E, dg, aX, aY, ag, ah, aZ, a0, a1, f, a2, dh, a3, a4, a5 int32
	var a6, a7, di, F, g, dj, a8, a9, ba, dk, dl, bb, dm, bc, dn, bd int32
	var do, be, bf, dp, dq, dr, bg, ds, dt, G, du, H, I, bh, bi, J int32
	var bj, bk, ai, aj, bl, q, bm, dv, bn, bo, bp, bq, br, dw, K, h int32
	var dx, bs, bt, bu, dy, dz, bv, dA, bw, dB, bx, dC, by, bz, ak, bA int32
	var bB, bC, i, bD, dD, bE, bF, bG, bH, bI, dE, L, j, dF, bJ, bK int32
	var bL, dG, dH, bM, dI, bN, dJ, bO, dK, bP, bQ, dL, dM, dN, N, dO int32
	var O, P, bR, bS, Q, dP, bT, bU, al, am, bV, bW, bX, k, bY, dQ int32
	var bZ, b0, b1, b2, b3, dR, R, l, dS, b4, b5, b6, dT, dU, b7, dV int32
	var b8, dW, b9, dX, ca, cb, dY, dZ, d0, cc, d1, d2, d3, d4, S, d5 int32
	var T, U, cd, ce, V, cf, cg, an, ao, ch, r, ci, d6, cj, ck, cl int32
	var cm, cn, d7, W, n, d8, co, cp, cq, d9, ea, cr, eb, cs, ec, ct int32
	var ed, cu, cv, ee, ef, eg, eh, cw, ei, cx, ej, cy, ek, el, cz, em int32
	var cA, en, cB, eo, ep, cC, eq, cD, er, cE int32
	_, _, _, _, _, _, _, _, _, _, _ = cO, cQ, cV, c5, de, dk, dy, dG, dT, d4, d9
	cF = m.G0
	b = cF - 304
	m.G0 = b
	cG = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cG {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if cH == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	if cI == 0 {
		goto c
	}
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+244)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25837860
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+1388))
	m.StepsLeft = c - 1
	Fn8545(m, b+236, cJ, X, X, l7)
	a = m.M
	c = m.StepsLeft
	ap = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ap < cK {
		goto z
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+244)))
	if s&17 != 0 {
		o = ap
		goto j
	}
	if s&2 != 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	o = cL
j:
	aq = b + 164
	cM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if s < 0 {
		goto B
	}
	p = s >> 5
C:
	ar = b + 228
	cN = m.G0
	Y = cN - 16
	m.G0 = Y
	base.MemoryFill(m, ar, int32(255), int32(8))
	if p == 0 {
		goto D
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = c - 1
	Z = Fn8753(m, aq, p+(cP^-1))
	a = m.M
	c = m.StepsLeft
	if p < 2 {
		goto k
	}
	aa = 1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = 1
	ab = aa + as
	t = int32(*(*uint16)(unsafe.Add(a, uint32(o+aa<<(uint(as)%32)))))
	if 257 <= uint32(t) {
		goto F
	}
	if t < 2 {
		goto G
	}
H:
	ac = ab
I:
	if ac < p {
		aa = ac
		goto E
	}
k:
	m.G0 = Y + 16
	cS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 25837860
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+120))
	m.StepsLeft = c - 1
	cV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, ax, b+100)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	v = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if u < v {
		goto J
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	if y < 0 {
		goto K
	}
	z = y >> 5
L:
	ae = z >> 31 & z
	if y&17 == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	aH = ae<<1 + b + 170
O:
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(c2)
	aI = 0
	aK = aI
	aL = aH
	aM = aI
P:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if A < 0 {
		goto Q
	}
	e = A >> 5
R:
	if e != 0 {
		goto S
	}
	aQ = A
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if aQ&4 == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = c7 - 4
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aT = c9 - 4
	if aT == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
d:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	db = *(*int32)(unsafe.Add(a, uint32(aU)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+128))
	m.StepsLeft = c - 1
	m.T0[dc].(func(*base.Module, int32, int32))(m, aU, da)
	a = m.M
	c = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	de = Fn10473(m, dd, l1, l4, l6, l7)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+232))
	df = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	if C < 0 {
		goto U
	}
	D = C >> 5
V:
	if B < D {
		goto W
	}
	aV = D
X:
	aW = 0
	if aW <= B {
		goto Y
	}
	E = aW
Z:
	if C&17 == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	a2 = E<<1 + b + 170
ac:
	dh = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dh)
	a3 = 0
	a5 = a3
	a6 = a2
	a7 = a3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if F < 0 {
		goto ae
	}
	g = F >> 5
af:
	if g != 0 {
		goto ag
	}
	bb = F
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if bb&4 == 0 {
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bc = dm - 4
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dn - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	be = do - 4
	if be == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, be)
	a = m.M
	c = m.StepsLeft
e:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	dq = *(*int32)(unsafe.Add(a, uint32(bf)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+128))
	m.StepsLeft = c - 1
	m.T0[dr].(func(*base.Module, int32, int32))(m, bf, dp)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ds = *(*int32)(unsafe.Add(a, uint32(bg)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+100))
	m.StepsLeft = c - 1
	m.T0[dt].(func(*base.Module, int32, int32, int32))(m, bg, 256, b+96)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9205(m, l0, l1, l2, l4, l5, l6, l7)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(b)+228))
	du = *(*int32)(unsafe.Add(a, uint32(b)+172))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	if H < 0 {
		goto ai
	}
	I = H >> 5
aj:
	if G < I {
		goto ak
	}
	bh = I
al:
	bi = 0
	if bi <= G {
		goto am
	}
	J = bi
an:
	if H&17 == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bm = J<<1 + b + 170
aq:
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dv)
	bn = 0
	bp = bn
	bq = bm
	br = bn
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	dw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if K < 0 {
		goto as
	}
	h = K >> 5
at:
	if h != 0 {
		goto au
	}
	bv = K
av:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if bv&4 == 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = dA - 4
	dB = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = dB - 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	if bx != 0 {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	by = dC - 4
	if by == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, by)
	a = m.M
	c = m.StepsLeft
b:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ee = *(*int32)(unsafe.Add(a, uint32(cv)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+128))
	m.StepsLeft = c - 1
	m.T0[ef].(func(*base.Module, int32, int32))(m, cv, b+100)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 25837860
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if eg&4 == 0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cw = eh - 4
	ei = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = ei - 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if cx != 0 {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cy = ej - 4
	if cy == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, cy)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 25837860
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if ek&4 == 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cz = el - 4
	em = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = em - 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA != 0 {
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cB = en - 4
	if cB == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, cB)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25837860
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	if eo&4 == 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cC = ep - 4
	eq = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = eq - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cE = er - 4
	if cE == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, cE)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 304
	m.StepsLeft = c
	return l4
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	dE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if L < 0 {
		goto aw
	}
	j = L >> 5
ax:
	if j != 0 {
		goto ay
	}
	bM = L
az:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if bM&4 == 0 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bN = dI - 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bP = dK - 4
	if bP == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, bP)
	a = m.M
	c = m.StepsLeft
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	dM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+128))
	m.StepsLeft = c - 1
	m.T0[dN].(func(*base.Module, int32, int32))(m, bQ, dL)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9205(m, l0, l1, l2, l4, l5, l6, l7)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	if O < 0 {
		goto aA
	}
	P = O >> 5
aB:
	if N < P {
		goto aC
	}
	bR = P
aD:
	bS = 0
	if bS <= N {
		goto aE
	}
	Q = bS
aF:
	if O&17 == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bY = Q<<1 + b + 170
aI:
	dQ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dQ)
	bZ = 0
	b1 = bY
	b2 = bZ
	b3 = bZ
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if R < 0 {
		goto aK
	}
	l = R >> 5
aL:
	if l != 0 {
		goto aM
	}
	b7 = R
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if b7&4 == 0 {
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b8 = dV - 4
	dW = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = dW - 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b9 != 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ca = dX - 4
	if ca == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, ca)
	a = m.M
	c = m.StepsLeft
i:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	dZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+128))
	m.StepsLeft = c - 1
	m.T0[d0].(func(*base.Module, int32, int32))(m, cb, dY)
	a = m.M
	c = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+100))
	m.StepsLeft = c - 1
	m.T0[d2].(func(*base.Module, int32, int32, int32))(m, cc, 256, b+96)
	a = m.M
	c = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	d4 = Fn10473(m, d3, l1, l4, l6, l7)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	if T < 0 {
		goto aO
	}
	U = T >> 5
aP:
	if S < U {
		goto aQ
	}
	cd = U
aR:
	ce = 0
	if ce <= S {
		goto aS
	}
	V = ce
aT:
	if T&17 == 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ci = V<<1 + b + 170
aW:
	d6 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(d6)
	cj = 0
	cl = cj
	cm = ci
	cn = cj
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if W < 0 {
		goto aY
	}
	n = W >> 5
aZ:
	if n != 0 {
		goto a0
	}
	cr = W
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if cr&4 == 0 {
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cs = eb - 4
	ec = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = ec - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cu = ed - 4
	if cu == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, cu)
	a = m.M
	c = m.StepsLeft
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bF)
	bG = i
	bH = ak
	bI = ak
	goto l
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	bF = 65512
	goto m
n:
	dD = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dD)
	bE = 0
	bG = bE
	bH = bD
	bI = bE
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ak = bz + ad<<1
	bA = x - ad
	if u < bA {
		goto a3
	}
	bB = bA
a4:
	bC = 0
	if bC <= u {
		goto a5
	}
	i = bC
a6:
	if i < 0 {
		bD = ak
		goto n
	}
	if 1023 < uint32(i) {
		goto a2
	}
	bF = i<<5 | 8
	goto m
p:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(aJ)
	aK = d
	aL = af
	aM = af
	goto P
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	aJ = 65512
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	af = aD + ae<<1
	aE = z - ae
	if v < aE {
		goto a8
	}
	aF = aE
a9:
	aG = 0
	if aG <= v {
		goto ba
	}
	d = aG
bb:
	if d < 0 {
		aH = af
		goto O
	}
	if 1023 < uint32(d) {
		goto a7
	}
	aJ = d<<5 | 8
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25837860
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	if cY&4 == 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aA = cZ - 4
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aC = c1 - 4
	if aC == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aC)
	a = m.M
	c = m.StepsLeft
	goto a
c:
	m.StepsLeft = c - 1
	Fn9205(m, l0, l1, l2, l4, l5, l6, l7)
	a = m.M
	c = m.StepsLeft
	goto a
A:
	o = b + 246
	goto j
B:
	p = cM
	goto C
D:
	m.StepsLeft = c - 1
	cO = Fn8753(m, aq, -1)
	a = m.M
	c = m.StepsLeft
	goto k
F:
	at = o + ab<<1
	au = t - 256
	m.StepsLeft = c - 1
	cQ = Fn8749(m, Z, at, 0, au)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = at
	ac = au + ab
	goto I
G:
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if av < 0 {
		goto bc
	}
	aw = av >> 5
bd:
	*(*int32)(unsafe.Add(a, uint32(ar+t<<2))) = aw
	goto H
bc:
	aw = cR
	goto bd
J:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	if w < 0 {
		goto be
	}
	x = w >> 5
bf:
	ad = x >> 31 & x
	if w&17 == 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bD = ad<<1 + b + 170
	goto n
be:
	x = cW
	goto bf
bg:
	if w&2 != 0 {
		goto bi
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ay != 0 {
		bz = ay
		goto o
	}
	goto bh
bi:
	bz = b + 170
	goto o
K:
	z = cX
	goto L
M:
	if y&2 != 0 {
		goto bj
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if az != 0 {
		aD = az
		goto q
	}
	goto N
bj:
	aD = b + 170
	goto q
a8:
	aF = v
	goto a9
ba:
	d = aF
	goto bb
Q:
	e = c3
	goto R
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A&2 != 0 {
		goto bk
	}
	aN = c4
bl:
	aO = 0
	if aO < e {
		goto bm
	}
	aP = aO
bn:
	m.StepsLeft = c - 1
	c5 = Fn8749(m, l4, aN, e>>31&e, aP)
	a = m.M
	c = m.StepsLeft
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aQ = c6
	goto T
bk:
	aN = b + 38
	goto bl
bm:
	aP = e
	goto bn
U:
	D = df
	goto V
W:
	aV = B
	goto X
Y:
	E = aV
	goto Z
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(a4)
	a5 = f
	a6 = ag
	a7 = ag
	goto ad
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	a4 = 65512
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ag = aY + E<<1
	ah = dg - B
	aZ = D - E
	if ah < aZ {
		goto bp
	}
	a0 = aZ
bq:
	a1 = 0
	if a1 <= ah {
		goto br
	}
	f = a1
bs:
	if f < 0 {
		a2 = ag
		goto ac
	}
	if 1023 < uint32(f) {
		goto bo
	}
	a4 = f<<5 | 8
	goto r
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if C&2 != 0 {
		goto bt
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aX != 0 {
		aY = aX
		goto s
	}
	goto ab
bt:
	aY = b + 170
	goto s
bp:
	a0 = ah
	goto bq
br:
	f = a0
	goto bs
ae:
	g = di
	goto af
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F&2 != 0 {
		goto bu
	}
	a8 = dj
bv:
	a9 = 0
	if a9 < g {
		goto bw
	}
	ba = a9
bx:
	m.StepsLeft = c - 1
	dk = Fn8749(m, l4, a8, g>>31&g, ba)
	a = m.M
	c = m.StepsLeft
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	bb = dl
	goto ah
bu:
	a8 = b + 38
	goto bv
bw:
	ba = g
	goto bx
ai:
	I = du
	goto aj
ak:
	bh = G
	goto al
am:
	J = bh
	goto an
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bo)
	bp = q
	bq = ai
	br = ai
	goto ar
by:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	bo = 65512
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ai = bk + J<<1
	aj = I - J
	if aj < 0 {
		bm = ai
		goto aq
	}
	bl = G ^ 2147483647
	if bl < aj {
		goto bz
	}
	q = aj
bA:
	if 1023 < uint32(q) {
		goto by
	}
	bo = q<<5 | 8
	goto t
ao:
	if H&2 != 0 {
		goto bB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj != 0 {
		bk = bj
		goto u
	}
	goto ap
bB:
	bk = b + 170
	goto u
bz:
	q = bl
	goto bA
as:
	h = dw
	goto at
au:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if K&2 != 0 {
		goto bC
	}
	bs = dx
bD:
	bt = 0
	if bt < h {
		goto bE
	}
	bu = bt
bF:
	m.StepsLeft = c - 1
	dy = Fn8749(m, l4, bs, h>>31&h, bu)
	a = m.M
	c = m.StepsLeft
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	bv = dz
	goto av
bC:
	bs = b + 38
	goto bD
bE:
	bu = h
	goto bF
a3:
	bB = u
	goto a4
a5:
	i = bB
	goto a6
aw:
	j = dE
	goto ax
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L&2 != 0 {
		goto bG
	}
	bJ = dF
bH:
	bK = 0
	if bK < j {
		goto bI
	}
	bL = bK
bJ:
	m.StepsLeft = c - 1
	dG = Fn8749(m, l4, bJ, j>>31&j, bL)
	a = m.M
	c = m.StepsLeft
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	bM = dH
	goto az
bG:
	bJ = b + 38
	goto bH
bI:
	bL = j
	goto bJ
aA:
	P = dO
	goto aB
aC:
	bR = N
	goto aD
aE:
	Q = bR
	goto aF
v:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(b0)
	b1 = al
	b2 = k
	b3 = al
	goto aJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	b0 = 65512
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	al = bU + Q<<1
	am = dP - N
	bV = P - Q
	if am < bV {
		goto bL
	}
	bW = bV
bM:
	bX = 0
	if bX <= am {
		goto bN
	}
	k = bX
bO:
	if k < 0 {
		bY = al
		goto aI
	}
	if 1023 < uint32(k) {
		goto bK
	}
	b0 = k<<5 | 8
	goto v
aG:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if O&2 != 0 {
		goto bP
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT != 0 {
		bU = bT
		goto w
	}
	goto aH
bP:
	bU = b + 170
	goto w
bL:
	bW = am
	goto bM
bN:
	k = bW
	goto bO
aK:
	l = dR
	goto aL
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if R&2 != 0 {
		goto bQ
	}
	b4 = dS
bR:
	b5 = 0
	if b5 < l {
		goto bS
	}
	b6 = b5
bT:
	m.StepsLeft = c - 1
	dT = Fn8749(m, l4, b4, l>>31&l, b6)
	a = m.M
	c = m.StepsLeft
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	b7 = dU
	goto aN
bQ:
	b4 = b + 38
	goto bR
bS:
	b6 = l
	goto bT
aO:
	U = d5
	goto aP
aQ:
	cd = S
	goto aR
aS:
	V = cd
	goto aT
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(ck)
	cl = r
	cm = an
	cn = an
	goto aX
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	ck = 65512
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	an = cg + V<<1
	ao = U - V
	if ao < 0 {
		ci = an
		goto aW
	}
	ch = S ^ 2147483647
	if ch < ao {
		goto bV
	}
	r = ao
bW:
	if 1023 < uint32(r) {
		goto bU
	}
	ck = r<<5 | 8
	goto x
aU:
	if T&2 != 0 {
		goto bX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cf != 0 {
		cg = cf
		goto y
	}
	goto aV
bX:
	cg = b + 170
	goto y
bV:
	r = ch
	goto bW
aY:
	n = d7
	goto aZ
a0:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if W&2 != 0 {
		goto bY
	}
	co = d8
bZ:
	cp = 0
	if cp < n {
		goto b0
	}
	cq = cp
b1:
	m.StepsLeft = c - 1
	d9 = Fn8749(m, l4, co, n>>31&n, cq)
	a = m.M
	c = m.StepsLeft
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	cr = ea
	goto a1
bY:
	co = b + 38
	goto bZ
b0:
	cq = n
	goto b1
}
func Fn9311(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, bo, l, bp, n, bq, o, br, bs, p, bt, q, bu, r, bv, bw int32
	var s, bx, t, by, u, bz, bA, v, bB, w, bC, x, bD, bE, y, bF int32
	var z, bG, A, bH, bI, B, bJ, C, bK, D, bL, c, f, E, g, F int32
	var bM, d, h, G, i, H, bN, e, j, I, k, J, bO, bP, K, bQ int32
	var L, bR, N, bS, bT, O, bU, P, bV, Q, bW, bX, R, bY, S, bZ int32
	var T, b0, b1, U, b2, V, b3, W, b4, b5, X, b6, Y, b7, Z, b8 int32
	var b9, aa, ca, ab, cb, ac, cc, cd, ad, ce, ae, cf, af, cg, ch, ag int32
	var ci, ah, cj, ai, ck, cl, aj, cm, ak, cn, al, co, cp, am, cq, an int32
	var cr, ao, cs, ct, ap, cu, aq, cv, ar, cw, cx, as, cy, at, cz, au int32
	var cA, cB, av, cC, aw, cD, ax, cE, cF, ay, cG, az, cH, aA, cI, cJ int32
	var aB, cK, aC, cL, aD, cM, cN, aE, cO, aF, cP, aG, cQ, cR, aH, cS int32
	var aI, cT, aJ, cU, cV, aK, cW, aL, cX, aM, cY, cZ, aN, c0, aO, c1 int32
	var aP, c2, c3, aQ, c4, aR, c5, aS, c6, c7, aT, c8, aU, c9, aV, da int32
	var db, aW, dc, aX, dd, aY, de, df, aZ, dg, a0, dh, a1, di, dj, a2 int32
	var dk, a3, dl, a4, dm, dn, a5, do, a6, dp, a7, dq, dr, a8, ds, a9 int32
	var dt, ba, du, dv, bb, dw, bc, dx, bd, dy, dz, be, dA, bf, dB, bg int32
	var dC, dD, bh, dE, bi, dF, bj, dG, dH, bk, dI, bl, dJ, bm int32
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25871480
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2364)))
	if bn&4 == 0 {
	} else {
		bo = *(*int32)(unsafe.Add(a, uint32(l0)+2376))
		l = bo - 4
		bp = *(*int32)(unsafe.Add(a, uint32(l)))
		n = bp - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			bq = *(*int32)(unsafe.Add(a, uint32(l0)+2376))
			o = bq - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = 25837860
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2300)))
	if br&4 == 0 {
	} else {
		bs = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
		p = bs - 4
		bt = *(*int32)(unsafe.Add(a, uint32(p)))
		q = bt - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			bu = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
			r = bu - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = 25837860
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2236)))
	if bv&4 == 0 {
	} else {
		bw = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
		s = bw - 4
		bx = *(*int32)(unsafe.Add(a, uint32(s)))
		t = bx - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			by = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
			u = by - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = 25837860
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2172)))
	if bz&4 == 0 {
	} else {
		bA = *(*int32)(unsafe.Add(a, uint32(l0)+2184))
		v = bA - 4
		bB = *(*int32)(unsafe.Add(a, uint32(v)))
		w = bB - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			bC = *(*int32)(unsafe.Add(a, uint32(l0)+2184))
			x = bC - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = 25837860
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2108)))
	if bD&4 == 0 {
	} else {
		bE = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
		y = bE - 4
		bF = *(*int32)(unsafe.Add(a, uint32(y)))
		z = bF - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			bG = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
			A = bG - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = 25837860
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2044)))
	if bH&4 == 0 {
	} else {
		bI = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
		B = bI - 4
		bJ = *(*int32)(unsafe.Add(a, uint32(B)))
		C = bJ - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			bK = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
			D = bK - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2000)) = 25543456
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2004)))
	if bL != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			E = 0
			if base.B2i32(f == E)|base.B2i32(f == 25542640) == E {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			F = 0
			if base.B2i32(g == F)|base.B2i32(g == 25542640) == F {
				m.StepsLeft = b - 1
				Fn1062(m, g)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if c == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, c)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1964)) = 25543456
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1968)))
	if bM != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			G = 0
			if base.B2i32(h == G)|base.B2i32(h == 25542640) == G {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			H = 0
			if base.B2i32(i == H)|base.B2i32(i == 25542640) == H {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if d == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, d)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1928)) = 25543456
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1932)))
	if bN != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+1956))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			I = 0
			if base.B2i32(j == I)|base.B2i32(j == 25542640) == I {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			J = 0
			if base.B2i32(k == J)|base.B2i32(k == 25542640) == J {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = 25837860
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1864)))
	if bO&4 == 0 {
	} else {
		bP = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
		K = bP - 4
		bQ = *(*int32)(unsafe.Add(a, uint32(K)))
		L = bQ - 1
		*(*int32)(unsafe.Add(a, uint32(K))) = L
		if L != 0 {
		} else {
			bR = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
			N = bR - 4
			if N == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = 25837860
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1800)))
	if bS&4 == 0 {
	} else {
		bT = *(*int32)(unsafe.Add(a, uint32(l0)+1812))
		O = bT - 4
		bU = *(*int32)(unsafe.Add(a, uint32(O)))
		P = bU - 1
		*(*int32)(unsafe.Add(a, uint32(O))) = P
		if P != 0 {
		} else {
			bV = *(*int32)(unsafe.Add(a, uint32(l0)+1812))
			Q = bV - 4
			if Q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = 25837860
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1736)))
	if bW&4 == 0 {
	} else {
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+1748))
		R = bX - 4
		bY = *(*int32)(unsafe.Add(a, uint32(R)))
		S = bY - 1
		*(*int32)(unsafe.Add(a, uint32(R))) = S
		if S != 0 {
		} else {
			bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1748))
			T = bZ - 4
			if T == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, T)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = 25837860
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1672)))
	if b0&4 == 0 {
	} else {
		b1 = *(*int32)(unsafe.Add(a, uint32(l0)+1684))
		U = b1 - 4
		b2 = *(*int32)(unsafe.Add(a, uint32(U)))
		V = b2 - 1
		*(*int32)(unsafe.Add(a, uint32(U))) = V
		if V != 0 {
		} else {
			b3 = *(*int32)(unsafe.Add(a, uint32(l0)+1684))
			W = b3 - 4
			if W == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = 25837860
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1608)))
	if b4&4 == 0 {
	} else {
		b5 = *(*int32)(unsafe.Add(a, uint32(l0)+1620))
		X = b5 - 4
		b6 = *(*int32)(unsafe.Add(a, uint32(X)))
		Y = b6 - 1
		*(*int32)(unsafe.Add(a, uint32(X))) = Y
		if Y != 0 {
		} else {
			b7 = *(*int32)(unsafe.Add(a, uint32(l0)+1620))
			Z = b7 - 4
			if Z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Z)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1544)))
	if b8&4 == 0 {
	} else {
		b9 = *(*int32)(unsafe.Add(a, uint32(l0)+1556))
		aa = b9 - 4
		ca = *(*int32)(unsafe.Add(a, uint32(aa)))
		ab = ca - 1
		*(*int32)(unsafe.Add(a, uint32(aa))) = ab
		if ab != 0 {
		} else {
			cb = *(*int32)(unsafe.Add(a, uint32(l0)+1556))
			ac = cb - 4
			if ac == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ac)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = 25837860
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1480)))
	if cc&4 == 0 {
	} else {
		cd = *(*int32)(unsafe.Add(a, uint32(l0)+1492))
		ad = cd - 4
		ce = *(*int32)(unsafe.Add(a, uint32(ad)))
		ae = ce - 1
		*(*int32)(unsafe.Add(a, uint32(ad))) = ae
		if ae != 0 {
		} else {
			cf = *(*int32)(unsafe.Add(a, uint32(l0)+1492))
			af = cf - 4
			if af == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, af)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = 25837860
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1416)))
	if cg&4 == 0 {
	} else {
		ch = *(*int32)(unsafe.Add(a, uint32(l0)+1428))
		ag = ch - 4
		ci = *(*int32)(unsafe.Add(a, uint32(ag)))
		ah = ci - 1
		*(*int32)(unsafe.Add(a, uint32(ag))) = ah
		if ah != 0 {
		} else {
			cj = *(*int32)(unsafe.Add(a, uint32(l0)+1428))
			ai = cj - 4
			if ai == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ai)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1352)))
	if ck&4 == 0 {
	} else {
		cl = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
		aj = cl - 4
		cm = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = cm - 1
		*(*int32)(unsafe.Add(a, uint32(aj))) = ak
		if ak != 0 {
		} else {
			cn = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
			al = cn - 4
			if al == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, al)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = 25837860
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1288)))
	if co&4 == 0 {
	} else {
		cp = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
		am = cp - 4
		cq = *(*int32)(unsafe.Add(a, uint32(am)))
		an = cq - 1
		*(*int32)(unsafe.Add(a, uint32(am))) = an
		if an != 0 {
		} else {
			cr = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
			ao = cr - 4
			if ao == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ao)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = 25837860
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1224)))
	if cs&4 == 0 {
	} else {
		ct = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
		ap = ct - 4
		cu = *(*int32)(unsafe.Add(a, uint32(ap)))
		aq = cu - 1
		*(*int32)(unsafe.Add(a, uint32(ap))) = aq
		if aq != 0 {
		} else {
			cv = *(*int32)(unsafe.Add(a, uint32(l0)+1236))
			ar = cv - 4
			if ar == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ar)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = 25837860
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1160)))
	if cw&4 == 0 {
	} else {
		cx = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
		as = cx - 4
		cy = *(*int32)(unsafe.Add(a, uint32(as)))
		at = cy - 1
		*(*int32)(unsafe.Add(a, uint32(as))) = at
		if at != 0 {
		} else {
			cz = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
			au = cz - 4
			if au == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, au)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = 25837860
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1096)))
	if cA&4 == 0 {
	} else {
		cB = *(*int32)(unsafe.Add(a, uint32(l0)+1108))
		av = cB - 4
		cC = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = cC - 1
		*(*int32)(unsafe.Add(a, uint32(av))) = aw
		if aw != 0 {
		} else {
			cD = *(*int32)(unsafe.Add(a, uint32(l0)+1108))
			ax = cD - 4
			if ax == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ax)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = 25837860
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cE&4 == 0 {
	} else {
		cF = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
		ay = cF - 4
		cG = *(*int32)(unsafe.Add(a, uint32(ay)))
		az = cG - 1
		*(*int32)(unsafe.Add(a, uint32(ay))) = az
		if az != 0 {
		} else {
			cH = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
			aA = cH - 4
			if aA == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aA)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = 25837860
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+968)))
	if cI&4 == 0 {
	} else {
		cJ = *(*int32)(unsafe.Add(a, uint32(l0)+980))
		aB = cJ - 4
		cK = *(*int32)(unsafe.Add(a, uint32(aB)))
		aC = cK - 1
		*(*int32)(unsafe.Add(a, uint32(aB))) = aC
		if aC != 0 {
		} else {
			cL = *(*int32)(unsafe.Add(a, uint32(l0)+980))
			aD = cL - 4
			if aD == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aD)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = 25837860
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+904)))
	if cM&4 == 0 {
	} else {
		cN = *(*int32)(unsafe.Add(a, uint32(l0)+916))
		aE = cN - 4
		cO = *(*int32)(unsafe.Add(a, uint32(aE)))
		aF = cO - 1
		*(*int32)(unsafe.Add(a, uint32(aE))) = aF
		if aF != 0 {
		} else {
			cP = *(*int32)(unsafe.Add(a, uint32(l0)+916))
			aG = cP - 4
			if aG == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aG)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = 25837860
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+840)))
	if cQ&4 == 0 {
	} else {
		cR = *(*int32)(unsafe.Add(a, uint32(l0)+852))
		aH = cR - 4
		cS = *(*int32)(unsafe.Add(a, uint32(aH)))
		aI = cS - 1
		*(*int32)(unsafe.Add(a, uint32(aH))) = aI
		if aI != 0 {
		} else {
			cT = *(*int32)(unsafe.Add(a, uint32(l0)+852))
			aJ = cT - 4
			if aJ == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aJ)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = 25837860
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	if cU&4 == 0 {
	} else {
		cV = *(*int32)(unsafe.Add(a, uint32(l0)+788))
		aK = cV - 4
		cW = *(*int32)(unsafe.Add(a, uint32(aK)))
		aL = cW - 1
		*(*int32)(unsafe.Add(a, uint32(aK))) = aL
		if aL != 0 {
		} else {
			cX = *(*int32)(unsafe.Add(a, uint32(l0)+788))
			aM = cX - 4
			if aM == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aM)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = 25837860
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+712)))
	if cY&4 == 0 {
	} else {
		cZ = *(*int32)(unsafe.Add(a, uint32(l0)+724))
		aN = cZ - 4
		c0 = *(*int32)(unsafe.Add(a, uint32(aN)))
		aO = c0 - 1
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		if aO != 0 {
		} else {
			c1 = *(*int32)(unsafe.Add(a, uint32(l0)+724))
			aP = c1 - 4
			if aP == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aP)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = 25837860
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+648)))
	if c2&4 == 0 {
	} else {
		c3 = *(*int32)(unsafe.Add(a, uint32(l0)+660))
		aQ = c3 - 4
		c4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aR = c4 - 1
		*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
		if aR != 0 {
		} else {
			c5 = *(*int32)(unsafe.Add(a, uint32(l0)+660))
			aS = c5 - 4
			if aS == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aS)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 25837860
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+584)))
	if c6&4 == 0 {
	} else {
		c7 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
		aT = c7 - 4
		c8 = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = c8 - 1
		*(*int32)(unsafe.Add(a, uint32(aT))) = aU
		if aU != 0 {
		} else {
			c9 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
			aV = c9 - 4
			if aV == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aV)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 25837860
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if da&4 == 0 {
	} else {
		db = *(*int32)(unsafe.Add(a, uint32(l0)+532))
		aW = db - 4
		dc = *(*int32)(unsafe.Add(a, uint32(aW)))
		aX = dc - 1
		*(*int32)(unsafe.Add(a, uint32(aW))) = aX
		if aX != 0 {
		} else {
			dd = *(*int32)(unsafe.Add(a, uint32(l0)+532))
			aY = dd - 4
			if aY == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aY)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 25837860
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	if de&4 == 0 {
	} else {
		df = *(*int32)(unsafe.Add(a, uint32(l0)+468))
		aZ = df - 4
		dg = *(*int32)(unsafe.Add(a, uint32(aZ)))
		a0 = dg - 1
		*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
		if a0 != 0 {
		} else {
			dh = *(*int32)(unsafe.Add(a, uint32(l0)+468))
			a1 = dh - 4
			if a1 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a1)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 25837860
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+392)))
	if di&4 == 0 {
	} else {
		dj = *(*int32)(unsafe.Add(a, uint32(l0)+404))
		a2 = dj - 4
		dk = *(*int32)(unsafe.Add(a, uint32(a2)))
		a3 = dk - 1
		*(*int32)(unsafe.Add(a, uint32(a2))) = a3
		if a3 != 0 {
		} else {
			dl = *(*int32)(unsafe.Add(a, uint32(l0)+404))
			a4 = dl - 4
			if a4 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a4)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 25837860
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if dm&4 == 0 {
	} else {
		dn = *(*int32)(unsafe.Add(a, uint32(l0)+340))
		a5 = dn - 4
		do = *(*int32)(unsafe.Add(a, uint32(a5)))
		a6 = do - 1
		*(*int32)(unsafe.Add(a, uint32(a5))) = a6
		if a6 != 0 {
		} else {
			dp = *(*int32)(unsafe.Add(a, uint32(l0)+340))
			a7 = dp - 4
			if a7 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a7)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 25837860
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if dq&4 == 0 {
	} else {
		dr = *(*int32)(unsafe.Add(a, uint32(l0)+276))
		a8 = dr - 4
		ds = *(*int32)(unsafe.Add(a, uint32(a8)))
		a9 = ds - 1
		*(*int32)(unsafe.Add(a, uint32(a8))) = a9
		if a9 != 0 {
		} else {
			dt = *(*int32)(unsafe.Add(a, uint32(l0)+276))
			ba = dt - 4
			if ba == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ba)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if du&4 == 0 {
	} else {
		dv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		bb = dv - 4
		dw = *(*int32)(unsafe.Add(a, uint32(bb)))
		bc = dw - 1
		*(*int32)(unsafe.Add(a, uint32(bb))) = bc
		if bc != 0 {
		} else {
			dx = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			bd = dx - 4
			if bd == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bd)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 25837860
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dy&4 == 0 {
	} else {
		dz = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		be = dz - 4
		dA = *(*int32)(unsafe.Add(a, uint32(be)))
		bf = dA - 1
		*(*int32)(unsafe.Add(a, uint32(be))) = bf
		if bf != 0 {
		} else {
			dB = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			bg = dB - 4
			if bg == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bg)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 25837860
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dC&4 == 0 {
	} else {
		dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		bh = dD - 4
		dE = *(*int32)(unsafe.Add(a, uint32(bh)))
		bi = dE - 1
		*(*int32)(unsafe.Add(a, uint32(bh))) = bi
		if bi != 0 {
		} else {
			dF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			bj = dF - 4
			if bj == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bj)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dG&4 == 0 {
	} else {
		dH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bk = dH - 4
		dI = *(*int32)(unsafe.Add(a, uint32(bk)))
		bl = dI - 1
		*(*int32)(unsafe.Add(a, uint32(bk))) = bl
		if bl != 0 {
		} else {
			dJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			bm = dJ - 4
			if bm == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bm)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10796(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, fG, c, am, aK, cp, cq, cr, cs, aL, fH, aM, ct, cu, aN, aO int32
	var aP, aQ, aR, fI, i, cv, cw, fJ, fK, cx, cy, fL, aS, aT, an, cz int32
	var aU, aV, fM, fN, cA, aW, fO, cB, cC, cD, fP, Y, cE, cF, fQ, o int32
	var aX, aY, fR, cG, fS, aZ, a0, ao, cH, a1, a2, fT, fU, j, cI, cJ int32
	var fV, fW, cK, cL, fX, a3, a4, ap, cM, a5, a6, fY, cN, cO, fZ, cP int32
	var aq, Z, cQ, f0, p, f1, a7, a8, f2, cR, f3, a9, ba, ar, cS, bb int32
	var bc, f4, f5, k, cT, cU, f6, f7, cV, cW, f8, bd, be, as, cX, bf int32
	var bg, f9, bh, cY, ga, cZ, gb, c0, c1, c2, gc, c3, bi, G, c4, c5 int32
	var c6, c7, gd, c8, bj, H, v, ge, gf, l, d, gg, gh, c9, I, at int32
	var gi, au, bk, aa, da, db, bl, bm, dc, gj, bn, dd, gk, de, J, gl int32
	var K, df, dg, bo, dh, di, gm, gn, dj, gp, av, gq, dk, dl, gr, dm int32
	var gs, dn, gt, gu, gv, do, bp, gw, dp, gx, ab, dq, bq, ac, dr, br int32
	var ds, aw, dt, du, ad, dv, bs, bt, bu, dw, bv, dx, dy, ax, dz, dA int32
	var dB, gy, t, bw, dC, dD, dE, bx, dF, dG, gz, by, dH, gA, bz, dI int32
	var gB, dJ, L, dK, r, dL, dM, gC, dN, dO, gD, gE, dP, bA, dQ, dR int32
	var dS, dT, dU, bB, gF, bC, dV, gG, bD, dW, gH, dX, g, gI, gJ, dY int32
	var dZ, d0, gK, gL, d1, gM, gN, gO, gP, bE, gQ, d2, d3, n, e, gR int32
	var gS, d4, N, ay, gT, az, bF, ae, d5, d6, bG, bH, d7, gU, bI, d8 int32
	var gV, d9, O, gW, P, ea, eb, bJ, ec, ed, gX, gY, ee, gZ, aA, g0 int32
	var ef, eg, g1, eh, g2, ei, g3, g4, g5, ej, bK, g6, ek, el, g7, af int32
	var em, bL, ag, en, bM, eo, aB, ep, eq, ah, er, bN, bO, bP, es, bQ int32
	var et, eu, aC, ev, ew, ex, g8, u, bR, ey, ez, eA, bS, eB, eC, g9 int32
	var bT, eD, ha, bU, eE, hb, eF, Q, eG, s, eH, eI, hc, eJ, eK, hd int32
	var he, eL, bV, eM, eN, eO, eP, eQ, bW, hf, bX, eR, hg, bY, eS, hh int32
	var eT, h, hi, hj, eU, eV, eW, hk, hl, eX, hm, hn, ho, hp, bZ, hq int32
	var eY, eZ, e0, aD, e1, b0, hr, b1, R, hs, b2, S, e2, e3, b3, e4 int32
	var e5, ht, hu, e6, hv, f, hw, e7, b4, hx, hy, hz, e8, e9, hA, hB int32
	var b5, b6, fa, hC, b7, hD, hE, fb, hF, fc, hG, fd int32
	var b8, z, hH, hI, fe, ff, fg, hJ, hK, A, aE, hL, hM, hN, hO, hP float64
	var hQ, hR, hS, b9, ca, w, fh, fi, fj, cb, B, fk, ai, q, fl, fm float64
	var fn, hT, hU, hV, hW, C, aF, hX, hY, hZ, h0, fo, h1, h2, h3, h4 float64
	var fp, aj, T, h5, h6, fq, fr, fs, h7, h8, D, aG, h9, ia, ib, ic float64
	var id, ie, ig, ih, cc, cd, ak, ce, x, ft, fu, fv, ii, ij, ik, il float64
	var E, aH, im, in, io, ip, fw, iq, ir, is, it, fx, al, U, iu, iv float64
	var fy, fz, fA, iw, ix, F, aI, iy, iz, iA, iB, iC, iD, iE, iF, cf float64
	var cg, V, fB, fC, y, aJ float64
	var ch, W, ci, iG, iH, cj, ck, cl, fD, iI, iJ, fE, iK, iL, iM, iN int64
	var iO, iP, cm, fF, iQ, iR, iS, iT, iU, cn, co int64
	X = 0
	fG = m.G0
	c = fG - 272
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 5
	aK = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aK
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(am < 7)|base.B2i32(X < cp) == X {
		goto X
	}
	if 0 < cp {
		goto l
	}
	aM = aK
v:
	ct = am<<3 - 8
	if ct != 0 {
		goto Y
	}
Z:
	cu = base.B2i32(1 < am) & base.F64_lt(l2, float64(0))
	if cu != 0 {
		goto aa
	}
	b8 = l2
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < aN {
		goto ac
	}
	B = b8
ad:
	fk = base.F64_abs(B)
	if base.B2i32(l3 == 0)|base.F64_eq(fk, math.Float64frombits(uint64(0x7ff0000000000000)))|base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(fk))) != 0 {
		aJ = B
		goto m
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = W
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = W
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(aW)
	if base.I64_reinterpret_f64(B) < W {
		goto ae
	}
	cB = 4
	ai = B
af:
	if base.F64_ne(ai, ai) != 0 {
		goto ag
	}
	if base.F64_eq(ai, float64(0)) != 0 {
		goto w
	}
	cC = c + 80
	m.StepsLeft = b - 1
	Fn9530(m, cC, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, cC)
	a = m.M
	b = m.StepsLeft
w:
	cD = c + 80
	m.StepsLeft = b - 1
	Fn9841(m, l3, cD, l4)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fP {
		y = B
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn9525(m, cD)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = Y - 1
	if cE == 0 {
		y = q
		goto a
	}
	cF = cE << 2
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(cF+fQ)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+144))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+148))
	if aX|aY != 0 {
		goto ah
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+184)))
	if fT == 1 {
		goto ai
	}
	fo = q
aj:
	h1 = *(*float64)(unsafe.Add(a, uint32(o)+176))
	h2 = *(*float64)(unsafe.Add(a, uint32(o)+160))
	h3 = *(*float64)(unsafe.Add(a, uint32(o)+152))
	h4 = *(*float64)(unsafe.Add(a, uint32(o)+168))
	fp = base.F64_sub(base.F64_mul(base.F64_add(fo, h1), base.F64_div(h2, h3)), h4)
ak:
	aj = fp
c:
	ci = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(aj, float64(1.0000000000000002))))
	if ci <= 0 {
		y = q
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(fU+cF)))
	T = base.F64_convert_i64_u(ci)
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if cJ == cI {
		goto al
	}
	m.StepsLeft = b - 1
	fW = Fn1015(m, cJ, 8408990)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		D = T
		goto x
	}
	if base.F64_lt(T, float64(0)) != 0 {
		goto am
	}
	fq = T
an:
	fr = base.F64_add(fq, float64(0.5))
	if base.F64_gt(fr, float64(17)) != 0 {
		goto ao
	}
	fs = fr
ap:
	cK = base.I32_trunc_sat_f64_s(fs) << 3
	h7 = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[363])))
	h8 = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[364])))
	D = base.F64_mul(base.F64_add(h7, h8), float64(0.5))
x:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if cL != 0 {
		goto aq
	}
	ib = *(*float64)(unsafe.Add(a, uint32(j)+160))
	ic = *(*float64)(unsafe.Add(a, uint32(j)+152))
	ak = base.F64_div(base.F64_mul(D, ib), ic)
d:
	cN = 3
	cO = Y << (uint(cN) % 32)
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	cP = cO + fZ - 16
	iG = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = iG + ci
	ce = base.F64_sub(q, ak)
	if Y < cN {
		y = ce
		goto a
	}
	aq = Y<<2 - 8
	Z = cO
	cQ = Y - 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f0+aq)))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	iH = *(*int64)(unsafe.Add(a, uint32(f1+Z-16)))
	x = base.F64_convert_i64_s(iH)
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+144))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if a7|a8 != 0 {
		goto as
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+184)))
	if f4 == 1 {
		goto at
	}
	fw = x
au:
	iq = *(*float64)(unsafe.Add(a, uint32(p)+176))
	ir = *(*float64)(unsafe.Add(a, uint32(p)+160))
	is = *(*float64)(unsafe.Add(a, uint32(p)+152))
	it = *(*float64)(unsafe.Add(a, uint32(p)+168))
	fx = base.F64_sub(base.F64_mul(base.F64_add(fw, iq), base.F64_div(ir, is)), it)
av:
	al = fx
e:
	cj = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(al, float64(1.0000000000000002))))
	if cj <= 0 {
		y = ce
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f5+aq)))
	U = base.F64_convert_i64_u(cj)
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if cU == cT {
		goto aw
	}
	m.StepsLeft = b - 1
	f7 = Fn1015(m, cU, 8408990)
	a = m.M
	b = m.StepsLeft
	if f7 != 0 {
		F = U
		goto y
	}
	if base.F64_lt(U, float64(0)) != 0 {
		goto ax
	}
	fy = U
ay:
	fz = base.F64_add(fy, float64(0.5))
	if base.F64_gt(fz, float64(17)) != 0 {
		goto az
	}
	fA = fz
aA:
	cV = base.I32_trunc_sat_f64_s(fA) << 3
	iw = *(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[363])))
	ix = *(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[364])))
	F = base.F64_mul(base.F64_add(iw, ix), float64(0.5))
y:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if cW != 0 {
		goto aB
	}
	iA = *(*float64)(unsafe.Add(a, uint32(k)+160))
	iB = *(*float64)(unsafe.Add(a, uint32(k)+152))
	V = base.F64_div(base.F64_mul(F, iA), iB)
f:
	fB = base.F64_add(V, base.F64_copysign(float64(0.49999999999999994), V))
	ck = base.I64_reinterpret_f64(fB)
	bh = base.I32_wrap_i64(int64(uint64(ck)>>52)) & 2047
	if uint32(bh) <= 1074 {
		goto aC
	}
	fC = fB
aD:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+208))
	cZ = ga + Z - 16
	iI = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = iI - base.I64_trunc_sat_f64_s(fC)
	gb = *(*int32)(unsafe.Add(a, uint32(c)+208))
	c0 = gb + Z - 24
	iJ = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = iJ + cj
	c1 = 1
	c2 = cQ - c1
	if c1 < c2 {
		aq = aq - 4
		Z = Z - 8
		cQ = c2
		goto ar
	}
	y = ce
a:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25882208
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if gc != 1 {
		aJ = y
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if c3 == 25542640 {
		aJ = y
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	aJ = y
m:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c + 192
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(G < 5)|base.B2i32(bi < c4) == bi {
		goto aE
	}
	if 0 < c4 {
		goto n
	}
	if G <= 0 {
		goto z
	}
A:
	c8 = 1
	if cu != 0 {
		goto aF
	}
	bj = c8
aG:
	H = c + 36
	v = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < G-c8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25872580
	d3 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(d3)
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fF
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d3
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_mul(aJ, base.F64_convert_i32_s(bj))
	m.StepsLeft = b - 1
	n = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto o
	}
	e = c + 16
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+v<<2)))
	d4 = 8
	N = gS + d4
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ay
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 36
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	az = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if az != 0 {
		goto aJ
	}
	bF = 8637602
aK:
	m.StepsLeft = b - 1
	ae = Fn1018(m, bF)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto aL
	}
aM:
	if az != 0 {
		goto g
	}
aN:
	iQ = *(*int64)(unsafe.Add(a, uint32(N)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = iQ
	gU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if gU <= 0 {
		goto B
	}
	bI = 0
	d8 = ay
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(gV+bI)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O == gW {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	aA = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto aR
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ei + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g3+ei<<2))) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
B:
	m.StepsLeft = b - 1
	Fn9563(m, e, l4)
	a = m.M
	b = m.StepsLeft
	g4 = 255
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(g4)
	g5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25879776
	ej = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ej != 0 {
		goto aS
	}
	bK = 8637602
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bK
	m.StepsLeft = b - 1
	g6 = Fn1018(m, bK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = g6
	iS = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iS
	ek = c + 8
	el = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	af = 0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 5 {
		Q = 6
		goto h
	}
	em = 2
	bL = *(*int32)(unsafe.Add(a, uint32(af<<(uint(em)%32))+uint32(_consts[365])))
	ag = af + 1
	en = *(*int32)(unsafe.Add(a, uint32(ag<<(uint(em)%32))+uint32(_consts[365])))
	if en <= bL {
		Q = ag
		goto h
	}
	bM = en
	eo = bL
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = eo
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = aB + bM
	eq = 2
	ah = base.I32_div_s(ep, eq)
	er = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(eq)%32))+uint32(_consts[366])))
	m.StepsLeft = b - 1
	bN = Fn1018(m, er)
	a = m.M
	b = m.StepsLeft
	if bN <= 0 {
		goto aX
	}
	bO = er
	bP = el
	es = bN
	bQ = g7
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 0 {
		goto C
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	eu = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	if et < eu {
		goto aZ
	}
	if eu < et {
		goto C
	}
	aC = 1
	ev = es - aC
	if ev != 0 {
		bO = bO + aC
		bP = bP - aC
		es = ev
		bQ = bQ + aC
		goto aY
	}
	ew = bN
a0:
	if el <= ew {
		goto a1
	}
aZ:
	ex = ah + 1
	if ex < bM {
		aB = ex
		goto aW
	}
	Q = ag
h:
	if Q != 24 {
		af = Q
		goto aU
	}
	eG = 0
a2:
	if eG == 0 {
		goto a3
	}
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eM = 0
	if base.B2i32(bV == eM)|base.B2i32(bV == 25542640) == eM {
		goto a5
	}
a6:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < eN {
		goto a7
	}
a8:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if hh == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eT == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	h = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(h))) = 25879608
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 2
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cn
	hi = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+40)) = uint16(hi)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cn
	m.StepsLeft = b - 1
	Fn9333(m, h+8, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = n
	hj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hj {
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+32))
	eV = 1
	if n != 0 {
		goto a9
	}
	eW = eV
ba:
	if eW == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
p:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+180))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	eX = 2
	hm = *(*int32)(unsafe.Add(a, uint32(hl+v<<(uint(eX)%32))))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hk+hn<<(uint(eX)%32)))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, c+80)
	a = m.M
	b = m.StepsLeft
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if ho&4 == 0 {
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bZ = hp - 4
	hq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eY = hq - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eY
	if eY != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
b:
	eZ = v + 1
	if eZ != G {
		v = eZ
		goto aH
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e0 <= 0 {
		goto z
	}
	aD = 0
	e1 = e0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b0 {
		goto D
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+180))
	b1 = *(*int32)(unsafe.Add(a, uint32(hr+aD)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == hs {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	f = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879608
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 2
	co = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = co
	hw = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(hw)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = co
	if f == b1 {
		goto E
	}
	e7 = 8
	m.StepsLeft = b - 1
	Fn9333(m, f+e7, b1+e7)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	if b4 != 0 {
		goto be
	}
	e8 = 0
bf:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = e8
E:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9 + 1
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(hA+e9<<2))) = f
	hB = *(*int32)(unsafe.Add(a, uint32(l4)))
	b5 = hB
	b6 = base.B2i32(f == 0)
F:
	fa = 0
	if base.B2i32(b6 == fa)|base.B2i32(fa < b5) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
D:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+180))
	b7 = *(*int32)(unsafe.Add(a, uint32(hC+aD)))
	if b7 != 0 {
		goto bg
	}
bh:
	fb = e1 - 1
	if fb != 0 {
		aD = aD + 4
		e1 = fb
		goto bb
	}
z:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if hF == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if fc == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
n:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+216)))
	if hG == 0 {
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if fd == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = c + 272
	m.StepsLeft = b
	return
X:
	cq = am - 1
	cr = cq << 3
	if cr == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	cs = Fn1061(m, cr)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		aM = aK
		goto v
	}
	aL = cs
bj:
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aL
	aM = aL
	goto v
bi:
	aL = 25542640
	goto bj
Y:
	base.MemoryFill(m, aM, int32(0), ct)
	goto Z
aa:
	b8 = base.F64_neg(l2)
	goto ab
ac:
	aO = 0
	z = b8
	aP = aO
	aQ = aO
	aR = aO
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(fI+aQ)))
	cv = 0
	cw = *(*int32)(unsafe.Add(a, uint32(i)+144))
	if cw == cv {
		goto bl
	}
	m.StepsLeft = b - 1
	fK = Fn1015(m, cw, 8408990)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		A = z
		goto G
	}
	if base.F64_lt(z, float64(0)) != 0 {
		goto bm
	}
	fe = z
bn:
	ff = base.F64_add(fe, float64(0.5))
	if base.F64_gt(ff, float64(17)) != 0 {
		goto bo
	}
	fg = ff
bp:
	cx = base.I32_trunc_sat_f64_s(fg) << 3
	hJ = *(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[363])))
	hK = *(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[364])))
	A = base.F64_mul(base.F64_add(hJ, hK), float64(0.5))
G:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if cy != 0 {
		goto bq
	}
	hN = *(*float64)(unsafe.Add(a, uint32(i)+160))
	hO = *(*float64)(unsafe.Add(a, uint32(i)+152))
	w = base.F64_div(base.F64_mul(A, hN), hO)
i:
	if aP < aN-1 {
		goto br
	}
	cb = w
bs:
	cA = aP + 1
	if aN != cA {
		z = cb
		aP = cA
		aQ = aQ + 4
		aR = aR + 8
		goto bk
	}
	B = cb
	goto ad
q:
	w = ca
	goto i
bt:
	hP = *(*float64)(unsafe.Add(a, uint32(i)+168))
	hQ = *(*float64)(unsafe.Add(a, uint32(i)+152))
	hR = *(*float64)(unsafe.Add(a, uint32(i)+160))
	hS = *(*float64)(unsafe.Add(a, uint32(i)+176))
	b9 = base.F64_sub(base.F64_mul(base.F64_add(z, hP), base.F64_div(hQ, hR)), hS)
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+184)))
	if fM != 1 {
		ca = b9
		goto q
	}
	if base.F64_eq(b9, float64(0)) != 0 {
		goto bu
	}
	ca = base.F64_div(float64(1), b9)
	goto q
bl:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if fJ == 0 {
		goto bt
	}
	hH = *(*float64)(unsafe.Add(a, uint32(i)+152))
	hI = *(*float64)(unsafe.Add(a, uint32(i)+160))
	A = base.F64_div(base.F64_mul(z, hH), hI)
	goto G
bm:
	fe = base.F64_neg(z)
	goto bn
bo:
	fg = float64(17)
	goto bp
bq:
	m.StepsLeft = b - 1
	fL = Fn1015(m, cy, 8408990)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		ca = A
		goto q
	}
	if base.F64_lt(A, float64(0)) != 0 {
		goto bv
	}
	aE = A
bw:
	if base.F64_ge(aE, float64(55.8)) != 0 {
		goto bx
	}
	aS = 18
	aT = cv
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(uint32(aS+aT) >> 1)
	hL = *(*float64)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[363])))
	if base.F64_lt(aE, hL) == 0 {
		goto bz
	}
	aU = an
	aV = aT
bA:
	if aV < aU {
		aS = aU
		aT = aV
		goto by
	}
bB:
	w = base.F64_convert_i32_u(an)
	goto i
bv:
	aE = base.F64_neg(A)
	goto bw
bx:
	w = float64(17)
	goto i
bz:
	cz = an + 1
	hM = *(*float64)(unsafe.Add(a, uint32(cz<<3)+uint32(_consts[363])))
	if base.F64_gt(aE, hM) == 0 {
		goto bB
	}
	aU = aS
	aV = cz
	goto bA
bu:
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	goto i
br:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if uint64(base.I64_reinterpret_f64(w)&9223372036854775807) < 9218868437227405313 {
		goto bC
	}
	ch = 0
bD:
	*(*int64)(unsafe.Add(a, uint32(fN+aR))) = ch
	fh = float64(0)
	fi = base.F64_sub(w, base.F64_convert_i64_s(ch))
	if base.F64_lt(fi, fh) != 0 {
		goto bE
	}
	fj = fi
bF:
	cb = fj
	goto bs
bC:
	ch = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(w, float64(1.0000000000000002))))
	goto bD
bE:
	fj = fh
	goto bF
ae:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(fO)
	cB = 5
	ai = base.F64_neg(B)
	goto af
ag:
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(cB)
	goto w
ah:
	if aY != 0 {
		goto bG
	}
	hV = *(*float64)(unsafe.Add(a, uint32(o)+152))
	hW = *(*float64)(unsafe.Add(a, uint32(o)+160))
	C = base.F64_div(base.F64_mul(q, hV), hW)
H:
	if aX != 0 {
		goto bH
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(o)+160))
	h0 = *(*float64)(unsafe.Add(a, uint32(o)+152))
	aj = base.F64_div(base.F64_mul(C, hZ), h0)
	goto c
bG:
	m.StepsLeft = b - 1
	fR = Fn1015(m, aY, 8408990)
	a = m.M
	b = m.StepsLeft
	if fR != 0 {
		C = q
		goto H
	}
	if base.F64_lt(q, float64(0)) != 0 {
		goto bI
	}
	fl = q
bJ:
	fm = base.F64_add(fl, float64(0.5))
	if base.F64_gt(fm, float64(17)) != 0 {
		goto bK
	}
	fn = fm
bL:
	cG = base.I32_trunc_sat_f64_s(fn) << 3
	hT = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[363])))
	hU = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[364])))
	C = base.F64_mul(base.F64_add(hT, hU), float64(0.5))
	goto H
bI:
	fl = base.F64_neg(q)
	goto bJ
bK:
	fn = float64(17)
	goto bL
bH:
	m.StepsLeft = b - 1
	fS = Fn1015(m, aX, 8408990)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		fp = C
		goto ak
	}
	if base.F64_lt(C, float64(0)) != 0 {
		goto bM
	}
	aF = C
bN:
	if base.F64_ge(aF, float64(55.8)) != 0 {
		goto bO
	}
	aZ = 0
	a0 = 18
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(uint32(aZ+a0) >> 1)
	hX = *(*float64)(unsafe.Add(a, uint32(ao<<3)+uint32(_consts[363])))
	if base.F64_lt(aF, hX) == 0 {
		goto bQ
	}
	a1 = ao
	a2 = aZ
bR:
	if a2 < a1 {
		aZ = a2
		a0 = a1
		goto bP
	}
bS:
	aj = base.F64_convert_i32_u(ao)
	goto c
bM:
	aF = base.F64_neg(C)
	goto bN
bO:
	aj = float64(17)
	goto c
bQ:
	cH = ao + 1
	hY = *(*float64)(unsafe.Add(a, uint32(cH<<3)+uint32(_consts[363])))
	if base.F64_gt(aF, hY) == 0 {
		goto bS
	}
	a1 = a0
	a2 = cH
	goto bR
ai:
	if base.F64_eq(q, float64(0)) == 0 {
		fo = base.F64_div(float64(1), q)
		goto aj
	}
	aj = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
r:
	ak = cd
	goto d
bT:
	id = *(*float64)(unsafe.Add(a, uint32(j)+168))
	ie = *(*float64)(unsafe.Add(a, uint32(j)+152))
	ig = *(*float64)(unsafe.Add(a, uint32(j)+160))
	ih = *(*float64)(unsafe.Add(a, uint32(j)+176))
	cc = base.F64_sub(base.F64_mul(base.F64_add(T, id), base.F64_div(ie, ig)), ih)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+184)))
	if fY != 1 {
		cd = cc
		goto r
	}
	if base.F64_eq(cc, float64(0)) != 0 {
		goto bU
	}
	cd = base.F64_div(float64(1), cc)
	goto r
al:
	fV = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if fV == 0 {
		goto bT
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(j)+152))
	h6 = *(*float64)(unsafe.Add(a, uint32(j)+160))
	D = base.F64_div(base.F64_mul(T, h5), h6)
	goto x
am:
	fq = base.F64_neg(T)
	goto an
ao:
	fs = float64(17)
	goto ap
aq:
	m.StepsLeft = b - 1
	fX = Fn1015(m, cL, 8408990)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		cd = D
		goto r
	}
	if base.F64_lt(D, float64(0)) != 0 {
		goto bV
	}
	aG = D
bW:
	if base.F64_ge(aG, float64(55.8)) != 0 {
		goto bX
	}
	a3 = 18
	a4 = cI
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(uint32(a3+a4) >> 1)
	h9 = *(*float64)(unsafe.Add(a, uint32(ap<<3)+uint32(_consts[363])))
	if base.F64_lt(aG, h9) == 0 {
		goto bZ
	}
	a5 = ap
	a6 = a4
b0:
	if a6 < a5 {
		a3 = a5
		a4 = a6
		goto bY
	}
b1:
	ak = base.F64_convert_i32_u(ap)
	goto d
bV:
	aG = base.F64_neg(D)
	goto bW
bX:
	ak = float64(17)
	goto d
bZ:
	cM = ap + 1
	ia = *(*float64)(unsafe.Add(a, uint32(cM<<3)+uint32(_consts[363])))
	if base.F64_gt(aG, ia) == 0 {
		goto b1
	}
	a5 = a3
	a6 = cM
	goto b0
bU:
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
	goto d
as:
	if a8 != 0 {
		goto b2
	}
	ik = *(*float64)(unsafe.Add(a, uint32(p)+152))
	il = *(*float64)(unsafe.Add(a, uint32(p)+160))
	E = base.F64_div(base.F64_mul(x, ik), il)
I:
	if a7 != 0 {
		goto b3
	}
	io = *(*float64)(unsafe.Add(a, uint32(p)+160))
	ip = *(*float64)(unsafe.Add(a, uint32(p)+152))
	al = base.F64_div(base.F64_mul(E, io), ip)
	goto e
b2:
	m.StepsLeft = b - 1
	f2 = Fn1015(m, a8, 8408990)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		E = x
		goto I
	}
	if base.F64_lt(x, float64(0)) != 0 {
		goto b4
	}
	ft = x
b5:
	fu = base.F64_add(ft, float64(0.5))
	if base.F64_gt(fu, float64(17)) != 0 {
		goto b6
	}
	fv = fu
b7:
	cR = base.I32_trunc_sat_f64_s(fv) << 3
	ii = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[363])))
	ij = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[364])))
	E = base.F64_mul(base.F64_add(ii, ij), float64(0.5))
	goto I
b4:
	ft = base.F64_neg(x)
	goto b5
b6:
	fv = float64(17)
	goto b7
b3:
	m.StepsLeft = b - 1
	f3 = Fn1015(m, a7, 8408990)
	a = m.M
	b = m.StepsLeft
	if f3 != 0 {
		fx = E
		goto av
	}
	if base.F64_lt(E, float64(0)) != 0 {
		goto b8
	}
	aH = E
b9:
	if base.F64_ge(aH, float64(55.8)) != 0 {
		goto ca
	}
	a9 = 0
	ba = 18
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(uint32(a9+ba) >> 1)
	im = *(*float64)(unsafe.Add(a, uint32(ar<<3)+uint32(_consts[363])))
	if base.F64_lt(aH, im) == 0 {
		goto cc
	}
	bb = ar
	bc = a9
cd:
	if bc < bb {
		a9 = bc
		ba = bb
		goto cb
	}
ce:
	al = base.F64_convert_i32_u(ar)
	goto e
b8:
	aH = base.F64_neg(E)
	goto b9
ca:
	al = float64(17)
	goto e
cc:
	cS = ar + 1
	in = *(*float64)(unsafe.Add(a, uint32(cS<<3)+uint32(_consts[363])))
	if base.F64_gt(aH, in) == 0 {
		goto ce
	}
	bb = ba
	bc = cS
	goto cd
at:
	if base.F64_eq(x, float64(0)) == 0 {
		fw = base.F64_div(float64(1), x)
		goto au
	}
	al = math.Float64frombits(uint64(0x7ff0000000000000))
	goto e
s:
	V = cg
	goto f
cf:
	iC = *(*float64)(unsafe.Add(a, uint32(k)+168))
	iD = *(*float64)(unsafe.Add(a, uint32(k)+152))
	iE = *(*float64)(unsafe.Add(a, uint32(k)+160))
	iF = *(*float64)(unsafe.Add(a, uint32(k)+176))
	cf = base.F64_sub(base.F64_mul(base.F64_add(U, iC), base.F64_div(iD, iE)), iF)
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+184)))
	if f9 != 1 {
		cg = cf
		goto s
	}
	if base.F64_eq(cf, float64(0)) != 0 {
		goto cg
	}
	cg = base.F64_div(float64(1), cf)
	goto s
aw:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if f6 == 0 {
		goto cf
	}
	iu = *(*float64)(unsafe.Add(a, uint32(k)+152))
	iv = *(*float64)(unsafe.Add(a, uint32(k)+160))
	F = base.F64_div(base.F64_mul(U, iu), iv)
	goto y
ax:
	fy = base.F64_neg(U)
	goto ay
az:
	fA = float64(17)
	goto aA
aB:
	m.StepsLeft = b - 1
	f8 = Fn1015(m, cW, 8408990)
	a = m.M
	b = m.StepsLeft
	if f8 != 0 {
		cg = F
		goto s
	}
	if base.F64_lt(F, float64(0)) != 0 {
		goto ch
	}
	aI = F
ci:
	if base.F64_ge(aI, float64(55.8)) != 0 {
		goto cj
	}
	bd = 18
	be = cT
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(uint32(bd+be) >> 1)
	iy = *(*float64)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[363])))
	if base.F64_lt(aI, iy) == 0 {
		goto cl
	}
	bf = as
	bg = be
cm:
	if bg < bf {
		bd = bf
		be = bg
		goto ck
	}
cn:
	V = base.F64_convert_i32_u(as)
	goto f
ch:
	aI = base.F64_neg(F)
	goto ci
cj:
	V = float64(17)
	goto f
cl:
	cX = as + 1
	iz = *(*float64)(unsafe.Add(a, uint32(cX<<3)+uint32(_consts[363])))
	if base.F64_gt(aI, iz) == 0 {
		goto cn
	}
	bf = bd
	bg = cX
	goto cm
cg:
	V = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
aC:
	cY = 1023
	if uint32(bh) < uint32(cY) {
		goto co
	}
	cl = int64(-4503599627370496) >> (uint(base.I64_extend_i32_u(bh-cY)) % 64)
cp:
	if (cl^-1)&ck == 0 {
		goto cq
	}
	fD = cl
cr:
	fC = base.F64_reinterpret_i64(fD & ck)
	goto aD
co:
	cl = int64(-9223372036854775807 - 1)
	goto cp
cq:
	fD = -1
	goto cr
aE:
	c5 = G << 2
	if c5 == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	c6 = Fn1061(m, c5)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		goto A
	}
	c7 = c6
ct:
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c7
	goto A
cs:
	c7 = 25542640
	goto ct
aF:
	bj = -1
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25872580
	ge = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(ge)
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fE
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 5
	gf = *(*int32)(unsafe.Add(a, uint32(c)+208))
	iK = *(*int64)(unsafe.Add(a, uint32(gf+v<<3)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = iK * base.I64_extend_i32_s(bj)
	m.StepsLeft = b - 1
	l = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto t
	}
	d = c + 16
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+v<<2)))
	c9 = 8
	I = gh + c9
	at = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = at
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 36
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gi
	au = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if au != 0 {
		goto cu
	}
	bk = 8637602
cv:
	m.StepsLeft = b - 1
	aa = Fn1018(m, bk)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto cw
	}
cx:
	if au != 0 {
		goto j
	}
cy:
	iL = *(*int64)(unsafe.Add(a, uint32(I)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = iL
	gj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if gj <= 0 {
		goto J
	}
	bn = 0
	dd = at
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(I)+8))
	de = *(*int32)(unsafe.Add(a, uint32(gk+bn)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J == gl {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	av = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto cC
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dn + 1
	gt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(gt+dn<<2))) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
J:
	m.StepsLeft = b - 1
	Fn9563(m, d, l4)
	a = m.M
	b = m.StepsLeft
	gu = 255
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(gu)
	gv = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(gv)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 25879776
	do = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if do != 0 {
		goto cD
	}
	bp = 8637602
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bp
	m.StepsLeft = b - 1
	gw = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = gw
	iN = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c))) = iN
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 5 {
		L = 6
		goto k
	}
	dq = 2
	bq = *(*int32)(unsafe.Add(a, uint32(ab<<(uint(dq)%32))+uint32(_consts[365])))
	ac = ab + 1
	dr = *(*int32)(unsafe.Add(a, uint32(ac<<(uint(dq)%32))+uint32(_consts[365])))
	if dr <= bq {
		L = ac
		goto k
	}
	br = dr
	ds = bq
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = ds
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = aw + br
	du = 2
	ad = base.I32_div_s(dt, du)
	dv = *(*int32)(unsafe.Add(a, uint32(ad<<(uint(du)%32))+uint32(_consts[366])))
	m.StepsLeft = b - 1
	bs = Fn1018(m, dv)
	a = m.M
	b = m.StepsLeft
	if bs <= 0 {
		goto cI
	}
	bt = dv
	bu = dp
	dw = bs
	bv = gx
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 0 {
		goto K
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	dy = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if dx < dy {
		goto cK
	}
	if dy < dx {
		goto K
	}
	ax = 1
	dz = dw - ax
	if dz != 0 {
		bt = bt + ax
		bu = bu - ax
		dw = dz
		bv = bv + ax
		goto cJ
	}
	dA = bs
cL:
	if dp <= dA {
		goto cM
	}
cK:
	dB = ad + 1
	if dB < br {
		aw = dB
		goto cH
	}
	L = ac
k:
	if L != 24 {
		ab = L
		goto cF
	}
	dK = 0
cN:
	if dK == 0 {
		goto cO
	}
cP:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dQ = 0
	if base.B2i32(bA == dQ)|base.B2i32(bA == 25542640) == dQ {
		goto cQ
	}
cR:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < dR {
		goto cS
	}
cT:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if gH == 0 {
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dX == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	g = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(g))) = 25879608
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 2
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cm
	gI = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(gI)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cm
	m.StepsLeft = b - 1
	Fn9333(m, g+8, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = l
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gJ {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dZ = 1
	if l != 0 {
		goto cU
	}
	d0 = dZ
cV:
	if d0 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
u:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+180))
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	d1 = 2
	gM = *(*int32)(unsafe.Add(a, uint32(gL+v<<(uint(d1)%32))))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gK+gN<<(uint(d1)%32)))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, c+80)
	a = m.M
	b = m.StepsLeft
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if gO&4 == 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bE = gP - 4
	gQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	d2 = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d2
	if d2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto b
L:
	if aa != 0 {
		goto cW
	}
cX:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+bm))) = uint8(dc)
	if au == dc {
		goto j
	}
	goto cy
cu:
	bk = au
	goto cv
cw:
	da = aa + 1
	if da == 0 {
		goto cY
	}
	m.StepsLeft = b - 1
	bl = Fn1061(m, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bl
	if bl != 0 {
		bm = bl
		goto L
	}
	goto cx
cY:
	db = 25542640
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = db
	bm = db
	goto L
cW:
	base.MemoryCopy(m, bm, bk, aa)
	goto cX
cA:
	if J == 8 {
		goto cZ
	}
	K = J << 1
c0:
	if K <= 0 {
		goto j
	}
	df = K << 2
	if df == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	dg = Fn1061(m, df)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		goto j
	}
	bo = dg
c2:
	if J <= 0 {
		goto M
	}
	if uint32(J) < uint32(K) {
		goto c3
	}
	dh = K
c4:
	di = dh << 2
	if di == 0 {
		goto M
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, bo, gm, di)
M:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if gn == 0 {
		goto N
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
N:
	gp = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	goto cB
cZ:
	K = 32
	goto c0
c1:
	bo = 25542640
	goto c2
c3:
	dh = J
	goto c4
cC:
	gq = *(*int32)(unsafe.Add(a, uint32(de)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = gq
	iM = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(av))) = iM
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dk + dl
	gr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(gr+dk<<2))) = av
	dm = dd + dl
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if gs <= dm {
		goto J
	}
	bn = bn + 4
	dd = dm
	goto cz
cD:
	bp = do
	goto cE
cM:
	if dt < -1 {
		L = ac
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(ab)
	gy = ad - bq
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(gy)
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if t != 0 {
		goto c5
	}
c6:
	dK = 1
	goto cN
c7:
	if aw < ad {
		br = ad
		ds = aw
		goto cG
	}
	L = ac
	goto k
K:
	goto c7
cI:
	dA = 0
	goto cL
c5:
	bw = *(*int32)(unsafe.Add(a, uint32(t)+52))
	dC = 0
	if base.B2i32(bw == dC)|base.B2i32(bw == 25542640) == dC {
		goto c8
	}
c9:
	dD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 0 < dD {
		goto da
	}
db:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if gB == 0 {
		goto O
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dJ == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
O:
	if t != 25542640 {
		goto dc
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	dE = 0
	bx = dE
	dF = dE
	dG = dD
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(gz+bx)))
	dH = 0
	if base.B2i32(by == dH)|base.B2i32(by == 25542640) == dH {
		goto df
	}
	bz = dG
dg:
	dI = dF + 1
	if dI < bz {
		bx = bx + 4
		dF = dI
		dG = bz
		goto de
	}
	goto db
df:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = gA
	goto dg
dc:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto dd
cO:
	m.StepsLeft = b - 1
	r = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	goto cP
dh:
	iO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = iO
	dL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dM
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(gC)
	if dL == H {
		goto dj
	}
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(gD)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
P:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = gE
	iP = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = iP
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dP
	goto di
dj:
	dN = r + 20
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dN
	dO = dM << 2
	if dO == 0 {
		goto P
	}
	base.MemoryCopy(m, dN, H, dO)
	goto P
cQ:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	dS = 0
	dT = dR
	dU = dS
	bB = dS
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(gF+bB)))
	dV = 0
	if base.B2i32(bC == dV)|base.B2i32(bC == 25542640) == dV {
		goto dl
	}
	bD = dT
dm:
	dW = dU + 1
	if dW < bD {
		dT = bD
		dU = dW
		bB = bB + 4
		goto dk
	}
	goto cT
dl:
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bD = gG
	goto dm
cU:
	d0 = base.B2i32(5 < uint32(dY)) | base.B2i32(dZ<<(uint(dY)%32)&38 == 0)
	goto cV
Q:
	if ae != 0 {
		goto dn
	}
do:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+bH))) = uint8(d7)
	if az == d7 {
		goto g
	}
	goto aN
aJ:
	bF = az
	goto aK
aL:
	d5 = ae + 1
	if d5 == 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	bG = Fn1061(m, d5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bG
	if bG != 0 {
		bH = bG
		goto Q
	}
	goto aM
dp:
	d6 = 25542640
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d6
	bH = d6
	goto Q
dn:
	base.MemoryCopy(m, bH, bF, ae)
	goto do
aP:
	if O == 8 {
		goto dq
	}
	P = O << 1
dr:
	if P <= 0 {
		goto g
	}
	ea = P << 2
	if ea == 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	eb = Fn1061(m, ea)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto g
	}
	bJ = eb
dt:
	if O <= 0 {
		goto R
	}
	if uint32(O) < uint32(P) {
		goto du
	}
	ec = P
dv:
	ed = ec << 2
	if ed == 0 {
		goto R
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, bJ, gX, ed)
R:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if gY == 0 {
		goto S
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ee == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
S:
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ
	goto aQ
dq:
	P = 32
	goto dr
ds:
	bJ = 25542640
	goto dt
du:
	ec = O
	goto dv
aR:
	g0 = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = g0
	iR = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = iR
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ef + eg
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g1+ef<<2))) = aA
	eh = d8 + eg
	g2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if g2 <= eh {
		goto B
	}
	bI = bI + 4
	d8 = eh
	goto aO
aS:
	bK = ej
	goto aT
a1:
	if ep < -1 {
		Q = ag
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(af)
	g8 = ah - bL
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(g8)
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if u != 0 {
		goto dw
	}
dx:
	eG = 1
	goto a2
dy:
	if aB < ah {
		bM = ah
		eo = aB
		goto aV
	}
	Q = ag
	goto h
C:
	goto dy
aX:
	ew = 0
	goto a0
dw:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+52))
	ey = 0
	if base.B2i32(bR == ey)|base.B2i32(bR == 25542640) == ey {
		goto dz
	}
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 0 < ez {
		goto dB
	}
dC:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if hb == 0 {
		goto T
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eF == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, eF)
	a = m.M
	b = m.StepsLeft
T:
	if u != 25542640 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto dx
dz:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	eA = 0
	bS = eA
	eB = eA
	eC = ez
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g9+bS)))
	eD = 0
	if base.B2i32(bT == eD)|base.B2i32(bT == 25542640) == eD {
		goto dG
	}
	bU = eC
dH:
	eE = eB + 1
	if eE < bU {
		bS = bS + 4
		eB = eE
		eC = bU
		goto dF
	}
	goto dC
dG:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = ha
	goto dH
dD:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto dE
a3:
	m.StepsLeft = b - 1
	s = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto dI
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	goto a4
dI:
	iT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = iT
	eH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = eI
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(hc)
	if eH == H {
		goto dK
	}
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
U:
	he = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = he
	iU = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = iU
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eL
	goto dJ
dK:
	eJ = s + 20
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eJ
	eK = eI << 2
	if eK == 0 {
		goto U
	}
	base.MemoryCopy(m, eJ, H, eK)
	goto U
a5:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	eO = 0
	eP = eN
	eQ = eO
	bW = eO
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(hf+bW)))
	eR = 0
	if base.B2i32(bX == eR)|base.B2i32(bX == 25542640) == eR {
		goto dM
	}
	bY = eP
dN:
	eS = eQ + 1
	if eS < bY {
		eP = bY
		eQ = eS
		bW = bW + 4
		goto dL
	}
	goto a8
dM:
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = hg
	goto dN
a9:
	eW = base.B2i32(5 < uint32(eU)) | base.B2i32(eV<<(uint(eU)%32)&38 == 0)
	goto ba
bc:
	b2 = 1
	if R == 8 {
		goto dO
	}
	S = R << (uint(b2) % 32)
dP:
	if S <= 0 {
		b5 = b0
		b6 = b2
		goto F
	}
	e2 = S << 2
	if e2 == 0 {
		goto dQ
	}
	m.StepsLeft = b - 1
	e3 = Fn1061(m, e2)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		b5 = b0
		b6 = b2
		goto F
	}
	b3 = e3
dR:
	if R <= 0 {
		goto V
	}
	if uint32(R) < uint32(S) {
		goto dS
	}
	e4 = S
dT:
	e5 = e4 << 2
	if e5 == 0 {
		goto V
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b3, ht, e5)
V:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if hu == 0 {
		goto W
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e6 == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
W:
	hv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	goto bd
dO:
	S = 32
	goto dP
dQ:
	b3 = 25542640
	goto dR
dS:
	e4 = R
	goto dT
be:
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	m.StepsLeft = b - 1
	hz = m.T0[hy].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b = m.StepsLeft
	e8 = hz
	goto bf
bg:
	hD = *(*int32)(unsafe.Add(a, uint32(b7)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	m.StepsLeft = b - 1
	m.T0[hE].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	goto bh
}
func Fn10810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cI, fj, q, fk, aZ, cJ, a0, a1, a2, as, cK, a3, a4, fl, fm, fn int32
	var a5, E, z, at, a6, H, a7, a8, cL, V, cM, a9, fo, fp, au, fq int32
	var ba, fr, fs, W, av, cN, bb, cO, ft, cP, fu, fv, cQ, fw, fx, fy int32
	var bc, F, A, aw, I, bd, be, bf, bg, bh, cR, X, cS, bi, fz, fA int32
	var ax, fB, bj, fC, fD, Y, ay, cT, bk, cU, fE, cV, fF, fG, cW, fH int32
	var fI, fJ, Z, f, c, d, fK, O, P, fL, r, B, bl, cX, cY, aa int32
	var cZ, bm, fM, fN, az, fO, bn, fP, fQ, ab, l, c0, bo, c1, fR, c2 int32
	var fS, fT, c3, fU, fV, fW, fX, fY, fZ, j, f0, Q, R, c4, c5, bp int32
	var c6, c7, f1, f2, c8, f3, e, c9, f4, da, f5, ac, f6, ad, f7, ae int32
	var J, bq, n, br, s, f8, db, dc, f9, t, bs, af, dd, ga, de, gb int32
	var gc, bt, gd, ge, gf, gg, gh, df, dg, gi, gj, gk, gl, dh, gm, gn int32
	var o, bu, u, gp, di, dj, gq, v, bv, ag, dk, gr, dl, gs, gt, bw int32
	var gu, gv, gw, gx, gy, dm, dn, gz, gA, gB, gC, do, gD, gE, p, bx int32
	var w, gF, dp, dq, gG, x, by, ah, dr, gH, ds, gI, gJ, bz, gK, gL int32
	var gM, gN, gO, dt, du, gP, gQ, gR, gS, dv, gT, gU, dw, gV, gW, dx int32
	var dy, gX, dz, bA, dA, bB, dB, bC, dC, dD, bD, bE, bF, aA, dE, bG int32
	var bH, dF, dG, dH, bI, dI, dJ, bJ, bK, bL, aB, dK, bM, bN, dL, dM int32
	var dN, bO, dO, dP, bP, bQ, bR, aC, dQ, bS, bT, bU, gY, aD, dR, bV int32
	var dS, dT, gZ, dU, g0, g1, dV, k, g2, S, T, dW, dX, bW, dY, dZ int32
	var g3, g4, d0, g5, i, d1, g6, d2, d3, d4, g7, g8, g9, ha, hb, ai int32
	var U, d5, aj, d6, bX, hc, hd, aE, he, bY, hf, hg, ak, C, d7, bZ int32
	var d8, hh, d9, hi, hj, ea, b0, eb, b1, b2, b3, aF, ec, b4, b5, ed int32
	var hk, hl, al, hm, hn, aG, b6, ee, ho, hp, hq, b7, ef, b8, b9, ca int32
	var aH, eg, cb, cc, hr, hs, aI, cd, D, G, ht, aJ, am, eh, hu, aK int32
	var ei, hv, hw, ej, hx, ek, el, ce, aL, hy, em, en, eo, ep, eq, aM int32
	var aN, er, aO, hz, es, aP, hA, et, cf, eu, hB, hC, ev, ew, ex, hD int32
	var cg, ch, hE, ey, g, hF, h, hG, ez, hH, K, hI, aQ, eA, hJ, hK int32
	var hL, ci, hM, hN, hO, hP, hQ, hR, hS, eB, hT, eC, hU, eD, cj, eE int32
	var ck, cl, cm, aR, eF, cn, co, eG, hV, hW, an, aS, cp, eH, hX, hY int32
	var ao, eI, L, hZ, h0, eJ, h1, eK, h2, eL, h3, eM, h4, cq, h5, eN int32
	var ap, eO, aq, h6, eP, cr, eQ, h7, eR, N, cs, ct, eS, eT, cu, cv int32
	var h8, cw, aT, eU, eV, aU, eW, aV, h9, eX, cx, cy, eY, aW, ia, eZ int32
	var cz, e0, ib, ic, id, e1, ie, e2, ig, e3, e4, ih, e5, ii, e6, ij int32
	var cA, cB, aX, cC, e7, cD, cE, e8, cF, cG, e9, ik, fa, fb, aY, fc int32
	var fd, fe, ff, fg, fh, il, y int32
	var ar, im, cH, fi, in int64
	var io float64
	_, _, _, _, _, _ = gd, gg, gu, gx, gK, gN
	cI = 0
	fj = m.G0
	q = fj - 272
	m.G0 = q
	fk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cI < fk {
		y = q
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[367])))
	if base.B2i32(aZ == 0)|base.B2i32(aZ != cJ) != 0 {
		a3 = aZ
		a4 = cJ
		goto o
	}
	a0 = l1 + 1
	a1 = 8536820
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if as == 0 {
		a3 = as
		a4 = a2
		goto o
	}
	cK = 1
	if as == a2 {
		a0 = a0 + cK
		a1 = a1 + cK
		goto N
	}
	a3 = as
	a4 = a2
o:
	if a3-a4 != 0 {
		goto O
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l2)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+44))
	m.StepsLeft = b - 1
	m.T0[fm].(func(*base.Module, int32, int32, int32))(m, q+248, l2, l4)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(q)+264))
	if fn <= 0 {
		y = q
		goto b
	}
	a5 = l0
	E = l2
	z = q
	at = l4
	a6 = q + 120
	H = cI
	a7 = q + 104
	a8 = q + 45
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(z)+248))
	if cL != 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(z)+252))
	ba = *(*int32)(unsafe.Add(a, uint32(fq+H<<2)))
	if 0 <= ba {
		goto R
	}
	fs = *(*int32)(unsafe.Add(a, uint32(au)+12))
	W = au
	av = fs + ba&2147483647
h:
	cN = *(*int32)(unsafe.Add(a, uint32(z)+256))
	if cN != 0 {
		goto S
	}
	fu = *(*int32)(unsafe.Add(a, uint32(z)+260))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+H<<2)))
	cQ = fv
T:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cQ
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32, int32, int32))(m, z+224, E, at)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(z)+240))
	if 0 < fy {
		goto U
	}
	fa = a5
	fb = E
	aY = z
	fc = at
	fd = a6
	fe = H
	ff = a7
	fg = a8
V:
	fh = fe + 1
	il = *(*int32)(unsafe.Add(a, uint32(aY)+264))
	if fh < il {
		a5 = fa
		E = fb
		z = aY
		at = fc
		a6 = fd
		H = fh
		a7 = ff
		a8 = fg
		goto P
	}
	y = aY
b:
	m.G0 = y + 272
	m.StepsLeft = b
	return
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	y = q
	goto b
Q:
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(V)+20))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(cL+H<<1))))
	if !(a9 < cM) {
		fp = *(*int32)(unsafe.Add(a, uint32(V)+12))
		W = V
		av = fp + a9 - cM
		goto h
	}
	fo = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	av = fo + a9
	goto h
R:
	fr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	W = au
	av = fr + ba
	goto h
S:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(cN+H<<1))))
	cO = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if cO <= bb {
		goto W
	}
	cP = bb
X:
	cQ = cP | 1610612736
	goto T
W:
	ft = *(*int32)(unsafe.Add(a, uint32(W)+28))
	cP = ft + (bb - cO)
	goto X
U:
	bc = a5
	F = E
	A = z
	aw = at
	I = 0
	bd = a6
	be = H
	bf = av
	bg = a7
	bh = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(A)+224))
	if cR != 0 {
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(A)+228))
	bj = *(*int32)(unsafe.Add(a, uint32(fB+I<<2)))
	if 0 <= bj {
		goto aa
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Y = ax
	ay = fD + bj&2147483647
i:
	cT = *(*int32)(unsafe.Add(a, uint32(A)+232))
	if cT != 0 {
		goto ab
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)+236))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+I<<2)))
	cW = fG
ac:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cW
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+44))
	m.StepsLeft = b - 1
	m.T0[fI].(func(*base.Module, int32, int32, int32))(m, A+200, F, aw)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(A)+216))
	if 0 < fJ {
		goto ad
	}
	cA = bc
	cB = F
	aX = A
	cC = aw
	e7 = I
	cD = bd
	cE = be
	e8 = bf
	cF = bg
	cG = bh
ae:
	e9 = e7 + 1
	ik = *(*int32)(unsafe.Add(a, uint32(aX)+240))
	if e9 < ik {
		bc = cA
		F = cB
		A = aX
		aw = cC
		I = e9
		bd = cD
		be = cE
		bf = e8
		bg = cF
		bh = cG
		goto Y
	}
	fa = cA
	fb = cB
	aY = aX
	fc = cC
	fd = cD
	fe = cE
	ff = cF
	fg = cG
	goto V
Z:
	X = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(cR+I<<1))))
	if !(bi < cS) {
		fA = *(*int32)(unsafe.Add(a, uint32(X)+12))
		Y = X
		ay = fA + bi - cS
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	ay = fz + bi
	goto i
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Y = ax
	ay = fC + bj
	goto i
ab:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(cT+I<<1))))
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if cU <= bk {
		goto af
	}
	cV = bk
ag:
	cW = cV | 1610612736
	goto ac
af:
	fE = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	cV = fE + (bk - cU)
	goto ag
ad:
	Z = bc
	f = F
	c = A
	d = aw
	fK = I
	O = 0
	P = bd
	fL = be
	r = bf
	B = ay
	bl = bg
	cX = bh
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if cY != 0 {
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+204))
	bn = *(*int32)(unsafe.Add(a, uint32(fO+O<<2)))
	if 0 <= bn {
		goto aj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ab = az
	l = fQ + bn&2147483647
j:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if c0 != 0 {
		goto ak
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+212))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+O<<2)))
	c3 = fT
al:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c3
	fU = *(*int32)(unsafe.Add(a, uint32(f)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+40))
	m.StepsLeft = b - 1
	m.T0[fV].(func(*base.Module, int32, int32, int32))(m, c+184, f, d)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fW {
		y = c
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	j = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f0 == Q {
		goto am
	}
an:
	m.StepsLeft = b - 1
	e = Fn1061(m, 180)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto ao
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(f4+c9<<2))) = e
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	y = c
	goto b
ap:
	cA = Z
	cB = f
	aX = c
	cC = d
	e7 = fK
	cD = P
	cE = fL
	e8 = r
	cF = bl
	cG = cX
	goto ae
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(cY+O<<1))))
	if !(bm < cZ) {
		fN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ab = aa
		l = fN + bm - cZ
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	l = fM + bm
	goto j
aj:
	fP = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ab = az
	l = fP + bn
	goto j
ak:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c0+O<<1))))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if c1 <= bo {
		goto aq
	}
	c2 = bo
ar:
	c3 = c2 | 1610612736
	goto al
aq:
	fR = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	c2 = fR + (bo - c1)
	goto ar
ao:
	da = 0
	if r != 0 {
		goto as
	}
	ac = da
at:
	if B != 0 {
		goto au
	}
	ad = da
av:
	if l != 0 {
		goto aw
	}
	ae = 0
ax:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = J
	bq = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bq
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = bq
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(e)+124)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 13
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = e + 69
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = e + 125
	n = e + 4
	br = m.G0
	s = br + -64
	m.G0 = s
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if J < f8 {
		goto c
	}
	db = 0
	if r|base.B2i32(ac == db) != 0 {
		goto ay
	}
	dc = db
az:
	if dc == 0 {
		goto aA
	}
	if ac < 0 {
		goto aB
	}
	t = ac
aC:
	if t <= 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+52))
	dd = bs + af
	if dd == r {
		goto aD
	}
	if base.B2i32(uint32(r) < uint32(bs))|base.B2i32(uint32(dd) <= uint32(r)) != 0 {
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if t < gc-af {
		goto q
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = br + -47
	m.StepsLeft = b - 1
	gd = Fn8440(m, br+-56, r, t, d)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(s)+60))
	m.StepsLeft = b - 1
	gg = Fn8440(m, n, ge, gf, d)
	a = m.M
	b = m.StepsLeft
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if gh == bt {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if df == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = s - -64
	o = e + 60
	bu = m.G0
	u = bu + -64
	m.G0 = u
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gp {
		goto d
	}
	di = 0
	if B|base.B2i32(ad == di) != 0 {
		goto aE
	}
	dj = di
aF:
	if dj == 0 {
		goto aG
	}
	if ad < 0 {
		goto aH
	}
	v = ad
aI:
	if v <= 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+52))
	dk = bv + ag
	if dk == B {
		goto aJ
	}
	if base.B2i32(uint32(B) < uint32(bv))|base.B2i32(uint32(dk) <= uint32(B)) != 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if v < gt-ag {
		goto r
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = bw
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu + -47
	m.StepsLeft = b - 1
	gu = Fn8440(m, bu+-56, B, v, d)
	a = m.M
	b = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	gx = Fn8440(m, o, gv, gw, d)
	a = m.M
	b = m.StepsLeft
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gy == bw {
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dm == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = u - -64
	p = e + 116
	bx = m.G0
	w = bx + -64
	m.G0 = w
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gF {
		goto e
	}
	dp = 0
	if l|base.B2i32(ae == dp) != 0 {
		goto aK
	}
	dq = dp
aL:
	if dq == 0 {
		goto aM
	}
	if ae < 0 {
		goto aN
	}
	x = ae
aO:
	if x <= 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+52))
	dr = by + ah
	if dr == l {
		goto aP
	}
	if base.B2i32(uint32(l) < uint32(by))|base.B2i32(uint32(dr) <= uint32(l)) != 0 {
		goto s
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if x < gJ-ah {
		goto s
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = bz
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bx + -47
	m.StepsLeft = b - 1
	gK = Fn8440(m, bx+-56, l, x, d)
	a = m.M
	b = m.StepsLeft
	gL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	gN = Fn8440(m, p, gL, gM, d)
	a = m.M
	b = m.StepsLeft
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if gO == bz {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dt == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = w - -64
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = fZ
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = fY
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dw + 1
	gV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(gV+dw<<2))) = e
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gW {
		y = c
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy < 2 {
		goto t
	}
	gX = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dz = gX + dy<<2
	bA = *(*int32)(unsafe.Add(a, uint32(dz-8)))
	dA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dz-4)))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if base.B2i32(bC == 0)|base.B2i32(bC != dC) != 0 {
		bG = bC
		bH = dC
		goto u
	}
	dD = 1
	bD = dA + dD
	bE = dB + dD
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if aA == 0 {
		bG = aA
		bH = bF
		goto u
	}
	dE = 1
	if aA == bF {
		bD = bD + dE
		bE = bE + dE
		goto aQ
	}
	bG = aA
	bH = bF
u:
	dF = bG - bH
	if dF != 0 {
		bU = dF
		goto v
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bA)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(bB)+60))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if base.B2i32(bI == 0)|base.B2i32(bI != dI) != 0 {
		bM = bI
		bN = dI
		goto w
	}
	dJ = 1
	bJ = dG + dJ
	bK = dH + dJ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if aB == 0 {
		bM = aB
		bN = bL
		goto w
	}
	dK = 1
	if aB == bL {
		bJ = bJ + dK
		bK = bK + dK
		goto aR
	}
	bM = aB
	bN = bL
w:
	dL = bM - bN
	if dL != 0 {
		bU = dL
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bA)+116))
	dN = *(*int32)(unsafe.Add(a, uint32(bB)+116))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if base.B2i32(bO == 0)|base.B2i32(bO != dO) != 0 {
		bS = bO
		bT = dO
		goto x
	}
	dP = 1
	bP = dM + dP
	bQ = dN + dP
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if aC == 0 {
		bS = aC
		bT = bR
		goto x
	}
	dQ = 1
	if aC == bR {
		bP = bP + dQ
		bQ = bQ + dQ
		goto aS
	}
	bS = aC
	bT = bR
x:
	bU = bS - bT
v:
	if bU < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	y = c
	goto b
am:
	if Q == 8 {
		goto aT
	}
	R = Q << 1
aU:
	if R <= 0 {
		goto p
	}
	c4 = R << 2
	if c4 == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	c5 = Fn1061(m, c4)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto p
	}
	bp = c5
aW:
	if Q <= 0 {
		goto y
	}
	if uint32(Q) < uint32(R) {
		goto aX
	}
	c6 = R
aY:
	c7 = c6 << 2
	if c7 == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryCopy(m, bp, f1, c7)
y:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if f2 == 0 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if c8 == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
z:
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(f3)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bp
	goto an
aT:
	R = 32
	goto aU
aV:
	bp = 25542640
	goto aW
aX:
	c6 = Q
	goto aY
as:
	m.StepsLeft = b - 1
	f5 = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	ac = f5
	goto at
au:
	m.StepsLeft = b - 1
	f6 = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	ad = f6
	goto av
aw:
	m.StepsLeft = b - 1
	f7 = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	ae = f7
	goto ax
ay:
	dc = base.B2i32(-1 <= ac)
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
aB:
	m.StepsLeft = b - 1
	f9 = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	t = f9
	goto aC
aD:
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(ga-af <= t) {
		de = t + af
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = de
		gb = 0
		*(*uint8)(unsafe.Add(a, uint32(de+bs))) = uint8(gb)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto c
q:
	dg = 0
	m.StepsLeft = b - 1
	gi = Fn8438(m, n, t+af+1, dg, d)
	a = m.M
	b = m.StepsLeft
	if gi == dg {
		goto c
	}
	if t != 0 {
		goto aZ
	}
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(n)+52))
	dh = gl + t
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = dh
	gm = *(*int32)(unsafe.Add(a, uint32(n)))
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(gm+dh))) = uint8(gn)
	goto c
aZ:
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	gk = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, gj+gk, r, t)
	goto a0
aE:
	dj = base.B2i32(-1 <= ad)
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto d
aH:
	m.StepsLeft = b - 1
	gq = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	v = gq
	goto aI
aJ:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(gr-ag <= v) {
		dl = v + ag
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = dl
		gs = 0
		*(*uint8)(unsafe.Add(a, uint32(dl+bv))) = uint8(gs)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto d
r:
	dn = 0
	m.StepsLeft = b - 1
	gz = Fn8438(m, o, v+ag+1, dn, d)
	a = m.M
	b = m.StepsLeft
	if gz == dn {
		goto d
	}
	if v != 0 {
		goto a1
	}
a2:
	gC = *(*int32)(unsafe.Add(a, uint32(o)+52))
	do = gC + v
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = do
	gD = *(*int32)(unsafe.Add(a, uint32(o)))
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(gD+do))) = uint8(gE)
	goto d
a1:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	gB = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, gA+gB, B, v)
	goto a2
aK:
	dq = base.B2i32(-1 <= ae)
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
aN:
	m.StepsLeft = b - 1
	gG = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	x = gG
	goto aO
aP:
	gH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(gH-ah <= x) {
		ds = x + ah
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = ds
		gI = 0
		*(*uint8)(unsafe.Add(a, uint32(ds+by))) = uint8(gI)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto e
s:
	du = 0
	m.StepsLeft = b - 1
	gP = Fn8438(m, p, x+ah+1, du, d)
	a = m.M
	b = m.StepsLeft
	if gP == du {
		goto e
	}
	if x != 0 {
		goto a3
	}
a4:
	gS = *(*int32)(unsafe.Add(a, uint32(p)+52))
	dv = gS + x
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = dv
	gT = *(*int32)(unsafe.Add(a, uint32(p)))
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(gT+dv))) = uint8(gU)
	goto e
a3:
	gQ = *(*int32)(unsafe.Add(a, uint32(p)))
	gR = *(*int32)(unsafe.Add(a, uint32(p)+52))
	base.MemoryCopy(m, gQ+gR, l, x)
	goto a4
t:
	gY = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 0 < gY {
		goto a5
	}
a6:
	e6 = O + 1
	ij = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if e6 < ij {
		O = e6
		goto ah
	}
	goto ap
a5:
	aD = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if dR != 0 {
		goto a8
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+aD<<2)))
	dV = g1
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	k = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g2 == S {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	i = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto bc
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(g6+d1<<2))) = 0
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	y = c
	goto b
a8:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(dR+aD<<1))))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+32))
	if dT <= bV {
		goto bd
	}
	dU = bV
be:
	dV = dU | 1610612736
	goto a9
bd:
	gZ = *(*int32)(unsafe.Add(a, uint32(dS)+28))
	dU = gZ + (bV - dT)
	goto be
bc:
	d2 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(d2)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4607182418800017408
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d4 + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(g7+d4<<(uint(d2)%32)))) = i
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+44))
	m.StepsLeft = b - 1
	m.T0[g9].(func(*base.Module, int32, int32, int32))(m, c+160, f, d)
	a = m.M
	b = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(d)))
	if d3 < ha {
		y = c
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if 0 < hb {
		goto bf
	}
bg:
	e5 = aD + 1
	ii = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if e5 < ii {
		aD = e5
		goto a7
	}
	goto a6
ba:
	if S == 8 {
		goto bh
	}
	T = S << 1
bi:
	if T <= 0 {
		goto A
	}
	dW = T << 2
	if dW == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	dX = Fn1061(m, dW)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto A
	}
	bW = dX
bk:
	if S <= 0 {
		goto B
	}
	if uint32(S) < uint32(T) {
		goto bl
	}
	dY = T
bm:
	dZ = dY << 2
	if dZ == 0 {
		goto B
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, bW, g3, dZ)
B:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if g4 == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if d0 == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, d0)
	a = m.M
	b = m.StepsLeft
C:
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(g5)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bW
	goto bb
bh:
	T = 32
	goto bi
bj:
	bW = 25542640
	goto bk
bl:
	dY = S
	goto bm
bf:
	ai = i + 4
	U = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if d5 != 0 {
		goto bo
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	he = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bY = *(*int32)(unsafe.Add(a, uint32(he+U<<2)))
	if 0 <= bY {
		goto bp
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ak = aE
	C = hg + bY&2147483647
k:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if d7 != 0 {
		goto bq
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+172))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+U<<2)))
	ea = hj
br:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ea
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[368])))
	if base.B2i32(b0 == 0)|base.B2i32(b0 != eb) != 0 {
		b4 = b0
		b5 = eb
		goto D
	}
	b1 = C + 1
	b2 = 8422197
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if aF == 0 {
		b4 = aF
		b5 = b3
		goto D
	}
	ec = 1
	if aF == b3 {
		b1 = b1 + ec
		b2 = b2 + ec
		goto bs
	}
	b4 = aF
	b5 = b3
D:
	if b4-b5 == 0 {
		goto bt
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[369])))
	if base.B2i32(b7 == 0)|base.B2i32(b7 != ef) != 0 {
		cb = b7
		cc = ef
		goto E
	}
	b8 = C + 1
	b9 = 8465390
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if aH == 0 {
		cb = aH
		cc = ca
		goto E
	}
	eg = 1
	if aH == ca {
		b8 = b8 + eg
		b9 = b9 + eg
		goto bu
	}
	cb = aH
	cc = ca
E:
	if cb-cc == 0 {
		goto bv
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[370])))
	if base.B2i32(cj == 0)|base.B2i32(cj != eE) != 0 {
		cn = cj
		co = eE
		goto F
	}
	ck = C + 1
	cl = 8469934
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if aR == 0 {
		cn = aR
		co = cm
		goto F
	}
	eF = 1
	if aR == cm {
		ck = ck + eF
		cl = cl + eF
		goto bw
	}
	cn = aR
	co = cm
F:
	if cn-co != 0 {
		goto a
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eG
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	m.StepsLeft = b - 1
	an = m.T0[hW].(func(*base.Module, int32, int32, int32) int32)(m, f, c+36, d)
	a = m.M
	b = m.StepsLeft
	if an == eG {
		goto bx
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if -1 <= aS {
		goto by
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(c)+102)) = 0
	L = 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if hZ&4 == 0 {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eJ = h0 - 4
	h1 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = h1 - 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	if eK != 0 {
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eL = h2 - 4
	if eL == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, eL)
	a = m.M
	b = m.StepsLeft
l:
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(L)
	if L&2 == 0 {
		goto bA
	}
	eM = base.I32_extend16_s(L) >> 5 << 1
	if eM != 0 {
		goto bB
	}
bC:
	if L&4 == 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+106))
	cq = h4 - 4
	h5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	eN = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = eN
	if eN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
a:
	e4 = U + 1
	ih = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if e4 < ih {
		U = e4
		goto bn
	}
	goto bg
bo:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d5+U<<1))))
	if !(bX < d6) {
		hd = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		ak = aj
		C = hd + bX - d6
		goto k
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	C = hc + bX
	goto k
bp:
	hf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ak = aE
	C = hf + bY
	goto k
bq:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d7+U<<1))))
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if d8 <= bZ {
		goto bD
	}
	d9 = bZ
bE:
	ea = d9 | 1610612736
	goto br
bD:
	hh = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	d9 = hh + (bZ - d8)
	goto bE
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	aq = c + 96
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < h6 {
		goto f
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if uint32(eP) <= 31 {
		goto bF
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eR = base.I32_extend16_s(eP)
	if eR < 0 {
		goto bG
	}
	N = eR >> 5
bH:
	cs = N + 1
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	eS = 0
	if base.B2i32(ct == eS)|base.B2i32(ct == 25542640) == eS {
		goto bI
	}
bJ:
	if cs == 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	cu = Fn1061(m, cs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu == 0 {
		goto bL
	}
	if N < -1 {
		goto f
	}
	cv = cu
bM:
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(aq)+4)))
	if cw < 0 {
		goto bN
	}
	aT = cw >> 5
bO:
	eU = aT & (aT >> 31)
	eV = aT - eU
	if N < eV {
		goto bP
	}
	aU = eV
bQ:
	eW = 0
	if eW <= N {
		goto bR
	}
	aV = eW
bS:
	if cs < aV {
		goto f
	}
	if 0 < aV {
		goto bT
	}
bU:
	if N|aV < 0 {
		goto f
	}
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(cv+aU))) = uint8(ib)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if ic&4 == 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+112))
	e1 = id - 4
	ie = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = ie - 1
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	if e2 != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+112))
	e3 = ig - 4
	if e3 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, e3)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	if ap <= 1023 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ap
	eO = 65512
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = al
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ap + 1
	goto m
bt:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ed
	hk = *(*int32)(unsafe.Add(a, uint32(f)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	m.StepsLeft = b - 1
	al = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, f, c+36, d)
	a = m.M
	b = m.StepsLeft
	hm = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	if al == ed {
		goto bX
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if -1 <= aG {
		goto bY
	}
bZ:
	hq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(hq)
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 0
	goto m
bX:
	hn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(hn)
	goto m
bY:
	if aG == -1 {
		goto b0
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(al+aG<<1))))
	if hp == 0 {
		ap = aG
		goto H
	}
	goto bZ
b0:
	b6 = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = b6 + 2
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(b6+al))))
	if ho != 0 {
		b6 = ee
		goto b1
	}
	ap = (ee - 2) >> 1
	goto H
bv:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	m.StepsLeft = b - 1
	aI = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, f, c+92, d)
	a = m.M
	b = m.StepsLeft
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cX
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(cd)
	D = c + 36
	G = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if cd < ht {
		goto n
	}
	aJ = aI
	am = G
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am < 0 {
		goto b3
	}
	if am == 0 {
		goto I
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	aK = hu
	ei = am - 1
b4:
	if uint32(aK&65535) <= 127 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
b7:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(bl))) = ar
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(bl)+8)) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(P))) = ar
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = ar
	*(*uint16)(unsafe.Add(a, uint32(P)+32)) = uint16(cg)
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25882208
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ch
	if ch != 0 {
		goto b8
	}
	ey = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ey
	im = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = im
	g = c + 96
	hF = m.G0
	h = hF - 112
	m.G0 = h
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if hG == 1 {
		goto ca
	}
cb:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cH
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cH
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cH
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(h)+108)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(h)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 36
	*(*int64)(unsafe.Add(a, uint32(h)+96)) = 3
	fi = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	m.StepsLeft = b - 1
	Fn9893(m, h+24, h+8, d)
	a = m.M
	b = m.StepsLeft
	hI = *(*int32)(unsafe.Add(a, uint32(d)))
	if K < hI {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eA = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+8)))
	if eA < 0 {
		goto cc
	}
	ci = eA
cd:
	if ci&48 != 0 {
		goto ce
	}
	if ci&64 != 0 {
		goto cf
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+9)))
	if hQ == 0 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	Fn9523(m, g, h+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, g)
	a = m.M
	b = m.StepsLeft
g:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if hS == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if eB == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = h + 112
	m.StepsLeft = b - 1
	io = Fn9525(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25882208
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = io
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if hT != 1 {
		goto K
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if eC == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
K:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if hU == 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if eD == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	goto b7
I:
	hw = *(*int32)(unsafe.Add(a, uint32(D)+52))
	ej = 0
	m.StepsLeft = b - 1
	hx = Fn8438(m, D, G+hw+1, ej, d)
	a = m.M
	b = m.StepsLeft
	if hx == ej {
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(D)+52))
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < G {
		goto ci
	}
	ev = el
	ew = ek
cj:
	ex = G + ew
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = ex
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(ex+ev))) = uint8(hD)
	goto n
b3:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if eh != 0 {
		aK = eh
		ei = am
		goto b4
	}
	goto I
b5:
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>3)&8188)+uint32(_consts[371])))
	if int32(uint32(hv)>>(uint(aK)%32))&1 != 0 {
		aJ = aJ + 2
		am = ei
		goto b2
	}
	goto b6
ci:
	ce = el + ek
	if G&1 != 0 {
		goto ck
	}
	eo = aI
	ep = ce
	eq = G
cl:
	if G != 1 {
		goto cm
	}
cn:
	hB = *(*int32)(unsafe.Add(a, uint32(D)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	ev = hC
	ew = hB
	goto cj
ck:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if uint32(aL) <= 127 {
		goto co
	}
cp:
	em = 0
cq:
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(em)
	en = 1
	eo = aI + 2
	ep = ce + en
	eq = G - en
	goto cl
co:
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>3)&8188)+uint32(_consts[371])))
	if int32(uint32(hy)>>(uint(aL)%32))&1 != 0 {
		em = aL
		goto cq
	}
	goto cp
cm:
	aM = eo
	aN = ep
	er = eq + 2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if uint32(aO) <= 127 {
		goto cs
	}
ct:
	es = 0
cu:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(es)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aM+2))))
	if uint32(aP) <= 127 {
		goto cv
	}
cw:
	et = 0
cx:
	*(*uint8)(unsafe.Add(a, uint32(aN+1))) = uint8(et)
	cf = 2
	eu = er - cf
	if cf < eu {
		aM = aM + 4
		aN = aN + cf
		er = eu
		goto cr
	}
	goto cn
cs:
	hz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>3)&8188)+uint32(_consts[371])))
	if int32(uint32(hz)>>(uint(aO)%32))&1 != 0 {
		es = aO
		goto cu
	}
	goto ct
cv:
	hA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>3)&8188)+uint32(_consts[371])))
	if int32(uint32(hA)>>(uint(aP)%32))&1 != 0 {
		et = aP
		goto cx
	}
	goto cw
b8:
	m.StepsLeft = b - 1
	hE = Fn1018(m, ch)
	a = m.M
	b = m.StepsLeft
	ey = hE
	goto b9
ca:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if ez != 25542640 {
		goto cy
	}
cz:
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(hH)
	goto cb
cy:
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
	goto cz
cc:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	hK = hJ | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(hK)
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	ci = hL
	goto cd
ce:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	hN = hM | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(hN)
	goto g
cf:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	hP = hO | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(hP)
	goto g
cg:
	hR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hR == 1 {
		goto g
	}
	goto ch
bx:
	L = 2
	goto G
L:
	if ao <= 1023 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+98)) = ao
	eI = 65512
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+102)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+106)) = an
	L = eI
	goto G
by:
	if aS == -1 {
		goto cC
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(an+aS<<1))))
	if hY == 0 {
		ao = aS
		goto L
	}
	goto bz
cC:
	cp = 0
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = cp + 2
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(cp+an))))
	if hX != 0 {
		cp = eH
		goto cD
	}
	ao = (eH - 2) >> 1
	goto L
cA:
	eI = ao<<5 | 8
	goto cB
bA:
	in = *(*int64)(unsafe.Add(a, uint32(c)+102))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = in
	if 0 <= base.I32_extend16_s(L) {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+98))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h3
	goto a
bB:
	base.MemoryCopy(m, i+22, c+96, eM)
	goto bC
bV:
	eO = ap<<5 | 8
	goto bW
bF:
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	eQ = 0
	if base.B2i32(cr == eQ)|base.B2i32(cr == 25542640) == eQ {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto f
cE:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	goto cF
bG:
	N = h7
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto bJ
bK:
	eT = 25542640
	*(*int32)(unsafe.Add(a, uint32(ai))) = eT
	cv = eT
	goto bM
bL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto f
bN:
	aT = h8
	goto bO
bP:
	aU = N
	goto bQ
bR:
	aV = aU
	goto bS
bT:
	h9 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if cw&2 != 0 {
		goto cG
	}
	eX = h9
cH:
	cx = eU<<1 + eX
	cy = cv
	eY = aU + 1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if uint32(aW) <= 127 {
		goto cJ
	}
M:
	eZ = 0
cK:
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(eZ)
	cz = 1
	e0 = eY - cz
	if cz < e0 {
		cx = cx + 2
		cy = cy + cz
		eY = e0
		goto cI
	}
	goto bU
cG:
	eX = c + 102
	goto cH
cJ:
	ia = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>3)&8188)+uint32(_consts[371])))
	if int32(uint32(ia)>>(uint(aW)%32))&1 != 0 {
		eZ = aW
		goto cK
	}
	goto M
	goto M
}
