//go:build !arm64 && !amd64

package p39

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p38"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gt, f, gu, gv, o, gw, cj, ab, gx, gy, gz, gA, ck, gB, gC, gD int32
	var gE, gF, gG, cl, cm, cn, co, aB, gH, gI, gJ, gK, aC, e, gL, cp int32
	var ac, gM, gN, gO, gP, cq, gQ, gR, gS, gT, gU, gV, cr, cs, ct, cu int32
	var aD, gW, gX, gY, gZ, aE, g0, cv, ad, g1, g2, g3, g4, cw, g5, cx int32
	var g6, g7, g8, g9, ha, hb, cy, cz, cA, cB, am, hc, hd, he, hf, hg int32
	var aF, j, hh, cC, ae, hi, hj, hk, hl, cD, hm, hn, ho, hp, hq, hr int32
	var cE, cF, cG, cH, aG, hs, ht, hu, hv, aH, hw, cI, hx, cJ, hy, cK int32
	var hz, cL, cM, hA, cN, hB, bj, hC, cO, bk, hD, hE, cP, aI, hF, hG int32
	var af, hH, cQ, hI, G, cR, hJ, cS, hK, hL, hM, hN, hO, hP, k, bl int32
	var hQ, cT, hR, cU, cV, hS, hT, cW, cX, hU, hV, V, s, bm, hW, cY int32
	var hX, aJ, cZ, bn, an, hY, hZ, h0, h1, h2, h3, h4, h5, c0, h6, h7 int32
	var h8, h9, aK, bo, ia, c1, ib, W, c2, ic, id, c3, c4, ie, c5, ig int32
	var l, ih, aL, ii, c6, ij, ik, il, bp, im, c7, bq, br, in, io, c int32
	var c8, c9, aM, da, bs, ip, db, dc, dd, iq, H, ao, aN, bt, de, df int32
	var bu, ir, ap, dg, dh, bv, is, aO, di, it, dj, iu, bw, dk, iv, dl int32
	var dm, dn, bx, iw, do, ix, dp, dq, dr, ds, ag, iy, iz, dt, du, iA int32
	var dv, t, dw, dx, aP, iB, iC, iD, dy, iE, iF, iG, iH, dz, iI, iJ int32
	var iK, dA, iL, iM, iN, iO, iP, iQ, iR, dB, iS, aQ, iT, iU, L, iV int32
	var dC, ah, dD, by, aR, dE, dF, aq, aS, r, u, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, aT, i4, i5, i6, i7, i8, i9, ja, jb, dG, dH, jc, jd int32
	var je, jf, jg, jh, bz, dI, ji, bA, jj, dJ, jk, jl, jm, dK, jn, jo int32
	var N, jp, jq, jr, js, I, dL, bB, bC, ar, jt, bD, dM, ju, dN, dO int32
	var jv, jw, jx, O, bE, as, jy, bF, dP, jz, dQ, dR, jA, jB, jC, v int32
	var jD, jE, X, jF, jG, dS, at, jH, jI, bG, jJ, jK, jL, jM, bH, jN int32
	var jO, dT, dU, jP, jQ, jR, dV, dW, dX, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, aU, dY, j1, bI, j2, dZ, j3, j4, j5, d0, j6, d1, j7, P int32
	var j8, j9, ka, kb, J, d2, bJ, bK, au, kc, bL, d3, kd, d4, d5, ke int32
	var kf, kg, Q, bM, av, kh, bN, d6, ki, d7, d8, kj, kk, kl, w, km int32
	var kn, Y, d9, ko, ea, eb, kp, ec, aw, kq, kr, bO, ks, kt, ku, kv int32
	var bP, kw, kx, ed, ee, ky, kz, kA, ef, eg, eh, kB, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, kL, kM, kN, bQ, kO, g, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, ei, kX, ej, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, x, la, lb, lc, ld, le, lf, lg, bR, ek, lh, bS, li, el int32
	var lj, lk, ll, em, lm, p, ln, en, ai, lo, lp, lq, lr, eo, ls, lt int32
	var lu, lv, lw, lx, ep, eq, er, es, aV, ly, lz, lA, lB, aW, lC, y int32
	var et, eu, aX, lD, lE, lF, ev, lG, lH, lI, lJ, ew, lK, lL, lM, lN int32
	var lO, ex, lP, lQ, lR, lS, z, ey, ez, aY, lT, lU, lV, eA, lW, lX int32
	var lY, lZ, eB, l3, l4, l5, eC, l6, l7, eD, eE, l8, l9, ma, mb, mc int32
	var md, bT, eF, bU, eG, me, aZ, mf, mg, d, eH, eI, a0, bV, eJ, mh int32
	var eK, eL, eM, mi, K, ax, a1, bW, eN, eO, bX, mj, ay, eP, eQ, bY int32
	var mk, a2, eR, ml, eS, mm, bZ, eT, mn, eU, eV, eW, b0, mo, eX, mp int32
	var eY, eZ, e0, e1, aj, mq, mr, e2, e3, ms, e4, A, e5, e6, a3, mt int32
	var mu, mv, e7, mw, mx, my, mz, e8, mA, mB, mC, b1, a4, e9, mD, b2 int32
	var mE, fa, mF, mG, mH, fb, mI, mJ, mK, fc, fd, fe, ff, fg, mL, a5 int32
	var fh, mM, fi, mN, mO, mP, fj, mQ, mR, fk, mS, a6, mT, b3, fl, a7 int32
	var b4, fm, b5, b6, ak, b7, mU, mV, fn, mW, mX, fo, mY, mZ, m0, fp int32
	var fq, m1, m2, n, m3, b8, fr, m4, b9, m5, fs, m6, m7, m8, ft, m9 int32
	var B, fu, fv, a8, na, nb, nc, fw, nd, ne, nf, ng, fx, nh, ni, nj int32
	var nk, nl, az, fy, nm, nn, fz, no, h, np, nq, nr, ns, nt, nu, nv int32
	var nw, fA, nx, fB, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var q, nK, nL, ca, nM, nN, a9, nO, nP, C, fC, fD, ba, nQ, nR, nS int32
	var fE, nT, nU, nV, nW, fF, nX, nY, nZ, fG, n0, n1, D, fH, fI, bb int32
	var n2, n3, n4, fJ, n5, n6, n7, n8, fK, n9, oa, ob, oc, fL, od, bc int32
	var oe, fM, of, og, E, fN, fO, bd, oh, oi, oj, fP, ok, ol, om, on int32
	var fQ, oo, op, fR, oq, i, or, os, be, ot, ou, ov, fS, aA, fT, cb int32
	var fU, ow, bf, ox, cc, oy, fV, fW, bg, oz, oA, cd, fX, fY, oB, R int32
	var S int32
	var al, bh, fZ, ce, f0, f1, oC, oD, oE, oF, f2, f3, oG, cf, f4, f5 int64
	var f6, oH, oI, oJ, oK, oL, f7, oM, f8, f9, ga, gb, oN, oO, cg, gc int64
	var gd, ge, oP, gf, bi, gg, gh, gi, ch, oQ, T, Z, gj, gk, gl, gm int64
	var gn, gp, gq, ci, oR, U, aa int64
	var gr, oS, F, gs float64
	_, _, _, _, _, _ = gw, gL, g0, hh, h7, ln
	gt = m.G0
	f = gt - 16
	m.G0 = f
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	bh = al & -4294967296
	if bh != -532575944704 {
		goto as
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	gw = 8480040
	cj = o + 4
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if gx == 1 {
		goto at
	}
	gE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(gE-ab) <= 3 {
		goto au
	}
	cl = ab
av:
	cm = cl + 4
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cm
	if uint32(ab) <= uint32(cm) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = S + 16
	m.StepsLeft = b
	return R
ax:
	if uint64(al) <= 18446743536838639615 {
		goto ay
	}
	if bh == -493921239040 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cJ = hx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cJ
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cK = base.B2i32(uint32(hy) <= uint32(cJ))
	if cK == 0 {
		goto aA
	}
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cL != 0 {
		goto aC
	}
aD:
	bj = 1
O:
	if cK == 0 {
		goto aE
	}
aF:
	cO = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1304)))
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+1304)) = uint8(hE)
	m.StepsLeft = b - 1
	Fn1069(m, l0, 135, cO)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(cP < 2)|base.B2i32(cP == 3) == cO {
		goto aG
	}
aH:
	*(*uint8)(unsafe.Add(a, uint32(bk)+1304)) = uint8(hD)
	cd = l0
	fX = 0
	fY = f
aI:
	oB = *(*int32)(unsafe.Add(a, uint32(cd)+104))
	*(*int32)(unsafe.Add(a, uint32(cd)+104)) = oB - 1
	R = fX
	S = fY
	goto b
aJ:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(al) != 0 {
		goto aK
	}
	g0 = 8505038
	cv = e + 4
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if g1 == 1 {
		goto aL
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(g9-ad) <= 4 {
		goto aM
	}
	cy = ad
aN:
	cz = cy + 5
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cz
	if uint32(ad) <= uint32(cz) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if bh == -515396075520 {
		goto aJ
	}
	if bh != -489626271744 {
		goto ax
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	gv = Fn1448(m, l0, gu, base.I32_wrap_i64(al))
	a = m.M
	b = m.StepsLeft
	R = gv
	S = f
	goto b
o:
	R = aC
	S = f
	goto b
at:
	gy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(gy) < uint32(ab+4) {
		goto aP
	}
	ck = ab
aQ:
	gB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ck+gB))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gD + 4
	aC = 1
	goto o
aP:
	m.StepsLeft = b - 1
	gz = Fn1105(m, cj, 4)
	a = m.M
	b = m.StepsLeft
	if gz != 0 {
		gA = *(*int32)(unsafe.Add(a, uint32(o)+16))
		ck = gA
		goto aQ
	}
	aC = 0
	goto o
au:
	m.StepsLeft = b - 1
	gF = Fn1106(m, cj, 4)
	a = m.M
	b = m.StepsLeft
	if gF != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(o)+16))
		cl = gG
		goto av
	}
	aC = 0
	goto o
aw:
	cn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cn != 0 {
		goto aR
	}
	co = 2
aS:
	aB = ab<<1 + co
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(gI)
	gJ = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+4)) = uint16(gJ)
	gK = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(aB)+6)) = uint16(gK)
	aC = 1
	goto o
aR:
	co = cn
	goto aS
aK:
	gL = 8500503
	cp = e + 4
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if gM == 1 {
		goto aT
	}
	gT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(gT-ac) <= 3 {
		goto aU
	}
	cr = ac
aV:
	cs = cr + 4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cs
	if uint32(ac) <= uint32(cs) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = aE
	S = f
	goto b
aT:
	gN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(gN) < uint32(ac+4) {
		goto aX
	}
	cq = ac
aY:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cq+gQ))) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gS + 4
	aE = 1
	goto p
aX:
	m.StepsLeft = b - 1
	gO = Fn1105(m, cp, 4)
	a = m.M
	b = m.StepsLeft
	if gO != 0 {
		gP = *(*int32)(unsafe.Add(a, uint32(e)+16))
		cq = gP
		goto aY
	}
	aE = 0
	goto p
aU:
	m.StepsLeft = b - 1
	gU = Fn1106(m, cp, 4)
	a = m.M
	b = m.StepsLeft
	if gU != 0 {
		gV = *(*int32)(unsafe.Add(a, uint32(e)+16))
		cr = gV
		goto aV
	}
	aE = 0
	goto p
aW:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ct != 0 {
		goto aZ
	}
	cu = 2
a0:
	aD = ac<<1 + cu
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(aD)+2)) = uint16(gX)
	gY = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(gY)
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(gZ)
	aE = 1
	goto p
aZ:
	cu = ct
	goto a0
q:
	R = aF
	S = f
	goto b
aL:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(g2) < uint32(ad+5) {
		goto a1
	}
	cw = ad
a2:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = cw + g5
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(cx)+4)) = uint8(g6)
	g7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(cx))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g8 + 5
	aF = 1
	goto q
a1:
	m.StepsLeft = b - 1
	g3 = Fn1105(m, cv, 5)
	a = m.M
	b = m.StepsLeft
	if g3 != 0 {
		g4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
		cw = g4
		goto a2
	}
	aF = 0
	goto q
aM:
	m.StepsLeft = b - 1
	ha = Fn1106(m, cv, 5)
	a = m.M
	b = m.StepsLeft
	if ha != 0 {
		hb = *(*int32)(unsafe.Add(a, uint32(e)+16))
		cy = hb
		goto aN
	}
	aF = 0
	goto q
aO:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cA != 0 {
		goto a3
	}
	cB = 2
a4:
	am = ad<<1 + cB
	hc = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(hc)
	hd = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(hd)
	he = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(am)+4)) = uint16(he)
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(hf)
	hg = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(am)+8)) = uint16(hg)
	aF = 1
	goto q
a3:
	cB = cA
	goto a4
ay:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(al&9223372036854775807) <= 9218868437227405311)|base.B2i32(18446743528248705023 < uint64(al)) != 0 {
		m.StepsLeft = b - 1
		hw = Fn1798(m, l1, j)
		a = m.M
		b = m.StepsLeft
		R = hw
		S = f
		goto b
	}
	hh = 8480040
	cC = j + 4
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if hi == 1 {
		goto a5
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(hp-ae) <= 3 {
		goto a6
	}
	cE = ae
a7:
	cF = cE + 4
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cF
	if uint32(ae) <= uint32(cF) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = aH
	S = f
	goto b
a5:
	hj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(hj) < uint32(ae+4) {
		goto a9
	}
	cD = ae
ba:
	hm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cD+hm))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ho + 4
	aH = 1
	goto r
a9:
	m.StepsLeft = b - 1
	hk = Fn1105(m, cC, 4)
	a = m.M
	b = m.StepsLeft
	if hk != 0 {
		hl = *(*int32)(unsafe.Add(a, uint32(j)+16))
		cD = hl
		goto ba
	}
	aH = 0
	goto r
a6:
	m.StepsLeft = b - 1
	hq = Fn1106(m, cC, 4)
	a = m.M
	b = m.StepsLeft
	if hq != 0 {
		hr = *(*int32)(unsafe.Add(a, uint32(j)+16))
		cE = hr
		goto a7
	}
	aH = 0
	goto r
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cG != 0 {
		goto bb
	}
	cH = 2
bc:
	aG = ae<<1 + cH
	hs = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(hs)
	ht = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint16)(unsafe.Add(a, uint32(aG)+2)) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(aG)+4)) = uint16(hu)
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(aG)+6)) = uint16(hv)
	aH = 1
	goto r
bb:
	cH = cG
	goto bc
az:
	cI = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 699, cI, 1)
	a = m.M
	b = m.StepsLeft
	R = cI
	S = f
	goto b
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hF
	hG = m.G0
	af = hG - 16
	m.G0 = af
	hH = *(*int32)(unsafe.Add(a, uint32(aI)))
	cQ = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if hI == 25380776 {
		goto bd
	}
	G = aI
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+4)))
	if hJ&48 != 0 {
		goto bf
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if hK != 25437567 {
		goto bg
	}
	hL = *(*int32)(unsafe.Add(a, uint32(G&-1048576)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+672))
	hN = *(*int32)(unsafe.Add(a, uint32(cR)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hM == hO {
		goto bh
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+9)))
	if hP != 0 {
		V = 0
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if k == 0 {
		V = k
		goto g
	}
	bl = k & -1048576
	hQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hQ != 0 {
		V = k
		goto g
	}
	cT = bl - -64
	hR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT+int32(uint32(k)>>6)&16380-256)))))
	cU = int32(uint32(k) >> 3)
	if int32(uint32(hR)>>(uint(cU)%32))&1 != 0 {
		V = k
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)+8))))
	if hS != 0 {
		goto bi
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if hT == 1 {
		V = k
		goto g
	}
	cW = 1
	cX = cU&131071 + cW
	hU = 0
	hV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT+int32(uint32(cX)>>3)&32764-256)))))
	if int32(uint32(hV)>>(uint(cX)%32))&cW == hU {
		V = k
		goto g
	}
	m.StepsLeft = b - 1
	Fn3593(m, k)
	a = m.M
	b = m.StepsLeft
	V = k
g:
	s = V
s:
	if s != 0 {
		goto bj
	}
bk:
	bm = 0
	if s == bm {
		W = bm
		goto E
	}
	hW = *(*int32)(unsafe.Add(a, uint32(s)))
	cY = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hX != 25380776 {
		W = bm
		goto E
	}
	aJ = s
	cZ = cY
bl:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	an = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(an)+792))
	*(*int32)(unsafe.Add(a, uint32(an)+792)) = hY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = an
	hZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[14])))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+1504))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(aJ) | -498216206336
	h3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h5)+20))
	if c0 != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	h7 = Fn7011(m, l0, aJ, h2, af+8)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	aK = h8
	bo = h9
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bn
	if bn != 0 {
		goto bp
	}
	c1 = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c1
	if aK == 0 {
		W = bo
		goto E
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aK)+792))
	*(*int32)(unsafe.Add(a, uint32(aK)+792)) = ib - 1
	W = bo
E:
	m.G0 = af + 16
	if W != 0 {
		goto br
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = ig + 1
	l = f + 12
	ih = m.G0
	aL = ih - 16
	m.G0 = aL
	ii = *(*int32)(unsafe.Add(a, uint32(l)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(c6)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik == 25358736 {
		goto bs
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+4)))
	if il&48 != 0 {
		goto bt
	}
	bp = 0
	m.StepsLeft = b - 1
	im = Fn5065(m, l0, l, aL+12)
	a = m.M
	b = m.StepsLeft
	if im == bp {
		br = bp
		goto Q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if c7 != 2 {
		bq = c7
		goto F
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 469, 0)
	a = m.M
	b = m.StepsLeft
	br = bp
Q:
	m.G0 = aL + 16
	if br == 0 {
		cc = 0
		goto R
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if in == 1 {
		goto bu
	}
	mg = m.G0
	d = mg - 176
	m.G0 = d
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if a0 == 0 {
		goto S
	}
	bV = eH
	eJ = a0 << 2
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if mh != eI {
		goto bw
	}
	eM = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 88, eM, 1)
	a = m.M
	b = m.StepsLeft
	cb = eM
T:
	m.G0 = d + 176
	cc = cb
R:
	oy = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = oy - 1
	fV = l0
	fW = cc
	bg = f
bx:
	oz = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oA
	cd = fV
	fX = fW
	fY = bg
	goto aI
aA:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(hz) < uint32(f) {
		goto P
	}
	goto aB
aC:
	cM = 2
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cN = *(*int32)(unsafe.Add(a, uint32(hA)+568))
	if cN == 0 {
		bj = cM
		goto O
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cL)+296))
	if hB != cN {
		bj = cM
		goto O
	}
	goto aD
aE:
	hC = *(*int32)(unsafe.Add(a, uint32(l0+92+bj<<2)))
	if uint32(hC) < uint32(f) {
		goto P
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto aH
bd:
	aJ = aI
	cZ = cQ
	goto bl
bf:
	s = G
	goto s
bg:
	s = G
	goto s
bh:
	s = G
	goto s
bi:
	m.StepsLeft = b - 1
	Fn3537(m, k)
	a = m.M
	b = m.StepsLeft
	s = k
	goto s
bj:
	if G != s {
		G = s
		goto be
	}
	goto bk
bm:
	h6 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if h6 != 0 {
		aK = an
		bo = 0
		goto bo
	}
	goto bn
bp:
	ia = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	c1 = ia
	goto bq
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ic&16 != 0 {
		c4 = W
		goto U
	}
	id = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.StepsLeft = b - 1
	c3 = Fn5955(m, W, id)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		c4 = c3
		goto U
	}
	c5 = 0
by:
	fV = l0
	fW = c5
	bg = f
	goto bx
U:
	m.StepsLeft = b - 1
	ie = Fn1104(m, c2, c4)
	a = m.M
	b = m.StepsLeft
	c5 = ie
	goto by
F:
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(base.B2i32(bq == 0))
	br = 1
	goto Q
bs:
	bq = 0
	goto F
bt:
	bq = 1
	goto F
bu:
	io = m.G0
	c = io - 160
	m.G0 = c
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if aM == 0 {
		goto V
	}
	da = aM << 2
	bs = c8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ip != c9 {
		goto bA
	}
	dd = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 88, dd, 1)
	a = m.M
	b = m.StepsLeft
	bU = dd
W:
	m.G0 = c + 160
	cc = bU
	goto R
bB:
	eG = 0
	me = m.G0
	aZ = me - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eG
	m.StepsLeft = b - 1
	mf = Fn10873(m, 8584077, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = mf
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iq = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if iq == aM {
		goto bC
	}
	dt = c8
	du = aM
bD:
	*(*int32)(unsafe.Add(a, uint32(dt+du<<2))) = c9
	iA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = iA + dv
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = t + 4
	dx = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if iB == dv {
		goto bE
	}
	if aP == dx {
		goto bF
	}
	dz = aP
bG:
	iI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	iJ = 91
	*(*uint16)(unsafe.Add(a, uint32(iI+dz<<1))) = uint16(iJ)
bH:
	iK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = iK + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	iL = *(*int32)(unsafe.Add(a, uint32(dA)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	if iN == 25358736 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	m.StepsLeft = b - 1
	iQ = Fn1138(m, l0, l, c+80)
	a = m.M
	b = m.StepsLeft
	if iQ == 0 {
		goto c
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if 4294967296 <= uint64(fZ) {
		goto bJ
	}
	aQ = base.I32_wrap_i64(fZ)
bK:
	if aQ != 0 {
		goto bL
	}
bM:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	ey = z + 4
	ez = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	lT = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if lT == 1 {
		goto bN
	}
	if aY == ez {
		goto bO
	}
	eB = aY
bP:
	l3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l4 = 93
	*(*uint16)(unsafe.Add(a, uint32(l3+eB<<1))) = uint16(l4)
bQ:
	l5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l5 + eC
	bT = eC
X:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if eF == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = eF - 1
	bU = bT
	goto W
bA:
	db = 4
	dc = da - db
	if dc != 0 {
		da = dc
		bs = bs + db
		goto bz
	}
	goto V
bC:
	H = l2 + 32
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ao == l2+48 {
		ap = 16
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aN == 0 {
		goto bR
	}
	if 268435455 < uint32(aN) {
		goto bS
	}
	bt = 1
	de = 3
	df = aN << (uint(de) % 32)
	ap = aN<<(uint(bt)%32) | base.B2i32(uint32(de) < uint32(bt<<(uint(0-base.I32_clz(df-bt))%32)-df))
Y:
	if l2+48 == ao {
		goto bT
	}
	dm = ap << 2
	m.StepsLeft = b - 1
	dn = Fn1064(m, ao, dm)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		dq = dn
		goto Z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if bx&1 == 0 {
		goto bU
	}
	do = bx & -2
	ix = *(*int32)(unsafe.Add(a, uint32(do)+112))
	m.StepsLeft = b - 1
	dp = Fn5610(m, ix, 2, dm, ao, do)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		dq = dp
		goto Z
	}
	ag = 0
h:
	if ag == 0 {
		goto bV
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	dt = iz
	du = iy
	goto bD
bS:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if bu&1 != 0 {
		goto bW
	}
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+74)) = uint8(ir)
	ag = 0
	goto h
bR:
	ap = 1
	goto Y
bW:
	m.StepsLeft = b - 1
	Fn6732(m, bu&-2)
	a = m.M
	b = m.StepsLeft
	ag = 0
	goto h
aa:
	ag = ds
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dr
	ds = 1
	goto aa
bT:
	dg = ap << 2
	m.StepsLeft = b - 1
	dh = Fn1061(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto bX
	}
	bw = dh
	dk = ao
bY:
	iv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dl = iv << 2
	if dl != 0 {
		goto bZ
	}
b0:
	dr = bw
	goto ab
bX:
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if bv&1 == 0 {
		goto b1
	}
	aO = 0
	di = bv & -2
	it = *(*int32)(unsafe.Add(a, uint32(di)+112))
	m.StepsLeft = b - 1
	dj = Fn5610(m, it, aO, dg, aO, di)
	a = m.M
	b = m.StepsLeft
	if dj == aO {
		ds = aO
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bw = dj
	dk = iu
	goto bY
b1:
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+73)) = uint8(is)
	ag = 0
	goto h
bZ:
	base.MemoryCopy(m, bw, dk, dl)
	goto b0
Z:
	dr = dq
	goto ab
bU:
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(bx)+73)) = uint8(iw)
	ag = 0
	goto h
bV:
	bU = 0
	goto W
c:
	bT = 0
	goto X
bE:
	if aP == dx {
		goto b2
	}
	dy = aP
b3:
	iE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	iF = 91
	*(*uint8)(unsafe.Add(a, uint32(dy+iE))) = uint8(iF)
	goto bH
b2:
	m.StepsLeft = b - 1
	iC = Fn1105(m, dw, 1)
	a = m.M
	b = m.StepsLeft
	if iC == 0 {
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dy = iD
	goto b3
bF:
	m.StepsLeft = b - 1
	iG = Fn1106(m, dw, 1)
	a = m.M
	b = m.StepsLeft
	if iG == 0 {
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dz = iH
	goto bG
d:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(mc))) = md
	goto c
t:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mb
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(l8))) = l9
	goto t
i:
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eD = l6
	eE = l7
	goto ac
bI:
	iO = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(iO-4)))
	aQ = iP
	goto bK
bJ:
	if l0 != 0 {
		goto b4
	}
b5:
	bT = 0
	goto X
b4:
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iR + dB
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iS - dB
	goto b5
bL:
	iT = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	m.StepsLeft = b - 1
	iU = Fn1540(m, l2, iT)
	a = m.M
	b = m.StepsLeft
	if iU == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	L = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iV
	dC = l0 + 56
	ah = l0 + 12
	dD = 24
	by = l0 + dD
	aR = c + 88
	dE = c + 100
	dF = c + 128
	aq = c + 152
	aS = c + 40
	r = c + dD
	u = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if iW != 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	iY = Fn1179(m, l0, l, u, r)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		goto d
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+88)))
	if iZ == 0 {
		goto b9
	}
ca:
	gj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	gk = int64(uint64(gj+523986010112) >> 32)
	if 9 < uint64(gk) {
		goto j
	}
	switch base.I32_wrap_i64(gk) - 1 {
	case 0, 1, 2, 4, 6, 7:
		goto j
	default:
	case 5:
		goto cb
	}
G:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	ln = 8480040
	en = p + 4
	ai = *(*int32)(unsafe.Add(a, uint32(p)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if lo == 1 {
		goto cc
	}
	lv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(lv-ai) <= 3 {
		goto cd
	}
	ep = ai
ce:
	eq = ep + 4
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = eq
	if uint32(ai) <= uint32(eq) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	m.StepsLeft = b - 1
	lQ = Fn1540(m, l2, lP-1)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lS
	if lQ == 0 {
		goto c
	}
	goto bM
b7:
	m.StepsLeft = b - 1
	iX = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if iX == 0 {
		goto d
	}
	goto b8
ad:
	if uint32(u) < uint32(aQ-1) {
		goto ch
	}
ci:
	ex = u + 1
	if aQ != ex {
		u = ex
		goto b6
	}
	goto cg
j:
	m.StepsLeft = b - 1
	lC = Fn1450(m, l0, r, l2)
	a = m.M
	b = m.StepsLeft
	if lC == 0 {
		goto d
	}
	goto ad
cb:
	bR = base.I32_wrap_i64(gj)
	ek = *(*int32)(unsafe.Add(a, uint32(bR)))
	lh = *(*int32)(unsafe.Add(a, uint32(ek)))
	bS = *(*int32)(unsafe.Add(a, uint32(lh)))
	if base.B2i32(bS == 25515568)|base.B2i32(bS == 25515592) != 0 {
		goto G
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+4)))
	if li&48 == 0 {
		goto cj
	}
	em = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if em == 0 {
		goto j
	}
	lm = *(*int32)(unsafe.Add(a, uint32(em)+28))
	if lm == 0 {
		goto j
	}
	goto G
u:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lg
	goto t
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i0
	ce = *(*int64)(unsafe.Add(a, uint32(c)+24))
	f0 = ce & -4294967296
	if f0|4294967296 == -493921239040 {
		goto ck
	}
cl:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aU == 0 {
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	j1 = *(*int32)(unsafe.Add(a, uint32(dY)))
	bI = *(*int32)(unsafe.Add(a, uint32(j1)))
	if base.B2i32(bI == 25515568)|base.B2i32(bI == 25515592) != 0 {
		goto ae
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+4)))
	if j2&48 == 0 {
		goto cm
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if d0 == 0 {
		goto v
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(d0)+28))
	if j6 == 0 {
		goto v
	}
ae:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if d1 == 0 {
		goto cn
	}
	d9 = d1
co:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ea = c + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ko
	f7 = base.I64_extend_i32_u(d9) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f7
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	eb = c + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eb
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	f8 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = oM | f8
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ea
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 144
	if f9 == 0 {
		goto cp
	}
	ga = f9 | f8
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eb
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dE
	gb = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = gb
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gb
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dC
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f7
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kp
	oN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = oN
	aw = c + 80
	kq = *(*int32)(unsafe.Add(a, uint32(aw)))
	oO = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(kq-16))) = oO
	kr = *(*int32)(unsafe.Add(a, uint32(aw)))
	cg = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(kr-8))) = cg
	if cg&-4294967296 != -498216206336 {
		goto H
	}
	bO = base.I32_wrap_i64(cg)
	ks = *(*int32)(unsafe.Add(a, uint32(bO)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+6)))
	if kv&2 == 0 {
		goto H
	}
	gc = *(*int64)(unsafe.Add(a, uint32(aS)))
	if gc&-4294967296 != -498216206336 {
		goto k
	}
	bP = base.I32_wrap_i64(gc)
	kw = *(*int32)(unsafe.Add(a, uint32(bP)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ed = *(*int32)(unsafe.Add(a, uint32(kx)))
	if base.B2i32(ed != 25515568)&base.B2i32(ed != 25515592) != 0 {
		goto k
	}
	gd = *(*int64)(unsafe.Add(a, uint32(bP+16)))
	if gd&96 != 0 {
		goto k
	}
	ee = base.I32_wrap_i64(gd)
	if ee&128|base.B2i32(ee&7 == 6) != 0 {
		goto k
	}
	ge = int64(*(*uint32)(unsafe.Add(a, uint32(bP+32))))
	if ge == 0 {
		goto k
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ge))+8)))
	if ky&14 == 0 {
		goto H
	}
k:
	kz = *(*int32)(unsafe.Add(a, uint32(aw)))
	kA = *(*int32)(unsafe.Add(a, uint32(bO+56)))
	ef = *(*int32)(unsafe.Add(a, uint32(kA)+840))
	if ef != 0 {
		goto cr
	}
	eg = bO
cs:
	*(*int64)(unsafe.Add(a, uint32(kz-8))) = base.I64_extend_i32_u(eg) | -498216206336
H:
	m.StepsLeft = b - 1
	eh = Fn5155(m, l0, aw, 0, ec)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		goto ct
	}
cu:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(c)+144))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kJ
	if eh == 0 {
		goto t
	}
v:
	gf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if gf&-4294967296 == -498216206336 {
		goto cv
	}
cw:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+68))
	le = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ld))) = le
	goto ca
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = -523986010112
	i1 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = i1
	if f0 == -498216206336 {
		goto cx
	}
	if ce&-17179869184 == -532575944704 {
		goto cy
	}
	m.StepsLeft = b - 1
	i3 = Fn6871(m, l0, r)
	a = m.M
	b = m.StepsLeft
	aT = i3
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	i4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i4
	if aT == 0 {
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[14])))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+1824))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dG = *(*int32)(unsafe.Add(a, uint32(jb)+20))
	if dG != 0 {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	jc = Fn6978(m, l0, aS, r, aR, aq)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	je = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	if jc != 0 {
		goto af
	}
	goto i
cx:
	aT = base.I32_wrap_i64(ce)
	goto cz
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(c))) = 8529440
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	eD = ah
	eE = i2
	goto ac
af:
	f1 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	if f1&-4294967296 != -498216206336 {
		goto w
	}
	bz = base.I32_wrap_i64(f1)
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	ji = *(*int32)(unsafe.Add(a, uint32(dI)))
	bA = *(*int32)(unsafe.Add(a, uint32(ji)))
	if base.B2i32(bA == 25515568)|base.B2i32(bA == 25515592) != 0 {
		goto ag
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+4)))
	if jj&48 == 0 {
		goto cC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dK == 0 {
		goto w
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dK)+28))
	if jn == 0 {
		goto w
	}
ag:
	jo = m.G0
	N = jo - 32
	m.G0 = N
	if uint32(u) <= 255 {
		goto cD
	}
	m.StepsLeft = b - 1
	js = Fn622(m, N, u)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1312)))
	bB = js - N
	if uint32(bB) <= 8 {
		goto cE
	}
	if dL != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	jC = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	v = jC
I:
	if v != 0 {
		goto cG
	}
	X = 0
x:
	m.G0 = N + 32
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	if X == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jF
	f2 = base.I64_extend_i32_u(X) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f2
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dE
	f3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f3
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dC
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f2
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jG
	at = c + 80
	jH = *(*int32)(unsafe.Add(a, uint32(at)))
	oG = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(jH-16))) = oG
	jI = *(*int32)(unsafe.Add(a, uint32(at)))
	cf = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(jI-8))) = cf
	if cf&-4294967296 != -498216206336 {
		goto J
	}
	bG = base.I32_wrap_i64(cf)
	jJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+6)))
	if jM&2 == 0 {
		goto J
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(aq)))
	if f4&-4294967296 != -498216206336 {
		goto l
	}
	bH = base.I32_wrap_i64(f4)
	jN = *(*int32)(unsafe.Add(a, uint32(bH)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	dT = *(*int32)(unsafe.Add(a, uint32(jO)))
	if base.B2i32(dT != 25515568)&base.B2i32(dT != 25515592) != 0 {
		goto l
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(bH+16)))
	if f5&96 != 0 {
		goto l
	}
	dU = base.I32_wrap_i64(f5)
	if dU&128|base.B2i32(dU&7 == 6) != 0 {
		goto l
	}
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(bH+32))))
	if f6 == 0 {
		goto l
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(f6))+8)))
	if jP&14 == 0 {
		goto J
	}
l:
	jQ = *(*int32)(unsafe.Add(a, uint32(at)))
	jR = *(*int32)(unsafe.Add(a, uint32(bG+56)))
	dV = *(*int32)(unsafe.Add(a, uint32(jR)+840))
	if dV != 0 {
		goto cH
	}
	dW = bG
cI:
	*(*int64)(unsafe.Add(a, uint32(jQ-8))) = base.I64_extend_i32_u(dW) | -498216206336
J:
	m.StepsLeft = b - 1
	dX = Fn5155(m, l0, at, 0, dS)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		goto cJ
	}
cK:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	if dX == 0 {
		goto i
	}
w:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j0
	goto cl
cL:
	m.StepsLeft = b - 1
	jf = m.T0[dH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aS, r, aR, aq)
	a = m.M
	b = m.StepsLeft
	jg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	if jf == 0 {
		goto i
	}
	goto af
cA:
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	if dH != 0 {
		goto cL
	}
	goto cB
cC:
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+132))
	m.StepsLeft = b - 1
	jm = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, dJ, bz)
	a = m.M
	b = m.StepsLeft
	if jm != 0 {
		goto ag
	}
	goto w
cD:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[15])))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+u<<2)+uint32(_consts[16])))
	X = jr
	goto x
cG:
	jE = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(jE))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bB
	oD = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = oF
	X = v
	goto x
cM:
	jD = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(jD))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bB
	oC = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = oC
	X = O
	goto x
cE:
	if dL != 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	jx = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	O = jx
K:
	if O != 0 {
		goto cM
	}
	X = 0
	goto x
cN:
	bC = I + 1448
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jt = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	dM = bD + 24
	if !(uint32(dM) <= uint32(jt)) {
		m.StepsLeft = b - 1
		jw = Fn3395(m, l0, 2, 44, 16, bC)
		a = m.M
		b = m.StepsLeft
		O = jw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC | 2
	ju = *(*int32)(unsafe.Add(a, uint32(I)+1464))
	dN = ju + 1
	*(*int32)(unsafe.Add(a, uint32(I)+1464)) = dN
	dO = bD + 8
	if dN != 200 {
		O = dO
		goto K
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ar)+156))
	*(*int32)(unsafe.Add(a, uint32(I)+1456)) = jv
	*(*int32)(unsafe.Add(a, uint32(ar)+156)) = bC
	O = dO
	goto K
cF:
	bE = I + 1448
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jy = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	dP = bF + 40
	if !(uint32(dP) <= uint32(jy)) {
		m.StepsLeft = b - 1
		jB = Fn3395(m, l0, 2, 43, 32, bE)
		a = m.M
		b = m.StepsLeft
		v = jB
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dP
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE | 2
	jz = *(*int32)(unsafe.Add(a, uint32(I)+1464))
	dQ = jz + 1
	*(*int32)(unsafe.Add(a, uint32(I)+1464)) = dQ
	dR = bF + 8
	if dQ != 200 {
		v = dR
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(as)+156))
	*(*int32)(unsafe.Add(a, uint32(I)+1456)) = jA
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = bE
	v = dR
	goto I
cH:
	dW = dV
	goto cI
cJ:
	jS = *(*int32)(unsafe.Add(a, uint32(at)))
	oH = *(*int64)(unsafe.Add(a, uint32(jS-16)))
	*(*int64)(unsafe.Add(a, uint32(r))) = oH
	goto cK
cm:
	dZ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+132))
	m.StepsLeft = b - 1
	j5 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, dZ, aU)
	a = m.M
	b = m.StepsLeft
	if j5 != 0 {
		goto ae
	}
	goto v
cn:
	j7 = m.G0
	P = j7 - 32
	m.G0 = P
	if uint32(u) <= 255 {
		goto cO
	}
	m.StepsLeft = b - 1
	kb = Fn622(m, P, u)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1312)))
	bJ = kb - P
	if uint32(bJ) <= 8 {
		goto cP
	}
	if d2 != 0 {
		goto cQ
	}
	m.StepsLeft = b - 1
	kl = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	w = kl
L:
	if w != 0 {
		goto cR
	}
	Y = 0
y:
	m.G0 = P + 32
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	if Y == 0 {
		goto t
	}
	d9 = Y
	goto co
cO:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[15])))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+u<<2)+uint32(_consts[16])))
	Y = ka
	goto y
cR:
	kn = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(kn))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bJ
	oJ = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = oL
	Y = w
	goto y
cS:
	km = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q))), uint32(km))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bJ
	oI = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = oI
	Y = Q
	goto y
cP:
	if d2 != 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	kg = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	Q = kg
M:
	if Q != 0 {
		goto cS
	}
	Y = 0
	goto y
cT:
	bK = J + 1448
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	kc = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	d3 = bL + 24
	if !(uint32(d3) <= uint32(kc)) {
		m.StepsLeft = b - 1
		kf = Fn3395(m, l0, 2, 44, 16, bK)
		a = m.M
		b = m.StepsLeft
		Q = kf
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = d3
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK | 2
	kd = *(*int32)(unsafe.Add(a, uint32(J)+1464))
	d4 = kd + 1
	*(*int32)(unsafe.Add(a, uint32(J)+1464)) = d4
	d5 = bL + 8
	if d4 != 200 {
		Q = d5
		goto M
	}
	ke = *(*int32)(unsafe.Add(a, uint32(au)+156))
	*(*int32)(unsafe.Add(a, uint32(J)+1456)) = ke
	*(*int32)(unsafe.Add(a, uint32(au)+156)) = bK
	Q = d5
	goto M
cQ:
	bM = J + 1448
	av = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	kh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	d6 = bN + 40
	if !(uint32(d6) <= uint32(kh)) {
		m.StepsLeft = b - 1
		kk = Fn3395(m, l0, 2, 43, 32, bM)
		a = m.M
		b = m.StepsLeft
		w = kk
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM | 2
	ki = *(*int32)(unsafe.Add(a, uint32(J)+1464))
	d7 = ki + 1
	*(*int32)(unsafe.Add(a, uint32(J)+1464)) = d7
	d8 = bN + 8
	if d7 != 200 {
		w = d8
		goto L
	}
	kj = *(*int32)(unsafe.Add(a, uint32(av)+156))
	*(*int32)(unsafe.Add(a, uint32(J)+1456)) = kj
	*(*int32)(unsafe.Add(a, uint32(av)+156)) = bM
	w = d8
	goto L
cp:
	ga = -532575944704
	goto cq
cr:
	eg = ef
	goto cs
ct:
	kB = *(*int32)(unsafe.Add(a, uint32(aw)))
	oP = *(*int64)(unsafe.Add(a, uint32(kB-16)))
	*(*int64)(unsafe.Add(a, uint32(r))) = oP
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ah
	*(*uint32)(unsafe.Add(a, uint32(c)+88)) = uint32(gf)
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kK
	m.StepsLeft = b - 1
	kL = Fn1120(m, l0, aR, c+48)
	a = m.M
	b = m.StepsLeft
	if kL == 0 {
		goto u
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	switch kM - 2 {
	case 0:
		goto cU
	case 1:
		goto cV
	case 2, 14:
		goto cW
	default:
	}
z:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(lb))) = lc
	goto cw
cW:
	m.StepsLeft = b - 1
	la = Fn6883(m, l0, aR, r)
	a = m.M
	b = m.StepsLeft
	if la == 0 {
		goto u
	}
	goto z
cV:
	kO = m.G0
	g = kO - 16
	m.G0 = g
	ch = *(*int64)(unsafe.Add(a, uint32(r)))
	if ch&-4294967296 == -498216206336 {
		goto cX
	}
	T = ch
cY:
	Z = T & -4294967296
	if Z != -541165879296 {
		goto cZ
	}
	m.StepsLeft = b - 1
	kT = Fn1778(m, l0, base.I32_wrap_i64(T), 0)
	a = m.M
	b = m.StepsLeft
	x = kT
e:
	m.G0 = g + 16
	if x == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(x) | -489626271744
	goto z
cU:
	bi = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if uint64(bi) <= 18446743536838639615 {
		goto c0
	}
	m.StepsLeft = b - 1
	kN = Fn1672(m, l0, r, c+144)
	a = m.M
	b = m.StepsLeft
	if kN == 0 {
		goto u
	}
	oS = *(*float64)(unsafe.Add(a, uint32(c)+144))
	F = oS
c1:
	bQ = 0
	gg = base.I64_reinterpret_f64(F)
	gh = gg & 9223372036854775807
	gi = 9218868437227405312
	if base.B2i32(base.F64_ge(F, float64(-2.147483648e+09)) == bQ)|(base.B2i32(gg == int64(-9223372036854775807-1))|base.B2i32(gh == gi)|base.B2i32(uint64(gi) < uint64(gh)))|(base.B2i32(base.F64_le(F, float64(2.147483647e+09)) == bQ)|base.F64_ne(F, base.F64_trunc(F))) == bQ {
		goto c2
	}
	if base.F64_ne(F, F) != 0 {
		goto c3
	}
	gs = F
c4:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = gs
	goto z
c0:
	if uint64(bi) < 18446743528248705024 {
		goto c5
	}
	gr = base.F64_convert_i32_s(base.I32_wrap_i64(bi))
c6:
	F = gr
	goto c1
c5:
	gr = base.F64_reinterpret_i64(bi)
	goto c6
c2:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(F)) | -541165879296
	goto z
c3:
	gs = math.Float64frombits(uint64(0x7ff8000000000000))
	goto c4
c7:
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[14])))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+1300))
	x = k9
	goto e
c8:
	k5 = *(*int32)(unsafe.Add(a, uint32(g)))
	k6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k6
	x = 0
	goto e
cX:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kP
	m.StepsLeft = b - 1
	kQ = Fn6869(m, l0, 3, g+8)
	a = m.M
	b = m.StepsLeft
	if kQ == 0 {
		goto c8
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(g)))
	kS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kS
	T = oQ
	goto cY
c9:
	if uint64(T) <= 18446743528248705023 {
		goto da
	}
	if Z <= -493921239041 {
		goto db
	}
	if Z != -493921239040 {
		goto dc
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(T)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kY
	m.StepsLeft = b - 1
	kZ = Fn5390(m, l0, g+8, 10)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int32)(unsafe.Add(a, uint32(g)))
	k1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k1
	x = kZ
	goto e
cZ:
	if Z != -489626271744 {
		goto c9
	}
	x = base.I32_wrap_i64(T)
	goto e
da:
	m.StepsLeft = b - 1
	kU = Fn1790(m, l0, base.F64_reinterpret_i64(T), 10)
	a = m.M
	b = m.StepsLeft
	x = kU
	goto e
ah:
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[14])))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+2112))
	x = k4
	goto e
db:
	if Z == -532575944704 {
		goto c7
	}
	if Z != -515396075520 {
		goto ah
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[14])))
	if base.I32_wrap_i64(T) != 0 {
		goto dd
	}
	ei = 544
de:
	kX = *(*int32)(unsafe.Add(a, uint32(kW+ei)))
	x = kX
	goto e
dd:
	ei = 1876
	goto de
dc:
	if Z != -485331304448 {
		goto ah
	}
	ej = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ej)
	a = m.M
	b = m.StepsLeft
	x = ej
	goto e
cj:
	el = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(el)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+132))
	m.StepsLeft = b - 1
	ll = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, el, bR)
	a = m.M
	b = m.StepsLeft
	if ll != 0 {
		goto G
	}
	goto j
A:
	if aW == 0 {
		goto d
	}
	goto ad
cc:
	lp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(lp) < uint32(ai+4) {
		goto df
	}
	eo = ai
dg:
	ls = *(*int32)(unsafe.Add(a, uint32(p)+12))
	lt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(eo+ls))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = lu + 4
	aW = 1
	goto A
df:
	m.StepsLeft = b - 1
	lq = Fn1105(m, en, 4)
	a = m.M
	b = m.StepsLeft
	if lq != 0 {
		lr = *(*int32)(unsafe.Add(a, uint32(p)+16))
		eo = lr
		goto dg
	}
	aW = 0
	goto A
cd:
	m.StepsLeft = b - 1
	lw = Fn1106(m, en, 4)
	a = m.M
	b = m.StepsLeft
	if lw != 0 {
		lx = *(*int32)(unsafe.Add(a, uint32(p)+16))
		ep = lx
		goto ce
	}
	aW = 0
	goto A
cf:
	er = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if er != 0 {
		goto dh
	}
	es = 2
di:
	aV = ai<<1 + es
	ly = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(ly)
	lz = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint16)(unsafe.Add(a, uint32(aV)+2)) = uint16(lz)
	lA = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(aV)+4)) = uint16(lA)
	lB = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(aV)+6)) = uint16(lB)
	aW = 1
	goto A
dh:
	es = er
	goto di
ch:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	et = y + 4
	eu = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	lD = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if lD == 1 {
		goto dj
	}
	if aX == eu {
		goto dk
	}
	ew = aX
dl:
	lK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lL = 44
	*(*uint16)(unsafe.Add(a, uint32(lK+ew<<1))) = uint16(lL)
dm:
	lM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = lM + 1
	lN = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	m.StepsLeft = b - 1
	lO = Fn1540(m, l2, lN)
	a = m.M
	b = m.StepsLeft
	if lO == 0 {
		goto d
	}
	goto ci
dj:
	if aX == eu {
		goto dn
	}
	ev = aX
do:
	lG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lH = 44
	*(*uint8)(unsafe.Add(a, uint32(ev+lG))) = uint8(lH)
	goto dm
dn:
	m.StepsLeft = b - 1
	lE = Fn1105(m, et, 1)
	a = m.M
	b = m.StepsLeft
	if lE == 0 {
		goto d
	}
	lF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ev = lF
	goto do
dk:
	m.StepsLeft = b - 1
	lI = Fn1106(m, et, 1)
	a = m.M
	b = m.StepsLeft
	if lI == 0 {
		goto d
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ew = lJ
	goto dl
bN:
	if aY == ez {
		goto dp
	}
	eA = aY
dq:
	lW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lX = 93
	*(*uint8)(unsafe.Add(a, uint32(eA+lW))) = uint8(lX)
	goto bQ
dp:
	m.StepsLeft = b - 1
	lU = Fn1105(m, ey, 1)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eA = lV
	goto dq
bO:
	m.StepsLeft = b - 1
	lY = Fn1106(m, ey, 1)
	a = m.M
	b = m.StepsLeft
	if lY == 0 {
		goto c
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eB = lZ
	goto bP
dr:
	fU = 0
	ow = m.G0
	bf = ow - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(bf))) = fU
	m.StepsLeft = b - 1
	ox = Fn10873(m, 8584077, bf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ox
	base.Wasm_trap_unreachable()
	for {
	}
S:
	mi = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if mi == a0 {
		goto ds
	}
	e2 = a0
	e3 = eH
dt:
	*(*int32)(unsafe.Add(a, uint32(e3+e2<<2))) = eI
	ms = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = ms + e4
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = A + 4
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if mt == e4 {
		goto du
	}
	if e6 == a3 {
		goto dv
	}
	e8 = a3
dw:
	mA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	mB = 123
	*(*uint16)(unsafe.Add(a, uint32(mA+e8<<1))) = uint16(mB)
dx:
	mC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = mC + 1
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(b1)
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if a4 == b1 {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	mD = *(*int32)(unsafe.Add(a, uint32(e9)))
	b2 = *(*int32)(unsafe.Add(a, uint32(mD)))
	if base.B2i32(b2 == 25515568)|base.B2i32(b2 == 25515592) != 0 {
		goto B
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+4)))
	if mE&48 == 0 {
		goto dy
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if fb == 0 {
		goto ai
	}
	mI = *(*int32)(unsafe.Add(a, uint32(fb)+28))
	if mI != 0 {
		goto B
	}
ai:
	mJ = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	a6 = mJ
dz:
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 88 | 4
	gm = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = gm
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = gm
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 25361336
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = mT
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if b3 == 0 {
		goto N
	}
	fl = d + 120
	a7 = d + 112
	b4 = d + 104
	fm = 0
	b5 = fm
	b6 = fm
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = b5
	b7 = b5 << 2
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if mU == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	mV = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if mV != 0 {
		goto aj
	}
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 25361336
	or = *(*int32)(unsafe.Add(a, uint32(d)+92))
	os = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(or))) = os
	be = i
dC:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if ot == 0 {
		aA = be
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25358724
	ou = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ov
	fS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fS == d+36 {
		aA = be
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
	aA = be
C:
	fT = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if fT == 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = fT - 1
	cb = aA
	goto T
bw:
	eK = 4
	eL = eJ - eK
	if eL != 0 {
		bV = bV + eK
		eJ = eL
		goto bv
	}
	goto S
ds:
	K = l2 + 32
	ax = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ax == l2+48 {
		ay = 16
		goto ak
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if a1 == 0 {
		goto dD
	}
	if 268435455 < uint32(a1) {
		goto dE
	}
	bW = 1
	eN = 3
	eO = a1 << (uint(eN) % 32)
	ay = a1<<(uint(bW)%32) | base.B2i32(uint32(eN) < uint32(bW<<(uint(0-base.I32_clz(eO-bW))%32)-eO))
ak:
	if l2+48 == ax {
		goto dF
	}
	eV = ay << 2
	m.StepsLeft = b - 1
	eW = Fn1064(m, ax, eV)
	a = m.M
	b = m.StepsLeft
	if eW != 0 {
		eZ = eW
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b0&1 == 0 {
		goto dG
	}
	eX = b0 & -2
	mp = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	m.StepsLeft = b - 1
	eY = Fn5610(m, mp, 2, eV, ax, eX)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		eZ = eY
		goto al
	}
	aj = 0
m:
	if aj == 0 {
		goto dH
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	mr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e2 = mq
	e3 = mr
	goto dt
dE:
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if bX&1 != 0 {
		goto dI
	}
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+74)) = uint8(mj)
	aj = 0
	goto m
dD:
	ay = 1
	goto ak
dI:
	m.StepsLeft = b - 1
	Fn6732(m, bX&-2)
	a = m.M
	b = m.StepsLeft
	aj = 0
	goto m
am:
	aj = e1
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e0
	e1 = 1
	goto am
dF:
	eP = ay << 2
	m.StepsLeft = b - 1
	eQ = Fn1061(m, eP)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		goto dJ
	}
	bZ = eQ
	eT = ax
dK:
	mn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eU = mn << 2
	if eU != 0 {
		goto dL
	}
dM:
	e0 = bZ
	goto an
dJ:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY&1 == 0 {
		goto dN
	}
	a2 = 0
	eR = bY & -2
	ml = *(*int32)(unsafe.Add(a, uint32(eR)+112))
	m.StepsLeft = b - 1
	eS = Fn5610(m, ml, a2, eP, a2, eR)
	a = m.M
	b = m.StepsLeft
	if eS == a2 {
		e1 = a2
		goto am
	}
	mm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bZ = eS
	eT = mm
	goto dK
dN:
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+73)) = uint8(mk)
	aj = 0
	goto m
dL:
	base.MemoryCopy(m, bZ, eT, eU)
	goto dM
al:
	e0 = eZ
	goto an
dG:
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(b0)+73)) = uint8(mo)
	aj = 0
	goto m
dH:
	cb = 0
	goto T
du:
	if e6 == a3 {
		goto dO
	}
	e7 = a3
dP:
	mw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	mx = 123
	*(*uint8)(unsafe.Add(a, uint32(e7+mw))) = uint8(mx)
	goto dx
dO:
	m.StepsLeft = b - 1
	mu = Fn1105(m, e5, 1)
	a = m.M
	b = m.StepsLeft
	if mu != 0 {
		mv = *(*int32)(unsafe.Add(a, uint32(A)+16))
		e7 = mv
		goto dP
	}
	aA = 0
	goto C
dv:
	m.StepsLeft = b - 1
	my = Fn1106(m, e5, 1)
	a = m.M
	b = m.StepsLeft
	if my != 0 {
		mz = *(*int32)(unsafe.Add(a, uint32(A)+16))
		e8 = mz
		goto dw
	}
	aA = 0
	goto C
B:
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fc = 12
	fd = d + fc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fd
	gl = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = gl
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 36
	fe = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fe
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = mK
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(ff)
	fg = l0 | ff
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fg
	mL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 116
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l0 + fc
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = fg
	fh = 25361960
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fh
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = gl
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = fd
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = fe
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+163)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fi = d + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fi
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = mM
	m.StepsLeft = b - 1
	mN = Fn6680(m, fi, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fh
	mO = *(*int32)(unsafe.Add(a, uint32(d)+116))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mP
	fj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if fj != 0 {
		goto dQ
	}
dR:
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	mR = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mR
	fk = 0
	if mN == fk {
		be = fk
		goto dC
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if mS != 0 {
		a6 = d + 8
		goto dz
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	fa = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(fa)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+132))
	m.StepsLeft = b - 1
	mH = m.T0[mG].(func(*base.Module, int32, int32) int32)(m, fa, a4)
	a = m.M
	b = m.StepsLeft
	if mH == 0 {
		goto ai
	}
	goto B
dQ:
	m.StepsLeft = b - 1
	Fn1062(m, fj)
	a = m.M
	b = m.StepsLeft
	goto dR
N:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	fN = E + 4
	fO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if oh == 1 {
		goto dS
	}
	if fO == bd {
		goto dT
	}
	fQ = bd
dU:
	oo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	op = 125
	*(*uint16)(unsafe.Add(a, uint32(oo+fQ<<1))) = uint16(op)
dV:
	fR = 1
	oq = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = oq + fR
	i = fR
	goto a
ao:
	of = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	m.StepsLeft = b - 1
	og = Fn1540(m, l2, of-1)
	a = m.M
	b = m.StepsLeft
	if og == 0 {
		i = n
		goto a
	}
	goto N
dW:
	if b6 == 0 {
		goto N
	}
	goto ao
aj:
	fn = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if uint32(ak) < uint32(fn) {
		goto dX
	}
	od = m.G0
	bc = od - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(bc))) = ak
	m.StepsLeft = b - 1
	oe = Fn10873(m, 8584077, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = oe
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fM = ak + 1
	if b3 != fM {
		ak = fM
		b7 = b7 + 4
		goto dB
	}
	goto dW
dX:
	mW = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(mW+b7)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = mX
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = base.I64_extend_i32_u(fo) | -498216206336
	mY = *(*int32)(unsafe.Add(a, uint32(fo)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	fp = *(*int32)(unsafe.Add(a, uint32(m0)+20))
	if fp != 0 {
		goto dY
	}
dZ:
	m.StepsLeft = b - 1
	m1 = Fn6978(m, l0, l, fl, b4, a7)
	a = m.M
	b = m.StepsLeft
	if m1 == 0 {
		i = 0
		goto a
	}
d0:
	n = 0
	m.StepsLeft = b - 1
	m3 = Fn1449(m, l0, l, b4, a7, l2)
	a = m.M
	b = m.StepsLeft
	if m3 == n {
		i = n
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(d)+112))
	gp = int64(uint64(gn+523986010112) >> 32)
	if 9 < uint64(gp) {
		goto n
	}
	switch base.I32_wrap_i64(gp) - 1 {
	case 0, 1, 2, 4, 6, 7:
		goto n
	default:
		goto D
	case 5:
		goto d1
	}
d2:
	m.StepsLeft = b - 1
	m2 = m.T0[fq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, fl, b4, a7)
	a = m.M
	b = m.StepsLeft
	if m2 != 0 {
		goto d0
	}
	i = 0
	goto a
dY:
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	if fq != 0 {
		goto d2
	}
	goto dZ
n:
	if b6 != 0 {
		goto d3
	}
d4:
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	m.StepsLeft = b - 1
	nl = Fn1540(m, l2, nk)
	a = m.M
	b = m.StepsLeft
	if nl == 0 {
		i = n
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fy = az & 7
	if fy == 0 {
		a9 = az
		goto ap
	}
	if az&1 != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l0 + 52
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = nn
	fz = 4
	if fy != fz {
		goto d6
	}
	gq = base.I64_extend_i32_u(az^fz) | -485331304448
d7:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = gq
	no = m.G0
	h = no - 16
	m.G0 = h
	ci = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if ci&-4294967296 == -498216206336 {
		goto d8
	}
	U = ci
d9:
	aa = U & -4294967296
	if aa != -541165879296 {
		goto ea
	}
	m.StepsLeft = b - 1
	nt = Fn1778(m, l0, base.I32_wrap_i64(U), 0)
	a = m.M
	b = m.StepsLeft
	q = nt
f:
	m.G0 = h + 16
	if q == 0 {
		goto eb
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if nK&16 != 0 {
		ca = q
		goto aq
	}
	m.StepsLeft = b - 1
	nL = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	ca = nL
aq:
	nM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	nN = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nN
	a9 = ca
ap:
	if a9 == 0 {
		i = n
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	nP = Fn1448(m, l0, nO, a9)
	a = m.M
	b = m.StepsLeft
	if nP == 0 {
		i = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	fC = C + 4
	fD = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+16))
	nQ = *(*int32)(unsafe.Add(a, uint32(C)+104))
	if nQ == 1 {
		goto ec
	}
	if ba == fD {
		goto ed
	}
	fF = ba
ee:
	nX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	nY = 58
	*(*uint16)(unsafe.Add(a, uint32(nX+fF<<1))) = uint16(nY)
ef:
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = nZ + 1
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(fG)+16))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+112)))
	if n0 != n1 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	oc = Fn1450(m, l0, a7, l2)
	a = m.M
	b = m.StepsLeft
	if oc == 0 {
		i = n
		goto a
	}
	fL = 1
	if base.B2i32(ak == b3-1) == 0 {
		b5 = ak + fL
		b6 = fL
		goto dA
	}
	goto ao
d1:
	b8 = base.I32_wrap_i64(gn)
	fr = *(*int32)(unsafe.Add(a, uint32(b8)))
	m4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	b9 = *(*int32)(unsafe.Add(a, uint32(m4)))
	if base.B2i32(b9 == 25515568)|base.B2i32(b9 == 25515592) != 0 {
		goto D
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+4)))
	if m5&48 == 0 {
		goto ei
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if ft == 0 {
		goto n
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(ft)+28))
	if m9 != 0 {
		goto D
	}
	goto n
ei:
	fs = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+132))
	m.StepsLeft = b - 1
	m8 = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, fs, b8)
	a = m.M
	b = m.StepsLeft
	if m8 == 0 {
		goto n
	}
	goto D
d3:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	fu = B + 4
	fv = *(*int32)(unsafe.Add(a, uint32(B)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	na = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if na == 1 {
		goto ej
	}
	if a8 == fv {
		goto ek
	}
	fx = a8
el:
	nh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ni = 44
	*(*uint16)(unsafe.Add(a, uint32(nh+fx<<1))) = uint16(ni)
em:
	nj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = nj + 1
	goto d4
ej:
	if a8 == fv {
		goto en
	}
	fw = a8
eo:
	nd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ne = 44
	*(*uint8)(unsafe.Add(a, uint32(fw+nd))) = uint8(ne)
	goto em
en:
	m.StepsLeft = b - 1
	nb = Fn1105(m, fu, 1)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		i = n
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fw = nc
	goto eo
ek:
	m.StepsLeft = b - 1
	nf = Fn1106(m, fu, 1)
	a = m.M
	b = m.StepsLeft
	if nf == 0 {
		i = n
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fx = ng
	goto el
d5:
	m.StepsLeft = b - 1
	nm = Fn1778(m, l0, int32(uint32(az)>>1), 0)
	a = m.M
	b = m.StepsLeft
	a9 = nm
	goto ap
d6:
	gq = -523986010112
	goto d7
ep:
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[14])))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+1300))
	q = nJ
	goto f
eq:
	nF = *(*int32)(unsafe.Add(a, uint32(h)))
	nG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nG
	q = 0
	goto f
d8:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 52
	np = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = np
	m.StepsLeft = b - 1
	nq = Fn6869(m, l0, 3, h+8)
	a = m.M
	b = m.StepsLeft
	if nq == 0 {
		goto eq
	}
	oR = *(*int64)(unsafe.Add(a, uint32(h)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(h)))
	ns = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(nr))) = ns
	U = oR
	goto d9
er:
	if uint64(U) <= 18446743528248705023 {
		goto es
	}
	if aa <= -493921239041 {
		goto et
	}
	if aa != -493921239040 {
		goto eu
	}
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(U)
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 32
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ny
	m.StepsLeft = b - 1
	nz = Fn5390(m, l0, h+8, 10)
	a = m.M
	b = m.StepsLeft
	nA = *(*int32)(unsafe.Add(a, uint32(h)))
	nB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nB
	q = nz
	goto f
ea:
	if aa != -489626271744 {
		goto er
	}
	q = base.I32_wrap_i64(U)
	goto f
es:
	m.StepsLeft = b - 1
	nu = Fn1790(m, l0, base.F64_reinterpret_i64(U), 10)
	a = m.M
	b = m.StepsLeft
	q = nu
	goto f
ar:
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[14])))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+2112))
	q = nE
	goto f
et:
	if aa == -532575944704 {
		goto ep
	}
	if aa != -515396075520 {
		goto ar
	}
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[14])))
	if base.I32_wrap_i64(U) != 0 {
		goto ev
	}
	fA = 544
ew:
	nx = *(*int32)(unsafe.Add(a, uint32(nw+fA)))
	q = nx
	goto f
ev:
	fA = 1876
	goto ew
eu:
	if aa != -485331304448 {
		goto ar
	}
	fB = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, fB)
	a = m.M
	b = m.StepsLeft
	q = fB
	goto f
eb:
	ca = 0
	goto aq
ec:
	if ba == fD {
		goto ex
	}
	fE = ba
ey:
	nT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	nU = 58
	*(*uint8)(unsafe.Add(a, uint32(fE+nT))) = uint8(nU)
	goto ef
ex:
	m.StepsLeft = b - 1
	nR = Fn1105(m, fC, 1)
	a = m.M
	b = m.StepsLeft
	if nR == 0 {
		i = n
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fE = nS
	goto ey
ed:
	m.StepsLeft = b - 1
	nV = Fn1106(m, fC, 1)
	a = m.M
	b = m.StepsLeft
	if nV == 0 {
		i = n
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fF = nW
	goto ee
eg:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	fH = D + 4
	fI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n2 = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if n2 == 1 {
		goto ez
	}
	if bb == fI {
		goto eA
	}
	fK = bb
eB:
	n9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	oa = 32
	*(*uint16)(unsafe.Add(a, uint32(n9+fK<<1))) = uint16(oa)
eC:
	ob = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ob + 1
	goto eh
ez:
	if bb == fI {
		goto eD
	}
	fJ = bb
eE:
	n5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n6 = 32
	*(*uint8)(unsafe.Add(a, uint32(fJ+n5))) = uint8(n6)
	goto eC
eD:
	m.StepsLeft = b - 1
	n3 = Fn1105(m, fH, 1)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		i = n
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fJ = n4
	goto eE
eA:
	m.StepsLeft = b - 1
	n7 = Fn1106(m, fH, 1)
	a = m.M
	b = m.StepsLeft
	if n7 == 0 {
		i = n
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fK = n8
	goto eB
dS:
	if fO == bd {
		goto eF
	}
	fP = bd
eG:
	ok = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ol = 125
	*(*uint8)(unsafe.Add(a, uint32(fP+ok))) = uint8(ol)
	goto dV
eF:
	m.StepsLeft = b - 1
	oi = Fn1105(m, fN, 1)
	a = m.M
	b = m.StepsLeft
	if oi != 0 {
		oj = *(*int32)(unsafe.Add(a, uint32(E)+16))
		fP = oj
		goto eG
	}
	i = 0
	goto a
dT:
	m.StepsLeft = b - 1
	om = Fn1106(m, fN, 1)
	a = m.M
	b = m.StepsLeft
	if om != 0 {
		on = *(*int32)(unsafe.Add(a, uint32(E)+16))
		fQ = on
		goto dU
	}
	i = 0
	goto a
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, f3, c, cJ, aq, e, cK, f4, cL, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, cM, gh, cN, cO, N, bm, bn, cP, bo, gi, gj int32
	var gk, ar, gl, cQ, gm, bp, gn, gp, gq, d, gr, cR, E, h, cS, cT int32
	var gs, cU, cV, gt, gu, as, cW, F, bq, gv, p, w, j, O, gw, P int32
	var gx, Q, gy, at, gz, au, cX, av, br, cY, cZ, aw, bs, gA, bt, ax int32
	var bu, bv, x, c0, gB, gC, c1, bw, c2, c3, c4, c5, c6, gD, gE, c7 int32
	var c8, bx, gF, ay, gG, gH, az, by, bz, bA, gI, gJ, bB, gK, gL, q int32
	var gM, gN, gO, gP, G, c9, da, db, aA, aB, gQ, gR, aC, bC, dc, dd int32
	var gS, gT, gU, bD, gV, R, de, df, gW, gX, dg, dh, S, bE, gY, di int32
	var gZ, g0, g1, g2, g3, T, g4, g5, bF, dj, dk, H, bG, g6, r, y int32
	var k, U, g7, V, g8, W, g9, aD, ha, aE, dl, aF, bH, dm, dn, aG int32
	var bI, hb, bJ, aH, bK, bL, z, do, hc, hd, dp, bM, dq, dr, ds, dt int32
	var du, he, hf, dv, dw, bN, hg, aI, hh, hi, aJ, bO, bP, bQ, hj, hk int32
	var bR, hl, hm, s, hn, ho, hp, dx, dy, hq, dz, dA, hr, dB, hs, ht int32
	var bS, dC, hu, dD, dE, dF, X, hv, aK, dG, bT, bU, dH, bV, dI, dJ int32
	var dK, dL, hw, hx, aL, aM, hy, dM, dN, hz, dO, dP, dQ, hA, hB, Y int32
	var dR, bW, dS, aN, Z, aO, hC, hD, dT, hE, hF, hG, hH, aa, bX, dU int32
	var dV, A, dW, hI, dX, hJ, hK, dY, hL, dZ, bY, hM, ab, hN, hO, hP int32
	var hQ, I, d0, d1, d2, aP, aQ, hR, hS, aR, bZ, d3, d4, hT, hU, hV int32
	var b0, hW, ac, d5, d6, hX, hY, d7, d8, ad, b1, hZ, d9, h0, h1, h2 int32
	var h3, h4, ae, h5, h6, h7, ea, h8, h9, ia, eb, b2, aS, b3, ib, ec int32
	var ed, ic, ee, ef, id, eg, ie, ig, eh, ih, ii, ij, ik, il, ei, im int32
	var in, aT, t, ej, ek, el, J, io, aU, ip, iq, em, en, ir, is, it int32
	var eo, iu, iv, aV, iw, ix, aW, b4, b5, b6, iy, iz, b7, iA, iB, l int32
	var ep, iC, iD, iE, eq, er, iF, es, b8, et, eu, ev, ew, b9, ex, ey int32
	var ez, eA, iG, eB, eC, iH, eD, iI, iJ, eE, iK, eF, eG, eH, iL, iM int32
	var eI, eJ, iN, eK, eL, eM, eN, iO, eO, iP, iQ, iR, aX, iS, iT, aY int32
	var iU, ca, eP, af, eQ, cb, iV, eR, iW, iX, eS, iY, iZ, i0, i1, eT int32
	var u, eU, i2, eV, cc, i3, i4, i5, eW, i6, i7, cd, i8, i9, eX, eY int32
	var K, ja, jb, eZ, e0, jc, g, e1, e2, e3, jd, aZ, e4, je, jf, jg int32
	var ce, jh, cf, ji, jj, jk, jl, jm, a0, jn, jo, jp, jq, jr, a1, js int32
	var e5, a2, jt, ag, cg, e6, e7, ju, jv, a3, e8, ch, ci, e9, jw, jx int32
	var jy, fa, jz, cj, jA, jB, jC, jD, ck, v, fb, i, B, n, ah, jE int32
	var ai, jF, aj, jG, a4, jH, a5, fc, a6, cl, fd, fe, a7, cm, jI, cn int32
	var a8, co, cp, ff, fg, C, D, o, ak, jJ, al, jK, am, jL, a9, jM int32
	var ba, fh, bb, cq, fi, fj, bc, cr, jN, cs, bd, ct, cu, fk, jO, fl int32
	var fm, jP, fn, fo, fp, jQ, fq, fr, fs, jR, ft, jS, jT, fu, jU, jV int32
	var jW, jX, jY, fv, fw, fx, jZ, fy, fz, fA, j0, j1, cv, fB, j2, cw int32
	var j3, j4, j5, j6, j7, fC, fD, j8, fE, j9, be, fF, fG, cx, cy, fH int32
	var cz, cA, cB, ka, kb, kc, kd, bf, ke, cC, kf, kg, cD, an, fI, kh int32
	var fJ, cE, ki, kj, kk, fK, kl, km, cF, kn, ko, bg, kp, kq, ao, kr int32
	var fL, ks, kt, ku, cG, fM, kv, L, kw, fN, kx, ky, kz, kA, kB, cH int32
	var fO, fP, kC, fQ, fR, kD, kE, fS, kF, kG, kH, fT, kI, kJ, kK, kL int32
	var fU, kM, kN, kO, kP, kQ, cI, kR, fV, kS, fW, kT, kU, kV, ap, kW int32
	var kX, fX, kY, kZ, bh, k0, fY, f, k1, fZ, bi, k2, k3, k4, f0, bj int32
	var k5, k6, k7, k8, k9, bk int32
	var la, lb, f1, lc, f2, ld, le, lf int64
	_, _, _, _ = gA, hb, jI, jN
	bl = 0
	f3 = m.G0
	c = f3 - 160
	m.G0 = c
	cJ = 6
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cK = l4 & 254
	if cK == cJ {
		goto ae
	}
	if l4 == 5 {
		N = cJ
		goto h
	}
i:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if gg&64 != 0 {
		goto af
	}
	if l4 != 2 {
		goto ag
	}
	cM = 2
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	cN = 1
	if uint32(int32(uint32(gh)>>(uint(cN)%32))&3-cN) < uint32(cM) {
		goto ah
	}
	cO = 0
ai:
	N = cO
h:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bn = int32(uint32(bm)>>1) & 3
	if bn == 2 {
		ar = bm
		goto t
	}
	cP = bm&-7 | N
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(cP)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if bo == 0 {
		ar = cP
		goto t
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+916)))
	gj = gi&249 | N
	*(*uint8)(unsafe.Add(a, uint32(bo)+916)) = uint8(gj)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	ar = gk
t:
	gl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = int32(uint32(gl)>>11) & 8
	gm = cQ | ar&247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(gm)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if bp != 0 {
		goto aj
	}
ak:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	if l4 == 2 {
		goto al
	}
	cR = 0
am:
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = l0 + 948
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cS != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	gt = Fn3324(m, h, c+159, cR)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		goto a
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	as = gu
ao:
	if l4 == 2 {
		goto ap
	}
	if as&255 == 15 {
		goto u
	}
	dj = 269
aq:
	dk = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, dj, dk, 1)
	a = m.M
	b = m.StepsLeft
	u = dk
c:
	eU = ar & 8
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	eV = eU | i2&-9
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(eV)
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cc == 0 {
		goto ar
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+916)))
	i5 = i4&247 | eU
	*(*uint8)(unsafe.Add(a, uint32(cc)+916)) = uint8(i5)
	eW = bn << 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	i7 = eW | i6&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(i7)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cd == 0 {
		goto v
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+916)))
	i9 = i8&249 | eW
	*(*uint8)(unsafe.Add(a, uint32(cd)+916)) = uint8(i9)
v:
	eX = 0
	if u == eX {
		bk = eX
		goto d
	}
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(eY)
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(eY)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if ja&8 != 0 {
		goto as
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(K)+92)))
	if jt == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(K)+96)) = K + 60
au:
	if l4 != 2 {
		goto e
	}
	ag = l0 + 624
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e6 = ag + cg<<5
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e7 != 0 {
		goto av
	}
	cj = 0
	m.StepsLeft = b - 1
	jA = Fn3324(m, h, c+159, cj)
	a = m.M
	b = m.StepsLeft
	if jA == cj {
		f = cj
		goto b
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	jC = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ck = jD
	v = jC
	fb = jB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fb
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ck - 1) & 3
	i = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(i)+532))
	n = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(B) < uint32(n) {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 160
	m.StepsLeft = b
	return bk
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if f4 != 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if f5&7 != 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aq)+96))
	if cL != f6 {
		goto w
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+460))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+32))
	if f9 == 0 {
		goto i
	}
w:
	ga = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(aq)+160))
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ge
	la = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = la
	m.StepsLeft = b - 1
	gf = Fn3150(m, gd, gc, 536871016, 0, gb, ga, c+104)
	a = m.M
	b = m.StepsLeft
	if gf != 0 {
		goto i
	}
	bk = bl
	goto d
af:
	N = 2
	goto h
ag:
	N = 0
	goto h
ah:
	cO = cM
	goto ai
aj:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+916)))
	gp = gn&247 | cQ
	*(*uint8)(unsafe.Add(a, uint32(bp)+916)) = uint8(gp)
	goto ak
al:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = int32(uint32(gr^-1)>>14) & 1
	goto am
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8468885
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8457766
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+80, 1)
	a = m.M
	b = m.StepsLeft
	u = dE
	goto c
az:
	eT = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 117, eT, 1)
	a = m.M
	b = m.StepsLeft
	u = eT
	goto c
a:
	u = 0
	goto c
an:
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cS - cT
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cU = (gs + cT) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cU<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(cV)
	as = cV
	goto ao
j:
	eP = c + 120
	af = h - 948
	eQ = *(*int32)(unsafe.Add(a, uint32(af)+756))
	if eQ != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	iX = Fn3324(m, h, eP, 1)
	a = m.M
	b = m.StepsLeft
	eS = iX
aB:
	if eS == 0 {
		goto a
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if iY != 16 {
		goto aC
	}
	if b9 == 0 {
		goto aD
	}
aE:
	i1 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(i1)
	u = 1
	goto c
aF:
	iT = m.G0
	aY = iT - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(aY))) = z
	m.StepsLeft = b - 1
	iU = Fn10873(m, 8584077, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = iU
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	iR = m.G0
	aX = iR - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(aX))) = x
	m.StepsLeft = b - 1
	iS = Fn10873(m, 8584077, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = iS
	base.Wasm_trap_unreachable()
	for {
	}
u:
	H = l0 + 88
	bG = l0 + 628
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r = *(*int32)(unsafe.Add(a, uint32(bG+g6<<5)))
	y = *(*int32)(unsafe.Add(a, uint32(H)+532))
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(y) < uint32(k) {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn10874(m, y, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if uint32((as-56)&255) < 16 {
		goto x
	}
	cW = as & 255
	if uint32(cW-73) < 6 {
		goto x
	}
	switch cW - 15 {
	case 0:
		goto u
	default:
		dj = 149
		goto aq
	case 2:
	}
x:
	F = l0 + 88
	bq = l0 + 628
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p = *(*int32)(unsafe.Add(a, uint32(bq+gv<<5)))
	w = *(*int32)(unsafe.Add(a, uint32(F)+532))
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(w) < uint32(j) {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn10874(m, w, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(c0) <= uint32(x) {
		goto aG
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	gC = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	c1 = *(*int32)(unsafe.Add(a, uint32(gC+x<<2)))
	m.StepsLeft = b - 1
	bw = Fn3281(m, l0+24, x, p, c1, p-c1, l0+1040)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto aJ
	}
	c5 = 1073741823
	if uint32(bw-c5) < 3221225472 {
		bx = c5
		goto z
	}
	c6 = 1073741823
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+52))
	c7 = gE + bw
	if uint32(c6) <= uint32(c7) {
		goto aK
	}
	c8 = c7
aL:
	bx = c8
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gB + x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lb = *(*int64)(unsafe.Add(a, uint32(bq+gF<<5)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gG = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if uint32(gG) <= 31 {
		goto aM
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto A
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bz = (0-by)&7 + by
	bA = bz + 32
	gI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if base.B2i32(uint32(gI) < uint32(bA))|base.B2i32(uint32(bA) < uint32(by)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bA
	if bz != 0 {
		q = bz
		goto B
	}
A:
	m.StepsLeft = b - 1
	gJ = Fn2611(m, ay, 32)
	a = m.M
	b = m.StepsLeft
	bB = gJ
aN:
	if bB != 0 {
		q = bB
		goto B
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(gK)+73)) = uint8(gL)
	goto a
aO:
	m.StepsLeft = b - 1
	Fn10874(m, aw, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn10874(m, at, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn10874(m, Q, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn10874(m, P, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	O = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(O+w<<2)))
	if uint32(gw) <= uint32(p) {
		goto aS
	}
	au = 0
aT:
	cX = j - 2
	if uint32(cX) <= uint32(au) {
		goto aU
	}
	av = au
	br = cX
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 1
	cZ = int32(uint32(br-av)>>(uint(cY)%32)) + av
	aw = cZ + cY
	if uint32(j) <= uint32(aw) {
		goto aO
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O+aw<<2)))
	gA = base.B2i32(uint32(p) < uint32(bs))
	if uint32(p) < uint32(bs) {
		goto aW
	}
	bt = br
aX:
	if uint32(p) < uint32(bs) {
		goto aY
	}
	ax = aw
aZ:
	if uint32(ax) < uint32(bt) {
		av = ax
		br = bt
		goto aV
	}
	bu = ax
a0:
	*(*int32)(unsafe.Add(a, uint32(F)+532)) = bu
	bv = bu
C:
	x = bv
	goto y
aS:
	P = w + 1
	if uint32(j) <= uint32(P) {
		goto aR
	}
	gx = *(*int32)(unsafe.Add(a, uint32(O+P<<2)))
	if uint32(p) < uint32(gx) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(F)+532)) = P
	Q = w + 2
	if uint32(j) <= uint32(Q) {
		goto aQ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(O+Q<<2)))
	if uint32(p) < uint32(gy) {
		bv = P
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F)+532)) = Q
	at = w + 3
	if uint32(j) <= uint32(at) {
		goto aP
	}
	gz = *(*int32)(unsafe.Add(a, uint32(O+at<<2)))
	if uint32(p) < uint32(gz) {
		bv = Q
		goto C
	}
	au = at
	goto aT
a1:
	x = w
	goto y
aU:
	bu = au
	goto a0
aW:
	bt = cZ
	goto aX
aY:
	ax = av
	goto aZ
aJ:
	c2 = 1073741823
	c3 = bw + 1
	if uint32(c2) <= uint32(c3) {
		goto a2
	}
	c4 = c3
a3:
	bx = c4
	goto z
a2:
	c4 = c2
	goto a3
aK:
	c8 = c6
	goto aL
B:
	gM = 1096
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gM)
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = f1
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = f1
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 16
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	gO = gN & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(gO)
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	gP = m.G0
	G = gP - 32
	m.G0 = G
	c9 = l0 + 624
	da = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	db = da << 5
	aA = c9 + db
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32((aB-17)&255) <= 1 {
		goto a4
	}
	m.StepsLeft = b - 1
	gX = Fn3364(m, aB&255)
	a = m.M
	b = m.StepsLeft
	dg = aB
	dh = db
	S = gX
a5:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+dh+628)))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	di = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(di)+5)))
	if gZ&1 == 0 {
		goto a6
	}
a7:
	if S == 536871040 {
		goto a8
	}
	if S != 536870925 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 8432773
	m.StepsLeft = b - 1
	g1 = Fn2688(m, l0, bE, 171, G)
	a = m.M
	b = m.StepsLeft
	if g1 == 0 {
		goto k
	}
	T = 536870925
l:
	m.G0 = G + 32
	if T == 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g5 = *(*int32)(unsafe.Add(a, uint32(bq+g4<<5)))
	m.StepsLeft = b - 1
	bF = Fn2717(m, l0, E, T, g5, 1, c+120)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		u = bF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+70)) = 65537
	u = bF
	goto c
aM:
	m.StepsLeft = b - 1
	gH = Fn2612(m, ay, 32)
	a = m.M
	b = m.StepsLeft
	bB = gH
	goto aN
a9:
	m.StepsLeft = b - 1
	Fn10874(m, bC, dd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	gQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if aC&-268435456 == 268435456 {
		goto ba
	}
	bD = aC & -268238848
	if bD != 537001984 {
		goto bb
	}
	R = 2
f:
	if R != gR-gQ {
		goto bc
	}
	de = aB
bd:
	df = da << 5
	gW = *(*int32)(unsafe.Add(a, uint32(c9+df)+16))
	dg = de
	dh = df
	S = gW
	goto a5
ba:
	bC = aC & 268435455
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+276))
	if uint32(dd) <= uint32(bC) {
		goto a9
	}
	gS = *(*int32)(unsafe.Add(a, uint32(dc)+272))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+bC<<2)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	R = gU
	goto f
be:
	R = 3
	goto f
bb:
	if bD == 536936448 {
		R = 1
		goto f
	}
	if bD != 536870912 {
		goto be
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aC&65535*12)+uint32(_consts[17])))
	R = gV
	goto f
bc:
	de = 126
	goto bd
k:
	T = 0
	goto l
a8:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 8482065
	m.StepsLeft = b - 1
	g3 = Fn2688(m, l0, bE, 171, G+16)
	a = m.M
	b = m.StepsLeft
	if g3 != 0 {
		T = 536871040
		goto l
	}
	goto k
D:
	m.StepsLeft = b - 1
	g2 = Fn2679(m, l0, S, bE, l2, dg&255)
	a = m.M
	b = m.StepsLeft
	if g2 == 0 {
		goto k
	}
	T = S
	goto l
a6:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(di)+33)))
	if g0&64 == 0 {
		goto D
	}
	goto a7
E:
	do = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(do) <= uint32(z) {
		goto aF
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	hd = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	dp = *(*int32)(unsafe.Add(a, uint32(hd+z<<2)))
	m.StepsLeft = b - 1
	bM = Fn3281(m, l0+24, z, r, dp, r-dp, l0+1040)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto bf
	}
	dt = 1073741823
	if uint32(bM-dt) < 3221225472 {
		bN = dt
		goto F
	}
	du = 1073741823
	he = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+52))
	dv = hf + bM
	if uint32(du) <= uint32(dv) {
		goto bg
	}
	dw = dv
bh:
	bN = dw
F:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hc + z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lc = *(*int64)(unsafe.Add(a, uint32(bG+hg<<5)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hh = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	if uint32(hh) <= 31 {
		goto bi
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 0 {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bP = (0-bO)&7 + bO
	bQ = bP + 32
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if base.B2i32(uint32(hj) < uint32(bQ))|base.B2i32(uint32(bQ) < uint32(bO)) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bQ
	if bP != 0 {
		s = bP
		goto H
	}
G:
	m.StepsLeft = b - 1
	hk = Fn2611(m, aI, 32)
	a = m.M
	b = m.StepsLeft
	bR = hk
bj:
	if bR != 0 {
		s = bR
		goto H
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(hl)+73)) = uint8(hm)
	goto a
bk:
	m.StepsLeft = b - 1
	Fn10874(m, aG, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn10874(m, aD, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn10874(m, W, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	Fn10874(m, V, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	U = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(U+y<<2)))
	if uint32(g7) <= uint32(r) {
		goto bo
	}
	aE = 0
bp:
	dl = k - 2
	if uint32(dl) <= uint32(aE) {
		goto bq
	}
	aF = aE
	bH = dl
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = int32(uint32(bH-aF)>>(uint(dm)%32)) + aF
	aG = dn + dm
	if uint32(k) <= uint32(aG) {
		goto bk
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U+aG<<2)))
	hb = base.B2i32(uint32(r) < uint32(bI))
	if uint32(r) < uint32(bI) {
		goto bs
	}
	bJ = bH
bt:
	if uint32(r) < uint32(bI) {
		goto bu
	}
	aH = aG
bv:
	if uint32(aH) < uint32(bJ) {
		aF = aH
		bH = bJ
		goto br
	}
	bK = aH
bw:
	*(*int32)(unsafe.Add(a, uint32(H)+532)) = bK
	bL = bK
I:
	z = bL
	goto E
bo:
	V = y + 1
	if uint32(k) <= uint32(V) {
		goto bn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U+V<<2)))
	if uint32(r) < uint32(g8) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(H)+532)) = V
	W = y + 2
	if uint32(k) <= uint32(W) {
		goto bm
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(U+W<<2)))
	if uint32(r) < uint32(g9) {
		bL = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H)+532)) = W
	aD = y + 3
	if uint32(k) <= uint32(aD) {
		goto bl
	}
	ha = *(*int32)(unsafe.Add(a, uint32(U+aD<<2)))
	if uint32(r) < uint32(ha) {
		bL = W
		goto I
	}
	aE = aD
	goto bp
bx:
	z = y
	goto E
bq:
	bK = aE
	goto bw
bs:
	bJ = dn
	goto bt
bu:
	aH = aF
	goto bv
bf:
	dq = 1073741823
	dr = bM + 1
	if uint32(dq) <= uint32(dr) {
		goto by
	}
	ds = dr
bz:
	bN = ds
	goto F
by:
	ds = dq
	goto bz
bg:
	dw = du
	goto bh
H:
	hn = 1096
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(hn)
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = f2
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = f2
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 16
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	hp = ho & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = s
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dx != 0 {
		goto bA
	}
	dA = c + 120
	m.StepsLeft = b - 1
	hr = Fn3324(m, h, dA, 1)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		goto a
	}
	dB = dA
bB:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hs != 16 {
		goto bC
	}
	if l4 != 9 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+32, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bi:
	m.StepsLeft = b - 1
	hi = Fn2612(m, aI, 32)
	a = m.M
	b = m.StepsLeft
	bR = hi
	goto bj
bA:
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dx - dy
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dz = (hq + dy) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dz
	dB = l0 + dz<<5 + 624
	goto bB
bC:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bS = 1
	dC = ht + bS
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dC
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dD = (hu - bS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dD
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+158)) = uint8(dE)
	switch l4 - 2 {
	case 0, 1, 2, 4:
		dF = bS
		goto bE
	default:
	case 6:
		goto ay
	}
	dF = 0
bE:
	X = l0 + 624
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(hv)+104))
	dG = dD
	bT = 0
	bU = dC
	dH = dF
	bV = bl
	dI = bl
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	hw = Fn3324(m, h, c+157, 1)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto a
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	aL = hx
bH:
	aM = aL & 255
	if aM != 9 {
		aN = aL
		Z = dH
		goto m
	}
	if l4 == 9 {
		goto bI
	}
	if bT&1 != 0 {
		goto bJ
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hy | 4194304
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dM != 0 {
		goto bK
	}
	dQ = 0
	m.StepsLeft = b - 1
	hA = Fn3324(m, h, c+157, dQ)
	a = m.M
	b = m.StepsLeft
	if hA == dQ {
		goto a
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	Y = hB
bL:
	dR = 1
	if uint32((Y-56)&255) < 16 {
		aN = Y
		Z = dR
		goto m
	}
	bW = Y & 255
	if int32(1)<<(uint(bW)%32)&141312 != 0 {
		goto bM
	}
	dS = 0
bN:
	if base.B2i32(uint32(bW-73) < 6)|dS != 0 {
		aN = Y
		Z = dR
		goto m
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 116, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bO:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = 1
	*(*uint8)(unsafe.Add(a, uint32(iP)+73)) = uint8(iQ)
	goto a
bP:
	if aL&255 == 9 {
		goto bQ
	}
	eO = 161
bR:
	m.StepsLeft = b - 1
	Fn11114(m, l0, eO, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bS:
	ca = 0
	goto j
bG:
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bU - dJ
	dK = (dG + dJ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(X+dK<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+157)) = uint8(dL)
	aL = dL
	goto bH
m:
	aO = aN & 255
	switch aO - 11 {
	case 0, 2:
		goto bT
	default:
	}
	if base.B2i32(uint32((aN-56)&255) < 16)|base.B2i32(uint32(aO-73) < 6)|base.B2i32(aO == 17) == 0 {
		goto bU
	}
	hQ = m.G0
	I = hQ - 32
	m.G0 = I
	d0 = l0 + 624
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d2 = d1 << 5
	aP = d0 + d2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32((aQ-17)&255) <= 1 {
		goto bV
	}
	m.StepsLeft = b - 1
	hY = Fn3364(m, aQ&255)
	a = m.M
	b = m.StepsLeft
	d7 = aQ
	d8 = d2
	ad = hY
bW:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+d8+628)))
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(hZ)+8))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+5)))
	if h0&1 == 0 {
		goto bX
	}
bY:
	if ad == 536871040 {
		goto bZ
	}
	if ad != 536870925 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 8432773
	m.StepsLeft = b - 1
	h2 = Fn2688(m, l0, b1, 171, I)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto n
	}
	ae = 536870925
o:
	m.G0 = I + 32
	if ae == 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h6 = *(*int32)(unsafe.Add(a, uint32(bG+h5<<5)))
	m.StepsLeft = b - 1
	h7 = Fn2717(m, l0, E, ae, h6, Z&1, c+158)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		goto a
	}
	ea = 0
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	if h8 != 1 {
		b2 = Z
		aS = ea
		b3 = ea
		goto K
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	ia = h9 | 32
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(ia)
	eb = 1
	b2 = Z
	aS = eb
	b3 = eb
K:
	ib = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if 65536 <= uint32(ib) {
		goto b0
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ec != 0 {
		goto b1
	}
	ef = c + 120
	m.StepsLeft = b - 1
	id = Fn3324(m, h, ef, 1)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		goto a
	}
	eg = ef
b2:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if ie != 110 {
		goto b3
	}
	if aS|base.B2i32(aM == 9) != 0 {
		goto bP
	}
	if bV == 0 {
		goto b4
	}
b5:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	il = ik | 8
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(il)
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	im = *(*int32)(unsafe.Add(a, uint32(ei)+156))
	in = *(*int32)(unsafe.Add(a, uint32(ei)+152))
	aT = 0
	m.StepsLeft = b - 1
	t = Fn2650(m, l0, aT, l2, 1, aT, aT)
	a = m.M
	b = m.StepsLeft
	if t == aT {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+152))
	if in != ek {
		goto b6
	}
	el = *(*int32)(unsafe.Add(a, uint32(ej)+156))
	if im != el {
		goto b7
	}
	J = *(*int32)(unsafe.Add(a, uint32(E)+20))
	io = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aU = io - 12
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if ip != 1030 {
		goto p
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	if iq&1 != 0 {
		goto p
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if em != 1099 {
		goto b8
	}
	it = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if it != 0 {
		goto q
	}
L:
	eo = 1
b9:
	if eo == 0 {
		goto p
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	iv = iu | 2
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(iv)
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	iw = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	if uint32(iw) <= 23 {
		goto ca
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	b5 = (0-b4)&7 + b4
	b6 = b5 + 24
	iy = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if base.B2i32(uint32(iy) < uint32(b6))|base.B2i32(uint32(b6) < uint32(b4)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b6
	if b5 != 0 {
		l = b5
		goto N
	}
M:
	m.StepsLeft = b - 1
	iz = Fn2611(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	b7 = iz
cb:
	if b7 != 0 {
		l = b7
		goto N
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(iA)+73)) = uint8(iB)
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+48, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bJ:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bK:
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dM - dN
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dO = (hz + dN) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(X+dO<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+157)) = uint8(dP)
	Y = dP
	goto bL
bM:
	dS = base.B2i32(uint32(bW) <= 17)
	goto bN
bT:
	if bT&1 != 0 {
		goto cc
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	hD = hC | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(hD)
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+156))
	hF = *(*int32)(unsafe.Add(a, uint32(dT)+152))
	if aO == 11 {
		goto cd
	}
	m.StepsLeft = b - 1
	hH = Fn2719(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	aa = hH
ce:
	if aa == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(bX)+152))
	if hF != dU {
		goto cf
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bX)+156))
	if hE != dV {
		goto cg
	}
	A = *(*int32)(unsafe.Add(a, uint32(bX)+104))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dW == hI {
		goto ch
	}
	dY = dW
ci:
	hL = *(*int32)(unsafe.Add(a, uint32(A)))
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(hL+dY<<2))) = dZ
	bY = 1
	hM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = hM + bY
	ab = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(hO))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aa + 12
	hP = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = hP + bY
	b2 = bY
	aS = dI
	b3 = dZ
	goto K
cc:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
cd:
	m.StepsLeft = b - 1
	hG = Fn2718(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	aa = hG
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2623(m, l0, dU, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto a
cg:
	m.StepsLeft = b - 1
	Fn2623(m, l0, dV, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ch:
	dX = 3
	m.StepsLeft = b - 1
	hJ = Fn11094(m, A, 2, dX, dX, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		goto bO
	}
	hK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dY = hK
	goto ci
bU:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 247, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
cj:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, d4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	hR = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if aR&-268435456 == 268435456 {
		goto ck
	}
	b0 = aR & -268238848
	if b0 != 537001984 {
		goto cl
	}
	ac = 2
g:
	if ac != hS-hR {
		goto cm
	}
	d5 = aQ
cn:
	d6 = d1 << 5
	hX = *(*int32)(unsafe.Add(a, uint32(d0+d6)+16))
	d7 = d5
	d8 = d6
	ad = hX
	goto bW
ck:
	bZ = aR & 268435455
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+276))
	if uint32(d4) <= uint32(bZ) {
		goto cj
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d3)+272))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+bZ<<2)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	ac = hV
	goto g
co:
	ac = 3
	goto g
cl:
	if b0 == 536936448 {
		ac = 1
		goto g
	}
	if b0 != 536870912 {
		goto co
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aR&65535*12)+uint32(_consts[17])))
	ac = hW
	goto g
cm:
	d5 = 126
	goto cn
n:
	ae = 0
	goto o
bZ:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8482065
	m.StepsLeft = b - 1
	h4 = Fn2688(m, l0, b1, 171, I+16)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		ae = 536871040
		goto o
	}
	goto n
J:
	m.StepsLeft = b - 1
	h3 = Fn2679(m, l0, ad, b1, l2, d7&255)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		goto n
	}
	ae = ad
	goto o
bX:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(d9)+33)))
	if h1&64 == 0 {
		goto J
	}
	goto bY
b0:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 292, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
b1:
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ec - ed
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ee = (ic + ed) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ee
	eg = X + ee<<5
	goto b2
O:
	ex = 9
	ey = base.B2i32(aM == ex)
	if l4 == ex {
		ca = ey
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ez != 0 {
		goto cp
	}
	eC = c + 120
	m.StepsLeft = b - 1
	iH = Fn3324(m, h, eC, 1)
	a = m.M
	b = m.StepsLeft
	if iH == 0 {
		goto a
	}
	eD = eC
cq:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if iI != 3 {
		goto cr
	}
	if aM == 9 {
		goto az
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eF != 0 {
		goto cs
	}
	eH = c + 157
	m.StepsLeft = b - 1
	iL = Fn3324(m, h, eH, 1)
	a = m.M
	b = m.StepsLeft
	if iL == 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eI = 1
	eJ = iM + eI
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eJ
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eK = (iN - eI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eK
	eL = eK
	eM = eJ
	eN = eH
ct:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	if iO != 16 {
		dG = eL
		bT = ev
		bU = eM
		dH = ew
		bV = b9
		dI = aS
		goto bF
	}
	goto bS
b3:
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ig + eh
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ih - eh) & 3
	ev = b3
	ew = b2
	b9 = bV
	goto O
b4:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+4)))
	ij = ii - 1
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(ij)
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ek, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto a
b7:
	m.StepsLeft = b - 1
	Fn2623(m, l0, el, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	eo = 0
	goto b9
b8:
	if em != 1047 {
		goto q
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(en)+69)))
	if ir&24 != 0 {
		goto L
	}
	is = *(*int32)(unsafe.Add(a, uint32(en)+60))
	if is == 0 {
		goto L
	}
	goto q
N:
	ld = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(t)+8))
	iC = 1148
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(iC)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	iE = iD & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(iE)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ld | base.I64_extend_i32_u(ep)<<32
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ep
	eq = 12
	er = *(*int32)(unsafe.Add(a, uint32(J)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(J)+20))
	es = iF - eq
	if er == es {
		goto cu
	}
	b8 = er
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if et != es {
		b8 = et
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = l
cw:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = l + eq
	eu = 1
	ev = 0
	ew = eu
	b9 = eu
	goto O
ca:
	m.StepsLeft = b - 1
	ix = Fn2612(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	b7 = ix
	goto cb
cu:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	goto cw
cp:
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ez - eA
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eB = (iG + eA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eB
	eD = X + eB<<5
	goto cq
cr:
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iJ + eE
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iK - eE) & 3
	ca = ey
	goto j
cs:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eL = eG
	eM = eF
	eN = X + (eG+1)&3<<5
	goto ct
bQ:
	eO = 278
	goto bR
bD:
	u = 1
	goto c
aA:
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(af)+756)) = eQ - cb
	iV = *(*int32)(unsafe.Add(a, uint32(af)+752))
	eR = (iV + cb) & 3
	*(*int32)(unsafe.Add(a, uint32(af)+752)) = eR
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(af+eR<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(iW)
	eS = cb
	goto aB
cx:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 263, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aC:
	if l4 != 9 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aD:
	iZ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	i0 = iZ - ca
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(i0)
	goto aE
ar:
	i3 = eV&249 | bn<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(i3)
	goto v
b:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if k1 == 0 {
		bk = f
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if fZ != 0 {
		goto cy
	}
cz:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if f0 != 0 {
		goto cA
	}
cB:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9
	bk = f
	goto d
cC:
	fY = 0
	m.StepsLeft = b - 1
	Fn11114(m, h, 134, fY, 1)
	a = m.M
	b = m.StepsLeft
	f = fY
	goto b
cD:
	kZ = m.G0
	bh = kZ - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(bh))) = a3
	m.StepsLeft = b - 1
	k0 = Fn10873(m, 8584077, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = k0
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
as:
	jb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	eZ = c + 120
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = eZ
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(e0)
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(jc)+80))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+36))
	e3 = e2 + e0
	*(*int32)(unsafe.Add(a, uint32(e1)+36)) = e3
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(jd)+96)) = eZ
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = K + 20
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jb
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e3 == aZ {
		goto cE
	}
	jf = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if ce == 0 {
		goto cF
	}
	jr = *(*int32)(unsafe.Add(a, uint32(g)+140))
	a1 = *(*int32)(unsafe.Add(a, uint32(jr+ce<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = ce - 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+392)))
	if js == 0 {
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if e5 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
P:
	base.MemoryFill(m, a1, int32(0), int32(393))
	a2 = a1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a2
	if a2 != 0 {
		goto au
	}
	f = 0
	goto b
cE:
	je = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, je, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
cF:
	jh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = jh + 1
	ji = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ji) < uint32(cf) {
		goto cG
	}
cH:
	jk = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(jk) < uint32(cf) {
		goto cI
	}
cJ:
	m.StepsLeft = b - 1
	a0 = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		base.MemoryFill(m, a0, int32(0), int32(400))
		jn = *(*int32)(unsafe.Add(a, uint32(g)))
		jo = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(jn+jo<<2))) = a0
		jp = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = jp + 1
		a2 = a0
		goto Q
	}
R:
	jq = 1
	*(*uint8)(unsafe.Add(a, uint32(jg)+73)) = uint8(jq)
	a2 = 0
	goto Q
cG:
	m.StepsLeft = b - 1
	jj = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if jj == 0 {
		goto R
	}
	goto cH
cI:
	jl = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	jm = Fn2953(m, g+140, cf-jl)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto R
	}
	goto cJ
e:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if jV == 0 {
		goto S
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l5)))
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jY = *(*int32)(unsafe.Add(a, uint32(l0+jX<<5+628)))
	if jW == jY {
		goto S
	}
	fv = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 298, fv, 1)
	a = m.M
	b = m.StepsLeft
	f = fv
	goto b
cK:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fo != 0 {
		goto cL
	}
	fr = c + 159
	fs = 0
	m.StepsLeft = b - 1
	jR = Fn3324(m, h, fr, fs)
	a = m.M
	b = m.StepsLeft
	if jR == fs {
		goto e
	}
	ft = fr
cM:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if jS == 109 {
		goto e
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jT + fu
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jU - fu) & 3
	goto e
cN:
	fn = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 149, fn, 1)
	a = m.M
	b = m.StepsLeft
	f = fn
	goto b
T:
	jP = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(c))) = 8407927
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto b
U:
	fm = fl & 255
	if fm == 109 {
		goto cK
	}
	if fm != 1 {
		goto cN
	}
	goto T
av:
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a3 = ju - jv
	e8 = a3 + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ch) <= uint32(e8) {
		goto cC
	}
	if uint32(ch) <= uint32(a3) {
		goto cD
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	jw = *(*int32)(unsafe.Add(a, uint32(e9+a3<<2)))
	if uint32(ci) < uint32(jw) {
		goto cO
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e9+e8<<2)))
	if !(uint32(jx) <= uint32(ci)) {
		jy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+(cg+1)&3<<5))))
		fl = jy
		goto U
	}
cO:
	fa = (cg + 1) & 3
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ag+fa<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(jz)
	ck = fa
	v = ci
	fb = e7
	goto aw
V:
	fg = ag + ck<<5
	C = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)+532))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(D) < uint32(o) {
		goto cP
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	Fn10874(m, a7, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	m.StepsLeft = b - 1
	Fn10874(m, a4, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.StepsLeft = b - 1
	Fn10874(m, aj, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn10874(m, ai, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(ah+B<<2)))
	if uint32(jE) <= uint32(v) {
		goto cU
	}
	a5 = 0
cV:
	fc = n - 2
	if uint32(fc) <= uint32(a5) {
		goto cW
	}
	a6 = a5
	cl = fc
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = 1
	fe = int32(uint32(cl-a6)>>(uint(fd)%32)) + a6
	a7 = fe + fd
	if uint32(n) <= uint32(a7) {
		goto cQ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ah+a7<<2)))
	jI = base.B2i32(uint32(v) < uint32(cm))
	if uint32(v) < uint32(cm) {
		goto cY
	}
	cn = cl
cZ:
	if uint32(v) < uint32(cm) {
		goto c0
	}
	a8 = a7
c1:
	if uint32(a8) < uint32(cn) {
		a6 = a8
		cl = cn
		goto cX
	}
	co = a8
c2:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = co
	cp = co
W:
	ff = cp
	goto V
cU:
	ai = B + 1
	if uint32(n) <= uint32(ai) {
		goto cT
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	if uint32(v) < uint32(jF) {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ai
	aj = B + 2
	if uint32(n) <= uint32(aj) {
		goto cS
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ah+aj<<2)))
	if uint32(v) < uint32(jG) {
		cp = ai
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aj
	a4 = B + 3
	if uint32(n) <= uint32(a4) {
		goto cR
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ah+a4<<2)))
	if uint32(v) < uint32(jH) {
		cp = aj
		goto W
	}
	a5 = a4
	goto cV
c3:
	ff = B
	goto V
cW:
	co = a5
	goto c2
cY:
	cn = fe
	goto cZ
c0:
	a8 = a6
	goto c1
X:
	if ff != fk {
		goto T
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	fl = jO
	goto U
c4:
	m.StepsLeft = b - 1
	Fn10874(m, bc, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	Fn10874(m, a9, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.StepsLeft = b - 1
	Fn10874(m, am, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	m.StepsLeft = b - 1
	Fn10874(m, al, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ak+D<<2)))
	if uint32(jJ) <= uint32(C) {
		goto c8
	}
	ba = 0
c9:
	fh = o - 2
	if uint32(fh) <= uint32(ba) {
		goto da
	}
	bb = ba
	cq = fh
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = 1
	fj = int32(uint32(cq-bb)>>(uint(fi)%32)) + bb
	bc = fj + fi
	if uint32(o) <= uint32(bc) {
		goto c4
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ak+bc<<2)))
	jN = base.B2i32(uint32(C) < uint32(cr))
	if uint32(C) < uint32(cr) {
		goto dc
	}
	cs = cq
dd:
	if uint32(C) < uint32(cr) {
		goto de
	}
	bd = bc
df:
	if uint32(bd) < uint32(cs) {
		bb = bd
		cq = cs
		goto db
	}
	ct = bd
dg:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ct
	cu = ct
Y:
	fk = cu
	goto X
c8:
	al = D + 1
	if uint32(o) <= uint32(al) {
		goto c7
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if uint32(C) < uint32(jK) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = al
	am = D + 2
	if uint32(o) <= uint32(am) {
		goto c6
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ak+am<<2)))
	if uint32(C) < uint32(jL) {
		cu = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = am
	a9 = D + 3
	if uint32(o) <= uint32(a9) {
		goto c5
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ak+a9<<2)))
	if uint32(C) < uint32(jM) {
		cu = am
		goto Y
	}
	ba = a9
	goto c9
dh:
	fk = D
	goto X
da:
	ct = ba
	goto dg
dc:
	cs = fj
	goto dd
de:
	bd = bb
	goto df
cL:
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fo - fp
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fq = (jQ + fp) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fq
	ft = ag + fq<<5
	goto cM
S:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fw != 0 {
		goto di
	}
	fA = 0
	m.StepsLeft = b - 1
	j0 = Fn3324(m, h, c+159, 1)
	a = m.M
	b = m.StepsLeft
	if j0 == fA {
		f = fA
		goto b
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	cv = j1
dj:
	if cv&255 != 13 {
		goto dk
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0+j6<<5+628)))
	fC = j7
	fD = 0
dl:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(fE)+33)))
	be = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	fF = 32772
	fG = base.B2i32(be&fF == fF)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	cy = int32(uint32(cx)>>1) & 3
	if cy != 2 {
		goto dm
	}
	bf = cx
dn:
	ke = bf & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ke)
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cC == 0 {
		cD = bf
		goto Z
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+916)))
	kg = kf & 247
	*(*uint8)(unsafe.Add(a, uint32(cC)+916)) = uint8(kg)
	cD = bf
Z:
	m.StepsLeft = b - 1
	an = Fn2720(m, l0, l1, fG, l4, fD)
	a = m.M
	b = m.StepsLeft
	fI = cD & 8
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	fJ = fI | kh&-9
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(fJ)
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cE == 0 {
		goto do
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+916)))
	kk = kj&247 | fI
	*(*uint8)(unsafe.Add(a, uint32(cE)+916)) = uint8(kk)
	fK = cy << 1
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	km = fK | kl&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(km)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cF == 0 {
		goto aa
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+916)))
	ko = kn&249 | fK
	*(*uint8)(unsafe.Add(a, uint32(cF)+916)) = uint8(ko)
aa:
	bg = 0
	if an == bg {
		f = bg
		goto b
	}
	if 1 < uint32(l4) {
		goto r
	}
	kp = *(*int32)(unsafe.Add(a, uint32(e)+60))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if kq&24 != 0 {
		goto dp
	}
	ao = kp
dq:
	if base.B2i32(ao == 0)|(be&256|j9&64) != 0 {
		goto r
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+5)))
	if ks&1 == 0 {
		goto dr
	}
ds:
	ku = *(*int32)(unsafe.Add(a, uint32(l3)))
	cG = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	if l4 != 0 {
		goto dt
	}
	fM = fG
du:
	kv = m.G0
	L = kv - 32
	m.G0 = L
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(kw)+8))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+5)))
	if kx&1 == 0 {
		goto dv
	}
dw:
	if ao != 536871040 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 8482065
	m.StepsLeft = b - 1
	kA = Fn2688(m, l0, cG, 171, L+16)
	a = m.M
	b = m.StepsLeft
	cH = kA
ab:
	m.G0 = L + 32
	if cH == 0 {
		f = bg
		goto b
	}
r:
	if cv&255 == 13 {
		goto dy
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if kI&4 != 0 {
		f = bg
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	if kK != 0 {
		goto s
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fU = *(*int32)(unsafe.Add(a, uint32(l0+kL<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fU
s:
	if (base.B2i32(int32(1)<<(uint(l4)%32)&792 == 0)|base.B2i32(9 < uint32(l4)))&base.B2i32(cK != 6) != 0 {
		goto ac
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+164)))
	if kN != 1 {
		goto ac
	}
	kO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = kO | 262144
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	kQ = kP | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(kQ)
ac:
	cI = 0
	m.StepsLeft = b - 1
	kR = Fn2722(m, l0, cI)
	a = m.M
	b = m.StepsLeft
	if kR == cI {
		f = cI
		goto b
	}
	fV = l0 + 628
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fW = 5
	le = *(*int64)(unsafe.Add(a, uint32(fV+kS<<(uint(fW)%32))))
	*(*uint32)(unsafe.Add(a, uint32(an)+8)) = uint32(le)
	kT = *(*int32)(unsafe.Add(a, uint32(l3)))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(fV+kU<<(uint(fW)%32))+4)))
	*(*uint32)(unsafe.Add(a, uint32(kT)+8)) = uint32(lf)
	kV = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(kV)+20))
	kW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	*(*int32)(unsafe.Add(a, uint32(kX))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = an + 12
	fX = 1
	kY = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = kY + fX
	f = fX
	goto b
di:
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fw - fx
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fy = (jZ + fx) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fy<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(fz)
	cv = fz
	goto dj
dk:
	if l4 == 2 {
		j2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
		cw = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j2 + cw
		j3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
		*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (j3 - cw) & 3
		j4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
		j5 = j4 | 64
		*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(j5)
		fC = 0
		fD = cw
		goto dl
	}
	fB = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 197, fB, 1)
	a = m.M
	b = m.StepsLeft
	f = fB
	goto b
dm:
	fH = 0
	if int32(uint32(be&16384)>>14)&base.B2i32(be&6 != fH) != 0 {
		goto dz
	}
	cz = fH
dA:
	cA = cz | cx&-7
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cB == 0 {
		goto dB
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+916)))
	kc = kb&249 | cz
	*(*uint8)(unsafe.Add(a, uint32(cB)+916)) = uint8(kc)
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bf = kd
	goto dn
dz:
	cz = 2
	goto dA
dB:
	ka = cA & 243
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ka)
	cD = cA
	goto Z
do:
	ki = fJ&249 | cy<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ki)
	goto aa
dp:
	ao = 0
	goto dq
dr:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(fL)+33)))
	if kt&64 == 0 {
		goto r
	}
	goto ds
dt:
	fM = 0
	goto du
ad:
	m.StepsLeft = b - 1
	kB = Fn2679(m, l0, ao, cG, fM, 126)
	a = m.M
	b = m.StepsLeft
	cH = kB
	goto ab
dv:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(fN)+33)))
	if ky&64 == 0 {
		goto ad
	}
	goto dw
dx:
	if ao != 536870925 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 8432773
	m.StepsLeft = b - 1
	kz = Fn2688(m, l0, cG, 171, L)
	a = m.M
	b = m.StepsLeft
	cH = kz
	goto ab
dy:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fO != 0 {
		goto dC
	}
	m.StepsLeft = b - 1
	kD = Fn3324(m, h, c+158, 1)
	a = m.M
	b = m.StepsLeft
	if kD == 0 {
		goto dD
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	fS = kE
dE:
	if fS&255 == 14 {
		goto dF
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 191, 192, fC, 1040)
	a = m.M
	b = m.StepsLeft
dD:
	f = 0
	goto b
dF:
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	if kG != 0 {
		goto s
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = *(*int32)(unsafe.Add(a, uint32(l0+kH<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fT
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fT
	goto s
dC:
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fO - fP
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fQ = (kC + fP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fQ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+158)) = uint8(fR)
	fS = fR
	goto dE
cy:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+136))
	k2 = *(*int32)(unsafe.Add(a, uint32(bi)+700))
	k3 = *(*int32)(unsafe.Add(a, uint32(bi)+704))
	*(*int32)(unsafe.Add(a, uint32(k2+k3<<2))) = fZ
	k4 = *(*int32)(unsafe.Add(a, uint32(bi)+704))
	*(*int32)(unsafe.Add(a, uint32(bi)+704)) = k4 + 1
	goto cz
cA:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	k5 = *(*int32)(unsafe.Add(a, uint32(bj)+140))
	k6 = *(*int32)(unsafe.Add(a, uint32(bj)+144))
	*(*int32)(unsafe.Add(a, uint32(k5+k6<<2))) = f0
	k7 = *(*int32)(unsafe.Add(a, uint32(bj)+144))
	*(*int32)(unsafe.Add(a, uint32(bj)+144)) = k7 + 1
	goto cB
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, iJ, c, d, U, g, j, V, iK, iL, iM, iN, dF, bM, iO, iP int32
	var iQ, iR, bN, iS, iT, bO, iU, dG, dH, iV, bP, iW, iX, bQ, iY, dI int32
	var dJ, aL, W, iZ, i0, aM, bR, i1, i2, i3, i4, i5, i6, i7, dK, i8 int32
	var dL, dM, dN, dO, i9, ja, dP, jb, dQ, jc, jd, dR, dS, je, jf, jg int32
	var jh, ji, jj, jk, dT, bS, jl, dU, jm, dV, B, dW, aN, k, dX, dY int32
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, dZ, jz, d0, d1 int32
	var aO, bT, aP, d2, bU, jA, jB, jC, h, jD, d3, bV, e, d4, d5, jE int32
	var d6, d7, jF, jG, aQ, d8, X, d9, jH, v, G, r, ag, jI, ah, jJ int32
	var ai, jK, aR, jL, aS, ea, aT, bW, eb, ec, aU, bX, jM, bY, aV, bZ int32
	var b0, H, ed, jN, jO, ee, b1, ef, eg, eh, ei, ej, jP, jQ, ek, el int32
	var b2, jR, Y, em, en, eo, aW, aX, jS, jT, aY, b3, ep, eq, jU, jV int32
	var jW, b4, jX, aj, er, es, jY, jZ, et, eu, ak, b5, j0, ev, j1, j2 int32
	var j3, j4, j5, z, j6, j7, j8, C, ew, j9, ka, kb, kc, kd, ke, ex int32
	var b6, kf, ey, kg, kh, I, ez, ki, kj, kk, eA, kl, b7, km, eB, kn int32
	var ko, kp, al, eC, Z, eD, kq, w, J, s, am, kr, an, ks, ao, kt int32
	var aZ, ku, a0, eE, a1, b8, eF, eG, a2, b9, kv, ca, a3, cb, cc, K int32
	var eH, kw, kx, eI, cd, eJ, eK, eL, eM, eN, ky, kz, eO, eP, ce, eQ int32
	var eR, kA, eS, eT, kB, eU, kC, kD, cf, eV, kE, eW, kF, eX, ap, kG int32
	var a4, eY, cg, eZ, ch, e0, ci, e1, e2, e3, kH, kI, a5, a6, kJ, e4 int32
	var e5, kK, e6, e7, e8, kL, kM, aq, e9, cj, fa, a7, ar, a8, kN, kO int32
	var fb, kP, kQ, kR, kS, fc, ck, fd, fe, L, ff, kT, fg, kU, kV, fh int32
	var kW, fi, fj, kX, kY, aa, fk, fl, fm, a9, ba, kZ, k0, bb, cl, fn int32
	var fo, k1, k2, k3, cm, k4, as, fp, fq, k5, k6, fr, fs, at, cn, k7 int32
	var ft, k8, k9, la, lb, lc, x, ld, le, lf, y, fu, lg, lh, li, lj int32
	var lk, ll, fv, lm, fw, ln, lo, lp, co, lq, lr, ls, lt, cp, lu, fx int32
	var lv, lw, N, fy, lx, ly, lz, fz, lA, cq, lB, fA, lC, lD, lE, ab int32
	var fB, lF, lG, lH, fC, cr, bc, cs, lI, fD, fE, lJ, fF, fG, lK, fH int32
	var lL, lM, fI, lN, lO, lP, lQ, lR, fJ, lS, lT, ct, lU, fK, fL, fM int32
	var fN, fO, fP, cu, fQ, fR, fS, fT, lV, fU, fV, lW, fW, lX, lY, fX int32
	var lZ, fY, fZ, f0, l8, l9, f1, f2, ma, f3, f4, f5, f6, mb, f7, mc int32
	var md, me, mf, mg, bd, mh, mi, be, mj, cv, f8, au, f9, cw, mk, ga int32
	var ml, mm, gb, mn, mo, mp, mq, mr, ms, cx, ac, mt, mu, gc, gd, mv int32
	var l, ge, gf, gg, mw, cy, gh, mx, my, mz, cz, mA, cA, mB, mC, mD int32
	var mE, mF, bf, mG, mH, mI, mJ, mK, bg, mL, gi, bh, mM, cB, av, cC int32
	var gj, mN, mO, bi, gk, cD, cE, gl, mP, mQ, mR, gm, mS, cF, mT, mU int32
	var mV, mW, gn, D, cG, q, O, t, aw, mX, ax, mY, ay, mZ, bj, m0 int32
	var bk, gp, bl, cH, gq, gr, bm, cI, m1, cJ, bn, cK, cL, gs, gt, P int32
	var Q, u, az, m2, aA, m3, aB, m4, bo, m5, bp, gu, bq, cM, gv, gw int32
	var br, cN, m6, cO, bs, cP, cQ, gx, m7, gy, gz, m8, gA, gB, gC, gD int32
	var m9, gE, gF, gG, na, gH, cR, gI, nb, gJ, gK, nc, aC, gL, nd, gM int32
	var gN, gO, ne, nf, bt, gP, ng, gQ, nh, ni, nj, nk, nl, gR, gS, gT int32
	var bu, gU, nm, cS, cT, cU, gV, gW, cV, nn, gX, gY, no, np, nq, R int32
	var cW, nr, ns, nt, gZ, g0, nu, cX, g1, E, g2, f, cY, g3, g4, g5 int32
	var g6, g7, nv, nw, A, nx, cZ, g8, g9, ny, i, ha, c0, c1, nz, o int32
	var F, nA, bv, hb, bw, hc, c2, hd, c3, he, hf, c4, nB, nC, hg, c5 int32
	var hh, c6, c7, hi, hj, nD, ad, c8, c9, da, db, hk, hl, dc, nE, hm int32
	var hn, ho, hp, aD, nF, nG, hq, hr, hs, nH, ht, hu, dd, de, hv, nI int32
	var hw, df, dg, dh, hx, nJ, nK, nL, nM, nN, nO, S, nP, nQ, hy, hz int32
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, hA, n2, n3, ae, n4 int32
	var n5, hB, n6, n7, n8, hC, n9, hD, oa, aE, di, ob, dj, bx, oc, aF int32
	var hE, dk, hF, hG, hH, hI, hJ, od, hK, hL, hM, hN, dl, dm, hO, hP int32
	var oe, hQ, hR, dn, hS, of, og, oh, oi, oj, ok, hT, hU, hV, hW, do int32
	var ol, dp, aG, dq, om, dr, ds, on, aH, hX, dt, hY, hZ, h0, h1, h2 int32
	var oo, h3, h4, h5, h6, du, dv, h7, h8, op, h9, ia, dw, ib, oq, or int32
	var os, ot, ou, ic, id, ie, ig, dx, ov, dy, ow, ox, oy, oz, oA, ih int32
	var oB, oC, aI, oD, ii, oE, oF, ij, oG, dz, ik, oH, af, oI, il, oJ int32
	var oK, oL, oM, oN, dA, im, aJ, in, dB, oO, io, oP, oQ, ip, oR, oS int32
	var oT, oU, iq, oV, oW, oX, oY, ir, oZ, o0, o1, o2, o3, o4, o5, by int32
	var o6, is, o7, o8, o9, pa, p, pb, it, bz, pc, pd, pe, iu, bA, pf int32
	var pg, ph, pi, pj, dC, aK, pk, iv, pl, pm, pn, po, bB, pp, pq, iw int32
	var pr, ps, pt, ix, pu, pv, bC, pw, iy, iz, px, py, iA, pz, pA, pB int32
	var T, iB, iC, bD, pC, pD, pE, iD, bE, pF, pG, pH, pI, iE, bF, pJ int32
	var pK, pL, iF, bG, pM, pN, pO, pP, pQ, pR, iG, bH, pS, pT, pU, iH int32
	var bI, pV, pW, pX, pY, pZ, p0, p1 int32
	var p2, iI, p3, p4, p5, dD, dE, p6, p7, bJ, bK, p8, bL, p9 int64
	_, _, _, _ = jM, kv, m1, m6
	n = 0
	iJ = m.G0
	c = iJ - 368
	m.G0 = c
	d = c + 124
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = l0 + 16
	j = l0 + 936
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	iK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = n
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(n)
	iL = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = iN
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c + 256
	dF = *(*int32)(unsafe.Add(a, uint32(V)+440))
	*(*int32)(unsafe.Add(a, uint32(V)+440)) = dF + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = n
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dF
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	if iO&4 != 0 {
		goto aC
	}
aD:
	aL = m.G0
	W = aL + -64
	m.G0 = W
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if iZ == -1 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if i1&4 != 0 {
		goto aF
	}
aG:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	dV = Fn3154(m, jm+280, bR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dV
	B = base.B2i32(dV != 0)
e:
	m.G0 = W - -64
	if B == 0 {
		T = n
		goto f
	}
	dW = 6
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	dX = l6 & 14
	if dX == dW {
		goto aH
	}
	if l6 == 5 {
		aO = dW
		goto r
	}
J:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if jy&64 != 0 {
		goto aI
	}
	if l6 != 2 {
		goto aJ
	}
	dZ = 2
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	d0 = 1
	if uint32(int32(uint32(jz)>>(uint(d0)%32))&3-d0) < uint32(dZ) {
		goto aK
	}
	d1 = 0
aL:
	aO = d1
r:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aP = int32(uint32(bT)>>1) & 3
	if aP != 2 {
		goto aM
	}
	bU = bT
aN:
	jA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jB = int32(uint32(jA)>>11)&8 | bU&247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(jB)
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(jC)+8))
	if l6 == 2 {
		goto aO
	}
	d3 = 0
aP:
	bV = bU & 8
	e = j - 936
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if d4 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	jF = Fn3341(m, j, c+336, d3)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		goto b
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	aQ = jG
aR:
	if l6 == 2 {
		goto aS
	}
	if aQ&255 == 15 {
		goto K
	}
	eC = 269
aT:
	m.StepsLeft = b - 1
	Fn11114(m, l0, eC, 0, 1)
	a = m.M
	b = m.StepsLeft
b:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	pB = pA&241 | aP<<1 | bV
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(pB)
	T = 0
f:
	iB = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if iB != c+256 {
		goto aU
	}
aV:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iC != 0 {
		goto aW
	}
aX:
	iD = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if iD != 0 {
		goto aY
	}
aZ:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if pI != 0 {
		goto a0
	}
a1:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if pR != 0 {
		goto a2
	}
a3:
	p0 = *(*int32)(unsafe.Add(a, uint32(d)))
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p1
	m.G0 = c + 368
	m.StepsLeft = b
	return T
a4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+68)))
	if iP&6656 != 512 {
		goto L
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bM)+60))
	if iQ == 0 {
		goto L
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if iR != 0 {
		goto a5
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bN + 20
	iS = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = iS
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = c + 148
	iT = *(*int32)(unsafe.Add(a, uint32(U)+80))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iU
	dG = *(*int32)(unsafe.Add(a, uint32(V)+444))
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(V)+444)) = dG + dH
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
L:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if iV != 0 {
		goto a4
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bP + 20
	iW = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = iW
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = c + 184
	iX = *(*int32)(unsafe.Add(a, uint32(U)+80))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = iY
	dI = *(*int32)(unsafe.Add(a, uint32(V)+444))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(V)+444)) = dI + dJ
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dI
	goto aD
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(W))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, i0, 133, W)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto e
aF:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+68)))
	if i2&6656 != 512 {
		goto M
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	if i3 == 0 {
		goto M
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if i4 == 0 {
		goto k
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i5 == -1 {
		goto a6
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	dK = Fn2640(m, i7, bR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dK
	if dK == 0 {
		goto a7
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if i8 == 0 {
		goto k
	}
	dL = 0
	dM = aL + -28
	dN = c + 148
	dO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(dO)+60))
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(dO)+68)))
	if ja&6144 != 0 {
		goto a8
	}
	dP = i9
a9:
	m.StepsLeft = b - 1
	Fn2725(m, dM, dN, dP)
	a = m.M
	b = m.StepsLeft
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if jb == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(dQ)+60))
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(dQ)+68)))
	if jd&6144 != 0 {
		goto ba
	}
	dR = jc
bb:
	dS = 0
	m.StepsLeft = b - 1
	je = Fn2726(m, dN, d, dM, dR, 5, -1, dS)
	a = m.M
	b = m.StepsLeft
	if je == dS {
		B = dL
		goto e
	}
M:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if jf == 0 {
		goto k
	}
	jg = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if jg == -1 {
		goto bc
	}
	ji = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.StepsLeft = b - 1
	dT = Fn2640(m, ji, jk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dT
	bS = 0
	if dT == bS {
		B = bS
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	dU = Fn3154(m, jl+280, bR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dU
	if dU == 0 {
		B = bS
		goto e
	}
	goto aG
a6:
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, i6, 133, aL+-48)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto e
a7:
	B = 0
	goto e
a8:
	dP = dL
	goto a9
ba:
	dR = 0
	goto bb
bc:
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, jh, 133, aL+-32)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if jn&7 != 0 {
		goto N
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	if dY != jo {
		goto N
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+460))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+32))
	if jr == 0 {
		goto J
	}
N:
	js = *(*int32)(unsafe.Add(a, uint32(dY)+24))
	jt = *(*int32)(unsafe.Add(a, uint32(aN)+160))
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jw = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jw
	p2 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = p2
	m.StepsLeft = b - 1
	jx = Fn3150(m, jv, ju, 536871016, 0, jt, js, c+112)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		goto J
	}
	T = n
	goto f
aI:
	aO = 2
	goto r
aJ:
	aO = 0
	goto r
aK:
	d1 = dZ
	goto aL
aM:
	d2 = bT&-7 | aO
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(d2)
	bU = d2
	goto aN
aO:
	jD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d3 = int32(uint32(jD^-1)>>14) & 1
	goto aP
aQ:
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = d4 - d5
	jE = *(*int32)(unsafe.Add(a, uint32(e)+752))
	d6 = (jE + d5) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = d6
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(d7)
	aQ = d7
	goto aR
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8468885
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8457766
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+96, 1)
	a = m.M
	b = m.StepsLeft
	goto b
be:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 117, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if pb != 0 {
		goto bf
	}
bg:
	dC = 0
	if p == dC {
		T = dC
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+164)))
	if pk != 1 {
		bB = aK
		goto s
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+4)))
	if pl&4 == 0 {
		bB = aK
		goto s
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(iv)+68)))
	if pm&7 != 1 {
		bB = aK
		goto s
	}
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+164)) = uint8(pn)
	po = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = po
s:
	pp = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+64))
	iw = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	pr = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if iw == pr {
		goto bh
	}
	ix = iw
bi:
	pu = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	*(*int32)(unsafe.Add(a, uint32(pu+ix<<2))) = pq
	pv = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = pv + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(g)))
	iy = *(*int32)(unsafe.Add(a, uint32(pw)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if iz&4096 != 0 {
		goto bj
	}
	iA = iz
bk:
	if iA&2048 != 0 {
		goto bl
	}
bm:
	T = l1
	goto f
O:
	p = 0
	goto c
d:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	pa = o9&241 | cU<<1 | gX
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(pa)
	goto O
l:
	o7 = *(*int32)(unsafe.Add(a, uint32(R)+148))
	o8 = 1
	*(*uint8)(unsafe.Add(a, uint32(o7))) = uint8(o8)
	goto d
bn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	is = 0
	m.StepsLeft = b - 1
	Fn11114(m, j, 134, is, 1)
	a = m.M
	b = m.StepsLeft
	p = is
	goto c
bp:
	o5 = m.G0
	by = o5 - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(by))) = bi
	m.StepsLeft = b - 1
	o6 = Fn10873(m, 8584077, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = o6
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if l6 != 2 {
		aC = cB
		goto m
	}
	av = e + 624
	cC = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gj = av + cC<<5
	if cB != 0 {
		goto br
	}
	cF = 0
	m.StepsLeft = b - 1
	mT = Fn3341(m, j, c+336, cF)
	a = m.M
	b = m.StepsLeft
	if mT == cF {
		p = cF
		goto c
	}
	mU = *(*int32)(unsafe.Add(a, uint32(e)+756))
	mV = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gn = mU + 1
	D = mV
	cG = mW
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gn
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (cG - 1) & 3
	q = e + 88
	O = *(*int32)(unsafe.Add(a, uint32(q)+532))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(O) < uint32(t) {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+92)))
	if mM == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+96)) = ac + 60
	goto P
bv:
	my = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if cz == 0 {
		goto bw
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l)+140))
	bg = *(*int32)(unsafe.Add(a, uint32(mK+cz<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = cz - 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+392)))
	if mL == 0 {
		goto Q
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if gi == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
Q:
	base.MemoryFill(m, bg, int32(0), int32(393))
	bh = bg
R:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = bh
	if bh != 0 {
		goto P
	}
	p = 0
	goto c
bx:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 263, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	ms = mr&241 | aP<<1 | bV
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ms)
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(cx)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
	if mt&8 == cx {
		goto bu
	}
	mu = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	gc = c + 296
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = gc
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(gd)
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(mv)+80))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+36))
	gg = gf + gd
	*(*int32)(unsafe.Add(a, uint32(ge)+36)) = gg
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(mw)+96)) = gc
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ac + 20
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = mu
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = gf
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gg != 0 {
		goto bv
	}
	mx = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, mx, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto c
u:
	f8 = c + 296
	au = j - 936
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+756))
	if f9 != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	mm = Fn3341(m, j, f8, 1)
	a = m.M
	b = m.StepsLeft
	gb = mm
bz:
	if gb == 0 {
		goto b
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+296)))
	if mn != 16 {
		goto bA
	}
	if cu == 0 {
		goto bB
	}
bC:
	mq = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*uint16)(unsafe.Add(a, uint32(h)+72)) = uint16(mq)
	goto t
bD:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fM, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto b
bE:
	mi = m.G0
	be = mi - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(be))) = K
	m.StepsLeft = b - 1
	mj = Fn10873(m, 8584077, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = mj
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	mg = m.G0
	bd = mg - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	m.StepsLeft = b - 1
	mh = Fn10873(m, 8584077, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = mh
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	mf = me&241 | aP<<1 | bV
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(mf)
	T = 0
	goto f
K:
	Z = e + 88
	eD = l0 + 628
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = *(*int32)(unsafe.Add(a, uint32(eD+kq<<5)))
	J = *(*int32)(unsafe.Add(a, uint32(Z)+532))
	s = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(J) < uint32(s) {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn10874(m, J, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if uint32((aQ-56)&255) < 16 {
		goto S
	}
	d8 = aQ & 255
	if uint32(d8-73) < 6 {
		goto S
	}
	switch d8 - 15 {
	case 0:
		goto K
	default:
		eC = 149
		goto aT
	case 2:
	}
S:
	X = e + 88
	d9 = l0 + 628
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = *(*int32)(unsafe.Add(a, uint32(d9+jH<<5)))
	G = *(*int32)(unsafe.Add(a, uint32(X)+532))
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(G) < uint32(r) {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn10874(m, G, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(ed) <= uint32(H) {
		goto bF
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	jO = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	ee = *(*int32)(unsafe.Add(a, uint32(jO+H<<2)))
	m.StepsLeft = b - 1
	b1 = Fn3281(m, e+24, H, v, ee, v-ee, l0+1028)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto bJ
	}
	ei = 1073741823
	if uint32(b1-ei) < 3221225472 {
		b2 = ei
		goto U
	}
	ej = 1073741823
	jP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+52))
	ek = jQ + b1
	if uint32(ej) <= uint32(ek) {
		goto bK
	}
	el = ek
bL:
	b2 = el
U:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = jN + H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	jR = m.G0
	Y = jR - 32
	m.G0 = Y
	em = l0 + 624
	en = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eo = en << 5
	aW = em + eo
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if uint32((aX-17)&255) <= 1 {
		goto bM
	}
	m.StepsLeft = b - 1
	jZ = Fn3364(m, aX&255)
	a = m.M
	b = m.StepsLeft
	et = aX
	eu = eo
	ak = jZ
bN:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+eu+628)))
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+5)))
	if j1&1 == 0 {
		goto bO
	}
bP:
	if ak == 536871040 {
		goto bQ
	}
	if ak != 536870925 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 8432773
	m.StepsLeft = b - 1
	j3 = Fn2688(m, l0, b5, 171, Y)
	a = m.M
	b = m.StepsLeft
	if j3 == 0 {
		goto v
	}
	z = 536870925
w:
	m.G0 = Y + 32
	if z == 0 {
		goto b
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j7 = *(*int32)(unsafe.Add(a, uint32(d9+j6<<5)))
	j8 = m.G0
	C = j8 - 32
	m.G0 = C
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+92)))
	if j9 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn10874(m, aU, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn10874(m, aR, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn10874(m, ai, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, ah, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ag = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(ag+G<<2)))
	if uint32(jI) <= uint32(v) {
		goto bW
	}
	aS = 0
bX:
	ea = r - 2
	if uint32(ea) <= uint32(aS) {
		goto bY
	}
	aT = aS
	bW = ea
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = 1
	ec = int32(uint32(bW-aT)>>(uint(eb)%32)) + aT
	aU = ec + eb
	if uint32(r) <= uint32(aU) {
		goto bS
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag+aU<<2)))
	jM = base.B2i32(uint32(v) < uint32(bX))
	if uint32(v) < uint32(bX) {
		goto b0
	}
	bY = bW
b1:
	if uint32(v) < uint32(bX) {
		goto b2
	}
	aV = aU
b3:
	if uint32(aV) < uint32(bY) {
		aT = aV
		bW = bY
		goto bZ
	}
	bZ = aV
b4:
	*(*int32)(unsafe.Add(a, uint32(X)+532)) = bZ
	b0 = bZ
W:
	H = b0
	goto T
bW:
	ah = G + 1
	if uint32(r) <= uint32(ah) {
		goto bV
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ag+ah<<2)))
	if uint32(v) < uint32(jJ) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(X)+532)) = ah
	ai = G + 2
	if uint32(r) <= uint32(ai) {
		goto bU
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ag+ai<<2)))
	if uint32(v) < uint32(jK) {
		b0 = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X)+532)) = ai
	aR = G + 3
	if uint32(r) <= uint32(aR) {
		goto bT
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ag+aR<<2)))
	if uint32(v) < uint32(jL) {
		b0 = ai
		goto W
	}
	aS = aR
	goto bX
b5:
	H = G
	goto T
bY:
	bZ = aS
	goto b4
b0:
	bY = ec
	goto b1
b2:
	aV = aT
	goto b3
bJ:
	ef = 1073741823
	eg = b1 + 1
	if uint32(ef) <= uint32(eg) {
		goto b6
	}
	eh = eg
b7:
	b2 = eh
	goto U
b6:
	eh = ef
	goto b7
bK:
	el = ej
	goto bL
b8:
	m.StepsLeft = b - 1
	Fn10874(m, b3, eq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	jS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if aY&-268435456 == 268435456 {
		goto b9
	}
	b4 = aY & -268238848
	if b4 != 537001984 {
		goto ca
	}
	aj = 2
n:
	if aj != jT-jS {
		goto cb
	}
	er = aX
cc:
	es = en << 5
	jY = *(*int32)(unsafe.Add(a, uint32(em+es)+16))
	et = er
	eu = es
	ak = jY
	goto bN
b9:
	b3 = aY & 268435455
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+276))
	if uint32(eq) <= uint32(b3) {
		goto b8
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ep)+272))
	jV = *(*int32)(unsafe.Add(a, uint32(jU+b3<<2)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	aj = jW
	goto n
cd:
	aj = 3
	goto n
ca:
	if b4 == 536936448 {
		aj = 1
		goto n
	}
	if b4 != 536870912 {
		goto cd
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aY&65535*12)+uint32(_consts[17])))
	aj = jX
	goto n
cb:
	er = 126
	goto cc
v:
	z = 0
	goto w
bQ:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 8482065
	m.StepsLeft = b - 1
	j5 = Fn2688(m, l0, b5, 171, Y+16)
	a = m.M
	b = m.StepsLeft
	if j5 != 0 {
		z = 536871040
		goto w
	}
	goto v
V:
	m.StepsLeft = b - 1
	j4 = Fn2679(m, l0, ak, b5, l5, et&255)
	a = m.M
	b = m.StepsLeft
	if j4 == 0 {
		goto v
	}
	z = ak
	goto w
bO:
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+33)))
	if j2&64 == 0 {
		goto V
	}
	goto bP
ce:
	if al == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(h)+70)) = 65537
	goto t
h:
	m.G0 = C + 32
	goto ce
cf:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kp = 1
	*(*uint8)(unsafe.Add(a, uint32(ko)+73)) = uint8(kp)
	al = 0
	goto h
cg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(kh)+104))
	ez = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ez == ki {
		goto ci
	}
	eA = ez
cj:
	kl = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(kl+eA<<2))) = z
	b7 = 1
	km = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = km + b7
	if z == 536870925 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = z
	al = b7
	goto h
cl:
	al = 0
	goto h
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+92)))
	if kf == 0 {
		goto cg
	}
	ey = 0
	m.StepsLeft = b - 1
	kg = Fn2726(m, b6+60, b6, C+4, z, ey, j7, ey)
	a = m.M
	b = m.StepsLeft
	if kg != 0 {
		goto ch
	}
	goto cl
bR:
	m.StepsLeft = b - 1
	Fn2725(m, C+4, ew+60, z)
	a = m.M
	b = m.StepsLeft
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	if ka == 1 {
		goto cm
	}
	kc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if kc == 0 {
		goto x
	}
	kd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	if uint32(ke) < 2 {
		goto x
	}
cn:
	ex = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 161, ex)
	a = m.M
	b = m.StepsLeft
	al = ex
	goto h
cm:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+29)))
	if kb != 0 {
		goto cn
	}
	goto x
ci:
	m.StepsLeft = b - 1
	kj = Fn2018(m, I)
	a = m.M
	b = m.StepsLeft
	if kj == 0 {
		goto cf
	}
	kk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eA = kk
	goto cj
ck:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kn = *(*int32)(unsafe.Add(a, uint32(eB)+168))
	*(*int32)(unsafe.Add(a, uint32(eB)+168)) = kn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	al = b7
	goto h
X:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(eH) <= uint32(K) {
		goto bE
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	kx = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	eI = *(*int32)(unsafe.Add(a, uint32(kx+K<<2)))
	m.StepsLeft = b - 1
	cd = Fn3281(m, e+24, K, w, eI, w-eI, l0+1028)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto co
	}
	eM = 1073741823
	if uint32(cd-eM) < 3221225472 {
		ce = eM
		goto Y
	}
	eN = 1073741823
	ky = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+52))
	eO = kz + cd
	if uint32(eN) <= uint32(eO) {
		goto cp
	}
	eP = eO
cq:
	ce = eP
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ce
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = kw + K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if eQ != 0 {
		goto cr
	}
	eT = c + 296
	m.StepsLeft = b - 1
	kB = Fn3341(m, j, eT, 1)
	a = m.M
	b = m.StepsLeft
	if kB == 0 {
		goto b
	}
	eU = eT
cs:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if kC != 16 {
		goto ct
	}
	if l6 != 9 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+48, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cu:
	m.StepsLeft = b - 1
	Fn10874(m, a2, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, aZ, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn10874(m, ao, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	Fn10874(m, an, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	am = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(am+J<<2)))
	if uint32(kr) <= uint32(w) {
		goto cy
	}
	a0 = 0
cz:
	eE = s - 2
	if uint32(eE) <= uint32(a0) {
		goto cA
	}
	a1 = a0
	b8 = eE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 1
	eG = int32(uint32(b8-a1)>>(uint(eF)%32)) + a1
	a2 = eG + eF
	if uint32(s) <= uint32(a2) {
		goto cu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(am+a2<<2)))
	kv = base.B2i32(uint32(w) < uint32(b9))
	if uint32(w) < uint32(b9) {
		goto cC
	}
	ca = b8
cD:
	if uint32(w) < uint32(b9) {
		goto cE
	}
	a3 = a2
cF:
	if uint32(a3) < uint32(ca) {
		a1 = a3
		b8 = ca
		goto cB
	}
	cb = a3
cG:
	*(*int32)(unsafe.Add(a, uint32(Z)+532)) = cb
	cc = cb
Z:
	K = cc
	goto X
cy:
	an = J + 1
	if uint32(s) <= uint32(an) {
		goto cx
	}
	ks = *(*int32)(unsafe.Add(a, uint32(am+an<<2)))
	if uint32(w) < uint32(ks) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+532)) = an
	ao = J + 2
	if uint32(s) <= uint32(ao) {
		goto cw
	}
	kt = *(*int32)(unsafe.Add(a, uint32(am+ao<<2)))
	if uint32(w) < uint32(kt) {
		cc = an
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+532)) = ao
	aZ = J + 3
	if uint32(s) <= uint32(aZ) {
		goto cv
	}
	ku = *(*int32)(unsafe.Add(a, uint32(am+aZ<<2)))
	if uint32(w) < uint32(ku) {
		cc = ao
		goto Z
	}
	a0 = aZ
	goto cz
cH:
	K = J
	goto X
cA:
	cb = a0
	goto cG
cC:
	ca = eG
	goto cD
cE:
	a3 = a1
	goto cF
co:
	eJ = 1073741823
	eK = cd + 1
	if uint32(eJ) <= uint32(eK) {
		goto cI
	}
	eL = eK
cJ:
	ce = eL
	goto Y
cI:
	eL = eJ
	goto cJ
cp:
	eP = eN
	goto cq
cr:
	eR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = eQ - eR
	kA = *(*int32)(unsafe.Add(a, uint32(e)+752))
	eS = (kA + eR) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = eS
	eU = e + eS<<5 + 624
	goto cs
ct:
	kD = *(*int32)(unsafe.Add(a, uint32(e)+756))
	cf = 1
	eV = kD + cf
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = eV
	kE = *(*int32)(unsafe.Add(a, uint32(e)+752))
	eW = (kE - cf) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = eW
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(kF)
	switch l6 - 2 {
	case 0, 1, 2, 4:
		eX = cf
		goto cK
	default:
	case 6:
		goto bd
	}
	eX = 0
cK:
	ap = e + 624
	kG = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(kG)+104))
	eY = eW
	cg = eV
	eZ = eX
	ch = n
	e0 = n
	ci = n
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg != 0 {
		goto cM
	}
	m.StepsLeft = b - 1
	kH = Fn3341(m, j, c+366, 1)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto b
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+366)))
	a5 = kI
cN:
	a6 = a5 & 255
	if a6 != 9 {
		a7 = a5
		ar = eZ
		goto y
	}
	if l6 == 9 {
		goto cO
	}
	if ch&1 != 0 {
		goto cP
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kJ | 4194304
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if e4 != 0 {
		goto cQ
	}
	e8 = 0
	m.StepsLeft = b - 1
	kL = Fn3341(m, j, c+366, e8)
	a = m.M
	b = m.StepsLeft
	if kL == e8 {
		goto b
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+366)))
	aq = kM
cR:
	e9 = 1
	if uint32((aq-56)&255) < 16 {
		a7 = aq
		ar = e9
		goto y
	}
	cj = aq & 255
	if int32(1)<<(uint(cj)%32)&141312 != 0 {
		goto cS
	}
	fa = 0
cT:
	if base.B2i32(uint32(cj-73) < 6)|fa != 0 {
		a7 = aq
		ar = e9
		goto y
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 116, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cU:
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc)+73)) = uint8(md)
	goto b
cV:
	if a5&255 == 9 {
		goto cW
	}
	f7 = 161
cX:
	m.StepsLeft = b - 1
	Fn11114(m, l0, f7, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cY:
	cv = 0
	goto u
cM:
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = cg - e1
	e2 = (eY + e1) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+e2<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+366)) = uint8(e3)
	a5 = e3
	goto cN
y:
	a8 = a7 & 255
	switch a8 - 11 {
	case 0, 2:
		goto cZ
	default:
	}
	if base.B2i32(uint32((a7-56)&255) < 16)|base.B2i32(uint32(a8-73) < 6)|base.B2i32(a8 == 17) == 0 {
		goto c0
	}
	kY = m.G0
	aa = kY - 32
	m.G0 = aa
	fk = l0 + 624
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fm = fl << 5
	a9 = fk + fm
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-17)&255) <= 1 {
		goto c1
	}
	m.StepsLeft = b - 1
	k6 = Fn3364(m, ba&255)
	a = m.M
	b = m.StepsLeft
	fr = ba
	fs = fm
	at = k6
c2:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+fs+628)))
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(k7)+8))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+5)))
	if k8&1 == 0 {
		goto c3
	}
c4:
	if at == 536871040 {
		goto c5
	}
	if at != 536870925 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8432773
	m.StepsLeft = b - 1
	la = Fn2688(m, l0, cn, 171, aa)
	a = m.M
	b = m.StepsLeft
	if la == 0 {
		goto z
	}
	x = 536870925
A:
	m.G0 = aa + 32
	if x == 0 {
		goto b
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	le = *(*int32)(unsafe.Add(a, uint32(eD+ld<<5)))
	lf = m.G0
	y = lf - 32
	m.G0 = y
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+92)))
	if lg != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cP:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cQ:
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = e4 - e5
	kK = *(*int32)(unsafe.Add(a, uint32(e)+752))
	e6 = (kK + e5) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = e6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+e6<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+366)) = uint8(e7)
	aq = e7
	goto cR
cS:
	fa = base.B2i32(uint32(cj) <= 17)
	goto cT
B:
	lI = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if 65536 <= uint32(lI) {
		goto c7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if fD != 0 {
		goto c8
	}
	fG = c + 296
	m.StepsLeft = b - 1
	lK = Fn3341(m, j, fG, 1)
	a = m.M
	b = m.StepsLeft
	if lK == 0 {
		goto b
	}
	fH = fG
c9:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if lL != 110 {
		goto da
	}
	if bc|base.B2i32(a6 == 9) != 0 {
		goto cV
	}
	if ci == 0 {
		goto db
	}
dc:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+88)))
	lR = lQ | 8
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(lR)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(fJ)+156))
	lT = *(*int32)(unsafe.Add(a, uint32(fJ)+152))
	ct = 0
	m.StepsLeft = b - 1
	lU = Fn2781(m, l0, ct, l5, 1, ct)
	a = m.M
	b = m.StepsLeft
	if lU == ct {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+152))
	if lT != fL {
		goto dd
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fK)+156))
	if fM != lS {
		goto bD
	}
	fN = 1
	fO = fN
	fP = 0
	cu = fN
de:
	fQ = 9
	fR = base.B2i32(a6 == fQ)
	if l6 == fQ {
		cv = fR
		goto u
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if fS != 0 {
		goto df
	}
	fV = c + 296
	m.StepsLeft = b - 1
	lW = Fn3341(m, j, fV, 1)
	a = m.M
	b = m.StepsLeft
	if lW == 0 {
		goto b
	}
	fW = fV
dg:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if lX != 3 {
		goto dh
	}
	if a6 == 9 {
		goto be
	}
	fY = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if fY != 0 {
		goto di
	}
	f0 = c + 366
	m.StepsLeft = b - 1
	l8 = Fn3341(m, j, f0, 1)
	a = m.M
	b = m.StepsLeft
	if l8 == 0 {
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	f1 = 1
	f2 = l9 + f1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = f2
	ma = *(*int32)(unsafe.Add(a, uint32(e)+752))
	f3 = (ma - f1) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = f3
	f4 = f3
	f5 = f2
	f6 = f0
dj:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if mb != 16 {
		eY = f4
		cg = f5
		eZ = fO
		ch = fP
		e0 = bc
		ci = cu
		goto cL
	}
	goto cY
cZ:
	if ch&1 != 0 {
		goto dk
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+88)))
	kO = kN | 16
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(kO)
	fb = *(*int32)(unsafe.Add(a, uint32(g)))
	kP = *(*int32)(unsafe.Add(a, uint32(fb)+156))
	kQ = *(*int32)(unsafe.Add(a, uint32(fb)+152))
	if a8 == 11 {
		goto dl
	}
	m.StepsLeft = b - 1
	kS = Fn2816(m, l0, 1, l5)
	a = m.M
	b = m.StepsLeft
	fc = kS
dm:
	if fc == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	fd = *(*int32)(unsafe.Add(a, uint32(ck)+152))
	if kQ != fd {
		goto dn
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+156))
	if kP != fe {
		goto do
	}
	L = *(*int32)(unsafe.Add(a, uint32(ck)+104))
	ff = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ff == kT {
		goto dp
	}
	fh = ff
dq:
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(kW+fh<<2))) = fi
	fj = 1
	kX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = kX + fj
	cr = fj
	bc = e0
	cs = fi
	goto B
dk:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
dl:
	m.StepsLeft = b - 1
	kR = Fn2815(m, l0, 1, l5)
	a = m.M
	b = m.StepsLeft
	fc = kR
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fd, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto b
do:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fe, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto b
dp:
	fg = 3
	m.StepsLeft = b - 1
	kU = Fn11094(m, L, 2, fg, fg, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if kU == 0 {
		goto cU
	}
	kV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fh = kV
	goto dq
c0:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 247, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
dr:
	m.StepsLeft = b - 1
	Fn10874(m, cl, fo)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	kZ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if bb&-268435456 == 268435456 {
		goto ds
	}
	cm = bb & -268238848
	if cm != 537001984 {
		goto dt
	}
	as = 2
o:
	if as != k0-kZ {
		goto du
	}
	fp = ba
dv:
	fq = fl << 5
	k5 = *(*int32)(unsafe.Add(a, uint32(fk+fq)+16))
	fr = fp
	fs = fq
	at = k5
	goto c2
ds:
	cl = bb & 268435455
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+276))
	if uint32(fo) <= uint32(cl) {
		goto dr
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fn)+272))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+cl<<2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	as = k3
	goto o
dw:
	as = 3
	goto o
dt:
	if cm == 536936448 {
		as = 1
		goto o
	}
	if cm != 536870912 {
		goto dw
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bb&65535*12)+uint32(_consts[17])))
	as = k4
	goto o
du:
	fp = 126
	goto dv
z:
	x = 0
	goto A
c5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 8482065
	m.StepsLeft = b - 1
	lc = Fn2688(m, l0, cn, 171, aa+16)
	a = m.M
	b = m.StepsLeft
	if lc != 0 {
		x = 536871040
		goto A
	}
	goto z
aa:
	m.StepsLeft = b - 1
	lb = Fn2679(m, l0, at, cn, l5, fr&255)
	a = m.M
	b = m.StepsLeft
	if lb == 0 {
		goto z
	}
	x = at
	goto A
c3:
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(ft)+33)))
	if k9&64 == 0 {
		goto aa
	}
	goto c4
dx:
	if ab == 0 {
		goto b
	}
	fB = 0
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+367)))
	if lF != 1 {
		cr = ar
		bc = fB
		cs = fB
		goto B
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+88)))
	lH = lG | 32
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(lH)
	fC = 1
	cr = ar
	bc = fC
	cs = fC
	goto B
g:
	m.G0 = y + 32
	goto dx
dy:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = 1
	*(*uint8)(unsafe.Add(a, uint32(lD)+73)) = uint8(lE)
	ab = 0
	goto g
dz:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(lw)+104))
	fy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fy == lx {
		goto dA
	}
	fz = fy
dB:
	lA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(lA+fz<<2))) = x
	cq = 1
	lB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = lB + cq
	if x == 536870925 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = x
	ab = cq
	goto g
ac:
	ab = 0
	goto g
C:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+92)))
	if lu == 0 {
		goto dz
	}
	fx = 0
	m.StepsLeft = b - 1
	lv = Fn2726(m, cp+60, cp, y+4, x, fx, le, fx)
	a = m.M
	b = m.StepsLeft
	if lv != 0 {
		goto ab
	}
	goto ac
c6:
	m.StepsLeft = b - 1
	Fn2725(m, y+4, fu+60, x)
	a = m.M
	b = m.StepsLeft
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if lh == 1 {
		goto dD
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if lj == 0 {
		goto C
	}
	lk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	if uint32(ll) < 2 {
		goto C
	}
dE:
	if ar&1 != 0 {
		goto dF
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(lm)+8))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+5)))
	if ln&1 == 0 {
		goto dG
	}
dH:
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	co = Fn3183(m, lp+240, x)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	m.StepsLeft = b - 1
	ls = Fn2693(m, l0, 214, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	if ls == 0 {
		goto ac
	}
dJ:
	lt = 1
	*(*uint8)(unsafe.Add(a, uint32(c+367))) = uint8(lt)
	goto ab
dD:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(y)+29)))
	if li != 0 {
		goto dE
	}
	goto C
dF:
	fv = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 161, fv)
	a = m.M
	b = m.StepsLeft
	ab = fv
	goto g
dG:
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(fw)+33)))
	if lo&64 == 0 {
		goto dJ
	}
	goto dH
dI:
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lr = 1
	*(*uint8)(unsafe.Add(a, uint32(lq)+73)) = uint8(lr)
	ab = 0
	goto g
dA:
	m.StepsLeft = b - 1
	ly = Fn2018(m, N)
	a = m.M
	b = m.StepsLeft
	if ly == 0 {
		goto dy
	}
	lz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fz = lz
	goto dB
dC:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(fA)+168))
	*(*int32)(unsafe.Add(a, uint32(fA)+168)) = lC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	ab = cq
	goto g
c7:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 292, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
c8:
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = fD - fE
	lJ = *(*int32)(unsafe.Add(a, uint32(e)+752))
	fF = (lJ + fE) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = fF
	fH = ap + fF<<5
	goto c9
da:
	lM = *(*int32)(unsafe.Add(a, uint32(e)+756))
	fI = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = lM + fI
	lN = *(*int32)(unsafe.Add(a, uint32(e)+752))
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (lN - fI) & 3
	fO = cr
	fP = cs
	cu = ci
	goto de
db:
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+4)))
	lP = lO - 1
	*(*uint16)(unsafe.Add(a, uint32(h)+70)) = uint16(lP)
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fL, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto b
df:
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = fS - fT
	lV = *(*int32)(unsafe.Add(a, uint32(e)+752))
	fU = (lV + fT) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = fU
	fW = ap + fU<<5
	goto dg
dh:
	lY = *(*int32)(unsafe.Add(a, uint32(e)+756))
	fX = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = lY + fX
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+752))
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (lZ - fX) & 3
	cv = fR
	goto u
di:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+752))
	f4 = fZ
	f5 = fY
	f6 = ap + (fZ+1)&3<<5
	goto dj
cW:
	f7 = 278
	goto cX
by:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(au)+756)) = f9 - cw
	mk = *(*int32)(unsafe.Add(a, uint32(au)+752))
	ga = (mk + cw) & 3
	*(*int32)(unsafe.Add(a, uint32(au)+752)) = ga
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(au+ga<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(ml)
	gb = cw
	goto bz
bA:
	if l6 != 9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+80, 1)
	a = m.M
	b = m.StepsLeft
	goto b
bB:
	mo = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	mp = mo - cv
	*(*uint16)(unsafe.Add(a, uint32(h)+70)) = uint16(mp)
	goto bC
bw:
	mA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cA = mA + 1
	mB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(mB) < uint32(cA) {
		goto dK
	}
dL:
	mD = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if uint32(mD) < uint32(cA) {
		goto dM
	}
dN:
	m.StepsLeft = b - 1
	bf = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		base.MemoryFill(m, bf, int32(0), int32(400))
		mG = *(*int32)(unsafe.Add(a, uint32(l)))
		mH = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(mG+mH<<2))) = bf
		mI = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = mI + 1
		bh = bf
		goto R
	}
ad:
	mJ = 1
	*(*uint8)(unsafe.Add(a, uint32(mz)+73)) = uint8(mJ)
	bh = 0
	goto R
dK:
	m.StepsLeft = b - 1
	mC = Fn2953(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if mC == 0 {
		goto ad
	}
	goto dL
dM:
	mE = *(*int32)(unsafe.Add(a, uint32(l)+144))
	m.StepsLeft = b - 1
	mF = Fn2953(m, l+140, cA-mE)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		goto ad
	}
	goto dN
m:
	if aC != 0 {
		goto dO
	}
	gO = 0
	m.StepsLeft = b - 1
	ne = Fn3341(m, j, c+367, 1)
	a = m.M
	b = m.StepsLeft
	if ne == gO {
		p = gO
		goto c
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+367)))
	bt = nf
dP:
	if bt&255 != 13 {
		goto dQ
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nl = *(*int32)(unsafe.Add(a, uint32(l0+nk<<5+628)))
	gR = nl
dR:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = 32772
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(gT)+33)))
	cS = base.B2i32(bu&gU == gU)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	cU = int32(uint32(cT)>>1) & 3
	if cU != 2 {
		goto dS
	}
	cV = cT
dT:
	nn = cV & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(nn)
	gX = cV & 8
	if bt&255 == 13 {
		goto dU
	}
	g7 = 0
	m.StepsLeft = b - 1
	nv = Fn2781(m, l0, l4, cS, 1, g7)
	a = m.M
	b = m.StepsLeft
	if nv == g7 {
		goto d
	}
	nw = *(*int32)(unsafe.Add(a, uint32(g)))
	A = nw
p:
	nx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	g8 = 32772
	g9 = 0
	if base.B2i32(cZ&g8 != g8)&(base.B2i32(cZ&6 == g9)|base.B2i32(cZ&16384 == g9)) != 0 {
		ae = A
		goto D
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(A)+92)))
	if ny == 0 {
		goto bn
	}
	i = c + 336
	ha = A + 60
	c0 = 536871015
	c1 = 0
	nz = m.G0
	o = nz - 16
	F = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+392)))
	if nA != 0 {
		goto dV
	}
	hn = *(*int32)(unsafe.Add(a, uint32(F)))
	ho = hn << 4
	if hn != 0 {
		goto dW
	}
dX:
	nH = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(nH)
	ht = ho + F + 8
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ht
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hu
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(i))) = hu
ae:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+360)))
	if nJ == 1 {
		goto dY
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if nL == 0 {
		goto af
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+348))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1 < uint32(nN) {
		goto ag
	}
af:
	m.StepsLeft = b - 1
	nO = Fn2726(m, ha, A, c+336, 536871015, 3, -1, 1)
	a = m.M
	b = m.StepsLeft
	if nO == 0 {
		goto d
	}
ag:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	nP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+4))
	hy = 32772
	if nQ&hy != hy {
		ae = S
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871015
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(S)+20))
	nR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nR)+4)))
	if nS&7 != 0 {
		goto ah
	}
	nT = *(*int32)(unsafe.Add(a, uint32(S)+96))
	if hz != nT {
		goto ah
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+460))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+32))
	if nW == 0 {
		ae = S
		goto D
	}
ah:
	nX = *(*int32)(unsafe.Add(a, uint32(hz)+24))
	nY = *(*int32)(unsafe.Add(a, uint32(S)+160))
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n1
	p9 = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p9
	hA = 0
	m.StepsLeft = b - 1
	n2 = Fn3150(m, n0, nZ, 536871015, hA, nY, nX, c+16)
	a = m.M
	b = m.StepsLeft
	if n2 == hA {
		goto d
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = n3
D:
	n4 = base.B2i32(l6 == 2)
	if n4 == 0 {
		goto dZ
	}
d0:
	hB = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(hB)+33)))
	n7 = n6 & 65023
	*(*uint16)(unsafe.Add(a, uint32(hB)+33)) = uint16(n7)
	if l6 == 2 {
		goto d1
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(g)))
	hC = n8
d2:
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hD = 0
	m.StepsLeft = b - 1
	oa = Fn3164(m, hC, n9, hD)
	a = m.M
	b = m.StepsLeft
	if oa == hD {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ob = m.G0
	dj = ob - 32
	m.G0 = dj
	bx = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(di)+20))
	if oc == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(di)+16))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(di)+8)))
	dk = int32(base.Ui32(int32(2107560900)) >> (uint(hE) % 32))
	hF = *(*int32)(unsafe.Add(a, uint32(aF+dk<<2)))
	if hF == 0 {
		goto i
	}
	hG = 32 - hE
	if aF != 0 {
		goto d3
	}
	hH = 0
d4:
	hI = aF + hH<<2
	if hF&-2 == 2107560900 {
		goto d5
	}
d6:
	hK = -1
	hL = int32(int64(hK<<(uint(hG)%32)) ^ int64(hK))
	hM = hL & (dk + 1)
	hN = *(*int32)(unsafe.Add(a, uint32(aF+hM<<2)))
	if hN == 0 {
		goto i
	}
	dl = 2
	dm = hM
	hO = hN
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hO&-2 == 2107560900 {
		goto d8
	}
d9:
	hQ = (dl + dm) & hL
	hR = *(*int32)(unsafe.Add(a, uint32(aF+hQ<<2)))
	if hR != 0 {
		dl = dl + 1
		dm = hQ
		hO = hR
		goto d7
	}
i:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	if oi&16 != 0 {
		goto E
	}
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+68)))
	if oj&7 == 3 {
		goto E
	}
	dp = 1
ai:
	m.G0 = dj + 32
	if dp == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	om = m.G0
	dr = om - 32
	m.G0 = dr
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	on = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if on == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+8)))
	dt = int32(base.Ui32(int32(79752416)) >> (uint(hX) % 32))
	hY = *(*int32)(unsafe.Add(a, uint32(aH+dt<<2)))
	if hY == 0 {
		goto j
	}
	hZ = 32 - hX
	if aH != 0 {
		goto ea
	}
	h0 = 0
eb:
	h1 = aH + h0<<2
	if hY&-2 == 79752416 {
		goto ec
	}
ed:
	h3 = -1
	h4 = int32(int64(h3<<(uint(hZ)%32)) ^ int64(h3))
	h5 = h4 & (dt + 1)
	h6 = *(*int32)(unsafe.Add(a, uint32(aH+h5<<2)))
	if h6 == 0 {
		goto j
	}
	du = 2
	dv = h5
	h7 = h6
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h7&-2 == 79752416 {
		goto ef
	}
eg:
	h9 = (du + dv) & h4
	ia = *(*int32)(unsafe.Add(a, uint32(aH+h9<<2)))
	if ia != 0 {
		du = du + 1
		dv = h9
		h7 = ia
		goto ee
	}
j:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+5)))
	if ot&16 != 0 {
		goto aj
	}
	dy = 1
ak:
	m.G0 = dr + 32
	if dy == 0 {
		goto d
	}
d1:
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+96))
	m.StepsLeft = b - 1
	oy = Fn2633(m, l0, ox)
	a = m.M
	b = m.StepsLeft
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	oA = oz&241 | cU<<1 | gX
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(oA)
	ih = 0
	if oy == ih {
		p = ih
		goto c
	}
	if 1 < uint32(l6) {
		goto F
	}
	oB = *(*int32)(unsafe.Add(a, uint32(k)+60))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+69)))
	if oC&24 != 0 {
		goto eh
	}
	aI = oB
ei:
	if base.B2i32(aI == 0)|(bu&256|nm&64) != 0 {
		goto F
	}
	oD = *(*int32)(unsafe.Add(a, uint32(g)))
	ii = *(*int32)(unsafe.Add(a, uint32(oD)+8))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+5)))
	if oE&1 == 0 {
		goto ej
	}
ek:
	ij = 0
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dz = *(*int32)(unsafe.Add(a, uint32(l0+oG<<5+628)))
	if l6 != 0 {
		goto el
	}
	ik = cS
em:
	oH = m.G0
	af = oH - 32
	m.G0 = af
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	il = *(*int32)(unsafe.Add(a, uint32(oI)+8))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(il)+5)))
	if oJ&1 == 0 {
		goto en
	}
eo:
	if aI != 536871040 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 8482065
	m.StepsLeft = b - 1
	oM = Fn2688(m, l0, dz, 171, af+16)
	a = m.M
	b = m.StepsLeft
	dA = oM
al:
	m.G0 = af + 32
	if dA == 0 {
		p = ij
		goto c
	}
F:
	if bt&255 == 13 {
		goto eq
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if oV&4 != 0 {
		p = 0
		goto c
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+4))
	if oX != 0 {
		goto G
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ir = *(*int32)(unsafe.Add(a, uint32(l0+oY<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ir
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ir
G:
	if (base.B2i32(int32(1)<<(uint(l6)%32)&792 == 0)|base.B2i32(9 < uint32(l6)))&base.B2i32(dX != 6) != 0 {
		goto am
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(g)))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ)+164)))
	if o0 != 1 {
		goto am
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o1 | 262144
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+68)))
	o3 = o2 | 8
	*(*uint16)(unsafe.Add(a, uint32(k)+68)) = uint16(o3)
am:
	m.StepsLeft = b - 1
	o4 = Fn2817(m, l0)
	a = m.M
	b = m.StepsLeft
	p = o4
	goto c
er:
	gB = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if gB != 0 {
		goto es
	}
	gF = c + 336
	gG = 0
	m.StepsLeft = b - 1
	na = Fn3341(m, j, gF, gG)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if na == gG {
		aC = gH
		goto m
	}
	cR = gH
	gI = gF
et:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if nb == 109 {
		aC = cR
		goto m
	}
	gJ = 1
	gK = cR + gJ
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gK
	nc = *(*int32)(unsafe.Add(a, uint32(e)+752))
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (nc - gJ) & 3
	aC = gK
	goto m
eu:
	gA = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 149, gA, 1)
	a = m.M
	b = m.StepsLeft
	p = gA
	goto c
an:
	m8 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = m8
	*(*int32)(unsafe.Add(a, uint32(c))) = 8407927
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto c
ao:
	gz = gy & 255
	if gz == 109 {
		goto er
	}
	if gz != 1 {
		goto eu
	}
	goto an
br:
	mN = *(*int32)(unsafe.Add(a, uint32(e)+760))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+616))
	bi = mN - mO
	gk = bi + 1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(cD) <= uint32(gk) {
		goto bo
	}
	if uint32(cD) <= uint32(bi) {
		goto bp
	}
	cE = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(e)+92))
	mP = *(*int32)(unsafe.Add(a, uint32(gl+bi<<2)))
	if uint32(cE) < uint32(mP) {
		goto ev
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(gl+gk<<2)))
	if !(uint32(mQ) <= uint32(cE)) {
		mR = int32(*(*uint8)(unsafe.Add(a, uint32(av+(cC+1)&3<<5))))
		gy = mR
		goto ao
	}
ev:
	gm = (cC + 1) & 3
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(av+gm<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(mS)
	gn = cB
	D = cE
	cG = gm
	goto bs
ap:
	gt = av + cG<<5
	P = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+532))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(Q) < uint32(u) {
		goto ew
	}
	m.StepsLeft = b - 1
	Fn10874(m, Q, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	m.StepsLeft = b - 1
	Fn10874(m, bm, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	m.StepsLeft = b - 1
	Fn10874(m, bj, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	m.StepsLeft = b - 1
	Fn10874(m, ay, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	m.StepsLeft = b - 1
	Fn10874(m, ax, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(aw+O<<2)))
	if uint32(mX) <= uint32(D) {
		goto eB
	}
	bk = 0
eC:
	gp = t - 2
	if uint32(gp) <= uint32(bk) {
		goto eD
	}
	bl = bk
	cH = gp
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = 1
	gr = int32(uint32(cH-bl)>>(uint(gq)%32)) + bl
	bm = gr + gq
	if uint32(t) <= uint32(bm) {
		goto ex
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aw+bm<<2)))
	m1 = base.B2i32(uint32(D) < uint32(cI))
	if uint32(D) < uint32(cI) {
		goto eF
	}
	cJ = cH
eG:
	if uint32(D) < uint32(cI) {
		goto eH
	}
	bn = bm
eI:
	if uint32(bn) < uint32(cJ) {
		bl = bn
		cH = cJ
		goto eE
	}
	cK = bn
eJ:
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = cK
	cL = cK
aq:
	gs = cL
	goto ap
eB:
	ax = O + 1
	if uint32(t) <= uint32(ax) {
		goto eA
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aw+ax<<2)))
	if uint32(D) < uint32(mY) {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = ax
	ay = O + 2
	if uint32(t) <= uint32(ay) {
		goto ez
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aw+ay<<2)))
	if uint32(D) < uint32(mZ) {
		cL = ax
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = ay
	bj = O + 3
	if uint32(t) <= uint32(bj) {
		goto ey
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aw+bj<<2)))
	if uint32(D) < uint32(m0) {
		cL = ay
		goto aq
	}
	bk = bj
	goto eC
eK:
	gs = O
	goto ap
eD:
	cK = bk
	goto eJ
eF:
	cJ = gr
	goto eG
eH:
	bn = bl
	goto eI
ar:
	if gs != gx {
		goto an
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	gy = m7
	goto ao
eL:
	m.StepsLeft = b - 1
	Fn10874(m, br, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.StepsLeft = b - 1
	Fn10874(m, bo, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	m.StepsLeft = b - 1
	Fn10874(m, aB, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	m.StepsLeft = b - 1
	Fn10874(m, aA, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(az+Q<<2)))
	if uint32(m2) <= uint32(P) {
		goto eP
	}
	bp = 0
eQ:
	gu = u - 2
	if uint32(gu) <= uint32(bp) {
		goto eR
	}
	bq = bp
	cM = gu
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = 1
	gw = int32(uint32(cM-bq)>>(uint(gv)%32)) + bq
	br = gw + gv
	if uint32(u) <= uint32(br) {
		goto eL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(az+br<<2)))
	m6 = base.B2i32(uint32(P) < uint32(cN))
	if uint32(P) < uint32(cN) {
		goto eT
	}
	cO = cM
eU:
	if uint32(P) < uint32(cN) {
		goto eV
	}
	bs = br
eW:
	if uint32(bs) < uint32(cO) {
		bq = bs
		cM = cO
		goto eS
	}
	cP = bs
eX:
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = cP
	cQ = cP
as:
	gx = cQ
	goto ar
eP:
	aA = Q + 1
	if uint32(u) <= uint32(aA) {
		goto eO
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(az+aA<<2)))
	if uint32(P) < uint32(m3) {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = aA
	aB = Q + 2
	if uint32(u) <= uint32(aB) {
		goto eN
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(az+aB<<2)))
	if uint32(P) < uint32(m4) {
		cQ = aA
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = aB
	bo = Q + 3
	if uint32(u) <= uint32(bo) {
		goto eM
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(az+bo<<2)))
	if uint32(P) < uint32(m5) {
		cQ = aB
		goto as
	}
	bp = bo
	goto eQ
eY:
	gx = Q
	goto ar
eR:
	cP = bp
	goto eX
eT:
	cO = gw
	goto eU
eV:
	bs = bq
	goto eW
es:
	gC = 1
	gD = gB - gC
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gD
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gE = (m9 + gC) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = gE
	cR = gD
	gI = av + gE<<5
	goto et
dO:
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = aC - gL
	nd = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gM = (nd + gL) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = gM
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(e+gM<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(gN)
	bt = gN
	goto dP
dQ:
	if l6 == 2 {
		ng = *(*int32)(unsafe.Add(a, uint32(l0)+756))
		gQ = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ng + gQ
		nh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
		*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nh - gQ) & 3
		ni = int32(*(*uint16)(unsafe.Add(a, uint32(k)+88)))
		nj = ni | 64
		*(*uint16)(unsafe.Add(a, uint32(k)+88)) = uint16(nj)
		gR = 0
		goto dR
	}
	gP = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 197, gP, 1)
	a = m.M
	b = m.StepsLeft
	p = gP
	goto c
dS:
	if int32(uint32(bu&16384)>>14) != 0 {
		goto eZ
	}
	gV = 0
e0:
	if bu&6 != 0 {
		goto e1
	}
	gW = 0
e2:
	cV = cT&-7 | gW
	goto dT
eZ:
	gV = 2
	goto e0
e1:
	gW = gV
	goto e2
dU:
	gY = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	no = int32(*(*uint16)(unsafe.Add(a, uint32(gY)+33)))
	np = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	m.StepsLeft = b - 1
	nq = Fn2775(m, l0, cS)
	a = m.M
	b = m.StepsLeft
	if nq == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if np&256|no&64 != 0 {
		A = R
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+5)))
	if nr&1 == 0 {
		goto e3
	}
e4:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+88)))
	if nt&32 != 0 {
		goto l
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)+104))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	if g0 == 0 {
		A = R
		goto p
	}
	nu = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cX = nu
	g1 = g0 << 2
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	if E <= 537002839 {
		goto e6
	}
	switch E - 537003151 {
	case 0:
		goto e7
	case 1, 2, 3, 4, 5, 6, 7:
		goto q
	case 8:
		goto e8
	default:
	}
	if E == 537002840 {
		goto e9
	}
	if E != 537003535 {
		goto q
	}
	f = 25398120
a:
	if f == 0 {
		goto at
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cY == 126 {
		goto at
	}
	g3 = cY - 63
	if int32(1)<<(uint(g3)%32)&273 != 0 {
		goto fa
	}
	g4 = 0
fb:
	if g4 != 0 {
		goto l
	}
	if uint32((cY-79)&255) < 250 {
		goto au
	}
	goto l
e3:
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(cW)+33)))
	if ns&64 == 0 {
		A = R
		goto p
	}
	goto e4
fc:
	A = R
	goto p
au:
	g5 = 4
	g6 = g1 - g5
	if g6 != 0 {
		cX = cX + g5
		g1 = g6
		goto e5
	}
	goto fc
at:
	if base.B2i32(E == 536870925)|base.B2i32(E == 536871040) != 0 {
		goto l
	}
	goto au
fd:
	f = 25398056
	goto a
av:
	f = g2
	goto a
q:
	g2 = 0
	goto av
fe:
	if E == 537002652 {
		goto fd
	}
	goto q
ff:
	f = 25398160
	goto a
fg:
	f = 25398152
	goto a
fh:
	f = 25398144
	goto a
fi:
	f = 25398136
	goto a
fj:
	f = 25398128
	goto a
fk:
	f = 25398112
	goto a
fl:
	f = 25398104
	goto a
fm:
	f = 25398096
	goto a
fn:
	f = 25398088
	goto a
fo:
	f = 25398080
	goto a
fp:
	f = 25398072
	goto a
fq:
	f = 25398064
	goto a
fr:
	f = 25398048
	goto a
fs:
	f = 25398040
	goto a
ft:
	f = 25398032
	goto a
fu:
	f = 25398024
	goto a
fv:
	f = 25398016
	goto a
fw:
	f = 25398008
	goto a
fx:
	f = 25398000
	goto a
fy:
	f = 25397992
	goto a
fz:
	f = 25397984
	goto a
fA:
	f = 25397976
	goto a
fB:
	f = 25397968
	goto a
fC:
	f = 25397960
	goto a
fD:
	f = 25397952
	goto a
fE:
	f = 25397944
	goto a
fF:
	f = 25397936
	goto a
fG:
	f = 25397928
	goto a
fH:
	f = 25397920
	goto a
fI:
	f = 25397912
	goto a
fJ:
	f = 25397904
	goto a
fK:
	f = 25397896
	goto a
fL:
	f = 25397888
	goto a
fM:
	f = 25397880
	goto a
fN:
	f = 25397872
	goto a
fO:
	f = 25397864
	goto a
fP:
	f = 25397856
	goto a
e8:
	f = 25397848
	goto a
e7:
	f = 25397840
	goto a
fQ:
	f = 25397832
	goto a
fR:
	f = 25397824
	goto a
fS:
	f = 25397816
	goto a
fT:
	f = 25397808
	goto a
e9:
	f = 25397800
	goto a
fU:
	f = 25397792
	goto a
fV:
	f = 25397784
	goto a
fW:
	f = 25397776
	goto a
fX:
	f = 25397768
	goto a
fY:
	f = 25397760
	goto a
fZ:
	f = 25397752
	goto a
f0:
	f = 25397744
	goto a
f1:
	f = 25397736
	goto a
f2:
	f = 25397728
	goto a
f3:
	f = 25397720
	goto a
e6:
	switch E - 536870934 {
	case 0:
		goto fq
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto q
	case 4:
		goto fp
	case 7:
		goto f1
	case 18:
		goto f0
	case 20:
		goto fZ
	case 23:
		goto fA
	case 34:
		goto fY
	case 38:
		goto fX
	case 53:
		goto fW
	case 57:
		goto fV
	case 58:
		goto fo
	case 61:
		goto fU
	case 89:
		goto fT
	case 98:
		goto fx
	case 111:
		goto fB
	case 112:
		goto fz
	case 114:
		g2 = 25397712
		goto av
	case 118:
		goto fS
	case 128:
		goto fR
	case 136:
		goto fn
	case 142:
		goto fm
	case 185:
		goto fw
	case 186:
		goto fC
	case 197:
		goto fP
	case 199:
		goto fv
	case 230:
		goto fl
	case 252:
		goto fk
	case 288:
		goto fO
	case 303:
		goto f2
	case 332:
		goto fu
	case 344:
		goto ft
	case 346:
		goto fs
	case 350:
		goto fr
	case 374:
		goto fN
	case 387:
		goto fj
	case 401:
		goto fh
	case 408:
		goto fi
	case 415:
		goto fy
	case 417:
		goto fM
	case 418:
		goto fg
	case 422:
		goto fL
	case 423:
		goto fK
	case 447:
		goto f3
	case 448:
		goto fJ
	case 451:
		goto fI
	case 470:
		goto fH
	case 475:
		goto fG
	case 477:
		goto fF
	case 489:
		goto fE
	case 491:
		goto fD
	case 502:
		goto ff
	case 508:
		goto fQ
	default:
		goto fe
	}
fa:
	g4 = base.B2i32(uint32(g3) <= 8)
	goto fb
H:
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(hx)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	goto ae
I:
	dd = base.I32_wrap_i64(int64(uint64(bL) >> 32))
	de = base.I32_wrap_i64(bL)
	if de == 0 {
		goto f4
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1 < uint32(nI) {
		goto f5
	}
	hw = 0
f6:
	df = de
	dg = dd
	dh = hw
	goto H
dV:
	bv = -934151826
	hb = 0
	bw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bw == hb {
		df = c1
		dg = c1
		dh = hb
		goto H
	}
	iI = *(*int64)(unsafe.Add(a, uint32(F)))
	hc = base.I32_wrap_i64(iI) & 255
	c2 = int32(uint32(bv) >> (uint(hc) % 32))
	hd = 2
	c3 = bw + c2<<(uint(hd)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c3
	he = 32 - hc
	hf = bw + int32(1)<<(uint(he)%32)<<(uint(hd)%32) + c2<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hf
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 0 {
		goto f7
	}
	if c4&-2 != bv {
		goto aw
	}
	nB = *(*int32)(unsafe.Add(a, uint32(hf)))
	if c0 != nB {
		goto aw
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bL = p4
	goto I
f7:
	p3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bL = p3
	goto I
aw:
	nC = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(nC)
	hg = -1
	p5 = *(*int64)(unsafe.Add(a, uint32(o)))
	c5 = bw
	hh = c2
	c6 = 1
	c7 = c4
	hi = c3
	hj = c1
	dD = iI
	dE = p5
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hj != 0 {
		ad = c5
		c8 = o
		bJ = dD
		bK = dE
		c9 = 1
		goto ax
	}
	if c7 == 1 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = c7 | 1
	p7 = *(*int64)(unsafe.Add(a, uint32(F)))
	nD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ad = nD
	c8 = o + 8
	bJ = p7
	bK = dE
	c9 = 0
ax:
	da = (hh + c6) & int32(int64(hg<<(uint(he)%32))^int64(hg))
	db = ad + da<<2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = db
	if ad != 0 {
		goto ga
	}
	hk = 0
gb:
	hl = ad + hk<<2 + da<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hl
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != 0 {
		goto gc
	}
	hm = c8
gd:
	*(*int64)(unsafe.Add(a, uint32(o))) = bK
	p8 = *(*int64)(unsafe.Add(a, uint32(hm)))
	bL = p8
	goto I
f9:
	p6 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ad = c5
	c8 = o
	bJ = dD
	bK = p6
	c9 = 1
	goto ax
ga:
	hk = int32(1) << (uint(32-base.I32_wrap_i64(bJ)&255) % 32)
	goto gb
ay:
	c5 = ad
	hh = da
	c6 = c6 + 1
	c7 = dc
	hi = db
	hj = c9
	dD = bJ
	dE = bK
	goto f8
gc:
	if dc&-2 != bv {
		goto ay
	}
	nE = *(*int32)(unsafe.Add(a, uint32(hl)))
	if c0 != nE {
		goto ay
	}
	hm = o + 8
	goto gd
dW:
	hp = ho
	aD = F + 8
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nF == c0 {
		goto gf
	}
	hr = 16
	hs = hp - hr
	if hs != 0 {
		hp = hs
		aD = aD + hr
		goto ge
	}
	goto dX
gf:
	nG = 257
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(nG)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aD
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hq
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	goto ae
f4:
	hv = 0
	df = hv
	dg = dd
	dh = hv
	goto H
f5:
	hw = de
	goto f6
dY:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+361)))
	if nK == 0 {
		goto af
	}
	goto ag
dZ:
	n5 = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	if n5 == 0 {
		hC = ae
		goto d2
	}
	goto d0
gg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+92)))
	if ok == 0 {
		goto gg
	}
	hT = dj + 4
	hU = aE + 60
	hV = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, hT, hU, hV)
	a = m.M
	b = m.StepsLeft
	hW = 0
	m.StepsLeft = b - 1
	do = Fn2726(m, hU, aE, hT, hV, 3, -1, hW)
	a = m.M
	b = m.StepsLeft
	if do == hW {
		dp = do
		goto ai
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ol | 131072
	dp = do
	goto ai
d3:
	hH = int32(1) << (uint(hG) % 32)
	goto d4
az:
	hS = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if hS == 0 {
		goto i
	}
	of = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	og = *(*int32)(unsafe.Add(a, uint32(of+hS<<3-8)))
	oh = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	if uint32(oh) <= uint32(og) {
		goto E
	}
	goto i
d5:
	hJ = hI + dk*84
	od = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if od == 536871021 {
		dn = hJ
		goto az
	}
	goto d6
d8:
	hP = hI + dm*84
	oe = *(*int32)(unsafe.Add(a, uint32(hP)))
	if oe == 536871021 {
		dn = hP
		goto az
	}
	goto d9
gh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+92)))
	if ou == 0 {
		goto gh
	}
	ic = dr + 4
	id = aG + 60
	ie = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, ic, id, ie)
	a = m.M
	b = m.StepsLeft
	ig = 0
	m.StepsLeft = b - 1
	dx = Fn2726(m, id, aG, ic, ie, 3, -1, ig)
	a = m.M
	b = m.StepsLeft
	if dx == ig {
		dy = dx
		goto ak
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = ov | 536870912
	dy = dx
	goto ak
ea:
	h0 = int32(1) << (uint(hZ) % 32)
	goto eb
aA:
	ib = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if ib == 0 {
		goto j
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	or = *(*int32)(unsafe.Add(a, uint32(oq+ib<<3-8)))
	os = *(*int32)(unsafe.Add(a, uint32(aG)+160))
	if uint32(os) <= uint32(or) {
		goto aj
	}
	goto j
ec:
	h2 = h1 + dt*84
	oo = *(*int32)(unsafe.Add(a, uint32(h2)))
	if oo == 536871017 {
		dw = h2
		goto aA
	}
	goto ed
ef:
	h8 = h1 + dv*84
	op = *(*int32)(unsafe.Add(a, uint32(h8)))
	if op == 536871017 {
		dw = h8
		goto aA
	}
	goto eg
eh:
	aI = 0
	goto ei
ej:
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(ii)+33)))
	if oF&64 == 0 {
		goto F
	}
	goto ek
el:
	ik = ij
	goto em
aB:
	m.StepsLeft = b - 1
	oN = Fn2679(m, l0, aI, dz, ik, 126)
	a = m.M
	b = m.StepsLeft
	dA = oN
	goto al
en:
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(il)+33)))
	if oK&64 == 0 {
		goto aB
	}
	goto eo
ep:
	if aI != 536870925 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 8432773
	m.StepsLeft = b - 1
	oL = Fn2688(m, l0, dz, 171, af)
	a = m.M
	b = m.StepsLeft
	dA = oL
	goto al
eq:
	im = c + 336
	aJ = j - 936
	in = *(*int32)(unsafe.Add(a, uint32(aJ)+756))
	if in != 0 {
		goto gi
	}
	m.StepsLeft = b - 1
	oQ = Fn3341(m, j, im, 1)
	a = m.M
	b = m.StepsLeft
	ip = oQ
gj:
	if ip == 0 {
		goto O
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	if oR != 14 {
		goto gk
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+4))
	if oT != 0 {
		goto G
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iq = *(*int32)(unsafe.Add(a, uint32(l0+oU<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = iq
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = iq
	goto G
gi:
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+756)) = in - dB
	oO = *(*int32)(unsafe.Add(a, uint32(aJ)+752))
	io = (oO + dB) & 3
	*(*int32)(unsafe.Add(a, uint32(aJ)+752)) = io
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+io<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(im))) = uint8(oP)
	ip = dB
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn11116(m, l0, 191, 192, gR, 1028)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto c
bf:
	it = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if it != 0 {
		goto gl
	}
gm:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if iu != 0 {
		goto gn
	}
gp:
	pi = *(*int32)(unsafe.Add(a, uint32(c)+296))
	pj = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pj
	goto bg
gl:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+312))
	pc = *(*int32)(unsafe.Add(a, uint32(bz)+700))
	pd = *(*int32)(unsafe.Add(a, uint32(bz)+704))
	*(*int32)(unsafe.Add(a, uint32(pc+pd<<2))) = it
	pe = *(*int32)(unsafe.Add(a, uint32(bz)+704))
	*(*int32)(unsafe.Add(a, uint32(bz)+704)) = pe + 1
	goto gm
gn:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+304))
	pf = *(*int32)(unsafe.Add(a, uint32(bA)+140))
	pg = *(*int32)(unsafe.Add(a, uint32(bA)+144))
	*(*int32)(unsafe.Add(a, uint32(pf+pg<<2))) = iu
	ph = *(*int32)(unsafe.Add(a, uint32(bA)+144))
	*(*int32)(unsafe.Add(a, uint32(bA)+144)) = ph + 1
	goto gp
bh:
	m.StepsLeft = b - 1
	ps = Fn11120(m, l2+116, 8)
	a = m.M
	b = m.StepsLeft
	if ps == 0 {
		T = dC
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	ix = pt
	goto bi
bj:
	px = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = px | 4096
	py = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	iA = py
	goto bk
bl:
	pz = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = pz | 2048
	goto bm
aU:
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pC = *(*int32)(unsafe.Add(a, uint32(bD)+420))
	pD = *(*int32)(unsafe.Add(a, uint32(bD)+424))
	*(*int32)(unsafe.Add(a, uint32(pC+pD<<2))) = iC
	pE = *(*int32)(unsafe.Add(a, uint32(bD)+424))
	*(*int32)(unsafe.Add(a, uint32(bD)+424)) = pE + 1
	goto aX
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+100))
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+420))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+424))
	*(*int32)(unsafe.Add(a, uint32(pF+pG<<2))) = iD
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+424))
	*(*int32)(unsafe.Add(a, uint32(bE)+424)) = pH + 1
	goto aZ
a0:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if iE != 0 {
		goto gq
	}
gr:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if iF != 0 {
		goto gs
	}
gt:
	pP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	pQ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pQ
	goto a1
gq:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+76))
	pJ = *(*int32)(unsafe.Add(a, uint32(bF)+700))
	pK = *(*int32)(unsafe.Add(a, uint32(bF)+704))
	*(*int32)(unsafe.Add(a, uint32(pJ+pK<<2))) = iE
	pL = *(*int32)(unsafe.Add(a, uint32(bF)+704))
	*(*int32)(unsafe.Add(a, uint32(bF)+704)) = pL + 1
	goto gr
gs:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	pM = *(*int32)(unsafe.Add(a, uint32(bG)+140))
	pN = *(*int32)(unsafe.Add(a, uint32(bG)+144))
	*(*int32)(unsafe.Add(a, uint32(pM+pN<<2))) = iF
	pO = *(*int32)(unsafe.Add(a, uint32(bG)+144))
	*(*int32)(unsafe.Add(a, uint32(bG)+144)) = pO + 1
	goto gt
a2:
	iG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iG != 0 {
		goto gu
	}
gv:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if iH != 0 {
		goto gw
	}
gx:
	pY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(pY))) = pZ
	goto a3
gu:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	pS = *(*int32)(unsafe.Add(a, uint32(bH)+700))
	pT = *(*int32)(unsafe.Add(a, uint32(bH)+704))
	*(*int32)(unsafe.Add(a, uint32(pS+pT<<2))) = iG
	pU = *(*int32)(unsafe.Add(a, uint32(bH)+704))
	*(*int32)(unsafe.Add(a, uint32(bH)+704)) = pU + 1
	goto gv
gw:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pV = *(*int32)(unsafe.Add(a, uint32(bI)+140))
	pW = *(*int32)(unsafe.Add(a, uint32(bI)+144))
	*(*int32)(unsafe.Add(a, uint32(pV+pW<<2))) = iH
	pX = *(*int32)(unsafe.Add(a, uint32(bI)+144))
	*(*int32)(unsafe.Add(a, uint32(bI)+144)) = pX + 1
	goto gx
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, i6, c, d, U, g, j, V, i7, i8, i9, ja, dQ, bT, jb, jc int32
	var jd, je, bU, jf, jg, bV, jh, dR, dS, ji, bW, jj, jk, bX, jl, dT int32
	var dU, aP, W, jm, jn, aQ, bY, jo, jp, jq, jr, js, jt, ju, dV, jv int32
	var dW, dX, dY, dZ, jw, jx, d0, jy, d1, jz, jA, d2, d3, jB, jC, jD int32
	var jE, jF, jG, jH, d4, bZ, jI, d5, jJ, d6, C, d7, aR, k, d8, d9 int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, ea, jW, eb, ec int32
	var aS, b0, aT, ed, b1, jX, jY, jZ, h, j0, ee, b2, e, ef, eg, j1 int32
	var eh, ei, j2, j3, aU, ej, X, ek, j4, y, H, s, ai, j5, aj, j6 int32
	var ak, j7, aV, j8, aW, el, aX, b3, em, en, aY, b4, j9, b5, aZ, b6 int32
	var b7, Y, eo, ka, kb, kc, b8, ep, eq, er, es, et, kd, ke, eu, ev int32
	var b9, kf, Z, ew, ex, ey, a0, a1, kg, kh, a2, ca, ez, eA, ki, kj int32
	var kk, cb, kl, al, eB, eC, km, kn, eD, eE, am, cc, ko, eF, kp, kq int32
	var kr, ks, kt, z, ku, kv, kw, D, eG, kx, ky, kz, kA, kB, kC, eH int32
	var cd, kD, eI, kE, kF, I, eJ, kG, kH, kI, eK, kJ, ce, kK, eL, kL int32
	var kM, kN, an, eM, aa, eN, kO, A, J, t, ao, kP, ap, kQ, aq, kR int32
	var a3, kS, a4, eO, a5, cf, eP, eQ, a6, cg, kT, ch, a7, ci, cj, ab int32
	var eR, kU, kV, kW, ck, eS, eT, eU, eV, eW, kX, kY, eX, eY, cl, eZ int32
	var e0, kZ, e1, e2, k0, e3, k1, k2, cm, e4, k3, e5, k4, e6, ar, k5 int32
	var a8, e7, cn, e8, co, e9, cp, fa, fb, fc, k6, k7, a9, ba, k8, fd int32
	var fe, k9, ff, fg, fh, la, lb, as, fi, cq, fj, bb, at, bc, lc, ld int32
	var fk, le, lf, lg, lh, fl, cr, fm, fn, K, fo, li, fp, lj, lk, fq int32
	var ll, fr, fs, lm, ln, ac, ft, fu, fv, bd, be, lo, lp, bf, cs, fw int32
	var fx, lq, lr, ls, ct, lt, au, fy, fz, lu, lv, fA, fB, av, cu, lw int32
	var fC, lx, ly, lz, lA, lB, w, lC, lD, lE, x, fD, lF, lG, lH, lI int32
	var lJ, lK, fE, lL, fF, lM, lN, lO, cv, lP, lQ, lR, lS, cw, lT, fG int32
	var lU, lV, L, fH, lW, lX, lY, fI, lZ, cx, l8, fJ, l9, ma, mb, ad int32
	var fK, mc, md, me, fL, cy, bg, cz, mf, fM, fN, mg, fO, fP, mh, fQ int32
	var mi, mj, fR, mk, ml, mm, mn, mo, fS, mp, mq, cA, mr, fT, fU, fV int32
	var fW, fX, fY, cB, fZ, f0, f1, f2, ms, f3, f4, mt, f5, mu, mv, f6 int32
	var mw, f7, f8, f9, mx, my, ga, gb, mz, gc, gd, ge, gf, mA, gg, mB int32
	var mC, mD, mE, mF, bh, mG, mH, bi, mI, cC, gh, aw, gi, cD, mJ, gj int32
	var mK, mL, gk, mM, mN, mO, mP, mQ, mR, cE, ae, mS, mT, gl, gm, mU int32
	var l, gn, gp, gq, mV, cF, gr, mW, mX, mY, cG, mZ, cH, m0, m1, m2 int32
	var m3, m4, bj, m5, m6, m7, m8, m9, bk, na, gs, bl, nb, cI, ax, cJ int32
	var gt, nc, nd, bm, gu, cK, cL, gv, ne, nf, ng, gw, nh, cM, ni, nj int32
	var nk, nl, gx, E, cN, q, N, u, ay, nm, az, nn, aA, no, bn, np int32
	var bo, gy, bp, cO, gz, gA, bq, cP, nq, cQ, br, cR, cS, gB, gC, O int32
	var P, v, aB, nr, aC, ns, aD, nt, bs, nu, bt, gD, bu, cT, gE, gF int32
	var bv, cU, nv, cV, bw, cW, cX, gG, nw, gH, gI, nx, gJ, gK, gL, gM int32
	var ny, gN, gO, gP, nz, gQ, cY, gR, nA, gS, gT, nB, aE, gU, nC, gV int32
	var gW, gX, nD, nE, bx, gY, nF, gZ, nG, nH, nI, nJ, nK, cZ, g0, g1 int32
	var by, g2, nL, c0, c1, c2, g3, g4, c3, nM, g5, g6, nN, nO, nP, Q int32
	var c4, nQ, nR, nS, g7, g8, nT, c5, g9, F, ha, f, c6, hb, hc, hd int32
	var he, hf, nU, nV, B, nW, c7, hg, hh, nX, i, hi, c8, c9, nY, o int32
	var G, nZ, bz, hj, bA, hk, da, hl, db, hm, hn, dc, n0, n1, ho, dd int32
	var hp, de, df, hq, hr, n2, af, dg, dh, di, dj, hs, ht, dk, n3, hu int32
	var hv, hw, hx, aF, n4, n5, hy, hz, hA, n6, hB, hC, dl, dm, hD, n7 int32
	var hE, dn, do, dp, hF, n8, n9, oa, ob, oc, od, R, oe, of, hG, hH int32
	var og, oh, oi, oj, ok, ol, om, on, oo, op, oq, hI, or, os, ag, ot int32
	var ou, hJ, ov, ow, ox, hK, oy, hL, oz, aG, dq, oA, dr, bB, oB, aH int32
	var hM, ds, hN, hO, hP, hQ, hR, oC, hS, hT, hU, hV, dt, du, hW, hX int32
	var oD, hY, hZ, dv, h0, oE, oF, oG, oH, oI, oJ, h1, h2, h3, h4, dw int32
	var oK, dx, aI, dy, oL, dz, dA, oM, aJ, h5, dB, h6, h7, h8, h9, ia int32
	var oN, ib, ic, id, ie, dC, dD, ig, ih, oO, ii, ij, dE, ik, oP, oQ int32
	var oR, oS, oT, il, im, in, io, dF, oU, dG, oV, oW, oX, oY, oZ, ip int32
	var o0, o1, aK, o2, iq, o3, o4, ir, o5, dH, is, o6, ah, o7, it, o8 int32
	var o9, pa, pb, pc, dI, iu, aL, iv, dJ, pd, iw, pe, pf, ix, pg, aM int32
	var S, r, ph, pi, iy, aN, iz, pj, iA, pk, pl, dK, iB, iC, iD, iE int32
	var iF, pm, pn, iG, iH, bC, iI, iJ, iK, po, pp, pq, dL, iL, bD, bE int32
	var pr, ps, iM, pt, dM, pu, pv, pw, iN, px, py, pz, pA, iO, pB, pC int32
	var pD, pE, pF, pG, pH, bF, pI, iP, pJ, pK, pL, pM, p, pN, iQ, bG int32
	var pO, pP, pQ, iR, bH, pR, pS, pT, pU, pV, dN, aO, pW, iS, pX, pY int32
	var pZ, p0, bI, p1, p2, iT, p3, p4, p5, iU, p6, p7, bJ, p8, iV, iW int32
	var p9, qa, iX, qb, qc, qd, T, iY, iZ, bK, qe, qf, qg, i0, bL, qh int32
	var qi, qj, qk, i1, bM, ql, qm, qn, i2, bN, qo, qp, qq, qr, qs, qt int32
	var i3, bO, qu, qv, qw, i4, bP, qx, qy, qz, qA, qB, qC, qD int32
	var qE, i5, qF, qG, qH, dO, dP, qI, qJ, bQ, bR, qK, bS, qL int64
	_, _, _, _ = j9, kT, nq, nv
	n = 0
	i6 = m.G0
	c = i6 - 368
	m.G0 = c
	d = c + 124
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = l0 + 16
	j = l0 + 936
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	i7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = n
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(n)
	i8 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = ja
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c + 256
	dQ = *(*int32)(unsafe.Add(a, uint32(V)+440))
	*(*int32)(unsafe.Add(a, uint32(V)+440)) = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = n
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dQ
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	if jb&4 != 0 {
		goto aE
	}
aF:
	aP = m.G0
	W = aP + -64
	m.G0 = W
	jm = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if jm == -1 {
		goto aG
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if jo&4 != 0 {
		goto aH
	}
aI:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	d6 = Fn3154(m, jJ+280, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = d6
	C = base.B2i32(d6 != 0)
e:
	m.G0 = W - -64
	if C == 0 {
		T = n
		goto f
	}
	d7 = 6
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d8 = l6 & 14
	if d8 == d7 {
		goto aJ
	}
	if l6 == 5 {
		aS = d7
		goto r
	}
J:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if jV&64 != 0 {
		goto aK
	}
	if l6 != 2 {
		goto aL
	}
	ea = 2
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	eb = 1
	if uint32(int32(uint32(jW)>>(uint(eb)%32))&3-eb) < uint32(ea) {
		goto aM
	}
	ec = 0
aN:
	aS = ec
r:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aT = int32(uint32(b0)>>1) & 3
	if aT != 2 {
		goto aO
	}
	b1 = b0
aP:
	jX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jY = int32(uint32(jX)>>11)&8 | b1&247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(jY)
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	if l6 == 2 {
		goto aQ
	}
	ee = 0
aR:
	b2 = b1 & 8
	e = j - 936
	ef = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if ef != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	j2 = Fn3359(m, j, c+336, ee)
	a = m.M
	b = m.StepsLeft
	if j2 == 0 {
		goto b
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	aU = j3
aT:
	if l6 == 2 {
		goto aU
	}
	if aU&255 == 15 {
		goto K
	}
	eM = 269
aV:
	m.StepsLeft = b - 1
	Fn11114(m, l0, eM, 0, 1)
	a = m.M
	b = m.StepsLeft
b:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	qd = qc&241 | aT<<1 | b2
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(qd)
	T = 0
f:
	iY = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if iY != c+256 {
		goto aW
	}
aX:
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iZ != 0 {
		goto aY
	}
aZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if i0 != 0 {
		goto a0
	}
a1:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if qk != 0 {
		goto a2
	}
a3:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if qt != 0 {
		goto a4
	}
a5:
	qC = *(*int32)(unsafe.Add(a, uint32(d)))
	qD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qD
	m.G0 = c + 368
	m.StepsLeft = b
	return T
a6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+68)))
	if jc&6656 != 512 {
		goto L
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bT)+60))
	if jd == 0 {
		goto L
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if je != 0 {
		goto a7
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bU + 20
	jf = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = jf
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = c + 148
	jg = *(*int32)(unsafe.Add(a, uint32(U)+80))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jh
	dR = *(*int32)(unsafe.Add(a, uint32(V)+444))
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(V)+444)) = dR + dS
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dS)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dR
L:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if ji != 0 {
		goto a6
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bW + 20
	jj = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jj
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = c + 184
	jk = *(*int32)(unsafe.Add(a, uint32(U)+80))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = jl
	dT = *(*int32)(unsafe.Add(a, uint32(V)+444))
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(V)+444)) = dT + dU
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(dU)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dT
	goto aF
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	jn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(W))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, jn, 133, W)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto e
aH:
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+68)))
	if jp&6656 != 512 {
		goto M
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aQ)+60))
	if jq == 0 {
		goto M
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if jr == 0 {
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if js == -1 {
		goto a8
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	dV = Fn2640(m, ju, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dV
	if dV == 0 {
		goto a9
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if jv == 0 {
		goto k
	}
	dW = 0
	dX = aP + -28
	dY = c + 148
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(dZ)+60))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+68)))
	if jx&6144 != 0 {
		goto ba
	}
	d0 = jw
bb:
	m.StepsLeft = b - 1
	Fn2725(m, dX, dY, d0)
	a = m.M
	b = m.StepsLeft
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if jy == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(d1)+60))
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+68)))
	if jA&6144 != 0 {
		goto bc
	}
	d2 = jz
bd:
	d3 = 0
	m.StepsLeft = b - 1
	jB = Fn2726(m, dY, d, dX, d2, 5, -1, d3)
	a = m.M
	b = m.StepsLeft
	if jB == d3 {
		C = dW
		goto e
	}
M:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if jC == 0 {
		goto k
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if jD == -1 {
		goto be
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	m.StepsLeft = b - 1
	d4 = Fn2640(m, jF, jH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d4
	bZ = 0
	if d4 == bZ {
		C = bZ
		goto e
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	d5 = Fn3154(m, jI+280, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d5
	if d5 == 0 {
		C = bZ
		goto e
	}
	goto aI
a8:
	jt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, jt, 133, aP+-48)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto e
a9:
	C = 0
	goto e
ba:
	d0 = dW
	goto bb
bc:
	d2 = 0
	goto bd
be:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, jE, 133, aP+-32)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto e
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if jK&7 != 0 {
		goto N
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aR)+96))
	if d9 != jL {
		goto N
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+460))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+32))
	if jO == 0 {
		goto J
	}
N:
	jP = *(*int32)(unsafe.Add(a, uint32(d9)+24))
	jQ = *(*int32)(unsafe.Add(a, uint32(aR)+160))
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jT
	qE = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = qE
	m.StepsLeft = b - 1
	jU = Fn3150(m, jS, jR, 536871016, 0, jQ, jP, c+112)
	a = m.M
	b = m.StepsLeft
	if jU != 0 {
		goto J
	}
	T = n
	goto f
aK:
	aS = 2
	goto r
aL:
	aS = 0
	goto r
aM:
	ec = ea
	goto aN
aO:
	ed = b0&-7 | aS
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(ed)
	b1 = ed
	goto aP
aQ:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = int32(uint32(j0^-1)>>14) & 1
	goto aR
aS:
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = ef - eg
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	eh = (j1 + eg) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(e+eh<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(ei)
	aU = ei
	goto aT
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8468885
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8457766
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+96, 1)
	a = m.M
	b = m.StepsLeft
	goto b
bg:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 117, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if pN != 0 {
		goto bh
	}
bi:
	dN = 0
	if p == dN {
		T = dN
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+164)))
	if pW != 1 {
		bI = aO
		goto s
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+4)))
	if pX&4 == 0 {
		bI = aO
		goto s
	}
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(iS)+68)))
	if pY&7 != 1 {
		bI = aO
		goto s
	}
	pZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+164)) = uint8(pZ)
	p0 = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = p0
s:
	p1 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+64))
	iT = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	p3 = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if iT == p3 {
		goto bj
	}
	iU = iT
bk:
	p6 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	*(*int32)(unsafe.Add(a, uint32(p6+iU<<2))) = p2
	p7 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = p7 + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p8 = *(*int32)(unsafe.Add(a, uint32(g)))
	iV = *(*int32)(unsafe.Add(a, uint32(p8)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if iW&4096 != 0 {
		goto bl
	}
	iX = iW
bm:
	if iX&2048 != 0 {
		goto bn
	}
bo:
	T = l1
	goto f
O:
	p = 0
	goto c
d:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	pM = pL&241 | c2<<1 | g5
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(pM)
	goto O
l:
	pJ = *(*int32)(unsafe.Add(a, uint32(Q)+148))
	pK = 1
	*(*uint8)(unsafe.Add(a, uint32(pJ))) = uint8(pK)
	goto d
bp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	iP = 0
	m.StepsLeft = b - 1
	Fn11114(m, j, 134, iP, 1)
	a = m.M
	b = m.StepsLeft
	p = iP
	goto c
br:
	pH = m.G0
	bF = pH - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bF))) = bm
	m.StepsLeft = b - 1
	pI = Fn10873(m, 8584077, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = pI
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if l6 != 2 {
		aE = cI
		goto m
	}
	ax = e + 624
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gt = ax + cJ<<5
	if cI != 0 {
		goto bt
	}
	cM = 0
	m.StepsLeft = b - 1
	ni = Fn3359(m, j, c+336, cM)
	a = m.M
	b = m.StepsLeft
	if ni == cM {
		p = cM
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(e)+756))
	nk = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gx = nj + 1
	E = nk
	cN = nl
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gx
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (cN - 1) & 3
	q = e + 88
	N = *(*int32)(unsafe.Add(a, uint32(q)+532))
	u = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(N) < uint32(u) {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn10874(m, N, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+92)))
	if nb == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = ae + 60
	goto P
bx:
	mX = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if cG == 0 {
		goto by
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l)+140))
	bk = *(*int32)(unsafe.Add(a, uint32(m9+cG<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = cG - 1
	na = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+392)))
	if na == 0 {
		goto Q
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if gs == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
Q:
	base.MemoryFill(m, bk, int32(0), int32(393))
	bl = bk
R:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = bl
	if bl != 0 {
		goto P
	}
	p = 0
	goto c
bz:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 263, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	mR = mQ&241 | aT<<1 | b2
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(mR)
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(cE)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
	if mS&8 == cE {
		goto bw
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	gl = c + 296
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = gl
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+328)) = uint8(gm)
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(mU)+80))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+36))
	gq = gp + gm
	*(*int32)(unsafe.Add(a, uint32(gn)+36)) = gq
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(mV)+96)) = gl
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ae + 20
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = mT
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gq != 0 {
		goto bx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, mW, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto c
u:
	gh = c + 296
	aw = j - 936
	gi = *(*int32)(unsafe.Add(a, uint32(aw)+756))
	if gi != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	mL = Fn3359(m, j, gh, 1)
	a = m.M
	b = m.StepsLeft
	gk = mL
bB:
	if gk == 0 {
		goto b
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+296)))
	if mM != 16 {
		goto bC
	}
	if cB == 0 {
		goto bD
	}
bE:
	mP = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*uint16)(unsafe.Add(a, uint32(h)+72)) = uint16(mP)
	goto t
bF:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fV, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto b
bG:
	mH = m.G0
	bi = mH - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab
	m.StepsLeft = b - 1
	mI = Fn10873(m, 8584077, bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = mI
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	mF = m.G0
	bh = mF - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(bh))) = Y
	m.StepsLeft = b - 1
	mG = Fn10873(m, 8584077, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = mG
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	mE = mD&241 | aT<<1 | b2
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(mE)
	T = 0
	goto f
K:
	aa = e + 88
	eN = l0 + 628
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = *(*int32)(unsafe.Add(a, uint32(eN+kO<<5)))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+532))
	t = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(J) < uint32(t) {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn10874(m, J, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	if uint32((aU-56)&255) < 16 {
		goto S
	}
	ej = aU & 255
	if uint32(ej-73) < 6 {
		goto S
	}
	switch ej - 15 {
	case 0:
		goto K
	default:
		eM = 149
		goto aV
	case 2:
	}
S:
	X = e + 88
	ek = l0 + 628
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	y = *(*int32)(unsafe.Add(a, uint32(ek+j4<<5)))
	H = *(*int32)(unsafe.Add(a, uint32(X)+532))
	s = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(H) < uint32(s) {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn10874(m, H, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eo = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(eo) <= uint32(Y) {
		goto bH
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	kb = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+Y<<2)))
	b8 = y - kc
	if Y != 0 {
		goto bL
	}
	es = 1073741823
	if uint32(b8-es) < 3221225472 {
		b9 = es
		goto U
	}
	et = 1073741823
	kd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+52))
	eu = ke + b8
	if uint32(et) <= uint32(eu) {
		goto bM
	}
	ev = eu
bN:
	b9 = ev
U:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ka + Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	kf = m.G0
	Z = kf - 32
	m.G0 = Z
	ew = l0 + 624
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ey = ex << 5
	a0 = ew + ey
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((a1-17)&255) <= 1 {
		goto bO
	}
	m.StepsLeft = b - 1
	kn = Fn3364(m, a1&255)
	a = m.M
	b = m.StepsLeft
	eD = a1
	eE = ey
	am = kn
bP:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+eE+628)))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+5)))
	if kp&1 == 0 {
		goto bQ
	}
bR:
	if am == 536871040 {
		goto bS
	}
	if am != 536870925 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 8432773
	m.StepsLeft = b - 1
	kr = Fn2688(m, l0, cc, 171, Z)
	a = m.M
	b = m.StepsLeft
	if kr == 0 {
		goto v
	}
	z = 536870925
w:
	m.G0 = Z + 32
	if z == 0 {
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kv = *(*int32)(unsafe.Add(a, uint32(ek+ku<<5)))
	kw = m.G0
	D = kw - 32
	m.G0 = D
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+92)))
	if kx != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn10874(m, aY, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, aV, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, ak, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, aj, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(ai+H<<2)))
	if uint32(j5) <= uint32(y) {
		goto bY
	}
	aW = 0
bZ:
	el = s - 2
	if uint32(el) <= uint32(aW) {
		goto b0
	}
	aX = aW
	b3 = el
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 1
	en = int32(uint32(b3-aX)>>(uint(em)%32)) + aX
	aY = en + em
	if uint32(s) <= uint32(aY) {
		goto bU
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai+aY<<2)))
	j9 = base.B2i32(uint32(y) < uint32(b4))
	if uint32(y) < uint32(b4) {
		goto b2
	}
	b5 = b3
b3:
	if uint32(y) < uint32(b4) {
		goto b4
	}
	aZ = aY
b5:
	if uint32(aZ) < uint32(b5) {
		aX = aZ
		b3 = b5
		goto b1
	}
	b6 = aZ
b6:
	*(*int32)(unsafe.Add(a, uint32(X)+532)) = b6
	b7 = b6
W:
	Y = b7
	goto T
bY:
	aj = H + 1
	if uint32(s) <= uint32(aj) {
		goto bX
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(ai+aj<<2)))
	if uint32(y) < uint32(j6) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(X)+532)) = aj
	ak = H + 2
	if uint32(s) <= uint32(ak) {
		goto bW
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ai+ak<<2)))
	if uint32(y) < uint32(j7) {
		b7 = aj
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X)+532)) = ak
	aV = H + 3
	if uint32(s) <= uint32(aV) {
		goto bV
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ai+aV<<2)))
	if uint32(y) < uint32(j8) {
		b7 = ak
		goto W
	}
	aW = aV
	goto bZ
b7:
	Y = H
	goto T
b0:
	b6 = aW
	goto b6
b2:
	b5 = en
	goto b3
b4:
	aZ = aX
	goto b5
bL:
	ep = 1073741823
	eq = b8 + 1
	if uint32(ep) <= uint32(eq) {
		goto b8
	}
	er = eq
b9:
	b9 = er
	goto U
b8:
	er = ep
	goto b9
bM:
	ev = et
	goto bN
ca:
	m.StepsLeft = b - 1
	Fn10874(m, ca, eA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	kg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if a2&-268435456 == 268435456 {
		goto cb
	}
	cb = a2 & -268238848
	if cb != 537001984 {
		goto cc
	}
	al = 2
n:
	if al != kh-kg {
		goto cd
	}
	eB = a1
ce:
	eC = ex << 5
	km = *(*int32)(unsafe.Add(a, uint32(ew+eC)+16))
	eD = eB
	eE = eC
	am = km
	goto bP
cb:
	ca = a2 & 268435455
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+276))
	if uint32(eA) <= uint32(ca) {
		goto ca
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ez)+272))
	kj = *(*int32)(unsafe.Add(a, uint32(ki+ca<<2)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	al = kk
	goto n
cf:
	al = 3
	goto n
cc:
	if cb == 536936448 {
		al = 1
		goto n
	}
	if cb != 536870912 {
		goto cf
	}
	kl = *(*int32)(unsafe.Add(a, uint32(a2&65535*12)+uint32(_consts[17])))
	al = kl
	goto n
cd:
	eB = 126
	goto ce
v:
	z = 0
	goto w
bS:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 8482065
	m.StepsLeft = b - 1
	kt = Fn2688(m, l0, cc, 171, Z+16)
	a = m.M
	b = m.StepsLeft
	if kt != 0 {
		z = 536871040
		goto w
	}
	goto v
V:
	m.StepsLeft = b - 1
	ks = Fn2679(m, l0, am, cc, l5, eD&255)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto v
	}
	z = am
	goto w
bQ:
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+33)))
	if kq&64 == 0 {
		goto V
	}
	goto bR
cg:
	if an == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(h)+70)) = 65537
	goto t
h:
	m.G0 = D + 32
	goto cg
ch:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kN = 1
	*(*uint8)(unsafe.Add(a, uint32(kM)+73)) = uint8(kN)
	an = 0
	goto h
ci:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(kF)+104))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if eJ == kG {
		goto ck
	}
	eK = eJ
cl:
	kJ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(kJ+eK<<2))) = z
	ce = 1
	kK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = kK + ce
	if z == 536870925 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = z
	an = ce
	goto h
cn:
	an = 0
	goto h
x:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+92)))
	if kD == 0 {
		goto ci
	}
	eI = 0
	m.StepsLeft = b - 1
	kE = Fn2726(m, cd+60, cd, D+4, z, eI, kv, eI)
	a = m.M
	b = m.StepsLeft
	if kE != 0 {
		goto cj
	}
	goto cn
bT:
	m.StepsLeft = b - 1
	Fn2725(m, D+4, eG+60, z)
	a = m.M
	b = m.StepsLeft
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(D)+28)))
	if ky == 1 {
		goto co
	}
	kA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if kA == 0 {
		goto x
	}
	kB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	if uint32(kC) < 2 {
		goto x
	}
cp:
	eH = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 161, eH)
	a = m.M
	b = m.StepsLeft
	an = eH
	goto h
co:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+29)))
	if kz != 0 {
		goto cp
	}
	goto x
ck:
	m.StepsLeft = b - 1
	kH = Fn2018(m, I)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto ch
	}
	kI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eK = kI
	goto cl
cm:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(eL)+168))
	*(*int32)(unsafe.Add(a, uint32(eL)+168)) = kL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	an = ce
	goto h
X:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(eR) <= uint32(ab) {
		goto bG
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	kV = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kW = *(*int32)(unsafe.Add(a, uint32(kV+ab<<2)))
	ck = A - kW
	if ab != 0 {
		goto cq
	}
	eV = 1073741823
	if uint32(ck-eV) < 3221225472 {
		cl = eV
		goto Y
	}
	eW = 1073741823
	kX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+52))
	eX = kY + ck
	if uint32(eW) <= uint32(eX) {
		goto cr
	}
	eY = eX
cs:
	cl = eY
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = kU + ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if eZ != 0 {
		goto ct
	}
	e2 = c + 296
	m.StepsLeft = b - 1
	k0 = Fn3359(m, j, e2, 1)
	a = m.M
	b = m.StepsLeft
	if k0 == 0 {
		goto b
	}
	e3 = e2
cu:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if k1 != 16 {
		goto cv
	}
	if l6 != 9 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+48, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cw:
	m.StepsLeft = b - 1
	Fn10874(m, a6, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	Fn10874(m, a3, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.StepsLeft = b - 1
	Fn10874(m, aq, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	Fn10874(m, ap, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	ao = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(ao+J<<2)))
	if uint32(kP) <= uint32(A) {
		goto cA
	}
	a4 = 0
cB:
	eO = t - 2
	if uint32(eO) <= uint32(a4) {
		goto cC
	}
	a5 = a4
	cf = eO
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = 1
	eQ = int32(uint32(cf-a5)>>(uint(eP)%32)) + a5
	a6 = eQ + eP
	if uint32(t) <= uint32(a6) {
		goto cw
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ao+a6<<2)))
	kT = base.B2i32(uint32(A) < uint32(cg))
	if uint32(A) < uint32(cg) {
		goto cE
	}
	ch = cf
cF:
	if uint32(A) < uint32(cg) {
		goto cG
	}
	a7 = a6
cH:
	if uint32(a7) < uint32(ch) {
		a5 = a7
		cf = ch
		goto cD
	}
	ci = a7
cI:
	*(*int32)(unsafe.Add(a, uint32(aa)+532)) = ci
	cj = ci
Z:
	ab = cj
	goto X
cA:
	ap = J + 1
	if uint32(t) <= uint32(ap) {
		goto cz
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	if uint32(A) < uint32(kQ) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+532)) = ap
	aq = J + 2
	if uint32(t) <= uint32(aq) {
		goto cy
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ao+aq<<2)))
	if uint32(A) < uint32(kR) {
		cj = ap
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+532)) = aq
	a3 = J + 3
	if uint32(t) <= uint32(a3) {
		goto cx
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ao+a3<<2)))
	if uint32(A) < uint32(kS) {
		cj = aq
		goto Z
	}
	a4 = a3
	goto cB
cJ:
	ab = J
	goto X
cC:
	ci = a4
	goto cI
cE:
	ch = eQ
	goto cF
cG:
	a7 = a5
	goto cH
cq:
	eS = 1073741823
	eT = ck + 1
	if uint32(eS) <= uint32(eT) {
		goto cK
	}
	eU = eT
cL:
	cl = eU
	goto Y
cK:
	eU = eS
	goto cL
cr:
	eY = eW
	goto cs
ct:
	e0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = eZ - e0
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+752))
	e1 = (kZ + e0) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = e1
	e3 = e + e1<<5 + 624
	goto cu
cv:
	k2 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	cm = 1
	e4 = k2 + cm
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = e4
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	e5 = (k3 - cm) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = e5
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(k4)
	switch l6 - 2 {
	case 0, 1, 2, 4:
		e6 = cm
		goto cM
	default:
	case 6:
		goto bf
	}
	e6 = 0
cM:
	ar = e + 624
	k5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k5)+104))
	e7 = e5
	cn = e4
	e8 = e6
	co = n
	e9 = n
	cp = n
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	k6 = Fn3359(m, j, c+366, 1)
	a = m.M
	b = m.StepsLeft
	if k6 == 0 {
		goto b
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+366)))
	a9 = k7
cP:
	ba = a9 & 255
	if ba != 9 {
		bb = a9
		at = e8
		goto y
	}
	if l6 == 9 {
		goto cQ
	}
	if co&1 != 0 {
		goto cR
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k8 | 4194304
	fd = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if fd != 0 {
		goto cS
	}
	fh = 0
	m.StepsLeft = b - 1
	la = Fn3359(m, j, c+366, fh)
	a = m.M
	b = m.StepsLeft
	if la == fh {
		goto b
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+366)))
	as = lb
cT:
	fi = 1
	if uint32((as-56)&255) < 16 {
		bb = as
		at = fi
		goto y
	}
	cq = as & 255
	if int32(1)<<(uint(cq)%32)&141312 != 0 {
		goto cU
	}
	fj = 0
cV:
	if base.B2i32(uint32(cq-73) < 6)|fj != 0 {
		bb = as
		at = fi
		goto y
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 116, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cW:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mC = 1
	*(*uint8)(unsafe.Add(a, uint32(mB)+73)) = uint8(mC)
	goto b
cX:
	if a9&255 == 9 {
		goto cY
	}
	gg = 161
cZ:
	m.StepsLeft = b - 1
	Fn11114(m, l0, gg, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
c0:
	cC = 0
	goto u
cO:
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = cn - fa
	fb = (e7 + fa) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ar+fb<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+366)) = uint8(fc)
	a9 = fc
	goto cP
y:
	bc = bb & 255
	switch bc - 11 {
	case 0, 2:
		goto c1
	default:
	}
	if base.B2i32(uint32((bb-56)&255) < 16)|base.B2i32(uint32(bc-73) < 6)|base.B2i32(bc == 17) == 0 {
		goto c2
	}
	ln = m.G0
	ac = ln - 32
	m.G0 = ac
	ft = l0 + 624
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fv = fu << 5
	bd = ft + fv
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32((be-17)&255) <= 1 {
		goto c3
	}
	m.StepsLeft = b - 1
	lv = Fn3364(m, be&255)
	a = m.M
	b = m.StepsLeft
	fA = be
	fB = fv
	av = lv
c4:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+fB+628)))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(lw)+8))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+5)))
	if lx&1 == 0 {
		goto c5
	}
c6:
	if av == 536871040 {
		goto c7
	}
	if av != 536870925 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 8432773
	m.StepsLeft = b - 1
	lz = Fn2688(m, l0, cu, 171, ac)
	a = m.M
	b = m.StepsLeft
	if lz == 0 {
		goto z
	}
	w = 536870925
A:
	m.G0 = ac + 32
	if w == 0 {
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lD = *(*int32)(unsafe.Add(a, uint32(eN+lC<<5)))
	lE = m.G0
	x = lE - 32
	m.G0 = x
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+92)))
	if lF != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cR:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
cS:
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = fd - fe
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	ff = (k9 + fe) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ff<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+366)) = uint8(fg)
	as = fg
	goto cT
cU:
	fj = base.B2i32(uint32(cq) <= 17)
	goto cV
B:
	mf = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if 65536 <= uint32(mf) {
		goto c9
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if fM != 0 {
		goto da
	}
	fP = c + 296
	m.StepsLeft = b - 1
	mh = Fn3359(m, j, fP, 1)
	a = m.M
	b = m.StepsLeft
	if mh == 0 {
		goto b
	}
	fQ = fP
db:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if mi != 110 {
		goto dc
	}
	if bg|base.B2i32(ba == 9) != 0 {
		goto cX
	}
	if cp == 0 {
		goto dd
	}
de:
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(h)+88)))
	mo = mn | 8
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(mo)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mp = *(*int32)(unsafe.Add(a, uint32(fS)+156))
	mq = *(*int32)(unsafe.Add(a, uint32(fS)+152))
	cA = 0
	m.StepsLeft = b - 1
	mr = Fn2907(m, l0, cA, l5, 1, cA)
	a = m.M
	b = m.StepsLeft
	if mr == cA {
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+152))
	if mq != fU {
		goto df
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+156))
	if fV != mp {
		goto bF
	}
	fW = 1
	fX = fW
	fY = 0
	cB = fW
dg:
	fZ = 9
	f0 = base.B2i32(ba == fZ)
	if l6 == fZ {
		cC = f0
		goto u
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if f1 != 0 {
		goto dh
	}
	f4 = c + 296
	m.StepsLeft = b - 1
	mt = Fn3359(m, j, f4, 1)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto b
	}
	f5 = f4
di:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if mu != 3 {
		goto dj
	}
	if ba == 9 {
		goto bg
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if f7 != 0 {
		goto dk
	}
	f9 = c + 366
	m.StepsLeft = b - 1
	mx = Fn3359(m, j, f9, 1)
	a = m.M
	b = m.StepsLeft
	if mx == 0 {
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(e)+756))
	ga = 1
	gb = my + ga
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gb
	mz = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gc = (mz - ga) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = gc
	gd = gc
	ge = gb
	gf = f9
dl:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if mA != 16 {
		e7 = gd
		cn = ge
		e8 = fX
		co = fY
		e9 = bg
		cp = cB
		goto cN
	}
	goto c0
c1:
	if co&1 != 0 {
		goto dm
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(h)+88)))
	ld = lc | 16
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(ld)
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	le = *(*int32)(unsafe.Add(a, uint32(fk)+156))
	lf = *(*int32)(unsafe.Add(a, uint32(fk)+152))
	if bc == 11 {
		goto dn
	}
	m.StepsLeft = b - 1
	lh = Fn2939(m, l0, 1, l5)
	a = m.M
	b = m.StepsLeft
	fl = lh
do:
	if fl == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	fm = *(*int32)(unsafe.Add(a, uint32(cr)+152))
	if lf != fm {
		goto dp
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cr)+156))
	if le != fn {
		goto dq
	}
	K = *(*int32)(unsafe.Add(a, uint32(cr)+104))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	li = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if fo == li {
		goto dr
	}
	fq = fo
ds:
	ll = *(*int32)(unsafe.Add(a, uint32(K)))
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(ll+fq<<2))) = fr
	fs = 1
	lm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = lm + fs
	cy = fs
	bg = e9
	cz = fr
	goto B
dm:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
dn:
	m.StepsLeft = b - 1
	lg = Fn2938(m, l0, 1, l5)
	a = m.M
	b = m.StepsLeft
	fl = lg
	goto do
dp:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fm, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto b
dq:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fn, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto b
dr:
	fp = 3
	m.StepsLeft = b - 1
	lj = Fn11094(m, K, 2, fp, fp, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if lj == 0 {
		goto cW
	}
	lk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fq = lk
	goto ds
c2:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 247, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
dt:
	m.StepsLeft = b - 1
	Fn10874(m, cs, fx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	lo = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if bf&-268435456 == 268435456 {
		goto du
	}
	ct = bf & -268238848
	if ct != 537001984 {
		goto dv
	}
	au = 2
o:
	if au != lp-lo {
		goto dw
	}
	fy = be
dx:
	fz = fu << 5
	lu = *(*int32)(unsafe.Add(a, uint32(ft+fz)+16))
	fA = fy
	fB = fz
	av = lu
	goto c4
du:
	cs = bf & 268435455
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+276))
	if uint32(fx) <= uint32(cs) {
		goto dt
	}
	lq = *(*int32)(unsafe.Add(a, uint32(fw)+272))
	lr = *(*int32)(unsafe.Add(a, uint32(lq+cs<<2)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	au = ls
	goto o
dy:
	au = 3
	goto o
dv:
	if ct == 536936448 {
		au = 1
		goto o
	}
	if ct != 536870912 {
		goto dy
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bf&65535*12)+uint32(_consts[17])))
	au = lt
	goto o
dw:
	fy = 126
	goto dx
z:
	w = 0
	goto A
c7:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 8482065
	m.StepsLeft = b - 1
	lB = Fn2688(m, l0, cu, 171, ac+16)
	a = m.M
	b = m.StepsLeft
	if lB != 0 {
		w = 536871040
		goto A
	}
	goto z
aa:
	m.StepsLeft = b - 1
	lA = Fn2679(m, l0, av, cu, l5, fA&255)
	a = m.M
	b = m.StepsLeft
	if lA == 0 {
		goto z
	}
	w = av
	goto A
c5:
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+33)))
	if ly&64 == 0 {
		goto aa
	}
	goto c6
dz:
	if ad == 0 {
		goto b
	}
	fK = 0
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+367)))
	if mc != 1 {
		cy = at
		bg = fK
		cz = fK
		goto B
	}
	md = int32(*(*uint16)(unsafe.Add(a, uint32(h)+88)))
	me = md | 32
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(me)
	fL = 1
	cy = at
	bg = fL
	cz = fL
	goto B
g:
	m.G0 = x + 32
	goto dz
dA:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mb = 1
	*(*uint8)(unsafe.Add(a, uint32(ma)+73)) = uint8(mb)
	ad = 0
	goto g
dB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(lV)+104))
	fH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fH == lW {
		goto dC
	}
	fI = fH
dD:
	lZ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(lZ+fI<<2))) = w
	cx = 1
	l8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l8 + cx
	if w == 536870925 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = w
	ad = cx
	goto g
ac:
	ad = 0
	goto g
C:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+92)))
	if lT == 0 {
		goto dB
	}
	fG = 0
	m.StepsLeft = b - 1
	lU = Fn2726(m, cw+60, cw, x+4, w, fG, lD, fG)
	a = m.M
	b = m.StepsLeft
	if lU != 0 {
		goto ab
	}
	goto ac
c8:
	m.StepsLeft = b - 1
	Fn2725(m, x+4, fD+60, w)
	a = m.M
	b = m.StepsLeft
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if lG == 1 {
		goto dF
	}
	lI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if lI == 0 {
		goto C
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if uint32(lK) < 2 {
		goto C
	}
dG:
	if at&1 != 0 {
		goto dH
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(lL)+8))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+5)))
	if lM&1 == 0 {
		goto dI
	}
dJ:
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cv = Fn3183(m, lO+240, w)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	m.StepsLeft = b - 1
	lR = Fn2693(m, l0, 214, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	if lR == 0 {
		goto ac
	}
dL:
	lS = 1
	*(*uint8)(unsafe.Add(a, uint32(c+367))) = uint8(lS)
	goto ab
dF:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+29)))
	if lH != 0 {
		goto dG
	}
	goto C
dH:
	fE = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 161, fE)
	a = m.M
	b = m.StepsLeft
	ad = fE
	goto g
dI:
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(fF)+33)))
	if lN&64 == 0 {
		goto dL
	}
	goto dJ
dK:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(lP)+73)) = uint8(lQ)
	ad = 0
	goto g
dC:
	m.StepsLeft = b - 1
	lX = Fn2018(m, L)
	a = m.M
	b = m.StepsLeft
	if lX == 0 {
		goto dA
	}
	lY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fI = lY
	goto dD
dE:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)+168))
	*(*int32)(unsafe.Add(a, uint32(fJ)+168)) = l9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	ad = cx
	goto g
c9:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 292, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
da:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = fM - fN
	mg = *(*int32)(unsafe.Add(a, uint32(e)+752))
	fO = (mg + fN) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = fO
	fQ = ar + fO<<5
	goto db
dc:
	mj = *(*int32)(unsafe.Add(a, uint32(e)+756))
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = mj + fR
	mk = *(*int32)(unsafe.Add(a, uint32(e)+752))
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (mk - fR) & 3
	fX = cy
	fY = cz
	cB = cp
	goto dg
dd:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+4)))
	mm = ml - 1
	*(*uint16)(unsafe.Add(a, uint32(h)+70)) = uint16(mm)
	goto de
df:
	m.StepsLeft = b - 1
	Fn2623(m, l0, fU, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto b
dh:
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = f1 - f2
	ms = *(*int32)(unsafe.Add(a, uint32(e)+752))
	f3 = (ms + f2) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = f3
	f5 = ar + f3<<5
	goto di
dj:
	mv = *(*int32)(unsafe.Add(a, uint32(e)+756))
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = mv + f6
	mw = *(*int32)(unsafe.Add(a, uint32(e)+752))
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (mw - f6) & 3
	cC = f0
	goto u
dk:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gd = f8
	ge = f7
	gf = ar + (f8+1)&3<<5
	goto dl
cY:
	gg = 278
	goto cZ
bA:
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(aw)+756)) = gi - cD
	mJ = *(*int32)(unsafe.Add(a, uint32(aw)+752))
	gj = (mJ + cD) & 3
	*(*int32)(unsafe.Add(a, uint32(aw)+752)) = gj
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(aw+gj<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(mK)
	gk = cD
	goto bB
bC:
	if l6 != 9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+80, 1)
	a = m.M
	b = m.StepsLeft
	goto b
bD:
	mN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mO = mN - cC
	*(*uint16)(unsafe.Add(a, uint32(h)+70)) = uint16(mO)
	goto bE
by:
	mZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = mZ + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(m0) < uint32(cH) {
		goto dM
	}
dN:
	m2 = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if uint32(m2) < uint32(cH) {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	bj = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		base.MemoryFill(m, bj, int32(0), int32(400))
		m5 = *(*int32)(unsafe.Add(a, uint32(l)))
		m6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(m5+m6<<2))) = bj
		m7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = m7 + 1
		bl = bj
		goto R
	}
ad:
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(mY)+73)) = uint8(m8)
	bl = 0
	goto R
dM:
	m.StepsLeft = b - 1
	m1 = Fn2953(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if m1 == 0 {
		goto ad
	}
	goto dN
dO:
	m3 = *(*int32)(unsafe.Add(a, uint32(l)+144))
	m.StepsLeft = b - 1
	m4 = Fn2953(m, l+140, cH-m3)
	a = m.M
	b = m.StepsLeft
	if m4 == 0 {
		goto ad
	}
	goto dP
m:
	if aE != 0 {
		goto dQ
	}
	gX = 0
	m.StepsLeft = b - 1
	nD = Fn3359(m, j, c+367, 1)
	a = m.M
	b = m.StepsLeft
	if nD == gX {
		p = gX
		goto c
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+367)))
	bx = nE
dR:
	if bx&255 != 13 {
		goto dS
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nK = *(*int32)(unsafe.Add(a, uint32(l0+nJ<<5+628)))
	cZ = nK
dT:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	g2 = 32772
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(g1)+33)))
	c0 = base.B2i32(by&g2 == g2)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	c2 = int32(uint32(c1)>>1) & 3
	if c2 != 2 {
		goto dU
	}
	c3 = c1
dV:
	nM = c3 & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(nM)
	g5 = c3 & 8
	if bx&255 == 13 {
		goto dW
	}
	hf = 0
	m.StepsLeft = b - 1
	nU = Fn2907(m, l0, l4, c0, 1, hf)
	a = m.M
	b = m.StepsLeft
	if nU == hf {
		goto d
	}
	nV = *(*int32)(unsafe.Add(a, uint32(g)))
	B = nV
p:
	nW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	hg = 32772
	hh = 0
	if base.B2i32(c7&hg != hg)&(base.B2i32(c7&6 == hh)|base.B2i32(c7&16384 == hh)) != 0 {
		ag = B
		goto D
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+92)))
	if nX == 0 {
		goto bp
	}
	i = c + 336
	hi = B + 60
	c8 = 536871015
	c9 = 0
	nY = m.G0
	o = nY - 16
	G = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+392)))
	if nZ != 0 {
		goto dX
	}
	hv = *(*int32)(unsafe.Add(a, uint32(G)))
	hw = hv << 4
	if hv != 0 {
		goto dY
	}
dZ:
	n6 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(n6)
	hB = hw + G + 8
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = hB
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(i))) = hC
ae:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+360)))
	if n8 == 1 {
		goto d0
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if oa == 0 {
		goto af
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+348))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1 < uint32(oc) {
		goto ag
	}
af:
	m.StepsLeft = b - 1
	od = Fn2726(m, hi, B, c+336, 536871015, 3, -1, 1)
	a = m.M
	b = m.StepsLeft
	if od == 0 {
		goto d
	}
ag:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	oe = *(*int32)(unsafe.Add(a, uint32(R)+8))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	hG = 32772
	if of&hG != hG {
		ag = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871015
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(R)+20))
	og = *(*int32)(unsafe.Add(a, uint32(R)+8))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(og)+4)))
	if oh&7 != 0 {
		goto ah
	}
	oi = *(*int32)(unsafe.Add(a, uint32(R)+96))
	if hH != oi {
		goto ah
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+460))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+32))
	if ol == 0 {
		ag = R
		goto D
	}
ah:
	om = *(*int32)(unsafe.Add(a, uint32(hH)+24))
	on = *(*int32)(unsafe.Add(a, uint32(R)+160))
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	op = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oq = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oq
	qL = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = qL
	hI = 0
	m.StepsLeft = b - 1
	or = Fn3150(m, op, oo, 536871015, hI, on, om, c+16)
	a = m.M
	b = m.StepsLeft
	if or == hI {
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = os
D:
	ot = base.B2i32(l6 == 2)
	if ot == 0 {
		goto d1
	}
d2:
	hJ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(hJ)+33)))
	ow = ov & 65023
	*(*uint16)(unsafe.Add(a, uint32(hJ)+33)) = uint16(ow)
	if l6 == 2 {
		goto d3
	}
	ox = *(*int32)(unsafe.Add(a, uint32(g)))
	hK = ox
d4:
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hL = 0
	m.StepsLeft = b - 1
	oz = Fn3164(m, hK, oy, hL)
	a = m.M
	b = m.StepsLeft
	if oz == hL {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oA = m.G0
	dr = oA - 32
	m.G0 = dr
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if oB == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+8)))
	ds = int32(base.Ui32(int32(2107560900)) >> (uint(hM) % 32))
	hN = *(*int32)(unsafe.Add(a, uint32(aH+ds<<2)))
	if hN == 0 {
		goto i
	}
	hO = 32 - hM
	if aH != 0 {
		goto d5
	}
	hP = 0
d6:
	hQ = aH + hP<<2
	if hN&-2 == 2107560900 {
		goto d7
	}
d8:
	hS = -1
	hT = int32(int64(hS<<(uint(hO)%32)) ^ int64(hS))
	hU = hT & (ds + 1)
	hV = *(*int32)(unsafe.Add(a, uint32(aH+hU<<2)))
	if hV == 0 {
		goto i
	}
	dt = 2
	du = hU
	hW = hV
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hW&-2 == 2107560900 {
		goto ea
	}
eb:
	hY = (dt + du) & hT
	hZ = *(*int32)(unsafe.Add(a, uint32(aH+hY<<2)))
	if hZ != 0 {
		dt = dt + 1
		du = hY
		hW = hZ
		goto d9
	}
i:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+5)))
	if oH&16 != 0 {
		goto E
	}
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+68)))
	if oI&7 == 3 {
		goto E
	}
	dx = 1
ai:
	m.G0 = dr + 32
	if dx == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oL = m.G0
	dz = oL - 32
	m.G0 = dz
	dA = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	if oM == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+8)))
	dB = int32(base.Ui32(int32(79752416)) >> (uint(h5) % 32))
	h6 = *(*int32)(unsafe.Add(a, uint32(aJ+dB<<2)))
	if h6 == 0 {
		goto j
	}
	h7 = 32 - h5
	if aJ != 0 {
		goto ec
	}
	h8 = 0
ed:
	h9 = aJ + h8<<2
	if h6&-2 == 79752416 {
		goto ee
	}
ef:
	ib = -1
	ic = int32(int64(ib<<(uint(h7)%32)) ^ int64(ib))
	id = ic & (dB + 1)
	ie = *(*int32)(unsafe.Add(a, uint32(aJ+id<<2)))
	if ie == 0 {
		goto j
	}
	dC = 2
	dD = id
	ig = ie
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ig&-2 == 79752416 {
		goto eh
	}
ei:
	ii = (dC + dD) & ic
	ij = *(*int32)(unsafe.Add(a, uint32(aJ+ii<<2)))
	if ij != 0 {
		dC = dC + 1
		dD = ii
		ig = ij
		goto eg
	}
j:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+5)))
	if oS&16 != 0 {
		goto aj
	}
	dG = 1
ak:
	m.G0 = dz + 32
	if dG == 0 {
		goto d
	}
d3:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+96))
	m.StepsLeft = b - 1
	oX = Fn2633(m, l0, oW)
	a = m.M
	b = m.StepsLeft
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	oZ = oY&241 | c2<<1 | g5
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(oZ)
	ip = 0
	if oX == ip {
		p = ip
		goto c
	}
	if 1 < uint32(l6) {
		goto F
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+69)))
	if o1&24 != 0 {
		goto ej
	}
	aK = o0
ek:
	if base.B2i32(aK == 0)|(by&256|nL&64) != 0 {
		goto F
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(g)))
	iq = *(*int32)(unsafe.Add(a, uint32(o2)+8))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+5)))
	if o3&1 == 0 {
		goto el
	}
em:
	ir = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = *(*int32)(unsafe.Add(a, uint32(l0+o5<<5+628)))
	if l6 != 0 {
		goto en
	}
	is = c0
eo:
	o6 = m.G0
	ah = o6 - 32
	m.G0 = ah
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	it = *(*int32)(unsafe.Add(a, uint32(o7)+8))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(it)+5)))
	if o8&1 == 0 {
		goto ep
	}
eq:
	if aK != 536871040 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 8482065
	m.StepsLeft = b - 1
	pb = Fn2688(m, l0, dH, 171, ah+16)
	a = m.M
	b = m.StepsLeft
	dI = pb
al:
	m.G0 = ah + 32
	if dI == 0 {
		p = ir
		goto c
	}
F:
	if bx&255 == 13 {
		goto es
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if px&4 != 0 {
		p = 0
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pz = *(*int32)(unsafe.Add(a, uint32(py)+4))
	if pz != 0 {
		goto G
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iO = *(*int32)(unsafe.Add(a, uint32(l0+pA<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = iO
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = iO
G:
	if (base.B2i32(int32(1)<<(uint(l6)%32)&792 == 0)|base.B2i32(9 < uint32(l6)))&base.B2i32(d8 != 6) != 0 {
		goto am
	}
	pB = *(*int32)(unsafe.Add(a, uint32(g)))
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(pB)+164)))
	if pC != 1 {
		goto am
	}
	pD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = pD | 262144
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(k)+68)))
	pF = pE | 8
	*(*uint16)(unsafe.Add(a, uint32(k)+68)) = uint16(pF)
am:
	m.StepsLeft = b - 1
	pG = Fn2817(m, l0)
	a = m.M
	b = m.StepsLeft
	p = pG
	goto c
et:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if gK != 0 {
		goto eu
	}
	gO = c + 336
	gP = 0
	m.StepsLeft = b - 1
	nz = Fn3359(m, j, gO, gP)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if nz == gP {
		aE = gQ
		goto m
	}
	cY = gQ
	gR = gO
ev:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if nA == 109 {
		aE = cY
		goto m
	}
	gS = 1
	gT = cY + gS
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gT
	nB = *(*int32)(unsafe.Add(a, uint32(e)+752))
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = (nB - gS) & 3
	aE = gT
	goto m
ew:
	gJ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 149, gJ, 1)
	a = m.M
	b = m.StepsLeft
	p = gJ
	goto c
an:
	nx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nx
	*(*int32)(unsafe.Add(a, uint32(c))) = 8407927
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto c
ao:
	gI = gH & 255
	if gI == 109 {
		goto et
	}
	if gI != 1 {
		goto ew
	}
	goto an
bt:
	nc = *(*int32)(unsafe.Add(a, uint32(e)+760))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+616))
	bm = nc - nd
	gu = bm + 1
	cK = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(cK) <= uint32(gu) {
		goto bq
	}
	if uint32(cK) <= uint32(bm) {
		goto br
	}
	cL = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ne = *(*int32)(unsafe.Add(a, uint32(gv+bm<<2)))
	if uint32(cL) < uint32(ne) {
		goto ex
	}
	nf = *(*int32)(unsafe.Add(a, uint32(gv+gu<<2)))
	if !(uint32(nf) <= uint32(cL)) {
		ng = int32(*(*uint8)(unsafe.Add(a, uint32(ax+(cJ+1)&3<<5))))
		gH = ng
		goto ao
	}
ex:
	gw = (cJ + 1) & 3
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ax+gw<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(nh)
	gx = cI
	E = cL
	cN = gw
	goto bu
ap:
	gC = ax + cN<<5
	O = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	P = *(*int32)(unsafe.Add(a, uint32(q)+532))
	v = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(P) < uint32(v) {
		goto ey
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	m.StepsLeft = b - 1
	Fn10874(m, bq, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	m.StepsLeft = b - 1
	Fn10874(m, bn, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	m.StepsLeft = b - 1
	Fn10874(m, aA, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	m.StepsLeft = b - 1
	Fn10874(m, az, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(ay+N<<2)))
	if uint32(nm) <= uint32(E) {
		goto eD
	}
	bo = 0
eE:
	gy = u - 2
	if uint32(gy) <= uint32(bo) {
		goto eF
	}
	bp = bo
	cO = gy
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = 1
	gA = int32(uint32(cO-bp)>>(uint(gz)%32)) + bp
	bq = gA + gz
	if uint32(u) <= uint32(bq) {
		goto ez
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ay+bq<<2)))
	nq = base.B2i32(uint32(E) < uint32(cP))
	if uint32(E) < uint32(cP) {
		goto eH
	}
	cQ = cO
eI:
	if uint32(E) < uint32(cP) {
		goto eJ
	}
	br = bq
eK:
	if uint32(br) < uint32(cQ) {
		bp = br
		cO = cQ
		goto eG
	}
	cR = br
eL:
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = cR
	cS = cR
aq:
	gB = cS
	goto ap
eD:
	az = N + 1
	if uint32(u) <= uint32(az) {
		goto eC
	}
	nn = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	if uint32(E) < uint32(nn) {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = az
	aA = N + 2
	if uint32(u) <= uint32(aA) {
		goto eB
	}
	no = *(*int32)(unsafe.Add(a, uint32(ay+aA<<2)))
	if uint32(E) < uint32(no) {
		cS = az
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = aA
	bn = N + 3
	if uint32(u) <= uint32(bn) {
		goto eA
	}
	np = *(*int32)(unsafe.Add(a, uint32(ay+bn<<2)))
	if uint32(E) < uint32(np) {
		cS = aA
		goto aq
	}
	bo = bn
	goto eE
eM:
	gB = N
	goto ap
eF:
	cR = bo
	goto eL
eH:
	cQ = gA
	goto eI
eJ:
	br = bp
	goto eK
ar:
	if gB != gG {
		goto an
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	gH = nw
	goto ao
eN:
	m.StepsLeft = b - 1
	Fn10874(m, bv, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	m.StepsLeft = b - 1
	Fn10874(m, bs, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn10874(m, aD, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	m.StepsLeft = b - 1
	Fn10874(m, aC, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(aB+P<<2)))
	if uint32(nr) <= uint32(O) {
		goto eR
	}
	bt = 0
eS:
	gD = v - 2
	if uint32(gD) <= uint32(bt) {
		goto eT
	}
	bu = bt
	cT = gD
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = 1
	gF = int32(uint32(cT-bu)>>(uint(gE)%32)) + bu
	bv = gF + gE
	if uint32(v) <= uint32(bv) {
		goto eN
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aB+bv<<2)))
	nv = base.B2i32(uint32(O) < uint32(cU))
	if uint32(O) < uint32(cU) {
		goto eV
	}
	cV = cT
eW:
	if uint32(O) < uint32(cU) {
		goto eX
	}
	bw = bv
eY:
	if uint32(bw) < uint32(cV) {
		bu = bw
		cT = cV
		goto eU
	}
	cW = bw
eZ:
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = cW
	cX = cW
as:
	gG = cX
	goto ar
eR:
	aC = P + 1
	if uint32(v) <= uint32(aC) {
		goto eQ
	}
	ns = *(*int32)(unsafe.Add(a, uint32(aB+aC<<2)))
	if uint32(O) < uint32(ns) {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = aC
	aD = P + 2
	if uint32(v) <= uint32(aD) {
		goto eP
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aB+aD<<2)))
	if uint32(O) < uint32(nt) {
		cX = aC
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q)+532)) = aD
	bs = P + 3
	if uint32(v) <= uint32(bs) {
		goto eO
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aB+bs<<2)))
	if uint32(O) < uint32(nu) {
		cX = aD
		goto as
	}
	bt = bs
	goto eS
e0:
	gG = P
	goto ar
eT:
	cW = bt
	goto eZ
eV:
	cV = gF
	goto eW
eX:
	bw = bu
	goto eY
eu:
	gL = 1
	gM = gK - gL
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = gM
	ny = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gN = (ny + gL) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = gN
	cY = gM
	gR = ax + gN<<5
	goto ev
dQ:
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = aE - gU
	nC = *(*int32)(unsafe.Add(a, uint32(e)+752))
	gV = (nC + gU) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = gV
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e+gV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(gW)
	bx = gW
	goto dR
dS:
	if l6 == 2 {
		nF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
		gZ = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nF + gZ
		nG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
		*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (nG - gZ) & 3
		nH = int32(*(*uint16)(unsafe.Add(a, uint32(k)+88)))
		nI = nH | 64
		*(*uint16)(unsafe.Add(a, uint32(k)+88)) = uint16(nI)
		cZ = 0
		goto dT
	}
	gY = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 197, gY, 1)
	a = m.M
	b = m.StepsLeft
	p = gY
	goto c
dU:
	if int32(uint32(by&16384)>>14) != 0 {
		goto e1
	}
	g3 = 0
e2:
	if by&6 != 0 {
		goto e3
	}
	g4 = 0
e4:
	c3 = c1&-7 | g4
	goto dV
e1:
	g3 = 2
	goto e2
e3:
	g4 = g3
	goto e4
dW:
	g6 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(g6)+33)))
	nO = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	m.StepsLeft = b - 1
	nP = Fn2902(m, l0, c0)
	a = m.M
	b = m.StepsLeft
	if nP == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if nO&256|nN&64 != 0 {
		B = Q
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+5)))
	if nQ&1 == 0 {
		goto e5
	}
e6:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+88)))
	if nS&32 != 0 {
		goto l
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	if g8 == 0 {
		B = Q
		goto p
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g7)))
	c5 = nT
	g9 = g8 << 2
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(c5)))
	if F <= 537002839 {
		goto e8
	}
	switch F - 537003151 {
	case 0:
		goto e9
	case 1, 2, 3, 4, 5, 6, 7:
		goto q
	case 8:
		goto fa
	default:
	}
	if F == 537002840 {
		goto fb
	}
	if F != 537003535 {
		goto q
	}
	f = 25398120
a:
	if f == 0 {
		goto at
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c6 == 126 {
		goto at
	}
	hb = c6 - 63
	if int32(1)<<(uint(hb)%32)&273 != 0 {
		goto fc
	}
	hc = 0
fd:
	if hc != 0 {
		goto l
	}
	if uint32((c6-79)&255) < 250 {
		goto au
	}
	goto l
e5:
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(c4)+33)))
	if nR&64 == 0 {
		B = Q
		goto p
	}
	goto e6
fe:
	B = Q
	goto p
au:
	hd = 4
	he = g9 - hd
	if he != 0 {
		c5 = c5 + hd
		g9 = he
		goto e7
	}
	goto fe
at:
	if base.B2i32(F == 536870925)|base.B2i32(F == 536871040) != 0 {
		goto l
	}
	goto au
ff:
	f = 25398056
	goto a
av:
	f = ha
	goto a
q:
	ha = 0
	goto av
fg:
	if F == 537002652 {
		goto ff
	}
	goto q
fh:
	f = 25398160
	goto a
fi:
	f = 25398152
	goto a
fj:
	f = 25398144
	goto a
fk:
	f = 25398136
	goto a
fl:
	f = 25398128
	goto a
fm:
	f = 25398112
	goto a
fn:
	f = 25398104
	goto a
fo:
	f = 25398096
	goto a
fp:
	f = 25398088
	goto a
fq:
	f = 25398080
	goto a
fr:
	f = 25398072
	goto a
fs:
	f = 25398064
	goto a
ft:
	f = 25398048
	goto a
fu:
	f = 25398040
	goto a
fv:
	f = 25398032
	goto a
fw:
	f = 25398024
	goto a
fx:
	f = 25398016
	goto a
fy:
	f = 25398008
	goto a
fz:
	f = 25398000
	goto a
fA:
	f = 25397992
	goto a
fB:
	f = 25397984
	goto a
fC:
	f = 25397976
	goto a
fD:
	f = 25397968
	goto a
fE:
	f = 25397960
	goto a
fF:
	f = 25397952
	goto a
fG:
	f = 25397944
	goto a
fH:
	f = 25397936
	goto a
fI:
	f = 25397928
	goto a
fJ:
	f = 25397920
	goto a
fK:
	f = 25397912
	goto a
fL:
	f = 25397904
	goto a
fM:
	f = 25397896
	goto a
fN:
	f = 25397888
	goto a
fO:
	f = 25397880
	goto a
fP:
	f = 25397872
	goto a
fQ:
	f = 25397864
	goto a
fR:
	f = 25397856
	goto a
fa:
	f = 25397848
	goto a
e9:
	f = 25397840
	goto a
fS:
	f = 25397832
	goto a
fT:
	f = 25397824
	goto a
fU:
	f = 25397816
	goto a
fV:
	f = 25397808
	goto a
fb:
	f = 25397800
	goto a
fW:
	f = 25397792
	goto a
fX:
	f = 25397784
	goto a
fY:
	f = 25397776
	goto a
fZ:
	f = 25397768
	goto a
f0:
	f = 25397760
	goto a
f1:
	f = 25397752
	goto a
f2:
	f = 25397744
	goto a
f3:
	f = 25397736
	goto a
f4:
	f = 25397728
	goto a
f5:
	f = 25397720
	goto a
e8:
	switch F - 536870934 {
	case 0:
		goto fs
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto q
	case 4:
		goto fr
	case 7:
		goto f3
	case 18:
		goto f2
	case 20:
		goto f1
	case 23:
		goto fC
	case 34:
		goto f0
	case 38:
		goto fZ
	case 53:
		goto fY
	case 57:
		goto fX
	case 58:
		goto fq
	case 61:
		goto fW
	case 89:
		goto fV
	case 98:
		goto fz
	case 111:
		goto fD
	case 112:
		goto fB
	case 114:
		ha = 25397712
		goto av
	case 118:
		goto fU
	case 128:
		goto fT
	case 136:
		goto fp
	case 142:
		goto fo
	case 185:
		goto fy
	case 186:
		goto fE
	case 197:
		goto fR
	case 199:
		goto fx
	case 230:
		goto fn
	case 252:
		goto fm
	case 288:
		goto fQ
	case 303:
		goto f4
	case 332:
		goto fw
	case 344:
		goto fv
	case 346:
		goto fu
	case 350:
		goto ft
	case 374:
		goto fP
	case 387:
		goto fl
	case 401:
		goto fj
	case 408:
		goto fk
	case 415:
		goto fA
	case 417:
		goto fO
	case 418:
		goto fi
	case 422:
		goto fN
	case 423:
		goto fM
	case 447:
		goto f5
	case 448:
		goto fL
	case 451:
		goto fK
	case 470:
		goto fJ
	case 475:
		goto fI
	case 477:
		goto fH
	case 489:
		goto fG
	case 491:
		goto fF
	case 502:
		goto fh
	case 508:
		goto fS
	default:
		goto fg
	}
fc:
	hc = base.B2i32(uint32(hb) <= 8)
	goto fd
H:
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(hF)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	goto ae
I:
	dl = base.I32_wrap_i64(int64(uint64(bS) >> 32))
	dm = base.I32_wrap_i64(bS)
	if dm == 0 {
		goto f6
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1 < uint32(n7) {
		goto f7
	}
	hE = 0
f8:
	dn = dm
	do = dl
	dp = hE
	goto H
dX:
	bz = -934151826
	hj = 0
	bA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bA == hj {
		dn = c9
		do = c9
		dp = hj
		goto H
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(G)))
	hk = base.I32_wrap_i64(i5) & 255
	da = int32(uint32(bz) >> (uint(hk) % 32))
	hl = 2
	db = bA + da<<(uint(hl)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = db
	hm = 32 - hk
	hn = bA + int32(1)<<(uint(hm)%32)<<(uint(hl)%32) + da<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hn
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc == 0 {
		goto f9
	}
	if dc&-2 != bz {
		goto aw
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(hn)))
	if c8 != n0 {
		goto aw
	}
	qG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bS = qG
	goto I
f9:
	qF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bS = qF
	goto I
aw:
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(n1)
	ho = -1
	qH = *(*int64)(unsafe.Add(a, uint32(o)))
	dd = bA
	hp = da
	de = 1
	df = dc
	hq = db
	hr = c9
	dO = i5
	dP = qH
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hr != 0 {
		af = dd
		dg = o
		bQ = dO
		bR = dP
		dh = 1
		goto ax
	}
	if df == 1 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = df | 1
	qJ = *(*int64)(unsafe.Add(a, uint32(G)))
	n2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	af = n2
	dg = o + 8
	bQ = qJ
	bR = dP
	dh = 0
ax:
	di = (hp + de) & int32(int64(ho<<(uint(hm)%32))^int64(ho))
	dj = af + di<<2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dj
	if af != 0 {
		goto gc
	}
	hs = 0
gd:
	ht = af + hs<<2 + di<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ht
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk != 0 {
		goto ge
	}
	hu = dg
gf:
	*(*int64)(unsafe.Add(a, uint32(o))) = bR
	qK = *(*int64)(unsafe.Add(a, uint32(hu)))
	bS = qK
	goto I
gb:
	qI = *(*int64)(unsafe.Add(a, uint32(o)+8))
	af = dd
	dg = o
	bQ = dO
	bR = qI
	dh = 1
	goto ax
gc:
	hs = int32(1) << (uint(32-base.I32_wrap_i64(bQ)&255) % 32)
	goto gd
ay:
	dd = af
	hp = di
	de = de + 1
	df = dk
	hq = dj
	hr = dh
	dO = bQ
	dP = bR
	goto ga
ge:
	if dk&-2 != bz {
		goto ay
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if c8 != n3 {
		goto ay
	}
	hu = o + 8
	goto gf
dY:
	hx = hw
	aF = G + 8
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if n4 == c8 {
		goto gh
	}
	hz = 16
	hA = hx - hz
	if hA != 0 {
		hx = hA
		aF = aF + hz
		goto gg
	}
	goto dZ
gh:
	n5 = 257
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(n5)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aF
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hy
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(i))) = hy
	goto ae
f6:
	hD = 0
	dn = hD
	do = dl
	dp = hD
	goto H
f7:
	hE = dm
	goto f8
d0:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+361)))
	if n9 == 0 {
		goto af
	}
	goto ag
d1:
	ou = *(*int32)(unsafe.Add(a, uint32(ag)+168))
	if ou == 0 {
		hK = ag
		goto d4
	}
	goto d2
gi:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
E:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+92)))
	if oJ == 0 {
		goto gi
	}
	h1 = dr + 4
	h2 = aG + 60
	h3 = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, h1, h2, h3)
	a = m.M
	b = m.StepsLeft
	h4 = 0
	m.StepsLeft = b - 1
	dw = Fn2726(m, h2, aG, h1, h3, 3, -1, h4)
	a = m.M
	b = m.StepsLeft
	if dw == h4 {
		dx = dw
		goto ai
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = oK | 131072
	dx = dw
	goto ai
d5:
	hP = int32(1) << (uint(hO) % 32)
	goto d6
az:
	h0 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if h0 == 0 {
		goto i
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(oE+h0<<3-8)))
	oG = *(*int32)(unsafe.Add(a, uint32(aG)+160))
	if uint32(oG) <= uint32(oF) {
		goto E
	}
	goto i
d7:
	hR = hQ + ds*84
	oC = *(*int32)(unsafe.Add(a, uint32(hR)))
	if oC == 536871021 {
		dv = hR
		goto az
	}
	goto d8
ea:
	hX = hQ + du*84
	oD = *(*int32)(unsafe.Add(a, uint32(hX)))
	if oD == 536871021 {
		dv = hX
		goto az
	}
	goto eb
gj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+92)))
	if oT == 0 {
		goto gj
	}
	il = dz + 4
	im = aI + 60
	in = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, il, im, in)
	a = m.M
	b = m.StepsLeft
	io = 0
	m.StepsLeft = b - 1
	dF = Fn2726(m, im, aI, il, in, 3, -1, io)
	a = m.M
	b = m.StepsLeft
	if dF == io {
		dG = dF
		goto ak
	}
	oU = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = oU | 536870912
	dG = dF
	goto ak
ec:
	h8 = int32(1) << (uint(h7) % 32)
	goto ed
aA:
	ik = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	if ik == 0 {
		goto j
	}
	oP = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP+ik<<3-8)))
	oR = *(*int32)(unsafe.Add(a, uint32(aI)+160))
	if uint32(oR) <= uint32(oQ) {
		goto aj
	}
	goto j
ee:
	ia = h9 + dB*84
	oN = *(*int32)(unsafe.Add(a, uint32(ia)))
	if oN == 536871017 {
		dE = ia
		goto aA
	}
	goto ef
eh:
	ih = h9 + dD*84
	oO = *(*int32)(unsafe.Add(a, uint32(ih)))
	if oO == 536871017 {
		dE = ih
		goto aA
	}
	goto ei
ej:
	aK = 0
	goto ek
el:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(iq)+33)))
	if o4&64 == 0 {
		goto F
	}
	goto em
en:
	is = ir
	goto eo
aB:
	m.StepsLeft = b - 1
	pc = Fn2679(m, l0, aK, dH, is, 126)
	a = m.M
	b = m.StepsLeft
	dI = pc
	goto al
ep:
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(it)+33)))
	if o9&64 == 0 {
		goto aB
	}
	goto eq
er:
	if aK != 536870925 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 8432773
	m.StepsLeft = b - 1
	pa = Fn2688(m, l0, dH, 171, ah)
	a = m.M
	b = m.StepsLeft
	dI = pa
	goto al
es:
	iu = c + 336
	aL = j - 936
	iv = *(*int32)(unsafe.Add(a, uint32(aL)+756))
	if iv != 0 {
		goto gk
	}
	m.StepsLeft = b - 1
	pf = Fn3359(m, j, iu, 1)
	a = m.M
	b = m.StepsLeft
	ix = pf
gl:
	if ix == 0 {
		goto O
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	if pg != 14 {
		goto gm
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+4))
	if pv != 0 {
		goto G
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iN = *(*int32)(unsafe.Add(a, uint32(l0+pw<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = iN
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = iN
	goto G
gk:
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+756)) = iv - dJ
	pd = *(*int32)(unsafe.Add(a, uint32(aL)+752))
	iw = (pd + dJ) & 3
	*(*int32)(unsafe.Add(a, uint32(aL)+752)) = iw
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(aL+iw<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(pe)
	ix = dJ
	goto gl
gm:
	aM = m.G0
	S = aM + -64
	m.G0 = S
	m.StepsLeft = b - 1
	r = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto gn
	}
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	iy = r + 12
	*(*int32)(unsafe.Add(a, uint32(r))) = iy
	m.StepsLeft = b - 1
	aN = Fn3273(m, l0+88, cZ)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(iz) <= uint32(aN) {
		goto gp
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	iA = pj + aN
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	pl = *(*int32)(unsafe.Add(a, uint32(pk+aN<<2)))
	dK = cZ - pl
	if aN != 0 {
		goto gq
	}
	iE = 1073741823
	if uint32(dK-iE) < 3221225472 {
		bC = iE
		goto aC
	}
	iF = 1073741823
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+52))
	iG = pn + dK
	if uint32(iF) <= uint32(iG) {
		goto gr
	}
	iH = iG
gs:
	bC = iH
aC:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = bC
	iI = aM + -11
	iJ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, iI, iJ, aM+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = iA
	iK = aM + -22
	m.StepsLeft = b - 1
	Fn2728(m, iK, iJ, aM+-48)
	a = m.M
	b = m.StepsLeft
	po = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(S))) = iK
	m.StepsLeft = b - 1
	pq = Fn1116(m, r, pp, po, iA, bC, 192, S)
	a = m.M
	b = m.StepsLeft
	if pq != 0 {
		goto gt
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	iL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if iL != 0 {
		goto gu
	}
	dM = dL
gv:
	if dM != iy {
		goto gw
	}
gx:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
aD:
	m.G0 = S - -64
	p = 0
	goto c
gp:
	m.StepsLeft = b - 1
	Fn10874(m, aN, iz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = 1
	*(*uint8)(unsafe.Add(a, uint32(ph)+73)) = uint8(pi)
	goto aD
gq:
	iB = 1073741823
	iC = dK + 1
	if uint32(iB) <= uint32(iC) {
		goto gy
	}
	iD = iC
gz:
	bC = iD
	goto aC
gy:
	iD = iB
	goto gz
gr:
	iH = iF
	goto gs
gt:
	m.StepsLeft = b - 1
	Fn2729(m, l0, r, 191)
	a = m.M
	b = m.StepsLeft
	goto aD
gu:
	bD = dL
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	if bE != 0 {
		goto gB
	}
gC:
	iM = bD + 4
	if uint32(iM) < uint32(dL+iL<<2) {
		bD = iM
		goto gA
	}
	pt = *(*int32)(unsafe.Add(a, uint32(r)))
	dM = pt
	goto gv
gB:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+28)))
	if pr&1 != 0 {
		goto gD
	}
gE:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto gC
gD:
	ps = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	Fn1062(m, ps)
	a = m.M
	b = m.StepsLeft
	goto gE
gw:
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	goto gx
bh:
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if iQ != 0 {
		goto gF
	}
gG:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if iR != 0 {
		goto gH
	}
gI:
	pU = *(*int32)(unsafe.Add(a, uint32(c)+296))
	pV = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pV
	goto bi
gF:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+312))
	pO = *(*int32)(unsafe.Add(a, uint32(bG)+700))
	pP = *(*int32)(unsafe.Add(a, uint32(bG)+704))
	*(*int32)(unsafe.Add(a, uint32(pO+pP<<2))) = iQ
	pQ = *(*int32)(unsafe.Add(a, uint32(bG)+704))
	*(*int32)(unsafe.Add(a, uint32(bG)+704)) = pQ + 1
	goto gG
gH:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+304))
	pR = *(*int32)(unsafe.Add(a, uint32(bH)+140))
	pS = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int32)(unsafe.Add(a, uint32(pR+pS<<2))) = iR
	pT = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int32)(unsafe.Add(a, uint32(bH)+144)) = pT + 1
	goto gI
bj:
	m.StepsLeft = b - 1
	p4 = Fn11120(m, l2+116, 8)
	a = m.M
	b = m.StepsLeft
	if p4 == 0 {
		T = dN
		goto f
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	iU = p5
	goto bk
bl:
	p9 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = p9 | 4096
	qa = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	iX = qa
	goto bm
bn:
	qb = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = qb | 2048
	goto bo
aW:
	m.StepsLeft = b - 1
	Fn1062(m, iY)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+108))
	qe = *(*int32)(unsafe.Add(a, uint32(bK)+420))
	qf = *(*int32)(unsafe.Add(a, uint32(bK)+424))
	*(*int32)(unsafe.Add(a, uint32(qe+qf<<2))) = iZ
	qg = *(*int32)(unsafe.Add(a, uint32(bK)+424))
	*(*int32)(unsafe.Add(a, uint32(bK)+424)) = qg + 1
	goto aZ
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qh = *(*int32)(unsafe.Add(a, uint32(bL)+420))
	qi = *(*int32)(unsafe.Add(a, uint32(bL)+424))
	*(*int32)(unsafe.Add(a, uint32(qh+qi<<2))) = i0
	qj = *(*int32)(unsafe.Add(a, uint32(bL)+424))
	*(*int32)(unsafe.Add(a, uint32(bL)+424)) = qj + 1
	goto a1
a2:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if i1 != 0 {
		goto gJ
	}
gK:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if i2 != 0 {
		goto gL
	}
gM:
	qr = *(*int32)(unsafe.Add(a, uint32(d)+60))
	qs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qs
	goto a3
gJ:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ql = *(*int32)(unsafe.Add(a, uint32(bM)+700))
	qm = *(*int32)(unsafe.Add(a, uint32(bM)+704))
	*(*int32)(unsafe.Add(a, uint32(ql+qm<<2))) = i1
	qn = *(*int32)(unsafe.Add(a, uint32(bM)+704))
	*(*int32)(unsafe.Add(a, uint32(bM)+704)) = qn + 1
	goto gK
gL:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+68))
	qo = *(*int32)(unsafe.Add(a, uint32(bN)+140))
	qp = *(*int32)(unsafe.Add(a, uint32(bN)+144))
	*(*int32)(unsafe.Add(a, uint32(qo+qp<<2))) = i2
	qq = *(*int32)(unsafe.Add(a, uint32(bN)+144))
	*(*int32)(unsafe.Add(a, uint32(bN)+144)) = qq + 1
	goto gM
a4:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if i3 != 0 {
		goto gN
	}
gO:
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if i4 != 0 {
		goto gP
	}
gQ:
	qA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	qB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qB
	goto a5
gN:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	qu = *(*int32)(unsafe.Add(a, uint32(bO)+700))
	qv = *(*int32)(unsafe.Add(a, uint32(bO)+704))
	*(*int32)(unsafe.Add(a, uint32(qu+qv<<2))) = i3
	qw = *(*int32)(unsafe.Add(a, uint32(bO)+704))
	*(*int32)(unsafe.Add(a, uint32(bO)+704)) = qw + 1
	goto gO
gP:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	qx = *(*int32)(unsafe.Add(a, uint32(bP)+140))
	qy = *(*int32)(unsafe.Add(a, uint32(bP)+144))
	*(*int32)(unsafe.Add(a, uint32(qx+qy<<2))) = i4
	qz = *(*int32)(unsafe.Add(a, uint32(bP)+144))
	*(*int32)(unsafe.Add(a, uint32(bP)+144)) = qz + 1
	goto gQ
}
func Fn4095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, f, c, av, bd, io, dL, ip, iq, be, dM, ir, dN, is, dO, it int32
	var dP, iu, iv, iw, ix, dQ, iy, iz, iA, dR, aq, iB, T, dS, iC, h int32
	var d, dT, dU, dV, iD, iE, iF, dW, bf, iG, iH, iI, dX, iJ, iK, bg int32
	var iL, dY, dZ, d0, d1, iM, iN, bh, iO, d2, d3, d4, d5, iP, iQ, bi int32
	var iR, d6, d7, d8, bj, iS, d9, ea, eb, ec, iT, iU, aw, iV, ed, ee int32
	var ef, iW, eg, eh, ei, ej, iX, iY, bk, iZ, ek, el, em, ax, i0, en int32
	var eo, ep, i1, eq, er, es, et, i2, i3, ar, i4, eu, ev, ew, i5, ex int32
	var ey, ez, i6, eA, eB, eC, eD, i7, i8, C, eE, U, eF, eG, eH, bl int32
	var i9, ja, as, jb, jc, eI, jd, eJ, je, jf, jg, jh, ji, jj, bm, s int32
	var jk, jl, eK, jm, jn, ay, jo, jp, az, bn, bo, bp, jq, jr, bq, t int32
	var at, eL, aA, js, jt, ju, V, eM, br, eN, eO, eP, jv, jw, bs, eQ int32
	var jx, eR, jy, eS, jz, eT, jA, jB, jC, jD, eU, eV, eW, jE, jF, jG int32
	var bt, eX, jH, eY, jI, eZ, jJ, e0, jK, jL, jM, jN, bu, e1, jO, jP int32
	var bv, e2, jQ, e3, jR, e4, jS, e5, jT, jU, jV, jW, jX, e6, e7, e8 int32
	var jY, jZ, bw, e9, j0, fa, j1, fb, j2, fc, j3, j4, j5, j6, j7, fd int32
	var bx, by, j8, bz, fe, j9, ff, ka, fg, kb, fh, kc, kd, ke, kf, kg int32
	var kh, ki, ah, aB, kj, kk, aC, bA, bB, bC, kl, km, bD, g, kn, bE int32
	var ko, bF, kp, kq, D, bG, fi, kr, ks, fj, fk, bH, bI, fl, kt, ku int32
	var bJ, bK, E, bL, fm, kv, fn, kw, fo, fp, bM, bN, fq, kx, ky, bO int32
	var fr, F, bP, fs, kz, kA, ft, fu, bQ, bR, fv, kB, kC, bS, bT, kD int32
	var G, bU, fw, kE, kF, fx, fy, bV, bW, fz, kG, kH, bX, bY, bZ, fA int32
	var kI, kJ, fB, u, fC, fD, J, fE, fF, fG, b0, aD, X, kK, kL, fH int32
	var kM, fI, kN, kO, fJ, kP, kQ, kR, b1, fK, kS, fL, kT, fM, kU, fN int32
	var kV, kW, kX, kY, kZ, fO, fP, fQ, fR, Y, fS, fT, fU, b2, b3, b4 int32
	var b5, b6, k0, ai, fV, b7, b8, aE, k1, k2, k3, k4, k5, aF, k6, k7 int32
	var aG, b9, ca, cb, k8, k9, cc, e, fW, aH, la, lb, aI, cd, ce, cf int32
	var lc, ld, cg, aj, le, ch, ci, lf, fX, aJ, lg, lh, li, lj, aK, lk int32
	var ll, aL, cj, ck, cl, lm, ln, cm, i, fY, lo, fZ, lp, lq, cn, f0 int32
	var v, f1, f2, K, f3, f4, f5, co, aM, Z, lr, ls, f6, lt, f7, lu int32
	var lv, f8, lw, lx, ly, cp, f9, lz, ga, lA, gb, lB, gc, lC, lD, lE int32
	var lF, ak, lG, lH, aN, lI, lJ, aO, cq, cr, cs, lK, lL, ct, j, lM int32
	var cu, gd, w, ge, gf, L, gg, gh, gi, cv, aP, aa, lN, lO, gj, lP int32
	var gk, lQ, lR, gl, lS, lT, lU, cw, gm, lV, gn, lW, gp, lX, gq, lY int32
	var lZ, l7, l8, cx, al, l9, ma, mb, gr, mc, md, aQ, me, mf, aR, cy int32
	var cz, cA, mg, mh, cB, k, gs, mi, gt, mj, mk, cC, gu, x, gv, gw int32
	var N, gx, gy, gz, cD, aS, ab, ml, mm, gA, mn, gB, mo, mp, gC, mq int32
	var mr, ms, cE, gD, mt, gE, mu, gF, mv, gG, mw, mx, my, mz, au, mA int32
	var mB, aT, mC, mD, aU, cF, cG, cH, mE, mF, cI, l, gH, gI, mG, gJ int32
	var mH, mI, cJ, gK, gL, gM, y, gN, gO, O, gP, gQ, gR, cK, aV, ac int32
	var mJ, mK, gS, mL, gT, mM, mN, gU, mO, mP, mQ, cL, gV, mR, gW, mS int32
	var gX, mT, gY, mU, mV, mW, mX, am, aW, mY, mZ, aX, cM, cN, cO, m0 int32
	var m1, cP, an, aY, m2, m3, aZ, cQ, cR, cS, m4, m5, cT, q, m6, cU int32
	var cV, m7, gZ, cW, g0, m8, m9, g1, g2, cX, cY, g3, na, nb, cZ, nc int32
	var a0, nd, ne, a1, c0, c1, c2, nf, ng, c3, ao, g4, a2, nh, ni, a3 int32
	var c4, c5, c6, nj, nk, c7, r, nl, c8, c9, nm, g5, da, g6, nn, no int32
	var g7, g8, db, dc, g9, np, nq, dd, o, a4, ap, nr, ns, ha, hb, de int32
	var df, hc, nt, nu, dg, H, dh, hd, nv, nw, he, hf, di, dj, hg, nx int32
	var ny, dk, nz, nA, hh, hi, dl, dm, hj, nB, nC, dn, I, do, hk, nD int32
	var nE, hl, hm, dp, dq, hn, nF, nG, dr, ho, z, hp, hq, P, hr, hs int32
	var ht, ds, a5, ad, nH, nI, hu, nJ, hv, nK, nL, hw, nM, nN, nO, dt int32
	var hx, nP, hy, nQ, hz, nR, hA, nS, nT, nU, nV, nW, nX, nY, nZ, hB int32
	var n0, n1, hC, hD, hE, hF, hG, hH, du, hI, n2, n3, a6, n4, n5, a7 int32
	var dv, dw, dx, n6, n7, dy, p, n8, dz, hJ, A, hK, hL, Q, hM, hN int32
	var hO, dA, a8, ae, n9, oa, hP, ob, hQ, oc, od, hR, oe, of, og, dB int32
	var hS, oh, hT, oi, hU, oj, hV, ok, ol, om, on, af, oo, hW, op, hX int32
	var a9, oq, or, ba, dC, dD, dE, os, ot, dF, n, hY, hZ, ou, ov, h0 int32
	var ow, ox, h1, h2, h3, h4, B, h5, h6, R, h7, h8, h9, dG, bb, ag int32
	var oy, oz, ia, oA, ib, oB, oC, ic, oD, oE, oF, dH, id, oG, ie, oH int32
	var ig, oI, ih, oJ, oK, oL, oM, S, ii, oN, oO, W, dI, oP int32
	var ij, oQ, dJ, dK, ik, il, im, in int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = it, jc, jz, jJ, jS, j2, kb, kU, kW, lB, lD, lX, lZ, mv, mx, mT
	_, _, _, _, _, _, _ = mV, nR, nT, oj, ol, oI, oK
	bc = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if av != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -4294967296
au:
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ip != 1 {
		goto f
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	be = *(*int32)(unsafe.Add(a, uint32(iq)+16))
	dM = 0
	ir = *(*int32)(unsafe.Add(a, uint32(be)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ir)+20))
	is = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if dM < is {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	iv = Fn3887(m, dN, 8393950, 23)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn658(m, iv, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ix = Fn3887(m, iw, 8582551, 1)
	a = m.M
	b = m.StepsLeft
	if l1 == 2147483647 {
		goto ax
	}
	dR = 16
	aq = f + -48
	iB = m.G0
	T = iB - dR
	m.G0 = T
	dS = T + dR
	if l1 < 0 {
		goto ay
	}
	h = l1
	d = T + 5
az:
	dT = dS - d
	if dT <= 9 {
		goto aA
	}
aB:
	if uint32(h) <= 999999 {
		goto aC
	}
	if uint32(h) <= 99999999 {
		goto aD
	}
	bk = base.I32_div_u_s(h, int32(100000000))
	if uint32(h) <= 999999999 {
		goto aE
	}
	ar = 1
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(ar)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i4)
	eu = h - bk*100000000
	ev = 1000000
	ew = base.I32_div_u_s(eu, ev)
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(ew<<(uint(ar)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(i5)
	ex = eu - ew*ev
	ey = 10000
	ez = base.I32_div_u_s(ex, ey)
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(ez<<(uint(ar)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i6)
	eA = ex - ez*ey
	eB = 65535
	eC = 100
	eD = base.I32_div_u_s(eA&eB, eC)
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(eD<<(uint(ar)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i7)
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32((eA-eD*eC)&eB<<(uint(ar)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i8)
	C = d + 10
a:
	eE = C
aF:
	U = eE - (T + 5)
	if uint32(U) < 2147483639 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dL
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = f + -32
	goto au
aH:
	io = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	dL = io + 1
	goto t
at:
	bd = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bd
	if bd != 0 {
		goto aH
	}
	dL = -1
	goto t
f:
	if l1 == 0 {
		goto aI
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l3)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+28))
	m.StepsLeft = b - 1
	bm = m.T0[jj].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l4)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 200
	jk = *(*int32)(unsafe.Add(a, uint32(l3)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+36))
	m.StepsLeft = b - 1
	m.T0[jl].(func(*base.Module, int32, int32, int32))(m, f+-48, l3, f+-56)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eK == -2 {
		goto aJ
	}
	at = -1
	eL = base.B2i32(l1 == 1) | base.B2i32(eK == at)
	if bm == 0 {
		goto aK
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	ju = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if eL&(jt&ju) == 0 {
		Y = at
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	if V <= 6 {
		goto aL
	}
	if 3 <= uint32(l0-1) {
		goto aM
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = V
	fQ = base.B2i32(l0 != 0)
	fR = base.B2i32(l1 != 2147483647)
	b2 = fR
	b3 = fQ
	b4 = fQ | fR
	b5 = at
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if 65535 <= b6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = b6 + 1
aO:
	ai = b6
	fV = b2
	b7 = b4
	b8 = b5
	aE = b3
aP:
	k1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+28))
	m.StepsLeft = b - 1
	k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	b = m.StepsLeft
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+41)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	k6 = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	if uint32(k6) <= 59 {
		goto aQ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ca = (0-b9)&7 + b9
	cb = ca + 60
	k8 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if base.B2i32(uint32(k8) < uint32(cb))|base.B2i32(uint32(cb) < uint32(b9)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cb
	if ca != 0 {
		e = ca
		goto aR
	}
v:
	m.StepsLeft = b - 1
	k9 = Fn2611(m, aF, 60)
	a = m.M
	b = m.StepsLeft
	cc = k9
aS:
	if cc == 0 {
		goto c
	}
	e = cc
aR:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fW
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k4)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = fW
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = 25407544
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	la = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	if uint32(la) <= 11 {
		goto aT
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ce = (0-cd)&7 + cd
	cf = ce + 12
	lc = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if base.B2i32(uint32(lc) < uint32(cf))|base.B2i32(uint32(cf) < uint32(cd)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cf
	if ce != 0 {
		aj = ce
		goto aU
	}
w:
	m.StepsLeft = b - 1
	ld = Fn2611(m, aH, 12)
	a = m.M
	b = m.StepsLeft
	cg = ld
aV:
	if cg == 0 {
		goto aW
	}
	aj = cg
aU:
	le = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	ch = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(aj))) = ci
	if ci < ch {
		goto aX
	}
	fX = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(aj))) = fX
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aj
	*(*uint16)(unsafe.Add(a, uint32(e)+58)) = uint16(aJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+57)) = uint8(k5)
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(base.B2i32(k3 == aJ))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 25407912
	if l6 == aJ {
		goto x
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+41)))
	if lg != 0 {
		goto x
	}
	lh = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(lh)
x:
	if b7 == 0 {
		ak = e
		goto h
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(li)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	lj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	if uint32(lk) <= 67 {
		goto aZ
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ck = (0-cj)&7 + cj
	cl = ck + 68
	lm = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if base.B2i32(uint32(lm) < uint32(cl))|base.B2i32(uint32(cl) < uint32(cj)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cl
	if ck != 0 {
		i = ck
		goto z
	}
y:
	m.StepsLeft = b - 1
	ln = Fn2611(m, aK, 68)
	a = m.M
	b = m.StepsLeft
	cm = ln
a0:
	if cm != 0 {
		i = cm
		goto z
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dO = dM
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	it = Fn3887(m, dN, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	dP = dO + 1
	iu = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if dP < iu {
		dO = dP
		goto a1
	}
	goto aw
A:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jc = base.B2i32(base.I32_extend8_s(as) < 0)
	if base.I32_extend8_s(as) < 0 {
		goto a2
	}
	eI = f + -48
a3:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.I32_extend8_s(as) < 0 {
		goto a4
	}
	eJ = as & 255
a5:
	m.StepsLeft = b - 1
	je = Fn3887(m, ix, eI, eJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jf = Fn3887(m, je, 8393935, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, jf)
	a = m.M
	b = m.StepsLeft
	jg = int32(*(*int8)(unsafe.Add(a, uint32(c)+27)))
	if 0 <= jg {
		goto f
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, jh)
	a = m.M
	b = m.StepsLeft
	goto f
ax:
	dQ = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(dQ)
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(iy)
	iz = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(iz)
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(iA)
	as = dQ
	goto A
ay:
	iC = 45
	*(*uint8)(unsafe.Add(a, uint32(T)+5)) = uint8(iC)
	h = 0 - l1
	d = T + 6
	goto az
aA:
	dU = 1
	dV = int32(uint32((32-base.I32_clz(h|dU))*1233) >> 12)
	iD = *(*int32)(unsafe.Add(a, uint32(dV<<2)+uint32(_consts[24])))
	if dT < dV-base.B2i32(uint32(h) < uint32(iD))+dU {
		eE = dS
		goto aF
	}
	goto aB
aC:
	if uint32(h) <= 9999 {
		goto a6
	}
	bg = base.I32_div_u_s(h, int32(10000))
	if uint32(h) <= 99999 {
		goto a7
	}
	bh = 1
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<(uint(bh)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iO)
	d2 = h - bg*10000
	d3 = 65535
	d4 = 100
	d5 = base.I32_div_u_s(d2&d3, d4)
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<(uint(bh)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iP)
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32((d2-d5*d4)&d3<<(uint(bh)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iQ)
	C = d + 6
	goto a
a6:
	if uint32(h) <= 99 {
		goto a8
	}
	dW = h & 65535
	bf = base.I32_div_u_s(dW, int32(100))
	if uint32(h) <= 999 {
		goto a9
	}
	dX = 1
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(dX)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iJ)
	iK = int32(*(*uint16)(unsafe.Add(a, uint32((h-bf*100)&65535<<(uint(dX)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iK)
	C = d + 4
	goto a
a8:
	if !(uint32(h) <= 9) {
		iF = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iF)
		C = d + 2
		goto a
	}
	iE = h | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iE)
	C = d + 1
	goto a
a9:
	iG = bf | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iG)
	iH = base.I32_rem_u_s(dW, int32(100))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(iI)
	C = d + 3
	goto a
a7:
	iL = bg | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iL)
	dY = base.I32_rem_u_s(h, int32(10000))
	dZ = 100
	d0 = base.I32_div_u_s(dY, dZ)
	d1 = 1
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<(uint(d1)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(iM)
	iN = int32(*(*uint16)(unsafe.Add(a, uint32((dY-d0*dZ)&65535<<(uint(d1)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(iN)
	C = d + 5
	goto a
aD:
	bi = base.I32_div_u_s(h, int32(1000000))
	if !(uint32(h) <= 9999999) {
		aw = 1
		iV = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<(uint(aw)%32))+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iV)
		ed = h - bi*1000000
		ee = 10000
		ef = base.I32_div_u_s(ed, ee)
		iW = int32(*(*uint16)(unsafe.Add(a, uint32(ef<<(uint(aw)%32))+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iW)
		eg = ed - ef*ee
		eh = 65535
		ei = 100
		ej = base.I32_div_u_s(eg&eh, ei)
		iX = int32(*(*uint16)(unsafe.Add(a, uint32(ej<<(uint(aw)%32))+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iX)
		iY = int32(*(*uint16)(unsafe.Add(a, uint32((eg-ej*ei)&eh<<(uint(aw)%32))+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iY)
		C = d + 8
		goto a
	}
	iR = bi + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iR)
	d6 = base.I32_rem_u_s(h, int32(1000000))
	d7 = 10000
	d8 = base.I32_div_u_s(d6, d7)
	bj = 1
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<(uint(bj)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(iS)
	d9 = d6 - d8*d7
	ea = 65535
	eb = 100
	ec = base.I32_div_u_s(d9&ea, eb)
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<(uint(bj)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(iT)
	iU = int32(*(*uint16)(unsafe.Add(a, uint32((d9-ec*eb)&ea<<(uint(bj)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(iU)
	C = d + 7
	goto a
aE:
	iZ = bk | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iZ)
	ek = base.I32_rem_u_s(h, int32(100000000))
	el = 1000000
	em = base.I32_div_u_s(ek, el)
	ax = 1
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(em<<(uint(ax)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(i0)
	en = ek - em*el
	eo = 10000
	ep = base.I32_div_u_s(en, eo)
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(ep<<(uint(ax)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(i1)
	eq = en - ep*eo
	er = 65535
	es = 100
	et = base.I32_div_u_s(eq&er, es)
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(et<<(uint(ax)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(i2)
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32((eq-et*es)&er<<(uint(ax)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(i3)
	C = d + 9
	goto a
ba:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	as = ja
	goto A
aG:
	if uint32(U) <= 10 {
		goto bb
	}
	eF = 2147483640
	eG = U & eF
	m.StepsLeft = b - 1
	eH = Fn909(m, eG+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = eG - eF
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aq))) = eH
	bl = eH
bc:
	if U != 0 {
		goto bd
	}
be:
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+U))) = uint8(i9)
	m.G0 = T + 16
	goto ba
bb:
	*(*uint8)(unsafe.Add(a, uint32(aq)+11)) = uint8(U)
	bl = aq
	goto bc
bd:
	base.MemoryCopy(m, bl, T+5, U)
	goto be
a2:
	eI = jb
	goto a3
a4:
	eJ = jd
	goto a5
c:
	oO = m.G0
	W = oO - 1056
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8402548
	dI = W + 32
	m.StepsLeft = b - 1
	Fn3720(m, dI, 8452071, W+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(W))) = dI
	oP = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, oP, 8631474, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dI
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ii != 0 {
		goto bf
	}
bg:
	m.G0 = c - -64
	m.StepsLeft = b
	return S
aI:
	S = l5
	goto b
aJ:
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+33)) = uint8(jm)
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	jo = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if uint32(jo) <= 43 {
		goto bh
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bo = (0-bn)&7 + bn
	bp = bo + 44
	jq = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if base.B2i32(uint32(jq) < uint32(bp))|base.B2i32(uint32(bp) < uint32(bn)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bp
	if bo != 0 {
		t = bo
		goto bi
	}
B:
	m.StepsLeft = b - 1
	jr = Fn2611(m, ay, 44)
	a = m.M
	b = m.StepsLeft
	bq = jr
bj:
	if bq == 0 {
		goto c
	}
	t = bq
bi:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(jn)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = 25407368
	S = t
	goto b
bh:
	m.StepsLeft = b - 1
	jp = Fn2612(m, ay, 44)
	a = m.M
	b = m.StepsLeft
	bq = jp
	goto bj
d:
	fS = base.B2i32(l1 != 2147483647)
	fT = 1
	fU = base.B2i32(0 < l0)
	if 0 < l0 {
		b2 = fS
		b3 = fU
		b4 = fT
		b5 = Y
		goto u
	}
	if l1 == 2147483647 {
		ai = -1
		fV = bc
		b7 = bc
		b8 = Y
		aE = 0
		goto aP
	}
	b2 = fS
	b3 = fU
	b4 = fT
	b5 = Y
	goto u
aM:
	if l0|base.B2i32(4 <= l1) != 0 {
		Y = at
		goto d
	}
	goto g
bk:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aA + 1
	Y = aA
	goto d
aK:
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aA < 65535 {
		goto bk
	}
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+33)) = uint8(js)
	Y = aA
	goto d
aL:
	eM = 7
	br = l0 + base.B2i32(l0 != l1)
	eN = V * br
	if eM <= br {
		goto bl
	}
	eO = eN
bm:
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = eO
	if uint32(l0-1) < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = V
	if l0|base.B2i32(4 <= l1) != 0 {
		Y = at
		goto d
	}
	e8 = l1 * V
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = e8
	if 6 < e8 {
		goto g
	}
	jY = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if jY == 1 {
		goto bo
	}
bp:
	if l1 <= 0 {
		goto bq
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	fd = j7
	bx = l5
	by = bc
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fd&1 != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(kh)
	ki = m.G0
	ah = ki - 16
	m.G0 = ah
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	kj = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	if uint32(kj) <= 47 {
		goto bu
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC == 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bB = (0-bA)&7 + bA
	bC = bB + 48
	kl = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if base.B2i32(uint32(kl) < uint32(bC))|base.B2i32(uint32(bC) < uint32(bA)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bC
	if bB != 0 {
		g = bB
		goto D
	}
C:
	m.StepsLeft = b - 1
	km = Fn2611(m, aB, 48)
	a = m.M
	b = m.StepsLeft
	bD = km
bv:
	if bD != 0 {
		g = bD
		goto D
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eO = eM
	goto bm
bn:
	eP = 6
	if base.B2i32(eP < br)|base.B2i32(eP < eN) != 0 {
		goto g
	}
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if jv == 1 {
		goto bw
	}
bx:
	eU = 2147483647
	if l1 == eU {
		goto by
	}
	eV = l1 - l0
bz:
	eW = 1
	m.StepsLeft = b - 1
	jE = Fn4095(m, 0, eV, l2, l3, l4, l5, eW)
	a = m.M
	b = m.StepsLeft
	jF = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if jF == eW {
		goto bA
	}
bB:
	bu = 0
	e1 = jE
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if jO == 1 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	e6 = Fn4075(m, l3, l4, e1)
	a = m.M
	b = m.StepsLeft
	e7 = bu + 1
	if l0 != e7 {
		bu = e7
		e1 = e6
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = V
	S = e6
	goto b
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	bs = *(*int32)(unsafe.Add(a, uint32(jw)+16))
	eQ = 0
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(jx)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if eQ < jy {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	jB = Fn3887(m, eR, 8628508, 51)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jC = Fn658(m, jB, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jD = Fn3887(m, jC, 8590017, 7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, jD)
	a = m.M
	b = m.StepsLeft
	goto bx
bF:
	eS = eQ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jz = Fn3887(m, eR, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	eT = eS + 1
	jA = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if eT < jA {
		eS = eT
		goto bH
	}
	goto bG
by:
	eV = eU
	goto bz
bA:
	jG = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	bt = *(*int32)(unsafe.Add(a, uint32(jG)+16))
	eX = 0
	jH = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(jH)+20))
	jI = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if eX < jI {
		goto bI
	}
bJ:
	m.StepsLeft = b - 1
	jL = Fn3887(m, eY, 8628422, 17)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jM = Fn658(m, jL, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn3887(m, jM, 8447174, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, jN)
	a = m.M
	b = m.StepsLeft
	goto bB
bI:
	eZ = eX
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jJ = Fn3887(m, eY, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	e0 = eZ + 1
	jK = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if e0 < jK {
		eZ = e0
		goto bK
	}
	goto bJ
bD:
	jP = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	bv = *(*int32)(unsafe.Add(a, uint32(jP)+16))
	e2 = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(jQ)+20))
	jR = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if e2 < jR {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	jU = Fn3887(m, e3, 8628465, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jV = Fn658(m, jU, bu+1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jW = Fn3887(m, jV, 8629117, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jX = Fn658(m, jW, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, jX)
	a = m.M
	b = m.StepsLeft
	goto bE
bL:
	e4 = e2
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jS = Fn3887(m, e3, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	e5 = e4 + 1
	jT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if e5 < jT {
		e4 = e5
		goto bN
	}
	goto bM
bo:
	jZ = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	bw = *(*int32)(unsafe.Add(a, uint32(jZ)+16))
	e9 = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(j0)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if e9 < j1 {
		goto bO
	}
bP:
	m.StepsLeft = b - 1
	j4 = Fn3887(m, fa, 8628422, 17)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j5 = Fn658(m, j4, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j6 = Fn3887(m, j5, 8447151, 22)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, j6)
	a = m.M
	b = m.StepsLeft
	goto bp
bO:
	fb = e9
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j2 = Fn3887(m, fa, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	fc = fb + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if fc < j3 {
		fb = fc
		goto bQ
	}
	goto bP
bq:
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = V
	S = l5
	goto b
bR:
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = V
	S = g
	goto b
bs:
	j8 = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	bz = *(*int32)(unsafe.Add(a, uint32(j8)+16))
	fe = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(j9)+20))
	ka = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if fe < ka {
		goto bS
	}
bT:
	m.StepsLeft = b - 1
	kd = Fn3887(m, ff, 8628465, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ke = Fn658(m, kd, by+1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kf = Fn3887(m, ke, 8629117, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kg = Fn658(m, kf, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, kg)
	a = m.M
	b = m.StepsLeft
	goto bt
bS:
	fg = fe
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kb = Fn3887(m, ff, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	fh = fg + 1
	kc = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if fh < kc {
		fg = fh
		goto bU
	}
	goto bT
bV:
	if l2 != 0 {
		goto bW
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bP < fs {
		goto bX
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ft = 1
	fu = fs<<(uint(ft)%32) | ft
	m.StepsLeft = b - 1
	bQ = Fn11164(m, kA, fu, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < bR {
		goto bY
	}
	bS = bR
bZ:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bS + 1
	bT = bQ + bS<<3
b0:
	*(*int32)(unsafe.Add(a, uint32(bT))) = l5
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 0
	m.StepsLeft = b - 1
	kD = Fn4075(m, l3, l4, bx)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bU < fw {
		goto b1
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fx = 1
	fy = fw<<(uint(fx)%32) | fx
	m.StepsLeft = b - 1
	bV = Fn11164(m, kF, fy, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 0 < bW {
		goto b2
	}
	bX = bW
b3:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bX + 1
	bY = bV + bX<<3
b4:
	*(*int32)(unsafe.Add(a, uint32(bY))) = kD
	bZ = bY
E:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = fA
	if l6 == fA {
		goto F
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+41)))
	if kI != 0 {
		goto F
	}
	kJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(kJ)
F:
	fB = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if fB == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(fB)))
	if u == 0 {
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fC == 0 {
		goto b5
	}
	J = fC
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if uint32(g) < uint32(fE) {
		goto b6
	}
	if uint32(g) <= uint32(fE) {
		goto H
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fG != 0 {
		J = fG
		goto G
	}
	b0 = J
	aD = J + 4
I:
	m.StepsLeft = b - 1
	X = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kn = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	bE = *(*int32)(unsafe.Add(a, uint32(f+-52)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(f+-12))))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bF
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ko)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bE
	*(*int32)(unsafe.Add(a, uint32(g)+17)) = bF
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = kn
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(g))) = 25407544
	m.StepsLeft = b - 1
	kp = Fn3993(m, bE, ah+12, ah+8)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+44)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = kp
	m.G0 = ah + 16
	goto bV
bu:
	m.StepsLeft = b - 1
	kk = Fn2612(m, aB, 48)
	a = m.M
	b = m.StepsLeft
	bD = kk
	goto bv
bW:
	m.StepsLeft = b - 1
	kq = Fn4075(m, l3, l4, bx)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bG < fi {
		goto b8
	}
	ks = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fj = 1
	fk = fi<<(uint(fj)%32) | fj
	m.StepsLeft = b - 1
	bH = Fn11164(m, ks, fk, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 0 < bI {
		goto b9
	}
	bJ = bI
ca:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bJ + 1
	bK = bH + bJ<<3
cb:
	*(*int32)(unsafe.Add(a, uint32(bK))) = kq
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bL < fm {
		goto cc
	}
	kw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fo = 1
	fp = fm<<(uint(fo)%32) | fo
	m.StepsLeft = b - 1
	bM = Fn11164(m, kw, fp, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 0 < bN {
		goto cd
	}
	bO = bN
ce:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bO + 1
	fr = bM + bO<<3
	*(*int32)(unsafe.Add(a, uint32(fr))) = l5
	bZ = fr
	goto E
b8:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bG + 1
	kr = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = kr + bG<<3
	goto cb
b9:
	fl = bI << 3
	if fl != 0 {
		goto cf
	}
cg:
	ku = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bJ = ku
	goto ca
cf:
	kt = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, bH, kt, fl)
	goto cg
cc:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bL + 1
	kv = *(*int32)(unsafe.Add(a, uint32(E)))
	fn = kv + bL<<3
	*(*int32)(unsafe.Add(a, uint32(fn))) = l5
	bZ = fn
	goto E
cd:
	fq = bN << 3
	if fq != 0 {
		goto ch
	}
ci:
	ky = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bO = ky
	goto ce
ch:
	kx = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, bM, kx, fq)
	goto ci
bX:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bP + 1
	kz = *(*int32)(unsafe.Add(a, uint32(F)))
	bT = kz + bP<<3
	goto b0
bY:
	fv = bR << 3
	if fv != 0 {
		goto cj
	}
ck:
	kC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bS = kC
	goto bZ
cj:
	kB = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, bQ, kB, fv)
	goto ck
b1:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bU + 1
	kE = *(*int32)(unsafe.Add(a, uint32(G)))
	bY = kE + bU<<3
	goto b4
b2:
	fz = bW << 3
	if fz != 0 {
		goto cl
	}
cm:
	kH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bX = kH
	goto b3
cl:
	kG = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, bV, kG, fz)
	goto cm
i:
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if kQ == 1 {
		goto cn
	}
	fO = 0
co:
	fP = by + 1
	if l1 != fP {
		fd = fO
		bx = g
		by = fP
		goto br
	}
	goto bR
H:
	goto i
b5:
	fD = u + 4
	b0 = fD
	aD = fD
	goto I
b6:
	fF = *(*int32)(unsafe.Add(a, uint32(J)))
	if fF != 0 {
		J = fF
		goto G
	}
	b0 = J
	aD = J
	goto I
b7:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = kK
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	kL = *(*int32)(unsafe.Add(a, uint32(u)))
	fH = *(*int32)(unsafe.Add(a, uint32(kL)))
	if fH != 0 {
		goto cp
	}
	fI = X
cq:
	kN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	Fn3977(m, kN, fI)
	a = m.M
	b = m.StepsLeft
	kO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = kO + fJ
	kP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = kP + fJ
	goto H
cp:
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	kM = *(*int32)(unsafe.Add(a, uint32(aD)))
	fI = kM
	goto cq
cn:
	kR = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	b1 = *(*int32)(unsafe.Add(a, uint32(kR)+16))
	fK = 0
	kS = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(kS)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if fK < kT {
		goto cr
	}
cs:
	m.StepsLeft = b - 1
	kW = Fn3887(m, fL, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	kX = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+8))
	m.StepsLeft = b - 1
	Fn4070(m, kY, g)
	a = m.M
	b = m.StepsLeft
	kZ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	fO = kZ
	goto co
cr:
	fM = fK
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kU = Fn3887(m, fL, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	fN = fM + 1
	kV = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if fN < kV {
		fM = fN
		goto ct
	}
	goto cs
aN:
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+33)) = uint8(k0)
	goto aO
aQ:
	m.StepsLeft = b - 1
	k7 = Fn2612(m, aF, 60)
	a = m.M
	b = m.StepsLeft
	cc = k7
	goto aS
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	lb = Fn2612(m, aH, 12)
	a = m.M
	b = m.StepsLeft
	cg = lb
	goto aV
aX:
	m.StepsLeft = b - 1
	lf = Fn4037(m, le, ch)
	a = m.M
	b = m.StepsLeft
	fX = lf
	goto aY
h:
	if bm != 0 {
		cx = ak
		goto j
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	lH = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	if uint32(lI) <= 67 {
		goto cu
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO == 0 {
		goto J
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cr = (0-cq)&7 + cq
	cs = cr + 68
	lK = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if base.B2i32(uint32(lK) < uint32(cs))|base.B2i32(uint32(cs) < uint32(cq)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cs
	if cr != 0 {
		j = cr
		goto K
	}
J:
	m.StepsLeft = b - 1
	lL = Fn2611(m, aN, 68)
	a = m.M
	b = m.StepsLeft
	ct = lL
cv:
	if ct != 0 {
		j = ct
		goto K
	}
	goto c
cw:
	f0 = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if f0 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(f0)))
	if v == 0 {
		goto k
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if f1 == 0 {
		goto cx
	}
	K = f1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if uint32(i) < uint32(f3) {
		goto cy
	}
	if uint32(i) <= uint32(f3) {
		goto M
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if f5 != 0 {
		K = f5
		goto L
	}
	co = K
	aM = K + 4
N:
	m.StepsLeft = b - 1
	Z = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fY = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	lo = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	fZ = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	lp = *(*int32)(unsafe.Add(a, uint32(fZ)+36))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f+-20))))
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cn
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(lq)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = lp
	*(*int32)(unsafe.Add(a, uint32(i)+17)) = cn
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = fZ
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = lo
	*(*int32)(unsafe.Add(a, uint32(i))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fY
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = fY
	goto cw
aZ:
	m.StepsLeft = b - 1
	ll = Fn2612(m, aK, 68)
	a = m.M
	b = m.StepsLeft
	cm = ll
	goto a0
k:
	lx = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if lx != 1 {
		ak = i
		goto h
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	cp = *(*int32)(unsafe.Add(a, uint32(ly)+16))
	f9 = 0
	lz = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(lz)+20))
	lA = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if f9 < lA {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	lD = Fn3887(m, ga, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	lE = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	m.StepsLeft = b - 1
	Fn4070(m, lF, i)
	a = m.M
	b = m.StepsLeft
	ak = i
	goto h
M:
	goto k
cx:
	f2 = v + 4
	co = f2
	aM = f2
	goto N
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if f4 != 0 {
		K = f4
		goto L
	}
	co = K
	aM = K
	goto N
cz:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = lr
	*(*int32)(unsafe.Add(a, uint32(aM))) = Z
	ls = *(*int32)(unsafe.Add(a, uint32(v)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if f6 != 0 {
		goto cC
	}
	f7 = Z
cD:
	lu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn3977(m, lu, f7)
	a = m.M
	b = m.StepsLeft
	lv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f8 = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = lv + f8
	lw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = lw + f8
	goto M
cC:
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	lt = *(*int32)(unsafe.Add(a, uint32(aM)))
	f7 = lt
	goto cD
cA:
	gb = f9
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lB = Fn3887(m, ga, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gc = gb + 1
	lC = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if gc < lC {
		gb = gc
		goto cE
	}
	goto cB
j:
	m.StepsLeft = b - 1
	al = Fn4075(m, l3, l4, cx)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(al)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+76))
	m.StepsLeft = b - 1
	mb = m.T0[ma].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	if mb != 0 {
		goto cF
	}
	if bm != 0 {
		au = al
		goto l
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(mc)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	md = *(*int32)(unsafe.Add(a, uint32(al)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	aQ = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	if uint32(me) <= 67 {
		goto cG
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cz = (0-cy)&7 + cy
	cA = cz + 68
	mg = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if base.B2i32(uint32(mg) < uint32(cA))|base.B2i32(uint32(cA) < uint32(cy)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cA
	if cz != 0 {
		k = cz
		goto P
	}
O:
	m.StepsLeft = b - 1
	mh = Fn2611(m, aQ, 68)
	a = m.M
	b = m.StepsLeft
	cB = mh
cH:
	if cB != 0 {
		k = cB
		goto P
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lM = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cu
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(lG)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = lM
	*(*int32)(unsafe.Add(a, uint32(j)+17)) = cu
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = 7
	*(*int32)(unsafe.Add(a, uint32(j))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = b8
	gd = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if gd == cu {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(gd)))
	if w == 0 {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ge == 0 {
		goto cI
	}
	L = ge
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if uint32(j) < uint32(gg) {
		goto cJ
	}
	if uint32(j) <= uint32(gg) {
		goto R
	}
	gi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if gi != 0 {
		L = gi
		goto Q
	}
	cv = L
	aP = L + 4
S:
	m.StepsLeft = b - 1
	aa = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	lJ = Fn2612(m, aN, 68)
	a = m.M
	b = m.StepsLeft
	ct = lJ
	goto cv
m:
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if lT != 1 {
		cx = j
		goto j
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	cw = *(*int32)(unsafe.Add(a, uint32(lU)+16))
	gm = 0
	lV = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(lV)+20))
	lW = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if gm < lW {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	lZ = Fn3887(m, gn, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	l7 = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	m.StepsLeft = b - 1
	Fn4070(m, l8, j)
	a = m.M
	b = m.StepsLeft
	cx = j
	goto j
R:
	goto m
cI:
	gf = w + 4
	cv = gf
	aP = gf
	goto S
cJ:
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if gh != 0 {
		L = gh
		goto Q
	}
	cv = L
	aP = L
	goto S
cK:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	lN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = lN
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	lO = *(*int32)(unsafe.Add(a, uint32(w)))
	gj = *(*int32)(unsafe.Add(a, uint32(lO)))
	if gj != 0 {
		goto cN
	}
	gk = aa
cO:
	lQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	Fn3977(m, lQ, gk)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = lR + gl
	lS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = lS + gl
	goto R
cN:
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	lP = *(*int32)(unsafe.Add(a, uint32(aP)))
	gk = lP
	goto cO
cL:
	gp = gm
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lX = Fn3887(m, gn, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gq = gp + 1
	lY = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if gq < lY {
		gp = gq
		goto cP
	}
	goto cM
cF:
	if aE != 0 {
		goto cQ
	}
	gr = l5
cR:
	S = gr
	goto b
cQ:
	gr = al
	goto cR
l:
	if eL != 0 {
		am = au
		goto n
	}
	ij = *(*int64)(unsafe.Add(a, uint32(c)+16))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(mA)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = au
	mB = *(*int32)(unsafe.Add(a, uint32(au)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(ij)
	oQ = int64(uint64(ij) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(oQ)
	aT = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if uint32(mC) <= 67 {
		goto cS
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto T
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cG = (0-cF)&7 + cF
	cH = cG + 68
	mE = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(mE) < uint32(cH))|base.B2i32(uint32(cH) < uint32(cF)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cH
	if cG != 0 {
		l = cG
		goto U
	}
T:
	m.StepsLeft = b - 1
	mF = Fn2611(m, aT, 68)
	a = m.M
	b = m.StepsLeft
	cI = mF
cT:
	if cI != 0 {
		l = cI
		goto U
	}
	goto c
cU:
	gu = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if gu == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(gu)))
	if x == 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gv == 0 {
		goto cV
	}
	N = gv
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if uint32(k) < uint32(gx) {
		goto cW
	}
	if uint32(k) <= uint32(gx) {
		goto W
	}
	gz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if gz != 0 {
		N = gz
		goto V
	}
	cD = N
	aS = N + 4
X:
	m.StepsLeft = b - 1
	ab = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gs = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	mi = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	gt = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	mj = *(*int32)(unsafe.Add(a, uint32(gt)+36))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(f+-20))))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cC
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(mk)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = mj
	*(*int32)(unsafe.Add(a, uint32(k)+17)) = cC
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = gt
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = mi
	*(*int32)(unsafe.Add(a, uint32(k))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = cC
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = gs
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = gs
	goto cU
cG:
	m.StepsLeft = b - 1
	mf = Fn2612(m, aQ, 68)
	a = m.M
	b = m.StepsLeft
	cB = mf
	goto cH
o:
	mr = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if mr != 1 {
		au = k
		goto l
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	cE = *(*int32)(unsafe.Add(a, uint32(ms)+16))
	gD = 0
	mt = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(mt)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if gD < mu {
		goto cY
	}
cZ:
	m.StepsLeft = b - 1
	mx = Fn3887(m, gE, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	my = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+8))
	m.StepsLeft = b - 1
	Fn4070(m, mz, k)
	a = m.M
	b = m.StepsLeft
	au = k
	goto l
W:
	goto o
cV:
	gw = x + 4
	cD = gw
	aS = gw
	goto X
cW:
	gy = *(*int32)(unsafe.Add(a, uint32(N)))
	if gy != 0 {
		N = gy
		goto V
	}
	cD = N
	aS = N
	goto X
cX:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ml
	*(*int32)(unsafe.Add(a, uint32(aS))) = ab
	mm = *(*int32)(unsafe.Add(a, uint32(x)))
	gA = *(*int32)(unsafe.Add(a, uint32(mm)))
	if gA != 0 {
		goto c0
	}
	gB = ab
c1:
	mo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	Fn3977(m, mo, gB)
	a = m.M
	b = m.StepsLeft
	mp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gC = 1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = mp + gC
	mq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = mq + gC
	goto W
c0:
	*(*int32)(unsafe.Add(a, uint32(x))) = gA
	mn = *(*int32)(unsafe.Add(a, uint32(aS)))
	gB = mn
	goto c1
cY:
	gF = gD
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mv = Fn3887(m, gE, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gG = gF + 1
	mw = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if gG < mw {
		gF = gG
		goto c2
	}
	goto cZ
n:
	if fV != 0 {
		goto c3
	}
	dJ = 0
c4:
	if aE != 0 {
		goto c5
	}
	dK = 0
c6:
	o = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if l2 != 0 {
		goto c7
	}
	im = dK | base.I64_extend_i32_u(l5)
	if ap < a4 {
		goto c8
	}
	nA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	hh = 1
	hi = a4<<(uint(hh)%32) | hh
	m.StepsLeft = b - 1
	dl = Fn11164(m, nA, hi, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < dm {
		goto c9
	}
	dn = dm
da:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dn + 1
	*(*int64)(unsafe.Add(a, uint32(dl+dn<<3))) = im
db:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l5
	in = dJ | base.I64_extend_i32_u(am)
	I = *(*int32)(unsafe.Add(a, uint32(e)+40))
	do = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if do < hk {
		goto dc
	}
	nE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	hl = 1
	hm = hk<<(uint(hl)%32) | hl
	m.StepsLeft = b - 1
	dp = Fn11164(m, nE, hm, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 0 < dq {
		goto dd
	}
	dr = dq
de:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dr + 1
	*(*int64)(unsafe.Add(a, uint32(dp+dr<<3))) = in
df:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
Y:
	ho = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if ho == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(ho)))
	if z == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if hp == 0 {
		goto dg
	}
	P = hp
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if uint32(e) < uint32(hr) {
		goto dh
	}
	if uint32(e) <= uint32(hr) {
		goto aa
	}
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ht != 0 {
		P = ht
		goto Z
	}
	ds = P
	a5 = P + 4
ab:
	m.StepsLeft = b - 1
	ad = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gH = *(*int32)(unsafe.Add(a, uint32(f+-20)))
	gI = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	mG = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	gJ = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	mH = *(*int32)(unsafe.Add(a, uint32(gJ)+36))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cJ
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(mI)
	gK = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gK
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = mH
	*(*int32)(unsafe.Add(a, uint32(l)+17)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = gJ
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = mG
	*(*int32)(unsafe.Add(a, uint32(l))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = gI
	if gH == gK {
		goto dj
	}
	gL = gH
dk:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if gM == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(gM)))
	if y == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gN == 0 {
		goto dl
	}
	O = gN
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if uint32(l) < uint32(gP) {
		goto dm
	}
	if uint32(l) <= uint32(gP) {
		goto ad
	}
	gR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gR != 0 {
		O = gR
		goto ac
	}
	cK = O
	aV = O + 4
ae:
	m.StepsLeft = b - 1
	ac = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.StepsLeft = b - 1
	mD = Fn2612(m, aT, 68)
	a = m.M
	b = m.StepsLeft
	cI = mD
	goto cT
dj:
	gL = gI
	goto dk
q:
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if mP != 1 {
		am = l
		goto n
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	cL = *(*int32)(unsafe.Add(a, uint32(mQ)+16))
	gV = 0
	mR = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(mR)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if gV < mS {
		goto do
	}
dp:
	m.StepsLeft = b - 1
	mV = Fn3887(m, gW, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	mW = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+8))
	m.StepsLeft = b - 1
	Fn4070(m, mX, l)
	a = m.M
	b = m.StepsLeft
	am = l
	goto n
ad:
	goto q
dl:
	gO = y + 4
	cK = gO
	aV = gO
	goto ae
dm:
	gQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if gQ != 0 {
		O = gQ
		goto ac
	}
	cK = O
	aV = O
	goto ae
dn:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = mJ
	*(*int32)(unsafe.Add(a, uint32(aV))) = ac
	mK = *(*int32)(unsafe.Add(a, uint32(y)))
	gS = *(*int32)(unsafe.Add(a, uint32(mK)))
	if gS != 0 {
		goto dq
	}
	gT = ac
dr:
	mM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	Fn3977(m, mM, gT)
	a = m.M
	b = m.StepsLeft
	mN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mN + gU
	mO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = mO + gU
	goto ad
dq:
	*(*int32)(unsafe.Add(a, uint32(y))) = gS
	mL = *(*int32)(unsafe.Add(a, uint32(aV)))
	gT = mL
	goto dr
do:
	gX = gV
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mT = Fn3887(m, gW, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gY = gX + 1
	mU = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if gY < mU {
		gX = gY
		goto ds
	}
	goto dp
c3:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	mY = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	if uint32(mY) <= 11 {
		goto dt
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto af
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cN = (0-cM)&7 + cM
	cO = cN + 12
	m0 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if base.B2i32(uint32(m0) < uint32(cO))|base.B2i32(uint32(cO) < uint32(cM)) != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cO
	if cN != 0 {
		an = cN
		goto du
	}
af:
	m.StepsLeft = b - 1
	m1 = Fn2611(m, aW, 12)
	a = m.M
	b = m.StepsLeft
	cP = m1
dv:
	if cP == 0 {
		goto c
	}
	an = cP
du:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	if uint32(m2) <= 11 {
		goto dw
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ == 0 {
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cR = (0-cQ)&7 + cQ
	cS = cR + 12
	m4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if base.B2i32(uint32(m4) < uint32(cS))|base.B2i32(uint32(cS) < uint32(cQ)) != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cS
	if cR != 0 {
		q = cR
		goto dx
	}
ag:
	m.StepsLeft = b - 1
	m5 = Fn2611(m, aY, 12)
	a = m.M
	b = m.StepsLeft
	cT = m5
dy:
	if cT == 0 {
		goto dz
	}
	q = cT
dx:
	m6 = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	cU = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV < cU {
		goto dA
	}
	gZ = 0
dB:
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	cW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cW < g0 {
		goto dC
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g1 = 1
	g2 = g0<<(uint(g1)%32) | g1
	m.StepsLeft = b - 1
	cX = Fn11164(m, m9, g2, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < cY {
		goto dD
	}
	cZ = cY
dE:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(cX+cZ<<2))) = an
dF:
	dJ = base.I64_extend_i32_u(q) << 32
	goto c4
dt:
	m.StepsLeft = b - 1
	mZ = Fn2612(m, aW, 12)
	a = m.M
	b = m.StepsLeft
	cP = mZ
	goto dv
dz:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	m.StepsLeft = b - 1
	m3 = Fn2612(m, aY, 12)
	a = m.M
	b = m.StepsLeft
	cT = m3
	goto dy
dA:
	m.StepsLeft = b - 1
	m7 = Fn3989(m, m6, cU)
	a = m.M
	b = m.StepsLeft
	gZ = m7
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cW + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(m8+cW<<2))) = an
	goto dF
dD:
	g3 = cY << 2
	if g3 != 0 {
		goto dG
	}
dH:
	nb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cZ = nb
	goto dE
dG:
	na = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, cX, na, g3)
	goto dH
c5:
	nc = *(*int32)(unsafe.Add(a, uint32(l4)+1084))
	a0 = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if uint32(nd) <= 11 {
		goto dI
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c1 = (0-c0)&7 + c0
	c2 = c1 + 12
	nf = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if base.B2i32(uint32(nf) < uint32(c2))|base.B2i32(uint32(c2) < uint32(c0)) != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = c2
	if c1 != 0 {
		ao = c1
		goto dJ
	}
ah:
	m.StepsLeft = b - 1
	ng = Fn2611(m, a0, 12)
	a = m.M
	b = m.StepsLeft
	c3 = ng
dK:
	if c3 == 0 {
		goto c
	}
	ao = c3
dJ:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = l0
	g4 = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(ao))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g4
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	nh = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	if uint32(nh) <= 11 {
		goto dL
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto ai
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	c5 = (0-c4)&7 + c4
	c6 = c5 + 12
	nj = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if base.B2i32(uint32(nj) < uint32(c6))|base.B2i32(uint32(c6) < uint32(c4)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = c6
	if c5 != 0 {
		r = c5
		goto dM
	}
ai:
	m.StepsLeft = b - 1
	nk = Fn2611(m, a2, 12)
	a = m.M
	b = m.StepsLeft
	c7 = nk
dN:
	if c7 == 0 {
		goto dO
	}
	r = c7
dM:
	nl = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	if c9 < c8 {
		goto dP
	}
	g5 = 0
dQ:
	*(*int32)(unsafe.Add(a, uint32(r))) = g5
	da = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if da < g6 {
		goto dR
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g7 = 1
	g8 = g6<<(uint(g7)%32) | g7
	m.StepsLeft = b - 1
	db = Fn11164(m, no, g8, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < dc {
		goto dS
	}
	dd = dc
dT:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dd + 1
	*(*int32)(unsafe.Add(a, uint32(db+dd<<2))) = ao
dU:
	dK = base.I64_extend_i32_u(r) << 32
	goto c6
dI:
	m.StepsLeft = b - 1
	ne = Fn2612(m, a0, 12)
	a = m.M
	b = m.StepsLeft
	c3 = ne
	goto dK
dO:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	ni = Fn2612(m, a2, 12)
	a = m.M
	b = m.StepsLeft
	c7 = ni
	goto dN
dP:
	m.StepsLeft = b - 1
	nm = Fn3989(m, nl, c8)
	a = m.M
	b = m.StepsLeft
	g5 = nm
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = da + 1
	nn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(nn+da<<2))) = ao
	goto dU
dS:
	g9 = dc << 2
	if g9 != 0 {
		goto dV
	}
dW:
	nq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dd = nq
	goto dT
dV:
	np = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, db, np, g9)
	goto dW
c7:
	ik = dJ | base.I64_extend_i32_u(am)
	if ap < a4 {
		goto dX
	}
	ns = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ha = 1
	hb = a4<<(uint(ha)%32) | ha
	m.StepsLeft = b - 1
	de = Fn11164(m, ns, hb, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < df {
		goto dY
	}
	dg = df
dZ:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dg + 1
	*(*int64)(unsafe.Add(a, uint32(de+dg<<3))) = ik
d0:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
	il = dK | base.I64_extend_i32_u(l5)
	H = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if dh < hd {
		goto d1
	}
	nw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	he = 1
	hf = hd<<(uint(he)%32) | he
	m.StepsLeft = b - 1
	di = Fn11164(m, nw, hf, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 0 < dj {
		goto d2
	}
	dk = dj
d3:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(H))) = di
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dk + 1
	*(*int64)(unsafe.Add(a, uint32(di+dk<<3))) = il
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l5
	goto Y
dX:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ap + 1
	nr = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(nr+ap<<3))) = ik
	goto d0
dY:
	hc = df << 3
	if hc != 0 {
		goto d4
	}
d5:
	nu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dg = nu
	goto dZ
d4:
	nt = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, de, nt, hc)
	goto d5
d1:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dh + 1
	nv = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(nv+dh<<3))) = il
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l5
	goto Y
d2:
	hg = dj << 3
	if hg != 0 {
		goto d6
	}
d7:
	ny = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dk = ny
	goto d3
d6:
	nx = *(*int32)(unsafe.Add(a, uint32(H)))
	base.MemoryCopy(m, di, nx, hg)
	goto d7
c8:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ap + 1
	nz = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(nz+ap<<3))) = im
	goto db
c9:
	hj = dm << 3
	if hj != 0 {
		goto d8
	}
d9:
	nC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dn = nC
	goto da
d8:
	nB = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, dl, nB, hj)
	goto d9
dc:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = do + 1
	nD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(nD+do<<3))) = in
	goto df
dd:
	hn = dq << 3
	if hn != 0 {
		goto ea
	}
eb:
	nG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dr = nG
	goto de
ea:
	nF = *(*int32)(unsafe.Add(a, uint32(I)))
	base.MemoryCopy(m, dp, nF, hn)
	goto eb
p:
	nN = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if nN == 1 {
		goto ec
	}
ed:
	if aE == 0 {
		af = e
		goto e
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l3)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+28))
	m.StepsLeft = b - 1
	nY = m.T0[nX].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	b = m.StepsLeft
	if nY <= 0 {
		af = e
		goto e
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+41)))
	if nZ != 0 {
		af = e
		goto e
	}
	hB = 256
	n0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+28))
	m.StepsLeft = b - 1
	hC = m.T0[n1].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	b = m.StepsLeft
	if hB <= hC {
		goto ee
	}
	hD = hC
ef:
	hE = 256
	if hE <= l0 {
		goto eg
	}
	hF = l0
eh:
	hG = hD * hF
	hH = 0
	if hH < hG {
		goto ei
	}
	du = hH
ej:
	if 255 <= du {
		goto ek
	}
	hI = du
el:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	n3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n4 = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	if uint32(n4) <= 67 {
		goto em
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if a7 == 0 {
		goto aj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dw = (0-dv)&7 + dv
	dx = dw + 68
	n6 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if base.B2i32(uint32(n6) < uint32(dx))|base.B2i32(uint32(dx) < uint32(dv)) != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = dx
	if dw != 0 {
		p = dw
		goto ak
	}
aj:
	m.StepsLeft = b - 1
	n7 = Fn2611(m, a6, 68)
	a = m.M
	b = m.StepsLeft
	dy = n7
en:
	if dy != 0 {
		p = dy
		goto ak
	}
	goto c
aa:
	goto p
dg:
	hq = z + 4
	ds = hq
	a5 = hq
	goto ab
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(P)))
	if hs != 0 {
		P = hs
		goto Z
	}
	ds = P
	a5 = P
	goto ab
di:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = nH
	*(*int32)(unsafe.Add(a, uint32(a5))) = ad
	nI = *(*int32)(unsafe.Add(a, uint32(z)))
	hu = *(*int32)(unsafe.Add(a, uint32(nI)))
	if hu != 0 {
		goto eo
	}
	hv = ad
ep:
	nK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn3977(m, nK, hv)
	a = m.M
	b = m.StepsLeft
	nL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hw = 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = nL + hw
	nM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = nM + hw
	goto aa
eo:
	*(*int32)(unsafe.Add(a, uint32(z))) = hu
	nJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	hv = nJ
	goto ep
ec:
	nO = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	dt = *(*int32)(unsafe.Add(a, uint32(nO)+16))
	hx = 0
	nP = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(nP)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if hx < nQ {
		goto eq
	}
er:
	m.StepsLeft = b - 1
	nT = Fn3887(m, hy, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	nU = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+8))
	m.StepsLeft = b - 1
	Fn4070(m, nV, e)
	a = m.M
	b = m.StepsLeft
	goto ed
eq:
	hz = hx
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	nR = Fn3887(m, hy, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	hA = hz + 1
	nS = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if hA < nS {
		hz = hA
		goto es
	}
	goto er
e:
	if b7 == 0 {
		S = af
		goto b
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(oo)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hW
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	op = *(*int32)(unsafe.Add(a, uint32(af)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hW
	hX = f + -8
	a9 = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if uint32(oq) <= 67 {
		goto et
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto al
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	dD = (0-dC)&7 + dC
	dE = dD + 68
	os = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if base.B2i32(uint32(os) < uint32(dE))|base.B2i32(uint32(dE) < uint32(dC)) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dE
	if dD != 0 {
		n = dD
		goto am
	}
al:
	m.StepsLeft = b - 1
	ot = Fn2611(m, a9, 68)
	a = m.M
	b = m.StepsLeft
	dF = ot
eu:
	if dF != 0 {
		n = dF
		goto am
	}
	goto c
ee:
	hD = hB
	goto ef
eg:
	hF = hE
	goto eh
ei:
	du = hG
	goto ej
ek:
	hI = 255
	goto el
ak:
	n8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dz
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(n2)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = n8
	*(*int32)(unsafe.Add(a, uint32(p)+17)) = dz
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 9
	*(*int32)(unsafe.Add(a, uint32(p))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if hJ == dz {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if A == 0 {
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hK == 0 {
		goto ev
	}
	Q = hK
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if uint32(p) < uint32(hM) {
		goto ew
	}
	if uint32(p) <= uint32(hM) {
		goto ao
	}
	hO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if hO != 0 {
		Q = hO
		goto an
	}
	dA = Q
	a8 = Q + 4
ap:
	m.StepsLeft = b - 1
	ae = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
em:
	m.StepsLeft = b - 1
	n5 = Fn2612(m, a6, 68)
	a = m.M
	b = m.StepsLeft
	dy = n5
	goto en
r:
	of = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if of != 1 {
		af = p
		goto e
	}
	og = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	dB = *(*int32)(unsafe.Add(a, uint32(og)+16))
	hS = 0
	oh = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(oh)+20))
	oi = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if hS < oi {
		goto ey
	}
ez:
	m.StepsLeft = b - 1
	ol = Fn3887(m, hT, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	om = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	on = *(*int32)(unsafe.Add(a, uint32(om)+8))
	m.StepsLeft = b - 1
	Fn4070(m, on, p)
	a = m.M
	b = m.StepsLeft
	af = p
	goto e
ao:
	goto r
ev:
	hL = A + 4
	dA = hL
	a8 = hL
	goto ap
ew:
	hN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if hN != 0 {
		Q = hN
		goto an
	}
	dA = Q
	a8 = Q
	goto ap
ex:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = n9
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	oa = *(*int32)(unsafe.Add(a, uint32(A)))
	hP = *(*int32)(unsafe.Add(a, uint32(oa)))
	if hP != 0 {
		goto eA
	}
	hQ = ae
eB:
	oc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn3977(m, oc, hQ)
	a = m.M
	b = m.StepsLeft
	od = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hR = 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = od + hR
	oe = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = oe + hR
	goto ao
eA:
	*(*int32)(unsafe.Add(a, uint32(A))) = hP
	ob = *(*int32)(unsafe.Add(a, uint32(a8)))
	hQ = ob
	goto eB
ey:
	hU = hS
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oj = Fn3887(m, hT, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	hV = hU + 1
	ok = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if hV < ok {
		hU = hV
		goto eC
	}
	goto ez
am:
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hX)))
	ou = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	ov = *(*int32)(unsafe.Add(a, uint32(f+-20)))
	h0 = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	ow = *(*int32)(unsafe.Add(a, uint32(h0)+36))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = h1
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ox)
	h2 = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h2
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ow
	*(*int32)(unsafe.Add(a, uint32(n)+17)) = h1
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = h0
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ov
	*(*int32)(unsafe.Add(a, uint32(n))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ou
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = hZ
	if hY == h2 {
		goto eD
	}
	h3 = hY
eE:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	if h4 == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(h4)))
	if B == 0 {
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if h5 == 0 {
		goto eF
	}
	R = h5
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uint32(n) < uint32(h7) {
		goto eG
	}
	if uint32(n) <= uint32(h7) {
		goto ar
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if h9 != 0 {
		R = h9
		goto aq
	}
	dG = R
	bb = R + 4
as:
	m.StepsLeft = b - 1
	ag = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto eH
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	m.StepsLeft = b - 1
	or = Fn2612(m, a9, 68)
	a = m.M
	b = m.StepsLeft
	dF = or
	goto eu
eD:
	h3 = hZ
	goto eE
s:
	oE = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if oE != 1 {
		S = n
		goto b
	}
	oF = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	dH = *(*int32)(unsafe.Add(a, uint32(oF)+16))
	id = 0
	oG = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(oG)+20))
	oH = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if id < oH {
		goto eI
	}
eJ:
	m.StepsLeft = b - 1
	oK = Fn3887(m, ie, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	oL = *(*int32)(unsafe.Add(a, uint32(l4)+1076))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	m.StepsLeft = b - 1
	Fn4070(m, oM, n)
	a = m.M
	b = m.StepsLeft
	S = n
	goto b
ar:
	goto s
eF:
	h6 = B + 4
	dG = h6
	bb = h6
	goto as
eG:
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if h8 != 0 {
		R = h8
		goto aq
	}
	dG = R
	bb = R
	goto as
eH:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	oy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = oy
	*(*int32)(unsafe.Add(a, uint32(bb))) = ag
	oz = *(*int32)(unsafe.Add(a, uint32(B)))
	ia = *(*int32)(unsafe.Add(a, uint32(oz)))
	if ia != 0 {
		goto eK
	}
	ib = ag
eL:
	oB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn3977(m, oB, ib)
	a = m.M
	b = m.StepsLeft
	oC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC + ic
	oD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = oD + ic
	goto ar
eK:
	*(*int32)(unsafe.Add(a, uint32(B))) = ia
	oA = *(*int32)(unsafe.Add(a, uint32(bb)))
	ib = oA
	goto eL
eI:
	ig = id
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oI = Fn3887(m, ie, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	ih = ig + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if ih < oJ {
		ig = ih
		goto eM
	}
	goto eJ
bf:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ii)+16)) = oN
	goto bg
}
func Fn5822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, gI, be, gJ, cX, gK, cY, bf, cZ, aa, N, bg, gL, c0, c1 int32
	var j, gM, x, y, gN, d, c2, c3, c4, bh, bi, gO, gP, gQ, gR, gS int32
	var au, gT, gU, bj, c5, c6, c7, gV, gW, c8, c9, da, db, av, O, ab int32
	var dc, aw, bk, ac, gX, bl, dd, gY, gZ, bm, g0, de, df, g1, g2, g3 int32
	var dg, dh, g4, di, dj, dk, ax, P, g5, ay, g6, dl, z, f, bn, bo int32
	var ad, dm, az, aA, dn, bp, g7, aB, do, g8, dp, bq, A, ae, g9, B int32
	var aC, ha, dq, dr, br, hb, ds, dt, hc, du, dv, bs, hd, dw, dx, bt int32
	var aD, dy, bu, dz, he, dA, dB, dC, dD, bv, hf, af, bw, dE, dF, dG int32
	var bx, dH, dI, by, hg, bz, hh, aE, dJ, hi, dK, hj, bA, bB, dL, bC int32
	var bD, hk, dM, dN, aF, dO, hl, dP, hm, hn, dQ, bE, bF, bG, bH, ho int32
	var dR, dS, dT, hp, dU, dV, dW, bI, ag, hq, dX, hr, hs, dY, dZ, ah int32
	var bJ, ai, ht, d0, d1, aG, d2, d3, d4, aj, d5, aH, aI, d6, bK, hu int32
	var aJ, d7, hv, d8, bL, C, ak, hw, D, aK, hx, d9, ea, bM, hy, eb int32
	var ec, hz, ed, ee, bN, hA, ef, eg, bO, aL, eh, bP, ei, hB, ej, ek int32
	var el, em, bQ, hC, al, bR, en, eo, ep, bS, eq, er, bT, hD, bU, hE int32
	var aM, es, hF, et, hG, bV, bW, eu, bX, bY, hH, ev, ew, aN, ex, hI int32
	var ey, hJ, hK, ez, bZ, b0, b1, b2, hL, eA, eB, eC, hM, eD, eE, eF int32
	var b3, am, hN, eG, hO, eH, hP, eI, an, b4, aO, aP, hQ, i, hR, ao int32
	var eJ, eK, b5, eL, eM, eN, eO, b6, hS, hT, eP, hU, hV, hW, hX, eQ int32
	var eR, hY, hZ, h0, h1, h2, h3, eS, h4, h5, h6, g, h7, h8, h9, ia int32
	var ib, ic, id, ie, eT, ig, eU, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, r, ap, aQ, it, eV, eW, eX, iu, iv, iw, b7, ix, b8 int32
	var iy, eY, iz, E, iA, iB, eZ, e0, e1, iC, iD, aq, iE, iF, e2, iG int32
	var iH, e3, c, Q, R, S, b9, ar, T, iI, e4, F, aR, ca, t, cb int32
	var e5, cc, cd, iJ, iK, iL, ce, aS, cf, iM, e6, e7, e8, e9, fa, fb int32
	var cg, fc, ch, fd, aT, iN, fe, iO, ci, cj, u, aU, ff, ck, fg, iP int32
	var iQ, iR, cl, aV, cm, iS, fh, fi, fj, fk, fl, fm, cn, co, cp, aW int32
	var iT, fn, iU, G, fo, cq, iV, iW, iX, iY, iZ, i0, i1, fp, i2, cr int32
	var fq, i3, fr, fs, ft, i4, cs, fu, i5, ct, fv, i6, i7, cu, cv, cw int32
	var i8, U, i9, fw, ja, jb, fx, as, fy, jc, jd, je, jf, jg, aX, jh int32
	var fz, k, fA, cx, V, H, v, ji, jj, jk, jl, cy, fB, aY, fC, fD int32
	var fE, cz, cA, jm, fF, jn, jo, jp, jq, cB, jr, fG, aZ, l, fH, fI int32
	var js, jt, ju, jv, cC, fJ, a0, fK, fL, fM, cD, cE, jw, fN, fO, jx int32
	var jy, fP, jz, jA, fQ, cF, W, a1, jB, fR, jC, jD, s, jE, jF, jG int32
	var jH, jI, cG, fS, a2, fT, fU, fV, cH, cI, jJ, fW, jK, fX, cJ, cK int32
	var X, cL, jL, jM, jN, jO, jP, jQ, jR, cM, jS, fY, a3, n, fZ, f0 int32
	var jT, jU, jV, jW, cN, f1, a4, f2, f3, f4, cO, cP, jX, f5, f6, jY int32
	var jZ, f7, j0, j1, f8, cQ, a5, a6, j2, f9, j3, j4, ga, gb, gc, j5 int32
	var j6, j7, gd, a7, ge, j8, j9, ka, kb, at, kc, gf, gg, kd, gh, ke int32
	var kf, kg, a8, p, kh, gi, gj, gk, ki, gl, kj, I, o, J, K, Y int32
	var kk, kl, gm, a9, q, ba, bb, km, kn, gn, ko, kp, gp, gq, gr, gs int32
	var Z, kq, kr, ks, kt, gt, gu, gv, bc, ku, kv, gw, gx, gy, bd, kw int32
	var kx int32
	var ky, cR, cS, kz, cT, gz, gA, cU, gB, kA, cV, kB, w, L, gC, gD int64
	var cW, gE, gF int64
	var gG, gH float64
	h = m.G0
	e = h + -64
	m.G0 = e
	if l1 != 0 {
		goto R
	}
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	kw = *(*int32)(unsafe.Add(a, uint32(bd)+52))
	kx = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	*(*int32)(unsafe.Add(a, uint32(kw))) = kx
	m.G0 = bd - -64
	m.StepsLeft = b
	return gw
w:
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	ku = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	kv = *(*int32)(unsafe.Add(a, uint32(bc)+44))
	gw = gt
	gx = ku
	gy = kv
	bd = bc
	goto v
S:
	gt = 0
	gu = aa
	gv = c1
	bc = e
	goto w
T:
	gw = 0
	gx = bf
	gy = cZ
	bd = e
	goto v
R:
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(e)+60)) = uint32(ky)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l0 + 12
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gI
	if l1 == 1 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if gJ&16 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	cY = Fn5955(m, be, l0)
	a = m.M
	b = m.StepsLeft
	bf = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + -24
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cZ
	if cY == 0 {
		goto T
	}
	aa = bf
	N = h + -16
V:
	if base.B2i32(l1 == 3)|base.B2i32(uint32(l1) <= 2) != 0 {
		goto n
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if gL&16 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	c0 = Fn5955(m, bg, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + -36
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c1
	if c0 == 0 {
		goto S
	}
	j = h + -28
X:
	if base.B2i32(l1 == 5)|base.B2i32(uint32(l1) <= 4) != 0 {
		goto n
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	kz = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = kz
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 52
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gM
	if uint64(cR) < 18446743528248705024 {
		goto Y
	}
	gG = base.F64_convert_i32_s(base.I32_wrap_i64(cR))
Z:
	x = base.I32_trunc_sat_f64_s(gG)
	if uint64(cS) < 18446743528248705024 {
		goto aa
	}
	gH = base.F64_convert_i32_s(base.I32_wrap_i64(cS))
ab:
	y = base.I32_trunc_sat_f64_s(gH)
	gN = m.G0
	d = gN - 336
	m.G0 = d
	c2 = h + -4
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bh = c4 - 16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if bi != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609546
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = be
	cX = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cX
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + -24
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = gK
	aa = cX
	N = h + -16
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bg
	*(*int32)(unsafe.Add(a, uint32(aa))) = h + -36
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h + -24
	j = h + -28
	goto X
ad:
	kq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(kq))) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	kt = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	gt = gq
	gu = ks
	gv = kt
	bc = Z
	goto w
Y:
	gG = base.F64_reinterpret_i64(cR)
	goto Z
aa:
	gH = base.F64_reinterpret_i64(cS)
	goto ab
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(gp))) = gs
	m.G0 = gr + 336
	goto ad
y:
	gV = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = c8
	c9 = d + 200 | c8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c9
	da = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = da
	db = 1
	av = l0 | db
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 25392352
	O = d + 240
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = O
	ab = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = gW
	dc = 99
	aw = bi - db
	if uint32(dc) <= uint32(aw) {
		goto ae
	}
	bk = aw
af:
	ac = d + 216
	if 5 <= uint32(aw) {
		goto ag
	}
	if aw == 0 {
		di = c9
		goto ah
	}
ai:
	bl = 8
	dd = bk
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c2)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	cT = *(*int64)(unsafe.Add(a, uint32(gZ+bl)))
	if cT&-4294967296 != -523986010112 {
		goto ak
	}
	gz = cT
al:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int64)(unsafe.Add(a, uint32(g1+g2<<3))) = gz
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	dg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = g3 + dg
	dh = dd - dg
	if dh != 0 {
		bl = bl + 8
		dd = dh
		goto aj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	di = g4
ah:
	dj = 4
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dj
	dk = d + 128 | dj
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 25392352
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = di
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ab
	ax = d + 168
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ax
	P = d + 144
	gA = *(*int64)(unsafe.Add(a, uint32(h+-48)))
	if gA&-4294967296 == -498216206336 {
		goto am
	}
	c = d
	Q = e
	R = O
	S = ax
an:
	b9 = x + gV
	if uint32(b9) < uint32(x) {
		goto z
	}
	if uint32(x) <= uint32(b9) {
		goto ao
	}
	ar = 0
ap:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	iI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e4&64 != 0 {
		goto aq
	}
	F = iI
ar:
	aR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if e4&1024 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	ci = 1
	cj = F + aR<<(uint(ci)%32)
	u = aR
	aU = F + y<<(uint(ci)%32)
	ff = T
	ck = ci
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	iP = *(*int32)(unsafe.Add(a, uint32(c)+284))
	iQ = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	iR = Fn2327(m, iP, iQ, x, ar, ac, P, ff, F, aU, cj, c, c+288, c+320)
	a = m.M
	b = m.StepsLeft
	if iR != 0 {
		goto au
	}
	cn = u
	co = ck
	cp = aU + 2
av:
	if uint32(cp) < uint32(cj) {
		goto aw
	}
ax:
	G = cn
	fo = co
ay:
	if fo&1 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25954168
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 1
	cq = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	iV = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(iV)
	iW = *(*int32)(unsafe.Add(a, uint32(N)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+1)))
	if iX&4 == 0 {
		goto e
	}
	iY = *(*int32)(unsafe.Add(a, uint32(j)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+1)))
	if iZ&4 == 0 {
		goto e
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+1)))
	if i1&4 == 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if fp != 0 {
		goto az
	}
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if ft == 0 {
		goto aB
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	cs = i4
	fu = ft << 3
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int64)(unsafe.Add(a, uint32(cs)))
	if gF&-4294967296 != -523986010112 {
		goto aD
	}
aE:
	ct = 8
	fv = fu - ct
	if fv != 0 {
		cs = cs + ct
		fu = fv
		goto aC
	}
	cu = ct
A:
	cv = 0
	if uint32(G) <= 1073741822 {
		goto aF
	}
aG:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 0 {
		goto aH
	}
aI:
	p = cv
c:
	kh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	switch kh - 1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		I = p
		o = c
		J = Q
		K = R
		Y = S
	}
f:
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = 25392352
	kk = *(*int32)(unsafe.Add(a, uint32(o)+132))
	kl = *(*int32)(unsafe.Add(a, uint32(o)+136))
	*(*int32)(unsafe.Add(a, uint32(kk))) = kl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+148))
	if gm == Y {
		a9 = I
		q = o
		ba = J
		bb = K
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, gm)
	a = m.M
	b = m.StepsLeft
	a9 = I
	q = o
	ba = J
	bb = K
o:
	*(*int32)(unsafe.Add(a, uint32(q)+200)) = 25392352
	km = *(*int32)(unsafe.Add(a, uint32(q)+204))
	kn = *(*int32)(unsafe.Add(a, uint32(q)+208))
	*(*int32)(unsafe.Add(a, uint32(km))) = kn
	gn = *(*int32)(unsafe.Add(a, uint32(q)+220))
	if bb != gn {
		goto aL
	}
aM:
	ko = *(*int32)(unsafe.Add(a, uint32(q)+276))
	kp = *(*int32)(unsafe.Add(a, uint32(q)+280))
	gp = ko
	gq = a9
	gr = q
	gs = kp
	Z = ba
	goto x
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612521
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gO = *(*int32)(unsafe.Add(a, uint32(c3)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if gQ != 25358736 {
		goto p
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if gR != bi {
		goto p
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if gS&128 != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gT&16 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	bj = Fn5955(m, au, l0)
	a = m.M
	b = m.StepsLeft
	c5 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = c5
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bj
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 276
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = c6
	if bj != 0 {
		c7 = bj
		goto y
	}
	gp = c5
	gq = 0
	gr = d
	gs = c6
	Z = e
	goto x
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = l0 + 24
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 276
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = gU
	c7 = au
	goto y
ae:
	bk = dc
	goto af
ag:
	m.StepsLeft = b - 1
	gX = Fn2324(m, ac, bk)
	a = m.M
	b = m.StepsLeft
	if gX != 0 {
		goto ai
	}
	a9 = da
	q = d
	ba = e
	bb = O
	goto o
ak:
	bm = base.I32_wrap_i64(cT)
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if g0&16 != 0 {
		df = bm
		goto B
	}
	m.StepsLeft = b - 1
	de = Fn5955(m, bm, l0)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		df = de
		goto B
	}
	a9 = 0
	q = d
	ba = e
	bb = O
	goto o
B:
	gz = base.I64_extend_i32_u(df) | -489626271744
	goto al
am:
	*(*uint32)(unsafe.Add(a, uint32(d)+124)) = uint32(gA)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l0 + 12
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 116
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = g5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = 25392332
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dl&64 != 0 {
		goto aO
	}
	z = g6
aP:
	f = d + 12
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dl&1024 != 0 {
		goto aQ
	}
	aG = 0
	if z == aG {
		i = aG
		goto a
	}
	d2 = 1
	d3 = bn << (uint(d2) % 32)
	d4 = y << (uint(d2) % 32)
	if uint32(d3) <= uint32(d4+2) {
		i = aG
		goto a
	}
	aj = z + d3
	d5 = z + d4
	aH = aG
	aI = d5
	d6 = d5 + 2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = aI + 4
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if hu != 60 {
		goto aS
	}
	if uint32(aj) <= uint32(bK) {
		i = aH
		goto a
	}
	aJ = 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = aI + aJ
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	if hv != 62 {
		goto aU
	}
	bL = 0
	m.StepsLeft = b - 1
	C = Fn6721(m, l0, bK, (aJ-4)>>1)
	a = m.M
	b = m.StepsLeft
	if C == bL {
		aq = bL
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if ak&512 == 0 {
		bP = C
		goto C
	}
	if ak&2048 != 0 {
		goto aV
	}
	hw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ak&64 != 0 {
		goto aW
	}
	D = hw
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ak&1024 != 0 {
		goto aY
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ed = (hz + 208) & 255
	if uint32(aK) < 2 {
		aL = ed
		goto q
	}
	ee = ed
	bN = D + 2
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	ef = ee*10 + (hA+208)&255
	eg = bN + 2
	if uint32(eg) < uint32(D+aK<<1) {
		ee = ef
		bN = eg
		goto aZ
	}
	bO = ef
a0:
	if bO < 0 {
		bP = C
		goto C
	}
	aL = bO
q:
	eh = 1
	bP = aL<<(uint(eh)%32) | eh
C:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ei == hB {
		goto a1
	}
	eG = ei
a2:
	hO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eH = 2
	*(*int32)(unsafe.Add(a, uint32(hO+eG<<(uint(eH)%32)))) = bP
	hP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eI = hP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eI
	an = eI
	b4 = d7 + eH
a3:
	if uint32(aj) <= uint32(b4) {
		i = an
		goto a
	}
	aO = b4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO + 2
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if hQ == 36 {
		goto a5
	}
	if uint32(aP) < uint32(aj) {
		aO = aP
		goto a4
	}
	i = an
a:
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = l0 + 48
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 308
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = hR
	ao = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = -523986010112
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 288
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = eJ
	if i == 0 {
		goto a6
	}
	eK = d + 124
	b5 = d + 296
	eL = d + 316
	eM = d + 328
	eN = 0
	eO = eN
	b6 = eN
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(hS+b6)))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = hT
	eP = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = base.I64_extend_i32_u(eP) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ao
	hU = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d + 320
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(eP)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	eQ = *(*int32)(unsafe.Add(a, uint32(hX)+20))
	if eQ != 0 {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	hY = Fn6978(m, l0, eK, eM, eL, b5)
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+320))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+324))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	if hY != 0 {
		goto D
	}
	E = 0
d:
	iA = *(*int32)(unsafe.Add(a, uint32(d)+288))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+292))
	eZ = E
	e0 = iA
	e1 = iB
ba:
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	iC = *(*int32)(unsafe.Add(a, uint32(d)+308))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	aq = eZ
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25392332
	iE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e2 != 4 {
		goto bb
	}
bc:
	iG = *(*int32)(unsafe.Add(a, uint32(d)+116))
	iH = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	e3 = 0
	if aq == e3 {
		I = e3
		o = d
		J = e
		K = O
		Y = ax
		goto f
	}
	c = d
	Q = e
	R = O
	S = ax
	goto an
aO:
	z = ay + 8
	goto aP
aQ:
	bo = 0
	if base.B2i32(z == bo)|base.B2i32(uint32(bn) <= uint32(y+1)) != 0 {
		i = bo
		goto a
	}
	ad = z + bn
	dm = z + y
	az = bo
	aA = dm
	dn = dm + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = aA + 2
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if g7 != 60 {
		goto be
	}
	if uint32(ad) <= uint32(bp) {
		i = az
		goto a
	}
	aB = 2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = aA + aB
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if g8 != 62 {
		goto bg
	}
	bq = 0
	m.StepsLeft = b - 1
	A = Fn6720(m, l0, bp, aB-2)
	a = m.M
	b = m.StepsLeft
	if A == bq {
		aq = bq
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae&512 == 0 {
		bu = A
		goto E
	}
	if ae&2048 != 0 {
		goto bh
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ae&64 != 0 {
		goto bi
	}
	B = g9
bj:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ae&1024 != 0 {
		goto bk
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	du = (hc + 208) & 255
	if uint32(aC) < 2 {
		aD = du
		goto r
	}
	dv = du
	bs = B + 2
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dw = dv*10 + (hd+208)&255
	dx = bs + 2
	if uint32(dx) < uint32(B+aC<<1) {
		dv = dw
		bs = dx
		goto bl
	}
	bt = dw
bm:
	if bt < 0 {
		bu = A
		goto E
	}
	aD = bt
r:
	dy = 1
	bu = aD<<(uint(dy)%32) | dy
E:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	he = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dz == he {
		goto bn
	}
	dX = dz
bo:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(hr+dX<<2))) = bu
	hs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dY = 1
	dZ = hs + dY
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	ah = dZ
	bJ = do + dY
bp:
	if uint32(ad) <= uint32(bJ) {
		i = ah
		goto a
	}
	ai = bJ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if ht != 36 {
		goto br
	}
	d1 = ai + 1
	if uint32(d1) < uint32(ad) {
		az = ah
		aA = ai
		dn = d1
		goto bd
	}
	i = ah
	goto a
be:
	ah = az
	bJ = bp
	goto bp
bg:
	dp = aB + 1
	if aA+dp != ad {
		aB = dp
		goto bf
	}
	i = az
	goto a
bh:
	aD = int32(uint32(ae) >> 16)
	goto r
bi:
	B = A + 8
	goto bj
bk:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	dq = (ha - 48) & 255
	if uint32(aC) < 2 {
		aD = dq
		goto r
	}
	dr = dq
	br = B + 1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ds = dr*10 + (hb-48)&255
	dt = br + 1
	if uint32(dt) < uint32(B+aC) {
		dr = ds
		br = dt
		goto bs
	}
	bt = ds
	goto bm
bn:
	dA = 1
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dB == 4 {
		goto bt
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if af == 0 {
		goto bu
	}
	if 268435455 < uint32(af) {
		goto bv
	}
	bw = 1
	dE = 3
	dF = af << (uint(dE) % 32)
	dG = af
	bx = af<<(uint(bw)%32) | base.B2i32(uint32(dE) < uint32(bw<<(uint(0-base.I32_clz(dF-bw))%32)-dF))
bw:
	dH = bx << 2
	m.StepsLeft = b - 1
	dI = Fn1061(m, dH)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		dQ = dG
		bE = dB
		bF = dI
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if by&1 != 0 {
		goto bx
	}
	hg = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+73)) = uint8(hg)
	ag = 0
i:
	if ag == 0 {
		aq = bq
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dX = hq
	goto bo
s:
	ag = bI
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dV
	bI = 1
	goto s
F:
	if dQ == 0 {
		goto by
	}
	bG = bF
	bH = bE
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ho
	dR = 4
	dS = bH + dR
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(dS) < uint32(dT+hp<<2) {
		bG = bG + dR
		bH = dS
		goto bz
	}
	dU = dT
bA:
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = bF
	dW = bx
	goto G
bx:
	aF = 0
	dO = by & -2
	hl = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	m.StepsLeft = b - 1
	dP = Fn5610(m, hl, aF, dH, aF, dO)
	a = m.M
	b = m.StepsLeft
	if dP == aF {
		bI = aF
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = hm
	bE = hn
	bF = dP
	goto F
H:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dL != 0 {
		goto bB
	}
bC:
	dV = bB
	dW = dA
	goto G
bD:
	aE = 0
	dJ = bv & -2
	hi = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	m.StepsLeft = b - 1
	dK = Fn5610(m, hi, aE, 4, aE, dJ)
	a = m.M
	b = m.StepsLeft
	if dK == aE {
		bI = aE
		goto s
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bA = hj
	bB = dK
	goto H
bt:
	dC = 4
	m.StepsLeft = b - 1
	dD = Fn1061(m, dC)
	a = m.M
	b = m.StepsLeft
	if dD != 0 {
		bA = dC
		bB = dD
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if bv&1 != 0 {
		goto bD
	}
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+73)) = uint8(hf)
	ag = 0
	goto i
bv:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz&1 != 0 {
		goto bE
	}
	hh = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+74)) = uint8(hh)
	ag = 0
	goto i
bu:
	dG = 0
	bx = dA
	goto bw
bE:
	m.StepsLeft = b - 1
	Fn6732(m, bz&-2)
	a = m.M
	b = m.StepsLeft
	ag = 0
	goto i
bB:
	bC = bB
	bD = bA
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = hk
	dM = 4
	dN = bD + dM
	if uint32(dN) < uint32(bA+dL<<2) {
		bC = bC + dM
		bD = dN
		goto bF
	}
	goto bC
by:
	dU = bE
	goto bA
br:
	d0 = ai + 1
	if d0 != ad {
		ai = d0
		goto bq
	}
	i = ah
	goto a
bG:
	i = an
	goto a
aS:
	an = aH
	b4 = bK
	goto a3
aU:
	d8 = aJ + 2
	if uint32(aI+d8) < uint32(aj) {
		aJ = d8
		goto aT
	}
	i = aH
	goto a
aV:
	aL = int32(uint32(ak) >> 16)
	goto q
aW:
	D = C + 8
	goto aX
aY:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	d9 = (hx - 48) & 255
	if uint32(aK) < 2 {
		aL = d9
		goto q
	}
	ea = d9
	bM = D + 1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	eb = ea*10 + (hy-48)&255
	ec = bM + 1
	if uint32(ec) < uint32(D+aK) {
		ea = eb
		bM = ec
		goto bH
	}
	bO = eb
	goto a0
a1:
	ej = 1
	ek = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ek == 4 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al == 0 {
		goto bJ
	}
	if 268435455 < uint32(al) {
		goto bK
	}
	bR = 1
	en = 3
	eo = al << (uint(en) % 32)
	ep = al
	bS = al<<(uint(bR)%32) | base.B2i32(uint32(en) < uint32(bR<<(uint(0-base.I32_clz(eo-bR))%32)-eo))
bL:
	eq = bS << 2
	m.StepsLeft = b - 1
	er = Fn1061(m, eq)
	a = m.M
	b = m.StepsLeft
	if er != 0 {
		ez = ep
		bZ = ek
		b0 = er
		goto I
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT&1 != 0 {
		goto bM
	}
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+73)) = uint8(hD)
	am = 0
j:
	if am == 0 {
		aq = bL
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eG = hN
	goto a2
t:
	am = b3
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eE
	b3 = 1
	goto t
I:
	if ez == 0 {
		goto bN
	}
	b1 = b0
	b2 = bZ
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = hL
	eA = 4
	eB = b2 + eA
	eC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(eB) < uint32(eC+hM<<2) {
		b1 = b1 + eA
		b2 = eB
		goto bO
	}
	eD = eC
bP:
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = b0
	eF = bS
	goto J
bM:
	aN = 0
	ex = bT & -2
	hI = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	m.StepsLeft = b - 1
	ey = Fn5610(m, hI, aN, eq, aN, ex)
	a = m.M
	b = m.StepsLeft
	if ey == aN {
		b3 = aN
		goto t
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ez = hJ
	bZ = hK
	b0 = ey
	goto I
K:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eu != 0 {
		goto bQ
	}
bR:
	eE = bW
	eF = ej
	goto J
bS:
	aM = 0
	es = bQ & -2
	hF = *(*int32)(unsafe.Add(a, uint32(es)+112))
	m.StepsLeft = b - 1
	et = Fn5610(m, hF, aM, 4, aM, es)
	a = m.M
	b = m.StepsLeft
	if et == aM {
		b3 = aM
		goto t
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bV = hG
	bW = et
	goto K
bI:
	el = 4
	m.StepsLeft = b - 1
	em = Fn1061(m, el)
	a = m.M
	b = m.StepsLeft
	if em != 0 {
		bV = el
		bW = em
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bQ&1 != 0 {
		goto bS
	}
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+73)) = uint8(hC)
	am = 0
	goto j
bK:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU&1 != 0 {
		goto bT
	}
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+74)) = uint8(hE)
	am = 0
	goto j
bJ:
	ep = 0
	bS = ej
	goto bL
bT:
	m.StepsLeft = b - 1
	Fn6732(m, bU&-2)
	a = m.M
	b = m.StepsLeft
	am = 0
	goto j
bQ:
	bX = bW
	bY = bV
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = hH
	ev = 4
	ew = bY + ev
	if uint32(ew) < uint32(bV+eu<<2) {
		bX = bX + ev
		bY = ew
		goto bU
	}
	goto bR
bN:
	eD = bZ
	goto bP
a5:
	if uint32(aP) < uint32(aj) {
		aH = an
		aI = aO
		d6 = aP
		goto aR
	}
	goto bG
a6:
	eZ = 1
	e0 = ao
	e1 = eJ
	goto ba
D:
	cU = *(*int64)(unsafe.Add(a, uint32(d)+296))
	gB = cU & -4294967296
	if gB != -489626271744 {
		goto bV
	}
	ap = base.I32_wrap_i64(cU)
bW:
	aQ = 0
	if ap == aQ {
		E = aQ
		goto d
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if it&16 == 0 {
		goto bX
	}
	eW = ap
bY:
	gC = base.I64_extend_i32_u(eW) | -489626271744
	eX = *(*int32)(unsafe.Add(a, uint32(d)+152))
	iu = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if eX != iu {
		b7 = eX
		cW = gC
		goto L
	}
	m.StepsLeft = b - 1
	iv = Fn2324(m, P, 1)
	a = m.M
	b = m.StepsLeft
	if iv == 0 {
		E = aQ
		goto d
	}
	gD = gC
bZ:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+152))
	b7 = iw
	cW = gD
L:
	ix = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int64)(unsafe.Add(a, uint32(ix+b7<<3))) = cW
	b8 = 1
	iy = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = iy + b8
	eY = eO + b8
	iz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(eY) < uint32(iz) {
		eO = eY
		b6 = b6 + 4
		goto a7
	}
	E = b8
	goto d
b0:
	m.StepsLeft = b - 1
	h1 = m.T0[eR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eK, eM, eL, b5)
	a = m.M
	b = m.StepsLeft
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+320))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+324))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	if h1 != 0 {
		goto D
	}
	E = 0
	goto d
a8:
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	if eR != 0 {
		goto b0
	}
	goto a9
b1:
	h6 = m.G0
	g = h6 - 16
	m.G0 = g
	cV = *(*int64)(unsafe.Add(a, uint32(b5)))
	if cV&-4294967296 == -498216206336 {
		goto b2
	}
	w = cV
b3:
	L = w & -4294967296
	if L != -541165879296 {
		goto b4
	}
	m.StepsLeft = b - 1
	ib = Fn1778(m, l0, base.I32_wrap_i64(w), 0)
	a = m.M
	b = m.StepsLeft
	r = ib
b:
	m.G0 = g + 16
	ap = r
	goto bW
bV:
	if gB != -523986010112 {
		goto b1
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+152))
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if eS != h4 {
		b7 = eS
		cW = cU
		goto L
	}
	m.StepsLeft = b - 1
	h5 = Fn2324(m, P, 1)
	a = m.M
	b = m.StepsLeft
	if h5 != 0 {
		kA = *(*int64)(unsafe.Add(a, uint32(d)+296))
		gD = kA
		goto bZ
	}
	E = 0
	goto d
b5:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[14])))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+1300))
	r = is
	goto b
b6:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	ip = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	r = 0
	goto b
b2:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h7
	m.StepsLeft = b - 1
	h8 = Fn6869(m, l0, 3, g+8)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto b6
	}
	kB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ia = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	w = kB
	goto b3
b7:
	if uint64(w) <= 18446743528248705023 {
		goto b8
	}
	if L <= -493921239041 {
		goto b9
	}
	if L != -493921239040 {
		goto ca
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(w)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ih
	m.StepsLeft = b - 1
	ii = Fn5390(m, l0, g+8, 10)
	a = m.M
	b = m.StepsLeft
	ij = *(*int32)(unsafe.Add(a, uint32(g)))
	ik = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ij))) = ik
	r = ii
	goto b
b4:
	if L != -489626271744 {
		goto b7
	}
	r = base.I32_wrap_i64(w)
	goto b
b8:
	m.StepsLeft = b - 1
	ic = Fn1790(m, l0, base.F64_reinterpret_i64(w), 10)
	a = m.M
	b = m.StepsLeft
	r = ic
	goto b
M:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[14])))
	in = *(*int32)(unsafe.Add(a, uint32(im)+2112))
	r = in
	goto b
b9:
	if L == -532575944704 {
		goto b5
	}
	if L != -515396075520 {
		goto M
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14])))
	if base.I32_wrap_i64(w) != 0 {
		goto cb
	}
	eT = 544
cc:
	ig = *(*int32)(unsafe.Add(a, uint32(ie+eT)))
	r = ig
	goto b
cb:
	eT = 1876
	goto cc
ca:
	if L != -485331304448 {
		goto M
	}
	eU = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, eU)
	a = m.M
	b = m.StepsLeft
	r = eU
	goto b
bX:
	m.StepsLeft = b - 1
	eV = Fn5955(m, ap, l0)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		E = aQ
		goto d
	}
	eW = eV
	goto bY
bb:
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
	goto bc
z:
	if l0 != 0 {
		goto cd
	}
ce:
	I = 0
	o = c
	J = Q
	K = R
	Y = S
	goto f
ao:
	ar = b9
	goto ap
aq:
	F = T + 8
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	ca = aR + F
	t = aR
	cb = F + y
	e5 = T
	cc = 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	iK = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	iL = Fn2326(m, iJ, iK, x, ar, ac, P, e5, F, cb, ca, c, c+288, c+320)
	a = m.M
	b = m.StepsLeft
	if iL == cd {
		goto cg
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if uint32(aS) < uint32(ce) {
		goto ch
	}
	e7 = aS - ce
	e8 = t - e7
	if uint32(e8) <= uint32(t) {
		goto ci
	}
	e9 = 0
cj:
	fa = e9
	fb = base.B2i32(uint32(e7) <= uint32(t))
ck:
	cg = fa
	fc = aS
	ch = fb & cc
cl:
	fd = cb + fc
	if uint32(fd) < uint32(ca) {
		goto cm
	}
cn:
	G = cg
	fo = ch
	goto ay
cg:
	cg = t
	fc = 1
	ch = cc
	goto cl
ch:
	cf = t + (ce - aS)
	iM = base.B2i32(uint32(t) <= uint32(cf))
	if uint32(t) <= uint32(cf) {
		goto co
	}
	e6 = 0
cp:
	fa = e6
	fb = iM
	goto ck
co:
	e6 = cf
	goto cp
ci:
	e9 = e8
	goto cj
cq:
	iO = *(*int32)(unsafe.Add(a, uint32(j)))
	t = cg
	cb = aT
	e5 = iO
	cc = ch
	goto cf
cm:
	aT = fd
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if iN == 36 {
		goto cq
	}
	fe = aT + 1
	if fe != ca {
		aT = fe
		goto cr
	}
	goto cn
cs:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	u = cn
	aU = aW
	ff = iU
	ck = co
	goto at
au:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if uint32(aV) < uint32(cl) {
		goto ct
	}
	fi = aV - cl
	fj = u - fi
	if uint32(fj) <= uint32(u) {
		goto cu
	}
	fk = 0
cv:
	fl = fk
	fm = base.B2i32(uint32(fi) <= uint32(u))
cw:
	cn = fl
	co = fm & ck
	cp = aU + aV<<1
	goto av
ct:
	cm = u + (cl - aV)
	iS = base.B2i32(uint32(u) <= uint32(cm))
	if uint32(u) <= uint32(cm) {
		goto cx
	}
	fh = 0
cy:
	fl = fh
	fm = iS
	goto cw
cx:
	fh = cm
	goto cy
cu:
	fk = fj
	goto cv
aw:
	aW = cp
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if iT == 36 {
		goto cs
	}
	fn = aW + 2
	if uint32(fn) < uint32(cj) {
		aW = fn
		goto cz
	}
	goto ax
e:
	m.StepsLeft = b - 1
	i6 = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		goto cA
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	cu = i7
	goto A
az:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	cr = i2
	fq = fp << 3
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int64)(unsafe.Add(a, uint32(cr)))
	if gE&-4294967296 != -523986010112 {
		goto cC
	}
cD:
	fr = 8
	fs = fq - fr
	if fs != 0 {
		cr = cr + fr
		fq = fs
		goto cB
	}
	goto aA
cC:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gE))+1)))
	if i3&4 == 0 {
		goto e
	}
	goto cD
aB:
	cu = 8
	goto A
aD:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gF))+1)))
	if i5&4 == 0 {
		goto e
	}
	goto aE
cA:
	p = 0
	goto c
cE:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(jb) < uint32(G) {
		goto cF
	}
cG:
	fx = c + 4
	if uint32(cw) < uint32(G) {
		goto cH
	}
	as = cw
cI:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if jc == 1 {
		goto cJ
	}
	if uint32(as) <= uint32(fy) {
		goto k
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	jg = Fn1106(m, fx, as-jf)
	a = m.M
	b = m.StepsLeft
	if jg != 0 {
		goto k
	}
	p = cv
	goto c
aF:
	cw = G + cu
	i8 = base.B2i32(uint32(cw) < uint32(G))
	if i8 == 0 {
		goto cE
	}
	goto aG
aH:
	i9 = *(*int32)(unsafe.Add(a, uint32(U)+160))
	fw = 1
	*(*int32)(unsafe.Add(a, uint32(U)+160)) = i9 + fw
	m.StepsLeft = b - 1
	Fn1069(m, U, 129, 0)
	a = m.M
	b = m.StepsLeft
	ja = *(*int32)(unsafe.Add(a, uint32(U)+160))
	*(*int32)(unsafe.Add(a, uint32(U)+160)) = ja - fw
	goto aI
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = G
	goto cG
cH:
	as = 0
	goto cI
k:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	jh = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fz&64 != 0 {
		goto cK
	}
	k = jh
cL:
	fA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if fz&1024 != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	fX = 1
	cJ = k + fA<<(uint(fX)%32)
	cK = k
	X = k + y<<(uint(fX)%32)
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = X - cK
	if cL != 0 {
		goto cO
	}
cP:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jN + cL>>1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(c)+284))
	jP = *(*int32)(unsafe.Add(a, uint32(N)))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	jR = Fn2327(m, jO, jP, x, ar, ac, P, jQ, k, X, cJ, c+320, c+308, c+288)
	a = m.M
	b = m.StepsLeft
	if jR != 0 {
		goto cQ
	}
	cQ = X + 2
	a5 = X
cR:
	if uint32(cQ) < uint32(cJ) {
		goto cS
	}
cT:
	j3 = *(*int32)(unsafe.Add(a, uint32(j)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	ga = 1
	gb = j4 - (a5-k)>>(uint(ga)%32)
	gc = gb << (uint(ga) % 32)
	if gc != 0 {
		goto cU
	}
cV:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gd = j7 + gb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gd
	a7 = gd
N:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if ge == a7 {
		goto cW
	}
	if 1073741823 <= uint32(a7-ge) {
		goto cX
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ke == 1 {
		goto cY
	}
	m.StepsLeft = b - 1
	kg = Fn5138(m, c, gh, 0)
	a = m.M
	b = m.StepsLeft
	a8 = kg
O:
	if a8 == 0 {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(a8) | -489626271744
	p = 1
	goto c
cJ:
	if uint32(as) <= uint32(fy) {
		goto k
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	je = Fn1105(m, fx, as-jd)
	a = m.M
	b = m.StepsLeft
	if je != 0 {
		goto k
	}
	p = cv
	goto c
cK:
	k = aX + 8
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	cx = fA + k
	V = k
	H = k + y
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = H - V
	ji = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ji == 1 {
		goto c1
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fB = cy + v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fB
	if uint32(fB) < uint32(cy) {
		goto g
	}
	if V != 0 {
		goto c2
	}
	aY = 1
c3:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fC != 0 {
		goto c4
	}
	fD = 2
c5:
	fE = cy<<1 + fD
	if uint32(v) <= 15 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn316(m, aY, v, fE, v)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(c)+284))
	jo = *(*int32)(unsafe.Add(a, uint32(N)))
	jp = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	jq = Fn2326(m, jn, jo, x, ar, ac, P, jp, k, H, cx, c+320, c+308, c+288)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		goto c7
	}
	cF = H + 1
	W = H
c8:
	if uint32(cF) < uint32(cx) {
		goto c9
	}
da:
	jC = *(*int32)(unsafe.Add(a, uint32(j)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	s = jD + (k - W)
	jE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if jE == 1 {
		goto db
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fS = cG + s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fS
	if uint32(fS) < uint32(cG) {
		goto g
	}
	if W != 0 {
		goto dc
	}
	a2 = 1
dd:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fT != 0 {
		goto de
	}
	fU = 2
df:
	fV = cG<<1 + fU
	if uint32(s) <= 15 {
		goto dg
	}
	m.StepsLeft = b - 1
	Fn316(m, a2, s, fV, s)
	a = m.M
	b = m.StepsLeft
P:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = jK
	goto N
c1:
	if v != 0 {
		goto dh
	}
di:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jl + v
	goto u
dh:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, jj+jk, V, v)
	goto di
c2:
	aY = V
	goto c3
c4:
	fD = fC
	goto c5
c6:
	if V == H {
		goto u
	}
	cz = aY
	cA = fE
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	*(*uint16)(unsafe.Add(a, uint32(cA))) = uint16(jm)
	fF = cz + 1
	if uint32(fF) < uint32(aY+v) {
		cz = fF
		cA = cA + 2
		goto dj
	}
	goto u
c7:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+320))
	jr = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if fG&64 != 0 {
		goto dk
	}
	aZ = jr
dl:
	l = *(*int32)(unsafe.Add(a, uint32(c)+328))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if fG&1024 != 0 {
		goto dm
	}
	fO = l << 1
	if fO != 0 {
		goto dn
	}
do:
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jz + l
l:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+308))
	fQ = H + jA
	cF = fQ
	W = fQ
	goto c8
dk:
	aZ = cB + 8
	goto dl
dm:
	fI = aZ + fH
	js = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if js == 1 {
		goto dp
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fJ = cC + l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	if uint32(fJ) < uint32(cC) {
		goto g
	}
	if aZ != 0 {
		goto dq
	}
	a0 = 1
dr:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fK != 0 {
		goto ds
	}
	fL = 2
dt:
	fM = cC<<1 + fL
	if uint32(l) <= 15 {
		goto du
	}
	m.StepsLeft = b - 1
	Fn316(m, a0, l, fM, l)
	a = m.M
	b = m.StepsLeft
	goto l
dp:
	if l != 0 {
		goto dv
	}
dw:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jv + l
	goto l
dv:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, jt+ju, fI, l)
	goto dw
dq:
	a0 = fI
	goto dr
ds:
	fL = fK
	goto dt
du:
	if l == 0 {
		goto l
	}
	cD = a0
	cE = fM
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(jw)
	fN = cD + 1
	if uint32(fN) < uint32(l+a0) {
		cD = fN
		cE = cE + 2
		goto dx
	}
	goto l
dn:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fP = 1
	base.MemoryCopy(m, jx+jy<<(uint(fP)%32), aZ+fH<<(uint(fP)%32), fO)
	goto do
dy:
	V = W
	H = a1
	goto c0
c9:
	a1 = cF
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if jB == 36 {
		goto dy
	}
	fR = a1 + 1
	if fR != cx {
		a1 = fR
		goto dz
	}
	goto da
db:
	if s != 0 {
		goto dA
	}
dB:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jH + s
	jI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = jI
	goto N
dA:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, jF+jG, W, s)
	goto dB
dc:
	a2 = W
	goto dd
de:
	fU = fT
	goto df
dg:
	if s == 0 {
		goto P
	}
	cH = a2
	cI = fV
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	*(*uint16)(unsafe.Add(a, uint32(cI))) = uint16(jJ)
	fW = cH + 1
	if uint32(fW) < uint32(s+a2) {
		cH = fW
		cI = cI + 2
		goto dC
	}
	goto P
cO:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, jL+jM<<1, cK, cL)
	goto cP
cQ:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+320))
	jS = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if fY&64 != 0 {
		goto dD
	}
	a3 = jS
dE:
	n = *(*int32)(unsafe.Add(a, uint32(c)+328))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if fY&1024 != 0 {
		goto dF
	}
	f6 = n << 1
	if f6 != 0 {
		goto dG
	}
dH:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j0 + n
m:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+308))
	f8 = X + j1<<1
	cQ = f8
	a5 = f8
	goto cR
dD:
	a3 = cM + 8
	goto dE
dF:
	f0 = a3 + fZ
	jT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if jT == 1 {
		goto dI
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f1 = cN + n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f1
	if uint32(f1) < uint32(cN) {
		goto g
	}
	if a3 != 0 {
		goto dJ
	}
	a4 = 1
dK:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f2 != 0 {
		goto dL
	}
	f3 = 2
dM:
	f4 = cN<<1 + f3
	if uint32(n) <= 15 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn316(m, a4, n, f4, n)
	a = m.M
	b = m.StepsLeft
	goto m
dI:
	if n != 0 {
		goto dO
	}
dP:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jW + n
	goto m
dO:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, jU+jV, f0, n)
	goto dP
dJ:
	a4 = f0
	goto dK
dL:
	f3 = f2
	goto dM
dN:
	if n == 0 {
		goto m
	}
	cO = f4
	cP = a4
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(jX)
	f5 = cP + 1
	if uint32(f5) < uint32(n+a4) {
		cO = cO + 2
		cP = f5
		goto dQ
	}
	goto m
dG:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = 1
	base.MemoryCopy(m, jY+jZ<<(uint(f7)%32), a3+fZ<<(uint(f7)%32), f6)
	goto dH
dR:
	cK = a5
	X = a6
	goto cN
cS:
	a6 = cQ
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if j2 == 36 {
		goto dR
	}
	f9 = a6 + 2
	if uint32(f9) < uint32(cJ) {
		a6 = f9
		goto dS
	}
	goto cT
cU:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, j5+j6<<1, a5, gc)
	goto cV
cW:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[14])))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+448))
	a8 = kb
	goto O
cX:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	kc = *(*int32)(unsafe.Add(a, uint32(at)+160))
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(at)+160)) = kc + gf
	gg = 0
	m.StepsLeft = b - 1
	Fn11038(m, at, 129, gg, gf)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint32(at)+160))
	*(*int32)(unsafe.Add(a, uint32(at)+160)) = kd - 1
	p = gg
	goto c
cY:
	m.StepsLeft = b - 1
	kf = Fn5137(m, c, gh, 0)
	a = m.M
	b = m.StepsLeft
	a8 = kf
	goto O
cZ:
	p = 0
	goto c
Q:
	m.StepsLeft = b - 1
	Fn1062(m, gk)
	a = m.M
	b = m.StepsLeft
	I = p
	o = c
	J = Q
	K = R
	Y = S
	goto f
aK:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gj == cq {
		I = p
		o = c
		J = Q
		K = R
		Y = S
		goto f
	}
	gk = gj
	goto Q
aJ:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gi != cq {
		gk = gi
		goto Q
	}
	I = p
	o = c
	J = Q
	K = R
	Y = S
	goto f
cd:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ki + gl
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = kj - gl
	goto ce
aL:
	m.StepsLeft = b - 1
	Fn1062(m, gn)
	a = m.M
	b = m.StepsLeft
	goto aM
}
func Fn6444(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, e, g, h, i, c, j, k, l int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(d)+112))
	e = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[14])))
	g = *(*int32)(unsafe.Add(b, uint32(e)+436))
	if g == l1 {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		i = *(*int32)(unsafe.Add(b, uint32(h)))
		m.StepsLeft = a - 1
		m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0+20, 8443122, 4)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	c = l0 + 20
	j = *(*int32)(unsafe.Add(b, uint32(e)+420))
	if j == l1 {
		k = *(*int32)(unsafe.Add(b, uint32(c)))
		l = *(*int32)(unsafe.Add(b, uint32(k)))
		m.StepsLeft = a - 1
		m.T0[l].(func(*base.Module, int32, int32, int32))(m, c, 8424393, 10)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn5448(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, jv, c, jw, bL, jx, eT, eU, eV, eW, eX, eY, eZ, e0, bM, e1 int32
	var jy, e2, jz, e3, bN, bO, bP, e4, bQ, e5, bR, a6, bS, e6, e7, e8 int32
	var h, t, aG, e9, bT, a7, K, jA, fa, bU, g, y, fb, fc, fd, fe int32
	var Y, z, A, bV, jB, ff, bW, bX, fg, jC, jD, fh, fi, jE, fj, bY int32
	var bZ, b0, fk, fl, fm, b1, fn, b2, B, b3, jF, fo, b4, b5, b6, fp int32
	var fq, fr, b7, fs, b8, jG, ft, b9, ca, fu, jH, jI, fv, fw, C, cb int32
	var jJ, fx, cc, cd, ce, fy, fz, fA, cf, fB, cg, jK, fC, ch, ci, fD int32
	var jL, jM, fE, fF, cj, D, ck, jN, fG, cl, cm, cn, fH, fI, fJ, co int32
	var fK, cp, jO, fL, cq, cr, fM, jP, jQ, fN, fO, Z, v, a8, fP, jR int32
	var cs, jS, aH, fQ, a9, ba, fR, fS, fT, aI, fU, fV, ct, bb, aa, jT int32
	var cu, jU, fW, cv, cw, fX, jV, jW, fY, fZ, jX, f0, cx, cy, cz, f1 int32
	var f2, f3, cA, f4, cB, f5, f6, f7, f8, f9, ga, cC, cD, gb, aJ, gc int32
	var ab, jY, cE, jZ, gd, cF, ge, cG, j0, j1, gf, gg, j2, gh, cH, cI int32
	var cJ, gi, gj, gk, cK, gl, cL, gm, gn, gp, gq, cM, gr, cN, cO, j3 int32
	var aK, ac, n, cP, j4, j5, j6, j7, gs, j8, j9, ka, kb, kc, gt, kd int32
	var gu, gv, gw, ke, kf, gx, kg, gy, gz, cQ, cR, kh, w, ki, gA, cS int32
	var gB, gC, gD, cT, kj, kk, gE, kl, km, gF, kn, ko, kp, kq, gG, cU int32
	var kr, ks, kt, gH, bc, i, ku, kv, kw, bd, o, gI, j, aL, cV, gJ int32
	var gK, gL, be, gM, gN, cW, ad, kx, cX, ky, gO, cY, gP, cZ, kz, kA int32
	var gQ, gR, kB, gS, c0, c1, c2, gT, gU, gV, c3, gW, c4, c5, gX, aM int32
	var aN, ae, af, aO, aP, kC, c6, E, ag, gY, aQ, aR, L, gZ, g0, ah int32
	var ai, kD, c7, g1, kE, g2, c8, c9, g3, kF, kG, g4, g5, kH, g6, da int32
	var db, dc, g7, g8, g9, dd, ha, de, bf, hb, df, dg, hc, hd, he, bg int32
	var hf, hg, dh, aj, kI, di, kJ, hh, dj, hi, dk, kK, kL, hj, hk, kM int32
	var hl, dl, dm, dn, hm, hn, ho, do, hp, dp, dq, hq, aS, aT, ak, al int32
	var aU, aV, kN, dr, F, am, hr, aW, aX, N, hs, ht, an, ao, kO, ds int32
	var hu, kP, hv, dt, du, hw, kQ, kR, hx, hy, kS, hz, dv, dw, dx, hA int32
	var hB, hC, dy, hD, dz, bh, hE, hF, kT, dA, hG, hH, hI, bi, hJ, hK int32
	var dB, ap, kU, dC, kV, hL, dD, hM, dE, kW, kX, hN, hO, kY, hP, dF int32
	var dG, dH, hQ, hR, hS, dI, hT, dJ, dK, hU, aY, aZ, aq, ar, a0, a1 int32
	var kZ, dL, G, as, hV, a2, a3, O, hW, hX, at, au, k0, dM, hY, k1 int32
	var hZ, dN, dO, h0, k2, k3, h1, h2, k4, h3, dP, dQ, dR, h4, h5, h6 int32
	var dS, h7, dT, bj, bk, dU, k5, bl, h8, dV, k6, k7, k8, k9, la, dW int32
	var lb, dX, lc, h9, bm, ld, p, dY, le, lf, lg, lh, ia, li, lj, lk int32
	var ll, lm, ln, ib, lo, ic, id, ie, lp, lq, ig, lr, ih, ii, dZ, d0 int32
	var ls, x, lt, ij, d1, ik, il, im, d2, lu, lv, in, lw, lx, io, ly int32
	var lz, lA, lB, ip, d3, lC, lD, lE, iq, lF, d4, ir, is, lG, lH, lI int32
	var k, lJ, it, iu, iv, lK, q, P, lL, iw, r, lM, ix, iy, d5, iz int32
	var lN, iA, bn, av, iB, d6, d7, lO, iC, d8, d9, bo, ea, iD, lP, iE int32
	var bp, iF, iG, bq, aw, iH, eb, ec, iI, br, ed, bs, ee, Q, u, iJ int32
	var iK, iL, lQ, lR, iM, iN, iO, lS, d, s, bt, lT, iP, iQ, lU, ef int32
	var iR, bu, iS, a4, R, bv, eg, bw, iT, eh, iU, ei, iV, iW, ej, lV int32
	var iX, iY, iZ, ek, el, i0, em, i1, i2, lW, ax, en, eo, ep, eq, i3 int32
	var i4, er, lX, i5, i6, lY, bx, lZ, es, et, l4, l5, eu, ev, ew, H int32
	var l6, i7, l7, ex, i8, by, i9, a5, ey, bz, ja, ez, jb, eA, jc, jd int32
	var eB, l8, je, jf, jg, jh, eC, eD, ji, eE, jj, l9, eF, ay, eG, eH int32
	var eI, jk, jl, eJ, ma, jm, eK, eL, mb, mc, eM, eN, eO, I, md, jn int32
	var me, bA, jo, mf, l, mg, mh, mi, e, f int32
	var jp, J, bB, mj, mk, ml, mm, mn, mo, mp, mq, jq, mr, ms, mt, az int64
	var aA, mu, mv, S, T, mw, bC, jr, mx, my, mz, aB, aC, mA, mB, U int64
	var V, mC, bD, js, mD, mE, mF, aD, aE, mG, mH, W, X, mI, bE, jt int64
	var mJ, mK, mL, eP, eQ, mM, mN, bF, bG, mO, bH, ju, mP, mQ, mR, eR int64
	var eS, mS, mT, bI, bJ, mU, bK, mV, mW, mX, mY int64
	_, _ = kr, lC
	aF = 0
	jv = m.G0
	c = jv - 32
	m.G0 = c
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[15])))
	switch l2 - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	default:
	}
	if 1073741823 <= uint32(l2) {
		goto aA
	}
	if l2 != 0 {
		goto b
	}
	h = 1
	t = aF
G:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)+1888))
	if e9 != 0 {
		Y = e9
		goto r
	}
	bT = 1
	jp = base.I64_extend_i32_u(bT) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(jp)>>32)) != 0 {
		goto aB
	}
	a7 = base.I32_wrap_i64(jp)
aC:
	m.StepsLeft = b - 1
	K = Fn1061(m, a7)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto H
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(K-4))))
	fa = 0
	if base.B2i32(jA&3 == fa)|base.B2i32(a7 == fa) != 0 {
		goto H
	}
	base.MemoryFill(m, K, int32(0), a7)
H:
	if K != 0 {
		goto aD
	}
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+1888)) = fe
	Z = fe
	v = bT
h:
	a8 = t * -1640531527
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[26])))
	cs = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if jS == 0 {
		goto aE
	}
	aH = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	fQ = -2
	a9 = a8 & fQ
	if uint32(a8) <= 1 {
		goto aF
	}
	ba = a9
aG:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fS = int32(uint32(ba) >> (uint(fR) % 32))
	fT = fS << 2
	aI = *(*int32)(unsafe.Add(a, uint32(aH+fT)))
	if aI == 0 {
		bd = a9
		goto i
	}
	fU = 32 - fR
	if aH != 0 {
		goto aH
	}
	fV = 0
aI:
	ct = aH + fV<<2
	if aI&-2 != ba {
		goto s
	}
	bb = fT + ct
	aa = *(*int32)(unsafe.Add(a, uint32(bb)))
	jT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if jT != l2 {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cu&1024 == 0 {
		goto aJ
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cu&64 != 0 {
		goto aK
	}
	f0 = jX
aL:
	cx = 0
	if l2 == cx {
		cB = cx
		goto I
	}
	cy = f0
	cz = l1
	f1 = l2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if f2 == f3 {
		goto aN
	}
	cB = f2 - f3
I:
	if cB == 0 {
		aK = aI
		ac = bb
		goto j
	}
s:
	f5 = -1
	f6 = int32(int64(f5<<(uint(fU)%32)) ^ int64(f5))
	f7 = f6 & (fS + 1)
	f8 = f7 << 2
	f9 = aH + f8
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ga == 0 {
		bd = a9
		goto i
	}
	cC = f9
	cD = ga
	gb = f7
	aJ = f8 + ct
	gc = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cD&-2 != ba {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if jY != l2 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cE&1024 == 0 {
		goto aP
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cE&64 != 0 {
		goto aQ
	}
	gh = j2
aR:
	cH = 0
	if l2 == cH {
		cL = cH
		goto J
	}
	cI = gh
	cJ = l1
	gi = l2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if gj == gk {
		goto aT
	}
	cL = gj - gk
J:
	if cL == 0 {
		cN = cC
		cO = aJ
		goto K
	}
t:
	gm = gc + 1
	gn = (gm + gb) & f6
	gp = gn << 2
	gq = ct + gp
	cM = gp + aH
	gr = *(*int32)(unsafe.Add(a, uint32(cM)))
	if gr != 0 {
		cC = cM
		cD = gr
		gb = gn
		aJ = gq
		gc = gm
		goto aO
	}
	cN = cM
	cO = gq
K:
	j3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = j3
	ac = cO
j:
	if uint32(aK) < 2 {
		bd = a9
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	if n == 0 {
		goto e
	}
	cP = n & -1048576
	j4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if j4 != 0 {
		goto e
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cP)+32))
	j6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j5)+8))))
	if j6 != 0 {
		goto aU
	}
	gt = cP - -64
	kd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gt+int32(uint32(n)>>6)&16380-256)))))
	gu = int32(uint32(n) >> 3)
	if int32(uint32(kd)>>(uint(gu)%32))&1 != 0 {
		goto e
	}
	gv = 1
	gw = gu&131071 + gv
	ke = 0
	kf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gt+int32(uint32(gw)>>3)&32764-256)))))
	if int32(uint32(kf)>>(uint(gw)%32))&gv == ke {
		goto e
	}
	gx = 7
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(kg<<2)+uint32(_consts[27])))
	if uint32(gx) <= uint32(gy) {
		goto aV
	}
	gz = gy
aW:
	cQ = n | gz
	cR = 0
	kh = m.G0
	w = kh - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cR)
	ki = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ki+172)))
	if gA != 0 {
		goto aX
	}
	gD = cR
aY:
	cT = cQ & -1048576
	kj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if kj == 0 {
		goto aZ
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cQ&-8-8)))
	gE = kk & -4
a0:
	kl = *(*int32)(unsafe.Add(a, uint32(gE)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+12))
	if km != 1 {
		goto a1
	}
	gG = gD
a2:
	if gG == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cU == 0 {
		goto L
	}
	kr = 8
	ks = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cU)+8))))
	kt = ks - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cU)+8)), uint32(kt))
L:
	m.G0 = w + 16
e:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if v != 0 {
		e = c
		f = bc
		goto a
	}
	mn = int64(*(*uint32)(unsafe.Add(a, uint32(bc)+4)))
	i = Z + t&2047<<6
	ku = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ku
	mo = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(i)+16))
	mq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = mq
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = mp
	kv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	kw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = kw
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = kv
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(t) | mn<<32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bc
	e = c
	f = bc
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
b:
	e3 = 0
	bN = e3
	bO = l1
	bP = e3
	e4 = l2
	bQ = aF
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bN&1 == 0 {
		goto a4
	}
	bR = bP
	a6 = (bP&65535 | e5<<16 ^ base.I32_rotl(bQ, int32(5))) * -1640531527
a5:
	bS = 1
	e6 = e4 - bS
	if e6 != 0 {
		bN = bN ^ bS
		bO = bO + bS
		bP = bR
		e4 = e6
		bQ = a6
		goto a3
	}
	if l2&1 == 0 {
		h = aF
		t = a6
		goto G
	}
	e7 = 5
	e8 = -1640531527
	h = aF
	t = base.I32_rotl((bR&65535^base.I32_rotl(a6, e7))*e8, e7) * e8
	goto G
u:
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if e1 == 0 {
		goto b
	}
	e = c
	f = e1
	goto a
az:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((eX-49)&255) {
		goto b
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((eY-48)&255) {
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 9 < uint32((eZ-48)&255) {
		goto b
	}
	e0 = eX*100 + eY*10 + eZ - 5328
	if 255 < uint32(e0) {
		goto b
	}
	bM = bL + e0<<2 + 17408
	goto u
ay:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if eT < 0 {
		goto b
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[28]))))
	if eU == 255 {
		goto b
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if eV < 0 {
		goto b
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[28]))))
	if eW == 255 {
		goto b
	}
	bM = bL + eU<<8 + eW<<2
	goto u
ax:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bM = bL + jx<<2 + 16384
	goto u
aA:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jy + e2
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, e2)
	a = m.M
	b = m.StepsLeft
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jz - 1
	e = c
	f = aF
	goto a
a4:
	bR = e5
	a6 = bQ
	goto a5
r:
	bB = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(l2)<<32
	z = Y + t&2047<<6
	mj = *(*int64)(unsafe.Add(a, uint32(z)))
	if bB != mj {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if bV&1024 == 0 {
		goto a6
	}
	jE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bV&64 != 0 {
		goto a7
	}
	fj = jE
a8:
	bY = 0
	if l2 == bY {
		b2 = bY
		goto N
	}
	bZ = fj
	b0 = l1
	fk = l2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if fl == fm {
		goto ba
	}
	b2 = fl - fm
N:
	if b2 == 0 {
		e = c
		f = A
		goto a
	}
M:
	mk = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if mk != bB {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b3&1024 != 0 {
		goto bb
	}
	if h != 0 {
		e = c
		f = B
		goto a
	}
	jG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b3&64 != 0 {
		goto bc
	}
	ft = jG
bd:
	b9 = ft
	ca = l1
	fu = l2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if jH != jI {
		goto v
	}
	fv = 1
	fw = fu - fv
	if fw != 0 {
		b9 = b9 + 2
		ca = ca + fv
		fu = fw
		goto be
	}
	e = c
	f = B
	goto a
aB:
	a7 = -1
	goto aC
aD:
	bU = -131072
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bU + K
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = y
	J = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = J
	fb = bU + 128
	if fb != 0 {
		bU = fb
		goto bf
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aG)+1888))
	*(*int32)(unsafe.Add(a, uint32(aG)+1888)) = K
	if fc == 0 {
		Y = K
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+1888))
	if fd != 0 {
		Y = fd
		goto r
	}
	Z = 0
	v = bT
	goto h
a6:
	if h != 0 {
		e = c
		f = A
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bV&64 != 0 {
		goto bg
	}
	ff = jB
bh:
	bW = ff
	bX = l1
	fg = l2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if jC != jD {
		goto M
	}
	fh = 1
	fi = fg - fh
	if fi != 0 {
		bW = bW + 2
		bX = bX + fh
		fg = fi
		goto bi
	}
	e = c
	f = A
	goto a
bg:
	ff = A + 8
	goto bh
a7:
	fj = A + 8
	goto a8
ba:
	b1 = 1
	fn = fk - b1
	if fn != 0 {
		bZ = bZ + b1
		b0 = b0 + b1
		fk = fn
		goto a9
	}
	b2 = bY
	goto N
v:
	ml = *(*int64)(unsafe.Add(a, uint32(z)+32))
	if ml != bB {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if cb&1024 != 0 {
		goto bj
	}
	if h != 0 {
		e = c
		f = C
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cb&64 != 0 {
		goto bk
	}
	fC = jK
bl:
	ch = fC
	ci = l1
	fD = l2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if jL != jM {
		goto w
	}
	fE = 1
	fF = fD - fE
	if fF != 0 {
		ch = ch + 2
		ci = ci + fE
		fD = fF
		goto bm
	}
	e = c
	f = C
	goto a
bb:
	jF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b3&64 != 0 {
		goto bn
	}
	fo = jF
bo:
	b4 = 0
	if l2 == b4 {
		b8 = b4
		goto O
	}
	b5 = fo
	b6 = l1
	fp = l2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if fq == fr {
		goto bq
	}
	b8 = fq - fr
O:
	if b8 != 0 {
		goto v
	}
	e = c
	f = B
	goto a
bn:
	fo = B + 8
	goto bo
bq:
	b7 = 1
	fs = fp - b7
	if fs != 0 {
		b5 = b5 + b7
		b6 = b6 + b7
		fp = fs
		goto bp
	}
	b8 = b4
	goto O
bc:
	ft = B + 8
	goto bd
w:
	cj = 0
	mm = *(*int64)(unsafe.Add(a, uint32(z)+48))
	if mm != bB {
		Z = Y
		v = cj
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(z)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if ck&1024 != 0 {
		goto br
	}
	if h != 0 {
		e = c
		f = D
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ck&64 != 0 {
		goto bs
	}
	fL = jO
bt:
	cq = fL
	cr = l1
	fM = l2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if jP != jQ {
		Z = Y
		v = cj
		goto h
	}
	fN = 1
	fO = fM - fN
	if fO != 0 {
		cq = cq + 2
		cr = cr + fN
		fM = fO
		goto bu
	}
	e = c
	f = D
	goto a
bj:
	jJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cb&64 != 0 {
		goto bv
	}
	fx = jJ
bw:
	cc = 0
	if l2 == cc {
		cg = cc
		goto P
	}
	cd = fx
	ce = l1
	fy = l2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fz == fA {
		goto by
	}
	cg = fz - fA
P:
	if cg != 0 {
		goto w
	}
	e = c
	f = C
	goto a
bv:
	fx = C + 8
	goto bw
by:
	cf = 1
	fB = fy - cf
	if fB != 0 {
		cd = cd + cf
		ce = ce + cf
		fy = fB
		goto bx
	}
	cg = cc
	goto P
bk:
	fC = C + 8
	goto bl
br:
	jN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ck&64 != 0 {
		goto bz
	}
	fG = jN
bA:
	cl = 0
	if l2 == cl {
		cp = cl
		goto Q
	}
	cm = fG
	cn = l1
	fH = l2
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fI == fJ {
		goto bC
	}
	cp = fI - fJ
Q:
	if cp != 0 {
		Z = Y
		v = cj
		goto h
	}
	e = c
	f = D
	goto a
bz:
	fG = D + 8
	goto bA
bC:
	co = 1
	fK = fH - co
	if fK != 0 {
		cm = cm + co
		cn = cn + co
		fH = fK
		goto bB
	}
	cp = cl
	goto Q
bs:
	fL = D + 8
	goto bt
i:
	o = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[45])))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gI
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if uint32(a8) <= 1 {
		goto bD
	}
	j = bd
bE:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aL == 0 {
		goto bF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if dg == 0 {
		goto bG
	}
	jr = *(*int64)(unsafe.Add(a, uint32(aL)))
	hc = base.I32_wrap_i64(jr) & 255
	hd = int32(uint32(j) >> (uint(hc) % 32))
	he = 2
	bg = dg + hd<<(uint(he)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg
	hf = 32 - hc
	hg = bg + int32(1)<<(uint(hf)%32)<<(uint(he)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hg
	dh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dh == 0 {
		goto bH
	}
	if dh&-2 != j {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hg)))
	kI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if kI != l2 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if di&1024 == 0 {
		goto bI
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if di&64 != 0 {
		goto bJ
	}
	hl = kM
bK:
	dl = 0
	if l2 == dl {
		dp = dl
		goto R
	}
	dm = hl
	dn = l1
	hm = l2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if hn == ho {
		goto bM
	}
	dp = hn - ho
R:
	if dp != 0 {
		goto k
	}
S:
	my = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bD = my
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	hE = base.I32_wrap_i64(bD)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hE
	hF = base.I32_wrap_i64(int64(uint64(bD) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hF
	if hE == 0 {
		goto U
	}
	kT = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1 < uint32(kT) {
		goto f
	}
U:
	dA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dA == 0 {
		goto f
	}
	js = *(*int64)(unsafe.Add(a, uint32(o)))
	hG = base.I32_wrap_i64(js) & 255
	hH = int32(uint32(j) >> (uint(hG) % 32))
	hI = 2
	bi = dA + hH<<(uint(hI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	hJ = 32 - hG
	hK = bi + int32(1)<<(uint(hJ)%32)<<(uint(hI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hK
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dB == 0 {
		goto bN
	}
	if dB&-2 != j {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(hK)))
	kU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if kU != l2 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dC&1024 == 0 {
		goto bO
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if dC&64 != 0 {
		goto bP
	}
	hP = kY
bQ:
	dF = 0
	if l2 == dF {
		dJ = dF
		goto V
	}
	dG = hP
	dH = l1
	hQ = l2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hR == hS {
		goto bS
	}
	dJ = hR - hS
V:
	if dJ != 0 {
		goto l
	}
W:
	mE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = mE
X:
	bk = base.I32_wrap_i64(bE)
	if bk == 0 {
		goto f
	}
	dU = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	k5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if uint32(k5) < 2 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h8 = 0
	dV = bl & -1048576
	k6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if k6 != 0 {
		dW = h8
		goto Y
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dV)+32))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+12))
	if k8 != 4 {
		dW = h8
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3567(m, bl)
	a = m.M
	b = m.StepsLeft
	k9 = 0
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV+int32(uint32(bl)>>6)&16380-192)))))
	dW = base.B2i32(int32(uint32(la)>>(uint(int32(uint32(bl)>>3))%32))&1 == k9)
Y:
	if dW != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	h9 = dU
	bm = bk
bT:
	ld = *(*int32)(unsafe.Add(a, uint32(h9)))
	if uint32(ld) < 2 {
		goto Z
	}
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	if p == 0 {
		goto m
	}
	dY = p & -1048576
	le = *(*int32)(unsafe.Add(a, uint32(dY)))
	if le != 0 {
		goto m
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dY)+32))
	lg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lf)+8))))
	if lg != 0 {
		goto bU
	}
	ib = dY - -64
	lo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib+int32(uint32(p)>>6)&16380-256)))))
	ic = int32(uint32(p) >> 3)
	if int32(uint32(lo)>>(uint(ic)%32))&1 != 0 {
		goto m
	}
	id = 1
	ie = ic&131071 + id
	lp = 0
	lq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib+int32(uint32(ie)>>3)&32764-256)))))
	if int32(uint32(lq)>>(uint(ie)%32))&id == lp {
		goto m
	}
	ig = 7
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(lr<<2)+uint32(_consts[27])))
	if uint32(ig) <= uint32(ih) {
		goto bV
	}
	ii = ih
bW:
	dZ = p | ii
	d0 = 0
	ls = m.G0
	x = ls - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(d0)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(d0)
	lt = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(lt+172)))
	if ij != 0 {
		goto bX
	}
	im = d0
bY:
	d2 = dZ & -1048576
	lu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if lu == 0 {
		goto bZ
	}
	lv = *(*int32)(unsafe.Add(a, uint32(dZ&-8-8)))
	in = lv & -4
b0:
	lw = *(*int32)(unsafe.Add(a, uint32(in)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	if lx != 1 {
		goto b1
	}
	ip = im
b2:
	if ip == 0 {
		goto aa
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if d3 == 0 {
		goto aa
	}
	lC = 8
	lD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d3)+8))))
	lE = lD - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d3)+8)), uint32(lE))
aa:
	m.G0 = x + 16
m:
	lF = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = c
	s = lF
	bt = v
x:
	if s == 0 {
		goto b3
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if lT&128 != 0 {
		goto y
	}
	iP = -2
	iQ = int32(uint32(s) >> 3)
	lU = *(*int32)(unsafe.Add(a, uint32(s&-4096)+16))
	ef = iQ&511 + lU<<5
	iR = 1
	bu = int32(uint32(ef+iR) >> 15)
	iS = bu * -1640531527
	if uint32(iS) <= uint32(iR) {
		goto b4
	}
	a4 = iS & iP
b5:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bv = R + 1864
	eg = 0
	bw = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	if bw == eg {
		eu = eg
		ev = eg
		goto z
	}
	jt = *(*int64)(unsafe.Add(a, uint32(bv)))
	iT = base.I32_wrap_i64(jt) & 255
	eh = int32(uint32(a4) >> (uint(iT) % 32))
	iU = 2
	ei = bw + eh<<(uint(iU)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ei
	iV = 32 - iT
	iW = bw + int32(1)<<(uint(iV)%32)<<(uint(iU)%32) + eh<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iW
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej == 0 {
		goto b6
	}
	if ej&-2 != a4 {
		goto ab
	}
	lV = *(*int32)(unsafe.Add(a, uint32(iW)))
	if lV != bu {
		goto ab
	}
	mK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bH = mK
ac:
	es = base.I32_wrap_i64(int64(uint64(bH) >> 32))
	et = base.I32_wrap_i64(bH)
	if et == 0 {
		goto b7
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(es)))
	if uint32(l4) < 2 {
		eu = et
		ev = es
		goto z
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ex = l5
ad:
	if ex != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	f = 0
	goto a
aE:
	bd = a8 & -2
	goto i
aF:
	ba = fQ
	goto aG
aH:
	fV = int32(1) << (uint(fU) % 32)
	goto aI
aJ:
	if h != 0 {
		aK = aI
		ac = bb
		goto j
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cu&64 != 0 {
		goto b9
	}
	fW = jU
ca:
	cv = l1
	cw = fW
	fX = l2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if jV != jW {
		goto s
	}
	fY = 1
	fZ = fX - fY
	if fZ != 0 {
		cv = cv + fY
		cw = cw + 2
		fX = fZ
		goto cb
	}
	aK = aI
	ac = bb
	goto j
b9:
	fW = aa + 8
	goto ca
aK:
	f0 = aa + 8
	goto aL
aN:
	cA = 1
	f4 = f1 - cA
	if f4 != 0 {
		cy = cy + cA
		cz = cz + cA
		f1 = f4
		goto aM
	}
	cB = cx
	goto I
aP:
	if h != 0 {
		cN = cC
		cO = aJ
		goto K
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cE&64 != 0 {
		goto cc
	}
	gd = jZ
cd:
	cF = l1
	ge = l2
	cG = gd
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if j0 != j1 {
		goto t
	}
	gf = 1
	gg = ge - gf
	if gg != 0 {
		cF = cF + gf
		ge = gg
		cG = cG + 2
		goto ce
	}
	aK = cD
	ac = aJ
	goto j
cc:
	gd = ab + 8
	goto cd
aQ:
	gh = ab + 8
	goto aR
aT:
	cK = 1
	gl = gi - cK
	if gl != 0 {
		cI = cI + cK
		cJ = cJ + cK
		gi = gl
		goto aS
	}
	cL = cH
	goto J
aU:
	j7 = 0
	gs = n & -1048576
	j8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gs|int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(j8)>>(uint(int32(uint32(n)>>3))%32))&1 == j7 {
		goto cf
	}
cg:
	goto e
cf:
	j9 = *(*int32)(unsafe.Add(a, uint32(gs)+32))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, ka, n, kc)
	a = m.M
	b = m.StepsLeft
	goto cg
aV:
	gz = gx
	goto aW
aX:
	cS = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cS
	if cS != 0 {
		goto ch
	}
ci:
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(gC)
	gD = gC
	goto aY
ch:
	gB = 0
	m.StepsLeft = b - 1
	Fn1154(m, cS, 8495374, gB, w+8, 31, gB)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	gH = 0
	m.StepsLeft = b - 1
	Fn10874(m, gH, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gE = cT + 32
	goto a0
a1:
	gF = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(gF)+3444))
	if kn == 0 {
		goto cj
	}
	ko = *(*int32)(unsafe.Add(a, uint32(gF)+3440))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.StepsLeft = b - 1
	Fn3524(m, kp, cQ)
	a = m.M
	b = m.StepsLeft
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	gG = kq
	goto a2
bD:
	j = -2
	goto bE
y:
	if bt != 0 {
		e = d
		f = s
		goto a
	}
	mV = int64(*(*uint32)(unsafe.Add(a, uint32(s)+4)))
	l = Z + t&2047<<6
	mg = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = mg
	mW = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l)+16))
	mY = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = mY
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = mX
	mh = *(*int32)(unsafe.Add(a, uint32(l)+24))
	mi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = mi
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = mh
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(t) | mV<<32
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	e = d
	f = s
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ev
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eu
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bu
	ew = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	H = Fn1061(m, ew)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto ae
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(H-4))))
	i7 = 0
	if base.B2i32(l6&3 == i7)|base.B2i32(ew == i7) != 0 {
		goto ae
	}
	base.MemoryFill(m, H, int32(0), ew)
ae:
	if H != 0 {
		goto ck
	}
cl:
	ex = 0
	goto ad
cm:
	i6 = 0
	lY = m.G0
	bx = lY - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = i6
	*(*int32)(unsafe.Add(a, uint32(bx))) = i6
	m.StepsLeft = b - 1
	lZ = Fn10873(m, 8584077, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lZ
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lG = *(*int32)(unsafe.Add(a, uint32(is)+944))
	if lG == ir {
		goto cm
	}
	lH = *(*int32)(unsafe.Add(a, uint32(is)+940))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = lI
	m.StepsLeft = b - 1
	k = Fn5983(m, l0, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto cn
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if lJ != 0 {
		goto co
	}
	q = 0
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(P-11) < 4294967286 {
		u = q
		goto c
	}
	lL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(k)))
	if iw&64 != 0 {
		goto cp
	}
	r = lL
cq:
	if iw&1024 != 0 {
		goto cr
	}
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	iE = lP - 48
	if 9 < uint32(iE&65535) {
		u = q
		goto c
	}
	bp = iE & 255
	if bp == 0 {
		goto cs
	}
	if uint32(P) < 2 {
		Q = bp
		goto d
	}
	iF = r + P<<1
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if 9 < uint32((iG-48)&65535) {
		goto ct
	}
	bq = bp
	aw = r + 4
	iH = iG
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = iH & 15
	ec = eb + bq*10
	if uint32(iF) <= uint32(aw) {
		br = ec
		ed = aw
		bs = bq
		ee = eb
		goto af
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32((iI-48)&65535) <= 9 {
		bq = ec
		aw = aw + 2
		iH = iI
		goto cu
	}
	br = ec
	ed = aw
	bs = bq
	ee = eb
af:
	if ed != iF {
		u = q
		goto c
	}
	if uint32(bs) < 429496729 {
		Q = br
		goto d
	}
	if base.B2i32(bs == 429496729)&base.B2i32(uint32(ee) < 5) == 0 {
		u = q
		goto c
	}
	Q = br
d:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q
	u = 1
c:
	if u == 0 {
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(k)))
	iL = iK | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(iL))
	if iK&2048|base.B2i32(65535 < uint32(iJ)) != 0 {
		goto g
	}
	lQ = iJ<<16 | iL | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(lQ))
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d4
	if d4 != 0 {
		goto cv
	}
	iM = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = iM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k != 0 {
		goto cx
	}
cy:
	d = c
	s = 0
	bt = v
	goto x
ag:
	if dX == 0 {
		goto Z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h9 = lc
	bm = dX
	goto bT
bF:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cV != 0 {
		goto cz
	}
	hb = gI
	df = 0
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
	dX = df
	goto ag
cz:
	jq = *(*int64)(unsafe.Add(a, uint32(o)))
	gJ = base.I32_wrap_i64(jq) & 255
	gK = int32(uint32(j) >> (uint(gJ) % 32))
	gL = 2
	be = cV + gK<<(uint(gL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	gM = 32 - gJ
	gN = be + int32(1)<<(uint(gM)%32)<<(uint(gL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gN
	cW = *(*int32)(unsafe.Add(a, uint32(be)))
	if cW == 0 {
		goto cB
	}
	if cW&-2 != j {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(gN)))
	kx = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if kx != l2 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cX&1024 == 0 {
		goto cC
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cX&64 != 0 {
		goto cD
	}
	gS = kB
cE:
	c0 = 0
	if l2 == c0 {
		c4 = c0
		goto ah
	}
	c1 = gS
	c2 = l1
	gT = l2
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gU == gV {
		goto cG
	}
	c4 = gU - gV
ah:
	if c4 != 0 {
		goto n
	}
ai:
	ms = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bC = ms
aj:
	hb = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	df = base.I32_wrap_i64(bC)
	goto cA
cB:
	mr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bC = mr
	goto aj
n:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c5)
	gX = -1
	mt = *(*int64)(unsafe.Add(a, uint32(c)))
	aM = c5
	aN = be
	ae = cW
	af = cV
	aO = c5
	aP = gK
	az = jq
	aA = mt
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO != 0 {
		c6 = c
		E = af
		S = az
		T = aA
		ag = 1
		goto ak
	}
	if ae == 1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ae | 1
	mv = *(*int64)(unsafe.Add(a, uint32(o)))
	kC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c6 = c + 8
	E = kC
	S = mv
	T = aA
	ag = 0
ak:
	gY = 1
	aQ = aM + gY
	aR = (aP + aQ) & int32(int64(gX<<(uint(gM)%32))^int64(gX))
	L = E + aR<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if E != 0 {
		goto cI
	}
	gZ = 0
cJ:
	g0 = L + gZ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g0
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if ah == 0 {
		bf = c6
		goto A
	}
	if ah&-2 != j {
		aM = aQ
		aN = L
		ae = ah
		af = E
		aO = ag
		aP = aR
		az = S
		aA = T
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g0)))
	kD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if kD != l2 {
		aM = aQ
		aN = L
		ae = ah
		af = E
		aO = ag
		aP = aR
		az = S
		aA = T
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c7&1024 == 0 {
		goto cK
	}
	kH = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if c7&64 != 0 {
		goto cL
	}
	g6 = kH
cM:
	da = 0
	if l2 == da {
		de = da
		goto al
	}
	db = g6
	dc = l1
	g7 = l2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if g8 == g9 {
		goto cO
	}
	de = g8 - g9
al:
	if de != 0 {
		aM = aQ
		aN = L
		ae = ah
		af = E
		aO = ag
		aP = aR
		az = S
		aA = T
		goto o
	}
	bf = c + 8
A:
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	mw = *(*int64)(unsafe.Add(a, uint32(bf)))
	bC = mw
	goto aj
cC:
	if h != 0 {
		goto ai
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cX&64 != 0 {
		goto cP
	}
	gO = ky
cQ:
	cY = l1
	gP = l2
	cZ = gO
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if kz != kA {
		goto n
	}
	gQ = 1
	gR = gP - gQ
	if gR != 0 {
		cY = cY + gQ
		gP = gR
		cZ = cZ + 2
		goto cR
	}
	goto ai
cP:
	gO = ad + 8
	goto cQ
cD:
	gS = ad + 8
	goto cE
cG:
	c3 = 1
	gW = gT - c3
	if gW != 0 {
		c1 = c1 + c3
		c2 = c2 + c3
		gT = gW
		goto cF
	}
	c4 = c0
	goto ah
cH:
	mu = *(*int64)(unsafe.Add(a, uint32(c)+8))
	c6 = c
	E = af
	S = az
	T = mu
	ag = 1
	goto ak
cI:
	gZ = gY << (uint(32-base.I32_wrap_i64(S)&255) % 32)
	goto cJ
cK:
	g1 = c + 8
	if h != 0 {
		bf = g1
		goto A
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if c7&64 != 0 {
		goto cS
	}
	g2 = kE
cT:
	c8 = l1
	c9 = g2
	g3 = l2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if kF != kG {
		aM = aQ
		aN = L
		ae = ah
		af = E
		aO = ag
		aP = aR
		az = S
		aA = T
		goto o
	}
	g4 = 1
	g5 = g3 - g4
	if g5 != 0 {
		c8 = c8 + g4
		c9 = c9 + 2
		g3 = g5
		goto cU
	}
	bf = g1
	goto A
cS:
	g2 = ai + 8
	goto cT
cL:
	g6 = ai + 8
	goto cM
cO:
	dd = 1
	ha = g7 - dd
	if ha != 0 {
		db = db + dd
		dc = dc + dd
		g7 = ha
		goto cN
	}
	de = da
	goto al
f:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dX = lb
	goto ag
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	goto U
bH:
	mx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bD = mx
	goto T
k:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dq)
	hq = -1
	mz = *(*int64)(unsafe.Add(a, uint32(c)))
	aS = dq
	aT = bg
	ak = dh
	al = dg
	aU = dq
	aV = hd
	aB = jr
	aC = mz
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS != 0 {
		dr = c
		F = al
		U = aB
		V = aC
		am = 1
		goto am
	}
	if ak == 1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ak | 1
	mB = *(*int64)(unsafe.Add(a, uint32(aL)))
	kN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dr = c + 8
	F = kN
	U = mB
	V = aC
	am = 0
am:
	hr = 1
	aW = aU + hr
	aX = (aW + aV) & int32(int64(hq<<(uint(hf)%32))^int64(hq))
	N = F + aX<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	if F != 0 {
		goto cW
	}
	hs = 0
cX:
	ht = N + hs<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ht
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an == 0 {
		bh = dr
		goto B
	}
	if an&-2 != j {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(ht)))
	kO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if kO != l2 {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ds&1024 == 0 {
		goto cY
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ds&64 != 0 {
		goto cZ
	}
	hz = kS
c0:
	dv = 0
	if l2 == dv {
		dz = dv
		goto an
	}
	dw = hz
	dx = l1
	hA = l2
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if hB == hC {
		goto c2
	}
	dz = hB - hC
an:
	if dz != 0 {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto p
	}
	bh = c + 8
B:
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	mC = *(*int64)(unsafe.Add(a, uint32(bh)))
	bD = mC
	goto T
bI:
	if h != 0 {
		goto S
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if di&64 != 0 {
		goto c3
	}
	hh = kJ
c4:
	dj = l1
	hi = l2
	dk = hh
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if kK != kL {
		goto k
	}
	hj = 1
	hk = hi - hj
	if hk != 0 {
		dj = dj + hj
		hi = hk
		dk = dk + 2
		goto c5
	}
	goto S
c3:
	hh = aj + 8
	goto c4
bJ:
	hl = aj + 8
	goto bK
bM:
	do = 1
	hp = hm - do
	if hp != 0 {
		dm = dm + do
		dn = dn + do
		hm = hp
		goto bL
	}
	dp = dl
	goto R
cV:
	mA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dr = c
	F = al
	U = aB
	V = mA
	am = 1
	goto am
cW:
	hs = hr << (uint(32-base.I32_wrap_i64(U)&255) % 32)
	goto cX
cY:
	hu = c + 8
	if h != 0 {
		bh = hu
		goto B
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ds&64 != 0 {
		goto c6
	}
	hv = kP
c7:
	dt = l1
	du = hv
	hw = l2
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if kQ != kR {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto p
	}
	hx = 1
	hy = hw - hx
	if hy != 0 {
		dt = dt + hx
		du = du + 2
		hw = hy
		goto c8
	}
	bh = hu
	goto B
c6:
	hv = ao + 8
	goto c7
cZ:
	hz = ao + 8
	goto c0
c2:
	dy = 1
	hD = hA - dy
	if hD != 0 {
		dw = dw + dy
		dx = dx + dy
		hA = hD
		goto c1
	}
	dz = dv
	goto an
bN:
	mD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = mD
	goto X
l:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dK)
	hU = -1
	mF = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = dK
	aZ = bi
	aq = dB
	ar = dA
	a0 = dK
	a1 = hH
	aD = js
	aE = mF
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 0 {
		dL = c
		G = ar
		W = aD
		X = aE
		as = 1
		goto ao
	}
	if aq == 1 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aq | 1
	mH = *(*int64)(unsafe.Add(a, uint32(o)))
	kZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dL = c + 8
	G = kZ
	W = mH
	X = aE
	as = 0
ao:
	hV = 1
	a2 = a0 + hV
	a3 = (a2 + a1) & int32(int64(hU<<(uint(hJ)%32))^int64(hU))
	O = G + a3<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	if G != 0 {
		goto da
	}
	hW = 0
db:
	hX = O + hW<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hX
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at == 0 {
		bj = dL
		goto C
	}
	if at&-2 != j {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(hX)))
	k0 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if k0 != l2 {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if dM&1024 == 0 {
		goto dc
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if dM&64 != 0 {
		goto dd
	}
	h3 = k4
de:
	dP = 0
	if l2 == dP {
		dT = dP
		goto ap
	}
	dQ = h3
	dR = l1
	h4 = l2
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if h5 == h6 {
		goto dg
	}
	dT = h5 - h6
ap:
	if dT != 0 {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto q
	}
	bj = c + 8
C:
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	mI = *(*int64)(unsafe.Add(a, uint32(bj)))
	bE = mI
	goto X
bO:
	if h != 0 {
		goto W
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if dC&64 != 0 {
		goto dh
	}
	hL = kV
di:
	dD = l1
	hM = l2
	dE = hL
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if kW != kX {
		goto l
	}
	hN = 1
	hO = hM - hN
	if hO != 0 {
		dD = dD + hN
		hM = hO
		dE = dE + 2
		goto dj
	}
	goto W
dh:
	hL = ap + 8
	goto di
bP:
	hP = ap + 8
	goto bQ
bS:
	dI = 1
	hT = hQ - dI
	if hT != 0 {
		dG = dG + dI
		dH = dH + dI
		hQ = hT
		goto bR
	}
	dJ = dF
	goto V
c9:
	mG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dL = c
	G = ar
	W = aD
	X = mG
	as = 1
	goto ao
da:
	hW = hV << (uint(32-base.I32_wrap_i64(W)&255) % 32)
	goto db
dc:
	hY = c + 8
	if h != 0 {
		bj = hY
		goto C
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if dM&64 != 0 {
		goto dk
	}
	hZ = k1
dl:
	dN = l1
	dO = hZ
	h0 = l2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if k2 != k3 {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto q
	}
	h1 = 1
	h2 = h0 - h1
	if h2 != 0 {
		dN = dN + h1
		dO = dO + 2
		h0 = h2
		goto dm
	}
	bj = hY
	goto C
dk:
	hZ = au + 8
	goto dl
dd:
	h3 = au + 8
	goto de
dg:
	dS = 1
	h7 = h4 - dS
	if h7 != 0 {
		dQ = dQ + dS
		dR = dR + dS
		h4 = h7
		goto df
	}
	dT = dP
	goto ap
bU:
	lh = 0
	ia = p & -1048576
	li = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ia|int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(li)>>(uint(int32(uint32(p)>>3))%32))&1 == lh {
		goto dn
	}
do:
	ln = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = c
	s = ln
	bt = v
	goto x
dn:
	lj = *(*int32)(unsafe.Add(a, uint32(ia)+32))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, lk, p, lm)
	a = m.M
	b = m.StepsLeft
	goto do
bV:
	ii = ig
	goto bW
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d1
	if d1 != 0 {
		goto dp
	}
dq:
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(il)
	im = il
	goto bY
dp:
	ik = 0
	m.StepsLeft = b - 1
	Fn1154(m, d1, 8495374, ik, x+8, 31, ik)
	a = m.M
	b = m.StepsLeft
	goto dq
dr:
	iq = 0
	m.StepsLeft = b - 1
	Fn10874(m, iq, iq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	in = d2 + 32
	goto b0
b1:
	io = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(io)+3444))
	if ly == 0 {
		goto dr
	}
	lz = *(*int32)(unsafe.Add(a, uint32(io)+3440))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.StepsLeft = b - 1
	Fn3524(m, lA, dZ)
	a = m.M
	b = m.StepsLeft
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	ip = lB
	goto b2
cn:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
co:
	it = *(*int32)(unsafe.Add(a, uint32(l3)))
	iu = *(*int32)(unsafe.Add(a, uint32(k)))
	iv = iu | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(iv))
	if iu&2048|base.B2i32(65535 < uint32(it)) != 0 {
		goto g
	}
	lK = it<<16 | iv | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(lK))
	goto g
cp:
	r = k + 8
	goto cq
cs:
	if P != 1 {
		u = q
		goto c
	}
	Q = 0
	goto d
ds:
	if P == 1 {
		Q = 0
		goto d
	}
	u = q
	goto c
cr:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ix = lM - 48
	iy = ix & 255
	if 9 < uint32(iy) {
		u = q
		goto c
	}
	if iy == 0 {
		goto ds
	}
	d5 = ix & 255
	if uint32(P) < 2 {
		Q = d5
		goto d
	}
	iz = r + P
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	iA = lN - 48
	if 9 < uint32(iA&255) {
		goto dt
	}
	bn = d5
	av = r + 2
	iB = iA
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = iB & 255
	d7 = d6 + bn*10
	if uint32(iz) <= uint32(av) {
		d8 = d7
		d9 = av
		bo = bn
		ea = d6
		goto aq
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	iC = lO - 48
	if uint32(iC&255) <= 9 {
		bn = d7
		av = av + 1
		iB = iC
		goto du
	}
	d8 = d7
	d9 = av
	bo = bn
	ea = d6
aq:
	if d9 != iz {
		u = q
		goto c
	}
	iD = 429496729
	if base.B2i32(bo == iD)&base.B2i32(uint32(ea) < 5)|base.B2i32(uint32(bo) < uint32(iD)) != 0 {
		Q = d8
		goto d
	}
	u = q
	goto c
dt:
	d8 = d5
	d9 = r + 1
	bo = 0
	ea = q
	goto aq
ct:
	br = bp
	ed = r + 2
	bs = 0
	ee = q
	goto af
cv:
	lR = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	iM = lR
	goto cw
cx:
	iN = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if iN != 0 {
		goto dv
	}
	iO = o
dw:
	m.StepsLeft = b - 1
	lS = Fn6719(m, iO, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	if lS != 0 {
		d = c
		s = k
		bt = v
		goto x
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cy
dv:
	iO = iN
	goto dw
b3:
	e = d
	f = 0
	goto a
b4:
	a4 = iP
	goto b5
b6:
	mJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bH = mJ
	goto ac
ab:
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(iX)
	iY = -1
	mL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iZ = ei
	ek = ej
	el = bw
	i0 = eh
	em = 1
	i1 = iX
	eP = jt
	eQ = mL
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = d + 8
	if i1 != 0 {
		ax = el
		en = i2
		bF = eP
		bG = eQ
		eo = 1
		goto ar
	}
	if ek == 1 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ek | 1
	mN = *(*int64)(unsafe.Add(a, uint32(R)+1864))
	lW = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	ax = lW
	en = d + 16
	bF = mN
	bG = eQ
	eo = 0
ar:
	ep = (i0 + em) & int32(int64(iY<<(uint(iV)%32))^int64(iY))
	eq = ax + ep<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eq
	if ax != 0 {
		goto dz
	}
	i3 = 0
dA:
	i4 = ax + i3<<2 + ep<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er != 0 {
		goto dB
	}
	i5 = en
dC:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bG
	mO = *(*int64)(unsafe.Add(a, uint32(i5)))
	bH = mO
	goto ac
dy:
	mM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ax = el
	en = i2
	bF = eP
	bG = mM
	eo = 1
	goto ar
dz:
	i3 = int32(1) << (uint(32-base.I32_wrap_i64(bF)&255) % 32)
	goto dA
as:
	iZ = eq
	ek = er
	el = ax
	i0 = ep
	em = em + 1
	i1 = eo
	eP = bF
	eQ = bG
	goto dx
dB:
	if er&-2 != a4 {
		goto as
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i4)))
	if lX != bu {
		goto as
	}
	i5 = d + 16
	goto dC
b7:
	eu = 0
	ev = es
	goto z
ck:
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	m.StepsLeft = b - 1
	l7 = Fn2607(m, bv, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if l7 == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, H)
		a = m.M
		b = m.StepsLeft
		goto cl
	}
	base.MemoryFill(m, H, int32(0), int32(4096))
	ex = H
	goto ad
D:
	if bA == 0 {
		goto y
	}
	jo = bA + int32(uint32(ef)>>5)&1023<<2
	mf = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = int32(int64(mf) | int64(int32(1)<<(uint(iQ)%32)))
	goto y
E:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	eO = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	I = Fn1061(m, eO)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto at
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(I-4))))
	jn = 0
	if base.B2i32(md&3 == jn)|base.B2i32(eO == jn) != 0 {
		goto at
	}
	base.MemoryFill(m, I, int32(0), eO)
at:
	if I != 0 {
		goto dD
	}
dE:
	bA = 0
	goto D
F:
	eK = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	eL = base.I32_wrap_i64(bK)
	if eL == 0 {
		goto dF
	}
	mb = *(*int32)(unsafe.Add(a, uint32(eK)))
	if uint32(mb) < 2 {
		eM = eL
		eN = eK
		goto E
	}
	mc = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bA = mc
	goto D
b8:
	i8 = -2
	by = int32(uint32(ef) >> 15)
	i9 = by * -1640531527
	if uint32(i9) <= 1 {
		goto dG
	}
	a5 = i9 & i8
dH:
	ey = 0
	bz = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	if bz == ey {
		eM = ey
		eN = ey
		goto E
	}
	ju = *(*int64)(unsafe.Add(a, uint32(bv)))
	ja = base.I32_wrap_i64(ju) & 255
	ez = int32(uint32(a5) >> (uint(ja) % 32))
	jb = 2
	eA = bz + ez<<(uint(jb)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eA
	jc = 32 - ja
	jd = bz + int32(1)<<(uint(jc)%32)<<(uint(jb)%32) + ez<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jd
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 0 {
		goto dI
	}
	if eB&-2 != a5 {
		goto au
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if l8 != by {
		goto au
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bK = mQ
	goto F
dG:
	a5 = i8
	goto dH
dI:
	mP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bK = mP
	goto F
au:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(je)
	jf = -1
	mR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	jg = je
	jh = eA
	eC = eB
	eD = bz
	ji = ez
	eE = 1
	eR = ju
	eS = mR
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = d + 8
	if jg != 0 {
		eF = jj
		ay = eD
		bI = eR
		bJ = eS
		eG = 1
		goto av
	}
	if eC == 1 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = eC | 1
	mT = *(*int64)(unsafe.Add(a, uint32(R)+1864))
	l9 = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	eF = d + 16
	ay = l9
	bI = mT
	bJ = eS
	eG = 0
av:
	eH = (ji + eE) & int32(int64(jf<<(uint(jc)%32))^int64(jf))
	eI = ay + eH<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eI
	if ay != 0 {
		goto dL
	}
	jk = 0
dM:
	jl = ay + jk<<2 + eH<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jl
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if eJ != 0 {
		goto dN
	}
	jm = eF
dO:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	mU = *(*int64)(unsafe.Add(a, uint32(jm)))
	bK = mU
	goto F
dK:
	mS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eF = jj
	ay = eD
	bI = eR
	bJ = mS
	eG = 1
	goto av
dL:
	jk = int32(1) << (uint(32-base.I32_wrap_i64(bI)&255) % 32)
	goto dM
aw:
	jg = eG
	jh = eI
	eC = eJ
	eD = ay
	ji = eH
	eE = eE + 1
	eR = bI
	eS = bJ
	goto dJ
dN:
	if eJ&-2 != a5 {
		goto aw
	}
	ma = *(*int32)(unsafe.Add(a, uint32(jl)))
	if ma != by {
		goto aw
	}
	jm = d + 16
	goto dO
dF:
	eM = 0
	eN = eK
	goto E
dD:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	m.StepsLeft = b - 1
	me = Fn2607(m, bv, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if me == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, I)
		a = m.M
		b = m.StepsLeft
		goto dE
	}
	base.MemoryFill(m, I, int32(0), int32(4096))
	bA = I
	goto D
}
func Fn7833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, oO, g, co, oP, oQ, oR, oS, D, hp, oT, hq, oU, oV, oW, oX int32
	var oY, oZ, o, dO, o0, hr, o1, hs, ht, o2, o3, hu, hv, o4, o5, an int32
	var y, o6, o7, o8, s, n, a6, o9, f, pa, hw, pb, pc, hx, z, pd int32
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, pO, hy, pP, r, pQ, pR, pS, dP, pT, pU, hz, dQ int32
	var hA, pV, hB, d, c, cp, pW, pX, dR, hC, hD, a7, pY, hE, a8, l int32
	var dS, E, pZ, dT, hF, p0, hG, cq, ao, cr, p1, hH, dU, hI, dV, t int32
	var dW, hJ, hK, cs, a9, ba, dX, dY, p2, dZ, hL, hM, d0, d1, ap, p3 int32
	var h, ct, d2, p4, hN, hO, hP, p5, p6, hQ, d3, az, hR, hS, p7, d4 int32
	var hT, hU, p8, d5, hV, d6, p9, qa, cu, bb, bc, hW, hX, d7, d8, d9 int32
	var qb, cv, hY, ea, qc, hZ, eb, h0, h1, bd, qd, K, h2, ec, h3, aA int32
	var h4, qe, ed, qf, qg, h5, h6, h7, qh, cw, aB, be, qi, h8, h9, ee int32
	var ef, qj, cx, ia, eg, qk, ib, eh, ic, id, bf, ql, L, ie, ei, ig int32
	var aC, ih, qm, ej, qn, qo, ii, ij, qp, qq, bg, aD, qr, bh, ik, il int32
	var ek, el, qs, cy, im, em, qt, in, en, io, ip, bi, qu, N, iq, eo int32
	var ir, aE, is, qv, ep, qw, qx, it, iu, iv, qy, eq, bj, bk, qz, iw int32
	var ix, er, es, qA, cz, iy, et, qB, iz, eu, iA, ev, F, qC, ew, iB int32
	var qD, iC, cA, aq, iD, qE, iE, ex, iF, ey, iG, u, iH, iI, iJ, cB int32
	var bl, bm, iK, iL, iM, ez, iN, eA, eB, eC, ar, qF, i, cC, eD, qG int32
	var iO, iP, iQ, qH, qI, iR, eE, aF, iS, iT, qJ, eF, iU, iV, qK, eG int32
	var iW, eH, qL, qM, iX, cD, bn, bo, iY, iZ, eI, cE, eJ, qN, cF, i0 int32
	var eK, qO, i1, eL, i2, i3, bp, qP, O, i4, eM, i5, aG, i6, qQ, eN int32
	var qR, qS, i7, i8, i9, qT, cG, aH, bq, qU, ja, jb, eO, eP, qV, cH int32
	var jc, eQ, qW, jd, eR, je, jf, br, qX, P, jg, eS, jh, aI, ji, qY int32
	var eT, qZ, q0, jj, jk, q1, q2, bs, aJ, q3, bt, jl, jm, eU, eV, q4 int32
	var cI, jn, eW, q5, jo, eX, jp, jq, bu, q6, Q, jr, eY, js, aK, jt int32
	var q7, eZ, q8, q9, ju, jv, jw, ra, e0, bv, bw, rb, jx, jy, e1, e2 int32
	var rc, cJ, jz, e3, rd, jA, e4, jB, jC, jD, e5, jE, jF, jG, aL, aM int32
	var aN, re, cK, jH, e6, p, jI, jJ, jK, cL, bx, by, jL, jM, jN, e7 int32
	var jO, e8, e9, fa, as, rf, j, cM, fb, rg, jP, jQ, jR, rh, ri, jS int32
	var fc, aO, jT, jU, rj, fd, jV, jW, rk, fe, jX, ff, aP, aQ, R, bz int32
	var rl, S, bA, fg, jY, fh, rm, fi, bB, jZ, j0, cN, j1, j2, fj, fk int32
	var cO, fl, j3, j4, j5, fm, cP, fn, bC, j6, j7, j8, j9, ka, kb, kc int32
	var kd, ke, fo, kf, kg, kh, ki, fp, kj, rn, ro, cQ, cR, cS, rp, kk int32
	var fq, kl, km, rq, kn, fr, ko, v, rr, T, kp, fs, kq, aR, kr, rs int32
	var ft, rt, ru, ks, kt, aS, U, bD, rv, V, bE, fu, ku, fv, rw, fw int32
	var bF, kv, kw, cT, kx, ky, fx, fy, cU, fz, kz, kA, kB, fA, cV, fB int32
	var bG, kC, kD, kE, kF, kG, kH, kI, kJ, kK, fC, kL, kM, kN, kO, fD int32
	var kP, rx, kQ, ry, fE, cW, fF, cX, fG, rz, rA, kR, fH, kS, kT, rB int32
	var kU, fI, kV, w, rC, W, kW, fJ, kX, aT, kY, rD, fK, rE, rF, kZ int32
	var k0, aU, X, bH, rG, Y, bI, fL, k1, fM, rH, fN, bJ, k2, k3, cY int32
	var k4, k5, fO, fP, cZ, fQ, k6, k7, k8, fR, c0, fS, bK, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, fT, li, lj, lk, ll, fU, lm, rI, ln, lo int32
	var lp, fV, rJ, bL, rK, c1, fW, lq, lr, rL, ls, fX, fY, fZ, rM, rN int32
	var rO, rP, lt, lu, lv, lw, c2, c3, c4, c5, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, aV, aW, aX, rQ, c6, lG, f0, q, f1, lH, lI, c7, bM int32
	var bN, f2, f3, rR, f4, lJ, lK, f5, f6, at, rS, k, c8, f7, rT, lL int32
	var lM, lN, rU, rV, lO, f8, aY, lP, lQ, rW, f9, lR, lS, rX, ga, lT int32
	var gb, aZ, a0, Z, bO, rY, aa, bP, gc, lU, gd, rZ, ge, bQ, lV, lW int32
	var c9, lX, lY, gf, bR, gg, r0, lZ, l3, l4, da, gh, bS, gi, l5, l6 int32
	var l7, l8, l9, ma, mb, mc, md, gj, me, mf, mg, mh, gk, mi, r1, r2 int32
	var db, dc, dd, r3, mj, gl, mk, ml, r4, mm, gm, mn, x, r5, ab, mo int32
	var gn, mp, a1, mq, r6, gp, r7, r8, mr, ms, a2, ac, bT, r9, ad, bU int32
	var gq, mt, gr, sa, gs, bV, mu, mv, de, mw, mx, gt, bW, gu, sb, my int32
	var mz, mA, df, gv, bX, gw, mB, mC, mD, mE, mF, mG, mH, mI, mJ, gx int32
	var mK, mL, mM, mN, gy, mO, sc, mP, sd, gz, dg, gA, dh, gB, se, sf int32
	var mQ, gC, mR, mS, sg, mT, gD, mU, bY, sh, ae, mV, gE, mW, a3, mX int32
	var si, gF, sj, sk, mY, mZ, di, a4, a5, af, bZ, sl, ag, b0, gG, m0 int32
	var gH, sm, gI, b1, m1, m2, dj, m3, m4, gJ, b2, gK, sn, m5, m6, m7 int32
	var dk, gL, b3, gM, m8, m9, na, nb, nc, nd, ne, nf, ng, gN, nh, ni int32
	var nj, nk, gO, nl, so, nm, nn, no, gP, sp, b4, sq, dl, gQ, np, nq int32
	var sr, nr, gR, gS, gT, ss, st, ns, su, sv, nt, nu, nv, nw, ah, b5 int32
	var b6, nx, G, H, ny, nz, nA, nB, gU, ai, aj, ak, A, al, sw, sx int32
	var sy, sz, nC, nD, nE, sA, sB, nF, nG, sC, nH, sD, sE, nI, nJ, nK int32
	var sF, sG, dm int32
	var e, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, dn, nW, do, sH float64
	var sI, dp, sJ, nX, sK, b7, b8, sL, nY, sM, b9, ca, sN, nZ, sO, gV float64
	var gW, n0, dq, n1, dr, sP, sQ, ds, sR, n2, sS, cb, cc, sT, n3, sU float64
	var cd, ce, sV, n4, sW, gX, gY, n5, n6, n7, n8, n9, oa, cf, cg, ch float64
	var ci, ob, dt, oc, du, sX, sY, gZ, sZ, od, s0, dv, g0, s1, oe, s2 float64
	var of, og, g1, oh, oi, dw, dx, dy, dz, dA, dB, dC, oj, ok, ol, om float64
	var on, oo, op, oq, or, os, cj, ck, cl, cm, ot, dD, ou, dE, s3, s4 float64
	var g2, s5, ov, s6, dF, g3, s7, ow, ox, s8, oy, oz, g4, oA, oB, cn float64
	var oC, oD, oE, oF, oG, au, av, aw, ax, ay, I, am, g5, dG, dH, dI float64
	var dJ, dK, B, C float64
	var g6, oH, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, oI, oJ, dL, oK, dM, oL, s9, ta, dN, oM, oN, tb int64
	var tc int64
	_, _, _, _, _, _, _, _, _, _ = qf, qn, qw, qR, qZ, q8, rt, rE, r7, sj
	J = 0
	e = float64(0)
	oO = m.G0
	g = oO - 112
	m.G0 = g
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	oH = g6 & -4294967296
	if oH != -489626271744 {
		goto bj
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+24)) = uint32(g6)
	hA = 24
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0 + hA
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hB = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + hB
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pV
	d = m.G0
	c = d + -64
	m.G0 = c
	cp = *(*int32)(unsafe.Add(a, uint32(g+hA)))
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if pW&hB != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	dR = Fn5955(m, cp, l0)
	a = m.M
	b = m.StepsLeft
	hC = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dR
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hD
	if dR != 0 {
		a7 = dR
		goto x
	}
	nI = hC
	nJ = 0
	nK = hD
bl:
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK
	m.G0 = c - -64
	sF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	sG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sG
	dm = nJ
m:
	m.G0 = g + 112
	m.StepsLeft = b
	return dm
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if oH == -498216206336 {
		goto bm
	}
	hz = 0
	m.StepsLeft = b - 1
	dQ = Fn6416(m, l0, hz, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if dQ == hz {
		dm = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, g, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
	dm = J
	goto m
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = l0 + 12
	co = base.I32_wrap_i64(g6)
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = co
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 100
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(co)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	if oS == 25536272 {
		goto bn
	}
	D = co
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(D)))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+4)))
	if oT&48 != 0 {
		goto bp
	}
	hq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	if oU != 25437567 {
		goto bq
	}
	oV = *(*int32)(unsafe.Add(a, uint32(D&-1048576)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+672))
	oX = *(*int32)(unsafe.Add(a, uint32(hp)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	if oW == oY {
		goto br
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+9)))
	if oZ != 0 {
		an = 0
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if o == 0 {
		an = o
		goto e
	}
	dO = o & -1048576
	o0 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if o0 != 0 {
		an = o
		goto e
	}
	hr = dO - -64
	o1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hr+int32(uint32(o)>>6)&16380-256)))))
	hs = int32(uint32(o) >> 3)
	if int32(uint32(o1)>>(uint(hs)%32))&1 != 0 {
		an = o
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dO)+32))
	o2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ht)+8))))
	if o2 != 0 {
		goto bs
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(ht)+12))
	if o3 == 1 {
		an = o
		goto e
	}
	hu = 1
	hv = hs&131071 + hu
	o4 = 0
	o5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hr+int32(uint32(hv)>>3)&32764-256)))))
	if int32(uint32(o5)>>(uint(hv)%32))&hu == o4 {
		an = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, o)
	a = m.M
	b = m.StepsLeft
	an = o
e:
	y = an
h:
	if y != 0 {
		goto bt
	}
bu:
	if y == 0 {
		goto y
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(y)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	if o8 != 25536272 {
		goto y
	}
	s = y
bv:
	g7 = *(*int64)(unsafe.Add(a, uint32(s+16)))
	g8 = *(*int64)(unsafe.Add(a, uint32(s+24)))
	g9 = *(*int64)(unsafe.Add(a, uint32(s+32)))
	ha = *(*int64)(unsafe.Add(a, uint32(s+40)))
	hb = *(*int64)(unsafe.Add(a, uint32(s+48)))
	hc = *(*int64)(unsafe.Add(a, uint32(s+56)))
	hd = *(*int64)(unsafe.Add(a, uint32(s - -64)))
	he = *(*int64)(unsafe.Add(a, uint32(s+72)))
	hf = *(*int64)(unsafe.Add(a, uint32(s+80)))
	hg = *(*int64)(unsafe.Add(a, uint32(s+88)))
	if uint64(hg) < 18446743528248705024 {
		goto bw
	}
	nL = base.F64_convert_i32_s(base.I32_wrap_i64(hg))
bx:
	*(*float64)(unsafe.Add(a, uint32(l2)+72)) = nL
	if uint64(hf) < 18446743528248705024 {
		goto by
	}
	nM = base.F64_convert_i32_s(base.I32_wrap_i64(hf))
bz:
	*(*float64)(unsafe.Add(a, uint32(l2)+64)) = nM
	if uint64(he) < 18446743528248705024 {
		goto bA
	}
	nN = base.F64_convert_i32_s(base.I32_wrap_i64(he))
bB:
	*(*float64)(unsafe.Add(a, uint32(l2)+56)) = nN
	if uint64(hd) < 18446743528248705024 {
		goto bC
	}
	nO = base.F64_convert_i32_s(base.I32_wrap_i64(hd))
bD:
	*(*float64)(unsafe.Add(a, uint32(l2)+48)) = nO
	if uint64(hc) < 18446743528248705024 {
		goto bE
	}
	nP = base.F64_convert_i32_s(base.I32_wrap_i64(hc))
bF:
	*(*float64)(unsafe.Add(a, uint32(l2)+40)) = nP
	if uint64(hb) < 18446743528248705024 {
		goto bG
	}
	nQ = base.F64_convert_i32_s(base.I32_wrap_i64(hb))
bH:
	*(*float64)(unsafe.Add(a, uint32(l2)+32)) = nQ
	if uint64(ha) < 18446743528248705024 {
		goto bI
	}
	nR = base.F64_convert_i32_s(base.I32_wrap_i64(ha))
bJ:
	*(*float64)(unsafe.Add(a, uint32(l2)+24)) = nR
	if uint64(g9) < 18446743528248705024 {
		goto bK
	}
	nS = base.F64_convert_i32_s(base.I32_wrap_i64(g9))
bL:
	*(*float64)(unsafe.Add(a, uint32(l2)+16)) = nS
	if uint64(g8) < 18446743528248705024 {
		goto bM
	}
	nT = base.F64_convert_i32_s(base.I32_wrap_i64(g8))
bN:
	*(*float64)(unsafe.Add(a, uint32(l2)+8)) = nT
	if uint64(g7) < 18446743528248705024 {
		goto bO
	}
	nU = base.F64_convert_i32_s(base.I32_wrap_i64(g7))
bP:
	*(*float64)(unsafe.Add(a, uint32(l2))) = nU
bQ:
	dP = 1
z:
	pT = *(*int32)(unsafe.Add(a, uint32(g)+100))
	pU = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pU
	dm = dP
	goto m
y:
	n = 0
	a6 = g + 16
	base.MemoryFill(m, a6, n, int32(80))
	o9 = m.G0
	f = o9 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = g + 108
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = -523986010112
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	hw = f + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = hw
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = pa
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(n)
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 23
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 44
	hx = 40
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + hx
	z = f + 4
	m.StepsLeft = b - 1
	pd = Fn7835(m, z, pc+292, g+hx)
	a = m.M
	b = m.StepsLeft
	if pd == n {
		r = n
		goto b
	}
	pe = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+112))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	ph = Fn7835(m, z, pg+800, g+48)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		r = n
		goto b
	}
	pi = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+112))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pl = Fn7835(m, z, pk+1104, a6 - -64)
	a = m.M
	b = m.StepsLeft
	if pl == 0 {
		r = n
		goto b
	}
	pm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+112))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pp = Fn7835(m, z, po+1116, g+72)
	a = m.M
	b = m.StepsLeft
	if pp == 0 {
		r = n
		goto b
	}
	pq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+112))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pt = Fn7835(m, z, ps+1164, g+56)
	a = m.M
	b = m.StepsLeft
	if pt == 0 {
		r = n
		goto b
	}
	pu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+112))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	px = Fn7835(m, z, pw+1196, g+24)
	a = m.M
	b = m.StepsLeft
	if px == 0 {
		r = n
		goto b
	}
	py = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pz = *(*int32)(unsafe.Add(a, uint32(py)+112))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pB = Fn7835(m, z, pA+1228, g+88)
	a = m.M
	b = m.StepsLeft
	if pB == 0 {
		r = n
		goto b
	}
	pC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+112))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pF = Fn7835(m, z, pE+1620, g+64)
	a = m.M
	b = m.StepsLeft
	if pF == 0 {
		r = n
		goto b
	}
	pG = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+112))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pJ = Fn7835(m, z, pI+2036, g+32)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		r = n
		goto b
	}
	pK = *(*int32)(unsafe.Add(a, uint32(f)+40))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+112))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	pN = Fn7835(m, z, pM+2088, a6)
	a = m.M
	b = m.StepsLeft
	if pN == 0 {
		r = n
		goto b
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if pO != 0 {
		r = 1
		goto b
	}
	hy = 0
	pP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	Fn1069(m, pP, 740, hy)
	a = m.M
	b = m.StepsLeft
	r = hy
b:
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	pR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pR
	m.G0 = f + 48
	if r == 0 {
		dP = n
		goto z
	}
	m.StepsLeft = b - 1
	pS = Fn7827(m, l0, a6)
	a = m.M
	b = m.StepsLeft
	if pS == 0 {
		dP = n
		goto z
	}
	base.MemoryCopy(m, l2, a6, int32(80))
	goto bQ
bn:
	s = co
	goto bv
bp:
	y = D
	goto h
bq:
	y = D
	goto h
br:
	y = D
	goto h
bs:
	m.StepsLeft = b - 1
	Fn3537(m, o)
	a = m.M
	b = m.StepsLeft
	y = o
	goto h
bt:
	if y != D {
		D = y
		goto bo
	}
	goto bu
bw:
	nL = base.F64_reinterpret_i64(hg)
	goto bx
by:
	nM = base.F64_reinterpret_i64(hf)
	goto bz
bA:
	nN = base.F64_reinterpret_i64(he)
	goto bB
bC:
	nO = base.F64_reinterpret_i64(hd)
	goto bD
bE:
	nP = base.F64_reinterpret_i64(hc)
	goto bF
bG:
	nQ = base.F64_reinterpret_i64(hb)
	goto bH
bI:
	nR = base.F64_reinterpret_i64(ha)
	goto bJ
bK:
	nS = base.F64_reinterpret_i64(g9)
	goto bL
bM:
	nT = base.F64_reinterpret_i64(g8)
	goto bN
bO:
	nU = base.F64_reinterpret_i64(g7)
	goto bP
a:
	goto n
x:
	pY = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hE&64 != 0 {
		goto bR
	}
	a8 = pY
bS:
	l = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if hE&1024 != 0 {
		goto bT
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	if a8 != 0 {
		goto bU
	}
	F = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	if l == 0 {
		nx = ev
		goto A
	}
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	switch qC - 43 {
	case 0:
		ew = d + -16
		goto B
	default:
	case 2:
		goto bW
	}
	ew = d + -14
B:
	if ew-(d+-16) != 2 {
		goto bX
	}
	cA = ev
	aq = 1
	iD = J
bY:
	qE = 28752
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qE)
	if uint32(aq) <= uint32(l) {
		goto bZ
	}
b0:
	G = 0
	H = 784
c:
	ny = G
	nz = H
	oC = e
	oD = float64(0)
b1:
	nA = ny
	nB = nz
	oE = oC
	oF = oD
	oG = float64(0)
b2:
	gU = 0
	ai = nA
	aj = gU
	ak = nB
	A = gU
	au = oE
	av = oF
	aw = e
	ax = e
	ay = e
	I = oG
	am = e
	al = gU
f:
	if ak != 0 {
		goto b3
	}
	if ai != 0 {
		goto b4
	}
	if aj != 0 {
		goto b5
	}
	if A == 0 {
		goto b6
	}
	nC = 1000000
	nD = base.I32_div_s(A, nC)
	nE = 1000
	sA = base.I32_div_s(A-nD*nC, nE)
	sB = base.I32_rem_s(A, nE)
	dG = base.F64_convert_i32_s(sA)
	dH = base.F64_convert_i32_s(nD)
	dI = I
	dJ = am
	dK = base.F64_convert_i32_s(sB)
o:
	nF = 1
	if uint32(al) <= uint32(nF) {
		goto b7
	}
	nG = al
b8:
	B = base.F64_convert_i32_s(nG)
	C = float64(0)
	*(*float64)(unsafe.Add(a, uint32(l2)+72)) = base.F64_add(base.F64_mul(dK, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+64)) = base.F64_add(base.F64_mul(dG, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+56)) = base.F64_add(base.F64_mul(dH, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+48)) = base.F64_add(base.F64_mul(dJ, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+40)) = base.F64_add(base.F64_mul(dI, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+32)) = base.F64_add(base.F64_mul(ay, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+24)) = base.F64_add(base.F64_mul(aw, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+16)) = base.F64_add(base.F64_mul(av, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2)+8)) = base.F64_add(base.F64_mul(au, B), C)
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(base.F64_mul(ax, B), C)
	m.StepsLeft = b - 1
	sC = Fn7827(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	nH = sC
b9:
	sD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nI = sD
	nJ = nH
	nK = sE
	goto bl
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 24
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pX
	a7 = cp
	goto x
bR:
	a8 = a7 + 8
	goto bS
A:
	G = nx
	H = 806
	goto c
C:
	G = 0
	H = 786
	goto c
g:
	ny = b5
	nz = b6
	oC = cn
	oD = float64(0)
	goto b1
d:
	b5 = 0
	b6 = ah
	cn = e
	goto g
D:
	ai = nu
	aj = nv
	ak = 0
	A = nw
	au = cm
	av = ck
	aw = cj
	ax = cl
	ay = oA
	I = oB
	am = e
	al = cr
	goto f
E:
	no = 787
	gP = 0
	g4 = float64(0)
	sp = m.G0
	b4 = sp - 16
	sq = 29523
	*(*uint16)(unsafe.Add(a, uint32(b4)+14)) = uint16(sq)
	dl = d + -36
	gQ = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	np = gQ + 1
	nq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if uint32(nq) < uint32(np) {
		gS = J
		goto F
	}
	if uint32(nq) <= uint32(gQ) {
		goto n
	}
	sr = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(sr+gQ))))
	if nr == 83 {
		gR = b4 + 14
		goto G
	}
	if nr != 115 {
		gR = b4 + 16
		goto G
	}
	gR = b4 + 15
G:
	if gR-(b4+14) == 2 {
		gS = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = np
	gS = 1
F:
	if gS == 0 {
		b5 = gP
		b6 = no
		cn = g4
		goto g
	}
	if gz|nn != 0 {
		goto ca
	}
	gT = 0
	ss = *(*int32)(unsafe.Add(a, uint32(c)+36))
	st = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ss != st {
		ai = gP
		aj = gT
		ak = no
		A = gT
		au = g4
		av = e
		aw = e
		ax = e
		ay = e
		I = e
		am = e
		al = gT
		goto f
	}
	ns = 0
	su = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if sv != 0 {
		goto cb
	}
	nt = ns
cc:
	ai = gB
	aj = nm
	ak = ns
	A = nt
	au = cm
	av = ck
	aw = cj
	ax = cl
	ay = g3
	I = oz
	am = oy
	al = cr
	goto f
cd:
	s8 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	a4 = d + -24
	a5 = d + -36
	af = *(*int32)(unsafe.Add(a, uint32(a5)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(af) < uint32(bZ+2) {
		goto ce
	}
	sl = m.G0
	ag = sl - 16
	b0 = bZ + 1
	if uint32(af) < uint32(b0) {
		goto H
	}
	if uint32(af) <= uint32(bZ) {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(gG+bZ))))
	switch m0 - 44 {
	case 0:
		goto cf
	default:
	case 2:
		gH = ag + 12
		goto I
	}
	gH = ag + 14
I:
	if gH-(ag+12) == 2 {
		goto H
	}
	if uint32(af) <= uint32(b0) {
		goto p
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(b0+gG))))
	if uint32((sm-48)&255) < 10 {
		goto cg
	}
H:
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
J:
	nm = gD
	nn = base.B2i32(mT != 0)
	oy = s8
	oz = dF
	goto E
i:
	ox = float64(0)
	nA = 0
	nB = di
	oE = ox
	oF = e
	oG = ox
	goto b2
j:
	rQ = 29780
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(rQ)
	c6 = aX + 1
	if uint32(c6) <= uint32(aW) {
		goto ch
	}
ci:
	G = 0
	H = 785
	goto c
K:
	aV = lD
	aW = lE
	aX = lF
	cj = float64(0)
	ck = e
	cl = os
	cm = e
	goto j
L:
	ai = lA
	aj = lB
	ak = 0
	A = lC
	au = oo
	av = op
	aw = oq
	ax = or
	ay = e
	I = e
	am = e
	al = cr
	goto f
M:
	lz = 0
	lA = ly
	lB = lz
	lC = lz
	oo = ol
	op = om
	oq = on
	or = b8
	goto L
N:
	ly = lx
	ol = oj
	om = ok
	on = float64(0)
	goto M
q:
	G = 0
	H = 787
	goto c
O:
	G = 0
	H = 786
	goto c
k:
	ai = c2
	aj = c3
	ak = c5
	A = c4
	au = dw
	av = dx
	aw = dy
	ax = dz
	ay = dA
	I = dB
	am = dC
	al = iD
	goto f
l:
	re = 29780
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(re)
	cK = aN + 1
	if uint32(cK) <= uint32(aM) {
		goto cj
	}
ck:
	G = 0
	H = 785
	goto c
P:
	aL = jE
	aM = jF
	aN = jG
	cf = float64(0)
	cg = e
	ch = oa
	ci = e
	goto l
Q:
	e5 = 0
	c2 = jD
	c3 = e5
	c4 = e5
	dw = n7
	dx = n8
	dy = n9
	dz = cc
	dA = e
	dB = e
	dC = e
	c5 = e5
	goto k
bT:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	if a8 != 0 {
		goto cl
	}
	E = 1
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	if l == 0 {
		nx = dS
		goto A
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch pZ - 43 {
	case 0:
		dT = d + -16
		goto R
	default:
	case 2:
		goto cn
	}
	dT = d + -14
R:
	if dT-(d+-16) != 2 {
		goto co
	}
	cq = dS
	ao = 1
	cr = J
cp:
	p1 = 28752
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(p1)
	if uint32(ao) <= uint32(l) {
		goto cq
	}
cr:
	G = 0
	H = 784
	goto c
cl:
	E = a8
	goto cm
cn:
	dT = d + -15
	goto R
co:
	hF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hF
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if p0 == 43 {
		goto cs
	}
	hG = -1
ct:
	cq = 1
	ao = 2
	cr = hG
	goto cp
cs:
	hG = hF
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ao
	if uint32(l) < uint32(cq|2) {
		goto S
	}
	if uint32(l) <= uint32(ao) {
		goto a
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(E+ao))))
	if hI == 84 {
		dV = d + -16
		goto T
	}
	if hI != 116 {
		dV = d + -14
		goto T
	}
	dV = d + -15
T:
	if dV-(d+-16) == 2 {
		goto S
	}
	lD = E
	lE = l
	lF = ao
	os = e
	goto K
cq:
	if uint32(l) <= uint32(cq) {
		goto a
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cq+E))))
	if hH == 80 {
		dU = d + -16
		goto U
	}
	if hH != 112 {
		dU = d + -14
		goto U
	}
	dU = d + -15
U:
	if dU-(d+-16) != 2 {
		goto cu
	}
	goto cr
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	t = E + ao
	dW = E + l
	hJ = 10
	hK = d + -24
	cs = d + -16
	nV = float64(0)
	if uint32(dW) <= uint32(t) {
		goto cv
	}
	a9 = t
	dn = nV
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	dX = ba - 48
	dY = 255
	p2 = base.B2i32(uint32(dX&dY) < 10)
	if p2|base.B2i32(uint32((ba&-33-65)&dY) < 26) == 0 {
		goto cx
	}
	if uint32(dX&dY) < 10 {
		dZ = dX
		goto V
	}
	if uint32((ba-65)&255) <= 25 {
		goto cy
	}
	dZ = ba - 87
V:
	hL = dZ & 255
	if hJ <= hL {
		d0 = a9
		do = dn
		goto W
	}
	nW = base.F64_add(base.F64_mul(dn, base.F64_convert_i32_u(hJ)), base.F64_convert_i32_u(hL))
	hM = a9 + 1
	if hM != dW {
		a9 = hM
		dn = nW
		goto cw
	}
	d0 = dW
	do = nW
W:
	*(*int32)(unsafe.Add(a, uint32(hK))) = d0
	*(*float64)(unsafe.Add(a, uint32(cs))) = do
	if base.F64_lt(do, float64(9.007199254740992e+15)) != 0 {
		d1 = 1
		goto X
	}
	d1 = 0
X:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d1 == 0 {
		goto cz
	}
cA:
	if ap == t {
		goto C
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+48))
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qa = 31065
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qa)
	cu = p9 + (ap - t)
	bb = cu + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bb) <= uint32(bc) {
		goto cB
	}
cC:
	cw = cu
	aB = bc
	be = bb
	b7 = dp
	b8 = e
cD:
	qi = 27981
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qi)
	if uint32(be) <= uint32(aB) {
		goto cE
	}
cF:
	bg = cw
	aD = aB
	b9 = b7
	ca = e
cG:
	qr = 30551
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qr)
	bh = bg + 1
	if uint32(bh) <= uint32(aD) {
		goto cH
	}
cI:
	eq = bg
	bj = aD
	bk = bh
	gV = b9
	gW = e
cJ:
	qz = 25668
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qz)
	if uint32(bj) < uint32(bk) {
		goto q
	}
	if uint32(bj) <= uint32(eq) {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw+eq))))
	if ix == 68 {
		er = d + -16
		goto Y
	}
	if ix != 100 {
		er = d + -14
		goto Y
	}
	er = d + -15
Y:
	if er-(d+-16) == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	if bj == bk {
		goto cK
	}
	es = d + -36
	qA = m.G0
	cz = qA - 16
	iy = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if uint32(et+1) <= uint32(iy) {
		goto cL
	}
	iA = 0
cM:
	if iA == 0 {
		goto q
	}
	aV = iw
	aW = bj
	aX = bk
	cj = gV
	ck = gW
	cl = b8
	cm = ca
	goto j
cN:
	*(*float64)(unsafe.Add(a, uint32(cs))) = nV
	d1 = 1
	goto X
cv:
	*(*int32)(unsafe.Add(a, uint32(hK))) = t
	goto cN
cx:
	d0 = a9
	do = dn
	goto W
cy:
	dZ = ba - 55
	goto V
cz:
	p3 = m.G0
	h = p3 - 96
	m.G0 = h
	ct = ap - t
	if t == ap {
		goto Z
	}
	d2 = t
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if p4 != 95 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 137438953472
	hO = h + 20
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hO
	hP = 0
	if 33 <= uint32(ct) {
		goto cQ
	}
	hQ = 0
cR:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hQ + ct
	if uint32(t) < uint32(ap) {
		goto cS
	}
	hU = hP
cT:
	p8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hh = 0
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = hh
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = d5
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = hh
	*(*int64)(unsafe.Add(a, uint32(h)+80)) = hh
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(d5)
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = d5
	m.StepsLeft = b - 1
	sH = Fn10893(m, h+56, p8, hU, h+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cs))) = sH
cU:
	hV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hV == hO {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, hV)
	a = m.M
	b = m.StepsLeft
aa:
	m.G0 = h + 96
	goto cA
cV:
	m.StepsLeft = b - 1
	Fn10874(m, az, hS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hi
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hi
	*(*uint16)(unsafe.Add(a, uint32(h)+40)) = uint16(d6)
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = d6
	m.StepsLeft = b - 1
	sI = Fn10893(m, h+8, t, ct, h+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cs))) = sI
	goto aa
cP:
	hN = d2 + 1
	if ap != hN {
		d2 = hN
		goto cO
	}
	goto Z
cQ:
	m.StepsLeft = b - 1
	p5 = Fn1773(m, h+8, ct)
	a = m.M
	b = m.StepsLeft
	if p5 == 0 {
		goto cU
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hQ = p6
	goto cR
cS:
	d3 = t
	az = hP
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if hR != 95 {
		goto cX
	}
	d4 = az
cY:
	hT = d3 + 1
	if hT != ap {
		d3 = hT
		az = d4
		goto cW
	}
	hU = d4
	goto cT
cX:
	hS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(hS) <= uint32(az) {
		goto cV
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*uint8)(unsafe.Add(a, uint32(p7+az))) = uint8(hR)
	d4 = az + 1
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bb
	if bc == bb {
		goto c0
	}
	d9 = d + -36
	qb = m.G0
	cv = qb - 16
	hY = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if uint32(ea+1) <= uint32(hY) {
		goto c1
	}
	h0 = 0
c2:
	if h0 != 0 {
		goto c3
	}
	h1 = d + -16
	bd = d + -36
	qd = m.G0
	K = qd - 16
	m.G0 = K
	h2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	ec = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(ec) <= uint32(h2) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	if uint32(bc) <= uint32(cu) {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+cu))))
	if hX == 89 {
		d7 = d + -16
		goto ab
	}
	if hX != 121 {
		d7 = d + -14
		goto ab
	}
	d7 = d + -15
ab:
	if d7-(d+-16) != 2 {
		goto cZ
	}
	goto cC
c0:
	d8 = 0
	lA = d8
	lB = d8
	lC = d8
	oo = e
	op = e
	oq = e
	or = dp
	goto L
c5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	if uint32(hY) <= uint32(ea) {
		goto c5
	}
	qc = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(qc+ea))))
	if hZ == 84 {
		eb = cv + 14
		goto ac
	}
	if hZ != 116 {
		eb = cv + 16
		goto ac
	}
	eb = cv + 15
ac:
	h0 = base.B2i32(eb-(cv+14) != 2)
	goto c2
c3:
	lD = hW
	lE = bc
	lF = bb
	os = dp
	goto K
c6:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h6 != 0 {
		ah = h6
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sK = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cw = h7
	aB = qh
	be = h7 + 1
	b7 = sK
	b8 = dp
	goto cD
c4:
	h3 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	if h3 != 0 {
		goto c7
	}
	aA = 1
c8:
	h4 = 0
	m.StepsLeft = b - 1
	qe = Fn1775(m, aA, aA+(h2-ec), 10, h4, K+12, K)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if qe == h4 {
		goto c9
	}
da:
	if aA == ed {
		goto db
	}
	qg = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = qg + (ed - aA)
	sJ = *(*float64)(unsafe.Add(a, uint32(K)))
	nX = sJ
	h5 = 0
dc:
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = h5
	*(*float64)(unsafe.Add(a, uint32(h1))) = nX
	m.G0 = K + 16
	goto c6
c7:
	aA = h3 + ec
	goto c8
c9:
	m.StepsLeft = b - 1
	qf = Fn1776(m, aA, ed, K)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	nX = float64(0)
	h5 = 786
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be
	if aB == be {
		goto de
	}
	ef = d + -36
	qj = m.G0
	cx = qj - 16
	ia = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if uint32(eg+1) <= uint32(ia) {
		goto df
	}
	ic = 0
dg:
	if ic != 0 {
		goto dh
	}
	id = d + -16
	bf = d + -36
	ql = m.G0
	L = ql - 16
	m.G0 = L
	ie = *(*int32)(unsafe.Add(a, uint32(bf)))
	ei = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(ei) <= uint32(ie) {
		goto di
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	if uint32(aB) <= uint32(cw) {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8+cw))))
	if h9 == 77 {
		ee = d + -16
		goto ad
	}
	if h9 != 109 {
		ee = d + -14
		goto ad
	}
	ee = d + -15
ad:
	if ee-(d+-16) != 2 {
		goto dd
	}
	goto cF
de:
	lx = 0
	oj = b7
	ok = e
	goto N
dj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
df:
	if uint32(ia) <= uint32(eg) {
		goto dj
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(qk+eg))))
	if ib == 84 {
		eh = cx + 14
		goto ae
	}
	if ib != 116 {
		eh = cx + 16
		goto ae
	}
	eh = cx + 15
ae:
	ic = base.B2i32(eh-(cx+14) != 2)
	goto dg
dh:
	aV = h8
	aW = aB
	aX = be
	cj = float64(0)
	ck = e
	cl = b8
	cm = b7
	goto j
dk:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ij != 0 {
		ah = ij
		goto d
	}
	qp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sM = *(*float64)(unsafe.Add(a, uint32(c)+48))
	bg = qq
	aD = qp
	b9 = sM
	ca = b7
	goto cG
di:
	ig = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	if ig != 0 {
		goto dl
	}
	aC = 1
dm:
	ih = 0
	m.StepsLeft = b - 1
	qm = Fn1775(m, aC, aC+(ie-ei), 10, ih, L+12, L)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if qm == ih {
		goto dn
	}
do:
	if aC == ej {
		goto dp
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = qo + (ej - aC)
	sL = *(*float64)(unsafe.Add(a, uint32(L)))
	nY = sL
	ii = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(id)+8)) = ii
	*(*float64)(unsafe.Add(a, uint32(id))) = nY
	m.G0 = L + 16
	goto dk
dl:
	aC = ig + ei
	goto dm
dn:
	m.StepsLeft = b - 1
	qn = Fn1776(m, aC, ej, L)
	a = m.M
	b = m.StepsLeft
	goto do
dp:
	nY = float64(0)
	ii = 786
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	if aD == bh {
		goto ds
	}
	el = d + -36
	qs = m.G0
	cy = qs - 16
	im = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+8))
	if uint32(em+1) <= uint32(im) {
		goto dt
	}
	io = 0
du:
	if io != 0 {
		goto dv
	}
	ip = d + -16
	bi = d + -36
	qu = m.G0
	N = qu - 16
	m.G0 = N
	iq = *(*int32)(unsafe.Add(a, uint32(bi)))
	eo = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(eo) <= uint32(iq) {
		goto dw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	if uint32(aD) <= uint32(bg) {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+32))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik+bg))))
	if il == 87 {
		ek = d + -16
		goto af
	}
	if il != 119 {
		ek = d + -14
		goto af
	}
	ek = d + -15
af:
	if ek-(d+-16) != 2 {
		goto dr
	}
	goto cI
ds:
	lx = 0
	oj = ca
	ok = b9
	goto N
dx:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	if uint32(im) <= uint32(em) {
		goto dx
	}
	qt = *(*int32)(unsafe.Add(a, uint32(el)+4))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(qt+em))))
	if in == 84 {
		en = cy + 14
		goto ag
	}
	if in != 116 {
		en = cy + 16
		goto ag
	}
	en = cy + 15
ag:
	io = base.B2i32(en-(cy+14) != 2)
	goto du
dv:
	aV = ik
	aW = aD
	aX = bh
	cj = float64(0)
	ck = b9
	cl = b8
	cm = ca
	goto j
dy:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if iu != 0 {
		ah = iu
		goto d
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sO = *(*float64)(unsafe.Add(a, uint32(c)+48))
	eq = iv
	bj = qy
	bk = iv + 1
	gV = sO
	gW = b9
	goto cJ
dw:
	ir = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	if ir != 0 {
		goto dz
	}
	aE = 1
dA:
	is = 0
	m.StepsLeft = b - 1
	qv = Fn1775(m, aE, aE+(iq-eo), 10, is, N+12, N)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if qv == is {
		goto dB
	}
dC:
	if aE == ep {
		goto dD
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = qx + (ep - aE)
	sN = *(*float64)(unsafe.Add(a, uint32(N)))
	nZ = sN
	it = 0
dE:
	*(*int32)(unsafe.Add(a, uint32(ip)+8)) = it
	*(*float64)(unsafe.Add(a, uint32(ip))) = nZ
	m.G0 = N + 16
	goto dy
dz:
	aE = ir + eo
	goto dA
dB:
	m.StepsLeft = b - 1
	qw = Fn1776(m, aE, ep, N)
	a = m.M
	b = m.StepsLeft
	goto dC
dD:
	nZ = float64(0)
	it = 786
	goto dE
cK:
	ly = 0
	ol = ca
	om = gW
	on = gV
	goto M
dF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if uint32(iy) <= uint32(et) {
		goto dF
	}
	qB = *(*int32)(unsafe.Add(a, uint32(es)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(qB+et))))
	if iz == 84 {
		eu = cz + 14
		goto ah
	}
	if iz != 116 {
		eu = cz + 16
		goto ah
	}
	eu = cz + 15
ah:
	iA = base.B2i32(eu-(cz+14) != 2)
	goto cM
bU:
	F = a8
	goto bV
bW:
	ew = d + -15
	goto B
bX:
	iB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iB
	qD = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if qD == 43 {
		goto dG
	}
	iC = -1
dH:
	cA = 1
	aq = 2
	iD = iC
	goto bY
dG:
	iC = iB
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	if uint32(l) < uint32(cA|2) {
		goto ai
	}
	if uint32(l) <= uint32(aq) {
		goto a
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(F+aq<<1))))
	if iF == 84 {
		ey = d + -16
		goto aj
	}
	if iF != 116 {
		ey = d + -14
		goto aj
	}
	ey = d + -15
aj:
	if ey-(d+-16) == 2 {
		goto ai
	}
	jE = F
	jF = l
	jG = aq
	oa = e
	goto P
bZ:
	if uint32(l) <= uint32(cA) {
		goto a
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(F+cA<<1))))
	if iE == 80 {
		ex = d + -16
		goto ak
	}
	if iE != 112 {
		ex = d + -14
		goto ak
	}
	ex = d + -15
ak:
	if ex-(d+-16) != 2 {
		goto dI
	}
	goto b0
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	iG = 1
	u = F + aq<<(uint(iG)%32)
	iH = F + l<<(uint(iG)%32)
	iI = 10
	iJ = d + -24
	cB = d + -16
	n0 = float64(0)
	if uint32(iH) <= uint32(u) {
		goto dJ
	}
	bl = u
	dq = n0
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	iK = bm - 48
	iL = 65535
	iM = iK & iL
	if base.B2i32(uint32(iM) < 10)|base.B2i32(uint32((bm&-33-65)&iL) < 26) == 0 {
		goto dL
	}
	if uint32(iM) <= 9 {
		ez = iK
		goto al
	}
	if uint32((bm-65)&65535) <= 25 {
		goto dM
	}
	ez = bm - 87
al:
	iN = ez & 255
	if iI <= iN {
		eB = bl
		dr = dq
		goto am
	}
	n1 = base.F64_add(base.F64_mul(dq, base.F64_convert_i32_u(iI)), base.F64_convert_i32_u(iN))
	eA = bl + 2
	if uint32(eA) < uint32(iH) {
		bl = eA
		dq = n1
		goto dK
	}
	eB = eA
	dr = n1
am:
	*(*int32)(unsafe.Add(a, uint32(iJ))) = eB
	*(*float64)(unsafe.Add(a, uint32(cB))) = dr
	if base.F64_lt(dr, float64(9.007199254740992e+15)) != 0 {
		eC = 1
		goto an
	}
	eC = 0
an:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eC == 0 {
		goto dN
	}
dO:
	if ar == u {
		goto O
	}
	ds = *(*float64)(unsafe.Add(a, uint32(c)+48))
	qL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qM = 31065
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qM)
	iX = 1
	cD = qL + (ar-u)>>(uint(iX)%32)
	bn = cD + iX
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bn) <= uint32(bo) {
		goto dP
	}
dQ:
	cG = cD
	aH = bo
	bq = bn
	cb = ds
	cc = e
dR:
	qU = 27981
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qU)
	if uint32(bq) <= uint32(aH) {
		goto dS
	}
dT:
	bs = cG
	aJ = aH
	cd = cb
	ce = e
dU:
	q3 = 30551
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(q3)
	bt = bs + 1
	if uint32(bt) <= uint32(aJ) {
		goto dV
	}
dW:
	e0 = bs
	bv = aJ
	bw = bt
	gX = cd
	gY = e
dX:
	rb = 25668
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(rb)
	if uint32(bv) < uint32(bw) {
		goto r
	}
	if uint32(bv) <= uint32(e0) {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(jx+e0<<1))))
	if jy == 68 {
		e1 = d + -16
		goto ao
	}
	if jy != 100 {
		e1 = d + -14
		goto ao
	}
	e1 = d + -15
ao:
	if e1-(d+-16) == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bw
	if bv == bw {
		goto dY
	}
	e2 = d + -36
	rc = m.G0
	cJ = rc - 16
	jz = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	if uint32(e3+1) <= uint32(jz) {
		goto dZ
	}
	jB = 0
d0:
	if jB == 0 {
		goto r
	}
	aL = jx
	aM = bv
	aN = bw
	cf = gX
	cg = gY
	ch = cc
	ci = ce
	goto l
d1:
	*(*float64)(unsafe.Add(a, uint32(cB))) = n0
	eC = 1
	goto an
dJ:
	*(*int32)(unsafe.Add(a, uint32(iJ))) = u
	goto d1
dL:
	eB = bl
	dr = dq
	goto am
dM:
	ez = bm - 55
	goto al
dN:
	qF = m.G0
	i = qF - 96
	m.G0 = i
	cC = (ar - u) >> 1
	if u == ar {
		goto ap
	}
	eD = u
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	if qG != 95 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 137438953472
	iP = i + 20
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = iP
	iQ = 0
	if 33 <= uint32(cC) {
		goto d4
	}
	iR = 0
d5:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = iR + cC
	if uint32(u) < uint32(ar) {
		goto d6
	}
	iV = iQ
d7:
	qK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hj = 0
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = hj
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = eG
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = hj
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = hj
	*(*uint16)(unsafe.Add(a, uint32(i)+88)) = uint16(eG)
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = eG
	m.StepsLeft = b - 1
	sP = Fn10893(m, i+56, qK, iV, i+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cB))) = sP
d8:
	iW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iW == iP {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
aq:
	m.G0 = i + 96
	goto dO
d9:
	m.StepsLeft = b - 1
	Fn10874(m, aF, iT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hk
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eH
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hk
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = hk
	*(*uint16)(unsafe.Add(a, uint32(i)+40)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = eH
	m.StepsLeft = b - 1
	sQ = Fn10900(m, i+8, u, cC, i+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cB))) = sQ
	goto aq
d3:
	iO = eD + 2
	if ar != iO {
		eD = iO
		goto d2
	}
	goto ap
d4:
	m.StepsLeft = b - 1
	qH = Fn1773(m, i+8, cC)
	a = m.M
	b = m.StepsLeft
	if qH == 0 {
		goto d8
	}
	qI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iR = qI
	goto d5
d6:
	eE = u
	aF = iQ
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if iS != 95 {
		goto eb
	}
	eF = aF
ec:
	iU = eE + 2
	if uint32(iU) < uint32(ar) {
		eE = iU
		aF = eF
		goto ea
	}
	iV = eF
	goto d7
eb:
	iT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(iT) <= uint32(aF) {
		goto d9
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*uint8)(unsafe.Add(a, uint32(qJ+aF))) = uint8(iS)
	eF = aF + 1
	goto ec
ed:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bn
	if bo == bn {
		goto ee
	}
	eJ = d + -36
	qN = m.G0
	cF = qN - 16
	i0 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	if uint32(eK+1) <= uint32(i0) {
		goto ef
	}
	i2 = 0
eg:
	if i2 != 0 {
		goto eh
	}
	i3 = d + -16
	bp = d + -36
	qP = m.G0
	O = qP - 16
	m.G0 = O
	i4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	eM = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(eM) <= uint32(i4) {
		goto ei
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	if uint32(bo) <= uint32(cD) {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(iY+cD<<1))))
	if iZ == 89 {
		eI = d + -16
		goto ar
	}
	if iZ != 121 {
		eI = d + -14
		goto ar
	}
	eI = d + -15
ar:
	if eI-(d+-16) != 2 {
		goto ed
	}
	goto dQ
ee:
	cE = 0
	c2 = cE
	c3 = cE
	c4 = cE
	dw = e
	dx = e
	dy = e
	dz = ds
	dA = e
	dB = e
	dC = e
	c5 = cE
	goto k
ej:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	if uint32(i0) <= uint32(eK) {
		goto ej
	}
	qO = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(qO+eK<<1))))
	if i1 == 84 {
		eL = cF + 14
		goto as
	}
	if i1 != 116 {
		eL = cF + 16
		goto as
	}
	eL = cF + 15
as:
	i2 = base.B2i32(eL-(cF+14) != 2)
	goto eg
eh:
	jE = iY
	jF = bo
	jG = bn
	oa = ds
	goto P
ek:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if i8 != 0 {
		ah = i8
		goto d
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sS = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cG = i9
	aH = qT
	bq = i9 + 1
	cb = sS
	cc = ds
	goto dR
ei:
	i5 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	if i5 != 0 {
		goto el
	}
	aG = 2
em:
	i6 = 0
	m.StepsLeft = b - 1
	qQ = Fn1771(m, aG, aG+(i4-eM)<<1, 10, i6, O+12, O)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if qQ == i6 {
		goto en
	}
eo:
	if aG == eN {
		goto ep
	}
	qS = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = qS + (eN-aG)>>1
	sR = *(*float64)(unsafe.Add(a, uint32(O)))
	n2 = sR
	i7 = 0
eq:
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = i7
	*(*float64)(unsafe.Add(a, uint32(i3))) = n2
	m.G0 = O + 16
	goto ek
el:
	aG = i5 + eM<<1
	goto em
en:
	m.StepsLeft = b - 1
	qR = Fn1772(m, aG, eN, O)
	a = m.M
	b = m.StepsLeft
	goto eo
ep:
	n2 = float64(0)
	i7 = 786
	goto eq
at:
	jD = jC
	n7 = n5
	n8 = n6
	n9 = float64(0)
	goto Q
er:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	if aH == bq {
		goto es
	}
	eP = d + -36
	qV = m.G0
	cH = qV - 16
	jc = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if uint32(eQ+1) <= uint32(jc) {
		goto et
	}
	je = 0
eu:
	if je != 0 {
		goto ev
	}
	jf = d + -16
	br = d + -36
	qX = m.G0
	P = qX - 16
	m.G0 = P
	jg = *(*int32)(unsafe.Add(a, uint32(br)))
	eS = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(eS) <= uint32(jg) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	if uint32(aH) <= uint32(cG) {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja+cG<<1))))
	if jb == 77 {
		eO = d + -16
		goto au
	}
	if jb != 109 {
		eO = d + -14
		goto au
	}
	eO = d + -15
au:
	if eO-(d+-16) != 2 {
		goto er
	}
	goto dT
es:
	jC = 0
	n5 = cb
	n6 = e
	goto at
ex:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
et:
	if uint32(jc) <= uint32(eQ) {
		goto ex
	}
	qW = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(qW+eQ<<1))))
	if jd == 84 {
		eR = cH + 14
		goto av
	}
	if jd != 116 {
		eR = cH + 16
		goto av
	}
	eR = cH + 15
av:
	je = base.B2i32(eR-(cH+14) != 2)
	goto eu
ev:
	aL = ja
	aM = aH
	aN = bq
	cf = float64(0)
	cg = e
	ch = cc
	ci = cb
	goto l
ey:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if jk != 0 {
		ah = jk
		goto d
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sU = *(*float64)(unsafe.Add(a, uint32(c)+48))
	bs = q2
	aJ = q1
	cd = sU
	ce = cb
	goto dU
ew:
	jh = *(*int32)(unsafe.Add(a, uint32(br)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	if jh != 0 {
		goto ez
	}
	aI = 2
eA:
	ji = 0
	m.StepsLeft = b - 1
	qY = Fn1771(m, aI, aI+(jg-eS)<<1, 10, ji, P+12, P)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if qY == ji {
		goto eB
	}
eC:
	if aI == eT {
		goto eD
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = q0 + (eT-aI)>>1
	sT = *(*float64)(unsafe.Add(a, uint32(P)))
	n3 = sT
	jj = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = jj
	*(*float64)(unsafe.Add(a, uint32(jf))) = n3
	m.G0 = P + 16
	goto ey
ez:
	aI = jh + eS<<1
	goto eA
eB:
	m.StepsLeft = b - 1
	qZ = Fn1772(m, aI, eT, P)
	a = m.M
	b = m.StepsLeft
	goto eC
eD:
	n3 = float64(0)
	jj = 786
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	if aJ == bt {
		goto eG
	}
	eV = d + -36
	q4 = m.G0
	cI = q4 - 16
	jn = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if uint32(eW+1) <= uint32(jn) {
		goto eH
	}
	jp = 0
eI:
	if jp != 0 {
		goto eJ
	}
	jq = d + -16
	bu = d + -36
	q6 = m.G0
	Q = q6 - 16
	m.G0 = Q
	jr = *(*int32)(unsafe.Add(a, uint32(bu)))
	eY = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if uint32(eY) <= uint32(jr) {
		goto eK
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	if uint32(aJ) <= uint32(bs) {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl+bs<<1))))
	if jm == 87 {
		eU = d + -16
		goto aw
	}
	if jm != 119 {
		eU = d + -14
		goto aw
	}
	eU = d + -15
aw:
	if eU-(d+-16) != 2 {
		goto eF
	}
	goto dW
eG:
	jC = 0
	n5 = ce
	n6 = cd
	goto at
eL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	if uint32(jn) <= uint32(eW) {
		goto eL
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(q5+eW<<1))))
	if jo == 84 {
		eX = cI + 14
		goto ax
	}
	if jo != 116 {
		eX = cI + 16
		goto ax
	}
	eX = cI + 15
ax:
	jp = base.B2i32(eX-(cI+14) != 2)
	goto eI
eJ:
	aL = jl
	aM = aJ
	aN = bt
	cf = float64(0)
	cg = cd
	ch = cc
	ci = ce
	goto l
eM:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if jv != 0 {
		ah = jv
		goto d
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sW = *(*float64)(unsafe.Add(a, uint32(c)+48))
	e0 = jw
	bv = ra
	bw = jw + 1
	gX = sW
	gY = cd
	goto dX
eK:
	js = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
	if js != 0 {
		goto eN
	}
	aK = 2
eO:
	jt = 0
	m.StepsLeft = b - 1
	q7 = Fn1771(m, aK, aK+(jr-eY)<<1, 10, jt, Q+12, Q)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if q7 == jt {
		goto eP
	}
eQ:
	if aK == eZ {
		goto eR
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = q9 + (eZ-aK)>>1
	sV = *(*float64)(unsafe.Add(a, uint32(Q)))
	n4 = sV
	ju = 0
eS:
	*(*int32)(unsafe.Add(a, uint32(jq)+8)) = ju
	*(*float64)(unsafe.Add(a, uint32(jq))) = n4
	m.G0 = Q + 16
	goto eM
eN:
	aK = js + eY<<1
	goto eO
eP:
	m.StepsLeft = b - 1
	q8 = Fn1772(m, aK, eZ, Q)
	a = m.M
	b = m.StepsLeft
	goto eQ
eR:
	n4 = float64(0)
	ju = 786
	goto eS
r:
	G = 0
	H = 787
	goto c
dY:
	jD = 0
	n7 = ce
	n8 = gY
	n9 = gX
	goto Q
eT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	if uint32(jz) <= uint32(e3) {
		goto eT
	}
	rd = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(rd+e3<<1))))
	if jA == 84 {
		e4 = cJ + 14
		goto ay
	}
	if jA != 116 {
		e4 = cJ + 16
		goto ay
	}
	e4 = cJ + 15
ay:
	jB = base.B2i32(e4-(cJ+14) != 2)
	goto d0
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if aL != 0 {
		goto eV
	}
	p = 2
eW:
	jI = p + (aM-cK)<<1
	jJ = 10
	jK = d + -24
	cL = d + -16
	ob = float64(0)
	if uint32(jI) <= uint32(p) {
		goto eX
	}
	bx = p
	dt = ob
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	jL = by - 48
	jM = 65535
	jN = jL & jM
	if base.B2i32(uint32(jN) < 10)|base.B2i32(uint32((by&-33-65)&jM) < 26) == 0 {
		goto eZ
	}
	if uint32(jN) <= 9 {
		e7 = jL
		goto az
	}
	if uint32((by-65)&65535) <= 25 {
		goto e0
	}
	e7 = by - 87
az:
	jO = e7 & 255
	if jJ <= jO {
		e9 = bx
		du = dt
		goto aA
	}
	oc = base.F64_add(base.F64_mul(dt, base.F64_convert_i32_u(jJ)), base.F64_convert_i32_u(jO))
	e8 = bx + 2
	if uint32(e8) < uint32(jI) {
		bx = e8
		dt = oc
		goto eY
	}
	e9 = e8
	du = oc
aA:
	*(*int32)(unsafe.Add(a, uint32(jK))) = e9
	*(*float64)(unsafe.Add(a, uint32(cL))) = du
	if base.F64_lt(du, float64(9.007199254740992e+15)) != 0 {
		fa = 1
		goto aB
	}
	fa = 0
aB:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fa == 0 {
		goto e1
	}
e2:
	if as == p {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (as-p)>>1 + cK
	gZ = *(*float64)(unsafe.Add(a, uint32(c)+48))
	aP = d + -24
	aQ = d + -36
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(R) < uint32(bz+2) {
		goto e3
	}
	rl = m.G0
	S = rl - 16
	bA = bz + 1
	if uint32(R) < uint32(bA) {
		goto aC
	}
	if uint32(R) <= uint32(bz) {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(fg+bz<<1))))
	switch jY - 44 {
	case 0:
		goto e4
	default:
	case 2:
		fh = S + 12
		goto aD
	}
	fh = S + 14
aD:
	if fh-(S+12) == 2 {
		goto aC
	}
	if uint32(R) <= uint32(bA) {
		goto s
	}
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(fg+bA<<1))))
	if uint32((rm-48)&65535) < 10 {
		goto e5
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(aP))) = 0
aE:
	ro = 26696
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ro)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cR = cQ + 1
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(cR) <= uint32(cS) {
		goto e6
	}
e7:
	kl = 0
	fE = kl
	cW = cS
	fF = cQ
	cX = cR
	dv = gZ
	g0 = e
	fG = kl
e8:
	rz = 27981
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(rz)
	if uint32(cX) <= uint32(cW) {
		goto e9
	}
fa:
	kS = 0
	ln = kS
	lo = kS
	of = dv
	og = e
fb:
	lp = 787
	fV = 0
	g1 = float64(0)
	rJ = m.G0
	bL = rJ - 16
	rK = 29523
	*(*uint16)(unsafe.Add(a, uint32(bL)+14)) = uint16(rK)
	c1 = d + -36
	fW = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	lq = fW + 1
	lr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(lr) < uint32(lq) {
		fY = J
		goto aF
	}
	if uint32(lr) <= uint32(fW) {
		goto n
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(rL+fW<<1))))
	if ls == 83 {
		fX = bL + 14
		goto aG
	}
	if ls != 115 {
		fX = bL + 16
		goto aG
	}
	fX = bL + 15
aG:
	if fX-(bL+14) == 2 {
		fY = J
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = lq
	fY = 1
aF:
	if fY == 0 {
		b5 = fV
		b6 = lp
		cn = g1
		goto g
	}
	if fE|lo != 0 {
		goto fc
	}
	fZ = 0
	rM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if rM != rN {
		ai = fV
		aj = fZ
		ak = lp
		A = fZ
		au = g1
		av = e
		aw = e
		ax = e
		ay = e
		I = e
		am = e
		al = fZ
		goto f
	}
	rO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if rP != 0 {
		goto fd
	}
	lt = 0
fe:
	c2 = fG
	c3 = ln
	c4 = lt
	dw = ci
	dx = cg
	dy = cf
	dz = ch
	dA = g0
	dB = og
	dC = of
	c5 = 0
	goto k
cj:
	if uint32(aM) <= uint32(aN) {
		goto a
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(aL+aN<<1))))
	if jH == 84 {
		e6 = d + -16
		goto aH
	}
	if jH != 116 {
		e6 = d + -14
		goto aH
	}
	e6 = d + -15
aH:
	if e6-(d+-16) != 2 {
		goto eU
	}
	goto ck
eV:
	p = aL + cK<<1
	goto eW
ff:
	*(*float64)(unsafe.Add(a, uint32(cL))) = ob
	fa = 1
	goto aB
eX:
	*(*int32)(unsafe.Add(a, uint32(jK))) = p
	goto ff
eZ:
	e9 = bx
	du = dt
	goto aA
e0:
	e7 = by - 55
	goto az
e1:
	rf = m.G0
	j = rf - 96
	m.G0 = j
	cM = (as - p) >> 1
	if p == as {
		goto aI
	}
	fb = p
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if rg != 95 {
		goto fh
	}
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 137438953472
	jQ = j + 20
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jQ
	jR = 0
	if 33 <= uint32(cM) {
		goto fi
	}
	jS = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = jS + cM
	if uint32(p) < uint32(as) {
		goto fk
	}
	jW = jR
fl:
	rk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = hl
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = fe
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = hl
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = hl
	*(*uint16)(unsafe.Add(a, uint32(j)+88)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = fe
	m.StepsLeft = b - 1
	sX = Fn10893(m, j+56, rk, jW, j+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cL))) = sX
fm:
	jX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jX == jQ {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
aJ:
	m.G0 = j + 96
	goto e2
fn:
	m.StepsLeft = b - 1
	Fn10874(m, aO, jU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hm
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hm
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = hm
	*(*uint16)(unsafe.Add(a, uint32(j)+40)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ff
	m.StepsLeft = b - 1
	sY = Fn10900(m, j+8, p, cM, j+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cL))) = sY
	goto aJ
fh:
	jP = fb + 2
	if as != jP {
		fb = jP
		goto fg
	}
	goto aI
fi:
	m.StepsLeft = b - 1
	rh = Fn1773(m, j+8, cM)
	a = m.M
	b = m.StepsLeft
	if rh == 0 {
		goto fm
	}
	ri = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jS = ri
	goto fj
fk:
	fc = p
	aO = jR
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(fc))))
	if jT != 95 {
		goto fp
	}
	fd = aO
fq:
	jV = fc + 2
	if uint32(jV) < uint32(as) {
		fc = jV
		aO = fd
		goto fo
	}
	jW = fd
	goto fl
fp:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(jU) <= uint32(aO) {
		goto fn
	}
	rj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(rj+aO))) = uint8(jT)
	fd = aO + 1
	goto fq
e3:
	*(*int64)(unsafe.Add(a, uint32(aP))) = 0
	goto aE
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	switch jY - 44 {
	case 0:
		goto fr
	default:
	case 2:
		fi = S + 14
		goto aK
	}
	fi = S + 16
aK:
	if fi-(S+14) != 2 {
		goto fs
	}
	bB = bz
ft:
	if R == bB {
		goto fu
	}
	j0 = 0
	cN = R - bB
	if uint32(cN) <= uint32(R) {
		goto fv
	}
	j1 = j0
fw:
	j2 = 9
	if uint32(j2) <= uint32(cN) {
		goto fx
	}
	fj = cN
fy:
	fk = 0
	cO = j0
	fl = fg + bB<<1
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == j1 {
		goto s
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	if 9 < uint32((j3-48)&65535) {
		fm = fk
		cP = cO
		goto fA
	}
	j4 = fk*10 + j3&15
	j5 = cO + 1
	if fj != j5 {
		fk = j4
		cO = j5
		fl = fl + 2
		goto fz
	}
	fm = j4
	cP = fj
fA:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cP + bB
	if 8 < uint32(cP) {
		fp = fm
		goto aL
	}
	fn = fm
	bC = cP
fB:
	j6 = (1 - bC) & 7
	if j6 == 0 {
		goto fC
	}
	j7 = bC
	j8 = fn
	j9 = j6
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = 1
	kb = j7 + ka
	kc = j8 * 10
	kd = j9 - ka
	if kd != 0 {
		j7 = kb
		j8 = kc
		j9 = kd
		goto fD
	}
	ke = kb
	fo = kc
fE:
	if uint32(bC-2) < 7 {
		fp = fo
		goto aL
	}
	kf = ke - 9
	kg = fo
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = kg * 100000000
	ki = kf + 8
	if ki != 0 {
		kf = ki
		kg = kh
		goto fF
	}
	fp = kh
aL:
	kj = 0
	*(*uint16)(unsafe.Add(a, uint32(aP)+5)) = uint16(kj)
	rn = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+4)) = uint8(rn)
	*(*int32)(unsafe.Add(a, uint32(aP))) = fp
	*(*uint8)(unsafe.Add(a, uint32(aP)+7)) = uint8(kj)
	goto aE
e4:
	fh = S + 13
	goto aD
fr:
	fi = S + 15
	goto aK
fs:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bA
	bB = bA
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = R
	jZ = 0
	fn = jZ
	bC = jZ
	goto fB
fv:
	j1 = cN
	goto fw
fx:
	fj = j2
	goto fy
fC:
	ke = bC
	fo = fn
	goto fE
aM:
	c2 = lu
	c3 = lv
	c4 = lw
	dw = ci
	dx = cg
	dy = cf
	dz = ch
	dA = oh
	dB = oi
	dC = e
	c5 = 0
	goto k
fG:
	km = 0
	rq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if kn != 0 {
		goto fH
	}
	fr = km
fI:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cR
	if cS == cR {
		goto fJ
	}
	ko = d + -16
	v = d + -36
	rr = m.G0
	T = rr - 16
	m.G0 = T
	kp = *(*int32)(unsafe.Add(a, uint32(v)))
	fs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(fs) <= uint32(kp) {
		goto fK
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	if uint32(cS) <= uint32(cQ) {
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(rp+cQ<<1))))
	if kk == 72 {
		fq = d + -16
		goto aN
	}
	if kk != 104 {
		fq = d + -14
		goto aN
	}
	fq = d + -15
aN:
	if fq-(d+-16) != 2 {
		goto fG
	}
	goto e7
fH:
	fr = rq
	goto fI
fJ:
	lu = fr
	lv = km
	lw = 0
	oh = gZ
	oi = e
	goto aM
fL:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kt != 0 {
		ah = kt
		goto d
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	aS = d + -24
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(U) < uint32(bD+2) {
		goto fM
	}
	rv = m.G0
	V = rv - 16
	bE = bD + 1
	if uint32(U) < uint32(bE) {
		goto aO
	}
	if uint32(U) <= uint32(bD) {
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(fu+bD<<1))))
	switch ku - 44 {
	case 0:
		goto fN
	default:
	case 2:
		fv = V + 12
		goto aP
	}
	fv = V + 14
aP:
	if fv-(V+12) == 2 {
		goto aO
	}
	if uint32(U) <= uint32(bE) {
		goto t
	}
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(fu+bE<<1))))
	if uint32((rw-48)&65535) < 10 {
		goto fO
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
aQ:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ry = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fE = base.B2i32(kn != 0)
	cW = ry
	fF = kQ
	cX = kQ + 1
	dv = s0
	g0 = gZ
	fG = fr
	goto e8
fK:
	kq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
	if kq != 0 {
		goto fP
	}
	aR = 2
fQ:
	kr = 0
	m.StepsLeft = b - 1
	rs = Fn1771(m, aR, aR+(kp-fs)<<1, 10, kr, T+12, T)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if rs == kr {
		goto fR
	}
fS:
	if aR == ft {
		goto fT
	}
	ru = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ru + (ft-aR)>>1
	sZ = *(*float64)(unsafe.Add(a, uint32(T)))
	od = sZ
	ks = 0
fU:
	*(*int32)(unsafe.Add(a, uint32(ko)+8)) = ks
	*(*float64)(unsafe.Add(a, uint32(ko))) = od
	m.G0 = T + 16
	goto fL
fP:
	aR = kq + fs<<1
	goto fQ
fR:
	m.StepsLeft = b - 1
	rt = Fn1772(m, aR, ft, T)
	a = m.M
	b = m.StepsLeft
	goto fS
fT:
	od = float64(0)
	ks = 786
	goto fU
fM:
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	goto aQ
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	switch ku - 44 {
	case 0:
		goto fV
	default:
	case 2:
		fw = V + 14
		goto aR
	}
	fw = V + 16
aR:
	if fw-(V+14) != 2 {
		goto fW
	}
	bF = bD
fX:
	if U == bF {
		goto fY
	}
	kw = 0
	cT = U - bF
	if uint32(cT) <= uint32(U) {
		goto fZ
	}
	kx = kw
f0:
	ky = 9
	if uint32(ky) <= uint32(cT) {
		goto f1
	}
	fx = cT
f2:
	fy = 0
	cU = kw
	fz = fu + bF<<1
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cU == kx {
		goto t
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	if 9 < uint32((kz-48)&65535) {
		fA = fy
		cV = cU
		goto f4
	}
	kA = fy*10 + kz&15
	kB = cU + 1
	if fx != kB {
		fy = kA
		cU = kB
		fz = fz + 2
		goto f3
	}
	fA = kA
	cV = fx
f4:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cV + bF
	if 8 < uint32(cV) {
		fD = fA
		goto aS
	}
	fB = fA
	bG = cV
f5:
	kC = (1 - bG) & 7
	if kC == 0 {
		goto f6
	}
	kD = bG
	kE = fB
	kF = kC
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = 1
	kH = kD + kG
	kI = kE * 10
	kJ = kF - kG
	if kJ != 0 {
		kD = kH
		kE = kI
		kF = kJ
		goto f7
	}
	kK = kH
	fC = kI
f8:
	if uint32(bG-2) < 7 {
		fD = fC
		goto aS
	}
	kL = kK - 9
	kM = fC
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = kM * 100000000
	kO = kL + 8
	if kO != 0 {
		kL = kO
		kM = kN
		goto f9
	}
	fD = kN
aS:
	kP = 0
	*(*uint16)(unsafe.Add(a, uint32(aS)+5)) = uint16(kP)
	rx = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+4)) = uint8(rx)
	*(*int32)(unsafe.Add(a, uint32(aS))) = fD
	*(*uint8)(unsafe.Add(a, uint32(aS)+7)) = uint8(kP)
	goto aQ
fN:
	fv = V + 13
	goto aP
fV:
	fw = V + 15
	goto aR
fW:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bE
	bF = bE
	goto fX
fY:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	kv = 0
	fB = kv
	bG = kv
	goto f5
fZ:
	kx = cT
	goto f0
f1:
	fx = ky
	goto f2
f6:
	kK = bG
	fC = fB
	goto f8
ga:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cX
	if fE != 0 {
		goto gb
	}
	kT = 0
	rB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if kU != 0 {
		goto gc
	}
	fI = kT
gd:
	if cW == cX {
		goto ge
	}
	kV = d + -16
	w = d + -36
	rC = m.G0
	W = rC - 16
	m.G0 = W
	kW = *(*int32)(unsafe.Add(a, uint32(w)))
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(fJ) <= uint32(kW) {
		goto gf
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	if uint32(cW) <= uint32(fF) {
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(rA+fF<<1))))
	if kR == 77 {
		fH = d + -16
		goto aT
	}
	if kR != 109 {
		fH = d + -14
		goto aT
	}
	fH = d + -15
aT:
	if fH-(d+-16) != 2 {
		goto ga
	}
	goto fa
gb:
	di = 788
	goto i
gc:
	fI = rB
	goto gd
ge:
	lu = fG
	lv = fI
	lw = kT
	oh = g0
	oi = dv
	goto aM
gg:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if k0 != 0 {
		di = k0
		goto i
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	aU = d + -24
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(X) < uint32(bH+2) {
		goto gh
	}
	rG = m.G0
	Y = rG - 16
	bI = bH + 1
	if uint32(X) < uint32(bI) {
		goto aU
	}
	if uint32(X) <= uint32(bH) {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(fL+bH<<1))))
	switch k1 - 44 {
	case 0:
		goto gi
	default:
	case 2:
		fM = Y + 12
		goto aV
	}
	fM = Y + 14
aV:
	if fM-(Y+12) == 2 {
		goto aU
	}
	if uint32(X) <= uint32(bI) {
		goto u
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(fL+bI<<1))))
	if uint32((rH-48)&65535) < 10 {
		goto gj
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(aU))) = 0
aW:
	ln = fI
	lo = base.B2i32(kU != 0)
	of = s2
	og = dv
	goto fb
gf:
	kX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	if kX != 0 {
		goto gk
	}
	aT = 2
gl:
	kY = 0
	m.StepsLeft = b - 1
	rD = Fn1771(m, aT, aT+(kW-fJ)<<1, 10, kY, W+12, W)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if rD == kY {
		goto gm
	}
gn:
	if aT == fK {
		goto gp
	}
	rF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = rF + (fK-aT)>>1
	s1 = *(*float64)(unsafe.Add(a, uint32(W)))
	oe = s1
	kZ = 0
gq:
	*(*int32)(unsafe.Add(a, uint32(kV)+8)) = kZ
	*(*float64)(unsafe.Add(a, uint32(kV))) = oe
	m.G0 = W + 16
	goto gg
gk:
	aT = kX + fJ<<1
	goto gl
gm:
	m.StepsLeft = b - 1
	rE = Fn1772(m, aT, fK, W)
	a = m.M
	b = m.StepsLeft
	goto gn
gp:
	oe = float64(0)
	kZ = 786
	goto gq
gh:
	*(*int64)(unsafe.Add(a, uint32(aU))) = 0
	goto aW
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	switch k1 - 44 {
	case 0:
		goto gr
	default:
	case 2:
		fN = Y + 14
		goto aX
	}
	fN = Y + 16
aX:
	if fN-(Y+14) != 2 {
		goto gs
	}
	bJ = bH
gt:
	if X == bJ {
		goto gu
	}
	k3 = 0
	cY = X - bJ
	if uint32(cY) <= uint32(X) {
		goto gv
	}
	k4 = k3
gw:
	k5 = 9
	if uint32(k5) <= uint32(cY) {
		goto gx
	}
	fO = cY
gy:
	fP = 0
	cZ = k3
	fQ = fL + bJ<<1
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cZ == k4 {
		goto u
	}
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
	if 9 < uint32((k6-48)&65535) {
		fR = fP
		c0 = cZ
		goto gA
	}
	k7 = fP*10 + k6&15
	k8 = cZ + 1
	if fO != k8 {
		fP = k7
		cZ = k8
		fQ = fQ + 2
		goto gz
	}
	fR = k7
	c0 = fO
gA:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c0 + bJ
	if 8 < uint32(c0) {
		fU = fR
		goto aY
	}
	fS = fR
	bK = c0
gB:
	k9 = (1 - bK) & 7
	if k9 == 0 {
		goto gC
	}
	la = bK
	lb = fS
	lc = k9
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = 1
	le = la + ld
	lf = lb * 10
	lg = lc - ld
	if lg != 0 {
		la = le
		lb = lf
		lc = lg
		goto gD
	}
	lh = le
	fT = lf
gE:
	if uint32(bK-2) < 7 {
		fU = fT
		goto aY
	}
	li = lh - 9
	lj = fT
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = lj * 100000000
	ll = li + 8
	if ll != 0 {
		li = ll
		lj = lk
		goto gF
	}
	fU = lk
aY:
	lm = 0
	*(*uint16)(unsafe.Add(a, uint32(aU)+5)) = uint16(lm)
	rI = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+4)) = uint8(rI)
	*(*int32)(unsafe.Add(a, uint32(aU))) = fU
	*(*uint8)(unsafe.Add(a, uint32(aU)+7)) = uint8(lm)
	goto aW
gi:
	fM = Y + 13
	goto aV
gr:
	fN = Y + 15
	goto aX
gs:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bI
	bJ = bI
	goto gt
gu:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = X
	k2 = 0
	fS = k2
	bK = k2
	goto gB
gv:
	k4 = cY
	goto gw
gx:
	fO = k5
	goto gy
gC:
	lh = bK
	fT = fS
	goto gE
fc:
	b5 = fV
	b6 = 789
	cn = g1
	goto g
fd:
	lt = rO
	goto fe
gG:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if aV != 0 {
		goto gH
	}
	q = 1
gI:
	f1 = q + (aW - c6)
	lH = 10
	lI = d + -24
	c7 = d + -16
	ot = float64(0)
	if uint32(f1) <= uint32(q) {
		goto gJ
	}
	bM = q
	dD = ot
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	f2 = bN - 48
	f3 = 255
	rR = base.B2i32(uint32(f2&f3) < 10)
	if rR|base.B2i32(uint32((bN&-33-65)&f3) < 26) == 0 {
		goto gL
	}
	if uint32(f2&f3) < 10 {
		f4 = f2
		goto aZ
	}
	if uint32((bN-65)&255) <= 25 {
		goto gM
	}
	f4 = bN - 87
aZ:
	lJ = f4 & 255
	if lH <= lJ {
		f5 = bM
		dE = dD
		goto a0
	}
	ou = base.F64_add(base.F64_mul(dD, base.F64_convert_i32_u(lH)), base.F64_convert_i32_u(lJ))
	lK = bM + 1
	if lK != f1 {
		bM = lK
		dD = ou
		goto gK
	}
	f5 = f1
	dE = ou
a0:
	*(*int32)(unsafe.Add(a, uint32(lI))) = f5
	*(*float64)(unsafe.Add(a, uint32(c7))) = dE
	if base.F64_lt(dE, float64(9.007199254740992e+15)) != 0 {
		f6 = 1
		goto a1
	}
	f6 = 0
a1:
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f6 == 0 {
		goto gN
	}
gO:
	if at == q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c6 - q + at
	g2 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	aZ = d + -24
	a0 = d + -36
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	bO = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(Z) < uint32(bO+2) {
		goto gP
	}
	rY = m.G0
	aa = rY - 16
	bP = bO + 1
	if uint32(Z) < uint32(bP) {
		goto a2
	}
	if uint32(Z) <= uint32(bO) {
		goto v
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(gc+bO))))
	switch lU - 44 {
	case 0:
		goto gQ
	default:
	case 2:
		gd = aa + 12
		goto a3
	}
	gd = aa + 14
a3:
	if gd-(aa+12) == 2 {
		goto a2
	}
	if uint32(Z) <= uint32(bP) {
		goto v
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+gc))))
	if uint32((rZ-48)&255) < 10 {
		goto gR
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
a4:
	r2 = 26696
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(r2)
	db = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dc = db + 1
	dd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(dc) <= uint32(dd) {
		goto gS
	}
gT:
	mk = 0
	gz = mk
	dg = dd
	gA = db
	dh = dc
	dF = g2
	g3 = e
	gB = mk
gU:
	se = 27981
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(se)
	if uint32(dh) <= uint32(dg) {
		goto gV
	}
gW:
	mR = 0
	nm = mR
	nn = mR
	oy = dF
	oz = e
	goto E
ch:
	if uint32(aW) <= uint32(aX) {
		goto a
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aV+aX))))
	if lG == 84 {
		f0 = d + -16
		goto a5
	}
	if lG != 116 {
		f0 = d + -14
		goto a5
	}
	f0 = d + -15
a5:
	if f0-(d+-16) != 2 {
		goto gG
	}
	goto ci
gH:
	q = aV + c6
	goto gI
gX:
	*(*float64)(unsafe.Add(a, uint32(c7))) = ot
	f6 = 1
	goto a1
gJ:
	*(*int32)(unsafe.Add(a, uint32(lI))) = q
	goto gX
gL:
	f5 = bM
	dE = dD
	goto a0
gM:
	f4 = bN - 55
	goto aZ
gN:
	rS = m.G0
	k = rS - 96
	m.G0 = k
	c8 = at - q
	if q == at {
		goto a6
	}
	f7 = q
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if rT != 95 {
		goto gZ
	}
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 137438953472
	lM = k + 20
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = lM
	lN = 0
	if 33 <= uint32(c8) {
		goto g0
	}
	lO = 0
g1:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = lO + c8
	if uint32(q) < uint32(at) {
		goto g2
	}
	lS = lN
g3:
	rX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = hn
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = ga
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = hn
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = hn
	*(*uint16)(unsafe.Add(a, uint32(k)+88)) = uint16(ga)
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = ga
	m.StepsLeft = b - 1
	s3 = Fn10893(m, k+56, rX, lS, k+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c7))) = s3
g4:
	lT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lT == lM {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1062(m, lT)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = k + 96
	goto gO
g5:
	m.StepsLeft = b - 1
	Fn10874(m, aY, lQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ho = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ho
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gb
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ho
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ho
	*(*uint16)(unsafe.Add(a, uint32(k)+40)) = uint16(gb)
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = gb
	m.StepsLeft = b - 1
	s4 = Fn10893(m, k+8, q, c8, k+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c7))) = s4
	goto a7
gZ:
	lL = f7 + 1
	if at != lL {
		f7 = lL
		goto gY
	}
	goto a6
g0:
	m.StepsLeft = b - 1
	rU = Fn1773(m, k+8, c8)
	a = m.M
	b = m.StepsLeft
	if rU == 0 {
		goto g4
	}
	rV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	lO = rV
	goto g1
g2:
	f8 = q
	aY = lN
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	if lP != 95 {
		goto g7
	}
	f9 = aY
g8:
	lR = f8 + 1
	if lR != at {
		f8 = lR
		aY = f9
		goto g6
	}
	lS = f9
	goto g3
g7:
	lQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(lQ) <= uint32(aY) {
		goto g5
	}
	rW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*uint8)(unsafe.Add(a, uint32(rW+aY))) = uint8(lP)
	f9 = aY + 1
	goto g8
gP:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	goto a4
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	switch lU - 44 {
	case 0:
		goto g9
	default:
	case 2:
		ge = aa + 14
		goto a8
	}
	ge = aa + 16
a8:
	if ge-(aa+14) != 2 {
		goto ha
	}
	bQ = bO
hb:
	if Z == bQ {
		goto hc
	}
	lW = 0
	c9 = Z - bQ
	if uint32(c9) <= uint32(Z) {
		goto hd
	}
	lX = lW
he:
	lY = 9
	if uint32(lY) <= uint32(c9) {
		goto hf
	}
	gf = c9
hg:
	bR = lW
	gg = 0
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR == lX {
		goto v
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(bR+(bQ+gc)))))
	lZ = (r0 - 48) & 255
	if 9 < uint32(lZ) {
		da = bR
		gh = gg
		goto hi
	}
	l3 = gg*10 + lZ
	l4 = bR + 1
	if gf != l4 {
		bR = l4
		gg = l3
		goto hh
	}
	da = gf
	gh = l3
hi:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = da + bQ
	if 8 < uint32(da) {
		gk = gh
		goto a9
	}
	bS = da
	gi = gh
hj:
	l5 = (1 - bS) & 7
	if l5 == 0 {
		goto hk
	}
	l6 = bS
	l7 = gi
	l8 = l5
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = 1
	ma = l6 + l9
	mb = l7 * 10
	mc = l8 - l9
	if mc != 0 {
		l6 = ma
		l7 = mb
		l8 = mc
		goto hl
	}
	md = ma
	gj = mb
hm:
	if uint32(bS-2) < 7 {
		gk = gj
		goto a9
	}
	me = md - 9
	mf = gj
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = mf * 100000000
	mh = me + 8
	if mh != 0 {
		me = mh
		mf = mg
		goto hn
	}
	gk = mg
a9:
	mi = 0
	*(*uint16)(unsafe.Add(a, uint32(aZ)+5)) = uint16(mi)
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+4)) = uint8(r1)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gk
	*(*uint8)(unsafe.Add(a, uint32(aZ)+7)) = uint8(mi)
	goto a4
gQ:
	gd = aa + 13
	goto a3
g9:
	ge = aa + 15
	goto a8
ha:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bP
	bQ = bP
	goto hb
hc:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = Z
	lV = 0
	bS = lV
	gi = lV
	goto hj
hd:
	lX = c9
	goto he
hf:
	gf = lY
	goto hg
hk:
	md = bS
	gj = gi
	goto hm
ho:
	ml = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if mm != 0 {
		goto hp
	}
	gm = ml
hq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dc
	if dd == dc {
		goto hr
	}
	mn = d + -16
	x = d + -36
	r5 = m.G0
	ab = r5 - 16
	m.G0 = ab
	mo = *(*int32)(unsafe.Add(a, uint32(x)))
	gn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(gn) <= uint32(mo) {
		goto hs
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	if uint32(dd) <= uint32(db) {
		goto a
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(r3+db))))
	if mj == 72 {
		gl = d + -16
		goto ba
	}
	if mj != 104 {
		gl = d + -14
		goto ba
	}
	gl = d + -15
ba:
	if gl-(d+-16) != 2 {
		goto ho
	}
	goto gT
hp:
	gm = r4
	goto hq
hr:
	nu = gm
	nv = ml
	nw = 0
	oA = g2
	oB = e
	goto D
ht:
	ms = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ms != 0 {
		ah = ms
		goto d
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	a2 = d + -24
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(ac) < uint32(bT+2) {
		goto hu
	}
	r9 = m.G0
	ad = r9 - 16
	bU = bT + 1
	if uint32(ac) < uint32(bU) {
		goto bb
	}
	if uint32(ac) <= uint32(bT) {
		goto w
	}
	gq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(gq+bT))))
	switch mt - 44 {
	case 0:
		goto hv
	default:
	case 2:
		gr = ad + 12
		goto bc
	}
	gr = ad + 14
bc:
	if gr-(ad+12) == 2 {
		goto bb
	}
	if uint32(ac) <= uint32(bU) {
		goto w
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bU+gq))))
	if uint32((sa-48)&255) < 10 {
		goto hw
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
bd:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gz = base.B2i32(mm != 0)
	dg = sd
	gA = mP
	dh = mP + 1
	dF = s6
	g3 = g2
	gB = gm
	goto gU
hs:
	mp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	if mp != 0 {
		goto hx
	}
	a1 = 1
hy:
	mq = 0
	m.StepsLeft = b - 1
	r6 = Fn1775(m, a1, a1+(mo-gn), 10, mq, ab+12, ab)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if r6 == mq {
		goto hz
	}
hA:
	if a1 == gp {
		goto hB
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r8 + (gp - a1)
	s5 = *(*float64)(unsafe.Add(a, uint32(ab)))
	ov = s5
	mr = 0
hC:
	*(*int32)(unsafe.Add(a, uint32(mn)+8)) = mr
	*(*float64)(unsafe.Add(a, uint32(mn))) = ov
	m.G0 = ab + 16
	goto ht
hx:
	a1 = mp + gn
	goto hy
hz:
	m.StepsLeft = b - 1
	r7 = Fn1776(m, a1, gp, ab)
	a = m.M
	b = m.StepsLeft
	goto hA
hB:
	ov = float64(0)
	mr = 786
	goto hC
hu:
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	goto bd
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	switch mt - 44 {
	case 0:
		goto hD
	default:
	case 2:
		gs = ad + 14
		goto be
	}
	gs = ad + 16
be:
	if gs-(ad+14) != 2 {
		goto hE
	}
	bV = bT
hF:
	if ac == bV {
		goto hG
	}
	mv = 0
	de = ac - bV
	if uint32(de) <= uint32(ac) {
		goto hH
	}
	mw = mv
hI:
	mx = 9
	if uint32(mx) <= uint32(de) {
		goto hJ
	}
	gt = de
hK:
	bW = mv
	gu = 0
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == mw {
		goto w
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bW+(bV+gq)))))
	my = (sb - 48) & 255
	if 9 < uint32(my) {
		df = bW
		gv = gu
		goto hM
	}
	mz = gu*10 + my
	mA = bW + 1
	if gt != mA {
		bW = mA
		gu = mz
		goto hL
	}
	df = gt
	gv = mz
hM:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = df + bV
	if 8 < uint32(df) {
		gy = gv
		goto bf
	}
	bX = df
	gw = gv
hN:
	mB = (1 - bX) & 7
	if mB == 0 {
		goto hO
	}
	mC = bX
	mD = gw
	mE = mB
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = 1
	mG = mC + mF
	mH = mD * 10
	mI = mE - mF
	if mI != 0 {
		mC = mG
		mD = mH
		mE = mI
		goto hP
	}
	mJ = mG
	gx = mH
hQ:
	if uint32(bX-2) < 7 {
		gy = gx
		goto bf
	}
	mK = mJ - 9
	mL = gx
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = mL * 100000000
	mN = mK + 8
	if mN != 0 {
		mK = mN
		mL = mM
		goto hR
	}
	gy = mM
bf:
	mO = 0
	*(*uint16)(unsafe.Add(a, uint32(a2)+5)) = uint16(mO)
	sc = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+4)) = uint8(sc)
	*(*int32)(unsafe.Add(a, uint32(a2))) = gy
	*(*uint8)(unsafe.Add(a, uint32(a2)+7)) = uint8(mO)
	goto bd
hv:
	gr = ad + 13
	goto bc
hD:
	gs = ad + 15
	goto be
hE:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bU
	bV = bU
	goto hF
hG:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ac
	mu = 0
	bX = mu
	gw = mu
	goto hN
hH:
	mw = de
	goto hI
hJ:
	gt = mx
	goto hK
hO:
	mJ = bX
	gx = gw
	goto hQ
hS:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dh
	if gz != 0 {
		goto hT
	}
	mS = 0
	sg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if mT != 0 {
		goto hU
	}
	gD = mS
hV:
	if dg == dh {
		goto hW
	}
	mU = d + -16
	bY = d + -36
	sh = m.G0
	ae = sh - 16
	m.G0 = ae
	mV = *(*int32)(unsafe.Add(a, uint32(bY)))
	gE = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if uint32(gE) <= uint32(mV) {
		goto hX
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	if uint32(dg) <= uint32(gA) {
		goto a
	}
	sf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(sf+gA))))
	if mQ == 77 {
		gC = d + -16
		goto bg
	}
	if mQ != 109 {
		gC = d + -14
		goto bg
	}
	gC = d + -15
bg:
	if gC-(d+-16) != 2 {
		goto hS
	}
	goto gW
hT:
	di = 788
	goto i
hU:
	gD = sg
	goto hV
hW:
	nu = gB
	nv = gD
	nw = mS
	oA = g3
	oB = dF
	goto D
hY:
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if mZ == 0 {
		goto cd
	}
	di = mZ
	goto i
hX:
	mW = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 0
	if mW != 0 {
		goto hZ
	}
	a3 = 1
h0:
	mX = 0
	m.StepsLeft = b - 1
	si = Fn1775(m, a3, a3+(mV-gE), 10, mX, ae+12, ae)
	a = m.M
	b = m.StepsLeft
	gF = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if si == mX {
		goto h1
	}
h2:
	if a3 == gF {
		goto h3
	}
	sk = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = sk + (gF - a3)
	s7 = *(*float64)(unsafe.Add(a, uint32(ae)))
	ow = s7
	mY = 0
h4:
	*(*int32)(unsafe.Add(a, uint32(mU)+8)) = mY
	*(*float64)(unsafe.Add(a, uint32(mU))) = ow
	m.G0 = ae + 16
	goto hY
hZ:
	a3 = mW + gE
	goto h0
h1:
	m.StepsLeft = b - 1
	sj = Fn1776(m, a3, gF, ae)
	a = m.M
	b = m.StepsLeft
	goto h2
h3:
	ow = float64(0)
	mY = 786
	goto h4
ce:
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	goto J
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	switch m0 - 44 {
	case 0:
		goto h5
	default:
	case 2:
		gI = ag + 14
		goto bh
	}
	gI = ag + 16
bh:
	if gI-(ag+14) != 2 {
		goto h6
	}
	b1 = bZ
h7:
	if af == b1 {
		goto h8
	}
	m2 = 0
	dj = af - b1
	if uint32(dj) <= uint32(af) {
		goto h9
	}
	m3 = m2
ia:
	m4 = 9
	if uint32(m4) <= uint32(dj) {
		goto ib
	}
	gJ = dj
ic:
	b2 = m2
	gK = 0
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == m3 {
		goto p
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(b2+(b1+gG)))))
	m5 = (sn - 48) & 255
	if 9 < uint32(m5) {
		dk = b2
		gL = gK
		goto ie
	}
	m6 = gK*10 + m5
	m7 = b2 + 1
	if gJ != m7 {
		b2 = m7
		gK = m6
		goto id
	}
	dk = gJ
	gL = m6
ie:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dk + b1
	if 8 < uint32(dk) {
		gO = gL
		goto bi
	}
	b3 = dk
	gM = gL
ig:
	m8 = (1 - b3) & 7
	if m8 == 0 {
		goto ih
	}
	m9 = b3
	na = gM
	nb = m8
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = 1
	nd = m9 + nc
	ne = na * 10
	nf = nb - nc
	if nf != 0 {
		m9 = nd
		na = ne
		nb = nf
		goto ii
	}
	ng = nd
	gN = ne
ij:
	if uint32(b3-2) < 7 {
		gO = gN
		goto bi
	}
	nh = ng - 9
	ni = gN
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = ni * 100000000
	nk = nh + 8
	if nk != 0 {
		nh = nk
		ni = nj
		goto ik
	}
	gO = nj
bi:
	nl = 0
	*(*uint16)(unsafe.Add(a, uint32(a4)+5)) = uint16(nl)
	so = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+4)) = uint8(so)
	*(*int32)(unsafe.Add(a, uint32(a4))) = gO
	*(*uint8)(unsafe.Add(a, uint32(a4)+7)) = uint8(nl)
	goto J
cf:
	gH = ag + 13
	goto I
h5:
	gI = ag + 15
	goto bh
h6:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = b0
	b1 = b0
	goto h7
h8:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = af
	m1 = 0
	b3 = m1
	gM = m1
	goto ig
h9:
	m3 = dj
	goto ia
ib:
	gJ = m4
	goto ic
ih:
	ng = b3
	gN = gM
	goto ij
ca:
	b5 = gP
	b6 = 789
	cn = g4
	goto g
cb:
	nt = su
	goto cc
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8472884
	m.StepsLeft = b - 1
	Fn11038(m, l0, ak, c, 1)
	a = m.M
	b = m.StepsLeft
	nH = 0
	goto b9
b4:
	oI = 60
	oJ = base.I64_extend_i32_s(ai) * oI
	dL = 1000000000
	oK = base.I64_div_s(oJ, dL)
	dM = (oJ - oK*dL) * oI
	oL = base.I64_div_s(dM, dL)
	sw = base.I32_div_s(base.I32_wrap_i64(dM-oL*dL), int32(1000000))
	s9 = base.I64_rem_s(dM, int64(1000000))
	sx = base.I32_div_s(base.I32_wrap_i64(s9), int32(1000))
	ta = base.I64_rem_s(dM, int64(1000))
	dG = base.F64_convert_i32_s(sx)
	dH = base.F64_convert_i32_s(sw)
	dI = base.F64_convert_i64_s(oK)
	dJ = base.F64_convert_i64_s(oL)
	dK = base.F64_convert_i64_s(ta)
	goto o
b5:
	dN = base.I64_extend_i32_s(aj) * 60
	oM = 1000000000
	oN = base.I64_div_s(dN, oM)
	sy = base.I32_div_s(base.I32_wrap_i64(dN-oN*oM), int32(1000000))
	tb = base.I64_rem_s(dN, int64(1000000))
	sz = base.I32_div_s(base.I32_wrap_i64(tb), int32(1000))
	tc = base.I64_rem_s(dN, int64(1000))
	dG = base.F64_convert_i32_s(sz)
	dH = base.F64_convert_i32_s(sy)
	dI = I
	dJ = base.F64_convert_i64_s(oN)
	dK = base.F64_convert_i64_s(tc)
	goto o
b6:
	g5 = float64(0)
	dG = g5
	dH = g5
	dI = I
	dJ = am
	dK = g5
	goto o
b7:
	nG = nF
	goto b8
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, jV, l, jW, bN, fm, fn, bj, bO, B, v, jX, e, fo, bP, jY int32
	var fp, dI, fq, bQ, fr, fs, jZ, j0, ft, bR, j1, fu, dJ, fv, bS, fw int32
	var fx, j2, j3, fy, j4, g, j5, Q, aT, bT, fz, fA, dK, fB, dL, bU int32
	var fC, dM, j6, fD, dN, fE, aG, bV, dO, fF, fG, fH, j7, j8, fI, fJ int32
	var a3, fK, bW, dP, fL, fM, fN, j9, fO, fP, fQ, bk, fR, ka, fS, an int32
	var a4, kb, R, aU, bX, fT, fU, dQ, fV, dR, bY, fW, dS, kc, fX, dT int32
	var fY, aH, bZ, dU, fZ, f0, f1, kd, ke, f2, f3, a5, f4, b0, dV, f5 int32
	var f6, f7, kf, f8, f9, ga, bl, gb, kg, gc, ao, a6, gd, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, S, aV, b1, ge, gf, dW, gg, dX int32
	var b2, gh, dY, ks, gi, dZ, gj, aI, b3, d0, gk, gl, gm, kt, ku, gn int32
	var gp, a7, gq, b4, d1, gr, gs, gt, kv, gu, gv, gw, bm, gx, kw, gy int32
	var ap, bn, kx, T, aW, b5, gz, gA, d2, gB, d3, b6, gC, d4, ky, gD int32
	var d5, gE, aJ, b7, d6, gF, gG, gH, kz, kA, gI, gJ, a8, gK, b8, d7 int32
	var gL, gM, gN, kB, gO, gP, gQ, bo, gR, kC, gS, aq, bp, gT, bq, br int32
	var d8, b9, ca, d9, gU, gV, gW, gX, ea, gY, gZ, cb, cc, cd, ce, cf int32
	var cg, ch, ci, g0, g1, g2, aK, eb, g3, g4, g5, cj, g6, C, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, ck, hl, cl, cm int32
	var kD, hm, kE, ec, kF, hn, kG, ho, ed, hp, hq, hr, ee, ef, hs, kH int32
	var ht, hu, hv, bs, bt, aX, n, p, U, V, d, c, hw, q, cn, ar int32
	var h, r, as, s, at, au, W, aL, w, X, Y, Z, aa, ab, av, aM int32
	var aN, aw, ac, ad, x, bu, kI, i, bv, f, co, kJ, hx, hy, kK, cp int32
	var kL, kM, hz, hA, bw, aO, kN, kO, kP, D, bx, a9, eg, ae, kQ, eh int32
	var by, hB, kR, hC, kS, kT, ei, kU, kV, kW, kX, kY, hD, hE, kZ, k0 int32
	var k1, k2, hF, k3, k4, hG, k5, cq, k6, hH, aY, k7, ej, k8, hI, k9 int32
	var cr, la, lb, hJ, hK, bz, aP, lc, ld, le, hL, lf, ek, lg, hM, hN int32
	var lh, bA, li, hO, lj, el, lk, hP, ll, cs, lm, ln, hQ, hR, bB, aQ int32
	var lo, lp, lq, hS, lr, em, ls, hT, hU, lt, aZ, lu, hV, lv, en, lw int32
	var hW, lx, ct, ly, lz, hX, hY, bC, aR, lA, hZ, lB, lC, h0, lD, eo int32
	var lE, h1, h2, lF, a0, lG, h3, lH, h4, ep, lI, h5, ba, lJ, h6, t int32
	var lK, h7, eq, bD, lL, lM, h8, cu, cv, cw, lN, h9, ia, cx, H, E int32
	var ib, ic, er, id, es, lO, lP, et, lQ, ie, eu, ig, ev, lR, lS, lT int32
	var ih, cy, ii, cz, ij, cA, ik, cB, il, cC, im, cD, in, cE, io, cF int32
	var ip, lU, I, j, iq, lV, af, lW, ew, ir, is, it, lX, lY, lZ, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, o, me, ax, k, bb, cG, mf, cH int32
	var mg, mh, bE, mi, mj, mk, ml, mm, mn, mo, mp, mq, J, ex, iu, ey int32
	var F, iv, iw, mr, ix, iy, ms, iz, u, iA, iB, iC, ez, eA, iD, mt int32
	var iE, iF, iG, iH, iI, iJ, iK, ag, ah, iL, mu, iM, mv, iN, mw, iO int32
	var mx, cI, my, mz, mA, mB, iP, mC, iQ, iR, mD, iS, bc, bd, ay, iT int32
	var cJ, mE, iU, eB, iV, cK, iW, iX, mF, mG, iY, cL, mH, iZ, eC, i0 int32
	var cM, i1, i2, mI, mJ, i3, cN, mK, i4, eD, i5, cO, i6, i7, mL, mM int32
	var i8, mN, bF, mO, i9, mP, be, cP, ja, jb, jc, jd, je, jf, mQ, jg int32
	var jh, ji, y, z, ai, K, L, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, jj, cQ, jk, jl, bG, jm, jn, cR, jo, mR, jp int32
	var jq, jr, e8, e9, mS, js, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, jt, ju, dn, do, az, aS, aj, a1, ak, N, fa int32
	var bH, bf, al, dp, A, dq, G, a2, bg, dr, ds, dt, du, dv, dw, fb int32
	var bI, dx, dy, O, dz, dA, mT, fc, mU, dB, dC, dD, fd, dE, jv, jw int32
	var dF, jx, jy, dG, dH, jz, mV, jA, mW, fe, mX, mY, jB, jC, jD, jE int32
	var jF, jG, ff, fg, jH, mZ, jI, jJ, jK, fh, jL, aA, jM, jN, jO, aB int32
	var aC, aD, aE, aF, jP, P, jQ, fi, fj, fk, jR, fl, m0, jS, m1, jT int32
	var m2, jU, bJ, bK, bL, bM, bh, bi int32
	var m3, m4, m5, m6, m7 int64
	_, _, _, _, _, _, _, _ = j5, kb, kr, kx, kI, kU, kX, lN
	am = 0
	jV = m.G0
	l = jV - 192
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = am
	if l4 == am {
		bh = l
		bi = am
		goto p
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jW {
		bh = l
		bi = am
		goto p
	}
	bN = 1
	if l3 != 0 {
		goto ao
	}
	fm = bN
ap:
	fn = 0
	if base.B2i32(fm == fn)|base.B2i32(l3 < fn) != 0 {
		bJ = l4
		bK = l
		bL = bN
		bM = am
		goto t
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = bj
	bO = l + 120
	m.StepsLeft = b - 1
	B = Fn8848(m, bj, 8496161, l1, bj, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn8850(m, B, 25542960, bj, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jX = Fn8849(m, v, 25542981, l+60, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn8849(m, v, 25542991, l+56, bO)
	a = m.M
	b = m.StepsLeft
	if v == bj {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fo != 0 {
		goto aq
	}
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fq = 0
	if base.B2i32(dI == fq)|base.B2i32(dI == 25542640) == fq {
		goto as
	}
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fr = 0
	if base.B2i32(bQ == 25542640)|base.B2i32(bQ == fr)|base.B2i32(bQ == v+20) == fr {
		goto au
	}
av:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = fs
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fs
	jZ = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if base.B2i32(v == 25542640)|base.B2i32(jZ != 19700503) != 0 {
		goto F
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if j0 != 19641227 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
F:
	if B == 0 {
		goto G
	}
	ft = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ft != 0 {
		goto aw
	}
ax:
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fv = 0
	if base.B2i32(dJ == fv)|base.B2i32(dJ == 25542640) == fv {
		goto ay
	}
az:
	bS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fw = 0
	if base.B2i32(bS == 25542640)|base.B2i32(bS == fw)|base.B2i32(bS == B+20) == fw {
		goto aA
	}
aB:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = fx
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = fx
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if base.B2i32(B == 25542640)|base.B2i32(j2 != 19700503) != 0 {
		goto G
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+100))
	if j3 != 19641227 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
G:
	fy = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if j4 != 0 {
		goto aC
	}
	g = 25542880
aD:
	j5 = 25542898
	if g == 0 {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	if Q == 0 {
		an = g
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bT = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	if bT|base.B2i32(Q&63488 == 55296) == 0 {
		goto aE
	}
	if aT&65535 == 0 {
		goto b
	}
	dL = Q & 64512
	if bT == 0 {
		goto aF
	}
	if dL == 56320 {
		goto aG
	}
	a3 = g
	fK = aT
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fK&65535 != Q {
		goto V
	}
	bW = 2
	dP = bT
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(a3+bW))))
	if fL == 0 {
		goto b
	}
	if fL != dP&65535 {
		goto V
	}
	fM = bW + 2
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+uint32(_consts[47]))))
	if fN != 0 {
		bW = fM
		dP = fN
		goto aI
	}
	if dP&64512 != 55296 {
		an = a3
		goto c
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+fM))))
	if j9&64512 != 56320 {
		an = a3
		goto c
	}
V:
	fO = a3 + 2
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(fO))))
	if fP != 0 {
		a3 = fO
		fK = fP
		goto aH
	}
b:
	a4 = 0
H:
	kb = 25542906
	if g == 0 {
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	if R == 0 {
		ao = g
		goto e
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bX = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if bX|base.B2i32(R&63488 == 55296) == 0 {
		goto aJ
	}
	if aU&65535 == 0 {
		goto d
	}
	dR = R & 64512
	if bX == 0 {
		goto aK
	}
	if dR == 56320 {
		goto aL
	}
	a5 = g
	f4 = aU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f4&65535 != R {
		goto W
	}
	b0 = 2
	dV = bX
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(a5+b0))))
	if f5 == 0 {
		goto d
	}
	if f5 != dV&65535 {
		goto W
	}
	f6 = b0 + 2
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+uint32(_consts[49]))))
	if f7 != 0 {
		b0 = f6
		dV = f7
		goto aN
	}
	if dV&64512 != 55296 {
		ao = a5
		goto e
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(a5+f6))))
	if kf&64512 != 56320 {
		ao = a5
		goto e
	}
W:
	f8 = a5 + 2
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(f8))))
	if f9 != 0 {
		a5 = f8
		f4 = f9
		goto aM
	}
d:
	a6 = 0
I:
	if base.B2i32(a4 == 0)|base.B2i32(a6 == 0)|base.B2i32(uint32(a6) < uint32(a4)) != 0 {
		bJ = l4
		bK = l
		bL = bN
		bM = fy
		goto t
	}
	gd = a4 + 6
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = (a6 - gd) >> 1
	kh = *(*int32)(unsafe.Add(a, uint32(l)+56))
	switch kh {
	case 0:
		goto X
	default:
	case 9:
		goto aO
	}
f:
	kr = 25542898
	if e == 0 {
		goto g
	}
	S = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	if S == 0 {
		ap = e
		goto h
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	b1 = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	if b1|base.B2i32(S&63488 == 55296) == 0 {
		goto aP
	}
	if aV&65535 == 0 {
		goto g
	}
	dX = S & 64512
	if b1 == 0 {
		goto aQ
	}
	if dX == 56320 {
		goto aR
	}
	a7 = e
	gq = aV
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gq&65535 != S {
		goto Y
	}
	b4 = 2
	d1 = b1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(a7+b4))))
	if gr == 0 {
		goto g
	}
	if gr != d1&65535 {
		goto Y
	}
	gs = b4 + 2
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+uint32(_consts[47]))))
	if gt != 0 {
		b4 = gs
		d1 = gt
		goto aT
	}
	if d1&64512 != 55296 {
		ap = a7
		goto h
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(a7+gs))))
	if kv&64512 != 56320 {
		ap = a7
		goto h
	}
Y:
	gu = a7 + 2
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(gu))))
	if gv != 0 {
		a7 = gu
		gq = gv
		goto aS
	}
g:
	bn = 0
J:
	kx = 25542906
	if e == 0 {
		goto i
	}
	T = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	if T == 0 {
		aq = e
		goto j
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	b5 = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if b5|base.B2i32(T&63488 == 55296) == 0 {
		goto aU
	}
	if aW&65535 == 0 {
		goto i
	}
	d3 = T & 64512
	if b5 == 0 {
		goto aV
	}
	if d3 == 56320 {
		goto aW
	}
	a8 = e
	gK = aW
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gK&65535 != T {
		goto Z
	}
	b8 = 2
	d7 = b5
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(a8+b8))))
	if gL == 0 {
		goto i
	}
	if gL != d7&65535 {
		goto Z
	}
	gM = b8 + 2
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+uint32(_consts[49]))))
	if gN != 0 {
		b8 = gM
		d7 = gN
		goto aY
	}
	if d7&64512 != 55296 {
		aq = a8
		goto j
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(a8+gM))))
	if kB&64512 != 56320 {
		aq = a8
		goto j
	}
Z:
	gO = a8 + 2
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if gP != 0 {
		a8 = gO
		gK = gP
		goto aX
	}
i:
	bp = 0
K:
	if base.B2i32(bn == 0)|base.B2i32(bp == 0) != 0 {
		bJ = l4
		bK = l
		bL = bN
		bM = fy
		goto t
	}
	gT = 1
	bq = (bp - e) >> (uint(gT) % 32)
	br = (bn - e) >> (uint(gT) % 32)
	d8 = base.B2i32(bq < br)
	if bq < br {
		goto aZ
	}
	b9 = br
a0:
	if br < bq {
		goto a1
	}
	ca = br
a2:
	d9 = 65288
	gU = 65339
	gV = 65289
	gW = 65341
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if gX == d9 {
		cb = e
		cc = b9
		cd = d9
		ce = gU
		cf = gV
		cg = gW
		ch = ca
		ci = d8
		goto L
	}
	ea = e + 2
	gY = gX
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gY&65535 == 0 {
		goto a4
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if gZ != 65288 {
		ea = ea + 2
		gY = gZ
		goto a3
	}
	cb = e
	cc = b9
	cd = d9
	ce = gU
	cf = gV
	cg = gW
	ch = ca
	ci = d8
L:
	g0 = 1
	g1 = l0
	g2 = l1
	aK = l2
	eb = l3
	g3 = l4
	g4 = l
	g5 = g0
	cj = cb
	g6 = l + 129
	C = cc
	g7 = g0
	g8 = l + 73
	g9 = cd
	ha = ce
	hb = cf
	hc = cg
	hd = ch
	he = am
	hf = gd
	hg = ci
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = 0
	if C == hh {
		bs = aK
		bt = hh
		goto u
	}
	if eb < C {
		bs = aK
		bt = C
		goto u
	}
	hi = 0
	if C <= hi {
		bs = aK
		bt = hi
		goto u
	}
	hj = C & 3
	hk = 0
	if 4 <= uint32(C) {
		goto a6
	}
	hq = aK
	hr = hk
a7:
	ee = cj + hr<<1
	ef = hq
	hs = hj
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(kH)
	ht = 2
	hu = ef + ht
	hv = hs - 1
	if hv != 0 {
		ee = ee + ht
		ef = hu
		hs = hv
		goto a8
	}
	bs = hu
	bt = C
u:
	aX = 0
	n = g1
	p = g2
	U = aK
	V = eb
	d = g3
	c = g4
	hw = bs
	q = C
	cn = g5
	ar = cj
	h = aX
	r = aX
	as = bt
	s = g6
	at = C
	au = g7
	W = aX
	aL = aX
	w = g8
	X = g9
	Y = ha
	Z = hb
	aa = hc
	ab = aX
	av = hd
	aM = aX
	aN = aX
	aw = he
	ac = hf
	ad = hg
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = V - q
	bu = 0
	kI = base.B2i32(bu < x)
	if bu < x {
		goto ba
	}
	i = bu
bb:
	bv = U + q<<1
	if bu < x {
		goto bc
	}
	f = hw
bd:
	if W == ad {
		goto be
	}
	if cn&255 == 0 {
		goto bf
	}
	switch ab {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	default:
		ba = h
	}
bk:
	if ba == 0 {
		goto v
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lJ {
		goto v
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if h6 == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	t = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, ba, c+52, d)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto v
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)))
	if lK <= 0 {
		goto bm
	}
bn:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h7
	cx = h7
	H = f
	E = i
aa:
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if ib == 15 {
		goto bo
	}
	ic = 0
	if ic < ib {
		be = cx
		cP = ic
		goto ab
	}
bp:
	er = 0
	if H|base.B2i32(E == er) != 0 {
		goto bq
	}
	id = er
br:
	if id == 0 {
		goto bs
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(es)
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if lO == es {
		goto a
	}
	m.StepsLeft = b - 1
	lP = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	et = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(et)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = lP
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = t
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = m7
	m.StepsLeft = b - 1
	Fn8629(m, n, c+16, c+176, d)
	a = m.M
	b = m.StepsLeft
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if lQ == et {
		goto ac
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ie == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, ie)
	a = m.M
	b = m.StepsLeft
ac:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eu
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ig)
	ev = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if w != ev {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	if eu != 0 {
		goto bu
	}
bv:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = lT
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ih
	if ig == ih {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
ad:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((cy-65)&255) < 26 {
		goto bw
	}
	ii = cy
bx:
	if base.B2i32(cy == 0)|base.B2i32(ii != 99) != 0 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if uint32((cz-65)&255) < 26 {
		goto by
	}
	ij = cz
bz:
	if base.B2i32(cz == 0)|base.B2i32(ij != 117) != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if uint32((cA-65)&255) < 26 {
		goto bA
	}
	ik = cA
bB:
	if base.B2i32(cA == 0)|base.B2i32(ik != 114) != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if uint32((cB-65)&255) < 26 {
		goto bC
	}
	il = cB
bD:
	if base.B2i32(cB == 0)|base.B2i32(il != 114) != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if uint32((cC-65)&255) < 26 {
		goto bE
	}
	im = cC
bF:
	if base.B2i32(cC == 0)|base.B2i32(im != 101) != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if uint32((cD-65)&255) < 26 {
		goto bG
	}
	in = cD
bH:
	if base.B2i32(cD == 0)|base.B2i32(in != 110) != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if uint32((cE-65)&255) < 26 {
		goto bI
	}
	io = cE
bJ:
	if base.B2i32(cE == 0)|base.B2i32(io != 99) != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	if uint32((cF-65)&255) < 26 {
		goto bK
	}
	ip = cF
bL:
	if base.B2i32(cF == 0)|base.B2i32(ip != 121) != 0 {
		goto a
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if lU != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	m.StepsLeft = b - 1
	j = Fn8848(m, I, 8453086, p, I, d)
	a = m.M
	b = m.StepsLeft
	iq = 25543004
	lV = m.G0
	af = lV - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = iq
	if d == I {
		o = I
		goto o
	}
	lW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lW {
		o = I
		goto o
	}
	if j == 0 {
		goto bM
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if base.B2i32(ew&-268435456 != 536870912)&base.B2i32(ew&-536870912 != 1073741824) == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	o = I
o:
	m.G0 = af + 16
	me = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ax = 0
	m.StepsLeft = b - 1
	k = Fn8850(m, o, me, ax, d)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cG = c - -64
	mf = m.G0
	cH = mf - 16
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ax
	if d == ax {
		J = ax
		goto k
	}
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mg {
		J = ax
		goto k
	}
	if k == 0 {
		goto bO
	}
	mh = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if mh <= bb {
		goto bP
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+88))
	switch int32(uint32(bE) >> 28) {
	case 0, 6:
		goto bQ
	case 1, 7, 14:
		goto bR
	case 2, 4, 5:
		goto bS
	case 3:
		goto bT
	case 8, 9:
		goto bU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	J = ax
k:
	m.G0 = cH + 16
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ex {
		goto bV
	}
	ey = ex
bW:
	if J != 0 {
		goto bX
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if E < u {
		bc = u
		bd = 15
		goto q
	}
	iA = 0
	if iA < u {
		goto bY
	}
	iQ = ey
bZ:
	if base.B2i32(u < iA)|base.B2i32(0 < iQ) != 0 {
		ay = u
		goto r
	}
	if uint32(u) < uint32(E) {
		goto b0
	}
	if E == u {
		goto b1
	}
	iS = 15
b2:
	bc = u
	bd = iS
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	ay = bc
r:
	if k == 0 {
		goto M
	}
	iT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iT != 0 {
		goto b3
	}
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	iV = 0
	if base.B2i32(eB == iV)|base.B2i32(eB == 25542640) == iV {
		goto b5
	}
b6:
	cK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	iW = 0
	if base.B2i32(cK == 25542640)|base.B2i32(cK == iW)|base.B2i32(cK == k+20) == iW {
		goto b7
	}
b8:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = iX
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iX
	mF = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if base.B2i32(k == 25542640)|base.B2i32(mF != 19700503) != 0 {
		goto M
	}
	mG = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if mG != 19641227 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
M:
	if o == 0 {
		goto N
	}
	iY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if iY != 0 {
		goto b9
	}
ca:
	eC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i0 = 0
	if base.B2i32(eC == i0)|base.B2i32(eC == 25542640) == i0 {
		goto cb
	}
cc:
	cM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	i1 = 0
	if base.B2i32(cM == 25542640)|base.B2i32(cM == i1)|base.B2i32(cM == o+20) == i1 {
		goto cd
	}
ce:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = i2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i2
	mI = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(mI != 19700503) != 0 {
		goto N
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if mJ != 19641227 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
N:
	if j == 0 {
		bF = ay
		goto w
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i3 != 0 {
		goto cf
	}
cg:
	eD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	i5 = 0
	if base.B2i32(eD == i5)|base.B2i32(eD == 25542640) == i5 {
		goto ch
	}
ci:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	i6 = 0
	if base.B2i32(cO == 25542640)|base.B2i32(cO == i6)|base.B2i32(cO == j+20) == i6 {
		goto cj
	}
ck:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = i7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i7
	mL = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if base.B2i32(j == 25542640)|base.B2i32(mL != 19700503) != 0 {
		bF = ay
		goto w
	}
	mM = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if mM != 19641227 {
		bF = ay
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	bF = ay
w:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if mO == 0 {
		goto ae
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if i9 == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, i9)
	a = m.M
	b = m.StepsLeft
ae:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	be = mP
	cP = bF
ab:
	if be != 0 {
		goto cl
	}
	ja = E
cm:
	if bu < x {
		goto cn
	}
	jb = H
co:
	if be != 0 {
		goto cp
	}
	jc = H
cq:
	jd = 0
	if be != 0 {
		goto cr
	}
	je = jd
cs:
	y = je + cP
	z = jc
	ai = ja
	K = ba
	L = r
l:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	if 0 < y {
		goto ct
	}
	eE = n
	eF = p
	eG = U
	eH = V
	eI = d
	eJ = c
	eK = z
	eL = 1
	eM = q
	eN = ar
	eO = K
	eP = L
	eQ = as
	eR = s
	eS = at
	eT = au
	eU = W
	eV = aL
	eW = w
	eX = X
	eY = Y
	eZ = Z
	e0 = aa
	e1 = ab
	e2 = av
	e3 = aM
	e4 = aN
	e5 = aw
	e6 = ac
	e7 = ad
af:
	cS = eE
	cT = eF
	cU = eG
	cV = eH
	cW = eI
	cX = eM
	cY = eJ
	cZ = eK
	c0 = eL
	c1 = 1
	c2 = eN
	c3 = eO
	c4 = eP
	c5 = eQ
	c6 = eR
	c7 = eS
	c8 = eT
	c9 = eU
	da = eV
	db = eW
	dc = eX
	dd = eY
	de = eZ
	df = e0
	dg = e1
	dh = e2
	di = e3
	dj = e4
	dk = e5
	dl = e6
	dm = e7
O:
	dn = cS
	do = cT
	az = cU
	aS = cV
	aj = cW
	a1 = cX
	ak = cY
	N = cZ
	fa = c0
	bH = c1
	bf = c2
	al = c3
	dp = c4
	A = c5
	dq = c6
	G = c7
	a2 = c8
	bg = c9
	dr = da
	ds = db
	dt = dc
	du = dd
	dv = de
	dw = df
	fb = dg + 1
	bI = dh
	dx = di
	dy = dj
	O = dk
	dz = dl
	dA = dm
ag:
	mT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if mT == 15 {
		goto cu
	}
cv:
	if fa != 0 {
		goto cw
	}
	fc = 0
	if base.B2i32(a2 == fc)|base.B2i32(bH&255 == fc) == fc {
		goto cx
	}
	if bg == 0 {
		goto cy
	}
	if a1 <= 0 {
		goto cz
	}
	if a2 != 0 {
		goto cA
	}
	aA = dx
cB:
	jM = 0
	if base.B2i32(az == jM)|base.B2i32(G == jM) != 0 {
		aB = N
		aC = aA
		aD = A
		aE = G
		aF = O
		goto m
	}
	if aS < aA+G {
		goto cC
	}
	if aA <= 0 {
		aB = N
		aC = aA
		aD = A
		aE = G
		aF = O
		goto m
	}
	jN = aA << 1
	if jN == 0 {
		aB = N
		aC = aA
		aD = A
		aE = G
		aF = O
		goto m
	}
	if a2 != 0 {
		goto cD
	}
	jO = dp
cE:
	base.MemoryCopy(m, az, az+jO<<1, jN)
	aB = N
	aC = aA
	aD = A
	aE = G
	aF = O
m:
	jP = aB
	P = aC
	jQ = aD
	fi = aE
	fj = bg + 1
	fk = aF
cF:
	if fj < 2 {
		n = dn
		p = do
		U = az
		V = aS
		d = aj
		c = ak
		hw = jP
		q = P
		cn = bH
		ar = bf
		h = al
		r = dp
		as = jQ
		s = dq
		at = fi
		au = a2
		W = fj
		aL = dr
		w = ds
		X = dt
		Y = du
		Z = dv
		aa = dw
		ab = fb
		av = bI
		aM = dx
		aN = dy
		aw = fk
		ac = dz
		ad = dA
		goto a9
	}
	if al == 0 {
		goto P
	}
	jR = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if jR != 0 {
		goto cG
	}
	if al == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
P:
	if fk != 0 {
		g1 = dn
		g2 = do
		aK = az
		eb = aS
		g3 = aj
		g4 = ak
		g5 = bH
		cj = bf
		g6 = dq
		C = fi
		g7 = a2
		g8 = ds
		g9 = dt
		ha = du
		hb = dv
		hc = dw
		hd = bI
		he = 1
		hf = dz
		hg = dA
		goto a5
	}
	if P < 0 {
		bh = ak
		bi = P
		goto p
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 0 < m1 {
		bh = ak
		bi = P
		goto p
	}
	if P < aS {
		goto cH
	}
	if aS == P {
		goto cI
	}
	jU = 15
cJ:
	bJ = aj
	bK = ak
	bL = jU
	bM = P
t:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL
	bh = bK
	bi = bM
p:
	m.G0 = bh + 192
	m.StepsLeft = b
	return bi
ao:
	fm = l2
	goto ap
aq:
	bP = fo
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = jY - 1
	fp = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if fp != 0 {
		bP = fp
		goto cK
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	bR = ft
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = j1 - 1
	fu = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if fu != 0 {
		bR = fu
		goto cL
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	g = jX
	goto aD
c:
	a4 = an
	goto H
aE:
	if aT&65535 == Q {
		an = g
		goto c
	}
	fz = g
	fA = aT
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA&65535 == 0 {
		goto b
	}
	dK = fz + 2
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if fB != Q {
		fz = dK
		fA = fB
		goto cM
	}
	an = dK
	goto c
cN:
	if aT&65535 == Q {
		an = g
		goto c
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if fQ == 0 {
		goto b
	}
	bk = g
	fR = fQ
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == fR&65535 {
		goto cP
	}
cQ:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(bk+4))))
	if fS != 0 {
		bk = bk + 2
		fR = fS
		goto cO
	}
	goto b
aF:
	if dL == 56320 {
		goto cN
	}
	bU = g
	fC = aT
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = bU + 2
	if Q != fC&65535 {
		goto cS
	}
	if dL != 55296 {
		an = bU
		goto c
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if fD&64512 != 56320 {
		an = bU
		goto c
	}
	dN = fD
cT:
	if dN&65535 != 0 {
		bU = dM
		fC = dN
		goto cR
	}
	goto b
cS:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	dN = j6
	goto cT
aG:
	fE = aT
	aG = g
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fE&65535 != Q {
		goto Q
	}
	bV = 2
	dO = bT
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(bV+aG))))
	if fF == 0 {
		goto b
	}
	if fF != dO&65535 {
		goto Q
	}
	fG = bV + 2
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+uint32(_consts[47]))))
	if fH != 0 {
		bV = fG
		dO = fH
		goto cV
	}
	if g != aG {
		goto cW
	}
cX:
	if dO&64512 != 55296 {
		goto cY
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(fG+aG))))
	if j8&64512 != 56320 {
		a4 = aG
		goto H
	}
Q:
	fI = aG + 2
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if fJ != 0 {
		fE = fJ
		aG = fI
		goto cU
	}
	goto b
cW:
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(aG-2))))
	if j7&64512 == 55296 {
		goto Q
	}
	goto cX
cY:
	a4 = aG
	goto H
cZ:
	an = bk + 2
	goto c
cP:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if ka&64512 != 55296 {
		goto cZ
	}
	goto cQ
e:
	a6 = ao
	goto I
aJ:
	if aU&65535 == R {
		ao = g
		goto e
	}
	fT = g
	fU = aU
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU&65535 == 0 {
		goto d
	}
	dQ = fT + 2
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	if fV != R {
		fT = dQ
		fU = fV
		goto c0
	}
	ao = dQ
	goto e
c1:
	if aU&65535 == R {
		ao = g
		goto e
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if ga == 0 {
		goto d
	}
	bl = g
	gb = ga
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == gb&65535 {
		goto c3
	}
c4:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(bl+4))))
	if gc != 0 {
		bl = bl + 2
		gb = gc
		goto c2
	}
	goto d
aK:
	if dR == 56320 {
		goto c1
	}
	bY = g
	fW = aU
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = bY + 2
	if R != fW&65535 {
		goto c6
	}
	if dR != 55296 {
		ao = bY
		goto e
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if fX&64512 != 56320 {
		ao = bY
		goto e
	}
	dT = fX
c7:
	if dT&65535 != 0 {
		bY = dS
		fW = dT
		goto c5
	}
	goto d
c6:
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	dT = kc
	goto c7
aL:
	fY = aU
	aH = g
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fY&65535 != R {
		goto R
	}
	bZ = 2
	dU = bX
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+aH))))
	if fZ == 0 {
		goto d
	}
	if fZ != dU&65535 {
		goto R
	}
	f0 = bZ + 2
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+uint32(_consts[49]))))
	if f1 != 0 {
		bZ = f0
		dU = f1
		goto c9
	}
	if g != aH {
		goto da
	}
db:
	if dU&64512 != 55296 {
		goto dc
	}
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(f0+aH))))
	if ke&64512 != 56320 {
		a6 = aH
		goto I
	}
R:
	f2 = aH + 2
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(f2))))
	if f3 != 0 {
		fY = f3
		aH = f2
		goto c8
	}
	goto d
da:
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(aH-2))))
	if kd&64512 == 55296 {
		goto R
	}
	goto db
dc:
	a6 = aH
	goto I
dd:
	ao = bl + 2
	goto e
c3:
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if kg&64512 != 55296 {
		goto dd
	}
	goto c4
X:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 9
	cb = 25542928
	cc = am
	cd = 40
	ce = 91
	cf = 41
	cg = 93
	ch = 5
	ci = am
	goto L
aO:
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ki != 123 {
		goto f
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if kj != 48 {
		goto f
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if kk != 125 {
		goto f
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if kl != 32 {
		goto f
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if km != 40 {
		goto f
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if kn != 123 {
		goto f
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if ko != 49 {
		goto f
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if kp != 125 {
		goto f
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if kq != 41 {
		goto f
	}
	goto X
h:
	bn = ap
	goto J
aP:
	if aV&65535 == S {
		ap = e
		goto h
	}
	ge = e
	gf = aV
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf&65535 == 0 {
		goto g
	}
	dW = ge + 2
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	if gg != S {
		ge = dW
		gf = gg
		goto de
	}
	ap = dW
	goto h
df:
	if aV&65535 == S {
		ap = e
		goto h
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if gw == 0 {
		goto g
	}
	bm = e
	gx = gw
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == gx&65535 {
		goto dh
	}
di:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(bm+4))))
	if gy != 0 {
		bm = bm + 2
		gx = gy
		goto dg
	}
	goto g
aQ:
	if dX == 56320 {
		goto df
	}
	b2 = e
	gh = aV
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = b2 + 2
	if S != gh&65535 {
		goto dk
	}
	if dX != 55296 {
		ap = b2
		goto h
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	if gi&64512 != 56320 {
		ap = b2
		goto h
	}
	dZ = gi
dl:
	if dZ&65535 != 0 {
		b2 = dY
		gh = dZ
		goto dj
	}
	goto g
dk:
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	dZ = ks
	goto dl
aR:
	gj = aV
	aI = e
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj&65535 != S {
		goto S
	}
	b3 = 2
	d0 = b1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(b3+aI))))
	if gk == 0 {
		goto g
	}
	if gk != d0&65535 {
		goto S
	}
	gl = b3 + 2
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[47]))))
	if gm != 0 {
		b3 = gl
		d0 = gm
		goto dn
	}
	if e != aI {
		goto do
	}
dp:
	if d0&64512 != 55296 {
		goto dq
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(gl+aI))))
	if ku&64512 != 56320 {
		bn = aI
		goto J
	}
S:
	gn = aI + 2
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(gn))))
	if gp != 0 {
		gj = gp
		aI = gn
		goto dm
	}
	goto g
do:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(aI-2))))
	if kt&64512 == 55296 {
		goto S
	}
	goto dp
dq:
	bn = aI
	goto J
dr:
	ap = bm + 2
	goto h
dh:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if kw&64512 != 55296 {
		goto dr
	}
	goto di
j:
	bp = aq
	goto K
aU:
	if aW&65535 == T {
		aq = e
		goto j
	}
	gz = e
	gA = aW
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gA&65535 == 0 {
		goto i
	}
	d2 = gz + 2
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	if gB != T {
		gz = d2
		gA = gB
		goto ds
	}
	aq = d2
	goto j
dt:
	if aW&65535 == T {
		aq = e
		goto j
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if gQ == 0 {
		goto i
	}
	bo = e
	gR = gQ
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == gR&65535 {
		goto dv
	}
dw:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(bo+4))))
	if gS != 0 {
		bo = bo + 2
		gR = gS
		goto du
	}
	goto i
aV:
	if d3 == 56320 {
		goto dt
	}
	b6 = e
	gC = aW
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = b6 + 2
	if T != gC&65535 {
		goto dy
	}
	if d3 != 55296 {
		aq = b6
		goto j
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	if gD&64512 != 56320 {
		aq = b6
		goto j
	}
	d5 = gD
dz:
	if d5&65535 != 0 {
		b6 = d4
		gC = d5
		goto dx
	}
	goto i
dy:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	d5 = ky
	goto dz
aW:
	gE = aW
	aJ = e
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gE&65535 != T {
		goto T
	}
	b7 = 2
	d6 = b5
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(b7+aJ))))
	if gF == 0 {
		goto i
	}
	if gF != d6&65535 {
		goto T
	}
	gG = b7 + 2
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(b7)+uint32(_consts[49]))))
	if gH != 0 {
		b7 = gG
		d6 = gH
		goto dB
	}
	if e != aJ {
		goto dC
	}
dD:
	if d6&64512 != 55296 {
		goto dE
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(gG+aJ))))
	if kA&64512 != 56320 {
		bp = aJ
		goto K
	}
T:
	gI = aJ + 2
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(gI))))
	if gJ != 0 {
		gE = gJ
		aJ = gI
		goto dA
	}
	goto i
dC:
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(aJ-2))))
	if kz&64512 == 55296 {
		goto T
	}
	goto dD
dE:
	bp = aJ
	goto K
dF:
	aq = bo + 2
	goto j
dv:
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if kC&64512 != 55296 {
		goto dF
	}
	goto dw
aZ:
	b9 = bq
	goto a0
a1:
	ca = bq
	goto a2
a4:
	cb = e
	cc = b9
	cd = 40
	ce = 91
	cf = 41
	cg = 93
	ch = ca
	ci = d8
	goto L
a6:
	ck = 0
	hl = hk
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = aK + ck
	cm = ck + cj
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(kD)
	hm = 2
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(cm+hm))))
	*(*uint16)(unsafe.Add(a, uint32(cl+hm))) = uint16(kE)
	ec = 4
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(cm+ec))))
	*(*uint16)(unsafe.Add(a, uint32(cl+ec))) = uint16(kF)
	hn = 6
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(cm+hn))))
	*(*uint16)(unsafe.Add(a, uint32(cl+hn))) = uint16(kG)
	ho = ck + 8
	ed = hl + ec
	if C&2147483644 != ed {
		ck = ho
		hl = ed
		goto dG
	}
	hp = aK + ho
	if hj == 0 {
		bs = hp
		bt = C
		goto u
	}
	hq = hp
	hr = ed
	goto a7
ba:
	i = x
	goto bb
bc:
	f = bv
	goto bd
ah:
	dn = n
	do = p
	az = U
	aS = V
	aj = d
	a1 = q
	ak = c
	N = f
	fa = 0
	bH = jt
	bf = ar
	al = h
	dp = r
	A = as
	dq = s
	G = at
	a2 = ju
	bg = W
	dr = aL
	ds = w
	dt = X
	du = Y
	dv = Z
	dw = aa
	fb = ab
	bI = av
	dx = aM
	dy = aN
	O = aw
	dz = ac
	dA = ad
	goto ag
ct:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai < jj+y {
		e8 = z
		e9 = jj
		goto ai
	}
	cQ = z
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	if X != jk {
		goto dI
	}
	jl = Y
dJ:
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(jl)
dK:
	bG = cQ + 2
	if uint32(bG) < uint32(z+y<<1) {
		cQ = bG
		goto dH
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if jm <= 0 {
		e8 = bG
		e9 = jm
		goto ai
	}
	jn = 0
	cR = jn
	jo = jn
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(cR+ac))))
	*(*uint16)(unsafe.Add(a, uint32(cR+bG))) = uint16(mR)
	jp = cR + 2
	jq = jo + 1
	jr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if jq < jr {
		cR = jp
		jo = jq
		goto dL
	}
	e8 = jp + bG
	e9 = jr
ai:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	js = 1
	cS = n
	cT = p
	cU = U
	cV = V
	cW = d
	cX = mS + (q + e9)
	cY = c
	cZ = e8
	c0 = js
	c1 = js
	c2 = ar
	c3 = K
	c4 = L
	c5 = as
	c6 = s
	c7 = at
	c8 = au
	c9 = W
	da = aL
	db = w
	dc = X
	dd = Y
	de = Z
	df = aa
	dg = ab
	dh = av
	di = aM
	dj = aN
	dk = aw
	dl = ac
	dm = ad
	goto O
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	y = 0
	z = f
	ai = i
	K = h
	L = r
	goto l
bj:
	m.StepsLeft = b - 1
	lH = Fn8637(m, n, d)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto U
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h4 != 0 {
		goto dM
	}
	if h == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
U:
	ba = lH
	goto bk
x:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aR
	m.StepsLeft = b - 1
	lA = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aR
	hZ = 40
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hZ
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lA
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bC
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = m6
	m.StepsLeft = b - 1
	Fn8631(m, c+hZ, aR, aR, aR, c+184, aR, c+176)
	a = m.M
	b = m.StepsLeft
	lB = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aR < lB {
		goto dN
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if lC == 0 {
		goto dO
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	lF = Fn8434(m, 8496161, p, 25542870, 0, h2, h2, f, i, d)
	a = m.M
	b = m.StepsLeft
	a0 = lF
y:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if lG == 0 {
		y = a0
		z = f
		ai = i
		K = h
		L = r
		goto l
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if h3 == 25542640 {
		y = a0
		z = f
		ai = i
		K = h
		L = r
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, h3)
	a = m.M
	b = m.StepsLeft
	y = a0
	z = f
	ai = i
	K = h
	L = r
	goto l
dP:
	bC = ct + 19
	goto x
z:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	if au == 0 {
		goto dQ
	}
	co = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if co < kJ {
		aY = co
		goto s
	}
	hx = 0
	if base.B2i32(x <= hx)|f == hx {
		goto dR
	}
	if n != 0 {
		bw = n
		goto A
	}
	hy = *(*int32)(unsafe.Add(a, _consts[50]))
	if hy == 0 {
		goto dS
	}
	cp = hy
dT:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+4)))
	switch kL {
	case 0:
		bw = 8637602
		goto A
	case 1:
		goto dU
	case 2:
		goto dV
	default:
		goto z
	}
dQ:
	jt = cn
	ju = 0
	goto ah
s:
	dn = n
	do = p
	az = U
	aS = V
	aj = d
	a1 = q + aY
	ak = c
	N = f
	fa = co
	bH = cn
	bf = ar
	al = h
	dp = r
	A = as
	dq = s
	G = at
	a2 = base.B2i32(0 < aY)
	bg = W
	dr = aY
	ds = w
	dt = X
	du = Y
	dv = Z
	dw = aa
	fb = ab
	bI = av
	dx = aM
	dy = q
	O = aw
	dz = ac
	dA = ad
	goto ag
dR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aY = co
	goto s
A:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aO
	m.StepsLeft = b - 1
	kN = Fn1018(m, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = kN
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	m3 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = m3
	m.StepsLeft = b - 1
	Fn8631(m, c+8, c+184, aO, aO, aO, aO, c+176)
	a = m.M
	b = m.StepsLeft
	kO = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aO < kO {
		goto dW
	}
	kP = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if kP == 0 {
		goto dX
	}
dY:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	k5 = Fn8434(m, 8496161, p, 25542818, 0, hG, hG, f, i, d)
	a = m.M
	b = m.StepsLeft
	cq = k5
dZ:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if k6 == 0 {
		aY = cq
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if hH == 25542640 {
		aY = cq
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, hH)
	a = m.M
	b = m.StepsLeft
	aY = cq
	goto s
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	m.StepsLeft = b - 1
	kK = Fn8475(m, c+120)
	a = m.M
	b = m.StepsLeft
	cp = kK
	goto dT
dU:
	bw = cp + 19
	goto A
dV:
	kM = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	hz = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	if hz != 0 {
		goto d0
	}
	hA = 8637602
d1:
	bw = hA
	goto A
d0:
	hA = hz
	goto d1
dW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	cq = 0
	goto dZ
dX:
	D = c + 120
	bx = 8522472
	a9 = 3
	eg = m.G0
	ae = eg + -64
	m.G0 = ae
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < kQ {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	by = *(*int32)(unsafe.Add(a, uint32(D)+52))
	hB = eh + by
	if hB == bx {
		goto d2
	}
	if base.B2i32(uint32(bx) < uint32(eh))|base.B2i32(uint32(hB) <= uint32(bx)) != 0 {
		goto ak
	}
	kT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if a9 < kT-by {
		goto ak
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = ei
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eg + -47
	m.StepsLeft = b - 1
	kU = Fn8440(m, eg+-56, bx, a9, d)
	a = m.M
	b = m.StepsLeft
	kV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	m.StepsLeft = b - 1
	kX = Fn8440(m, D, kV, kW, d)
	a = m.M
	b = m.StepsLeft
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if kY == ei {
		goto n
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if hD == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = ae - -64
	goto dY
d2:
	kR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if !(kR-by <= a9) {
		hC = a9 + by
		*(*int32)(unsafe.Add(a, uint32(D)+52)) = hC
		kS = 0
		*(*uint8)(unsafe.Add(a, uint32(hC+eh))) = uint8(kS)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto n
ak:
	hE = 0
	m.StepsLeft = b - 1
	kZ = Fn8438(m, D, by+4, hE, d)
	a = m.M
	b = m.StepsLeft
	if kZ == hE {
		goto n
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(D)))
	k1 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	base.MemoryCopy(m, k0+k1, bx, a9)
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	hF = k2 + a9
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = hF
	k3 = *(*int32)(unsafe.Add(a, uint32(D)))
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(k3+hF))) = uint8(k4)
	goto n
bf:
	jt = 0
	ju = au
	goto ah
bi:
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lv {
		eE = n
		eF = p
		eG = U
		eH = V
		eI = d
		eJ = c
		eK = f
		eL = 1
		eM = q
		eN = ar
		eO = h
		eP = r
		eQ = as
		eR = s
		eS = at
		eT = au
		eU = W
		eV = aL
		eW = w
		eX = X
		eY = Y
		eZ = Z
		e0 = aa
		e1 = ab
		e2 = av
		e3 = aM
		e4 = aN
		e5 = aw
		e6 = ac
		e7 = ad
		goto af
	}
	en = 0
	lw = base.B2i32(x <= en)
	if lw|f == en {
		goto aj
	}
	if n != 0 {
		bC = n
		goto x
	}
	hW = *(*int32)(unsafe.Add(a, _consts[50]))
	if hW == 0 {
		goto d3
	}
	ct = hW
d4:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	switch ly {
	case 0:
		bC = 8637602
		goto x
	case 1:
		goto dP
	case 2:
		goto d5
	default:
		goto z
	}
bh:
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lj {
		eE = n
		eF = p
		eG = U
		eH = V
		eI = d
		eJ = c
		eK = f
		eL = 1
		eM = q
		eN = ar
		eO = h
		eP = r
		eQ = as
		eR = s
		eS = at
		eT = au
		eU = W
		eV = aL
		eW = w
		eX = X
		eY = Y
		eZ = Z
		e0 = aa
		e1 = ab
		e2 = av
		e3 = aM
		e4 = aN
		e5 = aw
		e6 = ac
		e7 = ad
		goto af
	}
	el = 0
	lk = base.B2i32(x <= el)
	if lk|f == el {
		goto aj
	}
	if n != 0 {
		bB = n
		goto B
	}
	hP = *(*int32)(unsafe.Add(a, _consts[50]))
	if hP == 0 {
		goto d6
	}
	cs = hP
d7:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+4)))
	switch lm {
	case 0:
		bB = 8637602
		goto B
	case 1:
		goto d8
	case 2:
		goto d9
	default:
		goto z
	}
bg:
	k7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < k7 {
		goto ea
	}
	ej = 0
	k8 = base.B2i32(x <= ej)
	if k8|f == ej {
		goto eb
	}
	if n != 0 {
		bz = n
		goto C
	}
	hI = *(*int32)(unsafe.Add(a, _consts[50]))
	if hI == 0 {
		goto ec
	}
	cr = hI
ed:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	switch la {
	case 0:
		bz = 8637602
		goto C
	case 1:
		goto ee
	case 2:
		goto ef
	default:
		goto z
	}
ea:
	cS = n
	cT = p
	cU = U
	cV = V
	cW = d
	cX = q
	cY = c
	cZ = f
	c0 = 1
	c1 = 1
	c2 = ar
	c3 = h
	c4 = q
	c5 = as
	c6 = s
	c7 = at
	c8 = au
	c9 = W
	da = aL
	db = w
	dc = X
	dd = Y
	de = Z
	df = aa
	dg = ab
	dh = av
	di = aM
	dj = aN
	dk = aw
	dl = ac
	dm = ad
	goto O
eb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	y = 0
	z = f
	ai = i
	K = h
	L = q
	goto l
C:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aP
	m.StepsLeft = b - 1
	lc = Fn1018(m, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lc
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bz
	m4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = m4
	m.StepsLeft = b - 1
	Fn8631(m, c+24, aP, c+184, aP, aP, aP, c+176)
	a = m.M
	b = m.StepsLeft
	ld = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aP < ld {
		goto eg
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if le == 0 {
		goto eh
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	lh = Fn8434(m, 8496161, p, 25542852, 0, hN, hN, f, i, d)
	a = m.M
	b = m.StepsLeft
	bA = lh
D:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if li == 0 {
		goto al
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if hO == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
al:
	y = bA
	z = f
	ai = i
	K = h
	L = q
	goto l
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	m.StepsLeft = b - 1
	k9 = Fn8475(m, c+120)
	a = m.M
	b = m.StepsLeft
	cr = k9
	goto ed
ee:
	bz = cr + 19
	goto C
ef:
	lb = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	if hJ != 0 {
		goto ei
	}
	hK = 8637602
ej:
	bz = hK
	goto C
ei:
	hK = hJ
	goto ej
eg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	bA = 0
	goto D
eh:
	hL = 0
	lf = *(*int32)(unsafe.Add(a, uint32(d)))
	if hL < lf {
		bA = hL
		goto D
	}
	if x <= ej {
		goto ek
	}
	ek = 0
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(ek)
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	if lg != -124 {
		bA = ek
		goto D
	}
	hM = ek
el:
	*(*int32)(unsafe.Add(a, uint32(d))) = hM
	bA = 0
	goto D
ek:
	hM = -124
	goto el
B:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aQ
	m.StepsLeft = b - 1
	lo = Fn1018(m, bB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lo
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	m5 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = m5
	m.StepsLeft = b - 1
	Fn8631(m, c+32, aQ, aQ, c+184, aQ, aQ, c+176)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aQ < lp {
		goto em
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if lq == 0 {
		goto en
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	lt = Fn8434(m, 8475698, p, 25542860, 0, hU, hU, f, i, d)
	a = m.M
	b = m.StepsLeft
	aZ = lt
E:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if lu == 0 {
		y = aZ
		z = f
		ai = i
		K = h
		L = r
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if hV == 25542640 {
		y = aZ
		z = f
		ai = i
		K = h
		L = r
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, hV)
	a = m.M
	b = m.StepsLeft
	y = aZ
	z = f
	ai = i
	K = h
	L = r
	goto l
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	m.StepsLeft = b - 1
	ll = Fn8475(m, c+120)
	a = m.M
	b = m.StepsLeft
	cs = ll
	goto d7
d8:
	bB = cs + 19
	goto B
d9:
	ln = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	if hQ != 0 {
		goto eo
	}
	hR = 8637602
ep:
	bB = hR
	goto B
eo:
	hR = hQ
	goto ep
em:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aZ = 0
	goto E
en:
	hS = 0
	lr = *(*int32)(unsafe.Add(a, uint32(d)))
	if hS < lr {
		aZ = hS
		goto E
	}
	if x <= el {
		goto eq
	}
	em = 0
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(em)
	ls = *(*int32)(unsafe.Add(a, uint32(d)))
	if ls != -124 {
		aZ = em
		goto E
	}
	hT = em
er:
	*(*int32)(unsafe.Add(a, uint32(d))) = hT
	aZ = 0
	goto E
eq:
	hT = -124
	goto er
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	m.StepsLeft = b - 1
	lx = Fn8475(m, c+120)
	a = m.M
	b = m.StepsLeft
	ct = lx
	goto d4
d5:
	lz = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	hX = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	if hX != 0 {
		goto es
	}
	hY = 8637602
et:
	bC = hY
	goto x
es:
	hY = hX
	goto et
dN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	a0 = 0
	goto y
dO:
	h0 = 0
	lD = *(*int32)(unsafe.Add(a, uint32(d)))
	if h0 < lD {
		a0 = h0
		goto y
	}
	if x <= en {
		goto eu
	}
	eo = 0
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(eo)
	lE = *(*int32)(unsafe.Add(a, uint32(d)))
	if lE != -124 {
		a0 = eo
		goto y
	}
	h1 = eo
ev:
	*(*int32)(unsafe.Add(a, uint32(d))) = h1
	a0 = 0
	goto y
eu:
	h1 = -124
	goto ev
dM:
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(ep == 0)|base.B2i32(ep == 25542640) != 0 {
		goto ew
	}
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	lI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h5 = lI
ex:
	m.StepsLeft = b - 1
	m.T0[h5].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto U
ew:
	h5 = h4
	goto ex
v:
	jf = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if q != r {
		goto ey
	}
	jg = jf
ez:
	jh = q - jg
	ji = jh - r
	cS = n
	cT = p
	cU = U
	cV = V
	cW = d
	cX = jh
	cY = c
	cZ = f
	c0 = jf
	c1 = base.B2i32(0 < ji)
	c2 = ar
	c3 = ba
	c4 = r
	c5 = as
	c6 = s
	c7 = at
	c8 = au
	c9 = W
	da = aL
	db = w
	dc = X
	dd = Y
	de = Z
	df = aa
	dg = ab
	dh = av
	di = ji
	dj = aN
	dk = aw
	dl = ac
	dm = ad
	goto O
bl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	goto v
eA:
	eq = 0
	m.StepsLeft = b - 1
	bD = Fn8434(m, 8496161, p, 25542999, eq, t, t, f, i, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bD
	if bD == eq {
		goto eB
	}
	if bD < i {
		goto eC
	}
	h8 = bD
eD:
	cu = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cu
	cv = 0
	cw = i - cu
	lN = base.B2i32(cw <= cv)
	if cw <= cv {
		goto eE
	}
	h9 = cw
eF:
	if cw <= cv {
		goto eG
	}
	ia = cu
eH:
	cx = cu
	H = f + ia<<1
	E = h9
	goto aa
bm:
	if base.B2i32(x <= 0)|f != 0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto bn
eB:
	cx = eq
	H = f
	E = i
	goto aa
eC:
	lL = 61
	*(*uint16)(unsafe.Add(a, uint32(f+bD<<1))) = uint16(lL)
	lM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h8 = lM
	goto eD
eE:
	h9 = cv
	goto eF
eG:
	ia = 0
	goto eH
bo:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto bp
bq:
	id = base.B2i32(er <= E)
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	be = cx
	cP = 0
	goto ab
a:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	mN = Fn8434(m, 8496161, p, 25543015, t, i8, i8, H, E, d)
	a = m.M
	b = m.StepsLeft
	bF = mN
	goto w
bt:
	lR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(lR)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ev
	lS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = lS
	goto ad
bu:
	base.MemoryCopy(m, s, w, eu)
	goto bv
bw:
	ii = cy | 32
	goto bx
by:
	ij = cz | 32
	goto bz
bA:
	ik = cA | 32
	goto bB
bC:
	il = cB | 32
	goto bD
bE:
	im = cC | 32
	goto bF
bG:
	in = cD | 32
	goto bH
bI:
	io = cE | 32
	goto bJ
bK:
	ip = cF | 32
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	o = I
	goto o
bN:
	ir = *(*int32)(unsafe.Add(a, uint32(j)+4))
	is = af + 8
	m.StepsLeft = b - 1
	it = Fn8891(m, ir+20, ew, af+4, is)
	a = m.M
	b = m.StepsLeft
	if it == -1 {
		goto eI
	}
	ma = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(j+12)))
	mc = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	md = Fn8846(m, ir, it, ma, -1, mb, mc, 0, I, d)
	a = m.M
	b = m.StepsLeft
	o = md
	goto o
am:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	o = I
	goto o
eI:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = iq
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+92)))
	if lX == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	lY = Fn8856(m, j, is, af+12, d)
	a = m.M
	b = m.StepsLeft
	lZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lZ {
		goto am
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	l6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	l8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	l9 = Fn8846(m, lY, l5, l6, -1, l7, l8, 0, I, d)
	a = m.M
	b = m.StepsLeft
	o = l9
	goto o
bO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	J = ax
	goto k
bP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	J = ax
	goto k
bR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	J = ax
	goto k
bT:
	m.StepsLeft = b - 1
	mq = Fn8843(m, k, bE, bb, cG, d)
	a = m.M
	b = m.StepsLeft
	J = mq
	goto k
bU:
	mn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	mo = Fn8894(m, mn+20, bE, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mp = Fn8843(m, k, mo, bb, cG, d)
	a = m.M
	b = m.StepsLeft
	J = mp
	goto k
bS:
	mk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	ml = Fn8892(m, mk+20, bE, bb, cH+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mm = Fn8843(m, k, ml, bb, cG, d)
	a = m.M
	b = m.StepsLeft
	J = mm
	goto k
bQ:
	mi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	mj = Fn8876(m, mi+20, bE, cG)
	a = m.M
	b = m.StepsLeft
	J = mj
	goto k
bV:
	if ex != 2 {
		ay = 0
		goto r
	}
	iu = -127
	*(*int32)(unsafe.Add(a, uint32(d))) = iu
	ey = iu
	goto bW
bX:
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if E < F {
		bc = F
		bd = 15
		goto q
	}
	iv = 0
	if iv < F {
		goto eJ
	}
	ix = ey
eK:
	if base.B2i32(F < iv)|base.B2i32(0 < ix) != 0 {
		ay = F
		goto r
	}
	if uint32(F) < uint32(E) {
		goto eL
	}
	if E == F {
		goto eM
	}
	iz = 15
eN:
	bc = F
	bd = iz
	goto q
eJ:
	iw = F << 1
	if iw != 0 {
		goto eO
	}
eP:
	mr = *(*int32)(unsafe.Add(a, uint32(d)))
	ix = mr
	goto eK
eO:
	base.MemoryCopy(m, H, J, iw)
	goto eP
eL:
	iy = 0
	*(*uint16)(unsafe.Add(a, uint32(H+F<<1))) = uint16(iy)
	ms = *(*int32)(unsafe.Add(a, uint32(d)))
	if ms == -124 {
		bc = F
		bd = iy
		goto q
	}
	ay = F
	goto r
eM:
	iz = -124
	goto eN
bY:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iC = u & 7
	if iC == 0 {
		goto eQ
	}
	ez = iB
	eA = H
	iD = iC
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	*(*uint16)(unsafe.Add(a, uint32(eA))) = uint16(mt)
	iE = eA + 2
	iF = 1
	iG = ez + iF
	iH = iD - iF
	if iH != 0 {
		ez = iG
		eA = iE
		iD = iH
		goto eR
	}
	iI = iG
	iJ = iE
	iK = u & -8
eS:
	if 8 <= uint32(u) {
		goto eT
	}
eU:
	mC = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = mC
	goto bZ
eQ:
	iI = iB
	iJ = H
	iK = u
	goto eS
eT:
	ag = iI
	ah = iJ
	iL = iK + 8
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(mu)
	iM = 2
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	*(*uint16)(unsafe.Add(a, uint32(ah+iM))) = uint16(mv)
	iN = 4
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+iM))))
	*(*uint16)(unsafe.Add(a, uint32(ah+iN))) = uint16(mw)
	iO = 6
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	*(*uint16)(unsafe.Add(a, uint32(ah+iO))) = uint16(mx)
	cI = 8
	my = int32(*(*uint8)(unsafe.Add(a, uint32(ag+iN))))
	*(*uint16)(unsafe.Add(a, uint32(ah+cI))) = uint16(my)
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ag+5))))
	*(*uint16)(unsafe.Add(a, uint32(ah+10))) = uint16(mz)
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(ag+iO))))
	*(*uint16)(unsafe.Add(a, uint32(ah+12))) = uint16(mA)
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(ag+7))))
	*(*uint16)(unsafe.Add(a, uint32(ah+14))) = uint16(mB)
	iP = iL - cI
	if cI < iP {
		ag = ag + cI
		ah = ah + 16
		iL = iP
		goto eV
	}
	goto eU
b0:
	iR = 0
	*(*uint16)(unsafe.Add(a, uint32(H+u<<1))) = uint16(iR)
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if mD == -124 {
		bc = u
		bd = iR
		goto q
	}
	ay = u
	goto r
b1:
	iS = -124
	goto b2
b3:
	cJ = iT
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	*(*int32)(unsafe.Add(a, uint32(cJ)+64)) = mE - 1
	iU = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if iU != 0 {
		cJ = iU
		goto eW
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	cL = iY
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	*(*int32)(unsafe.Add(a, uint32(cL)+64)) = mH - 1
	iZ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if iZ != 0 {
		cL = iZ
		goto eX
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto ce
cf:
	cN = i3
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	*(*int32)(unsafe.Add(a, uint32(cN)+64)) = mK - 1
	i4 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if i4 != 0 {
		cN = i4
		goto eY
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto ck
cl:
	ja = i
	goto cm
cn:
	jb = bv
	goto co
cp:
	jc = jb
	goto cq
cr:
	je = be - base.B2i32(cP == jd)
	goto cs
ey:
	jg = mQ
	goto ez
dI:
	if jk != Z {
		goto dK
	}
	jl = aa
	goto dJ
cu:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	goto cv
cw:
	jP = N
	P = a1
	jQ = A
	fi = G
	fj = bg
	fk = O
	goto cF
cx:
	mU = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if bg != 0 {
		goto eZ
	}
	dB = bI
e0:
	dC = A + 3
	dD = dB - dC
	fd = dD + a1
	if aS < fd {
		fh = N
		goto an
	}
	dE = az + a1<<1
	if dD <= 0 {
		goto e1
	}
	jv = 3
	jw = dD & jv
	if uint32(jv) <= uint32(dB-A-4) {
		goto e2
	}
	jF = dE
	jG = dC
e3:
	ff = bf + jG<<1
	fg = jF
	jH = jw
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
	*(*uint16)(unsafe.Add(a, uint32(fg))) = uint16(mZ)
	jI = 2
	jJ = fg + jI
	jK = jH - 1
	if jK != 0 {
		ff = ff + jI
		fg = jJ
		jH = jK
		goto e4
	}
	fh = jJ
an:
	aB = fh
	aC = fd
	aD = dB
	aE = G
	aF = O
	goto m
eZ:
	dB = mU
	goto e0
e1:
	aB = dE
	aC = fd
	aD = dC
	aE = G
	aF = O
	goto m
e2:
	dF = 0
	jx = dC
	jy = dD & 2147483644
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = dF + dE
	dH = dF + (bf + A<<1)
	jz = 6
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(dH+jz))))
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(mV)
	jA = 8
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(dH+jA))))
	*(*uint16)(unsafe.Add(a, uint32(dG+2))) = uint16(mW)
	fe = 4
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(dH+10))))
	*(*uint16)(unsafe.Add(a, uint32(dG+fe))) = uint16(mX)
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(dH+12))))
	*(*uint16)(unsafe.Add(a, uint32(dG+jz))) = uint16(mY)
	jB = dF + jA
	jC = jx + fe
	jD = jy - fe
	if jD != 0 {
		dF = jB
		jx = jC
		jy = jD
		goto e5
	}
	jE = jB + dE
	if jw == 0 {
		fh = jE
		goto an
	}
	jF = jE
	jG = jC
	goto e3
cy:
	jL = 0
	aB = N
	aC = jL
	aD = A
	aE = jL
	aF = O
	goto m
cz:
	aB = N
	aC = a1
	aD = A
	aE = G
	aF = O
	goto m
cA:
	aA = dr
	goto cB
cC:
	aB = N
	aC = aA
	aD = A
	aE = 0
	aF = 1
	goto m
cD:
	jO = dy
	goto cE
cG:
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	if base.B2i32(fl == 0)|base.B2i32(fl == 25542640) != 0 {
		goto e6
	}
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	m0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	jS = m0
e7:
	m.StepsLeft = b - 1
	m.T0[jS].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	goto P
e6:
	jS = jR
	goto e7
cH:
	jT = 0
	*(*uint16)(unsafe.Add(a, uint32(az+P<<1))) = uint16(jT)
	m2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if m2 == -124 {
		bJ = aj
		bK = ak
		bL = jT
		bM = P
		goto t
	}
	bh = ak
	bi = P
	goto p
cI:
	jU = -124
	goto cJ
}
func Fn10117(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f4, o, bN, f5, f6, bO, f7, bP, f8, bQ, f9, q, f, ga, gb, gc int32
	var gd, t, O, ge, i, gf, bR, bS, B, aI, bT, aJ, bU, gg, bV, bW int32
	var gh, aK, aL, gi, bX, gj, gk, bY, bZ, ae, gl, gm, gn, b0, af, b1 int32
	var b2, b3, b4, C, u, P, gp, j, gq, b5, b6, D, aM, b7, aN, b8 int32
	var gr, b9, ca, gs, aO, aP, gt, cb, gu, gv, cc, cd, ag, gw, gx, gy int32
	var ce, ah, cf, cg, ch, ci, E, v, Q, gz, k, gA, cj, ck, F, aQ int32
	var cl, aR, cm, gB, cn, co, gC, aS, aT, gD, cp, gE, gF, cq, cr, ai int32
	var gG, gH, gI, cs, aj, ct, cu, cv, cw, G, w, R, gJ, l, gK, cx int32
	var cy, H, aU, cz, aV, cA, gL, cB, cC, gM, aW, aX, gN, cD, gO, gP int32
	var cE, cF, ak, gQ, gR, gS, cG, al, cH, cI, cJ, cK, I, aY, gT, gU int32
	var gV, b, g, d, e, cL, aZ, cM, a0, a1, J, gW, gX, a2, am, a3 int32
	var a4, an, cN, cO, x, y, a5, cP, a6, cQ, K, cR, cS, gY, gZ, g0 int32
	var cT, a7, cU, a8, cV, g1, g2, g3, ao, S, g4, cW, cX, cY, g5, g6 int32
	var cZ, a9, ba, ap, bb, g7, c0, g8, c1, g9, c2, aq, ar, ha, c3, c4 int32
	var as, c5, c6, c7, hb, c8, hc, hd, bc, bd, c9, da, db, dc, be, he int32
	var dd, hf, hg, bf, de, df, dg, bg, hh, bh, dh, bi, hi, hj, di, n int32
	var hk, h, hl, hm, bj, dj, dk, dl, hn, bk, ho, dm, hp, hq, dn, hr int32
	var bl, hs, ht, hu, hv, do, bm, aa, hw, hx, dp, hy, hz, bn, r, hA int32
	var at, hB, dq, hC, dr, ds, hD, dt, du, hE, hF, hG, dv, hH, dw, hI int32
	var dx, hJ, dy, hK, bo, bp, dz, bq, dA, dB, hL, L, dC, dD, dE, hM int32
	var au, hN, dF, br, dG, dH, dI, dJ, N, bs, dK, dL, hO, dM, hP, dN int32
	var hQ, hR, dO, dP, ab, bt, bu, dQ, dR, dS, av, dT, bv, dU, aw, dV int32
	var dW, ax, dX, bw, ac, hS, bx, by, bz, dY, hT, hU, dZ, hV, d0, d1 int32
	var d2, hW, hX, hY, hZ, h0, h1, d3, bA, d4, h2, h3, h4, h5, h6, h7 int32
	var d5, d6, h8, h9, ia, d7, d8, d9, ib, ea, ic, eb, id, ec, ed, ee int32
	var ef, eg, eh, ie, ig, ih, ay, T, ii, ei, ej, ek, ij, ik, el, bB int32
	var em, il, en, im, eo, in, ep, p, az, eq, er, bC, io, es, et, eu int32
	var ip, bD, ev, iq, ew, ir, ex, ey, s, is, ez, bE, aA, it, iu, iv int32
	var eA, iw, eB, ix, eC, iy, bF, eD, iz, eE, iA, eF, eG, aB, iB, iC int32
	var iD, eH, iE, eI, iF, eJ, iG, eK, eL, iH, eM, iI, eN, eO, aC, iJ int32
	var iK, iL, eP, iM, eQ, iN, eR, iO, eS, iP, iQ, bG, iR, iS, aD, iT int32
	var eT, eU, iU, iV, iW, eV, iX, eW, iY, eX, z, A, iZ, U, bH, aE int32
	var eY, eZ, e0, i0, i1, i2, i3, e1, i4, e2, e3, e4, i5, i6, i7, aF int32
	var V, i8, e5, e6, e7, i9, ja, e8, jb, e9, jc, fa, jd, fb, je, W int32
	var jf, fc, fd, jg, fe, aG, ff, fg, bI, bJ, fh, fi, fj, fk, jh, fl int32
	var fm, fn, fo, ji, jj, jk, aH, X, jl, fp, fq, fr, jm, jn, fs, jo int32
	var ft, jp, fu, jq, fv, jr, js, fw, jt, fx, ju, fy, jv, jw, fz, jx int32
	var fA, jy, fB, jz, jA, jB, fC, jC, fD, jD, fE, jE, jF, fF, jG, fG int32
	var jH, fH, jI, jJ, fI, jK, fJ, jL, fK, jM, jN, fL, jO, fM, jP, fN int32
	var jQ, jR, fO, jS, fP, jT, fQ, jU, jV, fR, jW, fS, jX, fT, bK, bL int32
	var fU, jY, fV, jZ, fW, j0, fX, j1 int32
	var j2, j3, j4, j5, j6, j7, j8, j9, fY, Y, ka, kb, bM, kc int64
	var kd, Z, fZ, f0, f1, ad, f2, f3 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g5, hc, hf, hC, hD, hE, hN, hP, hW, hZ, h1, h3, h6, h8, ia, ic
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ij, iq, iz, iH, iJ, iP, iR, iU, i4, i9, jh, jm, jz
	f4 = m.G0
	o = f4 - 816
	m.G0 = o
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bN == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o)+812)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+808)) = 25542748
	q = o + 812
	m.StepsLeft = c - 1
	f = Fn9703(m, o+72, bN+8)
	a = m.M
	c = m.StepsLeft
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ga != 1 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if gb != 0 {
		goto a
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if gc != 1 {
		goto a
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	if gd&1 != 0 {
		goto a
	}
	t = f + 520
	O = 0
	ge = m.G0
	i = ge - 48
	m.G0 = i
	gf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if bR < O {
		goto Q
	}
	bS = bR >> 5
R:
	if bS == 0 {
		C = O
		goto c
	}
	B = 0
	aI = O
	bT = O
	aJ = O
	bU = O
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 0 {
		goto T
	}
	switch aJ {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bU
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aJ
	j2 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j3
	m.StepsLeft = c - 1
	Fn9733(m, i+32, i, t, q)
	a = m.M
	c = m.StepsLeft
	ae = 0
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if ae < gl {
		C = ae
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	af = *(*int32)(unsafe.Add(a, uint32(i)+44))
	b1 = 0
	b2 = 5
	if base.B2i32(b1 <= af)|base.B2i32(uint32(af+b2) < uint32(b2)) == b1 {
		goto W
	}
	if 0 <= b0 {
		B = b0
		aI = ae
		bT = af
		aJ = gm
		bU = gn
		goto S
	}
	C = ae
c:
	m.G0 = i + 48
	if C != 0 {
		goto a
	}
	u = f + 648
	P = 0
	gp = m.G0
	j = gp - 48
	m.G0 = j
	gq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if b5 < P {
		goto X
	}
	b6 = b5 >> 5
Y:
	if b6 == 0 {
		E = P
		goto d
	}
	D = 0
	aM = P
	b7 = P
	aN = P
	b8 = P
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 0 {
		goto aa
	}
	switch aN {
	case 0:
		goto ab
	default:
	case 2:
		goto ac
	}
j:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b7
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aN
	j4 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = j5
	m.StepsLeft = c - 1
	Fn9733(m, j+32, j, u, q)
	a = m.M
	c = m.StepsLeft
	ag = 0
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag < gw {
		E = ag
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(j)+40))
	gy = *(*int32)(unsafe.Add(a, uint32(j)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+44))
	cf = 0
	cg = 5
	if base.B2i32(cf <= ah)|base.B2i32(uint32(ah+cg) < uint32(cg)) == cf {
		goto ad
	}
	if 0 <= ce {
		D = ce
		aM = ag
		b7 = ah
		aN = gx
		b8 = gy
		goto Z
	}
	E = ag
d:
	m.G0 = j + 48
	if E != 0 {
		goto a
	}
	v = f + 172
	Q = 0
	gz = m.G0
	k = gz - 48
	m.G0 = k
	gA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cj = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if cj < Q {
		goto ae
	}
	ck = cj >> 5
af:
	if ck == 0 {
		G = Q
		goto e
	}
	F = 0
	aQ = Q
	cl = Q
	aR = Q
	cm = Q
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 0 {
		goto ah
	}
	switch aR {
	case 0:
		goto ai
	default:
	case 2:
		goto aj
	}
k:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aR
	j6 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = j7
	m.StepsLeft = c - 1
	Fn9733(m, k+32, k, v, q)
	a = m.M
	c = m.StepsLeft
	ai = 0
	gG = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai < gG {
		G = ai
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(k)+40))
	gI = *(*int32)(unsafe.Add(a, uint32(k)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	ct = 0
	cu = 5
	if base.B2i32(ct <= aj)|base.B2i32(uint32(aj+cu) < uint32(cu)) == ct {
		goto ak
	}
	if 0 <= cs {
		F = cs
		aQ = ai
		cl = aj
		aR = gH
		cm = gI
		goto ag
	}
	G = ai
e:
	m.G0 = k + 48
	if G != 0 {
		goto a
	}
	w = f + 300
	R = 0
	gJ = m.G0
	l = gJ - 48
	m.G0 = l
	gK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if cx < R {
		goto al
	}
	cy = cx >> 5
am:
	if cy == 0 {
		I = R
		goto f
	}
	H = 0
	aU = R
	cz = R
	aV = R
	cA = R
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H == 0 {
		goto ao
	}
	switch aV {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cz
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aV
	j8 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = j9
	m.StepsLeft = c - 1
	Fn9733(m, l+32, l, w, q)
	a = m.M
	c = m.StepsLeft
	ak = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak < gQ {
		I = ak
		goto f
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+32))
	al = *(*int32)(unsafe.Add(a, uint32(l)+44))
	cH = 0
	cI = 5
	if base.B2i32(cH <= al)|base.B2i32(uint32(al+cI) < uint32(cI)) == cH {
		goto ar
	}
	if 0 <= cG {
		H = cG
		aU = ak
		cz = al
		aV = gR
		cA = gS
		goto an
	}
	I = ak
f:
	m.G0 = l + 48
	if I == 0 {
		goto as
	}
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gT = *(*int32)(unsafe.Add(a, uint32(aY)+3476))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(aY)+3460))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = gU
	kd = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(f)+712)) = kd
as:
	gV = m.G0
	b = gV - 2896
	m.G0 = b
	g = o + 8
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(d)
	e = 25837860
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	fY = *(*int64)(unsafe.Add(a, uint32(f)+364))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+728))
	*(*uint16)(unsafe.Add(a, uint32(b)+2836)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2832)) = e
	a1 = 0
	m.StepsLeft = c - 1
	J = Fn8750(m, b+2832, f+372, a1)
	a = m.M
	c = m.StepsLeft
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	am = *(*int32)(unsafe.Add(a, uint32(f)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	an = *(*int32)(unsafe.Add(a, uint32(f)+80))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+84))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2828)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+2826)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+2764)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2636)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2632)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2572)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2568)) = e
	y = 25886168
	*(*int32)(unsafe.Add(a, uint32(b)+2564)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+2562)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2436)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2432)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2372)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2308)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2300)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+2298)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+2236)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2172)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2108)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2044)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2036)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+2034)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+1972)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1968)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1908)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1844)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1780)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1772)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+1770)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+1708)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1704)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1644)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1580)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+1506)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+1444)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1380)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1316)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1252)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+1242)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+1180)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1116)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+988)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+978)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+916)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+852)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+788)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+724)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = 25886224
	*(*uint8)(unsafe.Add(a, uint32(b)+710)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+648)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+584)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = y
	if a1 < a0 {
		goto at
	}
	a5 = a1
au:
	cP = 0
	if cP < cM {
		goto av
	}
	a6 = cP
aw:
	cQ = 0
	K = b + 712
	cR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cR == cQ {
		goto ax
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+710)) = uint8(gZ)
	m.StepsLeft = c - 1
	Fn9693(m, K, cR, f, q)
	a = m.M
	c = m.StepsLeft
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if g0 != 0 {
		goto ay
	}
	cT = K
az:
	a7 = cT
aA:
	cU = 0
	if cQ < cN {
		goto aB
	}
	a8 = cU
aC:
	cV = 100
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+16))
	m.StepsLeft = c - 1
	m.T0[g2].(func(*base.Module, int32, int32, int32))(m, b+384, a7, 256)
	a = m.M
	c = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if ao < 0 {
		goto aD
	}
	S = ao >> 5
aE:
	if S != 0 {
		goto aF
	}
	cZ = ao
aG:
	if cU < cO {
		goto aH
	}
	a9 = 0
aI:
	ba = 100
	if a5 < cV {
		goto aJ
	}
	ap = ba
aK:
	if a6 < cV {
		goto aL
	}
	bb = 100
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 25837860
	if cZ&4 == 0 {
		goto m
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	c0 = g7 - 4
	g8 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	if c1 != 0 {
		goto m
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	c2 = g9 - 4
	if c2 == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, c2)
	a = m.M
	c = m.StepsLeft
m:
	if a8 < ba {
		goto aN
	}
	aq = 100
aO:
	if am < ba {
		goto aP
	}
	ar = 100
aQ:
	Z = *(*float64)(unsafe.Add(a, uint32(f)+712))
	ha = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	c4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 25837860
	if bb != ap {
		goto aR
	}
	as = 0
aS:
	if a4 != -1 {
		goto aT
	}
	if base.F64_eq(Z, float64(0)) != 0 {
		goto E
	}
	df = 0
	if am < df {
		goto F
	}
	fZ = base.F64_add(Z, Z)
	if base.F64_le(fZ, float64(1)) == 0 {
		goto F
	}
	dg = -1
	f0 = fZ
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = dg + 1
	hh = base.B2i32(ar <= bg)
	if hh == 0 {
		goto aV
	}
aW:
	if ar <= bg {
		goto E
	}
F:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(bh)
	if base.I64_reinterpret_f64(Z) < Y {
		goto aX
	}
	bi = df
	ad = Z
aY:
	if base.F64_ne(ad, ad) != 0 {
		goto aZ
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ad)&9223372036854775807) {
		goto a0
	}
	di = b + 320
	m.StepsLeft = c - 1
	Fn9530(m, di, ad)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, di)
	a = m.M
	c = m.StepsLeft
G:
	n = b + 320
	hk = m.G0
	h = hk - 80
	m.G0 = h
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if hl != 0 {
		goto a1
	}
a2:
	m.G0 = h + 80
	do = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if do < bm {
		goto a3
	}
	aa = bm
a4:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if hw != 0 {
		goto a5
	}
a6:
	dp = aq - aa
	hy = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hy < dp {
		goto a7
	}
a8:
	m.StepsLeft = c - 1
	Fn9538(m, b+256, b+320)
	a = m.M
	c = m.StepsLeft
	hz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bn = int32(*(*int16)(unsafe.Add(a, uint32(b)+260)))
	if bn < 0 {
		goto a9
	}
	r = bn >> 5
ba:
	if r == 0 {
		goto n
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bn&2 != 0 {
		goto bb
	}
	at = hA
bc:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if hB == 45 {
		goto bd
	}
	dt = 0
	if dt < r {
		goto be
	}
	du = dt
bf:
	m.StepsLeft = c - 1
	hE = Fn8749(m, b+384, at, r>>31&r, du)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 25837860
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+260)))
	if hF&4 == 0 {
		goto o
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dv = hG - 4
	hH = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = hH - 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	if dw != 0 {
		goto o
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dx = hI - 4
	if dx == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, dx)
	a = m.M
	c = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25882208
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	if hJ != 1 {
		goto H
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dy == 25542640 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn1062(m, dy)
	a = m.M
	c = m.StepsLeft
H:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	bo = aa
	bp = hK
I:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bq = base.I32_extend16_s(bp)
	if bq < 0 {
		goto bg
	}
	dA = bq >> 5
bh:
	L = bo
	dC = dz
	dD = bq
	dE = dA
bi:
	if dE+L < aq {
		goto J
	}
	dH = dC
	dI = dD
bj:
	dJ = 100
	if dJ <= a9 {
		goto bk
	}
	N = a9
bl:
	bs = 0 - L
	if bs < N {
		goto bm
	}
	dO = dH
	dP = dI
	ab = L
bn:
	bt = 1
	if cL&bt != 0 {
		goto bo
	}
	bu = bt
bp:
	dQ = base.I32_extend16_s(dP)
	if dQ < 0 {
		goto bq
	}
	dR = dQ >> 5
br:
	dS = dR + ab
	if dS < bu {
		goto bs
	}
	av = dS
bt:
	dT = 100
	if dT <= a2 {
		goto bu
	}
	bv = a2
bv:
	if av < bv {
		goto bw
	}
	dU = av
bx:
	if 99 < a2 {
		goto by
	}
	aw = dU
bz:
	dV = 0 - ar
	if dV < ab {
		goto bA
	}
	dW = ab
bB:
	if 99 < am {
		goto bC
	}
	ax = dW
bD:
	if ax < aw {
		goto bE
	}
bF:
	if an == -1 {
		goto K
	}
	h7 = 69
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(h7)
	d5 = b + 320
	d6 = 1
	m.StepsLeft = c - 1
	h8 = Fn8749(m, g, d5, 0, d6)
	a = m.M
	c = m.StepsLeft
	if gW&d6 != 0 {
		goto bG
	}
bH:
	if an <= 0 {
		goto K
	}
	d7 = 100
	if d7 <= an {
		goto bI
	}
	d8 = an
bJ:
	d9 = d8
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ib = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(ib)
	ea = 1
	m.StepsLeft = c - 1
	ic = Fn8749(m, g, b+320, 0, ea)
	a = m.M
	c = m.StepsLeft
	eb = d9 - ea
	if eb != 0 {
		d9 = eb
		goto bK
	}
K:
	id = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ec = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	ed = b + 448
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if ee != 0 {
		goto bL
	}
	ef = K
bM:
	eg = 0
	if ee != 0 {
		goto bN
	}
	eh = 264
bO:
	ie = *(*int32)(unsafe.Add(a, uint32(eh+ed)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+16))
	m.StepsLeft = c - 1
	m.T0[ig].(func(*base.Module, int32, int32, int32))(m, b+320, ef, eg)
	a = m.M
	c = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b)+324)))
	if ay < 0 {
		goto bP
	}
	T = ay >> 5
bQ:
	if T != 0 {
		goto bR
	}
	el = ay
bS:
	bB = 0
	em = 5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25837860
	if el&4 == bB {
		goto p
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+336))
	en = il - 4
	im = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = im - 1
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	if eo != 0 {
		goto p
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ep = in - 4
	if ep == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, ep)
	a = m.M
	c = m.StepsLeft
p:
	if c3 < bB {
		goto bT
	}
	p = c3 >> (uint(em) % 32)
bU:
	if ec < bB {
		goto bV
	}
	az = ec >> (uint(em) % 32)
bW:
	eq = 0
	if base.I32_wrap_i64(fY)&1|base.B2i32(aZ <= eq) == eq {
		goto bX
	}
	U = p
	bH = az
bY:
	aE = b + 448
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if eY != 0 {
		goto bZ
	}
	eZ = K
b0:
	if eY != 0 {
		goto b1
	}
	e0 = 264
b2:
	i0 = *(*int32)(unsafe.Add(a, uint32(e0+aE)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+28))
	m.StepsLeft = c - 1
	i2 = m.T0[i1].(func(*base.Module, int32) int32)(m, eZ)
	a = m.M
	c = m.StepsLeft
	if i2 == 0 {
		goto g
	}
	i3 = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(i3)
	e1 = b + 320
	m.StepsLeft = c - 1
	i4 = Fn8749(m, g, e1, 0, 1)
	a = m.M
	c = m.StepsLeft
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if e2 != 0 {
		goto b3
	}
	e3 = K
b4:
	if e2 != 0 {
		goto b5
	}
	e4 = 264
b6:
	i5 = *(*int32)(unsafe.Add(a, uint32(e4+aE)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+16))
	m.StepsLeft = c - 1
	m.T0[i6].(func(*base.Module, int32, int32, int32))(m, e1, e3, 768)
	a = m.M
	c = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(b)+324)))
	if aF < 0 {
		goto b7
	}
	V = aF >> 5
b8:
	if V != 0 {
		goto b9
	}
	e8 = aF
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25837860
	if e8&4 == 0 {
		goto q
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+336))
	e9 = jb - 4
	jc = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = jc - 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if fa != 0 {
		goto q
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fb = jd - 4
	if fb == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, fb)
	a = m.M
	c = m.StepsLeft
q:
	je = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+324)) = uint16(je)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25837860
	m.StepsLeft = c - 1
	W = Fn8750(m, b+320, g, 0)
	a = m.M
	c = m.StepsLeft
	if U != bH {
		goto cb
	}
cc:
	fl = b + 448
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if fm != 0 {
		goto cd
	}
	fn = K
ce:
	if fm != 0 {
		goto cf
	}
	fo = 264
cg:
	ji = *(*int32)(unsafe.Add(a, uint32(fo+fl)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+16))
	m.StepsLeft = c - 1
	m.T0[jj].(func(*base.Module, int32, int32, int32))(m, b+256, fn, 512)
	a = m.M
	c = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(b)+260)))
	if aH < 0 {
		goto ch
	}
	X = aH >> 5
ci:
	if X != 0 {
		goto cj
	}
	fs = aH
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 25837860
	if fs&4 == 0 {
		goto r
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ft = jo - 4
	jp = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = jp - 1
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fu != 0 {
		goto r
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fv = jq - 4
	if fv == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, fv)
	a = m.M
	c = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(W))) = 25837860
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	if jr&4 == 0 {
		goto g
	}
	js = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fw = js - 4
	jt = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = jt - 1
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	if fx != 0 {
		goto g
	}
	ju = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fy = ju - 4
	if fy == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, fy)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 25837860
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	if jv&4 == 0 {
		goto s
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+400))
	fz = jw - 4
	jx = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = jx - 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	if fA != 0 {
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+400))
	fB = jy - 4
	if fB == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, fB)
	a = m.M
	c = m.StepsLeft
s:
	m.StepsLeft = c - 1
	jz = Fn9544(m, K)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 25886168
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+648)))
	if jA&4 == 0 {
		goto t
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+660))
	fC = jB - 4
	jC = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = jC - 1
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	if fD != 0 {
		goto t
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+660))
	fE = jD - 4
	if fE == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, fE)
	a = m.M
	c = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 25837860
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+584)))
	if jE&4 == 0 {
		goto u
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+596))
	fF = jF - 4
	jG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = jG - 1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	if fG != 0 {
		goto u
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+596))
	fH = jH - 4
	if fH == 25542640 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, fH)
	a = m.M
	c = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 25837860
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+520)))
	if jI&4 == 0 {
		goto v
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+532))
	fI = jJ - 4
	jK = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = jK - 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fJ != 0 {
		goto v
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+532))
	fK = jL - 4
	if fK == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, fK)
	a = m.M
	c = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 25837860
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+456)))
	if jM&4 == 0 {
		goto w
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+468))
	fL = jN - 4
	jO = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = jO - 1
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	if fM != 0 {
		goto w
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+468))
	fN = jP - 4
	if fN == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, fN)
	a = m.M
	c = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = 25837860
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2836)))
	if jQ&4 == 0 {
		goto x
	}
	jR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fO = jR - 4
	jS = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = jS - 1
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	if fP != 0 {
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fQ = jT - 4
	if fQ == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, fQ)
	a = m.M
	c = m.StepsLeft
x:
	m.G0 = b + 2896
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if jU&4 == 0 {
		goto y
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fR = jV - 4
	jW = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = jW - 1
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	if fS != 0 {
		goto y
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fT = jX - 4
	if fT == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, fT)
	a = m.M
	c = m.StepsLeft
y:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(bK)
	bL = base.I32_extend16_s(bK)
	if bK&2 != 0 {
		goto cl
	}
	kc = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = kc
	if 0 <= bL {
		goto h
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j1
h:
	m.StepsLeft = c - 1
	Fn9704(m, f)
	a = m.M
	c = m.StepsLeft
cm:
	m.G0 = o + 816
	m.StepsLeft = c
	return l1
P:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if f5&4 == 0 {
		goto z
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = f6 - 4
	f7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto z
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = f8 - 4
	if bQ == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, bQ)
	a = m.M
	c = m.StepsLeft
z:
	f9 = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(f9)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto cm
Q:
	bS = gf
	goto R
T:
	gg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if bV < 0 {
		goto cn
	}
	bW = bV >> 5
co:
	if 0 < bW {
		goto i
	}
	C = aI
	goto c
cn:
	bW = gg
	goto co
U:
	gk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if bY < 0 {
		goto cp
	}
	bZ = bY >> 5
cq:
	if bZ <= B {
		C = aI
		goto c
	}
	goto i
V:
	gh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if aK < 0 {
		goto cr
	}
	aL = aK >> 5
cs:
	if base.B2i32(uint32(aL) <= uint32(B))|base.B2i32(B != aL-1) != 0 {
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aK&2 != 0 {
		goto ct
	}
	bX = gi
cu:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1+bX))))
	if gj != 39 {
		goto i
	}
	C = 0
	goto c
cr:
	aL = gh
	goto cs
ct:
	bX = f + 526
	goto cu
cp:
	bZ = gk
	goto cq
W:
	b3 = af + 15
	b4 = 0
	if base.B2i32(9 < uint32(b3))|base.B2i32(int32(1)<<(uint(b3)%32)&993 == b4) == b4 {
		goto cv
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	C = 1
	goto c
X:
	b6 = gq
	goto Y
aa:
	gr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if b9 < 0 {
		goto cw
	}
	ca = b9 >> 5
cx:
	if 0 < ca {
		goto j
	}
	E = aM
	goto d
cw:
	ca = gr
	goto cx
ab:
	gv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if cc < 0 {
		goto cy
	}
	cd = cc >> 5
cz:
	if cd <= D {
		E = aM
		goto d
	}
	goto j
ac:
	gs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if aO < 0 {
		goto cA
	}
	aP = aO >> 5
cB:
	if base.B2i32(uint32(aP) <= uint32(D))|base.B2i32(D != aP-1) != 0 {
		goto j
	}
	gt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aO&2 != 0 {
		goto cC
	}
	cb = gt
cD:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1+cb))))
	if gu != 39 {
		goto j
	}
	E = 0
	goto d
cA:
	aP = gs
	goto cB
cC:
	cb = f + 654
	goto cD
cy:
	cd = gv
	goto cz
ad:
	ch = ah + 15
	ci = 0
	if base.B2i32(9 < uint32(ch))|base.B2i32(int32(1)<<(uint(ch)%32)&993 == ci) == ci {
		goto cE
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	E = 1
	goto d
ae:
	ck = gA
	goto af
ah:
	gB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cn = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if cn < 0 {
		goto cF
	}
	co = cn >> 5
cG:
	if 0 < co {
		goto k
	}
	G = aQ
	goto e
cF:
	co = gB
	goto cG
ai:
	gF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if cq < 0 {
		goto cH
	}
	cr = cq >> 5
cI:
	if cr <= F {
		G = aQ
		goto e
	}
	goto k
aj:
	gC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if aS < 0 {
		goto cJ
	}
	aT = aS >> 5
cK:
	if base.B2i32(uint32(aT) <= uint32(F))|base.B2i32(F != aT-1) != 0 {
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aS&2 != 0 {
		goto cL
	}
	cp = gD
cM:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+cp))))
	if gE != 39 {
		goto k
	}
	G = 0
	goto e
cJ:
	aT = gC
	goto cK
cL:
	cp = f + 178
	goto cM
cH:
	cr = gF
	goto cI
ak:
	cv = aj + 15
	cw = 0
	if base.B2i32(9 < uint32(cv))|base.B2i32(int32(1)<<(uint(cv)%32)&993 == cw) == cw {
		goto cN
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	G = 1
	goto e
al:
	cy = gK
	goto am
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cB = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if cB < 0 {
		goto cO
	}
	cC = cB >> 5
cP:
	if 0 < cC {
		goto l
	}
	I = aU
	goto f
cO:
	cC = gL
	goto cP
ap:
	gP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if cE < 0 {
		goto cQ
	}
	cF = cE >> 5
cR:
	if cF <= H {
		I = aU
		goto f
	}
	goto l
aq:
	gM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if aW < 0 {
		goto cS
	}
	aX = aW >> 5
cT:
	if base.B2i32(uint32(aX) <= uint32(H))|base.B2i32(H != aX-1) != 0 {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aW&2 != 0 {
		goto cU
	}
	cD = gN
cV:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1+cD))))
	if gO != 39 {
		goto l
	}
	I = 0
	goto f
cS:
	aX = gM
	goto cT
cU:
	cD = f + 306
	goto cV
cQ:
	cF = gP
	goto cR
ar:
	cJ = al + 15
	cK = 0
	if base.B2i32(9 < uint32(cJ))|base.B2i32(int32(1)<<(uint(cJ)%32)&993 == cK) == cK {
		goto cW
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	I = 1
	goto f
at:
	a5 = a0
	goto au
av:
	a6 = cM
	goto aw
ax:
	cS = b + 448
	m.StepsLeft = c - 1
	Fn9692(m, cS, f, q)
	a = m.M
	c = m.StepsLeft
	gY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2828)) = uint8(gY)
	a7 = cS
	goto aA
ay:
	cT = b + 448
	goto az
aB:
	a8 = cN
	goto aC
aD:
	S = g3
	goto aE
aF:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if ao&2 != 0 {
		goto cX
	}
	cW = g4
cY:
	cX = 0
	if cX < S {
		goto cZ
	}
	cY = cX
c0:
	m.StepsLeft = c - 1
	g5 = Fn8749(m, g, cW, S>>31&S, cY)
	a = m.M
	c = m.StepsLeft
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	cZ = g6
	goto aG
cX:
	cW = b + 390
	goto cY
cZ:
	cY = S
	goto c0
aH:
	a9 = cO
	goto aI
aJ:
	ap = a5
	goto aK
aL:
	bb = a6
	goto aM
aN:
	aq = a8
	goto aO
aP:
	ar = am
	goto aQ
aR:
	as = bb
	goto aS
E:
	dB = 0
	hL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	L = dB
	dC = hL
	dD = 2
	dE = dB
	goto bi
aT:
	c5 = 0
	if c5 < a3 {
		goto c1
	}
	c9 = c5
	da = c4
c2:
	db = 0
	dc = 100
	if dc <= a4 {
		goto c3
	}
	be = a4
c4:
	if be <= c9 {
		bo = db
		bp = da
		goto I
	}
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	he = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(he)
	dd = 0
	m.StepsLeft = c - 1
	hf = Fn8749(m, b+384, b+320, dd, 1)
	a = m.M
	c = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if bf < dd {
		goto c6
	}
	de = bf >> 5
c7:
	if de < be {
		goto c5
	}
	bo = db
	bp = bf
	goto I
c1:
	c6 = 100
	if c6 <= a3 {
		goto c8
	}
	c7 = a3
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hb = 64
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(hb)
	c8 = 0
	m.StepsLeft = c - 1
	hc = Fn8749(m, b+384, b+320, c8, 1)
	a = m.M
	c = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if bc < c8 {
		goto c9
	}
	bd = bc >> 5
da:
	if bd < c7 {
		goto L
	}
	c9 = bd
	da = bc
	goto c2
c8:
	c7 = c6
	goto L
c9:
	bd = hd
	goto da
c3:
	be = dc
	goto c4
c6:
	de = hg
	goto c7
aV:
	f1 = base.F64_mul(f0, float64(10))
	if base.F64_le(f1, float64(1)) != 0 {
		dg = bg
		f0 = f1
		goto aU
	}
	goto aW
aX:
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(dh)
	bi = dh
	ad = base.F64_neg(Z)
	goto aY
aZ:
	hi = bi | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(hi)
	goto G
a0:
	hj = bi | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(hj)
	goto G
a1:
	hm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	f2 = *(*float64)(unsafe.Add(a, uint32(n)+24))
	if base.F64_ne(f2, float64(0)) != 0 {
		goto db
	}
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = dm
	hp = 48
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(hp)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dm
M:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	if hq == 1 {
		goto dc
	}
dd:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bl
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bl
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bM
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = bM
	hs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ht = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = c - 1
	Fn9531(m, n, h+32, hs, ht)
	a = m.M
	c = m.StepsLeft
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+57)) = uint8(hu)
	hv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = hv + hm
	goto a2
db:
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 18
	bj = h + 32
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = bj
	ka = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ka
	f3 = base.F64_abs(f2)
	dj = 0
	dk = h + 28
	dl = h + 24
	m.StepsLeft = c - 1
	hn = Fn10887(m, f3, dj, dj, h+16, dk, dl)
	a = m.M
	c = m.StepsLeft
	if hn != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bj
	kb = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = kb
	bk = 0
	m.StepsLeft = c - 1
	Fn10875(m, f3, bk, bk, h+8, dk, dl)
	a = m.M
	c = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*uint8)(unsafe.Add(a, uint32(bj+ho))) = uint8(bk)
	goto M
dc:
	dn = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if dn != 25542640 {
		goto de
	}
df:
	hr = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+56)) = uint8(hr)
	goto dd
de:
	m.StepsLeft = c - 1
	Fn1062(m, dn)
	a = m.M
	c = m.StepsLeft
	goto df
a3:
	aa = do
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bm - aa
	hx = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hx - aa
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dp
	goto a8
a9:
	r = hz
	goto ba
bb:
	at = b + 262
	goto bc
bd:
	dq = r - 1
	if dq == 0 {
		goto n
	}
	hC = base.B2i32(0 < r)
	if 0 < r {
		goto dg
	}
	dr = r
dh:
	if 0 < r {
		goto di
	}
	ds = 0
dj:
	m.StepsLeft = c - 1
	hD = Fn8749(m, b+384, at, dr, ds)
	a = m.M
	c = m.StepsLeft
	goto n
dg:
	dr = 1
	goto dh
di:
	ds = dq
	goto dj
be:
	du = r
	goto bf
bg:
	dA = dz
	goto bh
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hM = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(hM)
	au = 0
	m.StepsLeft = c - 1
	hN = Fn8759(m, b+384, au, au, b+320, au, 1)
	a = m.M
	c = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	br = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if br < au {
		goto dk
	}
	dG = br >> 5
dl:
	if dG+L < aq {
		goto J
	}
	dH = dF
	dI = br
	goto bj
dk:
	dG = dF
	goto dl
bk:
	N = dJ
	goto bl
bm:
	dK = 1
	dL = L + dK
dm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hO = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(hO)
	dM = 1
	m.StepsLeft = c - 1
	hP = Fn8749(m, b+384, b+320, 0, dM)
	a = m.M
	c = m.StepsLeft
	dN = dL - dM
	if dK-N < dN {
		dL = dN
		goto dm
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+392))
	dO = hR
	dP = hQ
	ab = 0 - N
	goto bn
bo:
	bu = ap + as + bt
	goto bp
bq:
	dR = dO
	goto br
bs:
	av = bu
	goto bt
bu:
	bv = dT
	goto bv
bw:
	dU = bv
	goto bx
by:
	aw = av
	goto bz
bA:
	dW = dV
	goto bB
bC:
	ax = ab
	goto bD
bE:
	if N < bs {
		goto dn
	}
	dX = bs
do:
	bw = L + dX - aw - N
	ac = aw
dp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if bx < 0 {
		goto dq
	}
	by = bx >> 5
dr:
	bz = by + bw
	dY = 0
	if base.B2i32(dY <= bz)&base.B2i32(bz < by) == dY {
		goto ds
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if bx&2 != 0 {
		goto dt
	}
	dZ = hU
du:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1+dZ))))
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(hV)
dv:
	d0 = b + 320
	d1 = 0
	d2 = 1
	m.StepsLeft = c - 1
	hW = Fn8749(m, g, d0, d1, d2)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(ac == d2)&(base.B2i32(ax < 0)|gX) == d1 {
		goto N
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	if hX == 1 {
		goto dw
	}
	h0 = 46
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(h0)
	m.StepsLeft = c - 1
	h1 = Fn8749(m, g, b+320, 0, 1)
	a = m.M
	c = m.StepsLeft
N:
	d3 = 1
	bA = ac - d3
	if cL&d3 == 0 {
		goto A
	}
	d4 = ac + (as ^ -1)
	if d4|base.B2i32(ac < 2) == 0 {
		goto dx
	}
dy:
	if base.B2i32(a0 <= 0)|base.B2i32(bA <= as) != 0 {
		goto A
	}
	h4 = base.I32_rem_u_s(d4, ap)
	if h4 != 0 {
		goto A
	}
	h5 = 44
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(h5)
	m.StepsLeft = c - 1
	h6 = Fn8749(m, g, b+320, 0, 1)
	a = m.M
	c = m.StepsLeft
A:
	if ax < bA {
		bw = bw + 1
		ac = bA
		goto dp
	}
	goto bF
dn:
	dX = N
	goto do
dq:
	by = hS
	goto dr
ds:
	hT = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(hT)
	goto dv
dt:
	dZ = b + 390
	goto du
dw:
	hY = 164
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(hY)
	m.StepsLeft = c - 1
	hZ = Fn8749(m, g, d0, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto N
dx:
	h2 = 44
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(h2)
	m.StepsLeft = c - 1
	h3 = Fn8749(m, g, b+320, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto dy
bG:
	h9 = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(h9)
	m.StepsLeft = c - 1
	ia = Fn8749(m, g, d5, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto bH
bI:
	d8 = d7
	goto bJ
bL:
	ef = ed
	goto bM
bN:
	eh = eg
	goto bO
bP:
	T = ih
	goto bQ
bR:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ay&2 != 0 {
		goto dz
	}
	ei = ii
dA:
	ej = 0
	if ej < T {
		goto dB
	}
	ek = ej
dC:
	m.StepsLeft = c - 1
	ij = Fn8749(m, g, ei, T>>31&T, ek)
	a = m.M
	c = m.StepsLeft
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(b)+324)))
	el = ik
	goto bS
dz:
	ei = b + 326
	goto dA
dB:
	ek = T
	goto dC
bT:
	p = ha
	goto bU
bV:
	az = id
	goto bW
bX:
	er = 100
	if er <= aZ {
		goto dD
	}
	bC = aZ
dE:
	io = *(*int32)(unsafe.Add(a, uint32(g)+8))
	es = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if es < 0 {
		goto dF
	}
	et = es >> 5
dG:
	if et < bC {
		goto dH
	}
	s = az
dI:
	switch base.I32_wrap_i64(int64(uint64(fY) >> 32)) {
	case 0:
		goto dJ
	case 1:
		goto dK
	case 2:
		goto dL
	case 3:
		goto dM
	default:
		z = p
		A = s
	}
b:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 < iZ {
		goto g
	}
	U = z
	bH = A
	goto bY
dD:
	bC = er
	goto dE
dF:
	et = io
	goto dG
dH:
	eu = az
dN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ip = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(ip)
	bD = 0
	ev = 1
	m.StepsLeft = c - 1
	iq = Fn8759(m, g, p, bD, b+320, bD, ev)
	a = m.M
	c = m.StepsLeft
	ew = eu + ev
	ir = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ex = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ex < bD {
		goto dO
	}
	ey = ex >> 5
dP:
	if ey < bC {
		eu = ew
		goto dN
	}
	s = ew
	goto dI
dO:
	ey = ir
	goto dP
dM:
	iQ = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(iQ)
	bG = 0
	m.StepsLeft = c - 1
	iR = Fn8749(m, g, b+320, bG, 1)
	a = m.M
	c = m.StepsLeft
	iS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(iS)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	m.StepsLeft = c - 1
	aD = Fn8750(m, b, J, bG)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eT = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if eT < bG {
		goto dQ
	}
	eU = eT >> 5
dR:
	m.StepsLeft = c - 1
	iU = Fn9829(m, aD, g, eU)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD))) = 25837860
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iV&4 == 0 {
		z = p
		A = s
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	eV = iW - 4
	iX = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = iX - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		z = p
		A = s
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	eX = iY - 4
	if eX == 25542640 {
		z = p
		A = s
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, eX)
	a = m.M
	c = m.StepsLeft
	z = p
	A = s
	goto b
dL:
	iI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(iI)
	eN = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eN
	eO = 0
	m.StepsLeft = c - 1
	aC = Fn8750(m, b - -64, J, eO)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	iJ = Fn9829(m, aC, g, s)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC))) = eN
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if iK&4 == eO {
		goto B
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	eP = iL - 4
	iM = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = iM - 1
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	if eQ != 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	eR = iN - 4
	if eR == 25542640 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, eR)
	a = m.M
	c = m.StepsLeft
B:
	iO = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(iO)
	eS = 0
	m.StepsLeft = c - 1
	iP = Fn8759(m, g, s, eS, b+320, eS, 1)
	a = m.M
	c = m.StepsLeft
	z = p
	A = s
	goto b
dK:
	iA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(iA)
	eF = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eF
	eG = 0
	m.StepsLeft = c - 1
	aB = Fn8750(m, b+128, J, eG)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	iB = Fn9829(m, aB, g, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB))) = eF
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if iC&4 == eG {
		goto C
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	eH = iD - 4
	iE = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = iE - 1
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	if eI != 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	eJ = iF - 4
	if eJ == 25542640 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn1062(m, eJ)
	a = m.M
	c = m.StepsLeft
C:
	iG = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(iG)
	eK = 0
	eL = 1
	m.StepsLeft = c - 1
	iH = Fn8759(m, g, p, eK, b+320, eK, eL)
	a = m.M
	c = m.StepsLeft
	eM = iB + eL
	z = p + eM
	A = eM + s
	goto b
dJ:
	is = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(is)
	ez = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ez
	bE = 0
	m.StepsLeft = c - 1
	aA = Fn8750(m, b+192, J, bE)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	it = Fn9829(m, aA, g, bE)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA))) = ez
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if iu&4 == bE {
		goto D
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	eA = iv - 4
	iw = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = iw - 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	if eB != 0 {
		goto D
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	eC = ix - 4
	if eC == 25542640 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn1062(m, eC)
	a = m.M
	c = m.StepsLeft
D:
	iy = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(iy)
	bF = 0
	eD = 1
	m.StepsLeft = c - 1
	iz = Fn8759(m, g, bF, bF, b+320, bF, eD)
	a = m.M
	c = m.StepsLeft
	eE = it + eD
	z = p + eE
	A = eE + s
	goto b
dQ:
	eU = iT
	goto dR
bZ:
	eZ = aE
	goto b0
b1:
	e0 = 0
	goto b2
b3:
	e3 = aE
	goto b4
b5:
	e4 = 0
	goto b6
b7:
	V = i7
	goto b8
b9:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aF&2 != 0 {
		goto dS
	}
	e5 = i8
dT:
	e6 = 0
	if e6 < V {
		goto dU
	}
	e7 = e6
dV:
	m.StepsLeft = c - 1
	i9 = Fn8749(m, g, e5, V>>31&V, e7)
	a = m.M
	c = m.StepsLeft
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(b)+324)))
	e8 = ja
	goto ca
dS:
	e5 = b + 326
	goto dT
dU:
	e7 = V
	goto dV
cb:
	jf = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+324)))
	if fc&2 != 0 {
		goto dW
	}
	fd = jf
dX:
	jg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fe = base.I32_extend16_s(fc)
	if fe < 0 {
		goto dY
	}
	aG = fe >> 5
dZ:
	if U < aG {
		goto d0
	}
	ff = aG
d1:
	fg = 0
	if fg <= U {
		goto d2
	}
	bI = fg
d3:
	bJ = bH - U
	fh = aG - bI
	if bJ < fh {
		goto d4
	}
	fi = fh
d5:
	fj = 0
	if fj <= bJ {
		goto d6
	}
	fk = fj
d7:
	m.StepsLeft = c - 1
	jh = Fn8749(m, g, fd, bI, fk)
	a = m.M
	c = m.StepsLeft
	goto cc
dW:
	fd = W + 6
	goto dX
dY:
	aG = jg
	goto dZ
d0:
	ff = U
	goto d1
d2:
	bI = ff
	goto d3
d4:
	fi = bJ
	goto d5
d6:
	fk = fi
	goto d7
cd:
	fn = fl
	goto ce
cf:
	fo = 0
	goto cg
ch:
	X = jk
	goto ci
cj:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aH&2 != 0 {
		goto d8
	}
	fp = jl
d9:
	fq = 0
	if fq < X {
		goto ea
	}
	fr = fq
eb:
	m.StepsLeft = c - 1
	jm = Fn8749(m, g, fp, X>>31&X, fr)
	a = m.M
	c = m.StepsLeft
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+260)))
	fs = jn
	goto ck
d8:
	fp = b + 262
	goto d9
ea:
	fr = X
	goto eb
cl:
	if l1 == o+8 {
		goto O
	}
	fU = bL >> 5 << 1
	if fU == 0 {
		goto O
	}
	base.MemoryCopy(m, l1+6, o+14, fU)
O:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25837860
	if bL&4 == 0 {
		goto h
	}
	jY = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fV = jY - 4
	jZ = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = jZ - 1
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if fW != 0 {
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fX = j0 - 4
	if fX == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, fX)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn10936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, hM, h, hN, hO, dr, ds, ba, dt, hP, hQ, hR, du, dv, bb, hS int32
	var i, hT, hU, hV, hW, hX, hY, hZ, h0, dw, h1, dx, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, id, B, bc, dy, dz, ac, ie, dA, ig int32
	var d, dB, bd, ih, dC, c, ii, ij, dD, C, ik, il, im, in, io, ip int32
	var iq, dE, x, ir, is, it, iu, iv, iw, ix, iy, iz, iA, dF, D, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, dG, y, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, dH, ad, iW, iX, iY, iZ, i0, dI, dJ, i1 int32
	var be, i2, dK, i3, i4, dL, bf, bg, bh, dM, dN, dO, bi, aD, dP, i5 int32
	var bj, i6, dQ, i7, i8, dR, bk, bl, bm, dS, dT, dU, bn, dV, dW, i9 int32
	var bo, ja, dX, jb, jc, dY, bp, bq, br, dZ, d0, d1, bs, d2, d3, jd int32
	var bt, je, d4, jf, jg, d5, bu, bv, bw, d6, d7, d8, bx, aE, d9, jh int32
	var by, ji, ea, jj, jk, eb, bz, bA, bB, ec, ed, ee, bC, ef, eg, jl int32
	var bD, jm, eh, jn, jo, ei, bE, bF, bG, ej, ek, el, bH, em, en, jp int32
	var bI, jq, eo, jr, js, ep, bJ, bK, bL, eq, er, es, bM, et, eu, jt int32
	var bN, ju, ev, jv, jw, ew, bO, bP, bQ, ex, ey, ez, bR, eA, eB, jx int32
	var bS, jy, eC, jz, jA, eD, bT, bU, bV, eE, eF, eG, bW, eH, eI, eJ int32
	var jB, bX, jC, eK, jD, jE, eL, bY, bZ, b0, eM, eN, eO, b1, eP, eQ int32
	var jF, b2, jG, eR, jH, jI, eS, b3, b4, b5, eT, eU, eV, b6, b7, q int32
	var j, jJ, eW, jK, jL, jM, eX, eY, eZ, b8, jN, jO, jP, jQ, jR, e0 int32
	var K, e1, jS, e2, e3, ae, e4, T, jT, v, t, jU, b9, e5, ca, cb int32
	var cc, aF, e6, cd, ce, e7, jV, cf, U, jW, cg, aG, jX, e8, at, jY int32
	var e9, jZ, j0, fa, j1, fb, ch, ci, j2, fc, j3, af, j4, au, cj, fd int32
	var ck, fe, j5, j6, j7, j8, k, ff, j9, ka, fg, kb, kc, kd, ke, cl int32
	var fh, kf, kg, kh, cm, ki, kj, kk, cn, fi, co, cp, cq, aH, fj, cr int32
	var cs, fk, fl, fm, fn, ct, aI, kl, cu, l, km, g, V, aJ, kn, av int32
	var n, ko, kp, aK, kq, cv, E, kr, ag, ks, fo, cw, cx, kt, fp, ku int32
	var kv, kw, cy, cz, cA, kx, fq, ky, kz, fr, fs, ft, kA, aw, cB, fu int32
	var cC, fv, kB, fw, F, kC, ah, kD, fx, cD, cE, kE, fy, kF, kG, kH int32
	var fz, cF, cG, kI, fA, kJ, G, kK, ai, kL, fB, cH, cI, kM, fC, kN int32
	var kO, kP, fD, cJ, cK, kQ, fE, kR, L, aj, kS, fF, cL, cM, kT, fG int32
	var kU, kV, kW, kX, ax, cN, fH, cO, fI, kY, kZ, k0, aL, fJ, aM, k1 int32
	var k2, fK, fL, k3, cP, k4, k5, k6, fM, k7, fN, k8, k9, aN, N, la int32
	var lb, lc, ld, fO, le, lf, fP, lg, H, lh, li, lj, lk, fQ, fR, ll int32
	var fS, fT, cQ, I, lm, ln, cR, lo, lp, lq, fU, fV, lr, cS, ls, lt int32
	var lu, fW, aO, lv, fX, cT, fY, cU, fZ, cV, f0, lw, f1, f2, f3, f4 int32
	var z, lx, O, ly, lz, lA, lB, lC, lD, lE, f5, lF, lG, lH, lI, lJ int32
	var cW, lK, lL, u, f6, P, lM, r, cX, cY, ak, f7, lN, W, f8, lO int32
	var cZ, ay, aP, e, c0, f9, aQ, lP, aR, lQ, aS, c1, ga, gb, gc, lR int32
	var lS, gd, ge, lT, lU, aT, lV, lW, gf, lX, lY, lZ, gg, l3, l4, al int32
	var am, c2, l5, l6, X, gh, l7, c3, az, aU, f, c4, gi, aV, l8, aW int32
	var l9, aX, c5, gj, gk, gl, ma, mb, gm, gn, mc, md, aY, me, mf, gp int32
	var mg, mh, mi, gq, mj, mk, an, ao, c6, ml, mm, gr, gs, c7, mn, mo int32
	var gt, gu, gv, gw, mp, gx, mq, gy, mr, J, ap, w, aZ, gz, aq, gA int32
	var gB, ms, gC, mt, mu, mv, c8, c9, gD, gE, da, gF, gG, mw, gH, gI int32
	var gJ, a0, mx, gK, gL, gM, gN, gO, gP, my, mz, gQ, mA, gR, mB, mC int32
	var a1, mD, db, gS, dc, mE, mF, aA, gT, dd, mG, mH, gU, de, df, o int32
	var gV, mI, s, mJ, gW, gX, dg, gY, gZ, g0, g1, mK, a2, a3, a4, g2 int32
	var dh, mL, Y, Z, g3, g4, di, mM, g5, mN, dj, g6, mO, g7, dk, mP int32
	var g8, g9, ha, hb, dl, mQ, hc, mR, hd, he, hf, aa, mS, mT, mU, mV int32
	var dm, Q, ar, a5, hg, as, hh, hi, mW, hj, mX, mY, mZ, dn, do, hk int32
	var hl, dp, hm, hn, m0, ho, hp, hq, a6, m1, hr, hs, ht, hu, hv, hw int32
	var m2, m3, hx, m4, hy, m5, m6, a7, hz, aB, hA, A, m7, m8, hB, hC int32
	var hD, hE, m9, na int32
	var nb, a8, hF, dq, nc, R, ab, hG, a9, hH, hI, aC, hJ, nd, hK int64
	var hL, S float64
	_, _, _, _, _, _, _, _, _, _ = jS, kh, kk, lh, li, lj, lv, lF, lK, mU
	p = 0
	hM = m.G0
	h = hM - 48
	m.G0 = h
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	nb = *(*int64)(unsafe.Add(a, uint32(hN-8)))
	*(*uint32)(unsafe.Add(a, uint32(h)+44)) = uint32(nb)
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = l0 + 12
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 36
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = hO
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ds != 0 {
		goto as
	}
	ba = 8637704
at:
	a8 = *(*int64)(unsafe.Add(a, uint32(ba)))
	if uint64(a8) <= 18446743536838639615 {
		goto au
	}
	dt = 0
	m.StepsLeft = b - 1
	hP = Fn1672(m, l0, ba, h+24)
	a = m.M
	b = m.StepsLeft
	if hP == dt {
		hE = dt
		goto av
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = hR
	dv = hQ
aw:
	if uint32(du) <= 1 {
		goto ax
	}
	bb = dv + 8
ay:
	hF = *(*int64)(unsafe.Add(a, uint32(bb)))
	if hF&-4294967296 == -489626271744 {
		goto az
	}
	hS = m.G0
	i = hS - 16
	m.G0 = i
	dq = *(*int64)(unsafe.Add(a, uint32(bb)))
	if dq&-4294967296 == -498216206336 {
		goto aA
	}
	R = dq
aB:
	ab = R & -4294967296
	if ab != -541165879296 {
		goto aC
	}
	m.StepsLeft = b - 1
	hX = Fn1778(m, l0, base.I32_wrap_i64(R), 0)
	a = m.M
	b = m.StepsLeft
	B = hX
d:
	m.G0 = i + 16
	bc = B
aD:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bc
	dy = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dz
	if bc != 0 {
		goto aE
	}
	hB = dy
	hC = dz
	hD = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	hE = hD
av:
	m9 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	na = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(m9))) = na
	m.G0 = h + 48
	m.StepsLeft = b
	return hE
as:
	ba = dr
	goto at
au:
	if uint64(a8) < 18446743528248705024 {
		goto aG
	}
	hL = base.F64_convert_i32_s(base.I32_wrap_i64(a8))
aH:
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = hL
	du = ds
	dv = dr
	goto aw
aG:
	hL = base.F64_reinterpret_i64(a8)
	goto aH
ax:
	bb = 8637704
	goto ay
az:
	bc = base.I32_wrap_i64(hF)
	goto aD
aI:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[14])))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+1300))
	B = id
	goto d
aJ:
	h9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	B = 0
	goto d
aA:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 52
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = hT
	m.StepsLeft = b - 1
	hU = Fn6869(m, l0, 3, i+8)
	a = m.M
	b = m.StepsLeft
	if hU == 0 {
		goto aJ
	}
	nc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(i)))
	hW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	R = nc
	goto aB
aK:
	if uint64(R) <= 18446743528248705023 {
		goto aL
	}
	if ab <= -493921239041 {
		goto aM
	}
	if ab != -493921239040 {
		goto aN
	}
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(R)
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 32
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h2
	m.StepsLeft = b - 1
	h3 = Fn5390(m, l0, i+8, 10)
	a = m.M
	b = m.StepsLeft
	h4 = *(*int32)(unsafe.Add(a, uint32(i)))
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	B = h3
	goto d
aC:
	if ab != -489626271744 {
		goto aK
	}
	B = base.I32_wrap_i64(R)
	goto d
aL:
	m.StepsLeft = b - 1
	hY = Fn1790(m, l0, base.F64_reinterpret_i64(R), 10)
	a = m.M
	b = m.StepsLeft
	B = hY
	goto d
G:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[14])))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+2112))
	B = h8
	goto d
aM:
	if ab == -532575944704 {
		goto aI
	}
	if ab != -515396075520 {
		goto G
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[14])))
	if base.I32_wrap_i64(R) != 0 {
		goto aO
	}
	dw = 544
aP:
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+dw)))
	B = h1
	goto d
aO:
	dw = 1876
	goto aP
aN:
	if ab != -485331304448 {
		goto G
	}
	dx = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, dx)
	a = m.M
	b = m.StepsLeft
	B = dx
	goto d
aE:
	ac = h + 44
	S = *(*float64)(unsafe.Add(a, uint32(h)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = ie - 16
	ig = m.G0
	d = ig - 160
	m.G0 = d
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(S)&9223372036854775807) {
		goto aQ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ih&16 != 0 {
		c = bd
		goto H
	}
	m.StepsLeft = b - 1
	dC = Fn5955(m, bd, l0)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		c = dC
		goto H
	}
	A = 0
c:
	m.G0 = d + 160
	m7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hB = m7
	hC = m8
	hD = A
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8430269
	if l2 != 0 {
		goto aR
	}
	dB = 8430141
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dB
	m.StepsLeft = b - 1
	Fn11038(m, l0, 530, d, 1)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto c
aR:
	dB = 8432024
	goto aS
H:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ii - 4 {
	case 0:
		goto aT
	default:
	case 2:
		goto aU
	case 3:
		goto aV
	}
a:
	dI = 8435058
	dJ = 5
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i1 != dJ {
		goto aW
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&1024 != 0 {
		goto aX
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be&64 != 0 {
		goto aY
	}
	dL = i4
aZ:
	bf = dL
	bg = dI
	bh = 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dM != dN {
		goto a1
	}
	dO = 1
	if bh != 0 {
		bf = bf + 2
		bg = bg + dO
		bh = bh - dO
		goto a0
	}
a1:
	bi = base.B2i32(dM == dN)
I:
	if bi != 0 {
		goto a2
	}
	aD = 3
	dP = 8399302
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i5 != aD {
		goto a3
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&1024 != 0 {
		goto a4
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj&64 != 0 {
		goto a5
	}
	dR = i8
a6:
	bk = dR
	bl = dP
	bm = 2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dS != dT {
		goto a8
	}
	dU = 1
	if bm != 0 {
		bk = bk + 2
		bl = bl + dU
		bm = bm - dU
		goto a7
	}
a8:
	bn = base.B2i32(dS == dT)
J:
	if bn != 0 {
		q = p
		j = aD
		goto b
	}
	dV = 8431063
	dW = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i9 != dW {
		goto a9
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&1024 != 0 {
		goto ba
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo&64 != 0 {
		goto bb
	}
	dY = jc
bc:
	bp = dY
	bq = dV
	br = 3
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dZ != d0 {
		goto be
	}
	d1 = 1
	if br != 0 {
		bp = bp + 2
		bq = bq + d1
		br = br - d1
		goto bd
	}
be:
	bs = base.B2i32(dZ == d0)
K:
	if bs != 0 {
		q = p
		j = aD
		goto b
	}
	d2 = 8484506
	d3 = 4
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jd != d3 {
		goto bf
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&1024 != 0 {
		goto bg
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt&64 != 0 {
		goto bh
	}
	d5 = jg
bi:
	bu = d5
	bv = d2
	bw = 3
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if d6 != d7 {
		goto bk
	}
	d8 = 1
	if bw != 0 {
		bu = bu + 2
		bv = bv + d8
		bw = bw - d8
		goto bj
	}
bk:
	bx = base.B2i32(d6 == d7)
L:
	if bx != 0 {
		goto bl
	}
	aE = 5
	d9 = 8442439
	jh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jh != aE {
		goto bm
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&1024 != 0 {
		goto bn
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by&64 != 0 {
		goto bo
	}
	eb = jk
bp:
	bz = eb
	bA = d9
	bB = 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ec != ed {
		goto br
	}
	ee = 1
	if bB != 0 {
		bz = bz + 2
		bA = bA + ee
		bB = bB - ee
		goto bq
	}
br:
	bC = base.B2i32(ec == ed)
M:
	if bC != 0 {
		goto bs
	}
	ef = 8488334
	eg = 5
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jl != eg {
		goto bt
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&1024 != 0 {
		goto bu
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD&64 != 0 {
		goto bv
	}
	ei = jo
bw:
	bE = ei
	bF = ef
	bG = 4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if ej != ek {
		goto by
	}
	el = 1
	if bG != 0 {
		bE = bE + 2
		bF = bF + el
		bG = bG - el
		goto bx
	}
by:
	bH = base.B2i32(ej == ek)
N:
	if bH != 0 {
		q = p
		j = aE
		goto b
	}
	em = 8443357
	en = 6
	jp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jp != en {
		goto bz
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&1024 != 0 {
		goto bA
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI&64 != 0 {
		goto bB
	}
	ep = js
bC:
	bJ = ep
	bK = em
	bL = 5
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eq != er {
		goto bE
	}
	es = 1
	if bL != 0 {
		bJ = bJ + 2
		bK = bK + es
		bL = bL - es
		goto bD
	}
bE:
	bM = base.B2i32(eq == er)
O:
	if bM != 0 {
		q = p
		j = aE
		goto b
	}
	et = 8458726
	eu = 7
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jt != eu {
		goto bF
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&1024 != 0 {
		goto bG
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN&64 != 0 {
		goto bH
	}
	ew = jw
bI:
	bO = ew
	bP = et
	bQ = 6
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if ex != ey {
		goto bK
	}
	ez = 1
	if bQ != 0 {
		bO = bO + 2
		bP = bP + ez
		bQ = bQ - ez
		goto bJ
	}
bK:
	bR = base.B2i32(ex == ey)
P:
	if bR != 0 {
		goto bL
	}
	eA = 8435702
	eB = 8
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jx != eB {
		goto bM
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&1024 != 0 {
		goto bN
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS&64 != 0 {
		goto bO
	}
	eD = jA
bP:
	bT = eD
	bU = eA
	bV = 7
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if eE != eF {
		goto bR
	}
	eG = 1
	if bV != 0 {
		bT = bT + 2
		bU = bU + eG
		bV = bV - eG
		goto bQ
	}
bR:
	bW = base.B2i32(eE == eF)
Q:
	if bW != 0 {
		goto bS
	}
	eH = 7
	eI = 8464644
	eJ = 4
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jB != eJ {
		goto bT
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX&1024 != 0 {
		goto bU
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX&64 != 0 {
		goto bV
	}
	eL = jE
bW:
	bY = eL
	bZ = eI
	b0 = 3
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if eM != eN {
		goto bY
	}
	eO = 1
	if b0 != 0 {
		bY = bY + 2
		bZ = bZ + eO
		b0 = b0 - eO
		goto bX
	}
bY:
	b1 = base.B2i32(eM == eN)
R:
	if b1 != 0 {
		q = p
		j = eH
		goto b
	}
	eP = 8436308
	eQ = 5
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jF != eQ {
		goto bZ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&1024 != 0 {
		goto b0
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2&64 != 0 {
		goto b1
	}
	eS = jI
b2:
	b3 = eS
	b4 = eP
	b5 = 4
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if eT != eU {
		goto b4
	}
	eV = 1
	if b5 != 0 {
		b3 = b3 + 2
		b4 = b4 + eV
		b5 = b5 - eV
		goto b3
	}
b4:
	b6 = base.B2i32(eT == eU)
S:
	if b6 != 0 {
		q = p
		j = eH
		goto b
	}
	m.StepsLeft = b - 1
	b7 = Fn5450(m, l0, c, 34)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8422196
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, d+16, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto c
b:
	jJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	hG = *(*int64)(unsafe.Add(a, uint32(jJ+40)))
	if hG&-4294967296 != -523986010112 {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	jK = Fn10925(m, l0, ac, 7, 25531456, 25531448)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto b8
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ac)))
	a9 = *(*int64)(unsafe.Add(a, uint32(jL+32)))
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 72
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l0 | 1
	eX = d + 96
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eX
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = jM
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 25524884
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	hH = *(*int64)(unsafe.Add(a, uint32(eZ+24)))
	if hH&-4294967296 != -523986010112 {
		goto b9
	}
	b8 = eY
ca:
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[14])))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+316))
	if b8 != jP {
		goto cb
	}
cc:
	hI = *(*int64)(unsafe.Add(a, uint32(eZ+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l0 + 24
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = jR
	if hI&-4294967296 != -523986010112 {
		goto cd
	}
	e0 = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e0
	m.StepsLeft = b - 1
	K = Fn7574(m, l0, d - -64, d+80)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto cf
	}
	N = eY
cg:
	la = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(la))) = lb
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 25524904
	lc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(lc))) = ld
	fO = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if eX != fO {
		goto ch
	}
ci:
	if N == 0 {
		goto cj
	}
	le = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(le+40))) = base.I64_extend_i32_u(N)
	lf = *(*int32)(unsafe.Add(a, uint32(ac)))
	fP = lf & -1048576
	lg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if lg != 0 {
		u = N
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(fP)+32))
	lh = 48
	li = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+48))))
	lj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(H)+48)), base.Ui32(int32(8188))))
	lk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+48))))
	fQ = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if uint32(lk) < uint32(fQ) {
		u = N
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(H)))
	ll = *(*int32)(unsafe.Add(a, uint32(fR)+968))
	if ll != 0 {
		u = N
		goto k
	}
	fS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+48))))
	fT = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if fT == -1 {
		goto ck
	}
	cQ = fT
cl:
	if uint32(fS) < uint32(cQ) {
		u = N
		goto k
	}
	I = fR + 832
	lm = 5
	ln = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ln+172)))
	lo = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+968))
	if lp != 0 {
		goto s
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	fU = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+2349)) = uint16(fU)
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+2348)) = uint8(fV)
	*(*uint8)(unsafe.Add(a, uint32(I)+2351)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(I)+2340)) = base.I64_extend_i32_u(fS) | base.I64_extend_i32_u(cQ)<<32
	if lq == fV {
		goto cm
	}
	lH = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2316)) = uint8(lH)
	lI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+3196))))
	if lI != 99 {
		goto s
	}
cn:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+3196)), uint32(lm))
	lJ = *(*int32)(unsafe.Add(a, uint32(I)))
	cW = *(*int32)(unsafe.Add(a, uint32(lJ)+68))
	lK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cW)+1260)), base.Ui32(int32(2))))
	lL = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cW)+1276)), uint32(lL))
	m.StepsLeft = b - 1
	Fn7353(m, cW)
	a = m.M
	b = m.StepsLeft
s:
	u = N
k:
	if l2 != 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l0 | 1
	dd = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dd
	mG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gU = 7
	if q != 0 {
		goto cp
	}
	de = j ^ gU
cq:
	if mG == 1 {
		goto cr
	}
	df = 4179
cs:
	m.StepsLeft = b - 1
	o = m.T0[df].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, mH, S, de, dd, 32, d+56)
	a = m.M
	b = m.StepsLeft
	gV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if gV == 15 {
		goto ct
	}
	dm = gV
cu:
	if dm <= 0 {
		goto cv
	}
	if dm != 7 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = 0
t:
	hA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if hA == dd {
		A = aB
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, hA)
	a = m.M
	b = m.StepsLeft
	A = aB
	goto c
n:
	q = 1
	j = p
	goto b
o:
	q = p
	j = 1
	goto b
T:
	q = p
	j = 2
	goto b
aT:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if dH&64 != 0 {
		goto cy
	}
	ad = iV
cz:
	if dH&1024 == 0 {
		goto cA
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if i0 == 1920298856 {
		goto T
	}
	goto a
e:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if dG&64 != 0 {
		goto cB
	}
	y = iL
cC:
	if dG&1024 == 0 {
		goto cD
	}
	iT = *(*int32)(unsafe.Add(a, uint32(y)))
	iU = *(*int32)(unsafe.Add(a, uint32(y+3)))
	if iT^1970170221|(iU^1936028789) == 0 {
		goto o
	}
	goto a
cE:
	iJ = *(*int32)(unsafe.Add(a, uint32(x)))
	iK = *(*int32)(unsafe.Add(a, uint32(x+3)))
	if iJ^1868785011|(iK^1935961711) == 0 {
		goto n
	}
	goto e
h:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if dF&64 != 0 {
		goto cF
	}
	D = iA
cG:
	if dF&1024 == 0 {
		goto cH
	}
	iH = *(*int32)(unsafe.Add(a, uint32(D)))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(D+4))))
	if iH^1970170221|(iI^25972) == 0 {
		goto o
	}
	goto a
cI:
	iy = *(*int32)(unsafe.Add(a, uint32(C)))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	if iy^1868785011|(iz^25710) == 0 {
		goto n
	}
	goto h
aV:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE&64 != 0 {
		goto cJ
	}
	x = iq
cK:
	if dE&1024 != 0 {
		goto cE
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if ir != 115 {
		goto e
	}
	is = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if is != 101 {
		goto e
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if it != 99 {
		goto e
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if iu != 111 {
		goto e
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(x)+8)))
	if iv != 110 {
		goto e
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	if iw != 100 {
		goto e
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(x)+12)))
	if ix == 115 {
		goto n
	}
	goto e
aU:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&64 != 0 {
		goto cL
	}
	C = ij
cM:
	if dD&1024 != 0 {
		goto cI
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ik != 115 {
		goto h
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if il != 101 {
		goto h
	}
	im = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if im != 99 {
		goto h
	}
	in = int32(*(*uint16)(unsafe.Add(a, uint32(C)+6)))
	if in != 111 {
		goto h
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(C)+8)))
	if io != 110 {
		goto h
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(C)+10)))
	if ip != 100 {
		goto h
	}
	goto n
cL:
	C = c + 8
	goto cM
cJ:
	x = c + 8
	goto cK
cF:
	D = c + 8
	goto cG
cH:
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if iB != 109 {
		goto a
	}
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if iC != 105 {
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if iD != 110 {
		goto a
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if iE != 117 {
		goto a
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	if iF != 116 {
		goto a
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(D)+10)))
	if iG != 101 {
		goto a
	}
	goto o
cB:
	y = c + 8
	goto cC
cD:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if iM != 109 {
		goto a
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if iN != 105 {
		goto a
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if iO != 110 {
		goto a
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if iP != 117 {
		goto a
	}
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	if iQ != 116 {
		goto a
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(y)+10)))
	if iR != 101 {
		goto a
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(y)+12)))
	if iS == 115 {
		goto o
	}
	goto a
cy:
	ad = c + 8
	goto cz
cA:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if iW != 104 {
		goto a
	}
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	if iX != 111 {
		goto a
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	if iY != 117 {
		goto a
	}
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if iZ != 114 {
		goto a
	}
	goto T
aW:
	bi = 0
	goto I
aX:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be&64 != 0 {
		goto cN
	}
	dK = i2
cO:
	m.StepsLeft = b - 1
	i3 = Fn1011(m, dI, dK, dJ)
	a = m.M
	b = m.StepsLeft
	bi = base.B2i32(i3 == 0)
	goto I
cN:
	dK = c + 8
	goto cO
aY:
	dL = c + 8
	goto aZ
a2:
	q = p
	j = 2
	goto b
a3:
	bn = 0
	goto J
a4:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj&64 != 0 {
		goto cP
	}
	dQ = i6
cQ:
	m.StepsLeft = b - 1
	i7 = Fn1011(m, dP, dQ, aD)
	a = m.M
	b = m.StepsLeft
	bn = base.B2i32(i7 == 0)
	goto J
cP:
	dQ = c + 8
	goto cQ
a5:
	dR = c + 8
	goto a6
a9:
	bs = 0
	goto K
ba:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo&64 != 0 {
		goto cR
	}
	dX = ja
cS:
	m.StepsLeft = b - 1
	jb = Fn1011(m, dV, dX, dW)
	a = m.M
	b = m.StepsLeft
	bs = base.B2i32(jb == 0)
	goto K
cR:
	dX = c + 8
	goto cS
bb:
	dY = c + 8
	goto bc
bf:
	bx = 0
	goto L
bg:
	je = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt&64 != 0 {
		goto cT
	}
	d4 = je
cU:
	m.StepsLeft = b - 1
	jf = Fn1011(m, d2, d4, d3)
	a = m.M
	b = m.StepsLeft
	bx = base.B2i32(jf == 0)
	goto L
cT:
	d4 = c + 8
	goto cU
bh:
	d5 = c + 8
	goto bi
bl:
	q = p
	j = 4
	goto b
bm:
	bC = 0
	goto M
bn:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by&64 != 0 {
		goto cV
	}
	ea = ji
cW:
	m.StepsLeft = b - 1
	jj = Fn1011(m, d9, ea, aE)
	a = m.M
	b = m.StepsLeft
	bC = base.B2i32(jj == 0)
	goto M
cV:
	ea = c + 8
	goto cW
bo:
	eb = c + 8
	goto bp
bs:
	q = p
	j = 4
	goto b
bt:
	bH = 0
	goto N
bu:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD&64 != 0 {
		goto cX
	}
	eh = jm
cY:
	m.StepsLeft = b - 1
	jn = Fn1011(m, ef, eh, eg)
	a = m.M
	b = m.StepsLeft
	bH = base.B2i32(jn == 0)
	goto N
cX:
	eh = c + 8
	goto cY
bv:
	ei = c + 8
	goto bw
bz:
	bM = 0
	goto O
bA:
	jq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI&64 != 0 {
		goto cZ
	}
	eo = jq
c0:
	m.StepsLeft = b - 1
	jr = Fn1011(m, em, eo, en)
	a = m.M
	b = m.StepsLeft
	bM = base.B2i32(jr == 0)
	goto O
cZ:
	eo = c + 8
	goto c0
bB:
	ep = c + 8
	goto bC
bF:
	bR = 0
	goto P
bG:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN&64 != 0 {
		goto c1
	}
	ev = ju
c2:
	m.StepsLeft = b - 1
	jv = Fn1011(m, et, ev, eu)
	a = m.M
	b = m.StepsLeft
	bR = base.B2i32(jv == 0)
	goto P
c1:
	ev = c + 8
	goto c2
bH:
	ew = c + 8
	goto bI
bL:
	q = p
	j = 6
	goto b
bM:
	bW = 0
	goto Q
bN:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS&64 != 0 {
		goto c3
	}
	eC = jy
c4:
	m.StepsLeft = b - 1
	jz = Fn1011(m, eA, eC, eB)
	a = m.M
	b = m.StepsLeft
	bW = base.B2i32(jz == 0)
	goto Q
c3:
	eC = c + 8
	goto c4
bO:
	eD = c + 8
	goto bP
bS:
	q = p
	j = 6
	goto b
bT:
	b1 = 0
	goto R
bU:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX&64 != 0 {
		goto c5
	}
	eK = jC
c6:
	m.StepsLeft = b - 1
	jD = Fn1011(m, eI, eK, eJ)
	a = m.M
	b = m.StepsLeft
	b1 = base.B2i32(jD == 0)
	goto R
c5:
	eK = c + 8
	goto c6
bV:
	eL = c + 8
	goto bW
bZ:
	b6 = 0
	goto S
b0:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2&64 != 0 {
		goto c7
	}
	eR = jG
c8:
	m.StepsLeft = b - 1
	jH = Fn1011(m, eP, eR, eQ)
	a = m.M
	b = m.StepsLeft
	b6 = base.B2i32(jH == 0)
	goto S
c7:
	eR = c + 8
	goto c8
b1:
	eS = c + 8
	goto b2
b5:
	A = 0
	goto c
b6:
	eW = base.I32_wrap_i64(hG)
	if eW != 0 {
		u = eW
		goto k
	}
	goto b7
b8:
	A = 0
	goto c
b9:
	b8 = base.I32_wrap_i64(hH)
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = b8
	jQ = 30062
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(jQ)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 1
	goto cc
cd:
	e0 = base.I32_wrap_i64(hI)
	goto ce
cf:
	e1 = base.I32_wrap_i64(a9)
	jS = base.B2i32(a9&-4294967296 == -523986010112)
	if a9&-4294967296 == -523986010112 {
		goto c9
	}
	e2 = int32(uint32(e1)>>2) & 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e2
	if a9&-4294967296 == -523986010112 {
		goto db
	}
	e3 = e1 & 3
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e3
	ae = d + 48
	e4 = d + 36
	T = 0
	jT = m.G0
	v = jT - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = T
	m.StepsLeft = b - 1
	t = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if t == T {
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 115964116992
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 25894396
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1179796564
	*(*int32)(unsafe.Add(a, uint32(t))) = 1430672896
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + 12
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(b9 == 0)|base.B2i32(b9 != e5) != 0 {
		cd = b9
		ce = e5
		goto U
	}
	ca = K + 1
	cb = 8522473
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if aF == 0 {
		cd = aF
		ce = cc
		goto U
	}
	e6 = 1
	if aF == cc {
		ca = ca + e6
		cb = cb + e6
		goto de
	}
	cd = aF
	ce = cc
U:
	if cd-ce != 0 {
		goto df
	}
	e7 = 8637602
dg:
	jV = m.G0
	cf = jV - 176
	m.G0 = cf
	U = v + 4
	jW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 < jW {
		k = T
		goto p
	}
	cg = 0
	m.StepsLeft = b - 1
	aG = Fn8485(m, cf+104, e7, cg, cg, cg)
	a = m.M
	b = m.StepsLeft
	jX = m.G0
	e8 = jX - 48
	m.G0 = e8
	m.StepsLeft = b - 1
	at = Fn11024(m, aG, U, 25895896)
	a = m.M
	b = m.StepsLeft
	jY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 < jY {
		af = T
		goto V
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+16))
	m.StepsLeft = b - 1
	fa = m.T0[j0].(func(*base.Module, int32) int32)(m, e9)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fb = j1 - 1
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = fb
	if fb == 0 {
		goto dh
	}
di:
	if fa != 0 {
		af = fa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 7
	af = 0
V:
	m.G0 = e8 + 48
	*(*int32)(unsafe.Add(a, uint32(aG))) = 25543456
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if j4 != 2 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if au == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fd = 0
	if base.B2i32(cj == fd)|base.B2i32(cj == 25542640) == fd {
		goto dj
	}
dk:
	ck = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fe = 0
	if base.B2i32(ck == fe)|base.B2i32(ck == 25542640) == fe {
		goto dl
	}
dm:
	if au == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
u:
	if af == 0 {
		goto dn
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if j6 <= 0 {
		goto do
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(af)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	m.StepsLeft = b - 1
	m.T0[j8].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	k = T
p:
	m.G0 = cf + 176
	ff = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 0 < ff {
		fK = ff
		goto W
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+112))
	m.StepsLeft = b - 1
	m.T0[ka].(func(*base.Module, int32, int32))(m, k, 1)
	a = m.M
	b = m.StepsLeft
	fg = 0
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+120))
	m.StepsLeft = b - 1
	m.T0[kc].(func(*base.Module, int32, int32))(m, k, fg)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint32(k)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+116))
	m.StepsLeft = b - 1
	m.T0[ke].(func(*base.Module, int32, int32))(m, k, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cl = Fn899(m, k, 25896052, 25895488, fg)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto dp
	}
dq:
	m.StepsLeft = b - 1
	cm = Fn899(m, k, 25896052, 25895488, 0)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto dr
	}
ds:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(cn == 0)|base.B2i32(cn != fi) != 0 {
		cr = cn
		cs = fi
		goto X
	}
	co = K + 1
	cp = 8522473
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if aH == 0 {
		cr = aH
		cs = cq
		goto X
	}
	fj = 1
	if aH == cq {
		co = co + fj
		cp = cp + fj
		goto dt
	}
	cr = aH
	cs = cq
X:
	if cr-cs != 0 {
		goto du
	}
	fk = 8637602
dv:
	fl = 1
	fm = *(*int32)(unsafe.Add(a, uint32(e4)))
	if fm == fl {
		goto dw
	}
	fn = fl
dx:
	if fm != 2 {
		goto dy
	}
	ct = 0
dz:
	aI = 0
	kl = m.G0
	cu = kl - 48
	m.G0 = cu
	l = v + 4
	km = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI < km {
		aL = aI
		goto v
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	aL = aI
v:
	m.G0 = cu + 48
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 0 < fJ {
		fK = fJ
		goto W
	}
	m.StepsLeft = b - 1
	aM = Fn909(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	k1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(k1)
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM
	k2 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	*(*int32)(unsafe.Add(a, uint32(aM))) = k2
w:
	m.G0 = v + 16
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	switch k6 {
	case 0:
		goto dB
	default:
	case 2:
		goto dC
	case 4:
		goto dD
	case 6:
		goto dE
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	e2 = 0
	goto da
db:
	e3 = 2
	goto dc
dd:
	jU = 2
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(jU)
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto w
df:
	e7 = K
	goto dg
dh:
	ch = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if ch != 0 {
		goto dF
	}
	ci = at
dG:
	j2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if ch != 0 {
		goto dH
	}
	fc = 4
dI:
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+fc)))
	m.StepsLeft = b - 1
	m.T0[j3].(func(*base.Module, int32))(m, ci)
	a = m.M
	b = m.StepsLeft
	goto di
dF:
	ci = ch
	goto dG
dH:
	fc = 12
	goto dI
dj:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	j5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 < j5 {
		k = T
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 7
	k = T
	goto p
do:
	k = af
	goto p
W:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	if fK == 7 {
		goto dJ
	}
	fL = 4
dK:
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(fL)
	k3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if k3 != 1179796564 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 25894396
	cP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cP != 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto w
dp:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	fh = 1
	kf = *(*int32)(unsafe.Add(a, uint32(cl)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+148))
	m.StepsLeft = b - 1
	kh = m.T0[kg].(func(*base.Module, int32, int32, int32, int32) int32)(m, cl, fh, fh, v+8)
	a = m.M
	b = m.StepsLeft
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(cm)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+148))
	m.StepsLeft = b - 1
	kk = m.T0[kj].(func(*base.Module, int32, int32, int32, int32) int32)(m, cm, 22, -2, v+12)
	a = m.M
	b = m.StepsLeft
	goto ds
du:
	fk = K
	goto dv
dw:
	fn = 2
	goto dx
dy:
	ct = fn
	goto dz
x:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 25543456
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if kX != 2 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if ax == 0 {
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fH = 0
	if base.B2i32(cN == fH)|base.B2i32(cN == 25542640) == fH {
		goto dN
	}
dO:
	cO = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fI = 0
	if base.B2i32(cO == fI)|base.B2i32(cO == 25542640) == fI {
		goto dP
	}
dQ:
	if ax == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
y:
	kY = *(*int32)(unsafe.Add(a, uint32(l)))
	if kY <= 0 {
		goto dR
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(g)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	m.StepsLeft = b - 1
	m.T0[k0].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aL = aI
	goto v
dS:
	av = m.G0
	n = av + -64
	m.G0 = n
	m.StepsLeft = b - 1
	ko = Fn9121(m, l)
	a = m.M
	b = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < kp {
		goto z
	}
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aK
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25894840
	m.StepsLeft = b - 1
	Fn8478(m, av+-40, g+32)
	a = m.M
	b = m.StepsLeft
	kq = *(*int32)(unsafe.Add(a, uint32(l)))
	if aK < kq {
		goto Y
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = cv
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = cv
	m.StepsLeft = b - 1
	Fn9128(m, ko, av+-56, av+-8, av+-4)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(n)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if cv < kr {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == ag {
		goto Z
	}
	if ag == 0 {
		goto aa
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fo = ks - 1
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = fo
	if fo != 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cw != 0 {
		goto dT
	}
	cx = ag
dU:
	kt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cw != 0 {
		goto dV
	}
	fp = 4
dW:
	ku = *(*int32)(unsafe.Add(a, uint32(kt+fp)))
	m.StepsLeft = b - 1
	m.T0[ku].(func(*base.Module, int32))(m, cx)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	if E == 0 {
		goto A
	}
	kv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cy = kv
dX:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cy
	if cy != 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cz != 0 {
		goto dY
	}
	cA = E
dZ:
	kx = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cz != 0 {
		goto d0
	}
	fq = 4
d1:
	ky = *(*int32)(unsafe.Add(a, uint32(kx+fq)))
	m.StepsLeft = b - 1
	m.T0[ky].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
A:
	kz = *(*int32)(unsafe.Add(a, uint32(l)))
	fr = 0
	fs = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if fs <= fr {
		goto d2
	}
	ft = fr
d3:
	if ft != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fs
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25894840
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if kA != 2 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if aw == 0 {
		goto B
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fu = 0
	if base.B2i32(cB == fu)|base.B2i32(cB == 25542640) == fu {
		goto d4
	}
d5:
	cC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fv = 0
	if base.B2i32(cC == fv)|base.B2i32(cC == 25542640) == fv {
		goto d6
	}
d7:
	if aw == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
B:
	kB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < kB {
		goto z
	}
	fw = g + 28
	m.StepsLeft = b - 1
	F = Fn11024(m, fw, l, 25893756)
	a = m.M
	b = m.StepsLeft
	kC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < kC {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == ah {
		goto ab
	}
	if ah == 0 {
		goto ac
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fx = kD - 1
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = fx
	if fx != 0 {
		goto ac
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cD != 0 {
		goto d8
	}
	cE = ah
d9:
	kE = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cD != 0 {
		goto ea
	}
	fy = 4
eb:
	kF = *(*int32)(unsafe.Add(a, uint32(kE+fy)))
	m.StepsLeft = b - 1
	m.T0[kF].(func(*base.Module, int32))(m, cE)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	if F == 0 {
		goto ab
	}
	kG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = kG + 1
ab:
	kH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fz = kH - 1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fz
	if fz == 0 {
		goto ec
	}
ed:
	if k == 0 {
		goto ee
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(L))) = 25895696
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L == aj {
		goto i
	}
	if aj == 0 {
		goto ad
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fF = kS - 1
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = fF
	if fF != 0 {
		goto ad
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cL != 0 {
		goto eg
	}
	cM = aj
eh:
	kT = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cL != 0 {
		goto ei
	}
	fG = 4
ej:
	kU = *(*int32)(unsafe.Add(a, uint32(kT+fG)))
	m.StepsLeft = b - 1
	m.T0[kU].(func(*base.Module, int32))(m, cM)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
i:
	m.G0 = n - -64
	goto x
dA:
	V = 0
	m.StepsLeft = b - 1
	aJ = Fn8485(m, cu+12, fk, V, V, V)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 260
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25894428
	m.StepsLeft = b - 1
	Fn8478(m, g+32, aJ+4)
	a = m.M
	b = m.StepsLeft
	kn = *(*int32)(unsafe.Add(a, uint32(l)))
	if V < kn {
		goto x
	}
	if !(3 <= uint32(ct)) {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto x
ae:
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	m.StepsLeft = b - 1
	m.T0[kW].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto i
z:
	if k == 0 {
		goto i
	}
	goto ae
Z:
	if E == 0 {
		goto A
	}
	kw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cy = kw - 1
	goto dX
dT:
	cx = cw
	goto dU
dV:
	fp = 12
	goto dW
dY:
	cA = cz
	goto dZ
d0:
	fq = 12
	goto d1
d2:
	ft = kz
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	cE = cD
	goto d9
ea:
	fy = 12
	goto eb
ec:
	cF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cF != 0 {
		goto ek
	}
	cG = F
el:
	kI = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cF != 0 {
		goto em
	}
	fA = 4
en:
	kJ = *(*int32)(unsafe.Add(a, uint32(kI+fA)))
	m.StepsLeft = b - 1
	m.T0[kJ].(func(*base.Module, int32))(m, cG)
	a = m.M
	b = m.StepsLeft
	goto ed
ek:
	cG = cF
	goto el
em:
	fA = 12
	goto en
ee:
	m.StepsLeft = b - 1
	G = Fn11024(m, fw, l, 25895896)
	a = m.M
	b = m.StepsLeft
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < kK {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G == ai {
		goto af
	}
	if ai == 0 {
		goto ag
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fB = kL - 1
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = fB
	if fB != 0 {
		goto ag
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if cH != 0 {
		goto eo
	}
	cI = ai
ep:
	kM = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cH != 0 {
		goto eq
	}
	fC = 4
er:
	kN = *(*int32)(unsafe.Add(a, uint32(kM+fC)))
	m.StepsLeft = b - 1
	m.T0[kN].(func(*base.Module, int32))(m, cI)
	a = m.M
	b = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	if G == 0 {
		goto af
	}
	kO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = kO + 1
af:
	kP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fD = kP - 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = fD
	if fD != 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cJ != 0 {
		goto es
	}
	cK = G
et:
	kQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cJ != 0 {
		goto eu
	}
	fE = 4
ev:
	kR = *(*int32)(unsafe.Add(a, uint32(kQ+fE)))
	m.StepsLeft = b - 1
	m.T0[kR].(func(*base.Module, int32))(m, cK)
	a = m.M
	b = m.StepsLeft
	goto i
eo:
	cI = cH
	goto ep
eq:
	fC = 12
	goto er
es:
	cK = cJ
	goto et
eu:
	fE = 12
	goto ev
ef:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	goto ae
eg:
	cM = cL
	goto eh
ei:
	fG = 12
	goto ej
dN:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto dQ
dR:
	aL = g
	goto v
dJ:
	fL = 2
	goto dK
dL:
	k4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	m.StepsLeft = b - 1
	m.T0[k5].(func(*base.Module, int32))(m, cP)
	a = m.M
	b = m.StepsLeft
	goto dM
q:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	N = aN
	goto cg
dB:
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aN = k9
	goto q
dE:
	if l0 != 0 {
		goto ew
	}
ex:
	aN = 0
	goto q
dD:
	fM = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, fM, 1)
	a = m.M
	b = m.StepsLeft
	aN = fM
	goto q
dC:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = 0
	goto q
ew:
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = k7 + fN
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = k8 - fN
	goto ex
ch:
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	A = 0
	goto c
ck:
	cQ = fQ
	goto cl
cm:
	lr = *(*int32)(unsafe.Add(a, uint32(I)))
	cS = *(*int32)(unsafe.Add(a, uint32(lr)+68))
	if cS != cR {
		goto ah
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+968))
	if lt&-2 == 2 {
		goto ah
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	fW = 1
	*(*uint8)(unsafe.Add(a, uint32(lu)+3668)) = uint8(fW)
	aO = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	lv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aO)+4020)), base.Ui32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+944))
	if fX == 0 {
		goto ai
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aO)+940))
	fY = fX << 2
	cU = fY - 4
	fZ = 28
	if cU&fZ != fZ {
		goto ey
	}
	f4 = cT
ez:
	if uint32(cU) < 28 {
		goto ai
	}
	z = f4
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = *(*int32)(unsafe.Add(a, uint32(z)))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(lx)+2316)) = uint8(O)
	ly = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*uint8)(unsafe.Add(a, uint32(ly)+2316)) = uint8(O)
	lz = *(*int32)(unsafe.Add(a, uint32(z+8)))
	*(*uint8)(unsafe.Add(a, uint32(lz)+2316)) = uint8(O)
	lA = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*uint8)(unsafe.Add(a, uint32(lA)+2316)) = uint8(O)
	lB = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*uint8)(unsafe.Add(a, uint32(lB)+2316)) = uint8(O)
	lC = *(*int32)(unsafe.Add(a, uint32(z+20)))
	*(*uint8)(unsafe.Add(a, uint32(lC)+2316)) = uint8(O)
	lD = *(*int32)(unsafe.Add(a, uint32(z+24)))
	*(*uint8)(unsafe.Add(a, uint32(lD)+2316)) = uint8(O)
	lE = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*uint8)(unsafe.Add(a, uint32(lE)+2316)) = uint8(O)
	f5 = z + 32
	if f5 != cT+fY {
		z = f5
		goto eA
	}
ai:
	lF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aO)+4020)), base.Ui32(int32(1))))
	lG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+3196))))
	if lG == 99 {
		goto cn
	}
	goto s
ah:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	cV = cT
	f0 = 0 - (int32(uint32(cU)>>2)+1)&7
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cV)))
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(lw)+2316)) = uint8(f1)
	f2 = cV + 4
	f3 = f0 + f1
	if f3 != 0 {
		cV = f2
		f0 = f3
		goto eB
	}
	f4 = f2
	goto ez
co:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 34359738368
	f6 = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = f6
	P = d + 56
	lM = m.G0
	r = lM - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 0
	cX = 7
	if uint32(cX) <= uint32(j-1) {
		goto eC
	}
	cY = cX - j
eD:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(u)))
	if lN == 1 {
		goto eE
	}
	X = r + 44
	gh = *(*int32)(unsafe.Add(a, uint32(X)))
	if gh <= 0 {
		goto eF
	}
aj:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if 0 < gr {
		goto eG
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if c7 != 0 {
		goto eH
	}
eI:
	mo = 4
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(mo)
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
ak:
	m.G0 = r + 48
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	switch mp {
	case 0:
		goto eJ
	default:
	case 2:
		goto eK
	case 4:
		goto eL
	case 6:
		goto eM
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	cY = cX
	goto eD
eE:
	W = r + 44
	f8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if f8 <= 0 {
		goto eN
	}
eO:
	goto aj
eN:
	if ak != 0 {
		goto eP
	}
	cZ = 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	ay = cZ
	aP = 0
eR:
	m.StepsLeft = b - 1
	e = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto eS
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 8
	lP = 65
	*(*uint8)(unsafe.Add(a, uint32(e)+136)) = uint8(lP)
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25894572
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = e + 152
	if ay <= aQ {
		goto eT
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	al = ay
	am = 0
l:
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if c2 != 0 {
		goto eU
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = am
	goto eO
eP:
	lO = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if lO == 1179796564 {
		ay = f8
		aP = ak
		goto eR
	}
	cZ = 3
	goto eQ
eS:
	c0 = 0
	if c0 < ay {
		al = ay
		am = c0
		goto l
	}
	f9 = 7
	*(*int32)(unsafe.Add(a, uint32(W))) = f9
	al = f9
	am = c0
	goto l
eT:
	m.StepsLeft = b - 1
	Fn10048(m, f7, S, cY, e, W)
	a = m.M
	b = m.StepsLeft
	aR = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aR < lQ {
		al = aR
		am = e
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+132))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	ga = 0
	if aS|base.B2i32(c1 <= ga) == ga {
		goto eW
	}
	lR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if lS != 0 {
		goto eX
	}
	gd = 40
eY:
	ge = c1 + aS
	if 0 < gd-ge {
		goto eZ
	}
	m.StepsLeft = b - 1
	lT = Fn9499(m, e+4, aS, 1, W)
	a = m.M
	b = m.StepsLeft
	lU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 0 < lU {
		al = aR
		am = e
		goto l
	}
	aT = lT
al:
	lV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if lW != 0 {
		goto e0
	}
	gf = e + 8
e1:
	lX = 0
	*(*uint16)(unsafe.Add(a, uint32(aT<<1+gf))) = uint16(lX)
	lY = *(*int32)(unsafe.Add(a, uint32(e)+88))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if lZ != 0 {
		goto e2
	}
	gg = e + 88
e3:
	l3 = 0
	*(*uint8)(unsafe.Add(a, uint32(gg+aT))) = uint8(l3)
	l4 = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = l4 - 1
	al = aR
	am = e
	goto l
eW:
	gb = 1
	gc = c1 - gb
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = gc
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = gb
	aT = gc
	goto al
eX:
	gd = lR
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = aS + 1
	aT = ge
	goto al
e0:
	gf = lV
	goto e1
e2:
	gg = lY
	goto e3
eU:
	l5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[l6].(func(*base.Module, int32))(m, c2)
	a = m.M
	b = m.StepsLeft
	goto eV
eF:
	if ak != 0 {
		goto e4
	}
	c3 = 1
e5:
	*(*int32)(unsafe.Add(a, uint32(X))) = c3
	az = c3
	aU = 0
e6:
	m.StepsLeft = b - 1
	f = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto e7
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+280)) = aV
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 8
	l8 = 65
	*(*uint8)(unsafe.Add(a, uint32(f)+136)) = uint8(l8)
	*(*int64)(unsafe.Add(a, uint32(f)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25894572
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = f + 152
	if az <= aV {
		goto e8
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	an = az
	ao = 0
m:
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if c6 != 0 {
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = ao
	goto aj
e4:
	l7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if l7 == 1179796564 {
		az = gh
		aU = ak
		goto e6
	}
	c3 = 3
	goto e5
e7:
	c4 = 0
	if c4 < az {
		an = az
		ao = c4
		goto m
	}
	gi = 7
	*(*int32)(unsafe.Add(a, uint32(X))) = gi
	an = gi
	ao = c4
	goto m
e8:
	m.StepsLeft = b - 1
	Fn10047(m, f7, S, cY, f, X)
	a = m.M
	b = m.StepsLeft
	aW = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if aW < l9 {
		an = aW
		ao = f
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+132))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	gj = 0
	if aX|base.B2i32(c5 <= gj) == gj {
		goto fb
	}
	ma = *(*int32)(unsafe.Add(a, uint32(f)+12))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mb != 0 {
		goto fc
	}
	gm = 40
fd:
	gn = c5 + aX
	if 0 < gm-gn {
		goto fe
	}
	m.StepsLeft = b - 1
	mc = Fn9499(m, f+4, aX, 1, X)
	a = m.M
	b = m.StepsLeft
	md = *(*int32)(unsafe.Add(a, uint32(X)))
	if 0 < md {
		an = aW
		ao = f
		goto m
	}
	aY = mc
am:
	me = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mf != 0 {
		goto ff
	}
	gp = f + 8
fg:
	mg = 0
	*(*uint16)(unsafe.Add(a, uint32(aY<<1+gp))) = uint16(mg)
	mh = *(*int32)(unsafe.Add(a, uint32(f)+88))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mi != 0 {
		goto fh
	}
	gq = f + 88
fi:
	mj = 0
	*(*uint8)(unsafe.Add(a, uint32(gq+aY))) = uint8(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(f)+132))
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = mk - 1
	an = aW
	ao = f
	goto m
fb:
	gk = 1
	gl = c5 - gk
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = gl
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = gk
	aY = gl
	goto am
fc:
	gm = ma
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = aX + 1
	aY = gn
	goto am
ff:
	gp = me
	goto fg
fh:
	gq = mh
	goto fi
e9:
	ml = *(*int32)(unsafe.Add(a, uint32(c6)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	m.StepsLeft = b - 1
	m.T0[mm].(func(*base.Module, int32))(m, c6)
	a = m.M
	b = m.StepsLeft
	goto fa
eG:
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	if gr == 7 {
		goto fj
	}
	gs = 4
fk:
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(gs)
	goto ak
fj:
	gs = 2
	goto fk
fl:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(r))) = aC
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aC
	gt = 0
	m.StepsLeft = b - 1
	Fn2211(m, r+32, c7, r, base.B2i32(base.I64_reinterpret_f64(S) < aC)&base.F64_eq(S, S), gt, d+68)
	a = m.M
	b = m.StepsLeft
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+40)))
	if gu == gt {
		goto fm
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
fn:
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(gu)
	goto ak
eH:
	mn = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if mn == 1179796564 {
		goto fl
	}
	goto eI
fm:
	hJ = *(*int64)(unsafe.Add(a, uint32(r)+32))
	nd = int64(uint64(hJ) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(nd)
	gv = base.I32_wrap_i64(hJ)
	if gv != 0 {
		goto fo
	}
	gw = 2
fp:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = gw
	goto fn
fo:
	gw = gv
	goto fp
r:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if gT == f6 {
		A = aA
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, gT)
	a = m.M
	b = m.StepsLeft
	A = aA
	goto c
eJ:
	J = 0
	hK = *(*int64)(unsafe.Add(a, uint32(d)+56))
	ap = base.I32_wrap_i64(int64(uint64(hK) >> 32))
	w = base.I32_wrap_i64(hK)
	if ap != 0 {
		goto fq
	}
	aZ = 2
fr:
	if uint32(w) <= 15 {
		goto fs
	}
	m.StepsLeft = b - 1
	my = Fn330(m, aZ, w)
	a = m.M
	b = m.StepsLeft
	if my != 0 {
		goto C
	}
	if uint32(w) < 1073741823 {
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = mz + gQ
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = mA - gQ
	gR = J
ft:
	a1 = gR
an:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a1
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = mD
	if a1 == 0 {
		dc = J
		goto ao
	}
	db = 0
	m.StepsLeft = b - 1
	gS = Fn7692(m, l0, d+44, d+68, db, db, base.I64_extend_i32_u(j)^4294967303)
	a = m.M
	b = m.StepsLeft
	if gS == db {
		dc = J
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(gS) | -498216206336
	dc = 1
ao:
	mE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	aA = dc
	goto r
eM:
	if l0 != 0 {
		goto fu
	}
fv:
	aA = 0
	goto r
eL:
	gx = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, gx, 1)
	a = m.M
	b = m.StepsLeft
	aA = gx
	goto r
eK:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = 0
	goto r
fu:
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = mq + gy
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = mr - gy
	goto fv
fq:
	aZ = ap
	goto fr
C:
	m.StepsLeft = b - 1
	mC = Fn5975(m, l0, ap, w, J)
	a = m.M
	b = m.StepsLeft
	a1 = mC
	goto an
f:
	m.StepsLeft = b - 1
	mB = Fn5976(m, l0, ap, w, J)
	a = m.M
	b = m.StepsLeft
	a1 = mB
	goto an
fs:
	if w == 0 {
		goto C
	}
	gz = w & 3
	if 4 <= uint32(w) {
		goto fw
	}
	gD = J
	gE = J
fx:
	da = aZ + gE<<1
	gF = gD
	gG = gz
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	gH = mw | gF
	gI = gG - 1
	if gI != 0 {
		da = da + 2
		gF = gH
		gG = gI
		goto fy
	}
	gJ = gH
fz:
	if uint32(gJ&65535) <= 255 {
		goto C
	}
	if 2 < uint32(w) {
		goto f
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gK = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[15])))
	if w == 1 {
		goto fA
	}
	if 127 < uint32(a0) {
		goto f
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[28]))))
	if gL == 255 {
		goto f
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	if 127 < uint32(gM) {
		goto f
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[28]))))
	if gN == 255 {
		goto f
	}
	gO = gK + gL<<8 + gN<<2
fB:
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	if gP != 0 {
		gR = gP
		goto ft
	}
	goto f
fw:
	aq = aZ
	gA = J
	gB = J
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(aq+6))))
	gC = 4
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(aq+gC))))
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(aq+2))))
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	c8 = ms | (mt | (mu | (mv | gA)))
	c9 = gB + gC
	if w&12 != c9 {
		aq = aq + 8
		gA = c8
		gB = c9
		goto fC
	}
	if gz == 0 {
		gJ = c8
		goto fz
	}
	gD = c8
	gE = c9
	goto fx
fA:
	if 255 < uint32(a0) {
		goto f
	}
	gO = gK + a0<<2 + 16384
	goto fB
cp:
	de = gU
	goto cq
cr:
	df = 4178
	goto cs
cw:
	hz = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, hz, 1)
	a = m.M
	b = m.StepsLeft
	aB = hz
	goto t
ct:
	mI = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if uint32(mI) < uint32(o) {
		goto fD
	}
fE:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	mS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	mU = m.T0[df].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, mS, S, de, mT, o, d+56)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dm = mV
	goto cu
fD:
	s = d + 68
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	gW = o - mJ
	if gW != 1 {
		goto fF
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a2 == d+84 {
		goto fG
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a3 == 0 {
		goto fH
	}
	if 536870911 < uint32(a3) {
		goto D
	}
	a4 = 1
	g2 = a3 << 2
	Y = a3<<(uint(a4)%32) | base.B2i32(uint32(a4) < uint32(a4<<(uint(0-base.I32_clz(g2-a4))%32)-g2))
	Z = a2
E:
	if d+84 == Z {
		goto fI
	}
	g9 = 1
	ha = Y << (uint(g9) % 32)
	m.StepsLeft = b - 1
	hb = Fn1064(m, Z, ha)
	a = m.M
	b = m.StepsLeft
	if hb != 0 {
		he = hb
		goto ap
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if dl&1 == 0 {
		goto fJ
	}
	hc = dl & -2
	mR = *(*int32)(unsafe.Add(a, uint32(hc)+112))
	m.StepsLeft = b - 1
	hd = Fn5610(m, mR, 2, ha, Z, hc)
	a = m.M
	b = m.StepsLeft
	if hd != 0 {
		he = hd
		goto ap
	}
	aa = 0
j:
	if aa == 0 {
		goto cx
	}
	goto fE
D:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	if dh&1 != 0 {
		goto fK
	}
	mL = 1
	*(*uint8)(unsafe.Add(a, uint32(dh)+74)) = uint8(mL)
	aa = 0
	goto j
fF:
	gX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = gX + gW
	if base.B2i32(uint32(dg) < uint32(gX))|base.B2i32(536870911 < uint32(dg)) != 0 {
		goto D
	}
	gY = 0
	gZ = 1
	g0 = (gY - base.I32_clz(dg<<(uint(gZ)%32)-gZ)) & 31
	if g0 == gY {
		goto D
	}
	g1 = 1
	mK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Y = int32(uint32(g1<<(uint(g0)%32)) >> (uint(g1) % 32))
	Z = mK
	goto E
fG:
	Y = 64
	Z = a2
	goto E
fH:
	Y = 1
	Z = a2
	goto E
fK:
	m.StepsLeft = b - 1
	Fn6732(m, dh&-2)
	a = m.M
	b = m.StepsLeft
	aa = 0
	goto j
aq:
	aa = hf
	goto j
fI:
	g3 = Y << 1
	m.StepsLeft = b - 1
	g4 = Fn1061(m, g3)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		goto fL
	}
	g7 = Z
	dk = g4
fM:
	mP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g8 = mP << 1
	if g8 != 0 {
		goto fN
	}
fO:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dk
	aa = 1
	goto j
fL:
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	if di&1 == 0 {
		goto fP
	}
	g5 = di & -2
	mN = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	dj = 0
	m.StepsLeft = b - 1
	g6 = Fn5610(m, mN, dj, g3, dj, g5)
	a = m.M
	b = m.StepsLeft
	if g6 == dj {
		hf = 0
		goto aq
	}
	mO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g7 = mO
	dk = g6
	goto fM
fP:
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(di)+73)) = uint8(mM)
	aa = 0
	goto j
fN:
	base.MemoryCopy(m, dk, g7, g8)
	goto fO
ap:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = he
	hf = g9
	goto aq
fJ:
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dl)+73)) = uint8(mQ)
	aa = 0
	goto j
cv:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = o
	Q = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ar != 0 {
		goto fQ
	}
	a5 = 2
fR:
	if uint32(o) <= 15 {
		goto fS
	}
	m.StepsLeft = b - 1
	m2 = Fn330(m, a5, o)
	a = m.M
	b = m.StepsLeft
	if m2 != 0 {
		goto F
	}
	if uint32(o) < 1073741823 {
		goto g
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = m3 + hx
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = m4 - hx
	hy = Q
fT:
	a7 = hy
ar:
	if a7 == 0 {
		aB = Q
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(a7) | -489626271744
	aB = 1
	goto t
fQ:
	a5 = ar
	goto fR
F:
	m.StepsLeft = b - 1
	m6 = Fn5975(m, l0, ar, o, Q)
	a = m.M
	b = m.StepsLeft
	a7 = m6
	goto ar
g:
	m.StepsLeft = b - 1
	m5 = Fn5976(m, l0, ar, o, Q)
	a = m.M
	b = m.StepsLeft
	a7 = m5
	goto ar
fS:
	if o == 0 {
		goto F
	}
	hg = o & 3
	if 4 <= uint32(o) {
		goto fU
	}
	hk = Q
	hl = Q
fV:
	dp = a5 + hl<<1
	hm = hk
	hn = hg
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	ho = m0 | hm
	hp = hn - 1
	if hp != 0 {
		dp = dp + 2
		hm = ho
		hn = hp
		goto fW
	}
	hq = ho
fX:
	if uint32(hq&65535) <= 255 {
		goto F
	}
	if 2 < uint32(o) {
		goto g
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hr = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[15])))
	if o == 1 {
		goto fY
	}
	if 127 < uint32(a6) {
		goto g
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[28]))))
	if hs == 255 {
		goto g
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+2)))
	if 127 < uint32(ht) {
		goto g
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[28]))))
	if hu == 255 {
		goto g
	}
	hv = hr + hs<<8 + hu<<2
fZ:
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	if hw != 0 {
		hy = hw
		goto fT
	}
	goto g
fU:
	as = a5
	hh = Q
	hi = Q
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(as+6))))
	hj = 4
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(as+hj))))
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(as+2))))
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	dn = mW | (mX | (mY | (mZ | hh)))
	do = hi + hj
	if o&12 != do {
		as = as + 8
		hh = dn
		hi = do
		goto f0
	}
	if hg == 0 {
		hq = dn
		goto fX
	}
	hk = dn
	hl = do
	goto fV
fY:
	if 255 < uint32(a6) {
		goto g
	}
	hv = hr + a6<<2 + 16384
	goto fZ
}
