//go:build !arm64 && !amd64

package p30

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p29"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, sf, F, eL, sg, kW, g5, kX, eM, eN, sh, g6, g7, g8, si, kY int32
	var kZ, k0, g9, sj, ax, ha, k1, k2, eO, k3, l, c, k4, d, j, G int32
	var H, c8, ck, a2, h, a3, C, aG, k, O, aH, aI, eP, c9, s, t int32
	var D, cl, u, E, v, w, x, n, o, p, q, a4, a5, a6, a7, eQ int32
	var y, cm, cn, co, cp, cq, z, A, B, r, bs, cr, k5, eR, eS, k6 int32
	var hb, bt, k7, eT, eU, sk, k8, ay, bu, bv, ar, sl, k9, la, eV, sm int32
	var sn, so, cs, hc, hd, lb, sp, sq, sr, ss, lc, eW, ld, aJ, he, hf int32
	var st, le, su, sv, da, lf, lg, hg, hh, sw, hi, lh, li, lj, lk, sx int32
	var sy, sz, sA, eX, ll, lm, sB, hj, ct, cu, eY, J, K, as, aK, db int32
	var ln, lo, lp, lq, lr, cv, ls, lt, aL, hk, hl, sC, lu, aM, eZ, e0 int32
	var cw, e1, cx, cy, e2, dc, lv, hm, hn, lw, ho, aN, lx, ly, lz, lA int32
	var lB, lC, lD, lE, a8, a9, lF, hp, lG, lH, bw, sD, e3, cz, dd, hq int32
	var at, P, lI, sE, sF, sG, sH, de, lJ, lK, lL, hr, lM, hs, lN, ht int32
	var lO, sI, sJ, sK, sL, sM, sN, lP, lQ, lR, df, sO, sP, sQ, lS, lT int32
	var lU, aO, hu, hv, sR, lV, sS, sT, sU, sV, hw, hx, hy, hz, hA, sW int32
	var sX, sY, ba, cA, sZ, bb, dg, lW, s0, e4, lX, dh, lY, lZ, l3, l4 int32
	var l5, l6, s1, bx, s2, s3, e5, e6, e7, l7, s4, s5, di, dj, hB, e8 int32
	var dk, l8, e9, s6, l9, fa, by, bz, s7, s8, s9, ta, tb, tc, td, te int32
	var tf, tg, th, dl, dm, fb, fc, fd, hC, fe, dn, bc, ma, mb, mc, md int32
	var me, mf, mg, mh, aP, bd, mi, hD, hE, ti, be, mj, tj, mk, ff, ml int32
	var tk, bA, cB, mm, mn, tl, tm, mo, tn, to, tp, mp, tq, tr, bB, mq int32
	var fg, bf, hF, cC, mr, ts, hG, tt, ms, mt, mu, I, mv, tu, tv, mw int32
	var tw, bg, fh, fi, fj, tx, fk, hH, fl, fm, hI, fn, hJ, fo, do, mx int32
	var fp, ty, my, fq, hK, mz, dp, dq, hL, mA, mB, aQ, hM, hN, tz, mC int32
	var bh, cD, tA, bi, dr, mD, tB, fr, mE, ds, mF, mG, mH, mI, mJ, mK int32
	var tC, bC, tD, tE, fs, ft, fu, mL, tF, tG, hO, hP, mM, fv, fw, tH int32
	var mN, hQ, hR, fx, fy, hS, hT, mO, fz, hU, tI, mP, tJ, hV, hW, hX int32
	var mQ, mR, Q, mS, mT, au, mU, tK, mV, fA, fB, hY, tL, tM, fC, mW int32
	var bj, mX, bk, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, az, aA, nk, fD, hZ, nl, nm int32
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, aR, aS, nA int32
	var cE, nB, h0, nC, h1, R, h2, h3, av, nD, tN, nE, fE, fF, h4, tO int32
	var tP, fG, nF, bl, nG, bm, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, aB, aC, n3, fH int32
	var h5, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var aT, aU, oj, cF, ok, ol, tQ, tR, tS, fI, tT, tU, h6, dt, om, on int32
	var tV, tW, oo, fJ, tX, fK, op, oq, or, os, du, dv, h7, ot, ou, h8 int32
	var h9, ov, fL, fM, tY, ow, ia, ib, cG, cH, cI, cJ, ox, oy, aV, ic int32
	var id, tZ, oz, oA, oB, oC, t0, t1, oD, t2, fN, oE, oF, oG, oH, dw int32
	var dx, ie, oI, oJ, ig, ih, oK, fO, fP, t3, oL, ii, ij, cK, cL, cM int32
	var cN, oM, oN, aW, ik, il, t4, oO, oP, oQ, oR, t5, t6, t7, t8, oS int32
	var im, in, dy, oT, aD, t9, ua, oU, io, bD, oV, oW, oX, ub, fQ, oY int32
	var oZ, o0, o1, dz, dA, ip, o2, o3, iq, ir, o4, fR, fS, uc, o5, is int32
	var it, cO, cP, cQ, cR, o6, o7, aX, iu, iv, ud, o8, o9, pa, pb, ue int32
	var uf, ug, uh, ui, bE, iw, pc, fT, fU, ix, iy, pd, iz, iA, aY, pe int32
	var pf, aZ, uj, iB, pg, uk, ul, fV, iC, ph, iD, iE, iF, um, pi, un int32
	var uo, up, iG, pj, pk, uq, pl, pm, fW, pn, po, iH, pp, pq, pr, ps int32
	var pt, pu, pv, pw, px, ur, us, ut, py, pz, iI, fX, iJ, pA, pB, pC int32
	var iK, dB, fY, pD, pE, pF, pG, pH, pI, uu, uv, pJ, cS, cT, cU, iL int32
	var iM, pK, iN, iO, iP, pL, pM, iQ, iR, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, pN, uw, ux, jb int32
	var jc, jd, je, fZ, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, uy, uz, uA, pO, bF, pP, pQ int32
	var pR, dC, dD, bG, bH, f0, cV, dE, jA, pS, pT, dF, pU, jB, jC, pV int32
	var pW, a0, jD, jE, uB, pX, pY, bn, cW, uC, bo, dG, pZ, uD, f1, p0 int32
	var dH, p1, p2, p3, p4, p5, p6, uE, bI, uF, uG, f2, f3, f4, p7, uH int32
	var uI, f5, cX, bJ, f6, p8, uJ, aE, f7, jF, bK, jG, jH, p9, jI, qa int32
	var qb, qc, qd, qe, qf, jJ, qg, jK, qh, qi, qj, qk, jL, ql, f8, uK int32
	var uL, uM, qm, dI, qn, uN, uO, uP, uQ, uR, qo, cY, qp, f9, qq, jM int32
	var jN, cZ, jO, ga, dJ, qr, gb, uS, qs, gc, uT, uU, uV, jP, uW, jQ int32
	var dK, dL, dM, dN, dO, jR, uX, uY, uZ, gd, c0, qt, bL, ge, qu, u0 int32
	var aF, gf, jS, bM, jT, jU, qv, jV, qw, qx, qy, qz, qA, qB, jW, qC int32
	var jX, qD, qE, qF, qG, jY, qH, gg, u1, u2, u3, qI, dP, qJ, u4, u5 int32
	var u6, u7, u8, qK, jZ, dQ, dR, gh, bN, bO, bP, bQ, dS, u9, j0, qL int32
	var qM, va, vb, vc, gi, gj, gk, gl, gm, vd, ve, qN, qO, qP, qQ, qR int32
	var qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, gn, j1, q2, q3, q4, q5 int32
	var q6, j2, j3, q7, q8, j4, j5, j6, vf, bR, dT, L, bp, bS, bT, bU int32
	var c1, bV, dU, dV, dW, bW, dX, dY, dZ, d0, d1, c2, bX, bY, c3, bq int32
	var d2, c4, bZ, br, b0, c5, b1, b2, b3, b4, d3, d4, d5, d6, b5, b6 int32
	var d7, b7, b8, d8, d9, b9, ca, c6, cb, ea, eb, j7, q9, j8, ra, rb int32
	var ec, vg, vh, vi, rc, j9, ka, ed, kb, kc, vj, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, rd, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, gp, gq int32
	var gr, gs, gt, gu, gv, eD, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, eE, re, vk, vl, vm, rf, gN, eF, gO int32
	var kd, ke, rg, rh, gP, ri, rj, kf, rk, rl, kg, kh, gQ, gR, gS, gT int32
	var rm, rn, ro, rp, gU, vn, eG, rq, vo, vp, vq, rr, eH, rs, vr, vs int32
	var vt, rt, ru, rv, vu, vv, ki, kj, kk, kl, vw, km, kn, ko, gV, a1 int32
	var kp, gW, kq, g, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, vx, vy, rw, vz int32
	var vA, vB, vC, c7, gX, f, gY, eI, eJ, eK, gZ, rx, ry, rz, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, i, rA int32
	var kP, rB, rC, N, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, vT, vU, vV, vW, vX, vY, vZ, g0 int32
	var v0, rQ, v1, v2, cc, rR, aw, rS, rT, rU, rV, cd, rW, ce, v3, v4 int64
	var rX, v5, rY, cf, rZ, r0, v6, v7, v8, v9, wa, wb, wc, wd, we, wf int64
	var r1, cg, r2, g1, kQ, wg, r3, r4, ch, r5, g2, kR, wh, r6, r7, ci int64
	var r8, g3, kS, wi, r9, wj, sa, sb, cj, sc, g4, kT, wk, wl, wm, wn int64
	var wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, kU, kV, wB int64
	var wC, wD, wE, wF, wG, wH, wI, sd, se, wJ, wK, wL, wM, wN int64
	e = 0
	sf = m.G0
	F = sf - 160
	m.G0 = F
	if l2 == e {
		g5 = e
		goto T
	}
	eL = e
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eL))))
	if sg == 45 {
		g5 = eL
		goto T
	}
	kW = eL + 1
	if l2 != kW {
		eL = kW
		goto a8
	}
	g5 = l2
T:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	m.StepsLeft = b - 1
	Fn484(m, F+28, F, 1)
	a = m.M
	b = m.StepsLeft
	kX = 2
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+29)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+28)))
	if eN == kX {
		goto a9
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = v0
	sh = *(*int32)(unsafe.Add(a, uint32(F)+48))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = sh
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+32))
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+30)))
	si = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if si == 0 {
		goto ba
	}
	k0 = F + 28
	g9 = 0
	sj = m.G0
	ax = sj - 160
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+40)) = g9
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = 17179869184
	ha = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ha == g9 {
		goto bb
	}
	eO = 2
	k3 = ax + 128
	l = l0
	c = ax
	k4 = ha
	d = F
	j = k0
	G = eO
	H = -2147483648
	c8 = e
	ck = e
	a2 = e
	h = e
	a3 = e
	C = eO
	aG = e
	k = 4
	O = ax + 133
	aH = e
	aI = e
	eP = e
	c9 = e
	s = e
	t = e
	D = e
	cl = e
	u = e
	E = e
	v = e
	w = e
	x = e
	n = eM
	o = eN
	p = g6
	q = g7
	a4 = ax + 96 | eO
	a5 = ax + 108
	a6 = ax + 97
	a7 = k3 | eO
	eQ = e
	y = e
	cm = e
	cn = e
	co = e
	cp = e
	cq = e
	z = e
	A = e
	B = e
	r = g8
	bs = k3 | 1
	cr = e
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(eS) <= uint32(eR) {
		goto bd
	}
	hb = eR + 1
	bt = k5 + hb
	k7 = 0
	if hb == eS {
		goto be
	}
	eT = eS - hb
	eU = k7
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(eU+bt))))
	if sk == 45 {
		ay = eU
		bu = eT
		bv = bt
		ar = bt
		goto x
	}
	k8 = eU + 1
	if eT != k8 {
		eU = k8
		goto bf
	}
	ay = eT
	bu = eT
	bv = bt
	ar = bt
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if eR != 1 {
		goto bg
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if uint32((k9-65)&255) < 26 {
		goto bh
	}
	la = 0
bi:
	eV = la | k9
	switch eV&255 - 116 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	case 4:
		goto bl
	}
	sn = base.B2i32(uint32((eV-97)&255) < 26)
	if sn == 0 {
		goto bm
	}
	if uint32((eV-97)&255) < 26 {
		goto bn
	}
	cs = 2
bo:
	hc = h << 4
	hd = k
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hc == 0 {
		goto bq
	}
	lb = 16
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+12)))
	if sp != cs&255 {
		hc = hc - lb
		hd = hd + lb
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	sq = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(sq)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
a:
	if X == 0 {
		gN = S
		eF = T
		gO = U
		kd = V
		ke = W
		rg = Y
		rh = Z
		gP = aa
		ri = ab
		rj = ac
		kf = ad
		rk = ae
		rl = af
		kg = ag
		kh = ah
		gQ = ai
		gR = aj
		gS = ak
		gT = al
		rm = am
		rn = an
		ro = ao
		rp = ap
		gU = aq
		goto br
	}
	gp = S
	gq = T
	gr = U
	gs = V
	gt = W
	gu = X
	gv = Y
	eD = Z
	gw = aa
	gx = ab
	gy = ac
	gz = ad
	gA = ae
	gB = af
	gC = ag
	gD = ah
	gE = ai
	gF = aj
	gG = ak
	gH = al
	gI = am
	gJ = an
	gK = ao
	gL = ap
	gM = aq
y:
	eE = eD
	re = gu
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if vk == 0 {
		goto U
	}
	vl = *(*int32)(unsafe.Add(a, uint32(eE+8)))
	if vl == 0 {
		goto U
	}
	vm = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	m.StepsLeft = b - 1
	Fn1062(m, vm)
	a = m.M
	b = m.StepsLeft
U:
	rf = re - 1
	if rf != 0 {
		eE = eE + 16
		re = rf
		goto bs
	}
	gN = gp
	eF = gq
	gO = gr
	kd = gs
	ke = gt
	rg = gv
	rh = eD
	gP = gw
	ri = gx
	rj = gy
	kf = gz
	rk = gA
	rl = gB
	kg = gC
	kh = gD
	gQ = gE
	gR = gF
	gS = gG
	gT = gH
	rm = gI
	rn = gJ
	ro = gK
	rp = gL
	gU = gM
br:
	vn = *(*int32)(unsafe.Add(a, uint32(eF)+32))
	if vn != 0 {
		goto bt
	}
bu:
	switch rg {
	case 0, 2:
		goto V
	default:
	}
	if rj == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, rk)
	a = m.M
	b = m.StepsLeft
V:
	if ke == -2147483648 {
		goto W
	}
	switch rp & 255 {
	case 0, 2:
		goto X
	default:
	}
	if rn == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, ro)
	a = m.M
	b = m.StepsLeft
X:
	if kf != 0 {
		goto bv
	}
bw:
	if ke == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, kh)
	a = m.M
	b = m.StepsLeft
W:
	if kd == 2 {
		c7 = gN
		gX = eF
		f = gO
		gY = gQ
		eI = gR
		eJ = gS
		eK = gT
		gZ = gU
		goto z
	}
	switch ri & 255 {
	case 0, 2:
		goto A
	default:
	case 3:
		goto bx
	}
	if gP != 0 {
		goto Y
	}
A:
	ru = 0
	if base.B2i32(kd == ru)|base.B2i32(rl == ru) != 0 {
		c7 = gN
		gX = eF
		f = gO
		gY = gQ
		eI = gR
		eJ = gS
		eK = gT
		gZ = gU
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, rm)
	a = m.M
	b = m.StepsLeft
	c7 = gN
	gX = eF
	f = gO
	gY = gQ
	eI = gR
	eJ = gS
	eK = gT
	gZ = gU
z:
	m.G0 = gX + 160
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	ry = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ry == -2147483648 {
		goto by
	}
	wD = *(*int64)(unsafe.Add(a, uint32(f)+41))
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(f)+49))
	*(*int64)(unsafe.Add(a, uint32(f)+144)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+151)) = wF
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+85)))
	*(*uint16)(unsafe.Add(a, uint32(f)+132)) = uint16(vD)
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	*(*uint8)(unsafe.Add(a, uint32(f)+134)) = uint8(vE)
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(f+35))))
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	vH = *(*int32)(unsafe.Add(a, uint32(f)+36))
	vI = *(*int32)(unsafe.Add(a, uint32(f)+64))
	vJ = *(*int32)(unsafe.Add(a, uint32(f)+68))
	vK = *(*int32)(unsafe.Add(a, uint32(f)+72))
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	wG = *(*int64)(unsafe.Add(a, uint32(f)+77))
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	wH = *(*int64)(unsafe.Add(a, uint32(f)+93))
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = wH
	vN = *(*int32)(unsafe.Add(a, uint32(f)+100))
	*(*int32)(unsafe.Add(a, uint32(f)+127)) = vN
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+113)))
	*(*uint16)(unsafe.Add(a, uint32(f)+116)) = uint16(vO)
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+115)))
	*(*uint8)(unsafe.Add(a, uint32(f)+118)) = uint8(vP)
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	vR = *(*int32)(unsafe.Add(a, uint32(f)+88))
	wI = *(*int64)(unsafe.Add(a, uint32(f)+105))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	i = c7
	rA = vQ
	kP = vM | vF<<16
	rB = vG
	rC = rx
	N = f
	rD = ry
	rE = vJ
	rF = vH
	rG = vI
	rH = vK
	rI = vL
	rJ = vR
	rK = gY
	rL = eI
	rM = eJ
	rN = eK
	rO = gZ
	sd = wG
	se = wI
	rP = vS
bz:
	*(*uint16)(unsafe.Add(a, uint32(i)+5)) = uint16(kP)
	vT = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = vT
	wJ = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+100)) = wJ
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(rB)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = rF
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(rC)
	*(*int32)(unsafe.Add(a, uint32(i))) = rD
	wK = *(*int64)(unsafe.Add(a, uint32(N)+136))
	*(*int64)(unsafe.Add(a, uint32(i)+13)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(N)+144))
	*(*int64)(unsafe.Add(a, uint32(i)+21)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(N)+151))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = wM
	*(*int64)(unsafe.Add(a, uint32(i)+49)) = sd
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(rI)
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = rH
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = rE
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = rG
	vU = int32(uint32(kP) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(vU)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = rJ
	*(*uint8)(unsafe.Add(a, uint32(i)+64)) = uint8(rA)
	*(*int64)(unsafe.Add(a, uint32(i)+77)) = se
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(rP)
	*(*uint8)(unsafe.Add(a, uint32(i)+88)) = uint8(rL)
	*(*uint8)(unsafe.Add(a, uint32(i)+89)) = uint8(rK)
	*(*uint16)(unsafe.Add(a, uint32(i)+90)) = uint16(rO)
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = rM
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = rN
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+134)))
	*(*uint8)(unsafe.Add(a, uint32(i)+59)) = uint8(vV)
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(N)+132)))
	*(*uint16)(unsafe.Add(a, uint32(i)+57)) = uint16(vW)
	wN = *(*int64)(unsafe.Add(a, uint32(N)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+65)) = wN
	vX = *(*int32)(unsafe.Add(a, uint32(N)+127))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = vX
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(N)+116)))
	*(*uint16)(unsafe.Add(a, uint32(i)+85)) = uint16(vY)
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+118)))
	*(*uint8)(unsafe.Add(a, uint32(i)+87)) = uint8(vZ)
	g0 = N
B:
	m.G0 = g0 + 160
	m.StepsLeft = b
	return
a9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(eM)
	g0 = F
	goto B
ba:
	kY = 4
	rQ = 128
	kZ = 0
	i = l0
	rA = kX
	kP = kZ
	rB = 2
	rC = kY
	N = F
	rD = e
	rE = kY
	rF = e
	rG = e
	rH = e
	rI = e
	rJ = e
	rK = eM
	rL = eN
	rM = g6
	rN = g7
	rO = g8
	sd = rQ
	se = rQ
	rP = kZ
	goto bz
C:
	*(*uint16)(unsafe.Add(a, uint32(g)+57)) = uint16(gV)
	vx = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = vx
	wB = *(*int64)(unsafe.Add(a, uint32(a1)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = wB
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = kM
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kN
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(kK)
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(kL)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(kr)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = kV
	*(*int32)(unsafe.Add(a, uint32(g))) = kp
	wC = *(*int64)(unsafe.Add(a, uint32(a1)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = wC
	vy = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = vy
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ku
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(kC)
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = kJ
	*(*uint16)(unsafe.Add(a, uint32(g)+50)) = uint16(kx)
	*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(kt)
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ks)
	rw = 16
	vz = int32(uint32(gV) >> (uint(rw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g+59))) = uint8(vz)
	vA = int32(uint32(gW) >> (uint(rw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g+87))) = uint8(vA)
	*(*uint16)(unsafe.Add(a, uint32(g)+85)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = kD
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = ky
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = kB
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(kA)
	*(*uint16)(unsafe.Add(a, uint32(g)+78)) = uint16(kI)
	*(*uint8)(unsafe.Add(a, uint32(g)+77)) = uint8(kw)
	*(*uint8)(unsafe.Add(a, uint32(g)+76)) = uint8(kv)
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+62)))
	*(*uint8)(unsafe.Add(a, uint32(g)+67)) = uint8(vB)
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+60)))
	*(*uint16)(unsafe.Add(a, uint32(g)+65)) = uint16(vC)
	c7 = ko
	gX = a1
	f = kq
	gY = kE
	eI = kF
	eJ = kG
	eK = kH
	gZ = kO
	goto z
bb:
	k1 = 128
	k2 = 2
	ko = l0
	gV = g9
	a1 = ax
	kp = e
	gW = ha
	kq = F
	g = k0
	kr = k2
	ks = e
	kt = k1
	ku = e
	kv = e
	kw = k1
	kx = e
	ky = e
	kz = k2
	kA = e
	kB = e
	kC = e
	kD = e
	kE = eM
	kF = eN
	kG = g6
	kH = g7
	kI = e
	kJ = e
	kK = e
	kL = e
	kM = e
	kN = e
	kO = g8
	kV = 4
	goto C
bA:
	rv = 2
	if bT == rv {
		goto bB
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+14)))
	*(*uint8)(unsafe.Add(a, uint32(L)+62)) = uint8(vu)
	vv = int32(*(*uint16)(unsafe.Add(a, uint32(L)+12)))
	*(*uint16)(unsafe.Add(a, uint32(L)+60)) = uint16(vv)
	ki = int32(uint32(br) >> 8)
	kj = bT
	kk = c1
	kl = c3
bC:
	if bU == -2147483648 {
		goto bD
	}
	vw = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = vw
	wA = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+64)) = wA
	km = bU
	kn = c6
	kU = base.I64_extend_i32_u(c5) | base.I64_extend_i32_u(c4)<<32
bE:
	if bW == 2 {
		goto bF
	}
	ko = bR
	gV = ki
	a1 = L
	kp = km
	gW = int32(uint32(bq) >> 8)
	kq = bp
	g = bS
	kr = kn
	ks = kj
	kt = kk
	ku = bV
	kv = bW
	kw = c2
	kx = bX
	ky = bY
	kz = kl
	kA = bq
	kB = bZ
	kC = br
	kD = b0
	kE = b1
	kF = b2
	kG = b3
	kH = b4
	kI = b5
	kJ = b6
	kK = b7
	kL = b8
	kM = b9
	kN = ca
	kO = cb
	kV = kU
	goto C
j:
	rd = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j))) = rd
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(ei)
	S = ee
	T = ef
	U = eg
	V = eh
	W = rd
	X = ej
	Y = ek
	Z = el
	aa = em
	ab = en
	ac = eo
	ad = ep
	ae = eq
	af = er
	ag = es
	ah = et
	ai = eu
	aj = ev
	ak = ew
	al = ex
	am = ey
	an = ez
	ao = eA
	ap = eB
	aq = eC
	goto a
D:
	vj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if vj != 0 {
		goto bG
	}
bH:
	switch j9 {
	case 0, 2:
		ee = l
		ef = c
		eg = d
		eh = G
		ei = ed
		ej = h
		ek = C
		el = k
		em = s
		en = t
		eo = D
		ep = u
		eq = E
		er = v
		es = w
		et = x
		eu = n
		ev = o
		ew = p
		ex = q
		ey = y
		ez = z
		eA = A
		eB = B
		eC = r
		goto j
	default:
	}
	if kc == 0 {
		ee = l
		ef = c
		eg = d
		eh = G
		ei = ed
		ej = h
		ek = C
		el = k
		em = s
		en = t
		eo = D
		ep = u
		eq = E
		er = v
		es = w
		et = x
		eu = n
		ev = o
		ew = p
		ex = q
		ey = y
		ez = z
		eA = A
		eB = B
		eC = r
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, kb)
	a = m.M
	b = m.StepsLeft
	ee = l
	ef = c
	eg = d
	eh = G
	ei = ed
	ej = h
	ek = C
	el = k
	em = s
	en = t
	eo = D
	ep = u
	eq = E
	er = v
	es = w
	et = x
	eu = n
	ev = o
	ew = p
	ex = q
	ey = y
	ez = z
	eA = A
	eB = B
	eC = r
	goto j
bI:
	q9 = 2
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if ra == 0 {
		j9 = bF
		ka = j8
		ed = q9
		kb = bG
		kc = bH
		goto D
	}
	rb = ra
	ec = j8 + 8
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(ec-4))))
	if vg == 0 {
		goto Z
	}
	vh = *(*int32)(unsafe.Add(a, uint32(ec+4)))
	if vh == 0 {
		goto Z
	}
	vi = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.StepsLeft = b - 1
	Fn1062(m, vi)
	a = m.M
	b = m.StepsLeft
Z:
	rc = rb - 1
	if rc != 0 {
		rb = rc
		ec = ec + 16
		goto bJ
	}
	j9 = bF
	ka = j8
	ed = q9
	kb = bG
	kc = bH
	goto D
bd:
	k6 = 0
	ay = k6
	bu = eS
	bv = k5
	ar = k6
	goto x
be:
	ay = k7
	bu = 0
	bv = bt
	ar = bt
	goto x
E:
	goto bI
k:
	j7 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if j7 == 0 {
		goto bA
	}
	l = bR
	c = L
	k4 = j7
	d = bp
	j = bS
	G = bT
	H = bU
	c8 = c1
	ck = bV
	a2 = dU
	h = dV
	a3 = dW
	C = bW
	aG = dX
	k = dY
	O = dZ
	aH = d0
	aI = d1
	eP = c2
	c9 = bX
	s = bY
	t = c3
	D = bq
	cl = d2
	u = c4
	E = bZ
	v = br
	w = b0
	x = c5
	n = b1
	o = b2
	p = b3
	q = b4
	a4 = d3
	a5 = d4
	a6 = d5
	a7 = d6
	eQ = b5
	y = b6
	cm = d7
	cn = b7
	co = b8
	cp = d8
	cq = d9
	z = b9
	A = ca
	B = c6
	r = cb
	bs = ea
	cr = eb
	goto bc
aa:
	if j1 == -2147483648 {
		goto bK
	}
	vf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = vf
	wz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = wz
	bR = l
	dT = gn
	L = c
	bp = d
	bS = j
	bT = G
	bU = j1
	c1 = c8
	bV = ck
	dU = q2
	dV = h
	dW = q3
	bW = C
	dX = q4
	dY = k
	dZ = O
	d0 = q5
	d1 = q6
	c2 = eP
	bX = c9
	bY = s
	c3 = t
	bq = D
	d2 = j2
	c4 = j5
	bZ = E
	br = v
	b0 = w
	c5 = gn&255 | j6<<8
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	d3 = a4
	d4 = a5
	d5 = a6
	d6 = a7
	b5 = eQ
	b6 = y
	d7 = j3
	b7 = q7
	b8 = q8
	d8 = j4
	d9 = j5
	b9 = j2
	ca = j3
	c6 = j4
	cb = r
	ea = bs
	eb = j6
	goto k
ab:
	m.StepsLeft = b - 1
	Fn1062(m, q1)
	a = m.M
	b = m.StepsLeft
	gn = qN
	j1 = qO
	q2 = qP
	q3 = qQ
	q4 = qR
	q5 = qS
	q6 = qT
	j2 = qU
	j3 = qV
	q7 = qW
	q8 = qX
	j4 = qY
	j5 = qZ
	j6 = q0
	goto aa
q:
	vd = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if vd == 0 {
		goto bL
	}
	ve = *(*int32)(unsafe.Add(a, uint32(c)+148))
	qN = 2
	qO = -2147483648
	qP = gi
	qQ = gj
	qR = gk
	qS = gl
	qT = gm
	qU = cl
	qV = cm
	qW = cn
	qX = co
	qY = cp
	qZ = cq
	q0 = cr
	q1 = ve
	goto ab
r:
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u9
	wy = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = wy
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	qL = int32(uint32(j0) >> 8)
	qM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if gh != 0 {
		goto F
	}
	va = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if va == 0 {
		goto F
	}
	vb = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if vb == 0 {
		goto F
	}
	vc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	qN = j0
	qO = qM
	qP = bN
	qQ = bO
	qR = bP
	qS = bQ
	qT = dS
	qU = bQ
	qV = bP
	qW = bO
	qX = bN
	qY = dQ
	qZ = dR
	q0 = qL
	q1 = vc
	goto ab
bM:
	gd = c + 96
	c0 = c + 144
	qt = 8
	bL = jM&255 | cZ<<(uint(qt)%32)
	ge = c + 128
	qu = 0
	u0 = m.G0
	aF = u0 - 16
	m.G0 = aF
	gf = int32(uint32(bL&65280) >> (uint(qt) % 32))
	jS = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	switch bM {
	case 0:
		gg = bM
		goto bN
	case 1:
		jX = qu
		goto bO
	default:
	}
	jT = bM
	jU = qu
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qv = int32(uint32(jT) >> 1)
	jV = qv + jU
	qw = jS + jV<<4
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(qw))))
	if qx != bL&255 {
		qz = bL
		qA = qx
		goto ac
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+1)))
	if gf != qy {
		qz = gf
		qA = qy
		goto ac
	}
	jW = jV
bQ:
	qC = jT - qv
	if 1 < uint32(qC) {
		jT = qC
		jU = jW
		goto bP
	}
	jX = jW
bO:
	qD = jS + jX<<4
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD))))
	if qE == bL&255 {
		goto bR
	}
	qG = bL
	jY = qE
bS:
	qH = qG & 255
	if jY == qH {
		goto ad
	}
	gg = jX + base.B2i32(uint32(jY) < uint32(qH))
bN:
	u1 = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = u1
	ws = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = ws
	u2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if u2 == bM {
		goto bT
	}
	qI = jS
bU:
	dP = qI + gg<<4
	if uint32(bM) <= uint32(gg) {
		goto ae
	}
	qJ = (bM - gg) << 4
	if qJ == 0 {
		goto ae
	}
	base.MemoryCopy(m, dP+16, dP, qJ)
ae:
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(bL)
	wt = *(*int64)(unsafe.Add(a, uint32(aF)+2))
	*(*int64)(unsafe.Add(a, uint32(dP)+2)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(dP)+8)) = wu
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = bM + 1
	u4 = 2
	*(*uint8)(unsafe.Add(a, uint32(gd)+4)) = uint8(u4)
bV:
	m.G0 = aF + 16
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if u6 != 1 {
		goto af
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if u7 == 0 {
		goto af
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1062(m, u8)
	a = m.M
	b = m.StepsLeft
af:
	qK = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bF != 2 {
		dQ = bF
		dR = jZ
		gh = qK
		bN = dC
		bO = dD
		bP = bG
		bQ = bH
		dS = cZ
		goto r
	}
	if jZ == 0 {
		gi = dC
		gj = dD
		gk = bG
		gl = bH
		gm = cZ
		goto q
	}
	dQ = bF
	dR = jZ
	gh = qK
	bN = dC
	bO = dD
	bP = bG
	bQ = bH
	dS = cZ
	goto r
ag:
	if base.B2i32(jQ != 2)|jR != 0 {
		dQ = jQ
		dR = jR
		gh = 0
		bN = dK
		bO = dL
		bP = dM
		bQ = dN
		dS = dO
		goto r
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if uX == 0 {
		gi = dK
		gj = dL
		gk = dM
		gl = dN
		gm = dO
		goto q
	}
	uY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if uY == 0 {
		gi = dK
		gj = dL
		gk = dM
		gl = dN
		gm = dO
		goto q
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn1062(m, uZ)
	a = m.M
	b = m.StepsLeft
	gi = dK
	gj = dL
	gk = dM
	gl = dN
	gm = dO
	goto q
ah:
	f0 = pO
	cV = pP
	dE = pQ
	jA = pR
	pS = 128
	pT = 0
	dF = aI
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = cV - 1
	jB = pS
	jC = pT
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = jB & 255
	if pV != 128 {
		goto bY
	}
	if cV != 2 {
		jP = dF
		goto G
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	qp = 0
	if base.B2i32(cY < qp)|base.B2i32(cY == qp) != 0 {
		jP = dF
		goto G
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(f0)+1)))
	qq = 255
	if base.B2i32(f9 <= 0)|base.B2i32(25 < uint32((cY&95-65)&qq))|base.B2i32(9 < uint32((f9-48)&qq)) != 0 {
		jP = f9
		goto G
	}
	jM = int32(uint32((cY+63)&(-38-cY))>>2)&32 | cY
	jN = jC
	cZ = f9
bZ:
	if uint32(cV) < uint32(dE) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(d))) = jA
	if jN&1 != 0 {
		goto bM
	}
b1:
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if uT == 0 {
		goto E
	}
	uU = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if uU == 0 {
		goto E
	}
	uV = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn1062(m, uV)
	a = m.M
	b = m.StepsLeft
	goto E
s:
	*(*int64)(unsafe.Add(a, uint32(c)+129)) = 128
	uA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(uA)
	pO = ar
	bF = 2
	pP = ay
	pQ = bu
	pR = bv
	dC = a2
	dD = a3
	bG = aG
	bH = aH
	goto ah
b2:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(uy)
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(uz)
	bR = l
	dT = iI
	L = c
	bp = d
	bS = j
	bT = dB
	bU = H
	c1 = fY
	bV = iI&255 | pA<<8
	dU = pD
	dV = h
	dW = pE
	bW = C
	dX = pF
	dY = k
	dZ = O
	d0 = pG
	d1 = pH
	c2 = eP
	bX = pI
	bY = pC
	c3 = iJ
	bq = D
	d2 = cl
	c4 = u
	bZ = E
	br = fX
	b0 = pB
	c5 = x
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	d3 = a4
	d4 = a5
	d5 = a6
	d6 = a7
	b5 = eQ
	b6 = iK
	d7 = cm
	b7 = cn
	b8 = co
	d8 = cp
	d9 = cq
	b9 = z
	ca = A
	c6 = B
	cb = r
	ea = bs
	eb = cr
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = -2147483648
	*(*uint8)(unsafe.Add(a, uint32(fZ)+4)) = uint8(jc)
	S = jb
	T = jd
	U = je
	V = 2
	W = jf
	X = jg
	Y = jh
	Z = ji
	aa = jj
	ab = jk
	ac = jl
	ad = jm
	ae = jn
	af = jo
	ag = jp
	ah = jq
	ai = jr
	aj = js
	ak = jt
	al = ju
	am = jv
	an = jw
	ao = jx
	ap = jy
	aq = jz
	goto a
b3:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+122)))
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(uw)
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(ux)
	if dB != 2 {
		goto b2
	}
	jb = l
	jc = fY
	jd = c
	je = d
	fZ = j
	jf = H
	jg = h
	jh = C
	ji = k
	jj = s
	jk = t
	jl = D
	jm = u
	jn = E
	jo = v
	jp = w
	jq = x
	jr = n
	js = o
	jt = p
	ju = q
	jv = y
	jw = z
	jx = A
	jy = B
	jz = r
	goto H
ai:
	pN = 0
	if base.B2i32(pM == pN)|base.B2i32(pK == pN) != 0 {
		jb = iL
		jc = iM
		jd = iN
		je = iO
		fZ = iP
		jf = iQ
		jg = iR
		jh = iS
		ji = iT
		jj = iU
		jk = iV
		jl = iW
		jm = iX
		jn = iY
		jo = iZ
		jp = i0
		jq = i1
		jr = i2
		js = i3
		jt = i4
		ju = i5
		jv = i6
		jw = i7
		jx = i8
		jy = i9
		jz = ja
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, pL)
	a = m.M
	b = m.StepsLeft
	jb = iL
	jc = iM
	jd = iN
	je = iO
	fZ = iP
	jf = iQ
	jg = iR
	jh = iS
	ji = iT
	jj = iU
	jk = iV
	jl = iW
	jm = iX
	jn = iY
	jo = iZ
	jp = i0
	jq = i1
	jr = i2
	js = i3
	jt = i4
	ju = i5
	jv = i6
	jw = i7
	jx = i8
	jy = i9
	jz = ja
	goto H
i:
	iL = l
	iM = 2
	pK = cS
	iN = c
	iO = d
	iP = j
	pL = cT
	pM = cU
	iQ = H
	iR = h
	iS = C
	iT = k
	iU = s
	iV = t
	iW = D
	iX = u
	iY = E
	iZ = v
	i0 = w
	i1 = x
	i2 = n
	i3 = o
	i4 = p
	i5 = q
	i6 = y
	i7 = z
	i8 = A
	i9 = B
	ja = r
	goto ai
aj:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(uu)
	uv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(uv)
	if dB&1 != 0 {
		goto b4
	}
	pJ = base.B2i32(fY&255 == 128)
b5:
	if base.B2i32(pJ != 1)|base.B2i32(iJ&255 != 2) != 0 {
		goto b3
	}
	cS = fX
	cT = iK
	cU = dB
	goto i
ak:
	ur = *(*int32)(unsafe.Add(a, uint32(c)+136))
	sb = 144680345676153346
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = sb
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = sb
	us = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(us)
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(ut)
	py = 2
	pz = 33686018
	iI = py
	fX = ur
	iJ = py
	pA = 131586
	pB = pz
	pC = pz
	iK = pp
	dB = pq
	fY = pr
	pD = ps
	pE = pt
	pF = pu
	pG = pv
	pH = pw
	pI = px
	goto aj
bl:
	if C != 2 {
		goto b6
	}
	tW = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(tW)
	oo = c + 128
	fJ = c + 80
	tX = m.G0
	fK = tX - 16
	op = *(*int32)(unsafe.Add(a, uint32(d)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	or = *(*int32)(unsafe.Add(a, uint32(d)))
	os = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if os == 0 {
		goto b7
	}
	du = op
	dv = oq
	h7 = or
	ot = os
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dv) <= uint32(du) {
		goto b9
	}
	h8 = du + 1
	h9 = h7 + h8
	ov = 0
	if dv == h8 {
		goto ca
	}
	fL = dv - h8
	fM = ov
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(fM+h9))))
	if tY == 45 {
		ia = fL
		ib = fM
		goto al
	}
	ow = fM + 1
	if fL != ow {
		fM = ow
		goto cb
	}
	ia = fL
	ib = fL
al:
	cG = ia
	cH = ib
	cI = h9
	cJ = h9
cc:
	r1 = 640
	if uint32(du-9) < 4294967288 {
		kQ = r1
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = 0
	ox = du - 1
	oy = 0
	aV = oy
	ic = oy
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*int8)(unsafe.Add(a, uint32(aV+ot))))
	if id != 0 {
		goto cd
	}
	tZ = 0
	*(*uint8)(unsafe.Add(a, uint32(fK+8+aV))) = uint8(tZ)
	if aV == ox {
		goto an
	}
	oz = 1
	aV = aV + oz
	ic = oz
	goto am
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+97)) = 128
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(hK)
	if base.B2i32(ar == hK)|base.B2i32(6 < uint32(ay-2)) == hK {
		goto ce
	}
cf:
	mP = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(mP)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
bk:
	if G != 2 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(c)+129)) = 128
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(eX)
	if ar == eX {
		goto ci
	}
	lm = 0
	sB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hj = ar
	ct = ay
	cu = bu
	eY = bv
	J = eX
	K = sB
	as = lm
	aK = 128
	db = ck
	ln = a2
	lo = a3
	lp = aG
	lq = aH
	lr = aI
	cv = lm
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ct-9) < 4294967290 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	ls = ct - 1
	lt = 0
	aL = lt
	hk = lt
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*int8)(unsafe.Add(a, uint32(hj+aL))))
	if hl != 0 {
		goto ck
	}
	sC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+96+aL))) = uint8(sC)
	if ls == aL {
		goto l
	}
	lu = 1
	aL = aL + lu
	hk = lu
	goto ao
bj:
	if H != -2147483648 {
		goto cl
	}
	ss = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ss
	v1 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = v1
	if ar == 0 {
		goto cm
	}
	if ay&2147483646 != 2 {
		goto s
	}
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(eW)
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(eW)
	ld = ay - 1
	aJ = eW
	he = eW
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*int8)(unsafe.Add(a, uint32(ar+aJ))))
	if hf != 0 {
		goto cn
	}
	st = 0
	*(*uint8)(unsafe.Add(a, uint32(c+96+aJ))) = uint8(st)
	if ld == aJ {
		goto s
	}
	le = 1
	aJ = aJ + le
	he = le
	goto ap
co:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	sm = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(sm)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
bg:
	if eR != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	sl = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(sl)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
bh:
	la = 32
	goto bi
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	so = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(so)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
bn:
	cs = eV
	goto bo
cl:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	sr = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(sr)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
cm:
	*(*int64)(unsafe.Add(a, uint32(c)+129)) = 128
	lc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(lc)
	jQ = 2
	dK = a2
	dL = a3
	dM = aG
	dN = aH
	dO = aI
	jR = lc
	goto ag
cp:
	su = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+98)))
	da = su | sv<<16
	lf = da | 538976288
	if (da+2139062143)&(-522133280-lf|(lf+84215045))&-2139062144|base.B2i32(int32(uint32((da+63)&(218-da))>>2)&32|da&255 == 128) != 0 {
		goto s
	}
	lg = 2
	m.StepsLeft = b - 1
	Fn484(m, c+96, d, lg)
	a = m.M
	b = m.StepsLeft
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if hh != lg {
		goto cq
	}
	j9 = 2
	ka = 4
	ed = hg
	kb = aG
	kc = aH
	goto D
cn:
	if (he|base.B2i32(hf < 0))&1 != 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(c+96+aJ))) = uint8(hf)
	if ld == aJ {
		goto cp
	}
	aJ = aJ + 1
	he = 0
	goto ap
cq:
	v2 = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = v2
	sw = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = sw
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(hi)
	*(*int64)(unsafe.Add(a, uint32(c)+129)) = 128
	lh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	li = *(*int32)(unsafe.Add(a, uint32(c)+100))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	lk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lk != hi {
		sx = *(*int32)(unsafe.Add(a, uint32(d)))
		sy = *(*int32)(unsafe.Add(a, uint32(d)+12))
		sz = *(*int32)(unsafe.Add(a, uint32(d)+4))
		pO = lk
		bF = hh
		pP = sy
		pQ = sz
		pR = sx
		dC = hg
		dD = lj
		bG = li
		bH = lh
		goto ah
	}
	dQ = hh
	dR = hi
	gh = 0
	bN = hg
	bO = lj
	bP = li
	bQ = lh
	dS = aI
	goto r
ch:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	sA = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(sA)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
ci:
	ll = 0
	pp = eX
	pq = ll
	pr = 128
	ps = a2
	pt = a3
	pu = aG
	pv = aH
	pw = aI
	px = ll
	goto ak
J:
	if uint32(cu) <= uint32(ct) {
		goto cr
	}
	hJ = ct + 1
	fo = cu - hJ
	do = hJ + eY
	mx = 0
	if hJ == cu {
		fq = mx
		goto aq
	}
	fp = mx
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(do+fp))))
	if ty == 45 {
		fq = fp
		goto aq
	}
	my = fp + 1
	if fo != my {
		fp = my
		goto cs
	}
	fq = fo
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	hj = do
	ct = fq
	cu = fo
	eY = do
	J = fk
	K = hH
	as = fl
	aK = fm
	db = hI
	ln = cx
	lo = aM
	lp = cw
	lq = dc
	lr = cy
	cv = fn
	goto cj
ar:
	fg = base.I32_wrap_i64(rT)
	bf = base.I32_wrap_i64(aw)
	if dc != 0 {
		goto ct
	}
	if aK&255 == 128 {
		goto cu
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto cv
	}
	if I == 0 {
		goto cw
	}
	*(*uint16)(unsafe.Add(a, uint32(I)+8)) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(I)+11)) = fg
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(I)+3)) = J
	*(*uint16)(unsafe.Add(a, uint32(I)+1)) = uint16(cv)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aK)
	tv = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(I+10))) = uint8(tv)
	mw = 2
cx:
	fh = I
	fi = mw
	fj = 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = fh
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(fj)
	*(*uint16)(unsafe.Add(a, uint32(c)+129)) = uint16(bf)
	tx = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+131)) = uint8(tx)
	fk = fh
	hH = fi
	fl = fj
	fm = base.I32_wrap_i64(aw)
	hI = mq
	fn = base.I32_wrap_i64(rU)
	goto J
K:
	bc = hC + fe<<3
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if ma != e2&255 {
		aP = ma
		bd = e2
		goto e
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	if mb != cy&255 {
		aP = mb
		bd = cy
		goto e
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if mc != cx&255 {
		aP = mc
		bd = cx
		goto e
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+3)))
	if md != e1&255 {
		aP = md
		bd = e1
		goto e
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if me != cw&255 {
		aP = me
		bd = cw
		goto e
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+5)))
	if mf != e0&255 {
		aP = mf
		bd = e0
		goto e
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+6)))
	if mg != eZ&255 {
		aP = mg
		bd = eZ
		goto e
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+7)))
	if aM == mh {
		fk = J
		hH = K
		fl = as
		fm = aK
		hI = dn
		fn = cv
		goto J
	}
	aP = mh
	bd = aM
e:
	mi = bd & 255
	if aP == mi {
		fk = J
		hH = K
		fl = as
		fm = aK
		hI = dn
		fn = cv
		goto J
	}
	hD = fe + base.B2i32(uint32(aP) < uint32(mi))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hD
	if dc != 0 {
		goto cy
	}
	hE = base.B2i32(aK&255 != 128)
cz:
	if uint32(hD) <= uint32(hE) {
		bB = hD
		mq = dn
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hE
	rX = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = base.I64_extend_i32_u(c+144) | rX
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_u(c+80) | rX
	ti = m.G0
	be = ti - 32
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 8623441
	mj = 1
	*(*uint16)(unsafe.Add(a, uint32(be)+28)) = uint16(mj)
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = 22688996
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = be + 12
	tj = m.G0
	mk = 16
	ff = tj - mk
	m.G0 = ff
	ml = be + 20
	v5 = *(*int64)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = ml
	*(*int64)(unsafe.Add(a, uint32(ff)+4)) = v5
	tk = m.G0
	bA = tk - mk
	m.G0 = bA
	cB = ff + 4
	mm = *(*int32)(unsafe.Add(a, uint32(cB)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	if mn&mj != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cB
	tp = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(mp)+8)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(mp)+9)))
	m.StepsLeft = b - 1
	Fn535(m, bA, 25335264, tp, tq, tr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+145)) = 128
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(sD)
	rV = 144680345676153346
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = rV
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = rV
	e3 = hj
	cz = ct
	dd = cu
	hq = eY
	at = db
	P = 128
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz == 2 {
		goto cC
	}
	if P&255 != 128 {
		goto cD
	}
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(sS)
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(sT)
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+129)))
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+131)))
	hw = sU | sV<<16
	hx = *(*int32)(unsafe.Add(a, uint32(c)+140))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if sW == 0 {
		dl = hA
		dm = hz
		fb = hw
		fc = hy
		fd = hx
		goto L
	}
	sX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if sX == 0 {
		dl = hA
		dm = hz
		fb = hw
		fc = hy
		fd = hx
		goto L
	}
	sY = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn1062(m, sY)
	a = m.M
	b = m.StepsLeft
	dl = hA
	dm = hz
	fb = hw
	fc = hy
	fd = hx
L:
	if dm&255 == 4 {
		iL = l
		iM = dl
		pK = bw
		iN = c
		iO = d
		iP = j
		pL = J
		pM = as
		iQ = H
		iR = h
		iS = C
		iT = k
		iU = s
		iV = t
		iW = D
		iX = u
		iY = E
		iZ = v
		i0 = w
		i1 = x
		i2 = n
		i3 = o
		i4 = p
		i5 = q
		i6 = y
		i7 = z
		i8 = A
		i9 = B
		ja = r
		goto ai
	}
	iI = dl
	fX = bw
	iJ = dm
	pA = fb
	pB = fc
	pC = fd
	iK = J
	dB = as
	fY = aK
	pD = ln
	pE = lo
	pF = lp
	pG = lq
	pH = lr
	pI = cv
	goto aj
cE:
	cc = *(*int64)(unsafe.Add(a, uint32(c)+96))
	rR = cc | 2314885530818453536
	if (cc+9187201950435737471)&(cc+5063812098665367110|(-5787213827046133841-cc))&(-2242545357980376864-rR|(rR+361700864190383365))&-9187201950435737472 != 0 {
		goto l
	}
	aw = int64(uint64((cc+4557430888798830399)&(-2676586395008836902-cc))>>2)&2314885530818453536 | cc
	if aw&255 == 128 {
		goto l
	}
	rS = int64(uint64(aw) >> 56)
	aM = base.I32_wrap_i64(rS)
	eZ = base.I32_wrap_i64(int64(uint64(aw) >> 48))
	e0 = base.I32_wrap_i64(int64(uint64(aw) >> 40))
	cw = base.I32_wrap_i64(int64(uint64(aw) >> 32))
	rT = int64(uint64(aw) >> 24)
	e1 = base.I32_wrap_i64(rT)
	cx = base.I32_wrap_i64(int64(uint64(aw) >> 16))
	rU = int64(uint64(aw) >> 8)
	cy = base.I32_wrap_i64(rU)
	e2 = base.I32_wrap_i64(aw)
	dc = as & 1
	if dc == 0 {
		goto cF
	}
	lv = 0
	switch K {
	case 0:
		goto at
	case 1:
		hC = J
		fe = lv
		dn = db
		goto K
	default:
	}
	hm = K
	hn = lv
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = int32(uint32(hm) >> 1)
	ho = lw + hn
	aN = J + ho<<3
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if lx != e2&255 {
		a8 = e2
		a9 = lx
		goto b
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if ly != cy&255 {
		a8 = cy
		a9 = ly
		goto b
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	if lz != cx&255 {
		a8 = cx
		a9 = lz
		goto b
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	if lA != e1&255 {
		a8 = e1
		a9 = lA
		goto b
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if lB != cw&255 {
		a8 = cw
		a9 = lB
		goto b
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+5)))
	if lC != e0&255 {
		a8 = e0
		a9 = lC
		goto b
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	if lD != eZ&255 {
		a8 = eZ
		a9 = lD
		goto b
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+7)))
	if aM != lE {
		a8 = aM
		a9 = lE
		goto b
	}
	hp = ho
cH:
	lG = hm - lw
	if 1 < uint32(lG) {
		hm = lG
		hn = hp
		goto cG
	}
	hC = J
	fe = hp
	dn = aN
	goto K
ck:
	if (hk|base.B2i32(hl < 0))&1 != 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(c+96+aL))) = uint8(hl)
	if ls == aL {
		goto cE
	}
	aL = aL + 1
	hk = 0
	goto ao
at:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lH
	bB = lH
	mq = db
	goto ar
cF:
	if aK&255 == 128 {
		goto at
	}
	hC = bs
	fe = 0
	dn = db
	goto K
b:
	if uint32(a8&255) < uint32(a9) {
		goto cI
	}
	lF = ho
cJ:
	hp = lF
	goto cH
cI:
	lF = hn
	goto cJ
f:
	m.StepsLeft = b - 1
	Fn482(m, c+96, c+128, bz&255|by<<8, c+144)
	a = m.M
	b = m.StepsLeft
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if s7 != 1 {
		goto au
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if s8 == 0 {
		goto au
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1062(m, s9)
	a = m.M
	b = m.StepsLeft
au:
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ta)
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(tb)
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+129)))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(c)+131)))
	te = *(*int32)(unsafe.Add(a, uint32(c)+140))
	tf = *(*int32)(unsafe.Add(a, uint32(c)+136))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	dl = th
	dm = tg
	fb = tc | td<<16
	fc = tf
	fd = te
	goto L
cK:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(d))) = hq
	by = di
	bz = dj
	goto f
t:
	if uint32(cz) < uint32(dd) {
		goto cL
	}
	goto cK
cC:
	lI = P & 255
	if lI != 128 {
		goto cM
	}
cN:
	de = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	lJ = 0
	if base.B2i32(de < lJ)|base.B2i32(de == lJ) != 0 {
		goto av
	}
	lK = 95
	lL = 65
	hr = 255
	lM = 25
	hs = int32(*(*int8)(unsafe.Add(a, uint32(e3)+1)))
	if base.B2i32(uint32(lM) < uint32((de&lK-lL)&hr))&base.B2i32(10 <= uint32((de-48)&hr))|base.B2i32(hs <= 0)|base.B2i32(uint32(lM) < uint32((hs&lK-lL)&hr)) != 0 {
		goto av
	}
	lN = 8
	ht = hs<<(uint(lN)%32) | de
	lO = int32(uint32((ht+16191)&(-9510-ht))>>2)&8224 | ht
	di = int32(uint32(lO&65280) >> (uint(lN) % 32))
	dj = lO
	goto t
cM:
	m.StepsLeft = b - 1
	Fn482(m, c+96, c+128, at<<8|lI, c+144)
	a = m.M
	b = m.StepsLeft
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if sE != 1 {
		goto aw
	}
	sF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if sF == 0 {
		goto aw
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1062(m, sG)
	a = m.M
	b = m.StepsLeft
aw:
	*(*int64)(unsafe.Add(a, uint32(c)+145)) = 128
	sH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(sH)
	goto cN
av:
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if sI == 0 {
		goto ax
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if sJ == 0 {
		goto ax
	}
	sK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn1062(m, sK)
	a = m.M
	b = m.StepsLeft
ax:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	switch sL - 1 {
	case 0:
		goto cO
	default:
		cS = bw
		cT = J
		cU = as
		goto i
	case 2:
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if lP == 0 {
		cS = bw
		cT = J
		cU = as
		goto i
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	lR = lP
	df = lQ + 8
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(df-4))))
	if sO == 0 {
		goto ay
	}
	sP = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if sP == 0 {
		goto ay
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(df)))
	m.StepsLeft = b - 1
	Fn1062(m, sQ)
	a = m.M
	b = m.StepsLeft
ay:
	lS = lR - 1
	if lS != 0 {
		lR = lS
		df = df + 16
		goto cP
	}
	m.StepsLeft = b - 1
	Fn1062(m, lQ)
	a = m.M
	b = m.StepsLeft
	cS = bw
	cT = J
	cU = as
	goto i
cO:
	sM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if sM == 0 {
		cS = bw
		cT = J
		cU = as
		goto i
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn1062(m, sN)
	a = m.M
	b = m.StepsLeft
	cS = bw
	cT = J
	cU = as
	goto i
cQ:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ce
	ba = c + 144
	cA = c + 80
	sZ = m.G0
	bb = sZ - 16
	m.G0 = bb
	dg = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if s0&1 != 0 {
		goto cR
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	if l6 != 128 {
		goto cS
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+7)))
	s3 = *(*int32)(unsafe.Add(a, uint32(cA)+3))
	e5 = s3
	e6 = s2
	e7 = 0
M:
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = e5
	l7 = c + 145
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	*(*uint16)(unsafe.Add(a, uint32(l7))) = uint16(s4)
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l7)+2)) = uint8(s5)
	m.G0 = bb + 16
	di = at
	dj = P
	goto t
cD:
	if uint32(cz-9) < 4294967289 {
		by = at
		bz = P
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	lT = cz - 1
	lU = 0
	aO = lU
	hu = lU
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(e3+aO))))
	if hv != 0 {
		goto cT
	}
	sR = 0
	*(*uint8)(unsafe.Add(a, uint32(c+96+aO))) = uint8(sR)
	if aO == lT {
		by = at
		bz = P
		goto f
	}
	lV = 1
	aO = aO + lV
	hu = lV
	goto az
cU:
	cd = *(*int64)(unsafe.Add(a, uint32(c)+96))
	rW = cd | 2314885530818453536
	if (cd+9187201950435737471)&(cd+5063812098665367110|(-5787213827046133841-cd))&(-2242545357980376864-rW|(rW+361700864190383365))&-9187201950435737472 != 0 {
		by = at
		bz = P
		goto f
	}
	ce = int64(uint64((cd+4557430888798830399)&(-2676586395008836902-cd))>>2)&2314885530818453536 | cd
	if ce&255 == 128 {
		by = at
		bz = P
		goto f
	}
	if base.B2i32((int64(uint64(ce)>>48)|int64(uint64(ce)>>40)|int64(uint64(ce)>>32))&255 == 0)&base.B2i32(ce&-72057589742960641 == 1702195828) != 0 {
		di = at
		dj = P
		goto t
	}
	switch base.I32_wrap_i64(ce)&255 - 128 {
	case 0:
		di = at
		dj = P
		goto t
	case 1:
		by = at
		bz = P
		goto f
	default:
		goto cQ
	}
cV:
	goto cU
cT:
	if (hu|base.B2i32(hv < 0))&1 != 0 {
		by = at
		bz = P
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c+96+aO))) = uint8(hv)
	if aO == lT {
		goto cV
	}
	aO = aO + 1
	hu = 0
	goto az
cW:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn191(m, 1, l3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = lW
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = dg
	m.StepsLeft = b - 1
	Fn479(m, bb+4)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	v3 = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(e4+dg<<3))) = v3
	lX = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dh = dg + 1
	if uint32(dh) < uint32(lX) {
		goto cY
	}
	l5 = e4
cZ:
	e5 = l5
	e6 = dh
	e7 = 1
	goto M
cY:
	if dh == 0 {
		goto c0
	}
	lZ = 3
	l3 = dh << (uint(lZ) % 32)
	m.StepsLeft = b - 1
	l4 = Fn480(m, e4, lX<<(uint(lZ)%32), 1, l3)
	a = m.M
	b = m.StepsLeft
	if l4 == 0 {
		goto cX
	}
	l5 = l4
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	lY = 1
	e5 = lY
	e6 = dh
	e7 = lY
	goto M
cS:
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+2)))
	m.StepsLeft = b - 1
	bx = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto cW
	}
	*(*uint8)(unsafe.Add(a, uint32(bx)+7)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(bx)+3)) = lW
	*(*uint16)(unsafe.Add(a, uint32(bx)+1)) = uint16(s1)
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(l6)
	v4 = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = v4
	e5 = bx
	e6 = 2
	e7 = 1
	goto M
cL:
	hB = cz + 1
	e8 = dd - hB
	dk = hB + hq
	l8 = 0
	if hB == dd {
		fa = l8
		goto aA
	}
	e9 = l8
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(dk+e9))))
	if s6 == 45 {
		fa = e9
		goto aA
	}
	l9 = e9 + 1
	if e8 != l9 {
		e9 = l9
		goto c1
	}
	fa = e8
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	e3 = dk
	cz = fa
	dd = e8
	hq = dk
	at = di
	P = dj
	goto cB
cy:
	hE = K
	goto cz
cA:
	tl = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = int32(uint32(mn) >> 1)
	*(*int32)(unsafe.Add(a, uint32(bA))) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+8)))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+9)))
	m.StepsLeft = b - 1
	Fn535(m, bA, 25335236, tm, tn, to)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	fh = fg
	fi = base.I32_wrap_i64(rS)
	fj = 0
	goto as
c3:
	m.StepsLeft = b - 1
	Fn193(m, 1, ms)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	tw = m.G0
	bg = tw - 32
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bB
	rY = 154618822656
	*(*int64)(unsafe.Add(a, uint32(bg)+24)) = base.I64_extend_i32_u(bg+12) | rY
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = base.I64_extend_i32_u(bg+8) | rY
	m.StepsLeft = b - 1
	Fn197(m, 8623441, bg+16, 22689012)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	if uint32(K) < uint32(bB) {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn11168(m, c+96, 8, 1)
	a = m.M
	b = m.StepsLeft
	hF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cC = hF + bB<<3
	if uint32(K) <= uint32(bB) {
		goto aB
	}
	mr = (K - bB) << 3
	if mr == 0 {
		goto aB
	}
	base.MemoryCopy(m, cC+8, cC, mr)
aB:
	*(*uint16)(unsafe.Add(a, uint32(cC))) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(cC)+7)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(cC)+3)) = fg
	ts = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cC+2))) = uint8(ts)
	hG = K + 1
	tt = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(hG) < uint32(tt) {
		goto c5
	}
	mu = hF
c6:
	fh = mu
	fi = hG
	fj = 1
	goto as
c5:
	ms = hG << 3
	m.StepsLeft = b - 1
	mt = Fn1064(m, hF, ms)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto c3
	}
	mu = mt
	goto c6
cv:
	if I == 0 {
		goto c2
	}
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(I)+11)) = J
	*(*uint16)(unsafe.Add(a, uint32(I)+9)) = uint16(cv)
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(I)+3)) = fg
	mv = 2
	tu = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(I+mv))) = uint8(tu)
	mw = mv
	goto cx
cr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(d))) = eY
	pp = fk
	pq = fl
	pr = fm
	ps = cx
	pt = aM
	pu = cw
	pv = dc
	pw = cy
	px = fn
	goto ak
aC:
	tT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if tT == h {
		goto c7
	}
	h6 = k
c8:
	dt = h6 + fI<<4
	if uint32(h) <= uint32(fI) {
		goto aD
	}
	om = (h - fI) << 4
	if om == 0 {
		goto aD
	}
	base.MemoryCopy(m, dt+16, dt, om)
aD:
	we = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(dt))) = wf
	on = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = on
	bR = l
	dT = dt
	L = c
	bp = d
	bS = j
	bT = G
	bU = H
	c1 = c8
	bV = ck
	dU = a2
	dV = on
	dW = a3
	bW = C
	dX = aG
	dY = h6
	dZ = O
	d0 = aH
	d1 = aI
	c2 = eP
	bX = c9
	bY = s
	c3 = t
	bq = D
	d2 = cl
	c4 = u
	bZ = E
	br = v
	b0 = w
	c5 = x
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	d3 = a4
	d4 = a5
	d5 = a6
	d6 = a7
	b5 = eQ
	b6 = y
	d7 = cm
	b7 = cn
	b8 = co
	d8 = cp
	d9 = cq
	b9 = z
	ca = A
	c6 = B
	cb = r
	ea = bs
	eb = cr
	goto k
aE:
	R = k + h1<<4
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	h3 = cs & 255
	if h2 != h3 {
		goto c9
	}
	av = c + 128
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	nE = nD - tN
	if nE&255 != 0 {
		goto da
	}
	if nD&1 != 0 {
		goto db
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if h5 != 128 {
		goto dc
	}
	if fH != 128 {
		goto dd
	}
	n4 = 0
de:
	cF = n4
m:
	ok = cF
df:
	ol = ok & 255
	if ol != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	tQ = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(tQ)
	if fz == 0 {
		gp = l
		gq = c
		gr = d
		gs = G
		gt = H
		gu = h
		gv = C
		eD = k
		gw = s
		gx = t
		gy = D
		gz = u
		gA = E
		gB = v
		gC = w
		gD = x
		gE = n
		gF = o
		gG = p
		gH = q
		gI = y
		gJ = z
		gK = A
		gL = B
		gM = r
		goto y
	}
	tR = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if tR == 0 {
		gp = l
		gq = c
		gr = d
		gs = G
		gt = H
		gu = h
		gv = C
		eD = k
		gw = s
		gx = t
		gy = D
		gz = u
		gA = E
		gB = v
		gC = w
		gD = x
		gE = n
		gF = o
		gG = p
		gH = q
		gI = y
		gJ = z
		gK = A
		gL = B
		gM = r
		goto y
	}
	tS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn1062(m, tS)
	a = m.M
	b = m.StepsLeft
	gp = l
	gq = c
	gr = d
	gs = G
	gt = H
	gu = h
	gv = C
	eD = k
	gw = s
	gx = t
	gy = D
	gz = u
	gA = E
	gB = v
	gC = w
	gD = x
	gE = n
	gF = o
	gG = p
	gH = q
	gI = y
	gJ = z
	gK = A
	gL = B
	gM = r
	goto y
dh:
	m.StepsLeft = b - 1
	Fn197(m, 22688892, 87, 22688936)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
di:
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	*(*uint16)(unsafe.Add(a, uint32(a7)+8)) = uint16(tJ)
	v9 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(a7))) = v9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(c)+129)) = uint8(hU)
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(fz)
	hV = 0
	switch h {
	case 0:
		goto dj
	case 1:
		h1 = hV
		goto aE
	default:
	}
	hW = h
	hX = hV
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = int32(uint32(hW) >> 1)
	mR = mQ + hX
	Q = k + mR<<4
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	mT = cs & 255
	if mS != mT {
		goto dl
	}
	au = c + 128
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	mV = mU - tK
	if mV&255 != 0 {
		goto dm
	}
	if mU&1 != 0 {
		goto dn
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hZ != 128 {
		goto do
	}
	if fD != 128 {
		goto dp
	}
	nl = 0
dq:
	cE = nl
n:
	nB = base.B2i32(cE&255 == 1)
dr:
	if nB != 0 {
		goto ds
	}
	h0 = mR
dt:
	nC = hW - mQ
	if 1 < uint32(nC) {
		hW = nC
		hX = h0
		goto dk
	}
	h1 = h0
	goto aE
du:
	if 26 <= uint32((cs&95-65)&255) {
		goto dh
	}
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(tI)
	v8 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = v8
	if fz != 2 {
		goto di
	}
	mP = hU
	goto cg
ce:
	mz = ar
	dp = ay
	dq = bu
	hL = bv
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	mA = dp - 1
	mB = 0
	aQ = mB
	hM = mB
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = int32(*(*int8)(unsafe.Add(a, uint32(mz+aQ))))
	if hN != 0 {
		goto dw
	}
	tz = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80+aQ))) = uint8(tz)
	if aQ == mA {
		goto o
	}
	mC = 1
	aQ = aQ + mC
	hM = mC
	goto aF
dx:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	if fz&1|base.B2i32(hU != 128) != 0 {
		goto du
	}
	goto cf
o:
	if uint32(dq) <= uint32(dp) {
		goto dy
	}
	hO = dp + 1
	hP = hL + hO
	if hO == dq {
		goto dz
	}
	fv = dq - hO
	fw = 0
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(hP+fw))))
	if tH == 45 {
		hQ = fw
		hR = fv
		goto aG
	}
	mN = fw + 1
	if fv != mN {
		fw = mN
		goto dA
	}
	hQ = fv
	hR = fv
aG:
	fx = hP
	fy = hQ
	hS = hR
	hT = hP
dB:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hS
	*(*int32)(unsafe.Add(a, uint32(d))) = hT
	if uint32(fy-2) < 7 {
		goto dC
	}
	mO = 0
dD:
	if mO != 0 {
		mz = fx
		dp = fy
		dq = hS
		hL = hT
		goto dv
	}
	goto dx
dE:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+80))
	rZ = cf | 2314885530818453536
	if (cf+9187201950435737471)&(cf+5063812098665367110|(-5787213827046133841-cf))&(-2242545357980376864-rZ|(rZ+361700864190383365))&-9187201950435737472 != 0 {
		goto o
	}
	r0 = int64(uint64((cf+4557430888798830399)&(-2676586395008836902-cf))>>2)&2314885530818453536 | cf
	if r0&255 == 128 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r0
	bh = c + 96
	cD = c + 48
	tA = m.G0
	bi = tA - 16
	m.G0 = bi
	dr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if tB&1 != 0 {
		goto dF
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if mK != 128 {
		goto dG
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+7)))
	tE = *(*int32)(unsafe.Add(a, uint32(cD)+3))
	fs = tE
	ft = tD
	fu = 0
N:
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = fs
	mL = c + 97
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	*(*uint16)(unsafe.Add(a, uint32(mL))) = uint16(tF)
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
	*(*uint8)(unsafe.Add(a, uint32(mL)+2)) = uint8(tG)
	m.G0 = bi + 16
	goto o
dw:
	if (hM|base.B2i32(hN < 0))&1 != 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(c+80+aQ))) = uint8(hN)
	if aQ == mA {
		goto dE
	}
	aQ = aQ + 1
	hM = 0
	goto aF
dH:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	m.StepsLeft = b - 1
	Fn191(m, 1, mH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dr
	m.StepsLeft = b - 1
	Fn479(m, bi+4)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	v6 = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(fr+dr<<3))) = v6
	mE = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ds = dr + 1
	if uint32(ds) < uint32(mE) {
		goto dJ
	}
	mJ = fr
dK:
	fs = mJ
	ft = ds
	fu = 1
	goto N
dJ:
	if ds == 0 {
		goto dL
	}
	mG = 3
	mH = ds << (uint(mG) % 32)
	m.StepsLeft = b - 1
	mI = Fn480(m, fr, mE<<(uint(mG)%32), 1, mH)
	a = m.M
	b = m.StepsLeft
	if mI == 0 {
		goto dI
	}
	mJ = mI
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn1062(m, fr)
	a = m.M
	b = m.StepsLeft
	mF = 1
	fs = mF
	ft = ds
	fu = mF
	goto N
dG:
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+2)))
	m.StepsLeft = b - 1
	bC = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		goto dH
	}
	*(*uint8)(unsafe.Add(a, uint32(bC)+7)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(bC)+3)) = mD
	*(*uint16)(unsafe.Add(a, uint32(bC)+1)) = uint16(tC)
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(mK)
	v7 = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = v7
	fs = bC
	ft = 2
	fu = 1
	goto N
dy:
	fx = 0
	fy = dp
	hS = dq
	hT = hL
	goto dB
dz:
	mM = 0
	hQ = mM
	hR = mM
	goto aG
dC:
	mO = fx
	goto dD
dj:
	wa = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = wb
	fI = hV
	goto aC
dl:
	nB = base.B2i32(uint32(mT) < uint32(mS))
	goto dr
dm:
	nA = mV
dM:
	cE = nA
	goto n
dn:
	fA = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(fA) < uint32(fB) {
		goto dN
	}
	hY = fB
dO:
	if hY != 0 {
		goto dP
	}
dQ:
	cE = base.B2i32(uint32(fA) < uint32(fB)) - base.B2i32(uint32(fB) < uint32(fA))
	goto n
dR:
	cE = base.B2i32(uint32(aA) < uint32(az)) - base.B2i32(uint32(az) < uint32(aA))
	goto n
dN:
	hY = fA
	goto dO
dP:
	tL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fC = 0
	mW = hY
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = fC + tM
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = fC + tL
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if mX != mY {
		az = mX
		aA = mY
		goto g
	}
	mZ = 1
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+mZ))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+mZ))))
	if m0 != m1 {
		az = m0
		aA = m1
		goto g
	}
	m2 = 2
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+m2))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+m2))))
	if m3 != m4 {
		az = m3
		aA = m4
		goto g
	}
	m5 = 3
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+m5))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+m5))))
	if m6 != m7 {
		az = m6
		aA = m7
		goto g
	}
	m8 = 4
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+m8))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(bk+m8))))
	if m9 != na {
		az = m9
		aA = na
		goto g
	}
	nb = 5
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(bj+nb))))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bk+nb))))
	if nc != nd {
		az = nc
		aA = nd
		goto g
	}
	ne = 6
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(bj+ne))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(bk+ne))))
	if nf != ng {
		az = nf
		aA = ng
		goto g
	}
	nh = 7
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(bj+nh))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bk+nh))))
	if ni == nj {
		goto dT
	}
	az = ni
	aA = nj
g:
	if az != aA {
		goto dR
	}
dT:
	nk = mW - 1
	if nk != 0 {
		fC = fC + 8
		mW = nk
		goto dS
	}
	goto dQ
dU:
	if fD != hZ {
		aR = fD
		aS = hZ
		goto c
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	if nm != nn {
		aR = nn
		aS = nm
		goto c
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	if no != np {
		aR = np
		aS = no
		goto c
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if nq != nr {
		aR = nr
		aS = nq
		goto c
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(au)+5)))
	if ns != nt {
		aR = nt
		aS = ns
		goto c
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+6)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(au)+6)))
	if nu != nv {
		aR = nv
		aS = nu
		goto c
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+7)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+7)))
	if nw != nx {
		aR = nx
		aS = nw
		goto c
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if ny != nz {
		aR = nz
		aS = ny
		goto c
	}
	cE = 0
	goto n
do:
	if fD != 128 {
		goto dU
	}
	cE = 1
	goto n
dp:
	nl = -1
	goto dq
c:
	nA = base.B2i32(uint32(aR) < uint32(aS)) - base.B2i32(uint32(aS) < uint32(aR))
	goto dM
ds:
	h0 = hX
	goto dt
c9:
	ok = base.B2i32(uint32(h3) < uint32(h2)) - base.B2i32(uint32(h2) < uint32(h3))
	goto df
da:
	oj = nE
dV:
	cF = oj
	goto m
db:
	fE = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(fE) < uint32(fF) {
		goto dW
	}
	h4 = fF
dX:
	if h4 != 0 {
		goto dY
	}
dZ:
	cF = base.B2i32(uint32(fE) < uint32(fF)) - base.B2i32(uint32(fF) < uint32(fE))
	goto m
d0:
	cF = base.B2i32(uint32(aC) < uint32(aB)) - base.B2i32(uint32(aB) < uint32(aC))
	goto m
dW:
	h4 = fE
	goto dX
dY:
	tO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fG = 0
	nF = h4
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = fG + tP
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = fG + tO
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if nG != nH {
		aB = nG
		aC = nH
		goto h
	}
	nI = 1
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl+nI))))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(bm+nI))))
	if nJ != nK {
		aB = nJ
		aC = nK
		goto h
	}
	nL = 2
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(bl+nL))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(bm+nL))))
	if nM != nN {
		aB = nM
		aC = nN
		goto h
	}
	nO = 3
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bl+nO))))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bm+nO))))
	if nP != nQ {
		aB = nP
		aC = nQ
		goto h
	}
	nR = 4
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(bl+nR))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bm+nR))))
	if nS != nT {
		aB = nS
		aC = nT
		goto h
	}
	nU = 5
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bl+nU))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(bm+nU))))
	if nV != nW {
		aB = nV
		aC = nW
		goto h
	}
	nX = 6
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(bl+nX))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(bm+nX))))
	if nY != nZ {
		aB = nY
		aC = nZ
		goto h
	}
	n0 = 7
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+n0))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+n0))))
	if n1 == n2 {
		goto d2
	}
	aB = n1
	aC = n2
h:
	if aB != aC {
		goto d0
	}
d2:
	n3 = nF - 1
	if n3 != 0 {
		fG = fG + 8
		nF = n3
		goto d1
	}
	goto dZ
d3:
	if fH != h5 {
		aT = fH
		aU = h5
		goto d
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	if n5 != n6 {
		aT = n6
		aU = n5
		goto d
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	if n7 != n8 {
		aT = n8
		aU = n7
		goto d
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if n9 != oa {
		aT = oa
		aU = n9
		goto d
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if ob != oc {
		aT = oc
		aU = ob
		goto d
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(av)+6)))
	if od != oe {
		aT = oe
		aU = od
		goto d
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(R)+7)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(av)+7)))
	if of != og {
		aT = og
		aU = of
		goto d
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if oh != oi {
		aT = oi
		aU = oh
		goto d
	}
	cF = 0
	goto m
dc:
	if fH != 128 {
		goto d3
	}
	cF = 1
	goto m
dd:
	n4 = -1
	goto de
d:
	oj = base.B2i32(uint32(aT) < uint32(aU)) - base.B2i32(uint32(aU) < uint32(aT))
	goto dV
dg:
	wc = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = wd
	fI = h1 + base.B2i32(ol == 255)
	goto aC
c7:
	m.StepsLeft = b - 1
	Fn11168(m, c+32, 16, 4)
	a = m.M
	b = m.StepsLeft
	tU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h6 = tU
	goto c8
b6:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	tV = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(tV)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = C
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
aH:
	oD = c + 96
	t2 = m.G0
	fN = t2 - 16
	oE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	oF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(d)))
	oH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oH == 0 {
		goto d4
	}
	dw = oE
	dx = oF
	ie = oG
	oI = oH
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dx) <= uint32(dw) {
		goto d6
	}
	ig = dw + 1
	ih = ie + ig
	oK = 0
	if dx == ig {
		goto d7
	}
	fO = dx - ig
	fP = oK
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(fP+ih))))
	if t3 == 45 {
		ii = fO
		ij = fP
		goto aI
	}
	oL = fP + 1
	if fO != oL {
		fP = oL
		goto d8
	}
	ii = fO
	ij = fO
aI:
	cK = ii
	cL = ij
	cM = ih
	cN = ih
d9:
	r4 = 640
	if uint32(dw-9) < 4294967288 {
		kR = r4
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = 0
	oM = dw - 1
	oN = 0
	aW = oN
	ik = oN
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = int32(*(*int8)(unsafe.Add(a, uint32(aW+oI))))
	if il != 0 {
		goto ea
	}
	t4 = 0
	*(*uint8)(unsafe.Add(a, uint32(fN+8+aW))) = uint8(t4)
	if aW == oM {
		goto aK
	}
	oO = 1
	aW = aW + oO
	ik = oO
	goto aJ
u:
	t1 = 128
	*(*uint8)(unsafe.Add(a, uint32(oo))) = uint8(t1)
	goto aH
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	t0 = 2
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(t0)
	goto u
eb:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if r3 == 128 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(oo))) = g1
	goto aH
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = oB
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oA
	*(*int32)(unsafe.Add(a, uint32(d))) = oC
	goto u
b7:
	oA = oq
	oB = op
	oC = or
	goto aL
ec:
	oA = cG
	oB = cH
	oC = cJ
	goto aL
b9:
	ou = 0
	cG = dv
	cH = ou
	cI = ou
	cJ = h7
	goto cc
ca:
	ia = 0
	ib = ov
	goto al
aM:
	if cI != 0 {
		du = cH
		dv = cG
		h7 = cJ
		ot = cI
		goto b8
	}
	goto ec
ed:
	r3 = g1 & 255
	if r3 != 129 {
		goto eb
	}
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	wg = int64(uint64(kQ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(wg)
	goto u
ee:
	cg = *(*int64)(unsafe.Add(a, uint32(fK)+8))
	r2 = cg | 2314885530818453536
	if (cg+9187201950435737471)&(cg+5063812098665367110|(-5787213827046133841-cg))&(-2242545357980376864-r2|(r2+361700864190383365))&-9187201950435737472 != 0 {
		kQ = r1
		goto I
	}
	g1 = int64(uint64((cg+4557430888798830399)&(-2676586395008836902-cg))>>2)&2314885530818453536 | cg
	switch base.I32_wrap_i64(g1)&255 - 128 {
	case 0:
		kQ = g1
		goto I
	case 1:
		goto aM
	default:
		goto ed
	}
ef:
	goto ee
cd:
	if base.B2i32(id < 0)|ic != 0 {
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(fK+8+aV))) = uint8(id)
	if aV == ox {
		goto ef
	}
	aV = aV + 1
	ic = 0
	goto am
aN:
	t7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(a6)+3))
	*(*int32)(unsafe.Add(a, uint32(c)+147)) = t8
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+135)))
	im = *(*int32)(unsafe.Add(a, uint32(c)+131))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(c)+129)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if dy == 128 {
		goto aO
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if oT == 128 {
		goto aO
	}
	m.StepsLeft = b - 1
	aD = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto eg
	}
	*(*uint8)(unsafe.Add(a, uint32(aD)+8)) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint32(aD)+7)) = uint8(oS)
	*(*int32)(unsafe.Add(a, uint32(aD)+3)) = im
	*(*uint16)(unsafe.Add(a, uint32(aD)+1)) = uint16(in)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dy)
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(aD)+9)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(c)+147))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ua
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	oU = 2
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = oU
	io = 16
	bD = oU
	oV = aD
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = c + 128
	oX = c + 80
	ub = m.G0
	fQ = ub - 16
	oY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(d)))
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o1 == 0 {
		goto ei
	}
	dz = oY
	dA = oZ
	ip = o0
	o2 = o1
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dA) <= uint32(dz) {
		goto ek
	}
	iq = dz + 1
	ir = ip + iq
	o4 = 0
	if dA == iq {
		goto el
	}
	fR = dA - iq
	fS = o4
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(fS+ir))))
	if uc == 45 {
		is = fR
		it = fS
		goto aP
	}
	o5 = fS + 1
	if fR != o5 {
		fS = o5
		goto em
	}
	is = fR
	it = fR
aP:
	cO = is
	cP = it
	cQ = ir
	cR = ir
en:
	r7 = 640
	if uint32(dz-9) < 4294967288 {
		kS = r7
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(fQ)+8)) = 0
	o6 = dz - 1
	o7 = 0
	aX = o7
	iu = o7
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = int32(*(*int8)(unsafe.Add(a, uint32(aX+o2))))
	if iv != 0 {
		goto eo
	}
	ud = 0
	*(*uint8)(unsafe.Add(a, uint32(fQ+8+aX))) = uint8(ud)
	if aX == o6 {
		goto aR
	}
	o8 = 1
	aX = aX + o8
	iu = o8
	goto aQ
v:
	t6 = 128
	*(*uint8)(unsafe.Add(a, uint32(oD))) = uint8(t6)
	goto aN
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	t5 = 2
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(t5)
	goto v
ep:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if r6 == 128 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(oD))) = g2
	goto aN
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = oQ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oP
	*(*int32)(unsafe.Add(a, uint32(d))) = oR
	goto v
d4:
	oP = oF
	oQ = oE
	oR = oG
	goto aS
eq:
	oP = cK
	oQ = cL
	oR = cN
	goto aS
d6:
	oJ = 0
	cK = dx
	cL = oJ
	cM = oJ
	cN = ie
	goto d9
d7:
	ii = 0
	ij = oK
	goto aI
aT:
	if cM != 0 {
		dw = cL
		dx = cK
		ie = cN
		oI = cM
		goto d5
	}
	goto eq
er:
	r6 = g2 & 255
	if r6 != 129 {
		goto ep
	}
	goto aT
O:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	wh = int64(uint64(kR) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(wh)
	goto v
es:
	ch = *(*int64)(unsafe.Add(a, uint32(fN)+8))
	r5 = ch | 2314885530818453536
	if (ch+9187201950435737471)&(ch+5063812098665367110|(-5787213827046133841-ch))&(-2242545357980376864-r5|(r5+361700864190383365))&-9187201950435737472 != 0 {
		kR = r4
		goto O
	}
	g2 = int64(uint64((ch+4557430888798830399)&(-2676586395008836902-ch))>>2)&2314885530818453536 | ch
	switch base.I32_wrap_i64(g2)&255 - 128 {
	case 0:
		kR = g2
		goto O
	case 1:
		goto aT
	default:
		goto er
	}
et:
	goto es
ea:
	if base.B2i32(il < 0)|ik != 0 {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(fN+8+aW))) = uint8(il)
	if aW == oM {
		goto et
	}
	aW = aW + 1
	ik = 0
	goto aJ
eu:
	m.StepsLeft = b - 1
	Fn193(m, 1, pl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.StepsLeft = b - 1
	Fn193(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(iH)
	S = l
	T = c
	U = d
	V = G
	W = H
	X = h
	Y = 2
	Z = k
	aa = s
	ab = t
	ac = D
	ad = u
	ae = E
	af = v
	ag = w
	ah = x
	ai = n
	aj = o
	ak = p
	al = q
	am = y
	an = z
	ao = A
	ap = B
	aq = r
	goto a
aO:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if po != 4 {
		iH = po
		goto Q
	}
	if dy != 128 {
		goto ev
	}
	iH = 2
	goto Q
ew:
	pk = *(*int32)(unsafe.Add(a, uint32(c)+100))
	uq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(bD) < uint32(uq) {
		goto ex
	}
	fW = pk
ey:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pn == 4 {
		goto ez
	}
	m.StepsLeft = b - 1
	Fn1062(m, fW)
	a = m.M
	b = m.StepsLeft
	iH = pn
	goto Q
aU:
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if ug == 128 {
		goto ew
	}
	wj = *(*int64)(unsafe.Add(a, uint32(c)+128))
	uh = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uh == bD {
		goto eA
	}
	iG = oV
eB:
	*(*int64)(unsafe.Add(a, uint32(io+iG))) = wj
	pj = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = pj
	io = io + 8
	bD = pj
	oV = iG
	goto eh
w:
	uf = 128
	*(*uint8)(unsafe.Add(a, uint32(oW))) = uint8(uf)
	goto aU
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	ue = 2
	*(*uint8)(unsafe.Add(a, uint32(oX))) = uint8(ue)
	goto w
eC:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if r9 == 128 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(oW))) = g3
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = pa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o9
	*(*int32)(unsafe.Add(a, uint32(d))) = pb
	goto w
ei:
	o9 = oZ
	pa = oY
	pb = o0
	goto aV
eD:
	o9 = cO
	pa = cP
	pb = cR
	goto aV
ek:
	o3 = 0
	cO = dA
	cP = o3
	cQ = o3
	cR = ip
	goto en
el:
	is = 0
	it = o4
	goto aP
aW:
	if cQ != 0 {
		dz = cP
		dA = cO
		ip = cR
		o2 = cQ
		goto ej
	}
	goto eD
eE:
	r9 = g3 & 255
	if r9 != 129 {
		goto eC
	}
	goto aW
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	wi = int64(uint64(kS) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(oX))) = uint8(wi)
	goto w
eF:
	ci = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	r8 = ci | 2314885530818453536
	if (ci+9187201950435737471)&(ci+5063812098665367110|(-5787213827046133841-ci))&(-2242545357980376864-r8|(r8+361700864190383365))&-9187201950435737472 != 0 {
		kS = r7
		goto P
	}
	g3 = int64(uint64((ci+4557430888798830399)&(-2676586395008836902-ci))>>2)&2314885530818453536 | ci
	switch base.I32_wrap_i64(g3)&255 - 128 {
	case 0:
		kS = g3
		goto P
	case 1:
		goto aW
	default:
		goto eE
	}
eG:
	goto eF
eo:
	if base.B2i32(iv < 0)|iu != 0 {
		goto aR
	}
	*(*uint8)(unsafe.Add(a, uint32(fQ+8+aX))) = uint8(iv)
	if aX == o6 {
		goto eG
	}
	aX = aX + 1
	iu = 0
	goto aQ
eA:
	ui = m.G0
	bE = ui - 16
	m.G0 = bE
	iw = bD + 1
	if iw == 0 {
		goto eH
	}
	pc = 4
	fT = bE + pc
	fU = c + 96
	ix = *(*int32)(unsafe.Add(a, uint32(fU)))
	iy = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	pd = ix << 1
	if uint32(pd) < uint32(iw) {
		goto eI
	}
	iz = pd
eJ:
	if uint32(iz) <= 4 {
		goto eK
	}
	iA = iz
eL:
	aY = 1
	pe = 8
	pf = 4
	sa = base.I64_extend_i32_u(pe) * base.I64_extend_i32_u(iA)
	if base.B2i32(int64(uint64(sa)>>32) == 0) == 0 {
		goto eM
	}
	aZ = base.I32_wrap_i64(sa)
	if 2147483647 < uint32(aZ) {
		goto eN
	}
	if ix != 0 {
		goto eO
	}
	if aZ == 0 {
		goto eP
	}
	if uint32(aY) <= uint32(aZ) {
		goto eQ
	}
	m.StepsLeft = b - 1
	ul = Fn10868(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fV = ul
aX:
	if fV != 0 {
		iC = fV
		goto R
	}
eR:
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = aY
	ph = aY
eS:
	iD = aZ
	iE = 8
	iF = ph
aY:
	*(*int32)(unsafe.Add(a, uint32(fT+iE))) = iD
	*(*int32)(unsafe.Add(a, uint32(fT))) = iF
	um = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if um == 1 {
		goto eT
	}
	uo = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(fU))) = iA
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = uo
	m.G0 = bE + 16
	up = *(*int32)(unsafe.Add(a, uint32(c)+100))
	iG = up
	goto eB
eH:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	iz = iw
	goto eJ
eK:
	iA = pc
	goto eL
eM:
	iD = 0
	iE = pf
	iF = aY
	goto aY
eN:
	iD = 0
	iE = pf
	iF = aY
	goto aY
R:
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = iC
	ph = 0
	goto eS
eO:
	if uint32(aY) <= uint32(aZ) {
		goto eU
	}
	m.StepsLeft = b - 1
	iB = Fn10868(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	if iB == 0 {
		goto eR
	}
	pg = ix * pe
	if pg != 0 {
		goto eV
	}
eW:
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
	iC = iB
	goto R
eU:
	m.StepsLeft = b - 1
	uj = Fn1064(m, iy, aZ)
	a = m.M
	b = m.StepsLeft
	fV = uj
	goto aX
eV:
	base.MemoryCopy(m, iB, iy, pg)
	goto eW
eP:
	iC = aY
	goto R
eQ:
	m.StepsLeft = b - 1
	uk = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	fV = uk
	goto aX
eT:
	pi = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	un = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if pi != 0 {
		goto eX
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.StepsLeft = b - 1
	Fn193(m, pi, un)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	pl = bD << 3
	m.StepsLeft = b - 1
	pm = Fn1064(m, pk, pl)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		goto eu
	}
	fW = pm
	goto ey
ez:
	bR = l
	dT = fW
	L = c
	bp = d
	bS = j
	bT = G
	bU = H
	c1 = c8
	bV = ck
	dU = a2
	dV = h
	dW = a3
	bW = 1
	dX = aG
	dY = k
	dZ = O
	d0 = aH
	d1 = aI
	c2 = dy
	bX = c9
	bY = s
	c3 = t
	bq = bD
	d2 = cl
	c4 = u
	bZ = fW
	br = v
	b0 = w
	c5 = x
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	d3 = a4
	d4 = a5
	d5 = a6
	d6 = a7
	b5 = in
	b6 = y
	d7 = cm
	b7 = cn
	b8 = co
	d8 = cp
	d9 = cq
	b9 = z
	ca = A
	c6 = B
	cb = r
	ea = bs
	eb = cr
	goto k
ev:
	bR = l
	dT = im
	L = c
	bp = d
	bS = j
	bT = G
	bU = H
	c1 = c8
	bV = ck
	dU = a2
	dV = h
	dW = a3
	bW = 0
	dX = aG
	dY = k
	dZ = O
	d0 = aH
	d1 = aI
	c2 = dy
	bX = c9
	bY = s
	c3 = t
	bq = oS
	d2 = cl
	c4 = u
	bZ = im
	br = v
	b0 = w
	c5 = x
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	d3 = a4
	d4 = a5
	d5 = a6
	d6 = a7
	b5 = in
	b6 = y
	d7 = cm
	b7 = cn
	b8 = co
	d8 = cp
	d9 = cq
	b9 = z
	ca = A
	c6 = B
	cb = r
	ea = bs
	eb = cr
	goto k
b4:
	pJ = base.B2i32(fX == 0)
	goto b5
G:
	uW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	jQ = bF
	dK = dC
	dL = dD
	dM = bG
	dN = bH
	dO = jP
	jR = uW
	goto ag
bY:
	if 5 < uint32(cV-3) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	pW = 0
	a0 = pW
	jD = pW
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = int32(*(*int8)(unsafe.Add(a, uint32(f0+a0))))
	if jE != 0 {
		goto eY
	}
	uB = 0
	*(*uint8)(unsafe.Add(a, uint32(c+96+a0))) = uint8(uB)
	if a0 != pU {
		pX = 1
		a0 = a0 + pX
		jD = pX
		goto aZ
	}
p:
	if jC&1 == 0 {
		goto b1
	}
	f5 = c + 96
	cX = c + 144
	bJ = pV | dF<<8
	f6 = c + 128
	p8 = 0
	uJ = m.G0
	aE = uJ - 16
	m.G0 = aE
	f7 = int32(uint32(bJ&65280) >> 8)
	jF = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	switch bK {
	case 0:
		f8 = bK
		goto eZ
	case 1:
		jK = p8
		goto e0
	default:
	}
	jG = bK
	jH = p8
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = int32(uint32(jG) >> 1)
	jI = p9 + jH
	qa = jF + jI<<4
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(qa))))
	if qb != bJ&255 {
		qd = bJ
		qe = qb
		goto a0
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+1)))
	if f7 != qc {
		qd = f7
		qe = qc
		goto a0
	}
	jJ = jI
e2:
	qg = jG - p9
	if 1 < uint32(qg) {
		jG = qg
		jH = jJ
		goto e1
	}
	jK = jJ
e0:
	qh = jF + jK<<4
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if qi == bJ&255 {
		goto e3
	}
	qk = bJ
	jL = qi
e4:
	ql = qk & 255
	if jL == ql {
		goto a1
	}
	f8 = jK + base.B2i32(uint32(jL) < uint32(ql))
eZ:
	uK = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = uK
	wm = *(*int64)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = wm
	uL = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uL == bK {
		goto e5
	}
	qm = jF
e6:
	dI = qm + f8<<4
	if uint32(bK) <= uint32(f8) {
		goto a2
	}
	qn = (bK - f8) << 4
	if qn == 0 {
		goto a2
	}
	base.MemoryCopy(m, dI+16, dI, qn)
a2:
	*(*uint16)(unsafe.Add(a, uint32(dI))) = uint16(bJ)
	wn = *(*int64)(unsafe.Add(a, uint32(aE)+2))
	*(*int64)(unsafe.Add(a, uint32(dI)+2)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = wo
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = bK + 1
	uN = 2
	*(*uint8)(unsafe.Add(a, uint32(f5)+4)) = uint8(uN)
e7:
	m.G0 = aE + 16
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if uP != 1 {
		goto a3
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uQ == 0 {
		goto a3
	}
	uR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1062(m, uR)
	a = m.M
	b = m.StepsLeft
a3:
	*(*int64)(unsafe.Add(a, uint32(c)+129)) = 128
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(qo)
	jB = 128
	jC = qo
	goto bX
e8:
	cj = *(*int64)(unsafe.Add(a, uint32(c)+96))
	sc = cj | 2314885530818453536
	if (cj+9187201950435737471)&(cj+5063812098665367110|(-5787213827046133841-cj))&(-2242545357980376864-sc|(sc+361700864190383365))&-9187201950435737472 != 0 {
		goto p
	}
	g4 = int64(uint64((cj+4557430888798830399)&(-2676586395008836902-cj))>>2)&2314885530818453536 | cj
	if g4&255 == 128 {
		goto p
	}
	kT = int64(uint64((g4+4557430888798830399)&(-2676586395008836902-g4))>>2)&2314885530818453536 | g4
	if kT == 1702195828 {
		goto a4
	}
	pY = base.I32_wrap_i64(kT) & 255
	if pY == 129 {
		goto p
	}
	if pY == 128 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = kT
	bn = c + 128
	cW = c + 120
	uC = m.G0
	bo = uC - 16
	m.G0 = bo
	dG = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	pZ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if uD&1 != 0 {
		goto e9
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if p6 != 128 {
		goto fa
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+7)))
	uG = *(*int32)(unsafe.Add(a, uint32(cW)+3))
	f2 = uG
	f3 = uF
	f4 = 0
S:
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = f2
	p7 = c + 129
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	*(*uint16)(unsafe.Add(a, uint32(p7))) = uint16(uH)
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+2)))
	*(*uint8)(unsafe.Add(a, uint32(p7)+2)) = uint8(uI)
	m.G0 = bo + 16
a4:
	jM = jB
	jN = 1
	cZ = dF
	goto bZ
eY:
	if (jD|base.B2i32(jE < 0))&1 != 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(c+96+a0))) = uint8(jE)
	if a0 == pU {
		goto e8
	}
	a0 = a0 + 1
	jD = 0
	goto aZ
fb:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	m.StepsLeft = b - 1
	Fn191(m, 1, p3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = pZ
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = dG
	m.StepsLeft = b - 1
	Fn479(m, bo+4)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	wk = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(f1+dG<<3))) = wk
	p0 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dH = dG + 1
	if uint32(dH) < uint32(p0) {
		goto fd
	}
	p5 = f1
fe:
	f2 = p5
	f3 = dH
	f4 = 1
	goto S
fd:
	if dH == 0 {
		goto ff
	}
	p2 = 3
	p3 = dH << (uint(p2) % 32)
	m.StepsLeft = b - 1
	p4 = Fn480(m, f1, p0<<(uint(p2)%32), 1, p3)
	a = m.M
	b = m.StepsLeft
	if p4 == 0 {
		goto fc
	}
	p5 = p4
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn1062(m, f1)
	a = m.M
	b = m.StepsLeft
	p1 = 1
	f2 = p1
	f3 = dH
	f4 = p1
	goto S
fa:
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+2)))
	m.StepsLeft = b - 1
	bI = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto fb
	}
	*(*uint8)(unsafe.Add(a, uint32(bI)+7)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(bI)+3)) = pZ
	*(*uint16)(unsafe.Add(a, uint32(bI)+1)) = uint16(uE)
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(p6)
	wl = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = wl
	f2 = bI
	f3 = 2
	f4 = 1
	goto S
a1:
	*(*uint16)(unsafe.Add(a, uint32(f5))) = uint16(bJ)
	wp = *(*int64)(unsafe.Add(a, uint32(f6)))
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(aE)+2))
	*(*int64)(unsafe.Add(a, uint32(f5)+2)) = wq
	uO = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = uO
	wr = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = wr
	goto e7
a0:
	if uint32(qd&255) < uint32(qe) {
		goto fg
	}
	qf = jI
fh:
	jJ = qf
	goto e2
fg:
	qf = jH
	goto fh
e3:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+1)))
	if f7 == qj {
		goto a1
	}
	qk = f7
	jL = qj
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn483(m, cX)
	a = m.M
	b = m.StepsLeft
	uM = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	qm = uM
	goto e6
b0:
	jO = cV + 1
	ga = dE - jO
	dJ = jO + jA
	qr = 0
	if jO == dE {
		gc = qr
		goto a5
	}
	gb = qr
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(gb+dJ))))
	if uS == 45 {
		gc = gb
		goto a5
	}
	qs = gb + 1
	if ga != qs {
		gb = qs
		goto fi
	}
	gc = ga
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	f0 = dJ
	cV = gc
	dE = ga
	jA = dJ
	pS = jM
	pT = jN
	dF = cZ
	goto bW
ad:
	*(*uint16)(unsafe.Add(a, uint32(gd))) = uint16(bL)
	wv = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(aF)+2))
	*(*int64)(unsafe.Add(a, uint32(gd)+2)) = ww
	u5 = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = u5
	wx = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(gd)+8)) = wx
	goto bV
ac:
	if uint32(qz&255) < uint32(qA) {
		goto fj
	}
	qB = jV
fk:
	jW = qB
	goto bQ
fj:
	qB = jU
	goto fk
bR:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+1)))
	if gf == qF {
		goto ad
	}
	qG = gf
	jY = qF
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn483(m, c0)
	a = m.M
	b = m.StepsLeft
	u3 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	qI = u3
	goto bU
F:
	gn = j0
	j1 = qM
	q2 = bN
	q3 = bO
	q4 = bP
	q5 = bQ
	q6 = dS
	j2 = bQ
	j3 = bP
	q7 = bO
	q8 = bN
	j4 = dQ
	j5 = dR
	j6 = qL
	goto aa
bL:
	ee = l
	ef = c
	eg = d
	eh = G
	ei = 2
	ej = h
	ek = C
	el = k
	em = s
	en = t
	eo = D
	ep = u
	eq = E
	er = v
	es = w
	et = x
	eu = n
	ev = o
	ew = p
	ex = q
	ey = y
	ez = z
	eA = A
	eB = B
	eC = r
	goto j
bK:
	ee = l
	ef = c
	eg = d
	eh = G
	ei = gn
	ej = h
	ek = C
	el = k
	em = s
	en = t
	eo = D
	ep = u
	eq = E
	er = v
	es = w
	et = x
	eu = n
	ev = o
	ew = p
	ex = q
	ey = y
	ez = z
	eA = A
	eB = B
	eC = r
	goto j
bG:
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
	goto bH
bt:
	m.StepsLeft = b - 1
	Fn1062(m, rh)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	eG = kh + 8
	rq = kf
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(eG-4))))
	if vo == 0 {
		goto a6
	}
	vp = *(*int32)(unsafe.Add(a, uint32(eG+4)))
	if vp == 0 {
		goto a6
	}
	vq = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.StepsLeft = b - 1
	Fn1062(m, vq)
	a = m.M
	b = m.StepsLeft
a6:
	rr = rq - 1
	if rr != 0 {
		eG = eG + 16
		rq = rr
		goto fl
	}
	goto bw
Y:
	m.StepsLeft = b - 1
	Fn1062(m, kg)
	a = m.M
	b = m.StepsLeft
	goto A
bx:
	if gP == 0 {
		goto A
	}
	eH = kg + 8
	rs = gP
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(eH-4))))
	if vr == 0 {
		goto a7
	}
	vs = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	if vs == 0 {
		goto a7
	}
	vt = *(*int32)(unsafe.Add(a, uint32(eH)))
	m.StepsLeft = b - 1
	Fn1062(m, vt)
	a = m.M
	b = m.StepsLeft
a7:
	rt = rs - 1
	if rt != 0 {
		eH = eH + 16
		rs = rt
		goto fm
	}
	goto Y
bB:
	ki = dT
	kj = 0
	kk = 128
	kl = 2
	goto bC
bD:
	km = 0
	kn = rv
	kU = 4
	goto bE
bF:
	ko = bR
	gV = ki
	a1 = L
	kp = km
	gW = j7
	kq = bp
	g = bS
	kr = kn
	ks = kj
	kt = kk
	ku = bV
	kv = 0
	kw = 128
	kx = bX
	ky = bY
	kz = kl
	kA = bq
	kB = bZ
	kC = br
	kD = b0
	kE = b1
	kF = b2
	kG = b3
	kH = b4
	kI = b5
	kJ = b6
	kK = b7
	kL = b8
	kM = b9
	kN = ca
	kO = cb
	kV = kU
	goto C
by:
	*(*int32)(unsafe.Add(a, uint32(c7))) = -2147483648
	*(*uint8)(unsafe.Add(a, uint32(c7)+4)) = uint8(rx)
	rz = 0
	if base.B2i32(eI == rz)|base.B2i32(eJ == rz) != 0 {
		g0 = f
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
	g0 = f
	goto B
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var at, eH, b, eI, eJ, bN, eK, eL, X, bO, bP, bQ, eM, bR, au, bS int32
	var J, bT, x, bU, n, eN, eO, bV, Y, Z, K, av, eP, bW, aw, ax int32
	var ay, eQ, bX, bY, az, bZ, eR, L, aa, eS, aA, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, b0, e2, b1, e3, e4, aB, e5, e6, aC, aD, aE, e7 int32
	var b2, b3, aF, b4, e8, N, ab, e9, aG, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, b5, fj, b6, b7, b8, fk, j, ac, v, b9, aH, y, ca, fl int32
	var fm, cb, aI, aJ, aK, cc, fn, fo, fp, fq, fr, aL, fs, cd, ce, cf int32
	var ft, fu, cg, ch, fv, ci, fw, cj, ck, cl, fx, fy, fz, ad, ae, fA int32
	var fB, fC, cm, k, z, cn, aM, A, co, fD, fE, cp, aN, aO, aP, cq int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, aQ, af, O, ag, aR, fN, aS, fO int32
	var aT, aU, fP, cr, cs, aV, ct, fQ, P, ah, fR, aW, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, cu, f1, cv, f2, f3, aX, t, f4, cw, cx, aY int32
	var cy, f5, Q, ai, f6, aZ, f7, f8, f9, ga, gb, gc, gd, ge, gf, cz int32
	var gg, cA, gh, gi, a0, a1, gj, cB, cC, a2, cD, gk, R, aj, gl, a3 int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, cE, gw, cF, cG, cH, gx, l int32
	var ak, w, cI, a4, B, cJ, gy, gz, cK, a5, a6, a7, cL, gA, gB, gC int32
	var gD, gE, a8, gF, gG, gH, cM, cN, cO, cP, gI, cQ, a9, gJ, gK, cR int32
	var gL, gM, cS, gN, cT, cU, al, am, gO, gP, cV, an, cW, gQ, gR, gS int32
	var cX, gT, gU, gV, cY, cZ, gW, c0, c1, ao, c2, c3, ap, ba, gX, gY int32
	var S, bb, c4, gZ, g0, g1, c5, c6, c7, c8, c9, bc, bd, g2, g3, be int32
	var da, g4, db, dc, bf, g5, g6, dd, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, de, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, df int32
	var dg, ht, hu, hv, dh, di, hw, hx, hy, hz, hA, hB, dj, hC, hD, hE int32
	var hF, dk, hG, hH, hI, hJ, dl, dm, dn, do, T, d, bg, bh, hK, hL int32
	var hM, dp, dq, dr, ds, dt, bi, bj, hN, hO, bk, du, hP, dv, dw, bl int32
	var C, hQ, hR, dx, hS, dy, e, dz, D, dA, hT, hU, dB, bm, bn, bo int32
	var dC, hV, hW, hX, hY, hZ, h0, dD, h1, h2, o, dE, h3, h4, h5, h6 int32
	var h7, bp, dF, h8, h9, ia, bq, ib, ic, id, ie, E, ig, ih, dG, ii int32
	var dH, f, dI, F, dJ, ij, ik, dK, br, bs, bt, dL, il, im, in, io int32
	var ip, iq, dM, ir, is, p, dN, it, iu, iv, iw, ix, bu, dO, iy, iz int32
	var iA, bv, iB, iC, dP, dQ, dR, iD, iE, dS, dT, iF, bw, iG, iH, iI int32
	var dU, dV, G, iJ, iK, dW, iL, dX, g, dY, aq, iM, iN, dZ, bx, d0 int32
	var d1, d2, iO, iP, iQ, iR, iS, iT, d3, iU, iV, q, d4, iW, iX, iY int32
	var iZ, i0, by, d5, i1, i2, i3, bz, i4, i5, bA, H, i6, i7, d6, i8 int32
	var d7, h, d8, U, i9, ja, d9, bB, ea, bC, eb, ec, jb, jc, jd, je int32
	var jf, jg, ed, jh, ji, r, ee, jj, jk, jl, jm, jn, bD, ef, jo, jp int32
	var jq, bE, jr, js, jt, ju, eg, I, jv, jw, eh, jx, ei, ej, i, ek int32
	var V, jy, jz, el, bF, em, bG, en, eo, jA, jB, jC, jD, jE, jF, ep int32
	var jG, jH, s, eq, jI, jJ, jK, jL, jM, bH, er, jN, jO, jP, bI, jQ int32
	var jR, es, jS, jT, et, jU, jV, jW, jX, bJ, jY, jZ, j0, j1, eu, ev int32
	var ew, j2, u, bK, j3 int32
	var ex, ey, ez, eA, j4, eB, j5, eC, eD, eE, ar, bL, eF, eG, as, W int64
	var bM, j6, j7 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = hb, hk, h2, ib, is, iB, iV, i4, ji, jr, jH, jQ
	at = 0
	eH = m.G0
	b = eH - 256
	m.G0 = b
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	bN = *(*int32)(unsafe.Add(a, uint32(eJ+56)))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+28)))
	X = eL & 64
	bO = int32(uint32(X) >> 6)
	bP = *(*int32)(unsafe.Add(a, uint32(bN+bO<<2)+924))
	if bP != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	bR = Fn5554(m, bN+920, l0, bO)
	a = m.M
	c = m.StepsLeft
	au = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	if bR == 0 {
		eu = bS
		ev = at
		ew = au
		goto L
	}
	J = au
	bT = b + 156
M:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	bU = Fn1193(m, l0, x, bT)
	a = m.M
	c = m.StepsLeft
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eN
	if bU == 0 {
		bJ = at
		goto A
	}
	if x != 0 {
		goto N
	}
	cd = b + 136
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ce
	cf = b + 112
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 124
	if X != 0 {
		goto P
	}
	cM = cf
Q:
	cN = b + 100
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	gI = *(*int32)(unsafe.Add(a, uint32(cP)+80))
	if gI == cO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	a9 = b + 160
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	gJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	m.StepsLeft = c - 1
	cR = Fn2279(m, l0, b+168)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR
	gL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM
	if cR == 0 {
		goto l
	}
	cS = 48
	if gK&cS != cS {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cT = b + 44
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358704
	cU = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cU
	al = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(gP)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = an
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cU
	cW = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+235)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 28
	m.StepsLeft = c - 1
	gQ = Fn6680(m, a9, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cW
	gR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	cX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cX != 0 {
		goto R
	}
S:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if gQ != 0 {
		goto T
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358724
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dk == al {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, dk)
	a = m.M
	c = m.StepsLeft
l:
	es = 0
U:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jT
	et = es
V:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jX
	bJ = et
A:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eu = j1
	ev = bJ
	ew = j0
L:
	*(*int32)(unsafe.Add(a, uint32(ew))) = eu
	m.G0 = b + 256
	m.StepsLeft = c
	return ev
e:
	j2 = m.G0
	u = j2 - 1056
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8579281
	bK = u + 32
	m.StepsLeft = c - 1
	Fn3720(m, bK, 8452071, u+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	j3 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = c - 1
	Fn973(m, j3, 8631474, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = bK
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	bQ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bQ
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eM
	J = bQ
	bT = b + 156
	goto M
N:
	eO = m.G1
	bV = eO + 172
	Y = -1
	Z = 8
	K = at
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = K << 3
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bW = av + eP
	aw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if aw < 0 {
		goto X
	}
	aB = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	m.StepsLeft = c - 1
	aC = Fn5972(m, l0, e5, aw, e6-aw, aB)
	a = m.M
	c = m.StepsLeft
	if aC == aB {
		bJ = aB
		goto A
	}
	aD = K + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	b2 = e7 - 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if uint32(aD) < uint32(b3) {
		goto Y
	}
	b6 = b2
Z:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = aD
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(b8-16)))
	*(*int64)(unsafe.Add(a, uint32(b8+av))) = base.I64_extend_i32_u(aC) | -489626271744
	j = *(*int32)(unsafe.Add(a, uint32(aC&-1048576)))
	if j != 0 {
		goto aa
	}
ab:
	aL = aD
ac:
	if aL != x {
		Y = Y - 1
		Z = Z + 8
		K = aL
		goto W
	}
	fs = *(*int32)(unsafe.Add(a, uint32(n)))
	cd = fs
	goto O
X:
	ax = K + 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bX = eQ - 16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if uint32(ax) < uint32(bY) {
		goto ad
	}
	b1 = bX
ae:
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = ax
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	*(*int64)(unsafe.Add(a, uint32(e4+av))) = -523986010112
	aL = ax
	goto ac
ad:
	az = Z
	bZ = bY + Y
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ex = *(*int64)(unsafe.Add(a, uint32(eR+az)))
	if uint64(ex) < 18446743571198377984 {
		goto f
	}
	L = base.I32_wrap_i64(ex)
	aa = L & -1048576
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eS != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if eT == 0 {
		goto f
	}
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(eU)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto f
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if eV == 1 {
		goto ag
	}
ah:
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<2)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	Fn3508(m, eZ, L, e1)
	a = m.M
	c = m.StepsLeft
f:
	b0 = bZ - 1
	if b0 != 0 {
		az = az + 8
		bZ = b0
		goto af
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	b1 = e2 - 16
	goto ae
ag:
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+68))
	eY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if eX != eY {
		goto f
	}
	goto ah
Y:
	aF = Z
	b4 = Y + b3
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ey = *(*int64)(unsafe.Add(a, uint32(e8+aF)))
	if uint64(ey) < 18446743571198377984 {
		goto g
	}
	N = base.I32_wrap_i64(ey)
	ab = N & -1048576
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e9 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if fa == 0 {
		goto g
	}
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(fb)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto g
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if fc == 1 {
		goto aj
	}
ak:
	fg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh<<2)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	Fn3508(m, fg, N, fi)
	a = m.M
	c = m.StepsLeft
g:
	b5 = b4 - 1
	if b5 != 0 {
		aF = aF + 8
		b4 = b5
		goto ai
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	b6 = fj - 16
	goto Z
aj:
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+68))
	ff = *(*int32)(unsafe.Add(a, uint32(bV)))
	if fe != ff {
		goto g
	}
	goto ak
aa:
	ac = 1
	v = int32(uint32(fk)>>21) + K
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	aH = b7 | ac
	if b9 != aH {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(v) < uint32(y) {
		goto al
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cb = fm + y
	if uint32(cb) < uint32(v) {
		goto n
	}
	aI = v + ac
	aJ = cb
am:
	if uint32(v) < uint32(y) {
		goto an
	}
	aK = y
ao:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aK
	if uint32(aI) < uint32(aJ) {
		goto ap
	}
	cc = aI
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = cc - aK
ar:
	goto ab
n:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if fn != 1 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if fo != 0 {
		goto o
	}
	if b9 != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aH
	fq = *(*int32)(unsafe.Add(a, uint32(j)+172))
	fr = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(fq) < uint32(fr) {
		goto o
	}
	m.StepsLeft = c - 1
	Fn3388(m, j, 21)
	a = m.M
	c = m.StepsLeft
o:
	goto ar
al:
	ca = v + ac
	if uint32(ca) < uint32(y) {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aI = ca
	aJ = fl + y
	goto am
an:
	aK = v
	goto ao
ap:
	cc = aJ
	goto aq
au:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = c - 1
	fp = Fn1126(m, j+160, j+188)
	a = m.M
	c = m.StepsLeft
	if fp == 0 {
		goto au
	}
	goto at
p:
	iF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j6 = int64(*(*uint32)(unsafe.Add(a, uint32(iF))))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iG = *(*int32)(unsafe.Add(a, uint32(bw)))
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(iG)+4)))
	if iH&1984 != 0 {
		goto av
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	dU = iI
aw:
	*(*int64)(unsafe.Add(a, uint32(dU))) = j6 | -541165879296
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(G)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	dW = int32(uint32(iK)>>6) & 31
	if 2 <= uint32(dW) {
		goto ax
	}
	iL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dX = iL + (1-dW)<<3
ay:
	*(*int64)(unsafe.Add(a, uint32(dX))) = base.I64_extend_i32_u(dV) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(dV&-1048576)))
	if g == 0 {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dY != G {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 2 <= uint32(aq) {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(g)+196))
	dZ = iN + aq
	if dZ == 0 {
		goto q
	}
	bx = dZ
aA:
	d0 = base.B2i32(aq != 0)
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = d0
	d1 = 2
	if uint32(bx) <= uint32(d1) {
		goto aB
	}
	d2 = bx
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = d2 - d0
h:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i6 = *(*int32)(unsafe.Add(a, uint32(H)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	d6 = int32(uint32(i7)>>6) & 31
	if 3 <= uint32(d6) {
		goto aD
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d7 = i8 + (2-d6)<<3
aE:
	*(*int64)(unsafe.Add(a, uint32(d7))) = base.I64_extend_i32_u(bA) | -498216206336
	h = *(*int32)(unsafe.Add(a, uint32(bA&-1048576)))
	if h == 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if d8 != H {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 3 <= uint32(U) {
		goto aF
	}
	ja = *(*int32)(unsafe.Add(a, uint32(h)+196))
	d9 = ja + U
	if uint32(d9) < 2 {
		goto r
	}
	bB = d9
aG:
	ea = 2
	if uint32(ea) <= uint32(U) {
		goto aH
	}
	bC = U
aI:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bC
	eb = 3
	if uint32(bB) <= uint32(eb) {
		goto aJ
	}
	ec = bB
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ec - bC
b:
	jt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+28)))
	if ju&64 == 0 {
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jv = *(*int32)(unsafe.Add(a, uint32(I)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	eh = int32(uint32(jw)>>6) & 31
	if 4 <= uint32(eh) {
		goto aL
	}
	jx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ei = 3
	ej = jx + (ei-eh)<<(uint(ei)%32)
aM:
	*(*int64)(unsafe.Add(a, uint32(ej))) = base.I64_extend_i32_u(eg) | -498216206336
	i = *(*int32)(unsafe.Add(a, uint32(eg&-1048576)))
	if i == 0 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ek != I {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if 4 <= uint32(V) {
		goto aN
	}
	jz = *(*int32)(unsafe.Add(a, uint32(i)+196))
	el = jz + V
	if uint32(el) < 3 {
		goto s
	}
	bF = el
aO:
	em = 3
	if uint32(em) <= uint32(V) {
		goto aP
	}
	bG = V
aQ:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bG
	en = 4
	if uint32(bF) <= uint32(en) {
		goto aR
	}
	eo = bF
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = eo - bG
c:
	j7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = j7 | -498216206336
	es = 1
	goto U
B:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 160
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -523986010112
	dm = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if do != 0 {
		goto aT
	}
	dS = dl
	dT = dm
aU:
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS
	goto p
m:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	et = 0
	goto V
aV:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH
	goto m
P:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(fu+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+932))
	if ch != 0 {
		goto aX
	}
	m.StepsLeft = c - 1
	ci = Fn5554(m, cg+920, l0, 2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fw
	if ci == 0 {
		goto m
	}
	cj = b + 168
aY:
	m.StepsLeft = c - 1
	ck = Fn1193(m, l0, x, cj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+80))
	if fx != 0 {
		goto aZ
	}
a0:
	if x != 0 {
		goto a1
	}
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	cM = gH
	goto Q
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fv = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fv
	cj = b + 168
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	fy = *(*int32)(unsafe.Add(a, uint32(cl)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	m.StepsLeft = c - 1
	ad = Fn2279(m, l0, b+48)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if ad == 0 {
		goto aW
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fA = *(*int32)(unsafe.Add(a, uint32(ae)))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+4)))
	if fB&1984 != 0 {
		goto a3
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cm = fC
a4:
	*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_extend_i32_u(ad) | -498216206336
	k = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if k != 0 {
		goto a5
	}
a6:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	goto a0
a3:
	cm = ae + 16
	goto a4
a5:
	z = 0
	cn = *(*int32)(unsafe.Add(a, uint32(k)+188))
	aM = ae | z
	if cn != aM {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(z) < uint32(A) {
		goto a7
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cp = fE + A
	if uint32(cp) < uint32(z) {
		goto t
	}
	aN = 1
	aO = cp
a8:
	if uint32(z) < uint32(A) {
		goto a9
	}
	aP = A
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aP
	if uint32(aN) < uint32(aO) {
		goto bb
	}
	cq = aN
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cq - aP
bd:
	goto a6
t:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if fF != 1 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aM&-1048576)))
	if fG != 0 {
		goto u
	}
	if cn != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aM
	fI = *(*int32)(unsafe.Add(a, uint32(k)+172))
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(fI) < uint32(fJ) {
		goto u
	}
	m.StepsLeft = c - 1
	Fn3388(m, k, 21)
	a = m.M
	c = m.StepsLeft
u:
	goto bd
a7:
	co = 1
	if uint32(co) < uint32(A) {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(k)+196))
	aN = co
	aO = fD + A
	goto a8
a9:
	aP = z
	goto ba
bb:
	cq = aO
	goto bc
bg:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = c - 1
	fH = Fn1126(m, k+160, k+188)
	a = m.M
	c = m.StepsLeft
	if fH == 0 {
		goto bg
	}
	goto bf
a1:
	fM = m.G1
	aQ = fM + 172
	af = 8
	O = 0
	ag = -1
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = O << 3
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aS = aR + fN
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fO < 0 {
		goto bi
	}
	aX = 0
	m.StepsLeft = c - 1
	t = Fn1181(m, l0, 2, aX, aX)
	a = m.M
	c = m.StepsLeft
	if t == aX {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cw = f4 - 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if 3 <= uint32(cx) {
		goto bj
	}
	cA = cw
bk:
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = 2
	gh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(aS))))
	eB = -541165879296
	*(*int64)(unsafe.Add(a, uint32(gh))) = j4 | eB
	gi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j5 = int64(*(*uint32)(unsafe.Add(a, uint32(aS)+4)))
	*(*int64)(unsafe.Add(a, uint32(gi)+8)) = j5 | eB
	a0 = O + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	cB = gj - 16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if uint32(a0) < uint32(cC) {
		goto bl
	}
	cF = cB
bm:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = a0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(cH-16)))
	*(*int64)(unsafe.Add(a, uint32(cH+aR))) = base.I64_extend_i32_u(t) | -498216206336
	l = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if l != 0 {
		goto bn
	}
bo:
	a8 = a0
bp:
	if a8 != x {
		af = af + 8
		O = a8
		ag = ag - 1
		goto bh
	}
	goto a2
bi:
	aT = O + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fP = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	cr = fP - 16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if uint32(aT) < uint32(cs) {
		goto bq
	}
	cv = cr
br:
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = aT
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int64)(unsafe.Add(a, uint32(f3+aR))) = -523986010112
	a8 = aT
	goto bp
bq:
	aV = af
	ct = cs + ag
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ez = *(*int64)(unsafe.Add(a, uint32(fQ+aV)))
	if uint64(ez) < 18446743571198377984 {
		goto i
	}
	P = base.I32_wrap_i64(ez)
	ah = P & -1048576
	fR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fR != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	fS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if fS == 0 {
		goto i
	}
	fT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(P)>>6)&16380-192)))))
	if int32(uint32(fT)>>(uint(int32(uint32(P)>>3))%32))&1 != 0 {
		goto i
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if fU == 1 {
		goto bt
	}
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(P&-4096)+4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ<<2)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	Fn3508(m, fY, P, f0)
	a = m.M
	c = m.StepsLeft
i:
	cu = ct - 1
	if cu != 0 {
		aV = aV + 8
		ct = cu
		goto bs
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	cv = f1 - 16
	goto br
bt:
	fV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+68))
	fX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fW != fX {
		goto i
	}
	goto bu
bj:
	aY = 16
	cy = cx - 2
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eA = *(*int64)(unsafe.Add(a, uint32(f5+aY)))
	if uint64(eA) < 18446743571198377984 {
		goto j
	}
	Q = base.I32_wrap_i64(eA)
	ai = Q & -1048576
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f6 != 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	f7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if f7 == 0 {
		goto j
	}
	f8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(Q)>>6)&16380-192)))))
	if int32(uint32(f8)>>(uint(int32(uint32(Q)>>3))%32))&1 != 0 {
		goto j
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if f9 == 1 {
		goto bw
	}
bx:
	gd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(Q&-4096)+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge<<2)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	Fn3508(m, gd, Q, gf)
	a = m.M
	c = m.StepsLeft
j:
	cz = cy - 1
	if cz != 0 {
		aY = aY + 8
		cy = cz
		goto bv
	}
	gg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = gg - 16
	goto bk
bw:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+68))
	gc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gb != gc {
		goto j
	}
	goto bx
bl:
	a2 = af
	cD = cC + ag
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	eC = *(*int64)(unsafe.Add(a, uint32(gk+a2)))
	if uint64(eC) < 18446743571198377984 {
		goto k
	}
	R = base.I32_wrap_i64(eC)
	aj = R & -1048576
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if gl != 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+8))))
	if gm == 0 {
		goto k
	}
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(R)>>6)&16380-192)))))
	if int32(uint32(gn)>>(uint(int32(uint32(R)>>3))%32))&1 != 0 {
		goto k
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if gp == 1 {
		goto bz
	}
bA:
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu<<2)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	Fn3508(m, gt, R, gv)
	a = m.M
	c = m.StepsLeft
k:
	cE = cD - 1
	if cE != 0 {
		a2 = a2 + 8
		cD = cE
		goto by
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	cF = gw - 16
	goto bm
bz:
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+68))
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gr != gs {
		goto k
	}
	goto bA
bn:
	ak = 1
	w = int32(uint32(gx)>>21) + O
	cI = *(*int32)(unsafe.Add(a, uint32(l)+188))
	a4 = cG | ak
	if cI != a4 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(w) < uint32(B) {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cK = gz + B
	if uint32(cK) < uint32(w) {
		goto v
	}
	a5 = w + ak
	a6 = cK
bC:
	if uint32(w) < uint32(B) {
		goto bD
	}
	a7 = B
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = a7
	if uint32(a5) < uint32(a6) {
		goto bF
	}
	cL = a5
bG:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cL - a7
bH:
	goto bo
v:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if gA != 1 {
		goto w
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a4&-1048576)))
	if gB != 0 {
		goto w
	}
	if cI != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = a4
	gD = *(*int32)(unsafe.Add(a, uint32(l)+172))
	gE = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(gD) < uint32(gE) {
		goto w
	}
	m.StepsLeft = c - 1
	Fn3388(m, l, 21)
	a = m.M
	c = m.StepsLeft
w:
	goto bH
bB:
	cJ = w + ak
	if uint32(cJ) < uint32(B) {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l)+196))
	a5 = cJ
	a6 = gy + B
	goto bC
bD:
	a7 = w
	goto bE
bF:
	cL = a6
	goto bG
bK:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = c - 1
	gC = Fn1126(m, l+160, l+188)
	a = m.M
	c = m.StepsLeft
	if gC == 0 {
		goto bK
	}
	goto bJ
R:
	m.StepsLeft = c - 1
	Fn1062(m, cX)
	a = m.M
	c = m.StepsLeft
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 48
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gV
	cY = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	gW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gW != 0 {
		goto bL
	}
	dh = cZ
	di = cY
bM:
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	hw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358724
	hA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dj == al {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, dj)
	a = m.M
	c = m.StepsLeft
	goto p
bL:
	c0 = b + 120
	c1 = b + 108
	ao = b + 24
	c2 = b + 160 | 4
	c3 = b + 176
	ap = 0
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = ap << 2
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gY = *(*int32)(unsafe.Add(a, uint32(ba+gX)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+88))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+84))
	gZ = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if c4 == gZ {
		goto bO
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	c7 = ap + 1
	if uint32(c7) < uint32(c4) {
		goto bP
	}
	c8 = S + 80
bQ:
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bc = *(*int32)(unsafe.Add(a, uint32(ba+c6)))
	if c9 == bc {
		goto aV
	}
	if bb != 0 {
		goto bR
	}
	bd = 4
bS:
	g2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	be = bd
	da = c9 - bc
bT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	db = *(*int32)(unsafe.Add(a, uint32(be)))
	ar = *(*int64)(unsafe.Add(a, uint32(g4+db<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	if ar&-4294967296 != -523986010112 {
		bf = db
		bL = ar
		goto C
	}
	dc = da - 1
	if dc != 0 {
		be = be + 4
		da = dc
		goto bT
	}
	bf = g2
	bL = ar
C:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = -1
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 0
	g6 = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(g6)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g5
	dd = b + 252
	m.StepsLeft = c - 1
	g7 = Fn7000(m, l0, c1, ao, c3, dd)
	a = m.M
	c = m.StepsLeft
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	if g7 == 0 {
		goto x
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ha != 0 {
		goto bU
	}
	if X == 0 {
		goto D
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	eF = *(*int64)(unsafe.Add(a, uint32(hd+bf<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = -1
	he = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 0
	hf = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(hf)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = he
	de = b + 252
	m.StepsLeft = c - 1
	hg = Fn7000(m, l0, c0, ao, c3, de)
	a = m.M
	c = m.StepsLeft
	hh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hg == 0 {
		goto x
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hj == 0 {
		goto D
	}
	m.StepsLeft = c - 1
	hk = Fn1070(m, de, l0, c0, ao)
	a = m.M
	c = m.StepsLeft
x:
	hl = *(*int32)(unsafe.Add(a, uint32(b)))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358724
	hr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	df = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if df == al {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, df)
	a = m.M
	c = m.StepsLeft
	goto l
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = hv
	di = hu
	goto bM
bO:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bb+ba)))
	eE = *(*int64)(unsafe.Add(a, uint32(g1+c5<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eE
	bf = c5
	bL = eE
	goto C
bP:
	c8 = c6 + c7<<2
	goto bQ
bR:
	bd = bb + bc<<2
	goto bS
D:
	dg = ap + 1
	ht = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(dg) < uint32(ht) {
		ap = dg
		goto bN
	}
	goto bV
bU:
	m.StepsLeft = c - 1
	hb = Fn1070(m, dd, l0, c1, ao)
	a = m.M
	c = m.StepsLeft
	goto x
aT:
	T = dn
	d = 0
	bg = do
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)+88))
	hK = *(*int32)(unsafe.Add(a, uint32(T)+80))
	if bg == hK {
		goto bX
	}
	dq = *(*int32)(unsafe.Add(a, uint32(T)+92))
	dr = d + 1
	if uint32(dr) < uint32(bg) {
		goto bY
	}
	ds = T + 80
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bi = *(*int32)(unsafe.Add(a, uint32(dq+d<<2)))
	if dt == bi {
		goto b0
	}
	if bh != 0 {
		goto b1
	}
	bj = 4
b2:
	hN = *(*int32)(unsafe.Add(a, uint32(bj)))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bk = bj
	du = dt - bi
b3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bk)))
	as = *(*int64)(unsafe.Add(a, uint32(hP+dv<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	if as&-4294967296 != -523986010112 {
		bl = dv
		W = as
		goto E
	}
	dw = du - 1
	if dw != 0 {
		bk = bk + 4
		du = dw
		goto b3
	}
	bl = hN
	W = as
E:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	dx = int32(uint32(hR)>>6) & 31
	if uint32(d) < uint32(dx) {
		goto b4
	}
	hS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dy = hS + (d-dx)<<3
b5:
	*(*int64)(unsafe.Add(a, uint32(dy))) = W
	if uint64(W) < 18446743571198377984 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W)&-1048576)))
	if e == 0 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if dz != C {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(d) < uint32(D) {
		goto b6
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+196))
	dB = hU + D
	if uint32(dB) < uint32(d) {
		goto y
	}
	bm = d + 1
	bn = dB
b7:
	if uint32(d) < uint32(D) {
		goto b8
	}
	bo = D
b9:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = bo
	if uint32(bm) < uint32(bn) {
		goto ca
	}
	dC = bm
cb:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = dC - bo
d:
	if X == 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ig = *(*int32)(unsafe.Add(a, uint32(E)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	dG = int32(uint32(ih)>>6) & 31
	if uint32(d) < uint32(dG) {
		goto cc
	}
	ii = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dH = ii + (d-dG)<<3
cd:
	bM = *(*int64)(unsafe.Add(a, uint32(ie+bl<<3)))
	*(*int64)(unsafe.Add(a, uint32(dH))) = bM
	if uint64(bM) < 18446743571198377984 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bM)&-1048576)))
	if f == 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if dI != E {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(d) < uint32(F) {
		goto ce
	}
	ik = *(*int32)(unsafe.Add(a, uint32(f)+196))
	dK = ik + F
	if uint32(dK) < uint32(d) {
		goto z
	}
	br = dK
	bs = d + 1
cf:
	if uint32(d) < uint32(F) {
		goto cg
	}
	bt = F
ch:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bt
	if uint32(bs) < uint32(br) {
		goto ci
	}
	dL = bs
cj:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = dL - bt
a:
	dP = d + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+84))
	if uint32(dP) < uint32(dR) {
		T = dQ
		d = dP
		bg = dR
		goto bW
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dS = iD
	dT = iE
	goto aU
ck:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	goto ck
bX:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bh+d<<2)))
	eG = *(*int64)(unsafe.Add(a, uint32(hM+dp<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eG
	bl = dp
	W = eG
	goto E
bY:
	ds = dq + dr<<2
	goto bZ
b1:
	bj = bh + bi<<2
	goto b2
b4:
	dy = C + d<<3 + 16
	goto b5
y:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if hV != 1 {
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if hW != 0 {
		goto d
	}
	if dz != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = C
	hY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(hY) < uint32(hZ) {
		goto d
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if h0 == 0 {
		goto cn
	}
co:
	o = *(*int32)(unsafe.Add(a, uint32(e)+256))
	dE = *(*int32)(unsafe.Add(a, uint32(o)+144))
	h3 = *(*int32)(unsafe.Add(a, uint32(dE)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+968))
	if h4 == 3 {
		goto F
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if h5 != 99 {
		goto F
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bp = h7 - 1
	dF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(dF) <= uint32(bp) {
		goto cp
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+bp<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(o))) = h9 - -1048576
	ia = *(*int32)(unsafe.Add(a, uint32(dE)))
	bq = *(*int32)(unsafe.Add(a, uint32(ia)+68))
	ib = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bq)+1260)), base.Ui32(int32(1))))
	ic = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bq)+1276)), uint32(ic))
	m.StepsLeft = c - 1
	Fn7353(m, bq)
	a = m.M
	c = m.StepsLeft
F:
	goto d
b6:
	dA = d + 1
	if uint32(dA) < uint32(D) {
		goto y
	}
	hT = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bm = dA
	bn = hT + D
	goto b7
b8:
	bo = d
	goto b9
ca:
	dC = bn
	goto cb
cl:
	m.StepsLeft = c - 1
	hX = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if hX == 0 {
		goto e
	}
	goto cm
cn:
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(dD)
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	h2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h1)+2284)), base.Ui32(dD)))
	goto co
cp:
	m.StepsLeft = c - 1
	Fn10874(m, bp, dF)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	dH = E + d<<3 + 16
	goto cd
z:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if il != 1 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if im != 0 {
		goto a
	}
	if dI != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = E
	io = *(*int32)(unsafe.Add(a, uint32(f)+172))
	ip = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(io) < uint32(ip) {
		goto a
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if iq == 0 {
		goto cs
	}
ct:
	p = *(*int32)(unsafe.Add(a, uint32(f)+256))
	dN = *(*int32)(unsafe.Add(a, uint32(p)+144))
	it = *(*int32)(unsafe.Add(a, uint32(dN)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+968))
	if iu == 3 {
		goto G
	}
	iv = *(*int32)(unsafe.Add(a, uint32(p)+204))
	if iv != 99 {
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p)+208)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bu = ix - 1
	dO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(dO) <= uint32(bu) {
		goto cu
	}
	iy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy+bu<<2)))
	*(*int32)(unsafe.Add(a, uint32(p)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(p))) = iz - -1048576
	iA = *(*int32)(unsafe.Add(a, uint32(dN)))
	bv = *(*int32)(unsafe.Add(a, uint32(iA)+68))
	iB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bv)+1260)), base.Ui32(int32(1))))
	iC = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bv)+1276)), uint32(iC))
	m.StepsLeft = c - 1
	Fn7353(m, bv)
	a = m.M
	c = m.StepsLeft
G:
	goto a
ce:
	dJ = d + 1
	if uint32(dJ) < uint32(F) {
		goto z
	}
	ij = *(*int32)(unsafe.Add(a, uint32(f)+196))
	br = ij + F
	bs = dJ
	goto cf
cg:
	bt = d
	goto ch
ci:
	dL = br
	goto cj
cq:
	m.StepsLeft = c - 1
	in = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if in == 0 {
		goto e
	}
	goto cr
cs:
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(dM)
	ir = *(*int32)(unsafe.Add(a, uint32(f)+252))
	is = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ir)+2284)), base.Ui32(dM)))
	goto ct
cu:
	m.StepsLeft = c - 1
	Fn10874(m, bu, dO)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dU = bw + 16
	goto aw
ax:
	dX = G + 24
	goto ay
q:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if iO != 1 {
		goto h
	}
	iP = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if iP != 0 {
		goto h
	}
	if dY != 0 {
		goto cv
	}
cw:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = G
	iR = *(*int32)(unsafe.Add(a, uint32(g)+172))
	iS = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(iR) < uint32(iS) {
		goto h
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if iT == 0 {
		goto cx
	}
cy:
	q = *(*int32)(unsafe.Add(a, uint32(g)+256))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+144))
	iW = *(*int32)(unsafe.Add(a, uint32(d4)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+968))
	if iX == 3 {
		goto H
	}
	iY = *(*int32)(unsafe.Add(a, uint32(q)+204))
	if iY != 99 {
		goto H
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	by = i0 - 1
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(d5) <= uint32(by) {
		goto cz
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1+by<<2)))
	*(*int32)(unsafe.Add(a, uint32(q)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(q))) = i2 - -1048576
	i3 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bz = *(*int32)(unsafe.Add(a, uint32(i3)+68))
	i4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bz)+1260)), base.Ui32(int32(1))))
	i5 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bz)+1276)), uint32(i5))
	m.StepsLeft = c - 1
	Fn7353(m, bz)
	a = m.M
	c = m.StepsLeft
H:
	goto h
az:
	if aq != 2 {
		goto q
	}
	iM = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bx = iM + 2
	goto aA
aB:
	d2 = d1
	goto aC
cv:
	m.StepsLeft = c - 1
	iQ = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if iQ == 0 {
		goto e
	}
	goto cw
cx:
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(d3)
	iU = *(*int32)(unsafe.Add(a, uint32(g)+252))
	iV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iU)+2284)), base.Ui32(d3)))
	goto cy
cz:
	m.StepsLeft = c - 1
	Fn10874(m, by, d5)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	d7 = H + 32
	goto aE
r:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if jb != 1 {
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if jc != 0 {
		goto b
	}
	if d8 != 0 {
		goto cA
	}
cB:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = H
	je = *(*int32)(unsafe.Add(a, uint32(h)+172))
	jf = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(je) < uint32(jf) {
		goto b
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if jg == 0 {
		goto cC
	}
cD:
	r = *(*int32)(unsafe.Add(a, uint32(h)+256))
	ee = *(*int32)(unsafe.Add(a, uint32(r)+144))
	jj = *(*int32)(unsafe.Add(a, uint32(ee)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+968))
	if jk == 3 {
		goto I
	}
	jl = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if jl != 99 {
		goto I
	}
	jm = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bD = jn - 1
	ef = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(ef) <= uint32(bD) {
		goto cE
	}
	jo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+bD<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(r))) = jp - -1048576
	jq = *(*int32)(unsafe.Add(a, uint32(ee)))
	bE = *(*int32)(unsafe.Add(a, uint32(jq)+68))
	jr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bE)+1260)), base.Ui32(int32(1))))
	js = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bE)+1276)), uint32(js))
	m.StepsLeft = c - 1
	Fn7353(m, bE)
	a = m.M
	c = m.StepsLeft
I:
	goto b
aF:
	if U != 3 {
		goto r
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bB = i9 + 3
	goto aG
aH:
	bC = ea
	goto aI
aJ:
	ec = eb
	goto aK
cA:
	m.StepsLeft = c - 1
	jd = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if jd == 0 {
		goto e
	}
	goto cB
cC:
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(ed)
	jh = *(*int32)(unsafe.Add(a, uint32(h)+252))
	ji = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jh)+2284)), base.Ui32(ed)))
	goto cD
cE:
	m.StepsLeft = c - 1
	Fn10874(m, bD, ef)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ej = I + 40
	goto aM
s:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if jA != 1 {
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if jB != 0 {
		goto c
	}
	if ek != 0 {
		goto cF
	}
cG:
	*(*int64)(unsafe.Add(a, uint32(i)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = I
	jD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	jE = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(jD) < uint32(jE) {
		goto c
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if jF == 0 {
		goto cH
	}
cI:
	s = *(*int32)(unsafe.Add(a, uint32(i)+256))
	eq = *(*int32)(unsafe.Add(a, uint32(s)+144))
	jI = *(*int32)(unsafe.Add(a, uint32(eq)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+968))
	if jJ == 3 {
		goto J
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)+204))
	if jK != 99 {
		goto J
	}
	jL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s)+208)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bH = jM - 1
	er = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(er) <= uint32(bH) {
		goto cJ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+bH<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(s))) = jO - -1048576
	jP = *(*int32)(unsafe.Add(a, uint32(eq)))
	bI = *(*int32)(unsafe.Add(a, uint32(jP)+68))
	jQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bI)+1260)), base.Ui32(int32(1))))
	jR = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bI)+1276)), uint32(jR))
	m.StepsLeft = c - 1
	Fn7353(m, bI)
	a = m.M
	c = m.StepsLeft
J:
	goto c
aN:
	if V != 4 {
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bF = jy + 4
	goto aO
aP:
	bG = em
	goto aQ
aR:
	eo = en
	goto aS
cF:
	m.StepsLeft = c - 1
	jC = Fn1126(m, i+160, i+188)
	a = m.M
	c = m.StepsLeft
	if jC == 0 {
		goto e
	}
	goto cG
cH:
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(ep)
	jG = *(*int32)(unsafe.Add(a, uint32(i)+252))
	jH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jG)+2284)), base.Ui32(ep)))
	goto cI
cJ:
	m.StepsLeft = c - 1
	Fn10874(m, bH, er)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2864(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i6, z, e7, i7, i8, i9, ce, ja, j, ad, e8, e9, jb, fa, fb int32
	var cf, jc, jd, fc, je, n, cg, jf, aO, jg, jh, aP, ch, ci, cj, ji int32
	var jj, ck, jk, jl, e, jm, jn, jo, cl, fd, fe, jp, ff, fg, fh, jq int32
	var fi, jr, fj, fk, js, fl, fm, fn, jt, ju, T, fo, aQ, fp, fq, fr int32
	var fs, jv, ft, jw, fu, aR, fv, jx, aS, jy, jz, aT, cm, cn, co, jA int32
	var jB, cp, jC, jD, jE, fw, cq, cr, fx, fy, jF, aU, jG, fz, fA, fB int32
	var al, fC, jH, fD, jI, cs, aV, jJ, jK, aW, ct, cu, cv, jL, jM, cw int32
	var jN, jO, A, jP, fE, jQ, jR, fF, am, jS, B, jT, fG, jU, jV, cx int32
	var cy, jW, jX, jY, jZ, j0, cz, j1, j2, fH, aX, j3, j4, aY, cA, cB int32
	var cC, j5, j6, cD, j7, j8, C, j9, ka, kb, kc, fI, kd, fJ, cE, ke int32
	var kf, aZ, kg, kh, a0, cF, cG, cH, ki, kj, cI, kk, kl, O, km, kn int32
	var ko, kp, kq, fK, fL, kr, fM, fN, ks, kt, fO, ku, cJ, kv, f, P int32
	var kw, a1, kx, ky, a2, cK, cL, cM, kz, kA, cN, kB, kC, g, kD, fP int32
	var kE, kF, Q, cO, an, fQ, cP, fR, fS, kG, fT, fU, fV, kH, kI, ae int32
	var a3, fW, cQ, kJ, fX, fY, fZ, kK, f0, kL, f1, cR, f2, kM, a4, kN int32
	var kO, a5, cS, cT, cU, kP, kQ, cV, kR, kS, kT, f3, cW, cX, f4, f5 int32
	var kU, a6, kV, f6, f7, f8, ao, f9, kW, ga, kX, cY, a7, kY, kZ, a8 int32
	var cZ, c0, c1, k0, k1, c2, k2, k3, c3, k4, c4, k5, D, gb, gc, k6 int32
	var k7, gd, ge, k8, gf, gg, gh, k9, gi, la, gj, gk, lb, gl, gm, gn int32
	var lc, ld, af, gp, gq, gr, c5, le, gs, gt, gu, lf, gv, lg, gw, c6 int32
	var gx, lh, a9, li, lj, ba, c7, c8, c9, lk, ll, da, lm, ln, lo, gy int32
	var db, dc, gz, gA, lp, bb, lq, gB, gC, gD, ap, gE, lr, gF, gG, ls int32
	var dd, bc, lt, lu, bd, de, df, dg, lv, lw, dh, lx, ly, di, lz, dj int32
	var lA, gH, gI, lB, gJ, lC, gK, lD, gL, gM, gN, lE, gO, lF, gP, dk int32
	var gQ, lG, be, lH, lI, bf, dl, dm, dn, lJ, lK, do, lL, lM, dp, lN int32
	var gR, dq, dr, gS, gT, lO, bg, lP, gU, gV, gW, aq, gX, lQ, gY, lR int32
	var ds, bh, lS, lT, bi, dt, du, dv, lU, lV, dw, lW, lX, dx, lY, s int32
	var ar, gZ, lZ, l1, l2, l3, l4, g0, l5, dy, l6, l7, g1, bj, l8, l9 int32
	var bk, dz, dA, dB, ma, mb, dC, mc, md, t, me, mf, mg, mh, mi, g2 int32
	var g3, mj, g4, g5, g6, mk, ml, g7, g8, g9, ha, mm, hb, hc, mn, hd int32
	var mo, mp, he, mq, dD, hf, mr, ms, hg, dE, bl, mt, mu, mv, hh, mw int32
	var hi, mx, my, bm, mz, mA, bn, dF, dG, dH, mB, mC, dI, mD, mE, E int32
	var mF, hj, mG, mH, mI, mJ, mK, mL, hk, bo, d, as, dJ, mM, hl, at int32
	var mN, mO, au, dK, mP, bp, mQ, mR, mS, mT, hm, mU, mV, dL, mW, mX int32
	var hn, av, dM, mY, ho, mZ, hp, hq, aw, m0, hr, dN, m1, hs, m2, ht int32
	var m3, hu, ag, hv, m4, bq, m5, m6, br, dO, dP, dQ, m7, m8, dR, m9 int32
	var na, F, nb, hw, nc, nd, ne, nf, ng, nh, hx, bs, hy, ni, nj, u int32
	var nk, bt, dS, nl, nm, nn, hz, no, np, dT, nq, nr, dU, ns, nt, nu int32
	var bu, nv, nw, bv, dV, dW, dX, nx, ny, dY, nz, nA, G, nB, hA, nC int32
	var nD, nE, nF, nG, nH, hB, ah, dZ, nI, hC, nJ, hD, d0, hE, nK, hF int32
	var nL, bw, hG, d1, hH, nM, nN, hI, hJ, hK, nO, hL, nP, nQ, nR, hM int32
	var hN, ax, hO, d2, nS, hP, nT, nU, hQ, nV, hR, hS, k, U, V, o int32
	var ay, nW, az, nX, aA, nY, bx, nZ, by, hT, bz, d3, hU, hV, bA, d4 int32
	var n0, d5, bB, d6, d7, hW, hX, W, X, p, aB, n1, aC, n2, aD, n3 int32
	var bC, n4, bD, hY, bE, d8, hZ, h0, bF, d9, n5, ea, bG, eb, ec, h1 int32
	var n6, h2, n7, n8, n9, ed, H, h3, h4, oa, h5, h6, ob, h7, oc, od int32
	var h8, oe, I, of, bH, ee, og, oh, oi, h9, oj, ok, ef, ol, om, eg int32
	var on, oo, op, bI, oq, or, bJ, eh, ei, ej, os, ot, ek, ou, ov, J int32
	var ow, ia, ox, oy, oz, oA, oB, oC, ib, ai, ic, oD, bK, aE, el, oE int32
	var oF, oG, oH, oI, id, oJ, oK, em, oL, oM, oN, bL, oO, oP, bM, en int32
	var eo, ep, oQ, oR, eq, oS, oT, K, oU, ie, oV, oW, oX, oY, oZ, o0 int32
	var ig, aj, o1, o2, o3, L, aF, ih, ii, o4, ij, o5, o6, o7, o8, o9 int32
	var pa, pb, er, pc, pd, pe, bN, ik, pf, pg, il, ph, bO, pi, pj, bP int32
	var es, et, eu, pk, pl, ev, pm, pn, v, po, ew, pp, pq, pr, ps, pt int32
	var pu, im, bQ, ex, in, io, pv, pw, bR, ip, ey, ez, iq, px, py, pz int32
	var ir, pA, eA, pB, pC, pD, pE, R, is, eB, l, Y, q, aG, pF, aH int32
	var pG, aI, pH, bS, pI, bT, it, bU, eC, iu, iv, bV, eD, pJ, eE, bW int32
	var eF, eG, iw, ix, Z, aa, r, aJ, pK, aK, pL, aL, pM, bX, pN, bY int32
	var iy, bZ, eH, iz, iA, b0, eI, pO, eJ, b1, eK, eL, iB, pP, iC, pQ int32
	var pR, pS, eM, N, iD, iE, pT, iF, iG, pU, iH, pV, pW, iI, pX, iJ int32
	var iK, iL, pY, b2, pZ, p0, b3, eN, eO, eP, p1, p2, eQ, p3, p4, w int32
	var p5, eR, p6, p7, p8, p9, qa, qb, iM, iN, iO, b4, iP, qc, b5, qd int32
	var qe, b6, eS, eT, eU, qf, qg, eV, qh, qi, x, qj, eW, qk, ql, qm int32
	var qn, qo, qp, iQ, qq, iR, qr, qs, aM, eX, qt, b7, qu, qv, b8, eY int32
	var eZ, e0, qw, qx, e1, qy, qz, S, ab, qA, qB, qC, qD, iS, qE, aN int32
	var ac, qF, qG, iT, iU, qH, qI, qJ, qK, qL, b9, qM, qN, ca, e2, e3 int32
	var e4, qO, qP, e5, qQ, qR, y, qS, iV, qT, qU, qV, qW, qX, qY, iW int32
	var ak, iX, i, iY, h, cb, cc, qZ, cd, q0 int32
	var iZ, i0, q1, q2, i1, q3, q4, i2, q5, q6, i3, q7, q8, i4, q9, ra int64
	var e6, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, i5, rl int64
	_, _, _, _ = n0, n5, pJ, pO
	c = 0
	i6 = m.G0
	z = i6 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = c
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	if i7 == c {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 218, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = c
b:
	m.G0 = z + 16
	m.StepsLeft = b
	return h
k:
	qZ = m.G0
	cd = qZ - 16
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	m.StepsLeft = b - 1
	q0 = Fn10873(m, 8584077, cd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = q0
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ce = l0 + 628
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j = *(*int32)(unsafe.Add(a, uint32(ce+ja<<5)))
	ad = l0 + 948
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e8 != 0 {
		goto aU
	}
	cf = 0
	m.StepsLeft = b - 1
	jc = Fn3351(m, ad, z+12, cf)
	a = m.M
	b = m.StepsLeft
	if jc == cf {
		h = cf
		goto b
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	fc = jd
aV:
	switch fc&255 - 13 {
	case 0:
		goto aW
	default:
	case 16:
		goto aX
	case 21:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 40:
		goto a1
	case 44:
		goto a2
	case 50:
		goto a3
	case 88:
		goto a4
	}
	iY = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 204, iY, 1)
	a = m.M
	b = m.StepsLeft
	h = iY
	goto b
aR:
	i8 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+4)))
	if i9&2 != 0 {
		goto aT
	}
	goto aS
aU:
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e8 - e9
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fa = (jb + e9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fa
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fa<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(fb)
	fc = fb
	goto aV
aY:
	o3 = m.G0
	L = o3 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	aF = l0 + 948
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ih != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	o6 = Fn3351(m, aF, L+14, 1)
	a = m.M
	b = m.StepsLeft
	if o6 == 0 {
		i = c
		goto c
	}
a6:
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+40))
	m.StepsLeft = b - 1
	pa = Fn1766(m, o9, 536870991)
	a = m.M
	b = m.StepsLeft
	switch pa {
	case 0:
		i = c
		goto c
	case 1:
		goto a7
	default:
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	er = Fn3183(m, pb+240, 536870991)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = er
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, L, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	i = c
c:
	m.G0 = L + 16
	h = i
	goto b
a3:
	m.StepsLeft = b - 1
	o2 = Fn2881(m, l0, j, 4)
	a = m.M
	b = m.StepsLeft
	h = o2
	goto b
a0:
	m.StepsLeft = b - 1
	o1 = Fn2881(m, l0, j, 5)
	a = m.M
	b = m.StepsLeft
	h = o1
	goto b
a1:
	oD = m.G0
	bK = oD - 16
	m.G0 = bK
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = aE
	m.StepsLeft = b - 1
	el = Fn2861(m, l0, aE, aE, aE)
	a = m.M
	b = m.StepsLeft
	if el == aE {
		aj = c
		goto e
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+8))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+40))
	oH = *(*int32)(unsafe.Add(a, uint32(el)+16))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+20))
	id = *(*int32)(unsafe.Add(a, uint32(oI)+16))
	m.StepsLeft = b - 1
	oJ = Fn1766(m, oG, id)
	a = m.M
	b = m.StepsLeft
	switch oJ {
	case 0:
		aj = c
		goto e
	case 1:
		goto a9
	default:
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	em = Fn3183(m, oK+240, id)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = em
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, bK, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	aj = c
e:
	m.G0 = bK + 16
	h = aj
	goto b
a2:
	dZ = l0 + 624
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hC = dZ + nI<<5
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if nJ == 0 {
		goto x
	}
	hD = z + 14
	d0 = l0 + 88
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	hF = 0
	nL = *(*int32)(unsafe.Add(a, uint32(d0)+528))
	bw = nK - nL
	hG = bw + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if uint32(hG) < uint32(d1) {
		goto bb
	}
	hJ = hF
	hK = hF
bc:
	*(*uint8)(unsafe.Add(a, uint32(hD)+1)) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hJ)
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if nO == 0 {
		goto bd
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+14)))
	if nP == 0 {
		goto x
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+(nQ+1)&3<<5))))
	h2 = nR
be:
	if h2&255 != 29 {
		goto y
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	n8 = *(*int32)(unsafe.Add(a, uint32(ce+n7<<5)))
	n9 = m.G0
	ed = n9 - 16
	m.G0 = ed
	H = ad - 948
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+756))
	if h3 != 0 {
		goto bf
	}
	h6 = ed + 15
	m.StepsLeft = b - 1
	ob = Fn3351(m, ad, h6, 0)
	a = m.M
	b = m.StepsLeft
	if ob == 0 {
		goto z
	}
	h7 = h6
bg:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if oc == 29 {
		goto z
	}
	od = *(*int32)(unsafe.Add(a, uint32(H)+756))
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = od + h8
	oe = *(*int32)(unsafe.Add(a, uint32(H)+752))
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = (oe - h8) & 3
z:
	m.G0 = ed + 16
	I = 0
	of = m.G0
	bH = of - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = I
	m.StepsLeft = b - 1
	ee = Fn2848(m, l0, n8, I, I, 1)
	a = m.M
	b = m.StepsLeft
	if ee == I {
		ai = I
		goto f
	}
	og = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+40))
	h9 = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	oj = *(*int32)(unsafe.Add(a, uint32(h9)+60))
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(h9)+68)))
	if ok&6144 != 0 {
		goto bh
	}
	ef = oj
bi:
	m.StepsLeft = b - 1
	ol = Fn1766(m, oi, ef)
	a = m.M
	b = m.StepsLeft
	switch ol {
	case 0:
		ai = I
		goto f
	case 1:
		goto bj
	default:
	}
	om = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	eg = Fn3183(m, om+240, ef)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eg
	m.StepsLeft = b - 1
	Fn2644(m, l0, 213, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	ai = I
f:
	m.G0 = bH + 16
	h = ai
	goto b
aX:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nj = *(*int32)(unsafe.Add(a, uint32(ce+ni<<5)))
	u = 0
	nk = m.G0
	bt = nk - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = u
	m.StepsLeft = b - 1
	dS = Fn2848(m, l0, nj, u, u, u)
	a = m.M
	b = m.StepsLeft
	if dS == u {
		ah = u
		goto g
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+8))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	no = *(*int32)(unsafe.Add(a, uint32(hz)+60))
	np = int32(*(*uint16)(unsafe.Add(a, uint32(hz)+68)))
	if np&6144 != 0 {
		goto bl
	}
	dT = no
bm:
	m.StepsLeft = b - 1
	nq = Fn1766(m, nn, dT)
	a = m.M
	b = m.StepsLeft
	switch nq {
	case 0:
		ah = u
		goto g
	case 1:
		goto bn
	default:
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dU = Fn3183(m, nr+240, dT)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dU
	m.StepsLeft = b - 1
	Fn2644(m, l0, 213, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
	ah = u
g:
	m.G0 = bt + 16
	h = ah
	goto b
aZ:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = as
	m.StepsLeft = b - 1
	dJ = Fn2842(m, l0, as, 1057, as, as)
	a = m.M
	b = m.StepsLeft
	if dJ == as {
		bs = c
		goto l
	}
	m.StepsLeft = b - 1
	mM = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if mM == 0 {
		bs = c
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	if hl != 0 {
		goto bp
	}
bq:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rd = *(*int64)(unsafe.Add(a, uint32(l0+m4<<5+628)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	m5 = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	if uint32(m5) <= 19 {
		goto br
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dP = (0-dO)&7 + dO
	dQ = dP + 20
	m7 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if base.B2i32(uint32(m7) < uint32(dQ))|base.B2i32(uint32(dQ) < uint32(dO)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = dQ
	if dP != 0 {
		F = dP
		goto B
	}
A:
	m.StepsLeft = b - 1
	m8 = Fn2611(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	dR = m8
bs:
	if dR != 0 {
		F = dR
		goto B
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(m9)+73)) = uint8(na)
	hy = 0
bt:
	h = hy
	goto b
aW:
	kv = m.G0
	f = kv - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	P = l0 + 628
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q4 = *(*int64)(unsafe.Add(a, uint32(P+kw<<5)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kx = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	if uint32(kx) <= 31 {
		goto bu
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cL = (0-cK)&7 + cK
	cM = cL + 32
	kz = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if base.B2i32(uint32(kz) < uint32(cM))|base.B2i32(uint32(cM) < uint32(cK)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cM
	if cL != 0 {
		g = cL
		goto D
	}
C:
	m.StepsLeft = b - 1
	kA = Fn2611(m, a1, 32)
	a = m.M
	b = m.StepsLeft
	cN = kA
bv:
	if cN != 0 {
		g = cN
		goto D
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kC = 1
	*(*uint8)(unsafe.Add(a, uint32(kB)+73)) = uint8(kC)
	d = c
a:
	m.G0 = f + 16
	h = d
	goto b
a4:
	je = m.G0
	n = je - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	cg = l0 + 628
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iZ = *(*int64)(unsafe.Add(a, uint32(cg+jf<<5)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jg = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(jg) <= 31 {
		goto bw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto E
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ci = (0-ch)&7 + ch
	cj = ci + 32
	ji = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(ji) < uint32(cj))|base.B2i32(uint32(cj) < uint32(ch)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cj
	if ci != 0 {
		e = ci
		goto F
	}
E:
	m.StepsLeft = b - 1
	jj = Fn2611(m, aO, 32)
	a = m.M
	b = m.StepsLeft
	ck = jj
bx:
	if ck != 0 {
		e = ck
		goto F
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(jk)+73)) = uint8(jl)
d:
	cJ = 0
G:
	m.G0 = n + 16
	h = cJ
	goto b
F:
	jm = 1089
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(jm)
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = i0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 16
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	jo = jn & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(jo)
	cl = l0 + 948
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fd != 0 {
		goto by
	}
	fg = n + 14
	fh = 0
	m.StepsLeft = b - 1
	jq = Fn3351(m, cl, fg, fh)
	a = m.M
	b = m.StepsLeft
	if jq == fh {
		cJ = c
		goto G
	}
	fi = fg
bz:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if jr == 56 {
		goto bA
	}
	fI = l0 + 756
	kd = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = kd + fJ
	cE = l0 + 752
	ke = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = (ke - fJ) & 3
	kf = *(*int32)(unsafe.Add(a, uint32(cE)))
	i1 = *(*int64)(unsafe.Add(a, uint32(cg+kf<<5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kg = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(kg) <= 15 {
		goto bB
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cG = (0-cF)&7 + cF
	cH = cG + 16
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(ki) < uint32(cH))|base.B2i32(uint32(cH) < uint32(cF)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cH
	if cG != 0 {
		O = cG
		goto I
	}
H:
	m.StepsLeft = b - 1
	kj = Fn2611(m, aZ, 16)
	a = m.M
	b = m.StepsLeft
	cI = kj
bC:
	if cI != 0 {
		O = cI
		goto I
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kl = 1
	*(*uint8)(unsafe.Add(a, uint32(kk)+73)) = uint8(kl)
	goto d
bw:
	m.StepsLeft = b - 1
	jh = Fn2612(m, aO, 32)
	a = m.M
	b = m.StepsLeft
	ck = jh
	goto bx
by:
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fd - fe
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ff = (jp + fe) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ff
	fi = l0 + ff<<5 + 624
	goto bz
bD:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 256, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto d
J:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kq + 1
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fK != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	ks = Fn3351(m, cl, n+15, 2)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto d
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	fO = kt
bF:
	if fO&255 != 61 {
		goto bG
	}
	m.StepsLeft = b - 1
	ku = Fn2893(m, l0, j, e)
	a = m.M
	b = m.StepsLeft
	cJ = ku
	goto G
bA:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fj != 0 {
		goto bH
	}
	fn = 0
	m.StepsLeft = b - 1
	jt = Fn3351(m, cl, n+13, fn)
	a = m.M
	b = m.StepsLeft
	if jt == fn {
		goto d
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	T = ju
bI:
	fo = 28
	aQ = 255
	fp = T & aQ
	if base.B2i32(uint32((T-fo)&aQ) < uint32(fo))|base.B2i32(uint32((T-73)&aQ) < 6)|(base.B2i32(fp == 17)|base.B2i32(uint32((T-56)&aQ) < 16)) != 0 {
		goto K
	}
	switch fp - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto K
	default:
	}
	if 2 < uint32((T-25)&255) {
		goto bJ
	}
K:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fr = l0 + fq<<5
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+624)))
	if uint32((fs-17)&255) <= 1 {
		goto bK
	}
	ft = (fs - 25) & 255
	if uint32(ft) <= 81 {
		goto bL
	}
	fu = 0
bM:
	aR = fu
bN:
	q1 = *(*int64)(unsafe.Add(a, uint32(cg+fq<<5)))
	if aR == 536870925 {
		goto bO
	}
bP:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jy = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if uint32(jy) <= 23 {
		goto bQ
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto L
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cn = (0-cm)&7 + cm
	co = cn + 24
	jA = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(uint32(jA) < uint32(co))|base.B2i32(uint32(co) < uint32(cm)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = co
	if cn != 0 {
		B = cn
		goto M
	}
L:
	m.StepsLeft = b - 1
	jB = Fn2611(m, aS, 24)
	a = m.M
	b = m.StepsLeft
	cp = jB
bR:
	if cp != 0 {
		B = cp
		goto M
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jD = 1
	*(*uint8)(unsafe.Add(a, uint32(jC)+73)) = uint8(jD)
	goto d
bH:
	fk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fj - fk
	js = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fl = (js + fk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fl<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(fm)
	T = fm
	goto bI
N:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+40))
	m.StepsLeft = b - 1
	jZ = Fn1766(m, jY, cx)
	a = m.M
	b = m.StepsLeft
	switch jZ {
	case 0:
		goto d
	case 1:
		goto bS
	default:
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cz = Fn3183(m, j0+240, cx)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	m.StepsLeft = b - 1
	Fn11114(m, l0, 213, n, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto d
M:
	jT = 1030
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(jT)
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fG
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = q1
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	jV = jU & 248
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(jV)
	cx = aR
	cy = B
	goto N
bJ:
	if T&255 != 20 {
		goto bD
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fw = l0 + jE<<5
	cq = *(*int32)(unsafe.Add(a, uint32(fw+640)))
	if cq&-268435456 != 268435456 {
		goto n
	}
	cr = cq & 268435455
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+276))
	if uint32(fy) <= uint32(cr) {
		goto bU
	}
	jF = *(*int32)(unsafe.Add(a, uint32(fx)+272))
	aU = *(*int32)(unsafe.Add(a, uint32(jF+cr<<2)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if jG&1 == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if fz == 0 {
		goto n
	}
	fA = 12
	fB = aU + fz<<1 + fA
	al = aU + fA
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = al + 2
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	fD = jH & 64512
	if fD != 55296 {
		goto bW
	}
	if fB == fC {
		goto o
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	if jI&64512 != 56320 {
		goto o
	}
	cs = al + 4
bX:
	if uint32(cs) < uint32(fB) {
		al = cs
		goto bV
	}
n:
	q2 = *(*int64)(unsafe.Add(a, uint32(fw+628)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	if uint32(jJ) <= 23 {
		goto bY
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cu = (0-ct)&7 + ct
	cv = cu + 24
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if base.B2i32(uint32(jL) < uint32(cv))|base.B2i32(uint32(cv) < uint32(ct)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cv
	if cu != 0 {
		A = cu
		goto P
	}
O:
	m.StepsLeft = b - 1
	jM = Fn2611(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cw = jM
bZ:
	if cw != 0 {
		A = cw
		goto P
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jO = 1
	*(*uint8)(unsafe.Add(a, uint32(jN)+73)) = uint8(jO)
	am = 0
Q:
	if am == 0 {
		goto d
	}
	jS = *(*int32)(unsafe.Add(a, uint32(am)+16))
	cx = jS
	cy = am
	goto N
bK:
	jv = *(*int32)(unsafe.Add(a, uint32(fr+624)+16))
	aR = jv
	goto bN
bL:
	jw = *(*int32)(unsafe.Add(a, uint32(ft<<2)+uint32(_consts[5])))
	fu = jw
	goto bM
bO:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(fv)+168))
	*(*int32)(unsafe.Add(a, uint32(fv)+168)) = jx + 1
	goto bP
bQ:
	m.StepsLeft = b - 1
	jz = Fn2612(m, aS, 24)
	a = m.M
	b = m.StepsLeft
	cp = jz
	goto bR
o:
	fF = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 301, fF)
	a = m.M
	b = m.StepsLeft
	am = fF
	goto Q
bU:
	m.StepsLeft = b - 1
	Fn10874(m, cr, fy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if fD != 56320 {
		cs = fC
		goto bX
	}
	goto o
P:
	jP = 1036
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(jP)
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+20)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fE
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = q2
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	jR = jQ & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(jR)
	am = A
	goto Q
bY:
	m.StepsLeft = b - 1
	jK = Fn2612(m, aV, 24)
	a = m.M
	b = m.StepsLeft
	cw = jK
	goto bZ
bS:
	fH = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	j3 = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if uint32(j3) <= 19 {
		goto b0
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto R
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cB = (0-cA)&7 + cA
	cC = cB + 20
	j5 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if base.B2i32(uint32(j5) < uint32(cC))|base.B2i32(uint32(cC) < uint32(cA)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cC
	if cB != 0 {
		C = cB
		goto S
	}
R:
	m.StepsLeft = b - 1
	j6 = Fn2611(m, aX, 20)
	a = m.M
	b = m.StepsLeft
	cD = j6
b1:
	if cD != 0 {
		C = cD
		goto S
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	j8 = 1
	*(*uint8)(unsafe.Add(a, uint32(j7)+73)) = uint8(j8)
	goto d
bT:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(j1)+73)) = uint8(j2)
	goto d
S:
	j9 = 1091
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(j9)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	kb = ka & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(kb)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = iZ&4294967295 | base.I64_extend_i32_u(fH)<<32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fH
	kc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(kc))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C + 12
	goto J
b0:
	m.StepsLeft = b - 1
	j4 = Fn2612(m, aX, 20)
	a = m.M
	b = m.StepsLeft
	cD = j4
	goto b1
I:
	km = 1092
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(km)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = i1
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	ko = kn & 248
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(ko)
	q3 = int64(uint64(i1) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(q3)
	kp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(kp))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O + 12
	goto J
bB:
	m.StepsLeft = b - 1
	kh = Fn2612(m, aZ, 16)
	a = m.M
	b = m.StepsLeft
	cI = kh
	goto bC
bE:
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fK - fL
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fM = (kr + fL) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fM<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(fN)
	fO = fN
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 223, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	kD = 1089
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(kD)
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i2
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = i2
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = q4
	fP = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fP
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	kF = kE & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(kF)
	Q = l0 + 624
	cO = l0 + 640
	an = l0 + 948
	fQ = l0 + 756
	cP = l0 + 752
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fR != 0 {
		goto b3
	}
	fV = 0
	m.StepsLeft = b - 1
	kH = Fn3351(m, an, f+13, fV)
	a = m.M
	b = m.StepsLeft
	if kH == fV {
		d = c
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	ae = kI
b4:
	a3 = ae & 255
	if a3 == 14 {
		goto T
	}
	fW = 28
	cQ = 255
	if base.B2i32(uint32((ae-fW)&cQ) < uint32(fW))|base.B2i32(uint32((ae-73)&cQ) < 6)|(base.B2i32(a3 == 17)|base.B2i32(uint32((ae-56)&cQ) < 16)) != 0 {
		goto U
	}
	switch a3 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto U
	default:
	}
	if 2 < uint32((ae-25)&255) {
		goto b5
	}
U:
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fX = kJ << 5
	fY = Q + fX
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if uint32((fZ-17)&255) <= 1 {
		goto b6
	}
	f0 = (fZ - 25) & 255
	if uint32(f0) <= 81 {
		goto b7
	}
	f1 = 0
b8:
	cR = f1
b9:
	q5 = *(*int64)(unsafe.Add(a, uint32(fX+P)))
	if cR == 536870925 {
		goto ca
	}
cb:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kN = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	if uint32(kN) <= 23 {
		goto cc
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto V
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cT = (0-cS)&7 + cS
	cU = cT + 24
	kP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if base.B2i32(uint32(kP) < uint32(cU))|base.B2i32(uint32(cU) < uint32(cS)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cU
	if cT != 0 {
		c4 = cT
		goto W
	}
V:
	m.StepsLeft = b - 1
	kQ = Fn2611(m, a4, 24)
	a = m.M
	b = m.StepsLeft
	cV = kQ
cd:
	if cV != 0 {
		c4 = cV
		goto W
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kS = 1
	*(*uint8)(unsafe.Add(a, uint32(kR)+73)) = uint8(kS)
	d = c
	goto a
bu:
	m.StepsLeft = b - 1
	ky = Fn2612(m, a1, 32)
	a = m.M
	b = m.StepsLeft
	cN = ky
	goto bv
p:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
m:
	m.StepsLeft = b - 1
	Fn11114(m, l0, bo, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
q:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 301, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
T:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g9 != 0 {
		goto ce
	}
	hc = f + 15
	m.StepsLeft = b - 1
	mn = Fn3351(m, an, hc, 1)
	a = m.M
	b = m.StepsLeft
	if mn == 0 {
		d = c
		goto a
	}
	hd = hc
cf:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if mo == 61 {
		goto cg
	}
	he = l0 + 756
	mq = *(*int32)(unsafe.Add(a, uint32(he)))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(he))) = mq + dD
	hf = l0 + 752
	mr = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = (mr - dD) & 3
	m.StepsLeft = b - 1
	ms = Fn2843(m, l0, dD)
	a = m.M
	b = m.StepsLeft
	if ms == 0 {
		d = c
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if hg == 0 {
		goto X
	}
	dE = hg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if mt != 1036 {
		goto ci
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	Fn2623(m, l0, mx, 167, 0)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
cj:
	if g8 == 14 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 274, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
b3:
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fR - fS
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = (kG + fS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(Q+fT<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(fU)
	ae = fU
	goto b4
Y:
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(gc)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gc
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = i3
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	k7 = k6 & 248
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(k7)
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gd != 0 {
		goto ck
	}
	gg = f + 14
	gh = 0
	m.StepsLeft = b - 1
	k9 = Fn3351(m, an, gg, gh)
	a = m.M
	b = m.StepsLeft
	if k9 == gh {
		d = c
		goto a
	}
	gi = gg
cl:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if la == 56 {
		goto cm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(fQ)))
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = lB + gJ
	lC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = (lC - gJ) & 3
	gK = *(*int32)(unsafe.Add(a, uint32(cP)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if lD != 20 {
		goto cn
	}
	gR = gK << 5
	dq = *(*int32)(unsafe.Add(a, uint32(cO+gR)))
	if dq&-268435456 != 268435456 {
		goto r
	}
	dr = dq & 268435455
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+276))
	if uint32(gT) <= uint32(dr) {
		cb = gT
		cc = dr
		goto k
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gS)+272))
	bg = *(*int32)(unsafe.Add(a, uint32(lO+dr<<2)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if lP&1 == 0 {
		goto r
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gU == 0 {
		goto r
	}
	gV = 12
	gW = bg + gU<<1 + gV
	aq = bg + gV
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = aq + 2
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	gY = lQ & 64512
	if gY != 55296 {
		goto cp
	}
	if gX == gW {
		goto q
	}
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	if lR&64512 != 56320 {
		goto q
	}
	ds = aq + 4
cq:
	if uint32(ds) < uint32(gW) {
		aq = ds
		goto co
	}
r:
	ra = *(*int64)(unsafe.Add(a, uint32(gR+P)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lS = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	if uint32(lS) <= 23 {
		goto cr
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi == 0 {
		goto Z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	du = (0-dt)&7 + dt
	dv = du + 24
	lU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if base.B2i32(uint32(lU) < uint32(dv))|base.B2i32(uint32(dv) < uint32(dt)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dv
	if du != 0 {
		dx = du
		goto aa
	}
Z:
	m.StepsLeft = b - 1
	lV = Fn2611(m, bh, 24)
	a = m.M
	b = m.StepsLeft
	dw = lV
cs:
	if dw != 0 {
		dx = dw
		goto aa
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(lW)+73)) = uint8(lX)
	d = c
	goto a
W:
	k5 = 1030
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(k5)
	D = c4
	gb = cR
	i3 = q5
	goto Y
b5:
	if a3 == 20 {
		goto ct
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c
	goto a
b6:
	kK = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	cR = kK
	goto b9
b7:
	kL = *(*int32)(unsafe.Add(a, uint32(f0<<2)+uint32(_consts[5])))
	f1 = kL
	goto b8
ca:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(f2)+168))
	*(*int32)(unsafe.Add(a, uint32(f2)+168)) = kM + 1
	goto cb
cc:
	m.StepsLeft = b - 1
	kO = Fn2612(m, a4, 24)
	a = m.M
	b = m.StepsLeft
	cV = kO
	goto cd
ct:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f3 = kT << 5
	cW = *(*int32)(unsafe.Add(a, uint32(cO+f3)))
	if cW&-268435456 != 268435456 {
		goto s
	}
	cX = cW & 268435455
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+276))
	if uint32(f5) <= uint32(cX) {
		cb = f5
		cc = cX
		goto k
	}
	kU = *(*int32)(unsafe.Add(a, uint32(f4)+272))
	a6 = *(*int32)(unsafe.Add(a, uint32(kU+cX<<2)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if kV&1 == 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if f6 == 0 {
		goto s
	}
	f7 = 12
	f8 = a6 + f6<<1 + f7
	ao = a6 + f7
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = ao + 2
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	ga = kW & 64512
	if ga != 55296 {
		goto cv
	}
	if f9 == f8 {
		goto p
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	if kX&64512 != 56320 {
		goto p
	}
	cY = ao + 4
cw:
	if uint32(cY) < uint32(f8) {
		ao = cY
		goto cu
	}
s:
	q6 = *(*int64)(unsafe.Add(a, uint32(f3+P)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kY = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if uint32(kY) <= 23 {
		goto cx
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto ab
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	c0 = (0-cZ)&7 + cZ
	c1 = c0 + 24
	k0 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if base.B2i32(uint32(k0) < uint32(c1))|base.B2i32(uint32(c1) < uint32(cZ)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c1
	if c0 != 0 {
		c3 = c0
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	k1 = Fn2611(m, a7, 24)
	a = m.M
	b = m.StepsLeft
	c2 = k1
cy:
	if c2 != 0 {
		c3 = c2
		goto ac
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	k3 = 1
	*(*uint8)(unsafe.Add(a, uint32(k2)+73)) = uint8(k3)
	d = c
	goto a
cv:
	if ga != 56320 {
		cY = f9
		goto cw
	}
	goto p
ac:
	k4 = 1036
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(k4)
	D = c3
	gb = cW
	i3 = q6
	goto Y
cx:
	m.StepsLeft = b - 1
	kZ = Fn2612(m, a7, 24)
	a = m.M
	b = m.StepsLeft
	c2 = kZ
	goto cy
ck:
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gd - ge
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = (k8 + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gf
	gi = Q + gf<<5
	goto cl
t:
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = gZ
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = e6
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	l1 = lZ & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(l1)
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	m.StepsLeft = b - 1
	g0 = Fn1766(m, l4, ar)
	a = m.M
	b = m.StepsLeft
	if g0 != 1 {
		goto cz
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(D)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	l8 = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	if uint32(l8) <= 23 {
		goto cA
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto ad
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dA = (0-dz)&7 + dz
	dB = dA + 24
	ma = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if base.B2i32(uint32(ma) < uint32(dB))|base.B2i32(uint32(dB) < uint32(dz)) != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dB
	if dA != 0 {
		t = dA
		goto ae
	}
ad:
	m.StepsLeft = b - 1
	mb = Fn2611(m, bj, 24)
	a = m.M
	b = m.StepsLeft
	dC = mb
cB:
	if dC != 0 {
		t = dC
		goto ae
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc)+73)) = uint8(md)
	d = c
	goto a
cm:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gj != 0 {
		goto cC
	}
	gn = 0
	m.StepsLeft = b - 1
	lc = Fn3351(m, an, f+12, gn)
	a = m.M
	b = m.StepsLeft
	if lc == gn {
		d = c
		goto a
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	af = ld
cD:
	gp = 28
	gq = 255
	if base.B2i32(uint32((af-gp)&gq) < uint32(gp))|base.B2i32(uint32((af-73)&gq) < 6) != 0 {
		goto u
	}
	gr = 255
	c5 = af & gr
	if base.B2i32(c5 == 17)|base.B2i32(uint32((af-56)&gr) < 16) != 0 {
		goto u
	}
	switch c5 - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto u
	default:
	}
	if 2 < uint32((af-25)&255) {
		goto cE
	}
u:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gs = le << 5
	gt = Q + gs
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if uint32((gu-17)&255) <= 1 {
		goto cF
	}
	gv = (gu - 25) & 255
	if uint32(gv) <= 81 {
		goto cG
	}
	gw = 0
cH:
	c6 = gw
cI:
	q7 = *(*int64)(unsafe.Add(a, uint32(gs+P)))
	if c6 == 536870925 {
		goto cJ
	}
cK:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	li = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if uint32(li) <= 23 {
		goto cL
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto af
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c8 = (0-c7)&7 + c7
	c9 = c8 + 24
	lk = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if base.B2i32(uint32(lk) < uint32(c9))|base.B2i32(uint32(c9) < uint32(c7)) != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c9
	if c8 != 0 {
		dj = c8
		goto ag
	}
af:
	m.StepsLeft = b - 1
	ll = Fn2611(m, a9, 24)
	a = m.M
	b = m.StepsLeft
	da = ll
cM:
	if da != 0 {
		dj = da
		goto ag
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ln = 1
	*(*uint8)(unsafe.Add(a, uint32(lm)+73)) = uint8(ln)
	d = c
	goto a
cC:
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gj - gk
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gl = (lb + gk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gl
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(Q+gl<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gm)
	af = gm
	goto cD
ah:
	s = gH
	ar = gI
	e6 = i4
	goto t
ag:
	lA = 1030
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(lA)
	gH = dj
	gI = c6
	i4 = q7
	goto ah
cE:
	if c5 != 20 {
		goto cN
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gy = lo << 5
	db = *(*int32)(unsafe.Add(a, uint32(cO+gy)))
	if db&-268435456 != 268435456 {
		goto v
	}
	dc = db & 268435455
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+276))
	if uint32(gA) <= uint32(dc) {
		cb = gA
		cc = dc
		goto k
	}
	lp = *(*int32)(unsafe.Add(a, uint32(gz)+272))
	bb = *(*int32)(unsafe.Add(a, uint32(lp+dc<<2)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if lq&1 == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if gB == 0 {
		goto v
	}
	gC = 12
	gD = bb + gB<<1 + gC
	ap = bb + gC
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = ap + 2
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	gF = lr & 64512
	if gF != 55296 {
		goto cP
	}
	gG = 301
	if gD == gE {
		bo = gG
		goto m
	}
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	if ls&64512 != 56320 {
		bo = gG
		goto m
	}
	dd = ap + 4
cQ:
	if uint32(dd) < uint32(gD) {
		ap = dd
		goto cO
	}
v:
	q8 = *(*int64)(unsafe.Add(a, uint32(P+gy)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lt = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	if uint32(lt) <= 23 {
		goto cR
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto ai
	}
	de = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	df = (0-de)&7 + de
	dg = df + 24
	lv = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if base.B2i32(uint32(lv) < uint32(dg))|base.B2i32(uint32(dg) < uint32(de)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = dg
	if df != 0 {
		di = df
		goto aj
	}
ai:
	m.StepsLeft = b - 1
	lw = Fn2611(m, bc, 24)
	a = m.M
	b = m.StepsLeft
	dh = lw
cS:
	if dh != 0 {
		di = dh
		goto aj
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(lx)+73)) = uint8(ly)
	d = c
	goto a
cF:
	lf = *(*int32)(unsafe.Add(a, uint32(gt)+16))
	c6 = lf
	goto cI
cG:
	lg = *(*int32)(unsafe.Add(a, uint32(gv<<2)+uint32(_consts[5])))
	gw = lg
	goto cH
cJ:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(gx)+168))
	*(*int32)(unsafe.Add(a, uint32(gx)+168)) = lh + 1
	goto cK
cL:
	m.StepsLeft = b - 1
	lj = Fn2612(m, a9, 24)
	a = m.M
	b = m.StepsLeft
	da = lj
	goto cM
cN:
	bo = 256
	goto m
cP:
	if gF != 56320 {
		dd = gE
		goto cQ
	}
	bo = 301
	goto m
aj:
	lz = 1036
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(lz)
	gH = di
	gI = db
	i4 = q8
	goto ah
cR:
	m.StepsLeft = b - 1
	lu = Fn2612(m, bc, 24)
	a = m.M
	b = m.StepsLeft
	dh = lu
	goto cS
cn:
	gL = gK << 5
	gM = Q + gL
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if uint32((gN-17)&255) <= 1 {
		goto cT
	}
	gO = (gN - 25) & 255
	if uint32(gO) <= 81 {
		goto cU
	}
	gP = 0
cV:
	dk = gP
cW:
	q9 = *(*int64)(unsafe.Add(a, uint32(gL+P)))
	if dk == 536870925 {
		goto cX
	}
cY:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lH = *(*int32)(unsafe.Add(a, uint32(be)+32))
	if uint32(lH) <= 23 {
		goto cZ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf == 0 {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dm = (0-dl)&7 + dl
	dn = dm + 24
	lJ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if base.B2i32(uint32(lJ) < uint32(dn))|base.B2i32(uint32(dn) < uint32(dl)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dn
	if dm != 0 {
		dp = dm
		goto al
	}
ak:
	m.StepsLeft = b - 1
	lK = Fn2611(m, be, 24)
	a = m.M
	b = m.StepsLeft
	do = lK
c0:
	if do != 0 {
		dp = do
		goto al
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lM = 1
	*(*uint8)(unsafe.Add(a, uint32(lL)+73)) = uint8(lM)
	d = c
	goto a
cT:
	lE = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	dk = lE
	goto cW
cU:
	lF = *(*int32)(unsafe.Add(a, uint32(gO<<2)+uint32(_consts[5])))
	gP = lF
	goto cV
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+168))
	*(*int32)(unsafe.Add(a, uint32(gQ)+168)) = lG + 1
	goto cY
al:
	lN = 1030
	*(*uint16)(unsafe.Add(a, uint32(dp))) = uint16(lN)
	s = dp
	ar = dk
	e6 = q9
	goto t
cZ:
	m.StepsLeft = b - 1
	lI = Fn2612(m, be, 24)
	a = m.M
	b = m.StepsLeft
	do = lI
	goto c0
cp:
	if gY != 56320 {
		ds = gX
		goto cq
	}
	goto q
aa:
	lY = 1036
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(lY)
	s = dx
	ar = dq
	e6 = ra
	goto t
cr:
	m.StepsLeft = b - 1
	lT = Fn2612(m, bh, 24)
	a = m.M
	b = m.StepsLeft
	dw = lT
	goto cs
cz:
	if g0 == 0 {
		d = c
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dy = Fn3183(m, l5+240, ar)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = dy
		m.StepsLeft = b - 1
		Fn11114(m, l0, 213, f, 1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, dy)
		a = m.M
		b = m.StepsLeft
		d = c
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6)+73)) = uint8(l7)
	d = c
	goto a
ae:
	me = 1090
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(me)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	mg = mf & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(mg)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(g1)<<32 | rb
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g1
	mh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(mh))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t + 12
	mi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = mi + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g2 != 0 {
		goto c1
	}
	g6 = 0
	m.StepsLeft = b - 1
	mk = Fn3351(m, an, f+11, g6)
	a = m.M
	b = m.StepsLeft
	if mk == g6 {
		d = c
		goto a
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	g7 = ml
c2:
	g8 = g7 & 255
	if g8 == 3 {
		goto b2
	}
	goto cj
cA:
	m.StepsLeft = b - 1
	l9 = Fn2612(m, bj, 24)
	a = m.M
	b = m.StepsLeft
	dC = l9
	goto cB
c1:
	g3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g2 - g3
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g4 = (mj + g3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = g4
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+g4<<5))))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(g5)
	g7 = g5
	goto c2
ce:
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = g9 - ha
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hb = (mm + ha) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hb
	hd = Q + hb<<5
	goto cf
cg:
	m.StepsLeft = b - 1
	mp = Fn2893(m, l0, j, g)
	a = m.M
	b = m.StepsLeft
	d = mp
	goto a
X:
	my = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rc = *(*int64)(unsafe.Add(a, uint32(P+my<<5)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	mz = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	if uint32(mz) <= 19 {
		goto c3
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto am
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dG = (0-dF)&7 + dF
	dH = dG + 20
	mB = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if base.B2i32(uint32(mB) < uint32(dH))|base.B2i32(uint32(dH) < uint32(dF)) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dH
	if dG != 0 {
		E = dG
		goto an
	}
am:
	m.StepsLeft = b - 1
	mC = Fn2611(m, bm, 20)
	a = m.M
	b = m.StepsLeft
	dI = mC
c4:
	if dI != 0 {
		E = dI
		goto an
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	mE = 1
	*(*uint8)(unsafe.Add(a, uint32(mD)+73)) = uint8(mE)
	d = c
	goto a
ci:
	mu = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	mv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hh = 0
	m.StepsLeft = b - 1
	mw = Fn2679(m, l0, mu, mv, hh, 126)
	a = m.M
	b = m.StepsLeft
	if mw == hh {
		d = c
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	if hi != 0 {
		dE = hi
		goto ch
	}
	goto X
an:
	mF = 1086
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(mF)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = hj
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	mH = mG & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(mH)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = base.I64_extend_i32_u(j) | rc&-4294967296
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+40))
	m.StepsLeft = b - 1
	mL = Fn1762(m, mK, E)
	a = m.M
	b = m.StepsLeft
	if mL != 0 {
		goto c5
	}
	hk = hj
c6:
	d = hk
	goto a
c3:
	m.StepsLeft = b - 1
	mA = Fn2612(m, bm, 20)
	a = m.M
	b = m.StepsLeft
	dI = mA
	goto c4
c5:
	hk = E
	goto c6
l:
	hy = bs
	goto bt
bp:
	at = hl
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if mN == 1148 {
		goto c8
	}
	au = at
c9:
	dK = 0
	mP = m.G0
	bp = mP - 16
	m.G0 = bp
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	switch mQ - 1023 {
	case 0:
		goto da
	default:
	case 7:
		goto db
	}
	hq = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if hq == 0 {
		goto h
	}
	aw = hq
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	switch m0 - 1097 {
	case 0:
		hs = aw
		goto dd
	case 1:
		hr = 16
		goto de
	default:
	}
	hr = 20
de:
	dN = *(*int32)(unsafe.Add(a, uint32(aw+hr)))
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if m1 != 1148 {
		ht = dN
		goto df
	}
	hs = dN
dd:
	m2 = *(*int32)(unsafe.Add(a, uint32(hs)+16))
	ht = m2
df:
	m.StepsLeft = b - 1
	m3 = Fn2894(m, l0, ht)
	a = m.M
	b = m.StepsLeft
	if m3 != 0 {
		goto dg
	}
	ag = 0
i:
	m.G0 = bp + 16
	if ag == 0 {
		bs = c
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if hv != 0 {
		at = hv
		goto c7
	}
	goto bq
c8:
	mO = *(*int32)(unsafe.Add(a, uint32(at)+16))
	au = mO
	goto c9
h:
	ag = 1
	goto i
da:
	hn = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if hn == 0 {
		goto h
	}
	av = hn
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if dM == 1024 {
		goto ao
	}
	if dM != 1148 {
		goto di
	}
dj:
	mY = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ho = mY
dk:
	m.StepsLeft = b - 1
	mZ = Fn2894(m, l0, ho)
	a = m.M
	b = m.StepsLeft
	if mZ != 0 {
		goto ao
	}
	ag = 0
	goto i
db:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.StepsLeft = b - 1
	mU = Fn1766(m, mT, hm)
	a = m.M
	b = m.StepsLeft
	switch mU {
	case 0:
		ag = dK
		goto i
	case 1:
		goto h
	default:
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dL = Fn3183(m, mV+240, hm)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		*(*int32)(unsafe.Add(a, uint32(bp))) = dL
		m.StepsLeft = b - 1
		Fn2644(m, l0, 213, bp)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, dL)
		a = m.M
		b = m.StepsLeft
		ag = dK
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mX = 1
	*(*uint8)(unsafe.Add(a, uint32(mW)+73)) = uint8(mX)
	ag = dK
	goto i
ao:
	hp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if hp != 0 {
		av = hp
		goto dh
	}
	goto h
di:
	if dM != 1097 {
		ho = av
		goto dk
	}
	goto dj
dg:
	hu = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if hu == 0 {
		goto h
	}
	aw = hu
	goto dc
B:
	nb = 1086
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(nb)
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dJ
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hw
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	nd = nc & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(nd)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = base.I64_extend_i32_u(j) | rd&-4294967296
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+40))
	m.StepsLeft = b - 1
	nh = Fn1762(m, ng, F)
	a = m.M
	b = m.StepsLeft
	if nh != 0 {
		goto dl
	}
	hx = hw
dm:
	bs = hx
	goto l
br:
	m.StepsLeft = b - 1
	m6 = Fn2612(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	dR = m6
	goto bs
dl:
	hx = F
	goto dm
bn:
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	re = *(*int64)(unsafe.Add(a, uint32(l0+nu<<5+628)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	nv = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	if uint32(nv) <= 19 {
		goto dn
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto ap
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dW = (0-dV)&7 + dV
	dX = dW + 20
	nx = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if base.B2i32(uint32(nx) < uint32(dX))|base.B2i32(uint32(dX) < uint32(dV)) != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dX
	if dW != 0 {
		G = dW
		goto aq
	}
ap:
	m.StepsLeft = b - 1
	ny = Fn2611(m, bu, 20)
	a = m.M
	b = m.StepsLeft
	dY = ny
do:
	if dY != 0 {
		G = dY
		goto aq
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	nA = 1
	*(*uint8)(unsafe.Add(a, uint32(nz)+73)) = uint8(nA)
	ah = u
	goto g
bl:
	dT = 0
	goto bm
bo:
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(ns)+73)) = uint8(nt)
	ah = u
	goto g
aq:
	nB = 1086
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(nB)
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dS
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = hA
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	nD = nC & 248
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(nD)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = base.I64_extend_i32_u(j) | re&-4294967296
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+40))
	m.StepsLeft = b - 1
	nH = Fn1762(m, nG, G)
	a = m.M
	b = m.StepsLeft
	if nH != 0 {
		goto dp
	}
	hB = hA
dq:
	ah = hB
	goto g
dn:
	m.StepsLeft = b - 1
	nw = Fn2612(m, bu, 20)
	a = m.M
	b = m.StepsLeft
	dY = nw
	goto do
dp:
	hB = G
	goto dq
y:
	ic = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 204, ic, 1)
	a = m.M
	b = m.StepsLeft
	h = ic
	goto b
x:
	hM = 0
	hN = z + 13
	ax = ad - 948
	hO = *(*int32)(unsafe.Add(a, uint32(ax)+756))
	if hO != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	nU = Fn3351(m, ad, hN, hM)
	a = m.M
	b = m.StepsLeft
	hQ = nU
ds:
	if hQ == 0 {
		h = hM
		goto b
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = nV + hR
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hS - hR) & 3
	k = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)+532))
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) < uint32(o) {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn10874(m, V, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
du:
	m.StepsLeft = b - 1
	Fn10874(m, bw, d1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if uint32(d1) <= uint32(bw) {
		goto du
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(hH+bw<<2)))
	if uint32(nM) <= uint32(hE) {
		goto dv
	}
	hI = 0
dw:
	hJ = hI
	hK = 1
	goto bc
dv:
	nN = *(*int32)(unsafe.Add(a, uint32(hH+hG<<2)))
	hI = base.B2i32(uint32(hE) < uint32(nN))
	goto dw
bd:
	hL = 0
	m.StepsLeft = b - 1
	Fn11114(m, ad, 134, hL, 1)
	a = m.M
	b = m.StepsLeft
	h = hL
	goto b
dr:
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(ax)+756)) = hO - d2
	nS = *(*int32)(unsafe.Add(a, uint32(ax)+752))
	hP = (nS + d2) & 3
	*(*int32)(unsafe.Add(a, uint32(ax)+752)) = hP
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(ax+hP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(nT)
	hQ = d2
	goto ds
ar:
	hX = dZ + hS<<5
	W = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+532))
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(X) < uint32(p) {
		goto dx
	}
	m.StepsLeft = b - 1
	Fn10874(m, X, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	m.StepsLeft = b - 1
	Fn10874(m, bA, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.StepsLeft = b - 1
	Fn10874(m, bx, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn10874(m, aA, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	m.StepsLeft = b - 1
	Fn10874(m, az, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(ay+V<<2)))
	if uint32(nW) <= uint32(U) {
		goto dC
	}
	by = 0
dD:
	hT = o - 2
	if uint32(hT) <= uint32(by) {
		goto dE
	}
	bz = by
	d3 = hT
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = 1
	hV = int32(uint32(d3-bz)>>(uint(hU)%32)) + bz
	bA = hV + hU
	if uint32(o) <= uint32(bA) {
		goto dy
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay+bA<<2)))
	n0 = base.B2i32(uint32(U) < uint32(d4))
	if uint32(U) < uint32(d4) {
		goto dG
	}
	d5 = d3
dH:
	if uint32(U) < uint32(d4) {
		goto dI
	}
	bB = bA
dJ:
	if uint32(bB) < uint32(d5) {
		bz = bB
		d3 = d5
		goto dF
	}
	d6 = bB
dK:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = d6
	d7 = d6
as:
	hW = d7
	goto ar
dC:
	az = V + 1
	if uint32(o) <= uint32(az) {
		goto dB
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	if uint32(U) < uint32(nX) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = az
	aA = V + 2
	if uint32(o) <= uint32(aA) {
		goto dA
	}
	nY = *(*int32)(unsafe.Add(a, uint32(ay+aA<<2)))
	if uint32(U) < uint32(nY) {
		d7 = az
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aA
	bx = V + 3
	if uint32(o) <= uint32(bx) {
		goto dz
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ay+bx<<2)))
	if uint32(U) < uint32(nZ) {
		d7 = aA
		goto as
	}
	by = bx
	goto dD
dL:
	hW = V
	goto ar
dE:
	d6 = by
	goto dK
dG:
	d5 = hV
	goto dH
dI:
	bB = bz
	goto dJ
at:
	if hW != h1 {
		goto y
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	h2 = n6
	goto be
dM:
	m.StepsLeft = b - 1
	Fn10874(m, bF, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.StepsLeft = b - 1
	Fn10874(m, bC, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	m.StepsLeft = b - 1
	Fn10874(m, aD, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	Fn10874(m, aC, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(aB+X<<2)))
	if uint32(n1) <= uint32(W) {
		goto dQ
	}
	bD = 0
dR:
	hY = p - 2
	if uint32(hY) <= uint32(bD) {
		goto dS
	}
	bE = bD
	d8 = hY
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 1
	h0 = int32(uint32(d8-bE)>>(uint(hZ)%32)) + bE
	bF = h0 + hZ
	if uint32(p) <= uint32(bF) {
		goto dM
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB+bF<<2)))
	n5 = base.B2i32(uint32(W) < uint32(d9))
	if uint32(W) < uint32(d9) {
		goto dU
	}
	ea = d8
dV:
	if uint32(W) < uint32(d9) {
		goto dW
	}
	bG = bF
dX:
	if uint32(bG) < uint32(ea) {
		bE = bG
		d8 = ea
		goto dT
	}
	eb = bG
dY:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = eb
	ec = eb
au:
	h1 = ec
	goto at
dQ:
	aC = X + 1
	if uint32(p) <= uint32(aC) {
		goto dP
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(aB+aC<<2)))
	if uint32(W) < uint32(n2) {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aC
	aD = X + 2
	if uint32(p) <= uint32(aD) {
		goto dO
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aB+aD<<2)))
	if uint32(W) < uint32(n3) {
		ec = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aD
	bC = X + 3
	if uint32(p) <= uint32(bC) {
		goto dN
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(aB+bC<<2)))
	if uint32(W) < uint32(n4) {
		ec = aD
		goto au
	}
	bD = bC
	goto dR
dZ:
	h1 = X
	goto at
dS:
	eb = bD
	goto dY
dU:
	ea = h0
	goto dV
dW:
	bG = bE
	goto dX
bf:
	h4 = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = h3 - h4
	oa = *(*int32)(unsafe.Add(a, uint32(H)+752))
	h5 = (oa + h4) & 3
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = h5
	h7 = H + h5<<5 + 624
	goto bg
bj:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rf = *(*int64)(unsafe.Add(a, uint32(l0+op<<5+628)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	oq = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	if uint32(oq) <= 19 {
		goto d0
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto av
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ei = (0-eh)&7 + eh
	ej = ei + 20
	os = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if base.B2i32(uint32(os) < uint32(ej))|base.B2i32(uint32(ej) < uint32(eh)) != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = ej
	if ei != 0 {
		J = ei
		goto aw
	}
av:
	m.StepsLeft = b - 1
	ot = Fn2611(m, bI, 20)
	a = m.M
	b = m.StepsLeft
	ek = ot
d1:
	if ek != 0 {
		J = ek
		goto aw
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ov = 1
	*(*uint8)(unsafe.Add(a, uint32(ou)+73)) = uint8(ov)
	ai = I
	goto f
bh:
	ef = 0
	goto bi
bk:
	on = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oo = 1
	*(*uint8)(unsafe.Add(a, uint32(on)+73)) = uint8(oo)
	ai = I
	goto f
aw:
	ow = 1086
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(ow)
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ee
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ia
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	oy = ox & 248
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(oy)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = base.I64_extend_i32_u(j) | rf&-4294967296
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+40))
	m.StepsLeft = b - 1
	oC = Fn1762(m, oB, J)
	a = m.M
	b = m.StepsLeft
	if oC != 0 {
		goto d2
	}
	ib = ia
d3:
	ai = ib
	goto f
d0:
	m.StepsLeft = b - 1
	or = Fn2612(m, bI, 20)
	a = m.M
	b = m.StepsLeft
	ek = or
	goto d1
d2:
	ib = J
	goto d3
a9:
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rg = *(*int64)(unsafe.Add(a, uint32(l0+oN<<5+628)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	oO = *(*int32)(unsafe.Add(a, uint32(bL)+32))
	if uint32(oO) <= 19 {
		goto d4
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto ax
	}
	en = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eo = (0-en)&7 + en
	ep = eo + 20
	oQ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if base.B2i32(uint32(oQ) < uint32(ep))|base.B2i32(uint32(ep) < uint32(en)) != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ep
	if eo != 0 {
		K = eo
		goto ay
	}
ax:
	m.StepsLeft = b - 1
	oR = Fn2611(m, bL, 20)
	a = m.M
	b = m.StepsLeft
	eq = oR
d5:
	if eq != 0 {
		K = eq
		goto ay
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	oT = 1
	*(*uint8)(unsafe.Add(a, uint32(oS)+73)) = uint8(oT)
	aj = c
	goto e
ba:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(oL)+73)) = uint8(oM)
	aj = c
	goto e
ay:
	oU = 1086
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(oU)
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = el
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ie
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	oW = oV & 248
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(oW)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = base.I64_extend_i32_u(j) | rg&-4294967296
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+8))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+40))
	m.StepsLeft = b - 1
	o0 = Fn1762(m, oZ, K)
	a = m.M
	b = m.StepsLeft
	if o0 != 0 {
		goto d6
	}
	ig = ie
d7:
	aj = ig
	goto e
d4:
	m.StepsLeft = b - 1
	oP = Fn2612(m, bL, 20)
	a = m.M
	b = m.StepsLeft
	eq = oP
	goto d5
d6:
	ig = K
	goto d7
a5:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ih - ii
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ij = (o4 + ii) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ij
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ij<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(L)+14)) = uint8(o5)
	goto a6
a7:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(L)+14)))
	switch pe - 29 {
	case 0:
		goto d8
	default:
	case 24:
		goto d9
	case 28:
		goto ea
	}
eb:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = qq + iR
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (qr - iR) & 3
	qs = m.G0
	aM = qs - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	eX = l0 + 628
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rk = *(*int64)(unsafe.Add(a, uint32(eX+qt<<5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	qu = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	if uint32(qu) <= 23 {
		goto ec
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto az
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	eZ = (0-eY)&7 + eY
	e0 = eZ + 24
	qw = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if base.B2i32(uint32(qw) < uint32(e0))|base.B2i32(uint32(e0) < uint32(eY)) != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = e0
	if eZ != 0 {
		S = eZ
		goto aA
	}
az:
	m.StepsLeft = b - 1
	qx = Fn2611(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	e1 = qx
ed:
	if e1 != 0 {
		S = e1
		goto aA
	}
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	qz = 1
	*(*uint8)(unsafe.Add(a, uint32(qy)+73)) = uint8(qz)
	ak = 0
j:
	m.G0 = aM + 16
	i = ak
	goto c
a8:
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(pc)+73)) = uint8(pd)
	i = c
	goto c
ee:
	iX = 0
	m.StepsLeft = b - 1
	Fn11114(m, aF, 134, iX, 1)
	a = m.M
	b = m.StepsLeft
	i = iX
	goto c
d9:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = b4
	m.StepsLeft = b - 1
	iP = Fn2861(m, l0, b4, b4, 1)
	a = m.M
	b = m.StepsLeft
	if iP == b4 {
		i = c
		goto c
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rj = *(*int64)(unsafe.Add(a, uint32(l0+qc<<5+628)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	qd = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	if uint32(qd) <= 23 {
		goto ef
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if b6 == 0 {
		goto aB
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eT = (0-eS)&7 + eS
	eU = eT + 24
	qf = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if base.B2i32(uint32(qf) < uint32(eU))|base.B2i32(uint32(eU) < uint32(eS)) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = eU
	if eT != 0 {
		x = eT
		goto aC
	}
aB:
	m.StepsLeft = b - 1
	qg = Fn2611(m, b5, 24)
	a = m.M
	b = m.StepsLeft
	eV = qg
eg:
	if eV != 0 {
		x = eV
		goto aC
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	qi = 1
	*(*uint8)(unsafe.Add(a, uint32(qh)+73)) = uint8(qi)
	i = c
	goto c
ea:
	bQ = l0 + 624
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	in = bQ + ex<<5
	io = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if io != 0 {
		goto eh
	}
	eA = 0
	m.StepsLeft = b - 1
	pB = Fn3351(m, aF, L+15, eA)
	a = m.M
	b = m.StepsLeft
	if pB == eA {
		i = eA
		goto c
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	pD = *(*int32)(unsafe.Add(a, uint32(in)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = pD
	is = pC + 1
	eB = pE
ei:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = is
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (eB - 1) & 3
	l = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(l)+532))
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(Y) < uint32(q) {
		goto ej
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = bN
	ik = l0 + 628
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pg = *(*int32)(unsafe.Add(a, uint32(ik+pf<<5)))
	m.StepsLeft = b - 1
	il = Fn2848(m, l0, pg, bN, 1, bN)
	a = m.M
	b = m.StepsLeft
	if il == bN {
		i = c
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rh = *(*int64)(unsafe.Add(a, uint32(ik+ph<<5)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	pi = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if uint32(pi) <= 23 {
		goto ek
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if bP == 0 {
		goto aD
	}
	es = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	et = (0-es)&7 + es
	eu = et + 24
	pk = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if base.B2i32(uint32(pk) < uint32(eu))|base.B2i32(uint32(eu) < uint32(es)) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = eu
	if et != 0 {
		v = et
		goto aE
	}
aD:
	m.StepsLeft = b - 1
	pl = Fn2611(m, bO, 24)
	a = m.M
	b = m.StepsLeft
	ev = pl
el:
	if ev != 0 {
		v = ev
		goto aE
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(pm)+73)) = uint8(pn)
	i = c
	goto c
aE:
	po = 1088
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(po)
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ew
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = il
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ew
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	pq = pp & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(pq)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = base.I64_extend_i32_u(j) | rh&-4294967296
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+40))
	m.StepsLeft = b - 1
	pu = Fn1762(m, pt, v)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto em
	}
	im = ew
en:
	i = im
	goto c
ek:
	m.StepsLeft = b - 1
	pj = Fn2612(m, bO, 24)
	a = m.M
	b = m.StepsLeft
	ev = pj
	goto el
em:
	im = v
	goto en
aF:
	goto eb
aG:
	if iC&255 != 29 {
		goto aF
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pR = *(*int32)(unsafe.Add(a, uint32(l0+pQ<<5+628)))
	pS = m.G0
	eM = pS - 16
	m.G0 = eM
	N = aF - 948
	iD = *(*int32)(unsafe.Add(a, uint32(N)+756))
	if iD != 0 {
		goto eo
	}
	iG = eM + 15
	m.StepsLeft = b - 1
	pU = Fn3351(m, aF, iG, 0)
	a = m.M
	b = m.StepsLeft
	if pU == 0 {
		goto aH
	}
	iH = iG
ep:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if pV == 29 {
		goto aH
	}
	pW = *(*int32)(unsafe.Add(a, uint32(N)+756))
	iI = 1
	*(*int32)(unsafe.Add(a, uint32(N)+756)) = pW + iI
	pX = *(*int32)(unsafe.Add(a, uint32(N)+752))
	*(*int32)(unsafe.Add(a, uint32(N)+752)) = (pX - iI) & 3
aH:
	m.G0 = eM + 16
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = iJ
	iK = 1
	m.StepsLeft = b - 1
	iL = Fn2848(m, l0, pR, iJ, iK, iK)
	a = m.M
	b = m.StepsLeft
	if iL != 0 {
		goto eq
	}
	iN = 0
er:
	iO = iN
es:
	i = iO
	goto c
eh:
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bR = pv - pw
	ip = bR + 1
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ey) <= uint32(ip) {
		goto ee
	}
	if uint32(ey) <= uint32(bR) {
		cb = ey
		cc = bR
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(in)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	px = *(*int32)(unsafe.Add(a, uint32(iq+bR<<2)))
	if uint32(ez) < uint32(px) {
		goto et
	}
	py = *(*int32)(unsafe.Add(a, uint32(iq+ip<<2)))
	if !(uint32(py) <= uint32(ez)) {
		pz = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+(ex+1)&3<<5))))
		iC = pz
		goto aG
	}
et:
	ir = (ex + 1) & 3
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+ir<<5))))
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(pA)
	R = ez
	is = io
	eB = ir
	goto ei
aI:
	ix = bQ + eB<<5
	Z = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+532))
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aa) < uint32(r) {
		goto eu
	}
	m.StepsLeft = b - 1
	Fn10874(m, aa, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	m.StepsLeft = b - 1
	Fn10874(m, bV, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	m.StepsLeft = b - 1
	Fn10874(m, bS, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	m.StepsLeft = b - 1
	Fn10874(m, aI, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	m.StepsLeft = b - 1
	Fn10874(m, aH, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(aG+Y<<2)))
	if uint32(pF) <= uint32(R) {
		goto ez
	}
	bT = 0
eA:
	it = q - 2
	if uint32(it) <= uint32(bT) {
		goto eB
	}
	bU = bT
	eC = it
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = 1
	iv = int32(uint32(eC-bU)>>(uint(iu)%32)) + bU
	bV = iv + iu
	if uint32(q) <= uint32(bV) {
		goto ev
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG+bV<<2)))
	pJ = base.B2i32(uint32(R) < uint32(eD))
	if uint32(R) < uint32(eD) {
		goto eD
	}
	eE = eC
eE:
	if uint32(R) < uint32(eD) {
		goto eF
	}
	bW = bV
eG:
	if uint32(bW) < uint32(eE) {
		bU = bW
		eC = eE
		goto eC
	}
	eF = bW
eH:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = eF
	eG = eF
aJ:
	iw = eG
	goto aI
ez:
	aH = Y + 1
	if uint32(q) <= uint32(aH) {
		goto ey
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	if uint32(R) < uint32(pG) {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aH
	aI = Y + 2
	if uint32(q) <= uint32(aI) {
		goto ex
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aG+aI<<2)))
	if uint32(R) < uint32(pH) {
		eG = aH
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aI
	bS = Y + 3
	if uint32(q) <= uint32(bS) {
		goto ew
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aG+bS<<2)))
	if uint32(R) < uint32(pI) {
		eG = aI
		goto aJ
	}
	bT = bS
	goto eA
eI:
	iw = Y
	goto aI
eB:
	eF = bT
	goto eH
eD:
	eE = iv
	goto eE
eF:
	bW = bU
	goto eG
aK:
	if iw != iB {
		goto aF
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	iC = pP
	goto aG
eJ:
	m.StepsLeft = b - 1
	Fn10874(m, b0, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	Fn10874(m, bX, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	m.StepsLeft = b - 1
	Fn10874(m, aL, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.StepsLeft = b - 1
	Fn10874(m, aK, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(aJ+aa<<2)))
	if uint32(pK) <= uint32(Z) {
		goto eN
	}
	bY = 0
eO:
	iy = r - 2
	if uint32(iy) <= uint32(bY) {
		goto eP
	}
	bZ = bY
	eH = iy
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	iA = int32(uint32(eH-bZ)>>(uint(iz)%32)) + bZ
	b0 = iA + iz
	if uint32(r) <= uint32(b0) {
		goto eJ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ+b0<<2)))
	pO = base.B2i32(uint32(Z) < uint32(eI))
	if uint32(Z) < uint32(eI) {
		goto eR
	}
	eJ = eH
eS:
	if uint32(Z) < uint32(eI) {
		goto eT
	}
	b1 = b0
eU:
	if uint32(b1) < uint32(eJ) {
		bZ = b1
		eH = eJ
		goto eQ
	}
	eK = b1
eV:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = eK
	eL = eK
aL:
	iB = eL
	goto aK
eN:
	aK = aa + 1
	if uint32(r) <= uint32(aK) {
		goto eM
	}
	pL = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2)))
	if uint32(Z) < uint32(pL) {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aK
	aL = aa + 2
	if uint32(r) <= uint32(aL) {
		goto eL
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aJ+aL<<2)))
	if uint32(Z) < uint32(pM) {
		eL = aK
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aL
	bX = aa + 3
	if uint32(r) <= uint32(bX) {
		goto eK
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aJ+bX<<2)))
	if uint32(Z) < uint32(pN) {
		eL = aL
		goto aL
	}
	bY = bX
	goto eO
eW:
	iB = aa
	goto aK
eP:
	eK = bY
	goto eV
eR:
	eJ = iA
	goto eS
eT:
	b1 = bZ
	goto eU
eo:
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(N)+756)) = iD - iE
	pT = *(*int32)(unsafe.Add(a, uint32(N)+752))
	iF = (pT + iE) & 3
	*(*int32)(unsafe.Add(a, uint32(N)+752)) = iF
	iH = N + iF<<5 + 624
	goto ep
eq:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ri = *(*int64)(unsafe.Add(a, uint32(l0+pY<<5+628)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	pZ = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if uint32(pZ) <= 23 {
		goto eX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto aM
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eO = (0-eN)&7 + eN
	eP = eO + 24
	p1 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if base.B2i32(uint32(p1) < uint32(eP))|base.B2i32(uint32(eP) < uint32(eN)) != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = eP
	if eO != 0 {
		w = eO
		goto aN
	}
aM:
	m.StepsLeft = b - 1
	p2 = Fn2611(m, b2, 24)
	a = m.M
	b = m.StepsLeft
	eQ = p2
eY:
	if eQ != 0 {
		w = eQ
		goto aN
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	p4 = 1
	*(*uint8)(unsafe.Add(a, uint32(p3)+73)) = uint8(p4)
	iO = 0
	goto es
aN:
	p5 = 1088
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(p5)
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eR
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	p7 = p6 & 248
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(p7)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = base.I64_extend_i32_u(j) | ri&-4294967296
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+40))
	m.StepsLeft = b - 1
	qb = Fn1762(m, qa, w)
	a = m.M
	b = m.StepsLeft
	if qb != 0 {
		goto eZ
	}
	iM = eR
e0:
	iN = iM
	goto er
eX:
	m.StepsLeft = b - 1
	p0 = Fn2612(m, b2, 24)
	a = m.M
	b = m.StepsLeft
	eQ = p0
	goto eY
eZ:
	iM = w
	goto e0
aC:
	qj = 1088
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(qj)
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = eW
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = iP
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = eW
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ql = qk & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(ql)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = base.I64_extend_i32_u(j) | rj&-4294967296
	qm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+40))
	m.StepsLeft = b - 1
	qp = Fn1762(m, qo, x)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		goto e1
	}
	iQ = eW
e2:
	i = iQ
	goto c
ef:
	m.StepsLeft = b - 1
	qe = Fn2612(m, b5, 24)
	a = m.M
	b = m.StepsLeft
	eV = qe
	goto eg
e1:
	iQ = x
	goto e2
aA:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+20)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 2305843348516110336
	qA = 1030
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(qA)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = rk
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	qC = qB & 248
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(qC)
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iS = 5
	i5 = *(*int64)(unsafe.Add(a, uint32(eX+qD<<(uint(iS)%32))))
	*(*int64)(unsafe.Add(a, uint32(aM))) = i5
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = i5
	m.StepsLeft = b - 1
	qE = Fn2867(m, l0, 536870991, iS, aM, ab)
	a = m.M
	b = m.StepsLeft
	if qE == ab {
		ak = ab
		goto j
	}
	aN = 0
	m.StepsLeft = b - 1
	ac = Fn2839(m, l0, aN, aN, 1, aN, aN)
	a = m.M
	b = m.StepsLeft
	if ac == aN {
		ak = ab
		goto j
	}
	m.StepsLeft = b - 1
	qF = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if qF == 0 {
		ak = ab
		goto j
	}
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(eX+qG<<5)+4)))
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if iT != 1099 {
		goto e3
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if qJ != 0 {
		goto w
	}
aO:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	qL = qK | 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+2)) = uint8(qL)
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	qM = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	if uint32(qM) <= 23 {
		goto e4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if ca == 0 {
		goto aP
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	e3 = (0-e2)&7 + e2
	e4 = e3 + 24
	qO = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if base.B2i32(uint32(qO) < uint32(e4))|base.B2i32(uint32(e4) < uint32(e2)) != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = e4
	if e3 != 0 {
		y = e3
		goto aQ
	}
aP:
	m.StepsLeft = b - 1
	qP = Fn2611(m, b9, 24)
	a = m.M
	b = m.StepsLeft
	e5 = qP
e5:
	if e5 != 0 {
		y = e5
		goto aQ
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ)+73)) = uint8(qR)
	ak = ab
	goto j
ec:
	m.StepsLeft = b - 1
	qv = Fn2612(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	e1 = qv
	goto ed
e3:
	if iT != 1047 {
		goto w
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+69)))
	if qH&24 != 0 {
		goto aO
	}
	qI = *(*int32)(unsafe.Add(a, uint32(iU)+60))
	if qI == 0 {
		goto aO
	}
	goto w
aQ:
	qS = 1088
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(qS)
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ac
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = iV
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	qU = qT & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(qU)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = base.I64_extend_i32_u(j) | rl<<32
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+8))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+40))
	m.StepsLeft = b - 1
	qY = Fn1762(m, qX, y)
	a = m.M
	b = m.StepsLeft
	if qY != 0 {
		goto e6
	}
	iW = iV
e7:
	ak = iW
	goto j
e4:
	m.StepsLeft = b - 1
	qN = Fn2612(m, b9, 24)
	a = m.M
	b = m.StepsLeft
	e5 = qN
	goto e5
e6:
	iW = y
	goto e7
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, xe, L, fe, lJ, cG, lK, lL, lM, aB, a5, ff, ah, a6, xf, xg int32
	var bP, lN, lO, cH, lP, fg, fh, lQ, lR, lS, lT, xh, lU, lV, lW, lX int32
	var fi, fj, fk, lY, xi, lZ, l4, l5, cI, l6, xj, l7, l8, l9, ma, mb int32
	var fl, mc, xk, md, xl, me, xm, xn, mf, xo, fm, mg, fn, xp, fo, fp int32
	var aC, cJ, bQ, r, ai, a7, xq, mh, xr, xs, xt, u, xu, c, fq, fr int32
	var xv, xw, aD, g, fs, cK, l, S, xx, ft, xy, fu, fv, fw, xz, xA int32
	var xB, fx, mi, xC, xD, fy, mj, xE, xF, mk, ml, mm, xG, fz, fA, mn int32
	var fB, fC, fD, xH, xI, xJ, fE, mo, xK, xL, fF, mp, xM, xN, xO, xP int32
	var xQ, xR, cL, cM, mq, mr, xS, fG, fH, fI, ms, fJ, xT, mt, mu, fK int32
	var fL, fM, xU, xV, xW, fN, mv, xX, xY, fO, mw, xZ, x0, a8, mx, x1 int32
	var x2, x3, x4, x5, x6, fP, fQ, fR, x7, x8, x9, fS, my, ya, yb, fT int32
	var mz, yc, fU, yd, a9, ye, fV, yf, mA, yg, fW, fX, cN, mB, yh, mC int32
	var mD, mE, mF, mG, yi, cO, yj, yk, mH, yl, ym, yn, mI, bR, mJ, fY int32
	var mK, cP, mL, mM, mN, mO, cQ, mP, mQ, mR, mS, yo, mT, yp, fZ, yq int32
	var yr, ys, e, mU, mV, yt, mW, cR, yu, yv, f0, yw, mX, mY, yx, mZ int32
	var yy, yz, yA, ba, aE, f1, yB, bS, m0, m1, m2, cS, aF, m3, m4, f2 int32
	var m5, yC, f3, yD, m6, cT, bT, f4, f5, f6, f7, f8, m7, m8, m9, na int32
	var f9, nb, nc, nd, ne, nf, ga, T, yE, yF, ng, nh, yG, bU, ni, nj int32
	var nk, nl, yH, yI, cU, cV, cW, yJ, yK, yL, nm, yM, nn, cX, no, np int32
	var nq, nr, yN, gb, yO, cY, gc, yP, yQ, yR, yS, yT, yU, yV, yW, ns int32
	var yX, aj, cZ, nt, c0, gd, yY, yZ, y0, y1, y2, y3, y4, nu, U, nv int32
	var y5, y6, y7, y8, y9, za, zb, ge, gf, gg, zc, zd, ze, gh, nw, zf int32
	var zg, gi, nx, zh, gj, zi, bb, zj, gk, zk, ny, zl, gl, gm, c1, nz int32
	var zm, nA, nB, nC, nD, nE, zn, c2, zo, zp, nF, zq, nG, bc, bV, bW int32
	var zr, zs, nH, zt, nI, nJ, gn, zu, zv, zw, zx, zy, zz, nK, bX, zA int32
	var zB, zC, nL, zD, bY, nM, k, bZ, w, aG, bd, nN, gp, zE, gq, nO int32
	var b0, nP, c3, gr, c4, gs, gt, nQ, nR, zF, nS, nT, nU, nV, gu, nW int32
	var gv, gw, nX, nY, nZ, gx, n0, gy, gz, c5, c6, c7, gA, n1, n2, n3 int32
	var zG, n4, gB, n5, n6, n7, gC, gD, gE, gF, gG, c8, c9, n8, n9, oa int32
	var gH, gI, gJ, gK, gL, da, db, ob, oc, od, gM, gN, gO, oe, zH, ae int32
	var aH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, gP, dc, zR, of, be, og int32
	var zS, zT, zU, oh, zV, oi, zW, dd, b1, x, aI, bf, oj, gQ, zX, gR int32
	var ok, b2, ol, de, gS, df, gT, gU, om, on, zY, oo, op, oq, or, gV int32
	var os, gW, gX, ot, ou, ov, gY, ow, gZ, g0, dg, dh, di, g1, ox, oy int32
	var oz, zZ, oA, g2, oB, oC, oD, g3, g4, g5, g6, g7, dj, dk, oE, oF int32
	var oG, g8, g9, ha, hb, hc, dl, dm, oH, oI, oJ, hd, he, hf, oK, z0 int32
	var f, oL, oM, z1, oN, hg, hh, hi, z2, z3, z4, z5, z6, hj, oO, z7 int32
	var z8, oP, z9, aJ, oQ, oR, hk, Aa, Ab, Ac, Ad, Ae, Af, Ag, oS, V int32
	var oT, Ah, Ai, Aj, Ak, Al, Am, An, hl, hm, hn, Ao, Ap, Aq, ho, oU int32
	var Ar, As, hp, oV, At, hq, Au, bg, Av, hr, Aw, oW, Ax, hs, ht, dn int32
	var oX, Ay, oY, oZ, o0, o1, o2, Az, do, AA, AB, o3, AC, o4, bh, b3 int32
	var b4, AD, AE, o5, AF, o6, o7, hu, AG, AH, AI, AJ, AK, AL, o8, b5 int32
	var AM, AN, AO, o9, AP, b6, pa, p, b7, N, bi, b8, pb, hv, AQ, hw int32
	var pc, dp, pd, hx, hy, dq, hz, hA, pe, pf, AR, pg, ph, pi, pj, hB int32
	var pk, hC, hD, pl, pm, pn, hE, po, hF, dr, ds, dt, du, pp, dv, pq int32
	var pr, ps, pt, pu, pv, hG, hH, hI, hJ, hK, hL, dw, dx, pw, px, py int32
	var hM, hN, hO, pz, AS, af, aK, AT, AU, AV, AW, AX, AY, AZ, A0, A1 int32
	var A2, pA, bj, pB, A3, A4, A5, pC, A6, hP, A7, dy, b9, O, bk, ca int32
	var pD, hQ, A8, hR, pE, dz, pF, hS, hT, dA, hU, hV, pG, pH, A9, pI int32
	var pJ, pK, pL, hW, pM, hX, hY, pN, pO, pP, hZ, pQ, h0, dB, dC, dD int32
	var dE, pR, dF, pS, pT, pU, pV, pW, pX, h1, h2, h3, h4, h5, h6, dG int32
	var dH, pY, pZ, p0, h7, h8, h9, p1, Ba, Bb, p2, cb, p3, ia, p4, dI int32
	var p5, p6, p7, p8, dJ, p9, qa, qb, qc, Bc, qd, Bd, ib, Be, Bf, Bg int32
	var h, qe, qf, Bh, qg, dK, Bi, Bj, ic, Bk, qh, qi, Bl, qj, Bm, Bn int32
	var Bo, bl, aL, id, Bp, cc, qk, ql, qm, dL, aM, qn, qo, ie, qp, Bq int32
	var ig, Br, qq, dM, cd, ih, ii, ij, ik, il, qr, qs, qt, qu, im, qv int32
	var qw, qx, qy, qz, in, W, Bs, Bt, qA, qB, Bu, ce, qC, qD, qE, qF int32
	var Bv, Bw, dN, dO, dP, Bx, By, Bz, qG, BA, qH, dQ, qI, qJ, qK, qL int32
	var BB, io, BC, dR, ip, BD, BE, BF, BG, BH, BI, BJ, BK, qM, BL, ak int32
	var dS, cf, qN, X, BM, BN, BO, BP, BQ, BR, qO, dT, BS, BT, BU, BV int32
	var BW, BX, iq, dU, BY, qP, bm, qQ, BZ, B0, B1, qR, B2, qS, B3, dV int32
	var cg, y, aN, bn, qT, ir, B4, is, qU, ch, qV, dW, it, dX, iu, iv int32
	var qW, qX, B5, qY, qZ, q0, q1, iw, q2, ix, iy, q3, q4, q5, iz, q6 int32
	var iA, iB, dY, dZ, d0, iC, q7, q8, q9, B6, ra, iD, rb, rc, rd, iE int32
	var iF, iG, iH, iI, d1, d2, re, rf, rg, iJ, iK, iL, iM, iN, d3, d4 int32
	var rh, ri, rj, iO, iP, iQ, rk, B7, n, rl, rm, B8, rn, iR, iS, iT int32
	var B9, Ca, Cb, Cc, Cd, iU, ro, Ce, Cf, rp, Cg, al, rq, rr, Y, Ch int32
	var Ci, Cj, Ck, Cl, Cm, rs, d5, Cn, Co, Cp, Cq, Cr, Cs, Ct, rt, bo int32
	var ru, Cu, Cv, Cw, rv, Cx, iV, Cy, d6, ci, P, bp, cj, rw, iW, Cz int32
	var iX, rx, d7, ry, iY, iZ, d8, i0, i1, rz, rA, CA, rB, rC, rD, rE int32
	var i2, rF, i3, i4, rG, rH, rI, i5, rJ, i6, d9, ea, eb, ec, rK, ed int32
	var rL, rM, rN, rO, rP, rQ, i7, i8, i9, ja, jb, jc, ee, ef, rR, rS int32
	var rT, jd, je, jf, rU, CB, CC, rV, ck, rW, jg, rX, eg, rY, rZ, r0 int32
	var r1, eh, r2, r3, r4, r5, CD, r6, CE, jh, CF, CG, CH, i, r7, r8 int32
	var CI, r9, ei, CJ, CK, ji, CL, sa, sb, CM, sc, CN, CO, CP, bq, aO int32
	var jj, CQ, cl, sd, se, sf, ej, aP, sg, sh, jk, si, CR, jl, CS, sj int32
	var ek, cm, jm, jn, jo, jp, jq, sk, sl, sm, sn, jr, so, sp, sq, sr int32
	var ss, js, Z, CT, CU, st, su, CV, cn, sv, sw, sx, sy, CW, CX, el int32
	var em, en, CY, CZ, C0, sz, C1, sA, eo, sB, sC, sD, sE, C2, jt, C3 int32
	var ep, ju, C4, C5, C6, C7, C8, C9, Da, Db, sF, Dc, am, co, sG, aa int32
	var cp, Dd, De, Df, Dg, Dh, Di, sH, eq, Dj, Dk, Dl, Dm, Dn, Do, jv int32
	var er, Dp, sI, br, sJ, Dq, Dr, Ds, sK, Dt, sL, Du, es, cq, z, aQ int32
	var bs, sM, jw, Dv, jx, sN, cr, sO, et, jy, eu, jz, jA, sP, sQ, Dw int32
	var sR, sS, sT, sU, jB, sV, jC, jD, sW, sX, sY, jE, sZ, jF, jG, ev int32
	var ew, ex, jH, s0, s1, s2, Dx, s3, jI, s4, s5, s6, jJ, jK, jL, jM int32
	var jN, ey, ez, s7, s8, s9, jO, jP, jQ, jR, jS, eA, eB, ta, tb, tc int32
	var jT, jU, jV, td, Dy, o, te, tf, Dz, tg, jW, jX, jY, DA, DB, DC int32
	var DD, DE, jZ, th, DF, DG, ti, DH, an, tj, tk, ab, DI, DJ, DK, DL int32
	var DM, DN, tl, eC, DO, DP, DQ, DR, DS, DT, DU, tm, bt, tn, DV, DW int32
	var DX, to, DY, j0, DZ, eD, cs, Q, bu, ct, tp, j1, D0, j2, tq, eE int32
	var tr, j3, j4, eF, j5, j6, ts, tt, D1, tu, tv, tw, tx, j7, ty, j8 int32
	var j9, tz, tA, tB, ka, tC, kb, eG, eH, eI, eJ, tD, eK, tE, tF, tG int32
	var tH, tI, tJ, kc, kd, ke, kf, kg, kh, eL, eM, tK, tL, tM, ki, kj int32
	var kk, tN, D2, D3, D4, D5, D6, kl, km, kn, D7, tO, D8, D9, ko, tP int32
	var Ea, Eb, kp, Ec, Ed, tQ, Ee, Ef, Eg, Eh, Ei, Ej, ao, kq, Ek, El int32
	var ap, kr, Em, En, aq, ks, Eo, tR, aR, A, B, aS, kt, Ep, Eq, Er int32
	var Es, Et, tS, Eu, Ev, tT, eN, ku, Ew, Ex, tU, kv, Ey, eO, Ez, bv int32
	var EA, d, kw, tV, EB, EC, ED, bw, aT, kx, EE, cu, tW, tX, tY, eP int32
	var aU, tZ, t0, ky, t1, EF, kz, EG, t2, eQ, cv, kA, kB, kC, kD, kE int32
	var t3, t4, t5, t6, kF, t7, t8, t9, ua, eR, kG, kH, EH, EI, ub, uc int32
	var ud, aV, j, eS, C, t, ar, EJ, EK, ue, EL, EM, EN, ac, EO, EP int32
	var kI, kJ, kK, EQ, ER, ES, kL, uf, ET, EU, cw, ug, EV, eT, uh, kM int32
	var ui, uj, uk, ul, EW, um, un, eU, uo, EX, EY, EZ, E0, bx, aW, kN int32
	var E1, cx, up, uq, ur, eV, aX, us, ut, kO, uu, E2, kP, E3, uv, eW int32
	var cy, kQ, kR, kS, kT, kU, uw, ux, uy, uz, kV, uA, uB, uC, uD, uE int32
	var H, uF, uG, E4, E5, uH, E6, E7, E8, E9, Fa, uI, Fb, Fc, Fd, uJ int32
	var uK, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, uL, Fm, Fn, uM, Fo, Fp, Fq int32
	var uN, Fr, Fs, uO, by, uP, Ft, eX, uQ, uR, uS, uT, kW, uU, uV, uW int32
	var uX, uY, kX, kY, uZ, u0, eY, Fu, kZ, u1, Fv, Fw, Fx, Fy, bz, aY int32
	var k0, Fz, cz, u2, u3, u4, eZ, aZ, u5, u6, k1, u7, FA, k2, FB, u8 int32
	var e0, cA, k3, k4, k5, k6, k7, u9, va, vb, vc, k8, vd, ve, vf, vg int32
	var vh, I, vi, vj, FC, FD, vk, FE, FF, FG, FH, FI, vl, FJ, FK, FL int32
	var vm, vn, FM, FN, FO, FP, FQ, FR, FS, FT, vo, FU, FV, vp, FW, FX int32
	var FY, vq, FZ, F0, vr, bA, F1, cB, vs, vt, k9, vu, vv, vw, vx, F2 int32
	var bB, bC, F3, vy, F4, F5, F6, vz, F7, vA, vB, F8, F9, Ga, ad, Gb int32
	var Gc, vC, Gd, e1, vD, la, vE, vF, vG, vH, Ge, vI, vJ, lb, Gf, vK int32
	var vL, Gg, J, D, vM, vN, Gh, Gi, vO, Gj, Gk, Gl, Gm, Gn, vP, Go int32
	var Gp, Gq, vQ, vR, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, vS, Gz, GA, vT int32
	var GB, GC, GD, vU, GE, GF, vV, bD, vW, GG, e2, vX, vY, vZ, v0, lc int32
	var v1, v2, v3, v4, v5, ld, le, v6, v7, lf, GH, GI, v8, v9, GJ, K int32
	var E, wa, wb, GK, GL, wc, GM, GN, GO, GP, GQ, wd, GR, GS, GT, we int32
	var wf, GU, GV, GW, GX, GY, GZ, G1, G2, wg, G3, G4, wh, G5, G6, G7 int32
	var wi, G8, G9, wj, bE, Ha, cC, wk, wl, lg, wm, wn, wo, wp, Hb, bF int32
	var bG, Hc, R, as, Hd, wq, He, Hf, e3, wr, ws, Hg, e4, lh, Hh, li int32
	var lj, lk, Hi, Hj, Hk, ll, wt, Hl, Hm, lm, wu, Hn, Ho, wv, ww, wx int32
	var Hp, ln, Hq, Hr, lo, lp, lq, lr, Hs, Ht, Hu, ls, wy, Hv, Hw, lt int32
	var wz, Hx, Hy, wA, Hz, bH, HA, HB, HC, HD, HE, wB, HF, HG, wC, e5 int32
	var lu, HH, wD, HI, e6, HJ, wE, wF, wG, wH, lv, e7, HK, HL, HM, at int32
	var au, HN, e8, HO int32
	var e9, HP, HQ, wI, a0, HR, q, s, wJ, HS, HT, HU, HV, HW, HX, wK int64
	var wL, wM, av, wN, HY, HZ, H0, H1, H2, H3, wO, wP, wQ, aw, wR, wS int64
	var wT, ax, wU, wV, wW, ay, wX, wY, wZ, az, w0, w1, w2, aA, a1, a2 int64
	var F, v, bI, a3, H4, cD, w3, H5, cE, G, H6, lw, fa, w4, lx, ly int64
	var H7, fb, w5, lz, bJ, bK, lA, lB, fc, w6, lC, lD, H8, fd, w7, lE int64
	var bL, bM, bN, ag, w8, H9, cF, w9, xa, a4, xb, xc, xd, lF, lG, lH int64
	var lI int64
	_ = Hd
	bO = 0
	e9 = 0
	xe = m.G0
	L = xe - 32
	m.G0 = L
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lJ != 0 {
		goto cc
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cG == 0 {
		goto cd
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cG)+420))
	if lK == 0 {
		aC = cG
		cJ = fe
		goto U
	}
	lL = lK
	lM = cG
ce:
	aB = lL
	a5 = lM
	ff = fe
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = L + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+392)))
	if xf != 0 {
		goto cg
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if l5 == 0 {
		goto p
	}
	cI = a6 + 8
	l6 = l5 << 4
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xj = *(*int32)(unsafe.Add(a, uint32(cI)))
	if xj == l3 {
		mb = cI
		fl = 0
		goto aM
	}
	l7 = 16
	l8 = l6 - l7
	if l8 != 0 {
		cI = cI + l7
		l6 = l8
		goto ch
	}
p:
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	me = 0
	if base.B2i32(xl == me)|base.B2i32(l3 == 536871015) == me {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
aN:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	if xn != 0 {
		goto cj
	}
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+28)))
	fm = ff + xo
	mg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if mg == 0 {
		goto ck
	}
	fo = mg
	fp = a5
cl:
	if fo != 0 {
		aB = fo
		a5 = fp
		ff = fm
		goto cf
	}
	aC = fp
	cJ = fm
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)+400))
	r = bQ + 240
	ai = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(bQ)+460))
	xq = *(*int32)(unsafe.Add(a, uint32(bQ)+308))
	mh = *(*int32)(unsafe.Add(a, uint32(bQ)+304))
	xr = *(*int32)(unsafe.Add(a, uint32(mh)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	m.StepsLeft = b - 1
	xt = m.T0[xs].(func(*base.Module, int32) int32)(m, mh)
	a = m.M
	b = m.StepsLeft
	if xq != xt {
		goto cm
	}
	bv = bQ + 304
	EA = m.G0
	d = EA - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l3
	if l3&-268435456 == 268435456 {
		goto cn
	}
	bw = 0
	aT = *(*int32)(unsafe.Add(a, uint32(d+40)))
	kx = aT & -268238848
	if kx != 537001984 {
		goto co
	}
	cu = int32(uint32(aT) >> 6)
	tW = cu & 255
	if uint32(tW) <= 9 {
		goto cp
	}
	if uint32(tW) <= 35 {
		eP = cu + 87
		goto V
	}
	tX = cu & 255
	if uint32(tX) <= 61 {
		eP = cu + 29
		goto V
	}
	if tX == 62 {
		goto cq
	}
	tY = 95
cr:
	eP = tY
V:
	aU = aT & 63
	if uint32(aU) <= 9 {
		goto cs
	}
	if uint32(aU) <= 35 {
		goto ct
	}
	if uint32(aU) <= 61 {
		goto cu
	}
	if aU == 62 {
		goto cv
	}
	tZ = 95
cw:
	eQ = tZ
W:
	cv = eP
	kA = eQ
	kB = bw
	kC = bw
	kD = 1
	kE = 0
aO:
	t3 = 0
	if kE == t3 {
		goto cx
	}
	t6 = cv
	kF = t3
cy:
	if kB == 0 {
		t9 = kF
		goto aP
	}
	t7 = 5
	t8 = -1640531527
	ua = base.I32_rotl((t6&255^base.I32_rotl(kF, t7))*t8, t7) * t8
cz:
	eR = ua
cA:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+52)))
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(kG)
	kH = a7 + 40
	switch kG {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2:
		goto X
	default:
	}
q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
n:
	HN = m.G0
	e8 = HN - 16
	m.G0 = e8
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(e8))) = at
	m.StepsLeft = b - 1
	HO = Fn10873(m, 8584077, e8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = HO
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	lI = lG&255 | (lF&65280 | (base.I64_extend_i32_u(lv)&65535<<16 | lH))
	*(*int64)(unsafe.Add(a, uint32(L))) = lI
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = lI
	m.StepsLeft = b - 1
	HK = Fn3096(m, l1, e7, l3, L)
	a = m.M
	b = m.StepsLeft
	if HK == 0 {
		goto cD
	}
cE:
	*(*int64)(unsafe.Add(a, uint32(l0))) = lI
	m.G0 = L + 32
	m.StepsLeft = b
	return
aQ:
	lv = wF + wH
	e7 = wG
	lF = xb
	lG = xc
	lH = xd
	goto Y
cc:
	lL = lJ
	lM = l2
	goto ce
cd:
	aC = l2
	cJ = fe
	goto U
aM:
	mc = 0
	*(*uint16)(unsafe.Add(a, uint32(ah)+9)) = uint16(mc)
	xk = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(xk)
	*(*uint8)(unsafe.Add(a, uint32(ah)+11)) = uint8(mc)
	if fl != 0 {
		goto cF
	}
	md = mb
cG:
	HP = *(*int64)(unsafe.Add(a, uint32(md)+8))
	*(*int64)(unsafe.Add(a, uint32(ah))) = HP
	goto aN
aR:
	if uint32(l9) < 2 {
		goto p
	}
	mb = 0
	fl = ma
	goto aM
cg:
	xg = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if xg == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	lN = -2
	lO = l3 * -1640531527
	if uint32(lO) <= 1 {
		goto cH
	}
	cH = lO & lN
cI:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fg = int32(uint32(cH) >> (uint(lP) % 32))
	fh = *(*int32)(unsafe.Add(a, uint32(bP+fg<<2)))
	if fh == 0 {
		goto p
	}
	lQ = 32 - lP
	if bP != 0 {
		goto cJ
	}
	lR = 0
cK:
	lS = bP + lR<<2
	if cH == fh&-2 {
		goto cL
	}
cM:
	lU = -1
	lV = int32(int64(lU<<(uint(lQ)%32)) ^ int64(lU))
	lW = lV & (fg + 1)
	lX = *(*int32)(unsafe.Add(a, uint32(bP+lW<<2)))
	if lX == 0 {
		goto p
	}
	fi = 2
	fj = lW
	fk = lX
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == fk&-2 {
		goto cO
	}
cP:
	lZ = (fi + fj) & lV
	l4 = *(*int32)(unsafe.Add(a, uint32(bP+lZ<<2)))
	if l4 != 0 {
		fi = fi + 1
		fj = lZ
		fk = l4
		goto cN
	}
	goto p
cH:
	cH = lN
	goto cI
cJ:
	lR = int32(1) << (uint(lQ) % 32)
	goto cK
cL:
	lT = lS + fg<<4
	xh = *(*int32)(unsafe.Add(a, uint32(lT)))
	if l3 == xh {
		l9 = fh
		ma = lT
		goto aR
	}
	goto cM
cO:
	lY = lS + fj<<4
	xi = *(*int32)(unsafe.Add(a, uint32(lY)))
	if l3 == xi {
		l9 = fk
		ma = lY
		goto aR
	}
	goto cP
cF:
	md = fl
	goto cG
ci:
	xm = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = xm
	HQ = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = HQ
	goto aN
cj:
	wI = 6
	a0 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	mf = base.I32_wrap_i64(int64(uint64(a0) >> 16))
	if a0&255 == wI {
		wF = mf
		wG = a5
		wH = ff
		xb = a0
		xc = wI
		xd = a0 & 72057589742960640
		goto aQ
	}
	lv = mf
	e7 = a5
	lF = a0
	lG = a0
	lH = a0 & -4294967296
	goto Y
ck:
	fn = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if fn == 0 {
		aC = a5
		cJ = fm
		goto U
	}
	xp = *(*int32)(unsafe.Add(a, uint32(fn)+420))
	fo = xp
	fp = fn
	goto cl
aS:
	xa = 6
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	wE = base.I32_wrap_i64(int64(uint64(a4) >> 16))
	if a4&255 != xa {
		goto cQ
	}
	wF = wE
	wG = aC
	wH = cJ
	xb = a4
	xc = xa
	xd = a4 & 72057589742960640
	goto aQ
cm:
	u = L + 16
	xu = m.G0
	c = xu - 128
	m.G0 = c
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+52)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fq)
	fr = a7 + 40
	switch fq {
	case 0:
		goto cR
	case 1:
		goto cS
	case 2:
		goto Z
	default:
	}
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Ey = m.G0
	eO = Ey - 16
	m.G0 = eO
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(eO))) = aD
	m.StepsLeft = b - 1
	Ez = Fn10873(m, 8584077, eO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = Ez
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aD = l3 & 268435455
	g = a7 + 8
	fs = base.B2i32(l3&-268435456 != 268435456)
	cK = fq
	l = bO
	S = bO
	q = e9
	s = e9
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch cK&255 - 1 {
	case 0:
		goto cT
	case 1:
		goto aT
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8593499
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	xw = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(c))) = xw
	goto Z
cS:
	xv = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = xv
	HR = *(*int64)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(c))) = HR
	goto Z
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = tU
	cK = 0
	l = aS
	S = kt
	q = w3
	s = a3
	goto ab
r:
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 3 <= uint32(Ex) {
		goto f
	}
	m.G0 = c + 128
	goto aS
F:
	kt = a8 + S
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch Ep {
	case 0:
		goto cW
	case 1:
		goto cX
	case 2:
		tS = 0
		goto aV
	default:
		goto f
	}
a:
	if B == 0 {
		aS = A
		bI = F
		a3 = v
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = v
	goto r
o:
	A = aR
	B = 1
	F = a1
	v = a2
	goto a
aW:
	aR = tR
	a1 = q
	a2 = 4294901768
	goto o
cY:
	En = m.G0
	aq = En - 1056
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 8469273
	ks = aq + 32
	m.StepsLeft = b - 1
	Fn3720(m, ks, 8452071, aq+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aq))) = ks
	Eo = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, Eo, 8631474, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ks
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	El = m.G0
	ap = El - 1056
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 8469273
	kr = ap + 32
	m.StepsLeft = b - 1
	Fn3720(m, kr, 8452071, ap+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ap))) = kr
	Em = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, Em, 8631474, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = kr
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Ej = m.G0
	ao = Ej - 1056
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 8469273
	kq = ao + 32
	m.StepsLeft = b - 1
	Fn3720(m, kq, 8452071, ao+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ao))) = kq
	Ek = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, Ek, 8631474, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = kq
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(u))) = -65536
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Ei << 24
	goto r
c1:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8588616
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(u))) = -65536
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Eh << 24
	goto r
aY:
	*(*int32)(unsafe.Add(a, uint32(u))) = -65023
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Eg << 24
	goto r
c3:
	if a8 != 0 {
		goto aX
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch D3 {
	case 0:
		goto c4
	case 1:
		goto c5
	default:
		goto f
	}
c6:
	if a8 == 0 {
		aS = l
		bI = q
		a3 = s
		goto F
	}
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch CC {
	case 0:
		goto c7
	case 1:
		goto c8
	default:
		goto f
	}
c9:
	if a8 == 0 {
		aS = l
		bI = q
		a3 = s
		goto F
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch Bb {
	case 0:
		goto da
	case 1:
		goto db
	default:
		goto f
	}
dc:
	if a8 == 0 {
		aS = l
		bI = q
		a3 = s
		goto F
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch x2 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
		goto f
	}
aZ:
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	switch x1 {
	case 0:
		goto dc
	case 1, 2, 3, 4, 5, 6, 7, 8, 11:
		goto c9
	case 9, 13:
		goto c2
	case 10:
		goto c3
	case 12:
		goto aY
	case 14:
		goto c6
	case 15, 16:
		goto c1
	default:
		aS = l
		bI = q
		a3 = s
		goto F
	}
df:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	xU = *(*int32)(unsafe.Add(a, uint32(fM)+76))
	if uint32(xU) <= uint32(fK) {
		goto k
	}
	xV = *(*int32)(unsafe.Add(a, uint32(fM)+80))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(xV+fK*20)+18)))
	if xW&4 == 0 {
		goto dg
	}
	fO = fM
dh:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xZ = *(*int32)(unsafe.Add(a, uint32(fO)+100))
	if uint32(xZ) <= uint32(mw) {
		goto k
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(fO)+104))
	a8 = fJ
	mx = x0 + mw*20 + 16
	goto aZ
a0:
	a8 = mu
	mx = mt + 4
	goto aZ
a1:
	switch ms & 255 {
	case 0:
		goto di
	case 1:
		goto df
	case 2:
		goto aY
	default:
		goto f
	}
ac:
	ms = fI
	fJ = base.B2i32(fH&255 != 13)
	goto a1
ad:
	fH = fG
	fI = 0
	goto ac
cU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+4)))
	if int32(1)<<(uint(cM)%32)&12800 != 0 {
		goto dj
	}
	mq = 0
dk:
	if mq != 0 {
		fG = cM
		goto ad
	}
	mr = 0
	xS = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if xS == mr {
		mt = cL
		mu = mr
		goto a0
	}
	fG = cM
	goto ad
aT:
	ft = 1
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch xy - ft {
	case 0:
		goto dl
	case 1:
		fz = ft
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	xx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if xx == -1 {
		goto cV
	}
	goto aT
dm:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	mn = 0
	if fz == mn {
		ms = fA
		fJ = mn
		goto a1
	}
	switch fA {
	case 0:
		goto dn
	case 1:
		goto do
	case 2:
		fH = 12
		fI = fA
		goto ac
	default:
		goto f
	}
dp:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.StepsLeft = b - 1
	Fn10874(m, fx, mi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	goto dm
dl:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	xz = *(*int32)(unsafe.Add(a, uint32(fw)+76))
	if uint32(xz) <= uint32(fu) {
		goto dr
	}
	xA = *(*int32)(unsafe.Add(a, uint32(fw)+80))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(xA+fu*20)+18)))
	if xB&4 == 0 {
		goto ds
	}
	fy = fw
dt:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xE = *(*int32)(unsafe.Add(a, uint32(fy)+100))
	if uint32(xE) <= uint32(mj) {
		goto dp
	}
	xF = *(*int32)(unsafe.Add(a, uint32(fy)+104))
	mk = xF + mj*20
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+16)))
	if int32(1)<<(uint(ml)%32)&12800 != 0 {
		goto du
	}
	mm = 0
dv:
	if mm != 0 {
		fz = ft
		goto ae
	}
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+17)))
	fz = int32(uint32(xG&2) >> 1)
	goto ae
ds:
	fx = fu - 1
	mi = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if uint32(mi) <= uint32(fx) {
		goto dq
	}
	xC = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	xD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xC+fx<<2)))))
	fy = xD
	goto dt
du:
	mm = base.B2i32(uint32(ml) <= 13)
	goto dv
dn:
	xQ = *(*int32)(unsafe.Add(a, uint32(c)))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(xQ)+4)))
	fG = xR
	goto ad
do:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	xH = *(*int32)(unsafe.Add(a, uint32(fD)+76))
	if uint32(xH) <= uint32(fB) {
		goto k
	}
	xI = *(*int32)(unsafe.Add(a, uint32(fD)+80))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(xI+fB*20)+18)))
	if xJ&4 == 0 {
		goto dw
	}
	fF = fD
dx:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xM = *(*int32)(unsafe.Add(a, uint32(fF)+100))
	if uint32(xM) <= uint32(mp) {
		goto k
	}
	xN = *(*int32)(unsafe.Add(a, uint32(fF)+104))
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(xN+mp*20)+16)))
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	fH = xO
	fI = xP
	goto ac
dw:
	fE = fB - 1
	mo = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	if uint32(mo) <= uint32(fE) {
		at = fE
		au = mo
		goto n
	}
	xK = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	xL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xK+fE<<2)))))
	fF = xL
	goto dx
dj:
	mq = base.B2i32(uint32(cM) <= 13)
	goto dk
di:
	xT = *(*int32)(unsafe.Add(a, uint32(c)))
	mt = xT
	mu = fJ
	goto a0
dg:
	fN = fK - 1
	mv = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if uint32(mv) <= uint32(fN) {
		at = fN
		au = mv
		goto n
	}
	xX = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	xY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xX+fN<<2)))))
	fO = xY
	goto dh
a2:
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+2)))
	if yl&1 != 0 {
		goto dy
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch yn {
	case 0:
		goto dz
	case 1:
		goto dA
	default:
		goto f
	}
de:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	x7 = *(*int32)(unsafe.Add(a, uint32(fR)+76))
	if uint32(fP) < uint32(x7) {
		goto dB
	}
K:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	x3 = *(*int32)(unsafe.Add(a, uint32(c)))
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+16))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5+32)))
	mH = x6 + 40
	goto a2
dC:
	mH = yk + cO*36
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	m.StepsLeft = b - 1
	Fn10874(m, fS, my)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	x8 = *(*int32)(unsafe.Add(a, uint32(fR)+80))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(x8+fP*20)+18)))
	if x9&4 == 0 {
		goto dE
	}
	fT = fR
dF:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yc = *(*int32)(unsafe.Add(a, uint32(fT)+100))
	if uint32(yc) <= uint32(mz) {
		goto K
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = *(*int32)(unsafe.Add(a, uint32(yd)))
	ye = *(*int32)(unsafe.Add(a, uint32(fT)+104))
	fV = *(*int32)(unsafe.Add(a, uint32(ye+mz*20)+12))
	if fV == 0 {
		cO = fU
		goto a4
	}
	yf = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if uint32(yf) <= uint32(fU) {
		goto K
	}
	mA = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	yg = *(*int32)(unsafe.Add(a, uint32(a9)+80))
	fW = yg + fU*20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	if uint32(mA) < uint32(fX) {
		goto a3
	}
	cN = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	mB = mA - fX
	if base.B2i32(cN != -1)&base.B2i32(uint32(mB) < uint32(cN)) != 0 {
		goto a3
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+18)))
	if yh&4 != 0 {
		goto dG
	}
	mC = fV - 1
	if cN == -1 {
		goto dH
	}
	mD = cN
dI:
	if uint32(mD) <= uint32(mC) {
		goto K
	}
	mE = 2
	mF = *(*int32)(unsafe.Add(a, uint32(a9)+96))
	if mF != 0 {
		goto dJ
	}
	mG = 4
dK:
	yi = *(*int32)(unsafe.Add(a, uint32(mC<<(uint(mE)%32)+mG)))
	cO = yi & 268435455
a4:
	yj = *(*int32)(unsafe.Add(a, uint32(a9)+84))
	if uint32(yj) <= uint32(cO) {
		goto K
	}
	yk = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	goto dC
dE:
	fS = fP - 1
	my = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if uint32(my) <= uint32(fS) {
		goto dD
	}
	ya = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	yb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ya+fS<<2)))))
	fT = yb
	goto dF
dG:
	cO = fV
	goto a4
dH:
	mD = mB
	goto dI
dJ:
	mG = mF + fX<<(uint(mE)%32)
	goto dK
dy:
	*(*int32)(unsafe.Add(a, uint32(u))) = -65536
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ym << 24
	goto r
dA:
	m.StepsLeft = b - 1
	f = Fn5668(m, c+72, c)
	a = m.M
	b = m.StepsLeft
	oL = 0
	oM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if oM == z1 {
		A = l
		B = oL
		F = q
		v = s
		goto a
	}
	oN = oM
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	z2 = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if uint32(z2) <= uint32(hg) {
		goto k
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3+oN<<2)))
	z5 = *(*int32)(unsafe.Add(a, uint32(hi)+80))
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(z5+hg*20)+18)))
	if z6&4 != 0 {
		goto dM
	}
	hj = hg - 1
	oO = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if uint32(oO) <= uint32(hj) {
		at = hj
		au = oO
		goto n
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	z8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z7+hj<<2)))))
	oP = z8
dN:
	m.StepsLeft = b - 1
	z9 = Fn3176(m, r, l3, oP, z4&1073741823)
	a = m.M
	b = m.StepsLeft
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	oQ = aJ & 7
	if z9 != 0 {
		goto dO
	}
	if oQ == 0 {
		goto dP
	}
	pA = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	pB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(aJ&1 == pA)|base.B2i32(uint32(pB) <= uint32(bj)) == pA {
		goto dQ
	}
dR:
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	pC = *(*int32)(unsafe.Add(a, uint32(A5+bj<<2)))
	if pC&1073741824 != 0 {
		goto dS
	}
	hP = 0
	if base.B2i32(aJ&2 == hP)|(base.B2i32(aJ&8 == hP)|base.B2i32(pC&1073741823 == hP))&base.B2i32(uint32(bj) < uint32(pB)) != 0 {
		dy = bj
		goto af
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = A7 + 1
	dy = bj
af:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dy + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if b9&16 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if O == bk {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if b9&7 == 0 {
		goto dT
	}
	pE = b9 & 1
	dz = *(*int32)(unsafe.Add(a, uint32(f)+48))
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+42)))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b9&2 == 0 {
		goto dU
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if pE != 0 {
		goto dV
	}
	h5 = O
	h6 = ca + O<<2
	dG = dz
	dH = pQ
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = *(*int32)(unsafe.Add(a, uint32(h6)))
	if pY&1073741823 != 0 {
		goto g
	}
	if pY&1073741824 != 0 {
		goto dX
	}
	if uint32(h5) < uint32(hS) {
		h7 = dG
		h8 = dH
		goto a5
	}
	p0 = dH + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p0
	h7 = dG
	h8 = p0
a5:
	h9 = h5 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h9
	if h9 != bk {
		h5 = h9
		h6 = h6 + 4
		dG = h7
		dH = h8
		goto dW
	}
g:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if p1 != Ba {
		oN = p1
		goto dL
	}
	A = l
	B = oL
	F = q
	v = s
	goto a
dz:
	mI = c + 72
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	switch fY - 1 {
	case 0:
		goto dY
	case 1, 2, 3, 6:
		goto dZ
	case 4, 5:
		mT = 16777216
		goto d0
	case 7:
		goto d1
	default:
	}
ag:
	mT = 0
d0:
	m.StepsLeft = b - 1
	yp = Fn5666(m, mI, fY, mJ, mT)
	a = m.M
	b = m.StepsLeft
	e = yp
d2:
	mU = 0
	mV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	yt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if mV == yt {
		A = l
		B = mU
		F = q
		v = s
		goto a
	}
	mW = mV
	cR = l
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	yv = *(*int32)(unsafe.Add(a, uint32(yu+mW<<2)))
	f0 = yv & -4
	yw = *(*int32)(unsafe.Add(a, uint32(f0)))
	mX = 192
	if yw&mX == mX {
		goto d4
	}
	mY = 20
d5:
	yx = *(*int32)(unsafe.Add(a, uint32(f0+mY)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	if fs == 0 {
		goto d6
	}
	ba = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f1 = aE & -268238848
	if f1 != 537001984 {
		goto d7
	}
	bS = int32(uint32(aE) >> 6)
	m0 = bS & 255
	if uint32(m0) <= 9 {
		goto d8
	}
	if uint32(m0) <= 35 {
		cS = bS + 87
		goto ah
	}
	m1 = bS & 255
	if uint32(m1) <= 61 {
		cS = bS + 29
		goto ah
	}
	if m1 == 62 {
		goto d9
	}
	m2 = 95
ea:
	cS = m2
ah:
	aF = aE & 63
	if uint32(aF) <= 9 {
		goto eb
	}
	if uint32(aF) <= 35 {
		goto ec
	}
	if uint32(aF) <= 61 {
		goto ed
	}
	if aF == 62 {
		goto ee
	}
	m3 = 95
ef:
	cT = m3
ai:
	bT = cS
	f4 = cT
	f5 = ba
	f6 = ba
	f7 = 1
	f8 = 0
a6:
	m7 = 0
	if f8 == m7 {
		goto eg
	}
	na = bT
	f9 = m7
eh:
	if f5 == 0 {
		nd = f9
		goto a7
	}
	nb = 5
	nc = -1640531527
	ne = base.I32_rotl((na&255^base.I32_rotl(f9, nb))*nc, nb) * nc
ei:
	nf = ne
ej:
	if nf != yx {
		gP = cR
		goto a8
	}
	if cR == 0 {
		goto ek
	}
	cZ = cR
el:
	if f0 != cZ {
		gP = cZ
		goto a8
	}
	nt = -1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if c0&7 == 0 {
		U = nt
		goto L
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	yY = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(gd) < uint32(yY) {
		U = nt
		goto L
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(yZ+gd<<2))))
	if y0&1 != 0 {
		goto em
	}
	if c0&1 == 0 {
		goto a9
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(y2) <= uint32(gd) {
		goto a9
	}
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	U = y3
L:
	if c0&8 != 0 {
		ae = U
		goto l
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	y5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(nv) < uint32(y5) {
		ae = U
		goto l
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(y6) <= uint32(nv) {
		ae = U
		goto l
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch y7 {
	case 0:
		goto en
	case 1:
		goto eo
	default:
		goto f
	}
aj:
	yq = *(*int32)(unsafe.Add(a, uint32(fZ)))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+4))
	m.StepsLeft = b - 1
	ys = Fn5666(m, mI, fY, mJ, yr)
	a = m.M
	b = m.StepsLeft
	e = ys
	goto d2
dY:
	mS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+4)))
	if yo != 0 {
		goto ag
	}
	fZ = mS
	goto aj
d1:
	mO = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if mO != 0 {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	mK = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if mK != 0 {
		goto er
	}
es:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
et:
	fZ = cP
	goto aj
er:
	cP = mK
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+4)))
	if uint32(mL) <= 14 {
		goto ev
	}
ew:
	mN = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if mN != 0 {
		cP = mN
		goto eu
	}
	goto es
ev:
	mM = int32(1) << (uint(mL) % 32)
	if mM&19871 != 0 {
		goto et
	}
	if mM&12384 != 0 {
		goto ag
	}
	goto ew
ex:
	fZ = cQ
	goto aj
ep:
	cQ = mO
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+4)))
	if uint32(mP) <= 14 {
		goto ez
	}
eA:
	mR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if mR != 0 {
		cQ = mR
		goto ey
	}
	goto eq
ez:
	mQ = int32(1) << (uint(mP) % 32)
	if mQ&19871 != 0 {
		goto ex
	}
	if mQ&12384 != 0 {
		goto ag
	}
	goto eA
eB:
	A = gP
	B = mU
	F = q
	v = s
	goto a
d4:
	mY = 28
	goto d5
a8:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if dc&7 == 0 {
		goto eC
	}
	of = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+108))
	og = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(dc&1 == of)|base.B2i32(uint32(og) <= uint32(be)) == of {
		goto eD
	}
eE:
	zU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oh = *(*int32)(unsafe.Add(a, uint32(zU+be<<2)))
	if oh&1 != 0 {
		goto eF
	}
	oi = 0
	if base.B2i32(dc&2 == oi)|(base.B2i32(dc&8 == oi)|base.B2i32(uint32(oh) < 4))&base.B2i32(uint32(be) < uint32(og)) != 0 {
		dd = be
		goto ak
	}
	zW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = zW + 1
	dd = be
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dd + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if b1&16 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if x == aI {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if b1&7 == 0 {
		goto eG
	}
	ok = b1 & 1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b1&2 == 0 {
		goto eH
	}
	ow = b1 & 8
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ok != 0 {
		goto eI
	}
	if ow != 0 {
		goto eJ
	}
	hb = x
	hc = bf + x<<2
	dl = gZ
	dm = b2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 3 < uint32(oH) {
		goto b
	}
	if oH&1 != 0 {
		goto eL
	}
	if uint32(hb) < uint32(de) {
		hd = dl
		he = dm
		goto ba
	}
	oJ = dl + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = oJ
	hd = oJ
	he = dm
ba:
	hf = hb + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = hf
	if hf != aI {
		hb = hf
		hc = hc + 4
		dl = hd
		dm = he
		goto eK
	}
b:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if oK != z0 {
		mW = oK
		cR = gP
		goto d3
	}
	goto eB
d6:
	mZ = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(mZ) <= uint32(aD) {
		kv = mZ
		goto aa
	}
	yy = *(*int32)(unsafe.Add(a, uint32(r)+32))
	yz = *(*int32)(unsafe.Add(a, uint32(yy+aD<<2)))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	nf = yA
	goto ej
a7:
	ne = nd
	goto ei
eM:
	m6 = 1
	bT = aE
	f4 = ba
	f5 = m6
	f6 = ba
	f7 = ba
	f8 = m6
	goto a6
eN:
	m4 = aE & 255
	f2 = 10
	m5 = base.I32_div_u_s(m4, f2)
	yC = base.I32_rem_u_s(m5, f2)
	f3 = 48
	yD = base.I32_div_u_s(m4, int32(100))
	bT = yD | f3
	f4 = yC | f3
	f5 = 1
	f6 = aE - m5*f2 | f3
	f7 = ba
	f8 = 0
	goto a6
d7:
	if f1 == 536936448 {
		goto eM
	}
	if f1 != 536870912 {
		goto eN
	}
	yB = *(*int32)(unsafe.Add(a, uint32(aE&65535*12)+uint32(_consts[6])))
	nd = yB
	goto a7
d8:
	cS = bS | 48
	goto ah
d9:
	m2 = 36
	goto ea
eb:
	cT = aF | 48
	goto ai
ec:
	cT = aF + 87
	goto ai
ed:
	cT = aF + 29
	goto ai
ee:
	m3 = 36
	goto ef
eg:
	m8 = 255
	if f7 != 0 {
		goto eO
	}
	m9 = f6
eP:
	na = m9
	f9 = (bT&m8 | f4&m8<<16) * -1640531527
	goto eh
eO:
	m9 = bT
	goto eP
ek:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+100))
	if l3&-268435456 == 268435456 {
		goto eQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	gc = l3 & -268238848
	if gc != 537001984 {
		goto eR
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[7])))
	yU = *(*int32)(unsafe.Add(a, uint32(yT+l3&65535<<2)))
	aj = yU
s:
	if aj == 0 {
		goto c0
	}
	cZ = aj
	goto el
bb:
	yX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(yX+T<<2))) = cU
	aj = cU
	goto s
eS:
	m.StepsLeft = b - 1
	Fn10874(m, T, gb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.StepsLeft = b - 1
	Fn10874(m, T, nh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aj = ns
	goto s
eQ:
	T = l3 & 268435455
	yE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(T) < uint32(yE) {
		goto eU
	}
eV:
	nh = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(nh) <= uint32(T) {
		goto eT
	}
	yG = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(yG+T<<2)))
	ni = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ni | 4
	nj = bU + 12
	nk = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ni&1 == 0 {
		goto eW
	}
	m.StepsLeft = b - 1
	yI = Fn6723(m, ga, nl, nj, nk)
	a = m.M
	b = m.StepsLeft
	cU = yI
eX:
	if cU == 0 {
		goto eY
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(T) < uint32(cV) {
		goto bb
	}
	cW = T - cV + 1
	yJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(yJ-cV) < uint32(cW) {
		goto eZ
	}
	nm = cV
e0:
	yM = *(*int32)(unsafe.Add(a, uint32(g)))
	nn = 2
	cX = yM + nm<<(uint(nn)%32)
	no = cX + cW<<(uint(nn)%32)
	np = cX + 4
	if uint32(np) < uint32(no) {
		goto e1
	}
	nq = np
e2:
	nr = (nq+(cX^-1))&-4 + 4
	if nr != 0 {
		goto e3
	}
e4:
	yN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gb = yN + cW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gb
	if uint32(gb) <= uint32(T) {
		goto eS
	}
	goto bb
eU:
	yF = *(*int32)(unsafe.Add(a, uint32(g)))
	ng = *(*int32)(unsafe.Add(a, uint32(yF+T<<2)))
	if ng != 0 {
		ns = ng
		goto bc
	}
	goto eV
eW:
	m.StepsLeft = b - 1
	yH = Fn6722(m, ga, nl, nj, nk)
	a = m.M
	b = m.StepsLeft
	cU = yH
	goto eX
eY:
	aj = 0
	goto s
e5:
	yO = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(yO)
	aj = 0
	goto s
eZ:
	m.StepsLeft = b - 1
	yK = Fn1587(m, g, cW)
	a = m.M
	b = m.StepsLeft
	if yK == 0 {
		goto e5
	}
	yL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nm = yL
	goto e0
e1:
	nq = no
	goto e2
e3:
	base.MemoryFill(m, cX, int32(0), nr)
	goto e4
e6:
	yV = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[7])))
	yW = *(*int32)(unsafe.Add(a, uint32(yV+l3&255<<2)+uint32(_consts[8])))
	ns = yW
	goto bc
eR:
	if gc == 536936448 {
		yR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[7])))
		yS = *(*int32)(unsafe.Add(a, uint32(yR+l3&255<<2)+uint32(_consts[9])))
		aj = yS
		goto s
	}
	if gc != 536870912 {
		goto e6
	}
	yP = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[10])))
	yQ = *(*int32)(unsafe.Add(a, uint32(yP+l3&65535<<2)))
	aj = yQ
	goto s
em:
	y1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	U = y1
	goto L
a9:
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if c0&2 != 0 {
		goto e7
	}
	nu = -1
e8:
	U = nu
	goto L
e7:
	nu = y4
	goto e8
l:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	zI = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aH) < uint32(zI) {
		av = 0
		goto t
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(aH) < uint32(zJ) {
		goto e9
	}
	zL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(aH) < uint32(zL) {
		av = 512
		goto t
	}
	zM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(aH) < uint32(zM) {
		av = 768
		goto t
	}
	zN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(aH) < uint32(zN) {
		goto fa
	}
	zP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(aH) < uint32(zP) {
		av = 1280
		goto t
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(aH) < uint32(zQ) {
		goto fb
	}
	wM = 2048
fc:
	av = wM
t:
	aR = cZ
	a1 = av
	a2 = av | (base.I64_extend_i32_u(ae&16777215)<<32 | base.I64_extend_i32_u(S)&65535<<16) | 6
	goto o
bd:
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(nF)+3)))
	if zq&8 == 0 {
		ae = U
		goto l
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = wJ
	HS = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = HW
	HX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = HX
	nG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if nG == base.I32_wrap_i64(wJ) {
		ae = U
		goto l
	}
	bc = U
	bV = nG
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if bW&8 != 0 {
		ae = bc
		goto l
	}
	zr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bV) < uint32(zr) {
		ae = bc
		goto l
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(zs) <= uint32(bV) {
		ae = bc
		goto l
	}
	nH = bW & 7
	zt = *(*int32)(unsafe.Add(a, uint32(c)+68))
	nI = 2
	nJ = zt + bV<<(uint(nI)%32)
	gn = *(*int32)(unsafe.Add(a, uint32(nJ)))
	zu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	zw = *(*int32)(unsafe.Add(a, uint32(zu+zv<<(uint(nI)%32))))
	if uint32(gn^zw) <= 3 {
		goto fe
	}
	if nH == 0 {
		bY = bc
		goto al
	}
	bX = bc
am:
	if bW&1 != 0 {
		goto ff
	}
	nL = gn
fg:
	if nL&1 == 0 {
		bY = bX
		goto al
	}
	zD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = zD + 1
	bY = bX
al:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bV + 1
	nM = 16
	k = c + nM
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if bZ&nM == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if w == aG {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if bZ&7 == 0 {
		goto fh
	}
	nO = bZ & 1
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(k)+42)))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bZ&2 == 0 {
		goto fi
	}
	n0 = bZ & 8
	gy = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if nO != 0 {
		goto fj
	}
	if n0 != 0 {
		goto fk
	}
	gK = w
	gL = bd + w<<2
	da = gy
	db = b0
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 3 < uint32(ob) {
		goto c
	}
	if ob&1 != 0 {
		goto fm
	}
	if uint32(gK) < uint32(c3) {
		gM = da
		gN = db
		goto be
	}
	od = da + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = od
	gM = od
	gN = db
be:
	gO = gK + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = gO
	if gO != aG {
		gK = gO
		gL = gL + 4
		da = gM
		db = gN
		goto fl
	}
c:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+52))
	zH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if oe != zH {
		bc = bY
		bV = oe
		goto fd
	}
	ae = bY
	goto l
eo:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	zc = *(*int32)(unsafe.Add(a, uint32(gg)+76))
	if uint32(ge) < uint32(zc) {
		goto fn
	}
M:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
en:
	y8 = *(*int32)(unsafe.Add(a, uint32(c)))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)+16))
	zb = *(*int32)(unsafe.Add(a, uint32(za+32)))
	nF = zb + 40
	goto bd
fo:
	nF = zp + c2*36
	goto bd
bf:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	m.StepsLeft = b - 1
	Fn10874(m, gh, nw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	zd = *(*int32)(unsafe.Add(a, uint32(gg)+80))
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(zd+ge*20)+18)))
	if ze&4 == 0 {
		goto fq
	}
	gi = gg
fr:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zh = *(*int32)(unsafe.Add(a, uint32(gi)+100))
	if uint32(zh) <= uint32(nx) {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(zi)))
	zj = *(*int32)(unsafe.Add(a, uint32(gi)+104))
	gk = *(*int32)(unsafe.Add(a, uint32(zj+nx*20)+12))
	if gk == 0 {
		c2 = gj
		goto bg
	}
	zk = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if uint32(zk) <= uint32(gj) {
		goto M
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	zl = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	gl = zl + gj*20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if uint32(ny) < uint32(gm) {
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	nz = ny - gm
	if base.B2i32(c1 != -1)&base.B2i32(uint32(nz) < uint32(c1)) != 0 {
		goto bf
	}
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+18)))
	if zm&4 != 0 {
		goto fs
	}
	nA = gk - 1
	if c1 == -1 {
		goto ft
	}
	nB = c1
fu:
	if uint32(nB) <= uint32(nA) {
		goto M
	}
	nC = 2
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+96))
	if nD != 0 {
		goto fv
	}
	nE = 4
fw:
	zn = *(*int32)(unsafe.Add(a, uint32(nA<<(uint(nC)%32)+nE)))
	c2 = zn & 268435455
bg:
	zo = *(*int32)(unsafe.Add(a, uint32(bb)+84))
	if uint32(zo) <= uint32(c2) {
		goto M
	}
	zp = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	goto fo
fq:
	gh = ge - 1
	nw = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	if uint32(nw) <= uint32(gh) {
		goto fp
	}
	zf = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	zg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zf+gh<<2)))))
	gi = zg
	goto fr
fs:
	c2 = gk
	goto bg
ft:
	nB = nz
	goto fu
fv:
	nE = nD + gm<<(uint(nC)%32)
	goto fw
fe:
	if nH == 0 {
		goto fx
	}
	if gn&1 != 0 {
		goto fy
	}
	if bW&1 != 0 {
		goto fz
	}
	zz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bW&2 != 0 {
		goto fA
	}
	nK = -1
fB:
	bX = nK
	goto am
fx:
	bY = -1
	goto al
fy:
	zx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bX = zx
	goto am
fz:
	zy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+58)))
	bX = zy
	goto am
fA:
	nK = zz
	goto fB
ff:
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+58)))
	zB = zA + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+58)) = uint16(zB)
	zC = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = zC
	goto fg
fh:
	nN = w
	gp = bd + w<<2
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 3 < uint32(zE) {
		goto c
	}
	gq = nN + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = gq
	if gq != aG {
		nN = gq
		gp = gp + 4
		goto fC
	}
	goto c
fi:
	if nO != 0 {
		goto fD
	}
	nW = w
	gv = bd + w<<2
	gw = b0
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 3 < uint32(nX) {
		goto c
	}
	if nX&1 != 0 {
		goto fF
	}
	nZ = gw
fG:
	gx = nW + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = gx
	if gx != aG {
		nW = gx
		gv = gv + 4
		gw = nZ
		goto fE
	}
	goto c
fD:
	gr = w
	c4 = bd + w<<2
	gs = b0
	gt = nP
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 3 < uint32(nQ) {
		goto c
	}
	if uint32(gr) < uint32(c3) {
		goto fI
	}
	nS = gt
	nT = nQ
fJ:
	if nT&1 != 0 {
		goto fK
	}
	nV = gs
fL:
	gu = gr + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = gu
	if gu != aG {
		gr = gu
		c4 = c4 + 4
		gs = nV
		gt = nS
		goto fH
	}
	goto c
fI:
	nR = gt + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(nR)
	zF = *(*int32)(unsafe.Add(a, uint32(c4)))
	nS = nR
	nT = zF
	goto fJ
fK:
	nU = gs + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = nU
	nV = nU
	goto fL
fF:
	nY = gw + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = nY
	nZ = nY
	goto fG
fj:
	gz = w
	c5 = bd + w<<2
	c6 = gy
	c7 = b0
	gA = nP
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 3 < uint32(n1) {
		goto c
	}
	n2 = base.B2i32(uint32(c3) <= uint32(gz))
	if n2 == 0 {
		goto fN
	}
	n4 = gA
	gB = n1
fO:
	if gB&1 != 0 {
		goto fP
	}
	n6 = 0
	if base.B2i32(n2 == n6)&(base.B2i32(n0 == n6)|base.B2i32(uint32(gB) < 4)) != 0 {
		gC = c6
		gD = c7
		goto bh
	}
	n7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = n7
	gC = n7
	gD = c7
bh:
	gE = gz + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = gE
	if gE != aG {
		gz = gE
		c5 = c5 + 4
		c6 = gC
		c7 = gD
		gA = n4
		goto fM
	}
	goto c
fN:
	n3 = gA + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(n3)
	zG = *(*int32)(unsafe.Add(a, uint32(c5)))
	n4 = n3
	gB = zG
	goto fO
fP:
	n5 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = n5
	gC = c6
	gD = n5
	goto bh
fk:
	gF = w
	gG = bd + w<<2
	c8 = gy
	c9 = b0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 3 < uint32(n8) {
		goto c
	}
	if n8&1 != 0 {
		goto fR
	}
	if uint32(gF) < uint32(c3) {
		gH = c8
		gI = c9
		goto bi
	}
	oa = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = oa
	gH = oa
	gI = c9
bi:
	gJ = gF + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = gJ
	if gJ != aG {
		gF = gJ
		gG = gG + 4
		c8 = gH
		c9 = gI
		goto fQ
	}
	goto c
fR:
	n9 = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = n9
	gH = c8
	gI = n9
	goto bi
fm:
	oc = db + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = oc
	gM = da
	gN = oc
	goto be
e9:
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if zK&8 != 0 {
		goto fS
	}
	wK = 256
fT:
	av = wK
	goto t
fS:
	wK = 768
	goto fT
fa:
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if zO&32 != 0 {
		goto fU
	}
	wL = 1024
fV:
	av = wL
	goto t
fU:
	wL = 1536
	goto fV
fb:
	wM = 1792
	goto fc
eC:
	zR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dd = zR
	goto ak
eD:
	zS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	zT = zS + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(zT)
	goto eE
eF:
	zV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = zV + 1
	dd = be
	goto ak
eG:
	oj = x
	gQ = bf + x<<2
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zX = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 3 < uint32(zX) {
		goto b
	}
	gR = oj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gR
	if gR != aI {
		oj = gR
		gQ = gQ + 4
		goto fW
	}
	goto b
eH:
	if ok != 0 {
		goto fX
	}
	os = x
	gW = bf + x<<2
	gX = b2
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 3 < uint32(ot) {
		goto b
	}
	if ot&1 != 0 {
		goto fZ
	}
	ov = gX
f0:
	gY = os + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gY
	if gY != aI {
		os = gY
		gW = gW + 4
		gX = ov
		goto fY
	}
	goto b
fX:
	gS = x
	df = bf + x<<2
	gT = b2
	gU = ol
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = *(*int32)(unsafe.Add(a, uint32(df)))
	if 3 < uint32(om) {
		goto b
	}
	if uint32(gS) < uint32(de) {
		goto f2
	}
	oo = gU
	op = om
f3:
	if op&1 != 0 {
		goto f4
	}
	or = gT
f5:
	gV = gS + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gV
	if gV != aI {
		gS = gV
		df = df + 4
		gT = or
		gU = oo
		goto f1
	}
	goto b
f2:
	on = gU + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(on)
	zY = *(*int32)(unsafe.Add(a, uint32(df)))
	oo = on
	op = zY
	goto f3
f4:
	oq = gT + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oq
	or = oq
	goto f5
fZ:
	ou = gX + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ou
	ov = ou
	goto f0
eI:
	g0 = x
	dg = bf + x<<2
	dh = gZ
	di = b2
	g1 = ol
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 3 < uint32(ox) {
		goto b
	}
	oy = base.B2i32(uint32(de) <= uint32(g0))
	if oy == 0 {
		goto f7
	}
	oA = g1
	g2 = ox
f8:
	if g2&1 != 0 {
		goto f9
	}
	oC = 0
	if base.B2i32(oy == oC)&(base.B2i32(ow == oC)|base.B2i32(uint32(g2) < 4)) != 0 {
		g3 = dh
		g4 = di
		goto bj
	}
	oD = dh + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = oD
	g3 = oD
	g4 = di
bj:
	g5 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g5
	if g5 != aI {
		g0 = g5
		dg = dg + 4
		dh = g3
		di = g4
		g1 = oA
		goto f6
	}
	goto b
f7:
	oz = g1 + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(oz)
	zZ = *(*int32)(unsafe.Add(a, uint32(dg)))
	oA = oz
	g2 = zZ
	goto f8
f9:
	oB = di + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oB
	g3 = dh
	g4 = oB
	goto bj
eJ:
	g6 = x
	g7 = bf + x<<2
	dj = gZ
	dk = b2
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 3 < uint32(oE) {
		goto b
	}
	if oE&1 != 0 {
		goto gb
	}
	if uint32(g6) < uint32(de) {
		g8 = dj
		g9 = dk
		goto bk
	}
	oG = dj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = oG
	g8 = oG
	g9 = dk
bk:
	ha = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ha
	if ha != aI {
		g6 = ha
		g7 = g7 + 4
		dj = g8
		dk = g9
		goto ga
	}
	goto b
gb:
	oF = dk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oF
	g8 = dj
	g9 = oF
	goto bk
eL:
	oI = dm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oI
	hd = dl
	he = oI
	goto ba
dM:
	oP = hi
	goto dN
dO:
	oR = -1
	if oQ == 0 {
		V = oR
		goto N
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(hk) < uint32(Aa) {
		V = oR
		goto N
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(Ab+hk<<2)+3)))
	if Ac&64 != 0 {
		goto gc
	}
	if aJ&1 == 0 {
		goto bl
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(Ae) <= uint32(hk) {
		goto bl
	}
	Af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	V = Af
N:
	if aJ&8 != 0 {
		af = V
		goto m
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(oT) < uint32(Ah) {
		af = V
		goto m
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(Ai) <= uint32(oT) {
		af = V
		goto m
	}
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch Aj {
	case 0:
		goto gd
	case 1:
		goto ge
	default:
		goto f
	}
gc:
	Ad = *(*int32)(unsafe.Add(a, uint32(c)+120))
	V = Ad
	goto N
bl:
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aJ&2 != 0 {
		goto gf
	}
	oS = -1
gg:
	V = oS
	goto N
gf:
	oS = Ag
	goto gg
m:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	AT = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aK) < uint32(AT) {
		aw = 0
		goto u
	}
	AU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(aK) < uint32(AU) {
		goto gh
	}
	AW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(aK) < uint32(AW) {
		aw = 512
		goto u
	}
	AX = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(aK) < uint32(AX) {
		aw = 768
		goto u
	}
	AY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(aK) < uint32(AY) {
		goto gi
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(aK) < uint32(A0) {
		aw = 1280
		goto u
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(aK) < uint32(A1) {
		goto gj
	}
	wQ = 2048
gk:
	aw = wQ
u:
	aR = l
	a1 = aw
	a2 = aw | (base.I64_extend_i32_u(af&16777215)<<32 | base.I64_extend_i32_u(S)&65535<<16) | 6
	goto o
bm:
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(o3)+3)))
	if AC&8 == 0 {
		af = V
		goto m
	}
	wN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = wN
	HY = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = HZ
	H0 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H3
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if o4 == base.I32_wrap_i64(wN) {
		af = V
		goto m
	}
	bh = V
	b3 = o4
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if b4&8 != 0 {
		af = bh
		goto m
	}
	AD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b3) < uint32(AD) {
		af = bh
		goto m
	}
	AE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(AE) <= uint32(b3) {
		af = bh
		goto m
	}
	o5 = b4 & 7
	AF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o6 = 2
	o7 = AF + b3<<(uint(o6)%32)
	hu = *(*int32)(unsafe.Add(a, uint32(o7)))
	AG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	AH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	AI = *(*int32)(unsafe.Add(a, uint32(AG+AH<<(uint(o6)%32))))
	if (hu^AI)&1073741823 == 0 {
		goto gm
	}
	if o5 == 0 {
		b6 = bh
		goto an
	}
	b5 = bh
ao:
	if b4&1 != 0 {
		goto gn
	}
	o9 = hu
gp:
	if o9&1073741824 == 0 {
		b6 = b5
		goto an
	}
	AP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = AP + 1
	b6 = b5
an:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b3 + 1
	pa = 16
	p = c + pa
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if b7&pa == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if N == bi {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if b7&7 == 0 {
		goto gq
	}
	pc = b7 & 1
	dp = *(*int32)(unsafe.Add(a, uint32(p)+48))
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(p)+42)))
	hx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b7&2 == 0 {
		goto gr
	}
	po = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if pc != 0 {
		goto gs
	}
	hK = N
	hL = b8 + N<<2
	dw = dp
	dx = po
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pw = *(*int32)(unsafe.Add(a, uint32(hL)))
	if pw&1073741823 != 0 {
		goto h
	}
	if pw&1073741824 != 0 {
		goto gu
	}
	if uint32(hK) < uint32(hx) {
		hM = dw
		hN = dx
		goto bn
	}
	py = dx + 1
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = py
	hM = dw
	hN = py
bn:
	hO = hK + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = hO
	if hO != bi {
		hK = hO
		hL = hL + 4
		dw = hM
		dx = hN
		goto gt
	}
h:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	AS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if pz != AS {
		bh = b6
		b3 = pz
		goto gl
	}
	af = b6
	goto m
ge:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	Ao = *(*int32)(unsafe.Add(a, uint32(hn)+76))
	if uint32(hl) < uint32(Ao) {
		goto gv
	}
O:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Ak = *(*int32)(unsafe.Add(a, uint32(c)))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+16))
	An = *(*int32)(unsafe.Add(a, uint32(Am+32)))
	o3 = An + 40
	goto bm
gw:
	o3 = AB + do*36
	goto bm
bo:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	m.StepsLeft = b - 1
	Fn10874(m, ho, oU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	Ap = *(*int32)(unsafe.Add(a, uint32(hn)+80))
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(Ap+hl*20)+18)))
	if Aq&4 == 0 {
		goto gy
	}
	hp = hn
gz:
	oV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	At = *(*int32)(unsafe.Add(a, uint32(hp)+100))
	if uint32(At) <= uint32(oV) {
		goto O
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Au = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(Au)))
	Av = *(*int32)(unsafe.Add(a, uint32(hp)+104))
	hr = *(*int32)(unsafe.Add(a, uint32(Av+oV*20)+12))
	if hr == 0 {
		do = hq
		goto bp
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if uint32(Aw) <= uint32(hq) {
		goto O
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	Ax = *(*int32)(unsafe.Add(a, uint32(bg)+80))
	hs = Ax + hq*20
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if uint32(oW) < uint32(ht) {
		goto bo
	}
	dn = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	oX = oW - ht
	if base.B2i32(dn != -1)&base.B2i32(uint32(oX) < uint32(dn)) != 0 {
		goto bo
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+18)))
	if Ay&4 != 0 {
		goto gA
	}
	oY = hr - 1
	if dn == -1 {
		goto gB
	}
	oZ = dn
gC:
	if uint32(oZ) <= uint32(oY) {
		goto O
	}
	o0 = 2
	o1 = *(*int32)(unsafe.Add(a, uint32(bg)+96))
	if o1 != 0 {
		goto gD
	}
	o2 = 4
gE:
	Az = *(*int32)(unsafe.Add(a, uint32(oY<<(uint(o0)%32)+o2)))
	do = Az & 268435455
bp:
	AA = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if uint32(AA) <= uint32(do) {
		goto O
	}
	AB = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	goto gw
gy:
	ho = hl - 1
	oU = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if uint32(oU) <= uint32(ho) {
		goto gx
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	As = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ar+ho<<2)))))
	hp = As
	goto gz
gA:
	do = hr
	goto bp
gB:
	oZ = oX
	goto gC
gD:
	o2 = o1 + ht<<(uint(o0)%32)
	goto gE
gm:
	if o5 == 0 {
		goto gF
	}
	if hu&1073741824 != 0 {
		goto gG
	}
	if b4&1 != 0 {
		goto gH
	}
	AL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b4&2 != 0 {
		goto gI
	}
	o8 = -1
gJ:
	b5 = o8
	goto ao
gF:
	b6 = -1
	goto an
gG:
	AJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b5 = AJ
	goto ao
gH:
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+58)))
	b5 = AK
	goto ao
gI:
	o8 = AL
	goto gJ
gn:
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+58)))
	AN = AM + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+58)) = uint16(AN)
	AO = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = AO
	goto gp
gq:
	pb = N
	hv = b8 + N<<2
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(hv)))
	if AQ&1073741823 != 0 {
		goto h
	}
	hw = pb + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = hw
	if hw != bi {
		pb = hw
		hv = hv + 4
		goto gK
	}
	goto h
gr:
	if pc != 0 {
		goto gL
	}
	pk = N
	hC = b8 + N<<2
	hD = dp
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(hC)))
	if pl&1073741823 != 0 {
		goto h
	}
	if pl&1073741824 != 0 {
		goto gN
	}
	pn = hD
gO:
	hE = pk + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = hE
	if hE != bi {
		pk = hE
		hC = hC + 4
		hD = pn
		goto gM
	}
	goto h
gL:
	hy = N
	dq = b8 + N<<2
	hz = dp
	hA = pd
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dq)))
	if pe&1073741823 != 0 {
		goto h
	}
	if uint32(hy) < uint32(hx) {
		goto gQ
	}
	pg = hA
	ph = pe
gR:
	if ph&1073741824 != 0 {
		goto gS
	}
	pj = hz
gT:
	hB = hy + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = hB
	if hB != bi {
		hy = hB
		dq = dq + 4
		hz = pj
		hA = pg
		goto gP
	}
	goto h
gQ:
	pf = hA + 1
	*(*uint16)(unsafe.Add(a, uint32(p)+42)) = uint16(pf)
	AR = *(*int32)(unsafe.Add(a, uint32(dq)))
	pg = pf
	ph = AR
	goto gR
gS:
	pi = hz + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = pi
	pj = pi
	goto gT
gN:
	pm = hD + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = pm
	pn = pm
	goto gO
gs:
	hF = N
	dr = b8 + N<<2
	ds = dp
	dt = pd
	du = po
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if pp&1073741823 != 0 {
		goto h
	}
	if uint32(hF) < uint32(hx) {
		goto gV
	}
	if pp&1073741824 == 0 {
		pu = dt
		goto bq
	}
	ps = dt
gW:
	pt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = pt
	hG = pt
	hH = ps
	hI = du
br:
	hJ = hF + 1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = hJ
	if hJ != bi {
		hF = hJ
		dr = dr + 4
		ds = hG
		dt = hH
		du = hI
		goto gU
	}
	goto h
bq:
	pv = du + 1
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = pv
	hG = ds
	hH = pu
	hI = pv
	goto br
gV:
	dv = dt + 1
	*(*uint16)(unsafe.Add(a, uint32(p)+42)) = uint16(dv)
	pq = *(*int32)(unsafe.Add(a, uint32(dr)))
	if pq&1073741824 != 0 {
		ps = dv
		goto gW
	}
	pr = 0
	if base.B2i32(b7&8 == pr)|base.B2i32(pq&1073741823 == pr) != 0 {
		hG = ds
		hH = dv
		hI = du
		goto br
	}
	pu = dv
	goto bq
gu:
	px = dw + 1
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = px
	hM = px
	hN = dx
	goto bn
gh:
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if AV&8 != 0 {
		goto gX
	}
	wO = 256
gY:
	aw = wO
	goto u
gX:
	wO = 768
	goto gY
gi:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if AZ&32 != 0 {
		goto gZ
	}
	wP = 1024
g0:
	aw = wP
	goto u
gZ:
	wP = 1536
	goto g0
gj:
	wQ = 1792
	goto gk
dP:
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dy = A2
	goto af
dQ:
	A3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	A4 = A3 + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(A4)
	goto dR
dS:
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = A6 + 1
	dy = bj
	goto af
dT:
	pD = O
	hQ = ca + O<<2
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if A8&1073741823 != 0 {
		goto g
	}
	hR = pD + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hR
	if hR != bk {
		pD = hR
		hQ = hQ + 4
		goto g1
	}
	goto g
dU:
	if pE != 0 {
		goto g2
	}
	pM = O
	hX = ca + O<<2
	hY = dz
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = *(*int32)(unsafe.Add(a, uint32(hX)))
	if pN&1073741823 != 0 {
		goto g
	}
	if pN&1073741824 != 0 {
		goto g4
	}
	pP = hY
g5:
	hZ = pM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hZ
	if hZ != bk {
		pM = hZ
		hX = hX + 4
		hY = pP
		goto g3
	}
	goto g
g2:
	hT = O
	dA = ca + O<<2
	hU = dz
	hV = pF
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if pG&1073741823 != 0 {
		goto g
	}
	if uint32(hT) < uint32(hS) {
		goto g7
	}
	pI = hV
	pJ = pG
g8:
	if pJ&1073741824 != 0 {
		goto g9
	}
	pL = hU
ha:
	hW = hT + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hW
	if hW != bk {
		hT = hW
		dA = dA + 4
		hU = pL
		hV = pI
		goto g6
	}
	goto g
g7:
	pH = hV + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(pH)
	A9 = *(*int32)(unsafe.Add(a, uint32(dA)))
	pI = pH
	pJ = A9
	goto g8
g9:
	pK = hU + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pK
	pL = pK
	goto ha
g4:
	pO = hY + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pO
	pP = pO
	goto g5
dV:
	h0 = O
	dB = ca + O<<2
	dC = dz
	dD = pF
	dE = pQ
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if pR&1073741823 != 0 {
		goto g
	}
	if uint32(h0) < uint32(hS) {
		goto hc
	}
	if pR&1073741824 == 0 {
		pW = dD
		goto bs
	}
	pU = dD
hd:
	pV = dC + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pV
	h1 = pV
	h2 = pU
	h3 = dE
bt:
	h4 = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h4
	if h4 != bk {
		h0 = h4
		dB = dB + 4
		dC = h1
		dD = h2
		dE = h3
		goto hb
	}
	goto g
bs:
	pX = dE + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = pX
	h1 = dC
	h2 = pW
	h3 = pX
	goto bt
hc:
	dF = dD + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(dF)
	pS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if pS&1073741824 != 0 {
		pU = dF
		goto hd
	}
	pT = 0
	if base.B2i32(b9&8 == pT)|base.B2i32(pS&1073741823 == pT) != 0 {
		h1 = dC
		h2 = dF
		h3 = dE
		goto bt
	}
	pW = dF
	goto bs
dX:
	pZ = dG + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pZ
	h7 = pZ
	h8 = dH
	goto a5
db:
	m.StepsLeft = b - 1
	n = Fn5668(m, c+72, c)
	a = m.M
	b = m.StepsLeft
	rl = 0
	rm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	B8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if rm == B8 {
		A = l
		B = rl
		F = q
		v = s
		goto a
	}
	rn = rm
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	B9 = *(*int32)(unsafe.Add(a, uint32(iT)+76))
	if uint32(B9) <= uint32(iR) {
		goto k
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca+rn<<2)))
	Cc = *(*int32)(unsafe.Add(a, uint32(iT)+80))
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(Cc+iR*20)+18)))
	if Cd&4 != 0 {
		goto hf
	}
	iU = iR - 1
	ro = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	if uint32(ro) <= uint32(iU) {
		at = iU
		au = ro
		goto n
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	Cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ce+iU<<2)))))
	rp = Cf
hg:
	m.StepsLeft = b - 1
	Cg = Fn3176(m, r, l3, rp, Cb&1073741823)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	rq = al & 7
	if Cg != 0 {
		goto hh
	}
	if rq == 0 {
		goto hi
	}
	rt = 0
	bo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ru = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(al&1 == rt)|base.B2i32(uint32(ru) <= uint32(bo)) == rt {
		goto hj
	}
hk:
	Cw = *(*int32)(unsafe.Add(a, uint32(c)+124))
	rv = *(*int32)(unsafe.Add(a, uint32(Cw+bo<<2)))
	if rv&1073741824 != 0 {
		goto hl
	}
	iV = 0
	if base.B2i32(al&2 == iV)|(base.B2i32(al&8 == iV)|base.B2i32(rv&1073741823 == iV))&base.B2i32(uint32(bo) < uint32(ru)) != 0 {
		d6 = bo
		goto ap
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Cy + 1
	d6 = bo
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d6 + 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if ci&16 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if P == bp {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if ci&7 == 0 {
		goto hm
	}
	rx = ci & 1
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(n)+42)))
	iY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ci&2 == 0 {
		goto hn
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if rx != 0 {
		goto ho
	}
	jb = P
	jc = cj + P<<2
	ee = d7
	ef = rJ
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = *(*int32)(unsafe.Add(a, uint32(jc)))
	if rR&1073741823 != 0 {
		goto i
	}
	if rR&1073741824 != 0 {
		goto hq
	}
	if uint32(jb) < uint32(iY) {
		jd = ee
		je = ef
		goto bu
	}
	rT = ef + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = rT
	jd = ee
	je = rT
bu:
	jf = jb + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = jf
	if jf != bp {
		jb = jf
		jc = jc + 4
		ee = jd
		ef = je
		goto hp
	}
i:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	CB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if rU != CB {
		rn = rU
		goto he
	}
	A = l
	B = rl
	F = q
	v = s
	goto a
da:
	p2 = c + 72
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	p3 = *(*int32)(unsafe.Add(a, uint32(cb)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	switch ia - 1 {
	case 0:
		goto hr
	case 1, 2, 3, 6:
		goto hs
	case 4, 5:
		qd = 16777216
		goto ht
	case 7:
		goto hu
	default:
	}
aq:
	qd = 0
ht:
	m.StepsLeft = b - 1
	Bd = Fn5666(m, p2, ia, p3, qd)
	a = m.M
	b = m.StepsLeft
	h = Bd
hv:
	qe = 0
	qf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Bh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if qf == Bh {
		A = l
		B = qe
		F = q
		v = s
		goto a
	}
	qg = qf
	dK = l
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi+qg<<2)))
	ic = Bj & -4
	Bk = *(*int32)(unsafe.Add(a, uint32(ic)))
	qh = 192
	if Bk&qh == qh {
		goto hx
	}
	qi = 20
hy:
	Bl = *(*int32)(unsafe.Add(a, uint32(ic+qi)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	if fs == 0 {
		goto hz
	}
	bl = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	id = aL & -268238848
	if id != 537001984 {
		goto hA
	}
	cc = int32(uint32(aL) >> 6)
	qk = cc & 255
	if uint32(qk) <= 9 {
		goto hB
	}
	if uint32(qk) <= 35 {
		dL = cc + 87
		goto ar
	}
	ql = cc & 255
	if uint32(ql) <= 61 {
		dL = cc + 29
		goto ar
	}
	if ql == 62 {
		goto hC
	}
	qm = 95
hD:
	dL = qm
ar:
	aM = aL & 63
	if uint32(aM) <= 9 {
		goto hE
	}
	if uint32(aM) <= 35 {
		goto hF
	}
	if uint32(aM) <= 61 {
		goto hG
	}
	if aM == 62 {
		goto hH
	}
	qn = 95
hI:
	dM = qn
as:
	cd = dL
	ih = dM
	ii = bl
	ij = bl
	ik = 1
	il = 0
bv:
	qr = 0
	if il == qr {
		goto hJ
	}
	qu = cd
	im = qr
hK:
	if ii == 0 {
		qx = im
		goto bw
	}
	qv = 5
	qw = -1640531527
	qy = base.I32_rotl((qu&255^base.I32_rotl(im, qv))*qw, qv) * qw
hL:
	qz = qy
hM:
	if qz != Bl {
		iq = dK
		goto bx
	}
	if dK == 0 {
		goto hN
	}
	dS = dK
hO:
	if ic != dS {
		iq = dS
		goto bx
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	qN = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if base.B2i32(cf&7 == 0)|base.B2i32(uint32(X) < uint32(qN)) != 0 {
		dT = -1
		goto at
	}
	BM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(BM+X<<2))))
	if BN&1 != 0 {
		goto hP
	}
	if cf&1 == 0 {
		goto by
	}
	BP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(BP) <= uint32(X) {
		goto by
	}
	BQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	dT = BQ
at:
	if uint32(X) < uint32(qN) {
		ax = 0
		goto v
	}
	if cf&8 != 0 {
		goto hQ
	}
	wR = 256
hR:
	BS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(X) < uint32(BS) {
		ax = wR
		goto v
	}
	BT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(X) < uint32(BT) {
		ax = 512
		goto v
	}
	BU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(X) < uint32(BU) {
		ax = 768
		goto v
	}
	if cf&32 != 0 {
		goto hS
	}
	wS = 1024
hT:
	BV = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(X) < uint32(BV) {
		ax = wS
		goto v
	}
	BW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(X) < uint32(BW) {
		ax = 1280
		goto v
	}
	BX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(X) < uint32(BX) {
		goto hU
	}
	wT = 2048
hV:
	ax = wT
v:
	aR = dS
	a1 = ax
	a2 = base.I64_extend_i32_u(dT&16777215)<<32 | base.I64_extend_i32_u(S)&65535<<16 | ax | 6
	goto o
au:
	Be = *(*int32)(unsafe.Add(a, uint32(ib)))
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+4))
	m.StepsLeft = b - 1
	Bg = Fn5666(m, p2, ia, p3, Bf)
	a = m.M
	b = m.StepsLeft
	h = Bg
	goto hv
hr:
	qc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(qc)+4)))
	if Bc != 0 {
		goto aq
	}
	ib = qc
	goto au
hu:
	p8 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if p8 != 0 {
		goto hW
	}
hX:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	p4 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if p4 != 0 {
		goto hY
	}
hZ:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
h0:
	ib = dI
	goto au
hY:
	dI = p4
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+4)))
	if uint32(p5) <= 14 {
		goto h2
	}
h3:
	p7 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	if p7 != 0 {
		dI = p7
		goto h1
	}
	goto hZ
h2:
	p6 = int32(1) << (uint(p5) % 32)
	if p6&19871 != 0 {
		goto h0
	}
	if p6&12384 != 0 {
		goto aq
	}
	goto h3
h4:
	ib = dJ
	goto au
hW:
	dJ = p8
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+4)))
	if uint32(p9) <= 14 {
		goto h6
	}
h7:
	qb = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	if qb != 0 {
		dJ = qb
		goto h5
	}
	goto hX
h6:
	qa = int32(1) << (uint(p9) % 32)
	if qa&19871 != 0 {
		goto h4
	}
	if qa&12384 != 0 {
		goto aq
	}
	goto h7
h8:
	A = iq
	B = qe
	F = q
	v = s
	goto a
hx:
	qi = 28
	goto hy
bx:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if dU&7 == 0 {
		goto h9
	}
	qP = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(dU&1 == qP)|base.B2i32(uint32(qQ) <= uint32(bm)) == qP {
		goto ia
	}
ib:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	qR = *(*int32)(unsafe.Add(a, uint32(B1+bm<<2)))
	if qR&1 != 0 {
		goto ic
	}
	qS = 0
	if base.B2i32(dU&2 == qS)|(base.B2i32(dU&8 == qS)|base.B2i32(uint32(qR) < 4))&base.B2i32(uint32(bm) < uint32(qQ)) != 0 {
		dV = bm
		goto av
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = B3 + 1
	dV = bm
av:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dV + 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if cg&16 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if y == aN {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if cg&7 == 0 {
		goto id
	}
	qU = cg & 1
	ch = *(*int32)(unsafe.Add(a, uint32(h)+48))
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+42)))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cg&2 == 0 {
		goto ie
	}
	q6 = cg & 8
	iA = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if qU != 0 {
		goto ig
	}
	if q6 != 0 {
		goto ih
	}
	iM = y
	iN = bn + y<<2
	d3 = iA
	d4 = ch
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rh = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 3 < uint32(rh) {
		goto d
	}
	if rh&1 != 0 {
		goto ij
	}
	if uint32(iM) < uint32(dW) {
		iO = d3
		iP = d4
		goto bz
	}
	rj = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = rj
	iO = rj
	iP = d4
bz:
	iQ = iM + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = iQ
	if iQ != aN {
		iM = iQ
		iN = iN + 4
		d3 = iO
		d4 = iP
		goto ii
	}
d:
	rk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	B7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if rk != B7 {
		qg = rk
		dK = iq
		goto hw
	}
	goto h8
hz:
	qj = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(qj) <= uint32(aD) {
		kv = qj
		goto aa
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(r)+32))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm+aD<<2)))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	qz = Bo
	goto hM
bw:
	qy = qx
	goto hL
ik:
	qq = 1
	cd = aL
	ih = bl
	ii = qq
	ij = bl
	ik = bl
	il = qq
	goto bv
il:
	qo = aL & 255
	ie = 10
	qp = base.I32_div_u_s(qo, ie)
	Bq = base.I32_rem_u_s(qp, ie)
	ig = 48
	Br = base.I32_div_u_s(qo, int32(100))
	cd = Br | ig
	ih = Bq | ig
	ii = 1
	ij = aL - qp*ie | ig
	ik = bl
	il = 0
	goto bv
hA:
	if id == 536936448 {
		goto ik
	}
	if id != 536870912 {
		goto il
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(aL&65535*12)+uint32(_consts[6])))
	qx = Bp
	goto bw
hB:
	dL = cc | 48
	goto ar
hC:
	qm = 36
	goto hD
hE:
	dM = aM | 48
	goto as
hF:
	dM = aM + 87
	goto as
hG:
	dM = aM + 29
	goto as
hH:
	qn = 36
	goto hI
hJ:
	qs = 255
	if ik != 0 {
		goto im
	}
	qt = ij
in:
	qu = qt
	im = (cd&qs | ih&qs<<16) * -1640531527
	goto hK
im:
	qt = cd
	goto in
hN:
	in = *(*int32)(unsafe.Add(a, uint32(ai)+100))
	if l3&-268435456 == 268435456 {
		goto io
	}
	dR = *(*int32)(unsafe.Add(a, uint32(in)+112))
	ip = l3 & -268238848
	if ip != 537001984 {
		goto ip
	}
	BH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	BI = *(*int32)(unsafe.Add(a, uint32(BH+l3&65535<<2)))
	ak = BI
w:
	if ak == 0 {
		goto cZ
	}
	dS = ak
	goto hO
bA:
	BL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(BL+W<<2))) = dN
	ak = dN
	goto w
iq:
	m.StepsLeft = b - 1
	Fn10874(m, W, io)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	m.StepsLeft = b - 1
	Fn10874(m, W, qB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	ak = qM
	goto w
io:
	W = l3 & 268435455
	Bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(W) < uint32(Bs) {
		goto is
	}
it:
	qB = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(qB) <= uint32(W) {
		goto ir
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(Bu+W<<2)))
	qC = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = qC | 4
	qD = ce + 12
	qE = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(ce)))
	if qC&1 == 0 {
		goto iu
	}
	m.StepsLeft = b - 1
	Bw = Fn6723(m, in, qF, qD, qE)
	a = m.M
	b = m.StepsLeft
	dN = Bw
iv:
	if dN == 0 {
		goto iw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(W) < uint32(dO) {
		goto bA
	}
	dP = W - dO + 1
	Bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(Bx-dO) < uint32(dP) {
		goto ix
	}
	qG = dO
iy:
	BA = *(*int32)(unsafe.Add(a, uint32(g)))
	qH = 2
	dQ = BA + qG<<(uint(qH)%32)
	qI = dQ + dP<<(uint(qH)%32)
	qJ = dQ + 4
	if uint32(qJ) < uint32(qI) {
		goto iz
	}
	qK = qJ
iA:
	qL = (qK+(dQ^-1))&-4 + 4
	if qL != 0 {
		goto iB
	}
iC:
	BB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	io = BB + dP
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = io
	if uint32(io) <= uint32(W) {
		goto iq
	}
	goto bA
is:
	Bt = *(*int32)(unsafe.Add(a, uint32(g)))
	qA = *(*int32)(unsafe.Add(a, uint32(Bt+W<<2)))
	if qA != 0 {
		qM = qA
		goto bB
	}
	goto it
iu:
	m.StepsLeft = b - 1
	Bv = Fn6722(m, in, qF, qD, qE)
	a = m.M
	b = m.StepsLeft
	dN = Bv
	goto iv
iw:
	ak = 0
	goto w
iD:
	BC = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(BC)
	ak = 0
	goto w
ix:
	m.StepsLeft = b - 1
	By = Fn1587(m, g, dP)
	a = m.M
	b = m.StepsLeft
	if By == 0 {
		goto iD
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qG = Bz
	goto iy
iz:
	qK = qI
	goto iA
iB:
	base.MemoryFill(m, dQ, int32(0), qL)
	goto iC
iE:
	BJ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	BK = *(*int32)(unsafe.Add(a, uint32(BJ+l3&255<<2)+uint32(_consts[8])))
	qM = BK
	goto bB
ip:
	if ip == 536936448 {
		BF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
		BG = *(*int32)(unsafe.Add(a, uint32(BF+l3&255<<2)+uint32(_consts[9])))
		ak = BG
		goto w
	}
	if ip != 536870912 {
		goto iE
	}
	BD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[10])))
	BE = *(*int32)(unsafe.Add(a, uint32(BD+l3&65535<<2)))
	ak = BE
	goto w
hP:
	BO = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dT = BO
	goto at
by:
	BR = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cf&2 != 0 {
		goto iF
	}
	qO = -1
iG:
	dT = qO
	goto at
iF:
	qO = BR
	goto iG
hQ:
	wR = 768
	goto hR
hS:
	wS = 1536
	goto hT
hU:
	wT = 1792
	goto hV
h9:
	BY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dV = BY
	goto av
ia:
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	B0 = BZ + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(B0)
	goto ib
ic:
	B2 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = B2 + 1
	dV = bm
	goto av
id:
	qT = y
	ir = bn + y<<2
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 3 < uint32(B4) {
		goto d
	}
	is = qT + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = is
	if is != aN {
		qT = is
		ir = ir + 4
		goto iH
	}
	goto d
ie:
	if qU != 0 {
		goto iI
	}
	q2 = y
	ix = bn + y<<2
	iy = ch
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 3 < uint32(q3) {
		goto d
	}
	if q3&1 != 0 {
		goto iK
	}
	q5 = iy
iL:
	iz = q2 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = iz
	if iz != aN {
		q2 = iz
		ix = ix + 4
		iy = q5
		goto iJ
	}
	goto d
iI:
	it = y
	dX = bn + y<<2
	iu = ch
	iv = qV
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qW = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 3 < uint32(qW) {
		goto d
	}
	if uint32(it) < uint32(dW) {
		goto iN
	}
	qY = iv
	qZ = qW
iO:
	if qZ&1 != 0 {
		goto iP
	}
	q1 = iu
iQ:
	iw = it + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = iw
	if iw != aN {
		it = iw
		dX = dX + 4
		iu = q1
		iv = qY
		goto iM
	}
	goto d
iN:
	qX = iv + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(qX)
	B5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	qY = qX
	qZ = B5
	goto iO
iP:
	q0 = iu + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = q0
	q1 = q0
	goto iQ
iK:
	q4 = iy + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = q4
	q5 = q4
	goto iL
ig:
	iB = y
	dY = bn + y<<2
	dZ = iA
	d0 = ch
	iC = qV
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 3 < uint32(q7) {
		goto d
	}
	q8 = base.B2i32(uint32(dW) <= uint32(iB))
	if q8 == 0 {
		goto iS
	}
	ra = iC
	iD = q7
iT:
	if iD&1 != 0 {
		goto iU
	}
	rc = 0
	if base.B2i32(q8 == rc)&(base.B2i32(q6 == rc)|base.B2i32(uint32(iD) < 4)) != 0 {
		iE = dZ
		iF = d0
		goto bC
	}
	rd = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = rd
	iE = rd
	iF = d0
bC:
	iG = iB + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = iG
	if iG != aN {
		iB = iG
		dY = dY + 4
		dZ = iE
		d0 = iF
		iC = ra
		goto iR
	}
	goto d
iS:
	q9 = iC + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(q9)
	B6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	ra = q9
	iD = B6
	goto iT
iU:
	rb = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = rb
	iE = dZ
	iF = rb
	goto bC
ih:
	iH = y
	iI = bn + y<<2
	d1 = iA
	d2 = ch
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	re = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 3 < uint32(re) {
		goto d
	}
	if re&1 != 0 {
		goto iW
	}
	if uint32(iH) < uint32(dW) {
		iJ = d1
		iK = d2
		goto bD
	}
	rg = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = rg
	iJ = rg
	iK = d2
bD:
	iL = iH + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = iL
	if iL != aN {
		iH = iL
		iI = iI + 4
		d1 = iJ
		d2 = iK
		goto iV
	}
	goto d
iW:
	rf = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = rf
	iJ = d1
	iK = rf
	goto bD
ij:
	ri = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ri
	iO = d3
	iP = ri
	goto bz
hf:
	rp = iT
	goto hg
hh:
	rr = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if base.B2i32(rq == 0)|base.B2i32(uint32(Y) < uint32(rr)) != 0 {
		d5 = -1
		goto aw
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(Ch+Y<<2)+3)))
	if Ci&64 != 0 {
		goto iX
	}
	if al&1 == 0 {
		goto bE
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(Ck) <= uint32(Y) {
		goto bE
	}
	Cl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	d5 = Cl
aw:
	if uint32(Y) < uint32(rr) {
		ay = 0
		goto x
	}
	if al&8 != 0 {
		goto iY
	}
	wU = 256
iZ:
	Cn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(Y) < uint32(Cn) {
		ay = wU
		goto x
	}
	Co = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(Y) < uint32(Co) {
		ay = 512
		goto x
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(Y) < uint32(Cp) {
		ay = 768
		goto x
	}
	if al&32 != 0 {
		goto i0
	}
	wV = 1024
i1:
	Cq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(Y) < uint32(Cq) {
		ay = wV
		goto x
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(Y) < uint32(Cr) {
		ay = 1280
		goto x
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(Y) < uint32(Cs) {
		goto i2
	}
	wW = 2048
i3:
	ay = wW
x:
	aR = l
	a1 = ay
	a2 = base.I64_extend_i32_u(d5&16777215)<<32 | base.I64_extend_i32_u(S)&65535<<16 | ay | 6
	goto o
iX:
	Cj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	d5 = Cj
	goto aw
bE:
	Cm = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if al&2 != 0 {
		goto i4
	}
	rs = -1
i5:
	d5 = rs
	goto aw
i4:
	rs = Cm
	goto i5
iY:
	wU = 768
	goto iZ
i0:
	wV = 1536
	goto i1
i2:
	wW = 1792
	goto i3
hi:
	Ct = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d6 = Ct
	goto ap
hj:
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	Cv = Cu + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(Cv)
	goto hk
hl:
	Cx = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Cx + 1
	d6 = bo
	goto ap
hm:
	rw = P
	iW = cj + P<<2
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(iW)))
	if Cz&1073741823 != 0 {
		goto i
	}
	iX = rw + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = iX
	if iX != bp {
		rw = iX
		iW = iW + 4
		goto i6
	}
	goto i
hn:
	if rx != 0 {
		goto i7
	}
	rF = P
	i3 = cj + P<<2
	i4 = d7
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = *(*int32)(unsafe.Add(a, uint32(i3)))
	if rG&1073741823 != 0 {
		goto i
	}
	if rG&1073741824 != 0 {
		goto i9
	}
	rI = i4
ja:
	i5 = rF + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = i5
	if i5 != bp {
		rF = i5
		i3 = i3 + 4
		i4 = rI
		goto i8
	}
	goto i
i7:
	iZ = P
	d8 = cj + P<<2
	i0 = d7
	i1 = ry
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = *(*int32)(unsafe.Add(a, uint32(d8)))
	if rz&1073741823 != 0 {
		goto i
	}
	if uint32(iZ) < uint32(iY) {
		goto jc
	}
	rB = i1
	rC = rz
jd:
	if rC&1073741824 != 0 {
		goto je
	}
	rE = i0
jf:
	i2 = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = i2
	if i2 != bp {
		iZ = i2
		d8 = d8 + 4
		i0 = rE
		i1 = rB
		goto jb
	}
	goto i
jc:
	rA = i1 + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(rA)
	CA = *(*int32)(unsafe.Add(a, uint32(d8)))
	rB = rA
	rC = CA
	goto jd
je:
	rD = i0 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = rD
	rE = rD
	goto jf
i9:
	rH = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = rH
	rI = rH
	goto ja
ho:
	i6 = P
	d9 = cj + P<<2
	ea = d7
	eb = ry
	ec = rJ
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = *(*int32)(unsafe.Add(a, uint32(d9)))
	if rK&1073741823 != 0 {
		goto i
	}
	if uint32(i6) < uint32(iY) {
		goto jh
	}
	if rK&1073741824 == 0 {
		rP = eb
		goto bF
	}
	rN = eb
ji:
	rO = ea + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = rO
	i7 = rO
	i8 = rN
	i9 = ec
bG:
	ja = i6 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ja
	if ja != bp {
		i6 = ja
		d9 = d9 + 4
		ea = i7
		eb = i8
		ec = i9
		goto jg
	}
	goto i
bF:
	rQ = ec + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = rQ
	i7 = ea
	i8 = rP
	i9 = rQ
	goto bG
jh:
	ed = eb + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(ed)
	rL = *(*int32)(unsafe.Add(a, uint32(d9)))
	if rL&1073741824 != 0 {
		rN = ed
		goto ji
	}
	rM = 0
	if base.B2i32(ci&8 == rM)|base.B2i32(rL&1073741823 == rM) != 0 {
		i7 = ea
		i8 = ed
		i9 = ec
		goto bG
	}
	rP = ed
	goto bF
hq:
	rS = ee + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = rS
	jd = rS
	je = ef
	goto bu
c8:
	m.StepsLeft = b - 1
	o = Fn5668(m, c+72, c)
	a = m.M
	b = m.StepsLeft
	te = 0
	tf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if tf == Dz {
		A = l
		B = te
		F = q
		v = s
		goto a
	}
	tg = tf
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	DA = *(*int32)(unsafe.Add(a, uint32(jY)+76))
	if uint32(DA) <= uint32(jW) {
		goto k
	}
	DB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	DC = *(*int32)(unsafe.Add(a, uint32(DB+tg<<2)))
	DD = *(*int32)(unsafe.Add(a, uint32(jY)+80))
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(DD+jW*20)+18)))
	if DE&4 != 0 {
		goto jk
	}
	jZ = jW - 1
	th = *(*int32)(unsafe.Add(a, uint32(jX)+8))
	if uint32(th) <= uint32(jZ) {
		at = jZ
		au = th
		goto n
	}
	DF = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	DG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(DF+jZ<<2)))))
	ti = DG
jl:
	m.StepsLeft = b - 1
	DH = Fn3176(m, r, l3, ti, DC&1073741823)
	a = m.M
	b = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	tj = an & 7
	if DH != 0 {
		goto jm
	}
	if tj == 0 {
		goto jn
	}
	tm = 0
	bt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	tn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(an&1 == tm)|base.B2i32(uint32(tn) <= uint32(bt)) == tm {
		goto jo
	}
jp:
	DX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	to = *(*int32)(unsafe.Add(a, uint32(DX+bt<<2)))
	if to&1073741824 != 0 {
		goto jq
	}
	j0 = 0
	if base.B2i32(an&2 == j0)|(base.B2i32(an&8 == j0)|base.B2i32(to&1073741823 == j0))&base.B2i32(uint32(bt) < uint32(tn)) != 0 {
		eD = bt
		goto ax
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = DZ + 1
	eD = bt
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eD + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if cs&16 == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if Q == bu {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if cs&7 == 0 {
		goto jr
	}
	tq = cs & 1
	eE = *(*int32)(unsafe.Add(a, uint32(o)+48))
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(o)+42)))
	j3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cs&2 == 0 {
		goto js
	}
	tC = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if tq != 0 {
		goto jt
	}
	kg = Q
	kh = ct + Q<<2
	eL = eE
	eM = tC
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = *(*int32)(unsafe.Add(a, uint32(kh)))
	if tK&1073741823 != 0 {
		goto j
	}
	if tK&1073741824 != 0 {
		goto jv
	}
	if uint32(kg) < uint32(j3) {
		ki = eL
		kj = eM
		goto bH
	}
	tM = eM + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = tM
	ki = eL
	kj = tM
bH:
	kk = kg + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = kk
	if kk != bu {
		kg = kk
		kh = kh + 4
		eL = ki
		eM = kj
		goto ju
	}
j:
	tN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if tN != D2 {
		tg = tN
		goto jj
	}
	A = l
	B = te
	F = q
	v = s
	goto a
c7:
	rV = c + 72
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	rW = *(*int32)(unsafe.Add(a, uint32(ck)))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	switch jg - 1 {
	case 0:
		goto jw
	case 1, 2, 3, 6:
		goto jx
	case 4, 5:
		r6 = 16777216
		goto jy
	case 7:
		goto jz
	default:
	}
ay:
	r6 = 0
jy:
	m.StepsLeft = b - 1
	CE = Fn5666(m, rV, jg, rW, r6)
	a = m.M
	b = m.StepsLeft
	i = CE
jA:
	r7 = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	CI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if r8 == CI {
		A = l
		B = r7
		F = q
		v = s
		goto a
	}
	r9 = r8
	ei = l
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	CK = *(*int32)(unsafe.Add(a, uint32(CJ+r9<<2)))
	ji = CK & -4
	CL = *(*int32)(unsafe.Add(a, uint32(ji)))
	sa = 192
	if CL&sa == sa {
		goto jC
	}
	sb = 20
jD:
	CM = *(*int32)(unsafe.Add(a, uint32(ji+sb)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	if fs == 0 {
		goto jE
	}
	bq = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	jj = aO & -268238848
	if jj != 537001984 {
		goto jF
	}
	cl = int32(uint32(aO) >> 6)
	sd = cl & 255
	if uint32(sd) <= 9 {
		goto jG
	}
	if uint32(sd) <= 35 {
		ej = cl + 87
		goto az
	}
	se = cl & 255
	if uint32(se) <= 61 {
		ej = cl + 29
		goto az
	}
	if se == 62 {
		goto jH
	}
	sf = 95
jI:
	ej = sf
az:
	aP = aO & 63
	if uint32(aP) <= 9 {
		goto jJ
	}
	if uint32(aP) <= 35 {
		goto jK
	}
	if uint32(aP) <= 61 {
		goto jL
	}
	if aP == 62 {
		goto jM
	}
	sg = 95
jN:
	ek = sg
aA:
	cm = ej
	jm = ek
	jn = bq
	jo = bq
	jp = 1
	jq = 0
bI:
	sk = 0
	if jq == sk {
		goto jO
	}
	sn = cm
	jr = sk
jP:
	if jn == 0 {
		sq = jr
		goto bJ
	}
	so = 5
	sp = -1640531527
	sr = base.I32_rotl((sn&255^base.I32_rotl(jr, so))*sp, so) * sp
jQ:
	ss = sr
jR:
	if ss != CM {
		jv = ei
		goto bK
	}
	if ei == 0 {
		goto jS
	}
	co = ei
jT:
	if ji != co {
		jv = co
		goto bK
	}
	sG = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if cp&7 == 0 {
		eq = -1
		goto aB
	}
	if uint32(aa) < uint32(sG) {
		tR = co
		goto aW
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	De = int32(*(*uint8)(unsafe.Add(a, uint32(Dd+aa<<2))))
	if De&1 != 0 {
		goto jU
	}
	if cp&1 == 0 {
		goto bL
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(Dg) <= uint32(aa) {
		goto bL
	}
	Dh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	eq = Dh
aB:
	if uint32(aa) < uint32(sG) {
		az = 0
		goto y
	}
	if cp&8 != 0 {
		goto jV
	}
	wX = 256
jW:
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(aa) < uint32(Dj) {
		az = wX
		goto y
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(aa) < uint32(Dk) {
		az = 512
		goto y
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(aa) < uint32(Dl) {
		az = 768
		goto y
	}
	if cp&32 != 0 {
		goto jX
	}
	wY = 1024
jY:
	Dm = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(aa) < uint32(Dm) {
		az = wY
		goto y
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(aa) < uint32(Dn) {
		az = 1280
		goto y
	}
	Do = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(aa) < uint32(Do) {
		goto jZ
	}
	wZ = 2048
j0:
	az = wZ
y:
	aR = co
	a1 = az
	a2 = base.I64_extend_i32_u(eq&16777215)<<32 | base.I64_extend_i32_u(S)&65535<<16 | az | 6
	goto o
aC:
	CF = *(*int32)(unsafe.Add(a, uint32(jh)))
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+4))
	m.StepsLeft = b - 1
	CH = Fn5666(m, rV, jg, rW, CG)
	a = m.M
	b = m.StepsLeft
	i = CH
	goto jA
jw:
	r5 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(r5)+4)))
	if CD != 0 {
		goto ay
	}
	jh = r5
	goto aC
jz:
	r1 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if r1 != 0 {
		goto j1
	}
j2:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	rX = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if rX != 0 {
		goto j3
	}
j4:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
j5:
	jh = eg
	goto aC
j3:
	eg = rX
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+4)))
	if uint32(rY) <= 14 {
		goto j7
	}
j8:
	r0 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	if r0 != 0 {
		eg = r0
		goto j6
	}
	goto j4
j7:
	rZ = int32(1) << (uint(rY) % 32)
	if rZ&19871 != 0 {
		goto j5
	}
	if rZ&12384 != 0 {
		goto ay
	}
	goto j8
j9:
	jh = eh
	goto aC
j1:
	eh = r1
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+4)))
	if uint32(r2) <= 14 {
		goto kb
	}
kc:
	r4 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if r4 != 0 {
		eh = r4
		goto ka
	}
	goto j2
kb:
	r3 = int32(1) << (uint(r2) % 32)
	if r3&19871 != 0 {
		goto j9
	}
	if r3&12384 != 0 {
		goto ay
	}
	goto kc
kd:
	A = jv
	B = r7
	F = q
	v = s
	goto a
jC:
	sb = 28
	goto jD
bK:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if er&7 == 0 {
		goto ke
	}
	sI = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(er&1 == sI)|base.B2i32(uint32(sJ) <= uint32(br)) == sI {
		goto kf
	}
kg:
	Ds = *(*int32)(unsafe.Add(a, uint32(c)+124))
	sK = *(*int32)(unsafe.Add(a, uint32(Ds+br<<2)))
	if sK&1 != 0 {
		goto kh
	}
	sL = 0
	if base.B2i32(er&2 == sL)|(base.B2i32(er&8 == sL)|base.B2i32(uint32(sK) < 4))&base.B2i32(uint32(br) < uint32(sJ)) != 0 {
		es = br
		goto aD
	}
	Du = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Du + 1
	es = br
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = es + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if cq&16 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if z == aQ {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if cq&7 == 0 {
		goto ki
	}
	sN = cq & 1
	cr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+42)))
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cq&2 == 0 {
		goto kj
	}
	sZ = cq & 8
	jF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if sN != 0 {
		goto kk
	}
	if sZ != 0 {
		goto kl
	}
	jR = z
	jS = bs + z<<2
	eA = jF
	eB = cr
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ta = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 3 < uint32(ta) {
		goto e
	}
	if ta&1 != 0 {
		goto kn
	}
	if uint32(jR) < uint32(et) {
		jT = eA
		jU = eB
		goto bM
	}
	tc = eA + 1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = tc
	jT = tc
	jU = eB
bM:
	jV = jR + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jV
	if jV != aQ {
		jR = jV
		jS = jS + 4
		eA = jT
		eB = jU
		goto km
	}
e:
	td = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Dy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if td != Dy {
		r9 = td
		ei = jv
		goto jB
	}
	goto kd
jE:
	sc = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(sc) <= uint32(aD) {
		kv = sc
		goto aa
	}
	CN = *(*int32)(unsafe.Add(a, uint32(r)+32))
	CO = *(*int32)(unsafe.Add(a, uint32(CN+aD<<2)))
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	ss = CP
	goto jR
bJ:
	sr = sq
	goto jQ
ko:
	sj = 1
	cm = aO
	jm = bq
	jn = sj
	jo = bq
	jp = bq
	jq = sj
	goto bI
kp:
	sh = aO & 255
	jk = 10
	si = base.I32_div_u_s(sh, jk)
	CR = base.I32_rem_u_s(si, jk)
	jl = 48
	CS = base.I32_div_u_s(sh, int32(100))
	cm = CS | jl
	jm = CR | jl
	jn = 1
	jo = aO - si*jk | jl
	jp = bq
	jq = 0
	goto bI
jF:
	if jj == 536936448 {
		goto ko
	}
	if jj != 536870912 {
		goto kp
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(aO&65535*12)+uint32(_consts[6])))
	sq = CQ
	goto bJ
jG:
	ej = cl | 48
	goto az
jH:
	sf = 36
	goto jI
jJ:
	ek = aP | 48
	goto aA
jK:
	ek = aP + 87
	goto aA
jL:
	ek = aP + 29
	goto aA
jM:
	sg = 36
	goto jN
jO:
	sl = 255
	if jp != 0 {
		goto kq
	}
	sm = jo
kr:
	sn = sm
	jr = (cm&sl | jm&sl<<16) * -1640531527
	goto jP
kq:
	sm = cm
	goto kr
jS:
	js = *(*int32)(unsafe.Add(a, uint32(ai)+100))
	if l3&-268435456 == 268435456 {
		goto ks
	}
	ep = *(*int32)(unsafe.Add(a, uint32(js)+112))
	ju = l3 & -268238848
	if ju != 537001984 {
		goto kt
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[7])))
	C9 = *(*int32)(unsafe.Add(a, uint32(C8+l3&65535<<2)))
	am = C9
z:
	if am == 0 {
		goto cY
	}
	co = am
	goto jT
bN:
	Dc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(Dc+Z<<2))) = el
	am = el
	goto z
ku:
	m.StepsLeft = b - 1
	Fn10874(m, Z, jt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kv:
	m.StepsLeft = b - 1
	Fn10874(m, Z, su)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	am = sF
	goto z
ks:
	Z = l3 & 268435455
	CT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(Z) < uint32(CT) {
		goto kw
	}
kx:
	su = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(su) <= uint32(Z) {
		goto kv
	}
	CV = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(CV+Z<<2)))
	sv = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = sv | 4
	sw = cn + 12
	sx = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(cn)))
	if sv&1 == 0 {
		goto ky
	}
	m.StepsLeft = b - 1
	CX = Fn6723(m, js, sy, sw, sx)
	a = m.M
	b = m.StepsLeft
	el = CX
kz:
	if el == 0 {
		goto kA
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(Z) < uint32(em) {
		goto bN
	}
	en = Z - em + 1
	CY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(CY-em) < uint32(en) {
		goto kB
	}
	sz = em
kC:
	C1 = *(*int32)(unsafe.Add(a, uint32(g)))
	sA = 2
	eo = C1 + sz<<(uint(sA)%32)
	sB = eo + en<<(uint(sA)%32)
	sC = eo + 4
	if uint32(sC) < uint32(sB) {
		goto kD
	}
	sD = sC
kE:
	sE = (sD+(eo^-1))&-4 + 4
	if sE != 0 {
		goto kF
	}
kG:
	C2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jt = C2 + en
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = jt
	if uint32(jt) <= uint32(Z) {
		goto ku
	}
	goto bN
kw:
	CU = *(*int32)(unsafe.Add(a, uint32(g)))
	st = *(*int32)(unsafe.Add(a, uint32(CU+Z<<2)))
	if st != 0 {
		sF = st
		goto bO
	}
	goto kx
ky:
	m.StepsLeft = b - 1
	CW = Fn6722(m, js, sy, sw, sx)
	a = m.M
	b = m.StepsLeft
	el = CW
	goto kz
kA:
	am = 0
	goto z
kH:
	C3 = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(C3)
	am = 0
	goto z
kB:
	m.StepsLeft = b - 1
	CZ = Fn1587(m, g, en)
	a = m.M
	b = m.StepsLeft
	if CZ == 0 {
		goto kH
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sz = C0
	goto kC
kD:
	sD = sB
	goto kE
kF:
	base.MemoryFill(m, eo, int32(0), sE)
	goto kG
kI:
	Da = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[7])))
	Db = *(*int32)(unsafe.Add(a, uint32(Da+l3&255<<2)+uint32(_consts[8])))
	sF = Db
	goto bO
kt:
	if ju == 536936448 {
		C6 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[7])))
		C7 = *(*int32)(unsafe.Add(a, uint32(C6+l3&255<<2)+uint32(_consts[9])))
		am = C7
		goto z
	}
	if ju != 536870912 {
		goto kI
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[10])))
	C5 = *(*int32)(unsafe.Add(a, uint32(C4+l3&65535<<2)))
	am = C5
	goto z
jU:
	Df = *(*int32)(unsafe.Add(a, uint32(c)+120))
	eq = Df
	goto aB
bL:
	Di = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cp&2 != 0 {
		goto kJ
	}
	sH = -1
kK:
	eq = sH
	goto aB
kJ:
	sH = Di
	goto kK
jV:
	wX = 768
	goto jW
jX:
	wY = 1536
	goto jY
jZ:
	wZ = 1792
	goto j0
ke:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	es = Dp
	goto aD
kf:
	Dq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	Dr = Dq + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(Dr)
	goto kg
kh:
	Dt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Dt + 1
	es = br
	goto aD
ki:
	sM = z
	jw = bs + z<<2
kL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 3 < uint32(Dv) {
		goto e
	}
	jx = sM + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jx
	if jx != aQ {
		sM = jx
		jw = jw + 4
		goto kL
	}
	goto e
kj:
	if sN != 0 {
		goto kM
	}
	sV = z
	jC = bs + z<<2
	jD = cr
kN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sW = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 3 < uint32(sW) {
		goto e
	}
	if sW&1 != 0 {
		goto kO
	}
	sY = jD
kP:
	jE = sV + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jE
	if jE != aQ {
		sV = jE
		jC = jC + 4
		jD = sY
		goto kN
	}
	goto e
kM:
	jy = z
	eu = bs + z<<2
	jz = cr
	jA = sO
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 3 < uint32(sP) {
		goto e
	}
	if uint32(jy) < uint32(et) {
		goto kR
	}
	sR = jA
	sS = sP
kS:
	if sS&1 != 0 {
		goto kT
	}
	sU = jz
kU:
	jB = jy + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jB
	if jB != aQ {
		jy = jB
		eu = eu + 4
		jz = sU
		jA = sR
		goto kQ
	}
	goto e
kR:
	sQ = jA + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+42)) = uint16(sQ)
	Dw = *(*int32)(unsafe.Add(a, uint32(eu)))
	sR = sQ
	sS = Dw
	goto kS
kT:
	sT = jz + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = sT
	sU = sT
	goto kU
kO:
	sX = jD + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = sX
	sY = sX
	goto kP
kk:
	jG = z
	ev = bs + z<<2
	ew = jF
	ex = cr
	jH = sO
kV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 3 < uint32(s0) {
		goto e
	}
	s1 = base.B2i32(uint32(et) <= uint32(jG))
	if s1 == 0 {
		goto kW
	}
	s3 = jH
	jI = s0
kX:
	if jI&1 != 0 {
		goto kY
	}
	s5 = 0
	if base.B2i32(s1 == s5)&(base.B2i32(sZ == s5)|base.B2i32(uint32(jI) < 4)) != 0 {
		jJ = ew
		jK = ex
		goto bP
	}
	s6 = ew + 1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s6
	jJ = s6
	jK = ex
bP:
	jL = jG + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jL
	if jL != aQ {
		jG = jL
		ev = ev + 4
		ew = jJ
		ex = jK
		jH = s3
		goto kV
	}
	goto e
kW:
	s2 = jH + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+42)) = uint16(s2)
	Dx = *(*int32)(unsafe.Add(a, uint32(ev)))
	s3 = s2
	jI = Dx
	goto kX
kY:
	s4 = ex + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = s4
	jJ = ew
	jK = s4
	goto bP
kl:
	jM = z
	jN = bs + z<<2
	ey = jF
	ez = cr
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 3 < uint32(s7) {
		goto e
	}
	if s7&1 != 0 {
		goto k0
	}
	if uint32(jM) < uint32(et) {
		jO = ey
		jP = ez
		goto bQ
	}
	s9 = ey + 1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s9
	jO = s9
	jP = ez
bQ:
	jQ = jM + 1
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = jQ
	if jQ != aQ {
		jM = jQ
		jN = jN + 4
		ey = jO
		ez = jP
		goto kZ
	}
	goto e
k0:
	s8 = ez + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = s8
	jO = ey
	jP = s8
	goto bQ
kn:
	tb = eB + 1
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = tb
	jT = eA
	jU = tb
	goto bM
jk:
	ti = jY
	goto jl
jm:
	tk = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if tj == 0 {
		eC = -1
		goto aE
	}
	if uint32(ab) < uint32(tk) {
		tR = l
		goto aW
	}
	DI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(DI+ab<<2)+3)))
	if DJ&64 != 0 {
		goto k1
	}
	if an&1 == 0 {
		goto bR
	}
	DL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(DL) <= uint32(ab) {
		goto bR
	}
	DM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	eC = DM
aE:
	if uint32(ab) < uint32(tk) {
		aA = 0
		goto A
	}
	if an&8 != 0 {
		goto k2
	}
	w0 = 256
k3:
	DO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(ab) < uint32(DO) {
		aA = w0
		goto A
	}
	DP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(ab) < uint32(DP) {
		aA = 512
		goto A
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(ab) < uint32(DQ) {
		aA = 768
		goto A
	}
	if an&32 != 0 {
		goto k4
	}
	w1 = 1024
k5:
	DR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(ab) < uint32(DR) {
		aA = w1
		goto A
	}
	DS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(ab) < uint32(DS) {
		aA = 1280
		goto A
	}
	DT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(ab) < uint32(DT) {
		goto k6
	}
	w2 = 2048
k7:
	aA = w2
A:
	aR = l
	a1 = aA
	a2 = base.I64_extend_i32_u(eC&16777215)<<32 | base.I64_extend_i32_u(S)&65535<<16 | aA | 6
	goto o
k1:
	DK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	eC = DK
	goto aE
bR:
	DN = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if an&2 != 0 {
		goto k8
	}
	tl = -1
k9:
	eC = tl
	goto aE
k8:
	tl = DN
	goto k9
k2:
	w0 = 768
	goto k3
k4:
	w1 = 1536
	goto k5
k6:
	w2 = 1792
	goto k7
jn:
	DU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eD = DU
	goto ax
jo:
	DV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	DW = DV + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(DW)
	goto jp
jq:
	DY = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = DY + 1
	eD = bt
	goto ax
jr:
	tp = Q
	j1 = ct + Q<<2
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if D0&1073741823 != 0 {
		goto j
	}
	j2 = tp + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = j2
	if j2 != bu {
		tp = j2
		j1 = j1 + 4
		goto la
	}
	goto j
js:
	if tq != 0 {
		goto lb
	}
	ty = Q
	j8 = ct + Q<<2
	j9 = eE
lc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(j8)))
	if tz&1073741823 != 0 {
		goto j
	}
	if tz&1073741824 != 0 {
		goto ld
	}
	tB = j9
le:
	ka = ty + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = ka
	if ka != bu {
		ty = ka
		j8 = j8 + 4
		j9 = tB
		goto lc
	}
	goto j
lb:
	j4 = Q
	eF = ct + Q<<2
	j5 = eE
	j6 = tr
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ts = *(*int32)(unsafe.Add(a, uint32(eF)))
	if ts&1073741823 != 0 {
		goto j
	}
	if uint32(j4) < uint32(j3) {
		goto lg
	}
	tu = j6
	tv = ts
lh:
	if tv&1073741824 != 0 {
		goto li
	}
	tx = j5
lj:
	j7 = j4 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = j7
	if j7 != bu {
		j4 = j7
		eF = eF + 4
		j5 = tx
		j6 = tu
		goto lf
	}
	goto j
lg:
	tt = j6 + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(tt)
	D1 = *(*int32)(unsafe.Add(a, uint32(eF)))
	tu = tt
	tv = D1
	goto lh
li:
	tw = j5 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = tw
	tx = tw
	goto lj
ld:
	tA = j9 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = tA
	tB = tA
	goto le
jt:
	kb = Q
	eG = ct + Q<<2
	eH = eE
	eI = tr
	eJ = tC
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(eG)))
	if tD&1073741823 != 0 {
		goto j
	}
	if uint32(kb) < uint32(j3) {
		goto ll
	}
	if tD&1073741824 == 0 {
		tI = eI
		goto bS
	}
	tG = eI
lm:
	tH = eH + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = tH
	kc = tH
	kd = tG
	ke = eJ
bT:
	kf = kb + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = kf
	if kf != bu {
		kb = kf
		eG = eG + 4
		eH = kc
		eI = kd
		eJ = ke
		goto lk
	}
	goto j
bS:
	tJ = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = tJ
	kc = eH
	kd = tI
	ke = tJ
	goto bT
ll:
	eK = eI + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(eK)
	tE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if tE&1073741824 != 0 {
		tG = eK
		goto lm
	}
	tF = 0
	if base.B2i32(cs&8 == tF)|base.B2i32(tE&1073741823 == tF) != 0 {
		kc = eH
		kd = eK
		ke = eJ
		goto bT
	}
	tI = eK
	goto bS
jv:
	tL = eL + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = tL
	ki = tL
	kj = eM
	goto bH
bU:
	*(*int32)(unsafe.Add(a, uint32(u))) = -65023
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Ef << 24
	goto r
bV:
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(tQ))))
	if Ee&254 != 12 {
		goto aX
	}
	goto bU
c5:
	m.StepsLeft = b - 1
	Fn3203(m, c+72, c)
	a = m.M
	b = m.StepsLeft
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if D6 != 0 {
		goto bU
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	km = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	D7 = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if uint32(D7) <= uint32(kl) {
		goto k
	}
	tO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	D8 = *(*int32)(unsafe.Add(a, uint32(kn)+80))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(D8+kl*20)+18)))
	if D9&4 == 0 {
		goto ln
	}
	kp = kn
lo:
	Ec = *(*int32)(unsafe.Add(a, uint32(kp)+100))
	if uint32(Ec) <= uint32(tO) {
		goto k
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(kp)+104))
	tQ = Ed + tO*20 + 16
	goto bV
c4:
	D4 = *(*int32)(unsafe.Add(a, uint32(c)))
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+12))
	tQ = D5 + 4
	goto bV
ln:
	ko = kl - 1
	tP = *(*int32)(unsafe.Add(a, uint32(km)+8))
	if uint32(tP) <= uint32(ko) {
		at = ko
		au = tP
		goto n
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(km)+4))
	Eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ea+ko<<2)))))
	kp = Eb
	goto lo
bW:
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 3 <= uint32(Ew) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(eN)
	switch eN - 1 {
	case 0:
		goto lp
	case 1:
		cK = eN
		l = aS
		S = kt
		q = cD
		s = a3
		goto ab
	default:
		tU = ku
		w3 = cD
		goto aU
	}
lq:
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if Ev != 0 {
		goto lr
	}
	tT = 2
ls:
	eN = tT
	cD = bI
	ku = 0
	goto bW
aV:
	Eu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Eu)
	tU = tS
	w3 = bI
	goto aU
cW:
	Es = *(*int32)(unsafe.Add(a, uint32(c)))
	Et = *(*int32)(unsafe.Add(a, uint32(Es)+12))
	tS = Et
	goto aV
cX:
	m.StepsLeft = b - 1
	Fn3203(m, c+72, c)
	a = m.M
	b = m.StepsLeft
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if Eq != 0 {
		goto lq
	}
	H4 = *(*int64)(unsafe.Add(a, uint32(c)+76))
	Er = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eN = 1
	cD = H4
	ku = Er
	goto bW
lr:
	tT = 0
	goto ls
lp:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(c))) = ku
	cK = 1
	l = aS
	S = kt
	q = cD
	s = a3
	goto ab
G:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
lt:
	HI = m.G0
	e6 = HI - 16
	m.G0 = e6
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = tV
	*(*int32)(unsafe.Add(a, uint32(e6))) = kw
	m.StepsLeft = b - 1
	HJ = Fn10873(m, 8584077, e6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = HJ
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	kw = l3 & 268435455
	tV = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if uint32(tV) <= uint32(kw) {
		goto lt
	}
	EB = *(*int32)(unsafe.Add(a, uint32(r)+32))
	EC = *(*int32)(unsafe.Add(a, uint32(EB+kw<<2)))
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	eR = ED
	goto cA
aP:
	ua = t9
	goto cz
lu:
	t2 = 1
	cv = aT
	kA = bw
	kB = t2
	kC = bw
	kD = bw
	kE = t2
	goto aO
lv:
	t0 = aT & 255
	ky = 10
	t1 = base.I32_div_u_s(t0, ky)
	EF = base.I32_rem_u_s(t1, ky)
	kz = 48
	EG = base.I32_div_u_s(t0, int32(100))
	cv = EG | kz
	kA = EF | kz
	kB = 1
	kC = aT - t1*ky | kz
	kD = bw
	kE = 0
	goto aO
co:
	if kx == 536936448 {
		goto lu
	}
	if kx != 536870912 {
		goto lv
	}
	EE = *(*int32)(unsafe.Add(a, uint32(aT&65535*12)+uint32(_consts[6])))
	t9 = EE
	goto aP
cp:
	eP = cu | 48
	goto V
cq:
	tY = 36
	goto cr
cs:
	eQ = aU | 48
	goto W
ct:
	eQ = aU + 87
	goto W
cu:
	eQ = aU + 29
	goto W
cv:
	tZ = 36
	goto cw
cx:
	t4 = 255
	if kD != 0 {
		goto lw
	}
	t5 = kC
lx:
	t6 = t5
	kF = (cv&t4 | kA&t4<<16) * -1640531527
	goto cy
lw:
	t5 = cv
	goto lx
X:
	ub = a7 + 8
	uc = -2
	ud = eR * -1640531527
	if uint32(ud) <= 1 {
		goto ly
	}
	aV = ud & uc
lz:
	j = d + 44
	eS = kG
	C = bO
	t = bO
	ar = bO
	cE = e9
	G = e9
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch eS&255 - 1 {
	case 0:
		goto lA
	case 1:
		goto lB
	default:
	}
	vA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if vA != 0 {
		goto lC
	}
lD:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8593499
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	EI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = EI
	goto X
cC:
	EH = *(*int32)(unsafe.Add(a, uint32(kH)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = EH
	H5 = *(*int64)(unsafe.Add(a, uint32(kH)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H5
	goto X
ly:
	aV = uc
	goto lz
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = wD
	eS = 0
	C = R
	t = as
	ar = bH
	cE = w9
	G = ag
	goto aF
lE:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if as&255 != 0 {
		goto lF
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if Hf == 0 {
		goto lG
	}
	e4 = d + 24
	lh = 1
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+12)))
	switch Hh - lh {
	case 0:
		goto lH
	case 1:
		ln = lh
		goto aG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	vB = *(*int32)(unsafe.Add(a, uint32(bv)))
	F8 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	F9 = *(*int32)(unsafe.Add(a, uint32(vB)))
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)+28))
	m.StepsLeft = b - 1
	ad = m.T0[Ga].(func(*base.Module, int32, int32, int32) int32)(m, vB, vA, F8)
	a = m.M
	b = m.StepsLeft
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+32)))
	if Gb != 0 {
		goto lI
	}
	vC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(vC)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eR
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ub
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ai
	Gd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if Gd == vC {
		bF = C
		bG = t
		bL = cE
		bM = G
		goto I
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(ad)))
	vD = base.I32_wrap_i64(fc) & 255
	la = int32(uint32(aV) >> (uint(vD) % 32))
	vE = e1 + la<<2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	if vF == 0 {
		bF = C
		bG = t
		bL = fc
		bM = G
		goto I
	}
	vG = 32 - vD
	vH = int32(1) << (uint(vG) % 32)
	if aV == vF&-2 {
		goto lJ
	}
	e2 = e1
	vX = vG
	vY = vH
	lC = fc
lK:
	vZ = -1
	v0 = int32(int64(vZ<<(uint(vX)%32)) ^ int64(vZ))
	lc = v0 & (la + 1)
	v1 = e2 + lc<<2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	if v2 == 0 {
		bF = C
		bG = t
		bL = lC
		bM = G
		goto I
	}
	v3 = 2
	v4 = lc
	v5 = e2
	ld = v3
	le = e2 + vY<<(uint(v3)%32) + lc*12
	v6 = v1
	v7 = v2
	lD = lC
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == v7&-2 {
		goto lM
	}
	cC = v5
	fd = lD
lN:
	if cC != 0 {
		goto lO
	}
	wk = 0
lP:
	wl = 2
	lg = (v4 + ld) & v0
	wm = cC + lg<<(uint(wl)%32)
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	if wn != 0 {
		v4 = lg
		v5 = cC
		ld = ld + 1
		le = cC + wk<<(uint(wl)%32) + lg*12
		v6 = wm
		v7 = wn
		lD = fd
		goto lL
	}
	bF = C
	bG = t
	bL = fd
	bM = G
I:
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if uint32(Hc) < 3 {
		R = bF
		as = bG
		bN = bL
		ag = bM
		goto H
	}
	goto q
lQ:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
lB:
	vy = *(*int32)(unsafe.Add(a, uint32(bv)))
	F4 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(vy)))
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+36))
	m.StepsLeft = b - 1
	vz = m.T0[F6].(func(*base.Module, int32, int32, int32) int32)(m, vy, d+24, F4)
	a = m.M
	b = m.StepsLeft
	lA = *(*int64)(unsafe.Add(a, uint32(vz)+24))
	F7 = *(*int32)(unsafe.Add(a, uint32(vz)+32))
	R = base.I32_wrap_i64(lA)
	as = F7
	bN = lA
	ag = int64(uint64(lA) >> 8)
	goto H
lA:
	EJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if EJ == -1 {
		goto lD
	}
	EK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(bv)))
	EL = *(*int32)(unsafe.Add(a, uint32(ue)))
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+32))
	EN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = EN
	H6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H6
	m.StepsLeft = b - 1
	ac = m.T0[EM].(func(*base.Module, int32, int32, int32) int32)(m, ue, d+8, EK)
	a = m.M
	b = m.StepsLeft
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+32)))
	if EO != 0 {
		goto lR
	}
	kI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	EQ = *(*int32)(unsafe.Add(a, uint32(kK)+76))
	if uint32(EQ) <= uint32(kI) {
		goto G
	}
	ER = *(*int32)(unsafe.Add(a, uint32(kK)+80))
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(ER+kI*20)+18)))
	if ES&4 == 0 {
		goto lS
	}
	cw = kK
lT:
	ug = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ug)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eR
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ub
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	EV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if EV == ug {
		bB = C
		bC = t
		bJ = cE
		bK = G
		goto J
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(ac)))
	uh = base.I32_wrap_i64(fa) & 255
	kM = int32(uint32(aV) >> (uint(uh) % 32))
	ui = eT + kM<<2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	if uj == 0 {
		bB = C
		bC = t
		bJ = fa
		bK = G
		goto J
	}
	uk = 32 - uh
	ul = int32(1) << (uint(uk) % 32)
	if aV == uj&-2 {
		goto lU
	}
	eX = eT
	uQ = ul
	uR = uk
	lx = fa
lV:
	uS = -1
	uT = int32(int64(uS<<(uint(uR)%32)) ^ int64(uS))
	kW = uT & (kM + 1)
	uU = eX + kW<<2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	if uV == 0 {
		bB = C
		bC = t
		bJ = lx
		bK = G
		goto J
	}
	uW = 2
	uX = kW
	uY = eX
	kX = uW
	kY = eX + uQ<<(uint(uW)%32) + kW*12
	uZ = uU
	u0 = uV
	ly = lx
lW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == u0&-2 {
		goto lX
	}
	cB = uY
	fb = ly
lY:
	if cB != 0 {
		goto lZ
	}
	vs = 0
l0:
	vt = 2
	k9 = (uX + kX) & uT
	vu = cB + k9<<(uint(vt)%32)
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	if vv != 0 {
		uX = k9
		uY = cB
		kX = kX + 1
		kY = cB + vs<<(uint(vt)%32) + k9*12
		uZ = vu
		u0 = vv
		ly = fb
		goto lW
	}
	bB = C
	bC = t
	bJ = fb
	bK = G
J:
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if uint32(F3) < 3 {
		R = bB
		as = bC
		bN = bJ
		ag = bK
		goto H
	}
	goto q
lR:
	lw = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	EP = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	R = base.I32_wrap_i64(lw)
	as = EP
	bN = lw
	ag = int64(uint64(lw) >> 8)
	goto H
lS:
	kL = kI - 1
	uf = *(*int32)(unsafe.Add(a, uint32(kJ)+8))
	if uint32(uf) <= uint32(kL) {
		at = kL
		au = uf
		goto n
	}
	ET = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	EU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ET+kL<<2)))))
	cw = EU
	goto lT
bY:
	F2 = *(*int32)(unsafe.Add(a, uint32(vx)))
	if uint32(F2) < 2 {
		bB = C
		bC = t
		bJ = w5
		bK = G
		goto J
	}
	if t&255 != 0 {
		goto lQ
	}
	lz = *(*int64)(unsafe.Add(a, uint32(vw)+4))
	bB = base.I32_wrap_i64(lz)
	bC = t | 1
	bJ = lz
	bK = int64(uint64(lz) >> 8)
	goto J
lU:
	EW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(EW)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cw
	if eT != 0 {
		goto l1
	}
	um = 0
l2:
	un = eT + um<<2 + kM*12
	eU = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eU
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eU
	if eU&-268435456 == 268435456 {
		goto l3
	}
	bx = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d+92)))
	kN = aW & -268238848
	if kN != 537001984 {
		goto l4
	}
	cx = int32(uint32(aW) >> 6)
	up = cx & 255
	if uint32(up) <= 9 {
		goto l5
	}
	if uint32(up) <= 35 {
		eV = cx + 87
		goto aH
	}
	uq = cx & 255
	if uint32(uq) <= 61 {
		eV = cx + 29
		goto aH
	}
	if uq == 62 {
		goto l6
	}
	ur = 95
l7:
	eV = ur
aH:
	aX = aW & 63
	if uint32(aX) <= 9 {
		goto l8
	}
	if uint32(aX) <= 35 {
		goto l9
	}
	if uint32(aX) <= 61 {
		goto ma
	}
	if aX == 62 {
		goto mb
	}
	us = 95
mc:
	eW = us
aI:
	cy = eV
	kQ = eW
	kR = bx
	kS = bx
	kT = 1
	kU = 0
bZ:
	uw = 0
	if kU == uw {
		goto md
	}
	uz = cy
	kV = uw
me:
	if kR == 0 {
		uC = kV
		goto b0
	}
	uA = 5
	uB = -1640531527
	uD = base.I32_rotl((uz&255^base.I32_rotl(kV, uA))*uB, uA) * uB
mf:
	uE = uD
mg:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = uE
	H = d + 68
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+20)))
	switch uF {
	case 0:
		goto mh
	case 1:
		goto mi
	default:
	}
	if uF != 2 {
		goto P
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	uL = d + 48
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	switch Fm {
	case 0:
		goto mj
	case 1:
		goto mk
	case 2:
		goto ml
	default:
	}
P:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
l1:
	um = ul
	goto l2
l3:
	uo = eU & 268435455
	EX = *(*int32)(unsafe.Add(a, uint32(cw)+140))
	if uint32(EX) <= uint32(uo) {
		goto G
	}
	EY = *(*int32)(unsafe.Add(a, uint32(cw)+144))
	EZ = *(*int32)(unsafe.Add(a, uint32(EY+uo<<2)))
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	uE = E0
	goto mg
b0:
	uD = uC
	goto mf
mm:
	uv = 1
	cy = aW
	kQ = bx
	kR = uv
	kS = bx
	kT = bx
	kU = uv
	goto bZ
mn:
	ut = aW & 255
	kO = 10
	uu = base.I32_div_u_s(ut, kO)
	E2 = base.I32_rem_u_s(uu, kO)
	kP = 48
	E3 = base.I32_div_u_s(ut, int32(100))
	cy = E3 | kP
	kQ = E2 | kP
	kR = 1
	kS = aW - uu*kO | kP
	kT = bx
	kU = 0
	goto bZ
l4:
	if kN == 536936448 {
		goto mm
	}
	if kN != 536870912 {
		goto mn
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(aW&65535*12)+uint32(_consts[6])))
	uC = E1
	goto b0
l5:
	eV = cx | 48
	goto aH
l6:
	ur = 36
	goto l7
l8:
	eW = aX | 48
	goto aI
l9:
	eW = aX + 87
	goto aI
ma:
	eW = aX + 29
	goto aI
mb:
	us = 36
	goto mc
md:
	ux = 255
	if kT != 0 {
		goto mo
	}
	uy = kS
mp:
	uz = uy
	kV = (cy&ux | kQ&ux<<16) * -1640531527
	goto me
mo:
	uy = cy
	goto mp
B:
	if by != 0 {
		vw = un
		vx = ui
		w5 = fa
		goto bY
	}
	w4 = *(*int64)(unsafe.Add(a, uint32(ac)))
	uP = 32 - base.I32_wrap_i64(w4)&255
	Ft = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eX = Ft
	uQ = int32(1) << (uint(uP) % 32)
	uR = uP
	lx = w4
	goto lV
mq:
	m.StepsLeft = b - 1
	Fn6691(m, 8612027)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mi:
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	switch uK {
	case 0:
		goto mr
	case 1:
		goto ms
	default:
	}
	if uK != 2 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
mh:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if uG == 0 {
		goto mt
	}
	uH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch uG - 1 {
	case 0:
		goto mu
	case 1:
		goto mv
	default:
		goto P
	}
mt:
	E4 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	E5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	by = base.B2i32(E4 == E5)
	goto B
mv:
	Fa = *(*int32)(unsafe.Add(a, uint32(H)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Fb = *(*int32)(unsafe.Add(a, uint32(uI)+100))
	Fc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	Fd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	uJ = Fn3184(m, Fa, Fb, uI, Fc, Fd)
	a = m.M
	b = m.StepsLeft
	if uJ == 0 {
		goto mq
	}
	by = base.B2i32(uJ == uH)
	goto B
mu:
	E6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	E7 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	E8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	E9 = Fn3176(m, E6, E7, uH, E8)
	a = m.M
	b = m.StepsLeft
	by = E9
	goto B
ms:
	Fj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	Fk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = base.B2i32(Fj == Fk)
	goto B
mr:
	Fe = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Ff = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Fh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	Fi = Fn3176(m, Fe, Ff, Fg, Fh)
	a = m.M
	b = m.StepsLeft
	by = Fi
	goto B
b1:
	by = base.B2i32(uO == Fl)
	goto B
ml:
	Fs = *(*int32)(unsafe.Add(a, uint32(uL)))
	uO = Fs
	goto b1
mk:
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(uL)+16)))
	if Fr != 1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
mj:
	Fn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fo = *(*int32)(unsafe.Add(a, uint32(uM)+100))
	Fp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	uN = Fn3184(m, Fn, Fo, uM, Fp, Fq)
	a = m.M
	b = m.StepsLeft
	if uN != 0 {
		uO = uN
		goto b1
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8600972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lX:
	eY = *(*int32)(unsafe.Add(a, uint32(kY)))
	Fu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(Fu)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eY
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = kZ
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eY
	if eY&-268435456 == 268435456 {
		goto mw
	}
	bz = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d+92)))
	k0 = aY & -268238848
	if k0 != 537001984 {
		goto mx
	}
	cz = int32(uint32(aY) >> 6)
	u2 = cz & 255
	if uint32(u2) <= 9 {
		goto my
	}
	if uint32(u2) <= 35 {
		eZ = cz + 87
		goto aJ
	}
	u3 = cz & 255
	if uint32(u3) <= 61 {
		eZ = cz + 29
		goto aJ
	}
	if u3 == 62 {
		goto mz
	}
	u4 = 95
mA:
	eZ = u4
aJ:
	aZ = aY & 63
	if uint32(aZ) <= 9 {
		goto mB
	}
	if uint32(aZ) <= 35 {
		goto mC
	}
	if uint32(aZ) <= 61 {
		goto mD
	}
	if aZ == 62 {
		goto mE
	}
	u5 = 95
mF:
	e0 = u5
aK:
	cA = eZ
	k3 = e0
	k4 = bz
	k5 = bz
	k6 = 1
	k7 = 0
b2:
	u9 = 0
	if k7 == u9 {
		goto mG
	}
	vc = cA
	k8 = u9
mH:
	if k4 == 0 {
		vf = k8
		goto b3
	}
	vd = 5
	ve = -1640531527
	vg = base.I32_rotl((vc&255^base.I32_rotl(k8, vd))*ve, vd) * ve
mI:
	vh = vg
mJ:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = vh
	I = d + 68
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+20)))
	switch vi {
	case 0:
		goto mK
	case 1:
		goto mL
	default:
	}
	if vi != 2 {
		goto Q
	}
	FT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	vo = d + 48
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	switch FU {
	case 0:
		goto mM
	case 1:
		goto mN
	case 2:
		goto mO
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
mw:
	u1 = eY & 268435455
	Fv = *(*int32)(unsafe.Add(a, uint32(kZ)+140))
	if uint32(Fv) <= uint32(u1) {
		goto G
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(kZ)+144))
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw+u1<<2)))
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	vh = Fy
	goto mJ
b3:
	vg = vf
	goto mI
mP:
	u8 = 1
	cA = aY
	k3 = bz
	k4 = u8
	k5 = bz
	k6 = bz
	k7 = u8
	goto b2
mQ:
	u6 = aY & 255
	k1 = 10
	u7 = base.I32_div_u_s(u6, k1)
	FA = base.I32_rem_u_s(u7, k1)
	k2 = 48
	FB = base.I32_div_u_s(u6, int32(100))
	cA = FB | k2
	k3 = FA | k2
	k4 = 1
	k5 = aY - u7*k1 | k2
	k6 = bz
	k7 = 0
	goto b2
mx:
	if k0 == 536936448 {
		goto mP
	}
	if k0 != 536870912 {
		goto mQ
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(aY&65535*12)+uint32(_consts[6])))
	vf = Fz
	goto b3
my:
	eZ = cz | 48
	goto aJ
mz:
	u4 = 36
	goto mA
mB:
	e0 = aZ | 48
	goto aK
mC:
	e0 = aZ + 87
	goto aK
mD:
	e0 = aZ + 29
	goto aK
mE:
	u5 = 36
	goto mF
mG:
	va = 255
	if k6 != 0 {
		goto mR
	}
	vb = k5
mS:
	vc = vb
	k8 = (cA&va | k3&va<<16) * -1640531527
	goto mH
mR:
	vb = cA
	goto mS
C:
	if bA != 0 {
		vw = kY
		vx = uZ
		w5 = ly
		goto bY
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	H7 = *(*int64)(unsafe.Add(a, uint32(ac)))
	cB = F1
	fb = H7
	goto lY
mT:
	m.StepsLeft = b - 1
	Fn6691(m, 8612027)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mL:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	switch vn {
	case 0:
		goto mU
	case 1:
		goto mV
	default:
	}
	if vn != 2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
mK:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if vj == 0 {
		goto mW
	}
	vk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch vj - 1 {
	case 0:
		goto mX
	case 1:
		goto mY
	default:
		goto Q
	}
mW:
	FC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	FD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = base.B2i32(FC == FD)
	goto C
mY:
	FI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	vl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(vl)+100))
	FK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	FL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	vm = Fn3184(m, FI, FJ, vl, FK, FL)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		goto mT
	}
	bA = base.B2i32(vm == vk)
	goto C
mX:
	FE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	FF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	FG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	FH = Fn3176(m, FE, FF, vk, FG)
	a = m.M
	b = m.StepsLeft
	bA = FH
	goto C
mV:
	FR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	FS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = base.B2i32(FR == FS)
	goto C
mU:
	FM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	FN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	FO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	FP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	FQ = Fn3176(m, FM, FN, FO, FP)
	a = m.M
	b = m.StepsLeft
	bA = FQ
	goto C
b4:
	bA = base.B2i32(vr == FT)
	goto C
mO:
	F0 = *(*int32)(unsafe.Add(a, uint32(vo)))
	vr = F0
	goto b4
mN:
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(vo)+16)))
	if FZ != 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
mM:
	FV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	vp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	FW = *(*int32)(unsafe.Add(a, uint32(vp)+100))
	FX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	FY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	vq = Fn3184(m, FV, FW, vp, FX, FY)
	a = m.M
	b = m.StepsLeft
	if vq != 0 {
		vr = vq
		goto b4
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8600972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lZ:
	vs = int32(1) << (uint(32-base.I32_wrap_i64(fb)&255) % 32)
	goto l0
lI:
	lB = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	Gc = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	R = base.I32_wrap_i64(lB)
	as = Gc
	bN = lB
	ag = int64(uint64(lB) >> 8)
	goto H
b5:
	Hb = *(*int32)(unsafe.Add(a, uint32(wp)))
	if uint32(Hb) < 2 {
		bF = C
		bG = t
		bL = w7
		bM = G
		goto I
	}
	if t&255 != 0 {
		goto lE
	}
	lE = *(*int64)(unsafe.Add(a, uint32(wo)+4))
	bF = base.I32_wrap_i64(lE)
	bG = t | 1
	bL = lE
	bM = int64(uint64(lE) >> 8)
	goto I
lJ:
	Ge = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(Ge)
	if e1 != 0 {
		goto mZ
	}
	vI = 0
m0:
	vJ = e1 + vI<<2 + la*12
	lb = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = lb
	Gf = *(*int32)(unsafe.Add(a, uint32(lb)))
	vK = 192
	if Gf&vK == vK {
		goto m1
	}
	vL = 20
m2:
	Gg = *(*int32)(unsafe.Add(a, uint32(lb+vL)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Gg
	J = d + 40
	D = d + 68
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(J)+20)))
	switch vM {
	case 0:
		goto m3
	case 1:
		goto m4
	default:
	}
	if vM != 2 {
		goto R
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	vS = d + 72
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	switch Gz {
	case 0:
		goto m5
	case 1:
		goto m6
	case 2:
		goto m7
	default:
	}
R:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
mZ:
	vI = vH
	goto m0
m1:
	vL = 28
	goto m2
D:
	if bD != 0 {
		wo = vJ
		wp = vE
		w7 = fc
		goto b5
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(ad)))
	vW = 32 - base.I32_wrap_i64(w6)&255
	GG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	e2 = GG
	vX = vW
	vY = int32(1) << (uint(vW) % 32)
	lC = w6
	goto lK
m8:
	m.StepsLeft = b - 1
	Fn6691(m, 8612027)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m4:
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	switch vR {
	case 0:
		goto m9
	case 1:
		goto na
	default:
	}
	if vR != 2 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
m3:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	if vN == 0 {
		goto nb
	}
	vO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	switch vN - 1 {
	case 0:
		goto nc
	case 1:
		goto nd
	default:
		goto R
	}
nb:
	Gh = *(*int32)(unsafe.Add(a, uint32(J)+16))
	Gi = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bD = base.B2i32(Gh == Gi)
	goto D
nd:
	Gn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	vP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Go = *(*int32)(unsafe.Add(a, uint32(vP)+100))
	Gp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	Gq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	vQ = Fn3184(m, Gn, Go, vP, Gp, Gq)
	a = m.M
	b = m.StepsLeft
	if vQ == 0 {
		goto m8
	}
	bD = base.B2i32(vQ == vO)
	goto D
nc:
	Gj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	Gk = *(*int32)(unsafe.Add(a, uint32(J)+16))
	Gl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	Gm = Fn3176(m, Gj, Gk, vO, Gl)
	a = m.M
	b = m.StepsLeft
	bD = Gm
	goto D
na:
	Gw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	Gx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bD = base.B2i32(Gw == Gx)
	goto D
m9:
	Gr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Gs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	Gt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Gu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	Gv = Fn3176(m, Gr, Gs, Gt, Gu)
	a = m.M
	b = m.StepsLeft
	bD = Gv
	goto D
b6:
	bD = base.B2i32(vV == Gy)
	goto D
m7:
	GF = *(*int32)(unsafe.Add(a, uint32(vS)))
	vV = GF
	goto b6
m6:
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(vS)+16)))
	if GE != 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
m5:
	GA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(vT)+100))
	GC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	GD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	vU = Fn3184(m, GA, GB, vT, GC, GD)
	a = m.M
	b = m.StepsLeft
	if vU != 0 {
		vV = vU
		goto b6
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8600972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lM:
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = lf
	GH = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(GH)
	GI = *(*int32)(unsafe.Add(a, uint32(lf)))
	v8 = 192
	if GI&v8 == v8 {
		goto ne
	}
	v9 = 20
nf:
	GJ = *(*int32)(unsafe.Add(a, uint32(lf+v9)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = GJ
	K = d + 40
	E = d + 68
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	switch wa {
	case 0:
		goto ng
	case 1:
		goto nh
	default:
	}
	if wa != 2 {
		goto S
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	wg = d + 72
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	switch G3 {
	case 0:
		goto ni
	case 1:
		goto nj
	case 2:
		goto nk
	default:
	}
S:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ne:
	v9 = 28
	goto nf
E:
	if bE != 0 {
		wo = le
		wp = v6
		w7 = lD
		goto b5
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	H8 = *(*int64)(unsafe.Add(a, uint32(ad)))
	cC = Ha
	fd = H8
	goto lN
nl:
	m.StepsLeft = b - 1
	Fn6691(m, 8612027)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nh:
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	switch wf {
	case 0:
		goto nm
	case 1:
		goto nn
	default:
	}
	if wf != 2 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
ng:
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if wb == 0 {
		goto no
	}
	wc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	switch wb - 1 {
	case 0:
		goto np
	case 1:
		goto nq
	default:
		goto S
	}
no:
	GK = *(*int32)(unsafe.Add(a, uint32(K)+16))
	GL = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bE = base.B2i32(GK == GL)
	goto E
nq:
	GQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	GR = *(*int32)(unsafe.Add(a, uint32(wd)+100))
	GS = *(*int32)(unsafe.Add(a, uint32(K)+16))
	GT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	we = Fn3184(m, GQ, GR, wd, GS, GT)
	a = m.M
	b = m.StepsLeft
	if we == 0 {
		goto nl
	}
	bE = base.B2i32(we == wc)
	goto E
np:
	GM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	GN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	GO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	GP = Fn3176(m, GM, GN, wc, GO)
	a = m.M
	b = m.StepsLeft
	bE = GP
	goto E
nn:
	GZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	G1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bE = base.B2i32(GZ == G1)
	goto E
nm:
	GU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	GV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	GW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	GY = Fn3176(m, GU, GV, GW, GX)
	a = m.M
	b = m.StepsLeft
	bE = GY
	goto E
b7:
	bE = base.B2i32(wj == G2)
	goto E
nk:
	G9 = *(*int32)(unsafe.Add(a, uint32(wg)))
	wj = G9
	goto b7
nj:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(wg)+16)))
	if G8 != 1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8611714
	base.Wasm_trap_unreachable()
	for {
	}
ni:
	G4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G5 = *(*int32)(unsafe.Add(a, uint32(wh)+100))
	G6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	wi = Fn3184(m, G4, G5, wh, G6, G7)
	a = m.M
	b = m.StepsLeft
	if wi != 0 {
		wj = wi
		goto b7
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8600972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
lO:
	wk = int32(1) << (uint(32-base.I32_wrap_i64(fd)&255) % 32)
	goto lP
nr:
	m.G0 = d + 96
	goto aS
lF:
	Hd = base.B2i32(R&255 == 6)
	if R&255 == 6 {
		goto ns
	}
	wq = 0
nt:
	if R&255 == 6 {
		goto nu
	}
	w8 = 72057594021150975
nv:
	*(*int64)(unsafe.Add(a, uint32(L+16))) = base.I64_extend_i32_u(R)&255 | (base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(ag))>>8)+wq)&65535<<16 | w8&ag<<8)
	He = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if uint32(He) < 3 {
		goto nr
	}
	goto q
ns:
	wq = ar
	goto nt
nu:
	w8 = 281474959933695
	goto nv
T:
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	switch HA {
	case 0:
		goto nw
	case 1:
		goto nx
	case 2:
		wB = 0
		goto b8
	default:
		goto q
	}
b9:
	bH = ar + 1
	goto T
ca:
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(wA))))
	if Hz == 13 {
		bH = ar
		goto T
	}
	goto b9
ny:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	Hs = *(*int32)(unsafe.Add(a, uint32(lr)+76))
	if uint32(Hs) <= uint32(lp) {
		goto G
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(lr)+80))
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(Ht+lp*20)+18)))
	if Hu&4 == 0 {
		goto nz
	}
	lt = lr
nA:
	wz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Hx = *(*int32)(unsafe.Add(a, uint32(lt)+100))
	if uint32(Hx) <= uint32(wz) {
		goto G
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(lt)+104))
	wA = Hy + wz*20 + 16
	goto ca
aL:
	wA = lo + 4
	goto ca
lG:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+4)))
	if int32(1)<<(uint(wr)%32)&12800 != 0 {
		goto nB
	}
	ws = 0
nC:
	if ws != 0 {
		lo = e3
		goto aL
	}
	Hg = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if Hg != 0 {
		lo = e3
		goto aL
	}
	bH = ar
	goto T
nB:
	ws = base.B2i32(uint32(wr) <= 13)
	goto nC
nD:
	if ln == 0 {
		bH = ar
		goto T
	}
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	switch Hq {
	case 0:
		goto nE
	case 1:
		goto ny
	case 2:
		goto b9
	default:
		goto q
	}
nF:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
nG:
	m.StepsLeft = b - 1
	Fn10874(m, ll, wt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
nH:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	goto nD
lH:
	li = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(e4)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	Hi = *(*int32)(unsafe.Add(a, uint32(lk)+76))
	if uint32(Hi) <= uint32(li) {
		goto nH
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(lk)+80))
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(Hj+li*20)+18)))
	if Hk&4 == 0 {
		goto nI
	}
	lm = lk
nJ:
	wu = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(lm)+100))
	if uint32(Hn) <= uint32(wu) {
		goto nF
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(lm)+104))
	wv = Ho + wu*20
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+16)))
	if int32(1)<<(uint(ww)%32)&12800 != 0 {
		goto nK
	}
	wx = 0
nL:
	if wx != 0 {
		ln = lh
		goto aG
	}
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+17)))
	ln = int32(uint32(Hp&2) >> 1)
	goto aG
nI:
	ll = li - 1
	wt = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	if uint32(wt) <= uint32(ll) {
		goto nG
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	Hm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Hl+ll<<2)))))
	lm = Hm
	goto nJ
nK:
	wx = base.B2i32(uint32(ww) <= 13)
	goto nL
nE:
	Hr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	lo = Hr
	goto aL
nz:
	ls = lp - 1
	wy = *(*int32)(unsafe.Add(a, uint32(lq)+8))
	if uint32(wy) <= uint32(ls) {
		at = ls
		au = wy
		goto n
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	Hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Hv+ls<<2)))))
	lt = Hw
	goto nA
cb:
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if 3 <= uint32(HH) {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(e5)
	switch e5 - 1 {
	case 0:
		goto nM
	case 1:
		eS = e5
		C = R
		t = as
		ar = bH
		cE = cF
		G = ag
		goto aF
	default:
		wD = lu
		w9 = cF
		goto bX
	}
nN:
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if HG != 0 {
		goto nO
	}
	wC = 2
nP:
	e5 = wC
	cF = bN
	lu = 0
	goto cb
b8:
	HF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(HF)
	wD = wB
	w9 = bN
	goto bX
nw:
	HD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+12))
	wB = HE
	goto b8
nx:
	m.StepsLeft = b - 1
	Fn3203(m, d+40, d+24)
	a = m.M
	b = m.StepsLeft
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if HB != 0 {
		goto nN
	}
	H9 = *(*int64)(unsafe.Add(a, uint32(d)+44))
	HC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e5 = 1
	cF = H9
	lu = HC
	goto cb
nO:
	wC = 0
	goto nP
nM:
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = lu
	eS = 1
	C = R
	t = as
	ar = bH
	cE = cF
	G = ag
	goto aF
cQ:
	lv = wE
	e7 = aC
	lF = a4
	lG = a4
	lH = a4 & -4294967296
	goto Y
cD:
	HL = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	HM = 0
	*(*uint8)(unsafe.Add(a, uint32(HL)+73)) = uint8(HM)
	goto cE
}
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
	var ay uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dz, lG, d, lH, lI, lJ, lK, c, dA, lL, dB, az, dC, dD, lM, dE int32
	var dF, v, aA, aB, dG, dH, dI, lN, dJ, aC, dK, aD, dL, dM, lO, dN int32
	var dO, w, aE, aF, dP, dQ, dR, lP, dS, aG, dT, aH, dU, dV, dW, lQ int32
	var dX, dY, x, aI, aJ, dZ, d0, d1, d2, lR, d3, aK, d4, aL, d5, d6 int32
	var d7, lS, d8, d9, y, aM, aN, ea, eb, ec, ed, lT, ee, aO, ef, aP int32
	var eg, eh, ei, lU, ej, ek, z, aQ, aR, el, em, en, eo, lV, ep, aS int32
	var eq, aT, er, es, lW, et, eu, A, aU, aV, ev, ew, ex, lX, ey, aW int32
	var ez, aX, eA, eB, lY, eC, eD, B, aY, aZ, eE, eF, eG, lZ, eH, a0 int32
	var eI, a1, eJ, eK, l2, eL, eM, C, a2, a3, eN, eO, eP, l3, eQ, a4 int32
	var eR, a5, eS, eT, l4, eU, eV, D, a6, a7, eW, eX, eY, l5, eZ, a8 int32
	var e0, a9, e1, e2, l6, e3, e4, E, ba, bb, e5, e6, e7, l7, e8, bc int32
	var e9, bd, fa, fb, l8, fc, fd, F, be, bf, fe, ff, fg, l9, fh, bg int32
	var fi, bh, fj, fk, ma, fl, fm, G, bi, bj, fn, fo, fp, mb, fq, bk int32
	var fr, bl, fs, ft, mc, fu, fv, H, bm, bn, fw, fx, fy, md, fz, bo int32
	var fA, bp, fB, fC, me, fD, fE, I, bq, br, fF, fG, fH, mf, fI, bs int32
	var fJ, bt, fK, fL, mg, fM, fN, J, bu, bv, fO, fP, fQ, mh, fR, bw int32
	var fS, bx, fT, fU, mi, fV, fW, K, by, bz, fX, fY, fZ, mj, f0, bA int32
	var f1, bB, f2, f3, mk, f4, f5, L, bC, bD, f6, f7, f8, ml, f9, bE int32
	var ga, bF, gb, gc, mm, gd, ge, N, bG, bH, gf, gg, gh, mn, gi, bI int32
	var gj, bJ, gk, gl, mo, gm, gn, O, bK, bL, gp, gq, gr, mp, gs, bM int32
	var gt, bN, gu, gv, mq, gw, gx, P, bO, bP, gy, gz, gA, mr, gB, bQ int32
	var gC, bR, gD, gE, ms, gF, gG, Q, bS, bT, gH, gI, gJ, mt, gK, bU int32
	var gL, bV, gM, gN, mu, gO, gP, R, bW, bX, gQ, gR, gS, mv, gT, bY int32
	var gU, bZ, gV, gW, mw, gX, gY, S, b0, b1, gZ, g0, g1, mx, g2, b2 int32
	var g3, b3, g4, g5, my, g6, g7, T, b4, b5, g8, g9, ha, mz, hb, b6 int32
	var hc, b7, hd, he, mA, hf, hg, U, b8, b9, hh, hi, hj, mB, hk, ca int32
	var hl, cb, hm, hn, mC, ho, hp, V, cc, cd, hq, hr, hs, mD, ht, ce int32
	var hu, cf, hv, hw, mE, hx, hy, W, cg, ch, hz, hA, hB, mF, hC, ci int32
	var hD, cj, hE, hF, mG, hG, hH, X, ck, cl, hI, hJ, hK, mH, hL, cm int32
	var hM, cn, hN, hO, mI, hP, hQ, co, Y, hR, cp, f, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, cq, hS, hT, hU, hV, cr, hW, hX, l, mR, mS, mT int32
	var hY, mU, mV, mW, hZ, h0, h1, h2, h3, mX, cs, h4, h5, ct, h6, h7 int32
	var mY, h8, h9, cu, Z, n, mZ, m0, m1, m2, ia, m3, m4, m5, m6, m7 int32
	var ib, ic, id, ie, m8, cv, ig, ih, cw, ii, ij, ik, m9, il, im, cx int32
	var aa, cy, na, in, nb, nc, nd, cz, ne, nf, ng, nh, cA, io, ip, iq int32
	var ir, is, ni, cB, it, iu, cC, iv, iw, ix, nj, iy, iz, cD, ab, o int32
	var iA, nk, nl, nm, iB, nn, no, np, nq, nr, iC, iD, iE, iF, iG, ns int32
	var cE, iH, iI, cF, iJ, iK, nt, iL, iM, cG, ac, cH, iN, iO, iP, p int32
	var iQ, nu, nv, nw, g, nx, iR, cI, cJ, ad, ny, h, cK, nz, ae, q int32
	var iS, af, iT, iU, nA, nB, iV, r, ag, iW, nC, iX, iY, iZ, i0, nD int32
	var cL, i1, i2, cM, i3, i4, nE, i5, i6, cN, ah, cO, i7, i8, i9, s int32
	var ja, nF, nG, nH, i, nI, jb, cP, cQ, ai, nJ, j, cR, nK, aj, t int32
	var jc, ak, jd, je, nL, nM, jf, u, al, jg, nN, jh, ji, jj, jk, nO int32
	var cS, jl, jm, cT, jn, jo, nP, jp, jq, am, cU, cV, jr, js, jt, nQ int32
	var ju, cW, jv, cX, jw, jx, jy, nR, jz, jA, cY, an, cZ, jB, jC, nS int32
	var nT, nU, jD, nV, nW, nX, jE, jF, jG, jH, jI, nY, c0, jJ, jK, c1 int32
	var jL, jM, nZ, jN, jO, c2, ao, c3, jP, jQ, n0, n1, n2, jR, n3, n4 int32
	var n5, jS, jT, jU, jV, n6, c4, jW, jX, c5, jY, jZ, n7, j0, j1, c6 int32
	var ap, c7, j2, j3, n8, n9, oa, j4, ob, oc, od, j5, j6, j7, j8, oe int32
	var c8, j9, ka, c9, kb, kc, kd, of, ke, kf, da, aq, kg, db, og, oh int32
	var oi, oj, ok, ol, om, on, kh, ki, kj, kk, kl, oo, dc, km, kn, dd int32
	var ko, kp, op, kq, kr, de, ar, df, oq, or, os, ks, kt, ku, kv, ot int32
	var dg, kw, kx, dh, ky, kz, kA, ou, kB, kC, di, as, kD, dj, k, ov int32
	var ow, ox, oy, oz, oA, kE, oB, oC, kF, oD, kG, kH, kI, kJ, kK, oE int32
	var dk, kL, kM, dl, kN, kO, oF, kP, kQ, dm, at, e, oG, oH, oI, oJ int32
	var kR, oK, au, oL, oM, oN, kS, oO, oP, oQ, oR, oS, oT, oU, oV, oW int32
	var kT, kU, kV, kW, oX, dn, kX, kY, do, kZ, k0, k1, oY, k2, k3, av int32
	var dp, k4, oZ, k5, o0, o1, k6, k7, k8, k9, la, o2, lb, dq, lc, dr int32
	var ld, le, o3, lf, lg, ds, aw, dt, lh, li, o4, o5, o6, lj, o7, o8 int32
	var o9, lk, ll, lm, ln, pa, du, lo, lp, dv, lq, lr, ls, pb, lt, lu int32
	var dw, ax, dx, lv, lw, pc, pd, pe, lx, pf, pg, ph, ly, lz, lA, lB int32
	var lC, pi, dy, lD, lE, lF, pj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mL, mO, mT, mW, m2, m7, nd, nm, nr, nU, nX, n2, n5, oa, od, ok
	_, _, _, _, _, _, _, _, _, _, _, _ = on, ox, oA, oJ, oN, oQ, oT, oW, o6, o9, pe, ph
	dz = 0
	lG = m.G0
	d = lG - 48
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(dz)
	lH = 259
	*(*uint16)(unsafe.Add(a, uint32(d)+33)) = uint16(lH)
	lI = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(lI)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25399660
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = lK
	dA = dz
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch lL {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	case 18:
		goto D
	case 19:
		goto E
	case 20:
		goto F
	case 21:
		goto G
	case 22:
		goto H
	case 23:
		goto I
	case 24:
		goto J
	case 25:
		goto K
	case 26:
		goto L
	case 27:
		goto M
	case 28:
		goto N
	case 29:
		goto O
	case 30:
		goto P
	case 31:
		goto Q
	case 32:
		goto R
	case 33:
		goto S
	case 34:
		goto T
	case 35:
		goto U
	case 36:
		goto V
	case 37:
		goto W
	case 38:
		goto X
	case 39:
		goto Y
	case 40:
		goto Z
	case 41:
		goto aa
	case 42:
		goto ab
	case 43:
		goto ac
	case 44:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8588202
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = d + 48
	m.StepsLeft = b
	return lE << 8
a:
	lE = dA + 1
	lF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lF != pj {
		c = lF
		dA = lE
		goto k
	}
	goto ag
ad:
	lp = 32
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if dv&65535 == lp {
		goto ah
	}
	lt = lp
	lu = dv
ai:
	dw = lt
	ax = lu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = c + dw&65535
	lv = *(*int32)(unsafe.Add(a, uint32(dx)))
	if lv&32 == 0 {
		goto ak
	}
	lx = 8505363
al:
	pf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+24))
	m.StepsLeft = b - 1
	ph = m.T0[pg].(func(*base.Module, int32, int32, int32) int32)(m, d+8, dx+12, lx)
	a = m.M
	b = m.StepsLeft
am:
	ly = dw + 16
	lz = 65535
	lA = ly & lz
	if base.B2i32(4095 < uint32(lA))|base.B2i32(lA != ax&lz) == 0 {
		goto an
	}
	dy = ly
	lD = ax
ao:
	if dy&65535 != 4096 {
		dw = dy
		ax = lD
		goto aj
	}
	goto a
ac:
	lc = 32
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if dr&65535 == lc {
		goto ap
	}
	lf = lc
	lg = dr
aq:
	ds = lf
	aw = lg
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = c + ds&65535
	lh = *(*int32)(unsafe.Add(a, uint32(dt)))
	if lh&32 == 0 {
		goto as
	}
	lj = 8505363
at:
	o7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+24))
	m.StepsLeft = b - 1
	o9 = m.T0[o8].(func(*base.Module, int32, int32, int32) int32)(m, d+8, dt+12, lj)
	a = m.M
	b = m.StepsLeft
au:
	lk = ds + 32
	ll = 65535
	lm = lk & ll
	if base.B2i32(4095 < uint32(lm))|base.B2i32(lm != aw&ll) == 0 {
		goto av
	}
	du = lk
	lo = aw
aw:
	if du&65535 != 4096 {
		ds = du
		aw = lo
		goto ar
	}
	goto a
ab:
	kY = 32
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if do&65535 == kY {
		goto ax
	}
	k2 = do
	k3 = kY
ay:
	av = k2
	dp = k3
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = c + dp&65535
	oZ = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if 3 <= uint32(oZ) {
		goto aA
	}
aB:
	k6 = dp + 16
	k7 = 65535
	k8 = k6 & k7
	if base.B2i32(4095 < uint32(k8))|base.B2i32(k8 != av&k7) == 0 {
		goto aC
	}
	lb = av
	dq = k6
aD:
	if dq&65535 != 4096 {
		av = lb
		dp = dq
		goto az
	}
	goto a
aa:
	kM = 64
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if dl&65535 == kM {
		goto aE
	}
	kP = kM
	kQ = dl
aF:
	dm = kP
	at = kQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + dm&65535
	oG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+24))
	m.StepsLeft = b - 1
	oJ = m.T0[oI].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8519920)
	a = m.M
	b = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	oK = *(*int32)(unsafe.Add(a, uint32(e)))
	if kR != oK {
		goto aH
	}
aI:
	au = d + 8
	oL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+24))
	m.StepsLeft = b - 1
	oN = m.T0[oM].(func(*base.Module, int32, int32, int32) int32)(m, au, e+20, 8477795)
	a = m.M
	b = m.StepsLeft
	kS = 8519358
	oO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	m.StepsLeft = b - 1
	oQ = m.T0[oP].(func(*base.Module, int32, int32, int32) int32)(m, au, e+4, kS)
	a = m.M
	b = m.StepsLeft
	oR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	m.StepsLeft = b - 1
	oT = m.T0[oS].(func(*base.Module, int32, int32, int32) int32)(m, au, e+12, kS)
	a = m.M
	b = m.StepsLeft
	oU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	m.StepsLeft = b - 1
	oW = m.T0[oV].(func(*base.Module, int32, int32, int32) int32)(m, au, e+96, 8502719)
	a = m.M
	b = m.StepsLeft
	kT = dm + 112
	kU = 65535
	kV = kT & kU
	if base.B2i32(4095 < uint32(kV))|base.B2i32(kV != at&kU) == 0 {
		goto aJ
	}
	dn = kT
	kX = at
aK:
	if dn&65535 != 4096 {
		dm = dn
		at = kX
		goto aG
	}
	goto a
Z:
	kx = 32
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if dh&65535 == kx {
		goto aL
	}
	kB = kx
	kC = dh
aM:
	di = kB
	as = kC
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 8
	dj = d + kD
	k = c + di&65535
	ov = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+20))
	m.StepsLeft = b - 1
	ox = m.T0[ow].(func(*base.Module, int32, int32, int32) int32)(m, dj, k+kD, 8508814)
	a = m.M
	b = m.StepsLeft
	oy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+8))
	m.StepsLeft = b - 1
	oA = m.T0[oz].(func(*base.Module, int32, int32, int32) int32)(m, dj, k+12, 8493045)
	a = m.M
	b = m.StepsLeft
	kE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = kE
	if kE != 0 {
		goto aO
	}
aP:
	kG = di + 16
	kH = 65535
	kI = kG & kH
	if base.B2i32(4095 < uint32(kI))|base.B2i32(kI != as&kH) == 0 {
		goto aQ
	}
	dk = kG
	kL = as
aR:
	if dk&65535 != 4096 {
		di = dk
		as = kL
		goto aN
	}
	goto a
Y:
	kn = 32
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if dd&65535 == kn {
		goto aS
	}
	kq = kn
	kr = dd
aT:
	de = kq
	ar = kr
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = c + de&65535
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(df)+29)))
	if oq&1 == 0 {
		goto aV
	}
aW:
	ks = de + 32
	kt = 65535
	ku = ks & kt
	if base.B2i32(4095 < uint32(ku))|base.B2i32(ku != ar&kt) == 0 {
		goto aX
	}
	dg = ks
	kw = ar
aY:
	if dg&65535 != 4096 {
		de = dg
		ar = kw
		goto aU
	}
	goto a
X:
	ka = 32
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9&65535 == ka {
		goto aZ
	}
	ke = ka
	kf = c9
a0:
	da = ke
	aq = kf
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = c + da&65535
	db = *(*int32)(unsafe.Add(a, uint32(kg)))
	og = *(*int32)(unsafe.Add(a, uint32(kg&-1048576)+32))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(og)+16)))
	if oh != 1 {
		goto a2
	}
	if db == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = db
	ol = *(*int32)(unsafe.Add(a, uint32(d)+8))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+24))
	m.StepsLeft = b - 1
	on = m.T0[om].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8470205)
	a = m.M
	b = m.StepsLeft
g:
	kh = da + 16
	ki = 65535
	kj = kh & ki
	if base.B2i32(4095 < uint32(kj))|base.B2i32(kj != aq&ki) == 0 {
		goto a3
	}
	dc = kh
	km = aq
a4:
	if dc&65535 != 4096 {
		da = dc
		aq = km
		goto a1
	}
	goto a
W:
	jX = 40
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5&65535 == jX {
		goto a5
	}
	j0 = jX
	j1 = c5
a6:
	c6 = j0
	ap = j1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = c + c6&65535
	j2 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if j2&32 == 0 {
		goto a8
	}
	j4 = 8505363
a9:
	ob = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+24))
	m.StepsLeft = b - 1
	od = m.T0[oc].(func(*base.Module, int32, int32, int32) int32)(m, d+8, c7+12, j4)
	a = m.M
	b = m.StepsLeft
ba:
	j5 = c6 + 24
	j6 = 65535
	j7 = j5 & j6
	if base.B2i32(4095 < uint32(j7))|base.B2i32(j7 != ap&j6) == 0 {
		goto bb
	}
	c8 = j5
	j9 = ap
bc:
	if c8&65535 != 4096 {
		c6 = c8
		ap = j9
		goto a7
	}
	goto a
V:
	jK = 32
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c1&65535 == jK {
		goto bd
	}
	jN = jK
	jO = c1
be:
	c2 = jN
	ao = jO
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = c + c2&65535
	jP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if jP&32 == 0 {
		goto bg
	}
	jR = 8505363
bh:
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+24))
	m.StepsLeft = b - 1
	n5 = m.T0[n4].(func(*base.Module, int32, int32, int32) int32)(m, d+8, c3+12, jR)
	a = m.M
	b = m.StepsLeft
bi:
	jS = c2 + 32
	jT = 65535
	jU = jS & jT
	if base.B2i32(4095 < uint32(jU))|base.B2i32(jU != ao&jT) == 0 {
		goto bj
	}
	c4 = jS
	jW = ao
bk:
	if c4&65535 != 4096 {
		c2 = c4
		ao = jW
		goto bf
	}
	goto a
U:
	jv = 32
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if cX&65535 == jv {
		goto bl
	}
	jz = jv
	jA = cX
bm:
	cY = jz
	an = jA
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = c + cY&65535
	jB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if jB&32 == 0 {
		goto bo
	}
	jD = 8505363
bp:
	nV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+24))
	m.StepsLeft = b - 1
	nX = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, d+8, cZ+12, jD)
	a = m.M
	b = m.StepsLeft
bq:
	jE = cY + 16
	jF = 65535
	jG = jE & jF
	if base.B2i32(4095 < uint32(jG))|base.B2i32(jG != an&jF) == 0 {
		goto br
	}
	c0 = jE
	jJ = an
bs:
	if c0&65535 != 4096 {
		cY = c0
		an = jJ
		goto bn
	}
	goto a
T:
	jm = 48
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT&65535 == jm {
		goto bt
	}
	jp = cT
	jq = jm
bu:
	am = jp
	cU = jq
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 65535
	m.StepsLeft = b - 1
	Fn3446(m, c+cU&cV, d+8)
	a = m.M
	b = m.StepsLeft
	jr = cU + 88
	js = jr & cV
	if base.B2i32(4095 < uint32(js))|base.B2i32(js != am&cV) == 0 {
		goto bw
	}
	ju = am
	cW = jr
bx:
	if cW&65535 != 4096 {
		am = ju
		cU = cW
		goto bv
	}
	goto a
S:
	i2 = 48
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM&65535 == i2 {
		goto by
	}
	i5 = i2
	i6 = cM
bz:
	cN = i5
	ah = i6
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = c + cN&65535
	i7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if i7&8 != 0 {
		goto bB
	}
	i8 = 76
bC:
	i9 = cO + i8
	s = *(*int32)(unsafe.Add(a, uint32(i9)))
	if s == 0 {
		goto c
	}
	if i7&128 == 0 {
		goto bD
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+8))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i != 0 {
		goto bE
	}
	jb = 0
bF:
	cP = jb << 2
	cQ = i + cP
	ai = cQ + cP
	if i == 0 {
		goto bG
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(nJ) {
		aj = i
		t = cQ
		goto e
	}
	j = i + 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = j + cP
	if uint32(ai) <= uint32(cR) {
		aj = j
		t = cR
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(nK) < 2 {
		j = j + 4
		goto bH
	}
	aj = j
	t = cR
e:
	if t == ai {
		goto c
	}
	jc = aj
	ak = t
bI:
	ay++
	if ay&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ak)))
	je = jd & -8
	nL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(je)))))
	if nL&1 != 0 {
		goto bJ
	}
bK:
	jf = 4
	u = ak + jf
	al = jc + jf
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(u) {
		goto bM
	}
	jg = 4
	nN = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(nN) < 2 {
		u = u + jg
		al = al + jg
		goto bL
	}
bM:
	if u != ai {
		jc = al
		ak = u
		goto bI
	}
c:
	m.StepsLeft = b - 1
	Fn3446(m, cO, d+8)
	a = m.M
	b = m.StepsLeft
	jh = cN + 88
	ji = 65535
	jj = jh & ji
	if base.B2i32(4095 < uint32(jj))|base.B2i32(jj != ah&ji) == 0 {
		goto bN
	}
	cS = jh
	jl = ah
bO:
	if cS&65535 != 4096 {
		cN = cS
		ah = jl
		goto bA
	}
	goto a
R:
	iI = 64
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if cF&65535 == iI {
		goto bP
	}
	iL = iI
	iM = cF
bQ:
	cG = iL
	ac = iM
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = c + cG&65535
	iN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if iN&8 != 0 {
		goto bS
	}
	iO = 76
bT:
	iP = cH + iO
	p = *(*int32)(unsafe.Add(a, uint32(iP)))
	if p == 0 {
		goto d
	}
	if iN&128 == 0 {
		goto bU
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+8))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if g != 0 {
		goto bV
	}
	iR = 0
bW:
	cI = iR << 2
	cJ = g + cI
	ad = cJ + cI
	if g == 0 {
		goto bX
	}
	ny = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(ny) {
		ae = g
		q = cJ
		goto f
	}
	h = g + 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = h + cI
	if uint32(ad) <= uint32(cK) {
		ae = h
		q = cK
		goto f
	}
	nz = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(nz) < 2 {
		h = h + 4
		goto bY
	}
	ae = h
	q = cK
f:
	if q == ad {
		goto d
	}
	iS = ae
	af = q
bZ:
	ay++
	if ay&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	iU = iT & -8
	nA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iU)))))
	if nA&1 != 0 {
		goto b0
	}
b1:
	iV = 4
	r = af + iV
	ag = iS + iV
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(r) {
		goto b3
	}
	iW = 4
	nC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(nC) < 2 {
		r = r + iW
		ag = ag + iW
		goto b2
	}
b3:
	if r != ad {
		iS = ag
		af = r
		goto bZ
	}
d:
	m.StepsLeft = b - 1
	Fn3446(m, cH, d+8)
	a = m.M
	b = m.StepsLeft
	iX = cG - -64
	iY = 65535
	iZ = iX & iY
	if base.B2i32(4095 < uint32(iZ))|base.B2i32(iZ != ac&iY) == 0 {
		goto b4
	}
	cL = iX
	i1 = ac
b5:
	if cL&65535 != 4096 {
		cG = cL
		ac = i1
		goto bR
	}
	goto a
Q:
	iu = 32
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&65535 == iu {
		goto b6
	}
	iy = iu
	iz = cC
b7:
	cD = iy
	ab = iz
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + cD&65535
	iA = *(*int32)(unsafe.Add(a, uint32(o)))
	if iA == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iA
	nk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	m.StepsLeft = b - 1
	nm = m.T0[nl].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8457397)
	a = m.M
	b = m.StepsLeft
	iB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	nn = *(*int32)(unsafe.Add(a, uint32(o)))
	if iB == nn {
		goto h
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(iB))
h:
	no = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if no != 0 {
		goto b9
	}
ca:
	iC = cD + 16
	iD = 65535
	iE = iC & iD
	if base.B2i32(4095 < uint32(iE))|base.B2i32(iE != ab&iD) == 0 {
		goto cb
	}
	cE = iC
	iH = ab
cc:
	if cE&65535 != 4096 {
		cD = cE
		ab = iH
		goto b8
	}
	goto a
P:
	ih = 32
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&65535 == ih {
		goto cd
	}
	il = ih
	im = cw
ce:
	cx = il
	aa = im
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = c + cx&65535
	na = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	in = *(*int32)(unsafe.Add(a, uint32(na)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = in
	if in != 0 {
		goto cg
	}
ch:
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if uint32(cz) < 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cz
	ne = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+12))
	m.StepsLeft = b - 1
	ng = m.T0[nf].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8468096)
	a = m.M
	b = m.StepsLeft
	nh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ng != 0 {
		goto ci
	}
	cA = 0
cj:
	if cz == cA {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = cA
i:
	io = cx + 16
	ip = 65535
	iq = io & ip
	if base.B2i32(4095 < uint32(iq))|base.B2i32(iq != aa&ip) == 0 {
		goto ck
	}
	cB = io
	it = aa
cl:
	if cB&65535 != 4096 {
		cx = cB
		aa = it
		goto cf
	}
	goto a
O:
	h5 = 40
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if ct&65535 == h5 {
		goto cm
	}
	h8 = h5
	h9 = ct
cn:
	cu = h8
	Z = h9
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = c + cu&65535
	mZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m.StepsLeft = b - 1
	m2 = m.T0[m1].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8505363)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if ia != m3 {
		goto cp
	}
cq:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if m4&16 != 0 {
		goto cr
	}
cs:
	ib = cu + 24
	ic = 65535
	id = ib & ic
	if base.B2i32(4095 < uint32(id))|base.B2i32(id != Z&ic) == 0 {
		goto ct
	}
	cv = ib
	ig = Z
cu:
	if cv&65535 != 4096 {
		cu = cv
		Z = ig
		goto co
	}
	goto a
N:
	hM = 64
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn&65535 == hM {
		goto cv
	}
	hP = hM
	hQ = cn
cw:
	co = hP
	Y = hQ
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = 8
	cp = d + hR
	f = c + co&65535
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	m.StepsLeft = b - 1
	mL = m.T0[mK].(func(*base.Module, int32, int32, int32) int32)(m, cp, f+hR, 8471142)
	a = m.M
	b = m.StepsLeft
	mM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	m.StepsLeft = b - 1
	mO = m.T0[mN].(func(*base.Module, int32, int32, int32) int32)(m, cp, f+12, 8429445)
	a = m.M
	b = m.StepsLeft
	mP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+48))
	m.StepsLeft = b - 1
	m.T0[mQ].(func(*base.Module, int32, int32, int32, int32))(m, d+40, cp, f+48, 8536707)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cq == 0 {
		goto j
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if hS == 0 {
		goto j
	}
	hT = cq + 8
	if hT != 0 {
		goto cy
	}
	hU = 4
cz:
	hV = hS
	cr = hU
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, d+8, cr)
	a = m.M
	b = m.StepsLeft
	hW = hV - 1
	if hW != 0 {
		hV = hW
		cr = cr + 4
		goto cA
	}
j:
	hX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = hX & -4
	switch hX&3 - 1 {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2:
		goto b
	default:
	}
	m.StepsLeft = b - 1
	Fn4975(m, l, d+8)
	a = m.M
	b = m.StepsLeft
b:
	h0 = co + 56
	h1 = 65535
	h2 = h0 & h1
	if base.B2i32(4095 < uint32(h2))|base.B2i32(h2 != Y&h1) == 0 {
		goto cD
	}
	cs = h0
	h4 = Y
cE:
	if cs&65535 != 4096 {
		co = cs
		Y = h4
		goto cx
	}
	goto a
M:
	hD = 64
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&65535 == hD {
		goto cF
	}
	hG = cj
	hH = hD
cG:
	X = hG
	ck = hH
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+ck&cl, d+8)
	a = m.M
	b = m.StepsLeft
	hI = ck + 144
	hJ = hI & cl
	if base.B2i32(4095 < uint32(hJ))|base.B2i32(hJ != X&cl) == 0 {
		goto cI
	}
	hL = X
	cm = hI
cJ:
	if cm&65535 != 4096 {
		X = hL
		ck = cm
		goto cH
	}
	goto a
L:
	hu = 64
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&65535 == hu {
		goto cK
	}
	hx = cf
	hy = hu
cL:
	W = hx
	cg = hy
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+cg&ch, d+8)
	a = m.M
	b = m.StepsLeft
	hz = cg + 144
	hA = hz & ch
	if base.B2i32(4095 < uint32(hA))|base.B2i32(hA != W&ch) == 0 {
		goto cN
	}
	hC = W
	ci = hz
cO:
	if ci&65535 != 4096 {
		W = hC
		cg = ci
		goto cM
	}
	goto a
K:
	hl = 64
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&65535 == hl {
		goto cP
	}
	ho = cb
	hp = hl
cQ:
	V = ho
	cc = hp
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+cc&cd, d+8)
	a = m.M
	b = m.StepsLeft
	hq = cc + 144
	hr = hq & cd
	if base.B2i32(4095 < uint32(hr))|base.B2i32(hr != V&cd) == 0 {
		goto cS
	}
	ht = V
	ce = hq
cT:
	if ce&65535 != 4096 {
		V = ht
		cc = ce
		goto cR
	}
	goto a
J:
	hc = 64
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7&65535 == hc {
		goto cU
	}
	hf = b7
	hg = hc
cV:
	U = hf
	b8 = hg
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+b8&b9, d+8)
	a = m.M
	b = m.StepsLeft
	hh = b8 + 144
	hi = hh & b9
	if base.B2i32(4095 < uint32(hi))|base.B2i32(hi != U&b9) == 0 {
		goto cX
	}
	hk = U
	ca = hh
cY:
	if ca&65535 != 4096 {
		U = hk
		b8 = ca
		goto cW
	}
	goto a
I:
	g3 = 64
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b3&65535 == g3 {
		goto cZ
	}
	g6 = b3
	g7 = g3
c0:
	T = g6
	b4 = g7
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+b4&b5, d+8)
	a = m.M
	b = m.StepsLeft
	g8 = b4 + 112
	g9 = g8 & b5
	if base.B2i32(4095 < uint32(g9))|base.B2i32(g9 != T&b5) == 0 {
		goto c2
	}
	hb = T
	b6 = g8
c3:
	if b6&65535 != 4096 {
		T = hb
		b4 = b6
		goto c1
	}
	goto a
H:
	gU = 64
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&65535 == gU {
		goto c4
	}
	gX = bZ
	gY = gU
c5:
	S = gX
	b0 = gY
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+b0&b1, d+8)
	a = m.M
	b = m.StepsLeft
	gZ = b0 + 112
	g0 = gZ & b1
	if base.B2i32(4095 < uint32(g0))|base.B2i32(g0 != S&b1) == 0 {
		goto c7
	}
	g2 = S
	b2 = gZ
c8:
	if b2&65535 != 4096 {
		S = g2
		b0 = b2
		goto c6
	}
	goto a
G:
	gL = 64
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV&65535 == gL {
		goto c9
	}
	gO = bV
	gP = gL
da:
	R = gO
	bW = gP
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bW&bX, d+8)
	a = m.M
	b = m.StepsLeft
	gQ = bW + 112
	gR = gQ & bX
	if base.B2i32(4095 < uint32(gR))|base.B2i32(gR != R&bX) == 0 {
		goto dc
	}
	gT = R
	bY = gQ
dd:
	if bY&65535 != 4096 {
		R = gT
		bW = bY
		goto db
	}
	goto a
F:
	gC = 64
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&65535 == gC {
		goto de
	}
	gF = bR
	gG = gC
df:
	Q = gF
	bS = gG
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bS&bT, d+8)
	a = m.M
	b = m.StepsLeft
	gH = bS + 112
	gI = gH & bT
	if base.B2i32(4095 < uint32(gI))|base.B2i32(gI != Q&bT) == 0 {
		goto dh
	}
	gK = Q
	bU = gH
di:
	if bU&65535 != 4096 {
		Q = gK
		bS = bU
		goto dg
	}
	goto a
E:
	gt = 96
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&65535 == gt {
		goto dj
	}
	gw = bN
	gx = gt
dk:
	P = gw
	bO = gx
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bO&bP, d+8)
	a = m.M
	b = m.StepsLeft
	gy = bO + 80
	gz = gy & bP
	if base.B2i32(4095 < uint32(gz))|base.B2i32(gz != P&bP) == 0 {
		goto dm
	}
	gB = P
	bQ = gy
dn:
	if bQ&65535 != 4096 {
		P = gB
		bO = bQ
		goto dl
	}
	goto a
D:
	gj = 96
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ&65535 == gj {
		goto do
	}
	gm = bJ
	gn = gj
dp:
	O = gm
	bK = gn
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bK&bL, d+8)
	a = m.M
	b = m.StepsLeft
	gp = bK + 80
	gq = gp & bL
	if base.B2i32(4095 < uint32(gq))|base.B2i32(gq != O&bL) == 0 {
		goto dr
	}
	gs = O
	bM = gp
ds:
	if bM&65535 != 4096 {
		O = gs
		bK = bM
		goto dq
	}
	goto a
C:
	ga = 96
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if bF&65535 == ga {
		goto dt
	}
	gd = bF
	ge = ga
du:
	N = gd
	bG = ge
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bG&bH, d+8)
	a = m.M
	b = m.StepsLeft
	gf = bG + 80
	gg = gf & bH
	if base.B2i32(4095 < uint32(gg))|base.B2i32(gg != N&bH) == 0 {
		goto dw
	}
	gi = N
	bI = gf
dx:
	if bI&65535 != 4096 {
		N = gi
		bG = bI
		goto dv
	}
	goto a
B:
	f1 = 96
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&65535 == f1 {
		goto dy
	}
	f4 = bB
	f5 = f1
dz:
	L = f4
	bC = f5
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bC&bD, d+8)
	a = m.M
	b = m.StepsLeft
	f6 = bC + 80
	f7 = f6 & bD
	if base.B2i32(4095 < uint32(f7))|base.B2i32(f7 != L&bD) == 0 {
		goto dB
	}
	f9 = L
	bE = f6
dC:
	if bE&65535 != 4096 {
		L = f9
		bC = bE
		goto dA
	}
	goto a
A:
	fS = 64
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&65535 == fS {
		goto dD
	}
	fV = bx
	fW = fS
dE:
	K = fV
	by = fW
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+by&bz, d+8)
	a = m.M
	b = m.StepsLeft
	fX = by - -64
	fY = fX & bz
	if base.B2i32(4095 < uint32(fY))|base.B2i32(fY != K&bz) == 0 {
		goto dG
	}
	f0 = K
	bA = fX
dH:
	if bA&65535 != 4096 {
		K = f0
		by = bA
		goto dF
	}
	goto a
z:
	fJ = 64
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&65535 == fJ {
		goto dI
	}
	fM = bt
	fN = fJ
dJ:
	J = fM
	bu = fN
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bu&bv, d+8)
	a = m.M
	b = m.StepsLeft
	fO = bu - -64
	fP = fO & bv
	if base.B2i32(4095 < uint32(fP))|base.B2i32(fP != J&bv) == 0 {
		goto dL
	}
	fR = J
	bw = fO
dM:
	if bw&65535 != 4096 {
		J = fR
		bu = bw
		goto dK
	}
	goto a
y:
	fA = 64
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&65535 == fA {
		goto dN
	}
	fD = bp
	fE = fA
dO:
	I = fD
	bq = fE
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bq&br, d+8)
	a = m.M
	b = m.StepsLeft
	fF = bq - -64
	fG = fF & br
	if base.B2i32(4095 < uint32(fG))|base.B2i32(fG != I&br) == 0 {
		goto dQ
	}
	fI = I
	bs = fF
dR:
	if bs&65535 != 4096 {
		I = fI
		bq = bs
		goto dP
	}
	goto a
x:
	fr = 64
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl&65535 == fr {
		goto dS
	}
	fu = bl
	fv = fr
dT:
	H = fu
	bm = fv
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bm&bn, d+8)
	a = m.M
	b = m.StepsLeft
	fw = bm - -64
	fx = fw & bn
	if base.B2i32(4095 < uint32(fx))|base.B2i32(fx != H&bn) == 0 {
		goto dV
	}
	fz = H
	bo = fw
dW:
	if bo&65535 != 4096 {
		H = fz
		bm = bo
		goto dU
	}
	goto a
w:
	fi = 64
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&65535 == fi {
		goto dX
	}
	fl = bh
	fm = fi
dY:
	G = fl
	bi = fm
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+bi&bj, d+8)
	a = m.M
	b = m.StepsLeft
	fn = bi + 48
	fo = fn & bj
	if base.B2i32(4095 < uint32(fo))|base.B2i32(fo != G&bj) == 0 {
		goto d0
	}
	fq = G
	bk = fn
d1:
	if bk&65535 != 4096 {
		G = fq
		bi = bk
		goto dZ
	}
	goto a
v:
	e9 = 64
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&65535 == e9 {
		goto d2
	}
	fc = bd
	fd = e9
d3:
	F = fc
	be = fd
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+be&bf, d+8)
	a = m.M
	b = m.StepsLeft
	fe = be + 48
	ff = fe & bf
	if base.B2i32(4095 < uint32(ff))|base.B2i32(ff != F&bf) == 0 {
		goto d5
	}
	fh = F
	bg = fe
d6:
	if bg&65535 != 4096 {
		F = fh
		be = bg
		goto d4
	}
	goto a
u:
	e0 = 64
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&65535 == e0 {
		goto d7
	}
	e3 = a9
	e4 = e0
d8:
	E = e3
	ba = e4
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+ba&bb, d+8)
	a = m.M
	b = m.StepsLeft
	e5 = ba + 48
	e6 = e5 & bb
	if base.B2i32(4095 < uint32(e6))|base.B2i32(e6 != E&bb) == 0 {
		goto ea
	}
	e8 = E
	bc = e5
eb:
	if bc&65535 != 4096 {
		E = e8
		ba = bc
		goto d9
	}
	goto a
t:
	eR = 64
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&65535 == eR {
		goto ec
	}
	eU = a5
	eV = eR
ed:
	D = eU
	a6 = eV
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+a6&a7, d+8)
	a = m.M
	b = m.StepsLeft
	eW = a6 + 48
	eX = eW & a7
	if base.B2i32(4095 < uint32(eX))|base.B2i32(eX != D&a7) == 0 {
		goto ef
	}
	eZ = D
	a8 = eW
eg:
	if a8&65535 != 4096 {
		D = eZ
		a6 = a8
		goto ee
	}
	goto a
s:
	eI = 32
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&65535 == eI {
		goto eh
	}
	eL = a1
	eM = eI
ei:
	C = eL
	a2 = eM
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+a2&a3, d+8)
	a = m.M
	b = m.StepsLeft
	eN = a2 + 32
	eO = eN & a3
	if base.B2i32(4095 < uint32(eO))|base.B2i32(eO != C&a3) == 0 {
		goto ek
	}
	eQ = C
	a4 = eN
el:
	if a4&65535 != 4096 {
		C = eQ
		a2 = a4
		goto ej
	}
	goto a
r:
	ez = 32
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&65535 == ez {
		goto em
	}
	eC = aX
	eD = ez
en:
	B = eC
	aY = eD
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aY&aZ, d+8)
	a = m.M
	b = m.StepsLeft
	eE = aY + 32
	eF = eE & aZ
	if base.B2i32(4095 < uint32(eF))|base.B2i32(eF != B&aZ) == 0 {
		goto ep
	}
	eH = B
	a0 = eE
eq:
	if a0&65535 != 4096 {
		B = eH
		aY = a0
		goto eo
	}
	goto a
q:
	eq = 32
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&65535 == eq {
		goto er
	}
	et = aT
	eu = eq
es:
	A = et
	aU = eu
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aU&aV, d+8)
	a = m.M
	b = m.StepsLeft
	ev = aU + 32
	ew = ev & aV
	if base.B2i32(4095 < uint32(ew))|base.B2i32(ew != A&aV) == 0 {
		goto eu
	}
	ey = A
	aW = ev
ev:
	if aW&65535 != 4096 {
		A = ey
		aU = aW
		goto et
	}
	goto a
p:
	ef = 32
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&65535 == ef {
		goto ew
	}
	ej = aP
	ek = ef
ex:
	z = ej
	aQ = ek
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aQ&aR, d+8)
	a = m.M
	b = m.StepsLeft
	el = aQ + 16
	em = el & aR
	if base.B2i32(4095 < uint32(em))|base.B2i32(em != z&aR) == 0 {
		goto ez
	}
	ep = z
	aS = el
eA:
	if aS&65535 != 4096 {
		z = ep
		aQ = aS
		goto ey
	}
	goto a
o:
	d4 = 32
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&65535 == d4 {
		goto eB
	}
	d8 = aL
	d9 = d4
eC:
	y = d8
	aM = d9
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aM&aN, d+8)
	a = m.M
	b = m.StepsLeft
	ea = aM + 16
	eb = ea & aN
	if base.B2i32(4095 < uint32(eb))|base.B2i32(eb != y&aN) == 0 {
		goto eE
	}
	ee = y
	aO = ea
eF:
	if aO&65535 != 4096 {
		y = ee
		aM = aO
		goto eD
	}
	goto a
n:
	dT = 32
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&65535 == dT {
		goto eG
	}
	dX = aH
	dY = dT
eH:
	x = dX
	aI = dY
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aI&aJ, d+8)
	a = m.M
	b = m.StepsLeft
	dZ = aI + 16
	d0 = dZ & aJ
	if base.B2i32(4095 < uint32(d0))|base.B2i32(d0 != x&aJ) == 0 {
		goto eJ
	}
	d3 = x
	aK = dZ
eK:
	if aK&65535 != 4096 {
		x = d3
		aI = aK
		goto eI
	}
	goto a
m:
	dK = 64
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&65535 == dK {
		goto eL
	}
	dN = aD
	dO = dK
eM:
	w = dN
	aE = dO
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aE&aF, d+8)
	a = m.M
	b = m.StepsLeft
	dP = aE + 72
	dQ = dP & aF
	if base.B2i32(4095 < uint32(dQ))|base.B2i32(dQ != w&aF) == 0 {
		goto eO
	}
	dS = w
	aG = dP
eP:
	if aG&65535 != 4096 {
		w = dS
		aE = aG
		goto eN
	}
	goto a
l:
	dB = 64
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&65535 == dB {
		goto eQ
	}
	dE = az
	dF = dB
eR:
	v = dE
	aA = dF
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 65535
	m.StepsLeft = b - 1
	Fn6880(m, c+aA&aB, d+8)
	a = m.M
	b = m.StepsLeft
	dG = aA + 48
	dH = dG & aB
	if base.B2i32(4095 < uint32(dH))|base.B2i32(dH != v&aB) == 0 {
		goto eT
	}
	dJ = v
	aC = dG
eU:
	if aC&65535 != 4096 {
		v = dJ
		aA = aC
		goto eS
	}
	goto a
eQ:
	dC = int32(uint32(az) >> 16)
	dD = dC + 48
	if dD&65535 == 4096 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c+dC)))
	dE = lM
	dF = dD
	goto eR
eT:
	dI = int32(uint32(v) >> 16)
	lN = *(*int32)(unsafe.Add(a, uint32(c+dI)))
	dJ = lN
	aC = dI + 48
	goto eU
eL:
	dL = int32(uint32(aD) >> 16)
	dM = dL + 72
	if dM&65535 == 4096 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c+dL)))
	dN = lO
	dO = dM
	goto eM
eO:
	dR = int32(uint32(w) >> 16)
	lP = *(*int32)(unsafe.Add(a, uint32(c+dR)))
	dS = lP
	aG = dR + 72
	goto eP
eG:
	dU = 16
	dV = int32(uint32(aH) >> (uint(dU) % 32))
	dW = dV + dU
	if dW&65535 == 4096 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c+dV)))
	dX = lQ
	dY = dW
	goto eH
eJ:
	d1 = 16
	d2 = int32(uint32(x) >> (uint(d1) % 32))
	lR = *(*int32)(unsafe.Add(a, uint32(c+d2)))
	d3 = lR
	aK = d2 + d1
	goto eK
eB:
	d5 = 16
	d6 = int32(uint32(aL) >> (uint(d5) % 32))
	d7 = d6 + d5
	if d7&65535 == 4096 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c+d6)))
	d8 = lS
	d9 = d7
	goto eC
eE:
	ec = 16
	ed = int32(uint32(y) >> (uint(ec) % 32))
	lT = *(*int32)(unsafe.Add(a, uint32(c+ed)))
	ee = lT
	aO = ed + ec
	goto eF
ew:
	eg = 16
	eh = int32(uint32(aP) >> (uint(eg) % 32))
	ei = eh + eg
	if ei&65535 == 4096 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c+eh)))
	ej = lU
	ek = ei
	goto ex
ez:
	en = 16
	eo = int32(uint32(z) >> (uint(en) % 32))
	lV = *(*int32)(unsafe.Add(a, uint32(c+eo)))
	ep = lV
	aS = eo + en
	goto eA
er:
	er = int32(uint32(aT) >> 16)
	es = er + 32
	if es&65535 == 4096 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c+er)))
	et = lW
	eu = es
	goto es
eu:
	ex = int32(uint32(A) >> 16)
	lX = *(*int32)(unsafe.Add(a, uint32(c+ex)))
	ey = lX
	aW = ex + 32
	goto ev
em:
	eA = int32(uint32(aX) >> 16)
	eB = eA + 32
	if eB&65535 == 4096 {
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c+eA)))
	eC = lY
	eD = eB
	goto en
ep:
	eG = int32(uint32(B) >> 16)
	lZ = *(*int32)(unsafe.Add(a, uint32(c+eG)))
	eH = lZ
	a0 = eG + 32
	goto eq
eh:
	eJ = int32(uint32(a1) >> 16)
	eK = eJ + 32
	if eK&65535 == 4096 {
		goto a
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(c+eJ)))
	eL = l2
	eM = eK
	goto ei
ek:
	eP = int32(uint32(C) >> 16)
	l3 = *(*int32)(unsafe.Add(a, uint32(c+eP)))
	eQ = l3
	a4 = eP + 32
	goto el
ec:
	eS = int32(uint32(a5) >> 16)
	eT = eS + 48
	if eT&65535 == 4096 {
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c+eS)))
	eU = l4
	eV = eT
	goto ed
ef:
	eY = int32(uint32(D) >> 16)
	l5 = *(*int32)(unsafe.Add(a, uint32(c+eY)))
	eZ = l5
	a8 = eY + 48
	goto eg
d7:
	e1 = int32(uint32(a9) >> 16)
	e2 = e1 + 48
	if e2&65535 == 4096 {
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c+e1)))
	e3 = l6
	e4 = e2
	goto d8
ea:
	e7 = int32(uint32(E) >> 16)
	l7 = *(*int32)(unsafe.Add(a, uint32(c+e7)))
	e8 = l7
	bc = e7 + 48
	goto eb
d2:
	fa = int32(uint32(bd) >> 16)
	fb = fa + 48
	if fb&65535 == 4096 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c+fa)))
	fc = l8
	fd = fb
	goto d3
d5:
	fg = int32(uint32(F) >> 16)
	l9 = *(*int32)(unsafe.Add(a, uint32(c+fg)))
	fh = l9
	bg = fg + 48
	goto d6
dX:
	fj = int32(uint32(bh) >> 16)
	fk = fj + 48
	if fk&65535 == 4096 {
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c+fj)))
	fl = ma
	fm = fk
	goto dY
d0:
	fp = int32(uint32(G) >> 16)
	mb = *(*int32)(unsafe.Add(a, uint32(c+fp)))
	fq = mb
	bk = fp + 48
	goto d1
dS:
	fs = int32(uint32(bl) >> 16)
	ft = fs - -64
	if ft&65535 == 4096 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c+fs)))
	fu = mc
	fv = ft
	goto dT
dV:
	fy = int32(uint32(H) >> 16)
	md = *(*int32)(unsafe.Add(a, uint32(c+fy)))
	fz = md
	bo = fy - -64
	goto dW
dN:
	fB = int32(uint32(bp) >> 16)
	fC = fB - -64
	if fC&65535 == 4096 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(c+fB)))
	fD = me
	fE = fC
	goto dO
dQ:
	fH = int32(uint32(I) >> 16)
	mf = *(*int32)(unsafe.Add(a, uint32(c+fH)))
	fI = mf
	bs = fH - -64
	goto dR
dI:
	fK = int32(uint32(bt) >> 16)
	fL = fK - -64
	if fL&65535 == 4096 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c+fK)))
	fM = mg
	fN = fL
	goto dJ
dL:
	fQ = int32(uint32(J) >> 16)
	mh = *(*int32)(unsafe.Add(a, uint32(c+fQ)))
	fR = mh
	bw = fQ - -64
	goto dM
dD:
	fT = int32(uint32(bx) >> 16)
	fU = fT - -64
	if fU&65535 == 4096 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c+fT)))
	fV = mi
	fW = fU
	goto dE
dG:
	fZ = int32(uint32(K) >> 16)
	mj = *(*int32)(unsafe.Add(a, uint32(c+fZ)))
	f0 = mj
	bA = fZ - -64
	goto dH
dy:
	f2 = int32(uint32(bB) >> 16)
	f3 = f2 + 80
	if f3&65535 == 4096 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c+f2)))
	f4 = mk
	f5 = f3
	goto dz
dB:
	f8 = int32(uint32(L) >> 16)
	ml = *(*int32)(unsafe.Add(a, uint32(c+f8)))
	f9 = ml
	bE = f8 + 80
	goto dC
dt:
	gb = int32(uint32(bF) >> 16)
	gc = gb + 80
	if gc&65535 == 4096 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c+gb)))
	gd = mm
	ge = gc
	goto du
dw:
	gh = int32(uint32(N) >> 16)
	mn = *(*int32)(unsafe.Add(a, uint32(c+gh)))
	gi = mn
	bI = gh + 80
	goto dx
do:
	gk = int32(uint32(bJ) >> 16)
	gl = gk + 80
	if gl&65535 == 4096 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c+gk)))
	gm = mo
	gn = gl
	goto dp
dr:
	gr = int32(uint32(O) >> 16)
	mp = *(*int32)(unsafe.Add(a, uint32(c+gr)))
	gs = mp
	bM = gr + 80
	goto ds
dj:
	gu = int32(uint32(bN) >> 16)
	gv = gu + 80
	if gv&65535 == 4096 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c+gu)))
	gw = mq
	gx = gv
	goto dk
dm:
	gA = int32(uint32(P) >> 16)
	mr = *(*int32)(unsafe.Add(a, uint32(c+gA)))
	gB = mr
	bQ = gA + 80
	goto dn
de:
	gD = int32(uint32(bR) >> 16)
	gE = gD + 112
	if gE&65535 == 4096 {
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c+gD)))
	gF = ms
	gG = gE
	goto df
dh:
	gJ = int32(uint32(Q) >> 16)
	mt = *(*int32)(unsafe.Add(a, uint32(c+gJ)))
	gK = mt
	bU = gJ + 112
	goto di
c9:
	gM = int32(uint32(bV) >> 16)
	gN = gM + 112
	if gN&65535 == 4096 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c+gM)))
	gO = mu
	gP = gN
	goto da
dc:
	gS = int32(uint32(R) >> 16)
	mv = *(*int32)(unsafe.Add(a, uint32(c+gS)))
	gT = mv
	bY = gS + 112
	goto dd
c4:
	gV = int32(uint32(bZ) >> 16)
	gW = gV + 112
	if gW&65535 == 4096 {
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c+gV)))
	gX = mw
	gY = gW
	goto c5
c7:
	g1 = int32(uint32(S) >> 16)
	mx = *(*int32)(unsafe.Add(a, uint32(c+g1)))
	g2 = mx
	b2 = g1 + 112
	goto c8
cZ:
	g4 = int32(uint32(b3) >> 16)
	g5 = g4 + 112
	if g5&65535 == 4096 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(c+g4)))
	g6 = my
	g7 = g5
	goto c0
c2:
	ha = int32(uint32(T) >> 16)
	mz = *(*int32)(unsafe.Add(a, uint32(c+ha)))
	hb = mz
	b6 = ha + 112
	goto c3
cU:
	hd = int32(uint32(b7) >> 16)
	he = hd + 144
	if he&65535 == 4096 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c+hd)))
	hf = mA
	hg = he
	goto cV
cX:
	hj = int32(uint32(U) >> 16)
	mB = *(*int32)(unsafe.Add(a, uint32(c+hj)))
	hk = mB
	ca = hj + 144
	goto cY
cP:
	hm = int32(uint32(cb) >> 16)
	hn = hm + 144
	if hn&65535 == 4096 {
		goto a
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c+hm)))
	ho = mC
	hp = hn
	goto cQ
cS:
	hs = int32(uint32(V) >> 16)
	mD = *(*int32)(unsafe.Add(a, uint32(c+hs)))
	ht = mD
	ce = hs + 144
	goto cT
cK:
	hv = int32(uint32(cf) >> 16)
	hw = hv + 144
	if hw&65535 == 4096 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c+hv)))
	hx = mE
	hy = hw
	goto cL
cN:
	hB = int32(uint32(W) >> 16)
	mF = *(*int32)(unsafe.Add(a, uint32(c+hB)))
	hC = mF
	ci = hB + 144
	goto cO
cF:
	hE = int32(uint32(cj) >> 16)
	hF = hE + 144
	if hF&65535 == 4096 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c+hE)))
	hG = mG
	hH = hF
	goto cG
cI:
	hK = int32(uint32(X) >> 16)
	mH = *(*int32)(unsafe.Add(a, uint32(c+hK)))
	hL = mH
	cm = hK + 144
	goto cJ
cv:
	hN = int32(uint32(cn) >> 16)
	hO = hN + 56
	if hO&65535 == 4096 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c+hN)))
	hP = hO
	hQ = mI
	goto cw
cy:
	hU = hT
	goto cz
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	mU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+8))
	m.StepsLeft = b - 1
	mW = m.T0[mV].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8508424)
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l == hZ {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hZ | 2
	goto b
cB:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	mR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+16))
	m.StepsLeft = b - 1
	mT = m.T0[mS].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8409743)
	a = m.M
	b = m.StepsLeft
	hY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l == hY {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hY | 1
	goto b
cD:
	h3 = int32(uint32(Y) >> 16)
	mX = *(*int32)(unsafe.Add(a, uint32(c+h3)))
	cs = h3 + 56
	h4 = mX
	goto cE
cm:
	h6 = int32(uint32(ct) >> 16)
	h7 = h6 + 24
	if h7&65535 == 4096 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c+h6)))
	h8 = h7
	h9 = mY
	goto cn
cp:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(ia))
	goto cq
cr:
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+44))
	m.StepsLeft = b - 1
	m7 = m.T0[m6].(func(*base.Module, int32, int32, int32) int32)(m, d+8, n+16, 8467042)
	a = m.M
	b = m.StepsLeft
	goto cs
ct:
	ie = int32(uint32(Z) >> 16)
	m8 = *(*int32)(unsafe.Add(a, uint32(c+ie)))
	cv = ie + 24
	ig = m8
	goto cu
cd:
	ii = 16
	ij = int32(uint32(cw) >> (uint(ii) % 32))
	ik = ij + ii
	if ik&65535 == 4096 {
		goto a
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c+ij)))
	il = ik
	im = m9
	goto ce
cg:
	nb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+12))
	m.StepsLeft = b - 1
	nd = m.T0[nc].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+36, 8483336)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	cA = nh
	goto cj
ck:
	ir = 16
	is = int32(uint32(aa) >> (uint(ir) % 32))
	ni = *(*int32)(unsafe.Add(a, uint32(c+is)))
	cB = is + ir
	it = ni
	goto cl
b6:
	iv = 16
	iw = int32(uint32(cC) >> (uint(iv) % 32))
	ix = iw + iv
	if ix&65535 == 4096 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c+iw)))
	iy = ix
	iz = nj
	goto b7
b9:
	np = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+12))
	m.StepsLeft = b - 1
	nr = m.T0[nq].(func(*base.Module, int32, int32, int32) int32)(m, d+8, o+4, 8457179)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	iF = 16
	iG = int32(uint32(ab) >> (uint(iF) % 32))
	ns = *(*int32)(unsafe.Add(a, uint32(c+iG)))
	cE = iG + iF
	iH = ns
	goto cc
bP:
	iJ = int32(uint32(cF) >> 16)
	iK = iJ - -64
	if iK&65535 == 4096 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(c+iJ)))
	iL = iK
	iM = nt
	goto bQ
bS:
	iO = 52
	goto bT
bU:
	iQ = p & -8
	nu = 0
	nv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iQ)))))
	if nv&1 == nu {
		goto d
	}
	nw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iQ)))))
	*(*int32)(unsafe.Add(a, uint32(iP))) = nw&-8 | p&7
	goto d
bV:
	iR = int32(1) << (uint(32-nx) % 32)
	goto bW
bX:
	ae = 0
	q = cJ
	goto f
b0:
	nB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iU)))))
	*(*int32)(unsafe.Add(a, uint32(af))) = nB&-8 | iT&7
	goto b1
b4:
	i0 = int32(uint32(ac) >> 16)
	nD = *(*int32)(unsafe.Add(a, uint32(c+i0)))
	cL = i0 - -64
	i1 = nD
	goto b5
by:
	i3 = int32(uint32(cM) >> 16)
	i4 = i3 + 88
	if i4&65535 == 4096 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c+i3)))
	i5 = i4
	i6 = nE
	goto bz
bB:
	i8 = 52
	goto bC
bD:
	ja = s & -8
	nF = 0
	nG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ja)))))
	if nG&1 == nF {
		goto c
	}
	nH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ja)))))
	*(*int32)(unsafe.Add(a, uint32(i9))) = nH&-8 | s&7
	goto c
bE:
	jb = int32(1) << (uint(32-nI) % 32)
	goto bF
bG:
	aj = 0
	t = cQ
	goto e
bJ:
	nM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(je)))))
	*(*int32)(unsafe.Add(a, uint32(ak))) = nM&-8 | jd&7
	goto bK
bN:
	jk = int32(uint32(ah) >> 16)
	nO = *(*int32)(unsafe.Add(a, uint32(c+jk)))
	cS = jk + 88
	jl = nO
	goto bO
bt:
	jn = int32(uint32(cT) >> 16)
	jo = jn + 88
	if jo&65535 == 4096 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c+jn)))
	jp = nP
	jq = jo
	goto bu
bw:
	jt = int32(uint32(am) >> 16)
	nQ = *(*int32)(unsafe.Add(a, uint32(c+jt)))
	ju = nQ
	cW = jt + 88
	goto bx
bl:
	jw = 16
	jx = int32(uint32(cX) >> (uint(jw) % 32))
	jy = jx + jw
	if jy&65535 == 4096 {
		goto a
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c+jx)))
	jz = jy
	jA = nR
	goto bm
bo:
	if jB&16 != 0 {
		goto bq
	}
	jC = 8
	nS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+24))
	m.StepsLeft = b - 1
	nU = m.T0[nT].(func(*base.Module, int32, int32, int32) int32)(m, d+jC, cZ+jC, 8524488)
	a = m.M
	b = m.StepsLeft
	jD = 8524476
	goto bp
br:
	jH = 16
	jI = int32(uint32(an) >> (uint(jH) % 32))
	nY = *(*int32)(unsafe.Add(a, uint32(c+jI)))
	c0 = jI + jH
	jJ = nY
	goto bs
bd:
	jL = int32(uint32(c1) >> 16)
	jM = jL + 32
	if jM&65535 == 4096 {
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c+jL)))
	jN = jM
	jO = nZ
	goto be
bg:
	if jP&16 != 0 {
		goto bi
	}
	jQ = 8
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+24))
	m.StepsLeft = b - 1
	n2 = m.T0[n1].(func(*base.Module, int32, int32, int32) int32)(m, d+jQ, c3+jQ, 8524488)
	a = m.M
	b = m.StepsLeft
	jR = 8524476
	goto bh
bj:
	jV = int32(uint32(ao) >> 16)
	n6 = *(*int32)(unsafe.Add(a, uint32(c+jV)))
	c4 = jV + 32
	jW = n6
	goto bk
a5:
	jY = int32(uint32(c5) >> 16)
	jZ = jY + 24
	if jZ&65535 == 4096 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c+jY)))
	j0 = jZ
	j1 = n7
	goto a6
a8:
	if j2&16 != 0 {
		goto ba
	}
	j3 = 8
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+24))
	m.StepsLeft = b - 1
	oa = m.T0[n9].(func(*base.Module, int32, int32, int32) int32)(m, d+j3, c7+j3, 8524488)
	a = m.M
	b = m.StepsLeft
	j4 = 8524476
	goto a9
bb:
	j8 = int32(uint32(ap) >> 16)
	oe = *(*int32)(unsafe.Add(a, uint32(c+j8)))
	c8 = j8 + 24
	j9 = oe
	goto bc
aZ:
	kb = 16
	kc = int32(uint32(c9) >> (uint(kb) % 32))
	kd = kc + kb
	if kd&65535 == 4096 {
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(c+kc)))
	ke = kd
	kf = of
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = db
	oi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+28))
	m.StepsLeft = b - 1
	ok = m.T0[oj].(func(*base.Module, int32, int32, int32) int32)(m, d+8, d+40, 8479317)
	a = m.M
	b = m.StepsLeft
	goto g
a3:
	kk = 16
	kl = int32(uint32(aq) >> (uint(kk) % 32))
	oo = *(*int32)(unsafe.Add(a, uint32(c+kl)))
	dc = kl + kk
	km = oo
	goto a4
aS:
	ko = int32(uint32(dd) >> 16)
	kp = ko + 32
	if kp&65535 == 4096 {
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(c+ko)))
	kq = kp
	kr = op
	goto aT
aV:
	or = *(*int32)(unsafe.Add(a, uint32(df)+20))
	if or != 0 {
		goto af
	}
	os = *(*int32)(unsafe.Add(a, uint32(df)+24))
	if os != 0 {
		goto ae
	}
	goto aW
aX:
	kv = int32(uint32(ar) >> 16)
	ot = *(*int32)(unsafe.Add(a, uint32(c+kv)))
	dg = kv + 32
	kw = ot
	goto aY
aL:
	ky = 16
	kz = int32(uint32(dh) >> (uint(ky) % 32))
	kA = kz + ky
	if kA&65535 == 4096 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(c+kz)))
	kB = kA
	kC = ou
	goto aM
aO:
	oB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+48))
	m.StepsLeft = b - 1
	m.T0[oC].(func(*base.Module, int32, int32, int32, int32))(m, d+40, dj, d+36, 8536499)
	a = m.M
	b = m.StepsLeft
	kF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oD = *(*int32)(unsafe.Add(a, uint32(k)))
	if kF != oD {
		goto eV
	}
eW:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 8
	m.StepsLeft = b - 1
	Fn3447(m, k, d+40)
	a = m.M
	b = m.StepsLeft
	goto aP
eV:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(kF))
	goto eW
aQ:
	kJ = 16
	kK = int32(uint32(as) >> (uint(kJ) % 32))
	oE = *(*int32)(unsafe.Add(a, uint32(c+kK)))
	dk = kK + kJ
	kL = oE
	goto aR
aE:
	kN = int32(uint32(dl) >> 16)
	kO = kN + 112
	if kO&65535 == 4096 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c+kN)))
	kP = kO
	kQ = oF
	goto aF
aH:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(kR))
	goto aI
aJ:
	kW = int32(uint32(at) >> 16)
	oX = *(*int32)(unsafe.Add(a, uint32(c+kW)))
	dn = kW + 112
	kX = oX
	goto aK
ax:
	kZ = 16
	k0 = int32(uint32(do) >> (uint(kZ) % 32))
	k1 = k0 + kZ
	if k1&65535 == 4096 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c+k0)))
	k2 = oY
	k3 = k1
	goto ay
aA:
	k5 = 8
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+48))
	m.StepsLeft = b - 1
	m.T0[o1].(func(*base.Module, int32, int32, int32, int32))(m, d+40, d+k5, k4+k5, 8538090)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	k9 = 16
	la = int32(uint32(av) >> (uint(k9) % 32))
	o2 = *(*int32)(unsafe.Add(a, uint32(c+la)))
	lb = o2
	dq = la + k9
	goto aD
ap:
	ld = int32(uint32(dr) >> 16)
	le = ld + 32
	if le&65535 == 4096 {
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c+ld)))
	lf = le
	lg = o3
	goto aq
as:
	if lh&16 != 0 {
		goto au
	}
	li = 8
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+24))
	m.StepsLeft = b - 1
	o6 = m.T0[o5].(func(*base.Module, int32, int32, int32) int32)(m, d+li, dt+li, 8524488)
	a = m.M
	b = m.StepsLeft
	lj = 8524476
	goto at
av:
	ln = int32(uint32(aw) >> 16)
	pa = *(*int32)(unsafe.Add(a, uint32(c+ln)))
	du = ln + 32
	lo = pa
	goto aw
ah:
	lq = 16
	lr = int32(uint32(dv) >> (uint(lq) % 32))
	ls = lr + lq
	if ls&65535 == 4096 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c+lr)))
	lt = ls
	lu = pb
	goto ai
ak:
	if lv&16 != 0 {
		goto am
	}
	lw = 8
	pc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+24))
	m.StepsLeft = b - 1
	pe = m.T0[pd].(func(*base.Module, int32, int32, int32) int32)(m, d+lw, dx+lw, 8524488)
	a = m.M
	b = m.StepsLeft
	lx = 8524476
	goto al
an:
	lB = 16
	lC = int32(uint32(ax) >> (uint(lB) % 32))
	pi = *(*int32)(unsafe.Add(a, uint32(c+lC)))
	dy = lC + lB
	lD = pi
	goto ao
}
func Fn3470(m *base.Module, l0 float64) int32 {
	var d, e float64
	var a, b, f int64
	var c, g int32
	d = base.F64_add(l0, base.F64_copysign(float64(0.49999999999999994), l0))
	a = base.I64_reinterpret_f64(d)
	c = base.I32_wrap_i64(int64(uint64(a)>>52)) & 2047
	if uint32(c) <= 1074 {
		g = 1023
		if uint32(c) < uint32(g) {
			b = int64(-9223372036854775807 - 1)
		} else {
			b = int64(-4503599627370496) >> (uint(base.I64_extend_i32_u(c-g)) % 64)
		}
		if (b^-1)&a == 0 {
			f = -1
		} else {
			f = b
		}
		e = base.F64_reinterpret_i64(f & a)
	} else {
		e = d
	}
	return base.I32_trunc_sat_f64_s(e)
}
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ef, iX, eg, c, iY, e, z, af, h, bJ, bK, bL, al, bM, bN, bO int32
	var bP, am, bQ, bR, eh, iZ, i0, i1, i2, i3, ei, bS, Y, i4, bT, ej int32
	var bU, bV, bW, aR, ek, bX, bY, i5, i6, el, em, bZ, i7, aS, o, i8 int32
	var b0, j, an, b1, F, i9, K, b2, ay, en, ja, eo, jb, jc, b3, jd int32
	var je, jf, jg, jh, ep, eq, ji, jj, jk, jl, er, jm, jn, b4, G, jo int32
	var es, L, b5, az, et, jp, eu, jq, jr, b6, js, jt, ju, jv, jw, ev int32
	var ew, jx, jy, jz, jA, ex, jB, jC, ao, b7, H, jD, N, b8, aA, ey int32
	var jE, ez, jF, jG, b9, jH, jI, jJ, jK, jL, eA, eB, jM, jN, jO, jP int32
	var eC, jQ, jR, jS, eD, ca, aB, jT, q, jU, eE, jV, jW, jX, eF, eG int32
	var aT, jY, eH, cb, eI, aU, eJ, jZ, j0, cc, eK, aC, eL, aV, j1, cd int32
	var j2, eM, j3, j4, j5, r, j6, eN, j7, j8, j9, eO, eP, aW, ka, eQ int32
	var ce, eR, aX, eS, kb, kc, eT, kd, aY, aZ, ke, cf, kf, eU, eV, kg int32
	var kh, ag, eW, eX, cg, ki, eY, kj, eZ, kk, e0, kl, km, kn, ko, e1 int32
	var e2, kp, a0, kq, kr, e3, ks, e4, kt, e5, a1, ku, kv, e6, kw, e7 int32
	var kx, e8, ky, e9, fa, a2, kz, fb, ch, fc, a3, fd, fe, kA, kB, kC int32
	var kD, kE, kF, ff, fg, fh, kG, ci, cj, ck, cl, fi, cm, fj, fk, kH int32
	var cn, a4, Z, kI, fl, kJ, ap, kK, kL, ah, u, kM, a5, kN, co, aD int32
	var kO, kP, a6, cp, kQ, fm, fn, cq, fo, A, fp, fq, x, fr, cr, B int32
	var fs, ft, fu, cs, ct, a7, a8, cu, fv, cv, cw, a9, ba, cx, fw, bb int32
	var cy, bc, bd, cz, fx, cA, fy, O, aa, P, aq, kR, cB, be, bf, cC int32
	var fz, cD, fA, fB, cE, bg, cF, bh, fC, fD, fE, cG, cH, bi, fF, cI int32
	var fG, fH, cJ, ab, ai, ar, cK, fI, C, fJ, fK, y, fL, cL, D, fM int32
	var fN, fO, cM, cN, bj, bk, cO, fP, cP, cQ, bl, bm, cR, fQ, bn, cS int32
	var bo, bp, cT, fR, cU, fS, Q, ac, R, as, kS, cV, bq, br, cW, fT int32
	var cX, fU, fV, cY, bs, cZ, bt, fW, fX, fY, c0, c1, bu, fZ, c2, f0 int32
	var f1, c3, ad, aj, p, f2, kT, aE, c4, f3, kU, c5, kV, f4, kW, kX int32
	var kY, aF, c6, f5, c7, f6, c8, c9, aG, kZ, f7, k0, da, k1, k2, S int32
	var db, f8, f9, dc, ga, gb, k3, dd, gc, k4, de, gd, k5, ge, T, df int32
	var gf, gg, dg, gh, gi, k6, dh, gj, k7, di, gk, k8, gl, k9, gm, gn int32
	var gp, bv, dj, la, lb, gq, lc, ld, le, gr, lf, gs, lg, gt, lh, li int32
	var gu, lj, lk, ll, gv, lm, gw, ln, gx, lo, lp, dk, v, lq, lr, d int32
	var ls, bw, i, g, lt, gy, lu, bx, lv, dl, gz, gA, lw, dm, gB, lx int32
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, at, by, l, gC, gD, gE, bz int32
	var gF, gG, gH, gI, bA, gJ, gK, lH, dn, lI, lJ, lK, lL, aH, gL, lM int32
	var lN, lO, lP, gM, lQ, bB, gN, lR, gO, lS, do, gP, gQ, gR, lT, gS int32
	var dp, lU, lV, lW, gT, gU, gV, lX, lY, gW, dq, n, lZ, l4, l5, l6 int32
	var aI, gX, l7, l8, l9, ma, gY, mb, bC, gZ, mc, g0, md, dr, g1, g2 int32
	var g3, me, g4, ds, mf, mg, mh, g5, g6, g7, g8, w, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, g9, ak, ae, ms, au, mt, mu, mv, dt, mw int32
	var du, mx, ha, my, mz, mA, hb, I, U, hc, hd, mB, he, dv, dw, av int32
	var hf, hg, dx, mC, dy, hh, hi, hj, dz, aJ, hk, mD, mE, hl, dA, aw int32
	var dB, hm, hn, ho, dC, hp, hq, mF, hr, hs, dD, dE, ht, s, dF, dG int32
	var mG, bD, mH, hu, mI, bE, mJ, dH, hv, hw, mK, dI, hx, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, f, mW, mX, dJ, hy, t, mY, hz int32
	var mZ, hA, m0, dK, m1, m2, m3, m4, aK, hB, m5, m6, m7, m8, hC, m9 int32
	var bF, hD, na, hE, nb, dL, hF, hG, hH, nc, hI, dM, nd, ne, nf, hJ int32
	var hK, hL, dN, hM, bG, aL, hN, hO, ng, nh, ni, hP, hQ, nj, nk, nl int32
	var hR, nm, nn, no, np, hS, V, dO, hT, hU, dP, hV, hW, nq, dQ, hX int32
	var nr, dR, hY, ns, hZ, nt, nu, h0, nv, h1, nw, h2, aM, nx, h3, ny int32
	var nz, h4, nA, h5, nB, h6, nC, h7, h8, nD, ax, nE, aN, dS, dT, h9 int32
	var nF, nG, ia, dU, nH, nI, nJ, ib, ic, nK, nL, nM, id, nN, nO, nP int32
	var dV, nQ, ie, W, dW, ig, ih, dX, ii, ij, nR, dY, ik, nS, dZ, il int32
	var nT, im, nU, nV, in, nW, io, nX, ip, aO, nY, iq, nZ, n0, ir, n1 int32
	var is, n2, it, d0, n3, iu, X, d1, iv, iw, d2, ix, iy, n4, d3, iz int32
	var n5, d4, iA, n6, iB, n7, n8, iC, n9, iD, oa, iE, aP, ob, iF, oc int32
	var od, iG, oe, iH, of, iI, og, iJ, oh, bH, d5, iK, iL, iM, oi, oj int32
	var iN, iO, ok, bI, ol, om, on, iP, oo, op, oq, iQ, or, os int32
	var k, d6, d7, ot, ou, ov, ow, ox, oy, iR, oz, oA, oB, oC, oD, E int64
	var d8, oE, J, iS, iT, d9, oF, iU, ea, oG, iV, eb, ec, ed, oH, aQ int64
	var ee, oI, iW int64
	var oJ, oK, oL, oM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jd, jg, js, jv, jH, jK, kn, kp, kD, kJ, lj, lo, lp, no, nJ, nP
	ef = 0
	iX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ef < iX {
		dk = ef
		goto O
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if eg != 0 {
		dk = eg
		goto O
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 1536)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto aJ
	}
	iY = m.G0
	e = iY - 448
	m.G0 = e
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(z)
	af = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(h)
	bJ = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bJ)
	bK = 25882588
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(h)
	bL = -2
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bL
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = h
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(h)
	d6 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+376)) = uint8(h)
	al = 2
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = al
	bM = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+362)) = uint8(bM)
	*(*uint16)(unsafe.Add(a, uint32(c)+360)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = h
	bN = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = k
	d7 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = d7
	*(*uint16)(unsafe.Add(a, uint32(c)+324)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = af
	bO = 25886640
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = k
	bP = 25887160
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = bP
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(z)
	am = 25882712
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = am
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = k
	bQ = 25888440
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = h
	bR = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = c + 384
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = k
	eh = 8
	m.StepsLeft = b - 1
	iZ = Fn9553(m, c+eh, l0+eh, z, l3)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+512)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+500)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iZ
	*(*uint8)(unsafe.Add(a, uint32(c)+636)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = bL
	*(*uint8)(unsafe.Add(a, uint32(c)+612)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+572)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+880)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+872)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+840)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+836)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = c + 848
	*(*uint8)(unsafe.Add(a, uint32(c)+826)) = uint8(bM)
	*(*uint16)(unsafe.Add(a, uint32(c)+824)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+792)) = d7
	*(*uint16)(unsafe.Add(a, uint32(c)+788)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+728)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = bP
	*(*uint8)(unsafe.Add(a, uint32(c)+696)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = am
	*(*uint8)(unsafe.Add(a, uint32(c)+688)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+676)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+628)) = uint16(bR)
	*(*int64)(unsafe.Add(a, uint32(c)+928)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+912)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = k
	m.StepsLeft = b - 1
	i0 = Fn9553(m, c+472, l0+240, z, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = i0
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+472)))
	*(*uint8)(unsafe.Add(a, uint32(c)+936)) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	*(*uint16)(unsafe.Add(a, uint32(c)+1056)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1044)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+1016)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+956)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+952)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+944)) = i3
	*(*uint8)(unsafe.Add(a, uint32(c)+1180)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1160)) = bL
	*(*uint8)(unsafe.Add(a, uint32(c)+1156)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1116)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = d6
	*(*int64)(unsafe.Add(a, uint32(c)+1344)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1336)) = d7
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1220)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1384)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1380)) = al
	ei = c + 1392
	*(*int32)(unsafe.Add(a, uint32(c)+1376)) = ei
	*(*uint8)(unsafe.Add(a, uint32(c)+1370)) = uint8(bM)
	*(*uint16)(unsafe.Add(a, uint32(c)+1368)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = bN
	*(*uint16)(unsafe.Add(a, uint32(c)+1272)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+1268)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+1244)) = bP
	*(*uint8)(unsafe.Add(a, uint32(c)+1240)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = am
	*(*uint8)(unsafe.Add(a, uint32(c)+1232)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1228)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+1216)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+1172)) = uint16(bR)
	*(*int64)(unsafe.Add(a, uint32(c)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1456)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+1432)) = k
	bS = c + 1492
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+1484)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1488)) = uint8(h)
	Y = c + 180
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+936)))
	if i4 != 0 {
		goto P
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c+644))))
	if base.B2i32(bT == 0)|base.B2i32(bT != ej) != 0 {
		bX = bT
		bY = ej
		goto Q
	}
	bU = c + 181
	bV = c + 645
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if aR == 0 {
		bX = aR
		bY = bW
		goto Q
	}
	ek = 1
	if aR == bW {
		bU = bU + ek
		bV = bV + ek
		goto aK
	}
	bX = aR
	bY = bW
Q:
	if bX-bY == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
o:
	m.G0 = e + 448
	lh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if lh <= 0 {
		goto aL
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1488)))
	if li == 0 {
		goto R
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	if gu == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	lj = Fn9543(m, c+1016)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+952)) = 25837860
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+956)))
	if lk&4 == 0 {
		goto r
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c)+968))
	gv = ll - 4
	lm = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = lm - 1
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	if gw != 0 {
		goto r
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c)+968))
	gx = ln - 4
	if gx == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	lo = Fn9543(m, c+472)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lp = Fn9543(m, c+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
aM:
	dk = 0
O:
	v = dk
aN:
	lq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < lq {
		goto s
	}
	if v == 0 {
		goto aO
	}
	lr = m.G0
	d = lr - 944
	m.G0 = d
	ls = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ls {
		goto t
	}
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+936)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(d)+924)) = bw
	*(*int64)(unsafe.Add(a, uint32(d)+916)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+884)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(d)+880)) = 25882208
	i = d + 880
	g = l1 + 288
	if i != g {
		goto aP
	}
aQ:
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+504)) = uint16(at)
	by = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = by
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+492)) = uint8(l)
	gC = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+480)) = uint16(gC)
	gD = 25882588
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = gD
	*(*uint8)(unsafe.Add(a, uint32(d)+628)) = uint8(l)
	gE = -2
	*(*int32)(unsafe.Add(a, uint32(d)+608)) = gE
	*(*uint8)(unsafe.Add(a, uint32(d)+604)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+592)) = l
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+564)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = J
	*(*uint8)(unsafe.Add(a, uint32(d)+872)) = uint8(l)
	iS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+864)) = iS
	*(*int32)(unsafe.Add(a, uint32(d)+856)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+832)) = uint8(l)
	bz = 2
	*(*int32)(unsafe.Add(a, uint32(d)+828)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = d + 840
	gF = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+818)) = uint8(gF)
	*(*uint16)(unsafe.Add(a, uint32(d)+816)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+812)) = l
	gG = 25879776
	*(*int32)(unsafe.Add(a, uint32(d)+808)) = gG
	*(*int64)(unsafe.Add(a, uint32(d)+792)) = J
	iT = -4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+784)) = iT
	*(*uint16)(unsafe.Add(a, uint32(d)+780)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(d)+720)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(d)+716)) = by
	gH = 25886640
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = gH
	*(*int32)(unsafe.Add(a, uint32(d)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = J
	gI = 25887160
	*(*int32)(unsafe.Add(a, uint32(d)+692)) = gI
	*(*uint8)(unsafe.Add(a, uint32(d)+688)) = uint8(at)
	bA = 25882712
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = bA
	*(*uint8)(unsafe.Add(a, uint32(d)+680)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+676)) = bA
	*(*int64)(unsafe.Add(a, uint32(d)+668)) = J
	gJ = 25888440
	*(*int32)(unsafe.Add(a, uint32(d)+664)) = gJ
	*(*int32)(unsafe.Add(a, uint32(d)+656)) = l
	gK = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+620)) = uint16(gK)
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(gC)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gD
	*(*uint8)(unsafe.Add(a, uint32(d)+220)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = gE
	*(*uint8)(unsafe.Add(a, uint32(d)+196)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = J
	*(*uint8)(unsafe.Add(a, uint32(d)+464)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+456)) = iS
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+424)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = d + 432
	*(*uint8)(unsafe.Add(a, uint32(d)+410)) = uint8(gF)
	*(*uint16)(unsafe.Add(a, uint32(d)+408)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = gG
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = iT
	*(*uint16)(unsafe.Add(a, uint32(d)+372)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(d)+312)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = gH
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = gI
	*(*uint8)(unsafe.Add(a, uint32(d)+280)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = bA
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = bA
	*(*int64)(unsafe.Add(a, uint32(d)+260)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = gJ
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+212)) = uint16(gK)
	lH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < lH {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dn == 0 {
		goto aR
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dn)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	m.StepsLeft = b - 1
	m.T0[lJ].(func(*base.Module, int32, int32, int32, int32))(m, dn, g, d+472, l3)
	a = m.M
	b = m.StepsLeft
	lK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < lK {
		goto u
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+628)))
	if lL != 0 {
		goto aS
	}
	aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+622)))
	if aH == -1 {
		goto aT
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	if lN != 1 {
		goto S
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	if lO+lP-1 <= aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
S:
	gM = int32(*(*int16)(unsafe.Add(a, uint32(d)+620)))
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if lQ < gM {
		goto aU
	}
aV:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bB == 0 {
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aH <= gN {
		goto aW
	}
	gP = gN + bB - 1
	if gP < aH {
		goto k
	}
	gQ = 1
	gR = gP - aH + gQ
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if lT == gQ {
		goto aX
	}
	oF = *(*int64)(unsafe.Add(a, uint32(g)+48))
	iU = -1
	gU = bB - gR
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = oF & (iU<<(uint(base.I64_extend_i32_u(gU<<2))%64) ^ iU)
	gV = gU
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gV
	m.StepsLeft = b - 1
	Fn9517(m, g)
	a = m.M
	b = m.StepsLeft
k:
	lX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < lX {
		goto b
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+936)))
	if lY != 0 {
		goto aZ
	}
	gW = 472
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(v+gW)))
	if dq == 0 {
		goto a1
	}
	n = l1 + 352
	lZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+8))
	m.StepsLeft = b - 1
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32))(m, dq, n, d - -64, l3)
	a = m.M
	b = m.StepsLeft
	l5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l5 {
		goto b
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+220)))
	if l6 == 1 {
		goto a2
	}
	aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+214)))
	if aI == -1 {
		goto a3
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+216)))
	if l8 != 1 {
		goto T
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	ma = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if l9+ma-1 <= aI {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
T:
	gY = int32(*(*int16)(unsafe.Add(a, uint32(d)+212)))
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	if mb < gY {
		goto a4
	}
a5:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bC == 0 {
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aI <= gZ {
		goto a6
	}
	g1 = gZ + bC - 1
	if g1 < aI {
		goto v
	}
	g2 = 1
	g3 = g1 - aI + g2
	me = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	if me == g2 {
		goto a7
	}
	oG = *(*int64)(unsafe.Add(a, uint32(n)+48))
	iV = -1
	g6 = bC - g3
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = oG & (iV<<(uint(base.I64_extend_i32_u(g6<<2))%64) ^ iV)
	g7 = g6
a8:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g7
	m.StepsLeft = b - 1
	Fn9517(m, n)
	a = m.M
	b = m.StepsLeft
v:
	w = n
w:
	mi = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < mi {
		goto b
	}
	mj = *(*int32)(unsafe.Add(a, uint32(d)+660))
	mk = *(*int32)(unsafe.Add(a, uint32(d)+252))
	m.StepsLeft = b - 1
	ml = Fn9738(m, mj, mk)
	a = m.M
	b = m.StepsLeft
	if ml == 0 {
		goto U
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d)+656))
	mn = *(*int32)(unsafe.Add(a, uint32(d)+248))
	m.StepsLeft = b - 1
	mo = Fn9738(m, mm, mn)
	a = m.M
	b = m.StepsLeft
	if mo == 0 {
		goto U
	}
	mp = *(*int32)(unsafe.Add(a, uint32(d)+652))
	mq = *(*int32)(unsafe.Add(a, uint32(d)+244))
	m.StepsLeft = b - 1
	mr = Fn9738(m, mp, mq)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		goto a9
	}
U:
	m.StepsLeft = b - 1
	Fn9912(m, v, l1, d+472, d - -64, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = 2
b:
	dV = d + 400
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25882588
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+424)))
	if nQ == 0 {
		goto V
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)+416))
	if ie == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, ie)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint32(dV))) = 25879776
	W = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if W != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = 25886640
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+312)))
	if nU&4 == 0 {
		goto x
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+324))
	in = nV - 4
	nW = *(*int32)(unsafe.Add(a, uint32(in)))
	io = nW - 1
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	if io != 0 {
		goto x
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d)+324))
	ip = nX - 4
	if ip == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, ip)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 25887160
	aO = *(*int32)(unsafe.Add(a, uint32(d)+292))
	if aO == 0 {
		goto W
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if nY == 0 {
		goto X
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if iq == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, iq)
	a = m.M
	b = m.StepsLeft
X:
	if aO == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 25837860
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if nZ&4 == 0 {
		goto y
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ir = n0 - 4
	n1 = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = n1 - 1
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	if is != 0 {
		goto y
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	it = n2 - 4
	if it == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, it)
	a = m.M
	b = m.StepsLeft
y:
	d0 = d + 808
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = 25882588
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+832)))
	if n3 == 0 {
		goto Y
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)+824))
	if iu == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(d0))) = 25879776
	X = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if X != 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+716)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = 25886640
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+720)))
	if n7&4 == 0 {
		goto z
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+732))
	iC = n8 - 4
	n9 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	if iD != 0 {
		goto z
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d)+732))
	iE = oa - 4
	if iE == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, iE)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(d)+692)) = 25887160
	aP = *(*int32)(unsafe.Add(a, uint32(d)+700))
	if aP == 0 {
		goto Z
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if ob == 0 {
		goto aa
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if iF == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, iF)
	a = m.M
	b = m.StepsLeft
aa:
	if aP == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = 25837860
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+504)))
	if oc&4 == 0 {
		goto A
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+516))
	iG = od - 4
	oe = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = oe - 1
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	if iH != 0 {
		goto A
	}
	of = *(*int32)(unsafe.Add(a, uint32(d)+516))
	iI = of - 4
	if iI == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, iI)
	a = m.M
	b = m.StepsLeft
A:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(d)+936)))
	if og != 1 {
		goto t
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if iJ == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, iJ)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = d + 944
	oh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < oh {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	iK = 0
	if bH|base.B2i32(d5 <= iK) == iK {
		goto be
	}
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if oj != 0 {
		goto bf
	}
	iN = 40
bg:
	iO = d5 + bH
	if 0 < iN-iO {
		goto bh
	}
	m.StepsLeft = b - 1
	ok = Fn9499(m, l1+4, bH, 1, l3)
	a = m.M
	b = m.StepsLeft
	bI = ok
ab:
	ol = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ol {
		goto s
	}
	om = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if on != 0 {
		goto bi
	}
	iP = l1 + 8
bj:
	oo = 0
	*(*uint16)(unsafe.Add(a, uint32(bI<<1+iP))) = uint16(oo)
	op = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if oq != 0 {
		goto bk
	}
	iQ = l1 + 88
bl:
	or = 0
	*(*uint8)(unsafe.Add(a, uint32(iQ+bI))) = uint8(or)
	os = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = os - 1
s:
	m.StepsLeft = b
	return
aJ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto aM
P:
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 34
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = 25837860
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+488)))
	switch i5 {
	case 0:
		bZ = 8637602
		goto B
	case 1:
		goto bm
	case 2:
		goto bn
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i7 {
		goto p
	}
	aS = 0
	m.StepsLeft = b - 1
	o = Fn8848(m, aS, aS, bZ, aS, l3)
	a = m.M
	b = m.StepsLeft
	i8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aS < i8 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = 25891592
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = e + 240
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+316)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = e + 321
	*(*uint16)(unsafe.Add(a, uint32(e)+320)) = uint16(b0)
	j = e + 312
	an = 8579026
	b1 = m.G0
	F = b1 + -64
	m.G0 = F
	i9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b0 < i9 {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	if K <= 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+52))
	en = b2 + ay
	if en == an {
		goto bo
	}
	if base.B2i32(uint32(an) < uint32(b2))|base.B2i32(uint32(en) <= uint32(an)) != 0 {
		goto ac
	}
	jc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K < jc-ay {
		goto ac
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = b3
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b1 + -47
	m.StepsLeft = b - 1
	jd = Fn8440(m, b1+-56, an, K, l3)
	a = m.M
	b = m.StepsLeft
	je = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	jg = Fn8440(m, j, je, jf, l3)
	a = m.M
	b = m.StepsLeft
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if jh == b3 {
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ep == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = F - -64
	b4 = m.G0
	G = b4 + -64
	m.G0 = G
	jo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jo {
		goto c
	}
	if Y|0 != 0 {
		goto bp
	}
	es = 0
bq:
	if es == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	L = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	if L <= 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(j)+52))
	et = b5 + az
	if et == Y {
		goto bs
	}
	if base.B2i32(uint32(Y) < uint32(b5))|base.B2i32(uint32(et) <= uint32(Y)) != 0 {
		goto ad
	}
	jr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L < jr-az {
		goto ad
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b4 + -47
	m.StepsLeft = b - 1
	js = Fn8440(m, b4+-56, Y, L, l3)
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(G)+60))
	m.StepsLeft = b - 1
	jv = Fn8440(m, j, jt, ju, l3)
	a = m.M
	b = m.StepsLeft
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if jw == b6 {
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ev == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = G - -64
	ao = 8440345
	b7 = m.G0
	H = b7 + -64
	m.G0 = H
	jD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jD {
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	if N <= 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+52))
	ey = b8 + aA
	if ey == ao {
		goto bt
	}
	if base.B2i32(uint32(ao) < uint32(b8))|base.B2i32(uint32(ey) <= uint32(ao)) != 0 {
		goto ae
	}
	jG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N < jG-aA {
		goto ae
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b7 + -47
	m.StepsLeft = b - 1
	jH = Fn8440(m, b7+-56, ao, N, l3)
	a = m.M
	b = m.StepsLeft
	jI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(H)+60))
	m.StepsLeft = b - 1
	jK = Fn8440(m, j, jI, jJ, l3)
	a = m.M
	b = m.StepsLeft
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if jL == b9 {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if eA == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, eA)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = H - -64
	jS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jS {
		goto g
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = eD
	ca = *(*int32)(unsafe.Add(a, uint32(e)+312))
	aB = e + 308
	jT = m.G0
	q = jT - 144
	m.G0 = q
	jU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eD < jU {
		goto q
	}
	if ca == 0 {
		goto bu
	}
	eE = q + 32
	base.MemoryFill(m, eE, int32(0), int32(112))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if jV != 0 {
		goto bv
	}
	eF = o
bw:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, eF, q+12, e+368, aB)
	a = m.M
	b = m.StepsLeft
bx:
	eG = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if eG != 0 {
		goto by
	}
bz:
	cb = *(*int32)(unsafe.Add(a, uint32(q)+40))
	eI = 0
	if base.B2i32(cb == eI)|base.B2i32(cb == 25542640) == eI {
		goto bA
	}
bB:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+48))
	eJ = 0
	if base.B2i32(aU == 25542640)|base.B2i32(aU == eJ)|base.B2i32(aU == q+52) == eJ {
		goto bC
	}
bD:
	jZ = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if jZ != 19700503 {
		goto q
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if j0 != 19641227 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, q+32)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = q + 144
	cc = *(*int32)(unsafe.Add(a, uint32(e)+308))
	eK = 0
	if base.B2i32(cc <= eK)|base.B2i32(cc == 2) == eK {
		goto bE
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+372))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aV = base.I32_extend16_s(eL)
	if eL&17 != 0 {
		cd = 0
		goto af
	}
	if aV&2 != 0 {
		cd = aC + 10
		goto af
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	cd = j1
af:
	j2 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if aV < 0 {
		goto bF
	}
	eM = aV >> 5
bG:
	if eM != 0 {
		goto bH
	}
bI:
	j4 = 8440326
	j5 = m.G0
	r = j5 - 144
	m.G0 = r
	j6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j6 {
		goto D
	}
	eN = r + 32
	base.MemoryFill(m, eN, int32(0), int32(112))
	j7 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if j7 != 0 {
		goto bJ
	}
	eO = o
bK:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, eO, r+12, e+368, l3)
	a = m.M
	b = m.StepsLeft
bL:
	eP = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if eP != 0 {
		goto bM
	}
bN:
	ce = *(*int32)(unsafe.Add(a, uint32(r)+40))
	eR = 0
	if base.B2i32(ce == eR)|base.B2i32(ce == 25542640) == eR {
		goto bO
	}
bP:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+48))
	eS = 0
	if base.B2i32(aX == 25542640)|base.B2i32(aX == eS)|base.B2i32(aX == r+52) == eS {
		goto bQ
	}
bR:
	kb = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if kb != 19700503 {
		goto D
	}
	kc = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if kc != 19641227 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, r+32)
	a = m.M
	b = m.StepsLeft
D:
	m.G0 = r + 144
	eT = *(*int32)(unsafe.Add(a, uint32(e)+372))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(eT)+8)))
	aY = kd
	aZ = eT
bS:
	if aY&17 != 0 {
		cf = 0
		goto ag
	}
	if aY&2 != 0 {
		cf = aZ + 10
		goto ag
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	cf = ke
ag:
	kf = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	eU = base.I32_extend16_s(aY)
	if eU < 0 {
		goto bT
	}
	eV = eU >> 5
bU:
	if eV != 0 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(e)+444)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = 25891658
	kh = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+380)) = uint16(kh)
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = 25837860
	ot = *(*int64)(unsafe.Add(a, uint32(e)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ot
	ag = e + 376
	eW = e + 8
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	if eX&17 != 0 {
		goto E
	}
	cg = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if cg == 0 {
		goto E
	}
	if cg < 0 {
		goto bX
	}
	km = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.StepsLeft = b - 1
	kn = Fn8749(m, ag, km, 0, cg)
	a = m.M
	b = m.StepsLeft
E:
	ko = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(ko)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 25837860
	e1 = e + 16
	m.StepsLeft = b - 1
	Fn8545(m, e1, ag, 0, 2147483647, l3)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if e1 != e2 {
		goto bY
	}
bZ:
	a0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 25837860
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if kq&4 == 0 {
		goto F
	}
	kr = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	e3 = kr - 4
	ks = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = ks - 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e4 != 0 {
		goto F
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	e5 = kt - 4
	if e5 == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
F:
	a1 = e + 376
	*(*int32)(unsafe.Add(a, uint32(a1))) = 25837860
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if ku&4 == 0 {
		goto g
	}
	kv = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	e6 = kv - 4
	kw = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = kw - 1
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	if e7 != 0 {
		goto g
	}
	kx = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	e8 = kx - 4
	if e8 == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
g:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
	if ky == 0 {
		goto C
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+312))
	if e9 == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
C:
	if o == 0 {
		goto G
	}
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fa != 0 {
		goto b0
	}
b1:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fc = 0
	if base.B2i32(ch == fc)|base.B2i32(ch == 25542640) == fc {
		goto b2
	}
b3:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fd = 0
	if base.B2i32(a3 == 25542640)|base.B2i32(a3 == fd)|base.B2i32(a3 == o+20) == fd {
		goto b4
	}
b5:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = fe
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fe
	kA = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(kA != 19700503) != 0 {
		goto G
	}
	kB = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if kB != 19641227 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
G:
	kC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < kC {
		goto p
	}
	if e-708 != c {
		goto b6
	}
b7:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+936)))
	if kE != 1 {
		goto H
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c)+944))
	ff = 1
	if uint32(ff) < uint32(kF-ff) {
		goto H
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = fg
	fh = 25879776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = fh
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kG
	ou = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ou
	m.StepsLeft = b - 1
	ci = Fn9504(m, e+32, l0+24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fg
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fh
	m.StepsLeft = b - 1
	cj = Fn9504(m, e+44, l0+36)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, e+56, l0+48, int32(69))
	ck = e + 128
	cl = l0 + 120
	fi = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fi
	switch fi - 1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	ox = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = oy
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = kL
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if ah != 0 {
		goto cb
	}
cc:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = cq
	*(*uint16)(unsafe.Add(a, uint32(e)+168)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = cq
	if e == l0-8 {
		goto I
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = fo
	A = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	fp = 0
	if base.B2i32(A == fp)|base.B2i32(fp < fo) != 0 {
		goto I
	}
	fq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+160)))
	x = fq + 1
	if x == 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	cr = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = cr
	if cr != 0 {
		B = cr
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 7
I:
	ar = c + 1432
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cK
	*(*uint16)(unsafe.Add(a, uint32(e)+180)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cK
	if e == l0-8 {
		goto J
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = fI
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	fJ = 0
	if base.B2i32(C == fJ)|base.B2i32(fJ < fI) != 0 {
		goto J
	}
	fK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+172)))
	y = fK + 1
	if y == 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	cL = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cL
	if cL != 0 {
		D = cL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 7
J:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+204)) = uint8(p)
	f2 = 25543456
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = f2
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = kT
	oD = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = oD
	m.StepsLeft = b - 1
	Fn8478(m, e+204, l0+196)
	a = m.M
	b = m.StepsLeft
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(aE)
	m.StepsLeft = b - 1
	c4 = Fn9543(m, c+1016)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+1056)) = uint16(aE)
	f3 = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+1044)) = uint8(p)
	kU = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(kU)
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = 25882588
	*(*int32)(unsafe.Add(a, uint32(c4))) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+1180)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+1160)) = -2
	*(*uint8)(unsafe.Add(a, uint32(c)+1156)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+1144)) = p
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1116)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = E
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+1384)) = uint8(p)
	c5 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+1380)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+1376)) = ei
	kV = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+1370)) = uint8(kV)
	*(*uint16)(unsafe.Add(a, uint32(c)+1368)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = 25879776
	*(*int64)(unsafe.Add(a, uint32(c)+1344)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+1336)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+1272)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(c)+1268)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+1264)) = 25886640
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+1244)) = 25887160
	*(*uint8)(unsafe.Add(a, uint32(c)+1240)) = uint8(aE)
	f4 = 25882712
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = f4
	*(*uint8)(unsafe.Add(a, uint32(c)+1232)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+1228)) = f4
	*(*int64)(unsafe.Add(a, uint32(c)+1220)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+1216)) = 25888440
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = p
	kW = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+1172)) = uint16(kW)
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(ar))) = E
	m.StepsLeft = b - 1
	kX = Fn9553(m, c4, e+16, aE, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c4))) = kX
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = f2
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+204)))
	if kY != c5 {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+228))
	if aF == 0 {
		goto K
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	f5 = 0
	if base.B2i32(c6 == f5)|base.B2i32(c6 == 25542640) == f5 {
		goto cf
	}
cg:
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	f6 = 0
	if base.B2i32(c7 == f6)|base.B2i32(c7 == 25542640) == f6 {
		goto ch
	}
ci:
	if aF == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
K:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if c8 != 0 {
		goto cj
	}
ck:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if c9 != 0 {
		goto cl
	}
cm:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if aG == 0 {
		goto aj
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if kZ == 0 {
		goto ak
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if f7 == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, f7)
	a = m.M
	b = m.StepsLeft
ak:
	if aG == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
aj:
	k0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	switch k0 - 1 {
	case 0, 1:
		goto cn
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(cj))) = 25879776
	S = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if S != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(ci))) = 25879776
	T = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if T != 0 {
		goto cq
	}
H:
	m.StepsLeft = b - 1
	Fn9959(m, e+16, l0+484, l3)
	a = m.M
	b = m.StepsLeft
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1488)))
	if k9 == 0 {
		goto am
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+1480))
	if gm == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, gm)
	a = m.M
	b = m.StepsLeft
am:
	gn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+1484)) = gn
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1488)) = uint8(gp)
	bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dj = e + 28
	if bv != dj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = bS
	gq = gn * 12
	if gq != 0 {
		goto cs
	}
ct:
	lc = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = lc
	if base.B2i32(gp == 0)|base.B2i32(bv == 25542640) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = 25837860
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(e)+248)))
	if ld&4 == 0 {
		goto o
	}
	le = *(*int32)(unsafe.Add(a, uint32(e)+260))
	gr = le - 4
	lf = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = lf - 1
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	if gs != 0 {
		goto o
	}
	lg = *(*int32)(unsafe.Add(a, uint32(e)+260))
	gt = lg - 4
	if gt == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, gt)
	a = m.M
	b = m.StepsLeft
	goto o
bm:
	bZ = l0 + 503
	goto B
bn:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	el = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if el != 0 {
		goto cu
	}
	em = 8637602
cv:
	bZ = em
	goto B
cu:
	em = el
	goto cv
bo:
	ja = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(ja-ay <= K) {
		eo = K + ay
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = eo
		jb = 0
		*(*uint8)(unsafe.Add(a, uint32(eo+b2))) = uint8(jb)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto d
ac:
	eq = 0
	m.StepsLeft = b - 1
	ji = Fn8438(m, j, K+ay+1, eq, l3)
	a = m.M
	b = m.StepsLeft
	if ji == eq {
		goto d
	}
	if K != 0 {
		goto cw
	}
cx:
	jl = *(*int32)(unsafe.Add(a, uint32(j)+52))
	er = jl + K
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = er
	jm = *(*int32)(unsafe.Add(a, uint32(j)))
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(jm+er))) = uint8(jn)
	goto d
cw:
	jj = *(*int32)(unsafe.Add(a, uint32(j)))
	jk = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, jj+jk, an, K)
	goto cx
bp:
	es = 1
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
bs:
	jp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(jp-az <= L) {
		eu = L + az
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = eu
		jq = 0
		*(*uint8)(unsafe.Add(a, uint32(eu+b5))) = uint8(jq)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto c
ad:
	ew = 0
	m.StepsLeft = b - 1
	jx = Fn8438(m, j, L+az+1, ew, l3)
	a = m.M
	b = m.StepsLeft
	if jx == ew {
		goto c
	}
	if L != 0 {
		goto cy
	}
cz:
	jA = *(*int32)(unsafe.Add(a, uint32(j)+52))
	ex = jA + L
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ex
	jB = *(*int32)(unsafe.Add(a, uint32(j)))
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(jB+ex))) = uint8(jC)
	goto c
cy:
	jy = *(*int32)(unsafe.Add(a, uint32(j)))
	jz = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, jy+jz, Y, L)
	goto cz
bt:
	jE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(jE-aA <= N) {
		ez = N + aA
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = ez
		jF = 0
		*(*uint8)(unsafe.Add(a, uint32(ez+b8))) = uint8(jF)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto e
ae:
	eB = 0
	m.StepsLeft = b - 1
	jM = Fn8438(m, j, N+aA+1, eB, l3)
	a = m.M
	b = m.StepsLeft
	if jM == eB {
		goto e
	}
	if N != 0 {
		goto cA
	}
cB:
	jP = *(*int32)(unsafe.Add(a, uint32(j)+52))
	eC = jP + N
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = eC
	jQ = *(*int32)(unsafe.Add(a, uint32(j)))
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(jQ+eC))) = uint8(jR)
	goto e
cA:
	jN = *(*int32)(unsafe.Add(a, uint32(j)))
	jO = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, jN+jO, ao, N)
	goto cB
bu:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	goto q
bv:
	m.StepsLeft = b - 1
	jW = Fn8850(m, o, ca, eE, aB)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 0 < jX {
		goto bx
	}
	eF = jW
	goto bw
by:
	aT = eG
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	*(*int32)(unsafe.Add(a, uint32(aT)+64)) = jY - 1
	eH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if eH != 0 {
		aT = eH
		goto cC
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = cc
	goto g
bF:
	eM = j2
	goto bG
bH:
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if j3 != 0 {
		aY = aV
		aZ = aC
		goto bS
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	j8 = Fn8850(m, o, j4, eN, l3)
	a = m.M
	b = m.StepsLeft
	j9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j9 {
		goto bL
	}
	eO = j8
	goto bK
bM:
	aW = eP
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = ka - 1
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if eQ != 0 {
		aW = eQ
		goto cD
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto bR
bT:
	eV = kf
	goto bU
bV:
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if kg != 0 {
		goto g
	}
	goto bW
bX:
	if eX&4 == 0 {
		goto L
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	eY = ki - 4
	kj = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = kj - 1
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if eZ != 0 {
		goto L
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	e0 = kk - 4
	if e0 == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
L:
	kl = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+4)) = uint16(kl)
	*(*int64)(unsafe.Add(a, uint32(ag)+12)) = 0
	goto E
bY:
	m.StepsLeft = b - 1
	kp = Fn8750(m, e2+4, e+20, 0)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	a2 = fa
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = kz - 1
	fb = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if fb != 0 {
		a2 = fb
		goto cE
	}
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	m.StepsLeft = b - 1
	kD = Fn8750(m, c+952, e+244, 0)
	a = m.M
	b = m.StepsLeft
	goto b7
h:
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ap
	goto ca
b9:
	cn = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if a4 == cn {
		ap = cn
		goto h
	}
	m.StepsLeft = b - 1
	Z = Fn1061(m, 84)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		ap = cn
		goto h
	}
	kI = 2
	*(*uint16)(unsafe.Add(a, uint32(Z)+8)) = uint16(kI)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25891684
	fl = 4
	m.StepsLeft = b - 1
	kJ = Fn8750(m, Z+fl, a4+fl, 0)
	a = m.M
	b = m.StepsLeft
	ov = *(*int64)(unsafe.Add(a, uint32(a4)+74))
	*(*int64)(unsafe.Add(a, uint32(Z)+74)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(a4)+68))
	*(*int64)(unsafe.Add(a, uint32(Z)+68)) = ow
	ap = Z
	goto h
b8:
	cm = 0
	fj = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if fj == cm {
		ap = cm
		goto h
	}
	m.StepsLeft = b - 1
	fk = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if fk == 0 {
		ap = cm
		goto h
	}
	m.StepsLeft = b - 1
	kH = Fn9313(m, fk, fj)
	a = m.M
	b = m.StepsLeft
	ap = kH
	goto h
cb:
	m.StepsLeft = b - 1
	u = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto M
	}
	kM = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(kM)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 34
	a5 = u + 12
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	iR = *(*int64)(unsafe.Add(a, uint32(ah)+60))
	*(*int64)(unsafe.Add(a, uint32(u)+60)) = iR
	oz = *(*int64)(unsafe.Add(a, uint32(ah)+68))
	*(*int64)(unsafe.Add(a, uint32(u)+68)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(ah)+76))
	*(*int64)(unsafe.Add(a, uint32(u)+76)) = oA
	kN = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = kN
	co = base.I32_wrap_i64(iR)
	if co < 35 {
		goto cF
	}
	m.StepsLeft = b - 1
	aD = Fn1061(m, co+12)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto M
	}
	kO = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(kO)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	kP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = kP
	oB = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = oB
	a6 = aD
cG:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = kQ
	oC = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = oC
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if fm == 0 {
		goto M
	}
	fn = 12
	base.MemoryCopy(m, a6+fn, cp+fn, fm)
M:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = u
	goto cc
cF:
	a6 = a5
	goto cG
ah:
	*(*uint16)(unsafe.Add(a, uint32(e)+168)) = uint16(fq)
	if (B^A)&3 != 0 {
		goto cH
	}
	fs = 0
	ft = base.B2i32(x != fs)
	if A&3 == fs {
		goto cI
	}
	if x == 0 {
		goto cJ
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(fu)
	if fu == 0 {
		goto cK
	}
	cs = 1
	ct = B + cs
	a7 = x - cs
	a8 = 0
	cu = A + cs
	if base.B2i32(cu&3 == a8)|base.B2i32(a7 == a8) == a8 {
		goto cL
	}
	O = a7
	aa = cu
	P = ct
	aq = base.B2i32(a7 != a8)
l:
	if aq == 0 {
		cJ = P
		goto an
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if kR == 0 {
		goto cM
	}
	if uint32(O) < 4 {
		bg = O
		cF = aa
		bh = P
		goto ao
	}
	cB = O
	be = aa
	bf = P
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	fz = -2139062144
	if (16843008-cC|cC)&fz != fz {
		fC = cB
		fD = be
		fE = bf
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cC
	cD = 4
	fA = bf + cD
	fB = be + cD
	cE = cB - cD
	if 3 < uint32(cE) {
		cB = cE
		be = fB
		bf = fA
		goto cN
	}
	bg = cE
	cF = fB
	bh = fA
ao:
	if bg == 0 {
		cJ = bh
		goto an
	}
	fC = bg
	fD = cF
	fE = bh
cO:
	cG = fC
	cH = fD
	bi = fE
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(fF)
	if fF == 0 {
		goto cQ
	}
	cI = 1
	fG = bi + cI
	fH = cG - cI
	if fH != 0 {
		cG = fH
		cH = cH + cI
		bi = fG
		goto cP
	}
	cJ = fG
an:
	ab = 0
	ai = cJ
i:
	if ab != 0 {
		goto cR
	}
cS:
	goto I
cd:
	fr = 25542640
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = fr
	B = fr
	goto ah
cH:
	bg = x
	cF = A
	bh = B
	goto ao
cI:
	O = x
	aa = A
	P = B
	aq = ft
	goto l
cJ:
	O = x
	aa = A
	P = B
	aq = ft
	goto l
cK:
	ab = x
	ai = B
	goto i
cL:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(fv)
	if fv == 0 {
		ab = a7
		ai = ct
		goto i
	}
	cv = 2
	cw = B + cv
	a9 = x - cv
	ba = 0
	cx = A + cv
	if base.B2i32(cx&3 == ba)|base.B2i32(a9 == ba) != ba {
		O = a9
		aa = cx
		P = cw
		aq = base.B2i32(a9 != ba)
		goto l
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(fw)
	if fw == 0 {
		ab = a9
		ai = cw
		goto i
	}
	bb = 3
	cy = B + bb
	bc = x - bb
	bd = 0
	cz = A + bb
	if base.B2i32(cz&bb == bd)|base.B2i32(bc == bd) != bd {
		O = bc
		aa = cz
		P = cy
		aq = base.B2i32(bc != bd)
		goto l
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(fx)
	if fx == 0 {
		ab = bc
		ai = cy
		goto i
	}
	cA = 4
	fy = x - cA
	O = fy
	aa = A + cA
	P = B + cA
	aq = base.B2i32(fy != 0)
	goto l
cM:
	ab = O
	ai = P
	goto i
cQ:
	ab = cG
	ai = bi
	goto i
cR:
	base.MemoryFill(m, ai, int32(0), ab)
	goto cS
ai:
	*(*uint16)(unsafe.Add(a, uint32(e)+180)) = uint16(fK)
	if (D^C)&3 != 0 {
		goto cT
	}
	fM = 0
	fN = base.B2i32(y != fM)
	if C&3 == fM {
		goto cU
	}
	if y == 0 {
		goto cV
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(fO)
	if fO == 0 {
		goto cW
	}
	cM = 1
	cN = D + cM
	bj = y - cM
	bk = 0
	cO = C + cM
	if base.B2i32(cO&3 == bk)|base.B2i32(bj == bk) == bk {
		goto cX
	}
	Q = bj
	ac = cO
	R = cN
	as = base.B2i32(bj != bk)
m:
	if as == 0 {
		c3 = R
		goto ap
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if kS == 0 {
		goto cY
	}
	if uint32(Q) < 4 {
		bs = Q
		cZ = ac
		bt = R
		goto aq
	}
	cV = Q
	bq = ac
	br = R
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bq)))
	fT = -2139062144
	if (16843008-cW|cW)&fT != fT {
		fW = cV
		fX = bq
		fY = br
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cW
	cX = 4
	fU = br + cX
	fV = bq + cX
	cY = cV - cX
	if 3 < uint32(cY) {
		cV = cY
		bq = fV
		br = fU
		goto cZ
	}
	bs = cY
	cZ = fV
	bt = fU
aq:
	if bs == 0 {
		c3 = bt
		goto ap
	}
	fW = bs
	fX = cZ
	fY = bt
c0:
	c0 = fW
	c1 = fX
	bu = fY
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(fZ)
	if fZ == 0 {
		goto c2
	}
	c2 = 1
	f0 = bu + c2
	f1 = c0 - c2
	if f1 != 0 {
		c0 = f1
		c1 = c1 + c2
		bu = f0
		goto c1
	}
	c3 = f0
ap:
	ad = 0
	aj = c3
j:
	if ad != 0 {
		goto c3
	}
c4:
	goto J
ce:
	fL = 25542640
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = fL
	D = fL
	goto ai
cT:
	bs = y
	cZ = C
	bt = D
	goto aq
cU:
	Q = y
	ac = C
	R = D
	as = fN
	goto m
cV:
	Q = y
	ac = C
	R = D
	as = fN
	goto m
cW:
	ad = y
	aj = D
	goto j
cX:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(fP)
	if fP == 0 {
		ad = bj
		aj = cN
		goto j
	}
	cP = 2
	cQ = D + cP
	bl = y - cP
	bm = 0
	cR = C + cP
	if base.B2i32(cR&3 == bm)|base.B2i32(bl == bm) != bm {
		Q = bl
		ac = cR
		R = cQ
		as = base.B2i32(bl != bm)
		goto m
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fQ)
	if fQ == 0 {
		ad = bl
		aj = cQ
		goto j
	}
	bn = 3
	cS = D + bn
	bo = y - bn
	bp = 0
	cT = C + bn
	if base.B2i32(cT&bn == bp)|base.B2i32(bo == bp) != bp {
		Q = bo
		ac = cT
		R = cS
		as = base.B2i32(bo != bp)
		goto m
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(fR)
	if fR == 0 {
		ad = bo
		aj = cS
		goto j
	}
	cU = 4
	fS = y - cU
	Q = fS
	ac = C + cU
	R = D + cU
	as = base.B2i32(fS != 0)
	goto m
cY:
	ad = Q
	aj = R
	goto j
c2:
	ad = c0
	aj = bu
	goto j
c3:
	base.MemoryFill(m, aj, int32(0), ad)
	goto c4
cf:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	if c8 != 25542640 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 0
	goto ck
c5:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto c6
cl:
	if c9 != 25542640 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = 0
	goto cm
c7:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto c8
cn:
	da = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if da == 0 {
		goto al
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(da)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	m.StepsLeft = b - 1
	m.T0[k2].(func(*base.Module, int32))(m, da)
	a = m.M
	b = m.StepsLeft
	goto al
co:
	db = *(*int32)(unsafe.Add(a, uint32(S)+52))
	f8 = 0
	if base.B2i32(db == f8)|base.B2i32(db == 25542640) == f8 {
		goto c9
	}
da:
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if 0 < f9 {
		goto db
	}
dc:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if k5 == 0 {
		goto ar
	}
	ge = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if ge == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, ge)
	a = m.M
	b = m.StepsLeft
ar:
	if S != 25542640 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 0
	goto cp
c9:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	dc = 0
	ga = f9
	gb = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(k3+dc)))
	gc = 0
	if base.B2i32(dd == gc)|base.B2i32(dd == 25542640) == gc {
		goto dg
	}
	de = ga
dh:
	gd = gb + 1
	if gd < de {
		dc = dc + 4
		ga = de
		gb = gd
		goto df
	}
	goto dc
dg:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	k4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	de = k4
	goto dh
dd:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto de
cq:
	df = *(*int32)(unsafe.Add(a, uint32(T)+52))
	gf = 0
	if base.B2i32(df == gf)|base.B2i32(df == 25542640) == gf {
		goto di
	}
dj:
	gg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if 0 < gg {
		goto dk
	}
dl:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if k8 == 0 {
		goto as
	}
	gl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if gl == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, gl)
	a = m.M
	b = m.StepsLeft
as:
	if T != 25542640 {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = 0
	goto H
di:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto dj
dk:
	dg = 0
	gh = gg
	gi = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(k6+dg)))
	gj = 0
	if base.B2i32(dh == gj)|base.B2i32(dh == 25542640) == gj {
		goto dp
	}
	di = gh
dq:
	gk = gi + 1
	if gk < di {
		dg = dg + 4
		gh = di
		gi = gk
		goto do
	}
	goto dl
dp:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	k7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = k7
	goto dq
dm:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto dn
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+1480)) = bv
	la = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+1528)) = la
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(lb)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dj
	goto p
cs:
	base.MemoryCopy(m, bS, dj, gq)
	goto ct
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = c
	v = c
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	m.StepsLeft = b
	return
aP:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if lt == 1 {
		goto dr
	}
ds:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bx
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d8
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bx)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d8
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = d8
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if lv == 1 {
		goto dt
	}
	oE = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = oE
at:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(ly)
	lz = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = lC
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(lD)
	oJ = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = oJ
	lE = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = lE
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(lF)
	lG = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = lG
	goto aQ
dr:
	gy = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if gy != 25542640 {
		goto du
	}
dv:
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+56)) = uint8(lu)
	goto ds
du:
	m.StepsLeft = b - 1
	Fn1062(m, gy)
	a = m.M
	b = m.StepsLeft
	goto dv
dt:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dl != 0 {
		goto dw
	}
	dm = bx
	gB = bw
dx:
	if dm == 0 {
		goto at
	}
	lx = *(*int32)(unsafe.Add(a, uint32(g)+48))
	base.MemoryCopy(m, gB, lx, dm)
	goto at
dw:
	gz = 1
	m.StepsLeft = b - 1
	gA = Fn1063(m, gz, dl)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(i)+56)) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = dl
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = gA
	lw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dm = lw
	gB = gA
	goto dx
u:
	w = l1 + 352
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g8
	goto u
aR:
	g8 = 5
	goto au
aS:
	g8 = 1
	goto au
aT:
	gL = int32(*(*int16)(unsafe.Add(a, uint32(d)+620)))
	lM = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if gL <= lM {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = gL
	goto k
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+324)) = gM
	goto aV
aW:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if lR == 1 {
		goto dy
	}
dz:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = do
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = do
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = d9
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = d9
	goto k
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if gO != 25542640 {
		goto dA
	}
dB:
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(lS)
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn1062(m, gO)
	a = m.M
	b = m.StepsLeft
	goto dB
aX:
	gS = bB
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = gS - 1
	lU = *(*int32)(unsafe.Add(a, uint32(g)+48))
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(dp+lU))) = uint8(lV)
	lW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gT = lW - gR
	if gT < dp {
		gS = dp
		goto dC
	}
	gV = gT
	goto aY
aZ:
	gW = 8
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
a3:
	gX = int32(*(*int16)(unsafe.Add(a, uint32(d)+212)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	if gX <= l7 {
		w = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+388)) = gX
	w = n
	goto w
a4:
	*(*int32)(unsafe.Add(a, uint32(l1)+388)) = gY
	goto a5
a6:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	if mc == 1 {
		goto dD
	}
dE:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = dr
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = dr
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ea
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dr)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = ea
	goto v
dD:
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if g0 != 25542640 {
		goto dF
	}
dG:
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+56)) = uint8(md)
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1062(m, g0)
	a = m.M
	b = m.StepsLeft
	goto dG
a7:
	g4 = bC
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = g4 - 1
	mf = *(*int32)(unsafe.Add(a, uint32(n)+48))
	mg = 0
	*(*uint8)(unsafe.Add(a, uint32(ds+mf))) = uint8(mg)
	mh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g5 = mh - g3
	if g5 < ds {
		g4 = ds
		goto dH
	}
	g7 = g5
	goto a8
a9:
	if l2 != 0 {
		goto dI
	}
	ak = 0
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ae != ms {
		s = ak
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if au != mt {
		s = ak
		goto a
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if mu != mv {
		s = ak
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	mw = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if dt != mw {
		s = ak
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+40))
	mx = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if du != mx {
		s = ak
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if ha != my {
		s = ak
		goto a
	}
	if au == 0 {
		goto av
	}
	if ha != 0 {
		goto dJ
	}
	hb = ae + au
	if hb < dt {
		goto dK
	}
	I = hb
dL:
	if du < ae {
		goto dM
	}
	U = ae
dN:
	eb = *(*int64)(unsafe.Add(a, uint32(w)+48))
	hc = base.I32_wrap_i64(eb)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+56)))
	ec = *(*int64)(unsafe.Add(a, uint32(g)+48))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+56)))
	if mB&1 != 0 {
		goto dO
	}
	if hd&1 != 0 {
		goto dP
	}
	if I <= U {
		goto av
	}
	hs = ae ^ -1
	dD = I
	dE = (hs + I) << 2
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(hs+dD) <= 15)&base.B2i32(int64(uint64(ec^eb)>>(uint(base.I64_extend_i32_u(dE))%64))&15 != 0) != 0 {
		s = ak
		goto a
	}
	ht = dD - 1
	if U < ht {
		dD = ht
		dE = dE - 4
		goto dQ
	}
av:
	s = 1
a:
	dF = s
aw:
	if dF != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = 2
	dG = 32
ax:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+944)))
	switch dG | mG {
	case 0, 1, 16:
		goto dS
	case 2, 17, 18:
		goto dT
	case 3, 19, 32, 33, 34, 35:
		goto dU
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	Fn9912(m, v, l1, d+472, d - -64, l3)
	a = m.M
	b = m.StepsLeft
	goto b
dS:
	nD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nD <= 0 {
		goto dV
	}
dW:
	goto b
dT:
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bD
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882208
	if d != i {
		goto dX
	}
dY:
	mV = m.G0
	f = mV - 416
	m.G0 = f
	mW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < mW {
		goto n
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+936)))
	if mX == 1 {
		goto dZ
	}
	m.StepsLeft = b - 1
	Fn9912(m, v, l1, d+472, d - -64, l3)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = f + 416
	*(*int32)(unsafe.Add(a, uint32(d))) = 25882208
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if nC != 1 {
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h7 != 25542640 {
		goto d0
	}
d1:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h8
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(h8)
	goto b
dI:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = g9
	dG = g9
	goto ax
dJ:
	mz = *(*int32)(unsafe.Add(a, uint32(g)+32))
	mA = *(*int32)(unsafe.Add(a, uint32(w)+32))
	oK = *(*float64)(unsafe.Add(a, uint32(g)+24))
	oL = *(*float64)(unsafe.Add(a, uint32(w)+24))
	dF = base.B2i32(mz == mA) & base.F64_eq(oK, oL)
	goto aw
dK:
	I = dt
	goto dL
dM:
	U = du
	goto dN
dO:
	he = base.I32_wrap_i64(ec)
	if hd&1 == 0 {
		goto d2
	}
	hj = 1
	if I <= U {
		s = hj
		goto a
	}
	dz = ae ^ -1
	aJ = I
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = dz + aJ
	if base.B2i32(hk < 0)|base.B2i32(au <= hk) != 0 {
		goto ay
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+(dz+he)))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+(hc+dz)))))
	if mD == mE {
		goto ay
	}
	dF = 0
	goto aw
d2:
	dv = ae ^ -1
	dw = (I + dv) << 2
	av = I
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = base.B2i32(av <= U)
	if av <= U {
		s = hf
		goto a
	}
	hg = 0
	dx = av + dv
	if dx < hg {
		dy = hg
		goto az
	}
	if au <= dx {
		dy = 0
		goto az
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(av+(he+dv)))))
	dy = mC
az:
	hh = 15
	if uint32(dx) <= uint32(hh) {
		goto d5
	}
	hi = 0
d6:
	if dy&255 == hi {
		dw = dw - 4
		av = av - 1
		goto d4
	}
	s = hf
	goto a
d5:
	hi = base.I32_wrap_i64(int64(uint64(eb)>>(uint(base.I64_extend_i32_u(dw))%64))) & hh
	goto d6
d7:
	s = hj
	goto a
ay:
	hl = aJ - 1
	if U < hl {
		aJ = hl
		goto d3
	}
	goto d7
dP:
	dA = ae ^ -1
	aw = I
	dB = (I + dA) << 2
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = base.B2i32(aw <= U)
	if aw <= U {
		s = hm
		goto a
	}
	hn = 0
	ho = 15
	dC = aw + dA
	if uint32(dC) <= uint32(ho) {
		goto d9
	}
	hp = hn
ea:
	hq = 0
	if base.B2i32(dC < hq)|base.B2i32(au <= dC) == hq {
		goto eb
	}
	hr = hn
ec:
	if hp == hr&255 {
		aw = aw - 1
		dB = dB - 4
		goto d8
	}
	s = hm
	goto a
d9:
	hp = base.I32_wrap_i64(int64(uint64(ec)>>(uint(base.I64_extend_i32_u(dB))%64))) & ho
	goto ea
eb:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(aw+(hc+dA)))))
	hr = mF
	goto ec
dR:
	*(*int32)(unsafe.Add(a, uint32(l1)+416)) = 1
	dG = 16
	goto ax
dX:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if mH == 1 {
		goto ed
	}
ee:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bE
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ed
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ed
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ed
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if mJ == 1 {
		goto ef
	}
	oH = *(*int64)(unsafe.Add(a, uint32(i)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = oH
aA:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(mM)
	mN = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = mQ
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(mR)
	oM = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = oM
	mS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = mS
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = mU
	goto dY
ed:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if hu != 25542640 {
		goto eg
	}
eh:
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(mI)
	goto ee
eg:
	m.StepsLeft = b - 1
	Fn1062(m, hu)
	a = m.M
	b = m.StepsLeft
	goto eh
ef:
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dH != 0 {
		goto ei
	}
	dI = bE
	hx = bD
ej:
	if dI == 0 {
		goto aA
	}
	mL = *(*int32)(unsafe.Add(a, uint32(i)+48))
	base.MemoryCopy(m, hx, mL, dI)
	goto aA
ei:
	hv = 1
	m.StepsLeft = b - 1
	hw = Fn1063(m, hv, dH)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dH
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hw
	mK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dI = mK
	hx = hw
	goto ej
dZ:
	dJ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(dJ)
	hy = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hy
	t = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(t)
	mY = 65533
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mY)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25882588
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = -2
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = t
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(f)+408)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(f)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f)+392)) = t
	*(*uint8)(unsafe.Add(a, uint32(f)+368)) = uint8(t)
	hz = 2
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = hz
	mZ = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+354)) = uint8(mZ)
	*(*uint16)(unsafe.Add(a, uint32(f)+352)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(f)+348)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = 25879776
	*(*int64)(unsafe.Add(a, uint32(f)+328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(f)+316)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(f)+256)) = uint16(hz)
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = hy
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 25886640
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+232)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = 25887160
	*(*uint8)(unsafe.Add(a, uint32(f)+224)) = uint8(dJ)
	hA = 25882712
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = hA
	*(*uint8)(unsafe.Add(a, uint32(f)+216)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = hA
	*(*int64)(unsafe.Add(a, uint32(f)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = 25888440
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = t
	m0 = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+156)) = uint16(m0)
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = f + 376
	dK = *(*int32)(unsafe.Add(a, uint32(v)+1016))
	if dK == t {
		goto ek
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+8))
	m.StepsLeft = b - 1
	m.T0[m2].(func(*base.Module, int32, int32, int32, int32))(m, dK, d, f+8, l3)
	a = m.M
	b = m.StepsLeft
	m3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < m3 {
		goto f
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+164)))
	if m4 == 1 {
		goto el
	}
	aK = int32(*(*int16)(unsafe.Add(a, uint32(f)+158)))
	if aK == -1 {
		goto em
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	if m6 != 1 {
		goto aB
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if m7+m8-1 <= aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
aB:
	hC = int32(*(*int16)(unsafe.Add(a, uint32(f)+156)))
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if m9 < hC {
		goto en
	}
eo:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bF == 0 {
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= hD {
		goto ep
	}
	hF = hD + bF - 1
	if hF < aK {
		goto f
	}
	hG = 1
	hH = hF - aK + hG
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if nc == hG {
		goto eq
	}
	oI = *(*int64)(unsafe.Add(a, uint32(d)+48))
	iW = -1
	hK = bF - hH
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = oI & (iW<<(uint(base.I64_extend_i32_u(hK<<2))%64) ^ iW)
	hL = hK
er:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hL
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
f:
	dN = f + 344
	hM = 4
	bG = l1 + hM
	aL = 0
	m.StepsLeft = b - 1
	hN = Fn9554(m, f+8|hM, d, bG, aL, l3)
	a = m.M
	b = m.StepsLeft
	hO = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ng = *(*int32)(unsafe.Add(a, uint32(hO)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+8))
	m.StepsLeft = b - 1
	ni = m.T0[nh].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, hO, bG, aL, hN, l3)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(f)+192))
	hQ = hN + ni
	nj = *(*int32)(unsafe.Add(a, uint32(hP)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	m.StepsLeft = b - 1
	nl = m.T0[nk].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, hP, bG, aL, hQ, l3)
	a = m.M
	b = m.StepsLeft
	hR = *(*int32)(unsafe.Add(a, uint32(f)+188))
	nm = *(*int32)(unsafe.Add(a, uint32(hR)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+8))
	m.StepsLeft = b - 1
	no = m.T0[nn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, hR, bG, aL, hQ+nl, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25882588
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	if np == aL {
		goto aC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if hS == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, hS)
	a = m.M
	b = m.StepsLeft
aC:
	*(*int32)(unsafe.Add(a, uint32(dN))) = 25879776
	V = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if V != 0 {
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 25886640
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	if nt&4 == 0 {
		goto N
	}
	nu = *(*int32)(unsafe.Add(a, uint32(f)+268))
	h0 = nu - 4
	nv = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = nv - 1
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	if h1 != 0 {
		goto N
	}
	nw = *(*int32)(unsafe.Add(a, uint32(f)+268))
	h2 = nw - 4
	if h2 == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, h2)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = 25887160
	aM = *(*int32)(unsafe.Add(a, uint32(f)+236))
	if aM == 0 {
		goto aD
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if nx == 0 {
		goto aE
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if h3 == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, h3)
	a = m.M
	b = m.StepsLeft
aE:
	if aM == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25837860
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if ny&4 == 0 {
		goto n
	}
	nz = *(*int32)(unsafe.Add(a, uint32(f)+52))
	h4 = nz - 4
	nA = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = nA - 1
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	if h5 != 0 {
		goto n
	}
	nB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	h6 = nB - 4
	if h6 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, h6)
	a = m.M
	b = m.StepsLeft
	goto n
ek:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto f
el:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
em:
	hB = int32(*(*int16)(unsafe.Add(a, uint32(f)+156)))
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if hB <= m5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hB
	goto f
en:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hC
	goto eo
ep:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if na == 1 {
		goto eu
	}
ev:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dL
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dL
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ee
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ee
	goto f
eu:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if hE != 25542640 {
		goto ew
	}
ex:
	nb = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(nb)
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn1062(m, hE)
	a = m.M
	b = m.StepsLeft
	goto ex
eq:
	hI = bF
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = hI - 1
	nd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ne = 0
	*(*uint8)(unsafe.Add(a, uint32(dM+nd))) = uint8(ne)
	nf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hJ = nf - hH
	if hJ < dM {
		hI = dM
		goto ey
	}
	hL = hJ
	goto er
es:
	dO = *(*int32)(unsafe.Add(a, uint32(V)+52))
	hT = 0
	if base.B2i32(dO == hT)|base.B2i32(dO == 25542640) == hT {
		goto ez
	}
eA:
	hU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 0 < hU {
		goto eB
	}
eC:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if ns == 0 {
		goto aF
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if hZ == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, hZ)
	a = m.M
	b = m.StepsLeft
aF:
	if V != 25542640 {
		goto eD
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = 0
	goto et
ez:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	goto eA
eB:
	dP = 0
	hV = hU
	hW = 0
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(nq+dP)))
	hX = 0
	if base.B2i32(dQ == hX)|base.B2i32(dQ == 25542640) == hX {
		goto eG
	}
	dR = hV
eH:
	hY = hW + 1
	if hY < dR {
		dP = dP + 4
		hV = dR
		hW = hY
		goto eF
	}
	goto eC
eG:
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
	nr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dR = nr
	goto eH
eD:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto eE
d0:
	m.StepsLeft = b - 1
	Fn1062(m, h7)
	a = m.M
	b = m.StepsLeft
	goto d1
dV:
	ax = d + 472
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+936)))
	if nE == 1 {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn9912(m, v, l1, ax, d - -64, l3)
	a = m.M
	b = m.StepsLeft
aG:
	goto dW
eI:
	aN = l1 + 4
	dS = 0
	m.StepsLeft = b - 1
	dT = Fn9554(m, d+476, l1+288, aN, dS, l3)
	a = m.M
	b = m.StepsLeft
	h9 = *(*int32)(unsafe.Add(a, uint32(ax)+188))
	nF = *(*int32)(unsafe.Add(a, uint32(h9)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+8))
	m.StepsLeft = b - 1
	ia = m.T0[nG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h9, aN, dS, dT, l3)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(ax)+184))
	nH = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	if !(dS < nH) {
		ib = 0
		ic = ia + dT
		nK = *(*int32)(unsafe.Add(a, uint32(dU)))
		nL = *(*int32)(unsafe.Add(a, uint32(nK)+8))
		m.StepsLeft = b - 1
		nM = m.T0[nL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dU, aN, ib, ic, l3)
		a = m.M
		b = m.StepsLeft
		id = *(*int32)(unsafe.Add(a, uint32(ax)+180))
		nN = *(*int32)(unsafe.Add(a, uint32(id)))
		nO = *(*int32)(unsafe.Add(a, uint32(nN)+8))
		m.StepsLeft = b - 1
		nP = m.T0[nO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, id, aN, ib, nM+ic, l3)
		a = m.M
		b = m.StepsLeft
		goto aG
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ax)+180))
	m.StepsLeft = b - 1
	nJ = Fn9782(m, d+608, dU, nI, aN, ia+dT, l3)
	a = m.M
	b = m.StepsLeft
	goto aG
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(W)+52))
	ig = 0
	if base.B2i32(dW == ig)|base.B2i32(dW == 25542640) == ig {
		goto eJ
	}
eK:
	ih = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if 0 < ih {
		goto eL
	}
eM:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if nT == 0 {
		goto aH
	}
	im = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if im == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
aH:
	if W != 25542640 {
		goto eN
	}
eO:
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = 0
	goto bb
eJ:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto eK
eL:
	dX = 0
	ii = ih
	ij = 0
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(nR+dX)))
	ik = 0
	if base.B2i32(dY == ik)|base.B2i32(dY == 25542640) == ik {
		goto eQ
	}
	dZ = ii
eR:
	il = ij + 1
	if il < dZ {
		dX = dX + 4
		ii = dZ
		ij = il
		goto eP
	}
	goto eM
eQ:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	nS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dZ = nS
	goto eR
eN:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto eO
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+52))
	iv = 0
	if base.B2i32(d1 == iv)|base.B2i32(d1 == 25542640) == iv {
		goto eS
	}
eT:
	iw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if 0 < iw {
		goto eU
	}
eV:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if n6 == 0 {
		goto aI
	}
	iB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if iB == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
aI:
	if X != 25542640 {
		goto eW
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = 0
	goto bd
eS:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto eT
eU:
	d2 = 0
	ix = iw
	iy = 0
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(n4+d2)))
	iz = 0
	if base.B2i32(d3 == iz)|base.B2i32(d3 == 25542640) == iz {
		goto eZ
	}
	d4 = ix
e0:
	iA = iy + 1
	if iA < d4 {
		d2 = d2 + 4
		ix = d4
		iy = iA
		goto eY
	}
	goto eV
eZ:
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
	n5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d4 = n5
	goto e0
eW:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto eX
be:
	iL = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = iL
	iM = d5 - iL
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = iM
	bI = iM
	goto ab
bf:
	iN = oi
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = bH + 1
	bI = iO
	goto ab
bi:
	iP = om
	goto bj
bk:
	iQ = op
	goto bl
}
func Fn10059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, jh, e, ji, jj, jk, jl, d9, p, ea, eb, q, g, a1, U, jm int32
	var f, jn, ec, ed, ee, jo, bI, jp, a2, ef, jq, bJ, bK, jr, ar, bL int32
	var eg, bM, eh, js, jt, c, d, s, ju, ei, ej, ek, jv, el, jw, a3 int32
	var em, jx, bN, bO, jy, as, bP, en, bQ, eo, jz, jA, jB, bR, jC, jD int32
	var bS, jE, ep, jF, jG, jH, jI, jJ, eq, er, bT, jK, jL, jM, jN, es int32
	var et, jO, jP, jQ, jR, jS, bU, eu, jT, u, ev, jU, n, jV, ew, bV int32
	var bW, ex, ey, jW, jX, ez, eA, bX, bY, jY, jZ, j0, j1, eB, eC, j2 int32
	var eD, bZ, b0, eE, eF, b1, y, b2, eG, eH, b3, eI, eJ, j3, b4, eK int32
	var j4, b5, eL, j5, eM, j6, j7, j8, eN, at, a4, j9, ka, ah, V, b6 int32
	var z, eO, aa, eP, W, b7, kb, eQ, kc, kd, ke, kf, A, eR, eS, eT int32
	var eU, v, X, eV, eW, eX, a5, eY, eZ, e0, e1, e2, e3, ai, e4, a6 int32
	var aj, e5, w, B, o, t, a7, au, kg, e6, e7, kh, ki, kj, kk, kl int32
	var e8, e9, fa, b8, km, fb, av, fc, fd, ab, kn, h, a8, ko, kp, j int32
	var kq, kr, b9, fe, ff, fg, ks, ca, kt, fh, ku, kv, fi, kw, cb, kx int32
	var ky, kz, kA, cc, fj, a9, ac, cd, aw, ce, fk, ad, fl, fm, fn, fo int32
	var fp, fq, cf, fr, ba, bb, fs, ax, kB, cg, ft, fu, fv, fw, fx, ch int32
	var ci, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, cj, bc int32
	var ck, cl, cm, cn, kP, kQ, fy, fz, co, ay, cp, fA, fB, cq, fC, fD int32
	var fE, fF, fG, fH, cr, bd, be, bf, bg, kR, bh, az, aA, fI, kS, kT int32
	var fJ, cs, fK, ct, fL, kU, fM, fN, fO, fP, fQ, kV, cu, cv, kW, cw int32
	var bi, fR, bj, kX, kY, fS, kZ, k0, fT, k1, fU, cx, fV, cy, cz, cA int32
	var fW, fX, fY, fZ, k2, aB, bk, f0, cB, k3, ae, cC, k4, f1, f2, k5 int32
	var k6, f3, k7, f4, f5, k8, bl, cD, k9, f6, la, lb, lc, aC, f7, bm int32
	var f8, C, ld, aD, k, bn, f9, ga, gb, ak, le, lf, lg, lh, li, lj int32
	var gc, gd, D, lk, aE, l, aF, ge, gf, gg, al, ll, lm, ln, lo, lp int32
	var gh, lq, gi, lr, aG, ls, gj, gk, gl, lt, cE, cF, gm, gn, gp, gq int32
	var gr, lu, lv, lw, lx, ly, gs, bo, gt, gu, cG, lz, gv, lA, gw, lB int32
	var lC, lD, gx, gy, bp, bq, br, bs, cH, E, cI, gz, gA, cJ, gB, gC int32
	var lE, cK, gD, lF, cL, gE, lG, gF, lH, aH, cM, gG, cN, gH, gI, i int32
	var lI, lJ, gJ, lK, lL, lM, lN, lO, gK, gL, gM, lP, bt, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, lY, lZ, bu, bv, gN, gO, l2, aI, aJ, F, cO int32
	var gP, gQ, cP, gR, gS, l3, cQ, gT, l4, cR, gU, l5, gV, l6, l7, l8 int32
	var aK, aL, G, cS, gW, gX, cT, gY, gZ, l9, cU, g0, ma, cV, g1, mb int32
	var g2, mc, md, me, mf, mg, cW, mh, mi, g3, g4, mj, mk, aM, ml, g5 int32
	var g6, cX, g7, mm, mn, mo, cY, cZ, mp, mq, mr, g8, ms, H, Y, aN int32
	var am, mt, aO, c0, g9, c1, ha, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, aP, c2, hb, c3, hc, c4, c5, aQ, mE, hd, mF, c6, mG, mH, c7 int32
	var I, c8, he, hf, c9, hg, hh, mI, da, hi, mJ, db, hj, mK, hk, dc int32
	var J, dd, hl, hm, de, hn, ho, mL, df, hp, mM, dg, hq, mN, hr, mO int32
	var aR, dh, hs, di, ht, dj, dk, aS, mP, hu, dl, dm, mQ, dn, mR, mS int32
	var K, do, hv, hw, dp, hx, hy, mT, dq, hz, mU, dr, hA, mV, hB, L int32
	var ds, hC, hD, dt, hE, hF, mW, du, hG, mX, dv, hH, mY, hI, hJ, mZ int32
	var m0, aT, dw, hK, dx, hL, dy, dz, aU, m1, hM, m2, dA, m3, m4, dB int32
	var N, dC, hN, hO, dD, hP, hQ, m5, dE, hR, m6, dF, hS, m7, hT, dG int32
	var O, dH, hU, hV, dI, hW, hX, m8, dJ, hY, m9, dK, hZ, na, h0, h1 int32
	var dL, nb, nc, h2, nd, ne, P, nf, af, ng, nh, ni, bw, h3, nj, Q int32
	var R, nk, S, nl, nm, nn, h4, no, dM, h5, np, h6, nq, h7, nr, ns int32
	var nt, nu, r, x, dN, h8, h9, nv, ia, ib, nw, dO, nx, ny, nz, ic int32
	var nA, id, ie, nB, ig, nC, nD, nE, ih, nF, dP, ii, nG, ij, nH, bx int32
	var nI, nJ, dQ, ik, nK, il, nL, im, nM, in, io, nN, ip, iq, ir, dR int32
	var nO, nP, nQ, dS, dT, nR, nS, nT, by, nU, ag, is, dU, dV, it, iu int32
	var nV, iv, iw, nW, nX, T, dW, ix, iy, dX, iz, iA, nY, dY, iB, nZ int32
	var dZ, iC, n0, iD, aV, iE, iF, bz, bA, n1, iG, iH, d0, bB, iI, iJ int32
	var bC, bD, n2, iK, iL, d1, bE, n3, n4, aW, d2, iM, d3, iN int32
	var aX, an, ao, n5, n6, n7, iO, n8, n9, aY, oa, ob, d4, bF, iP, oc int64
	var d5, iQ, od, iR, d6, iS, oe, iT, d7, iU, iV, iW, iX, iY, iZ, i0 int64
	var d8, i1, i2, i3, i4, i5, i6, ap, bG, i7, of, og, oh, oi, i8, i9 int64
	var oj, ok, ol, om, on, Z, aZ, ja, oo, op, oq, or, os, ot, ou, ov int64
	var ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL int64
	var aq, jb, jc, jd, je, jf, oM, jg, bH float64
	_, _, _, _, _ = jE, jY, j0, j8, lt
	a0 = 0
	aX = 0
	jh = m.G0
	e = jh - 512
	m.G0 = e
	ji = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 < ji {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if jj == 0 {
		goto ax
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+156))
	m.StepsLeft = b - 1
	d9 = m.T0[jl].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+480)) = uint8(p)
	ea = 25543456
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = ea
	eb = d9 + 1932
	m.StepsLeft = b - 1
	Fn8478(m, e+480, eb)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = q + 8
	a1 = q + 1000
	U = q + 3392
	jm = m.G0
	f = jm - 464
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+340)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = -2
	jn = 65533
	*(*uint16)(unsafe.Add(a, uint32(f)+308)) = uint16(jn)
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = p
	ec = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+270)) = uint8(ec)
	*(*uint16)(unsafe.Add(a, uint32(f)+268)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(f)+264)) = p
	ed = 25879776
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = ed
	*(*uint8)(unsafe.Add(a, uint32(f)+258)) = uint8(ec)
	*(*uint16)(unsafe.Add(a, uint32(f)+256)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = ed
	an = 0
	*(*int64)(unsafe.Add(a, uint32(f)+240)) = an
	ee = 2
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = ee
	*(*int32)(unsafe.Add(a, uint32(f)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+400)) = an
	*(*uint16)(unsafe.Add(a, uint32(f)+396)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(f)+388)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = ee
	*(*uint8)(unsafe.Add(a, uint32(f)+360)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+352)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(f)+344)) = an
	jo = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(jo)
	*(*uint16)(unsafe.Add(a, uint32(f)+384)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(f)+376)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+368)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+412)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+416)) = ea
	*(*uint8)(unsafe.Add(a, uint32(f)+420)) = uint8(p)
	bI = f + 416
	jp = m.G0
	a2 = jp - 32
	m.G0 = a2
	ef = *(*int32)(unsafe.Add(a, _consts[12]))
	if ef == 0 {
		goto ay
	}
	bJ = ef
az:
	if bI == bJ {
		goto aA
	}
	bK = f + 420
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if jr != 2 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+28))
	if ar == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eg = 0
	if base.B2i32(bL == eg)|base.B2i32(bL == 25542640) == eg {
		goto aB
	}
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eh = 0
	if base.B2i32(bM == eh)|base.B2i32(bM == 25542640) == eh {
		goto aD
	}
aE:
	if ar == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
f:
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(js)
	m.StepsLeft = b - 1
	Fn8478(m, bK, bJ+4)
	a = m.M
	b = m.StepsLeft
aA:
	m.G0 = a2 + 32
	jt = m.G0
	c = jt - 224
	m.G0 = c
	d = f + 8
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = -2
	ju = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+76)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	ei = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(ei)
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	ej = 25879776
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ej
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(ei)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ej
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	ek = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = ao
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ek
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ao
	jv = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(jv)
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(d)+188)) = uint8(s)
	el = f + 192
	jw = m.G0
	a3 = jw - 32
	m.G0 = a3
	em = *(*int32)(unsafe.Add(a, _consts[12]))
	if em == 0 {
		goto aF
	}
	bN = em
aG:
	if el == bN {
		goto aH
	}
	bO = f + 196
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if jy != 2 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(el)+28))
	if as == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(as)+8))
	en = 0
	if base.B2i32(bP == en)|base.B2i32(bP == 25542640) == en {
		goto aI
	}
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eo = 0
	if base.B2i32(bQ == eo)|base.B2i32(bQ == 25542640) == eo {
		goto aK
	}
aL:
	if as == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
g:
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(jz)
	m.StepsLeft = b - 1
	Fn8478(m, bO, bN+4)
	a = m.M
	b = m.StepsLeft
aH:
	m.G0 = a3 + 32
	jA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(jA)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+188, eb)
	a = m.M
	b = m.StepsLeft
	jB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	switch jB - 1 {
	case 0, 1:
		goto aM
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	m.StepsLeft = b - 1
	bS = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bS
	ep = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ep == 0 {
		goto aP
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	jH = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+266)) = uint8(jH)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = jG
	jI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	Fn9693(m, q+1268, jI, g, l1)
	a = m.M
	b = m.StepsLeft
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2384)))
	if jJ != 0 {
		goto aQ
	}
	eq = 264
aR:
	er = eq
aS:
	bT = er + a1 + 4
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bT
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if jK != 1 {
		goto z
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if jL != 0 {
		goto z
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if jM&1 != 0 {
		goto aT
	}
z:
	jN = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(jN)
	es = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(es)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = es
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25882852
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 5789784
	et = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = et
	m.StepsLeft = b - 1
	jO = Fn1018(m, et)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jO
	n5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n5
	m.StepsLeft = b - 1
	Fn9512(m, c+164, c+8)
	a = m.M
	b = m.StepsLeft
aU:
	u = c + 16
	ev = c + 184
	jU = m.G0
	n = jU - 48
	m.G0 = n
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if jV == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+4)))
	switch jW {
	case 0:
		bX = 8637602
		goto h
	case 1:
		goto aW
	case 2:
		goto aX
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 512
	m.StepsLeft = b
	return
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(a2)+28)) = 0
	m.StepsLeft = b - 1
	jq = Fn8475(m, a2+28)
	a = m.M
	b = m.StepsLeft
	bJ = jq
	goto az
aB:
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(a3)+28)) = 0
	m.StepsLeft = b - 1
	jx = Fn8475(m, a3+28)
	a = m.M
	b = m.StepsLeft
	bN = jx
	goto aG
aI:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if bR == 0 {
		goto y
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bR)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	m.StepsLeft = b - 1
	m.T0[jD].(func(*base.Module, int32))(m, bR)
	a = m.M
	b = m.StepsLeft
	goto y
aN:
	m.StepsLeft = b - 1
	jE = Fn9313(m, bS, d9)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn9692(m, q+1004, g, l1)
	a = m.M
	b = m.StepsLeft
	jF = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+2384)) = uint8(jF)
	er = 0
	goto aS
aQ:
	eq = 0
	goto aR
A:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+720)))
	ka = *(*int32)(unsafe.Add(a, uint32(g)+724))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+96))
	V = *(*int32)(unsafe.Add(a, uint32(g)+76))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+712))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	z = *(*int32)(unsafe.Add(a, uint32(g)+72))
	eO = 0
	aa = *(*int32)(unsafe.Add(a, uint32(g)+84))
	eP = -1
	W = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if base.B2i32(a4 == eO)|base.B2i32(aa != eP)&base.B2i32(W != eP) == eO {
		goto aY
	}
	v = W
	X = aa
i:
	eV = 0
	if b6|base.B2i32(v == eV) == eV {
		goto aZ
	}
	e3 = 0
	if e3 < X {
		goto a0
	}
	ai = e3
a1:
	if ai < v {
		goto a2
	}
	e4 = ai
a3:
	if v < 0 {
		goto a4
	}
	a6 = e4
a5:
	if uint32(b6-1000) < 4294966297 {
		goto a6
	}
	aj = b6
a7:
	if z < 0 {
		w = a6
		B = ai
		o = aj
		t = -1
		goto j
	}
	if z < aj {
		w = a6
		B = ai
		o = aj
		t = aj
		goto j
	}
	if 999 < uint32(z) {
		goto a8
	}
	e5 = z
a9:
	w = a6
	B = ai
	o = aj
	t = e5
j:
	if j9 != 0 {
		goto ba
	}
	a7 = ka
bb:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = au
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if kg == au {
		goto bc
	}
	if base.F64_ne(aq, float64(0)) != 0 {
		goto bd
	}
	if ah&V != -1 {
		goto be
	}
	if W&aa != -1 {
		goto bf
	}
	if a4 == 0 {
		goto bg
	}
	i7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = i7
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = i7
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = at
	fF = 8
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fF
	fG = -1
	fH = fF
bh:
	bd = fH
	be = fG
	bf = -1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a7
	bg = f + 48
	of = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(bg))) = of
	og = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = oh
	kR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = kR
	bh = bd
	az = be
	aA = bf
B:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(fI)
	*(*uint16)(unsafe.Add(a, uint32(d)+102)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(o)
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*uint8)(unsafe.Add(a, uint32(d)+104)) = uint8(kS)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	if kT != 1 {
		goto bi
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(g)+56)))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(g)+728)))
	if 0 < fK {
		goto bj
	}
	ct = cs
bk:
	if 0 < cs {
		goto bl
	}
	fL = ct
bm:
	kU = *(*int32)(unsafe.Add(a, uint32(g)+88))
	fM = 5
	fN = fL
	fO = ct
	fP = kU
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fM
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(fP)
	*(*uint16)(unsafe.Add(a, uint32(d)+78)) = uint16(fO)
	*(*uint16)(unsafe.Add(a, uint32(d)+76)) = uint16(fN)
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if 0 < fQ {
		goto bo
	}
bp:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+45)))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+732)))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = k0
	fT = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if fT == -1 {
		bl = t
		cD = o
		goto C
	}
	if 9 <= t {
		goto bq
	}
	if base.B2i32(o < 2)|base.B2i32(t <= o) != 0 {
		aB = t
		bk = o
		goto br
	}
	cx = 0
	if cx < t {
		goto bs
	}
	if t == -1 {
		goto bt
	}
	fV = 1
	cy = fV
	cz = fV
	cA = 274
D:
	fW = cy
	fX = t
	fY = 1
	fZ = cA | cz<<16
bu:
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(fW)
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+104)) = uint8(k2)
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = fZ
	aB = fX
	bk = fY
br:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f0
	oi = int64(*(*uint8)(unsafe.Add(a, uint32(g)+46)))
	if aB < f0 {
		goto bv
	}
	cB = aB
bw:
	if cB == bk {
		goto bx
	}
	i8 = 0
by:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(fT<<16) | oi<<32 | i8 | base.I64_extend_i32_u(cB&255)
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if k3 != 2 {
		bl = aB
		cD = bk
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ae|cC == 0 {
		goto bz
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae|f1 == 0 {
		goto bA
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f3
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 3
	k7 = ae + cC
	*(*uint16)(unsafe.Add(a, uint32(d)+54)) = uint16(k7)
	if f3 < ae {
		goto bB
	}
	f4 = ae
bC:
	if ae < k6 {
		goto bD
	}
	f5 = ae
bE:
	k8 = f5 + f1
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(k8)
E:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a7
	bl = aB
	cD = bk
C:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k9 == 0 {
		goto bF
	}
bG:
	lb = *(*int32)(unsafe.Add(a, uint32(g)+104))
	lc = *(*int32)(unsafe.Add(a, uint32(g)+64))
	aC = lb + lc
	f7 = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if base.B2i32(aC == f7)|base.B2i32(bm == 1) == f7 {
		goto bH
	}
	if aC != 0 {
		goto bI
	}
	if bm != 1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
l:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = lr
	aG = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aG == 0 {
		goto F
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if ls == 0 {
		goto G
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gj == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, gj)
	a = m.M
	b = m.StepsLeft
G:
	if aG == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
F:
	ol = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = ol
	if U != 0 {
		goto bK
	}
bL:
	cH = c + 164
	*(*int32)(unsafe.Add(a, uint32(cH))) = 25879776
	E = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if E != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 25543456
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if lH != 2 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if aH == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gG = 0
	if base.B2i32(cM == gG)|base.B2i32(cM == 25542640) == gG {
		goto bO
	}
bP:
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gH = 0
	if base.B2i32(cN == gH)|base.B2i32(cN == 25542640) == gH {
		goto bQ
	}
bR:
	if aH == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = c + 224
	gI = 25879776
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gI
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = gI
	i = f + 232
	lI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = lI
	oo = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = oo
	lJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = gJ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = lJ
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(lK)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(lL)
	lM = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = lM
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+36)))
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(lN)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = gJ
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+38)))
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(lO)
	gK = e + 40
	base.MemoryCopy(m, gK, f+272, int32(69))
	gL = *(*int32)(unsafe.Add(a, uint32(i)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = gL
	gM = 1
	if uint32(gL-gM) <= uint32(gM) {
		goto bS
	}
bT:
	op = *(*int64)(unsafe.Add(a, uint32(i)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(i)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(i)+136))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = bt
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = or
	os = *(*int64)(unsafe.Add(a, uint32(i)+144))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = bt
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = os
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+152)))
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(lQ)
	ot = *(*int64)(unsafe.Add(a, uint32(i)+156))
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = ot
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+164)))
	*(*uint16)(unsafe.Add(a, uint32(e)+164)) = uint16(lR)
	lS = *(*int32)(unsafe.Add(a, uint32(i)+168))
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = lS
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = bt
	lT = *(*int32)(unsafe.Add(a, uint32(i)+180))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = lT
	ou = *(*int64)(unsafe.Add(a, uint32(i)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = ou
	*(*uint8)(unsafe.Add(a, uint32(e)+188)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 25543456
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+188)))
	switch lU {
	case 0:
		goto n
	case 1:
		goto bU
	case 2:
		goto bV
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	jP = *(*int32)(unsafe.Add(a, uint32(bT)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+20))
	m.StepsLeft = b - 1
	jR = m.T0[jQ].(func(*base.Module, int32) int32)(m, bT)
	a = m.M
	b = m.StepsLeft
	jS = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(jS)
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25882852
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 5789784
	eu = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eu
	m.StepsLeft = b - 1
	jT = Fn1018(m, eu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jT
	n6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = n6
	m.StepsLeft = b - 1
	Fn9512(m, c+164, c)
	a = m.M
	b = m.StepsLeft
	if jR == bU {
		at = a0
		a4 = a0
		goto A
	}
	goto aU
bW:
	m.StepsLeft = b - 1
	eD = Fn9504(m, c+164, u)
	a = m.M
	b = m.StepsLeft
	bZ = eD + 12
	b0 = c + 28
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(eE)
	eF = 2
	if eE != 0 {
		bZ = bZ + eF
		b0 = b0 + eF
		goto bX
	}
	b1 = c + 16
	*(*int32)(unsafe.Add(a, uint32(b1))) = 25879776
	y = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if y != 0 {
		goto bY
	}
bZ:
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	m.StepsLeft = b - 1
	j8 = Fn9504(m, f+24, eD)
	a = m.M
	b = m.StepsLeft
	if j7 != 0 {
		goto b0
	}
	eN = j6
b1:
	at = eN
	a4 = 1
	goto A
o:
	m.G0 = n + 48
	goto bW
aV:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 25879776
	m.StepsLeft = b - 1
	ew = Fn9504(m, u, q+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ew))) = 25882852
	bV = q + 32
	bW = ew + 12
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	*(*uint16)(unsafe.Add(a, uint32(bW))) = uint16(ex)
	ey = 2
	if ex != 0 {
		bV = bV + ey
		bW = bW + ey
		goto b2
	}
	goto o
h:
	bY = n + 24
	m.StepsLeft = b - 1
	jY = Fn8564(m, bX, bY, 4, n+32)
	a = m.M
	b = m.StepsLeft
	jZ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if jZ <= 0 {
		goto b3
	}
	j1 = 17
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(j1)
	eB = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(eB)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = eB
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(u))) = 25882852
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 5789784
	eC = n + 44
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eC
	m.StepsLeft = b - 1
	j2 = Fn1018(m, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = j2
	n7 = *(*int64)(unsafe.Add(a, uint32(n)+36))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = n7
	m.StepsLeft = b - 1
	Fn9512(m, u, n+8)
	a = m.M
	b = m.StepsLeft
	goto o
aW:
	bX = c + 203
	goto h
aX:
	jX = *(*int32)(unsafe.Add(a, uint32(ev)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if ez != 0 {
		goto b4
	}
	eA = 8637602
b5:
	bX = eA
	goto h
b4:
	eA = ez
	goto b5
b3:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bY
	m.StepsLeft = b - 1
	j0 = Fn9558(m, u, n+20, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bY
	goto o
bY:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	eG = 0
	if base.B2i32(b2 == eG)|base.B2i32(b2 == 25542640) == eG {
		goto b6
	}
b7:
	eH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 < eH {
		goto b8
	}
b9:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if j5 == 0 {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if eM == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
H:
	if y != 25542640 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = 0
	goto bZ
b6:
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	b3 = 0
	eI = eH
	eJ = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(j3+b3)))
	eK = 0
	if base.B2i32(b4 == eK)|base.B2i32(b4 == 25542640) == eK {
		goto cd
	}
	b5 = eI
ce:
	eL = eJ + 1
	if eL < b5 {
		b3 = b3 + 4
		eI = b5
		eJ = eL
		goto cc
	}
	goto b9
cd:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	j4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b5 = j4
	goto ce
ca:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto cb
b0:
	eN = 0
	goto b1
aY:
	b7 = 0
	kb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b7 < kb {
		A = b7
		goto p
	}
	eQ = c + 176
	switch at {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	A = b7
p:
	eR = -1
	eS = base.B2i32(aa != eR)
	if eS|base.B2i32(W != eR) == 0 {
		goto ch
	}
	if eS == 0 {
		goto ci
	}
	if A < aa {
		goto cj
	}
	eU = A
ck:
	v = eU
	X = aa
	goto i
cg:
	m.StepsLeft = b - 1
	ke = Fn8574(m, eQ, l1)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	A = kf
	goto p
cf:
	m.StepsLeft = b - 1
	kc = Fn8574(m, eQ, l1)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	A = kd
	goto p
ch:
	v = A
	X = A
	goto i
ci:
	if A < W {
		goto cl
	}
	eT = W
cm:
	v = W
	X = eT
	goto i
cl:
	eT = A
	goto cm
cj:
	eU = aa
	goto ck
aZ:
	eW = 1
	if X|z != 0 {
		goto cn
	}
	eX = eW
co:
	if X < 0 {
		goto cp
	}
	a5 = eX
cq:
	if a5 < v {
		goto cr
	}
	eY = a5
cs:
	if v < 0 {
		goto ct
	}
	eZ = eY
cu:
	e0 = -1
	if 999 < z {
		goto cv
	}
	e1 = z
cw:
	if z < 0 {
		goto cx
	}
	e2 = e1
cy:
	w = eZ
	B = a5
	o = a0
	t = e2
	goto j
cn:
	eX = X
	goto co
cp:
	a5 = eW
	goto cq
cr:
	eY = v
	goto cs
ct:
	eZ = -1
	goto cu
cv:
	e1 = e0
	goto cw
cx:
	e2 = e0
	goto cy
a0:
	ai = X
	goto a1
a2:
	e4 = v
	goto a3
a4:
	a6 = -1
	goto a5
a6:
	aj = 1
	goto a7
a8:
	e5 = -1
	goto a9
ba:
	a7 = 4
	goto bb
I:
	if cr != 0 {
		bd = cr
		be = ah
		bf = V
		goto k
	}
	bh = 0
	az = ah
	aA = V
	goto B
bc:
	iO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = iO
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = iO
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = e6
	m.StepsLeft = b - 1
	Fn9839(m, c+16, c+80, c+164, c+220)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if e6 < e7 {
		goto cz
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = n8
	kh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e8 = ki
	e9 = kk
	fa = kj
	b8 = kl
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = e9
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b8
	n9 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = n9
	km = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = km
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e8
	cr = b8
	goto I
cz:
	e8 = au
	e9 = W
	fa = e7
	b8 = 9
	goto cA
bd:
	jb = base.F64_add(aq, aq)
	fb = 0
	if base.B2i32(base.F64_le(jb, float64(1)) == fb)|base.B2i32(w < fb) != 0 {
		fd = z
		goto J
	}
	av = au
	jc = jb
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av < w {
		goto cC
	}
cD:
	if av < w {
		fd = av
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = -1
	*(*uint16)(unsafe.Add(a, uint32(c)+138)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(B)
	fc = 2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fc
	bd = fc
	be = ah
	bf = V
	goto k
J:
	ab = c + 16
	kn = m.G0
	h = kn + -64
	m.G0 = h
	if base.F64_gt(aq, float64(0)) != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 65810
	fx = 9
cF:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = fx
	m.G0 = h - -64
	ch = 9
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ci == ch {
		goto cG
	}
	if 999 < uint32(B) {
		goto cH
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kJ
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(kK)
	kL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cj = B
	bc = ci
	ck = kL
	cl = kM
	cm = kN
	cn = kO
K:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bc
	kP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kP
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(kQ)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ck
	*(*uint16)(unsafe.Add(a, uint32(c)+146)) = uint16(cj)
	cr = bc
	goto I
cC:
	jd = base.F64_mul(jc, float64(10))
	if base.F64_le(jd, float64(1)) != 0 {
		av = av + 1
		jc = jd
		goto cB
	}
	goto cD
cE:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aY
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aY
	*(*uint16)(unsafe.Add(a, uint32(h)+56)) = uint16(a8)
	if base.F64_lt(aq, math.Float64frombits(uint64(0x7ff0000000000000))) == a8 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn9530(m, h, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, h)
	a = m.M
	b = m.StepsLeft
cJ:
	kp = m.G0
	j = kp - 80
	m.G0 = j
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if kq != 0 {
		goto cK
	}
cL:
	m.G0 = j + 80
	cc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cd = a9 + ac
	aw = cd - 1
	if aw < 0 {
		ap = aX
		ax = fj
		goto e
	}
	bF = *(*int64)(unsafe.Add(a, uint32(h)+48))
	if fj&1 != 0 {
		goto cM
	}
	d7 = base.I64_extend_i32_u(aw)
	if aw != 0 {
		goto cN
	}
	i4 = aX
	i5 = d7
cO:
	fs = base.I32_wrap_i64(i5) - a9
	if uint32(fs) <= 15 {
		goto cP
	}
	i6 = 0
cQ:
	ap = i4*10 + i6
	ax = 0
e:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(cc)
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if kB&1 != 0 {
		goto cR
	}
	bG = ap
cS:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bG
	cg = 0
	if base.I32_extend16_s(cc) <= cg {
		goto cT
	}
	ft = cg
cU:
	*(*uint16)(unsafe.Add(a, uint32(ab)+18)) = uint16(ft)
	if bG == 5 {
		goto cV
	}
	fu = 5
cW:
	if ax&1 == 0 {
		goto L
	}
	fv = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if fv == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
L:
	if bG == 1 {
		goto cX
	}
	fw = fu
cY:
	fx = fw
	goto cF
cI:
	ko = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ko)
	goto cJ
cK:
	kr = *(*int32)(unsafe.Add(a, uint32(h)+32))
	je = *(*float64)(unsafe.Add(a, uint32(h)+24))
	if base.F64_ne(je, float64(0)) != 0 {
		goto cZ
	}
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = fh
	ku = 48
	*(*uint16)(unsafe.Add(a, uint32(j)+32)) = uint16(ku)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = fh
M:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if kv == 1 {
		goto c0
	}
c1:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cb
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cb
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d4
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d4
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = d4
	kx = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ky = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	Fn9531(m, h, j+32, kx, ky)
	a = m.M
	b = m.StepsLeft
	kz = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+57)) = uint8(kz)
	kA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = kA + kr
	goto cL
cZ:
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 18
	b9 = j + 32
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = b9
	oa = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = oa
	jf = base.F64_abs(je)
	fe = 0
	ff = j + 28
	fg = j + 24
	m.StepsLeft = b - 1
	ks = Fn10887(m, jf, fe, fe, j+16, ff, fg)
	a = m.M
	b = m.StepsLeft
	if ks != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = b9
	ob = *(*int64)(unsafe.Add(a, uint32(j)+64))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ob
	ca = 0
	m.StepsLeft = b - 1
	Fn10875(m, jf, ca, ca, j+8, ff, fg)
	a = m.M
	b = m.StepsLeft
	kt = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*uint8)(unsafe.Add(a, uint32(b9+kt))) = uint8(ca)
	goto M
c0:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if fi != 25542640 {
		goto c2
	}
c3:
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+56)) = uint8(kw)
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn1062(m, fi)
	a = m.M
	b = m.StepsLeft
	goto c3
cM:
	ce = base.I32_wrap_i64(bF)
	if aw != 0 {
		goto c4
	}
	iS = aX
	fq = aw
c5:
	cf = fq - a9
	if base.B2i32(cf < 0)|base.B2i32(ac <= cf) != 0 {
		goto c6
	}
	oe = int64(*(*int8)(unsafe.Add(a, uint32(cf+ce))))
	iT = oe
c7:
	ap = iT + iS*10
	ax = 1
	goto e
c4:
	fk = cd & -2
	ad = ac - 2
	iP = aX
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = ad + 1
	if fl < 0 {
		d5 = 0
		goto N
	}
	if ac <= fl {
		d5 = 0
		goto N
	}
	oc = int64(*(*int8)(unsafe.Add(a, uint32(ad+ce+1))))
	d5 = oc
N:
	iQ = 10
	fm = 0
	if base.B2i32(ad < fm)|base.B2i32(ac <= ad) == fm {
		goto c9
	}
	iR = 0
da:
	fn = 2
	fo = ad - fn
	d6 = iR + (d5+iP*iQ)*iQ
	fp = fk - fn
	if fp != 0 {
		fk = fp
		ad = fo
		iP = d6
		goto c8
	}
	if cd&1 == 0 {
		ap = d6
		ax = 1
		goto e
	}
	iS = d6
	fq = fo + a9 + 1
	goto c5
c9:
	od = int64(*(*int8)(unsafe.Add(a, uint32(ad+ce))))
	iR = od
	goto da
c6:
	iT = 0
	goto c7
cN:
	iU = 1
	iV = d7 + iU
	fr = 2
	ba = ac<<(uint(fr)%32) - 8
	bb = ac - fr
	iW = aX
	iX = d7
	iY = iV & 4294967294
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bb+1) <= 15 {
		goto dc
	}
	iZ = 0
dd:
	if uint32(bb) <= 15 {
		goto de
	}
	i0 = 0
df:
	d8 = (iW*10+iZ)*10 + i0
	i1 = 2
	i2 = iX - i1
	i3 = iY - i1
	if base.B2i32(i3 == 0) == 0 {
		ba = ba - 8
		bb = bb - 2
		iW = d8
		iX = i2
		iY = i3
		goto db
	}
	if iV&iU == 0 {
		ap = d8
		ax = 0
		goto e
	}
	i4 = d8
	i5 = i2
	goto cO
dc:
	iZ = int64(uint64(bF)>>(uint(base.I64_extend_i32_u(ba+4))%64)) & 15
	goto dd
de:
	i0 = int64(uint64(bF)>>(uint(base.I64_extend_i32_u(ba))%64)) & 15
	goto df
cP:
	i6 = int64(uint64(bF)>>(uint(base.I64_extend_i32_u(fs<<2))%64)) & 15
	goto cQ
cR:
	bG = 0 - ap
	goto cS
cT:
	ft = cg - cc
	goto cU
cV:
	fu = 7
	goto cW
cX:
	fw = 6
	goto cY
cG:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kC
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cj = kF
	bc = ch
	ck = kE
	cl = kG
	cm = kH
	cn = kI
	goto K
cH:
	cj = ci
	bc = ch
	ck = fd
	cl = 65810
	cm = at
	cn = 0
	goto K
be:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = -1
	fy = 3
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fy
	fz = 1
	if ah <= fz {
		goto dg
	}
	co = ah
dh:
	if 999 <= co {
		goto di
	}
	ay = co
dj:
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(ay)
	cp = 999
	if cp <= V {
		goto dk
	}
	fA = V
dl:
	if V < ay {
		goto dm
	}
	fB = fA
dn:
	if V < 0 {
		goto do
	}
	cq = fB
dp:
	*(*uint16)(unsafe.Add(a, uint32(c)+142)) = uint16(cq)
	bd = fy
	be = ay
	bf = cq
	goto k
dg:
	co = fz
	goto dh
di:
	ay = 999
	goto dj
dk:
	fA = cp
	goto dl
dm:
	fB = ay
	goto dn
do:
	cq = cp
	goto dp
bf:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	fC = -1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fC
	*(*uint16)(unsafe.Add(a, uint32(c)+138)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(B)
	fD = 2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fD
	fG = fC
	fH = fD
	goto bh
bg:
	fE = -1
	bh = 0
	az = fE
	aA = fE
	goto B
bi:
	fJ = 65535
	fM = fI
	fN = fJ
	fO = fJ
	fP = 65534
	goto bn
bj:
	ct = fK
	goto bk
bl:
	fL = cs
	goto bm
bo:
	kV = *(*int32)(unsafe.Add(a, uint32(g)+380))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(g)+376)))
	if cu < 0 {
		goto dq
	}
	cv = cu >> 5
dr:
	if cv <= 0 {
		goto ds
	}
	kW = *(*int32)(unsafe.Add(a, uint32(g)+388))
	if cu&2 != 0 {
		goto dt
	}
	cw = kW
du:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	if base.B2i32(cv == 1)|base.B2i32(bi&64512 != 55296) != 0 {
		bj = bi
		goto q
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+2)))
	if fR&64512 != 56320 {
		bj = bi
		goto q
	}
	bj = bi<<10 + fR - 56613888
q:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = fQ
	kX = *(*int32)(unsafe.Add(a, uint32(g)+368))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+364)))
	if kY != 0 {
		goto dv
	}
	fS = kX
dw:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fS
	goto bp
dq:
	cv = kV
	goto dr
ds:
	bj = 32
	goto q
dt:
	cw = q + 386
	goto du
dv:
	fS = 0
	goto dw
bq:
	k1 = base.B2i32(999 < uint32(o))
	if 999 < uint32(o) {
		goto dx
	}
	fU = o&65535 | o<<16
dy:
	fW = k1
	fX = o
	fY = o
	fZ = fU
	goto bu
dx:
	fU = 65810
	goto dy
bs:
	cy = cx
	cz = t
	cA = 1
	goto D
bt:
	cy = cx
	cz = 65535
	cA = 1
	goto D
bv:
	cB = -1
	goto bw
bx:
	i8 = 256
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	i9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i9
	oj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = oj
	*(*int64)(unsafe.Add(a, uint32(c)+25)) = i9
	ok = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = ok
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(k4)
	goto E
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	f2 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 3
	k5 = cC + f2
	*(*uint16)(unsafe.Add(a, uint32(d)+54)) = uint16(k5)
	goto E
bB:
	f4 = 1
	goto bC
bD:
	f5 = f4
	goto bE
bF:
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f6
	la = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(la == f6))
	goto bG
bH:
	f8 = 16
	C = c + f8
	ld = m.G0
	aD = ld - f8
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 0
	m.StepsLeft = b - 1
	k = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
c:
	m.G0 = aD + 16
	goto l
dA:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ga
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if lj == 0 {
		goto O
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if gc == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, gc)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
dz:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(k)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = 3
	f9 = 12
	*(*int32)(unsafe.Add(a, uint32(k))) = k + f9
	m.StepsLeft = b - 1
	Fn9894(m, k, base.F64_convert_i32_s(bm), aD+f9)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bn < ga {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	gb = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn9903(m, gb, gb, k+60)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	le = *(*int32)(unsafe.Add(a, uint32(ak)))
	if le != 1 {
		goto c
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if lf != 1 {
		goto c
	}
	lg = int32(*(*int8)(unsafe.Add(a, uint32(ak)+8)))
	if lg < 0 {
		goto c
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(C))) = lh + aC
	if ak == 25542640 {
		goto P
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if li == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
P:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	goto c
bI:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	goto l
bJ:
	gd = 16
	D = c + gd
	lk = m.G0
	aE = lk - gd
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 0
	m.StepsLeft = b - 1
	l = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
d:
	m.G0 = aE + 16
	goto l
dC:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gf
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = gh
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if lq == gh {
		goto Q
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l)))
	if gi == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto d
dB:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(l)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = 3
	ge = 12
	*(*int32)(unsafe.Add(a, uint32(l))) = l + ge
	m.StepsLeft = b - 1
	Fn9894(m, l, base.F64_convert_i32_s(bm), aE+ge)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	gf = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF < gf {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn9903(m, gg, gg, l+60)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	ll = *(*int32)(unsafe.Add(a, uint32(al)))
	if ll != 1 {
		goto d
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if lm != 1 {
		goto d
	}
	ln = int32(*(*int8)(unsafe.Add(a, uint32(al)+8)))
	if ln < 0 {
		goto d
	}
	lo = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(D))) = lo
	if al == 25542640 {
		goto R
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if lp == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	goto d
bK:
	gk = q + 3404
	gl = c + 164
	if gk != gl {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13]))) = a7
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(U)+92)) = cD
	if bl == -1 {
		goto dF
	}
	gq = bl
dG:
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = gq
	gr = 0
	if base.B2i32(a4 == gr)|base.B2i32(bh != 8) == gr {
		goto dH
	}
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+146)))
	on = *(*int64)(unsafe.Add(a, uint32(c)+136))
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	gs = lx
	bo = bh
	Z = on
	gt = ly
dI:
	if bo == 2 {
		goto dJ
	}
	if uint32(bo-5) <= 2 {
		goto dK
	}
	jg = float64(0)
	if bo != 3 {
		bp = w
		bq = B
		br = az
		bs = aA
		bH = jg
		goto r
	}
	bp = w
	bq = B
	br = base.I32_wrap_i64(int64(uint64(Z)>>16)) >> 16
	bs = base.I32_wrap_i64(Z >> 48)
	bH = jg
r:
	*(*int32)(unsafe.Add(a, uint32(U)+96)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+84)) = bq
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = bH
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = bs
	goto bL
dD:
	m.StepsLeft = b - 1
	lt = Fn9504(m, gk, gl)
	a = m.M
	b = m.StepsLeft
	cE = q + 3416
	cF = c + 176
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(gm)
	gn = 2
	if gm != 0 {
		cE = cE + gn
		cF = cF + gn
		goto dL
	}
	goto dE
dF:
	gq = 2147483647
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn9839(m, c+16, c+128, c+164, l1)
	a = m.M
	b = m.StepsLeft
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	om = *(*int64)(unsafe.Add(a, uint32(c)+24))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	gs = lu
	bo = lv
	Z = om
	gt = lw
	goto dI
dJ:
	gu = base.I32_wrap_i64(Z)
	bp = gu >> 16
	bq = base.I32_extend16_s(gu)
	br = az
	bs = aA
	bH = float64(0)
	goto r
dK:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cG)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(cG)
	if 9223372036854775809 <= uint64(Z) {
		goto dM
	}
	if Z == 0 {
		goto S
	}
	ja = Z
dN:
	gv = c + 16
	m.StepsLeft = b - 1
	Fn9518(m, gv, ja)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, gv)
	a = m.M
	b = m.StepsLeft
	lA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if lA == 0 {
		goto S
	}
	gw = base.I32_extend16_s(gt)
	lB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gw + lB
	lC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC + gw
S:
	m.StepsLeft = b - 1
	oM = Fn9525(m, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25882208
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if lD != 1 {
		goto T
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if gx == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
T:
	gy = base.I32_extend16_s(gs)
	bp = gy
	bq = gy
	br = az
	bs = aA
	bH = oM
	goto r
dM:
	lz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(lz)
	ja = 0 - Z
	goto dN
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(E)+52))
	gz = 0
	if base.B2i32(cI == gz)|base.B2i32(cI == 25542640) == gz {
		goto dO
	}
dP:
	gA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 0 < gA {
		goto dQ
	}
dR:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if lG == 0 {
		goto U
	}
	gF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if gF == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
U:
	if E != 25542640 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = 0
	goto bN
dO:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	cJ = 0
	gB = gA
	gC = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(lE+cJ)))
	gD = 0
	if base.B2i32(cK == gD)|base.B2i32(cK == 25542640) == gD {
		goto dV
	}
	cL = gB
dW:
	gE = gC + 1
	if gE < cL {
		cJ = cJ + 4
		gB = cL
		gC = gE
		goto dU
	}
	goto dR
dV:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	lF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cL = lF
	goto dW
dS:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto dT
bO:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	lP = *(*int32)(unsafe.Add(a, uint32(i)+116))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = lP
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = 0
	goto bT
n:
	gN = e + 120
	gO = e + 4
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = l2
	oB = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(gO))) = oB
	aI = e + 16
	aJ = f + 24
	if aI != aJ {
		goto dX
	}
dY:
	aK = e + 28
	aL = f + 36
	if aK != aL {
		goto dZ
	}
d0:
	base.MemoryCopy(m, gK, f+48, int32(69))
	mf = base.B2i32(d == e)
	if d == e {
		goto V
	}
	mg = *(*int32)(unsafe.Add(a, uint32(e)+112))
	switch mg - 1 {
	case 0, 1:
		goto d1
	default:
	}
W:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = g3
	g4 = 1
	if uint32(g4) < uint32(g3-g4) {
		goto V
	}
	mj = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = mj
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
V:
	oC = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(gN)+8)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(gN))) = oD
	mk = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = mk
	aM = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aM == 0 {
		goto X
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if ml == 0 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if g5 == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, g5)
	a = m.M
	b = m.StepsLeft
Y:
	if aM == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
X:
	oE = *(*int64)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(e)+140)) = oE
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g6
	if mf == g6 {
		goto d2
	}
d3:
	g8 = e + 172
	ms = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(g8)+8)) = ms
	oF = *(*int64)(unsafe.Add(a, uint32(d)+172))
	*(*int64)(unsafe.Add(a, uint32(g8))) = oF
	H = e + 184
	Y = f + 192
	if H == Y {
		goto s
	}
	aN = f + 196
	am = e + 188
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if mt != 2 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if aO == 0 {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	g9 = 0
	if base.B2i32(c0 == g9)|base.B2i32(c0 == 25542640) == g9 {
		goto d4
	}
d5:
	c1 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ha = 0
	if base.B2i32(c1 == ha)|base.B2i32(c1 == 25542640) == ha {
		goto d6
	}
d7:
	if aO == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
t:
	mu = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(mu)
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch mv {
	case 0:
		goto s
	case 1:
		goto d8
	case 2:
		goto d9
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	bu = e + 188
	bv = f + 420
	ox = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = oA
	goto n
bV:
	lV = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+188)) = uint8(lV)
	lW = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+188)) = uint8(lW)
	lX = *(*int32)(unsafe.Add(a, uint32(i)+212))
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = lX
	ov = *(*int64)(unsafe.Add(a, uint32(i)+189))
	*(*int64)(unsafe.Add(a, uint32(e)+189)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(i)+197))
	*(*int64)(unsafe.Add(a, uint32(e)+197)) = ow
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+205)))
	*(*uint16)(unsafe.Add(a, uint32(e)+205)) = uint16(lY)
	lZ = *(*int32)(unsafe.Add(a, uint32(i)+207))
	*(*int32)(unsafe.Add(a, uint32(e)+207)) = lZ
	goto n
dX:
	F = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if F == 0 {
		goto Z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(F)+52))
	gP = 0
	if base.B2i32(cO == gP)|base.B2i32(cO == 25542640) == gP {
		goto ea
	}
eb:
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if 0 < gQ {
		goto ec
	}
ed:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if l5 == 0 {
		goto aa
	}
	gV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if gV == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, gV)
	a = m.M
	b = m.StepsLeft
aa:
	if F == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
Z:
	l6 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 0
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+10)))
	*(*uint8)(unsafe.Add(a, uint32(aI)+10)) = uint8(l7)
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aI)+8)) = uint16(l8)
	goto dY
ea:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto eb
ec:
	cP = 0
	gR = gQ
	gS = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(l3+cP)))
	gT = 0
	if base.B2i32(cQ == gT)|base.B2i32(cQ == 25542640) == gT {
		goto ef
	}
	cR = gR
eg:
	gU = gS + 1
	if gU < cR {
		cP = cP + 4
		gR = cR
		gS = gU
		goto ee
	}
	goto ed
ef:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	l4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cR = l4
	goto eg
dZ:
	G = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if G == 0 {
		goto ab
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)+52))
	gW = 0
	if base.B2i32(cS == gW)|base.B2i32(cS == 25542640) == gW {
		goto eh
	}
ei:
	gX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < gX {
		goto ej
	}
ek:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if mb == 0 {
		goto ac
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if g2 == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
ac:
	if G == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
ab:
	mc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = mc
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 0
	md = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+10)))
	*(*uint8)(unsafe.Add(a, uint32(aK)+10)) = uint8(md)
	me = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(me)
	goto d0
eh:
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto ei
ej:
	cT = 0
	gY = gX
	gZ = 0
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(l9+cT)))
	g0 = 0
	if base.B2i32(cU == g0)|base.B2i32(cU == 25542640) == g0 {
		goto em
	}
	cV = gY
en:
	g1 = gZ + 1
	if g1 < cV {
		cT = cT + 4
		gY = cV
		gZ = g1
		goto el
	}
	goto ek
em:
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	ma = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cV = ma
	goto en
d1:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if cW == 0 {
		goto W
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cW)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	m.StepsLeft = b - 1
	m.T0[mi].(func(*base.Module, int32))(m, cW)
	a = m.M
	b = m.StepsLeft
	goto W
d2:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+148))
	g7 = 0
	if base.B2i32(cX == g7)|base.B2i32(cX == 25542640) == g7 {
		goto eo
	}
ep:
	mm = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = mm
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+152)))
	*(*uint16)(unsafe.Add(a, uint32(e)+152)) = uint16(mn)
	mo = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = mo
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if base.B2i32(cZ == cY)|base.B2i32(cZ == 25542640) == cY {
		goto eq
	}
er:
	mp = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = mp
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	*(*uint16)(unsafe.Add(a, uint32(e)+164)) = uint16(mq)
	mr = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = mr
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	goto d3
eo:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto er
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 25543456
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if mD != 2 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if aP == 0 {
		goto u
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	hb = 0
	if base.B2i32(c2 == hb)|base.B2i32(c2 == 25542640) == hb {
		goto es
	}
et:
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hc = 0
	if base.B2i32(c3 == hc)|base.B2i32(c3 == 25542640) == hc {
		goto eu
	}
ev:
	if aP == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
u:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if c4 != 0 {
		goto ew
	}
ex:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if c5 != 0 {
		goto ey
	}
ez:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if aQ == 0 {
		goto ae
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if mE == 0 {
		goto af
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hd == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, hd)
	a = m.M
	b = m.StepsLeft
af:
	if aQ == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
ae:
	mF = *(*int32)(unsafe.Add(a, uint32(f)+120))
	switch mF - 1 {
	case 0, 1:
		goto eA
	default:
	}
ag:
	c7 = f + 36
	*(*int32)(unsafe.Add(a, uint32(c7))) = 25879776
	I = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if I != 0 {
		goto eB
	}
eC:
	dc = f + 24
	*(*int32)(unsafe.Add(a, uint32(dc))) = 25879776
	J = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if J != 0 {
		goto eD
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 25543456
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+420)))
	if mO != 2 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if aR == 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hs = 0
	if base.B2i32(dh == hs)|base.B2i32(dh == 25542640) == hs {
		goto eF
	}
eG:
	di = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ht = 0
	if base.B2i32(di == ht)|base.B2i32(di == 25542640) == ht {
		goto eH
	}
eI:
	if aR == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
v:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+392))
	if dj != 0 {
		goto eJ
	}
eK:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if dk != 0 {
		goto eL
	}
eM:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if aS == 0 {
		goto ah
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if mP == 0 {
		goto ai
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hu == 25542640 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, hu)
	a = m.M
	b = m.StepsLeft
ai:
	if aS == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
ah:
	dl = f + 260
	dm = f + 248
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+344))
	switch mQ - 1 {
	case 0, 1:
		goto eN
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(dl))) = 25879776
	K = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if K != 0 {
		goto eO
	}
eP:
	*(*int32)(unsafe.Add(a, uint32(dm))) = 25879776
	L = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if L != 0 {
		goto eQ
	}
eR:
	m.G0 = f + 464
	m.StepsLeft = b - 1
	hJ = Fn9539(m, e+232, e, e+476)
	a = m.M
	b = m.StepsLeft
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn9546(m, mZ+752, hJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9547(m, hJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 25543456
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+188)))
	if m0 != 2 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if aT == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hK = 0
	if base.B2i32(dw == hK)|base.B2i32(dw == 25542640) == hK {
		goto eS
	}
eT:
	dx = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	hL = 0
	if base.B2i32(dx == hL)|base.B2i32(dx == 25542640) == hL {
		goto eU
	}
eV:
	if aT == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
w:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if dy != 0 {
		goto eW
	}
eX:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if dz != 0 {
		goto eY
	}
eZ:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aU == 0 {
		goto ak
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if m1 == 0 {
		goto al
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hM == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
al:
	if aU == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
ak:
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	switch m2 - 1 {
	case 0, 1:
		goto e0
	default:
	}
am:
	dB = e + 28
	*(*int32)(unsafe.Add(a, uint32(dB))) = 25879776
	N = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if N != 0 {
		goto e1
	}
e2:
	dG = e + 16
	*(*int32)(unsafe.Add(a, uint32(dG))) = 25879776
	O = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if O != 0 {
		goto e3
	}
e4:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dL = *(*int32)(unsafe.Add(a, uint32(h1)+744))
	if dL != 0 {
		goto e5
	}
e6:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(h1)+744)) = h2
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ne = m.G0
	P = ne - 32
	m.G0 = P
	nf = *(*int32)(unsafe.Add(a, _consts[16]))
	if nf == h2 {
		goto e7
	}
e8:
	m.StepsLeft = b - 1
	nk = Fn9835(m, nd+8, 25956896, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + 32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if nk == 0 {
		goto e9
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(S)+660)))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(S)+532)))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(S)+184)))
	if h4&1 != 0 {
		goto fa
	}
	no = *(*int32)(unsafe.Add(a, uint32(S)+188))
	dM = base.I32_extend16_s(h4)
	if dM < 0 {
		goto fb
	}
	h5 = dM >> 5
fc:
	if h5 != 1 {
		goto an
	}
	np = *(*int32)(unsafe.Add(a, uint32(S)+196))
	if dM&2 != 0 {
		goto fd
	}
	h6 = np
fe:
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(h6))))
	h7 = base.B2i32(nq == 45)
ff:
	if h7 == 0 {
		goto an
	}
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(S)+312)))
	if uint32(nr|(nm|nn)) < 32 {
		goto fg
	}
an:
	ns = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[17]))) = uint8(ns)
b:
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(ir)+992))
	if dR != 0 {
		goto fh
	}
	dS = ir
fi:
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+996))
	if dT != 0 {
		goto fj
	}
	by = dS
fk:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(by)+3400)))
	if nU == 1 {
		goto fl
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = 25879776
	m.StepsLeft = b - 1
	ag = Fn9504(m, e+232, by+3404)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag))) = 25882852
	is = ag + 12
	dU = by + 3416
	dV = is
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	*(*uint16)(unsafe.Add(a, uint32(dV))) = uint16(it)
	iu = 2
	if it != 0 {
		dU = dU + iu
		dV = dV + iu
		goto fn
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if nV <= 0 {
		goto fo
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 25879776
	T = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if T != 0 {
		goto fq
	}
fr:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iE = *(*int32)(unsafe.Add(a, uint32(aV)+3464))
	iF = 0
	if iF < iE {
		goto fs
	}
	bz = iF
ft:
	if 2000000000 <= bz {
		goto fu
	}
	bA = bz
fv:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bA
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bA < n1 {
		goto fw
	}
fx:
	iG = *(*int32)(unsafe.Add(a, uint32(aV)+3484))
	iH = 0
	if iH < iG {
		goto fy
	}
	d0 = iH
fz:
	if 127 <= d0 {
		goto fA
	}
	bB = d0
fB:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	if uint32(bz) < uint32(bB) {
		goto fC
	}
fD:
	iI = *(*int32)(unsafe.Add(a, uint32(aV)+3460))
	iJ = 0
	if iJ < iI {
		goto fE
	}
	bC = iJ
fF:
	if 2000000000 <= bC {
		goto fG
	}
	bD = bC
fH:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bD
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bD < n2 {
		goto fI
	}
fJ:
	iK = *(*int32)(unsafe.Add(a, uint32(aV)+3476))
	iL = 0
	if iL < iK {
		goto fK
	}
	d1 = iL
fL:
	if 127 <= d1 {
		goto fM
	}
	bE = d1
fN:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bE
	if uint32(bC) < uint32(bE) {
		goto fO
	}
fP:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(n3)
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = 25543456
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+480)))
	if n4 != 2 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if aW == 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	iM = 0
	if base.B2i32(d2 == iM)|base.B2i32(d2 == 25542640) == iM {
		goto fQ
	}
fR:
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	iN = 0
	if base.B2i32(d3 == iN)|base.B2i32(d3 == 25542640) == iN {
		goto fS
	}
fT:
	if aW == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	goto ad
d4:
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	oH = *(*int64)(unsafe.Add(a, uint32(aN)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(am))) = oK
	goto s
d9:
	mw = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	mx = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(mx)
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = mw
	my = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(Y)+13))
	*(*int32)(unsafe.Add(a, uint32(H)+13)) = mz
	oG = *(*int64)(unsafe.Add(a, uint32(Y)+5))
	*(*int64)(unsafe.Add(a, uint32(H)+5)) = oG
	mA = *(*int32)(unsafe.Add(a, uint32(Y)+17))
	*(*int32)(unsafe.Add(a, uint32(H)+17)) = mA
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+21)))
	*(*uint16)(unsafe.Add(a, uint32(H)+21)) = uint16(mB)
	mC = *(*int32)(unsafe.Add(a, uint32(Y)+23))
	*(*int32)(unsafe.Add(a, uint32(H)+23)) = mC
	goto ad
es:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto et
eu:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto ev
ew:
	if c4 != 25542640 {
		goto fU
	}
fV:
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = 0
	goto ex
fU:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto fV
ey:
	if c5 != 25542640 {
		goto fW
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 0
	goto ez
fW:
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	goto fX
eA:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if c6 == 0 {
		goto ag
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c6)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	m.StepsLeft = b - 1
	m.T0[mH].(func(*base.Module, int32))(m, c6)
	a = m.M
	b = m.StepsLeft
	goto ag
eB:
	c8 = *(*int32)(unsafe.Add(a, uint32(I)+52))
	he = 0
	if base.B2i32(c8 == he)|base.B2i32(c8 == 25542640) == he {
		goto fY
	}
fZ:
	hf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if 0 < hf {
		goto f0
	}
f1:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if mK == 0 {
		goto ao
	}
	hk = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hk == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, hk)
	a = m.M
	b = m.StepsLeft
ao:
	if I != 25542640 {
		goto f2
	}
f3:
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 0
	goto eC
fY:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto fZ
f0:
	c9 = 0
	hg = hf
	hh = 0
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	da = *(*int32)(unsafe.Add(a, uint32(mI+c9)))
	hi = 0
	if base.B2i32(da == hi)|base.B2i32(da == 25542640) == hi {
		goto f5
	}
	db = hg
f6:
	hj = hh + 1
	if hj < db {
		c9 = c9 + 4
		hg = db
		hh = hj
		goto f4
	}
	goto f1
f5:
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
	mJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	db = mJ
	goto f6
f2:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto f3
eD:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+52))
	hl = 0
	if base.B2i32(dd == hl)|base.B2i32(dd == 25542640) == hl {
		goto f7
	}
f8:
	hm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 0 < hm {
		goto f9
	}
ga:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if mN == 0 {
		goto ap
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hr == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, hr)
	a = m.M
	b = m.StepsLeft
ap:
	if J != 25542640 {
		goto gb
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = 0
	goto eE
f7:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto f8
f9:
	de = 0
	hn = hm
	ho = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	df = *(*int32)(unsafe.Add(a, uint32(mL+de)))
	hp = 0
	if base.B2i32(df == hp)|base.B2i32(df == 25542640) == hp {
		goto ge
	}
	dg = hn
gf:
	hq = ho + 1
	if hq < dg {
		de = de + 4
		hn = dg
		ho = hq
		goto gd
	}
	goto ga
ge:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	mM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dg = mM
	goto gf
gb:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto gc
eF:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto eI
eJ:
	if dj != 25542640 {
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, uint32(f)+392)) = 0
	goto eK
gg:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto gh
eL:
	if dk != 25542640 {
		goto gi
	}
gj:
	*(*int32)(unsafe.Add(a, uint32(f)+380)) = 0
	goto eM
gi:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto gj
eN:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if dn == 0 {
		goto aj
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dn)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	m.StepsLeft = b - 1
	m.T0[mS].(func(*base.Module, int32))(m, dn)
	a = m.M
	b = m.StepsLeft
	goto aj
eO:
	do = *(*int32)(unsafe.Add(a, uint32(K)+52))
	hv = 0
	if base.B2i32(do == hv)|base.B2i32(do == 25542640) == hv {
		goto gk
	}
gl:
	hw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 0 < hw {
		goto gm
	}
gn:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if mV == 0 {
		goto aq
	}
	hB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if hB == 25542640 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
aq:
	if K != 25542640 {
		goto gp
	}
gq:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = 0
	goto eP
gk:
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
	goto gl
gm:
	dp = 0
	hx = hw
	hy = 0
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(mT+dp)))
	hz = 0
	if base.B2i32(dq == hz)|base.B2i32(dq == 25542640) == hz {
		goto gs
	}
	dr = hx
gt:
	hA = hy + 1
	if hA < dr {
		dp = dp + 4
		hx = dr
		hy = hA
		goto gr
	}
	goto gn
gs:
	m.StepsLeft = b - 1
	Fn1062(m, dq)
	a = m.M
	b = m.StepsLeft
	mU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dr = mU
	goto gt
gp:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto gq
eQ:
	ds = *(*int32)(unsafe.Add(a, uint32(L)+52))
	hC = 0
	if base.B2i32(ds == hC)|base.B2i32(ds == 25542640) == hC {
		goto gu
	}
gv:
	hD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if 0 < hD {
		goto gw
	}
gx:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if mY == 0 {
		goto ar
	}
	hI = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if hI == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, hI)
	a = m.M
	b = m.StepsLeft
ar:
	if L != 25542640 {
		goto gy
	}
gz:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = 0
	goto eR
gu:
	m.StepsLeft = b - 1
	Fn1062(m, ds)
	a = m.M
	b = m.StepsLeft
	goto gv
gw:
	dt = 0
	hE = hD
	hF = 0
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	du = *(*int32)(unsafe.Add(a, uint32(mW+dt)))
	hG = 0
	if base.B2i32(du == hG)|base.B2i32(du == 25542640) == hG {
		goto gB
	}
	dv = hE
gC:
	hH = hF + 1
	if hH < dv {
		dt = dt + 4
		hE = dv
		hF = hH
		goto gA
	}
	goto gx
gB:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	mX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dv = mX
	goto gC
gy:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto gz
eS:
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto eV
eW:
	if dy != 25542640 {
		goto gD
	}
gE:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 0
	goto eX
gD:
	m.StepsLeft = b - 1
	Fn1062(m, dy)
	a = m.M
	b = m.StepsLeft
	goto gE
eY:
	if dz != 25542640 {
		goto gF
	}
gG:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 0
	goto eZ
gF:
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	goto gG
e0:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if dA == 0 {
		goto am
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	m.StepsLeft = b - 1
	m.T0[m4].(func(*base.Module, int32))(m, dA)
	a = m.M
	b = m.StepsLeft
	goto am
e1:
	dC = *(*int32)(unsafe.Add(a, uint32(N)+52))
	hN = 0
	if base.B2i32(dC == hN)|base.B2i32(dC == 25542640) == hN {
		goto gH
	}
gI:
	hO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if 0 < hO {
		goto gJ
	}
gK:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if m7 == 0 {
		goto as
	}
	hT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if hT == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, hT)
	a = m.M
	b = m.StepsLeft
as:
	if N != 25542640 {
		goto gL
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 0
	goto e2
gH:
	m.StepsLeft = b - 1
	Fn1062(m, dC)
	a = m.M
	b = m.StepsLeft
	goto gI
gJ:
	dD = 0
	hP = hO
	hQ = 0
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(m5+dD)))
	hR = 0
	if base.B2i32(dE == hR)|base.B2i32(dE == 25542640) == hR {
		goto gO
	}
	dF = hP
gP:
	hS = hQ + 1
	if hS < dF {
		dD = dD + 4
		hP = dF
		hQ = hS
		goto gN
	}
	goto gK
gO:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	m6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dF = m6
	goto gP
gL:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto gM
e3:
	dH = *(*int32)(unsafe.Add(a, uint32(O)+52))
	hU = 0
	if base.B2i32(dH == hU)|base.B2i32(dH == 25542640) == hU {
		goto gQ
	}
gR:
	hV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if 0 < hV {
		goto gS
	}
gT:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if na == 0 {
		goto at
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if h0 == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, h0)
	a = m.M
	b = m.StepsLeft
at:
	if O != 25542640 {
		goto gU
	}
gV:
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = 0
	goto e4
gQ:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto gR
gS:
	dI = 0
	hW = hV
	hX = 0
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(m8+dI)))
	hY = 0
	if base.B2i32(dJ == hY)|base.B2i32(dJ == 25542640) == hY {
		goto gX
	}
	dK = hW
gY:
	hZ = hX + 1
	if hZ < dK {
		dI = dI + 4
		hW = dK
		hX = hZ
		goto gW
	}
	goto gT
gX:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	m9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dK = m9
	goto gY
gU:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto gV
e5:
	nb = *(*int32)(unsafe.Add(a, uint32(dL)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	m.StepsLeft = b - 1
	m.T0[nc].(func(*base.Module, int32))(m, dL)
	a = m.M
	b = m.StepsLeft
	goto e6
e7:
	af = 1
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(af)
	ng = 25956896
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(af)
	*(*int32)(unsafe.Add(a, _consts[16])) = af
	nh = 17
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(nh)
	*(*int64)(unsafe.Add(a, _consts[21])) = 377962889304
	ni = 25956908
	*(*int32)(unsafe.Add(a, _consts[22])) = 25882852
	bw = 0
	*(*uint16)(unsafe.Add(a, _consts[23])) = uint16(bw)
	*(*int32)(unsafe.Add(a, _consts[24])) = bw
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 5789784
	h3 = P + 28
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = h3
	m.StepsLeft = b - 1
	nj = Fn1018(m, h3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = nj
	oL = *(*int64)(unsafe.Add(a, uint32(P)+20))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = oL
	m.StepsLeft = b - 1
	Fn9512(m, ni, P+8)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(af)
	Q = 2
	*(*uint16)(unsafe.Add(a, _consts[26])) = uint16(Q)
	R = 25837860
	*(*int32)(unsafe.Add(a, _consts[27])) = R
	*(*uint16)(unsafe.Add(a, _consts[28])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[29])) = R
	*(*uint16)(unsafe.Add(a, _consts[30])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[31])) = R
	*(*uint16)(unsafe.Add(a, _consts[32])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[33])) = R
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(af)
	*(*uint16)(unsafe.Add(a, _consts[35])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[36])) = R
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(af)
	*(*uint16)(unsafe.Add(a, _consts[38])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[39])) = R
	*(*uint16)(unsafe.Add(a, _consts[40])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[41])) = R
	*(*uint16)(unsafe.Add(a, _consts[42])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[43])) = R
	*(*uint16)(unsafe.Add(a, _consts[44])) = uint16(Q)
	*(*int32)(unsafe.Add(a, _consts[45])) = R
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(af)
	*(*int32)(unsafe.Add(a, _consts[47])) = bw
	m.StepsLeft = b - 1
	Fn9834(m, ng)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[48])) = bw
	goto e8
e9:
	nl = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[17]))) = uint8(nl)
	goto b
fg:
	nt = *(*int32)(unsafe.Add(a, uint32(l0)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+156))
	m.StepsLeft = b - 1
	r = m.T0[nu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+64))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+68)))
	if h8 != 1 {
		goto au
	}
	h9 = 0
	if base.B2i32(dN != 3)&base.B2i32(h9 < dN) == h9 {
		goto gZ
	}
g0:
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = uint8(nw)
	goto b
fa:
	h7 = 1
	goto ff
fb:
	h5 = no
	goto fc
fd:
	h6 = S + 186
	goto fe
au:
	dO = *(*int32)(unsafe.Add(a, uint32(x)+3484))
	if 11 <= dO {
		goto g1
	}
	ny = *(*int32)(unsafe.Add(a, uint32(x)+3476))
	if 0 < ny {
		goto g2
	}
	ic = *(*int32)(unsafe.Add(a, uint32(r)+1924))
	if uint32(ic) <= 65535 {
		goto g3
	}
g4:
	nB = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = uint8(nB)
	goto b
gZ:
	nv = *(*int32)(unsafe.Add(a, uint32(r)+76))
	ia = int32(*(*int16)(unsafe.Add(a, uint32(r)+72)))
	if ia < 0 {
		goto g5
	}
	ib = ia >> 5
g6:
	if ib == 1 {
		goto au
	}
	goto g0
g5:
	ib = nv
	goto g6
g1:
	nx = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = uint8(nx)
	goto b
g2:
	nz = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = uint8(nz)
	goto b
g7:
	ig = *(*int32)(unsafe.Add(a, uint32(x)+3464))
	nC = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = uint8(nC)
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*uint16)(unsafe.Add(a, uint32(nD)+uint32(_consts[49]))) = uint16(ic)
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ih = 0
	if h8 == ih {
		bx = ih
		goto x
	}
	if dN != 3 {
		bx = 0
		goto x
	}
	nF = *(*int32)(unsafe.Add(a, uint32(r)+76))
	dP = int32(*(*int16)(unsafe.Add(a, uint32(r)+72)))
	if dP < 0 {
		goto g8
	}
	ii = dP >> 5
g9:
	if ii == 0 {
		bx = 65535
		goto x
	}
	nG = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if dP&2 != 0 {
		goto ha
	}
	ij = nG
hb:
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(ij))))
	bx = nH
x:
	*(*uint16)(unsafe.Add(a, uint32(nE)+uint32(_consts[50]))) = uint16(bx)
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nJ = *(*int32)(unsafe.Add(a, uint32(r)+396))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(r)+392)))
	if dQ < 0 {
		goto hc
	}
	ik = dQ >> 5
hd:
	if ik != 0 {
		goto he
	}
	im = 65535
hf:
	*(*uint16)(unsafe.Add(a, uint32(nI)+uint32(_consts[51]))) = uint16(im)
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	in = 0
	if in < dO {
		goto hg
	}
	io = in
hh:
	*(*uint8)(unsafe.Add(a, uint32(nM)+uint32(_consts[52]))) = uint8(io)
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ip = 127
	if uint32(ip) <= uint32(ig) {
		goto hi
	}
	iq = ig
hj:
	*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[53]))) = uint8(iq)
	goto b
g3:
	nA = *(*int32)(unsafe.Add(a, uint32(r)+396))
	id = int32(*(*int16)(unsafe.Add(a, uint32(r)+392)))
	if id < 0 {
		goto hk
	}
	ie = id >> 5
hl:
	if ie == 1 {
		goto g7
	}
	goto g4
hk:
	ie = nA
	goto hl
g8:
	ii = nF
	goto g9
ha:
	ij = r + 74
	goto hb
hc:
	ik = nJ
	goto hd
he:
	nK = *(*int32)(unsafe.Add(a, uint32(r)+404))
	if dQ&2 != 0 {
		goto hm
	}
	il = nK
hn:
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	im = nL
	goto hf
hm:
	il = r + 394
	goto hn
hg:
	io = dO
	goto hh
hi:
	iq = ip
	goto hj
fh:
	nO = *(*int32)(unsafe.Add(a, uint32(dR)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	m.StepsLeft = b - 1
	m.T0[nP].(func(*base.Module, int32))(m, dR)
	a = m.M
	b = m.StepsLeft
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dS = nQ
	goto fi
fj:
	nR = *(*int32)(unsafe.Add(a, uint32(dT)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	m.StepsLeft = b - 1
	m.T0[nS].(func(*base.Module, int32))(m, dT)
	a = m.M
	b = m.StepsLeft
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = nT
	goto fk
fl:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65554
	goto fm
fo:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+98)) = uint16(iv)
	if iv == 0 {
		goto av
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+14)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(iw)
	if iw == 0 {
		goto av
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+16)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+102)) = uint16(nW)
av:
	nX = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(nX)
	goto fp
fq:
	dW = *(*int32)(unsafe.Add(a, uint32(T)+52))
	ix = 0
	if base.B2i32(dW == ix)|base.B2i32(dW == 25542640) == ix {
		goto ho
	}
hp:
	iy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if 0 < iy {
		goto hq
	}
hr:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if n0 == 0 {
		goto aw
	}
	iD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if iD == 25542640 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, iD)
	a = m.M
	b = m.StepsLeft
aw:
	if T != 25542640 {
		goto hs
	}
ht:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 0
	goto fr
ho:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto hp
hq:
	dX = 0
	iz = iy
	iA = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(nY+dX)))
	iB = 0
	if base.B2i32(dY == iB)|base.B2i32(dY == 25542640) == iB {
		goto hv
	}
	dZ = iz
hw:
	iC = iA + 1
	if iC < dZ {
		dX = dX + 4
		iz = dZ
		iA = iC
		goto hu
	}
	goto hr
hv:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	nZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dZ = nZ
	goto hw
hs:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto ht
fs:
	bz = iE
	goto ft
fu:
	bA = 2000000000
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bA
	goto fx
fy:
	d0 = iG
	goto fz
fA:
	bB = 127
	goto fB
fC:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bB
	goto fD
fE:
	bC = iI
	goto fF
fG:
	bD = 2000000000
	goto fH
fI:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bD
	goto fJ
fK:
	d1 = iK
	goto fL
fM:
	bE = 127
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bE
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto fR
fS:
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
	goto fT
}
func Fn10364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, xk, j, xl, z, J, xm, xn, xo, hk, xp, hl, xq, hm, m8, xr int32
	var hn, d0, d1, xs, m9, d2, xt, na, nb, nc, b8, ho, hp, nd, xu, ne int32
	var xv, d3, xw, d4, nf, ng, xx, xy, nh, ni, b9, nj, xz, nk, nl, nm int32
	var hq, xA, bs, c4, nn, xB, hr, d5, c5, d6, d7, d8, d9, xC, no, ea int32
	var xD, np, nq, nr, hs, ht, c6, xE, ns, xF, nt, xG, nu, nv, nw, c7 int32
	var eb, bt, ec, ed, nx, xH, xI, xJ, xK, ny, nz, hu, xL, hv, xM, hw int32
	var nA, xN, hx, ee, ef, xO, nB, eg, xP, nC, nD, nE, ca, hy, hz, nF int32
	var xQ, nG, xR, eh, xS, ei, nH, nI, xT, xU, nJ, nK, ej, xV, xW, xX int32
	var nL, ek, c8, nM, cb, aE, xY, nN, nO, xZ, x0, x1, x2, nP, x3, hA int32
	var x4, hB, x5, hC, nQ, x6, hD, el, em, x7, nR, en, x8, nS, nT, nU int32
	var cc, hE, hF, nV, x9, nW, ya, eo, yb, ep, nX, nY, yc, yd, nZ, n0 int32
	var c9, n1, ye, hG, yf, hH, yg, hI, n2, yh, hJ, eq, er, yi, n3, es int32
	var yj, n4, n5, n6, cd, hK, hL, n7, yk, n8, yl, et, ym, eu, n9, oa int32
	var yn, yo, ob, oc, da, od, yp, hM, yq, hN, yr, hO, oe, ys, hP, ev int32
	var ew, yt, of, ex, yu, og, oh, oi, ce, hQ, hR, oj, yv, ok, yw, ey int32
	var yx, ez, ol, om, yy, yz, on, oo, db, op, yA, hS, yB, hT, yC, hU int32
	var oq, yD, hV, eA, eB, yE, or, eC, yF, os, ot, ou, cf, hW, hX, ov int32
	var yG, ow, yH, eD, yI, eE, ox, oy, yJ, yK, oz, oA, dc, oB, yL, hY int32
	var yM, hZ, yN, h0, oC, yO, h1, eF, eG, yP, oD, eH, yQ, oE, oF, oG int32
	var cg, h2, h3, oH, yR, oI, yS, eI, yT, eJ, oJ, oK, yU, yV, oL, oM int32
	var dd, oN, yW, h4, yX, h5, yY, h6, oO, yZ, h7, eK, eL, y0, oP, eM int32
	var y1, oQ, oR, oS, ch, h8, h9, oT, y2, oU, y3, eN, y4, eO, oV, oW int32
	var y5, y6, oX, oY, de, oZ, y7, ia, y8, ib, y9, ic, o0, za, id, eP int32
	var eQ, zb, o1, eR, zc, o2, o3, o4, ci, ie, ig, o5, zd, o6, ze, eS int32
	var zf, eT, o7, o8, zg, zh, o9, pa, df, pb, zi, am, ih, zj, zk, ii int32
	var pc, zl, ij, eU, eV, zm, pd, eW, zn, pe, pf, pg, cj, ik, il, ph int32
	var zo, pi, zp, eX, zq, eY, pj, pk, zr, zs, pl, pm, dg, pn, po, zt int32
	var pp, eZ, e0, e1, e2, e3, e4, e5, e6, pq, pr, e7, ps, e8, pt, e9 int32
	var pu, fa, pv, fb, pw, fc, px, fd, py, im, zu, zv, zw, zx, pz, in int32
	var pA, pB, pC, pD, zy, fe, zz, pE, io, dh, q, ck, cl, cm, zA, a3 int32
	var zB, zC, d, ff, ip, pF, pG, iq, ir, is, fg, pH, it, iu, fh, iv int32
	var pI, pJ, iw, ix, iy, fi, pK, iz, iA, fj, iB, pL, pM, iC, iD, iE int32
	var fk, pN, iF, iG, fl, iH, pO, pP, iI, iJ, iK, fm, pQ, iL, iM, fn int32
	var iN, pR, pS, iO, iP, iQ, fo, pT, iR, iS, fp, iT, pU, pV, iU, iV int32
	var iW, fq, pW, iX, iY, fr, iZ, pX, pY, i0, i1, i2, fs, pZ, i3, i4 int32
	var ft, i5, p0, p1, i6, i7, i8, fu, p2, i9, ja, fv, jb, p3, p4, jc int32
	var jd, je, fw, p5, jf, jg, fx, jh, p6, p7, ji, jj, jk, fy, p8, jl int32
	var jm, jn, zD, zE, p9, zF, fz, qa, zG, fA, zH, zI, qb, qc, jo, fB int32
	var zJ, fC, zK, aF, jp, X, zL, di, cn, jq, an, zM, qd, qe, zN, ao int32
	var jr, dj, qf, zO, qg, zP, zQ, js, zR, zS, zT, zU, zV, qh, qi, zW int32
	var zX, zY, zZ, qj, z0, z1, z2, jt, dk, dl, af, z3, ap, n, qk, z4 int32
	var aq, z5, ju, ql, qm, qn, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af int32
	var Ag, Ah, f, co, a4, qo, ag, C, Ai, dm, Aj, Ak, jv, qp, jw, qq int32
	var Al, qr, Am, An, Ao, Ap, Aq, qs, Ar, As, At, Au, Av, Aw, r, K int32
	var fD, Ax, fE, Ay, Az, dn, AA, AB, AC, AD, AE, AF, AG, AH, AI, L int32
	var AJ, AK, fF, jx, qt, AL, AM, AN, do, qu, AO, qv, cp, fG, qw, AP int32
	var qx, AQ, jy, jz, AR, jA, qy, AS, qz, AT, qA, qB, jB, jC, jD, qC int32
	var qD, qE, jE, qF, jF, qG, AU, qH, fH, AV, AW, qI, AX, qJ, AY, qK int32
	var qL, fI, AZ, qM, jG, qN, fJ, qO, qP, A0, A1, qQ, qR, a5, ah, D int32
	var A2, dp, A3, A4, jH, qS, jI, qT, A5, qU, A6, A7, A8, A9, Ba, qV int32
	var Bb, Bc, Bd, Be, Bf, Bg, s, a6, fK, Bh, fL, Bi, Bj, dq, Bk, Bl int32
	var Bm, Bn, Bo, Bp, Bq, Br, Bs, qW, fM, Bt, qX, jJ, qY, fN, qZ, q0 int32
	var Bu, Bv, q1, cq, dr, aG, q2, aH, Bw, ar, Bx, jK, q3, q4, q5, By int32
	var Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, o, Y, ds, aI, q6 int32
	var fO, BK, BL, q7, BM, BN, BO, q8, jL, q9, fP, ra, BP, rb, BQ, rc int32
	var rd, re, a7, jM, ai, bu, BR, dt, BS, BT, jN, rf, jO, rg, BU, rh int32
	var BV, BW, BX, BY, BZ, ri, B0, B1, B2, B3, B4, B5, y, B6, rj, fQ int32
	var B7, rk, jP, rl, fR, rm, jQ, rn, B8, B9, du, ro, fS, Z, dv, aJ int32
	var rp, fT, Ca, Cb, rq, Cc, Cd, Ce, rr, jR, rs, fU, rt, Cf, ru, Cg int32
	var rv, fV, rw, fW, Ch, rx, jS, ry, fX, rz, rA, Ci, Cj, fY, dw, rB int32
	var fZ, Ck, rC, jT, rD, f0, rE, rF, Cl, Cm, rG, f1, Cn, rH, jU, rI int32
	var f2, rJ, rK, Co, Cp, rL, jV, jW, Cq, rM, rN, rO, f3, rP, jX, f4 int32
	var Cr, f5, Cs, E, jY, jZ, rQ, j0, j1, f6, rR, j2, Ct, Cu, j3, rS int32
	var Cv, f7, Cw, F, j4, j5, rT, j6, j7, f8, rU, j8, Cx, Cy, j9, cr int32
	var cs, ct, a8, e, c, cu, a9, bv, f9, cv, cw, ba, cx, bb, bc, ga int32
	var cy, bw, cz, aK, gb, cA, cB, cC, aj, Cz, as, p, rV, CA, at, CB int32
	var ka, rW, rX, rY, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN int32
	var k, rZ, gc, dx, bd, ak, G, CO, dy, CP, CQ, kb, r0, kc, r1, CR int32
	var r2, CS, CT, CU, CV, CW, r3, CX, CY, CZ, C0, C1, C2, g, N, gd int32
	var C3, ge, C4, C5, dz, C6, C7, C8, C9, Da, Db, Dc, Dd, De, I, Df int32
	var P, Dg, r4, gf, r5, dA, kd, Dh, Di, ke, r6, Dj, Dk, Dl, dB, r7 int32
	var Dm, r8, cD, aL, gg, r9, bx, Dn, sa, Do, kf, Dp, kg, sb, Dq, sc int32
	var Dr, sd, se, kh, ki, kj, sf, sg, sh, kk, si, kl, Ds, km, Dt, sj int32
	var sk, sl, Du, sm, by, Dv, Dw, sn, Dx, so, Dy, sp, bz, bA, gh, aM int32
	var be, Dz, gi, DA, DB, dC, DC, DD, DE, DF, DG, DH, DI, DJ, DK, w int32
	var au, DL, dD, DM, sq, sr, DN, ss, kn, st, DO, su, sv, sw, ko, DP int32
	var sx, sy, DQ, sz, kp, sA, DR, sB, sC, sD, kq, DS, sE, sF, DT, sG int32
	var kr, DU, sH, sI, DV, sJ, ks, sK, DW, sL, sM, sN, kt, DX, sO, sP int32
	var DY, sQ, ku, sR, DZ, sS, sT, sU, kv, D0, sV, sW, D1, sX, kw, D2 int32
	var sY, sZ, D3, s0, kx, D4, s1, D5, s2, ky, t, D6, s3, kz, s4, kA int32
	var s5, D7, s6, D8, Q, s7, s8, s9, R, bB, D9, cE, ta, Ea, gj, Eb int32
	var Ec, tb, tc, dE, Ed, Ee, kB, Ef, gk, kC, td, Eg, gl, kD, te, tf int32
	var tg, Eh, cF, cG, Ei, th, bC, Ej, ti, Ek, tj, gm, El, tk, tl, gn int32
	var tm, Em, tn, dF, En, Eo, Ep, kE, to, gp, dG, dH, tp, gq, Eq, tq int32
	var kF, tr, gr, ts, tt, Er, Es, tu, cH, dI, aN, tv, aO, Et, av, Eu int32
	var kG, tw, tx, ty, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG int32
	var l, tz, bf, dJ, aa, bD, EH, dK, EI, EJ, kH, tA, kI, tB, EK, tC int32
	var EL, EM, EN, EO, EP, tD, EQ, ER, ES, ET, EU, EV, i, EW, bE, EX int32
	var tE, aP, gs, gt, aQ, bg, EY, gu, EZ, E0, dL, E1, E2, E3, E4, E5 int32
	var E6, E7, E8, E9, x, aw, tF, Fa, dM, Fb, tG, tH, Fc, tI, kJ, tJ int32
	var Fd, tK, tL, tM, kK, Fe, tN, tO, Ff, tP, kL, tQ, Fg, tR, tS, tT int32
	var kM, Fh, tU, tV, Fi, tW, kN, Fj, tX, tY, Fk, tZ, kO, t0, Fl, t1 int32
	var t2, t3, kP, Fm, t4, t5, Fn, t6, kQ, t7, Fo, t8, t9, ua, kR, Fp int32
	var ub, uc, Fq, ud, kS, Fr, ue, uf, Fs, ug, kT, Ft, uh, Fu, ui, kU int32
	var u, Fv, uj, kV, uk, kW, ul, Fw, um, Fx, S, un, uo, up, T, bF int32
	var Fy, cI, uq, Fz, gv, FA, FB, ur, us, dN, FC, FD, kX, FE, gw, kY int32
	var ut, FF, gx, kZ, uu, uv, uw, FG, cJ, cK, FH, ux, bG, FI, uy, FJ int32
	var uz, gy, FK, uA, uB, gz, k0, FL, uC, uD, bH, bI, uE, gA, FM, uF int32
	var k1, uG, gB, uH, uI, FN, FO, uJ, uK, k2, ab, dO, aR, uL, gC, FP int32
	var FQ, uM, FR, FS, FT, uN, k3, uO, gD, uP, FU, uQ, FV, uR, uS, uT int32
	var dP, dQ, uU, gE, FW, uV, k4, uW, gF, uX, uY, FX, FY, bJ, bK, bL int32
	var aS, aT, dR, cL, bM, ax, dS, aU, bN, bO, bP, bQ, bR, ay, aV, bS int32
	var dT, bT, dU, bU, bV, bW, uZ, gG, FZ, u0, k5, u1, gH, u2, u3, F0 int32
	var F1, u4, gI, F2, u5, k6, u6, gJ, u7, u8, F3, F4, u9, va, F5, vb int32
	var gK, vc, F6, vd, ve, gL, vf, F7, vg, vh, gM, k7, k8, k9, la, ac int32
	var F8, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, cM, cN, cO, bh, bi, h, aW, bX, cP, cQ, cR, aX, bY, cS, cT int32
	var cU, cV, cW, F9, vi, lr, Ga, ls, lt, vj, vk, lu, lv, lw, gN, vl int32
	var lx, ly, lz, lA, vm, vn, lB, lC, lD, gO, vo, lE, lF, lG, lH, vp int32
	var vq, lI, lJ, lK, gP, vr, lL, lM, lN, lO, vs, vt, lP, lQ, lR, gQ int32
	var vu, lS, lT, lU, lV, vv, vw, lW, lX, lY, gR, vx, lZ, l4, l5, l6 int32
	var vy, vz, l7, l8, l9, gS, vA, ma, mb, mc, md, vB, vC, me, mf, mg int32
	var gT, vD, mh, mi, mj, mk, vE, vF, ml, mm, mn, gU, vG, mo, mp, mq int32
	var mr, vH, vI, ms, mt, mu, gV, vJ, mv, mw, mx, my, vK, vL, mz, mA int32
	var mB, gW, vM, mC, mD, Gb, aY, Gc, vN, mE, vO, gX, vP, Gd, vQ, vR int32
	var mF, vS, gY, vT, Ge, vU, vV, H, vW, gZ, Gf, vX, vY, vZ, g0, Gg int32
	var v0, v1, v2, Gh, v3, v4, v5, mG, v6, v7, v8, mH, v9, mI, wa, mJ int32
	var wb, wc, bZ, cX, g1, wd, we, wf, mK, wg, wh, mL, g2, wi, mM, g3 int32
	var g4, mN, wj, wk, wl, wm, Gi, az, g5, wn, Gj, wo, wp, g6, wq, Gk int32
	var wr, ws, mO, Gl, bj, bk, bl, aZ, A, cY, b0, bm, bn, v, b1, ad int32
	var a0, bo, bp, Gm, wt, Gn, wu, Go, Gp, wv, ww, dV, dW, mP, cZ, wx int32
	var wy, mQ, Gq, wz, wA, wB, wC, wD, wE, mR, wF, aA, aB, dX, b2, Gr int32
	var aC, wG, Gs, g7, Gt, Gu, wH, wI, dY, Gv, Gw, mS, mT, Gx, wJ, mU int32
	var wK, Gy, g8, mV, Gz, c0, GA, wL, ae, GB, wM, GC, wN, mW, mX, c1 int32
	var mY, mZ, wO, wP, wQ, wR, g9, GD, GE, GF, GG, GH, wS, m0, wT, ha int32
	var wU, GI, wV, wW, m1, wX, hb, wY, GJ, wZ, w0, b3, al, bq, hc, U int32
	var hd, he, b4, b5, GK, GL, GM, dZ, GN, w1, GO, w2, GP, GQ, w3, GR int32
	var w4, GS, w5, V, B, aD, W, O, a1, a2, GT, GU, GV, GW, m2, GX int32
	var m3, GY, m4, w6, GZ, m5, hf, hg, G1, w7, hh, G2, w8, w9, xa, c2 int32
	var m6, m7, xb, G3, xc, G4, hi, G5, hj, xd, xe, G6, G7, xf, xg, c3 int32
	var G8, xh, xi, G9, xj, Ha, Hb, b6, b7 int32
	var Hc int64
	_, _, _, _, _, _, _, _, _ = zR, zU, Bl, Bo, Br, Bs, BN, Cd, FS
	br = 0
	xk = m.G0
	j = xk - 96
	m.G0 = j
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+200)))
	if xl != 0 {
		b6 = j
		b7 = br
		goto s
	}
	z = l2 + 200
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if xm == 1 {
		goto b0
	}
b1:
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+724)))
	if uint32(xo) < 32 {
		bs = J
		goto aD
	}
	hk = l0 + 720
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hl = 0
	xq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m8 = xq - hm
	xr = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	hn = int32(*(*int16)(unsafe.Add(a, uint32(hk)+4)))
	if hn < hl {
		goto b2
	}
	d0 = hn >> 5
b3:
	if m8 < d0 {
		goto b4
	}
	d1 = d0
b5:
	if d1 <= 0 {
		b9 = hl
		goto K
	}
	xs = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	if hn&2 != 0 {
		goto b6
	}
	m9 = xs
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	xt = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	na = int32(*(*uint16)(unsafe.Add(a, uint32(d2)+4)))
	nb = base.I32_extend16_s(na)
	if nb < 0 {
		goto b8
	}
	nc = nb >> 5
b9:
	b8 = hl
	ho = m9
	hp = hm << 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = 65535
	if uint32(b8+hm) < uint32(nc) {
		goto cb
	}
	d3 = nd
cc:
	if uint32(b8) < uint32(d0) {
		goto cd
	}
	d4 = nd
ce:
	nf = 0
	if base.B2i32(xp == nf)|base.B2i32(d3 == d4) == nf {
		goto cf
	}
	if d3 != d4 {
		b9 = b8
		goto K
	}
cg:
	nh = 2
	ni = b8 + 1
	if d1 != ni {
		b8 = ni
		ho = ho + nh
		hp = hp + nh
		goto ca
	}
	b9 = d1
K:
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	nk = int32(*(*int16)(unsafe.Add(a, uint32(l0)+724)))
	if nk < 0 {
		goto ch
	}
	nl = nk >> 5
ci:
	if nl == b9 {
		goto cj
	}
	hq = nj
ck:
	xA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b9 == xA-hq {
		V = l0
		B = l1
		aD = l2
		W = 1
		O = j
		a1 = z
		a2 = J
		goto f
	}
	bs = hq
aD:
	c4 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(c4) <= 31 {
		goto cl
	}
	hr = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = d5 - bs
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d7 = c4 >> 5
	if c4 < hr {
		goto cm
	}
	d8 = d7
cn:
	if c5 < d8 {
		goto co
	}
	d9 = d8
cp:
	if d9 <= 0 {
		c7 = c5
		eb = d5
		bt = hr
		ec = d7
		ed = d6
		goto L
	}
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c4&2 != 0 {
		goto cq
	}
	no = xC
cr:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	xD = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	np = int32(*(*uint16)(unsafe.Add(a, uint32(ea)+4)))
	nq = base.I32_extend16_s(np)
	if nq < 0 {
		goto cs
	}
	nr = nq >> 5
ct:
	hs = bs << 1
	ht = no
	c6 = hr
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bs+c6) < uint32(nr) {
		goto cv
	}
	nt = 65535
cw:
	if uint32(c6) < uint32(d8) {
		goto cx
	}
	nu = 65535
cy:
	if nu != nt {
		c7 = c5
		eb = d5
		bt = c6
		ec = d7
		ed = d6
		goto L
	}
	nv = 2
	nw = c6 + 1
	if d9 != nw {
		hs = hs + nv
		ht = ht + nv
		c6 = nw
		goto cu
	}
	c7 = c5
	eb = d5
	bt = d9
	ec = d7
	ed = d6
L:
	if c4 < 0 {
		goto cz
	}
	nx = ec
cA:
	if nx == bt {
		goto cB
	}
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if 32 <= uint32(nz) {
		goto cC
	}
	nL = nz
	ek = -1
	c8 = bs
	nM = eb
cD:
	cb = nM - c8
	aE = base.B2i32(c7 == bt) | base.B2i32(ek == cb)
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nN = base.I32_extend16_s(nL)
	if nN < 0 {
		goto cE
	}
	nO = nN >> 5
cF:
	if nO == ek {
		goto cG
	}
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if x3 == 0 {
		goto cH
	}
	in = *(*int32)(unsafe.Add(a, uint32(l1)))
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(in)+4)))
	if pA&17 != 0 {
		goto cI
	}
	if pA&2 != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 25837860
	pB = *(*int32)(unsafe.Add(a, uint32(in)+16))
	pC = pB + c8<<1
	if pB != 0 {
		fe = pC
		goto aE
	}
	pD = pC
cK:
	zy = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+36)) = uint16(zy)
	io = pD
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = io
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 25808856
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dh
	q = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	ck = j + 32
	cl = j + 20
	cm = j + 16
	zA = m.G0
	a3 = zA - 448
	m.G0 = a3
	zB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dh < zB {
		b3 = l0
		al = l1
		bq = l2
		hc = l3
		U = j
		hd = aE
		he = a3
		b4 = z
		b5 = J
		goto B
	}
	zC = m.G0
	d = zC - 240
	m.G0 = d
	ff = *(*int32)(unsafe.Add(a, _consts[54]))
	if ff != 0 {
		goto cL
	}
cM:
	fh = *(*int32)(unsafe.Add(a, _consts[55]))
	if fh != 0 {
		goto cN
	}
cO:
	fj = *(*int32)(unsafe.Add(a, _consts[56]))
	if fj != 0 {
		goto cP
	}
cQ:
	fl = *(*int32)(unsafe.Add(a, _consts[57]))
	if fl != 0 {
		goto cR
	}
cS:
	fn = *(*int32)(unsafe.Add(a, _consts[58]))
	if fn != 0 {
		goto cT
	}
cU:
	fp = *(*int32)(unsafe.Add(a, _consts[59]))
	if fp != 0 {
		goto cV
	}
cW:
	fr = *(*int32)(unsafe.Add(a, _consts[60]))
	if fr != 0 {
		goto cX
	}
cY:
	ft = *(*int32)(unsafe.Add(a, _consts[61]))
	if ft != 0 {
		goto cZ
	}
c0:
	fv = *(*int32)(unsafe.Add(a, _consts[62]))
	if fv != 0 {
		goto c1
	}
c2:
	fx = *(*int32)(unsafe.Add(a, _consts[63]))
	if fx != 0 {
		goto c3
	}
c4:
	jn = 0
	zD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if jn < zD {
		bj = l0
		bk = l1
		bl = l2
		aZ = l3
		A = jn
		cY = d
		b0 = q
		bm = j
		bn = aE
		v = a3
		b1 = cl
		ad = z
		a0 = ck
		bo = cm
		bp = J
		goto x
	}
	m.StepsLeft = b - 1
	zE = Fn8570(m)
	a = m.M
	b = m.StepsLeft
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = p9
	if q == p9 {
		goto c5
	}
	fB = q
c6:
	m.StepsLeft = b - 1
	zJ = Fn1018(m, fB)
	a = m.M
	b = m.StepsLeft
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = fC
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d + 61
	*(*uint16)(unsafe.Add(a, uint32(d)+60)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = zJ
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fB
	Hc = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Hc
	m.StepsLeft = b - 1
	Fn8640(m, d+32, d+180, fC, d+108)
	a = m.M
	b = m.StepsLeft
	zK = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fC < zK {
		goto c7
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = jp
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = d + 189
	*(*uint16)(unsafe.Add(a, uint32(d)+188)) = uint16(jp)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = jp
	X = d + 180
	if aF != 0 {
		goto c8
	}
	di = 0
c9:
	cn = d + 112
	jq = m.G0
	an = jq + -64
	m.G0 = an
	zM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 0 < zM {
		goto g
	}
	qd = 0
	if aF|base.B2i32(di == qd) != 0 {
		goto da
	}
	qe = qd
db:
	if qe == 0 {
		goto dc
	}
	if di < 0 {
		goto dd
	}
	ao = di
de:
	if ao <= 0 {
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, uint32(X)))
	dj = *(*int32)(unsafe.Add(a, uint32(X)+52))
	qf = jr + dj
	if qf == aF {
		goto df
	}
	if base.B2i32(uint32(aF) < uint32(jr))|base.B2i32(uint32(qf) <= uint32(aF)) != 0 {
		goto aG
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if ao < zQ-dj {
		goto aG
	}
	js = 0
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = js
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(an)+16)) = uint16(js)
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = jq + -47
	m.StepsLeft = b - 1
	zR = Fn8440(m, jq+-56, aF, ao, cn)
	a = m.M
	b = m.StepsLeft
	zS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	zT = *(*int32)(unsafe.Add(a, uint32(an)+60))
	m.StepsLeft = b - 1
	zU = Fn8440(m, X, zS, zT, cn)
	a = m.M
	b = m.StepsLeft
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if zV == js {
		goto g
	}
	qh = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if qh == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, qh)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = an - -64
	z2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if z2 <= 0 {
		goto dg
	}
	jV = jn
	jW = dh
dh:
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+188)))
	if Cq == 0 {
		goto aH
	}
	rM = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if rM == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, rM)
	a = m.M
	b = m.StepsLeft
aH:
	rN = 25542640
	if jW == 0 {
		f3 = rN
		goto aI
	}
	m.StepsLeft = b - 1
	rO = Fn1061(m, jW)
	a = m.M
	b = m.StepsLeft
	if rO != 0 {
		f3 = rO
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	lb = l0
	lc = l1
	ld = l2
	le = l3
	lf = d
	lg = q
	lh = j
	li = aE
	lj = a3
	lk = br
	ll = cl
	lm = z
	ln = ck
	lo = cm
	lp = J
aJ:
	lq = 0
	cM = lb
	cN = lc
	cO = ld
	bh = le
	bi = lf
	h = lg
	aW = lq
	bX = lq
	cP = lh
	cQ = li
	cR = lj
	aX = lq
	bY = lk
	cS = ll
	cT = lm
	cU = ln
	cV = lo
	cW = lp
aK:
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+60)))
	if F9 == 0 {
		goto aL
	}
	vi = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	if vi == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, vi)
	a = m.M
	b = m.StepsLeft
aL:
	lr = 0
	Ga = *(*int32)(unsafe.Add(a, uint32(bh)))
	if lr < Ga {
		bj = cM
		bk = cN
		bl = cO
		aZ = bh
		A = lr
		cY = bi
		b0 = h
		bm = cP
		bn = cQ
		v = cR
		b1 = cS
		ad = cT
		a0 = cU
		bo = cV
		bp = cW
		goto x
	}
	ls = *(*int32)(unsafe.Add(a, _consts[54]))
	if ls != 0 {
		goto di
	}
dj:
	lz = *(*int32)(unsafe.Add(a, _consts[55]))
	if lz == 0 {
		goto aM
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	if base.B2i32(lA == 0)|base.B2i32(lA != vm) != 0 {
		lE = lA
		lF = vm
		goto aN
	}
	vn = 1
	lB = h + vn
	lC = lz + vn
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	if gO == 0 {
		lE = gO
		lF = lD
		goto aN
	}
	vo = 1
	if gO == lD {
		lB = lB + vo
		lC = lC + vo
		goto dk
	}
	lE = gO
	lF = lD
aN:
	if lE-lF != 0 {
		goto aM
	}
	az = 1
h:
	if 0 < bY {
		goto dl
	}
dm:
	if aW != 25542640 {
		goto dn
	}
do:
	if 0 < bX {
		goto dp
	}
dq:
	if aX != 25542640 {
		goto dr
	}
ds:
	mO = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[54])))
	Gl = *(*int32)(unsafe.Add(a, uint32(mO)+176))
	*(*int32)(unsafe.Add(a, uint32(mO)+176)) = Gl + 1
	bj = cM
	bk = cN
	bl = cO
	aZ = bh
	A = mO
	cY = bi
	b0 = h
	bm = cP
	bn = cQ
	v = cR
	b1 = cS
	ad = cT
	a0 = cU
	bo = cV
	bp = cW
x:
	m.G0 = cY + 240
	Gm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 0 < Gm {
		b3 = bj
		al = bk
		bq = bl
		hc = aZ
		U = bm
		hd = bn
		he = v
		b4 = ad
		b5 = bp
		goto B
	}
	wt = *(*int32)(unsafe.Add(a, uint32(A)+168))
	Gn = *(*int32)(unsafe.Add(a, uint32(A)+172))
	wu = *(*int32)(unsafe.Add(a, uint32(A)+160))
	Go = *(*int32)(unsafe.Add(a, uint32(A)+164))
	Gp = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	wv = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+4)))
	ww = base.I32_extend16_s(wv)
	if ww < 0 {
		goto dt
	}
	dV = ww >> 5
du:
	dW = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	mP = dV - dW
	if 100 <= mP {
		goto dv
	}
	cZ = mP
dw:
	if dW < dV {
		goto dx
	}
	wx = dV
dy:
	wy = 0
	if wy <= dW {
		goto dz
	}
	mQ = wy
dA:
	Gq = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if wv&2 != 0 {
		goto dB
	}
	wz = Gq
dC:
	wA = mQ<<1 + wz
	wB = v + 240
	if wA == wB {
		goto M
	}
	wC = dV - mQ
	if cZ < wC {
		goto dD
	}
	wD = wC
dE:
	wE = 0
	if wE <= mP {
		goto dF
	}
	mR = wE
dG:
	if mR <= 0 {
		goto M
	}
	wF = mR << 1
	if wF == 0 {
		goto M
	}
	base.MemoryCopy(m, wB, wA, wF)
M:
	aA = v + 240
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 0
	aB = v + 32
	dX = 100
	b2 = v + 28
	Gr = m.G0
	aC = Gr - 608
	m.G0 = aC
	if b0 != 0 {
		dY = b0
		goto C
	}
	wG = *(*int32)(unsafe.Add(a, _consts[12]))
	if wG == 0 {
		goto dH
	}
	g7 = wG
dI:
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+4)))
	switch Gt {
	case 0:
		dY = 8637602
		goto C
	case 1:
		goto dJ
	case 2:
		goto dK
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = b6 + 96
	m.StepsLeft = b
	return b7 & 1
f:
	GT = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if GT == 0 {
		goto dL
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if GU != 1 {
		b6 = O
		b7 = W
		goto s
	}
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+68)))
	if GV&192 != 0 {
		b6 = O
		b7 = W
		goto s
	}
	GW = int32(*(*uint16)(unsafe.Add(a, uint32(V)+660)))
	if uint32(GW) < 32 {
		b6 = O
		b7 = W
		goto s
	}
	m2 = V + 656
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	m3 = 0
	GY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w6 = GY - m4
	GZ = *(*int32)(unsafe.Add(a, uint32(m2)+8))
	m5 = int32(*(*int16)(unsafe.Add(a, uint32(m2)+4)))
	if m5 < m3 {
		goto dM
	}
	hf = m5 >> 5
dN:
	if w6 < hf {
		goto dO
	}
	hg = hf
dP:
	if hg <= 0 {
		c3 = m3
		goto N
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(m2)+16))
	if m5&2 != 0 {
		goto dQ
	}
	w7 = G1
dR:
	hh = *(*int32)(unsafe.Add(a, uint32(B)))
	G2 = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	w8 = int32(*(*uint16)(unsafe.Add(a, uint32(hh)+4)))
	w9 = base.I32_extend16_s(w8)
	if w9 < 0 {
		goto dS
	}
	xa = w9 >> 5
dT:
	c2 = m3
	m6 = w7
	m7 = m4 << 1
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = 65535
	if uint32(c2+m4) < uint32(xa) {
		goto dV
	}
	hi = xb
dW:
	if uint32(c2) < uint32(hf) {
		goto dX
	}
	hj = xb
dY:
	xd = 0
	if base.B2i32(GX == xd)|base.B2i32(hi == hj) == xd {
		goto dZ
	}
	if hi != hj {
		c3 = c2
		goto N
	}
d0:
	xf = 2
	xg = c2 + 1
	if hg != xg {
		c2 = xg
		m6 = m6 + xf
		m7 = m7 + xf
		goto dU
	}
	c3 = hg
N:
	G8 = *(*int32)(unsafe.Add(a, uint32(V)+664))
	xh = int32(*(*int16)(unsafe.Add(a, uint32(V)+660)))
	if xh < 0 {
		goto d1
	}
	xi = xh >> 5
d2:
	if c3 == xi {
		goto d3
	}
d4:
	xj = 1
	if W&xj != 0 {
		b6 = O
		b7 = xj
		goto s
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Hb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b6 = O
	b7 = base.B2i32(c3 == Ha-Hb)
	goto s
b0:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	if xn&192 == 0 {
		bs = J
		goto aD
	}
	goto b1
b2:
	d0 = xr
	goto b3
b4:
	d1 = m8
	goto b5
b6:
	m9 = l0 + 726
	goto b7
b8:
	nc = xt
	goto b9
cb:
	xu = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	if na&2 != 0 {
		goto d5
	}
	ne = xu
d6:
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(ne+hp))))
	d3 = xv
	goto cc
d5:
	ne = d2 + 6
	goto d6
cd:
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(ho))))
	d4 = xw
	goto ce
cf:
	ng = 1
	m.StepsLeft = b - 1
	xx = Fn8555(m, d3, ng)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xy = Fn8555(m, d4, ng)
	a = m.M
	b = m.StepsLeft
	if xx == xy {
		goto cg
	}
	b9 = b8
	goto K
ch:
	nl = xz
	goto ci
cj:
	nm = nj + b9
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nm
	hq = nm
	goto ck
cl:
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	xB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = nn - bs
	eb = nn
	bt = -1
	ec = br
	ed = xB
	goto L
cm:
	d8 = d6
	goto cn
co:
	d9 = c5
	goto cp
cq:
	no = l0 + 18
	goto cr
cs:
	nr = xD
	goto ct
cv:
	xE = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	if np&2 != 0 {
		goto d7
	}
	ns = xE
d8:
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(ns+hs))))
	nt = xF
	goto cw
d7:
	ns = ea + 6
	goto d8
cx:
	xG = int32(*(*uint16)(unsafe.Add(a, uint32(ht))))
	nu = xG
	goto cy
cz:
	nx = ed
	goto cA
cB:
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(xH)
	xI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = xI
	xJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+206)) = uint16(xJ)
	xK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ny = xK + bt
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ny
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ny
	V = l0
	B = l1
	aD = l2
	W = base.B2i32(c7 == bt)
	O = j
	a1 = z
	a2 = J
	goto f
cC:
	hu = l0 + 76
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hv = 0
	xM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nA = xM - hw
	xN = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	hx = int32(*(*int16)(unsafe.Add(a, uint32(hu)+4)))
	if hx < hv {
		goto d9
	}
	ee = hx >> 5
ea:
	if nA < ee {
		goto eb
	}
	ef = ee
ec:
	if ef <= 0 {
		ej = hv
		goto O
	}
	xO = *(*int32)(unsafe.Add(a, uint32(hu)+16))
	if hx&2 != 0 {
		goto ed
	}
	nB = xO
ee:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	xP = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+4)))
	nD = base.I32_extend16_s(nC)
	if nD < 0 {
		goto ef
	}
	nE = nD >> 5
eg:
	ca = hv
	hy = nB
	hz = hw << 1
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = 65535
	if uint32(ca+hw) < uint32(nE) {
		goto ei
	}
	eh = nF
ej:
	if uint32(ca) < uint32(ee) {
		goto ek
	}
	ei = nF
el:
	nH = 0
	if base.B2i32(xL == nH)|base.B2i32(eh == ei) == nH {
		goto em
	}
	if eh != ei {
		ej = ca
		goto O
	}
en:
	nJ = 2
	nK = ca + 1
	if ef != nK {
		ca = nK
		hy = hy + nJ
		hz = hz + nJ
		goto eh
	}
	ej = ef
O:
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	xW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	xX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nL = xV
	ek = ej
	c8 = xX
	nM = xW
	goto cD
d9:
	ee = xN
	goto ea
eb:
	ef = nA
	goto ec
ed:
	nB = l0 + 82
	goto ee
ef:
	nE = xP
	goto eg
ei:
	xQ = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	if nC&2 != 0 {
		goto eo
	}
	nG = xQ
ep:
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(nG+hz))))
	eh = xR
	goto ej
eo:
	nG = eg + 6
	goto ep
ek:
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	ei = xS
	goto el
em:
	nI = 1
	m.StepsLeft = b - 1
	xT = Fn8555(m, eh, nI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xU = Fn8555(m, ei, nI)
	a = m.M
	b = m.StepsLeft
	if xT == xU {
		goto en
	}
	ej = ca
	goto O
cE:
	nO = xY
	goto cF
cG:
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(xZ)
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = x0
	x1 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+206)) = uint16(x1)
	x2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nP = x2 + ek
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nP
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = nP
	V = l0
	B = l1
	aD = l2
	W = aE
	O = j
	a1 = z
	a2 = J
	goto f
cH:
	hA = l0 + 144
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hB = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nQ = x5 - hC
	x6 = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	hD = int32(*(*int16)(unsafe.Add(a, uint32(hA)+4)))
	if hD < hB {
		goto eq
	}
	el = hD >> 5
er:
	if nQ < el {
		goto es
	}
	em = el
et:
	if em <= 0 {
		c9 = hB
		goto P
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(hA)+16))
	if hD&2 != 0 {
		goto eu
	}
	nR = x7
ev:
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	x8 = *(*int32)(unsafe.Add(a, uint32(en)+8))
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(en)+4)))
	nT = base.I32_extend16_s(nS)
	if nT < 0 {
		goto ew
	}
	nU = nT >> 5
ex:
	cc = hB
	hE = nR
	hF = hC << 1
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = 65535
	if uint32(cc+hC) < uint32(nU) {
		goto ez
	}
	eo = nV
eA:
	if uint32(cc) < uint32(el) {
		goto eB
	}
	ep = nV
eC:
	nX = 0
	if base.B2i32(x4 == nX)|base.B2i32(eo == ep) == nX {
		goto eD
	}
	if eo != ep {
		c9 = cc
		goto P
	}
eE:
	nZ = 2
	n0 = cc + 1
	if em != n0 {
		cc = n0
		hE = hE + nZ
		hF = hF + nZ
		goto ey
	}
	c9 = em
P:
	n1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+148)))
	ye = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	hG = l0 + 208
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hH = 0
	yg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n2 = yg - hI
	yh = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	hJ = int32(*(*int16)(unsafe.Add(a, uint32(hG)+4)))
	if hJ < hH {
		goto eF
	}
	eq = hJ >> 5
eG:
	if n2 < eq {
		goto eH
	}
	er = eq
eI:
	if er <= 0 {
		da = hH
		goto Q
	}
	yi = *(*int32)(unsafe.Add(a, uint32(hG)+16))
	if hJ&2 != 0 {
		goto eJ
	}
	n3 = yi
eK:
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	yj = *(*int32)(unsafe.Add(a, uint32(es)+8))
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(es)+4)))
	n5 = base.I32_extend16_s(n4)
	if n5 < 0 {
		goto eL
	}
	n6 = n5 >> 5
eM:
	cd = hH
	hK = n3
	hL = hI << 1
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = 65535
	if uint32(cd+hI) < uint32(n6) {
		goto eO
	}
	et = n7
eP:
	if uint32(cd) < uint32(eq) {
		goto eQ
	}
	eu = n7
eR:
	n9 = 0
	if base.B2i32(yf == n9)|base.B2i32(et == eu) == n9 {
		goto eS
	}
	if et != eu {
		da = cd
		goto Q
	}
eT:
	ob = 2
	oc = cd + 1
	if er != oc {
		cd = oc
		hK = hK + ob
		hL = hL + ob
		goto eN
	}
	da = er
Q:
	od = int32(*(*int16)(unsafe.Add(a, uint32(l0)+212)))
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	hM = l0 + 272
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hN = 0
	yr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oe = yr - hO
	ys = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	hP = int32(*(*int16)(unsafe.Add(a, uint32(hM)+4)))
	if hP < hN {
		goto eU
	}
	ev = hP >> 5
eV:
	if oe < ev {
		goto eW
	}
	ew = ev
eX:
	if ew <= 0 {
		db = hN
		goto R
	}
	yt = *(*int32)(unsafe.Add(a, uint32(hM)+16))
	if hP&2 != 0 {
		goto eY
	}
	of = yt
eZ:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	yu = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	og = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+4)))
	oh = base.I32_extend16_s(og)
	if oh < 0 {
		goto e0
	}
	oi = oh >> 5
e1:
	ce = hN
	hQ = of
	hR = hO << 1
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = 65535
	if uint32(ce+hO) < uint32(oi) {
		goto e3
	}
	ey = oj
e4:
	if uint32(ce) < uint32(ev) {
		goto e5
	}
	ez = oj
e6:
	ol = 0
	if base.B2i32(yq == ol)|base.B2i32(ey == ez) == ol {
		goto e7
	}
	if ey != ez {
		db = ce
		goto R
	}
e8:
	on = 2
	oo = ce + 1
	if ew != oo {
		ce = oo
		hQ = hQ + on
		hR = hR + on
		goto e2
	}
	db = ew
R:
	op = int32(*(*int16)(unsafe.Add(a, uint32(l0)+276)))
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	hS = l0 + 336
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hT = 0
	yC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oq = yC - hU
	yD = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	hV = int32(*(*int16)(unsafe.Add(a, uint32(hS)+4)))
	if hV < hT {
		goto e9
	}
	eA = hV >> 5
fa:
	if oq < eA {
		goto fb
	}
	eB = eA
fc:
	if eB <= 0 {
		dc = hT
		goto S
	}
	yE = *(*int32)(unsafe.Add(a, uint32(hS)+16))
	if hV&2 != 0 {
		goto fd
	}
	or = yE
fe:
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	yF = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	os = int32(*(*uint16)(unsafe.Add(a, uint32(eC)+4)))
	ot = base.I32_extend16_s(os)
	if ot < 0 {
		goto ff
	}
	ou = ot >> 5
fg:
	cf = hT
	hW = or
	hX = hU << 1
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = 65535
	if uint32(cf+hU) < uint32(ou) {
		goto fi
	}
	eD = ov
fj:
	if uint32(cf) < uint32(eA) {
		goto fk
	}
	eE = ov
fl:
	ox = 0
	if base.B2i32(yB == ox)|base.B2i32(eD == eE) == ox {
		goto fm
	}
	if eD != eE {
		dc = cf
		goto S
	}
fn:
	oz = 2
	oA = cf + 1
	if eB != oA {
		cf = oA
		hW = hW + oz
		hX = hX + oz
		goto fh
	}
	dc = eB
S:
	oB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	hY = l0 + 400
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	hZ = 0
	yN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oC = yN - h0
	yO = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(hY)+4)))
	if h1 < hZ {
		goto fo
	}
	eF = h1 >> 5
fp:
	if oC < eF {
		goto fq
	}
	eG = eF
fr:
	if eG <= 0 {
		dd = hZ
		goto T
	}
	yP = *(*int32)(unsafe.Add(a, uint32(hY)+16))
	if h1&2 != 0 {
		goto fs
	}
	oD = yP
ft:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	yQ = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+4)))
	oF = base.I32_extend16_s(oE)
	if oF < 0 {
		goto fu
	}
	oG = oF >> 5
fv:
	cg = hZ
	h2 = oD
	h3 = h0 << 1
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = 65535
	if uint32(cg+h0) < uint32(oG) {
		goto fx
	}
	eI = oH
fy:
	if uint32(cg) < uint32(eF) {
		goto fz
	}
	eJ = oH
fA:
	oJ = 0
	if base.B2i32(yM == oJ)|base.B2i32(eI == eJ) == oJ {
		goto fB
	}
	if eI != eJ {
		dd = cg
		goto T
	}
fC:
	oL = 2
	oM = cg + 1
	if eG != oM {
		cg = oM
		h2 = h2 + oL
		h3 = h3 + oL
		goto fw
	}
	dd = eG
T:
	oN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	h4 = l0 + 464
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	h5 = 0
	yY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oO = yY - h6
	yZ = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	h7 = int32(*(*int16)(unsafe.Add(a, uint32(h4)+4)))
	if h7 < h5 {
		goto fD
	}
	eK = h7 >> 5
fE:
	if oO < eK {
		goto fF
	}
	eL = eK
fG:
	if eL <= 0 {
		de = h5
		goto U
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(h4)+16))
	if h7&2 != 0 {
		goto fH
	}
	oP = y0
fI:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	y1 = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+4)))
	oR = base.I32_extend16_s(oQ)
	if oR < 0 {
		goto fJ
	}
	oS = oR >> 5
fK:
	ch = h5
	h8 = oP
	h9 = h6 << 1
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = 65535
	if uint32(ch+h6) < uint32(oS) {
		goto fM
	}
	eN = oT
fN:
	if uint32(ch) < uint32(eK) {
		goto fO
	}
	eO = oT
fP:
	oV = 0
	if base.B2i32(yX == oV)|base.B2i32(eN == eO) == oV {
		goto fQ
	}
	if eN != eO {
		de = ch
		goto U
	}
fR:
	oX = 2
	oY = ch + 1
	if eL != oY {
		ch = oY
		h8 = h8 + oX
		h9 = h9 + oX
		goto fL
	}
	de = eL
U:
	oZ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	y7 = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	ia = l0 + 528
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ib = 0
	y9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o0 = y9 - ic
	za = *(*int32)(unsafe.Add(a, uint32(ia)+8))
	id = int32(*(*int16)(unsafe.Add(a, uint32(ia)+4)))
	if id < ib {
		goto fS
	}
	eP = id >> 5
fT:
	if o0 < eP {
		goto fU
	}
	eQ = eP
fV:
	if eQ <= 0 {
		df = ib
		goto V
	}
	zb = *(*int32)(unsafe.Add(a, uint32(ia)+16))
	if id&2 != 0 {
		goto fW
	}
	o1 = zb
fX:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	zc = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(eR)+4)))
	o3 = base.I32_extend16_s(o2)
	if o3 < 0 {
		goto fY
	}
	o4 = o3 >> 5
fZ:
	ci = ib
	ie = o1
	ig = ic << 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = 65535
	if uint32(ci+ic) < uint32(o4) {
		goto f1
	}
	eS = o5
f2:
	if uint32(ci) < uint32(eP) {
		goto f3
	}
	eT = o5
f4:
	o7 = 0
	if base.B2i32(y8 == o7)|base.B2i32(eS == eT) == o7 {
		goto f5
	}
	if eS != eT {
		df = ci
		goto V
	}
f6:
	o9 = 2
	pa = ci + 1
	if eQ != pa {
		ci = pa
		ie = ie + o9
		ig = ig + o9
		goto f0
	}
	df = eQ
V:
	pb = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	zi = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	am = 0
	ih = l0 + 592
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	zk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pc = zk - ii
	zl = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	ij = int32(*(*int16)(unsafe.Add(a, uint32(ih)+4)))
	if ij < am {
		goto f7
	}
	eU = ij >> 5
f8:
	if pc < eU {
		goto f9
	}
	eV = eU
ga:
	if eV <= 0 {
		dg = am
		goto W
	}
	zm = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	if ij&2 != 0 {
		goto gb
	}
	pd = zm
gc:
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	zn = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(eW)+4)))
	pf = base.I32_extend16_s(pe)
	if pf < 0 {
		goto gd
	}
	pg = pf >> 5
ge:
	cj = am
	ik = pd
	il = ii << 1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = 65535
	if uint32(cj+ii) < uint32(pg) {
		goto gg
	}
	eX = ph
gh:
	if uint32(cj) < uint32(eU) {
		goto gi
	}
	eY = ph
gj:
	pj = 0
	if base.B2i32(zj == pj)|base.B2i32(eX == eY) == pj {
		goto gk
	}
	if eX != eY {
		dg = cj
		goto W
	}
gl:
	pl = 2
	pm = cj + 1
	if eV != pm {
		cj = pm
		ik = ik + pl
		il = il + pl
		goto gf
	}
	dg = eV
W:
	pn = 0
	po = aE | (base.B2i32(am < c9) | base.B2i32(am < da) | base.B2i32(am < db) | base.B2i32(am < dc) | base.B2i32(am < dd) | base.B2i32(am < de) | base.B2i32(am < df) | base.B2i32(pn < dg))
	zt = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	pp = int32(*(*int16)(unsafe.Add(a, uint32(l0)+596)))
	if pp < pn {
		goto gm
	}
	eZ = pp >> 5
gn:
	if pb < 0 {
		goto gp
	}
	e0 = pb >> 5
gq:
	if oZ < 0 {
		goto gr
	}
	e1 = oZ >> 5
gs:
	if oN < 0 {
		goto gt
	}
	e2 = oN >> 5
gu:
	if oB < 0 {
		goto gv
	}
	e3 = oB >> 5
gw:
	if op < 0 {
		goto gx
	}
	e4 = op >> 5
gy:
	if od < 0 {
		goto gz
	}
	e5 = od >> 5
gA:
	if n1 < 0 {
		goto gB
	}
	e6 = n1 >> 5
gC:
	pq = 0
	if pq < e6 {
		goto gD
	}
	pr = pq
gE:
	if e6 == c9 {
		goto gF
	}
	e7 = 0
gG:
	if e7 < e5 {
		goto gH
	}
	ps = e7
gI:
	if e5 == da {
		goto gJ
	}
	e8 = e7
gK:
	if e8 < e4 {
		goto gL
	}
	pt = e8
gM:
	if e4 == db {
		goto gN
	}
	e9 = e8
gO:
	if e9 < e3 {
		goto gP
	}
	pu = e9
gQ:
	if e3 == dc {
		goto gR
	}
	fa = e9
gS:
	if fa < e2 {
		goto gT
	}
	pv = fa
gU:
	if e2 == dd {
		goto gV
	}
	fb = fa
gW:
	if fb < e1 {
		goto gX
	}
	pw = fb
gY:
	if de == e1 {
		goto gZ
	}
	fc = fb
g0:
	if fc < e0 {
		goto g1
	}
	px = fc
g2:
	if e0 == df {
		goto g3
	}
	fd = fc
g4:
	if fd < eZ {
		goto g5
	}
	py = fd
g6:
	if dg == eZ {
		goto g7
	}
	im = fd
g8:
	if im == 0 {
		V = l0
		B = l1
		aD = l2
		W = po
		O = j
		a1 = z
		a2 = J
		goto f
	}
	zu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(zu)
	zv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = zv
	zw = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+206)) = uint16(zw)
	zx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pz = zx + im
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pz
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = pz
	V = l0
	B = l1
	aD = l2
	W = po
	O = j
	a1 = z
	a2 = J
	goto f
eq:
	el = x6
	goto er
es:
	em = nQ
	goto et
eu:
	nR = l0 + 150
	goto ev
ew:
	nU = x8
	goto ex
ez:
	x9 = *(*int32)(unsafe.Add(a, uint32(en)+16))
	if nS&2 != 0 {
		goto g9
	}
	nW = x9
ha:
	ya = int32(*(*uint16)(unsafe.Add(a, uint32(nW+hF))))
	eo = ya
	goto eA
g9:
	nW = en + 6
	goto ha
eB:
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(hE))))
	ep = yb
	goto eC
eD:
	nY = 1
	m.StepsLeft = b - 1
	yc = Fn8555(m, eo, nY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yd = Fn8555(m, ep, nY)
	a = m.M
	b = m.StepsLeft
	if yc == yd {
		goto eE
	}
	c9 = cc
	goto P
eF:
	eq = yh
	goto eG
eH:
	er = n2
	goto eI
eJ:
	n3 = l0 + 214
	goto eK
eL:
	n6 = yj
	goto eM
eO:
	yk = *(*int32)(unsafe.Add(a, uint32(es)+16))
	if n4&2 != 0 {
		goto hb
	}
	n8 = yk
hc:
	yl = int32(*(*uint16)(unsafe.Add(a, uint32(n8+hL))))
	et = yl
	goto eP
hb:
	n8 = es + 6
	goto hc
eQ:
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	eu = ym
	goto eR
eS:
	oa = 1
	m.StepsLeft = b - 1
	yn = Fn8555(m, et, oa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yo = Fn8555(m, eu, oa)
	a = m.M
	b = m.StepsLeft
	if yn == yo {
		goto eT
	}
	da = cd
	goto Q
eU:
	ev = ys
	goto eV
eW:
	ew = oe
	goto eX
eY:
	of = l0 + 278
	goto eZ
e0:
	oi = yu
	goto e1
e3:
	yv = *(*int32)(unsafe.Add(a, uint32(ex)+16))
	if og&2 != 0 {
		goto hd
	}
	ok = yv
he:
	yw = int32(*(*uint16)(unsafe.Add(a, uint32(ok+hR))))
	ey = yw
	goto e4
hd:
	ok = ex + 6
	goto he
e5:
	yx = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	ez = yx
	goto e6
e7:
	om = 1
	m.StepsLeft = b - 1
	yy = Fn8555(m, ey, om)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yz = Fn8555(m, ez, om)
	a = m.M
	b = m.StepsLeft
	if yy == yz {
		goto e8
	}
	db = ce
	goto R
e9:
	eA = yD
	goto fa
fb:
	eB = oq
	goto fc
fd:
	or = l0 + 342
	goto fe
ff:
	ou = yF
	goto fg
fi:
	yG = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	if os&2 != 0 {
		goto hf
	}
	ow = yG
hg:
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(ow+hX))))
	eD = yH
	goto fj
hf:
	ow = eC + 6
	goto hg
fk:
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	eE = yI
	goto fl
fm:
	oy = 1
	m.StepsLeft = b - 1
	yJ = Fn8555(m, eD, oy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yK = Fn8555(m, eE, oy)
	a = m.M
	b = m.StepsLeft
	if yJ == yK {
		goto fn
	}
	dc = cf
	goto S
fo:
	eF = yO
	goto fp
fq:
	eG = oC
	goto fr
fs:
	oD = l0 + 406
	goto ft
fu:
	oG = yQ
	goto fv
fx:
	yR = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	if oE&2 != 0 {
		goto hh
	}
	oI = yR
hi:
	yS = int32(*(*uint16)(unsafe.Add(a, uint32(oI+h3))))
	eI = yS
	goto fy
hh:
	oI = eH + 6
	goto hi
fz:
	yT = int32(*(*uint16)(unsafe.Add(a, uint32(h2))))
	eJ = yT
	goto fA
fB:
	oK = 1
	m.StepsLeft = b - 1
	yU = Fn8555(m, eI, oK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yV = Fn8555(m, eJ, oK)
	a = m.M
	b = m.StepsLeft
	if yU == yV {
		goto fC
	}
	dd = cg
	goto T
fD:
	eK = yZ
	goto fE
fF:
	eL = oO
	goto fG
fH:
	oP = l0 + 470
	goto fI
fJ:
	oS = y1
	goto fK
fM:
	y2 = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	if oQ&2 != 0 {
		goto hj
	}
	oU = y2
hk:
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(oU+h9))))
	eN = y3
	goto fN
hj:
	oU = eM + 6
	goto hk
fO:
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	eO = y4
	goto fP
fQ:
	oW = 1
	m.StepsLeft = b - 1
	y5 = Fn8555(m, eN, oW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y6 = Fn8555(m, eO, oW)
	a = m.M
	b = m.StepsLeft
	if y5 == y6 {
		goto fR
	}
	de = ch
	goto U
fS:
	eP = za
	goto fT
fU:
	eQ = o0
	goto fV
fW:
	o1 = l0 + 534
	goto fX
fY:
	o4 = zc
	goto fZ
f1:
	zd = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if o2&2 != 0 {
		goto hl
	}
	o6 = zd
hm:
	ze = int32(*(*uint16)(unsafe.Add(a, uint32(o6+ig))))
	eS = ze
	goto f2
hl:
	o6 = eR + 6
	goto hm
f3:
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(ie))))
	eT = zf
	goto f4
f5:
	o8 = 1
	m.StepsLeft = b - 1
	zg = Fn8555(m, eS, o8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zh = Fn8555(m, eT, o8)
	a = m.M
	b = m.StepsLeft
	if zg == zh {
		goto f6
	}
	df = ci
	goto V
f7:
	eU = zl
	goto f8
f9:
	eV = pc
	goto ga
gb:
	pd = l0 + 598
	goto gc
gd:
	pg = zn
	goto ge
gg:
	zo = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if pe&2 != 0 {
		goto hn
	}
	pi = zo
ho:
	zp = int32(*(*uint16)(unsafe.Add(a, uint32(pi+il))))
	eX = zp
	goto gh
hn:
	pi = eW + 6
	goto ho
gi:
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(ik))))
	eY = zq
	goto gj
gk:
	pk = 1
	m.StepsLeft = b - 1
	zr = Fn8555(m, eX, pk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zs = Fn8555(m, eY, pk)
	a = m.M
	b = m.StepsLeft
	if zr == zs {
		goto gl
	}
	dg = cj
	goto W
gm:
	eZ = zt
	goto gn
gp:
	e0 = zi
	goto gq
gr:
	e1 = y7
	goto gs
gt:
	e2 = yW
	goto gu
gv:
	e3 = yL
	goto gw
gx:
	e4 = yA
	goto gy
gz:
	e5 = yp
	goto gA
gB:
	e6 = ye
	goto gC
gD:
	pr = e6
	goto gE
gF:
	e7 = pr
	goto gG
gH:
	ps = e5
	goto gI
gJ:
	e8 = ps
	goto gK
gL:
	pt = e4
	goto gM
gN:
	e9 = pt
	goto gO
gP:
	pu = e3
	goto gQ
gR:
	fa = pu
	goto gS
gT:
	pv = e2
	goto gU
gV:
	fb = pv
	goto gW
gX:
	pw = e1
	goto gY
gZ:
	fc = pw
	goto g0
g1:
	px = e0
	goto g2
g3:
	fd = px
	goto g4
g5:
	py = eZ
	goto g6
g7:
	im = py
	goto g8
aE:
	if cb < 0 {
		goto hp
	}
	if uint32(cb) <= 1023 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = cb
	pE = 65512
hr:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = fe
	*(*uint16)(unsafe.Add(a, uint32(j)+36)) = uint16(pE)
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = cb
	io = fe
	goto aF
cI:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 25837860
	pD = c8 << 1
	goto cK
cJ:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 25837860
	fe = in + c8<<1 + 6
	goto aE
hp:
	zz = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+36)) = uint16(zz)
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = 0
	io = fe
	goto aF
hq:
	pE = cb<<5 | 8
	goto hr
B:
	m.G0 = he + 448
	if hd == 0 {
		goto hs
	}
	dZ = 1
ht:
	GN = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 0 < GN {
		goto aO
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if w1 == 0 {
		goto aO
	}
	GO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	w2 = GO + w1
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = w2
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = w2
aO:
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = 25837860
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+36)))
	if GP&4 == 0 {
		V = b3
		B = al
		aD = bq
		W = dZ
		O = U
		a1 = b4
		a2 = b5
		goto f
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(U)+48))
	w3 = GQ - 4
	GR = *(*int32)(unsafe.Add(a, uint32(w3)))
	w4 = GR - 1
	*(*int32)(unsafe.Add(a, uint32(w3))) = w4
	if w4 != 0 {
		V = b3
		B = al
		aD = bq
		W = dZ
		O = U
		a1 = b4
		a2 = b5
		goto f
	}
	GS = *(*int32)(unsafe.Add(a, uint32(U)+48))
	w5 = GS - 4
	if w5 == 25542640 {
		V = b3
		B = al
		aD = bq
		W = dZ
		O = U
		a1 = b4
		a2 = b5
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, w5)
	a = m.M
	b = m.StepsLeft
	V = b3
	B = al
	aD = bq
	W = dZ
	O = U
	a1 = b4
	a2 = b5
	goto f
e:
	F8 = *(*int32)(unsafe.Add(a, uint32(ac)+176))
	*(*int32)(unsafe.Add(a, uint32(ac)+176)) = F8 + 1
	bj = l0
	bk = l1
	bl = l2
	aZ = l3
	A = ac
	cY = d
	b0 = q
	bm = j
	bn = aE
	v = a3
	b1 = cl
	ad = z
	a0 = ck
	bo = cm
	bp = J
	goto x
cL:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if base.B2i32(ip == 0)|base.B2i32(ip != pF) != 0 {
		it = ip
		iu = pF
		goto aP
	}
	pG = 1
	iq = q + pG
	ir = ff + pG
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if fg == 0 {
		it = fg
		iu = is
		goto aP
	}
	pH = 1
	if fg == is {
		iq = iq + pH
		ir = ir + pH
		goto hu
	}
	it = fg
	iu = is
aP:
	if it-iu == 0 {
		ac = ff
		goto e
	}
	goto cM
cN:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if base.B2i32(iv == 0)|base.B2i32(iv != pI) != 0 {
		iz = iv
		iA = pI
		goto aQ
	}
	pJ = 1
	iw = q + pJ
	ix = fh + pJ
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	if fi == 0 {
		iz = fi
		iA = iy
		goto aQ
	}
	pK = 1
	if fi == iy {
		iw = iw + pK
		ix = ix + pK
		goto hv
	}
	iz = fi
	iA = iy
aQ:
	if iz-iA == 0 {
		ac = fh
		goto e
	}
	goto cO
cP:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if base.B2i32(iB == 0)|base.B2i32(iB != pL) != 0 {
		iF = iB
		iG = pL
		goto aR
	}
	pM = 1
	iC = q + pM
	iD = fj + pM
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	if fk == 0 {
		iF = fk
		iG = iE
		goto aR
	}
	pN = 1
	if fk == iE {
		iC = iC + pN
		iD = iD + pN
		goto hw
	}
	iF = fk
	iG = iE
aR:
	if iF-iG == 0 {
		ac = fj
		goto e
	}
	goto cQ
cR:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if base.B2i32(iH == 0)|base.B2i32(iH != pO) != 0 {
		iL = iH
		iM = pO
		goto aS
	}
	pP = 1
	iI = q + pP
	iJ = fl + pP
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if fm == 0 {
		iL = fm
		iM = iK
		goto aS
	}
	pQ = 1
	if fm == iK {
		iI = iI + pQ
		iJ = iJ + pQ
		goto hx
	}
	iL = fm
	iM = iK
aS:
	if iL-iM == 0 {
		ac = fl
		goto e
	}
	goto cS
cT:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if base.B2i32(iN == 0)|base.B2i32(iN != pR) != 0 {
		iR = iN
		iS = pR
		goto aT
	}
	pS = 1
	iO = q + pS
	iP = fn + pS
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	if fo == 0 {
		iR = fo
		iS = iQ
		goto aT
	}
	pT = 1
	if fo == iQ {
		iO = iO + pT
		iP = iP + pT
		goto hy
	}
	iR = fo
	iS = iQ
aT:
	if iR-iS == 0 {
		ac = fn
		goto e
	}
	goto cU
cV:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if base.B2i32(iT == 0)|base.B2i32(iT != pU) != 0 {
		iX = iT
		iY = pU
		goto aU
	}
	pV = 1
	iU = q + pV
	iV = fp + pV
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if fq == 0 {
		iX = fq
		iY = iW
		goto aU
	}
	pW = 1
	if fq == iW {
		iU = iU + pW
		iV = iV + pW
		goto hz
	}
	iX = fq
	iY = iW
aU:
	if iX-iY == 0 {
		ac = fp
		goto e
	}
	goto cW
cX:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if base.B2i32(iZ == 0)|base.B2i32(iZ != pX) != 0 {
		i3 = iZ
		i4 = pX
		goto aV
	}
	pY = 1
	i0 = q + pY
	i1 = fr + pY
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	if fs == 0 {
		i3 = fs
		i4 = i2
		goto aV
	}
	pZ = 1
	if fs == i2 {
		i0 = i0 + pZ
		i1 = i1 + pZ
		goto hA
	}
	i3 = fs
	i4 = i2
aV:
	if i3-i4 == 0 {
		ac = fr
		goto e
	}
	goto cY
cZ:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if base.B2i32(i5 == 0)|base.B2i32(i5 != p0) != 0 {
		i9 = i5
		ja = p0
		goto aW
	}
	p1 = 1
	i6 = q + p1
	i7 = ft + p1
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	if fu == 0 {
		i9 = fu
		ja = i8
		goto aW
	}
	p2 = 1
	if fu == i8 {
		i6 = i6 + p2
		i7 = i7 + p2
		goto hB
	}
	i9 = fu
	ja = i8
aW:
	if i9-ja == 0 {
		ac = ft
		goto e
	}
	goto c0
c1:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if base.B2i32(jb == 0)|base.B2i32(jb != p3) != 0 {
		jf = jb
		jg = p3
		goto aX
	}
	p4 = 1
	jc = q + p4
	jd = fv + p4
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	if fw == 0 {
		jf = fw
		jg = je
		goto aX
	}
	p5 = 1
	if fw == je {
		jc = jc + p5
		jd = jd + p5
		goto hC
	}
	jf = fw
	jg = je
aX:
	if jf-jg == 0 {
		ac = fv
		goto e
	}
	goto c2
c3:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if base.B2i32(jh == 0)|base.B2i32(jh != p6) != 0 {
		jl = jh
		jm = p6
		goto aY
	}
	p7 = 1
	ji = q + p7
	jj = fx + p7
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	if fy == 0 {
		jl = fy
		jm = jk
		goto aY
	}
	p8 = 1
	if fy == jk {
		ji = ji + p8
		jj = jj + p8
		goto hD
	}
	jl = fy
	jm = jk
aY:
	if jl-jm == 0 {
		ac = fx
		goto e
	}
	goto c4
c5:
	zF = m.G0
	fz = zF - 16
	m.G0 = fz
	qa = *(*int32)(unsafe.Add(a, _consts[12]))
	if qa == 0 {
		goto hE
	}
	fA = qa
hF:
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+4)))
	switch zH {
	case 0:
		jo = 8637602
		goto X
	case 1:
		goto hG
	case 2:
		goto hH
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	fB = jo
	goto c6
hE:
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = 0
	m.StepsLeft = b - 1
	zG = Fn8475(m, fz+12)
	a = m.M
	b = m.StepsLeft
	fA = zG
	goto hF
X:
	m.G0 = fz + 16
	goto hI
hG:
	jo = fA + 19
	goto X
hH:
	zI = *(*int32)(unsafe.Add(a, uint32(fA)+28))
	qb = *(*int32)(unsafe.Add(a, uint32(zI)+4))
	if qb != 0 {
		goto hJ
	}
	qc = 8637602
hK:
	jo = qc
	goto X
hJ:
	qc = qb
	goto hK
c7:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	lb = l0
	lc = l1
	ld = l2
	le = l3
	lf = d
	lg = q
	lh = j
	li = aE
	lj = a3
	lk = br
	ll = cl
	lm = z
	ln = ck
	lo = cm
	lp = J
	goto aJ
c8:
	m.StepsLeft = b - 1
	zL = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	di = zL
	goto c9
da:
	qe = base.B2i32(-1 <= di)
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(cn))) = 1
	goto g
dd:
	m.StepsLeft = b - 1
	zN = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	ao = zN
	goto de
df:
	zO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if !(zO-dj <= ao) {
		qg = ao + dj
		*(*int32)(unsafe.Add(a, uint32(X)+52)) = qg
		zP = 0
		*(*uint8)(unsafe.Add(a, uint32(qg+jr))) = uint8(zP)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 5
	goto g
aG:
	qi = 0
	m.StepsLeft = b - 1
	zW = Fn8438(m, X, ao+dj+1, qi, cn)
	a = m.M
	b = m.StepsLeft
	if zW == qi {
		goto g
	}
	if ao != 0 {
		goto hL
	}
hM:
	zZ = *(*int32)(unsafe.Add(a, uint32(X)+52))
	qj = zZ + ao
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = qj
	z0 = *(*int32)(unsafe.Add(a, uint32(X)))
	z1 = 0
	*(*uint8)(unsafe.Add(a, uint32(z0+qj))) = uint8(z1)
	goto g
hL:
	zX = *(*int32)(unsafe.Add(a, uint32(X)))
	zY = *(*int32)(unsafe.Add(a, uint32(X)+52))
	base.MemoryCopy(m, zX+zY, aF, ao)
	goto hM
dg:
	m.StepsLeft = b - 1
	jt = Fn8570(m)
	a = m.M
	b = m.StepsLeft
	dk = dh
	dl = dh
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = af
	z3 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	ap = d + 236
	m.StepsLeft = b - 1
	n = Fn8848(m, af, 8453086, z3, af, ap)
	a = m.M
	b = m.StepsLeft
	qk = 25796259
	z4 = m.G0
	aq = z4 - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = qk
	if ap == af {
		f = af
		goto t
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 0 < z5 {
		f = af
		goto t
	}
	if n == 0 {
		goto hO
	}
	ju = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if base.B2i32(ju&-268435456 != 536870912)&base.B2i32(ju&-536870912 != 1073741824) == 0 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 17
	f = af
t:
	m.G0 = aq + 16
	if f == 0 {
		cq = dk
		dr = dl
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if co <= 0 {
		cq = dk
		dr = dl
		goto Y
	}
	if jt != 0 {
		goto hQ
	}
	a5 = 0
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	D = d + 236
	A2 = m.G0
	dp = A2 - 16
	m.G0 = dp
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = ah
	if D == ah {
		s = ah
		goto n
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < A3 {
		s = ah
		goto n
	}
	if f == 0 {
		goto hS
	}
	if a5 < 0 {
		goto aZ
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if A4 <= a5 {
		goto aZ
	}
	jH = *(*int32)(unsafe.Add(a, uint32(f)+88))
	qS = int32(uint32(jH) >> 28)
	if 14 < uint32(qS) {
		s = ah
		goto n
	}
	jI = int32(1) << (uint(qS) % 32)
	if jI&16579 == 0 {
		goto hT
	}
	m.StepsLeft = b - 1
	A9 = Fn8839(m, ah, f, D)
	a = m.M
	b = m.StepsLeft
	s = A9
n:
	m.G0 = dp + 16
	a6 = 0
	fK = d + 176
	Bh = m.G0
	fL = Bh - 16
	m.G0 = fL
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = a6
	if D == a6 {
		goto i
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 < Bi {
		goto i
	}
	if s == 0 {
		goto hU
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if Bj <= a6 {
		goto hV
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s)+88))
	switch int32(uint32(dq) >> 28) {
	case 0, 6:
		goto hW
	case 1, 7, 14:
		goto hX
	case 2, 4, 5:
		goto hY
	case 3:
		goto hZ
	case 8, 9:
		goto h0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 5
i:
	m.G0 = fL + 16
	if s == 0 {
		goto Z
	}
	qW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if qW != 0 {
		goto h1
	}
h2:
	jJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	qY = 0
	if base.B2i32(jJ == qY)|base.B2i32(jJ == 25542640) == qY {
		goto h3
	}
h4:
	fN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	qZ = 0
	if base.B2i32(fN == 25542640)|base.B2i32(fN == qZ)|base.B2i32(fN == s+20) == qZ {
		goto h5
	}
h6:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = q0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q0
	Bu = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if base.B2i32(s == 25542640)|base.B2i32(Bu != 19700503) != 0 {
		goto Z
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if Bv != 19641227 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
Z:
	q1 = a5 + 1
	if q1 != co {
		a5 = q1
		goto hR
	}
	cq = co + dk
	dr = co<<1 + dl
Y:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aG
	q2 = 25796272
	aH = d + 112
	Bw = m.G0
	ar = Bw - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = q2
	if aH == aG {
		o = aG
		goto u
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 0 < Bx {
		o = aG
		goto u
	}
	if n == 0 {
		goto h7
	}
	jK = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if base.B2i32(jK&-268435456 != 536870912)&base.B2i32(jK&-536870912 != 1073741824) == 0 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 17
	o = aG
u:
	m.G0 = ar + 16
	if o == 0 {
		goto h9
	}
	re = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if 0 < re {
		goto ia
	}
	fS = cq
ib:
	Z = d + 180
	dv = m.G0
	aJ = dv + -64
	m.G0 = aJ
	rp = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if rp != 0 {
		goto ic
	}
	fV = 0
id:
	m.G0 = aJ - -64
	rw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if rw != 0 {
		goto ie
	}
ig:
	jS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ry = 0
	if base.B2i32(jS == ry)|base.B2i32(jS == 25542640) == ry {
		goto ih
	}
ii:
	fX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	rz = 0
	if base.B2i32(fX == 25542640)|base.B2i32(fX == rz)|base.B2i32(fX == o+20) == rz {
		goto ij
	}
ik:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = rA
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = rA
	Ci = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(Ci != 19700503) != 0 {
		fY = fV
		dw = fS
		goto aa
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if Cj != 19641227 {
		fY = fV
		dw = fS
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	fY = fV
	dw = fS
aa:
	if f == 0 {
		goto ab
	}
	rB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if rB != 0 {
		goto il
	}
im:
	jT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	rD = 0
	if base.B2i32(jT == rD)|base.B2i32(jT == 25542640) == rD {
		goto in
	}
io:
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rE = 0
	if base.B2i32(f0 == 25542640)|base.B2i32(f0 == rE)|base.B2i32(f0 == f+20) == rE {
		goto ip
	}
iq:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = rF
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = rF
	Cl = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(Cl != 19700503) != 0 {
		goto ab
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if Cm != 19641227 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
ab:
	if n == 0 {
		goto ac
	}
	rG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if rG != 0 {
		goto ir
	}
is:
	jU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	rI = 0
	if base.B2i32(jU == rI)|base.B2i32(jU == 25542640) == rI {
		goto it
	}
iu:
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	rJ = 0
	if base.B2i32(f2 == 25542640)|base.B2i32(f2 == rJ)|base.B2i32(f2 == n+20) == rJ {
		goto iv
	}
iw:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = rK
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = rK
	Co = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(Co != 19700503) != 0 {
		goto ac
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if Cp != 19641227 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
ac:
	if fY != 0 {
		dk = dw
		dl = dr
		goto hN
	}
	rL = 4
	jV = dr << (uint(rL) % 32)
	jW = dw << (uint(rL) % 32)
	goto dh
hO:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	f = af
	goto t
hP:
	ql = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qm = aq + 8
	m.StepsLeft = b - 1
	qn = Fn8891(m, ql+20, ju, aq+4, qm)
	a = m.M
	b = m.StepsLeft
	if qn == -1 {
		goto ix
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Ag = *(*int32)(unsafe.Add(a, uint32(n+16)))
	m.StepsLeft = b - 1
	Ah = Fn8846(m, ql, qn, Ae, -1, Af, Ag, 0, af, ap)
	a = m.M
	b = m.StepsLeft
	f = Ah
	goto t
a0:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 2
	f = af
	goto t
ix:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = qk
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+92)))
	if z6 == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	z7 = Fn8856(m, n, qm, aq+12, ap)
	a = m.M
	b = m.StepsLeft
	z8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 0 < z8 {
		goto a0
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Aa = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	Ab = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Ac = *(*int32)(unsafe.Add(a, uint32(n+16)))
	m.StepsLeft = b - 1
	Ad = Fn8846(m, z7, z9, Aa, -1, Ab, Ac, 0, af, ap)
	a = m.M
	b = m.StepsLeft
	f = Ad
	goto t
hQ:
	a4 = 0
	qo = dl
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	C = d + 236
	Ai = m.G0
	dm = Ai - 16
	m.G0 = dm
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = ag
	if C == ag {
		r = ag
		goto o
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < Aj {
		r = ag
		goto o
	}
	if f == 0 {
		goto iz
	}
	if a4 < 0 {
		goto a1
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if Ak <= a4 {
		goto a1
	}
	jv = *(*int32)(unsafe.Add(a, uint32(f)+88))
	qp = int32(uint32(jv) >> 28)
	if 14 < uint32(qp) {
		r = ag
		goto o
	}
	jw = int32(1) << (uint(qp) % 32)
	if jw&16579 == 0 {
		goto iA
	}
	m.StepsLeft = b - 1
	Ap = Fn8839(m, ag, f, C)
	a = m.M
	b = m.StepsLeft
	r = Ap
o:
	m.G0 = dm + 16
	K = 0
	fD = d + 176
	Ax = m.G0
	fE = Ax - 16
	m.G0 = fE
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = K
	if C == K {
		L = K
		goto j
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < Ay {
		L = K
		goto j
	}
	if r == 0 {
		goto iB
	}
	Az = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if Az <= K {
		goto iC
	}
	dn = *(*int32)(unsafe.Add(a, uint32(r)+88))
	switch int32(uint32(dn) >> 28) {
	case 0, 6:
		goto iD
	case 1, 7, 14:
		goto iE
	case 2, 4, 5:
		goto iF
	case 3:
		goto iG
	case 8, 9:
		goto iH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 5
	L = K
j:
	m.G0 = fE + 16
	AJ = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+116)) = uint16(AJ)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 25837860
	if L == 0 {
		goto iI
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if -1 <= fF {
		goto iJ
	}
iK:
	AN = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+116)) = uint16(AN)
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 0
a2:
	AO = *(*int32)(unsafe.Add(a, uint32(jt)))
	m.StepsLeft = b - 1
	qv = Fn8593(m, AO, d+112)
	a = m.M
	b = m.StepsLeft
	if qv == 0 {
		goto iL
	}
	cp = qv
	fG = 0
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+4)))
	if qw&1 != 0 {
		goto iN
	}
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+116)))
	if qx&1 != 0 {
		goto ad
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	jy = base.I32_extend16_s(qw)
	if jy < 0 {
		goto iO
	}
	jz = jy >> 5
iP:
	AR = *(*int32)(unsafe.Add(a, uint32(d)+120))
	jA = base.I32_extend16_s(qx)
	if jA < 0 {
		goto iQ
	}
	qy = jA >> 5
iR:
	if jz != qy {
		goto ad
	}
	AS = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if jy&2 != 0 {
		goto iS
	}
	qz = AS
iT:
	AT = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if jA&2 != 0 {
		goto iU
	}
	qA = AT
iV:
	qB = jz << 1
	jB = 0
	if qB == jB {
		jF = jB
		goto a3
	}
	jC = qz
	jD = qA
	qC = qB
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if qD == qE {
		goto iX
	}
	jF = qD - qE
a3:
	if jF == 0 {
		fH = fG
		goto ae
	}
ad:
	qG = fG + 1
	AU = *(*int32)(unsafe.Add(a, uint32(jt)))
	m.StepsLeft = b - 1
	qH = Fn8593(m, AU, cp)
	a = m.M
	b = m.StepsLeft
	if qH != 0 {
		cp = qH
		fG = qG
		goto iM
	}
	fH = qG
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 25837860
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	if AV&4 == 0 {
		goto af
	}
	AW = *(*int32)(unsafe.Add(a, uint32(d)+128))
	qI = AW - 4
	AX = *(*int32)(unsafe.Add(a, uint32(qI)))
	qJ = AX - 1
	*(*int32)(unsafe.Add(a, uint32(qI))) = qJ
	if qJ != 0 {
		goto af
	}
	AY = *(*int32)(unsafe.Add(a, uint32(d)+128))
	qK = AY - 4
	if qK == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, qK)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	if r == 0 {
		goto ag
	}
	qL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if qL != 0 {
		goto iY
	}
iZ:
	jG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	qN = 0
	if base.B2i32(jG == qN)|base.B2i32(jG == 25542640) == qN {
		goto i0
	}
i1:
	fJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	qO = 0
	if base.B2i32(fJ == 25542640)|base.B2i32(fJ == qO)|base.B2i32(fJ == r+20) == qO {
		goto i2
	}
i3:
	qP = 0
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = qP
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = qP
	A0 = *(*int32)(unsafe.Add(a, uint32(r)+96))
	if base.B2i32(r == 25542640)|base.B2i32(A0 != 19700503) != 0 {
		goto ag
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if A1 != 19641227 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
ag:
	qQ = fH + qo + 2
	qR = a4 + 1
	if qR != co {
		a4 = qR
		qo = qQ
		goto iy
	}
	cq = co + dk
	dr = qQ
	goto Y
iz:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	r = ag
	goto o
a1:
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	r = ag
	goto o
i4:
	Aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qs = 12
	m.StepsLeft = b - 1
	Ar = Fn8892(m, Aq+20, jv, a4, dm+qs)
	a = m.M
	b = m.StepsLeft
	As = *(*int32)(unsafe.Add(a, uint32(f)+4))
	At = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	Au = *(*int32)(unsafe.Add(a, uint32(f+qs)))
	Av = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	Aw = Fn8846(m, As, Ar, At, a4, Au, Av, 0, ag, C)
	a = m.M
	b = m.StepsLeft
	r = Aw
	goto o
iA:
	if jw&52 != 0 {
		goto i4
	}
	if jw&768 == 0 {
		r = ag
		goto o
	}
	qq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Al = Fn8894(m, qq+20, jv, a4)
	a = m.M
	b = m.StepsLeft
	qr = 0
	Am = *(*int32)(unsafe.Add(a, uint32(f+12)))
	An = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	Ao = Fn8846(m, qq, Al, qr, a4, Am, An, qr, ag, C)
	a = m.M
	b = m.StepsLeft
	r = Ao
	goto o
iB:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	L = K
	goto j
iC:
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	L = K
	goto j
iE:
	*(*int32)(unsafe.Add(a, uint32(C))) = 17
	L = K
	goto j
iG:
	m.StepsLeft = b - 1
	AI = Fn8843(m, r, dn, K, fD, C)
	a = m.M
	b = m.StepsLeft
	L = AI
	goto j
iH:
	AF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	AG = Fn8894(m, AF+20, dn, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	AH = Fn8843(m, r, AG, K, fD, C)
	a = m.M
	b = m.StepsLeft
	L = AH
	goto j
iF:
	AC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	AD = Fn8892(m, AC+20, dn, K, fE+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	AE = Fn8843(m, r, AD, K, fD, C)
	a = m.M
	b = m.StepsLeft
	L = AE
	goto j
iD:
	AA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	AB = Fn8876(m, AA+20, dn, fD)
	a = m.M
	b = m.StepsLeft
	L = AB
	goto j
iI:
	AK = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+116)) = uint16(AK)
	goto a2
a4:
	if do <= 1023 {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = do
	qu = 65512
i6:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = L
	*(*uint16)(unsafe.Add(a, uint32(d)+116)) = uint16(qu)
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = do + 1
	goto a2
iJ:
	if fF == -1 {
		goto i7
	}
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(L+fF<<1))))
	if AM == 0 {
		do = fF
		goto a4
	}
	goto iK
i7:
	jx = 0
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = jx + 2
	AL = int32(*(*uint16)(unsafe.Add(a, uint32(jx+L))))
	if AL != 0 {
		jx = qt
		goto i8
	}
	do = (qt - 2) >> 1
	goto a4
i5:
	qu = do<<5 | 8
	goto i6
iL:
	fH = 0
	goto ae
iN:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	if AP&1 == 0 {
		goto ad
	}
	fH = fG
	goto ae
iO:
	jz = AQ
	goto iP
iQ:
	qy = AR
	goto iR
iS:
	qz = cp + 6
	goto iT
iU:
	qA = d + 118
	goto iV
iX:
	jE = 1
	qF = qC - jE
	if qF != 0 {
		jC = jC + jE
		jD = jD + jE
		qC = qF
		goto iW
	}
	jF = jB
	goto a3
iY:
	fI = qL
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(fI)+64))
	*(*int32)(unsafe.Add(a, uint32(fI)+64)) = AZ - 1
	qM = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if qM != 0 {
		fI = qM
		goto i9
	}
	goto iZ
i0:
	m.StepsLeft = b - 1
	Fn1062(m, jG)
	a = m.M
	b = m.StepsLeft
	goto i1
i2:
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
	goto i3
hS:
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	s = ah
	goto n
aZ:
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	s = ah
	goto n
ja:
	Ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qV = 12
	m.StepsLeft = b - 1
	Bb = Fn8892(m, Ba+20, jH, a5, dp+qV)
	a = m.M
	b = m.StepsLeft
	Bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Bd = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	Be = *(*int32)(unsafe.Add(a, uint32(f+qV)))
	Bf = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	Bg = Fn8846(m, Bc, Bb, Bd, a5, Be, Bf, 0, ah, D)
	a = m.M
	b = m.StepsLeft
	s = Bg
	goto n
hT:
	if jI&52 != 0 {
		goto ja
	}
	if jI&768 == 0 {
		s = ah
		goto n
	}
	qT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	A5 = Fn8894(m, qT+20, jH, a5)
	a = m.M
	b = m.StepsLeft
	qU = 0
	A6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	A7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	A8 = Fn8846(m, qT, A5, qU, a5, A6, A7, qU, ah, D)
	a = m.M
	b = m.StepsLeft
	s = A8
	goto n
hU:
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	goto i
hV:
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	goto i
hX:
	*(*int32)(unsafe.Add(a, uint32(D))) = 17
	goto i
hZ:
	m.StepsLeft = b - 1
	Bs = Fn8843(m, s, dq, a6, fK, D)
	a = m.M
	b = m.StepsLeft
	goto i
h0:
	Bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Bq = Fn8894(m, Bp+20, dq, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Br = Fn8843(m, s, Bq, a6, fK, D)
	a = m.M
	b = m.StepsLeft
	goto i
hY:
	Bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Bn = Fn8892(m, Bm+20, dq, a6, fL+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bo = Fn8843(m, s, Bn, a6, fK, D)
	a = m.M
	b = m.StepsLeft
	goto i
hW:
	Bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Bl = Fn8876(m, Bk+20, dq, fK)
	a = m.M
	b = m.StepsLeft
	goto i
h1:
	fM = qW
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(fM)+64))
	*(*int32)(unsafe.Add(a, uint32(fM)+64)) = Bt - 1
	qX = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	if qX != 0 {
		fM = qX
		goto jb
	}
	goto h2
h3:
	m.StepsLeft = b - 1
	Fn1062(m, jJ)
	a = m.M
	b = m.StepsLeft
	goto h4
h5:
	m.StepsLeft = b - 1
	Fn1062(m, fN)
	a = m.M
	b = m.StepsLeft
	goto h6
h7:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	o = aG
	goto u
h8:
	q3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	q4 = ar + 8
	m.StepsLeft = b - 1
	q5 = Fn8891(m, q3+20, jK, ar+4, q4)
	a = m.M
	b = m.StepsLeft
	if q5 == -1 {
		goto jc
	}
	BG = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	BH = *(*int32)(unsafe.Add(a, uint32(n+12)))
	BI = *(*int32)(unsafe.Add(a, uint32(n+16)))
	m.StepsLeft = b - 1
	BJ = Fn8846(m, q3, q5, BG, -1, BH, BI, 0, aG, aH)
	a = m.M
	b = m.StepsLeft
	o = BJ
	goto u
a5:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 2
	o = aG
	goto u
jc:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = q2
	By = int32(*(*uint8)(unsafe.Add(a, uint32(n)+92)))
	if By == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Bz = Fn8856(m, n, q4, ar+12, aH)
	a = m.M
	b = m.StepsLeft
	BA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 0 < BA {
		goto a5
	}
	BB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	BC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	BD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	BE = *(*int32)(unsafe.Add(a, uint32(n+16)))
	m.StepsLeft = b - 1
	BF = Fn8846(m, Bz, BB, BC, -1, BD, BE, 0, aG, aH)
	a = m.M
	b = m.StepsLeft
	o = BF
	goto u
h9:
	Y = d + 180
	ds = m.G0
	aI = ds + -64
	m.G0 = aI
	q6 = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if q6 != 0 {
		goto jd
	}
	rd = 0
je:
	m.G0 = aI - -64
	fY = rd
	dw = cq
	goto aa
jd:
	*(*int32)(unsafe.Add(a, uint32(aI)+60)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q6 != 5 {
		goto a6
	}
	BK = *(*int32)(unsafe.Add(a, uint32(fO)))
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(fO+4))))
	if BK^1197436517|(BL^66) != 0 {
		goto a6
	}
	q7 = 3
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = q7
	BM = 0
	*(*uint8)(unsafe.Add(a, uint32(fO)+3)) = uint8(BM)
	m.StepsLeft = b - 1
	BN = Fn8440(m, Y, 8578618, q7, ds+-4)
	a = m.M
	b = m.StepsLeft
ah:
	rd = 1
	goto je
a6:
	m.StepsLeft = b - 1
	Fn8639(m, ds+-60, fO, ds+-4)
	a = m.M
	b = m.StepsLeft
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if BO == 0 {
		goto a7
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q8 == 25542640 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1062(m, q8)
	a = m.M
	b = m.StepsLeft
a7:
	jL = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = jL
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+12)))
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(q9)
	fP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ra = ds + -51
	if fP != ra {
		goto jf
	}
	rb = d + 189
	*(*int32)(unsafe.Add(a, uint32(Y))) = rb
	if jL != 0 {
		goto jg
	}
jh:
	BQ = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = BQ
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+56)) = rc
	if base.B2i32(q9 == rc)|base.B2i32(fP == 25542640) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, fP)
	a = m.M
	b = m.StepsLeft
	goto ah
jf:
	*(*int32)(unsafe.Add(a, uint32(Y))) = fP
	BP = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = BP
	goto ah
jg:
	base.MemoryCopy(m, rb, ra, jL)
	goto jh
ia:
	a7 = 0
	jM = cq
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 0
	bu = d + 112
	BR = m.G0
	dt = BR - 16
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = ai
	if bu == ai {
		y = ai
		goto p
	}
	BS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 0 < BS {
		y = ai
		goto p
	}
	if o == 0 {
		goto jj
	}
	if a7 < 0 {
		goto a8
	}
	BT = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if BT <= a7 {
		goto a8
	}
	jN = *(*int32)(unsafe.Add(a, uint32(o)+88))
	rf = int32(uint32(jN) >> 28)
	if 14 < uint32(rf) {
		y = ai
		goto p
	}
	jO = int32(1) << (uint(rf) % 32)
	if jO&16579 == 0 {
		goto jk
	}
	m.StepsLeft = b - 1
	BY = Fn8839(m, ai, o, bu)
	a = m.M
	b = m.StepsLeft
	y = BY
p:
	m.G0 = dt + 16
	if y == 0 {
		du = jM
		goto ai
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(y)+108))
	rj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if rj != 0 {
		goto jl
	}
jm:
	jP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	rl = 0
	if base.B2i32(jP == rl)|base.B2i32(jP == 25542640) == rl {
		goto jn
	}
jo:
	fR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	rm = 0
	if base.B2i32(fR == 25542640)|base.B2i32(fR == rm)|base.B2i32(fR == y+20) == rm {
		goto jp
	}
jq:
	jQ = B6 + jM
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = rn
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = rn
	B8 = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if base.B2i32(y == 25542640)|base.B2i32(B8 != 19700503) != 0 {
		du = jQ
		goto ai
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if B9 != 19641227 {
		du = jQ
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	du = jQ
ai:
	ro = a7 + 1
	if ro != re {
		a7 = ro
		jM = du
		goto ji
	}
	fS = du
	goto ib
jj:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	y = ai
	goto p
a8:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 2
	y = ai
	goto p
jr:
	BZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ri = 12
	m.StepsLeft = b - 1
	B0 = Fn8892(m, BZ+20, jN, a7, dt+ri)
	a = m.M
	b = m.StepsLeft
	B1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B2 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	B3 = *(*int32)(unsafe.Add(a, uint32(o+ri)))
	B4 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	B5 = Fn8846(m, B1, B0, B2, a7, B3, B4, 0, ai, bu)
	a = m.M
	b = m.StepsLeft
	y = B5
	goto p
jk:
	if jO&52 != 0 {
		goto jr
	}
	if jO&768 == 0 {
		y = ai
		goto p
	}
	rg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	BU = Fn8894(m, rg+20, jN, a7)
	a = m.M
	b = m.StepsLeft
	rh = 0
	BV = *(*int32)(unsafe.Add(a, uint32(o+12)))
	BW = *(*int32)(unsafe.Add(a, uint32(o+16)))
	m.StepsLeft = b - 1
	BX = Fn8846(m, rg, BU, rh, a7, BV, BW, rh, ai, bu)
	a = m.M
	b = m.StepsLeft
	y = BX
	goto p
jl:
	fQ = rj
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	*(*int32)(unsafe.Add(a, uint32(fQ)+64)) = B7 - 1
	rk = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if rk != 0 {
		fQ = rk
		goto js
	}
	goto jm
jn:
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
	goto jo
jp:
	m.StepsLeft = b - 1
	Fn1062(m, fR)
	a = m.M
	b = m.StepsLeft
	goto jq
ic:
	*(*int32)(unsafe.Add(a, uint32(aJ)+60)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if rp != 5 {
		goto a9
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(fT)))
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(fT+4))))
	if Ca^1197436517|(Cb^66) != 0 {
		goto a9
	}
	rq = 3
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = rq
	Cc = 0
	*(*uint8)(unsafe.Add(a, uint32(fT)+3)) = uint8(Cc)
	m.StepsLeft = b - 1
	Cd = Fn8440(m, Z, 8578618, rq, dv+-4)
	a = m.M
	b = m.StepsLeft
aj:
	fV = 1
	goto id
a9:
	m.StepsLeft = b - 1
	Fn8639(m, dv+-60, fT, dv+-4)
	a = m.M
	b = m.StepsLeft
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if Ce == 0 {
		goto ba
	}
	rr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if rr == 25542640 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1062(m, rr)
	a = m.M
	b = m.StepsLeft
ba:
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = jR
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+12)))
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(rs)
	fU = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	rt = dv + -51
	if fU != rt {
		goto jt
	}
	ru = d + 189
	*(*int32)(unsafe.Add(a, uint32(Z))) = ru
	if jR != 0 {
		goto ju
	}
jv:
	Cg = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = Cg
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = rv
	if base.B2i32(rs == rv)|base.B2i32(fU == 25542640) != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
	goto aj
jt:
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	Cf = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = Cf
	goto aj
ju:
	base.MemoryCopy(m, ru, rt, jR)
	goto jv
ie:
	fW = rw
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(fW)+64))
	*(*int32)(unsafe.Add(a, uint32(fW)+64)) = Ch - 1
	rx = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	if rx != 0 {
		fW = rx
		goto jw
	}
	goto ig
ih:
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn1062(m, fX)
	a = m.M
	b = m.StepsLeft
	goto ik
il:
	fZ = rB
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	*(*int32)(unsafe.Add(a, uint32(fZ)+64)) = Ck - 1
	rC = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	if rC != 0 {
		fZ = rC
		goto jx
	}
	goto im
in:
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto io
ip:
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
	goto iq
ir:
	f1 = rG
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(f1)+64))
	*(*int32)(unsafe.Add(a, uint32(f1)+64)) = Cn - 1
	rH = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	if rH != 0 {
		f1 = rH
		goto jy
	}
	goto is
it:
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
	goto iu
iv:
	m.StepsLeft = b - 1
	Fn1062(m, f2)
	a = m.M
	b = m.StepsLeft
	goto iw
aI:
	if jV == 0 {
		jX = rN
		goto bb
	}
	m.StepsLeft = b - 1
	rP = Fn1061(m, jV)
	a = m.M
	b = m.StepsLeft
	if rP != 0 {
		jX = rP
		goto bb
	}
	if f3 != 25542640 {
		goto jz
	}
jA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	lb = l0
	lc = l1
	ld = l2
	le = l3
	lf = d
	lg = q
	lh = j
	li = aE
	lj = a3
	lk = br
	ll = cl
	lm = z
	ln = ck
	lo = cm
	lp = J
	goto aJ
bb:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = f4
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f4
	Cr = 4
	f5 = d + 176
	Cs = *(*int32)(unsafe.Add(a, uint32(f5)))
	if Cs <= f4 {
		goto jB
	}
jC:
	j3 = 0
bc:
	rS = 0
	Cv = 4
	f7 = d + 48
	Cw = *(*int32)(unsafe.Add(a, uint32(f7)))
	if Cw <= rS {
		goto jD
	}
jE:
	j9 = 0
bd:
	cr = l0
	cs = l1
	ct = l2
	a8 = l3
	e = d
	c = fB
	cu = q
	a9 = f3
	bv = jX + 28
	f9 = 0
	cv = j
	cw = aE
	ba = j9
	cx = a3
	bb = j3
	bc = jX
	ga = br
	cy = cl
	bw = d + 118
	cz = z
	aK = zE
	gb = br
	cA = ck
	cB = cm
	cC = J
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aj
	Cz = *(*int32)(unsafe.Add(a, uint32(e)+52))
	as = e + 108
	m.StepsLeft = b - 1
	p = Fn8848(m, aj, 8453086, Cz, aj, as)
	a = m.M
	b = m.StepsLeft
	rV = 25796259
	CA = m.G0
	at = CA - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = rV
	if as == aj {
		k = aj
		goto v
	}
	CB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 0 < CB {
		k = aj
		goto v
	}
	if p == 0 {
		goto jG
	}
	ka = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if base.B2i32(ka&-268435456 != 536870912)&base.B2i32(ka&-536870912 != 1073741824) == 0 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 17
	k = aj
v:
	m.G0 = at + 16
	if k == 0 {
		cH = f9
		dI = ga
		goto ak
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if rZ <= 0 {
		cH = f9
		dI = ga
		goto ak
	}
	gc = f9
	dx = ga
	bd = 0
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 0
	G = e + 108
	CO = m.G0
	dy = CO - 16
	m.G0 = dy
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = ak
	if G == ak {
		g = ak
		goto q
	}
	CP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < CP {
		g = ak
		goto q
	}
	if k == 0 {
		goto jJ
	}
	if bd < 0 {
		goto be
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if CQ <= bd {
		goto be
	}
	kb = *(*int32)(unsafe.Add(a, uint32(k)+88))
	r0 = int32(uint32(kb) >> 28)
	if 14 < uint32(r0) {
		g = ak
		goto q
	}
	kc = int32(1) << (uint(r0) % 32)
	if kc&16579 == 0 {
		goto jK
	}
	m.StepsLeft = b - 1
	CV = Fn8839(m, ak, k, G)
	a = m.M
	b = m.StepsLeft
	g = CV
q:
	m.G0 = dy + 16
	N = 0
	gd = e + 44
	C3 = m.G0
	ge = C3 - 16
	m.G0 = ge
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = N
	if G == N {
		I = N
		goto k
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 < C4 {
		I = N
		goto k
	}
	if g == 0 {
		goto jL
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if C5 <= N {
		goto jM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(dz) >> 28) {
	case 0, 6:
		goto jN
	case 1, 7, 14:
		goto jO
	case 2, 4, 5:
		goto jP
	case 3:
		goto jQ
	case 8, 9:
		goto jR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 5
	I = N
k:
	m.G0 = ge + 16
	if g != 0 {
		goto jS
	}
	P = 0
jT:
	if gb != 0 {
		goto jU
	}
jV:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = P
	m.StepsLeft = b - 1
	Fn8594(m, e+112, bb, e+24, e+20, 3, e+176)
	a = m.M
	b = m.StepsLeft
	r4 = gc << 4
	gf = bc + r4
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = r5
	dA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(gf)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(gf))) = P
	kd = gc + 1
	if aK == r5 {
		bz = kd
		goto D
	}
	Dh = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(Dh)
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 25837860
	if I == 0 {
		goto jW
	}
	if -1 <= dA {
		goto jX
	}
jY:
	Dl = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(Dl)
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 0
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	Dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	r8 = Fn8593(m, Dm, e+112)
	a = m.M
	b = m.StepsLeft
	if r8 == 0 {
		by = kd
		goto al
	}
	cD = r4 + bv
	aL = r8
	gg = kd
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+4)))
	bx = base.I32_extend16_s(r9)
	if r9&1 != 0 {
		goto j0
	}
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	if sa&1 != 0 {
		goto am
	}
	Do = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if bx < 0 {
		goto j1
	}
	kf = bx >> 5
j2:
	Dp = *(*int32)(unsafe.Add(a, uint32(e)+120))
	kg = base.I32_extend16_s(sa)
	if kg < 0 {
		goto j3
	}
	sb = kg >> 5
j4:
	if kf != sb {
		goto am
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if bx&2 != 0 {
		goto j5
	}
	sc = Dq
j6:
	Dr = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if kg&2 != 0 {
		goto j7
	}
	sd = Dr
j8:
	se = kf << 1
	kh = 0
	if se == kh {
		kl = kh
		goto bg
	}
	ki = sc
	kj = sd
	sf = se
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if sg == sh {
		goto ka
	}
	kl = sg - sh
bg:
	if kl == 0 {
		by = gg
		goto al
	}
am:
	if bx&17 != 0 {
		km = 0
		goto bh
	}
	if bx&2 != 0 {
		km = aL + 6
		goto bh
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	km = Ds
bh:
	Dt = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	sj = 0
	*(*int32)(unsafe.Add(a, uint32(cD))) = sj
	*(*int32)(unsafe.Add(a, uint32(cD-8))) = km
	*(*int32)(unsafe.Add(a, uint32(cD-12))) = P
	if bx < sj {
		goto kb
	}
	sk = bx >> 5
kc:
	*(*int32)(unsafe.Add(a, uint32(cD-4))) = sk
	sl = gg + 1
	Du = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	sm = Fn8593(m, Du, aL)
	a = m.M
	b = m.StepsLeft
	if sm != 0 {
		cD = cD + 16
		aL = sm
		gg = sl
		goto jZ
	}
	by = sl
al:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 25837860
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+116)))
	if Dv&4 == 0 {
		bz = by
		goto D
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(e)+128))
	sn = Dw - 4
	Dx = *(*int32)(unsafe.Add(a, uint32(sn)))
	so = Dx - 1
	*(*int32)(unsafe.Add(a, uint32(sn))) = so
	if so != 0 {
		bz = by
		goto D
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(e)+128))
	sp = Dy - 4
	if sp == 25542640 {
		bz = by
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, sp)
	a = m.M
	b = m.StepsLeft
	bz = by
D:
	bA = 1
	gh = e + 44
	aM = e + 108
	be = 0
	Dz = m.G0
	gi = Dz - 16
	m.G0 = gi
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = be
	if aM == be {
		w = be
		goto l
	}
	DA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 0 < DA {
		w = be
		goto l
	}
	if g == 0 {
		goto kd
	}
	DB = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if DB <= bA {
		goto ke
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(dC) >> 28) {
	case 0, 6:
		goto kf
	case 1, 7, 14:
		goto kg
	case 2, 4, 5:
		goto kh
	case 3:
		goto ki
	case 8, 9:
		goto kj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 5
	w = be
l:
	m.G0 = gi + 16
	au = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 0
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if DL != 0 {
		goto kk
	}
	s3 = bA
kl:
	kz = 0
	if base.B2i32(w == kz)|base.B2i32(au < -1) != 0 {
		Q = kz
		goto bi
	}
	s4 = 0
	if au == -1 {
		goto km
	}
	s6 = au
kn:
	m.StepsLeft = b - 1
	D8 = Fn8900(m, s3, s4, s4, w, s6, e+112)
	a = m.M
	b = m.StepsLeft
	Q = D8
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 0
	if au < Q {
		goto ko
	}
	s7 = au
kp:
	s8 = s7 << 1
	if s8 == 0 {
		goto kq
	}
	m.StepsLeft = b - 1
	s9 = Fn1061(m, s8)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		to = dx
		goto bj
	}
	R = s9
kr:
	bB = e + 112
	D9 = m.G0
	cE = D9 - 608
	m.G0 = cE
	if c != 0 {
		dE = c
		goto E
	}
	ta = *(*int32)(unsafe.Add(a, _consts[12]))
	if ta == 0 {
		goto ks
	}
	gj = ta
kt:
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+4)))
	switch Eb {
	case 0:
		dE = 8637602
		goto E
	case 1:
		goto ku
	case 2:
		goto kv
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jz:
	m.StepsLeft = b - 1
	Fn1062(m, f3)
	a = m.M
	b = m.StepsLeft
	goto jA
jB:
	m.StepsLeft = b - 1
	E = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto kw
	}
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(E)+48)) = uint8(Cr)
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = 1056964608
	jY = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = jY
	jZ = jY * 12
	if jZ == 0 {
		goto kx
	}
	m.StepsLeft = b - 1
	j0 = Fn1061(m, jZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = j0
	if j0 == 0 {
		goto ky
	}
	j1 = j0
kz:
	f6 = j1
kA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(f6))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(f6+8))) = 0
	rR = f6 + 12
	if uint32(rR) < uint32(jZ+j1) {
		f6 = rR
		goto kA
	}
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = j2
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = j2
	Ct = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+49)) = uint8(Ct)
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(jY), float32(0.5)))
	Cu = *(*int32)(unsafe.Add(a, uint32(f5)))
	if j2 < Cu {
		goto bk
	}
	j3 = E
	goto bc
kw:
	*(*int32)(unsafe.Add(a, uint32(f5))) = 7
	j3 = 0
	goto bc
bk:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto jC
ky:
	*(*int32)(unsafe.Add(a, uint32(f5))) = 7
	goto bk
kx:
	rQ = 25542640
	*(*int32)(unsafe.Add(a, uint32(E))) = rQ
	j1 = rQ
	goto kz
jD:
	m.StepsLeft = b - 1
	F = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto kB
	}
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = rS
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(F)+48)) = uint8(Cv)
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = 1056964608
	j4 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = j4
	j5 = j4 * 12
	if j5 == 0 {
		goto kC
	}
	m.StepsLeft = b - 1
	j6 = Fn1061(m, j5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F))) = j6
	if j6 == 0 {
		goto kD
	}
	j7 = j6
kE:
	f8 = j7
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(f8))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(f8+8))) = 0
	rU = f8 + 12
	if uint32(rU) < uint32(j5+j7) {
		f8 = rU
		goto kF
	}
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = j8
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = j8
	Cx = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+49)) = uint8(Cx)
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(j4), float32(0.5)))
	Cy = *(*int32)(unsafe.Add(a, uint32(f7)))
	if j8 < Cy {
		goto bl
	}
	j9 = F
	goto bd
kB:
	*(*int32)(unsafe.Add(a, uint32(f7))) = 7
	j9 = 0
	goto bd
bl:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto jE
kD:
	*(*int32)(unsafe.Add(a, uint32(f7))) = 7
	goto bl
kC:
	rT = 25542640
	*(*int32)(unsafe.Add(a, uint32(F))) = rT
	j7 = rT
	goto kE
kG:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if bP != 0 {
		goto kH
	}
kI:
	if bR == 0 {
		cM = bJ
		cN = bK
		cO = bL
		bh = aS
		bi = aT
		h = bM
		aW = k7
		bX = k8
		cP = bN
		cQ = bO
		cR = bQ
		aX = k9
		bY = la
		cS = bS
		cT = bT
		cU = bU
		cV = bV
		cW = bW
		goto aK
	}
	m.StepsLeft = b - 1
	Fn8591(m, bR)
	a = m.M
	b = m.StepsLeft
	cM = bJ
	cN = bK
	cO = bL
	bh = aS
	bi = aT
	h = bM
	aW = k7
	bX = k8
	cP = bN
	cQ = bO
	cR = bQ
	aX = k9
	bY = la
	cS = bS
	cT = bT
	cU = bU
	cV = bV
	cW = bW
	goto aK
bn:
	if 0 < aV {
		goto kJ
	}
kK:
	if ax != 25542640 {
		goto kL
	}
kM:
	if 0 < aU {
		goto kN
	}
kO:
	if ay != 25542640 {
		goto kP
	}
kQ:
	gM = 0
	k7 = gM
	k8 = gM
	k9 = gM
	la = gM
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(aS))) = vb
	goto bn
bp:
	F5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 0 < F5 {
		goto bn
	}
	k7 = ax
	k8 = aU
	k9 = ay
	la = aV
	goto bm
kR:
	m.StepsLeft = b - 1
	Fn1003(m, ax, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1003(m, ay, aU)
	a = m.M
	b = m.StepsLeft
	u9 = *(*int32)(unsafe.Add(a, uint32(aT)+176))
	if 0 < u9 {
		vb = u9
		goto bo
	}
	va = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if 0 < va {
		vb = va
		goto bo
	}
	goto bp
y:
	if k == 0 {
		goto an
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uZ != 0 {
		goto kS
	}
kT:
	k5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u1 = 0
	if base.B2i32(k5 == u1)|base.B2i32(k5 == 25542640) == u1 {
		goto kU
	}
kV:
	gH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u2 = 0
	if base.B2i32(gH == 25542640)|base.B2i32(gH == u2)|base.B2i32(gH == k+20) == u2 {
		goto kW
	}
kX:
	u3 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = u3
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u3
	F0 = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if base.B2i32(k == 25542640)|base.B2i32(F0 != 19700503) != 0 {
		goto an
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if F1 != 19641227 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
an:
	if p == 0 {
		goto ao
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if u4 != 0 {
		goto kY
	}
kZ:
	k6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	u6 = 0
	if base.B2i32(k6 == u6)|base.B2i32(k6 == 25542640) == u6 {
		goto k0
	}
k1:
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	u7 = 0
	if base.B2i32(gJ == 25542640)|base.B2i32(gJ == u7)|base.B2i32(gJ == p+20) == u7 {
		goto k2
	}
k3:
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = u8
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = u8
	F3 = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(F3 != 19700503) != 0 {
		goto ao
	}
	F4 = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if F4 != 19641227 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
ao:
	if cL != 0 {
		goto k4
	}
	cr = bJ
	cs = bK
	ct = bL
	a8 = aS
	e = aT
	c = dR
	cu = bM
	a9 = ax
	bv = dS
	f9 = aU
	cv = bN
	cw = bO
	ba = bP
	cx = bQ
	bb = bR
	bc = ay
	ga = aV
	cy = bS
	bw = dT
	cz = bT
	aK = dU
	gb = gb + 1
	cA = bU
	cB = bV
	cC = bW
	goto jF
ak:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aN
	tv = 25796272
	aO = e + 44
	Et = m.G0
	av = Et - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = tv
	if aO == aN {
		l = aN
		goto w
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 0 < Eu {
		l = aN
		goto w
	}
	if p == 0 {
		goto k5
	}
	kG = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if base.B2i32(kG&-268435456 != 536870912)&base.B2i32(kG&-536870912 != 1073741824) == 0 {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 17
	l = aN
w:
	m.G0 = av + 16
	if l == 0 {
		k2 = dI
		goto ap
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if tz <= 0 {
		k2 = dI
		goto ap
	}
	bf = 0
	dJ = dI
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	bD = e + 44
	EH = m.G0
	dK = EH - 16
	m.G0 = dK
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = aa
	if bD == aa {
		i = aa
		goto r
	}
	EI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 0 < EI {
		i = aa
		goto r
	}
	if l == 0 {
		goto k8
	}
	if bf < 0 {
		goto bq
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if EJ <= bf {
		goto bq
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l)+88))
	tA = int32(uint32(kH) >> 28)
	if 14 < uint32(tA) {
		i = aa
		goto r
	}
	kI = int32(1) << (uint(tA) % 32)
	if kI&16579 == 0 {
		goto k9
	}
	m.StepsLeft = b - 1
	EO = Fn8839(m, aa, l, bD)
	a = m.M
	b = m.StepsLeft
	i = EO
r:
	m.G0 = dK + 16
	if i != 0 {
		goto la
	}
	bE = aa
lb:
	if gb != 0 {
		goto lc
	}
ld:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = bE
	m.StepsLeft = b - 1
	Fn8594(m, e+112, ba, e+12, e+8, 3, e+48)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto le
	}
	tE = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if tE <= 0 {
		goto lf
	}
	aP = 0
	gs = dJ
lg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = e + 180
	aQ = e + 44
	bg = 0
	EY = m.G0
	gu = EY - 16
	m.G0 = gu
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = bg
	if aQ == bg {
		x = bg
		goto m
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 0 < EZ {
		x = bg
		goto m
	}
	if i == 0 {
		goto lh
	}
	if aP < 0 {
		goto br
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if E0 <= aP {
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+88))
	switch int32(uint32(dL) >> 28) {
	case 0, 6:
		goto li
	case 1, 7, 14:
		goto lj
	case 2, 4, 5:
		goto lk
	case 3:
		goto ll
	case 8, 9:
		goto lm
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 5
	x = bg
m:
	m.G0 = gu + 16
	aw = *(*int32)(unsafe.Add(a, uint32(e)+180))
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = tF
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Fa == tF {
		goto ln
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dM == 122 {
		u = 1
		goto c
	}
	if dM == 101 {
		goto lo
	}
	if 97 <= base.I32_extend8_s(dM) {
		goto lp
	}
	switch dM - 65 {
	case 0:
		goto lq
	default:
	case 4:
		goto lr
	case 7:
		goto ls
	case 11:
		goto lt
	case 13:
		goto lu
	case 19:
		goto lv
	}
a:
	u = 1
c:
	Fv = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if 0 < Fv {
		S = 0
		goto bs
	}
	uj = u
lw:
	kV = 0
	if base.B2i32(x == kV)|base.B2i32(aw < -1) != 0 {
		S = kV
		goto bs
	}
	uk = 0
	if aw == -1 {
		goto lx
	}
	um = aw
ly:
	m.StepsLeft = b - 1
	Fx = Fn8900(m, uj, uk, uk, x, um, e+112)
	a = m.M
	b = m.StepsLeft
	S = Fx
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 0
	if aw < S {
		goto lz
	}
	un = aw
lA:
	uo = un << 1
	if uo == 0 {
		goto lB
	}
	m.StepsLeft = b - 1
	up = Fn1061(m, uo)
	a = m.M
	b = m.StepsLeft
	if up == 0 {
		goto lC
	}
	T = up
lD:
	bF = e + 112
	Fy = m.G0
	cI = Fy - 608
	m.G0 = cI
	if c != 0 {
		dN = c
		goto F
	}
	uq = *(*int32)(unsafe.Add(a, _consts[12]))
	if uq == 0 {
		goto lE
	}
	gv = uq
lF:
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+4)))
	switch FA {
	case 0:
		dN = 8637602
		goto F
	case 1:
		goto lG
	case 2:
		goto lH
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jG:
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	k = aj
	goto v
jH:
	rW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rX = at + 8
	m.StepsLeft = b - 1
	rY = Fn8891(m, rW+20, ka, at+4, rX)
	a = m.M
	b = m.StepsLeft
	if rY == -1 {
		goto lI
	}
	CK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	CL = *(*int32)(unsafe.Add(a, uint32(p+12)))
	CM = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	CN = Fn8846(m, rW, rY, CK, -1, CL, CM, 0, aj, as)
	a = m.M
	b = m.StepsLeft
	k = CN
	goto v
bt:
	*(*int32)(unsafe.Add(a, uint32(as))) = 2
	k = aj
	goto v
lI:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = rV
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+92)))
	if CC == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	CD = Fn8856(m, p, rX, at+12, as)
	a = m.M
	b = m.StepsLeft
	CE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 0 < CE {
		goto bt
	}
	CF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	CG = *(*int32)(unsafe.Add(a, uint32(at)+8))
	CH = *(*int32)(unsafe.Add(a, uint32(p+12)))
	CI = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	CJ = Fn8846(m, CD, CF, CG, -1, CH, CI, 0, aj, as)
	a = m.M
	b = m.StepsLeft
	k = CJ
	goto v
lJ:
	cH = dG
	dI = dH
	goto ak
jJ:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	g = ak
	goto q
be:
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
	g = ak
	goto q
lK:
	CW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r3 = 12
	m.StepsLeft = b - 1
	CX = Fn8892(m, CW+20, kb, bd, dy+r3)
	a = m.M
	b = m.StepsLeft
	CY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	C0 = *(*int32)(unsafe.Add(a, uint32(k+r3)))
	C1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	C2 = Fn8846(m, CY, CX, CZ, bd, C0, C1, 0, ak, G)
	a = m.M
	b = m.StepsLeft
	g = C2
	goto q
jK:
	if kc&52 != 0 {
		goto lK
	}
	if kc&768 == 0 {
		g = ak
		goto q
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	CR = Fn8894(m, r1+20, kb, bd)
	a = m.M
	b = m.StepsLeft
	r2 = 0
	CS = *(*int32)(unsafe.Add(a, uint32(k+12)))
	CT = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	CU = Fn8846(m, r1, CR, r2, bd, CS, CT, r2, ak, G)
	a = m.M
	b = m.StepsLeft
	g = CU
	goto q
jL:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	I = N
	goto k
jM:
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
	I = N
	goto k
jO:
	*(*int32)(unsafe.Add(a, uint32(G))) = 17
	I = N
	goto k
jQ:
	m.StepsLeft = b - 1
	De = Fn8843(m, g, dz, N, gd, G)
	a = m.M
	b = m.StepsLeft
	I = De
	goto k
jR:
	Db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Dc = Fn8894(m, Db+20, dz, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Dd = Fn8843(m, g, Dc, N, gd, G)
	a = m.M
	b = m.StepsLeft
	I = Dd
	goto k
jP:
	C8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	C9 = Fn8892(m, C8+20, dz, N, ge+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Da = Fn8843(m, g, C9, N, gd, G)
	a = m.M
	b = m.StepsLeft
	I = Da
	goto k
jN:
	C6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	C7 = Fn8876(m, C6+20, dz, gd)
	a = m.M
	b = m.StepsLeft
	I = C7
	goto k
jS:
	Df = *(*int32)(unsafe.Add(a, uint32(g)))
	P = Df
	goto jT
aq:
	if g == 0 {
		goto ar
	}
	tp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if tp != 0 {
		goto lL
	}
lM:
	kF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	tr = 0
	if base.B2i32(kF == tr)|base.B2i32(kF == 25542640) == tr {
		goto lN
	}
lO:
	gr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ts = 0
	if base.B2i32(gr == 25542640)|base.B2i32(gr == ts)|base.B2i32(gr == g+20) == ts {
		goto lP
	}
lQ:
	tt = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = tt
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = tt
	Er = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(Er != 19700503) != 0 {
		goto ar
	}
	Es = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if Es != 19641227 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
ar:
	switch gp {
	case 0, 7:
		goto lR
	default:
		bJ = cr
		bK = cs
		bL = ct
		aS = a8
		aT = e
		dR = c
		cL = gp
		bM = cu
		ax = a9
		dS = bv
		aU = dG
		bN = cv
		bO = cw
		bP = ba
		bQ = cx
		bR = bb
		ay = bc
		aV = dH
		bS = cy
		dT = bw
		bT = cz
		dU = aK
		bU = cA
		bV = cB
		bW = cC
		goto y
	}
jU:
	m.StepsLeft = b - 1
	Dg = Fn8593(m, bb, P)
	a = m.M
	b = m.StepsLeft
	if Dg != 0 {
		gp = 7
		dG = gc
		dH = dx
		goto aq
	}
	goto jV
jW:
	Di = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(Di)
	goto bf
bu:
	if dB <= 1023 {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = dB
	r7 = 65512
lT:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = I
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(r7)
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = dB + 1
	goto bf
jX:
	if dA == -1 {
		goto lU
	}
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(I+dA<<1))))
	if Dk == 0 {
		dB = dA
		goto bu
	}
	goto jY
lU:
	ke = 0
lV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = ke + 2
	Dj = int32(*(*uint16)(unsafe.Add(a, uint32(ke+I))))
	if Dj != 0 {
		ke = r6
		goto lV
	}
	dB = (r6 - 2) >> 1
	goto bu
lS:
	r7 = dB<<5 | 8
	goto lT
j0:
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+116)))
	if Dn&1 == 0 {
		goto am
	}
	by = gg
	goto al
j1:
	kf = Do
	goto j2
j3:
	sb = Dp
	goto j4
j5:
	sc = aL + 6
	goto j6
j7:
	sd = bw
	goto j8
ka:
	kk = 1
	si = sf - kk
	if si != 0 {
		ki = ki + kk
		kj = kj + kk
		sf = si
		goto j9
	}
	kl = kh
	goto bg
kb:
	sk = Dt
	goto kc
kd:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 1
	w = be
	goto l
ke:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 2
	w = be
	goto l
kg:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 17
	w = be
	goto l
ki:
	m.StepsLeft = b - 1
	DK = Fn8843(m, g, dC, bA, gh, aM)
	a = m.M
	b = m.StepsLeft
	w = DK
	goto l
kj:
	DH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	DI = Fn8894(m, DH+20, dC, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	DJ = Fn8843(m, g, DI, bA, gh, aM)
	a = m.M
	b = m.StepsLeft
	w = DJ
	goto l
kh:
	DE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	DF = Fn8892(m, DE+20, dC, bA, gi+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	DG = Fn8843(m, g, DF, bA, gh, aM)
	a = m.M
	b = m.StepsLeft
	w = DG
	goto l
kf:
	DC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	DD = Fn8876(m, DC+20, dC, gh)
	a = m.M
	b = m.StepsLeft
	w = DD
	goto l
kk:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dD == 122 {
		t = 1
		goto d
	}
	if dD == 101 {
		goto lW
	}
	if 97 <= base.I32_extend8_s(dD) {
		goto lX
	}
	switch dD - 65 {
	case 0:
		goto lY
	default:
	case 4:
		goto lZ
	case 7:
		goto l0
	case 11:
		goto l1
	case 13:
		goto l2
	case 19:
		goto l3
	}
b:
	t = 1
d:
	D6 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if 0 < D6 {
		Q = 0
		goto bi
	}
	s3 = t
	goto kl
lW:
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DM&223 != 76 {
		goto b
	}
	sq = 4
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sr&223 == 76 {
		goto l4
	}
	ss = sr
l5:
	kn = ss & 255
	if base.B2i32(kn == 0)|base.B2i32(kn == 45) != 0 {
		t = sq
		goto d
	}
	if kn != 95 {
		goto b
	}
	t = sq
	goto d
l4:
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ss = DN
	goto l5
lX:
	switch dD - 97 {
	case 0:
		goto l6
	default:
		goto b
	case 7:
	case 11:
		goto l7
	case 13:
		goto l8
	case 19:
		goto l9
	}
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DU&223 != 89 {
		goto b
	}
	sH = 6
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sI&223 == 69 {
		goto ma
	}
	sJ = sI
mb:
	ks = sJ & 255
	if base.B2i32(ks == 0)|base.B2i32(ks == 45) != 0 {
		t = sH
		goto d
	}
	if ks != 95 {
		goto b
	}
	t = sH
	goto d
l8:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DS&223 != 76 {
		goto b
	}
	sE = 5
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sF&223 == 68 {
		goto mc
	}
	sG = sF
md:
	kr = sG & 255
	if base.B2i32(kr == 0)|base.B2i32(kr == 45) != 0 {
		t = sE
		goto d
	}
	if kr != 95 {
		goto b
	}
	t = sE
	goto d
l7:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if sA&223 != 73 {
		goto me
	}
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	sB = DR
	sC = c + 3
mf:
	if sB&223 != 84 {
		goto b
	}
	sD = 3
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(sC))))
	if base.B2i32(kq == 0)|base.B2i32(kq == 45) != 0 {
		t = sD
		goto d
	}
	if kq != 95 {
		goto b
	}
	t = sD
	goto d
l6:
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DP&223 != 90 {
		goto b
	}
	sx = 2
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sy&223 == 69 {
		goto mg
	}
	sz = sy
mh:
	kp = sz & 255
	if base.B2i32(kp == 0)|base.B2i32(kp == 45) != 0 {
		t = sx
		goto d
	}
	if kp != 95 {
		goto b
	}
	t = sx
	goto d
l9:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if st&223 != 85 {
		goto mi
	}
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	su = DO
	sv = c + 3
mj:
	if su&223 != 82 {
		goto b
	}
	sw = 2
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(sv))))
	if base.B2i32(ko == 0)|base.B2i32(ko == 45) != 0 {
		t = sw
		goto d
	}
	if ko != 95 {
		goto b
	}
	t = sw
	goto d
mi:
	su = st
	sv = c + 2
	goto mj
mg:
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	sz = DQ
	goto mh
me:
	sB = sA
	sC = c + 2
	goto mf
mc:
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	sG = DT
	goto md
ma:
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	sJ = DV
	goto mb
l0:
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D4&223 != 89 {
		goto b
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if s1&223 == 69 {
		goto mk
	}
	s2 = s1
ml:
	ky = s2 & 255
	if base.B2i32(ky == 0)|base.B2i32(ky == 45)|base.B2i32(ky == 95) != 0 {
		t = 6
		goto d
	}
	goto b
l2:
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D2&223 != 76 {
		goto b
	}
	sY = 5
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sZ&223 == 68 {
		goto mm
	}
	s0 = sZ
mn:
	kx = s0 & 255
	if base.B2i32(kx == 0)|base.B2i32(kx == 45) != 0 {
		t = sY
		goto d
	}
	if kx != 95 {
		goto b
	}
	t = sY
	goto d
lZ:
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D0&223 != 76 {
		goto b
	}
	sV = 4
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sW&223 == 76 {
		goto mo
	}
	sX = sW
mp:
	kw = sX & 255
	if base.B2i32(kw == 0)|base.B2i32(kw == 45) != 0 {
		t = sV
		goto d
	}
	if kw != 95 {
		goto b
	}
	t = sV
	goto d
l1:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if sR&223 != 73 {
		goto mq
	}
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	sS = DZ
	sT = c + 3
mr:
	if sS&223 != 84 {
		goto b
	}
	sU = 3
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(sT))))
	if base.B2i32(kv == 0)|base.B2i32(kv == 45) != 0 {
		t = sU
		goto d
	}
	if kv != 95 {
		goto b
	}
	t = sU
	goto d
lY:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DX&223 != 90 {
		goto b
	}
	sO = 2
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if sP&223 == 69 {
		goto ms
	}
	sQ = sP
mt:
	ku = sQ & 255
	if base.B2i32(ku == 0)|base.B2i32(ku == 45) != 0 {
		t = sO
		goto d
	}
	if ku != 95 {
		goto b
	}
	t = sO
	goto d
l3:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if sK&223 != 85 {
		goto mu
	}
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	sL = DW
	sM = c + 3
mv:
	if sL&223 != 82 {
		goto b
	}
	sN = 2
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(sM))))
	if base.B2i32(kt == 0)|base.B2i32(kt == 45) != 0 {
		t = sN
		goto d
	}
	if kt != 95 {
		goto b
	}
	t = sN
	goto d
mu:
	sL = sK
	sM = c + 2
	goto mv
ms:
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	sQ = DY
	goto mt
mq:
	sS = sR
	sT = c + 2
	goto mr
mo:
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	sX = D1
	goto mp
mm:
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	s0 = D3
	goto mn
mk:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	s2 = D5
	goto ml
km:
	kA = kz
mw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = kA + 2
	D7 = int32(*(*uint16)(unsafe.Add(a, uint32(kA+w))))
	if D7 != 0 {
		kA = s5
		goto mw
	}
	s6 = (s5 - 2) >> 1
	goto kn
bj:
	*(*int32)(unsafe.Add(a, uint32(a8))) = 7
	gp = 10
	dG = bz
	dH = to
	goto aq
ko:
	s7 = Q
	goto kp
kq:
	R = 25542640
	goto kr
mx:
	El = *(*int32)(unsafe.Add(a, uint32(e)+112))
	tk = 0
	if base.B2i32(El <= tk)|base.B2i32(au <= tk) != 0 {
		goto bv
	}
	tl = au << 1
	if tl == 0 {
		goto bv
	}
	base.MemoryCopy(m, R, w, tl)
bv:
	gn = a9 + dx<<4
	tm = 1
	*(*int32)(unsafe.Add(a, uint32(gn)+12)) = tm
	Em = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = Em
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(gn))) = P
	tn = dx + tm
	m.StepsLeft = b - 1
	dF = Fn1061(m, 6)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		to = tn
		goto bj
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(dF))) = uint16(En)
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	*(*uint16)(unsafe.Add(a, uint32(dF)+2)) = uint16(Eo)
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	kE = bc + bz<<4
	*(*int64)(unsafe.Add(a, uint32(kE)+8)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(kE)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(kE))) = P
	*(*uint16)(unsafe.Add(a, uint32(dF)+4)) = uint16(Ep)
	gp = 0
	dG = bz + 1
	dH = tn
	goto aq
E:
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if Ed != 0 {
		goto my
	}
	kB = 1
mz:
	Ef = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 0 < Ef {
		goto G
	}
	gk = 0
	if base.B2i32(w == gk)|base.B2i32(R == gk)&base.B2i32(Q != gk)|base.B2i32(au < -1)|base.B2i32(Q < gk) != 0 {
		gm = 1
		goto as
	}
	if au == -1 {
		goto mA
	}
	gl = au
mB:
	kD = 0
	te = 1
	tf = Q << (uint(te) % 32)
	if base.B2i32(R == kD)|base.B2i32(base.B2i32(uint32(w) < uint32(R+tf))&base.B2i32(uint32(R) <= uint32(w)) == kD)&(base.B2i32(uint32(R) < uint32(w))|base.B2i32(uint32(w+gl<<(uint(te)%32)) <= uint32(R))) == kD {
		goto mC
	}
	m.StepsLeft = b - 1
	Eh = Fn8900(m, kB, R, Q, w, gl, bB)
	a = m.M
	b = m.StepsLeft
	bC = Eh
at:
	if bC < 0 {
		goto G
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 0 < Ej {
		goto G
	}
	if uint32(bC) < uint32(Q) {
		goto mD
	}
	if Q == bC {
		goto mE
	}
	tj = 15
mF:
	gm = tj
as:
	*(*int32)(unsafe.Add(a, uint32(bB))) = gm
G:
	m.G0 = cE + 608
	goto mx
ks:
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	m.StepsLeft = b - 1
	Ea = Fn8475(m, cE)
	a = m.M
	b = m.StepsLeft
	gj = Ea
	goto kt
ku:
	dE = gj + 19
	goto E
kv:
	Ec = *(*int32)(unsafe.Add(a, uint32(gj)+28))
	tb = *(*int32)(unsafe.Add(a, uint32(Ec)+4))
	if tb != 0 {
		goto mG
	}
	tc = 8637602
mH:
	dE = tc
	goto E
mG:
	tc = tb
	goto mH
my:
	m.StepsLeft = b - 1
	Ee = Fn8551(m, dE)
	a = m.M
	b = m.StepsLeft
	kB = Ee
	goto mz
mA:
	kC = 0
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = kC + 2
	Eg = int32(*(*uint16)(unsafe.Add(a, uint32(w+kC))))
	if Eg != 0 {
		kC = td
		goto mI
	}
	gl = (td - 2) >> 1
	goto mB
bw:
	m.StepsLeft = b - 1
	cG = Fn8900(m, kB, cF, Q, w, gl, bB)
	a = m.M
	b = m.StepsLeft
	if R == cF {
		bC = cG
		goto at
	}
	if base.B2i32(Q < cG)|base.B2i32(cG <= 0) != 0 {
		goto au
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 0 < Ei {
		goto au
	}
	th = cG << 1
	if th == 0 {
		goto au
	}
	base.MemoryCopy(m, R, cF, th)
au:
	if cF == cE {
		bC = cG
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	bC = cG
	goto at
mC:
	if uint32(Q) < 301 {
		cF = cE
		goto bw
	}
	m.StepsLeft = b - 1
	tg = Fn1061(m, tf)
	a = m.M
	b = m.StepsLeft
	if tg != 0 {
		cF = tg
		goto bw
	}
	gm = 7
	goto as
mD:
	ti = 0
	*(*uint16)(unsafe.Add(a, uint32(R+bC<<1))) = uint16(ti)
	Ek = *(*int32)(unsafe.Add(a, uint32(bB)))
	if Ek == -124 {
		gm = ti
		goto as
	}
	goto G
mE:
	tj = -124
	goto mF
lL:
	gq = tp
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(gq)+64))
	*(*int32)(unsafe.Add(a, uint32(gq)+64)) = Eq - 1
	tq = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	if tq != 0 {
		gq = tq
		goto mJ
	}
	goto lM
lN:
	m.StepsLeft = b - 1
	Fn1062(m, kF)
	a = m.M
	b = m.StepsLeft
	goto lO
lP:
	m.StepsLeft = b - 1
	Fn1062(m, gr)
	a = m.M
	b = m.StepsLeft
	goto lQ
lR:
	tu = bd + 1
	if tu != rZ {
		gc = dG
		dx = dH
		bd = tu
		goto jI
	}
	goto lJ
bx:
	if l == 0 {
		bJ = cr
		bK = cs
		bL = ct
		aS = a8
		aT = e
		dR = c
		cL = dP
		bM = cu
		ax = a9
		dS = bv
		aU = cH
		bN = cv
		bO = cw
		bP = ba
		bQ = cx
		bR = bb
		ay = bc
		aV = dQ
		bS = cy
		dT = bw
		bT = cz
		dU = aK
		bU = cA
		bV = cB
		bW = cC
		goto y
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uU != 0 {
		goto mK
	}
mL:
	k4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	uW = 0
	if base.B2i32(k4 == uW)|base.B2i32(k4 == 25542640) == uW {
		goto mM
	}
mN:
	gF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	uX = 0
	if base.B2i32(gF == 25542640)|base.B2i32(gF == uX)|base.B2i32(gF == l+20) == uX {
		goto mO
	}
mP:
	uY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = uY
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = uY
	FX = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(FX != 19700503) != 0 {
		bJ = cr
		bK = cs
		bL = ct
		aS = a8
		aT = e
		dR = c
		cL = dP
		bM = cu
		ax = a9
		dS = bv
		aU = cH
		bN = cv
		bO = cw
		bP = ba
		bQ = cx
		bR = bb
		ay = bc
		aV = dQ
		bS = cy
		dT = bw
		bT = cz
		dU = aK
		bU = cA
		bV = cB
		bW = cC
		goto y
	}
	FY = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if FY != 19641227 {
		bJ = cr
		bK = cs
		bL = ct
		aS = a8
		aT = e
		dR = c
		cL = dP
		bM = cu
		ax = a9
		dS = bv
		aU = cH
		bN = cv
		bO = cw
		bP = ba
		bQ = cx
		bR = bb
		ay = bc
		aV = dQ
		bS = cy
		dT = bw
		bT = cz
		dU = aK
		bU = cA
		bV = cB
		bW = cC
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	bJ = cr
	bK = cs
	bL = ct
	aS = a8
	aT = e
	dR = c
	cL = dP
	bM = cu
	ax = a9
	dS = bv
	aU = cH
	bN = cv
	bO = cw
	bP = ba
	bQ = cx
	bR = bb
	ay = bc
	aV = dQ
	bS = cy
	dT = bw
	bT = cz
	dU = aK
	bU = cA
	bV = cB
	bW = cC
	goto y
ap:
	ab = e + 52
	dO = m.G0
	aR = dO + -64
	m.G0 = aR
	uL = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if uL != 0 {
		goto mQ
	}
	uS = 0
mR:
	m.G0 = aR - -64
	if uS != 0 {
		goto mS
	}
	uT = 2
mT:
	dP = uT
	dQ = k2
	goto bx
k5:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	l = aN
	goto w
k6:
	tw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tx = av + 8
	m.StepsLeft = b - 1
	ty = Fn8891(m, tw+20, kG, av+4, tx)
	a = m.M
	b = m.StepsLeft
	if ty == -1 {
		goto mU
	}
	ED = *(*int32)(unsafe.Add(a, uint32(av)+8))
	EE = *(*int32)(unsafe.Add(a, uint32(p+12)))
	EF = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	EG = Fn8846(m, tw, ty, ED, -1, EE, EF, 0, aN, aO)
	a = m.M
	b = m.StepsLeft
	l = EG
	goto w
by:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 2
	l = aN
	goto w
mU:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = tv
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(p)+92)))
	if Ev == 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Ew = Fn8856(m, p, tx, av+12, aO)
	a = m.M
	b = m.StepsLeft
	Ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 0 < Ex {
		goto by
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Ez = *(*int32)(unsafe.Add(a, uint32(av)+8))
	EA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	EB = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	EC = Fn8846(m, Ew, Ey, Ez, -1, EA, EB, 0, aN, aO)
	a = m.M
	b = m.StepsLeft
	l = EC
	goto w
mV:
	k2 = bI
	goto ap
k8:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 1
	i = aa
	goto r
bq:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 2
	i = aa
	goto r
mW:
	EP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tD = 12
	m.StepsLeft = b - 1
	EQ = Fn8892(m, EP+20, kH, bf, dK+tD)
	a = m.M
	b = m.StepsLeft
	ER = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ES = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	ET = *(*int32)(unsafe.Add(a, uint32(l+tD)))
	EU = *(*int32)(unsafe.Add(a, uint32(l+16)))
	m.StepsLeft = b - 1
	EV = Fn8846(m, ER, EQ, ES, bf, ET, EU, 0, aa, bD)
	a = m.M
	b = m.StepsLeft
	i = EV
	goto r
k9:
	if kI&52 != 0 {
		goto mW
	}
	if kI&768 == 0 {
		i = aa
		goto r
	}
	tB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	EK = Fn8894(m, tB+20, kH, bf)
	a = m.M
	b = m.StepsLeft
	tC = 0
	EL = *(*int32)(unsafe.Add(a, uint32(l+12)))
	EM = *(*int32)(unsafe.Add(a, uint32(l+16)))
	m.StepsLeft = b - 1
	EN = Fn8846(m, tB, EK, tC, bf, EL, EM, tC, aa, bD)
	a = m.M
	b = m.StepsLeft
	i = EN
	goto r
la:
	EW = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = EW
	goto lb
z:
	if i == 0 {
		goto av
	}
	uE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uE != 0 {
		goto mX
	}
mY:
	k1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	uG = 0
	if base.B2i32(k1 == uG)|base.B2i32(k1 == 25542640) == uG {
		goto mZ
	}
m0:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	uH = 0
	if base.B2i32(gB == 25542640)|base.B2i32(gB == uH)|base.B2i32(gB == i+20) == uH {
		goto m1
	}
m2:
	uI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = uI
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = uI
	FN = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(FN != 19700503) != 0 {
		goto av
	}
	FO = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if FO != 19641227 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
av:
	uJ = 0
	if base.B2i32(bH == uJ)|base.B2i32(bH == 13) == uJ {
		dP = bH
		dQ = bI
		goto bx
	}
	uK = bf + 1
	if uK != tz {
		bf = uK
		dJ = bI
		goto k7
	}
	goto mV
lc:
	m.StepsLeft = b - 1
	EX = Fn8593(m, ba, bE)
	a = m.M
	b = m.StepsLeft
	if EX != 0 {
		bH = 13
		bI = dJ
		goto z
	}
	goto ld
le:
	bH = 0
	bI = dJ
	goto z
lf:
	bH = 0
	bI = dJ
	goto z
lC:
	*(*int32)(unsafe.Add(a, uint32(a8))) = 7
	bH = 10
	bI = gs
	goto z
m3:
	bH = 0
	bI = uC
	goto z
lh:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 1
	x = bg
	goto m
br:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 2
	x = bg
	goto m
lj:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 17
	x = bg
	goto m
ll:
	m.StepsLeft = b - 1
	E9 = Fn8843(m, i, dL, aP, gt, aQ)
	a = m.M
	b = m.StepsLeft
	x = E9
	goto m
lm:
	E6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	E7 = Fn8894(m, E6+20, dL, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E8 = Fn8843(m, i, E7, aP, gt, aQ)
	a = m.M
	b = m.StepsLeft
	x = E8
	goto m
lk:
	E3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	E4 = Fn8892(m, E3+20, dL, aP, gu+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E5 = Fn8843(m, i, E4, aP, gt, aQ)
	a = m.M
	b = m.StepsLeft
	x = E5
	goto m
li:
	E1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	E2 = Fn8876(m, E1+20, dL, gt)
	a = m.M
	b = m.StepsLeft
	x = E2
	goto m
ln:
	uj = 1
	goto lw
lo:
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fb&223 != 76 {
		goto a
	}
	tG = 4
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if tH&223 == 76 {
		goto m4
	}
	tI = tH
m5:
	kJ = tI & 255
	if base.B2i32(kJ == 0)|base.B2i32(kJ == 45) != 0 {
		u = tG
		goto c
	}
	if kJ != 95 {
		goto a
	}
	u = tG
	goto c
m4:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	tI = Fc
	goto m5
lp:
	switch dM - 97 {
	case 0:
		goto m6
	default:
		goto a
	case 7:
	case 11:
		goto m7
	case 13:
		goto m8
	case 19:
		goto m9
	}
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fj&223 != 89 {
		goto a
	}
	tX = 6
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if tY&223 == 69 {
		goto na
	}
	tZ = tY
nb:
	kO = tZ & 255
	if base.B2i32(kO == 0)|base.B2i32(kO == 45) != 0 {
		u = tX
		goto c
	}
	if kO != 95 {
		goto a
	}
	u = tX
	goto c
m8:
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fh&223 != 76 {
		goto a
	}
	tU = 5
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if tV&223 == 68 {
		goto nc
	}
	tW = tV
nd:
	kN = tW & 255
	if base.B2i32(kN == 0)|base.B2i32(kN == 45) != 0 {
		u = tU
		goto c
	}
	if kN != 95 {
		goto a
	}
	u = tU
	goto c
m7:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if tQ&223 != 73 {
		goto ne
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	tR = Fg
	tS = c + 3
nf:
	if tR&223 != 84 {
		goto a
	}
	tT = 3
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(tS))))
	if base.B2i32(kM == 0)|base.B2i32(kM == 45) != 0 {
		u = tT
		goto c
	}
	if kM != 95 {
		goto a
	}
	u = tT
	goto c
m6:
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fe&223 != 90 {
		goto a
	}
	tN = 2
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if tO&223 == 69 {
		goto ng
	}
	tP = tO
nh:
	kL = tP & 255
	if base.B2i32(kL == 0)|base.B2i32(kL == 45) != 0 {
		u = tN
		goto c
	}
	if kL != 95 {
		goto a
	}
	u = tN
	goto c
m9:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if tJ&223 != 85 {
		goto ni
	}
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	tK = Fd
	tL = c + 3
nj:
	if tK&223 != 82 {
		goto a
	}
	tM = 2
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(tL))))
	if base.B2i32(kK == 0)|base.B2i32(kK == 45) != 0 {
		u = tM
		goto c
	}
	if kK != 95 {
		goto a
	}
	u = tM
	goto c
ni:
	tK = tJ
	tL = c + 2
	goto nj
ng:
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	tP = Ff
	goto nh
ne:
	tR = tQ
	tS = c + 2
	goto nf
nc:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	tW = Fi
	goto nd
na:
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	tZ = Fk
	goto nb
ls:
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Ft&223 != 89 {
		goto a
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uh&223 == 69 {
		goto nk
	}
	ui = uh
nl:
	kU = ui & 255
	if base.B2i32(kU == 0)|base.B2i32(kU == 45)|base.B2i32(kU == 95) != 0 {
		u = 6
		goto c
	}
	goto a
lu:
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fr&223 != 76 {
		goto a
	}
	ue = 5
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uf&223 == 68 {
		goto nm
	}
	ug = uf
nn:
	kT = ug & 255
	if base.B2i32(kT == 0)|base.B2i32(kT == 45) != 0 {
		u = ue
		goto c
	}
	if kT != 95 {
		goto a
	}
	u = ue
	goto c
lr:
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fp&223 != 76 {
		goto a
	}
	ub = 4
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uc&223 == 76 {
		goto no
	}
	ud = uc
np:
	kS = ud & 255
	if base.B2i32(kS == 0)|base.B2i32(kS == 45) != 0 {
		u = ub
		goto c
	}
	if kS != 95 {
		goto a
	}
	u = ub
	goto c
lt:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if t7&223 != 73 {
		goto nq
	}
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t8 = Fo
	t9 = c + 3
nr:
	if t8&223 != 84 {
		goto a
	}
	ua = 3
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(t9))))
	if base.B2i32(kR == 0)|base.B2i32(kR == 45) != 0 {
		u = ua
		goto c
	}
	if kR != 95 {
		goto a
	}
	u = ua
	goto c
lq:
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Fm&223 != 90 {
		goto a
	}
	t4 = 2
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if t5&223 == 69 {
		goto ns
	}
	t6 = t5
nt:
	kQ = t6 & 255
	if base.B2i32(kQ == 0)|base.B2i32(kQ == 45) != 0 {
		u = t4
		goto c
	}
	if kQ != 95 {
		goto a
	}
	u = t4
	goto c
lv:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if t0&223 != 85 {
		goto nu
	}
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	t1 = Fl
	t2 = c + 3
nv:
	if t1&223 != 82 {
		goto a
	}
	t3 = 2
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(t2))))
	if base.B2i32(kP == 0)|base.B2i32(kP == 45) != 0 {
		u = t3
		goto c
	}
	if kP != 95 {
		goto a
	}
	u = t3
	goto c
nu:
	t1 = t0
	t2 = c + 2
	goto nv
ns:
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	t6 = Fn
	goto nt
nq:
	t8 = t7
	t9 = c + 2
	goto nr
no:
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ud = Fq
	goto np
nm:
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ug = Fs
	goto nn
nk:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ui = Fu
	goto nl
lx:
	kW = kV
nw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = kW + 2
	Fw = int32(*(*uint16)(unsafe.Add(a, uint32(kW+x))))
	if Fw != 0 {
		kW = ul
		goto nw
	}
	um = (ul - 2) >> 1
	goto ly
lz:
	un = S
	goto lA
lB:
	T = 25542640
	goto lD
nx:
	FK = *(*int32)(unsafe.Add(a, uint32(e)+112))
	uA = 0
	if base.B2i32(FK <= uA)|base.B2i32(aw <= uA) != 0 {
		goto bz
	}
	uB = aw << 1
	if uB == 0 {
		goto bz
	}
	base.MemoryCopy(m, T, x, uB)
bz:
	gz = a9 + gs<<4
	k0 = 1
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = k0
	FL = *(*int32)(unsafe.Add(a, uint32(e)+180))
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = FL
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(gz))) = bE
	uC = gs + k0
	uD = aP + k0
	if uD != tE {
		aP = uD
		gs = uC
		goto lg
	}
	goto m3
F:
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if FC != 0 {
		goto ny
	}
	kX = 1
nz:
	FE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 < FE {
		goto H
	}
	gw = 0
	if base.B2i32(x == gw)|base.B2i32(T == gw)&base.B2i32(S != gw)|base.B2i32(aw < -1)|base.B2i32(S < gw) != 0 {
		gy = 1
		goto aw
	}
	if aw == -1 {
		goto nA
	}
	gx = aw
nB:
	kZ = 0
	uu = 1
	uv = S << (uint(uu) % 32)
	if base.B2i32(T == kZ)|base.B2i32(base.B2i32(uint32(x) < uint32(T+uv))&base.B2i32(uint32(T) <= uint32(x)) == kZ)&(base.B2i32(uint32(T) < uint32(x))|base.B2i32(uint32(x+gx<<(uint(uu)%32)) <= uint32(T))) == kZ {
		goto nC
	}
	m.StepsLeft = b - 1
	FG = Fn8900(m, kX, T, S, x, gx, bF)
	a = m.M
	b = m.StepsLeft
	bG = FG
ax:
	if bG < 0 {
		goto H
	}
	FI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 < FI {
		goto H
	}
	if uint32(bG) < uint32(S) {
		goto nD
	}
	if S == bG {
		goto nE
	}
	uz = 15
nF:
	gy = uz
aw:
	*(*int32)(unsafe.Add(a, uint32(bF))) = gy
H:
	m.G0 = cI + 608
	goto nx
lE:
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	m.StepsLeft = b - 1
	Fz = Fn8475(m, cI)
	a = m.M
	b = m.StepsLeft
	gv = Fz
	goto lF
lG:
	dN = gv + 19
	goto F
lH:
	FB = *(*int32)(unsafe.Add(a, uint32(gv)+28))
	ur = *(*int32)(unsafe.Add(a, uint32(FB)+4))
	if ur != 0 {
		goto nG
	}
	us = 8637602
nH:
	dN = us
	goto F
nG:
	us = ur
	goto nH
ny:
	m.StepsLeft = b - 1
	FD = Fn8551(m, dN)
	a = m.M
	b = m.StepsLeft
	kX = FD
	goto nz
nA:
	kY = 0
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = kY + 2
	FF = int32(*(*uint16)(unsafe.Add(a, uint32(x+kY))))
	if FF != 0 {
		kY = ut
		goto nI
	}
	gx = (ut - 2) >> 1
	goto nB
bA:
	m.StepsLeft = b - 1
	cK = Fn8900(m, kX, cJ, S, x, gx, bF)
	a = m.M
	b = m.StepsLeft
	if T == cJ {
		bG = cK
		goto ax
	}
	if base.B2i32(S < cK)|base.B2i32(cK <= 0) != 0 {
		goto ay
	}
	FH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 < FH {
		goto ay
	}
	ux = cK << 1
	if ux == 0 {
		goto ay
	}
	base.MemoryCopy(m, T, cJ, ux)
ay:
	if cJ == cI {
		bG = cK
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	bG = cK
	goto ax
nC:
	if uint32(S) < 301 {
		cJ = cI
		goto bA
	}
	m.StepsLeft = b - 1
	uw = Fn1061(m, uv)
	a = m.M
	b = m.StepsLeft
	if uw != 0 {
		cJ = uw
		goto bA
	}
	gy = 7
	goto aw
nD:
	uy = 0
	*(*uint16)(unsafe.Add(a, uint32(T+bG<<1))) = uint16(uy)
	FJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if FJ == -124 {
		gy = uy
		goto aw
	}
	goto H
nE:
	uz = -124
	goto nF
mX:
	gA = uE
nJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FM = *(*int32)(unsafe.Add(a, uint32(gA)+64))
	*(*int32)(unsafe.Add(a, uint32(gA)+64)) = FM - 1
	uF = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	if uF != 0 {
		gA = uF
		goto nJ
	}
	goto mY
mZ:
	m.StepsLeft = b - 1
	Fn1062(m, k1)
	a = m.M
	b = m.StepsLeft
	goto m0
m1:
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	goto m2
mQ:
	*(*int32)(unsafe.Add(a, uint32(aR)+60)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uL != 5 {
		goto bB
	}
	FP = *(*int32)(unsafe.Add(a, uint32(gC)))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(gC+4))))
	if FP^1197436517|(FQ^66) != 0 {
		goto bB
	}
	uM = 3
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = uM
	FR = 0
	*(*uint8)(unsafe.Add(a, uint32(gC)+3)) = uint8(FR)
	m.StepsLeft = b - 1
	FS = Fn8440(m, ab, 8578618, uM, dO+-4)
	a = m.M
	b = m.StepsLeft
az:
	uS = 1
	goto mR
bB:
	m.StepsLeft = b - 1
	Fn8639(m, dO+-60, gC, dO+-4)
	a = m.M
	b = m.StepsLeft
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if FT == 0 {
		goto bC
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uN == 25542640 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn1062(m, uN)
	a = m.M
	b = m.StepsLeft
bC:
	k3 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = k3
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+12)))
	*(*uint8)(unsafe.Add(a, uint32(ab)+8)) = uint8(uO)
	gD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	uP = dO + -51
	if gD != uP {
		goto nK
	}
	uQ = e + 61
	*(*int32)(unsafe.Add(a, uint32(ab))) = uQ
	if k3 != 0 {
		goto nL
	}
nM:
	FV = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = FV
	uR = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = uR
	if base.B2i32(uO == uR)|base.B2i32(gD == 25542640) != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	goto az
nK:
	*(*int32)(unsafe.Add(a, uint32(ab))) = gD
	FU = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = FU
	goto az
nL:
	base.MemoryCopy(m, uQ, uP, k3)
	goto nM
mS:
	uT = 0
	goto mT
mK:
	gE = uU
nN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FW = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	*(*int32)(unsafe.Add(a, uint32(gE)+64)) = FW - 1
	uV = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	if uV != 0 {
		gE = uV
		goto nN
	}
	goto mL
mM:
	m.StepsLeft = b - 1
	Fn1062(m, k4)
	a = m.M
	b = m.StepsLeft
	goto mN
mO:
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
	goto mP
kS:
	gG = uZ
nO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(gG)+64))
	*(*int32)(unsafe.Add(a, uint32(gG)+64)) = FZ - 1
	u0 = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	if u0 != 0 {
		gG = u0
		goto nO
	}
	goto kT
kU:
	m.StepsLeft = b - 1
	Fn1062(m, k5)
	a = m.M
	b = m.StepsLeft
	goto kV
kW:
	m.StepsLeft = b - 1
	Fn1062(m, gH)
	a = m.M
	b = m.StepsLeft
	goto kX
kY:
	gI = u4
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(gI)+64))
	*(*int32)(unsafe.Add(a, uint32(gI)+64)) = F2 - 1
	u5 = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	if u5 != 0 {
		gI = u5
		goto nP
	}
	goto kZ
k0:
	m.StepsLeft = b - 1
	Fn1062(m, k6)
	a = m.M
	b = m.StepsLeft
	goto k1
k2:
	m.StepsLeft = b - 1
	Fn1062(m, gJ)
	a = m.M
	b = m.StepsLeft
	goto k3
k4:
	switch cL - 3 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto kG
	case 7:
		goto bp
	default:
		goto kR
	}
kJ:
	gK = ax + 12
	vc = aV
nQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if F6&1 == 0 {
		goto bD
	}
	vd = *(*int32)(unsafe.Add(a, uint32(gK-8)))
	if vd == 25542640 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1062(m, vd)
	a = m.M
	b = m.StepsLeft
bD:
	ve = vc - 1
	if ve != 0 {
		gK = gK + 16
		vc = ve
		goto nQ
	}
	goto kK
kL:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto kM
kN:
	gL = ay + 12
	vf = aU
nR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if F7&1 == 0 {
		goto bE
	}
	vg = *(*int32)(unsafe.Add(a, uint32(gL-8)))
	if vg == 25542640 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn1062(m, vg)
	a = m.M
	b = m.StepsLeft
bE:
	vh = vf - 1
	if vh != 0 {
		gL = gL + 16
		vf = vh
		goto nR
	}
	goto kO
kP:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto kQ
kH:
	m.StepsLeft = b - 1
	Fn8591(m, bP)
	a = m.M
	b = m.StepsLeft
	goto kI
di:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	if base.B2i32(lt == 0)|base.B2i32(lt != vj) != 0 {
		lx = lt
		ly = vj
		goto bF
	}
	vk = 1
	lu = h + vk
	lv = ls + vk
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	if gN == 0 {
		lx = gN
		ly = lw
		goto bF
	}
	vl = 1
	if gN == lw {
		lu = lu + vl
		lv = lv + vl
		goto nS
	}
	lx = gN
	ly = lw
bF:
	if lx-ly == 0 {
		az = 0
		goto h
	}
	goto dj
aM:
	lG = *(*int32)(unsafe.Add(a, _consts[56]))
	if lG == 0 {
		goto nT
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(lG))))
	if base.B2i32(lH == 0)|base.B2i32(lH != vp) != 0 {
		lL = lH
		lM = vp
		goto bG
	}
	vq = 1
	lI = h + vq
	lJ = lG + vq
nU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if gP == 0 {
		lL = gP
		lM = lK
		goto bG
	}
	vr = 1
	if gP == lK {
		lI = lI + vr
		lJ = lJ + vr
		goto nU
	}
	lL = gP
	lM = lK
bG:
	if lL-lM == 0 {
		az = 2
		goto h
	}
nT:
	lN = *(*int32)(unsafe.Add(a, _consts[57]))
	if lN == 0 {
		goto nV
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	if base.B2i32(lO == 0)|base.B2i32(lO != vs) != 0 {
		lS = lO
		lT = vs
		goto bH
	}
	vt = 1
	lP = h + vt
	lQ = lN + vt
nW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(lQ))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(lP))))
	if gQ == 0 {
		lS = gQ
		lT = lR
		goto bH
	}
	vu = 1
	if gQ == lR {
		lP = lP + vu
		lQ = lQ + vu
		goto nW
	}
	lS = gQ
	lT = lR
bH:
	if lS-lT == 0 {
		az = 3
		goto h
	}
nV:
	lU = *(*int32)(unsafe.Add(a, _consts[58]))
	if lU == 0 {
		goto nX
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(lU))))
	if base.B2i32(lV == 0)|base.B2i32(lV != vv) != 0 {
		lZ = lV
		l4 = vv
		goto bI
	}
	vw = 1
	lW = h + vw
	lX = lU + vw
nY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	if gR == 0 {
		lZ = gR
		l4 = lY
		goto bI
	}
	vx = 1
	if gR == lY {
		lW = lW + vx
		lX = lX + vx
		goto nY
	}
	lZ = gR
	l4 = lY
bI:
	if lZ-l4 == 0 {
		az = 4
		goto h
	}
nX:
	l5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if l5 == 0 {
		goto nZ
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if base.B2i32(l6 == 0)|base.B2i32(l6 != vy) != 0 {
		ma = l6
		mb = vy
		goto bJ
	}
	vz = 1
	l7 = h + vz
	l8 = l5 + vz
n0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if gS == 0 {
		ma = gS
		mb = l9
		goto bJ
	}
	vA = 1
	if gS == l9 {
		l7 = l7 + vA
		l8 = l8 + vA
		goto n0
	}
	ma = gS
	mb = l9
bJ:
	if ma-mb == 0 {
		az = 5
		goto h
	}
nZ:
	mc = *(*int32)(unsafe.Add(a, _consts[60]))
	if mc == 0 {
		goto n1
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	if base.B2i32(md == 0)|base.B2i32(md != vB) != 0 {
		mh = md
		mi = vB
		goto bK
	}
	vC = 1
	me = h + vC
	mf = mc + vC
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	if gT == 0 {
		mh = gT
		mi = mg
		goto bK
	}
	vD = 1
	if gT == mg {
		me = me + vD
		mf = mf + vD
		goto n2
	}
	mh = gT
	mi = mg
bK:
	if mh-mi == 0 {
		az = 6
		goto h
	}
n1:
	mj = *(*int32)(unsafe.Add(a, _consts[61]))
	if mj == 0 {
		goto n3
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	if base.B2i32(mk == 0)|base.B2i32(mk != vE) != 0 {
		mo = mk
		mp = vE
		goto bL
	}
	vF = 1
	ml = h + vF
	mm = mj + vF
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	if gU == 0 {
		mo = gU
		mp = mn
		goto bL
	}
	vG = 1
	if gU == mn {
		ml = ml + vG
		mm = mm + vG
		goto n4
	}
	mo = gU
	mp = mn
bL:
	if mo-mp == 0 {
		az = 7
		goto h
	}
n3:
	mq = *(*int32)(unsafe.Add(a, _consts[62]))
	if mq == 0 {
		goto n5
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	if base.B2i32(mr == 0)|base.B2i32(mr != vH) != 0 {
		mv = mr
		mw = vH
		goto bM
	}
	vI = 1
	ms = h + vI
	mt = mq + vI
n6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	if gV == 0 {
		mv = gV
		mw = mu
		goto bM
	}
	vJ = 1
	if gV == mu {
		ms = ms + vJ
		mt = mt + vJ
		goto n6
	}
	mv = gV
	mw = mu
bM:
	if mv-mw == 0 {
		az = 8
		goto h
	}
n5:
	mx = *(*int32)(unsafe.Add(a, _consts[63]))
	if mx == 0 {
		goto n7
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	if base.B2i32(my == 0)|base.B2i32(my != vK) != 0 {
		mC = my
		mD = vK
		goto bN
	}
	vL = 1
	mz = h + vL
	mA = mx + vL
n8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if gW == 0 {
		mC = gW
		mD = mB
		goto bN
	}
	vM = 1
	if gW == mB {
		mz = mz + vM
		mA = mA + vM
		goto n8
	}
	mC = gW
	mD = mB
bN:
	if mC-mD == 0 {
		az = 9
		goto h
	}
n7:
	Gb = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aY = *(*int32)(unsafe.Add(a, uint32(Gb<<2)+uint32(_consts[54])))
	if aY == 0 {
		goto aA
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(aY)+176))
	vN = Gc - 1
	*(*int32)(unsafe.Add(a, uint32(aY)+176)) = vN
	if vN != 0 {
		goto aA
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aY)+160))
	vO = *(*int32)(unsafe.Add(a, uint32(aY)+164))
	if 0 < vO {
		goto n9
	}
oa:
	if mE != 25542640 {
		goto ob
	}
oc:
	mF = *(*int32)(unsafe.Add(a, uint32(aY)+168))
	vS = *(*int32)(unsafe.Add(a, uint32(aY)+172))
	if 0 < vS {
		goto od
	}
oe:
	if mF != 25542640 {
		goto of
	}
og:
	if aY != 25542640 {
		goto oh
	}
aA:
	m.StepsLeft = b - 1
	H = Fn1061(m, 180)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto oi
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*int32)(unsafe.Add(a, uint32(v2<<2)+uint32(_consts[54]))) = H
	if (h^H)&3 != 0 {
		goto oj
	}
	if h&3 == 0 {
		bZ = h
		cX = H
		goto I
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(v3)
	if v3 == 0 {
		goto A
	}
	v4 = 1
	v5 = H + v4
	mG = h + v4
	if mG&3 == 0 {
		goto ok
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	*(*uint8)(unsafe.Add(a, uint32(v5))) = uint8(v6)
	if v6 == 0 {
		goto A
	}
	v7 = 2
	v8 = H + v7
	mH = h + v7
	if mH&3 == 0 {
		goto ol
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(mH))))
	*(*uint8)(unsafe.Add(a, uint32(v8))) = uint8(v9)
	if v9 == 0 {
		goto A
	}
	mI = 3
	wa = H + mI
	mJ = h + mI
	if mJ&mI == 0 {
		goto om
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	*(*uint8)(unsafe.Add(a, uint32(wa))) = uint8(wb)
	if wb == 0 {
		goto A
	}
	wc = 4
	bZ = h + wc
	cX = H + wc
I:
	g1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	wd = -2139062144
	if (16843008-g1|g1)&wd != wd {
		mM = bZ
		g3 = g1
		g4 = cX
		goto bO
	}
	we = bZ
	wf = g1
	mK = cX
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(mK))) = wf
	wg = 4
	wh = mK + wg
	mL = we + wg
	g2 = *(*int32)(unsafe.Add(a, uint32(mL)))
	wi = -2139062144
	if (16843008-g2|g2)&wi == wi {
		we = mL
		wf = g2
		mK = wh
		goto on
	}
	mM = mL
	g3 = g2
	g4 = wh
bO:
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(g3)
	if g3&255 == 0 {
		goto A
	}
	mN = mM + 1
	wj = g4
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wk = 1
	wl = wj + wk
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	*(*uint8)(unsafe.Add(a, uint32(wl))) = uint8(wm)
	if wm != 0 {
		mN = mN + wk
		wj = wl
		goto oo
	}
A:
	*(*int32)(unsafe.Add(a, uint32(H)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+172)) = bX
	*(*int32)(unsafe.Add(a, uint32(H)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+164)) = bY
	*(*int32)(unsafe.Add(a, uint32(H)+160)) = aW
	Gi = base.I32_rem_u_s((v2+1)&255, int32(10))
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(Gi)
	*(*int32)(unsafe.Add(a, _consts[66])) = 4774
	bj = cM
	bk = cN
	bl = cO
	aZ = bh
	A = H
	cY = bi
	b0 = h
	bm = cP
	bn = cQ
	v = cR
	b1 = cS
	ad = cT
	a0 = cU
	bo = cV
	bp = cW
	goto x
n9:
	gX = mE + 12
	vP = vO
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if Gd&1 == 0 {
		goto bP
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(gX-8)))
	if vQ == 25542640 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn1062(m, vQ)
	a = m.M
	b = m.StepsLeft
bP:
	vR = vP - 1
	if vR != 0 {
		gX = gX + 16
		vP = vR
		goto op
	}
	goto oa
ob:
	m.StepsLeft = b - 1
	Fn1062(m, mE)
	a = m.M
	b = m.StepsLeft
	goto oc
od:
	gY = mF + 12
	vT = vS
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if Ge&1 == 0 {
		goto bQ
	}
	vU = *(*int32)(unsafe.Add(a, uint32(gY-8)))
	if vU == 25542640 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, vU)
	a = m.M
	b = m.StepsLeft
bQ:
	vV = vT - 1
	if vV != 0 {
		gY = gY + 16
		vT = vV
		goto oq
	}
	goto oe
of:
	m.StepsLeft = b - 1
	Fn1062(m, mF)
	a = m.M
	b = m.StepsLeft
	goto og
oh:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto aA
oi:
	if 0 < bY {
		goto or
	}
os:
	if aW != 25542640 {
		goto ot
	}
ou:
	if 0 < bX {
		goto ov
	}
ow:
	if aX != 25542640 {
		goto ox
	}
oy:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 7
	bj = cM
	bk = cN
	bl = cO
	aZ = bh
	A = lr
	cY = bi
	b0 = h
	bm = cP
	bn = cQ
	v = cR
	b1 = cS
	ad = cT
	a0 = cU
	bo = cV
	bp = cW
	goto x
or:
	vW = bY
	gZ = aW + 12
oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if Gf&1 == 0 {
		goto bR
	}
	vX = *(*int32)(unsafe.Add(a, uint32(gZ-8)))
	if vX == 25542640 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn1062(m, vX)
	a = m.M
	b = m.StepsLeft
bR:
	vY = vW - 1
	if vY != 0 {
		vW = vY
		gZ = gZ + 16
		goto oz
	}
	goto os
ot:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto ou
ov:
	vZ = bX
	g0 = aX + 12
oA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if Gg&1 == 0 {
		goto bS
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(g0-8)))
	if v0 == 25542640 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn1062(m, v0)
	a = m.M
	b = m.StepsLeft
bS:
	v1 = vZ - 1
	if v1 != 0 {
		vZ = v1
		g0 = g0 + 16
		goto oA
	}
	goto ow
ox:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto oy
oj:
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	mM = h
	g3 = Gh
	g4 = H
	goto bO
ok:
	bZ = mG
	cX = v5
	goto I
ol:
	bZ = mH
	cX = v8
	goto I
om:
	bZ = mJ
	cX = wa
	goto I
dl:
	g5 = aW + 12
	wn = bY
oB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if Gj&1 == 0 {
		goto bT
	}
	wo = *(*int32)(unsafe.Add(a, uint32(g5-8)))
	if wo == 25542640 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn1062(m, wo)
	a = m.M
	b = m.StepsLeft
bT:
	wp = wn - 1
	if wp != 0 {
		g5 = g5 + 16
		wn = wp
		goto oB
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto do
dp:
	g6 = aX + 12
	wq = bX
oC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if Gk&1 == 0 {
		goto bU
	}
	wr = *(*int32)(unsafe.Add(a, uint32(g6-8)))
	if wr == 25542640 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn1062(m, wr)
	a = m.M
	b = m.StepsLeft
bU:
	ws = wq - 1
	if ws != 0 {
		g6 = g6 + 16
		wq = ws
		goto oC
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto ds
dt:
	dV = Gp
	goto du
dv:
	cZ = 100
	goto dw
dx:
	wx = dW
	goto dy
dz:
	mQ = wx
	goto dA
dB:
	wz = a0 + 6
	goto dC
dD:
	wD = cZ
	goto dE
dF:
	mR = wD
	goto dG
oD:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	m.StepsLeft = b - 1
	Fn8568(m, wu, Go, aB, c1, bo, v+24, v+20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	m.StepsLeft = b - 1
	Fn8568(m, wt, Gn, aA, c1, bo, v+16, v+12)
	a = m.M
	b = m.StepsLeft
	mY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	mZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if mZ < mY {
		goto bV
	}
	wO = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if wO == -1 {
		goto bV
	}
	wQ = wu + wO<<4
	wR = mZ
oE:
	g9 = *(*int32)(unsafe.Add(a, uint32(wQ)))
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(GD)
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+1)))
	*(*uint16)(unsafe.Add(a, uint32(ad)+2)) = uint16(GE)
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+2)))
	*(*uint16)(unsafe.Add(a, uint32(ad)+4)) = uint16(GF)
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+3)))
	*(*uint16)(unsafe.Add(a, uint32(ad)+6)) = uint16(GG)
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = wR + dW
bW:
	GH = *(*int32)(unsafe.Add(a, uint32(A)+176))
	wS = GH - 1
	*(*int32)(unsafe.Add(a, uint32(A)+176)) = wS
	if wS != 0 {
		b3 = bj
		al = bk
		bq = bl
		hc = aZ
		U = bm
		hd = bn
		he = v
		b4 = ad
		b5 = bp
		goto B
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(A)+160))
	wT = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if 0 < wT {
		goto oF
	}
oG:
	if m0 != 25542640 {
		goto oH
	}
oI:
	m1 = *(*int32)(unsafe.Add(a, uint32(A)+168))
	wX = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if 0 < wX {
		goto oJ
	}
oK:
	if m1 != 25542640 {
		goto oL
	}
oM:
	if A != 25542640 {
		goto oN
	}
oO:
	b3 = bj
	al = bk
	bq = bl
	hc = aZ
	U = bm
	hd = bn
	he = v
	b4 = ad
	b5 = bp
	goto B
C:
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if Gv != 0 {
		goto oP
	}
	mS = 1
oQ:
	mT = 0
	Gx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if mT < Gx {
		c1 = mT
		goto J
	}
	wJ = 0
	if base.B2i32(aA == wJ)|base.B2i32(aB == wJ)&1|base.B2i32(cZ < -1)|0 != 0 {
		mW = mT
		mX = 1
		goto bX
	}
	if cZ == -1 {
		goto oR
	}
	g8 = cZ
oS:
	mV = 0
	if base.B2i32(aB == mV)|base.B2i32(base.B2i32(uint32(aA) < uint32(v+232))&base.B2i32(uint32(aB) <= uint32(aA)) == mV)&(base.B2i32(uint32(aB) < uint32(aA))|base.B2i32(uint32(aA+g8<<1) <= uint32(aB))) == mV {
		goto oT
	}
	m.StepsLeft = b - 1
	Gz = Fn8900(m, mS, aB, dX, aA, g8, b2)
	a = m.M
	b = m.StepsLeft
	ae = Gz
aB:
	if ae < 0 {
		c1 = ae
		goto J
	}
	GB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 0 < GB {
		c1 = ae
		goto J
	}
	if uint32(ae) < uint32(dX) {
		goto oU
	}
	if dX == ae {
		goto oV
	}
	wN = 15
oW:
	mW = ae
	mX = wN
bX:
	*(*int32)(unsafe.Add(a, uint32(b2))) = mX
	c1 = mW
J:
	m.G0 = aC + 608
	goto oD
dH:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	m.StepsLeft = b - 1
	Gs = Fn8475(m, aC)
	a = m.M
	b = m.StepsLeft
	g7 = Gs
	goto dI
dJ:
	dY = g7 + 19
	goto C
dK:
	Gu = *(*int32)(unsafe.Add(a, uint32(g7)+28))
	wH = *(*int32)(unsafe.Add(a, uint32(Gu)+4))
	if wH != 0 {
		goto oX
	}
	wI = 8637602
oY:
	dY = wI
	goto C
oX:
	wI = wH
	goto oY
oP:
	m.StepsLeft = b - 1
	Gw = Fn8551(m, dY)
	a = m.M
	b = m.StepsLeft
	mS = Gw
	goto oQ
oR:
	mU = 0
oZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = mU + 2
	Gy = int32(*(*uint16)(unsafe.Add(a, uint32(aA+mU))))
	if Gy != 0 {
		mU = wK
		goto oZ
	}
	g8 = (wK - 2) >> 1
	goto oS
oT:
	m.StepsLeft = b - 1
	c0 = Fn8900(m, mS, aC, dX, aA, g8, b2)
	a = m.M
	b = m.StepsLeft
	if aB == aC {
		ae = c0
		goto aB
	}
	if base.B2i32(dX < c0)|base.B2i32(c0 <= 0) != 0 {
		goto aC
	}
	GA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 0 < GA {
		goto aC
	}
	wL = c0 << 1
	if wL == 0 {
		goto aC
	}
	base.MemoryCopy(m, aB, aC, wL)
aC:
	if aC == aC {
		ae = c0
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	ae = c0
	goto aB
oU:
	wM = 0
	*(*uint16)(unsafe.Add(a, uint32(aB+ae<<1))) = uint16(wM)
	GC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if GC == -124 {
		mW = ae
		mX = wM
		goto bX
	}
	c1 = ae
	goto J
oV:
	wN = -124
	goto oW
bV:
	if mY < mZ {
		goto bW
	}
	wP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if wP == -1 {
		goto bW
	}
	wQ = wt + wP<<4
	wR = mY
	goto oE
oF:
	ha = m0 + 12
	wU = wT
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if GI&1 == 0 {
		goto bY
	}
	wV = *(*int32)(unsafe.Add(a, uint32(ha-8)))
	if wV == 25542640 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn1062(m, wV)
	a = m.M
	b = m.StepsLeft
bY:
	wW = wU - 1
	if wW != 0 {
		ha = ha + 16
		wU = wW
		goto o0
	}
	goto oG
oH:
	m.StepsLeft = b - 1
	Fn1062(m, m0)
	a = m.M
	b = m.StepsLeft
	goto oI
oJ:
	hb = m1 + 12
	wY = wX
o1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if GJ&1 == 0 {
		goto bZ
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(hb-8)))
	if wZ == 25542640 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, wZ)
	a = m.M
	b = m.StepsLeft
bZ:
	w0 = wY - 1
	if w0 != 0 {
		hb = hb + 16
		wY = w0
		goto o1
	}
	goto oK
oL:
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
	goto oM
oN:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto oO
hs:
	GK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	GL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	GM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dZ = base.B2i32(GK == GL-GM)
	goto ht
dL:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a2
	b6 = O
	b7 = W
	goto s
dM:
	hf = GZ
	goto dN
dO:
	hg = w6
	goto dP
dQ:
	w7 = V + 662
	goto dR
dS:
	xa = G2
	goto dT
dV:
	G3 = *(*int32)(unsafe.Add(a, uint32(hh)+16))
	if w8&2 != 0 {
		goto o2
	}
	xc = G3
o3:
	G4 = int32(*(*uint16)(unsafe.Add(a, uint32(xc+m7))))
	hi = G4
	goto dW
o2:
	xc = hh + 6
	goto o3
dX:
	G5 = int32(*(*uint16)(unsafe.Add(a, uint32(m6))))
	hj = G5
	goto dY
dZ:
	xe = 1
	m.StepsLeft = b - 1
	G6 = Fn8555(m, hi, xe)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G7 = Fn8555(m, hj, xe)
	a = m.M
	b = m.StepsLeft
	if G6 == G7 {
		goto d0
	}
	c3 = c2
	goto N
d1:
	xi = G8
	goto d2
d3:
	G9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = G9 + c3
	goto d4
}
