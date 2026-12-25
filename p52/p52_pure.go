//go:build !arm64 && !amd64

package p52

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p51"
	"sync/atomic"
	"unsafe"
)

func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var nH, nI, f, i, nJ, nK, dX, dY, dZ, W, d0, nL, nM, a2, nN, nO int32
	var a3, nP, d1, a4, nQ, nR, a5, nS, d2, d3, d4, nT, X, d5, nU, d6 int32
	var nV, c, Y, d7, d8, d9, ea, eb, ec, ed, ee, nW, ef, a6, a7, a8 int32
	var Z, a9, ba, eg, eh, ei, bb, bc, nX, aa, ej, ek, bd, el, em, en int32
	var be, bf, bg, bh, nY, nZ, eo, n0, n1, n2, ep, n3, n4, n5, eq, n6 int32
	var n7, ab, er, es, et, eu, ev, ew, ex, ey, n8, ez, bi, bj, bk, ac int32
	var bl, bm, eA, eB, eC, bn, bo, n9, ad, eD, eE, bp, eF, eG, eH, bq int32
	var br, bs, oa, ob, bt, eI, eJ, eK, eL, eM, eN, eO, eP, oc, bu, bv int32
	var eQ, od, eR, eS, eT, bw, bx, eU, oe, eV, by, g, of, eW, eX, j int32
	var l, eY, ae, eZ, af, e0, e1, og, ag, e2, e3, e4, e5, e6, e7, bz int32
	var e8, e9, x, bA, bB, bC, bD, ah, fa, fb, fc, fd, fe, ai, ff, fg int32
	var fh, oh, aj, oi, o, ak, fi, bE, fj, al, fk, I, fl, bF, bG, bH int32
	var am, fm, fn, fo, fp, fq, an, fr, fs, ft, oj, ao, y, bI, ok, fu int32
	var fv, fw, bJ, fx, z, bK, ap, ol, fy, fz, fA, bL, fB, p, J, bM int32
	var bN, bO, bP, aq, fC, fD, fE, fF, fG, ar, fH, fI, fJ, om, as, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, on, fS, bQ, bR, bS, at, bT, bU, fT int32
	var fU, fV, bV, bW, oo, au, fW, fX, bX, fY, fZ, f0, bY, bZ, b0, op int32
	var oq, av, f1, f2, f3, f4, f5, f6, f7, f8, or, f9, b1, b2, b3, aw int32
	var b4, b5, ga, gb, gc, b6, b7, os, ax, gd, ge, b8, gf, gg, gh, b9 int32
	var ca, cb, ot, ou, ay, gi, gj, gk, gl, gm, gn, gp, gq, ov, gr, cc int32
	var cd, ce, az, cf, cg, gs, gt, gu, ch, ci, ow, aA, gv, gw, cj, gx int32
	var gy, gz, ck, cl, cm, ox, oy, oz, cn, gA, gB, gC, oA, oB, oC, gD int32
	var gE, gF, aB, gG, gH, gI, gJ, gK, gL, gM, gN, oD, gO, co, cp, cq int32
	var aC, cr, cs, gP, gQ, gR, ct, cu, oE, aD, gS, gT, cv, gU, gV, gW int32
	var cw, cx, cy, oF, oG, gX, oH, oI, gY, gZ, g0, g1, cz, cA, cB, g2 int32
	var oJ, q, g3, g4, oK, g5, g6, g7, oL, g8, oM, g9, oN, oO, ha, hb int32
	var oP, hc, hd, he, oQ, hf, oR, hg, oS, oT, hh, hi, oU, hj, cC, hk int32
	var hl, oV, hm, hn, ho, hp, hq, hr, hs, ht, hu, oW, cD, cE, hv, oX int32
	var hw, hx, hy, cF, cG, hz, oY, hA, cH, h, oZ, hB, hC, k, n, hD int32
	var aE, hE, hF, o0, hG, hH, aF, hI, hJ, o1, aG, hK, hL, hM, hN, hO int32
	var hP, cI, hQ, hR, A, cJ, cK, cL, cM, aH, hS, hT, hU, hV, hW, aI int32
	var hX, hY, hZ, o2, aJ, h0, h1, o3, h2, o4, r, aK, h3, cN, h4, aL int32
	var h5, K, h6, cO, cP, cQ, aM, h7, h8, h9, ia, ib, aN, ic, id, ie int32
	var o5, aO, ig, ih, o6, ii, B, cR, o7, ij, ik, il, cS, im, C, cT int32
	var aP, o8, in, io, ip, cU, iq, s, L, cV, cW, cX, cY, aQ, ir, is int32
	var it, iu, iv, aR, iw, ix, iy, o9, iz, iA, pa, iB, pb, cZ, iC, iD int32
	var iE, pc, pd, pe, iF, iG, iH, iI, N, c0, c1 int32
	var iJ, iK, c2, pf, pg, iL, iM, iN, e, iO, c3, iP, iQ, iR, iS, O int64
	var c4, ph, pi, iT, iU, iV, t, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, u, jb, jc, jd, je, jf, jg, jh, ji, jj int64
	var jk, jl, jm, jn, c5, jo, jp, jq, jr, P, c6, pj, pk, js, pl, pm int64
	var pn, jt, ju, c7, jv, jw, jx, jy, jz, c8, aS, c9, po, pp, da, jA int64
	var pq, db, dc, Q, jB, jC, jD, aT, jE, jF, jG, dd, pr, jH, ps, jI int64
	var jJ, de, jK, jL, jM, aU, jN, jO, jP, jQ, pt, jR, jS, pu, jT, jU int64
	var df, jV, jW, jX, pv, dg, dh, jY, jZ, pw, j0, j1, di, j2, j3, j4 int64
	var px, j5, j6, j7, j8, j9, ka, dj, kb, kc, kd, ke, py, dk, dl, D int64
	var kf, kg, kh, ki, aV, kj, kk, kl, km, pz, kn, ko, pA, kp, kq, dm int64
	var kr, ks, kt, aW, ku, kv, kw, pB, kx, ky, pC, kz, kA, dn, kB, kC int64
	var kD, do, kE, kF, kG, kH, R, dp, pD, pE, kI, pF, pG, pH, kJ, dq int64
	var kK, kL, kM, kN, S, dr, pI, pJ, kO, pK, pL, pM, kP, ds, kQ, kR int64
	var kS, kT, T, dt, pN, pO, kU, pP, pQ, pR, kV, kW, du, kX, kY, kZ int64
	var k0, U, dv, pS, pT, k1, k2, d, k3, k4, k5, k6, k7, dw, pU, pV int64
	var k8, k9, la, lb, lc, dx, pW, ld, pX, le, lf, lg, lh, v, li, lj int64
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, dy int64
	var pY, pZ, lz, lA, lB, lC, lD, dz, p0, lE, p1, lF, lG, lH, lI, w int64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int64
	var lZ, dA, p2, p3, l5, l6, l7, l8, l9, dB, p4, ma, p5, mb, mc, md int64
	var dC, me, mf, mg, mh, mi, dD, aX, dE, p6, p7, mj, mk, ml, mm, mn int64
	var dF, p8, p9, E, dG, mo, qa, dH, dI, V, mp, mq, mr, aY, ms, mt int64
	var mu, dJ, qb, mv, qc, mw, mx, dK, my, mz, mA, aZ, mB, mC, mD, mE int64
	var qd, mF, mG, qe, mH, mI, dL, mJ, mK, mL, mM, mN, mO, mP, dM, qf int64
	var qg, F, mQ, qh, dN, dO, mR, mS, qi, mT, mU, dP, mV, mW, mX, qj int64
	var mY, mZ, m0, m1, m2, m3, dQ, m4, m5, m6, m7, m8, m9, na, nb, dR int64
	var qk, ql, G, nc, qm, dS, dT, H, nd, ne, nf, ng, a0, nh, ni, nj int64
	var nk, qn, nl, nm, qo, nn, no, dU, np, nq, nr, a1, ns, nt, nu, qp int64
	var nv, nw, qq, nx, ny, dV, nz, nA, nB, nC, nD, nE, nF, dW, qr, qs int64
	var nG, qt, qu int64
	_, _, _, _, _, _, _, _ = n2, n5, of, og, oM, oR, oZ, o1
	nH = 0
	nI = m.G0
	f = nI - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	nJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	if nH <= nJ {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn193(m, 4, 20)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	nK = base.I32_rem_s(l1, int32(25))
	if nK != 0 {
		goto I
	}
	dX = 15
J:
	if dX&l1 != 0 {
		goto K
	}
	dY = 29
L:
	if l2 == 2 {
		goto M
	}
	dZ = int32(uint32(l2)>>3) ^ l2 | 30
N:
	if base.B2i32(uint32((l3-1)&255) < uint32(dZ))&base.B2i32(244 <= uint32((l2-13)&255)) == 0 {
		goto O
	}
	iJ = base.I64_extend_i32_u(l3)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(1)<<(uint(X)%32)&18398 != 0 {
		goto P
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	d = base.I64_extend_i32_u(l1) | iJ<<40 | base.I64_extend_i32_u(l2)<<32
	oJ = m.G0
	q = oJ - 16
	m.G0 = q
	switch X - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	default:
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8:
		goto X
	case 9:
		goto Y
	case 13:
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = d
d:
	iI = q
aa:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(X)
	m.G0 = iI + 16
	m.StepsLeft = b - 1
	N = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto H
	}
	qt = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(N))) = qu
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = i
	c0 = 1
	c1 = N
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1
	m.G0 = f + 16
	m.StepsLeft = b
	return
I:
	dX = 3
	goto J
K:
	dY = 28
	goto L
M:
	dZ = dY
	goto N
O:
	W = 1
	d0 = 0
	nL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(W)))
	if nL != W {
		c0 = d0
		c1 = W
		goto h
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch nM - 12 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
e:
	if i == -1 {
		goto i
	}
	d4 = 1
	nT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+4)), base.Ui32(d4)))
	if nT != d4 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
i:
	c0 = d0
	c1 = W
	goto h
j:
	m.StepsLeft = b - 1
	Fn278(m, d3)
	a = m.M
	b = m.StepsLeft
	goto e
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a4 == 0 {
		goto e
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if nQ != 0 {
		goto ad
	}
ae:
	if a4 == 25338986 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25338986
	a5 = a4 - 8
	nS = *(*int32)(unsafe.Add(a, uint32(a5)))
	d2 = nS - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d2
	if d2 != 0 {
		goto e
	}
	d3 = a5
	goto j
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a2 == 0 {
		goto e
	}
	nN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if nN != 0 {
		goto af
	}
ag:
	if a2 == 25338986 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25338986
	a3 = a2 - 8
	nP = *(*int32)(unsafe.Add(a, uint32(a3)))
	d1 = nP - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d1
	if d1 == 0 {
		d3 = a3
		goto j
	}
	goto e
af:
	nO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn1062(m, nO)
	a = m.M
	b = m.StepsLeft
	goto ag
ad:
	nR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn1062(m, nR)
	a = m.M
	b = m.StepsLeft
	goto ae
P:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	iK = base.I64_extend_i32_s(l1)
	c2 = iK + 2147483999
	pf = base.I64_div_u_s(c2, int64(100))
	pg = base.I64_div_u_s(c2, int64(400))
	nU = base.I32_rem_s(l1, int32(25))
	if nU != 0 {
		goto ah
	}
	d6 = 15
ai:
	if d6&l1 != 0 {
		goto aj
	}
	iL = 60
ak:
	if l2 != 1 {
		goto al
	}
	iM = 0
am:
	if 3 <= uint32(l2) {
		goto an
	}
	iN = iM
ao:
	e = iJ + (iK*365 - pf + int64(uint64(c2)>>2) + pg) + iN - 520765235
	nV = m.G0
	c = nV - 16
	m.G0 = c
	switch X - 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 13:
		goto aC
	case 14:
		goto aD
	default:
	}
	Y = c + 4
	iO = e - 1
	c3 = 146097
	iP = base.I64_div_s(iO, c3)
	iQ = iO - iP*c3
	iR = iQ >> 63
	iS = iR&c3 + iQ
	d7 = base.I32_wrap_i64(iS)
	d8 = 36524
	d9 = base.I32_div_u_s(d7, d8)
	ea = d7 - d9*d8
	eb = 65535
	ec = 1461
	ed = base.I32_div_u_s(ea&eb, ec)
	ee = (ea - ed*ec) & eb
	nW = base.I32_div_u_s(ee, int32(365))
	O = (iR+iP)*400 + base.I64_extend_i32_u(d9*100) + base.I64_extend_i32_u(ed<<2) + base.I64_extend_i32_u(nW) + base.I64_extend_i32_u(base.B2i32(uint32(ee) < 1460)&base.B2i32(uint64(iS) < 146096))
	if O < -2147483648 {
		goto aE
	}
	a6 = 1
	if 2147483647 < O {
		be = a6
		bf = a6
		bg = a6
		goto k
	}
	c4 = O + 2147483999
	ph = base.I64_div_u_s(c4, int64(100))
	pi = base.I64_div_u_s(c4, int64(400))
	a7 = base.I32_wrap_i64(e + O*-365 + ph - (pi + int64(uint64(c4)>>2)) - 49357)
	a8 = a7 & 65535
	Z = base.I32_wrap_i64(O)
	a9 = Z & 3
	ba = Z & 15
	eg = base.I32_rem_s(Z, int32(25))
	if eg != 0 {
		goto aF
	}
	eh = ba
aG:
	if eh != 0 {
		goto aH
	}
	ei = 60
aI:
	if uint32(ei) <= uint32(a8) {
		goto aJ
	}
	nX = base.I32_div_u_s((a7*12+361)&65533, int32(367))
	aa = nX
l:
	if aa&255 != 1 {
		goto aK
	}
	ej = 0
aL:
	em = aa
	en = ej
aM:
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Z
	be = 9
	bf = a7 - en
	bg = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(Y+be))) = uint8(bf)
	bh = 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if nY == bh {
		goto aN
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2147483105 <= eo {
		goto m
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	cz = n0
	cA = eo
	cB = n1
n:
	k2 = 255
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = base.I64_extend_i32_u(cA) | (base.I64_extend_i32_u(cB)&k2<<32 | base.I64_extend_i32_u(cz)&k2<<40)
a:
	iI = c
	goto aa
ah:
	d6 = 3
	goto ai
aj:
	iL = 59
	goto ak
al:
	iM = 31
	goto am
an:
	iN = (int64(uint64(base.I64_extend_i32_u(l2)*979+2094233)>>5) + iL) & 65535
	goto ao
m:
	cz = bh
	cA = -2147483105
	cB = 1
	goto n
aD:
	aB = c + 4
	kW = e - 1
	du = 146097
	kX = base.I64_div_s(kW, du)
	kY = kW - kX*du
	kZ = kY >> 63
	k0 = kZ&du + kY
	gG = base.I32_wrap_i64(k0)
	gH = 36524
	gI = base.I32_div_u_s(gG, gH)
	gJ = gG - gI*gH
	gK = 65535
	gL = 1461
	gM = base.I32_div_u_s(gJ&gK, gL)
	gN = (gJ - gM*gL) & gK
	oD = base.I32_div_u_s(gN, int32(365))
	U = (kZ+kX)*400 + base.I64_extend_i32_u(gI*100) + base.I64_extend_i32_u(gM<<2) + base.I64_extend_i32_u(oD) + base.I64_extend_i32_u(base.B2i32(uint32(gN) < 1460)&base.B2i32(uint64(k0) < 146096))
	if U < -2147483648 {
		goto aO
	}
	co = 1
	if 2147483647 < U {
		cw = co
		cx = co
		cy = co
		goto o
	}
	dv = U + 2147483999
	pS = base.I64_div_u_s(dv, int64(100))
	pT = base.I64_div_u_s(dv, int64(400))
	cp = base.I32_wrap_i64(e + U*-365 + pS - (pT + int64(uint64(dv)>>2)) - 49357)
	cq = cp & 65535
	aC = base.I32_wrap_i64(U)
	cr = aC & 3
	cs = aC & 15
	gP = base.I32_rem_s(aC, int32(25))
	if gP != 0 {
		goto aP
	}
	gQ = cs
aQ:
	if gQ != 0 {
		goto aR
	}
	gR = 60
aS:
	if uint32(gR) <= uint32(cq) {
		goto aT
	}
	oE = base.I32_div_u_s((cp*12+361)&65533, int32(367))
	aD = oE
p:
	if aD&255 != 1 {
		goto aU
	}
	gS = 0
aV:
	gV = aD
	gW = gS
aW:
	*(*uint8)(unsafe.Add(a, uint32(aB)+8)) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aC
	cw = 9
	cx = cp - gW
	cy = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(aB+cw))) = uint8(cx)
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if oF == 1 {
		goto aX
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gX <= -2147481738 {
		goto q
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	gZ = gX
	g0 = oH
	g1 = oI
aY:
	k1 = 255
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = base.I64_extend_i32_u(gZ) | (base.I64_extend_i32_u(g0)&k1<<32 | base.I64_extend_i32_u(g1)&k1<<40)
	goto a
aC:
	m.StepsLeft = b - 1
	Fn220(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if oz == 1 {
		goto aZ
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	gD = oB
	gE = oA
	gF = oC
a0:
	kV = 255
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = base.I64_extend_i32_u(gD) | (base.I64_extend_i32_u(gE)&kV<<32 | base.I64_extend_i32_u(gF)&kV<<40)
	goto a
aB:
	ay = c + 4
	kP = e - 1
	ds = 146097
	kQ = base.I64_div_s(kP, ds)
	kR = kP - kQ*ds
	kS = kR >> 63
	kT = kS&ds + kR
	gi = base.I32_wrap_i64(kT)
	gj = 36524
	gk = base.I32_div_u_s(gi, gj)
	gl = gi - gk*gj
	gm = 65535
	gn = 1461
	gp = base.I32_div_u_s(gl&gm, gn)
	gq = (gl - gp*gn) & gm
	ov = base.I32_div_u_s(gq, int32(365))
	T = (kS+kQ)*400 + base.I64_extend_i32_u(gk*100) + base.I64_extend_i32_u(gp<<2) + base.I64_extend_i32_u(ov) + base.I64_extend_i32_u(base.B2i32(uint32(gq) < 1460)&base.B2i32(uint64(kT) < 146096))
	if T < -2147483648 {
		goto a1
	}
	cc = 1
	if 2147483647 < T {
		ck = cc
		cl = cc
		cm = cc
		goto r
	}
	dt = T + 2147483999
	pN = base.I64_div_u_s(dt, int64(100))
	pO = base.I64_div_u_s(dt, int64(400))
	cd = base.I32_wrap_i64(e + T*-365 + pN - (pO + int64(uint64(dt)>>2)) - 49357)
	ce = cd & 65535
	az = base.I32_wrap_i64(T)
	cf = az & 3
	cg = az & 15
	gs = base.I32_rem_s(az, int32(25))
	if gs != 0 {
		goto a2
	}
	gt = cg
a3:
	if gt != 0 {
		goto a4
	}
	gu = 60
a5:
	if uint32(gu) <= uint32(ce) {
		goto a6
	}
	ow = base.I32_div_u_s((cd*12+361)&65533, int32(367))
	aA = ow
s:
	if aA&255 != 1 {
		goto a7
	}
	gv = 0
a8:
	gy = aA
	gz = gv
a9:
	*(*uint8)(unsafe.Add(a, uint32(ay)+8)) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = az
	ck = 9
	cl = cd - gz
	cm = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(ay+ck))) = uint8(cl)
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ox == 1 {
		goto ba
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	pQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	pR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = pP | pQ<<32 | pR<<40
	goto a
aA:
	av = c + 4
	kJ = e - 1
	dq = 146097
	kK = base.I64_div_s(kJ, dq)
	kL = kJ - kK*dq
	kM = kL >> 63
	kN = kM&dq + kL
	f1 = base.I32_wrap_i64(kN)
	f2 = 36524
	f3 = base.I32_div_u_s(f1, f2)
	f4 = f1 - f3*f2
	f5 = 65535
	f6 = 1461
	f7 = base.I32_div_u_s(f4&f5, f6)
	f8 = (f4 - f7*f6) & f5
	or = base.I32_div_u_s(f8, int32(365))
	S = (kM+kK)*400 + base.I64_extend_i32_u(f3*100) + base.I64_extend_i32_u(f7<<2) + base.I64_extend_i32_u(or) + base.I64_extend_i32_u(base.B2i32(uint32(f8) < 1460)&base.B2i32(uint64(kN) < 146096))
	if S < -2147483648 {
		goto bb
	}
	b1 = 1
	if 2147483647 < S {
		b9 = b1
		ca = b1
		cb = b1
		goto t
	}
	dr = S + 2147483999
	pI = base.I64_div_u_s(dr, int64(100))
	pJ = base.I64_div_u_s(dr, int64(400))
	b2 = base.I32_wrap_i64(e + S*-365 + pI - (pJ + int64(uint64(dr)>>2)) - 49357)
	b3 = b2 & 65535
	aw = base.I32_wrap_i64(S)
	b4 = aw & 3
	b5 = aw & 15
	ga = base.I32_rem_s(aw, int32(25))
	if ga != 0 {
		goto bc
	}
	gb = b5
bd:
	if gb != 0 {
		goto be
	}
	gc = 60
bf:
	if uint32(gc) <= uint32(b3) {
		goto bg
	}
	os = base.I32_div_u_s((b2*12+361)&65533, int32(367))
	ax = os
u:
	if ax&255 != 1 {
		goto bh
	}
	gd = 0
bi:
	gg = ax
	gh = gd
bj:
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(gg)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = aw
	b9 = 9
	ca = b2 - gh
	cb = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(av+b9))) = uint8(ca)
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ot == 1 {
		goto bk
	}
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	pL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	pM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = pK | pL<<32 | pM<<40
	goto a
az:
	as = c + 4
	kD = e - 1
	do = 146097
	kE = base.I64_div_s(kD, do)
	kF = kD - kE*do
	kG = kF >> 63
	kH = kG&do + kF
	fK = base.I32_wrap_i64(kH)
	fL = 36524
	fM = base.I32_div_u_s(fK, fL)
	fN = fK - fM*fL
	fO = 65535
	fP = 1461
	fQ = base.I32_div_u_s(fN&fO, fP)
	fR = (fN - fQ*fP) & fO
	on = base.I32_div_u_s(fR, int32(365))
	R = (kG+kE)*400 + base.I64_extend_i32_u(fM*100) + base.I64_extend_i32_u(fQ<<2) + base.I64_extend_i32_u(on) + base.I64_extend_i32_u(base.B2i32(uint32(fR) < 1460)&base.B2i32(uint64(kH) < 146096))
	if R < -2147483648 {
		goto bl
	}
	bQ = 1
	if 2147483647 < R {
		bY = bQ
		bZ = bQ
		b0 = bQ
		goto v
	}
	dp = R + 2147483999
	pD = base.I64_div_u_s(dp, int64(100))
	pE = base.I64_div_u_s(dp, int64(400))
	bR = base.I32_wrap_i64(e + R*-365 + pD - (pE + int64(uint64(dp)>>2)) - 49357)
	bS = bR & 65535
	at = base.I32_wrap_i64(R)
	bT = at & 3
	bU = at & 15
	fT = base.I32_rem_s(at, int32(25))
	if fT != 0 {
		goto bm
	}
	fU = bU
bn:
	if fU != 0 {
		goto bo
	}
	fV = 60
bp:
	if uint32(fV) <= uint32(bS) {
		goto bq
	}
	oo = base.I32_div_u_s((bR*12+361)&65533, int32(367))
	au = oo
w:
	if au&255 != 1 {
		goto br
	}
	fW = 0
bs:
	fZ = au
	f0 = fW
bt:
	*(*uint8)(unsafe.Add(a, uint32(as)+8)) = uint8(fZ)
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = at
	bY = 9
	bZ = bR - f0
	b0 = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(as+bY))) = uint8(bZ)
	op = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if op == 1 {
		goto bu
	}
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	pG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	pH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = pF | pG<<32 | pH<<40
	goto a
ay:
	ao = f + 4
	ke = -2147483648
	py = base.I64_div_s(e*30-6810450, int64(10631))
	dk = base.I64_extend_i32_u(base.B2i32(227014 < e)) + py
	if dk <= ke {
		goto bv
	}
	dl = dk
bw:
	if 2147483647 <= dl {
		goto bx
	}
	D = dl
by:
	y = base.I32_wrap_i64(D)
	bI = y - 1300
	if base.B2i32(y <= bI)|base.B2i32(300 < uint32(bI)) == 0 {
		goto bz
	}
	kg = 11
	kh = D * kg
	ki = kh + 3
	aV = 30
	kj = base.I64_div_s(ki, aV)
	kk = 63
	kl = 10631
	km = D*kl - kl
	pz = base.I64_div_s(km, int64(-30))
	fu = base.I32_wrap_i64(kj+D*98+(ki-kj*aV)>>(uint(kk)%64)+pz) - 98
	fv = base.I32_extend8_s(fu)
	fw = fv >> 7
	kn = base.I64_rem_s(kh+14, aV)
	if uint64(kn>>(uint(kk)%64)&aV+kn) < uint64(kg) {
		goto bA
	}
	bJ = 1365
bB:
	if fv < 0 {
		goto bC
	}
	fx = bJ
bD:
	ko = km
	z = (fu^fw-fw)<<13 | fx
bE:
	pA = base.I64_div_s(ko, int64(30))
	if 2147483646 < dk {
		p = z
		J = y
		goto f
	}
	kp = base.I64_extend_i32_u(int32(uint32(z&57344) >> 13))
	if z&4096 != 0 {
		goto bF
	}
	kq = kp
bG:
	if e < pA+base.I64_extend_i32_u(base.I32_popcnt(z&4095)+348)+kq+227015 {
		p = z
		J = y
		goto f
	}
	bK = y - 1299
	ap = y + 1
	if base.B2i32(ap <= bK)|base.B2i32(300 < uint32(bK)) == 0 {
		goto bH
	}
	dm = base.I64_extend_i32_s(ap)
	kr = 11
	ks = dm * kr
	kt = ks + 3
	aW = 30
	ku = base.I64_div_s(kt, aW)
	kv = 63
	kw = 10631
	pB = base.I64_div_s(dm*kw-kw, int64(-30))
	fy = base.I32_wrap_i64(dm*98+ku+(kt-ku*aW)>>(uint(kv)%64)+pB) - 98
	fz = base.I32_extend8_s(fy)
	fA = fz >> 7
	kx = base.I64_rem_s(ks+14, aW)
	if uint64(kx>>(uint(kv)%64)&aW+kx) < uint64(kr) {
		goto bI
	}
	bL = 1365
bJ:
	if fz < 0 {
		goto bK
	}
	fB = bL
bL:
	p = (fy^fA-fA)<<13 | fB
	J = ap
f:
	bM = p & 65535
	ky = 10631
	pC = base.I64_div_s(base.I64_extend_i32_s(J)*ky-ky, int64(30))
	kz = base.I64_extend_i32_u(int32(uint32(bM) >> 13))
	if p&4096 != 0 {
		goto bM
	}
	kA = kz
bN:
	dn = pC + kA + 227015
	kB = dn + base.I64_extend_i32_u(base.I32_popcnt(p&4095)+348)
	if e < kB {
		goto bO
	}
	kC = kB
bP:
	if dn <= e {
		goto bQ
	}
	bN = 0
bR:
	bO = bN & 65535
	bP = base.I32_div_u_s(bO, int32(30))
	aq = bP + 1
	fC = base.I32_popcnt(bM&int32(int64(int32(-1)<<(uint(aq&15)%32))^int64(int32(-1)))) + aq&255*29
	if uint32(bO) < uint32(fC) {
		goto bS
	}
	fE = fC
	fF = aq
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = -1
	ar = fF + 1
	fH = base.I32_popcnt(p&int32(int64(fG<<(uint(ar&15)%32))^int64(fG))) + ar&255*29
	if uint32(fH) <= uint32(bO) {
		fE = fH
		fF = ar
		goto bT
	}
	fI = fE
	fJ = ar
bU:
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(fJ)
	*(*uint16)(unsafe.Add(a, uint32(ao)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	om = bN - fI + 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+9)) = uint8(om)
	goto a
ax:
	aj = f + 4
	oi = m.G0
	o = oi - 16
	m.G0 = o
	jX = -2147483648
	pv = base.I64_div_s(e*30-6810450, int64(10631))
	dg = base.I64_extend_i32_u(base.B2i32(227014 < e)) + pv
	if dg <= jX {
		goto bV
	}
	dh = dg
bW:
	if 2147483647 <= dh {
		goto bX
	}
	jY = dh
bY:
	m.StepsLeft = b - 1
	Fn334(m, o+8, base.I32_wrap_i64(jY))
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	fi = ak & 4096
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jZ = 10631
	pw = base.I64_div_s(base.I64_extend_i32_s(bE)*jZ-jZ, int64(30))
	j0 = pw + 227015
	j1 = j0 + base.I64_extend_i32_u(base.I32_popcnt(ak&4095)+348)
	di = base.I64_extend_i32_u(int32(uint32(ak) >> 13))
	j2 = 0 - di
	if fi != 0 {
		goto bZ
	}
	j3 = di
b0:
	if base.B2i32(2147483646 < dg)|base.B2i32(e < j1+j3) == 0 {
		goto b1
	}
	j7 = di
	j8 = j0
	j9 = j1
	ka = j2
	fk = fi
	I = ak
	fl = bE
b2:
	if fk != 0 {
		goto b3
	}
	dj = j7
b4:
	kb = j9 + dj
	if e < kb {
		goto b5
	}
	kc = kb
b6:
	kd = dj + j8
	if kd <= e {
		goto b7
	}
	bF = 0
b8:
	bG = bF & 65535
	bH = base.I32_div_u_s(bG, int32(30))
	am = bH + 1
	fm = base.I32_popcnt(I&int32(int64(int32(-1)<<(uint(am&15)%32))^int64(int32(-1)))) + am&255*29
	if uint32(bG) < uint32(fm) {
		goto b9
	}
	fo = am
	fp = fm
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = -1
	an = fo + 1
	fr = base.I32_popcnt(I&int32(int64(fq<<(uint(an&15)%32))^int64(fq))) + an&255*29
	if uint32(fr) <= uint32(bG) {
		fo = an
		fp = fr
		goto ca
	}
	fs = an
	ft = fp
cb:
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(fs)
	*(*uint16)(unsafe.Add(a, uint32(aj)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(aj))) = fl
	oj = bF - ft + 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+9)) = uint8(oj)
	m.G0 = o + 16
	goto a
aw:
	ae = f + 4
	if d5&1 != 0 {
		goto cc
	}
	da = 227014
cd:
	jA = -2147483648
	pq = base.I64_div_s(e*30-6810450, int64(10631))
	db = base.I64_extend_i32_u(base.B2i32(227014 < e)) + pq
	if db <= jA {
		goto ce
	}
	dc = db
cf:
	if 2147483647 <= dc {
		goto cg
	}
	Q = dc
ch:
	jB = 11
	jC = Q * jB
	jD = jC + 3
	aT = 30
	jE = base.I64_div_s(jD, aT)
	jF = 63
	jG = 10631
	dd = Q*jG - jG
	pr = base.I64_div_s(dd, int64(-30))
	eZ = base.I32_wrap_i64(da+Q*354+jE+(jD-jE*aT)>>(uint(jF)%64)+pr) - 297
	af = base.I32_extend8_s(eZ)
	e0 = af >> 7
	e1 = eZ ^ e0 - e0
	og = base.B2i32(0 <= af)
	jH = base.I64_rem_s(jC+14, aT)
	if uint64(jH>>(uint(jF)%64)&aT+jH) < uint64(jB) {
		goto ci
	}
	ag = 1365
cj:
	ps = base.I64_div_s(dd, int64(30))
	e2 = base.I32_wrap_i64(Q)
	if db <= 2147483646 {
		goto ck
	}
cl:
	if 0 <= af {
		goto cm
	}
	e3 = ag | 4096
cn:
	jS = dd
	e9 = e2
	x = e1&255<<13 | e3
co:
	bA = x & 65535
	pu = base.I64_div_s(jS, int64(30))
	jT = base.I64_extend_i32_u(int32(uint32(bA) >> 13))
	if x&4096 != 0 {
		goto cp
	}
	jU = jT
cq:
	df = pu + jU + 227015
	jV = df + base.I64_extend_i32_u(base.I32_popcnt(x&4095)+348)
	if e < jV {
		goto cr
	}
	jW = jV
cs:
	if df <= e {
		goto ct
	}
	bB = 0
cu:
	bC = bB & 65535
	bD = base.I32_div_u_s(bC, int32(30))
	ah = bD + 1
	fa = base.I32_popcnt(bA&int32(int64(int32(-1)<<(uint(ah&15)%32))^int64(int32(-1)))) + ah&255*29
	if uint32(bC) < uint32(fa) {
		goto cv
	}
	fc = ah
	fd = fa
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = -1
	ai = fc + 1
	ff = base.I32_popcnt(x&int32(int64(fe<<(uint(ai&15)%32))^int64(fe))) + ai&255*29
	if uint32(ff) <= uint32(bC) {
		fc = ai
		fd = ff
		goto cw
	}
	fg = ai
	fh = fd
cx:
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(fg)
	*(*uint16)(unsafe.Add(a, uint32(ae)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(ae))) = e9
	oh = bB - fh + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+9)) = uint8(oh)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(d5)
	goto a
av:
	bt = f + 4
	jt = -2147483648
	ju = e - 1
	c7 = 146097
	jv = base.I64_div_s(ju, c7)
	jw = ju - jv*c7
	jx = jw >> 63
	jy = jx&c7 + jw
	eI = base.I32_wrap_i64(jy)
	eJ = 36524
	eK = base.I32_div_u_s(eI, eJ)
	eL = eI - eK*eJ
	eM = 65535
	eN = 1461
	eO = base.I32_div_u_s(eL&eM, eN)
	eP = (eL - eO*eN) & eM
	oc = base.I32_div_u_s(eP, int32(365))
	jz = (jx+jv)*400 + base.I64_extend_i32_u(eK*100) + base.I64_extend_i32_u(eO<<2) + base.I64_extend_i32_u(oc) + base.I64_extend_i32_u(base.B2i32(uint32(eP) < 1460)&base.B2i32(uint64(jy) < 146096))
	if jz <= jt {
		goto cy
	}
	c8 = jz
cz:
	if 2147483647 <= c8 {
		goto cA
	}
	aS = c8
cB:
	bu = base.I32_wrap_i64(aS)
	c9 = aS + 2147483999
	po = base.I64_div_u_s(c9, int64(100))
	pp = base.I64_div_u_s(c9, int64(400))
	bv = base.I32_wrap_i64(e+aS*65171+po-(pp+int64(uint64(c9)>>2))) + 16179
	if 81 <= uint32(bv&65535) {
		goto cC
	}
	eQ = bu - 1
	od = base.I32_rem_s(eQ, int32(25))
	if od != 0 {
		goto cD
	}
	eR = 15
cE:
	if eR&eQ != 0 {
		goto cF
	}
	eS = 366
cG:
	eT = bv + eS
	bw = bu - 79
cH:
	bx = (eT - 80) & 65535
	eU = bw + 78
	oe = base.I32_rem_s(eU, int32(25))
	if oe != 0 {
		goto cI
	}
	eV = 15
cJ:
	if eV&eU != 0 {
		goto cK
	}
	by = 31
cL:
	if uint32(bx) <= uint32(by) {
		goto cM
	}
	g = bx - by
	if uint32(g) < 32 {
		goto cN
	}
	if uint32(g) < 63 {
		goto cO
	}
	if uint32(g) < 94 {
		goto cP
	}
	if uint32(g) < 125 {
		goto cQ
	}
	if uint32(g) < 156 {
		goto cR
	}
	if uint32(g) < 186 {
		goto cS
	}
	if uint32(g) < 216 {
		goto cT
	}
	if uint32(g) < 246 {
		goto cU
	}
	if uint32(g) < 276 {
		goto cV
	}
	if uint32(g) < 306 {
		goto cW
	}
	of = base.B2i32(335 < uint32(g))
	if 335 < uint32(g) {
		goto cX
	}
	eW = 12
cY:
	if 335 < uint32(g) {
		goto cZ
	}
	eX = -305
c0:
	j = g + eX
	l = eW
b:
	*(*uint8)(unsafe.Add(a, uint32(bt)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(bt))) = bw
	if 255 < uint32(j) {
		goto c1
	}
	eY = j
c2:
	*(*uint8)(unsafe.Add(a, uint32(bt)+5)) = uint8(eY)
	goto a
au:
	m.StepsLeft = b - 1
	Fn337(m, f+4, e)
	a = m.M
	b = m.StepsLeft
	goto a
at:
	ab = c + 4
	jn = e - 1
	c5 = 146097
	jo = base.I64_div_s(jn, c5)
	jp = jn - jo*c5
	jq = jp >> 63
	jr = jq&c5 + jp
	er = base.I32_wrap_i64(jr)
	es = 36524
	et = base.I32_div_u_s(er, es)
	eu = er - et*es
	ev = 65535
	ew = 1461
	ex = base.I32_div_u_s(eu&ev, ew)
	ey = (eu - ex*ew) & ev
	n8 = base.I32_div_u_s(ey, int32(365))
	P = (jq+jo)*400 + base.I64_extend_i32_u(et*100) + base.I64_extend_i32_u(ex<<2) + base.I64_extend_i32_u(n8) + base.I64_extend_i32_u(base.B2i32(uint32(ey) < 1460)&base.B2i32(uint64(jr) < 146096))
	if P < -2147483648 {
		goto c3
	}
	bi = 1
	if 2147483647 < P {
		bq = bi
		br = bi
		bs = bi
		goto x
	}
	c6 = P + 2147483999
	pj = base.I64_div_u_s(c6, int64(100))
	pk = base.I64_div_u_s(c6, int64(400))
	bj = base.I32_wrap_i64(e + P*-365 + pj - (pk + int64(uint64(c6)>>2)) - 49357)
	bk = bj & 65535
	ac = base.I32_wrap_i64(P)
	bl = ac & 3
	bm = ac & 15
	eA = base.I32_rem_s(ac, int32(25))
	if eA != 0 {
		goto c4
	}
	eB = bm
c5:
	if eB != 0 {
		goto c6
	}
	eC = 60
c7:
	if uint32(eC) <= uint32(bk) {
		goto c8
	}
	n9 = base.I32_div_u_s((bj*12+361)&65533, int32(367))
	ad = n9
y:
	if ad&255 != 1 {
		goto c9
	}
	eD = 0
da:
	eG = ad
	eH = eD
db:
	*(*uint8)(unsafe.Add(a, uint32(ab)+8)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	bq = 9
	br = bj - eH
	bs = 0
x:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(ab+bq))) = uint8(br)
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if oa == 1 {
		goto dc
	}
	pl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	pm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	pn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = pl | pm<<32 | pn<<40
	goto a
as:
	i8 = e<<2 - 412957
	i9 = 1461
	ja = base.I64_div_s(i8, i9)
	u = (i8-ja*i9)>>63 + ja
	if 4294967296 <= uint64(u+2147483648) {
		goto dd
	}
	eq = base.I32_wrap_i64(u)
	n6 = base.I32_rem_s(eq, int32(4))
	n7 = base.I32_div_s(eq, int32(-4))
	je = base.I64_extend_i32_s(int32(uint32(n6)>>31)+n7) + (e + u*-365)
	jf = je - 103240
	jg = 30
	jh = base.I64_div_s(jf, jg)
	ji = (jf-jh*jg)>>63 + jh
	jj = 255
	jk = (ji + 1) & jj
	jl = (ji*226 + je + 441) & jj
	jm = u & 4294967295
de:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = jm | (jk<<32 | jl<<40)
	goto a
ar:
	m.StepsLeft = b - 1
	Fn343(m, f+4, e)
	a = m.M
	b = m.StepsLeft
	goto a
aq:
	iT = e<<2 - 412957
	iU = 1461
	iV = base.I64_div_s(iT, iU)
	t = (iT-iV*iU)>>63 + iV
	if 4294967296 <= uint64(t+2147483648) {
		goto df
	}
	ep = base.I32_wrap_i64(t)
	n3 = base.I32_rem_s(ep, int32(4))
	n4 = base.I32_div_s(ep, int32(-4))
	iZ = base.I64_extend_i32_s(int32(uint32(n3)>>31)+n4) + (e + t*-365)
	i0 = iZ - 103240
	i1 = 30
	i2 = base.I64_div_s(i0, i1)
	i3 = (i0-i2*i1)>>63 + i2
	i4 = 255
	i5 = (i3 + 1) & i4
	i6 = (i3*226 + iZ + 441) & i4
	i7 = t & 4294967295
dg:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = i7 | (i5<<32 | i6<<40)
	goto a
ap:
	m.StepsLeft = b - 1
	Fn342(m, f+4, e)
	a = m.M
	b = m.StepsLeft
	goto a
aE:
	ef = 1
	be = ef
	bf = 0
	bg = ef
	goto k
z:
	if ek != 0 {
		goto dh
	}
	el = 60
di:
	em = bd
	en = int32(uint32(bd&255*979+2094233)>>5) + el
	goto aM
aF:
	eh = a9
	goto aG
aH:
	ei = 59
	goto aI
aJ:
	if eg == 0 {
		goto dj
	}
	bc = base.I32_div_u_s((a8+base.B2i32(a9 != 0))*12+373, int32(367))
	if 2 < uint32(bc&255) {
		ek = a9
		bd = bc
		goto z
	}
	aa = bc
	goto l
dj:
	bb = base.I32_div_u_s((a8+base.B2i32(ba != 0))*12+373, int32(367))
	if uint32(bb&255) < 3 {
		aa = bb
		goto l
	}
	ek = ba
	bd = bb
	goto z
aK:
	ej = 31
	goto aL
dh:
	el = 59
	goto di
aN:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if nZ == 0 {
		cz = bh
		cA = -2147483648
		cB = 1
		goto n
	}
	goto m
df:
	n2 = base.B2i32(-2147483649 < t)
	if -2147483649 < t {
		goto dk
	}
	iW = 1
dl:
	if -2147483649 < t {
		goto dm
	}
	iX = 1
dn:
	if -2147483649 < t {
		goto do
	}
	iY = 2147483648
dp:
	i5 = iW
	i6 = iX
	i7 = iY
	goto dg
dk:
	iW = 13
	goto dl
dm:
	iX = 6
	goto dn
do:
	iY = 2147483647
	goto dp
dd:
	n5 = base.B2i32(-2147483649 < u)
	if -2147483649 < u {
		goto dq
	}
	jb = 1
dr:
	if -2147483649 < u {
		goto ds
	}
	jc = 1
dt:
	if -2147483649 < u {
		goto du
	}
	jd = 2147483648
dv:
	jk = jb
	jl = jc
	jm = jd
	goto de
dq:
	jb = 13
	goto dr
ds:
	jc = 6
	goto dt
du:
	jd = 2147483647
	goto dv
c3:
	ez = 1
	bq = ez
	br = 0
	bs = ez
	goto x
A:
	if eE != 0 {
		goto dw
	}
	eF = 60
dx:
	eG = bp
	eH = int32(uint32(bp&255*979+2094233)>>5) + eF
	goto db
c4:
	eB = bl
	goto c5
c6:
	eC = 59
	goto c7
c8:
	if eA == 0 {
		goto dy
	}
	bo = base.I32_div_u_s((bk+base.B2i32(bl != 0))*12+373, int32(367))
	if 2 < uint32(bo&255) {
		eE = bl
		bp = bo
		goto A
	}
	ad = bo
	goto y
dy:
	bn = base.I32_div_u_s((bk+base.B2i32(bm != 0))*12+373, int32(367))
	if uint32(bn&255) < 3 {
		ad = bn
		goto y
	}
	eE = bm
	bp = bn
	goto A
c9:
	eD = 31
	goto da
dw:
	eF = 59
	goto dx
dc:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ob != 0 {
		goto dz
	}
	js = 1105954078720
dA:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = js
	goto a
dz:
	js = 34138547552255
	goto dA
cy:
	c8 = jt
	goto cz
cA:
	aS = 2147483647
	goto cB
cC:
	eT = bv
	bw = bu - 78
	goto cH
cD:
	eR = 3
	goto cE
cF:
	eS = 365
	goto cG
cI:
	eV = 3
	goto cJ
cK:
	by = 30
	goto cL
cM:
	j = bx
	l = 1
	goto b
cN:
	j = g
	l = 2
	goto b
cO:
	j = g - 31
	l = 3
	goto b
cP:
	j = g - 62
	l = 4
	goto b
cQ:
	j = g - 93
	l = 5
	goto b
cR:
	j = g - 124
	l = 6
	goto b
cS:
	j = g - 155
	l = 7
	goto b
cT:
	j = g - 185
	l = 8
	goto b
cU:
	j = g - 215
	l = 9
	goto b
cV:
	j = g - 245
	l = 10
	goto b
cW:
	j = g - 275
	l = 11
	goto b
cX:
	eW = 13
	goto cY
cZ:
	eX = -335
	goto c0
c1:
	eY = 1
	goto c2
cc:
	da = 227015
	goto cd
ce:
	dc = jA
	goto cf
cg:
	Q = 2147483647
	goto ch
ci:
	ag = 3413
	goto cj
dB:
	e4 = e2 + 1
	de = base.I64_extend_i32_s(e4)
	jK = 11
	jL = de * jK
	jM = jL + 3
	aU = 30
	jN = base.I64_div_s(jM, aU)
	jO = 63
	jP = 10631
	jQ = de*jP - jP
	pt = base.I64_div_s(jQ, int64(-30))
	e5 = base.I32_wrap_i64(de*354+da+jN+(jM-jN*aU)>>(uint(jO)%64)+pt) - 41
	e6 = base.I32_extend8_s(e5)
	e7 = e6 >> 7
	jR = base.I64_rem_s(jL+14, aU)
	if uint64(jR>>(uint(jO)%64)&aU+jR) < uint64(jK) {
		goto dC
	}
	bz = 1365
dD:
	if e6 < 0 {
		goto dE
	}
	e8 = bz
dF:
	jS = jQ
	e9 = e4
	x = (e5^e7-e7)<<13 | e8
	goto co
ck:
	jI = base.I64_extend_i32_u(e1 & 7)
	if 0 <= af {
		goto dG
	}
	jJ = 0 - jI
dH:
	if ps+base.I64_extend_i32_u(base.I32_popcnt(ag)+348)+jJ+227015 <= e {
		goto dB
	}
	goto cl
dG:
	jJ = jI
	goto dH
cm:
	e3 = ag
	goto cn
dC:
	bz = 3413
	goto dD
dE:
	e8 = bz | 4096
	goto dF
cp:
	jU = 0 - jT
	goto cq
cr:
	jW = e
	goto cs
ct:
	bB = base.I32_wrap_i64(jW - df)
	goto cu
cv:
	fb = -1
	fg = ah
	fh = base.I32_popcnt(bA&int32(int64(fb<<(uint(bD&15)%32))^int64(fb))) + bD*29
	goto cx
bV:
	dh = jX
	goto bW
bX:
	jY = 2147483647
	goto bY
bZ:
	j3 = j2
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn334(m, o, bE+1)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	j4 = 10631
	px = base.I64_div_s(base.I64_extend_i32_s(fj)*j4-j4, int64(30))
	j5 = px + 227015
	al = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	j6 = base.I64_extend_i32_u(int32(uint32(al) >> 13))
	j7 = j6
	j8 = j5
	j9 = j5 + base.I64_extend_i32_u(base.I32_popcnt(al&4095)+348)
	ka = 0 - j6
	fk = al & 4096
	I = al
	fl = fj
	goto b2
b3:
	dj = ka
	goto b4
b5:
	kc = e
	goto b6
b7:
	bF = base.I32_wrap_i64(kc - kd)
	goto b8
b9:
	fn = -1
	fs = am
	ft = base.I32_popcnt(I&int32(int64(fn<<(uint(bH&15)%32))^int64(fn))) + bH*29
	goto cb
bv:
	dl = ke
	goto bw
bx:
	D = 2147483647
	goto by
bz:
	kf = 10631
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[0]))))
	ko = D*kf - kf
	z = ok
	goto bE
bA:
	bJ = 3413
	goto bB
bC:
	fx = bJ | 4096
	goto bD
bF:
	kq = 0 - kp
	goto bG
bH:
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[0]))))
	p = ol
	J = ap
	goto f
bI:
	bL = 3413
	goto bJ
bK:
	fB = bL | 4096
	goto bL
bM:
	kA = 0 - kz
	goto bN
bO:
	kC = e
	goto bP
bQ:
	bN = base.I32_wrap_i64(kC - dn)
	goto bR
bS:
	fD = -1
	fI = base.I32_popcnt(bM&int32(int64(fD<<(uint(bP&15)%32))^int64(fD))) + bP*29
	fJ = aq
	goto bU
bl:
	fS = 1
	bY = fS
	bZ = 0
	b0 = fS
	goto v
B:
	if fX != 0 {
		goto dI
	}
	fY = 60
dJ:
	fZ = bX
	f0 = int32(uint32(bX&255*979+2094233)>>5) + fY
	goto bt
bm:
	fU = bT
	goto bn
bo:
	fV = 59
	goto bp
bq:
	if fT == 0 {
		goto dK
	}
	bW = base.I32_div_u_s((bS+base.B2i32(bT != 0))*12+373, int32(367))
	if 2 < uint32(bW&255) {
		fX = bT
		bX = bW
		goto B
	}
	au = bW
	goto w
dK:
	bV = base.I32_div_u_s((bS+base.B2i32(bU != 0))*12+373, int32(367))
	if uint32(bV&255) < 3 {
		au = bV
		goto w
	}
	fX = bU
	bX = bV
	goto B
br:
	fW = 31
	goto bs
dI:
	fY = 59
	goto dJ
bu:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if oq != 0 {
		goto dL
	}
	kI = 1105954078720
dM:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = kI
	goto a
dL:
	kI = 34138547552255
	goto dM
bb:
	f9 = 1
	b9 = f9
	ca = 0
	cb = f9
	goto t
C:
	if ge != 0 {
		goto dN
	}
	gf = 60
dO:
	gg = b8
	gh = int32(uint32(b8&255*979+2094233)>>5) + gf
	goto bj
bc:
	gb = b4
	goto bd
be:
	gc = 59
	goto bf
bg:
	if ga == 0 {
		goto dP
	}
	b7 = base.I32_div_u_s((b3+base.B2i32(b4 != 0))*12+373, int32(367))
	if 2 < uint32(b7&255) {
		ge = b4
		b8 = b7
		goto C
	}
	ax = b7
	goto u
dP:
	b6 = base.I32_div_u_s((b3+base.B2i32(b5 != 0))*12+373, int32(367))
	if uint32(b6&255) < 3 {
		ax = b6
		goto u
	}
	ge = b5
	b8 = b6
	goto C
bh:
	gd = 31
	goto bi
dN:
	gf = 59
	goto dO
bk:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ou != 0 {
		goto dQ
	}
	kO = 1105954078720
dR:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = kO
	goto a
dQ:
	kO = 34138547552255
	goto dR
a1:
	gr = 1
	ck = gr
	cl = 0
	cm = gr
	goto r
D:
	if gw != 0 {
		goto dS
	}
	gx = 60
dT:
	gy = cj
	gz = int32(uint32(cj&255*979+2094233)>>5) + gx
	goto a9
a2:
	gt = cf
	goto a3
a4:
	gu = 59
	goto a5
a6:
	if gs == 0 {
		goto dU
	}
	ci = base.I32_div_u_s((ce+base.B2i32(cf != 0))*12+373, int32(367))
	if 2 < uint32(ci&255) {
		gw = cf
		cj = ci
		goto D
	}
	aA = ci
	goto s
dU:
	ch = base.I32_div_u_s((ce+base.B2i32(cg != 0))*12+373, int32(367))
	if uint32(ch&255) < 3 {
		aA = ch
		goto s
	}
	gw = cg
	cj = ch
	goto D
a7:
	gv = 31
	goto a8
dS:
	gx = 59
	goto dT
ba:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if oy != 0 {
		goto dV
	}
	kU = 1105954078720
dW:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = kU
	goto a
dV:
	kU = 34138547552255
	goto dW
aZ:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cn != 0 {
		goto dX
	}
	gA = -2147483648
dY:
	if cn != 0 {
		goto dZ
	}
	gB = 1
d0:
	if cn != 0 {
		goto d1
	}
	gC = 1
d2:
	gD = gA
	gE = gB
	gF = gC
	goto a0
dX:
	gA = 2147483647
	goto dY
dZ:
	gB = 12
	goto d0
d1:
	gC = 29
	goto d2
aO:
	gO = 1
	cw = gO
	cx = 0
	cy = gO
	goto o
E:
	if gT != 0 {
		goto d3
	}
	gU = 60
d4:
	gV = cv
	gW = int32(uint32(cv&255*979+2094233)>>5) + gU
	goto aW
aP:
	gQ = cr
	goto aQ
aR:
	gR = 59
	goto aS
aT:
	if gP == 0 {
		goto d5
	}
	cu = base.I32_div_u_s((cq+base.B2i32(cr != 0))*12+373, int32(367))
	if 2 < uint32(cu&255) {
		gT = cr
		cv = cu
		goto E
	}
	aD = cu
	goto p
d5:
	ct = base.I32_div_u_s((cq+base.B2i32(cs != 0))*12+373, int32(367))
	if uint32(ct&255) < 3 {
		aD = ct
		goto p
	}
	gT = cs
	cv = ct
	goto E
aU:
	gS = 31
	goto aV
d3:
	gU = 59
	goto d4
F:
	gZ = gY
	g0 = 12
	g1 = 31
	goto aY
q:
	gY = 2147481736
	goto F
aX:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if oG == 0 {
		goto q
	}
	gY = 2147483647
	goto F
Z:
	nB = int64(uint64(d) >> 32)
	iz = base.I32_wrap_i64(nB)
	if 3 <= uint32(iz&255) {
		goto d6
	}
	if iz&255 != 1 {
		goto d7
	}
	nD = 0
d8:
	nE = nD
d9:
	nF = base.I64_extend32_s(d)
	dW = nF + 2147483999
	qr = base.I64_div_u_s(dW, int64(100))
	qs = base.I64_div_u_s(dW, int64(400))
	m.StepsLeft = b - 1
	Fn220(m, q+4, nE+(nF*365+int64(uint64(d)>>40)&255-qr+int64(uint64(dW)>>2)+qs)-520765235)
	a = m.M
	b = m.StepsLeft
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if pb == 1 {
		goto ea
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	pd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	iF = pd
	iG = pc
	iH = pe
eb:
	nG = 255
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = base.I64_extend_i32_u(iF) | (base.I64_extend_i32_u(iG)&nG<<32 | base.I64_extend_i32_u(iH)&nG<<40)
	goto d
Y:
	aO = f + 4
	m7 = int64(uint64(d) >> 32)
	ig = base.I32_wrap_i64(m7)
	if 3 <= uint32(ig&255) {
		goto ec
	}
	if ig&255 != 1 {
		goto ed
	}
	m9 = 0
ee:
	na = m9
ef:
	nb = base.I64_extend32_s(d)
	dR = nb + 2147483999
	qk = base.I64_div_u_s(dR, int64(100))
	ql = base.I64_div_u_s(dR, int64(400))
	G = na + (nb*365 + int64(uint64(d)>>40)&255 - qk + int64(uint64(dR)>>2) + ql) - 520765235
	nc = -2147483648
	qm = base.I64_div_s(G*30-6810450, int64(10631))
	dS = base.I64_extend_i32_u(base.B2i32(227014 < G)) + qm
	if dS <= nc {
		goto eg
	}
	dT = dS
eh:
	if 2147483647 <= dT {
		goto ei
	}
	H = dT
ej:
	B = base.I32_wrap_i64(H)
	cR = B - 1300
	if base.B2i32(B <= cR)|base.B2i32(300 < uint32(cR)) == 0 {
		goto ek
	}
	ne = 11
	nf = H * ne
	ng = nf + 3
	a0 = 30
	nh = base.I64_div_s(ng, a0)
	ni = 63
	nj = 10631
	nk = H*nj - nj
	qn = base.I64_div_s(nk, int64(-30))
	ij = base.I32_wrap_i64(nh+H*98+(ng-nh*a0)>>(uint(ni)%64)+qn) - 98
	ik = base.I32_extend8_s(ij)
	il = ik >> 7
	nl = base.I64_rem_s(nf+14, a0)
	if uint64(nl>>(uint(ni)%64)&a0+nl) < uint64(ne) {
		goto el
	}
	cS = 1365
em:
	if ik < 0 {
		goto en
	}
	im = cS
eo:
	nm = nk
	C = (ij^il-il)<<13 | im
ep:
	qo = base.I64_div_s(nm, int64(30))
	if 2147483646 < dS {
		s = C
		L = B
		goto g
	}
	nn = base.I64_extend_i32_u(int32(uint32(C&57344) >> 13))
	if C&4096 != 0 {
		goto eq
	}
	no = nn
er:
	if G < qo+base.I64_extend_i32_u(base.I32_popcnt(C&4095)+348)+no+227015 {
		s = C
		L = B
		goto g
	}
	cT = B - 1299
	aP = B + 1
	if base.B2i32(aP <= cT)|base.B2i32(300 < uint32(cT)) == 0 {
		goto es
	}
	dU = base.I64_extend_i32_s(aP)
	np = 11
	nq = dU * np
	nr = nq + 3
	a1 = 30
	ns = base.I64_div_s(nr, a1)
	nt = 63
	nu = 10631
	qp = base.I64_div_s(dU*nu-nu, int64(-30))
	in = base.I32_wrap_i64(dU*98+ns+(nr-ns*a1)>>(uint(nt)%64)+qp) - 98
	io = base.I32_extend8_s(in)
	ip = io >> 7
	nv = base.I64_rem_s(nq+14, a1)
	if uint64(nv>>(uint(nt)%64)&a1+nv) < uint64(np) {
		goto et
	}
	cU = 1365
eu:
	if io < 0 {
		goto ev
	}
	iq = cU
ew:
	s = (in^ip-ip)<<13 | iq
	L = aP
g:
	cV = s & 65535
	nw = 10631
	qq = base.I64_div_s(base.I64_extend_i32_s(L)*nw-nw, int64(30))
	nx = base.I64_extend_i32_u(int32(uint32(cV) >> 13))
	if s&4096 != 0 {
		goto ex
	}
	ny = nx
ey:
	dV = qq + ny + 227015
	nz = dV + base.I64_extend_i32_u(base.I32_popcnt(s&4095)+348)
	if G < nz {
		goto ez
	}
	nA = nz
eA:
	if dV <= G {
		goto eB
	}
	cW = 0
eC:
	cX = cW & 65535
	cY = base.I32_div_u_s(cX, int32(30))
	aQ = cY + 1
	ir = base.I32_popcnt(cV&int32(int64(int32(-1)<<(uint(aQ&15)%32))^int64(int32(-1)))) + aQ&255*29
	if uint32(cX) < uint32(ir) {
		goto eD
	}
	it = ir
	iu = aQ
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = -1
	aR = iu + 1
	iw = base.I32_popcnt(s&int32(int64(iv<<(uint(aR&15)%32))^int64(iv))) + aR&255*29
	if uint32(iw) <= uint32(cX) {
		it = iw
		iu = aR
		goto eE
	}
	ix = it
	iy = aR
eF:
	*(*uint8)(unsafe.Add(a, uint32(aO)+8)) = uint8(iy)
	*(*uint16)(unsafe.Add(a, uint32(aO)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(aO))) = L
	o9 = cW - ix + 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+9)) = uint8(o9)
	goto d
X:
	aJ = f + 4
	mL = int64(uint64(d) >> 32)
	h0 = base.I32_wrap_i64(mL)
	if 3 <= uint32(h0&255) {
		goto eG
	}
	if h0&255 != 1 {
		goto eH
	}
	mN = 0
eI:
	mO = mN
eJ:
	mP = base.I64_extend32_s(d)
	dM = mP + 2147483999
	qf = base.I64_div_u_s(dM, int64(100))
	qg = base.I64_div_u_s(dM, int64(400))
	F = mO + (mP*365 + int64(uint64(d)>>40)&255 - qf + int64(uint64(dM)>>2) + qg) - 520765235
	o4 = m.G0
	r = o4 - 16
	m.G0 = r
	mQ = -2147483648
	qh = base.I64_div_s(F*30-6810450, int64(10631))
	dN = base.I64_extend_i32_u(base.B2i32(227014 < F)) + qh
	if dN <= mQ {
		goto eK
	}
	dO = dN
eL:
	if 2147483647 <= dO {
		goto eM
	}
	mR = dO
eN:
	m.StepsLeft = b - 1
	Fn334(m, r+8, base.I32_wrap_i64(mR))
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	h3 = aK & 4096
	cN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	mS = 10631
	qi = base.I64_div_s(base.I64_extend_i32_s(cN)*mS-mS, int64(30))
	mT = qi + 227015
	mU = mT + base.I64_extend_i32_u(base.I32_popcnt(aK&4095)+348)
	dP = base.I64_extend_i32_u(int32(uint32(aK) >> 13))
	mV = 0 - dP
	if h3 != 0 {
		goto eO
	}
	mW = dP
eP:
	if base.B2i32(2147483646 < dN)|base.B2i32(F < mU+mW) == 0 {
		goto eQ
	}
	m0 = dP
	m1 = mT
	m2 = mU
	m3 = mV
	h5 = h3
	K = aK
	h6 = cN
eR:
	if h5 != 0 {
		goto eS
	}
	dQ = m0
eT:
	m4 = m2 + dQ
	if F < m4 {
		goto eU
	}
	m5 = m4
eV:
	m6 = dQ + m1
	if m6 <= F {
		goto eW
	}
	cO = 0
eX:
	cP = cO & 65535
	cQ = base.I32_div_u_s(cP, int32(30))
	aM = cQ + 1
	h7 = base.I32_popcnt(K&int32(int64(int32(-1)<<(uint(aM&15)%32))^int64(int32(-1)))) + aM&255*29
	if uint32(cP) < uint32(h7) {
		goto eY
	}
	h9 = aM
	ia = h7
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = -1
	aN = h9 + 1
	ic = base.I32_popcnt(K&int32(int64(ib<<(uint(aN&15)%32))^int64(ib))) + aN&255*29
	if uint32(ic) <= uint32(cP) {
		h9 = aN
		ia = ic
		goto eZ
	}
	id = aN
	ie = ia
e0:
	*(*uint8)(unsafe.Add(a, uint32(aJ)+8)) = uint8(id)
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h6
	o5 = cO - ie + 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+9)) = uint8(o5)
	m.G0 = r + 16
	goto d
W:
	aE = f + 4
	mj = int64(uint64(d) >> 32)
	hE = base.I32_wrap_i64(mj)
	if 3 <= uint32(hE&255) {
		goto e1
	}
	if hE&255 != 1 {
		goto e2
	}
	ml = 0
e3:
	mm = ml
e4:
	mn = base.I64_extend32_s(d)
	dF = mn + 2147483999
	p8 = base.I64_div_u_s(dF, int64(100))
	p9 = base.I64_div_u_s(dF, int64(400))
	E = mm + (mn*365 + int64(uint64(d)>>40)&255 - p8 + int64(uint64(dF)>>2) + p9) - 520765235
	if g2&1 != 0 {
		goto e5
	}
	dG = 227014
e6:
	mo = -2147483648
	qa = base.I64_div_s(E*30-6810450, int64(10631))
	dH = base.I64_extend_i32_u(base.B2i32(227014 < E)) + qa
	if dH <= mo {
		goto e7
	}
	dI = dH
e8:
	if 2147483647 <= dI {
		goto e9
	}
	V = dI
fa:
	mp = 11
	mq = V * mp
	mr = mq + 3
	aY = 30
	ms = base.I64_div_s(mr, aY)
	mt = 63
	mu = 10631
	dJ = V*mu - mu
	qb = base.I64_div_s(dJ, int64(-30))
	hH = base.I32_wrap_i64(dG+V*354+ms+(mr-ms*aY)>>(uint(mt)%64)+qb) - 297
	aF = base.I32_extend8_s(hH)
	hI = aF >> 7
	hJ = hH ^ hI - hI
	o1 = base.B2i32(0 <= aF)
	mv = base.I64_rem_s(mq+14, aY)
	if uint64(mv>>(uint(mt)%64)&aY+mv) < uint64(mp) {
		goto fb
	}
	aG = 1365
fc:
	qc = base.I64_div_s(dJ, int64(30))
	hK = base.I32_wrap_i64(V)
	if dH <= 2147483646 {
		goto fd
	}
fe:
	if 0 <= aF {
		goto ff
	}
	hL = aG | 4096
fg:
	mG = dJ
	hR = hK
	A = hJ&255<<13 | hL
fh:
	cJ = A & 65535
	qe = base.I64_div_s(mG, int64(30))
	mH = base.I64_extend_i32_u(int32(uint32(cJ) >> 13))
	if A&4096 != 0 {
		goto fi
	}
	mI = mH
fj:
	dL = qe + mI + 227015
	mJ = dL + base.I64_extend_i32_u(base.I32_popcnt(A&4095)+348)
	if E < mJ {
		goto fk
	}
	mK = mJ
fl:
	if dL <= E {
		goto fm
	}
	cK = 0
fn:
	cL = cK & 65535
	cM = base.I32_div_u_s(cL, int32(30))
	aH = cM + 1
	hS = base.I32_popcnt(cJ&int32(int64(int32(-1)<<(uint(aH&15)%32))^int64(int32(-1)))) + aH&255*29
	if uint32(cL) < uint32(hS) {
		goto fo
	}
	hU = aH
	hV = hS
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = -1
	aI = hU + 1
	hX = base.I32_popcnt(A&int32(int64(hW<<(uint(aI&15)%32))^int64(hW))) + aI&255*29
	if uint32(hX) <= uint32(cL) {
		hU = aI
		hV = hX
		goto fp
	}
	hY = aI
	hZ = hV
fq:
	*(*uint8)(unsafe.Add(a, uint32(aE)+8)) = uint8(hY)
	*(*uint16)(unsafe.Add(a, uint32(aE)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(aE))) = hR
	o2 = cK - hZ + 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+9)) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g2)
	goto d
V:
	cC = f + 4
	l5 = int64(uint64(d) >> 32)
	hk = base.I32_wrap_i64(l5)
	if 3 <= uint32(hk&255) {
		goto fr
	}
	if hk&255 != 1 {
		goto fs
	}
	l7 = 0
ft:
	l8 = l7
fu:
	l9 = base.I64_extend32_s(d)
	dB = l9 + 2147483999
	p4 = base.I64_div_u_s(dB, int64(100))
	ma = 400
	p5 = base.I64_div_u_s(dB, ma)
	mb = l8 + (l9*365 + int64(uint64(d)>>40)&255 - p4 + int64(uint64(dB)>>2) + p5) - 520765235
	mc = -2147483648
	md = mb - 1
	dC = 146097
	me = base.I64_div_s(md, dC)
	mf = md - me*dC
	mg = mf >> 63
	mh = mg&dC + mf
	hn = base.I32_wrap_i64(mh)
	ho = 36524
	hp = base.I32_div_u_s(hn, ho)
	hq = hn - hp*ho
	hr = 65535
	hs = 1461
	ht = base.I32_div_u_s(hq&hr, hs)
	hu = (hq - ht*hs) & hr
	oW = base.I32_div_u_s(hu, int32(365))
	mi = (mg+me)*ma + base.I64_extend_i32_u(hp*100) + base.I64_extend_i32_u(ht<<2) + base.I64_extend_i32_u(oW) + base.I64_extend_i32_u(base.B2i32(uint32(hu) < 1460)&base.B2i32(uint64(mh) < 146096))
	if mi <= mc {
		goto fv
	}
	dD = mi
fw:
	if 2147483647 <= dD {
		goto fx
	}
	aX = dD
fy:
	cD = base.I32_wrap_i64(aX)
	dE = aX + 2147483999
	p6 = base.I64_div_u_s(dE, int64(100))
	p7 = base.I64_div_u_s(dE, int64(400))
	cE = base.I32_wrap_i64(mb+aX*65171+p6-(p7+int64(uint64(dE)>>2))) + 16179
	if 81 <= uint32(cE&65535) {
		goto fz
	}
	hv = cD - 1
	oX = base.I32_rem_s(hv, int32(25))
	if oX != 0 {
		goto fA
	}
	hw = 15
fB:
	if hw&hv != 0 {
		goto fC
	}
	hx = 366
fD:
	hy = cE + hx
	cF = cD - 79
fE:
	cG = (hy - 80) & 65535
	hz = cF + 78
	oY = base.I32_rem_s(hz, int32(25))
	if oY != 0 {
		goto fF
	}
	hA = 15
fG:
	if hA&hz != 0 {
		goto fH
	}
	cH = 31
fI:
	if uint32(cG) <= uint32(cH) {
		goto fJ
	}
	h = cG - cH
	if uint32(h) < 32 {
		goto fK
	}
	if uint32(h) < 63 {
		goto fL
	}
	if uint32(h) < 94 {
		goto fM
	}
	if uint32(h) < 125 {
		goto fN
	}
	if uint32(h) < 156 {
		goto fO
	}
	if uint32(h) < 186 {
		goto fP
	}
	if uint32(h) < 216 {
		goto fQ
	}
	if uint32(h) < 246 {
		goto fR
	}
	if uint32(h) < 276 {
		goto fS
	}
	if uint32(h) < 306 {
		goto fT
	}
	oZ = base.B2i32(335 < uint32(h))
	if 335 < uint32(h) {
		goto fU
	}
	hB = 12
fV:
	if 335 < uint32(h) {
		goto fW
	}
	hC = -305
fX:
	k = h + hC
	n = hB
c:
	*(*uint8)(unsafe.Add(a, uint32(cC)+4)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(cC))) = cF
	if 255 < uint32(k) {
		goto fY
	}
	hD = k
fZ:
	*(*uint8)(unsafe.Add(a, uint32(cC)+5)) = uint8(hD)
	goto d
U:
	lV = int64(uint64(d) >> 32)
	hh = base.I32_wrap_i64(lV)
	if 3 <= uint32(hh&255) {
		goto f0
	}
	if hh&255 != 1 {
		goto f1
	}
	lX = 0
f2:
	lY = lX
f3:
	lZ = base.I64_extend32_s(d)
	dA = lZ + 2147483999
	p2 = base.I64_div_u_s(dA, int64(100))
	p3 = base.I64_div_u_s(dA, int64(400))
	m.StepsLeft = b - 1
	Fn337(m, f+4, lY+(lZ*365+int64(uint64(d)>>40)&255-p2+int64(uint64(dA)>>2)+p3)-520765235)
	a = m.M
	b = m.StepsLeft
	goto d
T:
	lz = int64(uint64(d) >> 32)
	hd = base.I32_wrap_i64(lz)
	if 3 <= uint32(hd&255) {
		goto f4
	}
	if hd&255 != 1 {
		goto f5
	}
	lB = 0
f6:
	lC = lB
f7:
	lD = base.I64_extend32_s(d)
	dz = lD + 2147483999
	p0 = base.I64_div_u_s(dz, int64(100))
	lE = 2
	p1 = base.I64_div_u_s(dz, int64(400))
	lF = lC + (lD*365 + int64(uint64(d)>>40)&255 - p0 + int64(uint64(dz)>>(uint(lE)%64)) + p1) - 520765235
	lG = lF<<(uint(lE)%64) - 412957
	lH = 1461
	lI = base.I64_div_s(lG, lH)
	w = (lG-lI*lH)>>63 + lI
	if 4294967296 <= uint64(w+2147483648) {
		goto f8
	}
	hg = base.I32_wrap_i64(w)
	oS = base.I32_rem_s(hg, int32(4))
	oT = base.I32_div_s(hg, int32(-4))
	lM = base.I64_extend_i32_s(int32(uint32(oS)>>31)+oT) + (lF + w*-365)
	lN = lM - 103240
	lO = 30
	lP = base.I64_div_s(lN, lO)
	lQ = (lN-lP*lO)>>63 + lP
	lR = 255
	lS = (lQ + 1) & lR
	lT = (lQ*226 + lM + 441) & lR
	lU = w & 4294967295
f9:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = lU | (lS<<32 | lT<<40)
	goto d
S:
	lu = int64(uint64(d) >> 32)
	ha = base.I32_wrap_i64(lu)
	if 3 <= uint32(ha&255) {
		goto ga
	}
	if ha&255 != 1 {
		goto gb
	}
	lw = 0
gc:
	lx = lw
gd:
	ly = base.I64_extend32_s(d)
	dy = ly + 2147483999
	pY = base.I64_div_u_s(dy, int64(100))
	pZ = base.I64_div_u_s(dy, int64(400))
	m.StepsLeft = b - 1
	Fn343(m, f+4, lx+(ly*365+int64(uint64(d)>>40)&255-pY+int64(uint64(dy)>>2)+pZ)-520765235)
	a = m.M
	b = m.StepsLeft
	goto d
R:
	k8 = int64(uint64(d) >> 32)
	g6 = base.I32_wrap_i64(k8)
	if 3 <= uint32(g6&255) {
		goto ge
	}
	if g6&255 != 1 {
		goto gf
	}
	la = 0
gg:
	lb = la
gh:
	lc = base.I64_extend32_s(d)
	dx = lc + 2147483999
	pW = base.I64_div_u_s(dx, int64(100))
	ld = 2
	pX = base.I64_div_u_s(dx, int64(400))
	le = lb + (lc*365 + int64(uint64(d)>>40)&255 - pW + int64(uint64(dx)>>(uint(ld)%64)) + pX) - 520765235
	lf = le<<(uint(ld)%64) - 412957
	lg = 1461
	lh = base.I64_div_s(lf, lg)
	v = (lf-lh*lg)>>63 + lh
	if 4294967296 <= uint64(v+2147483648) {
		goto gi
	}
	g9 = base.I32_wrap_i64(v)
	oN = base.I32_rem_s(g9, int32(4))
	oO = base.I32_div_s(g9, int32(-4))
	ll = base.I64_extend_i32_s(int32(uint32(oN)>>31)+oO) + (le + v*-365)
	lm = ll - 103240
	ln = 30
	lo = base.I64_div_s(lm, ln)
	lp = (lm-lo*ln)>>63 + lo
	lq = 255
	lr = (lp + 1) & lq
	ls = (lp*226 + ll + 441) & lq
	lt = v & 4294967295
gj:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = lt | (lr<<32 | ls<<40)
	goto d
Q:
	k3 = int64(uint64(d) >> 32)
	g3 = base.I32_wrap_i64(k3)
	if 3 <= uint32(g3&255) {
		goto gk
	}
	if g3&255 != 1 {
		goto gl
	}
	k5 = 0
gm:
	k6 = k5
gn:
	k7 = base.I64_extend32_s(d)
	dw = k7 + 2147483999
	pU = base.I64_div_u_s(dw, int64(100))
	pV = base.I64_div_u_s(dw, int64(400))
	m.StepsLeft = b - 1
	Fn342(m, f+4, k6+(k7*365+int64(uint64(d)>>40)&255-pU+int64(uint64(dw)>>2)+pV)-520765235)
	a = m.M
	b = m.StepsLeft
	goto d
gk:
	g4 = base.I32_wrap_i64(d)
	oK = base.I32_rem_s(g4, int32(25))
	if oK != 0 {
		goto gp
	}
	g5 = 15
gq:
	if g5&g4 != 0 {
		goto gr
	}
	k4 = 60
gs:
	k6 = (int64(uint64(k3&255*979+2094233)>>5) + k4) & 65535
	goto gn
gp:
	g5 = 3
	goto gq
gr:
	k4 = 59
	goto gs
gl:
	k5 = 31
	goto gm
ge:
	g7 = base.I32_wrap_i64(d)
	oL = base.I32_rem_s(g7, int32(25))
	if oL != 0 {
		goto gt
	}
	g8 = 15
gu:
	if g8&g7 != 0 {
		goto gv
	}
	k9 = 60
gw:
	lb = (int64(uint64(k8&255*979+2094233)>>5) + k9) & 65535
	goto gh
gt:
	g8 = 3
	goto gu
gv:
	k9 = 59
	goto gw
gf:
	la = 31
	goto gg
gi:
	oM = base.B2i32(-2147483649 < v)
	if -2147483649 < v {
		goto gx
	}
	li = 1
gy:
	if -2147483649 < v {
		goto gz
	}
	lj = 1
gA:
	if -2147483649 < v {
		goto gB
	}
	lk = 2147483648
gC:
	lr = li
	ls = lj
	lt = lk
	goto gj
gx:
	li = 13
	goto gy
gz:
	lj = 6
	goto gA
gB:
	lk = 2147483647
	goto gC
ga:
	hb = base.I32_wrap_i64(d)
	oP = base.I32_rem_s(hb, int32(25))
	if oP != 0 {
		goto gD
	}
	hc = 15
gE:
	if hc&hb != 0 {
		goto gF
	}
	lv = 60
gG:
	lx = (int64(uint64(lu&255*979+2094233)>>5) + lv) & 65535
	goto gd
gD:
	hc = 3
	goto gE
gF:
	lv = 59
	goto gG
gb:
	lw = 31
	goto gc
f4:
	he = base.I32_wrap_i64(d)
	oQ = base.I32_rem_s(he, int32(25))
	if oQ != 0 {
		goto gH
	}
	hf = 15
gI:
	if hf&he != 0 {
		goto gJ
	}
	lA = 60
gK:
	lC = (int64(uint64(lz&255*979+2094233)>>5) + lA) & 65535
	goto f7
gH:
	hf = 3
	goto gI
gJ:
	lA = 59
	goto gK
f5:
	lB = 31
	goto f6
f8:
	oR = base.B2i32(-2147483649 < w)
	if -2147483649 < w {
		goto gL
	}
	lJ = 1
gM:
	if -2147483649 < w {
		goto gN
	}
	lK = 1
gO:
	if -2147483649 < w {
		goto gP
	}
	lL = 2147483648
gQ:
	lS = lJ
	lT = lK
	lU = lL
	goto f9
gL:
	lJ = 13
	goto gM
gN:
	lK = 6
	goto gO
gP:
	lL = 2147483647
	goto gQ
f0:
	hi = base.I32_wrap_i64(d)
	oU = base.I32_rem_s(hi, int32(25))
	if oU != 0 {
		goto gR
	}
	hj = 15
gS:
	if hj&hi != 0 {
		goto gT
	}
	lW = 60
gU:
	lY = (int64(uint64(lV&255*979+2094233)>>5) + lW) & 65535
	goto f3
gR:
	hj = 3
	goto gS
gT:
	lW = 59
	goto gU
f1:
	lX = 31
	goto f2
fr:
	hl = base.I32_wrap_i64(d)
	oV = base.I32_rem_s(hl, int32(25))
	if oV != 0 {
		goto gV
	}
	hm = 15
gW:
	if hm&hl != 0 {
		goto gX
	}
	l6 = 60
gY:
	l8 = (int64(uint64(l5&255*979+2094233)>>5) + l6) & 65535
	goto fu
gV:
	hm = 3
	goto gW
gX:
	l6 = 59
	goto gY
fs:
	l7 = 31
	goto ft
fv:
	dD = mc
	goto fw
fx:
	aX = 2147483647
	goto fy
fz:
	hy = cE
	cF = cD - 78
	goto fE
fA:
	hw = 3
	goto fB
fC:
	hx = 365
	goto fD
fF:
	hA = 3
	goto fG
fH:
	cH = 30
	goto fI
fJ:
	k = cG
	n = 1
	goto c
fK:
	k = h
	n = 2
	goto c
fL:
	k = h - 31
	n = 3
	goto c
fM:
	k = h - 62
	n = 4
	goto c
fN:
	k = h - 93
	n = 5
	goto c
fO:
	k = h - 124
	n = 6
	goto c
fP:
	k = h - 155
	n = 7
	goto c
fQ:
	k = h - 185
	n = 8
	goto c
fR:
	k = h - 215
	n = 9
	goto c
fS:
	k = h - 245
	n = 10
	goto c
fT:
	k = h - 275
	n = 11
	goto c
fU:
	hB = 13
	goto fV
fW:
	hC = -335
	goto fX
fY:
	hD = 1
	goto fZ
e1:
	hF = base.I32_wrap_i64(d)
	o0 = base.I32_rem_s(hF, int32(25))
	if o0 != 0 {
		goto gZ
	}
	hG = 15
g0:
	if hG&hF != 0 {
		goto g1
	}
	mk = 60
g2:
	mm = (int64(uint64(mj&255*979+2094233)>>5) + mk) & 65535
	goto e4
gZ:
	hG = 3
	goto g0
g1:
	mk = 59
	goto g2
e2:
	ml = 31
	goto e3
e5:
	dG = 227015
	goto e6
e7:
	dI = mo
	goto e8
e9:
	V = 2147483647
	goto fa
fb:
	aG = 3413
	goto fc
g3:
	hM = hK + 1
	dK = base.I64_extend_i32_s(hM)
	my = 11
	mz = dK * my
	mA = mz + 3
	aZ = 30
	mB = base.I64_div_s(mA, aZ)
	mC = 63
	mD = 10631
	mE = dK*mD - mD
	qd = base.I64_div_s(mE, int64(-30))
	hN = base.I32_wrap_i64(dK*354+dG+mB+(mA-mB*aZ)>>(uint(mC)%64)+qd) - 41
	hO = base.I32_extend8_s(hN)
	hP = hO >> 7
	mF = base.I64_rem_s(mz+14, aZ)
	if uint64(mF>>(uint(mC)%64)&aZ+mF) < uint64(my) {
		goto g4
	}
	cI = 1365
g5:
	if hO < 0 {
		goto g6
	}
	hQ = cI
g7:
	mG = mE
	hR = hM
	A = (hN^hP-hP)<<13 | hQ
	goto fh
fd:
	mw = base.I64_extend_i32_u(hJ & 7)
	if 0 <= aF {
		goto g8
	}
	mx = 0 - mw
g9:
	if qc+base.I64_extend_i32_u(base.I32_popcnt(aG)+348)+mx+227015 <= E {
		goto g3
	}
	goto fe
g8:
	mx = mw
	goto g9
ff:
	hL = aG
	goto fg
g4:
	cI = 3413
	goto g5
g6:
	hQ = cI | 4096
	goto g7
fi:
	mI = 0 - mH
	goto fj
fk:
	mK = E
	goto fl
fm:
	cK = base.I32_wrap_i64(mK - dL)
	goto fn
fo:
	hT = -1
	hY = aH
	hZ = base.I32_popcnt(cJ&int32(int64(hT<<(uint(cM&15)%32))^int64(hT))) + cM*29
	goto fq
eG:
	h1 = base.I32_wrap_i64(d)
	o3 = base.I32_rem_s(h1, int32(25))
	if o3 != 0 {
		goto ha
	}
	h2 = 15
hb:
	if h2&h1 != 0 {
		goto hc
	}
	mM = 60
hd:
	mO = (int64(uint64(mL&255*979+2094233)>>5) + mM) & 65535
	goto eJ
ha:
	h2 = 3
	goto hb
hc:
	mM = 59
	goto hd
eH:
	mN = 31
	goto eI
eK:
	dO = mQ
	goto eL
eM:
	mR = 2147483647
	goto eN
eO:
	mW = mV
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn334(m, r, cN+1)
	a = m.M
	b = m.StepsLeft
	h4 = *(*int32)(unsafe.Add(a, uint32(r)))
	mX = 10631
	qj = base.I64_div_s(base.I64_extend_i32_s(h4)*mX-mX, int64(30))
	mY = qj + 227015
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	mZ = base.I64_extend_i32_u(int32(uint32(aL) >> 13))
	m0 = mZ
	m1 = mY
	m2 = mY + base.I64_extend_i32_u(base.I32_popcnt(aL&4095)+348)
	m3 = 0 - mZ
	h5 = aL & 4096
	K = aL
	h6 = h4
	goto eR
eS:
	dQ = m3
	goto eT
eU:
	m5 = F
	goto eV
eW:
	cO = base.I32_wrap_i64(m5 - m6)
	goto eX
eY:
	h8 = -1
	id = aM
	ie = base.I32_popcnt(K&int32(int64(h8<<(uint(cQ&15)%32))^int64(h8))) + cQ*29
	goto e0
ec:
	ih = base.I32_wrap_i64(d)
	o6 = base.I32_rem_s(ih, int32(25))
	if o6 != 0 {
		goto he
	}
	ii = 15
hf:
	if ii&ih != 0 {
		goto hg
	}
	m8 = 60
hh:
	na = (int64(uint64(m7&255*979+2094233)>>5) + m8) & 65535
	goto ef
he:
	ii = 3
	goto hf
hg:
	m8 = 59
	goto hh
ed:
	m9 = 31
	goto ee
eg:
	dT = nc
	goto eh
ei:
	H = 2147483647
	goto ej
ek:
	nd = 10631
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[0]))))
	nm = H*nd - nd
	C = o7
	goto ep
el:
	cS = 3413
	goto em
en:
	im = cS | 4096
	goto eo
eq:
	no = 0 - nn
	goto er
es:
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[0]))))
	s = o8
	L = aP
	goto g
et:
	cU = 3413
	goto eu
ev:
	iq = cU | 4096
	goto ew
ex:
	ny = 0 - nx
	goto ey
ez:
	nA = G
	goto eA
eB:
	cW = base.I32_wrap_i64(nA - dV)
	goto eC
eD:
	is = -1
	ix = base.I32_popcnt(cV&int32(int64(is<<(uint(cY&15)%32))^int64(is))) + cY*29
	iy = aQ
	goto eF
d6:
	iA = base.I32_wrap_i64(d)
	pa = base.I32_rem_s(iA, int32(25))
	if pa != 0 {
		goto hi
	}
	iB = 15
hj:
	if iB&iA != 0 {
		goto hk
	}
	nC = 60
hl:
	nE = (int64(uint64(nB&255*979+2094233)>>5) + nC) & 65535
	goto d9
hi:
	iB = 3
	goto hj
hk:
	nC = 59
	goto hl
d7:
	nD = 31
	goto d8
ea:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if cZ != 0 {
		goto hm
	}
	iC = -2147483648
hn:
	if cZ != 0 {
		goto ho
	}
	iD = 1
hp:
	if cZ != 0 {
		goto hq
	}
	iE = 1
hr:
	iF = iC
	iG = iD
	iH = iE
	goto eb
hm:
	iC = 2147483647
	goto hn
ho:
	iD = 12
	goto hp
hq:
	iE = 29
	goto hr
}
func Fn2671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, er, c, ag, es, t, cc, cd, et, ce, cf, eu, ev, cg, ew, ex int32
	var a9, ey, ba, bb, ez, f, ch, ci, cj, ah, ck, eA, eB, eC, bc, eD int32
	var bd, eE, eF, eG, eH, eI, ai, eJ, eK, eL, eM, eN, aj, eO, cl, ak int32
	var z, cm, eP, eQ, eR, al, eS, eT, am, be, bf, bg, eU, eV, bh, eW int32
	var eX, p, eY, eZ, e0, e1, cn, co, e2, cp, cq, e3, e4, cr, cs, A int32
	var B, ct, an, e5, e6, e7, cu, ao, e8, e9, fa, fb, fc, fd, fe, bi int32
	var cv, cw, ff, cx, cy, cz, fg, fh, bj, u, fi, bk, fj, bl, fk, fl int32
	var g, cA, cB, cC, ap, cD, fm, fn, fo, bm, fp, bn, fq, fr, fs, ft int32
	var fu, aq, fv, fw, fx, fy, fz, ar, fA, cE, as, cF, cG, fB, cH, cI int32
	var cJ, fC, cK, fD, cL, fE, cM, cN, fF, J, fG, K, cO, cP, fH, cQ int32
	var cR, fI, fJ, cS, cT, bo, cU, L, cV, bp, fK, cW, fL, fM, cX, x int32
	var cY, fN, fO, bq, cZ, br, c0, c1, c2, fP, N, fQ, H, c3, c4, c5 int32
	var at, au, fR, fS, av, bs, c6, c7, fT, fU, fV, bt, fW, O, c8, c9 int32
	var fX, fY, da, db, P, bu, fZ, dc, f0, f1, f2, f3, f4, C, dd, f5 int32
	var de, f6, aw, f7, f8, ax, bv, bw, bx, f9, ga, by, gb, gc, v, ay int32
	var gd, ge, gf, gg, gh, df, az, dg, dh, gi, Q, di, dj, gj, dk, dl int32
	var gk, gl, dm, dn, bz, gm, R, do, dp, gn, dq, dr, gp, gq, ds, dt int32
	var bA, aA, aB, D, d, gr, bB, gs, du, bC, gt, gu, h, dv, dw, dx int32
	var k, dy, gv, gw, gx, bD, gy, bE, gz, gA, gB, gC, gD, aC, gE, gF int32
	var gG, gH, gI, aD, gJ, dz, aE, aF, dA, gK, aG, S, gL, dB, dC, E int32
	var gM, aH, bF, aI, gN, T, U, gO, aJ, V, dD, W, gP, gQ, dE, dF int32
	var dG, bG, aK, X, gR, dH, Y, bH, dI, gS, gT, dJ, dK, dL, bI, dM int32
	var I, bJ, dN, dO, gU, dP, dQ, gV, gW, dR, bK, gX, gY, gZ, dS, aL int32
	var aM, g0, g1, aN, bL, bM, bN, g2, g3, bO, g4, g5, l, g6, g7, g8 int32
	var g9, i, dT, aO, ha, hb, hc, dU, aP, hd, he, hf, hg, hh, hi, hj int32
	var Z, hk, hl, aa, hm, hn, ho, aQ, hp, hq, aR, bP, bQ, bR, hr, hs int32
	var bS, ht, hu, q, hv, hw, hx, y, dV, aS, hy, hz, aT, bT, bU, bV int32
	var hA, hB, bW, hC, hD, e, hE, hF, hG, hH, hI, hJ, bX, hK, dW, ab int32
	var dX, bY, hL, dY, hM, hN, dZ, n, o, d0, aU, hO, hP, hQ, d1, aV int32
	var hR, hS, hT, hU, hV, hW, hX, hY, aW, d2, d3, d4, hZ, d5, d6, h0 int32
	var h1, d7, h2, h3, h4, bZ, h5, b0, h6, h7, j, d8, d9, ea, F, eb int32
	var h8, h9, ia, b1, ib, b2, ic, id, ie, ig, ih, aX, ii, ij, ik, il int32
	var im, aY, in, ec, aZ, a0, ed, io, b3, ip, ac, iq, ir, is, a1, it int32
	var iu, a2, b4, b5, b6, iv, iw, b7, ix, iy, r, iz, iA, iB, ad, iC int32
	var ae, ee, ef, iD, eg, eh, iE, iF, ei, ej, a3, a4, ek, a5, iG, iH int32
	var iI, el, a6, iJ, iK, iL, iM, iN, iO, iP, iQ, em, iR, af, en, a7 int32
	var iS, iT, a8, b8, b9, ca, iU, iV, cb, iW, iX, s, eo, iY, iZ, i0 int32
	var w int32
	var i1, i2, i3, i4, ep, i5, i6, i7, i8, i9, ja, jb, jc, jd, eq, je int64
	G = 0
	er = m.G0
	c = er - 112
	m.G0 = c
	ag = l0 + 628
	es = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(ag+es<<5))))
	t = l0 + 948
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cc != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	eu = Fn3324(m, t, c+60, 2)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto U
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	cg = ev
V:
	if cg&255 == 13 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 202, 0, 1)
	a = m.M
	b = m.StepsLeft
U:
	w = 0
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return w
W:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i2 = *(*int64)(unsafe.Add(a, uint32(ag+ew<<5)))
	ex = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(ex)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = a9 + 16
	ey = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = c + 60
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ez)+80))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+36))
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(ch)+36)) = cj
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba + 20
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cj == ah {
		goto X
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if bc == 0 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)+140))
	aj = *(*int32)(unsafe.Add(a, uint32(eN+bc<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = bc - 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+392)))
	if eO == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cl == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryFill(m, aj, int32(0), int32(393))
	ak = aj
o:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ak
	if ak == 0 {
		A = G
		B = bb
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn2641(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		A = G
		B = z
		goto d
	}
	cm = c + 60
	m.StepsLeft = b - 1
	eP = Fn2617(m, l0, cm)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		A = G
		B = z
		goto d
	}
	m.StepsLeft = b - 1
	Fn2678(m, c+104, l0, cm)
	a = m.M
	b = m.StepsLeft
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if eQ == 0 {
		A = G
		B = z
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eS = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if uint32(eS) <= 27 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bf = (0-be)&7 + be
	bg = bf + 28
	eU = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.B2i32(uint32(eU) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bg
	if bf != 0 {
		p = bf
		goto q
	}
p:
	m.StepsLeft = b - 1
	eV = Fn2611(m, al, 28)
	a = m.M
	b = m.StepsLeft
	bh = eV
aa:
	if bh != 0 {
		p = bh
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(eW)+73)) = uint8(eX)
	A = G
	B = z
d:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ct != 0 {
		goto ab
	}
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cu != 0 {
		goto ad
	}
ae:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	bi = 0
	if A == bi {
		w = bi
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cv != 0 {
		goto af
	}
	cz = 0
	m.StepsLeft = b - 1
	fg = Fn3324(m, t, c+59, cz)
	a = m.M
	b = m.StepsLeft
	if fg == cz {
		w = bi
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	bj = fh
ag:
	u = 0
	if bj&255 == 47 {
		goto ah
	}
	aW = u
	d2 = bj
ai:
	if d2&255 == 48 {
		goto aj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	em = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iQ + em
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iR - em) & 3
	af = 0
ak:
	if af|aW == 0 {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	iS = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if uint32(iS) <= 27 {
		goto am
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	b9 = (0-b8)&7 + b8
	ca = b9 + 28
	iU = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if base.B2i32(uint32(iU) < uint32(ca))|base.B2i32(uint32(ca) < uint32(b8)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ca
	if b9 != 0 {
		s = b9
		goto s
	}
r:
	m.StepsLeft = b - 1
	iV = Fn2611(m, a7, 28)
	a = m.M
	b = m.StepsLeft
	cb = iV
an:
	if cb != 0 {
		s = cb
		goto s
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(iW)+73)) = uint8(iX)
	w = 0
	goto c
T:
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cc - cd
	et = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ce = (et + cd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ce<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cf)
	cg = cf
	goto V
X:
	eA = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, eA, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	A = G
	B = bb
	goto d
Y:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = eD + 1
	eE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(eE) < uint32(bd) {
		goto ao
	}
ap:
	eG = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(eG) < uint32(bd) {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	ai = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		base.MemoryFill(m, ai, int32(0), int32(400))
		eJ = *(*int32)(unsafe.Add(a, uint32(f)))
		eK = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(eJ+eK<<2))) = ai
		eL = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = eL + 1
		ak = ai
		goto o
	}
t:
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(eC)+73)) = uint8(eM)
	ak = 0
	goto o
ao:
	m.StepsLeft = b - 1
	eF = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto t
	}
	goto ap
aq:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	eI = Fn2953(m, f+140, bd-eH)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		goto t
	}
	goto ar
q:
	eY = 1077
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	e0 = eZ & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(e0)
	i3 = *(*int64)(unsafe.Add(a, uint32(z)+4))
	e1 = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(e1)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = eR
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = i3
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cn != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	e3 = Fn3324(m, t, c+104, 2)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto at
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	cr = e4
au:
	if cr&255 == 14 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 196, 192, base.I32_wrap_i64(i2), 1040)
	a = m.M
	b = m.StepsLeft
at:
	cs = 0
aw:
	A = cs
	B = p
	goto d
Z:
	m.StepsLeft = b - 1
	eT = Fn2612(m, al, 28)
	a = m.M
	b = m.StepsLeft
	bh = eT
	goto aa
av:
	cs = 1
	goto aw
as:
	co = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cn - co
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cp = (e2 + co) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cp<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(cq)
	cr = cq
	goto au
ab:
	an = *(*int32)(unsafe.Add(a, uint32(c)+76))
	e5 = *(*int32)(unsafe.Add(a, uint32(an)+700))
	e6 = *(*int32)(unsafe.Add(a, uint32(an)+704))
	*(*int32)(unsafe.Add(a, uint32(e5+e6<<2))) = ct
	e7 = *(*int32)(unsafe.Add(a, uint32(an)+704))
	*(*int32)(unsafe.Add(a, uint32(an)+704)) = e7 + 1
	goto ac
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+68))
	e8 = *(*int32)(unsafe.Add(a, uint32(ao)+140))
	e9 = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	*(*int32)(unsafe.Add(a, uint32(e8+e9<<2))) = cu
	fa = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	*(*int32)(unsafe.Add(a, uint32(ao)+144)) = fa + 1
	goto ae
af:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cv - cw
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cx = (ff + cw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cx
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cx<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(cy)
	bj = cy
	goto ag
ah:
	fi = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(fi)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bk + 16
	fj = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fj
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = c + 60
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(fl)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(cA)+36)) = cC
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl + 20
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fk
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cC == ap {
		goto ax
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if bm == 0 {
		goto ay
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+140))
	ar = *(*int32)(unsafe.Add(a, uint32(fz+bm<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = bm - 1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+392)))
	if fA == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if cE == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
u:
	base.MemoryFill(m, ar, int32(0), int32(393))
	as = ar
v:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = as
	if as == 0 {
		goto az
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cF != 0 {
		goto aA
	}
	cI = c + 104
	cJ = 0
	m.StepsLeft = b - 1
	fC = Fn3324(m, t, cI, cJ)
	a = m.M
	b = m.StepsLeft
	if fC == cJ {
		goto aB
	}
	cK = cI
aC:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fD == 13 {
		goto aD
	}
	cL = l0 + 756
	fE = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fE + cM
	cN = l0 + 752
	fF = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = (fF - cM) & 3
	J = 0
	fG = m.G0
	K = fG - 16
	m.G0 = K
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cO != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	fI = Fn3324(m, l0+948, K+15, 2)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto aF
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+15)))
	cS = fJ
aG:
	if 15 == cS {
		goto aH
	}
	cT = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 267, cT)
	a = m.M
	b = m.StepsLeft
	bo = cT
w:
	m.G0 = K + 16
	if bo == 0 {
		n = J
		o = u
		goto a
	}
	cU = c + 59
	L = t - 948
	cV = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if cV != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	fM = Fn3324(m, t, cU, 0)
	a = m.M
	b = m.StepsLeft
	cX = fM
aJ:
	if cX == 0 {
		n = J
		o = u
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	switch x - 11 {
	case 0, 2:
		goto aK
	default:
	}
	cZ = 28
	br = 255
	if base.B2i32(uint32((x-cZ)&br) < uint32(cZ))|base.B2i32(uint32((x-73)&br) < 6)|(base.B2i32(x == 17)|base.B2i32(uint32((x-56)&br) < 16)) == 0 {
		goto aL
	}
aM:
	c1 = 1
aN:
	if c1 == 0 {
		goto aO
	}
	c2 = 0
	fP = m.G0
	N = fP - 16
	m.G0 = N
	fQ = m.G0
	H = fQ - 32
	m.G0 = H
	c3 = l0 + 624
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c5 = c4 << 5
	at = c3 + c5
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32((au-17)&255) <= 1 {
		goto aP
	}
	m.StepsLeft = b - 1
	fY = Fn3364(m, au&255)
	a = m.M
	b = m.StepsLeft
	da = au
	db = c5
	P = fY
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+db+628)))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+5)))
	if f0&1 == 0 {
		goto aR
	}
aS:
	if P == 536871040 {
		goto aT
	}
	if P != 536870925 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 8432773
	m.StepsLeft = b - 1
	f2 = Fn2688(m, l0, bu, 171, H)
	a = m.M
	b = m.StepsLeft
	if f2 == 0 {
		goto h
	}
	C = 536870925
i:
	m.G0 = H + 32
	if C == 0 {
		az = c2
		goto y
	}
	dd = l0 + 628
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i4 = *(*int64)(unsafe.Add(a, uint32(dd+f5<<5)))
	if C == 536870925 {
		goto aU
	}
aV:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	f7 = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if uint32(f7) <= 23 {
		goto aW
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bw = (0-bv)&7 + bv
	bx = bw + 24
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if base.B2i32(uint32(f9) < uint32(bx))|base.B2i32(uint32(bx) < uint32(bv)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bx
	if bw != 0 {
		v = bw
		goto A
	}
z:
	m.StepsLeft = b - 1
	ga = Fn2611(m, aw, 24)
	a = m.M
	b = m.StepsLeft
	by = ga
aX:
	if by != 0 {
		v = by
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb)+73)) = uint8(gc)
	az = c2
y:
	m.G0 = N + 16
	if az == 0 {
		goto f
	}
	dg = az
aY:
	dh = 16
	gi = m.G0
	Q = gi - dh
	m.G0 = Q
	di = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if di != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	gk = Fn3324(m, l0+948, Q+15, 2)
	a = m.M
	b = m.StepsLeft
	if gk == 0 {
		goto a0
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+15)))
	dm = gl
a1:
	if dh == dm {
		goto a2
	}
	dn = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 260, dn)
	a = m.M
	b = m.StepsLeft
	bz = dn
B:
	m.G0 = Q + 16
	if bz == 0 {
		n = J
		o = u
		goto a
	}
	gm = m.G0
	R = gm - 16
	m.G0 = R
	do = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if do != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	gp = Fn3324(m, l0+948, R+15, 2)
	a = m.M
	b = m.StepsLeft
	if gp == 0 {
		goto a4
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+15)))
	ds = gq
a5:
	if 13 == ds {
		goto a6
	}
	dt = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 198, dt)
	a = m.M
	b = m.StepsLeft
	bA = dt
C:
	m.G0 = R + 16
	if bA == 0 {
		n = J
		o = u
		goto a
	}
	aA = dg
a7:
	aB = c + 60
	D = m.G0
	d = D + -64
	m.G0 = d
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i5 = *(*int64)(unsafe.Add(a, uint32(l0+gr<<5+628)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bB + 16
	gs = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = D + -20
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gs
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(du)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = D + -52
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(gu)+80))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+36))
	dx = dw + du
	*(*int32)(unsafe.Add(a, uint32(dv)+36)) = dx
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dx == k {
		goto a8
	}
	gw = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if bD == 0 {
		goto a9
	}
	gI = *(*int32)(unsafe.Add(a, uint32(h)+140))
	aD = *(*int32)(unsafe.Add(a, uint32(gI+bD<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = bD - 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+392)))
	if gJ == 0 {
		goto D
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if dz == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
D:
	base.MemoryFill(m, aD, int32(0), int32(393))
	aE = aD
E:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE
	if aE == 0 {
		i = k
		goto b
	}
	aF = D + -52
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gK = m.G0
	aG = gK - 32
	m.G0 = aG
	S = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+392)))
	if gL != 0 {
		goto ba
	}
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if dH == 0 {
		goto bb
	}
	Y = S + 20
	bH = dH<<4 - 16
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 4
	gS = *(*int32)(unsafe.Add(a, uint32(Y-dI)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dJ = aG + dI
	dK = *(*int32)(unsafe.Add(a, uint32(Y-12)))
	m.StepsLeft = b - 1
	Fn2725(m, dJ, aF, dK)
	a = m.M
	b = m.StepsLeft
	dL = 0
	m.StepsLeft = b - 1
	bI = Fn2726(m, aF, dA, dJ, dK, gT, gS, dL)
	a = m.M
	b = m.StepsLeft
	if bI == dL {
		I = bI
		goto e
	}
	dM = 16
	if bH != 0 {
		Y = Y + dM
		bH = bH - dM
		goto bc
	}
	I = bI
e:
	m.G0 = aG + 32
	if I == 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	bJ = Fn2641(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		i = k
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dN != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	gV = Fn3324(m, l0+948, D+-8, 2)
	a = m.M
	b = m.StepsLeft
	if gV == 0 {
		i = k
		goto b
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	dR = gW
be:
	if dR != 14 {
		goto bf
	}
	bK = D + -52
	m.StepsLeft = b - 1
	Fn3160(m, bK, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gX = Fn2617(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn2678(m, D+-8, l0, bK)
	a = m.M
	b = m.StepsLeft
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if gY == 0 {
		i = k
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dS = l0 + 920
	aL = 28
	aM = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if uint32(g0) < uint32(aL) {
		goto bg
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bM = (0-bL)&7 + bL
	bN = bM + aL
	g2 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if base.B2i32(uint32(g2) < uint32(bN))|base.B2i32(uint32(bN) < uint32(bL)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bN
	if bM != 0 {
		l = bM
		goto G
	}
F:
	m.StepsLeft = b - 1
	g3 = Fn2611(m, aM, aL)
	a = m.M
	b = m.StepsLeft
	bO = g3
bh:
	if bO != 0 {
		l = bO
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g4)+73)) = uint8(g5)
	l = 0
G:
	if l == 0 {
		i = k
		goto b
	}
	g6 = 1077
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(g6)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	g8 = g7 & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(g8)
	i6 = *(*int64)(unsafe.Add(a, uint32(bJ)+4))
	g9 = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(g9)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = gZ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = i6
	i = l
b:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dT != 0 {
		goto bi
	}
bj:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dU != 0 {
		goto bk
	}
bl:
	hg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	m.G0 = d - -64
	if i == 0 {
		goto f
	}
	Z = 0
	hk = 2
	hl = m.G0
	aa = hl - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	hm = Fn2617(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	if hm == Z {
		y = Z
		goto j
	}
	m.StepsLeft = b - 1
	Fn2678(m, aa+8, l0, aB)
	a = m.M
	b = m.StepsLeft
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+12)))
	if hn == 0 {
		y = Z
		goto j
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hp = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	if uint32(hp) <= 27 {
		goto bm
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR == 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bQ = (0-bP)&7 + bP
	bR = bQ + 28
	hr = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if base.B2i32(uint32(hr) < uint32(bR))|base.B2i32(uint32(bR) < uint32(bP)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bR
	if bQ != 0 {
		q = bQ
		goto I
	}
H:
	m.StepsLeft = b - 1
	hs = Fn2611(m, aQ, 28)
	a = m.M
	b = m.StepsLeft
	bS = hs
bn:
	if bS != 0 {
		q = bS
		goto I
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(ht)+73)) = uint8(hu)
	y = 0
j:
	m.G0 = aa + 16
	if y == 0 {
		goto bo
	}
	dV = l0 + 920
	aS = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if uint32(hy) <= 23 {
		goto bp
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bU = (0-bT)&7 + bT
	bV = bU + 24
	hA = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(uint32(hA) < uint32(bV))|base.B2i32(uint32(bV) < uint32(bT)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bV
	if bU != 0 {
		e = bU
		goto K
	}
J:
	m.StepsLeft = b - 1
	hB = Fn2611(m, aS, 24)
	a = m.M
	b = m.StepsLeft
	bW = hB
bq:
	if bW != 0 {
		e = bW
		goto K
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dV)))
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(hC)+73)) = uint8(hD)
	e = 0
K:
	if aA != 0 {
		goto br
	}
	if e == 0 {
		goto bs
	}
	hH = 1070
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(hH)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	hJ = hI & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(hJ)
	ja = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ja
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = e
	bX = 1
L:
	if bX == 0 {
		n = Z
		o = y
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jb = int64(*(*uint32)(unsafe.Add(a, uint32(ag+hK<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(y)+8)) = uint32(jb)
	dW = c + 59
	ab = t - 948
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+756))
	if dX != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	hN = Fn3324(m, t, dW, 1)
	a = m.M
	b = m.StepsLeft
	dZ = hN
bv:
	n = dZ
	o = y
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d0 != 0 {
		goto bw
	}
bx:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d1 != 0 {
		goto by
	}
bz:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	if n == 0 {
		goto bA
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	aW = o
	d2 = hY
	goto ai
f:
	n = 0
	o = u
	goto a
ax:
	fm = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, fm, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto f
ay:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = fp + 1
	fq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(fq) < uint32(bn) {
		goto bB
	}
bC:
	fs = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(fs) < uint32(bn) {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	aq = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		base.MemoryFill(m, aq, int32(0), int32(400))
		fv = *(*int32)(unsafe.Add(a, uint32(g)))
		fw = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(fv+fw<<2))) = aq
		fx = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = fx + 1
		as = aq
		goto v
	}
M:
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(fo)+73)) = uint8(fy)
	as = 0
	goto v
bB:
	m.StepsLeft = b - 1
	fr = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if fr == 0 {
		goto M
	}
	goto bC
bD:
	ft = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	fu = Fn2953(m, g+140, bn-ft)
	a = m.M
	b = m.StepsLeft
	if fu == 0 {
		goto M
	}
	goto bE
az:
	n = 0
	o = u
	goto a
aB:
	n = 0
	o = u
	goto a
aA:
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cF - cG
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cH = (fB + cG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cH
	cK = l0 + cH<<5 + 624
	goto aC
aD:
	aA = 0
	goto a7
aE:
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cO - cP
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cQ = (fH + cP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cQ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cQ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(K)+15)) = uint8(cR)
	cS = cR
	goto aG
aF:
	bo = 0
	goto w
aH:
	bo = 1
	goto w
aI:
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = cV - bp
	fK = *(*int32)(unsafe.Add(a, uint32(L)+752))
	cW = (fK + bp) & 3
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = cW
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(L+cW<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(fL)
	cX = bp
	goto aJ
aK:
	cY = 16
	if x == 11 {
		goto bF
	}
	m.StepsLeft = b - 1
	fO = Fn2719(m, l0, cY, l1)
	a = m.M
	b = m.StepsLeft
	bq = fO
bG:
	if bq != 0 {
		dg = bq
		goto aY
	}
	goto f
bF:
	m.StepsLeft = b - 1
	fN = Fn2718(m, l0, cY, l1)
	a = m.M
	b = m.StepsLeft
	bq = fN
	goto bG
bH:
	c1 = base.B2i32(uint32((x-25)&255) < 3)
	goto aN
aL:
	c0 = x - 72
	if base.B2i32(35 <= uint32(c0&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(c0))%64)))&1 == 0) != 0 {
		goto bH
	}
	goto aM
aO:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 183, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = J
	o = u
	goto a
bI:
	m.StepsLeft = b - 1
	Fn10874(m, bs, c7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if av&-268435456 == 268435456 {
		goto bJ
	}
	bt = av & -268238848
	if bt != 537001984 {
		goto bK
	}
	O = 2
g:
	if O != fS-fR {
		goto bL
	}
	c8 = au
bM:
	c9 = c4 << 5
	fX = *(*int32)(unsafe.Add(a, uint32(c3+c9)+16))
	da = c8
	db = c9
	P = fX
	goto aQ
bJ:
	bs = av & 268435455
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+276))
	if uint32(c7) <= uint32(bs) {
		goto bI
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c6)+272))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+bs<<2)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	O = fV
	goto g
bN:
	O = 3
	goto g
bK:
	if bt == 536936448 {
		O = 1
		goto g
	}
	if bt != 536870912 {
		goto bN
	}
	fW = *(*int32)(unsafe.Add(a, uint32(av&65535*12)+uint32(_consts[1])))
	O = fW
	goto g
bL:
	c8 = 126
	goto bM
h:
	C = 0
	goto i
aT:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8482065
	m.StepsLeft = b - 1
	f4 = Fn2688(m, l0, bu, 171, H+16)
	a = m.M
	b = m.StepsLeft
	if f4 != 0 {
		C = 536871040
		goto i
	}
	goto h
x:
	m.StepsLeft = b - 1
	f3 = Fn2679(m, l0, P, bu, l1, da&255)
	a = m.M
	b = m.StepsLeft
	if f3 == 0 {
		goto h
	}
	C = P
	goto i
aR:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(dc)+33)))
	if f1&64 == 0 {
		goto x
	}
	goto aS
aU:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(de)+168))
	*(*int32)(unsafe.Add(a, uint32(de)+168)) = f6 + 1
	goto aV
A:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ay
	gd = 1030
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(gd)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = i4
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	gf = ge & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ep = *(*int64)(unsafe.Add(a, uint32(dd+gg<<5)))
	*(*int64)(unsafe.Add(a, uint32(N))) = ep
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = ep
	m.StepsLeft = b - 1
	gh = Fn2682(m, l0, C, 15, N, ay)
	a = m.M
	b = m.StepsLeft
	if gh != 0 {
		goto bO
	}
	df = ay
bP:
	az = df
	goto y
aW:
	m.StepsLeft = b - 1
	f8 = Fn2612(m, aw, 24)
	a = m.M
	b = m.StepsLeft
	by = f8
	goto aX
bO:
	df = v
	goto bP
aZ:
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = di - dj
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dk = (gj + dj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dk<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(dl)
	dm = dl
	goto a1
a0:
	bz = 0
	goto B
a2:
	bz = 1
	goto B
a3:
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = do - dp
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dq = (gn + dp) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dq<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(R)+15)) = uint8(dr)
	ds = dr
	goto a5
a4:
	bA = 0
	goto C
a6:
	bA = 1
	goto C
a8:
	gv = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, gv, 133, d, 2)
	a = m.M
	b = m.StepsLeft
	i = k
	goto b
a9:
	gy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = gy + 1
	gz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(gz) < uint32(bE) {
		goto bQ
	}
bR:
	gB = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(gB) < uint32(bE) {
		goto bS
	}
bT:
	m.StepsLeft = b - 1
	aC = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		base.MemoryFill(m, aC, int32(0), int32(400))
		gE = *(*int32)(unsafe.Add(a, uint32(h)))
		gF = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(gE+gF<<2))) = aC
		gG = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = gG + 1
		aE = aC
		goto E
	}
N:
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(gx)+73)) = uint8(gH)
	aE = 0
	goto E
bQ:
	m.StepsLeft = b - 1
	gA = Fn2953(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		goto N
	}
	goto bR
bS:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+144))
	m.StepsLeft = b - 1
	gD = Fn2953(m, h+140, bE-gC)
	a = m.M
	b = m.StepsLeft
	if gD == 0 {
		goto N
	}
	goto bT
ba:
	dB = 1
	dC = 0
	E = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if E != 0 {
		goto bU
	}
	aH = dC
bV:
	bF = E + aH<<2
	aI = bF + aH<<4
	if E == 0 {
		aJ = dC
		V = bF
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1 < uint32(gN) {
		goto bW
	}
	T = aH<<2 + E + 16
	U = E + 4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aI) <= uint32(T) {
		aJ = U
		V = T
		goto k
	}
	gO = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(gO) <= 1 {
		T = T + 16
		U = U + 4
		goto bX
	}
	aJ = U
	V = T
k:
	if V == aI {
		I = dB
		goto e
	}
	dD = aJ
	W = V
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	dE = aG + 4
	dF = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn2725(m, dE, aF, dF)
	a = m.M
	b = m.StepsLeft
	dG = 0
	m.StepsLeft = b - 1
	bG = Fn2726(m, aF, dA, dE, dF, gQ, gP, dG)
	a = m.M
	b = m.StepsLeft
	if bG == dG {
		I = bG
		goto e
	}
	aK = dD + 4
	X = W + 16
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aI) <= uint32(X) {
		goto b0
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(gR) < 2 {
		aK = aK + 4
		X = X + 16
		goto bZ
	}
b0:
	if X != aI {
		dD = aK
		W = X
		goto bY
	}
	I = bG
	goto e
bU:
	aH = dB << (uint(32-gM) % 32)
	goto bV
bW:
	aJ = E
	V = bF
	goto k
bb:
	I = 1
	goto e
bd:
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dN - dO
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dP = (gU + dO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dQ)
	dR = dQ
	goto be
bf:
	m.StepsLeft = b - 1
	Fn11116(m, l0, 193, 192, base.I32_wrap_i64(i5), 1040)
	a = m.M
	b = m.StepsLeft
	i = k
	goto b
bg:
	m.StepsLeft = b - 1
	g1 = Fn2612(m, aM, aL)
	a = m.M
	b = m.StepsLeft
	bO = g1
	goto bh
bi:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ha = *(*int32)(unsafe.Add(a, uint32(aO)+700))
	hb = *(*int32)(unsafe.Add(a, uint32(aO)+704))
	*(*int32)(unsafe.Add(a, uint32(ha+hb<<2))) = dT
	hc = *(*int32)(unsafe.Add(a, uint32(aO)+704))
	*(*int32)(unsafe.Add(a, uint32(aO)+704)) = hc + 1
	goto bj
bk:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hd = *(*int32)(unsafe.Add(a, uint32(aP)+140))
	he = *(*int32)(unsafe.Add(a, uint32(aP)+144))
	*(*int32)(unsafe.Add(a, uint32(hd+he<<2))) = dU
	hf = *(*int32)(unsafe.Add(a, uint32(aP)+144))
	*(*int32)(unsafe.Add(a, uint32(aP)+144)) = hf + 1
	goto bl
I:
	hv = 1077
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(hv)
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	hx = hw & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(hx)
	i7 = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*uint8)(unsafe.Add(a, uint32(q)+24)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ho
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = i7
	y = q
	goto j
bm:
	m.StepsLeft = b - 1
	hq = Fn2612(m, aQ, 28)
	a = m.M
	b = m.StepsLeft
	bS = hq
	goto bn
bo:
	n = Z
	o = 0
	goto a
bp:
	m.StepsLeft = b - 1
	hz = Fn2612(m, aS, 24)
	a = m.M
	b = m.StepsLeft
	bW = hz
	goto bq
br:
	if e != 0 {
		i8 = int64(*(*uint32)(unsafe.Add(a, uint32(aA)+4)))
		i9 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
		hE = 1070
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(hE)
		hF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		hG = hF & 248
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(hG)
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = i8 | i9<<32
		goto bt
	}
	bX = 0
	goto L
bs:
	bX = 0
	goto L
bu:
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+756)) = dX - bY
	hL = *(*int32)(unsafe.Add(a, uint32(ab)+752))
	dY = (hL + bY) & 3
	*(*int32)(unsafe.Add(a, uint32(ab)+752)) = dY
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ab+dY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(hM)
	dZ = bY
	goto bv
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hO = *(*int32)(unsafe.Add(a, uint32(aU)+700))
	hP = *(*int32)(unsafe.Add(a, uint32(aU)+704))
	*(*int32)(unsafe.Add(a, uint32(hO+hP<<2))) = d0
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)+704))
	*(*int32)(unsafe.Add(a, uint32(aU)+704)) = hQ + 1
	goto bx
by:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hR = *(*int32)(unsafe.Add(a, uint32(aV)+140))
	hS = *(*int32)(unsafe.Add(a, uint32(aV)+144))
	*(*int32)(unsafe.Add(a, uint32(hR+hS<<2))) = d1
	hT = *(*int32)(unsafe.Add(a, uint32(aV)+144))
	*(*int32)(unsafe.Add(a, uint32(aV)+144)) = hT + 1
	goto bz
bA:
	w = 0
	goto c
aj:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d3 != 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	h0 = Fn3324(m, t, c+60, 2)
	a = m.M
	b = m.StepsLeft
	if h0 == 0 {
		goto b2
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	d7 = h1
b3:
	if d7&255 == 13 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 200, 0, 1)
	a = m.M
	b = m.StepsLeft
b2:
	w = 0
	goto c
b4:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	h3 = *(*int32)(unsafe.Add(a, uint32(ag+h2<<5)))
	h4 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(h4)
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bZ + 16
	h5 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h5
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = c + 60
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h7)+80))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+36))
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(d8)+36)) = ea
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h6
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ea == F {
		goto b5
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if b1 == 0 {
		goto b6
	}
	im = *(*int32)(unsafe.Add(a, uint32(j)+140))
	aY = *(*int32)(unsafe.Add(a, uint32(im+b1<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = b1 - 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+392)))
	if in == 0 {
		goto O
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if ec == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
O:
	base.MemoryFill(m, aY, int32(0), int32(393))
	aZ = aY
P:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aZ
	if aZ == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	a0 = Fn2641(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto b8
	}
b9:
	a3 = 0
	a4 = F
l:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ek != 0 {
		goto ca
	}
cb:
	el = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if el != 0 {
		goto cc
	}
cd:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	if a4 != 0 {
		af = a3
		goto ak
	}
	w = 0
	goto c
b1:
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d3 - d4
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d5 = (hZ + d4) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d5<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(d6)
	d7 = d6
	goto b3
b8:
	ed = c + 60
	io = 2
	b3 = 0
	ip = m.G0
	ac = ip - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	iq = Fn2617(m, l0, ed)
	a = m.M
	b = m.StepsLeft
	if iq == b3 {
		ad = b3
		goto m
	}
	m.StepsLeft = b - 1
	Fn2678(m, ac+8, l0, ed)
	a = m.M
	b = m.StepsLeft
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+12)))
	if ir == 0 {
		ad = b3
		goto m
	}
	is = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	it = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	if uint32(it) <= 27 {
		goto ce
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	b5 = (0-b4)&7 + b4
	b6 = b5 + 28
	iv = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if base.B2i32(uint32(iv) < uint32(b6))|base.B2i32(uint32(b6) < uint32(b4)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b6
	if b5 != 0 {
		r = b5
		goto R
	}
Q:
	m.StepsLeft = b - 1
	iw = Fn2611(m, a1, 28)
	a = m.M
	b = m.StepsLeft
	b7 = iw
cf:
	if b7 != 0 {
		r = b7
		goto R
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(ix)+73)) = uint8(iy)
	ad = 0
m:
	m.G0 = ac + 16
	if ad == 0 {
		a3 = a0
		a4 = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	jd = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = jd
	iC = m.G0
	ae = iC - 16
	m.G0 = ae
	eq = *(*int64)(unsafe.Add(a, uint32(c+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ee != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	iE = Fn3324(m, l0+948, ae+15, 2)
	a = m.M
	b = m.StepsLeft
	if iE == 0 {
		goto ch
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+15)))
	ei = iF
ci:
	if ei == 14 {
		ej = 1
		goto cj
	}
	m.StepsLeft = b - 1
	Fn11116(m, base.I32_wrap_i64(eq), 194, 192, base.I32_wrap_i64(int64(uint64(eq)>>32)), 1040)
	a = m.M
	b = m.StepsLeft
ch:
	ej = 0
cj:
	m.G0 = ae + 16
	a3 = ad
	a4 = ej
	goto l
b5:
	h8 = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, h8, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	goto b9
b6:
	ib = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b2 = ib + 1
	ic = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ic) < uint32(b2) {
		goto ck
	}
cl:
	ie = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if uint32(ie) < uint32(b2) {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	aX = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		base.MemoryFill(m, aX, int32(0), int32(400))
		ii = *(*int32)(unsafe.Add(a, uint32(j)))
		ij = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(ii+ij<<2))) = aX
		ik = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = ik + 1
		aZ = aX
		goto P
	}
S:
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(ia)+73)) = uint8(il)
	aZ = 0
	goto P
ck:
	m.StepsLeft = b - 1
	id = Fn2953(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		goto S
	}
	goto cl
cm:
	ig = *(*int32)(unsafe.Add(a, uint32(j)+144))
	m.StepsLeft = b - 1
	ih = Fn2953(m, j+140, b2-ig)
	a = m.M
	b = m.StepsLeft
	if ih == 0 {
		goto S
	}
	goto cn
b7:
	a3 = 0
	a4 = F
	goto l
R:
	iz = 1077
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(iz)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	iB = iA & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(iB)
	jc = *(*int64)(unsafe.Add(a, uint32(a0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r)+24)) = uint8(io)
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = is
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = jc
	ad = r
	goto m
ce:
	m.StepsLeft = b - 1
	iu = Fn2612(m, a1, 28)
	a = m.M
	b = m.StepsLeft
	b7 = iu
	goto cf
cg:
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ee - ef
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eg = (iD + ef) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eg
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eg<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ae)+15)) = uint8(eh)
	ei = eh
	goto ci
ca:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iG = *(*int32)(unsafe.Add(a, uint32(a5)+700))
	iH = *(*int32)(unsafe.Add(a, uint32(a5)+704))
	*(*int32)(unsafe.Add(a, uint32(iG+iH<<2))) = ek
	iI = *(*int32)(unsafe.Add(a, uint32(a5)+704))
	*(*int32)(unsafe.Add(a, uint32(a5)+704)) = iI + 1
	goto cb
cc:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	iJ = *(*int32)(unsafe.Add(a, uint32(a6)+140))
	iK = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(iJ+iK<<2))) = el
	iL = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(a6)+144)) = iL + 1
	goto cd
al:
	en = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 184, en, 1)
	a = m.M
	b = m.StepsLeft
	w = en
	goto c
s:
	if af != 0 {
		goto co
	}
	eo = aW
cp:
	je = int64(*(*uint32)(unsafe.Add(a, uint32(eo)+8)))
	iY = 1069
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(iY)
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	i0 = iZ & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(i0)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = je<<32 | i1
	w = s
	goto c
am:
	m.StepsLeft = b - 1
	iT = Fn2612(m, a7, 28)
	a = m.M
	b = m.StepsLeft
	cb = iT
	goto an
co:
	eo = af
	goto cp
}
func Fn2701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dn, c, o, bD, bE, do, bF, bG, bH, dp, dq, aD, I, aE, bI int32
	var bJ, dr, ds, U, bK, aF, aG, bL, dt, du, dv, bM, dw, aH, dx, dy int32
	var dz, dA, bN, v, aI, h, y, i, J, dB, K, dC, L, dD, V, dE int32
	var W, bO, X, aJ, bP, bQ, Y, aK, dF, aL, Z, aM, aN, bR, bS, z int32
	var A, j, N, dG, O, dH, P, dI, aa, dJ, ab, bT, ac, aO, bU, bV int32
	var ad, aP, dK, aQ, ae, aR, aS, bW, dL, bX, Q, af, l, aT, bY, bZ int32
	var ag, b0, dM, b1, k, b2, b3, b4, dN, b5, b6, b7, dO, b8, dP, dQ int32
	var b9, dR, ca, cb, cc, cd, aU, dS, dT, ce, cf, dU, cg, dV, aV, ch int32
	var aW, ah, p, aX, ci, cj, ai, ck, cl, cm, cn, co, dW, cp, dX, dY int32
	var cq, dZ, cr, aY, aZ, d0, aj, d1, cs, ct, cu, cv, a0, d2, cw, d3 int32
	var a1, d4, cx, cy, B, R, S, D, E, F, d5, q, f, cz, d6, cA int32
	var d7, a2, d8, e, cB, a3, d9, a4, ak, cC, cD, cE, cF, ea, eb, cG int32
	var ec, ed, ee, ef, cH, eg, eh, ei, a5, ej, a6, ek, al, el, em, am int32
	var a7, a8, a9, en, eo, ba, ep, eq, cI, er, an, es, et, ao, bb, bc int32
	var bd, eu, ev, be, ew, ex, w, ey, ez, eA, eB, cJ, eC, eD, eE, eF int32
	var ap, eG, eH, aq, bf, bg, bh, eI, eJ, bi, r, eK, cK, eL, eM, eN int32
	var cL, eO, ar, eP, eQ, as, bj, bk, bl, eR, eS, bm, s, eT, cM, eU int32
	var eV, cN, eW, eX, eY, eZ, cO, e0, e1, e2, at, cP, cQ, cR, e3, cS int32
	var cT, e4, e5, cU, e6, au, e7, e8, av, bn, bo, bp, e9, fa, bq, fb int32
	var fc, x, fd, fe, ff, fg, cV, cW, fh, cX, fi, cY, aw, cZ, fj, ax int32
	var fk, fl, ay, br, bs, bt, fm, fn, bu, fo, fp, n, fq, az, fr, fs int32
	var ft, c0, fu, fv, fw, c1, fx, fy, fz, fA, fB, c2, bv, fC, c3, fD int32
	var c4, c5, fE, c6, fF, c7, bw, fG, aA, fH, fI, aB, bx, by, bz, fJ int32
	var fK, bA, fL, fM, t, fN, c8, fO, fP, fQ, fR, u, fS, fT, fU, g int32
	var c9, da, fV, db, dc, dd, fW, fX, G, de, H, df, bB, dg, dh, fY int32
	var bC, fZ, di, dj, f0, dk, f1, dl, f2, dm, f3, d int32
	var C, f4 float64
	var aC, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	_, _ = dF, dK
	T = 0
	dn = m.G0
	c = dn - 48
	m.G0 = c
	o = l0 + 948
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bD != 0 {
		goto G
	}
	bH = 0
	m.StepsLeft = b - 1
	dp = Fn3324(m, o, c+31, 2)
	a = m.M
	b = m.StepsLeft
	if dp == bH {
		d = bH
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aD = dq
H:
	if aD&255 == 57 {
		goto I
	}
	b1 = aD
J:
	k = 0
	b2 = b1 & 255
	switch b2 - 62 {
	case 0, 4:
		goto K
	case 1, 2, 3:
		B = k
		R = k
		S = k
		D = k
		E = T
		goto c
	default:
	}
	if b2 == 101 {
		cu = k
		goto j
	}
	B = k
	R = k
	S = k
	D = k
	E = T
c:
	F = l0 + 624
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F+d5<<5))))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	switch q - 11 {
	case 0:
		goto L
	default:
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	}
	c2 = 28
	bv = 255
	if base.B2i32(uint32((q-c2)&bv) < uint32(c2))|base.B2i32(uint32((q-73)&bv) < 6)|(base.B2i32(q == 17)|base.B2i32(uint32((q-56)&bv) < 16)) != 0 {
		goto f
	}
	switch q - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((q-25)&255) < 3 {
		goto f
	}
	if uint32(q) <= 125 {
		goto Q
	}
	c3 = 8573029
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511369
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	d = f
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
G:
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bD - bE
	do = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bF = (do + bE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bG)
	aD = bG
	goto H
j:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cv != 0 {
		goto S
	}
	a1 = 0
	m.StepsLeft = b - 1
	d4 = Fn3324(m, o, c+31, a1)
	a = m.M
	b = m.StepsLeft
	if d4 == a1 {
		goto T
	}
	cx = a1
	cy = 1
U:
	B = 1
	R = cx
	S = 0
	D = cu
	E = cy
	goto c
V:
	ct = 0
	B = 1
	R = ct
	S = ct
	D = ca
	E = T
	goto c
W:
	cs = 0
	m.StepsLeft = b - 1
	Fn11114(m, o, 134, cs, 1)
	a = m.M
	b = m.StepsLeft
	d = cs
	goto a
X:
	d0 = m.G0
	aj = d0 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aj))) = U
	m.StepsLeft = b - 1
	d1 = Fn10873(m, 8584077, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = d1
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cb != 0 {
		goto Y
	}
	aU = 0
	m.StepsLeft = b - 1
	dS = Fn3324(m, o, c+30, aU)
	a = m.M
	b = m.StepsLeft
	if dS == aU {
		d = aU
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ce = 1
	cf = dT + ce
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cf
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cg = (dU - ce) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cg
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aV = dV
	ch = cg
	aW = cf
Z:
	ah = 255
	p = aV & ah
	aX = 1
	ci = 28
	if base.B2i32(uint32((p-ci)&ah) < uint32(ci))|base.B2i32(uint32((p-73)&ah) < 6)|(base.B2i32(p == 17)|base.B2i32(uint32((p-56)&ah) < 16)) != 0 {
		ai = aX
		goto d
	}
	cj = p - 72
	if 35 <= uint32(cj&255) {
		goto aa
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(cj))%64)))&1|base.B2i32(uint32((p-25)&255) < 3) != 0 {
		ai = aX
		goto d
	}
ab:
	if 22 <= uint32(p) {
		ai = 0
		goto d
	}
	ck = int32(base.Ui32(int32(3934208))>>(uint(p)%32)) & 1
ac:
	if ck != 0 {
		goto ad
	}
	aY = k
	aZ = k
ae:
	B = aY | aZ
	R = aY
	S = aZ
	D = 0
	E = T
	goto c
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b3 != 0 {
		goto ag
	}
	b6 = c + 32
	b7 = 0
	m.StepsLeft = b - 1
	dO = Fn3324(m, o, b6, b7)
	a = m.M
	b = m.StepsLeft
	if dO == b7 {
		goto k
	}
	b8 = b6
ah:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if dP == Q&255 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dQ + b9
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dR - b9) & 3
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(Q)
	ca = 1
	if Q&255 != 101 {
		goto V
	}
	cu = ca
	goto j
I:
	I = l0 + 624
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bI = I + aE<<5
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bJ != 0 {
		goto ai
	}
	aH = 0
	m.StepsLeft = b - 1
	dx = Fn3324(m, o, c+32, aH)
	a = m.M
	b = m.StepsLeft
	if dx == aH {
		d = aH
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dz = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bN = dy + 1
	v = dz
	aI = dA
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aI - 1) & 3
	h = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(h)+532))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(y) < uint32(i) {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10874(m, y, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	af = 255
	l = Q & af
	aT = 1
	bY = 28
	if base.B2i32(uint32((l-bY)&af) < uint32(bY))|base.B2i32(uint32((l-73)&af) < 6)|(base.B2i32(l == 17)|base.B2i32(uint32((l-56)&af) < 16)) != 0 {
		ag = aT
		goto e
	}
	bZ = l - 72
	if 35 <= uint32(bZ&255) {
		goto al
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(bZ))%64)))&1|base.B2i32(uint32((l-25)&255) < 3) != 0 {
		ag = aT
		goto e
	}
am:
	if 22 <= uint32(l) {
		ag = 0
		goto e
	}
	b0 = int32(base.Ui32(int32(3934208))>>(uint(l)%32)) & 1
an:
	if b0|base.B2i32(l == 101) != 0 {
		goto af
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	b1 = dM
	goto J
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	U = dr - ds
	bK = U + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(aF) <= uint32(bK) {
		goto W
	}
	if uint32(aF) <= uint32(U) {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(bL+U<<2)))
	if uint32(aG) < uint32(dt) {
		goto ao
	}
	du = *(*int32)(unsafe.Add(a, uint32(bL+bK<<2)))
	if !(uint32(du) <= uint32(aG)) {
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(I+(aE+1)&3<<5))))
		Q = dv
		goto l
	}
ao:
	bM = (aE + 1) & 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(I+bM<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dw)
	bN = bJ
	v = aG
	aI = bM
	goto aj
m:
	bS = I + aI<<5
	z = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+532))
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(A) < uint32(j) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn10874(m, A, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn10874(m, Y, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn10874(m, V, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn10874(m, L, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn10874(m, K, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(J+y<<2)))
	if uint32(dB) <= uint32(v) {
		goto au
	}
	W = 0
av:
	bO = i - 2
	if uint32(bO) <= uint32(W) {
		goto aw
	}
	X = W
	aJ = bO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = int32(uint32(aJ-X)>>(uint(bP)%32)) + X
	Y = bQ + bP
	if uint32(i) <= uint32(Y) {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J+Y<<2)))
	dF = base.B2i32(uint32(v) < uint32(aK))
	if uint32(v) < uint32(aK) {
		goto ay
	}
	aL = aJ
az:
	if uint32(v) < uint32(aK) {
		goto aA
	}
	Z = Y
aB:
	if uint32(Z) < uint32(aL) {
		X = Z
		aJ = aL
		goto ax
	}
	aM = Z
aC:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aM
	aN = aM
n:
	bR = aN
	goto m
au:
	K = y + 1
	if uint32(i) <= uint32(K) {
		goto at
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+K<<2)))
	if uint32(v) < uint32(dC) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = K
	L = y + 2
	if uint32(i) <= uint32(L) {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J+L<<2)))
	if uint32(v) < uint32(dD) {
		aN = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = L
	V = y + 3
	if uint32(i) <= uint32(V) {
		goto ar
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J+V<<2)))
	if uint32(v) < uint32(dE) {
		aN = L
		goto n
	}
	W = V
	goto av
aD:
	bR = y
	goto m
aw:
	aM = W
	goto aC
ay:
	aL = bQ
	goto az
aA:
	Z = X
	goto aB
o:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bR != bW {
		goto aE
	}
	bX = dL
aF:
	Q = bX
	goto l
aG:
	m.StepsLeft = b - 1
	Fn10874(m, ad, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn10874(m, aa, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn10874(m, P, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn10874(m, O, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(N+A<<2)))
	if uint32(dG) <= uint32(z) {
		goto aK
	}
	ab = 0
aL:
	bT = j - 2
	if uint32(bT) <= uint32(ab) {
		goto aM
	}
	ac = ab
	aO = bT
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 1
	bV = int32(uint32(aO-ac)>>(uint(bU)%32)) + ac
	ad = bV + bU
	if uint32(j) <= uint32(ad) {
		goto aG
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N+ad<<2)))
	dK = base.B2i32(uint32(z) < uint32(aP))
	if uint32(z) < uint32(aP) {
		goto aO
	}
	aQ = aO
aP:
	if uint32(z) < uint32(aP) {
		goto aQ
	}
	ae = ad
aR:
	if uint32(ae) < uint32(aQ) {
		ac = ae
		aO = aQ
		goto aN
	}
	aR = ae
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aR
	aS = aR
p:
	bW = aS
	goto o
aK:
	O = A + 1
	if uint32(j) <= uint32(O) {
		goto aJ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if uint32(z) < uint32(dH) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = O
	P = A + 2
	if uint32(j) <= uint32(P) {
		goto aI
	}
	dI = *(*int32)(unsafe.Add(a, uint32(N+P<<2)))
	if uint32(z) < uint32(dI) {
		aS = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = P
	aa = A + 3
	if uint32(j) <= uint32(aa) {
		goto aH
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+aa<<2)))
	if uint32(z) < uint32(dJ) {
		aS = P
		goto p
	}
	ab = aa
	goto aL
aT:
	bW = A
	goto o
aM:
	aR = ab
	goto aS
aO:
	aQ = bV
	goto aP
aQ:
	ae = ac
	goto aR
aE:
	bX = 1
	goto aF
e:
	b0 = ag
	goto an
al:
	if uint32((l-25)&255) < 3 {
		ag = aT
		goto e
	}
	goto am
ag:
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b3 - b4
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b5 = (dN + b4) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b5
	b8 = I + b5<<5
	goto ah
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(cc+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(cd)
	aV = cd
	ch = cc
	aW = cb
	goto Z
d:
	ck = ai
	goto ac
aa:
	if uint32((p-25)&255) < 3 {
		ai = aX
		goto d
	}
	goto ab
ad:
	if aW != 0 {
		goto aU
	}
	cn = c + 32
	co = 0
	m.StepsLeft = b - 1
	dW = Fn3324(m, o, cn, co)
	a = m.M
	b = m.StepsLeft
	if dW == co {
		goto q
	}
	cp = cn
aV:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if dX == aV&255 {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dY + cq
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dZ - cq) & 3
q:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aY = base.B2i32(cr == 62)
	aZ = base.B2i32(cr == 66)
	goto ae
aU:
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aW - cl
	cm = (ch + cl) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cm
	cp = l0 + cm<<5 + 624
	goto aV
S:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cv - a0
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cw = (d2 + a0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cw
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cw<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(d3)
	cx = 0
	cy = a0
	goto U
T:
	d = 0
	goto a
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c9 != 0 {
		goto aW
	}
	dd = 0
	m.StepsLeft = b - 1
	fW = Fn3324(m, o, c+32, dd)
	a = m.M
	b = m.StepsLeft
	if fW == dd {
		d = f
		goto a
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	G = fX
aX:
	if G&255 == 5 {
		goto aY
	}
	if l2 != 2 {
		goto aZ
	}
	if G&255 == 15 {
		goto g
	}
	if B&1 != 0 {
		goto a0
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f0 + dk
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (f1 - dk) & 3
	*(*int32)(unsafe.Add(a, uint32(l5))) = 11
	d = g
	goto a
r:
	fS = 1034
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(fS)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	fU = fT & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(fU)
	ge = *(*int64)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ek
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = ge
	g = u
	goto b
s:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+73)) = uint8(fR)
	d = f
	goto a
M:
	if l2 != 2 {
		goto a1
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cV = F + fg<<5
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if uint32((cW-17)&255) <= 1 {
		goto a2
	}
	cX = (cW - 25) & 255
	if uint32(cX) <= 81 {
		goto a3
	}
	cY = 0
a4:
	aw = cY
a5:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aw
	cZ = l0 + 628
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ga = *(*int64)(unsafe.Add(a, uint32(cZ+fj<<5)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(fk) <= 23 {
		goto a6
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bs = (0-br)&7 + br
	bt = bs + 24
	fm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if base.B2i32(uint32(fm) < uint32(bt))|base.B2i32(uint32(bt) < uint32(br)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bt
	if bs != 0 {
		n = bs
		goto u
	}
t:
	m.StepsLeft = b - 1
	fn = Fn2611(m, ax, 24)
	a = m.M
	b = m.StepsLeft
	bu = fn
a7:
	if bu != 0 {
		n = bu
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(fo)+73)) = uint8(fp)
	d = f
	goto a
L:
	cN = l0 + 628
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(cN+eW<<5))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if eX != 0 {
		goto a8
	}
	if l2 != 0 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = e2 | 2
h:
	at = 0
	m.StepsLeft = b - 1
	cP = Fn2650(m, l0, at, l1, 1, at, at)
	a = m.M
	b = m.StepsLeft
	if cP == at {
		d = f
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cQ != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	e4 = Fn3324(m, o, c+32, 2)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		d = f
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cU = e5
ba:
	if cU&255 != 12 {
		goto bb
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f9 = *(*int64)(unsafe.Add(a, uint32(cN+e6<<5)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e7 = *(*int32)(unsafe.Add(a, uint32(au)+32))
	if uint32(e7) <= 19 {
		goto bc
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if av == 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bo = (0-bn)&7 + bn
	bp = bo + 20
	e9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if base.B2i32(uint32(e9) < uint32(bp))|base.B2i32(uint32(bp) < uint32(bn)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bp
	if bo != 0 {
		x = bo
		goto w
	}
v:
	m.StepsLeft = b - 1
	fa = Fn2611(m, au, 20)
	a = m.M
	b = m.StepsLeft
	bq = fa
bd:
	if bq != 0 {
		x = bq
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(fb)+73)) = uint8(fc)
	d = f
	goto a
O:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cJ = *(*int32)(unsafe.Add(a, uint32(F+eB<<5)+16))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cJ
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eD = Fn3181(m, eC+240, cJ, c+32)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto be
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cL = l0 + eN<<5
	f7 = *(*int64)(unsafe.Add(a, uint32(cL+628)))
	eO = *(*int32)(unsafe.Add(a, uint32(cL+640)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(eP) <= 23 {
		goto bf
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bk = (0-bj)&7 + bj
	bl = bk + 24
	eR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(eR) < uint32(bl))|base.B2i32(uint32(bl) < uint32(bj)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bl
	if bk != 0 {
		s = bk
		goto bg
	}
x:
	m.StepsLeft = b - 1
	eS = Fn2611(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bm = eS
bh:
	if bm == 0 {
		goto s
	}
	s = bm
bg:
	eT = 1036
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(eT)
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eO
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cM
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = f7
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	eV = eU & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(eV)
	g = s
	goto b
P:
	m.StepsLeft = b - 1
	cI = Fn2762(m, l0)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		d = f
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f5 = *(*int64)(unsafe.Add(a, uint32(l0+er<<5+628)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	es = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if uint32(es) <= 19 {
		goto bi
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bc = (0-bb)&7 + bb
	bd = bc + 20
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if base.B2i32(uint32(eu) < uint32(bd))|base.B2i32(uint32(bd) < uint32(bb)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	if bc != 0 {
		w = bc
		goto z
	}
y:
	m.StepsLeft = b - 1
	ev = Fn2611(m, an, 20)
	a = m.M
	b = m.StepsLeft
	be = ev
bj:
	if be != 0 {
		w = be
		goto z
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(ew)+73)) = uint8(ex)
	d = f
	goto a
N:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = d6 + 240
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = *(*float64)(unsafe.Add(a, uint32(F+d7<<5)+16))
	a2 = 0
	d8 = m.G0
	e = d8 - 48
	m.G0 = e
	if base.B2i32(base.F64_ge(C, float64(-2.147483648e+09)) == a2)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(C)&9223372036854775807))|(base.B2i32(base.F64_le(C, float64(2.147483647e+09)) == a2)|base.F64_ne(C, base.F64_trunc(C))) == a2 {
		goto bk
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	ed = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ed&1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ee = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 6
	*(*int64)(unsafe.Add(a, _consts[4])) = 94489280506
	ef = 101
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(ef)
	*(*int32)(unsafe.Add(a, _consts[6])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[7])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[8])) = 9
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
A:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e
	m.StepsLeft = b - 1
	Fn10886(m, C, e+36)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+eg))) = uint8(eh)
	m.StepsLeft = b - 1
	ei = Fn3173(m, cA, cz, e, cH)
	a = m.M
	b = m.StepsLeft
	a5 = ei
bl:
	m.G0 = e + 48
	if a5 == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = a5
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a6 = F + ej<<5
	ek = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	f4 = *(*float64)(unsafe.Add(a, uint32(a6)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	el = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if uint32(el) <= 31 {
		goto bm
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	a8 = (0-a7)&7 + a7
	a9 = a8 + 32
	en = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.B2i32(uint32(en) < uint32(a9))|base.B2i32(uint32(a9) < uint32(a7)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a9
	if a8 != 0 {
		u = a8
		goto r
	}
B:
	m.StepsLeft = b - 1
	eo = Fn2611(m, al, 32)
	a = m.M
	b = m.StepsLeft
	ba = eo
bn:
	if ba != 0 {
		u = ba
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep)+73)) = uint8(eq)
	d = f
	goto a
bk:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	a3 = base.I32_trunc_sat_f64_s(C)
	if a3 < cB {
		goto bo
	}
	a4 = e
	ak = a3
bp:
	cC = e + 12
	cD = cC - a4
	if cD <= 9 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	eb = Fn622(m, a4, ak)
	a = m.M
	b = m.StepsLeft
	cG = eb
bs:
	m.StepsLeft = b - 1
	ec = Fn3173(m, cA, cz, e, cG-e)
	a = m.M
	b = m.StepsLeft
	a5 = ec
	goto bl
bo:
	d9 = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d9)
	a4 = e | 1
	ak = 0 - a3
	goto bp
bq:
	cE = 1
	cF = int32(uint32((32-base.I32_clz(ak|cE))*1233) >> 12)
	ea = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[10])))
	if cD < cF-base.B2i32(uint32(ak) < uint32(ea))+cE {
		cG = cC
		goto bs
	}
	goto br
bm:
	m.StepsLeft = b - 1
	em = Fn2612(m, al, 32)
	a = m.M
	b = m.StepsLeft
	ba = em
	goto bn
z:
	ey = 1033
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = f5
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	eA = ez&248 | 4
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(eA)
	g = w
	goto b
bi:
	m.StepsLeft = b - 1
	et = Fn2612(m, an, 20)
	a = m.M
	b = m.StepsLeft
	be = et
	goto bj
be:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f6 = *(*int64)(unsafe.Add(a, uint32(l0+eE<<5+628)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(eG) <= 31 {
		goto bt
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bg = (0-bf)&7 + bf
	bh = bg + 32
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(eI) < uint32(bh))|base.B2i32(uint32(bh) < uint32(bf)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bh
	if bg != 0 {
		r = bg
		goto bu
	}
C:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, ap, 32)
	a = m.M
	b = m.StepsLeft
	bi = eJ
bv:
	if bi == 0 {
		goto s
	}
	r = bi
bu:
	eK = 1034
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(eK)
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cK
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cK
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = f6
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(eF)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	eM = eL & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(eM)
	g = r
	goto b
bt:
	m.StepsLeft = b - 1
	eH = Fn2612(m, ap, 32)
	a = m.M
	b = m.StepsLeft
	bi = eH
	goto bv
bf:
	m.StepsLeft = b - 1
	eQ = Fn2612(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bm = eQ
	goto bh
a8:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if eY != 1 {
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+88)))
	e1 = e0 | 8
	*(*uint16)(unsafe.Add(a, uint32(cO)+88)) = uint16(e1)
	goto h
a9:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cQ - cR
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cS = (e3 + cR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cS
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cS<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cT)
	cU = cT
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 190, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
w:
	fd = 1033
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ff = fe & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ff)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = f9&-4294967296 | f8
	g = x
	goto b
bc:
	m.StepsLeft = b - 1
	e8 = Fn2612(m, au, 20)
	a = m.M
	b = m.StepsLeft
	bq = e8
	goto bd
a1:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 317, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
a2:
	fh = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	aw = fh
	goto a5
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(cX<<2)+uint32(_consts[11])))
	cY = fi
	goto a4
u:
	fq = 1032
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(fq)
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = ga
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	fs = fr & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(fs)
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gb = *(*int64)(unsafe.Add(a, uint32(cZ+ft<<5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gb
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c0)
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if fu == c0 {
		g = n
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(c1)+160))
	fy = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fA
	gc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gc
	m.StepsLeft = b - 1
	fB = Fn3150(m, fw, fv, aw, 1, fx, fz, c+16)
	a = m.M
	b = m.StepsLeft
	if fB != 0 {
		g = n
		goto b
	}
	d = f
	goto a
a6:
	m.StepsLeft = b - 1
	fl = Fn2612(m, ax, 24)
	a = m.M
	b = m.StepsLeft
	bu = fl
	goto a7
f:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c4 = F + fD<<5
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32((c5-17)&255) <= 1 {
		goto bw
	}
	c6 = (c5 - 25) & 255
	if uint32(c6) <= 81 {
		goto bx
	}
	c7 = 0
by:
	bw = c7
bz:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bw
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gd = *(*int64)(unsafe.Add(a, uint32(l0+fG<<5+628)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fH = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if uint32(fH) <= 23 {
		goto bA
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	by = (0-bx)&7 + bx
	bz = by + 24
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if base.B2i32(uint32(fJ) < uint32(bz))|base.B2i32(uint32(bz) < uint32(bx)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bz
	if by != 0 {
		t = by
		goto E
	}
D:
	m.StepsLeft = b - 1
	fK = Fn2611(m, aA, 24)
	a = m.M
	b = m.StepsLeft
	bA = fK
bB:
	if bA != 0 {
		t = bA
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fL)+73)) = uint8(fM)
	d = f
	goto a
Q:
	fC = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[12])))
	c3 = fC
	goto R
bw:
	fE = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	bw = fE
	goto bz
bx:
	fF = *(*int32)(unsafe.Add(a, uint32(c6<<2)+uint32(_consts[11])))
	c7 = fF
	goto by
E:
	fN = 1031
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fN)
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c8
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = gd
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	fP = fO & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(fP)
	g = t
	goto b
bA:
	m.StepsLeft = b - 1
	fI = Fn2612(m, aA, 24)
	a = m.M
	b = m.StepsLeft
	bA = fI
	goto bB
aW:
	da = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c9 - da
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	db = (fV + da) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+db<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dc)
	G = dc
	goto aX
aY:
	if B&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 0
		d = g
		goto a
	}
	de = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, de, 1)
	a = m.M
	b = m.StepsLeft
	d = de
	goto a
g:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f2 + dm
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (f3 - dm) & 3
	if D&E != 0 {
		goto bC
	}
	if E != 0 {
		goto bD
	}
	if D != 0 {
		goto bE
	}
	if R != 0 {
		goto bF
	}
	if S != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	d = g
	goto a
i:
	dl = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, dl, 1)
	a = m.M
	b = m.StepsLeft
	d = dl
	goto a
aZ:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	df = 28
	bB = 255
	if base.B2i32(uint32((H-df)&bB) < uint32(df))|base.B2i32(uint32((H-73)&bB) < 6)|(base.B2i32(H == 17)|base.B2i32(uint32((H-56)&bB) < 16)) != 0 {
		goto F
	}
	switch H - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto F
	default:
	}
	if 2 < uint32((H-25)&255) {
		goto bH
	}
F:
	dg = G & 255
	switch dg - 3 {
	case 0, 11:
		goto bI
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto i
	case 12:
		goto g
	default:
	}
	if dg != 110 {
		goto i
	}
bI:
	if B&1 != 0 {
		goto bJ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fY + bC
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fZ - bC) & 3
	if G&255 == 110 {
		goto bK
	}
	di = bC
bL:
	*(*int32)(unsafe.Add(a, uint32(l5))) = di
	d = g
	goto a
bH:
	if G&255 != 15 {
		goto i
	}
	goto g
bJ:
	dh = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, dh, 1)
	a = m.M
	b = m.StepsLeft
	d = dh
	goto a
bK:
	di = 2
	goto bL
a0:
	dj = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, dj, 1)
	a = m.M
	b = m.StepsLeft
	d = dj
	goto a
bC:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	d = g
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 6
	d = g
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	d = g
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 3
	d = g
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 4
	d = g
	goto a
}
func Fn2859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fI, c, at, fJ, w, cH, cI, fK, cJ, cK, fL, fM, cL, fN, fO int32
	var bv, fP, bw, bx, fQ, f, cM, cN, cO, au, cP, fR, fS, fT, by, fU int32
	var bz, fV, fW, fX, fY, fZ, av, f0, f1, f2, f3, f4, aw, f5, cQ, ax int32
	var D, cR, f6, f7, f8, ay, f9, ga, az, bA, bB, bC, gb, gc, bD, gd int32
	var ge, s, gf, gg, gh, gi, cS, cT, gj, cU, cV, gk, gl, cW, cX, R int32
	var E, l, gm, gn, cY, S, cZ, gp, c0, gq, gr, bE, c1, c2, c3, c4 int32
	var c5, gs, gt, c6, c7, aA, c8, c9, da, gu, gv, gw, bF, db, aB, aC int32
	var gx, gy, dc, gz, bG, dd, F, G, de, aD, gA, gB, gC, df, aE, gD int32
	var gE, gF, gG, gH, gI, gJ, bH, dg, dh, gK, di, dj, dk, gL, gM, bI int32
	var x, gN, bJ, gO, bK, gP, gQ, g, dl, dm, dn, aF, do, gR, gS, gT int32
	var bL, gU, bM, gV, gW, gX, gY, gZ, aG, g0, g1, g2, g3, g4, aH, g5 int32
	var dp, aI, dq, dr, g6, ds, dt, du, g7, dv, g8, dw, g9, dx, dy, ha int32
	var T, hb, U, dz, dA, hc, dB, dC, hd, he, dD, dE, bN, dF, V, dG int32
	var bO, hf, dH, hg, hh, dI, B, dJ, hi, hj, bP, dK, bQ, dL, dM, dN int32
	var hk, W, hl, P, dO, dP, dQ, aJ, aK, hm, hn, aL, bR, dR, dS, ho int32
	var hp, hq, bS, hr, X, dT, dU, hs, ht, dV, dW, Y, bT, hu, dX, hv int32
	var hw, hx, hy, hz, H, dY, hA, dZ, hB, aM, hC, hD, aN, bU, bV, bW int32
	var hE, hF, bX, hG, hH, y, aO, hI, hJ, hK, hL, hM, d0, aP, d1, d2 int32
	var hN, Z, d3, d4, hO, d5, d6, hP, hQ, d7, d8, bY, hR, aa, d9, ea int32
	var hS, eb, ec, hT, hU, ed, ee, bZ, aQ, aR, I, d, hV, b0, hW, ef int32
	var b1, hX, hY, h, eg, eh, ei, k, ej, hZ, h0, h1, b2, h2, b3, h3 int32
	var h4, h5, h6, h7, aS, h8, h9, ia, ib, ic, aT, id, ek, aU, aV, el int32
	var ie, aW, ab, ig, em, en, J, ih, aX, b4, aY, ii, ac, ad, ij, aZ int32
	var ae, eo, af, ik, il, ep, eq, er, b5, a0, ag, im, es, ah, b6, et int32
	var in, io, eu, ev, ew, b7, ex, Q, b8, ey, ez, ip, eA, eB, iq, ir int32
	var eC, eD, ai, K, n, is, it, eE, aj, eF, iu, eG, iv, iw, b9, eH int32
	var eI, eJ, eK, eL, ix, iy, eM, eN, a1, eO, eP, eQ, iz, iA, iB, ca int32
	var eR, a2, a3, iC, iD, eS, iE, cb, cc, iF, iG, iH, eT, a4, a5, iI int32
	var iJ, a6, cd, ce, cf, iK, iL, cg, iM, iN, o, iO, iP, iQ, iR, i int32
	var eU, a7, iS, iT, iU, eV, a8, iV, iW, iX, iY, iZ, i0, i1, ak, i2 int32
	var i3, al, i4, i5, i6, a9, i7, i8, ba, ch, ci, cj, i9, ja, ck, jb int32
	var jc, t, jd, je, jf, C, eW, bb, jg, jh, bc, cl, cm, cn, ji, jj int32
	var co, jk, jl, e, jm, jn, jo, jp, jq, jr, cp, js, eX, am, eY, cq int32
	var jt, eZ, ju, jv, e0, q, r, e1, bd, jw, jx, jy, e2, be, jz, jA int32
	var jB, jC, jD, jE, jF, jG, bf, e3, e4, e5, jH, e6, e7, jI, jJ, e8 int32
	var jK, jL, jM, cr, jN, cs, jO, jP, j, e9, fa, fb, L, fc, jQ, jR int32
	var jS, ct, jT, cu, jU, jV, jW, jX, jY, bg, jZ, j0, j1, j2, j3, bh int32
	var j4, fd, bi, bj, fe, j5, cv, j6, an, j7, j8, j9, bk, ka, kb, bl int32
	var cw, cx, cy, kc, kd, cz, ke, kf, u, kg, kh, ki, ao, kj, ap, ff int32
	var fg, kk, fh, fi, kl, km, fj, z, fk, aq, N, p, kn, ko, fl, ar int32
	var fm, kp, fn, kq, kr, cA, fo, fp, fq, fr, fs, ks, kt, ft, fu, bm int32
	var fv, fw, fx, ku, kv, kw, cB, fy, bn, bo, kx, ky, fz, kz, cC, fA int32
	var bp, bq, fB, br, kA, kB, kC, fC, bs, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, fD, kL, as, fE, bt, kM, kN, bu, cD, cE, cF, kO, kP, cG, kQ int32
	var kR, v, fF, kS, kT, kU, A int32
	var kV, kW, kX, kY, fG, kZ, k0, k1, k2, k3, k4, k5, k6, k7, fH, k8 int64
	O = 0
	fI = m.G0
	c = fI - 112
	m.G0 = c
	at = l0 + 628
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kV = int64(*(*uint32)(unsafe.Add(a, uint32(at+fJ<<5))))
	w = l0 + 948
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cH != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	fL = Fn3351(m, w, c+60, 2)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		goto aa
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	cL = fM
ab:
	if cL&255 == 13 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 202, 0, 1)
	a = m.M
	b = m.StepsLeft
aa:
	A = 0
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return A
ac:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kW = *(*int64)(unsafe.Add(a, uint32(at+fN<<5)))
	fO = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(fO)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bv + 16
	fP = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fP
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = c + 60
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(fQ)+80))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+36))
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(cM)+36)) = cO
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bw + 20
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cO == au {
		goto ad
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	by = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if by == 0 {
		goto ae
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	aw = *(*int32)(unsafe.Add(a, uint32(f4+by<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = by - 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+392)))
	if f5 == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if cQ == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryFill(m, aw, int32(0), int32(393))
	ax = aw
o:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ax
	if ax == 0 {
		F = O
		G = bx
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn2833(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		F = O
		G = D
		goto d
	}
	cR = c + 60
	m.StepsLeft = b - 1
	f6 = Fn2617(m, l0, cR)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		F = O
		G = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2678(m, c+104, l0, cR)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if f7 == 0 {
		F = O
		G = D
		goto d
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	f9 = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if uint32(f9) <= 27 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bB = (0-bA)&7 + bA
	bC = bB + 28
	gb = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if base.B2i32(uint32(gb) < uint32(bC))|base.B2i32(uint32(bC) < uint32(bA)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bC
	if bB != 0 {
		s = bB
		goto q
	}
p:
	m.StepsLeft = b - 1
	gc = Fn2611(m, ay, 28)
	a = m.M
	b = m.StepsLeft
	bD = gc
ag:
	if bD != 0 {
		s = bD
		goto q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(gd)+73)) = uint8(ge)
	F = O
	G = D
d:
	de = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if de != 0 {
		goto ah
	}
ai:
	df = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if df != 0 {
		goto aj
	}
ak:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	bH = 0
	if F == bH {
		A = bH
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dg != 0 {
		goto al
	}
	dk = 0
	m.StepsLeft = b - 1
	gL = Fn3351(m, w, c+59, dk)
	a = m.M
	b = m.StepsLeft
	if gL == dk {
		A = bH
		goto c
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	bI = gM
am:
	x = 0
	if bI&255 == 47 {
		goto an
	}
	bf = x
	e3 = bI
ao:
	if e3&255 == 48 {
		goto ap
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kK + fD
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kL - fD) & 3
	as = 0
aq:
	if as|bf == 0 {
		goto ar
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kM = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	if uint32(kM) <= 27 {
		goto as
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	cE = (0-cD)&7 + cD
	cF = cE + 28
	kO = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if base.B2i32(uint32(kO) < uint32(cF))|base.B2i32(uint32(cF) < uint32(cD)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cF
	if cE != 0 {
		v = cE
		goto s
	}
r:
	m.StepsLeft = b - 1
	kP = Fn2611(m, bt, 28)
	a = m.M
	b = m.StepsLeft
	cG = kP
at:
	if cG != 0 {
		v = cG
		goto s
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kR = 1
	*(*uint8)(unsafe.Add(a, uint32(kQ)+73)) = uint8(kR)
	A = 0
	goto c
Z:
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cH - cI
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cJ = (fK + cI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cJ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cK)
	cL = cK
	goto ab
ad:
	fR = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, fR, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	F = O
	G = bx
	goto d
ae:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = fU + 1
	fV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(fV) < uint32(bz) {
		goto au
	}
av:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(fX) < uint32(bz) {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	av = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		base.MemoryFill(m, av, int32(0), int32(400))
		f0 = *(*int32)(unsafe.Add(a, uint32(f)))
		f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f0+f1<<2))) = av
		f2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = f2 + 1
		ax = av
		goto o
	}
t:
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(fT)+73)) = uint8(f3)
	ax = 0
	goto o
au:
	m.StepsLeft = b - 1
	fW = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto t
	}
	goto av
aw:
	fY = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	fZ = Fn2953(m, f+140, bz-fY)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		goto t
	}
	goto ax
q:
	gf = 1077
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(gf)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	gh = gg & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(gh)
	kX = *(*int64)(unsafe.Add(a, uint32(D)+4))
	gi = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = f8
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = kX
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cS != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	gk = Fn3351(m, w, c+104, 2)
	a = m.M
	b = m.StepsLeft
	if gk == 0 {
		goto az
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	cW = gl
aA:
	if cW&255 == 14 {
		goto aB
	}
	cX = base.I32_wrap_i64(kW)
	R = m.G0
	E = R + -64
	m.G0 = E
	m.StepsLeft = b - 1
	l = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	cY = l + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	m.StepsLeft = b - 1
	S = Fn3273(m, l0+88, cX)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cZ) <= uint32(S) {
		goto aD
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	c0 = gp + S
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+S<<2)))
	bE = cX - gr
	if S != 0 {
		goto aE
	}
	c4 = 1073741823
	if uint32(bE-c4) < 3221225472 {
		aA = c4
		goto u
	}
	c5 = 1073741823
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+52))
	c6 = gt + bE
	if uint32(c5) <= uint32(c6) {
		goto aF
	}
	c7 = c6
aG:
	aA = c7
u:
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = aA
	c8 = R + -11
	c9 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c8, c9, R+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = c0
	da = R + -22
	m.StepsLeft = b - 1
	Fn2728(m, da, c9, R+-48)
	a = m.M
	b = m.StepsLeft
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	m.StepsLeft = b - 1
	gw = Fn1116(m, l, gv, gu, c0, aA, 192, E)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto aH
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if db != 0 {
		goto aI
	}
	bG = bF
aJ:
	if bG != cY {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = E - -64
az:
	dd = 0
aM:
	F = dd
	G = s
	goto d
af:
	m.StepsLeft = b - 1
	ga = Fn2612(m, ay, 28)
	a = m.M
	b = m.StepsLeft
	bD = ga
	goto ag
aB:
	dd = 1
	goto aM
ay:
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cS - cT
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cU = (gj + cT) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cU<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(cV)
	cW = cV
	goto aA
aD:
	m.StepsLeft = b - 1
	Fn10874(m, S, cZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(gm)+73)) = uint8(gn)
	goto v
aE:
	c1 = 1073741823
	c2 = bE + 1
	if uint32(c1) <= uint32(c2) {
		goto aN
	}
	c3 = c2
aO:
	aA = c3
	goto u
aN:
	c3 = c1
	goto aO
aF:
	c7 = c5
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2729(m, l0, l, 196)
	a = m.M
	b = m.StepsLeft
	goto v
aI:
	aB = bF
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	if aC != 0 {
		goto aQ
	}
aR:
	dc = aB + 4
	if uint32(dc) < uint32(bF+db<<2) {
		aB = dc
		goto aP
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = gz
	goto aJ
aQ:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+28)))
	if gx&1 != 0 {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	gy = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	Fn1062(m, gy)
	a = m.M
	b = m.StepsLeft
	goto aT
aK:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto aL
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gA = *(*int32)(unsafe.Add(a, uint32(aD)+700))
	gB = *(*int32)(unsafe.Add(a, uint32(aD)+704))
	*(*int32)(unsafe.Add(a, uint32(gA+gB<<2))) = de
	gC = *(*int32)(unsafe.Add(a, uint32(aD)+704))
	*(*int32)(unsafe.Add(a, uint32(aD)+704)) = gC + 1
	goto ai
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gD = *(*int32)(unsafe.Add(a, uint32(aE)+140))
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+144))
	*(*int32)(unsafe.Add(a, uint32(gD+gE<<2))) = df
	gF = *(*int32)(unsafe.Add(a, uint32(aE)+144))
	*(*int32)(unsafe.Add(a, uint32(aE)+144)) = gF + 1
	goto ak
al:
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dg - dh
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	di = (gK + dh) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = di
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+di<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(dj)
	bI = dj
	goto am
an:
	gN = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(gN)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bJ + 16
	gO = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = gO
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = c + 60
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(gQ)+80))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+36))
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(dl)+36)) = dn
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bK + 20
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gP
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dn == aF {
		goto aU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(do)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if bL == 0 {
		goto aV
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+140))
	aH = *(*int32)(unsafe.Add(a, uint32(g4+bL<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = bL - 1
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+392)))
	if g5 == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if dp == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
w:
	base.MemoryFill(m, aH, int32(0), int32(393))
	aI = aH
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	if aI == 0 {
		goto aW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dq != 0 {
		goto aX
	}
	dt = c + 104
	du = 0
	m.StepsLeft = b - 1
	g7 = Fn3351(m, w, dt, du)
	a = m.M
	b = m.StepsLeft
	if g7 == du {
		goto aY
	}
	dv = dt
aZ:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if g8 == 13 {
		goto a0
	}
	dw = l0 + 756
	g9 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = g9 + dx
	dy = l0 + 752
	ha = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = (ha - dx) & 3
	T = 0
	hb = m.G0
	U = hb - 16
	m.G0 = U
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dz != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	hd = Fn3351(m, l0+948, U+15, 2)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		goto a2
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(U)+15)))
	dD = he
a3:
	if 15 == dD {
		goto a4
	}
	dE = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 267, dE)
	a = m.M
	b = m.StepsLeft
	bN = dE
y:
	m.G0 = U + 16
	if bN == 0 {
		q = T
		r = x
		goto a
	}
	dF = c + 59
	V = w - 948
	dG = *(*int32)(unsafe.Add(a, uint32(V)+756))
	if dG != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	hh = Fn3351(m, w, dF, 0)
	a = m.M
	b = m.StepsLeft
	dI = hh
a6:
	if dI == 0 {
		q = T
		r = x
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	switch B - 11 {
	case 0, 2:
		goto a7
	default:
	}
	dK = 28
	bQ = 255
	if base.B2i32(uint32((B-dK)&bQ) < uint32(dK))|base.B2i32(uint32((B-73)&bQ) < 6)|(base.B2i32(B == 17)|base.B2i32(uint32((B-56)&bQ) < 16)) == 0 {
		goto a8
	}
a9:
	dM = 1
ba:
	if dM == 0 {
		goto bb
	}
	dN = 0
	hk = m.G0
	W = hk - 16
	m.G0 = W
	hl = m.G0
	P = hl - 32
	m.G0 = P
	dO = l0 + 624
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dQ = dP << 5
	aJ = dO + dQ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((aK-17)&255) <= 1 {
		goto bc
	}
	m.StepsLeft = b - 1
	ht = Fn3364(m, aK&255)
	a = m.M
	b = m.StepsLeft
	dV = aK
	dW = dQ
	Y = ht
bd:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+dW+628)))
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+5)))
	if hv&1 == 0 {
		goto be
	}
bf:
	if Y == 536871040 {
		goto bg
	}
	if Y != 536870925 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 8432773
	m.StepsLeft = b - 1
	hx = Fn2688(m, l0, bT, 171, P)
	a = m.M
	b = m.StepsLeft
	if hx == 0 {
		goto h
	}
	H = 536870925
i:
	m.G0 = P + 32
	if H == 0 {
		aP = dN
		goto A
	}
	dY = l0 + 628
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kY = *(*int64)(unsafe.Add(a, uint32(dY+hA<<5)))
	if H == 536870925 {
		goto bh
	}
bi:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hC = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if uint32(hC) <= 23 {
		goto bj
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bV = (0-bU)&7 + bU
	bW = bV + 24
	hE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if base.B2i32(uint32(hE) < uint32(bW))|base.B2i32(uint32(bW) < uint32(bU)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bW
	if bV != 0 {
		y = bV
		goto C
	}
B:
	m.StepsLeft = b - 1
	hF = Fn2611(m, aM, 24)
	a = m.M
	b = m.StepsLeft
	bX = hF
bk:
	if bX != 0 {
		y = bX
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hH = 1
	*(*uint8)(unsafe.Add(a, uint32(hG)+73)) = uint8(hH)
	aP = dN
A:
	m.G0 = W + 16
	if aP == 0 {
		goto f
	}
	d1 = aP
bl:
	d2 = 16
	hN = m.G0
	Z = hN - d2
	m.G0 = Z
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d3 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	hP = Fn3351(m, l0+948, Z+15, 2)
	a = m.M
	b = m.StepsLeft
	if hP == 0 {
		goto bn
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+15)))
	d7 = hQ
bo:
	if d2 == d7 {
		goto bp
	}
	d8 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 260, d8)
	a = m.M
	b = m.StepsLeft
	bY = d8
D:
	m.G0 = Z + 16
	if bY == 0 {
		q = T
		r = x
		goto a
	}
	hR = m.G0
	aa = hR - 16
	m.G0 = aa
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d9 != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	hT = Fn3351(m, l0+948, aa+15, 2)
	a = m.M
	b = m.StepsLeft
	if hT == 0 {
		goto br
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+15)))
	ed = hU
bs:
	if 13 == ed {
		goto bt
	}
	ee = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 198, ee)
	a = m.M
	b = m.StepsLeft
	bZ = ee
E:
	m.G0 = aa + 16
	if bZ == 0 {
		q = T
		r = x
		goto a
	}
	aQ = d1
bu:
	aR = c + 60
	I = m.G0
	d = I + -64
	m.G0 = d
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kZ = *(*int64)(unsafe.Add(a, uint32(l0+hV<<5+628)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b0 + 16
	hW = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = I + -20
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hW
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(ef)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = I + -52
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(hY)+80))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+36))
	ei = eh + ef
	*(*int32)(unsafe.Add(a, uint32(eg)+36)) = ei
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b1 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hX
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eh
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ei == k {
		goto bv
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if b2 == 0 {
		goto bw
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+140))
	aT = *(*int32)(unsafe.Add(a, uint32(ic+b2<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = b2 - 1
	id = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+392)))
	if id == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if ek == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
F:
	base.MemoryFill(m, aT, int32(0), int32(393))
	aU = aT
G:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aU
	if aU == 0 {
		i = k
		goto b
	}
	aV = I + -52
	el = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ie = m.G0
	aW = ie - 32
	m.G0 = aW
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+392)))
	if ig != 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if es == 0 {
		goto by
	}
	ah = ab + 20
	b6 = es<<4 - 16
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = 4
	in = *(*int32)(unsafe.Add(a, uint32(ah-et)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	eu = aW + et
	ev = *(*int32)(unsafe.Add(a, uint32(ah-12)))
	m.StepsLeft = b - 1
	Fn2725(m, eu, aV, ev)
	a = m.M
	b = m.StepsLeft
	ew = 0
	m.StepsLeft = b - 1
	b7 = Fn2726(m, aV, el, eu, ev, io, in, ew)
	a = m.M
	b = m.StepsLeft
	if b7 == ew {
		Q = b7
		goto e
	}
	ex = 16
	if b6 != 0 {
		ah = ah + ex
		b6 = b6 - ex
		goto bz
	}
	Q = b7
e:
	m.G0 = aW + 32
	if Q == 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	b8 = Fn2833(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		i = k
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ey != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	iq = Fn3351(m, l0+948, I+-8, 2)
	a = m.M
	b = m.StepsLeft
	if iq == 0 {
		i = k
		goto b
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	eC = ir
bB:
	if eC != 14 {
		goto bC
	}
	cc = I + -52
	m.StepsLeft = b - 1
	Fn3160(m, cc, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iF = Fn2617(m, l0, cc)
	a = m.M
	b = m.StepsLeft
	if iF == 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn2678(m, I+-8, l0, cc)
	a = m.M
	b = m.StepsLeft
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if iG == 0 {
		i = k
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eT = l0 + 920
	a4 = 28
	a5 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	if uint32(iI) < uint32(a4) {
		goto bD
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ce = (0-cd)&7 + cd
	cf = ce + a4
	iK = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if base.B2i32(uint32(iK) < uint32(cf))|base.B2i32(uint32(cf) < uint32(cd)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cf
	if ce != 0 {
		o = ce
		goto I
	}
H:
	m.StepsLeft = b - 1
	iL = Fn2611(m, a5, a4)
	a = m.M
	b = m.StepsLeft
	cg = iL
bE:
	if cg != 0 {
		o = cg
		goto I
	}
	iM = *(*int32)(unsafe.Add(a, uint32(eT)))
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(iM)+73)) = uint8(iN)
	o = 0
I:
	if o == 0 {
		i = k
		goto b
	}
	iO = 1077
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(iO)
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	iQ = iP & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(iQ)
	k0 = *(*int64)(unsafe.Add(a, uint32(b8)+4))
	iR = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(iR)
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = iH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = k0
	i = o
b:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if eU != 0 {
		goto bF
	}
bG:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eV != 0 {
		goto bH
	}
bI:
	iY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(iY))) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i1
	m.G0 = d - -64
	if i == 0 {
		goto f
	}
	ak = 0
	i2 = 2
	i3 = m.G0
	al = i3 - 16
	m.G0 = al
	m.StepsLeft = b - 1
	i4 = Fn2617(m, l0, aR)
	a = m.M
	b = m.StepsLeft
	if i4 == ak {
		C = ak
		goto j
	}
	m.StepsLeft = b - 1
	Fn2678(m, al+8, l0, aR)
	a = m.M
	b = m.StepsLeft
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+12)))
	if i5 == 0 {
		C = ak
		goto j
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if uint32(i7) <= 27 {
		goto bJ
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto J
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ci = (0-ch)&7 + ch
	cj = ci + 28
	i9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if base.B2i32(uint32(i9) < uint32(cj))|base.B2i32(uint32(cj) < uint32(ch)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cj
	if ci != 0 {
		t = ci
		goto K
	}
J:
	m.StepsLeft = b - 1
	ja = Fn2611(m, a9, 28)
	a = m.M
	b = m.StepsLeft
	ck = ja
bK:
	if ck != 0 {
		t = ck
		goto K
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jc = 1
	*(*uint8)(unsafe.Add(a, uint32(jb)+73)) = uint8(jc)
	C = 0
j:
	m.G0 = al + 16
	if C == 0 {
		goto bL
	}
	eW = l0 + 920
	bb = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	if uint32(jg) <= 23 {
		goto bM
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc == 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cm = (0-cl)&7 + cl
	cn = cm + 24
	ji = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if base.B2i32(uint32(ji) < uint32(cn))|base.B2i32(uint32(cn) < uint32(cl)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cn
	if cm != 0 {
		e = cm
		goto M
	}
L:
	m.StepsLeft = b - 1
	jj = Fn2611(m, bb, 24)
	a = m.M
	b = m.StepsLeft
	co = jj
bN:
	if co != 0 {
		e = co
		goto M
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eW)))
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(jk)+73)) = uint8(jl)
	e = 0
M:
	if aQ != 0 {
		goto bO
	}
	if e == 0 {
		goto bP
	}
	jp = 1070
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	jr = jq & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(jr)
	k4 = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = k4
bQ:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = e
	cp = 1
N:
	if cp == 0 {
		q = ak
		r = C
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(at+js<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(C)+8)) = uint32(k5)
	eX = c + 59
	am = w - 948
	eY = *(*int32)(unsafe.Add(a, uint32(am)+756))
	if eY != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	jv = Fn3351(m, w, eX, 1)
	a = m.M
	b = m.StepsLeft
	e0 = jv
bS:
	q = e0
	r = C
a:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if e1 != 0 {
		goto bT
	}
bU:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if e2 != 0 {
		goto bV
	}
bW:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF
	if q == 0 {
		goto bX
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	bf = r
	e3 = jG
	goto ao
f:
	q = 0
	r = x
	goto a
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, gR, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	gU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bM = gU + 1
	gV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(gV) < uint32(bM) {
		goto bY
	}
bZ:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(gX) < uint32(bM) {
		goto b0
	}
b1:
	m.StepsLeft = b - 1
	aG = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		base.MemoryFill(m, aG, int32(0), int32(400))
		g0 = *(*int32)(unsafe.Add(a, uint32(g)))
		g1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g0+g1<<2))) = aG
		g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = g2 + 1
		aI = aG
		goto x
	}
O:
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(gT)+73)) = uint8(g3)
	aI = 0
	goto x
bY:
	m.StepsLeft = b - 1
	gW = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		goto O
	}
	goto bZ
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	gZ = Fn2953(m, g+140, bM-gY)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto O
	}
	goto b1
aW:
	q = 0
	r = x
	goto a
aY:
	q = 0
	r = x
	goto a
aX:
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dq - dr
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ds = (g6 + dr) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ds
	dv = l0 + ds<<5 + 624
	goto aZ
a0:
	aQ = 0
	goto bu
a1:
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dz - dA
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dB = (hc + dA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dB<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(U)+15)) = uint8(dC)
	dD = dC
	goto a3
a2:
	bN = 0
	goto y
a4:
	bN = 1
	goto y
a5:
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(V)+756)) = dG - bO
	hf = *(*int32)(unsafe.Add(a, uint32(V)+752))
	dH = (hf + bO) & 3
	*(*int32)(unsafe.Add(a, uint32(V)+752)) = dH
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(V+dH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(hg)
	dI = bO
	goto a6
a7:
	dJ = 16
	if B == 11 {
		goto b2
	}
	m.StepsLeft = b - 1
	hj = Fn2884(m, l0, dJ, l1)
	a = m.M
	b = m.StepsLeft
	bP = hj
b3:
	if bP != 0 {
		d1 = bP
		goto bl
	}
	goto f
b2:
	m.StepsLeft = b - 1
	hi = Fn2883(m, l0, dJ, l1)
	a = m.M
	b = m.StepsLeft
	bP = hi
	goto b3
b4:
	dM = base.B2i32(uint32((B-25)&255) < 3)
	goto ba
a8:
	dL = B - 72
	if base.B2i32(35 <= uint32(dL&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(dL))%64)))&1 == 0) != 0 {
		goto b4
	}
	goto a9
bb:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 183, 0, 1)
	a = m.M
	b = m.StepsLeft
	q = T
	r = x
	goto a
b5:
	m.StepsLeft = b - 1
	Fn10874(m, bR, dS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if aL&-268435456 == 268435456 {
		goto b6
	}
	bS = aL & -268238848
	if bS != 537001984 {
		goto b7
	}
	X = 2
g:
	if X != hn-hm {
		goto b8
	}
	dT = aK
b9:
	dU = dP << 5
	hs = *(*int32)(unsafe.Add(a, uint32(dO+dU)+16))
	dV = dT
	dW = dU
	Y = hs
	goto bd
b6:
	bR = aL & 268435455
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+276))
	if uint32(dS) <= uint32(bR) {
		goto b5
	}
	ho = *(*int32)(unsafe.Add(a, uint32(dR)+272))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+bR<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	X = hq
	goto g
ca:
	X = 3
	goto g
b7:
	if bS == 536936448 {
		X = 1
		goto g
	}
	if bS != 536870912 {
		goto ca
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL&65535*12)+uint32(_consts[1])))
	X = hr
	goto g
b8:
	dT = 126
	goto b9
h:
	H = 0
	goto i
bg:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8482065
	m.StepsLeft = b - 1
	hz = Fn2688(m, l0, bT, 171, P+16)
	a = m.M
	b = m.StepsLeft
	if hz != 0 {
		H = 536871040
		goto i
	}
	goto h
z:
	m.StepsLeft = b - 1
	hy = Fn2679(m, l0, Y, bT, l1, dV&255)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto h
	}
	H = Y
	goto i
be:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+33)))
	if hw&64 == 0 {
		goto z
	}
	goto bf
bh:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(dZ)+168))
	*(*int32)(unsafe.Add(a, uint32(dZ)+168)) = hB + 1
	goto bi
C:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aO
	hI = 1030
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(hI)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = kY
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	hK = hJ & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(hK)
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fG = *(*int64)(unsafe.Add(a, uint32(dY+hL<<5)))
	*(*int64)(unsafe.Add(a, uint32(W))) = fG
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = fG
	m.StepsLeft = b - 1
	hM = Fn2867(m, l0, H, 15, W, aO)
	a = m.M
	b = m.StepsLeft
	if hM != 0 {
		goto cb
	}
	d0 = aO
cc:
	aP = d0
	goto A
bj:
	m.StepsLeft = b - 1
	hD = Fn2612(m, aM, 24)
	a = m.M
	b = m.StepsLeft
	bX = hD
	goto bk
cb:
	d0 = y
	goto cc
bm:
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d3 - d4
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d5 = (hO + d4) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d5<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+15)) = uint8(d6)
	d7 = d6
	goto bo
bn:
	bY = 0
	goto D
bp:
	bY = 1
	goto D
bq:
	ea = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d9 - ea
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eb = (hS + ea) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eb<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aa)+15)) = uint8(ec)
	ed = ec
	goto bs
br:
	bZ = 0
	goto E
bt:
	bZ = 1
	goto E
bv:
	hZ = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, hZ, 133, d, 2)
	a = m.M
	b = m.StepsLeft
	i = k
	goto b
bw:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = h2 + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(h3) < uint32(b3) {
		goto cd
	}
ce:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(h5) < uint32(b3) {
		goto cf
	}
cg:
	m.StepsLeft = b - 1
	aS = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		base.MemoryFill(m, aS, int32(0), int32(400))
		h8 = *(*int32)(unsafe.Add(a, uint32(h)))
		h9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h8+h9<<2))) = aS
		ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = ia + 1
		aU = aS
		goto G
	}
P:
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(h1)+73)) = uint8(ib)
	aU = 0
	goto G
cd:
	m.StepsLeft = b - 1
	h4 = Fn2953(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if h4 == 0 {
		goto P
	}
	goto ce
cf:
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+144))
	m.StepsLeft = b - 1
	h7 = Fn2953(m, h+140, b3-h6)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		goto P
	}
	goto cg
bx:
	em = 1
	en = 0
	J = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if J != 0 {
		goto ch
	}
	aX = en
ci:
	b4 = J + aX<<2
	aY = b4 + aX<<4
	if J == 0 {
		aZ = en
		ae = b4
		goto k
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1 < uint32(ii) {
		goto cj
	}
	ac = aX<<2 + J + 16
	ad = J + 4
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) <= uint32(ac) {
		aZ = ad
		ae = ac
		goto k
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ij) <= 1 {
		ac = ac + 16
		ad = ad + 4
		goto ck
	}
	aZ = ad
	ae = ac
k:
	if ae == aY {
		Q = em
		goto e
	}
	eo = aZ
	af = ae
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(af)+8))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(af)+12)))
	ep = aW + 4
	eq = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn2725(m, ep, aV, eq)
	a = m.M
	b = m.StepsLeft
	er = 0
	m.StepsLeft = b - 1
	b5 = Fn2726(m, aV, el, ep, eq, il, ik, er)
	a = m.M
	b = m.StepsLeft
	if b5 == er {
		Q = b5
		goto e
	}
	a0 = eo + 4
	ag = af + 16
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) <= uint32(ag) {
		goto cn
	}
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(im) < 2 {
		a0 = a0 + 4
		ag = ag + 16
		goto cm
	}
cn:
	if ag != aY {
		eo = a0
		af = ag
		goto cl
	}
	Q = b5
	goto e
ch:
	aX = em << (uint(32-ih) % 32)
	goto ci
cj:
	aZ = J
	ae = b4
	goto k
by:
	Q = 1
	goto e
bA:
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ey - ez
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eA = (ip + ez) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(eB)
	eC = eB
	goto bB
bC:
	eD = base.I32_wrap_i64(kZ)
	ai = m.G0
	K = ai + -64
	m.G0 = K
	m.StepsLeft = b - 1
	n = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	eE = n + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	m.StepsLeft = b - 1
	aj = Fn3273(m, l0+88, eD)
	a = m.M
	b = m.StepsLeft
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(eF) <= uint32(aj) {
		goto cp
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	eG = iu + aj
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iw = *(*int32)(unsafe.Add(a, uint32(iv+aj<<2)))
	b9 = eD - iw
	if aj != 0 {
		goto cq
	}
	eK = 1073741823
	if uint32(b9-eK) < 3221225472 {
		a1 = eK
		goto Q
	}
	eL = 1073741823
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+52))
	eM = iy + b9
	if uint32(eL) <= uint32(eM) {
		goto cr
	}
	eN = eM
cs:
	a1 = eN
Q:
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = a1
	eO = ai + -11
	eP = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, eO, eP, ai+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = eG
	eQ = ai + -22
	m.StepsLeft = b - 1
	Fn2728(m, eQ, eP, ai+-48)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	m.StepsLeft = b - 1
	iB = Fn1116(m, n, iA, iz, eG, a1, 192, K)
	a = m.M
	b = m.StepsLeft
	if iB != 0 {
		goto ct
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	eR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eR != 0 {
		goto cu
	}
	cb = ca
cv:
	if cb != eE {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
R:
	m.G0 = K - -64
	i = k
	goto b
cp:
	m.StepsLeft = b - 1
	Fn10874(m, aj, eF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	is = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is)+73)) = uint8(it)
	goto R
cq:
	eH = 1073741823
	eI = b9 + 1
	if uint32(eH) <= uint32(eI) {
		goto cy
	}
	eJ = eI
cz:
	a1 = eJ
	goto Q
cy:
	eJ = eH
	goto cz
cr:
	eN = eL
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn2729(m, l0, n, 193)
	a = m.M
	b = m.StepsLeft
	goto R
cu:
	a2 = ca
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	if a3 != 0 {
		goto cB
	}
cC:
	eS = a2 + 4
	if uint32(eS) < uint32(ca+eR<<2) {
		a2 = eS
		goto cA
	}
	iE = *(*int32)(unsafe.Add(a, uint32(n)))
	cb = iE
	goto cv
cB:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+28)))
	if iC&1 != 0 {
		goto cD
	}
cE:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto cC
cD:
	iD = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn1062(m, iD)
	a = m.M
	b = m.StepsLeft
	goto cE
cw:
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto cx
bD:
	m.StepsLeft = b - 1
	iJ = Fn2612(m, a5, a4)
	a = m.M
	b = m.StepsLeft
	cg = iJ
	goto bE
bF:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(a7)+700))
	iT = *(*int32)(unsafe.Add(a, uint32(a7)+704))
	*(*int32)(unsafe.Add(a, uint32(iS+iT<<2))) = eU
	iU = *(*int32)(unsafe.Add(a, uint32(a7)+704))
	*(*int32)(unsafe.Add(a, uint32(a7)+704)) = iU + 1
	goto bG
bH:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(a8)+140))
	iW = *(*int32)(unsafe.Add(a, uint32(a8)+144))
	*(*int32)(unsafe.Add(a, uint32(iV+iW<<2))) = eV
	iX = *(*int32)(unsafe.Add(a, uint32(a8)+144))
	*(*int32)(unsafe.Add(a, uint32(a8)+144)) = iX + 1
	goto bI
K:
	jd = 1077
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(jd)
	je = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	jf = je & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(jf)
	k1 = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(i2)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i6
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = k1
	C = t
	goto j
bJ:
	m.StepsLeft = b - 1
	i8 = Fn2612(m, a9, 28)
	a = m.M
	b = m.StepsLeft
	ck = i8
	goto bK
bL:
	q = ak
	r = 0
	goto a
bM:
	m.StepsLeft = b - 1
	jh = Fn2612(m, bb, 24)
	a = m.M
	b = m.StepsLeft
	co = jh
	goto bN
bO:
	if e != 0 {
		k2 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+4)))
		k3 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
		jm = 1070
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(jm)
		jn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		jo = jn & 248
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(jo)
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = k2 | k3<<32
		goto bQ
	}
	cp = 0
	goto N
bP:
	cp = 0
	goto N
bR:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(am)+756)) = eY - cq
	jt = *(*int32)(unsafe.Add(a, uint32(am)+752))
	eZ = (jt + cq) & 3
	*(*int32)(unsafe.Add(a, uint32(am)+752)) = eZ
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(am+eZ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(ju)
	e0 = cq
	goto bS
bT:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	jw = *(*int32)(unsafe.Add(a, uint32(bd)+700))
	jx = *(*int32)(unsafe.Add(a, uint32(bd)+704))
	*(*int32)(unsafe.Add(a, uint32(jw+jx<<2))) = e1
	jy = *(*int32)(unsafe.Add(a, uint32(bd)+704))
	*(*int32)(unsafe.Add(a, uint32(bd)+704)) = jy + 1
	goto bU
bV:
	be = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jz = *(*int32)(unsafe.Add(a, uint32(be)+140))
	jA = *(*int32)(unsafe.Add(a, uint32(be)+144))
	*(*int32)(unsafe.Add(a, uint32(jz+jA<<2))) = e2
	jB = *(*int32)(unsafe.Add(a, uint32(be)+144))
	*(*int32)(unsafe.Add(a, uint32(be)+144)) = jB + 1
	goto bW
bX:
	A = 0
	goto c
ap:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e4 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	jI = Fn3351(m, w, c+60, 2)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		goto cG
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	e8 = jJ
cH:
	if e8&255 == 13 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 200, 0, 1)
	a = m.M
	b = m.StepsLeft
cG:
	A = 0
	goto c
cI:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jL = *(*int32)(unsafe.Add(a, uint32(at+jK<<5)))
	jM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(jM)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cr + 16
	jN = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jN
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = c + 60
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(jP)+80))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+36))
	fb = fa + 1
	*(*int32)(unsafe.Add(a, uint32(e9)+36)) = fb
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cs + 20
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jO
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fb == L {
		goto cJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if ct == 0 {
		goto cK
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	bh = *(*int32)(unsafe.Add(a, uint32(j3+ct<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = ct - 1
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+392)))
	if j4 == 0 {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if fd == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
S:
	base.MemoryFill(m, bh, int32(0), int32(393))
	bi = bh
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bi
	if bi == 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	bj = Fn2833(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto cM
	}
cN:
	bp = 0
	bq = L
l:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if fB != 0 {
		goto cO
	}
cP:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fC != 0 {
		goto cQ
	}
cR:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kJ
	if bq != 0 {
		as = bp
		goto aq
	}
	A = 0
	goto c
cF:
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e4 - e5
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e6 = (jH + e5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = e6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(e7)
	e8 = e7
	goto cH
cM:
	fe = c + 60
	j5 = 2
	cv = 0
	j6 = m.G0
	an = j6 - 16
	m.G0 = an
	m.StepsLeft = b - 1
	j7 = Fn2617(m, l0, fe)
	a = m.M
	b = m.StepsLeft
	if j7 == cv {
		ao = cv
		goto m
	}
	m.StepsLeft = b - 1
	Fn2678(m, an+8, l0, fe)
	a = m.M
	b = m.StepsLeft
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+12)))
	if j8 == 0 {
		ao = cv
		goto m
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ka = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	if uint32(ka) <= 27 {
		goto cS
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if bl == 0 {
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	cx = (0-cw)&7 + cw
	cy = cx + 28
	kc = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if base.B2i32(uint32(kc) < uint32(cy))|base.B2i32(uint32(cy) < uint32(cw)) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cy
	if cx != 0 {
		u = cx
		goto V
	}
U:
	m.StepsLeft = b - 1
	kd = Fn2611(m, bk, 28)
	a = m.M
	b = m.StepsLeft
	cz = kd
cT:
	if cz != 0 {
		u = cz
		goto V
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kf = 1
	*(*uint8)(unsafe.Add(a, uint32(ke)+73)) = uint8(kf)
	ao = 0
m:
	m.G0 = an + 16
	if ao == 0 {
		bp = bj
		bq = L
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jL
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	k7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k7
	kj = m.G0
	ap = kj - 16
	m.G0 = ap
	fH = *(*int64)(unsafe.Add(a, uint32(c+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ff != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	kl = Fn3351(m, l0+948, ap+15, 2)
	a = m.M
	b = m.StepsLeft
	if kl == 0 {
		goto cV
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+15)))
	fj = km
cW:
	if fj == 14 {
		fA = 1
		goto cX
	}
	z = base.I32_wrap_i64(fH)
	fk = base.I32_wrap_i64(int64(uint64(fH) >> 32))
	aq = m.G0
	N = aq + -64
	m.G0 = N
	m.StepsLeft = b - 1
	p = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	fl = p + 12
	*(*int32)(unsafe.Add(a, uint32(p))) = fl
	m.StepsLeft = b - 1
	ar = Fn3273(m, z+88, fk)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if uint32(fm) <= uint32(ar) {
		goto cZ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(z)+616))
	fn = kp + ar
	kq = *(*int32)(unsafe.Add(a, uint32(z)+92))
	kr = *(*int32)(unsafe.Add(a, uint32(kq+ar<<2)))
	cA = fk - kr
	if ar != 0 {
		goto c0
	}
	fr = 1073741823
	if uint32(cA-fr) < 3221225472 {
		bm = fr
		goto W
	}
	fs = 1073741823
	ks = *(*int32)(unsafe.Add(a, uint32(z)+28))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+52))
	ft = kt + cA
	if uint32(fs) <= uint32(ft) {
		goto c1
	}
	fu = ft
c2:
	bm = fu
W:
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = bm
	fv = aq + -11
	fw = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, fv, fw, aq+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = fn
	fx = aq + -22
	m.StepsLeft = b - 1
	Fn2728(m, fx, fw, aq+-48)
	a = m.M
	b = m.StepsLeft
	ku = *(*int32)(unsafe.Add(a, uint32(z)+36))
	kv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	m.StepsLeft = b - 1
	kw = Fn1116(m, p, kv, ku, fn, bm, 192, N)
	a = m.M
	b = m.StepsLeft
	if kw != 0 {
		goto c3
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fy != 0 {
		goto c4
	}
	cC = cB
c5:
	if cC != fl {
		goto c6
	}
c7:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
X:
	m.G0 = N - -64
cV:
	fA = 0
cX:
	m.G0 = ap + 16
	bp = ao
	bq = fA
	goto l
cJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, jQ, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	goto cN
cK:
	jT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = jT + 1
	jU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(jU) < uint32(cu) {
		goto c8
	}
c9:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if uint32(jW) < uint32(cu) {
		goto da
	}
db:
	m.StepsLeft = b - 1
	bg = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		base.MemoryFill(m, bg, int32(0), int32(400))
		jZ = *(*int32)(unsafe.Add(a, uint32(j)))
		j0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(jZ+j0<<2))) = bg
		j1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = j1 + 1
		bi = bg
		goto T
	}
Y:
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(jS)+73)) = uint8(j2)
	bi = 0
	goto T
c8:
	m.StepsLeft = b - 1
	jV = Fn2953(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if jV == 0 {
		goto Y
	}
	goto c9
da:
	jX = *(*int32)(unsafe.Add(a, uint32(j)+144))
	m.StepsLeft = b - 1
	jY = Fn2953(m, j+140, cu-jX)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		goto Y
	}
	goto db
cL:
	bp = 0
	bq = L
	goto l
V:
	kg = 1077
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(kg)
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ki = kh & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(ki)
	k6 = *(*int64)(unsafe.Add(a, uint32(bj)+4))
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(j5)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j9
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = k6
	ao = u
	goto m
cS:
	m.StepsLeft = b - 1
	kb = Fn2612(m, bk, 28)
	a = m.M
	b = m.StepsLeft
	cz = kb
	goto cT
cU:
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ff - fg
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fh = (kk + fg) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fh<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ap)+15)) = uint8(fi)
	fj = fi
	goto cW
cZ:
	m.StepsLeft = b - 1
	Fn10874(m, ar, fm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	kn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ko = 1
	*(*uint8)(unsafe.Add(a, uint32(kn)+73)) = uint8(ko)
	goto X
c0:
	fo = 1073741823
	fp = cA + 1
	if uint32(fo) <= uint32(fp) {
		goto dc
	}
	fq = fp
dd:
	bm = fq
	goto W
dc:
	fq = fo
	goto dd
c1:
	fu = fs
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn2729(m, z, p, 194)
	a = m.M
	b = m.StepsLeft
	goto X
c4:
	bn = cB
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	if bo != 0 {
		goto df
	}
dg:
	fz = bn + 4
	if uint32(fz) < uint32(cB+fy<<2) {
		bn = fz
		goto de
	}
	kz = *(*int32)(unsafe.Add(a, uint32(p)))
	cC = kz
	goto c5
df:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+28)))
	if kx&1 != 0 {
		goto dh
	}
di:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto dg
dh:
	ky = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.StepsLeft = b - 1
	Fn1062(m, ky)
	a = m.M
	b = m.StepsLeft
	goto di
c6:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto c7
cO:
	br = *(*int32)(unsafe.Add(a, uint32(c)+76))
	kA = *(*int32)(unsafe.Add(a, uint32(br)+700))
	kB = *(*int32)(unsafe.Add(a, uint32(br)+704))
	*(*int32)(unsafe.Add(a, uint32(kA+kB<<2))) = fB
	kC = *(*int32)(unsafe.Add(a, uint32(br)+704))
	*(*int32)(unsafe.Add(a, uint32(br)+704)) = kC + 1
	goto cP
cQ:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+68))
	kD = *(*int32)(unsafe.Add(a, uint32(bs)+140))
	kE = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(kD+kE<<2))) = fC
	kF = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(bs)+144)) = kF + 1
	goto cR
ar:
	fE = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 184, fE, 1)
	a = m.M
	b = m.StepsLeft
	A = fE
	goto c
s:
	if as != 0 {
		goto dj
	}
	fF = bf
dk:
	k8 = int64(*(*uint32)(unsafe.Add(a, uint32(fF)+8)))
	kS = 1069
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(kS)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	kU = kT & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(kU)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = k8<<32 | kV
	A = v
	goto c
as:
	m.StepsLeft = b - 1
	kN = Fn2612(m, bt, 28)
	a = m.M
	b = m.StepsLeft
	cG = kN
	goto at
dj:
	fF = as
	goto dk
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dn, c, o, bD, bE, do, bF, bG, bH, dp, dq, aD, I, aE, bI int32
	var bJ, dr, ds, U, bK, aF, aG, bL, dt, du, dv, bM, dw, aH, dx, dy int32
	var dz, dA, bN, v, aI, h, y, i, J, dB, K, dC, L, dD, V, dE int32
	var W, bO, X, aJ, bP, bQ, Y, aK, dF, aL, Z, aM, aN, bR, bS, z int32
	var A, j, N, dG, O, dH, P, dI, aa, dJ, ab, bT, ac, aO, bU, bV int32
	var ad, aP, dK, aQ, ae, aR, aS, bW, dL, bX, Q, af, l, aT, bY, bZ int32
	var ag, b0, dM, b1, k, b2, b3, b4, dN, b5, b6, b7, dO, b8, dP, dQ int32
	var b9, dR, ca, cb, cc, cd, aU, dS, dT, ce, cf, dU, cg, dV, aV, ch int32
	var aW, ah, p, aX, ci, cj, ai, ck, cl, cm, cn, co, dW, cp, dX, dY int32
	var cq, dZ, cr, aY, aZ, d0, aj, d1, cs, ct, cu, cv, a0, d2, cw, d3 int32
	var a1, d4, cx, cy, B, R, S, D, E, F, d5, q, f, cz, d6, cA int32
	var d7, a2, d8, e, cB, a3, d9, a4, ak, cC, cD, cE, cF, ea, eb, cG int32
	var ec, ed, ee, ef, cH, eg, eh, ei, a5, ej, a6, ek, al, el, em, am int32
	var a7, a8, a9, en, eo, ba, ep, eq, cI, er, an, es, et, ao, bb, bc int32
	var bd, eu, ev, be, ew, ex, w, ey, ez, eA, eB, cJ, eC, eD, eE, eF int32
	var ap, eG, eH, aq, bf, bg, bh, eI, eJ, bi, r, eK, cK, eL, eM, eN int32
	var cL, eO, ar, eP, eQ, as, bj, bk, bl, eR, eS, bm, s, eT, cM, eU int32
	var eV, cN, eW, eX, eY, eZ, cO, e0, e1, e2, at, cP, cQ, cR, e3, cS int32
	var cT, e4, e5, cU, e6, au, e7, e8, av, bn, bo, bp, e9, fa, bq, fb int32
	var fc, x, fd, fe, ff, fg, cV, cW, fh, cX, fi, cY, aw, cZ, fj, ax int32
	var fk, fl, ay, br, bs, bt, fm, fn, bu, fo, fp, n, fq, az, fr, fs int32
	var ft, c0, fu, fv, fw, c1, fx, fy, fz, fA, fB, c2, bv, fC, c3, fD int32
	var c4, c5, fE, c6, fF, c7, bw, fG, aA, fH, fI, aB, bx, by, bz, fJ int32
	var fK, bA, fL, fM, t, fN, c8, fO, fP, fQ, fR, u, fS, fT, fU, g int32
	var c9, da, fV, db, dc, dd, fW, fX, G, de, H, df, bB, dg, dh, fY int32
	var bC, fZ, di, dj, f0, dk, f1, dl, f2, dm, f3, d int32
	var C, f4 float64
	var aC, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	_, _ = dF, dK
	T = 0
	dn = m.G0
	c = dn - 48
	m.G0 = c
	o = l0 + 948
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bD != 0 {
		goto G
	}
	bH = 0
	m.StepsLeft = b - 1
	dp = Fn3351(m, o, c+31, 2)
	a = m.M
	b = m.StepsLeft
	if dp == bH {
		d = bH
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aD = dq
H:
	if aD&255 == 57 {
		goto I
	}
	b1 = aD
J:
	k = 0
	b2 = b1 & 255
	switch b2 - 62 {
	case 0, 4:
		goto K
	case 1, 2, 3:
		B = k
		R = k
		S = k
		D = k
		E = T
		goto c
	default:
	}
	if b2 == 101 {
		cu = k
		goto j
	}
	B = k
	R = k
	S = k
	D = k
	E = T
c:
	F = l0 + 624
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F+d5<<5))))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	switch q - 11 {
	case 0:
		goto L
	default:
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	}
	c2 = 28
	bv = 255
	if base.B2i32(uint32((q-c2)&bv) < uint32(c2))|base.B2i32(uint32((q-73)&bv) < 6)|(base.B2i32(q == 17)|base.B2i32(uint32((q-56)&bv) < 16)) != 0 {
		goto f
	}
	switch q - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((q-25)&255) < 3 {
		goto f
	}
	if uint32(q) <= 125 {
		goto Q
	}
	c3 = 8573029
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511369
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	d = f
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
G:
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bD - bE
	do = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bF = (do + bE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bG)
	aD = bG
	goto H
j:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cv != 0 {
		goto S
	}
	a1 = 0
	m.StepsLeft = b - 1
	d4 = Fn3351(m, o, c+31, a1)
	a = m.M
	b = m.StepsLeft
	if d4 == a1 {
		goto T
	}
	cx = a1
	cy = 1
U:
	B = 1
	R = cx
	S = 0
	D = cu
	E = cy
	goto c
V:
	ct = 0
	B = 1
	R = ct
	S = ct
	D = ca
	E = T
	goto c
W:
	cs = 0
	m.StepsLeft = b - 1
	Fn11114(m, o, 134, cs, 1)
	a = m.M
	b = m.StepsLeft
	d = cs
	goto a
X:
	d0 = m.G0
	aj = d0 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aj))) = U
	m.StepsLeft = b - 1
	d1 = Fn10873(m, 8584077, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = d1
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cb != 0 {
		goto Y
	}
	aU = 0
	m.StepsLeft = b - 1
	dS = Fn3351(m, o, c+30, aU)
	a = m.M
	b = m.StepsLeft
	if dS == aU {
		d = aU
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ce = 1
	cf = dT + ce
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cf
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cg = (dU - ce) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cg
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aV = dV
	ch = cg
	aW = cf
Z:
	ah = 255
	p = aV & ah
	aX = 1
	ci = 28
	if base.B2i32(uint32((p-ci)&ah) < uint32(ci))|base.B2i32(uint32((p-73)&ah) < 6)|(base.B2i32(p == 17)|base.B2i32(uint32((p-56)&ah) < 16)) != 0 {
		ai = aX
		goto d
	}
	cj = p - 72
	if 35 <= uint32(cj&255) {
		goto aa
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(cj))%64)))&1|base.B2i32(uint32((p-25)&255) < 3) != 0 {
		ai = aX
		goto d
	}
ab:
	if 22 <= uint32(p) {
		ai = 0
		goto d
	}
	ck = int32(base.Ui32(int32(3934208))>>(uint(p)%32)) & 1
ac:
	if ck != 0 {
		goto ad
	}
	aY = k
	aZ = k
ae:
	B = aY | aZ
	R = aY
	S = aZ
	D = 0
	E = T
	goto c
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b3 != 0 {
		goto ag
	}
	b6 = c + 32
	b7 = 0
	m.StepsLeft = b - 1
	dO = Fn3351(m, o, b6, b7)
	a = m.M
	b = m.StepsLeft
	if dO == b7 {
		goto k
	}
	b8 = b6
ah:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if dP == Q&255 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dQ + b9
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dR - b9) & 3
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(Q)
	ca = 1
	if Q&255 != 101 {
		goto V
	}
	cu = ca
	goto j
I:
	I = l0 + 624
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bI = I + aE<<5
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bJ != 0 {
		goto ai
	}
	aH = 0
	m.StepsLeft = b - 1
	dx = Fn3351(m, o, c+32, aH)
	a = m.M
	b = m.StepsLeft
	if dx == aH {
		d = aH
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dz = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bN = dy + 1
	v = dz
	aI = dA
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aI - 1) & 3
	h = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(h)+532))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(y) < uint32(i) {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10874(m, y, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	af = 255
	l = Q & af
	aT = 1
	bY = 28
	if base.B2i32(uint32((l-bY)&af) < uint32(bY))|base.B2i32(uint32((l-73)&af) < 6)|(base.B2i32(l == 17)|base.B2i32(uint32((l-56)&af) < 16)) != 0 {
		ag = aT
		goto e
	}
	bZ = l - 72
	if 35 <= uint32(bZ&255) {
		goto al
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(bZ))%64)))&1|base.B2i32(uint32((l-25)&255) < 3) != 0 {
		ag = aT
		goto e
	}
am:
	if 22 <= uint32(l) {
		ag = 0
		goto e
	}
	b0 = int32(base.Ui32(int32(3934208))>>(uint(l)%32)) & 1
an:
	if b0|base.B2i32(l == 101) != 0 {
		goto af
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	b1 = dM
	goto J
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	U = dr - ds
	bK = U + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(aF) <= uint32(bK) {
		goto W
	}
	if uint32(aF) <= uint32(U) {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(bL+U<<2)))
	if uint32(aG) < uint32(dt) {
		goto ao
	}
	du = *(*int32)(unsafe.Add(a, uint32(bL+bK<<2)))
	if !(uint32(du) <= uint32(aG)) {
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(I+(aE+1)&3<<5))))
		Q = dv
		goto l
	}
ao:
	bM = (aE + 1) & 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(I+bM<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dw)
	bN = bJ
	v = aG
	aI = bM
	goto aj
m:
	bS = I + aI<<5
	z = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+532))
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(A) < uint32(j) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn10874(m, A, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn10874(m, Y, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn10874(m, V, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn10874(m, L, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn10874(m, K, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(J+y<<2)))
	if uint32(dB) <= uint32(v) {
		goto au
	}
	W = 0
av:
	bO = i - 2
	if uint32(bO) <= uint32(W) {
		goto aw
	}
	X = W
	aJ = bO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = int32(uint32(aJ-X)>>(uint(bP)%32)) + X
	Y = bQ + bP
	if uint32(i) <= uint32(Y) {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J+Y<<2)))
	dF = base.B2i32(uint32(v) < uint32(aK))
	if uint32(v) < uint32(aK) {
		goto ay
	}
	aL = aJ
az:
	if uint32(v) < uint32(aK) {
		goto aA
	}
	Z = Y
aB:
	if uint32(Z) < uint32(aL) {
		X = Z
		aJ = aL
		goto ax
	}
	aM = Z
aC:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aM
	aN = aM
n:
	bR = aN
	goto m
au:
	K = y + 1
	if uint32(i) <= uint32(K) {
		goto at
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+K<<2)))
	if uint32(v) < uint32(dC) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = K
	L = y + 2
	if uint32(i) <= uint32(L) {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J+L<<2)))
	if uint32(v) < uint32(dD) {
		aN = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = L
	V = y + 3
	if uint32(i) <= uint32(V) {
		goto ar
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J+V<<2)))
	if uint32(v) < uint32(dE) {
		aN = L
		goto n
	}
	W = V
	goto av
aD:
	bR = y
	goto m
aw:
	aM = W
	goto aC
ay:
	aL = bQ
	goto az
aA:
	Z = X
	goto aB
o:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bR != bW {
		goto aE
	}
	bX = dL
aF:
	Q = bX
	goto l
aG:
	m.StepsLeft = b - 1
	Fn10874(m, ad, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn10874(m, aa, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn10874(m, P, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn10874(m, O, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(N+A<<2)))
	if uint32(dG) <= uint32(z) {
		goto aK
	}
	ab = 0
aL:
	bT = j - 2
	if uint32(bT) <= uint32(ab) {
		goto aM
	}
	ac = ab
	aO = bT
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 1
	bV = int32(uint32(aO-ac)>>(uint(bU)%32)) + ac
	ad = bV + bU
	if uint32(j) <= uint32(ad) {
		goto aG
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N+ad<<2)))
	dK = base.B2i32(uint32(z) < uint32(aP))
	if uint32(z) < uint32(aP) {
		goto aO
	}
	aQ = aO
aP:
	if uint32(z) < uint32(aP) {
		goto aQ
	}
	ae = ad
aR:
	if uint32(ae) < uint32(aQ) {
		ac = ae
		aO = aQ
		goto aN
	}
	aR = ae
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aR
	aS = aR
p:
	bW = aS
	goto o
aK:
	O = A + 1
	if uint32(j) <= uint32(O) {
		goto aJ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if uint32(z) < uint32(dH) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = O
	P = A + 2
	if uint32(j) <= uint32(P) {
		goto aI
	}
	dI = *(*int32)(unsafe.Add(a, uint32(N+P<<2)))
	if uint32(z) < uint32(dI) {
		aS = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = P
	aa = A + 3
	if uint32(j) <= uint32(aa) {
		goto aH
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+aa<<2)))
	if uint32(z) < uint32(dJ) {
		aS = P
		goto p
	}
	ab = aa
	goto aL
aT:
	bW = A
	goto o
aM:
	aR = ab
	goto aS
aO:
	aQ = bV
	goto aP
aQ:
	ae = ac
	goto aR
aE:
	bX = 1
	goto aF
e:
	b0 = ag
	goto an
al:
	if uint32((l-25)&255) < 3 {
		ag = aT
		goto e
	}
	goto am
ag:
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b3 - b4
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b5 = (dN + b4) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b5
	b8 = I + b5<<5
	goto ah
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(cc+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(cd)
	aV = cd
	ch = cc
	aW = cb
	goto Z
d:
	ck = ai
	goto ac
aa:
	if uint32((p-25)&255) < 3 {
		ai = aX
		goto d
	}
	goto ab
ad:
	if aW != 0 {
		goto aU
	}
	cn = c + 32
	co = 0
	m.StepsLeft = b - 1
	dW = Fn3351(m, o, cn, co)
	a = m.M
	b = m.StepsLeft
	if dW == co {
		goto q
	}
	cp = cn
aV:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if dX == aV&255 {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dY + cq
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dZ - cq) & 3
q:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aY = base.B2i32(cr == 62)
	aZ = base.B2i32(cr == 66)
	goto ae
aU:
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aW - cl
	cm = (ch + cl) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cm
	cp = l0 + cm<<5 + 624
	goto aV
S:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cv - a0
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cw = (d2 + a0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cw
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cw<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(d3)
	cx = 0
	cy = a0
	goto U
T:
	d = 0
	goto a
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c9 != 0 {
		goto aW
	}
	dd = 0
	m.StepsLeft = b - 1
	fW = Fn3351(m, o, c+32, dd)
	a = m.M
	b = m.StepsLeft
	if fW == dd {
		d = f
		goto a
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	G = fX
aX:
	if G&255 == 5 {
		goto aY
	}
	if l2 != 2 {
		goto aZ
	}
	if G&255 == 15 {
		goto g
	}
	if B&1 != 0 {
		goto a0
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f0 + dk
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (f1 - dk) & 3
	*(*int32)(unsafe.Add(a, uint32(l5))) = 11
	d = g
	goto a
r:
	fS = 1034
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(fS)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	fU = fT & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(fU)
	ge = *(*int64)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ek
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = ge
	g = u
	goto b
s:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+73)) = uint8(fR)
	d = f
	goto a
M:
	if l2 != 2 {
		goto a1
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cV = F + fg<<5
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if uint32((cW-17)&255) <= 1 {
		goto a2
	}
	cX = (cW - 25) & 255
	if uint32(cX) <= 81 {
		goto a3
	}
	cY = 0
a4:
	aw = cY
a5:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aw
	cZ = l0 + 628
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ga = *(*int64)(unsafe.Add(a, uint32(cZ+fj<<5)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(fk) <= 23 {
		goto a6
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bs = (0-br)&7 + br
	bt = bs + 24
	fm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if base.B2i32(uint32(fm) < uint32(bt))|base.B2i32(uint32(bt) < uint32(br)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bt
	if bs != 0 {
		n = bs
		goto u
	}
t:
	m.StepsLeft = b - 1
	fn = Fn2611(m, ax, 24)
	a = m.M
	b = m.StepsLeft
	bu = fn
a7:
	if bu != 0 {
		n = bu
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(fo)+73)) = uint8(fp)
	d = f
	goto a
L:
	cN = l0 + 628
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(cN+eW<<5))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if eX != 0 {
		goto a8
	}
	if l2 != 0 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = e2 | 2
h:
	at = 0
	m.StepsLeft = b - 1
	cP = Fn2839(m, l0, at, l1, 1, at, at)
	a = m.M
	b = m.StepsLeft
	if cP == at {
		d = f
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cQ != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	e4 = Fn3351(m, o, c+32, 2)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		d = f
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cU = e5
ba:
	if cU&255 != 12 {
		goto bb
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f9 = *(*int64)(unsafe.Add(a, uint32(cN+e6<<5)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e7 = *(*int32)(unsafe.Add(a, uint32(au)+32))
	if uint32(e7) <= 19 {
		goto bc
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if av == 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bo = (0-bn)&7 + bn
	bp = bo + 20
	e9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if base.B2i32(uint32(e9) < uint32(bp))|base.B2i32(uint32(bp) < uint32(bn)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bp
	if bo != 0 {
		x = bo
		goto w
	}
v:
	m.StepsLeft = b - 1
	fa = Fn2611(m, au, 20)
	a = m.M
	b = m.StepsLeft
	bq = fa
bd:
	if bq != 0 {
		x = bq
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(fb)+73)) = uint8(fc)
	d = f
	goto a
O:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cJ = *(*int32)(unsafe.Add(a, uint32(F+eB<<5)+16))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cJ
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eD = Fn3181(m, eC+240, cJ, c+32)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto be
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cL = l0 + eN<<5
	f7 = *(*int64)(unsafe.Add(a, uint32(cL+628)))
	eO = *(*int32)(unsafe.Add(a, uint32(cL+640)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(eP) <= 23 {
		goto bf
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bk = (0-bj)&7 + bj
	bl = bk + 24
	eR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(eR) < uint32(bl))|base.B2i32(uint32(bl) < uint32(bj)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bl
	if bk != 0 {
		s = bk
		goto bg
	}
x:
	m.StepsLeft = b - 1
	eS = Fn2611(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bm = eS
bh:
	if bm == 0 {
		goto s
	}
	s = bm
bg:
	eT = 1036
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(eT)
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eO
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cM
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = f7
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	eV = eU & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(eV)
	g = s
	goto b
P:
	m.StepsLeft = b - 1
	cI = Fn2762(m, l0)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		d = f
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f5 = *(*int64)(unsafe.Add(a, uint32(l0+er<<5+628)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	es = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if uint32(es) <= 19 {
		goto bi
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bc = (0-bb)&7 + bb
	bd = bc + 20
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if base.B2i32(uint32(eu) < uint32(bd))|base.B2i32(uint32(bd) < uint32(bb)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	if bc != 0 {
		w = bc
		goto z
	}
y:
	m.StepsLeft = b - 1
	ev = Fn2611(m, an, 20)
	a = m.M
	b = m.StepsLeft
	be = ev
bj:
	if be != 0 {
		w = be
		goto z
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(ew)+73)) = uint8(ex)
	d = f
	goto a
N:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = d6 + 240
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = *(*float64)(unsafe.Add(a, uint32(F+d7<<5)+16))
	a2 = 0
	d8 = m.G0
	e = d8 - 48
	m.G0 = e
	if base.B2i32(base.F64_ge(C, float64(-2.147483648e+09)) == a2)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(C)&9223372036854775807))|(base.B2i32(base.F64_le(C, float64(2.147483647e+09)) == a2)|base.F64_ne(C, base.F64_trunc(C))) == a2 {
		goto bk
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	ed = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ed&1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ee = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[3])) = 6
	*(*int64)(unsafe.Add(a, _consts[4])) = 94489280506
	ef = 101
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(ef)
	*(*int32)(unsafe.Add(a, _consts[6])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[7])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[8])) = 9
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
A:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e
	m.StepsLeft = b - 1
	Fn10886(m, C, e+36)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+eg))) = uint8(eh)
	m.StepsLeft = b - 1
	ei = Fn3173(m, cA, cz, e, cH)
	a = m.M
	b = m.StepsLeft
	a5 = ei
bl:
	m.G0 = e + 48
	if a5 == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = a5
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a6 = F + ej<<5
	ek = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	f4 = *(*float64)(unsafe.Add(a, uint32(a6)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	el = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if uint32(el) <= 31 {
		goto bm
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	a8 = (0-a7)&7 + a7
	a9 = a8 + 32
	en = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.B2i32(uint32(en) < uint32(a9))|base.B2i32(uint32(a9) < uint32(a7)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a9
	if a8 != 0 {
		u = a8
		goto r
	}
B:
	m.StepsLeft = b - 1
	eo = Fn2611(m, al, 32)
	a = m.M
	b = m.StepsLeft
	ba = eo
bn:
	if ba != 0 {
		u = ba
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep)+73)) = uint8(eq)
	d = f
	goto a
bk:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	a3 = base.I32_trunc_sat_f64_s(C)
	if a3 < cB {
		goto bo
	}
	a4 = e
	ak = a3
bp:
	cC = e + 12
	cD = cC - a4
	if cD <= 9 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	eb = Fn622(m, a4, ak)
	a = m.M
	b = m.StepsLeft
	cG = eb
bs:
	m.StepsLeft = b - 1
	ec = Fn3173(m, cA, cz, e, cG-e)
	a = m.M
	b = m.StepsLeft
	a5 = ec
	goto bl
bo:
	d9 = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d9)
	a4 = e | 1
	ak = 0 - a3
	goto bp
bq:
	cE = 1
	cF = int32(uint32((32-base.I32_clz(ak|cE))*1233) >> 12)
	ea = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[10])))
	if cD < cF-base.B2i32(uint32(ak) < uint32(ea))+cE {
		cG = cC
		goto bs
	}
	goto br
bm:
	m.StepsLeft = b - 1
	em = Fn2612(m, al, 32)
	a = m.M
	b = m.StepsLeft
	ba = em
	goto bn
z:
	ey = 1033
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = f5
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	eA = ez&248 | 4
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(eA)
	g = w
	goto b
bi:
	m.StepsLeft = b - 1
	et = Fn2612(m, an, 20)
	a = m.M
	b = m.StepsLeft
	be = et
	goto bj
be:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f6 = *(*int64)(unsafe.Add(a, uint32(l0+eE<<5+628)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(eG) <= 31 {
		goto bt
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bg = (0-bf)&7 + bf
	bh = bg + 32
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(eI) < uint32(bh))|base.B2i32(uint32(bh) < uint32(bf)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bh
	if bg != 0 {
		r = bg
		goto bu
	}
C:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, ap, 32)
	a = m.M
	b = m.StepsLeft
	bi = eJ
bv:
	if bi == 0 {
		goto s
	}
	r = bi
bu:
	eK = 1034
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(eK)
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cK
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cK
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = f6
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(eF)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	eM = eL & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(eM)
	g = r
	goto b
bt:
	m.StepsLeft = b - 1
	eH = Fn2612(m, ap, 32)
	a = m.M
	b = m.StepsLeft
	bi = eH
	goto bv
bf:
	m.StepsLeft = b - 1
	eQ = Fn2612(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	bm = eQ
	goto bh
a8:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if eY != 1 {
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+88)))
	e1 = e0 | 8
	*(*uint16)(unsafe.Add(a, uint32(cO)+88)) = uint16(e1)
	goto h
a9:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cQ - cR
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cS = (e3 + cR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cS
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cS<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cT)
	cU = cT
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 190, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
w:
	fd = 1033
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ff = fe & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ff)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = f9&-4294967296 | f8
	g = x
	goto b
bc:
	m.StepsLeft = b - 1
	e8 = Fn2612(m, au, 20)
	a = m.M
	b = m.StepsLeft
	bq = e8
	goto bd
a1:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 317, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
a2:
	fh = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	aw = fh
	goto a5
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(cX<<2)+uint32(_consts[11])))
	cY = fi
	goto a4
u:
	fq = 1032
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(fq)
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = ga
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	fs = fr & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(fs)
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gb = *(*int64)(unsafe.Add(a, uint32(cZ+ft<<5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gb
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c0)
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if fu == c0 {
		g = n
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(c1)+160))
	fy = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fA
	gc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gc
	m.StepsLeft = b - 1
	fB = Fn3150(m, fw, fv, aw, 1, fx, fz, c+16)
	a = m.M
	b = m.StepsLeft
	if fB != 0 {
		g = n
		goto b
	}
	d = f
	goto a
a6:
	m.StepsLeft = b - 1
	fl = Fn2612(m, ax, 24)
	a = m.M
	b = m.StepsLeft
	bu = fl
	goto a7
f:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c4 = F + fD<<5
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32((c5-17)&255) <= 1 {
		goto bw
	}
	c6 = (c5 - 25) & 255
	if uint32(c6) <= 81 {
		goto bx
	}
	c7 = 0
by:
	bw = c7
bz:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bw
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gd = *(*int64)(unsafe.Add(a, uint32(l0+fG<<5+628)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fH = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if uint32(fH) <= 23 {
		goto bA
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	by = (0-bx)&7 + bx
	bz = by + 24
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if base.B2i32(uint32(fJ) < uint32(bz))|base.B2i32(uint32(bz) < uint32(bx)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bz
	if by != 0 {
		t = by
		goto E
	}
D:
	m.StepsLeft = b - 1
	fK = Fn2611(m, aA, 24)
	a = m.M
	b = m.StepsLeft
	bA = fK
bB:
	if bA != 0 {
		t = bA
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fL)+73)) = uint8(fM)
	d = f
	goto a
Q:
	fC = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[12])))
	c3 = fC
	goto R
bw:
	fE = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	bw = fE
	goto bz
bx:
	fF = *(*int32)(unsafe.Add(a, uint32(c6<<2)+uint32(_consts[11])))
	c7 = fF
	goto by
E:
	fN = 1031
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fN)
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c8
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = gd
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	fP = fO & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(fP)
	g = t
	goto b
bA:
	m.StepsLeft = b - 1
	fI = Fn2612(m, aA, 24)
	a = m.M
	b = m.StepsLeft
	bA = fI
	goto bB
aW:
	da = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c9 - da
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	db = (fV + da) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+db<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dc)
	G = dc
	goto aX
aY:
	if B&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 0
		d = g
		goto a
	}
	de = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, de, 1)
	a = m.M
	b = m.StepsLeft
	d = de
	goto a
g:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f2 + dm
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (f3 - dm) & 3
	if D&E != 0 {
		goto bC
	}
	if E != 0 {
		goto bD
	}
	if D != 0 {
		goto bE
	}
	if R != 0 {
		goto bF
	}
	if S != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	d = g
	goto a
i:
	dl = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, dl, 1)
	a = m.M
	b = m.StepsLeft
	d = dl
	goto a
aZ:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	df = 28
	bB = 255
	if base.B2i32(uint32((H-df)&bB) < uint32(df))|base.B2i32(uint32((H-73)&bB) < 6)|(base.B2i32(H == 17)|base.B2i32(uint32((H-56)&bB) < 16)) != 0 {
		goto F
	}
	switch H - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto F
	default:
	}
	if 2 < uint32((H-25)&255) {
		goto bH
	}
F:
	dg = G & 255
	switch dg - 3 {
	case 0, 11:
		goto bI
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto i
	case 12:
		goto g
	default:
	}
	if dg != 110 {
		goto i
	}
bI:
	if B&1 != 0 {
		goto bJ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fY + bC
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fZ - bC) & 3
	if G&255 == 110 {
		goto bK
	}
	di = bC
bL:
	*(*int32)(unsafe.Add(a, uint32(l5))) = di
	d = g
	goto a
bH:
	if G&255 != 15 {
		goto i
	}
	goto g
bJ:
	dh = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, dh, 1)
	a = m.M
	b = m.StepsLeft
	d = dh
	goto a
bK:
	di = 2
	goto bL
a0:
	dj = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, dj, 1)
	a = m.M
	b = m.StepsLeft
	d = dj
	goto a
bC:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	d = g
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 6
	d = g
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	d = g
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 3
	d = g
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 4
	d = g
	goto a
}
func Fn3562(m *base.Module, l0 int32, l1 int32) int32 {
	var am uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f5, e, d, bO, bP, f6, an, bQ, bR, bS, f7, r, bT, f8, ao int32
	var bU, f9, ga, ap, bV, bW, bX, P, aq, bY, gb, bZ, b0, gc, gd, Q int32
	var R, ge, b1, gf, gg, gh, b2, b3, b4, b5, ar, S, b6, b7, gi, b8 int32
	var b9, gj, gk, gl, gm, gn, T, gp, ca, gq, gr, gs, cb, cc, gt, l int32
	var cd, as, ce, gu, gv, U, at, gw, gx, gy, gz, gA, gB, gC, gD, cf int32
	var s, gE, au, gF, gG, gH, gI, cg, gJ, gK, gL, av, t, gM, gN, V int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, aw, ch, ci, cj, ax, ck, cl, cm int32
	var A, gW, gX, gY, cn, gZ, g0, g1, co, cp, cq, g2, W, X, cr, cs int32
	var ct, cu, cv, cw, cx, g, ay, az, aA, Y, aB, aC, B, cy, aD, C int32
	var aE, cz, aF, aG, Z, aH, g3, cA, cB, g4, g5, g6, g7, g8, aa, g9 int32
	var cC, ha, hb, c, cD, hc, hd, cE, cF, cG, cH, he, cI, cJ, cK, hf int32
	var cL, aI, cM, hg, hh, hi, hj, hk, aJ, hl, hm, hn, ho, cN, aK, n int32
	var cO, cP, hp, cQ, hq, cR, cS, ab, ac, cT, cU, hr, aL, hs, cV, aM int32
	var ht, aN, hu, hv, hw, hx, ad, hy, hz, hA, k, cW, hB, hC, hD, cX int32
	var hE, cY, cZ, c0, aO, hF, hG, hH, hI, c1, c2, aP, hJ, c3, hK, hL int32
	var hM, hN, w, c4, hO, hP, c5, c6, c7, aQ, hQ, hR, hS, hT, c8, c9 int32
	var aR, hU, da, hV, hW, hX, hY, aS, db, hZ, h0, dc, h1, dd, h2, x int32
	var de, h3, h4, df, dg, dh, aT, h5, h6, h7, h8, di, dj, aU, h9, dk int32
	var ia, ib, ic, id, aV, dl, ie, ig, dm, ih, dn, ii, ij, do, dp, dq int32
	var aW, ik, il, im, in, dr, ds, aX, io, dt, ip, iq, ir, du, is, it int32
	var dv, dw, dx, aY, iu, iv, iw, ix, dy, dz, aZ, iy, dA, iz, iA, iB int32
	var iC, a0, dB, iD, iE, dC, iF, dD, iG, iH, dE, dF, dG, a1, iI, iJ int32
	var iK, iL, iM, D, dH, dI, dJ, a2, iN, iO, iP, iQ, dK, dL, a3, iR int32
	var dM, iS, iT, iU, iV, dN, dO, iW, E, iX, dP, dQ, dR, a4, iY, iZ int32
	var i0, i1, dS, dT, a5, i2, dU, i3, i4, i5, dV, dW, a6, i6, dX, i7 int32
	var i8, i9, ja, F, dY, dZ, d0, a7, jb, jc, jd, je, d1, d2, a8, jf int32
	var d3, jg, jh, ji, jj, d4, d5, jk, G, jl, d6, d7, d8, a9, jm, jn int32
	var jo, jp, d9, ea, ba, jq, eb, jr, js, jt, ec, ju, ed, bb, jv, jw int32
	var jx, jy, ee, ef, H, eg, eh, jz, ei, bc, jA, jB, jC, jD, ej, bd int32
	var jE, be, jF, jG, jH, jI, ae, jJ, jK, jL, jM, ek, el, em, bf, jN int32
	var jO, jP, jQ, en, eo, bg, jR, ep, jS, jT, jU, jV, jW, jX, eq, er int32
	var es, bh, jY, jZ, j0, j1, et, eu, bi, j2, ev, j3, j4, j5, j6, ew int32
	var bj, o, ex, ey, j7, ez, j8, eA, eB, af, ag, eC, eD, j9, eE, ka int32
	var eF, bk, kb, kc, kd, ke, eG, eH, I, eI, eJ, kf, eK, bl, kg, kh int32
	var ki, kj, eL, kk, p, eM, eN, eO, bm, kl, km, kn, ko, eP, eQ, bn int32
	var kp, eR, kq, kr, ks, kt, J, eS, eT, eU, bo, ku, kv, kw, kx, eV int32
	var eW, bp, ky, eX, kz, kA, kB, kC, eY, eZ, kD, K, kE, e0, e1, e2 int32
	var bq, kF, kG, kH, kI, e3, e4, br, kJ, e5, kK, kL, kM, kN, bs, e6 int32
	var e7, kO, kP, kQ, kR, kS, kT, e8, bt, q, e9, fa, kU, fb, kV, fc int32
	var fd, ah, ai, fe, ff, kW, bu, aj, fg, fh, L, bv, fi, fj, fk, kX int32
	var bw, kY, bx, fl, kZ, fm, k0, k1, k2, i, N, by, fn, k3, ak, fo int32
	var fp, k4, u, fq, k5, y, k6, k7, fr, k8, k9, fs, ft, la, lb, lc int32
	var bz, ld, fu, fv, fw, le, lf, fx, fy, lg, lh, li, bA, fz, fA, j int32
	var lj, v, fB, lk, z, ll, lm, fC, ln, lo, fD, fE, lp, lq, lr, bB int32
	var ls, fF, fG, fH, lt, lu, fI, fJ, lv, lw, lx, fK, fL, ly, lz, bC int32
	var lA, lB, lC, fM, fN, fO, lD, lE, bD, lF, lG, lH, lI, lJ, bE, lK int32
	var lL, lM, bF, bG, bH, bI, bJ, al, fP, fQ, O, bK, fR, fS, fT, lN int32
	var bL, lO, bM, fU, lP, fV, lQ, lR, f int32
	var lS, fW, fX, fY, fZ, lT, lU, lV, lW, lX, f0, f1, f2, f3, lY, lZ int64
	var l2, l3, bN, f4, l4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gA, gD, gQ, gT, gY, g1, hg, hG, hK, hR, hV, h6, ia, il, ip, iv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iz, iJ, iO, iS, iZ, i3, i7, jc, jg, jn, jr, jw, jB, jO, jS, jZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j3, kc, kh, km, kq, kv, kz, kG, kK, kY, lb, lc, lf, lh, lq, lr
	_, _, _ = lu, lw, lO
	h = 0
	f5 = m.G0
	e = f5 - 16
	m.G0 = e
	d = l0 + 36
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO+bP<<2-4))))
	if f6&7 == h {
		goto U
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l1)))
	fW = lS - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = fW
	if 0 < fW {
		goto z
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if gi&1 != 0 {
		goto z
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if b8 == 1 {
		f = h
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b9 == 0 {
		goto A
	}
	gj = 0
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)))))
	if gk == gj {
		goto A
	}
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gl)
A:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if gm != 0 {
		f = h
		goto b
	}
	if b8 == 0 {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
z:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cb = 1
	cc = gs - cb
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cc
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(gt+cc<<2)))
	switch l&7 - cb {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8594971
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
B:
	ay = cr
	aA = cs
	aB = ct
	B = cu
	aD = cv
	aE = cw
	aF = cx
	g = ay
	az = aA
	Y = aB
	aC = B
	cy = aD
	C = aE
	cz = aF
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto ab
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	eM = int32(uint32(p) >> 3)
	eN = int32(1) << (uint(eM) % 32)
	eO = p&-1048576 | 64
	bm = eO + int32(uint32(p)>>6)&16380 - 256
	kl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	if eN&kl != 0 {
		goto h
	}
	if kk == 2 {
		goto ac
	}
	eP = 1
	eQ = eM&131071 + eP
	bn = eO + int32(uint32(eQ)>>3)&32764 - 256
	kp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)))))
	eR = eP << (uint(eQ) % 32)
	if kp&eR != 0 {
		goto h
	}
	kq = 0
	kr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)))))
	ks = int32(int64(kr) | int64(eR))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn))), uint32(ks))
ad:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	eS = int32(uint32(J) >> 3)
	eT = int32(1) << (uint(eS) % 32)
	eU = J&-1048576 | 64
	bo = eU + int32(uint32(J)>>6)&16380 - 256
	ku = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	if eT&ku != 0 {
		goto q
	}
	if kt == 2 {
		goto ae
	}
	eV = 1
	eW = eS&131071 + eV
	bp = eU + int32(uint32(eW)>>3)&32764 - 256
	ky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	eX = eV << (uint(eW) % 32)
	if ky&eX != 0 {
		goto q
	}
	kz = 0
	kA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	kB = int32(int64(kA) | int64(eX))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bp))), uint32(kB))
af:
	kC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if eY != 0 {
		goto ag
	}
ah:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(eZ) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, eZ)
	a = m.M
	b = m.StepsLeft
q:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if kD&16 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if K == 0 {
		goto h
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	e0 = int32(uint32(K) >> 3)
	e1 = int32(1) << (uint(e0) % 32)
	e2 = K&-1048576 | 64
	bq = e2 + int32(uint32(K)>>6)&16380 - 256
	kF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	if e1&kF != 0 {
		goto h
	}
	if kE == 2 {
		goto ai
	}
	e3 = 1
	e4 = e0&131071 + e3
	br = e2 + int32(uint32(e4)>>3)&32764 - 256
	kJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br)))))
	e5 = e3 << (uint(e4) % 32)
	if kJ&e5 != 0 {
		goto h
	}
	kK = 0
	kL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br)))))
	kM = int32(int64(kL) | int64(e5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(br))), uint32(kM))
aj:
	m.StepsLeft = b - 1
	Fn3548(m, l0, K)
	a = m.M
	b = m.StepsLeft
h:
	kN = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(kN)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if e6 == 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+36))
	if e7 == 0 {
		goto r
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if kO != 0 {
		goto ak
	}
	kP = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+36))
	m.StepsLeft = b - 1
	m.T0[kR].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
r:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+6)))
	if kS&4 != 0 {
		goto al
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e8+6) <= uint32(kT) {
		goto D
	}
	bt = 1
	q = bt << (uint(0-base.I32_clz(e8+5)) % 32)
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == e9 {
		ah = q
		ai = bt
		goto s
	}
	fa = 0
	if 1073741823 < uint32(q) {
		goto am
	}
	kU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	fb = Fn1064(m, kU, q<<2)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) < uint32(fc) {
		goto ao
	}
	fd = q
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fd
	ah = q
	ai = 1
s:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = ah - fe
	if ff != 0 {
		goto aq
	}
ar:
	if ai != 0 {
		goto D
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fg = aj + 5352
	m.StepsLeft = b - 1
	fh = Fn1044(m, fg)
	a = m.M
	b = m.StepsLeft
	if fh == 0 {
		goto as
	}
	k0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k0+40))) = fh
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cr = l & -8
	cs = h
	ct = h
	cu = 1
	cv = h
	cw = h
	cx = h
	goto B
k:
	cr = h
	cs = W
	ct = r
	cu = 0
	cv = X
	cw = int32(uint32(bS) >> (uint(an) % 32))
	cx = bT
	goto B
au:
	cq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(cq-12)))
	W = g2
	X = cq
	goto k
U:
	an = 2
	bQ = bP - an
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bQ
	bR = bO + bQ<<(uint(an)%32)
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	r = f7 & -8
	bT = bS & 3
	switch bT - 1 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
	default:
		W = h
		X = h
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bY = 48
	if aq&bY == bY {
		goto aw
	}
	bZ = 1023
	b0 = int32(uint32(aq)>>11) & bZ
	if b0 != bZ {
		S = b0
		goto E
	}
	gc = *(*int32)(unsafe.Add(a, uint32(P)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(gd+5))))
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if R == 0 {
		ar = Q
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b1 = ge&15 - 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if gf&8 != 0 {
		goto ax
	}
	gh = *(*int32)(unsafe.Add(a, uint32(R+b1<<2)+44))
	b2 = gh
ay:
	b3 = int32(uint32(b2) >> 8)
	if b3 == 16777215 {
		ar = Q
		goto F
	}
	b4 = b3 + 1
	if uint32(Q) < uint32(b4) {
		goto az
	}
	b5 = Q
aA:
	ar = b5
F:
	S = ar
E:
	b6 = S - int32(uint32(aq)>>6)&31
	if uint32(b6) <= uint32(S) {
		goto aB
	}
	b7 = 0
aC:
	W = b7
	X = bX
	goto k
av:
	f8 = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	bU = 48
	if ao&bU == bU {
		goto aD
	}
	ap = int32(uint32(ao)>>11) & 1023
aE:
	bV = int32(uint32(ao)>>6) & 31
	if uint32(ap) < uint32(bV) {
		goto aF
	}
	bW = bV
aG:
	W = bW
	X = r + 16
	goto k
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(f9-12)))
	ap = ga
	goto aE
aF:
	bW = ap
	goto aG
aw:
	gb = *(*int32)(unsafe.Add(a, uint32(bX-12)))
	S = gb
	goto E
ax:
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(R+b1<<1)+36)))
	b2 = gg
	goto ay
az:
	b5 = b4
	goto aA
aB:
	b7 = b6
	goto aC
V:
	gn = m.G0
	T = gn - 16
	m.G0 = T
	gp = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ca = Fn918(m, gp, 1, T+8)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	fX = *(*int64)(unsafe.Add(a, uint32(T)+8))
	fY = 1000000000
	fZ = base.I64_div_u_s(fX, fY)
	*(*int64)(unsafe.Add(a, uint32(e))) = fZ
	lT = fX - fZ*fY
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(lT)
aI:
	m.G0 = T + 16
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if gr != 0 {
		goto at
	}
	lU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	lV = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	lW = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(lU) <= uint64(lV+lW*1000000000) {
		f = h
		goto b
	}
	goto W
aH:
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq+40))) = ca
	goto aI
aa:
	av = 0
	t = l & -8
	if t == av {
		V = av
		goto G
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gM != 0 {
		V = av
		goto G
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gN
	V = l0
G:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	m.StepsLeft = b - 1
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, l0, t+8, 8471142)
	a = m.M
	b = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	m.StepsLeft = b - 1
	gT = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, l0, t+12, 8429445)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	m.StepsLeft = b - 1
	m.T0[gV].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, t+48, 8536707)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw == 0 {
		goto H
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ch == 0 {
		goto H
	}
	ci = aw + 8
	if ci != 0 {
		goto aJ
	}
	cj = 4
aK:
	ax = cj
	ck = ch
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, l0, ax)
	a = m.M
	b = m.StepsLeft
	cl = ck - 1
	if cl != 0 {
		ax = ax + 4
		ck = cl
		goto aL
	}
H:
	cm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	A = cm & -4
	switch cm&3 - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto i
	default:
	}
	m.StepsLeft = b - 1
	Fn4975(m, A, l0)
	a = m.M
	b = m.StepsLeft
i:
	cp = 1
	if V == 0 {
		f = cp
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+104)) = 0
	f = cp
	goto b
Z:
	s = l & -8
	if s != 0 {
		goto aO
	}
aP:
	au = 1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+29)))
	if gF&au != 0 {
		f = au
		goto b
	}
	gG = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gG != 0 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gH == 0 {
		f = au
		goto b
	}
	goto j
Y:
	cd = l & -1048576
	as = 0
	ce = l & -8
	if ce == as {
		U = as
		goto I
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gu != 0 {
		U = as
		goto I
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gv
	U = l0
I:
	at = *(*int32)(unsafe.Add(a, uint32(ce)))
	gw = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+16)))
	if gx != 1 {
		goto aQ
	}
	if at == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+24))
	m.StepsLeft = b - 1
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8470205)
	a = m.M
	b = m.StepsLeft
J:
	cf = 1
	if U == 0 {
		f = cf
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U)+104)) = 0
	f = cf
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+28))
	m.StepsLeft = b - 1
	gA = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8479317)
	a = m.M
	b = m.StepsLeft
	goto J
aR:
	gI = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gI
	cg = 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+29)))
	if gJ&cg == 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = cg
	goto b
aO:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gE == 0 {
		goto aR
	}
	goto aP
aS:
	gK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gK != 0 {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gL != 0 {
		goto j
	}
	goto aT
aJ:
	cj = ci
	goto aK
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	m.StepsLeft = b - 1
	g1 = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8508424)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if co == A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = co | 2
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+16))
	m.StepsLeft = b - 1
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8409743)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn == A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cn | 1
	goto i
aU:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fP = al + 5352
	m.StepsLeft = b - 1
	fQ = Fn1044(m, fP)
	a = m.M
	b = m.StepsLeft
	if fQ == 0 {
		goto aV
	}
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lQ+40))) = fQ
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto aU
L:
	ay = c
	B = 1
	g = ay
	aC = B
	goto C
t:
	aA = bF
	aB = g
	B = 0
	aD = bG
	aE = bH
	aF = bI
	az = aA
	Y = aB
	aC = B
	cy = aD
	C = aE
	cz = aF
	goto C
aW:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bE = 2
	*(*int32)(unsafe.Add(a, uint32(lI+lJ<<(uint(bE)%32)))) = Z
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(lK+lL<<(uint(bE)%32))+4)) = Y
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lM + bE
	f = 0
	goto b
ab:
	if uint32(az) <= uint32(C) {
		goto aX
	}
	aG = cy + C<<3
	Z = cz + C<<2
	aH = az - C
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = *(*int64)(unsafe.Add(a, uint32(l1)))
	f0 = lX - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = f0
	if 0 < f0 {
		goto M
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if g3&1 != 0 {
		goto M
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if cA == 1 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cB == 0 {
		goto N
	}
	g4 = 0
	g5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	if g5 == g4 {
		goto N
	}
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(g6)
N:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if g7 != 0 {
		goto u
	}
	if cA == 0 {
		goto aZ
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
M:
	bN = *(*int64)(unsafe.Add(a, uint32(aG)))
	if uint64(bN) < 18446743571198377984 {
		goto c
	}
	c = base.I32_wrap_i64(bN)
	f4 = int64(uint64(bN+498216206336) >> 32)
	if uint64(f4) <= 3 {
		goto a1
	}
	k = c & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if cW == 0 {
		goto a2
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c-8)))
	cX = hD & 3
a3:
	switch cX {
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
	default:
	case 7:
		goto ba
	case 8:
		goto bb
	case 9:
		goto bc
	case 10:
		goto bd
	case 11:
		goto be
	case 12:
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	f = 1
	goto b
bg:
	f = 1
	goto b
aZ:
	g8 = m.G0
	aa = g8 - 16
	m.G0 = aa
	g9 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cC = Fn918(m, g9, 1, aa+8)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	f1 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	f2 = 1000000000
	f3 = base.I64_div_u_s(f1, f2)
	*(*int64)(unsafe.Add(a, uint32(e))) = f3
	lY = f1 - f3*f2
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(lY)
bi:
	m.G0 = aa + 16
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if hb != 0 {
		goto aW
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	l2 = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	l3 = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(lZ) <= uint64(l2+l3*1000000000) {
		goto u
	}
	goto a0
bh:
	ha = m.G1
	*(*int32)(unsafe.Add(a, uint32(ha+40))) = cC
	goto bi
c:
	eL = aH - 1
	if eL != 0 {
		aG = aG + 8
		Z = Z + 4
		aH = eL
		goto aY
	}
	goto bg
bj:
	eE = c & -1048576
	ka = *(*int32)(unsafe.Add(a, uint32(eE)))
	if ka != 0 {
		goto d
	}
	eF = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	bk = eE + int32(uint32(c)>>6)&16380 - 192
	kb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	if eF&kb != 0 {
		goto d
	}
	kc = 0
	kd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	ke = int32(int64(kd) | int64(eF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bk))), uint32(ke))
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if eG&16 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
d:
	goto c
a1:
	switch base.I32_wrap_i64(f4) - 1 {
	case 0:
		goto bl
	case 1:
		goto bj
	case 2:
		goto bm
	default:
	}
	cD = c & -1048576
	hc = *(*int32)(unsafe.Add(a, uint32(cD)))
	if hc != 0 {
		goto c
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cE = int32(uint32(c) >> 3)
	cF = int32(1) << (uint(cE) % 32)
	cG = cD - -64
	cH = cG + int32(uint32(c)>>6)&16380 - 256
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)))))
	if cF&he != 0 {
		goto c
	}
	if hd != 2 {
		goto bn
	}
	aI = cH
	cM = cF
bo:
	hg = 0
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	hi = hh | cM
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aI))), uint32(hi))
	if aH == 1 {
		goto L
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aJ = 2
	*(*int32)(unsafe.Add(a, uint32(hj+hk<<(uint(aJ)%32)))) = Z + 4
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(hl+hm<<(uint(aJ)%32))+4)) = Y
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hn + aJ
	goto L
bl:
	aL = c & -1048576
	hs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hs != 0 {
		goto c
	}
	cV = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	aM = aL + int32(uint32(c)>>6)&16380 - 192
	ht = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if cV&ht != 0 {
		goto c
	}
	aN = 0
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	hv = int32(int64(hu) | int64(cV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aM))), uint32(hv))
	if c == aN {
		ad = aN
		goto O
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hw != 0 {
		ad = aN
		goto O
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hx
	ad = l0
O:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(hy) {
		goto bp
	}
bq:
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+104)) = 0
	goto c
bm:
	m.StepsLeft = b - 1
	Fn3534(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(cN+2) <= uint32(ho) {
		goto c
	}
	aK = 1
	n = aK << (uint(0-base.I32_clz(cN+aK)) % 32)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == cO {
		ab = n
		ac = aK
		goto v
	}
	cP = 0
	if 1073741823 < uint32(n) {
		goto br
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cQ = Fn1064(m, hp, n<<2)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(n) < uint32(cR) {
		goto bt
	}
	cS = n
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cS
	ab = n
	ac = 1
v:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = ab - cT
	if cU != 0 {
		goto bv
	}
bw:
	if ac != 0 {
		goto c
	}
	goto K
bn:
	cI = 1
	cJ = cE&131071 + cI
	cK = cG + int32(uint32(cJ)>>3)&32764 - 256
	hf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	cL = cI << (uint(cJ) % 32)
	if hf&cL != 0 {
		goto c
	}
	aI = cK
	cM = cL
	goto bo
br:
	ab = cO
	ac = cP
	goto v
bs:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = hq
	ac = cP
	goto v
bt:
	cS = cR
	goto bu
bv:
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, hr+cT<<2, int32(159), cU)
	goto bw
bp:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+48))
	m.StepsLeft = b - 1
	m.T0[hA].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bq
a:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ew+2) <= uint32(j6) {
		goto c
	}
	bj = 1
	o = bj << (uint(0-base.I32_clz(ew+bj)) % 32)
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == ex {
		af = o
		ag = bj
		goto w
	}
	ey = 0
	if 1073741823 < uint32(o) {
		goto bx
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ez = Fn1064(m, j7, o<<2)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(o) < uint32(eA) {
		goto bz
	}
	eB = o
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eB
	af = o
	ag = 1
w:
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = af - eC
	if eD != 0 {
		goto bB
	}
bC:
	if ag == 0 {
		goto K
	}
	goto c
bb:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	goto a
bf:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	eq = int32(uint32(c) >> 3)
	er = int32(1) << (uint(eq) % 32)
	es = k - -64
	bh = es + int32(uint32(c)>>6)&16380 - 256
	jY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)))))
	if er&jY != 0 {
		goto a
	}
	if jX == 2 {
		goto bD
	}
	et = 1
	eu = eq&131071 + et
	bi = es + int32(uint32(eu)>>3)&32764 - 256
	j2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	ev = et << (uint(eu) % 32)
	if j2&ev != 0 {
		goto a
	}
	j3 = 0
	j4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	j5 = int32(int64(j4) | int64(ev))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bi))), uint32(j5))
	m.StepsLeft = b - 1
	Fn3548(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a7:
	m.StepsLeft = b - 1
	Fn3536(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
be:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ek = int32(uint32(c) >> 3)
	el = int32(1) << (uint(ek) % 32)
	em = k - -64
	bf = em + int32(uint32(c)>>6)&16380 - 256
	jN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	if el&jN != 0 {
		goto a
	}
	if jM == 2 {
		goto bE
	}
	en = 1
	eo = ek&131071 + en
	bg = em + int32(uint32(eo)>>3)&32764 - 256
	jR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	ep = en << (uint(eo) % 32)
	if jR&ep != 0 {
		goto a
	}
	jS = 0
	jT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	jU = int32(int64(jT) | int64(ep))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bg))), uint32(jU))
bF:
	if c != 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	goto a
a5:
	if cW != 0 {
		goto a
	}
	ej = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	bd = k + int32(uint32(c)>>6)&16380 - 192
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)))))
	if ej&jE != 0 {
		goto a
	}
	be = 0
	jF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)))))
	jG = int32(int64(jF) | int64(ej))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bd))), uint32(jG))
	if c == be {
		ae = be
		goto P
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if jH != 0 {
		ae = be
		goto P
	}
	jI = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = jI
	ae = l0
P:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(jJ) {
		goto bI
	}
bJ:
	if ae == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+104)) = 0
	goto a
a8:
	m.StepsLeft = b - 1
	Fn3534(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a6:
	ec = c & -1048576
	ju = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ju != 0 {
		goto e
	}
	ed = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	bb = ec + int32(uint32(c)>>6)&16380 - 192
	jv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if ed&jv != 0 {
		goto e
	}
	jw = 0
	jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	jy = int32(int64(jx) | int64(ed))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bb))), uint32(jy))
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if ee&16 != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
e:
	goto a
a9:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dE = int32(uint32(c) >> 3)
	dF = int32(1) << (uint(dE) % 32)
	dG = k - -64
	a1 = dG + int32(uint32(c)>>6)&16380 - 256
	iI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	if dF&iI != 0 {
		goto a
	}
	if iH == 2 {
		goto bL
	}
	dV = 1
	dW = dE&131071 + dV
	a6 = dG + int32(uint32(dW)>>3)&32764 - 256
	i6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	dX = dV << (uint(dW) % 32)
	if i6&dX != 0 {
		goto a
	}
	i7 = 0
	i8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	i9 = int32(int64(i8) | int64(dX))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a6))), uint32(i9))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	dY = int32(uint32(F) >> 3)
	dZ = int32(1) << (uint(dY) % 32)
	d0 = F&-1048576 | 64
	a7 = d0 + int32(uint32(F)>>6)&16380 - 256
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	if dZ&jb != 0 {
		goto x
	}
	if ja == 2 {
		goto bM
	}
	d1 = 1
	d2 = dY&131071 + d1
	a8 = d0 + int32(uint32(d2)>>3)&32764 - 256
	jf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	d3 = d1 << (uint(d2) % 32)
	if jf&d3 != 0 {
		goto x
	}
	jg = 0
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	ji = int32(int64(jh) | int64(d3))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8))), uint32(ji))
bN:
	jj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if d4 != 0 {
		goto bO
	}
bP:
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(d5) < 2 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, d5)
	a = m.M
	b = m.StepsLeft
x:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if jk&16 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto l
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	d6 = int32(uint32(G) >> 3)
	d7 = int32(1) << (uint(d6) % 32)
	d8 = G&-1048576 | 64
	a9 = d8 + int32(uint32(G)>>6)&16380 - 256
	jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	if d7&jm != 0 {
		goto l
	}
	if jl == 2 {
		goto bQ
	}
	d9 = 1
	ea = d6&131071 + d9
	ba = d8 + int32(uint32(ea)>>3)&32764 - 256
	jq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	eb = d9 << (uint(ea) % 32)
	if jq&eb != 0 {
		goto l
	}
	jr = 0
	js = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	jt = int32(int64(js) | int64(eb))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ba))), uint32(jt))
bR:
	m.StepsLeft = b - 1
	Fn3548(m, l0, G)
	a = m.M
	b = m.StepsLeft
l:
	goto a
bc:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto a
a4:
	du = c & -1048576
	is = *(*int32)(unsafe.Add(a, uint32(du)))
	if is != 0 {
		goto m
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dv = int32(uint32(c) >> 3)
	dw = int32(1) << (uint(dv) % 32)
	dx = du - -64
	aY = dx + int32(uint32(c)>>6)&16380 - 256
	iu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	if dw&iu != 0 {
		goto m
	}
	if it == 2 {
		goto bS
	}
	dy = 1
	dz = dv&131071 + dy
	aZ = dx + int32(uint32(dz)>>3)&32764 - 256
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)))))
	dA = dy << (uint(dz) % 32)
	if iy&dA != 0 {
		goto m
	}
	iz = 0
	iA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)))))
	iB = int32(int64(iA) | int64(dA))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ))), uint32(iB))
bT:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(iC) < uint32(a0+1) {
		goto bU
	}
	dC = a0
bV:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(iF+dC<<2))) = c | dD
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iG + dD
bW:
	goto a
bd:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	do = int32(uint32(c) >> 3)
	dp = int32(1) << (uint(do) % 32)
	dq = k - -64
	aW = dq + int32(uint32(c)>>6)&16380 - 256
	ik = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	if dp&ik != 0 {
		goto a
	}
	if ij == 2 {
		goto bX
	}
	dr = 1
	ds = do&131071 + dr
	aX = dq + int32(uint32(ds)>>3)&32764 - 256
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	dt = dr << (uint(ds) % 32)
	if io&dt != 0 {
		goto a
	}
	ip = 0
	iq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	ir = int32(int64(iq) | int64(dt))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aX))), uint32(ir))
	m.StepsLeft = b - 1
	Fn3540(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
ba:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cY = int32(uint32(c) >> 3)
	cZ = int32(1) << (uint(cY) % 32)
	c0 = k - -64
	aO = c0 + int32(uint32(c)>>6)&16380 - 256
	hF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	if cZ&hF != 0 {
		goto a
	}
	if hE == 2 {
		goto bY
	}
	c1 = 1
	c2 = cY&131071 + c1
	aP = c0 + int32(uint32(c2)>>3)&32764 - 256
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	c3 = c1 << (uint(c2) % 32)
	if hJ&c3 != 0 {
		goto a
	}
	hK = 0
	hL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	hM = int32(int64(hL) | int64(c3))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aP))), uint32(hM))
bZ:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if w != 0 {
		goto b0
	}
b1:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) < 2 {
		goto a
	}
	de = x & -1048576
	h3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if h3 != 0 {
		goto n
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	df = int32(uint32(x) >> 3)
	dg = int32(1) << (uint(df) % 32)
	dh = de - -64
	aT = dh + int32(uint32(x)>>6)&16380 - 256
	h5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)))))
	if dg&h5 != 0 {
		goto n
	}
	if h4 == 2 {
		goto b2
	}
	di = 1
	dj = df&131071 + di
	aU = dh + int32(uint32(dj)>>3)&32764 - 256
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	dk = di << (uint(dj) % 32)
	if h9&dk != 0 {
		goto n
	}
	ia = 0
	ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	ic = int32(int64(ib) | int64(dk))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aU))), uint32(ic))
b3:
	id = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(id) < uint32(aV+1) {
		goto b4
	}
	dm = aV
b5:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(ih+dm<<2))) = x | dn
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ii + dn
b6:
	goto a
a2:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB<<2)+uint32(_consts[14])))
	cX = hC
	goto a3
bY:
	hG = 0
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	hI = int32(int64(hH) | int64(cZ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aO))), uint32(hI))
	goto bZ
b0:
	c4 = w & -1048576
	hO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if hO != 0 {
		goto o
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	c5 = int32(uint32(w) >> 3)
	c6 = int32(1) << (uint(c5) % 32)
	c7 = c4 - -64
	aQ = c7 + int32(uint32(w)>>6)&16380 - 256
	hQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	if c6&hQ != 0 {
		goto o
	}
	if hP == 2 {
		goto b7
	}
	c8 = 1
	c9 = c5&131071 + c8
	aR = c7 + int32(uint32(c9)>>3)&32764 - 256
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	da = c8 << (uint(c9) % 32)
	if hU&da != 0 {
		goto o
	}
	hV = 0
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	hX = int32(int64(hW) | int64(da))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aR))), uint32(hX))
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(hY) < uint32(aS+1) {
		goto b9
	}
	dc = aS
ca:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(h1+dc<<2))) = w | dd
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h2 + dd
cb:
	goto b1
o:
	goto cb
b7:
	hR = 0
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	hT = int32(int64(hS) | int64(c6))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aQ))), uint32(hT))
	goto b8
cc:
	m.StepsLeft = b - 1
	Fn3529(m, l0, w)
	a = m.M
	b = m.StepsLeft
	goto o
b9:
	db = 0
	m.StepsLeft = b - 1
	hZ = Fn3528(m, l0+36, int32(1)<<(uint(db-base.I32_clz(aS))%32))
	a = m.M
	b = m.StepsLeft
	if hZ == db {
		goto cc
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dc = h0
	goto ca
n:
	goto b6
b2:
	h6 = 0
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)))))
	h8 = int32(int64(h7) | int64(dg))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aT))), uint32(h8))
	goto b3
cd:
	m.StepsLeft = b - 1
	Fn3529(m, l0, x)
	a = m.M
	b = m.StepsLeft
	goto n
b4:
	dl = 0
	m.StepsLeft = b - 1
	ie = Fn3528(m, l0+36, int32(1)<<(uint(dl-base.I32_clz(aV))%32))
	a = m.M
	b = m.StepsLeft
	if ie == dl {
		goto cd
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dm = ig
	goto b5
bX:
	il = 0
	im = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	in = int32(int64(im) | int64(dp))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aW))), uint32(in))
	m.StepsLeft = b - 1
	Fn3540(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	goto bW
bS:
	iv = 0
	iw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	ix = int32(int64(iw) | int64(dw))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aY))), uint32(ix))
	goto bT
ce:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto m
bU:
	dB = 0
	m.StepsLeft = b - 1
	iD = Fn3528(m, l0+36, int32(1)<<(uint(dB-base.I32_clz(a0))%32))
	a = m.M
	b = m.StepsLeft
	if iD == dB {
		goto ce
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dC = iE
	goto bV
bL:
	iJ = 0
	iK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	iL = int32(int64(iK) | int64(dF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a1))), uint32(iL))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = int32(uint32(D) >> 3)
	dI = int32(1) << (uint(dH) % 32)
	dJ = D&-1048576 | 64
	a2 = dJ + int32(uint32(D)>>6)&16380 - 256
	iN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	if dI&iN != 0 {
		goto y
	}
	if iM == 2 {
		goto cf
	}
	dK = 1
	dL = dH&131071 + dK
	a3 = dJ + int32(uint32(dL)>>3)&32764 - 256
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)))))
	dM = dK << (uint(dL) % 32)
	if iR&dM != 0 {
		goto y
	}
	iS = 0
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)))))
	iU = int32(int64(iT) | int64(dM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a3))), uint32(iU))
cg:
	iV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if dN != 0 {
		goto ch
	}
ci:
	dO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(dO) < 2 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, dO)
	a = m.M
	b = m.StepsLeft
y:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iW&16 == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E == 0 {
		goto p
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dP = int32(uint32(E) >> 3)
	dQ = int32(1) << (uint(dP) % 32)
	dR = E&-1048576 | 64
	a4 = dR + int32(uint32(E)>>6)&16380 - 256
	iY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	if dQ&iY != 0 {
		goto p
	}
	if iX == 2 {
		goto cj
	}
	dS = 1
	dT = dP&131071 + dS
	a5 = dR + int32(uint32(dT)>>3)&32764 - 256
	i2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	dU = dS << (uint(dT) % 32)
	if i2&dU != 0 {
		goto p
	}
	i3 = 0
	i4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	i5 = int32(int64(i4) | int64(dU))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a5))), uint32(i5))
ck:
	m.StepsLeft = b - 1
	Fn3548(m, l0, E)
	a = m.M
	b = m.StepsLeft
p:
	goto a
cf:
	iO = 0
	iP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	iQ = int32(int64(iP) | int64(dI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a2))), uint32(iQ))
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn3530(m, l0, dN)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	iZ = 0
	i0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	i1 = int32(int64(i0) | int64(dQ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a4))), uint32(i1))
	goto ck
bM:
	jc = 0
	jd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	je = int32(int64(jd) | int64(dZ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a7))), uint32(je))
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3530(m, l0, d4)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	jn = 0
	jo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	jp = int32(int64(jo) | int64(d7))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a9))), uint32(jp))
	goto bR
bK:
	if ee&32 == 0 {
		goto e
	}
	ef = c
cl:
	am++
	if am&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(H)))
	if eg&16 == 0 {
		goto e
	}
	eh = H & -1048576
	jz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if jz != 0 {
		goto e
	}
	ei = int32(1) << (uint(int32(uint32(H)>>3)) % 32)
	bc = eh + int32(uint32(H)>>6)&16380 - 192
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	if ei&jA != 0 {
		goto e
	}
	jB = 0
	jC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	jD = int32(int64(jC) | int64(ei))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bc))), uint32(jD))
	if eg&32 != 0 {
		ef = H
		goto cl
	}
	goto e
bI:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+48))
	m.StepsLeft = b - 1
	m.T0[jL].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bJ
bE:
	jO = 0
	jP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	jQ = int32(int64(jP) | int64(el))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bf))), uint32(jQ))
	goto bF
cm:
	jW = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = jW
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto a
bG:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if jV == 0 {
		goto cm
	}
	goto bH
bD:
	jZ = 0
	j0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)))))
	j1 = int32(int64(j0) | int64(er))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bh))), uint32(j1))
	m.StepsLeft = b - 1
	Fn3548(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
bx:
	af = ex
	ag = ey
	goto w
by:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = j8
	ag = ey
	goto w
bz:
	eB = eA
	goto bA
bB:
	j9 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, j9+eC<<2, int32(159), eD)
	goto bC
bk:
	if eG&32 == 0 {
		goto d
	}
	eH = c
cn:
	am++
	if am&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if eI&16 == 0 {
		goto d
	}
	eJ = I & -1048576
	kf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if kf != 0 {
		goto d
	}
	eK = int32(1) << (uint(int32(uint32(I)>>3)) % 32)
	bl = eJ + int32(uint32(I)>>6)&16380 - 192
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)))))
	if eK&kg != 0 {
		goto d
	}
	kh = 0
	ki = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)))))
	kj = int32(int64(ki) | int64(eK))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bl))), uint32(kj))
	if eI&32 != 0 {
		eH = I
		goto cn
	}
	goto d
ac:
	km = 0
	kn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	ko = int32(int64(kn) | int64(eN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bm))), uint32(ko))
	goto ad
ae:
	kv = 0
	kw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	kx = int32(int64(kw) | int64(eT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bo))), uint32(kx))
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3530(m, l0, eY)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	kG = 0
	kH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	kI = int32(int64(kH) | int64(e1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bq))), uint32(kI))
	goto aj
ak:
	m.StepsLeft = b - 1
	m.T0[e7].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	goto r
al:
	f = 1
	goto b
D:
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = k2 - 16
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fn = 48
	if by&fn == fn {
		goto co
	}
	ak = int32(uint32(by)>>11) & 1023
cp:
	fo = int32(uint32(by)>>6) & 31
	fp = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	l4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if l4 != 1 {
		goto cq
	}
cr:
	bA = N - 16
	fz = base.B2i32(N == 25516576)
	if fz|base.B2i32(N == 25516600) != 0 {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if fA&1 != 0 {
		goto Q
	}
	j = bA - int32(uint32(fA)>>18)&16376
	lj = m.G0
	v = lj - 16
	m.G0 = v
	if j&1048575 == 0 {
		goto cs
	}
	bB = j & -1048576
	ls = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB|int32(uint32(j)>>17)&4)+192))))
	fF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)+152))))
	if int32(uint32(ls)>>(uint(int32(uint32(j)>>14))%32))&1 != 0 {
		goto ct
	}
	if fF != 0 {
		goto f
	}
	fI = int32(1) << (uint(int32(uint32(j)>>12)) % 32)
	fJ = bB + int32(uint32(j)>>15)&28
	lv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fJ)+20))))
	if fI&lv != 0 {
		goto f
	}
	lw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fJ+20))), base.Ui32(fI)))
f:
	m.G0 = v + 16
Q:
	if fz|base.B2i32(N == 25516600) != 0 {
		goto R
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fL = 0
	if ak == fL {
		goto cu
	}
	if fK == 0 {
		goto R
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bC = 2
	*(*int32)(unsafe.Add(a, uint32(ly+lz<<(uint(bC)%32)))) = 1
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(lA+lB<<(uint(bC)%32))+4)) = g
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lC + bC
R:
	fM = g + 16
	fN = 2
	fO = 0
	if uint32(ak) <= uint32(fo) {
		goto cv
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bD = 2
	*(*int32)(unsafe.Add(a, uint32(lD+lE<<(uint(bD)%32)))) = 3
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(lF+lG<<(uint(bD)%32))+4)) = g
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lH + bD
	bF = fo
	bG = fM
	bH = fO
	bI = fN
	goto t
am:
	ah = e9
	ai = fa
	goto s
an:
	kV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = kV
	ai = fa
	goto s
ao:
	fd = fc
	goto ap
aq:
	kW = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, kW+fe<<2, int32(159), ff)
	goto ar
cw:
	f = bt
	goto b
cx:
	k1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k1+40))) = fm
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
as:
	L = g & -4096
	bv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bv&2 == 0 {
		goto cy
	}
	bw = bv
cz:
	kY = base.B2i32(bu == 2)
	if bu == 2 {
		goto cA
	}
	bx = 8
cB:
	if bw&bx == 0 {
		goto cC
	}
cD:
	m.StepsLeft = b - 1
	fm = Fn1046(m, fg)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto cx
	}
	goto cw
cy:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)+3456))
	fj = bv | 2
	if fi != 0 {
		goto cE
	}
	fk = fj
cF:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(aj)+3456)) = L
	kX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bw = kX
	goto cz
cE:
	fk = int32(uint32(fi)>>8)&16777200 | fj&15
	goto cF
cA:
	bx = 4
	goto cB
cC:
	if bu == 2 {
		goto cG
	}
	fl = -9
cH:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bw&fl | bx
	kZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+3460)) = uint8(kZ)
	goto cD
cG:
	fl = -5
	goto cH
co:
	k3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = k3
	goto cp
cq:
	k4 = m.G0
	u = k4 - 16
	m.G0 = u
	if i&1048575 == 0 {
		goto cI
	}
	bz = i & -1048576
	ld = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz|int32(uint32(i)>>17)&4)+192))))
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)+152))))
	if int32(uint32(ld)>>(uint(int32(uint32(i)>>14))%32))&1 != 0 {
		goto cJ
	}
	if fu != 0 {
		goto g
	}
	fx = int32(1) << (uint(int32(uint32(i)>>12)) % 32)
	fy = bz + int32(uint32(i)>>15)&28
	lg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fy)+20))))
	if fx&lg != 0 {
		goto g
	}
	lh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fy+20))), base.Ui32(fx)))
g:
	m.G0 = u + 16
	goto cr
cK:
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li+40))) = fr
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(fq)
	k5 = *(*int32)(unsafe.Add(a, uint32(fp+996)+8))
	m.StepsLeft = b - 1
	y = Fn3405(m, k5+6328, i, u+8)
	a = m.M
	b = m.StepsLeft
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if k6 != 0 {
		goto cL
	}
cM:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	if k8 != 0 {
		goto g
	}
	k9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y&-1048576)+152))))
	if k9 != 0 {
		goto S
	}
	fs = int32(1) << (uint(int32(uint32(y)>>4)) % 32)
	ft = y&-16384 | int32(uint32(y)>>7)&124
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ft)))))
	if fs&la != 0 {
		goto S
	}
	lb = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ft))), base.Ui32(fs)))
S:
	lc = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(y)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto g
cL:
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	fr = Fn1046(m, k7)
	a = m.M
	b = m.StepsLeft
	if fr != 0 {
		goto cK
	}
	goto cM
cJ:
	if fu != 0 {
		goto g
	}
	fv = int32(1) << (uint(int32(uint32(i)>>4)) % 32)
	fw = i&-16384 | int32(uint32(i)>>7)&124
	le = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fw)))))
	if fv&le != 0 {
		goto g
	}
	lf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fw))), base.Ui32(fv)))
	goto g
cN:
	lx = m.G1
	*(*int32)(unsafe.Add(a, uint32(lx+40))) = fC
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(fB)
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(fB)
	lk = *(*int32)(unsafe.Add(a, uint32(fp+996)+8))
	m.StepsLeft = b - 1
	z = Fn3405(m, lk+6328, j, v+8)
	a = m.M
	b = m.StepsLeft
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if ll != 0 {
		goto cO
	}
cP:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(z)+21)))
	if ln != 0 {
		goto f
	}
	lo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z&-1048576)+152))))
	if lo != 0 {
		goto T
	}
	fD = int32(1) << (uint(int32(uint32(z)>>4)) % 32)
	fE = z&-16384 | int32(uint32(z)>>7)&124
	lp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fE)))))
	if fD&lp != 0 {
		goto T
	}
	lq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fE))), base.Ui32(fD)))
T:
	lr = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto f
cO:
	lm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	fC = Fn1046(m, lm)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		goto cN
	}
	goto cP
ct:
	if fF != 0 {
		goto f
	}
	fG = int32(1) << (uint(int32(uint32(j)>>4)) % 32)
	fH = j&-16384 | int32(uint32(j)>>7)&124
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fH)))))
	if fG&lt != 0 {
		goto f
	}
	lu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fH))), base.Ui32(fG)))
	goto f
cu:
	bF = fK
	bG = N
	bH = fL
	bI = 1
	goto t
cv:
	bF = ak
	bG = fM
	bH = fO
	bI = fN
	goto t
cQ:
	f = 1
	goto b
cR:
	lR = m.G1
	*(*int32)(unsafe.Add(a, uint32(lR+40))) = fV
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	O = Y & -4096
	bK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bK&2 == 0 {
		goto cS
	}
	bL = bK
cT:
	lO = base.B2i32(bJ == 2)
	if bJ == 2 {
		goto cU
	}
	bM = 8
cV:
	if bL&bM == 0 {
		goto cW
	}
cX:
	m.StepsLeft = b - 1
	fV = Fn1046(m, fP)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		goto cR
	}
	goto cQ
cS:
	fR = *(*int32)(unsafe.Add(a, uint32(al)+3456))
	fS = bK | 2
	if fR != 0 {
		goto cY
	}
	fT = fS
cZ:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(al)+3456)) = O
	lN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bL = lN
	goto cT
cY:
	fT = int32(uint32(fR)>>8)&16777200 | fS&15
	goto cZ
cU:
	bM = 4
	goto cV
cW:
	if bJ == 2 {
		goto c0
	}
	fU = -9
c1:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bL&fU | bM
	lP = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+3460)) = uint8(lP)
	goto cX
c0:
	fU = -5
	goto c1
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	var am uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, gA, e, d, bX, bY, gB, an, bZ, b0, b1, gC, s, b2, gD, ao int32
	var b3, gE, gF, ap, b4, b5, b6, P, aq, b7, gG, b8, b9, gH, gI, Q int32
	var R, gJ, ca, gK, gL, gM, cb, cc, cd, ce, ar, S, cf, cg, gN, ch int32
	var ci, gO, gP, gQ, gR, gS, T, gT, cj, gU, gV, gW, ck, cl, gX, l int32
	var as, cm, at, gY, gZ, U, au, g0, g1, g2, g3, g4, g5, g6, g7, cn int32
	var t, g8, av, g9, ha, hb, hc, co, hd, he, hf, n, aw, hg, hh, V int32
	var hi, hj, hk, hl, hm, hn, ho, hp, ax, cp, cq, cr, ay, cs, ct, cu int32
	var A, hq, hr, hs, cv, ht, hu, hv, cw, cx, cy, hw, W, X, cz, cA int32
	var cB, cC, cD, cE, cF, g, az, aA, aB, Y, aC, aD, B, cG, aE, C int32
	var aF, cH, aG, aH, aI, Z, hx, cI, cJ, hy, hz, hA, hB, hC, aa, hD int32
	var cK, hE, hF, c, cL, hG, hH, cM, cN, cO, cP, hI, cQ, cR, cS, hJ int32
	var cT, aJ, cU, hK, hL, hM, hN, hO, aK, hP, hQ, hR, aL, hS, hT, cV int32
	var cW, hU, hV, cX, cY, cZ, aM, hW, hX, hY, hZ, c0, c1, aN, h0, c2 int32
	var h1, h2, h3, h4, aO, c3, h5, h6, c4, h7, c5, h8, h9, c6, aP, o int32
	var c7, c8, ia, c9, ib, da, db, ab, ac, dc, dd, ic, aQ, id, de, aR int32
	var ie, aS, ig, ih, ii, ij, ad, ik, il, im, k, df, in, io, ip, dg int32
	var iq, dh, di, dj, aT, ir, is, it, iu, dk, dl, aU, iv, dm, iw, ix int32
	var iy, iz, w, dn, iA, iB, do, dp, dq, aV, iC, iD, iE, iF, dr, ds int32
	var aW, iG, dt, iH, iI, iJ, iK, aX, du, iL, iM, dv, iN, dw, iO, x int32
	var dx, iP, iQ, dy, dz, dA, aY, iR, iS, iT, iU, dB, dC, aZ, iV, dD int32
	var iW, iX, iY, iZ, a0, dE, i0, i1, dF, i2, dG, i3, i4, dH, dI, dJ int32
	var a1, i5, i6, i7, i8, dK, dL, a2, i9, dM, ja, jb, jc, dN, jd, je int32
	var dO, dP, dQ, a3, jf, jg, jh, ji, dR, dS, a4, jj, dT, jk, jl, jm int32
	var jn, a5, dU, jo, jp, dV, jq, dW, jr, js, dX, dY, dZ, a6, jt, ju int32
	var jv, jw, jx, D, d0, d1, d2, a7, jy, jz, jA, jB, d3, d4, a8, jC int32
	var d5, jD, jE, jF, jG, d6, d7, jH, E, jI, d8, d9, ea, a9, jJ, jK int32
	var jL, jM, eb, ec, ba, jN, ed, jO, jP, jQ, ee, ef, bb, jR, eg, jS int32
	var jT, jU, jV, F, eh, ei, ej, bc, jW, jX, jY, jZ, ek, el, bd, j0 int32
	var em, j1, j2, j3, j4, en, eo, j5, G, j6, ep, eq, er, be, j7, j8 int32
	var j9, ka, es, et, bf, kb, eu, kc, kd, ke, ev, kf, ew, bg, kg, kh int32
	var ki, kj, ex, ey, H, ez, eA, kk, eB, bh, kl, km, kn, ko, bi, kp int32
	var kq, eC, eD, kr, ks, eE, eF, eG, bj, kt, ku, kv, kw, eH, eI, bk int32
	var kx, eJ, ky, kz, kA, kB, bl, eK, kC, kD, eL, kE, eM, kF, eN, bm int32
	var kG, bn, kH, kI, kJ, kK, ae, kL, kM, kN, kO, eO, eP, eQ, bo, kP int32
	var kQ, kR, kS, eR, eS, bp, kT, eT, kU, kV, kW, kX, kY, kZ, eU, eV int32
	var eW, bq, k0, k1, k2, k3, eX, eY, br, k4, eZ, k5, k6, k7, k8, e0 int32
	var bs, p, e1, e2, k9, e3, la, e4, e5, af, ag, e6, e7, lb, e8, lc int32
	var e9, bt, ld, le, lf, lg, fa, fb, I, fc, fd, lh, fe, bu, li, lj int32
	var lk, ll, ff, lm, q, fg, fh, fi, bv, ln, lo, lp, lq, fj, fk, bw int32
	var lr, fl, ls, lt, lu, lv, J, fm, fn, fo, bx, lw, lx, ly, lz, fp int32
	var fq, by, lA, fr, lB, lC, lD, lE, fs, ft, lF, K, lG, fu, fv, fw int32
	var bz, lH, lI, lJ, lK, fx, fy, bA, lL, fz, lM, lN, lO, lP, bB, fA int32
	var fB, lQ, lR, lS, lT, lU, lV, fC, bC, r, fD, fE, lW, fF, lX, fG int32
	var fH, ah, ai, fI, fJ, lY, bD, aj, fK, fL, L, bE, fM, fN, fO, lZ int32
	var bF, l2, bG, fP, l3, fQ, l4, l5, l6, i, N, bH, fR, l7, ak, fS int32
	var fT, l8, u, fU, l9, y, ma, mb, fV, mc, md, fW, fX, me, mf, mg int32
	var bI, mh, fY, fZ, f0, mi, mj, f1, f2, mk, ml, mm, bJ, f3, f4, j int32
	var mn, v, f5, mo, z, mp, mq, f6, mr, ms, f7, f8, mt, mu, mv, bK int32
	var mw, f9, ga, gb, mx, my, gc, gd, mz, mA, mB, ge, gf, mC, mD, bL int32
	var mE, mF, mG, gg, gh, gi, mH, mI, bM, mJ, mK, mL, mM, mN, bN, mO int32
	var mP, mQ, bO, bP, bQ, bR, bS, al, gj, gk, O, bT, gl, gm, gn, mR int32
	var bU, mS, bV, gp, mT, gq, mU, mV, f int32
	var mW, gr, gs, gt, gu, mX, mY, mZ, m0, m1, gv, gw, gx, gy, m2, m3 int64
	var m4, m5, bW, gz, m6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g4, g7, hk, hn, hs, hv, hK, hX, h1, is, iw, iD, iH, iS, iW, i6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ja, jg, jk, ju, jz, jD, jK, jO, jS, jX, j1, j8, kc, kh, km, ku
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ky, kQ, kU, k1, k5, le, lj, lo, ls, lx, lB, lI, lM, l2, mf, mg
	_, _, _, _, _, _, _ = mj, ml, mu, mv, my, mA, mS
	h = 0
	gA = m.G0
	e = gA - 16
	m.G0 = e
	d = l0 + 36
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bX+bY<<2-4))))
	if gB&7 == h {
		goto Y
	}
	mW = *(*int64)(unsafe.Add(a, uint32(l1)))
	gr = mW - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = gr
	if 0 < gr {
		goto B
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if gN&1 != 0 {
		goto B
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if ch == 1 {
		f = h
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ci == 0 {
		goto C
	}
	gO = 0
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)))))
	if gP == gO {
		goto C
	}
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gQ)
C:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if gR != 0 {
		f = h
		goto b
	}
	if ch == 0 {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
B:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ck = 1
	cl = gW - ck
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cl
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(gX+cl<<2)))
	switch l&7 - ck {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8594971
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
D:
	az = cz
	aB = cA
	aC = cB
	B = cC
	aE = cD
	aF = cE
	aG = cF
	g = az
	aA = aB
	Y = aC
	aD = B
	cG = aE
	C = aF
	cH = aG
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn3560(m, l0, g)
	a = m.M
	b = m.StepsLeft
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	fg = int32(uint32(q) >> 3)
	fh = int32(1) << (uint(fg) % 32)
	fi = q&-1048576 | 64
	bv = fi + int32(uint32(q)>>6)&16380 - 256
	ln = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)))))
	if fh&ln != 0 {
		goto h
	}
	if lm == 2 {
		goto ag
	}
	fj = 1
	fk = fg&131071 + fj
	bw = fi + int32(uint32(fk)>>3)&32764 - 256
	lr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)))))
	fl = fj << (uint(fk) % 32)
	if lr&fl != 0 {
		goto h
	}
	ls = 0
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)))))
	lu = int32(int64(lt) | int64(fl))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bw))), uint32(lu))
ah:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	fm = int32(uint32(J) >> 3)
	fn = int32(1) << (uint(fm) % 32)
	fo = J&-1048576 | 64
	bx = fo + int32(uint32(J)>>6)&16380 - 256
	lw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	if fn&lw != 0 {
		goto s
	}
	if lv == 2 {
		goto ai
	}
	fp = 1
	fq = fm&131071 + fp
	by = fo + int32(uint32(fq)>>3)&32764 - 256
	lA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	fr = fp << (uint(fq) % 32)
	if lA&fr != 0 {
		goto s
	}
	lB = 0
	lC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	lD = int32(int64(lC) | int64(fr))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(by))), uint32(lD))
aj:
	lE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fs != 0 {
		goto ak
	}
al:
	ft = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(ft) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, ft)
	a = m.M
	b = m.StepsLeft
s:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if lF&16 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if K == 0 {
		goto h
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	fu = int32(uint32(K) >> 3)
	fv = int32(1) << (uint(fu) % 32)
	fw = K&-1048576 | 64
	bz = fw + int32(uint32(K)>>6)&16380 - 256
	lH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	if fv&lH != 0 {
		goto h
	}
	if lG == 2 {
		goto am
	}
	fx = 1
	fy = fu&131071 + fx
	bA = fw + int32(uint32(fy)>>3)&32764 - 256
	lL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	fz = fx << (uint(fy) % 32)
	if lL&fz != 0 {
		goto h
	}
	lM = 0
	lN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)))))
	lO = int32(int64(lN) | int64(fz))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bA))), uint32(lO))
an:
	m.StepsLeft = b - 1
	Fn3558(m, l0, K)
	a = m.M
	b = m.StepsLeft
h:
	lP = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(lP)))
	fA = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if fA == 0 {
		goto t
	}
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+36))
	if fB == 0 {
		goto t
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if lQ != 0 {
		goto ao
	}
	lR = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+36))
	m.StepsLeft = b - 1
	m.T0[lT].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
t:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+6)))
	if lU&4 != 0 {
		goto ap
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(fC+6) <= uint32(lV) {
		goto F
	}
	bC = 1
	r = bC << (uint(0-base.I32_clz(fC+5)) % 32)
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r == fD {
		ah = r
		ai = bC
		goto u
	}
	fE = 0
	if 1073741823 < uint32(r) {
		goto aq
	}
	lW = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	fF = Fn1064(m, lW, r<<2)
	a = m.M
	b = m.StepsLeft
	if fF == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) < uint32(fG) {
		goto as
	}
	fH = r
at:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fH
	ah = r
	ai = 1
u:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fJ = ah - fI
	if fJ != 0 {
		goto au
	}
av:
	if ai != 0 {
		goto F
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fK = aj + 5352
	m.StepsLeft = b - 1
	fL = Fn1044(m, fK)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		goto aw
	}
	l4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l4+40))) = fL
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = l & -8
	cA = h
	cB = h
	cC = 1
	cD = h
	cE = h
	cF = h
	goto D
m:
	cz = h
	cA = W
	cB = s
	cC = 0
	cD = X
	cE = int32(uint32(b1) >> (uint(an) % 32))
	cF = b2
	goto D
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(cy-12)))
	W = hw
	X = cy
	goto m
Y:
	an = 2
	bZ = bY - an
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bZ
	b0 = bX + bZ<<(uint(an)%32)
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	gC = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	s = gC & -8
	b2 = b1 & 3
	switch b2 - 1 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
	default:
		W = h
		X = h
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b7 = 48
	if aq&b7 == b7 {
		goto aA
	}
	b8 = 1023
	b9 = int32(uint32(aq)>>11) & b8
	if b9 != b8 {
		S = b9
		goto G
	}
	gH = *(*int32)(unsafe.Add(a, uint32(P)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(gI+5))))
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if R == 0 {
		ar = Q
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ca = gJ&15 - 1
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if gK&8 != 0 {
		goto aB
	}
	gM = *(*int32)(unsafe.Add(a, uint32(R+ca<<2)+44))
	cb = gM
aC:
	cc = int32(uint32(cb) >> 8)
	if cc == 16777215 {
		ar = Q
		goto H
	}
	cd = cc + 1
	if uint32(Q) < uint32(cd) {
		goto aD
	}
	ce = Q
aE:
	ar = ce
H:
	S = ar
G:
	cf = S - int32(uint32(aq)>>6)&31
	if uint32(cf) <= uint32(S) {
		goto aF
	}
	cg = 0
aG:
	W = cg
	X = b6
	goto m
az:
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	b3 = 48
	if ao&b3 == b3 {
		goto aH
	}
	ap = int32(uint32(ao)>>11) & 1023
aI:
	b4 = int32(uint32(ao)>>6) & 31
	if uint32(ap) < uint32(b4) {
		goto aJ
	}
	b5 = b4
aK:
	W = b5
	X = s + 16
	goto m
aH:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(gE-12)))
	ap = gF
	goto aI
aJ:
	b5 = ap
	goto aK
aA:
	gG = *(*int32)(unsafe.Add(a, uint32(b6-12)))
	S = gG
	goto G
aB:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(R+ca<<1)+36)))
	cb = gL
	goto aC
aD:
	ce = cd
	goto aE
aF:
	cg = cf
	goto aG
Z:
	gS = m.G0
	T = gS - 16
	m.G0 = T
	gT = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cj = Fn918(m, gT, 1, T+8)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	gs = *(*int64)(unsafe.Add(a, uint32(T)+8))
	gt = 1000000000
	gu = base.I64_div_u_s(gs, gt)
	*(*int64)(unsafe.Add(a, uint32(e))) = gu
	mX = gs - gu*gt
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(mX)
aM:
	m.G0 = T + 16
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if gV != 0 {
		goto ax
	}
	mY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	mZ = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	m0 = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(mY) <= uint64(mZ+m0*1000000000) {
		f = h
		goto b
	}
	goto aa
aL:
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(gU+40))) = cj
	goto aM
ae:
	n = l & -8
	m.StepsLeft = b - 1
	Fn3561(m, l0, n)
	a = m.M
	b = m.StepsLeft
	aw = 0
	if n == aw {
		V = aw
		goto I
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hg != 0 {
		V = aw
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hh
	V = l0
I:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	m.StepsLeft = b - 1
	hk = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, l0, n+8, 8471142)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint32(l0)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	m.StepsLeft = b - 1
	hn = m.T0[hm].(func(*base.Module, int32, int32, int32) int32)(m, l0, n+12, 8429445)
	a = m.M
	b = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+48))
	m.StepsLeft = b - 1
	m.T0[hp].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, n+48, 8536707)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax == 0 {
		goto J
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cp == 0 {
		goto J
	}
	cq = ax + 8
	if cq != 0 {
		goto aN
	}
	cr = 4
aO:
	ay = cr
	cs = cp
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	ct = cs - 1
	if ct != 0 {
		ay = ay + 4
		cs = ct
		goto aP
	}
J:
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = cu & -4
	switch cu&3 - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto i
	default:
	}
	m.StepsLeft = b - 1
	Fn4975(m, A, l0)
	a = m.M
	b = m.StepsLeft
i:
	cx = 1
	if V == 0 {
		f = cx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+104)) = 0
	f = cx
	goto b
ad:
	t = l & -8
	if t != 0 {
		goto aS
	}
aT:
	av = 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+29)))
	if g9&av != 0 {
		f = av
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ha != 0 {
		goto l
	}
	hb = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hb == 0 {
		f = av
		goto b
	}
	goto l
ac:
	as = l & -8
	m.StepsLeft = b - 1
	Fn3561(m, l0, as)
	a = m.M
	b = m.StepsLeft
	cm = l & -1048576
	at = 0
	if as == at {
		U = at
		goto K
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gY != 0 {
		U = at
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gZ
	U = l0
K:
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+16)))
	if g1 != 1 {
		goto aU
	}
	if au == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+24))
	m.StepsLeft = b - 1
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8470205)
	a = m.M
	b = m.StepsLeft
L:
	cn = 1
	if U == 0 {
		f = cn
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U)+104)) = 0
	f = cn
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+28))
	m.StepsLeft = b - 1
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8479317)
	a = m.M
	b = m.StepsLeft
	goto L
aV:
	hc = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hc
	co = 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+29)))
	if hd&co == 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = co
	goto b
aS:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if g8 == 0 {
		goto aV
	}
	goto aT
aW:
	he = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if he != 0 {
		goto l
	}
	hf = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hf != 0 {
		goto l
	}
	goto aX
aN:
	cr = cq
	goto aO
aR:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+8))
	m.StepsLeft = b - 1
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8508424)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if cw == A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cw | 2
	goto i
aQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+16))
	m.StepsLeft = b - 1
	hs = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8409743)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv == A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cv | 1
	goto i
aY:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gj = al + 5352
	m.StepsLeft = b - 1
	gk = Fn1044(m, gj)
	a = m.M
	b = m.StepsLeft
	if gk == 0 {
		goto aZ
	}
	mU = m.G1
	*(*int32)(unsafe.Add(a, uint32(mU+40))) = gk
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto aY
N:
	az = c
	B = 1
	g = az
	aD = B
	goto E
v:
	aB = bO
	aC = g
	B = 0
	aE = bP
	aF = bQ
	aG = bR
	aA = aB
	Y = aC
	aD = B
	cG = aE
	C = aF
	cH = aG
	goto E
a0:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bN = 2
	*(*int32)(unsafe.Add(a, uint32(mM+mN<<(uint(bN)%32)))) = Z
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(mO+mP<<(uint(bN)%32))+4)) = Y
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mQ + bN
	f = 0
	goto b
af:
	if uint32(aA) <= uint32(C) {
		goto a1
	}
	aH = aA - C
	aI = cG + C<<3
	Z = cH + C<<2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	gv = m1 - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = gv
	if 0 < gv {
		goto O
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if hx&1 != 0 {
		goto O
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if cI == 1 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cJ == 0 {
		goto P
	}
	hy = 0
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)))))
	if hz == hy {
		goto P
	}
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(hA)
P:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if hB != 0 {
		goto w
	}
	if cI == 0 {
		goto a3
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
O:
	bW = *(*int64)(unsafe.Add(a, uint32(aI)))
	if uint64(bW) < 18446743571198377984 {
		goto c
	}
	c = base.I32_wrap_i64(bW)
	gz = int64(uint64(bW+498216206336) >> 32)
	if uint64(gz) <= 3 {
		goto a5
	}
	k = c & -1048576
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if df == 0 {
		goto a6
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c-8)))
	dg = ip & 3
a7:
	switch dg {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	default:
	case 7:
		goto be
	case 8:
		goto bf
	case 9:
		goto bg
	case 10:
		goto bh
	case 11:
		goto bi
	case 12:
		goto bj
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	f = 1
	goto b
bk:
	f = 1
	goto b
a3:
	hC = m.G0
	aa = hC - 16
	m.G0 = aa
	hD = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cK = Fn918(m, hD, 1, aa+8)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	gw = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	gx = 1000000000
	gy = base.I64_div_u_s(gw, gx)
	*(*int64)(unsafe.Add(a, uint32(e))) = gy
	m2 = gw - gy*gx
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(m2)
bm:
	m.G0 = aa + 16
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if hF != 0 {
		goto a0
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	m4 = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	m5 = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(m3) <= uint64(m4+m5*1000000000) {
		goto w
	}
	goto a4
bl:
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE+40))) = cK
	goto bm
c:
	ff = aH - 1
	if ff != 0 {
		aH = ff
		aI = aI + 8
		Z = Z + 4
		goto a2
	}
	goto bk
bn:
	e8 = c & -1048576
	lc = *(*int32)(unsafe.Add(a, uint32(e8)))
	if lc != 0 {
		goto d
	}
	e9 = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	bt = e8 + int32(uint32(c)>>6)&16380 - 192
	ld = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)))))
	if e9&ld != 0 {
		goto d
	}
	le = 0
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)))))
	lg = int32(int64(lf) | int64(e9))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bt))), uint32(lg))
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if fa&16 != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
d:
	goto c
a5:
	switch base.I32_wrap_i64(gz) - 1 {
	case 0:
		goto bp
	case 1:
		goto bn
	case 2:
		goto bq
	default:
	}
	cL = c & -1048576
	hG = *(*int32)(unsafe.Add(a, uint32(cL)))
	if hG != 0 {
		goto c
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cM = int32(uint32(c) >> 3)
	cN = int32(1) << (uint(cM) % 32)
	cO = cL - -64
	cP = cO + int32(uint32(c)>>6)&16380 - 256
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cP)))))
	if cN&hI != 0 {
		goto c
	}
	if hH != 2 {
		goto br
	}
	aJ = cP
	cU = cN
bs:
	hK = 0
	hL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	hM = hL | cU
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aJ))), uint32(hM))
	if aH == 1 {
		goto N
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = 2
	*(*int32)(unsafe.Add(a, uint32(hN+hO<<(uint(aK)%32)))) = Z + 4
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(hP+hQ<<(uint(aK)%32))+4)) = Y
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hR + aK
	goto N
bp:
	aQ = c & -1048576
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if id != 0 {
		goto c
	}
	de = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	aR = aQ + int32(uint32(c)>>6)&16380 - 192
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	if de&ie != 0 {
		goto c
	}
	aS = 0
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	ih = int32(int64(ig) | int64(de))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aR))), uint32(ih))
	if c == aS {
		ad = aS
		goto Q
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ii != 0 {
		ad = aS
		goto Q
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ij
	ad = l0
Q:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(ik) {
		goto bt
	}
bu:
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+104)) = 0
	goto c
bq:
	aL = c & -1048576
	hS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if hS != hT {
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cV != 1 {
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if hU != 1 {
		goto R
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if int32(1)<<(uint(hV)%32)&140 == 0 {
		goto j
	}
R:
	cX = int32(uint32(c) >> 3)
	cY = int32(1) << (uint(cX) % 32)
	cZ = aL - -64
	aM = cZ + int32(uint32(c)>>6)&16380 - 256
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if cY&hW != 0 {
		goto j
	}
	if cV == 2 {
		goto bv
	}
	c0 = 1
	c1 = cX&131071 + c0
	aN = cZ + int32(uint32(c1)>>3)&32764 - 256
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	c2 = c0 << (uint(c1) % 32)
	if h0&c2 != 0 {
		goto j
	}
	h1 = 0
	h2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	h3 = int32(int64(h2) | int64(c2))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aN))), uint32(h3))
bw:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(h4) < uint32(aO+1) {
		goto bx
	}
	c4 = aO
by:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c5 = 2
	*(*int32)(unsafe.Add(a, uint32(h7+c4<<(uint(c5)%32)))) = c | c5
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h8 + 1
bz:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(c6+2) <= uint32(h9) {
		goto c
	}
	aP = 1
	o = aP << (uint(0-base.I32_clz(c6+aP)) % 32)
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == c7 {
		ab = o
		ac = aP
		goto x
	}
	c8 = 0
	if 1073741823 < uint32(o) {
		goto bA
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	c9 = Fn1064(m, ia, o<<2)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(o) < uint32(da) {
		goto bC
	}
	db = o
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	ab = o
	ac = 1
x:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = ab - dc
	if dd != 0 {
		goto bE
	}
bF:
	if ac != 0 {
		goto c
	}
	goto M
br:
	cQ = 1
	cR = cM&131071 + cQ
	cS = cO + int32(uint32(cR)>>3)&32764 - 256
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cS)))))
	cT = cQ << (uint(cR) % 32)
	if hJ&cT != 0 {
		goto c
	}
	aJ = cS
	cU = cT
	goto bs
j:
	goto bz
bv:
	hX = 0
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	hZ = int32(int64(hY) | int64(cY))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aM))), uint32(hZ))
	goto bw
bG:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto j
bx:
	c3 = 0
	m.StepsLeft = b - 1
	h5 = Fn3528(m, l0+36, int32(1)<<(uint(c3-base.I32_clz(aO))%32))
	a = m.M
	b = m.StepsLeft
	if h5 == c3 {
		goto bG
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c4 = h6
	goto by
bA:
	ab = c7
	ac = c8
	goto x
bB:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = ib
	ac = c8
	goto x
bC:
	db = da
	goto bD
bE:
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, ic+dc<<2, int32(159), dd)
	goto bF
bt:
	il = *(*int32)(unsafe.Add(a, uint32(l0)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+48))
	m.StepsLeft = b - 1
	m.T0[im].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bu
a:
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e0+2) <= uint32(k8) {
		goto c
	}
	bs = 1
	p = bs << (uint(0-base.I32_clz(e0+bs)) % 32)
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == e1 {
		af = p
		ag = bs
		goto y
	}
	e2 = 0
	if 1073741823 < uint32(p) {
		goto bH
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e3 = Fn1064(m, k9, p<<2)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(p) < uint32(e4) {
		goto bJ
	}
	e5 = p
bK:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e5
	af = p
	ag = 1
y:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e7 = af - e6
	if e7 != 0 {
		goto bL
	}
bM:
	if ag == 0 {
		goto M
	}
	goto c
bf:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	goto a
bj:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	eU = int32(uint32(c) >> 3)
	eV = int32(1) << (uint(eU) % 32)
	eW = k - -64
	bq = eW + int32(uint32(c)>>6)&16380 - 256
	k0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	if eV&k0 != 0 {
		goto a
	}
	if kZ == 2 {
		goto bN
	}
	eX = 1
	eY = eU&131071 + eX
	br = eW + int32(uint32(eY)>>3)&32764 - 256
	k4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br)))))
	eZ = eX << (uint(eY) % 32)
	if k4&eZ != 0 {
		goto a
	}
	k5 = 0
	k6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br)))))
	k7 = int32(int64(k6) | int64(eZ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(br))), uint32(k7))
	m.StepsLeft = b - 1
	Fn3558(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
bb:
	m.StepsLeft = b - 1
	Fn3536(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
bi:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	eO = int32(uint32(c) >> 3)
	eP = int32(1) << (uint(eO) % 32)
	eQ = k - -64
	bo = eQ + int32(uint32(c)>>6)&16380 - 256
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	if eP&kP != 0 {
		goto a
	}
	if kO == 2 {
		goto bO
	}
	eR = 1
	eS = eO&131071 + eR
	bp = eQ + int32(uint32(eS)>>3)&32764 - 256
	kT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	eT = eR << (uint(eS) % 32)
	if kT&eT != 0 {
		goto a
	}
	kU = 0
	kV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	kW = int32(int64(kV) | int64(eT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bp))), uint32(kW))
bP:
	if c != 0 {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	goto a
a9:
	if df != 0 {
		goto a
	}
	eN = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	bm = k + int32(uint32(c)>>6)&16380 - 192
	kG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	if eN&kG != 0 {
		goto a
	}
	bn = 0
	kH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	kI = int32(int64(kH) | int64(eN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bm))), uint32(kI))
	if c == bn {
		ae = bn
		goto S
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if kJ != 0 {
		ae = bn
		goto S
	}
	kK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kK
	ae = l0
S:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(kL) {
		goto bS
	}
bT:
	if ae == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+104)) = 0
	goto a
bc:
	bi = c & -1048576
	kp = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if kp != kq {
		goto k
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eC != 1 {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+16)))
	if kr != 1 {
		goto T
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if int32(1)<<(uint(ks)%32)&140 == 0 {
		goto k
	}
T:
	eE = int32(uint32(c) >> 3)
	eF = int32(1) << (uint(eE) % 32)
	eG = bi - -64
	bj = eG + int32(uint32(c)>>6)&16380 - 256
	kt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	if eF&kt != 0 {
		goto k
	}
	if eC == 2 {
		goto bU
	}
	eH = 1
	eI = eE&131071 + eH
	bk = eG + int32(uint32(eI)>>3)&32764 - 256
	kx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	eJ = eH << (uint(eI) % 32)
	if kx&eJ != 0 {
		goto k
	}
	ky = 0
	kz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	kA = int32(int64(kz) | int64(eJ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bk))), uint32(kA))
bV:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(kB) < uint32(bl+1) {
		goto bW
	}
	eL = bl
bX:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eM = 2
	*(*int32)(unsafe.Add(a, uint32(kE+eL<<(uint(eM)%32)))) = c | eM
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kF + 1
bY:
	goto a
ba:
	ev = c & -1048576
	kf = *(*int32)(unsafe.Add(a, uint32(ev)))
	if kf != 0 {
		goto e
	}
	ew = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	bg = ev + int32(uint32(c)>>6)&16380 - 192
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	if ew&kg != 0 {
		goto e
	}
	kh = 0
	ki = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	kj = int32(int64(ki) | int64(ew))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bg))), uint32(kj))
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if ex&16 != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, c)
	a = m.M
	b = m.StepsLeft
e:
	goto a
bd:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dX = int32(uint32(c) >> 3)
	dY = int32(1) << (uint(dX) % 32)
	dZ = k - -64
	a6 = dZ + int32(uint32(c)>>6)&16380 - 256
	jt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	if dY&jt != 0 {
		goto a
	}
	if js == 2 {
		goto b0
	}
	ee = 1
	ef = dX&131071 + ee
	bb = dZ + int32(uint32(ef)>>3)&32764 - 256
	jR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	eg = ee << (uint(ef) % 32)
	if jR&eg != 0 {
		goto a
	}
	jS = 0
	jT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	jU = int32(int64(jT) | int64(eg))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bb))), uint32(jU))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = int32(uint32(F) >> 3)
	ei = int32(1) << (uint(eh) % 32)
	ej = F&-1048576 | 64
	bc = ej + int32(uint32(F)>>6)&16380 - 256
	jW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	if ei&jW != 0 {
		goto z
	}
	if jV == 2 {
		goto b1
	}
	ek = 1
	el = eh&131071 + ek
	bd = ej + int32(uint32(el)>>3)&32764 - 256
	j0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)))))
	em = ek << (uint(el) % 32)
	if j0&em != 0 {
		goto z
	}
	j1 = 0
	j2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)))))
	j3 = int32(int64(j2) | int64(em))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bd))), uint32(j3))
b2:
	j4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	en = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if en != 0 {
		goto b3
	}
b4:
	eo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(eo) < 2 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, eo)
	a = m.M
	b = m.StepsLeft
z:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j5&16 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto n
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ep = int32(uint32(G) >> 3)
	eq = int32(1) << (uint(ep) % 32)
	er = G&-1048576 | 64
	be = er + int32(uint32(G)>>6)&16380 - 256
	j7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	if eq&j7 != 0 {
		goto n
	}
	if j6 == 2 {
		goto b5
	}
	es = 1
	et = ep&131071 + es
	bf = er + int32(uint32(et)>>3)&32764 - 256
	kb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	eu = es << (uint(et) % 32)
	if kb&eu != 0 {
		goto n
	}
	kc = 0
	kd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	ke = int32(int64(kd) | int64(eu))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bf))), uint32(ke))
b6:
	m.StepsLeft = b - 1
	Fn3558(m, l0, G)
	a = m.M
	b = m.StepsLeft
n:
	goto a
bg:
	m.StepsLeft = b - 1
	Fn11147(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	dN = c & -1048576
	jd = *(*int32)(unsafe.Add(a, uint32(dN)))
	if jd != 0 {
		goto o
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dO = int32(uint32(c) >> 3)
	dP = int32(1) << (uint(dO) % 32)
	dQ = dN - -64
	a3 = dQ + int32(uint32(c)>>6)&16380 - 256
	jf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)))))
	if dP&jf != 0 {
		goto o
	}
	if je == 2 {
		goto b7
	}
	dR = 1
	dS = dO&131071 + dR
	a4 = dQ + int32(uint32(dS)>>3)&32764 - 256
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	dT = dR << (uint(dS) % 32)
	if jj&dT != 0 {
		goto o
	}
	jk = 0
	jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	jm = int32(int64(jl) | int64(dT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a4))), uint32(jm))
b8:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(jn) < uint32(a5+1) {
		goto b9
	}
	dV = a5
ca:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(jq+dV<<2))) = c | dW
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = jr + dW
cb:
	goto a
bh:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dH = int32(uint32(c) >> 3)
	dI = int32(1) << (uint(dH) % 32)
	dJ = k - -64
	a1 = dJ + int32(uint32(c)>>6)&16380 - 256
	i5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	if dI&i5 != 0 {
		goto a
	}
	if i4 == 2 {
		goto cc
	}
	dK = 1
	dL = dH&131071 + dK
	a2 = dJ + int32(uint32(dL)>>3)&32764 - 256
	i9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	dM = dK << (uint(dL) % 32)
	if i9&dM != 0 {
		goto a
	}
	ja = 0
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	jc = int32(int64(jb) | int64(dM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a2))), uint32(jc))
	m.StepsLeft = b - 1
	Fn3556(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
be:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dh = int32(uint32(c) >> 3)
	di = int32(1) << (uint(dh) % 32)
	dj = k - -64
	aT = dj + int32(uint32(c)>>6)&16380 - 256
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)))))
	if di&ir != 0 {
		goto a
	}
	if iq == 2 {
		goto cd
	}
	dk = 1
	dl = dh&131071 + dk
	aU = dj + int32(uint32(dl)>>3)&32764 - 256
	iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	dm = dk << (uint(dl) % 32)
	if iv&dm != 0 {
		goto a
	}
	iw = 0
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	iy = int32(int64(ix) | int64(dm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aU))), uint32(iy))
ce:
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if w != 0 {
		goto cf
	}
cg:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) < 2 {
		goto a
	}
	dx = x & -1048576
	iP = *(*int32)(unsafe.Add(a, uint32(dx)))
	if iP != 0 {
		goto p
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dy = int32(uint32(x) >> 3)
	dz = int32(1) << (uint(dy) % 32)
	dA = dx - -64
	aY = dA + int32(uint32(x)>>6)&16380 - 256
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	if dz&iR != 0 {
		goto p
	}
	if iQ == 2 {
		goto ch
	}
	dB = 1
	dC = dy&131071 + dB
	aZ = dA + int32(uint32(dC)>>3)&32764 - 256
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)))))
	dD = dB << (uint(dC) % 32)
	if iV&dD != 0 {
		goto p
	}
	iW = 0
	iX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)))))
	iY = int32(int64(iX) | int64(dD))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aZ))), uint32(iY))
ci:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(iZ) < uint32(a0+1) {
		goto cj
	}
	dF = a0
ck:
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(i2+dF<<2))) = x | dG
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i3 + dG
cl:
	goto a
a6:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	io = *(*int32)(unsafe.Add(a, uint32(in<<2)+uint32(_consts[14])))
	dg = io
	goto a7
cd:
	is = 0
	it = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT)))))
	iu = int32(int64(it) | int64(di))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aT))), uint32(iu))
	goto ce
cf:
	dn = w & -1048576
	iA = *(*int32)(unsafe.Add(a, uint32(dn)))
	if iA != 0 {
		goto q
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	do = int32(uint32(w) >> 3)
	dp = int32(1) << (uint(do) % 32)
	dq = dn - -64
	aV = dq + int32(uint32(w)>>6)&16380 - 256
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	if dp&iC != 0 {
		goto q
	}
	if iB == 2 {
		goto cm
	}
	dr = 1
	ds = do&131071 + dr
	aW = dq + int32(uint32(ds)>>3)&32764 - 256
	iG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	dt = dr << (uint(ds) % 32)
	if iG&dt != 0 {
		goto q
	}
	iH = 0
	iI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	iJ = int32(int64(iI) | int64(dt))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aW))), uint32(iJ))
cn:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(iK) < uint32(aX+1) {
		goto co
	}
	dv = aX
cp:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(iN+dv<<2))) = w | dw
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iO + dw
cq:
	goto cg
q:
	goto cq
cm:
	iD = 0
	iE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	iF = int32(int64(iE) | int64(dp))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aV))), uint32(iF))
	goto cn
cr:
	m.StepsLeft = b - 1
	Fn3529(m, l0, w)
	a = m.M
	b = m.StepsLeft
	goto q
co:
	du = 0
	m.StepsLeft = b - 1
	iL = Fn3528(m, l0+36, int32(1)<<(uint(du-base.I32_clz(aX))%32))
	a = m.M
	b = m.StepsLeft
	if iL == du {
		goto cr
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dv = iM
	goto cp
p:
	goto cl
ch:
	iS = 0
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	iU = int32(int64(iT) | int64(dz))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aY))), uint32(iU))
	goto ci
cs:
	m.StepsLeft = b - 1
	Fn3529(m, l0, x)
	a = m.M
	b = m.StepsLeft
	goto p
cj:
	dE = 0
	m.StepsLeft = b - 1
	i0 = Fn3528(m, l0+36, int32(1)<<(uint(dE-base.I32_clz(a0))%32))
	a = m.M
	b = m.StepsLeft
	if i0 == dE {
		goto cs
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dF = i1
	goto ck
cc:
	i6 = 0
	i7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	i8 = int32(int64(i7) | int64(dI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a1))), uint32(i8))
	m.StepsLeft = b - 1
	Fn3556(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	goto cb
b7:
	jg = 0
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)))))
	ji = int32(int64(jh) | int64(dP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a3))), uint32(ji))
	goto b8
ct:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto o
b9:
	dU = 0
	m.StepsLeft = b - 1
	jo = Fn3528(m, l0+36, int32(1)<<(uint(dU-base.I32_clz(a5))%32))
	a = m.M
	b = m.StepsLeft
	if jo == dU {
		goto ct
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dV = jp
	goto ca
b0:
	ju = 0
	jv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	jw = int32(int64(jv) | int64(dY))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a6))), uint32(jw))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = int32(uint32(D) >> 3)
	d1 = int32(1) << (uint(d0) % 32)
	d2 = D&-1048576 | 64
	a7 = d2 + int32(uint32(D)>>6)&16380 - 256
	jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	if d1&jy != 0 {
		goto A
	}
	if jx == 2 {
		goto cu
	}
	d3 = 1
	d4 = d0&131071 + d3
	a8 = d2 + int32(uint32(d4)>>3)&32764 - 256
	jC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	d5 = d3 << (uint(d4) % 32)
	if jC&d5 != 0 {
		goto A
	}
	jD = 0
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	jF = int32(int64(jE) | int64(d5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8))), uint32(jF))
cv:
	jG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if d6 != 0 {
		goto cw
	}
cx:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(d7) < 2 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, d7)
	a = m.M
	b = m.StepsLeft
A:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if jH&16 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E == 0 {
		goto r
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	d8 = int32(uint32(E) >> 3)
	d9 = int32(1) << (uint(d8) % 32)
	ea = E&-1048576 | 64
	a9 = ea + int32(uint32(E)>>6)&16380 - 256
	jJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	if d9&jJ != 0 {
		goto r
	}
	if jI == 2 {
		goto cy
	}
	eb = 1
	ec = d8&131071 + eb
	ba = ea + int32(uint32(ec)>>3)&32764 - 256
	jN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	ed = eb << (uint(ec) % 32)
	if jN&ed != 0 {
		goto r
	}
	jO = 0
	jP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	jQ = int32(int64(jP) | int64(ed))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ba))), uint32(jQ))
cz:
	m.StepsLeft = b - 1
	Fn3558(m, l0, E)
	a = m.M
	b = m.StepsLeft
r:
	goto a
cu:
	jz = 0
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	jB = int32(int64(jA) | int64(d1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a7))), uint32(jB))
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3530(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	jK = 0
	jL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	jM = int32(int64(jL) | int64(d9))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a9))), uint32(jM))
	goto cz
b1:
	jX = 0
	jY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	jZ = int32(int64(jY) | int64(ei))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bc))), uint32(jZ))
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3530(m, l0, en)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	j8 = 0
	j9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	ka = int32(int64(j9) | int64(eq))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be))), uint32(ka))
	goto b6
bZ:
	if ex&32 == 0 {
		goto e
	}
	ey = c
cA:
	am++
	if am&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	if ez&16 == 0 {
		goto e
	}
	eA = H & -1048576
	kk = *(*int32)(unsafe.Add(a, uint32(eA)))
	if kk != 0 {
		goto e
	}
	eB = int32(1) << (uint(int32(uint32(H)>>3)) % 32)
	bh = eA + int32(uint32(H)>>6)&16380 - 192
	kl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)))))
	if eB&kl != 0 {
		goto e
	}
	km = 0
	kn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)))))
	ko = int32(int64(kn) | int64(eB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bh))), uint32(ko))
	if ez&32 != 0 {
		ey = H
		goto cA
	}
	goto e
k:
	goto bY
bU:
	ku = 0
	kv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	kw = int32(int64(kv) | int64(eF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bj))), uint32(kw))
	goto bV
cB:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto k
bW:
	eK = 0
	m.StepsLeft = b - 1
	kC = Fn3528(m, l0+36, int32(1)<<(uint(eK-base.I32_clz(bl))%32))
	a = m.M
	b = m.StepsLeft
	if kC == eK {
		goto cB
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eL = kD
	goto bX
bS:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+48))
	m.StepsLeft = b - 1
	m.T0[kN].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bT
bO:
	kQ = 0
	kR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	kS = int32(int64(kR) | int64(eP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bo))), uint32(kS))
	goto bP
cC:
	kY = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kY
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto a
bQ:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if kX == 0 {
		goto cC
	}
	goto bR
bN:
	k1 = 0
	k2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	k3 = int32(int64(k2) | int64(eV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bq))), uint32(k3))
	m.StepsLeft = b - 1
	Fn3558(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
bH:
	af = e1
	ag = e2
	goto y
bI:
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = la
	ag = e2
	goto y
bJ:
	e5 = e4
	goto bK
bL:
	lb = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, lb+e6<<2, int32(159), e7)
	goto bM
bo:
	if fa&32 == 0 {
		goto d
	}
	fb = c
cD:
	am++
	if am&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(I)))
	if fc&16 == 0 {
		goto d
	}
	fd = I & -1048576
	lh = *(*int32)(unsafe.Add(a, uint32(fd)))
	if lh != 0 {
		goto d
	}
	fe = int32(1) << (uint(int32(uint32(I)>>3)) % 32)
	bu = fd + int32(uint32(I)>>6)&16380 - 192
	li = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)))))
	if fe&li != 0 {
		goto d
	}
	lj = 0
	lk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)))))
	ll = int32(int64(lk) | int64(fe))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bu))), uint32(ll))
	if fc&32 != 0 {
		fb = I
		goto cD
	}
	goto d
ag:
	lo = 0
	lp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)))))
	lq = int32(int64(lp) | int64(fh))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bv))), uint32(lq))
	goto ah
ai:
	lx = 0
	ly = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	lz = int32(int64(ly) | int64(fn))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bx))), uint32(lz))
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3530(m, l0, fs)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	lI = 0
	lJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	lK = int32(int64(lJ) | int64(fv))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bz))), uint32(lK))
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[fB].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	goto t
ap:
	f = 1
	goto b
F:
	l6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = l6 - 16
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fR = 48
	if bH&fR == fR {
		goto cE
	}
	ak = int32(uint32(bH)>>11) & 1023
cF:
	fS = int32(uint32(bH)>>6) & 31
	fT = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	m6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if m6 != 1 {
		goto cG
	}
cH:
	bJ = N - 16
	f3 = base.B2i32(N == 25516576)
	if f3|base.B2i32(N == 25516600) != 0 {
		goto U
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if f4&1 != 0 {
		goto U
	}
	j = bJ - int32(uint32(f4)>>18)&16376
	mn = m.G0
	v = mn - 16
	m.G0 = v
	if j&1048575 == 0 {
		goto cI
	}
	bK = j & -1048576
	mw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK|int32(uint32(j)>>17)&4)+192))))
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)+152))))
	if int32(uint32(mw)>>(uint(int32(uint32(j)>>14))%32))&1 != 0 {
		goto cJ
	}
	if f9 != 0 {
		goto f
	}
	gc = int32(1) << (uint(int32(uint32(j)>>12)) % 32)
	gd = bK + int32(uint32(j)>>15)&28
	mz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gd)+20))))
	if gc&mz != 0 {
		goto f
	}
	mA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gd+20))), base.Ui32(gc)))
f:
	m.G0 = v + 16
U:
	if f3|base.B2i32(N == 25516600) != 0 {
		goto V
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gf = 0
	if ak == gf {
		goto cK
	}
	if ge == 0 {
		goto V
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bL = 2
	*(*int32)(unsafe.Add(a, uint32(mC+mD<<(uint(bL)%32)))) = 1
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(mE+mF<<(uint(bL)%32))+4)) = g
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mG + bL
V:
	gg = g + 16
	gh = 2
	gi = 0
	if uint32(ak) <= uint32(fS) {
		goto cL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bM = 2
	*(*int32)(unsafe.Add(a, uint32(mH+mI<<(uint(bM)%32)))) = 3
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(mJ+mK<<(uint(bM)%32))+4)) = g
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mL + bM
	bO = fS
	bP = gg
	bQ = gi
	bR = gh
	goto v
aq:
	ah = fD
	ai = fE
	goto u
ar:
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = lX
	ai = fE
	goto u
as:
	fH = fG
	goto at
au:
	lY = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, lY+fI<<2, int32(159), fJ)
	goto av
cM:
	f = bC
	goto b
cN:
	l5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l5+40))) = fQ
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	L = g & -4096
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bE&2 == 0 {
		goto cO
	}
	bF = bE
cP:
	l2 = base.B2i32(bD == 2)
	if bD == 2 {
		goto cQ
	}
	bG = 8
cR:
	if bF&bG == 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	fQ = Fn1046(m, fK)
	a = m.M
	b = m.StepsLeft
	if fQ != 0 {
		goto cN
	}
	goto cM
cO:
	fM = *(*int32)(unsafe.Add(a, uint32(aj)+3456))
	fN = bE | 2
	if fM != 0 {
		goto cU
	}
	fO = fN
cV:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(aj)+3456)) = L
	lZ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bF = lZ
	goto cP
cU:
	fO = int32(uint32(fM)>>8)&16777200 | fN&15
	goto cV
cQ:
	bG = 4
	goto cR
cS:
	if bD == 2 {
		goto cW
	}
	fP = -9
cX:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bF&fP | bG
	l3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+3460)) = uint8(l3)
	goto cT
cW:
	fP = -5
	goto cX
cE:
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = l7
	goto cF
cG:
	l8 = m.G0
	u = l8 - 16
	m.G0 = u
	if i&1048575 == 0 {
		goto cY
	}
	bI = i & -1048576
	mh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI|int32(uint32(i)>>17)&4)+192))))
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)+152))))
	if int32(uint32(mh)>>(uint(int32(uint32(i)>>14))%32))&1 != 0 {
		goto cZ
	}
	if fY != 0 {
		goto g
	}
	f1 = int32(1) << (uint(int32(uint32(i)>>12)) % 32)
	f2 = bI + int32(uint32(i)>>15)&28
	mk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2)+20))))
	if f1&mk != 0 {
		goto g
	}
	ml = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f2+20))), base.Ui32(f1)))
g:
	m.G0 = u + 16
	goto cH
c0:
	mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(mm+40))) = fV
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(fU)
	l9 = *(*int32)(unsafe.Add(a, uint32(fT+996)+8))
	m.StepsLeft = b - 1
	y = Fn3405(m, l9+6328, i, u+8)
	a = m.M
	b = m.StepsLeft
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if ma != 0 {
		goto c1
	}
c2:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	if mc != 0 {
		goto g
	}
	md = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y&-1048576)+152))))
	if md != 0 {
		goto W
	}
	fW = int32(1) << (uint(int32(uint32(y)>>4)) % 32)
	fX = y&-16384 | int32(uint32(y)>>7)&124
	me = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fX)))))
	if fW&me != 0 {
		goto W
	}
	mf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fX))), base.Ui32(fW)))
W:
	mg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(y)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto g
c1:
	mb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	fV = Fn1046(m, mb)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		goto c0
	}
	goto c2
cZ:
	if fY != 0 {
		goto g
	}
	fZ = int32(1) << (uint(int32(uint32(i)>>4)) % 32)
	f0 = i&-16384 | int32(uint32(i)>>7)&124
	mi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f0)))))
	if fZ&mi != 0 {
		goto g
	}
	mj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f0))), base.Ui32(fZ)))
	goto g
c3:
	mB = m.G1
	*(*int32)(unsafe.Add(a, uint32(mB+40))) = f6
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(f5)
	mo = *(*int32)(unsafe.Add(a, uint32(fT+996)+8))
	m.StepsLeft = b - 1
	z = Fn3405(m, mo+6328, j, v+8)
	a = m.M
	b = m.StepsLeft
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if mp != 0 {
		goto c4
	}
c5:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(z)+21)))
	if mr != 0 {
		goto f
	}
	ms = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z&-1048576)+152))))
	if ms != 0 {
		goto X
	}
	f7 = int32(1) << (uint(int32(uint32(z)>>4)) % 32)
	f8 = z&-16384 | int32(uint32(z)>>7)&124
	mt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f8)))))
	if f7&mt != 0 {
		goto X
	}
	mu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f8))), base.Ui32(f7)))
X:
	mv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto f
c4:
	mq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	f6 = Fn1046(m, mq)
	a = m.M
	b = m.StepsLeft
	if f6 != 0 {
		goto c3
	}
	goto c5
cJ:
	if f9 != 0 {
		goto f
	}
	ga = int32(1) << (uint(int32(uint32(j)>>4)) % 32)
	gb = j&-16384 | int32(uint32(j)>>7)&124
	mx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gb)))))
	if ga&mx != 0 {
		goto f
	}
	my = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gb))), base.Ui32(ga)))
	goto f
cK:
	bO = ge
	bP = N
	bQ = gf
	bR = 1
	goto v
cL:
	bO = ak
	bP = gg
	bQ = gi
	bR = gh
	goto v
c6:
	f = 1
	goto b
c7:
	mV = m.G1
	*(*int32)(unsafe.Add(a, uint32(mV+40))) = gq
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	O = Y & -4096
	bT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bT&2 == 0 {
		goto c8
	}
	bU = bT
c9:
	mS = base.B2i32(bS == 2)
	if bS == 2 {
		goto da
	}
	bV = 8
db:
	if bU&bV == 0 {
		goto dc
	}
dd:
	m.StepsLeft = b - 1
	gq = Fn1046(m, gj)
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto c7
	}
	goto c6
c8:
	gl = *(*int32)(unsafe.Add(a, uint32(al)+3456))
	gm = bT | 2
	if gl != 0 {
		goto de
	}
	gn = gm
df:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(al)+3456)) = O
	mR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bU = mR
	goto c9
de:
	gn = int32(uint32(gl)>>8)&16777200 | gm&15
	goto df
da:
	bV = 4
	goto db
dc:
	if bS == 2 {
		goto dg
	}
	gp = -9
dh:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bU&gp | bV
	mT = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+3460)) = uint8(mT)
	goto dd
dg:
	gp = -5
	goto dh
}
func Fn4962(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jF, jG, c, fW, jH, a2, E, fX, jI, jJ, dS, jK, jL, jM, jN, jO int32
	var a3, fY, jP, a4, F, fZ, jQ, jR, dT, jS, jT, jU, jV, jW, a5, f0 int32
	var jX, a6, G, f1, jY, jZ, dU, j0, j1, j2, j3, j4, a7, f2, j5, a8 int32
	var H, f3, j6, j7, dV, j8, j9, ka, kb, kc, a9, f4, kd, ba, I, f5 int32
	var ke, kf, dW, kg, kh, ki, kj, kk, bb, f6, kl, bc, J, f7, km, kn int32
	var dX, ko, kp, kq, kr, ks, bd, f8, kt, be, K, f9, ku, kv, dY, kw int32
	var kx, ky, kz, kA, bf, ga, kB, bg, L, gb, kC, kD, dZ, kE, kF, kG int32
	var kH, kI, bh, gc, kJ, bi, N, gd, kK, kL, d0, kM, kN, kO, kP, kQ int32
	var bj, ge, kR, bk, O, gf, kS, kT, d1, kU, kV, kW, kX, kY, bl, gg int32
	var kZ, bm, P, gh, k0, k1, d2, k2, k3, k4, k5, k6, bn, gi, k7, bo int32
	var Q, gj, k8, k9, d3, la, lb, lc, ld, le, bp, gk, lf, bq, R, gl int32
	var lg, lh, d4, li, lj, lk, ll, lm, br, gm, ln, bs, S, gn, lo, lp int32
	var d5, lq, lr, ls, lt, lu, bt, gp, lv, bu, T, gq, lw, lx, d6, ly int32
	var lz, lA, lB, lC, bv, gr, lD, bw, U, gs, lE, lF, d7, lG, lH, lI int32
	var lJ, lK, bx, gt, lL, by, V, gu, lM, lN, d8, lO, lP, lQ, lR, lS int32
	var bz, gv, lT, bA, W, gw, lU, lV, d9, lW, lX, lY, lZ, l1, bB, gx int32
	var l2, bC, X, gy, l3, l4, ea, l5, l6, l7, l8, l9, bD, gz, ma, bE int32
	var Y, gA, mb, mc, eb, md, me, mf, mg, mh, bF, gB, mi, bG, Z, gC int32
	var mj, mk, ec, ml, mm, mn, mo, mp, bH, gD, mq, bI, aa, gE, mr, ms int32
	var ed, mt, mu, mv, mw, mx, bJ, gF, my, bK, ab, gG, mz, mA, ee, mB int32
	var mC, mD, mE, mF, bL, gH, mG, bM, ac, gI, mH, mI, ef, mJ, mK, mL int32
	var mM, mN, bN, gJ, mO, gK, mP, bO, ad, gL, mQ, mR, eg, mS, mT, mU int32
	var mV, mW, bP, gM, mX, bQ, ae, gN, mY, mZ, eh, m0, m1, m2, m3, m4 int32
	var bR, gO, m5, bS, af, gP, m6, m7, ei, m8, m9, na, nb, nc, bT, gQ int32
	var nd, bU, ag, gR, ne, nf, ej, ng, nh, ni, nj, nk, bV, gS, nl, bW int32
	var ah, gT, nm, nn, ek, no, np, nq, nr, ns, bX, gU, nt, bY, ai, gV int32
	var nu, nv, el, nw, nx, ny, nz, nA, bZ, gW, nB, b0, aj, gX, nC, nD int32
	var em, nE, nF, nG, nH, nI, b1, gY, nJ, b2, ak, gZ, nK, nL, en, nM int32
	var nN, nO, nP, nQ, b3, g0, nR, b4, al, g1, nS, nT, eo, nU, nV, nW int32
	var nX, nY, b5, g2, nZ, b6, am, g3, n0, n1, ep, n2, n3, n4, n5, n6 int32
	var b7, g4, n7, b8, an, g5, n8, n9, eq, oa, ob, oc, od, oe, b9, g6 int32
	var of, ca, ao, g7, og, oh, er, oi, oj, ok, ol, om, cb, g8, on, cc int32
	var ap, g9, oo, op, es, oq, or, os, ot, ou, cd, ha, ce, hb, ov, d int32
	var ow, ox, oy, oz, oA, oB, hc, oC, hd, et, oD, eu, cf, he, oE, e int32
	var oF, oG, oH, oI, oJ, oK, hf, oL, hg, ev, oM, ew, cg, hh, oN, f int32
	var oO, oP, oQ, oR, oS, oT, hi, oU, hj, ex, oV, ey, ch, hk, oW, g int32
	var oX, oY, oZ, o0, o1, o2, hl, o3, hm, ez, o4, eA, hn, o5, ci, aq int32
	var ho, o6, o7, eB, o8, o9, pa, pb, pc, cj, ck, hp, pd, h, pe, pf int32
	var pg, ph, pi, pj, hq, pk, hr, eC, pl, eD, cl, hs, pm, i, pn, po int32
	var pp, pq, pr, ps, ht, pt, hu, eE, pu, eF, cm, hv, pv, j, pw, px int32
	var py, pz, pA, pB, hw, pC, hx, eG, pD, eH, hy, cn, hz, pE, k, pF int32
	var pG, pH, pI, pJ, pK, hA, pL, hB, eI, pM, eJ, co, hC, pN, l, pO int32
	var pP, pQ, pR, pS, pT, hD, pU, hE, eK, pV, eL, cp, hF, pW, n, pX int32
	var pY, pZ, p0, p1, p2, hG, p3, hH, eM, p4, eN, hI, p5, cq, ar, hJ int32
	var p6, p7, eO, p8, p9, qa, qb, qc, cr, cs, hK, qd, o, qe, qf, qg int32
	var qh, qi, qj, hL, qk, hM, eP, ql, eQ, ct, hN, qm, p, qn, qo, qp int32
	var qq, qr, qs, hO, qt, hP, eR, qu, eS, cu, hQ, qv, q, qw, qx, qy int32
	var qz, qA, qB, hR, qC, hS, eT, qD, eU, cv, hT, qE, r, qF, qG, qH int32
	var qI, qJ, qK, hU, qL, hV, eV, qM, eW, cw, hW, qN, s, qO, qP, qQ int32
	var qR, qS, qT, hX, qU, hY, eX, qV, eY, cx, hZ, qW, t, qX, qY, qZ int32
	var q0, q1, q2, h0, q3, h1, eZ, q4, e0, cy, h2, q5, u, q6, q7, q8 int32
	var q9, ra, rb, h3, rc, h4, e1, rd, e2, cz, h5, re, v, rf, rg, rh int32
	var ri, rj, rk, h6, rl, h7, e3, rm, e4, cA, h8, rn, w, ro, rp, rq int32
	var rr, rs, rt, h9, ru, ia, e5, rv, e6, cB, ib, rw, x, rx, ry, rz int32
	var rA, rB, rC, ic, rD, id, e7, rE, e8, cC, ie, rF, y, rG, rH, rI int32
	var rJ, rK, rL, ig, rM, ih, e9, rN, fa, cD, ii, rO, z, rP, rQ, rR int32
	var rS, rT, rU, ij, rV, ik, fb, rW, fc, cE, il, rX, A, rY, rZ, r0 int32
	var r1, r2, r3, im, r4, in, fd, r5, fe, cF, io, r6, B, r7, r8, r9 int32
	var sa, sb, sc, ip, sd, iq, ff, se, fg, ir, sf, cG, as, is, sg, sh int32
	var fh, si, sj, sk, sl, sm, cH, it, sn, cI, at, iu, so, sp, fi, sq int32
	var sr, ss, st, su, cJ, iv, sv, cK, au, iw, sw, sx, fj, sy, sz, sA int32
	var sB, sC, cL, ix, sD, cM, av, iy, sE, sF, fk, sG, sH, sI, sJ, sK int32
	var cN, iz, sL, cO, aw, iA, sM, sN, fl, sO, sP, sQ, sR, sS, cP, iB int32
	var sT, cQ, ax, iC, sU, sV, fm, sW, sX, sY, sZ, s0, cR, iD, s1, cS int32
	var ay, iE, s2, s3, fn, s4, s5, s6, s7, s8, cT, iF, s9, cU, az, iG int32
	var ta, tb, fo, tc, td, te, tf, tg, cV, iH, th, cW, aA, iI, ti, tj int32
	var fp, tk, tl, tm, tn, to, cX, cY, iJ, tp, C, tq, tr, ts, tt, tu int32
	var tv, fq, iK, tw, fr, tx, fs, cZ, iL, ty, D, tz, tA, tB, tC, tD int32
	var tE, tF, iM, ft, tG, fu, iN, tH, c0, aB, iO, tI, tJ, fv, tK, tL int32
	var tM, tN, tO, c1, iP, tP, c2, aC, iQ, tQ, tR, fw, tS, tT, tU, tV int32
	var tW, c3, iR, tX, c4, aD, iS, tY, tZ, fx, t0, t1, t2, t3, t4, c5 int32
	var iT, t5, c6, aE, iU, t6, t7, fy, t8, t9, ua, ub, uc, c7, iV, ud int32
	var c8, aF, iW, ue, uf, fz, ug, uh, ui, uj, uk, c9, iX, ul, da, aG int32
	var iY, um, un, fA, uo, up, uq, ur, us, db, iZ, ut, dc, aH, i0, uu int32
	var uv, fB, uw, ux, uy, uz, uA, dd, i1, uB, de, aI, i2, uC, uD, fC int32
	var uE, uF, uG, uH, uI, df, i3, uJ, dg, aJ, i4, uK, uL, fD, uM, uN int32
	var uO, uP, uQ, dh, i5, uR, di, aK, i6, uS, uT, fE, uU, uV, uW, uX int32
	var uY, dj, i7, uZ, dk, aL, i8, u0, u1, fF, u2, u3, u4, u5, u6, dl int32
	var i9, u7, dm, aM, ja, u8, u9, fG, va, vb, vc, vd, ve, dn, jb, vf int32
	var do, aN, jc, vg, vh, fH, vi, vj, vk, vl, vm, dp, jd, vn, dq, aO int32
	var je, vo, vp, fI, vq, vr, vs, vt, vu, dr, jf, vv, ds, aP, jg, vw int32
	var vx, fJ, vy, vz, vA, vB, vC, dt, jh, vD, du, aQ, ji, vE, vF, fK int32
	var vG, vH, vI, vJ, vK, dv, jj, vL, dw, aR, jk, vM, vN, fL, vO, vP int32
	var vQ, vR, vS, dx, jl, vT, dy, aS, jm, vU, vV, fM, vW, vX, vY, vZ int32
	var v0, dz, jn, v1, dA, aT, jo, v2, v3, fN, v4, v5, v6, v7, v8, dB int32
	var jp, v9, dC, aU, jq, wa, wb, fO, wc, wd, we, wf, wg, dD, jr, wh int32
	var dE, aV, js, wi, wj, fP, wk, wl, wm, wn, wo, dF, jt, wp, dG, aW int32
	var ju, wq, wr, fQ, ws, wt, wu, wv, ww, dH, jv, wx, dI, aX, jw, wy int32
	var wz, fR, wA, wB, wC, wD, wE, dJ, jx, wF, dK, aY, jy, wG, wH, fS int32
	var wI, wJ, wK, wL, wM, dL, jz, wN, dM, aZ, jA, wO, wP, fT, wQ, wR int32
	var wS, wT, wU, dN, jB, wV, dO, a0, jC, wW, wX, fU, wY, wZ, w0, w1 int32
	var w2, dP, jD, w3, dQ, a1, jE, w4, w5, fV, w6, w7, w8, w9, xa, dR int32
	var xb, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq int64
	var xr, xs, xt, xu, xv, xw, xx, xy, xz, xA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oD, oM, oV, o4, pl, pu, pD, pM, pV, p4, ql, qu, qD, qM, qV, q4
	_, _, _, _, _, _, _, _, _, _ = rd, rm, rv, rE, rN, rW, r5, se, tx, tG
	jF = 0
	jG = m.G0
	c = jG - 416
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(jF)
	fW = 8397645
	jH = m.G0
	a2 = jH - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	E = Fn926(m, fW)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto ca
	}
cb:
	a3 = 1
a:
	m.G0 = a2 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a3)
	fY = 8442860
	jP = m.G0
	a4 = jP - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	F = Fn926(m, fY)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto cc
	}
cd:
	a5 = 0
b:
	m.G0 = a4 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a5)
	f0 = 8537629
	jX = m.G0
	a6 = jX - 16
	m.G0 = a6
	m.StepsLeft = b - 1
	G = Fn926(m, f0)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto ce
	}
cf:
	a7 = 0
c:
	m.G0 = a6 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a7)
	f2 = 8442825
	j5 = m.G0
	a8 = j5 - 16
	m.G0 = a8
	m.StepsLeft = b - 1
	H = Fn926(m, f2)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto cg
	}
ch:
	a9 = 0
d:
	m.G0 = a8 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(a9)
	f4 = 8469472
	kd = m.G0
	ba = kd - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	I = Fn926(m, f4)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto ci
	}
cj:
	bb = 0
e:
	m.G0 = ba + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bb)
	f6 = 8494948
	kl = m.G0
	bc = kl - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	J = Fn926(m, f6)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto ck
	}
cl:
	bd = 0
f:
	m.G0 = bc + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bd)
	f8 = 8478509
	kt = m.G0
	be = kt - 16
	m.G0 = be
	m.StepsLeft = b - 1
	K = Fn926(m, f8)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto cm
	}
cn:
	bf = 0
g:
	m.G0 = be + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bf)
	ga = 8494774
	kB = m.G0
	bg = kB - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	L = Fn926(m, ga)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto co
	}
cp:
	bh = 0
h:
	m.G0 = bg + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(bh)
	gc = 8448042
	kJ = m.G0
	bi = kJ - 16
	m.G0 = bi
	m.StepsLeft = b - 1
	N = Fn926(m, gc)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto cq
	}
cr:
	bj = 0
i:
	m.G0 = bi + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bj)
	ge = 8494670
	kR = m.G0
	bk = kR - 16
	m.G0 = bk
	m.StepsLeft = b - 1
	O = Fn926(m, ge)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto cs
	}
ct:
	bl = 0
j:
	m.G0 = bk + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(bl)
	gg = 8430848
	kZ = m.G0
	bm = kZ - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	P = Fn926(m, gg)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto cu
	}
cv:
	bn = 0
k:
	m.G0 = bm + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(bn)
	gi = 8442890
	k7 = m.G0
	bo = k7 - 16
	m.G0 = bo
	m.StepsLeft = b - 1
	Q = Fn926(m, gi)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto cw
	}
cx:
	bp = 0
l:
	m.G0 = bo + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(bp)
	gk = 8441356
	lf = m.G0
	bq = lf - 16
	m.G0 = bq
	m.StepsLeft = b - 1
	R = Fn926(m, gk)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto cy
	}
cz:
	br = 0
m:
	m.G0 = bq + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(br)
	gm = 8414133
	ln = m.G0
	bs = ln - 16
	m.G0 = bs
	m.StepsLeft = b - 1
	S = Fn926(m, gm)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto cA
	}
cB:
	bt = 0
n:
	m.G0 = bs + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bt)
	gp = 8550145
	lv = m.G0
	bu = lv - 16
	m.G0 = bu
	m.StepsLeft = b - 1
	T = Fn926(m, gp)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto cC
	}
cD:
	bv = 0
o:
	m.G0 = bu + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bv)
	gr = 8495709
	lD = m.G0
	bw = lD - 16
	m.G0 = bw
	m.StepsLeft = b - 1
	U = Fn926(m, gr)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto cE
	}
cF:
	bx = 0
p:
	m.G0 = bw + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(bx)
	gt = 8445288
	lL = m.G0
	by = lL - 16
	m.G0 = by
	m.StepsLeft = b - 1
	V = Fn926(m, gt)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto cG
	}
cH:
	bz = 0
q:
	m.G0 = by + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bz)
	gv = 8448118
	lT = m.G0
	bA = lT - 16
	m.G0 = bA
	m.StepsLeft = b - 1
	W = Fn926(m, gv)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto cI
	}
cJ:
	bB = 0
r:
	m.G0 = bA + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(bB)
	gx = 8436103
	l2 = m.G0
	bC = l2 - 16
	m.G0 = bC
	m.StepsLeft = b - 1
	X = Fn926(m, gx)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto cK
	}
cL:
	bD = 0
s:
	m.G0 = bC + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bD)
	gz = 8485270
	ma = m.G0
	bE = ma - 16
	m.G0 = bE
	m.StepsLeft = b - 1
	Y = Fn926(m, gz)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto cM
	}
cN:
	bF = 0
t:
	m.G0 = bE + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(bF)
	gB = 8459070
	mi = m.G0
	bG = mi - 16
	m.G0 = bG
	m.StepsLeft = b - 1
	Z = Fn926(m, gB)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto cO
	}
cP:
	bH = 1
u:
	m.G0 = bG + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(bH)
	gD = 8414087
	mq = m.G0
	bI = mq - 16
	m.G0 = bI
	m.StepsLeft = b - 1
	aa = Fn926(m, gD)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto cQ
	}
cR:
	bJ = 0
v:
	m.G0 = bI + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(bJ)
	gF = 8445228
	my = m.G0
	bK = my - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	ab = Fn926(m, gF)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto cS
	}
cT:
	bL = 0
w:
	m.G0 = bK + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bL)
	gH = 8459140
	mG = m.G0
	bM = mG - 16
	m.G0 = bM
	m.StepsLeft = b - 1
	ac = Fn926(m, gH)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto cU
	}
cV:
	bN = 0
x:
	m.G0 = bM + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(bN)
	gJ = 8509720
	m.StepsLeft = b - 1
	mO = Fn926(m, 8561085)
	a = m.M
	b = m.StepsLeft
	gK = base.B2i32(mO != 0)
	mP = m.G0
	bO = mP - 16
	m.G0 = bO
	m.StepsLeft = b - 1
	ad = Fn926(m, gJ)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto cW
	}
cX:
	bP = gK
y:
	m.G0 = bO + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(bP)
	gM = 8435780
	mX = m.G0
	bQ = mX - 16
	m.G0 = bQ
	m.StepsLeft = b - 1
	ae = Fn926(m, gM)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto cY
	}
cZ:
	bR = gK
z:
	m.G0 = bQ + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bR)
	gO = 8422964
	m5 = m.G0
	bS = m5 - 16
	m.G0 = bS
	m.StepsLeft = b - 1
	af = Fn926(m, gO)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto c0
	}
c1:
	bT = 1
A:
	m.G0 = bS + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bT)
	gQ = 8475764
	nd = m.G0
	bU = nd - 16
	m.G0 = bU
	m.StepsLeft = b - 1
	ag = Fn926(m, gQ)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto c2
	}
c3:
	bV = 1
B:
	m.G0 = bU + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(bV)
	gS = 8442010
	nl = m.G0
	bW = nl - 16
	m.G0 = bW
	m.StepsLeft = b - 1
	ah = Fn926(m, gS)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto c4
	}
c5:
	bX = 0
C:
	m.G0 = bW + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(bX)
	gU = 8465600
	nt = m.G0
	bY = nt - 16
	m.G0 = bY
	m.StepsLeft = b - 1
	ai = Fn926(m, gU)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto c6
	}
c7:
	bZ = 1
D:
	m.G0 = bY + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(bZ)
	gW = 8495346
	nB = m.G0
	b0 = nB - 16
	m.G0 = b0
	m.StepsLeft = b - 1
	aj = Fn926(m, gW)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto c8
	}
c9:
	b1 = 0
E:
	m.G0 = b0 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(b1)
	gY = 8447295
	nJ = m.G0
	b2 = nJ - 16
	m.G0 = b2
	m.StepsLeft = b - 1
	ak = Fn926(m, gY)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto da
	}
db:
	b3 = 0
F:
	m.G0 = b2 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(b3)
	g0 = 8451409
	nR = m.G0
	b4 = nR - 16
	m.G0 = b4
	m.StepsLeft = b - 1
	al = Fn926(m, g0)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto dc
	}
dd:
	b5 = 0
G:
	m.G0 = b4 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(b5)
	g2 = 8499277
	nZ = m.G0
	b6 = nZ - 16
	m.G0 = b6
	m.StepsLeft = b - 1
	am = Fn926(m, g2)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto de
	}
df:
	b7 = 1
H:
	m.G0 = b6 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(b7)
	g4 = 8453053
	n7 = m.G0
	b8 = n7 - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	an = Fn926(m, g4)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto dg
	}
dh:
	b9 = 1
I:
	m.G0 = b8 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(b9)
	g6 = 8523353
	of = m.G0
	ca = of - 16
	m.G0 = ca
	m.StepsLeft = b - 1
	ao = Fn926(m, g6)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto di
	}
dj:
	cb = 0
J:
	m.G0 = ca + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(cb)
	g8 = 8442531
	on = m.G0
	cc = on - 16
	m.G0 = cc
	m.StepsLeft = b - 1
	ap = Fn926(m, g8)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto dk
	}
dl:
	cd = 0
K:
	m.G0 = cc + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(cd)
	ha = 10
	m.StepsLeft = b - 1
	ce = Fn926(m, 8524104)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		eu = ha
		goto ax
	}
	hb = c + 412
	ov = m.G0
	d = ov - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, d, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xb = Fn1007(m, d, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hb != 0 {
		goto dm
	}
dn:
	m.G0 = d + 128
	oz = *(*int32)(unsafe.Add(a, uint32(c)+412))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz))))
	if oA == 0 {
		eu = base.I32_wrap_i64(xb)
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 8524104
	oB = *(*int32)(unsafe.Add(a, _consts[15]))
	hc = c + 400
	oC = m.G0
	hd = 16
	et = oC - hd
	m.G0 = et
	*(*int32)(unsafe.Add(a, uint32(et)+12)) = hc
	m.StepsLeft = b - 1
	oD = Fn1052(m, oB, 8637328, hc)
	a = m.M
	b = m.StepsLeft
	m.G0 = et + hd
	eu = 10
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eu
	m.StepsLeft = b - 1
	cf = Fn926(m, 8524150)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		ew = ha
		goto ay
	}
	he = c + 412
	oE = m.G0
	e = oE - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, e, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xc = Fn1007(m, e, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if he != 0 {
		goto do
	}
dp:
	m.G0 = e + 128
	oI = *(*int32)(unsafe.Add(a, uint32(c)+412))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(oI))))
	if oJ == 0 {
		ew = base.I32_wrap_i64(xc)
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 8524150
	oK = *(*int32)(unsafe.Add(a, _consts[15]))
	hf = c + 384
	oL = m.G0
	hg = 16
	ev = oL - hg
	m.G0 = ev
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = hf
	m.StepsLeft = b - 1
	oM = Fn1052(m, oK, 8637328, hf)
	a = m.M
	b = m.StepsLeft
	m.G0 = ev + hg
	ew = 10
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ew
	m.StepsLeft = b - 1
	cg = Fn926(m, 8524066)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		ey = 100
		goto az
	}
	hh = c + 412
	oN = m.G0
	f = oN - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, f, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xd = Fn1007(m, f, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hh != 0 {
		goto dq
	}
dr:
	m.G0 = f + 128
	oR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(oR))))
	if oS == 0 {
		ey = base.I32_wrap_i64(xd)
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 8524066
	oT = *(*int32)(unsafe.Add(a, _consts[15]))
	hi = c + 368
	oU = m.G0
	hj = 16
	ex = oU - hj
	m.G0 = ex
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = hi
	m.StepsLeft = b - 1
	oV = Fn1052(m, oT, 8637328, hi)
	a = m.M
	b = m.StepsLeft
	m.G0 = ex + hj
	ey = 100
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ey
	m.StepsLeft = b - 1
	ch = Fn926(m, 8395706)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		eA = 8
		goto aA
	}
	hk = c + 412
	oW = m.G0
	g = oW - 128
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, g, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xe = Fn1007(m, g, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hk != 0 {
		goto ds
	}
dt:
	m.G0 = g + 128
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(o0))))
	if o1 == 0 {
		eA = base.I32_wrap_i64(xe)
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 8395706
	o2 = *(*int32)(unsafe.Add(a, _consts[15]))
	hl = c + 352
	o3 = m.G0
	hm = 16
	ez = o3 - hm
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = hl
	m.StepsLeft = b - 1
	o4 = Fn1052(m, o2, 8637328, hl)
	a = m.M
	b = m.StepsLeft
	m.G0 = ez + hm
	eA = 8
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eA
	hn = 8432604
	o5 = m.G0
	ci = o5 - 16
	m.G0 = ci
	m.StepsLeft = b - 1
	aq = Fn926(m, hn)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto du
	}
dv:
	cj = 0
L:
	m.G0 = ci + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cj)
	m.StepsLeft = b - 1
	ck = Fn926(m, 8524273)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		eD = 500
		goto aB
	}
	hp = c + 412
	pd = m.G0
	h = pd - 128
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ck
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, h, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xf = Fn1007(m, h, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hp != 0 {
		goto dw
	}
dx:
	m.G0 = h + 128
	ph = *(*int32)(unsafe.Add(a, uint32(c)+412))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ph))))
	if pi == 0 {
		eD = base.I32_wrap_i64(xf)
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 8524273
	pj = *(*int32)(unsafe.Add(a, _consts[15]))
	hq = c + 336
	pk = m.G0
	hr = 16
	eC = pk - hr
	m.G0 = eC
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = hq
	m.StepsLeft = b - 1
	pl = Fn1052(m, pj, 8637328, hq)
	a = m.M
	b = m.StepsLeft
	m.G0 = eC + hr
	eD = 500
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eD
	m.StepsLeft = b - 1
	cl = Fn926(m, 8411176)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		eF = 250
		goto aC
	}
	hs = c + 412
	pm = m.G0
	i = pm - 128
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, i, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xg = Fn1007(m, i, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hs != 0 {
		goto dy
	}
dz:
	m.G0 = i + 128
	pq = *(*int32)(unsafe.Add(a, uint32(c)+412))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(pq))))
	if pr == 0 {
		eF = base.I32_wrap_i64(xg)
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 8411176
	ps = *(*int32)(unsafe.Add(a, _consts[15]))
	ht = c + 320
	pt = m.G0
	hu = 16
	eE = pt - hu
	m.G0 = eE
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = ht
	m.StepsLeft = b - 1
	pu = Fn1052(m, ps, 8637328, ht)
	a = m.M
	b = m.StepsLeft
	m.G0 = eE + hu
	eF = 250
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = eF
	m.StepsLeft = b - 1
	cm = Fn926(m, 8524237)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		eH = 1500
		goto aD
	}
	hv = c + 412
	pv = m.G0
	j = pv - 128
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = cm
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, j, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xh = Fn1007(m, j, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hv != 0 {
		goto dA
	}
dB:
	m.G0 = j + 128
	pz = *(*int32)(unsafe.Add(a, uint32(c)+412))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(pz))))
	if pA == 0 {
		eH = base.I32_wrap_i64(xh)
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 8524237
	pB = *(*int32)(unsafe.Add(a, _consts[15]))
	hw = c + 304
	pC = m.G0
	hx = 16
	eG = pC - hx
	m.G0 = eG
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = hw
	m.StepsLeft = b - 1
	pD = Fn1052(m, pB, 8637328, hw)
	a = m.M
	b = m.StepsLeft
	m.G0 = eG + hx
	eH = 1500
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eH
	hy = 10
	m.StepsLeft = b - 1
	cn = Fn926(m, 8524204)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		eJ = hy
		goto aE
	}
	hz = c + 412
	pE = m.G0
	k = pE - 128
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = cn
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, k, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xi = Fn1007(m, k, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hz != 0 {
		goto dC
	}
dD:
	m.G0 = k + 128
	pI = *(*int32)(unsafe.Add(a, uint32(c)+412))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI))))
	if pJ == 0 {
		eJ = base.I32_wrap_i64(xi)
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 8524204
	pK = *(*int32)(unsafe.Add(a, _consts[15]))
	hA = c + 288
	pL = m.G0
	hB = 16
	eI = pL - hB
	m.G0 = eI
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = hA
	m.StepsLeft = b - 1
	pM = Fn1052(m, pK, 8637328, hA)
	a = m.M
	b = m.StepsLeft
	m.G0 = eI + hB
	eJ = 10
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eJ
	m.StepsLeft = b - 1
	co = Fn926(m, 8524004)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		eL = hy
		goto aF
	}
	hC = c + 412
	pN = m.G0
	l = pN - 128
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, l, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xj = Fn1007(m, l, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto dE
	}
dF:
	m.G0 = l + 128
	pR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(pR))))
	if pS == 0 {
		eL = base.I32_wrap_i64(xj)
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 8524004
	pT = *(*int32)(unsafe.Add(a, _consts[15]))
	hD = c + 272
	pU = m.G0
	hE = 16
	eK = pU - hE
	m.G0 = eK
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = hD
	m.StepsLeft = b - 1
	pV = Fn1052(m, pT, 8637328, hD)
	a = m.M
	b = m.StepsLeft
	m.G0 = eK + hE
	eL = 10
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eL
	m.StepsLeft = b - 1
	cp = Fn926(m, 8523968)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		eN = 10
		goto aG
	}
	hF = c + 412
	pW = m.G0
	n = pW - 128
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, n, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xk = Fn1007(m, n, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hF != 0 {
		goto dG
	}
dH:
	m.G0 = n + 128
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(p0))))
	if p1 == 0 {
		eN = base.I32_wrap_i64(xk)
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8523968
	p2 = *(*int32)(unsafe.Add(a, _consts[15]))
	hG = c + 256
	p3 = m.G0
	hH = 16
	eM = p3 - hH
	m.G0 = eM
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = hG
	m.StepsLeft = b - 1
	p4 = Fn1052(m, p2, 8637328, hG)
	a = m.M
	b = m.StepsLeft
	m.G0 = eM + hH
	eN = 10
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = eN
	hI = 8442504
	p5 = m.G0
	cq = p5 - 16
	m.G0 = cq
	m.StepsLeft = b - 1
	ar = Fn926(m, hI)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto dI
	}
dJ:
	cr = 1
M:
	m.G0 = cq + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(cr)
	m.StepsLeft = b - 1
	cs = Fn926(m, 8443602)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		eQ = 20000
		goto aH
	}
	hK = c + 412
	qd = m.G0
	o = qd - 128
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = cs
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, o, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xl = Fn1007(m, o, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hK != 0 {
		goto dK
	}
dL:
	m.G0 = o + 128
	qh = *(*int32)(unsafe.Add(a, uint32(c)+412))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if qi == 0 {
		eQ = base.I32_wrap_i64(xl)
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 8443602
	qj = *(*int32)(unsafe.Add(a, _consts[15]))
	hL = c + 240
	qk = m.G0
	hM = 16
	eP = qk - hM
	m.G0 = eP
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = hL
	m.StepsLeft = b - 1
	ql = Fn1052(m, qj, 8637328, hL)
	a = m.M
	b = m.StepsLeft
	m.G0 = eP + hM
	eQ = 20000
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = eQ
	m.StepsLeft = b - 1
	ct = Fn926(m, 8513064)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		eS = 6000
		goto aI
	}
	hN = c + 412
	qm = m.G0
	p = qm - 128
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = ct
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, p, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xm = Fn1007(m, p, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hN != 0 {
		goto dM
	}
dN:
	m.G0 = p + 128
	qq = *(*int32)(unsafe.Add(a, uint32(c)+412))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq))))
	if qr == 0 {
		eS = base.I32_wrap_i64(xm)
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8513064
	qs = *(*int32)(unsafe.Add(a, _consts[15]))
	hO = c + 224
	qt = m.G0
	hP = 16
	eR = qt - hP
	m.G0 = eR
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = hO
	m.StepsLeft = b - 1
	qu = Fn1052(m, qs, 8637328, hO)
	a = m.M
	b = m.StepsLeft
	m.G0 = eR + hP
	eS = 6000
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = eS
	m.StepsLeft = b - 1
	cu = Fn926(m, 8489716)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		eU = 140
		goto aJ
	}
	hQ = c + 412
	qv = m.G0
	q = qv - 128
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = cu
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, q, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xn = Fn1007(m, q, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hQ != 0 {
		goto dO
	}
dP:
	m.G0 = q + 128
	qz = *(*int32)(unsafe.Add(a, uint32(c)+412))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(qz))))
	if qA == 0 {
		eU = base.I32_wrap_i64(xn)
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8489716
	qB = *(*int32)(unsafe.Add(a, _consts[15]))
	hR = c + 208
	qC = m.G0
	hS = 16
	eT = qC - hS
	m.G0 = eT
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = hR
	m.StepsLeft = b - 1
	qD = Fn1052(m, qB, 8637328, hR)
	a = m.M
	b = m.StepsLeft
	m.G0 = eT + hS
	eU = 140
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = eU
	m.StepsLeft = b - 1
	cv = Fn926(m, 8523934)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		eW = 95
		goto aK
	}
	hT = c + 412
	qE = m.G0
	r = qE - 128
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, r, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xo = Fn1007(m, r, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hT != 0 {
		goto dQ
	}
dR:
	m.G0 = r + 128
	qI = *(*int32)(unsafe.Add(a, uint32(c)+412))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	if qJ == 0 {
		eW = base.I32_wrap_i64(xo)
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8523934
	qK = *(*int32)(unsafe.Add(a, _consts[15]))
	hU = c + 192
	qL = m.G0
	hV = 16
	eV = qL - hV
	m.G0 = eV
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = hU
	m.StepsLeft = b - 1
	qM = Fn1052(m, qK, 8637328, hU)
	a = m.M
	b = m.StepsLeft
	m.G0 = eV + hV
	eW = 95
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eW
	m.StepsLeft = b - 1
	cw = Fn926(m, 8524041)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		eY = -1
		goto aL
	}
	hW = c + 412
	qN = m.G0
	s = qN - 128
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, s, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xp = Fn1007(m, s, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hW != 0 {
		goto dS
	}
dT:
	m.G0 = s + 128
	qR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR))))
	if qS == 0 {
		eY = base.I32_wrap_i64(xp)
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8524041
	qT = *(*int32)(unsafe.Add(a, _consts[15]))
	hX = c + 176
	qU = m.G0
	hY = 16
	eX = qU - hY
	m.G0 = eX
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = hX
	m.StepsLeft = b - 1
	qV = Fn1052(m, qT, 8637328, hX)
	a = m.M
	b = m.StepsLeft
	m.G0 = eX + hY
	eY = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eY
	m.StepsLeft = b - 1
	cx = Fn926(m, 8454114)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		e0 = 1
		goto aM
	}
	hZ = c + 412
	qW = m.G0
	t = qW - 128
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = cx
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, t, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xq = Fn1007(m, t, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if hZ != 0 {
		goto dU
	}
dV:
	m.G0 = t + 128
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0))))
	if q1 == 0 {
		e0 = base.I32_wrap_i64(xq)
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8454114
	q2 = *(*int32)(unsafe.Add(a, _consts[15]))
	h0 = c + 160
	q3 = m.G0
	h1 = 16
	eZ = q3 - h1
	m.G0 = eZ
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = h0
	m.StepsLeft = b - 1
	q4 = Fn1052(m, q2, 8637328, h0)
	a = m.M
	b = m.StepsLeft
	m.G0 = eZ + h1
	e0 = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e0
	m.StepsLeft = b - 1
	cy = Fn926(m, 8454079)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		e2 = 10
		goto aN
	}
	h2 = c + 412
	q5 = m.G0
	u = q5 - 128
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = cy
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, u, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xr = Fn1007(m, u, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if h2 != 0 {
		goto dW
	}
dX:
	m.G0 = u + 128
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	if ra == 0 {
		e2 = base.I32_wrap_i64(xr)
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8454079
	rb = *(*int32)(unsafe.Add(a, _consts[15]))
	h3 = c + 144
	rc = m.G0
	h4 = 16
	e1 = rc - h4
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = h3
	m.StepsLeft = b - 1
	rd = Fn1052(m, rb, 8637328, h3)
	a = m.M
	b = m.StepsLeft
	m.G0 = e1 + h4
	e2 = 10
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = e2
	m.StepsLeft = b - 1
	cz = Fn926(m, 8454153)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		e4 = 100
		goto aO
	}
	h5 = c + 412
	re = m.G0
	v = re - 128
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = cz
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, v, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xs = Fn1007(m, v, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if h5 != 0 {
		goto dY
	}
dZ:
	m.G0 = v + 128
	ri = *(*int32)(unsafe.Add(a, uint32(c)+412))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(ri))))
	if rj == 0 {
		e4 = base.I32_wrap_i64(xs)
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8454153
	rk = *(*int32)(unsafe.Add(a, _consts[15]))
	h6 = c + 128
	rl = m.G0
	h7 = 16
	e3 = rl - h7
	m.G0 = e3
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = h6
	m.StepsLeft = b - 1
	rm = Fn1052(m, rk, 8637328, h6)
	a = m.M
	b = m.StepsLeft
	m.G0 = e3 + h7
	e4 = 100
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e4
	m.StepsLeft = b - 1
	cA = Fn926(m, 8454035)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		e6 = 3500
		goto aP
	}
	h8 = c + 412
	rn = m.G0
	w = rn - 128
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = cA
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, w, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xt = Fn1007(m, w, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if h8 != 0 {
		goto d0
	}
d1:
	m.G0 = w + 128
	rr = *(*int32)(unsafe.Add(a, uint32(c)+412))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(rr))))
	if rs == 0 {
		e6 = base.I32_wrap_i64(xt)
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8454035
	rt = *(*int32)(unsafe.Add(a, _consts[15]))
	h9 = c + 112
	ru = m.G0
	ia = 16
	e5 = ru - ia
	m.G0 = e5
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = h9
	m.StepsLeft = b - 1
	rv = Fn1052(m, rt, 8637328, h9)
	a = m.M
	b = m.StepsLeft
	m.G0 = e5 + ia
	e6 = 3500
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e6
	m.StepsLeft = b - 1
	cB = Fn926(m, 8524346)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		e8 = 4000
		goto aQ
	}
	ib = c + 412
	rw = m.G0
	x = rw - 128
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = cB
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, x, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xu = Fn1007(m, x, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if ib != 0 {
		goto d2
	}
d3:
	m.G0 = x + 128
	rA = *(*int32)(unsafe.Add(a, uint32(c)+412))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(rA))))
	if rB == 0 {
		e8 = base.I32_wrap_i64(xu)
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8524346
	rC = *(*int32)(unsafe.Add(a, _consts[15]))
	ic = c + 96
	rD = m.G0
	id = 16
	e7 = rD - id
	m.G0 = e7
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = ic
	m.StepsLeft = b - 1
	rE = Fn1052(m, rC, 8637328, ic)
	a = m.M
	b = m.StepsLeft
	m.G0 = e7 + id
	e8 = 4000
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = e8
	m.StepsLeft = b - 1
	cC = Fn926(m, 8499249)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		fa = 100000
		goto aR
	}
	ie = c + 412
	rF = m.G0
	y = rF - 128
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = cC
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, y, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xv = Fn1007(m, y, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if ie != 0 {
		goto d4
	}
d5:
	m.G0 = y + 128
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+412))
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(rJ))))
	if rK == 0 {
		fa = base.I32_wrap_i64(xv)
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8499249
	rL = *(*int32)(unsafe.Add(a, _consts[15]))
	ig = c + 80
	rM = m.G0
	ih = 16
	e9 = rM - ih
	m.G0 = e9
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = ig
	m.StepsLeft = b - 1
	rN = Fn1052(m, rL, 8637328, ig)
	a = m.M
	b = m.StepsLeft
	m.G0 = e9 + ih
	fa = 100000
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = fa
	m.StepsLeft = b - 1
	cD = Fn926(m, 8532664)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		fc = 2000
		goto aS
	}
	ii = c + 412
	rO = m.G0
	z = rO - 128
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = cD
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, z, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xw = Fn1007(m, z, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if ii != 0 {
		goto d6
	}
d7:
	m.G0 = z + 128
	rS = *(*int32)(unsafe.Add(a, uint32(c)+412))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(rS))))
	if rT == 0 {
		fc = base.I32_wrap_i64(xw)
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8532664
	rU = *(*int32)(unsafe.Add(a, _consts[15]))
	ij = c - -64
	rV = m.G0
	ik = 16
	fb = rV - ik
	m.G0 = fb
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = ij
	m.StepsLeft = b - 1
	rW = Fn1052(m, rU, 8637328, ij)
	a = m.M
	b = m.StepsLeft
	m.G0 = fb + ik
	fc = 2000
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fc
	m.StepsLeft = b - 1
	cE = Fn926(m, 8443626)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		fe = 10000
		goto aT
	}
	il = c + 412
	rX = m.G0
	A = rX - 128
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = cE
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, A, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xx = Fn1007(m, A, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if il != 0 {
		goto d8
	}
d9:
	m.G0 = A + 128
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(r1))))
	if r2 == 0 {
		fe = base.I32_wrap_i64(xx)
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8443626
	r3 = *(*int32)(unsafe.Add(a, _consts[15]))
	im = c + 48
	r4 = m.G0
	in = 16
	fd = r4 - in
	m.G0 = fd
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = im
	m.StepsLeft = b - 1
	r5 = Fn1052(m, r3, 8637328, im)
	a = m.M
	b = m.StepsLeft
	m.G0 = fd + in
	fe = 10000
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fe
	m.StepsLeft = b - 1
	cF = Fn926(m, 8532623)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		fg = 256
		goto aU
	}
	io = c + 412
	r6 = m.G0
	B = r6 - 128
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, B, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xy = Fn1007(m, B, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto ea
	}
eb:
	m.G0 = B + 128
	sa = *(*int32)(unsafe.Add(a, uint32(c)+412))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa))))
	if sb == 0 {
		fg = base.I32_wrap_i64(xy)
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8532623
	sc = *(*int32)(unsafe.Add(a, _consts[15]))
	ip = c + 32
	sd = m.G0
	iq = 16
	ff = sd - iq
	m.G0 = ff
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = ip
	m.StepsLeft = b - 1
	se = Fn1052(m, sc, 8637328, ip)
	a = m.M
	b = m.StepsLeft
	m.G0 = ff + iq
	fg = 256
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fg
	ir = 8495108
	sf = m.G0
	cG = sf - 16
	m.G0 = cG
	m.StepsLeft = b - 1
	as = Fn926(m, ir)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto ec
	}
ed:
	cH = 0
N:
	m.G0 = cG + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(cH)
	it = 8440943
	sn = m.G0
	cI = sn - 16
	m.G0 = cI
	m.StepsLeft = b - 1
	at = Fn926(m, it)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto ee
	}
ef:
	cJ = 0
O:
	m.G0 = cI + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+157)) = uint8(cJ)
	iv = 8440979
	sv = m.G0
	cK = sv - 16
	m.G0 = cK
	m.StepsLeft = b - 1
	au = Fn926(m, iv)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto eg
	}
eh:
	cL = 0
P:
	m.G0 = cK + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+158)) = uint8(cL)
	ix = 8495139
	sD = m.G0
	cM = sD - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	av = Fn926(m, ix)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto ei
	}
ej:
	cN = 0
Q:
	m.G0 = cM + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(cN)
	iz = 8441634
	sL = m.G0
	cO = sL - 16
	m.G0 = cO
	m.StepsLeft = b - 1
	aw = Fn926(m, iz)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto ek
	}
el:
	cP = 0
R:
	m.G0 = cO + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(cP)
	iB = 8519502
	sT = m.G0
	cQ = sT - 16
	m.G0 = cQ
	m.StepsLeft = b - 1
	ax = Fn926(m, iB)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto em
	}
en:
	cR = 1
S:
	m.G0 = cQ + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(cR)
	iD = 8445131
	s1 = m.G0
	cS = s1 - 16
	m.G0 = cS
	m.StepsLeft = b - 1
	ay = Fn926(m, iD)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto eo
	}
ep:
	cT = 0
T:
	m.G0 = cS + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(cT)
	iF = 8434119
	s9 = m.G0
	cU = s9 - 16
	m.G0 = cU
	m.StepsLeft = b - 1
	az = Fn926(m, iF)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto eq
	}
er:
	cV = 1
U:
	m.G0 = cU + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(cV)
	iH = 8576903
	th = m.G0
	cW = th - 16
	m.G0 = cW
	m.StepsLeft = b - 1
	aA = Fn926(m, iH)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto es
	}
et:
	cX = 0
V:
	m.G0 = cW + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(cX)
	m.StepsLeft = b - 1
	cY = Fn926(m, 8524380)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		fs = 25000
		goto aV
	}
	iJ = c + 412
	tp = m.G0
	C = tp - 128
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, C, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xz = Fn1007(m, C, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if iJ != 0 {
		goto eu
	}
ev:
	m.G0 = C + 128
	tt = *(*int32)(unsafe.Add(a, uint32(c)+412))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(tt))))
	if tu == 0 {
		fs = base.I32_wrap_i64(xz)
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8524380
	tv = *(*int32)(unsafe.Add(a, _consts[15]))
	fq = 16
	iK = c + fq
	tw = m.G0
	fr = tw - fq
	m.G0 = fr
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = iK
	m.StepsLeft = b - 1
	tx = Fn1052(m, tv, 8637328, iK)
	a = m.M
	b = m.StepsLeft
	m.G0 = fr + fq
	fs = 25000
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fs
	m.StepsLeft = b - 1
	cZ = Fn926(m, 8524313)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		fu = 1100
		goto aW
	}
	iL = c + 412
	ty = m.G0
	D = ty - 128
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cZ
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, D, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xA = Fn1007(m, D, 0, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if iL != 0 {
		goto ew
	}
ex:
	m.G0 = D + 128
	tC = *(*int32)(unsafe.Add(a, uint32(c)+412))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(tC))))
	if tD == 0 {
		fu = base.I32_wrap_i64(xA)
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c))) = 8524313
	tE = *(*int32)(unsafe.Add(a, _consts[15]))
	tF = m.G0
	iM = 16
	ft = tF - iM
	m.G0 = ft
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = c
	m.StepsLeft = b - 1
	tG = Fn1052(m, tE, 8637328, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ft + iM
	fu = 1100
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = fu
	iN = 8519572
	tH = m.G0
	c0 = tH - 16
	m.G0 = c0
	m.StepsLeft = b - 1
	aB = Fn926(m, iN)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto ey
	}
ez:
	c1 = 0
W:
	m.G0 = c0 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(c1)
	iP = 8526485
	tP = m.G0
	c2 = tP - 16
	m.G0 = c2
	m.StepsLeft = b - 1
	aC = Fn926(m, iP)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto eA
	}
eB:
	c3 = 0
X:
	m.G0 = c2 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c3)
	iR = 8421998
	tX = m.G0
	c4 = tX - 16
	m.G0 = c4
	m.StepsLeft = b - 1
	aD = Fn926(m, iR)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto eC
	}
eD:
	c5 = 1
Y:
	m.G0 = c4 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(c5)
	iT = 8395867
	t5 = m.G0
	c6 = t5 - 16
	m.G0 = c6
	m.StepsLeft = b - 1
	aE = Fn926(m, iT)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto eE
	}
eF:
	c7 = 1
Z:
	m.G0 = c6 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(c7)
	iV = 8441666
	ud = m.G0
	c8 = ud - 16
	m.G0 = c8
	m.StepsLeft = b - 1
	aF = Fn926(m, iV)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto eG
	}
eH:
	c9 = 1
aa:
	m.G0 = c8 + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(c9)
	iX = 8466016
	ul = m.G0
	da = ul - 16
	m.G0 = da
	m.StepsLeft = b - 1
	aG = Fn926(m, iX)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto eI
	}
eJ:
	db = 1
ab:
	m.G0 = da + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+178)) = uint8(db)
	iZ = 8460127
	ut = m.G0
	dc = ut - 16
	m.G0 = dc
	m.StepsLeft = b - 1
	aH = Fn926(m, iZ)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto eK
	}
eL:
	dd = 0
ac:
	m.G0 = dc + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+185)) = uint8(dd)
	i1 = 8460829
	uB = m.G0
	de = uB - 16
	m.G0 = de
	m.StepsLeft = b - 1
	aI = Fn926(m, i1)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto eM
	}
eN:
	df = 0
ad:
	m.G0 = de + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+181)) = uint8(df)
	i3 = 8460724
	uJ = m.G0
	dg = uJ - 16
	m.G0 = dg
	m.StepsLeft = b - 1
	aJ = Fn926(m, i3)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto eO
	}
eP:
	dh = 0
ae:
	m.G0 = dg + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+182)) = uint8(dh)
	i5 = 8495739
	uR = m.G0
	di = uR - 16
	m.G0 = di
	m.StepsLeft = b - 1
	aK = Fn926(m, i5)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto eQ
	}
eR:
	dj = 0
af:
	m.G0 = di + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+183)) = uint8(dj)
	i7 = 8447905
	uZ = m.G0
	dk = uZ - 16
	m.G0 = dk
	m.StepsLeft = b - 1
	aL = Fn926(m, i7)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto eS
	}
eT:
	dl = 0
ag:
	m.G0 = dk + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(dl)
	i9 = 8472180
	u7 = m.G0
	dm = u7 - 16
	m.G0 = dm
	m.StepsLeft = b - 1
	aM = Fn926(m, i9)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto eU
	}
eV:
	dn = 0
ah:
	m.G0 = dm + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+187)) = uint8(dn)
	jb = 8452488
	vf = m.G0
	do = vf - 16
	m.G0 = do
	m.StepsLeft = b - 1
	aN = Fn926(m, jb)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto eW
	}
eX:
	dp = 0
ai:
	m.G0 = do + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(dp)
	jd = 8446877
	vn = m.G0
	dq = vn - 16
	m.G0 = dq
	m.StepsLeft = b - 1
	aO = Fn926(m, jd)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto eY
	}
eZ:
	dr = 0
aj:
	m.G0 = dq + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+170)) = uint8(dr)
	jf = 8441216
	vv = m.G0
	ds = vv - 16
	m.G0 = ds
	m.StepsLeft = b - 1
	aP = Fn926(m, jf)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto e0
	}
e1:
	dt = 0
ak:
	m.G0 = ds + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(dt)
	jh = 8445087
	vD = m.G0
	du = vD - 16
	m.G0 = du
	m.StepsLeft = b - 1
	aQ = Fn926(m, jh)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto e2
	}
e3:
	dv = 0
al:
	m.G0 = du + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+169)) = uint8(dv)
	jj = 8461045
	vL = m.G0
	dw = vL - 16
	m.G0 = dw
	m.StepsLeft = b - 1
	aR = Fn926(m, jj)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto e4
	}
e5:
	dx = 0
am:
	m.G0 = dw + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+171)) = uint8(dx)
	jl = 8472149
	vT = m.G0
	dy = vT - 16
	m.G0 = dy
	m.StepsLeft = b - 1
	aS = Fn926(m, jl)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto e6
	}
e7:
	dz = 1
an:
	m.G0 = dy + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(dz)
	jn = 8490266
	v1 = m.G0
	dA = v1 - 16
	m.G0 = dA
	m.StepsLeft = b - 1
	aT = Fn926(m, jn)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto e8
	}
e9:
	dB = 1
ao:
	m.G0 = dA + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+173)) = uint8(dB)
	jp = 8533170
	v9 = m.G0
	dC = v9 - 16
	m.G0 = dC
	m.StepsLeft = b - 1
	aU = Fn926(m, jp)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto fa
	}
fb:
	dD = 1
ap:
	m.G0 = dC + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+174)) = uint8(dD)
	jr = 8485040
	wh = m.G0
	dE = wh - 16
	m.G0 = dE
	m.StepsLeft = b - 1
	aV = Fn926(m, jr)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto fc
	}
fd:
	dF = 1
aq:
	m.G0 = dE + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+177)) = uint8(dF)
	jt = 8480100
	wp = m.G0
	dG = wp - 16
	m.G0 = dG
	m.StepsLeft = b - 1
	aW = Fn926(m, jt)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto fe
	}
ff:
	dH = 1
ar:
	m.G0 = dG + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+176)) = uint8(dH)
	jv = 8466473
	wx = m.G0
	dI = wx - 16
	m.G0 = dI
	m.StepsLeft = b - 1
	aX = Fn926(m, jv)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto fg
	}
fh:
	dJ = 1
as:
	m.G0 = dI + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+180)) = uint8(dJ)
	jx = 8442686
	wF = m.G0
	dK = wF - 16
	m.G0 = dK
	m.StepsLeft = b - 1
	aY = Fn926(m, jx)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto fi
	}
fj:
	dL = 0
at:
	m.G0 = dK + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+179)) = uint8(dL)
	jz = 8442644
	wN = m.G0
	dM = wN - 16
	m.G0 = dM
	m.StepsLeft = b - 1
	aZ = Fn926(m, jz)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto fk
	}
fl:
	dN = 0
au:
	m.G0 = dM + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+186)) = uint8(dN)
	jB = 8431993
	wV = m.G0
	dO = wV - 16
	m.G0 = dO
	m.StepsLeft = b - 1
	a0 = Fn926(m, jB)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto fm
	}
fn:
	dP = 1
av:
	m.G0 = dO + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+189)) = uint8(dP)
	jD = 8472226
	w3 = m.G0
	dQ = w3 - 16
	m.G0 = dQ
	m.StepsLeft = b - 1
	a1 = Fn926(m, jD)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto fo
	}
fp:
	dR = 1
aw:
	m.G0 = dQ + 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+175)) = uint8(dR)
	m.G0 = c + 416
	m.StepsLeft = b
	return l0
ca:
	fX = 1
	m.StepsLeft = b - 1
	jI = Fn1015(m, E, 8500503)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		a3 = fX
		goto a
	}
	m.StepsLeft = b - 1
	jJ = Fn1015(m, E, 8444136)
	a = m.M
	b = m.StepsLeft
	if jJ == 0 {
		a3 = fX
		goto a
	}
	dS = 0
	m.StepsLeft = b - 1
	jK = Fn1015(m, E, 8505038)
	a = m.M
	b = m.StepsLeft
	if jK == dS {
		a3 = dS
		goto a
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if jL != 110 {
		goto aX
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if jM != 111 {
		goto aX
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if jN == 0 {
		a3 = dS
		goto a
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(a2))) = fW
	jO = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, jO, 8637328, a2)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	fZ = 1
	m.StepsLeft = b - 1
	jQ = Fn1015(m, F, 8500503)
	a = m.M
	b = m.StepsLeft
	if jQ == 0 {
		a5 = fZ
		goto b
	}
	m.StepsLeft = b - 1
	jR = Fn1015(m, F, 8444136)
	a = m.M
	b = m.StepsLeft
	if jR == 0 {
		a5 = fZ
		goto b
	}
	dT = 0
	m.StepsLeft = b - 1
	jS = Fn1015(m, F, 8505038)
	a = m.M
	b = m.StepsLeft
	if jS == dT {
		a5 = dT
		goto b
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if jT != 110 {
		goto aY
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if jU != 111 {
		goto aY
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if jV == 0 {
		a5 = dT
		goto b
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	jW = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, jW, 8637328, a4)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	f1 = 1
	m.StepsLeft = b - 1
	jY = Fn1015(m, G, 8500503)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		a7 = f1
		goto c
	}
	m.StepsLeft = b - 1
	jZ = Fn1015(m, G, 8444136)
	a = m.M
	b = m.StepsLeft
	if jZ == 0 {
		a7 = f1
		goto c
	}
	dU = 0
	m.StepsLeft = b - 1
	j0 = Fn1015(m, G, 8505038)
	a = m.M
	b = m.StepsLeft
	if j0 == dU {
		a7 = dU
		goto c
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if j1 != 110 {
		goto aZ
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if j2 != 111 {
		goto aZ
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if j3 == 0 {
		a7 = dU
		goto c
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(a6))) = f0
	j4 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, j4, 8637328, a6)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	f3 = 1
	m.StepsLeft = b - 1
	j6 = Fn1015(m, H, 8500503)
	a = m.M
	b = m.StepsLeft
	if j6 == 0 {
		a9 = f3
		goto d
	}
	m.StepsLeft = b - 1
	j7 = Fn1015(m, H, 8444136)
	a = m.M
	b = m.StepsLeft
	if j7 == 0 {
		a9 = f3
		goto d
	}
	dV = 0
	m.StepsLeft = b - 1
	j8 = Fn1015(m, H, 8505038)
	a = m.M
	b = m.StepsLeft
	if j8 == dV {
		a9 = dV
		goto d
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if j9 != 110 {
		goto a0
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if ka != 111 {
		goto a0
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if kb == 0 {
		a9 = dV
		goto d
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a8))) = f2
	kc = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, kc, 8637328, a8)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	f5 = 1
	m.StepsLeft = b - 1
	ke = Fn1015(m, I, 8500503)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		bb = f5
		goto e
	}
	m.StepsLeft = b - 1
	kf = Fn1015(m, I, 8444136)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		bb = f5
		goto e
	}
	dW = 0
	m.StepsLeft = b - 1
	kg = Fn1015(m, I, 8505038)
	a = m.M
	b = m.StepsLeft
	if kg == dW {
		bb = dW
		goto e
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if kh != 110 {
		goto a1
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if ki != 111 {
		goto a1
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if kj == 0 {
		bb = dW
		goto e
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	kk = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, kk, 8637328, ba)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	f7 = 1
	m.StepsLeft = b - 1
	km = Fn1015(m, J, 8500503)
	a = m.M
	b = m.StepsLeft
	if km == 0 {
		bd = f7
		goto f
	}
	m.StepsLeft = b - 1
	kn = Fn1015(m, J, 8444136)
	a = m.M
	b = m.StepsLeft
	if kn == 0 {
		bd = f7
		goto f
	}
	dX = 0
	m.StepsLeft = b - 1
	ko = Fn1015(m, J, 8505038)
	a = m.M
	b = m.StepsLeft
	if ko == dX {
		bd = dX
		goto f
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if kp != 110 {
		goto a2
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if kq != 111 {
		goto a2
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if kr == 0 {
		bd = dX
		goto f
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	ks = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, ks, 8637328, bc)
	a = m.M
	b = m.StepsLeft
	goto cl
cm:
	f9 = 1
	m.StepsLeft = b - 1
	ku = Fn1015(m, K, 8500503)
	a = m.M
	b = m.StepsLeft
	if ku == 0 {
		bf = f9
		goto g
	}
	m.StepsLeft = b - 1
	kv = Fn1015(m, K, 8444136)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		bf = f9
		goto g
	}
	dY = 0
	m.StepsLeft = b - 1
	kw = Fn1015(m, K, 8505038)
	a = m.M
	b = m.StepsLeft
	if kw == dY {
		bf = dY
		goto g
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if kx != 110 {
		goto a3
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if ky != 111 {
		goto a3
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if kz == 0 {
		bf = dY
		goto g
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(be))) = f8
	kA = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, kA, 8637328, be)
	a = m.M
	b = m.StepsLeft
	goto cn
co:
	gb = 1
	m.StepsLeft = b - 1
	kC = Fn1015(m, L, 8500503)
	a = m.M
	b = m.StepsLeft
	if kC == 0 {
		bh = gb
		goto h
	}
	m.StepsLeft = b - 1
	kD = Fn1015(m, L, 8444136)
	a = m.M
	b = m.StepsLeft
	if kD == 0 {
		bh = gb
		goto h
	}
	dZ = 0
	m.StepsLeft = b - 1
	kE = Fn1015(m, L, 8505038)
	a = m.M
	b = m.StepsLeft
	if kE == dZ {
		bh = dZ
		goto h
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if kF != 110 {
		goto a4
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if kG != 111 {
		goto a4
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if kH == 0 {
		bh = dZ
		goto h
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(bg))) = ga
	kI = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, kI, 8637328, bg)
	a = m.M
	b = m.StepsLeft
	goto cp
cq:
	gd = 1
	m.StepsLeft = b - 1
	kK = Fn1015(m, N, 8500503)
	a = m.M
	b = m.StepsLeft
	if kK == 0 {
		bj = gd
		goto i
	}
	m.StepsLeft = b - 1
	kL = Fn1015(m, N, 8444136)
	a = m.M
	b = m.StepsLeft
	if kL == 0 {
		bj = gd
		goto i
	}
	d0 = 0
	m.StepsLeft = b - 1
	kM = Fn1015(m, N, 8505038)
	a = m.M
	b = m.StepsLeft
	if kM == d0 {
		bj = d0
		goto i
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if kN != 110 {
		goto a5
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if kO != 111 {
		goto a5
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if kP == 0 {
		bj = d0
		goto i
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(bi))) = gc
	kQ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, kQ, 8637328, bi)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	gf = 1
	m.StepsLeft = b - 1
	kS = Fn1015(m, O, 8500503)
	a = m.M
	b = m.StepsLeft
	if kS == 0 {
		bl = gf
		goto j
	}
	m.StepsLeft = b - 1
	kT = Fn1015(m, O, 8444136)
	a = m.M
	b = m.StepsLeft
	if kT == 0 {
		bl = gf
		goto j
	}
	d1 = 0
	m.StepsLeft = b - 1
	kU = Fn1015(m, O, 8505038)
	a = m.M
	b = m.StepsLeft
	if kU == d1 {
		bl = d1
		goto j
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if kV != 110 {
		goto a6
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if kW != 111 {
		goto a6
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if kX == 0 {
		bl = d1
		goto j
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bk))) = ge
	kY = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, kY, 8637328, bk)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	gh = 1
	m.StepsLeft = b - 1
	k0 = Fn1015(m, P, 8500503)
	a = m.M
	b = m.StepsLeft
	if k0 == 0 {
		bn = gh
		goto k
	}
	m.StepsLeft = b - 1
	k1 = Fn1015(m, P, 8444136)
	a = m.M
	b = m.StepsLeft
	if k1 == 0 {
		bn = gh
		goto k
	}
	d2 = 0
	m.StepsLeft = b - 1
	k2 = Fn1015(m, P, 8505038)
	a = m.M
	b = m.StepsLeft
	if k2 == d2 {
		bn = d2
		goto k
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if k3 != 110 {
		goto a7
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if k4 != 111 {
		goto a7
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if k5 == 0 {
		bn = d2
		goto k
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bm))) = gg
	k6 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, k6, 8637328, bm)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	gj = 1
	m.StepsLeft = b - 1
	k8 = Fn1015(m, Q, 8500503)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		bp = gj
		goto l
	}
	m.StepsLeft = b - 1
	k9 = Fn1015(m, Q, 8444136)
	a = m.M
	b = m.StepsLeft
	if k9 == 0 {
		bp = gj
		goto l
	}
	d3 = 0
	m.StepsLeft = b - 1
	la = Fn1015(m, Q, 8505038)
	a = m.M
	b = m.StepsLeft
	if la == d3 {
		bp = d3
		goto l
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if lb != 110 {
		goto a8
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if lc != 111 {
		goto a8
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if ld == 0 {
		bp = d3
		goto l
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(bo))) = gi
	le = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, le, 8637328, bo)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	gl = 1
	m.StepsLeft = b - 1
	lg = Fn1015(m, R, 8500503)
	a = m.M
	b = m.StepsLeft
	if lg == 0 {
		br = gl
		goto m
	}
	m.StepsLeft = b - 1
	lh = Fn1015(m, R, 8444136)
	a = m.M
	b = m.StepsLeft
	if lh == 0 {
		br = gl
		goto m
	}
	d4 = 0
	m.StepsLeft = b - 1
	li = Fn1015(m, R, 8505038)
	a = m.M
	b = m.StepsLeft
	if li == d4 {
		br = d4
		goto m
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if lj != 110 {
		goto a9
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if lk != 111 {
		goto a9
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if ll == 0 {
		br = d4
		goto m
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(bq))) = gk
	lm = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, lm, 8637328, bq)
	a = m.M
	b = m.StepsLeft
	goto cz
cA:
	gn = 1
	m.StepsLeft = b - 1
	lo = Fn1015(m, S, 8500503)
	a = m.M
	b = m.StepsLeft
	if lo == 0 {
		bt = gn
		goto n
	}
	m.StepsLeft = b - 1
	lp = Fn1015(m, S, 8444136)
	a = m.M
	b = m.StepsLeft
	if lp == 0 {
		bt = gn
		goto n
	}
	d5 = 0
	m.StepsLeft = b - 1
	lq = Fn1015(m, S, 8505038)
	a = m.M
	b = m.StepsLeft
	if lq == d5 {
		bt = d5
		goto n
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if lr != 110 {
		goto ba
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if ls != 111 {
		goto ba
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if lt == 0 {
		bt = d5
		goto n
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm
	lu = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, lu, 8637328, bs)
	a = m.M
	b = m.StepsLeft
	goto cB
cC:
	gq = 1
	m.StepsLeft = b - 1
	lw = Fn1015(m, T, 8500503)
	a = m.M
	b = m.StepsLeft
	if lw == 0 {
		bv = gq
		goto o
	}
	m.StepsLeft = b - 1
	lx = Fn1015(m, T, 8444136)
	a = m.M
	b = m.StepsLeft
	if lx == 0 {
		bv = gq
		goto o
	}
	d6 = 0
	m.StepsLeft = b - 1
	ly = Fn1015(m, T, 8505038)
	a = m.M
	b = m.StepsLeft
	if ly == d6 {
		bv = d6
		goto o
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if lz != 110 {
		goto bb
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if lA != 111 {
		goto bb
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if lB == 0 {
		bv = d6
		goto o
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(bu))) = gp
	lC = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, lC, 8637328, bu)
	a = m.M
	b = m.StepsLeft
	goto cD
cE:
	gs = 1
	m.StepsLeft = b - 1
	lE = Fn1015(m, U, 8500503)
	a = m.M
	b = m.StepsLeft
	if lE == 0 {
		bx = gs
		goto p
	}
	m.StepsLeft = b - 1
	lF = Fn1015(m, U, 8444136)
	a = m.M
	b = m.StepsLeft
	if lF == 0 {
		bx = gs
		goto p
	}
	d7 = 0
	m.StepsLeft = b - 1
	lG = Fn1015(m, U, 8505038)
	a = m.M
	b = m.StepsLeft
	if lG == d7 {
		bx = d7
		goto p
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if lH != 110 {
		goto bc
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if lI != 111 {
		goto bc
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if lJ == 0 {
		bx = d7
		goto p
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	lK = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, lK, 8637328, bw)
	a = m.M
	b = m.StepsLeft
	goto cF
cG:
	gu = 1
	m.StepsLeft = b - 1
	lM = Fn1015(m, V, 8500503)
	a = m.M
	b = m.StepsLeft
	if lM == 0 {
		bz = gu
		goto q
	}
	m.StepsLeft = b - 1
	lN = Fn1015(m, V, 8444136)
	a = m.M
	b = m.StepsLeft
	if lN == 0 {
		bz = gu
		goto q
	}
	d8 = 0
	m.StepsLeft = b - 1
	lO = Fn1015(m, V, 8505038)
	a = m.M
	b = m.StepsLeft
	if lO == d8 {
		bz = d8
		goto q
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if lP != 110 {
		goto bd
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if lQ != 111 {
		goto bd
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if lR == 0 {
		bz = d8
		goto q
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(by))) = gt
	lS = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, lS, 8637328, by)
	a = m.M
	b = m.StepsLeft
	goto cH
cI:
	gw = 1
	m.StepsLeft = b - 1
	lU = Fn1015(m, W, 8500503)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		bB = gw
		goto r
	}
	m.StepsLeft = b - 1
	lV = Fn1015(m, W, 8444136)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		bB = gw
		goto r
	}
	d9 = 0
	m.StepsLeft = b - 1
	lW = Fn1015(m, W, 8505038)
	a = m.M
	b = m.StepsLeft
	if lW == d9 {
		bB = d9
		goto r
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if lX != 110 {
		goto be
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if lY != 111 {
		goto be
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if lZ == 0 {
		bB = d9
		goto r
	}
be:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(bA))) = gv
	l1 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, l1, 8637328, bA)
	a = m.M
	b = m.StepsLeft
	goto cJ
cK:
	gy = 1
	m.StepsLeft = b - 1
	l3 = Fn1015(m, X, 8500503)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		bD = gy
		goto s
	}
	m.StepsLeft = b - 1
	l4 = Fn1015(m, X, 8444136)
	a = m.M
	b = m.StepsLeft
	if l4 == 0 {
		bD = gy
		goto s
	}
	ea = 0
	m.StepsLeft = b - 1
	l5 = Fn1015(m, X, 8505038)
	a = m.M
	b = m.StepsLeft
	if l5 == ea {
		bD = ea
		goto s
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if l6 != 110 {
		goto bf
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if l7 != 111 {
		goto bf
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if l8 == 0 {
		bD = ea
		goto s
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(bC))) = gx
	l9 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, l9, 8637328, bC)
	a = m.M
	b = m.StepsLeft
	goto cL
cM:
	gA = 1
	m.StepsLeft = b - 1
	mb = Fn1015(m, Y, 8500503)
	a = m.M
	b = m.StepsLeft
	if mb == 0 {
		bF = gA
		goto t
	}
	m.StepsLeft = b - 1
	mc = Fn1015(m, Y, 8444136)
	a = m.M
	b = m.StepsLeft
	if mc == 0 {
		bF = gA
		goto t
	}
	eb = 0
	m.StepsLeft = b - 1
	md = Fn1015(m, Y, 8505038)
	a = m.M
	b = m.StepsLeft
	if md == eb {
		bF = eb
		goto t
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if me != 110 {
		goto bg
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if mf != 111 {
		goto bg
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if mg == 0 {
		bF = eb
		goto t
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(bE))) = gz
	mh = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, mh, 8637328, bE)
	a = m.M
	b = m.StepsLeft
	goto cN
cO:
	gC = 1
	m.StepsLeft = b - 1
	mj = Fn1015(m, Z, 8500503)
	a = m.M
	b = m.StepsLeft
	if mj == 0 {
		bH = gC
		goto u
	}
	m.StepsLeft = b - 1
	mk = Fn1015(m, Z, 8444136)
	a = m.M
	b = m.StepsLeft
	if mk == 0 {
		bH = gC
		goto u
	}
	ec = 0
	m.StepsLeft = b - 1
	ml = Fn1015(m, Z, 8505038)
	a = m.M
	b = m.StepsLeft
	if ml == ec {
		bH = ec
		goto u
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if mm != 110 {
		goto bh
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if mn != 111 {
		goto bh
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if mo == 0 {
		bH = ec
		goto u
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(bG))) = gB
	mp = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, mp, 8637328, bG)
	a = m.M
	b = m.StepsLeft
	goto cP
cQ:
	gE = 1
	m.StepsLeft = b - 1
	mr = Fn1015(m, aa, 8500503)
	a = m.M
	b = m.StepsLeft
	if mr == 0 {
		bJ = gE
		goto v
	}
	m.StepsLeft = b - 1
	ms = Fn1015(m, aa, 8444136)
	a = m.M
	b = m.StepsLeft
	if ms == 0 {
		bJ = gE
		goto v
	}
	ed = 0
	m.StepsLeft = b - 1
	mt = Fn1015(m, aa, 8505038)
	a = m.M
	b = m.StepsLeft
	if mt == ed {
		bJ = ed
		goto v
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if mu != 110 {
		goto bi
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if mv != 111 {
		goto bi
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if mw == 0 {
		bJ = ed
		goto v
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(bI))) = gD
	mx = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, mx, 8637328, bI)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	gG = 1
	m.StepsLeft = b - 1
	mz = Fn1015(m, ab, 8500503)
	a = m.M
	b = m.StepsLeft
	if mz == 0 {
		bL = gG
		goto w
	}
	m.StepsLeft = b - 1
	mA = Fn1015(m, ab, 8444136)
	a = m.M
	b = m.StepsLeft
	if mA == 0 {
		bL = gG
		goto w
	}
	ee = 0
	m.StepsLeft = b - 1
	mB = Fn1015(m, ab, 8505038)
	a = m.M
	b = m.StepsLeft
	if mB == ee {
		bL = ee
		goto w
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if mC != 110 {
		goto bj
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if mD != 111 {
		goto bj
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if mE == 0 {
		bL = ee
		goto w
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	mF = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, mF, 8637328, bK)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	gI = 1
	m.StepsLeft = b - 1
	mH = Fn1015(m, ac, 8500503)
	a = m.M
	b = m.StepsLeft
	if mH == 0 {
		bN = gI
		goto x
	}
	m.StepsLeft = b - 1
	mI = Fn1015(m, ac, 8444136)
	a = m.M
	b = m.StepsLeft
	if mI == 0 {
		bN = gI
		goto x
	}
	ef = 0
	m.StepsLeft = b - 1
	mJ = Fn1015(m, ac, 8505038)
	a = m.M
	b = m.StepsLeft
	if mJ == ef {
		bN = ef
		goto x
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if mK != 110 {
		goto bk
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if mL != 111 {
		goto bk
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if mM == 0 {
		bN = ef
		goto x
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(bM))) = gH
	mN = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, mN, 8637328, bM)
	a = m.M
	b = m.StepsLeft
	goto cV
cW:
	gL = 1
	m.StepsLeft = b - 1
	mQ = Fn1015(m, ad, 8500503)
	a = m.M
	b = m.StepsLeft
	if mQ == 0 {
		bP = gL
		goto y
	}
	m.StepsLeft = b - 1
	mR = Fn1015(m, ad, 8444136)
	a = m.M
	b = m.StepsLeft
	if mR == 0 {
		bP = gL
		goto y
	}
	eg = 0
	m.StepsLeft = b - 1
	mS = Fn1015(m, ad, 8505038)
	a = m.M
	b = m.StepsLeft
	if mS == eg {
		bP = eg
		goto y
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if mT != 110 {
		goto bl
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if mU != 111 {
		goto bl
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if mV == 0 {
		bP = eg
		goto y
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bO))) = gJ
	mW = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, mW, 8637328, bO)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	gN = 1
	m.StepsLeft = b - 1
	mY = Fn1015(m, ae, 8500503)
	a = m.M
	b = m.StepsLeft
	if mY == 0 {
		bR = gN
		goto z
	}
	m.StepsLeft = b - 1
	mZ = Fn1015(m, ae, 8444136)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		bR = gN
		goto z
	}
	eh = 0
	m.StepsLeft = b - 1
	m0 = Fn1015(m, ae, 8505038)
	a = m.M
	b = m.StepsLeft
	if m0 == eh {
		bR = eh
		goto z
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if m1 != 110 {
		goto bm
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if m2 != 111 {
		goto bm
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if m3 == 0 {
		bR = eh
		goto z
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gM
	m4 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, m4, 8637328, bQ)
	a = m.M
	b = m.StepsLeft
	goto cZ
c0:
	gP = 1
	m.StepsLeft = b - 1
	m6 = Fn1015(m, af, 8500503)
	a = m.M
	b = m.StepsLeft
	if m6 == 0 {
		bT = gP
		goto A
	}
	m.StepsLeft = b - 1
	m7 = Fn1015(m, af, 8444136)
	a = m.M
	b = m.StepsLeft
	if m7 == 0 {
		bT = gP
		goto A
	}
	ei = 0
	m.StepsLeft = b - 1
	m8 = Fn1015(m, af, 8505038)
	a = m.M
	b = m.StepsLeft
	if m8 == ei {
		bT = ei
		goto A
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if m9 != 110 {
		goto bn
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if na != 111 {
		goto bn
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if nb == 0 {
		bT = ei
		goto A
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bS))) = gO
	nc = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, nc, 8637328, bS)
	a = m.M
	b = m.StepsLeft
	goto c1
c2:
	gR = 1
	m.StepsLeft = b - 1
	ne = Fn1015(m, ag, 8500503)
	a = m.M
	b = m.StepsLeft
	if ne == 0 {
		bV = gR
		goto B
	}
	m.StepsLeft = b - 1
	nf = Fn1015(m, ag, 8444136)
	a = m.M
	b = m.StepsLeft
	if nf == 0 {
		bV = gR
		goto B
	}
	ej = 0
	m.StepsLeft = b - 1
	ng = Fn1015(m, ag, 8505038)
	a = m.M
	b = m.StepsLeft
	if ng == ej {
		bV = ej
		goto B
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if nh != 110 {
		goto bo
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if ni != 111 {
		goto bo
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if nj == 0 {
		bV = ej
		goto B
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bU))) = gQ
	nk = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, nk, 8637328, bU)
	a = m.M
	b = m.StepsLeft
	goto c3
c4:
	gT = 1
	m.StepsLeft = b - 1
	nm = Fn1015(m, ah, 8500503)
	a = m.M
	b = m.StepsLeft
	if nm == 0 {
		bX = gT
		goto C
	}
	m.StepsLeft = b - 1
	nn = Fn1015(m, ah, 8444136)
	a = m.M
	b = m.StepsLeft
	if nn == 0 {
		bX = gT
		goto C
	}
	ek = 0
	m.StepsLeft = b - 1
	no = Fn1015(m, ah, 8505038)
	a = m.M
	b = m.StepsLeft
	if no == ek {
		bX = ek
		goto C
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if np != 110 {
		goto bp
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if nq != 111 {
		goto bp
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	if nr == 0 {
		bX = ek
		goto C
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(bW))) = gS
	ns = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, ns, 8637328, bW)
	a = m.M
	b = m.StepsLeft
	goto c5
c6:
	gV = 1
	m.StepsLeft = b - 1
	nu = Fn1015(m, ai, 8500503)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		bZ = gV
		goto D
	}
	m.StepsLeft = b - 1
	nv = Fn1015(m, ai, 8444136)
	a = m.M
	b = m.StepsLeft
	if nv == 0 {
		bZ = gV
		goto D
	}
	el = 0
	m.StepsLeft = b - 1
	nw = Fn1015(m, ai, 8505038)
	a = m.M
	b = m.StepsLeft
	if nw == el {
		bZ = el
		goto D
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if nx != 110 {
		goto bq
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if ny != 111 {
		goto bq
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	if nz == 0 {
		bZ = el
		goto D
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(bY))) = gU
	nA = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, nA, 8637328, bY)
	a = m.M
	b = m.StepsLeft
	goto c7
c8:
	gX = 1
	m.StepsLeft = b - 1
	nC = Fn1015(m, aj, 8500503)
	a = m.M
	b = m.StepsLeft
	if nC == 0 {
		b1 = gX
		goto E
	}
	m.StepsLeft = b - 1
	nD = Fn1015(m, aj, 8444136)
	a = m.M
	b = m.StepsLeft
	if nD == 0 {
		b1 = gX
		goto E
	}
	em = 0
	m.StepsLeft = b - 1
	nE = Fn1015(m, aj, 8505038)
	a = m.M
	b = m.StepsLeft
	if nE == em {
		b1 = em
		goto E
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if nF != 110 {
		goto br
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if nG != 111 {
		goto br
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	if nH == 0 {
		b1 = em
		goto E
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b0))) = gW
	nI = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, nI, 8637328, b0)
	a = m.M
	b = m.StepsLeft
	goto c9
da:
	gZ = 1
	m.StepsLeft = b - 1
	nK = Fn1015(m, ak, 8500503)
	a = m.M
	b = m.StepsLeft
	if nK == 0 {
		b3 = gZ
		goto F
	}
	m.StepsLeft = b - 1
	nL = Fn1015(m, ak, 8444136)
	a = m.M
	b = m.StepsLeft
	if nL == 0 {
		b3 = gZ
		goto F
	}
	en = 0
	m.StepsLeft = b - 1
	nM = Fn1015(m, ak, 8505038)
	a = m.M
	b = m.StepsLeft
	if nM == en {
		b3 = en
		goto F
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if nN != 110 {
		goto bs
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if nO != 111 {
		goto bs
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if nP == 0 {
		b3 = en
		goto F
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b2))) = gY
	nQ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, nQ, 8637328, b2)
	a = m.M
	b = m.StepsLeft
	goto db
dc:
	g1 = 1
	m.StepsLeft = b - 1
	nS = Fn1015(m, al, 8500503)
	a = m.M
	b = m.StepsLeft
	if nS == 0 {
		b5 = g1
		goto G
	}
	m.StepsLeft = b - 1
	nT = Fn1015(m, al, 8444136)
	a = m.M
	b = m.StepsLeft
	if nT == 0 {
		b5 = g1
		goto G
	}
	eo = 0
	m.StepsLeft = b - 1
	nU = Fn1015(m, al, 8505038)
	a = m.M
	b = m.StepsLeft
	if nU == eo {
		b5 = eo
		goto G
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if nV != 110 {
		goto bt
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if nW != 111 {
		goto bt
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	if nX == 0 {
		b5 = eo
		goto G
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b4))) = g0
	nY = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, nY, 8637328, b4)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	g3 = 1
	m.StepsLeft = b - 1
	n0 = Fn1015(m, am, 8500503)
	a = m.M
	b = m.StepsLeft
	if n0 == 0 {
		b7 = g3
		goto H
	}
	m.StepsLeft = b - 1
	n1 = Fn1015(m, am, 8444136)
	a = m.M
	b = m.StepsLeft
	if n1 == 0 {
		b7 = g3
		goto H
	}
	ep = 0
	m.StepsLeft = b - 1
	n2 = Fn1015(m, am, 8505038)
	a = m.M
	b = m.StepsLeft
	if n2 == ep {
		b7 = ep
		goto H
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if n3 != 110 {
		goto bu
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if n4 != 111 {
		goto bu
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	if n5 == 0 {
		b7 = ep
		goto H
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b6))) = g2
	n6 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, n6, 8637328, b6)
	a = m.M
	b = m.StepsLeft
	goto df
dg:
	g5 = 1
	m.StepsLeft = b - 1
	n8 = Fn1015(m, an, 8500503)
	a = m.M
	b = m.StepsLeft
	if n8 == 0 {
		b9 = g5
		goto I
	}
	m.StepsLeft = b - 1
	n9 = Fn1015(m, an, 8444136)
	a = m.M
	b = m.StepsLeft
	if n9 == 0 {
		b9 = g5
		goto I
	}
	eq = 0
	m.StepsLeft = b - 1
	oa = Fn1015(m, an, 8505038)
	a = m.M
	b = m.StepsLeft
	if oa == eq {
		b9 = eq
		goto I
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ob != 110 {
		goto bv
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if oc != 111 {
		goto bv
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if od == 0 {
		b9 = eq
		goto I
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b8))) = g4
	oe = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, oe, 8637328, b8)
	a = m.M
	b = m.StepsLeft
	goto dh
di:
	g7 = 1
	m.StepsLeft = b - 1
	og = Fn1015(m, ao, 8500503)
	a = m.M
	b = m.StepsLeft
	if og == 0 {
		cb = g7
		goto J
	}
	m.StepsLeft = b - 1
	oh = Fn1015(m, ao, 8444136)
	a = m.M
	b = m.StepsLeft
	if oh == 0 {
		cb = g7
		goto J
	}
	er = 0
	m.StepsLeft = b - 1
	oi = Fn1015(m, ao, 8505038)
	a = m.M
	b = m.StepsLeft
	if oi == er {
		cb = er
		goto J
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if oj != 110 {
		goto bw
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if ok != 111 {
		goto bw
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	if ol == 0 {
		cb = er
		goto J
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ca))) = g6
	om = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, om, 8637328, ca)
	a = m.M
	b = m.StepsLeft
	goto dj
dk:
	g9 = 1
	m.StepsLeft = b - 1
	oo = Fn1015(m, ap, 8500503)
	a = m.M
	b = m.StepsLeft
	if oo == 0 {
		cd = g9
		goto K
	}
	m.StepsLeft = b - 1
	op = Fn1015(m, ap, 8444136)
	a = m.M
	b = m.StepsLeft
	if op == 0 {
		cd = g9
		goto K
	}
	es = 0
	m.StepsLeft = b - 1
	oq = Fn1015(m, ap, 8505038)
	a = m.M
	b = m.StepsLeft
	if oq == es {
		cd = es
		goto K
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if or != 110 {
		goto bx
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if os != 111 {
		goto bx
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if ot == 0 {
		cd = es
		goto K
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(cc))) = g8
	ou = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, ou, 8637328, cc)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ox = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ow + (ce + (ox - oy))
	goto dn
do:
	oF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	oG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(he))) = oF + (cf + (oG - oH))
	goto dp
dq:
	oO = *(*int32)(unsafe.Add(a, uint32(f)+104))
	oP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(hh))) = oO + (cg + (oP - oQ))
	goto dr
ds:
	oX = *(*int32)(unsafe.Add(a, uint32(g)+104))
	oY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(hk))) = oX + (ch + (oY - oZ))
	goto dt
du:
	ho = 1
	m.StepsLeft = b - 1
	o6 = Fn1015(m, aq, 8500503)
	a = m.M
	b = m.StepsLeft
	if o6 == 0 {
		cj = ho
		goto L
	}
	m.StepsLeft = b - 1
	o7 = Fn1015(m, aq, 8444136)
	a = m.M
	b = m.StepsLeft
	if o7 == 0 {
		cj = ho
		goto L
	}
	eB = 0
	m.StepsLeft = b - 1
	o8 = Fn1015(m, aq, 8505038)
	a = m.M
	b = m.StepsLeft
	if o8 == eB {
		cj = eB
		goto L
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if o9 != 110 {
		goto by
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if pa != 111 {
		goto by
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if pb == 0 {
		cj = eB
		goto L
	}
by:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ci))) = hn
	pc = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, pc, 8637328, ci)
	a = m.M
	b = m.StepsLeft
	goto dv
dw:
	pe = *(*int32)(unsafe.Add(a, uint32(h)+104))
	pf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(hp))) = pe + (ck + (pf - pg))
	goto dx
dy:
	pn = *(*int32)(unsafe.Add(a, uint32(i)+104))
	po = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(hs))) = pn + (cl + (po - pp))
	goto dz
dA:
	pw = *(*int32)(unsafe.Add(a, uint32(j)+104))
	px = *(*int32)(unsafe.Add(a, uint32(j)+4))
	py = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(hv))) = pw + (cm + (px - py))
	goto dB
dC:
	pF = *(*int32)(unsafe.Add(a, uint32(k)+104))
	pG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(hz))) = pF + (cn + (pG - pH))
	goto dD
dE:
	pO = *(*int32)(unsafe.Add(a, uint32(l)+104))
	pP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(hC))) = pO + (co + (pP - pQ))
	goto dF
dG:
	pX = *(*int32)(unsafe.Add(a, uint32(n)+104))
	pY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(hF))) = pX + (cp + (pY - pZ))
	goto dH
dI:
	hJ = 1
	m.StepsLeft = b - 1
	p6 = Fn1015(m, ar, 8500503)
	a = m.M
	b = m.StepsLeft
	if p6 == 0 {
		cr = hJ
		goto M
	}
	m.StepsLeft = b - 1
	p7 = Fn1015(m, ar, 8444136)
	a = m.M
	b = m.StepsLeft
	if p7 == 0 {
		cr = hJ
		goto M
	}
	eO = 0
	m.StepsLeft = b - 1
	p8 = Fn1015(m, ar, 8505038)
	a = m.M
	b = m.StepsLeft
	if p8 == eO {
		cr = eO
		goto M
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if p9 != 110 {
		goto bz
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if qa != 111 {
		goto bz
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if qb == 0 {
		cr = eO
		goto M
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(cq))) = hI
	qc = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, qc, 8637328, cq)
	a = m.M
	b = m.StepsLeft
	goto dJ
dK:
	qe = *(*int32)(unsafe.Add(a, uint32(o)+104))
	qf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(hK))) = qe + (cs + (qf - qg))
	goto dL
dM:
	qn = *(*int32)(unsafe.Add(a, uint32(p)+104))
	qo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(hN))) = qn + (ct + (qo - qp))
	goto dN
dO:
	qw = *(*int32)(unsafe.Add(a, uint32(q)+104))
	qx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qw + (cu + (qx - qy))
	goto dP
dQ:
	qF = *(*int32)(unsafe.Add(a, uint32(r)+104))
	qG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(hT))) = qF + (cv + (qG - qH))
	goto dR
dS:
	qO = *(*int32)(unsafe.Add(a, uint32(s)+104))
	qP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(hW))) = qO + (cw + (qP - qQ))
	goto dT
dU:
	qX = *(*int32)(unsafe.Add(a, uint32(t)+104))
	qY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qX + (cx + (qY - qZ))
	goto dV
dW:
	q6 = *(*int32)(unsafe.Add(a, uint32(u)+104))
	q7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	*(*int32)(unsafe.Add(a, uint32(h2))) = q6 + (cy + (q7 - q8))
	goto dX
dY:
	rf = *(*int32)(unsafe.Add(a, uint32(v)+104))
	rg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(h5))) = rf + (cz + (rg - rh))
	goto dZ
d0:
	ro = *(*int32)(unsafe.Add(a, uint32(w)+104))
	rp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ro + (cA + (rp - rq))
	goto d1
d2:
	rx = *(*int32)(unsafe.Add(a, uint32(x)+104))
	ry = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(x)+40))
	*(*int32)(unsafe.Add(a, uint32(ib))) = rx + (cB + (ry - rz))
	goto d3
d4:
	rG = *(*int32)(unsafe.Add(a, uint32(y)+104))
	rH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(y)+40))
	*(*int32)(unsafe.Add(a, uint32(ie))) = rG + (cC + (rH - rI))
	goto d5
d6:
	rP = *(*int32)(unsafe.Add(a, uint32(z)+104))
	rQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(z)+40))
	*(*int32)(unsafe.Add(a, uint32(ii))) = rP + (cD + (rQ - rR))
	goto d7
d8:
	rY = *(*int32)(unsafe.Add(a, uint32(A)+104))
	rZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(il))) = rY + (cE + (rZ - r0))
	goto d9
ea:
	r7 = *(*int32)(unsafe.Add(a, uint32(B)+104))
	r8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	*(*int32)(unsafe.Add(a, uint32(io))) = r7 + (cF + (r8 - r9))
	goto eb
ec:
	is = 1
	m.StepsLeft = b - 1
	sg = Fn1015(m, as, 8500503)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		cH = is
		goto N
	}
	m.StepsLeft = b - 1
	sh = Fn1015(m, as, 8444136)
	a = m.M
	b = m.StepsLeft
	if sh == 0 {
		cH = is
		goto N
	}
	fh = 0
	m.StepsLeft = b - 1
	si = Fn1015(m, as, 8505038)
	a = m.M
	b = m.StepsLeft
	if si == fh {
		cH = fh
		goto N
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if sj != 110 {
		goto bA
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if sk != 111 {
		goto bA
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	if sl == 0 {
		cH = fh
		goto N
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(cG))) = ir
	sm = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, sm, 8637328, cG)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	iu = 1
	m.StepsLeft = b - 1
	so = Fn1015(m, at, 8500503)
	a = m.M
	b = m.StepsLeft
	if so == 0 {
		cJ = iu
		goto O
	}
	m.StepsLeft = b - 1
	sp = Fn1015(m, at, 8444136)
	a = m.M
	b = m.StepsLeft
	if sp == 0 {
		cJ = iu
		goto O
	}
	fi = 0
	m.StepsLeft = b - 1
	sq = Fn1015(m, at, 8505038)
	a = m.M
	b = m.StepsLeft
	if sq == fi {
		cJ = fi
		goto O
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if sr != 110 {
		goto bB
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if ss != 111 {
		goto bB
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	if st == 0 {
		cJ = fi
		goto O
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(cI))) = it
	su = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, su, 8637328, cI)
	a = m.M
	b = m.StepsLeft
	goto ef
eg:
	iw = 1
	m.StepsLeft = b - 1
	sw = Fn1015(m, au, 8500503)
	a = m.M
	b = m.StepsLeft
	if sw == 0 {
		cL = iw
		goto P
	}
	m.StepsLeft = b - 1
	sx = Fn1015(m, au, 8444136)
	a = m.M
	b = m.StepsLeft
	if sx == 0 {
		cL = iw
		goto P
	}
	fj = 0
	m.StepsLeft = b - 1
	sy = Fn1015(m, au, 8505038)
	a = m.M
	b = m.StepsLeft
	if sy == fj {
		cL = fj
		goto P
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if sz != 110 {
		goto bC
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if sA != 111 {
		goto bC
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	if sB == 0 {
		cL = fj
		goto P
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(cK))) = iv
	sC = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, sC, 8637328, cK)
	a = m.M
	b = m.StepsLeft
	goto eh
ei:
	iy = 1
	m.StepsLeft = b - 1
	sE = Fn1015(m, av, 8500503)
	a = m.M
	b = m.StepsLeft
	if sE == 0 {
		cN = iy
		goto Q
	}
	m.StepsLeft = b - 1
	sF = Fn1015(m, av, 8444136)
	a = m.M
	b = m.StepsLeft
	if sF == 0 {
		cN = iy
		goto Q
	}
	fk = 0
	m.StepsLeft = b - 1
	sG = Fn1015(m, av, 8505038)
	a = m.M
	b = m.StepsLeft
	if sG == fk {
		cN = fk
		goto Q
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if sH != 110 {
		goto bD
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if sI != 111 {
		goto bD
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	if sJ == 0 {
		cN = fk
		goto Q
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(cM))) = ix
	sK = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, sK, 8637328, cM)
	a = m.M
	b = m.StepsLeft
	goto ej
ek:
	iA = 1
	m.StepsLeft = b - 1
	sM = Fn1015(m, aw, 8500503)
	a = m.M
	b = m.StepsLeft
	if sM == 0 {
		cP = iA
		goto R
	}
	m.StepsLeft = b - 1
	sN = Fn1015(m, aw, 8444136)
	a = m.M
	b = m.StepsLeft
	if sN == 0 {
		cP = iA
		goto R
	}
	fl = 0
	m.StepsLeft = b - 1
	sO = Fn1015(m, aw, 8505038)
	a = m.M
	b = m.StepsLeft
	if sO == fl {
		cP = fl
		goto R
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if sP != 110 {
		goto bE
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	if sQ != 111 {
		goto bE
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if sR == 0 {
		cP = fl
		goto R
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(cO))) = iz
	sS = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, sS, 8637328, cO)
	a = m.M
	b = m.StepsLeft
	goto el
em:
	iC = 1
	m.StepsLeft = b - 1
	sU = Fn1015(m, ax, 8500503)
	a = m.M
	b = m.StepsLeft
	if sU == 0 {
		cR = iC
		goto S
	}
	m.StepsLeft = b - 1
	sV = Fn1015(m, ax, 8444136)
	a = m.M
	b = m.StepsLeft
	if sV == 0 {
		cR = iC
		goto S
	}
	fm = 0
	m.StepsLeft = b - 1
	sW = Fn1015(m, ax, 8505038)
	a = m.M
	b = m.StepsLeft
	if sW == fm {
		cR = fm
		goto S
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if sX != 110 {
		goto bF
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if sY != 111 {
		goto bF
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if sZ == 0 {
		cR = fm
		goto S
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cQ))) = iB
	s0 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, s0, 8637328, cQ)
	a = m.M
	b = m.StepsLeft
	goto en
eo:
	iE = 1
	m.StepsLeft = b - 1
	s2 = Fn1015(m, ay, 8500503)
	a = m.M
	b = m.StepsLeft
	if s2 == 0 {
		cT = iE
		goto T
	}
	m.StepsLeft = b - 1
	s3 = Fn1015(m, ay, 8444136)
	a = m.M
	b = m.StepsLeft
	if s3 == 0 {
		cT = iE
		goto T
	}
	fn = 0
	m.StepsLeft = b - 1
	s4 = Fn1015(m, ay, 8505038)
	a = m.M
	b = m.StepsLeft
	if s4 == fn {
		cT = fn
		goto T
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if s5 != 110 {
		goto bG
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if s6 != 111 {
		goto bG
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if s7 == 0 {
		cT = fn
		goto T
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(cS))) = iD
	s8 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, s8, 8637328, cS)
	a = m.M
	b = m.StepsLeft
	goto ep
eq:
	iG = 1
	m.StepsLeft = b - 1
	ta = Fn1015(m, az, 8500503)
	a = m.M
	b = m.StepsLeft
	if ta == 0 {
		cV = iG
		goto U
	}
	m.StepsLeft = b - 1
	tb = Fn1015(m, az, 8444136)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		cV = iG
		goto U
	}
	fo = 0
	m.StepsLeft = b - 1
	tc = Fn1015(m, az, 8505038)
	a = m.M
	b = m.StepsLeft
	if tc == fo {
		cV = fo
		goto U
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if td != 110 {
		goto bH
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if te != 111 {
		goto bH
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	if tf == 0 {
		cV = fo
		goto U
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(cU))) = iF
	tg = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, tg, 8637328, cU)
	a = m.M
	b = m.StepsLeft
	goto er
es:
	iI = 1
	m.StepsLeft = b - 1
	ti = Fn1015(m, aA, 8500503)
	a = m.M
	b = m.StepsLeft
	if ti == 0 {
		cX = iI
		goto V
	}
	m.StepsLeft = b - 1
	tj = Fn1015(m, aA, 8444136)
	a = m.M
	b = m.StepsLeft
	if tj == 0 {
		cX = iI
		goto V
	}
	fp = 0
	m.StepsLeft = b - 1
	tk = Fn1015(m, aA, 8505038)
	a = m.M
	b = m.StepsLeft
	if tk == fp {
		cX = fp
		goto V
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if tl != 110 {
		goto bI
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if tm != 111 {
		goto bI
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	if tn == 0 {
		cX = fp
		goto V
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(cW))) = iH
	to = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, to, 8637328, cW)
	a = m.M
	b = m.StepsLeft
	goto et
eu:
	tq = *(*int32)(unsafe.Add(a, uint32(C)+104))
	tr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ts = *(*int32)(unsafe.Add(a, uint32(C)+40))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = tq + (cY + (tr - ts))
	goto ev
ew:
	tz = *(*int32)(unsafe.Add(a, uint32(D)+104))
	tA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(iL))) = tz + (cZ + (tA - tB))
	goto ex
ey:
	iO = 1
	m.StepsLeft = b - 1
	tI = Fn1015(m, aB, 8500503)
	a = m.M
	b = m.StepsLeft
	if tI == 0 {
		c1 = iO
		goto W
	}
	m.StepsLeft = b - 1
	tJ = Fn1015(m, aB, 8444136)
	a = m.M
	b = m.StepsLeft
	if tJ == 0 {
		c1 = iO
		goto W
	}
	fv = 0
	m.StepsLeft = b - 1
	tK = Fn1015(m, aB, 8505038)
	a = m.M
	b = m.StepsLeft
	if tK == fv {
		c1 = fv
		goto W
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if tL != 110 {
		goto bJ
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if tM != 111 {
		goto bJ
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+2)))
	if tN == 0 {
		c1 = fv
		goto W
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(c0))) = iN
	tO = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, tO, 8637328, c0)
	a = m.M
	b = m.StepsLeft
	goto ez
eA:
	iQ = 1
	m.StepsLeft = b - 1
	tQ = Fn1015(m, aC, 8500503)
	a = m.M
	b = m.StepsLeft
	if tQ == 0 {
		c3 = iQ
		goto X
	}
	m.StepsLeft = b - 1
	tR = Fn1015(m, aC, 8444136)
	a = m.M
	b = m.StepsLeft
	if tR == 0 {
		c3 = iQ
		goto X
	}
	fw = 0
	m.StepsLeft = b - 1
	tS = Fn1015(m, aC, 8505038)
	a = m.M
	b = m.StepsLeft
	if tS == fw {
		c3 = fw
		goto X
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if tT != 110 {
		goto bK
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if tU != 111 {
		goto bK
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	if tV == 0 {
		c3 = fw
		goto X
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(c2))) = iP
	tW = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, tW, 8637328, c2)
	a = m.M
	b = m.StepsLeft
	goto eB
eC:
	iS = 1
	m.StepsLeft = b - 1
	tY = Fn1015(m, aD, 8500503)
	a = m.M
	b = m.StepsLeft
	if tY == 0 {
		c5 = iS
		goto Y
	}
	m.StepsLeft = b - 1
	tZ = Fn1015(m, aD, 8444136)
	a = m.M
	b = m.StepsLeft
	if tZ == 0 {
		c5 = iS
		goto Y
	}
	fx = 0
	m.StepsLeft = b - 1
	t0 = Fn1015(m, aD, 8505038)
	a = m.M
	b = m.StepsLeft
	if t0 == fx {
		c5 = fx
		goto Y
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if t1 != 110 {
		goto bL
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if t2 != 111 {
		goto bL
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	if t3 == 0 {
		c5 = fx
		goto Y
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(c4))) = iR
	t4 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, t4, 8637328, c4)
	a = m.M
	b = m.StepsLeft
	goto eD
eE:
	iU = 1
	m.StepsLeft = b - 1
	t6 = Fn1015(m, aE, 8500503)
	a = m.M
	b = m.StepsLeft
	if t6 == 0 {
		c7 = iU
		goto Z
	}
	m.StepsLeft = b - 1
	t7 = Fn1015(m, aE, 8444136)
	a = m.M
	b = m.StepsLeft
	if t7 == 0 {
		c7 = iU
		goto Z
	}
	fy = 0
	m.StepsLeft = b - 1
	t8 = Fn1015(m, aE, 8505038)
	a = m.M
	b = m.StepsLeft
	if t8 == fy {
		c7 = fy
		goto Z
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if t9 != 110 {
		goto bM
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if ua != 111 {
		goto bM
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if ub == 0 {
		c7 = fy
		goto Z
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(c6))) = iT
	uc = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, uc, 8637328, c6)
	a = m.M
	b = m.StepsLeft
	goto eF
eG:
	iW = 1
	m.StepsLeft = b - 1
	ue = Fn1015(m, aF, 8500503)
	a = m.M
	b = m.StepsLeft
	if ue == 0 {
		c9 = iW
		goto aa
	}
	m.StepsLeft = b - 1
	uf = Fn1015(m, aF, 8444136)
	a = m.M
	b = m.StepsLeft
	if uf == 0 {
		c9 = iW
		goto aa
	}
	fz = 0
	m.StepsLeft = b - 1
	ug = Fn1015(m, aF, 8505038)
	a = m.M
	b = m.StepsLeft
	if ug == fz {
		c9 = fz
		goto aa
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if uh != 110 {
		goto bN
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if ui != 111 {
		goto bN
	}
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	if uj == 0 {
		c9 = fz
		goto aa
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(c8))) = iV
	uk = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, uk, 8637328, c8)
	a = m.M
	b = m.StepsLeft
	goto eH
eI:
	iY = 1
	m.StepsLeft = b - 1
	um = Fn1015(m, aG, 8500503)
	a = m.M
	b = m.StepsLeft
	if um == 0 {
		db = iY
		goto ab
	}
	m.StepsLeft = b - 1
	un = Fn1015(m, aG, 8444136)
	a = m.M
	b = m.StepsLeft
	if un == 0 {
		db = iY
		goto ab
	}
	fA = 0
	m.StepsLeft = b - 1
	uo = Fn1015(m, aG, 8505038)
	a = m.M
	b = m.StepsLeft
	if uo == fA {
		db = fA
		goto ab
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if up != 110 {
		goto bO
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if uq != 111 {
		goto bO
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if ur == 0 {
		db = fA
		goto ab
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(da))) = iX
	us = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, us, 8637328, da)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	i0 = 1
	m.StepsLeft = b - 1
	uu = Fn1015(m, aH, 8500503)
	a = m.M
	b = m.StepsLeft
	if uu == 0 {
		dd = i0
		goto ac
	}
	m.StepsLeft = b - 1
	uv = Fn1015(m, aH, 8444136)
	a = m.M
	b = m.StepsLeft
	if uv == 0 {
		dd = i0
		goto ac
	}
	fB = 0
	m.StepsLeft = b - 1
	uw = Fn1015(m, aH, 8505038)
	a = m.M
	b = m.StepsLeft
	if uw == fB {
		dd = fB
		goto ac
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if ux != 110 {
		goto bP
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if uy != 111 {
		goto bP
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	if uz == 0 {
		dd = fB
		goto ac
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(dc))) = iZ
	uA = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, uA, 8637328, dc)
	a = m.M
	b = m.StepsLeft
	goto eL
eM:
	i2 = 1
	m.StepsLeft = b - 1
	uC = Fn1015(m, aI, 8500503)
	a = m.M
	b = m.StepsLeft
	if uC == 0 {
		df = i2
		goto ad
	}
	m.StepsLeft = b - 1
	uD = Fn1015(m, aI, 8444136)
	a = m.M
	b = m.StepsLeft
	if uD == 0 {
		df = i2
		goto ad
	}
	fC = 0
	m.StepsLeft = b - 1
	uE = Fn1015(m, aI, 8505038)
	a = m.M
	b = m.StepsLeft
	if uE == fC {
		df = fC
		goto ad
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uF != 110 {
		goto bQ
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if uG != 111 {
		goto bQ
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	if uH == 0 {
		df = fC
		goto ad
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(de))) = i1
	uI = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, uI, 8637328, de)
	a = m.M
	b = m.StepsLeft
	goto eN
eO:
	i4 = 1
	m.StepsLeft = b - 1
	uK = Fn1015(m, aJ, 8500503)
	a = m.M
	b = m.StepsLeft
	if uK == 0 {
		dh = i4
		goto ae
	}
	m.StepsLeft = b - 1
	uL = Fn1015(m, aJ, 8444136)
	a = m.M
	b = m.StepsLeft
	if uL == 0 {
		dh = i4
		goto ae
	}
	fD = 0
	m.StepsLeft = b - 1
	uM = Fn1015(m, aJ, 8505038)
	a = m.M
	b = m.StepsLeft
	if uM == fD {
		dh = fD
		goto ae
	}
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uN != 110 {
		goto bR
	}
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if uO != 111 {
		goto bR
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	if uP == 0 {
		dh = fD
		goto ae
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(dg))) = i3
	uQ = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, uQ, 8637328, dg)
	a = m.M
	b = m.StepsLeft
	goto eP
eQ:
	i6 = 1
	m.StepsLeft = b - 1
	uS = Fn1015(m, aK, 8500503)
	a = m.M
	b = m.StepsLeft
	if uS == 0 {
		dj = i6
		goto af
	}
	m.StepsLeft = b - 1
	uT = Fn1015(m, aK, 8444136)
	a = m.M
	b = m.StepsLeft
	if uT == 0 {
		dj = i6
		goto af
	}
	fE = 0
	m.StepsLeft = b - 1
	uU = Fn1015(m, aK, 8505038)
	a = m.M
	b = m.StepsLeft
	if uU == fE {
		dj = fE
		goto af
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uV != 110 {
		goto bS
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if uW != 111 {
		goto bS
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	if uX == 0 {
		dj = fE
		goto af
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(di))) = i5
	uY = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, uY, 8637328, di)
	a = m.M
	b = m.StepsLeft
	goto eR
eS:
	i8 = 1
	m.StepsLeft = b - 1
	u0 = Fn1015(m, aL, 8500503)
	a = m.M
	b = m.StepsLeft
	if u0 == 0 {
		dl = i8
		goto ag
	}
	m.StepsLeft = b - 1
	u1 = Fn1015(m, aL, 8444136)
	a = m.M
	b = m.StepsLeft
	if u1 == 0 {
		dl = i8
		goto ag
	}
	fF = 0
	m.StepsLeft = b - 1
	u2 = Fn1015(m, aL, 8505038)
	a = m.M
	b = m.StepsLeft
	if u2 == fF {
		dl = fF
		goto ag
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if u3 != 110 {
		goto bT
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if u4 != 111 {
		goto bT
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	if u5 == 0 {
		dl = fF
		goto ag
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(dk))) = i7
	u6 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, u6, 8637328, dk)
	a = m.M
	b = m.StepsLeft
	goto eT
eU:
	ja = 1
	m.StepsLeft = b - 1
	u8 = Fn1015(m, aM, 8500503)
	a = m.M
	b = m.StepsLeft
	if u8 == 0 {
		dn = ja
		goto ah
	}
	m.StepsLeft = b - 1
	u9 = Fn1015(m, aM, 8444136)
	a = m.M
	b = m.StepsLeft
	if u9 == 0 {
		dn = ja
		goto ah
	}
	fG = 0
	m.StepsLeft = b - 1
	va = Fn1015(m, aM, 8505038)
	a = m.M
	b = m.StepsLeft
	if va == fG {
		dn = fG
		goto ah
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if vb != 110 {
		goto bU
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if vc != 111 {
		goto bU
	}
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	if vd == 0 {
		dn = fG
		goto ah
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(dm))) = i9
	ve = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, ve, 8637328, dm)
	a = m.M
	b = m.StepsLeft
	goto eV
eW:
	jc = 1
	m.StepsLeft = b - 1
	vg = Fn1015(m, aN, 8500503)
	a = m.M
	b = m.StepsLeft
	if vg == 0 {
		dp = jc
		goto ai
	}
	m.StepsLeft = b - 1
	vh = Fn1015(m, aN, 8444136)
	a = m.M
	b = m.StepsLeft
	if vh == 0 {
		dp = jc
		goto ai
	}
	fH = 0
	m.StepsLeft = b - 1
	vi = Fn1015(m, aN, 8505038)
	a = m.M
	b = m.StepsLeft
	if vi == fH {
		dp = fH
		goto ai
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if vj != 110 {
		goto bV
	}
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if vk != 111 {
		goto bV
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	if vl == 0 {
		dp = fH
		goto ai
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(do))) = jb
	vm = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, vm, 8637328, do)
	a = m.M
	b = m.StepsLeft
	goto eX
eY:
	je = 1
	m.StepsLeft = b - 1
	vo = Fn1015(m, aO, 8500503)
	a = m.M
	b = m.StepsLeft
	if vo == 0 {
		dr = je
		goto aj
	}
	m.StepsLeft = b - 1
	vp = Fn1015(m, aO, 8444136)
	a = m.M
	b = m.StepsLeft
	if vp == 0 {
		dr = je
		goto aj
	}
	fI = 0
	m.StepsLeft = b - 1
	vq = Fn1015(m, aO, 8505038)
	a = m.M
	b = m.StepsLeft
	if vq == fI {
		dr = fI
		goto aj
	}
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if vr != 110 {
		goto bW
	}
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if vs != 111 {
		goto bW
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	if vt == 0 {
		dr = fI
		goto aj
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(dq))) = jd
	vu = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, vu, 8637328, dq)
	a = m.M
	b = m.StepsLeft
	goto eZ
e0:
	jg = 1
	m.StepsLeft = b - 1
	vw = Fn1015(m, aP, 8500503)
	a = m.M
	b = m.StepsLeft
	if vw == 0 {
		dt = jg
		goto ak
	}
	m.StepsLeft = b - 1
	vx = Fn1015(m, aP, 8444136)
	a = m.M
	b = m.StepsLeft
	if vx == 0 {
		dt = jg
		goto ak
	}
	fJ = 0
	m.StepsLeft = b - 1
	vy = Fn1015(m, aP, 8505038)
	a = m.M
	b = m.StepsLeft
	if vy == fJ {
		dt = fJ
		goto ak
	}
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if vz != 110 {
		goto bX
	}
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if vA != 111 {
		goto bX
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	if vB == 0 {
		dt = fJ
		goto ak
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ds))) = jf
	vC = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, vC, 8637328, ds)
	a = m.M
	b = m.StepsLeft
	goto e1
e2:
	ji = 1
	m.StepsLeft = b - 1
	vE = Fn1015(m, aQ, 8500503)
	a = m.M
	b = m.StepsLeft
	if vE == 0 {
		dv = ji
		goto al
	}
	m.StepsLeft = b - 1
	vF = Fn1015(m, aQ, 8444136)
	a = m.M
	b = m.StepsLeft
	if vF == 0 {
		dv = ji
		goto al
	}
	fK = 0
	m.StepsLeft = b - 1
	vG = Fn1015(m, aQ, 8505038)
	a = m.M
	b = m.StepsLeft
	if vG == fK {
		dv = fK
		goto al
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if vH != 110 {
		goto bY
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	if vI != 111 {
		goto bY
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	if vJ == 0 {
		dv = fK
		goto al
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(du))) = jh
	vK = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, vK, 8637328, du)
	a = m.M
	b = m.StepsLeft
	goto e3
e4:
	jk = 1
	m.StepsLeft = b - 1
	vM = Fn1015(m, aR, 8500503)
	a = m.M
	b = m.StepsLeft
	if vM == 0 {
		dx = jk
		goto am
	}
	m.StepsLeft = b - 1
	vN = Fn1015(m, aR, 8444136)
	a = m.M
	b = m.StepsLeft
	if vN == 0 {
		dx = jk
		goto am
	}
	fL = 0
	m.StepsLeft = b - 1
	vO = Fn1015(m, aR, 8505038)
	a = m.M
	b = m.StepsLeft
	if vO == fL {
		dx = fL
		goto am
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if vP != 110 {
		goto bZ
	}
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if vQ != 111 {
		goto bZ
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	if vR == 0 {
		dx = fL
		goto am
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(dw))) = jj
	vS = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, vS, 8637328, dw)
	a = m.M
	b = m.StepsLeft
	goto e5
e6:
	jm = 1
	m.StepsLeft = b - 1
	vU = Fn1015(m, aS, 8500503)
	a = m.M
	b = m.StepsLeft
	if vU == 0 {
		dz = jm
		goto an
	}
	m.StepsLeft = b - 1
	vV = Fn1015(m, aS, 8444136)
	a = m.M
	b = m.StepsLeft
	if vV == 0 {
		dz = jm
		goto an
	}
	fM = 0
	m.StepsLeft = b - 1
	vW = Fn1015(m, aS, 8505038)
	a = m.M
	b = m.StepsLeft
	if vW == fM {
		dz = fM
		goto an
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if vX != 110 {
		goto b0
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if vY != 111 {
		goto b0
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if vZ == 0 {
		dz = fM
		goto an
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(dy))) = jl
	v0 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, v0, 8637328, dy)
	a = m.M
	b = m.StepsLeft
	goto e7
e8:
	jo = 1
	m.StepsLeft = b - 1
	v2 = Fn1015(m, aT, 8500503)
	a = m.M
	b = m.StepsLeft
	if v2 == 0 {
		dB = jo
		goto ao
	}
	m.StepsLeft = b - 1
	v3 = Fn1015(m, aT, 8444136)
	a = m.M
	b = m.StepsLeft
	if v3 == 0 {
		dB = jo
		goto ao
	}
	fN = 0
	m.StepsLeft = b - 1
	v4 = Fn1015(m, aT, 8505038)
	a = m.M
	b = m.StepsLeft
	if v4 == fN {
		dB = fN
		goto ao
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if v5 != 110 {
		goto b1
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if v6 != 111 {
		goto b1
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if v7 == 0 {
		dB = fN
		goto ao
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(dA))) = jn
	v8 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, v8, 8637328, dA)
	a = m.M
	b = m.StepsLeft
	goto e9
fa:
	jq = 1
	m.StepsLeft = b - 1
	wa = Fn1015(m, aU, 8500503)
	a = m.M
	b = m.StepsLeft
	if wa == 0 {
		dD = jq
		goto ap
	}
	m.StepsLeft = b - 1
	wb = Fn1015(m, aU, 8444136)
	a = m.M
	b = m.StepsLeft
	if wb == 0 {
		dD = jq
		goto ap
	}
	fO = 0
	m.StepsLeft = b - 1
	wc = Fn1015(m, aU, 8505038)
	a = m.M
	b = m.StepsLeft
	if wc == fO {
		dD = fO
		goto ap
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if wd != 110 {
		goto b2
	}
	we = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if we != 111 {
		goto b2
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	if wf == 0 {
		dD = fO
		goto ap
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(dC))) = jp
	wg = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, wg, 8637328, dC)
	a = m.M
	b = m.StepsLeft
	goto fb
fc:
	js = 1
	m.StepsLeft = b - 1
	wi = Fn1015(m, aV, 8500503)
	a = m.M
	b = m.StepsLeft
	if wi == 0 {
		dF = js
		goto aq
	}
	m.StepsLeft = b - 1
	wj = Fn1015(m, aV, 8444136)
	a = m.M
	b = m.StepsLeft
	if wj == 0 {
		dF = js
		goto aq
	}
	fP = 0
	m.StepsLeft = b - 1
	wk = Fn1015(m, aV, 8505038)
	a = m.M
	b = m.StepsLeft
	if wk == fP {
		dF = fP
		goto aq
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if wl != 110 {
		goto b3
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if wm != 111 {
		goto b3
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	if wn == 0 {
		dF = fP
		goto aq
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(dE))) = jr
	wo = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, wo, 8637328, dE)
	a = m.M
	b = m.StepsLeft
	goto fd
fe:
	ju = 1
	m.StepsLeft = b - 1
	wq = Fn1015(m, aW, 8500503)
	a = m.M
	b = m.StepsLeft
	if wq == 0 {
		dH = ju
		goto ar
	}
	m.StepsLeft = b - 1
	wr = Fn1015(m, aW, 8444136)
	a = m.M
	b = m.StepsLeft
	if wr == 0 {
		dH = ju
		goto ar
	}
	fQ = 0
	m.StepsLeft = b - 1
	ws = Fn1015(m, aW, 8505038)
	a = m.M
	b = m.StepsLeft
	if ws == fQ {
		dH = fQ
		goto ar
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if wt != 110 {
		goto b4
	}
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if wu != 111 {
		goto b4
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	if wv == 0 {
		dH = fQ
		goto ar
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(dG))) = jt
	ww = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, ww, 8637328, dG)
	a = m.M
	b = m.StepsLeft
	goto ff
fg:
	jw = 1
	m.StepsLeft = b - 1
	wy = Fn1015(m, aX, 8500503)
	a = m.M
	b = m.StepsLeft
	if wy == 0 {
		dJ = jw
		goto as
	}
	m.StepsLeft = b - 1
	wz = Fn1015(m, aX, 8444136)
	a = m.M
	b = m.StepsLeft
	if wz == 0 {
		dJ = jw
		goto as
	}
	fR = 0
	m.StepsLeft = b - 1
	wA = Fn1015(m, aX, 8505038)
	a = m.M
	b = m.StepsLeft
	if wA == fR {
		dJ = fR
		goto as
	}
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if wB != 110 {
		goto b5
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if wC != 111 {
		goto b5
	}
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	if wD == 0 {
		dJ = fR
		goto as
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(dI))) = jv
	wE = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, wE, 8637328, dI)
	a = m.M
	b = m.StepsLeft
	goto fh
fi:
	jy = 1
	m.StepsLeft = b - 1
	wG = Fn1015(m, aY, 8500503)
	a = m.M
	b = m.StepsLeft
	if wG == 0 {
		dL = jy
		goto at
	}
	m.StepsLeft = b - 1
	wH = Fn1015(m, aY, 8444136)
	a = m.M
	b = m.StepsLeft
	if wH == 0 {
		dL = jy
		goto at
	}
	fS = 0
	m.StepsLeft = b - 1
	wI = Fn1015(m, aY, 8505038)
	a = m.M
	b = m.StepsLeft
	if wI == fS {
		dL = fS
		goto at
	}
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if wJ != 110 {
		goto b6
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if wK != 111 {
		goto b6
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	if wL == 0 {
		dL = fS
		goto at
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(dK))) = jx
	wM = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, wM, 8637328, dK)
	a = m.M
	b = m.StepsLeft
	goto fj
fk:
	jA = 1
	m.StepsLeft = b - 1
	wO = Fn1015(m, aZ, 8500503)
	a = m.M
	b = m.StepsLeft
	if wO == 0 {
		dN = jA
		goto au
	}
	m.StepsLeft = b - 1
	wP = Fn1015(m, aZ, 8444136)
	a = m.M
	b = m.StepsLeft
	if wP == 0 {
		dN = jA
		goto au
	}
	fT = 0
	m.StepsLeft = b - 1
	wQ = Fn1015(m, aZ, 8505038)
	a = m.M
	b = m.StepsLeft
	if wQ == fT {
		dN = fT
		goto au
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if wR != 110 {
		goto b7
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if wS != 111 {
		goto b7
	}
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	if wT == 0 {
		dN = fT
		goto au
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(dM))) = jz
	wU = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, wU, 8637328, dM)
	a = m.M
	b = m.StepsLeft
	goto fl
fm:
	jC = 1
	m.StepsLeft = b - 1
	wW = Fn1015(m, a0, 8500503)
	a = m.M
	b = m.StepsLeft
	if wW == 0 {
		dP = jC
		goto av
	}
	m.StepsLeft = b - 1
	wX = Fn1015(m, a0, 8444136)
	a = m.M
	b = m.StepsLeft
	if wX == 0 {
		dP = jC
		goto av
	}
	fU = 0
	m.StepsLeft = b - 1
	wY = Fn1015(m, a0, 8505038)
	a = m.M
	b = m.StepsLeft
	if wY == fU {
		dP = fU
		goto av
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if wZ != 110 {
		goto b8
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if w0 != 111 {
		goto b8
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	if w1 == 0 {
		dP = fU
		goto av
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(dO))) = jB
	w2 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, w2, 8637328, dO)
	a = m.M
	b = m.StepsLeft
	goto fn
fo:
	jE = 1
	m.StepsLeft = b - 1
	w4 = Fn1015(m, a1, 8500503)
	a = m.M
	b = m.StepsLeft
	if w4 == 0 {
		dR = jE
		goto aw
	}
	m.StepsLeft = b - 1
	w5 = Fn1015(m, a1, 8444136)
	a = m.M
	b = m.StepsLeft
	if w5 == 0 {
		dR = jE
		goto aw
	}
	fV = 0
	m.StepsLeft = b - 1
	w6 = Fn1015(m, a1, 8505038)
	a = m.M
	b = m.StepsLeft
	if w6 == fV {
		dR = fV
		goto aw
	}
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if w7 != 110 {
		goto b9
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	if w8 != 111 {
		goto b9
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	if w9 == 0 {
		dR = fV
		goto aw
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jD
	xa = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, xa, 8637328, dQ)
	a = m.M
	b = m.StepsLeft
	goto fp
}
func Fn5147(m *base.Module, l0 int32) int32 {
	var b, c, j, r, z, A, B, k, n, C, s, t, D, E, F, G int32
	var H, I, u, J, v, K, L, M, N, g, e, l, f, o, h, O int32
	var d, P, p, Q, R, a, i, S, T, U, V, w, W, X, Y, Z int32
	var x, aa, q, ab, y, ac, ad, ae, af, ag int32
	if base.B2i32(uint32(l0-70475) < 3)|base.B2i32(uint32(l0-70471) < 2)|(base.B2i32(uint32(l0-70459) < 10)|base.B2i32(uint32(l0-70453) < 5)) != 0 {
		goto a
	}
	b = l0 & -2
	if base.B2i32(b == 70450)|base.B2i32(uint32(l0-70442) < 7)|(base.B2i32(uint32(l0-70419) < 22)|base.B2i32(uint32(l0-70415) < 2))|base.B2i32(uint32(l0-70405) < 8) != 0 {
		goto a
	}
	c = l0 & -4
	j = 10
	r = 4
	z = 18
	A = 23
	B = 22
	if base.B2i32(c == 70400)|base.B2i32(uint32(l0-70384) < uint32(j))|(base.B2i32(uint32(l0-70320) < 59)|base.B2i32(uint32(l0-70303) < uint32(j)))|(base.B2i32(uint32(l0-70287) < 15)|base.B2i32(uint32(l0-70282) < uint32(r))|(base.B2i32(l0 == 70280)|base.B2i32(uint32(l0-70272) < 7)))|(base.B2i32(uint32(l0-70206) < uint32(r))|base.B2i32(uint32(l0-70163) < 37)|(base.B2i32(l0 == 70108)|base.B2i32(uint32(l0-70144) < uint32(z)))|(base.B2i32(uint32(l0-70094) < 13)|base.B2i32(uint32(l0-70089) < uint32(r))|(base.B2i32(l0 == 70006)|base.B2i32(uint32(l0-70016) < 69))))|(base.B2i32(c == 69956)|base.B2i32(uint32(l0-69968) < 36)|(base.B2i32(uint32(l0-69942) < uint32(j))|base.B2i32(uint32(l0-69888) < 53))|(base.B2i32(uint32(l0-69872) < uint32(j))|base.B2i32(uint32(l0-69840) < 25)|(base.B2i32(l0 == 69826)|base.B2i32(uint32(l0-69759) < 60)))|(base.B2i32(uint32(l0-69734) < 16)|base.B2i32(uint32(l0-69632) < 71)|(base.B2i32(uint32(l0-69600) < uint32(A))|base.B2i32(uint32(l0-69552) < 21))|(base.B2i32(uint32(l0-69488) < uint32(B))|base.B2i32(uint32(l0-69424) < 33)|(base.B2i32(l0 == 69415)|base.B2i32(uint32(l0-69370) < 35)))))|(base.B2i32(b == 69296)|base.B2i32(uint32(l0-69314) < 6)|(base.B2i32(uint32(l0-69291) < 2)|base.B2i32(uint32(l0-69248) < 42))|(base.B2i32(uint32(l0-68975) < uint32(A))|base.B2i32(uint32(l0-68969) < 5)|(base.B2i32(uint32(l0-68928) < 38)|base.B2i32(uint32(l0-68912) < uint32(j))))|(base.B2i32(uint32(l0-68864) < 40)|base.B2i32(uint32(l0&-65-68736) < 51)|(base.B2i32(uint32(l0-68608) < 73)|base.B2i32(uint32(l0-68480) < uint32(z)))|(base.B2i32(uint32(l0-68448) < 19)|base.B2i32(uint32(l0-68416) < uint32(B))|(base.B2i32(uint32(l0-68352) < 54)|base.B2i32(uint32(l0-68297) < 30))))) != 0 {
		goto a
	}
	k = l0 & -8
	n = 29
	C = 3
	s = 2
	t = 26
	D = 22
	E = 19
	F = 23
	G = 6
	H = 52
	I = 7
	u = 15
	J = 11
	v = 36
	K = 30
	if base.B2i32(k == 68288)|base.B2i32(uint32(l0-68224) < uint32(n))|(base.B2i32(l0 == 68159)|base.B2i32(uint32(l0-68192) < uint32(n)))|(base.B2i32(uint32(l0-68152) < uint32(C))|base.B2i32(uint32(l0-68121) < uint32(n))|(base.B2i32(uint32(l0-68117) < uint32(C))|base.B2i32(uint32(l0-68108) < 8)))|(base.B2i32(c == 68096)|base.B2i32(uint32(l0-68101) < uint32(s))|(base.B2i32(b == 68030)|base.B2i32(uint32(l0-67968) < 56))|(base.B2i32(uint32(l0-67904) < uint32(t))|base.B2i32(uint32(l0-67872) < uint32(t))|(base.B2i32(b == 67828)|base.B2i32(uint32(l0-67840) < uint32(D)))))|(base.B2i32(uint32(l0-67808) < uint32(E))|base.B2i32(uint32(l0-67712) < 31)|(base.B2i32(uint32(l0-67680) < uint32(F))|base.B2i32(uint32(l0-67647) < uint32(F)))|(base.B2i32(l0 == 67644)|base.B2i32(uint32(l0-67639) < uint32(s))|(base.B2i32(l0 == 67592)|base.B2i32(uint32(l0-67594) < 44)))|(base.B2i32(uint32(l0-67584) < uint32(G))|base.B2i32(uint32(l0-67506) < 9)|(base.B2i32(uint32(l0-67463) < 42)|base.B2i32(uint32(l0-67456) < uint32(G)))|(base.B2i32(k == 67424)|base.B2i32(uint32(l0-67392) < uint32(D))|(base.B2i32(uint32(l0-67072) < 311)|base.B2i32(uint32(l0-67008) < uint32(H))))))|(base.B2i32(uint32(l0-67003) < uint32(s))|base.B2i32(uint32(l0-66995) < uint32(I))|(base.B2i32(uint32(l0-66979) < uint32(u))|base.B2i32(uint32(l0-66967) < uint32(J)))|(base.B2i32(b == 66964)|base.B2i32(uint32(l0-66956) < uint32(I))|(base.B2i32(uint32(l0-66940) < uint32(u))|base.B2i32(uint32(l0-66928) < uint32(J))))|(base.B2i32(uint32(l0-66864) < uint32(H))|base.B2i32(uint32(l0-66816) < 40)|(base.B2i32(uint32(l0-66776) < uint32(v))|base.B2i32(uint32(l0-66736) < uint32(v)))|(base.B2i32(uint32(l0-66720) < 10)|base.B2i32(uint32(l0-66560) < 158)|(base.B2i32(k == 66504)|base.B2i32(uint32(l0-66513) < 5))))|(base.B2i32(uint32(l0-66464) < uint32(v))|base.B2i32(uint32(l0-66432) < uint32(K))|(base.B2i32(uint32(l0-66384) < 43)|base.B2i32(uint32(l0-66349) < uint32(K)))|(base.B2i32(l0&-32 == 66304)|base.B2i32(l0 == 66272)|(base.B2i32(uint32(l0-66208) < 49)|base.B2i32(uint32(l0-66176) < uint32(n))))|(base.B2i32(l0 == 66045)|base.B2i32(uint32(l0-65856) < 53)|(base.B2i32(uint32(l0-65664) < 123)|base.B2i32(uint32(l0-65616) < 14))|(base.B2i32(b == 65596)|base.B2i32(uint32(l0-65599) < uint32(u))|(base.B2i32(uint32(l0-65576) < uint32(E))|base.B2i32(uint32(l0-65536) < 12))))))|base.B2i32(uint32(l0-65549) < uint32(t)) != 0 {
		goto a
	}
	switch l0 - 70480 {
	case 0, 7:
		goto b
	default:
	}
	if uint32(l0-70528) < 10 {
		goto a
	}
	L = l0 - 70493
	if base.B2i32(uint32(L) < 50)&(base.I32_wrap_i64(int64(base.Ui64(int64(633318713917055))>>(uint(base.I64_extend_i32_u(L))%64)))&1) != 0 {
		goto b
	}
	if base.B2i32(uint32(l0-70544) < 38)|base.B2i32(uint32(l0-70583) < 10) != 0 {
		goto a
	}
	switch l0 - 70594 {
	case 0, 3:
		goto b
	default:
	}
	M = 50
	N = 55
	g = 8
	e = 25
	l = 31
	f = 7
	o = 5
	h = 4
	O = 65
	d = 2
	P = 3
	p = 6
	Q = 23
	R = 46
	a = 10
	i = 9
	S = 17
	T = 57
	U = 75
	V = 45
	w = 30
	W = 22
	X = 44
	Y = 74
	if base.B2i32(uint32(l0-121403) < uint32(M))|base.B2i32(uint32(l0-121344) < uint32(N))|(base.B2i32(uint32(l0-120782) < uint32(M))|base.B2i32(uint32(l0-120772) < uint32(g)))|(base.B2i32(uint32(l0-120746) < uint32(e))|base.B2i32(uint32(l0-120714) < uint32(l))|(base.B2i32(uint32(l0-120688) < uint32(e))|base.B2i32(uint32(l0-120656) < uint32(l))))|(base.B2i32(uint32(l0-120630) < uint32(e))|base.B2i32(uint32(l0-120598) < uint32(l))|(base.B2i32(uint32(l0-120572) < uint32(e))|base.B2i32(uint32(l0-120540) < uint32(l)))|(base.B2i32(uint32(l0-120514) < uint32(e))|base.B2i32(uint32(l0-120488) < uint32(e))|(base.B2i32(uint32(l0-120146) < 340)|base.B2i32(uint32(l0-120138) < uint32(f)))))|(base.B2i32(l0 == 120134)|base.B2i32(uint32(l0-120128) < uint32(o))|(base.B2i32(uint32(l0-120123) < uint32(h))|base.B2i32(uint32(l0-120094) < 28))|(base.B2i32(uint32(l0-120086) < uint32(f))|base.B2i32(uint32(l0-120077) < uint32(g))|(base.B2i32(uint32(l0-120071) < uint32(h))|base.B2i32(uint32(l0-120005) < uint32(O))))|(base.B2i32(l0 == 119995)|base.B2i32(uint32(l0-119997) < uint32(f))|(base.B2i32(uint32(l0-119982) < 12)|base.B2i32(uint32(l0-119977) < uint32(h)))|(base.B2i32(l0 == 119970)|base.B2i32(uint32(l0-119973) < uint32(d))|(base.B2i32(b == 119966)|base.B2i32(uint32(l0-119894) < 71)))))|(base.B2i32(uint32(l0-119808) < 85)|base.B2i32(uint32(l0-119362) < uint32(P))|(base.B2i32(uint32(l0-119210) < uint32(h))|base.B2i32(uint32(l0-119173) < uint32(f)))|(base.B2i32(uint32(l0-119163) < uint32(g))|base.B2i32(uint32(l0-119149) < uint32(p))|(base.B2i32(uint32(l0-119141) < uint32(o))|base.B2i32(uint32(l0-118576) < uint32(Q))))|(base.B2i32(uint32(l0-118528) < uint32(R))|base.B2i32(uint32(l0-118000) < uint32(a))|(base.B2i32(uint32(l0-113821) < uint32(d))|base.B2i32(uint32(l0-113808) < uint32(a)))|(base.B2i32(uint32(l0-113792) < uint32(i))|base.B2i32(uint32(l0-113776) < 13)|(base.B2i32(uint32(l0-113664) < 107)|base.B2i32(uint32(l0-110960) < 396))))|(base.B2i32(c == 110948)|base.B2i32(l0 == 110933)|(base.B2i32(l0 == 110898)|base.B2i32(uint32(l0-110928) < uint32(P)))|(base.B2i32(uint32(l0-110592) < 291)|base.B2i32(uint32(l0-110589) < uint32(d))|(base.B2i32(c == 110576)|base.B2i32(uint32(l0-110581) < uint32(f))))|(base.B2i32(uint32(l0-101760) < 115)|base.B2i32(uint32(l0-101631) < 32)|(base.B2i32(uint32(l0-94208) < 7382)|base.B2i32(uint32(l0-94192) < uint32(f)))|(base.B2i32(b == 94176)|base.B2i32(uint32(l0-94179) < uint32(d))|(base.B2i32(uint32(l0-94095) < uint32(S))|base.B2i32(uint32(l0-94031) < uint32(T)))))))|(base.B2i32(uint32(l0-93952) < uint32(U))|base.B2i32(uint32(l0-93883) < uint32(e))|(base.B2i32(l0&-64 == 93760)|base.B2i32(uint32(l0-93856) < uint32(e)))|(base.B2i32(uint32(l0-93552) < uint32(a))|base.B2i32(uint32(l0-93504) < uint32(V))|(base.B2i32(uint32(l0-93053) < 19)|base.B2i32(uint32(l0-93027) < 21)))|(base.B2i32(c == 92992)|base.B2i32(uint32(l0-93008) < uint32(a))|(base.B2i32(uint32(l0-92928) < uint32(N))|base.B2i32(uint32(l0-92912) < uint32(o)))|(base.B2i32(uint32(l0-92880) < uint32(w))|base.B2i32(uint32(l0-92864) < uint32(a))|(base.B2i32(uint32(l0-92784) < 79)|base.B2i32(uint32(l0-92768) < uint32(a)))))|(base.B2i32(uint32(l0-92736) < uint32(l))|base.B2i32(uint32(l0-92160) < 569)|(base.B2i32(uint32(l0-90368) < 58)|base.B2i32(uint32(l0-82944) < 583))|(base.B2i32(uint32(l0-78944) < 3995)|base.B2i32(uint32(l0-78912) < uint32(W))|(base.B2i32(uint32(l0-77824) < 1072)|base.B2i32(uint32(l0-77712) < 97)))|(base.B2i32(uint32(l0-74880) < 196)|base.B2i32(uint32(l0-74752) < 111)|(base.B2i32(l0 == 73648)|base.B2i32(uint32(l0-73728) < 922))|(base.B2i32(uint32(l0-73552) < 11)|base.B2i32(uint32(l0-73534) < uint32(o))|(base.B2i32(uint32(l0-73490) < 41)|base.B2i32(uint32(l0-73472) < uint32(S))))))|(base.B2i32(uint32(l0-73440) < uint32(Q))|base.B2i32(uint32(l0-73184) < uint32(a))|(base.B2i32(uint32(l0-73136) < uint32(X))|base.B2i32(uint32(l0-73120) < uint32(a)))|(base.B2i32(b == 73104)|base.B2i32(uint32(l0-73107) < uint32(p))|(base.B2i32(uint32(l0-73066) < 37)|base.B2i32(uint32(l0-73063) < uint32(d))))|(base.B2i32(uint32(l0-73056) < uint32(p))|base.B2i32(uint32(l0-73040) < uint32(a))|(base.B2i32(b == 73020)|base.B2i32(uint32(l0-73023) < uint32(i)))|(base.B2i32(l0 == 73018)|base.B2i32(uint32(l0-72971) < uint32(X))|(base.B2i32(b == 72968)|base.B2i32(uint32(l0-72960) < uint32(f)))))|(base.B2i32(uint32(l0-72873) < 14)|base.B2i32(uint32(l0-72850) < uint32(W))|(base.B2i32(uint32(l0-72818) < uint32(w))|base.B2i32(uint32(l0-72784) < uint32(a)))|(base.B2i32(uint32(l0-72760) < uint32(i))|base.B2i32(uint32(l0-72714) < uint32(V))|(base.B2i32(uint32(l0-72704) < uint32(i))|base.B2i32(uint32(l0-72688) < uint32(a))))|(base.B2i32(k == 72544)|base.B2i32(uint32(l0-72640) < 33)|(base.B2i32(l0 == 72349)|base.B2i32(uint32(l0-72368) < 73))|(base.B2i32(l0 == 72263)|base.B2i32(uint32(l0-72272) < uint32(Y))|(base.B2i32(uint32(l0-72192) < 63)|base.B2i32(uint32(l0-72163) < uint32(d))))))))|(base.B2i32(uint32(l0-72154) < uint32(g))|base.B2i32(uint32(l0-72106) < uint32(R))|(base.B2i32(k == 72096)|base.B2i32(uint32(l0-72016) < uint32(a)))|(base.B2i32(uint32(l0-71995) < uint32(i))|base.B2i32(uint32(l0-71991) < uint32(d))|(base.B2i32(uint32(l0-71960) < uint32(w))|base.B2i32(uint32(l0-71957) < uint32(d))))|(base.B2i32(l0 == 71945)|base.B2i32(uint32(l0-71948) < uint32(g))|(base.B2i32(uint32(l0-71935) < uint32(g))|base.B2i32(uint32(l0-71840) < uint32(Y)))|(base.B2i32(uint32(l0-71680) < 59)|base.B2i32(uint32(l0-71488) < uint32(f))|(base.B2i32(uint32(l0-71472) < uint32(a))|base.B2i32(uint32(l0-71453) < 15))))|(base.B2i32(uint32(l0-71424) < 27)|base.B2i32(uint32(l0-71376) < 20)|(base.B2i32(uint32(l0-71360) < uint32(a))|base.B2i32(uint32(l0-71296) < uint32(T)))|(base.B2i32(l0 == 71236)|base.B2i32(uint32(l0-71248) < uint32(a))|(base.B2i32(uint32(l0-71168) < uint32(O))|base.B2i32(uint32(l0-71128) < uint32(p))))|(base.B2i32(uint32(l0-71096) < uint32(i))|base.B2i32(uint32(l0-71040) < 54)|(base.B2i32(l0 == 70855)|base.B2i32(uint32(l0-70864) < uint32(a)))|(base.B2i32(uint32(l0-70784) < 70)|base.B2i32(uint32(l0-70750) < uint32(h))|(base.B2i32(uint32(l0-70736) < uint32(a))|base.B2i32(uint32(l0-70656) < uint32(U))))))|(base.B2i32(uint32(l0-70625) < uint32(d))|base.B2i32(uint32(l0-70599) < uint32(h))|base.B2i32(uint32(l0-70604) < uint32(g)))) != 0 {
		goto a
	}
	Z = l0 - 121461
	if base.B2i32(Z == 0)|base.B2i32(Z == 15) != 0 {
		goto b
	}
	x = 2
	aa = 10
	q = 7
	ab = 15
	y = 31
	ac = 5
	if base.B2i32(uint32(l0-126497) < uint32(x))|base.B2i32(uint32(l0-126469) < 27)|(base.B2i32(c == 126464)|base.B2i32(uint32(l0-125264) < uint32(aa)))|(base.B2i32(uint32(l0-125184) < 76)|base.B2i32(uint32(l0-125136) < uint32(q))|(base.B2i32(uint32(l0-124928) < 197)|base.B2i32(uint32(l0-124912) < uint32(ab))))|(base.B2i32(c == 124904)|base.B2i32(uint32(l0-124909) < uint32(x))|(base.B2i32(b == 124670)|base.B2i32(uint32(l0-124896) < uint32(q)))|(base.B2i32(uint32(l0-124640) < 22)|base.B2i32(uint32(l0-124608) < uint32(y))|(base.B2i32(uint32(l0-124368) < 43)|base.B2i32(uint32(l0-124112) < 42))))|(base.B2i32(uint32(l0-123584) < 58)|base.B2i32(uint32(l0-123536) < uint32(y))|(base.B2i32(l0 == 123214)|base.B2i32(uint32(l0-123200) < uint32(aa)))|(base.B2i32(uint32(l0-123184) < 14)|base.B2i32(uint32(l0-123136) < 45)|(base.B2i32(l0 == 123023)|base.B2i32(uint32(l0-122928) < 62)))|(base.B2i32(uint32(l0-122918) < uint32(ac))|base.B2i32(uint32(l0-122915) < uint32(x))|(base.B2i32(uint32(l0-122907) < uint32(q))|base.B2i32(uint32(l0-122888) < 17))|(base.B2i32(uint32(l0-122880) < uint32(q))|base.B2i32(uint32(l0-122661) < 6)|(base.B2i32(uint32(l0-122624) < uint32(y))|base.B2i32(uint32(l0-121499) < uint32(ac))))))|base.B2i32(uint32(l0-121505) < uint32(ab)) != 0 {
		goto a
	}
	switch l0 - 126500 {
	case 0, 3:
		goto b
	default:
	}
	if base.B2i32(c == 126516)|base.B2i32(uint32(l0-126505) < 10) != 0 {
		goto a
	}
	ad = l0 - 126521
	if base.B2i32(uint32(ad) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(ad))%64)))&1) != 0 {
		goto b
	}
	ae = 10
	af = 17
	ag = 4
	if base.B2i32(uint32(l0-201552) < 8490)|base.B2i32(uint32(l0-196608) < 4939)|(base.B2i32(uint32(l0-194560) < 542)|base.B2i32(uint32(l0-191472) < 622))|(base.B2i32(uint32(l0-183984) < 7473)|base.B2i32(uint32(l0-178208) < 5774)|(base.B2i32(uint32(l0-173824) < 4382)|base.B2i32(uint32(l0-131072) < 42720)))|(base.B2i32(uint32(l0-130032) < uint32(ae))|base.B2i32(uint32(l0-126635) < uint32(af))|(base.B2i32(uint32(l0-126629) < 5)|base.B2i32(uint32(l0-126625) < 3))|(base.B2i32(uint32(l0-126603) < uint32(af))|base.B2i32(uint32(l0-126592) < uint32(ae))|(base.B2i32(l0 == 126590)|base.B2i32(uint32(l0-126585) < uint32(ag)))))|(base.B2i32(c == 126580)|base.B2i32(uint32(l0-126572) < 7)|(base.B2i32(l0 == 126564)|base.B2i32(uint32(l0-126567) < uint32(ag)))) != 0 {
		goto a
	}
	if uint32(l0-126561) < 2 {
		goto b
	}
	return base.B2i32(uint32(l0-917760) < 240)
a:
	return 1
b:
	return 1
}
func Fn5230(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dc, bh, dd, ah, de, df int64
	var f, ai, x, bi, e, C, dg, bj, t, bk, dh, bl, P, u, D, di int32
	var Q, dj, c, dk, bm, dl, aj, bn, ak, dm, dn, do, al, dp, dq, R int32
	var dr, ds, bo, dt, du, dv, S, dw, bp, am, dx, dy, an, bq, ao, dz int32
	var dA, dB, ap, dC, dD, T, dE, dF, br, dG, aq, dH, bs, dI, bt, bu int32
	var E, bv, dJ, ar, bw, as, dK, dL, dM, at, dN, dO, U, dP, dQ, bx int32
	var dR, au, av, by, dS, bz, aw, bA, dT, dU, F, dV, dW, ax, bB, ay int32
	var dX, dY, dZ, az, d0, d1, V, d2, d3, bC, d4, W, d5, d6, bD, d7 int32
	var bE, d8, bF, bG, d9, ea, d, eb, ec, y, aA, ed, bH, bI, bJ, bK int32
	var bL, bM, ee, ef, aB, eg, q, eh, ei, ej, X, ek, el, em, G, en int32
	var bN, aC, eo, ep, bO, eq, bP, er, aD, es, et, eu, ev, ew, bQ, ex int32
	var ey, bR, ez, aE, bS, bT, eA, eB, eC, bU, eD, eE, eF, bV, eG, eH int32
	var aF, eI, eJ, eK, bW, eL, bX, eM, eN, eO, bY, Y, bZ, eP, l, eQ int32
	var aG, eR, eS, eT, eU, eV, aH, b0, eW, b1, eX, h, g, Z, aI, eY int32
	var aJ, b2, eZ, b3, aK, e0, aL, e1, b4, e2, b5, e3, e4, aM, b6, n int32
	var b7, r, e5, e6, e7, e8, e9, fa, H, b8, fb, b9, fc, aN, fd, ca int32
	var fe, cb, s, o, v, ff, cc, i, aa, z, cd, aO, ce, cf, fg, fh int32
	var fi, fj, cg, ch, I, aP, fk, J, ci, cj, ck, aQ, cl, aR, cm, ab int32
	var aS, aT, aU, aV, fl, cn, co, aW, cp, aX, cq, cr, aY, aZ, a0, cs int32
	var fm, a1, ct, a2, cu, a3, a4, a5, cv, cw, w, a6, fn, cx, fo, cy int32
	var a7, fp, fq, cz, cA, fr, fs, cB, ft, cC, cD, fu, fv, cE, fw, fx int32
	var fy, cF, fz, fA, fB, K, L, fC, a8, cG, cH, j, cI, fD, fE, fF int32
	var fG, fH, fI, fJ, ac, A, cJ, fK, p, fL, cK, fM, fN, cL, cM, cN int32
	var fO, fP, fQ, cO, fR, fS, fT, cP, fU, fV, a9, fW, fX, fY, cQ, fZ int32
	var f0, f1, f2, f3, cR, cS, f4, f5, f6, cT, f7, f8, f9, cU, ga, gb int32
	var ba, gc, gd, ge, cV, gf, cW, gg, gh, cX, gi, B, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, cY, k, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, gu, gv, gw, gx, ad, N, O, bb, ae, af, bc, bd int32
	var be, bf, bg, gy, gz, ag, gA, gB, gC, gD, db int32
	dc = l0
	f = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(x)+88)) = uint32(dc)
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = bi
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(ai-8))) = 4294967296
	bj = 12
	t = ai - bj
	*(*int32)(unsafe.Add(a, uint32(t))) = dg + 48
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	bk = ai - 16
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	dh = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(dh)+36)) = t
	bl = *(*int32)(unsafe.Add(a, uint32(e)+112))
	P = *(*int32)(unsafe.Add(a, uint32(bl)+60))
	*(*int32)(unsafe.Add(a, uint32(bl)+60)) = bk
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = x + 88
	di = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Q = di + 72
	dj = m.G0
	c = dj - 384
	m.G0 = c
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dk + bi
	bm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	if dl == f {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(bm)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	S = dv
h:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if dw&32 == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bp&3 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	if am == 0 {
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(am)+68)))
	if dx != 1 {
		goto e
	}
	dy = 2
	*(*uint8)(unsafe.Add(a, uint32(am)+68)) = uint8(dy)
e:
	an = *(*int32)(unsafe.Add(a, uint32(u)+60))
	bq = an & 3
	if 2 <= uint32(bq) {
		goto A
	}
	ap = an & -4
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if dC&1 != 0 {
		goto B
	}
	T = ap
C:
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if dE&1 != 0 {
		goto D
	}
	br = T
E:
	dG = *(*int32)(unsafe.Add(a, uint32(br+32)))
	aq = dG
l:
	dH = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if bs != 0 {
		goto F
	}
	bt = 0
G:
	bu = bt + dH
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = 2
	dJ = *(*int32)(unsafe.Add(a, uint32(E<<(uint(bv)%32))+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dJ
	m.StepsLeft = b - 1
	Fn4321(m, e, l2, 8590640, c+16)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(u)+60))
	bw = ar & 3
	if uint32(bv) <= uint32(bw) {
		goto H
	}
	at = ar & -4
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if dN&1 != 0 {
		goto I
	}
	U = at
J:
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if dP&1 != 0 {
		goto K
	}
	bx = U
L:
	dR = *(*int32)(unsafe.Add(a, uint32(bx+32)))
	au = dR
m:
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if av == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(bu)+1))
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(dS) <= uint32(by) {
		goto n
	}
	bz = av + 8
	if bz != 0 {
		goto M
	}
	aw = 4
N:
	if aw != 0 {
		goto O
	}
	bA = 4
P:
	dT = *(*int32)(unsafe.Add(a, uint32(by<<2+bA)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + 24
	dU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dT & -8
	m.StepsLeft = b - 1
	Fn4323(m, e, u, l2)
	a = m.M
	b = m.StepsLeft
	F = c + 36
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if dV&3 == 2 {
		ad = l3
		N = c
		O = e
		bb = t
		ae = D
		af = F
		bc = x
		bd = C
		be = P
		bf = Q
		bg = E
		goto o
	}
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if dW&1 != 0 {
		ad = l3
		N = c
		O = e
		bb = t
		ae = D
		af = F
		bc = x
		bd = C
		be = P
		bf = Q
		bg = E
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+60))
	bB = ax & 3
	if 2 <= uint32(bB) {
		goto Q
	}
	az = ax & -4
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	if d0&1 != 0 {
		goto R
	}
	V = az
S:
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if d2&1 != 0 {
		goto T
	}
	bC = V
U:
	d4 = *(*int32)(unsafe.Add(a, uint32(bC+32)))
	W = d4
p:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = e + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c + 360
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = W
	d6 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if bD != 0 {
		goto V
	}
	bE = 0
W:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	bG = 16
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bG))))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+68))
	d = c + 40
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d | 4
	eb = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25412100
	bh = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = bh
	ec = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(ec)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = -64512
	*(*int64)(unsafe.Add(a, uint32(c)+316)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = y
	ed = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = c + 368
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = e
	bH = 68
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e + bH
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ea
	bI = c + bH
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	bJ = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = bE + d6
	bK = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bK
	bL = 3
	bM = d9 & bL
	*(*uint8)(unsafe.Add(a, uint32(c)+345)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(c)+347)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(c)+346)) = uint8(base.B2i32(bF|bM == y))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aA
	ee = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = e + 48
	ef = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c + 372
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = ef
	aB = c + 380
	eg = m.G0
	q = eg - bG
	m.G0 = q
	eh = *(*int32)(unsafe.Add(a, uint32(d)+296))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei<<(uint(bL)%32))+uint32(_consts[18]))))
	if ej&128 == y {
		Y = f
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+312))
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	el = *(*int32)(unsafe.Add(a, uint32(d)+288))
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn6985(m, q+8, ek, el, em)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(X)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if en != 0 {
		goto X
	}
	er = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aD = er
Y:
	es = *(*int32)(unsafe.Add(a, uint32(X)))
	if es == aD {
		goto Z
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+288))
	eu = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn6985(m, q+8, aD, et, eu)
	a = m.M
	b = m.StepsLeft
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if ev != 0 {
		goto aa
	}
ab:
	bQ = 0
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.StepsLeft = b - 1
	Fn11169(m, d, bQ, ey, 4, bQ, 20)
	a = m.M
	b = m.StepsLeft
ac:
	bR = 0
	m.StepsLeft = b - 1
	ez = Fn11177(m, d, bR, bR, 104)
	a = m.M
	b = m.StepsLeft
	aE = c + 56
	bS = ez
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bT == eA {
		goto ae
	}
	bU = bT
af:
	eD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = 45
	*(*uint8)(unsafe.Add(a, uint32(bU+eD))) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = eF + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bV
	aF = bV
ag:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eI == aF {
		goto ah
	}
	bW = aF
ai:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW+eL))) = uint8(bX)
	eM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eM + bX
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eO + bY
	m.StepsLeft = b - 1
	Fn4706(m, d, bS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 8511954
	Y = bY
i:
	m.G0 = q + 16
	if Y != 0 {
		goto q
	}
	bZ = 0
	eP = m.G0
	l = eP - 16
	m.G0 = l
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+296))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aG<<3)+uint32(_consts[18]))))
	if eR&128 != 0 {
		B = f
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+292))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+40)))
	if eU&32 != 0 {
		B = f
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+312))
	aH = *(*int32)(unsafe.Add(a, uint32(eV)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	eW = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+6)))
	if eX&2 != 0 {
		s = aH
		o = bZ
		v = f
		goto a
	}
	h = b1
	g = aH
	Z = b0
	aI = bZ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(base.B2i32(h == 25511584)|base.B2i32(h == 25511464)|base.B2i32(h == 25511488)|base.B2i32(h == 25511512)|base.B2i32(h == 25511536)|base.B2i32(h == 25511608)|base.B2i32(h == 25511672)|base.B2i32(h == 25511560) == 0)|base.B2i32(h == 25511648) != 0 {
		B = f
		goto b
	}
	if base.B2i32(aG != 185) == 0 {
		goto al
	}
am:
	b5 = 8
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+288))
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn6985(m, l+b5, g, e3, e4)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = base.B2i32(n == 25511560) | (base.B2i32(n == 25511584) | base.B2i32(n == 25511464) | base.B2i32(n == 25511488) | base.B2i32(n == 25511512) | base.B2i32(n == 25511536) | base.B2i32(n == 25511608) | base.B2i32(n == 25511648) | base.B2i32(n == 25511672))
	ah = *(*int64)(unsafe.Add(a, uint32(l)+8))
	r = int32(uint32(base.I32_wrap_i64(ah)) >> (uint(b5) % 32))
	if ah&1095216660480 != 0 {
		goto an
	}
	if b7 != 0 {
		goto ao
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if e6&48 != 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e7 != 25500332 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	H = e8
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	fb = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+6)))
	if fc&2 == 0 {
		h = b9
		g = H
		Z = b8
		aI = r
		goto ak
	}
	s = H
	o = r
	v = f
a:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+312))
	cc = *(*int32)(unsafe.Add(a, uint32(ff)))
	if cc == 0 {
		A = f
		goto j
	}
	i = cc
	aa = f
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aO == 25511584 {
		goto aq
	}
	if aO != 25511608 {
		K = aO
		L = z
		goto f
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if fB&2 != 0 {
		goto c
	}
	K = 25511608
	L = z
f:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	if fC&2 == 0 {
		m.StepsLeft = b - 1
		Fn11169(m, d, aa, L, 4, 0, 20)
		a = m.M
		b = m.StepsLeft
	}
c:
	if i == s {
		A = aa
		goto j
	}
	m.StepsLeft = b - 1
	a8 = Fn11177(m, d, aa, 0, 104)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	j = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = 0
	if base.B2i32(base.B2i32(j == 25511560)|base.B2i32(j == 25511672)|(base.B2i32(j == 25511648)|base.B2i32(j == 25511608))|(base.B2i32(j == 25511536)|base.B2i32(j == 25511512)|(base.B2i32(j == 25511488)|base.B2i32(j == 25511584))) == cI)&base.B2i32(j != 25511464) == cI {
		goto ar
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+4)))
	if fE&48 != 0 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fF != 25500332 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i+24)))
	ac = fG
u:
	if ac != 0 {
		i = ac
		aa = a8
		goto ap
	}
	A = a8
j:
	if v == 0 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	fK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	p = *(*int32)(unsafe.Add(a, uint32(fK)))
	if base.B2i32(base.B2i32(p == 25511560)|base.B2i32(p == 25511672)|(base.B2i32(p == 25511648)|base.B2i32(p == 25511608))|(base.B2i32(p == 25511536)|base.B2i32(p == 25511512)|(base.B2i32(p == 25511488)|base.B2i32(p == 25511584))) == 0)&base.B2i32(p != 25511464) != 0 {
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = int32(uint32(fL)>>6) & 31
	if uint32(o) < uint32(cK) {
		goto as
	}
	m.StepsLeft = b - 1
	fN = Fn11175(m, d, A, o-cK, 91)
	a = m.M
	b = m.StepsLeft
	cL = fN
at:
	cM = c + 56
	cN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cN == fO {
		goto au
	}
	cO = cN
av:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fS = 5
	*(*uint8)(unsafe.Add(a, uint32(cO+fR))) = uint8(fS)
	fT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cP = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cP
	a9 = cP
aw:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fW == a9 {
		goto ax
	}
	cQ = a9
ay:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ+fZ))) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f1 + 1
az:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = f3 + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, cL)
	a = m.M
	b = m.StepsLeft
v:
	cR = c + 56
	cS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cS == f4 {
		goto aA
	}
	cT = cS
aB:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f8 = 45
	*(*uint8)(unsafe.Add(a, uint32(cT+f7))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cU = f9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cU
	ba = cU
aC:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if gc == ba {
		goto aD
	}
	cV = ba
aE:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(cV+gf))) = uint8(cW)
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gg + cW
aF:
	cX = 1
	gi = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = gi + cX
	m.StepsLeft = b - 1
	Fn4706(m, d, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 8511812
	B = cX
b:
	m.G0 = l + 16
	if B != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 8531279
	gj = *(*int32)(unsafe.Add(a, uint32(c)+372))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+376))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
aG:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	gt = gs + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(gt)
	cY = l3
	k = c
	cZ = e
	c0 = t
	c1 = D
	c2 = F
	c3 = x
	c4 = C
	c5 = P
	c6 = Q
	c7 = E
aH:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 25412100
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if bK != c8 {
		goto aI
	}
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if bJ != c9 {
		goto aK
	}
aL:
	da = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if bI != da {
		goto aM
	}
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(k)+360))
	gx = *(*int32)(unsafe.Add(a, uint32(k)+364))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	ad = cY
	N = k
	O = cZ
	bb = c0
	ae = c1
	af = c2
	bc = c3
	bd = c4
	be = c5
	bf = c6
	bg = c7
o:
	if bg == 186 {
		goto aO
	}
	m.StepsLeft = b - 1
	gz = Fn6858(m, O, af, ae)
	a = m.M
	b = m.StepsLeft
	ag = gz
aP:
	if ag != 0 {
		goto aQ
	}
aR:
	gA = *(*int32)(unsafe.Add(a, uint32(N)+28))
	gB = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	m.G0 = N + 384
	gC = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(O)+112))
	*(*int32)(unsafe.Add(a, uint32(gD)+60)) = be
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = 0
	if ag != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+288)) = 1
	m.StepsLeft = b
	return -506806140916
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+60))
	bn = aj & 3
	if 2 <= uint32(bn) {
		goto aT
	}
	al = aj & -4
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if dp&1 != 0 {
		goto aU
	}
	R = al
aV:
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if dr&1 != 0 {
		goto aW
	}
	bo = R
aX:
	dt = *(*int32)(unsafe.Add(a, uint32(bo+32)))
	S = dt
	goto h
aT:
	if bn == 3 {
		goto g
	}
	ak = aj & -4
	dm = 0
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if dn&1 == dm {
		S = ak
		goto h
	}
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	S = do & -8
	goto h
aU:
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	R = dq & -8
	goto aV
aW:
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	bo = ds & -8
	goto aX
A:
	if bq == 3 {
		goto g
	}
	ao = an & -4
	dz = 0
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if dA&1 == dz {
		aq = ao
		goto l
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	aq = dB & -8
	goto l
B:
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	T = dD & -8
	goto C
D:
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	br = dF & -8
	goto E
F:
	dI = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	bt = dI + 33
	goto G
H:
	if bw == 3 {
		goto g
	}
	as = ar & -4
	dK = 0
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if dL&1 == dK {
		au = as
		goto m
	}
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	au = dM & -8
	goto m
I:
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	U = dO & -8
	goto J
K:
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	bx = dQ & -8
	goto L
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aw = bz
	goto N
O:
	bA = aw
	goto P
Q:
	if bB == 3 {
		goto g
	}
	ay = ax & -4
	dX = 0
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if dY&1 == dX {
		W = ay
		goto p
	}
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	W = dZ & -8
	goto p
R:
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	V = d1 & -8
	goto S
T:
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	bC = d3 & -8
	goto U
V:
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bE = d7 + 33
	goto W
X:
	bN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aC = int32(uint32(bN) >> 8)
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	bO = int32(uint32(ep)>>6) & 31
	if uint32(aC) < uint32(bO) {
		goto aY
	}
	eq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = eq + (aC-bO)<<3
aZ:
	if bN&4 == 0 {
		Y = f
		goto i
	}
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(bP)+4)))
	if dd<<32 != -506806140928 {
		aD = G
		goto Y
	}
	Y = f
	goto i
aY:
	bP = G + aC<<3 + 16
	goto aZ
Z:
	aE = c + 56
	bS = f
	goto ad
aa:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ew&1 == 0 {
		goto ac
	}
	goto ab
a0:
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = eH
	goto ag
ae:
	m.StepsLeft = b - 1
	eB = Fn11088(m, aE, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eB == 0 {
		goto a0
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = eC
	goto af
a1:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(eN)
	goto aj
ah:
	m.StepsLeft = b - 1
	eJ = Fn11088(m, aE, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto a1
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bW = eK
	goto ai
q:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+372))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+376))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(c)+368))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	gq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(gq)
	m.StepsLeft = b - 1
	gr = Fn4344(m, e, c+40, gp, gn, d8, l2, 1, c+372)
	a = m.M
	b = m.StepsLeft
	if gr != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8512044
	m.StepsLeft = b - 1
	Fn4977(m, 32, 8535008, c)
	a = m.M
	b = m.StepsLeft
	cY = l3
	k = c
	cZ = e
	c0 = t
	c1 = D
	c2 = F
	c3 = x
	c4 = C
	c5 = P
	c6 = Q
	c7 = E
	goto aH
an:
	aN = 1
	if b7 == 0 {
		s = g
		o = r
		v = aN
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ca = int32(uint32(fd)>>6) & 31
	if uint32(r) < uint32(ca) {
		goto a2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cb = fe + (r-ca)<<3
a3:
	de = int64(*(*uint32)(unsafe.Add(a, uint32(cb)+4)))
	if de<<32 == -506806140928 {
		B = f
		goto b
	}
	if aG != 185 {
		s = g
		o = r
		v = aN
		goto a
	}
	if ah&4 == 0 {
		B = f
		goto b
	}
	s = g
	o = r
	v = aN
	goto a
al:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if eY&48 != 0 {
		aL = Z
		goto w
	}
	aJ = g
	b2 = Z
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if eZ != 25500332 {
		aL = b2
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if e0&48 == 0 {
		aJ = b3
		b2 = aK
		goto a4
	}
	aL = aK
w:
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if b4 == 25511672 {
		s = g
		o = aI
		v = f
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if e2&131072 != 0 {
		s = g
		o = aI
		v = f
		goto a
	}
	goto am
ao:
	e5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	H = e5
	goto s
r:
	e9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	H = fa
	goto s
a2:
	cb = g + r<<3 + 16
	goto a3
aq:
	ce = 25511584
	cf = *(*int32)(unsafe.Add(a, uint32(i+24)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+16))))
	if fg&32 == 0 {
		K = ce
		L = z
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cf+32)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+42)))
	if fi&1 != 0 {
		K = ce
		L = z
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fj)+656))
	if cg == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	ch = 8
	I = l + ch
	aP = cg + ch
	fk = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if fk == 0 {
		goto a5
	}
	J = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+40)))
	cj = 32 - ci
	if J != 0 {
		goto a6
	}
	ck = 0
a7:
	aQ = J + ck<<2
	cl = -2
	aR = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cm = aR * -480352335
	if uint32(cm) <= 1 {
		goto a8
	}
	ab = cm & cl
a9:
	aS = int32(uint32(ab) >> (uint(ci) % 32))
	aT = aQ + aS<<3
	aU = J + aS<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		a3 = aT
		a4 = aU
		goto x
	}
	if ab == aV&-2 {
		goto ba
	}
bb:
	cn = -1
	co = int32(int64(cn<<(uint(cj)%32)) ^ int64(cn))
	aW = co & (aS + 1)
	cp = aQ + aW<<3
	aX = J + aW<<2
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cq == 0 {
		a3 = cp
		a4 = aX
		goto x
	}
	cr = aW
	aY = 2
	aZ = cp
	a0 = cq
	cs = aX
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == a0&-2 {
		goto bd
	}
be:
	a1 = (cr + aY) & co
	ct = aQ + a1<<3
	a2 = J + a1<<2
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cu != 0 {
		cr = a1
		aY = aY + 1
		aZ = ct
		a0 = cu
		cs = a2
		goto bc
	}
	a3 = ct
	a4 = a2
x:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
k:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cE == 0 {
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(fx) <= 1 {
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if fy == 0 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	fz = *(*int32)(unsafe.Add(a, uint32(cF)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	K = fA
	L = cF
	goto f
a5:
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	goto k
a6:
	ck = int32(1) << (uint(cj) % 32)
	goto a7
a8:
	ab = cl
	goto a9
y:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if uint32(cv) < 2 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = w & -1048576
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fn != 0 {
		goto d
	}
	cx = a6 - -64
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx+int32(uint32(w)>>6)&16380-256)))))
	cy = int32(uint32(w) >> 3)
	if int32(uint32(fo)>>(uint(cy)%32))&1 != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)+8))))
	if fp != 0 {
		goto bf
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if ft == 1 {
		goto d
	}
	cC = 1
	cD = cy&131071 + cC
	fu = 0
	fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx+int32(uint32(cD)>>3)&32764-256)))))
	if int32(uint32(fv)>>(uint(cD)%32))&cC == fu {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, w)
	a = m.M
	b = m.StepsLeft
d:
	goto k
ba:
	fl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if fl == aR {
		a5 = aT
		cv = aV
		cw = aU
		goto y
	}
	goto bb
bd:
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fm == aR {
		a5 = aZ
		cv = a0
		cw = cs
		goto y
	}
	goto be
bf:
	fq = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	cz = 7
	cA = w & cz
	if cA == cz {
		goto bg
	}
	cB = cA
bh:
	m.StepsLeft = b - 1
	Fn3508(m, fq, w&-8, cB)
	a = m.M
	b = m.StepsLeft
	goto k
bg:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr<<2)+uint32(_consts[14])))
	cB = fs
	goto bh
ar:
	fD = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ac = fD
	goto u
t:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if fH&2 != 0 {
		A = a8
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	ac = fJ
	goto u
as:
	m.StepsLeft = b - 1
	fM = Fn11175(m, d, A, o<<3+16, 87)
	a = m.M
	b = m.StepsLeft
	cL = fM
	goto at
bi:
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = fV
	goto aw
au:
	m.StepsLeft = b - 1
	fP = Fn11088(m, cM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fP == 0 {
		goto bi
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cO = fQ
	goto av
bj:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(f2)
	goto az
ax:
	m.StepsLeft = b - 1
	fX = Fn11088(m, cM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fX == 0 {
		goto bj
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = fY
	goto ay
bk:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = gb
	goto aC
aA:
	m.StepsLeft = b - 1
	f5 = Fn11088(m, cR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		goto bk
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cT = f6
	goto aB
bl:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(gh)
	goto aF
aD:
	m.StepsLeft = b - 1
	gd = Fn11088(m, cR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if gd == 0 {
		goto bl
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = ge
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	gy = Fn6856(m, O, af, ae)
	a = m.M
	b = m.StepsLeft
	ag = gy
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_extend_i32_u(ag) | -498216206336
	goto aR
aS:
	db = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	df = *(*int64)(unsafe.Add(a, uint32(db)+72))
	*(*int64)(unsafe.Add(a, uint32(db)+72)) = -523986010112
	m.StepsLeft = b
	return df
}
func Fn6197(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eO, c, a6, eP, eQ, a7, bD, bE, bF, eR, eS, bG, R, a8, bH, bI int32
	var bJ, bK, a9, bL, bM, g, bN, D, eT, eU, bO, eV, eW, eX, eY, r int32
	var bP, aI, eZ, e0, bQ, e1, e2, e3, e4, e5, e6, e7, e8, e9, S, bR int32
	var bS, bT, ba, fa, bU, fb, T, fc, fd, fe, bV, U, bb, bW, bX, bY int32
	var bZ, bc, b0, b1, h, b2, E, ff, fg, b3, fh, fi, fj, fk, s, b4 int32
	var aJ, fl, fm, b5, fn, fo, fp, fq, fr, fs, ft, fu, fv, V, b6, b7 int32
	var b8, bd, fw, b9, fx, W, fy, fz, fA, ca, X, be, cb, cc, cd, ce int32
	var bf, cf, cg, i, ch, F, fB, fC, ci, fD, fE, fF, fG, t, cj, aK int32
	var fH, fI, ck, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, Y, cl, cm, cn int32
	var bg, fS, co, fT, Z, fU, fV, fW, cp, aa, bh, cq, cr, cs, ct, bi int32
	var cu, cv, j, cw, G, fX, fY, cx, fZ, f0, f1, f2, u, cy, aL, f3 int32
	var f4, cz, f5, f6, f7, f8, f9, ga, gb, gc, gd, ab, cA, cB, cC, bj int32
	var ge, cD, gf, ac, gg, gh, gi, cE, ad, bk, cF, cG, cH, cI, bl, cJ int32
	var cK, k, cL, H, gj, gk, cM, gl, gm, gn, gp, v, cN, aM, gq, gr int32
	var cO, gs, gt, gu, gv, gw, gx, gy, gz, gA, ae, cP, cQ, cR, bm, gB int32
	var cS, gC, af, gD, gE, gF, cT, ag, bn, cU, cV, cW, cX, bo, cY, cZ int32
	var l, c0, I, gG, gH, c1, gI, gJ, gK, gL, w, c2, aN, gM, gN, c3 int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, ah, c4, c5, c6, bp, gX, c7 int32
	var gY, ai, gZ, g0, g1, g2, d, c8, J, g3, g4, c9, g5, g6, g7, g8 int32
	var x, da, aO, g9, ha, db, hb, hc, hd, he, hf, hg, hh, hi, hj, aj int32
	var dc, dd, de, bq, hk, df, hl, ak, hm, hn, ho, hp, e, dg, K, hq int32
	var hr, dh, hs, ht, hu, hv, y, di, aP, hw, hx, dj, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, al, dk, dl, dm, br, hH, dn, hI, am, hJ, hK int32
	var hL, aQ, aR, n, do, L, hM, hN, dp, hO, hP, hQ, hR, z, dq, aS int32
	var hS, hT, dr, hU, hV, hW, hX, hY, hZ, h0, h1, h2, an, ds, dt, du int32
	var bs, h3, dv, h4, ao, h5, h6, ap, bt, h7, bu, h8, o, dw, N, h9 int32
	var ia, dx, ib, ic, id, ie, A, dy, aT, ig, ih, dz, ii, ij, ik, il int32
	var im, in, io, ip, iq, aq, dA, dB, dC, bv, ir, dD, is, ar, it, iu int32
	var as, bw, iv, bx, iw, p, dE, O, ix, iy, dF, iz, iA, iB, iC, B int32
	var dG, aU, iD, iE, dH, iF, iG, iH, iI, iJ, iK, iL, iM, iN, at, dI int32
	var dJ, dK, by, iO, dL, iP, au, iQ, iR, iS, av, P, aw, dM, dN, dO int32
	var bz, dP, dQ, dR, dS, ax, q, dT, Q, iT, iU, dU, iV, iW, iX, iY int32
	var C, dV, aV, iZ, i0, dW, i1, i2, i3, i4, i5, i6, i7, i8, i9, ay int32
	var dX, dY, dZ, bA, ja, d0, jb, az, jc, jd, f int32
	var aW, d1, je, aA, d2, d3, d4, aX, d5, jf, aB, d6, d7, d8, aY, d9 int64
	var jg, aC, ea, eb, ec, aZ, ed, jh, aD, ee, ef, eg, a0, eh, ji, aE int64
	var ei, ej, ek, a1, el, jj, aF, em, en, eo, a2, ep, eq, a3, er, es int64
	var a4, et, eu, ev, jk, bB, ew, ex, ey, ez, eA, jl, bC, eB, eC, eD int64
	var eE, a5, eF, jm, aG, eG, eH int64
	var eI, jn, eJ, eK, jo, eL, eM, jp, aH, eN float64
	eO = m.G0
	c = eO - 16
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	a7 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bD = 25494368
	if uint32(a7) < uint32(bD) {
		goto O
	}
	bE = bD
P:
	if uint32(a7) < 25494080 {
		goto Q
	}
	bF = bE
R:
	eR = base.I32_div_s(a7-bF, int32(24))
	switch eR {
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
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	case 11:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	f = 0
	goto a
ad:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(a5) <= 18446743536838639615 {
		goto ae
	}
	m.StepsLeft = b - 1
	iS = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if iS == 0 {
		goto b
	}
	jm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aG = jm
af:
	av = base.I32_wrap_i64(int64(uint64(aG)>>48)) & 32768
	P = base.I32_wrap_i64(int64(uint64(aG) >> 32))
	aw = P & 2147483647
	if 2146435072 <= uint32(aw) {
		goto ag
	}
	if 1089470464 <= uint32(aw) {
		goto ah
	}
	dN = base.I32_wrap_i64(aG)
	if 1058013184 <= uint32(aw) {
		goto ai
	}
	if uint32(aw) < 1046478848 {
		ax = av
		goto o
	}
	bz = P&1048575 | 1048576
	dP = int32(uint32(aw) >> 20)
	dQ = 1018 - dP
	dR = int32(uint32(bz) >> (uint(1019-dP) % 32))
	dS = -1
	ax = int32(uint32(bz)>>(uint(dQ)%32))&(dR|base.B2i32(bz&int32(int64(dS<<(uint(dQ)%32))^int64(dS))|dN != 0))&1 + (av | dR)
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if dT != 0 {
		az = dT
		goto p
	}
	Q = 0
	iT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT-16))))
	if iU&8 != 0 {
		C = Q
		goto c
	}
	eG = *(*int64)(unsafe.Add(a, uint32(q+16)))
	if eG&-4294967296 == -515396075520 {
		C = Q
		goto c
	}
	dU = base.I32_wrap_i64(eG)
	if dU == 0 {
		C = Q
		goto c
	}
	eH = *(*int64)(unsafe.Add(a, uint32(dU+40)))
	if base.B2i32(eH&8 == 0) == 0 {
		goto aj
	}
	if eH&16 == 0 {
		C = Q
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if iV != 0 {
		C = Q
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if iW != 0 {
		C = Q
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(q+56)))
	if iX != 0 {
		C = 1
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(q - -64)))
	C = base.B2i32(iY != 0)
c:
	dV = C
ak:
	if dV != 0 {
		goto C
	}
	aV = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ-16))))
	if i0&8 == aV {
		az = aV
		goto p
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+16)))
	i1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if i3 != 25489056 {
		az = aV
		goto p
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if i4 == 0 {
		az = aV
		goto p
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(dW+16)))
	i6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i5)+8))))
	i7 = *(*int32)(unsafe.Add(a, uint32(q+32)))
	i8 = *(*int32)(unsafe.Add(a, uint32(q)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ay = *(*int32)(unsafe.Add(a, uint32(i9)))
	if base.B2i32(uint32(ay) < 25493792)|base.B2i32(25494656 <= uint32(ay)) != 0 {
		goto al
	}
	dX = 25494368
	if uint32(ay) < uint32(dX) {
		goto am
	}
	dY = dX
an:
	if uint32(ay) < 25494080 {
		goto ao
	}
	dZ = dY
ap:
	bA = base.I32_div_s(ay-dZ, int32(24))
	if base.B2i32(14 < uint32(bA))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bA)%32))&1 == 0) != 0 {
		goto aq
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[19])))
	d0 = ja
ar:
	jb = base.I32_div_u_s(i6-i7, d0)
	az = jb
p:
	if uint64(base.I64_extend_i32_u(az)) <= uint64(l2) {
		goto C
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l1)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+40)))
	*(*uint16)(unsafe.Add(a, uint32(jd+base.I32_wrap_i64(l2)<<1))) = uint16(ax)
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
ac:
	m.StepsLeft = b - 1
	as = Fn5385(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bw != 0 {
		goto as
	}
	eC = 0
at:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if dE != 0 {
		au = dE
		goto q
	}
	O = 0
	ix = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix-16))))
	if iy&8 != 0 {
		B = O
		goto d
	}
	eD = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if eD&-4294967296 == -515396075520 {
		B = O
		goto d
	}
	dF = base.I32_wrap_i64(eD)
	if dF == 0 {
		B = O
		goto d
	}
	eE = *(*int64)(unsafe.Add(a, uint32(dF+40)))
	if base.B2i32(eE&8 == 0) == 0 {
		goto au
	}
	if eE&16 == 0 {
		B = O
		goto d
	}
	iz = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if iz != 0 {
		B = O
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if iA != 0 {
		B = O
		goto d
	}
	iB = *(*int32)(unsafe.Add(a, uint32(p+56)))
	if iB != 0 {
		B = 1
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	B = base.B2i32(iC != 0)
d:
	dG = B
av:
	if dG != 0 {
		goto D
	}
	aU = 0
	iD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD-16))))
	if iE&8 == aU {
		au = aU
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p+16)))
	iF = *(*int32)(unsafe.Add(a, uint32(dH)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if iH != 25489056 {
		au = aU
		goto q
	}
	iI = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if iI == 0 {
		au = aU
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dH+16)))
	iK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iJ)+8))))
	iL = *(*int32)(unsafe.Add(a, uint32(p+32)))
	iM = *(*int32)(unsafe.Add(a, uint32(p)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	at = *(*int32)(unsafe.Add(a, uint32(iN)))
	if base.B2i32(uint32(at) < 25493792)|base.B2i32(25494656 <= uint32(at)) != 0 {
		goto aw
	}
	dI = 25494368
	if uint32(at) < uint32(dI) {
		goto ax
	}
	dJ = dI
ay:
	if uint32(at) < 25494080 {
		goto az
	}
	dK = dJ
aA:
	by = base.I32_div_s(at-dK, int32(24))
	if base.B2i32(14 < uint32(by))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(by)%32))&1 == 0) != 0 {
		goto aB
	}
	iO = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[19])))
	dL = iO
aC:
	iP = base.I32_div_u_s(iK-iL, dL)
	au = iP
q:
	if uint64(base.I64_extend_i32_u(au)) <= uint64(l2) {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+40)))
	*(*int64)(unsafe.Add(a, uint32(iR+base.I32_wrap_i64(l2)<<3))) = eC
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
ab:
	m.StepsLeft = b - 1
	ap = Fn5385(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bt != 0 {
		goto aD
	}
	ex = 0
aE:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if dw != 0 {
		ar = dw
		goto r
	}
	N = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9-16))))
	if ia&8 != 0 {
		A = N
		goto e
	}
	ey = *(*int64)(unsafe.Add(a, uint32(o+16)))
	if ey&-4294967296 == -515396075520 {
		A = N
		goto e
	}
	dx = base.I32_wrap_i64(ey)
	if dx == 0 {
		A = N
		goto e
	}
	ez = *(*int64)(unsafe.Add(a, uint32(dx+40)))
	if base.B2i32(ez&8 == 0) == 0 {
		goto aF
	}
	if ez&16 == 0 {
		A = N
		goto e
	}
	ib = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if ib != 0 {
		A = N
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if ic != 0 {
		A = N
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if id != 0 {
		A = 1
		goto e
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o - -64)))
	A = base.B2i32(ie != 0)
e:
	dy = A
aG:
	if dy != 0 {
		goto E
	}
	aT = 0
	ig = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig-16))))
	if ih&8 == aT {
		ar = aT
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik != 25489056 {
		ar = aT
		goto r
	}
	il = *(*int32)(unsafe.Add(a, uint32(o+48)))
	if il == 0 {
		ar = aT
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(dz+16)))
	in = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(im)+8))))
	io = *(*int32)(unsafe.Add(a, uint32(o+32)))
	ip = *(*int32)(unsafe.Add(a, uint32(o)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	aq = *(*int32)(unsafe.Add(a, uint32(iq)))
	if base.B2i32(uint32(aq) < 25493792)|base.B2i32(25494656 <= uint32(aq)) != 0 {
		goto aH
	}
	dA = 25494368
	if uint32(aq) < uint32(dA) {
		goto aI
	}
	dB = dA
aJ:
	if uint32(aq) < 25494080 {
		goto aK
	}
	dC = dB
aL:
	bv = base.I32_div_s(aq-dC, int32(24))
	if base.B2i32(14 < uint32(bv))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bv)%32))&1 == 0) != 0 {
		goto aM
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[19])))
	dD = ir
aN:
	is = base.I32_div_u_s(in-io, dD)
	ar = is
r:
	if uint64(base.I64_extend_i32_u(ar)) <= uint64(l2) {
		goto E
	}
	it = *(*int32)(unsafe.Add(a, uint32(l1)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+40)))
	*(*int64)(unsafe.Add(a, uint32(iu+base.I32_wrap_i64(l2)<<3))) = ex
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
aa:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(a4) <= 18446743536838639615 {
		goto aO
	}
	m.StepsLeft = b - 1
	hL = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if hL == 0 {
		goto b
	}
	jp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aH = jp
aP:
	if base.F64_gt(aH, float64(0)) == 0 {
		aR = 0
		goto B
	}
	if base.F64_ge(aH, float64(255)) != 0 {
		aR = 255
		goto B
	}
	aQ = base.I32_trunc_sat_f64_u(aH)
	eN = base.F64_sub(aH, base.F64_convert_i32_u(aQ))
	if base.F64_eq(eN, float64(0.5)) != 0 {
		goto aQ
	}
	aR = base.F64_gt(eN, float64(0.5)) + aQ
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if do != 0 {
		ao = do
		goto s
	}
	L = 0
	hM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM-16))))
	if hN&8 != 0 {
		z = L
		goto f
	}
	et = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if et&-4294967296 == -515396075520 {
		z = L
		goto f
	}
	dp = base.I32_wrap_i64(et)
	if dp == 0 {
		z = L
		goto f
	}
	eu = *(*int64)(unsafe.Add(a, uint32(dp+40)))
	if base.B2i32(eu&8 == 0) == 0 {
		goto aR
	}
	if eu&16 == 0 {
		z = L
		goto f
	}
	hO = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if hO != 0 {
		z = L
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if hP != 0 {
		z = L
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if hQ != 0 {
		z = 1
		goto f
	}
	hR = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	z = base.B2i32(hR != 0)
f:
	dq = z
aS:
	if dq != 0 {
		goto F
	}
	aS = 0
	hS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS-16))))
	if hT&8 == aS {
		ao = aS
		goto s
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n+16)))
	hU = *(*int32)(unsafe.Add(a, uint32(dr)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if hW != 25489056 {
		ao = aS
		goto s
	}
	hX = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if hX == 0 {
		ao = aS
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(dr+16)))
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hY)+8))))
	h0 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	h1 = *(*int32)(unsafe.Add(a, uint32(n)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	an = *(*int32)(unsafe.Add(a, uint32(h2)))
	if base.B2i32(uint32(an) < 25493792)|base.B2i32(25494656 <= uint32(an)) != 0 {
		goto aT
	}
	ds = 25494368
	if uint32(an) < uint32(ds) {
		goto aU
	}
	dt = ds
aV:
	if uint32(an) < 25494080 {
		goto aW
	}
	du = dt
aX:
	bs = base.I32_div_s(an-du, int32(24))
	if base.B2i32(14 < uint32(bs))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bs)%32))&1 == 0) != 0 {
		goto aY
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[19])))
	dv = h3
aZ:
	h4 = base.I32_div_u_s(hZ-h0, dv)
	ao = h4
s:
	if uint64(base.I64_extend_i32_u(ao)) <= uint64(l2) {
		goto F
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+40)))
	*(*uint8)(unsafe.Add(a, uint32(h6+base.I32_wrap_i64(l2)))) = uint8(aR)
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
Z:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(a3) <= 18446743536838639615 {
		goto a0
	}
	m.StepsLeft = b - 1
	ho = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if ho == 0 {
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)))
	jo = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = hp
	eL = jo
a1:
	dg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if dg != 0 {
		am = dg
		goto t
	}
	K = 0
	hq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq-16))))
	if hr&8 != 0 {
		y = K
		goto g
	}
	er = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if er&-4294967296 == -515396075520 {
		y = K
		goto g
	}
	dh = base.I32_wrap_i64(er)
	if dh == 0 {
		y = K
		goto g
	}
	es = *(*int64)(unsafe.Add(a, uint32(dh+40)))
	if base.B2i32(es&8 == 0) == 0 {
		goto a2
	}
	if es&16 == 0 {
		y = K
		goto g
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if hs != 0 {
		y = K
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if ht != 0 {
		y = K
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if hu != 0 {
		y = 1
		goto g
	}
	hv = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	y = base.B2i32(hv != 0)
g:
	di = y
a3:
	if di != 0 {
		goto G
	}
	aP = 0
	hw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw-16))))
	if hx&8 == aP {
		am = aP
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	hy = *(*int32)(unsafe.Add(a, uint32(dj)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if hA != 25489056 {
		am = aP
		goto t
	}
	hB = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if hB == 0 {
		am = aP
		goto t
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	hD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hC)+8))))
	hE = *(*int32)(unsafe.Add(a, uint32(e+32)))
	hF = *(*int32)(unsafe.Add(a, uint32(e)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	al = *(*int32)(unsafe.Add(a, uint32(hG)))
	if base.B2i32(uint32(al) < 25493792)|base.B2i32(25494656 <= uint32(al)) != 0 {
		goto a4
	}
	dk = 25494368
	if uint32(al) < uint32(dk) {
		goto a5
	}
	dl = dk
a6:
	if uint32(al) < 25494080 {
		goto a7
	}
	dm = dl
a8:
	br = base.I32_div_s(al-dm, int32(24))
	if base.B2i32(14 < uint32(br))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(br)%32))&1 == 0) != 0 {
		goto a9
	}
	hH = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[19])))
	dn = hH
ba:
	hI = base.I32_div_u_s(hD-hE, dn)
	am = hI
t:
	if uint64(base.I64_extend_i32_u(am)) <= uint64(l2) {
		goto G
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+40)))
	*(*float64)(unsafe.Add(a, uint32(hK+base.I32_wrap_i64(l2)<<3))) = eL
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
Y:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(a2) <= 18446743536838639615 {
		goto bb
	}
	m.StepsLeft = b - 1
	g1 = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if g1 == 0 {
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	jn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = g2
	eJ = jn
bc:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if c8 != 0 {
		ak = c8
		goto u
	}
	J = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3-16))))
	if g4&8 != 0 {
		x = J
		goto h
	}
	ep = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if ep&-4294967296 == -515396075520 {
		x = J
		goto h
	}
	c9 = base.I32_wrap_i64(ep)
	if c9 == 0 {
		x = J
		goto h
	}
	eq = *(*int64)(unsafe.Add(a, uint32(c9+40)))
	if base.B2i32(eq&8 == 0) == 0 {
		goto bd
	}
	if eq&16 == 0 {
		x = J
		goto h
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if g5 != 0 {
		x = J
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if g6 != 0 {
		x = J
		goto h
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if g7 != 0 {
		x = 1
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	x = base.B2i32(g8 != 0)
h:
	da = x
be:
	if da != 0 {
		goto H
	}
	aO = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9-16))))
	if ha&8 == aO {
		ak = aO
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(d+16)))
	hb = *(*int32)(unsafe.Add(a, uint32(db)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd != 25489056 {
		ak = aO
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if he == 0 {
		ak = aO
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(db+16)))
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hf)+8))))
	hh = *(*int32)(unsafe.Add(a, uint32(d+32)))
	hi = *(*int32)(unsafe.Add(a, uint32(d)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	aj = *(*int32)(unsafe.Add(a, uint32(hj)))
	if base.B2i32(uint32(aj) < 25493792)|base.B2i32(25494656 <= uint32(aj)) != 0 {
		goto bf
	}
	dc = 25494368
	if uint32(aj) < uint32(dc) {
		goto bg
	}
	dd = dc
bh:
	if uint32(aj) < 25494080 {
		goto bi
	}
	de = dd
bj:
	bq = base.I32_div_s(aj-de, int32(24))
	if base.B2i32(14 < uint32(bq))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bq)%32))&1 == 0) != 0 {
		goto bk
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[19])))
	df = hk
bl:
	hl = base.I32_div_u_s(hg-hh, df)
	ak = hl
u:
	if uint64(base.I64_extend_i32_u(ak)) <= uint64(l2) {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l1)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+40)))
	*(*float32)(unsafe.Add(a, uint32(hn+base.I32_wrap_i64(l2)<<2))) = base.F32_demote_f64(eJ)
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
X:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(a1) <= 18446743536838639615 {
		goto bm
	}
	m.StepsLeft = b - 1
	gF = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aF = jj
bn:
	cT = 0
	ag = base.I32_wrap_i64(int64(uint64(aF)>>52)) & 2047
	if base.B2i32(uint32(ag) < 1023)|base.B2i32(1106 < uint32(ag)) == cT {
		goto bo
	}
	cZ = cT
bp:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if c0 != 0 {
		ai = c0
		goto v
	}
	I = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG-16))))
	if gH&8 != 0 {
		w = I
		goto i
	}
	en = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if en&-4294967296 == -515396075520 {
		w = I
		goto i
	}
	c1 = base.I32_wrap_i64(en)
	if c1 == 0 {
		w = I
		goto i
	}
	eo = *(*int64)(unsafe.Add(a, uint32(c1+40)))
	if base.B2i32(eo&8 == 0) == 0 {
		goto bq
	}
	if eo&16 == 0 {
		w = I
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if gI != 0 {
		w = I
		goto i
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if gJ != 0 {
		w = I
		goto i
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if gK != 0 {
		w = 1
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	w = base.B2i32(gL != 0)
i:
	c2 = w
br:
	if c2 != 0 {
		goto I
	}
	aN = 0
	gM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM-16))))
	if gN&8 == aN {
		ai = aN
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	gO = *(*int32)(unsafe.Add(a, uint32(c3)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if gQ != 25489056 {
		ai = aN
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if gR == 0 {
		ai = aN
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c3+16)))
	gT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gS)+8))))
	gU = *(*int32)(unsafe.Add(a, uint32(l+32)))
	gV = *(*int32)(unsafe.Add(a, uint32(l)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	ah = *(*int32)(unsafe.Add(a, uint32(gW)))
	if base.B2i32(uint32(ah) < 25493792)|base.B2i32(25494656 <= uint32(ah)) != 0 {
		goto bs
	}
	c4 = 25494368
	if uint32(ah) < uint32(c4) {
		goto bt
	}
	c5 = c4
bu:
	if uint32(ah) < 25494080 {
		goto bv
	}
	c6 = c5
bw:
	bp = base.I32_div_s(ah-c6, int32(24))
	if base.B2i32(14 < uint32(bp))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bp)%32))&1 == 0) != 0 {
		goto bx
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[19])))
	c7 = gX
by:
	gY = base.I32_div_u_s(gT-gU, c7)
	ai = gY
v:
	if uint64(base.I64_extend_i32_u(ai)) <= uint64(l2) {
		goto I
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+40)))
	*(*int32)(unsafe.Add(a, uint32(g0+base.I32_wrap_i64(l2)<<2))) = cZ
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
W:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(a0) <= 18446743536838639615 {
		goto bz
	}
	m.StepsLeft = b - 1
	gi = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto b
	}
	ji = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aE = ji
bA:
	cE = 0
	ad = base.I32_wrap_i64(int64(uint64(aE)>>52)) & 2047
	if base.B2i32(uint32(ad) < 1023)|base.B2i32(1106 < uint32(ad)) == cE {
		goto bB
	}
	cK = cE
bC:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if cL != 0 {
		af = cL
		goto w
	}
	H = 0
	gj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj-16))))
	if gk&8 != 0 {
		v = H
		goto j
	}
	ej = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if ej&-4294967296 == -515396075520 {
		v = H
		goto j
	}
	cM = base.I32_wrap_i64(ej)
	if cM == 0 {
		v = H
		goto j
	}
	ek = *(*int64)(unsafe.Add(a, uint32(cM+40)))
	if base.B2i32(ek&8 == 0) == 0 {
		goto bD
	}
	if ek&16 == 0 {
		v = H
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if gl != 0 {
		v = H
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if gm != 0 {
		v = H
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if gn != 0 {
		v = 1
		goto j
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	v = base.B2i32(gp != 0)
j:
	cN = v
bE:
	if cN != 0 {
		goto J
	}
	aM = 0
	gq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq-16))))
	if gr&8 == aM {
		af = aM
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k+16)))
	gs = *(*int32)(unsafe.Add(a, uint32(cO)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu != 25489056 {
		af = aM
		goto w
	}
	gv = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if gv == 0 {
		af = aM
		goto w
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gw)+8))))
	gy = *(*int32)(unsafe.Add(a, uint32(k+32)))
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	ae = *(*int32)(unsafe.Add(a, uint32(gA)))
	if base.B2i32(uint32(ae) < 25493792)|base.B2i32(25494656 <= uint32(ae)) != 0 {
		goto bF
	}
	cP = 25494368
	if uint32(ae) < uint32(cP) {
		goto bG
	}
	cQ = cP
bH:
	if uint32(ae) < 25494080 {
		goto bI
	}
	cR = cQ
bJ:
	bm = base.I32_div_s(ae-cR, int32(24))
	if base.B2i32(14 < uint32(bm))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bm)%32))&1 == 0) != 0 {
		goto bK
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[19])))
	cS = gB
bL:
	gC = base.I32_div_u_s(gx-gy, cS)
	af = gC
w:
	if uint64(base.I64_extend_i32_u(af)) <= uint64(l2) {
		goto J
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l1)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+40)))
	*(*int32)(unsafe.Add(a, uint32(gE+base.I32_wrap_i64(l2)<<2))) = cK
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
V:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(aZ) <= 18446743536838639615 {
		goto bM
	}
	m.StepsLeft = b - 1
	fW = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto b
	}
	jh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aD = jh
bN:
	cp = 0
	aa = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(aa) < 1023)|base.B2i32(1090 < uint32(aa)) == cp {
		goto bO
	}
	cv = cp
bP:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if cw != 0 {
		ac = cw
		goto x
	}
	G = 0
	fX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX-16))))
	if fY&8 != 0 {
		u = G
		goto k
	}
	ef = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if ef&-4294967296 == -515396075520 {
		u = G
		goto k
	}
	cx = base.I32_wrap_i64(ef)
	if cx == 0 {
		u = G
		goto k
	}
	eg = *(*int64)(unsafe.Add(a, uint32(cx+40)))
	if base.B2i32(eg&8 == 0) == 0 {
		goto bQ
	}
	if eg&16 == 0 {
		u = G
		goto k
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if fZ != 0 {
		u = G
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if f0 != 0 {
		u = G
		goto k
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if f1 != 0 {
		u = 1
		goto k
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	u = base.B2i32(f2 != 0)
k:
	cy = u
bR:
	if cy != 0 {
		goto K
	}
	aL = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3-16))))
	if f4&8 == aL {
		ac = aL
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if f7 != 25489056 {
		ac = aL
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if f8 == 0 {
		ac = aL
		goto x
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cz+16)))
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9)+8))))
	gb = *(*int32)(unsafe.Add(a, uint32(j+32)))
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ab = *(*int32)(unsafe.Add(a, uint32(gd)))
	if base.B2i32(uint32(ab) < 25493792)|base.B2i32(25494656 <= uint32(ab)) != 0 {
		goto bS
	}
	cA = 25494368
	if uint32(ab) < uint32(cA) {
		goto bT
	}
	cB = cA
bU:
	if uint32(ab) < 25494080 {
		goto bV
	}
	cC = cB
bW:
	bj = base.I32_div_s(ab-cC, int32(24))
	if base.B2i32(14 < uint32(bj))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bj)%32))&1 == 0) != 0 {
		goto bX
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[19])))
	cD = ge
bY:
	gf = base.I32_div_u_s(ga-gb, cD)
	ac = gf
x:
	if uint64(base.I64_extend_i32_u(ac)) <= uint64(l2) {
		goto K
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l1)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+40)))
	*(*uint16)(unsafe.Add(a, uint32(gh+base.I32_wrap_i64(l2)<<1))) = uint16(cv)
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
U:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(aY) <= 18446743536838639615 {
		goto bZ
	}
	m.StepsLeft = b - 1
	fA = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		goto b
	}
	jg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aC = jg
b0:
	ca = 0
	X = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(X) < 1023)|base.B2i32(1090 < uint32(X)) == ca {
		goto b1
	}
	cg = ca
b2:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if ch != 0 {
		Z = ch
		goto y
	}
	F = 0
	fB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB-16))))
	if fC&8 != 0 {
		t = F
		goto l
	}
	eb = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if eb&-4294967296 == -515396075520 {
		t = F
		goto l
	}
	ci = base.I32_wrap_i64(eb)
	if ci == 0 {
		t = F
		goto l
	}
	ec = *(*int64)(unsafe.Add(a, uint32(ci+40)))
	if base.B2i32(ec&8 == 0) == 0 {
		goto b3
	}
	if ec&16 == 0 {
		t = F
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if fD != 0 {
		t = F
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if fE != 0 {
		t = F
		goto l
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if fF != 0 {
		t = 1
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	t = base.B2i32(fG != 0)
l:
	cj = t
b4:
	if cj != 0 {
		goto L
	}
	aK = 0
	fH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH-16))))
	if fI&8 == aK {
		Z = aK
		goto y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if fL != 25489056 {
		Z = aK
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if fM == 0 {
		Z = aK
		goto y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	fO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fN)+8))))
	fP = *(*int32)(unsafe.Add(a, uint32(i+32)))
	fQ = *(*int32)(unsafe.Add(a, uint32(i)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	Y = *(*int32)(unsafe.Add(a, uint32(fR)))
	if base.B2i32(uint32(Y) < 25493792)|base.B2i32(25494656 <= uint32(Y)) != 0 {
		goto b5
	}
	cl = 25494368
	if uint32(Y) < uint32(cl) {
		goto b6
	}
	cm = cl
b7:
	if uint32(Y) < 25494080 {
		goto b8
	}
	cn = cm
b9:
	bg = base.I32_div_s(Y-cn, int32(24))
	if base.B2i32(14 < uint32(bg))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bg)%32))&1 == 0) != 0 {
		goto ca
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[19])))
	co = fS
cb:
	fT = base.I32_div_u_s(fO-fP, co)
	Z = fT
y:
	if uint64(base.I64_extend_i32_u(Z)) <= uint64(l2) {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+40)))
	*(*uint16)(unsafe.Add(a, uint32(fV+base.I32_wrap_i64(l2)<<1))) = uint16(cg)
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
T:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(aX) <= 18446743536838639615 {
		goto cc
	}
	m.StepsLeft = b - 1
	fe = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto b
	}
	jf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aB = jf
cd:
	bV = 0
	U = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(U) < 1023)|base.B2i32(1082 < uint32(U)) == bV {
		goto ce
	}
	b1 = bV
cf:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if b2 != 0 {
		W = b2
		goto z
	}
	E = 0
	ff = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff-16))))
	if fg&8 != 0 {
		s = E
		goto m
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if d7&-4294967296 == -515396075520 {
		s = E
		goto m
	}
	b3 = base.I32_wrap_i64(d7)
	if b3 == 0 {
		s = E
		goto m
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b3+40)))
	if base.B2i32(d8&8 == 0) == 0 {
		goto cg
	}
	if d8&16 == 0 {
		s = E
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if fh != 0 {
		s = E
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if fi != 0 {
		s = E
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if fj != 0 {
		s = 1
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	s = base.B2i32(fk != 0)
m:
	b4 = s
ch:
	if b4 != 0 {
		goto M
	}
	aJ = 0
	fl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl-16))))
	if fm&8 == aJ {
		W = aJ
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	fn = *(*int32)(unsafe.Add(a, uint32(b5)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp != 25489056 {
		W = aJ
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if fq == 0 {
		W = aJ
		goto z
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fr)+8))))
	ft = *(*int32)(unsafe.Add(a, uint32(h+32)))
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	V = *(*int32)(unsafe.Add(a, uint32(fv)))
	if base.B2i32(uint32(V) < 25493792)|base.B2i32(25494656 <= uint32(V)) != 0 {
		goto ci
	}
	b6 = 25494368
	if uint32(V) < uint32(b6) {
		goto cj
	}
	b7 = b6
ck:
	if uint32(V) < 25494080 {
		goto cl
	}
	b8 = b7
cm:
	bd = base.I32_div_s(V-b8, int32(24))
	if base.B2i32(14 < uint32(bd))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bd)%32))&1 == 0) != 0 {
		goto cn
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[19])))
	b9 = fw
co:
	fx = base.I32_div_u_s(fs-ft, b9)
	W = fx
z:
	if uint64(base.I64_extend_i32_u(W)) <= uint64(l2) {
		goto M
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+40)))
	*(*uint8)(unsafe.Add(a, uint32(fz+base.I32_wrap_i64(l2)))) = uint8(b1)
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
S:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	if uint64(aW) <= 18446743536838639615 {
		goto cp
	}
	m.StepsLeft = b - 1
	eS = Fn1672(m, l0, l3, c+8)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto b
	}
	je = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aA = je
cq:
	bG = 0
	R = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(R) < 1023)|base.B2i32(1082 < uint32(R)) == bG {
		goto cr
	}
	bM = bG
cs:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bN != 0 {
		T = bN
		goto A
	}
	D = 0
	eT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT-16))))
	if eU&8 != 0 {
		r = D
		goto n
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if d3&-4294967296 == -515396075520 {
		r = D
		goto n
	}
	bO = base.I32_wrap_i64(d3)
	if bO == 0 {
		r = D
		goto n
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(bO+40)))
	if base.B2i32(d4&8 == 0) == 0 {
		goto ct
	}
	if d4&16 == 0 {
		r = D
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if eV != 0 {
		r = D
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if eW != 0 {
		r = D
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if eX != 0 {
		r = 1
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	r = base.B2i32(eY != 0)
n:
	bP = r
cu:
	if bP != 0 {
		goto N
	}
	aI = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ-16))))
	if e0&8 == aI {
		T = aI
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if e3 != 25489056 {
		T = aI
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if e4 == 0 {
		T = aI
		goto A
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e5)+8))))
	e7 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	S = *(*int32)(unsafe.Add(a, uint32(e9)))
	if base.B2i32(uint32(S) < 25493792)|base.B2i32(25494656 <= uint32(S)) != 0 {
		goto cv
	}
	bR = 25494368
	if uint32(S) < uint32(bR) {
		goto cw
	}
	bS = bR
cx:
	if uint32(S) < 25494080 {
		goto cy
	}
	bT = bS
cz:
	ba = base.I32_div_s(S-bT, int32(24))
	if base.B2i32(14 < uint32(ba))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ba)%32))&1 == 0) != 0 {
		goto cA
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ba<<2)+uint32(_consts[19])))
	bU = fa
cB:
	fb = base.I32_div_u_s(e6-e7, bU)
	T = fb
A:
	if uint64(base.I64_extend_i32_u(T)) <= uint64(l2) {
		goto N
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+40)))
	*(*uint8)(unsafe.Add(a, uint32(fd+base.I32_wrap_i64(l2)))) = uint8(bM)
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = 1
	goto a
O:
	bE = 25494080
	goto P
Q:
	bF = 25493792
	goto R
cp:
	if uint64(aW) < 18446743528248705024 {
		goto cC
	}
	d1 = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(aW)))
cD:
	aA = d1
	goto cq
cC:
	d1 = aW
	goto cD
cr:
	a8 = (R - 1023) & 65535
	bH = 52
	if 1076 <= uint32(R) {
		goto cE
	}
	d2 = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(bH-a8)) % 64))
cF:
	bI = base.I32_wrap_i64(d2)
	bJ = 1
	bK = bJ << (uint(a8) % 32)
	if uint32(R) < 1031 {
		goto cG
	}
	a9 = bI
cH:
	if aA < 0 {
		goto cI
	}
	bL = a9
cJ:
	bM = bL
	goto cs
cE:
	d2 = aA << (uint(base.I64_extend_i32_u(a8-bH)) % 64)
	goto cF
cG:
	a9 = int32(int64(bI&(bK-bJ)) + int64(bK))
	goto cH
cI:
	bL = 0 - a9
	goto cJ
ct:
	bP = 1
	goto cu
cA:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	bU = 1
	goto cB
cw:
	bS = 25494080
	goto cx
cy:
	bT = 25493792
	goto cz
cc:
	if uint64(aX) < 18446743528248705024 {
		goto cK
	}
	d5 = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(aX)))
cL:
	aB = d5
	goto cd
cK:
	d5 = aX
	goto cL
ce:
	bb = (U - 1023) & 65535
	bW = 52
	if 1076 <= uint32(U) {
		goto cM
	}
	d6 = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(bW-bb)) % 64))
cN:
	bX = base.I32_wrap_i64(d6)
	bY = 1
	bZ = bY << (uint(bb) % 32)
	if uint32(U) < 1031 {
		goto cO
	}
	bc = bX
cP:
	if aB < 0 {
		goto cQ
	}
	b0 = bc
cR:
	b1 = b0
	goto cf
cM:
	d6 = aB << (uint(base.I64_extend_i32_u(bb-bW)) % 64)
	goto cN
cO:
	bc = int32(int64(bX&(bZ-bY)) + int64(bZ))
	goto cP
cQ:
	b0 = 0 - bc
	goto cR
cg:
	b4 = 1
	goto ch
cn:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	b9 = 1
	goto co
cj:
	b7 = 25494080
	goto ck
cl:
	b8 = 25493792
	goto cm
bZ:
	if uint64(aY) < 18446743528248705024 {
		goto cS
	}
	d9 = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(aY)))
cT:
	aC = d9
	goto b0
cS:
	d9 = aY
	goto cT
b1:
	be = (X - 1023) & 65535
	cb = 52
	if 1076 <= uint32(X) {
		goto cU
	}
	ea = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(cb-be)) % 64))
cV:
	cc = base.I32_wrap_i64(ea)
	cd = 1
	ce = cd << (uint(be) % 32)
	if uint32(X) < 1039 {
		goto cW
	}
	bf = cc
cX:
	if aC < 0 {
		goto cY
	}
	cf = bf
cZ:
	cg = cf
	goto b2
cU:
	ea = aC << (uint(base.I64_extend_i32_u(be-cb)) % 64)
	goto cV
cW:
	bf = int32(int64(cc&(ce-cd)) + int64(ce))
	goto cX
cY:
	cf = 0 - bf
	goto cZ
b3:
	cj = 1
	goto b4
ca:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	co = 1
	goto cb
b6:
	cm = 25494080
	goto b7
b8:
	cn = 25493792
	goto b9
bM:
	if uint64(aZ) < 18446743528248705024 {
		goto c0
	}
	ed = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(aZ)))
c1:
	aD = ed
	goto bN
c0:
	ed = aZ
	goto c1
bO:
	bh = (aa - 1023) & 65535
	cq = 52
	if 1076 <= uint32(aa) {
		goto c2
	}
	ee = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(cq-bh)) % 64))
c3:
	cr = base.I32_wrap_i64(ee)
	cs = 1
	ct = cs << (uint(bh) % 32)
	if uint32(aa) < 1039 {
		goto c4
	}
	bi = cr
c5:
	if aD < 0 {
		goto c6
	}
	cu = bi
c7:
	cv = cu
	goto bP
c2:
	ee = aD << (uint(base.I64_extend_i32_u(bh-cq)) % 64)
	goto c3
c4:
	bi = int32(int64(cr&(ct-cs)) + int64(ct))
	goto c5
c6:
	cu = 0 - bi
	goto c7
bQ:
	cy = 1
	goto bR
bX:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	cD = 1
	goto bY
bT:
	cB = 25494080
	goto bU
bV:
	cC = 25493792
	goto bW
bz:
	if uint64(a0) < 18446743528248705024 {
		goto c8
	}
	eh = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(a0)))
c9:
	aE = eh
	goto bA
c8:
	eh = a0
	goto c9
bB:
	bk = (ad - 1023) & 65535
	cF = 52
	if 1076 <= uint32(ad) {
		goto da
	}
	ei = int64(uint64(aE) >> (uint(base.I64_extend_i32_u(cF-bk)) % 64))
db:
	cG = base.I32_wrap_i64(ei)
	cH = 1
	cI = cH << (uint(bk) % 32)
	if uint32(ad) < 1055 {
		goto dc
	}
	bl = cG
dd:
	if aE < 0 {
		goto de
	}
	cJ = bl
df:
	cK = cJ
	goto bC
da:
	ei = aE << (uint(base.I64_extend_i32_u(bk-cF)) % 64)
	goto db
dc:
	bl = int32(int64(cG&(cI-cH)) + int64(cI))
	goto dd
de:
	cJ = 0 - bl
	goto df
bD:
	cN = 1
	goto bE
bK:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	cS = 1
	goto bL
bG:
	cQ = 25494080
	goto bH
bI:
	cR = 25493792
	goto bJ
bm:
	if uint64(a1) < 18446743528248705024 {
		goto dg
	}
	el = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(a1)))
dh:
	aF = el
	goto bn
dg:
	el = a1
	goto dh
bo:
	bn = (ag - 1023) & 65535
	cU = 52
	if 1076 <= uint32(ag) {
		goto di
	}
	em = int64(uint64(aF) >> (uint(base.I64_extend_i32_u(cU-bn)) % 64))
dj:
	cV = base.I32_wrap_i64(em)
	cW = 1
	cX = cW << (uint(bn) % 32)
	if uint32(ag) < 1055 {
		goto dk
	}
	bo = cV
dl:
	if aF < 0 {
		goto dm
	}
	cY = bo
dn:
	cZ = cY
	goto bp
di:
	em = aF << (uint(base.I64_extend_i32_u(bn-cU)) % 64)
	goto dj
dk:
	bo = int32(int64(cV&(cX-cW)) + int64(cX))
	goto dl
dm:
	cY = 0 - bo
	goto dn
bq:
	c2 = 1
	goto br
bx:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	c7 = 1
	goto by
bt:
	c5 = 25494080
	goto bu
bv:
	c6 = 25493792
	goto bw
bb:
	if uint64(a2) < 18446743528248705024 {
		goto do
	}
	eI = base.F64_convert_i32_s(base.I32_wrap_i64(a2))
dp:
	d = a6
	eJ = eI
	goto bc
do:
	eI = base.F64_reinterpret_i64(a2)
	goto dp
bd:
	da = 1
	goto be
bk:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	df = 1
	goto bl
bg:
	dd = 25494080
	goto bh
bi:
	de = 25493792
	goto bj
a0:
	if uint64(a3) < 18446743528248705024 {
		goto dq
	}
	eK = base.F64_convert_i32_s(base.I32_wrap_i64(a3))
dr:
	e = a6
	eL = eK
	goto a1
dq:
	eK = base.F64_reinterpret_i64(a3)
	goto dr
a2:
	di = 1
	goto a3
a9:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dn = 1
	goto ba
a5:
	dl = 25494080
	goto a6
a7:
	dm = 25493792
	goto a8
aO:
	if uint64(a4) < 18446743528248705024 {
		goto ds
	}
	eM = base.F64_convert_i32_s(base.I32_wrap_i64(a4))
dt:
	aH = eM
	goto aP
ds:
	eM = base.F64_reinterpret_i64(a4)
	goto dt
aQ:
	aR = aQ&1 + aQ
	goto B
aR:
	dq = 1
	goto aS
aY:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dv = 1
	goto aZ
aU:
	dt = 25494080
	goto aV
aW:
	du = 25493792
	goto aX
aD:
	h7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(bt) < 3 {
		goto du
	}
	bu = h7
dv:
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	if bt != 1 {
		goto dw
	}
	bB = ev
dx:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if h8&8 != 0 {
		goto dy
	}
	ew = bB
dz:
	ex = ew
	goto aE
du:
	bu = ap + 8
	goto dv
dw:
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(bu)+4)))
	bB = jk<<32 | ev
	goto dx
dy:
	ew = 0 - bB
	goto dz
aF:
	dy = 1
	goto aG
aM:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dD = 1
	goto aN
aI:
	dB = 25494080
	goto aJ
aK:
	dC = 25493792
	goto aL
as:
	iv = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(bw) < 3 {
		goto dA
	}
	bx = iv
dB:
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	if bw != 1 {
		goto dC
	}
	bC = eA
dD:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if iw&8 != 0 {
		goto dE
	}
	eB = bC
dF:
	eC = eB
	goto at
dA:
	bx = as + 8
	goto dB
dC:
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(bx)+4)))
	bC = jl<<32 | eA
	goto dD
dE:
	eB = 0 - bC
	goto dF
au:
	dG = 1
	goto av
aB:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dL = 1
	goto aC
ax:
	dJ = 25494080
	goto ay
az:
	dK = 25493792
	goto aA
ae:
	if uint64(a5) < 18446743528248705024 {
		goto dG
	}
	eF = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(a5)))
dH:
	aG = eF
	goto af
dG:
	eF = a5
	goto dH
ag:
	if aG&4503599627370495 == 0 {
		goto dI
	}
	dM = int32(uint32(P)>>10)&511 | 512
dJ:
	ax = av | dM | 31744
	goto o
dI:
	dM = 0
	goto dJ
ah:
	ax = av | 31744
	goto o
ai:
	dO = int32(uint32(P) >> 10)
	ax = (dO|base.B2i32(P&511|dN != 0))&int32(uint32(P)>>9)&1 + (dO&2097151 - 1032192 | av)
	goto o
aj:
	dV = 1
	goto ak
aq:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
al:
	d0 = 1
	goto ar
am:
	dY = 25494080
	goto an
ao:
	dZ = 25493792
	goto ap
}
func Fn6242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, a6, a7, U, a8, K, a9, L, ba, bb, bc, bd, V, be, N int64
	var bf, O, bg int64
	var W, en, eo, ep, eq, bh, er, bi, bj, es, bk, X, h, bl, f, e int32
	var et, eu, Y, bm, bn, bo, z, bp, bq, br, i, bs, j, ev, bt, ew int32
	var Z, ex, bu, ey, bv, ez, eA, eB, eC, bw, bx, by, bz, bA, aa, bB int32
	var ab, eD, bC, bD, bE, k, bF, l, eE, bG, eF, ac, eG, bH, eH, bI int32
	var eI, eJ, eK, eL, bJ, bK, bL, bM, bN, ad, bO, ae, eM, bP, bQ, bR int32
	var n, bS, o, eN, bT, eO, bU, eP, bV, eQ, af, eR, eS, eT, eU, bW int32
	var bX, bY, ag, ah, bZ, ai, eV, b0, b1, b2, b3, b4, b5, b6, p, b7 int32
	var q, eW, b8, eX, b9, eY, ca, eZ, aj, e0, e1, e2, e3, cb, ak, cc int32
	var al, cd, ce, A, cf, cg, ch, ci, am, D, an, cj, ck, cl, cm, ao int32
	var cn, co, cp, cq, cr, ap, cs, aq, E, ar, ct, cu, cv, cw, as, cx int32
	var at, cy, cz, au, cA, av, F, aw, cB, cC, cD, cE, ax, cF, ay, cG int32
	var cH, cI, cJ, az, cK, aA, e4, cL, cM, cN, cO, g, e5, e6, aB, cP int32
	var cQ, cR, P, cS, cT, e7, e8, cU, e9, B, cV, Q, fa, cW, cX, fb int32
	var fc, fd, fe, ff, fg, aC, R, c, cY, fh, fi, aD, cZ, c0, c1, G int32
	var c2, c3, c4, c5, c6, c7, aE, aF, aG, c8, fj, c9, da, db, dc, dd int32
	var de, df, r, dg, s, fk, dh, fl, di, fm, dj, fn, aH, fo, fp, fq int32
	var fr, dk, t, dl, u, fs, dm, ft, dn, fu, do, fv, aI, fw, fx, fy int32
	var fz, dp, dq, dr, v, ds, w, fA, dt, fB, aJ, fC, du, fD, dv, fE int32
	var fF, fG, fH, dw, dx, dy, x, dz, y, fI, dA, fJ, aK, fK, dB, fL int32
	var dC, fM, fN, fO, fP, dD, dE, dF, dG, aL, aM, dH, dI, C, dJ, dK int32
	var dL, dM, aN, dN, H, aO, dO, dP, dQ, dR, aP, dS, dT, dU, dV, aQ int32
	var dW, aR, I, aS, dX, dY, dZ, d0, aT, d1, aU, d2, aV, d3, aW, J int32
	var aX, d4, d5, d6, d7, aY, d8, aZ, d9, d, ea, eb, a0, a1, ec, fQ int32
	var ed, ee, ef, eg, a2, a3, eh, fR, ei, ej, ek, a4, a5, el, fS, em int32
	var fT, fU float32
	if l2 == 0 {
		goto q
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if S&-4294967296 != -498216206336 {
		goto f
	}
	W = l1 + 16
	T = *(*int64)(unsafe.Add(a, uint32(W)))
	if T&-4294967296 != -498216206336 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en-16))))
	if eo&8 == 0 {
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep-16))))
	if eq&8 == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)+16)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if er != 0 {
		goto r
	}
	bi = 24
s:
	bj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(T)+16)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if es != 0 {
		goto t
	}
	bk = 24
u:
	if bh+bi != bj+bk {
		X = W
		goto c
	}
h:
	cN = 1
	bb = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if bb&-4294967296 != -523986010112 {
		goto v
	}
	cO = 0
w:
	g = l3<<(uint(cN)%32) + cO
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aB = *(*int32)(unsafe.Add(a, uint32(e6)))
	cP = 25494368
	if uint32(aB) < uint32(cP) {
		goto x
	}
	cQ = cP
y:
	if uint32(aB) < 25494080 {
		goto z
	}
	cR = cQ
A:
	P = base.I32_div_s(aB-cR, int32(24))
	if P&-2 == 2 {
		goto B
	}
	if base.B2i32(int32(base.Ui32(int32(28671))>>(uint(P)%32))&1 == 0)|base.B2i32(14 < uint32(P)) != 0 {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7&-1048576)+32))
	cU = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[20])))
	B = e9 * l2
	m.StepsLeft = b - 1
	cV = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if cV == cU {
		goto D
	}
	c = cV
E:
	if B != 0 {
		goto F
	}
G:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aD = *(*int32)(unsafe.Add(a, uint32(fi)))
	cZ = 25494368
	if uint32(aD) < uint32(cZ) {
		goto H
	}
	c0 = cZ
I:
	if uint32(aD) < 25494080 {
		goto J
	}
	c1 = c0
K:
	G = base.I32_div_s(aD-c1, int32(24))
	switch G {
	case 0:
		goto L
	case 1, 8:
		goto M
	case 2, 3:
		goto b
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	default:
	case 11:
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
i:
	a4 = ej
	a5 = ek
	el = c3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(fS)
	em = el - 1
	if em != 0 {
		a4 = a4 + 4
		a5 = a5 + 2
		el = em
		goto S
	}
	goto b
j:
	a2 = ef
	a3 = eg
	eh = c5
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(fR)
	ei = eh - 1
	if ei != 0 {
		a2 = a2 + 4
		a3 = a3 + 2
		eh = ei
		goto T
	}
	goto b
k:
	a0 = ea
	a1 = eb
	ec = c7
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(fQ)
	ed = 1
	ee = ec - ed
	if ee != 0 {
		a0 = a0 + ed
		a1 = a1 + 2
		ec = ee
		goto U
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return d
c:
	h = 1
	a6 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if a6&-4294967296 != -523986010112 {
		goto V
	}
	bl = 0
W:
	f = l3<<(uint(h)%32) + bl
	a7 = *(*int64)(unsafe.Add(a, uint32(X)+24))
	if a7&-4294967296 != -523986010112 {
		goto X
	}
	e = 0
Y:
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	Y = *(*int32)(unsafe.Add(a, uint32(eu)))
	bm = 25494368
	if uint32(Y) < uint32(bm) {
		goto Z
	}
	bn = bm
aa:
	if uint32(Y) < 25494080 {
		goto ab
	}
	bo = bn
ac:
	z = base.I32_div_s(Y-bo, int32(24))
	if z&-2 == 2 {
		goto ad
	}
	switch z {
	case 0:
		goto ae
	case 1, 8:
		goto af
	case 2, 3:
		d = h
		goto a
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	default:
	case 11:
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.I32_wrap_i64(S) == base.I32_wrap_i64(T) {
		goto h
	}
	X = W
	goto c
f:
	if l0 == l1 {
		goto h
	}
	X = l1 + 16
	goto c
r:
	bi = 96
	goto s
t:
	bk = 96
	goto u
V:
	bl = base.I32_wrap_i64(a6)
	goto W
X:
	e = base.I32_wrap_i64(a7)
	goto Y
Z:
	bn = 25494080
	goto aa
ab:
	bo = 25493792
	goto ac
ad:
	bp = l2 << 1
	if bp == 0 {
		d = h
		goto a
	}
	base.MemoryCopy(m, f, e, bp)
	m.StepsLeft = b
	return 1
l:
	az = cI
	cK = bR
	aA = cJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(e4)
	cL = 1
	cM = cK - cL
	if cM != 0 {
		az = az + 2
		cK = cM
		aA = aA + cL
		goto al
	}
	d = h
	goto a
aj:
	au = f
	cA = l2
	av = e
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(av)))
	F = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if uint32(F) < 1023 {
		ay = 0
		goto m
	}
	if 1090 < uint32(F) {
		ay = 0
		goto m
	}
	aw = (F - 1023) & 65535
	cB = 52
	if 1076 <= uint32(F) {
		goto an
	}
	ba = int64(uint64(L) >> (uint(base.I64_extend_i32_u(cB-aw)) % 64))
ao:
	cC = base.I32_wrap_i64(ba)
	cD = 1
	cE = cD << (uint(aw) % 32)
	if uint32(F) < 1039 {
		goto ap
	}
	ax = cC
aq:
	if L < 0 {
		goto ar
	}
	cF = ax
as:
	ay = cF
m:
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(ay)
	cG = 1
	cH = cA - cG
	if cH != 0 {
		au = au + 2
		cA = cH
		av = av + 8
		goto am
	}
	d = cG
	goto a
ai:
	ap = f
	cs = l2
	aq = e
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*float32)(unsafe.Add(a, uint32(aq)))
	K = base.I64_reinterpret_f64(base.F64_promote_f32(fT))
	E = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if uint32(E) < 1023 {
		at = 0
		goto n
	}
	if 1090 < uint32(E) {
		at = 0
		goto n
	}
	ar = (E - 1023) & 65535
	ct = 52
	if 1076 <= uint32(E) {
		goto au
	}
	a9 = int64(uint64(K) >> (uint(base.I64_extend_i32_u(ct-ar)) % 64))
av:
	cu = base.I32_wrap_i64(a9)
	cv = 1
	cw = cv << (uint(ar) % 32)
	if uint32(E) < 1039 {
		goto aw
	}
	as = cu
ax:
	if K < 0 {
		goto ay
	}
	cx = as
az:
	at = cx
n:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(at)
	cy = 1
	cz = cs - cy
	if cz != 0 {
		ap = ap + 2
		cs = cz
		aq = aq + 4
		goto at
	}
	d = cy
	goto a
ak:
	ak = f
	cc = l2
	al = e
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	ce = cd << 16 & -2147483648
	A = cd & 32767
	if A != 0 {
		goto aB
	}
	am = ce
aC:
	D = int32(uint32(am)>>20) & 2047
	if base.B2i32(uint32(D) < 1023)|base.B2i32(1090 < uint32(D)) == 0 {
		goto aD
	}
	co = 0
aE:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(co)
	cq = 1
	cr = cc - cq
	if cr != 0 {
		ak = ak + cp
		cc = cr
		al = al + cp
		goto aA
	}
	d = cq
	goto a
ae:
	ag = (l2 - z) & 7
	if ag == 0 {
		goto aF
	}
	ah = f
	bZ = ag
	ai = e
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(eV)
	b0 = 1
	b1 = ai + b0
	b2 = ah + 2
	b3 = bZ - b0
	if b3 != 0 {
		ah = b2
		bZ = b3
		ai = b1
		goto aG
	}
	b4 = b2
	b5 = b1
	b6 = ag + z
aH:
	if 4294967288 < uint32(z-l2) {
		d = h
		goto a
	}
	p = b4
	b7 = l2 - b6
	q = b5
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(eW)
	b8 = 2
	eX = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	*(*uint16)(unsafe.Add(a, uint32(p+b8))) = uint16(eX)
	b9 = 4
	eY = int32(*(*int8)(unsafe.Add(a, uint32(q+b8))))
	*(*uint16)(unsafe.Add(a, uint32(p+b9))) = uint16(eY)
	ca = 6
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(q+3))))
	*(*uint16)(unsafe.Add(a, uint32(p+ca))) = uint16(eZ)
	aj = 8
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(q+b9))))
	*(*uint16)(unsafe.Add(a, uint32(p+aj))) = uint16(e0)
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(p+10))) = uint16(e1)
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(q+ca))))
	*(*uint16)(unsafe.Add(a, uint32(p+12))) = uint16(e2)
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(e3)
	cb = b7 - aj
	if cb != 0 {
		p = p + 16
		b7 = cb
		q = q + aj
		goto aI
	}
	d = h
	goto a
af:
	bQ = 7
	bR = l2 & bQ
	if uint32(l2-1) < uint32(bQ) {
		cI = f
		cJ = e
		goto l
	}
	n = f
	bS = l2 & -8
	o = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eN)
	bT = 2
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*uint16)(unsafe.Add(a, uint32(n+bT))) = uint16(eO)
	bU = 4
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(o+bT))))
	*(*uint16)(unsafe.Add(a, uint32(n+bU))) = uint16(eP)
	bV = 6
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*uint16)(unsafe.Add(a, uint32(n+bV))) = uint16(eQ)
	af = 8
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(o+bU))))
	*(*uint16)(unsafe.Add(a, uint32(n+af))) = uint16(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(eS)
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(o+bV))))
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+14))) = uint16(eU)
	bW = n + 16
	bX = o + af
	bY = bS - af
	if bY != 0 {
		n = bW
		bS = bY
		o = bX
		goto aJ
	}
	if bR != 0 {
		cI = bW
		cJ = bX
		goto l
	}
	m.StepsLeft = b
	return 1
ag:
	bD = 7
	bE = l2 & bD
	if uint32(bD) <= uint32(l2-1) {
		goto aK
	}
	bM = f
	bN = e
aL:
	ad = bM
	bO = bE
	ae = bN
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(eM)
	bP = bO - 1
	if bP != 0 {
		ad = ad + 2
		bO = bP
		ae = ae + 4
		goto aM
	}
	d = h
	goto a
ah:
	bq = 7
	br = l2 & bq
	if uint32(bq) <= uint32(l2-1) {
		goto aN
	}
	bz = f
	bA = e
aO:
	aa = bz
	bB = br
	ab = bA
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(eD)
	bC = bB - 1
	if bC != 0 {
		aa = aa + 2
		bB = bC
		ab = ab + 4
		goto aP
	}
	d = h
	goto a
aN:
	i = f
	bs = l2 & -8
	j = e
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ev)
	bt = 4
	ew = *(*int32)(unsafe.Add(a, uint32(j+bt)))
	*(*uint16)(unsafe.Add(a, uint32(i+2))) = uint16(ew)
	Z = 8
	ex = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	*(*uint16)(unsafe.Add(a, uint32(i+bt))) = uint16(ex)
	bu = 12
	ey = *(*int32)(unsafe.Add(a, uint32(j+bu)))
	*(*uint16)(unsafe.Add(a, uint32(i+6))) = uint16(ey)
	bv = 16
	ez = *(*int32)(unsafe.Add(a, uint32(j+bv)))
	*(*uint16)(unsafe.Add(a, uint32(i+Z))) = uint16(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint16)(unsafe.Add(a, uint32(i+bu))) = uint16(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(eC)
	bw = i + bv
	bx = j + 32
	by = bs - Z
	if by != 0 {
		i = bw
		bs = by
		j = bx
		goto aQ
	}
	if br == 0 {
		d = h
		goto a
	}
	bz = bw
	bA = bx
	goto aO
aK:
	k = f
	bF = l2 & -8
	l = e
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(eE)
	bG = 4
	eF = *(*int32)(unsafe.Add(a, uint32(l+bG)))
	*(*uint16)(unsafe.Add(a, uint32(k+2))) = uint16(eF)
	ac = 8
	eG = *(*int32)(unsafe.Add(a, uint32(l+ac)))
	*(*uint16)(unsafe.Add(a, uint32(k+bG))) = uint16(eG)
	bH = 12
	eH = *(*int32)(unsafe.Add(a, uint32(l+bH)))
	*(*uint16)(unsafe.Add(a, uint32(k+6))) = uint16(eH)
	bI = 16
	eI = *(*int32)(unsafe.Add(a, uint32(l+bI)))
	*(*uint16)(unsafe.Add(a, uint32(k+ac))) = uint16(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*uint16)(unsafe.Add(a, uint32(k+10))) = uint16(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*uint16)(unsafe.Add(a, uint32(k+bH))) = uint16(eK)
	eL = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*uint16)(unsafe.Add(a, uint32(k+14))) = uint16(eL)
	bJ = k + bI
	bK = l + 32
	bL = bF - ac
	if bL != 0 {
		k = bJ
		bF = bL
		l = bK
		goto aR
	}
	if bE == 0 {
		d = h
		goto a
	}
	bM = bJ
	bN = bK
	goto aL
aF:
	b4 = f
	b5 = e
	b6 = z
	goto aH
aB:
	cf = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(A)))%32)) | int64(ce))
	if uint32(A) <= 1023 {
		goto aS
	}
	ch = A
	ci = cf
aT:
	am = ci + ch<<10
	goto aC
aS:
	cg = base.I32_clz(A) - 21
	ch = A << (uint(cg) % 32)
	ci = cf - cg<<20
	goto aT
aD:
	U = base.I64_extend_i32_u(am) << 32
	an = (D - 1023) & 65535
	cj = 52
	if 1076 <= uint32(D) {
		goto aU
	}
	a8 = int64(uint64(U) >> (uint(base.I64_extend_i32_u(cj-an)) % 64))
aV:
	ck = base.I32_wrap_i64(a8)
	cl = 1
	cm = cl << (uint(an) % 32)
	if uint32(D) < 1039 {
		goto aW
	}
	ao = ck
aX:
	if U < 0 {
		goto aY
	}
	cn = ao
aZ:
	co = cn
	goto aE
aU:
	a8 = U << (uint(base.I64_extend_i32_u(an-cj)) % 64)
	goto aV
aW:
	ao = int32(int64(ck&(cm-cl)) + int64(cm))
	goto aX
aY:
	cn = 0 - ao
	goto aZ
au:
	a9 = K << (uint(base.I64_extend_i32_u(ar-ct)) % 64)
	goto av
aw:
	as = int32(int64(cu&(cw-cv)) + int64(cw))
	goto ax
ay:
	cx = 0 - as
	goto az
an:
	ba = L << (uint(base.I64_extend_i32_u(aw-cB)) % 64)
	goto ao
ap:
	ax = int32(int64(cC&(cE-cD)) + int64(cE))
	goto aq
ar:
	cF = 0 - ax
	goto as
v:
	cO = base.I32_wrap_i64(bb)
	goto w
x:
	cQ = 25494080
	goto y
z:
	cR = 25493792
	goto A
B:
	cS = l2 << 1
	if cS == 0 {
		d = cN
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if bc&-4294967296 != -523986010112 {
		goto a0
	}
	cT = 0
a1:
	base.MemoryCopy(m, g, cT, cS)
	m.StepsLeft = b
	return 1
a0:
	cT = base.I32_wrap_i64(bc)
	goto a1
D:
	Q = 0
	fa = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fa+172)))
	cX = *(*int32)(unsafe.Add(a, uint32(e8)))
	fb = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	if cW != fb {
		aC = Q
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cW)+112))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+968))
	if fd != 0 {
		aC = Q
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, cX+832)
	a = m.M
	b = m.StepsLeft
	switch Q {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if R == 0 {
		d = cU
		goto a
	}
	c = R
	goto E
d:
	R = aC
	goto e
a2:
	m.StepsLeft = b - 1
	fg = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	aC = fg
	goto d
a4:
	m.StepsLeft = b - 1
	ff = Fn1064(m, Q, B)
	a = m.M
	b = m.StepsLeft
	R = ff
	goto e
a3:
	m.StepsLeft = b - 1
	fe = Fn1063(m, B, 1)
	a = m.M
	b = m.StepsLeft
	R = fe
	goto e
F:
	bd = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if bd&-4294967296 != -523986010112 {
		goto a5
	}
	cY = 0
a6:
	base.MemoryCopy(m, c, cY, B)
	goto G
a5:
	cY = base.I32_wrap_i64(bd)
	goto a6
Q:
	aV = c
	d3 = l2
	aW = g
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(aV)))
	J = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if uint32(J) < 1023 {
		aZ = 0
		goto o
	}
	if 1090 < uint32(J) {
		aZ = 0
		goto o
	}
	aX = (J - 1023) & 65535
	d4 = 52
	if 1076 <= uint32(J) {
		goto a8
	}
	bg = int64(uint64(O) >> (uint(base.I64_extend_i32_u(d4-aX)) % 64))
a9:
	d5 = base.I32_wrap_i64(bg)
	d6 = 1
	d7 = d6 << (uint(aX) % 32)
	if uint32(J) < 1039 {
		goto ba
	}
	aY = d5
bb:
	if O < 0 {
		goto bc
	}
	d8 = aY
bd:
	aZ = d8
o:
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(aZ)
	d9 = d3 - 1
	if d9 != 0 {
		aV = aV + 8
		d3 = d9
		aW = aW + 2
		goto a7
	}
	goto b
P:
	aQ = c
	dW = l2
	aR = g
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*float32)(unsafe.Add(a, uint32(aQ)))
	N = base.I64_reinterpret_f64(base.F64_promote_f32(fU))
	I = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if uint32(I) < 1023 {
		aU = 0
		goto p
	}
	if 1090 < uint32(I) {
		aU = 0
		goto p
	}
	aS = (I - 1023) & 65535
	dX = 52
	if 1076 <= uint32(I) {
		goto bf
	}
	bf = int64(uint64(N) >> (uint(base.I64_extend_i32_u(dX-aS)) % 64))
bg:
	dY = base.I32_wrap_i64(bf)
	dZ = 1
	d0 = dZ << (uint(aS) % 32)
	if uint32(I) < 1039 {
		goto bh
	}
	aT = dY
bi:
	if N < 0 {
		goto bj
	}
	d1 = aT
bk:
	aU = d1
p:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(aU)
	d2 = dW - 1
	if d2 != 0 {
		aQ = aQ + 4
		dW = d2
		aR = aR + 2
		goto be
	}
	goto b
R:
	dG = l2
	aL = g
	aM = c
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	dI = dH << 16 & -2147483648
	C = dH & 32767
	if C != 0 {
		goto bm
	}
	aN = dI
bn:
	dN = 0
	H = int32(uint32(aN)>>20) & 2047
	if base.B2i32(uint32(H) < 1023)|base.B2i32(1090 < uint32(H)) == dN {
		goto bo
	}
	dT = dN
bp:
	dU = 2
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(dT)
	dV = dG - 1
	if dV != 0 {
		dG = dV
		aL = aL + dU
		aM = aM + dU
		goto bl
	}
	goto b
bq:
	x = c
	dz = l2 & -8
	y = g
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(fI)
	dA = 4
	fJ = *(*int32)(unsafe.Add(a, uint32(x+dA)))
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(fJ)
	aK = 8
	fK = *(*int32)(unsafe.Add(a, uint32(x+aK)))
	*(*uint16)(unsafe.Add(a, uint32(y+dA))) = uint16(fK)
	dB = 12
	fL = *(*int32)(unsafe.Add(a, uint32(x+dB)))
	*(*uint16)(unsafe.Add(a, uint32(y+6))) = uint16(fL)
	dC = 16
	fM = *(*int32)(unsafe.Add(a, uint32(x+dC)))
	*(*uint16)(unsafe.Add(a, uint32(y+aK))) = uint16(fM)
	fN = *(*int32)(unsafe.Add(a, uint32(x+20)))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(x+24)))
	*(*uint16)(unsafe.Add(a, uint32(y+dB))) = uint16(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(x+28)))
	*(*uint16)(unsafe.Add(a, uint32(y+14))) = uint16(fP)
	dD = y + dC
	dE = x + 32
	dF = dz - aK
	if dF != 0 {
		x = dE
		dz = dF
		y = dD
		goto br
	}
	if c3 != 0 {
		ej = dE
		ek = dD
		goto i
	}
	goto b
bs:
	v = c
	ds = l2 & -8
	w = g
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(fA)
	dt = 4
	fB = *(*int32)(unsafe.Add(a, uint32(v+dt)))
	*(*uint16)(unsafe.Add(a, uint32(w+2))) = uint16(fB)
	aJ = 8
	fC = *(*int32)(unsafe.Add(a, uint32(v+aJ)))
	*(*uint16)(unsafe.Add(a, uint32(w+dt))) = uint16(fC)
	du = 12
	fD = *(*int32)(unsafe.Add(a, uint32(v+du)))
	*(*uint16)(unsafe.Add(a, uint32(w+6))) = uint16(fD)
	dv = 16
	fE = *(*int32)(unsafe.Add(a, uint32(v+dv)))
	*(*uint16)(unsafe.Add(a, uint32(w+aJ))) = uint16(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(v+20)))
	*(*uint16)(unsafe.Add(a, uint32(w+10))) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*uint16)(unsafe.Add(a, uint32(w+du))) = uint16(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(v+28)))
	*(*uint16)(unsafe.Add(a, uint32(w+14))) = uint16(fH)
	dw = w + dv
	dx = v + 32
	dy = ds - aJ
	if dy != 0 {
		v = dx
		ds = dy
		w = dw
		goto bt
	}
	if c5 != 0 {
		ef = dx
		eg = dw
		goto j
	}
	goto b
bu:
	t = c
	dl = l2 & -8
	u = g
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(fs)
	dm = 2
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*uint16)(unsafe.Add(a, uint32(u+dm))) = uint16(ft)
	dn = 4
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(t+dm))))
	*(*uint16)(unsafe.Add(a, uint32(u+dn))) = uint16(fu)
	do = 6
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*uint16)(unsafe.Add(a, uint32(u+do))) = uint16(fv)
	aI = 8
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(t+dn))))
	*(*uint16)(unsafe.Add(a, uint32(u+aI))) = uint16(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(fx)
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(t+do))))
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(fy)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*uint16)(unsafe.Add(a, uint32(u+14))) = uint16(fz)
	dp = u + 16
	dq = t + aI
	dr = dl - aI
	if dr != 0 {
		t = dq
		dl = dr
		u = dp
		goto bv
	}
	if c7 != 0 {
		ea = dq
		eb = dp
		goto k
	}
	goto b
L:
	aE = (l2 - G) & 7
	if aE == 0 {
		goto bw
	}
	aF = c
	aG = g
	c8 = aE
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(fj)
	c9 = 1
	da = aF + c9
	db = aG + 2
	dc = c8 - c9
	if dc != 0 {
		aF = da
		aG = db
		c8 = dc
		goto bx
	}
	dd = da
	de = db
	df = G + aE
by:
	if 4294967288 < uint32(G-l2) {
		goto b
	}
	r = dd
	dg = l2 - df
	s = de
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fk)
	dh = 2
	fl = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	*(*uint16)(unsafe.Add(a, uint32(s+dh))) = uint16(fl)
	di = 4
	fm = int32(*(*int8)(unsafe.Add(a, uint32(r+dh))))
	*(*uint16)(unsafe.Add(a, uint32(s+di))) = uint16(fm)
	dj = 6
	fn = int32(*(*int8)(unsafe.Add(a, uint32(r+3))))
	*(*uint16)(unsafe.Add(a, uint32(s+dj))) = uint16(fn)
	aH = 8
	fo = int32(*(*int8)(unsafe.Add(a, uint32(r+di))))
	*(*uint16)(unsafe.Add(a, uint32(s+aH))) = uint16(fo)
	fp = int32(*(*int8)(unsafe.Add(a, uint32(r+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(fp)
	fq = int32(*(*int8)(unsafe.Add(a, uint32(r+dj))))
	*(*uint16)(unsafe.Add(a, uint32(s+12))) = uint16(fq)
	fr = int32(*(*int8)(unsafe.Add(a, uint32(r+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+14))) = uint16(fr)
	dk = dg - aH
	if dk != 0 {
		r = r + aH
		dg = dk
		s = s + 16
		goto bz
	}
	goto b
M:
	c6 = 7
	c7 = l2 & c6
	if uint32(c6) <= uint32(l2-1) {
		goto bu
	}
	ea = c
	eb = g
	goto k
N:
	c4 = 7
	c5 = l2 & c4
	if uint32(c4) <= uint32(l2-1) {
		goto bs
	}
	ef = c
	eg = g
	goto j
O:
	c2 = 7
	c3 = l2 & c2
	if uint32(c2) <= uint32(l2-1) {
		goto bq
	}
	ej = c
	ek = g
	goto i
H:
	c0 = 25494080
	goto I
J:
	c1 = 25493792
	goto K
bw:
	dd = c
	de = g
	df = G
	goto by
bm:
	dJ = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(C)))%32)) | int64(dI))
	if uint32(C) <= 1023 {
		goto bA
	}
	dL = dJ
	dM = C
bB:
	aN = dL + dM<<10
	goto bn
bA:
	dK = base.I32_clz(C) - 21
	dL = dJ - dK<<20
	dM = C << (uint(dK) % 32)
	goto bB
bo:
	V = base.I64_extend_i32_u(aN) << 32
	aO = (H - 1023) & 65535
	dO = 52
	if 1076 <= uint32(H) {
		goto bC
	}
	be = int64(uint64(V) >> (uint(base.I64_extend_i32_u(dO-aO)) % 64))
bD:
	dP = base.I32_wrap_i64(be)
	dQ = 1
	dR = dQ << (uint(aO) % 32)
	if uint32(H) < 1039 {
		goto bE
	}
	aP = dP
bF:
	if V < 0 {
		goto bG
	}
	dS = aP
bH:
	dT = dS
	goto bp
bC:
	be = V << (uint(base.I64_extend_i32_u(aO-dO)) % 64)
	goto bD
bE:
	aP = int32(int64(dP&(dR-dQ)) + int64(dR))
	goto bF
bG:
	dS = 0 - aP
	goto bH
bf:
	bf = N << (uint(base.I64_extend_i32_u(aS-dX)) % 64)
	goto bg
bh:
	aT = int32(int64(dY&(d0-dZ)) + int64(d0))
	goto bi
bj:
	d1 = 0 - aT
	goto bk
a8:
	bg = O << (uint(base.I64_extend_i32_u(aX-d4)) % 64)
	goto a9
ba:
	aY = int32(int64(d5&(d7-d6)) + int64(d7))
	goto bb
bc:
	d8 = 0 - aY
	goto bd
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, ee, ef, eg, eh, a6, ei, a7, a8, ej, a9, T, ba, f, e int32
	var ek, el, U, bb, bc, bd, z, be, bf, bg, i, bh, j, em, bi, en int32
	var V, eo, bj, ep, bk, eq, er, es, et, bl, bm, bn, bo, bp, W, bq int32
	var X, eu, br, bs, bt, k, bu, l, ev, bv, ew, Y, ex, bw, ey, bx int32
	var ez, eA, eB, eC, by, bz, bA, bB, bC, Z, bD, aa, eD, bE, bF, bG int32
	var n, bH, o, eE, bI, eF, ab, eG, eH, eI, eJ, eK, eL, bJ, bK, bL int32
	var ac, ad, bM, ae, eM, bN, bO, bP, bQ, bR, bS, bT, p, bU, q, eN int32
	var bV, eO, af, eP, eQ, eR, eS, eT, eU, bW, ag, bX, ah, bY, bZ, A int32
	var b0, b1, b2, b3, ai, D, aj, b4, b5, b6, b7, ak, b8, b9, ca, cb int32
	var al, cc, am, E, an, cd, ce, cf, cg, ao, ch, ap, ci, cj, ck, aq int32
	var cl, ar, F, as, cm, cn, co, cp, at, cq, au, cr, cs, ct, cu, av int32
	var cv, aw, eV, cw, cx, cy, g, eW, eX, ax, cz, cA, cB, K, cC, cD int32
	var eY, eZ, cE, e0, B, cF, L, e1, cG, cH, e2, e3, e4, e5, e6, e7 int32
	var ay, N, d, cI, e8, e9, az, cJ, cK, cL, G, cM, cN, cO, cP, cQ int32
	var cR, aA, aB, aC, cS, fa, cT, cU, cV, cW, cX, cY, cZ, r, c0, s int32
	var fb, c1, fc, aD, fd, fe, ff, fg, fh, fi, c2, t, c3, u, fj, c4 int32
	var fk, aE, fl, fm, fn, fo, fp, fq, c5, c6, c7, v, c8, w, fr, c9 int32
	var fs, aF, ft, da, fu, db, fv, fw, fx, fy, dc, dd, de, x, df, y int32
	var fz, dg, fA, aG, fB, dh, fC, di, fD, fE, fF, fG, dj, dk, dl, dm int32
	var aH, aI, dn, do, C, dp, dq, dr, ds, aJ, dt, H, aK, du, dv, dw int32
	var dx, aL, dy, dz, dA, aM, dB, aN, I, aO, dC, dD, dE, dF, aP, dG int32
	var aQ, dH, dI, aR, dJ, aS, J, aT, dK, dL, dM, dN, aU, dO, aV, dP int32
	var c, dQ, dR, aW, aX, dS, fH, dT, dU, dV, dW, aY, aZ, dX, fI, dY int32
	var dZ, d0, a0, a1, d1, fJ, d2 int32
	var a2, a3, d3, d4, a4, d5, O, d6, P, d7, d8, d9, ea, a5, eb, Q int64
	var ec, R, ed int64
	var fK, fL float32
	h = 1
	if l2 == 0 {
		c = h
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if a2&-4294967296 != -498216206336 {
		goto f
	}
	S = l1 + 16
	a3 = *(*int64)(unsafe.Add(a, uint32(S)))
	if a3&-4294967296 != -498216206336 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee-16))))
	if ef&8 == 0 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg-16))))
	if eh&8 == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a2)+16)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ei != 0 {
		goto q
	}
	a7 = 24
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)+16)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ej != 0 {
		goto s
	}
	a9 = 24
t:
	if a6+a7 != a8+a9 {
		T = S
		goto c
	}
h:
	d8 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d8&-4294967296 != -523986010112 {
		goto u
	}
	cy = 0
v:
	g = l3<<2 + cy
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ax = *(*int32)(unsafe.Add(a, uint32(eX)))
	cz = 25494368
	if uint32(ax) < uint32(cz) {
		goto w
	}
	cA = cz
x:
	if uint32(ax) < 25494080 {
		goto y
	}
	cB = cA
z:
	K = base.I32_div_s(ax-cB, int32(24))
	if K&-2 == 4 {
		goto A
	}
	if base.B2i32(int32(base.Ui32(int32(28671))>>(uint(K)%32))&1 == 0)|base.B2i32(14 < uint32(K)) != 0 {
		goto B
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY&-1048576)+32))
	cE = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[20])))
	B = e0 * l2
	m.StepsLeft = b - 1
	cF = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if cF == cE {
		goto C
	}
	d = cF
D:
	if B != 0 {
		goto E
	}
F:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	az = *(*int32)(unsafe.Add(a, uint32(e9)))
	cJ = 25494368
	if uint32(az) < uint32(cJ) {
		goto G
	}
	cK = cJ
H:
	if uint32(az) < 25494080 {
		goto I
	}
	cL = cK
J:
	G = base.I32_div_s(az-cL, int32(24))
	switch G {
	case 0:
		goto K
	case 1, 8:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4, 5:
		goto b
	case 6:
		goto O
	case 7:
		goto P
	default:
	case 11:
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
i:
	a0 = dZ
	a1 = d0
	d1 = cN
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	d2 = d1 - 1
	if d2 != 0 {
		a0 = a0 + 2
		a1 = a1 + 4
		d1 = d2
		goto R
	}
	goto b
j:
	aY = dV
	aZ = dW
	dX = cP
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*int16)(unsafe.Add(a, uint32(aY))))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI
	dY = dX - 1
	if dY != 0 {
		aY = aY + 2
		aZ = aZ + 4
		dX = dY
		goto S
	}
	goto b
k:
	aW = dQ
	aX = dR
	dS = cR
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*int32)(unsafe.Add(a, uint32(aX))) = fH
	dT = 1
	dU = dS - dT
	if dU != 0 {
		aW = aW + dT
		aX = aX + 4
		dS = dU
		goto T
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
c:
	d3 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d3&-4294967296 != -523986010112 {
		goto U
	}
	ba = 0
V:
	f = l3<<2 + ba
	d4 = *(*int64)(unsafe.Add(a, uint32(T)+24))
	if d4&-4294967296 != -523986010112 {
		goto W
	}
	e = 0
X:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	U = *(*int32)(unsafe.Add(a, uint32(el)))
	bb = 25494368
	if uint32(U) < uint32(bb) {
		goto Y
	}
	bc = bb
Z:
	if uint32(U) < 25494080 {
		goto aa
	}
	bd = bc
ab:
	z = base.I32_div_s(U-bd, int32(24))
	if z&-2 == 4 {
		goto ac
	}
	switch z {
	case 0:
		goto ad
	case 1, 8:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4, 5:
		c = h
		goto a
	case 6:
		goto ah
	case 7:
		goto ai
	default:
	case 11:
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.I32_wrap_i64(a2) == base.I32_wrap_i64(a3) {
		goto h
	}
	T = S
	goto c
f:
	if l0 == l1 {
		goto h
	}
	T = l1 + 16
	goto c
q:
	a7 = 96
	goto r
s:
	a9 = 96
	goto t
U:
	ba = base.I32_wrap_i64(d3)
	goto V
W:
	e = base.I32_wrap_i64(d4)
	goto X
Y:
	bc = 25494080
	goto Z
aa:
	bd = 25493792
	goto ab
ac:
	be = l2 << 2
	if be == 0 {
		c = h
		goto a
	}
	base.MemoryCopy(m, f, e, be)
	m.StepsLeft = b
	return 1
l:
	av = ct
	cv = bG
	aw = cu
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*int32)(unsafe.Add(a, uint32(av))) = eV
	cw = 1
	cx = cv - cw
	if cx != 0 {
		av = av + 4
		cv = cx
		aw = aw + cw
		goto ak
	}
	c = h
	goto a
ai:
	aq = f
	cl = l2
	ar = e
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int64)(unsafe.Add(a, uint32(ar)))
	F = base.I32_wrap_i64(int64(uint64(P)>>52)) & 2047
	if uint32(F) < 1023 {
		au = 0
		goto m
	}
	if 1106 < uint32(F) {
		au = 0
		goto m
	}
	as = (F - 1023) & 65535
	cm = 52
	if 1076 <= uint32(F) {
		goto am
	}
	d7 = int64(uint64(P) >> (uint(base.I64_extend_i32_u(cm-as)) % 64))
an:
	cn = base.I32_wrap_i64(d7)
	co = 1
	cp = co << (uint(as) % 32)
	if uint32(F) < 1055 {
		goto ao
	}
	at = cn
ap:
	if P < 0 {
		goto aq
	}
	cq = at
ar:
	au = cq
m:
	*(*int32)(unsafe.Add(a, uint32(aq))) = au
	cr = 1
	cs = cl - cr
	if cs != 0 {
		aq = aq + 4
		cl = cs
		ar = ar + 8
		goto al
	}
	c = cr
	goto a
ah:
	al = f
	cc = l2
	am = e
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*float32)(unsafe.Add(a, uint32(am)))
	O = base.I64_reinterpret_f64(base.F64_promote_f32(fK))
	E = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if uint32(E) < 1023 {
		ap = 0
		goto n
	}
	if 1106 < uint32(E) {
		ap = 0
		goto n
	}
	an = (E - 1023) & 65535
	cd = 52
	if 1076 <= uint32(E) {
		goto at
	}
	d6 = int64(uint64(O) >> (uint(base.I64_extend_i32_u(cd-an)) % 64))
au:
	ce = base.I32_wrap_i64(d6)
	cf = 1
	cg = cf << (uint(an) % 32)
	if uint32(E) < 1055 {
		goto av
	}
	ao = ce
aw:
	if O < 0 {
		goto ax
	}
	ch = ao
ay:
	ap = ch
n:
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = ap
	cj = 1
	ck = cc - cj
	if ck != 0 {
		al = al + ci
		cc = ck
		am = am + ci
		goto as
	}
	c = cj
	goto a
aj:
	ag = f
	bX = l2
	ah = e
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bZ = bY << 16 & -2147483648
	A = bY & 32767
	if A != 0 {
		goto aA
	}
	ai = bZ
aB:
	D = int32(uint32(ai)>>20) & 2047
	if base.B2i32(uint32(D) < 1023)|base.B2i32(1106 < uint32(D)) == 0 {
		goto aC
	}
	b9 = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(ag))) = b9
	ca = 1
	cb = bX - ca
	if cb != 0 {
		ag = ag + 4
		bX = cb
		ah = ah + 2
		goto az
	}
	c = ca
	goto a
ad:
	ac = (l2 - z) & 7
	if ac == 0 {
		goto aE
	}
	ad = f
	bM = ac
	ae = e
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	bN = 1
	bO = ae + bN
	bP = ad + 4
	bQ = bM - bN
	if bQ != 0 {
		ad = bP
		bM = bQ
		ae = bO
		goto aF
	}
	bR = bP
	bS = bO
	bT = ac + z
aG:
	if 4294967288 < uint32(z-l2) {
		c = h
		goto a
	}
	p = bR
	bU = l2 - bT
	q = bS
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(p))) = eN
	bV = 4
	eO = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	*(*int32)(unsafe.Add(a, uint32(p+bV))) = eO
	af = 8
	eP = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(p+af))) = eP
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(q+3))))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = eQ
	eR = int32(*(*int8)(unsafe.Add(a, uint32(q+bV))))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = eR
	eS = int32(*(*int8)(unsafe.Add(a, uint32(q+5))))
	*(*int32)(unsafe.Add(a, uint32(p+20))) = eS
	eT = int32(*(*int8)(unsafe.Add(a, uint32(q+6))))
	*(*int32)(unsafe.Add(a, uint32(p+24))) = eT
	eU = int32(*(*int8)(unsafe.Add(a, uint32(q+7))))
	*(*int32)(unsafe.Add(a, uint32(p+28))) = eU
	bW = bU - af
	if bW != 0 {
		p = p + 32
		bU = bW
		q = q + af
		goto aH
	}
	c = h
	goto a
ae:
	bF = 7
	bG = l2 & bF
	if uint32(l2-1) < uint32(bF) {
		ct = f
		cu = e
		goto l
	}
	n = f
	bH = l2 & -8
	o = e
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	bI = 4
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*int32)(unsafe.Add(a, uint32(n+bI))) = eF
	ab = 8
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	*(*int32)(unsafe.Add(a, uint32(n+ab))) = eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = eH
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(o+bI))))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = eJ
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	*(*int32)(unsafe.Add(a, uint32(n+24))) = eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*int32)(unsafe.Add(a, uint32(n+28))) = eL
	bJ = n + 32
	bK = o + ab
	bL = bH - ab
	if bL != 0 {
		n = bJ
		bH = bL
		o = bK
		goto aI
	}
	if bG != 0 {
		ct = bJ
		cu = bK
		goto l
	}
	m.StepsLeft = b
	return 1
af:
	bs = 7
	bt = l2 & bs
	if uint32(bs) <= uint32(l2-1) {
		goto aJ
	}
	bB = f
	bC = e
aK:
	Z = bB
	bD = bt
	aa = bC
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(Z))) = eD
	bE = bD - 1
	if bE != 0 {
		Z = Z + 4
		bD = bE
		aa = aa + 2
		goto aL
	}
	c = h
	goto a
ag:
	bf = 7
	bg = l2 & bf
	if uint32(bf) <= uint32(l2-1) {
		goto aM
	}
	bo = f
	bp = e
aN:
	W = bo
	bq = bg
	X = bp
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(W))) = eu
	br = bq - 1
	if br != 0 {
		W = W + 4
		bq = br
		X = X + 2
		goto aO
	}
	c = h
	goto a
aM:
	i = f
	bh = l2 & -8
	j = e
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	bi = 4
	en = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(i+bi))) = en
	V = 8
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(j+bi))))
	*(*int32)(unsafe.Add(a, uint32(i+V))) = eo
	bj = 12
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(i+bj))) = ep
	bk = 16
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(j+V))))
	*(*int32)(unsafe.Add(a, uint32(i+bk))) = eq
	er = int32(*(*uint16)(unsafe.Add(a, uint32(j+10))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = er
	es = int32(*(*uint16)(unsafe.Add(a, uint32(j+bj))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = es
	et = int32(*(*uint16)(unsafe.Add(a, uint32(j+14))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = et
	bl = i + 32
	bm = j + bk
	bn = bh - V
	if bn != 0 {
		i = bl
		bh = bn
		j = bm
		goto aP
	}
	if bg == 0 {
		c = h
		goto a
	}
	bo = bl
	bp = bm
	goto aN
aJ:
	k = f
	bu = l2 & -8
	l = e
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	bv = 4
	ew = int32(*(*int16)(unsafe.Add(a, uint32(l+2))))
	*(*int32)(unsafe.Add(a, uint32(k+bv))) = ew
	Y = 8
	ex = int32(*(*int16)(unsafe.Add(a, uint32(l+bv))))
	*(*int32)(unsafe.Add(a, uint32(k+Y))) = ex
	bw = 12
	ey = int32(*(*int16)(unsafe.Add(a, uint32(l+6))))
	*(*int32)(unsafe.Add(a, uint32(k+bw))) = ey
	bx = 16
	ez = int32(*(*int16)(unsafe.Add(a, uint32(l+Y))))
	*(*int32)(unsafe.Add(a, uint32(k+bx))) = ez
	eA = int32(*(*int16)(unsafe.Add(a, uint32(l+10))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = eA
	eB = int32(*(*int16)(unsafe.Add(a, uint32(l+bw))))
	*(*int32)(unsafe.Add(a, uint32(k+24))) = eB
	eC = int32(*(*int16)(unsafe.Add(a, uint32(l+14))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = eC
	by = k + 32
	bz = l + bx
	bA = bu - Y
	if bA != 0 {
		k = by
		bu = bA
		l = bz
		goto aQ
	}
	if bt == 0 {
		c = h
		goto a
	}
	bB = by
	bC = bz
	goto aK
aE:
	bR = f
	bS = e
	bT = z
	goto aG
aA:
	b0 = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(A)))%32)) | int64(bZ))
	if uint32(A) <= 1023 {
		goto aR
	}
	b2 = A
	b3 = b0
aS:
	ai = b3 + b2<<10
	goto aB
aR:
	b1 = base.I32_clz(A) - 21
	b2 = A << (uint(b1) % 32)
	b3 = b0 - b1<<20
	goto aS
aC:
	a4 = base.I64_extend_i32_u(ai) << 32
	aj = (D - 1023) & 65535
	b4 = 52
	if 1076 <= uint32(D) {
		goto aT
	}
	d5 = int64(uint64(a4) >> (uint(base.I64_extend_i32_u(b4-aj)) % 64))
aU:
	b5 = base.I32_wrap_i64(d5)
	b6 = 1
	b7 = b6 << (uint(aj) % 32)
	if uint32(D) < 1055 {
		goto aV
	}
	ak = b5
aW:
	if a4 < 0 {
		goto aX
	}
	b8 = ak
aY:
	b9 = b8
	goto aD
aT:
	d5 = a4 << (uint(base.I64_extend_i32_u(aj-b4)) % 64)
	goto aU
aV:
	ak = int32(int64(b5&(b7-b6)) + int64(b7))
	goto aW
aX:
	b8 = 0 - ak
	goto aY
at:
	d6 = O << (uint(base.I64_extend_i32_u(an-cd)) % 64)
	goto au
av:
	ao = int32(int64(ce&(cg-cf)) + int64(cg))
	goto aw
ax:
	ch = 0 - ao
	goto ay
am:
	d7 = P << (uint(base.I64_extend_i32_u(as-cm)) % 64)
	goto an
ao:
	at = int32(int64(cn&(cp-co)) + int64(cp))
	goto ap
aq:
	cq = 0 - at
	goto ar
u:
	cy = base.I32_wrap_i64(d8)
	goto v
w:
	cA = 25494080
	goto x
y:
	cB = 25493792
	goto z
A:
	cC = l2 << 2
	if cC == 0 {
		c = h
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if d9&-4294967296 != -523986010112 {
		goto aZ
	}
	cD = 0
a0:
	base.MemoryCopy(m, g, cD, cC)
	m.StepsLeft = b
	return 1
aZ:
	cD = base.I32_wrap_i64(d9)
	goto a0
C:
	L = 0
	e1 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(e1+172)))
	cH = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	if cG != e2 {
		ay = L
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+968))
	if e4 != 0 {
		ay = L
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, cH+832)
	a = m.M
	b = m.StepsLeft
	switch L {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if N == 0 {
		c = cE
		goto a
	}
	d = N
	goto D
d:
	N = ay
	goto e
a1:
	m.StepsLeft = b - 1
	e7 = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	ay = e7
	goto d
a3:
	m.StepsLeft = b - 1
	e6 = Fn1064(m, L, B)
	a = m.M
	b = m.StepsLeft
	N = e6
	goto e
a2:
	m.StepsLeft = b - 1
	e5 = Fn1063(m, B, 1)
	a = m.M
	b = m.StepsLeft
	N = e5
	goto e
E:
	ea = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if ea&-4294967296 != -523986010112 {
		goto a4
	}
	cI = 0
a5:
	base.MemoryCopy(m, d, cI, B)
	goto F
a4:
	cI = base.I32_wrap_i64(ea)
	goto a5
P:
	aR = d
	dJ = l2
	aS = g
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int64)(unsafe.Add(a, uint32(aR)))
	J = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if uint32(J) < 1023 {
		aV = 0
		goto o
	}
	if 1106 < uint32(J) {
		aV = 0
		goto o
	}
	aT = (J - 1023) & 65535
	dK = 52
	if 1076 <= uint32(J) {
		goto a7
	}
	ed = int64(uint64(R) >> (uint(base.I64_extend_i32_u(dK-aT)) % 64))
a8:
	dL = base.I32_wrap_i64(ed)
	dM = 1
	dN = dM << (uint(aT) % 32)
	if uint32(J) < 1055 {
		goto a9
	}
	aU = dL
ba:
	if R < 0 {
		goto bb
	}
	dO = aU
bc:
	aV = dO
o:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
	dP = dJ - 1
	if dP != 0 {
		aR = aR + 8
		dJ = dP
		aS = aS + 4
		goto a6
	}
	goto b
O:
	aM = d
	dB = l2
	aN = g
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*float32)(unsafe.Add(a, uint32(aM)))
	Q = base.I64_reinterpret_f64(base.F64_promote_f32(fL))
	I = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if uint32(I) < 1023 {
		aQ = 0
		goto p
	}
	if 1106 < uint32(I) {
		aQ = 0
		goto p
	}
	aO = (I - 1023) & 65535
	dC = 52
	if 1076 <= uint32(I) {
		goto be
	}
	ec = int64(uint64(Q) >> (uint(base.I64_extend_i32_u(dC-aO)) % 64))
bf:
	dD = base.I32_wrap_i64(ec)
	dE = 1
	dF = dE << (uint(aO) % 32)
	if uint32(I) < 1055 {
		goto bg
	}
	aP = dD
bh:
	if Q < 0 {
		goto bi
	}
	dG = aP
bj:
	aQ = dG
p:
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aQ
	dI = dB - 1
	if dI != 0 {
		aM = aM + dH
		dB = dI
		aN = aN + dH
		goto bd
	}
	goto b
Q:
	dm = l2
	aH = g
	aI = d
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	do = dn << 16 & -2147483648
	C = dn & 32767
	if C != 0 {
		goto bl
	}
	aJ = do
bm:
	dt = 0
	H = int32(uint32(aJ)>>20) & 2047
	if base.B2i32(uint32(H) < 1023)|base.B2i32(1106 < uint32(H)) == dt {
		goto bn
	}
	dz = dt
bo:
	*(*int32)(unsafe.Add(a, uint32(aH))) = dz
	dA = dm - 1
	if dA != 0 {
		dm = dA
		aH = aH + 4
		aI = aI + 2
		goto bk
	}
	goto b
bp:
	x = d
	df = l2 & -8
	y = g
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*int32)(unsafe.Add(a, uint32(y))) = fz
	dg = 4
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	*(*int32)(unsafe.Add(a, uint32(y+dg))) = fA
	aG = 8
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(x+dg))))
	*(*int32)(unsafe.Add(a, uint32(y+aG))) = fB
	dh = 12
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(x+6))))
	*(*int32)(unsafe.Add(a, uint32(y+dh))) = fC
	di = 16
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(x+aG))))
	*(*int32)(unsafe.Add(a, uint32(y+di))) = fD
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(x+10))))
	*(*int32)(unsafe.Add(a, uint32(y+20))) = fE
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(x+dh))))
	*(*int32)(unsafe.Add(a, uint32(y+24))) = fF
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(x+14))))
	*(*int32)(unsafe.Add(a, uint32(y+28))) = fG
	dj = y + 32
	dk = x + di
	dl = df - aG
	if dl != 0 {
		x = dk
		df = dl
		y = dj
		goto bq
	}
	if cN != 0 {
		dZ = dk
		d0 = dj
		goto i
	}
	goto b
br:
	v = d
	c8 = l2 & -8
	w = g
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*int16)(unsafe.Add(a, uint32(v))))
	*(*int32)(unsafe.Add(a, uint32(w))) = fr
	c9 = 4
	fs = int32(*(*int16)(unsafe.Add(a, uint32(v+2))))
	*(*int32)(unsafe.Add(a, uint32(w+c9))) = fs
	aF = 8
	ft = int32(*(*int16)(unsafe.Add(a, uint32(v+c9))))
	*(*int32)(unsafe.Add(a, uint32(w+aF))) = ft
	da = 12
	fu = int32(*(*int16)(unsafe.Add(a, uint32(v+6))))
	*(*int32)(unsafe.Add(a, uint32(w+da))) = fu
	db = 16
	fv = int32(*(*int16)(unsafe.Add(a, uint32(v+aF))))
	*(*int32)(unsafe.Add(a, uint32(w+db))) = fv
	fw = int32(*(*int16)(unsafe.Add(a, uint32(v+10))))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = fw
	fx = int32(*(*int16)(unsafe.Add(a, uint32(v+da))))
	*(*int32)(unsafe.Add(a, uint32(w+24))) = fx
	fy = int32(*(*int16)(unsafe.Add(a, uint32(v+14))))
	*(*int32)(unsafe.Add(a, uint32(w+28))) = fy
	dc = w + 32
	dd = v + db
	de = c8 - aF
	if de != 0 {
		v = dd
		c8 = de
		w = dc
		goto bs
	}
	if cP != 0 {
		dV = dd
		dW = dc
		goto j
	}
	goto b
bt:
	t = d
	c3 = l2 & -8
	u = g
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	c4 = 4
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*int32)(unsafe.Add(a, uint32(u+c4))) = fk
	aE = 8
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	*(*int32)(unsafe.Add(a, uint32(u+aE))) = fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(t+c4))))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*int32)(unsafe.Add(a, uint32(u+20))) = fo
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	*(*int32)(unsafe.Add(a, uint32(u+24))) = fp
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*int32)(unsafe.Add(a, uint32(u+28))) = fq
	c5 = u + 32
	c6 = t + aE
	c7 = c3 - aE
	if c7 != 0 {
		t = c6
		c3 = c7
		u = c5
		goto bu
	}
	if cR != 0 {
		dQ = c6
		dR = c5
		goto k
	}
	goto b
K:
	aA = (l2 - G) & 7
	if aA == 0 {
		goto bv
	}
	aB = d
	aC = g
	cS = aA
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	*(*int32)(unsafe.Add(a, uint32(aC))) = fa
	cT = 1
	cU = aB + cT
	cV = aC + 4
	cW = cS - cT
	if cW != 0 {
		aB = cU
		aC = cV
		cS = cW
		goto bw
	}
	cX = cU
	cY = cV
	cZ = G + aA
bx:
	if 4294967288 < uint32(G-l2) {
		goto b
	}
	r = cX
	c0 = l2 - cZ
	s = cY
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(s))) = fb
	c1 = 4
	fc = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	*(*int32)(unsafe.Add(a, uint32(s+c1))) = fc
	aD = 8
	fd = int32(*(*int8)(unsafe.Add(a, uint32(r+2))))
	*(*int32)(unsafe.Add(a, uint32(s+aD))) = fd
	fe = int32(*(*int8)(unsafe.Add(a, uint32(r+3))))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = fe
	ff = int32(*(*int8)(unsafe.Add(a, uint32(r+c1))))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = ff
	fg = int32(*(*int8)(unsafe.Add(a, uint32(r+5))))
	*(*int32)(unsafe.Add(a, uint32(s+20))) = fg
	fh = int32(*(*int8)(unsafe.Add(a, uint32(r+6))))
	*(*int32)(unsafe.Add(a, uint32(s+24))) = fh
	fi = int32(*(*int8)(unsafe.Add(a, uint32(r+7))))
	*(*int32)(unsafe.Add(a, uint32(s+28))) = fi
	c2 = c0 - aD
	if c2 != 0 {
		r = r + aD
		c0 = c2
		s = s + 32
		goto by
	}
	goto b
L:
	cQ = 7
	cR = l2 & cQ
	if uint32(cQ) <= uint32(l2-1) {
		goto bt
	}
	dQ = d
	dR = g
	goto k
M:
	cO = 7
	cP = l2 & cO
	if uint32(cO) <= uint32(l2-1) {
		goto br
	}
	dV = d
	dW = g
	goto j
N:
	cM = 7
	cN = l2 & cM
	if uint32(cM) <= uint32(l2-1) {
		goto bp
	}
	dZ = d
	d0 = g
	goto i
G:
	cK = 25494080
	goto H
I:
	cL = 25493792
	goto J
bv:
	cX = d
	cY = g
	cZ = G
	goto bx
bl:
	dp = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(C)))%32)) | int64(do))
	if uint32(C) <= 1023 {
		goto bz
	}
	dr = dp
	ds = C
bA:
	aJ = dr + ds<<10
	goto bm
bz:
	dq = base.I32_clz(C) - 21
	dr = dp - dq<<20
	ds = C << (uint(dq) % 32)
	goto bA
bn:
	a5 = base.I64_extend_i32_u(aJ) << 32
	aK = (H - 1023) & 65535
	du = 52
	if 1076 <= uint32(H) {
		goto bB
	}
	eb = int64(uint64(a5) >> (uint(base.I64_extend_i32_u(du-aK)) % 64))
bC:
	dv = base.I32_wrap_i64(eb)
	dw = 1
	dx = dw << (uint(aK) % 32)
	if uint32(H) < 1055 {
		goto bD
	}
	aL = dv
bE:
	if a5 < 0 {
		goto bF
	}
	dy = aL
bG:
	dz = dy
	goto bo
bB:
	eb = a5 << (uint(base.I64_extend_i32_u(aK-du)) % 64)
	goto bC
bD:
	aL = int32(int64(dv&(dx-dw)) + int64(dx))
	goto bE
bF:
	dy = 0 - aL
	goto bG
be:
	ec = Q << (uint(base.I64_extend_i32_u(aO-dC)) % 64)
	goto bf
bg:
	aP = int32(int64(dD&(dF-dE)) + int64(dF))
	goto bh
bi:
	dG = 0 - aP
	goto bj
a7:
	ed = R << (uint(base.I64_extend_i32_u(aT-dK)) % 64)
	goto a8
a9:
	aU = int32(int64(dL&(dN-dM)) + int64(dN))
	goto ba
bb:
	dO = 0 - aU
	goto bc
}
func Fn6373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ds, c, dt, ap, g, du, dv, dw, bu, bv, bw, bx, aJ, aK, aL int32
	var dx, by, dy, bz, dz, bA, dA, bB, bC, bD, dB, dC, dD, dE, dF, dG int32
	var dH, l, bE, P, dI, dJ, bF, dK, dL, dM, dN, y, bG, Q, dO, dP int32
	var bH, dQ, dR, dS, dT, bI, dU, dV, bJ, dW, bK, dX, dY, dZ, bL, d0 int32
	var d1, ad, bM, bN, bO, aM, d2, aN, d3, ae, aO, d4, bP, q, bQ, h int32
	var E, bR, d5, d6, i, d7, bS, t, R, e, bT, af, aP, z, aQ, ag int32
	var aR, aq, d8, d9, ea, eb, ec, ed, ee, ef, ar, eg, eh, aS, as, bU int32
	var bV, bW, at, aT, ei, ej, ek, el, em, en, eo, ep, au, eq, er, ah int32
	var bX, S, F, u, ai, bY, T, v, G, bZ, b0, aU, aV, b1, aW, av int32
	var es, b2, b3, H, b4, et, aX, aw, eu, b5, b6, aj, ev, b7, b8, ew int32
	var b9, aY, ex, ca, ak, aZ, al, a0, A, a1, am, cb, ey, cc, cd, ez int32
	var ce, cf, eA, cg, ch, eB, ci, ax, eC, eD, cj, a2, ay, ck, cl, cm int32
	var cn, az, a3, aA, co, eE, cp, cq, eF, cr, cs, eG, ct, cu, eH, cv int32
	var aB, eI, eJ, an, cw, U, I, w, V, cx, W, J, aC, x, a4, cy int32
	var cz, cA, a5, a6, cB, a7, a8, a9, eK, cC, cD, X, cE, cF, eL, ba int32
	var bb, bc, eM, cG, cH, eN, eO, aD, eP, cI, cJ, eQ, cK, bd, eR, be int32
	var bf, aE, cL, eS, bg, cM, eT, bh, cN, cO, cP, cQ, bi, bj, cR, cS int32
	var eU, bk, cT, eV, bl, Y, B, C, D, j, r, n, k, p, s, eW int32
	var f, ao, d, K, Z, L, aF, cU, bm, eX, o, cV, aG, N, eY, eZ int32
	var e0, cW, e1, cX, cY, cZ, c0, e2, c1, e3, e4, e5, bn, c2, c3, c4 int32
	var e6, c5, e7, e8, e9, c6, c7, fa, c8, c9, da, fb, fc, fd, fe, ff int32
	var fg, fh, fi, db, fj, fk, fl, fm, fn, dc, fo, fp, fq, fr, dd, de int32
	var df, fs, aa, ft, dg, bo, fu, fv, dh, bp, fw, di, bq, fx, fy, dj int32
	var br, bs, bt, ab, aH, fz, fA, ac, aI, fB, fC int32
	var fD, fE, dk, dl, dm, dn, do, dp, dq, dr, fF int64
	_, _ = ev, eP
	O = 0
	ds = m.G0
	c = ds - 128
	m.G0 = c
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(dt-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ap
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g
	du = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(ap)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bu = *(*int32)(unsafe.Add(a, uint32(dw)))
	if base.B2i32(uint32(bu) < 25494080)|base.B2i32(25494368 <= uint32(bu)) == O {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx != 0 {
		goto I
	}
	aJ = 8637704
J:
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(aJ)+4)))
	if fD<<32 != -489626271744 {
		goto K
	}
	if bx != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fB = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	fC = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC
	m.G0 = ac + 128
	m.StepsLeft = b
	return aI
H:
	bv = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, bv, 1)
	a = m.M
	b = m.StepsLeft
	ac = c
	aI = bv
	goto h
I:
	aJ = bw
	goto J
K:
	aK = 0
	m.StepsLeft = b - 1
	aL = Fn6416(m, l0, 1, aJ, 25355324)
	a = m.M
	b = m.StepsLeft
	if aL == aK {
		ac = c
		aI = aK
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, c+16, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	ac = c
	aI = aK
	goto h
i:
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	ac = ab
	aI = aH
	goto h
k:
	ab = c
	aH = 0
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs
	goto k
M:
	fs = m.G0
	aa = fs - 32
	m.G0 = aa
	switch p - 1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8590971
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aF
	cU = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(cU)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	bm = d + 56
	eX = m.G0
	o = eX - 16
	m.G0 = o
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if cV == cU {
		goto S
	}
	aG = cV
T:
	switch aG - 2 {
	case 0:
		N = aF
		goto c
	default:
	case 3:
		goto U
	case 7:
		goto V
	case 11:
		goto W
	case 15:
		goto X
	case 19:
		goto Y
	case 23:
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if p != 0 {
		goto M
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)+64))
	f = j
	ao = r
	d = n
	K = k
	Z = s
	L = eW
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	j = l0
	r = l1
	n = c
	k = B
	p = C
	s = g
	goto a
f:
	B = e
	C = 0
	D = Y
	goto b
m:
	Y = bl - h
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u - h
	j = l0
	r = l1
	n = c
	k = ai
	p = 0
	s = g
	goto a
u:
	if bi == 0 {
		bl = u
		goto m
	}
	cR = 0
	cS = 3
	switch E {
	case 0:
		goto aa
	default:
		B = cR
		C = cS
		D = O
		goto b
	case 2:
		goto n
	}
v:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cQ
	j = l0
	r = l1
	n = c
	k = cQ
	p = 3
	s = g
	goto a
w:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cP
	j = l0
	r = l1
	n = c
	k = cP
	p = 3
	s = g
	goto a
x:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cO
	j = l0
	r = l1
	n = c
	k = cO
	p = 4
	s = g
	goto a
y:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cN
	j = l0
	r = l1
	n = c
	k = cN
	p = 5
	s = g
	goto a
o:
	Y = bh - h
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w - h
	j = l0
	r = l1
	n = c
	k = V
	p = 0
	s = g
	goto a
z:
	if bf == 0 {
		bh = w
		goto o
	}
	aE = 0
	cL = 3
	switch E {
	case 0:
		goto ab
	default:
		B = aE
		C = cL
		D = aE
		goto b
	case 2:
		goto p
	}
A:
	eP = base.B2i32(x == 2)
	if x == 2 {
		goto ac
	}
	cI = 3
ad:
	if cI&J != 0 {
		goto ae
	}
	cJ = 0
af:
	if cJ != 0 {
		goto y
	}
	if x == 2 {
		goto ag
	}
	eQ = int32(uint32(J) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eQ)
	cK = 2
	bd = w + 1
ah:
	eR = int32(uint32(J) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(eR)
	Y = bd - h + 1
	goto f
q:
	if uint32(aD) < uint32(e) {
		B = aD
		C = cE
		D = 0
		goto b
	}
	goto A
B:
	aD = X
	goto q
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I - h
	j = l0
	r = l1
	n = c
	k = U
	p = 0
	s = g
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F - h
	j = l0
	r = l1
	n = c
	k = S
	p = 0
	s = g
	goto a
L:
	fE = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(c)+100)) = uint32(fE)
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dx
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = by
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dy) < 2 {
		l = ap
		goto C
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	dl = dk & -4294967296
	if dl == -523986010112 {
		l = ap
		goto C
	}
	if dl != -498216206336 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 56
	bB = base.I32_wrap_i64(dk)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	bC = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bC
	if bB == 0 {
		goto al
	}
	bD = c - -64
	m.StepsLeft = b - 1
	dB = Fn6364(m, l0, bD, c+88)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	dE = Fn6365(m, l0, bD, c+84)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dE == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	l = dH
C:
	bE = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if bE == 0 {
		goto an
	}
	ae = bE
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if d4&16 == 0 {
		goto ap
	}
	q = aO
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dp = *(*int64)(unsafe.Add(a, uint32(bQ+40)))
	if dp&-4294967296 != -523986010112 {
		goto ar
	}
	h = 0
as:
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5-16))))
	if d6&8 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn6366(m, c+56, q, bR, E, h, ae)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j = l0
	r = l1
	n = c
	k = eN
	p = eO
	s = g
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	m.StepsLeft = b - 1
	dz = Fn6542(m, l0, bz+8, c+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8575938
	*(*int32)(unsafe.Add(a, uint32(c))) = 8440396
	m.StepsLeft = b - 1
	Fn11038(m, l0, 56, c, 2)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if bA != 0 {
		goto au
	}
av:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 56
	bs = dA
	bt = g
	goto l
au:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto av
al:
	bs = bC
	bt = g
	goto l
am:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = dD
	bt = dC
	goto l
an:
	P = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI-16))))
	if dJ&8 != 0 {
		y = P
		goto d
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if dm&-4294967296 == -515396075520 {
		y = P
		goto d
	}
	bF = base.I32_wrap_i64(dm)
	if bF == 0 {
		y = P
		goto d
	}
	dn = *(*int64)(unsafe.Add(a, uint32(bF+40)))
	if base.B2i32(dn&8 == 0) == 0 {
		goto aw
	}
	if dn&16 == 0 {
		y = P
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if dK != 0 {
		y = P
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if dL != 0 {
		y = P
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if dM != 0 {
		y = 1
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	y = base.B2i32(dN != 0)
d:
	bG = y
ax:
	if bG == 0 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU-16))))
	if dV&8 != 0 {
		goto r
	}
	do = *(*int64)(unsafe.Add(a, uint32(bI+16)))
	if do&-4294967296 == -515396075520 {
		goto r
	}
	bJ = base.I32_wrap_i64(do)
	if bJ == 0 {
		goto r
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+40))))
	if dW&8 != 0 {
		bK = 602
		goto az
	}
r:
	bK = 605
az:
	m.StepsLeft = b - 1
	Fn11038(m, l0, bK, 0, 1)
	a = m.M
	b = m.StepsLeft
	ab = c
	aH = 0
	goto i
aA:
	dX = *(*int32)(unsafe.Add(a, uint32(bH+16)))
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dX)+8))))
	dZ = *(*int32)(unsafe.Add(a, uint32(l+32)))
	bL = dY - dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ad = *(*int32)(unsafe.Add(a, uint32(d1)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto aB
	}
	bM = 25494368
	if uint32(ad) < uint32(bM) {
		goto aC
	}
	bN = bM
aD:
	if uint32(ad) < 25494080 {
		goto aE
	}
	bO = bN
aF:
	aM = base.I32_div_s(ad-bO, int32(24))
	if base.B2i32(14 < uint32(aM))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aM)%32))&1 == 0) != 0 {
		goto aG
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[19])))
	aN = d2
aH:
	d3 = base.I32_div_u_s(bL, aN)
	if uint32(bL) < uint32(aN) {
		f = l0
		ao = l1
		d = c
		K = Q
		Z = g
		L = 0
		goto g
	}
	ae = d3
	goto ao
aw:
	bG = 1
	goto ax
ay:
	Q = 0
	dO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO-16))))
	if dP&8 == Q {
		f = l0
		ao = l1
		d = c
		K = Q
		Z = g
		L = Q
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+16)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != 25489056 {
		f = l0
		ao = l1
		d = c
		K = Q
		Z = g
		L = 0
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if dT != 0 {
		goto aA
	}
	f = l0
	ao = l1
	d = c
	K = Q
	Z = g
	L = 0
	goto g
aG:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aN = 1
	goto aH
aC:
	bN = 25494080
	goto aD
aE:
	bO = 25493792
	goto aF
ap:
	m.StepsLeft = b - 1
	bP = Fn5955(m, aO, l0)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto k
	}
	q = bP
	goto aq
ar:
	h = base.I32_wrap_i64(dp)
	goto as
at:
	if bR != 0 {
		goto aI
	}
	i = 25492352
aJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if bS&64 != 0 {
		goto aK
	}
	t = d7
aL:
	R = ae + h
	e = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bS&1024 != 0 {
		goto aM
	}
	if 4 <= uint32(e) {
		goto aN
	}
	w = h
	V = O
aO:
	if uint32(V) < uint32(e) {
		goto aP
	}
	if e != V {
		goto w
	}
	bh = w
	goto o
aI:
	i = 25492608
	goto aJ
aK:
	t = q + 8
	goto aL
aM:
	if 4 <= uint32(e) {
		goto aQ
	}
	u = h
	ai = O
aR:
	if uint32(ai) < uint32(e) {
		goto aS
	}
	if ai == e {
		bl = u
		goto m
	}
	goto w
aQ:
	bT = 0
	if uint32(ae) < 3 {
		S = bT
		F = h
		goto s
	}
	aP = bT
	aQ = h
	aR = h + 3
	af = aP
	z = aQ
	ag = aR
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = af + t
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(i+d8))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eb = int32(*(*int8)(unsafe.Add(a, uint32(i+ea))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	ed = int32(*(*int8)(unsafe.Add(a, uint32(i+ec))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(i+ee))))
	ar = d9<<12 | eb<<18 | ed<<6 | ef
	if 0 <= ar {
		goto aU
	}
	aS = af
	as = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aS+t))))
	bV = bU - 9
	if int32(1)<<(uint(bV)%32)&8388635 != 0 {
		goto aW
	}
	bW = 0
aX:
	if bW == 0 {
		goto aY
	}
	at = as
aZ:
	aT = aS + 1
	if base.B2i32(uint32(at) < 4)&base.B2i32(uint32(aT) < uint32(e)) != 0 {
		aS = aT
		as = at
		goto aV
	}
	if at == 4 {
		goto a0
	}
a1:
	S = af
	F = z
s:
	if S == e {
		bl = F
		goto m
	}
	if uint32(R) < uint32(F+1) {
		goto aj
	}
	u = F
	ai = S
	goto aR
a2:
	S = ah
	F = ag
	goto s
D:
	bX = ag + 3
	if uint32(R) < uint32(bX) {
		S = ah
		F = ag
		goto s
	}
	if uint32(ah) <= uint32(e-4) {
		aP = ah
		aQ = ag
		aR = bX
		af = aP
		z = aQ
		ag = aR
		goto aT
	}
	goto a2
aU:
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(ar)
	eg = int32(uint32(ar) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(eg)
	eh = int32(uint32(ar) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(eh)
	ah = af + 4
	goto D
aW:
	bW = base.B2i32(uint32(bV) <= 23)
	goto aX
aY:
	*(*uint8)(unsafe.Add(a, uint32(c+40+as))) = uint8(bU)
	at = as + 1
	goto aZ
a3:
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(au)
	eq = int32(uint32(au) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(eq)
	er = int32(uint32(au) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(er)
	ah = aT
	goto D
a0:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(i+ei))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	el = int32(*(*int8)(unsafe.Add(a, uint32(i+ek))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	en = int32(*(*int8)(unsafe.Add(a, uint32(i+em))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(i+eo))))
	au = ej | (el<<12 | en<<18 | ep<<6)
	if 0 <= au {
		goto a3
	}
	goto a1
a4:
	aW = T + 1
	if uint32(e) <= uint32(aW) {
		H = aW
		goto E
	}
	av = aW
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(av+t))))
	b2 = es - 9
	if base.B2i32(23 < uint32(b2))|base.B2i32(int32(1)<<(uint(b2)%32)&8388635 == 0) != 0 {
		H = av
		goto E
	}
	b3 = av + 1
	if e != b3 {
		av = b3
		goto a5
	}
	H = e
E:
	b4 = 2
	if v != b4 {
		aj = H
		goto j
	}
	if H == e {
		goto a6
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(H+t))))
	if et != 61 {
		aj = H
		goto j
	}
	aX = H + 1
	if uint32(e) <= uint32(aX) {
		aj = aX
		goto j
	}
	aw = aX
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aw+t))))
	b5 = eu - 9
	if base.B2i32(23 < uint32(b5))|base.B2i32(int32(1)<<(uint(b5)%32)&8388635 == 0) != 0 {
		aj = aw
		goto j
	}
	b6 = aw + 1
	if e != b6 {
		aw = b6
		goto a7
	}
a8:
	ev = base.B2i32(v == 2)
	if v == 2 {
		goto a9
	}
	b7 = 3
ba:
	if b7&G != 0 {
		goto bb
	}
	b8 = 0
bc:
	if b8 != 0 {
		goto y
	}
	if v == 2 {
		goto bd
	}
	ew = int32(uint32(G) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ew)
	b9 = 2
	aY = u + 1
be:
	ex = int32(uint32(G) >> (uint(b9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(ex)
	Y = aY - h + 1
	goto f
aS:
	bY = 0
	T = ai
	v = bY
	G = bY
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+t))))
	switch bZ - 9 {
	case 0, 1, 3, 4, 23:
		aU = v
		aV = G
		goto bg
	default:
	case 52:
		goto bh
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ+i))))
	if b0 < 0 {
		goto bi
	}
	if base.B2i32(uint32(R) < uint32(u+v))&base.B2i32(2 <= uint32(v)) != 0 {
		goto n
	}
	aU = v + 1
	aV = b0&255 | G<<6
bg:
	b1 = T + 1
	if e != b1 {
		T = b1
		v = aU
		G = aV
		goto bf
	}
	bi = aU
	bj = aV
	goto u
bh:
	if T == e {
		bi = v
		bj = G
		goto u
	}
	if 2 <= uint32(v) {
		goto a4
	}
	goto v
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	j = l0
	r = l1
	n = c
	k = T
	p = 1
	s = g
	goto a
j:
	if uint32(aj) < uint32(e) {
		B = aj
		C = b4
		D = O
		goto b
	}
	goto a8
a6:
	if E == 2 {
		goto n
	}
	goto x
a9:
	b7 = 15
	goto ba
bb:
	b8 = base.B2i32(E == 1)
	goto bc
bd:
	b9 = 4
	aY = u
	goto be
aN:
	ca = 0
	if uint32(ae) < 3 {
		U = ca
		I = h
		goto t
	}
	aZ = ca
	a0 = h + 3
	a1 = h
	ak = aZ
	al = a0
	A = a1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = t + ak<<1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if uint32(cb) <= 255 {
		goto bk
	}
	cc = -262144
bl:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	if uint32(cd) <= 255 {
		goto bm
	}
	ce = -4096
bn:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	if uint32(cf) <= 255 {
		goto bo
	}
	cg = -64
bp:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(am)+6)))
	if uint32(ch) <= 255 {
		goto bq
	}
	ci = -1
br:
	ax = ci | (cc | ce | cg)
	if 0 <= ax {
		goto bs
	}
	cj = ak
	a2 = am
	ay = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cl = ck - 9
	if int32(1)<<(uint(cl)%32)&8388635 != 0 {
		goto bu
	}
	cm = 0
bv:
	if cm == 0 {
		goto bw
	}
	az = ay
bx:
	a3 = cj + 1
	if uint32(a3) < uint32(e) {
		goto by
	}
bz:
	if az == 4 {
		goto bA
	}
bB:
	U = ak
	I = A
t:
	if U == e {
		bh = I
		goto o
	}
	if uint32(R) < uint32(I+1) {
		goto ai
	}
	w = I
	V = U
	goto aO
bC:
	U = an
	I = al
	goto t
bk:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(cb+i))))
	cc = ey << 18
	goto bl
bm:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(cd+i))))
	ce = ez << 12
	goto bn
bo:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(cf+i))))
	cg = eA << 6
	goto bp
F:
	cw = al + 3
	if uint32(R) < uint32(cw) {
		U = an
		I = al
		goto t
	}
	if uint32(an) <= uint32(e-4) {
		aZ = an
		a0 = cw
		a1 = al
		ak = aZ
		al = a0
		A = a1
		goto bj
	}
	goto bC
bq:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(ch+i))))
	ci = eB
	goto br
bs:
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(ax)
	eC = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(eC)
	eD = int32(uint32(ax) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(eD)
	an = ak + 4
	goto F
bu:
	cm = base.B2i32(uint32(cl) <= 23)
	goto bv
bw:
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(c+40+ay<<(uint(cn)%32)))) = uint16(ck)
	az = ay + cn
	goto bx
by:
	if uint32(az) < 4 {
		cj = a3
		a2 = a2 + 2
		ay = az
		goto bt
	}
	goto bz
bD:
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(aB)
	eI = int32(uint32(aB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(eI)
	eJ = int32(uint32(aB) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(eJ)
	an = a3
	goto F
bA:
	aA = c + 40
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if uint32(co) <= 255 {
		goto bE
	}
	cp = -262144
bF:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	if uint32(cq) <= 255 {
		goto bG
	}
	cr = -4096
bH:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+4)))
	if uint32(cs) <= 255 {
		goto bI
	}
	ct = -64
bJ:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if uint32(cu) <= 255 {
		goto bK
	}
	cv = -1
bL:
	aB = cv | (cr | cp | ct)
	if 0 <= aB {
		goto bD
	}
	goto bB
bE:
	eE = int32(*(*int8)(unsafe.Add(a, uint32(i+co))))
	cp = eE << 18
	goto bF
bG:
	eF = int32(*(*int8)(unsafe.Add(a, uint32(i+cq))))
	cr = eF << 12
	goto bH
bI:
	eG = int32(*(*int8)(unsafe.Add(a, uint32(i+cs))))
	ct = eG << 6
	goto bJ
bK:
	eH = int32(*(*int8)(unsafe.Add(a, uint32(i+cu))))
	cv = eH
	goto bL
bM:
	if X == e {
		goto bN
	}
	cF = X << 1
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(t+cF))))
	if eL != 61 {
		goto B
	}
	ba = X + 1
	if uint32(e) <= uint32(ba) {
		aD = ba
		goto q
	}
	bb = ba
	bc = cF + t + 2
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cG = eM - 9
	if base.B2i32(23 < uint32(cG))|base.B2i32(int32(1)<<(uint(cG)%32)&8388635 == 0) != 0 {
		aD = bb
		goto q
	}
	cH = bb + 1
	if e != cH {
		bb = cH
		bc = bc + 2
		goto bO
	}
	goto A
aP:
	cx = 0
	W = V
	J = cx
	aC = t + V<<1
	x = cx
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	switch a4 - 9 {
	case 0, 1, 3, 4, 23:
		a5 = J
		a6 = x
		goto bQ
	default:
	case 52:
		goto bR
	}
	cy = 1
	if 255 < uint32(a4) {
		goto bS
	}
	cz = 0
	cA = int32(*(*int8)(unsafe.Add(a, uint32(a4+i))))
	if cA < cz {
		B = W
		C = cy
		D = cz
		goto b
	}
	if base.B2i32(uint32(R) < uint32(w+x))&base.B2i32(2 <= uint32(x)) != 0 {
		goto p
	}
	a5 = cA&255 | J<<6
	a6 = x + 1
bQ:
	cB = W + 1
	if e != cB {
		W = cB
		J = a5
		aC = aC + 2
		x = a6
		goto bP
	}
	be = a5
	bf = a6
	goto z
bR:
	if W == e {
		be = J
		bf = x
		goto z
	}
	if uint32(x) < 2 {
		goto v
	}
	a7 = W + 1
	if uint32(e) <= uint32(a7) {
		X = a7
		goto G
	}
	a8 = aC + 2
	a9 = a7
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	cC = eK - 9
	if base.B2i32(23 < uint32(cC))|base.B2i32(int32(1)<<(uint(cC)%32)&8388635 == 0) != 0 {
		X = a9
		goto G
	}
	cD = a9 + 1
	if e != cD {
		a8 = a8 + 2
		a9 = cD
		goto bT
	}
	X = e
G:
	cE = 2
	if x == cE {
		goto bM
	}
	goto B
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	j = l0
	r = l1
	n = c
	k = W
	p = cy
	s = g
	goto a
bN:
	if E != 2 {
		goto x
	}
	goto p
ac:
	cI = 15
	goto ad
ae:
	cJ = base.B2i32(E == 1)
	goto af
ag:
	cK = 4
	bd = w
	goto ah
ab:
	switch bf - 1 {
	case 0:
		B = aE
		C = cL
		D = aE
		goto b
	case 1:
		bg = w
		cM = 4
		goto bU
	default:
	}
	eS = int32(uint32(be) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eS)
	bg = w + 1
	cM = 2
bU:
	eT = int32(uint32(be) >> (uint(cM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(eT)
	Y = bg + 1 - h
	goto f
aa:
	switch bi - 1 {
	case 0:
		B = cR
		C = cS
		D = O
		goto b
	case 1:
		bk = u
		cT = 4
		goto bV
	default:
	}
	eU = int32(uint32(bj) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eU)
	bk = u + 1
	cT = 2
bV:
	eV = int32(uint32(bj) >> (uint(cT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(eV)
	Y = bk + 1 - h
	goto f
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bn
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = c4
	if bn != 0 {
		goto bX
	}
	dd = c4
	de = aF
	df = Z
bY:
	*(*int32)(unsafe.Add(a, uint32(df))) = dd
	ab = d
	aH = de
	goto i
c:
	eY = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+56)))
	cW = *(*int32)(unsafe.Add(a, uint32(e0+N<<2)+876))
	if cW != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	cX = Fn5434(m, f, aG)
	a = m.M
	b = m.StepsLeft
	cY = f + 20
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cX
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cZ
	if cX == 0 {
		goto b0
	}
	c0 = o + 12
b1:
	e2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c1 = 0
	m.StepsLeft = b - 1
	e3 = Fn1633(m, f, aG, base.B2i32(e2 != c1), c0, c1)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = e3
	c2 = e5
	c3 = e4
b2:
	*(*int32)(unsafe.Add(a, uint32(c3))) = c2
	m.G0 = o + 16
	goto bW
U:
	N = 1
	goto c
Z:
	N = 6
	goto c
Y:
	N = 5
	goto c
X:
	N = 4
	goto c
W:
	N = 3
	goto c
V:
	N = 2
	goto c
S:
	aG = 2
	goto T
b0:
	bn = 0
	c2 = cZ
	c3 = cY
	goto b2
bZ:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f + 20
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e1
	c0 = o + 12
	goto b1
bX:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bm
	c5 = f + 52
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c5
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = e6
	if K < 0 {
		goto b3
	}
	dq = base.I64_extend_i32_u(K) | -541165879296
b4:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dq
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[21])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+1508))
	c6 = 48
	c7 = f + c6
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c8 = d + 40
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fa
	c9 = d + 80
	da = d + c6
	m.StepsLeft = b - 1
	fb = Fn6838(m, f, c9, da, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	if fb != 0 {
		goto b5
	}
	dc = aF
b6:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+56))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dd = fr
	de = dc
	df = fq
	goto bY
b3:
	dq = base.I64_reinterpret_f64(base.F64_convert_i32_u(K))
	goto b4
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c5
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fe
	if L < 0 {
		goto b7
	}
	dr = base.I64_extend_i32_u(L) | -541165879296
b8:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dr
	ff = *(*int32)(unsafe.Add(a, uint32(f)+112))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[21])))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+2056))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = d + 116
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = fi
	m.StepsLeft = b - 1
	db = Fn6838(m, f, c9, d+124, da, 1)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, uint32(d)+116))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk
	if db != 0 {
		goto b9
	}
ca:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	dc = db
	goto b6
b7:
	dr = base.I64_reinterpret_f64(base.F64_convert_i32_u(L))
	goto b8
b9:
	fl = *(*int32)(unsafe.Add(a, uint32(ao)))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(fl-16))) = fF | -498216206336
	goto ca
cb:
	ab = n
	aH = 0
	goto i
e:
	m.G0 = aa + 32
	goto cb
P:
	m.StepsLeft = b - 1
	Fn1069(m, j, 616, 0)
	a = m.M
	b = m.StepsLeft
	goto e
R:
	m.StepsLeft = b - 1
	Fn1069(m, j, 619, 0)
	a = m.M
	b = m.StepsLeft
	goto e
Q:
	m.StepsLeft = b - 1
	Fn1069(m, j, 618, 0)
	a = m.M
	b = m.StepsLeft
	goto e
O:
	fw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if di&64 != 0 {
		goto cc
	}
	bq = fw
cd:
	if di&1024 != 0 {
		goto ce
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(bq+k<<1))))
	dj = fy
cf:
	m.StepsLeft = b - 1
	br = Fn6370(m, j, dj&65535)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = br
	m.StepsLeft = b - 1
	Fn1069(m, j, 617, aa+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto e
N:
	ft = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if dg&64 != 0 {
		goto cg
	}
	bo = ft
ch:
	if dg&1024 != 0 {
		goto ci
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(bo+k<<1))))
	dh = fv
cj:
	m.StepsLeft = b - 1
	bp = Fn6370(m, j, dh&65535)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp
	m.StepsLeft = b - 1
	Fn1069(m, j, 615, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto e
cg:
	bo = q + 8
	goto ch
ci:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bo+k))))
	dh = fu
	goto cj
cc:
	bq = q + 8
	goto cd
ce:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bq+k))))
	dj = fx
	goto cf
}
func Fn6996(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, t, l, u, n, v, h, c, f, w, i, x, y, z int32
	var A, B, C, D, E, F, G, H, o, I, j, d, g, J, k, K int32
	var L, N, O, P, Q, R, S, T, U int32
	var V, p, q int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	if uint32(t) <= uint32(l1) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = int32(uint32(H)>>6) & 31
	if uint32(l1) < uint32(o) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = I + (l1-o)<<3
f:
	q = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(q) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(q)
	g = d & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if N == 1 {
		goto g
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, S, d, U)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(j))) = -523986010112
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l)+76)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = int32(uint32(u)>>6) & 31
	if uint32(l1) < uint32(n) {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = v + (l1-n)<<3
i:
	p = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(p) < 18446743571198377984 {
		goto b
	}
	c = base.I32_wrap_i64(p)
	f = c & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+32))
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if x == 0 {
		goto b
	}
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(y)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if z == 1 {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, E, c, G)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(h))) = V | -541165879296
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = l1
	m.StepsLeft = b
	return
h:
	h = l0 + l1<<3 + 16
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if B != D {
		goto b
	}
	goto k
e:
	j = l0 + l1<<3 + 16
	goto f
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if P != R {
		goto a
	}
	goto c
	goto c
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, cC, e, aa, b, cD, cE, cF, ab, cG, cH, ac, cI, ad, cJ, cK int32
	var cL, ae, cM, cN, af, cO, ag, cP, cQ, cR, ah, cS, cT, ai, cU, cV int32
	var cW, cX, cY, aj, cZ, c0, ak, c1, al, c2, c3, am, c4, an, c5, c6 int32
	var ao, c7, ap, c8, c9, da, db, aq, dc, dd, ar, de, df, dg, dh, di int32
	var as, dj, dk, at, dl, dm, dn, au, do, dp, av, dq, aw, dr, ds, dt int32
	var du, dv, ax, dw, dx, ay, dy, dz, dA, az, dB, dC, aA, dD, aB, dE int32
	var dF, dG, aC, dH, dI, aD, dJ, aE, dK, dL, aF, dM, aG, dN, dO, aH int32
	var dP, aI, dQ, dR, dS, dT, aJ, dU, dV, aK, dW, dX, dY, dZ, d0, aL int32
	var d1, d2, aM, d3, d4, d5, aN, d6, d7, aO, d8, aP, d9, ea, eb, ec int32
	var aQ, aR, ed, aS, i, ee, ef, aT, eg, eh, ei, aU, ej, aV, ek, I int32
	var el, em, en, aW, eo, aX, ep, aY, eq, er, es, aZ, et, a0, eu, ev int32
	var ew, ex, a1, ey, ez, a2, eA, a3, eB, eC, eD, a4, eE, eF, a5, eG int32
	var a6, eH, eI, eJ, a7, eK, eL, a8, eM, eN, eO, eP, eQ, a9, eR, eS int32
	var ba, eT, eU, eV, bb, eW, eX, bc, eY, bd, eZ, e0, e1, e2, e3, be int32
	var e4, e5, bf, e6, e7, e8, bg, e9, fa, bh, fb, bi, fc, fd, fe, J int32
	var j, ff, bj, fg, fh, bk, fi, fj, bl, fk, fl, bm, fm, bn, bo, fn int32
	var fo, bp, fp, bq, fq, fr, K, fs, z, ft, fu, fv, br, fw, fx, bs int32
	var fy, fz, fA, bt, fB, fC, bu, fD, fE, bv, fF, fG, bw, fH, fI, fJ int32
	var bx, fK, fL, by, fM, fN, bz, fO, fP, bA, fQ, fR, fS, bB, fT, fU int32
	var bC, fV, fW, k, fX, fY, A, bD, fZ, f0, bE, bF, f1, bG, L, f2 int32
	var d, f3, bH, s, N, O, bI, bJ, l, n, o, B, P, bK, bL, bM int32
	var bN, t, u, v, bO, bP, bQ, bR, Q, bS, R, bT, bU, C, p, f4 int32
	var h, f5, f6, bV, f7, f8, f9, ga, bW, gb, gc, q, bX, D, gd, ge int32
	var gf, gg, bY, gh, gi, bZ, gj, gk, gl, gm, gn, gp, gq, S, b0, w int32
	var E, T, gr, gs, gt, b1, b2, U, b3, gu, gv, gw, b4, b5, b6, b7 int32
	var b8, b9, gx, x, F, G, ca, cb, cc, gy, cd, ce, gz, y, cf, cg int32
	var ch, gA, f, gB, ci, gC, gD, cj, ck, cl, cm, gE, cn, gF, gG, V int32
	var co, cp, cq, r, W, H, cr, g, cs, gH, gI, gJ, ct, gK, gL, gM int32
	var gN, X, gO, gP, cu, cv, cw int32
	var gQ, gR, gS, gT, cx, cy, gU, gV, Y, gW, cz, cA, gX, gY, gZ, cB int64
	_ = gp
	Z = 0
	cC = m.G0
	e = cC - 112
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 68719476736
	aa = e + 80
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aa
	b = e + 68
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+36)))
	if cD == Z {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	switch cE {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
d:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cW == 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch cX {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
e:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if dg == 0 {
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch dh {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
g:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if dt == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	switch du {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	default:
	}
b:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if dY == 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	switch dZ {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
h:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+73)))
	if eb != 0 {
		goto M
	}
	aR = 106
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+80)))
	if ed == 0 {
		i = aR
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if 3 < uint32(aS) {
		i = aR
		goto i
	}
	i = base.I32_wrap_i64(int64(base.Ui64(int64(20266507567628392)) >> (uint(base.I64_extend_i32_u(aS<<4)) % 64)))
i:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+44)))
	if ee == 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	switch ef {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
j:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+88)))
	if ev == 0 {
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	switch ew {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
f:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+52)))
	if eO == 0 {
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	switch eP {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
k:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+60)))
	if e1 == 0 {
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	switch e2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
l:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+93)))
	if fe != 0 {
		goto W
	}
X:
	z = 0
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	if ft == z {
		k = z
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	switch fu {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	default:
		k = z
	}
c:
	A = k
m:
	bD = A & 255
	if bD&1 != 0 {
		goto ae
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f0
	bE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bE != 0 {
		goto af
	}
	bF = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bF
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+76))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cy
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cx
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cy
	gU = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gU
	f1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f1
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gV
	bG = e + 16
	L = 0
	f2 = m.G0
	d = f2 - 368
	m.G0 = d
	if l3 == L {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 549755813888
	bH = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bH
	Y = *(*int64)(unsafe.Add(a, uint32(e+24)))
	s = base.I32_wrap_i64(Y)
	N = s << 1
	O = base.I32_wrap_i64(int64(uint64(Y) >> 32))
	if s != 0 {
		goto ai
	}
	bU = 0
aj:
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = d + 360
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = d + 68
	C = d + 364
	p = d + 348
	f4 = m.G0
	h = f4 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	gb = *(*int32)(unsafe.Add(a, uint32(bW)))
	gc = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	m.StepsLeft = c - 1
	q = Fn10787(m, f6, f7, f8, ga<<11&14336, gb, gc, h+12)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bX == 15 {
		goto ak
	}
	S = bX
al:
	if S == 7 {
		goto am
	}
	b0 = 5
an:
	if 0 < S {
		U = b0
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(E) < uint32(q) {
		goto ao
	}
	b2 = q
ap:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b2
aq:
	U = 0
r:
	m.G0 = h + 16
	b3 = U & 255
	if b3&1 != 0 {
		goto ar
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if gv != 0 {
		goto as
	}
at:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gy
	cd = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cd != 0 {
		goto au
	}
	ce = 2
av:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ce
	cA = *(*int64)(unsafe.Add(a, uint32(e+32)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cA
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cA
	gX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = gY
	gz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gz
	y = d + 348
	cf = 24
	cg = d + 16
	ch = 0
	gA = m.G0
	f = gA - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ch
	gZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gZ
	gB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gB
	m.StepsLeft = c - 1
	Fn2448(m, f+cf, f+8)
	a = m.M
	c = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ci != 0 {
		goto aw
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if gC != 0 {
		goto ax
	}
	cj = ch
	ck = -1
ay:
	cl = -2
	cm = *(*int32)(unsafe.Add(a, uint32(d+cf)+4))
	m.StepsLeft = c - 1
	gE = Fn1015(m, cm, 8522472)
	a = m.M
	c = m.StepsLeft
	if gE != 0 {
		goto az
	}
	cn = 8637602
aA:
	gF = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = c - 1
	V = Fn10782(m, cl, cl, cn, cj, ck, gF, gG, f+44)
	a = m.M
	c = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if 0 < co {
		goto aB
	}
	m.StepsLeft = c - 1
	cq = Fn2229(m, V)
	a = m.M
	c = m.StepsLeft
	if cq&1 != 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	r = Fn909(m, 48)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 68719476736
	W = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + 16
	if V == W {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	H = W
n:
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(H)
	m.G0 = f + 48
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	if cr == 0 {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
o:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cv == bH {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, cv)
	a = m.M
	c = m.StepsLeft
s:
	m.G0 = d + 368
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aa != cw {
		goto aG
	}
aH:
	m.G0 = e + 112
	m.StepsLeft = c
	return
t:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY + 4
	A = 0
	goto m
p:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fX + 1
	A = 0
	goto m
a:
	A = 3
	goto m
x:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(cR) < uint32(ah+4) {
		goto aI
	}
	ai = ah
aJ:
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(cU+ai<<1))) = 19422069750300741
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV + 4
	goto d
y:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(cL) < uint32(ae+1) {
		goto aK
	}
	af = ae
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = 1
	cP = 69
	*(*uint16)(unsafe.Add(a, uint32(cO+af<<(uint(ag)%32)))) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ + ag
	goto d
z:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(cF) < uint32(ab+5) {
		goto aM
	}
	ac = ab
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = cI + ac<<1
	cJ = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(ad)+8)) = uint16(cJ)
	gQ = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(ad))) = gQ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK + 5
	goto d
aM:
	m.StepsLeft = c - 1
	cG = Fn11068(m, b, 5, 32)
	a = m.M
	c = m.StepsLeft
	if cG == 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = cH
	goto aN
aK:
	m.StepsLeft = c - 1
	cM = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if cM == 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = cN
	goto aL
aI:
	m.StepsLeft = c - 1
	cS = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if cS == 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = cT
	goto aJ
A:
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(db) < uint32(aq+4) {
		goto aO
	}
	ar = aq
aP:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(de+ar<<1))) = 19985028293787719
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df + 4
	goto e
B:
	am = 3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(c4) < uint32(an+am) {
		goto aQ
	}
	ao = an
aR:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = c7 + ao<<1
	c8 = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+4)) = uint16(c8)
	c9 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da + 3
	goto e
C:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(cY) < uint32(aj+5) {
		goto aS
	}
	ak = aj
aT:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	al = c1 + ak<<1
	c2 = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(al)+8)) = uint16(c2)
	gR = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(al))) = gR
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3 + 5
	goto e
aS:
	m.StepsLeft = c - 1
	cZ = Fn11068(m, b, 5, 32)
	a = m.M
	c = m.StepsLeft
	if cZ == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = c0
	goto aT
aQ:
	m.StepsLeft = c - 1
	c5 = Fn11068(m, b, 3, 32)
	a = m.M
	c = m.StepsLeft
	if c5 == 0 {
		k = am
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = c6
	goto aR
aO:
	m.StepsLeft = c - 1
	dc = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if dc == 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = dd
	goto aP
D:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dn) < uint32(au+1) {
		goto aU
	}
	av = au
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = 1
	dr = 121
	*(*uint16)(unsafe.Add(a, uint32(dq+av<<(uint(aw)%32)))) = uint16(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds + aw
	goto g
E:
	di = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(di) < uint32(as+2) {
		goto aW
	}
	at = as
aX:
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dl+at<<1))) = 7929977
	dm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm + 2
	goto g
aW:
	m.StepsLeft = c - 1
	dj = Fn11068(m, b, 2, 32)
	a = m.M
	c = m.StepsLeft
	if dj == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = dk
	goto aX
aU:
	m.StepsLeft = c - 1
	do = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if do == 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = dp
	goto aV
H:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dT) < uint32(aJ+4) {
		goto aY
	}
	aK = aJ
aZ:
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(dW+aK<<1))) = 21673903924248653
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX + 4
	goto b
I:
	aF = 3
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dM) < uint32(aG+aF) {
		goto a0
	}
	aH = aG
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = dP + aH<<1
	dQ = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(aI)+4)) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS + 3
	goto b
J:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dG) < uint32(aC+5) {
		goto a2
	}
	aD = aC
a3:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = dJ + aD<<1
	dK = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(aE)+8)) = uint16(dK)
	gS = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(aE))) = gS
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL + 5
	goto b
F:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dA) < uint32(az+1) {
		goto a4
	}
	aA = az
a5:
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = 1
	dE = 77
	*(*uint16)(unsafe.Add(a, uint32(dD+aA<<(uint(aB)%32)))) = uint16(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dF + aB
	goto b
G:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(dv) < uint32(ax+2) {
		goto a6
	}
	ay = ax
a7:
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dy+ay<<1))) = 5046349
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz + 2
	goto b
a6:
	m.StepsLeft = c - 1
	dw = Fn11068(m, b, 2, 32)
	a = m.M
	c = m.StepsLeft
	if dw == 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = dx
	goto a7
a4:
	m.StepsLeft = c - 1
	dB = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if dB == 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = dC
	goto a5
a2:
	m.StepsLeft = c - 1
	dH = Fn11068(m, b, 5, 32)
	a = m.M
	c = m.StepsLeft
	if dH == 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = dI
	goto a3
a0:
	m.StepsLeft = c - 1
	dN = Fn11068(m, b, 3, 32)
	a = m.M
	c = m.StepsLeft
	if dN == 0 {
		k = aF
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = dO
	goto a1
aY:
	m.StepsLeft = c - 1
	dU = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if dU == 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = dV
	goto aZ
K:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d5) < uint32(aN+1) {
		goto a8
	}
	aO = aN
a9:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = 1
	d9 = 100
	*(*uint16)(unsafe.Add(a, uint32(d8+aO<<(uint(aP)%32)))) = uint16(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea + aP
	goto h
L:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d0) < uint32(aL+2) {
		goto ba
	}
	aM = aL
bb:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d3+aM<<1))) = 6553700
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4 + 2
	goto h
ba:
	m.StepsLeft = c - 1
	d1 = Fn11068(m, b, 2, 32)
	a = m.M
	c = m.StepsLeft
	if d1 == 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = d2
	goto bb
a8:
	m.StepsLeft = c - 1
	d6 = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if d6 == 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = d7
	goto a9
M:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+72)))
	if ec != 0 {
		goto bc
	}
	aQ = 72
bd:
	i = aQ
	goto i
bc:
	aQ = 104
	goto bd
N:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY == eq {
		goto be
	}
	aZ = aY
bf:
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(et+aZ<<(uint(a0)%32)))) = uint16(i)
	eu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eu + a0
	goto j
O:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == eg {
		goto bg
	}
	aU = aT
bh:
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(ej+aU<<(uint(aV)%32)))) = uint16(i)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = ek + aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if el == I {
		goto bi
	}
	aW = I
bj:
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(eo+aW<<(uint(aX)%32)))) = uint16(i)
	ep = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep + aX
	goto j
bg:
	m.StepsLeft = c - 1
	eh = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if eh == 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = ei
	goto bh
bi:
	m.StepsLeft = c - 1
	em = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if em == 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = en
	goto bj
be:
	m.StepsLeft = c - 1
	er = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if er == 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = es
	goto bf
P:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(eJ) < uint32(a7+4) {
		goto bk
	}
	a8 = a7
bl:
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(eM+a8<<1))) = 18577631935070274
	eN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN + 4
	goto f
Q:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(eD) < uint32(a4+1) {
		goto bm
	}
	a5 = a4
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = 1
	eH = 66
	*(*uint16)(unsafe.Add(a, uint32(eG+a5<<(uint(a6)%32)))) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI + a6
	goto f
R:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ex) < uint32(a1+5) {
		goto bo
	}
	a2 = a1
bp:
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = eA + a2<<1
	eB = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(a3)+8)) = uint16(eB)
	gT = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(a3))) = gT
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC + 5
	goto f
bo:
	m.StepsLeft = c - 1
	ey = Fn11068(m, b, 5, 32)
	a = m.M
	c = m.StepsLeft
	if ey == 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = ez
	goto bp
bm:
	m.StepsLeft = c - 1
	eE = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if eE == 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = eF
	goto bn
bk:
	m.StepsLeft = c - 1
	eK = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if eK == 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = eL
	goto bl
S:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(eV) < uint32(bb+1) {
		goto bq
	}
	bc = bb
br:
	eY = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = 1
	eZ = 109
	*(*uint16)(unsafe.Add(a, uint32(eY+bc<<(uint(bd)%32)))) = uint16(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0 + bd
	goto k
T:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(eQ) < uint32(a9+2) {
		goto bs
	}
	ba = a9
bt:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(eT+ba<<1))) = 7143533
	eU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU + 2
	goto k
bs:
	m.StepsLeft = c - 1
	eR = Fn11068(m, b, 2, 32)
	a = m.M
	c = m.StepsLeft
	if eR == 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = eS
	goto bt
bq:
	m.StepsLeft = c - 1
	eW = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if eW == 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = eX
	goto br
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e8) < uint32(bg+1) {
		goto bu
	}
	bh = bg
bv:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = 1
	fc = 115
	*(*uint16)(unsafe.Add(a, uint32(fb+bh<<(uint(bi)%32)))) = uint16(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd + bi
	goto l
V:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e3) < uint32(be+2) {
		goto bw
	}
	bf = be
bx:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e6+bf<<1))) = 7536755
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e7 + 2
	goto l
bw:
	m.StepsLeft = c - 1
	e4 = Fn11068(m, b, 2, 32)
	a = m.M
	c = m.StepsLeft
	if e4 == 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = e5
	goto bx
bu:
	m.StepsLeft = c - 1
	e9 = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if e9 == 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = fa
	goto bv
W:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+92)))
	switch ff - 1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	bn = 3
	if uint32(J) < uint32(j+bn) {
		goto bA
	}
	bp = j
bB:
	fp = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = fp + bp<<1
	fq = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(bq)+4)) = uint16(fq)
	fr = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(bq))) = fr
	K = bn
u:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs + K
	goto X
bz:
	bl = 2
	if uint32(J) < uint32(j+bl) {
		goto bC
	}
	bm = j
bD:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fm+bm<<1))) = 5439571
	K = bl
	goto u
by:
	bj = 1
	if uint32(J) < uint32(j+bj) {
		goto bE
	}
	bk = j
bF:
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	fj = 83
	*(*uint16)(unsafe.Add(a, uint32(fi+bk<<1))) = uint16(fj)
	K = bj
	goto u
bE:
	m.StepsLeft = c - 1
	fg = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if fg == 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = fh
	goto bF
bC:
	m.StepsLeft = c - 1
	fk = Fn11068(m, b, 2, 32)
	a = m.M
	c = m.StepsLeft
	if fk == 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = fl
	goto bD
bA:
	bo = 3
	m.StepsLeft = c - 1
	fn = Fn11068(m, b, bo, 32)
	a = m.M
	c = m.StepsLeft
	if fn == 0 {
		k = bo
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = fo
	goto bB
ad:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fS) < uint32(bB+4) {
		goto bG
	}
	bC = bB
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(fV+bC<<1))) = 33214554065731702
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW + 4
	k = z
	goto c
ac:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fN) < uint32(bz+1) {
		goto bI
	}
	bA = bz
bJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)))
	fR = 118
	*(*uint16)(unsafe.Add(a, uint32(fQ+bA<<1))) = uint16(fR)
	goto p
ab:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fJ) < uint32(bx+4) {
		goto bK
	}
	by = bx
bL:
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(fM+by<<1))) = 22236862467735631
	goto t
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fE) < uint32(bv+1) {
		goto bM
	}
	bw = bv
bN:
	fH = *(*int32)(unsafe.Add(a, uint32(b)))
	fI = 79
	*(*uint16)(unsafe.Add(a, uint32(fH+bw<<1))) = uint16(fI)
	goto p
Y:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fA) < uint32(bt+4) {
		goto bO
	}
	bu = bt
bP:
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(fD+bu<<1))) = 34340471152705658
	goto t
Z:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(fv) < uint32(br+1) {
		goto bQ
	}
	bs = br
bR:
	fy = *(*int32)(unsafe.Add(a, uint32(b)))
	fz = 122
	*(*uint16)(unsafe.Add(a, uint32(fy+bs<<1))) = uint16(fz)
	goto p
bQ:
	m.StepsLeft = c - 1
	fw = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if fw == 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = fx
	goto bR
bO:
	m.StepsLeft = c - 1
	fB = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if fB == 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = fC
	goto bP
bM:
	m.StepsLeft = c - 1
	fF = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if fF == 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = fG
	goto bN
bK:
	m.StepsLeft = c - 1
	fK = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if fK == 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = fL
	goto bL
bI:
	m.StepsLeft = c - 1
	fO = Fn11068(m, b, 1, 32)
	a = m.M
	c = m.StepsLeft
	if fO == 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = fP
	goto bJ
bG:
	m.StepsLeft = c - 1
	fT = Fn11068(m, b, 4, 32)
	a = m.M
	c = m.StepsLeft
	if fT == 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = fU
	goto bH
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	fZ = bD & 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(fZ)
	goto aF
af:
	bF = bE
	goto ag
ah:
	f3 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto s
ai:
	bI = O + N
	bJ = O
	l = L
	n = L
	o = Z
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = bJ
	P = 0
bT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bK == 39 {
		goto bU
	}
	bL = 1
	if P&bL == 0 {
		goto bV
	}
	bM = bL
bW:
	bN = B + 2
	if uint32(bN) < uint32(bI) {
		B = bN
		P = bM
		goto bT
	}
	bP = l
	bQ = n
	bR = o
bX:
	Q = 2
	bS = base.B2i32(bP == Q)
	if bR == Q {
		goto bY
	}
	R = bS
bZ:
	if bQ == 2 {
		goto b0
	}
	bT = R
b1:
	bU = bT
	goto aj
bV:
	switch bK - 72 {
	case 0, 3, 32, 34, 35:
		goto b2
	default:
		t = l
		u = n
		v = o
	case 37:
		goto b3
	case 43:
		goto b4
	}
q:
	bO = B + 2
	if uint32(bO) < uint32(bI) {
		bJ = bO
		l = t
		n = u
		o = v
		goto bS
	}
	bP = t
	bQ = u
	bR = v
	goto bX
bU:
	bM = P ^ 1
	goto bW
b4:
	t = l
	u = n + 1
	v = o
	goto q
b3:
	t = l
	u = n
	v = o + 1
	goto q
b2:
	t = l + 1
	u = n
	v = o
	goto q
bY:
	R = bS | Q
	goto bZ
b0:
	bT = R | 4
	goto b1
ak:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(gd) < uint32(q) {
		goto b5
	}
	bY = D
b6:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.StepsLeft = c - 1
	gp = Fn10787(m, gi, gj, gk, gm<<11&14336, gn, q, h+12)
	a = m.M
	c = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = gq
	goto al
b5:
	ge = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = c - 1
	gf = Fn2271(m, D, q-ge)
	a = m.M
	c = m.StepsLeft
	if gf == 0 {
		U = 3
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = gg
	goto b6
am:
	b0 = 3
	goto an
ao:
	T = q - E
	gr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(gr-E) < uint32(T) {
		goto b7
	}
	b1 = E
b8:
	b2 = b1 + T
	goto ap
b7:
	m.StepsLeft = c - 1
	gs = Fn2271(m, w, T)
	a = m.M
	c = m.StepsLeft
	if gs == 0 {
		goto aq
	}
	gt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = gt
	goto b8
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	gu = b3 & 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gu)
	goto o
as:
	gw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gw
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if b4 != 0 {
		goto b9
	}
	b5 = 2
ca:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	gW = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gW
	if uint32(b6) < 4 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8601426
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	b5 = b4
	goto ca
cb:
	cz = *(*int64)(unsafe.Add(a, uint32(d+32)))
	b7 = base.I32_wrap_i64(cz)
	if b7 == 0 {
		goto v
	}
	b8 = base.I32_wrap_i64(int64(uint64(cz) >> 32))
	b9 = b8 + b7<<1
	gx = base.I32_wrap_i64(int64(base.Ui64(int64(30118131752501323)) >> (uint(base.I64_extend_i32_u(b6<<4)) % 64)))
	x = b8
	F = 0
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = x + 2
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if ca == 39 {
		goto cc
	}
	cb = 1
	if F&cb == 0 {
		goto cd
	}
	cc = cb
ce:
	if uint32(G) < uint32(b9) {
		x = G
		F = cc
		goto w
	}
v:
	goto at
cd:
	switch ca - 72 {
	case 0, 3, 32, 34, 35:
		goto cf
	default:
	}
cg:
	if uint32(G) < uint32(b9) {
		x = G
		F = 0
		goto w
	}
	goto v
cc:
	cc = F ^ 1
	goto ce
cf:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(gx)
	goto cg
au:
	ce = cd
	goto av
aD:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8610741
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	H = ci
	goto n
ax:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(gD)
	cB = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cj = base.I32_wrap_i64(int64(uint64(cB) >> 32))
	ck = base.I32_wrap_i64(cB)
	goto ay
az:
	cn = cm
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if co == 7 {
		goto ch
	}
	cp = 4
ci:
	H = cp
	goto n
ch:
	cp = 2
	goto ci
aC:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	H = cq & 254
	goto n
aE:
	g = *(*int32)(unsafe.Add(a, uint32(d)+348))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(gH) < uint32(cs+s) {
		goto cj
	}
	ct = cs
ck:
	if N != 0 {
		goto cl
	}
cm:
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	gM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gM + s
	goto o
cn:
	gN = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X != 0 {
		goto co
	}
cp:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cu != g+16 {
		goto cq
	}
cr:
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
	goto o
cj:
	m.StepsLeft = c - 1
	gI = Fn11068(m, g+4, s, 32)
	a = m.M
	c = m.StepsLeft
	if gI == 0 {
		goto cn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ct = gJ
	goto ck
cl:
	gK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, gK+ct<<1, O, N)
	goto cm
co:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	m.StepsLeft = c - 1
	m.T0[gP].(func(*base.Module, int32))(m, X)
	a = m.M
	c = m.StepsLeft
	goto cp
cq:
	m.StepsLeft = c - 1
	Fn1062(m, cu)
	a = m.M
	c = m.StepsLeft
	goto cr
aG:
	m.StepsLeft = c - 1
	Fn1062(m, cw)
	a = m.M
	c = m.StepsLeft
	goto aH
}
func Fn8327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cM, f5, b, aL, f6, f7, f8, f9, cN, D, cO, ga, cP, gb, gc, gd int32
	var ge, gf, gg, v, br, gh, cQ, gi, cR, cS, gj, gk, cT, cU, gl, gm int32
	var K, C, gn, gp, gq, L, bs, gr, gs, gt, bt, cV, cW, gu, cX, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, al, gE, f, cY, gF, cZ, gG, c0 int32
	var c1, c2, aM, bu, gH, gI, c3, bv, gJ, gK, gL, aN, gM, gN, bw, bx int32
	var by, c4, gO, c5, am, bz, gP, bA, bB, gQ, gR, c6, an, gS, g, c7 int32
	var gT, c8, gU, c9, da, db, aO, bC, gV, gW, dc, bD, gX, gY, gZ, aP int32
	var g0, g1, bE, bF, bG, dd, g2, g3, g4, de, df, g5, dg, g6, dh, di int32
	var dj, g7, g8, ao, g9, ha, dk, hb, hc, dl, bH, E, ap, hd, dm, p int32
	var he, F, hf, bI, dn, hg, hh, aq, hi, do, ar, aQ, dp, dq, q, i int32
	var dr, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, ds, hA, t, aR, R, S, bJ, hB, bK, hC, as, hD, bL, dt int32
	var hE, hF, hG, du, dv, dw, dx, bM, dy, dz, hH, hI, dA, dB, hJ, hK int32
	var hL, hM, hN, aS, at, hO, hP, bN, n, dC, G, T, au, bO, aT, hQ int32
	var av, dD, bP, hR, H, aw, dE, aU, dF, dG, U, aV, dH, dI, bQ, V int32
	var dJ, W, hS, bR, aW, aX, dK, ax, dL, dM, dN, dO, N, X, dP, hT int32
	var dQ, dR, ay, hU, hV, hW, hX, dS, aY, bS, aZ, dT, dU, w, dV, hY int32
	var hZ, bT, bU, dW, dX, r, j, dY, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, dZ, ii, u, a0, Y, Z, bV int32
	var ij, bW, ik, az, il, bX, d0, im, in, io, d1, d2, d3, d4, bY, d5 int32
	var d6, ip, iq, d7, d8, ir, is, it, iu, iv, a1, aA, iw, ix, bZ, o int32
	var d9, I, aa, aB, b0, a2, iy, aC, ea, b1, iz, J, aD, eb, a3, ec int32
	var ed, ee, aE, b2, a4, ef, eg, b3, eh, ab, ei, ac, iA, b4, a5, a6 int32
	var ej, a7, b5, ek, el, em, en, O, ad, eo, iB, ep, eq, aF, iC, iD int32
	var iE, iF, er, a8, b6, a9, es, et, x, eu, iG, iH, b7, b8, k, ae int32
	var b9, ca, l, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, ba, bb, bc, cb, bd int32
	var be, bf, bg, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, bh, iI, iJ, eT, iK, iL, eU, iM, iN, iO, iP, eV, eW int32
	var eX, eY, eZ, e0, cs, iQ, d, ct, aG, e1, iR, e2, iS, iT, cu, e3 int32
	var iU, e4, e5, e6, af, e7, iV, e8, iW, iX, cv, iY, iZ, i0, i1, i2 int32
	var i3, cw, i4, e9, fa, fb, i5, i6, i7, i8, i9, ja, fc, fd, jb, jc int32
	var jd, je, jf, jg, P, jh, aH, cx, aI, ji, s, jj, jk, fe, cy, ff int32
	var jl, fg, fh, jm, jn, jo, jp, fi, cz, jq, jr, js, jt, cA, fj, ju int32
	var jv, jw, jx, fk, jy, aJ, jz, h, fl, jA, fm, jB, fn, fo, fp, bi int32
	var cB, jC, jD, fq, cC, jE, jF, jG, bj, jH, jI, cD, cE, cF, fr, fs int32
	var ft, fu, fv, jJ, jK, jL, bk, cG, jM, e, jN, jO, jP, jQ, jR, ag int32
	var jS, jT, fw, fx, fy, jU, fz, fA, fB, fC, jV, fD, fE, cH, jW, cI int32
	var jX, jY, bl, fF, fG, jZ, j0, aK, j1, j2, fH, j3, j4, ah, j5, j6 int32
	var j7, j8, cJ, j9, ka, bm int32
	var cK, fI, kb, kc, kd, ke, kf, kg, fJ, fK, bn, ai, kh, fL, fM, bo int64
	var fN, ki, kj, kk, fO, fP, kl, fQ, fR, fS, y, fT, z, km, bp, fU int64
	var fV, kn, fW, fX, fY, A, fZ, B, ko, bq, aj, ak, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, f0 int64
	var f1, kI, f2, f3, Q, kJ, kK, f4, cL, kL, kM, kN, kO int64
	var kP float64
	cM = 0
	f5 = m.G0
	b = f5 - 352
	m.G0 = b
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	fI = cK & -4294967296
	if fI != -489626271744 {
		goto ad
	}
	E = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	ap = base.I32_wrap_i64(cK)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dm = b + 148
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536216
	p = b - -64
	base.MemoryFill(m, p, int32(0), int32(80))
	he = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	F = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = he
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if hf&16 != 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	bI = Fn5955(m, ap, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	if bI != 0 {
		aq = bI
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	ah = 0
g:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8
	bm = ah
o:
	m.G0 = b + 352
	m.StepsLeft = c
	return bm
p:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	bm = cJ
	goto o
z:
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if do&64 != 0 {
		goto af
	}
	ar = hi
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if do&1024 != 0 {
		goto ah
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	if ar != 0 {
		goto ai
	}
	dX = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dX
	if aQ == 0 {
		goto ak
	}
	r = b + 176
	j = b + 304
	m.StepsLeft = c - 1
	Fn8277(m, r, j, 1)
	a = m.M
	c = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dY != 0 {
		ae = dY
		goto c
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	fU = *(*int64)(unsafe.Add(a, uint32(b)+260))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+192))
	id = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dZ = 0
	ii = m.G0
	u = ii - 16
	m.G0 = u
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = a0 + 1
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Y) <= uint32(Z) {
		goto al
	}
am:
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fV
	*(*int64)(unsafe.Add(a, uint32(r))) = fV
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 3345779523584
q:
	m.G0 = u + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if d8 != 0 {
		ae = d8
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+192))
	is = *(*int32)(unsafe.Add(a, uint32(b)+188))
	it = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if uint32(a1) < uint32(aA+1) {
		b7 = aA
		b8 = a1
		bq = fU
		goto A
	}
	if uint32(a1) <= uint32(aA) {
		goto an
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(iw+aA<<1))))
	if ix != 91 {
		b7 = aA
		b8 = a1
		bq = fU
		goto A
	}
	bZ = 0
	A = 0
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(d9+1) <= uint32(o) {
		goto ao
	}
	fZ = A
ap:
	x = 0
	B = fZ
a:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(r))) = B
	eu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if eu != 0 {
		goto aq
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+176))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+312))
	b7 = iH
	b8 = iG
	bq = ko
A:
	if b7 != b8 {
		goto B
	}
	ba = ih
	bb = ib
	bc = 0
	cb = base.I32_wrap_i64(bq)
	bd = h7
	be = ie
	bf = ig
	bg = iv
	cc = h1
	cd = h2
	ce = h3
	cf = h4
	cg = h5
	ch = h6
	ci = h8
	cj = h9
	ck = ia
	cl = ic
	cm = id
	cn = ir
	co = is
	cp = it
	cq = iu
	cr = h0
	bh = base.I32_wrap_i64(int64(uint64(bq) >> 32))
C:
	if bc != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eT
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b + 340
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iK
	if bh == eT {
		goto D
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m.StepsLeft = c - 1
	eU = Fn5972(m, l0, iL, cb, bh, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eU
	if eU != 0 {
		goto D
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+340))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	iP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	ah = 0
	goto g
as:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	cJ = 0
	goto p
ad:
	if fI == -498216206336 {
		goto at
	}
	dl = 0
	m.StepsLeft = c - 1
	bH = Fn6416(m, l0, dl, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if bH == dl {
		bm = cM
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
	bm = cM
	goto o
at:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0 + 12
	aL = base.I32_wrap_i64(cK)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if f9 == 25542440 {
		goto au
	}
	cN = b + 156
	D = aL
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(D)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+4)))
	if ga&48 != 0 {
		goto aw
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if gb != 25437567 {
		goto ax
	}
	gc = *(*int32)(unsafe.Add(a, uint32(D&-1048576)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+672))
	ge = *(*int32)(unsafe.Add(a, uint32(cO)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if gd == gf {
		goto ay
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+9)))
	if gg != 0 {
		K = 0
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if v == 0 {
		K = v
		goto d
	}
	br = v & -1048576
	gh = *(*int32)(unsafe.Add(a, uint32(br)))
	if gh != 0 {
		K = v
		goto d
	}
	cQ = br - -64
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ+int32(uint32(v)>>6)&16380-256)))))
	cR = int32(uint32(v) >> 3)
	if int32(uint32(gi)>>(uint(cR)%32))&1 != 0 {
		K = v
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(br)+32))
	gj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cS)+8))))
	if gj != 0 {
		goto az
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	if gk == 1 {
		K = v
		goto d
	}
	cT = 1
	cU = cR&131071 + cT
	gl = 0
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ+int32(uint32(cU)>>3)&32764-256)))))
	if int32(uint32(gm)>>(uint(cU)%32))&cT == gl {
		K = v
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, v)
	a = m.M
	c = m.StepsLeft
	K = v
d:
	C = K
j:
	if C != 0 {
		goto aA
	}
aB:
	if C == 0 {
		goto E
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if gq != 25542440 {
		goto E
	}
	L = C
aC:
	kb = int64(*(*int8)(unsafe.Add(a, uint32(L+40))))
	kP = *(*float64)(unsafe.Add(a, uint32(L+16)))
	kc = *(*int64)(unsafe.Add(a, uint32(L+24)))
	bs = *(*int32)(unsafe.Add(a, uint32(L+32)))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bs
	*(*uint32)(unsafe.Add(a, uint32(l3)+8)) = uint32(kc)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(kP)
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = kb&4294967295 | -541165879296
	gr = *(*int32)(unsafe.Add(a, uint32(bs)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gt)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cV == 0 {
		goto aD
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if bt != gu {
		goto F
	}
	cX = bt
aE:
	gv = *(*int32)(unsafe.Add(a, uint32(L)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy == cX {
		goto aF
	}
F:
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ke
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gz
	m.StepsLeft = c - 1
	gA = Fn8289(m, l0, b+60)
	a = m.M
	c = m.StepsLeft
	if gA == 0 {
		goto as
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kg
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
aF:
	al = b + 176
	gE = m.G0
	f = gE - 48
	m.G0 = f
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	fK = fJ & -4294967296
	if fK == -523986010112 {
		goto aG
	}
	if fK != -498216206336 {
		goto aH
	}
	c0 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = c0
	c1 = base.I32_wrap_i64(fJ)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 36
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = c2
	if c1 == 0 {
		goto aI
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aM
	bu = f + 44
	m.StepsLeft = c - 1
	gH = Fn8055(m, l0, bu, f+32)
	a = m.M
	c = m.StepsLeft
	if gH == aM {
		aN = aM
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 3
	m.StepsLeft = c - 1
	gI = Fn8056(m, l0, bu, f+28)
	a = m.M
	c = m.StepsLeft
	if gI == 0 {
		aN = aM
		goto r
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = c3
	m.StepsLeft = c - 1
	bv = Fn8036(m, l0, bu, f+24)
	a = m.M
	c = m.StepsLeft
	if bv == c3 {
		aN = bv
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(al))) = gL
	aN = bv
r:
	gM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bw = gN
	bx = aN
	by = gM
G:
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	c4 = bx
aJ:
	m.G0 = f + 48
	cJ = c4
	goto p
E:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 304 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25524824
	c5 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gO
	am = 0
	bz = b + 320
	m.StepsLeft = c - 1
	gP = Fn7780(m, l0, cN, bz)
	a = m.M
	c = m.StepsLeft
	if gP != 0 {
		goto aK
	}
	dk = am
aL:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	cJ = dk
	goto p
au:
	L = aL
	goto aC
aw:
	C = D
	goto j
ax:
	C = D
	goto j
ay:
	C = D
	goto j
az:
	m.StepsLeft = c - 1
	Fn3537(m, v)
	a = m.M
	c = m.StepsLeft
	C = v
	goto j
aA:
	if D != C {
		D = C
		goto av
	}
	goto aB
aD:
	cW = 0
	if bt == cW {
		cX = cW
		goto aE
	}
	goto F
aG:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 12884901888
	c4 = 1
	goto aJ
aH:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cY
	m.StepsLeft = c - 1
	gF = Fn6542(m, l0, l2, f+36)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(f))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, f)
	a = m.M
	c = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cY
	if cZ != 0 {
		goto aM
	}
aN:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 36
	bw = gG
	bx = 0
	by = l0 + 12
	goto G
aM:
	m.StepsLeft = c - 1
	Fn1062(m, cZ)
	a = m.M
	c = m.StepsLeft
	goto aN
aI:
	bw = c2
	bx = 0
	by = c0
	goto G
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25536196
	bA = b + 192
	bB = 0
	base.MemoryFill(m, bA, bB, int32(112))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 176 | 4
	bn = -1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gQ
	m.StepsLeft = c - 1
	gR = Fn7820(m, l0, bz, cN, 16377, 4096, bB, bA)
	a = m.M
	c = m.StepsLeft
	if gR == bB {
		ao = am
		goto k
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = 12884901888
	an = b + 340
	gS = m.G0
	g = gS - 48
	m.G0 = g
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	fM = fL & -4294967296
	if fM == -523986010112 {
		goto aO
	}
	if fM != -498216206336 {
		goto aP
	}
	c9 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c9
	da = base.I32_wrap_i64(fL)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 36
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = db
	if da == 0 {
		goto aQ
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	bC = g + 44
	m.StepsLeft = c - 1
	gV = Fn8055(m, l0, bC, g+32)
	a = m.M
	c = m.StepsLeft
	if gV == aO {
		aP = aO
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 3
	m.StepsLeft = c - 1
	gW = Fn8056(m, l0, bC, g+28)
	a = m.M
	c = m.StepsLeft
	if gW == 0 {
		aP = aO
		goto s
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dc
	m.StepsLeft = c - 1
	bD = Fn8036(m, l0, bC, g+24)
	a = m.M
	c = m.StepsLeft
	if bD == dc {
		aP = bD
		goto s
	}
	gX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(an))) = gZ
	aP = bD
s:
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bE = g1
	bF = aP
	bG = g0
H:
	*(*int32)(unsafe.Add(a, uint32(bG))) = bE
	dd = bF
aR:
	m.G0 = g + 48
	if dd == 0 {
		ao = am
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	df = b + 48
	m.StepsLeft = c - 1
	g5 = Fn8024(m, l0, bz, bA, g4, df)
	a = m.M
	c = m.StepsLeft
	if g5 == de {
		ao = am
		goto k
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dg
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dh = g6 & 1024
	if dh != 0 {
		goto aS
	}
	di = 2
aT:
	if dh != 0 {
		goto aU
	}
	fN = 0
aV:
	dj = 0
	m.StepsLeft = c - 1
	g7 = Fn8306(m, l0, df, di, fN, b+296, g3, g2, dj, b+160)
	a = m.M
	c = m.StepsLeft
	if g7 == dj {
		ao = am
		goto k
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	kk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = kk
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = g8
	ao = 1
k:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	dk = ao
	goto aL
aO:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 12884901888
	dd = 1
	goto aR
aP:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c7
	m.StepsLeft = c - 1
	gT = Fn6542(m, l0, l2, g+36)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(g))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, g)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c7
	if c8 != 0 {
		goto aW
	}
aX:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 36
	bE = gU
	bF = c6
	bG = l0 + 12
	goto H
aW:
	m.StepsLeft = c - 1
	Fn1062(m, c8)
	a = m.M
	c = m.StepsLeft
	goto aX
aQ:
	bE = db
	bF = 0
	bG = c9
	goto H
aS:
	di = dg
	goto aT
aU:
	fN = kh
	goto aV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int32)(unsafe.Add(a, uint32(E))) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	aq = ap
	goto z
af:
	ar = aq + 8
	goto ag
I:
	eS = 0
	ba = ev
	bb = eR
	bc = ew
	cb = ex
	bd = ey
	be = ez
	bf = eA
	bg = eB
	cc = eC
	cd = eD
	ce = eE
	cf = eF
	cg = eG
	ch = eH
	ci = eI
	cj = eJ
	ck = eK
	cl = eL
	cm = eM
	cn = eN
	co = eO
	cp = eP
	cq = eQ
	cr = eS
	bh = eS
	goto C
t:
	l = 0
	ev = b9
	ew = ca
	ex = l
	ey = l
	ez = l
	eA = l
	eB = l
	eC = l
	eD = l
	eE = l
	eF = l
	eG = l
	eH = l
	eI = l
	eJ = l
	eK = l
	eL = l
	eM = l
	eN = l
	eO = l
	eP = l
	eQ = l
	eR = l
	goto I
c:
	b9 = 0
	ca = ae
	goto t
B:
	ae = 783
	goto c
an:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	if ar != 0 {
		goto aZ
	}
	dq = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	if aQ == 0 {
		goto a1
	}
	q = b + 176
	i = b + 304
	m.StepsLeft = c - 1
	Fn8274(m, q, i, 1)
	a = m.M
	c = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dr != 0 {
		ae = dr
		goto c
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	fO = *(*int64)(unsafe.Add(a, uint32(b)+260))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ds = 0
	hA = m.G0
	t = hA - 16
	m.G0 = t
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = aR + 1
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) <= uint32(S) {
		goto a2
	}
a3:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fP
	*(*int64)(unsafe.Add(a, uint32(q))) = fP
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 3345779523584
u:
	m.G0 = t + 16
	dB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dB != 0 {
		ae = dB
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+304))
	at = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if uint32(aS) < uint32(at+1) {
		bT = at
		bU = aS
		bp = fO
		goto J
	}
	if uint32(aS) <= uint32(at) {
		goto aY
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO+at))))
	if hP != 91 {
		bT = at
		bU = aS
		bp = fO
		goto J
	}
	bN = 0
	y = 0
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(dC+1) <= uint32(n) {
		goto a4
	}
	fT = y
a5:
	w = 0
	z = fT
b:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(q))) = z
	dV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dV != 0 {
		ae = dV
		goto c
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+176))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+304))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bT = hZ
	bU = hY
	bp = km
J:
	if bT != bU {
		goto B
	}
	ba = hz
	bb = hu
	bc = 0
	cb = base.I32_wrap_i64(bp)
	bd = hq
	be = hx
	bf = hy
	bg = hN
	cc = hk
	cd = hl
	ce = hm
	cf = hn
	cg = ho
	ch = hp
	ci = hr
	cj = hs
	ck = ht
	cl = hv
	cm = hw
	cn = hJ
	co = hK
	cp = hL
	cq = hM
	cr = hj
	bh = base.I32_wrap_i64(int64(uint64(bp) >> 32))
	goto C
aZ:
	dq = ar
	goto a0
a1:
	b9 = dp
	ca = 806
	goto t
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	bK = aR + 2
	if uint32(S) < uint32(bK) {
		as = R
		goto K
	}
	if uint32(S) <= uint32(R) {
		goto l
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(R+bJ))))
	if hC != 33 {
		as = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bK
	as = bK
K:
	if uint32(S) < uint32(as+1) {
		goto L
	}
	if uint32(S) <= uint32(as) {
		goto l
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(as+bJ))))
	switch hD - 43 {
	case 0:
		bL = t
		goto M
	default:
	case 2:
		goto a7
	}
	bL = t + 2
M:
	if bL-t == 2 {
		goto L
	}
	m.StepsLeft = c - 1
	Fn8249(m, t, i)
	a = m.M
	c = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dt != 0 {
		dA = dt
		goto N
	}
	hE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(t)))
	hG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dv = hE
	dw = hF
	fQ = 0
	dx = hG
a8:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dy = bM + 1
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dy) <= uint32(dz) {
		goto a9
	}
ba:
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(q))) = fR
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 3350074490880
	goto u
a2:
	if uint32(S) <= uint32(aR) {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+aR))))
	if hB == 91 {
		goto a6
	}
	goto a3
N:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(q))) = fS
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = dA
	goto u
L:
	m.StepsLeft = c - 1
	Fn8250(m, t, i)
	a = m.M
	c = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if du != 0 {
		dA = du
		goto N
	}
	kl = *(*int64)(unsafe.Add(a, uint32(t)))
	dv = ds
	dw = ds
	fQ = kl
	dx = 0
	goto a8
a7:
	bL = t + 1
	goto M
bb:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = fQ
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(q))) = dw
	goto u
a9:
	if uint32(dz) <= uint32(bM) {
		goto l
	}
	hH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+bM))))
	if hI == 93 {
		goto bb
	}
	goto ba
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = dC
	au = bN
	bO = bN
	aT = bN
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(T) < uint32(n) {
		goto bd
	}
	goto e
be:
	fT = base.I64_extend_i32_u(dU) | base.I64_extend_i32_u(dT)<<32
	goto a5
O:
	goto be
v:
	if uint32(N+2) <= uint32(n) {
		T = X
		au = aY
		bO = bS
		aT = aZ
		goto bc
	}
	dT = aY
	dU = aZ
	goto O
bf:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(T+G))))
	if hQ != 91 {
		dT = au
		dU = aT
		goto O
	}
	if uint32(n) <= uint32(T) {
		goto bg
	}
	av = T + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	dD = 0
	bP = T + 2
	if uint32(n) < uint32(bP) {
		H = av
		aw = dD
		goto P
	}
	if uint32(n) <= uint32(av) {
		goto e
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(av+G))))
	if hR != 33 {
		H = av
		aw = dD
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bP
	H = bP
	aw = 1
P:
	dE = 790
	aU = H + 1
	if uint32(n) < uint32(aU) {
		w = dE
		z = y
		goto b
	}
	if uint32(n) <= uint32(H) {
		goto e
	}
	dF = H + G
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if base.B2i32(dG != 95)&base.B2i32(25 < uint32((dG-97)&255)) != 0 {
		w = dE
		z = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aU
	if uint32(n) < uint32(H+2) {
		V = aU
		goto Q
	}
	U = aU
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(n) <= uint32(U) {
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U+G))))
	dH = 255
	dI = 0
	if base.B2i32(base.B2i32(uint32((aV-97)&dH) < 26)|base.B2i32(uint32((aV-48)&dH) < 10)|base.B2i32(aV == 95) == dI)&base.B2i32(aV != 45) == dI {
		goto bi
	}
	V = U
Q:
	dJ = 794
	W = V + 1
	if uint32(n) < uint32(W) {
		w = dJ
		z = y
		goto b
	}
	if uint32(n) <= uint32(V) {
		goto e
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(V+G))))
	if hS != 61 {
		w = dJ
		z = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	bR = 791
	if uint32(n) <= uint32(W) {
		w = bR
		z = y
		goto b
	}
	aW = V - H
	aX = W
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dK = n - aX
	ax = 0
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ax+(aX+G)))))
	dM = 255
	if base.B2i32(10 <= uint32((dL-48)&dM))&base.B2i32(25 < uint32((dL&-33-65)&dM)) != 0 {
		goto bl
	}
	dN = ax + 1
	if dK != dN {
		ax = dN
		goto bk
	}
	dO = dK
	N = n
bm:
	if dO == 0 {
		w = bR
		z = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	X = N + 1
	if uint32(n) < uint32(X) {
		goto bn
	}
	if uint32(n) <= uint32(N) {
		goto e
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(N+G))))
	if dP != 45 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	if uint32(X) < uint32(n) {
		aX = X
		goto bj
	}
	w = bR
	z = y
	goto b
bg:
	w = 792
	z = y
	goto b
bi:
	bQ = U + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bQ
	if uint32(U+2) <= uint32(n) {
		U = bQ
		goto bh
	}
	V = bQ
	goto Q
bp:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	hT = base.B2i32(aW == -1)
	dQ = n - H
	if base.B2i32(hT == 0)&base.B2i32(uint32(dQ) < uint32(aW)) != 0 {
		goto bf
	}
	if aW == -1 {
		goto bq
	}
	dR = aW
br:
	if dR != 4 {
		goto h
	}
	if G != 0 {
		goto bs
	}
	ay = 1
bt:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if hU != 117 {
		goto h
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if hV != 45 {
		goto h
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if hW != 99 {
		goto h
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	if hX != 97 {
		goto h
	}
	if au == 0 {
		goto bu
	}
	dS = 0
	if (aw|bO)&1 == dS {
		aY = au
		bS = dS
		aZ = aT
		goto v
	}
bv:
	w = 795
	z = y
	goto b
bl:
	dO = ax
	N = aX + ax
	goto bm
bn:
	w = 793
	z = y
	goto b
bo:
	if dP == 93 {
		goto bp
	}
	w = 793
	z = y
	goto b
h:
	if aw == 0 {
		aY = au
		bS = bO
		aZ = aT
		goto v
	}
	goto bv
bq:
	dR = dQ
	goto br
bs:
	ay = dF
	goto bt
bu:
	aY = N - W
	bS = aw
	aZ = W
	goto v
ai:
	dX = ar
	goto aj
ak:
	b9 = dW
	ca = 806
	goto t
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	bW = a0 + 2
	if uint32(Z) < uint32(bW) {
		az = Y
		goto R
	}
	if uint32(Z) <= uint32(Y) {
		goto m
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bV+Y<<1))))
	if ik != 33 {
		az = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bW
	az = bW
R:
	if uint32(Z) < uint32(az+1) {
		goto S
	}
	if uint32(Z) <= uint32(az) {
		goto m
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(bV+az<<1))))
	switch il - 43 {
	case 0:
		bX = u
		goto T
	default:
	case 2:
		goto bx
	}
	bX = u + 2
T:
	if bX-u == 2 {
		goto S
	}
	m.StepsLeft = c - 1
	Fn8251(m, u, j)
	a = m.M
	c = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d0 != 0 {
		d7 = d0
		goto U
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)+4))
	in = *(*int32)(unsafe.Add(a, uint32(u)))
	io = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d2 = im
	d3 = in
	fW = 0
	d4 = io
by:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d5 = bY + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(d5) <= uint32(d6) {
		goto bz
	}
bA:
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fX
	*(*int64)(unsafe.Add(a, uint32(r))) = fX
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 3350074490880
	goto q
al:
	if uint32(Z) <= uint32(a0) {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(bV+a0<<1))))
	if ij == 91 {
		goto bw
	}
	goto am
U:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fY
	*(*int64)(unsafe.Add(a, uint32(r))) = fY
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d7
	goto q
S:
	m.StepsLeft = c - 1
	Fn8252(m, u, j)
	a = m.M
	c = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d1 != 0 {
		d7 = d1
		goto U
	}
	kn = *(*int64)(unsafe.Add(a, uint32(u)))
	d2 = dZ
	d3 = dZ
	fW = kn
	d4 = 0
	goto by
bx:
	bX = u + 1
	goto T
bB:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(r))) = d3
	goto q
bz:
	if uint32(d6) <= uint32(bY) {
		goto m
	}
	ip = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(ip+bY<<1))))
	if iq == 93 {
		goto bB
	}
	goto bA
aq:
	k = 0
	ev = k
	ew = eu
	ex = k
	ey = k
	ez = k
	eA = k
	eB = k
	eC = k
	eD = k
	eE = k
	eF = k
	eG = k
	eH = k
	eI = k
	eJ = k
	eK = k
	eL = k
	eM = k
	eN = k
	eO = k
	eP = k
	eQ = k
	eR = k
	goto I
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = d9
	aB = bZ
	b0 = bZ
	a2 = bZ
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aa) < uint32(o) {
		goto bD
	}
	goto f
bE:
	fZ = base.I64_extend_i32_u(et) | base.I64_extend_i32_u(es)<<32
	goto ap
V:
	goto bE
w:
	if uint32(O+2) <= uint32(o) {
		aa = ad
		aB = a8
		b0 = b6
		a2 = a9
		goto bC
	}
	es = a8
	et = a9
	goto V
bF:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(I+aa<<1))))
	if iy != 91 {
		es = aB
		et = a2
		goto V
	}
	if uint32(o) <= uint32(aa) {
		goto bG
	}
	aC = aa + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	ea = 0
	b1 = aa + 2
	if uint32(o) < uint32(b1) {
		J = aC
		aD = ea
		goto W
	}
	if uint32(o) <= uint32(aC) {
		goto f
	}
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(I+aC<<1))))
	if iz != 33 {
		J = aC
		aD = ea
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b1
	J = b1
	aD = 1
W:
	eb = 790
	a3 = J + 1
	if uint32(o) < uint32(a3) {
		x = eb
		B = A
		goto a
	}
	if uint32(o) <= uint32(J) {
		goto f
	}
	ec = J << 1
	ed = I + ec
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if base.B2i32(ee != 95)&base.B2i32(25 < uint32((ee-97)&65535)) != 0 {
		x = eb
		B = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	if uint32(o) < uint32(J+2) {
		ab = a3
		goto X
	}
	aE = a3
	b2 = ec + (I + 2)
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(o) <= uint32(aE) {
		goto f
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	ef = 65535
	eg = 0
	if base.B2i32(base.B2i32(uint32((a4-97)&ef) < 26)|base.B2i32(uint32((a4-48)&ef) < 10)|base.B2i32(a4 == 95) == eg)&base.B2i32(a4 != 45) == eg {
		goto bI
	}
	ab = aE
X:
	ei = 794
	ac = ab + 1
	if uint32(o) < uint32(ac) {
		x = ei
		B = A
		goto a
	}
	if uint32(o) <= uint32(ab) {
		goto f
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(I+ab<<1))))
	if iA != 61 {
		x = ei
		B = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	b4 = 791
	if uint32(o) <= uint32(ac) {
		x = b4
		B = A
		goto a
	}
	a5 = ab - J
	a6 = ac
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ej = o - a6
	a7 = 0
	b5 = I + a6<<1
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	el = 65535
	if base.B2i32(10 <= uint32((ek-48)&el))&base.B2i32(25 < uint32((ek&-33-65)&el)) != 0 {
		goto bL
	}
	em = a7 + 1
	if ej != em {
		a7 = em
		b5 = b5 + 2
		goto bK
	}
	en = ej
	O = o
bM:
	if en == 0 {
		x = b4
		B = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	ad = O + 1
	if uint32(o) < uint32(ad) {
		goto bN
	}
	if uint32(o) <= uint32(O) {
		goto f
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(I+O<<1))))
	if eo != 45 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	if uint32(ad) < uint32(o) {
		a6 = ad
		goto bJ
	}
	x = b4
	B = A
	goto a
bG:
	x = 792
	B = A
	goto a
bI:
	b3 = aE + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	eh = 2
	if uint32(aE+eh) <= uint32(o) {
		aE = b3
		b2 = b2 + eh
		goto bH
	}
	ab = b3
	goto X
bP:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	iB = base.B2i32(a5 == -1)
	ep = o - J
	if base.B2i32(iB == 0)&base.B2i32(uint32(ep) < uint32(a5)) != 0 {
		goto bF
	}
	if a5 == -1 {
		goto bQ
	}
	eq = a5
bR:
	if eq != 4 {
		goto i
	}
	if I != 0 {
		goto bS
	}
	aF = 2
bT:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if iC != 117 {
		goto i
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+2)))
	if iD != 45 {
		goto i
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+4)))
	if iE != 99 {
		goto i
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+6)))
	if iF != 97 {
		goto i
	}
	if aB == 0 {
		goto bU
	}
	er = 0
	if (aD|b0)&1 == er {
		a8 = aB
		b6 = er
		a9 = a2
		goto w
	}
bV:
	x = 795
	B = A
	goto a
bL:
	en = a7
	O = a6 + a7
	goto bM
bN:
	x = 793
	B = A
	goto a
bO:
	if eo == 93 {
		goto bP
	}
	x = 793
	B = A
	goto a
i:
	if aD == 0 {
		a8 = aB
		b6 = b0
		a9 = a2
		goto w
	}
	goto bV
bQ:
	eq = ep
	goto bR
bS:
	aF = ed
	goto bT
bU:
	a8 = O - ac
	b6 = aD
	a9 = ac
	goto w
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8510592
	m.StepsLeft = c - 1
	Fn11038(m, l0, bc, b+16, 1)
	a = m.M
	c = m.StepsLeft
	iI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iJ
	ah = 0
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cm
	if bb == 60 {
		goto bW
	}
	eV = bb
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eV
	eW = 1
	if uint32(be) <= uint32(eW) {
		goto bY
	}
	eX = be
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eX
	eY = 1
	if uint32(bf) <= uint32(eY) {
		goto b0
	}
	eZ = bf
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eZ
	if ba != 2147483647 {
		goto b2
	}
	e0 = 0
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e0
	cs = b + 176
	iQ = m.G0
	d = iQ - 96
	m.G0 = d
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if 12 <= uint32(ct-1) {
		goto b4
	}
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	iU = base.I32_rem_s(e3, int32(100))
	if iU != 0 {
		goto b5
	}
	e4 = 15
b6:
	if e4&e3 != 0 {
		goto b7
	}
	e5 = 25534637
b8:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ct+e5))))
	if base.B2i32(0 < cu)&base.B2i32(cu <= e6) != 0 {
		cv = 1
		goto Y
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = af
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ak
	e7 = d + 80
	m.StepsLeft = c - 1
	iV = Fn622(m, e7, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(iV))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ak
	e8 = d - -64
	m.StepsLeft = c - 1
	iW = Fn622(m, e8, e6)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
	m.StepsLeft = c - 1
	iX = Fn1788(m, d+32, base.F64_convert_i32_s(cu), af)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iX
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e7
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d)
	a = m.M
	c = m.StepsLeft
	cv = af
Y:
	m.G0 = d + 96
	if cv == 0 {
		goto b9
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i2
	kp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ks
	i3 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b + 180
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25542424
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i3
	if bg != 0 {
		goto ca
	}
	cw = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m.StepsLeft = c - 1
	e9 = Fn5972(m, l0, i4, co, cn, cw)
	a = m.M
	c = m.StepsLeft
	if e9 == cw {
		fd = cw
		goto cb
	}
	fa = e9
	fb = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fa
	if cc&1 == 0 {
		goto cd
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(p))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kB
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	kC = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kC
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i8
Z:
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(cr)
	fd = 1
cb:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b)+340))
	je = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	jf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	P = 0
	if fd == P {
		ah = P
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 308
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jh
	cx = b + 104
	aI = b + 316
	ji = m.G0
	s = ji - 32
	m.G0 = s
	jj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jj == aH {
		goto ce
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cy
	ff = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ff
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = jl
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s + 8
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = s + 20
	fg = s + 28
	fh = s + 16
	m.StepsLeft = c - 1
	jm = Fn8287(m, l0, cx, fg, fh)
	a = m.M
	c = m.StepsLeft
	if jm == cy {
		cz = aH
		goto aa
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+56)))
	m.StepsLeft = c - 1
	fi = Fn7483(m, jp+936, l0, fg, fh)
	a = m.M
	c = m.StepsLeft
	if fi == 0 {
		cz = aH
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fi
	cz = 1
aa:
	jq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(jq))) = jr
	js = *(*int32)(unsafe.Add(a, uint32(s)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	cA = cz
ab:
	m.G0 = s + 32
	if cA != 0 {
		goto cf
	}
	fH = P
cg:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j4
	ah = fH
	goto g
bW:
	eV = 59
	goto bX
bY:
	eX = eW
	goto bZ
b0:
	eZ = eY
	goto b1
b2:
	e0 = ba
	goto b3
b4:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aG
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aj
	e1 = d + 80
	m.StepsLeft = c - 1
	iR = Fn622(m, e1, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aj
	e2 = d - -64
	m.StepsLeft = c - 1
	iS = Fn622(m, e2, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(iS))) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
	m.StepsLeft = c - 1
	iT = Fn1788(m, d+32, base.F64_convert_i32_s(ct), aG)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = iT
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e1
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d+16)
	a = m.M
	c = m.StepsLeft
	cv = 0
	goto Y
b5:
	e4 = 3
	goto b6
b7:
	e5 = 25534624
	goto b8
b9:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+340))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(iY))) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i1
	ah = 0
	goto g
ca:
	fa = 0
	fb = (cq*60 + cp) * bg
	goto cc
ch:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(p))) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kG
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	kH = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kH
	ja = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ja
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(cd)
	fc = 60
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_s(bd) * (base.I64_extend_i32_s(ce) + base.I64_extend_i32_s((ch*fc+cg)*fc+cf)*1000000000)
	goto Z
cd:
	if bd != 0 {
		goto ch
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(p))) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kw
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	kx = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kx
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i6
	goto Z
ce:
	jk = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.StepsLeft = c - 1
	fe = Fn8286(m, l0, jk)
	a = m.M
	c = m.StepsLeft
	if fe == 0 {
		cA = aH
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fe
	cA = 1
	goto ab
cf:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ju = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b + 176 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if jv != 0 {
		goto ci
	}
	fk = fj
cj:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 12884901888
	aJ = b + 160
	jz = m.G0
	h = jz - 48
	m.G0 = h
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f1 = f0 & -4294967296
	if f1 == -523986010112 {
		goto ck
	}
	if f1 != -498216206336 {
		goto cl
	}
	fn = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fn
	fo = base.I32_wrap_i64(f0)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 36
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = fp
	if fo == 0 {
		goto cm
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bi
	cB = h + 44
	m.StepsLeft = c - 1
	jC = Fn8055(m, l0, cB, h+32)
	a = m.M
	c = m.StepsLeft
	if jC == bi {
		bj = bi
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 3
	m.StepsLeft = c - 1
	jD = Fn8056(m, l0, cB, h+28)
	a = m.M
	c = m.StepsLeft
	if jD == 0 {
		bj = bi
		goto x
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = fq
	m.StepsLeft = c - 1
	cC = Fn8036(m, l0, cB, h+24)
	a = m.M
	c = m.StepsLeft
	if cC == fq {
		bj = cC
		goto x
	}
	jE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jG
	bj = cC
x:
	jH = *(*int32)(unsafe.Add(a, uint32(h)+36))
	jI = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cD = jI
	cE = bj
	cF = jH
ac:
	*(*int32)(unsafe.Add(a, uint32(cF))) = cD
	fr = cE
cn:
	m.G0 = h + 48
	if fr == 0 {
		aK = P
		goto n
	}
	fs = 1
	if fj != fs {
		goto co
	}
	fv = fs
	f3 = 0
cp:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if jL == 1 {
		goto cq
	}
	fF = 1
	if fk != 2 {
		goto cr
	}
	fG = jy ^ fF
cs:
	m.StepsLeft = c - 1
	jZ = Fn8306(m, l0, p, fv, f3, aI, jK, jJ, fG, b+32)
	a = m.M
	c = m.StepsLeft
	if jZ == 0 {
		aK = P
		goto n
	}
ct:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3))) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kN
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	kO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = kO
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = j0
	aK = 1
n:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j2
	fH = aK
	goto cg
ci:
	m.StepsLeft = c - 1
	jw = Fn7777(m, l0, b+100, b+192)
	a = m.M
	c = m.StepsLeft
	if jw == 0 {
		aK = P
		goto n
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fk = jx
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 12884901888
	fr = 1
	goto cn
cl:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fl
	m.StepsLeft = c - 1
	jA = Fn6542(m, l0, l2, h+36)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = jA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(h))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, h)
	a = m.M
	c = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fl
	if fm != 0 {
		goto cu
	}
cv:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 36
	cD = jB
	cE = 0
	cF = l0 + 12
	goto ac
cu:
	m.StepsLeft = c - 1
	Fn1062(m, fm)
	a = m.M
	c = m.StepsLeft
	goto cv
cm:
	cD = fp
	cE = 0
	cF = fn
	goto ac
co:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ft != 0 {
		goto cw
	}
	f2 = 0
cx:
	if ft != 0 {
		goto cy
	}
	fu = 2
cz:
	fv = fu
	f3 = f2
	goto cp
cw:
	f2 = kI
	goto cx
cy:
	fu = 0
	goto cz
cq:
	bk = b + 32
	cG = 0
	jM = m.G0
	e = jM - 128
	m.G0 = e
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = Q
	jN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = jN
	kJ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = kJ
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cG
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Q
	m.StepsLeft = c - 1
	jO = Fn8284(m, l0, aI, e+88, e+48)
	a = m.M
	c = m.StepsLeft
	if jO == cG {
		bl = cG
		goto y
	}
	jP = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if jP != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+88))
	jS = *(*int32)(unsafe.Add(a, uint32(e)+92))
	jT = base.I32_rem_s(ag, int32(100))
	if jT != 0 {
		goto cB
	}
	fw = 15
cC:
	if fw&ag != 0 {
		goto cD
	}
	fx = 25534708
cE:
	fy = 4
	jU = *(*int32)(unsafe.Add(a, uint32(jS<<2+fx-fy)))
	fz = ag - 1601
	fA = 400
	fB = base.I32_div_s(fz, fA)
	fC = ag - 1901
	jV = base.I32_div_s(fC, int32(-100))
	fD = ag - 1969
	fE = base.I32_div_s(fD, fy)
	cH = 31
	jW = base.I32_rem_s(fC, int32(100))
	f4 = 86400
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(jR+(ag*365+jU+fB+jV+fE)+(fz-fB*fA)>>(uint(cH)%32)+int32(uint32(jW)>>(uint(cH)%32))+(fD-fE<<2)>>(uint(cH)%32)-719051)*f4 - f4
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cL
	m.StepsLeft = c - 1
	cI = Fn8281(m, l0, aI, e+32, e+8)
	a = m.M
	c = m.StepsLeft
	if cI == 0 {
		bl = cI
		goto y
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if jX == 0 {
		goto cF
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = jY
	kL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(bk))) = kL
	bl = cI
y:
	m.G0 = e + 128
	if bl != 0 {
		goto ct
	}
	aK = P
	goto n
cF:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = jQ
	kK = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(bk))) = kK
	bl = 1
	goto y
cB:
	fw = 3
	goto cC
cD:
	fx = 25534656
	goto cE
cr:
	fG = fF
	goto cs
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d0, b, aI, d1, d2, br, s, bs, G, H, bt, bu, ai, d3, bv, bw int32
	var bx, j, t, u, by, d4, U, bz, r, aJ, bA, d5, bB, d6, d7, d8 int32
	var bC, aj, e, d9, bD, ea, ak, eb, aK, bE, bF, ec, aL, bG, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, bH, en, bI, bJ, eo, ep, eq, er int32
	var es, et, eu, al, ev, ew, bK, bL, ex, ey, ez, h, bM, eA, k, eB int32
	var o, bN, eC, bO, bP, bQ, bR, eD, am, eE, eF, bS, eG, aM, I, eH int32
	var bT, aN, eI, eJ, eK, V, eL, eM, eN, bU, eO, aO, x, eP, bV, an int32
	var eQ, eR, eS, bW, eT, aP, y, eU, bX, ao, eV, eW, eX, bY, eY, J int32
	var eZ, e0, e1, e2, bZ, e3, aQ, v, e4, b0, W, e5, e6, e7, e8, e9 int32
	var z, fa, fb, fc, fd, fe, X, A, b1, ff, fg, b2, fh, b3, fi, b4 int32
	var b5, aR, fj, b6, fk, fl, b7, b8, aS, fm, b9, fn, fo, ca, cb, Y int32
	var aT, cc, cd, fp, ce, aU, fq, aV, fr, cf, ap, cg, fs, aW, ft, aq int32
	var fu, fv, ar, aX, ch, as, aY, K, fw, aZ, L, fx, ci, cj, ck, fy int32
	var cl, cm, fz, at, fA, fB, cn, fC, co, fD, cp, fE, fF, cq, fG, cr int32
	var fH, cs, fI, fJ, ct, fK, cu, fL, cv, cw, cx, cy, cz, fM, cA, fN int32
	var fO, fP, fQ, fR, fS, au, fT, fU, cB, cC, fV, fW, fX, i, cD, fY int32
	var l, fZ, p, cE, f0, cF, cG, cH, cI, f1, av, f2, f3, cJ, f4, a0 int32
	var N, f5, cK, a1, f6, f7, f8, Z, f9, ga, gb, cL, gc, a2, B, gd int32
	var cM, aw, ge, gf, gg, cN, gh, a3, C, gi, cO, ax, gj, gk, gl, cP int32
	var gm, O, gn, gp, gq, gr, cQ, gs, a4, w, gt, cR, aa, gu, gv, gw int32
	var gx, gy, D, gz, gA, gB, gC, gD, ab, E, cS, gE, gF, cT, gG, cU int32
	var gH, cV, cW, cX, gI, gJ, cY, cZ, a5, gK, c0, gL, gM, c1, c2, ac int32
	var c3, a6, n, gN, f, c4, q, gO, g, gP, c5, gQ, ay, gR, a7, c6 int32
	var c7, gS, a8, c8, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, az, aA, P, g7, g8, g9, ha, hb, hc, hd, aB, c9, a9, he int32
	var ba, hf, da, aC, db, hg, bb, hh, aD, hi, hj, aE, bc, dc, aF, bd int32
	var Q, hk, be, R, hl, dd, de, df, hm, dg, dh, hn, aG, ho, hp, di int32
	var hq, dj, hr, dk, hs, ht, dl, hu, dm, hv, dn, hw, hx, do, hy, dp int32
	var hz, dq, hA, dr, ds, hB, hC, dt, hD, hE, hF, S, hG, hH, hI, hJ int32
	var hK, hL, hM, du, hN, d, ad, dv, hO, hP, hQ, F, hR, bf, dw, hS int32
	var T, hT, hU, dx, hV, bg, dy, hW, dz, dA, bh, dB, aH, dC, hX, dD int32
	var hY, hZ, h0, dE, h1, dF, h2, dG, bi, bj, dH, h3, h4, dI, h5, dJ int32
	var h6, dK, h7, h8, ae, h9, ia, dL, ib, dM, ic, dN, id, ie, dO, ig int32
	var dP, ih, dQ, af, dR, bk, bl, ii, dS, ij, dT, ik, dU, il, dV, dW int32
	var im, bm int32
	var ag, dX, dY, bn, bo, in, bp, dZ, ah, bq, io, ip, iq, ir, is, it int64
	var iu, iv, iw, ix int64
	var iy, iz float64
	_, _, _, _, _, _, _, _, _, _, _, _ = ez, fn, fp, fy, fz, fX, gL, hb, hm, hn, hJ, hP
	d0 = m.G0
	b = d0 - 352
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aI != 0 {
		goto aG
	}
aH:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if br == 0 {
		goto aI
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 67108863 < uint32(s) {
		goto aJ
	}
	bs = s<<6 | 4
aK:
	m.StepsLeft = c - 1
	G = Fn1061(m, bs)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto aL
	}
	im = *(*int32)(unsafe.Add(a, uint32(l3)))
	if im <= 0 {
		goto aM
	}
aN:
	bm = l2 + 204
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = bm
	m.G0 = b + 352
	m.StepsLeft = c
	return
aG:
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	m.StepsLeft = c - 1
	m.T0[d2].(func(*base.Module, int32, int32, int32, int32))(m, aI, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	bm = l2 + 204
	goto T
aJ:
	bs = -1
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	H = G + 4
	if s == 0 {
		goto U
	}
	bt = s & 7
	if bt != 0 {
		goto aO
	}
	bx = H
aP:
	if uint32((s-1)&67108863) < 7 {
		goto U
	}
	j = bx
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = 25837860
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(j+452))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j+448))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+388))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j+384))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+324))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j+320))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+260))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j+256))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+196))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j+192))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+132))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j+128))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+68))) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(j - -64))) = t
	*(*uint16)(unsafe.Add(a, uint32(j+4))) = uint16(u)
	by = j + 512
	if by != H+s<<6 {
		j = by
		goto aQ
	}
U:
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d4 <= 0 {
		goto aR
	}
	af = l2 + 204
n:
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if dR != 0 {
		goto aS
	}
aT:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	bm = af
	goto T
aO:
	bu = bt
	ai = H
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 25837860
	d3 = 2
	*(*uint16)(unsafe.Add(a, uint32(ai+4))) = uint16(d3)
	bv = ai - -64
	bw = bu - 1
	if bw != 0 {
		bu = bw
		ai = bv
		goto aU
	}
	bx = bv
	goto aP
V:
	hD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 25837860
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	m.StepsLeft = c - 1
	Fn9678(m, b+40, hE, H, dt, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25837912
	hF = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 288
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if hF <= 0 {
		goto aV
	}
	if S == 0 {
		goto W
	}
aW:
	hK = *(*int32)(unsafe.Add(a, uint32(S)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	m.StepsLeft = c - 1
	m.T0[hL].(func(*base.Module, int32))(m, S)
	a = m.M
	c = m.StepsLeft
W:
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(hM)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 25837860
	du = 0
	m.StepsLeft = c - 1
	Fn8545(m, b+136, b+288, du, 1, l3)
	a = m.M
	c = m.StepsLeft
	hN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if du < hN {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 21474836482
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	ip = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ip
	d = b + 40
	ad = 0
	dv = b + 8
	hO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25886640
	m.StepsLeft = c - 1
	hP = Fn8750(m, b+44, b+140, ad)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = -4294967296
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(ad)
	iq = *(*int64)(unsafe.Add(a, uint32(dv)))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = iq
	hQ = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = hQ
	F = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if F&17 != 0 {
		bf = ad
		goto X
	}
	if F&2 != 0 {
		bf = b + 50
		goto X
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = hR
X:
	dw = 65279
	hS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F < 0 {
		goto aY
	}
	T = F >> 5
aZ:
	if T == 0 {
		bg = dw
		goto Y
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if hT != 0 {
		goto a0
	}
	if T == 1 {
		bg = dw
		goto Y
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F&2 != 0 {
		goto a1
	}
	dx = hU
a2:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(dx)+2)))
	bg = hV - 256
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
x:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+248)))
	if hZ&4 == 0 {
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	dE = h0 - 4
	h1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = h1 - 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	if dF != 0 {
		goto y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	dG = h2 - 4
	if dG == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, dG)
	a = m.M
	c = m.StepsLeft
y:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+248)) = uint16(bi)
	bj = base.I32_extend16_s(bi)
	if bi&2 != 0 {
		goto a3
	}
	iu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+256)) = iu
	if bj < 0 {
		goto a4
	}
a5:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+332)) = h8
	iv = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(l2)+324)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(l2)+316)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(l2)+308)) = ix
o:
	ae = l2 + 240
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 25837860
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if h9&4 == 0 {
		goto z
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dL = ia - 4
	ib = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = ib - 1
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	if dM != 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dN = ic - 4
	if dN == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, dN)
	a = m.M
	c = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 25837860
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	if id&4 == 0 {
		af = ae
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dO = ie - 4
	ig = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = ig - 1
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if dP != 0 {
		af = ae
		goto n
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dQ = ih - 4
	if dQ == 25542640 {
		af = ae
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, dQ)
	a = m.M
	c = m.StepsLeft
	af = ae
	goto n
a7:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dt = hC
	goto V
aR:
	if br <= 0 {
		dt = s
		goto V
	}
	U = b + 312
	bz = b + 296
	r = 0
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(bz))) = ag
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(bz)+8)) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(U))) = ag
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = ag
	*(*uint16)(unsafe.Add(a, uint32(U)+32)) = uint16(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+292)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 25882208
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	if r != 0 {
		goto a9
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+392))
	if d7 == 0 {
		goto A
	}
	bn = *(*int64)(unsafe.Add(a, uint32(bA)))
	if uint64(bn) < 9223372036854775809 {
		bp = bn
		goto Z
	}
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(d8)
	dZ = 0 - bn
ba:
	cw = b + 288
	m.StepsLeft = c - 1
	Fn9518(m, cw, dZ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, cw)
	a = m.M
	c = m.StepsLeft
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cx != 0 {
		goto bc
	}
	cX = 5
bd:
	gI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(gI)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25837860
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cY = gJ + r*768
	cZ = 0
	m.StepsLeft = c - 1
	a5 = Fn8750(m, b+136, cY+cX<<6, cZ)
	a = m.M
	c = m.StepsLeft
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if gK&1 == cZ {
		goto aa
	}
	c0 = 0
	m.StepsLeft = c - 1
	gL = Fn8750(m, a5, cY+320, c0)
	a = m.M
	c = m.StepsLeft
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if gM&1 == c0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
aa:
	c1 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(c1)
	c2 = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c2
	ac = 0
	c3 = 1
	m.StepsLeft = c - 1
	Fn8545(m, b+40, a5, ac, c3, l3)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 25837912
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 224
	a6 = b + 204
	n = b + 288
	gN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac < gN {
		az = ac
		aA = c3
		goto B
	}
	m.StepsLeft = c - 1
	f = Fn1061(m, 368)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		goto be
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+280)) = q
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 8
	*(*uint8)(unsafe.Add(a, uint32(f)+136)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(f)+128)) = 20
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(q)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+296)) = ah
	*(*uint8)(unsafe.Add(a, uint32(f)+292)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(f))) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(f)+304)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(f)+312)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+336)) = ah
	*(*uint16)(unsafe.Add(a, uint32(f)+344)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = f + 152
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = 8637602
	gO = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+362)) = uint8(gO)
	*(*uint16)(unsafe.Add(a, uint32(f)+360)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(f)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = 25879776
	g = f + 288
	if g != n {
		goto bf
	}
bg:
	m.StepsLeft = c - 1
	Fn9548(m, l0+24, f, l3)
	a = m.M
	c = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g3 <= 0 {
		goto bh
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(f)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	m.StepsLeft = c - 1
	m.T0[g5].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = ac
	aA = g6
B:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(a6))) = 25887260
	P = *(*int32)(unsafe.Add(a, uint32(b)+208))
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g7 <= 0 {
		goto bi
	}
	if P == 0 {
		goto ab
	}
bj:
	hc = *(*int32)(unsafe.Add(a, uint32(P)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	m.StepsLeft = c - 1
	m.T0[hd].(func(*base.Module, int32))(m, P)
	a = m.M
	c = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 224
	aB = b + 40
	c9 = b + 204
	a9 = H + r<<6
	he = m.G0
	ba = he - 16
	m.G0 = ba
	hf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < hf {
		goto C
	}
	if base.B2i32(c9 == 0)&1|0 != 0 {
		goto D
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+8)))
	aC = base.I32_extend16_s(da)
	db = da & 17
	if db != 0 {
		bb = 0
		goto ac
	}
	if aC&2 != 0 {
		bb = b + 50
		goto ac
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	bb = hg
ac:
	hh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if aC < 0 {
		goto bk
	}
	aD = aC >> 5
bl:
	if aD != 0 {
		goto bm
	}
bn:
	if db != 0 {
		aE = 0
		goto ad
	}
	if aC&2 != 0 {
		aE = b + 50
		goto ad
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	aE = hj
ad:
	if aD < 2 {
		goto C
	}
	bc = 1
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dc = 1
	aF = bc + dc
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aE+bc<<(uint(dc)%32)))))
	if uint32(bd) <= 255 {
		goto bp
	}
	dg = aE + aF<<1
	dh = bd - 256
	m.StepsLeft = c - 1
	hn = Fn8749(m, a9, dg, 0, dh)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dg
	aG = dh + aF
ae:
	if aG < aD {
		bc = aG
		goto bo
	}
C:
	m.G0 = ba + 16
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25837860
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if ho&4 == 0 {
		goto E
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	di = hp - 4
	hq = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = hq - 1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj != 0 {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dk = hr - 4
	if dk == 25542640 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn1062(m, dk)
	a = m.M
	c = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if hs&4 == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dl = ht - 4
	hu = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = hu - 1
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	if dm != 0 {
		goto F
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dn = hv - 4
	if dn == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, dn)
	a = m.M
	c = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 25837860
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if hw&4 == 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	do = hx - 4
	hy = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = hy - 1
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if dp != 0 {
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dq = hz - 4
	if dq == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, dq)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 25882208
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if hA != 1 {
		goto af
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dr == 25542640 {
		goto af
	}
	m.StepsLeft = c - 1
	Fn1062(m, dr)
	a = m.M
	c = m.StepsLeft
af:
	ds = r + 1
	hB = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if ds < hB {
		r = ds
		goto a8
	}
	goto a7
Z:
	if bp == 0 {
		goto bb
	}
	dZ = bp
	goto ba
A:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25882208
	e = b + 136
	if e != l1 {
		goto bq
	}
br:
	m.StepsLeft = c - 1
	Fn9841(m, l2+96, e, l3)
	a = m.M
	c = m.StepsLeft
	bH = 5
	if bC == 0 {
		aR = bH
		goto ag
	}
	en = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < en {
		aR = bH
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bI == 0 {
		goto bs
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	m.StepsLeft = c - 1
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	if er != 0 {
		goto ah
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	m.StepsLeft = c - 1
	eu = m.T0[et].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	if eu != 0 {
		goto ah
	}
	al = bI
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(al)+72))
	m.StepsLeft = c - 1
	ew = Fn9976(m, ev, e)
	a = m.M
	c = m.StepsLeft
	if ew != 0 {
		goto bu
	}
	bK = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if bK != 0 {
		al = bK
		goto bt
	}
ah:
	bL = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	ex = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bL
ai:
	h = b + 40
	bM = 0
	eA = m.G0
	k = eA + -64
	eB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if o < bM {
		goto bv
	}
	bN = o >> 5
bw:
	switch bN - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		goto bA
	case 4:
		goto bB
	default:
	}
b:
	X = -1
p:
	A = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	b1 = 0
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ff&4 == b1 {
		goto G
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b2 = fg - 4
	fh = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fh - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b3 != 0 {
		goto G
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b4 = fi - 4
	if b4 == 25542640 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn1062(m, b4)
	a = m.M
	c = m.StepsLeft
G:
	if b1 <= A {
		goto bC
	}
	b5 = 5
bD:
	aR = b5
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25882208
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if fj != 1 {
		goto aj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b6 == 25542640 {
		goto aj
	}
	m.StepsLeft = c - 1
	Fn1062(m, b6)
	a = m.M
	c = m.StepsLeft
aj:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25837860
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b7 = fl + r*768
	b8 = 0
	m.StepsLeft = c - 1
	aS = Fn8750(m, b+136, b7+aR<<6, b8)
	a = m.M
	c = m.StepsLeft
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if fm&1 == b8 {
		goto ak
	}
	b9 = 0
	m.StepsLeft = c - 1
	fn = Fn8750(m, aS, b7+320, b9)
	a = m.M
	c = m.StepsLeft
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if fo&1 == b9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
ak:
	ca = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(ca)
	cb = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	Y = b + 40
	aT = 0
	cc = 1
	m.StepsLeft = c - 1
	Fn8545(m, Y, aS, aT, cc, l3)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cb
	cd = b + 224
	m.StepsLeft = c - 1
	fp = Fn8749(m, cd, 25884724, aT, 3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	ce = b + 204
	aU = H + r<<6
	fq = m.G0
	aV = fq - 16
	m.G0 = aV
	fr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT < fr {
		goto H
	}
	if base.B2i32(ce == 0)&1|0 != 0 {
		goto I
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+8)))
	ap = base.I32_extend16_s(cf)
	cg = cf & 17
	if cg != 0 {
		aW = 0
		goto al
	}
	if ap&2 != 0 {
		aW = b + 50
		goto al
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aW = fs
al:
	ft = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if ap < 0 {
		goto bE
	}
	aq = ap >> 5
bF:
	if aq != 0 {
		goto bG
	}
bH:
	if cg != 0 {
		ar = 0
		goto am
	}
	if ap&2 != 0 {
		ar = b + 50
		goto am
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	ar = fv
am:
	if aq < 2 {
		goto H
	}
	aX = 1
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ch = 1
	as = aX + ch
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+aX<<(uint(ch)%32)))))
	if uint32(aY) <= 255 {
		goto bJ
	}
	cl = ar + as<<1
	cm = aY - 256
	m.StepsLeft = c - 1
	fz = Fn8749(m, aU, cl, 0, cm)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cl
	at = cm + as
an:
	if at < aq {
		aX = at
		goto bI
	}
H:
	m.G0 = aV + 16
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25837860
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if fA&4 == 0 {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cn = fB - 4
	fC = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = fC - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		goto J
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cp = fD - 4
	if cp == 25542640 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn1062(m, cp)
	a = m.M
	c = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25837860
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fE&4 == 0 {
		goto K
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = fF - 4
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = fG - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cr != 0 {
		goto K
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cs = fH - 4
	if cs == 25542640 {
		goto K
	}
	m.StepsLeft = c - 1
	Fn1062(m, cs)
	a = m.M
	c = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 25837860
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if fI&4 == 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ct = fJ - 4
	fK = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = fK - 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cv = fL - 4
	if cv == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, cv)
	a = m.M
	c = m.StepsLeft
	goto a
a9:
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+392))
	if r != d5 {
		goto bK
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bB&1 == 0 {
		goto A
	}
	d6 = bB & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(d6)
	goto A
bK:
	dX = *(*int64)(unsafe.Add(a, uint32(bA+r<<3)))
	dY = dX >> 63
	bp = dX ^ dY - dY
	goto Z
bq:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if d9 == 1 {
		goto bL
	}
bM:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ak
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bo
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bo
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if eb == 1 {
		goto bN
	}
	in = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = in
ao:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ej)
	iy = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = iy
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ek
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(el)
	em = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = em
	goto br
bL:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bD != 25542640 {
		goto bO
	}
bP:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(ea)
	goto bM
bO:
	m.StepsLeft = c - 1
	Fn1062(m, bD)
	a = m.M
	c = m.StepsLeft
	goto bP
bN:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aK != 0 {
		goto bQ
	}
	aL = ak
	bG = aj
bR:
	if aL == 0 {
		goto ao
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, bG, ed, aL)
	goto ao
bQ:
	bE = 1
	m.StepsLeft = c - 1
	bF = Fn1063(m, bE, aK)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bF
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = ec
	bG = bF
	goto bR
bs:
	bJ = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	eo = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ
	goto ai
bu:
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	m.StepsLeft = c - 1
	ez = Fn8750(m, b+40, al+4, 0)
	a = m.M
	c = m.StepsLeft
	goto ai
ap:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 25905956
	A = 4
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 25905932
	A = 1
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25905920
	A = 6
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25905926
	if I == 2 {
		X = 7
		goto p
	}
	goto b
bB:
	if o&1 != 0 {
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto bS
	}
	z = e9
bT:
	if z == 25905976 {
		goto as
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if fa != 111 {
		goto g
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if fb != 116 {
		goto g
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if fc != 104 {
		goto g
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if fd != 101 {
		goto g
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	if fe == 114 {
		goto as
	}
g:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = 25905976
	goto b
bA:
	if o&1 != 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto bU
	}
	J = eY
bV:
	if J == 25905956 {
		goto ap
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if eZ != 109 {
		goto r
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	if e0 != 97 {
		goto r
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if e1 != 110 {
		goto r
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if e2 == 121 {
		goto ap
	}
r:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 25905956
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bZ&1 != 0 {
		goto s
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = base.I32_extend16_s(bZ)
	if aQ < 0 {
		goto bW
	}
	v = aQ >> 5
bX:
	if v <= 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aQ&2 != 0 {
		goto bY
	}
	b0 = e4
bZ:
	W = v>>31&v<<1 + b0
	if W == 25905966 {
		goto d
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if e5 != 122 {
		goto s
	}
	if uint32(v) < 2 {
		goto d
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	if e6 != 101 {
		goto s
	}
	if v == 2 {
		goto d
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if e7 != 114 {
		goto s
	}
	if uint32(v) < 4 {
		goto d
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+6)))
	if e8 == 111 {
		goto d
	}
s:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 25905966
	goto b
bz:
	if o&1 != 0 {
		goto L
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto b0
	}
	V = eK
b1:
	if V == 25905932 {
		goto aq
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if eL != 111 {
		goto L
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	if eM != 110 {
		goto L
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if eN == 101 {
		goto aq
	}
L:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 25905932
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bU&1 != 0 {
		goto M
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = base.I32_extend16_s(bU)
	if aO < 0 {
		goto b2
	}
	x = aO >> 5
b3:
	if x <= 0 {
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aO&2 != 0 {
		goto b4
	}
	bV = eP
b5:
	an = x>>31&x<<1 + bV
	if an == 25905940 {
		goto h
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if eQ != 116 {
		goto M
	}
	if uint32(x) < 2 {
		goto h
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(an)+2)))
	if eR != 119 {
		goto M
	}
	if x == 2 {
		goto h
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	if eS == 111 {
		goto h
	}
M:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 25905940
b6:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bW&1 != 0 {
		goto N
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = base.I32_extend16_s(bW)
	if aP < 0 {
		goto b7
	}
	y = aP >> 5
b8:
	if y <= 0 {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aP&2 != 0 {
		goto b9
	}
	bX = eU
ca:
	ao = y>>31&y<<1 + bX
	if ao == 25905948 {
		goto i
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if eV != 102 {
		goto N
	}
	if uint32(y) < 2 {
		goto i
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	if eW != 101 {
		goto N
	}
	if y == 2 {
		goto i
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+4)))
	if eX == 119 {
		goto i
	}
N:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 25905948
	goto b
by:
	if o&1 != 0 {
		goto at
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto cb
	}
	am = eD
cc:
	if am == 25905920 {
		goto ar
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if eE != 61 {
		goto at
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	if eF == 48 {
		goto ar
	}
at:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 25905920
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bS&1 != 0 {
		goto au
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = base.I32_extend16_s(bS)
	if aM < 0 {
		goto cd
	}
	I = aM >> 5
ce:
	if I <= 0 {
		goto q
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aM&2 != 0 {
		goto cf
	}
	bT = eH
cg:
	aN = I>>31&I<<1 + bT
	if aN == 25905926 {
		goto q
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if eI != 61 {
		goto au
	}
	if uint32(I) < 2 {
		goto q
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	if eJ == 49 {
		goto q
	}
au:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 25905926
	goto b
bx:
	eC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto ch
	}
	bO = eC
ci:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	if bP == 49 {
		goto cj
	}
	bQ = -1
ck:
	if bP == 48 {
		goto cl
	}
	bR = bQ
cm:
	A = bR
	goto f
bv:
	bN = eB
	goto bw
ch:
	bO = b + 46
	goto ci
cj:
	bQ = 7
	goto ck
cl:
	bR = 6
	goto cm
cb:
	am = b + 46
	goto cc
cd:
	I = eG
	goto ce
cf:
	bT = b + 46
	goto cg
b0:
	V = b + 46
	goto b1
h:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 25905940
	if x == 3 {
		X = 2
		goto p
	}
	goto b6
b2:
	x = eO
	goto b3
b4:
	bV = b + 46
	goto b5
i:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 25905948
	bY = 3
	if y != bY {
		goto b
	}
	X = bY
	goto p
b7:
	y = eT
	goto b8
b9:
	bX = b + 46
	goto ca
bU:
	J = b + 46
	goto bV
d:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 25905966
	if v != 4 {
		goto b
	}
	X = bM
	goto p
bW:
	v = e3
	goto bX
bY:
	b0 = b + 46
	goto bZ
as:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 25905976
	A = 5
	goto f
bS:
	z = b + 46
	goto bT
bC:
	b5 = A
	goto bD
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto H
bE:
	aq = ft
	goto bF
bG:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if uint32(cc) < uint32(fu) {
		goto I
	}
	goto bH
bJ:
	K = *(*int32)(unsafe.Add(a, uint32(ce+aY<<2)))
	if base.B2i32(K == 0)|base.B2i32(K == aU) != 0 {
		goto I
	}
	fw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if aZ < 0 {
		goto cn
	}
	L = aZ >> 5
co:
	if L == 0 {
		at = as
		goto an
	}
	fx = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if aZ&2 != 0 {
		goto cp
	}
	ci = fx
cq:
	cj = 0
	if cj < L {
		goto cr
	}
	ck = cj
cs:
	m.StepsLeft = c - 1
	fy = Fn8749(m, aU, ci, L>>31&L, ck)
	a = m.M
	c = m.StepsLeft
	at = as
	goto an
cn:
	L = fw
	goto co
cp:
	ci = K + 6
	goto cq
cr:
	ck = L
	goto cs
bc:
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy == 0 {
		goto ct
	}
	cA = b + 288
	fN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	m.StepsLeft = c - 1
	fP = m.T0[fO].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	c = m.StepsLeft
	if fP != 0 {
		goto av
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+16))
	m.StepsLeft = c - 1
	fS = m.T0[fR].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	c = m.StepsLeft
	if fS != 0 {
		goto av
	}
	au = cy
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(au)+72))
	m.StepsLeft = c - 1
	fU = Fn9976(m, fT, b+288)
	a = m.M
	c = m.StepsLeft
	if fU != 0 {
		goto cv
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)+68))
	if cB != 0 {
		au = cB
		goto cu
	}
av:
	cC = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	fV = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(fV)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
aw:
	i = b + 40
	cD = 0
	fY = m.G0
	l = fY + -64
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if p < cD {
		goto cw
	}
	cE = p >> 5
cx:
	switch cE - 1 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	case 3:
		goto cB
	case 4:
		goto cC
	default:
	}
c:
	ab = -1
t:
	E = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	cS = 0
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if gE&4 == cS {
		goto O
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cT = gF - 4
	gG = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = gG - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cU != 0 {
		goto O
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cV = gH - 4
	if cV == 25542640 {
		goto O
	}
	m.StepsLeft = c - 1
	Fn1062(m, cV)
	a = m.M
	c = m.StepsLeft
O:
	if cS <= E {
		goto cD
	}
	cW = 5
cE:
	cX = cW
	goto bd
ct:
	cz = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	fM = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(fM)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	goto aw
cv:
	fW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	m.StepsLeft = c - 1
	fX = Fn8750(m, b+40, au+4, 0)
	a = m.M
	c = m.StepsLeft
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 25905956
	E = 4
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25905932
	E = 1
	goto j
az:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25905920
	E = 6
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25905926
	if N == 2 {
		ab = 7
		goto t
	}
	goto c
cC:
	if p&1 != 0 {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p&2 != 0 {
		goto cF
	}
	D = gy
cG:
	if D == 25905976 {
		goto aA
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if gz != 111 {
		goto k
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if gA != 116 {
		goto k
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if gB != 104 {
		goto k
	}
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if gC != 101 {
		goto k
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	if gD == 114 {
		goto aA
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 25905976
	goto c
cB:
	if p&1 != 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p&2 != 0 {
		goto cH
	}
	O = gm
cI:
	if O == 25905956 {
		goto ax
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if gn != 109 {
		goto v
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	if gp != 97 {
		goto v
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if gq != 110 {
		goto v
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if gr == 121 {
		goto ax
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = 25905956
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cQ&1 != 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = base.I32_extend16_s(cQ)
	if a4 < 0 {
		goto cJ
	}
	w = a4 >> 5
cK:
	if w <= 0 {
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a4&2 != 0 {
		goto cL
	}
	cR = gt
cM:
	aa = w>>31&w<<1 + cR
	if aa == 25905966 {
		goto e
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if gu != 122 {
		goto w
	}
	if uint32(w) < 2 {
		goto e
	}
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if gv != 101 {
		goto w
	}
	if w == 2 {
		goto e
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if gw != 114 {
		goto w
	}
	if uint32(w) < 4 {
		goto e
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+6)))
	if gx == 111 {
		goto e
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 25905966
	goto c
cA:
	if p&1 != 0 {
		goto P
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p&2 != 0 {
		goto cN
	}
	Z = f8
cO:
	if Z == 25905932 {
		goto ay
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if f9 != 111 {
		goto P
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	if ga != 110 {
		goto P
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if gb == 101 {
		goto ay
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 25905932
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cL&1 != 0 {
		goto Q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = base.I32_extend16_s(cL)
	if a2 < 0 {
		goto cP
	}
	B = a2 >> 5
cQ:
	if B <= 0 {
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a2&2 != 0 {
		goto cR
	}
	cM = gd
cS:
	aw = B>>31&B<<1 + cM
	if aw == 25905940 {
		goto l
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if ge != 116 {
		goto Q
	}
	if uint32(B) < 2 {
		goto l
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	if gf != 119 {
		goto Q
	}
	if B == 2 {
		goto l
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+4)))
	if gg == 111 {
		goto l
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 25905940
cT:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cN&1 != 0 {
		goto R
	}
	gh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = base.I32_extend16_s(cN)
	if a3 < 0 {
		goto cU
	}
	C = a3 >> 5
cV:
	if C <= 0 {
		goto m
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a3&2 != 0 {
		goto cW
	}
	cO = gi
cX:
	ax = C>>31&C<<1 + cO
	if ax == 25905948 {
		goto m
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if gj != 102 {
		goto R
	}
	if uint32(C) < 2 {
		goto m
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+2)))
	if gk != 101 {
		goto R
	}
	if C == 2 {
		goto m
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+4)))
	if gl == 119 {
		goto m
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25905948
	goto c
cz:
	if p&1 != 0 {
		goto aB
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p&2 != 0 {
		goto cY
	}
	av = f1
cZ:
	if av == 25905920 {
		goto az
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if f2 != 61 {
		goto aB
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	if f3 == 48 {
		goto az
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 25905920
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cJ&1 != 0 {
		goto aC
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = base.I32_extend16_s(cJ)
	if a0 < 0 {
		goto c0
	}
	N = a0 >> 5
c1:
	if N <= 0 {
		goto u
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a0&2 != 0 {
		goto c2
	}
	cK = f5
c3:
	a1 = N>>31&N<<1 + cK
	if a1 == 25905926 {
		goto u
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if f6 != 61 {
		goto aC
	}
	if uint32(N) < 2 {
		goto u
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+2)))
	if f7 == 49 {
		goto u
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25905926
	goto c
cy:
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p&2 != 0 {
		goto c4
	}
	cF = f0
c5:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if cG == 49 {
		goto c6
	}
	cH = -1
c7:
	if cG == 48 {
		goto c8
	}
	cI = cH
c9:
	E = cI
	goto j
cw:
	cE = fZ
	goto cx
c4:
	cF = b + 46
	goto c5
c6:
	cH = 7
	goto c7
c8:
	cI = 6
	goto c9
cY:
	av = b + 46
	goto cZ
c0:
	N = f4
	goto c1
c2:
	cK = b + 46
	goto c3
cN:
	Z = b + 46
	goto cO
l:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 25905940
	if B == 3 {
		ab = 2
		goto t
	}
	goto cT
cP:
	B = gc
	goto cQ
cR:
	cM = b + 46
	goto cS
m:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 25905948
	cP = 3
	if C != cP {
		goto c
	}
	ab = cP
	goto t
cU:
	C = gh
	goto cV
cW:
	cO = b + 46
	goto cX
cH:
	O = b + 46
	goto cI
e:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 25905966
	if w != 4 {
		goto c
	}
	ab = cD
	goto t
cJ:
	w = gs
	goto cK
cL:
	cR = b + 46
	goto cM
aA:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 25905976
	E = 5
	goto j
cF:
	D = b + 46
	goto cG
cD:
	cW = E
	goto cE
be:
	c4 = 7
	*(*int32)(unsafe.Add(a, uint32(l3))) = c4
	az = ac
	aA = c4
	goto B
bf:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if gP == 1 {
		goto da
	}
db:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ay
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bq
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bq
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	if gR == 1 {
		goto dc
	}
	io = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = io
aD:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gY
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gZ)
	iz = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = iz
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = g0
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = g2
	goto bg
da:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if c5 != 25542640 {
		goto dd
	}
de:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(gQ)
	goto db
dd:
	m.StepsLeft = c - 1
	Fn1062(m, c5)
	a = m.M
	c = m.StepsLeft
	goto de
dc:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if a7 != 0 {
		goto df
	}
	a8 = ay
	c8 = q
dg:
	if a8 == 0 {
		goto aD
	}
	gT = *(*int32)(unsafe.Add(a, uint32(n)+48))
	base.MemoryCopy(m, c8, gT, a8)
	goto aD
df:
	c6 = 1
	m.StepsLeft = c - 1
	c7 = Fn1063(m, c6, a7)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c7
	gS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a8 = gS
	c8 = c7
	goto dg
bh:
	az = f
	aA = q
	goto B
bi:
	if P != 0 {
		g9 = *(*int32)(unsafe.Add(a, uint32(P)))
		ha = *(*int32)(unsafe.Add(a, uint32(g9)+16))
		m.StepsLeft = c - 1
		hb = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, P, b+216, l3)
		a = m.M
		c = m.StepsLeft
		goto bj
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l3))) = g8
	goto ab
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto C
bk:
	aD = hh
	goto bl
bm:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if 1 < uint32(hi) {
		goto D
	}
	goto bn
bp:
	Q = *(*int32)(unsafe.Add(a, uint32(c9+bd<<2)))
	if base.B2i32(Q == 0)|base.B2i32(Q == a9) != 0 {
		goto D
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(Q)+4)))
	if be < 0 {
		goto dh
	}
	R = be >> 5
di:
	if R == 0 {
		aG = aF
		goto ae
	}
	hl = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if be&2 != 0 {
		goto dj
	}
	dd = hl
dk:
	de = 0
	if de < R {
		goto dl
	}
	df = de
dm:
	m.StepsLeft = c - 1
	hm = Fn8749(m, a9, dd, R>>31&R, df)
	a = m.M
	c = m.StepsLeft
	aG = aF
	goto ae
dh:
	R = hk
	goto di
dj:
	dd = Q + 6
	goto dk
dl:
	df = R
	goto dm
aV:
	if S != 0 {
		hH = *(*int32)(unsafe.Add(a, uint32(S)))
		hI = *(*int32)(unsafe.Add(a, uint32(hH)+16))
		m.StepsLeft = c - 1
		hJ = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, S, b+136, l3)
		a = m.M
		c = m.StepsLeft
		goto aW
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = hG
	goto W
aX:
	ae = l2 + 204
	goto a6
a0:
	if T == 1 {
		bh = 65535
		goto aE
	}
	dy = 2
	hW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F&dy != 0 {
		goto dn
	}
	dz = hW
do:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+2)))
	if dA != 0 {
		bh = dA
		goto aE
	}
	aH = dy
	dC = 3
dp:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aH
	if T <= dC {
		goto dq
	}
	if uint32(T) <= uint32(aH) {
		goto dr
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F&2 != 0 {
		goto ds
	}
	dD = hX
dt:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1+dD))))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = hY - 256
	goto x
aY:
	T = hS
	goto aZ
a1:
	dx = b + 50
	goto a2
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bh - 256
	dB = bh - 253
	aH = dB
	dC = dB
	goto dp
dn:
	dz = b + 50
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	goto x
dr:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 65279
	goto x
ds:
	dD = b + 50
	goto dt
a3:
	if l2 == d-240 {
		goto aF
	}
	dH = bj >> 5 << 1
	if dH == 0 {
		goto aF
	}
	base.MemoryCopy(m, l2+250, b+50, dH)
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25886640
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+332)) = h3
	ir = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(l2)+324)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(d)+76))
	*(*int64)(unsafe.Add(a, uint32(l2)+316)) = is
	it = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(l2)+308)) = it
	if bj&4 == 0 {
		goto o
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dI = h4 - 4
	h5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	if dJ != 0 {
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dK = h6 - 4
	if dK == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, dK)
	a = m.M
	c = m.StepsLeft
	goto o
a4:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+252)) = h7
	goto a5
aS:
	bk = dR << 6
du:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = bk + G
	*(*int32)(unsafe.Add(a, uint32(bl-60))) = 25837860
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bl-56))))
	if ii&4 == 0 {
		goto S
	}
	dS = bl - 44
	ij = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = ij - 4
	ik = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = ik - 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dU != 0 {
		goto S
	}
	il = *(*int32)(unsafe.Add(a, uint32(dS)))
	dV = il - 4
	if dV == 25542640 {
		goto S
	}
	m.StepsLeft = c - 1
	Fn1062(m, dV)
	a = m.M
	c = m.StepsLeft
S:
	dW = bk + -64
	if dW != 0 {
		bk = dW
		goto du
	}
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto aN
}
