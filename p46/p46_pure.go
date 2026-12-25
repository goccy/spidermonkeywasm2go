//go:build !arm64 && !amd64

package p46

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p45"
	"sync/atomic"
	"unsafe"
)

func Fn2484(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, gX, b, gY, gZ, cN, g0, g1, g, E, cO, aG, g2, aH, cP, aI int32
	var g3, aJ, cQ, g4, aK, g5, aL, cR, aM, g6, aN, cS, cT, g7, cU, cV int32
	var g8, cW, g9, ha, hb, hc, hd, aO, cX, aP, he, hf, hg, aQ, hh, hi int32
	var Z, hj, hk, cY, hl, k, cZ, c0, hm, hn, ho, hp, hq, c1, hr, c2 int32
	var c3, hs, F, ht, aR, hu, G, c4, c5, c6, aS, c7, aT, c8, aa, aU int32
	var aV, aW, aX, hv, c9, da, aY, db, aZ, dc, dd, a0, a1, a2, de, hw int32
	var a3, df, a4, dg, a5, a6, a7, dh, di, y, a8, hx, dj, hy, dk, a9 int32
	var hz, hA, dl, dm, hB, hC, dn, hD, do, dp, hE, hF, dq, dr, hG, hH int32
	var hI, ba, hJ, hK, hL, hM, ds, dt, du, bb, l, ab, hN, dv, hO, hP int32
	var hQ, hR, hS, hT, dw, hU, dx, dy, dz, hV, hW, dA, hX, dB, dC, hY int32
	var dD, hZ, h0, h1, h2, h3, bc, ac, H, h4, I, dE, dF, ad, dG, ae int32
	var bd, dH, dI, be, h5, dJ, dK, dL, dM, bf, af, bg, h6, dN, dO, dP int32
	var dQ, h7, J, dR, bh, dS, ag, dT, dU, dV, K, bi, bj, dW, h8, j int32
	var dX, bk, dY, bl, h9, ah, bm, dZ, d0, bn, d1, d2, bo, ia, d3, ib int32
	var bp, d4, ic, d5, bq, id, d6, d7, br, ie, d8, ig, d9, ea, bs, ih int32
	var ii, L, eb, ij, ai, ec, bt, ik, bu, ed, il, im, q, bv, r, ee int32
	var aj, ef, bw, bx, N, by, eg, bz, eh, ak, s, ei, z, bA, in, i int32
	var io, ej, ip, ek, el, em, al, en, eo, ep, O, eq, er, bB, es, et int32
	var iq, ir, is, eu, ev, it, ew, ex, ey, ez, bC, eA, eB, bD, bE, eC int32
	var eD, eE, bF, eF, eG, iu, iv, iw, eH, eI, am, ix, eJ, eK, A, iy int32
	var bG, an, iz, eL, bH, iA, iB, iC, ao, iD, iE, iF, eM, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, t, bI, iU, eN, B int32
	var ap, iV, eO, eP, bJ, iW, eQ, eR, iX, eS, eT, bK, iY, eU, eV, P int32
	var eW, eX, bL, iZ, i0, eY, i1, i2, i3, eZ, e0, i4, i5, i6, i7, i8 int32
	var i9, aq, bM, e1, ja, bN, jb, e2, jc, jd, je, e3, jf, jg, e4, e5 int32
	var Q, jh, ji, bO, jj, jk, jl, jm, bP, jn, jo, e6, e7, jp, jq, jr int32
	var e8, e9, bQ, js, jt, ju, fa, u, jv, jw, jx, jy, fb, jz, jA, jB int32
	var jC, jD, jE, jF, bR, jG, jH, fc, v, ar, jI, R, fd, fe, as, ff int32
	var bS, bT, fg, fh, fi, fj, jJ, fk, fl, fm, fn, bU, bV, bW, fo, jK int32
	var fp, fq, fr, bX, jL, jM, jN, n, fs, S, ft, bY, jO, at, jP, h int32
	var jQ, fu, fv, jR, jS, fw, jT, fx, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var au, j2, bZ, fy, fz, j3, d, b0, j4, fA, b1, j5, j6, fB, fC, j7 int32
	var fD, j8, j9, ka, kb, kc, b2, fE, kd, fF, ke, kf, av, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, fG, aw, b3, ks, fH, kt, ku int32
	var kv, kw, kx, ky, kz, b4, fI, b5, kA, kB, kC, b6, kD, kE, ax, kF int32
	var kG, fJ, kH, w, fK, fL, kI, fM, kJ, T, kK, b7, kL, U, fN, fO int32
	var fP, b8, fQ, b9, fR, ay, ca, cb, cc, cd, kM, fS, fT, ce, fU, cf int32
	var fV, fW, cg, ch, ci, fX, kN, cj, fY, ck, fZ, cl, cm, cn, f0, f1 int32
	var C, co, kO, f2, kP, f3, cp, kQ, kR, f4, f5, kS, kT, f6, kU, f7 int32
	var f8, kV, kW, f9, ga, kX, kY, kZ, cq, k0, k1, k2, cr, V, k3, W int32
	var gb, gc, az, gd, aA, cs, ge, gf, ct, k4, gg, gh, gi, gj, cu, aB int32
	var cv, k5, gk, gl, gm, gn, k6, X, gp, cw, k7, k8, aC, gq, k9, la int32
	var lb, lc, gr, ld, cx, cy, le, lf, lg, lh, li, lj, lk, cz, ll, lm int32
	var gs, x, aD, ln, Y, gt, gu, aE, gv, cA, cB, gw, gx, gy, gz, lo int32
	var gA, gB, gC, gD, cC, cD, cE, gE, lp, gF, gG, gH, cF, lq, lr, ls int32
	var o, gI, aF, lt, lu, lv, lw, gJ, lx, ly, lz, lA, lB, gK, lC, lD int32
	var gL, gM, lE, lF, p, lG, cG, cH, lH, cI, gN, gO, D, lI, cJ, cK int32
	var gP, lJ, lK, lL, lM, lN, lO, lP int32
	var e, lQ, lR, lS, lT, lU, lV, lW, gQ, gR, lX, lY, gS, lZ, cL, gT int64
	var gU, gV, l1, gW, cM, l2, l3, l4 int64
	_, _ = lc, lB
	f = 0
	e = 0
	gX = m.G0
	b = gX - 720
	m.G0 = b
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 252
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gY
	cN = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cN)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+516)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1099511627776
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	m.StepsLeft = c - 1
	Fn6591(m, b+128)
	a = m.M
	c = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 96
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	g = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	E = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	if cN <= cO {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aK = l0 + 1104
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aK == g5 {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aM = l0 + 1128
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aM == g6 {
		goto af
	}
ag:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = 2
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cW = base.B2i32(cU != cV) | base.B2i32(g8 != cV)
	if cW != 0 {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if l == 0 {
		goto f
	}
	ab = l & -1048576
	hN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if hN != 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	hO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dv)+8))))
	if hO != 0 {
		goto ai
	}
	dw = ab - -64
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw+int32(uint32(l)>>6)&16380-256)))))
	dx = int32(uint32(l) >> 3)
	if int32(uint32(hU)>>(uint(dx)%32))&1 != 0 {
		goto f
	}
	dy = 1
	dz = dx&131071 + dy
	hV = 0
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw+int32(uint32(dz)>>3)&32764-256)))))
	if int32(uint32(hW)>>(uint(dz)%32))&dy == hV {
		goto f
	}
	dA = 7
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(hX<<2)+uint32(_consts[0])))
	if uint32(dA) <= uint32(dB) {
		goto aj
	}
	dC = dB
ak:
	m.StepsLeft = c - 1
	Fn3593(m, l|dC)
	a = m.M
	c = m.StepsLeft
f:
	hY = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	dD = hY
al:
	hZ = *(*int32)(unsafe.Add(a, uint32(dD)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bc = *(*int32)(unsafe.Add(a, uint32(h3)+136))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+196))
	H = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(bc)+28))
	if h4 == H {
		goto am
	}
	I = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	dE = -2
	dF = ac * -1640531527
	if uint32(dF) <= 1 {
		goto an
	}
	ad = dF & dE
ao:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	ae = int32(uint32(ad) >> (uint(dG) % 32))
	bd = *(*int32)(unsafe.Add(a, uint32(I+ae<<2)))
	if bd == 0 {
		J = H
		goto j
	}
	dH = 32 - dG
	if I != 0 {
		goto ap
	}
	dI = 0
aq:
	be = I + dI<<2
	if ad == bd&-2 {
		goto ar
	}
as:
	dJ = -1
	dK = int32(int64(dJ<<(uint(dH)%32)) ^ int64(dJ))
	dL = dK & (ae + 1)
	dM = *(*int32)(unsafe.Add(a, uint32(I+dL<<2)))
	if dM == 0 {
		J = H
		goto j
	}
	bf = 2
	af = dL
	bg = dM
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ad == bg&-2 {
		goto au
	}
av:
	dN = (bf + af) & dK
	dO = *(*int32)(unsafe.Add(a, uint32(I+dN<<2)))
	if dO != 0 {
		bf = bf + 1
		af = dN
		bg = dO
		goto at
	}
	J = H
j:
	dR = J
aw:
	bh = dR
	dS = f
	ag = ac
ax:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4
	dU = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if dV != 0 {
		goto ay
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	ld = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ld
	cx = gr
	cy = b + 48
D:
	le = *(*int32)(unsafe.Add(a, uint32(b)+140))
	switch le - 1 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aG = l0 + 1104
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aG == g2 {
		goto aB
	}
aC:
	lQ = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lQ
	aI = l0 + 1128
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aI == g3 {
		goto aD
	}
aE:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	goto ac
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aH + 3936
	cP = *(*int32)(unsafe.Add(a, uint32(aH)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cP
	*(*int32)(unsafe.Add(a, uint32(cP))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+3940)) = aG
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aJ + 3816
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+3820)) = aI
	goto aE
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aL + 3936
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cR
	*(*int32)(unsafe.Add(a, uint32(cR))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+3940)) = aK
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aN + 3816
	cS = *(*int32)(unsafe.Add(a, uint32(aN)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cS
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+3820)) = aM
	goto ag
E:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gM != 4 {
		goto aF
	}
aG:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lF
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lG = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < lG {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cG == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+1100)) = cG
	if cG < 2 {
		goto k
	}
	cH = p + 1104
	lH = *(*int32)(unsafe.Add(a, uint32(p)+1104))
	if cH == lH {
		goto aH
	}
aI:
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(p)+1120)) = l4
	gO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gO == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lI = *(*int32)(unsafe.Add(a, uint32(D)+1128))
	cJ = D + 1128
	if lI == cJ {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(D)+1140)) = gO
k:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25432296
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+516)))
	if uint32(lN) < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lD
	gL = gK
	goto E
r:
	gK = 0
	goto F
G:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(lx))) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(q)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.StepsLeft = c - 1
	lB = m.T0[lA].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto r
aM:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if cU == 1 {
		goto aN
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hb == 0 {
		goto aO
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aO = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	cX = aO & 3
	if 2 <= uint32(cX) {
		goto aP
	}
	aQ = aO & -4
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	if hh&1 != 0 {
		goto aQ
	}
	Z = aQ
aR:
	hj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if hj&1 != 0 {
		goto aS
	}
	cY = Z
aT:
	hl = *(*int32)(unsafe.Add(a, uint32(cY+32)))
	k = hl
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 568
	c0 = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = k
	hm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hq
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if c1 != 0 {
		goto aU
	}
	c2 = f
aV:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+45)))
	if hs&8 != 0 {
		goto aW
	}
	ds = 0
	dt = cZ
	du = c0
aX:
	*(*int32)(unsafe.Add(a, uint32(du))) = dt
	bh = ds
	dS = c3
	ag = f
	goto ax
aN:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	k = ha
	goto l
aO:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	k = hc
	goto l
aP:
	if cX == 3 {
		goto aM
	}
	aP = aO & -4
	he = 0
	hf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	if hf&1 == he {
		k = aP
		goto l
	}
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	k = hg & -8
	goto l
aQ:
	hi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	Z = hi & -8
	goto aR
aS:
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	cY = hk & -8
	goto aT
aU:
	hr = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c2 = hr + 33
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k
	F = b + 12
	ht = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(ht)+1324))
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+52))
	if hu == 0 {
		goto aY
	}
	G = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+40)))
	c5 = 32 - c4
	if G != 0 {
		goto aZ
	}
	c6 = 0
a0:
	aS = G + c6<<2
	c7 = -2
	aT = *(*int32)(unsafe.Add(a, uint32(b+688)))
	c8 = aT * -480352335
	if uint32(c8) <= 1 {
		goto a1
	}
	aa = c8 & c7
a2:
	aU = int32(uint32(aa) >> (uint(c4) % 32))
	aV = aS + aU<<3
	aW = G + aU<<2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		a5 = aV
		a6 = aW
		goto H
	}
	if aa == aX&-2 {
		goto a3
	}
a4:
	c9 = -1
	da = int32(int64(c9<<(uint(c5)%32)) ^ int64(c9))
	aY = da & (aU + 1)
	db = aS + aY<<3
	aZ = G + aY<<2
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dc == 0 {
		a5 = db
		a6 = aZ
		goto H
	}
	dd = aY
	a0 = 2
	a1 = db
	a2 = dc
	de = aZ
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aa == a2&-2 {
		goto a6
	}
a7:
	a3 = (dd + a0) & da
	df = aS + a3<<3
	a4 = G + a3<<2
	dg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if dg != 0 {
		dd = a3
		a0 = a0 + 1
		a1 = df
		a2 = dg
		de = a4
		goto a5
	}
	a5 = df
	a6 = a4
H:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
s:
	dq = 16
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dr == 0 {
		ba = dq
		goto I
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if uint32(hH) < 2 {
		ba = dq
		goto I
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ba = hI + 16
I:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+572))
	hL = *(*int32)(unsafe.Add(a, uint32(ba)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL+(c3-c2)<<2)+16))
	ds = hM
	dt = hK
	du = hJ
	goto aX
aY:
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto s
aZ:
	c6 = int32(1) << (uint(c5) % 32)
	goto a0
a1:
	aa = c7
	goto a2
J:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if uint32(dh) < 2 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = y & -1048576
	hx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hx != 0 {
		goto g
	}
	dj = a8 - -64
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dj+int32(uint32(y)>>6)&16380-256)))))
	dk = int32(uint32(y) >> 3)
	if int32(uint32(hy)>>(uint(dk)%32))&1 != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)+8))))
	if hz != 0 {
		goto a8
	}
	hD = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if hD == 1 {
		goto g
	}
	do = 1
	dp = dk&131071 + do
	hE = 0
	hF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dj+int32(uint32(dp)>>3)&32764-256)))))
	if int32(uint32(hF)>>(uint(dp)%32))&do == hE {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3593(m, y)
	a = m.M
	c = m.StepsLeft
g:
	goto s
a3:
	hv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if hv == aT {
		a7 = aV
		dh = aX
		di = aW
		goto J
	}
	goto a4
a6:
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if hw == aT {
		a7 = a1
		dh = a2
		di = de
		goto J
	}
	goto a7
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dl = 7
	dm = y & dl
	if dm == dl {
		goto a9
	}
	dn = dm
ba:
	m.StepsLeft = c - 1
	Fn3508(m, hA, y&-8, dn)
	a = m.M
	c = m.StepsLeft
	goto s
a9:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB<<2)+uint32(_consts[0])))
	dn = hC
	goto ba
ai:
	hP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(hP)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, hQ, l, hS)
	a = m.M
	c = m.StepsLeft
	hT = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	dD = hT
	goto al
aj:
	dC = dA
	goto ak
am:
	dR = 0
	goto aw
an:
	ad = dE
	goto ao
ap:
	dI = int32(1) << (uint(dH) % 32)
	goto aq
K:
	if uint32(dQ) < 2 {
		J = H
		goto j
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(be+dP<<3)+4))
	J = h7
	goto j
ar:
	h5 = *(*int32)(unsafe.Add(a, uint32(be+ae<<3)))
	if h5 == ac {
		dP = ae
		dQ = bd
		goto K
	}
	goto as
au:
	h6 = *(*int32)(unsafe.Add(a, uint32(be+af<<3)))
	if h6 == ac {
		dP = af
		dQ = bg
		goto K
	}
	goto av
ay:
	K = b + 84
	bi = dT
	bj = dV
	dW = 4
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h8 == bi {
		goto bc
	}
	L = dW
	eb = bi
bd:
	*(*int32)(unsafe.Add(a, uint32(eb<<2+L))) = bj
	ij = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = ij + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	ec = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if ec != 0 {
		bi = ai
		bj = ec
		dW = L
		goto bb
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	ik = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ik
	bu = b + 48
	if ai == bt {
		cx = bt
		cy = bu
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	il = *(*int32)(unsafe.Add(a, uint32(ed)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+32))
	m.StepsLeft = c - 1
	q = m.T0[im].(func(*base.Module, int32, int32) int32)(m, ed, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto r
	}
	bv = l0 + 48
	r = b + 576
	ee = b + 624
	aj = b + 696
	ef = b + 716
	bw = b + 528
	bx = b + 548
	N = bh
	by = L
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = 0
	if N == eg {
		aC = eg
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	eh = N + 4
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(eh)))
	if bz != ak {
		goto bg
	}
bh:
	if ak == 0 {
		goto bi
	}
	s = *(*int32)(unsafe.Add(a, uint32(bz)))
	ei = 16
	z = s + ei
	bA = 0
	in = m.G0
	i = in - ei
	m.G0 = i
	io = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if io == bA {
		bG = bA
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if ej != 0 {
		goto bj
	}
	al = -2
bk:
	en = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ep = int32(uint32(al) >> (uint(eo) % 32))
	O = en + ep<<2
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if eq == 0 {
		A = O
		goto d
	}
	if eq&-2 != al {
		goto t
	}
	if en != 0 {
		goto bl
	}
	er = 0
bm:
	bB = *(*int32)(unsafe.Add(a, uint32(O+er<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(K)))
	if bB == es {
		A = O
		goto d
	}
	et = 0
	if base.B2i32(bB == et)|base.B2i32(es == et) != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	iq = Fn1424(m, bB, i)
	a = m.M
	c = m.StepsLeft
	if iq == 0 {
		goto t
	}
	lS = *(*int64)(unsafe.Add(a, uint32(i)))
	ir = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = c - 1
	is = Fn1423(m, ir, i+8)
	a = m.M
	c = m.StepsLeft
	if is == 0 {
		goto bn
	}
	lT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if lS == lT {
		A = O
		goto d
	}
t:
	eu = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ev = -1
	it = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ew = 32 - it
	ex = int32(int64(ev<<(uint(ew)%32)) ^ int64(ev))
	ey = ex & (ep + 1)
	ez = ey << 2
	bC = eu + ez
	eA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eA == 0 {
		A = bC
		goto d
	}
	eB = 2
	bD = eB
	bE = bC
	eC = eA
	eD = eu + int32(1)<<(uint(ew)%32)<<(uint(eB)%32) + ez
	eE = ey
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eC&-2 != al {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(K)))
	if bF == eF {
		A = bE
		goto d
	}
	eG = 0
	if base.B2i32(bF == eG)|base.B2i32(eF == eG) != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	iu = Fn1424(m, bF, i)
	a = m.M
	c = m.StepsLeft
	if iu == 0 {
		goto u
	}
	lU = *(*int64)(unsafe.Add(a, uint32(i)))
	iv = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = c - 1
	iw = Fn1423(m, iv, i+8)
	a = m.M
	c = m.StepsLeft
	if iw == 0 {
		goto bp
	}
	lV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if lU == lV {
		A = bE
		goto d
	}
u:
	eH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eI = (bD + eE) & ex
	am = eH + eI<<2
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if eH != 0 {
		goto bq
	}
	eJ = 0
br:
	eK = *(*int32)(unsafe.Add(a, uint32(am)))
	if eK != 0 {
		bD = bD + 1
		bE = am
		eC = eK
		eD = am + eJ<<2
		eE = eI
		goto bo
	}
	A = am
d:
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	bG = base.B2i32(1 < uint32(iy))
L:
	m.G0 = i + 16
	if bG == 0 {
		aC = N
		goto m
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 152
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	if base.B2i32(eL == an)|base.B2i32(eL == s) == an {
		goto bs
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	ao = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(ao)+792))
	*(*int32)(unsafe.Add(a, uint32(ao)+792)) = iD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ao
	iE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -523986010112
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = E
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = eM
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	m.StepsLeft = c - 1
	iH = Fn2459(m, s, l0, b+128, r)
	a = m.M
	c = m.StepsLeft
	if iH == eM {
		goto bt
	}
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lW | -498216206336
	iK = *(*int32)(unsafe.Add(a, uint32(b)+568))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = E
	iM = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 540
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = c - 1
	iQ = Fn6436(m, iP, l0, bx)
	a = m.M
	c = m.StepsLeft
	if iQ == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = -523986010112
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 520
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 0
	m.StepsLeft = c - 1
	t = Fn6707(m, l0, 8422596, 3, b+568)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto bv
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&512 == 0 {
		bL = t
		goto M
	}
	if bI&2048 != 0 {
		goto bw
	}
	iU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(t)))
	if eN&64 != 0 {
		goto bx
	}
	B = iU
by:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eN&1024 != 0 {
		goto bz
	}
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	eS = (iX + 208) & 255
	if uint32(ap) < 2 {
		P = eS
		goto v
	}
	eT = eS
	bK = B + 2
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	eU = eT*10 + (iY+208)&255
	eV = bK + 2
	if uint32(eV) < uint32(B+ap<<1) {
		eT = eU
		bK = eV
		goto bA
	}
	P = eU
v:
	if P < 0 {
		bL = t
		goto M
	}
	eW = P
bB:
	eX = 1
	bL = eW<<(uint(eX)%32) | eX
M:
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bL
	iZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = b + 708
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = -523986010112
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = base.I64_extend_i32_u(eY) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b + 688
	i1 = *(*int32)(unsafe.Add(a, uint32(eY)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(i3)+20))
	if eZ != 0 {
		goto bC
	}
bD:
	m.StepsLeft = c - 1
	i4 = Fn6978(m, l0, bx, r, ef, aj)
	a = m.M
	c = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i6
	if i4 != 0 {
		goto N
	}
	u = 0
a:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+688))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(b)+708))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy
	fb = u
bE:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	switch jz - 1 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	j = b + 60
	dX = 4
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bk == dX {
		goto bH
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ah != 0 {
		goto bI
	}
	bn = 1
bJ:
	d1 = bn << 2
	m.StepsLeft = c - 1
	d2 = Fn1064(m, bk, d1)
	a = m.M
	c = m.StepsLeft
	if d2 == 0 {
		goto bK
	}
	ea = d2
bL:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ea
	bs = 1
O:
	if bs == 0 {
		goto bM
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = ih
	eb = ii
	goto bd
e:
	bs = 0
	goto O
bK:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if br&1 == 0 {
		goto bN
	}
	d8 = br & -2
	ig = *(*int32)(unsafe.Add(a, uint32(d8)+112))
	m.StepsLeft = c - 1
	d9 = Fn5610(m, ig, 2, d1, bk, d8)
	a = m.M
	c = m.StepsLeft
	if d9 != 0 {
		ea = d9
		goto bL
	}
	goto e
P:
	id = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d6 = id << 2
	if d6 != 0 {
		goto bO
	}
bP:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bq
	bs = d7
	goto O
bQ:
	d3 = bl & -2
	ib = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	bp = 0
	m.StepsLeft = c - 1
	d4 = Fn5610(m, ib, bp, 4, bp, d3)
	a = m.M
	c = m.StepsLeft
	if d4 == bp {
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d5 = ic
	bq = d4
	goto P
bH:
	m.StepsLeft = c - 1
	dY = Fn1061(m, 4)
	a = m.M
	c = m.StepsLeft
	if dY != 0 {
		d5 = dX
		bq = dY
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl&1 != 0 {
		goto bQ
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+73)) = uint8(h9)
	goto e
bR:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if bo&1 != 0 {
		goto bS
	}
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(bo)+74)) = uint8(ia)
	goto e
bI:
	if 268435455 < uint32(ah) {
		goto bR
	}
	bm = 1
	dZ = 3
	d0 = ah << (uint(dZ) % 32)
	bn = ah<<(uint(bm)%32) | base.B2i32(uint32(dZ) < uint32(bm<<(uint(0-base.I32_clz(d0-bm))%32)-d0))
	goto bJ
bS:
	m.StepsLeft = c - 1
	Fn6732(m, bo&-2)
	a = m.M
	c = m.StepsLeft
	goto e
bO:
	base.MemoryCopy(m, bq, d5, d6)
	goto bP
bN:
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+73)) = uint8(ie)
	goto e
bM:
	gL = 0
	goto E
bT:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	la = *(*int32)(unsafe.Add(a, uint32(q)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	m.StepsLeft = c - 1
	lc = m.T0[lb].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	cx = k9
	cy = bu
	goto D
m:
	gq = by + 4
	if gq != L+ai<<2 {
		N = aC
		by = gq
		goto be
	}
	goto bU
bg:
	if ak != 0 {
		eh = ak + 24
		goto bf
	}
	goto bh
bi:
	aC = N
	goto m
bp:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = c - 1
	ip = Fn1424(m, ej, i+8)
	a = m.M
	c = m.StepsLeft
	if ip == 0 {
		bG = bA
		goto L
	}
	ek = -2
	lR = *(*int64)(unsafe.Add(a, uint32(i)+8))
	el = base.I32_wrap_i64(lR) * -1640531527
	if uint32(el) <= 1 {
		goto bV
	}
	em = el & ek
bW:
	al = em
	goto bk
bV:
	em = ek
	goto bW
bl:
	er = int32(1) << (uint(32-eo) % 32)
	goto bm
bq:
	eJ = int32(1) << (uint(32-ix) % 32)
	goto br
w:
	if cW != 0 {
		goto bX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cr = *(*int32)(unsafe.Add(a, uint32(k2)+136))
	V = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	if k3 == V {
		goto bY
	}
	W = *(*int32)(unsafe.Add(a, uint32(cr)+24))
	gb = -2
	gc = ag * -1640531527
	if uint32(gc) <= 1 {
		goto bZ
	}
	az = gc & gb
b0:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+16)))
	aA = int32(uint32(az) >> (uint(gd) % 32))
	cs = *(*int32)(unsafe.Add(a, uint32(W+aA<<2)))
	if cs == 0 {
		X = V
		goto n
	}
	ge = 32 - gd
	if W != 0 {
		goto b1
	}
	gf = 0
b2:
	ct = W + gf<<2
	if az == cs&-2 {
		goto b3
	}
b4:
	gg = -1
	gh = int32(int64(gg<<(uint(ge)%32)) ^ int64(gg))
	gi = gh & (aA + 1)
	gj = *(*int32)(unsafe.Add(a, uint32(W+gi<<2)))
	if gj == 0 {
		X = V
		goto n
	}
	cu = 2
	aB = gi
	cv = gj
b5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az == cv&-2 {
		goto b6
	}
b7:
	gk = (cu + aB) & gh
	gl = *(*int32)(unsafe.Add(a, uint32(W+gk<<2)))
	if gl != 0 {
		cu = cu + 1
		aB = gk
		cv = gl
		goto b5
	}
	X = V
n:
	gp = X
b8:
	cw = gp
Q:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k8
	aC = cw
	goto m
bs:
	m.StepsLeft = c - 1
	Fn1990(m, b+32)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bH
	if bH != 0 {
		goto b9
	}
	fH = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fH
	if b3 != 0 {
		goto cb
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+32)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		goto G
	}
	goto w
R:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(fG < 2)|base.B2i32(fG == 3) != 0 {
		aw = 0
		goto x
	}
	m.StepsLeft = c - 1
	Fn2480(m, l0)
	a = m.M
	c = m.StepsLeft
	aw = 1
	goto x
S:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+552))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(kq))) = kr
	goto R
bt:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+568))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iJ
	goto S
bu:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+540))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	goto S
bv:
	fb = 0
	goto bE
bw:
	eW = int32(uint32(bI) >> 16)
	goto bB
bx:
	B = t + 8
	goto by
bz:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	eO = (iV - 48) & 255
	if uint32(ap) < 2 {
		P = eO
		goto v
	}
	eP = eO
	bJ = B + 1
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	eQ = eP*10 + (iW-48)&255
	eR = bJ + 1
	if uint32(eR) < uint32(B+ap) {
		eP = eQ
		bJ = eR
		goto cc
	}
	P = eQ
	goto v
N:
	aq = 1
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if gQ&-4294967296 != -498216206336 {
		u = aq
		goto a
	}
	bM = base.I32_wrap_i64(gQ)
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	ja = *(*int32)(unsafe.Add(a, uint32(e1)))
	bN = *(*int32)(unsafe.Add(a, uint32(ja)))
	if base.B2i32(bN == 25515568)|base.B2i32(bN == 25515592) != 0 {
		goto T
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+4)))
	if jb&48 == 0 {
		goto cd
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if e3 == 0 {
		u = aq
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(e3)+28))
	if jf == 0 {
		u = aq
		goto a
	}
T:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 588
	e4 = 8
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = l0 + 56
	gR = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 3
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+576)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b + 640
	lX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jg
	lY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+548)))
	gS = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lY | gS
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ee
	Q = b + 568
	jh = *(*int32)(unsafe.Add(a, uint32(Q)))
	lZ = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(jh-16))) = lZ
	ji = *(*int32)(unsafe.Add(a, uint32(Q)))
	cL = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(ji-e4))) = cL
	if cL&-4294967296 != gS {
		goto y
	}
	bO = base.I32_wrap_i64(cL)
	jj = *(*int32)(unsafe.Add(a, uint32(bO)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+6)))
	if jm&2 == 0 {
		goto y
	}
	gT = *(*int64)(unsafe.Add(a, uint32(aj)))
	if gT&-4294967296 != -498216206336 {
		goto h
	}
	bP = base.I32_wrap_i64(gT)
	jn = *(*int32)(unsafe.Add(a, uint32(bP)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	e6 = *(*int32)(unsafe.Add(a, uint32(jo)))
	if base.B2i32(e6 != 25515568)&base.B2i32(e6 != 25515592) != 0 {
		goto h
	}
	gU = *(*int64)(unsafe.Add(a, uint32(bP+16)))
	if gU&96 != 0 {
		goto h
	}
	e7 = base.I32_wrap_i64(gU)
	if e7&128|base.B2i32(e7&7 == 6) != 0 {
		goto h
	}
	gV = int64(*(*uint32)(unsafe.Add(a, uint32(bP+32))))
	if gV == 0 {
		goto h
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gV))+8)))
	if jp&14 == 0 {
		goto y
	}
h:
	jq = *(*int32)(unsafe.Add(a, uint32(Q)))
	jr = *(*int32)(unsafe.Add(a, uint32(bO+56)))
	e8 = *(*int32)(unsafe.Add(a, uint32(jr)+840))
	if e8 != 0 {
		goto ce
	}
	e9 = bO
cf:
	*(*int64)(unsafe.Add(a, uint32(jq-8))) = base.I64_extend_i32_u(e9) | -498216206336
y:
	m.StepsLeft = c - 1
	bQ = Fn5155(m, l0, Q, 0, e5)
	a = m.M
	c = m.StepsLeft
	if bQ != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 8637672
	jt = *(*int32)(unsafe.Add(a, uint32(b)+588))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	fa = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if fa == ee {
		u = bQ
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, fa)
	a = m.M
	c = m.StepsLeft
	u = bQ
	goto a
ci:
	m.StepsLeft = c - 1
	i7 = m.T0[e0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bx, r, ef, aj)
	a = m.M
	c = m.StepsLeft
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(i8))) = i9
	if i7 != 0 {
		goto N
	}
	u = 0
	goto a
bC:
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	if e0 != 0 {
		goto ci
	}
	goto bD
cd:
	e2 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(e2)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+132))
	m.StepsLeft = c - 1
	je = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, e2, bM)
	a = m.M
	c = m.StepsLeft
	if je != 0 {
		goto T
	}
	u = aq
	goto a
ce:
	e9 = e8
	goto cf
cg:
	js = *(*int32)(unsafe.Add(a, uint32(Q)))
	l1 = *(*int64)(unsafe.Add(a, uint32(js-16)))
	*(*int64)(unsafe.Add(a, uint32(bw))) = l1
	goto ch
o:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = -523986010112
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jO
	if fb != 0 {
		goto cj
	}
	bZ = bY
	fy = bY
ck:
	fz = b + 56
	j3 = m.G0
	d = j3 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bZ
	b0 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b0
	l2 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l2
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fA = d + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fA
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j4
	b1 = d + 32
	if fy != 0 {
		goto cl
	}
	fB = fA
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	fC = d + 16
	m.StepsLeft = c - 1
	j7 = Fn2500(m, s, l0, fC)
	a = m.M
	c = m.StepsLeft
	if j7 == 0 {
		goto z
	}
	fD = d + 44
	m.StepsLeft = c - 1
	j8 = Fn2478(m, l0, fC, fD, b1)
	a = m.M
	c = m.StepsLeft
	if j8 == 0 {
		goto z
	}
	m.StepsLeft = c - 1
	j9 = Fn2499(m, s, l0, S, ft, fD, b1)
	a = m.M
	c = m.StepsLeft
	if j9 == 0 {
		goto z
	}
	ka = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b2 = kc
cn:
	fE = 1
	if b2 == 0 {
		av = fE
		goto A
	}
	kd = *(*int32)(unsafe.Add(a, uint32(fz)))
	if kd != 0 {
		goto co
	}
	l3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(bu))) = l3
	*(*int32)(unsafe.Add(a, uint32(fz))) = b2
	av = fE
A:
	kg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	kh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(kg))) = kh
	m.G0 = d + 48
	ki = *(*int32)(unsafe.Add(a, uint32(b)+568))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(b)+520))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(kk))) = kl
	km = *(*int32)(unsafe.Add(a, uint32(b)+540))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(km))) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(b)+552))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	if av != 0 {
		aw = 1
		goto x
	}
	goto R
cp:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+468))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+464))
	fc = jG - jH
	v = 0
	ar = *(*int32)(unsafe.Add(a, uint32(jF)+48))
	if ar == v {
		n = v
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if jI == 0 {
		n = v
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	fd = -2
	fe = bR * -480352335
	if uint32(fe) <= 1 {
		goto cq
	}
	as = fe & fd
cr:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	bS = int32(uint32(as) >> (uint(ff) % 32))
	bT = *(*int32)(unsafe.Add(a, uint32(R+bS<<2)))
	if bT == 0 {
		n = v
		goto b
	}
	fg = 32 - ff
	if R != 0 {
		goto cs
	}
	fh = 0
ct:
	fi = R + fh<<2
	if as == bT&-2 {
		goto cu
	}
cv:
	fk = -1
	fl = int32(int64(fk<<(uint(fg)%32)) ^ int64(fk))
	fm = fl & (bS + 1)
	fn = *(*int32)(unsafe.Add(a, uint32(R+fm<<2)))
	if fn == 0 {
		n = v
		goto b
	}
	bU = 2
	bV = fn
	bW = fm
cw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if as == bV&-2 {
		goto cx
	}
cy:
	fp = (bU + bW) & fl
	fq = *(*int32)(unsafe.Add(a, uint32(R+fp<<2)))
	if fq != 0 {
		bU = bU + 1
		bV = fq
		bW = fp
		goto cw
	}
	n = v
b:
	if n != 0 {
		goto cz
	}
	fs = 0
cA:
	S = fs
	goto o
bF:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	S = jE
	goto o
bG:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if jA != 1 {
		jD = *(*int32)(unsafe.Add(a, uint32(b)+208))
		S = jD - 32 | 3
		goto o
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jB != 1 {
		goto cp
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	S = jC - 48 | 1
	goto o
cq:
	as = fd
	goto cr
cs:
	fh = int32(1) << (uint(fg) % 32)
	goto ct
U:
	if uint32(fr) < 2 {
		n = v
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if uint32(jL) <= uint32(fc) {
		n = v
		goto b
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(jM+fc<<2)))
	n = jN
	goto b
cu:
	fj = fi + bS*20
	jJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	if jJ == bR {
		fr = bT
		bX = fj
		goto U
	}
	goto cv
cx:
	fo = fi + bW*20
	jK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if jK == bR {
		fr = bV
		bX = fo
		goto U
	}
	goto cy
cz:
	fs = n | 2
	goto cA
cj:
	at = b + 688
	jP = m.G0
	h = jP - 16
	m.G0 = h
	gW = *(*int64)(unsafe.Add(a, uint32(bw)))
	cM = gW & -4294967296
	if cM != -532575944704 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = -523986010112
	au = 1
B:
	m.G0 = h + 16
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	bZ = j2
	fy = au
	goto ck
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	if cM == -498216206336 {
		goto cD
	}
cE:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 488, 0)
	a = m.M
	c = m.StepsLeft
V:
	au = 0
	goto B
cB:
	if cM != -523986010112 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = -523986010112
	au = 1
	goto B
cF:
	j0 = *(*int32)(unsafe.Add(a, uint32(h)))
	j1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1
	goto V
cD:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(gW)
	fu = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + fu
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = jQ
	fv = h + 8
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[2])))
	fw = h + fu
	m.StepsLeft = c - 1
	jT = Fn2498(m, l0, fv, jS+1584, 3, at, r, fw)
	a = m.M
	c = m.StepsLeft
	if jT == 0 {
		goto cF
	}
	fx = 1
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	jW = Fn2498(m, l0, fv, jV+1780, fx, at, r, fw)
	a = m.M
	c = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(h)))
	jY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jY
	if jW == 0 {
		goto V
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jZ == 1 {
		au = fx
		goto B
	}
	goto cE
z:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kf
	av = 0
	goto A
cl:
	m.StepsLeft = c - 1
	j5 = Fn2499(m, s, l0, S, ft, d+44, b1)
	a = m.M
	c = m.StepsLeft
	if j5 != 0 {
		b2 = bZ
		goto cn
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	fB = j6
	goto cm
co:
	fF = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 489, fF)
	a = m.M
	c = m.StepsLeft
	av = fF
	goto A
b9:
	ks = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	fH = ks
	goto ca
cb:
	kt = *(*int32)(unsafe.Add(a, uint32(b3)+792))
	*(*int32)(unsafe.Add(a, uint32(b3)+792)) = kt - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+32)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto w
	}
	goto G
bX:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ku == 1 {
		goto cG
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kx == 0 {
		goto cH
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b4 = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	fI = b4 & 3
	if 2 <= uint32(fI) {
		goto cI
	}
	b6 = b4 & -4
	kD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)))))
	if kD&1 != 0 {
		goto cJ
	}
	ax = b6
cK:
	kF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if kF&1 != 0 {
		goto cL
	}
	fJ = ax
cM:
	kH = *(*int32)(unsafe.Add(a, uint32(fJ+32)))
	w = kH
p:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if fL != 0 {
		goto cN
	}
	fM = fK
cO:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+45)))
	if kJ&8 == 0 {
		cw = fK
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = w
	T = b + 568
	kK = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(kK)+1324))
	kL = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	if kL == 0 {
		goto cP
	}
	U = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+40)))
	fO = 32 - fN
	if U != 0 {
		goto cQ
	}
	fP = 0
cR:
	b8 = U + fP<<2
	fQ = -2
	b9 = *(*int32)(unsafe.Add(a, uint32(b+688)))
	fR = b9 * -480352335
	if uint32(fR) <= 1 {
		goto cS
	}
	ay = fR & fQ
cT:
	ca = int32(uint32(ay) >> (uint(fN) % 32))
	cb = b8 + ca<<3
	cc = U + ca<<2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 0 {
		cl = cb
		cm = cc
		goto W
	}
	if ay == cd&-2 {
		goto cU
	}
cV:
	fS = -1
	fT = int32(int64(fS<<(uint(fO)%32)) ^ int64(fS))
	ce = fT & (ca + 1)
	fU = b8 + ce<<3
	cf = U + ce<<2
	fV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fV == 0 {
		cl = fU
		cm = cf
		goto W
	}
	fW = ce
	cg = 2
	ch = fU
	ci = fV
	fX = cf
cW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ay == ci&-2 {
		goto cX
	}
cY:
	cj = (fW + cg) & fT
	fY = b8 + cj<<3
	ck = U + cj<<2
	fZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if fZ != 0 {
		fW = cj
		cg = cg + 1
		ch = fY
		ci = fZ
		fX = ck
		goto cW
	}
	cl = fY
	cm = ck
W:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
C:
	f9 = 16
	ga = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ga == 0 {
		cq = f9
		goto X
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+572))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	if uint32(kY) < 2 {
		cq = f9
		goto X
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	cq = kZ + 16
X:
	k0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0+(dS-fM)<<2)+16))
	cw = k1
	goto Q
cG:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	w = kw
	goto p
cH:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+488))
	w = ky
	goto p
cI:
	if fI == 3 {
		goto bT
	}
	b5 = b4 & -4
	kA = 0
	kB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)))))
	if kB&1 == kA {
		w = b5
		goto p
	}
	kC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)))))
	w = kC & -8
	goto p
cJ:
	kE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6)))))
	ax = kE & -8
	goto cK
cL:
	kG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	fJ = kG & -8
	goto cM
cN:
	kI = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	fM = kI + 33
	goto cO
cP:
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
	goto C
cQ:
	fP = int32(1) << (uint(fO) % 32)
	goto cR
cS:
	ay = fQ
	goto cT
Y:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if uint32(f0) < 2 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = C & -1048576
	kO = *(*int32)(unsafe.Add(a, uint32(co)))
	if kO != 0 {
		goto i
	}
	f2 = co - -64
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2+int32(uint32(C)>>6)&16380-256)))))
	f3 = int32(uint32(C) >> 3)
	if int32(uint32(kP)>>(uint(f3)%32))&1 != 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+32))
	kQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp)+8))))
	if kQ != 0 {
		goto cZ
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if kU == 1 {
		goto i
	}
	f7 = 1
	f8 = f3&131071 + f7
	kV = 0
	kW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2+int32(uint32(f8)>>3)&32764-256)))))
	if int32(uint32(kW)>>(uint(f8)%32))&f7 == kV {
		goto i
	}
	m.StepsLeft = c - 1
	Fn3593(m, C)
	a = m.M
	c = m.StepsLeft
i:
	goto C
cU:
	kM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if kM == b9 {
		cn = cb
		f0 = cd
		f1 = cc
		goto Y
	}
	goto cV
cX:
	kN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if kN == b9 {
		cn = ch
		f0 = ci
		f1 = fX
		goto Y
	}
	goto cY
cZ:
	kR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	f4 = 7
	f5 = C & f4
	if f5 == f4 {
		goto c0
	}
	f6 = f5
c1:
	m.StepsLeft = c - 1
	Fn3508(m, kR, C&-8, f6)
	a = m.M
	c = m.StepsLeft
	goto C
c0:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS<<2)+uint32(_consts[0])))
	f6 = kT
	goto c1
bY:
	gp = 0
	goto b8
bZ:
	az = gb
	goto b0
b1:
	gf = int32(1) << (uint(ge) % 32)
	goto b2
Z:
	if uint32(gn) < 2 {
		X = V
		goto n
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ct+gm<<3)+4))
	X = k6
	goto n
b3:
	k4 = *(*int32)(unsafe.Add(a, uint32(ct+aA<<3)))
	if k4 == ag {
		gm = aA
		gn = cs
		goto Z
	}
	goto b4
b6:
	k5 = *(*int32)(unsafe.Add(a, uint32(ct+aB<<3)))
	if k5 == ag {
		gm = aB
		gn = cv
		goto Z
	}
	goto b7
q:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = lt
	m.StepsLeft = c - 1
	lu = Fn2481(m, l0, aF, cx, cy, b+576)
	a = m.M
	c = m.StepsLeft
	lv = *(*int32)(unsafe.Add(a, uint32(b)+568))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lw
	if lu != 0 {
		gK = 1
		goto F
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gJ
	goto r
c2:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+468))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	gs = ll - lm
	x = 0
	aD = *(*int32)(unsafe.Add(a, uint32(lk)+48))
	if aD == x {
		o = x
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if ln == 0 {
		o = x
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	gt = -2
	gu = cz * -480352335
	if uint32(gu) <= 1 {
		goto c3
	}
	aE = gu & gt
c4:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	cA = int32(uint32(aE) >> (uint(gv) % 32))
	cB = *(*int32)(unsafe.Add(a, uint32(Y+cA<<2)))
	if cB == 0 {
		o = x
		goto c
	}
	gw = 32 - gv
	if Y != 0 {
		goto c5
	}
	gx = 0
c6:
	gy = Y + gx<<2
	if aE == cB&-2 {
		goto c7
	}
c8:
	gA = -1
	gB = int32(int64(gA<<(uint(gw)%32)) ^ int64(gA))
	gC = gB & (cA + 1)
	gD = *(*int32)(unsafe.Add(a, uint32(Y+gC<<2)))
	if gD == 0 {
		o = x
		goto c
	}
	cC = 2
	cD = gD
	cE = gC
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aE == cD&-2 {
		goto da
	}
db:
	gF = (cC + cE) & gB
	gG = *(*int32)(unsafe.Add(a, uint32(Y+gF<<2)))
	if gG != 0 {
		cC = cC + 1
		cD = gG
		cE = gF
		goto c9
	}
	o = x
c:
	if o != 0 {
		goto dc
	}
	gI = 0
dd:
	aF = gI
	goto q
az:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aF = lj
	goto q
aA:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if lf != 1 {
		li = *(*int32)(unsafe.Add(a, uint32(b)+208))
		aF = li - 32 | 3
		goto q
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if lg != 1 {
		goto c2
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aF = lh - 48 | 1
	goto q
c3:
	aE = gt
	goto c4
c5:
	gx = int32(1) << (uint(gw) % 32)
	goto c6
aa:
	if uint32(gH) < 2 {
		o = x
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if uint32(lq) <= uint32(gs) {
		o = x
		goto c
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(lr+gs<<2)))
	o = ls
	goto c
c7:
	gz = gy + cA*20
	lo = *(*int32)(unsafe.Add(a, uint32(gz)))
	if lo == cz {
		gH = cB
		cF = gz
		goto aa
	}
	goto c8
da:
	gE = gy + cE*20
	lp = *(*int32)(unsafe.Add(a, uint32(gE)))
	if lp == cz {
		gH = cD
		cF = gE
		goto aa
	}
	goto db
dc:
	gI = o | 2
	goto dd
aF:
	m.StepsLeft = c - 1
	Fn1062(m, gM)
	a = m.M
	c = m.StepsLeft
	goto aG
aH:
	*(*int64)(unsafe.Add(a, uint32(p)+1120)) = -523986010112
	cI = *(*int32)(unsafe.Add(a, uint32(p)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+1104)) = cI + 3936
	gN = *(*int32)(unsafe.Add(a, uint32(cI)+3940))
	*(*int32)(unsafe.Add(a, uint32(p)+1108)) = gN
	*(*int32)(unsafe.Add(a, uint32(gN))) = cH
	*(*int32)(unsafe.Add(a, uint32(cI)+3940)) = cH
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(D)+1140)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(D)+112))
	*(*int32)(unsafe.Add(a, uint32(D)+1128)) = cK + 3816
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+3820))
	*(*int32)(unsafe.Add(a, uint32(D)+1132)) = gP
	*(*int32)(unsafe.Add(a, uint32(gP))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cK)+3820)) = cJ
	goto aK
aL:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lP
	m.G0 = b + 720
	m.StepsLeft = c
	return gL
}
func Fn2722(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cn, f5, c, bb, j, f6, f7, f8, f9, ga, L, co, v, gb, ad, ae int32
	var cp, gc, N, O, gd, af, ag, ge, gf, gg, cq, gh, cr, gi, cs, gj int32
	var ct, gk, cu, bc, cv, cw, g, cx, gl, gm, gn, gp, gq, ah, ai, gr int32
	var gs, aj, gt, gu, gv, gw, gx, gy, ak, gz, gA, gB, gC, gD, al, am int32
	var gE, gF, gG, cy, cz, gH, gI, cA, gJ, gK, cB, gL, gM, B, gN, an int32
	var gO, bd, gP, gQ, gR, gS, gT, cC, h, cD, gU, cE, cF, gV, cG, gW int32
	var be, cH, cI, cJ, gX, gY, gZ, cK, bf, cL, g0, g1, g2, cM, cN, g3 int32
	var cO, g4, cP, bg, cQ, cR, P, g5, cS, f, bh, cT, cU, g6, g7, g8 int32
	var cV, g9, cW, ha, hb, ao, hc, cX, bi, cY, cZ, c0, c1, hd, c2, he int32
	var e, hf, Q, hg, w, hh, ap, aq, c3, c4, hi, R, S, hj, ar, as int32
	var hk, hl, c5, hm, c6, hn, c7, ho, c8, hp, bj, c9, da, db, hq, dc int32
	var dd, de, df, bk, dg, dh, di, hr, bl, dj, bm, at, hs, ht, au, bn int32
	var bo, bp, hu, hv, bq, dk, T, br, dl, bs, dm, bt, dn, bu, bv, do int32
	var hw, dp, dq, dr, ds, dt, du, k, l, hx, dv, hy, dw, hz, dx, hA int32
	var dy, hB, dz, hC, dA, hD, dB, hE, dC, dD, bw, bx, dE, hF, hG, hH int32
	var dF, hI, hJ, dG, hK, hL, hM, hN, hO, av, aw, hP, hQ, ax, hR, hS int32
	var hT, hU, hV, hW, ay, hX, hY, hZ, h0, h1, az, aA, h2, h3, aB, h4 int32
	var aC, aD, dH, h5, t, h6, by, dI, dJ, dK, bz, dL, C, aE, h7, dM int32
	var dN, bA, dO, h8, h9, dP, dQ, dR, aF, ia, x, i, D, E, ib, ic int32
	var U, dS, dT, dU, bB, dV, dW, aG, bC, bD, bE, bF, id, dX, dY, bG int32
	var dZ, bH, d0, d1, bI, bJ, bK, d2, ie, bL, d3, bM, d4, bN, d5, d6 int32
	var d7, V, W, X, d8, d9, Y, ea, ig, ih, eb, ec, ii, ij, ik, bO int32
	var il, im, in, ed, io, ee, ip, F, iq, ef, aH, bP, Z, ir, is, bQ int32
	var it, eg, bR, iu, eh, iv, iw, ei, ix, iy, ej, ek, el, em, en, iz int32
	var aI, d, iA, iB, bS, aa, eo, y, iC, aJ, aK, ep, eq, iD, ab, ac int32
	var iE, aL, aM, iF, iG, er, iH, aN, iI, iJ, iK, iL, iM, iN, aO, iO int32
	var iP, iQ, iR, iS, aP, aQ, iT, es, iU, aR, iV, et, iW, eu, aS, iX int32
	var iY, iZ, ev, ew, i0, bT, ex, bU, ey, i1, bV, aT, i2, i3, aU, bW int32
	var bX, bY, i4, i5, bZ, ez, u, G, eA, b0, eB, b1, eC, b2, b3, eD int32
	var i6, eE, eF, eG, eH, eI, b4, n, o, i7, eJ, i8, eK, i9, eL, ja int32
	var eM, jb, eN, jc, eO, jd, eP, je, eQ, eR, eS, H, eT, eU, b5, eV int32
	var b6, eW, b7, b8, eX, jf, eY, eZ, e0, e1, e2, b9, p, q, jg, e3 int32
	var jh, e4, ji, e5, jj, e6, jk, e7, jl, e8, jm, e9, jn, fa, fb, fc int32
	var ca, cb, fd, fe, cc, ff, cd, fg, ce, cf, fh, jo, fi, fj, fk, fl int32
	var fm, fn, r, s, jp, fo, jq, fp, jr, fq, js, fr, jt, fs, ju, ft int32
	var jv, fu, jw, fv, fw, jx, jy, fx, cg, fy, ch, fz, jz, jA, jB, jC int32
	var fA, ci, fB, jD, fC, jE, jF, jG, fD, jH, jI, fE, fF, jJ, jK, jL int32
	var jM, jN, aV, aW, jO, jP, aX, jQ, jR, jS, jT, jU, jV, aY, jW, jX int32
	var jY, jZ, j0, aZ, a0, j1, fG, j2, j3, j4, fH, j5, j6, fI, j7, j8 int32
	var j9, ka, kb, a1, a2, kc, kd, a3, ke, kf, kg, kh, ki, kj, a4, kk int32
	var kl, km, kn, ko, a5, a6, kp, I, J, fJ, fK, fL, fM, kq, kr, fN int32
	var ks, kt, ku, z, cj, kv, kw, fO, a7, ck, fP, fQ, kx, fR, ky, kz int32
	var fS, kA, kB, kC, kD, kE, fT, kF, kG, kH, fU, kI, fV, kJ, kK, cl int32
	var fW, fX, kL, K, kM, fY, fZ, kN, kO, kP, kQ, A, kR, a8, kS, kT int32
	var a9, kU, kV, ba, kW int32
	var f0, f1, cm, f2, f3, f4, kX, kY, kZ int64
	cn = 0
	f5 = m.G0
	c = f5 - 160
	m.G0 = c
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+88)))
	if f6&8 == cn {
		goto E
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+92)))
	if f7 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f8 = Fn2617(m, l0, bb+60)
	a = m.M
	b = m.StepsLeft
	if f8 == 0 {
		goto ag
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+96))
	L = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(L)+392)))
	if co != 0 {
		goto ah
	}
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = L + 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cq + gg<<4
ai:
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+153)) = uint8(gh)
	cr = base.B2i32(co == 0)
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr&1 == 0 {
		goto ak
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cs == gj {
		goto F
	}
	cu = cs
	bc = 0
al:
	if bc != 0 {
		goto am
	}
	cv = cu
an:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+12)))
	if 19 < uint32(cw) {
		goto n
	}
	if int32(1)<<(uint(cw)%32)&1029111 != 0 {
		goto ao
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cz = gG
ap:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cz | 16777216
E:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	gI = Fn2624(m, gH)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gI|cA&114688 != 0 {
		goto aq
	}
ar:
	if l1 != 0 {
		goto d
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+68)))
	if gJ&6656 != 512 {
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if gK == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+56)))
	if gL == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gM = Fn2617(m, l0, cB+24)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		goto as
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+56)))
	if gN == 0 {
		goto a
	}
	an = B + 24
	gO = m.G0
	bd = gO - 48
	m.G0 = bd
	gP = *(*int32)(unsafe.Add(a, uint32(an)+28))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if an == gS {
		goto at
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+92)))
	cC = base.B2i32(B+60 == an) & base.B2i32(gT != 0)
au:
	m.StepsLeft = b - 1
	h = Fn2619(m, bd+12, an, cC)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(gP|gR&4096 != 0) == 0 {
		goto G
	}
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if g1 == 0 {
		goto aw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cO != g4 {
		cP = cO
		bg = 0
		goto H
	}
	P = 0
e:
	m.G0 = bd + 48
	if P == 0 {
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g5 | 8388608
d:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+68))
	if uint32(bh) < uint32(cU) {
		goto ax
	}
	h3 = m.G0
	aB = h3 - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh
	m.StepsLeft = b - 1
	h4 = Fn10873(m, 8584077, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = h4
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	kV = m.G0
	ba = kV - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z
	m.StepsLeft = b - 1
	kW = Fn10873(m, 8584077, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = kW
	base.Wasm_trap_unreachable()
	for {
	}
az:
	kT = m.G0
	a9 = kT - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(a9))) = cl
	m.StepsLeft = b - 1
	kU = Fn10873(m, 8584077, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = kU
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	kR = m.G0
	a8 = kR - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(a8))) = ck
	m.StepsLeft = b - 1
	kS = Fn10873(m, 8584077, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = kS
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605001
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return A
ag:
	A = 0
	goto b
ah:
	v = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if v != 0 {
		goto aC
	}
	ad = 0
aD:
	ae = v + ad<<2
	cp = ae + ad<<4
	if v == 0 {
		af = ae
		ag = cn
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1 < uint32(gc) {
		goto aE
	}
	N = ad<<2 + v + 16
	O = v + 4
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cp) <= uint32(N) {
		af = N
		ag = O
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(gd) < 2 {
		N = N + 16
		O = O + 4
		goto aF
	}
	af = N
	ag = O
o:
	*(*int64)(unsafe.Add(a, uint32(c)+137)) = 0
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(ge)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+145)) = 0
	goto ai
aC:
	ad = int32(1) << (uint(32-gb) % 32)
	goto aD
aE:
	af = ae
	ag = v
	goto o
F:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cy&65536 == 0 {
		goto E
	}
	cz = cy
	goto ap
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+120))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ct == gk {
		goto F
	}
	cu = 0
	bc = ct
	goto al
ak:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if gi != 0 {
		goto aG
	}
	goto a
am:
	cv = bc
	goto an
ao:
	g = c + 120
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if cx == 1 {
		goto aH
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gm == 0 {
		goto p
	}
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	gp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = gn + 16
	ai = gp + 4
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if uint32(gq) <= uint32(ah) {
		goto I
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(gr) < 2 {
		ah = ah + 16
		ai = ai + 4
		goto aI
	}
I:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+33)))
	if gs != 0 {
		goto f
	}
	aj = cx
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj&1 != 0 {
		goto aJ
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gv == 0 {
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(g)))
	gx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gw == gx {
		goto f
	}
aK:
	m.StepsLeft = b - 1
	gy = Fn2621(m, g)
	a = m.M
	b = m.StepsLeft
	if gy != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if ak == 1 {
		goto aL
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gA == 0 {
		goto p
	}
	gB = *(*int32)(unsafe.Add(a, uint32(g)))
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = gB + 16
	am = gC + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if uint32(gD) <= uint32(al) {
		aj = ak
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gE) <= 1 {
		al = al + 16
		am = am + 4
		goto aM
	}
	aj = ak
	goto q
aN:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	cr = gF
	goto aj
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gl + 16
	goto I
f:
	goto aN
aJ:
	gt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if gt != gu {
		goto aK
	}
	goto f
aL:
	gz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gz + 16
	aj = ak
	goto q
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cA | 8388608
	goto ar
as:
	A = 0
	goto b
at:
	cC = 1
	goto au
J:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
K:
	P = 1
	goto e
L:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604926
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if cD == 0 {
		goto aO
	}
	cE = 0
	cF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cF == gV {
		P = cE
		goto e
	}
	be = cE
	cH = cF
aP:
	if be != 0 {
		goto aQ
	}
	cI = cH
aR:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+12)))
	if 19 < uint32(cJ) {
		goto L
	}
	if int32(1)<<(uint(cJ)%32)&937487 != 0 {
		goto M
	}
	if cD != 0 {
		goto aS
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if gY == 0 {
		goto aT
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = 0
	bf = gZ
aU:
	if bf != 0 {
		goto aV
	}
	cL = cK
aW:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+13)))
	if g0 == 0 {
		goto M
	}
	goto K
aX:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	gW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cG != gW {
		be = cG
		cH = 0
		goto aP
	}
	P = 0
	goto e
aO:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if gU != 0 {
		goto aX
	}
	goto J
aQ:
	cI = be
	goto aR
M:
	m.StepsLeft = b - 1
	Fn2620(m, h)
	a = m.M
	b = m.StepsLeft
	goto G
aT:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	gX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cK = gX
	bf = 0
	goto aU
aV:
	cL = bf
	goto aW
H:
	if bg != 0 {
		goto aY
	}
	cQ = cP
aZ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+12)))
	if 19 < uint32(cR) {
		goto L
	}
	if int32(1)<<(uint(cR)%32)&937487 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn2620(m, h)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if g2 == 0 {
		goto J
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cN == g3 {
		P = cM
		goto e
	}
	cP = cM
	bg = cN
	goto H
aY:
	cQ = bg
	goto aZ
N:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+92)))
	if h6 == 0 {
		goto a
	}
	cm = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = cm
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = by
	dI = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dI
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = by
	dJ = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dJ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cm
	dK = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(t)+88))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	C = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	aE = 0
	h7 = base.B2i32(bz|C&4096 != aE)
	dM = 32772
	if h7|base.B2i32(C&dM == dM) == aE {
		goto a0
	}
	dN = 1
a1:
	bA = t + 60
	dO = *(*int32)(unsafe.Add(a, uint32(t)+104))
	h8 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if h8 != 0 {
		goto a2
	}
	aI = t
a3:
	d = c + 4
	iA = *(*int32)(unsafe.Add(a, uint32(aI)+96))
	if bA != iA {
		goto a4
	}
	bS = 1
a5:
	aa = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+392)))
	if eo != 0 {
		goto a6
	}
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = f3
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	iG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(iG)
	er = aa + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = er
	iH = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = er + iH<<4
a7:
	*(*uint8)(unsafe.Add(a, uint32(d)+33)) = uint8(bS)
	if bS != 0 {
		goto g
	}
	aN = base.B2i32(eo == 0)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN&1 != 0 {
		goto a8
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if iK == 0 {
		goto a9
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iL == iM {
		goto g
	}
ba:
	m.StepsLeft = b - 1
	iN = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if iN != 0 {
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aO == 1 {
		goto bb
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if iP == 0 {
		goto bc
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(d)))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = iQ + 16
	aQ = iR + 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if uint32(iS) <= uint32(aP) {
		aN = aO
		goto r
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(iT) <= 1 {
		aP = aP + 16
		aQ = aQ + 4
		goto bd
	}
	aN = aO
	goto r
h:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if cZ != dH {
		goto be
	}
bf:
	if aC != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aD
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = h5
	goto N
ax:
	g6 = *(*int32)(unsafe.Add(a, uint32(cT)+64))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if g7&32 != 0 {
		goto bh
	}
	ao = cS
bi:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if hc&8 == 0 {
		t = ao
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ao)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 25769803776
	cZ = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cY
	c0 = bi + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(cX)+28))
	hd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	he = base.B2i32(c1|c2&4096 != 0)
	e = c + 80
	hf = 1
	Q = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+392)))
	if hg != 0 {
		goto bj
	}
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = f1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(hl)
	c5 = Q + 8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c5
	hm = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c5 + hm<<4
bk:
	*(*uint8)(unsafe.Add(a, uint32(e)+33)) = uint8(hf)
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if c6 == 0 {
		goto bm
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c7 == ho {
		goto O
	}
	bj = 0
	c9 = c7
bn:
	if bj != 0 {
		goto bo
	}
	da = c9
bp:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+12)))
	if 19 < uint32(db) {
		goto n
	}
	if int32(1)<<(uint(db)%32)&1029111 != 0 {
		goto bq
	}
	if c6 == 0 {
		goto br
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if he == 0 {
		goto bs
	}
	bw = dd
	bx = 1073741824
P:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if dE == hF {
		goto bt
	}
	dF = dE
bu:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(hI+dF<<2))) = bw | bx
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hJ + 1
bq:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if dG == 1 {
		goto bv
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hL == 0 {
		goto s
	}
	hM = *(*int32)(unsafe.Add(a, uint32(e)))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = hM + 16
	aw = hN + 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if uint32(hO) <= uint32(av) {
		goto Q
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(hP) < 2 {
		av = av + 16
		aw = aw + 4
		goto bw
	}
Q:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	if hQ != 0 {
		goto i
	}
	ax = dG
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax&1 != 0 {
		goto bx
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hT == 0 {
		goto s
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	hV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hU == hV {
		goto i
	}
by:
	m.StepsLeft = b - 1
	hW = Fn2621(m, e)
	a = m.M
	b = m.StepsLeft
	if hW != 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ay == 1 {
		goto bz
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hY == 0 {
		goto s
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(e)))
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = hZ + 16
	aA = h0 + 4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if uint32(h1) <= uint32(az) {
		ax = ay
		goto t
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(h2) <= 1 {
		az = az + 16
		aA = aA + 4
		goto bA
	}
	ax = ay
	goto t
bh:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	cV = 1
	g9 = g8 | cV
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(g9)
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(cW)+536))
	*(*int32)(unsafe.Add(a, uint32(cW)+536)) = ha + cV
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = hb
	goto bi
bj:
	w = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if w != 0 {
		goto bB
	}
	ap = 0
bC:
	aq = w + ap<<2
	c3 = aq + ap<<4
	c4 = 0
	if w == c4 {
		ar = c4
		as = aq
		goto u
	}
	hi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1 < uint32(hi) {
		goto bD
	}
	R = ap<<2 + w + 16
	S = w + 4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c3) <= uint32(R) {
		ar = S
		as = R
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(hj) < 2 {
		R = R + 16
		S = S + 4
		goto bE
	}
	ar = S
	as = R
u:
	*(*int64)(unsafe.Add(a, uint32(e)+17)) = 0
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+25)) = 0
	goto bk
bB:
	ap = int32(1) << (uint(32-hh) % 32)
	goto bC
bD:
	ar = w
	as = aq
	goto u
bF:
	aC = 1
	aD = 0
	goto h
bG:
	bw = df
	bx = 1073741824
	goto P
O:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bl == 0 {
		goto bH
	}
	bm = bl << 2
	at = bm + 8
	hs = *(*int32)(unsafe.Add(a, uint32(bi)+40))
	if uint32(hs) < uint32(at) {
		goto bI
	}
	au = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if au == 0 {
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bo = (0-bn)&7 + bn
	bp = bo + at
	hu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if base.B2i32(uint32(hu) < uint32(bp))|base.B2i32(uint32(bp) < uint32(bn)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bp
	if bo != 0 {
		T = bo
		goto S
	}
R:
	m.StepsLeft = b - 1
	hv = Fn2611(m, c0, at)
	a = m.M
	b = m.StepsLeft
	bq = hv
bJ:
	if bq != 0 {
		T = bq
		goto S
	}
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+73)) = uint8(dk)
	aC = dk
	aD = 0
	goto h
bK:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	hp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c8 == hp {
		goto O
	}
	bj = c8
	c9 = 0
	goto bn
bm:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hn != 0 {
		goto bK
	}
	goto a
bo:
	da = bj
	goto bp
T:
	if bk != 0 {
		goto bL
	}
	di = dh
bM:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(di)+13)))
	bw = dg
	bx = hr << 30
	goto P
bN:
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if c1|c2&4096 != 0 {
		goto bG
	}
	bk = de
	dg = df
	dh = 0
	goto T
br:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hq != 0 {
		goto bN
	}
	goto a
bs:
	bk = 0
	dg = dd
	dh = dc
	goto T
bL:
	di = bk
	goto bM
bH:
	dj = 0
	aC = dj
	aD = dj
	goto h
S:
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
	br = T + 8
	if bm != 0 {
		goto bO
	}
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dl == 0 {
		goto U
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dm = dl << 2
	bt = dm - 4
	dn = 28
	if bt&dn == dn {
		goto bQ
	}
	bu = bs
	bv = br
	do = 0 - (int32(uint32(bt)>>2)+1)&7
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = hw
	dp = 4
	dq = bv + dp
	dr = bu + dp
	ds = do + 1
	if ds != 0 {
		bu = dr
		bv = dq
		do = ds
		goto bR
	}
	dt = dr
	du = dq
bS:
	if uint32(bt) < 28 {
		goto U
	}
	k = dt
	l = du
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l))) = hx
	dv = 4
	hy = *(*int32)(unsafe.Add(a, uint32(k+dv)))
	*(*int32)(unsafe.Add(a, uint32(l+dv))) = hy
	dw = 8
	hz = *(*int32)(unsafe.Add(a, uint32(k+dw)))
	*(*int32)(unsafe.Add(a, uint32(l+dw))) = hz
	dx = 12
	hA = *(*int32)(unsafe.Add(a, uint32(k+dx)))
	*(*int32)(unsafe.Add(a, uint32(l+dx))) = hA
	dy = 16
	hB = *(*int32)(unsafe.Add(a, uint32(k+dy)))
	*(*int32)(unsafe.Add(a, uint32(l+dy))) = hB
	dz = 20
	hC = *(*int32)(unsafe.Add(a, uint32(k+dz)))
	*(*int32)(unsafe.Add(a, uint32(l+dz))) = hC
	dA = 24
	hD = *(*int32)(unsafe.Add(a, uint32(k+dA)))
	*(*int32)(unsafe.Add(a, uint32(l+dA))) = hD
	dB = 28
	hE = *(*int32)(unsafe.Add(a, uint32(k+dB)))
	*(*int32)(unsafe.Add(a, uint32(l+dB))) = hE
	dC = 32
	dD = k + dC
	if dD != bs+dm {
		k = dD
		l = l + dC
		goto bT
	}
U:
	*(*int32)(unsafe.Add(a, uint32(T))) = bl
	aC = 0
	aD = T
	goto h
bI:
	m.StepsLeft = b - 1
	ht = Fn2612(m, c0, at)
	a = m.M
	b = m.StepsLeft
	bq = ht
	goto bJ
bO:
	base.MemoryFill(m, br, int32(0), bm)
	goto bP
bQ:
	dt = bs
	du = br
	goto bS
bt:
	m.StepsLeft = b - 1
	hG = Fn2730(m, c+120, 1)
	a = m.M
	b = m.StepsLeft
	if hG == 0 {
		goto bF
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	dF = hH
	goto bu
s:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	hK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hK + 16
	goto Q
i:
	goto bl
bx:
	hR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if hR != hS {
		goto by
	}
	goto i
bz:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hX + 16
	ax = ay
	goto t
be:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	A = 0
	goto b
a0:
	dN = int32(uint32(C&16384)>>14) & base.B2i32(C&6 != 0)
	goto a1
c:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dK != fJ {
		goto bU
	}
bV:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if dJ != fK {
		goto bW
	}
bX:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if dI != fL {
		goto bY
	}
bZ:
	fM = 0
	if I != 0 {
		A = fM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = J
	if l1 != 0 {
		goto v
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if kq&6656 != 512 {
		goto v
	}
	kr = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if kr == 0 {
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+56)))
	if ks == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2678(m, c+120, l0, fN+24)
	a = m.M
	b = m.StepsLeft
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if kt == 0 {
		A = fM
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ku
v:
	z = bh*20 + g6
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cj&4194560 != 0 {
		goto w
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	if kv&64 != 0 {
		goto w
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if kw&24 != 0 {
		goto w
	}
	fO = cj | 134217728
b0:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fO
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if a7 != 0 {
		goto b1
	}
b2:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(kA)
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if kB != 0 {
		goto b3
	}
b4:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	if fT&2 != 0 {
		goto b5
	}
	fU = fT
b6:
	kI = fU | 256
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(kI)
	fV = 1
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	if kK != 0 {
		A = fV
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+100))
	if uint32(fX) <= uint32(cl) {
		goto az
	}
	kL = *(*int32)(unsafe.Add(a, uint32(fW)+96))
	K = kL + cl*36
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if kM&32 != 0 {
		goto b7
	}
b8:
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+72)))
	*(*uint16)(unsafe.Add(a, uint32(K)+32)) = uint16(kN)
	kO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = kO
	kX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = kZ
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	kQ = kP | 256
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(kQ)
	A = fV
	goto b
a2:
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+88)))
	dP = 0
	dQ = dP
	dR = dO
	aF = dP
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dR)))
	x = *(*int32)(unsafe.Add(a, uint32(ia+aF<<2)))
	if x != 0 {
		goto ca
	}
	eg = 0
	bR = dQ
cb:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if iu == bR {
		goto cc
	}
	ei = bR
cd:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ix+ei<<2))) = eg
	iy = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ej = 1
	ek = iy + ej
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ek
	el = aF + ej
	em = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	en = *(*int32)(unsafe.Add(a, uint32(em)+104))
	iz = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if uint32(el) < uint32(iz) {
		dQ = ek
		dR = en
		aF = el
		goto b9
	}
	aI = em
	goto a3
ca:
	i = c + 4
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(E)+392)))
	if ib != 0 {
		goto ce
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d9 != 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = f2
	*(*int64)(unsafe.Add(a, uint32(i))) = f2
	ii = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(ii)
V:
	if dN != 0 {
		goto ch
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ij == 1 {
		goto ci
	}
	bO = 0
	il = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if il == bO {
		F = bO
		goto j
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+16))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	if uint32(in) < 2 {
		F = bO
		goto j
	}
cj:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ed != 0 {
		goto ck
	}
	ee = io
cl:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+13)))
	F = ip << 30
j:
	if h9&32 == 0 {
		bQ = F
		goto W
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(iq)+104))
	aH = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	bP = aH<<2 - 4
	Z = aH - 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) <= uint32(aF) {
		bQ = F
		goto W
	}
	if uint32(aH) <= uint32(Z) {
		goto ay
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ef)))
	is = *(*int32)(unsafe.Add(a, uint32(ir+bP)))
	if is != x {
		bP = bP - 4
		Z = Z - 1
		goto cm
	}
	bQ = 0
W:
	it = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eg = x | bQ
	bR = it
	goto cb
ce:
	ic = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ic == 0 {
		V = D
		W = D
		X = D
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dT = 32 - dS
	if U != 0 {
		goto cn
	}
	dU = 0
co:
	bB = U + dU<<2
	dV = -2
	dW = x * -1640531527
	if uint32(dW) <= 1 {
		goto cp
	}
	aG = dW & dV
cq:
	bC = int32(uint32(aG) >> (uint(dS) % 32))
	bD = bB + bC<<4
	bE = U + bC<<2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF == 0 {
		V = bD
		W = bE
		X = D
		goto k
	}
	if aG == bF&-2 {
		goto cr
	}
cs:
	dX = -1
	dY = int32(int64(dX<<(uint(dT)%32)) ^ int64(dX))
	bG = dY & (bC + 1)
	dZ = bB + bG<<4
	bH = U + bG<<2
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if d0 == 0 {
		V = dZ
		W = bH
		X = D
		goto k
	}
	d1 = bG
	bI = dZ
	bJ = 2
	bK = d0
	d2 = bH
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == bK&-2 {
		goto cu
	}
cv:
	bL = (d1 + bJ) & dY
	d3 = bB + bL<<4
	bM = U + bL<<2
	d4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if d4 != 0 {
		d1 = bL
		bI = d3
		bJ = bJ + 1
		bK = d4
		d2 = bM
		goto ct
	}
	V = d3
	W = bM
	X = D
k:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(d8)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	goto V
cn:
	dU = int32(1) << (uint(dT) % 32)
	goto co
cp:
	aG = dV
	goto cq
X:
	if 1 < uint32(d5) {
		goto cw
	}
	d7 = 0
cx:
	V = bN
	W = d6
	X = d7
	goto k
cr:
	id = *(*int32)(unsafe.Add(a, uint32(bD)))
	if x == id {
		bN = bD
		d5 = bF
		d6 = bE
		goto X
	}
	goto cs
cu:
	ie = *(*int32)(unsafe.Add(a, uint32(bI)))
	if x == ie {
		bN = bI
		d5 = bK
		d6 = d2
		goto X
	}
	goto cv
cw:
	d7 = bN
	goto cx
cf:
	Y = E + 8
	ea = d9 << 4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ig == x {
		goto cz
	}
	eb = 16
	ec = ea - eb
	if ec != 0 {
		Y = Y + eb
		ea = ec
		goto cy
	}
	goto cg
cz:
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(ih)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto V
ch:
	F = 1073741824
	goto j
ci:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ik != 0 {
		goto cj
	}
	F = 0
	goto j
ck:
	ee = ed
	goto cl
cc:
	eh = 1
	m.StepsLeft = b - 1
	iv = Fn2730(m, c+120, eh)
	a = m.M
	b = m.StepsLeft
	if iv != 0 {
		iw = *(*int32)(unsafe.Add(a, uint32(c)+128))
		ei = iw
		goto cd
	}
	I = eh
	J = 0
	goto c
a4:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+92)))
	bS = base.B2i32(aI == t) & base.B2i32(iB != 0)
	goto a5
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if es == 0 {
		goto cA
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aS != iX {
		goto cB
	}
cC:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ev = iY + iZ
	if 65536 <= uint32(ev) {
		goto cD
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bT = i0 + ev
	if bT == 0 {
		goto cE
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ey = bU + 8
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = bT << 2
	aT = bV + 16
	i2 = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	if uint32(i2) < uint32(aT) {
		goto cF
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if aU == 0 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	bX = (0-bW)&7 + bW
	bY = bX + aT
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(i4) < uint32(bY))|base.B2i32(uint32(bY) < uint32(bW)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bY
	if bX != 0 {
		u = bX
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	i5 = Fn2611(m, ey, aT)
	a = m.M
	b = m.StepsLeft
	bZ = i5
cG:
	if bZ != 0 {
		u = bZ
		goto Z
	}
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(i1)+73)) = uint8(ez)
	I = ez
	J = 0
	goto c
a6:
	y = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if y != 0 {
		goto cH
	}
	aJ = 0
cI:
	aK = y + aJ<<2
	ep = aK + aJ<<4
	eq = 0
	if y == eq {
		aL = eq
		aM = aK
		goto y
	}
	iD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(iD) {
		goto cJ
	}
	ab = aJ<<2 + y + 16
	ac = y + 4
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ep) <= uint32(ab) {
		aL = ac
		aM = ab
		goto y
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(iE) < 2 {
		ab = ab + 16
		ac = ac + 4
		goto cK
	}
	aL = ac
	aM = ab
y:
	*(*int64)(unsafe.Add(a, uint32(d)+17)) = 0
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(iF)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+25)) = 0
	goto a7
cH:
	aJ = int32(1) << (uint(32-iC) % 32)
	goto cI
cJ:
	aL = y
	aM = aK
	goto y
g:
	goto x
bc:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	goto cL
a8:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if iI != iJ {
		goto ba
	}
	goto g
bb:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = iO + 16
	aN = aO
	goto r
cM:
	I = 1
	J = 0
	goto c
aa:
	if cg != 0 {
		goto cN
	}
	fz = fy
cO:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+12)))
	switch jz {
	case 0, 1, 2:
		goto cP
	case 3, 10, 11, 14:
		goto cQ
	case 4, 5, 6, 7, 8, 12, 13, 15, 16:
		goto z
	case 9, 17, 18, 19:
		goto aB
	default:
		goto n
	}
cB:
	jx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bz|C&4096 != aE {
		goto cR
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+13)))
	fx = jy << 30
cS:
	cg = 0
	fy = aS
	ch = fx | jx
	goto aa
cA:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if iU == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	iV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == iV {
		goto cC
	}
	et = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bz|C&4096 != aE {
		goto cT
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+13)))
	eu = iW<<30 | et
cU:
	cg = aR
	fy = 0
	ch = eu
	goto aa
cT:
	eu = et | 1073741824
	goto cU
cD:
	ew = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 292, ew, 1)
	a = m.M
	b = m.StepsLeft
	I = 1
	J = ew
	goto c
cE:
	ex = 0
	I = ex
	J = ex
	goto c
Z:
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = f4
	*(*int64)(unsafe.Add(a, uint32(u))) = f4
	G = u + 16
	if bV != 0 {
		goto cV
	}
cW:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if eA == 0 {
		H = G
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eB = eA << 2
	b1 = eB - 4
	eC = 28
	if b1&eC != eC {
		goto cX
	}
	eI = b0
	b4 = G
cY:
	if uint32(b1) < 28 {
		H = b4
		goto ab
	}
	n = eI
	o = b4
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	eJ = 4
	i8 = *(*int32)(unsafe.Add(a, uint32(n+eJ)))
	*(*int32)(unsafe.Add(a, uint32(o+eJ))) = i8
	eK = 8
	i9 = *(*int32)(unsafe.Add(a, uint32(n+eK)))
	*(*int32)(unsafe.Add(a, uint32(o+eK))) = i9
	eL = 12
	ja = *(*int32)(unsafe.Add(a, uint32(n+eL)))
	*(*int32)(unsafe.Add(a, uint32(o+eL))) = ja
	eM = 16
	jb = *(*int32)(unsafe.Add(a, uint32(n+eM)))
	*(*int32)(unsafe.Add(a, uint32(o+eM))) = jb
	eN = 20
	jc = *(*int32)(unsafe.Add(a, uint32(n+eN)))
	*(*int32)(unsafe.Add(a, uint32(o+eN))) = jc
	eO = 24
	jd = *(*int32)(unsafe.Add(a, uint32(n+eO)))
	*(*int32)(unsafe.Add(a, uint32(o+eO))) = jd
	eP = 28
	je = *(*int32)(unsafe.Add(a, uint32(n+eP)))
	*(*int32)(unsafe.Add(a, uint32(o+eP))) = je
	eQ = 32
	eR = o + eQ
	eS = n + eQ
	if eS != b0+eB {
		n = eS
		o = eR
		goto cZ
	}
	H = eR
ab:
	eT = int32(uint32(H-G) >> 2)
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if eU != 0 {
		goto c0
	}
	cb = H
	fd = eT
c1:
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(fd)
	fe = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if fe == 0 {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ff = fe << 2
	cd = ff - 4
	fg = 28
	if cd&fg == fg {
		goto c2
	}
	ce = cc
	cf = cb
	fh = 0 - (int32(uint32(cd)>>2)+1)&7
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = jo
	fi = 4
	fj = cf + fi
	fk = ce + fi
	fl = fh + 1
	if fl != 0 {
		ce = fk
		cf = fj
		fh = fl
		goto c3
	}
	fm = fk
	fn = fj
c4:
	if uint32(cd) < 28 {
		goto ac
	}
	r = fm
	s = fn
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = jp
	fo = 4
	jq = *(*int32)(unsafe.Add(a, uint32(r+fo)))
	*(*int32)(unsafe.Add(a, uint32(s+fo))) = jq
	fp = 8
	jr = *(*int32)(unsafe.Add(a, uint32(r+fp)))
	*(*int32)(unsafe.Add(a, uint32(s+fp))) = jr
	fq = 12
	js = *(*int32)(unsafe.Add(a, uint32(r+fq)))
	*(*int32)(unsafe.Add(a, uint32(s+fq))) = js
	fr = 16
	jt = *(*int32)(unsafe.Add(a, uint32(r+fr)))
	*(*int32)(unsafe.Add(a, uint32(s+fr))) = jt
	fs = 20
	ju = *(*int32)(unsafe.Add(a, uint32(r+fs)))
	*(*int32)(unsafe.Add(a, uint32(s+fs))) = ju
	ft = 24
	jv = *(*int32)(unsafe.Add(a, uint32(r+ft)))
	*(*int32)(unsafe.Add(a, uint32(s+ft))) = jv
	fu = 28
	jw = *(*int32)(unsafe.Add(a, uint32(r+fu)))
	*(*int32)(unsafe.Add(a, uint32(s+fu))) = jw
	fv = 32
	fw = r + fv
	if fw != cc+ff {
		r = fw
		s = s + fv
		goto c5
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	I = 0
	J = u
	goto c
cF:
	m.StepsLeft = b - 1
	i3 = Fn2612(m, ey, aT)
	a = m.M
	b = m.StepsLeft
	bZ = i3
	goto cG
cV:
	base.MemoryFill(m, G, int32(0), bV)
	goto cW
cX:
	b2 = b0
	b3 = G
	eD = 0 - (int32(uint32(b1)>>2)+1)&7
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = i6
	eE = 4
	eF = b3 + eE
	eG = b2 + eE
	eH = eD + 1
	if eH != 0 {
		b2 = eG
		b3 = eF
		eD = eH
		goto c6
	}
	eI = eG
	b4 = eF
	goto cY
c0:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eV = eU << 2
	b6 = eV - 4
	eW = 28
	if b6&eW == eW {
		goto c7
	}
	b7 = b5
	b8 = H
	eX = 0 - (int32(uint32(b6)>>2)+1)&7
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = jf
	eY = 4
	eZ = b8 + eY
	e0 = b7 + eY
	e1 = eX + 1
	if e1 != 0 {
		b7 = e0
		b8 = eZ
		eX = e1
		goto c8
	}
	e2 = e0
	b9 = eZ
c9:
	if 28 <= uint32(b6) {
		goto da
	}
	ca = b9
db:
	cb = ca
	fd = int32(uint32(ca-G) >> 2)
	goto c1
c7:
	e2 = b5
	b9 = H
	goto c9
da:
	p = e2
	q = b9
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = jg
	e3 = 4
	jh = *(*int32)(unsafe.Add(a, uint32(p+e3)))
	*(*int32)(unsafe.Add(a, uint32(q+e3))) = jh
	e4 = 8
	ji = *(*int32)(unsafe.Add(a, uint32(p+e4)))
	*(*int32)(unsafe.Add(a, uint32(q+e4))) = ji
	e5 = 12
	jj = *(*int32)(unsafe.Add(a, uint32(p+e5)))
	*(*int32)(unsafe.Add(a, uint32(q+e5))) = jj
	e6 = 16
	jk = *(*int32)(unsafe.Add(a, uint32(p+e6)))
	*(*int32)(unsafe.Add(a, uint32(q+e6))) = jk
	e7 = 20
	jl = *(*int32)(unsafe.Add(a, uint32(p+e7)))
	*(*int32)(unsafe.Add(a, uint32(q+e7))) = jl
	e8 = 24
	jm = *(*int32)(unsafe.Add(a, uint32(p+e8)))
	*(*int32)(unsafe.Add(a, uint32(q+e8))) = jm
	e9 = 28
	jn = *(*int32)(unsafe.Add(a, uint32(p+e9)))
	*(*int32)(unsafe.Add(a, uint32(q+e9))) = jn
	fa = 32
	fb = q + fa
	fc = p + fa
	if fc != b5+eV {
		p = fc
		q = fb
		goto dc
	}
	ca = fb
	goto db
c2:
	fm = cc
	fn = cb
	goto c4
cR:
	fx = 1073741824
	goto cS
ad:
	goto cM
z:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if fI == 1 {
		goto dd
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if j8 == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ka = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = j9 + 16
	a2 = ka + 4
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if uint32(kb) <= uint32(a1) {
		goto ae
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(kc) < 2 {
		a1 = a1 + 16
		a2 = a2 + 4
		goto de
	}
ae:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if kd != 0 {
		goto l
	}
	a3 = fI
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3&1 != 0 {
		goto df
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if kg == 0 {
		goto A
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kh == ki {
		goto l
	}
dg:
	m.StepsLeft = b - 1
	kj = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if kj != 0 {
		goto l
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if a4 == 1 {
		goto dh
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if kl == 0 {
		goto A
	}
	km = *(*int32)(unsafe.Add(a, uint32(d)))
	kn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = km + 16
	a6 = kn + 4
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if uint32(ko) <= uint32(a5) {
		a3 = a4
		goto B
	}
	kp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(kp) <= 1 {
		a5 = a5 + 16
		a6 = a6 + 4
		goto di
	}
	a3 = a4
	goto B
cQ:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if fG == j2 {
		goto dj
	}
	fH = fG
dk:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(j5+fH<<2))) = ch
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j6 + 1
	goto z
cP:
	if es != 0 {
		goto dl
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if jB == 0 {
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	fA = 0
	ci = jC
dm:
	if ci != 0 {
		goto dn
	}
	fB = fA
do:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+12)))
	if jD != 1 {
		goto z
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if fC == jE {
		goto dp
	}
	fD = fC
dq:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(jH+fD<<2))) = ch
	jI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jI + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if fF == fE {
		goto dr
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if jK == 0 {
		goto C
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)))
	jM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = jL + 16
	aW = jM + 4
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if uint32(jN) <= uint32(aV) {
		goto af
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(jO) < 2 {
		aV = aV + 16
		aW = aW + 4
		goto ds
	}
af:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if jP != 0 {
		goto m
	}
	aX = fF
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX&1 != 0 {
		goto dt
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if jS == 0 {
		goto C
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)))
	jU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jT == jU {
		goto m
	}
du:
	m.StepsLeft = b - 1
	jV = Fn2621(m, d)
	a = m.M
	b = m.StepsLeft
	if jV != 0 {
		goto m
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aY == 1 {
		goto dv
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if jX == 0 {
		goto C
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)))
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = jY + 16
	a0 = jZ + 4
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if uint32(j0) <= uint32(aZ) {
		aX = aY
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(j1) <= 1 {
		aZ = aZ + 16
		a0 = a0 + 4
		goto dw
	}
	aX = aY
	goto D
cN:
	fz = cg
	goto cO
dl:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fA = jA
	ci = 0
	goto dm
dn:
	fB = ci
	goto do
dp:
	m.StepsLeft = b - 1
	jF = Fn2730(m, c+80, 1)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		goto ad
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fD = jG
	goto dq
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jJ + 16
	goto af
m:
	goto x
dt:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if jQ != jR {
		goto du
	}
	goto m
dv:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jW + 16
	aX = aY
	goto D
dj:
	m.StepsLeft = b - 1
	j3 = Fn2730(m, c+40, 1)
	a = m.M
	b = m.StepsLeft
	if j3 == 0 {
		goto ad
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fH = j4
	goto dk
A:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j7 + 16
	goto ae
l:
	goto x
df:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ke != kf {
		goto dg
	}
	goto l
dh:
	kk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kk + 16
	a3 = a4
	goto B
bU:
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1062(m, fK)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1062(m, fL)
	a = m.M
	b = m.StepsLeft
	goto bZ
w:
	fO = cj & -134217729
	goto b0
b1:
	if a7&-268435456 == 268435456 {
		goto dx
	}
	fS = a7
dy:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fS
	goto b2
dx:
	ck = a7 & 268435455
	fP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+276))
	if uint32(fQ) <= uint32(ck) {
		goto aA
	}
	kx = *(*int32)(unsafe.Add(a, uint32(fP)+272))
	fR = *(*int32)(unsafe.Add(a, uint32(kx+ck<<2)))
	ky = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = ky | 6
	kz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	fS = kz
	goto dy
b3:
	kC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kC | 1610612736
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	kE = kD | 8
	*(*uint16)(unsafe.Add(a, uint32(z)+18)) = uint16(kE)
	goto b4
b5:
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	kG = kF | 1
	*(*uint16)(unsafe.Add(a, uint32(z)+18)) = uint16(kG)
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	fU = kH
	goto b6
b7:
	fY = *(*int32)(unsafe.Add(a, uint32(f)+76))
	fZ = base.I32_rotr(fY&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = fZ<<5&1073741824 | fZ<<7 | int32(uint32(fY)>>2)
	goto b8
}
func Fn3036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, gB, c, aA, aB, cX, gC, aC, gD, gE, aD, gF, s, gG, gH, aE int32
	var cY, gI, gJ, aF, aG, gK, gL, cZ, aH, gM, gN, i, gO, gP, gQ, gR int32
	var gS, gT, c0, c1, gU, t, c2, j, G, aI, u, gV, gW, H, aJ, c3 int32
	var aK, aL, c4, c5, c6, c7, gX, c8, c9, da, db, aM, aN, aO, dc, gY int32
	var dd, de, df, X, dg, gZ, dh, di, dj, dk, dl, aP, dm, g0, dn, g1 int32
	var do, g2, g3, Y, g4, v, aQ, aR, dp, dq, aS, p, w, aT, g5, aU int32
	var I, e, aV, g6, dr, g7, g8, g9, ha, aW, hb, aX, hc, ds, dt, hd int32
	var aY, he, hf, hg, Z, hh, du, dv, hi, aa, hj, dw, aZ, a0, ab, ac int32
	var dx, a1, a2, dy, hk, dz, a3, a4, hl, hm, ad, f, k, a5, ae, af int32
	var a6, hn, ho, hp, a7, dA, hq, hr, hs, a8, ag, ht, dB, hu, hv, a9 int32
	var J, ba, hw, bb, bc, bd, hx, hy, hz, be, dC, hA, hB, bf, dD, hC int32
	var hD, dE, dF, dG, hE, bg, hF, hG, hH, hI, bh, bi, bj, hJ, hK, hL int32
	var bk, dH, hM, hN, bl, dI, hO, hP, hQ, dJ, hR, ah, hS, hT, hU, hV int32
	var ai, dK, aj, bm, hW, hX, hY, bn, dL, hZ, h0, h1, bo, bp, h2, h3 int32
	var h4, K, h5, bq, br, h6, ak, bs, dM, bt, h7, h8, h9, ia, ib, bu int32
	var bv, bw, ic, id, ie, bx, dN, ig, ih, by, dO, ii, bz, bA, bB, dP int32
	var ij, dQ, dR, ik, il, bC, dS, im, dT, in, dU, dV, io, ip, iq, dW int32
	var dX, dY, L, bD, al, dZ, ir, x, bE, is, bF, bG, bH, it, iu, iv int32
	var bI, d0, iw, ix, bJ, d1, iy, iz, d2, d3, d4, iA, bK, bL, bM, bN int32
	var bO, iB, iC, iD, bP, d5, iE, iF, bQ, d6, iG, iH, iI, iJ, iK, iL int32
	var bR, bS, bT, bU, bV, d7, y, z, d8, iM, d9, ea, eb, iN, ec, ed int32
	var ee, iO, iP, iQ, iR, ef, bW, am, iS, bX, eg, iT, iU, eh, ei, ej int32
	var iV, an, ek, iW, bY, el, em, iX, iY, iZ, en, i0, eo, i1, ep, i2 int32
	var i3, i4, bZ, i5, b0, eq, i6, i7, i8, er, i9, ja, jb, b1, jc, b2 int32
	var es, b3, jd, je, jf, et, jg, eu, jh, b4, ji, b5, ev, jj, jk, jl int32
	var ew, jm, jn, jo, jp, b6, jq, b7, ex, jr, js, jt, ey, ju, jv, jw int32
	var b8, jx, jy, ao, ez, eA, jz, ap, q, eB, l, N, b9, A, jA, jB int32
	var O, ca, eC, cb, cc, eD, eE, eF, eG, jC, eH, eI, eJ, eK, cd, ce int32
	var cf, eL, jD, eM, eN, eO, aq, eP, jE, eQ, eR, eS, eT, eU, cg, eV int32
	var jF, eW, jG, eX, jH, jI, B, g, jJ, jK, P, r, C, jL, jM, Q int32
	var eY, eZ, ar, e0, ch, ci, e1, e2, e3, e4, jN, e5, e6, e7, e8, cj int32
	var ck, cl, e9, jO, fa, fb, fc, as, fd, jP, fe, ff, fg, fh, fi, cm int32
	var fj, jQ, fk, jR, fl, jS, jT, h, jU, cn, fm, jV, jW, jX, fn, jY int32
	var fo, jZ, fp, j0, j1, j2, co, j3, cp, fq, j4, j5, j6, fr, j7, j8 int32
	var j9, cq, ka, kb, cr, fs, kc, kd, ke, ft, kf, kg, kh, ki, cs, kj int32
	var kk, kl, km, ct, fu, kn, ko, kp, fv, kq, kr, ks, cu, kt, fw, n int32
	var R, cv, D, ku, kv, S, cw, fx, cx, cy, fy, fz, fA, fB, kw, fC int32
	var fD, fE, fF, cz, cA, cB, fG, kx, fH, fI, fJ, at, fK, ky, fL, fM int32
	var fN, fO, fP, cC, fQ, kz, fR, kA, fS, kB, kC, au, kD, av, fT, aw int32
	var cD, fU, kE, kF, kG, fV, kH, kI, kJ, cE, kK, E, kL, cF, fW, kM int32
	var kN, kO, fX, kP, fY, kQ, kR, kS, cG, kT, o, T, cH, F, kU, kV int32
	var U, cI, fZ, cJ, cK, f0, f1, f2, f3, kW, f4, f5, f6, f7, cL, cM int32
	var cN, f8, kX, f9, ga, gb, ax, gc, kY, gd, ge, gf, gg, gh, cO, gi int32
	var kZ, gj, k0, gk, k1, k2, cP, k3, ay, gl, k4, k5, k6, gm, k7, k8 int32
	var gn, k9, la, lb, gp, lc, cQ, ld, cR, gq, le, lf, lg, lh, gr, gs int32
	var li, lj, cS, lk, gt, gu, ll, lm, d, cT, cU, ln, az, lo int32
	var lp, lq, lr, ls, cV, lt, V, lu, W, gv, lv, lw, lx, ly, gw, lz int64
	var lA, gx, lB, gy, lC, lD, lE, lF, gz, lG, lH, lI, lJ, gA int64
	_ = gJ
	cW = 0
	gB = m.G0
	c = gB - 48
	m.G0 = c
	aA = l0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	cX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cX&4 == 0 {
		goto A
	}
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+68)))
	switch gC&7 - 1 {
	case 0:
		goto A
	default:
	case 2:
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616814
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ln = m.G0
	az = ln - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(az))) = cT
	m.StepsLeft = b - 1
	lo = Fn10873(m, 8584077, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = lo
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615901
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
e:
	d = 0
	goto a
b:
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lm = 1
	*(*uint8)(unsafe.Add(a, uint32(ll)+74)) = uint8(lm)
	goto e
C:
	if ao&2 != 0 {
		goto ak
	}
	if uint32(ao) < 4 {
		goto al
	}
	n = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	cv = 536871016
	D = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(D)+392)))
	if ku != 0 {
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fJ == 0 {
		goto f
	}
	at = D + 8
	fK = fJ << 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = *(*int32)(unsafe.Add(a, uint32(at)))
	if ky == cv {
		fP = at
		cC = 0
		goto D
	}
	fL = 16
	fM = fK - fL
	if fM != 0 {
		at = at + fL
		fK = fM
		goto an
	}
f:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	fS = 0
	if base.B2i32(kA == fS)|0 == fS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
E:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if kC != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn3088(m, c, R, l0, 536871016)
	a = m.M
	b = m.StepsLeft
	lF = *(*int64)(unsafe.Add(a, uint32(c)))
	gz = lF
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gz
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871016
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	kD = Fn3141(m, c+16)
	a = m.M
	b = m.StepsLeft
	if kD == au {
		d = au
		goto a
	}
	av = l0 + 12
	fT = int32(uint32(ao) >> 2)
	aw = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fT-1) <= uint32(aw) {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fU = cD + 1
	if fU < 0 {
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cD == kE {
		goto as
	}
	fV = fU
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fV
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kI = 228
	*(*uint8)(unsafe.Add(a, uint32(kH+cD))) = uint8(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cE = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cE
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cE) <= uint32(kK) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cE
F:
	E = 0
	m.StepsLeft = b - 1
	kL = Fn3000(m, l0, base.F64_convert_i32_u(aw))
	a = m.M
	b = m.StepsLeft
	if kL == E {
		d = E
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fW = cF + 1
	if fW < 0 {
		goto b
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cF == kM {
		goto au
	}
	fX = fW
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fX
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = kP + fY
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kR = 77
	*(*uint8)(unsafe.Add(a, uint32(kQ+cF))) = uint8(kR)
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cG = kS - fY
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cG
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(kT) < uint32(cG) {
		goto aw
	}
ax:
	o = c + 16
	T = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	cH = 536871021
	F = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+392)))
	if kU != 0 {
		goto ay
	}
	gb = *(*int32)(unsafe.Add(a, uint32(F)))
	if gb == 0 {
		goto g
	}
	ax = F + 8
	gc = gb << 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if kY == cH {
		gh = ax
		cO = 0
		goto G
	}
	gd = 16
	ge = gc - gd
	if ge != 0 {
		ax = ax + gd
		gc = ge
		goto az
	}
g:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	gk = 0
	if base.B2i32(k0 == gk)|0 == gk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
H:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k2 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn3088(m, c, T, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int64)(unsafe.Add(a, uint32(c)))
	gA = lJ
aC:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gA
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871021
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	k3 = Fn3141(m, c+16)
	a = m.M
	b = m.StepsLeft
	if k3 == cP {
		d = E
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gl = ay + 3
	if gl < 0 {
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(k4-ay) <= 2 {
		goto aD
	}
	gm = gl
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gm
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = k7 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gn = k8 + ay
	k9 = 0
	*(*uint8)(unsafe.Add(a, uint32(gn)+2)) = uint8(k9)
	la = 121
	*(*uint16)(unsafe.Add(a, uint32(gn))) = uint16(la)
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(ay+gp)+1)))
	cQ = lb + (lc ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cQ
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ld) < uint32(cQ) {
		goto aF
	}
aG:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gq = cR + 1
	if gq < 0 {
		goto b
	}
	le = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cR == le {
		goto aH
	}
	gr = gp
	gs = gq
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gs
	li = 226
	*(*uint8)(unsafe.Add(a, uint32(gr+cR))) = uint8(li)
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cS = lj - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cS
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(lk) < uint32(cS) {
		goto aJ
	}
aK:
	gt = 1
	gu = aw + gt
	if fT != gu {
		aw = gu
		goto ar
	}
	d = gt
	goto a
I:
	if l1 == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	el = bY + 3
	if el < 0 {
		goto b
	}
	em = l0 + 12
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(iX-bY) <= 2 {
		goto aL
	}
	en = el
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = en
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = i0 + eo
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = i1 + bY
	i2 = 4
	*(*uint8)(unsafe.Add(a, uint32(ep)+2)) = uint8(i2)
	i3 = 87
	*(*uint16)(unsafe.Add(a, uint32(ep))) = uint16(i3)
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bZ = i4 + eo
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bZ
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(i5) < uint32(bZ) {
		goto aN
	}
aO:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eq = b0 + 1
	if eq < 0 {
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b0 == i6 {
		goto aP
	}
	er = eq
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ja = 226
	*(*uint8)(unsafe.Add(a, uint32(i9+b0))) = uint8(ja)
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	b1 = jb - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b1
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(b1) <= uint32(jc) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b1
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	es = b2 + 1
	if es < 0 {
		goto b
	}
	b3 = l0 + 12
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b2 == jd {
		goto aR
	}
	et = es
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = et
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(jg+b2))) = uint8(eu)
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	b4 = jh + eu
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b4
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ji) < uint32(b4) {
		goto aT
	}
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ev = b5 + 1
	if ev < 0 {
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b5 == jj {
		goto aV
	}
	ew = ev
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ew
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = jm + 1
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jo = 66
	*(*uint8)(unsafe.Add(a, uint32(jn+b5))) = uint8(jo)
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	b6 = jp - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b6
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(jq) < uint32(b6) {
		goto aX
	}
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ex = b7 + 1
	if ex < 0 {
		goto b
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b7 == jr {
		goto aZ
	}
	ey = ex
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ey
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jv = 226
	*(*uint8)(unsafe.Add(a, uint32(ju+b7))) = uint8(jv)
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	b8 = jw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b8
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(jx) < uint32(b8) {
		goto a1
	}
a2:
	jy = *(*int32)(unsafe.Add(a, uint32(t)))
	ao = jy
	goto C
K:
	if 65535 <= uint32(w) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871018
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	ek = 16
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = base.I64_extend_i32_u(w<<(uint(ek)%32)) | 17179870982
	m.StepsLeft = b - 1
	iW = Fn3141(m, c+ek)
	a = m.M
	b = m.StepsLeft
	if iW == an {
		d = an
		goto a
	}
	goto I
a4:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+405)))
	if iV == 0 {
		goto B
	}
	goto K
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8615944
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8588133
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if c2&1 == 0 {
		ao = c2
		goto C
	}
	j = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aI = 536871021
	u = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+392)))
	if gV != 0 {
		goto a6
	}
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if df == 0 {
		goto h
	}
	X = u + 8
	dg = df << 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if gZ == aI {
		dl = X
		aP = 0
		goto L
	}
	dh = 16
	di = dg - dh
	if di != 0 {
		X = X + dh
		dg = di
		goto a7
	}
h:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	do = 0
	if base.B2i32(g1 == do)|0 == do {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
M:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if g3 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn3088(m, c, G, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	ls = *(*int64)(unsafe.Add(a, uint32(c)))
	cV = ls
ba:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cV
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871021
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	g4 = Fn3141(m, c+16)
	a = m.M
	b = m.StepsLeft
	if g4 == Y {
		d = Y
		goto a
	}
	v = l0
	aQ = cW
	aR = cW
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v)+420))
	if dp != 0 {
		goto bc
	}
	a1 = aQ
	a2 = aR
bd:
	dy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dy != 0 {
		v = dy
		aQ = a1
		aR = a2
		goto bb
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	dz = *(*int32)(unsafe.Add(a, uint32(hk)+460))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+52)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(a3)
	a4 = dz + 40
	switch a3 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto o
	default:
		goto d
	}
bg:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+316)))
	if gU == 0 {
		goto a5
	}
	t = c1 + 312
	goto k
A:
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if c0 != 0 {
		aA = c0
		goto ai
	}
	goto bg
aj:
	if cX&2097152 != 0 {
		goto bh
	}
	aC = 25952892
	gD = base.AtomicLoad32_8u(m, int32(25952896), int32(0))
	if gD&1 != 0 {
		t = aC
		goto k
	}
	gE = 25952896
	aD = 0
	gF = m.G0
	s = gF - 32
	m.G0 = s
	gG = base.AtomicLoad32_8u(m, gE, aD)
	if gG == aD {
		goto bi
	}
	cZ = aD
bj:
	m.G0 = s + 32
	if cZ == 0 {
		t = aC
		goto k
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aH
	gM = 25952896
	gN = m.G0
	i = gN - 48
	m.G0 = i
	gO = 1
	base.AtomicStore32_8(m, gM, aH, gO)
	m.StepsLeft = b - 1
	gP = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gP == aH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, i+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	t = aB + 76
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(s))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, s+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	gH = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gH != 0 {
		goto bm
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aE&2 != 0 {
		goto bn
	}
	aG = aE
bo:
	if aG != 1 {
		goto bp
	}
bq:
	m.StepsLeft = b - 1
	gL = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gL != 0 {
		goto bl
	}
	cZ = base.B2i32(aG != 1)
	goto bj
bn:
	cY = aE
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = cY | 4
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(gI)
	m.StepsLeft = b - 1
	gJ = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aF&2 != 0 {
		cY = aF
		goto br
	}
	aG = aF
	goto bo
bp:
	gK = 2
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(gK)
	goto bq
bs:
	t = aC
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, i+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	gQ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	gR = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(gR)
	m.StepsLeft = b - 1
	gS = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if gS != 0 {
		goto bu
	}
	if gQ&4 != 0 {
		goto bv
	}
bw:
	m.G0 = i + 48
	goto bs
bv:
	m.StepsLeft = b - 1
	gT = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		goto bt
	}
	goto bw
L:
	dm = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+9)) = uint16(dm)
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(g0)
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(dm)
	if aP != 0 {
		goto bx
	}
	dn = dl
by:
	lp = *(*int64)(unsafe.Add(a, uint32(dn)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = lp
	goto M
N:
	if uint32(dj) < 2 {
		goto h
	}
	dl = 0
	aP = dk
	goto L
a6:
	gW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if gW == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aJ = 2107560900
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aK = int32(uint32(aJ) >> (uint(c3) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(H+aK<<2)))
	if aL == 0 {
		goto h
	}
	c4 = 32 - c3
	if H != 0 {
		goto bz
	}
	c5 = 0
bA:
	c6 = H + c5<<2
	if aJ == aL&-2 {
		goto bB
	}
bC:
	c8 = -1
	c9 = int32(int64(c8<<(uint(c4)%32)) ^ int64(c8))
	da = c9 & (aK + 1)
	db = *(*int32)(unsafe.Add(a, uint32(H+da<<2)))
	if db == 0 {
		goto h
	}
	aM = 2
	aN = da
	aO = db
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == aO&-2 {
		goto bE
	}
bF:
	dd = (aM + aN) & c9
	de = *(*int32)(unsafe.Add(a, uint32(H+dd<<2)))
	if de != 0 {
		aM = aM + 1
		aN = dd
		aO = de
		goto bD
	}
	goto h
bz:
	c5 = int32(1) << (uint(c4) % 32)
	goto bA
bB:
	c7 = c6 + aK<<4
	gX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aI == gX {
		dj = aL
		dk = c7
		goto N
	}
	goto bC
bE:
	dc = c6 + aN<<4
	gY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if aI == gY {
		dj = aO
		dk = dc
		goto N
	}
	goto bF
bx:
	dn = aP
	goto by
a8:
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g2
	lq = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = lq
	goto M
a9:
	lr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cV = lr
	goto ba
bc:
	dq = *(*int32)(unsafe.Add(a, uint32(v)+320))
	aS = dp
	p = aQ
	w = aR
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if uint32(aT) < uint32(dq) {
		goto bH
	}
	hg = m.G0
	Z = hg - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT
	m.StepsLeft = b - 1
	hh = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = hh
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	a1 = ab
	a2 = ac
	goto bd
p:
	dx = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if dx != 0 {
		aS = dx
		p = ab
		w = ac
		goto bG
	}
	goto bI
q:
	ab = a0
	ac = w + 1
	goto p
O:
	if dw&2 == 0 {
		ab = aZ
		ac = w
		goto p
	}
	a0 = aZ
	goto q
P:
	hi = m.G0
	aa = hi - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aa))) = I
	m.StepsLeft = b - 1
	hj = Fn10873(m, 8584077, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = hj
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	dw = du
	aZ = base.B2i32(du&4 == 0) | p
	goto O
bH:
	g5 = *(*int32)(unsafe.Add(a, uint32(v)+316))
	aU = *(*int32)(unsafe.Add(a, uint32(g5+aT<<2)))
	I = aU & 268435455
	e = *(*int32)(unsafe.Add(a, uint32(v)+308))
	if p&1 != 0 {
		goto bK
	}
	if aU <= -1879048193 {
		goto bL
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+156))
	aW = ha
bM:
	if uint32(aW) <= uint32(I) {
		dv = aW
		goto P
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)+152))
	aX = hb + I*20
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+16)))
	switch hc {
	case 0:
		goto bJ
	default:
	case 9, 12, 13:
		a0 = p
		goto q
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	dw = hf
	aZ = p
	goto O
Q:
	if dt&255 == 0 {
		goto bN
	}
	aY = p
bO:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(e)+405)))
	if he != 0 {
		a0 = aY
		goto q
	}
	ab = aY
	ac = w
	goto p
bP:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(e)+396)))
	if ds == 8 {
		goto a4
	}
	dt = ds
	goto Q
bK:
	if aU < -1879048192 {
		goto bP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if uint32(aV) <= uint32(I) {
		dv = aV
		goto P
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	dr = g6 + I*20
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+16)))
	if g7 != 8 {
		aW = aV
		goto bM
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+17)))
	if g8&2 != 0 {
		goto K
	}
	goto B
bL:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+396)))
	dt = g9
	goto Q
bN:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	aY = hd ^ 1 | p
	goto bO
o:
	ad = a3
	f = a1
	k = a2
	V = cV
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ad&255 - 1 {
	case 0:
		goto bQ
	case 1:
		x = f
		goto s
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599959
	base.Wasm_trap_unreachable()
	for {
	}
be:
	hm = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hm
	goto o
bf:
	hl = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hl
	lt = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = lt
	goto o
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = eh
	ad = 0
	f = ei
	k = ej
	V = gv
	goto r
bT:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871018
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	eg = 16
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = base.I64_extend_i32_u(k<<(uint(eg)%32)) | 17179870982
	m.StepsLeft = b - 1
	iT = Fn3141(m, c+eg)
	a = m.M
	b = m.StepsLeft
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 3 <= uint32(iU) {
		goto d
	}
	if iT == 0 {
		d = bX
		goto a
	}
	goto I
S:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 3 <= uint32(iS) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(am)
	switch am - 1 {
	case 0:
		goto bU
	case 1:
		ad = am
		f = y
		k = z
		V = W
		goto r
	default:
		eh = bW
		ei = y
		ej = z
		gv = W
		goto R
	}
bV:
	m.StepsLeft = b - 1
	Fn3203(m, c+16, c)
	a = m.M
	b = m.StepsLeft
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if iP == 0 {
		goto bW
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if iR != 0 {
		goto bX
	}
	ef = 2
bY:
	bW = d8
	W = V
	am = ef
	goto S
T:
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(iO)
	eh = ec
	ei = ed
	ej = ee
	gv = V
	goto R
U:
	iN = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ec = iN
	ed = ea
	ee = eb
	goto T
V:
	d8 = 0
	switch d7 & 255 {
	case 0:
		goto bZ
	case 1:
		goto bV
	case 2:
		ec = d8
		ed = y
		ee = z
		goto T
	default:
		goto d
	}
t:
	d7 = bT
	y = bV
	z = k + base.B2i32(bU&255 != 13)
	goto V
u:
	bT = 0
	bU = bR
	bV = bS
	goto t
s:
	bE = 1
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch is - bE {
	case 0:
		goto b0
	case 1:
		bK = bE
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
W:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if h7 == 0 {
		goto b1
	}
	dY = bt
	L = f
b2:
	if dY&255 != 0 {
		x = L
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	if int32(1)<<(uint(al)%32)&12800 != 0 {
		goto b3
	}
	dZ = 0
b4:
	if dZ != 0 {
		bR = al
		bS = L
		goto u
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if ir != 0 {
		bR = al
		bS = L
		goto u
	}
	d9 = bD
	ea = L
	eb = k
	goto U
w:
	dM = bs + 4
	bt = 0
	goto W
l:
	if ak&255 == 13 {
		goto n
	}
	if uint32(k) < 65535 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609108
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h6 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if h6 == 0 {
		goto n
	}
	ak = br
	goto l
bR:
	if f&1 == 0 {
		bs = K
		goto w
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if h5 != 8 {
		bs = K
		goto w
	}
	bq = K
	br = 8
	goto x
bQ:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 == -1 {
		goto bS
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&1 != 0 {
		goto b5
	}
	ai = ae
	dK = a5
	aj = af
b6:
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	hW = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if uint32(hW) <= uint32(ai) {
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX+ai*20)+18)))
	if hY&4 == 0 {
		goto b7
	}
	bo = bm
	bp = dK
b8:
	h2 = *(*int32)(unsafe.Add(a, uint32(bo)+100))
	if uint32(h2) <= uint32(bp) {
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bo)+104))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	dM = h3 + bp*20 + 16
	bt = h4
	goto W
b5:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	hn = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if uint32(hn) <= uint32(ae) {
		goto c
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a6)+80))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho+ae*20)+18)))
	if hp&4 == 0 {
		goto b9
	}
	a8 = a6
	ag = a5
ca:
	ht = *(*int32)(unsafe.Add(a, uint32(a8)+100))
	if uint32(ht) <= uint32(ag) {
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	hu = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+ag*20)+16)))
	if hv == 8 {
		goto cb
	}
	switch dB {
	case 0:
		goto cc
	case 1:
		goto cd
	case 2:
		x = f
		goto s
	default:
		goto d
	}
b9:
	a7 = ae - 1
	dA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(dA) <= uint32(a7) {
		cT = a7
		cU = dA
		goto m
	}
	hq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hq+a7<<2)))))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = hr
	ag = hs
	goto ca
cb:
	if dB == 0 {
		goto ce
	}
	ba = 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch hw - ba {
	case 0:
		goto cf
	case 1:
		bg = ba
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if 13 < uint32(J) {
		bq = a9
		br = J
		goto x
	}
	if int32(1)<<(uint(J)%32)&12800 != 0 {
		ak = J
		goto l
	}
	bq = a9
	br = J
	goto x
cg:
	if bg == 0 {
		goto n
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hF == 0 {
		goto ch
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch hI - 1 {
	case 0:
		goto ci
	case 1:
		dJ = 12
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn10874(m, be, dC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto cg
cf:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	hx = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if uint32(hx) <= uint32(bb) {
		goto cl
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bd)+80))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy+bb*20)+18)))
	if hz&4 == 0 {
		goto cm
	}
	bf = bd
cn:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bf)+100))
	if uint32(hC) <= uint32(dD) {
		goto cj
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bf)+104))
	dE = hD + dD*20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+16)))
	if int32(1)<<(uint(dF)%32)&12800 != 0 {
		goto co
	}
	dG = 0
cp:
	if dG != 0 {
		bg = ba
		goto y
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+17)))
	bg = int32(uint32(hE&2) >> 1)
	goto y
cm:
	be = bb - 1
	dC = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(dC) <= uint32(be) {
		goto ck
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hA+be<<2)))))
	bf = hB
	goto cn
co:
	dG = base.B2i32(uint32(dF) <= 13)
	goto cp
ch:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+4)))
	ak = hH
	goto l
cq:
	ak = dJ & 255
	goto l
cr:
	hR = m.G0
	ah = hR - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk
	m.StepsLeft = b - 1
	hS = Fn10873(m, 8584077, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = hS
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto cq
ci:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if uint32(hJ) <= uint32(bh) {
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bj)+80))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK+bh*20)+18)))
	if hL&4 == 0 {
		goto cs
	}
	bl = bj
ct:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(bl)+100))
	if uint32(hO) <= uint32(dI) {
		goto c
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bl)+104))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP+dI*20)+16)))
	dJ = hQ
	goto X
cs:
	bk = bh - 1
	dH = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(dH) <= uint32(bk) {
		goto cr
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hM+bk<<2)))))
	bl = hN
	goto ct
cd:
	hU = *(*int32)(unsafe.Add(a, uint32(c)))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = hV
	dK = ag
	aj = hU
	goto b6
cc:
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = hT
	goto w
b7:
	bn = ai - 1
	dL = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(dL) <= uint32(bn) {
		cT = bn
		cU = dL
		goto m
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ+bn<<2)))))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = h0
	bp = h1
	goto b8
b1:
	switch bt & 255 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
		goto d
	}
Y:
	dY = dX
	L = base.B2i32(dW&7 != 1) | f
	goto b2
cv:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ic = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if uint32(bu) < uint32(ic) {
		goto cw
	}
z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+16))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(ia+16))))
	dW = ib
	dX = 0
	goto Y
cx:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	dW = ip
	dX = iq
	goto Y
cy:
	m.StepsLeft = b - 1
	Fn10874(m, bC, dS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	Fn10874(m, bx, dN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	id = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id+bu*20)+18)))
	if ie&4 == 0 {
		goto cA
	}
	by = bw
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(by)+100))
	if uint32(ii) <= uint32(dO) {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if uint32(dP) <= uint32(bz) {
		goto z
	}
	ij = *(*int32)(unsafe.Add(a, uint32(by)+104))
	dQ = 20
	dR = *(*int32)(unsafe.Add(a, uint32(ij+dO*dQ)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(bB)+80))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik+bz*dQ)+18)))
	if il&4 != 0 {
		goto cC
	}
	bC = bz - 1
	dS = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(dS) <= uint32(bC) {
		goto cy
	}
	im = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(im+bC<<2)))))
	in = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	dU = dT
	dV = in
cD:
	if uint32(dV) <= uint32(dR) {
		goto z
	}
	io = *(*int32)(unsafe.Add(a, uint32(dU)+80))
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(io+dR*20)+16)))
	goto cx
cA:
	bx = bu - 1
	dN = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if uint32(dN) <= uint32(bx) {
		goto cz
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ih = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ig+bx<<2)))))
	by = ih
	goto cB
cC:
	dU = bB
	dV = dP
	goto cD
b3:
	dZ = base.B2i32(uint32(al) <= 13)
	goto b4
cE:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bK == 0 {
		d7 = bL
		y = x
		z = k
		goto V
	}
	switch bL {
	case 0:
		goto cF
	case 1:
		goto cG
	case 2:
		bT = bL
		bU = 12
		bV = x
		goto t
	default:
		goto d
	}
cH:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, bI, d0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto cE
b0:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	it = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if uint32(it) <= uint32(bF) {
		goto cJ
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bH)+80))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu+bF*20)+18)))
	if iv&4 == 0 {
		goto cK
	}
	bJ = bH
cL:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(bJ)+100))
	if uint32(iy) <= uint32(d1) {
		goto cH
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bJ)+104))
	d2 = iz + d1*20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+16)))
	if int32(1)<<(uint(d3)%32)&12800 != 0 {
		goto cM
	}
	d4 = 0
cN:
	if d4 != 0 {
		bK = bE
		goto v
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+17)))
	bK = int32(uint32(iA&2) >> 1)
	goto v
cK:
	bI = bF - 1
	d0 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if uint32(d0) <= uint32(bI) {
		goto cI
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iw+bI<<2)))))
	bJ = ix
	goto cL
cM:
	d4 = base.B2i32(uint32(d3) <= 13)
	goto cN
cF:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iK)+4)))
	bR = iL
	bS = x
	goto u
cG:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	iB = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if uint32(iB) <= uint32(bM) {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bO)+80))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+bM*20)+18)))
	if iD&4 == 0 {
		goto cO
	}
	bQ = bO
cP:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(bQ)+100))
	if uint32(iG) <= uint32(d6) {
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bQ)+104))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+d6*20)+16)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bT = iJ
	bU = iI
	bV = x
	goto t
cO:
	bP = bM - 1
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if uint32(d5) <= uint32(bP) {
		cT = bP
		cU = d5
		goto m
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	iF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iE+bP<<2)))))
	bQ = iF
	goto cP
bZ:
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	d9 = iM
	ea = y
	eb = z
	goto U
bW:
	lu = *(*int64)(unsafe.Add(a, uint32(c)+20))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = iQ
	W = lu
	am = 1
	goto S
bX:
	ef = 0
	goto bY
bU:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	ad = 1
	f = y
	k = z
	V = W
	goto r
a3:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609108
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	iY = Fn11124(m, em, 3, 128)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	en = iZ + 3
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bZ
	goto aO
aP:
	m.StepsLeft = b - 1
	i7 = Fn11124(m, em, 1, 128)
	a = m.M
	b = m.StepsLeft
	if i7 == 0 {
		goto e
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	er = i8 + 1
	goto aQ
aR:
	m.StepsLeft = b - 1
	je = Fn11124(m, b3, 1, 128)
	a = m.M
	b = m.StepsLeft
	if je == 0 {
		goto e
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	et = jf + 1
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b4
	goto aU
aV:
	m.StepsLeft = b - 1
	jk = Fn11124(m, b3, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jk == 0 {
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ew = jl + 1
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b6
	goto aY
aZ:
	m.StepsLeft = b - 1
	js = Fn11124(m, b3, 1, 128)
	a = m.M
	b = m.StepsLeft
	if js == 0 {
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ey = jt + 1
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b8
	goto a2
ak:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+80))
	if eA == 0 {
		goto cQ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	ap = l0 + 12
	q = jz
	eB = eA
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	b9 = 536871021
	A = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+392)))
	if jA != 0 {
		goto cS
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if eO == 0 {
		goto i
	}
	aq = A + 8
	eP = eO << 4
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if jE == b9 {
		eU = aq
		cg = 0
		goto Z
	}
	eQ = 16
	eR = eP - eQ
	if eR != 0 {
		aq = aq + eQ
		eP = eR
		goto cT
	}
i:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+24)))
	eX = 0
	if base.B2i32(jG == eX)|0 == eX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
aa:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if jI != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	Fn3088(m, c, N, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	ly = *(*int64)(unsafe.Add(a, uint32(c)))
	gw = ly
cW:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gw
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 536871021
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	g = c + 16
	m.StepsLeft = b - 1
	jJ = Fn3141(m, g)
	a = m.M
	b = m.StepsLeft
	if jJ == B {
		d = B
		goto a
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if jK == 1 {
		goto cX
	}
	m.StepsLeft = b - 1
	kk = Fn3039(m, l0, q)
	a = m.M
	b = m.StepsLeft
	if kk == 0 {
		d = B
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	km = Fn3011(m, l0, 62, kl)
	a = m.M
	b = m.StepsLeft
	if km == 0 {
		d = B
		goto a
	}
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fu = ct + 1
	if fu < 0 {
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ct == kn {
		goto cY
	}
	fv = fu
cZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kr = 226
	*(*uint8)(unsafe.Add(a, uint32(kq+ct))) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cu = ks - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cu
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(kt) < uint32(cu) {
		goto c0
	}
c1:
	fw = eB - 1
	if fw != 0 {
		q = q + 16
		eB = fw
		goto cR
	}
	d = 1
	goto a
cQ:
	d = 1
	goto a
Z:
	eV = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+9)) = uint16(eV)
	jF = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(jF)
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(eV)
	if cg != 0 {
		goto c2
	}
	eW = eU
c3:
	lv = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = lv
	goto aa
ac:
	if uint32(eS) < 2 {
		goto i
	}
	eU = 0
	cg = eT
	goto Z
cS:
	jB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if jB == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ca = 2107560900
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cb = int32(uint32(ca) >> (uint(eC) % 32))
	cc = *(*int32)(unsafe.Add(a, uint32(O+cb<<2)))
	if cc == 0 {
		goto i
	}
	eD = 32 - eC
	if O != 0 {
		goto c4
	}
	eE = 0
c5:
	eF = O + eE<<2
	if ca == cc&-2 {
		goto c6
	}
c7:
	eH = -1
	eI = int32(int64(eH<<(uint(eD)%32)) ^ int64(eH))
	eJ = eI & (cb + 1)
	eK = *(*int32)(unsafe.Add(a, uint32(O+eJ<<2)))
	if eK == 0 {
		goto i
	}
	cd = 2
	ce = eJ
	cf = eK
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca == cf&-2 {
		goto c9
	}
da:
	eM = (cd + ce) & eI
	eN = *(*int32)(unsafe.Add(a, uint32(O+eM<<2)))
	if eN != 0 {
		cd = cd + 1
		ce = eM
		cf = eN
		goto c8
	}
	goto i
c4:
	eE = int32(1) << (uint(eD) % 32)
	goto c5
c6:
	eG = eF + cb<<4
	jC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if b9 == jC {
		eS = cc
		eT = eG
		goto ac
	}
	goto c7
c9:
	eL = eF + ce<<4
	jD = *(*int32)(unsafe.Add(a, uint32(eL)))
	if b9 == jD {
		eS = cf
		eT = eL
		goto ac
	}
	goto da
c2:
	eW = cg
	goto c3
cU:
	jH = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = jH
	lw = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = lw
	goto aa
cV:
	lx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gw = lx
	goto cW
cX:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	if jL != 0 {
		goto db
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if fc == 0 {
		goto j
	}
	as = C + 8
	fd = fc << 4
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(as)))
	if jP == r {
		fi = as
		cm = 0
		goto ad
	}
	fe = 16
	ff = fd - fe
	if ff != 0 {
		as = as + fe
		fd = ff
		goto dc
	}
j:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	fl = 0
	if base.B2i32(jR == fl)|base.B2i32(r == 536871015) == fl {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
ae:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if jT != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	Fn3088(m, c, P, l0, r)
	a = m.M
	b = m.StepsLeft
	lB = *(*int64)(unsafe.Add(a, uint32(c)))
	gy = lB
df:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gy
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	m.StepsLeft = b - 1
	jU = Fn3141(m, c+16)
	a = m.M
	b = m.StepsLeft
	if jU == h {
		d = h
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fm = cn + 3
	if fm < 0 {
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(jV-cn) <= 2 {
		goto dg
	}
	fn = fm
dh:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fn
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = jY + fo
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fp = jZ + cn
	j0 = 3
	*(*uint8)(unsafe.Add(a, uint32(fp)+2)) = uint8(j0)
	j1 = 87
	*(*uint16)(unsafe.Add(a, uint32(fp))) = uint16(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	co = j2 + fo
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = co
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(j3) < uint32(co) {
		goto di
	}
dj:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fq = cp + 1
	if fq < 0 {
		goto b
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cp == j4 {
		goto dk
	}
	fr = fq
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fr
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j8 = 226
	*(*uint8)(unsafe.Add(a, uint32(j7+cp))) = uint8(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cq = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cq
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ka) < uint32(cq) {
		goto dm
	}
dn:
	m.StepsLeft = b - 1
	kb = Fn3039(m, l0, q)
	a = m.M
	b = m.StepsLeft
	if kb == 0 {
		d = h
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fs = cr + 1
	if fs < 0 {
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cr == kc {
		goto do
	}
	ft = fs
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ft
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = kf + 1
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kh = 66
	*(*uint8)(unsafe.Add(a, uint32(kg+cr))) = uint8(kh)
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cs = ki - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cs
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cs) <= uint32(kj) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cs
	goto ab
ad:
	fj = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(fj)
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(jQ)
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(fj)
	if cm != 0 {
		goto dq
	}
	fk = fi
dr:
	lz = *(*int64)(unsafe.Add(a, uint32(fk)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = lz
	goto ae
af:
	if uint32(fg) < 2 {
		goto j
	}
	fi = 0
	cm = fh
	goto ad
db:
	jM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if jM == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eY = -2
	eZ = r * -1640531527
	if uint32(eZ) <= 1 {
		goto ds
	}
	ar = eZ & eY
dt:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ch = int32(uint32(ar) >> (uint(e0) % 32))
	ci = *(*int32)(unsafe.Add(a, uint32(Q+ch<<2)))
	if ci == 0 {
		goto j
	}
	e1 = 32 - e0
	if Q != 0 {
		goto du
	}
	e2 = 0
dv:
	e3 = Q + e2<<2
	if ar == ci&-2 {
		goto dw
	}
dx:
	e5 = -1
	e6 = int32(int64(e5<<(uint(e1)%32)) ^ int64(e5))
	e7 = e6 & (ch + 1)
	e8 = *(*int32)(unsafe.Add(a, uint32(Q+e7<<2)))
	if e8 == 0 {
		goto j
	}
	cj = 2
	ck = e7
	cl = e8
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == cl&-2 {
		goto dz
	}
dA:
	fa = (cj + ck) & e6
	fb = *(*int32)(unsafe.Add(a, uint32(Q+fa<<2)))
	if fb != 0 {
		cj = cj + 1
		ck = fa
		cl = fb
		goto dy
	}
	goto j
ds:
	ar = eY
	goto dt
du:
	e2 = int32(1) << (uint(e1) % 32)
	goto dv
dw:
	e4 = e3 + ch<<4
	jN = *(*int32)(unsafe.Add(a, uint32(e4)))
	if r == jN {
		fg = ci
		fh = e4
		goto af
	}
	goto dx
dz:
	e9 = e3 + ck<<4
	jO = *(*int32)(unsafe.Add(a, uint32(e9)))
	if r == jO {
		fg = cl
		fh = e9
		goto af
	}
	goto dA
dq:
	fk = cm
	goto dr
dd:
	jS = *(*int32)(unsafe.Add(a, uint32(P)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = jS
	lA = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = lA
	goto ae
de:
	gx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = gx
	gy = gx
	goto df
dg:
	m.StepsLeft = b - 1
	jW = Fn11124(m, ap, 3, 128)
	a = m.M
	b = m.StepsLeft
	if jW == 0 {
		d = h
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fn = jX + 3
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = co
	goto dj
dk:
	m.StepsLeft = b - 1
	j5 = Fn11124(m, ap, 1, 128)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		d = h
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fr = j6 + 1
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cq
	goto dn
do:
	m.StepsLeft = b - 1
	kd = Fn11124(m, ap, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kd == 0 {
		d = h
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ft = ke + 1
	goto dp
cY:
	m.StepsLeft = b - 1
	ko = Fn11124(m, ap, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		d = 0
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fv = kp + 1
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cu
	goto c1
al:
	d = 1
	goto a
D:
	fQ = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+9)) = uint16(fQ)
	kz = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(kz)
	*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(fQ)
	if cC != 0 {
		goto dB
	}
	fR = fP
dC:
	lC = *(*int64)(unsafe.Add(a, uint32(fR)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = lC
	goto E
ag:
	if uint32(fN) < 2 {
		goto f
	}
	fP = 0
	cC = fO
	goto D
am:
	kv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if kv == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cw = 1720283944
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cx = int32(uint32(cw) >> (uint(fx) % 32))
	cy = *(*int32)(unsafe.Add(a, uint32(S+cx<<2)))
	if cy == 0 {
		goto f
	}
	fy = 32 - fx
	if S != 0 {
		goto dD
	}
	fz = 0
dE:
	fA = S + fz<<2
	if cw == cy&-2 {
		goto dF
	}
dG:
	fC = -1
	fD = int32(int64(fC<<(uint(fy)%32)) ^ int64(fC))
	fE = fD & (cx + 1)
	fF = *(*int32)(unsafe.Add(a, uint32(S+fE<<2)))
	if fF == 0 {
		goto f
	}
	cz = 2
	cA = fE
	cB = fF
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw == cB&-2 {
		goto dI
	}
dJ:
	fH = (cz + cA) & fD
	fI = *(*int32)(unsafe.Add(a, uint32(S+fH<<2)))
	if fI != 0 {
		cz = cz + 1
		cA = fH
		cB = fI
		goto dH
	}
	goto f
dD:
	fz = int32(1) << (uint(fy) % 32)
	goto dE
dF:
	fB = fA + cx<<4
	kw = *(*int32)(unsafe.Add(a, uint32(fB)))
	if cv == kw {
		fN = cy
		fO = fB
		goto ag
	}
	goto dG
dI:
	fG = fA + cA<<4
	kx = *(*int32)(unsafe.Add(a, uint32(fG)))
	if cv == kx {
		fN = cB
		fO = fG
		goto ag
	}
	goto dJ
dB:
	fR = cC
	goto dC
ao:
	kB = *(*int32)(unsafe.Add(a, uint32(R)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = kB
	lD = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = lD
	goto E
ap:
	lE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gz = lE
	goto aq
as:
	m.StepsLeft = b - 1
	kF = Fn11124(m, av, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		goto e
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fV = kG + 1
	goto at
au:
	m.StepsLeft = b - 1
	kN = Fn11124(m, av, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kN == 0 {
		d = E
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fX = kO + 1
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cG
	goto ax
G:
	gi = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+9)) = uint16(gi)
	kZ = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(kZ)
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(gi)
	if cO != 0 {
		goto dK
	}
	gj = gh
dL:
	lG = *(*int64)(unsafe.Add(a, uint32(gj)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = lG
	goto H
ah:
	if uint32(gf) < 2 {
		goto g
	}
	gh = 0
	cO = gg
	goto G
ay:
	kV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if kV == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cI = 2107560900
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cJ = int32(uint32(cI) >> (uint(fZ) % 32))
	cK = *(*int32)(unsafe.Add(a, uint32(U+cJ<<2)))
	if cK == 0 {
		goto g
	}
	f0 = 32 - fZ
	if U != 0 {
		goto dM
	}
	f1 = 0
dN:
	f2 = U + f1<<2
	if cI == cK&-2 {
		goto dO
	}
dP:
	f4 = -1
	f5 = int32(int64(f4<<(uint(f0)%32)) ^ int64(f4))
	f6 = f5 & (cJ + 1)
	f7 = *(*int32)(unsafe.Add(a, uint32(U+f6<<2)))
	if f7 == 0 {
		goto g
	}
	cL = 2
	cM = f6
	cN = f7
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cI == cN&-2 {
		goto dR
	}
dS:
	f9 = (cL + cM) & f5
	ga = *(*int32)(unsafe.Add(a, uint32(U+f9<<2)))
	if ga != 0 {
		cL = cL + 1
		cM = f9
		cN = ga
		goto dQ
	}
	goto g
dM:
	f1 = int32(1) << (uint(f0) % 32)
	goto dN
dO:
	f3 = f2 + cJ<<4
	kW = *(*int32)(unsafe.Add(a, uint32(f3)))
	if cH == kW {
		gf = cK
		gg = f3
		goto ah
	}
	goto dP
dR:
	f8 = f2 + cM<<4
	kX = *(*int32)(unsafe.Add(a, uint32(f8)))
	if cH == kX {
		gf = cN
		gg = f8
		goto ah
	}
	goto dS
dK:
	gj = cO
	goto dL
aA:
	k1 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k1
	lH = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = lH
	goto H
aB:
	lI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gA = lI
	goto aC
aD:
	m.StepsLeft = b - 1
	k5 = Fn11124(m, av, 3, 128)
	a = m.M
	b = m.StepsLeft
	if k5 == 0 {
		d = E
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gm = k6 + 3
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cQ
	goto aG
aH:
	m.StepsLeft = b - 1
	lf = Fn11124(m, av, 1, 128)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		d = E
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gr = lh
	gs = lg + 1
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cS
	goto aK
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, e3, c, b7, O, d, f, g, e4, e5, e6, G, X, e7, H, S int32
	var e8, e9, Y, b8, b9, al, ca, aG, aH, cb, cc, cd, ce, fa, cf, cg int32
	var ch, ci, aI, aJ, aK, cj, fb, ck, cl, cm, am, cn, fc, co, cp, cq int32
	var cr, cs, aL, ct, fd, cu, fe, cv, ff, fg, l, fh, fi, fj, aM, fk int32
	var aN, cw, fl, fm, fn, fo, fp, cx, fq, fr, fs, cy, ft, an, cz, fu int32
	var fv, aO, fw, fx, fy, cA, fz, fA, fB, aP, fC, fD, cB, aQ, cC, fE int32
	var fF, fG, fH, fI, cD, cE, cF, cG, fJ, fK, fL, aR, fM, fN, fO, fP int32
	var T, fQ, fR, o, aS, cH, fS, fT, fU, fV, fW, cI, fX, fY, fZ, aT int32
	var f0, ao, f1, f2, f3, p, aU, cJ, f4, f5, f6, f7, f8, cK, f9, ga int32
	var gb, aV, gc, Z, gd, ge, gf, gg, I, cL, gh, aW, gi, gj, J, gk int32
	var aa, gl, cM, ap, gm, gn, aX, cN, gp, gq, gr, q, aY, cO, gs, gt int32
	var gu, gv, gw, cP, gx, gy, gz, aZ, gA, r, a0, cQ, gB, gC, gD, gE int32
	var gF, cR, gG, gH, gI, a1, a2, gJ, aq, ab, gK, cS, gL, gM, gN, cT int32
	var gO, s, a3, cU, gP, gQ, gR, cV, gS, gT, gU, cW, a4, gV, cX, gW int32
	var gX, gY, cY, gZ, t, a5, cZ, g0, g1, g2, c0, g3, g4, g5, c1, a6 int32
	var g6, c2, g7, g8, g9, c3, ha, u, a7, c4, hb, hc, hd, c5, he, hf int32
	var hg, a8, a9, hh, j, ba, hi, hj, ar, hk, bb, hl, hm, hn, v, bc int32
	var c6, ho, hp, hq, hr, hs, c7, ht, hu, hv, bd, hw, w, be, c8, hx int32
	var hy, hz, c9, hA, hB, da, hC, hD, hE, bf, bg, hF, as, ac, hG, hH int32
	var hI, hJ, hK, bh, hL, hM, hN, x, bi, db, hO, hP, hQ, hR, hS, dc int32
	var hT, hU, hV, bj, hW, y, bk, dd, hX, hY, hZ, de, h0, h1, df, h2 int32
	var h3, h4, bl, bm, h5, at, ad, h6, h7, bn, h8, n, bo, dg, h9, ia int32
	var ib, dh, ic, id, ie, di, ig, ih, ii, au, P, K, ae, U, ij, ik int32
	var af, dj, dk, av, dl, bp, bq, dm, dn, do, dp, il, dq, dr, ds, dt int32
	var br, bs, bt, du, im, dv, dw, dx, aw, dy, in, dz, dA, dB, dC, dD int32
	var bu, dE, io, dF, ip, dG, iq, ir, dH, is, it, iu, bv, dI, iv, iw int32
	var ix, iy, iz, dJ, iA, iB, iC, bw, iD, iE, iF, dK, iG, iH, dL, iI int32
	var z, bx, dM, iJ, iK, iL, iM, iN, dN, iO, iP, iQ, by, iR, A, bz int32
	var dO, iS, iT, iU, iV, iW, dP, iX, iY, iZ, bA, bB, i0, ax, ag, L int32
	var ah, Q, V, i1, i2, ai, dQ, dR, ay, dS, bC, bD, dT, dU, dV, dW int32
	var i3, dX, dY, dZ, d0, bE, bF, bG, d1, i4, d2, d3, d4, az, d5, i5 int32
	var d6, d7, d8, d9, ea, bH, eb, i6, ec, i7, ed, i8, i9, aA, ja, jb int32
	var k, bI, ee, jc, jd, je, jf, jg, ef, jh, ji, jj, jk, bJ, jl, jm int32
	var B, bK, eg, jn, jo, jp, eh, jq, jr, js, bL, jt, C, bM, ei, ju int32
	var jv, jw, ej, jx, jy, jz, bN, jA, jB, D, bO, ek, jC, jD, jE, el int32
	var jF, jG, jH, bP, jI, E, bQ, em, jJ, jK, jL, en, jM, jN, jO, bR int32
	var jP, jQ, F, bS, eo, jR, jS, jT, ep, jU, jV, jW, bT, jX, bU, jY int32
	var jZ, eq, j0, j1, aB, j2, aC, er, j3, j4, j5, es, j6, j7, j8, bV int32
	var j9, ka, et, kb, eu, N, aj, R, W, kc, kd, ak, ev, ew, aD, ex int32
	var bW, bX, ey, ez, eA, eB, ke, eC, eD, eE, eF, bY, bZ, b0, eG, kf int32
	var eH, eI, eJ, aE, eK, kg, eL, eM, eN, eO, eP, b1, eQ, kh, eR, ki int32
	var eS, kj, kk, aF, kl, km, b2, eT, kn, ko, kp, eU, kq, kr, ks, b3 int32
	var kt, b4, eV, ku, kv, kw, eW, kx, ky, kz, b5, kA, h, i, eX, eY int32
	var kB, kC, e int32
	var kD, kE, kF, kG, eZ, kH, kI, kJ, kK, kL, e0, kM, e1, kN, kO, kP int64
	var kQ, e2 int64
	var kR float64
	b6 = 0
	e3 = m.G0
	c = e3 - 80
	m.G0 = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b7 != 0 {
		goto N
	}
O:
	e = 1
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
a:
	e = 0
	goto b
k:
	e = 0
	goto b
z:
	kB = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	kC = 1
	*(*uint8)(unsafe.Add(a, uint32(kB)+74)) = uint8(kC)
	e = 0
	goto b
r:
	eY = l0
	goto z
N:
	O = l0 + 12
	d = b7
	f = b6
	g = b6
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch e4 - 1077 {
	case 0, 26:
		h = f
		i = g
		goto c
	default:
	case 20:
		goto Q
	case 21:
		goto R
	case 27:
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cL&65533 == 1100 {
		goto T
	}
	if cL != 1005 {
		J = 0
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	J = gj
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	if l3 != 0 {
		goto U
	}
	aa = 0
V:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	switch gl - 1031 {
	case 0, 5:
		goto W
	default:
	case 2:
		goto X
	case 3:
		goto Y
	}
	if aa == 0 {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iF = 257
	*(*uint16)(unsafe.Add(a, uint32(l2)+5)) = uint16(iF)
	dK = 0
	iG = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	iH = Fn2985(m, iG, iE)
	a = m.M
	b = m.StepsLeft
	if iH == dK {
		ag = dK
		goto l
	}
	dL = 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if iI != dL {
		ax = dL
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dM = bx + 1
	if dM < 0 {
		goto aa
	}
	iL = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bx == iL {
		goto ab
	}
	dN = dM
ac:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dN
	iO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	iP = 229
	*(*uint8)(unsafe.Add(a, uint32(iO+bx))) = uint8(iP)
	iQ = *(*int32)(unsafe.Add(a, uint32(z)+184))
	by = iQ + 2
	*(*int32)(unsafe.Add(a, uint32(z)+184)) = by
	iR = *(*int32)(unsafe.Add(a, uint32(z)+180))
	if uint32(iR) < uint32(by) {
		goto ad
	}
ae:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dO = bz + 1
	if dO < 0 {
		goto af
	}
	iU = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if bz == iU {
		goto ag
	}
	dP = dO
ah:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dP
	iX = *(*int32)(unsafe.Add(a, uint32(A)+16))
	iY = 226
	*(*uint8)(unsafe.Add(a, uint32(iX+bz))) = uint8(iY)
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+184))
	bA = 1
	bB = iZ - bA
	*(*int32)(unsafe.Add(a, uint32(A)+184)) = bB
	i0 = *(*int32)(unsafe.Add(a, uint32(A)+180))
	if uint32(bB) <= uint32(i0) {
		ax = bA
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A)+180)) = bB
	ax = bA
t:
	ag = ax
l:
	if ag == 0 {
		goto a
	}
	L = c + 32
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	Q = *(*int32)(unsafe.Add(a, uint32(I)+16))
	V = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+392)))
	if i1 != 0 {
		goto ai
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if d4 == 0 {
		goto g
	}
	az = V + 8
	d5 = d4 << 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if i5 == Q {
		ea = az
		bH = 0
		goto A
	}
	d6 = 16
	d7 = d5 - d6
	if d7 != 0 {
		az = az + d6
		d5 = d7
		goto aj
	}
g:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	ed = 0
	if base.B2i32(i7 == ed)|base.B2i32(Q == 536871015) == ed {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
B:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if i9 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3088(m, c - -64, ah, l0, Q)
	a = m.M
	b = m.StepsLeft
	kM = *(*int64)(unsafe.Add(a, uint32(c)+64))
	e1 = kM
am:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = e1
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b - 1
	ja = Fn3141(m, c+32)
	a = m.M
	b = m.StepsLeft
	if ja == aA {
		goto a
	}
	m.StepsLeft = b - 1
	jb = Fn3073(m, c)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		goto a
	}
	switch J {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8591987
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto O
c:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eX != 0 {
		d = eX
		f = h
		g = i
		goto P
	}
	goto aq
Q:
	ao = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	f3 = Fn2985(m, f1, f2)
	a = m.M
	b = m.StepsLeft
	if f3 == ao {
		e = ao
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cJ = aU + 1
	if cJ < 0 {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aU == f6 {
		goto as
	}
	cK = cJ
at:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cK
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ga = 228
	*(*uint8)(unsafe.Add(a, uint32(f9+aU))) = uint8(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aV = gb + 1
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = aV
	gc = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(gc) < uint32(aV) {
		goto au
	}
av:
	Z = 0
	gd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	ge = Fn3021(m, l0, gd, Z, Z)
	a = m.M
	b = m.StepsLeft
	if ge == Z {
		e = Z
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	gg = Fn3059(m, gf, 1)
	a = m.M
	b = m.StepsLeft
	if gg != 0 {
		h = f
		i = g
		goto c
	}
	e = Z
	goto b
R:
	fN = *(*int32)(unsafe.Add(a, uint32(l2)))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	fP = Fn2985(m, fN, fO)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		goto aw
	}
	T = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	fR = Fn3021(m, l0, fQ, T, T)
	a = m.M
	b = m.StepsLeft
	if fR == T {
		e = T
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cH = aS + 1
	if cH < 0 {
		goto ax
	}
	fU = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aS == fU {
		goto ay
	}
	cI = cH
az:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cI
	fX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fY = 105
	*(*uint8)(unsafe.Add(a, uint32(fX+aS))) = uint8(fY)
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+184))
	aT = fZ - 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = aT
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(aT) <= uint32(f0) {
		h = f
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = aT
	h = f
	i = g
	goto c
S:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if e6 != 1033 {
		h = f
		i = g
		goto c
	}
	G = c + 32
	X = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if e7 != 0 {
		goto aA
	}
	H = 536871014
aB:
	S = *(*int32)(unsafe.Add(a, uint32(X)+12))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+392)))
	if e8 != 0 {
		goto aC
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if cm == 0 {
		goto h
	}
	am = S + 8
	cn = cm << 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	if fc == H {
		cs = am
		aL = 0
		goto C
	}
	co = 16
	cp = cn - co
	if cp != 0 {
		am = am + co
		cn = cp
		goto aD
	}
h:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	cv = 0
	if base.B2i32(fe == cv)|base.B2i32(H == 536871015) == cv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
D:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if fg != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn3088(m, c, X, l0, H)
	a = m.M
	b = m.StepsLeft
	kG = *(*int64)(unsafe.Add(a, uint32(c)))
	eZ = kG
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = eZ
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b - 1
	fh = Fn3141(m, c+32)
	a = m.M
	b = m.StepsLeft
	if fh == l {
		e = l
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	aM = 0
	m.StepsLeft = b - 1
	fk = Fn3021(m, l0, fj, aM, aM)
	a = m.M
	b = m.StepsLeft
	if fk == aM {
		e = l
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cw = aN + 1
	if cw < 0 {
		goto aH
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN == fn {
		goto aI
	}
	cx = cw
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cx
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fq + 1
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fs = 49
	*(*uint8)(unsafe.Add(a, uint32(fr+aN))) = uint8(fs)
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ft) < uint32(cy) {
		goto aK
	}
aL:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cz = an + 5
	if cz < 0 {
		goto aM
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fw-an) <= 4 {
		goto aN
	}
	cA = cz
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cA
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fA = 107
	*(*uint8)(unsafe.Add(a, uint32(fz+an))) = uint8(fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aP = fB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aP
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fC) < uint32(aP) {
		goto aP
	}
aQ:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO != 0 {
		goto aR
	}
	cB = g
aS:
	*(*int32)(unsafe.Add(a, uint32(fD+an)+1)) = cB
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cC = aQ + 1
	if cC < 0 {
		goto aT
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ == fG {
		goto aU
	}
	cD = cC
aV:
	cE = aO + f
	cF = 1
	cG = g + (aO ^ cF)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cD
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fK = 226
	*(*uint8)(unsafe.Add(a, uint32(fJ+aQ))) = uint8(fK)
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aR = fL - cF
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aR
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aR) <= uint32(fM) {
		h = cE
		i = cG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aR
	h = cE
	i = cG
	goto c
aA:
	H = 536871019
	goto aB
C:
	ct = 0
	*(*uint16)(unsafe.Add(a, uint32(G)+9)) = uint16(ct)
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(fd)
	*(*uint8)(unsafe.Add(a, uint32(G)+11)) = uint8(ct)
	if aL != 0 {
		goto aW
	}
	cu = cs
aX:
	kD = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = kD
	goto D
E:
	if uint32(cq) < 2 {
		goto h
	}
	cs = 0
	aL = cr
	goto C
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if e9 == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b8 = -2
	b9 = H * -1640531527
	if uint32(b9) <= 1 {
		goto aY
	}
	al = b9 & b8
aZ:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aG = int32(uint32(al) >> (uint(ca) % 32))
	aH = *(*int32)(unsafe.Add(a, uint32(Y+aG<<2)))
	if aH == 0 {
		goto h
	}
	cb = 32 - ca
	if Y != 0 {
		goto a0
	}
	cc = 0
a1:
	cd = Y + cc<<2
	if al == aH&-2 {
		goto a2
	}
a3:
	cf = -1
	cg = int32(int64(cf<<(uint(cb)%32)) ^ int64(cf))
	ch = cg & (aG + 1)
	ci = *(*int32)(unsafe.Add(a, uint32(Y+ch<<2)))
	if ci == 0 {
		goto h
	}
	aI = 2
	aJ = ch
	aK = ci
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == aK&-2 {
		goto a5
	}
a6:
	ck = (aI + aJ) & cg
	cl = *(*int32)(unsafe.Add(a, uint32(Y+ck<<2)))
	if cl != 0 {
		aI = aI + 1
		aJ = ck
		aK = cl
		goto a4
	}
	goto h
aY:
	al = b8
	goto aZ
a0:
	cc = int32(1) << (uint(cb) % 32)
	goto a1
a2:
	ce = cd + aG<<4
	fa = *(*int32)(unsafe.Add(a, uint32(ce)))
	if H == fa {
		cq = aH
		cr = ce
		goto E
	}
	goto a3
a5:
	cj = cd + aJ<<4
	fb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if H == fb {
		cq = aK
		cr = cj
		goto E
	}
	goto a6
aW:
	cu = aL
	goto aX
aE:
	ff = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ff
	kE = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = kE
	goto D
aF:
	kF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	eZ = kF
	goto aG
aH:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(fl)+74)) = uint8(fm)
	e = l
	goto b
aI:
	m.StepsLeft = b - 1
	fo = Fn11124(m, O, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fo == 0 {
		e = l
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cx = fp + 1
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cy
	goto aL
aM:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu)+74)) = uint8(fv)
	e = l
	goto b
aN:
	m.StepsLeft = b - 1
	fx = Fn11124(m, O, 5, 128)
	a = m.M
	b = m.StepsLeft
	if fx == 0 {
		e = l
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cA = fy + 5
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aP
	goto aQ
aR:
	cB = f
	goto aS
aT:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(fE)+74)) = uint8(fF)
	e = l
	goto b
aU:
	m.StepsLeft = b - 1
	fH = Fn11124(m, O, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		e = l
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cD = fI + 1
	goto aV
aw:
	e = 0
	goto b
ax:
	fS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(fS)+74)) = uint8(fT)
	e = T
	goto b
ay:
	m.StepsLeft = b - 1
	fV = Fn11124(m, o+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		e = T
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cI = fW + 1
	goto az
ar:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f4)+74)) = uint8(f5)
	e = ao
	goto b
as:
	m.StepsLeft = b - 1
	f7 = Fn11124(m, p+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		e = ao
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cK = f8 + 1
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = aV
	goto av
T:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if gh|base.B2i32(aW == 0) != 0 {
		J = aW
		goto s
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if gi != 1032 {
		J = aW
		goto s
	}
	h = f
	i = g
	goto c
U:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aa = gk
	goto V
X:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(base.B2i32(aa == bh))
	hL = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	hM = Fn2985(m, hL, hK)
	a = m.M
	b = m.StepsLeft
	if hM == 0 {
		goto a7
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if hN != 1 {
		at = bh
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+20))
	db = bi + 1
	if db < 0 {
		goto a8
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bi == hQ {
		goto a9
	}
	dc = db
ba:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = dc
	hT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	hU = 229
	*(*uint8)(unsafe.Add(a, uint32(hT+bi))) = uint8(hU)
	hV = *(*int32)(unsafe.Add(a, uint32(x)+184))
	bj = hV + 2
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = bj
	hW = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(hW) < uint32(bj) {
		goto bb
	}
bc:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dd = bk + 1
	if dd < 0 {
		goto bd
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bk == hZ {
		goto be
	}
	df = dd
bf:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = df
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	h3 = 226
	*(*uint8)(unsafe.Add(a, uint32(h2+bk))) = uint8(h3)
	h4 = *(*int32)(unsafe.Add(a, uint32(y)+184))
	bl = 1
	bm = h4 - bl
	*(*int32)(unsafe.Add(a, uint32(y)+184)) = bm
	h5 = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if uint32(bm) <= uint32(h5) {
		at = bl
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y)+180)) = bm
	at = bl
u:
	ad = at
m:
	if ad == 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	bn = 0
	m.StepsLeft = b - 1
	h8 = Fn3021(m, l0, h7, bn, bn)
	a = m.M
	b = m.StepsLeft
	if h8 == bn {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dg = bo + 1
	if dg < 0 {
		eY = n
		goto z
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bo == h9 {
		goto bg
	}
	dh = dg
bh:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dh
	ic = *(*int32)(unsafe.Add(a, uint32(n)+300))
	*(*int32)(unsafe.Add(a, uint32(n)+300)) = ic + 1
	id = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ie = 49
	*(*uint8)(unsafe.Add(a, uint32(id+bo))) = uint8(ie)
	di = *(*int32)(unsafe.Add(a, uint32(n)+184))
	ig = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(ig) < uint32(di) {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	ih = Fn3073(m, c)
	a = m.M
	b = m.StepsLeft
	if ih == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ii = Fn3146(m, l2, J)
	a = m.M
	b = m.StepsLeft
	if ii != 0 {
		h = f
		i = g
		goto c
	}
	goto a
Y:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(base.B2i32(aa == bb))
	hl = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	hm = Fn2985(m, hl, hk)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		goto bk
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if hn != 1 {
		as = bb
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c6 = bc + 1
	if c6 < 0 {
		goto bl
	}
	hq = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if bc == hq {
		goto bm
	}
	c7 = c6
bn:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c7
	ht = *(*int32)(unsafe.Add(a, uint32(v)+16))
	hu = 229
	*(*uint8)(unsafe.Add(a, uint32(ht+bc))) = uint8(hu)
	hv = *(*int32)(unsafe.Add(a, uint32(v)+184))
	bd = hv + 2
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = bd
	hw = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(hw) < uint32(bd) {
		goto bo
	}
bp:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c8 = be + 1
	if c8 < 0 {
		goto bq
	}
	hz = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if be == hz {
		goto br
	}
	da = c8
bs:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = da
	hC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hD = 226
	*(*uint8)(unsafe.Add(a, uint32(hC+be))) = uint8(hD)
	hE = *(*int32)(unsafe.Add(a, uint32(w)+184))
	bf = 1
	bg = hE - bf
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = bg
	hF = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(bg) <= uint32(hF) {
		as = bf
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = bg
	as = bf
v:
	ac = as
n:
	if ac == 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kR = *(*float64)(unsafe.Add(a, uint32(hG)+16))
	m.StepsLeft = b - 1
	hH = Fn3000(m, l0, kR)
	a = m.M
	b = m.StepsLeft
	if hH == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hI = Fn3073(m, c)
	a = m.M
	b = m.StepsLeft
	if hI == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hJ = Fn3146(m, l2, J)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		goto a
	}
	h = f
	i = g
	goto c
W:
	cM = 0
	ap = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(l3 == cM)|base.B2i32(ap != 536870971) == cM {
		goto bt
	}
bu:
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(aX)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(base.B2i32(aa == cN))
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	gq = Fn2985(m, gp, gn)
	a = m.M
	b = m.StepsLeft
	if gq == aX {
		ab = aX
		goto o
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if gr != 1 {
		aq = cN
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cO = aY + 1
	if cO < 0 {
		goto bv
	}
	gu = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aY == gu {
		goto bw
	}
	cP = cO
bx:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cP
	gx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gy = 229
	*(*uint8)(unsafe.Add(a, uint32(gx+aY))) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(q)+184))
	aZ = gz + 2
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = aZ
	gA = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(gA) < uint32(aZ) {
		goto by
	}
bz:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cQ = a0 + 1
	if cQ < 0 {
		goto bA
	}
	gD = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if a0 == gD {
		goto bB
	}
	cR = cQ
bC:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cR
	gG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gH = 226
	*(*uint8)(unsafe.Add(a, uint32(gG+a0))) = uint8(gH)
	gI = *(*int32)(unsafe.Add(a, uint32(r)+184))
	a1 = 1
	a2 = gI - a1
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = a2
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if uint32(a2) <= uint32(gJ) {
		aq = a1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = a2
	aq = a1
w:
	ab = aq
o:
	if ab == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gK = Fn3073(m, c)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		goto a
	}
	switch J {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2:
		goto bF
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8591987
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if gm != 1 {
		h = f
		i = g
		goto c
	}
	goto bu
bv:
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(gs)+74)) = uint8(gt)
	ab = 0
	goto o
bw:
	m.StepsLeft = b - 1
	gv = Fn11124(m, q+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		ab = 0
		goto o
	}
	gw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cP = gw + 1
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = aZ
	goto bz
bA:
	gB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(gB)+74)) = uint8(gC)
	ab = 0
	goto o
bB:
	m.StepsLeft = b - 1
	gE = Fn11124(m, r+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		aq = 0
		goto w
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cR = gF + 1
	goto bC
p:
	if ar == 0 {
		goto a
	}
	h = f
	i = g
	goto c
x:
	hi = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(hi)+74)) = uint8(hj)
	ar = 0
	goto p
d:
	ar = j
	goto p
bF:
	c2 = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	m.StepsLeft = b - 1
	g9 = Fn3011(m, g7, g8|72, ap)
	a = m.M
	b = m.StepsLeft
	if g9 == c2 {
		j = c2
		goto d
	}
	c3 = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if ha != c3 {
		j = c3
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c4 = a7 + 1
	if c4 < 0 {
		ba = u
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if a7 == hb {
		goto bG
	}
	c5 = c4
bH:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c5
	he = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hf = 226
	*(*uint8)(unsafe.Add(a, uint32(he+a7))) = uint8(hf)
	hg = *(*int32)(unsafe.Add(a, uint32(u)+184))
	a8 = 1
	a9 = hg - a8
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = a9
	hh = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(a9) <= uint32(hh) {
		j = a8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = a9
	j = a8
	goto d
bE:
	cX = 0
	gW = *(*int32)(unsafe.Add(a, uint32(l2)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	m.StepsLeft = b - 1
	gY = Fn3011(m, gW, gX|68, ap)
	a = m.M
	b = m.StepsLeft
	if gY == cX {
		j = cX
		goto d
	}
	cY = 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if gZ != cY {
		j = cY
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cZ = a5 + 1
	if cZ < 0 {
		ba = t
		goto x
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if a5 == g0 {
		goto bI
	}
	c0 = cZ
bJ:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = c0
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	g4 = 226
	*(*uint8)(unsafe.Add(a, uint32(g3+a5))) = uint8(g4)
	g5 = *(*int32)(unsafe.Add(a, uint32(t)+184))
	c1 = 1
	a6 = g5 - c1
	*(*int32)(unsafe.Add(a, uint32(t)+184)) = a6
	g6 = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(a6) <= uint32(g6) {
		j = c1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = a6
	ar = 1
	goto p
bD:
	cS = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l2)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	m.StepsLeft = b - 1
	gN = Fn3011(m, gL, gM|62, ap)
	a = m.M
	b = m.StepsLeft
	if gN == cS {
		j = cS
		goto d
	}
	cT = 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if gO != cT {
		j = cT
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cU = a3 + 1
	if cU < 0 {
		ba = s
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if a3 == gP {
		goto bK
	}
	cV = cU
bL:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = cV
	gS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gT = 226
	*(*uint8)(unsafe.Add(a, uint32(gS+a3))) = uint8(gT)
	gU = *(*int32)(unsafe.Add(a, uint32(s)+184))
	cW = 1
	a4 = gU - cW
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = a4
	gV = *(*int32)(unsafe.Add(a, uint32(s)+180))
	if uint32(a4) <= uint32(gV) {
		j = cW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = a4
	ar = 1
	goto p
bK:
	m.StepsLeft = b - 1
	gQ = Fn11124(m, s+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gQ == 0 {
		j = 0
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cV = gR + 1
	goto bL
bI:
	m.StepsLeft = b - 1
	g1 = Fn11124(m, t+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if g1 == 0 {
		j = 0
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c0 = g2 + 1
	goto bJ
bG:
	m.StepsLeft = b - 1
	hc = Fn11124(m, u+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hc == 0 {
		j = 0
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c5 = hd + 1
	goto bH
bk:
	ac = 0
	goto n
bl:
	ho = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(ho)+74)) = uint8(hp)
	ac = 0
	goto n
bm:
	m.StepsLeft = b - 1
	hr = Fn2959(m, v+12, 1)
	a = m.M
	b = m.StepsLeft
	if hr != 0 {
		hs = *(*int32)(unsafe.Add(a, uint32(v)+20))
		c7 = hs + 1
		goto bn
	}
	ac = 0
	goto n
bo:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = bd
	goto bp
bq:
	hx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(hx)+74)) = uint8(hy)
	ac = 0
	goto n
br:
	c9 = 0
	m.StepsLeft = b - 1
	hA = Fn2959(m, w+12, 1)
	a = m.M
	b = m.StepsLeft
	if hA == c9 {
		as = c9
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	da = hB + 1
	goto bs
a7:
	ad = 0
	goto m
a8:
	hO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO)+74)) = uint8(hP)
	ad = 0
	goto m
a9:
	m.StepsLeft = b - 1
	hR = Fn2959(m, x+12, 1)
	a = m.M
	b = m.StepsLeft
	if hR != 0 {
		hS = *(*int32)(unsafe.Add(a, uint32(x)+20))
		dc = hS + 1
		goto ba
	}
	ad = 0
	goto m
bb:
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = bj
	goto bc
bd:
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(hX)+74)) = uint8(hY)
	ad = 0
	goto m
be:
	de = 0
	m.StepsLeft = b - 1
	h0 = Fn2959(m, y+12, 1)
	a = m.M
	b = m.StepsLeft
	if h0 == de {
		at = de
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	df = h1 + 1
	goto bf
bg:
	m.StepsLeft = b - 1
	ia = Fn11124(m, n+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ia == 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dh = ib + 1
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = di
	goto bj
Z:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+5)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8
	P = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	K = c - -64
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	U = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(U)+392)))
	if ij != 0 {
		goto bM
	}
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if dx == 0 {
		goto i
	}
	aw = U + 8
	dy = dx << 4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(aw)))
	if in == P {
		dD = aw
		bu = au
		goto F
	}
	dz = 16
	dA = dy - dz
	if dA != 0 {
		aw = aw + dz
		dy = dA
		goto bN
	}
i:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+24)))
	dG = 0
	if base.B2i32(ip == dG)|base.B2i32(P == 536871015) == dG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
G:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ir != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+52, ae, l0, P)
	a = m.M
	b = m.StepsLeft
bQ:
	dH = c + 32
	m.StepsLeft = b - 1
	is = Fn3142(m, dH)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	it = Fn3073(m, c)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	iu = Fn3143(m, dH)
	a = m.M
	b = m.StepsLeft
	if iu == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dI = bv + 1
	if dI < 0 {
		goto bR
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bv == ix {
		goto bS
	}
	dJ = dI
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dJ
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iB = 226
	*(*uint8)(unsafe.Add(a, uint32(iA+bv))) = uint8(iB)
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bw = iC - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bw
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bw) <= uint32(iD) {
		h = f
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bw
	h = f
	i = g
	goto c
F:
	dE = 0
	*(*uint16)(unsafe.Add(a, uint32(K)+9)) = uint16(dE)
	io = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(io)
	*(*uint8)(unsafe.Add(a, uint32(K)+11)) = uint8(dE)
	if bu != 0 {
		goto bU
	}
	dF = dD
bV:
	kH = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = kH
	goto G
H:
	if uint32(dB) < 2 {
		goto i
	}
	dD = 0
	bu = dC
	goto F
bM:
	ik = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ik == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dj = -2
	dk = P * -1640531527
	if uint32(dk) <= 1 {
		goto bW
	}
	av = dk & dj
bX:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bp = int32(uint32(av) >> (uint(dl) % 32))
	bq = *(*int32)(unsafe.Add(a, uint32(af+bp<<2)))
	if bq == 0 {
		goto i
	}
	dm = 32 - dl
	if af != 0 {
		goto bY
	}
	dn = 0
bZ:
	do = af + dn<<2
	if av == bq&-2 {
		goto b0
	}
b1:
	dq = -1
	dr = int32(int64(dq<<(uint(dm)%32)) ^ int64(dq))
	ds = dr & (bp + 1)
	dt = *(*int32)(unsafe.Add(a, uint32(af+ds<<2)))
	if dt == 0 {
		goto i
	}
	br = 2
	bs = ds
	bt = dt
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == bt&-2 {
		goto b3
	}
b4:
	dv = (br + bs) & dr
	dw = *(*int32)(unsafe.Add(a, uint32(af+dv<<2)))
	if dw != 0 {
		br = br + 1
		bs = dv
		bt = dw
		goto b2
	}
	goto i
bW:
	av = dj
	goto bX
bY:
	dn = int32(1) << (uint(dm) % 32)
	goto bZ
b0:
	dp = do + bp<<4
	il = *(*int32)(unsafe.Add(a, uint32(dp)))
	if P == il {
		dB = bq
		dC = dp
		goto H
	}
	goto b1
b3:
	du = do + bs<<4
	im = *(*int32)(unsafe.Add(a, uint32(du)))
	if P == im {
		dB = bt
		dC = du
		goto H
	}
	goto b4
bU:
	dF = bu
	goto bV
bO:
	iq = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = iq
	kI = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = kI
	goto G
bP:
	kJ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = kJ
	goto bQ
bR:
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(iv)+74)) = uint8(iw)
	goto k
bS:
	m.StepsLeft = b - 1
	iy = Fn11124(m, O, 1, 128)
	a = m.M
	b = m.StepsLeft
	if iy == 0 {
		goto k
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dJ = iz + 1
	goto bT
aa:
	iJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iK = 1
	*(*uint8)(unsafe.Add(a, uint32(iJ)+74)) = uint8(iK)
	ag = 0
	goto l
ab:
	m.StepsLeft = b - 1
	iM = Fn11124(m, z+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if iM == 0 {
		ag = 0
		goto l
	}
	iN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dN = iN + 1
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(z)+180)) = by
	goto ae
af:
	iS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iT = 1
	*(*uint8)(unsafe.Add(a, uint32(iS)+74)) = uint8(iT)
	ag = 0
	goto l
ag:
	m.StepsLeft = b - 1
	iV = Fn11124(m, A+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		ax = 0
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dP = iW + 1
	goto ah
A:
	eb = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(eb)
	i6 = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(i6)
	*(*uint8)(unsafe.Add(a, uint32(L)+11)) = uint8(eb)
	if bH != 0 {
		goto b5
	}
	ec = ea
b6:
	kK = *(*int64)(unsafe.Add(a, uint32(ec)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = kK
	goto B
I:
	if uint32(d8) < 2 {
		goto g
	}
	ea = 0
	bH = d9
	goto A
ai:
	i2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if i2 == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dQ = -2
	dR = Q * -1640531527
	if uint32(dR) <= 1 {
		goto b7
	}
	ay = dR & dQ
b8:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bC = int32(uint32(ay) >> (uint(dS) % 32))
	bD = *(*int32)(unsafe.Add(a, uint32(ai+bC<<2)))
	if bD == 0 {
		goto g
	}
	dT = 32 - dS
	if ai != 0 {
		goto b9
	}
	dU = 0
ca:
	dV = ai + dU<<2
	if ay == bD&-2 {
		goto cb
	}
cc:
	dX = -1
	dY = int32(int64(dX<<(uint(dT)%32)) ^ int64(dX))
	dZ = dY & (bC + 1)
	d0 = *(*int32)(unsafe.Add(a, uint32(ai+dZ<<2)))
	if d0 == 0 {
		goto g
	}
	bE = 2
	bF = dZ
	bG = d0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == bG&-2 {
		goto ce
	}
cf:
	d2 = (bE + bF) & dY
	d3 = *(*int32)(unsafe.Add(a, uint32(ai+d2<<2)))
	if d3 != 0 {
		bE = bE + 1
		bF = d2
		bG = d3
		goto cd
	}
	goto g
b7:
	ay = dQ
	goto b8
b9:
	dU = int32(1) << (uint(dT) % 32)
	goto ca
cb:
	dW = dV + bC<<4
	i3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if Q == i3 {
		d8 = bD
		d9 = dW
		goto I
	}
	goto cc
ce:
	d1 = dV + bF<<4
	i4 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if Q == i4 {
		d8 = bG
		d9 = d1
		goto I
	}
	goto cf
b5:
	ec = bH
	goto b6
ak:
	i8 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i8
	kL = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(L))) = kL
	goto B
al:
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e0
	e1 = e0
	goto am
q:
	if aB == 0 {
		goto a
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+20)))
	if j2 != 4 {
		h = f
		i = g
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	er = aC + 4
	if er < 0 {
		goto r
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(j3-aC) <= 3 {
		goto cg
	}
	es = er
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = es
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j7 = 230
	*(*uint8)(unsafe.Add(a, uint32(j6+aC))) = uint8(j7)
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bV = j8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bV
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(j9) < uint32(bV) {
		goto ci
	}
cj:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	et = ka + aC
	kb = 1
	*(*uint16)(unsafe.Add(a, uint32(et)+1)) = uint16(kb)
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(et+3))) = uint8(eu)
	N = c + 32
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	R = *(*int32)(unsafe.Add(a, uint32(I)+16))
	W = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(W)+392)))
	if kc != 0 {
		goto ck
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if eJ == 0 {
		goto j
	}
	aE = W + 8
	eK = eJ << 4
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if kg == R {
		eP = aE
		b1 = eu
		goto J
	}
	eL = 16
	eM = eK - eL
	if eM != 0 {
		aE = aE + eL
		eK = eM
		goto cl
	}
j:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+24)))
	eS = 0
	if base.B2i32(ki == eS)|base.B2i32(R == 536871015) == eS {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
K:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if kk != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn3088(m, c - -64, aj, l0, R)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	e2 = kQ
co:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = e2
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	m.StepsLeft = b - 1
	kl = Fn3141(m, c+32)
	a = m.M
	b = m.StepsLeft
	if kl == aF {
		goto a
	}
	m.StepsLeft = b - 1
	km = Fn3011(m, l0, 198, 536871231)
	a = m.M
	b = m.StepsLeft
	if km == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eT = b2 + 1
	if eT < 0 {
		goto r
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b2 == kn {
		goto cp
	}
	eU = eT
cq:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eU
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kr = 71
	*(*uint8)(unsafe.Add(a, uint32(kq+b2))) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	b3 = ks - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b3
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(kt) < uint32(b3) {
		goto cr
	}
cs:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eV = b4 + 1
	if eV < 0 {
		goto r
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b4 == ku {
		goto ct
	}
	eW = eV
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eW
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ky = 226
	*(*uint8)(unsafe.Add(a, uint32(kx+b4))) = uint8(ky)
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	b5 = kz - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b5
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(b5) <= uint32(kA) {
		h = f
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b5
	h = f
	i = g
	goto c
e:
	aB = 0
	goto q
L:
	j0 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(j0)+74)) = uint8(j1)
	goto e
y:
	jY = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	jZ = 1
	*(*uint8)(unsafe.Add(a, uint32(jY)+74)) = uint8(jZ)
	goto e
f:
	aB = 1
	goto q
ap:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	em = bQ + 1
	if em < 0 {
		eq = E
		goto L
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bQ == jJ {
		goto cv
	}
	en = em
cw:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = en
	jM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jN = 75
	*(*uint8)(unsafe.Add(a, uint32(jM+bQ))) = uint8(jN)
	jO = *(*int32)(unsafe.Add(a, uint32(E)+184))
	bR = jO - 2
	*(*int32)(unsafe.Add(a, uint32(E)+184)) = bR
	jP = *(*int32)(unsafe.Add(a, uint32(E)+180))
	if uint32(jP) < uint32(bR) {
		goto cx
	}
cy:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if jQ != 1 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eo = bS + 1
	if eo < 0 {
		bU = F
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bS == jR {
		goto cz
	}
	ep = eo
cA:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ep
	jU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	jV = 226
	*(*uint8)(unsafe.Add(a, uint32(jU+bS))) = uint8(jV)
	jW = *(*int32)(unsafe.Add(a, uint32(F)+184))
	bT = jW - 1
	*(*int32)(unsafe.Add(a, uint32(F)+184)) = bT
	jX = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if uint32(bT) <= uint32(jX) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F)+180)) = bT
	goto f
ao:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ei = bM + 1
	if ei < 0 {
		eq = C
		goto L
	}
	ju = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if bM == ju {
		goto cB
	}
	ej = ei
cC:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ej
	jx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	jy = 71
	*(*uint8)(unsafe.Add(a, uint32(jx+bM))) = uint8(jy)
	jz = *(*int32)(unsafe.Add(a, uint32(C)+184))
	bN = jz - 2
	*(*int32)(unsafe.Add(a, uint32(C)+184)) = bN
	jA = *(*int32)(unsafe.Add(a, uint32(C)+180))
	if uint32(jA) < uint32(bN) {
		goto cD
	}
cE:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if jB != 1 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	bO = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ek = bO + 1
	if ek < 0 {
		bU = D
		goto y
	}
	jC = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if bO == jC {
		goto cF
	}
	el = ek
cG:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = el
	jF = *(*int32)(unsafe.Add(a, uint32(D)+16))
	jG = 226
	*(*uint8)(unsafe.Add(a, uint32(jF+bO))) = uint8(jG)
	jH = *(*int32)(unsafe.Add(a, uint32(D)+184))
	bP = jH - 1
	*(*int32)(unsafe.Add(a, uint32(D)+184)) = bP
	jI = *(*int32)(unsafe.Add(a, uint32(D)+180))
	if uint32(bP) <= uint32(jI) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+180)) = bP
	aB = 1
	goto q
an:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ee = bI + 1
	if ee < 0 {
		goto cH
	}
	je = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bI == je {
		goto cI
	}
	ef = ee
cJ:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ef
	jh = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = jh + 1
	ji = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jj = 67
	*(*uint8)(unsafe.Add(a, uint32(ji+bI))) = uint8(jj)
	jk = *(*int32)(unsafe.Add(a, uint32(k)+184))
	bJ = jk - 2
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = bJ
	jl = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(jl) < uint32(bJ) {
		goto cK
	}
cL:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if jm != 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eg = bK + 1
	if eg < 0 {
		bU = B
		goto y
	}
	jn = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if bK == jn {
		goto cM
	}
	eh = eg
cN:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = eh
	jq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	jr = 226
	*(*uint8)(unsafe.Add(a, uint32(jq+bK))) = uint8(jr)
	js = *(*int32)(unsafe.Add(a, uint32(B)+184))
	bL = js - 1
	*(*int32)(unsafe.Add(a, uint32(B)+184)) = bL
	jt = *(*int32)(unsafe.Add(a, uint32(B)+180))
	if uint32(bL) <= uint32(jt) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+180)) = bL
	aB = 1
	goto q
cH:
	jc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jd = 1
	*(*uint8)(unsafe.Add(a, uint32(jc)+74)) = uint8(jd)
	goto e
cI:
	m.StepsLeft = b - 1
	jf = Fn11124(m, k+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		goto e
	}
	jg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ef = jg + 1
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = bJ
	goto cL
cM:
	m.StepsLeft = b - 1
	jo = Fn11124(m, B+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jo == 0 {
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eh = jp + 1
	goto cN
cB:
	m.StepsLeft = b - 1
	jv = Fn11124(m, C+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jv == 0 {
		goto e
	}
	jw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ej = jw + 1
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(C)+180)) = bN
	goto cE
cF:
	m.StepsLeft = b - 1
	jD = Fn11124(m, D+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		goto e
	}
	jE = *(*int32)(unsafe.Add(a, uint32(D)+20))
	el = jE + 1
	goto cG
cv:
	m.StepsLeft = b - 1
	jK = Fn11124(m, E+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(E)+20))
	en = jL + 1
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = bR
	goto cy
cz:
	m.StepsLeft = b - 1
	jS = Fn11124(m, F+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if jS == 0 {
		goto e
	}
	jT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ep = jT + 1
	goto cA
cg:
	m.StepsLeft = b - 1
	j4 = Fn11124(m, O, 4, 128)
	a = m.M
	b = m.StepsLeft
	if j4 == 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	es = j5 + 4
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bV
	goto cj
J:
	eQ = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+9)) = uint16(eQ)
	kh = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(kh)
	*(*uint8)(unsafe.Add(a, uint32(N)+11)) = uint8(eQ)
	if b1 != 0 {
		goto cO
	}
	eR = eP
cP:
	kN = *(*int64)(unsafe.Add(a, uint32(eR)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = kN
	goto K
M:
	if uint32(eN) < 2 {
		goto j
	}
	eP = 0
	b1 = eO
	goto J
ck:
	kd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if kd == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ev = -2
	ew = R * -1640531527
	if uint32(ew) <= 1 {
		goto cQ
	}
	aD = ew & ev
cR:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bW = int32(uint32(aD) >> (uint(ex) % 32))
	bX = *(*int32)(unsafe.Add(a, uint32(ak+bW<<2)))
	if bX == 0 {
		goto j
	}
	ey = 32 - ex
	if ak != 0 {
		goto cS
	}
	ez = 0
cT:
	eA = ak + ez<<2
	if aD == bX&-2 {
		goto cU
	}
cV:
	eC = -1
	eD = int32(int64(eC<<(uint(ey)%32)) ^ int64(eC))
	eE = eD & (bW + 1)
	eF = *(*int32)(unsafe.Add(a, uint32(ak+eE<<2)))
	if eF == 0 {
		goto j
	}
	bY = 2
	bZ = eE
	b0 = eF
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == b0&-2 {
		goto cX
	}
cY:
	eH = (bY + bZ) & eD
	eI = *(*int32)(unsafe.Add(a, uint32(ak+eH<<2)))
	if eI != 0 {
		bY = bY + 1
		bZ = eH
		b0 = eI
		goto cW
	}
	goto j
cQ:
	aD = ev
	goto cR
cS:
	ez = int32(1) << (uint(ey) % 32)
	goto cT
cU:
	eB = eA + bW<<4
	ke = *(*int32)(unsafe.Add(a, uint32(eB)))
	if R == ke {
		eN = bX
		eO = eB
		goto M
	}
	goto cV
cX:
	eG = eA + bZ<<4
	kf = *(*int32)(unsafe.Add(a, uint32(eG)))
	if R == kf {
		eN = b0
		eO = eG
		goto M
	}
	goto cY
cO:
	eR = b1
	goto cP
cm:
	kj = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = kj
	kO = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(N))) = kO
	goto K
cn:
	kP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	e2 = kP
	goto co
cp:
	m.StepsLeft = b - 1
	ko = Fn11124(m, O, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eU = kp + 1
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b3
	goto cs
ct:
	m.StepsLeft = b - 1
	kv = Fn11124(m, O, 1, 128)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eW = kw + 1
	goto cu
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, jZ, e, j0, d6, j1, j2, j3, j4, d7, bJ, j5, j6, j7, j8, d8 int32
	var aL, j9, ka, kb, kc, kd, d9, ke, kf, aM, ea, bK, bL, kg, eb, bM int32
	var ec, kh, ed, R, S, ee, ki, ef, aN, eg, kj, bN, eh, kk, ei, ej int32
	var ek, kl, bO, el, km, em, en, kn, ko, kp, kq, kr, ks, F, kt, c int32
	var eo, ep, i, eq, ku, kv, kw, bP, er, es, kx, ky, kz, kA, kB, kC int32
	var et, kD, kE, z, eu, kF, kG, kH, kI, kJ, bQ, ev, kK, kL, kM, bR int32
	var kN, kO, kP, f, ew, aO, v, aP, kQ, bS, kR, kS, kT, kU, kV, kW int32
	var kX, kY, kZ, k0, T, k1, U, ex, k2, ey, aQ, ez, k3, bT, eA, k4 int32
	var eB, eC, eD, k5, bU, eE, k6, eF, eG, k7, k8, k9, la, lb, lc, ld int32
	var bV, ai, le, lf, w, lg, aj, eH, bW, eI, aR, eJ, eK, eL, eM, bX int32
	var eN, eO, eP, lh, eQ, eR, eS, eT, eU, bY, bZ, b0, eV, li, eW, eX int32
	var eY, b1, b2, eZ, lj, lk, e0, e1, ll, lm, aS, ln, lo, lp, aT, e2 int32
	var e3, lq, G, b3, lr, b4, e4, e5, ls, e6, e7, e8, aU, n, V, A int32
	var b5, e9, fa, fb, fc, aV, fd, fe, s, ff, ak, fg, fh, lt, lu, lv int32
	var fi, lw, lx, ly, lz, fj, b6, lA, al, fk, fl, aW, fm, aX, b7, fn int32
	var fo, b8, lB, fp, fq, fr, fs, aY, b9, ca, lC, ft, fu, fv, fw, am int32
	var cb, lD, lE, lF, fx, fy, cc, cd, fz, fA, fB, ce, cf, fC, fD, aZ int32
	var lG, fE, fF, fG, fH, t, fI, an, fJ, fK, lH, lI, lJ, fL, lK, lL int32
	var lM, lN, fM, cg, lO, ao, fN, fO, a0, fP, a1, ch, fQ, fR, ci, lP int32
	var fS, fT, fU, fV, a2, cj, ck, lQ, fW, fX, fY, fZ, ap, cl, lR, cm int32
	var aq, W, f0, N, lS, lT, lU, lV, lW, lX, lY, lZ, cn, l4, X, co int32
	var l5, cp, f1, ar, l6, l7, l8, f2, cq, f3, as, l9, ma, mb, mc, md int32
	var a3, me, mf, mg, f4, f5, f6, Y, f7, f8, f9, ga, a4, gb, gc, gd int32
	var ge, mh, Z, cr, gf, a5, mi, mj, mk, a6, ml, gg, gh, gi, gj, cs int32
	var ct, gk, gl, gm, cu, cv, gn, gp, a7, mm, gq, gr, gs, gt, u, gu int32
	var at, gv, gw, mn, mo, mp, gx, mq, mr, ms, mt, gy, cw, mu, au, gz int32
	var gA, a8, gB, a9, cx, gC, gD, cy, mv, gE, gF, gG, gH, ba, cz, cA int32
	var mw, gI, gJ, gK, gL, av, cB, mx, cC, gM, cD, my, H, cE, mz, mA int32
	var I, cF, mB, mC, J, cG, mD, cH, cI, cJ, bb, aw, bc, gN, mE, gO int32
	var bd, be, bf, bg, cK, cL, cM, cN, cO, aa, ab, gP, mF, gQ, bh, gR int32
	var mG, cP, gS, mH, gT, gU, gV, mI, cQ, gW, mJ, gX, gY, mK, mL, mM int32
	var mN, mO, ax, ac, g, cR, r, cS, gZ, g0, mP, mQ, g1, g2, g3, g4 int32
	var g5, bi, g6, g7, g8, cT, g9, ha, hb, cU, hc, cV, cW, hd, mR, he int32
	var mS, mT, hf, hg, mU, mV, hh, hi, mW, cX, hj, hk, hl, mX, hm, hn int32
	var ho, hp, hq, bj, hr, hs, ht, cY, hu, hv, hw, cZ, hx, c0, c1, hy int32
	var mY, hz, B, O, P, c2, hA, ay, mZ, hB, m0, x, m1, az, hC, c3 int32
	var hD, bk, hE, hF, hG, hH, c4, hI, hJ, hK, m2, hL, hM, hN, hO, hP int32
	var c5, c6, c7, hQ, m3, hR, hS, hT, c8, c9, hU, m4, m5, hV, hW, m6 int32
	var m7, bl, m8, ad, ae, hX, m9, hY, bm, hZ, na, da, h0, nb, h1, h2 int32
	var h3, nc, db, h4, nd, h5, h6, ne, nf, ng, nh, ni, h7, nj, bn, h8 int32
	var aA, nk, h9, nl, y, nm, aB, ia, dc, ib, bo, ic, id, ie, ig, dd int32
	var ih, ii, ij, nn, ik, il, im, in, io, de, df, dg, ip, no, iq, ir int32
	var is, dh, di, it, np, nq, iu, iv, nr, ns, bp, nt, dj, nu, h, dk int32
	var nv, bq, nw, dl, nx, ny, iw, nz, ix, dm, iy, nA, nB, iz, nC, iA int32
	var nD, iB, j, iC, k, iD, aC, nE, nF, iE, dn, iF, do, iG, iH, nG int32
	var nH, nI, nJ, nK, nL, iI, nM, nN, C, iJ, nO, nP, nQ, nR, nS, dp int32
	var iK, nT, nU, nV, dq, nW, nX, nY, nZ, n0, br, o, iL, n1, n2, n3 int32
	var dr, iM, iN, n4, n5, n6, n7, n8, iO, ds, n9, oa, iP, ob, iQ, dt int32
	var iR, oc, aD, iS, du, iT, bs, iU, iV, iW, iX, bt, iY, iZ, i0, i1 int32
	var od, i2, oe, dv, of, og, oh, d, i3, oi, D, K, oj, ok, ol, dw int32
	var i4, om, on, oo, i5, op, oq, or, i6, dx, os, ot, i7, ou, i8, ov int32
	var E, ow, i9, af, ja, ox, oy, oz, jb, oA, jc, oB, bu, aE, q, Q int32
	var ag, jd, dy, oC, dz, je, aF, jf, bv, dA, bw, dB, dC, jg, jh, oD int32
	var ji, jj, jk, jl, dD, jm, dE, dF, jn, jo, jp, dG, jq, dH, dI, bx int32
	var by, bz, dJ, jr, js, jt, oE, ju, dK, jv, jw, jx, dL, dM, dN, dO int32
	var dP, bA, bB, jy, jz, jA, dQ, dR, dS, dT, dU, bC, bD, jB, jC, jD int32
	var dV, dW, dX, jE, oF, aG, l, jF, ah, jG, oG, oH, jH, dY, dZ, d0 int32
	var jI, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, L, d1, oS, jJ, oT int32
	var oU, oV, oW, bE, jK, p, jL, bF, oX, oY, jM, d2, jN, jO, jP, oZ int32
	var o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, jQ, aH, aI int32
	var pb, pc, jR, pd, jS, pe, pf, pg, ph, d3, pi, bG, jT, pj, jU, pk int64
	var pl, pm, aJ, pn, po, pp, pq, pr, d4, ps, bH, jV, pt, jW, pu, pv int64
	var pw, px, bI, jX, jY, d5 int64
	_, _, _, _, _, _, _, _ = kE, kN, ln, mf, m8, nt, nN, nW
	aK = 0
	jZ = m.G0
	e = jZ - 48
	m.G0 = e
	j0 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if j0 != 0 {
		goto az
	}
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	j1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j1 != 0 {
		goto aB
	}
	d8 = 0
	m.StepsLeft = b - 1
	aL = Fn6913(m, l0, l1+8, l2, l3, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL
	if aL == d8 {
		aH = e
		aI = aK
		goto s
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+18)))
	if j9&2 != 0 {
		goto aC
	}
aD:
	kb = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if kb == 0 {
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	if kd&2 != 0 {
		goto aE
	}
	jQ = e
aF:
	aH = jQ
	aI = 1
s:
	m.G0 = aH + 48
	m.StepsLeft = b
	return aI
aB:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if j2 != 0 {
		goto aA
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = j3
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 16
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j4
	m.StepsLeft = b - 1
	d7 = Fn6912(m, l0, l1+8, l2, l3, e+44, 0)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		goto aG
	}
aH:
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8
	aH = e
	aI = d7
	goto s
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+18)))
	if j5&2 != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bJ
	goto aH
aI:
	j6 = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	*(*int32)(unsafe.Add(a, uint32(bJ)+44)) = j6 | 16384
	goto aJ
aC:
	ka = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	*(*int32)(unsafe.Add(a, uint32(aL)+44)) = ka | 16384
	goto aD
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d9
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0 + 16
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ea = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + ea
	bK = l0 + ea
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kf
	bL = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	if bL == 0 {
		goto f
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if kg == 0 {
		goto f
	}
	eb = bL + 8
	if eb != 0 {
		goto aK
	}
	bM = 4
aL:
	if bM != 0 {
		goto aM
	}
	ec = 4
aN:
	kh = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(kh&-8)))
	*(*int32)(unsafe.Add(a, uint32(ed)+24)) = aM
	R = *(*int32)(unsafe.Add(a, uint32(aM&-1048576)))
	if R != 0 {
		goto aO
	}
	F = aM
aP:
	kt = m.G0
	c = kt - 48
	m.G0 = c
	eo = e + 32
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(F+16))) = base.I64_extend_i32_u(ep) | -502511173632
	i = *(*int32)(unsafe.Add(a, uint32(ep&-1048576)))
	if i == 0 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if eq != F {
		goto aQ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(i)+192))
	switch ku {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
aQ:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if kx != 1 {
		goto e
	}
	ky = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if ky != 0 {
		goto e
	}
	if eq != 0 {
		goto aT
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(i)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = F
	kA = *(*int32)(unsafe.Add(a, uint32(i)+172))
	kB = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(kA) < uint32(kB) {
		goto e
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if kC == 0 {
		goto aV
	}
aW:
	z = *(*int32)(unsafe.Add(a, uint32(i)+256))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+144))
	kF = *(*int32)(unsafe.Add(a, uint32(eu)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+968))
	if kG == 3 {
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if kH != 99 {
		goto e
	}
	kI = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z)+208)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bQ = kJ - 1
	ev = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(ev) <= uint32(bQ) {
		goto aX
	}
	kK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(kK+bQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(z)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(z))) = kL - -1048576
	kM = *(*int32)(unsafe.Add(a, uint32(eu)))
	bR = *(*int32)(unsafe.Add(a, uint32(kM)+68))
	kN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bR)+1260)), base.Ui32(int32(1))))
	kO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bR)+1276)), uint32(kO))
	m.StepsLeft = b - 1
	Fn7353(m, bR)
	a = m.M
	b = m.StepsLeft
e:
	kP = *(*int32)(unsafe.Add(a, uint32(eo)))
	f = *(*int32)(unsafe.Add(a, uint32(kP)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ew = *(*int32)(unsafe.Add(a, uint32(F+48)))
	aO = ew + 36
	v = *(*int32)(unsafe.Add(a, uint32(ew)+36))
	if v == 0 {
		goto j
	}
	aP = v & -1048576
	kQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if kQ != 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	kR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bS)+8))))
	if kR == 0 {
		goto j
	}
	kS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(kS)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto j
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+16)))
	if kT == 1 {
		goto aY
	}
aZ:
	kY = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, kY, v, k0)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(aO))) = f
	if f == 0 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if T == 0 {
		goto P
	}
	if v != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aO
	U = T + 128
	ex = c + 40
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if k2 != 1 {
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+256))
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if ez != 0 {
		goto a2
	}
a3:
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if eD != 0 {
		goto a4
	}
a5:
	k7 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if k7 != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(U)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if uint32(la) < uint32(lb) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, T, 20)
	a = m.M
	b = m.StepsLeft
k:
	lc = *(*int32)(unsafe.Add(a, uint32(F)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	bV = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	b4 = bV
	e4 = bV + 152
	e5 = bV + 168
a8:
	m.StepsLeft = b - 1
	ls = Fn1423(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	if ls == 0 {
		gM = b4
		goto Q
	}
	e6 = -2
	pb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	e7 = base.I32_wrap_i64(pb) * -1640531527
	if uint32(e7) <= 1 {
		goto a9
	}
	e8 = e7 & e6
ba:
	aU = b4
	n = e4
	V = e5
	A = e8
bb:
	b5 = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if e9 == b5 {
		gO = A
		goto R
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	fb = int32(uint32(A) >> (uint(fa) % 32))
	fc = 2
	aV = e9 + fb<<(uint(fc)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	fd = aV + int32(1)<<(uint(32-fa)%32)<<(uint(fc)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fe == 0 {
		goto bc
	}
	if fe&-2 != A {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(fd)))
	if f != s {
		goto bd
	}
be:
	pg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aJ = pg
S:
	aq = base.I32_wrap_i64(int64(uint64(aJ) >> 32))
	W = *(*int32)(unsafe.Add(a, uint32(n)+48))
	f0 = 0
	N = base.I32_wrap_i64(aJ)
	if base.B2i32(W == f0)|base.B2i32(N == f0) != 0 {
		cH = N
		cI = aq
		cJ = A
		goto T
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(lS) < 2 {
		bb = N
		aw = aq
		bc = A
		goto u
	}
	lT = *(*int32)(unsafe.Add(a, uint32(N)))
	lU = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+20)) = uint8(lU)
	if lT == 0 {
		goto bf
	}
	lW = *(*int32)(unsafe.Add(a, uint32(W)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+12))
	m.StepsLeft = b - 1
	lY = m.T0[lX].(func(*base.Module, int32, int32, int32) int32)(m, W, N, 8487296)
	a = m.M
	b = m.StepsLeft
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+20)) = uint8(lZ)
	if lY != 0 {
		bb = N
		aw = aq
		bc = A
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aJ
	cn = c + 40
	l4 = m.G0
	X = l4 - 16
	m.G0 = X
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if l5&1 != 0 {
		goto bg
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(co))) = f2
	cq = *(*int32)(unsafe.Add(a, uint32(cn)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if f3 == f2 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(f3&-1048576)))
	if as == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cq
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+273)))
	if l9 != 1 {
		goto l
	}
	ma = *(*int32)(unsafe.Add(a, uint32(as)+156))
	if cq == ma {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1413(m, as+128, X+12)
	a = m.M
	b = m.StepsLeft
l:
	mb = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = mb - 1
	m.G0 = X + 16
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	md = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if md != 0 {
		goto bi
	}
	a3 = 0
bj:
	if uint32(a3) < 5 {
		goto U
	}
	me = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if uint32(int32(uint32(a3)>>2)) < uint32(me) {
		goto U
	}
	m.StepsLeft = b - 1
	mf = Fn1728(m, V, int32(uint32(a3)>>1), 0)
	a = m.M
	b = m.StepsLeft
U:
	if f != 0 {
		goto bk
	}
	Y = -2
bl:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if f7 == 0 {
		gO = Y
		goto R
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	f9 = int32(uint32(Y) >> (uint(f8) % 32))
	ga = 2
	a4 = f7 + f9<<(uint(ga)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a4
	gb = 32 - f8
	gc = a4 + int32(1)<<(uint(gb)%32)<<(uint(ga)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gd == 0 {
		goto bm
	}
	if Y == gd&-2 {
		goto bn
	}
	gg = gb
bo:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(gh)
	gi = -1
	pr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gj = f9
	cs = a4
	ct = 1
	gk = gh
	d4 = pr
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = c + 16
	if gk != 0 {
		cu = gl
		bH = d4
		cv = 1
		goto V
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gm == 1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gm | 1
	cu = c + 24
	bH = d4
	cv = 0
V:
	gn = *(*int32)(unsafe.Add(a, uint32(n)+32))
	gp = (gj + ct) & int32(int64(gi<<(uint(gg)%32))^int64(gi))
	a7 = gn + gp<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if gn != 0 {
		goto br
	}
	gq = 0
bs:
	gr = a7 + gq<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gs == 0 {
		cC = cu
		goto z
	}
	if gs&-2 != Y {
		goto A
	}
	gt = c + 24
	u = *(*int32)(unsafe.Add(a, uint32(gr)))
	if u == f {
		cC = gt
		goto z
	}
	gu = 0
	if base.B2i32(f == gu)|base.B2i32(u == gu) != 0 {
		goto A
	}
	at = 0
	gv = u & -1048576
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if gw == at {
		goto bt
	}
	mp = *(*int32)(unsafe.Add(a, uint32(u-8)))
	gx = mp & 3
bu:
	if gx != 0 {
		goto W
	}
	mq = *(*int32)(unsafe.Add(a, uint32(u)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+4)))
	if mr&16 == 0 {
		goto W
	}
	ms = *(*int32)(unsafe.Add(a, uint32(u)+8))
	jV = *(*int64)(unsafe.Add(a, uint32(ms-8)))
	if 1 < uint64(jV) {
		jW = jV
		goto X
	}
	cB = 0
Y:
	if cB == 0 {
		goto A
	}
	pu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	mx = Fn1423(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	if mx == 0 {
		goto bv
	}
	pv = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if pu == pv {
		cC = gt
		goto z
	}
A:
	gj = gp
	cs = a7
	ct = ct + 1
	gk = cv
	d4 = bH
	goto bp
aK:
	bM = eb
	goto aL
aM:
	ec = bM
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ed + 24
	S = R + 128
	ee = e + 36
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(R)+273)))
	if ki != 1 {
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)+256))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if eg != 0 {
		goto bw
	}
bx:
	ek = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if ek != 0 {
		goto by
	}
bz:
	kn = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if kn != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = 0
	kp = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if uint32(kq) < uint32(kr) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3388(m, R, 20)
	a = m.M
	b = m.StepsLeft
v:
	ks = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = ks
	goto aP
bC:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	kj = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	bN = kj
	eh = eg << 2
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(ef-kk) <= 1048575 {
		goto v
	}
	ei = 4
	ej = eh - ei
	if ej != 0 {
		bN = bN + ei
		eh = ej
		goto bD
	}
	goto bx
by:
	kl = *(*int32)(unsafe.Add(a, uint32(aN)+80))
	bO = kl
	el = ek << 2
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(ef-km) <= 1048575 {
		goto v
	}
	em = 4
	en = el - em
	if en != 0 {
		bO = bO + em
		el = en
		goto bE
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	ko = Fn1535(m, S, R+156)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto bC
	}
	goto bB
B:
	m.G0 = c + 48
	if dj != 0 {
		goto bF
	}
bG:
	oT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	oW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oW
	aH = e
	aI = aK
	goto s
C:
	cS = 0
	if uint32(r) < 2 {
		bn = cS
		goto D
	}
	gZ = g + 168
	if cR != 0 {
		goto bH
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mS == 1 {
		goto bI
	}
	hg = *(*int32)(unsafe.Add(a, uint32(g)+192))
	mU = *(*int32)(unsafe.Add(a, uint32(g)+188))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	hh = 32 - mV
	hi = int32(1) << (uint(hh) % 32)
	mW = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if mW != 0 {
		goto bJ
	}
	cX = 0
bK:
	if uint32(hg+mU) < uint32(int32(uint32(cX*3)>>2)) {
		B = ax
		O = ac
		P = r
		goto g
	}
	hj = 2
	if uint32(hg) < uint32(int32(uint32(cX)>>(uint(hj)%32))) {
		goto bL
	}
	hk = hi
bM:
	hl = 1
	m.StepsLeft = b - 1
	mX = Fn1728(m, gZ, hk, hl)
	a = m.M
	b = m.StepsLeft
	switch mX - hl {
	case 0:
		goto bN
	case 1:
		bn = cS
		goto D
	default:
		B = ax
		O = ac
		P = r
	}
g:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if c2 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
Z:
	h7 = 1
	nj = *(*int32)(unsafe.Add(a, uint32(g)+188))
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = nj + h7
	bn = h7
D:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h8 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h8&-1048576)))
	if aA == 0 {
		goto b
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+273)))
	h9 = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h9
	if nk != 1 {
		goto b
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aA)+156))
	if h9 == nl {
		goto bP
	}
	y = aA + 128
	nm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if nm == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ia = -2
	dc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ib = dc * -480352335
	if uint32(ib) <= 1 {
		goto bQ
	}
	bo = ib & ia
bR:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	id = int32(uint32(bo) >> (uint(ic) % 32))
	ie = id << 2
	ig = aB + ie
	dd = *(*int32)(unsafe.Add(a, uint32(ig)))
	if dd == 0 {
		goto b
	}
	ih = 32 - ic
	if aB != 0 {
		goto bS
	}
	ii = 0
bT:
	ij = aB + ii<<2
	if bo == dd&-2 {
		goto bU
	}
bV:
	ik = -1
	il = int32(int64(ik<<(uint(ih)%32)) ^ int64(ik))
	im = il & (id + 1)
	in = aB + im<<2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	if io == 0 {
		goto b
	}
	de = 2
	df = io
	dg = im
	ip = in
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == df&-2 {
		goto bX
	}
bY:
	iq = (de + dg) & il
	ir = aB + iq<<2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if is != 0 {
		de = de + 1
		df = is
		dg = iq
		ip = ir
		goto bW
	}
b:
	if bn != 0 {
		dj = 1
		goto B
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dj = 0
	goto B
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if aa == 0 {
		ax = cK
		ac = cL
		g = cM
		cR = cN
		r = cO
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 32
	ab = aa + 128
	gP = c + 40
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+273)))
	if mF != 1 {
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+256))
	gR = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if gR != 0 {
		goto bZ
	}
b0:
	gV = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if gV != 0 {
		goto b1
	}
b2:
	mK = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if mK != 0 {
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mO = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if uint32(mN) < uint32(mO) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, aa, 20)
	a = m.M
	b = m.StepsLeft
w:
	ax = cK
	ac = cL
	g = cM
	cR = cN
	r = cO
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f == 0 {
		ax = bd
		ac = be
		g = aU
		cR = bg
		r = bf
		goto C
	}
	cK = bd
	cL = be
	cM = aU
	cN = bg
	cO = bf
	goto aa
R:
	bd = b5
	be = 0
	bf = gO
	bg = 1
	goto E
u:
	gN = 1
	mE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(gN) < uint32(mE) {
		dj = gN
		goto B
	}
	bd = bb
	be = aw
	bf = bc
	bg = 0
	goto E
T:
	if cH != 0 {
		bb = cH
		aw = cI
		bc = cJ
		goto u
	}
	bd = b5
	be = cI
	bf = cJ
	bg = 1
	goto E
F:
	cH = base.I32_wrap_i64(bI)
	cI = base.I32_wrap_i64(int64(uint64(bI) >> 32))
	cJ = Y
	goto T
bv:
	mC = m.G0
	J = mC - 1056
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8524949
	cG = J + 32
	m.StepsLeft = b - 1
	Fn3720(m, cG, 8452071, J+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(J))) = cG
	mD = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, mD, 8631474, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cG
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	px = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bI = px
	goto F
b6:
	mA = m.G0
	I = mA - 1056
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8524949
	cF = I + 32
	m.StepsLeft = b - 1
	Fn3720(m, cF, 8452071, I+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(I))) = cF
	mB = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, mB, 8631474, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cF
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	my = m.G0
	H = my - 1056
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8524949
	cE = H + 32
	m.StepsLeft = b - 1
	Fn3720(m, cE, 8452071, H+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(H))) = cE
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, mz, 8631474, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cE
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	cD = 0
	cK = cD
	cL = cD
	cM = gM
	cN = 1
	cO = cD
	goto aa
b8:
	lq = m.G0
	G = lq - 1056
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 8579281
	b3 = G + 32
	m.StepsLeft = b - 1
	Fn3720(m, b3, 8452071, G+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	lr = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, lr, 8631474, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = b3
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	er = 1
	if uint32(bP) <= uint32(er) {
		goto b9
	}
	es = bP
ca:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = es
	goto e
aR:
	kw = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bP = kw
	goto ab
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bP = kv + 1
	goto ab
b9:
	es = er
	goto ca
aT:
	m.StepsLeft = b - 1
	kz = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if kz == 0 {
		goto b8
	}
	goto aU
aV:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(et)
	kD = *(*int32)(unsafe.Add(a, uint32(i)+252))
	kE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(kD)+2284)), base.Ui32(et)))
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10874(m, bQ, ev)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	kU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+68))
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW+172)))
	if kV != kX {
		goto j
	}
	goto aZ
P:
	if v == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if ai == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aO
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+273)))
	if le != 1 {
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	if aO == lf {
		goto cb
	}
	w = ai + 128
	lg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if lg == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eH = -2
	bW = *(*int32)(unsafe.Add(a, uint32(c+40)))
	eI = bW * -480352335
	if uint32(eI) <= 1 {
		goto cc
	}
	aR = eI & eH
cd:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	eK = int32(uint32(aR) >> (uint(eJ) % 32))
	eL = eK << 2
	eM = aj + eL
	bX = *(*int32)(unsafe.Add(a, uint32(eM)))
	if bX == 0 {
		goto c
	}
	eN = 32 - eJ
	if aj != 0 {
		goto ce
	}
	eO = 0
cf:
	eP = aj + eO<<2
	if aR == bX&-2 {
		goto cg
	}
ch:
	eQ = -1
	eR = int32(int64(eQ<<(uint(eN)%32)) ^ int64(eQ))
	eS = eR & (eK + 1)
	eT = aj + eS<<2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU == 0 {
		goto c
	}
	bY = 2
	bZ = eU
	b0 = eS
	eV = eT
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == bZ&-2 {
		goto cj
	}
ck:
	eW = (bY + b0) & eR
	eX = aj + eW<<2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY != 0 {
		bY = bY + 1
		bZ = eY
		b0 = eW
		eV = eX
		goto ci
	}
c:
	lo = *(*int32)(unsafe.Add(a, uint32(F)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	aT = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	e2 = aT + 168
	e3 = aT + 152
	if f != 0 {
		b4 = aT
		e4 = e3
		e5 = e2
		goto a8
	}
	aU = aT
	n = e3
	V = e2
	A = -2
	goto bb
a0:
	k1 = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if k1 != 0 {
		goto k
	}
	goto a1
cl:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	k3 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	bT = k3
	eA = ez << 2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(ey-k4) <= 1048575 {
		goto k
	}
	eB = 4
	eC = eA - eB
	if eC != 0 {
		bT = bT + eB
		eA = eC
		goto cm
	}
	goto a3
a4:
	k5 = *(*int32)(unsafe.Add(a, uint32(aQ)+80))
	bU = k5
	eE = eD << 2
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(ey-k6) <= 1048575 {
		goto k
	}
	eF = 4
	eG = eE - eF
	if eG != 0 {
		bU = bU + eF
		eE = eG
		goto cn
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	k8 = Fn1535(m, U, T+156)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		goto cl
	}
	goto a7
cb:
	*(*int32)(unsafe.Add(a, uint32(ai)+156)) = 0
	goto c
cc:
	aR = eH
	goto cd
ce:
	eO = int32(1) << (uint(eN) % 32)
	goto cf
ac:
	if uint32(b1) < 2 {
		goto c
	}
	if b1&1 != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
cp:
	lk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e0 = 1
	e1 = lk - e0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	lm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if lm != 0 {
		goto cq
	}
	aS = 0
cr:
	if base.B2i32(uint32(aS) < 5)|base.B2i32(uint32(int32(uint32(aS)>>2)) < uint32(e1)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ln = Fn1135(m, w, int32(uint32(aS)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
cg:
	lh = *(*int32)(unsafe.Add(a, uint32(eL+eP)))
	if lh == bW {
		b1 = bX
		b2 = eM
		goto ac
	}
	goto ch
cj:
	li = *(*int32)(unsafe.Add(a, uint32(eP+b0<<2)))
	if li == bW {
		b1 = bZ
		b2 = eV
		goto ac
	}
	goto ck
co:
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eZ
	lj = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = lj + eZ
	goto cp
cq:
	aS = e0 << (uint(32-ll) % 32)
	goto cr
a9:
	e8 = e6
	goto ba
bc:
	pc = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aJ = pc
	goto S
t:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	lF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(lF)
	fx = -1
	ph = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fy = fb
	cc = aV
	cd = 1
	fz = aK
	d3 = ph
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = c + 16
	if fz != 0 {
		ce = fA
		bG = d3
		cf = 1
		goto ad
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fB == 1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fB | 1
	ce = c + 24
	bG = d3
	cf = 0
ad:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fD = (fy + cd) & int32(int64(fx<<(uint(32-lE)%32))^int64(fx))
	aZ = fC + fD<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if fC != 0 {
		goto cu
	}
	fE = 0
cv:
	fF = aZ + fE<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fG == 0 {
		cm = ce
		goto G
	}
	if fG&-2 != A {
		goto H
	}
	fH = c + 24
	t = *(*int32)(unsafe.Add(a, uint32(fF)))
	if t == f {
		cm = fH
		goto G
	}
	fI = 0
	if base.B2i32(f == fI)|base.B2i32(t == fI) != 0 {
		goto H
	}
	an = 0
	fJ = t & -1048576
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == an {
		goto cw
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(t-8)))
	fL = lJ & 3
cx:
	if fL != 0 {
		goto ae
	}
	lK = *(*int32)(unsafe.Add(a, uint32(t)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+4)))
	if lL&16 == 0 {
		goto ae
	}
	lM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jT = *(*int64)(unsafe.Add(a, uint32(lM-8)))
	if 1 < uint64(jT) {
		jU = jT
		goto af
	}
	cl = 0
ag:
	if cl == 0 {
		goto H
	}
	pk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	lR = Fn1423(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	if lR == 0 {
		goto b6
	}
	pl = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if pk == pl {
		cm = fH
		goto G
	}
H:
	fy = fD
	cc = aZ
	cd = cd + 1
	fz = cf
	d3 = bG
	goto cs
bd:
	ff = 0
	if base.B2i32(f == ff)|base.B2i32(s == ff) != 0 {
		goto t
	}
	ak = 0
	fg = s & -1048576
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fh == ak {
		goto cy
	}
	lv = *(*int32)(unsafe.Add(a, uint32(s-8)))
	fi = lv & 3
cz:
	if fi != 0 {
		goto ah
	}
	lw = *(*int32)(unsafe.Add(a, uint32(s)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw)+4)))
	if lx&16 == 0 {
		goto ah
	}
	ly = *(*int32)(unsafe.Add(a, uint32(s)+8))
	jR = *(*int64)(unsafe.Add(a, uint32(ly-8)))
	if 1 < uint64(jR) {
		jS = jR
		goto ai
	}
	cb = 0
aj:
	if cb == 0 {
		goto t
	}
	pe = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	lD = Fn1423(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	if lD == 0 {
		goto b7
	}
	pf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if pe != pf {
		goto t
	}
	goto be
m:
	cb = am
	goto aj
ai:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = jS
	am = 1
	goto m
ah:
	if fh != 0 {
		goto cA
	}
	fj = fg + 32
cB:
	b6 = *(*int32)(unsafe.Add(a, uint32(fj)))
	lA = *(*int32)(unsafe.Add(a, uint32(b6)+1724))
	if lA == 0 {
		goto cC
	}
	al = *(*int32)(unsafe.Add(a, uint32(b6)+1720))
	fk = -2
	fl = s * -480352335
	if uint32(fl) <= 1 {
		goto cD
	}
	aW = fl & fk
cE:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1712)))
	aX = int32(uint32(aW) >> (uint(fm) % 32))
	b7 = *(*int32)(unsafe.Add(a, uint32(al+aX<<2)))
	if b7 == 0 {
		am = ak
		goto m
	}
	fn = 32 - fm
	if al != 0 {
		goto cF
	}
	fo = 0
cG:
	b8 = al + fo<<2
	if aW == b7&-2 {
		goto cH
	}
cI:
	fp = -1
	fq = int32(int64(fp<<(uint(fn)%32)) ^ int64(fp))
	fr = fq & (aX + 1)
	fs = *(*int32)(unsafe.Add(a, uint32(al+fr<<2)))
	if fs == 0 {
		am = ak
		goto m
	}
	aY = fr
	b9 = fs
	ca = 2
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == b9&-2 {
		goto cK
	}
cL:
	ft = (aY + ca) & fq
	fu = *(*int32)(unsafe.Add(a, uint32(al+ft<<2)))
	if fu != 0 {
		aY = ft
		b9 = fu
		ca = ca + 1
		goto cJ
	}
	am = ak
	goto m
cy:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt<<2)+uint32(_consts[6])))
	fi = lu
	goto cz
cA:
	lz = *(*int32)(unsafe.Add(a, uint32(s-8)))
	fj = lz & -4
	goto cB
cC:
	cb = 0
	goto aj
cD:
	aW = fk
	goto cE
cF:
	fo = int32(1) << (uint(fn) % 32)
	goto cG
ak:
	if uint32(fw) < 2 {
		am = ak
		goto m
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b8+fv<<4)+8))
	jS = pd
	goto ai
cH:
	lB = *(*int32)(unsafe.Add(a, uint32(b8+aX<<4)))
	if lB == s {
		fv = aX
		fw = b7
		goto ak
	}
	goto cI
cK:
	lC = *(*int32)(unsafe.Add(a, uint32(b8+aY<<4)))
	if lC == s {
		fv = aY
		fw = b9
		goto ak
	}
	goto cL
cM:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG
	pm = *(*int64)(unsafe.Add(a, uint32(cm)))
	aJ = pm
	goto S
ct:
	pi = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ce = fA
	bG = pi
	cf = 1
	goto ad
cu:
	fE = int32(1) << (uint(32-lG) % 32)
	goto cv
G:
	goto cM
n:
	cl = ap
	goto ag
af:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = jU
	ap = 1
	goto n
ae:
	if fK != 0 {
		goto cN
	}
	fM = fJ + 32
cO:
	cg = *(*int32)(unsafe.Add(a, uint32(fM)))
	lO = *(*int32)(unsafe.Add(a, uint32(cg)+1724))
	if lO == 0 {
		goto cP
	}
	ao = *(*int32)(unsafe.Add(a, uint32(cg)+1720))
	fN = -2
	fO = t * -480352335
	if uint32(fO) <= 1 {
		goto cQ
	}
	a0 = fO & fN
cR:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+1712)))
	a1 = int32(uint32(a0) >> (uint(fP) % 32))
	ch = *(*int32)(unsafe.Add(a, uint32(ao+a1<<2)))
	if ch == 0 {
		ap = an
		goto n
	}
	fQ = 32 - fP
	if ao != 0 {
		goto cS
	}
	fR = 0
cT:
	ci = ao + fR<<2
	if a0 == ch&-2 {
		goto cU
	}
cV:
	fS = -1
	fT = int32(int64(fS<<(uint(fQ)%32)) ^ int64(fS))
	fU = fT & (a1 + 1)
	fV = *(*int32)(unsafe.Add(a, uint32(ao+fU<<2)))
	if fV == 0 {
		ap = an
		goto n
	}
	a2 = fU
	cj = fV
	ck = 2
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == cj&-2 {
		goto cX
	}
cY:
	fW = (a2 + ck) & fT
	fX = *(*int32)(unsafe.Add(a, uint32(ao+fW<<2)))
	if fX != 0 {
		a2 = fW
		cj = fX
		ck = ck + 1
		goto cW
	}
	ap = an
	goto n
cw:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH<<2)+uint32(_consts[6])))
	fL = lI
	goto cx
cN:
	lN = *(*int32)(unsafe.Add(a, uint32(t-8)))
	fM = lN & -4
	goto cO
cP:
	cl = 0
	goto ag
cQ:
	a0 = fN
	goto cR
cS:
	fR = int32(1) << (uint(fQ) % 32)
	goto cT
al:
	if uint32(fZ) < 2 {
		ap = an
		goto n
	}
	pj = *(*int64)(unsafe.Add(a, uint32(ci+fY<<4)+8))
	jU = pj
	goto af
cU:
	lP = *(*int32)(unsafe.Add(a, uint32(ci+a1<<4)))
	if lP == t {
		fY = a1
		fZ = ch
		goto al
	}
	goto cV
cX:
	lQ = *(*int32)(unsafe.Add(a, uint32(ci+a2<<4)))
	if lQ == t {
		fY = a2
		fZ = cj
		goto al
	}
	goto cY
bf:
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+20)) = uint8(lV)
	bb = N
	aw = aq
	bc = A
	goto u
bg:
	*(*int32)(unsafe.Add(a, uint32(co))) = 1
	cp = *(*int32)(unsafe.Add(a, uint32(cn)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if f1 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f1&-1048576)))
	if ar == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cp
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+273)))
	if l6 != 1 {
		goto x
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(ar)+156))
	if cp == l7 {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn1413(m, ar+128, X+8)
	a = m.M
	b = m.StepsLeft
x:
	l8 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = l8 + 1
	goto l
cZ:
	*(*int32)(unsafe.Add(a, uint32(ar)+156)) = 0
	goto x
bh:
	*(*int32)(unsafe.Add(a, uint32(as)+156)) = 0
	goto l
bi:
	a3 = int32(1) << (uint(32-mc) % 32)
	goto bj
bk:
	m.StepsLeft = b - 1
	mg = Fn1423(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	if mg == 0 {
		gM = aU
		goto Q
	}
	f4 = -2
	pn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	f5 = base.I32_wrap_i64(pn) * -1640531527
	if uint32(f5) <= 1 {
		goto c0
	}
	f6 = f5 & f4
c1:
	Y = f6
	goto bl
c0:
	f6 = f4
	goto c1
bm:
	po = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bI = po
	goto F
bn:
	ge = c + 12
	mh = m.G0
	Z = mh - 16
	m.G0 = Z
	cr = *(*int32)(unsafe.Add(a, uint32(gc)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if cr == gf {
		goto c2
	}
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(gf == a5) != 0 {
		a6 = a5
		goto I
	}
	m.StepsLeft = b - 1
	mi = Fn1424(m, cr, Z)
	a = m.M
	b = m.StepsLeft
	if mi == 0 {
		a6 = a5
		goto I
	}
	pp = *(*int64)(unsafe.Add(a, uint32(Z)))
	mj = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.StepsLeft = b - 1
	mk = Fn1423(m, mj, Z+8)
	a = m.M
	b = m.StepsLeft
	if mk == 0 {
		goto c3
	}
	pq = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	a6 = base.B2i32(pp == pq)
I:
	m.G0 = Z + 16
	if a6 != 0 {
		goto b5
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	gg = 32 - ml
	goto bo
c3:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	a6 = 1
	goto I
c4:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	pw = *(*int64)(unsafe.Add(a, uint32(cC)))
	bI = pw
	goto F
bq:
	ps = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cu = gl
	bH = ps
	cv = 1
	goto V
br:
	gq = int32(1) << (uint(32-mm) % 32)
	goto bs
z:
	goto c4
o:
	cB = av
	goto Y
X:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = jW
	av = 1
	goto o
W:
	if gw != 0 {
		goto c5
	}
	gy = gv + 32
c6:
	cw = *(*int32)(unsafe.Add(a, uint32(gy)))
	mu = *(*int32)(unsafe.Add(a, uint32(cw)+1724))
	if mu == 0 {
		goto c7
	}
	au = *(*int32)(unsafe.Add(a, uint32(cw)+1720))
	gz = -2
	gA = u * -480352335
	if uint32(gA) <= 1 {
		goto c8
	}
	a8 = gA & gz
c9:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+1712)))
	a9 = int32(uint32(a8) >> (uint(gB) % 32))
	cx = *(*int32)(unsafe.Add(a, uint32(au+a9<<2)))
	if cx == 0 {
		av = at
		goto o
	}
	gC = 32 - gB
	if au != 0 {
		goto da
	}
	gD = 0
db:
	cy = au + gD<<2
	if a8 == cx&-2 {
		goto dc
	}
dd:
	gE = -1
	gF = int32(int64(gE<<(uint(gC)%32)) ^ int64(gE))
	gG = gF & (a9 + 1)
	gH = *(*int32)(unsafe.Add(a, uint32(au+gG<<2)))
	if gH == 0 {
		av = at
		goto o
	}
	ba = gG
	cz = gH
	cA = 2
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == cz&-2 {
		goto df
	}
dg:
	gI = (ba + cA) & gF
	gJ = *(*int32)(unsafe.Add(a, uint32(au+gI<<2)))
	if gJ != 0 {
		ba = gI
		cz = gJ
		cA = cA + 1
		goto de
	}
	av = at
	goto o
bt:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn<<2)+uint32(_consts[6])))
	gx = mo
	goto bu
c5:
	mt = *(*int32)(unsafe.Add(a, uint32(u-8)))
	gy = mt & -4
	goto c6
c7:
	cB = 0
	goto Y
c8:
	a8 = gz
	goto c9
da:
	gD = int32(1) << (uint(gC) % 32)
	goto db
am:
	if uint32(gL) < 2 {
		av = at
		goto o
	}
	pt = *(*int64)(unsafe.Add(a, uint32(cy+gK<<4)+8))
	jW = pt
	goto X
dc:
	mv = *(*int32)(unsafe.Add(a, uint32(cy+a9<<4)))
	if mv == u {
		gK = a9
		gL = cx
		goto am
	}
	goto dd
df:
	mw = *(*int32)(unsafe.Add(a, uint32(cy+ba<<4)))
	if mw == u {
		gK = ba
		gL = cz
		goto am
	}
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	mG = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	cP = mG
	gS = gR << 2
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cP)))
	if uint32(gQ-mH) <= 1048575 {
		goto w
	}
	gT = 4
	gU = gS - gT
	if gU != 0 {
		cP = cP + gT
		gS = gU
		goto di
	}
	goto b0
b1:
	mI = *(*int32)(unsafe.Add(a, uint32(bh)+80))
	cQ = mI
	gW = gV << 2
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(gQ-mJ) <= 1048575 {
		goto w
	}
	gX = 4
	gY = gW - gX
	if gY != 0 {
		cQ = cQ + gX
		gW = gY
		goto dj
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	mL = Fn1535(m, ab, aa+156)
	a = m.M
	b = m.StepsLeft
	if mL == 0 {
		goto dh
	}
	goto b4
bH:
	g0 = 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	m.StepsLeft = b - 1
	mQ = Fn1728(m, gZ, g0<<(uint(32-mP)%32), g0)
	a = m.M
	b = m.StepsLeft
	if mQ == 2 {
		bn = cS
		goto D
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	g2 = 32 - g1
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	g4 = int32(uint32(r) >> (uint(g1) % 32))
	g5 = 2
	bi = g3 + g4<<(uint(g5)%32)
	g6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(g6) < uint32(g5) {
		goto dk
	}
	g8 = -1
	cT = 1
	g9 = bi
	ha = g4
	hb = g6
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb | cU
	hc = *(*int32)(unsafe.Add(a, uint32(g)+184))
	cV = int32(int64(g8<<(uint(g2)%32))^int64(g8)) & (cT + ha)
	cW = hc + cV<<2
	hd = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(cU) < uint32(hd) {
		cT = cT + cU
		g9 = cW
		ha = cV
		hb = hd
		goto dl
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	he = 2
	B = hc + int32(1)<<(uint(32-mR)%32)<<(uint(he)%32) + cV<<(uint(he)%32)
	O = cW
	P = r
	goto g
dk:
	if g3 != 0 {
		goto dm
	}
	g7 = 0
dn:
	B = bi + g7<<2
	O = bi
	P = r
	goto g
dm:
	g7 = int32(1) << (uint(g2) % 32)
	goto dn
bI:
	mT = *(*int32)(unsafe.Add(a, uint32(g)+192))
	hf = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = mT - hf
	B = ax
	O = ac
	P = r | hf
	goto g
bJ:
	cX = hi
	goto bK
bN:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	hn = 32 - hm
	ho = *(*int32)(unsafe.Add(a, uint32(g)+184))
	hp = int32(uint32(r) >> (uint(hm) % 32))
	hq = 2
	bj = ho + hp<<(uint(hq)%32)
	hr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(hr) < uint32(hq) {
		goto do
	}
	ht = -1
	cY = 1
	hu = bj
	hv = hp
	hw = hr
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw | cZ
	hx = *(*int32)(unsafe.Add(a, uint32(g)+184))
	c0 = int32(int64(ht<<(uint(hn)%32))^int64(ht)) & (cY + hv)
	c1 = hx + c0<<2
	hy = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uint32(cZ) < uint32(hy) {
		cY = cY + cZ
		hu = c1
		hv = c0
		hw = hy
		goto dp
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	hz = 2
	B = hx + int32(1)<<(uint(32-mY)%32)<<(uint(hz)%32) + c0<<(uint(hz)%32)
	O = c1
	P = r
	goto g
bL:
	hk = hj << (uint(hh) % 32)
	goto bM
do:
	if ho != 0 {
		goto dq
	}
	hs = 0
dr:
	B = bj + hs<<2
	O = bj
	P = r
	goto g
dq:
	hs = int32(1) << (uint(hn) % 32)
	goto dr
bO:
	hA = c2 & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(hA)))
	if ay == 0 {
		goto d
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+273)))
	hB = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hB
	if mZ != 1 {
		goto d
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	if hB == m0 {
		goto ds
	}
	x = ay + 128
	m1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if m1 == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hC = -2
	c3 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	hD = c3 * -480352335
	if uint32(hD) <= 1 {
		goto dt
	}
	bk = hD & hC
du:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	hF = int32(uint32(bk) >> (uint(hE) % 32))
	hG = hF << 2
	hH = az + hG
	c4 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if c4 == 0 {
		goto d
	}
	hI = 32 - hE
	if az != 0 {
		goto dv
	}
	hJ = 0
dw:
	hK = az + hJ<<2
	if bk == c4&-2 {
		goto dx
	}
dy:
	hL = -1
	hM = int32(int64(hL<<(uint(hI)%32)) ^ int64(hL))
	hN = hM & (hF + 1)
	hO = az + hN<<2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP == 0 {
		goto d
	}
	c5 = 2
	c6 = hP
	c7 = hN
	hQ = hO
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == c6&-2 {
		goto dA
	}
dB:
	hR = (c5 + c7) & hM
	hS = az + hR<<2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if hT != 0 {
		c5 = c5 + 1
		c6 = hT
		c7 = hR
		hQ = hS
		goto dz
	}
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = c2
	ad = *(*int32)(unsafe.Add(a, uint32(hA)))
	if ad == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	ae = ad + 128
	hX = c + 40
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+273)))
	if m9 != 1 {
		goto y
	}
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+256))
	hZ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if hZ != 0 {
		goto dC
	}
dD:
	h3 = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	if h3 != 0 {
		goto dE
	}
dF:
	ne = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if ne != 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 0
	ng = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(nh) < uint32(ni) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3388(m, ad, 20)
	a = m.M
	b = m.StepsLeft
y:
	goto Z
ds:
	*(*int32)(unsafe.Add(a, uint32(ay)+156)) = 0
	goto d
dt:
	bk = hC
	goto du
dv:
	hJ = int32(1) << (uint(hI) % 32)
	goto dw
an:
	if uint32(c8) < 2 {
		goto d
	}
	if c8&1 != 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
dJ:
	m5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hV = 1
	hW = m5 - hV
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hW
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	m7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if m7 != 0 {
		goto dK
	}
	bl = 0
dL:
	if base.B2i32(uint32(bl) < 5)|base.B2i32(uint32(int32(uint32(bl)>>2)) < uint32(hW)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m8 = Fn1135(m, x, int32(uint32(bl)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
dx:
	m2 = *(*int32)(unsafe.Add(a, uint32(hG+hK)))
	if m2 == c3 {
		c8 = c4
		c9 = hH
		goto an
	}
	goto dy
dA:
	m3 = *(*int32)(unsafe.Add(a, uint32(hK+c7<<2)))
	if m3 == c3 {
		c8 = c6
		c9 = hQ
		goto an
	}
	goto dB
dI:
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = hU
	m4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = m4 + hU
	goto dJ
dK:
	bl = hV << (uint(32-m6) % 32)
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	na = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	da = na
	h0 = hZ << 2
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = *(*int32)(unsafe.Add(a, uint32(da)))
	if uint32(hY-nb) <= 1048575 {
		goto y
	}
	h1 = 4
	h2 = h0 - h1
	if h2 != 0 {
		da = da + h1
		h0 = h2
		goto dN
	}
	goto dD
dE:
	nc = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	db = nc
	h4 = h3 << 2
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(db)))
	if uint32(hY-nd) <= 1048575 {
		goto y
	}
	h5 = 4
	h6 = h4 - h5
	if h6 != 0 {
		db = db + h5
		h4 = h6
		goto dO
	}
	goto dF
dG:
	m.StepsLeft = b - 1
	nf = Fn1535(m, ae, ad+156)
	a = m.M
	b = m.StepsLeft
	if nf == 0 {
		goto dM
	}
	goto dH
bP:
	*(*int32)(unsafe.Add(a, uint32(aA)+156)) = 0
	goto b
bQ:
	bo = ia
	goto bR
bS:
	ii = int32(1) << (uint(ih) % 32)
	goto bT
ao:
	if uint32(dh) < 2 {
		goto b
	}
	if dh&1 != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
dQ:
	nq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	iu = 1
	iv = nq - iu
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = iv
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ns = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ns != 0 {
		goto dR
	}
	bp = 0
dS:
	if base.B2i32(uint32(bp) < 5)|base.B2i32(uint32(int32(uint32(bp)>>2)) < uint32(iv)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nt = Fn1135(m, y, int32(uint32(bp)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
bU:
	nn = *(*int32)(unsafe.Add(a, uint32(ie+ij)))
	if nn == dc {
		dh = dd
		di = ig
		goto ao
	}
	goto bV
bX:
	no = *(*int32)(unsafe.Add(a, uint32(ij+dg<<2)))
	if no == dc {
		dh = df
		di = ip
		goto ao
	}
	goto bY
dP:
	it = 1
	*(*int32)(unsafe.Add(a, uint32(di))) = it
	np = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = np + it
	goto dQ
dR:
	bp = iu << (uint(32-nr) % 32)
	goto dS
dT:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(e+44)))
	*(*int64)(unsafe.Add(a, uint32(bE+24))) = base.I64_extend_i32_u(jK) | -498216206336
	p = *(*int32)(unsafe.Add(a, uint32(jK&-1048576)))
	if p == 0 {
		goto p
	}
	jL = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if jL != bE {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if 2 <= uint32(bF) {
		goto dU
	}
	oY = *(*int32)(unsafe.Add(a, uint32(p)+196))
	jM = oY + bF
	if jM == 0 {
		goto J
	}
	d2 = jM
dV:
	jN = base.B2i32(bF != 0)
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = jN
	jO = 2
	if uint32(d2) <= uint32(jO) {
		goto dW
	}
	jP = d2
dX:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = jP - jN
dY:
	o4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o5
	m.StepsLeft = b - 1
	o6 = Fn6844(m, l0, dk, 1)
	a = m.M
	b = m.StepsLeft
	o7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	pa = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pa
	if o6 == 0 {
		aH = e
		aI = aK
		goto s
	}
	jQ = e
	goto aF
bF:
	nu = m.G0
	h = nu - 80
	m.G0 = h
	dk = e + 20
	nv = *(*int32)(unsafe.Add(a, uint32(dk)))
	jX = *(*int64)(unsafe.Add(a, uint32(nv+16)))
	if jX&-4294967296 == -523986010112 {
		goto ap
	}
	bq = base.I32_wrap_i64(jX)
	if bq == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = l0 + 16
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + 68
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = nw
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = bq
	dl = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	if dl == 0 {
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ny)+20))
	nz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if uint32(nz) <= uint32(iw) {
		goto f
	}
	ix = dl + 8
	if ix != 0 {
		goto dZ
	}
	dm = 4
d0:
	if dm != 0 {
		goto d1
	}
	iy = 4
d2:
	nA = *(*int32)(unsafe.Add(a, uint32(iw<<2+iy)))
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = nB
	iz = *(*int32)(unsafe.Add(a, uint32(nA&-8)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = iz
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 56
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = l0 + 20
	nC = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	iA = int32(uint32(nC)>>6) & 31
	if uint32(iA) <= 16 {
		goto d3
	}
	iB = 25
d4:
	m.StepsLeft = b - 1
	j = Fn1633(m, l0, iB&255, 1, h - -64, 0)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto d5
	}
d6:
	oN = *(*int32)(unsafe.Add(a, uint32(h)+56))
	oO = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(h)+68))
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oQ
	m.G0 = h + 80
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = j
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = jJ
	if j != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jJ
	goto bG
aq:
	goto f
d7:
	oR = m.G0
	L = oR - 1056
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 8579281
	d1 = L + 32
	m.StepsLeft = b - 1
	Fn3720(m, d1, 8452071, L+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	oS = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, oS, 8631474, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = d1
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	dm = ix
	goto d0
d1:
	iy = dm
	goto d2
d3:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[7]))))
	iB = nD
	goto d4
d5:
	iC = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(iC) | -498216206336
	k = *(*int32)(unsafe.Add(a, uint32(iC&-1048576)))
	if k == 0 {
		goto q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if iD != j {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if 3 <= uint32(aC) {
		goto d8
	}
	nF = *(*int32)(unsafe.Add(a, uint32(k)+196))
	iE = nF + aC
	if uint32(iE) < 2 {
		goto K
	}
	dn = iE
d9:
	iF = 2
	if uint32(iF) <= uint32(aC) {
		goto ea
	}
	do = aC
eb:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = do
	iG = 3
	if uint32(dn) <= uint32(iG) {
		goto ec
	}
	iH = dn
ed:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = iH - do
q:
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ+56)))
	br = *(*int32)(unsafe.Add(a, uint32(n0)+836))
	if br != 0 {
		goto ee
	}
	jY = -532575944704
ef:
	*(*int64)(unsafe.Add(a, uint32(j+16))) = jY
	if br == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(br&-1048576)))
	if o == 0 {
		goto h
	}
	iL = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if iL != j {
		goto eg
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(o)+192))
	switch n1 {
	case 0:
		goto eh
	case 1:
		goto ei
	default:
	}
eg:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if n4 != 1 {
		goto h
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if n5 != 0 {
		goto h
	}
	if iL != 0 {
		goto ej
	}
ek:
	*(*int64)(unsafe.Add(a, uint32(o)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = j
	n7 = *(*int32)(unsafe.Add(a, uint32(o)+172))
	n8 = *(*int32)(unsafe.Add(a, uint32(o)+184))
	if uint32(n7) < uint32(n8) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 21)
	a = m.M
	b = m.StepsLeft
h:
	iO = *(*int32)(unsafe.Add(a, uint32(h)+76))
	ds = *(*int32)(unsafe.Add(a, uint32(iO)+48))
	if ds == 0 {
		goto aq
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(iO)+52))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(oa)+20))
	ob = *(*int32)(unsafe.Add(a, uint32(ds)))
	if uint32(ob) <= uint32(iP) {
		goto aq
	}
	iQ = ds + 8
	if iQ != 0 {
		goto el
	}
	dt = 4
em:
	if dt != 0 {
		goto en
	}
	iR = 4
eo:
	oc = *(*int32)(unsafe.Add(a, uint32(iP<<2+iR)))
	aD = oc & -8
	iS = *(*int32)(unsafe.Add(a, uint32(aD)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	switch du - 1 {
	case 0:
		goto ep
	case 1, 2, 3, 6:
		goto eq
	case 4, 5:
		i2 = 16777216
		goto er
	case 7:
		goto es
	default:
	}
L:
	i2 = 0
er:
	m.StepsLeft = b - 1
	oe = Fn5666(m, h, du, iS, i2)
	a = m.M
	b = m.StepsLeft
	d = oe
et:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if i3 != oi {
		goto eu
	}
ev:
	*(*int64)(unsafe.Add(a, uint32(h))) = -523986010112
	aG = 1
	d5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j+24))) = d5
	if uint64(d5) < 18446743571198377984 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d5)&-1048576)))
	if l == 0 {
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if jF != j {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(aG) < uint32(ah) {
		goto ew
	}
	oH = *(*int32)(unsafe.Add(a, uint32(l)+196))
	jH = oH + ah
	if uint32(jH) < uint32(aG) {
		goto M
	}
	dY = 2
	dZ = jH
ex:
	if uint32(aG) < uint32(ah) {
		goto ey
	}
	d0 = ah
ez:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = d0
	if uint32(dY) < uint32(dZ) {
		goto eA
	}
	jI = dY
eB:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = jI - d0
eC:
	goto d6
K:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if nG != 1 {
		goto q
	}
	nH = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if nH != 0 {
		goto q
	}
	if iD != 0 {
		goto eD
	}
eE:
	*(*int64)(unsafe.Add(a, uint32(k)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = j
	nJ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	nK = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(nJ) < uint32(nK) {
		goto q
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+272)))
	if nL == 0 {
		goto eF
	}
eG:
	C = *(*int32)(unsafe.Add(a, uint32(k)+256))
	iJ = *(*int32)(unsafe.Add(a, uint32(C)+144))
	nO = *(*int32)(unsafe.Add(a, uint32(iJ)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+968))
	if nP == 3 {
		goto ar
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(C)+204))
	if nQ != 99 {
		goto ar
	}
	nR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C)+208)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dp = nS - 1
	iK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(iK) <= uint32(dp) {
		goto eH
	}
	nT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(nT+dp<<2)))
	*(*int32)(unsafe.Add(a, uint32(C)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(C))) = nU - -1048576
	nV = *(*int32)(unsafe.Add(a, uint32(iJ)))
	dq = *(*int32)(unsafe.Add(a, uint32(nV)+68))
	nW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dq)+1260)), base.Ui32(int32(1))))
	nX = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dq)+1276)), uint32(nX))
	m.StepsLeft = b - 1
	Fn7353(m, dq)
	a = m.M
	b = m.StepsLeft
ar:
	goto q
d8:
	if aC != 3 {
		goto K
	}
	nE = *(*int32)(unsafe.Add(a, uint32(k)+196))
	dn = nE + 3
	goto d9
ea:
	do = iF
	goto eb
ec:
	iH = iG
	goto ed
eD:
	m.StepsLeft = b - 1
	nI = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if nI == 0 {
		goto d7
	}
	goto eE
eF:
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+272)) = uint8(iI)
	nM = *(*int32)(unsafe.Add(a, uint32(k)+252))
	nN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nM)+2284)), base.Ui32(iI)))
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn10874(m, dp, iK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	jY = base.I64_extend_i32_u(br) | -498216206336
	goto ef
eI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	iM = 1
	if uint32(dr) <= uint32(iM) {
		goto eJ
	}
	iN = dr
eK:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = iN
	goto h
eh:
	n3 = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dr = n3
	goto as
ei:
	n2 = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dr = n2 + 1
	goto as
eJ:
	iN = iM
	goto eK
ej:
	m.StepsLeft = b - 1
	n6 = Fn1126(m, o+160, o+188)
	a = m.M
	b = m.StepsLeft
	if n6 == 0 {
		goto eI
	}
	goto ek
el:
	dt = iQ
	goto em
en:
	iR = dt
	goto eo
N:
	of = *(*int32)(unsafe.Add(a, uint32(dv)))
	og = *(*int32)(unsafe.Add(a, uint32(of)+4))
	m.StepsLeft = b - 1
	oh = Fn5666(m, h, du, iS, og)
	a = m.M
	b = m.StepsLeft
	d = oh
	goto et
ep:
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+4)))
	if od != 0 {
		goto L
	}
	dv = i1
	goto N
es:
	iX = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if iX != 0 {
		goto eL
	}
eM:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if iT != 0 {
		goto eN
	}
eO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	dv = bs
	goto N
eN:
	bs = iT
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if uint32(iU) <= 14 {
		goto eR
	}
eS:
	iW = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if iW != 0 {
		bs = iW
		goto eQ
	}
	goto eO
eR:
	iV = int32(1) << (uint(iU) % 32)
	if iV&19871 != 0 {
		goto eP
	}
	if iV&12384 != 0 {
		goto L
	}
	goto eS
eT:
	dv = bt
	goto N
eL:
	bt = iX
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+4)))
	if uint32(iY) <= 14 {
		goto eV
	}
eW:
	i0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if i0 != 0 {
		bt = i0
		goto eU
	}
	goto eM
eV:
	iZ = int32(1) << (uint(iY) % 32)
	if iZ&19871 != 0 {
		goto eT
	}
	if iZ&12384 != 0 {
		goto L
	}
	goto eW
eu:
	D = i3
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if K&7 == 0 {
		E = K
		goto r
	}
	oj = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(D) < uint32(oj) {
		E = K
		goto r
	}
	ok = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(ok+D<<2))))
	if ol&1 == 0 {
		E = K
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if K&8 != 0 {
		goto eY
	}
	i4 = 1
eZ:
	om = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(D) < uint32(om) {
		dx = i4
		goto at
	}
	on = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(D) < uint32(on) {
		E = K
		goto r
	}
	oo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(D) < uint32(oo) {
		goto au
	}
	if K&32 != 0 {
		goto e0
	}
	i5 = 4
e1:
	op = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(D) < uint32(op) {
		dx = i5
		goto at
	}
	oq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(D) < uint32(oq) {
		goto au
	}
	or = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(D) < uint32(or) {
		goto e2
	}
	i6 = 8
e3:
	dx = i6
at:
	if 2 < uint32(dx-3) {
		E = K
		goto r
	}
au:
	os = *(*int32)(unsafe.Add(a, uint32(j)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+4))
	i7 = int32(uint32(ot)>>6) & 31
	if uint32(dw) < uint32(i7) {
		goto e4
	}
	ou = *(*int32)(unsafe.Add(a, uint32(j)+8))
	i8 = ou + (dw-i7)<<3
e5:
	*(*int64)(unsafe.Add(a, uint32(i8))) = -506806140928
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	E = ov
r:
	if E&7 == 0 {
		goto e6
	}
	i9 = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(E&1 == i9)|base.B2i32(uint32(ja) <= uint32(af)) == i9 {
		goto e7
	}
e8:
	oz = *(*int32)(unsafe.Add(a, uint32(d)+52))
	jb = *(*int32)(unsafe.Add(a, uint32(oz+af<<2)))
	if jb&1 != 0 {
		goto e9
	}
	jc = 0
	if base.B2i32(E&2 == jc)|(base.B2i32(E&8 == jc)|base.B2i32(uint32(jb) < 4))&base.B2i32(uint32(af) < uint32(ja)) != 0 {
		bu = af
		goto O
	}
	oB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = oB + 1
	bu = af
O:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bu + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aE&16 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q == Q {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aE&7 == 0 {
		goto fa
	}
	je = aE & 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE&2 == 0 {
		goto fb
	}
	jq = aE & 8
	dH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if je != 0 {
		goto fc
	}
	if jq != 0 {
		goto fd
	}
	dT = q
	dU = ag + q<<2
	bC = dH
	bD = aF
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 3 < uint32(jB) {
		goto a
	}
	if jB&1 != 0 {
		goto ff
	}
	if uint32(dT) < uint32(bv) {
		dV = bC
		dW = bD
		goto av
	}
	jD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jD
	dV = jD
	dW = bD
av:
	dX = dT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dX
	if dX != Q {
		dT = dX
		dU = dU + 4
		bC = dV
		bD = dW
		goto fe
	}
a:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if jE != oF {
		D = jE
		goto eX
	}
	goto ev
eY:
	i4 = 3
	goto eZ
e0:
	i5 = 6
	goto e1
e2:
	i6 = 7
	goto e3
e4:
	i8 = j + 16 + dw<<3
	goto e5
e6:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bu = ow
	goto O
e7:
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	oy = ox + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(oy)
	goto e8
e9:
	oA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oA + 1
	bu = af
	goto O
fa:
	jd = q
	dy = ag + q<<2
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 3 < uint32(oC) {
		goto a
	}
	dz = jd + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dz
	if dz != Q {
		jd = dz
		dy = dy + 4
		goto fg
	}
	goto a
fb:
	if je != 0 {
		goto fh
	}
	jm = q
	dE = ag + q<<2
	dF = aF
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 3 < uint32(jn) {
		goto a
	}
	if jn&1 != 0 {
		goto fj
	}
	jp = dF
fk:
	dG = jm + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dG
	if dG != Q {
		jm = dG
		dE = dE + 4
		dF = jp
		goto fi
	}
	goto a
fh:
	dA = q
	bw = ag + q<<2
	dB = aF
	dC = jf
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 3 < uint32(jg) {
		goto a
	}
	if uint32(dA) < uint32(bv) {
		goto fm
	}
	ji = dC
	jj = jg
fn:
	if jj&1 != 0 {
		goto fo
	}
	jl = dB
fp:
	dD = dA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dD
	if dD != Q {
		dA = dD
		bw = bw + 4
		dB = jl
		dC = ji
		goto fl
	}
	goto a
fm:
	jh = dC + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(jh)
	oD = *(*int32)(unsafe.Add(a, uint32(bw)))
	ji = jh
	jj = oD
	goto fn
fo:
	jk = dB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jk
	jl = jk
	goto fp
fj:
	jo = dF + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jo
	jp = jo
	goto fk
fc:
	dI = q
	bx = ag + q<<2
	by = dH
	bz = aF
	dJ = jf
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 3 < uint32(jr) {
		goto a
	}
	js = base.B2i32(uint32(bv) <= uint32(dI))
	if js == 0 {
		goto fr
	}
	ju = dJ
	dK = jr
fs:
	if dK&1 != 0 {
		goto ft
	}
	jw = 0
	if base.B2i32(js == jw)&(base.B2i32(jq == jw)|base.B2i32(uint32(dK) < 4)) != 0 {
		dL = by
		dM = bz
		goto aw
	}
	jx = by + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jx
	dL = jx
	dM = bz
aw:
	dN = dI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dN
	if dN != Q {
		dI = dN
		bx = bx + 4
		by = dL
		bz = dM
		dJ = ju
		goto fq
	}
	goto a
fr:
	jt = dJ + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(jt)
	oE = *(*int32)(unsafe.Add(a, uint32(bx)))
	ju = jt
	dK = oE
	goto fs
ft:
	jv = bz + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jv
	dL = by
	dM = jv
	goto aw
fd:
	dO = q
	dP = ag + q<<2
	bA = dH
	bB = aF
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 3 < uint32(jy) {
		goto a
	}
	if jy&1 != 0 {
		goto fv
	}
	if uint32(dO) < uint32(bv) {
		dQ = bA
		dR = bB
		goto ax
	}
	jA = bA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jA
	dQ = jA
	dR = bB
ax:
	dS = dO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dS
	if dS != Q {
		dO = dS
		dP = dP + 4
		bA = dQ
		bB = dR
		goto fu
	}
	goto a
fv:
	jz = bB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jz
	dQ = bA
	dR = jz
	goto ax
ff:
	jC = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jC
	dV = bC
	dW = jC
	goto av
fw:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto eC
M:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if oI != 1 {
		goto i
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if oJ != 0 {
		goto i
	}
	if jF != 0 {
		goto fx
	}
fy:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = j
	oL = *(*int32)(unsafe.Add(a, uint32(l)+172))
	oM = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(oL) < uint32(oM) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto i
ew:
	jG = 2
	if uint32(jG) < uint32(ah) {
		goto M
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l)+196))
	dY = jG
	dZ = oG + ah
	goto ex
ey:
	d0 = aG
	goto ez
eA:
	jI = dZ
	goto eB
fx:
	m.StepsLeft = b - 1
	oK = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if oK == 0 {
		goto fw
	}
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto dY
J:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if oZ != 1 {
		goto p
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)))
	if o0 != 0 {
		goto p
	}
	if jL != 0 {
		goto fA
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(p)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = bE
	o2 = *(*int32)(unsafe.Add(a, uint32(p)+172))
	o3 = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(o2) < uint32(o3) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto p
dU:
	if bF != 2 {
		goto J
	}
	oX = *(*int32)(unsafe.Add(a, uint32(p)+196))
	d2 = oX + 2
	goto dV
dW:
	jP = jO
	goto dX
fA:
	m.StepsLeft = b - 1
	o1 = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		goto fz
	}
	goto ay
	goto ay
}
func Fn4260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, a9, as, at, gd, ge, cW, gf, cX, cY, cZ, c0, c1, aa, ab int32
	var gg, gh, c2, c3, au, av, gi, gj, gk, gl, gm, ba, ac, g, gn, gp int32
	var gq, c4, gr, c5, c6, c7, c8, c9, da, v, ad, db, dc, gs, dd, ae int32
	var I, aw, o, de, gt, gu, gv, df, bb, dg, dh, ax, ay, di, bc, az int32
	var gw, dj, bd, dk, be, bf, dl, dm, h, j, G, i, bg, dn, do, dp int32
	var bh, dq, dr, ds, w, gx, aA, gy, gz, aB, bi, bj, bk, gA, gB, bl int32
	var aC, bm, bn, dt, du, dv, dw, aD, J, x, gC, bo, gD, gE, dx, dy int32
	var dz, dA, dB, bp, K, L, gF, gG, dC, dD, N, O, gH, dE, dF, dG int32
	var dH, gI, gJ, gK, dI, bq, gL, gM, dJ, br, af, dK, P, aE, gN, bs int32
	var bt, gO, dL, dM, gP, gQ, ag, ah, H, bu, bv, bw, aF, dN, dO, dP int32
	var bx, dQ, dR, dS, y, gR, aG, gS, gT, aH, by, bz, bA, gU, gV, bB int32
	var aI, bC, bD, dT, dU, dV, bE, Q, R, gW, bF, gX, gY, dW, dX, dY int32
	var dZ, d0, gZ, g0, d1, bG, aJ, d2, aK, d3, aL, bH, g1, d4, d5, bI int32
	var aM, bJ, ai, d6, g2, d7, d8, bK, p, d9, ea, eb, z, bL, g3, aN int32
	var g4, g5, aO, bM, bN, bO, g6, g7, bP, aj, ec, ed, g8, g9, bQ, ee int32
	var ef, eg, ha, eh, hb, hc, S, ak, hd, he, ei, hf, ej, ek, el, em int32
	var hg, hh, en, bR, aP, eo, aQ, ep, bS, bT, hi, aR, eq, hj, hk, er int32
	var es, bU, q, et, eu, ev, A, bV, hl, aS, hm, hn, aT, bW, bX, bY int32
	var ho, hp, bZ, al, ew, ex, hq, hr, b0, ey, b1, ez, hs, eA, f, eB int32
	var ht, hu, hv, eC, eD, b2, aU, b3, b4, eE, eF, b5, eG, eH, eI, eJ int32
	var eK, eL, hw, eM, eN, b6, aV, b7, b8, eO, eP, b9, eQ, eR, eS, eT int32
	var eU, eV, hx, eW, eX, ca, aW, cb, cc, eY, eZ, cd, e0, e1, e2, e3 int32
	var e4, e5, hy, hz, hA, hB, hC, e6, hD, r, am, e7, e8, e9, fa, ce int32
	var aX, an, cf, cg, fb, fc, fd, fe, B, aY, aZ, hE, hF, hG, ff, fg int32
	var fh, hH, d, fi, s, T, U, ch, hI, hJ, fj, l, ci, fk, fl, cj int32
	var ck, cl, a0, fm, cm, cn, hK, fn, fo, fp, fq, co, hL, cp, cq, ao int32
	var ap, fr, fs, hM, cr, ft, hN, fu, cs, ct, fv, hO, cu, fw, cv, cw int32
	var cx, a1, fx, cy, cz, hP, fy, hQ, fz, hR, t, aq, fA, fB, fC, fD int32
	var cA, a2, ar, cB, cC, fE, fF, fG, fH, C, a3, a4, hS, hT, hU, fI int32
	var fJ, fK, hV, e, fL, fM, fN, fO, hW, u, V, W, cD, hX, hY, fP int32
	var n, cE, fQ, fR, cF, cG, cH, a5, fS, cI, cJ, X, D, Y, Z, fT int32
	var hZ, fU, cK, fV, h0, cL, fW, fX, cM, h1, fY, E, a6, cN, fZ, f0 int32
	var cO, cP, cQ, a7, f1, cR, cS, h2, f2, h3, h4, h5, h6, h7, f3, f4 int32
	var h8, h9, f5, f6, f7, ia, ib, a8, cT, cU, ic, id, ie, f8, f9, ga int32
	var gb, ig, ih, F, cV, ii int32
	var gc int64
	_, _ = gN, hL
	k = m.G0
	c = k + -64
	m.G0 = c
	switch l2 - 68 {
	case 0, 15, 19, 32, 47, 51:
		goto Y
	default:
	case 12, 44:
		goto Z
	}
	gQ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gQ)
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return
m:
	ih = m.G0
	F = ih - 1056
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8398187
	cV = F + 32
	m.StepsLeft = b - 1
	Fn3720(m, cV, 8452071, F+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	ii = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, ii, 8631474, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cV
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ic == 0 {
		goto aa
	}
ab:
	ig = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ig)
	goto h
ac:
	a8 = j
	cT = h
	cU = i
	goto r
a:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if h4 == 0 {
		goto ad
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ib)
	goto h
x:
	fz = 0
	hR = m.G0
	t = hR - 16
	m.G0 = t
	aq = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = fz
	fA = 25550928
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fA
	if f == fz {
		e = aq
		goto b
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fB == 0 {
		e = aq
		goto b
	}
	fC = fB
	fD = f
	cA = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = fC
	ar = fD + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a2-65)&255) < 26 {
		goto ag
	}
	cB = a2
ah:
	cC = cB & 255
	switch cC - 32 {
	case 0, 13:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto ai
	default:
	}
	if cC == 95 {
		goto y
	}
ai:
	if 4 < uint32((cB-9)&255) {
		goto aj
	}
y:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fE != 0 {
		a2 = fE
		ar = ar + 1
		goto af
	}
	fH = cA
ak:
	if fH < 2 {
		e = aq
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a4 = int32(uint32(a3) >> 1)
	if uint32(a3) <= 161 {
		goto al
	}
	if uint32(a3) <= 215 {
		goto am
	}
	if uint32(a3) <= 251 {
		goto an
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if a4 == 126 {
		goto ao
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	e = hV | (fJ<<16 | fK<<24 | fI<<8)
b:
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if fL != 25542640 {
		goto ap
	}
aq:
	m.G0 = t + 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	switch e {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 42, 43, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64:
		fN = 1
		goto ar
	default:
	case 65, 66, 67, 68, 69, 70, 71:
		goto as
	}
	fN = 0
ar:
	fO = fN
at:
	if fO == 0 {
		goto au
	}
	u = 0
	if e < u {
		n = u
		goto d
	}
	if uint32(e) < 76 {
		V = 3
		W = 0
		goto i
	}
	if uint32(e) < 4096 {
		n = u
		goto d
	}
	if uint32(e) < 4123 {
		goto av
	}
	if uint32(e) < 8192 {
		n = u
		goto d
	}
	if e == 8192 {
		goto aw
	}
	if uint32(e) < 12288 {
		n = u
		goto d
	}
	if e == 12288 {
		goto ax
	}
	if uint32(e) < 16384 {
		n = u
		goto d
	}
	if uint32(e) < 16398 {
		goto ay
	}
	if e&2147483646 != 28672 {
		n = u
		goto d
	}
	V = 251
	W = -28672
i:
	cD = *(*int32)(unsafe.Add(a, uint32((e+W)<<3+V<<2)+uint32(_consts[8])))
	hX = int32(*(*int8)(unsafe.Add(a, uint32(cD)+uint32(_consts[9]))))
	if hX <= u {
		n = u
		goto d
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[10]))))
	if hY != 0 {
		goto az
	}
	fP = 0
aA:
	n = fP
d:
	if n != 0 {
		goto aB
	}
aC:
	X = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	if e < D {
		E = D
		goto e
	}
	if uint32(e) < 76 {
		Y = 3
		Z = 0
		goto j
	}
	if uint32(e) < 4096 {
		E = D
		goto e
	}
	if uint32(e) < 4123 {
		goto aE
	}
	if uint32(e) < 8192 {
		E = D
		goto e
	}
	if e == 8192 {
		goto aF
	}
	if uint32(e) < 12288 {
		E = D
		goto e
	}
	if e == 12288 {
		goto aG
	}
	if uint32(e) < 16384 {
		E = D
		goto e
	}
	if uint32(e) < 16398 {
		goto aH
	}
	if e&2147483646 != 28672 {
		E = D
		goto e
	}
	Y = 251
	Z = -28672
j:
	if X < 0 {
		goto aI
	}
	fT = *(*int32)(unsafe.Add(a, uint32((e+Z)<<3+Y<<2)+uint32(_consts[8])))
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(fT)+uint32(_consts[9]))))
	if hZ <= X {
		E = D
		goto e
	}
	fU = fT + 25567233
	if X != 0 {
		goto aJ
	}
	cM = fU
aK:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if h1 != 0 {
		goto aL
	}
	fY = 0
aM:
	E = fY
e:
	a6 = E
aN:
	if a6 == 0 {
		goto aO
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(cN == 0)|base.B2i32(cN != fZ) != 0 {
		cR = cN
		cS = fZ
		goto z
	}
	f0 = 1
	cO = f + f0
	cP = a6 + f0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if a7 == 0 {
		cR = a7
		cS = cQ
		goto z
	}
	f1 = 1
	if a7 == cQ {
		cO = cO + f1
		cP = cP + f1
		goto aP
	}
	cR = a7
	cS = cQ
z:
	if cR-cS != 0 {
		X = X + 1
		goto aD
	}
aQ:
	if base.B2i32(l2 != 80)|base.B2i32(6 < uint32(e-65)) == 0 {
		goto aR
	}
	if base.I32_extend8_s(fM) < 0 {
		goto aS
	}
	if l2 == 80 {
		goto aT
	}
	f2 = 8541563
aU:
	m.StepsLeft = b - 1
	Fn4251(m, k+-58, e, f2)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	hQ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hQ)
	goto a
n:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if S < ak {
		goto aV
	}
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ak + 1
s:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aR) < uint32(eq) {
		goto aW
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+24))
	es = aR - er
	bU = es + 1
	if bU < 0 {
		goto n
	}
	q = k + -24
	et = eq - er
	eu = et << 1
	if uint32(bU) < uint32(eu) {
		goto aX
	}
	ev = bU
aY:
	if 1073741823 <= uint32(et) {
		goto aZ
	}
	A = ev
a0:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bV
	if A == bV {
		al = bV
		goto B
	}
	if A < 0 {
		goto a1
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dm)))
	aS = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if uint32(hm) < uint32(A) {
		goto a2
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bX = (0-bW)&7 + bW
	bY = bX + A
	ho = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(uint32(ho) < uint32(bY))|base.B2i32(uint32(bY) < uint32(bW)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bY
	if bX != 0 {
		al = bX
		goto B
	}
C:
	m.StepsLeft = b - 1
	hp = Fn2611(m, aS, A)
	a = m.M
	b = m.StepsLeft
	bZ = hp
a3:
	if bZ == 0 {
		goto a4
	}
	al = bZ
B:
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	ew = es + al
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A + al
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = hr + (b0 - ey)
	ez = ey - b0
	if ez != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b1
	hs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hs
	eA = ex
	f = b1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eA + 1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eB == ht {
		goto a8
	}
	e6 = 0
	hD = m.G0
	r = hD - 16
	m.G0 = r
	am = -1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	e7 = 25550928
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e7
	if f == e6 {
		d = am
		goto c
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e8 == 0 {
		d = am
		goto c
	}
	e9 = e8
	fa = f
	ce = 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = e9
	an = fa + 1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aX-65)&255) < 26 {
		goto bb
	}
	cf = aX
bc:
	cg = cf & 255
	switch cg - 32 {
	case 0, 13:
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto bd
	default:
	}
	if cg == 95 {
		goto D
	}
bd:
	if 4 < uint32((cf-9)&255) {
		goto be
	}
D:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fb != 0 {
		aX = fb
		an = an + 1
		goto ba
	}
	fe = ce
bf:
	if fe < 2 {
		d = am
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aZ = int32(uint32(aY) >> 1)
	if uint32(aY) <= 161 {
		goto bg
	}
	if uint32(aY) <= 215 {
		goto bh
	}
	if uint32(aY) <= 251 {
		goto bi
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if aZ == 126 {
		goto bj
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	d = hH | (fg<<16 | fh<<24 | ff<<8)
c:
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if fi != 25542640 {
		goto bk
	}
bl:
	m.G0 = r + 16
	s = 0
	if d < s {
		l = s
		goto g
	}
	if uint32(d) < 76 {
		T = 3
		U = 0
		goto k
	}
	if uint32(d) < 4096 {
		l = s
		goto g
	}
	if uint32(d) < 4123 {
		goto bm
	}
	if uint32(d) < 8192 {
		l = s
		goto g
	}
	if d == 8192 {
		goto bn
	}
	if uint32(d) < 12288 {
		l = s
		goto g
	}
	if d == 12288 {
		goto bo
	}
	if uint32(d) < 16384 {
		l = s
		goto g
	}
	if uint32(d) < 16398 {
		goto bp
	}
	if d&2147483646 != 28672 {
		l = s
		goto g
	}
	T = 251
	U = -28672
k:
	ch = *(*int32)(unsafe.Add(a, uint32((d+U)<<3+T<<2)+uint32(_consts[8])))
	hI = int32(*(*int8)(unsafe.Add(a, uint32(ch)+uint32(_consts[9]))))
	if hI <= s {
		l = s
		goto g
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[10]))))
	if hJ != 0 {
		goto bq
	}
	fj = 0
br:
	l = fj
g:
	if l != 0 {
		goto bs
	}
bt:
	if d < 0 {
		goto f
	}
	hK = base.B2i32(16397 < uint32(d))
	if 16397 < uint32(d) {
		goto bu
	}
	fn = 221
bv:
	if 16397 < uint32(d) {
		goto bw
	}
	fo = -16384
bx:
	fp = 0
	fq = fp
	co = 2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < 76 {
		ao = 0
		ap = 3
		goto o
	}
	if uint32(d) < 4096 {
		goto f
	}
	if uint32(d) < 4123 {
		goto bz
	}
	if uint32(d) < 8192 {
		goto f
	}
	if d == 8192 {
		goto bA
	}
	if uint32(d) < 12288 {
		goto f
	}
	hL = base.B2i32(d == 12288)
	if d == 12288 {
		goto bB
	}
	cp = fn
bC:
	if d == 12288 {
		goto bD
	}
	cq = fo
bE:
	if d == 12288 {
		ao = cq
		ap = cp
		goto o
	}
	if base.B2i32(hK&base.B2i32(d&2147483646 != 28672)|base.B2i32(uint32(d) < 16384) == fp) == 0 {
		goto f
	}
	ao = cq
	ap = cp
o:
	fr = fq + 1
	fs = *(*int32)(unsafe.Add(a, uint32((d+ao)<<3+ap<<2)+uint32(_consts[8])))
	hM = int32(*(*int8)(unsafe.Add(a, uint32(fs)+uint32(_consts[9]))))
	if hM <= fr {
		goto f
	}
	cr = fs + 25567233
	ft = co
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hN = Fn1018(m, cr)
	a = m.M
	b = m.StepsLeft
	fu = hN + cr
	cs = 1
	ct = fu + cs
	fv = ft - cs
	if uint32(cs) < uint32(fv) {
		cr = ct
		ft = fv
		goto bF
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if hO == 0 {
		goto f
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if base.B2i32(cu == 0)|base.B2i32(cu != fw) != 0 {
		cy = cu
		cz = fw
		goto E
	}
	cv = f + 1
	cw = fu + 2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if a1 == 0 {
		cy = a1
		cz = cx
		goto E
	}
	fx = 1
	if a1 == cx {
		cv = cv + fx
		cw = cw + fx
		goto bG
	}
	cy = a1
	cz = cx
E:
	if cy-cz != 0 {
		fq = fr
		co = co + 1
		goto by
	}
bH:
	switch d - 4101 {
	case 0:
		fy = 8192
		goto F
	case 1, 2, 3, 4:
		goto bI
	case 5:
		goto G
	default:
	}
	if d == 28672 {
		goto G
	}
bI:
	hP = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hP)
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eh + 1
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = hb
	ak = hc
	goto A
I:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ai) < uint32(d6) {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = ai - d7
	bK = d8 + 1
	if bK < 0 {
		goto n
	}
	p = k + -24
	d9 = d6 - d7
	ea = d9 << 1
	if uint32(bK) < uint32(ea) {
		goto bK
	}
	eb = bK
bL:
	if 1073741823 <= uint32(d9) {
		goto bM
	}
	z = eb
bN:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bL
	if z == bL {
		aj = bL
		goto J
	}
	if z < 0 {
		goto bO
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	aN = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	if uint32(g4) < uint32(z) {
		goto bP
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO == 0 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bN = (0-bM)&7 + bM
	bO = bN + z
	g6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if base.B2i32(uint32(g6) < uint32(bO))|base.B2i32(uint32(bO) < uint32(bM)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bO
	if bN != 0 {
		aj = bN
		goto J
	}
K:
	m.StepsLeft = b - 1
	g7 = Fn2611(m, aN, z)
	a = m.M
	b = m.StepsLeft
	bP = g7
bQ:
	if bP == 0 {
		goto bR
	}
	aj = bP
J:
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	ec = d8 + aj
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z + aj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(g8)
	g9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ef = g9 + (bQ - ee)
	eg = ee - bQ
	if eg != 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ef
	ha = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ha
	eh = ed
	goto H
l:
	H = ag
	bu = ah
	bv = i
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 255
	if base.B2i32(9 < uint32((H-48)&bw))&base.B2i32(25 < uint32((H&223-65)&bw))&base.B2i32(H&bw != 95)|base.B2i32(bv <= bu) != 0 {
		a8 = H
		cT = bu
		cU = bv
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aF) < uint32(dN) {
		goto bV
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = aF - dO
	bx = dP + 1
	if bx < 0 {
		goto n
	}
	dQ = dN - dO
	dR = dQ << 1
	if uint32(bx) < uint32(dR) {
		goto bW
	}
	dS = bx
bX:
	if 1073741823 <= uint32(dQ) {
		goto bY
	}
	y = dS
bZ:
	if y == 0 {
		goto b0
	}
	if y < 0 {
		goto m
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	if uint32(gS) < uint32(y) {
		goto b1
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bz = (0-by)&7 + by
	bA = bz + y
	gU = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if base.B2i32(uint32(gU) < uint32(bA))|base.B2i32(uint32(bA) < uint32(by)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bA
	if bz != 0 {
		aI = bz
		goto M
	}
L:
	m.StepsLeft = b - 1
	gV = Fn2611(m, aG, y)
	a = m.M
	b = m.StepsLeft
	bB = gV
b2:
	if bB == 0 {
		goto m
	}
	aI = bB
M:
	bC = aI + dP
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(H)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = bC + (bD - dT)
	dV = dT - bD
	if dV != 0 {
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dU
	bE = bC
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Q < R {
		goto b6
	}
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(g1)
	d4 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d4
	d5 = d4
	bI = R + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bI
	aM = d5
	bJ = bI
N:
	if aM != 125 {
		H = aM
		bu = bJ
		bv = R
		goto bU
	}
	ai = bE + 1
	goto I
Z:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if gk&144 != 0 {
		goto O
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if gl&1 != 0 {
		goto O
	}
	gm = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gm)
	goto h
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	as = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if as < at {
		goto b8
	}
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at + 1
t:
	gj = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gj)
	goto h
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gd) {
		goto b9
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c1+as<<1))))
	ab = a9 + 2
	if at <= ab {
		au = ab
		av = aa
		goto u
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	c2 = 0
	if base.B2i32((gg|base.B2i32(gh&144 != c2))&1 == c2)|base.B2i32(aa&64512 != 55296) != 0 {
		au = ab
		av = aa
		goto u
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c1+ab<<1))))
	if c3&64512 != 56320 {
		au = ab
		av = aa
		goto u
	}
	au = a9 + 3
	av = aa<<10 + c3 - 56613888
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = au
	goto t
b9:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ge != 0 {
		goto t
	}
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cW
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cW)
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cY = -1
	if 65535 < uint32(cX) {
		goto ca
	}
	cZ = cY
cb:
	if cX == 2097152 {
		goto cc
	}
	c0 = cZ
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c0 + as
	goto t
ca:
	cZ = -2
	goto cb
cc:
	c0 = cY
	goto cd
O:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ac = ba + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ac
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ac < g {
		goto ce
	}
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gs)
	dd = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dd
	ae = dd
	I = g + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = I
	aw = ae
	o = I
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l4
	de = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = de
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gc
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gc
	if aw != 123 {
		a8 = aw
		cT = o
		cU = g
		goto r
	}
	if o < g {
		goto cf
	}
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gw)
	dj = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dj
	bd = g + 1
	dk = dj
cg:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bd
	be = bd
	bf = dk
Q:
	dl = k + -44
	dm = k + -28
	h = be
	j = bf
	G = 0
	i = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 61 {
		goto ch
	}
	if h < i {
		goto ci
	}
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gO)
	dL = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dL
	dM = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dM
	ag = dL
	ah = dM
	goto l
ce:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gn) {
		goto cj
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(da+ac<<1))))
	ad = ba + 2
	if g <= ad {
		goto ck
	}
	if v&64512 != 55296 {
		goto cl
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da+ad<<1))))
	if db&64512 != 56320 {
		goto cm
	}
	dc = v<<10 + db - 56613888
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dc
	ae = dc
	I = ba + 3
	goto p
cj:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gp == 1 {
		goto cn
	}
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c4
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(c4)
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = g
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c6 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c6
	c7 = -1
	if 65535 < uint32(c5) {
		goto co
	}
	c8 = c7
cp:
	if c5 == 2097152 {
		goto cq
	}
	c9 = c8
cr:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c9 + ac
	aw = c6
	o = g
	goto P
cn:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aw = gq
	o = ac
	goto P
co:
	c8 = -2
	goto cp
cq:
	c9 = c7
	goto cr
ck:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	ae = v
	I = ad
	goto p
cl:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	ae = v
	I = ad
	goto p
cm:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	ae = v
	I = ad
	goto p
cf:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gt) {
		goto cs
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dh = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(dg+o<<(uint(dh)%32)))))
	ay = o + dh
	if base.B2i32(ax&64512 != 55296)|base.B2i32(g <= ay) != 0 {
		bc = ay
		az = ax
		goto R
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dg+ay<<1))))
	if di&64512 != 56320 {
		bc = ay
		az = ax
		goto R
	}
	bc = o + 2
	az = ax<<10 + di - 56613888
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = az
	bd = bc
	dk = az
	goto cg
cs:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gu == 0 {
		gv = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gv)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = g
		df = 2097152
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = df
		bb = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bb
		*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bb)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o - bb
		be = g
		bf = df
		goto Q
	}
	be = o
	bf = 123
	goto Q
ch:
	if j == 125 {
		S = h
		ak = i
		goto A
	}
	bg = 255
	if base.B2i32(9 < uint32((j-48)&bg))&base.B2i32(25 < uint32((j&223-65)&bg))&base.B2i32(j&bg != 95)|base.B2i32(i <= h) != 0 {
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(G) < uint32(dn) {
		goto ct
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dp = G - do
	bh = dp + 1
	if bh < 0 {
		goto n
	}
	dq = dn - do
	dr = dq << 1
	if uint32(bh) < uint32(dr) {
		goto cu
	}
	ds = bh
cv:
	if 1073741823 <= uint32(dq) {
		goto cw
	}
	w = ds
cx:
	if w == 0 {
		goto cy
	}
	if w < 0 {
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if uint32(gy) < uint32(w) {
		goto cz
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bj = (0-bi)&7 + bi
	bk = bj + w
	gA = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if base.B2i32(uint32(gA) < uint32(bk))|base.B2i32(uint32(bk) < uint32(bi)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bk
	if bj != 0 {
		aC = bj
		goto T
	}
S:
	m.StepsLeft = b - 1
	gB = Fn2611(m, aA, w)
	a = m.M
	b = m.StepsLeft
	bl = gB
cA:
	if bl == 0 {
		goto m
	}
	aC = bl
T:
	bm = aC + dp
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(j)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = bm + (bn - dt)
	dv = dt - bn
	if dv != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC + w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = du
	dw = bm
cD:
	aD = dw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if J < x {
		goto cE
	}
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gH)
	dE = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dE
	dF = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dF
	dG = dF
	dH = dE
cF:
	h = dG
	j = dH
	G = aD
	i = x
	goto v
ct:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(j)
	dw = G
	goto cD
cu:
	ds = dr
	goto cv
cw:
	w = 2147483647
	goto cx
cy:
	aC = 0
	goto T
cz:
	m.StepsLeft = b - 1
	gz = Fn2612(m, aA, w)
	a = m.M
	b = m.StepsLeft
	bl = gz
	goto cA
cB:
	base.MemoryCopy(m, du, bn, dv)
	goto cC
cE:
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gC) {
		goto cG
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bp = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(dB+J<<(uint(bp)%32)))))
	L = J + bp
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dC = 0
	if (gF|base.B2i32(gG&144 != dC))&bp == dC {
		N = K
		O = L
		goto q
	}
	if x <= L {
		N = K
		O = L
		goto q
	}
	if K&64512 != 55296 {
		N = K
		O = L
		goto q
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dB+L<<1))))
	if dD&64512 != 56320 {
		N = K
		O = L
		goto q
	}
	N = K<<10 + dD - 56613888
	O = J + 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = O
	dG = O
	dH = N
	goto cF
cG:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gD != 0 {
		h = J
		j = bo
		G = aD
		i = x
		goto v
	}
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dx
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dx)
	dy = -1
	if 65535 < uint32(bo) {
		goto cH
	}
	dz = dy
cI:
	if bo == 2097152 {
		goto cJ
	}
	dA = dz
cK:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dA + J
	h = x
	j = 2097152
	G = aD
	i = x
	goto v
cH:
	dz = -2
	goto cI
cJ:
	dA = dy
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = af
	if P != 125 {
		ag = P
		ah = af
		goto l
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = gP
	goto I
ci:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gI) {
		goto cM
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dJ = 0
	br = 1
	af = h + br
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(dK+h<<(uint(br)%32)))))
	if base.B2i32((gL|base.B2i32(gM&144 != dJ))&br == dJ)|base.B2i32(i <= af)|base.B2i32(P&64512 != 55296) != 0 {
		goto cL
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(dK+af<<1))))
	gN = base.B2i32(aE&64512 == 56320)
	if aE&64512 == 56320 {
		goto cN
	}
	bs = P
cO:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bs
	if aE&64512 == 56320 {
		goto cP
	}
	bt = af
cQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bt
	ag = bs
	ah = bt
	goto l
cM:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gJ != 1 {
		gK = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gK)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
		dI = 2097152
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dI
		bq = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bq
		*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bq)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h - bq
		ag = dI
		ah = i
		goto l
	}
	ag = 61
	ah = h
	goto l
cN:
	bs = aE + P<<10 - 56613888
	goto cO
cP:
	bt = h + 2
	goto cQ
bV:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(H)
	bE = aF
	goto b5
bW:
	dS = dR
	goto bX
bY:
	y = 2147483647
	goto bZ
b0:
	aI = 0
	goto M
b1:
	m.StepsLeft = b - 1
	gT = Fn2612(m, aG, y)
	a = m.M
	b = m.StepsLeft
	bB = gT
	goto b2
b3:
	base.MemoryCopy(m, dU, bD, dV)
	goto b4
b6:
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gW) {
		goto cR
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	d1 = 0
	bG = 1
	aJ = Q + bG
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d2+Q<<(uint(bG)%32)))))
	if base.B2i32((gZ|base.B2i32(g0&144 != d1))&bG == d1)|base.B2i32(R <= aJ)|base.B2i32(aK&64512 != 55296) != 0 {
		aL = aK
		bH = aJ
		goto U
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+aJ<<1))))
	if d3&64512 != 56320 {
		aL = aK
		bH = aJ
		goto U
	}
	aL = aK<<10 + d3 - 56613888
	bH = Q + 2
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aL
	d5 = aL
	bI = bH
	goto b7
cR:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gX != 0 {
		goto cS
	}
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = R
	dW = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dW
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dX
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dX)
	dY = -1
	if 65535 < uint32(bF) {
		goto cT
	}
	dZ = dY
cU:
	if bF == 2097152 {
		goto cV
	}
	d0 = dZ
cW:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d0 + Q
	aM = dW
	bJ = R
	goto N
cS:
	aM = bF
	bJ = Q
	goto N
cT:
	dZ = -2
	goto cU
cV:
	d0 = dY
	goto cW
bJ:
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(g2)
	eh = ai
	goto H
bK:
	eb = ea
	goto bL
bM:
	z = 2147483647
	goto bN
bR:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	g5 = Fn2612(m, aN, z)
	a = m.M
	b = m.StepsLeft
	bP = g5
	goto bQ
bS:
	base.MemoryCopy(m, ef, bQ, eg)
	goto bT
aV:
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(hd) {
		goto cX
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	en = 0
	bR = 1
	aP = S + bR
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(eo+S<<(uint(bR)%32)))))
	if base.B2i32((hg|base.B2i32(hh&144 != en))&bR == en)|base.B2i32(ak <= aP)|base.B2i32(aQ&64512 != 55296) != 0 {
		bS = aP
		bT = aQ
		goto V
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo+aP<<1))))
	if ep&64512 != 56320 {
		bS = aP
		bT = aQ
		goto V
	}
	bS = S + 2
	bT = aQ<<10 + ep - 56613888
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bT
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bS
	goto s
cX:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if he != 0 {
		goto s
	}
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ei
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ei)
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hf)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ak
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ek = -1
	if 65535 < uint32(ej) {
		goto cY
	}
	el = ek
cZ:
	if ej == 2097152 {
		goto c0
	}
	em = el
c1:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = em + S
	goto s
cY:
	el = -2
	goto cZ
c0:
	em = ek
	goto c1
aW:
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(hj)
	hk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eA = aR
	f = hk
	goto a7
aX:
	ev = eu
	goto aY
aZ:
	A = 2147483647
	goto a0
a4:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	hn = Fn2612(m, aS, A)
	a = m.M
	b = m.StepsLeft
	bZ = hn
	goto a3
a5:
	base.MemoryCopy(m, b1, b0, ez)
	goto a6
a8:
	m.StepsLeft = b - 1
	Fn4251(m, k+-2, 8192, f)
	a = m.M
	b = m.StepsLeft
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	if hu == 1 {
		goto c2
	}
	eC = 8396755
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eD == 0 {
		goto c3
	}
	b2 = f + 1
	aU = eC
	b3 = 4
	b4 = eD
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = 0
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(b3 == eE)|(base.B2i32(b4 != eF)|base.B2i32(eF == eE)) != 0 {
		eI = aU
		eJ = b4
		goto c5
	}
	b5 = 1
	eG = aU + b5
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if eH != 0 {
		b2 = b2 + b5
		aU = eG
		b3 = b3 - b5
		b4 = eH
		goto c4
	}
	eI = eG
	eJ = 0
c5:
	eK = eI
	eL = eJ
c6:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if eL-hw == 0 {
		goto w
	}
	eM = 8558739
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eN == 0 {
		goto c7
	}
	b6 = f + 1
	aV = eM
	b7 = 6
	b8 = eN
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 0
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(b7 == eO)|(base.B2i32(b8 != eP)|base.B2i32(eP == eO)) != 0 {
		eS = aV
		eT = b8
		goto c9
	}
	b9 = 1
	eQ = aV + b9
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if eR != 0 {
		b6 = b6 + b9
		aV = eQ
		b7 = b7 - b9
		b8 = eR
		goto c8
	}
	eS = eQ
	eT = 0
c9:
	eU = eS
	eV = eT
da:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if eV-hx == 0 {
		goto w
	}
	eW = 8529709
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eX == 0 {
		goto db
	}
	ca = f + 1
	aW = eW
	cb = 9
	cc = eX
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 0
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if base.B2i32(cb == eY)|(base.B2i32(cc != eZ)|base.B2i32(eZ == eY)) != 0 {
		e2 = aW
		e3 = cc
		goto dd
	}
	cd = 1
	e0 = aW + cd
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if e1 != 0 {
		ca = ca + cd
		aW = e0
		cb = cb - cd
		cc = e1
		goto dc
	}
	e2 = e0
	e3 = 0
dd:
	e4 = e2
	e5 = e3
de:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if e5-hy == 0 {
		goto df
	}
	m.StepsLeft = b - 1
	hA = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hB = Fn533(m, f, hA)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(hB != 0) == 0 {
		goto x
	}
w:
	hC = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hC)
	goto a
c2:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+62)))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hv)
	goto a
c3:
	eK = eC
	eL = 0
	goto c6
c7:
	eU = eM
	eV = 0
	goto da
db:
	e4 = eW
	e5 = 0
	goto de
df:
	m.StepsLeft = b - 1
	Fn4251(m, k+-24, 4101, 8529698)
	a = m.M
	b = m.StepsLeft
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if hz != 0 {
		goto w
	}
	goto x
be:
	if ce&1 == 0 {
		d = am
		goto c
	}
	m.StepsLeft = b - 1
	fc = Fn8531(m, r, cg)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fd != 0 {
		e9 = fd
		fa = an
		ce = fc
		goto a9
	}
	fe = fc
	goto bf
bb:
	cf = aX | 32
	goto bc
bg:
	d = aZ - 16
	goto c
bh:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	d = hE | aZ<<8 - 20736
	goto c
bi:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	d = hF | (aZ<<16 | hG<<8) - 7077888
	goto c
bj:
	d = fg<<8 | fh<<16 | ff
	goto c
bk:
	m.StepsLeft = b - 1
	Fn1062(m, fi)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	T = 157
	U = -4096
	goto k
bn:
	T = 213
	U = -8192
	goto k
bo:
	T = 217
	U = -12288
	goto k
bp:
	T = 221
	U = -16384
	goto k
bq:
	fj = ch + 25567233
	goto br
bs:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(ci == 0)|base.B2i32(ci != fk) != 0 {
		cm = ci
		cn = fk
		goto W
	}
	fl = 1
	cj = f + fl
	ck = l + fl
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if a0 == 0 {
		cm = a0
		cn = cl
		goto W
	}
	fm = 1
	if a0 == cl {
		cj = cj + fm
		ck = ck + fm
		goto dg
	}
	cm = a0
	cn = cl
W:
	if cm-cn == 0 {
		goto bH
	}
	goto bt
bu:
	fn = 251
	goto bv
bw:
	fo = -28672
	goto bx
bz:
	ao = -4096
	ap = 157
	goto o
bA:
	ao = -8192
	ap = 213
	goto o
bB:
	cp = 217
	goto bC
bD:
	cq = -12288
	goto bE
F:
	m.StepsLeft = b - 1
	Fn4251(m, k+-58, fy, eB)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	fy = d
	goto F
aj:
	if cA&1 == 0 {
		e = aq
		goto b
	}
	m.StepsLeft = b - 1
	fF = Fn8531(m, t, cC)
	a = m.M
	b = m.StepsLeft
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fG != 0 {
		fC = fG
		fD = ar
		cA = fF
		goto ae
	}
	fH = fF
	goto ak
ag:
	cB = a2 | 32
	goto ah
al:
	e = a4 - 16
	goto b
am:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	e = hS | a4<<8 - 20736
	goto b
an:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	e = hT | (a4<<16 | hU<<8) - 7077888
	goto b
ao:
	e = fJ<<8 | fK<<16 | fI
	goto b
ap:
	m.StepsLeft = b - 1
	Fn1062(m, fL)
	a = m.M
	b = m.StepsLeft
	goto aq
as:
	fO = int32(uint32(fM) >> 7)
	goto at
au:
	hW = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hW)
	goto a
aO:
	h3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h3)
	goto a
av:
	V = 157
	W = -4096
	goto i
aw:
	V = 213
	W = -8192
	goto i
ax:
	V = 217
	W = -12288
	goto i
ay:
	V = 221
	W = -16384
	goto i
az:
	fP = cD + 25567233
	goto aA
aB:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(cE == 0)|base.B2i32(cE != fQ) != 0 {
		cI = cE
		cJ = fQ
		goto X
	}
	fR = 1
	cF = f + fR
	cG = n + fR
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if a5 == 0 {
		cI = a5
		cJ = cH
		goto X
	}
	fS = 1
	if a5 == cH {
		cF = cF + fS
		cG = cG + fS
		goto dh
	}
	cI = a5
	cJ = cH
X:
	if cI-cJ == 0 {
		goto aQ
	}
	goto aC
aE:
	Y = 157
	Z = -4096
	goto j
aF:
	Y = 213
	Z = -8192
	goto j
aG:
	Y = 217
	Z = -12288
	goto j
aH:
	Y = 221
	Z = -16384
	goto j
aI:
	a6 = 0
	goto aN
aJ:
	cK = fU
	fV = X + 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h0 = Fn1018(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fW = h0 + cK + cL
	fX = fV - cL
	if uint32(cL) < uint32(fX) {
		cK = fW
		fV = fX
		goto di
	}
	cM = fW
	goto aK
aL:
	fY = cM
	goto aM
aR:
	h2 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h2)
	goto a
aS:
	m.StepsLeft = b - 1
	Fn4251(m, k+-58, e, 8541563)
	a = m.M
	b = m.StepsLeft
	goto a
aT:
	f2 = 8555944
	goto aU
ad:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if h5 == 0 {
		goto dj
	}
dk:
	ia = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ia)
	goto h
dj:
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(h6)
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(h7)
	if l3 != 0 {
		goto dl
	}
	f3 = 26
dm:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h9
	f5 = -1
	if 65535 < uint32(f4) {
		goto dn
	}
	f6 = f5
do:
	if f4 == 2097152 {
		goto dp
	}
	f7 = f6
dq:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h8 + f7
	goto dk
dl:
	f3 = 7
	goto dm
dn:
	f6 = -2
	goto do
dp:
	f7 = f5
	goto dq
aa:
	id = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(id)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cU
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ie)
	if l3 != 0 {
		goto dr
	}
	f8 = 26
ds:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f8
	f9 = -1
	if 65535 < uint32(a8) {
		goto dt
	}
	ga = f9
du:
	if a8 == 2097152 {
		goto dv
	}
	gb = ga
dw:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = gb + cT
	goto ab
dr:
	f8 = 7
	goto ds
dt:
	ga = -2
	goto du
dv:
	gb = f9
	goto dw
}
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, a6, as, at, fF, fG, cI, fH, cJ, cK, cL, cM, cN, aa, ab int32
	var fI, fJ, cO, cP, au, av, fK, fL, fM, fN, cQ, a7, ac, g, fO, fP int32
	var fQ, cR, fR, cS, cT, cU, cV, cW, cX, u, ad, cY, cZ, fS, c0, ae int32
	var I, aw, n, c1, fT, fU, fV, c2, a8, c3, c4, ax, ay, c5, az, a9 int32
	var fW, c6, c7, ba, bb, bc, c8, c9, F, h, j, i, bd, da, db, dc int32
	var be, dd, de, df, v, fX, aA, fY, fZ, aB, bf, bg, bh, f0, f1, bi int32
	var aC, bj, bk, dg, dh, di, dj, aD, J, w, f2, bl, f3, f4, dk, dl int32
	var dm, dn, do, bm, K, L, f5, f6, dp, dq, N, O, f7, dr, ds, dt int32
	var du, f8, f9, ga, dv, bn, gb, gc, dw, bo, af, dx, P, aE, gd, bp int32
	var bq, ge, dy, dz, gf, dA, ag, ah, br, G, bs, bt, aF, dB, dC, dD int32
	var bu, dE, dF, dG, x, gg, aG, gh, gi, aH, bv, bw, bx, gj, gk, by int32
	var aI, bz, bA, dH, dI, dJ, bB, Q, R, gl, bC, gm, gn, dK, dL, dM int32
	var dN, dO, gp, gq, dP, bD, aJ, dQ, aK, dR, aL, bE, gr, dS, dT, bF int32
	var aM, bG, ai, dU, gs, dV, dW, bH, o, dX, dY, dZ, y, bI, gt, aN int32
	var gu, gv, aO, bJ, bK, bL, gw, gx, bM, aj, d0, d1, gy, gz, bN, d2 int32
	var d3, d4, gA, d5, gB, gC, ak, S, gD, gE, d6, gF, d7, d8, d9, ea int32
	var gG, gH, eb, bO, aP, ec, aQ, ed, bP, bQ, gI, aR, ee, gJ, gK, ef int32
	var eg, bR, p, eh, ei, ej, z, bS, gL, aS, gM, gN, aT, bT, bU, bV int32
	var gO, gP, bW, al, ek, el, gQ, gR, bX, em, bY, en, gS, eo, f, ep int32
	var gT, eq, gU, gV, gW, gX, gY, gZ, g0, er, g1, q, am, es, et, eu int32
	var ev, bZ, aU, an, b0, b1, ew, ex, ey, ez, A, aV, aW, g2, g3, g4 int32
	var eA, eB, eC, g5, e, eD, eE, eF, eG, eH, r, T, U, b2, g6, g7 int32
	var eI, k, b3, eJ, eK, b4, b5, b6, aX, eL, b7, b8, V, B, W, X int32
	var eM, g8, eN, b9, eO, g9, ca, eP, eQ, cb, ha, eR, C, aY, cc, eS int32
	var eT, cd, ce, cf, aZ, eU, cg, ch, eV, ci, hb, eW, hc, eX, hd, s int32
	var ao, eY, eZ, e0, e1, cj, a0, ap, ck, cl, e2, e3, e4, e5, D, a1 int32
	var a2, he, hf, hg, e6, e7, e8, hh, d, e9, t, Y, Z, cm, hi, hj int32
	var fa, l, cn, fb, fc, co, cp, cq, a3, fd, cr, cs, hk, fe, ff, fg int32
	var ct, fh, hl, cu, cv, aq, ar, fi, fj, hm, fk, cw, hn, fl, cx, cy int32
	var fm, ho, cz, fn, cA, cB, cC, a4, fo, cD, cE, fp, fq, hp, hq, fr int32
	var fs, hr, hs, ht, hu, ft, fu, hv, hw, fv, fw, fx, fy, cF, a5, cG int32
	var hx, hy, hz, fz, fA, fB, fC, fD, hA, E, cH, hB int32
	var fE, hC, hD int64
	_, _ = gd, hl
	H = m.G0
	c = H + -64
	m.G0 = c
	switch l2 - 68 {
	case 0, 15, 19, 32, 47, 51:
		goto W
	default:
	case 12, 44:
		goto X
	}
	dA = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return
m:
	hA = m.G0
	E = hA - 1056
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8398187
	cH = E + 32
	m.StepsLeft = b - 1
	Fn3720(m, cH, 8452071, E+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, hB, 8631474, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cH
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if hx == 0 {
		goto Y
	}
Z:
	fD = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(fD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD
	goto h
aa:
	cF = h
	a5 = j
	cG = i
	goto r
a:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if hr == 0 {
		goto ab
	}
	hD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hD
	goto h
d:
	fs = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fs)
	*(*int32)(unsafe.Add(a, uint32(c))) = fs
	goto a
ac:
	fr = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(c))) = fr
	goto a
n:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if S < ak {
		goto ad
	}
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ak + 1
s:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aR) < uint32(ee) {
		goto ae
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = aR - ef
	bR = eg + 1
	if bR < 0 {
		goto n
	}
	p = H + -24
	eh = ee - ef
	ei = eh << 1
	if uint32(bR) < uint32(ei) {
		goto af
	}
	ej = bR
ag:
	if 1073741823 <= uint32(eh) {
		goto ah
	}
	z = ej
ai:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bS
	if z == bS {
		al = bS
		goto x
	}
	if z < 0 {
		goto aj
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c9)))
	aS = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if uint32(gM) < uint32(z) {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bU = (0-bT)&7 + bT
	bV = bU + z
	gO = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(uint32(gO) < uint32(bV))|base.B2i32(uint32(bV) < uint32(bT)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bV
	if bU != 0 {
		al = bU
		goto x
	}
y:
	m.StepsLeft = b - 1
	gP = Fn2611(m, aS, z)
	a = m.M
	b = m.StepsLeft
	bW = gP
al:
	if bW == 0 {
		goto am
	}
	al = bW
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	ek = eg + al
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z + al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = gR + (bX - em)
	en = em - bX
	if en != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	gS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gS
	eo = el
	f = bY
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eo + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ep == gT {
		goto aq
	}
	eX = 0
	hd = m.G0
	s = hd - 16
	m.G0 = s
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	eY = 25550928
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = eY
	if f == eX {
		d = ao
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eZ == 0 {
		d = ao
		goto b
	}
	e0 = eZ
	e1 = f
	cj = 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = e0
	ap = e1 + 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a0-65)&255) < 26 {
		goto at
	}
	ck = a0
au:
	cl = ck & 255
	switch cl - 32 {
	case 0, 13:
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto av
	default:
	}
	if cl == 95 {
		goto z
	}
av:
	if 4 < uint32((ck-9)&255) {
		goto aw
	}
z:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if e2 != 0 {
		a0 = e2
		ap = ap + 1
		goto as
	}
	e5 = cj
ax:
	if e5 < 2 {
		d = ao
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a2 = int32(uint32(a1) >> 1)
	if uint32(a1) <= 161 {
		goto ay
	}
	if uint32(a1) <= 215 {
		goto az
	}
	if uint32(a1) <= 251 {
		goto aA
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if a2 == 126 {
		goto aB
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	d = hh | (e7<<16 | e8<<24 | e6<<8)
b:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e9 != 25542640 {
		goto aC
	}
aD:
	m.G0 = s + 16
	t = 0
	if d < t {
		l = t
		goto e
	}
	if uint32(d) < 76 {
		Y = 3
		Z = 0
		goto i
	}
	if uint32(d) < 4096 {
		l = t
		goto e
	}
	if uint32(d) < 4123 {
		goto aE
	}
	if uint32(d) < 8192 {
		l = t
		goto e
	}
	if d == 8192 {
		goto aF
	}
	if uint32(d) < 12288 {
		l = t
		goto e
	}
	if d == 12288 {
		goto aG
	}
	if uint32(d) < 16384 {
		l = t
		goto e
	}
	if uint32(d) < 16398 {
		goto aH
	}
	if d&2147483646 != 28672 {
		l = t
		goto e
	}
	Y = 251
	Z = -28672
i:
	cm = *(*int32)(unsafe.Add(a, uint32((d+Z)<<3+Y<<2)+uint32(_consts[8])))
	hi = int32(*(*int8)(unsafe.Add(a, uint32(cm)+uint32(_consts[9]))))
	if hi <= t {
		l = t
		goto e
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[10]))))
	if hj != 0 {
		goto aI
	}
	fa = 0
aJ:
	l = fa
e:
	if l != 0 {
		goto aK
	}
aL:
	if d < 0 {
		goto d
	}
	hk = base.B2i32(16397 < uint32(d))
	if 16397 < uint32(d) {
		goto aM
	}
	fe = 221
aN:
	if 16397 < uint32(d) {
		goto aO
	}
	ff = -16384
aP:
	fg = 0
	ct = 2
	fh = fg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < 76 {
		aq = 3
		ar = 0
		goto o
	}
	if uint32(d) < 4096 {
		goto d
	}
	if uint32(d) < 4123 {
		goto aR
	}
	if uint32(d) < 8192 {
		goto d
	}
	if d == 8192 {
		goto aS
	}
	if uint32(d) < 12288 {
		goto d
	}
	hl = base.B2i32(d == 12288)
	if d == 12288 {
		goto aT
	}
	cu = fe
aU:
	if d == 12288 {
		goto aV
	}
	cv = ff
aW:
	if d == 12288 {
		aq = cu
		ar = cv
		goto o
	}
	if base.B2i32(hk&base.B2i32(d&2147483646 != 28672)|base.B2i32(uint32(d) < 16384) == fg) == 0 {
		goto d
	}
	aq = cu
	ar = cv
o:
	fi = fh + 1
	fj = *(*int32)(unsafe.Add(a, uint32((ar+d)<<3+aq<<2)+uint32(_consts[8])))
	hm = int32(*(*int8)(unsafe.Add(a, uint32(fj)+uint32(_consts[9]))))
	if hm <= fi {
		goto d
	}
	fk = ct
	cw = fj + 25567233
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hn = Fn1018(m, cw)
	a = m.M
	b = m.StepsLeft
	fl = hn + cw
	cx = 1
	cy = fl + cx
	fm = fk - cx
	if uint32(cx) < uint32(fm) {
		fk = fm
		cw = cy
		goto aX
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if ho == 0 {
		goto d
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if base.B2i32(cz == 0)|base.B2i32(cz != fn) != 0 {
		cD = cz
		cE = fn
		goto A
	}
	cA = f + 1
	cB = fl + 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if a4 == 0 {
		cD = a4
		cE = cC
		goto A
	}
	fo = 1
	if a4 == cC {
		cA = cA + fo
		cB = cB + fo
		goto aY
	}
	cD = a4
	cE = cC
A:
	if cD-cE != 0 {
		ct = ct + 1
		fh = fi
		goto aQ
	}
aZ:
	switch d - 4101 {
	case 0:
		fq = 8192
		goto B
	case 1, 2, 3, 4:
		goto a0
	case 5:
		goto C
	default:
	}
	if d == 28672 {
		goto C
	}
a0:
	fp = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d5 + 1
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ak = gC
	S = gB
	goto w
E:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ai) < uint32(dU) {
		goto a1
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = ai - dV
	bH = dW + 1
	if bH < 0 {
		goto n
	}
	o = H + -24
	dX = dU - dV
	dY = dX << 1
	if uint32(bH) < uint32(dY) {
		goto a2
	}
	dZ = bH
a3:
	if 1073741823 <= uint32(dX) {
		goto a4
	}
	y = dZ
a5:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bI
	if y == bI {
		aj = bI
		goto F
	}
	if y < 0 {
		goto a6
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c8)))
	aN = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	if uint32(gu) < uint32(y) {
		goto a7
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO == 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bK = (0-bJ)&7 + bJ
	bL = bK + y
	gw = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if base.B2i32(uint32(gw) < uint32(bL))|base.B2i32(uint32(bL) < uint32(bJ)) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bL
	if bK != 0 {
		aj = bK
		goto F
	}
G:
	m.StepsLeft = b - 1
	gx = Fn2611(m, aN, y)
	a = m.M
	b = m.StepsLeft
	bM = gx
a8:
	if bM == 0 {
		goto a9
	}
	aj = bM
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	d0 = dW + aj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y + aj
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = gz + (bN - d2)
	d4 = d2 - bN
	if d4 != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3
	gA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gA
	d5 = d1
	goto D
j:
	br = h
	G = ag
	bs = ah
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 255
	if base.B2i32(9 < uint32((G-48)&bt))&base.B2i32(25 < uint32((G&223-65)&bt))&base.B2i32(G&bt != 95)|base.B2i32(br <= bs) != 0 {
		cF = br
		a5 = G
		cG = bs
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aF) < uint32(dB) {
		goto bd
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = aF - dC
	bu = dD + 1
	if bu < 0 {
		goto n
	}
	dE = dB - dC
	dF = dE << 1
	if uint32(bu) < uint32(dF) {
		goto be
	}
	dG = bu
bf:
	if 1073741823 <= uint32(dE) {
		goto bg
	}
	x = dG
bh:
	if x == 0 {
		goto bi
	}
	if x < 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	if uint32(gh) < uint32(x) {
		goto bj
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bw = (0-bv)&7 + bv
	bx = bw + x
	gj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if base.B2i32(uint32(gj) < uint32(bx))|base.B2i32(uint32(bx) < uint32(bv)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bx
	if bw != 0 {
		aI = bw
		goto I
	}
H:
	m.StepsLeft = b - 1
	gk = Fn2611(m, aG, x)
	a = m.M
	b = m.StepsLeft
	by = gk
bk:
	if by == 0 {
		goto m
	}
	aI = by
I:
	bz = aI + dD
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(G)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dI = bz + (bA - dH)
	dJ = dH - bA
	if dJ != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x + aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dI
	bB = bz
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Q < R {
		goto bo
	}
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gr)
	dS = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dS
	dT = dS
	bF = R + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bF
	aM = dT
	bG = bF
J:
	if aM != 125 {
		br = R
		G = aM
		bs = bG
		goto bc
	}
	ai = bB + 1
	goto E
X:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if fM&144 != 0 {
		goto K
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if fN&1 != 0 {
		goto K
	}
	cQ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ
	goto h
W:
	m.StepsLeft = b - 1
	Fn4079(m, l2, l4, l7, l6)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	as = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if as < at {
		goto bq
	}
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fK)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at + 1
t:
	fL = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto h
bq:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(fF) {
		goto br
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(cN+as<<1))))
	ab = a6 + 2
	if at <= ab {
		au = ab
		av = aa
		goto u
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	cO = 0
	if base.B2i32((fI|base.B2i32(fJ&144 != cO))&1 == cO)|base.B2i32(aa&64512 != 55296) != 0 {
		au = ab
		av = aa
		goto u
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cN+ab<<1))))
	if cP&64512 != 56320 {
		au = ab
		av = aa
		goto u
	}
	au = a6 + 3
	av = aa<<10 + cP - 56613888
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = au
	goto t
br:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fG != 0 {
		goto t
	}
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cI
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cI)
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cK = -1
	if 65535 < uint32(cJ) {
		goto bs
	}
	cL = cK
bt:
	if cJ == 2097152 {
		goto bu
	}
	cM = cL
bv:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cM + as
	goto t
bs:
	cL = -2
	goto bt
bu:
	cM = cK
	goto bv
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ac = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ac
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ac < g {
		goto bw
	}
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fS)
	c0 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c0
	ae = c0
	I = g + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = I
	aw = ae
	n = I
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l6
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c1
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fE
	if aw != 123 {
		cF = g
		a5 = aw
		cG = n
		goto r
	}
	if n < g {
		goto bx
	}
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fW)
	c6 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c6
	c7 = c6
	ba = g + 1
by:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ba
	bb = c7
	bc = ba
M:
	c8 = H + -44
	c9 = H + -28
	F = 0
	h = g
	j = bb
	i = bc
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 61 {
		goto bz
	}
	if i < h {
		goto bA
	}
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ge)
	dy = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dy
	dz = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dz
	ag = dy
	ah = dz
	goto j
bw:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(fO) {
		goto bB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(cX+ac<<1))))
	ad = a7 + 2
	if g <= ad {
		goto bC
	}
	if u&64512 != 55296 {
		goto bD
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+ad<<1))))
	if cY&64512 != 56320 {
		goto bE
	}
	cZ = u<<10 + cY - 56613888
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cZ
	ae = cZ
	I = a7 + 3
	goto p
bB:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fP == 1 {
		goto bF
	}
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cR
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cR)
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fR)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = g
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cT = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cT
	cU = -1
	if 65535 < uint32(cS) {
		goto bG
	}
	cV = cU
bH:
	if cS == 2097152 {
		goto bI
	}
	cW = cV
bJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cW + ac
	aw = cT
	n = g
	goto L
bF:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aw = fQ
	n = ac
	goto L
bG:
	cV = -2
	goto bH
bI:
	cW = cU
	goto bJ
bC:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = u
	ae = u
	I = ad
	goto p
bD:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = u
	ae = u
	I = ad
	goto p
bE:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = u
	ae = u
	I = ad
	goto p
bx:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(fT) {
		goto bK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c4 = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c3+n<<(uint(c4)%32)))))
	ay = n + c4
	if base.B2i32(ax&64512 != 55296)|base.B2i32(g <= ay) != 0 {
		az = ax
		a9 = ay
		goto N
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c3+ay<<1))))
	if c5&64512 != 56320 {
		az = ax
		a9 = ay
		goto N
	}
	az = ax<<10 + c5 - 56613888
	a9 = n + 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = az
	c7 = az
	ba = a9
	goto by
bK:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fU == 0 {
		fV = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fV)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = g
		c2 = 2097152
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c2
		a8 = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a8
		*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(a8)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n - a8
		bb = c2
		bc = g
		goto M
	}
	bb = 123
	bc = n
	goto M
bz:
	if j == 125 {
		ak = h
		S = i
		goto w
	}
	bd = 255
	if base.B2i32(9 < uint32((j-48)&bd))&base.B2i32(25 < uint32((j&223-65)&bd))&base.B2i32(j&bd != 95)|base.B2i32(h <= i) != 0 {
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(F) < uint32(da) {
		goto bL
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dc = F - db
	be = dc + 1
	if be < 0 {
		goto n
	}
	dd = da - db
	de = dd << 1
	if uint32(be) < uint32(de) {
		goto bM
	}
	df = be
bN:
	if 1073741823 <= uint32(dd) {
		goto bO
	}
	v = df
bP:
	if v == 0 {
		goto bQ
	}
	if v < 0 {
		goto m
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if uint32(fY) < uint32(v) {
		goto bR
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bg = (0-bf)&7 + bf
	bh = bg + v
	f0 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if base.B2i32(uint32(f0) < uint32(bh))|base.B2i32(uint32(bh) < uint32(bf)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bh
	if bg != 0 {
		aC = bg
		goto P
	}
O:
	m.StepsLeft = b - 1
	f1 = Fn2611(m, aA, v)
	a = m.M
	b = m.StepsLeft
	bi = f1
bS:
	if bi == 0 {
		goto m
	}
	aC = bi
P:
	bj = aC + dc
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(j)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dh = bj + (bk - dg)
	di = dg - bk
	if di != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + aC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dh
	dj = bj
bV:
	aD = dj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if J < w {
		goto bW
	}
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(f7)
	dr = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dr
	ds = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ds
	dt = dr
	du = ds
bX:
	F = aD
	h = w
	j = dt
	i = du
	goto v
bL:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(j)
	dj = F
	goto bV
bM:
	df = de
	goto bN
bO:
	v = 2147483647
	goto bP
bQ:
	aC = 0
	goto P
bR:
	m.StepsLeft = b - 1
	fZ = Fn2612(m, aA, v)
	a = m.M
	b = m.StepsLeft
	bi = fZ
	goto bS
bT:
	base.MemoryCopy(m, dh, bk, di)
	goto bU
bW:
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(f2) {
		goto bY
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bm = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(do+J<<(uint(bm)%32)))))
	L = J + bm
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dp = 0
	if (f5|base.B2i32(f6&144 != dp))&bm == dp {
		N = K
		O = L
		goto q
	}
	if w <= L {
		N = K
		O = L
		goto q
	}
	if K&64512 != 55296 {
		N = K
		O = L
		goto q
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(do+L<<1))))
	if dq&64512 != 56320 {
		N = K
		O = L
		goto q
	}
	N = K<<10 + dq - 56613888
	O = J + 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = O
	dt = N
	du = O
	goto bX
bY:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if f3 != 0 {
		F = aD
		h = w
		j = bl
		i = J
		goto v
	}
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dk
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dk)
	dl = -1
	if 65535 < uint32(bl) {
		goto bZ
	}
	dm = dl
b0:
	if bl == 2097152 {
		goto b1
	}
	dn = dm
b2:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dn + J
	F = aD
	h = w
	j = 2097152
	i = w
	goto v
bZ:
	dm = -2
	goto b0
b1:
	dn = dl
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = af
	if P != 125 {
		ag = P
		ah = af
		goto j
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = gf
	goto E
bA:
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(f8) {
		goto b4
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dw = 0
	bo = 1
	af = i + bo
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(dx+i<<(uint(bo)%32)))))
	if base.B2i32((gb|base.B2i32(gc&144 != dw))&bo == dw)|base.B2i32(h <= af)|base.B2i32(P&64512 != 55296) != 0 {
		goto b3
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(dx+af<<1))))
	gd = base.B2i32(aE&64512 == 56320)
	if aE&64512 == 56320 {
		goto b5
	}
	bp = P
b6:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bp
	if aE&64512 == 56320 {
		goto b7
	}
	bq = af
b8:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bq
	ag = bp
	ah = bq
	goto j
b4:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if f9 != 1 {
		ga = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ga)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h
		dv = 2097152
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dv
		bn = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bn
		*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bn)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i - bn
		ag = dv
		ah = h
		goto j
	}
	ag = 61
	ah = i
	goto j
b5:
	bp = aE + P<<10 - 56613888
	goto b6
b7:
	bq = i + 2
	goto b8
bd:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(G)
	bB = aF
	goto bn
be:
	dG = dF
	goto bf
bg:
	x = 2147483647
	goto bh
bi:
	aI = 0
	goto I
bj:
	m.StepsLeft = b - 1
	gi = Fn2612(m, aG, x)
	a = m.M
	b = m.StepsLeft
	by = gi
	goto bk
bl:
	base.MemoryCopy(m, dI, bA, dJ)
	goto bm
bo:
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gl) {
		goto b9
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dP = 0
	bD = 1
	aJ = Q + bD
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+Q<<(uint(bD)%32)))))
	if base.B2i32((gp|base.B2i32(gq&144 != dP))&bD == dP)|base.B2i32(R <= aJ)|base.B2i32(aK&64512 != 55296) != 0 {
		aL = aK
		bE = aJ
		goto Q
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+aJ<<1))))
	if dR&64512 != 56320 {
		aL = aK
		bE = aJ
		goto Q
	}
	aL = aK<<10 + dR - 56613888
	bE = Q + 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aL
	dT = aL
	bF = bE
	goto bp
b9:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gm != 0 {
		goto ca
	}
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = R
	dK = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dK
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dL
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dL)
	dM = -1
	if 65535 < uint32(bC) {
		goto cb
	}
	dN = dM
cc:
	if bC == 2097152 {
		goto cd
	}
	dO = dN
ce:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dO + Q
	aM = dK
	bG = R
	goto J
ca:
	aM = bC
	bG = Q
	goto J
cb:
	dN = -2
	goto cc
cd:
	dO = dM
	goto ce
a1:
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(gs)
	d5 = ai
	goto D
a2:
	dZ = dY
	goto a3
a4:
	y = 2147483647
	goto a5
a9:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	gv = Fn2612(m, aN, y)
	a = m.M
	b = m.StepsLeft
	bM = gv
	goto a8
ba:
	base.MemoryCopy(m, d3, bN, d4)
	goto bb
ad:
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(gD) {
		goto cf
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	eb = 0
	bO = 1
	aP = S + bO
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ec+S<<(uint(bO)%32)))))
	if base.B2i32((gG|base.B2i32(gH&144 != eb))&bO == eb)|base.B2i32(ak <= aP)|base.B2i32(aQ&64512 != 55296) != 0 {
		bP = aQ
		bQ = aP
		goto R
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ec+aP<<1))))
	if ed&64512 != 56320 {
		bP = aQ
		bQ = aP
		goto R
	}
	bP = aQ<<10 + ed - 56613888
	bQ = S + 2
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bP
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bQ
	goto s
cf:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gE != 0 {
		goto s
	}
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d6
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(d6)
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gF)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ak
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	d8 = -1
	if 65535 < uint32(d7) {
		goto cg
	}
	d9 = d8
ch:
	if d7 == 2097152 {
		goto ci
	}
	ea = d9
cj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ea + S
	goto s
cg:
	d9 = -2
	goto ch
ci:
	ea = d8
	goto cj
ae:
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(gJ)
	gK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eo = aR
	f = gK
	goto ap
af:
	ej = ei
	goto ag
ah:
	z = 2147483647
	goto ai
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	gN = Fn2612(m, aS, z)
	a = m.M
	b = m.StepsLeft
	bW = gN
	goto al
an:
	base.MemoryCopy(m, bY, bX, en)
	goto ao
aq:
	eq = base.B2i32(l2 == 80)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, H+-24, 8192, f, eq, l4, l5, gU, gV)
	a = m.M
	b = m.StepsLeft
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if gW == 1 {
		goto ck
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	gZ = Fn4300(m, f, l4, eq, gX, gY)
	a = m.M
	b = m.StepsLeft
	if gZ != 0 {
		goto cl
	}
	er = 0
	g1 = m.G0
	q = g1 - 16
	m.G0 = q
	am = -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(q))) = er
	es = 25550928
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = es
	if f == er {
		e = am
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if et == 0 {
		e = am
		goto c
	}
	eu = et
	ev = f
	bZ = 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = eu
	an = ev + 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aU-65)&255) < 26 {
		goto co
	}
	b0 = aU
cp:
	b1 = b0 & 255
	switch b1 - 32 {
	case 0, 13:
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto cq
	default:
	}
	if b1 == 95 {
		goto S
	}
cq:
	if 4 < uint32((b0-9)&255) {
		goto cr
	}
S:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ew != 0 {
		aU = ew
		an = an + 1
		goto cn
	}
	ez = bZ
cs:
	if ez < 2 {
		e = am
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aW = int32(uint32(aV) >> 1)
	if uint32(aV) <= 161 {
		goto ct
	}
	if uint32(aV) <= 215 {
		goto cu
	}
	if uint32(aV) <= 251 {
		goto cv
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if aW == 126 {
		goto cw
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	e = g5 | (eB<<16 | eC<<24 | eA<<8)
c:
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	if eD != 25542640 {
		goto cx
	}
cy:
	m.G0 = q + 16
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	switch e {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 42, 43, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64:
		eF = 1
		goto cz
	default:
	case 65, 66, 67, 68, 69, 70, 71:
		goto cA
	}
	eF = 0
cz:
	eG = eF
cB:
	if eG == 0 {
		goto cC
	}
	r = 0
	if e < r {
		k = r
		goto f
	}
	if uint32(e) < 76 {
		T = 3
		U = 0
		goto k
	}
	if uint32(e) < 4096 {
		k = r
		goto f
	}
	if uint32(e) < 4123 {
		goto cD
	}
	if uint32(e) < 8192 {
		k = r
		goto f
	}
	if e == 8192 {
		goto cE
	}
	if uint32(e) < 12288 {
		k = r
		goto f
	}
	if e == 12288 {
		goto cF
	}
	if uint32(e) < 16384 {
		k = r
		goto f
	}
	if uint32(e) < 16398 {
		goto cG
	}
	if e&2147483646 != 28672 {
		k = r
		goto f
	}
	T = 251
	U = -28672
k:
	b2 = *(*int32)(unsafe.Add(a, uint32((e+U)<<3+T<<2)+uint32(_consts[8])))
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(b2)+uint32(_consts[9]))))
	if g6 <= r {
		k = r
		goto f
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[10]))))
	if g7 != 0 {
		goto cH
	}
	eI = 0
cI:
	k = eI
f:
	if k != 0 {
		goto cJ
	}
cK:
	V = 1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	if e < B {
		C = B
		goto g
	}
	if uint32(e) < 76 {
		W = 3
		X = 0
		goto l
	}
	if uint32(e) < 4096 {
		C = B
		goto g
	}
	if uint32(e) < 4123 {
		goto cM
	}
	if uint32(e) < 8192 {
		C = B
		goto g
	}
	if e == 8192 {
		goto cN
	}
	if uint32(e) < 12288 {
		C = B
		goto g
	}
	if e == 12288 {
		goto cO
	}
	if uint32(e) < 16384 {
		C = B
		goto g
	}
	if uint32(e) < 16398 {
		goto cP
	}
	if e&2147483646 != 28672 {
		C = B
		goto g
	}
	W = 251
	X = -28672
l:
	if V < 0 {
		goto cQ
	}
	eM = *(*int32)(unsafe.Add(a, uint32((e+X)<<3+W<<2)+uint32(_consts[8])))
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(eM)+uint32(_consts[9]))))
	if g8 <= V {
		C = B
		goto g
	}
	eN = eM + 25567233
	if V != 0 {
		goto cR
	}
	cb = eN
cS:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if ha != 0 {
		goto cT
	}
	eR = 0
cU:
	C = eR
g:
	aY = C
cV:
	if aY == 0 {
		goto ac
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(cc == 0)|base.B2i32(cc != eS) != 0 {
		cg = cc
		ch = eS
		goto T
	}
	eT = 1
	cd = f + eT
	ce = aY + eT
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if aZ == 0 {
		cg = aZ
		ch = cf
		goto T
	}
	eU = 1
	if aZ == cf {
		cd = cd + eU
		ce = ce + eU
		goto cW
	}
	cg = aZ
	ch = cf
T:
	if cg-ch != 0 {
		V = V + 1
		goto cL
	}
cX:
	if base.B2i32(l2 != 80)|base.B2i32(6 < uint32(e-65)) == 0 {
		goto cY
	}
	ci = base.I32_extend8_s(eE)
	if ci < 0 {
		goto cZ
	}
	if l2 == 80 {
		goto c0
	}
	eW = 8541563
c1:
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, c, e, eW, 0, l4, l5, ci, hc)
	a = m.M
	b = m.StepsLeft
	goto a
ck:
	hC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = hC
	goto a
cl:
	g0 = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(g0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
cr:
	if bZ&1 == 0 {
		e = am
		goto c
	}
	m.StepsLeft = b - 1
	ex = Fn8531(m, q, b1)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ey != 0 {
		eu = ey
		ev = an
		bZ = ex
		goto cm
	}
	ez = ex
	goto cs
co:
	b0 = aU | 32
	goto cp
ct:
	e = aW - 16
	goto c
cu:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	e = g2 | aW<<8 - 20736
	goto c
cv:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	e = g3 | (aW<<16 | g4<<8) - 7077888
	goto c
cw:
	e = eB<<8 | eC<<16 | eA
	goto c
cx:
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	goto cy
cA:
	eG = int32(uint32(eE) >> 7)
	goto cB
cC:
	eH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	goto a
cD:
	T = 157
	U = -4096
	goto k
cE:
	T = 213
	U = -8192
	goto k
cF:
	T = 217
	U = -12288
	goto k
cG:
	T = 221
	U = -16384
	goto k
cH:
	eI = b2 + 25567233
	goto cI
cJ:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(b3 == 0)|base.B2i32(b3 != eJ) != 0 {
		b7 = b3
		b8 = eJ
		goto U
	}
	eK = 1
	b4 = f + eK
	b5 = k + eK
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if aX == 0 {
		b7 = aX
		b8 = b6
		goto U
	}
	eL = 1
	if aX == b6 {
		b4 = b4 + eL
		b5 = b5 + eL
		goto c2
	}
	b7 = aX
	b8 = b6
U:
	if b7-b8 == 0 {
		goto cX
	}
	goto cK
cM:
	W = 157
	X = -4096
	goto l
cN:
	W = 213
	X = -8192
	goto l
cO:
	W = 217
	X = -12288
	goto l
cP:
	W = 221
	X = -16384
	goto l
cQ:
	aY = 0
	goto cV
cR:
	b9 = eN
	eO = V + 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g9 = Fn1018(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eP = g9 + b9 + ca
	eQ = eO - ca
	if uint32(ca) < uint32(eQ) {
		b9 = eP
		eO = eQ
		goto c3
	}
	cb = eP
	goto cS
cT:
	eR = cb
	goto cU
cY:
	eV = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	goto a
cZ:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, c, e, 8541563, base.B2i32(l2 == 80), l4, l5, ci, hb)
	a = m.M
	b = m.StepsLeft
	goto a
c0:
	eW = 8555944
	goto c1
aw:
	if cj&1 == 0 {
		d = ao
		goto b
	}
	m.StepsLeft = b - 1
	e3 = Fn8531(m, s, cl)
	a = m.M
	b = m.StepsLeft
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if e4 != 0 {
		e0 = e4
		e1 = ap
		cj = e3
		goto ar
	}
	e5 = e3
	goto ax
at:
	ck = a0 | 32
	goto au
ay:
	d = a2 - 16
	goto b
az:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	d = he | a2<<8 - 20736
	goto b
aA:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	d = hf | (a2<<16 | hg<<8) - 7077888
	goto b
aB:
	d = e7<<8 | e8<<16 | e6
	goto b
aC:
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	Y = 157
	Z = -4096
	goto i
aF:
	Y = 213
	Z = -8192
	goto i
aG:
	Y = 217
	Z = -12288
	goto i
aH:
	Y = 221
	Z = -16384
	goto i
aI:
	fa = cm + 25567233
	goto aJ
aK:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(cn == 0)|base.B2i32(cn != fb) != 0 {
		cr = cn
		cs = fb
		goto V
	}
	fc = 1
	co = f + fc
	cp = l + fc
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if a3 == 0 {
		cr = a3
		cs = cq
		goto V
	}
	fd = 1
	if a3 == cq {
		co = co + fd
		cp = cp + fd
		goto c4
	}
	cr = a3
	cs = cq
V:
	if cr-cs == 0 {
		goto aZ
	}
	goto aL
aM:
	fe = 251
	goto aN
aO:
	ff = -28672
	goto aP
aR:
	aq = 157
	ar = -4096
	goto o
aS:
	aq = 213
	ar = -8192
	goto o
aT:
	cu = 217
	goto aU
aV:
	cv = -12288
	goto aW
B:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, c, fq, ep, base.B2i32(l2 == 80), l4, l5, hp, hq)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	fq = d
	goto B
ab:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if hs == 0 {
		goto c5
	}
c6:
	fy = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(fy)
	*(*int32)(unsafe.Add(a, uint32(l0))) = fy
	goto h
c5:
	ht = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ht)
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hu)
	if l3 != 0 {
		goto c7
	}
	ft = 26
c8:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = hw
	fv = -1
	if 65535 < uint32(fu) {
		goto c9
	}
	fw = fv
da:
	if fu == 2097152 {
		goto db
	}
	fx = fw
dc:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hv + fx
	goto c6
c7:
	ft = 7
	goto c8
c9:
	fw = -2
	goto da
db:
	fx = fv
	goto dc
Y:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cF
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(hz)
	if l3 != 0 {
		goto dd
	}
	fz = 26
de:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fz
	fA = -1
	if 65535 < uint32(a5) {
		goto df
	}
	fB = fA
dg:
	if a5 == 2097152 {
		goto dh
	}
	fC = fB
di:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fC + cG
	goto Z
dd:
	fz = 7
	goto de
df:
	fB = -2
	goto dg
dh:
	fC = fA
	goto di
}
func Fn4474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g3, i, g4, g5, I, cS, E, g6, g7, g8, g9, ha, hb, bm, cT, hc int32
	var cU, hd, he, c, cV, hf, bn, hg, hh, cW, bo, cX, F, bp, hi, cY int32
	var cZ, aW, hj, bq, c0, p, hk, br, k, c1, hl, q, hm, c2, l, j int32
	var hn, ho, G, J, aX, ao, aY, c3, c4, ap, aZ, hp, hq, c5, hr, K int32
	var hs, bs, ht, ac, hu, c6, hv, hw, aq, c7, hx, hy, hz, hA, hB, c8 int32
	var hC, c9, da, bt, hD, bu, hE, hF, db, dc, dd, hG, hH, bv, de, df int32
	var dg, hI, dh, di, hJ, hK, hL, ad, hM, bw, hN, ae, hO, dj, hP, hQ int32
	var ar, dk, hR, hS, hT, hU, hV, L, dl, bx, by, e, bz, bA, dm, dn int32
	var do, hW, as, dp, dq, hX, hY, hZ, h0, dr, ds, h1, h2, dt, h3, bB int32
	var h4, du, bC, dv, h5, h6, dw, dx, h7, h8, at, dy, dz, dA, dB, h9 int32
	var au, dC, dD, ia, ib, ic, id, dE, dF, ie, ig, dG, ih, bD, ii, dH int32
	var bE, dI, ij, ik, dJ, dK, il, im, av, in, bF, dL, bG, n, bH, bI int32
	var io, dM, dN, dO, ip, aw, dP, dQ, iq, ir, is, it, dR, dS, iu, iv int32
	var dT, iw, bJ, ix, dU, bK, dV, iy, iz, dW, dX, iA, iB, ax, ay, a0 int32
	var dY, dZ, az, a1, iC, iD, d0, iE, N, iF, bL, iG, af, iH, d1, iI int32
	var iJ, aA, d2, iK, iL, iM, iN, iO, iP, a2, bM, d3, iQ, iR, bN, iS int32
	var iT, a3, z, iU, iV, iW, d4, d5, d6, d7, bO, bP, iX, d8, d9, ea int32
	var eb, iY, ec, iZ, i0, i1, i2, ag, i3, bQ, i4, ah, i5, ed, i6, i7 int32
	var aB, ee, i8, i9, ja, jb, jc, O, ef, bR, bS, f, bT, bU, eg, eh int32
	var ei, jd, aC, ej, ek, je, jf, jg, jh, el, em, ji, jj, en, jk, bV int32
	var jl, eo, bW, ep, jm, jn, eq, er, jo, jp, aD, jq, es, r, et, P int32
	var jr, js, jt, ju, eu, jv, jw, jx, jy, jz, ev, bX, a4, ew, ex, ey int32
	var bY, bZ, jA, ez, b0, jB, b1, eA, b2, o, b3, b4, jC, eB, eC, eD int32
	var jD, aE, eE, eF, jE, jF, jG, jH, eG, eH, jI, jJ, eI, jK, b5, jL int32
	var eJ, b6, eK, jM, jN, eL, eM, jO, jP, aF, Q, eN, jQ, R, jR, jS int32
	var aG, A, jT, jU, H, a5, eO, b7, a6, eP, eQ, aH, a7, jV, jW, eR int32
	var jX, S, jY, b8, jZ, ai, j0, eS, j1, j2, aI, eT, j3, j4, j5, j6 int32
	var j7, eU, j8, b9, ca, eV, eW, j9, ka, eX, eY, eZ, e0, kb, kc, cb int32
	var e1, cc, kd, ke, aj, kf, cd, kg, ak, kh, e2, ki, kj, aJ, e3, kk int32
	var kl, km, kn, ko, T, e4, e5, ce, g, aK, e6, s, e7, U, kp, kq int32
	var kr, ks, e8, kt, ku, kv, kw, kx, e9, cf, a8, fa, fb, fc, cg, ch int32
	var ky, fd, ci, fe, ff, fg, fh, kz, aL, fi, fj, kA, kB, kC, kD, fk int32
	var fl, kE, kF, fm, kG, cj, kH, fn, ck, fo, kI, kJ, fp, fq, kK, kL int32
	var aM, kM, cl, fr, fs, t, aN, kN, ft, u, fu, V, kO, kP, kQ, kR int32
	var fv, kS, kT, kU, kV, kW, fw, cm, a9, fx, fy, fz, cn, co, kX, fA int32
	var cp, kY, B, kZ, W, ba, fB, aO, bb, fC, fD, aP, bc, k0, k1, fE int32
	var k2, X, cq, k3, k4, fF, k5, cr, k6, k7, bd, fG, cs, fH, fI, fJ int32
	var k8, k9, fK, be, C, la, lb, lc, fL, fM, fN, fO, ct, cu, ld, fP int32
	var cv, fQ, fR, le, lf, fS, al, cw, lg, lh, fT, li, cx, lj, Y, fU int32
	var fV, cy, h, aQ, fW, v, fX, Z, lk, ll, lm, ln, fY, lo, lp, lq int32
	var lr, ls, fZ, cz, bf, f0, f1, f2, cA, cB, lt, f3, cC, lu, f4, w int32
	var f5, aa, lv, lw, lx, ly, f6, lz, lA, lB, lC, lD, f7, cD, bg, f8 int32
	var f9, ga, cE, cF, lE, gb, cG, lF, cH, gc, gd, x, aR, lG, ge, y int32
	var gf, ab, lH, lI, lJ, lK, gg, lL, lM, lN, lO, lP, gh, cI, bh, gi int32
	var gj, gk, cJ, cK, lQ, gl, cL, gm, gn, gp, gq, lR, gr, cM, gs, gt int32
	var lS, lT, gu, gv, lU, lV, lW, lX, aS, lY, gw, gx, lZ, gy, l3, l4 int32
	var l5, d, l6, gz, gA, gB, l7, l8, gC, gD, gE, l9, ma, gF, gG, bi int32
	var gH, gI, gJ, mb, mc, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, md int32
	var cN, D, bj, me, cO, mf, gU, gV, mg, aT, mh, am, aU, bk, mi, cP int32
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, cQ, mt, aV, mu, mv, mw int32
	var mx, my, mz, mA, mB, mC, bl, mD int32
	var gW, gX, gY, mE, gZ, mF, g0, mG, g1, mH, g2, an, cR int64
	_, _, _, _ = hp, iC, jV, k0
	g3 = m.G0
	i = g3 - 48
	m.G0 = i
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(g4) < uint32(g5) {
		goto ah
	}
C:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8618683
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	mC = m.G0
	bl = mC - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(bl))) = cO
	m.StepsLeft = b - 1
	mD = Fn10873(m, 8584077, bl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = mD
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	I = i + 36
	m.StepsLeft = b - 1
	Fn4698(m, I, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gW = Fn4943(m, l2, I, 0)
	a = m.M
	b = m.StepsLeft
	if gW&-4294967296 != -489626271744 {
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(i)+32)) = uint32(gW)
	cS = 24
	E = l1 + cS
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = i + cS
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(g8) <= uint32(g7) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4698(m, I, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gX = Fn4943(m, l2, I, 0)
	a = m.M
	b = m.StepsLeft
	if gX&-4294967296 != -489626271744 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*uint32)(unsafe.Add(a, uint32(i)+20)) = uint32(gX)
	g9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(hb) <= uint32(ha) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4698(m, I, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gY = Fn4943(m, l2, I, 0)
	a = m.M
	b = m.StepsLeft
	if gY&-4294967296 != -489626271744 {
		goto r
	}
	bm = i + 32
	cT = i + 20
	hc = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = E
	*(*uint32)(unsafe.Add(a, uint32(i)+44)) = uint32(gY)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = hc
	cU = i + 44
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if hd == 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	md = Fn2013(m, l1, bm, cT, cU)
	a = m.M
	b = m.StepsLeft
	cN = l2
	D = i
	bj = md
ak:
	if bj != 0 {
		goto al
	}
am:
	mw = *(*int32)(unsafe.Add(a, uint32(D)+36))
	mx = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(mw))) = mx
	my = *(*int32)(unsafe.Add(a, uint32(D)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(my))) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(D)+24))
	mB = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mB
	m.G0 = D + 48
	m.StepsLeft = b
	return base.B2i32(bj != 0)
aj:
	he = m.G0
	c = he - 160
	m.G0 = c
	cV = *(*int32)(unsafe.Add(a, uint32(bm)))
	hf = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if hf != 0 {
		goto an
	}
	gQ = l2
	gR = c
	gS = cV
	gT = i
ao:
	m.G0 = gR + 160
	cN = gQ
	D = gT
	bj = gS
	goto ak
an:
	bn = *(*int32)(unsafe.Add(a, uint32(cU)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hg&16 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cW = Fn5955(m, bn, l1)
	a = m.M
	b = m.StepsLeft
	bo = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cX
	if cW != 0 {
		F = bo
		goto D
	}
	gK = bo
	gL = l2
	gM = c
	gN = 0
	gO = cX
	gP = i
aq:
	*(*int32)(unsafe.Add(a, uint32(gK))) = gO
	gQ = gL
	gR = gM
	gS = gN
	gT = gP
	goto ao
D:
	bp = *(*int32)(unsafe.Add(a, uint32(cT)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hi&16 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	cY = Fn5955(m, bp, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cZ
	if cY != 0 {
		goto E
	}
	gF = F
	gG = l2
	bi = c
	gH = 0
	gI = cZ
	gJ = i
as:
	*(*int32)(unsafe.Add(a, uint32(gF))) = gI
	mb = *(*int32)(unsafe.Add(a, uint32(bi)+148))
	mc = *(*int32)(unsafe.Add(a, uint32(bi)+152))
	gK = mb
	gL = gG
	gM = bi
	gN = gH
	gO = mc
	gP = gJ
	goto aq
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = E
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = hh
	F = E
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(bm)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hj&16 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	bq = Fn5955(m, aW, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bq
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c0
	if bq != 0 {
		p = bq
		goto F
	}
	gC = F
	gD = 0
	gE = c0
au:
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gF = l9
	gG = l2
	bi = c
	gH = gD
	gI = ma
	gJ = i
	goto as
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bp
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 148
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25954168
	hk = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(hk)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 343597383688
	br = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 | 1
	k = c + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c1&1024 == 0 {
		goto av
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eN&1024 == 0 {
		goto aw
	}
	kY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if eN&64 != 0 {
		goto ax
	}
	B = kY
ay:
	kZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c1&64 != 0 {
		goto az
	}
	W = kZ
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+144))
	fB = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if fB == 0 {
		goto aB
	}
	lf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(lf) < uint32(fB) {
		goto s
	}
	fS = 0
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(al) <= 1073741822 {
		goto aC
	}
aD:
	if l1 != 0 {
		goto aE
	}
aF:
	d = fS
a:
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	switch l6 - 1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
t:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	gC = l7
	gD = d
	gE = l8
	goto au
at:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aW
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + 136
	p = aW
	goto F
d:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if gu == gv {
		goto aI
	}
	if 1073741823 <= uint32(gu-gv) {
		goto aJ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if l3 == 1 {
		goto aK
	}
	m.StepsLeft = b - 1
	l5 = Fn5138(m, c+8, gy, 0)
	a = m.M
	b = m.StepsLeft
	d = l5
	goto a
b:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lT + 1
	goto d
G:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lS == 1 {
		goto aL
	}
	*(*uint16)(unsafe.Add(a, uint32(gt+cM<<1))) = uint16(gs)
	goto b
aM:
	gr = H + cc
	cM = cb
	goto G
H:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if lR == 1 {
		goto aN
	}
	*(*uint16)(unsafe.Add(a, uint32(gq+gp<<1))) = uint16(gn)
	goto b
aO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	hl = Fn5134(m, c+8)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		goto aQ
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c2&64 != 0 {
		goto aR
	}
	l = hm
aS:
	j = *(*int32)(unsafe.Add(a, uint32(c)+132))
	hn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ho&64 != 0 {
		goto aT
	}
	G = hn
aU:
	J = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if c2&1024 == 0 {
		goto aV
	}
	if aX == 0 {
		goto aW
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(i2) < uint32(aX) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ag) <= 1073741822 {
		goto aX
	}
aY:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto aZ
	}
a0:
	d = 0
	goto a
aQ:
	d = 0
	goto a
aR:
	l = q + 8
	goto aS
aT:
	G = j + 8
	goto aU
aV:
	if aX == 0 {
		goto a1
	}
	hL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(hL) < uint32(aX) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ad) <= 1073741822 {
		goto a2
	}
a3:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != 0 {
		goto a4
	}
a5:
	d = 0
	goto a
a1:
	ao = 0
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aY == ao {
		goto I
	}
	c3 = 0
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	gZ = mE * base.I64_extend_i32_u(aY-base.B2i32(aY != c3))
	c4 = base.I32_wrap_i64(int64(uint64(gZ) >> 32))
	if c4 != 0 {
		goto a6
	}
	ap = base.I32_wrap_i64(gZ)
a7:
	aZ = aY + ap
	hp = base.B2i32(uint32(aZ) < uint32(ap))
	if uint32(aZ) < uint32(ap) {
		goto I
	}
	if c4 == 0 {
		goto a8
	}
I:
	if l1 != 0 {
		goto a9
	}
ba:
	d = ao
	goto a
a8:
	if uint32(aZ) < uint32(ap) {
		goto bb
	}
	K = aZ
bc:
	if uint32(K) <= 1073741822 {
		goto bd
	}
be:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto bf
	}
bg:
	d = ao
	goto a
a6:
	ap = c3
	goto a7
a9:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = hq + c5
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = hr - c5
	goto ba
bh:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(hw) < uint32(K) {
		goto bi
	}
bj:
	if uint32(bs) < uint32(K) {
		goto bk
	}
	aq = bs
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hx == 1 {
		goto bm
	}
	if uint32(aq) <= uint32(c7) {
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	hB = Fn1106(m, k, aq-hA)
	a = m.M
	b = m.StepsLeft
	if hB != 0 {
		goto i
	}
	d = ao
	goto a
bb:
	K = 0
	goto bc
bd:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	bs = K + hs
	ht = base.B2i32(uint32(bs) < uint32(K))
	if ht == 0 {
		goto bh
	}
	goto be
bf:
	hu = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(ac)+160)) = hu + c6
	m.StepsLeft = b - 1
	Fn1069(m, ac, 129, 0)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	*(*int32)(unsafe.Add(a, uint32(ac)+160)) = hv - c6
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = K
	goto bj
bk:
	aq = 0
	goto bl
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if hC != 1 {
		goto bn
	}
	dh = c8
	di = G
bo:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	*(*uint16)(unsafe.Add(a, uint32(hJ+dh<<1))) = uint16(hK)
	goto b
bm:
	if uint32(aq) <= uint32(c7) {
		goto i
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	hz = Fn1105(m, k, aq-hy)
	a = m.M
	b = m.StepsLeft
	if hz != 0 {
		goto i
	}
	d = ao
	goto a
bn:
	c9 = 0
	da = c8
	bt = G
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = 1
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	*(*uint16)(unsafe.Add(a, uint32(hD+da<<(uint(bu)%32)))) = uint16(hE)
	hF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	db = hF + bu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dd = dc << (uint(bu) % 32)
	if dd != 0 {
		goto bq
	}
br:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = hH + dc
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	de = bt + 2
	df = 1
	dg = c9 + df
	hI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(dg) < uint32(hI-df) {
		c9 = dg
		da = bv
		bt = de
		goto bp
	}
	dh = bv
	di = de
	goto bo
bq:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, hG+db<<1, l, dd)
	goto br
f:
	L = 0
	m.StepsLeft = b - 1
	dl = Fn2007(m, j, J, L)
	a = m.M
	b = m.StepsLeft
	if L <= dl {
		goto bs
	}
	bG = L
bt:
	n = c + 8
	bH = 1
	bI = G + bG<<(uint(bH)%32)
	io = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dM = io - bG
	dN = c + 12
	dO = bI + dM<<(uint(bH)%32)
	ip = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if ip != bH {
		bJ = bI
		goto J
	}
	if dM == 0 {
		goto bu
	}
	aw = bI
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32(dP) <= 255 {
		goto bw
	}
	m.StepsLeft = b - 1
	iw = Fn5134(m, n)
	a = m.M
	b = m.StepsLeft
	if iw != 0 {
		bJ = aw
		goto J
	}
	ax = 0
j:
	if ax != 0 {
		goto d
	}
	d = L
	goto a
bx:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(hQ) < uint32(ad) {
		goto by
	}
bz:
	if uint32(bw) < uint32(ad) {
		goto bA
	}
	ar = bw
bB:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hR == 1 {
		goto bC
	}
	if uint32(ar) <= uint32(dk) {
		goto f
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	hV = Fn1106(m, k, ar-hU)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		goto f
	}
	d = 0
	goto a
a2:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	bw = ad + hM
	hN = base.B2i32(uint32(bw) < uint32(ad))
	if hN == 0 {
		goto bx
	}
	goto a3
a4:
	hO = *(*int32)(unsafe.Add(a, uint32(ae)+160))
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+160)) = hO + dj
	m.StepsLeft = b - 1
	Fn1069(m, ae, 129, 0)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+160))
	*(*int32)(unsafe.Add(a, uint32(ae)+160)) = hP - dj
	goto a5
by:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ad
	goto bz
bA:
	ar = 0
	goto bB
bC:
	if uint32(ar) <= uint32(dk) {
		goto f
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	hT = Fn1105(m, k, ar-hS)
	a = m.M
	b = m.StepsLeft
	if hT != 0 {
		goto f
	}
	d = 0
	goto a
bs:
	bx = L
	by = dl
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 8
	bz = 1
	bA = G + bx<<(uint(bz)%32)
	dm = by - bx
	dn = c + 12
	do = bA + dm<<(uint(bz)%32)
	hW = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if hW != bz {
		bB = bA
		goto K
	}
	if dm == 0 {
		goto bE
	}
	as = bA
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if uint32(dp) <= 255 {
		goto bG
	}
	m.StepsLeft = b - 1
	h3 = Fn5134(m, e)
	a = m.M
	b = m.StepsLeft
	if h3 != 0 {
		bB = as
		goto K
	}
	at = 0
k:
	if at == 0 {
		d = L
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dz = c + 12
	dA = 1
	dB = l + dy<<(uint(dA)%32)
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if h9 != dA {
		bD = l
		goto L
	}
	if dy == 0 {
		goto bH
	}
	au = l
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if uint32(dC) <= 255 {
		goto bJ
	}
	m.StepsLeft = b - 1
	ih = Fn5134(m, e)
	a = m.M
	b = m.StepsLeft
	if ih != 0 {
		bD = au
		goto L
	}
	av = 0
l:
	if av == 0 {
		d = L
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bF = in + by
	m.StepsLeft = b - 1
	dL = Fn2007(m, j, J, bF)
	a = m.M
	b = m.StepsLeft
	if 0 <= dL {
		bx = bF
		by = dL
		goto bD
	}
	bG = bF
	goto bt
M:
	at = 1
	goto k
K:
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	du = do - bB
	bC = int32(uint32(du) >> 1)
	dv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(h4) < uint32(bC+dv) {
		goto bK
	}
	dw = dv
bL:
	dx = du & -2
	if dx != 0 {
		goto bM
	}
bN:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h8 + bC
	goto M
bE:
	at = 1
	goto k
bG:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dq == hX {
		goto bO
	}
	dr = dp
	ds = dq
bP:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(h1+ds))) = uint8(dr)
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h2 + 1
	dt = as + 2
	if uint32(dt) < uint32(do) {
		as = dt
		goto bF
	}
	goto M
bO:
	m.StepsLeft = b - 1
	hY = Fn1105(m, dn, 1)
	a = m.M
	b = m.StepsLeft
	if hY != 0 {
		hZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
		h0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
		dr = h0
		ds = hZ
		goto bP
	}
	at = 0
	goto k
bK:
	m.StepsLeft = b - 1
	h5 = Fn1106(m, dn, bC)
	a = m.M
	b = m.StepsLeft
	if h5 != 0 {
		h6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
		dw = h6
		goto bL
	}
	at = 0
	goto k
bM:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, h7+dw<<1, bB, dx)
	goto bN
N:
	av = 1
	goto l
L:
	ii = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dH = dB - bD
	bE = int32(uint32(dH) >> 1)
	dI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(ii) < uint32(bE+dI) {
		goto bQ
	}
	dJ = dI
bR:
	dK = dH & -2
	if dK != 0 {
		goto bS
	}
bT:
	im = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = im + bE
	goto N
bH:
	av = 1
	goto l
bJ:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dD == ia {
		goto bU
	}
	dE = dC
	dF = dD
bV:
	ie = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(ie+dF))) = uint8(dE)
	ig = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ig + 1
	dG = au + 2
	if uint32(dG) < uint32(dB) {
		au = dG
		goto bI
	}
	goto N
bU:
	m.StepsLeft = b - 1
	ib = Fn1105(m, dz, 1)
	a = m.M
	b = m.StepsLeft
	if ib != 0 {
		ic = *(*int32)(unsafe.Add(a, uint32(e)+16))
		id = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
		dE = id
		dF = ic
		goto bV
	}
	av = 0
	goto l
bQ:
	m.StepsLeft = b - 1
	ij = Fn1106(m, dz, bE)
	a = m.M
	b = m.StepsLeft
	if ij != 0 {
		ik = *(*int32)(unsafe.Add(a, uint32(e)+16))
		dJ = ik
		goto bR
	}
	av = 0
	goto l
bS:
	il = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, il+dJ<<1, bD, dK)
	goto bT
O:
	ax = 1
	goto j
J:
	ix = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dU = dO - bJ
	bK = int32(uint32(dU) >> 1)
	dV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(ix) < uint32(bK+dV) {
		goto bW
	}
	dW = dV
bX:
	dX = dU & -2
	if dX != 0 {
		goto bY
	}
bZ:
	iB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = iB + bK
	goto O
bu:
	ax = 1
	goto j
bw:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dQ == iq {
		goto b0
	}
	dR = dP
	dS = dQ
b1:
	iu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iu+dS))) = uint8(dR)
	iv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = iv + 1
	dT = aw + 2
	if uint32(dT) < uint32(dO) {
		aw = dT
		goto bv
	}
	goto O
b0:
	m.StepsLeft = b - 1
	ir = Fn1105(m, dN, 1)
	a = m.M
	b = m.StepsLeft
	if ir != 0 {
		is = *(*int32)(unsafe.Add(a, uint32(n)+16))
		it = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
		dR = it
		dS = is
		goto b1
	}
	ax = 0
	goto j
bW:
	m.StepsLeft = b - 1
	iy = Fn1106(m, dN, bK)
	a = m.M
	b = m.StepsLeft
	if iy != 0 {
		iz = *(*int32)(unsafe.Add(a, uint32(n)+16))
		dW = iz
		goto bX
	}
	ax = 0
	goto j
bY:
	iA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	base.MemoryCopy(m, iA+dW<<1, bJ, dX)
	goto bZ
aW:
	ay = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a0 == ay {
		goto P
	}
	dY = 0
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	g0 = mF * base.I64_extend_i32_u(a0-base.B2i32(a0 != dY))
	dZ = base.I32_wrap_i64(int64(uint64(g0) >> 32))
	if dZ != 0 {
		goto b2
	}
	az = base.I32_wrap_i64(g0)
b3:
	a1 = a0 + az
	iC = base.B2i32(uint32(a1) < uint32(az))
	if uint32(a1) < uint32(az) {
		goto P
	}
	if dZ == 0 {
		goto b4
	}
P:
	if l1 != 0 {
		goto b5
	}
b6:
	d = ay
	goto a
b4:
	if uint32(a1) < uint32(az) {
		goto b7
	}
	N = a1
b8:
	if uint32(N) <= 1073741822 {
		goto b9
	}
ca:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != 0 {
		goto cb
	}
cc:
	d = ay
	goto a
b2:
	az = dY
	goto b3
b5:
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = iD + d0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	iE = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = iE - d0
	goto b6
cd:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(iJ) < uint32(N) {
		goto ce
	}
cf:
	if uint32(bL) < uint32(N) {
		goto cg
	}
	aA = bL
ch:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if iK == 1 {
		goto ci
	}
	if uint32(aA) <= uint32(d2) {
		goto m
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	iO = Fn1106(m, k, aA-iN)
	a = m.M
	b = m.StepsLeft
	if iO != 0 {
		goto m
	}
	d = ay
	goto a
b7:
	N = 0
	goto b8
b9:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	bL = N + iF
	iG = base.B2i32(uint32(bL) < uint32(N))
	if iG == 0 {
		goto cd
	}
	goto ca
cb:
	iH = *(*int32)(unsafe.Add(a, uint32(af)+160))
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(af)+160)) = iH + d1
	m.StepsLeft = b - 1
	Fn1069(m, af, 129, 0)
	a = m.M
	b = m.StepsLeft
	iI = *(*int32)(unsafe.Add(a, uint32(af)+160))
	*(*int32)(unsafe.Add(a, uint32(af)+160)) = iI - d1
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = N
	goto cf
cg:
	aA = 0
	goto ch
m:
	iP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iP != 1 {
		goto cj
	}
	ec = G
ck:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(ec))))
	*(*uint16)(unsafe.Add(a, uint32(iZ+i0<<1))) = uint16(i1)
	goto b
ci:
	if uint32(aA) <= uint32(d2) {
		goto m
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	iM = Fn1105(m, k, aA-iL)
	a = m.M
	b = m.StepsLeft
	if iM != 0 {
		goto m
	}
	d = ay
	goto a
cj:
	if l != 0 {
		goto cl
	}
	a2 = 1
cm:
	bM = G
	d3 = 0
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = 1
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	*(*uint16)(unsafe.Add(a, uint32(iQ+iR<<(uint(bN)%32)))) = uint16(iS)
	iT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = iT + bN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a3
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if iU == bN {
		goto co
	}
	d4 = z + a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d4
	if uint32(d4) < uint32(z) {
		goto aP
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d5 != 0 {
		goto cp
	}
	d6 = 2
cq:
	d7 = a3<<1 + d6
	if uint32(z) <= 15 {
		goto cr
	}
	m.StepsLeft = b - 1
	Fn316(m, a2, z, d7, z)
	a = m.M
	b = m.StepsLeft
u:
	d9 = bM + 2
	ea = 1
	eb = d3 + ea
	iY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(eb) < uint32(iY-ea) {
		bM = d9
		d3 = eb
		goto cn
	}
	ec = d9
	goto ck
cl:
	a2 = l
	goto cm
co:
	if z != 0 {
		goto cs
	}
ct:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iW + z
	goto u
cs:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, iV+a3, l, z)
	goto ct
cp:
	d6 = d5
	goto cq
cr:
	if z == 0 {
		goto u
	}
	bO = a2
	bP = d7
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(iX)
	d8 = bO + 1
	if uint32(d8) < uint32(z+a2) {
		bO = d8
		bP = bP + 2
		goto cu
	}
	goto u
e:
	O = 0
	m.StepsLeft = b - 1
	ef = Fn2007(m, j, J, O)
	a = m.M
	b = m.StepsLeft
	if O <= ef {
		goto cv
	}
	b2 = O
cw:
	o = c + 8
	b3 = 1
	b4 = G + b2<<(uint(b3)%32)
	jC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eB = jC - b2
	eC = c + 12
	eD = b4 + eB<<(uint(b3)%32)
	jD = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if jD != b3 {
		b5 = b4
		goto Q
	}
	if eB == 0 {
		goto cx
	}
	aE = b4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32(eE) <= 255 {
		goto cz
	}
	m.StepsLeft = b - 1
	jK = Fn5134(m, o)
	a = m.M
	b = m.StepsLeft
	if jK != 0 {
		b5 = aE
		goto Q
	}
	aF = 0
n:
	if aF != 0 {
		goto d
	}
	d = O
	goto a
cA:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(i7) < uint32(ag) {
		goto cB
	}
cC:
	if uint32(bQ) < uint32(ag) {
		goto cD
	}
	aB = bQ
cE:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if i8 == 1 {
		goto cF
	}
	if uint32(aB) <= uint32(ee) {
		goto e
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	jc = Fn1106(m, k, aB-jb)
	a = m.M
	b = m.StepsLeft
	if jc != 0 {
		goto e
	}
	d = 0
	goto a
aX:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	bQ = ag + i3
	i4 = base.B2i32(uint32(bQ) < uint32(ag))
	if i4 == 0 {
		goto cA
	}
	goto aY
aZ:
	i5 = *(*int32)(unsafe.Add(a, uint32(ah)+160))
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+160)) = i5 + ed
	m.StepsLeft = b - 1
	Fn1069(m, ah, 129, 0)
	a = m.M
	b = m.StepsLeft
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)+160))
	*(*int32)(unsafe.Add(a, uint32(ah)+160)) = i6 - ed
	goto a0
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ag
	goto cC
cD:
	aB = 0
	goto cE
cF:
	if uint32(aB) <= uint32(ee) {
		goto e
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ja = Fn1105(m, k, aB-i9)
	a = m.M
	b = m.StepsLeft
	if ja != 0 {
		goto e
	}
	d = 0
	goto a
cv:
	bR = O
	bS = ef
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + 8
	bT = 1
	bU = G + bR<<(uint(bT)%32)
	eg = bS - bR
	eh = c + 12
	ei = bU + eg<<(uint(bT)%32)
	jd = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if jd != bT {
		bV = bU
		goto R
	}
	if eg == 0 {
		goto cH
	}
	aC = bU
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if uint32(ej) <= 255 {
		goto cJ
	}
	m.StepsLeft = b - 1
	jk = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if jk != 0 {
		bV = aC
		goto R
	}
	aD = 0
o:
	if aD == 0 {
		d = O
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	es = l + jq
	r = es - l
	et = c + 12
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if jr == 1 {
		goto cK
	}
	jx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(jx-P) < uint32(r) {
		goto cL
	}
	ev = P
cM:
	bX = ev + r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bX
	if uint32(bX) < uint32(P) {
		goto cN
	}
	if l != 0 {
		goto cO
	}
	a4 = 1
cP:
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ew != 0 {
		goto cQ
	}
	ex = 2
cR:
	ey = P<<1 + ex
	if uint32(r) <= 15 {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn315(m, a4, r, ey, bX-P)
	a = m.M
	b = m.StepsLeft
v:
	b0 = 1
S:
	if b0 == 0 {
		d = O
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = jB + bS
	m.StepsLeft = b - 1
	eA = Fn2007(m, j, J, b1)
	a = m.M
	b = m.StepsLeft
	if 0 <= eA {
		bR = b1
		bS = eA
		goto cG
	}
	b2 = b1
	goto cw
T:
	aD = 1
	goto o
R:
	jl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eo = ei - bV
	bW = int32(uint32(eo) >> 1)
	ep = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(jl) < uint32(bW+ep) {
		goto cT
	}
	eq = ep
cU:
	er = eo & -2
	if er != 0 {
		goto cV
	}
cW:
	jp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jp + bW
	goto T
cH:
	aD = 1
	goto o
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+16))
	je = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ek == je {
		goto cX
	}
	el = ej
	em = ek
cY:
	ji = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ji+em))) = uint8(el)
	jj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jj + 1
	en = aC + 2
	if uint32(en) < uint32(ei) {
		aC = en
		goto cI
	}
	goto T
cX:
	m.StepsLeft = b - 1
	jf = Fn1105(m, eh, 1)
	a = m.M
	b = m.StepsLeft
	if jf != 0 {
		jg = *(*int32)(unsafe.Add(a, uint32(f)+16))
		jh = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
		el = jh
		em = jg
		goto cY
	}
	aD = 0
	goto o
cT:
	m.StepsLeft = b - 1
	jm = Fn1106(m, eh, bW)
	a = m.M
	b = m.StepsLeft
	if jm != 0 {
		jn = *(*int32)(unsafe.Add(a, uint32(f)+16))
		eq = jn
		goto cU
	}
	aD = 0
	goto o
cV:
	jo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, jo+eq<<1, bV, er)
	goto cW
cN:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	js = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(js) < uint32(r+P) {
		goto cZ
	}
	eu = P
c0:
	if r != 0 {
		goto c1
	}
c2:
	jw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jw + r
	goto v
cZ:
	m.StepsLeft = b - 1
	jt = Fn1105(m, et, r)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		ju = *(*int32)(unsafe.Add(a, uint32(f)+16))
		eu = ju
		goto c0
	}
	b0 = 0
	goto S
c1:
	jv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, jv+eu, l, r)
	goto c2
cL:
	m.StepsLeft = b - 1
	jy = Fn1106(m, et, r)
	a = m.M
	b = m.StepsLeft
	if jy != 0 {
		jz = *(*int32)(unsafe.Add(a, uint32(f)+16))
		ev = jz
		goto cM
	}
	b0 = 0
	goto S
cO:
	a4 = l
	goto cP
cQ:
	ex = ew
	goto cR
cS:
	if l == es {
		goto v
	}
	bY = ey
	bZ = a4
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(jA)
	ez = bZ + 1
	if uint32(ez) < uint32(r+a4) {
		bY = bY + 2
		bZ = ez
		goto c3
	}
	goto v
U:
	aF = 1
	goto n
Q:
	jL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	eJ = eD - b5
	b6 = int32(uint32(eJ) >> 1)
	eK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(jL) < uint32(b6+eK) {
		goto c4
	}
	eL = eK
c5:
	eM = eJ & -2
	if eM != 0 {
		goto c6
	}
c7:
	jP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jP + b6
	goto U
cx:
	aF = 1
	goto n
cz:
	eF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if eF == jE {
		goto c8
	}
	eG = eE
	eH = eF
c9:
	jI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(jI+eH))) = uint8(eG)
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jJ + 1
	eI = aE + 2
	if uint32(eI) < uint32(eD) {
		aE = eI
		goto cy
	}
	goto U
c8:
	m.StepsLeft = b - 1
	jF = Fn1105(m, eC, 1)
	a = m.M
	b = m.StepsLeft
	if jF != 0 {
		jG = *(*int32)(unsafe.Add(a, uint32(o)+16))
		jH = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
		eG = jH
		eH = jG
		goto c9
	}
	aF = 0
	goto n
c4:
	m.StepsLeft = b - 1
	jM = Fn1106(m, eC, b6)
	a = m.M
	b = m.StepsLeft
	if jM != 0 {
		jN = *(*int32)(unsafe.Add(a, uint32(o)+16))
		eL = jN
		goto c5
	}
	aF = 0
	goto n
c6:
	jO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	base.MemoryCopy(m, jO+eL<<1, b5, eM)
	goto c7
aw:
	m.StepsLeft = b - 1
	jQ = Fn5134(m, c+8)
	a = m.M
	b = m.StepsLeft
	if jQ == 0 {
		goto da
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+156))
	jR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if jS&64 != 0 {
		goto db
	}
	aG = jR
dc:
	A = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if jU&64 != 0 {
		goto dd
	}
	H = jT
de:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if eO == 0 {
		goto df
	}
	ke = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(ke) < uint32(eO) {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(aj) <= 1073741822 {
		goto dg
	}
dh:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 0 {
		goto di
	}
dj:
	d = 0
	goto a
da:
	d = 0
	goto a
db:
	aG = R + 8
	goto dc
dd:
	H = A + 8
	goto de
df:
	b7 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if a6 == b7 {
		goto V
	}
	eP = 0
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(R)+4)))
	g1 = mG * base.I64_extend_i32_u(a6-base.B2i32(a6 != eP))
	eQ = base.I32_wrap_i64(int64(uint64(g1) >> 32))
	if eQ != 0 {
		goto dk
	}
	aH = base.I32_wrap_i64(g1)
dl:
	a7 = a6 + aH
	jV = base.B2i32(uint32(a7) < uint32(aH))
	if uint32(a7) < uint32(aH) {
		goto V
	}
	if eQ == 0 {
		goto dm
	}
V:
	if l1 != 0 {
		goto dn
	}
do:
	d = b7
	goto a
dm:
	if uint32(a7) < uint32(aH) {
		goto dp
	}
	S = a7
dq:
	if uint32(S) <= 1073741822 {
		goto dr
	}
ds:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != 0 {
		goto dt
	}
du:
	d = b7
	goto a
dk:
	aH = eP
	goto dl
dn:
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	eR = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = jW + eR
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = jX - eR
	goto do
dv:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(j2) < uint32(S) {
		goto dw
	}
dx:
	if uint32(b8) < uint32(S) {
		goto dy
	}
	aI = b8
dz:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if j3 == 1 {
		goto dA
	}
	if uint32(aI) <= uint32(eT) {
		goto p
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	j7 = Fn1106(m, k, aI-j6)
	a = m.M
	b = m.StepsLeft
	if j7 != 0 {
		goto p
	}
	d = 0
	goto a
dp:
	S = 0
	goto dq
dr:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	b8 = S + jY
	jZ = base.B2i32(uint32(b8) < uint32(S))
	if jZ == 0 {
		goto dv
	}
	goto ds
dt:
	j0 = *(*int32)(unsafe.Add(a, uint32(ai)+160))
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+160)) = j0 + eS
	m.StepsLeft = b - 1
	Fn1069(m, ai, 129, 0)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int32)(unsafe.Add(a, uint32(ai)+160))
	*(*int32)(unsafe.Add(a, uint32(ai)+160)) = j1 - eS
	goto du
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = S
	goto dx
dy:
	aI = 0
	goto dz
p:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if j8 == 1 {
		gr = H
		cM = eU
		goto G
	}
	b9 = 0
	ca = eU
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(H+b9))))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if j9 == 1 {
		goto dC
	}
	*(*uint16)(unsafe.Add(a, uint32(eW+ca<<1))) = uint16(eV)
dD:
	ka = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = 1
	eY = ka + eX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e0 = eZ << (uint(eX) % 32)
	if e0 != 0 {
		goto dE
	}
dF:
	kc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cb = kc + eZ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cb
	e1 = 1
	cc = b9 + e1
	kd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(cc) < uint32(kd-e1) {
		b9 = cc
		ca = cb
		goto dB
	}
	goto aM
dA:
	if uint32(aI) <= uint32(eT) {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	j5 = Fn1105(m, k, aI-j4)
	a = m.M
	b = m.StepsLeft
	if j5 != 0 {
		goto p
	}
	d = 0
	goto a
dC:
	*(*uint8)(unsafe.Add(a, uint32(ca+eW))) = uint8(eV)
	goto dD
dE:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, kb+eY<<1, aG, e0)
	goto dF
g:
	T = 0
	m.StepsLeft = b - 1
	e4 = Fn2007(m, A, a5, T)
	a = m.M
	b = m.StepsLeft
	if T <= e4 {
		goto dG
	}
	fs = T
dH:
	t = c + 8
	aN = H + fs
	kN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ft = H + kN
	u = ft - aN
	fu = c + 12
	V = *(*int32)(unsafe.Add(a, uint32(t)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if kO == 1 {
		goto dI
	}
	kU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(kU-V) < uint32(u) {
		goto dJ
	}
	fw = V
dK:
	cm = fw + u
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cm
	if uint32(cm) < uint32(V) {
		goto dL
	}
	if aN != 0 {
		goto dM
	}
	a9 = 1
dN:
	fx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if fx != 0 {
		goto dO
	}
	fy = 2
dP:
	fz = V<<1 + fy
	if uint32(u) <= 15 {
		goto dQ
	}
	m.StepsLeft = b - 1
	Fn315(m, a9, u, fz, cm-V)
	a = m.M
	b = m.StepsLeft
w:
	cp = 1
W:
	if cp != 0 {
		goto d
	}
	d = T
	goto a
dR:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(kj) < uint32(aj) {
		goto dS
	}
dT:
	if uint32(cd) < uint32(aj) {
		goto dU
	}
	aJ = cd
dV:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if kk == 1 {
		goto dW
	}
	if uint32(aJ) <= uint32(e3) {
		goto g
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ko = Fn1106(m, k, aJ-kn)
	a = m.M
	b = m.StepsLeft
	if ko != 0 {
		goto g
	}
	d = 0
	goto a
dg:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	cd = aj + kf
	kg = base.B2i32(uint32(cd) < uint32(aj))
	if kg == 0 {
		goto dR
	}
	goto dh
di:
	kh = *(*int32)(unsafe.Add(a, uint32(ak)+160))
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(ak)+160)) = kh + e2
	m.StepsLeft = b - 1
	Fn1069(m, ak, 129, 0)
	a = m.M
	b = m.StepsLeft
	ki = *(*int32)(unsafe.Add(a, uint32(ak)+160))
	*(*int32)(unsafe.Add(a, uint32(ak)+160)) = ki - e2
	goto dj
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aj
	goto dT
dU:
	aJ = 0
	goto dV
dW:
	if uint32(aJ) <= uint32(e3) {
		goto g
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	km = Fn1105(m, k, aJ-kl)
	a = m.M
	b = m.StepsLeft
	if km != 0 {
		goto g
	}
	d = 0
	goto a
dG:
	e5 = T
	ce = e4
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + 8
	aK = H + e5
	e6 = H + ce
	s = e6 - aK
	e7 = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kp = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if kp == 1 {
		goto dY
	}
	kv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(kv-U) < uint32(s) {
		goto dZ
	}
	e9 = U
d0:
	cf = e9 + s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cf
	if uint32(cf) < uint32(U) {
		goto d1
	}
	if aK != 0 {
		goto d2
	}
	a8 = 1
d3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fa != 0 {
		goto d4
	}
	fb = 2
d5:
	fc = U<<1 + fb
	if uint32(s) <= 15 {
		goto d6
	}
	m.StepsLeft = b - 1
	Fn315(m, a8, s, fc, cf-U)
	a = m.M
	b = m.StepsLeft
x:
	ci = 1
X:
	if ci == 0 {
		d = T
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ff = c + 12
	fg = 1
	fh = aG + fe<<(uint(fg)%32)
	kz = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if kz != fg {
		cj = aG
		goto Y
	}
	if fe == 0 {
		goto d7
	}
	aL = aG
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if uint32(fi) <= 255 {
		goto d9
	}
	m.StepsLeft = b - 1
	kG = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if kG != 0 {
		cj = aL
		goto Y
	}
	aM = 0
q:
	if aM == 0 {
		d = T
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cl = kM + ce
	m.StepsLeft = b - 1
	fr = Fn2007(m, A, a5, cl)
	a = m.M
	b = m.StepsLeft
	if 0 <= fr {
		e5 = cl
		ce = fr
		goto dX
	}
	fs = cl
	goto dH
d1:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	kq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(kq) < uint32(s+U) {
		goto ea
	}
	e8 = U
eb:
	if s != 0 {
		goto ec
	}
ed:
	ku = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ku + s
	goto x
ea:
	m.StepsLeft = b - 1
	kr = Fn1105(m, e7, s)
	a = m.M
	b = m.StepsLeft
	if kr != 0 {
		ks = *(*int32)(unsafe.Add(a, uint32(g)+16))
		e8 = ks
		goto eb
	}
	ci = 0
	goto X
ec:
	kt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, kt+e8, aK, s)
	goto ed
dZ:
	m.StepsLeft = b - 1
	kw = Fn1106(m, e7, s)
	a = m.M
	b = m.StepsLeft
	if kw != 0 {
		kx = *(*int32)(unsafe.Add(a, uint32(g)+16))
		e9 = kx
		goto d0
	}
	ci = 0
	goto X
d2:
	a8 = aK
	goto d3
d4:
	fb = fa
	goto d5
d6:
	if aK == e6 {
		goto x
	}
	cg = fc
	ch = a8
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(ky)
	fd = ch + 1
	if uint32(fd) < uint32(s+a8) {
		cg = cg + 2
		ch = fd
		goto ee
	}
	goto x
Z:
	aM = 1
	goto q
Y:
	kH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fn = fh - cj
	ck = int32(uint32(fn) >> 1)
	fo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(kH) < uint32(ck+fo) {
		goto ef
	}
	fp = fo
eg:
	fq = fn & -2
	if fq != 0 {
		goto eh
	}
ei:
	kL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kL + ck
	goto Z
d7:
	aM = 1
	goto q
d9:
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if fj == kA {
		goto ej
	}
	fk = fi
	fl = fj
ek:
	kE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(kE+fl))) = uint8(fk)
	kF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kF + 1
	fm = aL + 2
	if uint32(fm) < uint32(fh) {
		aL = fm
		goto d8
	}
	goto Z
ej:
	m.StepsLeft = b - 1
	kB = Fn1105(m, ff, 1)
	a = m.M
	b = m.StepsLeft
	if kB != 0 {
		kC = *(*int32)(unsafe.Add(a, uint32(g)+16))
		kD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
		fk = kD
		fl = kC
		goto ek
	}
	aM = 0
	goto q
ef:
	m.StepsLeft = b - 1
	kI = Fn1106(m, ff, ck)
	a = m.M
	b = m.StepsLeft
	if kI != 0 {
		kJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fp = kJ
		goto eg
	}
	aM = 0
	goto q
eh:
	kK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, kK+fp<<1, cj, fq)
	goto ei
dL:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	kP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(kP) < uint32(u+V) {
		goto el
	}
	fv = V
em:
	if u != 0 {
		goto en
	}
eo:
	kT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = kT + u
	goto w
el:
	m.StepsLeft = b - 1
	kQ = Fn1105(m, fu, u)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		kR = *(*int32)(unsafe.Add(a, uint32(t)+16))
		fv = kR
		goto em
	}
	cp = 0
	goto W
en:
	kS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	base.MemoryCopy(m, kS+fv, aN, u)
	goto eo
dJ:
	m.StepsLeft = b - 1
	kV = Fn1106(m, fu, u)
	a = m.M
	b = m.StepsLeft
	if kV != 0 {
		kW = *(*int32)(unsafe.Add(a, uint32(t)+16))
		fw = kW
		goto dK
	}
	cp = 0
	goto W
dM:
	a9 = aN
	goto dN
dO:
	fy = fx
	goto dP
dQ:
	if aN == ft {
		goto w
	}
	cn = fz
	co = a9
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(kX)
	fA = co + 1
	if uint32(fA) < uint32(u+a9) {
		cn = cn + 2
		co = fA
		goto ep
	}
	goto w
ax:
	B = Q + 8
	goto ay
az:
	W = p + 8
	goto aA
aB:
	aO = 0
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bb == aO {
		goto aa
	}
	fC = 0
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+4)))
	g2 = mH * base.I64_extend_i32_u(bb-base.B2i32(bb != fC))
	fD = base.I32_wrap_i64(int64(uint64(g2) >> 32))
	if fD != 0 {
		goto eq
	}
	aP = base.I32_wrap_i64(g2)
er:
	bc = bb + aP
	k0 = base.B2i32(uint32(bc) < uint32(aP))
	if uint32(bc) < uint32(aP) {
		goto aa
	}
	if fD == 0 {
		goto es
	}
aa:
	if l1 != 0 {
		goto et
	}
eu:
	d = aO
	goto a
es:
	if uint32(bc) < uint32(aP) {
		goto ev
	}
	X = bc
ew:
	if uint32(X) <= 1073741822 {
		goto ex
	}
ey:
	if l1 != 0 {
		goto ez
	}
eA:
	d = aO
	goto a
eq:
	aP = fC
	goto er
et:
	k1 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = k1 + fE
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = k2 - fE
	goto eu
eB:
	if X != 0 {
		goto eC
	}
eD:
	if uint32(cq) < uint32(X) {
		goto eE
	}
	cr = cq
eF:
	if uint32(cr) < 81 {
		goto ab
	}
	m.StepsLeft = b - 1
	k6 = Fn1105(m, k, cr-8)
	a = m.M
	b = m.StepsLeft
	if k6 != 0 {
		goto ab
	}
	d = aO
	goto a
ev:
	X = 0
	goto ew
ex:
	cq = X + 8
	k3 = base.B2i32(uint32(cq) < uint32(X))
	if k3 == 0 {
		goto eB
	}
	goto ey
ez:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = k4 + fF
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = k5 - fF
	goto eA
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = X
	goto eD
ab:
	k7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if k7 == 1 {
		gm = W
		goto H
	}
	if B != 0 {
		goto eG
	}
	bd = 1
eH:
	fG = aO
	cs = W
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if k8 == 1 {
		goto eJ
	}
	*(*uint16)(unsafe.Add(a, uint32(fJ+fI<<1))) = uint16(fH)
eK:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fK = 1
	be = k9 + fK
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = be
	C = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	la = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if la == fK {
		goto eL
	}
	fL = C + be
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fL
	if uint32(fL) < uint32(C) {
		goto aO
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fM != 0 {
		goto eM
	}
	fN = 2
eN:
	fO = be<<1 + fN
	if uint32(C) <= 15 {
		goto eO
	}
	m.StepsLeft = b - 1
	Fn316(m, bd, C, fO, C)
	a = m.M
	b = m.StepsLeft
y:
	cv = 1
	fQ = cs + cv
	fR = fG + cv
	le = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(fR) < uint32(le-cv) {
		fG = fR
		cs = fQ
		goto eI
	}
	gm = fQ
	goto H
eE:
	cr = 0
	goto eF
eG:
	bd = B
	goto eH
eJ:
	*(*uint8)(unsafe.Add(a, uint32(fI+fJ))) = uint8(fH)
	goto eK
eL:
	if C != 0 {
		goto eP
	}
eQ:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lc + C
	goto y
eP:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, lb+be, B, C)
	goto eQ
eM:
	fN = fM
	goto eN
eO:
	if C == 0 {
		goto y
	}
	ct = bd
	cu = fO
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(ld)
	fP = ct + 1
	if uint32(fP) < uint32(C+bd) {
		ct = fP
		cu = cu + 2
		goto eR
	}
	goto y
s:
	Y = 0
	m.StepsLeft = b - 1
	fU = Fn2007(m, p, ba, Y)
	a = m.M
	b = m.StepsLeft
	if Y <= fU {
		goto eS
	}
	gd = Y
eT:
	x = c + 8
	aR = gd + W
	lG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ge = W + lG
	y = ge - aR
	gf = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if lH == 1 {
		goto eU
	}
	lN = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(lN-ab) < uint32(y) {
		goto eV
	}
	gh = ab
eW:
	cI = gh + y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cI
	if uint32(cI) < uint32(ab) {
		goto eX
	}
	if aR != 0 {
		goto eY
	}
	bh = 1
eZ:
	gi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if gi != 0 {
		goto e0
	}
	gj = 2
e1:
	gk = ab<<1 + gj
	if uint32(y) <= 15 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn315(m, bh, y, gk, cI-ab)
	a = m.M
	b = m.StepsLeft
z:
	cL = 1
ac:
	if cL != 0 {
		goto d
	}
	d = Y
	goto a
e3:
	if al != 0 {
		goto e4
	}
e5:
	if uint32(cw) < uint32(al) {
		goto e6
	}
	cx = cw
e7:
	if uint32(cx) < 81 {
		goto s
	}
	m.StepsLeft = b - 1
	lj = Fn1105(m, k, cx-8)
	a = m.M
	b = m.StepsLeft
	if lj != 0 {
		goto s
	}
	d = fS
	goto a
aC:
	cw = al + 8
	lg = base.B2i32(uint32(cw) < uint32(al))
	if lg == 0 {
		goto e3
	}
	goto aD
aE:
	lh = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = lh + fT
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = li - fT
	goto aF
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = al
	goto e5
e6:
	cx = 0
	goto e7
eS:
	fV = Y
	cy = fU
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = c + 8
	aQ = fV + W
	fW = cy + W
	v = fW - aQ
	fX = c + 12
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if lk == 1 {
		goto e9
	}
	lq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(lq-Z) < uint32(v) {
		goto fa
	}
	fZ = Z
fb:
	cz = fZ + v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cz
	if uint32(cz) < uint32(Z) {
		goto fc
	}
	if aQ != 0 {
		goto fd
	}
	bf = 1
fe:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f0 != 0 {
		goto ff
	}
	f1 = 2
fg:
	f2 = Z<<1 + f1
	if uint32(v) <= 15 {
		goto fh
	}
	m.StepsLeft = b - 1
	Fn315(m, bf, v, f2, cz-Z)
	a = m.M
	b = m.StepsLeft
A:
	cC = 1
ad:
	if cC == 0 {
		d = Y
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f4 = B + lu
	w = f4 - B
	f5 = c + 12
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if lv == 1 {
		goto fi
	}
	lB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(lB-aa) < uint32(w) {
		goto fj
	}
	f7 = aa
fk:
	cD = f7 + w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cD
	if uint32(cD) < uint32(aa) {
		goto fl
	}
	if B != 0 {
		goto fm
	}
	bg = 1
fn:
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f8 != 0 {
		goto fo
	}
	f9 = 2
fp:
	ga = aa<<1 + f9
	if uint32(w) <= 15 {
		goto fq
	}
	m.StepsLeft = b - 1
	Fn315(m, bg, w, ga, cD-aa)
	a = m.M
	b = m.StepsLeft
B:
	cG = 1
ae:
	if cG == 0 {
		d = Y
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cH = lF + cy
	m.StepsLeft = b - 1
	gc = Fn2007(m, p, ba, cH)
	a = m.M
	b = m.StepsLeft
	if 0 <= gc {
		fV = cH
		cy = gc
		goto e8
	}
	gd = cH
	goto eT
fc:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	ll = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ll) < uint32(v+Z) {
		goto fr
	}
	fY = Z
fs:
	if v != 0 {
		goto ft
	}
fu:
	lp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = lp + v
	goto A
fr:
	m.StepsLeft = b - 1
	lm = Fn1105(m, fX, v)
	a = m.M
	b = m.StepsLeft
	if lm != 0 {
		ln = *(*int32)(unsafe.Add(a, uint32(h)+16))
		fY = ln
		goto fs
	}
	cC = 0
	goto ad
ft:
	lo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, lo+fY, aQ, v)
	goto fu
fa:
	m.StepsLeft = b - 1
	lr = Fn1106(m, fX, v)
	a = m.M
	b = m.StepsLeft
	if lr != 0 {
		ls = *(*int32)(unsafe.Add(a, uint32(h)+16))
		fZ = ls
		goto fb
	}
	cC = 0
	goto ad
fd:
	bf = aQ
	goto fe
ff:
	f1 = f0
	goto fg
fh:
	if aQ == fW {
		goto A
	}
	cA = f2
	cB = bf
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	*(*uint16)(unsafe.Add(a, uint32(cA))) = uint16(lt)
	f3 = cB + 1
	if uint32(f3) < uint32(v+bf) {
		cA = cA + 2
		cB = f3
		goto fv
	}
	goto A
fl:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	lw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(lw) < uint32(w+aa) {
		goto fw
	}
	f6 = aa
fx:
	if w != 0 {
		goto fy
	}
fz:
	lA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = lA + w
	goto B
fw:
	m.StepsLeft = b - 1
	lx = Fn1105(m, f5, w)
	a = m.M
	b = m.StepsLeft
	if lx != 0 {
		ly = *(*int32)(unsafe.Add(a, uint32(h)+16))
		f6 = ly
		goto fx
	}
	cG = 0
	goto ae
fy:
	lz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, lz+f6, B, w)
	goto fz
fj:
	m.StepsLeft = b - 1
	lC = Fn1106(m, f5, w)
	a = m.M
	b = m.StepsLeft
	if lC != 0 {
		lD = *(*int32)(unsafe.Add(a, uint32(h)+16))
		f7 = lD
		goto fk
	}
	cG = 0
	goto ae
fm:
	bg = B
	goto fn
fo:
	f9 = f8
	goto fp
fq:
	if B == f4 {
		goto B
	}
	cE = ga
	cF = bg
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(lE)
	gb = cF + 1
	if uint32(gb) < uint32(w+bg) {
		cE = cE + 2
		cF = gb
		goto fA
	}
	goto B
eX:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	lI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(lI) < uint32(y+ab) {
		goto fB
	}
	gg = ab
fC:
	if y != 0 {
		goto fD
	}
fE:
	lM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = lM + y
	goto z
fB:
	m.StepsLeft = b - 1
	lJ = Fn1105(m, gf, y)
	a = m.M
	b = m.StepsLeft
	if lJ != 0 {
		lK = *(*int32)(unsafe.Add(a, uint32(x)+16))
		gg = lK
		goto fC
	}
	cL = 0
	goto ac
fD:
	lL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryCopy(m, lL+gg, aR, y)
	goto fE
eV:
	m.StepsLeft = b - 1
	lO = Fn1106(m, gf, y)
	a = m.M
	b = m.StepsLeft
	if lO != 0 {
		lP = *(*int32)(unsafe.Add(a, uint32(x)+16))
		gh = lP
		goto eW
	}
	cL = 0
	goto ac
eY:
	bh = aR
	goto eZ
e0:
	gj = gi
	goto e1
e2:
	if aR == ge {
		goto z
	}
	cJ = gk
	cK = bh
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	*(*uint16)(unsafe.Add(a, uint32(cJ))) = uint16(lQ)
	gl = cK + 1
	if uint32(gl) < uint32(y+bh) {
		cJ = cJ + 2
		cK = gl
		goto fF
	}
	goto z
aN:
	*(*uint8)(unsafe.Add(a, uint32(gp+gq))) = uint8(gn)
	goto b
aL:
	*(*uint8)(unsafe.Add(a, uint32(gt+cM))) = uint8(gs)
	goto b
aI:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+112))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[2])))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+448))
	d = lX
	goto a
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(aS)+160))
	gw = 1
	*(*int32)(unsafe.Add(a, uint32(aS)+160)) = lY + gw
	gx = 0
	m.StepsLeft = b - 1
	Fn11038(m, aS, 129, gx, gw)
	a = m.M
	b = m.StepsLeft
	lZ = *(*int32)(unsafe.Add(a, uint32(aS)+160))
	*(*int32)(unsafe.Add(a, uint32(aS)+160)) = lZ - 1
	d = gx
	goto a
aK:
	m.StepsLeft = b - 1
	l4 = Fn5137(m, c+8, gy, 0)
	a = m.M
	b = m.StepsLeft
	d = l4
	goto a
af:
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	goto t
aH:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gA == br {
		goto t
	}
	gB = gA
	goto af
aG:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gz != br {
		gB = gz
		goto af
	}
	goto t
al:
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(bj) | -489626271744
	me = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	cO = me - 1
	mf = *(*int32)(unsafe.Add(a, uint32(cN)+88))
	gU = *(*int32)(unsafe.Add(a, uint32(mf)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	if uint32(gV) <= uint32(cO) {
		goto ai
	}
	mg = *(*int32)(unsafe.Add(a, uint32(gU)))
	aT = mg + cO<<3
	mh = m.G0
	am = mh - 16
	m.G0 = am
	an = *(*int64)(unsafe.Add(a, uint32(aT)))
	if uint64(an) < 18446743571198377984 {
		goto h
	}
	aU = base.I32_wrap_i64(an)
	bk = aU & -1048576
	mi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if mi != 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	mj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cP)+8))))
	if mj == 0 {
		goto h
	}
	mk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk+int32(uint32(aU)>>6)&16380-192)))))
	if int32(uint32(mk)>>(uint(int32(uint32(aU)>>3))%32))&1 != 0 {
		goto h
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+16)))
	if ml == 1 {
		goto fG
	}
fH:
	mq = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aU&-4096)+4)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, mq, aU, ms)
	a = m.M
	b = m.StepsLeft
h:
	cR = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = cR
	if uint64(cR) < 18446743571198377984 {
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR)&-1048576)))
	if cQ == 0 {
		goto ag
	}
	if 18446743571198377984 <= uint64(an) {
		goto fI
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aT
	m.StepsLeft = b - 1
	Fn1422(m, cQ, cQ, am+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = am + 16
	goto am
fG:
	mm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+68))
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo+172)))
	if mn != mp {
		goto h
	}
	goto fH
ag:
	if uint64(an) < 18446743571198377984 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(an)&-1048576)))
	if aV == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aT
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+273)))
	if mu != 1 {
		goto c
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	if aT == mv {
		goto fK
	}
	m.StepsLeft = b - 1
	Fn1413(m, aV, am+12)
	a = m.M
	b = m.StepsLeft
	goto c
fI:
	mt = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(an)&-1048576)))
	if mt != 0 {
		goto c
	}
	goto fJ
fK:
	*(*int32)(unsafe.Add(a, uint32(aV)+28)) = 0
	goto c
}
func Fn6416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, dT, c, dU, dV, dW, o, dX, dY, aG, dZ, b3, aH, aI, d0, b4 int32
	var T, b5, aJ, d1, d2, d3, d4, d5, d6, aK, b6, aL, d7, d8, d9, aM int32
	var ea, eb, U, ec, ed, b7, ee, E, aN, ef, eg, eh, ei, ej, g, b8 int32
	var aO, ek, el, em, en, eo, aP, b9, aQ, ep, eq, er, aR, es, et, V int32
	var eu, ev, ca, ew, F, cb, ex, cc, cd, ce, ey, ez, eA, eB, eC, eD int32
	var aS, cf, aT, eE, eF, eG, aU, eH, eI, W, eJ, eK, cg, eL, G, ch int32
	var eM, ci, eN, eO, eP, eQ, eR, aV, cj, aW, eS, eT, eU, aX, eV, eW int32
	var X, eX, eY, ck, eZ, aY, e0, e1, e2, aZ, e3, e4, e5, d, e6, e7 int32
	var e8, e9, fa, fb, a0, cl, a1, fc, fd, fe, a2, ff, fg, Y, fh, fi int32
	var cm, fj, cn, Z, a3, fk, fl, H, z, fm, a4, fn, a5, fo, fp, fq int32
	var fr, fs, ft, fu, fv, a6, co, a7, fw, fx, fy, a8, fz, fA, aa, fB int32
	var fC, cp, fD, cq, ab, fE, l, n, fF, I, s, a9, ac, fG, fH, ba int32
	var fI, cr, fJ, fK, fL, fM, bb, fN, fO, cs, ct, fP, cu, fQ, bc, fR int32
	var fS, fT, fU, cv, fV, cw, cx, fW, i, fX, fY, fZ, cy, f0, f1, f2 int32
	var cz, f3, f4, f5, f6, f7, f8, f9, bd, cA, be, ga, gb, gc, bf, gd int32
	var ge, ad, gf, gg, cB, gh, bg, gi, gj, gk, gl, cC, gm, gn, gp, gq int32
	var cD, ae, gr, gs, cE, gt, cF, gu, gv, bh, bi, bj, cG, cH, cI, r int32
	var gw, e, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, cJ, bk, cK, cL int32
	var gH, cM, bl, cN, cO, bm, cP, bn, gI, cQ, cR, gJ, af, gK, gL, bo int32
	var cS, gM, gN, gO, cT, gP, gQ, t, bp, gR, ag, ah, cU, bq, cV, br int32
	var cW, bs, gS, cX, cY, cZ, bt, bu, c0, bv, gT, bw, bx, c1, by, gU int32
	var c2, bz, c3, bA, gV, gW, gX, bB, gY, gZ, ai, g0, g1, c4, g2, bC int32
	var g3, g4, g5, c5, g6, g7, g8, g9, c6, bD, ha, c7, hb, hc, c8, hd int32
	var he, c9, da, hf, hg, bE, hh, hi, hj, hk, db, hl, dc, dd, hm, hn int32
	var de, ho, df, hp, hq, hr, dg, hs, ht, aj, hu, hv, hw, hx, hy, hz int32
	var dh, hA, hB, J, bF, bG, hC, hD, hE, bH, bI, hF, hG, ak, hH, K int32
	var hI, bJ, hJ, hK, hL, hM, v, w, p, j, A, hN, hO, hP, bK, di int32
	var bL, bM, bN, al, dj, bO, bP, h, am, f, dk, dl, hQ, dm, bQ, hR int32
	var hS, hT, hU, hV, hW, hX, an, bR, L, hY, hZ, dn, h0, h1, h2, do int32
	var ao, ap, dp, h3, dq, h4, h5, h6, h7, h8, h9, ia, aq, bS, ar, ib int32
	var bT, as, dr, bU, ic, x, at, id, N, au, bV, ds, ie, dt, du, av int32
	var aw, dv, bW, ig, ih, ii, ij, ik, il, im, in, ax, bX, ay, dw, io int32
	var ip, bY, iq, az, ir, B, is, O, aA, dx, y, C, P, dy, bZ, dz int32
	var dA, dB, dC, b0, dD, dE, aB, Q, dF, aC, dG, dH, aD, it, dI, iu int32
	var iv, aE, dJ, dK, iw, dL, ix, b1, q, k, iy, iz int32
	var u, D, aF, dM, iA, iB, iC, iD, iE, dN, iF, iG, iH, iI, iJ, iK int64
	var iL, iM, dO, iN, iO, iP, dP, dQ, iQ, R, iR, iS, S, iT, iU, iV int64
	var dR, dS, iW int64
	b2 = 0
	dT = m.G0
	c = dT - 544
	m.G0 = c
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 24
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dV
	if l1 == b2 {
		h = l0
		am = l2
		f = c
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 276
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = u
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+264)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = o
	dX = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+284)) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = o
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dW
	aG = c + 336
	dZ = m.G0
	b3 = dZ - 16
	m.G0 = b3
	*(*int64)(unsafe.Add(a, uint32(aG))) = u
	*(*int32)(unsafe.Add(a, uint32(aG)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = u
	m.G0 = b3 + 16
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = D
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = aH
	aI = c + 432
	d0 = m.G0
	b4 = d0 - 16
	m.G0 = b4
	*(*int64)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aI)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = D
	m.G0 = b4 + 16
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = aF
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+540)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = T
	m.StepsLeft = b - 1
	Fn4940(m, c+272, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6591(m, c+152)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if aJ == T {
		v = l0
		w = l2
		p = o
		j = c
		A = b5
		goto b
	}
	if aJ == 2 {
		goto O
	}
P:
	if aJ == 1 {
		goto Q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if d4 == 0 {
		goto R
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aK = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	b6 = aK & 3
	if 2 <= uint32(b6) {
		goto S
	}
	aM = aK & -4
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if ea&1 != 0 {
		goto T
	}
	U = aM
U:
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if ec&1 != 0 {
		goto V
	}
	b7 = U
W:
	ee = *(*int32)(unsafe.Add(a, uint32(b7+32)))
	E = ee
d:
	aN = 1
	ef = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ei != ej {
		v = l0
		w = l2
		p = o
		j = c
		A = aN
		goto b
	}
	g = c + 152
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aO == 1 {
		goto X
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if em == 0 {
		goto Y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	b9 = aP & 3
	if 2 <= uint32(b9) {
		goto Z
	}
	aR = aP & -4
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	if es&1 != 0 {
		goto aa
	}
	V = aR
ab:
	eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if eu&1 != 0 {
		goto ac
	}
	ca = V
ad:
	ew = *(*int32)(unsafe.Add(a, uint32(ca+32)))
	F = ew
e:
	cb = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if cb == 0 {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cd = cc
	ce = cc + 33
af:
	ey = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if uint32(b8) < uint32(ce+ey) {
		aZ = 1
		goto w
	}
	if aO == 1 {
		goto ag
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if eB == 0 {
		goto ah
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cf = aS & 3
	if 2 <= uint32(cf) {
		goto ai
	}
	aU = aS & -4
	eH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	if eH&1 != 0 {
		goto aj
	}
	W = aU
ak:
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if eJ&1 != 0 {
		goto al
	}
	cg = W
am:
	eL = *(*int32)(unsafe.Add(a, uint32(cg+32)))
	G = eL
f:
	ch = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if ch != 0 {
		goto an
	}
	ci = 0
ao:
	if base.B2i32(ci != b8)|base.B2i32(aO != 2) != 0 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if eN != 1 {
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if eO != 1 {
		goto g
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	if eP == 0 {
		goto ap
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cj = aV & 3
	if 2 <= uint32(cj) {
		goto aq
	}
	aX = aV & -4
	eV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	if eV&1 != 0 {
		goto ar
	}
	X = aX
as:
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if eX&1 != 0 {
		goto at
	}
	ck = X
au:
	eZ = *(*int32)(unsafe.Add(a, uint32(ck+32)))
	aY = eZ
x:
	e0 = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	if uint32(e2) <= uint32(int32(uint32(eQ-48)>>3)) {
		goto g
	}
	aZ = 1
w:
	if aZ != 0 {
		v = l0
		w = l2
		p = o
		j = c
		A = aN
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if e3 != 2 {
		goto y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if e4 != 1 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if e5 == 0 {
		v = l0
		w = l2
		p = o
		j = c
		A = aN
		goto b
	}
y:
	d = c + 152
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e6 == 1 {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if e9 == 0 {
		goto aw
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cl = a0 & 3
	if 2 <= uint32(cl) {
		goto ax
	}
	a2 = a0 & -4
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	if ff&1 != 0 {
		goto ay
	}
	Y = a2
az:
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if fh&1 != 0 {
		goto aA
	}
	cm = Y
aB:
	fj = *(*int32)(unsafe.Add(a, uint32(cm+32)))
	cn = fj
aC:
	Z = cn
j:
	a3 = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = Z
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = fl
	H = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = H
	z = c + 116
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = dM
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dM
	fm = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = fm + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if a4 != 0 {
		goto aD
	}
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a5 != 0 {
		goto aF
	}
aG:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fq == 1 {
		goto aH
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ft == 0 {
		goto aI
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a6 = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	co = a6 & 3
	if 2 <= uint32(co) {
		goto aJ
	}
	a8 = a6 & -4
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	if fz&1 != 0 {
		goto aK
	}
	aa = a8
aL:
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if fB&1 != 0 {
		goto aM
	}
	cp = aa
aN:
	fD = *(*int32)(unsafe.Add(a, uint32(cp+32)))
	cq = fD
aO:
	ab = cq
k:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fp
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = a3
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fE
	n = c + 84
	m.StepsLeft = b - 1
	fF = Fn6414(m, n)
	a = m.M
	b = m.StepsLeft
	if fF == l {
		bH = l
		bI = l
		goto z
	}
	I = c + 136
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	ac = c + 83
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a9)
	if l1 < a9 {
		goto aP
	}
	if l1 == 1 {
		goto A
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+52))
	bb = fM
aQ:
	fN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if bb != 0 {
		goto aR
	}
	cs = 0
aS:
	ct = *(*int32)(unsafe.Add(a, uint32(fN+(s-cs)<<2)))
	fP = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cu = 3
	fQ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	bc = fP + l1<<(uint(cu)%32) + fQ&(l1>>31)<<(uint(cu)%32)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+5)))
	if fR != 0 {
		goto aT
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fS)
	fT = *(*int32)(unsafe.Add(a, uint32(bc)))
	fU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(fU)+52))
	if cv != 0 {
		goto aU
	}
	cw = 0
aV:
	cx = cw + fT
aW:
	*(*int32)(unsafe.Add(a, uint32(I))) = cx
h:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if dg == 0 {
		goto aX
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 28
	ht = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ht
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a3
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(hu)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hs
	hv = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 25397120
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 84
	m.StepsLeft = b - 1
	hw = Fn5446(m, c+44)
	a = m.M
	b = m.StepsLeft
	if hw == aj {
		bF = l
		bG = l
		goto B
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	m.StepsLeft = b - 1
	hy = Fn6417(m, c+24, dg, hx)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		bF = l
		bG = l
		goto B
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if hz == 1 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	J = hB
l:
	bF = J
	bG = base.B2i32(J != 0)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 25455760
	hC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn1062(m, hC)
	a = m.M
	b = m.StepsLeft
	hD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	bH = bF
	bI = bG
z:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	ak = c + 112
	hH = m.G0
	K = hH - 16
	m.G0 = K
	hI = *(*int32)(unsafe.Add(a, uint32(ak)))
	iU = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(ak)+4))
	*(*int64)(unsafe.Add(a, uint32(K))) = iV
	m.StepsLeft = b - 1
	Fn2614(m, hI, K)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	if hJ != 0 {
		goto C
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bJ)+36))
	if uint32(hK) < 52428801 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn2610(m, bJ)
	a = m.M
	b = m.StepsLeft
C:
	m.G0 = K + 16
	hL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	v = l0
	w = l2
	p = bH
	j = c
	A = bI
b:
	*(*int32)(unsafe.Add(a, uint32(j)+272)) = 25432296
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+540)))
	if 3 <= uint32(hN) {
		goto aZ
	}
	hO = *(*int32)(unsafe.Add(a, uint32(j)+280))
	hP = *(*int32)(unsafe.Add(a, uint32(j)+276))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hP
	if A == 0 {
		goto a0
	}
	if p == 0 {
		h = v
		am = w
		f = j
		goto v
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	di = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(bK == 0)|base.B2i32(bK != di) != 0 {
		bO = bK
		bP = di
		goto D
	}
	bL = p + 1
	bM = 8597787
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if al == 0 {
		bO = al
		bP = bN
		goto D
	}
	dj = 1
	if al == bN {
		bL = bL + dj
		bM = bM + dj
		goto a1
	}
	bO = al
	bP = bN
D:
	if bO-bP != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	h = v
	am = w
	f = j
v:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dk != 0 {
		as = dk
		goto E
	}
	dR = *(*int64)(unsafe.Add(a, uint32(am)))
	dS = dR & -4294967296
	if dS != -498216206336 {
		goto a3
	}
	dn = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dR))))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	do = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.StepsLeft = b - 1
	ao = Fn1018(m, do)
	a = m.M
	b = m.StepsLeft
	ap = ao + 1
	m.StepsLeft = b - 1
	dp = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	if dp == dn {
		goto a4
	}
	ar = dp
a5:
	if ao != 0 {
		goto a6
	}
a7:
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+ao))) = uint8(ib)
	q = ar
	k = f
a:
	iy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	m.G0 = k + 544
	m.StepsLeft = b
	return q
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	b1 = 0
	if p == b1 {
		q = b1
		k = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	q = b1
	k = j
	goto a
O:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if d1 == 2 {
		v = l0
		w = l2
		p = o
		j = c
		A = b5
		goto b
	}
	goto P
Q:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	E = d3
	goto d
R:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	E = d5
	goto d
S:
	if b6 == 3 {
		goto i
	}
	aL = aK & -4
	d7 = 0
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	if d8&1 == d7 {
		E = aL
		goto d
	}
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	E = d9 & -8
	goto d
T:
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	U = eb & -8
	goto U
V:
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	b7 = ed & -8
	goto W
m:
	goto i
X:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+24))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	F = el
	goto e
Y:
	en = *(*int32)(unsafe.Add(a, uint32(g)+360))
	F = en
	goto e
Z:
	if b9 == 3 {
		goto m
	}
	aQ = aP & -4
	ep = 0
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	if eq&1 == ep {
		F = aQ
		goto e
	}
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	F = er & -8
	goto e
aa:
	et = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	V = et & -8
	goto ab
ac:
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	ca = ev & -8
	goto ad
ae:
	ex = *(*int32)(unsafe.Add(a, 8))
	cd = ex
	ce = 0
	goto af
ag:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	G = eA
	goto f
ah:
	eC = *(*int32)(unsafe.Add(a, uint32(g)+360))
	G = eC
	goto f
ai:
	if cf == 3 {
		goto m
	}
	aT = aS & -4
	eE = 0
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)))))
	if eF&1 == eE {
		G = aT
		goto f
	}
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)))))
	G = eG & -8
	goto f
aj:
	eI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	W = eI & -8
	goto ak
al:
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	cg = eK & -8
	goto am
ap:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 0
	goto w
an:
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = eM + 33
	goto ao
aq:
	if cj == 3 {
		goto m
	}
	aW = aV & -4
	eS = 0
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	if eT&1 == eS {
		aY = aW
		goto x
	}
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	aY = eU & -8
	goto x
ar:
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	X = eW & -8
	goto as
at:
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	ck = eY & -8
	goto au
av:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	Z = e8
	goto j
aw:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+360))
	Z = fa
	goto j
a8:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if cl == 3 {
		goto a8
	}
	a1 = a0 & -4
	fc = 0
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	if fd&1 == fc {
		cn = a1
		goto aC
	}
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	Z = fe & -8
	goto j
ay:
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	Y = fg & -8
	goto az
aA:
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	cm = fi & -8
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	fn = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = fn
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a5
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fo
	goto aG
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	ab = fs
	goto k
aI:
	fu = *(*int32)(unsafe.Add(a, uint32(d)+360))
	ab = fu
	goto k
a9:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if co == 3 {
		goto a9
	}
	a7 = a6 & -4
	fw = 0
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	if fx&1 == fw {
		cq = a7
		goto aO
	}
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	ab = fy & -8
	goto k
aK:
	fA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	aa = fA & -8
	goto aL
aM:
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	cp = fC & -8
	goto aN
A:
	fW = m.G0
	i = fW - 96
	m.G0 = i
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch fX - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(fH+52)))
	if ba != 0 {
		goto bc
	}
	cr = 0
bd:
	fJ = *(*int32)(unsafe.Add(a, uint32(fG+(s-cr)<<2)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if 0 <= fK+l1 {
		bb = ba
		goto aQ
	}
	goto A
bc:
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	cr = fI + 33
	goto bd
aR:
	fO = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	cs = fO + 33
	goto aS
aT:
	cx = 0
	goto aW
aU:
	fV = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cw = fV + 33
	goto aV
be:
	gr = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(gs+52)))
	if cE != 0 {
		goto bf
	}
	cF = 0
bg:
	gu = *(*int32)(unsafe.Add(a, uint32(gr+(s-cF)<<2)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	if uint32(ae) < uint32(gv) {
		goto h
	}
	bh = ae
	bi = b2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bh
	cG = bh << 3
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		goto h
	}
	cH = cG - 8
	cI = 1
	r = bj - cI
	gw = m.G0
	e = gw - 112
	m.G0 = e
	gx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch gx - cI {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	goto i
bm:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 96
	goto be
ba:
	gl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+52))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	cD = 3
	ae = (gl - (cC + gq<<(uint(cD)%32)) + -64) >> (uint(cD) % 32)
	goto n
bb:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fY != 1 {
		goto bn
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch fZ {
	case 0, 7:
		goto bo
	default:
	}
bn:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if f7 == 0 {
		goto bm
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cA = bd & 3
	if 2 <= uint32(cA) {
		goto bp
	}
	bf = bd & -4
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	if gd&1 != 0 {
		goto bq
	}
	ad = bf
br:
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if gf&1 != 0 {
		goto bs
	}
	cB = ad
bt:
	gh = *(*int32)(unsafe.Add(a, uint32(cB+32)))
	bg = gh
F:
	gi = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	ae = int32(uint32(f8-48)>>3) - gk
	goto n
bo:
	iA = *(*int64)(unsafe.Add(a, uint32(d)+272))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(d)+264))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(d)+248))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(d)+240))
	*(*int64)(unsafe.Add(a, uint32(i))) = iE
	dN = *(*int64)(unsafe.Add(a, uint32(d)+280))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dN
	iF = *(*int64)(unsafe.Add(a, uint32(d)+288))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = iF
	cy = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = cy
	if base.I32_wrap_i64(dN) != 0 {
		goto bu
	}
	cz = cy
bv:
	iG = *(*int64)(unsafe.Add(a, uint32(d)+324))
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(d)+316))
	*(*int64)(unsafe.Add(a, uint32(i)+76)) = iH
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+360))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+52))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	ae = cz - f6
	goto n
bu:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32, int32))(m, c+448, i+56)
	a = m.M
	b = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+72))
	cz = f2
	goto bv
bp:
	if cA == 3 {
		goto bl
	}
	be = bd & -4
	ga = 0
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	if gb&1 == ga {
		bg = be
		goto F
	}
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	bg = gc & -8
	goto F
bq:
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	ad = ge & -8
	goto br
bs:
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	cB = gg & -8
	goto bt
bf:
	gt = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	cF = gt + 33
	goto bg
bw:
	bD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(ha+52)))
	if c7 == 0 {
		goto bx
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	hd = *(*int32)(unsafe.Add(a, uint32((s-c8)<<2+bD-132)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	if uint32(he) <= uint32(r) {
		goto G
	}
	c9 = c8 + 33
by:
	da = *(*int32)(unsafe.Add(a, uint32(bD+(s-c9)<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(da)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bE = hf + hg&(r>>31)<<3 + cH
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bE+5))))
	if hh != 0 {
		goto bz
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bE+4))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(bE)))
	hk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	db = *(*int32)(unsafe.Add(a, uint32(hk)+52))
	if db != 0 {
		goto bA
	}
	dc = 0
bB:
	dd = dc + hj
bC:
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	goto h
bD:
	if bi != 0 {
		bh = r
		bi = bi + 1
		goto bh
	}
	goto bw
bE:
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	if S != iT {
		bj = r
		cG = cH
		goto bi
	}
	goto bD
bF:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 112
	goto bE
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+52))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	c6 = 3
	iS = *(*int64)(unsafe.Add(a, uint32(c5+g9<<(uint(c6)%32)+r<<(uint(c6)%32))+64))
	S = iS
	goto c
bk:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if gy != 1 {
		goto bG
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch gz {
	case 0, 7:
		goto bH
	default:
	}
bG:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = bz & 3
	if 2 <= uint32(c3) {
		goto bI
	}
	bB = bz & -4
	gY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	if gY&1 != 0 {
		goto bJ
	}
	ai = bB
bK:
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if g0&1 != 0 {
		goto bL
	}
	c4 = ai
bM:
	g2 = *(*int32)(unsafe.Add(a, uint32(c4+32)))
	bC = g2
H:
	g3 = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	iR = *(*int64)(unsafe.Add(a, uint32(c2+(g5+r^-1)<<3-48)))
	S = iR
	goto c
bH:
	iI = *(*int64)(unsafe.Add(a, uint32(d)+272))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(d)+264))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(d)+248))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(d)+240))
	*(*int64)(unsafe.Add(a, uint32(e))) = iM
	dO = *(*int64)(unsafe.Add(a, uint32(d)+280))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dO
	iN = *(*int64)(unsafe.Add(a, uint32(d)+288))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = iN
	gA = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = gA
	if base.I32_wrap_i64(dO) != 0 {
		goto bN
	}
bO:
	iO = *(*int64)(unsafe.Add(a, uint32(d)+324))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(d)+316))
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = iP
	gD = *(*int32)(unsafe.Add(a, uint32(d)+360))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+52))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	cJ = gG + r
	if cJ != 0 {
		goto bP
	}
bQ:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = dP
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = dP
	cR = e + 96
	gJ = m.G0
	af = gJ - 16
	m.G0 = af
	gK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gL = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(gK) < uint32(gL) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+296))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	m.StepsLeft = b - 1
	m.T0[gC].(func(*base.Module, int32, int32))(m, c+448, e+56)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(cK) < uint32(bk) {
		goto bS
	}
	cL = cK
bT:
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = gH
	bl = bk
	cN = cJ
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == cL {
		goto bF
	}
	cO = bl + 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cO
	bm = cM
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 1
	bn = bm + cP
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if gI&cP != 0 {
		bm = bn
		goto bV
	}
	cQ = cN - 1
	if cQ != 0 {
		cM = bn
		bl = cO
		cN = cQ
		goto bU
	}
	goto bQ
bS:
	cL = bk
	goto bT
bW:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(ag) <= uint32(ah) {
		S = R
		goto c
	}
	cU = 1
	bq = ah + cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if (ag-ah)&cU != 0 {
		goto bX
	}
	cX = cV
	cY = ah
bY:
	if bq == ag {
		S = R
		goto c
	}
	cZ = cX
	bt = cY
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bt + 1
	bu = cZ
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = 1
	bv = bu + c0
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gT&c0 != 0 {
		bu = bv
		goto b0
	}
	bw = bt + 2
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bw
	bx = bv
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	by = bx + c1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gU&c1 != 0 {
		bx = by
		goto b1
	}
	if bw != ag {
		cZ = by
		bt = bw
		goto bZ
	}
	S = R
	goto c
b2:
	gQ = m.G0
	t = gQ - 1056
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8532761
	bp = t + 32
	m.StepsLeft = b - 1
	Fn3720(m, bp, 8452071, t+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, gR, 8631474, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	bo = af + 4
	m.StepsLeft = b - 1
	Fn4698(m, bo, e)
	a = m.M
	b = m.StepsLeft
	cS = 0
	m.StepsLeft = b - 1
	gM = Fn4941(m, e, bo, cS)
	a = m.M
	b = m.StepsLeft
	if gM == cS {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	iQ = Fn4943(m, e, af+4, 0)
	a = m.M
	b = m.StepsLeft
	R = iQ
I:
	m.G0 = af + 16
	goto bW
b3:
	dQ = -523986010112
	gN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if gN == 0 {
		R = dQ
		goto I
	}
	m.StepsLeft = b - 1
	gO = Fn4942(m, e, cR)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto b2
	}
	cT = 0
	m.StepsLeft = b - 1
	gP = Fn4941(m, e, bo, cT)
	a = m.M
	b = m.StepsLeft
	if gP == cT {
		R = dQ
		goto I
	}
	goto b4
bX:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bq
	br = cV
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 1
	bs = br + cW
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if gS&cW != 0 {
		br = bs
		goto b5
	}
	cX = bs
	cY = bq
	goto bY
bI:
	if c3 == 3 {
		goto i
	}
	bA = bz & -4
	gV = 0
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	if gW&1 == gV {
		bC = bA
		goto H
	}
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	bC = gX & -8
	goto H
bJ:
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	ai = gZ & -8
	goto bK
bL:
	g1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	c4 = g1 & -8
	goto bM
G:
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	hm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	de = *(*int32)(unsafe.Add(a, uint32(hn+52)))
	if de != 0 {
		goto b6
	}
	df = 0
b7:
	hp = *(*int32)(unsafe.Add(a, uint32(hm+(s-df)<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	hr = r - hq
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(hr)
	goto h
bx:
	hb = *(*int32)(unsafe.Add(a, uint32(bD+s<<2)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	if uint32(r) < uint32(hc) {
		c9 = 0
		goto by
	}
	goto G
bz:
	dd = 0
	goto bC
bA:
	hl = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dc = hl + 33
	goto bB
b6:
	ho = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = ho + 33
	goto b7
aX:
	bH = l
	bI = 1
	goto z
aY:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dh == 0 {
		J = l
		goto l
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if hA&1 == 0 {
		J = l
		goto l
	}
	m.StepsLeft = b - 1
	Fn6684(m, dh)
	a = m.M
	b = m.StepsLeft
	J = l
	goto l
a2:
	q = p
	k = j
	goto a
E:
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if dr&16 == 0 {
		goto b8
	}
	x = as
	at = dr
b9:
	if at&1024 != 0 {
		goto ca
	}
	ip = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if at&64 != 0 {
		goto cb
	}
	bY = ip
cc:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = bY
	iq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = bY + iq<<1
	az = f + 152
	ir = m.G0
	B = ir - 16
	m.G0 = B
	is = *(*int32)(unsafe.Add(a, uint32(az)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = is - O
	if 2 <= uint32(aA) {
		goto cd
	}
	aC = 0
ce:
	dG = aC + 1
	m.StepsLeft = b - 1
	dH = Fn1061(m, dG)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		goto cf
	}
	aE = dH
	dJ = aA
cg:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = int32(uint32(dJ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	if O != 0 {
		goto ch
	}
	dK = 2
ci:
	m.StepsLeft = b - 1
	Fn324(m, dK, B+12, aE, B+8)
	a = m.M
	b = m.StepsLeft
	iw = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+aC))) = uint8(iw)
	dL = aE
cj:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = dL
	m.G0 = B + 16
	ix = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = ix
	k = f
	goto a
ck:
	m.StepsLeft = b - 1
	bT = Fn6046(m, h, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bT
	if bT != 0 {
		as = bT
		goto E
	}
	q = 0
	k = f
	goto a
a3:
	if dS != -523986010112 {
		goto ck
	}
	m.StepsLeft = b - 1
	dl = Fn1061(m, 10)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		L = dl
		goto J
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+112))
	dm = 0
	bQ = 10
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR+172)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+968))
	if hU != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3511(m, hQ+832)
	a = m.M
	b = m.StepsLeft
	switch dm {
	case 0:
		goto cl
	case 1:
		goto cm
	case 2:
		goto cn
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
J:
	hY = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+9)) = uint8(hY)
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(hZ)
	iW = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(L))) = iW
	q = L
	k = f
	goto a
co:
	if bR != 0 {
		L = bR
		goto J
	}
	q = 0
	k = f
	goto a
K:
	goto co
o:
	bR = 0
	goto K
p:
	if an != 0 {
		bR = an
		goto K
	}
	if h == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn6684(m, h)
	a = m.M
	b = m.StepsLeft
	goto o
cl:
	m.StepsLeft = b - 1
	hX = Fn1061(m, bQ)
	a = m.M
	b = m.StepsLeft
	an = hX
	goto p
cn:
	m.StepsLeft = b - 1
	hW = Fn1064(m, dm, bQ)
	a = m.M
	b = m.StepsLeft
	an = hW
	goto p
cm:
	m.StepsLeft = b - 1
	hV = Fn1063(m, bQ, 1)
	a = m.M
	b = m.StepsLeft
	an = hV
	goto p
a4:
	h3 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	dq = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+172)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+112))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+968))
	if h7 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3511(m, h3+832)
	a = m.M
	b = m.StepsLeft
	switch dq {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2:
		goto cr
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if bS == 0 {
		q = dn
		k = f
		goto a
	}
	ar = bS
	goto a5
L:
	goto cs
q:
	bS = 0
	goto L
r:
	if aq != 0 {
		bS = aq
		goto L
	}
	if h == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6684(m, h)
	a = m.M
	b = m.StepsLeft
	goto q
cp:
	m.StepsLeft = b - 1
	ia = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = ia
	goto r
cr:
	m.StepsLeft = b - 1
	h9 = Fn1064(m, dq, ap)
	a = m.M
	b = m.StepsLeft
	aq = h9
	goto r
cq:
	m.StepsLeft = b - 1
	h8 = Fn1063(m, ap, 1)
	a = m.M
	b = m.StepsLeft
	aq = h8
	goto r
a6:
	base.MemoryCopy(m, ar, do, ao)
	goto a7
b8:
	m.StepsLeft = b - 1
	bU = Fn5955(m, as, h)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		ic = *(*int32)(unsafe.Add(a, uint32(bU)))
		x = bU
		at = ic
		goto b9
	}
	q = 0
	k = f
	goto a
ca:
	id = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if at&64 != 0 {
		goto ct
	}
	N = id
cu:
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if au != 0 {
		goto cv
	}
	av = 0
cw:
	aw = av + 1
	m.StepsLeft = b - 1
	dv = Fn1061(m, aw)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto cx
	}
	ay = dv
cy:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = av
	if N != 0 {
		goto cz
	}
	dw = 1
cA:
	m.StepsLeft = b - 1
	Fn317(m, dw, f+152, ay, f+24)
	a = m.M
	b = m.StepsLeft
	io = 0
	*(*uint8)(unsafe.Add(a, uint32(av+ay))) = uint8(io)
	q = ay
	k = f
	goto a
ct:
	N = x + 8
	goto cu
cv:
	bV = N
	ds = au
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	dt = ds + int32(uint32(ie)>>7)
	du = bV + 1
	if uint32(du) < uint32(au+N) {
		bV = du
		ds = dt
		goto cB
	}
	av = dt
	goto cw
cx:
	bW = 0
	ig = *(*int32)(unsafe.Add(a, uint32(h)+112))
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih+172)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+968))
	if ik != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3511(m, ig+832)
	a = m.M
	b = m.StepsLeft
	switch bW {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2:
		goto cE
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if bX == 0 {
		q = bW
		k = f
		goto a
	}
	ay = bX
	goto cy
M:
	goto cF
s:
	bX = 0
	goto M
t:
	if ax != 0 {
		bX = ax
		goto M
	}
	if h == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn6684(m, h)
	a = m.M
	b = m.StepsLeft
	goto s
cC:
	m.StepsLeft = b - 1
	in = Fn1061(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = in
	goto t
cE:
	m.StepsLeft = b - 1
	im = Fn1064(m, bW, aw)
	a = m.M
	b = m.StepsLeft
	ax = im
	goto t
cD:
	m.StepsLeft = b - 1
	il = Fn1063(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	ax = il
	goto t
cz:
	dw = N
	goto cA
cb:
	bY = x + 8
	goto cc
cd:
	dx = O + aA&-2
	y = O
	C = int32(uint32(aA) >> 1)
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(P) < 128 {
		aB = y
		Q = C
		goto u
	}
	if P&63488 != 55296 {
		goto cH
	}
	dy = 56320
	if P&dy != dy {
		goto cI
	}
cJ:
	aB = y
	Q = C + 2
u:
	dF = aB + 2
	if uint32(dF) < uint32(dx) {
		y = dF
		C = Q
		goto cG
	}
	aC = Q
	goto ce
cK:
	aB = y
	Q = C + 2
	goto u
N:
	b0 = int32(uint32(dB) >> 11)
	dD = dA
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = dD + 1
	if b0 != 0 {
		b0 = int32(uint32(b0) >> 5)
		dD = dE
		goto cL
	}
	aB = dC
	Q = dE
	goto u
cH:
	dA = C
	dB = P
	dC = y
	goto N
cM:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if dz&64512 != 56320 {
		goto cK
	}
	dA = C - 1
	dB = P<<10 + dz - 56613888
	dC = bZ
	goto N
cI:
	bZ = y + 2
	if bZ != dx {
		goto cM
	}
	goto cJ
cf:
	aD = 0
	it = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = b - 1
	dI = Fn5610(m, it, aD, dG, aD, h)
	a = m.M
	b = m.StepsLeft
	if dI == aD {
		dL = aD
		goto cj
	}
	iu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = dI
	dJ = iu - iv
	goto cg
ch:
	dK = O
	goto ci
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eI, kq, t, eJ, u, eK, bk, eL, au, aa, eM, kr, bl, eN, ks, cS int32
	var x, bm, kt, eO, cT, ab, cU, y, ku, eP, eQ, cV, eR, bn, z, kv int32
	var bo, eS, eT, kw, eU, eV, av, aw, bp, eW, cW, cX, eX, kx, c, eY int32
	var ky, ax, ac, eZ, e0, e1, e2, kz, cY, kA, e3, kB, kC, e4, kD, e5 int32
	var bq, e6, e7, kE, kF, e8, kG, q, e9, kH, br, fa, bs, cZ, fb, bt int32
	var c0, bu, c1, kI, c2, kJ, bv, fc, kK, fd, kL, bw, c3, fe, c4, c5 int32
	var ff, fg, c6, kM, bx, fh, kN, fi, kO, c7, c8, kP, c9, da, fj, fk int32
	var fl, kQ, fm, db, dc, ay, kR, fn, kS, kT, dd, by, bz, kU, fo, de int32
	var W, df, A, kV, fp, fq, dg, fr, bA, B, kW, bB, fs, ft, kX, fu int32
	var fv, az, aA, bC, fw, dh, di, fx, kY, d, fy, kZ, aB, ad, fz, fA int32
	var fB, fC, k0, dj, k1, fD, k2, k3, fE, k4, fF, bD, fG, fH, k5, k6 int32
	var fI, dk, C, k7, fJ, fK, dl, fL, bE, D, k8, bF, fM, fN, k9, fO int32
	var fP, aC, aD, bG, fQ, dm, dn, fR, la, e, fS, lb, aE, ae, fT, fU int32
	var fV, fW, lc, do, ld, fX, le, lf, fY, lg, fZ, bH, f0, f1, lh, li int32
	var f2, dp, lj, lk, ll, lm, f3, f4, ln, lo, lp, f5, lq, lr, f6, f7 int32
	var ls, f8, dq, E, lt, f9, ga, dr, gb, bI, F, lu, bJ, gc, gd, lv int32
	var ge, gf, aF, aG, bK, gg, ds, dt, gh, lw, f, gi, lx, aH, af, gj int32
	var gk, gl, gm, ly, du, lz, gn, lA, lB, gp, lC, gq, bL, gr, gs, lD int32
	var lE, bM, bN, lF, gt, dv, bO, gu, G, lG, bP, gv, dw, H, bQ, gw int32
	var lH, bR, gx, gy, lI, gz, gA, bS, aI, aJ, gB, dx, dy, gC, lJ, g int32
	var gD, lK, aK, ag, gE, gF, gG, gH, lL, dz, lM, gI, lN, lO, gJ, lP int32
	var gK, bT, gL, gM, lQ, lR, lS, lT, gN, I, lU, bU, gO, dA, J, bV int32
	var gP, lV, bW, gQ, gR, lW, gS, gT, bX, aL, aM, gU, dB, dC, gV, lX int32
	var h, gW, lY, aN, ah, gX, gY, gZ, g0, lZ, dD, l3, g1, l4, l5, g2 int32
	var l6, g3, bY, g4, g5, l7, l8, aO, dE, dF, dG, bZ, w, v, g6, ai int32
	var aP, l9, X, b0, ma, g7, dH, g8, mb, g9, ha, mc, hb, dI, hc, md int32
	var hd, he, dJ, b1, hf, b2, me, mf, mg, mh, mi, hg, mj, r, mk, hh int32
	var b3, b4, dK, hi, dL, ml, b5, dM, b6, dN, mm, b7, hj, mn, hk, mo int32
	var dO, b8, hl, b9, ca, hm, hn, dP, mp, cb, ho, mq, hp, mr, dQ, dR int32
	var ms, cc, cd, hq, hr, hs, mt, ht, dS, dT, aQ, mu, hu, dU, mv, hv int32
	var dV, ce, cf, mw, hw, dW, aR, dX, K, mx, hx, hy, dY, hz, cg, L int32
	var my, ch, hA, hB, mz, hC, hD, aS, aT, ci, hE, dZ, d0, hF, mA, i int32
	var hG, mB, aU, aj, hH, hI, hJ, hK, mC, d1, mD, hL, mE, mF, hM, mG int32
	var hN, cj, hO, hP, mH, mI, mJ, d2, aV, d3, mK, hQ, d4, hR, mL, d5 int32
	var hS, mM, Y, hT, hU, mN, mO, mP, hV, d6, mQ, hW, mR, ck, hX, hY int32
	var hZ, d7, h0, mS, d8, mT, mU, mV, h1, h2, mW, mX, mY, h3, mZ, m0 int32
	var h4, h5, aW, d9, m1, h6, ea, h7, m2, eb, h8, m3, Z, h9, ia, m4 int32
	var m5, m6, ib, ec, m7, ic, m8, id, cl, ie, ig, ih, ed, ee, cm, cn int32
	var m9, ii, ef, aX, ij, N, na, co, ik, eg, O, cp, il, nb, cq, im int32
	var in, nc, io, ip, cr, aY, aZ, iq, eh, ei, ir, nd, j, is, ne, a0 int32
	var ak, it, iu, iv, iw, nf, ej, ng, ix, nh, ni, iy, nj, iz, cs, iA int32
	var iB, nk, nl, nm, nn, ek, ct, no, cu, iC, iD, cv, P, np, cw, iE int32
	var iF, nq, iG, iH, a1, a2, cx, iI, el, em, iJ, nr, k, iK, ns, a3 int32
	var al, iL, iM, iN, iO, nt, en, nu, iP, nv, nw, iQ, nx, iR, cy, iS int32
	var iT, ny, nz, nA, iU, iV, Q, nB, cz, iW, eo, R, cA, iX, nC, cB int32
	var iY, iZ, nD, i0, i1, cC, a4, a5, i2, ep, eq, i3, nE, l, i4, nF int32
	var a6, am, i5, i6, i7, i8, nG, er, nH, i9, nI, nJ, ja, nK, jb, cD int32
	var jc, jd, nL, nM, es, je, nN, nO, jf, et, nP, jg, jh, nQ, nR, nS int32
	var ji, nT, nU, jj, jk, a7, eu, nV, jl, jm, ev, jn, cE, S, nW, cF int32
	var jo, jp, nX, jq, jr, a8, a9, cG, js, ew, ex, jt, nY, n, ju, nZ int32
	var ba, an, jv, jw, jx, jy, n0, ey, n1, jz, n2, n3, jA, n4, jB, cH int32
	var jC, jD, n5, n6, n7, n8, ez, T, n9, jE, jF, eA, jG, cI, U, oa int32
	var cJ, jH, jI, ob, jJ, jK, bb, bc, cK, jL, eB, eC, jM, oc, o, jN int32
	var od, bd, ao, jO, jP, jQ, jR, oe, eD, of, jS, og, oh, jT, oi, jU int32
	var cL, jV, jW, oj, ok, ol, ap, aq, om, jX, on, oo, be, op, jY, jZ int32
	var oq, or, os, j0, ot, ou, j1, j2, ar, bf, bg, ov, ow, j3, j4, as int32
	var ox, j5, eE, oy, j6, oz, cM, j7, j8, V, cN, oA, cO, j9, ka, oB int32
	var kb, kc, bh, cP, bi, kd, eF, eG, ke, oC, p, kf, oD, bj, at, kg int32
	var kh, ki, kj, oE, eH, oF, kk, oG, oH, kl, oI, km, cQ, kn, ko, oJ int32
	var oK, oL, oM, s, kp, oN, cR, oO int32
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ int64
	eI = 0
	kq = m.G0
	t = kq - 32
	m.G0 = t
	eJ = l0 + 76
	u = l0 + 132
	eK = l0 + 40
	bk = l0 + 112
	eL = 2
	au = eI
	aa = eI
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch eL {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
		ap = au
		aq = aa
	}
d:
	om = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ar = om
	bf = ap
	bg = aq
f:
	if ar != 0 {
		goto ak
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(j3) < uint32(j4) {
		goto al
	}
am:
	oy = *(*int32)(unsafe.Add(a, uint32(l2)))
	oZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(oy))) = oZ
	s = 1
a:
	m.G0 = t + 32
	m.StepsLeft = b
	return s
b:
	kp = 0
	oN = m.G0
	cR = oN - 16
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(cR))) = kp
	m.StepsLeft = b - 1
	oO = Fn10873(m, 8584077, cR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = oO
	base.Wasm_trap_unreachable()
	for {
	}
g:
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(oM == 1)
	goto a
an:
	jX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ab + jX
	on = *(*int32)(unsafe.Add(a, uint32(l0)))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = be
	op = 45
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(op)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = base.B2i32(oo == jX)
	m.StepsLeft = b - 1
	jY = Fn5439(m, on, bl, t+16)
	a = m.M
	b = m.StepsLeft
	if jY == be {
		s = be
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(jY) | -498216206336
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if jZ == oq {
		goto ao
	}
	j0 = jZ
ap:
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(ot+j0<<2))) = bl
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ou + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j1 == 0 {
		goto b
	}
	j2 = j1 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j2
	ar = j2
	bf = au
	bg = aa
	goto f
c:
	s = 0
	goto a
m:
	bZ = dG
	w = dE
	v = dF
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bZ {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	m.StepsLeft = b - 1
	mJ = Fn6823(m, bk)
	a = m.M
	b = m.StepsLeft
	d2 = mJ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 != 5 {
		goto at
	}
	aV = t + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d3 != 0 {
		goto au
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hR = Fn1061(m, 184)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		goto av
	}
	Y = hR
	hT = d4
aw:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 20
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = hT | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Y + 24
	*(*int32)(unsafe.Add(a, uint32(aV))) = Y
ax:
	hU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if hU == mN {
		goto ay
	}
	hV = hU
az:
	d6 = hV + 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d6
	if d6 == 0 {
		goto aA
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hW = mQ + d6<<3
	mR = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(hW-4))) = mR
	*(*int32)(unsafe.Add(a, uint32(hW-8))) = 0
	d7 = 1
G:
	if d7 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	h0 = Fn6823(m, bk)
	a = m.M
	b = m.StepsLeft
	if h0 != 6 {
		d2 = h0
		goto as
	}
	mS = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	m.StepsLeft = b - 1
	h1 = Fn1191(m, mS, mT, mU, base.B2i32(mV == 1))
	a = m.M
	b = m.StepsLeft
	if h1 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(h1) | -498216206336
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h2 == mW {
		goto aB
	}
	h3 = h2
aC:
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(mZ+h3<<2))) = d8
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = m0 + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if h4 == 0 {
		goto b
	}
	h5 = h4 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = h5
	ar = h5
	bf = w
	bg = v
	goto f
aD:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if f8 != 44 {
		goto aE
	}
	bM = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bM
	if uint32(x) <= uint32(bM) {
		bO = bM
		goto H
	}
	bN = bM
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	gt = lF - 9
	if base.B2i32(23 < uint32(gt))|base.B2i32(int32(1)<<(uint(gt)%32)&8388627 == 0) != 0 {
		bO = bN
		goto H
	}
	dv = bN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dv
	if dv != x {
		bN = dv
		goto aF
	}
	bO = x
H:
	if uint32(x) <= uint32(bO) {
		goto aG
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if lS == 34 {
		goto aH
	}
	gN = 12
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	lU = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if lU == 1 {
		aO = gN
		goto h
	}
	bU = 1
	gO = *(*int32)(unsafe.Add(a, uint32(I)+120))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+116))
	if uint32(gO) < uint32(dA) {
		goto aI
	}
	dB = bU
	dC = bU
aJ:
	gV = 8511346
	lX = m.G0
	h = lX - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dC
	gW = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, gW, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dB
	m.StepsLeft = b - 1
	Fn2728(m, h+202, gW, h+32)
	a = m.M
	b = m.StepsLeft
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if lY == 1 {
		goto aK
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gV
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, l8, 87, h+16)
	a = m.M
	b = m.StepsLeft
aL:
	m.G0 = h + 224
	aO = gN
h:
	dE = au
	dF = aO
	dG = 0
	goto m
ah:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if e8 != 0 {
		goto aM
	}
	goto b
aj:
	dE = au
	dF = aa
	dG = 2
	goto m
ai:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if eM == 0 {
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bl = *(*int32)(unsafe.Add(a, uint32(kr+eM<<3-4)))
	eN = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if eN == 0 {
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	oP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(ks+eN<<4-16))) = oP
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(x) <= uint32(cS) {
		ab = cS
		goto I
	}
	bm = cS
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	eO = kt - 9
	if base.B2i32(23 < uint32(eO))|base.B2i32(int32(1)<<(uint(eO)%32)&8388627 == 0) != 0 {
		ab = bm
		goto I
	}
	cT = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cT
	if cT != x {
		bm = cT
		goto aN
	}
	ab = x
I:
	if uint32(ab) < uint32(x) {
		goto aD
	}
	cU = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ku = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if ku == cU {
		goto g
	}
	eP = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+120))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+116))
	if uint32(eQ) < uint32(cV) {
		goto aO
	}
	cW = cU
	cX = eP
aP:
	eX = 8426839
	kx = m.G0
	c = kx - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cW
	eY = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, eY, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cX
	m.StepsLeft = b - 1
	Fn2728(m, c+202, eY, c+32)
	a = m.M
	b = m.StepsLeft
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ky == 1 {
		goto aQ
	}
	kF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, kF, 87, c+16)
	a = m.M
	b = m.StepsLeft
aR:
	m.G0 = c + 224
	goto g
aO:
	eR = cU
	bn = eP
	z = eQ
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch kv - 10 {
	case 0:
		goto aT
	default:
	case 3:
		goto aU
	}
	av = eR + 1
	aw = bn
	bp = z
o:
	eW = bp + 1
	if uint32(eW) < uint32(cV) {
		eR = av
		bn = aw
		z = eW
		goto aS
	}
	cW = av
	cX = aw
	goto aP
aT:
	eV = 1
	av = eV
	aw = bn + eV
	bp = z
	goto o
aU:
	bo = 1
	eS = bn + bo
	eT = z + bo
	if uint32(cV) <= uint32(eT) {
		av = bo
		aw = eS
		bp = z
		goto o
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if kw == 10 {
		goto aV
	}
	eU = z
aW:
	av = bo
	aw = eS
	bp = eU
	goto o
aV:
	eU = eT
	goto aW
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ax
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ac
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eZ + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ac + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if e0 != 0 {
		goto aX
	}
aY:
	cY = 1
J:
	kA = *(*int32)(unsafe.Add(a, uint32(ac+cY<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = kA
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cX
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	kC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = eX
	if kB != 0 {
		goto aZ
	}
	e4 = 8637602
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	kD = m.G0
	e5 = 16
	bq = kD - e5
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, bq+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bq + e5
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if e6 != 0 {
		goto a1
	}
a2:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if e7 != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto aR
aX:
	e1 = 2
	e2 = *(*int32)(unsafe.Add(a, uint32(eZ)+568))
	if e2 == 0 {
		cY = e1
		goto J
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e0)+296))
	if kz != e2 {
		cY = e1
		goto J
	}
	goto aY
aZ:
	e4 = kC
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, e7, kE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto a4
i:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(ls == 1)
	goto a
a5:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if fI != 44 {
		goto a6
	}
	dE = W
	dF = aa
	dG = 1
	goto m
aM:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	q = *(*int32)(unsafe.Add(a, uint32(kG+e8<<3-4)))
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if e9 == kH {
		goto a7
	}
	fn = e9
a8:
	kS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(kS+fn<<3))) = oS
	kT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = kT + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(by) <= uint32(dd) {
		W = dd
		goto K
	}
	bz = dd
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fo = kU - 9
	if base.B2i32(23 < uint32(fo))|base.B2i32(int32(1)<<(uint(fo)%32)&8388627 == 0) != 0 {
		W = bz
		goto K
	}
	de = bz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = de
	if by != de {
		bz = de
		goto a9
	}
	W = by
K:
	if uint32(W) < uint32(by) {
		goto a5
	}
	df = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	kV = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if kV == df {
		goto i
	}
	fp = 1
	fq = *(*int32)(unsafe.Add(a, uint32(A)+120))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+116))
	if uint32(fq) < uint32(dg) {
		goto ba
	}
	dh = df
	di = fp
bb:
	fx = 8527196
	kY = m.G0
	d = kY - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dh
	fy = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, fy, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = di
	m.StepsLeft = b - 1
	Fn2728(m, d+202, fy, d+32)
	a = m.M
	b = m.StepsLeft
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if kZ == 1 {
		goto bc
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fx
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, k6, 87, d+16)
	a = m.M
	b = m.StepsLeft
bd:
	m.G0 = d + 224
	goto i
a7:
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fa = q + 24
	if br == fa {
		bt = 32
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bs == 0 {
		bt = 1
		goto L
	}
	if 134217727 < uint32(bs) {
		goto be
	}
	cZ = 1
	fb = bs << 4
	bt = bs<<(uint(cZ)%32) | base.B2i32(7 < uint32(cZ<<(uint(0-base.I32_clz(fb-cZ))%32)-fb))
L:
	c0 = bt << 3
	m.StepsLeft = b - 1
	bu = Fn1061(m, c0)
	a = m.M
	b = m.StepsLeft
	if br != fa {
		goto bf
	}
	if bu != 0 {
		bw = bu
		c3 = br
		goto M
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c1&1 != 0 {
		goto bg
	}
	kI = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+73)) = uint8(kI)
	ay = 0
j:
	if ay == 0 {
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fn = kR
	goto a8
p:
	ay = dc
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = db
	dc = 1
	goto p
bf:
	if bu == 0 {
		goto bh
	}
	c7 = bu
	c8 = br
bi:
	kP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kP == 0 {
		goto bj
	}
	c9 = c8
	da = c7
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(da))) = oR
	fj = 8
	fk = c9 + fj
	fl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(fk) < uint32(fl+kQ<<3) {
		c9 = fk
		da = da + fj
		goto bk
	}
	fm = fl
bl:
	m.StepsLeft = b - 1
	Fn1062(m, fm)
	a = m.M
	b = m.StepsLeft
	db = c7
	goto q
M:
	fe = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if fe == 0 {
		db = bw
		goto q
	}
	c4 = c3
	c5 = bw
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(c4)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = oQ
	ff = 8
	fg = c4 + ff
	if uint32(fg) < uint32(c3+fe<<3) {
		c4 = fg
		c5 = c5 + ff
		goto bm
	}
	db = bw
	goto q
bg:
	bv = 0
	fc = c1 & -2
	kK = *(*int32)(unsafe.Add(a, uint32(fc)+112))
	m.StepsLeft = b - 1
	fd = Fn5610(m, kK, bv, c0, bv, fc)
	a = m.M
	b = m.StepsLeft
	if fd == bv {
		dc = bv
		goto p
	}
	kL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = fd
	c3 = kL
	goto M
be:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c2&1 == 0 {
		kJ = 1
		*(*uint8)(unsafe.Add(a, uint32(c2)+74)) = uint8(kJ)
		ay = 0
		goto j
	}
	m.StepsLeft = b - 1
	Fn6732(m, c2&-2)
	a = m.M
	b = m.StepsLeft
	ay = 0
	goto j
bh:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c6&1 == 0 {
		goto bn
	}
	bx = 0
	fh = c6 & -2
	kN = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	m.StepsLeft = b - 1
	fi = Fn5610(m, kN, bx, c0, bx, fh)
	a = m.M
	b = m.StepsLeft
	if fi == bx {
		dc = bx
		goto p
	}
	kO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c7 = fi
	c8 = kO
	goto bi
bn:
	kM = 1
	*(*uint8)(unsafe.Add(a, uint32(c6)+73)) = uint8(kM)
	ay = 0
	goto j
bj:
	fm = c8
	goto bl
ba:
	fr = df
	bA = fp
	B = fq
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch kW - 10 {
	case 0:
		goto bp
	default:
	case 3:
		goto bq
	}
	az = fr + 1
	aA = bA
	bC = B
r:
	fw = bC + 1
	if uint32(fw) < uint32(dg) {
		fr = az
		bA = aA
		B = fw
		goto bo
	}
	dh = az
	di = aA
	goto bb
bp:
	fv = 1
	az = fv
	aA = bA + fv
	bC = B
	goto r
bq:
	bB = 1
	fs = bA + bB
	ft = B + bB
	if uint32(dg) <= uint32(ft) {
		az = bB
		aA = fs
		bC = B
		goto r
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if kX == 10 {
		goto br
	}
	fu = B
bs:
	az = bB
	aA = fs
	bC = fu
	goto r
br:
	fu = ft
	goto bs
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = aB
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = ad
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = fz + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ad + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	if fA != 0 {
		goto bt
	}
bu:
	dj = 1
N:
	k1 = *(*int32)(unsafe.Add(a, uint32(ad+dj<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = k1
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fD
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dh
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = di
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	k3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if k2 != 0 {
		goto bv
	}
	fE = 8637602
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fE
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	k4 = m.G0
	fF = 16
	bD = k4 - fF
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, bD+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bD + fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if fG != 0 {
		goto bx
	}
by:
	fH = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if fH != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto bd
bt:
	fB = 2
	fC = *(*int32)(unsafe.Add(a, uint32(fz)+568))
	if fC == 0 {
		dj = fB
		goto N
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+296))
	if k0 != fC {
		dj = fB
		goto N
	}
	goto bu
bv:
	fE = k3
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1062(m, fG)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, fH, k5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto bA
bB:
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = W + f2
	dp = 0
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	lk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	m.StepsLeft = b - 1
	f3 = Fn1191(m, lj, lk, ll, base.B2i32(lm == f2))
	a = m.M
	b = m.StepsLeft
	if f3 == dp {
		s = dp
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(f3) | -498216206336
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f4 == ln {
		goto bC
	}
	f5 = f4
bD:
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(lq+f5<<2))) = q
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lr + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if f6 != 0 {
		goto bE
	}
	goto b
a6:
	if fI == 93 {
		goto bB
	}
	dk = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k7 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if k7 == dk {
		goto i
	}
	fJ = 1
	fK = *(*int32)(unsafe.Add(a, uint32(C)+120))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+116))
	if uint32(fK) < uint32(dl) {
		goto bF
	}
	dm = dk
	dn = fJ
bG:
	fR = 8413318
	la = m.G0
	e = la - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dm
	fS = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, fS, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dn
	m.StepsLeft = b - 1
	Fn2728(m, e+202, fS, e+32)
	a = m.M
	b = m.StepsLeft
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if lb == 1 {
		goto bH
	}
	li = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, li, 87, e+16)
	a = m.M
	b = m.StepsLeft
bI:
	m.G0 = e + 224
	goto i
bF:
	fL = dk
	bE = fJ
	D = fK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch k8 - 10 {
	case 0:
		goto bK
	default:
	case 3:
		goto bL
	}
	aC = fL + 1
	aD = bE
	bG = D
s:
	fQ = bG + 1
	if uint32(fQ) < uint32(dl) {
		fL = aC
		bE = aD
		D = fQ
		goto bJ
	}
	dm = aC
	dn = aD
	goto bG
bK:
	fP = 1
	aC = fP
	aD = bE + fP
	bG = D
	goto s
bL:
	bF = 1
	fM = bE + bF
	fN = D + bF
	if uint32(dl) <= uint32(fN) {
		aC = bF
		aD = fM
		bG = D
		goto s
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if k9 == 10 {
		goto bM
	}
	fO = D
bN:
	aC = bF
	aD = fM
	bG = fO
	goto s
bM:
	fO = fN
	goto bN
bH:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = aE
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = ae
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = fT + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = ae + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if fU != 0 {
		goto bO
	}
bP:
	do = 1
O:
	ld = *(*int32)(unsafe.Add(a, uint32(ae+do<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = ld
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = fX
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dm
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dn
	le = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	lf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	if le != 0 {
		goto bQ
	}
	fY = 8637602
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = fY
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	lg = m.G0
	fZ = 16
	bH = lg - fZ
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, bH+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bH + fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if f0 != 0 {
		goto bS
	}
bT:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if f1 != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto bI
bO:
	fV = 2
	fW = *(*int32)(unsafe.Add(a, uint32(fT)+568))
	if fW == 0 {
		do = fV
		goto O
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fU)+296))
	if lc != fW {
		do = fV
		goto O
	}
	goto bP
bQ:
	fY = lf
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	lh = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, f1, lh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto bV
bC:
	m.StepsLeft = b - 1
	lo = Fn11117(m, eK, 8, 32)
	a = m.M
	b = m.StepsLeft
	if lo == 0 {
		s = dp
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f5 = lp
	goto bD
bE:
	f7 = f6 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f7
	ar = f7
	bf = W
	bg = aa
	goto f
aE:
	if f8 == 125 {
		goto an
	}
	dq = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	lt = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if lt == dq {
		goto g
	}
	f9 = 1
	ga = *(*int32)(unsafe.Add(a, uint32(E)+120))
	dr = *(*int32)(unsafe.Add(a, uint32(E)+116))
	if uint32(ga) < uint32(dr) {
		goto bW
	}
	ds = dq
	dt = f9
bX:
	gh = 8426882
	lw = m.G0
	f = lw - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ds
	gi = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, gi, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dt
	m.StepsLeft = b - 1
	Fn2728(m, f+202, gi, f+32)
	a = m.M
	b = m.StepsLeft
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if lx == 1 {
		goto bY
	}
	lE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gh
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, lE, 87, f+16)
	a = m.M
	b = m.StepsLeft
bZ:
	m.G0 = f + 224
	goto g
bW:
	gb = dq
	bI = f9
	F = ga
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch lu - 10 {
	case 0:
		goto b1
	default:
	case 3:
		goto b2
	}
	aF = gb + 1
	aG = bI
	bK = F
t:
	gg = bK + 1
	if uint32(gg) < uint32(dr) {
		gb = aF
		bI = aG
		F = gg
		goto b0
	}
	ds = aF
	dt = aG
	goto bX
b1:
	gf = 1
	aF = gf
	aG = bI + gf
	bK = F
	goto t
b2:
	bJ = 1
	gc = bI + bJ
	gd = F + bJ
	if uint32(dr) <= uint32(gd) {
		aF = bJ
		aG = gc
		bK = F
		goto t
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if lv == 10 {
		goto b3
	}
	ge = F
b4:
	aF = bJ
	aG = gc
	bK = ge
	goto t
b3:
	ge = gd
	goto b4
bY:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aH
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = af
	gj = *(*int32)(unsafe.Add(a, uint32(af)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = gj + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = af + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	gk = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if gk != 0 {
		goto b5
	}
b6:
	du = 1
P:
	lz = *(*int32)(unsafe.Add(a, uint32(af+du<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = lz
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = gn
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ds
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dt
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	lB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = gh
	if lA != 0 {
		goto b7
	}
	gp = 8637602
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = gp
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	lC = m.G0
	gq = 16
	bL = lC - gq
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, bL+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bL + gq
	gr = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if gr != 0 {
		goto b9
	}
ca:
	gs = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if gs != 0 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto bZ
b5:
	gl = 2
	gm = *(*int32)(unsafe.Add(a, uint32(gj)+568))
	if gm == 0 {
		du = gl
		goto P
	}
	ly = *(*int32)(unsafe.Add(a, uint32(gk)+296))
	if ly != gm {
		du = gl
		goto P
	}
	goto b6
b7:
	gp = lB
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, gr)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	lD = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, gs, lD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto cc
aG:
	gu = 12
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	lG = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if lG == 1 {
		aO = gu
		goto h
	}
	bP = 1
	gv = *(*int32)(unsafe.Add(a, uint32(G)+120))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+116))
	if uint32(gv) < uint32(dw) {
		goto cd
	}
	dx = bP
	dy = bP
ce:
	gC = 8527152
	lJ = m.G0
	g = lJ - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dy
	gD = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, gD, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dx
	m.StepsLeft = b - 1
	Fn2728(m, g+202, gD, g+32)
	a = m.M
	b = m.StepsLeft
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if lK == 1 {
		goto cf
	}
	lR = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, lR, 87, g+16)
	a = m.M
	b = m.StepsLeft
cg:
	m.G0 = g + 224
	aO = gu
	goto h
cd:
	H = gv
	bQ = bP
	gw = bP
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch lH - 10 {
	case 0:
		goto ci
	default:
	case 3:
		goto cj
	}
	bS = H
	aI = bQ
	aJ = gw + 1
u:
	gB = bS + 1
	if uint32(gB) < uint32(dw) {
		H = gB
		bQ = aI
		gw = aJ
		goto ch
	}
	dx = aI
	dy = aJ
	goto ce
ci:
	gA = 1
	bS = H
	aI = bQ + gA
	aJ = gA
	goto u
cj:
	bR = 1
	gx = bQ + bR
	gy = H + bR
	if uint32(dw) <= uint32(gy) {
		bS = H
		aI = gx
		aJ = bR
		goto u
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if lI == 10 {
		goto ck
	}
	gz = H
cl:
	bS = gz
	aI = gx
	aJ = bR
	goto u
ck:
	gz = gy
	goto cl
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = aK
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = ag
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = gE + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = ag + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if gF != 0 {
		goto cm
	}
cn:
	dz = 1
Q:
	lM = *(*int32)(unsafe.Add(a, uint32(ag+dz<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = lM
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = gI
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = dx
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	lO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = gC
	if lN != 0 {
		goto co
	}
	gJ = 8637602
cp:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = gJ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	lP = m.G0
	gK = 16
	bT = lP - gK
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, bT+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bT + gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if gL != 0 {
		goto cq
	}
cr:
	gM = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if gM != 0 {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto cg
cm:
	gG = 2
	gH = *(*int32)(unsafe.Add(a, uint32(gE)+568))
	if gH == 0 {
		dz = gG
		goto Q
	}
	lL = *(*int32)(unsafe.Add(a, uint32(gF)+296))
	if lL != gH {
		dz = gG
		goto Q
	}
	goto cn
co:
	gJ = lO
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn1062(m, gL)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, gM, lQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto ct
aH:
	m.StepsLeft = b - 1
	lT = Fn6822(m, bk)
	a = m.M
	b = m.StepsLeft
	aO = lT
	goto h
aI:
	J = gO
	bV = bU
	gP = bU
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch lV - 10 {
	case 0:
		goto cv
	default:
	case 3:
		goto cw
	}
	bX = J
	aL = bV
	aM = gP + 1
v:
	gU = bX + 1
	if uint32(gU) < uint32(dA) {
		J = gU
		bV = aL
		gP = aM
		goto cu
	}
	dB = aL
	dC = aM
	goto aJ
cv:
	gT = 1
	bX = J
	aL = bV + gT
	aM = gT
	goto v
cw:
	bW = 1
	gQ = bV + bW
	gR = J + bW
	if uint32(dA) <= uint32(gR) {
		bX = J
		aL = gQ
		aM = bW
		goto v
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if lW == 10 {
		goto cx
	}
	gS = J
cy:
	bX = gS
	aL = gQ
	aM = bW
	goto v
cx:
	gS = gR
	goto cy
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = aN
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = ah
	gX = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = gX + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = ah + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	gY = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if gY != 0 {
		goto cz
	}
cA:
	dD = 1
R:
	l3 = *(*int32)(unsafe.Add(a, uint32(ah+dD<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = l3
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = g1
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = dB
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	l5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = gV
	if l4 != 0 {
		goto cB
	}
	g2 = 8637602
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = g2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	l6 = m.G0
	g3 = 16
	bY = l6 - g3
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, bY+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bY + g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if g4 != 0 {
		goto cD
	}
cE:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if g5 != 0 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto aL
cz:
	gZ = 2
	g0 = *(*int32)(unsafe.Add(a, uint32(gX)+568))
	if g0 == 0 {
		dD = gZ
		goto R
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(gY)+296))
	if lZ != g0 {
		dD = gZ
		goto R
	}
	goto cA
cB:
	g2 = l5
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1062(m, g4)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	l7 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, g5, l7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto cG
cH:
	bZ = 1
	w = aR
	goto n
k:
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(ol == 1)
	goto a
cI:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if n8 == 58 {
		goto cH
	}
	ez = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n9 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if n9 == ez {
		goto k
	}
	jE = 1
	jF = *(*int32)(unsafe.Add(a, uint32(T)+120))
	eA = *(*int32)(unsafe.Add(a, uint32(T)+116))
	if uint32(jF) < uint32(eA) {
		goto cJ
	}
	eB = ez
	eC = jE
cK:
	jM = 8426933
	oc = m.G0
	o = oc - 224
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = eB
	jN = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, o+213, jN, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = eC
	m.StepsLeft = b - 1
	Fn2728(m, o+202, jN, o+32)
	a = m.M
	b = m.StepsLeft
	od = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if od == 1 {
		goto cL
	}
	ok = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jM
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 213
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 202
	m.StepsLeft = b - 1
	Fn1069(m, ok, 87, o+16)
	a = m.M
	b = m.StepsLeft
cM:
	m.G0 = o + 224
	goto k
w:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(n7 == 1)
	goto a
cN:
	eu = 1
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nV == eu {
		goto w
	}
	jl = 1
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(jm) < uint32(ev) {
		goto cO
	}
	ew = eu
	ex = jl
cP:
	jt = 8443674
	nY = m.G0
	n = nY - 224
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = ew
	ju = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, n+213, ju, n+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ex
	m.StepsLeft = b - 1
	Fn2728(m, n+202, ju, n+32)
	a = m.M
	b = m.StepsLeft
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if nZ == 1 {
		goto cQ
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = jt
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 213
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 202
	m.StepsLeft = b - 1
	Fn1069(m, n6, 87, n+16)
	a = m.M
	b = m.StepsLeft
cR:
	m.G0 = n + 224
	goto w
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = w + 1
	bZ = 2
	goto n
aq:
	g6 = 0
	if v != 0 {
		goto cS
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aP&512 == 0 {
		b2 = ai
		goto S
	}
	if aP&2048 != 0 {
		goto cT
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aP&64 != 0 {
		goto cU
	}
	X = l9
cV:
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aP&1024 != 0 {
		goto cW
	}
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	hb = (mc + 208) & 255
	if uint32(b0) < 2 {
		b1 = hb
		goto x
	}
	dI = X + 2
	hc = hb
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = int32(*(*uint16)(unsafe.Add(a, uint32(dI))))
	hd = hc*10 + (md+208)&255
	he = dI + 2
	if uint32(he) < uint32(X+b0<<1) {
		dI = he
		hc = hd
		goto cX
	}
	dJ = hd
cY:
	if dJ < 0 {
		b2 = ai
		goto S
	}
	b1 = dJ
x:
	hf = 1
	b2 = b1<<(uint(hf)%32) | hf
S:
	me = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if me != 1 {
		goto T
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l0)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+112))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[2])))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+1476))
	if b2 != mi {
		goto T
	}
	s = 1
	goto a
cS:
	switch v - 11 {
	case 0:
		s = g6
		goto a
	case 1:
		goto w
	default:
		goto cN
	}
cT:
	b1 = int32(uint32(aP) >> 16)
	goto x
cU:
	X = ai + 8
	goto cV
cW:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	g7 = (ma - 48) & 255
	if uint32(b0) < 2 {
		b1 = g7
		goto x
	}
	dH = X + 1
	g8 = g7
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	g9 = g8*10 + (mb-48)&255
	ha = dH + 1
	if uint32(ha) < uint32(X+b0) {
		dH = ha
		g8 = g9
		goto cZ
	}
	dJ = g9
	goto cY
T:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if hg == 0 {
		goto b
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	r = *(*int32)(unsafe.Add(a, uint32(mj+hg<<3-4)))
	mk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mk == hh {
		goto c0
	}
	hu = hh
c1:
	dU = hu + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dU
	if dU != 0 {
		goto c2
	}
	goto b
c0:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b3 == r+24 {
		goto c3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b4 == 0 {
		goto c4
	}
	if uint32(b4) <= 67108863 {
		goto c5
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if dL&1 != 0 {
		goto c6
	}
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(dL)+74)) = uint8(ml)
	aQ = 0
l:
	if aQ == 0 {
		s = g6
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hu = mu
	goto c1
y:
	dM = b5 << 4
	m.StepsLeft = b - 1
	b6 = Fn1061(m, dM)
	a = m.M
	b = m.StepsLeft
	if r+24 == b3 {
		goto c7
	}
	if b6 == 0 {
		goto c8
	}
	dQ = b3
	dR = b6
c9:
	ms = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ms == 0 {
		goto da
	}
	cc = dR
	cd = dQ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(cc))) = oW
	hq = 16
	hr = cd + hq
	hs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(hr) < uint32(hs+mt<<4) {
		cc = cc + hq
		cd = hr
		goto db
	}
	ht = hs
dc:
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
	dS = dR
U:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dS
	dT = 1
V:
	aQ = dT
	goto l
c3:
	b5 = 16
	goto y
c4:
	b5 = 1
	goto y
c5:
	dK = 1
	hi = b4 << 5
	b5 = b4<<(uint(dK)%32) | base.B2i32(15 < uint32(dK<<(uint(0-base.I32_clz(hi-dK))%32)-hi))
	goto y
c6:
	m.StepsLeft = b - 1
	Fn6732(m, dL&-2)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	goto l
c7:
	if b6 == 0 {
		goto dd
	}
	dO = b3
	b8 = b6
de:
	hl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hl == 0 {
		dS = b8
		goto U
	}
	b9 = b8
	ca = dO
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = oU
	hm = 16
	hn = ca + hm
	if uint32(hn) < uint32(dO+hl<<4) {
		b9 = b9 + hm
		ca = hn
		goto df
	}
	dS = b8
	goto U
dd:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if dN&1 == 0 {
		goto dg
	}
	b7 = 0
	hj = dN & -2
	mn = *(*int32)(unsafe.Add(a, uint32(hj)+112))
	m.StepsLeft = b - 1
	hk = Fn5610(m, mn, b7, dM, b7, hj)
	a = m.M
	b = m.StepsLeft
	if hk == b7 {
		dT = b7
		goto V
	}
	mo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dO = mo
	b8 = hk
	goto de
dg:
	mm = 1
	*(*uint8)(unsafe.Add(a, uint32(dN)+73)) = uint8(mm)
	aQ = 0
	goto l
c8:
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if dP&1 == 0 {
		goto dh
	}
	cb = 0
	ho = dP & -2
	mq = *(*int32)(unsafe.Add(a, uint32(ho)+112))
	m.StepsLeft = b - 1
	hp = Fn5610(m, mq, cb, dM, cb, ho)
	a = m.M
	b = m.StepsLeft
	if hp == cb {
		dT = cb
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = mr
	dR = hp
	goto c9
dh:
	mp = 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+73)) = uint8(mp)
	aQ = 0
	goto l
da:
	ht = dQ
	goto dc
c2:
	mv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hv = mv + dU<<4
	*(*int32)(unsafe.Add(a, uint32(hv-8))) = b2
	*(*int64)(unsafe.Add(a, uint32(hv-16))) = -523986010112
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(ce) <= uint32(dV) {
		aR = dV
		goto W
	}
	cf = dV
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	hw = mw - 9
	if base.B2i32(23 < uint32(hw))|base.B2i32(int32(1)<<(uint(hw)%32)&8388627 == 0) != 0 {
		aR = cf
		goto W
	}
	dW = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dW
	if ce != dW {
		cf = dW
		goto di
	}
	aR = ce
W:
	if uint32(aR) < uint32(ce) {
		goto cI
	}
	dX = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	mx = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if mx == dX {
		goto k
	}
	hx = 1
	hy = *(*int32)(unsafe.Add(a, uint32(K)+120))
	dY = *(*int32)(unsafe.Add(a, uint32(K)+116))
	if uint32(hy) < uint32(dY) {
		goto dj
	}
	dZ = dX
	d0 = hx
dk:
	hF = 8527237
	mA = m.G0
	i = mA - 224
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = dZ
	hG = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i+213, hG, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d0
	m.StepsLeft = b - 1
	Fn2728(m, i+202, hG, i+32)
	a = m.M
	b = m.StepsLeft
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if mB == 1 {
		goto dl
	}
	mI = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hF
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 213
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 202
	m.StepsLeft = b - 1
	Fn1069(m, mI, 87, i+16)
	a = m.M
	b = m.StepsLeft
dm:
	m.G0 = i + 224
	goto k
dj:
	hz = dX
	cg = hx
	L = hy
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch my - 10 {
	case 0:
		goto do
	default:
	case 3:
		goto dp
	}
	aS = hz + 1
	aT = cg
	ci = L
z:
	hE = ci + 1
	if uint32(hE) < uint32(dY) {
		hz = aS
		cg = aT
		L = hE
		goto dn
	}
	dZ = aS
	d0 = aT
	goto dk
do:
	hD = 1
	aS = hD
	aT = cg + hD
	ci = L
	goto z
dp:
	ch = 1
	hA = cg + ch
	hB = L + ch
	if uint32(dY) <= uint32(hB) {
		aS = ch
		aT = hA
		ci = L
		goto z
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if mz == 10 {
		goto dq
	}
	hC = L
dr:
	aS = ch
	aT = hA
	ci = hC
	goto z
dq:
	hC = hB
	goto dr
dl:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = aU
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aj
	hH = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = hH + 7456
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(i)+164)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(i)+172)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = aj + 184
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = i + 88
	hI = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if hI != 0 {
		goto ds
	}
dt:
	d1 = 1
X:
	mD = *(*int32)(unsafe.Add(a, uint32(aj+d1<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = mD
	hL = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(hL)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = hL
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = dZ
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = d0
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	mF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = hF
	if mE != 0 {
		goto du
	}
	hM = 8637602
dv:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hM
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 202
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 213
	mG = m.G0
	hN = 16
	cj = mG - hN
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = i
	m.StepsLeft = b - 1
	Fn6544(m, i+88, i+60, 0, 87, cj+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cj + hN
	hO = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if hO != 0 {
		goto dw
	}
dx:
	hP = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if hP != 0 {
		goto dy
	}
dz:
	m.StepsLeft = b - 1
	Fn3107(m, i+88)
	a = m.M
	b = m.StepsLeft
	goto dm
ds:
	hJ = 2
	hK = *(*int32)(unsafe.Add(a, uint32(hH)+568))
	if hK == 0 {
		d1 = hJ
		goto X
	}
	mC = *(*int32)(unsafe.Add(a, uint32(hI)+296))
	if mC != hK {
		d1 = hJ
		goto X
	}
	goto dt
du:
	hM = mF
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
	goto dx
dy:
	mH = *(*int32)(unsafe.Add(a, uint32(i)+196))
	m.StepsLeft = b - 1
	Fn3111(m, i+88, hP, mH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	goto dz
e:
	bZ = 0
	v = a7
	goto n
dA:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if iU != 34 {
		goto dB
	}
	m.StepsLeft = b - 1
	es = Fn6822(m, bk)
	a = m.M
	b = m.StepsLeft
	if es != 8 {
		a7 = es
		goto e
	}
	je = es
dC:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	jf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = et
	nP = 45
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(nP)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = base.B2i32(nO == 1)
	m.StepsLeft = b - 1
	jg = Fn5439(m, nN, jf, t+16)
	a = m.M
	b = m.StepsLeft
	if jg == et {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(jg) | -498216206336
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if jh == nQ {
		goto dD
	}
	ji = jh
dE:
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(nT+ji<<2))) = jf
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = nU + 1
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if jj != 0 {
		goto dF
	}
	goto b
dG:
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ek = 1
	ct = nn - ek
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ct
	no = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if no == ek {
		s = ek
		goto a
	}
	cu = 1
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(iC) < uint32(ct) {
		goto dH
	}
	el = cu
	em = cu
dI:
	iJ = 8459872
	nr = m.G0
	k = nr - 224
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = el
	iK = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, k+213, iK, k+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = em
	m.StepsLeft = b - 1
	Fn2728(m, k+202, iK, k+32)
	a = m.M
	b = m.StepsLeft
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ns == 1 {
		goto dJ
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iJ
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 213
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 202
	m.StepsLeft = b - 1
	Fn1069(m, nz, 87, k+16)
	a = m.M
	b = m.StepsLeft
dK:
	m.G0 = k + 224
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(nA == 1)
	goto a
dL:
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(nm == 1)
	goto a
dM:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -515396075519
	ap = w
	aq = v
	goto d
dN:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -515396075520
	ap = w
	aq = v
	goto d
dO:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -532575944704
	ap = w
	aq = v
	goto d
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	oY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = oY
	ap = w
	aq = v
	goto d
dR:
	aW = t + 12
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d9 != 0 {
		goto dS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	h7 = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		goto dT
	}
	Z = h7
	h9 = ea
dU:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = h9 | 1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Z + 24
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z
dV:
	ia = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ia == m4 {
		goto dW
	}
	ib = ia
dX:
	ec = ib + 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ec
	if ec == 0 {
		goto dY
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ic = m7 + ec<<3
	m8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ic-4))) = m8
	id = 1
	*(*int32)(unsafe.Add(a, uint32(ic-8))) = id
	ed = id
Y:
	if ed == 0 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(cm) <= uint32(ee) {
		aX = ee
		goto Z
	}
	cn = ee
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	ii = m9 - 9
	if base.B2i32(23 < uint32(ii))|base.B2i32(int32(1)<<(uint(ii)%32)&8388627 == 0) != 0 {
		aX = cn
		goto Z
	}
	ef = cn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ef
	if ef != cm {
		cn = ef
		goto dZ
	}
	aX = cm
Z:
	if uint32(aX) < uint32(cm) {
		goto dA
	}
	ij = 12
	N = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	na = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if na == 1 {
		a7 = ij
		goto e
	}
	co = 1
	ik = *(*int32)(unsafe.Add(a, uint32(N)+120))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+116))
	if uint32(ik) < uint32(eg) {
		goto d0
	}
	eh = co
	ei = co
d1:
	ir = 8432631
	nd = m.G0
	j = nd - 224
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ei
	is = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, j+213, is, j+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = eh
	m.StepsLeft = b - 1
	Fn2728(m, j+202, is, j+32)
	a = m.M
	b = m.StepsLeft
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if ne == 1 {
		goto d2
	}
	nl = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ir
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 213
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 202
	m.StepsLeft = b - 1
	Fn1069(m, nl, 87, j+16)
	a = m.M
	b = m.StepsLeft
d3:
	m.G0 = j + 224
	a7 = ij
	goto e
at:
	switch d2 - 1 {
	case 0:
	case 1:
		goto dM
	case 2:
		goto dN
	case 3:
		goto dO
	case 4:
		goto dP
	case 5, 7, 8, 9:
		goto dG
	case 6:
		goto dR
	case 10:
		goto c
	case 11:
		goto dL
	default:
		goto dQ
	}
	oX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = oX
	ap = w
	aq = v
	goto d
aA:
	hZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, hZ, hZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = hY
	d7 = hY
	goto G
au:
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hQ = *(*int32)(unsafe.Add(a, uint32(mK+d3<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hQ
	*(*int32)(unsafe.Add(a, uint32(hQ)+8)) = 0
	goto ax
av:
	mL = *(*int32)(unsafe.Add(a, uint32(d4)+112))
	d5 = 0
	m.StepsLeft = b - 1
	hS = Fn5610(m, mL, d5, 184, d5, d4)
	a = m.M
	b = m.StepsLeft
	if hS == d5 {
		goto d4
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = hS
	hT = mM
	goto aw
d5:
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ck != 0 {
		goto d6
	}
d7:
	d7 = 0
	goto G
ay:
	m.StepsLeft = b - 1
	mO = Fn6935(m, u)
	a = m.M
	b = m.StepsLeft
	if mO == 0 {
		goto d5
	}
	mP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hV = mP
	goto az
d6:
	hX = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if hX != ck+24 {
		goto d8
	}
d9:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn1062(m, hX)
	a = m.M
	b = m.StepsLeft
	goto d9
aB:
	m.StepsLeft = b - 1
	mX = Fn11117(m, eK, 8, 32)
	a = m.M
	b = m.StepsLeft
	if mX == 0 {
		goto c
	}
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h3 = mY
	goto aC
dY:
	ih = 0
	m.StepsLeft = b - 1
	Fn10874(m, ih, ih)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = ig
	ed = ig
	goto Y
dS:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h6 = *(*int32)(unsafe.Add(a, uint32(m1+d9<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h6
	*(*int32)(unsafe.Add(a, uint32(h6)+8)) = 0
	goto dV
dT:
	m2 = *(*int32)(unsafe.Add(a, uint32(ea)+112))
	eb = 0
	m.StepsLeft = b - 1
	h8 = Fn5610(m, m2, eb, 152, eb, ea)
	a = m.M
	b = m.StepsLeft
	if h8 == eb {
		goto ea
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = h8
	h9 = m3
	goto dU
eb:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cl != 0 {
		goto ec
	}
ed:
	ed = 0
	goto Y
dW:
	m.StepsLeft = b - 1
	m5 = Fn6935(m, u)
	a = m.M
	b = m.StepsLeft
	if m5 == 0 {
		goto eb
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ib = m6
	goto dX
ec:
	ie = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if ie != cl+24 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn1062(m, ie)
	a = m.M
	b = m.StepsLeft
	goto ef
d0:
	O = ik
	cp = co
	il = co
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch nb - 10 {
	case 0:
		goto eh
	default:
	case 3:
		goto ei
	}
	cr = O
	aY = cp
	aZ = il + 1
A:
	iq = cr + 1
	if uint32(iq) < uint32(eg) {
		O = iq
		cp = aY
		il = aZ
		goto eg
	}
	eh = aY
	ei = aZ
	goto d1
eh:
	ip = 1
	cr = O
	aY = cp + ip
	aZ = ip
	goto A
ei:
	cq = 1
	im = cp + cq
	in = O + cq
	if uint32(eg) <= uint32(in) {
		cr = O
		aY = im
		aZ = cq
		goto A
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if nc == 10 {
		goto ej
	}
	io = O
ek:
	cr = io
	aY = im
	aZ = cq
	goto A
ej:
	io = in
	goto ek
d2:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = a0
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = ak
	it = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = it + 7456
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(j)+92)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = ak + 184
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = j + 88
	iu = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	if iu != 0 {
		goto el
	}
em:
	ej = 1
aa:
	ng = *(*int32)(unsafe.Add(a, uint32(ak+ej<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = ng
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(ix)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ix
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = ei
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = eh
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	ni = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = ir
	if nh != 0 {
		goto en
	}
	iy = 8637602
eo:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = iy
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 202
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 213
	nj = m.G0
	iz = 16
	cs = nj - iz
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = j
	m.StepsLeft = b - 1
	Fn6544(m, j+88, j+60, 0, 87, cs+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cs + iz
	iA = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if iA != 0 {
		goto ep
	}
eq:
	iB = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if iB != 0 {
		goto er
	}
es:
	m.StepsLeft = b - 1
	Fn3107(m, j+88)
	a = m.M
	b = m.StepsLeft
	goto d3
el:
	iv = 2
	iw = *(*int32)(unsafe.Add(a, uint32(it)+568))
	if iw == 0 {
		ej = iv
		goto aa
	}
	nf = *(*int32)(unsafe.Add(a, uint32(iu)+296))
	if nf != iw {
		ej = iv
		goto aa
	}
	goto em
en:
	iy = ni
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1062(m, iA)
	a = m.M
	b = m.StepsLeft
	goto eq
er:
	nk = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	Fn3111(m, j+88, iB, nk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	goto es
dH:
	iD = cu
	cv = cu
	P = iC
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch np - 10 {
	case 0:
		goto eu
	default:
	case 3:
		goto ev
	}
	a1 = iD + 1
	a2 = cv
	cx = P
B:
	iI = cx + 1
	if uint32(iI) < uint32(ct) {
		iD = a1
		cv = a2
		P = iI
		goto et
	}
	el = a1
	em = a2
	goto dI
eu:
	iH = 1
	a1 = iH
	a2 = cv + iH
	cx = P
	goto B
ev:
	cw = 1
	iE = cv + cw
	iF = P + cw
	if uint32(ct) <= uint32(iF) {
		a1 = cw
		a2 = iE
		cx = P
		goto B
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if nq == 10 {
		goto ew
	}
	iG = P
ex:
	a1 = cw
	a2 = iE
	cx = iG
	goto B
ew:
	iG = iF
	goto ex
dJ:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = a3
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = al
	iL = *(*int32)(unsafe.Add(a, uint32(al)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = iL + 7456
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(k)+172)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = al + 184
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = k + 88
	iM = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if iM != 0 {
		goto ey
	}
ez:
	en = 1
ab:
	nu = *(*int32)(unsafe.Add(a, uint32(al+en<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = nu
	iP = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(iP)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = iP
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = el
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = em
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = iJ
	if nv != 0 {
		goto eA
	}
	iQ = 8637602
eB:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = iQ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 202
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 213
	nx = m.G0
	iR = 16
	cy = nx - iR
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = k
	m.StepsLeft = b - 1
	Fn6544(m, k+88, k+60, 0, 87, cy+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cy + iR
	iS = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if iS != 0 {
		goto eC
	}
eD:
	iT = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if iT != 0 {
		goto eE
	}
eF:
	m.StepsLeft = b - 1
	Fn3107(m, k+88)
	a = m.M
	b = m.StepsLeft
	goto dK
ey:
	iN = 2
	iO = *(*int32)(unsafe.Add(a, uint32(iL)+568))
	if iO == 0 {
		en = iN
		goto ab
	}
	nt = *(*int32)(unsafe.Add(a, uint32(iM)+296))
	if nt != iO {
		en = iN
		goto ab
	}
	goto ez
eA:
	iQ = nw
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn1062(m, iS)
	a = m.M
	b = m.StepsLeft
	goto eD
eE:
	ny = *(*int32)(unsafe.Add(a, uint32(k)+196))
	m.StepsLeft = b - 1
	Fn3111(m, k+88, iT, ny)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	goto eF
dB:
	if iU == 125 {
		goto eG
	}
	iV = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	nB = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if nB == 1 {
		a7 = iV
		goto e
	}
	cz = 1
	iW = *(*int32)(unsafe.Add(a, uint32(Q)+120))
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+116))
	if uint32(iW) < uint32(eo) {
		goto eH
	}
	ep = cz
	eq = cz
eI:
	i3 = 8624687
	nE = m.G0
	l = nE - 224
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = eq
	i4 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, l+213, i4, l+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ep
	m.StepsLeft = b - 1
	Fn2728(m, l+202, i4, l+32)
	a = m.M
	b = m.StepsLeft
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if nF == 1 {
		goto eJ
	}
	nM = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i3
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l + 213
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 202
	m.StepsLeft = b - 1
	Fn1069(m, nM, 87, l+16)
	a = m.M
	b = m.StepsLeft
eK:
	m.G0 = l + 224
	a7 = iV
	goto e
eG:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aX + 1
	je = v
	goto dC
eH:
	R = iW
	cA = cz
	iX = cz
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch nC - 10 {
	case 0:
		goto eM
	default:
	case 3:
		goto eN
	}
	cC = R
	a4 = cA
	a5 = iX + 1
C:
	i2 = cC + 1
	if uint32(i2) < uint32(eo) {
		R = i2
		cA = a4
		iX = a5
		goto eL
	}
	ep = a4
	eq = a5
	goto eI
eM:
	i1 = 1
	cC = R
	a4 = cA + i1
	a5 = i1
	goto C
eN:
	cB = 1
	iY = cA + cB
	iZ = R + cB
	if uint32(eo) <= uint32(iZ) {
		cC = R
		a4 = iY
		a5 = cB
		goto C
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if nD == 10 {
		goto eO
	}
	i0 = R
eP:
	cC = i0
	a4 = iY
	a5 = cB
	goto C
eO:
	i0 = iZ
	goto eP
eJ:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = a6
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = am
	i5 = *(*int32)(unsafe.Add(a, uint32(am)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = i5 + 7456
	*(*uint8)(unsafe.Add(a, uint32(l)+144)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(l)+92)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(l)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+164)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(l)+172)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = am + 184
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 88
	i6 = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if i6 != 0 {
		goto eQ
	}
eR:
	er = 1
ac:
	nH = *(*int32)(unsafe.Add(a, uint32(am+er<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = nH
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(i9)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = i9
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = eq
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = ep
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	nJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = i3
	if nI != 0 {
		goto eS
	}
	ja = 8637602
eT:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = ja
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 202
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 213
	nK = m.G0
	jb = 16
	cD = nK - jb
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = l
	m.StepsLeft = b - 1
	Fn6544(m, l+88, l+60, 0, 87, cD+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cD + jb
	jc = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if jc != 0 {
		goto eU
	}
eV:
	jd = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if jd != 0 {
		goto eW
	}
eX:
	m.StepsLeft = b - 1
	Fn3107(m, l+88)
	a = m.M
	b = m.StepsLeft
	goto eK
eQ:
	i7 = 2
	i8 = *(*int32)(unsafe.Add(a, uint32(i5)+568))
	if i8 == 0 {
		er = i7
		goto ac
	}
	nG = *(*int32)(unsafe.Add(a, uint32(i6)+296))
	if nG != i8 {
		er = i7
		goto ac
	}
	goto eR
eS:
	ja = nJ
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn1062(m, jc)
	a = m.M
	b = m.StepsLeft
	goto eV
eW:
	nL = *(*int32)(unsafe.Add(a, uint32(l)+196))
	m.StepsLeft = b - 1
	Fn3111(m, l+88, jd, nL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = 0
	goto eX
dD:
	m.StepsLeft = b - 1
	nR = Fn11117(m, eJ, 8, 32)
	a = m.M
	b = m.StepsLeft
	if nR == 0 {
		goto c
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ji = nS
	goto dE
dF:
	jk = jj - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = jk
	ar = jk
	bf = w
	bg = je
	goto f
cO:
	jn = eu
	cE = jl
	S = jm
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch nW - 10 {
	case 0:
		goto eZ
	default:
	case 3:
		goto e0
	}
	a8 = jn + 1
	a9 = cE
	cG = S
D:
	js = cG + 1
	if uint32(js) < uint32(ev) {
		jn = a8
		cE = a9
		S = js
		goto eY
	}
	ew = a8
	ex = a9
	goto cP
eZ:
	jr = 1
	a8 = jr
	a9 = cE + jr
	cG = S
	goto D
e0:
	cF = 1
	jo = cE + cF
	jp = S + cF
	if uint32(ev) <= uint32(jp) {
		a8 = cF
		a9 = jo
		cG = S
		goto D
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if nX == 10 {
		goto e1
	}
	jq = S
e2:
	a8 = cF
	a9 = jo
	cG = jq
	goto D
e1:
	jq = jp
	goto e2
cQ:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = ba
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = an
	jv = *(*int32)(unsafe.Add(a, uint32(an)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = jv + 7456
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(n)+92)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(n)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(n)+172)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = an + 184
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = n + 88
	jw = *(*int32)(unsafe.Add(a, uint32(an)+88))
	if jw != 0 {
		goto e3
	}
e4:
	ey = 1
ad:
	n1 = *(*int32)(unsafe.Add(a, uint32(an+ey<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = n1
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(jz)
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = jz
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = ew
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ex
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = jt
	if n2 != 0 {
		goto e5
	}
	jA = 8637602
e6:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = jA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 202
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 213
	n4 = m.G0
	jB = 16
	cH = n4 - jB
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = n
	m.StepsLeft = b - 1
	Fn6544(m, n+88, n+60, 0, 87, cH+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cH + jB
	jC = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if jC != 0 {
		goto e7
	}
e8:
	jD = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if jD != 0 {
		goto e9
	}
fa:
	m.StepsLeft = b - 1
	Fn3107(m, n+88)
	a = m.M
	b = m.StepsLeft
	goto cR
e3:
	jx = 2
	jy = *(*int32)(unsafe.Add(a, uint32(jv)+568))
	if jy == 0 {
		ey = jx
		goto ad
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(jw)+296))
	if n0 != jy {
		ey = jx
		goto ad
	}
	goto e4
e5:
	jA = n3
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn1062(m, jC)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	n5 = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	Fn3111(m, n+88, jD, n5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = 0
	goto fa
cJ:
	jG = ez
	cI = jE
	U = jF
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch oa - 10 {
	case 0:
		goto fc
	default:
	case 3:
		goto fd
	}
	bb = jG + 1
	bc = cI
	cK = U
E:
	jL = cK + 1
	if uint32(jL) < uint32(eA) {
		jG = bb
		cI = bc
		U = jL
		goto fb
	}
	eB = bb
	eC = bc
	goto cK
fc:
	jK = 1
	bb = jK
	bc = cI + jK
	cK = U
	goto E
fd:
	cJ = 1
	jH = cI + cJ
	jI = U + cJ
	if uint32(eA) <= uint32(jI) {
		bb = cJ
		bc = jH
		cK = U
		goto E
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if ob == 10 {
		goto fe
	}
	jJ = U
ff:
	bb = cJ
	bc = jH
	cK = jJ
	goto E
fe:
	jJ = jI
	goto ff
cL:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bd
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = ao
	jO = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = jO + 7456
	*(*uint8)(unsafe.Add(a, uint32(o)+144)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(o)+92)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(o)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(o)+164)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(o)+172)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = ao + 184
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = o + 88
	jP = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	if jP != 0 {
		goto fg
	}
fh:
	eD = 1
ae:
	of = *(*int32)(unsafe.Add(a, uint32(ao+eD<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = of
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+84)) = uint8(jS)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = jS
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = eB
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = eC
	og = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	oh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = jM
	if og != 0 {
		goto fi
	}
	jT = 8637602
fj:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = jT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 202
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 213
	oi = m.G0
	jU = 16
	cL = oi - jU
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = o
	m.StepsLeft = b - 1
	Fn6544(m, o+88, o+60, 0, 87, cL+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cL + jU
	jV = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if jV != 0 {
		goto fk
	}
fl:
	jW = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if jW != 0 {
		goto fm
	}
fn:
	m.StepsLeft = b - 1
	Fn3107(m, o+88)
	a = m.M
	b = m.StepsLeft
	goto cM
fg:
	jQ = 2
	jR = *(*int32)(unsafe.Add(a, uint32(jO)+568))
	if jR == 0 {
		eD = jQ
		goto ae
	}
	oe = *(*int32)(unsafe.Add(a, uint32(jP)+296))
	if oe != jR {
		eD = jQ
		goto ae
	}
	goto fh
fi:
	jT = oh
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
	goto fl
fm:
	oj = *(*int32)(unsafe.Add(a, uint32(o)+196))
	m.StepsLeft = b - 1
	Fn3111(m, o+88, jW, oj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	goto fn
ao:
	m.StepsLeft = b - 1
	or = Fn11117(m, eJ, 8, 32)
	a = m.M
	b = m.StepsLeft
	if or == 0 {
		s = be
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j0 = os
	goto ap
ak:
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ow = *(*int32)(unsafe.Add(a, uint32(ov+ar<<3-8)))
	eL = ow
	au = bf
	aa = bg
	goto ag
fo:
	j6 = 1
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oz == j6 {
		s = j6
		goto a
	}
	cM = 1
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(j7) < uint32(as) {
		goto fp
	}
	eF = cM
	eG = cM
fq:
	ke = 8536599
	oC = m.G0
	p = oC - 224
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = eF
	kf = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, p+213, kf, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = eG
	m.StepsLeft = b - 1
	Fn2728(m, p+202, kf, p+32)
	a = m.M
	b = m.StepsLeft
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if oD == 1 {
		goto fr
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ke
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = p + 213
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 202
	m.StepsLeft = b - 1
	Fn1069(m, oK, 87, p+16)
	a = m.M
	b = m.StepsLeft
fs:
	m.G0 = p + 224
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(oL == 1)
	goto a
al:
	as = j3
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	j5 = ox - 9
	if base.B2i32(23 < uint32(j5))|base.B2i32(int32(1)<<(uint(j5)%32)&8388627 == 0) != 0 {
		goto fo
	}
	eE = as + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eE
	if j4 != eE {
		as = eE
		goto ft
	}
	goto am
fp:
	j8 = cM
	V = j7
	cN = cM
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch oA - 10 {
	case 0:
		goto fv
	default:
	case 3:
		goto fw
	}
	bh = j8 + 1
	cP = V
	bi = cN
F:
	kd = cP + 1
	if uint32(kd) < uint32(as) {
		j8 = bh
		V = kd
		cN = bi
		goto fu
	}
	eF = bh
	eG = bi
	goto fq
fv:
	kc = 1
	bh = kc
	cP = V
	bi = cN + kc
	goto F
fw:
	cO = 1
	j9 = cN + cO
	ka = V + cO
	if uint32(as) <= uint32(ka) {
		bh = cO
		cP = V
		bi = j9
		goto F
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if oB == 10 {
		goto fx
	}
	kb = V
fy:
	bh = cO
	cP = kb
	bi = j9
	goto F
fx:
	kb = ka
	goto fy
fr:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = bj
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = at
	kg = *(*int32)(unsafe.Add(a, uint32(at)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = kg + 7456
	*(*uint8)(unsafe.Add(a, uint32(p)+144)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+92)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+172)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = at + 184
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 88
	kh = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if kh != 0 {
		goto fz
	}
fA:
	eH = 1
af:
	oF = *(*int32)(unsafe.Add(a, uint32(at+eH<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = oF
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(kk)
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = kk
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = eF
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = eG
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ke
	if oG != 0 {
		goto fB
	}
	kl = 8637602
fC:
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = kl
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 202
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 213
	oI = m.G0
	km = 16
	cQ = oI - km
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = p
	m.StepsLeft = b - 1
	Fn6544(m, p+88, p+60, 0, 87, cQ+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cQ + km
	kn = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if kn != 0 {
		goto fD
	}
fE:
	ko = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if ko != 0 {
		goto fF
	}
fG:
	m.StepsLeft = b - 1
	Fn3107(m, p+88)
	a = m.M
	b = m.StepsLeft
	goto fs
fz:
	ki = 2
	kj = *(*int32)(unsafe.Add(a, uint32(kg)+568))
	if kj == 0 {
		eH = ki
		goto af
	}
	oE = *(*int32)(unsafe.Add(a, uint32(kh)+296))
	if oE != kj {
		eH = ki
		goto af
	}
	goto fA
fB:
	kl = oH
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn1062(m, kn)
	a = m.M
	b = m.StepsLeft
	goto fE
fF:
	oJ = *(*int32)(unsafe.Add(a, uint32(p)+196))
	m.StepsLeft = b - 1
	Fn3111(m, p+88, ko, oJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	goto fG
}
func Fn6949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var im, c, in, o, io, bs, ip, iq, ir, u, dM, aJ, dN, dO, is, dP int32
	var ab, ac, ad, v, bt, bu, au, bv, it, dQ, dR, iu, dS, dT, aK, bw int32
	var bx, by, dU, bz, dV, iv, iw, dW, dX, dY, dZ, d0, bA, bB, bC, bD int32
	var d1, ix, iy, d2, d3, d4, ae, af, W, X, av, Y, d5, iz, d6, d7 int32
	var iA, iB, iC, d8, bE, iD, aL, aw, w, aM, ax, aN, d9, ea, x, y int32
	var eb, L, bF, ec, ed, ee, ef, eg, eh, ei, ej, bG, bH, ek, el, em int32
	var ay, t, en, eo, aO, ep, eq, bI, er, bJ, es, bK, et, eu, ev, ew int32
	var bL, ex, ey, bM, ez, bN, bO, eA, iE, eB, az, iF, z, bP, eC, aA int32
	var iG, iH, A, iI, aB, eD, bQ, eE, aP, eF, eG, eH, eI, bR, eJ, eK int32
	var eL, iJ, eM, eN, eO, eP, eQ, bS, bT, bU, eR, iK, eS, eT, eU, bV int32
	var bW, eV, iL, iM, eW, eX, iN, iO, aQ, iP, ag, ah, eY, iQ, eZ, aR int32
	var e0, iR, bX, e1, iS, e2, e3, e4, iT, bY, e5, iU, e6, e7, iV, iW int32
	var iX, iY, iZ, bZ, b0, e8, aC, e9, i0, i1, B, i2, aD, fa, b1, fb int32
	var aS, fc, fd, fe, ff, b2, fg, fh, fi, i3, fj, fk, fl, fm, fn, b3 int32
	var b4, b5, fo, i4, fp, fq, fr, b6, b7, fs, i5, i6, ft, fu, i7, i8 int32
	var aT, i9, ai, aj, fv, ja, fw, aU, fx, jb, b8, fy, jc, fz, fA, fB int32
	var jd, b9, fC, je, fD, fE, jf, jg, jh, ji, jj, jk, jl, ak, N, ca int32
	var aV, fF, cb, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, fG, cc, fH int32
	var aE, jw, jx, O, aW, fI, cd, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, fJ, ce, fK, aF, jI, jJ, fL, aX, fM, fN, jK, aY, fO, fP, fQ int32
	var fR, fS, fT, aZ, cf, fU, cg, ch, fV, fW, fX, ci, fY, fZ, cj, f0 int32
	var ck, cl, cm, jL, f1, f2, aG, jM, f3, f4, cn, al, am, f5, jN, f6 int32
	var a0, f7, jO, co, f8, jP, f9, ga, gb, jQ, cp, gc, jR, gd, ge, jS int32
	var jT, jU, jV, jW, cq, an, ao, gf, jX, gg, a1, gh, jY, cr, gi, jZ int32
	var gj, gk, gl, j0, cs, gm, j1, gn, gp, j2, j3, j4, j5, j6, j7, Z int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, ct, kk, kl, km int32
	var n, kn, ko, cu, kp, kq, kr, d, cv, ks, gq, gr, kt, ku, gs, kv int32
	var kw, kx, ky, kz, kA, kB, kC, cw, cx, kD, D, kE, kF, ap, kG, cy int32
	var gt, kH, cz, kI, cA, gu, kJ, cB, gv, gw, kK, kL, cC, kM, kN, kO int32
	var e, cD, cE, kP, gx, gy, kQ, kR, gz, kS, kT, kU, kV, kW, kX, kY int32
	var a2, gA, kZ, k0, k1, k2, k3, k4, cF, gB, k5, a3, k6, E, cG, gC int32
	var gD, k7, C, gE, P, Q, gF, gG, gH, k8, k9, gI, cH, la, lb, lc int32
	var gJ, gK, gL, gM, ld, gN, le, lf, lg, a4, lh, li, lj, gO, gP, aa int32
	var gQ, gR, p, gS, lk, ll, lm, cI, gT, gU, ln, lo, lp, lq, lr, ls int32
	var gV, lt, lu, F, gW, lv, lw, lx, ly, lz, cJ, gX, lA, lB, lC, cK int32
	var lD, lE, a5, gY, q, gZ, a6, lF, lG, g0, cL, g1, g2, g3, lH, lI int32
	var lJ, lK, lL, lM, g4, lN, lO, G, g5, lP, lQ, lR, lS, lT, cM, g6 int32
	var lU, lV, lW, cN, lX, lY, g7, lZ, l6, cO, g8, g9, l7, l8, l9, ma int32
	var f, cP, mb, ha, hb, mc, md, hc, me, mf, mg, mh, mi, mj, mk, ml int32
	var a7, cQ, mm, H, mn, mo, aq, mp, cR, hd, mq, cS, mr, cT, he, ms int32
	var cU, hf, hg, mt, mu, cV, mv, mw, mx, g, cW, cX, my, hh, hi, mz int32
	var mA, hj, mB, mC, mD, mE, mF, mG, mH, a8, hk, mI, mJ, mK, hl, cY int32
	var mL, l, mM, a9, mN, hm, hn, ho, mO, mP, mQ, cZ, mR, mS, mT, mU int32
	var mV, hp, ba, hq, c0, mW, mX, mY, mZ, c1, c2, bb, m0, m1, m2, m3 int32
	var h, c3, m4, hr, hs, m5, m6, ht, m7, m8, m9, na, nb, nc, nd, ne int32
	var bc, c4, nf, I, ng, nh, ar, ni, c5, hu, nj, c6, nk, c7, hv, nl int32
	var c8, hw, hx, nm, nn, c9, no, np, nq, i, da, db, nr, hy, hz, ns int32
	var nt, hA, nu, nv, nw, nx, ny, nz, nA, bd, hB, nB, nC, dc, nD, hC int32
	var nE, nF, hD, nG, nH, r, nI, hE, nJ, nK, nL, hF, nM, nN, nO, nP int32
	var dd, hG, R, hH, S, nQ, nR, nS, nT, nU, nV, nW, j, de, nX, hI int32
	var hJ, nY, nZ, hK, n0, n1, n2, n3, n4, n5, n6, n7, be, df, n8, J int32
	var n9, oa, as, ob, dg, hL, oc, dh, od, di, hM, oe, dj, hN, hO, of int32
	var og, dk, oh, oi, oj, k, dl, dm, ok, hP, hQ, ol, om, hR, on, oo int32
	var op, oq, or, os, ot, bf, hS, ou, ov, aH, hT, aI, bg, ow, dn, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, s, hU, at, hV, oH, oI, hW int32
	var do, dp, dq, hX, oJ, oK, oL, oM, oN, dr, oO, oP, K, oQ, oR, oS int32
	var hY, oT, oU, hZ, oV, oW, h0, ds, oX, oY, h1, oZ, h2, dt, h3, o0 int32
	var o1, du, o2, dv, h4, dw, o3, dx, h5, o4, dy, h6, bh, o5, o6, dz int32
	var o7, o8, bi, o9, pa, bj, pb, pc, pd, pe, T, dA, pf, pg, U, dB int32
	var ph, dC, pi, pj, pk, pl int32
	var h7, h8, h9, ia, ib, ic, V, pm, pn, id, ie, ig, bk, po, dD, pp int64
	var bl, pq, dE, pr, bm, ps, dF, pt, bn, pu, dG, pv, bo, pw, dH, px int64
	var bp, py, dI, pz, ih, ii, ij, ik, bq, pA, dJ, pB, br, pC, dK, pD int64
	var pE, il, dL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iP, i9, ks, kv, lu, lD, lO, lX, mb, me, m4, m7, nG, nX, n0, oR
	im = m.G0
	c = im - 96
	m.G0 = c
	in = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = in
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	io = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = io
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if h7&-4294967296 == -498216206336 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	j8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	if ka == 25377408 {
		goto ai
	}
	km = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = km
	n = c + 8
	kn = *(*int32)(unsafe.Add(a, uint32(l2)))
	id = int64(*(*uint8)(unsafe.Add(a, uint32(kn+40))))
	if id == 0 {
		goto aj
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cF
	gB = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(gB)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	k5 = 25516536
	a3 = c + 80
	k6 = m.G0
	E = k6 - 16
	m.G0 = E
	cG = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if gC == gB {
		goto ak
	}
	C = gC
al:
	switch C {
	case 0, 9, 10, 11:
		goto am
	case 1:
		goto an
	case 2, 3, 4:
		P = 0
		Q = C
		goto c
	case 5, 6, 7:
		goto ao
	default:
	case 13, 14, 15:
		goto ap
	case 17, 18, 19:
		goto aq
	case 21, 22, 23:
		goto ar
	case 25, 26, 27:
		gE = C
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pl
	m.G0 = c + 96
	m.StepsLeft = b
	return dC
as:
	pg = m.G0
	U = pg - 1056
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 8579281
	dB = U + 32
	m.StepsLeft = b - 1
	Fn3720(m, dB, 8452071, U+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(U))) = dB
	ph = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, ph, 8631474, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dB
	base.Wasm_trap_unreachable()
	for {
	}
at:
	pe = m.G0
	T = pe - 1056
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 8579281
	dA = T + 32
	m.StepsLeft = b - 1
	Fn3720(m, dA, 8452071, T+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	pf = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, pf, 8631474, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dA
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pd = Fn6953(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	dC = pd
	goto p
av:
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bs
	u = *(*int32)(unsafe.Add(a, uint32(bs+48)))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dM == 0 {
		goto aw
	}
	dP = 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(u)+56)))
	ac = dP - ab
	ad = int32(1) << (uint(ac) % 32)
	v = *(*int32)(unsafe.Add(a, uint32(u)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(aJ+40)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ+dP)))
	au = aJ + 16
	h8 = *(*int64)(unsafe.Add(a, uint32(au)))
	bv = base.I32_wrap_i64(h8)
	it = *(*int32)(unsafe.Add(a, uint32(bv)))
	dQ = 192
	if it&dQ == dQ {
		goto ax
	}
	dR = 20
ay:
	iu = *(*int32)(unsafe.Add(a, uint32(bv+dR)))
	dS = 5
	dT = (bt&255 ^ base.I32_rotl((bu^base.I32_rotl(iu, dS))*-1640531527, dS)) * -480352335
	if uint32(dT) <= 1 {
		goto az
	}
	aK = dT & -2
aA:
	bw = int32(uint32(aK) >> (uint(ab) % 32))
	bx = *(*int32)(unsafe.Add(a, uint32(v+bw<<2)))
	if bx == 0 {
		ae = v
		af = ac
		W = ad
		X = au
		av = ab
		goto l
	}
	if h8&-4294967296 != -532575944704 {
		goto aB
	}
	by = 0
aC:
	if bx&-2 != aK {
		goto q
	}
	if v != 0 {
		goto aD
	}
	dU = 0
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(v+dU<<2+bw<<3)))
	h9 = *(*int64)(unsafe.Add(a, uint32(bz+16)))
	if h9&-4294967296 != -532575944704 {
		goto aF
	}
	dV = 0
aG:
	if dV != by {
		goto q
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	if iv != bu {
		goto q
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bz+40))))
	if iw == bt&255 {
		d4 = bx
		goto J
	}
q:
	dW = -1
	dX = int32(int64(dW<<(uint(ac)%32)) ^ int64(dW))
	dY = dX & (bw + 1)
	dZ = *(*int32)(unsafe.Add(a, uint32(v+dY<<2)))
	if dZ == 0 {
		ae = v
		af = ac
		W = ad
		X = au
		av = ab
		goto l
	}
	d0 = 2
	bA = dY
	bB = dZ
	bC = d0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB&-2 != aK {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v+ad<<(uint(d0)%32)+bA<<3)))
	ia = *(*int64)(unsafe.Add(a, uint32(bD+16)))
	if ia&-4294967296 != -532575944704 {
		goto aI
	}
	d1 = 0
aJ:
	if d1 != by {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bD+32)))
	if ix != bu {
		goto r
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bD+40))))
	if iy == bt&255 {
		d4 = bB
		goto J
	}
r:
	d2 = (bA + bC) & dX
	d3 = *(*int32)(unsafe.Add(a, uint32(v+d2<<2)))
	if d3 != 0 {
		bA = d2
		bB = d3
		bC = bC + 1
		goto aH
	}
	ae = v
	af = ac
	W = ad
	X = au
	av = ab
l:
	Y = u + 56
	d5 = *(*int32)(unsafe.Add(a, uint32(X)))
	iz = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = 192
	if iz&d6 == d6 {
		goto aK
	}
	d7 = 20
aL:
	iA = *(*int32)(unsafe.Add(a, uint32(d5+d7)))
	iB = *(*int32)(unsafe.Add(a, uint32(X)+16))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if ae != 0 {
		goto aM
	}
	bE = 0
aN:
	if uint32(int32(uint32(bE*3)>>2)) <= uint32(d8+dM) {
		goto aO
	}
	aY = ae
	fO = af
	fP = W
	fQ = av
aP:
	fR = -2
	fS = 5
	fT = (base.I32_rotl((base.I32_rotl(iA, fS)^iB)*-1640531527, fS) ^ iC) * -480352335
	if uint32(fT) <= 1 {
		goto aQ
	}
	aZ = fT & fR
aR:
	cf = int32(uint32(aZ) >> (uint(fQ) % 32))
	fU = 2
	cg = aY + cf<<(uint(fU)%32)
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(ch) < uint32(fU) {
		goto aS
	}
	fW = -1
	fX = cf
	ci = 1
	fY = cg
	fZ = ch
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ | cj
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+64))
	ck = (fX + ci) & int32(int64(fW<<(uint(fO)%32))^int64(fW))
	cl = f0 + ck<<2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(cj) < uint32(cm) {
		fX = ck
		ci = ci + cj
		fY = cl
		fZ = cm
		goto aT
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	f1 = cl
	f2 = cm
	aG = f0 + int32(1)<<(uint(32-jL)%32)<<2 + ck<<3
aU:
	if f2 == 1 {
		goto aV
	}
	f4 = aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(f1))) = f4
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn
	if cn == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(cn&-1048576)))
	if al == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	am = al + 128
	f5 = c + 80
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(al)+273)))
	if jN != 1 {
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+256))
	f7 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if f7 != 0 {
		goto aX
	}
aY:
	gb = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if gb != 0 {
		goto aZ
	}
a0:
	jS = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if jS != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(jV) < uint32(jW) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, al, 20)
	a = m.M
	b = m.StepsLeft
e:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cq
	if cq == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(cq&-1048576)))
	if an == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG + 4
	ao = an + 128
	gf = c + 80
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(an)+273)))
	if jX != 1 {
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	a1 = *(*int32)(unsafe.Add(a, uint32(an)+256))
	gh = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if gh != 0 {
		goto a3
	}
a4:
	gl = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if gl != 0 {
		goto a5
	}
a6:
	j2 = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	if j2 != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if uint32(j5) < uint32(j6) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, an, 20)
	a = m.M
	b = m.StepsLeft
f:
	j7 = *(*int32)(unsafe.Add(a, uint32(u)+68))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = j7 + 1
	goto H
ag:
	bs = base.I32_wrap_i64(h7)
	ip = *(*int32)(unsafe.Add(a, uint32(bs)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	if ir == 25377344 {
		goto av
	}
	goto ah
aw:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+56)))
	dO = 32 - dN
	is = *(*int32)(unsafe.Add(a, uint32(u)+64))
	ae = is
	af = dO
	W = int32(1) << (uint(dO) % 32)
	X = aJ + 16
	av = dN
	goto l
ax:
	dR = 28
	goto ay
az:
	aK = -2
	goto aA
aB:
	by = bv
	goto aC
J:
	if 1 < uint32(d4) {
		goto H
	}
	ae = v
	af = ac
	W = ad
	X = au
	av = ab
	goto l
aD:
	dU = ad
	goto aE
aF:
	dV = base.I32_wrap_i64(h9)
	goto aG
aI:
	d1 = base.I32_wrap_i64(ia)
	goto aJ
aK:
	d7 = 28
	goto aL
aM:
	bE = W
	goto aN
aO:
	iD = m.G0
	aL = iD - 16
	m.G0 = aL
	aw = 2
	if uint32(d8) < uint32(int32(uint32(bE)>>(uint(aw)%32))) {
		goto a9
	}
	w = W
ba:
	if 1073741824 < uint32(w) {
		aX = aw
		goto s
	}
	ib = base.I64_extend_i32_u(w) * 12
	if base.I32_wrap_i64(int64(uint64(ib)>>32)) != 0 {
		aX = aw
		goto s
	}
	ic = *(*int64)(unsafe.Add(a, uint32(Y)))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	ax = Fn1061(m, base.I32_wrap_i64(ib))
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		aX = aw
		goto s
	}
	if aM != 0 {
		goto bb
	}
	aN = 0
bc:
	if w == 0 {
		goto K
	}
	d9 = w & 7
	ea = ax + w<<2
	if uint32(w) < 8 {
		goto bd
	}
	x = ax
	y = ea
	eb = w & 2147483640
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	V = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(x+4))) = L
	bF = 8
	*(*int64)(unsafe.Add(a, uint32(y+bF))) = V
	*(*int32)(unsafe.Add(a, uint32(x+bF))) = L
	ec = 16
	*(*int64)(unsafe.Add(a, uint32(y+ec))) = V
	*(*int32)(unsafe.Add(a, uint32(x+12))) = L
	ed = 24
	*(*int64)(unsafe.Add(a, uint32(y+ed))) = V
	*(*int32)(unsafe.Add(a, uint32(x+ec))) = L
	ee = 32
	*(*int64)(unsafe.Add(a, uint32(y+ee))) = V
	*(*int32)(unsafe.Add(a, uint32(x+20))) = L
	*(*int64)(unsafe.Add(a, uint32(y+40))) = V
	*(*int32)(unsafe.Add(a, uint32(x+ed))) = L
	*(*int64)(unsafe.Add(a, uint32(y+48))) = V
	*(*int32)(unsafe.Add(a, uint32(x+28))) = L
	*(*int64)(unsafe.Add(a, uint32(y+56))) = V
	ef = x + ee
	eg = y - -64
	eh = eb - bF
	if eh != 0 {
		x = ef
		y = eg
		eb = eh
		goto be
	}
	if d9 == 0 {
		goto K
	}
	ei = ef
	ej = eg
bf:
	bG = ei
	bH = ej
	ek = d9
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	*(*int64)(unsafe.Add(a, uint32(bH))) = 0
	el = ek - 1
	if el != 0 {
		bG = bG + 4
		bH = bH + 8
		ek = el
		goto bg
	}
K:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	if uint32(w) < 2 {
		goto bh
	}
	em = base.I32_clz(w - 1)
bi:
	*(*int64)(unsafe.Add(a, uint32(Y))) = base.I64_extend_i32_u(em) | ic&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = Y
	if aN != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	aX = 1
s:
	m.G0 = aL + 16
	if aX == 2 {
		goto au
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+56)))
	fN = 32 - fM
	jK = *(*int32)(unsafe.Add(a, uint32(u)+64))
	aY = jK
	fO = fN
	fP = int32(1) << (uint(fN) % 32)
	fQ = fM
	goto aP
a9:
	w = aw << (uint(af) % 32)
	goto ba
bb:
	aN = int32(1) << (uint(32-base.I32_wrap_i64(ic)&255) % 32)
	goto bc
bd:
	ei = ax
	ej = ea
	goto bf
bh:
	em = 32
	goto bi
bj:
	ay = aM
	t = aM + aN<<2
	en = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(eo) < 2 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eq = 32 - ep
	bI = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	er = eo & -2
	bJ = int32(uint32(er) >> (uint(ep) % 32))
	es = 2
	bK = bI + bJ<<(uint(es)%32)
	et = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(et) < uint32(es) {
		goto bm
	}
	ev = -1
	ew = bK
	bL = 1
	ex = bJ
	ey = et
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey | bM
	ez = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	bN = (bL + ex) & int32(int64(ev<<(uint(eq)%32))^int64(ev))
	bO = ez + bN<<2
	eA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(bM) < uint32(eA) {
		ew = bO
		bL = bL + bM
		ex = bN
		ey = eA
		goto bn
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eB = bO
	az = ez + int32(1)<<(uint(32-iE)%32)<<2 + bN<<3
bo:
	*(*int32)(unsafe.Add(a, uint32(eB))) = er
	iF = m.G0
	z = iF - 16
	m.G0 = z
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if bP != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	b0 = az + 4
	if bZ != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
N:
	m.G0 = z + 16
	jk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(jk) < 2 {
		goto L
	}
	jl = m.G0
	ak = jl - 16
	m.G0 = ak
	N = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if N == 0 {
		goto g
	}
	ca = t + 4
	aV = N & -1048576
	fF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fF == 0 {
		goto br
	}
	aE = fF
bs:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ca
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+273)))
	if jw != 1 {
		goto g
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aE)+156))
	if ca == jx {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1413(m, aE+128, ak+8)
	a = m.M
	b = m.StepsLeft
g:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O == 0 {
		goto h
	}
	aW = O & -1048576
	fI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fI == 0 {
		goto bu
	}
	aF = fI
bv:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = t
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+273)))
	if jI != 1 {
		goto h
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aF)+156))
	if t == jJ {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn1413(m, aF+128, ak+12)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ak + 16
L:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	fL = en + 1
	if fL != aN {
		ay = ay + 4
		t = t + 8
		en = fL
		goto bl
	}
	goto bk
bm:
	if bI != 0 {
		goto bx
	}
	eu = 0
by:
	eB = bK
	az = bI + eu<<2 + bJ<<3
	goto bo
bx:
	eu = int32(1) << (uint(eq) % 32)
	goto by
bp:
	eC = bP & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(eC)))
	if aA == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+273)))
	if iG != 1 {
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aA)+156))
	if t == iH {
		goto bz
	}
	A = aA + 128
	iI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if iI == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eD = -2
	bQ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eE = bQ * -480352335
	if uint32(eE) <= 1 {
		goto bA
	}
	aP = eE & eD
bB:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	eG = int32(uint32(aP) >> (uint(eF) % 32))
	eH = eG << 2
	eI = aB + eH
	bR = *(*int32)(unsafe.Add(a, uint32(eI)))
	if bR == 0 {
		goto a
	}
	eJ = 32 - eF
	if aB != 0 {
		goto bC
	}
	eK = 0
bD:
	eL = aB + eK<<2
	if aP == bR&-2 {
		goto bE
	}
bF:
	eM = -1
	eN = int32(int64(eM<<(uint(eJ)%32)) ^ int64(eM))
	eO = eN & (eG + 1)
	eP = aB + eO<<2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eQ == 0 {
		goto a
	}
	bS = 2
	bT = eQ
	bU = eO
	eR = eP
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == bT&-2 {
		goto bH
	}
bI:
	eS = (bS + bU) & eN
	eT = aB + eS<<2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU != 0 {
		bS = bS + 1
		bT = eU
		bU = eS
		eR = eT
		goto bG
	}
a:
	*(*int32)(unsafe.Add(a, uint32(az))) = bP
	ag = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ag == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = az
	ah = ag + 128
	eY = z + 12
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+273)))
	if iQ != 1 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)+256))
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if e0 != 0 {
		goto bJ
	}
bK:
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if e4 != 0 {
		goto bL
	}
bM:
	iV = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if iV != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if uint32(iY) < uint32(iZ) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, ag, 20)
	a = m.M
	b = m.StepsLeft
m:
	goto M
bz:
	*(*int32)(unsafe.Add(a, uint32(aA)+156)) = 0
	goto a
bA:
	aP = eD
	goto bB
bC:
	eK = int32(1) << (uint(eJ) % 32)
	goto bD
O:
	if uint32(bV) < 2 {
		goto a
	}
	if bV&1 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
bQ:
	iM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eW = 1
	eX = iM - eW
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = eX
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	iO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if iO != 0 {
		goto bR
	}
	aQ = 0
bS:
	if base.B2i32(uint32(aQ) < 5)|base.B2i32(uint32(int32(uint32(aQ)>>2)) < uint32(eX)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iP = Fn1135(m, A, int32(uint32(aQ)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
bE:
	iJ = *(*int32)(unsafe.Add(a, uint32(eH+eL)))
	if iJ == bQ {
		bV = bR
		bW = eI
		goto O
	}
	goto bF
bH:
	iK = *(*int32)(unsafe.Add(a, uint32(eL+bU<<2)))
	if iK == bQ {
		bV = bT
		bW = eR
		goto O
	}
	goto bI
bP:
	eV = 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eV
	iL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = iL + eV
	goto bQ
bR:
	aQ = eW << (uint(32-iN) % 32)
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	iR = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	bX = iR
	e1 = e0 << 2
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(eZ-iS) <= 1048575 {
		goto m
	}
	e2 = 4
	e3 = e1 - e2
	if e3 != 0 {
		bX = bX + e2
		e1 = e3
		goto bU
	}
	goto bK
bL:
	iT = *(*int32)(unsafe.Add(a, uint32(aR)+80))
	bY = iT
	e5 = e4 << 2
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(eZ-iU) <= 1048575 {
		goto m
	}
	e6 = 4
	e7 = e5 - e6
	if e7 != 0 {
		bY = bY + e6
		e5 = e7
		goto bV
	}
	goto bM
bN:
	m.StepsLeft = b - 1
	iW = Fn1535(m, ah, ag+156)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto bT
	}
	goto bO
bq:
	e8 = bZ & -1048576
	aC = *(*int32)(unsafe.Add(a, uint32(e8)))
	if aC == 0 {
		goto b
	}
	e9 = t + 4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e9
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+273)))
	if i0 != 1 {
		goto b
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aC)+156))
	if e9 == i1 {
		goto bW
	}
	B = aC + 128
	i2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if i2 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fa = -2
	b1 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	fb = b1 * -480352335
	if uint32(fb) <= 1 {
		goto bX
	}
	aS = fb & fa
bY:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	fd = int32(uint32(aS) >> (uint(fc) % 32))
	fe = fd << 2
	ff = aD + fe
	b2 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if b2 == 0 {
		goto b
	}
	fg = 32 - fc
	if aD != 0 {
		goto bZ
	}
	fh = 0
b0:
	fi = aD + fh<<2
	if aS == b2&-2 {
		goto b1
	}
b2:
	fj = -1
	fk = int32(int64(fj<<(uint(fg)%32)) ^ int64(fj))
	fl = fk & (fd + 1)
	fm = aD + fl<<2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn == 0 {
		goto b
	}
	b3 = 2
	b4 = fn
	b5 = fl
	fo = fm
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == b4&-2 {
		goto b4
	}
b5:
	fp = (b3 + b5) & fk
	fq = aD + fp<<2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	if fr != 0 {
		b3 = b3 + 1
		b4 = fr
		b5 = fp
		fo = fq
		goto b3
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	ai = *(*int32)(unsafe.Add(a, uint32(e8)))
	if ai == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b0
	aj = ai + 128
	fv = z + 12
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+273)))
	if ja != 1 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)+256))
	fx = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if fx != 0 {
		goto b6
	}
b7:
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if fB != 0 {
		goto b8
	}
b9:
	jf = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	if jf != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if uint32(ji) < uint32(jj) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3388(m, ai, 20)
	a = m.M
	b = m.StepsLeft
n:
	goto N
bW:
	*(*int32)(unsafe.Add(a, uint32(aC)+156)) = 0
	goto b
bX:
	aS = fa
	goto bY
bZ:
	fh = int32(1) << (uint(fg) % 32)
	goto b0
P:
	if uint32(b6) < 2 {
		goto b
	}
	if b6&1 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
cd:
	i6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ft = 1
	fu = i6 - ft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fu
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	i8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if i8 != 0 {
		goto ce
	}
	aT = 0
cf:
	if base.B2i32(uint32(aT) < 5)|base.B2i32(uint32(int32(uint32(aT)>>2)) < uint32(fu)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i9 = Fn1135(m, B, int32(uint32(aT)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
b1:
	i3 = *(*int32)(unsafe.Add(a, uint32(fe+fi)))
	if i3 == b1 {
		b6 = b2
		b7 = ff
		goto P
	}
	goto b2
b4:
	i4 = *(*int32)(unsafe.Add(a, uint32(fi+b5<<2)))
	if i4 == b1 {
		b6 = b4
		b7 = fo
		goto P
	}
	goto b5
cc:
	fs = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fs
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i5 + fs
	goto cd
ce:
	aT = ft << (uint(32-i7) % 32)
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	jb = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	b8 = jb
	fy = fx << 2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(fw-jc) <= 1048575 {
		goto n
	}
	fz = 4
	fA = fy - fz
	if fA != 0 {
		b8 = b8 + fz
		fy = fA
		goto ch
	}
	goto b7
b8:
	jd = *(*int32)(unsafe.Add(a, uint32(aU)+80))
	b9 = jd
	fC = fB << 2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(b9)))
	if uint32(fw-je) <= 1048575 {
		goto n
	}
	fD = 4
	fE = fC - fD
	if fE != 0 {
		b9 = b9 + fD
		fC = fE
		goto ci
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	jg = Fn1535(m, aj, ai+156)
	a = m.M
	b = m.StepsLeft
	if jg == 0 {
		goto cg
	}
	goto cb
br:
	cb = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)+8))))
	if jm == 0 {
		goto g
	}
	jn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(jn)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		cc = N
		goto Q
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+16)))
	if jo == 1 {
		goto cj
	}
ck:
	jt = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, jt, N, jv)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if fG == 0 {
		goto g
	}
	cc = fG
Q:
	fH = *(*int32)(unsafe.Add(a, uint32(cc&-1048576)))
	if fH == 0 {
		goto g
	}
	aE = fH
	goto bs
cj:
	jp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+68))
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr+172)))
	if jq != js {
		cc = N
		goto Q
	}
	goto ck
bt:
	*(*int32)(unsafe.Add(a, uint32(aE)+156)) = 0
	goto g
bu:
	cd = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cd)+8))))
	if jy == 0 {
		goto h
	}
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(jz)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		ce = O
		goto R
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+16)))
	if jA == 1 {
		goto cl
	}
cm:
	jF = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, jF, O, jH)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if fJ == 0 {
		goto h
	}
	ce = fJ
R:
	fK = *(*int32)(unsafe.Add(a, uint32(ce&-1048576)))
	if fK == 0 {
		goto h
	}
	aF = fK
	goto bv
cl:
	jB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+68))
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD+172)))
	if jC != jE {
		ce = O
		goto R
	}
	goto cm
bw:
	*(*int32)(unsafe.Add(a, uint32(aF)+156)) = 0
	goto h
aQ:
	aZ = fR
	goto aR
aS:
	if aY != 0 {
		goto cn
	}
	fV = 0
co:
	f1 = cg
	f2 = ch
	aG = aY + fV<<2 + cf<<3
	goto aU
cn:
	fV = fP
	goto co
aV:
	jM = *(*int32)(unsafe.Add(a, uint32(u)+72))
	f3 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = jM - f3
	f4 = aZ | f3
	goto aW
cp:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	jO = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	co = jO
	f8 = f7 << 2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(f6-jP) <= 1048575 {
		goto e
	}
	f9 = 4
	ga = f8 - f9
	if ga != 0 {
		co = co + f9
		f8 = ga
		goto cq
	}
	goto aY
aZ:
	jQ = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	cp = jQ
	gc = gb << 2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if uint32(f6-jR) <= 1048575 {
		goto e
	}
	gd = 4
	ge = gc - gd
	if ge != 0 {
		cp = cp + gd
		gc = ge
		goto cr
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	jT = Fn1535(m, am, al+156)
	a = m.M
	b = m.StepsLeft
	if jT == 0 {
		goto cp
	}
	goto a2
cs:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	cr = jY
	gi = gh << 2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(gg-jZ) <= 1048575 {
		goto f
	}
	gj = 4
	gk = gi - gj
	if gk != 0 {
		cr = cr + gj
		gi = gk
		goto ct
	}
	goto a4
a5:
	j0 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	cs = j0
	gm = gl << 2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if uint32(gg-j1) <= 1048575 {
		goto f
	}
	gn = 4
	gp = gm - gn
	if gp != 0 {
		cs = cs + gn
		gm = gp
		goto cu
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	j3 = Fn1535(m, ao, an+156)
	a = m.M
	b = m.StepsLeft
	if j3 == 0 {
		goto cs
	}
	goto a8
ai:
	kb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(l2)))
	pm = int64(*(*uint8)(unsafe.Add(a, uint32(kc+40))))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	kd = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	if kd == 0 {
		goto cv
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ke != 0 {
		goto cw
	}
	*(*int64)(unsafe.Add(a, uint32(Z+32))) = -541165879296
	pn = *(*int64)(unsafe.Add(a, uint32(Z+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = pn
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kg
	m.StepsLeft = b - 1
	kh = Fn1743(m, Z, l0, c+88, 8637704)
	a = m.M
	b = m.StepsLeft
	ki = *(*int32)(unsafe.Add(a, uint32(c)+80))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
	ct = kh
S:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(kk))) = kl
	dC = ct
	goto p
cv:
	ct = 1
	goto S
cw:
	m.StepsLeft = b - 1
	kf = Fn6950(m, l0, c+68, c+32, base.B2i32(pm != 0))
	a = m.M
	b = m.StepsLeft
	ct = kf
	goto S
o:
	pb = *(*int32)(unsafe.Add(a, uint32(c)))
	pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pc
	dC = bj
	goto p
aj:
	ko = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ie = *(*int64)(unsafe.Add(a, uint32(ko - -64)))
	if ie&-4294967296 != -523986010112 {
		goto cx
	}
cy:
	cu = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 660, cu, 1)
	a = m.M
	b = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if kp <= 1 {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kC
	cw = c + 88
	cx = 0
	kD = m.G0
	D = kD - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l0 + 12
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 4
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = kE
	m.StepsLeft = b - 1
	kF = Fn6741(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	if kF == cx {
		cC = cx
		goto T
	}
	ap = l0 + 1128
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ap == kG {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = kH
	cz = l0 + 1104
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if cz == kI {
		goto cC
	}
cD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ap == kJ {
		goto cE
	}
cF:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = gw
	kK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if kK == gw {
		cC = 1
		goto T
	}
	m.StepsLeft = b - 1
	kL = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	cC = kL
T:
	kM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN
	m.G0 = D + 16
	if cC != 0 {
		goto cG
	}
	gA = cu
cH:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k0
	bj = gA
	goto o
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ig | -498216206336
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = k1
	m.StepsLeft = b - 1
	k2 = Fn1963(m, l0, n, c+88)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k4
	bj = k2
	goto o
cx:
	ig = ie & 4294967295
	if ig != 0 {
		goto cI
	}
	goto cy
cz:
	kq = 8637704
	kr = m.G0
	d = kr - 96
	m.G0 = d
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = *(*int64)(unsafe.Add(a, uint32(cv+16)))
	if base.I32_wrap_i64(bk)&1 != 0 {
		goto t
	}
	if base.B2i32(bk&8 == 0) == 0 {
		goto cJ
	}
	gq = 32
	po = *(*int64)(unsafe.Add(a, uint32(cv+gq)))
	gr = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gr
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = po
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = kt
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gr
	dD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = dD
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ku
	pp = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = pp
	m.StepsLeft = b - 1
	kv = Fn5157(m, l0, d+gq, 8637704, d+40, d+16, gs)
	a = m.M
	b = m.StepsLeft
	kw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(kw))) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kB
t:
	m.G0 = d + 96
	bj = cu
	goto o
cJ:
	if bk&16 != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(cv+16))) = bk&4294967278 | -541165879280
	m.StepsLeft = b - 1
	ks = Fn1950(m, l0, n, kq, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	goto t
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = cy + 3816
	gt = *(*int32)(unsafe.Add(a, uint32(cy)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = gt
	*(*int32)(unsafe.Add(a, uint32(gt))) = ap
	*(*int32)(unsafe.Add(a, uint32(cy)+3820)) = ap
	goto cB
cC:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = cA + 3936
	gu = *(*int32)(unsafe.Add(a, uint32(cA)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = gu
	*(*int32)(unsafe.Add(a, uint32(gu))) = cz
	*(*int32)(unsafe.Add(a, uint32(cA)+3940)) = cz
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = cB + 3816
	gv = *(*int32)(unsafe.Add(a, uint32(cB)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = gv
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap
	*(*int32)(unsafe.Add(a, uint32(cB)+3820)) = ap
	goto cF
cG:
	kO = m.G0
	e = kO - 96
	m.G0 = e
	cD = 1
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = *(*int64)(unsafe.Add(a, uint32(cE+16)))
	if base.I32_wrap_i64(bl)&cD != 0 {
		a2 = cD
		goto u
	}
	if base.B2i32(bl&8 == 0) == 0 {
		goto cK
	}
	gx = 32
	pq = *(*int64)(unsafe.Add(a, uint32(cE+gx)))
	gy = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gy
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = pq
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kQ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gy
	dE = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = dE
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = dE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = kR
	pr = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = pr
	m.StepsLeft = b - 1
	kS = Fn5157(m, l0, e+gx, 8637704, e+40, e+16, gz)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	kU = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	a2 = kS
u:
	m.G0 = e + 96
	gA = a2
	goto cH
cK:
	if bl&16 != 0 {
		a2 = cD
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(cE+16))) = bl&4294967278 | -541165879280
	m.StepsLeft = b - 1
	kP = Fn1950(m, l0, n, cw, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	a2 = kP
	goto u
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gQ
	if aa != 0 {
		goto cM
	}
	cO = cF
	g8 = gQ
	g9 = o
cN:
	*(*int32)(unsafe.Add(a, uint32(g9))) = g8
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	l7 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l7
	if cO == 0 {
		goto cO
	}
	if l5 == 0 {
		goto cP
	}
	hl = 32
	cY = 0
	mL = m.G0
	l = mL - hl
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cY
	mM = 45
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(mM)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	m.StepsLeft = b - 1
	a9 = Fn6851(m, l0, 25380976, 8637760, l+16)
	a = m.M
	b = m.StepsLeft
	if a9 == cY {
		goto cQ
	}
	hm = a9 + 16
	*(*int64)(unsafe.Add(a, uint32(hm))) = -541165879296
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if hn&512 != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 12
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = mQ
	c0 = hm
cT:
	mW = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = base.I64_extend_i32_u(hl|mW) | -541165879288
	mX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c1 = mY
	c2 = mX
	bb = mZ
U:
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	m.G0 = l + 32
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bb
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = m0
	if bb == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dc
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = nD
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	hC = Fn6707(m, l0, 8526151, 8, c+72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hC
	if hC == dc {
		goto cV
	}
	hD = 0
	nG = 8637760
	nH = m.G0
	r = nH - 32
	m.G0 = r
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hD
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = nI
	hE = *(*int32)(unsafe.Add(a, _consts[16]))
	if hE == hD {
		goto cW
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	nO = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	nP = Fn5881(m, l0, 25515592, nN, hE, nO, 0)
	a = m.M
	b = m.StepsLeft
	dd = nP
cX:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dd
	if dd != 0 {
		goto V
	}
	S = 0
W:
	nQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	nR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nR
	m.G0 = r + 32
	nS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nT
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	if S != 0 {
		goto cY
	}
cZ:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if nU <= 1 {
		goto c0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n7
	be = 0
	df = c + 88
	n8 = m.G0
	J = n8 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l0 + 12
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J + 4
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n9
	m.StepsLeft = b - 1
	oa = Fn6741(m, l0, df)
	a = m.M
	b = m.StepsLeft
	if oa == be {
		dk = be
		goto X
	}
	as = l0 + 1128
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if as == ob {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	oc = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = oc
	dh = l0 + 1104
	od = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if dh == od {
		goto c3
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if as == oe {
		goto c5
	}
c6:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = hO
	of = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if of == hO {
		dk = 1
		goto X
	}
	m.StepsLeft = b - 1
	og = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	dk = og
X:
	oh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oi
	m.G0 = J + 16
	if dk != 0 {
		goto c7
	}
	hS = be
c8:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ov
	bh = hS
v:
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o6
	dz = bh
Y:
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o8
	bi = dz
w:
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pa
	bj = bi
	goto o
c:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[18]))
	if gG == gF {
		cH = gF
		goto Z
	}
	gH = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(gG)+24))
	if k8 == gH {
		cH = gH
		goto Z
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if k9&128 != 0 {
		goto c9
	}
	gI = 1
da:
	cH = gI
Z:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	lb = *(*int32)(unsafe.Add(a, _consts[16]))
	lc = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	gJ = Fn5881(m, l0, k5, la, lb, P, lc)
	a = m.M
	b = m.StepsLeft
	gK = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = gJ
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E + 4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = gL
	if gJ != 0 {
		goto db
	}
	gO = gL
	gP = gK
	aa = cF
dc:
	*(*int32)(unsafe.Add(a, uint32(gP))) = gO
	m.G0 = E + 16
	goto cL
ao:
	P = 2
	Q = C
	goto c
I:
	P = 16
	Q = gE
	goto c
ak:
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if 16 < uint32(gD) {
		gE = 25
		goto I
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[7]))))
	C = k7
	goto al
ar:
	P = 12
	Q = C
	goto c
aq:
	P = 8
	Q = C
	goto c
an:
	P = 7
	Q = C
	goto c
ap:
	P = 6
	Q = C
	goto c
am:
	P = 4
	Q = C
	goto c
c9:
	gI = 2
	goto da
db:
	gM = 1
	ld = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ld != 0 {
		a4 = gM
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, _consts[18]))
	if gN == 0 {
		goto aa
	}
	le = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	if le == 0 {
		goto aa
	}
	lf = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if lf&16 == 0 {
		a4 = gM
		goto x
	}
aa:
	if cG == 0 {
		goto dd
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	a4 = lg & 1
x:
	m.StepsLeft = b - 1
	lh = Fn1633(m, l0, (Q+cH)&255, a4, E+12, cG)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gO = lj
	gP = li
	aa = lh
	goto dc
dd:
	a4 = 0
	goto x
cM:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = base.I64_extend_i32_u(gR) | -498216206336
	p = *(*int32)(unsafe.Add(a, uint32(gR&-1048576)))
	if p == 0 {
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if gS != aa {
		goto de
	}
	lk = *(*int32)(unsafe.Add(a, uint32(p)+192))
	switch lk {
	case 0:
		goto df
	case 1:
		goto dg
	default:
	}
de:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if ln != 1 {
		goto d
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if lo != 0 {
		goto d
	}
	if gS != 0 {
		goto dh
	}
di:
	*(*int64)(unsafe.Add(a, uint32(p)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = aa
	lq = *(*int32)(unsafe.Add(a, uint32(p)+172))
	lr = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(lq) < uint32(lr) {
		goto d
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(p)+272)))
	if ls == 0 {
		goto dj
	}
dk:
	F = *(*int32)(unsafe.Add(a, uint32(p)+256))
	gW = *(*int32)(unsafe.Add(a, uint32(F)+144))
	lv = *(*int32)(unsafe.Add(a, uint32(gW)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+968))
	if lw == 3 {
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, uint32(F)+204))
	if lx != 99 {
		goto d
	}
	ly = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F)+208)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cJ = lz - 1
	gX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(gX) <= uint32(cJ) {
		goto dl
	}
	lA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(lA+cJ<<2)))
	*(*int32)(unsafe.Add(a, uint32(F)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(F))) = lB - -1048576
	lC = *(*int32)(unsafe.Add(a, uint32(gW)))
	cK = *(*int32)(unsafe.Add(a, uint32(lC)+68))
	lD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cK)+1260)), base.Ui32(int32(1))))
	lE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cK)+1276)), uint32(lE))
	m.StepsLeft = b - 1
	Fn7353(m, cK)
	a = m.M
	b = m.StepsLeft
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(a5+24))) = base.I64_extend_i32_u(gY) | -498216206336
	q = *(*int32)(unsafe.Add(a, uint32(gY&-1048576)))
	if q == 0 {
		goto j
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if gZ != a5 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if 2 <= uint32(a6) {
		goto dm
	}
	lG = *(*int32)(unsafe.Add(a, uint32(q)+196))
	g0 = lG + a6
	if g0 == 0 {
		goto y
	}
	cL = g0
dn:
	g1 = base.B2i32(a6 != 0)
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = g1
	g2 = 2
	if uint32(cL) <= uint32(g2) {
		goto do
	}
	g3 = cL
dp:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = g3 - g1
j:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(g7+32))) = id | -541165879296
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cO = g7
	g8 = lZ
	g9 = l6
	goto cN
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	gT = 1
	if uint32(cI) <= uint32(gT) {
		goto dq
	}
	gU = cI
dr:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = gU
	goto d
df:
	lm = *(*int32)(unsafe.Add(a, uint32(p)+196))
	cI = lm
	goto ab
dg:
	ll = *(*int32)(unsafe.Add(a, uint32(p)+196))
	cI = ll + 1
	goto ab
dq:
	gU = gT
	goto dr
dh:
	m.StepsLeft = b - 1
	lp = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if lp == 0 {
		goto at
	}
	goto di
dj:
	gV = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+272)) = uint8(gV)
	lt = *(*int32)(unsafe.Add(a, uint32(p)+252))
	lu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(lt)+2284)), base.Ui32(gV)))
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn10874(m, cJ, gX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if lH != 1 {
		goto j
	}
	lI = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)))
	if lI != 0 {
		goto j
	}
	if gZ != 0 {
		goto ds
	}
dt:
	*(*int64)(unsafe.Add(a, uint32(q)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = a5
	lK = *(*int32)(unsafe.Add(a, uint32(q)+172))
	lL = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(lK) < uint32(lL) {
		goto j
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+272)))
	if lM == 0 {
		goto du
	}
dv:
	G = *(*int32)(unsafe.Add(a, uint32(q)+256))
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+144))
	lP = *(*int32)(unsafe.Add(a, uint32(g5)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+968))
	if lQ == 3 {
		goto ac
	}
	lR = *(*int32)(unsafe.Add(a, uint32(G)+204))
	if lR != 99 {
		goto ac
	}
	lS = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G)+208)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(G)+20))
	cM = lT - 1
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(g6) <= uint32(cM) {
		goto dw
	}
	lU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(lU+cM<<2)))
	*(*int32)(unsafe.Add(a, uint32(G)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(G))) = lV - -1048576
	lW = *(*int32)(unsafe.Add(a, uint32(g5)))
	cN = *(*int32)(unsafe.Add(a, uint32(lW)+68))
	lX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cN)+1260)), base.Ui32(int32(1))))
	lY = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cN)+1276)), uint32(lY))
	m.StepsLeft = b - 1
	Fn7353(m, cN)
	a = m.M
	b = m.StepsLeft
ac:
	goto j
dm:
	if a6 != 2 {
		goto y
	}
	lF = *(*int32)(unsafe.Add(a, uint32(q)+196))
	cL = lF + 2
	goto dn
do:
	g3 = g2
	goto dp
ds:
	m.StepsLeft = b - 1
	lJ = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if lJ == 0 {
		goto as
	}
	goto dt
du:
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+272)) = uint8(g4)
	lN = *(*int32)(unsafe.Add(a, uint32(q)+252))
	lO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(lN)+2284)), base.Ui32(g4)))
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn10874(m, cM, g6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if l8 <= 1 {
		goto dx
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ml
	a7 = 0
	cQ = c + 88
	mm = m.G0
	H = mm - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0 + 12
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H + 4
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = mn
	m.StepsLeft = b - 1
	mo = Fn6741(m, l0, cQ)
	a = m.M
	b = m.StepsLeft
	if mo == a7 {
		cV = a7
		goto ad
	}
	aq = l0 + 1128
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aq == mp {
		goto dy
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = mq
	cS = l0 + 1104
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if cS == mr {
		goto dA
	}
dB:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aq == ms {
		goto dC
	}
dD:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = hg
	mt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if mt == hg {
		cV = 1
		goto ad
	}
	m.StepsLeft = b - 1
	mu = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	cV = mu
ad:
	mv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mw
	m.G0 = H + 16
	if cV != 0 {
		goto dE
	}
	hk = a7
dF:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mJ
	bi = hk
	goto w
dx:
	l9 = 8637704
	ma = m.G0
	f = ma - 96
	m.G0 = f
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = *(*int64)(unsafe.Add(a, uint32(cP+16)))
	if base.I32_wrap_i64(bm)&1 != 0 {
		goto z
	}
	if base.B2i32(bm&8 == 0) == 0 {
		goto dG
	}
	ha = 32
	ps = *(*int64)(unsafe.Add(a, uint32(cP+ha)))
	hb = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = hb
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ps
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = mc
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hb
	dF = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	md = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dF
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = dF
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = md
	pt = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = pt
	m.StepsLeft = b - 1
	me = Fn5157(m, l0, f+ha, 8637704, f+40, f+16, hc)
	a = m.M
	b = m.StepsLeft
	mf = *(*int32)(unsafe.Add(a, uint32(f)+60))
	mg = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	mk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(mj))) = mk
z:
	m.G0 = f + 96
	bi = 0
	goto w
dG:
	if bm&16 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(cP+16))) = bm&4294967278 | -541165879280
	m.StepsLeft = b - 1
	mb = Fn1950(m, l0, n, l9, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	goto z
dy:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = cR + 3816
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hd
	*(*int32)(unsafe.Add(a, uint32(hd))) = aq
	*(*int32)(unsafe.Add(a, uint32(cR)+3820)) = aq
	goto dz
dA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = cT + 3936
	he = *(*int32)(unsafe.Add(a, uint32(cT)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = he
	*(*int32)(unsafe.Add(a, uint32(he))) = cS
	*(*int32)(unsafe.Add(a, uint32(cT)+3940)) = cS
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = cU + 3816
	hf = *(*int32)(unsafe.Add(a, uint32(cU)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hf
	*(*int32)(unsafe.Add(a, uint32(hf))) = aq
	*(*int32)(unsafe.Add(a, uint32(cU)+3820)) = aq
	goto dD
dE:
	mx = m.G0
	g = mx - 96
	m.G0 = g
	cW = 1
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = *(*int64)(unsafe.Add(a, uint32(cX+16)))
	if base.I32_wrap_i64(bn)&cW != 0 {
		a8 = cW
		goto A
	}
	if base.B2i32(bn&8 == 0) == 0 {
		goto dH
	}
	hh = 32
	pu = *(*int64)(unsafe.Add(a, uint32(cX+hh)))
	hi = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = pu
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = mz
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hi
	dG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 24
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 60
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = dG
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l0 + 56
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(hj)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 88
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = mA
	pv = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = pv
	m.StepsLeft = b - 1
	mB = Fn5157(m, l0, g+hh, 8637704, g+40, g+16, hj)
	a = m.M
	b = m.StepsLeft
	mC = *(*int32)(unsafe.Add(a, uint32(g)+60))
	mD = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	mH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mH
	a8 = mB
A:
	m.G0 = g + 96
	hk = a8
	goto dF
dH:
	if bn&16 != 0 {
		a8 = cW
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(cX+16))) = bn&4294967278 | -541165879280
	m.StepsLeft = b - 1
	my = Fn1950(m, l0, n, cQ, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	a8 = my
	goto A
cP:
	m.StepsLeft = b - 1
	mK = Fn6951(m, l0, c+56)
	a = m.M
	b = m.StepsLeft
	bi = mK
	goto w
cQ:
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	c1 = mN
	c2 = l0 + 12
	bb = cY
	goto U
B:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a9
	cZ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cZ
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = mR
	m.StepsLeft = b - 1
	mS = Fn1962(m, l0, l+24)
	a = m.M
	b = m.StepsLeft
	mT = *(*int32)(unsafe.Add(a, uint32(l)+24))
	mU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mV
	hp = 0
	if mS != 0 {
		goto dI
	}
	ba = hp
dJ:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cZ
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hq
	if ba == 0 {
		c1 = hq
		c2 = cZ
		bb = hp
		goto U
	}
	c0 = ba + 16
	goto cT
cR:
	if hn&1024 == 0 {
		goto B
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+832)))
	if mO&1 != 0 {
		goto B
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+961)))
	if mP != 0 {
		goto B
	}
	goto cS
dI:
	ba = mT
	goto dJ
cU:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if m1 <= 1 {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ne
	bc = 0
	c4 = c + 88
	nf = m.G0
	I = nf - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l0 + 12
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + 4
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ng
	m.StepsLeft = b - 1
	nh = Fn6741(m, l0, c4)
	a = m.M
	b = m.StepsLeft
	if nh == bc {
		c9 = bc
		goto ae
	}
	ar = l0 + 1128
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ar == ni {
		goto dL
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = nj
	c6 = l0 + 1104
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if c6 == nk {
		goto dN
	}
dO:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ar == nl {
		goto dP
	}
dQ:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = hx
	nm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if nm == hx {
		c9 = 1
		goto ae
	}
	m.StepsLeft = b - 1
	nn = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	c9 = nn
ae:
	no = *(*int32)(unsafe.Add(a, uint32(I)+4))
	np = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(no))) = np
	m.G0 = I + 16
	if c9 != 0 {
		goto dR
	}
	hB = bc
dS:
	nB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	nC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nC
	dz = hB
	goto Y
dK:
	m2 = 8637704
	m3 = m.G0
	h = m3 - 96
	m.G0 = h
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int64)(unsafe.Add(a, uint32(c3+16)))
	if base.I32_wrap_i64(bo)&1 != 0 {
		goto C
	}
	if base.B2i32(bo&8 == 0) == 0 {
		goto dT
	}
	hr = 32
	pw = *(*int64)(unsafe.Add(a, uint32(c3+hr)))
	hs = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = hs
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = pw
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = m5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = hs
	dH = -523986010112
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 24
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + 60
	*(*int64)(unsafe.Add(a, uint32(h)+80)) = dH
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = dH
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = l0 + 56
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(ht)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 88
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = m6
	px = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(h)+88)) = px
	m.StepsLeft = b - 1
	m7 = Fn5157(m, l0, h+hr, 8637704, h+40, h+16, ht)
	a = m.M
	b = m.StepsLeft
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m9 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9
	na = *(*int32)(unsafe.Add(a, uint32(h)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(na))) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(h)+24))
	nd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(nc))) = nd
C:
	m.G0 = h + 96
	dz = 0
	goto Y
dT:
	if bo&16 != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c3+16))) = bo&4294967278 | -541165879280
	m.StepsLeft = b - 1
	m4 = Fn1950(m, l0, n, m2, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	goto C
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = c5 + 3816
	hu = *(*int32)(unsafe.Add(a, uint32(c5)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hu
	*(*int32)(unsafe.Add(a, uint32(hu))) = ar
	*(*int32)(unsafe.Add(a, uint32(c5)+3820)) = ar
	goto dM
dN:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = c7 + 3936
	hv = *(*int32)(unsafe.Add(a, uint32(c7)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = hv
	*(*int32)(unsafe.Add(a, uint32(hv))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+3940)) = c6
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = c8 + 3816
	hw = *(*int32)(unsafe.Add(a, uint32(c8)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hw
	*(*int32)(unsafe.Add(a, uint32(hw))) = ar
	*(*int32)(unsafe.Add(a, uint32(c8)+3820)) = ar
	goto dQ
dR:
	nq = m.G0
	i = nq - 96
	m.G0 = i
	da = 1
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int64)(unsafe.Add(a, uint32(db+16)))
	if base.I32_wrap_i64(bp)&da != 0 {
		bd = da
		goto D
	}
	if base.B2i32(bp&8 == 0) == 0 {
		goto dU
	}
	hy = 32
	py = *(*int64)(unsafe.Add(a, uint32(db+hy)))
	hz = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = hz
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = py
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ns
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hz
	dI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i + 24
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i + 60
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = dI
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = l0 + 56
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(hA)
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 88
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = nt
	pz = *(*int64)(unsafe.Add(a, uint32(c4)))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = pz
	m.StepsLeft = b - 1
	nu = Fn5157(m, l0, i+hy, 8637704, i+40, i+16, hA)
	a = m.M
	b = m.StepsLeft
	nv = *(*int32)(unsafe.Add(a, uint32(i)+60))
	nw = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nA
	bd = nu
D:
	m.G0 = i + 96
	hB = bd
	goto dS
dU:
	if bp&16 != 0 {
		bd = da
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(db+16))) = bp&4294967278 | -541165879280
	m.StepsLeft = b - 1
	nr = Fn1950(m, l0, n, c4, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	bd = nr
	goto D
cY:
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = pE | -498216206336
	aH = 4
	hT = S + 48
	il = *(*int64)(unsafe.Add(a, uint32(hT)))
	if uint64(il) < 18446743571198377984 {
		goto k
	}
	aI = base.I32_wrap_i64(il)
	bg = aI & -1048576
	ow = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ow != 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	ox = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dn)+8))))
	if ox == 0 {
		goto k
	}
	oy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg+int32(uint32(aI)>>6)&16380-192)))))
	if int32(uint32(oy)>>(uint(int32(uint32(aI)>>3))%32))&1 != 0 {
		goto k
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	if oz == 1 {
		goto dV
	}
dW:
	oE = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(aI&-4096)+4)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, oE, aI, oG)
	a = m.M
	b = m.StepsLeft
k:
	dL = *(*int64)(unsafe.Add(a, uint32(c+80)))
	*(*int64)(unsafe.Add(a, uint32(hT))) = dL
	if uint64(dL) < 18446743571198377984 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dL)&-1048576)))
	if s == 0 {
		goto i
	}
	hU = *(*int32)(unsafe.Add(a, uint32(s)+188))
	if hU != S {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if uint32(aH) < uint32(at) {
		goto dX
	}
	oI = *(*int32)(unsafe.Add(a, uint32(s)+196))
	hW = oI + at
	if uint32(hW) < uint32(aH) {
		goto E
	}
	do = 5
	dp = hW
dY:
	if uint32(aH) < uint32(at) {
		goto dZ
	}
	dq = at
d0:
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = dq
	if uint32(do) < uint32(dp) {
		goto d1
	}
	hX = do
d2:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = hX - dq
d3:
	dr = c + 68
	m.StepsLeft = b - 1
	oO = Fn1100(m, l0, dr, c+44, 8637760, 1)
	a = m.M
	b = m.StepsLeft
	if oO == 0 {
		goto d4
	}
	ds = 1
	oX = *(*int32)(unsafe.Add(a, uint32(dr)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(oX+16))))
	if oY&ds != 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	o4 = Fn1951(m, l0, dr, 8637704)
	a = m.M
	b = m.StepsLeft
	dy = o4
af:
	h6 = dy
d6:
	bh = h6
	goto v
cV:
	nE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nF
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto cZ
V:
	hG = 0
	m.StepsLeft = b - 1
	R = Fn3237(m, l0, 1, 1, r+20)
	a = m.M
	b = m.StepsLeft
	if R == hG {
		S = hG
		goto W
	}
	ih = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(R+16))) = ih | -541165879296
	if base.B2i32(ih&96 == 0) == 0 {
		goto d7
	}
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(3809))
	m.StepsLeft = b - 1
	Fn1206(m, R, 1, r+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(R+32))) = 0
d8:
	hH = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if hH != 0 {
		goto d9
	}
ea:
	S = R
	goto W
cW:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	nL = *(*int32)(unsafe.Add(a, uint32(nK+56)))
	hF = *(*int32)(unsafe.Add(a, uint32(nL+908)))
	if hF == 0 {
		m.StepsLeft = b - 1
		nM = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		dd = nM
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hF
	goto V
d7:
	ii = 0
	*(*int64)(unsafe.Add(a, uint32(R+32))) = ii
	ij = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if ij == ii {
		goto eb
	}
	ik = ij | -498216206336
ec:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ik
	m.StepsLeft = b - 1
	Fn1206(m, R, 1, r+24)
	a = m.M
	b = m.StepsLeft
	goto d8
eb:
	ik = -532575944704
	goto ec
d9:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(hH) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, R, 3, r+24)
	a = m.M
	b = m.StepsLeft
	goto ea
c0:
	nV = 8637704
	nW = m.G0
	j = nW - 96
	m.G0 = j
	de = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int64)(unsafe.Add(a, uint32(de+16)))
	if base.I32_wrap_i64(bq)&1 != 0 {
		goto F
	}
	if base.B2i32(bq&8 == 0) == 0 {
		goto ed
	}
	hI = 32
	pA = *(*int64)(unsafe.Add(a, uint32(de+hI)))
	hJ = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hJ
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = pA
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = nY
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = hJ
	dJ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 24
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j + 60
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = dJ
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = dJ
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = l0 + 56
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = j + 88
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = nZ
	pB = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = pB
	m.StepsLeft = b - 1
	n0 = Fn5157(m, l0, j+hI, 8637704, j+40, j+16, hK)
	a = m.M
	b = m.StepsLeft
	n1 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	n2 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	n6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n6
F:
	m.G0 = j + 96
	bh = 0
	goto v
ed:
	if bq&16 != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(de+16))) = bq&4294967278 | -541165879280
	m.StepsLeft = b - 1
	nX = Fn1950(m, l0, n, nV, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	goto F
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = dg + 3816
	hL = *(*int32)(unsafe.Add(a, uint32(dg)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hL
	*(*int32)(unsafe.Add(a, uint32(hL))) = as
	*(*int32)(unsafe.Add(a, uint32(dg)+3820)) = as
	goto c2
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	di = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = di + 3936
	hM = *(*int32)(unsafe.Add(a, uint32(di)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = hM
	*(*int32)(unsafe.Add(a, uint32(hM))) = dh
	*(*int32)(unsafe.Add(a, uint32(di)+3940)) = dh
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = dj + 3816
	hN = *(*int32)(unsafe.Add(a, uint32(dj)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hN
	*(*int32)(unsafe.Add(a, uint32(hN))) = as
	*(*int32)(unsafe.Add(a, uint32(dj)+3820)) = as
	goto c6
c7:
	oj = m.G0
	k = oj - 96
	m.G0 = k
	dl = 1
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	br = *(*int64)(unsafe.Add(a, uint32(dm+16)))
	if base.I32_wrap_i64(br)&dl != 0 {
		bf = dl
		goto G
	}
	if base.B2i32(br&8 == 0) == 0 {
		goto ee
	}
	hP = 32
	pC = *(*int64)(unsafe.Add(a, uint32(dm+hP)))
	hQ = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = hQ
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = pC
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ol
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hQ
	dK = -523986010112
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = k + 24
	om = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k + 60
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = dK
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = dK
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = l0 + 56
	hR = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = k + 88
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = om
	pD = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = pD
	m.StepsLeft = b - 1
	on = Fn5157(m, l0, k+hP, 8637704, k+40, k+16, hR)
	a = m.M
	b = m.StepsLeft
	oo = *(*int32)(unsafe.Add(a, uint32(k)+60))
	op = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(oo))) = op
	oq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	or = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(oq))) = or
	os = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ot = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(os))) = ot
	bf = on
G:
	m.G0 = k + 96
	hS = bf
	goto c8
ee:
	if br&16 != 0 {
		bf = dl
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(dm+16))) = br&4294967278 | -541165879280
	m.StepsLeft = b - 1
	ok = Fn1950(m, l0, n, df, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	bf = ok
	goto G
dV:
	oA = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+68))
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC+172)))
	if oB != oD {
		goto k
	}
	goto dW
ef:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto d3
E:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if oJ != 1 {
		goto i
	}
	oK = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if oK != 0 {
		goto i
	}
	if hU != 0 {
		goto eg
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = S
	oM = *(*int32)(unsafe.Add(a, uint32(s)+172))
	oN = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if uint32(oM) < uint32(oN) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, s, 21)
	a = m.M
	b = m.StepsLeft
	goto i
dX:
	hV = 5
	if uint32(hV) < uint32(at) {
		goto E
	}
	oH = *(*int32)(unsafe.Add(a, uint32(s)+196))
	do = hV
	dp = oH + at
	goto dY
dZ:
	dq = aH
	goto d0
d1:
	hX = dp
	goto d2
eg:
	m.StepsLeft = b - 1
	oL = Fn1126(m, s+160, s+188)
	a = m.M
	b = m.StepsLeft
	if oL == 0 {
		goto ef
	}
	goto eh
d4:
	oP = m.G0
	K = oP - 16
	m.G0 = K
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if oQ <= 1 {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(K))) = l0 + 52
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = oS
	hY = K + 8
	m.StepsLeft = b - 1
	oT = Fn5187(m, l0, hY)
	a = m.M
	b = m.StepsLeft
	if oT != 0 {
		goto ej
	}
	hZ = 0
ek:
	oV = *(*int32)(unsafe.Add(a, uint32(K)))
	oW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oW
	h0 = hZ
el:
	m.G0 = K + 16
	bh = h0
	goto v
ei:
	m.StepsLeft = b - 1
	oR = Fn1981(m, l0, n, 8637704)
	a = m.M
	b = m.StepsLeft
	h0 = 0
	goto el
ej:
	m.StepsLeft = b - 1
	oU = Fn1981(m, l0, n, hY)
	a = m.M
	b = m.StepsLeft
	hZ = oU
	goto ek
d5:
	h1 = 0
	oZ = m.G0
	h2 = 16
	dt = oZ - h2
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = h1
	h3 = 1
	m.StepsLeft = b - 1
	o0 = Fn6547(m, l0, h3, 682, h3, h1)
	a = m.M
	b = m.StepsLeft
	m.G0 = dt + h2
	if o0 != 0 {
		dy = ds
		goto af
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if o1 < 2 {
		dy = ds
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	du = l0 + 1104
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if du == o2 {
		goto em
	}
en:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dw = l0 + 1128
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if dw == o3 {
		goto eo
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	h6 = 1
	goto d6
em:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = dv + 3936
	h4 = *(*int32)(unsafe.Add(a, uint32(dv)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = h4
	*(*int32)(unsafe.Add(a, uint32(h4))) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+3940)) = du
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = dx + 3816
	h5 = *(*int32)(unsafe.Add(a, uint32(dx)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = h5
	*(*int32)(unsafe.Add(a, uint32(h5))) = dw
	*(*int32)(unsafe.Add(a, uint32(dx)+3820)) = dw
	goto ep
}
func Fn7063(m *base.Module, l0 int32) int32 {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, hv, d, c, ch, hw, q, ci, hx, hy, hz, cj, hA, h, ck, hB int32
	var cl, cm, cn, co, cp, cq, cr, cs, hC, ct, O, aN, cu, cv, Z, aa int32
	var cw, cx, cy, cz, aO, hD, ab, cA, cB, cC, aP, hE, ac, aQ, aR, hF int32
	var cD, cE, ad, cF, cG, cH, aS, hG, cI, cJ, cK, aT, aU, y, aV, ae int32
	var z, cL, cM, af, cN, aW, cO, ag, A, ah, cP, hH, hI, ai, hJ, hK int32
	var aX, aY, cQ, cR, cS, hL, cT, aZ, a0, hM, a1, u, a2, hN, cU, hO int32
	var hP, a3, cV, aj, cW, cX, cY, cZ, hQ, c0, hR, c1, ak, c2, hS, c3 int32
	var hT, c4, hU, c5, hV, c6, hW, a4, al, c7, c8, c9, da, hX, db, hY int32
	var dc, am, dd, hZ, de, h0, df, h1, dg, h2, dh, a5, an, di, dj, dk int32
	var dl, h3, dm, h4, dn, ao, do, h5, dp, h6, dq, h7, dr, h8, ds, dt int32
	var h9, du, ia, dv, ib, dw, ic, id, a6, ie, P, dx, a7, ig, a8, ih int32
	var e, B, a9, ii, dy, f, dz, ba, ij, g, dA, x, ik, dB, dC, il int32
	var dD, bb, im, dE, dF, ap, dG, in, dH, dI, bc, dJ, dK, C, io, dL int32
	var ip, dM, bd, dN, dO, dP, dQ, dR, dS, aq, dT, dU, D, iq, dV, ir int32
	var dW, be, is, bf, dX, dY, dZ, d0, E, it, d1, d2, iu, d3, bg, iv int32
	var bh, d4, d5, bi, d6, iw, d7, d8, bj, d9, F, ix, ea, iy, eb, bk int32
	var ec, ed, ee, ef, bl, eg, eh, iz, ei, ej, ek, i, bm, el, em, en int32
	var eo, ar, bn, ep, eq, bo, er, es, iA, et, eu, bp, bq, iB, ev, ew int32
	var iC, iD, br, iE, ex, Q, as, at, au, ey, bs, R, ez, eA, av, aw int32
	var G, iF, eB, eC, eD, bt, eE, eF, iG, eG, eH, eI, bu, bv, iH, eJ int32
	var eK, iI, bw, bx, by, iJ, bz, iK, S, T, iL, iM, eL, eM, eN, eO int32
	var eP, ax, eQ, eR, eS, eT, eU, bA, eV, bB, eW, bC, bD, eX, iN, eY int32
	var iO, iP, iQ, eZ, e0, iR, iS, e1, e2, iT, bE, e3, e4, iU, e5, e6 int32
	var e7, e8, e9, ay, fa, fb, fc, fd, fe, bF, ff, bG, fg, bH, bI, fh int32
	var iV, fi, H, I, J, bJ, iW, iX, iY, iZ, r, fj, i0, i1, i2, fk int32
	var i3, fl, j, i4, fm, fn, fo, fp, fq, fr, fs, ft, i5, i6, bK, az int32
	var fu, i7, fv, fw, aA, i8, fx, fy, fz, fA, bL, bM, bN, i9, bO, ja int32
	var bP, aB, jb, bQ, bR, jc, fB, fC, jd, je, fD, jf, jg, fE, jh, ji int32
	var jj, jk, bS, jl, jm, fF, jn, jo, fG, fH, jp, jq, fI, jr, js, fJ int32
	var jt, ju, jv, jw, bT, jx, jy, fK, jz, fL, jA, jB, jC, fM, jD, k int32
	var fN, jE, fO, fP, fQ, fR, fS, fT, fU, fV, jF, U, fW, jG, fX, jH int32
	var jI, fY, s, fZ, jJ, jK, jL, f0, jM, l, f1, jN, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, jO, ga, p, gb, aC, bU, aD, jP, gc, jQ, jR, gd int32
	var ge, jS, V, gf, bV, gg, aE, gh, bW, gi, bX, gj, gk, gl, jT, gm int32
	var gn, gp, gq, gr, bY, bZ, b0, gs, jU, gt, gu, gv, b1, b2, gw, jV int32
	var jW, gx, gy, jX, jY, aF, jZ, gz, gA, gB, K, aG, gC, b3, gD, b4 int32
	var gE, gF, b5, j0, gG, gH, b6, b7, gI, gJ, gK, b8, gL, j1, L, b9 int32
	var ca, cb, cc, gM, gN, cd, j2, j3, gO, j4, aH, j5, j6, j7, gP, gQ int32
	var gR, aI, gS, t, ce, gT, j8, j9, ka, gU, kb, n, gV, kc, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, kd, W, g4, ke, kf, kg, g5, kh, o, g6 int32
	var ki, g7, g8, g9, ha, hb, hc, hd, he, kj, hf, kk, aJ, kl int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, km, kn int64
	var X, ko, N, kp, kq, aK, hu, kr, ks, kt, cf, cg, ku, kv, aL, aM int64
	var kw, Y int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hw, hO, hR, hT, hV, hY, h0, h2, h4, h6, h8, ia, id, ig, iK, iP
	_, _, _, _, _, _, _, _, _, _ = iW, iX, i6, jb, jl, jn, jx, jz, jI, jZ
	w = 0
	hv = m.G0
	d = hv - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == w {
		goto g
	}
	ch = 0
	hw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(int32(1))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ch
	if q == ch {
		goto g
	}
	ci = 1
	hx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(ci)))
	if hx != ci {
		goto g
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if hy == 1 {
		goto al
	}
am:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cj != 0 {
		goto an
	}
ao:
	hA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hA != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
g:
	ct = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	hF = Fn1061(m, 0)
	a = m.M
	b = m.StepsLeft
	aZ = hF
w:
	a0 = aZ
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	if a0 == 0 {
		W = w
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hM != 0 {
		goto at
	}
au:
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	ic = 0
	id = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(dw)))
	a6 = d + 28
	ie = m.G0
	P = ie - 16
	m.G0 = P
	m.StepsLeft = b - 1
	dx = Fn1044(m, 25954640)
	a = m.M
	b = m.StepsLeft
	if dx == ic {
		goto av
	}
	jc = m.G1
	fB = 40
	*(*int32)(unsafe.Add(a, uint32(jc+fB))) = dx
	fC = 8530256
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd+fB)))
	m.StepsLeft = b - 1
	fD = Fn927(m, je)
	a = m.M
	b = m.StepsLeft
	jf = *(*int32)(unsafe.Add(a, _consts[21]))
	if jf < 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	jg = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fE = jg
ax:
	jh = *(*int32)(unsafe.Add(a, _consts[22]))
	ji = *(*int32)(unsafe.Add(a, _consts[23]))
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if jj == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	jk = Fn1018(m, fC)
	a = m.M
	b = m.StepsLeft
	bS = 25925896
	m.StepsLeft = b - 1
	jl = Fn985(m, fC, jk, 1, bS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bS)
	a = m.M
	b = m.StepsLeft
ay:
	m.StepsLeft = b - 1
	jm = Fn1018(m, fD)
	a = m.M
	b = m.StepsLeft
	fF = 25925896
	m.StepsLeft = b - 1
	jn = Fn985(m, fD, jm, 1, fF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[23])) = ji
	*(*int32)(unsafe.Add(a, _consts[22])) = jh
	if base.B2i32(fE == 0) == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(hz)
	m.StepsLeft = b - 1
	Fn3820(m, q)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	goto ao
ap:
	h = q + 16
	ck = w
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	switch hB - 1 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
h:
	cs = ck + 1
	hC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cs) < uint32(hC) {
		h = h + 312
		ck = cs
		goto aB
	}
	goto aq
x:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	goto h
aD:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if cn != 4 {
		goto aE
	}
aF:
	co = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if co != h+60 {
		goto aG
	}
aH:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cp != h+40 {
		goto aI
	}
aJ:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cq == 16 {
		goto h
	}
	cr = cq
	goto x
aC:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if cl != h+176 {
		goto aK
	}
aL:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cm != h+32 {
		cr = cm
		goto x
	}
	goto h
aK:
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	goto aL
aE:
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto aJ
y:
	aT = 0
	if cJ == aT {
		aZ = aT
		goto w
	}
	m.StepsLeft = b - 1
	aU = Fn1061(m, cK)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		aZ = aT
		goto w
	}
	y = aU
	aV = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = c + 16 + aV*312
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+12)))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	cL = y + 8
	cM = 7
	if uint32(z) <= uint32(cM) {
		goto aN
	}
	af = z
aO:
	cN = 1
	aW = af + cN
	*(*int32)(unsafe.Add(a, uint32(cL))) = aW
	cO = af << 2
	ag = ae
	A = cL + cO
	ah = af
	cP = aW & 131070
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(ah) {
		goto aQ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(A+4))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = hI
aR:
	if uint32(ah-1) <= uint32(z) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	aX = ai
aT:
	aY = A - 8
	cQ = 2
	cR = ah - cQ
	cS = cP - cQ
	if cS != 0 {
		ag = aX
		A = aY
		ah = cR
		cP = cS
		goto aP
	}
	if aW&cN == 0 {
		goto z
	}
	if uint32(cR) <= uint32(z) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = 0
z:
	cT = aV + 1
	if cT != O {
		y = y + cO + 16
		aV = cT
		goto aM
	}
	a0 = aU
	goto as
A:
	cF = 7
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+28+cD*312))))
	if uint32(cG) <= uint32(cF) {
		goto aV
	}
	cH = cG
aW:
	aS = cH<<2 + ad + 16
	hG = base.B2i32(uint32(ad) <= uint32(aS))
	if uint32(ad) <= uint32(aS) {
		goto aX
	}
	cI = 0
aY:
	cJ = hG & cE
	cK = cI
	goto y
aZ:
	if O&1 == 0 {
		cJ = aQ
		cK = ac
		goto y
	}
	cD = aR
	cE = aQ
	ad = ac
	goto A
ar:
	aN = 1
	if O == aN {
		cD = ct
		cE = aN
		ad = w
		goto A
	}
	cu = ct
	cv = aN
	Z = w
	aa = c + 340
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 0
	cx = 7
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aa-312))))
	if uint32(cy) <= uint32(cx) {
		goto a1
	}
	cz = cy
a2:
	aO = cz<<2 + Z + 16
	hD = base.B2i32(uint32(aO) < uint32(Z))
	if uint32(aO) < uint32(Z) {
		goto a3
	}
	ab = aO
a4:
	cA = 7
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if uint32(cB) <= uint32(cA) {
		goto a5
	}
	cC = cB
a6:
	aP = ab + cC<<2 + 16
	hE = base.B2i32(uint32(aP) < uint32(ab))
	if uint32(aP) < uint32(ab) {
		goto a7
	}
	ac = aP
a8:
	aQ = base.B2i32(hD|hE == 0) & cv
	aR = cu + 2
	if O&-2 != aR {
		cu = aR
		cv = aQ
		Z = ac
		aa = aa + 624
		goto a0
	}
	goto aZ
a1:
	cz = cx
	goto a2
a3:
	ab = cw
	goto a4
a5:
	cC = cA
	goto a6
a7:
	ac = cw
	goto a8
aV:
	cH = cF
	goto aW
aX:
	cI = aS
	goto aY
aN:
	af = cM
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 0
	ai = ag
	goto aR
aS:
	hJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(A))) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aX = hK
	goto aT
aU:
	hL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = hL
	goto z
a9:
	hf = 0
	kk = m.G0
	aJ = kk - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hf
	m.StepsLeft = b - 1
	kl = Fn10873(m, 8584077, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = kl
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g4 = 1
	ke = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(g4)))
	if ke == g4 {
		goto ba
	}
bb:
	m.G0 = d + 48
	m.StepsLeft = b
	return W
bc:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590324
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8587581
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8589016
	base.Wasm_trap_unreachable()
	for {
	}
at:
	a1 = 0
bg:
	v++
	if v&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = c + 16 + a1*312
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a2 == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a2)))
	cU = a2 - hN
	if c == cU {
		goto B
	}
	hO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cU))), base.Ui32(int32(1))))
B:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	switch hP {
	case 0:
		goto bc
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	default:
	}
a:
	dv = a1 + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dv) < uint32(ib) {
		a1 = dv
		goto bg
	}
	goto au
bj:
	hp = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if hp&510 != 200 {
		goto a
	}
	dt = base.I32_wrap_i64(int64(uint64(hp) >> 9))
	h9 = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = dt - h9
	if c == du {
		goto a
	}
	ia = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(du))), base.Ui32(int32(1))))
	goto a
bi:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if 10001 <= uint32(a5) {
		goto bd
	}
	if a5 == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+16))
	di = a5 << 4
	dj = 16
	dk = di - dj
	if dk&dj == 0 {
		goto bk
	}
	dn = an
bl:
	if dk == 0 {
		goto a
	}
	ao = dn
bm:
	v++
	if v&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int64)(unsafe.Add(a, uint32(ao)))
	if hn&510 != 200 {
		goto C
	}
	do = base.I32_wrap_i64(int64(uint64(hn) >> 9))
	h5 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = do - h5
	if c == dp {
		goto C
	}
	h6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dp))), base.Ui32(int32(1))))
C:
	ho = *(*int64)(unsafe.Add(a, uint32(ao+16)))
	if ho&510 != 200 {
		goto D
	}
	dq = base.I32_wrap_i64(int64(uint64(ho) >> 9))
	h7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = dq - h7
	if c == dr {
		goto D
	}
	h8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dr))), base.Ui32(int32(1))))
D:
	ds = ao + 32
	if ds != an+di {
		ao = ds
		goto bm
	}
	goto a
bh:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if 1001 <= uint32(a3) {
		goto bf
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)+164))
	if 1001 <= uint32(cV) {
		goto be
	}
	if a3 != 0 {
		goto bn
	}
	a4 = cV
bo:
	if a4 == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+160))
	c7 = a4 << 3
	c8 = 8
	c9 = c7 - c8
	if c9&c8 == 0 {
		goto bp
	}
	dc = al
bq:
	if c9 == 0 {
		goto a
	}
	am = dc
br:
	v++
	if v&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int64)(unsafe.Add(a, uint32(am)))
	if hk&510 != 200 {
		goto E
	}
	dd = base.I32_wrap_i64(int64(uint64(hk) >> 9))
	hZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = dd - hZ
	if c == de {
		goto E
	}
	h0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(de))), base.Ui32(int32(1))))
E:
	hl = *(*int64)(unsafe.Add(a, uint32(am+8)))
	if hl&510 != 200 {
		goto F
	}
	df = base.I32_wrap_i64(int64(uint64(hl) >> 9))
	h1 = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = df - h1
	if c == dg {
		goto F
	}
	h2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dg))), base.Ui32(int32(1))))
F:
	dh = am + 16
	if dh != c7+al {
		am = dh
		goto br
	}
	goto a
bn:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cW = a3 << 3
	cX = 8
	cY = cW - cX
	if cY&cX == 0 {
		goto bs
	}
	c1 = aj
bt:
	if cY != 0 {
		goto bu
	}
bv:
	hW = *(*int32)(unsafe.Add(a, uint32(u)+164))
	a4 = hW
	goto bo
bs:
	hg = *(*int64)(unsafe.Add(a, uint32(aj)))
	if hg&510 != 200 {
		goto G
	}
	cZ = base.I32_wrap_i64(int64(uint64(hg) >> 9))
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = cZ - hQ
	if c == c0 {
		goto G
	}
	hR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c0))), base.Ui32(int32(1))))
G:
	c1 = aj + 8
	goto bt
bu:
	ak = c1
bw:
	v++
	if v&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int64)(unsafe.Add(a, uint32(ak)))
	if hh&510 != 200 {
		goto H
	}
	c2 = base.I32_wrap_i64(int64(uint64(hh) >> 9))
	hS = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2 - hS
	if c == c3 {
		goto H
	}
	hT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c3))), base.Ui32(int32(1))))
H:
	hi = *(*int64)(unsafe.Add(a, uint32(ak+8)))
	if hi&510 != 200 {
		goto I
	}
	c4 = base.I32_wrap_i64(int64(uint64(hi) >> 9))
	hU = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = c4 - hU
	if c == c5 {
		goto I
	}
	hV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c5))), base.Ui32(int32(1))))
I:
	c6 = ak + 16
	if c6 != aj+cW {
		ak = c6
		goto bw
	}
	goto bv
bp:
	hj = *(*int64)(unsafe.Add(a, uint32(al)))
	if hj&510 != 200 {
		goto J
	}
	da = base.I32_wrap_i64(int64(uint64(hj) >> 9))
	hX = *(*int32)(unsafe.Add(a, uint32(da)))
	db = da - hX
	if c == db {
		goto J
	}
	hY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(db))), base.Ui32(int32(1))))
J:
	dc = al + 8
	goto bq
bk:
	hm = *(*int64)(unsafe.Add(a, uint32(an)))
	if hm&510 != 200 {
		goto K
	}
	dl = base.I32_wrap_i64(int64(uint64(hm) >> 9))
	h3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = dl - h3
	if c == dm {
		goto K
	}
	h4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dm))), base.Ui32(int32(1))))
K:
	dn = an + 16
	goto bl
bx:
	fL = 1
	jA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(fL)))
	if jA == fL {
		goto by
	}
bz:
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if U == 0 {
		W = w
		goto c
	}
	if U == c {
		goto bA
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if fW == 0 {
		goto a9
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fX = 1
	jH = 0
	jI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(fX)))
	fY = jG + fW<<2 - 4
	s = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = U
	if s == jH {
		goto L
	}
	fZ = 1
	jJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(fZ)))
	if jJ != fZ {
		goto L
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jK == 1 {
		goto bB
	}
bC:
	f0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if f0 != 0 {
		goto bD
	}
bE:
	jM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if jM != 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
L:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ga == 0 {
		aI = fX
		goto i
	}
	p = l0 + 32
	gb = ga
	aC = w
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = bU - gb + aC
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
	if uint32(aD) < uint32(bU) {
		goto bI
	}
	j4 = m.G0
	aH = j4 - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	m.StepsLeft = b - 1
	j5 = Fn10873(m, 8584077, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = j5
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	jo = m.G1
	fG = 40
	*(*int32)(unsafe.Add(a, uint32(jo+fG))) = bR
	fH = 8530192
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+fG)))
	m.StepsLeft = b - 1
	fI = Fn927(m, jq)
	a = m.M
	b = m.StepsLeft
	jr = *(*int32)(unsafe.Add(a, _consts[21]))
	if jr < 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	js = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fJ = js
bL:
	jt = *(*int32)(unsafe.Add(a, _consts[22]))
	ju = *(*int32)(unsafe.Add(a, _consts[23]))
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if jv == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	jw = Fn1018(m, fH)
	a = m.M
	b = m.StepsLeft
	bT = 25925896
	m.StepsLeft = b - 1
	jx = Fn985(m, fH, jw, 1, bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bT)
	a = m.M
	b = m.StepsLeft
bM:
	m.StepsLeft = b - 1
	jy = Fn1018(m, fI)
	a = m.M
	b = m.StepsLeft
	fK = 25925896
	m.StepsLeft = b - 1
	jz = Fn985(m, fI, jy, 1, fK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[23])) = ju
	*(*int32)(unsafe.Add(a, _consts[22])) = jt
	if base.B2i32(fJ == 0) == 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a7
	if a7 != 0 {
		goto bP
	}
bQ:
	a8 = 0
	ih = m.G0
	e = ih - 16
	m.G0 = e
	B = P + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if ii != 0 {
		goto bR
	}
	i = -2
bS:
	bm = 0
	el = *(*int32)(unsafe.Add(a, _consts[26]))
	if el == bm {
		goto bT
	}
	em = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	en = int32(uint32(i) >> (uint(em) % 32))
	eo = 2
	ar = el + en<<(uint(eo)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	bn = 32 - em
	ep = ar + int32(1)<<(uint(bn)%32)<<(uint(eo)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if eq == 0 {
		goto bU
	}
	if eq&-2 != i {
		br = bn
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	er = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ep)))
	iA = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if er != iA {
		br = bn
		goto M
	}
	if er == 0 {
		goto N
	}
	et = 16
	eu = 0
	bp = es + et
	bq = bo + et
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	iB = Fn7377(m, bq, bp)
	a = m.M
	b = m.StepsLeft
	if iB != 0 {
		goto bW
	}
	iD = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	br = 32 - iD
M:
	iE = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iE)
	ex = -1
	kn = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = ar
	as = a8
	at = en
	au = w
	X = kn
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		bs = e
		N = X
		R = 1
		goto O
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ey == 1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ey | 1
	bs = e + 8
	N = X
	R = 0
O:
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	eA = 1
	av = au + eA
	aw = (av + at) & int32(int64(ex<<(uint(br)%32))^int64(ex))
	G = ez + aw<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ez != 0 {
		goto bY
	}
	eB = 0
bZ:
	eC = G + eB<<2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(G)))
	if eD == 0 {
		bw = bs
		goto P
	}
	if eD&-2 != i {
		Q = G
		as = R
		at = aw
		au = av
		X = N
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	eE = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(eC)))
	iG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if eE != iG {
		Q = G
		as = R
		at = aw
		au = av
		X = N
		goto j
	}
	eG = e + 8
	if eE == 0 {
		bw = eG
		goto P
	}
	eH = 16
	eI = 0
	bu = eF + eH
	bv = bt + eH
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	iH = Fn7377(m, bv, bu)
	a = m.M
	b = m.StepsLeft
	if iH == 0 {
		Q = G
		as = R
		at = aw
		au = av
		X = N
		goto j
	}
	eJ = 312
	eK = eI + 1
	iI = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if uint32(eK) < uint32(iI) {
		eI = eK
		bu = bu + eJ
		bv = bv + eJ
		goto b0
	}
	bw = eG
P:
	*(*int64)(unsafe.Add(a, uint32(e))) = N
	kp = *(*int64)(unsafe.Add(a, uint32(bw)))
	aK = kp
Q:
	bx = base.I32_wrap_i64(int64(uint64(aK) >> 32))
	by = base.I32_wrap_i64(aK)
	if by == 0 {
		S = bm
		T = bx
		goto k
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(iJ) < 2 {
		goto b1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bz
	if bz == 0 {
		goto l
	}
	iK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bz))), base.Ui32(int32(1))))
l:
	m.G0 = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if r == 0 {
		goto R
	}
	fj = 1
	i0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(fj)))
	if i0 != fj {
		goto R
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if i1 == 1 {
		goto b2
	}
b3:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if fk != 0 {
		goto b4
	}
b5:
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if i3 != 0 {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
R:
	i6 = 25954640
	bK = 0
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	fu = az & 128
	i7 = *(*int32)(unsafe.Add(a, _consts[29]))
	fv = az & 15
	if fv == bK {
		bM = bK
		bN = bK
		goto m
	}
	fw = m.G1
	aA = fw + 52
	i8 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	fx = *(*int32)(unsafe.Add(a, _consts[30]))
	if i8 != fx&1073741823 {
		bQ = 63
		goto n
	}
	if az&3 != 1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, _consts[31]))
	if fy == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = fy - 1
	bR = 0
b8:
	if bR != 0 {
		goto bJ
	}
	m.G0 = P + 16
	goto bx
bP:
	ig = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a7))), base.Ui32(int32(1))))
	goto bQ
bR:
	dy = a8
	f = a9 + 16
	dz = a8
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 0
	ij = *(*int32)(unsafe.Add(a, uint32(f)))
	g = f - ij
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x == ba {
		bb = x
		goto T
	}
	ik = *(*int32)(unsafe.Add(a, uint32(x)))
	if g != x-ik {
		bb = x
		goto T
	}
	dB = g + 16
	if uint32(x) < uint32(dB) {
		goto d
	}
	dC = base.I32_div_s(x-dB, int32(312))
	il = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(il) <= uint32(dC) {
		goto e
	}
	dD = 1
	bb = dC<<(uint(dD)%32) | dD
T:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	dE = 5
	dF = -1640531527
	ap = (im ^ base.I32_rotl((bb^dA<<(uint(dE)%32))*dF, dE)) * dF
	switch dA - 1 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	default:
		d5 = ap
	}
cd:
	bl = d5
U:
	eg = bl ^ base.I32_rotl(dy, int32(5))
	eh = dz + 1
	iz = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if uint32(eh) < uint32(iz) {
		dy = eg * -1640531527
		f = f + 312
		dz = eh
		goto b9
	}
	ei = -2
	ej = eg * -480352335
	if uint32(ej) <= 1 {
		goto ce
	}
	ek = ej & ei
cf:
	i = ek
	goto bS
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
V:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+164))
	if d6 != 0 {
		goto cg
	}
	ef = bi
ch:
	bl = (ef ^ base.I32_rotl(ap, int32(5))) * -1640531527
	goto U
cc:
	hs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	E = base.I32_wrap_i64(int64(uint64(hs) >> 9))
	if E == 0 {
		goto ci
	}
	it = *(*int32)(unsafe.Add(a, uint32(E)))
	if g != E-it {
		bg = E
		goto W
	}
	d1 = g + 16
	if uint32(E) < uint32(d1) {
		goto d
	}
	d2 = base.I32_div_s(E-d1, int32(312))
	iu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(iu) <= uint32(d2) {
		goto e
	}
	d3 = 1
	bg = d2<<(uint(d3)%32) | d3
W:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	bh = -1640531527
	d4 = 5
	d5 = ((iv^base.I32_rotl(base.I32_wrap_i64(base.I64_extend_i32_u(bg<<9)|hs&511)*bh, d4))*bh ^ base.I32_rotl(ap, d4)) * bh
	goto cd
cb:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dQ == 0 {
		goto cj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dS = g + 16
	aq = dR
	dT = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 0
	hr = *(*int64)(unsafe.Add(a, uint32(aq)))
	D = base.I32_wrap_i64(int64(uint64(hr) >> 9))
	if D == dU {
		be = dU
		goto X
	}
	iq = *(*int32)(unsafe.Add(a, uint32(D)))
	if D-iq != g {
		be = D
		goto X
	}
	if uint32(D) < uint32(dS) {
		goto d
	}
	dV = base.I32_div_s(D-dS, int32(312))
	ir = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ir) <= uint32(dV) {
		goto e
	}
	dW = 1
	be = dV<<(uint(dW)%32) | dW
X:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	bf = -1640531527
	dX = 5
	dY = ((is^base.I32_rotl(base.I32_wrap_i64(base.I64_extend_i32_u(be<<9)|hr&511)*bf, dX))*bf ^ base.I32_rotl(dT, dX)) * bf
	dZ = aq + 16
	if dZ != dR+dQ<<4 {
		aq = dZ
		dT = dY
		goto ck
	}
	d0 = dY
cl:
	bl = (d0 ^ base.I32_rotl(ap, int32(5))) * -1640531527
	goto U
ca:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dG == 0 {
		bi = ba
		goto V
	}
	in = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dH = g + 16
	dI = dG << 3
	bc = in
	dJ = ba
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 0
	hq = *(*int64)(unsafe.Add(a, uint32(bc)))
	C = base.I32_wrap_i64(int64(uint64(hq) >> 9))
	if C == dK {
		bd = dK
		goto Y
	}
	io = *(*int32)(unsafe.Add(a, uint32(C)))
	if C-io != g {
		bd = C
		goto Y
	}
	if uint32(C) < uint32(dH) {
		goto d
	}
	dL = base.I32_div_s(C-dH, int32(312))
	ip = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ip) <= uint32(dL) {
		goto e
	}
	dM = 1
	bd = dL<<(uint(dM)%32) | dM
Y:
	dN = (base.I32_wrap_i64(base.I64_extend_i32_u(bd<<9)|hq&511) ^ base.I32_rotl(dJ, int32(5))) * -1640531527
	dO = 8
	dP = dI - dO
	if dP != 0 {
		dI = dP
		bc = bc + dO
		dJ = dN
		goto cm
	}
	bi = dN
	goto V
cj:
	d0 = 0
	goto cl
ci:
	bg = 0
	goto W
cg:
	iw = *(*int32)(unsafe.Add(a, uint32(f)+160))
	d7 = g + 16
	d8 = d6 << 3
	bj = iw
	d9 = bi
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = *(*int64)(unsafe.Add(a, uint32(bj)))
	F = base.I32_wrap_i64(int64(uint64(ht) >> 9))
	if F == 0 {
		goto co
	}
	ix = *(*int32)(unsafe.Add(a, uint32(F)))
	if g != F-ix {
		bk = F
		goto Z
	}
	if uint32(F) < uint32(d7) {
		goto d
	}
	ea = base.I32_div_s(F-d7, int32(312))
	iy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(iy) <= uint32(ea) {
		goto e
	}
	eb = 1
	bk = ea<<(uint(eb)%32) | eb
Z:
	ec = (base.I32_wrap_i64(base.I64_extend_i32_u(bk<<9)|ht&511) ^ base.I32_rotl(d9, int32(5))) * -1640531527
	ed = 8
	ee = d8 - ed
	if ee != 0 {
		d8 = ee
		bj = bj + ed
		d9 = ec
		goto cn
	}
	ef = ec
	goto ch
co:
	bk = 0
	goto Z
ce:
	ek = ei
	goto cf
k:
	if uint32(i) < 2 {
		goto o
	}
	if S == 0 {
		goto cp
	}
	iO = *(*int32)(unsafe.Add(a, uint32(T)))
	if iO == 1 {
		goto cq
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[32]))
	iR = *(*int32)(unsafe.Add(a, _consts[33]))
	iS = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	e1 = 32 - iS
	e2 = int32(1) << (uint(e1) % 32)
	iT = *(*int32)(unsafe.Add(a, _consts[26]))
	if iT != 0 {
		goto cr
	}
	bE = 0
cs:
	if uint32(e0+iR) < uint32(int32(uint32(bE*3)>>2)) {
		H = S
		I = T
		J = i
		goto f
	}
	e3 = 2
	if uint32(e0) < uint32(int32(uint32(bE)>>(uint(e3)%32))) {
		goto ct
	}
	e4 = e2
cu:
	m.StepsLeft = b - 1
	iU = Fn7378(m, e4)
	a = m.M
	b = m.StepsLeft
	if iU == 2 {
		goto o
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	e6 = 32 - e5
	e7 = *(*int32)(unsafe.Add(a, _consts[26]))
	e8 = int32(uint32(i) >> (uint(e5) % 32))
	e9 = 2
	ay = e7 + e8<<(uint(e9)%32)
	fa = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(fa) < uint32(e9) {
		goto cv
	}
	fc = -1
	fd = e8
	fe = ay
	bF = 1
	ff = fa
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff | bG
	fg = *(*int32)(unsafe.Add(a, _consts[26]))
	bH = int32(int64(fc<<(uint(e6)%32))^int64(fc)) & (fd + bF)
	bI = fg + bH<<2
	fh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(bG) < uint32(fh) {
		fd = bH
		fe = bI
		bF = bF + bG
		ff = fh
		goto cw
	}
	iV = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	fi = 2
	H = fg + int32(1)<<(uint(32-iV)%32)<<(uint(fi)%32) + bH<<(uint(fi)%32)
	I = bI
	J = i
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto cx
	}
cy:
	iX = 25954676
	iY = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = iY + 1
	iZ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = iZ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto l
bT:
	S = bm
	T = 0
	goto k
bU:
	km = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aK = km
	goto Q
N:
	kq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aK = kq
	goto Q
bW:
	ev = 312
	ew = eu + 1
	iC = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(ew) < uint32(iC) {
		eu = ew
		bp = bp + ev
		bq = bq + ev
		goto bV
	}
	goto N
bX:
	ko = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bs = e
	N = ko
	R = 1
	goto O
bY:
	eB = eA << (uint(32-iF) % 32)
	goto bZ
b1:
	S = by
	T = bx
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	goto l
cp:
	iL = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	m.StepsLeft = b - 1
	iM = Fn7378(m, int32(1)<<(uint(32-iL)%32))
	a = m.M
	b = m.StepsLeft
	if iM == 2 {
		goto o
	}
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	eM = 32 - eL
	eN = *(*int32)(unsafe.Add(a, _consts[26]))
	eO = int32(uint32(i) >> (uint(eL) % 32))
	eP = 2
	ax = eN + eO<<(uint(eP)%32)
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(eQ) < uint32(eP) {
		goto cz
	}
	eS = -1
	eT = eO
	eU = ax
	bA = 1
	eV = eQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV | bB
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	bC = int32(int64(eS<<(uint(eM)%32))^int64(eS)) & (eT + bA)
	bD = eW + bC<<2
	eX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(bB) < uint32(eX) {
		eT = bC
		eU = bD
		bA = bA + bB
		eV = eX
		goto cA
	}
	iN = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	eY = 2
	H = eW + int32(1)<<(uint(32-iN)%32)<<(uint(eY)%32) + bC<<(uint(eY)%32)
	I = bD
	J = i
	goto f
cz:
	if eN != 0 {
		goto cB
	}
	eR = 0
cC:
	H = ax + eR<<2
	I = ax
	J = i
	goto f
cB:
	eR = int32(1) << (uint(eM) % 32)
	goto cC
cq:
	iP = 25954680
	iQ = *(*int32)(unsafe.Add(a, _consts[32]))
	eZ = 1
	*(*int32)(unsafe.Add(a, _consts[32])) = iQ - eZ
	H = S
	I = T
	J = i | eZ
	goto f
cr:
	bE = e2
	goto cs
ct:
	e4 = e3 << (uint(e1) % 32)
	goto cu
cv:
	if e7 != 0 {
		goto cD
	}
	fb = 0
cE:
	H = ay + fb<<2
	I = ay
	J = i
	goto f
cD:
	fb = int32(1) << (uint(e6) % 32)
	goto cE
cx:
	iW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bJ))), base.Ui32(int32(1))))
	goto cy
b2:
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(i2)
	m.StepsLeft = b - 1
	Fn3820(m, r)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, fk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	goto b5
b6:
	fl = 0
	j = r + 16
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	switch i4 - 1 {
	case 0:
		goto cG
	case 1:
		goto cH
	default:
	}
p:
	ft = fl + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ft) < uint32(i5) {
		fl = ft
		j = j + 312
		goto cF
	}
	goto b7
aa:
	m.StepsLeft = b - 1
	Fn1062(m, fs)
	a = m.M
	b = m.StepsLeft
	goto p
cH:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if fo != 4 {
		goto cI
	}
cJ:
	fp = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if fp != j+60 {
		goto cK
	}
cL:
	fq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if fq != j+40 {
		goto cM
	}
cN:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fr == 16 {
		goto p
	}
	fs = fr
	goto aa
cG:
	fm = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if fm != j+176 {
		goto cO
	}
cP:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fn != j+32 {
		fs = fn
		goto aa
	}
	goto p
cO:
	m.StepsLeft = b - 1
	Fn1062(m, fm)
	a = m.M
	b = m.StepsLeft
	goto cP
cI:
	m.StepsLeft = b - 1
	Fn1062(m, fo)
	a = m.M
	b = m.StepsLeft
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1062(m, fq)
	a = m.M
	b = m.StepsLeft
	goto cN
n:
	bR = bQ
	goto b8
m:
	i9 = 25954644
cQ:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, _consts[30]))
	ja = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[30])), base.Ui32(bO), base.Ui32(bM)))
	if bO != ja {
		goto cQ
	}
	bP = 0
	if base.B2i32(fv == bP)|base.B2i32(fu == bP) == bP {
		goto cR
	}
cS:
	aB = 0
	if base.B2i32(i7 == aB)&base.B2i32(aB <= bO) != 0 {
		bQ = aB
		goto n
	}
	jb = base.AtomicNotify(m, i9, int32(0), int32(1))
	bQ = aB
	goto n
S:
	if fu != 0 {
		goto cT
	}
cU:
	fz = fx << 1 & (az << 29) >> 31 & 2147483647
	fA = *(*int32)(unsafe.Add(a, _consts[34]))
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bL
	if bL == fw+124 {
		bM = fz
		bN = aA
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bL-4))) = fA
	bM = fz
	bN = aA
	goto m
cT:
	*(*int32)(unsafe.Add(a, uint32(aA)+80)) = 25954656
	goto cU
cR:
	*(*int32)(unsafe.Add(a, uint32(bN)+80)) = 0
	goto cS
aw:
	fE = 0
	goto ax
az:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aA
bK:
	fJ = 0
	goto bL
bN:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bO
by:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if jB == 1 {
		goto cV
	}
cW:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fM != 0 {
		goto cX
	}
cY:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jD != 0 {
		goto cZ
	}
c0:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto bz
cV:
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(jC)
	m.StepsLeft = b - 1
	Fn3820(m, c)
	a = m.M
	b = m.StepsLeft
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn1062(m, fM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto cY
cZ:
	k = c + 16
	fN = 0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	switch jE - 1 {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
q:
	fV = fN + 1
	jF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(fV) < uint32(jF) {
		k = k + 312
		fN = fV
		goto c1
	}
	goto c0
ab:
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
	goto q
c3:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if fQ != 4 {
		goto c4
	}
c5:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if fR != k+60 {
		goto c6
	}
c7:
	fS = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if fS != k+40 {
		goto c8
	}
c9:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if fT == 16 {
		goto q
	}
	fU = fT
	goto ab
c2:
	fO = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if fO != k+176 {
		goto da
	}
db:
	fP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if fP != k+32 {
		fU = fP
		goto ab
	}
	goto q
da:
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
	goto db
c4:
	m.StepsLeft = b - 1
	Fn1062(m, fQ)
	a = m.M
	b = m.StepsLeft
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn1062(m, fR)
	a = m.M
	b = m.StepsLeft
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
	goto c9
ac:
	gT = 1
	j8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(gT)))
	if j8 != gT {
		W = ce
		goto c
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if j9 == 1 {
		goto dc
	}
dd:
	gU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if gU != 0 {
		goto de
	}
df:
	kb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kb != 0 {
		goto dg
	}
dh:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	W = ce
	goto c
bA:
	t = U
	ce = 1
	goto ac
bB:
	jL = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(jL)
	m.StepsLeft = b - 1
	Fn3820(m, s)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	goto bE
bF:
	l = s + 16
	f1 = 0
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	switch jN - 1 {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
	}
r:
	f9 = f1 + 1
	jO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(f9) < uint32(jO) {
		l = l + 312
		f1 = f9
		goto di
	}
	goto bG
ad:
	m.StepsLeft = b - 1
	Fn1062(m, f8)
	a = m.M
	b = m.StepsLeft
	goto r
dk:
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if f4 != 4 {
		goto dl
	}
dm:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if f5 != l+60 {
		goto dn
	}
do:
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if f6 != l+40 {
		goto dp
	}
dq:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f7 == 16 {
		goto r
	}
	f8 = f7
	goto ad
dj:
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if f2 != l+176 {
		goto dr
	}
ds:
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f3 != l+32 {
		f8 = f3
		goto ad
	}
	goto r
dr:
	m.StepsLeft = b - 1
	Fn1062(m, f2)
	a = m.M
	b = m.StepsLeft
	goto ds
dl:
	m.StepsLeft = b - 1
	Fn1062(m, f4)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn1062(m, f5)
	a = m.M
	b = m.StepsLeft
	goto do
dp:
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
	goto dq
i:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if gS == 0 {
		W = aI
		goto c
	}
	t = gS
	ce = aI
	goto ac
dt:
	aI = 0
	goto i
ae:
	gP = 1
	gQ = aC + gP
	gR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(gQ) < uint32(gR) {
		gb = gR
		aC = gQ
		goto bH
	}
	aI = gP
	goto i
s:
	m.StepsLeft = b - 1
	j7 = Fn7078(m, p, d, d+12, d+20)
	a = m.M
	b = m.StepsLeft
	if j7 == 0 {
		goto dt
	}
	goto ae
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	if base.I32_wrap_i64(Y) == 0 {
		goto s
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>32)))))
	if 1 < uint32(j6) {
		goto ae
	}
	goto s
bI:
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gc = jP + aD<<2
	jQ = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gd = 16
	ge = jR + aC*312 + gd
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge
	jS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if jS == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gf = -2
	bV = *(*int32)(unsafe.Add(a, uint32(d+gd)))
	gg = bV * -480352335
	if uint32(gg) <= 1 {
		goto du
	}
	aE = gg & gf
dv:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bW = int32(uint32(aE) >> (uint(gh) % 32))
	gi = V + bW<<2
	bX = *(*int32)(unsafe.Add(a, uint32(gi)))
	if bX == 0 {
		goto b
	}
	gj = 32 - gh
	if V != 0 {
		goto dw
	}
	gk = 0
dx:
	gl = V + gk<<2
	if aE == bX&-2 {
		goto dy
	}
dz:
	gm = -1
	gn = int32(int64(gm<<(uint(gj)%32)) ^ int64(gm))
	gp = gn & (bW + 1)
	gq = V + gp<<2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if gr == 0 {
		goto b
	}
	bY = 2
	bZ = gr
	b0 = gp
	gs = gq
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == bZ&-2 {
		goto dB
	}
dC:
	gt = (bY + b0) & gn
	gu = V + gt<<2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv != 0 {
		bY = bY + 1
		bZ = gv
		b0 = gt
		gs = gu
		goto dA
	}
b:
	gz = -2
	gA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gB = gA * -480352335
	if uint32(gB) <= 1 {
		goto dD
	}
	K = gB & gz
dE:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aG == 0 {
		goto dF
	}
	hu = *(*int64)(unsafe.Add(a, uint32(p)))
	gC = base.I32_wrap_i64(hu) & 255
	b3 = int32(uint32(K) >> (uint(gC) % 32))
	gD = 2
	b4 = aG + b3<<(uint(gD)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b4
	gE = 32 - gC
	gF = aG + int32(1)<<(uint(gE)%32)<<(uint(gD)%32) + b3<<3
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gF
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 0 {
		goto dG
	}
	if b5&-2 != K {
		goto af
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if j0 != gA {
		goto af
	}
	ks = *(*int64)(unsafe.Add(a, uint32(d)+40))
	Y = ks
	goto t
du:
	aE = gf
	goto dv
dw:
	gk = int32(1) << (uint(gj) % 32)
	goto dx
ag:
	if uint32(b1) < 2 {
		goto b
	}
	if b1&1 != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
dI:
	jW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gx = 1
	gy = jW - gx
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gy
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	jY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jY != 0 {
		goto dJ
	}
	aF = 0
dK:
	if base.B2i32(uint32(aF) < 5)|base.B2i32(uint32(int32(uint32(aF)>>2)) < uint32(gy)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	jZ = Fn2608(m, p, int32(uint32(aF)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
dy:
	jT = *(*int32)(unsafe.Add(a, uint32(gl+bW<<3)))
	if jT == bV {
		b1 = bX
		b2 = gi
		goto ag
	}
	goto dz
dB:
	jU = *(*int32)(unsafe.Add(a, uint32(gl+b0<<3)))
	if jU == bV {
		b1 = bZ
		b2 = gs
		goto ag
	}
	goto dC
dH:
	gw = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gw
	jV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = jV + gw
	goto dI
dJ:
	aF = gx << (uint(32-jX) % 32)
	goto dK
dD:
	K = gz
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto s
dG:
	kr = *(*int64)(unsafe.Add(a, uint32(d)+40))
	Y = kr
	goto t
af:
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(gG)
	gH = -1
	kt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	b6 = aG
	b7 = 1
	gI = b3
	gJ = b4
	gK = gG
	b8 = b5
	cf = hu
	cg = kt
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = d + 32
	if gK != 0 {
		L = b6
		b9 = gL
		aL = cf
		aM = cg
		ca = 1
		goto ah
	}
	if b8 == 1 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = b8 | 1
	kv = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = j1
	b9 = d + 40
	aL = kv
	aM = cg
	ca = 0
ah:
	cb = (b7 + gI) & int32(int64(gH<<(uint(gE)%32))^int64(gH))
	cc = L + cb<<2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cc
	if L != 0 {
		goto dN
	}
	gM = 0
dO:
	gN = L + gM<<2 + cb<<3
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gN
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd != 0 {
		goto dP
	}
	gO = b9
dQ:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aM
	kw = *(*int64)(unsafe.Add(a, uint32(gO)))
	Y = kw
	goto t
dM:
	ku = *(*int64)(unsafe.Add(a, uint32(d)+40))
	L = b6
	b9 = gL
	aL = cf
	aM = ku
	ca = 1
	goto ah
dN:
	gM = int32(1) << (uint(32-base.I32_wrap_i64(aL)&255) % 32)
	goto dO
ai:
	b6 = L
	b7 = b7 + 1
	gI = cb
	gJ = cc
	gK = ca
	b8 = cd
	cf = aL
	cg = aM
	goto dL
dP:
	if cd&-2 != K {
		goto ai
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(gN)))
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j2 != j3 {
		goto ai
	}
	gO = d + 40
	goto dQ
dc:
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(ka)
	m.StepsLeft = b - 1
	Fn3820(m, t)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	m.StepsLeft = b - 1
	Fn1062(m, gU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	goto df
dg:
	n = t + 16
	gV = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	switch kc - 1 {
	case 0:
		goto dS
	case 1:
		goto dT
	default:
	}
u:
	g3 = gV + 1
	kd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(g3) < uint32(kd) {
		n = n + 312
		gV = g3
		goto dR
	}
	goto dh
aj:
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
	goto u
dT:
	gY = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if gY != 4 {
		goto dU
	}
dV:
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if gZ != n+60 {
		goto dW
	}
dX:
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if g0 != n+40 {
		goto dY
	}
dZ:
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if g1 == 16 {
		goto u
	}
	g2 = g1
	goto aj
dS:
	gW = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if gW != n+176 {
		goto d0
	}
d1:
	gX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if gX != n+32 {
		g2 = gX
		goto aj
	}
	goto u
d0:
	m.StepsLeft = b - 1
	Fn1062(m, gW)
	a = m.M
	b = m.StepsLeft
	goto d1
dU:
	m.StepsLeft = b - 1
	Fn1062(m, gY)
	a = m.M
	b = m.StepsLeft
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn1062(m, gZ)
	a = m.M
	b = m.StepsLeft
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1062(m, g0)
	a = m.M
	b = m.StepsLeft
	goto dZ
ba:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if kf == 1 {
		goto d2
	}
d3:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g5 != 0 {
		goto d4
	}
d5:
	kh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kh != 0 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto bb
d2:
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(kg)
	m.StepsLeft = b - 1
	Fn3820(m, c)
	a = m.M
	b = m.StepsLeft
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn1062(m, g5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d5
d6:
	o = c + 16
	g6 = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	switch ki - 1 {
	case 0:
		goto d9
	case 1:
		goto ea
	default:
	}
v:
	he = g6 + 1
	kj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(he) < uint32(kj) {
		o = o + 312
		g6 = he
		goto d8
	}
	goto d7
ak:
	m.StepsLeft = b - 1
	Fn1062(m, hd)
	a = m.M
	b = m.StepsLeft
	goto v
ea:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if g9 != 4 {
		goto eb
	}
ec:
	ha = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if ha != o+60 {
		goto ed
	}
ee:
	hb = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if hb != o+40 {
		goto ef
	}
eg:
	hc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if hc == 16 {
		goto v
	}
	hd = hc
	goto ak
d9:
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+160))
	if g7 != o+176 {
		goto eh
	}
ei:
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g8 != o+32 {
		hd = g8
		goto ak
	}
	goto v
eh:
	m.StepsLeft = b - 1
	Fn1062(m, g7)
	a = m.M
	b = m.StepsLeft
	goto ei
eb:
	m.StepsLeft = b - 1
	Fn1062(m, g9)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn1062(m, ha)
	a = m.M
	b = m.StepsLeft
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn1062(m, hb)
	a = m.M
	b = m.StepsLeft
	goto eg
}
func Fn7717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dD, d, dE, dF, E, aV, aW, dG, ad, dH, aX, dI, dJ, aY, F, aZ int32
	var dK, a0, a1, dL, G, dM, ah, a2, dN, a3, a4, a5, t, dO, a6, a7 int32
	var a8, a9, ba, dP, A, ai, bb, dQ, bc, bd, be, dR, bf, H, bg, bh int32
	var dS, bi, I, e, bj, dT, c, dU, aj, dV, dW, ak, dX, al, dY, dZ int32
	var bk, d0, am, d1, d2, bl, d3, an, d4, d5, bm, d6, ao, d7, bn, ap int32
	var d8, bo, bp, d9, bq, ea, eb, ec, br, ed, bs, bt, aq, bu, ee, ef int32
	var ar, eg, eh, bv, ei, ej, ek, el, as, em, h, J, bw, bx, by, K int32
	var bz, en, eo, ae, bA, bB, ep, eq, er, es, et, eu, ev, ew, bC, ex int32
	var bD, ey, ez, bE, eA, o, eB, s, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var bF, at, eK, bG, bH, i, au, eL, eM, u, eN, bI, eO, eP, eQ, bJ int32
	var av, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, aw, fd, bK, bL, j, ax, fe, ff, v int32
	var fg, bM, fh, fi, fj, bN, ay, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, az, fG, bO int32
	var bP, k, aA, fH, fI, w, fJ, bQ, fK, fL, fM, bR, aB, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, aC, f9, bS, bT, l, aD, ga, gb, x, gc, bU, gd, ge int32
	var gf, bV, aE, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, aF, gD, bW, gE, aG, gF, gG int32
	var y, gH, bX, gI, gJ, gK, bY, gL, gM, bZ, gN, b0, b1, gO, b2, n int32
	var aH, gP, gQ, b3, b4, gR, gS, gT, gU, gV, gW, gX, b5, b6, L, b7 int32
	var gY, gZ, g0, b8, b9, g1, g2, g3, g4, g5, g6, ca, cb, N, cc, g7 int32
	var g8, g9, cd, ha, hb, hc, hd, ce, cf, O, cg, he, hf, hg, ch, hh int32
	var ci, hi, hj, hk, hl, hm, hn, cj, ck, P, cl, ho, hp, hq, cm, cn int32
	var hr, hs, ht, hu, hv, hw, co, cp, Q, cq, hx, hy, hz, cr, hA, hB int32
	var hC, hD, cs, ct, R, cu, hE, hF, hG, cv, hH, cw, hI, cx, cy, hJ int32
	var S, hK, aI, cz, hL, cA, cB, cC, z, hM, cD, cE, cF, cG, cH, cI int32
	var hN, B, aJ, cJ, hO, cK, cL, cM, hP, cN, T, cO, cP, hQ, cQ, U int32
	var f, cR, cS, hR, g, hS, hT, hU, cT, hV, cU, cV, aK, cW, hW, hX int32
	var aL, hY, hZ, h0, h1, h2, h3, h4, cX, aM, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, aN, C, cY, ig, ih, ii, ij, ik, il, im, in, cZ int32
	var c0, V, c1, io, ip, iq, c2, c3, ir, is, it, iu, iv, iw, c4, c5 int32
	var W, c6, ix, iy, iz, c7, iA, iB, iC, iD, c8, c9, X, da, iE, iF int32
	var iG, db, iH, dc, iI, iJ, iK, iL, iM, iN, dd, de, Y, df, iO, iP int32
	var iQ, dg, dh, iR, iS, iT, iU, iV, iW, di, dj, Z, dk, iX, iY, iZ int32
	var dl, i0, i1, i2, i3, dm, dn, aa, do, i4, i5, i6, dp, i7, aO, aP int32
	var i8, dq, dr, af, ab, ds, ac, ag, i9, aQ, ja, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, p, dt, D, du, jk, jl, dv, aR, aS, aT, dw, jm int32
	var jn, jo, jp, jq, q, jr, js, jt, ju, jv, jw, dx int32
	var dy, dz, r, jx, dA, jy, dB, jz, jA, jB, jC, jD, jE, jF, jG, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, dC, aU int64
	dD = m.G0
	d = dD - 160
	m.G0 = d
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int64)(unsafe.Add(a, uint32(dE+16)))
	dz = dy & -4294967296
	if dz != -489626271744 {
		goto ah
	}
	dx = 1
ai:
	m.G0 = d + 160
	m.StepsLeft = b
	return dx
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l0 + 12
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 116
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dF
	E = 0
	if dz != -523986010112 {
		goto aj
	}
	aV = E
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aV
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25524844
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = r
	aW = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aW
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 20
	*(*int64)(unsafe.Add(a, uint32(d)+62)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+54)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+46)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+38)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25524864
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 76
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aW
	*(*int64)(unsafe.Add(a, uint32(d)+61)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	jx = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = jx
	dH = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(dH)
	aX = d + 28
	m.StepsLeft = b - 1
	dI = Fn7593(m, l0, 8, d+124, d+84, ad, ad, aX)
	a = m.M
	b = m.StepsLeft
	if dI == ad {
		q = E
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int64)(unsafe.Add(a, uint32(dJ+24)))
	if dA&-4294967296 != -523986010112 {
		goto al
	}
	aY = 0
am:
	switch aY & 255 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
		dq = E
	}
aq:
	m.StepsLeft = b - 1
	dr = Fn7588(m, aX, l0)
	a = m.M
	b = m.StepsLeft
	if dr == 0 {
		q = dq
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = base.I64_extend_i32_u(dr) | -489626271744
	ab = 0
	ds = af + 16
	dC = *(*int64)(unsafe.Add(a, uint32(ds)))
	if uint64(dC) < 18446743571198377984 {
		goto j
	}
	ac = base.I32_wrap_i64(dC)
	ag = ac & -1048576
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if i9 != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	ja = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if ja == 0 {
		goto j
	}
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(ac)>>6)&16380-192)))))
	if int32(uint32(jb)>>(uint(int32(uint32(ac)>>3))%32))&1 != 0 {
		goto j
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if jc == 1 {
		goto ar
	}
as:
	jh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, jh, ac, jj)
	a = m.M
	b = m.StepsLeft
j:
	aU = *(*int64)(unsafe.Add(a, uint32(d+144)))
	*(*int64)(unsafe.Add(a, uint32(ds))) = aU
	if uint64(aU) < 18446743571198377984 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aU)&-1048576)))
	if p == 0 {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if dt != af {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(ab) < uint32(D) {
		goto at
	}
	jl = *(*int32)(unsafe.Add(a, uint32(p)+196))
	dv = jl + D
	if uint32(dv) < uint32(ab) {
		goto k
	}
	aR = 1
	aS = dv
au:
	if uint32(ab) < uint32(D) {
		goto av
	}
	aT = D
aw:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = aT
	if uint32(aR) < uint32(aS) {
		goto ax
	}
	dw = aR
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = dw - aT
az:
	q = 1
a:
	jr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	js = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(d)+116))
	jw = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	dx = q
	goto ai
aj:
	aV = base.I32_wrap_i64(dy)
	goto ak
l:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(i8+32))) = base.I64_extend_i32_u(aO)
	dq = aP
	goto aq
ap:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+31))
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	hK = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+155)) = uint16(hK)
	*(*int64)(unsafe.Add(a, uint32(d)+147)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+146)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(hJ)
	if cy&255 != 0 {
		goto aA
	}
	if S != 0 {
		goto aB
	}
	cC = d + 146
aC:
	z = cC
aD:
	if cx != 0 {
		goto aE
	}
	cE = z
aF:
	cF = d + 144
	cG = cE - cF
	*(*uint8)(unsafe.Add(a, uint32(d)+157)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cG & 255
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cF
	j8 = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j8
	cH = d + 136
	cI = d + 8
	hN = m.G0
	B = hN - 224
	m.G0 = B
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aJ != 0 {
		goto aG
	}
	cJ = 1
aH:
	hO = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if aJ != 0 {
		goto aI
	}
	cK = 0
aJ:
	m.StepsLeft = b - 1
	Fn271(m, B+112, cJ, cK)
	a = m.M
	b = m.StepsLeft
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+116)))
	cM = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if cM == -2147483648 {
		goto aK
	}
	cN = B + 5
	base.MemoryCopy(m, cN, B+117, int32(107))
	m.StepsLeft = b - 1
	T = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto aL
	}
	*(*uint8)(unsafe.Add(a, uint32(T)+4)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(T))) = cM
	base.MemoryCopy(m, T+5, cN, int32(107))
	cO = T
	cP = 1
aM:
	*(*uint8)(unsafe.Add(a, uint32(cH)+4)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(cH))) = cO
	m.G0 = B + 224
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if hQ == 0 {
		goto aN
	}
	U = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if f == U {
		q = U
		goto a
	}
	cR = 144
	cS = d + cR
	hR = m.G0
	g = hR - cR
	m.G0 = g
	hS = *(*int32)(unsafe.Add(a, uint32(f)+100))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if hT == 1 {
		goto aO
	}
	cU = 128
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+89)))
	if cV == cU {
		aL = cU
		goto q
	}
	aK = f + 89
	cW = cV
aP:
	hW = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+55)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(aK)+1))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = hX
	aL = cW
q:
	*(*int32)(unsafe.Add(a, uint32(g)+29)) = hS
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aL)
	hY = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+37)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+55))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = hZ
	h0 = 128
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(h0)
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(h1)
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+104)))
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(h2)
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+107)))
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(h3)
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+109)))
	*(*uint8)(unsafe.Add(a, uint32(g)+35)) = uint8(h4)
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = g + 26
	cX = g + 52
	m.StepsLeft = b - 1
	Fn275(m, g+16, 25124142, 3, cX, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h5&aM != 0 {
		aN = aM
		goto r
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	*(*uint16)(unsafe.Add(a, uint32(g)+136)) = uint16(h6)
	j9 = *(*int64)(unsafe.Add(a, uint32(g)+42))
	*(*int64)(unsafe.Add(a, uint32(g)+128)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(g)+34))
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(g)+26))
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = kb
	m.StepsLeft = b - 1
	Fn276(m, cX, 25124128, g+112)
	a = m.M
	b = m.StepsLeft
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = g + 84
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = 1
	m.StepsLeft = b - 1
	Fn275(m, g+8, 25124142, 3, g+112, 0)
	a = m.M
	b = m.StepsLeft
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h7&1 != 0 {
		aN = aM
		goto r
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if h8 != 117 {
		goto f
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if h9 != 110 {
		goto f
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(g)+86)))
	if ia != 100 {
		goto f
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if ib != 128 {
		goto f
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(g)+91)))
	if ic != 128 {
		goto f
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(g)+94)))
	if id != 128 {
		goto f
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(g)+102)))
	if ie != 128 {
		goto f
	}
	aN = 0
r:
	m.StepsLeft = b - 1
	C = Fn1061(m, 140)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 140)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+31))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+155)) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(d)+147)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+146)) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(dL)
	if a1&255 != 0 {
		goto aS
	}
	if G != 0 {
		goto aT
	}
	a5 = d + 146
aU:
	t = a5
aV:
	if a0 != 0 {
		goto aW
	}
	a7 = t
aX:
	a8 = d + 144
	a9 = a7 - a8
	*(*uint8)(unsafe.Add(a, uint32(d)+157)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = a9 & 255
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = a8
	jy = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d))) = jy
	ba = d + 136
	dP = m.G0
	A = dP - 224
	m.G0 = A
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai != 0 {
		goto aY
	}
	bb = 1
aZ:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 0 {
		goto a0
	}
	bc = 0
a1:
	m.StepsLeft = b - 1
	Fn271(m, A+112, bb, bc)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+116)))
	be = *(*int32)(unsafe.Add(a, uint32(A)+112))
	if be == -2147483648 {
		goto a2
	}
	bf = A + 5
	base.MemoryCopy(m, bf, A+117, int32(107))
	m.StepsLeft = b - 1
	H = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	base.MemoryCopy(m, H+5, bf, int32(107))
	bg = H
	bh = 1
a4:
	*(*uint8)(unsafe.Add(a, uint32(ba)+4)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(ba))) = bg
	m.G0 = A + 224
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if dS == 0 {
		goto a5
	}
	I = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if e == I {
		q = I
		goto a
	}
	bj = d + 144
	dT = m.G0
	c = dT - 4464
	m.G0 = c
	dU = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 22788526
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 22788500
	aj = 1
	m.StepsLeft = b - 1
	Fn275(m, c+32, 22788700, 167, c+4248, aj)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dV&aj == 0 {
		goto a6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+3652)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3656)) = dW*192 + 23098008
	ak = aj
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+3648)) = ak
	dX = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint16(dX)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 22788534
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 22788500
	al = 1
	m.StepsLeft = b - 1
	Fn275(m, c+24, 22788700, 167, c+4248, al)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dY&al == 0 {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+3852)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3856)) = dZ*192 + 23098008
	bk = al
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+3848)) = bk
	d0 = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint16(d0)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 22788540
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 22788500
	am = 1
	m.StepsLeft = b - 1
	Fn275(m, c+16, 22788700, 167, c+4248, am)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d1&am == 0 {
		goto ba
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4052)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4056)) = d2*192 + 23098008
	bl = am
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+4048)) = bl
	d3 = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = 22788544
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 22788500
	an = 1
	m.StepsLeft = b - 1
	Fn275(m, c+8, 22788700, 167, c+4448, an)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d4&an == 0 {
		goto bc
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = d5*192 + 23098008
	bm = an
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = bm
	d6 = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint16(d6)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = 22788549
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 22788500
	ao = 1
	m.StepsLeft = b - 1
	Fn275(m, c, 23113532, 11, c+4448, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+3504)) = ak
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	dB = *(*int64)(unsafe.Add(a, uint32(c)+3653))
	bn = c + 2712
	base.MemoryCopy(m, bn, c+3664, int32(184))
	ap = 200
	base.MemoryCopy(m, c+2896, c+3848, ap)
	base.MemoryCopy(m, c+3096, c+4048, ap)
	base.MemoryCopy(m, c+3296, c+4248, ap)
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+3504))
	*(*int32)(unsafe.Add(a, uint32(c)+2703)) = d8
	jz = *(*int64)(unsafe.Add(a, uint32(c)+3497))
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = jz
	*(*int64)(unsafe.Add(a, uint32(c)+1817)) = dB
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1816)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+1800)) = 25120656
	*(*int32)(unsafe.Add(a, uint32(c)+1796)) = bo
	bp = d7 & ao
	*(*int32)(unsafe.Add(a, uint32(c)+1792)) = bp
	jA = *(*int64)(unsafe.Add(a, uint32(c)+2696))
	*(*int64)(unsafe.Add(a, uint32(c)+1805)) = jA
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+2703))
	*(*int32)(unsafe.Add(a, uint32(c)+1812)) = d9
	bq = c + 1828
	base.MemoryCopy(m, bq, bn, int32(784))
	*(*int64)(unsafe.Add(a, uint32(c)+2612)) = 97803723954192384
	ea = *(*int32)(unsafe.Add(a, uint32(e)+100))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if eb == ao {
		goto be
	}
	bs = 128
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+89)))
	if bt == bs {
		ar = bs
		goto s
	}
	aq = e + 89
	bu = bt
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+1))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = ef
	ar = bu
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4051)) = ea
	*(*uint8)(unsafe.Add(a, uint32(c)+4058)) = uint8(ar)
	eg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+4059)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+4062)) = eh
	bv = 128
	*(*uint8)(unsafe.Add(a, uint32(c)+4066)) = uint8(bv)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(e)+106)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4050)) = uint8(ei)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4048)) = uint16(ej)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(e)+107)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4055)) = uint16(ek)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+109)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4057)) = uint8(el)
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+3580)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(c)+3568)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+3576)) = c + 4048
	em = m.G0
	h = em - 144
	m.G0 = h
	J = c + 3568
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+13)))
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	by = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = bx
	bz = h + 52
	m.StepsLeft = b - 1
	Fn275(m, h+16, 25120668, 8, bz, bw)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if en&as != 0 {
		bD = bv
		goto t
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(K)+24)))
	*(*uint16)(unsafe.Add(a, uint32(h)+136)) = uint16(eo)
	jB = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = jD
	m.StepsLeft = b - 1
	Fn276(m, bz, 25124128, h+112)
	a = m.M
	b = m.StepsLeft
	ae = h + 85
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = h + 84
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = bx
	bA = 8
	m.StepsLeft = b - 1
	Fn275(m, h+bA, 25120668, bA, h+112, bw)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	ep = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ep == 1 {
		goto bh
	}
	if bB != 117 {
		goto h
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if er != 110 {
		goto h
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(h)+86)))
	if es != 100 {
		goto h
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if et != 128 {
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+91)))
	if eu != 128 {
		goto h
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(h)+94)))
	if ev != 128 {
		goto h
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(h)+102)))
	if ew == 128 {
		goto bi
	}
h:
	m.StepsLeft = b - 1
	Fn277(m, h+52)
	a = m.M
	b = m.StepsLeft
	goto bg
an:
	m.StepsLeft = b - 1
	F = Fn1061(m, 84)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 22771704
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	if F != 0 {
		aO = F
		aP = E
		goto l
	}
	q = E
	goto a
al:
	aY = base.I32_wrap_i64(dA)
	goto am
bj:
	m.StepsLeft = b - 1
	Fn193(m, 4, 84)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ah = d + 144
	if G != 0 {
		goto bk
	}
	a2 = 2
bl:
	dN = 45
	*(*uint8)(unsafe.Add(a, uint32(ah+a2))) = uint8(dN)
	if G != 0 {
		goto bm
	}
	a3 = 3
bn:
	*(*int32)(unsafe.Add(a, uint32(a3+ah))) = a1
	if G != 0 {
		goto bo
	}
	a4 = 7
bp:
	t = a4 + ah
	goto aV
bk:
	a2 = 3
	goto bl
bm:
	a3 = 4
	goto bn
bo:
	a4 = 8
	goto bp
aT:
	a5 = d + 147
	goto aU
aW:
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(a0)
	dO = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dO)
	if aZ != 0 {
		goto bq
	}
	a6 = t + 3
br:
	a7 = a6
	goto aX
bq:
	a6 = t + 4
	goto br
aY:
	bb = ai
	goto aZ
a0:
	bc = dQ
	goto a1
a3:
	m.StepsLeft = b - 1
	Fn193(m, 4, 112)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	dR = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[47])))
	bg = dR
	bh = 0
	goto a4
a5:
	bi = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, bi, 1)
	a = m.M
	b = m.StepsLeft
	q = bi
	goto a
a6:
	ak = 2
	goto a7
a8:
	bk = 2
	goto a9
ba:
	bl = 2
	goto bb
bc:
	bm = 2
	goto bd
be:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ec != 0 {
		br = *(*int32)(unsafe.Add(a, uint32(e)+92))
		ed = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
		aq = br
		bu = ed
		goto bf
	}
	ar = 128
	goto s
u:
	m.G0 = h + 144
	jK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if jK == 2 {
		goto bs
	}
	jM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(c)+3592)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(c)+3584)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(c)+3600)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(c)+3608)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(c)+3616)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(c)+3624)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(c)+3632)) = jS
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3640)) = uint8(gL)
	jT = *(*int64)(unsafe.Add(a, uint32(c)+3589))
	*(*int64)(unsafe.Add(a, uint32(c)+3512)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(c)+3597))
	*(*int64)(unsafe.Add(a, uint32(c)+3520)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(c)+3605))
	*(*int64)(unsafe.Add(a, uint32(c)+3528)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(c)+3613))
	*(*int64)(unsafe.Add(a, uint32(c)+3536)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(c)+3621))
	*(*int64)(unsafe.Add(a, uint32(c)+3544)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(c)+3629))
	*(*int64)(unsafe.Add(a, uint32(c)+3552)) = jY
	gM = *(*int32)(unsafe.Add(a, uint32(c)+3637))
	*(*int32)(unsafe.Add(a, uint32(c)+3560)) = gM
	bZ = as
bt:
	jZ = *(*int64)(unsafe.Add(a, uint32(c)+2696))
	*(*int64)(unsafe.Add(a, uint32(c)+1776)) = jZ
	gN = *(*int32)(unsafe.Add(a, uint32(c)+2703))
	*(*int32)(unsafe.Add(a, uint32(c)+1783)) = gN
	b0 = c + 908
	b1 = 868
	base.MemoryCopy(m, b0, bq, b1)
	j0 = *(*int64)(unsafe.Add(a, uint32(c)+1776))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = j0
	gO = *(*int32)(unsafe.Add(a, uint32(c)+1783))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = gO
	b2 = c + 40
	base.MemoryCopy(m, b2, b0, b1)
	m.StepsLeft = b - 1
	n = Fn1061(m, 1044)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25120656
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(n)+13)) = j1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = gP
	*(*int64)(unsafe.Add(a, uint32(n)+25)) = dB
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(aH)
	base.MemoryCopy(m, n+36, b2, int32(868))
	*(*int32)(unsafe.Add(a, uint32(n)+904)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+964)) = 22788420
	*(*int32)(unsafe.Add(a, uint32(n)+960)) = aH
	j2 = *(*int64)(unsafe.Add(a, uint32(c)+3512))
	*(*int64)(unsafe.Add(a, uint32(n)+908)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+3520))
	*(*int64)(unsafe.Add(a, uint32(n)+916)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+3528))
	*(*int64)(unsafe.Add(a, uint32(n)+924)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(c)+3536))
	*(*int64)(unsafe.Add(a, uint32(n)+932)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(c)+3544))
	*(*int64)(unsafe.Add(a, uint32(n)+940)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(c)+3552))
	*(*int64)(unsafe.Add(a, uint32(n)+948)) = j7
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+3560))
	*(*int32)(unsafe.Add(a, uint32(n)+956)) = gQ
	b3 = n
	b4 = 1
bv:
	*(*uint8)(unsafe.Add(a, uint32(bj)+4)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(bj))) = b3
	m.G0 = c + 4464
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if gR == 0 {
		goto bw
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+144))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if hi == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if hj == 0 {
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(e)+92))
	m.StepsLeft = b - 1
	Fn1062(m, hk)
	a = m.M
	b = m.StepsLeft
v:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	switch hl - 1 {
	case 0:
		goto bx
	default:
	case 2:
		goto by
	}
m:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if hr == 0 {
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if hs == 0 {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e)+52))
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
w:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if hu != 1 {
		goto x
	}
	hv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hv == 0 {
		goto x
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn1062(m, hw)
	a = m.M
	b = m.StepsLeft
x:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cp != 0 {
		goto bz
	}
bA:
	hA = *(*int32)(unsafe.Add(a, uint32(e)))
	if hA != 0 {
		goto bB
	}
bC:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if hB == 0 {
		goto y
	}
	hC = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if hC == 0 {
		goto y
	}
	hD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
y:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ct != 0 {
		goto bD
	}
bE:
	hH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if hH != 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		aO = ci
		aP = I
		goto l
	}
	q = I
	goto a
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 0
	jH = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = jJ
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = 25121160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = 0
	ez = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = uint8(ez)
	goto u
bi:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = 3223345774551983220
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint8(ex)
	goto u
bh:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+24)))
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(eq)
	jE = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = jG
	bD = bB
	goto t
bu:
	m.StepsLeft = b - 1
	Fn193(m, 4, 1044)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	if bE == 1 {
		goto bH
	}
	jL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(c)+1776)) = jL
	eA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+1783)) = eA
	o = c + 1792
	eB = *(*int32)(unsafe.Add(a, uint32(o)+820))
	if eB != 0 {
		goto bI
	}
bJ:
	bH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bH == 2 {
		goto b
	}
	i = c + 1816
	if bH == 0 {
		goto bK
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if av == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < eR {
		goto bL
	}
bM:
	eT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if eT != 0 {
		goto bN
	}
bO:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if eV != 0 {
		goto bP
	}
bQ:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if eX != 0 {
		goto bR
	}
bS:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if eZ != 0 {
		goto bT
	}
bU:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if e1 != 0 {
		goto bV
	}
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if e3 != 0 {
		goto bX
	}
bY:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if e5 != 0 {
		goto bZ
	}
b0:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if e7 != 0 {
		goto b1
	}
b2:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if e9 != 0 {
		goto b3
	}
b4:
	fb = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if fb != 0 {
		goto b5
	}
b6:
	if av == 25338986 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 25338986
	aw = av - 8
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	bK = fd - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bK
	if bK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn278(m, aw)
	a = m.M
	b = m.StepsLeft
b:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+220))
	if bL == 2 {
		goto c
	}
	j = c + 2016
	if bL == 0 {
		goto b7
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay == 0 {
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 0 < fk {
		goto b8
	}
b9:
	fm = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if fm != 0 {
		goto ca
	}
cb:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if fo != 0 {
		goto cc
	}
cd:
	fq = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if fq != 0 {
		goto ce
	}
cf:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if fs != 0 {
		goto cg
	}
ch:
	fu = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if fu != 0 {
		goto ci
	}
cj:
	fw = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if fw != 0 {
		goto ck
	}
cl:
	fy = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if fy != 0 {
		goto cm
	}
cn:
	fA = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if fA != 0 {
		goto co
	}
cp:
	fC = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if fC != 0 {
		goto cq
	}
cr:
	fE = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if fE != 0 {
		goto cs
	}
ct:
	if ay == 25338986 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25338986
	az = ay - 8
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	bO = fG - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bO
	if bO != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn278(m, az)
	a = m.M
	b = m.StepsLeft
c:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+420))
	if bP == 2 {
		goto d
	}
	k = c + 2216
	if bP == 0 {
		goto cu
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if aB == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < fN {
		goto cv
	}
cw:
	fP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if fP != 0 {
		goto cx
	}
cy:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if fR != 0 {
		goto cz
	}
cA:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if fT != 0 {
		goto cB
	}
cC:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if fV != 0 {
		goto cD
	}
cE:
	fX = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if fX != 0 {
		goto cF
	}
cG:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if fZ != 0 {
		goto cH
	}
cI:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if f1 != 0 {
		goto cJ
	}
cK:
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if f3 != 0 {
		goto cL
	}
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if f5 != 0 {
		goto cN
	}
cO:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if f7 != 0 {
		goto cP
	}
cQ:
	if aB == 25338986 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 25338986
	aC = aB - 8
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bS = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn278(m, aC)
	a = m.M
	b = m.StepsLeft
d:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+620))
	if bT == 2 {
		goto e
	}
	l = c + 2416
	if bT == 0 {
		goto cR
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if aE == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 < gg {
		goto cS
	}
cT:
	gi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if gi != 0 {
		goto cU
	}
cV:
	gk = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if gk != 0 {
		goto cW
	}
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if gm != 0 {
		goto cY
	}
cZ:
	gp = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if gp != 0 {
		goto c0
	}
c1:
	gr = *(*int32)(unsafe.Add(a, uint32(l)+92))
	if gr != 0 {
		goto c2
	}
c3:
	gt = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if gt != 0 {
		goto c4
	}
c5:
	gv = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if gv != 0 {
		goto c6
	}
c7:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if gx != 0 {
		goto c8
	}
c9:
	gz = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if gz != 0 {
		goto da
	}
db:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if gB != 0 {
		goto dc
	}
dd:
	if aE == 25338986 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25338986
	aF = aE - 8
	gD = *(*int32)(unsafe.Add(a, uint32(aF)))
	bW = gD - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW
	if bW != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn278(m, aF)
	a = m.M
	b = m.StepsLeft
e:
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	if gE == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aG == 0 {
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if gF != 0 {
		goto de
	}
df:
	if aG == 25338986 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25338986
	y = aG - 8
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	bX = gH - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	if bX != 0 {
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if gI != 0 {
		goto dg
	}
dh:
	if y == -1 {
		goto i
	}
	gK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bY = gK - 1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bY
	if bY != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
i:
	b3 = bE + 1
	b4 = 0
	goto bv
bH:
	bZ = 0
	goto bt
bI:
	s = c + 2612
	eC = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if eC != 0 {
		goto di
	}
dj:
	eE = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if eE != 0 {
		goto dk
	}
dl:
	eG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if eG != 0 {
		goto dm
	}
dn:
	eI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if eI != 0 {
		goto do
	}
dp:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if bF == 25338986 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 25338986
	at = bF - 8
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	bG = eK - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bG
	if bG != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn278(m, at)
	a = m.M
	b = m.StepsLeft
z:
	goto bJ
di:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	goto dj
dk:
	eF = *(*int32)(unsafe.Add(a, uint32(s)+40))
	m.StepsLeft = b - 1
	Fn1062(m, eF)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	eH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fn1062(m, eH)
	a = m.M
	b = m.StepsLeft
	goto dn
do:
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
	goto dp
bK:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if au == 0 {
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if eL != 0 {
		goto dq
	}
dr:
	if au == 25338986 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 25338986
	u = au - 8
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = eN - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI != 0 {
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if eO != 0 {
		goto ds
	}
dt:
	if u == -1 {
		goto A
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bJ = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bJ
	if bJ != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
A:
	goto b
dq:
	eM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
	goto dr
ds:
	eP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	goto dt
bL:
	eS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	Fn1062(m, eS)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	eU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	eW = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	eY = *(*int32)(unsafe.Add(a, uint32(i)+44))
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+84))
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+100))
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+120))
	m.StepsLeft = b - 1
	Fn1062(m, e6)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+140))
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
	goto b2
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(i)+156))
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	fc = *(*int32)(unsafe.Add(a, uint32(i)+176))
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax == 0 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(o)+236))
	if fe != 0 {
		goto du
	}
dv:
	if ax == 25338986 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25338986
	v = ax - 8
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = fg - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if fh != 0 {
		goto dw
	}
dx:
	if v == -1 {
		goto B
	}
	fj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bN = fj - 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bN
	if bN != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
B:
	goto c
du:
	ff = *(*int32)(unsafe.Add(a, uint32(o)+228))
	m.StepsLeft = b - 1
	Fn1062(m, ff)
	a = m.M
	b = m.StepsLeft
	goto dv
dw:
	fi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	Fn1062(m, fi)
	a = m.M
	b = m.StepsLeft
	goto dx
b8:
	fl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	goto b9
ca:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn1062(m, fn)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	fp = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	Fn1062(m, fr)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(j)+64))
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+84))
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	fx = *(*int32)(unsafe.Add(a, uint32(j)+100))
	m.StepsLeft = b - 1
	Fn1062(m, fx)
	a = m.M
	b = m.StepsLeft
	goto cl
cm:
	fz = *(*int32)(unsafe.Add(a, uint32(j)+120))
	m.StepsLeft = b - 1
	Fn1062(m, fz)
	a = m.M
	b = m.StepsLeft
	goto cn
co:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+140))
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
	goto cp
cq:
	fD = *(*int32)(unsafe.Add(a, uint32(j)+156))
	m.StepsLeft = b - 1
	Fn1062(m, fD)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(j)+176))
	m.StepsLeft = b - 1
	Fn1062(m, fF)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA == 0 {
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)+436))
	if fH != 0 {
		goto dy
	}
dz:
	if aA == 25338986 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 25338986
	w = aA - 8
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	bQ = fJ - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if fK != 0 {
		goto dA
	}
dB:
	if w == -1 {
		goto C
	}
	fM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bR = fM - 1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bR
	if bR != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
C:
	goto d
dy:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+428))
	m.StepsLeft = b - 1
	Fn1062(m, fI)
	a = m.M
	b = m.StepsLeft
	goto dz
dA:
	fL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	Fn1062(m, fL)
	a = m.M
	b = m.StepsLeft
	goto dB
cv:
	fO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
	goto cw
cx:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	Fn1062(m, fQ)
	a = m.M
	b = m.StepsLeft
	goto cy
cz:
	fS = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	fU = *(*int32)(unsafe.Add(a, uint32(k)+44))
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
	goto cC
cD:
	fW = *(*int32)(unsafe.Add(a, uint32(k)+64))
	m.StepsLeft = b - 1
	Fn1062(m, fW)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	fY = *(*int32)(unsafe.Add(a, uint32(k)+84))
	m.StepsLeft = b - 1
	Fn1062(m, fY)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+100))
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+120))
	m.StepsLeft = b - 1
	Fn1062(m, f2)
	a = m.M
	b = m.StepsLeft
	goto cK
cL:
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+140))
	m.StepsLeft = b - 1
	Fn1062(m, f4)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+156))
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+176))
	m.StepsLeft = b - 1
	Fn1062(m, f8)
	a = m.M
	b = m.StepsLeft
	goto cQ
cR:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD == 0 {
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(o)+636))
	if ga != 0 {
		goto dC
	}
dD:
	if aD == 25338986 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 25338986
	x = aD - 8
	gc = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = gc - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if gd != 0 {
		goto dE
	}
dF:
	if x == -1 {
		goto D
	}
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = gf - 1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bV
	if bV != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
D:
	goto e
dC:
	gb = *(*int32)(unsafe.Add(a, uint32(o)+628))
	m.StepsLeft = b - 1
	Fn1062(m, gb)
	a = m.M
	b = m.StepsLeft
	goto dD
dE:
	ge = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	Fn1062(m, ge)
	a = m.M
	b = m.StepsLeft
	goto dF
cS:
	gh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn1062(m, gh)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	gj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	Fn1062(m, gj)
	a = m.M
	b = m.StepsLeft
	goto cV
cW:
	gl = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	Fn1062(m, gl)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+44))
	m.StepsLeft = b - 1
	Fn1062(m, gn)
	a = m.M
	b = m.StepsLeft
	goto cZ
c0:
	gq = *(*int32)(unsafe.Add(a, uint32(l)+64))
	m.StepsLeft = b - 1
	Fn1062(m, gq)
	a = m.M
	b = m.StepsLeft
	goto c1
c2:
	gs = *(*int32)(unsafe.Add(a, uint32(l)+84))
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
	goto c3
c4:
	gu = *(*int32)(unsafe.Add(a, uint32(l)+100))
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	goto c5
c6:
	gw = *(*int32)(unsafe.Add(a, uint32(l)+120))
	m.StepsLeft = b - 1
	Fn1062(m, gw)
	a = m.M
	b = m.StepsLeft
	goto c7
c8:
	gy = *(*int32)(unsafe.Add(a, uint32(l)+140))
	m.StepsLeft = b - 1
	Fn1062(m, gy)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	gA = *(*int32)(unsafe.Add(a, uint32(l)+156))
	m.StepsLeft = b - 1
	Fn1062(m, gA)
	a = m.M
	b = m.StepsLeft
	goto db
dc:
	gC = *(*int32)(unsafe.Add(a, uint32(l)+176))
	m.StepsLeft = b - 1
	Fn1062(m, gC)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	gG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn1062(m, gG)
	a = m.M
	b = m.StepsLeft
	goto df
dg:
	gJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	Fn1062(m, gJ)
	a = m.M
	b = m.StepsLeft
	goto dh
bw:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if gS == 0 {
		goto E
	}
	gT = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if gT == 0 {
		goto E
	}
	gU = *(*int32)(unsafe.Add(a, uint32(e)+92))
	m.StepsLeft = b - 1
	Fn1062(m, gU)
	a = m.M
	b = m.StepsLeft
E:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	switch gV - 1 {
	case 0:
		goto dG
	default:
	case 2:
		goto dH
	}
n:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if g1 == 0 {
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if g2 == 0 {
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	m.StepsLeft = b - 1
	Fn1062(m, g3)
	a = m.M
	b = m.StepsLeft
F:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if g4 != 1 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g5 == 0 {
		goto G
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn1062(m, g6)
	a = m.M
	b = m.StepsLeft
G:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb != 0 {
		goto dI
	}
dJ:
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if ha != 0 {
		goto dK
	}
dL:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if hb == 0 {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if hc == 0 {
		goto H
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)+80))
	m.StepsLeft = b - 1
	Fn1062(m, hd)
	a = m.M
	b = m.StepsLeft
H:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if cf != 0 {
		goto dM
	}
dN:
	hh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if hh != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	q = I
	goto a
I:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto n
dH:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if b5 == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	L = b6 + 8
	b7 = b5
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(L-4))))
	if gY == 0 {
		goto J
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if gZ == 0 {
		goto J
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn1062(m, g0)
	a = m.M
	b = m.StepsLeft
J:
	b8 = b7 - 1
	if b8 != 0 {
		L = L + 16
		b7 = b8
		goto dQ
	}
	b9 = b6
	goto I
dG:
	gW = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if gW == 0 {
		goto n
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b9 = gX
	goto I
dI:
	N = ca + 8
	cc = cb
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(N-4))))
	if g7 == 0 {
		goto K
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if g8 == 0 {
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn1062(m, g9)
	a = m.M
	b = m.StepsLeft
K:
	cd = cc - 1
	if cd != 0 {
		N = N + 16
		cc = cd
		goto dR
	}
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	O = ce
	cg = cf
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if he == 0 {
		goto L
	}
	hf = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if hf == 0 {
		goto L
	}
	hg = *(*int32)(unsafe.Add(a, uint32(O+4)))
	m.StepsLeft = b - 1
	Fn1062(m, hg)
	a = m.M
	b = m.StepsLeft
L:
	ch = cg - 1
	if ch != 0 {
		O = O + 16
		cg = ch
		goto dS
	}
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto dP
M:
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto m
by:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cj == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+68))
	P = ck + 8
	cl = cj
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(P-4))))
	if ho == 0 {
		goto N
	}
	hp = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if hp == 0 {
		goto N
	}
	hq = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
N:
	cm = cl - 1
	if cm != 0 {
		P = P + 16
		cl = cm
		goto dT
	}
	cn = ck
	goto M
bx:
	hm = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if hm == 0 {
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cn = hn
	goto M
bz:
	Q = co + 8
	cq = cp
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(Q-4))))
	if hx == 0 {
		goto O
	}
	hy = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if hy == 0 {
		goto O
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
O:
	cr = cq - 1
	if cr != 0 {
		Q = Q + 16
		cq = cr
		goto dU
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	R = cs
	cu = ct
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if hE == 0 {
		goto P
	}
	hF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if hF == 0 {
		goto P
	}
	hG = *(*int32)(unsafe.Add(a, uint32(R+4)))
	m.StepsLeft = b - 1
	Fn1062(m, hG)
	a = m.M
	b = m.StepsLeft
P:
	cv = cu - 1
	if cv != 0 {
		R = R + 16
		cu = cv
		goto dV
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto bG
aA:
	aI = d + 144
	if S != 0 {
		goto dW
	}
	cz = 2
dX:
	hL = 45
	*(*uint8)(unsafe.Add(a, uint32(aI+cz))) = uint8(hL)
	if S != 0 {
		goto dY
	}
	cA = 3
dZ:
	*(*int32)(unsafe.Add(a, uint32(cA+aI))) = cy
	if S != 0 {
		goto d0
	}
	cB = 7
d1:
	z = cB + aI
	goto aD
dW:
	cz = 3
	goto dX
dY:
	cA = 4
	goto dZ
d0:
	cB = 8
	goto d1
aB:
	cC = d + 147
	goto aC
aE:
	*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(hI)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(cx)
	hM = 45
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(hM)
	if cw != 0 {
		goto d2
	}
	cD = z + 3
d3:
	cE = cD
	goto aF
d2:
	cD = z + 4
	goto d3
aG:
	cJ = aJ
	goto aH
aI:
	cK = hO
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn193(m, 4, 112)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	hP = *(*int32)(unsafe.Add(a, uint32(cL<<2)+uint32(_consts[47])))
	cO = hP
	cP = 0
	goto aM
aN:
	cQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, cQ, 1)
	a = m.M
	b = m.StepsLeft
	q = cQ
	goto a
aO:
	hU = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if hU != 0 {
		cT = *(*int32)(unsafe.Add(a, uint32(f)+92))
		hV = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
		aK = cT
		cW = hV
		goto aP
	}
	aL = 128
	goto q
f:
	m.StepsLeft = b - 1
	Fn277(m, g+52)
	a = m.M
	b = m.StepsLeft
	goto aQ
d4:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if ih == 0 {
		goto d5
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+144))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if iI == 0 {
		goto Q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if iJ == 0 {
		goto Q
	}
	iK = *(*int32)(unsafe.Add(a, uint32(f)+92))
	m.StepsLeft = b - 1
	Fn1062(m, iK)
	a = m.M
	b = m.StepsLeft
Q:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	switch iL - 1 {
	case 0:
		goto d6
	default:
	case 2:
		goto d7
	}
o:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if iR == 0 {
		goto R
	}
	iS = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if iS == 0 {
		goto R
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = b - 1
	Fn1062(m, iT)
	a = m.M
	b = m.StepsLeft
R:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if iU != 1 {
		goto S
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if iV == 0 {
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
S:
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dj != 0 {
		goto d8
	}
d9:
	i0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if i0 != 0 {
		goto ea
	}
eb:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	if i1 == 0 {
		goto T
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if i2 == 0 {
		goto T
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+80))
	m.StepsLeft = b - 1
	Fn1062(m, i3)
	a = m.M
	b = m.StepsLeft
T:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if dn != 0 {
		goto ec
	}
ed:
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if i7 != 0 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		q = U
		goto a
	}
	aO = dc
	aP = U
	goto l
aR:
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = 23113452
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 25124408
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(cS)+4)) = uint8(ig)
	*(*int32)(unsafe.Add(a, uint32(cS))) = C
	m.G0 = g + 144
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if ii == 0 {
		goto U
	}
	ij = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if ij == 0 {
		goto U
	}
	ik = *(*int32)(unsafe.Add(a, uint32(f)+92))
	m.StepsLeft = b - 1
	Fn1062(m, ik)
	a = m.M
	b = m.StepsLeft
U:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	switch il - 1 {
	case 0:
		goto eg
	default:
	case 2:
		goto eh
	}
p:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if ir == 0 {
		goto V
	}
	is = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if is == 0 {
		goto V
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = b - 1
	Fn1062(m, it)
	a = m.M
	b = m.StepsLeft
V:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if iu != 1 {
		goto W
	}
	iv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if iv == 0 {
		goto W
	}
	iw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != 0 {
		goto ei
	}
ej:
	iA = *(*int32)(unsafe.Add(a, uint32(f)))
	if iA != 0 {
		goto ek
	}
el:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	if iB == 0 {
		goto X
	}
	iC = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if iC == 0 {
		goto X
	}
	iD = *(*int32)(unsafe.Add(a, uint32(f)+80))
	m.StepsLeft = b - 1
	Fn1062(m, iD)
	a = m.M
	b = m.StepsLeft
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if c9 != 0 {
		goto em
	}
en:
	iH = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if iH != 0 {
		goto eo
	}
ep:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	q = U
	goto a
Y:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto p
eh:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if cZ == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	V = c0 + 8
	c1 = cZ
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(V-4))))
	if io == 0 {
		goto Z
	}
	ip = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ip == 0 {
		goto Z
	}
	iq = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn1062(m, iq)
	a = m.M
	b = m.StepsLeft
Z:
	c2 = c1 - 1
	if c2 != 0 {
		V = V + 16
		c1 = c2
		goto eq
	}
	c3 = c0
	goto Y
eg:
	im = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if im == 0 {
		goto p
	}
	in = *(*int32)(unsafe.Add(a, uint32(f)+68))
	c3 = in
	goto Y
ei:
	W = c4 + 8
	c6 = c5
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(W-4))))
	if ix == 0 {
		goto aa
	}
	iy = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if iy == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn1062(m, iz)
	a = m.M
	b = m.StepsLeft
aa:
	c7 = c6 - 1
	if c7 != 0 {
		W = W + 16
		c6 = c7
		goto er
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto el
em:
	X = c8
	da = c9
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if iE == 0 {
		goto ab
	}
	iF = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if iF == 0 {
		goto ab
	}
	iG = *(*int32)(unsafe.Add(a, uint32(X+4)))
	m.StepsLeft = b - 1
	Fn1062(m, iG)
	a = m.M
	b = m.StepsLeft
ab:
	db = da - 1
	if db != 0 {
		X = X + 16
		da = db
		goto es
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto ep
ac:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto o
d7:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if dd == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+68))
	Y = de + 8
	df = dd
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(Y-4))))
	if iO == 0 {
		goto ad
	}
	iP = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if iP == 0 {
		goto ad
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn1062(m, iQ)
	a = m.M
	b = m.StepsLeft
ad:
	dg = df - 1
	if dg != 0 {
		Y = Y + 16
		df = dg
		goto et
	}
	dh = de
	goto ac
d6:
	iM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if iM == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(f)+68))
	dh = iN
	goto ac
d8:
	Z = di + 8
	dk = dj
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(Z-4))))
	if iX == 0 {
		goto ae
	}
	iY = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if iY == 0 {
		goto ae
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	Fn1062(m, iZ)
	a = m.M
	b = m.StepsLeft
ae:
	dl = dk - 1
	if dl != 0 {
		Z = Z + 16
		dk = dl
		goto eu
	}
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto eb
ec:
	aa = dm
	do = dn
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if i4 == 0 {
		goto af
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if i5 == 0 {
		goto af
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	m.StepsLeft = b - 1
	Fn1062(m, i6)
	a = m.M
	b = m.StepsLeft
af:
	dp = do - 1
	if dp != 0 {
		aa = aa + 16
		do = dp
		goto ev
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
	goto ef
ar:
	jd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+68))
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf+172)))
	if je != jg {
		goto j
	}
	goto as
ew:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto az
k:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if jm != 1 {
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if jn != 0 {
		goto g
	}
	if dt != 0 {
		goto ex
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = af
	jp = *(*int32)(unsafe.Add(a, uint32(p)+172))
	jq = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(jp) < uint32(jq) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto g
at:
	du = 1
	if uint32(du) < uint32(D) {
		goto k
	}
	jk = *(*int32)(unsafe.Add(a, uint32(p)+196))
	aR = du
	aS = jk + D
	goto au
av:
	aT = ab
	goto aw
ax:
	dw = aS
	goto ay
ex:
	m.StepsLeft = b - 1
	jo = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if jo == 0 {
		goto ew
	}
	goto ag
	goto ag
}
func Fn7720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, gQ, cw, gR, cx, gS, cy, n, L, cz, j, gT, gU, gV, ar int32
	var cA, gW, cB, cC, as, gX, gY, gZ, at, Q, au, cD, g0, av, aw, ax int32
	var cE, cF, cG, ay, cH, az, cI, w, k, cJ, cK, g1, x, R, cL, aA int32
	var cM, aB, cN, cO, cP, aC, cQ, aD, aE, cR, cS, aF, cT, S, cU, T int32
	var cV, aG, cW, cX, aH, cY, cZ, c0, aI, aJ, c1, c2, aK, c3, q, c4 int32
	var c5, d, aL, c6, c7, c8, U, c9, da, aM, V, o, g2, g3, db, r int32
	var dc, dd, aN, g4, aO, aP, aQ, de, df, dg, aR, dh, di, dj, dk, dl int32
	var g5, aS, aT, aU, dm, dn, aV, do, dp, dq, dr, aW, ds, aX, aY, aZ int32
	var dt, du, a0, dv, dw, dx, dy, g6, a1, a2, a3, dz, dA, dB, a4, dC int32
	var dD, dE, dF, dG, g, dH, dI, dJ, a5, a6, a7, dK, dL, dM, g7, a8 int32
	var N, a9, dN, W, dO, dP, ba, X, p, g8, g9, dQ, s, dR, dS, bb int32
	var ha, bc, bd, be, dT, dU, dV, bf, dW, dX, dY, dZ, d0, hb, bg, bh int32
	var bi, d1, d2, bj, d3, d4, d5, d6, bk, d7, bl, bm, bn, d8, d9, bo int32
	var ea, eb, ec, ed, hc, bp, bq, br, ee, ef, eg, bs, eh, ei, ej, ek int32
	var el, h, em, Y, Z, hd, he, hf, en, eo, ep, eq, er, aa, es, et int32
	var eu, bt, ev, ew, ex, bu, ey, ez, eA, bv, eB, hg, hh, hi, eC, eD int32
	var hj, hk, bw, eE, eF, eG, hl, eH, eI, eJ, eK, eL, ab, eM, eN, eO int32
	var bx, eP, eQ, eR, by, eS, eT, eU, bz, eV, hm, y, z, A, hn, ho int32
	var eW, hp, bA, eX, bB, hq, hr, t, eY, bC, hs, eZ, ht, u, e0, bD int32
	var hu, e1, e2, hv, e3, hw, e4, B, bE, bF, e5, hx, O, C, hy, e6 int32
	var e7, hz, e8, e, bG, e9, fa, fb, ac, fc, fd, bH, hA, fe, ff, fg int32
	var bI, bJ, bK, fh, fi, hB, bL, P, bM, fj, ad, fk, fl, bN, hC, fm int32
	var bO, hD, hE, fn, fo, fp, fq, fr, ae, fs, ft, fu, bP, fv, fw, fx int32
	var bQ, fy, fz, fA, bR, fB, hF, bS, hG, hH, fC, fD, hI, hJ, bT, fE int32
	var fF, fG, hK, fH, fI, fJ, fK, fL, af, fM, fN, fO, bU, fP, fQ, fR int32
	var bV, fS, fT, fU, bW, fV, hL, D, E, F, hM, fW, fX, hN, fY, hO int32
	var fZ, G, bX, ag, f0, hP, f1, H, f2, hQ, f3, hR, f4, f5, hS, f6 int32
	var f, ah, f7, bY, f8, bZ, f9, ga, b0, hT, gb, gc, b1, gd, b2, b3 int32
	var ge, gf, hU, b4, I, b5, b6, b7, gg, gh, b8, hV, gi, b9, hW, hX int32
	var gj, gk, ca, cb, gl, cc, gm, gn, gp, cd, gq, gr, gs, ce, gt, cf int32
	var cg, gu, hY, ch, hZ, h0, gv, gw, h1, h2, ci, gx, gy, gz, h3, gA int32
	var gB, cj, ck, gC, cl, gD, gE, gF, cm, gG, gH, gI, cn, gJ, co, cp int32
	var gK, h4, v, J, K, h5, gL, gM, i int32
	var h6, h7, h8, h9, gN, ia, ib, ic, cq, cr, id, ie, ai, aj, ig, ak int64
	var ih, gO, ii, ij, ik, cs, ct, il, im, al, am, in, an, io, gP, ip int64
	var iq, ir, cu, cv, is, it, ao, ap, iu, aq int64
	l = m.G0
	c = l + -64
	m.G0 = c
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gQ != 0 {
		i = 1
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cw != 0 {
		goto F
	}
	cy = 0
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	h6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h6&-256 + 286
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	m.StepsLeft = b - 1
	L = Fn10594(m, n, n, l+-40)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(L == n)|base.B2i32(n < cz) == n {
		goto H
	}
	if L == 0 {
		ar = cz
		goto I
	}
J:
	gT = *(*int32)(unsafe.Add(a, uint32(L)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	m.StepsLeft = b - 1
	m.T0[gU].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	gV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = gV
I:
	if ar <= 0 {
		goto K
	}
	if ar == 7 {
		goto L
	}
	cA = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 532, cA, 1)
	a = m.M
	b = m.StepsLeft
	i = cA
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
F:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cx = int32(4) << (uint(32-gR) % 32)
	if cx != 0 {
		goto M
	}
N:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = gS
	goto G
M:
	base.MemoryFill(m, cw, int32(0), cx)
	goto N
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if u == 0 {
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e0 != 0 {
		goto O
	}
	if u == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
j:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e2 != 0 {
		goto P
	}
	e4 = 0
Q:
	B = l0 + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bE
	ih = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ih&-256 + 286
	bF = bE
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[69])))
	m.StepsLeft = b - 1
	hx = Fn1018(m, e5)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	O = 0
	m.StepsLeft = b - 1
	C = Fn6707(m, l1, e5, hx, c+24)
	a = m.M
	b = m.StepsLeft
	if C == O {
		i = O
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(C)))
	e6 = 192
	if hy&e6 == e6 {
		goto S
	}
	e7 = 20
T:
	hz = *(*int32)(unsafe.Add(a, uint32(C+e7)))
	e8 = hz * -1640531527
	if uint32(e8) <= 1 {
		goto U
	}
	e = e8 & -2
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bG != 0 {
		goto W
	}
	if e != 0 {
		goto p
	}
e:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	i = O
	goto c
X:
	cC = l + -24
	m.StepsLeft = b - 1
	as = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, j, cC, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = as
	if as == 0 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < gX {
		goto d
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if gY != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto d
Z:
	h7 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(j))) = h7
	gW = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = gW
	h8 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = h9
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8589934591
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l + -20
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cB != 0 {
		goto X
	}
	goto q
H:
	m.StepsLeft = b - 1
	j = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l + -20
	goto q
L:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto c
Y:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gZ + 1
	at = as
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	au = -164
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	m.StepsLeft = b - 1
	g0 = Fn1018(m, cD)
	a = m.M
	b = m.StepsLeft
	if g0 == Q {
		goto ac
	}
ad:
	cI = au + 4
	if cI != 0 {
		au = cI
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	w = Fn6707(m, l1, at, Q, c)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto ae
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	cK = int32(uint32(cJ)>>10) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cK)
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cJ&64 != 0 {
		goto af
	}
	x = g1
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if cK != 0 {
		goto ah
	}
	if k == 0 {
		goto ai
	}
	S = 0
	if k != 1 {
		goto aj
	}
	c1 = S
	c2 = S
ak:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(x+c2<<1))))
	if uint32((aK-97)&65535) < 26 {
		goto al
	}
	c3 = aK
am:
	q = (c3&65535 ^ base.I32_rotl(c1, int32(5))) * -1640531527
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	c4 = -2
	c5 = q * -1640531527
	if uint32(c5) <= 1 {
		goto an
	}
	d = c5 & c4
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL != 0 {
		goto ap
	}
	if d != 0 {
		goto r
	}
k:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
ae:
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if t == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eY != 0 {
		goto aq
	}
	if t == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
s:
	i = 0
	goto c
ar:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ht + 1
	at = bB
	goto aa
l:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	hp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(hp)))
	if bA == eW {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if eX == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bB = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, bA, cC, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bB
	if bB == 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < hq {
		goto d
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if hr != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	av = 0
	if Q == av {
		az = av
		goto t
	}
	aw = at
	ax = cD
	cE = Q
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cF == cG {
		goto at
	}
	az = cF - cG
t:
	if az == 0 {
		goto l
	}
	goto ad
at:
	ay = 1
	cH = cE - ay
	if cH != 0 {
		aw = aw + ay
		ax = ax + ay
		cE = cH
		goto as
	}
	az = av
	goto t
af:
	x = w + 8
	goto ag
ah:
	if k == 0 {
		goto au
	}
	R = 0
	if k != 1 {
		goto av
	}
	cR = R
	cS = R
aw:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+cS))))
	if uint32((aF-97)&255) < 26 {
		goto ax
	}
	cT = aF
ay:
	q = (cT&255 ^ base.I32_rotl(cR, int32(5))) * -1640531527
	goto i
au:
	q = 0
	goto i
av:
	cL = R
	aA = R
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = x + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if uint32((aB-97)&255) < 26 {
		goto aA
	}
	cN = aB
aB:
	cO = 255
	cP = 5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	if uint32((aC-97)&cO) < 26 {
		goto aC
	}
	cQ = aC
aD:
	aD = (base.I32_rotl((cN&cO^base.I32_rotl(cL, cP))*-1640531527, cP) ^ cQ&255) * -1640531527
	aE = aA + 2
	if k&-2 != aE {
		cL = aD
		aA = aE
		goto az
	}
	if k&1 == 0 {
		q = aD
		goto i
	}
	cR = aD
	cS = aE
	goto aw
aA:
	cN = aB - 32
	goto aB
aC:
	cQ = aC - 32
	goto aD
ax:
	cT = aF - 32
	goto ay
ai:
	q = 0
	goto i
aj:
	cU = S
	T = x
	cV = S
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(T+2))))
	if uint32((aG-97)&65535) < 26 {
		goto aF
	}
	cW = aG
aG:
	cX = 65535
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32((aH-97)&cX) < 26 {
		goto aH
	}
	cY = aH
aI:
	cZ = 5
	c0 = -1640531527
	aI = (cW&cX ^ base.I32_rotl((cY&65535^base.I32_rotl(cU, cZ))*c0, cZ)) * c0
	aJ = cV + 2
	if k&-2 != aJ {
		cU = aI
		T = T + 4
		cV = aJ
		goto aE
	}
	if k&1 == 0 {
		q = aI
		goto i
	}
	c1 = aI
	c2 = aJ
	goto ak
aF:
	cW = aG - 32
	goto aG
aH:
	cY = aH - 32
	goto aI
al:
	c3 = aK - 32
	goto am
an:
	d = c4
	goto ao
u:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ho != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8589934591
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hn + 1
	goto u
aJ:
	hh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hh == 1 {
		goto aK
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bw = 32 - hk
	if uint32(eD+hj) < uint32(int32(uint32(int32(3)<<(uint(bw)%32))>>2)) {
		y = Z
		z = Y
		A = d
		goto f
	}
	eE = 2
	eF = int32(1) << (uint(bw) % 32)
	if uint32(eD) < uint32(int32(uint32(eF)>>(uint(eE)%32))) {
		goto aL
	}
	eG = eF
aM:
	m.StepsLeft = b - 1
	hl = Fn1135(m, l0, eG)
	a = m.M
	b = m.StepsLeft
	if hl == 2 {
		goto k
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	eI = 32 - eH
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = int32(uint32(d) >> (uint(eH) % 32))
	eL = 2
	ab = eJ + eK<<(uint(eL)%32)
	eM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(eM) < uint32(eL) {
		goto aN
	}
	eO = -1
	bx = 1
	eP = ab
	eQ = eM
	eR = eK
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ | by
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eT = int32(int64(eO<<(uint(eI)%32))^int64(eO)) & (bx + eR)
	eU = eT << 2
	bz = eS + eU
	eV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(by) < uint32(eV) {
		bx = bx + by
		eP = bz
		eQ = eV
		eR = eT
		goto aO
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = eS + int32(1)<<(uint(32-hm)%32)<<2 + eU
	z = bz
	A = d
	goto f
r:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	hf = Fn1135(m, l0, int32(1)<<(uint(32-he)%32))
	a = m.M
	b = m.StepsLeft
	if hf == 2 {
		goto k
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	eo = 32 - en
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eq = int32(uint32(d) >> (uint(en) % 32))
	er = 2
	aa = ep + eq<<(uint(er)%32)
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(es) < uint32(er) {
		goto aP
	}
	eu = -1
	bt = 1
	ev = aa
	ew = es
	ex = eq
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew | bu
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ez = int32(int64(eu<<(uint(eo)%32))^int64(eu)) & (bt + ex)
	eA = ez << 2
	bv = ey + eA
	eB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bu) < uint32(eB) {
		bt = bt + bu
		ev = bv
		ew = eB
		ex = ez
		goto aQ
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = ey + int32(1)<<(uint(32-hg)%32)<<2 + eA
	z = bv
	A = d
	goto f
m:
	Y = base.I32_wrap_i64(int64(uint64(ak) >> 32))
	Z = base.I32_wrap_i64(ak)
	if Z != 0 {
		goto aR
	}
aS:
	if d == 0 {
		goto k
	}
	if Z != 0 {
		goto aJ
	}
	goto r
ap:
	gN = *(*int64)(unsafe.Add(a, uint32(l0)))
	c6 = base.I32_wrap_i64(gN) & 255
	c7 = int32(uint32(d) >> (uint(c6) % 32))
	c8 = 2
	U = aL + c7<<(uint(c8)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	c9 = 32 - c6
	da = U + int32(1)<<(uint(c9)%32)<<(uint(c8)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = da
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if aM == 0 {
		goto aT
	}
	if aM&-2 != d {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(da)))
	o = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != g2 {
		g = 0
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	if db&64 != 0 {
		goto aU
	}
	r = g3
aV:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if db&1024 != 0 {
		goto aW
	}
	aW = 1
	if dc&aW != 0 {
		goto aX
	}
	if o == 0 {
		g = aW
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = r
	a2 = g6
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if uint32((a3-97)&65535) < 26 {
		goto aZ
	}
	dz = a3
a0:
	dA = 65535
	dB = dz & dA
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if uint32((a4-97)&dA) < 26 {
		goto a1
	}
	dC = a4
a2:
	dD = dC & 65535
	dE = base.B2i32(dB == dD)
	if dD != dB {
		g = dE
		goto a
	}
	dF = 2
	dG = a1 + dF
	if uint32(dG) < uint32(r+o<<1) {
		a1 = dG
		a2 = a2 + dF
		goto aY
	}
	g = dE
a:
	if g == 0 {
		goto v
	}
	ib = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ak = ib
	goto m
aT:
	ia = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ak = ia
	goto m
v:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(dH)
	dI = -1
	ic = *(*int64)(unsafe.Add(a, uint32(c)+48))
	dJ = U
	a5 = 1
	a6 = aL
	a7 = aM
	dK = c7
	dL = dH
	cq = gN
	cr = ic
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = l + -16
	if dL != 0 {
		a8 = dM
		N = a6
		ai = cq
		aj = cr
		a9 = 1
		goto w
	}
	if a7 == 1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a7 | 1
	ie = *(*int64)(unsafe.Add(a, uint32(l0)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = l + -8
	N = g7
	ai = ie
	aj = cr
	a9 = 0
w:
	dN = (a5 + dK) & int32(int64(dI<<(uint(c9)%32))^int64(dI))
	W = N + dN<<2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	if N != 0 {
		goto a5
	}
	dO = 0
a6:
	dP = W + dO<<2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dP
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if ba != 0 {
		goto a7
	}
	em = a8
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aj
	ig = *(*int64)(unsafe.Add(a, uint32(em)))
	ak = ig
	goto m
aU:
	r = V + 8
	goto aV
aW:
	dd = r + o
	aN = 1
	if dc&aN != 0 {
		goto a9
	}
	if o == 0 {
		g = aN
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = r
	aT = g5
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if uint32((aU-97)&65535) < 26 {
		goto bb
	}
	dm = aU
bc:
	dn = dm & 65535
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if uint32((aV-97)&255) < 26 {
		goto bd
	}
	do = aV
be:
	dp = do & 255
	dq = base.B2i32(dn == dp)
	if dp != dn {
		g = dq
		goto a
	}
	dr = aS + 1
	if uint32(dr) < uint32(dd) {
		aS = dr
		aT = aT + 2
		goto ba
	}
	g = dq
	goto a
a9:
	if o == 0 {
		g = aN
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = r
	aP = g4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((aQ-97)&255) < 26 {
		goto bg
	}
	de = aQ
bh:
	df = 255
	dg = de & df
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32((aR-97)&df) < 26 {
		goto bi
	}
	dh = aR
bj:
	di = dh & 255
	dj = base.B2i32(dg == di)
	if di != dg {
		g = dj
		goto a
	}
	dk = 1
	dl = aO + dk
	if uint32(dl) < uint32(dd) {
		aO = dl
		aP = aP + dk
		goto bf
	}
	g = dj
	goto a
bg:
	de = aQ - 32
	goto bh
bi:
	dh = aR - 32
	goto bj
bb:
	dm = aU - 32
	goto bc
bd:
	do = aV - 32
	goto be
aX:
	if o == 0 {
		g = aW
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = r
	aY = ds
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if uint32((aZ-97)&65535) < 26 {
		goto bl
	}
	dt = aZ
bm:
	du = dt & 65535
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if uint32((a0-97)&255) < 26 {
		goto bn
	}
	dv = a0
bo:
	dw = dv & 255
	dx = base.B2i32(du == dw)
	if dw != du {
		g = dx
		goto a
	}
	dy = aY + 1
	if uint32(dy) < uint32(ds+o) {
		aX = aX + 2
		aY = dy
		goto bk
	}
	g = dx
	goto a
bl:
	dt = aZ - 32
	goto bm
bn:
	dv = a0 - 32
	goto bo
aZ:
	dz = a3 - 32
	goto a0
a1:
	dC = a4 - 32
	goto a2
a4:
	id = *(*int64)(unsafe.Add(a, uint32(c)+56))
	a8 = dM
	N = a6
	ai = cq
	aj = id
	a9 = 1
	goto w
a5:
	dO = int32(1) << (uint(32-base.I32_wrap_i64(ai)&255) % 32)
	goto a6
x:
	dJ = W
	a5 = a5 + 1
	a6 = N
	a7 = ba
	dK = dN
	dL = a9
	cq = ai
	cr = aj
	goto a3
a7:
	if ba&-2 != d {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(dP)))
	p = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != g8 {
		h = 0
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if dQ&64 != 0 {
		goto bp
	}
	s = g9
bq:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dQ&1024 != 0 {
		goto br
	}
	bk = 1
	if dR&bk != 0 {
		goto bs
	}
	if p == 0 {
		h = bk
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = s
	bq = hc
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if uint32((br-97)&65535) < 26 {
		goto bu
	}
	ee = br
bv:
	ef = 65535
	eg = ee & ef
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32((bs-97)&ef) < 26 {
		goto bw
	}
	eh = bs
bx:
	ei = eh & 65535
	ej = base.B2i32(eg == ei)
	if ei != eg {
		h = ej
		goto b
	}
	ek = 2
	el = bp + ek
	if uint32(el) < uint32(s+p<<1) {
		bp = el
		bq = bq + ek
		goto bt
	}
	h = ej
b:
	if h == 0 {
		goto x
	}
	em = l + -8
	goto a8
bp:
	s = X + 8
	goto bq
br:
	dS = s + p
	bb = 1
	if dR&bb != 0 {
		goto by
	}
	if p == 0 {
		h = bb
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = s
	bh = hb
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if uint32((bi-97)&65535) < 26 {
		goto bA
	}
	d1 = bi
bB:
	d2 = d1 & 65535
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if uint32((bj-97)&255) < 26 {
		goto bC
	}
	d3 = bj
bD:
	d4 = d3 & 255
	d5 = base.B2i32(d2 == d4)
	if d4 != d2 {
		h = d5
		goto b
	}
	d6 = bg + 1
	if uint32(d6) < uint32(dS) {
		bg = d6
		bh = bh + 2
		goto bz
	}
	h = d5
	goto b
by:
	if p == 0 {
		h = bb
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = s
	bd = ha
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if uint32((be-97)&255) < 26 {
		goto bF
	}
	dT = be
bG:
	dU = 255
	dV = dT & dU
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32((bf-97)&dU) < 26 {
		goto bH
	}
	dW = bf
bI:
	dX = dW & 255
	dY = base.B2i32(dV == dX)
	if dX != dV {
		h = dY
		goto b
	}
	dZ = 1
	d0 = bc + dZ
	if uint32(d0) < uint32(dS) {
		bc = d0
		bd = bd + dZ
		goto bE
	}
	h = dY
	goto b
bF:
	dT = be - 32
	goto bG
bH:
	dW = bf - 32
	goto bI
bA:
	d1 = bi - 32
	goto bB
bC:
	d3 = bj - 32
	goto bD
bs:
	if p == 0 {
		h = bk
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = s
	bm = d7
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if uint32((bn-97)&65535) < 26 {
		goto bK
	}
	d8 = bn
bL:
	d9 = d8 & 65535
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if uint32((bo-97)&255) < 26 {
		goto bM
	}
	ea = bo
bN:
	eb = ea & 255
	ec = base.B2i32(d9 == eb)
	if eb != d9 {
		h = ec
		goto b
	}
	ed = bm + 1
	if uint32(ed) < uint32(d7+p) {
		bl = bl + 2
		bm = ed
		goto bJ
	}
	h = ec
	goto b
bK:
	d8 = bn - 32
	goto bL
bM:
	ea = bo - 32
	goto bN
bu:
	ee = br - 32
	goto bv
bw:
	eh = bs - 32
	goto bx
aR:
	hd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1 < uint32(hd) {
		goto u
	}
	goto aS
aP:
	if ep != 0 {
		goto bO
	}
	et = 0
bP:
	y = aa + et<<2
	z = aa
	A = d
	goto f
bO:
	et = int32(1) << (uint(eo) % 32)
	goto bP
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hi - eC
	y = Z
	z = Y
	A = d | eC
	goto f
aL:
	eG = eE << (uint(bw) % 32)
	goto aM
aN:
	if eJ != 0 {
		goto bQ
	}
	eN = 0
bR:
	y = ab + eN<<2
	z = ab
	A = d
	goto f
bQ:
	eN = int32(1) << (uint(eI) % 32)
	goto bR
aq:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(bC == 0)|base.B2i32(bC == 25542640) != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eZ = hs
bT:
	m.StepsLeft = b - 1
	m.T0[eZ].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto c
bS:
	eZ = eY
	goto bT
O:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(bD == 0)|base.B2i32(bD == 25542640) != 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	hu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e1 = hu
bV:
	m.StepsLeft = b - 1
	m.T0[e1].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	goto j
bU:
	e1 = e0
	goto bV
P:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e3 = int32(4) << (uint(32-hv) % 32)
	if e3 != 0 {
		goto bW
	}
bX:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e4 = hw
	goto Q
bW:
	base.MemoryFill(m, e2, int32(0), e3)
	goto bX
bY:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if fX != 0 {
		goto bZ
	}
	fZ = 0
b0:
	G = l0 + 48
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, fZ)
	a = m.M
	b = m.StepsLeft
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bX
	io = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = io&-256 + 286
	ag = bX
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	m.StepsLeft = b - 1
	hP = Fn1018(m, f0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	f1 = c + 24
	m.StepsLeft = b - 1
	H = Fn6707(m, l1, f0, hP, f1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		i = O
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76])))
	m.StepsLeft = b - 1
	hQ = Fn1018(m, f2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	f3 = Fn6707(m, l1, f2, hQ, f1)
	a = m.M
	b = m.StepsLeft
	if f3 == 0 {
		i = O
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(H)))
	f4 = 192
	if hR&f4 == f4 {
		goto b2
	}
	f5 = 20
b3:
	hS = *(*int32)(unsafe.Add(a, uint32(H+f5)))
	f6 = hS * -1640531527
	if uint32(f6) <= 1 {
		goto b4
	}
	f = f6 & -2
b5:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ah != 0 {
		goto b6
	}
	if f != 0 {
		goto y
	}
	goto e
S:
	e7 = 28
	goto T
U:
	e = -2
	goto V
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hM + 1
	fW = bF + 4
	if fW != 80 {
		bF = fW
		goto R
	}
	goto bY
b7:
	bS = base.I32_wrap_i64(int64(uint64(an) >> 32))
	hG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hG == 1 {
		goto b8
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	bT = 32 - hJ
	if uint32(fD+hI) < uint32(int32(uint32(int32(3)<<(uint(bT)%32))>>2)) {
		D = bO
		E = bS
		F = e
		goto g
	}
	fE = 2
	fF = int32(1) << (uint(bT) % 32)
	if uint32(fD) < uint32(int32(uint32(fF)>>(uint(fE)%32))) {
		goto b9
	}
	fG = fF
ca:
	m.StepsLeft = b - 1
	hK = Fn1135(m, B, fG)
	a = m.M
	b = m.StepsLeft
	if hK == 2 {
		goto e
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	fI = 32 - fH
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fK = int32(uint32(e) >> (uint(fH) % 32))
	fL = 2
	af = fJ + fK<<(uint(fL)%32)
	fM = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(fM) < uint32(fL) {
		goto cb
	}
	fO = -1
	bU = 1
	fP = af
	fQ = fM
	fR = fK
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ | bV
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fT = int32(int64(fO<<(uint(fI)%32))^int64(fO)) & (bU + fR)
	fU = fT << 2
	bW = fS + fU
	fV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(bV) < uint32(fV) {
		bU = bU + bV
		fP = bW
		fQ = fV
		fR = fT
		goto cc
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = fS + int32(1)<<(uint(32-hL)%32)<<2 + fU
	E = bW
	F = e
	goto g
p:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	m.StepsLeft = b - 1
	hE = Fn1135(m, B, int32(1)<<(uint(32-hD)%32))
	a = m.M
	b = m.StepsLeft
	if hE == 2 {
		goto e
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	fo = 32 - fn
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fq = int32(uint32(e) >> (uint(fn) % 32))
	fr = 2
	ae = fp + fq<<(uint(fr)%32)
	fs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(fs) < uint32(fr) {
		goto cd
	}
	fu = -1
	bP = 1
	fv = ae
	fw = fs
	fx = fq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw | bQ
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fz = int32(int64(fu<<(uint(fo)%32))^int64(fu)) & (bP + fx)
	fA = fz << 2
	bR = fy + fA
	fB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(bQ) < uint32(fB) {
		bP = bP + bQ
		fv = bR
		fw = fB
		fx = fz
		goto ce
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = fy + int32(1)<<(uint(32-hF)%32)<<2 + fA
	E = bR
	F = e
	goto g
n:
	if e == 0 {
		goto e
	}
	bO = base.I32_wrap_i64(an)
	if bO != 0 {
		goto b7
	}
	goto p
W:
	gO = *(*int64)(unsafe.Add(a, uint32(B)))
	e9 = base.I32_wrap_i64(gO) & 255
	fa = int32(uint32(e) >> (uint(e9) % 32))
	fb = 2
	ac = bG + fa<<(uint(fb)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	fc = 32 - e9
	fd = ac + int32(1)<<(uint(fc)%32)<<(uint(fb)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fd
	bH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bH == 0 {
		goto cf
	}
	if bH&-2 != e {
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(fd)))
	if hA != C {
		goto z
	}
	ij = *(*int64)(unsafe.Add(a, uint32(c)+24))
	an = ij
	goto n
cf:
	ii = *(*int64)(unsafe.Add(a, uint32(c)+24))
	an = ii
	goto n
z:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fe)
	ff = -1
	ik = *(*int64)(unsafe.Add(a, uint32(c)))
	fg = ac
	bI = 1
	bJ = bG
	bK = bH
	fh = fa
	fi = fe
	cs = gO
	ct = ik
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fi != 0 {
		bL = c
		P = bJ
		al = cs
		am = ct
		bM = 1
		goto A
	}
	if bK == 1 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = bK | 1
	im = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = c + 24
	P = hB
	al = im
	am = ct
	bM = 0
A:
	fj = (bI + fh) & int32(int64(ff<<(uint(fc)%32))^int64(ff))
	ad = P + fj<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	if P != 0 {
		goto ci
	}
	fk = 0
cj:
	fl = ad + fk<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fl
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bN != 0 {
		goto ck
	}
	fm = bL
cl:
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	in = *(*int64)(unsafe.Add(a, uint32(fm)))
	an = in
	goto n
ch:
	il = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bL = c
	P = bJ
	al = cs
	am = il
	bM = 1
	goto A
ci:
	fk = int32(1) << (uint(32-base.I32_wrap_i64(al)&255) % 32)
	goto cj
B:
	fg = ad
	bI = bI + 1
	bJ = P
	bK = bN
	fh = fj
	fi = bM
	cs = al
	ct = am
	goto cg
ck:
	if bN&-2 != e {
		goto B
	}
	hC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if hC != C {
		goto B
	}
	fm = c + 24
	goto cl
cd:
	if fp != 0 {
		goto cm
	}
	ft = 0
cn:
	D = ae + ft<<2
	E = ae
	F = e
	goto g
cm:
	ft = int32(1) << (uint(fo) % 32)
	goto cn
b8:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hH - fC
	D = bO
	E = bS
	F = e | fC
	goto g
b9:
	fG = fE << (uint(bT) % 32)
	goto ca
cb:
	if fJ != 0 {
		goto co
	}
	fN = 0
cp:
	D = af + fN<<2
	E = af
	F = e
	goto g
co:
	fN = int32(1) << (uint(fI) % 32)
	goto cp
bZ:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	fY = int32(4) << (uint(32-hN) % 32)
	if fY != 0 {
		goto cq
	}
cr:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fZ = hO
	goto b0
cq:
	base.MemoryFill(m, fX, int32(0), fY)
	goto cr
cs:
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(gM)
	i = gM
	goto c
b2:
	f5 = 28
	goto b3
b4:
	f = -2
	goto b5
h:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h5 + 1
	gL = ag + 8
	if gL != 376 {
		ag = gL
		goto b1
	}
	goto cs
ct:
	ch = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	hZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if hZ == 1 {
		goto cu
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	ci = 32 - h2
	if uint32(gw+h1) < uint32(int32(uint32(int32(3)<<(uint(ci)%32))>>2)) {
		v = b9
		J = ch
		K = f
		goto h
	}
	gx = 2
	gy = int32(1) << (uint(ci) % 32)
	if uint32(gw) < uint32(int32(uint32(gy)>>(uint(gx)%32))) {
		goto cv
	}
	gz = gy
cw:
	m.StepsLeft = b - 1
	h3 = Fn2608(m, G, gz)
	a = m.M
	b = m.StepsLeft
	if h3 == 2 {
		goto e
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	gB = 32 - gA
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ck = int32(uint32(f) >> (uint(gA) % 32))
	gC = 2
	cl = cj + ck<<(uint(gC)%32)
	gD = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(gD) < uint32(gC) {
		goto cx
	}
	gF = -1
	cm = 1
	gG = cl
	gH = gD
	gI = ck
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH | cn
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	co = int32(int64(gF<<(uint(gB)%32))^int64(gF)) & (cm + gI)
	cp = gJ + co<<2
	gK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if uint32(cn) < uint32(gK) {
		cm = cm + cn
		gG = cp
		gH = gK
		gI = co
		goto cy
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	v = gJ + int32(1)<<(uint(32-h4)%32)<<2 + co<<3
	J = cp
	K = f
	goto h
y:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = b - 1
	hX = Fn2608(m, G, int32(1)<<(uint(32-hW)%32))
	a = m.M
	b = m.StepsLeft
	if hX == 2 {
		goto e
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	gk = 32 - gj
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = int32(uint32(f) >> (uint(gj) % 32))
	gl = 2
	cc = ca + cb<<(uint(gl)%32)
	gm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if uint32(gm) < uint32(gl) {
		goto cz
	}
	gp = -1
	cd = 1
	gq = cc
	gr = gm
	gs = cb
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr | ce
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cf = int32(int64(gp<<(uint(gk)%32))^int64(gp)) & (cd + gs)
	cg = gt + cf<<2
	gu = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(ce) < uint32(gu) {
		cd = cd + ce
		gq = cg
		gr = gu
		gs = cf
		goto cA
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	v = gt + int32(1)<<(uint(32-hY)%32)<<2 + cf<<3
	J = cg
	K = f
	goto h
o:
	if f == 0 {
		goto e
	}
	b9 = base.I32_wrap_i64(aq)
	if b9 != 0 {
		goto ct
	}
	goto y
b6:
	gP = *(*int64)(unsafe.Add(a, uint32(G)))
	f7 = base.I32_wrap_i64(gP) & 255
	bY = int32(uint32(f) >> (uint(f7) % 32))
	f8 = 2
	bZ = ah + bY<<(uint(f8)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bZ
	f9 = 32 - f7
	ga = ah + int32(1)<<(uint(f9)%32)<<(uint(f8)%32) + bY<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ga
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == 0 {
		goto cB
	}
	if b0&-2 != f {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ga)))
	if hT != H {
		goto C
	}
	iq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aq = iq
	goto o
cB:
	ip = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aq = ip
	goto o
C:
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gb)
	gc = -1
	ir = *(*int64)(unsafe.Add(a, uint32(c)))
	b1 = ah
	gd = bY
	b2 = b0
	b3 = 1
	ge = bZ
	gf = gb
	cu = gP
	cv = ir
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf != 0 {
		b4 = c
		I = b1
		ao = cu
		ap = cv
		b5 = 1
		goto D
	}
	if b2 == 1 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = b2 | 1
	it = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = c + 24
	I = hU
	ao = it
	ap = cv
	b5 = 0
D:
	b6 = (gd + b3) & int32(int64(gc<<(uint(f9)%32))^int64(gc))
	b7 = I + b6<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b7
	if I != 0 {
		goto cE
	}
	gg = 0
cF:
	gh = I + gg<<2 + b6<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gh
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto cG
	}
	gi = b4
cH:
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	iu = *(*int64)(unsafe.Add(a, uint32(gi)))
	aq = iu
	goto o
cD:
	is = *(*int64)(unsafe.Add(a, uint32(c)+24))
	b4 = c
	I = b1
	ao = cu
	ap = is
	b5 = 1
	goto D
cE:
	gg = int32(1) << (uint(32-base.I32_wrap_i64(ao)&255) % 32)
	goto cF
E:
	b1 = I
	gd = b6
	b2 = b8
	b3 = b3 + 1
	ge = b7
	gf = b5
	cu = ao
	cv = ap
	goto cC
cG:
	if b8&-2 != f {
		goto E
	}
	hV = *(*int32)(unsafe.Add(a, uint32(gh)))
	if hV != H {
		goto E
	}
	gi = c + 24
	goto cH
cz:
	if ca != 0 {
		goto cI
	}
	gn = 0
cJ:
	v = ca + gn<<2 + cb<<3
	J = cc
	K = f
	goto h
cI:
	gn = int32(1) << (uint(gk) % 32)
	goto cJ
cu:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h0 - gv
	v = b9
	J = ch
	K = f | gv
	goto h
cv:
	gz = gx << (uint(ci) % 32)
	goto cw
cx:
	if cj != 0 {
		goto cK
	}
	gE = 0
cL:
	v = cj + gE<<2 + ck<<3
	J = cl
	K = f
	goto h
cK:
	gE = int32(1) << (uint(gB) % 32)
	goto cL
}
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, o, e, cJ, aR, cK, ak, al, cL, cM, cN, cO, P, am, an, cP int32
	var cQ, b, Q, cR, cS, ao, aS, aT, F, cT, aU, G, h, v, cU, cV int32
	var R, aV, H, aW, aX, aY, aZ, w, a0, S, cW, ap, l, p, cX, f int32
	var a1, cY, x, I, y, a2, cZ, T, a3, a4, c0, a5, c1, J, K, U int32
	var c2, c3, a6, V, a7, c4, a8, aq, a9, ba, ar, bb, c5, bc, as, bd int32
	var c6, be, bf, at, c7, c8, bg, bh, W, au, bi, bj, av, bk, bl, bm int32
	var c9, bn, bo, X, bp, Y, bq, br, bs, z, da, db, Z, bt, aw, aa int32
	var bu, bv, bw, bx, A, by, ab, dc, ax, n, q, dd, g, bz, de, r int32
	var ac, B, df, bA, dg, bB, ay, bC, bD, bE, dh, bF, di, L, N, ad int32
	var dj, dk, bG, ae, bH, dl, bI, bJ, bK, bL, az, bM, dm, bN, aA, bO int32
	var dn, bP, bQ, aB, do, dp, bR, bS, af, aC, bT, bU, aD, bV, bW, bX int32
	var dq, bY, bZ, ag, b0, ah, b1, b2, b3, aE, aF, aG, aH, b4, i, j int32
	var k, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aI, dr, d, aJ int32
	var O, cg, ds, ch, dt, du, aK, ci, dv, cj, ck, cl, C, cm, dw, cn int32
	var dx, dy, aL, dz, dA, dB, dC, dD, ai, dE, dF, aM, co, cp, cq, dG int32
	var dH, dI, cr, cs, ct, dJ, dK, aj int32
	var aN, cu, dL, aO, s, cv, dM, dN, dO, aP, cw, cx, cy, cz, cA, t int64
	var cB, dP, dQ, dR, aQ, cC, cD, cE, cF, cG, cH, cI, dS, dT, D, E int64
	u = 0
	o = m.G0
	e = o + -64
	m.G0 = e
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aN&-4294967296 == -498216206336 {
		goto B
	}
	aO = aN
C:
	if aO&-4294967296 != -489626271744 {
		goto D
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+32)) = uint32(aO)
	an = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + -40
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cP
	cQ = m.G0
	b = cQ - 512
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(o+-32)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cR&16 != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	ao = Fn5955(m, Q, l0)
	a = m.M
	c = m.StepsLeft
	aS = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	if ao != 0 {
		F = ao
		goto k
	}
	aM = 0
	co = aS
	cp = aT
F:
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	m.G0 = b + 512
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aM
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + -12
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cq
	if aM == 0 {
		goto G
	}
	m.StepsLeft = c - 1
	dG = Fn7777(m, l0, o+-4, l2)
	a = m.M
	c = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cr = dH
	cs = dI
	ct = dG
H:
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	aj = ct
b:
	m.G0 = e - -64
	m.StepsLeft = c
	return aj & 1
B:
	*(*uint32)(unsafe.Add(a, uint32(e)+60)) = uint32(aN)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l0 + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + -12
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cJ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aR
	m.StepsLeft = c - 1
	cK = Fn7779(m, l0, o+-4, o+-24)
	a = m.M
	c = m.StepsLeft
	if cK == 0 {
		goto I
	}
	cu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if cu&-4294967296 == -523986010112 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = cu
	ak = u
	al = 1
l:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25524824
	cL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if ak == 0 {
		aj = al
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	aO = dL
	goto C
I:
	ak = u
	al = 0
	goto l
J:
	ak = 1
	al = aR
	goto l
D:
	P = 0
	m.StepsLeft = c - 1
	am = Fn6416(m, l0, P, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if am == P {
		aj = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, e, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	aj = P
	goto b
k:
	cT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if aU&64 != 0 {
		goto K
	}
	G = cT
L:
	h = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aU&1024 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	if G != 0 {
		goto N
	}
	z = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	switch h {
	case 0:
		goto m
	case 1:
		goto c
	default:
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if 25 < uint32((da&65503-65)&65535) {
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if 25 < uint32((db&65503-65)&65535) {
		goto c
	}
	Z = u
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bt = h - Z
	aw = z + Z<<1
	aa = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bv = 65535
	if base.B2i32(10 <= uint32((bu-48)&bv))&base.B2i32(25 < uint32((bu&-33-65)&bv)) != 0 {
		goto R
	}
	bw = aa + 1
	if bt != bw {
		aw = aw + 2
		aa = bw
		goto Q
	}
	bx = bt
	A = h
S:
	by = 791
	if bx == 0 {
		aE = by
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	ab = A + 1
	if uint32(h) < uint32(ab) {
		goto o
	}
	if uint32(h) <= uint32(A) {
		goto T
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(z+A<<1))))
	if dc != 45 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	if uint32(ab) < uint32(h) {
		Z = ab
		goto P
	}
	aE = by
n:
	aF = 0
	base.MemoryFill(m, b+16, aF, int32(84))
	i = aF
	j = aE
	k = aF
a:
	if j != 0 {
		goto U
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	dS = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = dT
	b5 = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(b6) <= uint32(b5) {
		goto V
	}
	b7 = b6
W:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b7
	b8 = base.I32_wrap_i64(cH)
	if b8 == 60 {
		goto X
	}
	b9 = b8
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b9
	ca = 0
	cb = base.I32_wrap_i64(cI)
	if cb != 2147483647 {
		goto Z
	}
	cc = ca
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cc
	cd = 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if uint32(ce) <= uint32(cd) {
		goto ab
	}
	cf = ce
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cf
	aI = b + 408
	dr = m.G0
	d = dr - 96
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if 12 <= uint32(aJ-1) {
		goto ad
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(aI)))
	dv = base.I32_rem_s(ci, int32(100))
	if dv != 0 {
		goto ae
	}
	cj = 15
af:
	if cj&ci != 0 {
		goto ag
	}
	ck = 25534637
ah:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+ck))))
	if base.B2i32(0 < aK)&base.B2i32(aK <= cl) != 0 {
		aL = 1
		goto p
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = C
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = E
	cm = d + 80
	m.StepsLeft = c - 1
	dw = Fn622(m, cm, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = E
	cn = d - -64
	m.StepsLeft = c - 1
	dx = Fn622(m, cn, cl)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = E
	m.StepsLeft = c - 1
	dy = Fn1788(m, d+32, base.F64_convert_i32_s(aK), C)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cm
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d)
	a = m.M
	c = m.StepsLeft
	aL = C
p:
	m.G0 = d + 96
	if aL == 0 {
		ai = ca
		goto d
	}
	if i == 0 {
		goto ai
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	dD = Fn5972(m, l0, dC, k, i, 0)
	a = m.M
	c = m.StepsLeft
	ai = dD
d:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aM = ai
	co = dE
	cp = dF
	goto F
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 24
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	F = Q
	goto k
K:
	G = F + 8
	goto L
m:
	b4 = 0
	base.MemoryFill(m, b+16, b4, int32(84))
	i = b4
	j = 806
	k = u
	goto a
e:
	aH = 0
	base.MemoryFill(m, b+16, aH, int32(84))
	i = aH
	j = aG
	k = aH
	goto a
T:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	if G != 0 {
		goto ak
	}
	v = 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	switch h {
	case 0:
		goto m
	case 1:
		goto f
	default:
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 25 < uint32((cU&223-65)&255) {
		goto f
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 25 < uint32((cV&223-65)&255) {
		goto f
	}
	R = u
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = h - R
	H = 0
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(H+(R+v)))))
	aX = 255
	if base.B2i32(10 <= uint32((aW-48)&aX))&base.B2i32(25 < uint32((aW&-33-65)&aX)) != 0 {
		goto ao
	}
	aY = H + 1
	if aV != aY {
		H = aY
		goto an
	}
	aZ = aV
	w = h
ap:
	a0 = 791
	if aZ == 0 {
		aG = a0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	S = w + 1
	if uint32(h) < uint32(S) {
		goto q
	}
	if uint32(h) <= uint32(w) {
		goto aj
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	if cW != 45 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if uint32(S) < uint32(h) {
		R = S
		goto am
	}
	aG = a0
	goto e
ak:
	v = G
	goto al
f:
	l = b + 408
	p = b + 112
	cX = m.G0
	f = cX - 208
	m.G0 = f
	m.StepsLeft = c - 1
	Fn8274(m, f+24, p, 0)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if a1 != 0 {
		goto aq
	}
	base.MemoryCopy(m, f+124, f+24, int32(84))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+116))
	cv = *(*int64)(unsafe.Add(a, uint32(f)+108))
	x = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(y) < uint32(I) {
		J = x
		K = y
		U = I
		goto g
	}
	if uint32(y) <= uint32(x) {
		goto ar
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2+x))))
	if cZ != 91 {
		J = x
		K = y
		U = I
		goto g
	}
	T = I
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if T != y {
		goto at
	}
au:
	m.StepsLeft = c - 1
	Fn8275(m, f+24, p)
	a = m.M
	c = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if a4 != 0 {
		goto av
	}
	dM = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = dN
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = c0
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	J = a5
	K = c1
	U = a5 + 1
g:
	if uint32(K) < uint32(U) {
		aP = cv
		goto r
	}
	if uint32(K) <= uint32(J) {
		goto aw
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+J))))
	if c3 != 91 {
		aP = cv
		goto r
	}
	m.StepsLeft = c - 1
	Fn8276(m, f+24, p)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if a6 != 0 {
		goto ax
	}
	dO = *(*int64)(unsafe.Add(a, uint32(f)+24))
	aP = dO
r:
	base.MemoryCopy(m, l, f+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = cY
	*(*int64)(unsafe.Add(a, uint32(l)+84)) = aP
h:
	m.G0 = f + 208
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if a7 != 0 {
		a8 = a7
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V != c4 {
		a8 = 783
		goto s
	}
	base.MemoryCopy(m, b+16, l, int32(84))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+492))
	i = base.I32_wrap_i64(int64(uint64(cw) >> 32))
	j = 0
	k = base.I32_wrap_i64(cw)
	goto a
ay:
	if h != w {
		aG = 783
		goto e
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ap)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	i = h
	j = ap
	k = ap
	goto a
ao:
	aZ = H
	w = H + R
	goto ap
q:
	goto ay
aw:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = a1
	goto h
ax:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = a6
	goto h
av:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = a4
	goto h
at:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(T+a2))))
	if a3 == 61 {
		J = x
		K = y
		U = I
		goto g
	}
	if a3 != 93 {
		T = T + 1
		goto as
	}
	goto au
s:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	a9 = b + 308
	m.StepsLeft = c - 1
	Fn8247(m, a9, b+112)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if ba == aq {
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c5 == bb {
		goto aA
	}
	bc = b + 408
	m.StepsLeft = c - 1
	Fn8259(m, bc, b+112)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bd != 0 {
		be = bd
		goto t
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as != c6 {
		be = 783
		goto t
	}
	base.MemoryCopy(m, b+124, bc, int32(84))
aB:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+492))
	base.MemoryCopy(m, b+16, b+124, int32(84))
	i = base.I32_wrap_i64(int64(uint64(cy) >> 32))
	j = 0
	k = base.I32_wrap_i64(cy)
	goto a
az:
	base.MemoryCopy(m, b+16, a9, int32(84))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+392))
	i = base.I32_wrap_i64(int64(uint64(cx) >> 32))
	j = 0
	k = base.I32_wrap_i64(cx)
	goto a
u:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	bi = b + 408
	m.StepsLeft = c - 1
	Fn8261(m, bi, b+112)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bj == au {
		goto aC
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = b + 208
	m.StepsLeft = c - 1
	Fn8262(m, bl, b+112)
	a = m.M
	c = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bm == bk {
		goto aD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bn = 0
	base.MemoryFill(m, b+16, bn, int32(84))
	if uint32(ar) < uint32(V) {
		goto aE
	}
	bo = ba
aF:
	if uint32(V) < uint32(ar) {
		goto aG
	}
	X = V
aH:
	if uint32(W) < uint32(X) {
		goto aI
	}
	bp = bh
aJ:
	if uint32(X) < uint32(W) {
		goto aK
	}
	Y = X
aL:
	if uint32(av) < uint32(Y) {
		goto aM
	}
	bq = bj
aN:
	if uint32(Y) < uint32(av) {
		goto aO
	}
	br = Y
aP:
	if uint32(c9) < uint32(br) {
		goto aQ
	}
	bs = bm
aR:
	i = 0
	j = bs
	k = bn
	goto a
aA:
	bh = 806
	W = aq
	goto u
v:
	if uint32(as) < uint32(at) {
		goto aS
	}
	bg = as
aT:
	bh = be
	W = bg
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bf = b + 408
	m.StepsLeft = c - 1
	Fn8260(m, bf, b+112)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if c7 != 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != c8 {
		goto v
	}
	base.MemoryCopy(m, b+124, bf, int32(84))
	goto aB
aS:
	bg = at
	goto aT
aC:
	base.MemoryCopy(m, b+16, bi, int32(84))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+492))
	i = base.I32_wrap_i64(int64(uint64(cz) >> 32))
	j = au
	k = base.I32_wrap_i64(cz)
	goto a
aD:
	base.MemoryCopy(m, b+16, bl, int32(84))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+292))
	i = base.I32_wrap_i64(int64(uint64(cA) >> 32))
	j = 0
	k = base.I32_wrap_i64(cA)
	goto a
aE:
	bo = a8
	goto aF
aG:
	X = ar
	goto aH
aI:
	bp = bo
	goto aJ
aK:
	Y = W
	goto aL
aM:
	bq = bp
	goto aN
aO:
	br = av
	goto aP
aQ:
	bs = bq
	goto aR
N:
	z = G
	goto O
c:
	n = b + 408
	q = b + 124
	dd = m.G0
	g = dd - 208
	m.G0 = g
	m.StepsLeft = c - 1
	Fn8277(m, g+24, q, 0)
	a = m.M
	c = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if bz != 0 {
		goto aU
	}
	base.MemoryCopy(m, g+124, g+24, int32(84))
	de = *(*int32)(unsafe.Add(a, uint32(g)+116))
	cB = *(*int64)(unsafe.Add(a, uint32(g)+108))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = r + 1
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(B) < uint32(ac) {
		L = B
		N = r
		ad = ac
		goto i
	}
	if uint32(B) <= uint32(r) {
		goto aV
	}
	df = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bA = df + r<<1
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if dg != 91 {
		L = B
		N = r
		ad = ac
		goto i
	}
	bB = B
	ay = bA + 2
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = bB - 1
	if bC != r {
		goto aX
	}
aY:
	m.StepsLeft = c - 1
	Fn8278(m, g+24, q)
	a = m.M
	c = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bE != 0 {
		goto aZ
	}
	dP = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+184)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = dQ
	dh = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = dh
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	L = di
	N = bF
	ad = bF + 1
i:
	if uint32(L) < uint32(ad) {
		aQ = cB
		goto w
	}
	if uint32(L) <= uint32(N) {
		goto a0
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dj+N<<1))))
	if dk != 91 {
		aQ = cB
		goto w
	}
	m.StepsLeft = c - 1
	Fn8279(m, g+24, q)
	a = m.M
	c = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bG != 0 {
		goto a1
	}
	dR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aQ = dR
w:
	base.MemoryCopy(m, n, g+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = de
	*(*int64)(unsafe.Add(a, uint32(n)+84)) = aQ
j:
	m.G0 = g + 208
	ae = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bH != 0 {
		bI = bH
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae != dl {
		bI = 783
		goto x
	}
	base.MemoryCopy(m, b+16, n, int32(84))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+492))
	i = base.I32_wrap_i64(int64(uint64(cC) >> 32))
	j = 0
	k = base.I32_wrap_i64(cC)
	goto a
a2:
	if A != h {
		aE = 783
		goto n
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ax)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	i = h
	j = ax
	k = ax
	goto a
R:
	bx = aa
	A = aa + Z
	goto S
o:
	goto a2
a0:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.MemoryFill(m, n, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = bz
	goto j
a1:
	base.MemoryFill(m, n, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = bG
	goto j
aZ:
	base.MemoryFill(m, n, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = bE
	goto j
aX:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if bD == 61 {
		L = B
		N = r
		ad = ac
		goto i
	}
	if bD != 93 {
		bB = bC
		ay = ay + 2
		goto aW
	}
	goto aY
x:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = b + 308
	m.StepsLeft = c - 1
	Fn8248(m, bK, b+124)
	a = m.M
	c = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if bL == bJ {
		goto a3
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bM
	dm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dm == bM {
		goto a4
	}
	bN = b + 408
	m.StepsLeft = c - 1
	Fn8254(m, bN, b+124)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bO != 0 {
		bP = bO
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA != dn {
		bP = 783
		goto y
	}
	base.MemoryCopy(m, b+208, bN, int32(84))
a5:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+492))
	base.MemoryCopy(m, b+16, b+208, int32(84))
	i = base.I32_wrap_i64(int64(uint64(cE) >> 32))
	j = 0
	k = base.I32_wrap_i64(cE)
	goto a
a3:
	base.MemoryCopy(m, b+16, bK, int32(84))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	i = base.I32_wrap_i64(int64(uint64(cD) >> 32))
	j = 0
	k = base.I32_wrap_i64(cD)
	goto a
z:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bT = b + 408
	m.StepsLeft = c - 1
	Fn8256(m, bT, b+124)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bU == aC {
		goto a6
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	bW = b + 208
	m.StepsLeft = c - 1
	Fn8257(m, bW, b+124)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bX == bV {
		goto a7
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bY = 0
	base.MemoryFill(m, b+16, bY, int32(84))
	if uint32(az) < uint32(ae) {
		goto a8
	}
	bZ = bL
a9:
	if uint32(ae) < uint32(az) {
		goto ba
	}
	ag = ae
bb:
	if uint32(af) < uint32(ag) {
		goto bc
	}
	b0 = bS
bd:
	if uint32(ag) < uint32(af) {
		goto be
	}
	ah = ag
bf:
	if uint32(aD) < uint32(ah) {
		goto bg
	}
	b1 = bU
bh:
	if uint32(ah) < uint32(aD) {
		goto bi
	}
	b2 = ah
bj:
	if uint32(dq) < uint32(b2) {
		goto bk
	}
	b3 = bX
bl:
	i = bY
	j = b3
	k = 0
	goto a
a4:
	bS = 806
	af = u
	goto z
A:
	if uint32(aA) < uint32(aB) {
		goto bm
	}
	bR = aA
bn:
	bS = bP
	af = bR
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bQ = b + 408
	m.StepsLeft = c - 1
	Fn8255(m, bQ, b+124)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	do = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if do != 0 {
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB != dp {
		goto A
	}
	base.MemoryCopy(m, b+208, bQ, int32(84))
	goto a5
bm:
	bR = aB
	goto bn
a6:
	base.MemoryCopy(m, b+16, bT, int32(84))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+492))
	i = base.I32_wrap_i64(int64(uint64(cF) >> 32))
	j = aC
	k = base.I32_wrap_i64(cF)
	goto a
a7:
	base.MemoryCopy(m, b+16, bW, int32(84))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+292))
	i = base.I32_wrap_i64(int64(uint64(cG) >> 32))
	j = 0
	k = base.I32_wrap_i64(cG)
	goto a
a8:
	bZ = bI
	goto a9
ba:
	ag = az
	goto bb
bc:
	b0 = bZ
	goto bd
be:
	ah = af
	goto bf
bg:
	b1 = b0
	goto bh
bi:
	b2 = aD
	goto bj
bk:
	b3 = b1
	goto bl
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8465092
	m.StepsLeft = c - 1
	Fn11038(m, l0, j, b, 1)
	a = m.M
	c = m.StepsLeft
	ai = 0
	goto d
V:
	b7 = b5
	goto W
X:
	b9 = 59
	goto Y
Z:
	cc = cb
	goto aa
ab:
	cf = cd
	goto ac
ad:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = O
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = D
	cg = d + 80
	m.StepsLeft = c - 1
	ds = Fn622(m, cg, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = D
	ch = d - -64
	m.StepsLeft = c - 1
	dt = Fn622(m, ch, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
	m.StepsLeft = c - 1
	du = Fn1788(m, d+32, base.F64_convert_i32_s(aJ), O)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = du
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cg
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d+16)
	a = m.M
	c = m.StepsLeft
	aL = 0
	goto p
ae:
	cj = 3
	goto af
ag:
	ck = 25534624
	goto ah
ai:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+928))
	ai = dB
	goto d
G:
	cr = an
	cs = cq
	ct = 0
	goto H
}
