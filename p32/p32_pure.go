//go:build !arm64 && !amd64

package p32

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p31"
	"sync/atomic"
	"unsafe"
)

func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var bT uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, k2, k3, k4, e, k5, U, k6, eA, eB, k7, bU, eC, bV, y, k8 int32
	var eD, eE, a7, k9, eF, la, lb, lc, ld, le, eG, lf, eH, eI, eJ, lg int32
	var lh, eK, li, eL, eM, V, bW, lj, eN, lk, eO, bX, ll, lm, eP, eQ int32
	var ln, lo, eR, lp, eS, eT, lq, lr, eU, g, ls, eV, lt, lu, eW, eX int32
	var bY, eY, eZ, e0, e1, lv, e2, e3, lw, bZ, z, e4, e5, b0, e6, v int32
	var b1, e7, e8, b2, A, e9, lx, ly, lz, lA, b3, lB, lC, lD, fa, b4 int32
	var b5, b6, lE, fb, ah, b7, fc, lF, fd, b8, lG, lH, lI, lJ, lK, lL int32
	var lM, a8, b9, h, lN, fe, lO, ff, p, q, B, am, fg, lP, fh, ca int32
	var lQ, lR, lS, lT, lU, lV, lW, a9, cb, c, lX, lY, ba, lZ, bb, l3 int32
	var l4, l5, t, cc, fi, W, fj, fk, cd, l6, fl, fm, ai, l7, an, l8 int32
	var l9, ma, fn, ce, mb, i, fo, mc, aJ, md, cf, fp, fq, fr, me, fs int32
	var mf, mg, aK, cg, ft, fu, fv, mh, fw, mi, mj, aL, ch, fx, fy, fz int32
	var mk, fA, ml, ci, k, mm, fB, fC, fD, mn, cj, mo, w, fE, mp, mq int32
	var mr, ck, bc, fF, ms, fG, fH, bd, mt, fI, fJ, fK, fL, cl, cm, cn int32
	var co, cp, mu, cq, be, mv, cr, cs, mw, mx, my, mz, mA, mB, mC, fM int32
	var fN, mD, mE, r, ct, bf, cu, fO, fP, ao, cv, bg, aj, fQ, J, mF int32
	var mG, mH, mI, fR, fS, mJ, fT, fU, cw, K, mK, mL, cx, mM, mN, mO int32
	var fV, fW, mP, cy, mQ, mR, mS, fX, bh, mT, fY, cz, fZ, cA, f0, cB int32
	var f1, mU, f2, f3, f4, f5, C, mV, X, mW, mX, mY, mZ, m0, m1, m2 int32
	var f6, m3, m4, m5, m6, m7, cC, m8, m9, aM, D, na, nb, nc, nd, f7 int32
	var f8, ne, f9, ga, cD, L, nf, ng, cE, nh, ni, nj, gb, gc, nk, cF int32
	var nl, nm, nn, gd, bi, no, ge, cG, gf, cH, gg, cI, gh, np, gi, gj int32
	var gk, gl, E, nq, Y, nr, ns, nt, nu, nv, nw, nx, gm, ny, nz, nA int32
	var nB, nC, cJ, nD, nE, bj, cK, nF, gn, gp, nG, nH, nI, nJ, nK, nL int32
	var cL, bk, Z, nM, nN, nO, nP, gq, gr, nQ, gs, gt, cM, ap, nR, gu int32
	var nS, nT, gv, nU, gw, gx, nV, nW, nX, nY, nZ, n0, cN, aq, gy, aa int32
	var n1, n2, n3, n4, gz, gA, n5, gB, gC, cO, ak, cP, n6, n7, al, cQ int32
	var bl, gD, cR, n8, gE, cS, gF, gG, cT, gH, gI, aN, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, ok, ol, cU, bm, gJ, om, gK, gL, bn int32
	var on, gM, gN, gO, gP, cV, cW, cX, gQ, cY, oo, cZ, bo, op, c0, c1 int32
	var oq, gR, or, os, c2, gS, ot, ou, ov, bp, ow, gT, gU, gV, c3, c4 int32
	var ox, ar, gW, oy, oz, oA, gX, oB, oC, oD, gY, oE, oF, aO, c5, oG int32
	var ab, gZ, oH, bq, oI, oJ, g0, oK, oL, g1, oM, oN, g2, oO, oP, oQ int32
	var oR, c6, oS, oT, g3, oU, g4, oV, oW, g5, oX, oY, g6, oZ, o0, o1 int32
	var o2, c7, o3, o4, g7, o5, o6, as, o7, c8, o8, g8, br, o9, N, c9 int32
	var g9, ha, pa, F, hb, ac, ad, hc, hd, he, pb, pc, hf, da, pd, pe int32
	var pf, hg, hh, hi, hj, pg, hk, ph, pi, pj, bs, pk, pl, pm, hl, hm int32
	var bt, pn, hn, po, ho, db, pp, pq, pr, ps, pt, pu, pv, bu, dc, pw int32
	var dd, ae, hp, hq, de, bv, df, at, px, au, hr, py, hs, bw, ht, pz int32
	var dg, hu, pA, hv, hw, hx, pB, dh, hy, pC, hz, hA, pD, pE, pF, pG int32
	var pH, aP, pI, pJ, G, pK, aQ, hB, di, hC, bx, hD, hE, hF, hG, dj int32
	var hH, hI, hJ, pL, hK, hL, hM, hN, hO, dk, dl, dm, hP, pM, hQ, hR int32
	var hS, dn, do, hT, pN, pO, hU, hV, pP, pQ, by, pR, hW, hX, hY, pS int32
	var O, pT, pU, pV, pW, hZ, h0, pX, h1, h2, dp, P, pY, pZ, dq, p0 int32
	var p1, p2, h3, h4, p3, dr, p4, p5, p6, h5, bz, p7, h6, ds, h7, dt int32
	var h8, du, h9, p8, ia, ib, ic, id, H, p9, af, qa, qb, qc, qd, qe int32
	var qf, qg, ie, qh, qi, qj, qk, ql, dv, qm, qn, bA, qo, j, qp, dw int32
	var ig, ih, qq, qr, ii, qs, ij, s, aR, o, ik, qt, qu, qv, dx, il int32
	var im, qw, qx, qy, qz, qA, aS, in, n, io, av, ip, qB, qC, iq, dy int32
	var dz, dA, ir, qD, qE, qF, qG, qH, bB, qI, qJ, qK, qL, qM, is, it int32
	var dB, l, iu, aT, qN, qO, iv, dC, iw, dD, ix, iy, qP, qQ, qR, qS int32
	var qT, qU, iz, qV, qW, Q, iA, qX, qY, qZ, q0, q1, dE, iB, q2, q3 int32
	var q4, dF, q5, q6, q7, ag, dG, q8, q9, iC, ra, rb, rc, rd, iD, aU int32
	var iE, iF, re, rf, rg, iG, aw, ax, iH, rh, iI, bC, iJ, ri, dH, iK int32
	var rj, iL, iM, iN, rk, dI, iO, rl, iP, iQ, rm, rn, ro, rp, rq, aV int32
	var rr, iR, u, rs, bD, rt, iS, ru, ay, rv, rw, rx, aW, ry, rz, rA int32
	var rB, rC, dJ, rD, aX, rE, R, dK, rF, rG, rH, rI, rJ, iT, aY, iU int32
	var rK, rL, iV, iW, iX, rM, iY, rN, rO, rP, iZ, i0, i1, bE, i2, i3 int32
	var az, aA, rQ, i4, bF, i5, rR, dL, i6, rS, i7, i8, i9, rT, dM, ja int32
	var rU, jb, jc, rV, rW, rX, rY, rZ, r0, aB, r1, r2, r3, r4, r5, r6 int32
	var jd, je, r7, jf, r8, r9, sa, jg, sb, sc, jh, sd, ji, se, dN, jj int32
	var sf, sg, sh, jk, si, sj, d, jl, sk, sl, sm, sn, so, sp, jm, jn int32
	var jo, sq, jp, S, dO, I, dP, sr, jq, ss, jr, dQ, st, su, js, jt int32
	var sv, sw, ju, sx, jv, jw, sy, sz, dR, sA, T, sB, jx, dS, jy, jz int32
	var jA, dT, sC, sD, jB, sE, sF, jC, sG, sH, sI, sJ, jD, dU, sK, sL int32
	var sM, jE, jF, sN, aZ, bG, dV, jG, jH, dW, sO, a0, jI, jJ, dX, sP int32
	var bH, jK, sQ, jL, sR, dY, jM, sS, jN, jO, jP, dZ, sT, jQ, sU, jR int32
	var jS, jT, jU, aC, sV, jV, sW, sX, jW, jX, sY, sZ, a1, s0, a2, d0 int32
	var jY, jZ, d1, s1, s2, d2, s3, aD, d3, j0, j1, j2, d4, s4, s5, bI int32
	var s6, s7, s8, s9, j3, ta, tb, tc, td, te, tf, tg, j4, th, j5, a3 int32
	var ti, tj, d5, tk, tl, tm, tn, d6, to, tp, j6, j7, tq, tr, ts, j8 int32
	var j9, ka, tt, tu, tv, tw, tx, ty, tz, tA, tB, kb, tC, tD, tE, tF int32
	var tG, tH, tI, tJ, kc, d7, d8, tK, kd, tL, d9, tM, ea, ke, eb, tN int32
	var ec, kf, tO, tP, tQ, tR, kg, tS, tT, tU, tV, ed, tW, ee, kh, ef int32
	var tX, eg, ki, tY, eh, tZ, ei, kj, ej, t0, ek, kk, t1, t2, kl, t3 int32
	var km, t4, t5, t6, t7, aE, t8, t9, bJ, ua, x, ub, el, uc, ud, ue int32
	var uf, ug, bK, uh, kn, ko, em, bL, kp, ui, uj, kq, kr, en, ks, bM int32
	var uk, kt, ul, bN, ku, um, un, uo, kv, up, kw, aF, uq, kx, eo, ep int32
	var bO, ur, aG, eq, us, bP, a4, ky, er, ut, kz, a5, bQ, kA, uu, uv int32
	var uw, ux, kB, uy, uz, es, uA, kC, uB, uC, et, kD, uD, kE, uE, eu int32
	var uF, uG, kF, uH, uI int32
	var kG, uJ, uK, uL, uM, uN, bR, ev, kH, kI, uO, uP, aH, ew, kJ, kK int64
	var kL, kM, a6, kN, kO, ex, f, bS, uQ, kP, kQ, ey, kR, kS, kT, uR int64
	var uS, kU, kV, kW, kX, uT, uU, ez, kY, kZ, k0, uV, uW, k1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lz, mv, mF, mG, mH, mT, m3, m8, na, nb, nc, no, ny, nD, nM, nN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nO, n1, n2, n3, op, ov, oA, oD, oF, oS, oU, o3, o5, pR, pT, pU
	_, _, _, _, _, _, _, _, _, _ = pV, p7, qh, qm, qW, q5, sK, tV, uh, um
	aI = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+376))
	if k3 == aI {
		goto aS
	}
	k4 = m.G0
	e = k4 - 80
	m.G0 = e
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	U = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k6 == 3 {
		goto aT
	}
aU:
	eU = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(ls)+68))
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt+172)))
	if eV == lu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8594558
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if eB == 0 {
		goto aW
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(eA)+60))
	bU = k7
	eC = eB << 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	y = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if y != 0 {
		goto aY
	}
aZ:
	eD = 4
	eE = eC - eD
	if eE != 0 {
		bU = bU + eD
		eC = eE
		goto aX
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608364
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	goto aU
a0:
	a7 = y & -1048576
	k9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if k9 != 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eF)+8))))
	if la != 0 {
		goto a1
	}
	eG = a7 - -64
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eG+int32(uint32(y)>>6)&16380-256)))))
	eH = int32(uint32(y) >> 3)
	if int32(uint32(lf)>>(uint(eH)%32))&1 != 0 {
		goto g
	}
	eI = 1
	eJ = eH&131071 + eI
	lg = 0
	lh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eG+int32(uint32(eJ)>>3)&32764-256)))))
	if int32(uint32(lh)>>(uint(eJ)%32))&eI == lg {
		goto g
	}
	eK = 7
	li = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(li<<2)+uint32(_consts[1])))
	if uint32(eK) <= uint32(eL) {
		goto a2
	}
	eM = eL
a3:
	m.StepsLeft = b - 1
	Fn3593(m, eM|y)
	a = m.M
	b = m.StepsLeft
g:
	V = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	bW = V & -1048576
	lj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if lj != 0 {
		goto n
	}
	eN = bW - -64
	lk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eN+int32(uint32(V)>>6)&16380-256)))))
	eO = int32(uint32(V) >> 3)
	if int32(uint32(lk)>>(uint(eO)%32))&1 != 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	ll = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+8))))
	if ll != 0 {
		goto a4
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if lp == 1 {
		goto n
	}
	eS = 1
	eT = eO&131071 + eS
	lq = 0
	lr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eN+int32(uint32(eT)>>3)&32764-256)))))
	if int32(uint32(lr)>>(uint(eT)%32))&eS == lq {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3593(m, V)
	a = m.M
	b = m.StepsLeft
n:
	goto X
aY:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+839)))
	if k8&1 == 0 {
		goto a0
	}
	goto aZ
a1:
	lb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(lb)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto g
	}
	lc = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	le = *(*int32)(unsafe.Add(a, uint32(ld<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, lc, y, le)
	a = m.M
	b = m.StepsLeft
	goto g
a2:
	eM = eK
	goto a3
a4:
	lm = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	eP = 7
	eQ = V & eP
	if eQ == eP {
		goto a5
	}
	eR = eQ
a6:
	m.StepsLeft = b - 1
	Fn3508(m, lm, V&-8, eR)
	a = m.M
	b = m.StepsLeft
	goto X
a5:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln<<2)+uint32(_consts[1])))
	eR = lo
	goto a6
a7:
	if ab != 0 {
		goto a8
	}
	kF = aI
a9:
	uH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	uI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uI
	m.G0 = e + 80
	m.StepsLeft = b
	return kF
ba:
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch eW {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		e0 = aI
	case 3:
		goto bd
	}
be:
	e2 = eU
	e3 = e0
bf:
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bZ = Fn1061(m, 2496)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = bZ
s:
	c5 = 0
	if aO == c5 {
		ab = c5
		goto Y
	}
	m.StepsLeft = b - 1
	oG = Fn3836(m, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, oG)
	a = m.M
	b = m.StepsLeft
	ab = c5
Y:
	goto a7
bi:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if l0 != eV {
		goto bi
	}
	goto ba
Z:
	g4 = 8530192
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV+40)))
	m.StepsLeft = b - 1
	g5 = Fn927(m, oW)
	a = m.M
	b = m.StepsLeft
	oX = *(*int32)(unsafe.Add(a, _consts[2]))
	if oX < 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	oY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	g6 = oY
bk:
	oZ = *(*int32)(unsafe.Add(a, _consts[3]))
	o0 = *(*int32)(unsafe.Add(a, _consts[4]))
	o1 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if o1 == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	o2 = Fn1018(m, g4)
	a = m.M
	b = m.StepsLeft
	c7 = 25925896
	m.StepsLeft = b - 1
	o3 = Fn985(m, g4, o2, 1, c7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, c7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, c7)
	a = m.M
	b = m.StepsLeft
bl:
	m.StepsLeft = b - 1
	o4 = Fn1018(m, g5)
	a = m.M
	b = m.StepsLeft
	g7 = 25925896
	m.StepsLeft = b - 1
	o5 = Fn985(m, g5, o4, 1, g7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, g7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = o0
	*(*int32)(unsafe.Add(a, _consts[3])) = oZ
	if base.B2i32(g6 == 0) == 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	g0 = 8530256
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK+40)))
	m.StepsLeft = b - 1
	g1 = Fn927(m, oL)
	a = m.M
	b = m.StepsLeft
	oM = *(*int32)(unsafe.Add(a, _consts[2]))
	if oM < 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	oN = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	g2 = oN
bp:
	oO = *(*int32)(unsafe.Add(a, _consts[3]))
	oP = *(*int32)(unsafe.Add(a, _consts[4]))
	oQ = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if oQ == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	oR = Fn1018(m, g0)
	a = m.M
	b = m.StepsLeft
	c6 = 25925896
	m.StepsLeft = b - 1
	oS = Fn985(m, g0, oR, 1, c6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, c6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, c6)
	a = m.M
	b = m.StepsLeft
bq:
	m.StepsLeft = b - 1
	oT = Fn1018(m, g1)
	a = m.M
	b = m.StepsLeft
	g3 = 25925896
	m.StepsLeft = b - 1
	oU = Fn985(m, g1, oT, 1, g3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, g3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = oP
	*(*int32)(unsafe.Add(a, _consts[3])) = oO
	if base.B2i32(g2 == 0) == 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600180
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	oJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oJ+40))) = fN
	goto aa
bv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613106
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	gZ = 0
	oH = m.G0
	bq = oH - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(bq))) = gZ
	m.StepsLeft = b - 1
	oI = Fn10873(m, 8584077, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = oI
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	fg = Fn1061(m, 1232)
	a = m.M
	b = m.StepsLeft
	if fg == 0 {
		goto bx
	}
	c = fg
by:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	lX = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lY
	uJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uN
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ba
	if ba != 0 {
		goto bz
	}
bA:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bb
	if bb != 0 {
		goto bB
	}
bC:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+52)))
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(l4)
	l5 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(t)
	cc = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = t
	fi = 25457524
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fi
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = W + 1816
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(W)+1820))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fk
	*(*int32)(unsafe.Add(a, uint32(fk))) = cc
	*(*int32)(unsafe.Add(a, uint32(W)+1820)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = t
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bR
	ev = 27
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25457236
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(t)
	cd = c + 156
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cd
	l6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(l6)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fi
	fl = *(*int32)(unsafe.Add(a, uint32(W)+1820))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fl
	*(*int32)(unsafe.Add(a, uint32(fl))) = cd
	*(*int32)(unsafe.Add(a, uint32(W)+1820)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = bR
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25457300
	fm = c + 280
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l7 = m.G0
	an = l7 - 16
	m.G0 = an
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+800)))
	if l8 == t {
		goto ac
	}
	uO = *(*int64)(unsafe.Add(a, uint32(ai)+792))
	uP = *(*int64)(unsafe.Add(a, uint32(ai)+784))
	aH = uO
	ew = uP
bD:
	kJ = 26
	kK = 23
	kL = ew<<(uint(kK)%64) ^ ew
	kM = 17
	a6 = int64(uint64(aH)>>(uint(kJ)%64)) ^ int64(uint64(kL)>>(uint(kM)%64)) ^ aH ^ kL
	*(*int64)(unsafe.Add(a, uint32(ai)+784)) = a6
	*(*int64)(unsafe.Add(a, uint32(fm))) = aH + a6
	kN = aH<<(uint(kK)%64) ^ aH
	kO = int64(uint64(kN)>>(uint(kM)%64)) ^ int64(uint64(a6)>>(uint(kJ)%64)) ^ kN ^ a6
	*(*int64)(unsafe.Add(a, uint32(ai)+792)) = kO
	*(*int64)(unsafe.Add(a, uint32(fm)+8)) = kO + a6
	fn = 16
	m.G0 = an + fn
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ce
	base.MemoryFill(m, c+304, ce, int32(260))
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = ce
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(c)+564)) = ex
	*(*int64)(unsafe.Add(a, uint32(c)+572)) = ex
	*(*int64)(unsafe.Add(a, uint32(c)+580)) = ex
	mb = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = mb
	i = c + 564
	fo = 4096
	mc = m.G0
	aJ = mc - fn
	m.G0 = aJ
	md = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if md != 0 {
		goto ad
	}
bE:
	mg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if mg != 0 {
		goto bF
	}
bG:
	mj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if mj != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = fo
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fo
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = ci
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ci
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ci
	m.G0 = aJ + 16
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = -7949429977212349612
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = 6484529801256027507
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = f
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+688)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = f
	bS = 27
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+648)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = bS
	*(*uint8)(unsafe.Add(a, uint32(c)+736)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+788)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+796)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+824)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+836)) = uint8(k)
	mm = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(c)+784)) = uint16(mm)
	uQ = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+776)) = uQ
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+838)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = k
	fD = 1
	mn = base.B2i32(fC == 5) | base.B2i32(fD<<(uint(fC)%32)&28 != k)
	*(*uint8)(unsafe.Add(a, uint32(c)+837)) = uint8(mn)
	*(*int64)(unsafe.Add(a, uint32(c)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+952)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+959)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+964)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+872)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+928)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = k
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+848)) = cj
	*(*int64)(unsafe.Add(a, uint32(c)+972)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+980)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+996)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+988)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+1004)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+1012)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = 25456496
	*(*int64)(unsafe.Add(a, uint32(c)+1020)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+972)) = 25456524
	*(*int32)(unsafe.Add(a, uint32(c)+980)) = 25456556
	*(*int32)(unsafe.Add(a, uint32(c)+996)) = 25456612
	*(*int32)(unsafe.Add(a, uint32(c)+988)) = 25456584
	*(*int32)(unsafe.Add(a, uint32(c)+1004)) = 25456640
	*(*int32)(unsafe.Add(a, uint32(c)+1012)) = 25456668
	*(*int64)(unsafe.Add(a, uint32(c)+1028)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1020)) = 25456696
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = 25456724
	*(*int64)(unsafe.Add(a, uint32(c)+1036)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+1044)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = 25456752
	*(*int64)(unsafe.Add(a, uint32(c)+1052)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1044)) = 25456780
	*(*int64)(unsafe.Add(a, uint32(c)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1052)) = 25456812
	*(*int64)(unsafe.Add(a, uint32(c)+1068)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = 25456840
	*(*int64)(unsafe.Add(a, uint32(c)+1076)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = 25456868
	*(*int64)(unsafe.Add(a, uint32(c)+1084)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1076)) = 25456900
	*(*int64)(unsafe.Add(a, uint32(c)+1092)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1084)) = 25456928
	*(*int64)(unsafe.Add(a, uint32(c)+1100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1092)) = 25456960
	*(*int64)(unsafe.Add(a, uint32(c)+1108)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 25456988
	*(*int64)(unsafe.Add(a, uint32(c)+1116)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = 25457016
	*(*int64)(unsafe.Add(a, uint32(c)+1124)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = 25457044
	*(*int64)(unsafe.Add(a, uint32(c)+1132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1124)) = 25457072
	*(*int64)(unsafe.Add(a, uint32(c)+1140)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = 25457100
	*(*int64)(unsafe.Add(a, uint32(c)+1148)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 25457128
	*(*int64)(unsafe.Add(a, uint32(c)+1156)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1148)) = 25457160
	*(*int64)(unsafe.Add(a, uint32(c)+1168)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+1156)) = 25457192
	*(*int32)(unsafe.Add(a, uint32(c)+1224)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1164)) = c + 1176
	mo = *(*int32)(unsafe.Add(a, uint32(cj)+704))
	*(*int32)(unsafe.Add(a, uint32(cj)+704)) = mo + fD
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	fE = Fn1044(m, w)
	a = m.M
	b = m.StepsLeft
	if fE == k {
		goto bJ
	}
	mw = m.G1
	*(*int32)(unsafe.Add(a, uint32(mw+40))) = fE
	goto aa
ae:
	m.StepsLeft = b - 1
	fc = Fn1061(m, 104)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		goto bK
	}
	h = fc
bL:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	lN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ah
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = fe
	kG = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = kG
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 30
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ah
	lO = fb & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(lO)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = lN
	*(*int64)(unsafe.Add(a, uint32(h)+76)) = kG
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = h + 72
	ff = h + 92
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = ff
	*(*uint8)(unsafe.Add(a, uint32(h)+88)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = 65536
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = ff
	p = h
	q = h
	B = ah
	am = b7
	goto ab
af:
	if b5 != 0 {
		goto bM
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	fb = lE
	ah = b6
	b7 = b4
	goto ae
bb:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+836))
	if e1 == 0 {
		goto bN
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	fb = lv
	ah = e1
	b7 = 0
	goto ae
ag:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if eZ != 0 {
		b4 = eU
		b5 = bY
		b6 = eZ
		goto af
	}
	e0 = bY
	goto be
bd:
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bY = eX
	eY = eX
	goto ag
bc:
	bY = aI
	eY = l2 + 8
	goto ag
bN:
	e2 = 2
	e3 = aI
	goto bf
bg:
	m.StepsLeft = b - 1
	z = Fn3835(m, bZ, lw, e2)
	a = m.M
	b = m.StepsLeft
	e4 = 0
	m.StepsLeft = b - 1
	e5 = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if e5 == e4 {
		goto bO
	}
	v = e5
bP:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = z + 1816
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+1820))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e7
	e8 = v + 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = b1
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(v))) = 25457384
	*(*int32)(unsafe.Add(a, uint32(z)+1820)) = e8
	b2 = v
bQ:
	A = *(*int32)(unsafe.Add(a, uint32(z)+1856))
	*(*int32)(unsafe.Add(a, uint32(z)+1856)) = b2
	if A != 0 {
		goto bR
	}
	fa = b2
bS:
	if fa != 0 {
		b4 = z
		b5 = e3
		b6 = z
		goto af
	}
	goto bh
bO:
	b0 = 0
	m.StepsLeft = b - 1
	e6 = Fn3834(m, z, b0, 56, b0)
	a = m.M
	b = m.StepsLeft
	if e6 == b0 {
		b2 = e4
		goto bQ
	}
	v = e6
	goto bP
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if e9 != 0 {
		goto bT
	}
bU:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if lA != 0 {
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if b3 == A+4 {
		goto ah
	}
	lB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(lB))) = b3
	lC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = lC
ah:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, uint32(z)+1856))
	fa = lD
	goto bS
bT:
	lx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	lz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lx)+48)), base.Ui32(int32(8)<<(uint(32-ly)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
	goto bU
bM:
	p = 0
	q = b5
	B = b6
	am = b4
	goto ab
bK:
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fd = 0
	b8 = 104
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG+172)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+112))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+968))
	if lJ != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3511(m, lF+832)
	a = m.M
	b = m.StepsLeft
	switch fd {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	if b9 == 0 {
		aO = b7
		goto s
	}
	h = b9
	goto bL
ai:
	goto bY
t:
	b9 = 0
	goto ai
u:
	if a8 != 0 {
		b9 = a8
		goto ai
	}
	if l0 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto t
bV:
	m.StepsLeft = b - 1
	lM = Fn1061(m, b8)
	a = m.M
	b = m.StepsLeft
	a8 = lM
	goto u
bX:
	m.StepsLeft = b - 1
	lL = Fn1064(m, fd, b8)
	a = m.M
	b = m.StepsLeft
	a8 = lL
	goto u
bW:
	m.StepsLeft = b - 1
	lK = Fn1063(m, b8, 1)
	a = m.M
	b = m.StepsLeft
	a8 = lK
	goto u
aj:
	if p == 0 {
		aO = am
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	gS = 0
	if base.B2i32(c2 == p+72)|base.B2i32(c2 == gS) == gS {
		goto bZ
	}
b0:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if bp != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	aO = am
	goto s
bx:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fh = 0
	ca = 1232
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ+172)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+112))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+968))
	if lT != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3511(m, lP+832)
	a = m.M
	b = m.StepsLeft
	switch fh {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	if cb == 0 {
		goto aj
	}
	c = cb
	goto by
ak:
	goto b6
v:
	cb = 0
	goto ak
w:
	if a9 != 0 {
		cb = a9
		goto ak
	}
	if l0 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto v
b3:
	m.StepsLeft = b - 1
	lW = Fn1061(m, ca)
	a = m.M
	b = m.StepsLeft
	a9 = lW
	goto w
b5:
	m.StepsLeft = b - 1
	lV = Fn1064(m, fh, ca)
	a = m.M
	b = m.StepsLeft
	a9 = lV
	goto w
b4:
	m.StepsLeft = b - 1
	lU = Fn1063(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	a9 = lU
	goto w
bz:
	lZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = lZ + 1
	goto bA
bB:
	l3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l3 + 1
	goto bC
b7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn943(m, an)
	a = m.M
	b = m.StepsLeft
	kH = *(*int64)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn943(m, an)
	a = m.M
	b = m.StepsLeft
	kI = *(*int64)(unsafe.Add(a, uint32(an)))
	if kH|kI == 0 {
		goto ac
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+800)))
	if l9 != 0 {
		goto b7
	}
	ma = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+800)) = uint8(ma)
	aH = kI
	ew = kH
	goto bD
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = fp
	fr = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	if fr != 0 {
		goto b8
	}
	fs = fq
b9:
	if fs == 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, cf)
	a = m.M
	b = m.StepsLeft
	mf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if mf != 0 {
		goto ad
	}
	goto bE
b8:
	m.StepsLeft = b - 1
	Fn2133(m, fr)
	a = m.M
	b = m.StepsLeft
	me = *(*int32)(unsafe.Add(a, uint32(i)))
	fs = me
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto cb
bF:
	aK = c + 572
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ft
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fu
	if fv != 0 {
		goto cd
	}
	fw = fu
ce:
	if fw == 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, cg)
	a = m.M
	b = m.StepsLeft
	mi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if mi != 0 {
		goto cc
	}
	goto bG
cd:
	m.StepsLeft = b - 1
	Fn2133(m, fv)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(aK)))
	fw = mh
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto cg
bH:
	aL = c + 580
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = fx
	fz = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = fy
	if fz != 0 {
		goto ci
	}
	fA = fy
cj:
	if fA == 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ch)
	a = m.M
	b = m.StepsLeft
	ml = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ml != 0 {
		goto ch
	}
	goto bI
ci:
	m.StepsLeft = b - 1
	Fn2133(m, fz)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(aL)))
	fA = mk
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	goto cl
cm:
	if p == 0 {
		goto cn
	}
co:
	fM = g + 5304
	m.StepsLeft = b - 1
	fN = Fn1044(m, fM)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		goto bu
	}
	mD = *(*int32)(unsafe.Add(a, uint32(q)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if uint32(mD) < uint32(mE+1) {
		goto cp
	}
cq:
	if p == 0 {
		goto al
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(B)+1760))
	n7 = *(*int32)(unsafe.Add(a, uint32(B)+1756))
	if uint32(n7+1) <= uint32(n6) {
		goto al
	}
	al = B + 1752
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if cQ != B+1764 {
		goto cr
	}
	gD = 0
	m.StepsLeft = b - 1
	cR = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if cR == gD {
		aN = gD
		goto o
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gE = n8 << 2
	if gE != 0 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	aN = 1
o:
	if aN == 0 {
		goto x
	}
al:
	if am == 0 {
		goto am
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(g)+948))
	oa = *(*int32)(unsafe.Add(a, uint32(g)+944))
	if uint32(oa+1) <= uint32(n9) {
		goto am
	}
	m.StepsLeft = b - 1
	ob = Fn11123(m, g+940, 1, 8)
	a = m.M
	b = m.StepsLeft
	if ob == 0 {
		goto x
	}
am:
	oc = *(*int32)(unsafe.Add(a, uint32(q)+60))
	od = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(oc+od<<2))) = c
	oe = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = oe + 1
	if p != 0 {
		goto cu
	}
cv:
	if am == 0 {
		goto an
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)+940))
	oj = *(*int32)(unsafe.Add(a, uint32(g)+944))
	*(*int32)(unsafe.Add(a, uint32(oi+oj<<2))) = am
	ok = *(*int32)(unsafe.Add(a, uint32(g)+944))
	*(*int32)(unsafe.Add(a, uint32(g)+944)) = ok + 1
	if eW != 0 {
		goto an
	}
	ol = *(*int32)(unsafe.Add(a, uint32(g)+836))
	if ol != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(g)+836)) = B
an:
	cU = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	gJ = bm & 128
	om = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	gK = bm & 15
	if gK == cU {
		cW = cU
		cX = cU
		goto y
	}
	gL = m.G1
	bn = gL + 52
	on = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if on != gM&1073741823 {
		c0 = 63
		goto z
	}
	if bm&3 != 1 {
		goto ao
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if gN == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = gN - 1
	c1 = 0
cw:
	if c1 == 0 {
		ab = c
		goto Y
	}
	oq = m.G1
	*(*int32)(unsafe.Add(a, uint32(oq+40))) = c1
	goto Z
cx:
	mx = m.G1
	*(*int32)(unsafe.Add(a, uint32(mx+40))) = cs
	goto Z
bJ:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if mp != 1 {
		goto cy
	}
cz:
	mr = -2147483648
	ck = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[15])), uint32(mr))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	fF = bc & 128
	ms = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fG = bc & 15
	if fG == ck {
		cm = ck
		cn = ck
		goto A
	}
	fH = m.G1
	bd = fH + 52
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if mt != fI&1073741823 {
		cr = 63
		goto B
	}
	if bc&3 != 1 {
		goto ap
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if fJ == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = fJ - 1
	cs = 0
cA:
	if cs != 0 {
		goto cx
	}
	goto cm
cy:
	mq = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(mq)
	goto cz
B:
	cs = cr
	goto cA
A:
	co = w + 4
cB:
	bT++
	if bT&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	mu = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(co))), base.Ui32(cp), base.Ui32(cm)))
	if cp != mu {
		goto cB
	}
	cq = 0
	if base.B2i32(fG == cq)|base.B2i32(fF == cq) == cq {
		goto cC
	}
cD:
	be = 0
	if base.B2i32(ms == be)&base.B2i32(be <= cp) != 0 {
		cr = be
		goto B
	}
	mv = base.AtomicNotify(m, co, int32(0), int32(1))
	cr = be
	goto B
ap:
	if fF != 0 {
		goto cE
	}
cF:
	fK = fI << 1 & (bc << 29) >> 31 & 2147483647
	fL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cl
	if cl == fH+124 {
		cm = fK
		cn = bd
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(cl-4))) = fL
	cm = fK
	cn = bd
	goto A
cE:
	*(*int32)(unsafe.Add(a, uint32(bd)+80)) = w + 16
	goto cF
cC:
	*(*int32)(unsafe.Add(a, uint32(cn)+80)) = 0
	goto cD
cn:
	my = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if my == 0 {
		goto bw
	}
	mz = *(*int32)(unsafe.Add(a, uint32(q)+60))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+836)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+836)))
	if mB != mC {
		goto bv
	}
	goto co
x:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gR = Fn1046(m, fM)
	a = m.M
	b = m.StepsLeft
	if gR != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	os = Fn5498(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, os)
	a = m.M
	b = m.StepsLeft
	goto aj
cp:
	r = q + 56
	ct = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ct != q+72 {
		goto cH
	}
	m.StepsLeft = b - 1
	aM = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if aM != 0 {
		goto cI
	}
	bj = 0
	cK = 8
	nF = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nF+172)))
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	nG = *(*int32)(unsafe.Add(a, uint32(gp)+68))
	if gn != nG {
		cL = bj
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(gn)+112))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+968))
	if nI != 0 {
		cL = bj
		goto C
	}
	m.StepsLeft = b - 1
	Fn3511(m, gp+832)
	a = m.M
	b = m.StepsLeft
	switch bj {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if cP == 0 {
		goto x
	}
	goto cq
c:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	cP = 1
	goto D
E:
	cP = 0
	goto D
cM:
	if aj != 0 {
		ak = aj
		goto c
	}
	nT = *(*int32)(unsafe.Add(a, uint32(r)))
	gv = 0
	nU = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nU+172)))
	gx = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(gx)+68))
	if gw != nV {
		cN = gv
		goto F
	}
	nW = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+968))
	if nX != 0 {
		cN = gv
		goto F
	}
	m.StepsLeft = b - 1
	Fn3511(m, gx+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto cN
	case 1:
		goto cO
	case 2:
		goto cP
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bf != 0 {
		goto cQ
	}
	ao = 1
cR:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = ao << 2
	m.StepsLeft = b - 1
	aj = Fn1064(m, ct, bg)
	a = m.M
	b = m.StepsLeft
	fQ = base.B2i32(uint32(ao) <= uint32(cv))
	if fQ|base.B2i32(aj == 0) != 0 {
		goto cM
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	mF = 48
	mG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	mH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+48)), base.Ui32((ao-cv)<<2)))
	mI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	fR = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if uint32(mI) < uint32(fR) {
		ak = aj
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	mJ = *(*int32)(unsafe.Add(a, uint32(fS)+968))
	if mJ != 0 {
		ak = aj
		goto c
	}
	fT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	fU = *(*int32)(unsafe.Add(a, uint32(J)+68))
	if fU == -1 {
		goto cS
	}
	cw = fU
cT:
	if uint32(fT) < uint32(cw) {
		ak = aj
		goto c
	}
	K = fS + 832
	mK = 5
	mL = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(mL+172)))
	mM = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+968))
	if mN != 0 {
		goto G
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	fV = 0
	*(*uint16)(unsafe.Add(a, uint32(K)+2349)) = uint16(fV)
	fW = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+2348)) = uint8(fW)
	*(*uint8)(unsafe.Add(a, uint32(K)+2351)) = uint8(fV)
	*(*int64)(unsafe.Add(a, uint32(K)+2340)) = base.I64_extend_i32_u(fT) | base.I64_extend_i32_u(cw)<<32
	if mO == fW {
		goto cU
	}
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+2316)) = uint8(m5)
	m6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+3196))))
	if m6 != 99 {
		goto G
	}
cV:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+3196)), uint32(mK))
	m7 = *(*int32)(unsafe.Add(a, uint32(K)))
	cC = *(*int32)(unsafe.Add(a, uint32(m7)+68))
	m8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cC)+1260)), base.Ui32(int32(2))))
	m9 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cC)+1276)), uint32(m9))
	m.StepsLeft = b - 1
	Fn7353(m, cC)
	a = m.M
	b = m.StepsLeft
G:
	ak = aj
	goto c
cQ:
	if 268435455 < uint32(bf) {
		goto E
	}
	cu = 1
	fO = 3
	fP = bf << (uint(fO) % 32)
	ao = bf<<(uint(cu)%32) | base.B2i32(uint32(fO) < uint32(cu<<(uint(0-base.I32_clz(fP-cu))%32)-fP))
	goto cR
cS:
	cw = fR
	goto cT
cU:
	mP = *(*int32)(unsafe.Add(a, uint32(K)))
	cy = *(*int32)(unsafe.Add(a, uint32(mP)+68))
	if cy != cx {
		goto aq
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+968))
	if mR&-2 == 2 {
		goto aq
	}
	mS = *(*int32)(unsafe.Add(a, uint32(cy)+112))
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(mS)+3668)) = uint8(fX)
	bh = *(*int32)(unsafe.Add(a, uint32(cy)+112))
	mT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bh)+4020)), base.Ui32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bh)+944))
	if fY == 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bh)+940))
	fZ = fY << 2
	cA = fZ - 4
	f0 = 28
	if cA&f0 != f0 {
		goto cW
	}
	f5 = cz
cX:
	if uint32(cA) < 28 {
		goto ar
	}
	C = f5
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = *(*int32)(unsafe.Add(a, uint32(C)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(mV)+2316)) = uint8(X)
	mW = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*uint8)(unsafe.Add(a, uint32(mW)+2316)) = uint8(X)
	mX = *(*int32)(unsafe.Add(a, uint32(C+8)))
	*(*uint8)(unsafe.Add(a, uint32(mX)+2316)) = uint8(X)
	mY = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*uint8)(unsafe.Add(a, uint32(mY)+2316)) = uint8(X)
	mZ = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*uint8)(unsafe.Add(a, uint32(mZ)+2316)) = uint8(X)
	m0 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	*(*uint8)(unsafe.Add(a, uint32(m0)+2316)) = uint8(X)
	m1 = *(*int32)(unsafe.Add(a, uint32(C+24)))
	*(*uint8)(unsafe.Add(a, uint32(m1)+2316)) = uint8(X)
	m2 = *(*int32)(unsafe.Add(a, uint32(C+28)))
	*(*uint8)(unsafe.Add(a, uint32(m2)+2316)) = uint8(X)
	f6 = C + 32
	if f6 != cz+fZ {
		C = f6
		goto cY
	}
ar:
	m3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bh)+4020)), base.Ui32(int32(1))))
	m4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+3196))))
	if m4 == 99 {
		goto cV
	}
	goto G
aq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	cB = cz
	f1 = 0 - (int32(uint32(cA)>>2)+1)&7
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = *(*int32)(unsafe.Add(a, uint32(cB)))
	f2 = 1
	*(*uint8)(unsafe.Add(a, uint32(mU)+2316)) = uint8(f2)
	f3 = cB + 4
	f4 = f1 + f2
	if f4 != 0 {
		cB = f3
		f1 = f4
		goto cZ
	}
	f5 = f3
	goto cX
h:
	nR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gu = nR << 2
	if gu != 0 {
		goto c0
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ap
	cP = 1
	goto D
cI:
	na = 48
	nb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	nc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+48)), base.Ui32(int32(8))))
	nd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if uint32(nd) < uint32(f7) {
		ap = aM
		goto h
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(D)))
	ne = *(*int32)(unsafe.Add(a, uint32(f8)+968))
	if ne != 0 {
		ap = aM
		goto h
	}
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	ga = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if ga == -1 {
		goto c2
	}
	cD = ga
c3:
	if uint32(f9) < uint32(cD) {
		ap = aM
		goto h
	}
	L = f8 + 832
	nf = 5
	ng = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ng+172)))
	nh = *(*int32)(unsafe.Add(a, uint32(cE)+112))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+968))
	if ni != 0 {
		goto H
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	gb = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+2349)) = uint16(gb)
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+2348)) = uint8(gc)
	*(*uint8)(unsafe.Add(a, uint32(L)+2351)) = uint8(gb)
	*(*int64)(unsafe.Add(a, uint32(L)+2340)) = base.I64_extend_i32_u(f9) | base.I64_extend_i32_u(cD)<<32
	if nj == gc {
		goto c4
	}
	nA = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2316)) = uint8(nA)
	nB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+3196))))
	if nB != 99 {
		goto H
	}
c5:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(L)+3196)), uint32(nf))
	nC = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(nC)+68))
	nD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cJ)+1260)), base.Ui32(int32(2))))
	nE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cJ)+1276)), uint32(nE))
	m.StepsLeft = b - 1
	Fn7353(m, cJ)
	a = m.M
	b = m.StepsLeft
H:
	ap = aM
	goto h
c2:
	cD = f7
	goto c3
c4:
	nk = *(*int32)(unsafe.Add(a, uint32(L)))
	cF = *(*int32)(unsafe.Add(a, uint32(nk)+68))
	if cF != cE {
		goto as
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cE)+112))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+968))
	if nm&-2 == 2 {
		goto as
	}
	nn = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(nn)+3668)) = uint8(gd)
	bi = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	no = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bi)+4020)), base.Ui32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+944))
	if ge == 0 {
		goto at
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bi)+940))
	gf = ge << 2
	cH = gf - 4
	gg = 28
	if cH&gg != gg {
		goto c6
	}
	gl = cG
c7:
	if uint32(cH) < 28 {
		goto at
	}
	E = gl
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = *(*int32)(unsafe.Add(a, uint32(E)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(nq)+2316)) = uint8(Y)
	nr = *(*int32)(unsafe.Add(a, uint32(E+4)))
	*(*uint8)(unsafe.Add(a, uint32(nr)+2316)) = uint8(Y)
	ns = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*uint8)(unsafe.Add(a, uint32(ns)+2316)) = uint8(Y)
	nt = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*uint8)(unsafe.Add(a, uint32(nt)+2316)) = uint8(Y)
	nu = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*uint8)(unsafe.Add(a, uint32(nu)+2316)) = uint8(Y)
	nv = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*uint8)(unsafe.Add(a, uint32(nv)+2316)) = uint8(Y)
	nw = *(*int32)(unsafe.Add(a, uint32(E+24)))
	*(*uint8)(unsafe.Add(a, uint32(nw)+2316)) = uint8(Y)
	nx = *(*int32)(unsafe.Add(a, uint32(E+28)))
	*(*uint8)(unsafe.Add(a, uint32(nx)+2316)) = uint8(Y)
	gm = E + 32
	if gm != cG+gf {
		E = gm
		goto c8
	}
at:
	ny = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi)+4020)), base.Ui32(int32(1))))
	nz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+3196))))
	if nz == 99 {
		goto c5
	}
	goto H
as:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	cI = cG
	gh = 0 - (int32(uint32(cH)>>2)+1)&7
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(cI)))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(np)+2316)) = uint8(gi)
	gj = cI + 4
	gk = gh + gi
	if gk != 0 {
		cI = gj
		gh = gk
		goto c9
	}
	gl = gj
	goto c7
I:
	if bk == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	nM = 48
	nN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+48))))
	nO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Z)+48)), base.Ui32(int32(8))))
	nP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+48))))
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	if uint32(nP) < uint32(gq) {
		goto J
	}
	gr = *(*int32)(unsafe.Add(a, uint32(Z)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gr)+968))
	if nQ != 0 {
		goto J
	}
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+48))))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	if gt == -1 {
		goto da
	}
	cM = gt
db:
	if uint32(gs) < uint32(cM) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3485(m, gr+832, Z, 5, gs, cM)
	a = m.M
	b = m.StepsLeft
J:
	ap = bk
	goto h
C:
	bk = cL
	goto I
cJ:
	m.StepsLeft = b - 1
	nL = Fn1061(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = nL
	goto C
cL:
	m.StepsLeft = b - 1
	nK = Fn1064(m, bj, cK)
	a = m.M
	b = m.StepsLeft
	bk = nK
	goto I
cK:
	m.StepsLeft = b - 1
	nJ = Fn1063(m, cK, 1)
	a = m.M
	b = m.StepsLeft
	bk = nJ
	goto I
da:
	cM = gq
	goto db
c0:
	nS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	base.MemoryCopy(m, ap, nS, gu)
	goto c1
K:
	gy = 0
	if fQ|base.B2i32(aq == gy) == gy {
		goto dc
	}
	if aq != 0 {
		ak = aq
		goto c
	}
	goto E
F:
	aq = cN
	goto K
cN:
	m.StepsLeft = b - 1
	n0 = Fn1061(m, bg)
	a = m.M
	b = m.StepsLeft
	cN = n0
	goto F
cP:
	m.StepsLeft = b - 1
	nZ = Fn1064(m, ct, bg)
	a = m.M
	b = m.StepsLeft
	aq = nZ
	goto K
cO:
	m.StepsLeft = b - 1
	nY = Fn1063(m, bg, 1)
	a = m.M
	b = m.StepsLeft
	aq = nY
	goto K
dc:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	n1 = 48
	n2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+48))))
	n3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aa)+48)), base.Ui32((ao-cv)<<2)))
	n4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+48))))
	gz = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	if uint32(n4) < uint32(gz) {
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aa)))
	n5 = *(*int32)(unsafe.Add(a, uint32(gA)+968))
	if n5 != 0 {
		goto L
	}
	gB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+48))))
	gC = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	if gC == -1 {
		goto dd
	}
	cO = gC
de:
	if uint32(gB) < uint32(cO) {
		goto L
	}
	m.StepsLeft = b - 1
	Fn3485(m, gA+832, aa, 5, gB, cO)
	a = m.M
	b = m.StepsLeft
L:
	ak = aq
	goto c
dd:
	cO = gz
	goto de
au:
	gH = 0
	m.StepsLeft = b - 1
	gI = Fn1064(m, cQ, cT<<2)
	a = m.M
	b = m.StepsLeft
	if gI == gH {
		aN = gH
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(al))) = gI
	aN = 1
	goto o
df:
	cS = 1
	gF = 3
	gG = bl << (uint(gF) % 32)
	cT = bl<<(uint(cS)%32) | base.B2i32(uint32(gF) < uint32(cS<<(uint(0-base.I32_clz(gG-cS))%32)-gG))
	goto au
cr:
	bl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bl == 0 {
		cT = 1
		goto au
	}
	if uint32(bl) <= 268435455 {
		goto df
	}
	aN = 0
	goto o
cs:
	base.MemoryCopy(m, cR, cQ, gE)
	goto ct
cu:
	of = *(*int32)(unsafe.Add(a, uint32(B)+1752))
	og = *(*int32)(unsafe.Add(a, uint32(B)+1756))
	*(*int32)(unsafe.Add(a, uint32(of+og<<2))) = p
	oh = *(*int32)(unsafe.Add(a, uint32(B)+1756))
	*(*int32)(unsafe.Add(a, uint32(B)+1756)) = oh + 1
	goto cv
z:
	c1 = c0
	goto cw
y:
	gQ = g + 5308
dg:
	bT++
	if bT&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	oo = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gQ))), base.Ui32(cY), base.Ui32(cW)))
	if cY != oo {
		goto dg
	}
	cZ = 0
	if base.B2i32(gK == cZ)|base.B2i32(gJ == cZ) == cZ {
		goto dh
	}
di:
	bo = 0
	if base.B2i32(om == bo)&base.B2i32(bo <= cY) != 0 {
		c0 = bo
		goto z
	}
	op = base.AtomicNotify(m, gQ, int32(0), int32(1))
	c0 = bo
	goto z
ao:
	if gJ != 0 {
		goto dj
	}
dk:
	gO = gM << 1 & (bm << 29) >> 31 & 2147483647
	gP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(gP))) = cV
	if cV == gL+124 {
		cW = gO
		cX = bn
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cV-4))) = gP
	cW = gO
	cX = bn
	goto y
dj:
	*(*int32)(unsafe.Add(a, uint32(bn)+80)) = g + 5320
	goto dk
dh:
	*(*int32)(unsafe.Add(a, uint32(cX)+80)) = 0
	goto di
cG:
	or = m.G1
	*(*int32)(unsafe.Add(a, uint32(or+40))) = gR
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	ot = *(*int32)(unsafe.Add(a, uint32(p)+56))
	ou = *(*int32)(unsafe.Add(a, uint32(p)+68))
	ov = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ot)+48)), base.Ui32(ou<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	gT = 32 - ow
	gU = int32(1) << (uint(gT) % 32)
	gV = gU
	c3 = 0
	c4 = gU << 2
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c3+bp)))
	if uint32(ox) < 2 {
		goto av
	}
	ar = bp + c4
	gW = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	switch gW {
	case 0, 4:
		goto dm
	default:
	}
	oy = *(*int32)(unsafe.Add(a, uint32(ar+40)))
	oz = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	oA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(oy)+48)), base.Ui32(oz<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, gW)
	a = m.M
	b = m.StepsLeft
dm:
	gX = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	if gX == 0 {
		goto av
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ar+16))))
	oD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(oB)+48)), base.Ui32(int32(12)<<(uint(32-oC)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, gX)
	a = m.M
	b = m.StepsLeft
av:
	gY = gV - 1
	if gY != 0 {
		gV = gY
		c3 = c3 + 4
		c4 = c4 + 56
		goto dl
	}
	oE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	oF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(oE)+48)), base.Ui32(int32(60)<<(uint(gT)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto b2
bo:
	g2 = 0
	goto bp
br:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bs
bj:
	g6 = 0
	goto bk
bm:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bn
a8:
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	o7 = *(*int32)(unsafe.Add(a, uint32(ab)+792))
	*(*int32)(unsafe.Add(a, uint32(ab)+792)) = o7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ab
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o6
	o8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c8
	g8 = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(g8)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 18691697672193
	br = e - -64
	o9 = m.G0
	N = o9 - 16
	m.G0 = N
	c9 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+8)))
	if g9 == g8 {
		goto dn
	}
	F = g9
do:
	switch F {
	case 0, 9, 10, 11:
		goto dp
	case 1:
		goto dq
	case 2, 3, 4:
		ac = 0
		ad = F
		goto b
	case 5, 6, 7:
		goto dr
	default:
	case 13, 14, 15:
		goto ds
	case 17, 18, 19:
		goto dt
	case 21, 22, 23:
		goto du
	case 25, 26, 27:
		hb = F
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
M:
	uF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uG
	kF = eu
	goto a9
i:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = as
	kD = 0
	if as != 0 {
		goto dv
	}
	kE = 0
dw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = kE
	if et == 0 {
		eu = kD
		goto M
	}
	uE = *(*int32)(unsafe.Add(a, uint32(et)+792))
	*(*int32)(unsafe.Add(a, uint32(et)+792)) = uE - 1
	eu = kD
	goto M
dx:
	rg = *(*int32)(unsafe.Add(a, uint32(e)+60))
	iG = *(*int32)(unsafe.Add(a, uint32(rg+56)))
	*(*int32)(unsafe.Add(a, uint32(iG)+836)) = aU
	aw = *(*int32)(unsafe.Add(a, uint32(aU&-1048576)))
	if aw != 0 {
		goto dy
	}
dz:
	aV = 0
	rr = m.G0
	iR = 16
	u = rr - iR
	m.G0 = u
	rs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	bD = Fn3408(m, rs+996, iR, aV, aV)
	a = m.M
	b = m.StepsLeft
	if bD == aV {
		goto dA
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = iS
	*(*int64)(unsafe.Add(a, uint32(bD))) = 0
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u + 4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(u))) = 25487784
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ru
	m.StepsLeft = b - 1
	ay = Fn3396(m, l0, 40)
	a = m.M
	b = m.StepsLeft
	if ay == iS {
		aW = aV
		goto ax
	}
	rv = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay))), uint32(rv))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 0
	rw = 12
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(rw)
	rx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay))), uint32(rx))
	aW = ay
ax:
	ry = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rz
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aW
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = rA
	if aW == 0 {
		goto dB
	}
	rB = *(*int32)(unsafe.Add(a, uint32(e)+60))
	rC = *(*int32)(unsafe.Add(a, uint32(rB+56)))
	*(*int32)(unsafe.Add(a, uint32(rC)+832)) = aW
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = dJ
	rD = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(rD)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 1
	aX = e - -64
	rE = m.G0
	R = rE - 16
	m.G0 = R
	dK = *(*int32)(unsafe.Add(a, _consts[18]))
	if dK == dJ {
		goto ay
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	rH = *(*int32)(unsafe.Add(a, uint32(rG+56)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	if dK != rI {
		goto ay
	}
	m.StepsLeft = b - 1
	rJ = Fn5435(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	bE = rJ
dC:
	m.G0 = R + 16
	if bE == 0 {
		aB = dJ
		goto N
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2+56)))
	*(*int32)(unsafe.Add(a, uint32(i3)+844)) = bE
	az = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)))
	if az == 0 {
		aB = i2
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = i3 + 844
	aA = az + 128
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+273)))
	if rQ != 1 {
		goto p
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+256))
	i5 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if i5 != 0 {
		goto dD
	}
dE:
	i9 = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if i9 != 0 {
		goto dF
	}
dG:
	rV = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if rV != 0 {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = 0
	rX = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	rZ = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if uint32(rY) < uint32(rZ) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3388(m, az, 20)
	a = m.M
	b = m.StepsLeft
p:
	r0 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	aB = r0
N:
	r1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	r2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	r4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	r6 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aB
	if aB == 0 {
		goto i
	}
	jd = e + 12
	je = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	r7 = *(*int32)(unsafe.Add(a, uint32(je)+8))
	if r7 != 0 {
		goto dJ
	}
	jf = 1
	m.StepsLeft = b - 1
	r8 = Fn6632(m, l0, jd, jf, jf)
	a = m.M
	b = m.StepsLeft
	if r8 == 0 {
		goto i
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	sa = *(*int32)(unsafe.Add(a, uint32(r9+56)))
	jg = sa
dK:
	sb = *(*int32)(unsafe.Add(a, uint32(jg)+16))
	if sb == 0 {
		goto dL
	}
dM:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	sd = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	ji = *(*int32)(unsafe.Add(a, uint32(sd+56)))
	se = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	dN = 0
	m.StepsLeft = b - 1
	jj = Fn5881(m, l0, 25377512, jh, se, dN, dN)
	a = m.M
	b = m.StepsLeft
	if jj == dN {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ji)+876)) = jj
	sf = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+839)) = uint8(sf)
	sg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e - -64
	sh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = sh
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sg
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	si = *(*int32)(unsafe.Add(a, uint32(jk)+676))
	if si != 0 {
		goto dN
	}
	km = jk
dO:
	t4 = *(*int32)(unsafe.Add(a, uint32(km)+708))
	if t4 != 0 {
		goto dP
	}
dQ:
	uy = *(*int32)(unsafe.Add(a, uint32(e)+64))
	uz = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uz
	es = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = as
	if as != 0 {
		goto dR
	}
	kC = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = kC
	if es != 0 {
		goto dT
	}
dU:
	uC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eu = uC
	goto M
dV:
	if bt != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto i
b:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hd == hc {
		da = hc
		goto az
	}
	he = 0
	pb = *(*int32)(unsafe.Add(a, uint32(hd)+24))
	if pb == he {
		da = he
		goto az
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if pc&128 != 0 {
		goto dY
	}
	hf = 1
dZ:
	da = hf
az:
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	pe = *(*int32)(unsafe.Add(a, _consts[18]))
	pf = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	hg = Fn5881(m, l0, l1, pd, pe, ac, pf)
	a = m.M
	b = m.StepsLeft
	hh = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = hg
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + 4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = hi
	if hg != 0 {
		goto d0
	}
	hl = hi
	hm = hh
	bt = c8
d1:
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl
	m.G0 = N + 16
	goto dV
dr:
	ac = 2
	ad = F
	goto b
aw:
	ac = 16
	ad = hb
	goto b
dn:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if 16 < uint32(ha) {
		hb = 25
		goto aw
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[19]))))
	F = pa
	goto do
du:
	ac = 12
	ad = F
	goto b
dt:
	ac = 8
	ad = F
	goto b
dq:
	ac = 7
	ad = F
	goto b
ds:
	ac = 6
	ad = F
	goto b
dp:
	ac = 4
	ad = F
	goto b
dY:
	hf = 2
	goto dZ
d0:
	hj = 1
	pg = *(*int32)(unsafe.Add(a, uint32(br)))
	if pg != 0 {
		bs = hj
		goto O
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hk == 0 {
		goto aA
	}
	ph = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	if ph == 0 {
		goto aA
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if pi&16 == 0 {
		bs = hj
		goto O
	}
aA:
	if c9 == 0 {
		goto d2
	}
	pj = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	bs = pj & 1
O:
	m.StepsLeft = b - 1
	pk = Fn1633(m, l0, (ad+da)&255, bs, N+12, c9)
	a = m.M
	b = m.StepsLeft
	pl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hl = pm
	hm = pl
	bt = pk
	goto d1
d2:
	bs = 0
	goto O
dW:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bt
	pn = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = e + 52
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = pn
	m.StepsLeft = b - 1
	hn = Fn1061(m, 1040)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		goto d3
	}
	dd = bt
	ae = hn
d4:
	hp = 0
	base.MemoryFill(m, ae, hp, int32(936))
	hq = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(ae)+944)) = uint16(hq)
	kP = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(ae)+936)) = kP
	*(*int64)(unsafe.Add(a, uint32(ae)+946)) = kP
	*(*uint16)(unsafe.Add(a, uint32(ae)+954)) = uint16(hq)
	base.MemoryFill(m, ae+956, hp, int32(81))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bv = *(*int32)(unsafe.Add(a, uint32(de)+72))
	*(*int32)(unsafe.Add(a, uint32(de)+72)) = dd
	df = de + 72
	at = *(*int32)(unsafe.Add(a, uint32(dd&-1048576)))
	if at != 0 {
		goto d5
	}
	if bv == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bv&-1048576)))
	if aP == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = df
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+273)))
	if pI != 1 {
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(aP)+156))
	if df == pJ {
		goto d6
	}
	G = aP + 128
	pK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if pK == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hB = -2
	di = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	hC = di * -480352335
	if uint32(hC) <= 1 {
		goto d7
	}
	bx = hC & hB
d8:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	hE = int32(uint32(bx) >> (uint(hD) % 32))
	hF = hE << 2
	hG = aQ + hF
	dj = *(*int32)(unsafe.Add(a, uint32(hG)))
	if dj == 0 {
		goto a
	}
	hH = 32 - hD
	if aQ != 0 {
		goto d9
	}
	hI = 0
ea:
	hJ = aQ + hI<<2
	if bx == dj&-2 {
		goto eb
	}
ec:
	hK = -1
	hL = int32(int64(hK<<(uint(hH)%32)) ^ int64(hK))
	hM = hL & (hE + 1)
	hN = aQ + hM<<2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hO == 0 {
		goto a
	}
	dk = 2
	dl = hO
	dm = hM
	hP = hN
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == dl&-2 {
		goto ee
	}
ef:
	hQ = (dk + dm) & hL
	hR = aQ + hQ<<2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if hS != 0 {
		dk = dk + 1
		dl = hS
		dm = hQ
		hP = hR
		goto ed
	}
a:
	hW = e + 60
	hX = *(*int32)(unsafe.Add(a, uint32(e)+60))
	hY = hX & -1048576
	pS = *(*int32)(unsafe.Add(a, uint32(hY)))
	if pS != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(hY)+32))
	pT = 48
	pU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	pV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(O)+48)), base.Ui32(int32(1040))))
	pW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+60))
	if uint32(pW) < uint32(hZ) {
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(O)))
	pX = *(*int32)(unsafe.Add(a, uint32(h0)+968))
	if pX != 0 {
		goto d
	}
	h1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	h2 = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if h2 == -1 {
		goto eg
	}
	dp = h2
eh:
	if uint32(h1) < uint32(dp) {
		goto d
	}
	P = h0 + 832
	pY = 5
	pZ = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(pZ+172)))
	p0 = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+968))
	if p1 != 0 {
		goto d
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	h3 = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+2349)) = uint16(h3)
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+2348)) = uint8(h4)
	*(*uint8)(unsafe.Add(a, uint32(P)+2351)) = uint8(h3)
	*(*int64)(unsafe.Add(a, uint32(P)+2340)) = base.I64_extend_i32_u(h1) | base.I64_extend_i32_u(dp)<<32
	if p2 == h4 {
		goto ei
	}
	qj = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+2316)) = uint8(qj)
	qk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+3196))))
	if qk != 99 {
		goto d
	}
ej:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+3196)), uint32(pY))
	ql = *(*int32)(unsafe.Add(a, uint32(P)))
	dv = *(*int32)(unsafe.Add(a, uint32(ql)+68))
	qm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dv)+1260)), base.Ui32(int32(2))))
	qn = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dv)+1276)), uint32(qn))
	m.StepsLeft = b - 1
	Fn7353(m, dv)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(hX+56))) = base.I64_extend_i32_u(ae)
	bA = 0
	qo = m.G0
	j = qo - 32
	m.G0 = j
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	dw = Fn5881(m, l0, 25511608, qp, bA, 4, bA)
	a = m.M
	b = m.StepsLeft
	ig = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ig
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dw
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ih
	if dw != 0 {
		goto ek
	}
	iD = ih
	aU = bA
	iE = ig
el:
	*(*int32)(unsafe.Add(a, uint32(iE))) = iD
	m.G0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aU
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iF
	if aU != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = iF
em:
	re = *(*int32)(unsafe.Add(a, uint32(e)+52))
	rf = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(re))) = rf
	goto dX
d3:
	po = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ho = 0
	db = 1040
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp+172)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+112))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+968))
	if ps != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3511(m, po+832)
	a = m.M
	b = m.StepsLeft
	switch ho {
	case 0:
		goto en
	case 1:
		goto eo
	case 2:
		goto ep
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	if dc == 0 {
		goto em
	}
	pw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dd = pw
	ae = dc
	goto d4
aB:
	goto eq
P:
	dc = 0
	goto aB
Q:
	if bu != 0 {
		dc = bu
		goto aB
	}
	if l0 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto P
en:
	m.StepsLeft = b - 1
	pv = Fn1061(m, db)
	a = m.M
	b = m.StepsLeft
	bu = pv
	goto Q
ep:
	m.StepsLeft = b - 1
	pu = Fn1064(m, ho, db)
	a = m.M
	b = m.StepsLeft
	bu = pu
	goto Q
eo:
	m.StepsLeft = b - 1
	pt = Fn1063(m, db, 1)
	a = m.M
	b = m.StepsLeft
	bu = pt
	goto Q
d5:
	if bv != 0 {
		goto er
	}
es:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = df
	au = at + 128
	hr = e - -64
	py = int32(*(*uint8)(unsafe.Add(a, uint32(at)+273)))
	if py != 1 {
		goto q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bw = *(*int32)(unsafe.Add(a, uint32(at)+256))
	ht = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if ht != 0 {
		goto et
	}
eu:
	hx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if hx != 0 {
		goto ev
	}
ew:
	pD = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if pD != 0 {
		goto ex
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = 0
	pF = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if uint32(pG) < uint32(pH) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3388(m, at, 20)
	a = m.M
	b = m.StepsLeft
q:
	goto a
er:
	px = *(*int32)(unsafe.Add(a, uint32(bv&-1048576)))
	if px != 0 {
		goto a
	}
	goto es
ez:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	pz = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	dg = pz
	hu = ht << 2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dg)))
	if uint32(hs-pA) <= 1048575 {
		goto q
	}
	hv = 4
	hw = hu - hv
	if hw != 0 {
		dg = dg + hv
		hu = hw
		goto eA
	}
	goto eu
ev:
	pB = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	dh = pB
	hy = hx << 2
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(hs-pC) <= 1048575 {
		goto q
	}
	hz = 4
	hA = hy - hz
	if hA != 0 {
		dh = dh + hz
		hy = hA
		goto eB
	}
	goto ew
ex:
	m.StepsLeft = b - 1
	pE = Fn1535(m, au, at+156)
	a = m.M
	b = m.StepsLeft
	if pE == 0 {
		goto ez
	}
	goto ey
d6:
	*(*int32)(unsafe.Add(a, uint32(aP)+156)) = 0
	goto a
d7:
	bx = hB
	goto d8
d9:
	hI = int32(1) << (uint(hH) % 32)
	goto ea
aC:
	if uint32(dn) < 2 {
		goto a
	}
	if dn&1 != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
eD:
	pO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hU = 1
	hV = pO - hU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = hV
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	pQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if pQ != 0 {
		goto eE
	}
	by = 0
eF:
	if base.B2i32(uint32(by) < 5)|base.B2i32(uint32(int32(uint32(by)>>2)) < uint32(hV)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pR = Fn1135(m, G, int32(uint32(by)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
eb:
	pL = *(*int32)(unsafe.Add(a, uint32(hF+hJ)))
	if pL == di {
		dn = dj
		do = hG
		goto aC
	}
	goto ec
ee:
	pM = *(*int32)(unsafe.Add(a, uint32(hJ+dm<<2)))
	if pM == di {
		dn = dl
		do = hP
		goto aC
	}
	goto ef
eC:
	hT = 1
	*(*int32)(unsafe.Add(a, uint32(do))) = hT
	pN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = pN + hT
	goto eD
eE:
	by = hU << (uint(32-pP) % 32)
	goto eF
eg:
	dp = hZ
	goto eh
ei:
	p3 = *(*int32)(unsafe.Add(a, uint32(P)))
	dr = *(*int32)(unsafe.Add(a, uint32(p3)+68))
	if dr != dq {
		goto aD
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+968))
	if p5&-2 == 2 {
		goto aD
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(p6)+3668)) = uint8(h5)
	bz = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	p7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bz)+4020)), base.Ui32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+944))
	if h6 == 0 {
		goto aE
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bz)+940))
	h7 = h6 << 2
	dt = h7 - 4
	h8 = 28
	if dt&h8 != h8 {
		goto eG
	}
	id = ds
eH:
	if uint32(dt) < 28 {
		goto aE
	}
	H = id
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(H)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(p9)+2316)) = uint8(af)
	qa = *(*int32)(unsafe.Add(a, uint32(H+4)))
	*(*uint8)(unsafe.Add(a, uint32(qa)+2316)) = uint8(af)
	qb = *(*int32)(unsafe.Add(a, uint32(H+8)))
	*(*uint8)(unsafe.Add(a, uint32(qb)+2316)) = uint8(af)
	qc = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*uint8)(unsafe.Add(a, uint32(qc)+2316)) = uint8(af)
	qd = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*uint8)(unsafe.Add(a, uint32(qd)+2316)) = uint8(af)
	qe = *(*int32)(unsafe.Add(a, uint32(H+20)))
	*(*uint8)(unsafe.Add(a, uint32(qe)+2316)) = uint8(af)
	qf = *(*int32)(unsafe.Add(a, uint32(H+24)))
	*(*uint8)(unsafe.Add(a, uint32(qf)+2316)) = uint8(af)
	qg = *(*int32)(unsafe.Add(a, uint32(H+28)))
	*(*uint8)(unsafe.Add(a, uint32(qg)+2316)) = uint8(af)
	ie = H + 32
	if ie != ds+h7 {
		H = ie
		goto eI
	}
aE:
	qh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bz)+4020)), base.Ui32(int32(1))))
	qi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+3196))))
	if qi == 99 {
		goto ej
	}
	goto d
aD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	du = ds
	h9 = 0 - (int32(uint32(dt)>>2)+1)&7
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(du)))
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(p8)+2316)) = uint8(ia)
	ib = du + 4
	ic = h9 + ia
	if ic != 0 {
		du = ib
		h9 = ic
		goto eJ
	}
	id = ib
	goto eH
ek:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = qq
	*(*int32)(unsafe.Add(a, uint32(j))) = l0 + 12
	qr = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	ii = int32(uint32(qr)>>6) & 31
	if uint32(ii) <= 16 {
		goto eK
	}
	ij = 25
eL:
	m.StepsLeft = b - 1
	s = Fn1633(m, l0, ij&255, 1, j+20, 0)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto eM
	}
	iC = bA
eN:
	ra = *(*int32)(unsafe.Add(a, uint32(j)))
	rb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	rd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	iD = rd
	aU = iC
	iE = rc
	goto el
eK:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[19]))))
	ij = qs
	goto eL
eM:
	aR = *(*int32)(unsafe.Add(a, uint32(hW)))
	if aR != 0 {
		goto eO
	}
eP:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = -523986010112
	aS = 1
	in = 24
	ey = *(*int64)(unsafe.Add(a, uint32(j+in)))
	*(*int64)(unsafe.Add(a, uint32(s+in))) = ey
	if uint64(ey) < 18446743571198377984 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ey)&-1048576)))
	if n == 0 {
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if io != s {
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(aS) < uint32(av) {
		goto eQ
	}
	qC = *(*int32)(unsafe.Add(a, uint32(n)+196))
	iq = qC + av
	if uint32(iq) < uint32(aS) {
		goto R
	}
	dy = 2
	dz = iq
eR:
	if uint32(aS) < uint32(av) {
		goto eS
	}
	dA = av
eT:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = dA
	if uint32(dy) < uint32(dz) {
		goto eU
	}
	ir = dy
eV:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = ir - dA
eW:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	bB = *(*int32)(unsafe.Add(a, uint32(hW)))
	qI = *(*int32)(unsafe.Add(a, uint32(bB)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+6)))
	if qL&2 != 0 {
		goto eX
	}
	dB = bB
eY:
	*(*int64)(unsafe.Add(a, uint32(s+32))) = base.I64_extend_i32_u(dB) | -498216206336
	l = *(*int32)(unsafe.Add(a, uint32(dB&-1048576)))
	if l == 0 {
		goto j
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if iu != s {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if 3 <= uint32(aT) {
		goto eZ
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l)+196))
	iv = qO + aT
	if uint32(iv) < 2 {
		goto S
	}
	dC = iv
e0:
	iw = 2
	if uint32(iw) <= uint32(aT) {
		goto e1
	}
	dD = aT
e2:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = dD
	ix = 3
	if uint32(dC) <= uint32(ix) {
		goto e3
	}
	iy = dC
e4:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = iy - dD
j:
	q9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iC = q9
	goto eN
eO:
	if aR != 0 {
		goto e5
	}
	kQ = -532575944704
e6:
	*(*int64)(unsafe.Add(a, uint32(s+16))) = kQ
	if aR == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(aR&-1048576)))
	if o == 0 {
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if ik != s {
		goto e7
	}
	qt = *(*int32)(unsafe.Add(a, uint32(o)+192))
	switch qt {
	case 0:
		goto e8
	case 1:
		goto e9
	default:
	}
e7:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if qw != 1 {
		goto f
	}
	qx = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if qx != 0 {
		goto f
	}
	if ik != 0 {
		goto fa
	}
fb:
	*(*int64)(unsafe.Add(a, uint32(o)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = s
	qz = *(*int32)(unsafe.Add(a, uint32(o)+172))
	qA = *(*int32)(unsafe.Add(a, uint32(o)+184))
	if uint32(qz) < uint32(qA) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 21)
	a = m.M
	b = m.StepsLeft
f:
	goto eP
e5:
	kQ = base.I64_extend_i32_u(aR) | -498216206336
	goto e6
fc:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	il = 1
	if uint32(dx) <= uint32(il) {
		goto fd
	}
	im = dx
fe:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = im
	goto f
e8:
	qv = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dx = qv
	goto aF
e9:
	qu = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dx = qu + 1
	goto aF
fd:
	im = il
	goto fe
fa:
	m.StepsLeft = b - 1
	qy = Fn1126(m, o+160, o+188)
	a = m.M
	b = m.StepsLeft
	if qy == 0 {
		goto fc
	}
	goto fb
ff:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto eW
R:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if qD != 1 {
		goto e
	}
	qE = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if qE != 0 {
		goto e
	}
	if io != 0 {
		goto fg
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = s
	qG = *(*int32)(unsafe.Add(a, uint32(n)+172))
	qH = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(qG) < uint32(qH) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
	goto e
eQ:
	ip = 2
	if uint32(ip) < uint32(av) {
		goto R
	}
	qB = *(*int32)(unsafe.Add(a, uint32(n)+196))
	dy = ip
	dz = qB + av
	goto eR
eS:
	dA = aS
	goto eT
eU:
	ir = dz
	goto eV
fg:
	m.StepsLeft = b - 1
	qF = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if qF == 0 {
		goto ff
	}
	goto fh
eX:
	qM = *(*int32)(unsafe.Add(a, uint32(bB+56)))
	is = *(*int32)(unsafe.Add(a, uint32(qM)+840))
	if is != 0 {
		goto fi
	}
	it = bB
fj:
	dB = it
	goto eY
fi:
	it = is
	goto fj
S:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if qP != 1 {
		goto j
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if qQ != 0 {
		goto j
	}
	if iu != 0 {
		goto fk
	}
fl:
	*(*int64)(unsafe.Add(a, uint32(l)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = s
	qS = *(*int32)(unsafe.Add(a, uint32(l)+172))
	qT = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(qS) < uint32(qT) {
		goto j
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+272)))
	if qU == 0 {
		goto fm
	}
fn:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+256))
	iA = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	qX = *(*int32)(unsafe.Add(a, uint32(iA)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+968))
	if qY == 3 {
		goto aG
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(Q)+204))
	if qZ != 99 {
		goto aG
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q)+208)) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	dE = q1 - 1
	iB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(iB) <= uint32(dE) {
		goto fo
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2+dE<<2)))
	*(*int32)(unsafe.Add(a, uint32(Q)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(Q))) = q3 - -1048576
	q4 = *(*int32)(unsafe.Add(a, uint32(iA)))
	dF = *(*int32)(unsafe.Add(a, uint32(q4)+68))
	q5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dF)+1260)), base.Ui32(int32(1))))
	q6 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dF)+1276)), uint32(q6))
	m.StepsLeft = b - 1
	Fn7353(m, dF)
	a = m.M
	b = m.StepsLeft
aG:
	goto j
eZ:
	if aT != 3 {
		goto S
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l)+196))
	dC = qN + 3
	goto e0
e1:
	dD = iw
	goto e2
e3:
	iy = ix
	goto e4
fp:
	q7 = m.G0
	ag = q7 - 1056
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 8579281
	dG = ag + 32
	m.StepsLeft = b - 1
	Fn3720(m, dG, 8452071, ag+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ag))) = dG
	q8 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn973(m, q8, 8631474, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dG
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	m.StepsLeft = b - 1
	qR = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		goto fp
	}
	goto fl
fm:
	iz = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+272)) = uint8(iz)
	qV = *(*int32)(unsafe.Add(a, uint32(l)+252))
	qW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(qV)+2284)), base.Ui32(iz)))
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn10874(m, dE, iB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = iG + 836
	ax = aw + 128
	iH = e - -64
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+273)))
	if rh != 1 {
		goto r
	}
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+256))
	iJ = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if iJ != 0 {
		goto fq
	}
fr:
	iN = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if iN != 0 {
		goto fs
	}
ft:
	rm = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if rm != 0 {
		goto fu
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = 0
	ro = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	rq = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if uint32(rp) < uint32(rq) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3388(m, aw, 20)
	a = m.M
	b = m.StepsLeft
r:
	goto dz
fw:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	ri = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	dH = ri
	iK = iJ << 2
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if uint32(iI-rj) <= 1048575 {
		goto r
	}
	iL = 4
	iM = iK - iL
	if iM != 0 {
		dH = dH + iL
		iK = iM
		goto fx
	}
	goto fr
fs:
	rk = *(*int32)(unsafe.Add(a, uint32(bC)+80))
	dI = rk
	iO = iN << 2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(iI-rl) <= 1048575 {
		goto r
	}
	iP = 4
	iQ = iO - iP
	if iQ != 0 {
		dI = dI + iP
		iO = iQ
		goto fy
	}
	goto ft
fu:
	m.StepsLeft = b - 1
	rn = Fn1535(m, ax, aw+156)
	a = m.M
	b = m.StepsLeft
	if rn == 0 {
		goto fw
	}
	goto fv
dA:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u + 4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = rt
	aW = aV
	goto ax
dB:
	aB = 0
	goto N
fz:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if iT == 45 {
		goto fA
	}
	aY = iT
fB:
	if base.B2i32(28 <= uint32(aY))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(aY)%32))&1 == 0) != 0 {
		goto fz
	}
	iU = 0
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	rL = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[23])))
	m.StepsLeft = b - 1
	iV = Fn5881(m, l0, 25377512, rK, dK, rL, iU)
	a = m.M
	b = m.StepsLeft
	iW = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = iV
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + 4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = iX
	if iV != 0 {
		goto fC
	}
	iZ = iU
	i0 = iX
	i1 = iW
fD:
	*(*int32)(unsafe.Add(a, uint32(i1))) = i0
	bE = iZ
	goto dC
fA:
	aY = 2
	goto fB
fC:
	rM = *(*int32)(unsafe.Add(a, uint32(aX)))
	iY = 0
	m.StepsLeft = b - 1
	rN = Fn1633(m, l0, aY, base.B2i32(rM != iY), R+12, iY)
	a = m.M
	b = m.StepsLeft
	rO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iZ = rN
	i0 = rP
	i1 = rO
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	rR = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	dL = rR
	i6 = i5 << 2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if uint32(i4-rS) <= 1048575 {
		goto p
	}
	i7 = 4
	i8 = i6 - i7
	if i8 != 0 {
		dL = dL + i7
		i6 = i8
		goto fF
	}
	goto dE
dF:
	rT = *(*int32)(unsafe.Add(a, uint32(bF)+80))
	dM = rT
	ja = i9 << 2
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = *(*int32)(unsafe.Add(a, uint32(dM)))
	if uint32(i4-rU) <= 1048575 {
		goto p
	}
	jb = 4
	jc = ja - jb
	if jc != 0 {
		dM = dM + jb
		ja = jc
		goto fG
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	rW = Fn1535(m, aA, az+156)
	a = m.M
	b = m.StepsLeft
	if rW == 0 {
		goto fE
	}
	goto dI
dJ:
	jg = je
	goto dK
dL:
	m.StepsLeft = b - 1
	sc = Fn6632(m, l0, jd, 2, 1)
	a = m.M
	b = m.StepsLeft
	if sc == 0 {
		goto i
	}
	goto dM
dN:
	sj = m.G0
	d = sj - 224
	m.G0 = d
	jl = e + 72
	sk = *(*int32)(unsafe.Add(a, uint32(jl)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sn)+40)))
	if so != 0 {
		goto aH
	}
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 32
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25355296
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 | 1
	jm = 56
	jn = d + jm
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jn
	jo = l0 + jm
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = jo
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jp = *(*int32)(unsafe.Add(a, uint32(sq)+676))
	if jp != 0 {
		goto fH
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	sY = *(*int32)(unsafe.Add(a, uint32(jX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+32))
	m.StepsLeft = b - 1
	a1 = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, jX, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a1
	if a1 != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ed = l0 + 1104
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ed == tW {
		goto fK
	}
fL:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ef = l0 + 1128
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ef == tX {
		goto fM
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
T:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25355276
	t1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	t2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t2
	kl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if kl == jn {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
aH:
	m.G0 = d + 224
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	km = t3
	goto dO
fO:
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if tY < 2 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	eh = l0 + 1104
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if eh == tZ {
		goto fP
	}
fQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ej = l0 + 1128
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ej == t0 {
		goto fR
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto T
fH:
	S = d + 40
	dO = jp
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = I & -1048576
	sr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if sr != 0 {
		goto k
	}
	jq = dP - -64
	ss = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jq+int32(uint32(I)>>6)&16380-256)))))
	jr = int32(uint32(I) >> 3)
	if int32(uint32(ss)>>(uint(jr)%32))&1 != 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+32))
	st = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dQ)+8))))
	if st != 0 {
		goto fU
	}
	sx = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	if sx == 1 {
		goto k
	}
	jv = 1
	jw = jr&131071 + jv
	sy = 0
	sz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jq+int32(uint32(jw)>>3)&32764-256)))))
	if int32(uint32(sz)>>(uint(jw)%32))&jv == sy {
		goto k
	}
	dR = 0
	sA = m.G0
	T = sA - 16
	m.G0 = T
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(dR)
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(dR)
	sB = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(sB+172)))
	if jx != 0 {
		goto fV
	}
	jA = dR
fW:
	dT = I & -1048576
	sC = *(*int32)(unsafe.Add(a, uint32(dT)))
	if sC == 0 {
		goto fX
	}
	sD = *(*int32)(unsafe.Add(a, uint32(I&-8-8)))
	jB = sD & -4
fY:
	sE = *(*int32)(unsafe.Add(a, uint32(jB)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+12))
	if sF != 1 {
		goto fZ
	}
	jD = jA
f0:
	if jD == 0 {
		goto aI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dU == 0 {
		goto aI
	}
	sK = 8
	sL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dU)+8))))
	sM = sL - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dU)+8)), uint32(sM))
aI:
	m.G0 = T + 16
k:
	jF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	sN = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if jF == sN {
		goto f1
	}
	jV = jF
f2:
	sW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(sW+jV<<2))) = I
	sX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = sX + 1
	jW = *(*int32)(unsafe.Add(a, uint32(dO)+184))
	if jW != 0 {
		dO = jW
		goto fT
	}
	goto fI
fU:
	su = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	js = 7
	jt = I & js
	if jt == js {
		goto f3
	}
	ju = jt
f4:
	m.StepsLeft = b - 1
	Fn3508(m, su, I&-8, ju)
	a = m.M
	b = m.StepsLeft
	goto k
f3:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv<<2)+uint32(_consts[1])))
	ju = sw
	goto f4
fV:
	dS = *(*int32)(unsafe.Add(a, uint32(jx)+76))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dS
	if dS != 0 {
		goto f5
	}
f6:
	jz = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(jz)
	jA = jz
	goto fW
f5:
	jy = 0
	m.StepsLeft = b - 1
	Fn1154(m, dS, 8495374, jy, T+8, 31, jy)
	a = m.M
	b = m.StepsLeft
	goto f6
f7:
	jE = 0
	m.StepsLeft = b - 1
	Fn10874(m, jE, jE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	jB = dT + 32
	goto fY
fZ:
	jC = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(jC)+3444))
	if sG == 0 {
		goto f7
	}
	sH = *(*int32)(unsafe.Add(a, uint32(jC)+3440))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	m.StepsLeft = b - 1
	Fn3524(m, sI, I)
	a = m.M
	b = m.StepsLeft
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	jD = sJ
	goto f0
f1:
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aZ == d+56 {
		a0 = 16
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bG == 0 {
		goto f8
	}
	if 268435455 < uint32(bG) {
		goto f9
	}
	dV = 1
	jG = 3
	jH = bG << (uint(jG) % 32)
	a0 = bG<<(uint(dV)%32) | base.B2i32(uint32(jG) < uint32(dV<<(uint(0-base.I32_clz(jH-dV))%32)-jH))
aJ:
	if d+56 == aZ {
		goto ga
	}
	jO = a0 << 2
	m.StepsLeft = b - 1
	jP = Fn1064(m, aZ, jO)
	a = m.M
	b = m.StepsLeft
	if jP != 0 {
		jS = jP
		goto aK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if dZ&1 == 0 {
		goto gb
	}
	jQ = dZ & -2
	sU = *(*int32)(unsafe.Add(a, uint32(jQ)+112))
	m.StepsLeft = b - 1
	jR = Fn5610(m, sU, 2, jO, aZ, jQ)
	a = m.M
	b = m.StepsLeft
	if jR != 0 {
		jS = jR
		goto aK
	}
	aC = 0
l:
	if aC == 0 {
		goto fO
	}
	sV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	jV = sV
	goto f2
f9:
	dW = *(*int32)(unsafe.Add(a, uint32(S)))
	if dW&1 != 0 {
		goto gc
	}
	sO = 1
	*(*uint8)(unsafe.Add(a, uint32(dW)+74)) = uint8(sO)
	aC = 0
	goto l
f8:
	a0 = 1
	goto aJ
gc:
	m.StepsLeft = b - 1
	Fn6732(m, dW&-2)
	a = m.M
	b = m.StepsLeft
	aC = 0
	goto l
aL:
	aC = jU
	goto l
aM:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = jT
	jU = 1
	goto aL
ga:
	jI = a0 << 2
	m.StepsLeft = b - 1
	jJ = Fn1061(m, jI)
	a = m.M
	b = m.StepsLeft
	if jJ == 0 {
		goto gd
	}
	dY = jJ
	jM = aZ
ge:
	sS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jN = sS << 2
	if jN != 0 {
		goto gf
	}
gg:
	jT = dY
	goto aM
gd:
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if dX&1 == 0 {
		goto gh
	}
	bH = 0
	jK = dX & -2
	sQ = *(*int32)(unsafe.Add(a, uint32(jK)+112))
	m.StepsLeft = b - 1
	jL = Fn5610(m, sQ, bH, jI, bH, jK)
	a = m.M
	b = m.StepsLeft
	if jL == bH {
		jU = bH
		goto aL
	}
	sR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dY = jL
	jM = sR
	goto ge
gh:
	sP = 1
	*(*uint8)(unsafe.Add(a, uint32(dX)+73)) = uint8(sP)
	aC = 0
	goto l
gf:
	base.MemoryCopy(m, dY, jM, jN)
	goto gg
aK:
	jT = jS
	goto aM
gb:
	sT = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ)+73)) = uint8(sT)
	aC = 0
	goto l
fJ:
	s0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if s0 == 0 {
		goto aN
	}
	a2 = l0 + 52
	d0 = l0 + 152
	jY = d + 96
	jZ = 0
	d1 = 0
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1+d1)))
	kR = *(*int64)(unsafe.Add(a, uint32(s2+72)))
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d2
	s3 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s3
	aD = base.I32_wrap_i64(kR)
	if kR&-4294967296 != -523986010112 {
		goto gj
	}
	d3 = d2
gk:
	*(*int32)(unsafe.Add(a, uint32(d))) = d3
	j0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kS = *(*int64)(unsafe.Add(a, uint32(j0+120)))
	if base.B2i32(kS&-4294967296 == -523986010112)|base.B2i32(kS&4294967295 == 0) != 0 {
		goto U
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	j2 = 0
	if base.B2i32(j1 == j2)|base.B2i32(d3 == j1) == j2 {
		goto gl
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s4 = *(*int32)(unsafe.Add(a, uint32(j0)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	bI = *(*int32)(unsafe.Add(a, uint32(s5)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(bI)+792))
	*(*int32)(unsafe.Add(a, uint32(bI)+792)) = s6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bI
	s7 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s7
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l0 + 12
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kT = *(*int64)(unsafe.Add(a, uint32(s9+120)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 140
	if kT&-4294967296 != -523986010112 {
		goto gm
	}
	j3 = 0
gn:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = j3
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = a2
	uR = int64(*(*uint32)(unsafe.Add(a, uint32(jl))))
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ta
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = uR | -498216206336
	m.StepsLeft = b - 1
	tb = Fn2488(m, aD, l0, d+128)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = -523986010112
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = tg
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+148)))
	kU = -498216206336
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = uS | kU
	j4 = d + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j4
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = d + 104
	kV = int64(*(*uint32)(unsafe.Add(a, uint32(aD)+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 208
	if kV == 0 {
		goto gq
	}
	kW = kV | kU
gr:
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = kW
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = j4
	th = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 172
	kX = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = kX
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = kX
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = jo
	j5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(j5)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 200
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = th
	uT = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = uT
	a3 = d + 152
	ti = *(*int32)(unsafe.Add(a, uint32(a3)))
	uU = *(*int64)(unsafe.Add(a, uint32(jY)))
	*(*int64)(unsafe.Add(a, uint32(ti-16))) = uU
	tj = *(*int32)(unsafe.Add(a, uint32(a3)))
	ez = *(*int64)(unsafe.Add(a, uint32(d+216)))
	*(*int64)(unsafe.Add(a, uint32(tj-8))) = ez
	if ez&-4294967296 != -498216206336 {
		goto V
	}
	d5 = base.I32_wrap_i64(ez)
	tk = *(*int32)(unsafe.Add(a, uint32(d5)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(tm)+6)))
	if tn&2 == 0 {
		goto V
	}
	kY = *(*int64)(unsafe.Add(a, uint32(jY)))
	if kY&-4294967296 != -498216206336 {
		goto m
	}
	d6 = base.I32_wrap_i64(kY)
	to = *(*int32)(unsafe.Add(a, uint32(d6)))
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	j6 = *(*int32)(unsafe.Add(a, uint32(tp)))
	if base.B2i32(j6 != 25515568)&base.B2i32(j6 != 25515592) != 0 {
		goto m
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(d6+16)))
	if kZ&96 != 0 {
		goto m
	}
	j7 = base.I32_wrap_i64(kZ)
	if j7&128|base.B2i32(j7&7 == 6) != 0 {
		goto m
	}
	k0 = int64(*(*uint32)(unsafe.Add(a, uint32(d6+32))))
	if k0 == 0 {
		goto m
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(k0))+8)))
	if tq&14 == 0 {
		goto V
	}
m:
	tr = *(*int32)(unsafe.Add(a, uint32(a3)))
	ts = *(*int32)(unsafe.Add(a, uint32(d5+56)))
	j8 = *(*int32)(unsafe.Add(a, uint32(ts)+840))
	if j8 != 0 {
		goto gs
	}
	j9 = d5
gt:
	*(*int64)(unsafe.Add(a, uint32(tr-8))) = base.I64_extend_i32_u(j9) | -498216206336
V:
	m.StepsLeft = b - 1
	ka = Fn5155(m, l0, a3, 0, j5)
	a = m.M
	b = m.StepsLeft
	if ka != 0 {
		goto gu
	}
gv:
	tu = *(*int32)(unsafe.Add(a, uint32(d)+172))
	tv = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(d)+208))
	tx = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(tw))) = tx
	if ka != 0 {
		goto gw
	}
gx:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = -523986010112
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 152
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ty
	m.StepsLeft = b - 1
	tz = Fn2500(m, aD, l0, d+160)
	a = m.M
	b = m.StepsLeft
	tA = *(*int32)(unsafe.Add(a, uint32(d)+152))
	tB = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tB
	kb = tz
gy:
	tC = *(*int32)(unsafe.Add(a, uint32(d)+88))
	tD = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	tF = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(d)+120))
	tH = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tH
	tI = *(*int32)(unsafe.Add(a, uint32(d)+140))
	tJ = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tJ
	if kb != 0 {
		d7 = 1
		goto aO
	}
gz:
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(kc < 2)|base.B2i32(kc == 3) != 0 {
		d7 = 0
		goto aO
	}
	m.StepsLeft = b - 1
	Fn2480(m, l0)
	a = m.M
	b = m.StepsLeft
	d7 = 1
aO:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d4
	if d4 != 0 {
		goto gA
	}
	kd = 0
gB:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = kd
	if d8 != 0 {
		goto gC
	}
gD:
	m.StepsLeft = b - 1
	Fn1990(m, d+20)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	d9 = l0 + 1104
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if d9 == tM {
		goto gE
	}
gF:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	eb = l0 + 1128
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if eb == tN {
		goto gG
	}
gH:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	tO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tP
aN:
	tT = *(*int32)(unsafe.Add(a, uint32(a1)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	m.StepsLeft = b - 1
	tV = m.T0[tU].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	goto T
gj:
	d3 = aD
	goto gk
U:
	tQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tR
	kg = jZ + 1
	tS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(kg) < uint32(tS) {
		jZ = kg
		d1 = d1 + 4
		goto gi
	}
	goto aN
gl:
	m.StepsLeft = b - 1
	Fn1990(m, d+20)
	a = m.M
	b = m.StepsLeft
	goto U
gm:
	j3 = base.I32_wrap_i64(kT)
	goto gn
gp:
	tc = *(*int32)(unsafe.Add(a, uint32(d)+120))
	td = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(tc))) = td
	te = *(*int32)(unsafe.Add(a, uint32(d)+140))
	tf = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(te))) = tf
	goto gz
gq:
	kW = -532575944704
	goto gr
gs:
	j9 = j8
	goto gt
gu:
	tt = *(*int32)(unsafe.Add(a, uint32(a3)))
	uV = *(*int64)(unsafe.Add(a, uint32(tt-16)))
	*(*int64)(unsafe.Add(a, uint32(d+112))) = uV
	goto gv
gw:
	uW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+116)))
	if uW<<32 == -523986010112 {
		kb = 1
		goto gy
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 506, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto gx
gA:
	tK = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	kd = tK
	goto gB
gC:
	tL = *(*int32)(unsafe.Add(a, uint32(d8)+792))
	*(*int32)(unsafe.Add(a, uint32(d8)+792)) = tL - 1
	goto gD
gE:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ea + 3936
	ke = *(*int32)(unsafe.Add(a, uint32(ea)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ke
	*(*int32)(unsafe.Add(a, uint32(ke))) = d9
	*(*int32)(unsafe.Add(a, uint32(ea)+3940)) = d9
	goto gF
gG:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ec + 3816
	kf = *(*int32)(unsafe.Add(a, uint32(ec)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = kf
	*(*int32)(unsafe.Add(a, uint32(kf))) = eb
	*(*int32)(unsafe.Add(a, uint32(ec)+3820)) = eb
	goto gH
fK:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ee + 3936
	kh = *(*int32)(unsafe.Add(a, uint32(ee)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = kh
	*(*int32)(unsafe.Add(a, uint32(kh))) = ed
	*(*int32)(unsafe.Add(a, uint32(ee)+3940)) = ed
	goto fL
fM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = eg + 3816
	ki = *(*int32)(unsafe.Add(a, uint32(eg)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ki
	*(*int32)(unsafe.Add(a, uint32(ki))) = ef
	*(*int32)(unsafe.Add(a, uint32(eg)+3820)) = ef
	goto fN
fP:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ei + 3936
	kj = *(*int32)(unsafe.Add(a, uint32(ei)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = kj
	*(*int32)(unsafe.Add(a, uint32(kj))) = eh
	*(*int32)(unsafe.Add(a, uint32(ei)+3940)) = eh
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ek + 3816
	kk = *(*int32)(unsafe.Add(a, uint32(ek)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = kk
	*(*int32)(unsafe.Add(a, uint32(kk))) = ej
	*(*int32)(unsafe.Add(a, uint32(ek)+3820)) = ej
	goto fS
dP:
	t5 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	aE = *(*int32)(unsafe.Add(a, uint32(t7)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(aE)+796))
	if t8 == 0 {
		goto gI
	}
gJ:
	uv = *(*int32)(unsafe.Add(a, uint32(e)+72))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	kB = *(*int32)(unsafe.Add(a, uint32(ux)+4))
	m.StepsLeft = b - 1
	Fn5621(m, kB+664, kB)
	a = m.M
	b = m.StepsLeft
	goto dQ
gI:
	t9 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bJ = t9 + 840
	ua = m.G0
	x = ua - 16
	m.G0 = x
	ub = *(*int32)(unsafe.Add(a, uint32(bJ)))
	el = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = el
	uc = 3
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(uc)
	ud = *(*int32)(unsafe.Add(a, uint32(el+776)))
	if ud == 0 {
		goto aP
	}
	ue = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ue&1 != 0 {
		goto aP
	}
	uf = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn6654(m, uf, x+4)
	a = m.M
	b = m.StepsLeft
aP:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = el
	ug = 3
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(ug)
	m.StepsLeft = b - 1
	Fn6653(m, x+4)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	uh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bK)+3188)), base.Ui32(int32(1))))
	kn = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	ko = kn << 2
	em = *(*int32)(unsafe.Add(a, uint32(bK)+108))
	if kn == 0 {
		en = em
		goto aQ
	}
	bL = em
	kp = ko
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bL)))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(ui)+16)))
	if uj != 1 {
		en = bL
		goto aQ
	}
	kq = 4
	kr = kp - kq
	if kr != 0 {
		bL = bL + kq
		kp = kr
		goto gK
	}
aR:
	um = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bK)+3188)), base.Ui32(int32(1))))
	un = *(*int32)(unsafe.Add(a, uint32(bJ)))
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	m.StepsLeft = b - 1
	Fn5686(m, uo)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + 16
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	up = *(*int32)(unsafe.Add(a, uint32(kv)+2312))
	kw = 1
	*(*int32)(unsafe.Add(a, uint32(kv)+2312)) = up + kw
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+864))
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+856)))
	if aF != 0 {
		goto gL
	}
	kx = 0
gM:
	eo = kx << 2
	ep = aF + eo
	bO = ep + eo
	if aF == 0 {
		goto gN
	}
	ur = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1 < uint32(ur) {
		bP = aF
		a4 = ep
		goto W
	}
	aG = aF + 4
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = aG + eo
	if uint32(bO) <= uint32(eq) {
		bP = aG
		a4 = eq
		goto W
	}
	us = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(us) < 2 {
		aG = aG + 4
		goto gO
	}
	bP = aG
	a4 = eq
W:
	if a4 != bO {
		goto gP
	}
gQ:
	*(*int32)(unsafe.Add(a, uint32(aE)+796)) = 1
	goto gJ
aQ:
	ks = ko + em
	if en == ks {
		goto aR
	}
	bM = en
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bM)))
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+6)) = uint8(kt)
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(kt)
	m.StepsLeft = b - 1
	Fn3841(m, uk, bJ, x+4)
	a = m.M
	b = m.StepsLeft
	ul = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ul)+2308))
	if bN != 0 {
		goto gS
	}
gT:
	ku = bM + 4
	if ku != ks {
		bM = ku
		goto gR
	}
	goto aR
gS:
	*(*int32)(unsafe.Add(a, uint32(bN)+140)) = 0
	k1 = 0
	*(*int64)(unsafe.Add(a, uint32(bN)+132)) = k1
	*(*int64)(unsafe.Add(a, uint32(bN)+124)) = k1
	goto gT
gL:
	kx = kw << (uint(32-uq) % 32)
	goto gM
gN:
	bP = 0
	a4 = ep
	goto W
gP:
	ky = bP
	er = a4
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ut)+160)) = 1
	kz = 4
	a5 = er + kz
	bQ = ky + kz
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bO) <= uint32(a5) {
		goto gW
	}
	kA = 4
	uu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(uu) < 2 {
		a5 = a5 + kA
		bQ = bQ + kA
		goto gV
	}
gW:
	if a5 != bO {
		ky = bQ
		er = a5
		goto gU
	}
	goto gQ
dR:
	uA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kC = uA
	goto dS
dT:
	uB = *(*int32)(unsafe.Add(a, uint32(es)+792))
	*(*int32)(unsafe.Add(a, uint32(es)+792)) = uB - 1
	goto dU
dv:
	uD = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kE = uD
	goto dw
}
func Fn2133(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	if l0 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l0 + 16
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		if c != 0 {
			if c != 0 {
				*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 16
				d = *(*int32)(unsafe.Add(b, uint32(c)))
				*(*int32)(unsafe.Add(b, uint32(c))) = 0
				if d != 0 {
					m.StepsLeft = a - 1
					Fn2133(m, d)
					b = m.M
					a = m.StepsLeft
				} else {
				}
				m.StepsLeft = a - 1
				Fn1062(m, c)
				b = m.M
				a = m.StepsLeft
			} else {
			}
		} else {
		}
		m.StepsLeft = a - 1
		Fn1062(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, eU, c, d, eV, eW, eX, eY, aq, eZ, e0, e1, e2, e3, bY, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, bZ, H, fc, fd, ar, as, fe, b0, b1 int32
	var at, au, b2, ff, b3, b4, b5, b6, b7, b8, f, g, fg, b9, fh, ca int32
	var fi, cb, fj, cc, fk, fl, fm, fn, cd, fo, ce, av, fp, fq, fr, cf int32
	var fs, cg, ft, T, U, fu, fv, fw, fx, fy, ch, fz, V, fA, aw, fB int32
	var fC, fD, ci, fE, cj, fF, fG, fH, fI, fJ, ck, fK, I, fL, fM, ax int32
	var fN, fO, fP, cl, fQ, cm, fR, fS, fT, fU, fV, cn, fW, J, fX, ay int32
	var fY, fZ, f0, co, f1, cp, f2, f3, k, i, az, f4, f5, W, f6, K int32
	var L, aA, X, cq, cr, f7, aB, f8, cs, ct, f9, ga, aC, o, gb, gc int32
	var gd, cu, ge, cv, gf, gg, aD, gh, gi, gj, aE, gk, cw, cx, aF, gl int32
	var cy, gm, aG, cz, aH, gn, gp, gq, aI, gr, cA, cB, aJ, gs, cC, gt int32
	var cD, Y, cE, gu, gv, cF, gw, gx, cG, gy, aK, cH, gz, gA, cI, gB int32
	var cJ, gC, gD, cK, Z, gE, gF, aL, gG, p, gH, gI, aM, gJ, cL, cM int32
	var aN, gK, cN, gL, aO, cO, aP, gM, gN, gO, aQ, gP, cP, cQ, aR, gQ int32
	var cR, gR, cS, aa, cT, gS, gT, cU, gU, gV, cV, gW, aS, cW, gX, gY int32
	var cX, gZ, cY, g0, g1, g2, g3, g4, aT, q, r, aU, g5, g6, g7, cZ int32
	var g8, c0, g9, ha, aV, hb, hc, hd, aW, he, c1, c2, aX, hf, c3, hg int32
	var aY, c4, aZ, hh, hi, hj, a0, hk, c5, c6, a1, hl, c7, hm, c8, a2 int32
	var hn, ho, hp, c9, hq, da, hr, hs, a3, ht, hu, hv, a4, hw, db, dc int32
	var a5, hx, dd, hy, a6, de, a7, hz, hA, hB, a8, hC, df, dg, a9, hD int32
	var dh, hE, di, ba, hF, hG, hH, dj, hI, dk, dl, dm, dn, bb, hJ, hK int32
	var hL, do, hM, hN, dp, bc, hO, hP, hQ, dq, hR, dr, hS, hT, ab, w int32
	var ds, dt, hU, bd, du, be, ac, dv, dw, hV, dx, hW, bf, dy, hX, dz int32
	var hY, bg, dA, s, hZ, h0, h1, dB, h2, N, h3, bh, h4, ad, h5, h6 int32
	var bi, h7, dC, dD, bj, bk, dE, h8, dF, dG, dH, dI, dJ, dK, x, bl int32
	var ae, h9, dL, ia, dM, ib, ic, dN, id, dO, af, dP, ie, ig, dQ, ih int32
	var ii, dR, ij, bm, dS, ik, il, dT, im, dU, in, io, ag, ah, ip, O int32
	var iq, ir, is, dV, it, ai, iu, bn, iv, iw, ix, bo, iy, dW, dX, bp int32
	var iz, dY, iA, dZ, bq, iB, iC, iD, d0, iE, d1, iF, iG, d2, l, iH int32
	var iI, iJ, iK, d3, iL, aj, iM, br, iN, iO, iP, iQ, iR, d4, iS, bs int32
	var iT, iU, bt, iV, iW, iX, iY, iZ, d5, i0, bu, i1, i2, bv, i3, i4 int32
	var i5, ak, i6, d6, i7, i8, d7, h, i9, ja, jb, jc, d8, jd, bw, je int32
	var jf, bx, jg, jh, ji, jj, jk, d9, jl, by, jm, bz, jn, jo, jp, jq int32
	var jr, ea, js, al, jt, ju, bA, jv, jw, jx, jy, jz, eb, jA, bB, jB int32
	var bC, jC, jD, jE, P, jF, ec, jG, jH, ed, j, jI, jJ, jK, t, jL int32
	var jM, ee, jN, jO, ef, jP, am, jQ, eg, jR, eh, jS, jT, ei, jU, y int32
	var jV, jW, ej, jX, ek, jY, jZ, el, j0, bD, j1, j2, em, j3, en, j4 int32
	var j5, eo, j6, u, j7, ep, j8, eq, j9, ka, er, kb, z, kc, es, A int32
	var kd, ke, kf, et, kg, bE, kh, ki, n, kj, kk, kl, km, eu, kn, bF int32
	var ko, bG, kp, kq, kr, ks, kt, ev, ku, bH, kv, kw, bI, kx, ky, kz int32
	var kA, kB, ew, kC, an, kD, bJ, kE, kF, kG, kH, kI, ex, kJ, ao, kK int32
	var kL, bK, kM, kN, kO, Q, kP, ey, kQ, kR, kS, kT, ez, kU, kV, eA int32
	var kW, B, kX, kY, bL, kZ, k0, k1, eB, k2, k3, eC, k4, R, k5, bM int32
	var k6, k7, k8, eD, k9, la, eE, lb, ap, lc, bN, ld, le, lf, eF, lg int32
	var lh, eG, li, S, lj, lk, bO, ll, lm, ln, eH, lo, lp, eI, lq, v int32
	var lr, ls, bP, lt, lu, lv, eJ, lw, lx, eK, ly, C, lz, bQ, lA, lB int32
	var lC, eL, lD, lE, eM, lF, D, lG, lH, bR, lI, lJ, lK, eN, lL, lM int32
	var eO, lN, E, lO, bS, lP, lQ, lR, eP, lS, lT, eQ, lU, F, lV, bT int32
	var lW, lX, lY, eR, lZ, l2, eS, l3, G, l4, l5, bU, l6, l7, l8, e int32
	var l9, bV, ma, mb int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, mt, mu, mv, bW, mw, eT, mx, my, mz, mA, mB, mC, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int64
	var mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX int64
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od int64
	var oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot int64
	var ou, ov, ow, ox, oy, oz, oA, oB int64
	bX = 0
	eU = m.G0
	c = eU - 112
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 549755813888
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch eV - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		i = bX
	}
r:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az != 1 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ct == 0 {
		goto B
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if g2 != 0 {
		goto C
	}
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 112
	m.StepsLeft = b
	return l0
s:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ip != 0 {
		goto D
	}
	l = ah
E:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	switch iH {
	case 0:
		h = l
		goto t
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	ah = ag
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	i = k
	goto r
z:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if fa == 0 {
		goto f
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	fb = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(fb)
	mw = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(d))) = mw
	bZ = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	eT = int64(uint64(bW) >> 32)
	H = base.I32_wrap_i64(eT)
	if uint32(H-124) <= 4294967166 {
		goto I
	}
	ar = bZ
J:
	if eT == 0 {
		goto K
	}
	as = base.I32_wrap_i64(bW)
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = fe + ar<<1
	b1 = H & 7
	if b1 == 0 {
		goto L
	}
	at = b0
	au = as
	b2 = b1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(ff)
	b3 = at + 2
	b4 = 1
	b5 = au + b4
	b6 = b2 - b4
	if b6 != 0 {
		at = b3
		au = b5
		b2 = b6
		goto M
	}
	b7 = b3
	b8 = b5
N:
	if 34359738368 <= uint64(bW) {
		goto O
	}
P:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = fo
Q:
	av = ce + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fp == av {
		goto R
	}
	cf = av
S:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = 1
	ft = 32
	*(*uint16)(unsafe.Add(a, uint32(fs+cf<<(uint(cg)%32)))) = uint16(ft)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = T + cg
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if fu == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	switch fv {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		goto a
	}
y:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if eY == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(aq)+1)))
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(aq)+2)))
	e2 = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(e2)
	mg = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mg
	mh = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(d))) = mh
	e3 = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(e3)
	*(*uint16)(unsafe.Add(a, uint32(l0)+34)) = uint16(e1)
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(e0)
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(eZ)
	bY = 13
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bY
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if e4 == 0 {
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch e5 {
	case 0:
		i = bY
		goto r
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
		goto a
	}
x:
	eW = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+46)) = uint16(eW)
	eX = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(eX)
	mc = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = mc
	md = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = md
	me = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = me
	mf = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(d))) = mf
	k = 18
	goto d
Y:
	e8 = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(e8)
	e9 = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(e9)
	ms = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(l0)+62)) = ms
	mt = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(l0)+54)) = mt
	mu = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(l0)+46)) = mu
	mv = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(l0)+38)) = mv
	k = 31
	goto d
X:
	e7 = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+78)) = uint16(e7)
	mn = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(l0)+70)) = mn
	mo = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(l0)+62)) = mo
	mp = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(l0)+54)) = mp
	mq = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(l0)+46)) = mq
	mr = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l0)+38)) = mr
	k = 34
	goto d
W:
	e6 = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(e6)
	mi = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = mi
	mj = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(l0)+62)) = mj
	mk = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(l0)+54)) = mk
	ml = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(l0)+46)) = ml
	mm = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(l0)+38)) = mm
	k = 33
	goto d
I:
	m.StepsLeft = b - 1
	fc = Fn11068(m, l0, H, 256)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = fd
	goto J
K:
	ce = ar
	goto Q
L:
	b7 = b0
	b8 = as
	goto N
O:
	f = b7
	g = b8
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(fg)
	b9 = 2
	fh = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+b9))) = uint16(fh)
	ca = 4
	fi = int32(*(*int8)(unsafe.Add(a, uint32(g+b9))))
	*(*uint16)(unsafe.Add(a, uint32(f+ca))) = uint16(fi)
	cb = 6
	fj = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+cb))) = uint16(fj)
	cc = 8
	fk = int32(*(*int8)(unsafe.Add(a, uint32(g+ca))))
	*(*uint16)(unsafe.Add(a, uint32(f+cc))) = uint16(fk)
	fl = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(fl)
	fm = int32(*(*int8)(unsafe.Add(a, uint32(g+cb))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(fm)
	fn = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(fn)
	cd = g + cc
	if cd != as+H {
		f = f + 16
		g = cd
		goto Z
	}
	goto P
R:
	m.StepsLeft = b - 1
	fq = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if fq == 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cf = fr
	goto S
V:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(fT) < uint32(T+21) {
		goto aa
	}
	cn = U
ab:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = fW + cn<<1
	mF = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = mF
	mG = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = mG
	mH = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = mH
	mI = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = mI
	mJ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(J))) = mJ
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = fX + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fY == ay {
		goto ac
	}
	co = ay
ad:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = 1
	f2 = 32
	*(*uint16)(unsafe.Add(a, uint32(f1+co<<(uint(cp)%32)))) = uint16(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = f3 + cp
	goto d
U:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(fH) < uint32(T+18) {
		goto ae
	}
	ck = U
af:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = fK + ck<<1
	fL = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(I)+32)) = uint16(fL)
	mB = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = mB
	mC = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = mC
	mD = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = mD
	mE = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(I))) = mE
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = fM + 17
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fN == ax {
		goto ag
	}
	cl = ax
ah:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = 1
	fR = 32
	*(*uint16)(unsafe.Add(a, uint32(fQ+cl<<(uint(cm)%32)))) = uint16(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = fS + cm
	goto d
T:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(fw) < uint32(T+17) {
		goto ai
	}
	ch = U
aj:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = fz + ch<<1
	mx = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = mx
	my = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = my
	mz = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = mz
	mA = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(V))) = mA
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = fA + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fB == aw {
		goto ak
	}
	ci = aw
al:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = 1
	fF = 32
	*(*uint16)(unsafe.Add(a, uint32(fE+ci<<(uint(cj)%32)))) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = fG + cj
	goto d
ai:
	m.StepsLeft = b - 1
	fx = Fn11068(m, l0, 16, 256)
	a = m.M
	b = m.StepsLeft
	if fx == 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = fy
	goto aj
ak:
	m.StepsLeft = b - 1
	fC = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = fD
	goto al
ae:
	m.StepsLeft = b - 1
	fI = Fn11068(m, l0, 17, 256)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = fJ
	goto af
ag:
	m.StepsLeft = b - 1
	fO = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = fP
	goto ah
aa:
	m.StepsLeft = b - 1
	fU = Fn11068(m, l0, 20, 256)
	a = m.M
	b = m.StepsLeft
	if fU == 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = fV
	goto ab
ac:
	m.StepsLeft = b - 1
	fZ = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = f0
	goto ad
n:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(hZ) < uint32(i+20) {
		goto am
	}
	dB = i
an:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = h2 + dB<<1
	mK = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = mK
	mL = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = mM
	mN = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = mN
	mO = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(N))) = mO
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = h3 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = 102 - s
	if uint32(h4) < uint32(bh+ad) {
		goto ao
	}
	bi = bh
ap:
	if s != 102 {
		goto aq
	}
	dO = bi
ar:
	af = dO + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f6&1 != 0 {
		goto as
	}
	bm = af
	dS = dP
at:
	if bm == dS {
		goto au
	}
	dT = bm
av:
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = 1
	in = 32
	*(*uint16)(unsafe.Add(a, uint32(im+dT<<(uint(dU)%32)))) = uint16(in)
	io = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = io + dU
	goto m
o:
	if w&1 != 0 {
		goto aw
	}
	ds = 1
	dt = ab - ds
	hU = 48
	*(*uint8)(unsafe.Add(a, uint32(c+dt))) = uint8(hU)
	bd = dt
	du = w - ds
ax:
	if w == 0 {
		s = bd
		goto n
	}
	be = bd
	ac = 2 - du
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 1
	dw = be - dv
	hV = 48
	*(*uint8)(unsafe.Add(a, uint32(c+dw))) = uint8(hV)
	if ac == dv {
		goto az
	}
	bf = dw
aA:
	dy = bf - 1
	hX = 48
	*(*uint8)(unsafe.Add(a, uint32(c+dy))) = uint8(hX)
	if ac == 0 {
		goto aB
	}
	bg = dy
aC:
	dA = ac + 2
	if dA != 3 {
		be = bg
		ac = dA
		goto ay
	}
	s = bg
	goto n
A:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if f5 != 0 {
		goto aD
	}
	W = 0
aE:
	if uint32(W) < 101 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587688
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	W = f4
	goto aE
aF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if az == 0 {
		goto aG
	}
	K = az
	L = W - 1
	aA = 102
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aA - 1
	cq = 10
	cr = base.I32_div_u_s(K, cq)
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(K-cr*cq)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(f7)
	if L != 0 {
		goto aI
	}
	aB = aA - 2
	f8 = 46
	*(*uint8)(unsafe.Add(a, uint32(c+aB))) = uint8(f8)
	if 10 <= uint32(K) {
		cs = aB
		goto u
	}
	ab = aB
	w = 0
	goto o
aG:
	ab = 102
	w = W
	goto o
u:
	K = cr
	L = L - 1
	aA = cs
	goto aH
aJ:
	if L+1 <= 0 {
		s = X
		goto n
	}
	ab = X
	w = L
	goto o
aI:
	if uint32(K) < 10 {
		goto aJ
	}
	cs = X
	goto u
B:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if f9 != 0 {
		goto aK
	}
	Z = i
aL:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if gE == 0 {
		ah = Z
		goto s
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if uint32(gG) < uint32(Z+p) {
		goto aM
	}
	aM = Z
aN:
	if p != 0 {
		goto aO
	}
	aO = aM
aP:
	cO = p + aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cO
	aP = aL - p
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(gM) < uint32(aO+aL) {
		goto aQ
	}
	aQ = cO
aR:
	if p != aL {
		goto aS
	}
	cS = aQ
aT:
	aa = cS + aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gF&1 != 0 {
		goto aU
	}
	aS = aa
	cW = cT
aV:
	if aS == cW {
		goto aW
	}
	cX = aS
aX:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = 1
	g0 = 32
	*(*uint16)(unsafe.Add(a, uint32(gZ+cX<<(uint(cY)%32)))) = uint16(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = g1 + cY
	goto m
aK:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gb == i {
		goto aY
	}
	cu = i
aZ:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = 1
	gf = 46
	*(*uint16)(unsafe.Add(a, uint32(ge+cu<<(uint(cv)%32)))) = uint16(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = gg + cv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(gh) < uint32(aD+o) {
		goto a0
	}
	aE = aD
a1:
	if o != 0 {
		goto a2
	}
	aG = aE
a3:
	cz = aG + o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cz
	aH = aC - o
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(gn) < uint32(aG+aC) {
		goto a4
	}
	aI = cz
a5:
	if o != aC {
		goto a6
	}
	cD = aI
a7:
	Y = cD + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ga&1 != 0 {
		goto a8
	}
	aK = Y
	cH = cE
a9:
	if aK == cH {
		goto ba
	}
	cI = aK
bb:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = 1
	gC = 32
	*(*uint16)(unsafe.Add(a, uint32(gB+cI<<(uint(cJ)%32)))) = uint16(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = gD + cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cK
	Z = cK
	goto aL
aY:
	m.StepsLeft = b - 1
	gc = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cu = gd
	goto aZ
a0:
	m.StepsLeft = b - 1
	gi = Fn11068(m, l0, o, 256)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = gj
	goto a1
a2:
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = 1
	cx = gk + aE<<(uint(cw)%32)
	aF = cx
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = 48
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(gl)
	cy = aF + 2
	if uint32(cy) < uint32(cx+o<<(uint(cw)%32)) {
		aF = cy
		goto bc
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = gm
	goto a3
a4:
	m.StepsLeft = b - 1
	gp = Fn11068(m, l0, aH, 256)
	a = m.M
	b = m.StepsLeft
	if gp == 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = gq
	goto a5
a6:
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = 1
	cB = gr + aI<<(uint(cA)%32)
	aJ = cB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = 35
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(gs)
	cC = aJ + 2
	if uint32(cC) < uint32(cB+aH<<(uint(cA)%32)) {
		aJ = cC
		goto bd
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = gt
	goto a7
a8:
	if uint32(cE) < uint32(Y+2) {
		goto be
	}
	cF = Y
bf:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gw+cF<<1))) = 7798831
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = gx + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cG
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = cG
	cH = gy
	goto a9
be:
	m.StepsLeft = b - 1
	gu = Fn11068(m, l0, 2, 256)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = gv
	goto bf
ba:
	m.StepsLeft = b - 1
	gz = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cI = gA
	goto bb
aM:
	m.StepsLeft = b - 1
	gH = Fn11068(m, l0, p, 256)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = gI
	goto aN
aO:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = 1
	cM = gJ + aM<<(uint(cL)%32)
	aN = cM
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = 64
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(gK)
	cN = aN + 2
	if uint32(cN) < uint32(cM+p<<(uint(cL)%32)) {
		aN = cN
		goto bg
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = gL
	goto aP
aQ:
	m.StepsLeft = b - 1
	gN = Fn11068(m, l0, aP, 256)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = gO
	goto aR
aS:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = 1
	cQ = gP + aQ<<(uint(cP)%32)
	aR = cQ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = 35
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(gQ)
	cR = aR + 2
	if uint32(cR) < uint32(cQ+aP<<(uint(cP)%32)) {
		aR = cR
		goto bh
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cS = gR
	goto aT
aU:
	if uint32(cT) < uint32(aa+2) {
		goto bi
	}
	cU = aa
bj:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gU+cU<<1))) = 7798831
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cV = gV + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cV
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = cV
	cW = gW
	goto aV
bi:
	m.StepsLeft = b - 1
	gS = Fn11068(m, l0, 2, 256)
	a = m.M
	b = m.StepsLeft
	if gS == 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = gT
	goto bj
aW:
	m.StepsLeft = b - 1
	gX = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = gY
	goto aX
C:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if g3 == 0 {
		goto f
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g5 == i {
		goto bk
	}
	cZ = i
bl:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = 1
	g9 = 46
	*(*uint16)(unsafe.Add(a, uint32(g8+cZ<<(uint(c0)%32)))) = uint16(g9)
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = ha + c0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(hb) < uint32(aV+r) {
		goto bm
	}
	aW = aV
bn:
	if r != 0 {
		goto bo
	}
	aY = aW
bp:
	c4 = aY + r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c4
	aZ = aU - r
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(hh) < uint32(aY+aU) {
		goto bq
	}
	a0 = c4
br:
	if r != aU {
		goto bs
	}
	c8 = a0
bt:
	a2 = c8 + aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hn == a2 {
		goto bu
	}
	c9 = a2
bv:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = 1
	hr = 47
	*(*uint16)(unsafe.Add(a, uint32(hq+c9<<(uint(da)%32)))) = uint16(hr)
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = hs + da
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ht) < uint32(a3+q) {
		goto bw
	}
	a4 = a3
bx:
	if q != 0 {
		goto by
	}
	a6 = a4
bz:
	de = a6 + q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = de
	a7 = aT - q
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(hz) < uint32(a6+aT) {
		goto bA
	}
	a8 = de
bB:
	if q != aT {
		goto bC
	}
	di = a8
bD:
	ba = di + a7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hF == ba {
		goto bE
	}
	dj = ba
bF:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = 1
	if ct == dk {
		goto bG
	}
	dl = 115
bH:
	*(*uint16)(unsafe.Add(a, uint32(hI+dj<<(uint(dk)%32)))) = uint16(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dn = 1
	bb = dm + dn
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	if g4&dn != 0 {
		goto bI
	}
	bc = bb
bJ:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hO == bc {
		goto bK
	}
	dq = bc
bL:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = 1
	hS = 32
	*(*uint16)(unsafe.Add(a, uint32(hR+dq<<(uint(dr)%32)))) = uint16(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = hT + dr
	goto m
bk:
	m.StepsLeft = b - 1
	g6 = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cZ = g7
	goto bl
bm:
	m.StepsLeft = b - 1
	hc = Fn11068(m, l0, r, 256)
	a = m.M
	b = m.StepsLeft
	if hc == 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = hd
	goto bn
bo:
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = 1
	c2 = he + aW<<(uint(c1)%32)
	aX = c2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = 48
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(hf)
	c3 = aX + 2
	if uint32(c3) < uint32(c2+r<<(uint(c1)%32)) {
		aX = c3
		goto bM
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = hg
	goto bp
bq:
	m.StepsLeft = b - 1
	hi = Fn11068(m, l0, aZ, 256)
	a = m.M
	b = m.StepsLeft
	if hi == 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = hj
	goto br
bs:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = 1
	c6 = hk + a0<<(uint(c5)%32)
	a1 = c6
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = 35
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(hl)
	c7 = a1 + 2
	if uint32(c7) < uint32(c6+aZ<<(uint(c5)%32)) {
		a1 = c7
		goto bN
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c8 = hm
	goto bt
bu:
	m.StepsLeft = b - 1
	ho = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if ho == 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = hp
	goto bv
bw:
	m.StepsLeft = b - 1
	hu = Fn11068(m, l0, q, 256)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = hv
	goto bx
by:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = 1
	dc = hw + a4<<(uint(db)%32)
	a5 = dc
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 64
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(hx)
	dd = a5 + 2
	if uint32(dd) < uint32(dc+q<<(uint(db)%32)) {
		a5 = dd
		goto bO
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = hy
	goto bz
bA:
	m.StepsLeft = b - 1
	hA = Fn11068(m, l0, a7, 256)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = hB
	goto bB
bC:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = 1
	dg = hC + a8<<(uint(df)%32)
	a9 = dg
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = 35
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(hD)
	dh = a9 + 2
	if uint32(dh) < uint32(dg+a7<<(uint(df)%32)) {
		a9 = dh
		goto bP
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	di = hE
	goto bD
bE:
	m.StepsLeft = b - 1
	hG = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if hG == 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = hH
	goto bF
bG:
	dl = 114
	goto bH
bI:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(hJ) < uint32(dm+3) {
		goto bQ
	}
	do = bb
bR:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hM+do<<1))) = 7798831
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dp = hN + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	bc = dp
	goto bJ
bQ:
	m.StepsLeft = b - 1
	hK = Fn11068(m, l0, 2, 256)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = hL
	goto bR
bK:
	m.StepsLeft = b - 1
	hP = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if hP == 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = hQ
	goto bL
aw:
	bd = ab
	du = w
	goto ax
az:
	dx = be - 2
	hW = 46
	*(*uint8)(unsafe.Add(a, uint32(c+dx))) = uint8(hW)
	bf = dx
	goto aA
aB:
	dz = bf - 2
	hY = 46
	*(*uint8)(unsafe.Add(a, uint32(c+dz))) = uint8(hY)
	bg = dz
	goto aC
am:
	m.StepsLeft = b - 1
	h0 = Fn11068(m, l0, 20, 256)
	a = m.M
	b = m.StepsLeft
	if h0 == 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = h1
	goto an
ao:
	m.StepsLeft = b - 1
	h5 = Fn11068(m, l0, ad, 256)
	a = m.M
	b = m.StepsLeft
	if h5 == 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = h6
	goto ap
aq:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = h7 + bi<<1
	dD = ad & 3
	if dD == 0 {
		goto bS
	}
	bj = dC
	bk = s
	dE = dD
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(bk+c))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(h8)
	dF = bj + 2
	dG = 1
	dH = bk + dG
	dI = dE - dG
	if dI != 0 {
		bj = dF
		bk = dH
		dE = dI
		goto bT
	}
	dJ = dF
	dK = dH
bU:
	if 3 <= uint32(s-99) {
		goto bV
	}
bW:
	id = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = id
	goto ar
bS:
	dJ = dC
	dK = s
	goto bU
bV:
	x = dJ
	bl = dK
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = bl + c
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	dL = 2
	ia = int32(*(*int8)(unsafe.Add(a, uint32(ae+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+dL))) = uint16(ia)
	dM = 4
	ib = int32(*(*int8)(unsafe.Add(a, uint32(ae+dL))))
	*(*uint16)(unsafe.Add(a, uint32(x+dM))) = uint16(ib)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(h9)
	ic = int32(*(*int8)(unsafe.Add(a, uint32(ae+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+6))) = uint16(ic)
	dN = bl + dM
	if dN != 102 {
		x = x + 8
		bl = dN
		goto bX
	}
	goto bW
as:
	if uint32(dP) < uint32(af+2) {
		goto bY
	}
	dQ = af
bZ:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ih+dQ<<1))) = 7798831
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = ii + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = dR
	dS = ij
	goto at
bY:
	m.StepsLeft = b - 1
	ie = Fn11068(m, l0, 2, 256)
	a = m.M
	b = m.StepsLeft
	if ie == 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = ig
	goto bZ
au:
	m.StepsLeft = b - 1
	ik = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if ik == 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dT = il
	goto av
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(iq) < uint32(ah+15) {
		goto b0
	}
	dV = ah
b1:
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = it + dV<<1
	mP = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(ai)+22)) = mP
	mQ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = mQ
	mR = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = mR
	mS = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = mS
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = iu + 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(iv) < uint32(bn+O) {
		goto b2
	}
	bo = bn
b3:
	if O != 0 {
		goto b4
	}
	dZ = bo
b5:
	bq = dZ + O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iB == bq {
		goto b6
	}
	d0 = bq
b7:
	iE = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = 1
	iF = 32
	*(*uint16)(unsafe.Add(a, uint32(iE+d0<<(uint(d1)%32)))) = uint16(iF)
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = iG + d1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d2
	l = d2
	goto E
b0:
	m.StepsLeft = b - 1
	ir = Fn11068(m, l0, 15, 256)
	a = m.M
	b = m.StepsLeft
	if ir == 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = is
	goto b1
b2:
	m.StepsLeft = b - 1
	iw = Fn11068(m, l0, O, 256)
	a = m.M
	b = m.StepsLeft
	if iw == 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = ix
	goto b3
b4:
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = 1
	dX = iy + bo<<(uint(dW)%32)
	bp = dX
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 48
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(iz)
	dY = bp + 2
	if uint32(dY) < uint32(dX+O<<(uint(dW)%32)) {
		bp = dY
		goto b8
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dZ = iA
	goto b5
b6:
	m.StepsLeft = b - 1
	iC = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if iC == 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = iD
	goto b7
t:
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	switch i9 {
	case 0:
		j = h
		goto v
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	case 4:
		goto cc
	default:
		goto a
	}
j:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d6 = 1
	i7 = 32
	*(*uint16)(unsafe.Add(a, uint32(i6+ak<<(uint(d6)%32)))) = uint16(i7)
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = i8 + d6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d7
	h = d7
	goto t
p:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = i5
	goto j
H:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(iX) < uint32(l+9) {
		goto cd
	}
	d5 = l
ce:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = i0 + d5<<1
	i1 = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+16)) = uint16(i1)
	mZ = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = mZ
	m0 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(bu))) = m0
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = i2 + 9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv != i3 {
		ak = bv
		goto j
	}
	m.StepsLeft = b - 1
	i4 = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if i4 == 0 {
		goto a
	}
	goto p
G:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(iP) < uint32(l+10) {
		goto cf
	}
	d4 = l
cg:
	iS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = iS + d4<<1
	iT = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = iT
	mX = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = mX
	mY = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(bs))) = mY
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = iU + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bt != iV {
		ak = bt
		goto j
	}
	m.StepsLeft = b - 1
	iW = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if iW != 0 {
		goto p
	}
	goto a
F:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(iI) < uint32(l+16) {
		goto ch
	}
	d3 = l
ci:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = iL + d3<<1
	mT = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = mT
	mU = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = mU
	mV = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = mV
	mW = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(aj))) = mW
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = iM + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if br != iN {
		ak = br
		goto j
	}
	m.StepsLeft = b - 1
	iO = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if iO != 0 {
		goto p
	}
	goto a
ch:
	m.StepsLeft = b - 1
	iJ = Fn11068(m, l0, 16, 256)
	a = m.M
	b = m.StepsLeft
	if iJ == 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = iK
	goto ci
cf:
	m.StepsLeft = b - 1
	iQ = Fn11068(m, l0, 10, 256)
	a = m.M
	b = m.StepsLeft
	if iQ == 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d4 = iR
	goto cg
cd:
	m.StepsLeft = b - 1
	iY = Fn11068(m, l0, 9, 256)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = iZ
	goto ce
v:
	jI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jI != 2 {
		goto w
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if jJ == 0 {
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if jK != 1 {
		goto w
	}
	t = 0
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch jL {
	case 0:
		goto cj
	case 1:
		goto ck
	case 2:
		goto cl
	case 3:
		goto cm
	case 4:
		goto cn
	default:
		n = t
	}
e:
	if n != 0 {
		goto q
	}
	goto a
g:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = 1
	jG = 32
	*(*uint16)(unsafe.Add(a, uint32(jF+P<<(uint(ec)%32)))) = uint16(jG)
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = jH + ec
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ed
	j = ed
	goto v
k:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = jE
	goto g
cc:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(jx) < uint32(h+12) {
		goto co
	}
	eb = h
cp:
	jA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = jA + eb<<1
	m9 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = m9
	na = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = na
	nb = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(bB))) = nb
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = jB + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC != jC {
		P = bC
		goto g
	}
	m.StepsLeft = b - 1
	jD = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		goto a
	}
	goto k
cb:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(jp) < uint32(h+13) {
		goto cq
	}
	ea = h
cr:
	js = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = js + ea<<1
	jt = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(al)+24)) = uint16(jt)
	m6 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = m6
	m7 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = m7
	m8 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(al))) = m8
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = ju + 13
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bA != jv {
		P = bA
		goto g
	}
	m.StepsLeft = b - 1
	jw = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if jw != 0 {
		goto k
	}
	goto a
ca:
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ji) < uint32(h+11) {
		goto cs
	}
	d9 = h
ct:
	jl = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = jl + d9<<1
	m3 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(by)+14)) = m3
	m4 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = m4
	m5 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(by))) = m5
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = jm + 11
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bz != jn {
		P = bz
		goto g
	}
	m.StepsLeft = b - 1
	jo = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if jo != 0 {
		goto k
	}
	goto a
b9:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ja) < uint32(h+10) {
		goto cu
	}
	d8 = h
cv:
	jd = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = jd + d8<<1
	je = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = je
	m1 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = m1
	m2 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(bw))) = m2
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = jf + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bx != jg {
		P = bx
		goto g
	}
	m.StepsLeft = b - 1
	jh = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if jh != 0 {
		goto k
	}
	goto a
cu:
	m.StepsLeft = b - 1
	jb = Fn11068(m, l0, 10, 256)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = jc
	goto cv
cs:
	m.StepsLeft = b - 1
	jj = Fn11068(m, l0, 11, 256)
	a = m.M
	b = m.StepsLeft
	if jj == 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = jk
	goto ct
cq:
	m.StepsLeft = b - 1
	jq = Fn11068(m, l0, 13, 256)
	a = m.M
	b = m.StepsLeft
	if jq == 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ea = jr
	goto cr
co:
	m.StepsLeft = b - 1
	jy = Fn11068(m, l0, 12, 256)
	a = m.M
	b = m.StepsLeft
	if jy == 0 {
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = jz
	goto cp
q:
	kS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	switch kS {
	case 0:
		goto cw
	case 1:
		goto cx
	case 2:
		goto cy
	case 3:
		goto cz
	case 4:
		goto cA
	case 5:
		goto cB
	case 6:
		goto cC
	case 7:
		goto cD
	case 8:
		goto cE
	case 9:
		goto cF
	default:
		goto a
	}
w:
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch kj {
	case 0:
		goto q
	case 1:
		goto cG
	case 2:
		goto cH
	case 3:
		goto cI
	case 4:
		goto cJ
	default:
		goto a
	}
h:
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kd == A {
		goto cK
	}
	et = A
cL:
	kg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = 1
	kh = 32
	*(*uint16)(unsafe.Add(a, uint32(kg+et<<(uint(bE)%32)))) = uint16(kh)
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ki + bE
	n = bE
	goto e
cn:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j8) < uint32(eq+24) {
		goto cM
	}
	er = eq
cN:
	kb = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = kb + er<<1
	nu = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = nu
	nv = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = nv
	nw = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = nw
	nx = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = nx
	ny = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ny
	nz = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(z))) = nz
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = kc + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es
	A = es
	goto h
cm:
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j3) < uint32(en+27) {
		goto cO
	}
	eo = en
cP:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = j6 + eo<<1
	nn = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(u)+46)) = nn
	no = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = no
	np = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = np
	nq = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = nq
	nr = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = nr
	ns = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ns
	nt = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(u))) = nt
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = j7 + 27
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ep
	A = ep
	goto h
ck:
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(jX) < uint32(ek+10) {
		goto cQ
	}
	el = ek
cR:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = j0 + el<<1
	j1 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = j1
	nl = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = nl
	nm = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(bD))) = nm
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = j2 + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	A = em
	goto h
cl:
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(jR) < uint32(eh+22) {
		goto cS
	}
	ei = eh
cT:
	jU = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = jU + ei<<1
	jV = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = jV
	ng = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ng
	nh = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = nh
	ni = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = nj
	nk = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(y))) = nk
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = jW + 22
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ej
	A = ej
	goto h
cj:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(jM) < uint32(ee+15) {
		goto cU
	}
	ef = ee
cV:
	jP = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = jP + ef<<1
	nc = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(am)+22)) = nc
	nd = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = nd
	ne = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = ne
	nf = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(am))) = nf
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = jQ + 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eg
	A = eg
	goto h
cU:
	m.StepsLeft = b - 1
	jN = Fn11068(m, l0, 15, 256)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		n = t
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = jO
	goto cV
cS:
	m.StepsLeft = b - 1
	jS = Fn11068(m, l0, 22, 256)
	a = m.M
	b = m.StepsLeft
	if jS == 0 {
		n = t
		goto e
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = jT
	goto cT
cQ:
	m.StepsLeft = b - 1
	jY = Fn11068(m, l0, 10, 256)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		n = t
		goto e
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = jZ
	goto cR
cO:
	m.StepsLeft = b - 1
	j4 = Fn11068(m, l0, 27, 256)
	a = m.M
	b = m.StepsLeft
	if j4 == 0 {
		n = t
		goto e
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = j5
	goto cP
cM:
	m.StepsLeft = b - 1
	j9 = Fn11068(m, l0, 24, 256)
	a = m.M
	b = m.StepsLeft
	if j9 == 0 {
		n = t
		goto e
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = ka
	goto cN
cK:
	m.StepsLeft = b - 1
	ke = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		n = t
		goto e
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	et = kf
	goto cL
i:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ey = 1
	kQ = 32
	*(*uint16)(unsafe.Add(a, uint32(kP+Q<<(uint(ey)%32)))) = uint16(kQ)
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kR + ey
	goto q
l:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = kO
	goto i
cJ:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kG) < uint32(j+13) {
		goto cW
	}
	ex = j
cX:
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = kJ + ex<<1
	kK = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(ao)+24)) = uint16(kK)
	nJ = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = nJ
	nK = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = nK
	nL = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(ao))) = nL
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = kL + 13
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bK != kM {
		Q = bK
		goto i
	}
	m.StepsLeft = b - 1
	kN = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if kN == 0 {
		goto a
	}
	goto l
cI:
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kz) < uint32(j+16) {
		goto cY
	}
	ew = j
cZ:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = kC + ew<<1
	nF = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = nF
	nG = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = nG
	nH = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = nH
	nI = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(an))) = nI
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = kD + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bJ != kE {
		Q = bJ
		goto i
	}
	m.StepsLeft = b - 1
	kF = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if kF != 0 {
		goto l
	}
	goto a
cG:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kr) < uint32(j+10) {
		goto c0
	}
	ev = j
c1:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = ku + ev<<1
	kv = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = kv
	nD = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = nD
	nE = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(bH))) = nE
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bI = kw + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bI != kx {
		Q = bI
		goto i
	}
	m.StepsLeft = b - 1
	ky = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if ky != 0 {
		goto l
	}
	goto a
cH:
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kk) < uint32(j+11) {
		goto c2
	}
	eu = j
c3:
	kn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = kn + eu<<1
	nA = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(bF)+14)) = nA
	nB = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = nB
	nC = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(bF))) = nC
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = ko + 11
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG != kp {
		Q = bG
		goto i
	}
	m.StepsLeft = b - 1
	kq = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if kq != 0 {
		goto l
	}
	goto a
c2:
	m.StepsLeft = b - 1
	kl = Fn11068(m, l0, 11, 256)
	a = m.M
	b = m.StepsLeft
	if kl == 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eu = km
	goto c3
c0:
	m.StepsLeft = b - 1
	ks = Fn11068(m, l0, 10, 256)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = kt
	goto c1
cY:
	m.StepsLeft = b - 1
	kA = Fn11068(m, l0, 16, 256)
	a = m.M
	b = m.StepsLeft
	if kA == 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ew = kB
	goto cZ
cW:
	m.StepsLeft = b - 1
	kH = Fn11068(m, l0, 13, 256)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ex = kI
	goto cX
b:
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = 1
	ma = 32
	*(*uint16)(unsafe.Add(a, uint32(l9+e<<(uint(bV)%32)))) = uint16(ma)
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(bV)
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mb + bV
	goto a
c:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l8
	goto b
cF:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(lY) < uint32(eR+22) {
		goto c4
	}
	eS = eR
c5:
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = l3 + eS<<1
	l4 = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = l4
	ox = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = ox
	oy = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = oy
	oz = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = oz
	oA = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = oA
	oB = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(G))) = oB
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = l5 + 22
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bU != l6 {
		e = bU
		goto b
	}
	m.StepsLeft = b - 1
	l7 = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if l7 == 0 {
		goto a
	}
	goto c
cE:
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(lR) < uint32(eP+23) {
		goto c6
	}
	eQ = eP
c7:
	lU = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = lU + eQ<<1
	or = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(F)+38)) = or
	os = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = os
	ot = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ot
	ou = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ou
	ov = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ov
	ow = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(F))) = ow
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = lV + 23
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bT != lW {
		e = bT
		goto b
	}
	m.StepsLeft = b - 1
	lX = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if lX != 0 {
		goto c
	}
	goto a
cD:
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(lK) < uint32(eN+23) {
		goto c8
	}
	eO = eN
c9:
	lN = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = lN + eO<<1
	ol = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(E)+38)) = ol
	om = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = om
	on = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = on
	oo = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = oo
	op = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = op
	oq = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(E))) = oq
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = lO + 23
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bS
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bS != lP {
		e = bS
		goto b
	}
	m.StepsLeft = b - 1
	lQ = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if lQ != 0 {
		goto c
	}
	goto a
cC:
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(lC) < uint32(eL+21) {
		goto da
	}
	eM = eL
db:
	lF = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = lF + eM<<1
	lG = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(D)+40)) = uint16(lG)
	og = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = og
	oh = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = oh
	oi = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = oi
	oj = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = oj
	ok = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(D))) = ok
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = lH + 21
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR != lI {
		e = bR
		goto b
	}
	m.StepsLeft = b - 1
	lJ = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if lJ != 0 {
		goto c
	}
	goto a
cB:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(lv) < uint32(eJ+24) {
		goto dc
	}
	eK = eJ
dd:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = ly + eK<<1
	oa = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = oa
	ob = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = ob
	oc = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = oc
	od = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = od
	oe = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = oe
	of = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(C))) = of
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = lz + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bQ != lA {
		e = bQ
		goto b
	}
	m.StepsLeft = b - 1
	lB = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if lB != 0 {
		goto c
	}
	goto a
cA:
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ln) < uint32(eH+26) {
		goto de
	}
	eI = eH
df:
	lq = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = lq + eI<<1
	lr = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = lr
	n4 = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = n4
	n5 = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = n5
	n6 = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = n6
	n7 = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = n7
	n8 = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = n8
	n9 = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(v))) = n9
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = ls + 26
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bP
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bP != lt {
		e = bP
		goto b
	}
	m.StepsLeft = b - 1
	lu = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if lu != 0 {
		goto c
	}
	goto a
cz:
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(lf) < uint32(eF+18) {
		goto dg
	}
	eG = eF
dh:
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = li + eG<<1
	lj = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = lj
	n0 = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = n0
	n1 = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = n1
	n2 = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = n2
	n3 = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(S))) = n3
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = lk + 18
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bO != ll {
		e = bO
		goto b
	}
	m.StepsLeft = b - 1
	lm = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if lm != 0 {
		goto c
	}
	goto a
cy:
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k8) < uint32(eD+16) {
		goto di
	}
	eE = eD
dj:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = lb + eE<<1
	nW = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = nW
	nX = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = nX
	nY = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = nY
	nZ = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(ap))) = nZ
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = lc + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bN != ld {
		e = bN
		goto b
	}
	m.StepsLeft = b - 1
	le = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if le != 0 {
		goto c
	}
	goto a
cx:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k1) < uint32(eB+19) {
		goto dk
	}
	eC = eB
dl:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = k4 + eC<<1
	nR = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(R)+30)) = nR
	nS = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = nS
	nT = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = nT
	nU = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = nU
	nV = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(R))) = nV
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = k5 + 19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bM != k6 {
		e = bM
		goto b
	}
	m.StepsLeft = b - 1
	k7 = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if k7 != 0 {
		goto c
	}
	goto a
cw:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(kT) < uint32(ez+21) {
		goto dm
	}
	eA = ez
dn:
	kW = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = kW + eA<<1
	kX = int32(*(*uint16)(unsafe.Add(a, _consts[176])))
	*(*uint16)(unsafe.Add(a, uint32(B)+40)) = uint16(kX)
	nM = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = nM
	nN = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = nP
	nQ = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(B))) = nQ
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = kY + 21
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bL != kZ {
		e = bL
		goto b
	}
	m.StepsLeft = b - 1
	k0 = Fn11068(m, l0, 1, 256)
	a = m.M
	b = m.StepsLeft
	if k0 != 0 {
		goto c
	}
	goto a
dm:
	m.StepsLeft = b - 1
	kU = Fn11068(m, l0, 21, 256)
	a = m.M
	b = m.StepsLeft
	if kU == 0 {
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = kV
	goto dn
dk:
	m.StepsLeft = b - 1
	k2 = Fn11068(m, l0, 19, 256)
	a = m.M
	b = m.StepsLeft
	if k2 == 0 {
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eC = k3
	goto dl
di:
	m.StepsLeft = b - 1
	k9 = Fn11068(m, l0, 16, 256)
	a = m.M
	b = m.StepsLeft
	if k9 == 0 {
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eE = la
	goto dj
dg:
	m.StepsLeft = b - 1
	lg = Fn11068(m, l0, 18, 256)
	a = m.M
	b = m.StepsLeft
	if lg == 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = lh
	goto dh
de:
	m.StepsLeft = b - 1
	lo = Fn11068(m, l0, 26, 256)
	a = m.M
	b = m.StepsLeft
	if lo == 0 {
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eI = lp
	goto df
dc:
	m.StepsLeft = b - 1
	lw = Fn11068(m, l0, 24, 256)
	a = m.M
	b = m.StepsLeft
	if lw == 0 {
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = lx
	goto dd
da:
	m.StepsLeft = b - 1
	lD = Fn11068(m, l0, 21, 256)
	a = m.M
	b = m.StepsLeft
	if lD == 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = lE
	goto db
c8:
	m.StepsLeft = b - 1
	lL = Fn11068(m, l0, 23, 256)
	a = m.M
	b = m.StepsLeft
	if lL == 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eO = lM
	goto c9
c6:
	m.StepsLeft = b - 1
	lS = Fn11068(m, l0, 23, 256)
	a = m.M
	b = m.StepsLeft
	if lS == 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = lT
	goto c7
c4:
	m.StepsLeft = b - 1
	lZ = Fn11068(m, l0, 22, 256)
	a = m.M
	b = m.StepsLeft
	if lZ == 0 {
		goto a
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = l2
	goto c5
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fy, mT, c, fz, aY, fA, mU, O, ao, ag, ah, mV, mW, ap, fB, fC int32
	var aZ, fD, dg, dh, fE, fF, fG, fH, mX, fI, fJ, fK, fL, di, dj, dk int32
	var fM, mY, fN, fO, fP, a0, fQ, mZ, fR, fS, fT, fU, fV, dl, fW, m0 int32
	var fX, m1, fY, m2, m3, m4, m5, dm, fZ, a1, dn, f0, m6, m7, g, m8 int32
	var m9, na, f1, nb, nc, nd, do, ne, a2, f2, H, f3, dp, f4, nf, ng int32
	var nh, ni, nj, f5, nk, nl, nm, dq, nn, dr, f6, no, np, nq, nr, ns int32
	var f7, nt, nu, nv, f8, nw, nx, o, ny, ds, nz, nA, f9, a3, nB, nC int32
	var nD, nE, nF, nG, ga, gb, nH, nI, aq, nJ, gc, nK, nL, nM, nN, nO int32
	var nP, a4, nQ, dt, gd, nR, nS, nT, nU, nV, ge, nW, nX, gf, nY, gg int32
	var ar, B, nZ, du, gh, n0, n1, n2, n3, n4, gi, n5, n6, n7, dv, n8 int32
	var p, n9, dw, gj, oa, ob, oc, od, oe, gk, of, og, oh, dx, oi, a5 int32
	var gl, oj, ok, ol, om, on, gm, oo, op, oq, dy, or, os, gn, ot, gp int32
	var dz, gq, ou, ov, ow, ox, oy, gr, oz, gs, oA, oB, oC, dA, oD, gt int32
	var q, oE, dB, oF, oG, gu, a6, oH, oI, oJ, oK, oL, oM, gv, gw, oN int32
	var oO, as, oP, gx, oQ, oR, oS, oT, oU, oV, a7, dC, gy, oW, oX, oY int32
	var oZ, o0, gz, o1, gA, o2, o3, o4, dD, o5, i, gB, o6, at, o7, o8 int32
	var gC, a8, o9, pa, pb, pc, pd, pe, pf, pg, dE, a9, ph, ba, gD, gE int32
	var pi, bb, gF, gG, dF, bc, gH, gI, pj, gJ, pk, gK, pl, pm, bd, pn int32
	var po, pp, pq, be, pr, dG, gL, ps, pt, pu, pv, pw, gM, px, py, pz int32
	var dH, pA, pB, pC, gN, bf, pD, pE, pF, pG, pH, pI, au, t, V, bg int32
	var gO, gP, pJ, pK, pL, pM, pN, pO, gQ, pP, pQ, gR, pR, pS, av, gS int32
	var gT, pT, bh, gU, gV, dI, bi, gW, gX, dJ, u, bj, W, bk, gY, gZ int32
	var pU, pV, pW, pX, pY, pZ, g0, p0, p1, g1, p2, p3, aw, g2, g3, p4 int32
	var bl, g4, g5, dK, bm, g6, g7, dL, p5, g8, p6, g9, ha, hb, p7, J int32
	var K, p8, hc, bn, p9, qa, qb, qc, qd, hd, he, dM, hf, qe, qf, qg int32
	var qh, qi, hg, qj, qk, hh, ql, dN, hi, qm, qn, qo, qp, qq, hj, qr int32
	var qs, qt, dO, qu, qv, dP, j, qw, ax, qx, qy, hk, bo, qz, qA, qB int32
	var qC, qD, qE, qF, qG, dQ, bp, qH, bq, hl, hm, qI, br, hn, ho, dR int32
	var bs, hp, hq, qJ, hr, qK, hs, qL, qM, bt, qN, qO, qP, qQ, bu, qR int32
	var ay, bv, qS, qT, qU, qV, qW, qX, ht, qY, qZ, hu, q0, dS, hv, q1 int32
	var q2, q3, q4, q5, hw, q6, q7, q8, dT, q9, dU, hx, ra, rb, rc, rd int32
	var re, hy, rf, hz, rg, rh, ri, dV, rj, rk, rl, rm, hA, bw, rn, ro int32
	var rp, rq, rr, rs, az, v, X, bx, hB, hC, rt, ru, rv, rw, rx, ry int32
	var hD, rz, rA, hE, rB, rC, aA, hF, hG, rD, by, hH, hI, dW, bz, hJ int32
	var hK, dX, w, bA, Y, bB, hL, hM, rE, rF, rG, rH, rI, rJ, hN, rK int32
	var rL, hO, rM, rN, aB, hP, hQ, rO, bC, hR, hS, dY, bD, hT, hU, dZ int32
	var rP, rQ, rR, rS, rT, hV, rU, rV, rW, P, rX, rY, rZ, r0, hW, hX int32
	var hY, L, hZ, h0, r1, bE, h1, r2, r3, ai, d0, d1, r4, h2, r5, d2 int32
	var h3, h4, r6, r7, h5, r8, r9, h6, sa, sb, h7, sc, bF, sd, d3, h8 int32
	var h9, se, ia, sf, sg, ib, sh, bG, si, ic, sj, id, sk, ie, ig, sl int32
	var aC, sm, Z, d4, ih, ii, sn, so, ij, sp, sq, ik, sr, ss, st, d5 int32
	var su, sv, il, sw, im, r, sx, d6, sy, sz, in, bH, sA, sB, sC, sD int32
	var sE, sF, io, ip, sG, sH, aD, sI, iq, sJ, sK, sL, sM, sN, sO, bI int32
	var d7, ir, is, sP, it, bJ, s, sQ, d8, sR, sS, iu, bK, sT, sU, sV int32
	var sW, sX, sY, iv, iw, sZ, s0, aE, s1, ix, s2, s3, s4, s5, s6, s7 int32
	var bL, bM, iy, s8, s9, ta, tb, tc, iz, td, iA, te, tf, tg, d9, th int32
	var ti, ea, k, tj, aF, tk, tl, iB, bN, tm, tn, to, tp, tq, tr, ts int32
	var tt, eb, bO, tu, bP, iC, iD, tv, bQ, iE, iF, ec, bR, iG, iH, tw int32
	var iI, tx, iJ, ty, tz, bS, tA, tB, tC, tD, bT, aj, ed, iK, tE, tF int32
	var tG, iL, tH, tI, tJ, ee, tK, ef, iM, tL, tM, tN, iN, tO, tP, tQ int32
	var eg, tR, tS, iO, bU, iP, tT, tU, tV, iQ, tW, tX, tY, eh, tZ, t0 int32
	var iR, iS, ei, t1, t2, Q, bV, iT, iU, t3, t4, t5, t6, iV, t7, iW int32
	var t8, t9, ua, ej, ub, uc, iX, ek, iY, iZ, ud, ue, i0, uf, ug, i1 int32
	var uh, ui, uj, el, uk, ul, em, i2, i3, um, un, i4, uo, up, i5, uq int32
	var ur, us, en, ut, uu, uv, i6, bW, uw, ux, uy, uz, uA, uB, aG, x int32
	var aa, bX, i7, i8, uC, uD, uE, uF, uG, uH, i9, uI, uJ, ja, uK, uL int32
	var aH, jb, jc, uM, bY, jd, je, eo, bZ, jf, jg, ep, y, b0, ab, b1 int32
	var jh, ji, uN, uO, uP, uQ, uR, uS, jj, uT, uU, jk, uV, uW, aI, jl int32
	var jm, uX, b2, jn, jo, eq, b3, jp, jq, er, es, jr, js, uY, uZ, jt int32
	var u0, u1, ju, u2, u3, u4, et, u5, u6, eu, jv, jw, u7, u8, jx, u9 int32
	var va, jy, vb, vc, jz, vd, b4, ve, ev, jA, jB, vf, jC, vg, vh, jD int32
	var vi, b5, vj, h, vk, jE, b6, vl, vm, vn, vo, vp, jF, vq, jG, vr int32
	var vs, jH, vt, vu, vv, ew, vw, ex, jI, jJ, vx, vy, jK, vz, vA, jL int32
	var vB, vC, jM, vD, ey, jN, jO, vE, vF, jP, vG, vH, jQ, vI, vJ, vK int32
	var ez, vL, eA, vM, l, jR, vN, aJ, vO, vP, jS, b7, vQ, vR, vS, vT int32
	var vU, vV, vW, vX, eB, b8, vY, b9, jT, jU, vZ, ca, jV, jW, eC, cb int32
	var jX, jY, v0, jZ, v1, j0, v2, v3, cc, v4, v5, v6, v7, cd, eD, aK int32
	var eE, j1, v8, v9, wa, j2, wb, wc, wd, eF, we, eG, j3, wf, wg, wh int32
	var j4, wi, wj, wk, eH, wl, wm, j5, ce, j6, wn, wo, wp, j7, wq, wr int32
	var ws, eI, wt, wu, j8, j9, eJ, wv, ww, R, aL, wx, wy, ka, wz, wA int32
	var wB, wC, kb, eK, wD, eL, kc, wE, wF, wG, wH, wI, kd, wJ, wK, ke int32
	var wL, cf, kf, eM, kg, kh, wM, wN, ki, wO, wP, kj, wQ, wR, wS, eN int32
	var wT, wU, eO, kk, kl, wV, wW, km, wX, wY, kn, wZ, w0, w1, eP, w2 int32
	var D, w3, ko, d, w4, eQ, w5, w6, kp, cg, w7, w8, w9, xa, xb, xc int32
	var kq, kr, xd, xe, aM, xf, ks, xg, xh, xi, xj, xk, xl, ch, xm, ci int32
	var kt, xn, xo, xp, xq, xr, ku, xs, xt, xu, xv, kv, xw, xx, kw, xy int32
	var xz, eR, xA, eS, kx, cj, ky, xB, xC, xD, xE, xF, kz, xG, xH, xI int32
	var xJ, kA, xK, xL, kB, xM, xN, eT, xO, eU, xP, ck, kC, xQ, xR, xS int32
	var xT, xU, kD, xV, xW, xX, xY, kE, xZ, x0, kF, x1, x2, eV, x3, eW int32
	var kG, x4, aN, x5, x6, kH, cl, x7, x8, x9, ya, yb, yc, yd, ye, eX int32
	var cm, yf, cn, kI, kJ, yg, co, kK, kL, eY, cp, kM, kN, yh, kO, yi int32
	var kP, yj, yk, cq, yl, ym, yn, yo, cr, yp, yq, S, yr, ys, kQ, cs int32
	var yt, yu, yv, yw, yx, yy, ct, kR, yz, cu, kS, kT, yA, cv, kU, kV int32
	var eZ, cw, kW, kX, cx, kY, e0, cy, kZ, k0, yB, cz, k1, k2, e1, cA int32
	var k3, k4, cB, E, yC, T, yD, yE, k5, cC, yF, yG, yH, yI, yJ, yK int32
	var cD, k6, yL, cE, k7, k8, yM, cF, k9, la, e2, cG, lb, lc, cH, ld int32
	var e3, cI, le, lf, yN, cJ, lg, lh, e4, cK, li, lj, cL, lk, yO, f int32
	var e5, ll, yP, yQ, yR, yS, yT, lm, yU, yV, ln, yW, yX, ak, cM, al int32
	var yY, e6, lo, F, e7, lp, yZ, y0, y1, y2, y3, lq, y4, y5, y6, e8 int32
	var y7, aO, y8, y9, za, lr, zb, I, e9, ls, zc, zd, ze, zf, zg, lt int32
	var zh, zi, zj, fa, fb, zk, aP, cN, zl, lu, zm, N, lv, zn, zo, fc int32
	var cO, lw, zp, lx, cP, fd, ly, zq, lz, zr, zs, lA, zt, fe, zu, zv int32
	var ff, zw, zx, lB, zy, zz, lC, cQ, zA, zB, zC, zD, zE, zF, aQ, zG int32
	var zH, lD, cR, zI, zJ, zK, zL, zM, lE, fg, lF, lG, zN, zO, zP, lH int32
	var zQ, cS, zR, lI, am, lJ, fh, lK, zS, zT, fi, zU, zV, zW, lL, zX int32
	var zY, lM, zZ, cT, lN, z0, z1, z2, z3, fj, lO, lP, z4, z5, z6, lQ int32
	var z7, cU, z8, lR, an, z9, cV, lS, Aa, Ab, Ac, Ad, Ae, lT, Af, Ag int32
	var Ah, Ai, lU, Aj, Ak, lV, Al, Am, fk, An, fl, C, Ao, lW, cW, Ap int32
	var Aq, Ar, As, At, n, Au, lX, cX, Av, Aw, Ax, Ay, Az, G, AA, AB int32
	var AC, AD, lY, U, lZ, AE, AF, AG, AH, AI, l4, AJ, AK, AL, AM, fm int32
	var l5, l6, AN, l7, AO, AP, l8, AQ, AR, fn, AS, fo, cY, ac, cZ, l9 int32
	var ma, AT, AU, AV, AW, AX, AY, mb, AZ, A0, mc, A1, A2, aR, md, me int32
	var A3, mf, c0, mg, fp, c1, mh, mi, A4, A5, A6, A7, A8, A9, fq, aS int32
	var Ba, mj, fr, Bb, mk, Bc, Bd, ml, Be, Bf, c2, ad, c3, mm, mn, Bg int32
	var Bh, Bi, Bj, Bk, Bl, mo, Bm, Bn, mp, Bo, Bp, aT, mq, mr, Bq, c4 int32
	var ms, mt, fs, c5, mu, mv, ft, Br, Bs, Bt, mw, c6, Bu, Bv, Bw, Bx int32
	var By, Bz, aU, z, ae, c7, mx, my, BA, BB, BC, BD, BE, BF, mz, BG int32
	var BH, mA, BI, BJ, aV, mB, mC, BK, c8, mD, mE, fu, c9, mF, mG, fv int32
	var A, da, af, db, mH, mI, BL, BM, BN, BO, BP, BQ, mJ, BR, BS, mK int32
	var BT, BU, aW, mL, mM, BV, dc, mN, mO, fw, dd, mP, mQ, fx, de, BW int32
	var BX, e, BY, BZ, mR, df, B0, B1, B2, B3, B4, aX int32
	var B5, B6, B7, B8, mS int64
	_, _, _, _, _ = xs, xG, xV, Af, AN
	fy = 0
	mT = m.G0
	c = mT - 256
	m.G0 = c
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fz == fy {
		a1 = 1
		goto y
	}
	aY = fz
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = 0
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	switch mU - 1024 {
	case 0:
		goto z
	default:
		a1 = fA
	case 6:
		goto a4
	}
y:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f0 = dn + 1
	if f0 < 0 {
		goto a5
	}
	g = l0 + 12
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dn == m8 {
		goto a6
	}
	f1 = f0
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f1
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nc = 228
	*(*uint8)(unsafe.Add(a, uint32(nb+dn))) = uint8(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	do = nd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = do
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ne) < uint32(do) {
		goto a8
	}
a9:
	a2 = l1 + 16
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(f2)
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(f2)
	if a1 != 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	qR = Fn3056(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		goto bc
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = ay + 1
	qS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if qS == 0 {
		goto bd
	}
	if bv < 0 {
		goto be
	}
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == rR {
		goto bf
	}
	hV = bv
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hV
	rU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rV = 2
	*(*uint8)(unsafe.Add(a, uint32(rU+ay))) = uint8(rV)
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	P = rW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = P
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(rX) < uint32(P) {
		goto bh
	}
bi:
	rY = 15
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0 + 416
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = base.I64_extend_i32_u(P) | 4294967296
	hW = l0 + 188
	hX = c + 61
	hY = a2
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(hY)))
	if L == 0 {
		goto ah
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if hZ == 1097 {
		goto bk
	}
	bE = L
	h1 = hZ
bl:
	if h1&65535 != 1148 {
		goto bm
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	r3 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	ai = r3
	d0 = r2
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	r4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(r4)
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	r5 = base.B2i32(h2 == 1024)
	if h2 == 1024 {
		Z = 0
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h3 = d2 + 1
	if h3 < 0 {
		goto bo
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d2 == r7 {
		goto bp
	}
	h6 = h3
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h6
	sa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sb = 173
	*(*uint8)(unsafe.Add(a, uint32(sa+d2))) = uint8(sb)
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(sc) < uint32(h7) {
		goto br
	}
bs:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	sd = Fn3047(m, l0, ai, l2, c+168)
	a = m.M
	b = m.StepsLeft
	if sd == 0 {
		G = 1
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d3 != bF {
		goto bt
	}
bu:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	switch ic {
	case 0:
		Z = ic
		goto p
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	case 4:
		aC = 2
		goto q
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
by:
	a1 = 1
	goto y
z:
	fZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if fZ != 0 {
		aY = fZ
		goto a3
	}
	goto by
a4:
	O = c + 208
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+392)))
	if mV != 0 {
		goto bz
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fP == 0 {
		goto k
	}
	a0 = ah + 8
	fQ = fP << 4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if mZ == ag {
		fV = a0
		dl = 0
		goto aj
	}
	fR = 16
	fS = fQ - fR
	if fS != 0 {
		a0 = a0 + fR
		fQ = fS
		goto bA
	}
k:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	fY = 0
	if base.B2i32(m1 == fY)|base.B2i32(ag == 536871015) == fY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
ak:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+216)))
	if m3 != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+168, ao, l0, ag)
	a = m.M
	b = m.StepsLeft
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	dm = m5
bD:
	if dm&254 == 4 {
		goto z
	}
	if dm&255 != 6 {
		a1 = fA
		goto y
	}
	goto z
aj:
	fW = 0
	*(*uint16)(unsafe.Add(a, uint32(O)+9)) = uint16(fW)
	m0 = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(m0)
	*(*uint8)(unsafe.Add(a, uint32(O)+11)) = uint8(fW)
	if dl != 0 {
		goto bE
	}
	fX = fV
bF:
	B5 = *(*int64)(unsafe.Add(a, uint32(fX)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = B5
	goto ak
al:
	if uint32(fT) < 2 {
		goto k
	}
	fV = 0
	dl = fU
	goto aj
bz:
	mW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if mW == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fB = -2
	fC = ag * -1640531527
	if uint32(fC) <= 1 {
		goto bG
	}
	aZ = fC & fB
bH:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dg = int32(uint32(aZ) >> (uint(fD) % 32))
	dh = *(*int32)(unsafe.Add(a, uint32(ap+dg<<2)))
	if dh == 0 {
		goto k
	}
	fE = 32 - fD
	if ap != 0 {
		goto bI
	}
	fF = 0
bJ:
	fG = ap + fF<<2
	if aZ == dh&-2 {
		goto bK
	}
bL:
	fI = -1
	fJ = int32(int64(fI<<(uint(fE)%32)) ^ int64(fI))
	fK = fJ & (dg + 1)
	fL = *(*int32)(unsafe.Add(a, uint32(ap+fK<<2)))
	if fL == 0 {
		goto k
	}
	di = 2
	dj = fK
	dk = fL
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == dk&-2 {
		goto bN
	}
bO:
	fN = (di + dj) & fJ
	fO = *(*int32)(unsafe.Add(a, uint32(ap+fN<<2)))
	if fO != 0 {
		di = di + 1
		dj = fN
		dk = fO
		goto bM
	}
	goto k
bG:
	aZ = fB
	goto bH
bI:
	fF = int32(1) << (uint(fE) % 32)
	goto bJ
bK:
	fH = fG + dg<<4
	mX = *(*int32)(unsafe.Add(a, uint32(fH)))
	if ag == mX {
		fT = dh
		fU = fH
		goto al
	}
	goto bL
bN:
	fM = fG + dj<<4
	mY = *(*int32)(unsafe.Add(a, uint32(fM)))
	if ag == mY {
		fT = dk
		fU = fM
		goto al
	}
	goto bO
bE:
	fX = dl
	goto bF
bB:
	m2 = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = m2
	B6 = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(O))) = B6
	goto ak
bC:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	dm = m4
	goto bD
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = c + 256
	m.StepsLeft = b
	return aX
a5:
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m7 = 1
	*(*uint8)(unsafe.Add(a, uint32(m6)+74)) = uint8(m7)
	aX = 0
	goto n
a6:
	m.StepsLeft = b - 1
	m9 = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if m9 != 0 {
		na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		f1 = na + 1
		goto a7
	}
	aX = 0
	goto n
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = do
	goto a9
a:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if BY == 0 {
		aX = e
		goto n
	}
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+244)))
	if BZ == 0 {
		aX = e
		goto n
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if mR != 0 {
		goto bP
	}
bQ:
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	B4 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(B3))) = B4
	aX = e
	goto n
ba:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+244)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+228)) = uint8(H)
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(f3)
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l0
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f4 = dp + f3
	if f4 < H {
		goto bR
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dp == nh {
		goto bS
	}
	f5 = f4
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f5
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nl = 228
	*(*uint8)(unsafe.Add(a, uint32(nk+dp))) = uint8(nl)
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dq = nm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dq
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(nn) < uint32(dq) {
		goto bU
	}
bV:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f6 = dr + 1
	if f6 < 0 {
		goto bW
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dr == nq {
		goto bX
	}
	f7 = f6
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f7
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = nt + 1
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nv = 101
	*(*uint8)(unsafe.Add(a, uint32(nu+dr))) = uint8(nv)
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(nw) < uint32(f8) {
		goto bZ
	}
b0:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if nx == 0 {
		goto A
	}
	o = c + 208
	ny = m.G0
	ds = ny - 16
	m.G0 = ds
	nz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if nz != 0 {
		goto am
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if nA == 0 {
		goto am
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if f9 != 0 {
		goto b1
	}
b2:
	nE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	nF = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nF
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(nG)
am:
	ga = 0
	gb = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	nH = Fn2990(m, gb, 154, c+212)
	a = m.M
	b = m.StepsLeft
	if nH == 0 {
		a4 = ga
		goto B
	}
	m.StepsLeft = b - 1
	nI = Fn2991(m, gb, ds+12)
	a = m.M
	b = m.StepsLeft
	if nI == 0 {
		a4 = ga
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aq)+184))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = nJ
	gc = 1
	nK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if nK != 0 {
		a4 = gc
		goto B
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if nL != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aq + 424
	nM = *(*int32)(unsafe.Add(a, uint32(aq)+424))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = nM
	*(*int32)(unsafe.Add(a, uint32(aq)+424)) = c + 228
	nN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+80))
	nP = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(nP)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = nO
	a4 = gc
B:
	m.G0 = ds + 16
	if a4 == 0 {
		e = H
		goto a
	}
	m.StepsLeft = b - 1
	nQ = Fn3011(m, l0, 76, 536871163)
	a = m.M
	b = m.StepsLeft
	if nQ == 0 {
		e = H
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gd = dt + 1
	if gd < 0 {
		goto b4
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dt == nT {
		goto b5
	}
	ge = gd
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ge
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nX = 231
	*(*uint8)(unsafe.Add(a, uint32(nW+dt))) = uint8(nX)
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(nY) < uint32(gf) {
		goto b7
	}
b8:
	gg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gg != 0 {
		goto b9
	}
ca:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hf = dM + 1
	if hf < 0 {
		goto cb
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dM == qg {
		goto cc
	}
	hg = hf
cd:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hg
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qk = 231
	*(*uint8)(unsafe.Add(a, uint32(qj+dM))) = uint8(qk)
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ql) < uint32(hh) {
		goto ce
	}
cf:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hi = dN + 1
	if hi < 0 {
		goto cg
	}
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dN == qo {
		goto ch
	}
	hj = hi
ci:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hj
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qs = 226
	*(*uint8)(unsafe.Add(a, uint32(qr+dN))) = uint8(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dO = qt - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dO
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(qu) < uint32(dO) {
		goto cj
	}
ck:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if qv == 0 {
		goto A
	}
	dP = 0
	j = c + 208
	qw = m.G0
	ax = qw - 16
	m.G0 = ax
	qx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if qx != 0 {
		goto an
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if qy == 0 {
		goto an
	}
	hk = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if hk != 0 {
		goto cl
	}
cm:
	qC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	qD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qD
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(qE)
an:
	qF = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	qG = Fn2990(m, qF, 153, c+216)
	a = m.M
	b = m.StepsLeft
	if qG == 0 {
		bu = dP
		goto C
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bp != -1 {
		goto cn
	}
	hr = dQ
co:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	qK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(hr)+184)) = qK
	hs = 1
	qL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if qL != 0 {
		bu = hs
		goto C
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if qM != 0 {
		goto cp
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bt + 424
	qN = *(*int32)(unsafe.Add(a, uint32(bt)+424))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = qN
	*(*int32)(unsafe.Add(a, uint32(bt)+424)) = c + 228
	qO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+80))
	qQ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(qQ)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = qP
	bu = hs
C:
	m.G0 = ax + 16
	if bu == 0 {
		e = dP
		goto a
	}
	goto bb
bR:
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ng = 1
	*(*uint8)(unsafe.Add(a, uint32(nf)+74)) = uint8(ng)
	e = H
	goto a
bS:
	m.StepsLeft = b - 1
	ni = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ni == 0 {
		e = H
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f5 = nj + 1
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dq
	goto bV
bW:
	no = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(no)+74)) = uint8(np)
	e = H
	goto a
bX:
	m.StepsLeft = b - 1
	nr = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if nr == 0 {
		e = H
		goto a
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f7 = ns + 1
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f8
	goto b0
b1:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	nB = *(*int32)(unsafe.Add(a, uint32(a3)+140))
	nC = *(*int32)(unsafe.Add(a, uint32(a3)+144))
	*(*int32)(unsafe.Add(a, uint32(nB+nC<<2))) = f9
	nD = *(*int32)(unsafe.Add(a, uint32(a3)+144))
	*(*int32)(unsafe.Add(a, uint32(a3)+144)) = nD + 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(nR)+74)) = uint8(nS)
	e = H
	goto a
b5:
	m.StepsLeft = b - 1
	nU = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if nU == 0 {
		e = H
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ge = nV + 1
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = gf
	goto b8
b9:
	ar = gg
	B = fy
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if nZ == 1024 {
		goto cr
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gh = du + 1
	if gh < 0 {
		goto cs
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if du == n2 {
		goto ct
	}
	gi = gh
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gi
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n6 = 228
	*(*uint8)(unsafe.Add(a, uint32(n5+du))) = uint8(n6)
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dv = n7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dv
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(n8) < uint32(dv) {
		goto cv
	}
cw:
	p = 0
	m.StepsLeft = b - 1
	n9 = Fn3000(m, l0, base.F64_convert_i32_u(B))
	a = m.M
	b = m.StepsLeft
	if n9 == p {
		e = p
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gj = dw + 1
	if gj < 0 {
		goto cx
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dw == oc {
		goto cy
	}
	gk = gj
cz:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gk
	of = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	og = 228
	*(*uint8)(unsafe.Add(a, uint32(of+dw))) = uint8(og)
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dx = oh + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dx
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(oi) < uint32(dx) {
		goto cA
	}
cB:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gl = a5 + 4
	if gl < 0 {
		goto cC
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ol-a5) <= 3 {
		goto cD
	}
	gm = gl
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gm
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	op = 230
	*(*uint8)(unsafe.Add(a, uint32(oo+a5))) = uint8(op)
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dy = oq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dy
	or = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(or) < uint32(dy) {
		goto cF
	}
cG:
	os = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gn = os + a5
	ot = 4
	*(*uint16)(unsafe.Add(a, uint32(gn)+1)) = uint16(ot)
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(gn+3))) = uint8(gp)
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gq = dz + 1
	if gq < gp {
		goto cH
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dz == ow {
		goto cI
	}
	gr = gq
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gr
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	gs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = oz + gs
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oB = 31
	*(*uint8)(unsafe.Add(a, uint32(oA+dz))) = uint8(oB)
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dA = oC - gs
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dA
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(oD) < uint32(dA) {
		goto cK
	}
cL:
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(gt)
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(gt)
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = l0
	q = c + 168
	oE = m.G0
	dB = oE - 16
	m.G0 = dB
	oF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if oF != 0 {
		goto ao
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+36)))
	if oG == 0 {
		goto ao
	}
	gu = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if gu != 0 {
		goto cM
	}
cN:
	oK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	oL = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oL
	oM = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(oM)
ao:
	gv = 0
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	oN = Fn2990(m, gw, 154, c+172)
	a = m.M
	b = m.StepsLeft
	if oN == 0 {
		a7 = gv
		goto D
	}
	m.StepsLeft = b - 1
	oO = Fn2991(m, gw, dB+12)
	a = m.M
	b = m.StepsLeft
	if oO == 0 {
		a7 = gv
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	oP = *(*int32)(unsafe.Add(a, uint32(as)+184))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = oP
	gx = 1
	oQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if oQ != 0 {
		a7 = gx
		goto D
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+36)))
	if oR != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as + 424
	oS = *(*int32)(unsafe.Add(a, uint32(as)+424))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = oS
	*(*int32)(unsafe.Add(a, uint32(as)+424)) = c + 188
	oT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+80))
	oV = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(oV)
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = oU
	a7 = gx
D:
	m.G0 = dB + 16
	if a7 == 0 {
		J = p
		K = B
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gy = dC + 1
	if gy < 0 {
		goto cP
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dC == oY {
		goto cQ
	}
	gz = gy
cR:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gz
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	gA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = o1 + gA
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o3 = 77
	*(*uint8)(unsafe.Add(a, uint32(o2+dC))) = uint8(o3)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dD = o4 - gA
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dD
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(o5) < uint32(dD) {
		goto cS
	}
cT:
	i = c + 168
	gB = 0
	o6 = m.G0
	at = o6 - 16
	m.G0 = at
	o7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if o7 != 0 {
		goto ap
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if o8 == 0 {
		goto ap
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gC != 0 {
		goto cU
	}
cV:
	pc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	pd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pd
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(pe)
ap:
	pf = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	pg = Fn2990(m, pf, 153, c+176)
	a = m.M
	b = m.StepsLeft
	if pg == 0 {
		be = gB
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a9 != -1 {
		goto cW
	}
	gJ = dE
cX:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	pk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(gJ)+184)) = pk
	gK = 1
	pl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if pl != 0 {
		be = gK
		goto E
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if pm != 0 {
		goto cY
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bd + 424
	pn = *(*int32)(unsafe.Add(a, uint32(bd)+424))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = pn
	*(*int32)(unsafe.Add(a, uint32(bd)+424)) = c + 188
	po = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+80))
	pq = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(pq)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = pp
	be = gK
E:
	m.G0 = at + 16
	if be == 0 {
		J = p
		K = B
		goto f
	}
	m.StepsLeft = b - 1
	pr = Fn2994(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	if pr == 0 {
		J = p
		K = B
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gL = dG + 1
	if gL < 0 {
		goto cZ
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dG == pu {
		goto c0
	}
	gM = gL
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gM
	px = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	py = 0
	*(*uint8)(unsafe.Add(a, uint32(px+dG))) = uint8(py)
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dH = pz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dH
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(pA) < uint32(dH) {
		goto c2
	}
c3:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if pB != 0 {
		goto aq
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	if pC == 0 {
		goto aq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if gN != 0 {
		goto c4
	}
c5:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pH
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(pI)
aq:
	au = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if au != -1 {
		goto c6
	}
c7:
	u = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bj == -1 {
		goto c8
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+176))
	if bk != -1 {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(u)+176)) = W
	gZ = W + 5
	if gZ < 0 {
		goto db
	}
	pW = *(*int32)(unsafe.Add(a, uint32(u)+300))
	pX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(pX-W) <= 4 {
		goto dc
	}
	g0 = gZ
dd:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = g0
	p0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	p1 = 151
	*(*uint8)(unsafe.Add(a, uint32(p0+W))) = uint8(p1)
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+184))
	p2 = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(p2) < uint32(g1) {
		goto de
	}
df:
	p3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(p3+W)+1)) = pW
	aw = W
dg:
	g2 = aw - bj
	g3 = 0
	if base.B2i32(g2 < aw)^base.B2i32(g3 < bj) == g3 {
		goto dh
	}
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
di:
	goto ca
ar:
	he = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if he != 0 {
		ar = he
		B = hd
		goto cq
	}
	goto di
cr:
	hd = B + 1
	goto ar
cs:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n1 = 1
	*(*uint8)(unsafe.Add(a, uint32(n0)+74)) = uint8(n1)
	e = 0
	goto a
ct:
	m.StepsLeft = b - 1
	n3 = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if n3 != 0 {
		n4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		gi = n4 + 1
		goto cu
	}
	e = 0
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dv
	goto cw
cx:
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ob = 1
	*(*uint8)(unsafe.Add(a, uint32(oa)+74)) = uint8(ob)
	e = p
	goto a
cy:
	m.StepsLeft = b - 1
	od = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if od == 0 {
		e = p
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gk = oe + 1
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dx
	goto cB
cC:
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(oj)+74)) = uint8(ok)
	e = p
	goto a
cD:
	m.StepsLeft = b - 1
	om = Fn11124(m, g, 4, 128)
	a = m.M
	b = m.StepsLeft
	if om == 0 {
		e = p
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gm = on + 4
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dy
	goto cG
cH:
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ov = 1
	*(*uint8)(unsafe.Add(a, uint32(ou)+74)) = uint8(ov)
	e = p
	goto a
cI:
	m.StepsLeft = b - 1
	ox = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ox == 0 {
		e = p
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gr = oy + 1
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dA
	goto cL
f:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	if p8 != 0 {
		goto dj
	}
dk:
	if J != 0 {
		hd = K
		goto ar
	}
	e = 0
	goto a
cM:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	oH = *(*int32)(unsafe.Add(a, uint32(a6)+140))
	oI = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(oH+oI<<2))) = gu
	oJ = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(a6)+144)) = oJ + 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 0
	goto cN
cO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(oW)+74)) = uint8(oX)
	J = p
	K = B
	goto f
cQ:
	m.StepsLeft = b - 1
	oZ = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if oZ == 0 {
		J = p
		K = B
		goto f
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gz = o0 + 1
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dD
	goto cT
cU:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	o9 = *(*int32)(unsafe.Add(a, uint32(a8)+140))
	pa = *(*int32)(unsafe.Add(a, uint32(a8)+144))
	*(*int32)(unsafe.Add(a, uint32(o9+pa<<2))) = gC
	pb = *(*int32)(unsafe.Add(a, uint32(a8)+144))
	*(*int32)(unsafe.Add(a, uint32(a8)+144)) = pb + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	goto cV
cY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = -1
	m.StepsLeft = b - 1
	ph = Fn2991(m, dE, at+12)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		be = gB
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at)+12))
	gD = ba - a9
	gE = 0
	if base.B2i32(gD < ba)^base.B2i32(gE < a9) == gE {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
do:
	pj = *(*int32)(unsafe.Add(a, uint32(i)))
	gJ = pj
	goto cX
dm:
	pi = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	bb = a9
	gF = gD
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = bb + (pi + 1)
	dF = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gF
	if dF == 0 {
		goto do
	}
	bc = bb + dF
	if base.B2i32(dF < 0) != base.B2i32(bc < bb) {
		goto dl
	}
	gH = ba - bc
	gI = 0
	if base.B2i32(gH < ba)^base.B2i32(gI < bc) == gI {
		bb = bc
		gF = gH
		goto dp
	}
	goto dn
cZ:
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pt = 1
	*(*uint8)(unsafe.Add(a, uint32(ps)+74)) = uint8(pt)
	J = p
	K = B
	goto f
c0:
	m.StepsLeft = b - 1
	pv = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if pv == 0 {
		J = p
		K = B
		goto f
	}
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gM = pw + 1
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dH
	goto c3
c4:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+196))
	pD = *(*int32)(unsafe.Add(a, uint32(bf)+140))
	pE = *(*int32)(unsafe.Add(a, uint32(bf)+144))
	*(*int32)(unsafe.Add(a, uint32(pD+pE<<2))) = gN
	pF = *(*int32)(unsafe.Add(a, uint32(bf)+144))
	*(*int32)(unsafe.Add(a, uint32(bf)+144)) = pF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	goto c5
c6:
	t = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if au == -1 {
		goto dq
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+176))
	if bg != -1 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(t)+176)) = V
	gP = V + 5
	if gP < 0 {
		goto dt
	}
	pL = *(*int32)(unsafe.Add(a, uint32(t)+300))
	pM = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uint32(pM-V) <= 4 {
		goto du
	}
	gQ = gP
dv:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = gQ
	pP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	pQ = 151
	*(*uint8)(unsafe.Add(a, uint32(pP+V))) = uint8(pQ)
	gR = *(*int32)(unsafe.Add(a, uint32(t)+184))
	pR = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(pR) < uint32(gR) {
		goto dw
	}
dx:
	pS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(pS+V)+1)) = pL
	av = V
dy:
	gS = av - au
	gT = 0
	if base.B2i32(gS < av)^base.B2i32(gT < au) == gT {
		goto dz
	}
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if dJ == 0 {
		J = p
		K = B
		goto f
	}
	goto c7
dq:
	dJ = 1
	goto H
as:
	dJ = 0
	goto H
dr:
	gO = bg + 5
	if gO < bg {
		goto G
	}
	if V == gO {
		av = bg
		goto dy
	}
	goto ds
dt:
	pJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pK = 1
	*(*uint8)(unsafe.Add(a, uint32(pJ)+74)) = uint8(pK)
	goto as
du:
	m.StepsLeft = b - 1
	pN = Fn2959(m, t+12, 5)
	a = m.M
	b = m.StepsLeft
	if pN == 0 {
		goto as
	}
	pO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gQ = pO + 5
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = gR
	goto dx
dz:
	pT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bh = au
	gU = gS
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = bh + (pT + 1)
	dI = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gU
	if dI == 0 {
		goto dB
	}
	bi = bh + dI
	if base.B2i32(dI < 0) != base.B2i32(bi < bh) {
		goto G
	}
	gW = av - bi
	gX = 0
	if base.B2i32(gW < av)^base.B2i32(gX < bi) == gX {
		bh = bi
		gU = gW
		goto dA
	}
	goto G
dB:
	dJ = 1
	goto H
I:
	if dL == 0 {
		J = p
		K = B
		goto f
	}
	p5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(p5)
	g8 = c + 128
	m.StepsLeft = b - 1
	p6 = Fn3047(m, l0, ar, l2, g8)
	a = m.M
	b = m.StepsLeft
	if p6 != 0 {
		goto dC
	}
	ha = p
	hb = B
dD:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if 5 <= uint32(p7) {
		goto ai
	}
	J = ha
	K = hb
	goto f
c8:
	dL = 1
	goto I
at:
	dL = 0
	goto I
c9:
	gY = bk + 5
	if gY < bk {
		goto F
	}
	if W == gY {
		aw = bk
		goto dg
	}
	goto da
db:
	pU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pV = 1
	*(*uint8)(unsafe.Add(a, uint32(pU)+74)) = uint8(pV)
	goto at
dc:
	m.StepsLeft = b - 1
	pY = Fn2959(m, u+12, 5)
	a = m.M
	b = m.StepsLeft
	if pY == 0 {
		goto at
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	g0 = pZ + 5
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = g1
	goto df
dh:
	p4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bl = bj
	g4 = g2
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = bl + (p4 + 1)
	dK = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g4
	if dK == 0 {
		goto dF
	}
	bm = bl + dK
	if base.B2i32(dK < 0) != base.B2i32(bm < bl) {
		goto F
	}
	g6 = aw - bm
	g7 = 0
	if base.B2i32(g6 < aw)^base.B2i32(g7 < bm) == g7 {
		bl = bm
		g4 = g6
		goto dE
	}
	goto F
dF:
	dL = 1
	goto I
dC:
	m.StepsLeft = b - 1
	g9 = Fn3048(m, l0, ar, l2, g8)
	a = m.M
	b = m.StepsLeft
	ha = g9
	hb = B + g9
	goto dD
dj:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hc != 0 {
		goto dG
	}
dH:
	qc = *(*int32)(unsafe.Add(a, uint32(c)+188))
	qd = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qd
	goto dk
dG:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+196))
	p9 = *(*int32)(unsafe.Add(a, uint32(bn)+140))
	qa = *(*int32)(unsafe.Add(a, uint32(bn)+144))
	*(*int32)(unsafe.Add(a, uint32(p9+qa<<2))) = hc
	qb = *(*int32)(unsafe.Add(a, uint32(bn)+144))
	*(*int32)(unsafe.Add(a, uint32(bn)+144)) = qb + 1
	goto dH
cb:
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qf = 1
	*(*uint8)(unsafe.Add(a, uint32(qe)+74)) = uint8(qf)
	e = 0
	goto a
cc:
	m.StepsLeft = b - 1
	qh = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if qh != 0 {
		qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		hg = qi + 1
		goto cd
	}
	e = 0
	goto a
ce:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hh
	goto cf
cg:
	qm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qn = 1
	*(*uint8)(unsafe.Add(a, uint32(qm)+74)) = uint8(qn)
	e = 0
	goto a
ch:
	m.StepsLeft = b - 1
	qp = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		qq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		hj = qq + 1
		goto ci
	}
	e = 0
	goto a
cj:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dO
	goto ck
cl:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+28))
	qz = *(*int32)(unsafe.Add(a, uint32(bo)+140))
	qA = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(qz+qA<<2))) = hk
	qB = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(bo)+144)) = qB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	goto cm
cp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = -1
	m.StepsLeft = b - 1
	qH = Fn2991(m, dQ, ax+12)
	a = m.M
	b = m.StepsLeft
	if qH == 0 {
		bu = dP
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	hl = bq - bp
	hm = 0
	if base.B2i32(hl < bq)^base.B2i32(hm < bp) == hm {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	hr = qJ
	goto co
dJ:
	qI = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	br = bp
	hn = hl
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = br + (qI + 1)
	dR = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hn
	if dR == 0 {
		goto dL
	}
	bs = br + dR
	if base.B2i32(dR < 0) != base.B2i32(bs < br) {
		goto dI
	}
	hp = bq - bs
	hq = 0
	if base.B2i32(hp < bq)^base.B2i32(hq < bs) == hq {
		br = bs
		hn = hp
		goto dM
	}
	goto dK
bc:
	e = 0
	goto a
bd:
	if bv < 0 {
		goto dN
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == qV {
		goto dO
	}
	ht = bv
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ht
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qZ = 231
	*(*uint8)(unsafe.Add(a, uint32(qY+ay))) = uint8(qZ)
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(q0) < uint32(hu) {
		goto dQ
	}
dR:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hv = dS + 1
	if hv < 0 {
		goto dS
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dS == q3 {
		goto dT
	}
	hw = hv
dU:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hw
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q7 = 226
	*(*uint8)(unsafe.Add(a, uint32(q6+dS))) = uint8(q7)
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dT = q8 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dT
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(q9) < uint32(dT) {
		goto dV
	}
dW:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hx = dU + 2
	if hx < 0 {
		goto dX
	}
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(rc-dU) <= 1 {
		goto dY
	}
	hy = hx
dZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hy
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	hz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = rf + hz
	rg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rh = 100
	*(*uint16)(unsafe.Add(a, uint32(rg+dU))) = uint16(rh)
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dV = ri - hz
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dV
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(rj) < uint32(dV) {
		goto d0
	}
d1:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if rk != 0 {
		goto d2
	}
d3:
	e = 1
	goto a
dN:
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qU = 1
	*(*uint8)(unsafe.Add(a, uint32(qT)+74)) = uint8(qU)
	e = 0
	goto a
dO:
	m.StepsLeft = b - 1
	qW = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if qW != 0 {
		qX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ht = qX + 1
		goto dP
	}
	e = 0
	goto a
dQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hu
	goto dR
dS:
	q1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q2 = 1
	*(*uint8)(unsafe.Add(a, uint32(q1)+74)) = uint8(q2)
	e = 0
	goto a
dT:
	m.StepsLeft = b - 1
	q4 = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if q4 != 0 {
		q5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		hw = q5 + 1
		goto dU
	}
	e = 0
	goto a
dV:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dT
	goto dW
dX:
	ra = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rb = 1
	*(*uint8)(unsafe.Add(a, uint32(ra)+74)) = uint8(rb)
	e = 0
	goto a
dY:
	m.StepsLeft = b - 1
	rd = Fn11124(m, g, 2, 128)
	a = m.M
	b = m.StepsLeft
	if rd != 0 {
		re = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		hy = re + 2
		goto dZ
	}
	e = 0
	goto a
d0:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dV
	goto d1
d2:
	rl = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if rl != 0 {
		goto au
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+244)))
	if rm == 0 {
		goto au
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if hA != 0 {
		goto d4
	}
d5:
	rq = *(*int32)(unsafe.Add(a, uint32(c)+228))
	rr = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	rs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+244)) = uint8(rs)
au:
	az = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if az == -1 {
		goto av
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if az == -1 {
		goto d6
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+176))
	if bx != -1 {
		goto d7
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(v)+176)) = X
	hC = X + 5
	if hC < 0 {
		goto d9
	}
	rv = *(*int32)(unsafe.Add(a, uint32(v)+300))
	rw = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(rw-X) <= 4 {
		goto ea
	}
	hD = hC
eb:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = hD
	rz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	rA = 151
	*(*uint8)(unsafe.Add(a, uint32(rz+X))) = uint8(rA)
	hE = *(*int32)(unsafe.Add(a, uint32(v)+184))
	rB = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(rB) < uint32(hE) {
		goto ec
	}
ed:
	rC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(rC+X)+1)) = rv
	aA = X
ee:
	hF = aA - az
	hG = 0
	if base.B2i32(hF < aA)^base.B2i32(hG < az) == hG {
		goto ef
	}
J:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+236))
	rn = *(*int32)(unsafe.Add(a, uint32(bw)+140))
	ro = *(*int32)(unsafe.Add(a, uint32(bw)+144))
	*(*int32)(unsafe.Add(a, uint32(rn+ro<<2))) = hA
	rp = *(*int32)(unsafe.Add(a, uint32(bw)+144))
	*(*int32)(unsafe.Add(a, uint32(bw)+144)) = rp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	goto d5
av:
	w = *(*int32)(unsafe.Add(a, uint32(c)+208))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if bA == -1 {
		goto eg
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+176))
	if bB != -1 {
		goto eh
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(w)+176)) = Y
	hM = Y + 5
	if hM < 0 {
		goto ej
	}
	rG = *(*int32)(unsafe.Add(a, uint32(w)+300))
	rH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(rH-Y) <= 4 {
		goto ek
	}
	hN = hM
el:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = hN
	rK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	rL = 151
	*(*uint8)(unsafe.Add(a, uint32(rK+Y))) = uint8(rL)
	hO = *(*int32)(unsafe.Add(a, uint32(w)+184))
	rM = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(rM) < uint32(hO) {
		goto em
	}
en:
	rN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(rN+Y)+1)) = rG
	aB = Y
eo:
	hP = aB - bA
	hQ = 0
	if base.B2i32(hP < aB)^base.B2i32(hQ < bA) == hQ {
		goto ep
	}
K:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if dX != 0 {
		goto av
	}
	e = 0
	goto a
d6:
	dX = 1
	goto L
aw:
	dX = 0
	goto L
d7:
	hB = bx + 5
	if hB < bx {
		goto J
	}
	if X == hB {
		aA = bx
		goto ee
	}
	goto d8
d9:
	rt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ru = 1
	*(*uint8)(unsafe.Add(a, uint32(rt)+74)) = uint8(ru)
	goto aw
ea:
	m.StepsLeft = b - 1
	rx = Fn2959(m, v+12, 5)
	a = m.M
	b = m.StepsLeft
	if rx == 0 {
		goto aw
	}
	ry = *(*int32)(unsafe.Add(a, uint32(v)+20))
	hD = ry + 5
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = hE
	goto ed
ef:
	rD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	by = az
	hH = hF
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = by + (rD + 1)
	dW = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hH
	if dW == 0 {
		goto er
	}
	bz = by + dW
	if base.B2i32(dW < 0) != base.B2i32(bz < by) {
		goto J
	}
	hJ = aA - bz
	hK = 0
	if base.B2i32(hJ < aA)^base.B2i32(hK < bz) == hK {
		by = bz
		hH = hJ
		goto eq
	}
	goto J
er:
	dX = 1
	goto L
M:
	if dZ == 0 {
		e = 0
		goto a
	}
	goto d3
eg:
	dZ = 1
	goto M
ax:
	dZ = 0
	goto M
eh:
	hL = bB + 5
	if hL < bB {
		goto K
	}
	if Y == hL {
		aB = bB
		goto eo
	}
	goto ei
ej:
	rE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rF = 1
	*(*uint8)(unsafe.Add(a, uint32(rE)+74)) = uint8(rF)
	goto ax
ek:
	m.StepsLeft = b - 1
	rI = Fn2959(m, w+12, 5)
	a = m.M
	b = m.StepsLeft
	if rI == 0 {
		goto ax
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hN = rJ + 5
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = hO
	goto en
ep:
	rO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bC = bA
	hR = hP
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = bC + (rO + 1)
	dY = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hR
	if dY == 0 {
		goto et
	}
	bD = bC + dY
	if base.B2i32(dY < 0) != base.B2i32(bD < bC) {
		goto K
	}
	hT = aB - bD
	hU = 0
	if base.B2i32(hT < aB)^base.B2i32(hU < bD) == hU {
		bC = bD
		hR = hT
		goto es
	}
	goto K
et:
	dZ = 1
	goto M
be:
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rQ = 1
	*(*uint8)(unsafe.Add(a, uint32(rP)+74)) = uint8(rQ)
	e = 0
	goto a
bf:
	m.StepsLeft = b - 1
	rS = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if rS == 0 {
		e = 0
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hV = rT + 1
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = P
	goto bi
r:
	BW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	BX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BX
	e = de
	goto a
g:
	de = 0
	goto r
ah:
	m.StepsLeft = b - 1
	AB = Fn2993(m, l0)
	a = m.M
	b = m.StepsLeft
	if AB == 0 {
		goto g
	}
	AC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if AC != -1 {
		goto eu
	}
ev:
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	if Br != 0 {
		goto ew
	}
ex:
	de = 1
	goto r
ey:
	if G != 13 {
		goto g
	}
	goto ah
bk:
	h0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	bE = h0
	h1 = r1
	goto bl
bm:
	ai = bE
	d0 = 0
	goto bn
e:
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	if 5 <= uint32(AA) {
		goto ai
	}
	if G == 0 {
		hY = L + 12
		goto bj
	}
	goto ey
p:
	if L == d1 {
		goto ez
	}
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if sw != 1097 {
		goto eA
	}
	it = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(it)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	bJ = 1
	s = c + 128
	sQ = m.G0
	d8 = sQ - 16
	m.G0 = d8
	sR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if sR != 0 {
		goto ay
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+36)))
	if sS == 0 {
		goto ay
	}
	iu = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if iu != 0 {
		goto eB
	}
eC:
	sW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	sX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sX
	sY = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(sY)
ay:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	sZ = Fn2990(m, iw, 154, c+132)
	a = m.M
	b = m.StepsLeft
	if sZ == 0 {
		bL = iv
		goto N
	}
	m.StepsLeft = b - 1
	s0 = Fn2991(m, iw, d8+12)
	a = m.M
	b = m.StepsLeft
	if s0 == 0 {
		bL = iv
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	s1 = *(*int32)(unsafe.Add(a, uint32(aE)+184))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = s1
	ix = 1
	s2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if s2 != 0 {
		bL = ix
		goto N
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+36)))
	if s3 != 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aE + 424
	s4 = *(*int32)(unsafe.Add(a, uint32(aE)+424))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = s4
	*(*int32)(unsafe.Add(a, uint32(aE)+424)) = c + 148
	s5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+80))
	s7 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = s6
	bL = ix
N:
	m.G0 = d8 + 16
	if bL == 0 {
		h = bJ
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iy = bM + 5
	if iy < 0 {
		goto eE
	}
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ta-bM) <= 4 {
		goto eF
	}
	iz = iy
eG:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iz
	td = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = td + iA
	te = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tf = 106
	*(*uint8)(unsafe.Add(a, uint32(te+bM))) = uint8(tf)
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	d9 = tg + iA
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d9
	th = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(th) < uint32(d9) {
		goto eH
	}
eI:
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(ti+bM)+1)) = ea
	k = c + 128
	tj = m.G0
	aF = tj - 16
	m.G0 = aF
	tk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if tk != 0 {
		goto az
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if tl == 0 {
		goto az
	}
	iB = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if iB != 0 {
		goto eJ
	}
eK:
	tp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	tq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tq
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(tr)
az:
	ts = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	tt = Fn2990(m, ts, 153, c+136)
	a = m.M
	b = m.StepsLeft
	if tt == 0 {
		bT = ea
		goto O
	}
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bO != -1 {
		goto eL
	}
	iI = eb
eM:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = -1
	tx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(iI)+184)) = tx
	iJ = 1
	ty = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ty != 0 {
		bT = iJ
		goto O
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if tz != 0 {
		goto eN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bS + 424
	tA = *(*int32)(unsafe.Add(a, uint32(bS)+424))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = tA
	*(*int32)(unsafe.Add(a, uint32(bS)+424)) = c + 148
	tB = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+80))
	tD = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(tD)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = tC
	bT = iJ
O:
	m.G0 = aF + 16
	if bT == 0 {
		h = bJ
		goto b
	}
eO:
	aj = Z + 1
	if aj|1 == 0 {
		goto eP
	}
	if base.B2i32(aj != 1)|0 == 0 {
		goto eQ
	}
	if 16777215 < uint32(aj) {
		goto eR
	}
	tS = int32(uint32(aj) >> 16)
	iO = 2
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iP = bU + 4
	if iP < 0 {
		goto P
	}
	tT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(tT-bU) <= 3 {
		goto eT
	}
	iQ = iP
eU:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iQ
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tX = 230
	*(*uint8)(unsafe.Add(a, uint32(tW+bU))) = uint8(tX)
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eh = tY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eh
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(tZ) < uint32(eh) {
		goto eV
	}
eW:
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iR = t0 + bU
	*(*uint16)(unsafe.Add(a, uint32(iR)+1)) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(iR+3))) = uint8(tS)
	iS = iO - 1
	if iS != 0 {
		iO = iS
		goto eS
	}
aA:
	Q = 1
i:
	if Q == 0 {
		goto eX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iT = bV + 5
	if iT < 0 {
		goto eY
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(t4-bV) <= 4 {
		goto eZ
	}
	iV = iT
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iV
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	iW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = t7 + iW
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t9 = 106
	*(*uint8)(unsafe.Add(a, uint32(t8+bV))) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ej = ua + iW
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ej
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ub) < uint32(ej) {
		goto e1
	}
e2:
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(uc+bV)+1)) = iX
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iY = ek + 1
	if iY < iX {
		goto e3
	}
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ek == ue {
		goto e4
	}
	i1 = iY
e5:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i1
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ui = 5
	*(*uint8)(unsafe.Add(a, uint32(uh+ek))) = uint8(ui)
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	el = uj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = el
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(uk) < uint32(el) {
		goto e6
	}
e7:
	m.StepsLeft = b - 1
	ul = Fn3057(m, l0)
	a = m.M
	b = m.StepsLeft
	if ul == 0 {
		goto e8
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i2 = em + 1
	if i2 < 0 {
		goto e9
	}
	un = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if em == un {
		goto fa
	}
	i5 = i2
fb:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i5
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ur = 226
	*(*uint8)(unsafe.Add(a, uint32(uq+em))) = uint8(ur)
	us = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	en = us - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = en
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ut) < uint32(en) {
		goto fc
	}
fd:
	if L == d1 {
		goto aB
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if uu != 0 {
		goto aC
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if uv == 0 {
		goto aC
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if i6 != 0 {
		goto fe
	}
ff:
	uz = *(*int32)(unsafe.Add(a, uint32(c)+148))
	uA = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uA
	uB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(uB)
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if aG == -1 {
		goto aD
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aG == -1 {
		goto fg
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+176))
	if bX != -1 {
		goto fh
	}
fi:
	*(*int32)(unsafe.Add(a, uint32(x)+176)) = aa
	i8 = aa + 5
	if i8 < 0 {
		goto fj
	}
	uE = *(*int32)(unsafe.Add(a, uint32(x)+300))
	uF = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(uF-aa) <= 4 {
		goto fk
	}
	i9 = i8
fl:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = i9
	uI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	uJ = 151
	*(*uint8)(unsafe.Add(a, uint32(uI+aa))) = uint8(uJ)
	ja = *(*int32)(unsafe.Add(a, uint32(x)+184))
	uK = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(uK) < uint32(ja) {
		goto fm
	}
fn:
	uL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(uL+aa)+1)) = uE
	aH = aa
fo:
	jb = aH - aG
	jc = 0
	if base.B2i32(jb < aH)^base.B2i32(jc < aG) == jc {
		goto fp
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	h4 = 1
	r6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r6)+74)) = uint8(h4)
	G = h4
	goto e
bp:
	h5 = 1
	m.StepsLeft = b - 1
	r8 = Fn11124(m, g, h5, 128)
	a = m.M
	b = m.StepsLeft
	if r8 == 0 {
		G = h5
		goto e
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h6 = r9 + 1
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h7
	goto bs
bt:
	h8 = d3 - bF
	if base.B2i32(h8 < d3) != base.B2i32(0 < bF) {
		goto h
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	se = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h9 == se {
		goto fq
	}
	ib = h9
fr:
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	bG = sh + ib<<4
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = h8
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bG))) = 3
	si = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = si + 1
	goto bu
fq:
	ia = 1
	m.StepsLeft = b - 1
	sf = Fn11042(m, hW, ia, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if sf == 0 {
		G = ia
		goto e
	}
	sg = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ib = sg
	goto fr
q:
	m.StepsLeft = b - 1
	sm = Fn11126(m, l0, aC, 232)
	a = m.M
	b = m.StepsLeft
	if sm == 0 {
		G = 1
		goto e
	}
	Z = aC
	goto p
bv:
	ig = 0
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if sl == ig {
		Z = ig
		goto p
	}
	aC = 1
	goto q
bx:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if sk != 0 {
		goto fs
	}
	ie = 3
ft:
	aC = ie
	goto q
bw:
	sj = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if sj != 0 {
		goto fu
	}
	id = 2
fv:
	aC = id
	goto q
fu:
	id = 1
	goto fv
fs:
	ie = 2
	goto ft
c:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if Au == 0 {
		G = n
		goto e
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if lX != 0 {
		goto fw
	}
fx:
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Az = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = Az
	G = n
	goto e
aE:
	eD = 1
	aK = Z + eD
	if aK|1 == 0 {
		goto fy
	}
	if base.B2i32(aK != 1)|0 == 0 {
		goto fz
	}
	if 16777215 < uint32(aK) {
		goto fA
	}
	wm = int32(uint32(aK) >> 16)
	j5 = 2
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j6 = ce + 4
	if j6 < 0 {
		goto R
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(wn-ce) <= 3 {
		goto fC
	}
	j7 = j6
fD:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j7
	wq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wr = 230
	*(*uint8)(unsafe.Add(a, uint32(wq+ce))) = uint8(wr)
	ws = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eI = ws + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eI
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(wt) < uint32(eI) {
		goto fE
	}
fF:
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j8 = wu + ce
	*(*uint16)(unsafe.Add(a, uint32(j8)+1)) = uint16(aK)
	*(*uint8)(unsafe.Add(a, uint32(j8+3))) = uint8(wm)
	j9 = j5 - 1
	if j9 != 0 {
		j5 = j9
		goto fB
	}
aF:
	R = 1
j:
	if R == 0 {
		n = eD
		goto c
	}
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(hX))) = uint16(aL)
	*(*uint8)(unsafe.Add(a, uint32(hX)+2)) = uint8(aL)
	wx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(wx)
	wy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wy
	ka = c + 56
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+4)))
	if wA != 0 {
		goto fG
	}
fH:
	if wz == 1 {
		goto fI
	}
	kb = 117
fJ:
	eK = 0
	m.StepsLeft = b - 1
	wD = Fn3005(m, l0, kb, eK, eK)
	a = m.M
	b = m.StepsLeft
	if wD == eK {
		cf = aL
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kc = eL + 2
	if kc < 0 {
		goto fK
	}
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(wG-eL) <= 1 {
		goto fL
	}
	kd = kc
fM:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kd
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wK = 102
	*(*uint16)(unsafe.Add(a, uint32(wJ+eL))) = uint16(wK)
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(wL) < uint32(ke) {
		goto fN
	}
fO:
	cf = 1
S:
	kf = cf
fP:
	if kf == 0 {
		n = eD
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kg = eM + 1
	if kg < 0 {
		goto fQ
	}
	wN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eM == wN {
		goto fR
	}
	kj = kg
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kj
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wR = 228
	*(*uint8)(unsafe.Add(a, uint32(wQ+eM))) = uint8(wR)
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eN = wS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eN
	wT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(wT) < uint32(eN) {
		goto fT
	}
fU:
	m.StepsLeft = b - 1
	wU = Fn3011(m, l0, 76, 536871011)
	a = m.M
	b = m.StepsLeft
	if wU == 0 {
		goto fV
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kk = eO + 1
	if kk < 0 {
		goto fW
	}
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eO == wW {
		goto fX
	}
	kn = kk
fY:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kn
	wZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w0 = 228
	*(*uint8)(unsafe.Add(a, uint32(wZ+eO))) = uint8(w0)
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eP = w1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eP
	w2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(w2) < uint32(eP) {
		goto fZ
	}
f0:
	D = 1
	m.StepsLeft = b - 1
	w3 = Fn11126(m, l0, (Z+2)&255, 233)
	a = m.M
	b = m.StepsLeft
	if w3 == 0 {
		n = D
		goto c
	}
	ko = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ko)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(ko)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	d = c + 56
	w4 = m.G0
	eQ = w4 - 16
	m.G0 = eQ
	w5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w5 != 0 {
		goto aG
	}
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if w6 == 0 {
		goto aG
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if kp != 0 {
		goto f1
	}
f2:
	xa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	xb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xb
	xc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(xc)
aG:
	kq = 0
	kr = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	xd = Fn2990(m, kr, 154, c+60)
	a = m.M
	b = m.StepsLeft
	if xd == 0 {
		ch = kq
		goto T
	}
	m.StepsLeft = b - 1
	xe = Fn2991(m, kr, eQ+12)
	a = m.M
	b = m.StepsLeft
	if xe == 0 {
		ch = kq
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	xf = *(*int32)(unsafe.Add(a, uint32(aM)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = xf
	ks = 1
	xg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if xg != 0 {
		ch = ks
		goto T
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if xh != 0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM + 424
	xi = *(*int32)(unsafe.Add(a, uint32(aM)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = xi
	*(*int32)(unsafe.Add(a, uint32(aM)+424)) = c + 76
	xj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+80))
	xl = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(xl)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = xk
	ch = ks
T:
	m.G0 = eQ + 16
	if ch == 0 {
		C = D
		goto d
	}
	xm = 226
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kt = ci + 1
	if kt < 0 {
		goto f4
	}
	xp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ci == xp {
		goto f5
	}
	ku = kt
f6:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ku
	xs = 25498768
	xt = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if xt&1 != 0 {
		goto f7
	}
f8:
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(xv+ci))) = uint8(xm)
	kv = int32(*(*int8)(unsafe.Add(a, _consts[183])))
	if 0 <= kv {
		kw = kv
		goto f9
	}
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(xw+ci)+1)))
	kw = xx + 2
f9:
	xy = int32(*(*int8)(unsafe.Add(a, _consts[184])))
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eR = xy + (xz - kw)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eR
	xA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(xA) < uint32(eR) {
		goto ga
	}
gb:
	eS = 1
aH:
	if eS == 0 {
		C = D
		goto d
	}
	kx = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ky = cj + 1
	if ky < kx {
		goto gc
	}
	xD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cj == xD {
		goto gd
	}
	kz = ky
ge:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kz
	xG = 25496960
	xH = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if xH&1 != 0 {
		goto gf
	}
gg:
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(xJ+cj))) = uint8(kx)
	kA = int32(*(*int8)(unsafe.Add(a, _consts[186])))
	if 0 <= kA {
		kB = kA
		goto gh
	}
	xK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(xK+cj)+1)))
	kB = xL + 2
gh:
	xM = int32(*(*int8)(unsafe.Add(a, _consts[187])))
	xN = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eT = xM + (xN - kB)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eT
	xO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(xO) < uint32(eT) {
		goto gi
	}
gj:
	eU = 1
aI:
	if eU == 0 {
		C = D
		goto d
	}
	xP = 236
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kC = ck + 1
	if kC < 0 {
		goto gk
	}
	xS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ck == xS {
		goto gl
	}
	kD = kC
gm:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kD
	xV = 25498848
	xW = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if xW&1 != 0 {
		goto gn
	}
gp:
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(xY+ck))) = uint8(xP)
	kE = int32(*(*int8)(unsafe.Add(a, _consts[189])))
	if 0 <= kE {
		kF = kE
		goto gq
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(xZ+ck)+1)))
	kF = x0 + 2
gq:
	x1 = int32(*(*int8)(unsafe.Add(a, _consts[190])))
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eV = x1 + (x2 - kF)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eV
	x3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(x3) < uint32(eV) {
		goto gr
	}
gs:
	eW = 1
aJ:
	if eW == 0 {
		C = D
		goto d
	}
	kG = 0
	x4 = m.G0
	aN = x4 - 16
	m.G0 = aN
	x5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x5 != 0 {
		goto aK
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if x6 == 0 {
		goto aK
	}
	kH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if kH != 0 {
		goto gt
	}
gu:
	ya = *(*int32)(unsafe.Add(a, uint32(d)+20))
	yb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yb
	yc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(yc)
aK:
	yd = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ye = Fn2990(m, yd, 153, c+64)
	a = m.M
	b = m.StepsLeft
	if ye == 0 {
		cr = kG
		goto U
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cm != -1 {
		goto gv
	}
	kO = eX
gw:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	yi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kO)+184)) = yi
	kP = 1
	yj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if yj != 0 {
		cr = kP
		goto U
	}
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if yk != 0 {
		goto gx
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cq + 424
	yl = *(*int32)(unsafe.Add(a, uint32(cq)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = yl
	*(*int32)(unsafe.Add(a, uint32(cq)+424)) = c + 76
	ym = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+80))
	yo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(yo)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = yn
	cr = kP
U:
	m.G0 = aN + 16
	if cr == 0 {
		C = D
		goto d
	}
	m.StepsLeft = b - 1
	yp = Fn3011(m, l0, 76, 536871406)
	a = m.M
	b = m.StepsLeft
	if yp == 0 {
		C = D
		goto d
	}
	yq = m.G0
	S = yq - 16
	m.G0 = S
	yr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if yr != 0 {
		goto aL
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if ys == 0 {
		goto aL
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if kQ != 0 {
		goto gy
	}
gz:
	yw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	yx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yx
	yy = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(yy)
aL:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ct == -1 {
		goto aM
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = -1
	m.StepsLeft = b - 1
	yz = Fn2991(m, kR, S+8)
	a = m.M
	b = m.StepsLeft
	if yz == 0 {
		goto gA
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	kS = cu - ct
	kT = 0
	if base.B2i32(kS < cu)^base.B2i32(kT < ct) == kT {
		goto gB
	}
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	vq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d7 == vq {
		goto gD
	}
	jH = ir
gE:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jH
	vt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vu = 0
	*(*uint8)(unsafe.Add(a, uint32(vt+d7))) = uint8(vu)
	vv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ew = vv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ew
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(vw) < uint32(ew) {
		goto gF
	}
gG:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jI = ex + 1
	if jI < 0 {
		goto gH
	}
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ex == vy {
		goto gI
	}
	jL = jI
gJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jL
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vC = 236
	*(*uint8)(unsafe.Add(a, uint32(vB+ex))) = uint8(vC)
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(vD) < uint32(jM) {
		goto gK
	}
gL:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jN = ey + 1
	if jN < 0 {
		goto gM
	}
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ey == vF {
		goto gN
	}
	jQ = jN
gO:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jQ
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vJ = 3
	*(*uint8)(unsafe.Add(a, uint32(vI+ey))) = uint8(vJ)
	vK = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ez = vK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ez
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(vL) < uint32(ez) {
		goto gP
	}
gQ:
	eA = 1
	m.StepsLeft = b - 1
	vM = Fn11126(m, l0, (Z+eA)&255, 233)
	a = m.M
	b = m.StepsLeft
	if vM == 0 {
		n = eA
		goto c
	}
	l = c + 128
	jR = 0
	vN = m.G0
	aJ = vN - 16
	m.G0 = aJ
	vO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if vO != 0 {
		goto aN
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if vP == 0 {
		goto aN
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if jS != 0 {
		goto gR
	}
gS:
	vT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	vU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vU
	vV = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(vV)
aN:
	vW = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	vX = Fn2990(m, vW, 153, c+136)
	a = m.M
	b = m.StepsLeft
	if vX == 0 {
		cd = jR
		goto V
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b8 != -1 {
		goto gT
	}
	jZ = eB
gU:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = -1
	v1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(jZ)+184)) = v1
	j0 = 1
	v2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if v2 != 0 {
		cd = j0
		goto V
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+36)))
	if v3 != 0 {
		goto gV
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cc + 424
	v4 = *(*int32)(unsafe.Add(a, uint32(cc)+424))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v4
	*(*int32)(unsafe.Add(a, uint32(cc)+424)) = c + 148
	v5 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+80))
	v7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(v7)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = v6
	cd = j0
V:
	m.G0 = aJ + 16
	if cd == 0 {
		n = eA
		goto c
	}
	goto aE
gW:
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(jF)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(jF)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	goto aE
b:
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if vk == 0 {
		G = h
		goto e
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if jE != 0 {
		goto gX
	}
gY:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+148))
	vp = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vp
	G = h
	goto e
ez:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ih = d4 + 1
	if ih < 0 {
		goto gZ
	}
	so = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d4 == so {
		goto g0
	}
	ik = ih
g1:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ik
	sr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ss = 226
	*(*uint8)(unsafe.Add(a, uint32(sr+d4))) = uint8(ss)
	st = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	d5 = st - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d5
	su = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(su) < uint32(d5) {
		goto g2
	}
g3:
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if sv != 1097 {
		goto gW
	}
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(il)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(il)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	goto eO
gZ:
	ii = 1
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(sn)+74)) = uint8(ii)
	G = ii
	goto e
g0:
	ij = 1
	m.StepsLeft = b - 1
	sp = Fn11124(m, g, ij, 128)
	a = m.M
	b = m.StepsLeft
	if sp == 0 {
		G = ij
		goto e
	}
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ik = sq + 1
	goto g1
g2:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d5
	goto g3
eA:
	im = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(im)
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(im)
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	r = c + 128
	sx = m.G0
	d6 = sx - 16
	m.G0 = d6
	sy = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if sy != 0 {
		goto aO
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if sz == 0 {
		goto aO
	}
	in = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if in != 0 {
		goto g4
	}
g5:
	sD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	sE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sE
	sF = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(sF)
aO:
	io = 0
	ip = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	sG = Fn2990(m, ip, 154, c+132)
	a = m.M
	b = m.StepsLeft
	if sG == 0 {
		bI = io
		goto W
	}
	m.StepsLeft = b - 1
	sH = Fn2991(m, ip, d6+12)
	a = m.M
	b = m.StepsLeft
	if sH == 0 {
		bI = io
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	sI = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = sI
	iq = 1
	sJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if sJ != 0 {
		bI = iq
		goto W
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if sK != 0 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aD + 424
	sL = *(*int32)(unsafe.Add(a, uint32(aD)+424))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = sL
	*(*int32)(unsafe.Add(a, uint32(aD)+424)) = c + 148
	sM = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+80))
	sO = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(sO)
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = sN
	bI = iq
W:
	m.G0 = d6 + 16
	if bI == 0 {
		n = 1
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ir = d7 + 1
	if 0 <= ir {
		goto gC
	}
	is = 1
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(sP)+74)) = uint8(is)
	n = is
	goto c
g4:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	sA = *(*int32)(unsafe.Add(a, uint32(bH)+140))
	sB = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int32)(unsafe.Add(a, uint32(sA+sB<<2))) = in
	sC = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int32)(unsafe.Add(a, uint32(bH)+144)) = sC + 1
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	goto g5
g6:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+28))
	sT = *(*int32)(unsafe.Add(a, uint32(bK)+140))
	sU = *(*int32)(unsafe.Add(a, uint32(bK)+144))
	*(*int32)(unsafe.Add(a, uint32(sT+sU<<2))) = iu
	sV = *(*int32)(unsafe.Add(a, uint32(bK)+144))
	*(*int32)(unsafe.Add(a, uint32(bK)+144)) = sV + 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = 0
	goto eC
eD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s9 = 1
	*(*uint8)(unsafe.Add(a, uint32(s8)+74)) = uint8(s9)
	h = bJ
	goto b
eF:
	m.StepsLeft = b - 1
	tb = Fn11124(m, g, 5, 128)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		h = bJ
		goto b
	}
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iz = tc + 5
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d9
	goto eI
eJ:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+28))
	tm = *(*int32)(unsafe.Add(a, uint32(bN)+140))
	tn = *(*int32)(unsafe.Add(a, uint32(bN)+144))
	*(*int32)(unsafe.Add(a, uint32(tm+tn<<2))) = iB
	to = *(*int32)(unsafe.Add(a, uint32(bN)+144))
	*(*int32)(unsafe.Add(a, uint32(bN)+144)) = to + 1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	goto eK
eN:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = -1
	m.StepsLeft = b - 1
	tu = Fn2991(m, eb, aF+12)
	a = m.M
	b = m.StepsLeft
	if tu == 0 {
		bT = ea
		goto O
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	iC = bP - bO
	iD = 0
	if base.B2i32(iC < bP)^base.B2i32(iD < bO) == iD {
		goto g8
	}
g9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	tw = *(*int32)(unsafe.Add(a, uint32(k)))
	iI = tw
	goto eM
g8:
	tv = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	bQ = bO
	iE = iC
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = bQ + (tv + 1)
	ec = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iE
	if ec == 0 {
		goto ha
	}
	bR = bQ + ec
	if base.B2i32(ec < 0) != base.B2i32(bR < bQ) {
		goto g7
	}
	iG = bP - bR
	iH = 0
	if base.B2i32(iG < bP)^base.B2i32(iH < bR) == iH {
		bQ = bR
		iE = iG
		goto hb
	}
	goto g9
P:
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t2 = 1
	*(*uint8)(unsafe.Add(a, uint32(t1)+74)) = uint8(t2)
	Q = 0
	goto i
eR:
	ei = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, ei, 293, ei)
	a = m.M
	b = m.StepsLeft
	Q = ei
	goto i
eP:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iK = ed + 1
	if iK < 0 {
		goto P
	}
	tE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ed == tE {
		goto hc
	}
	iL = iK
hd:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iL
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tI = 228
	*(*uint8)(unsafe.Add(a, uint32(tH+ed))) = uint8(tI)
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ee = tJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ee
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ee) <= uint32(tK) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ee
	Q = 1
	goto i
hc:
	m.StepsLeft = b - 1
	tF = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if tF != 0 {
		tG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		iL = tG + 1
		goto hd
	}
	Q = 0
	goto i
eQ:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iM = ef + 1
	if iM < 0 {
		goto P
	}
	tL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ef == tL {
		goto he
	}
	iN = iM
hf:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iN
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tP = 229
	*(*uint8)(unsafe.Add(a, uint32(tO+ef))) = uint8(tP)
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eg = tQ + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eg
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eg) <= uint32(tR) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eg
	Q = 1
	goto i
he:
	m.StepsLeft = b - 1
	tM = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if tM != 0 {
		tN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		iN = tN + 1
		goto hf
	}
	Q = 0
	goto i
eT:
	m.StepsLeft = b - 1
	tU = Fn2959(m, l0+12, 4)
	a = m.M
	b = m.StepsLeft
	if tU != 0 {
		tV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		iQ = tV + 4
		goto eU
	}
	Q = 0
	goto i
eV:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eh
	goto eW
eX:
	h = 1
	goto b
eY:
	iU = 1
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(t3)+74)) = uint8(iU)
	h = iU
	goto b
eZ:
	m.StepsLeft = b - 1
	t5 = Fn11124(m, g, 5, 128)
	a = m.M
	b = m.StepsLeft
	if t5 != 0 {
		t6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		iV = t6 + 5
		goto e0
	}
	h = 1
	goto b
e1:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ej
	goto e2
e3:
	iZ = 1
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ud)+74)) = uint8(iZ)
	h = iZ
	goto b
e4:
	i0 = 1
	m.StepsLeft = b - 1
	uf = Fn11124(m, g, i0, 128)
	a = m.M
	b = m.StepsLeft
	if uf == 0 {
		h = i0
		goto b
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i1 = ug + 1
	goto e5
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = el
	goto e7
e8:
	h = 1
	goto b
e9:
	i3 = 1
	um = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(um)+74)) = uint8(i3)
	h = i3
	goto b
fa:
	i4 = 1
	m.StepsLeft = b - 1
	uo = Fn11124(m, g, i4, 128)
	a = m.M
	b = m.StepsLeft
	if uo == 0 {
		h = i4
		goto b
	}
	up = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i5 = up + 1
	goto fb
fc:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = en
	goto fd
aB:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jr = es + 1
	if jr < 0 {
		goto hg
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if es == uZ {
		goto hh
	}
	ju = jr
hi:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ju
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u3 = 3
	*(*uint8)(unsafe.Add(a, uint32(u2+es))) = uint8(u3)
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	et = u4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = et
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(u5) < uint32(et) {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	u6 = Fn11126(m, l0, aj, 233)
	a = m.M
	b = m.StepsLeft
	if u6 == 0 {
		goto hl
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jv = eu + 1
	if jv < 0 {
		goto hm
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eu == u8 {
		goto hn
	}
	jy = jv
ho:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jy
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vc = 173
	*(*uint8)(unsafe.Add(a, uint32(vb+eu))) = uint8(vc)
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(vd) < uint32(jz) {
		goto hp
	}
hq:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	ve = Fn3048(m, l0, ai, l2, c+168)
	a = m.M
	b = m.StepsLeft
	if ve == 0 {
		h = 1
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b4 == ev {
		h = 13
		goto b
	}
	jA = ev - b4
	if base.B2i32(jA < ev) != base.B2i32(0 < b4) {
		goto h
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if jB == vf {
		goto hr
	}
	jD = jB
hs:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	b5 = vi + jD<<4
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b5))) = 3
	vj = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = vj + 1
	h = 13
	goto b
fe:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+156))
	uw = *(*int32)(unsafe.Add(a, uint32(bW)+140))
	ux = *(*int32)(unsafe.Add(a, uint32(bW)+144))
	*(*int32)(unsafe.Add(a, uint32(uw+ux<<2))) = i6
	uy = *(*int32)(unsafe.Add(a, uint32(bW)+144))
	*(*int32)(unsafe.Add(a, uint32(bW)+144)) = uy + 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	goto ff
aD:
	y = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if b0 == -1 {
		goto ht
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+176))
	if b1 != -1 {
		goto hu
	}
hv:
	*(*int32)(unsafe.Add(a, uint32(y)+176)) = ab
	ji = ab + 5
	if ji < 0 {
		goto hw
	}
	uP = *(*int32)(unsafe.Add(a, uint32(y)+300))
	uQ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if uint32(uQ-ab) <= 4 {
		goto hx
	}
	jj = ji
hy:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = jj
	uT = *(*int32)(unsafe.Add(a, uint32(y)+16))
	uU = 151
	*(*uint8)(unsafe.Add(a, uint32(uT+ab))) = uint8(uU)
	jk = *(*int32)(unsafe.Add(a, uint32(y)+184))
	uV = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if uint32(uV) < uint32(jk) {
		goto hz
	}
hA:
	uW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(uW+ab)+1)) = uP
	aI = ab
hB:
	jl = aI - b0
	jm = 0
	if base.B2i32(jl < aI)^base.B2i32(jm < b0) == jm {
		goto hC
	}
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ep != 0 {
		goto aD
	}
	h = 1
	goto b
fg:
	ep = 1
	goto Y
aP:
	ep = 0
	goto Y
fh:
	i7 = bX + 5
	if i7 < bX {
		goto Q
	}
	if aa == i7 {
		aH = bX
		goto fo
	}
	goto fi
fj:
	uC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	uD = 1
	*(*uint8)(unsafe.Add(a, uint32(uC)+74)) = uint8(uD)
	goto aP
fk:
	m.StepsLeft = b - 1
	uG = Fn2959(m, x+12, 5)
	a = m.M
	b = m.StepsLeft
	if uG == 0 {
		goto aP
	}
	uH = *(*int32)(unsafe.Add(a, uint32(x)+20))
	i9 = uH + 5
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = ja
	goto fn
fp:
	uM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bY = aG
	jd = jb
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = bY + (uM + 1)
	eo = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jd
	if eo == 0 {
		goto hE
	}
	bZ = bY + eo
	if base.B2i32(eo < 0) != base.B2i32(bZ < bY) {
		goto Q
	}
	jf = aH - bZ
	jg = 0
	if base.B2i32(jf < aH)^base.B2i32(jg < bZ) == jg {
		bY = bZ
		jd = jf
		goto hD
	}
	goto Q
hE:
	ep = 1
	goto Y
Z:
	if er != 0 {
		goto aB
	}
	h = 1
	goto b
ht:
	er = 1
	goto Z
aQ:
	er = 0
	goto Z
hu:
	jh = b1 + 5
	if jh < b1 {
		goto X
	}
	if ab == jh {
		aI = b1
		goto hB
	}
	goto hv
hw:
	uN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	uO = 1
	*(*uint8)(unsafe.Add(a, uint32(uN)+74)) = uint8(uO)
	goto aQ
hx:
	m.StepsLeft = b - 1
	uR = Fn2959(m, y+12, 5)
	a = m.M
	b = m.StepsLeft
	if uR == 0 {
		goto aQ
	}
	uS = *(*int32)(unsafe.Add(a, uint32(y)+20))
	jj = uS + 5
	goto hy
hz:
	*(*int32)(unsafe.Add(a, uint32(y)+180)) = jk
	goto hA
hC:
	uX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b2 = b0
	jn = jl
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = b2 + (uX + 1)
	eq = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jn
	if eq == 0 {
		goto hG
	}
	b3 = b2 + eq
	if base.B2i32(eq < 0) != base.B2i32(b3 < b2) {
		goto X
	}
	jp = aI - b3
	jq = 0
	if base.B2i32(jp < aI)^base.B2i32(jq < b3) == jq {
		b2 = b3
		jn = jp
		goto hF
	}
	goto X
hG:
	er = 1
	goto Z
hg:
	js = 1
	uY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(uY)+74)) = uint8(js)
	h = js
	goto b
hh:
	jt = 1
	m.StepsLeft = b - 1
	u0 = Fn11124(m, g, jt, 128)
	a = m.M
	b = m.StepsLeft
	if u0 == 0 {
		h = jt
		goto b
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ju = u1 + 1
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = et
	goto hk
hl:
	h = 1
	goto b
hm:
	jw = 1
	u7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(u7)+74)) = uint8(jw)
	h = jw
	goto b
hn:
	jx = 1
	m.StepsLeft = b - 1
	u9 = Fn11124(m, g, jx, 128)
	a = m.M
	b = m.StepsLeft
	if u9 == 0 {
		h = jx
		goto b
	}
	va = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jy = va + 1
	goto ho
hp:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = jz
	goto hq
hr:
	jC = 1
	m.StepsLeft = b - 1
	vg = Fn11042(m, hW, jC, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if vg == 0 {
		h = jC
		goto b
	}
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	jD = vh
	goto hs
gX:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	vl = *(*int32)(unsafe.Add(a, uint32(b6)+140))
	vm = *(*int32)(unsafe.Add(a, uint32(b6)+144))
	*(*int32)(unsafe.Add(a, uint32(vl+vm<<2))) = jE
	vn = *(*int32)(unsafe.Add(a, uint32(b6)+144))
	*(*int32)(unsafe.Add(a, uint32(b6)+144)) = vn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	goto gY
gD:
	jG = 1
	m.StepsLeft = b - 1
	vr = Fn11124(m, g, jG, 128)
	a = m.M
	b = m.StepsLeft
	if vr == 0 {
		n = jG
		goto c
	}
	vs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jH = vs + 1
	goto gE
gF:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ew
	goto gG
gH:
	jJ = 1
	vx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(vx)+74)) = uint8(jJ)
	n = jJ
	goto c
gI:
	jK = 1
	m.StepsLeft = b - 1
	vz = Fn11124(m, g, jK, 128)
	a = m.M
	b = m.StepsLeft
	if vz == 0 {
		n = jK
		goto c
	}
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jL = vA + 1
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = jM
	goto gL
gM:
	jO = 1
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(vE)+74)) = uint8(jO)
	n = jO
	goto c
gN:
	jP = 1
	m.StepsLeft = b - 1
	vG = Fn11124(m, g, jP, 128)
	a = m.M
	b = m.StepsLeft
	if vG == 0 {
		n = jP
		goto c
	}
	vH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jQ = vH + 1
	goto gO
gP:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ez
	goto gQ
gR:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	vQ = *(*int32)(unsafe.Add(a, uint32(b7)+140))
	vR = *(*int32)(unsafe.Add(a, uint32(b7)+144))
	*(*int32)(unsafe.Add(a, uint32(vQ+vR<<2))) = jS
	vS = *(*int32)(unsafe.Add(a, uint32(b7)+144))
	*(*int32)(unsafe.Add(a, uint32(b7)+144)) = vS + 1
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	goto gS
gV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = -1
	m.StepsLeft = b - 1
	vY = Fn2991(m, eB, aJ+12)
	a = m.M
	b = m.StepsLeft
	if vY == 0 {
		cd = jR
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jT = b9 - b8
	jU = 0
	if base.B2i32(jT < b9)^base.B2i32(jU < b8) == jU {
		goto hI
	}
hJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	v0 = *(*int32)(unsafe.Add(a, uint32(l)))
	jZ = v0
	goto gU
hI:
	vZ = *(*int32)(unsafe.Add(a, uint32(eB)+16))
	ca = b8
	jV = jT
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = ca + (vZ + 1)
	eC = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jV
	if eC == 0 {
		goto hK
	}
	cb = ca + eC
	if base.B2i32(eC < 0) != base.B2i32(cb < ca) {
		goto hH
	}
	jX = b9 - cb
	jY = 0
	if base.B2i32(jX < b9)^base.B2i32(jY < cb) == jY {
		ca = cb
		jV = jX
		goto hL
	}
	goto hJ
R:
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ww = 1
	*(*uint8)(unsafe.Add(a, uint32(wv)+74)) = uint8(ww)
	R = 0
	goto j
fA:
	eJ = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, eJ, 293, eJ)
	a = m.M
	b = m.StepsLeft
	R = eJ
	goto j
fy:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j1 = eE + 1
	if j1 < 0 {
		goto R
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eE == v8 {
		goto hM
	}
	j2 = j1
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j2
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wc = 228
	*(*uint8)(unsafe.Add(a, uint32(wb+eE))) = uint8(wc)
	wd = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eF = wd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eF
	we = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eF) <= uint32(we) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eF
	R = 1
	goto j
hM:
	m.StepsLeft = b - 1
	v9 = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if v9 != 0 {
		wa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j2 = wa + 1
		goto hN
	}
	R = 0
	goto j
fz:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j3 = eG + 1
	if j3 < 0 {
		goto R
	}
	wf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eG == wf {
		goto hO
	}
	j4 = j3
hP:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j4
	wi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wj = 229
	*(*uint8)(unsafe.Add(a, uint32(wi+eG))) = uint8(wj)
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eH = wk + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = eH
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eH) <= uint32(wl) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eH
	R = 1
	goto j
hO:
	m.StepsLeft = b - 1
	wg = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if wg != 0 {
		wh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j4 = wh + 1
		goto hP
	}
	R = 0
	goto j
fC:
	m.StepsLeft = b - 1
	wo = Fn2959(m, l0+12, 4)
	a = m.M
	b = m.StepsLeft
	if wo != 0 {
		wp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j7 = wp + 4
		goto fD
	}
	R = 0
	goto j
fE:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eI
	goto fF
fG:
	wB = *(*int32)(unsafe.Add(a, uint32(ka)))
	m.StepsLeft = b - 1
	wC = Fn2985(m, l0, wB)
	a = m.M
	b = m.StepsLeft
	if wC == 0 {
		cf = aL
		goto S
	}
	goto fH
fI:
	kb = 118
	goto fJ
fK:
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wF = 1
	*(*uint8)(unsafe.Add(a, uint32(wE)+74)) = uint8(wF)
	kf = 0
	goto fP
fL:
	m.StepsLeft = b - 1
	wH = Fn2959(m, l0+12, 2)
	a = m.M
	b = m.StepsLeft
	if wH == 0 {
		cf = aL
		goto S
	}
	wI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kd = wI + 2
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ke
	goto fO
fQ:
	kh = 1
	wM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(wM)+74)) = uint8(kh)
	n = kh
	goto c
fR:
	ki = 1
	m.StepsLeft = b - 1
	wO = Fn11124(m, g, ki, 128)
	a = m.M
	b = m.StepsLeft
	if wO == 0 {
		n = ki
		goto c
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kj = wP + 1
	goto fS
fT:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eN
	goto fU
fV:
	n = 1
	goto c
fW:
	kl = 1
	wV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(wV)+74)) = uint8(kl)
	n = kl
	goto c
fX:
	km = 1
	m.StepsLeft = b - 1
	wX = Fn11124(m, g, km, 128)
	a = m.M
	b = m.StepsLeft
	if wX == 0 {
		n = km
		goto c
	}
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kn = wY + 1
	goto fY
fZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eP
	goto f0
d:
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if Ao == 0 {
		n = C
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if lW != 0 {
		goto hQ
	}
hR:
	As = *(*int32)(unsafe.Add(a, uint32(c)+76))
	At = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(As))) = At
	n = C
	goto c
f1:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w7 = *(*int32)(unsafe.Add(a, uint32(cg)+140))
	w8 = *(*int32)(unsafe.Add(a, uint32(cg)+144))
	*(*int32)(unsafe.Add(a, uint32(w7+w8<<2))) = kp
	w9 = *(*int32)(unsafe.Add(a, uint32(cg)+144))
	*(*int32)(unsafe.Add(a, uint32(cg)+144)) = w9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto f2
f3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xo = 1
	*(*uint8)(unsafe.Add(a, uint32(xn)+74)) = uint8(xo)
	eS = 0
	goto aH
f5:
	m.StepsLeft = b - 1
	xq = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if xq != 0 {
		xr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ku = xr + 1
		goto f6
	}
	eS = 0
	goto aH
f7:
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = xu + 1
	goto f8
ga:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eR
	goto gb
gc:
	xB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xC = 1
	*(*uint8)(unsafe.Add(a, uint32(xB)+74)) = uint8(xC)
	eU = 0
	goto aI
gd:
	m.StepsLeft = b - 1
	xE = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if xE != 0 {
		xF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		kz = xF + 1
		goto ge
	}
	eU = 0
	goto aI
gf:
	xI = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = xI + 1
	goto gg
gi:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eT
	goto gj
gk:
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xR = 1
	*(*uint8)(unsafe.Add(a, uint32(xQ)+74)) = uint8(xR)
	eW = 0
	goto aJ
gl:
	m.StepsLeft = b - 1
	xT = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if xT != 0 {
		xU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		kD = xU + 1
		goto gm
	}
	eW = 0
	goto aJ
gn:
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = xX + 1
	goto gp
gr:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eV
	goto gs
gt:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x7 = *(*int32)(unsafe.Add(a, uint32(cl)+140))
	x8 = *(*int32)(unsafe.Add(a, uint32(cl)+144))
	*(*int32)(unsafe.Add(a, uint32(x7+x8<<2))) = kH
	x9 = *(*int32)(unsafe.Add(a, uint32(cl)+144))
	*(*int32)(unsafe.Add(a, uint32(cl)+144)) = x9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto gu
gx:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hS:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = -1
	m.StepsLeft = b - 1
	yf = Fn2991(m, eX, aN+12)
	a = m.M
	b = m.StepsLeft
	if yf == 0 {
		cr = kG
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	kI = cn - cm
	kJ = 0
	if base.B2i32(kI < cn)^base.B2i32(kJ < cm) == kJ {
		goto hT
	}
hU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	yh = *(*int32)(unsafe.Add(a, uint32(d)))
	kO = yh
	goto gw
hT:
	yg = *(*int32)(unsafe.Add(a, uint32(eX)+16))
	co = cm
	kK = kI
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = co + (yg + 1)
	eY = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kK
	if eY == 0 {
		goto hV
	}
	cp = co + eY
	if base.B2i32(eY < 0) != base.B2i32(cp < co) {
		goto hS
	}
	kM = cn - cp
	kN = 0
	if base.B2i32(kM < cn)^base.B2i32(kN < cp) == kN {
		co = cp
		kK = kM
		goto hW
	}
	goto hU
hX:
	if cB == 0 {
		C = D
		goto d
	}
	if L != d1 {
		goto hY
	}
hZ:
	if d0 != 0 {
		goto h0
	}
h1:
	if r5 == 0 {
		goto h2
	}
	z9 = 226
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lS = cV + 1
	if lS < 0 {
		goto h3
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cV == Ac {
		goto h4
	}
	lT = lS
h5:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lT
	Af = 25498768
	Ag = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if Ag&1 != 0 {
		goto h6
	}
h7:
	Ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(Ai+cV))) = uint8(z9)
	lU = int32(*(*int8)(unsafe.Add(a, _consts[183])))
	if 0 <= lU {
		lV = lU
		goto h8
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ak = int32(*(*uint16)(unsafe.Add(a, uint32(Aj+cV)+1)))
	lV = Ak + 2
h8:
	Al = int32(*(*int8)(unsafe.Add(a, _consts[184])))
	Am = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fk = Al + (Am - lV)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fk
	An = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(An) < uint32(fk) {
		goto h9
	}
ia:
	fl = 1
aR:
	if fl == 0 {
		C = D
		goto d
	}
ib:
	C = 0
	goto d
gy:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	yt = *(*int32)(unsafe.Add(a, uint32(cs)+140))
	yu = *(*int32)(unsafe.Add(a, uint32(cs)+144))
	*(*int32)(unsafe.Add(a, uint32(yt+yu<<2))) = kQ
	yv = *(*int32)(unsafe.Add(a, uint32(cs)+144))
	*(*int32)(unsafe.Add(a, uint32(cs)+144)) = yv + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto gz
t:
	m.G0 = S + 16
	goto hX
aM:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cx == -1 {
		goto ic
	}
	kY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = -1
	m.StepsLeft = b - 1
	e0 = Fn2991(m, kY, S+12)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		cB = e0
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	kZ = cy - cx
	k0 = 0
	if base.B2i32(kZ < cy)^base.B2i32(k0 < cx) == k0 {
		goto id
	}
ie:
	goto s
gA:
	cB = 0
	goto t
gB:
	yA = *(*int32)(unsafe.Add(a, uint32(kR)+16))
	cv = ct
	kU = kS
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = cv + (yA + 1)
	eZ = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kU
	if eZ == 0 {
		goto aM
	}
	cw = cv + eZ
	if base.B2i32(eZ < 0) != base.B2i32(cw < cv) {
		goto s
	}
	kW = cu - cw
	kX = 0
	if base.B2i32(kW < cu)^base.B2i32(kX < cw) == kX {
		cv = cw
		kU = kW
		goto ig
	}
	goto s
ic:
	cB = 1
	goto t
id:
	yB = *(*int32)(unsafe.Add(a, uint32(kY)+16))
	cz = cx
	k1 = kZ
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = cz + (yB + 1)
	e1 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k1
	if e1 == 0 {
		cB = e0
		goto t
	}
	cA = cz + e1
	if base.B2i32(e1 < 0) != base.B2i32(cA < cz) {
		goto s
	}
	k3 = cy - cA
	k4 = 0
	if base.B2i32(k3 < cy)^base.B2i32(k4 < cA) == k4 {
		cz = cA
		k1 = k3
		goto ih
	}
	goto ie
hY:
	E = c + 128
	yC = m.G0
	T = yC - 16
	m.G0 = T
	yD = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if yD != 0 {
		goto aS
	}
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+36)))
	if yE == 0 {
		goto aS
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if k5 != 0 {
		goto ii
	}
ij:
	yI = *(*int32)(unsafe.Add(a, uint32(E)+20))
	yJ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yJ
	yK = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+36)) = uint8(yK)
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cD == -1 {
		goto aT
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = -1
	m.StepsLeft = b - 1
	yL = Fn2991(m, k6, T+8)
	a = m.M
	b = m.StepsLeft
	if yL == 0 {
		goto ik
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	k7 = cE - cD
	k8 = 0
	if base.B2i32(k7 < cE)^base.B2i32(k8 < cD) == k8 {
		goto il
	}
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
im:
	if cL == 0 {
		C = D
		goto d
	}
	goto hZ
ii:
	cC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	yF = *(*int32)(unsafe.Add(a, uint32(cC)+140))
	yG = *(*int32)(unsafe.Add(a, uint32(cC)+144))
	*(*int32)(unsafe.Add(a, uint32(yF+yG<<2))) = k5
	yH = *(*int32)(unsafe.Add(a, uint32(cC)+144))
	*(*int32)(unsafe.Add(a, uint32(cC)+144)) = yH + 1
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = 0
	goto ij
v:
	m.G0 = T + 16
	goto im
aT:
	cH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cH == -1 {
		goto in
	}
	ld = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = -1
	m.StepsLeft = b - 1
	e3 = Fn2991(m, ld, T+12)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		cL = e3
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	le = cI - cH
	lf = 0
	if base.B2i32(le < cI)^base.B2i32(lf < cH) == lf {
		goto io
	}
ip:
	goto u
ik:
	cL = 0
	goto v
il:
	yM = *(*int32)(unsafe.Add(a, uint32(k6)+16))
	cF = cD
	k9 = k7
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = cF + (yM + 1)
	e2 = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(la))) = k9
	if e2 == 0 {
		goto aT
	}
	cG = cF + e2
	if base.B2i32(e2 < 0) != base.B2i32(cG < cF) {
		goto u
	}
	lb = cE - cG
	lc = 0
	if base.B2i32(lb < cE)^base.B2i32(lc < cG) == lc {
		cF = cG
		k9 = lb
		goto iq
	}
	goto u
in:
	cL = 1
	goto v
io:
	yN = *(*int32)(unsafe.Add(a, uint32(ld)+16))
	cJ = cH
	lg = le
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = cJ + (yN + 1)
	e4 = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lg
	if e4 == 0 {
		cL = e3
		goto v
	}
	cK = cJ + e4
	if base.B2i32(e4 < 0) != base.B2i32(cK < cJ) {
		goto u
	}
	li = cI - cK
	lj = 0
	if base.B2i32(li < cI)^base.B2i32(lj < cK) == lj {
		cJ = cK
		lg = li
		goto ir
	}
	goto ip
h0:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d0
	B7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B7
	lk = c + 24
	yO = m.G0
	f = yO - 48
	m.G0 = f
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ll = e5 + 1
	if ll < 0 {
		goto is
	}
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e5 == yR {
		goto it
	}
	lm = ll
iu:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lm
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yV = 173
	*(*uint8)(unsafe.Add(a, uint32(yU+e5))) = uint8(yV)
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(yW) < uint32(ln) {
		goto iv
	}
iw:
	yX = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(lk)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if yY == al {
		goto ix
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	if am == 0 {
		C = D
		goto d
	}
	goto h1
l:
	m.G0 = f + 48
	goto iy
is:
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yQ = 1
	*(*uint8)(unsafe.Add(a, uint32(yP)+74)) = uint8(yQ)
	am = 0
	goto l
it:
	m.StepsLeft = b - 1
	yS = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yS == 0 {
		am = 0
		goto l
	}
	yT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lm = yT + 1
	goto iu
iv:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ln
	goto iw
o:
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if zG == 0 {
		goto aU
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if zH == 0 {
		goto aU
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if lD != 0 {
		goto iz
	}
iA:
	zL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	zM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zM
aU:
	lE = 0
	if aQ == lE {
		am = lE
		goto l
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if fg == cM {
		am = 1
		goto l
	}
	lF = fg - cM
	if base.B2i32(lF < fg) != base.B2i32(0 < cM) {
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	zN = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if lG == zN {
		goto iB
	}
	lH = lG
iC:
	zQ = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	cS = zQ + lH<<4
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = lF
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(cS))) = 3
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	lI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = zR + lI
	am = lI
	goto l
w:
	if cN == 0 {
		aQ = al
		goto o
	}
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if zl&2 != 0 {
		goto iD
	}
	ff = 0
	m.StepsLeft = b - 1
	zw = Fn3021(m, l0, ak, ff, ff)
	a = m.M
	b = m.StepsLeft
	if zw == ff {
		aQ = al
		goto o
	}
aV:
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if zx != 0 {
		goto iE
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(e6)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(e6)
	lo = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(lo)
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	lp = e7 + lo
	if lp < e6 {
		goto iG
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if e7 == y1 {
		goto iH
	}
	lq = lp
iI:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = lq
	y4 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	y5 = 228
	*(*uint8)(unsafe.Add(a, uint32(y4+e7))) = uint8(y5)
	y6 = *(*int32)(unsafe.Add(a, uint32(F)+184))
	e8 = y6 + 1
	*(*int32)(unsafe.Add(a, uint32(F)+184)) = e8
	y7 = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if uint32(y7) < uint32(e8) {
		goto iJ
	}
iK:
	aO = 0
	y8 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	y9 = Fn3005(m, y8, 29, aO, 6)
	a = m.M
	b = m.StepsLeft
	if y9 == aO {
		aP = aO
		goto x
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if za == 0 {
		goto iF
	}
	lr = 0
	m.StepsLeft = b - 1
	zb = Fn3129(m, f+4, lr)
	a = m.M
	b = m.StepsLeft
	if zb == lr {
		aP = aO
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ls = e9 + 1
	if ls < 0 {
		goto iL
	}
	ze = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if e9 == ze {
		goto iM
	}
	lt = ls
iN:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = lt
	zh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	zi = 226
	*(*uint8)(unsafe.Add(a, uint32(zh+e9))) = uint8(zi)
	zj = *(*int32)(unsafe.Add(a, uint32(I)+184))
	fa = 1
	fb = zj - fa
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = fb
	zk = *(*int32)(unsafe.Add(a, uint32(I)+180))
	if uint32(fb) <= uint32(zk) {
		aP = fa
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I)+180)) = fb
	aP = fa
x:
	cN = aP
	goto w
iG:
	yZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	y0 = 1
	*(*uint8)(unsafe.Add(a, uint32(yZ)+74)) = uint8(y0)
	cN = 0
	goto w
iH:
	m.StepsLeft = b - 1
	y2 = Fn2959(m, F+12, 1)
	a = m.M
	b = m.StepsLeft
	if y2 != 0 {
		y3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
		lq = y3 + 1
		goto iI
	}
	cN = 0
	goto w
iJ:
	*(*int32)(unsafe.Add(a, uint32(F)+180)) = e8
	goto iK
iL:
	zc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	zd = 1
	*(*uint8)(unsafe.Add(a, uint32(zc)+74)) = uint8(zd)
	cN = 0
	goto w
iM:
	m.StepsLeft = b - 1
	zf = Fn2959(m, I+12, 1)
	a = m.M
	b = m.StepsLeft
	if zf == 0 {
		aP = aO
		goto x
	}
	zg = *(*int32)(unsafe.Add(a, uint32(I)+20))
	lt = zg + 1
	goto iN
iD:
	lu = *(*int32)(unsafe.Add(a, uint32(yX)+16))
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if zm == 1047 {
		goto iO
	}
	m.StepsLeft = b - 1
	zv = Fn3026(m, l0, ak, 1, lu)
	a = m.M
	b = m.StepsLeft
	if zv != 0 {
		goto aV
	}
	aQ = al
	goto o
iO:
	N = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(N)+68)))
	if lv&2048 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = lu
	zn = lv | 2048
	*(*uint16)(unsafe.Add(a, uint32(N)+68)) = uint16(zn)
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(N)+89)))
	if zo&1 == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(N)+64))
	cO = *(*int32)(unsafe.Add(a, uint32(N)+36))
	lw = *(*int32)(unsafe.Add(a, uint32(cO)+68))
	if uint32(fc) < uint32(lw) {
		goto iP
	}
	m.StepsLeft = b - 1
	Fn10874(m, fc, lw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fe = 0
	m.StepsLeft = b - 1
	zu = Fn3021(m, l0, ak, fe, fe)
	a = m.M
	b = m.StepsLeft
	if zu != 0 {
		goto aV
	}
	aQ = fe
	goto o
iQ:
	m.StepsLeft = b - 1
	Fn10874(m, fd, ly)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iP:
	zp = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	lx = zp + fc*20
	cP = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if cP != 0 {
		goto iR
	}
iS:
	zt = int32(*(*uint16)(unsafe.Add(a, uint32(N)+68)))
	*(*uint16)(unsafe.Add(a, uint32(lx)+16)) = uint16(zt)
	goto aa
iR:
	if cP&-268435456 == 268435456 {
		goto iT
	}
	lA = cP
iU:
	*(*int32)(unsafe.Add(a, uint32(lx)+8)) = lA
	goto iS
iT:
	fd = cP & 268435455
	ly = *(*int32)(unsafe.Add(a, uint32(cO)+276))
	if uint32(ly) <= uint32(fd) {
		goto iQ
	}
	zq = *(*int32)(unsafe.Add(a, uint32(cO)+272))
	lz = *(*int32)(unsafe.Add(a, uint32(zq+fd<<2)))
	zr = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	*(*int32)(unsafe.Add(a, uint32(lz)+8)) = zr | 6
	zs = *(*int32)(unsafe.Add(a, uint32(N)+60))
	lA = zs
	goto iU
iV:
	aQ = lB
	goto o
iE:
	m.StepsLeft = b - 1
	lB = Fn3128(m, f+4)
	a = m.M
	b = m.StepsLeft
	if lB == 0 {
		goto aW
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if zy == 0 {
		goto aW
	}
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if zz != 0 {
		goto iW
	}
iX:
	zF = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(zF)
aW:
	goto iV
iW:
	lC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if lC != 0 {
		goto iY
	}
iZ:
	zD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	zE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zE
	goto iX
iY:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	zA = *(*int32)(unsafe.Add(a, uint32(cQ)+140))
	zB = *(*int32)(unsafe.Add(a, uint32(cQ)+144))
	*(*int32)(unsafe.Add(a, uint32(zA+zB<<2))) = lC
	zC = *(*int32)(unsafe.Add(a, uint32(cQ)+144))
	*(*int32)(unsafe.Add(a, uint32(cQ)+144)) = zC + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	goto iZ
iz:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	zI = *(*int32)(unsafe.Add(a, uint32(cR)+140))
	zJ = *(*int32)(unsafe.Add(a, uint32(cR)+144))
	*(*int32)(unsafe.Add(a, uint32(zI+zJ<<2))) = lD
	zK = *(*int32)(unsafe.Add(a, uint32(cR)+144))
	*(*int32)(unsafe.Add(a, uint32(cR)+144)) = zK + 1
	goto iA
iB:
	m.StepsLeft = b - 1
	zO = Fn11042(m, l0+188, 1, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if zO == 0 {
		am = 0
		goto l
	}
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	lH = zP
	goto iC
h2:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	B8 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B8
	lJ = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lJ
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lK = fh + 1
	if lK < 0 {
		goto i0
	}
	fi = c + 8
	zU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fh == zU {
		goto i1
	}
	lL = lK
i2:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lL
	zX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zY = 173
	*(*uint8)(unsafe.Add(a, uint32(zX+fh))) = uint8(zY)
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(zZ) < uint32(lM) {
		goto i3
	}
i4:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lN = 0
	z0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	z1 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	m.StepsLeft = b - 1
	z3 = Fn3048(m, l0, z0, z1, z2)
	a = m.M
	b = m.StepsLeft
	if z3 == lN {
		an = lN
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if fj == cT {
		an = 1
		goto m
	}
	lO = fj - cT
	if base.B2i32(lO < fj) == base.B2i32(0 < cT) {
		goto i5
	}
	goto h
m:
	if an != 0 {
		goto ib
	}
	C = D
	goto d
i0:
	zS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zT = 1
	*(*uint8)(unsafe.Add(a, uint32(zS)+74)) = uint8(zT)
	an = 0
	goto m
i1:
	m.StepsLeft = b - 1
	zV = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if zV == 0 {
		an = 0
		goto m
	}
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lL = zW + 1
	goto i2
i3:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = lM
	goto i4
i5:
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	z4 = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if lP == z4 {
		goto i6
	}
	lQ = lP
i7:
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	cU = z7 + lQ<<4
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = lO
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(cU))) = 3
	z8 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	lR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = z8 + lR
	an = lR
	goto m
i6:
	m.StepsLeft = b - 1
	z5 = Fn11042(m, l0+188, 1, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if z5 == 0 {
		an = 0
		goto m
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	lQ = z6
	goto i7
h3:
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ab = 1
	*(*uint8)(unsafe.Add(a, uint32(Aa)+74)) = uint8(Ab)
	fl = 0
	goto aR
h4:
	m.StepsLeft = b - 1
	Ad = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if Ad != 0 {
		Ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		lT = Ae + 1
		goto h5
	}
	fl = 0
	goto aR
h6:
	Ah = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = Ah + 1
	goto h7
h9:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = fk
	goto ia
hQ:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Ap = *(*int32)(unsafe.Add(a, uint32(cW)+140))
	Aq = *(*int32)(unsafe.Add(a, uint32(cW)+144))
	*(*int32)(unsafe.Add(a, uint32(Ap+Aq<<2))) = lW
	Ar = *(*int32)(unsafe.Add(a, uint32(cW)+144))
	*(*int32)(unsafe.Add(a, uint32(cW)+144)) = Ar + 1
	goto hR
fw:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Av = *(*int32)(unsafe.Add(a, uint32(cX)+140))
	Aw = *(*int32)(unsafe.Add(a, uint32(cX)+144))
	*(*int32)(unsafe.Add(a, uint32(Av+Aw<<2))) = lX
	Ax = *(*int32)(unsafe.Add(a, uint32(cX)+144))
	*(*int32)(unsafe.Add(a, uint32(cX)+144)) = Ax + 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	goto fx
eu:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = -1
	AD = 153
	lY = c + 128
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lZ = U + 5
	if lZ < 0 {
		goto i8
	}
	AG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(AG-U) <= 4 {
		goto i9
	}
	l4 = lZ
ja:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	AJ = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if AJ&1 != 0 {
		goto jb
	}
jc:
	AL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(AL+U))) = uint8(AD)
	AM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(lY)))
	if fm != -1 {
		goto jd
	}
	l6 = 0
je:
	*(*int32)(unsafe.Add(a, uint32(U+AM)+1)) = l6
	*(*int32)(unsafe.Add(a, uint32(lY))) = U
	AN = 25498184
	l7 = int32(*(*int8)(unsafe.Add(a, _consts[192])))
	if 0 <= l7 {
		l8 = l7
		goto jf
	}
	AO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(AO+U)+1)))
	l8 = AP + 2
jf:
	AQ = int32(*(*int8)(unsafe.Add(a, _consts[193])))
	AR = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fn = AQ + (AR - l8)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fn
	AS = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(AS) < uint32(fn) {
		goto jg
	}
jh:
	fo = 1
aX:
	if fo == 0 {
		goto g
	}
	mS = *(*int64)(unsafe.Add(a, uint32(c)+112))
	if mS&1095216660480 == 0 {
		goto A
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+184)) = uint32(mS)
	cY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if cY == -1 {
		goto aY
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if cZ != -1 {
		goto ji
	}
jj:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ac
	ma = ac + 5
	if ma < 0 {
		goto jk
	}
	AV = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	AW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(AW-ac) <= 4 {
		goto jl
	}
	mb = ma
jm:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mb
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A0 = 151
	*(*uint8)(unsafe.Add(a, uint32(AZ+ac))) = uint8(A0)
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	A1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(A1) < uint32(mc) {
		goto jn
	}
jo:
	A2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A2+ac)+1)) = AV
	aR = ac
jp:
	md = aR - cY
	me = 0
	if base.B2i32(md < aR)^base.B2i32(me < cY) == me {
		goto jq
	}
jr:
	goto h
i8:
	AE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	AF = 1
	*(*uint8)(unsafe.Add(a, uint32(AE)+74)) = uint8(AF)
	fo = 0
	goto aX
i9:
	m.StepsLeft = b - 1
	AH = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if AH != 0 {
		AI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l4 = AI + 5
		goto ja
	}
	fo = 0
	goto aX
jb:
	AK = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = AK + 1
	goto jc
js:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
jd:
	l5 = fm - U
	if base.B2i32(l5 < fm) != base.B2i32(0 < U) {
		goto js
	}
	l6 = l5
	goto je
jg:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = fn
	goto jh
aY:
	m.StepsLeft = b - 1
	A4 = Fn2993(m, l0)
	a = m.M
	b = m.StepsLeft
	if A4 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -4294967294
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = l0
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = A5
	A6 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = A6
	A7 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = A8
	m.StepsLeft = b - 1
	A9 = Fn2995(m, c+168, 0, c+96)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Ba = *(*int32)(unsafe.Add(a, uint32(aS)+212))
	if uint32(fq) < uint32(Ba) {
		goto jt
	}
ju:
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(aS)+184)) = Bf
	if A9 == 0 {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if c2 == -1 {
		goto jv
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if c3 != -1 {
		goto jw
	}
jx:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ad
	mn = ad + 5
	if mn < 0 {
		goto jy
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	Bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Bj-ad) <= 4 {
		goto jz
	}
	mo = mn
jA:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mo
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bn = 151
	*(*uint8)(unsafe.Add(a, uint32(Bm+ad))) = uint8(Bn)
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Bo = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Bo) < uint32(mp) {
		goto jB
	}
jC:
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Bp+ad)+1)) = Bi
	aT = ad
jD:
	mq = aT - c2
	mr = 0
	if base.B2i32(mq < aT)^base.B2i32(mr < c2) == mr {
		goto jE
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	l9 = cZ + 5
	if l9 < cZ {
		goto h
	}
	if ac == l9 {
		aR = cZ
		goto jp
	}
	goto jj
jk:
	AT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	AU = 1
	*(*uint8)(unsafe.Add(a, uint32(AT)+74)) = uint8(AU)
	goto g
jl:
	m.StepsLeft = b - 1
	AX = Fn11124(m, g, 5, 128)
	a = m.M
	b = m.StepsLeft
	if AX == 0 {
		goto g
	}
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mb = AY + 5
	goto jm
jn:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = mc
	goto jo
jq:
	A3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mf = md
	c0 = cY
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = A3 + 1 + c0
	fp = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mf
	if fp == 0 {
		goto aY
	}
	c1 = fp + c0
	if base.B2i32(fp < 0) != base.B2i32(c1 < c0) {
		goto h
	}
	mh = aR - c1
	mi = 0
	if base.B2i32(mh < aR)^base.B2i32(mi < c1) == mi {
		mf = mh
		c0 = c1
		goto jF
	}
	goto jr
jt:
	mj = fq
	fr = fq<<4 | 8
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(aS)+208))
	mk = Bb + fr
	Bc = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	Bd = *(*int32)(unsafe.Add(a, uint32(mk-4)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = Bc - Bd
	ml = mj + 1
	Be = *(*int32)(unsafe.Add(a, uint32(aS)+212))
	if uint32(ml) < uint32(Be) {
		mj = ml
		fr = fr + 16
		goto jG
	}
	goto ju
ac:
	if ft == 0 {
		de = 0
		goto r
	}
	goto ev
jv:
	ft = 1
	goto ac
aZ:
	ft = 0
	goto ac
jw:
	mm = c3 + 5
	if mm < c3 {
		goto ab
	}
	if ad == mm {
		aT = c3
		goto jD
	}
	goto jx
jy:
	Bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Bh = 1
	*(*uint8)(unsafe.Add(a, uint32(Bg)+74)) = uint8(Bh)
	goto aZ
jz:
	m.StepsLeft = b - 1
	Bk = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if Bk == 0 {
		goto aZ
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mo = Bl + 5
	goto jA
jB:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = mp
	goto jC
jE:
	Bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = c2
	ms = mq
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = c4 + (Bq + 1)
	fs = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = ms
	if fs == 0 {
		goto jI
	}
	c5 = c4 + fs
	if base.B2i32(fs < 0) != base.B2i32(c5 < c4) {
		goto ab
	}
	mu = aT - c5
	mv = 0
	if base.B2i32(mu < aT)^base.B2i32(mv < c5) == mv {
		c4 = c5
		ms = mu
		goto jH
	}
	goto ab
jI:
	ft = 1
	goto ac
ew:
	Bs = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if Bs != 0 {
		goto a0
	}
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+244)))
	if Bt == 0 {
		goto a0
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if mw != 0 {
		goto jJ
	}
jK:
	Bx = *(*int32)(unsafe.Add(a, uint32(c)+228))
	By = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = By
	Bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+244)) = uint8(Bz)
a0:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if aU != -1 {
		goto jL
	}
jM:
	A = *(*int32)(unsafe.Add(a, uint32(c)+208))
	da = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if da == -1 {
		goto jN
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	db = *(*int32)(unsafe.Add(a, uint32(A)+176))
	if db != -1 {
		goto jO
	}
jP:
	*(*int32)(unsafe.Add(a, uint32(A)+176)) = af
	mI = af + 5
	if mI < 0 {
		goto jQ
	}
	BN = *(*int32)(unsafe.Add(a, uint32(A)+300))
	BO = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if uint32(BO-af) <= 4 {
		goto jR
	}
	mJ = mI
jS:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = mJ
	BR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	BS = 151
	*(*uint8)(unsafe.Add(a, uint32(BR+af))) = uint8(BS)
	mK = *(*int32)(unsafe.Add(a, uint32(A)+184))
	BT = *(*int32)(unsafe.Add(a, uint32(A)+180))
	if uint32(BT) < uint32(mK) {
		goto jT
	}
jU:
	BU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(BU+af)+1)) = BN
	aW = af
jV:
	mL = aW - da
	mM = 0
	if base.B2i32(mL < aW)^base.B2i32(mM < da) == mM {
		goto jW
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
jJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	Bu = *(*int32)(unsafe.Add(a, uint32(c6)+140))
	Bv = *(*int32)(unsafe.Add(a, uint32(c6)+144))
	*(*int32)(unsafe.Add(a, uint32(Bu+Bv<<2))) = mw
	Bw = *(*int32)(unsafe.Add(a, uint32(c6)+144))
	*(*int32)(unsafe.Add(a, uint32(c6)+144)) = Bw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	goto jK
jL:
	z = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if aU == -1 {
		goto jX
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+176))
	if c7 != -1 {
		goto jY
	}
jZ:
	*(*int32)(unsafe.Add(a, uint32(z)+176)) = ae
	my = ae + 5
	if my < 0 {
		goto j0
	}
	BC = *(*int32)(unsafe.Add(a, uint32(z)+300))
	BD = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(BD-ae) <= 4 {
		goto j1
	}
	mz = my
j2:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = mz
	BG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	BH = 151
	*(*uint8)(unsafe.Add(a, uint32(BG+ae))) = uint8(BH)
	mA = *(*int32)(unsafe.Add(a, uint32(z)+184))
	BI = *(*int32)(unsafe.Add(a, uint32(z)+180))
	if uint32(BI) < uint32(mA) {
		goto j3
	}
j4:
	BJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(BJ+ae)+1)) = BC
	aV = ae
j5:
	mB = aV - aU
	mC = 0
	if base.B2i32(mB < aV)^base.B2i32(mC < aU) == mC {
		goto j6
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if fv == 0 {
		goto g
	}
	goto jM
jX:
	fv = 1
	goto af
a1:
	fv = 0
	goto af
jY:
	mx = c7 + 5
	if mx < c7 {
		goto ae
	}
	if ae == mx {
		aV = c7
		goto j5
	}
	goto jZ
j0:
	BA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	BB = 1
	*(*uint8)(unsafe.Add(a, uint32(BA)+74)) = uint8(BB)
	goto a1
j1:
	m.StepsLeft = b - 1
	BE = Fn2959(m, z+12, 5)
	a = m.M
	b = m.StepsLeft
	if BE == 0 {
		goto a1
	}
	BF = *(*int32)(unsafe.Add(a, uint32(z)+20))
	mz = BF + 5
	goto j2
j3:
	*(*int32)(unsafe.Add(a, uint32(z)+180)) = mA
	goto j4
j6:
	BK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c8 = aU
	mD = mB
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = c8 + (BK + 1)
	fu = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mD
	if fu == 0 {
		goto j8
	}
	c9 = c8 + fu
	if base.B2i32(fu < 0) != base.B2i32(c9 < c8) {
		goto ae
	}
	mF = aV - c9
	mG = 0
	if base.B2i32(mF < aV)^base.B2i32(mG < c9) == mG {
		c8 = c9
		mD = mF
		goto j7
	}
	goto ae
j8:
	fv = 1
	goto af
ag:
	if fx == 0 {
		de = 0
		goto r
	}
	goto ex
jN:
	fx = 1
	goto ag
a2:
	fx = 0
	goto ag
jO:
	mH = db + 5
	if mH < db {
		goto ad
	}
	if af == mH {
		aW = db
		goto jV
	}
	goto jP
jQ:
	BL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	BM = 1
	*(*uint8)(unsafe.Add(a, uint32(BL)+74)) = uint8(BM)
	goto a2
jR:
	m.StepsLeft = b - 1
	BP = Fn2959(m, A+12, 5)
	a = m.M
	b = m.StepsLeft
	if BP == 0 {
		goto a2
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	mJ = BQ + 5
	goto jS
jT:
	*(*int32)(unsafe.Add(a, uint32(A)+180)) = mK
	goto jU
jW:
	BV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dc = da
	mN = mL
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = dc + (BV + 1)
	fw = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mN
	if fw == 0 {
		goto ka
	}
	dd = dc + fw
	if base.B2i32(fw < 0) != base.B2i32(dd < dc) {
		goto ad
	}
	mP = aW - dd
	mQ = 0
	if base.B2i32(mP < aW)^base.B2i32(mQ < dd) == mQ {
		dc = dd
		mN = mP
		goto j9
	}
	goto ad
ka:
	fx = 1
	goto ag
bP:
	df = *(*int32)(unsafe.Add(a, uint32(c)+236))
	B0 = *(*int32)(unsafe.Add(a, uint32(df)+140))
	B1 = *(*int32)(unsafe.Add(a, uint32(df)+144))
	*(*int32)(unsafe.Add(a, uint32(B0+B1<<2))) = mR
	B2 = *(*int32)(unsafe.Add(a, uint32(df)+144))
	*(*int32)(unsafe.Add(a, uint32(df)+144)) = B2 + 1
	goto bQ
}
func Fn3341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ez, k7, n, f, p, eA, eB, eC, eD, B, i, k, W, bV, k8, k9 int32
	var af, eE, aD, eF, eG, aE, la, eH, bf, bW, bX, bY, eI, eJ, eK, eL int32
	var bZ, eM, eN, b0, eO, eP, b1, bg, b2, lb, eQ, b3, lc, ld, le, eR int32
	var eS, b4, lf, lg, lh, li, lj, lk, v, ll, eT, lm, ln, bh, lo, lp int32
	var eU, lq, lr, b5, ls, lt, lu, eV, lv, lw, eW, lx, ly, lz, lA, j int32
	var aF, lB, lC, lD, lE, eX, lF, eY, eZ, lG, lH, lI, lJ, lK, e0, lL int32
	var lM, lN, lO, lP, b6, lQ, lR, lS, e1, lT, q, r, bi, lU, lV, b7 int32
	var lW, lX, lY, lZ, b8, l3, bj, E, e2, e3, l4, e4, l5, b9, ca, cb int32
	var cc, l6, e5, l7, b, w, e6, bk, cd, F, ce, e7, e8, e9, fa, fb int32
	var fc, fd, cf, fe, cg, ff, fg, fh, fi, fj, fk, fl, fm, aG, N, ch int32
	var fn, X, aH, fo, fp, fq, ci, fr, O, cj, fs, ck, ft, fu, fv, fw int32
	var fx, cl, l8, cm, l9, ma, mb, mc, fy, fz, fA, ag, fB, cn, bl, co int32
	var cp, fC, fD, fE, fF, cq, fG, fH, fI, cr, fJ, fK, fL, bm, d, aI int32
	var cs, ct, x, fM, bn, cu, G, cv, fN, fO, fP, fQ, fR, fS, fT, cw int32
	var fU, cx, fV, fW, fX, fY, fZ, f0, f1, f2, aJ, P, cy, f3, Y, aK int32
	var f4, f5, f6, cz, f7, Q, cA, f8, cB, f9, ga, gb, gc, gd, cC, md int32
	var ge, gf, me, mf, gg, mg, mh, cD, cE, gh, ah, mi, mj, mk, ml, ai int32
	var gi, mm, cF, gj, mn, bo, gk, mo, gl, cG, mp, c, y, gm, bp, cH int32
	var H, cI, gn, gp, gq, gr, gs, gt, gu, cJ, gv, cK, gw, gx, gy, gz int32
	var gA, gB, gC, gD, aL, R, cL, gE, Z, aM, gF, gG, gH, cM, gI, S int32
	var cN, gJ, cO, gK, gL, gM, gN, gO, cP, mq, cQ, mr, ms, mt, mu, gP int32
	var gQ, gR, mv, mw, aj, gS, gT, cR, gU, mx, cS, gV, my, ak, gW, gX int32
	var cT, gY, mz, T, cU, mA, gZ, cV, mB, mC, mD, cW, g0, mE, aN, g1 int32
	var mF, cX, g2, mG, mH, mI, mJ, cY, mK, cZ, mL, c0, c1, g3, g4, g5 int32
	var al, g6, aO, g7, g8, aP, mM, g9, bq, c2, c3, c4, ha, hb, hc, hd int32
	var c5, he, hf, c6, hg, hh, c7, br, c8, mN, hi, mO, mP, hj, mQ, c9 int32
	var da, mR, mS, mT, hk, db, mU, mV, mW, mX, dc, dd, hl, hm, hn, am int32
	var ho, aQ, hp, hq, aR, mY, hr, bs, de, df, dg, hs, ht, hu, hv, dh int32
	var hw, hx, di, hy, hz, dj, bt, dk, mZ, hA, m0, m1, hB, m2, dl, dm int32
	var hC, dn, hD, m3, hE, do, m4, m5, hF, dp, hG, m6, m7, m8, m9, hH int32
	var hI, dq, hJ, hK, hL, an, hM, aS, hN, hO, aT, na, hP, bu, dr, ds int32
	var dt, hQ, hR, hS, hT, du, hU, hV, dv, hW, hX, dw, bv, dx, nb, hY int32
	var nc, nd, hZ, ne, dy, dz, h0, dA, h1, I, nf, u, h2, h3, o, aU int32
	var aV, dB, aW, h4, h5, ng, J, s, nh, aX, ni, h6, h7, h8, nj, h9 int32
	var ia, ib, nk, nl, nm, ic, bw, nn, no, np, dC, nq, nr, ns, id, nt int32
	var ie, nu, nv, ao, ig, nw, nx, ih, ny, aY, bx, by, ii, dD, nz, ap int32
	var ij, ik, dE, nA, il, nB, dF, im, nC, in, dG, nD, io, ip, iq, ir int32
	var dH, nE, is, nF, it, iu, iv, aa, nG, iw, nH, ix, nI, nJ, bz, nK int32
	var bA, nL, iy, nM, nN, nO, iz, iA, iB, nP, K, t, nQ, aZ, nR, iC int32
	var iD, iE, nS, iF, iG, iH, nT, nU, nV, iI, bB, nW, nX, nY, dI, nZ int32
	var n0, n1, iJ, n2, iK, n3, n4, aq, iL, n5, n6, iM, iN, ar, as, U int32
	var dJ, bC, C, V, bD, iO, iP, n7, n8, iQ, n9, iR, iS, oa, ob, iT int32
	var iU, dK, oc, iV, iW, iX, a0, od, iY, oe, iZ, dL, i0, of, og, oh int32
	var i1, oi, oj, dM, i2, i3, ok, ol, dN, dO, i4, om, a1, bE, bF, i5 int32
	var dP, on, at, i6, i7, dQ, oo, i8, op, dR, i9, oq, ja, dS, or, jb int32
	var jc, jd, je, dT, os, jf, ot, jg, jh, ji, ab, ou, jj, ov, jk, ow int32
	var dU, jl, jm, bG, ox, jn, oy, oz, oA, jo, oB, oC, D, dV, oD, bH int32
	var jp, dW, au, oE, jq, jr, oF, oG, oH, oI, dX, oJ, oK, oL, oM, oN int32
	var oO, oP, oQ, oR, oS, oT, js, jt, oU, ju, oV, jv, oW, oX, jw, jx int32
	var dY, oY, oZ, o0, o1, o2, a2, o3, o4, o5, jy, jz, jA, o6, o7, o8 int32
	var av, jB, o9, jC, dZ, jD, pa, L, jE, pb, d0, jF, pc, d1, jG, pd int32
	var jH, ac, pe, d2, jI, pf, g, h, pg, ph, jJ, pi, jK, jL, pj, pk int32
	var pl, jM, pm, pn, po, pp, aw, pq, pr, ps, z, bI, pt, pu, d3, jN int32
	var jO, pv, pw, d4, a3, a4, d5, px, py, pz, bJ, jP, d6, d7, jQ, jR int32
	var pA, pB, a5, jS, pC, ad, pD, pE, pF, jT, pG, pH, jU, jV, pI, jW int32
	var bK, jX, jY, pJ, pK, d8, bL, jZ, j0, j1, pL, pM, j2, pN, pO, j3 int32
	var pP, pQ, d9, pR, pS, pT, ea, pU, j4, pV, pW, eb, a6, a7, ec, pX int32
	var pY, pZ, j5, j6, j7, j8, j9, ka, p0, p1, ed, p2, p3, ee, p4, kb int32
	var p5, p6, a8, a9, ef, p7, p8, p9, kc, kd, ke, kf, kg, kh, qa, qb int32
	var eg, ax, ay, az, bM, qc, qd, qe, ki, kj, eh, ei, qf, kk, qg, qh int32
	var aA, kl, ba, km, kn, bb, qi, ko, bN, ej, ek, el, kp, kq, kr, ks int32
	var em, kt, ku, en, kv, kw, eo, bO, ep, qj, qk, aB, ql, qm, eq, qn int32
	var qo, qp, er, qq, kx, qr, qs, es, ky, kz, kA, kB, A, kC, et, bP int32
	var kD, qt, bc, bQ, bR, kE, eu, qu, aC, kF, kG, ev, qv, kH, qw, ew int32
	var kI, qx, kJ, ex, qy, kK, kL, kM, kN, ey, qz, kO, qA, kP, kQ, kR int32
	var ae, qB, kS, qC, kT, qD, kU, kV, kW, kX, qE, qF, kY, qG, kZ, k0 int32
	var k1, qH, qI, qJ, bd, qK, qL, bS, be, qM, k2, k3, qN, qO, qP, bT int32
	var qQ, qR, qS, qT, qU, qV, qW, k4, bU, k5, qX, qY, qZ, k6, q0, l int32
	var q1 float64
	_, _ = lh, li
	ez = 0
	k7 = m.G0
	n = k7 - 16
	m.G0 = n
	f = l0 - 936
	p = l0 + 4
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(eA) < uint32(eB) {
		goto aN
	}
aO:
	dY = 1
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oZ = oY | dY
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oZ)
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a2 = p - 940
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+764)))
	o4 = o3 | 2
	*(*uint8)(unsafe.Add(a, uint32(a2)+764)) = uint8(o4)
	o5 = *(*int32)(unsafe.Add(a, uint32(a2)+752))
	jy = (o5 + dY) & 3
	*(*int32)(unsafe.Add(a, uint32(a2)+752)) = jy
	jz = a2 + jy<<5
	jA = 0
	*(*uint8)(unsafe.Add(a, uint32(jz)+624)) = uint8(jA)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(jA)
	o6 = *(*int32)(unsafe.Add(a, uint32(p)+100))
	o7 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	o8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int64)(unsafe.Add(a, uint32(jz)+628)) = base.I64_extend_i32_u(o0+(o1-o2)) | base.I64_extend_i32_u(o6+(o7-o8))<<32
	l = dY
b:
	m.G0 = n + 16
	m.StepsLeft = e
	return l
aP:
	po = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aw = po + j + (pp ^ -1)
	if uint32(k) <= uint32(j) {
		goto aQ
	}
	z = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	switch bI&223 - 66 {
	case 0:
		goto aR
	default:
	case 13:
		goto aS
	case 22:
		goto aT
	}
	if uint32((bI-48)&255) <= 9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	if bI != 95 {
		k6 = j
		goto R
	}
	j3 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, j3, 1)
	a = m.M
	e = m.StepsLeft
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pQ = pP | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pQ)
	l = j3
	goto b
D:
	jM = -1
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = e - 1
	pn = Fn3342(m, l0, j+r+(q^jM), pm+(cG^jM), 1, 0, l1)
	a = m.M
	e = m.StepsLeft
	l = pn
	goto b
a:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ph = pg | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ph)
	jJ = 1
	pi = *(*int32)(unsafe.Add(a, uint32(f)+752))
	jK = (pi + jJ) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = jK
	jL = f + jK<<5
	*(*uint8)(unsafe.Add(a, uint32(jL)+624)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(g)
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(jL)+628)) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(pj+(pk-pl))<<32
	l = jJ
	goto b
E:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch pe - 60 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
		g = 89
		h = ac
		goto a
	}
aX:
	jH = j + r + (q ^ -1)
	if uint32(j) < uint32(k) {
		ac = jH
		goto E
	}
	g = 89
	h = jH
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	ac = j + r + (q ^ -1)
	goto E
aY:
	L = j + r + (q ^ -1)
	jE = 91
	if uint32(k) <= uint32(j) {
		g = jE
		h = L
		goto a
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch pb - 61 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
		g = jE
		h = L
		goto a
	}
a1:
	av = j + r + (q ^ -1)
	jB = 101
	if uint32(k) <= uint32(j) {
		g = jB
		h = av
		goto a
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	jC = o9 - 42
	if jC != 0 {
		goto a2
	}
	dZ = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dZ
	jD = 104
	if uint32(k) <= uint32(dZ) {
		g = jD
		h = av
		goto a
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if pa != 61 {
		g = jD
		h = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 125
	h = av
	goto a
aN:
	eC = l0 - 156
	eD = l0 - 160
	B = l0 + 92
	i = eA
	k = eB
a3:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bV = base.I32_extend8_s(W)
	if bV < 0 {
		goto a4
	}
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[194]))))
	if uint32(aF) <= 125 {
		goto a5
	}
	switch aF - 126 {
	case 0:
		goto c
	case 1:
		goto a6
	default:
	}
	if uint32((bV-49)&255) <= 8 {
		goto a7
	}
	if aF == 129 {
		goto a8
	}
	switch W - 10 {
	case 0:
		goto S
	case 1, 2:
		goto a9
	case 3:
		goto ba
	default:
	}
	if W == 48 {
		goto aP
	}
a9:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	switch W - 33 {
	case 0:
		goto bb
	default:
	case 2:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 9:
		goto a1
	case 10:
		goto bf
	case 12:
		goto bg
	case 13:
		goto bh
	case 14:
		goto bi
	case 27:
		goto bj
	case 28:
		goto bk
	case 29:
		goto aY
	case 30:
		goto bl
	case 59:
		goto bm
	case 61:
		goto bn
	case 91:
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	m.StepsLeft = e - 1
	Fn11137(m, l0, W, 912)
	a = m.M
	e = m.StepsLeft
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mT = mS | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mT)
	l = 0
	goto b
c:
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(jw) < uint32(jx) {
		i = jw
		k = jx
		goto a3
	}
	goto aO
a4:
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	af = n + 8
	eE = 0
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(eF) <= uint32(aD) {
		goto bp
	}
	eG = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	aE = eG & 255
	if 0 <= eG {
		goto bq
	}
	eH = aE & 224
	if eH == 192 {
		goto br
	}
	if aE&240 == 224 {
		goto bs
	}
	if aE&248 != 240 {
		goto m
	}
	bf = 3
	bW = 65536
	bX = eE
	bY = 7
T:
	eI = aD + 1
	if eF-eI < bf {
		goto m
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(eI))))
	if -65 < eJ {
		goto m
	}
	eK = aE & bY
	eL = eK << 6
	bZ = eL | eJ&63
	if eH == 192 {
		goto bt
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if -65 < eM {
		goto m
	}
	eN = bZ << 6
	b0 = eN | eM&63
	if bX != 0 {
		goto bu
	}
	eO = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	if -65 < eO {
		goto m
	}
	eP = b0 << 6
	b1 = b0
	bg = eP | eO&63
	b2 = eP
U:
	if base.B2i32(b1&32736 == 864)|base.B2i32(1114111 < uint32(b2)) != 0 {
		goto m
	}
	if uint32(bW) <= uint32(bg) {
		goto bv
	}
m:
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
F:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if eQ == 0 {
		goto bw
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(v) <= 127 {
		goto bx
	}
	if v == 160 {
		bh = 1
		goto G
	}
	if 65535 < uint32(v) {
		bh = 0
		goto G
	}
	eT = 6
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(eT)%32)))+uint32(_consts[195]))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(v&63|lm<<(uint(eT)%32))+uint32(_consts[196]))))
	bh = base.B2i32(ln == 1)
G:
	if bh&1 != 0 {
		goto by
	}
	if 65536 <= uint32(v) {
		goto bz
	}
	b5 = 6
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(b5)%32)))+uint32(_consts[195]))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(v&63|ls<<(uint(b5)%32))+uint32(_consts[196]))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(lt*b5)+uint32(_consts[197]))))
	eV = int32(uint32(lu&2) >> 1)
bA:
	if eV != 0 {
		goto bB
	}
	m.StepsLeft = e - 1
	Fn11137(m, l0, v, 912)
	a = m.M
	e = m.StepsLeft
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lz = ly | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lz)
	l = 0
	goto b
bp:
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	goto F
bq:
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+4)) = uint8(la)
	*(*int32)(unsafe.Add(a, uint32(af))) = aE
	goto F
bv:
	*(*int32)(unsafe.Add(a, uint32(af))) = bg
	lb = bf + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+4)) = uint8(lb)
	goto F
br:
	bf = 1
	bW = 128
	bX = eE
	bY = 31
	goto T
bs:
	bf = 2
	bW = 2048
	bX = 1
	bY = 15
	goto T
bt:
	b1 = eK
	bg = bZ
	b2 = eL
	goto U
bu:
	b1 = bZ
	bg = b0
	b2 = eN
	goto U
bw:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(lc) <= uint32(b3) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b3 + 1
	eR = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	eS = eR & 255
	if 0 <= eR {
		goto bD
	}
	m.StepsLeft = e - 1
	li = Fn3311(m, p, eS, n+4)
	a = m.M
	e = m.StepsLeft
H:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lk = lj | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lk)
	l = 0
	goto b
bC:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	le = ld | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(le)
	goto H
bD:
	switch eS - 10 {
	case 0:
	default:
		goto H
	case 3:
		goto bE
	}
bF:
	m.StepsLeft = e - 1
	lh = Fn11132(m, p, 940)
	a = m.M
	e = m.StepsLeft
	goto H
bE:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+100))
	lf = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if uint32(lf) <= uint32(b4) {
		goto V
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if lg != 10 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p)+100)) = b4 + 1
V:
	goto bF
bG:
	lA = eU & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lA)
	goto c
bx:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[198]))))
	bh = ll
	goto G
by:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = lo + eQ
	switch v - 10 {
	case 0, 3:
		goto bH
	case 1, 2:
		goto c
	default:
	}
	if 2 <= uint32(v-8232) {
		goto c
	}
bH:
	m.StepsLeft = e - 1
	lp = Fn11132(m, p, 940)
	a = m.M
	e = m.StepsLeft
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if lp != 0 {
		goto bG
	}
	lq = eU | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lq)
	l = 0
	goto b
bz:
	m.StepsLeft = e - 1
	lr = Fn5146(m, v)
	a = m.M
	e = m.StepsLeft
	eV = lr
	goto bA
bB:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = lv + lw
	eW = 0
	m.StepsLeft = e - 1
	lx = Fn3342(m, l0, i+k9-k8, i, eW, eW, l1)
	a = m.M
	e = m.StepsLeft
	l = lx
	goto b
a5:
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lE = lD | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lE)
	eX = 1
	lF = *(*int32)(unsafe.Add(a, uint32(f)+752))
	eY = (lF + eX) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = eY
	eZ = f + eY<<5
	*(*uint8)(unsafe.Add(a, uint32(eZ)+624)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aF)
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(eZ)+628)) = base.I64_extend_i32_u(lB+j+(lC^-1)) | base.I64_extend_i32_u(lG+(lH-lI))<<32
	l = eX
	goto b
a6:
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e0 = 0
	m.StepsLeft = e - 1
	lL = Fn3342(m, l0, lJ+j+(lK^-1), i, e0, e0, l1)
	a = m.M
	e = m.StepsLeft
	l = lL
	goto b
a7:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = e - 1
	lO = Fn11138(m, l0, W, lM+j+(lN^-1), i, l1, 172, 936)
	a = m.M
	e = m.StepsLeft
	l = lO
	goto b
a8:
	m.StepsLeft = e - 1
	lP = Fn3343(m, l0, bV, l1)
	a = m.M
	e = m.StepsLeft
	l = lP
	goto b
bi:
	if uint32(j) < uint32(k) {
		goto bI
	}
	h0 = j + r + (q ^ -1)
	if l2 == 1 {
		h1 = h0
		goto W
	}
	g = 102
	h = h0
	goto a
bd:
	dn = j + r + (q ^ -1)
	hD = 103
	if uint32(k) <= uint32(j) {
		g = hD
		h = dn
		goto a
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if m3 != 61 {
		g = hD
		h = dn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 124
	h = dn
	goto a
bg:
	if uint32(j) < uint32(k) {
		goto bJ
	}
	g = 100
	h = j + r + (q ^ -1)
	goto a
bK:
	mR = e1 & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mR)
	goto c
S:
	m.StepsLeft = e - 1
	lS = Fn11132(m, p, 940)
	a = m.M
	e = m.StepsLeft
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if lS != 0 {
		goto bK
	}
	lT = e1 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lT)
	l = 0
	goto b
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+100))
	lQ = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if uint32(lQ) <= uint32(b6) {
		goto X
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if lR != 10 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p)+100)) = b6 + 1
X:
	goto S
bj:
	mH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+23)))
	if base.B2i32(mI != 1)|base.B2i32(uint32(k) <= uint32(j)) != 0 {
		goto aX
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if mJ != 33 {
		goto bL
	}
	cY = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cY
	if uint32(k) <= uint32(cY) {
		goto z
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if mK != 45 {
		goto z
	}
	cZ = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cZ
	if uint32(k) <= uint32(cZ) {
		goto z
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if mL != 45 {
		goto z
	}
	c0 = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c0
	if uint32(k) <= uint32(c0) {
		goto c
	}
	c1 = c0
	g3 = k
bM:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	switch g4 - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(g4) {
		goto bN
	}
	al = n + 8
	g6 = 0
	aO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(g7) <= uint32(aO) {
		goto bO
	}
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	aP = g8 & 255
	if 0 <= g8 {
		goto bP
	}
	g9 = aP & 224
	if g9 == 192 {
		goto bQ
	}
	if aP&240 == 224 {
		goto bR
	}
	if aP&248 != 240 {
		goto n
	}
	bq = 3
	c2 = 65536
	c3 = g6
	c4 = 7
Y:
	ha = aO + 1
	if g7-ha < bq {
		goto n
	}
	hb = int32(*(*int8)(unsafe.Add(a, uint32(ha))))
	if -65 < hb {
		goto n
	}
	hc = aP & c4
	hd = hc << 6
	c5 = hd | hb&63
	if g9 == 192 {
		goto bS
	}
	he = int32(*(*int8)(unsafe.Add(a, uint32(aO)+2)))
	if -65 < he {
		goto n
	}
	hf = c5 << 6
	c6 = hf | he&63
	if c3 != 0 {
		goto bT
	}
	hg = int32(*(*int8)(unsafe.Add(a, uint32(aO)+3)))
	if -65 < hg {
		goto n
	}
	hh = c6 << 6
	c7 = c6
	br = hh | hg&63
	c8 = hh
Z:
	if base.B2i32(c7&32736 == 864)|base.B2i32(1114111 < uint32(c8)) != 0 {
		goto n
	}
	if uint32(c2) <= uint32(br) {
		goto bU
	}
n:
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
I:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if hi == 0 {
		goto c
	}
	mO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mO&-2 == 8232 {
		goto c
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hj = mP + hi
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hj
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	c9 = hj
	da = mQ
bV:
	if uint32(c9) < uint32(da) {
		c1 = c9
		g3 = da
		goto bM
	}
	goto c
bb:
	aN = j + r + (q ^ -1)
	g1 = 107
	if uint32(k) <= uint32(j) {
		g = g1
		h = aN
		goto a
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if mF != 61 {
		g = g1
		h = aN
		goto a
	}
	cX = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cX
	g2 = 88
	if uint32(k) <= uint32(cX) {
		g = g2
		h = aN
		goto a
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if mG != 61 {
		g = g2
		h = aN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 87
	h = aN
	goto a
bl:
	T = j + r + (q ^ -1)
	cU = 4
	if uint32(k) <= uint32(j) {
		g = cU
		h = T
		goto a
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	gZ = mA - 46
	if gZ != 0 {
		goto bW
	}
	cV = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cV
	if uint32(k) <= uint32(cV) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if uint32((mD-48)&255) <= 9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cV
	g = 10
	h = T
	goto a
be:
	ak = j + r + (q ^ -1)
	gW = 84
	if uint32(k) <= uint32(j) {
		g = gW
		h = ak
		goto a
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gX != 61 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 118
	h = ak
	goto a
bn:
	cS = j + r + (q ^ -1)
	gV = 83
	if uint32(k) <= uint32(j) {
		g = gV
		h = cS
		goto a
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if my != 61 {
		g = gV
		h = cS
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 117
	h = cS
	goto a
bo:
	aj = j + r + (q ^ -1)
	gS = 82
	if uint32(k) <= uint32(j) {
		g = gS
		h = aj
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gT != 61 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 116
	h = aj
	goto a
bm:
	m.StepsLeft = e - 1
	cG = Fn11129(m, p, n+8, 940, 176)
	a = m.M
	e = m.StepsLeft
	if cG == 0 {
		goto b1
	}
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 65536 <= uint32(c) {
		goto b2
	}
	if uint32(c) <= 127 {
		goto b3
	}
	cQ = 6
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(cQ)%32)))+uint32(_consts[195]))))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c&63|mr<<(uint(cQ)%32))+uint32(_consts[196]))))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(ms*cQ)+uint32(_consts[197]))))
	if mt&2 != 0 {
		goto D
	}
aa:
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gP = mu - cG
b4:
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gP - gQ
	gR = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, gR, gQ)
	a = m.M
	e = m.StepsLeft
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mw = mv | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mw)
	l = gR
	goto b
bf:
	bo = j + r + (q ^ -1)
	gk = 99
	if uint32(k) <= uint32(j) {
		g = gk
		h = bo
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	gl = mo - 43
	if gl != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 6
	h = bo
	goto a
bk:
	ai = j + r + (q ^ -1)
	gi = 110
	if uint32(k) <= uint32(j) {
		g = gi
		h = ai
		goto a
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch mm - 61 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
		g = gi
		h = ai
		goto a
	}
bc:
	b8 = n + 8
	l3 = m.G0
	bj = l3 - 16
	m.G0 = bj
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(e2) <= uint32(E) {
		goto b8
	}
	b9 = 1
	ca = E + b9
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ca
	cb = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if cb < 0 {
		goto ab
	}
	cc = 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[199]))))
	if l6 == cc {
		goto b9
	}
	if cb != 92 {
		goto ab
	}
	m.StepsLeft = e - 1
	e5 = Fn11129(m, l0+4, bj+12, 940, 176)
	a = m.M
	e = m.StepsLeft
	if e5 == 0 {
		goto ca
	}
	b = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if 65536 <= uint32(b) {
		goto cb
	}
	if uint32(b) <= 127 {
		goto cc
	}
	cm = 6
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(cm)%32)))+uint32(_consts[195]))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(b&63|l9<<(uint(cm)%32))+uint32(_consts[196]))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ma*cm)+uint32(_consts[197]))))
	if mb&2 != 0 {
		goto J
	}
ac:
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fy = mc - e5
cd:
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fy - fz
	fA = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 226, fA, fz)
	a = m.M
	e = m.StepsLeft
	ah = fA
u:
	m.G0 = bj + 16
	if ah == 0 {
		goto ce
	}
	mk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = e - 1
	ml = Fn3342(m, l0, j+r+(q^-1), i, mk, 1, l1)
	a = m.M
	e = m.StepsLeft
	l = ml
	goto b
bh:
	bi = j + r + (q ^ -1)
	if uint32(j) < uint32(k) {
		goto cf
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	lZ = lY | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(lZ)
	g = 8
	h = bi
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = 8
	h = bi
	goto a
cf:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((lU-48)&255) <= 9 {
		goto cg
	}
	b7 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b7
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if base.B2i32(lW != 46)|base.B2i32(uint32(k) <= uint32(b7)) != 0 {
		goto ad
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if lX != 46 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 9
	h = bi
	goto a
cg:
	m.StepsLeft = e - 1
	lV = Fn11138(m, l0, 46, bi, i, l1, 172, 936)
	a = m.M
	e = m.StepsLeft
	l = lV
	goto b
b8:
	e3 = l0 - 172
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e4 = 1
	l5 = l4 | e4
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(l5)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, 0, e4)
	a = m.M
	e = m.StepsLeft
	ah = 0
	goto u
J:
	*(*int32)(unsafe.Add(a, uint32(b8))) = 1
	ah = cc
	goto u
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = E
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.I32_extend8_s(ag) < 0 {
		goto ch
	}
	ge = ag
	gf = b9
ci:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[199]))))
	if me != 0 {
		cD = E
		cE = gf
		goto K
	}
k:
	gh = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 227, gh, 1)
	a = m.M
	e = m.StepsLeft
	ah = gh
	goto u
b9:
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	ah = cc
	goto u
ca:
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fy = l7
	goto cd
cb:
	if base.B2i32(uint32(b-69891) < 36)|base.B2i32(uint32(b-69840) < 25)|(base.B2i32(b == 69749)|base.B2i32(uint32(b-69763) < 45))|(base.B2i32(uint32(b-69745) < 2)|base.B2i32(uint32(b-69635) < 53)|(base.B2i32(uint32(b-69600) < 23)|base.B2i32(uint32(b-69552) < 21)))|(base.B2i32(uint32(b-69488) < 18)|base.B2i32(uint32(b-69424) < 22)|(base.B2i32(b == 69415)|base.B2i32(uint32(b-69376) < 29))|base.B2i32(uint32(b-69314) < 6)) != 0 {
		goto d
	}
	w = b & -2
	e6 = 28
	if base.B2i32(w == 69296)|base.B2i32(uint32(b-69248) < 42)|(base.B2i32(uint32(b-68975) < 23)|base.B2i32(uint32(b-68938) < uint32(e6)))|(base.B2i32(uint32(b-68864) < 36)|base.B2i32(uint32(b&-65-68736) < 51)|(base.B2i32(uint32(b-68608) < 73)|base.B2i32(uint32(b-68480) < 18)))|(base.B2i32(uint32(b-68448) < 19)|base.B2i32(uint32(b-68416) < 22)|(base.B2i32(uint32(b-68352) < 54)|base.B2i32(uint32(b-68297) < uint32(e6)))) != 0 {
		goto d
	}
	bk = b & -8
	cd = 29
	if base.B2i32(bk == 68288)|base.B2i32(uint32(b-68224) < uint32(cd))|(base.B2i32(uint32(b-68192) < uint32(cd))|base.B2i32(uint32(b-68121) < uint32(cd)))|base.B2i32(uint32(b-68117) < 3) != 0 {
		goto d
	}
	F = b & -4
	ce = 26
	e7 = 22
	e8 = 19
	e9 = 23
	fa = 2
	fb = 6
	fc = 52
	fd = 7
	cf = 15
	fe = 11
	cg = 36
	ff = 30
	if base.B2i32(F == 68112)|base.B2i32(b == 68096)|(base.B2i32(w == 68030)|base.B2i32(uint32(b-67968) < 56))|(base.B2i32(uint32(b-67904) < uint32(ce))|base.B2i32(uint32(b-67872) < uint32(ce))|(base.B2i32(w == 67828)|base.B2i32(uint32(b-67840) < uint32(e7))))|(base.B2i32(uint32(b-67808) < uint32(e8))|base.B2i32(uint32(b-67712) < 31)|(base.B2i32(uint32(b-67680) < uint32(e9))|base.B2i32(uint32(b-67647) < uint32(e9)))|(base.B2i32(b == 67644)|base.B2i32(uint32(b-67639) < uint32(fa))|(base.B2i32(b == 67592)|base.B2i32(uint32(b-67594) < 44))))|(base.B2i32(uint32(b-67584) < uint32(fb))|base.B2i32(uint32(b-67506) < 9)|(base.B2i32(uint32(b-67463) < 42)|base.B2i32(uint32(b-67456) < uint32(fb)))|(base.B2i32(bk == 67424)|base.B2i32(uint32(b-67392) < uint32(e7))|(base.B2i32(uint32(b-67072) < 311)|base.B2i32(uint32(b-67008) < uint32(fc))))|(base.B2i32(uint32(b-67003) < uint32(fa))|base.B2i32(uint32(b-66995) < uint32(fd))|(base.B2i32(uint32(b-66979) < uint32(cf))|base.B2i32(uint32(b-66967) < uint32(fe)))|(base.B2i32(w == 66964)|base.B2i32(uint32(b-66956) < uint32(fd))|(base.B2i32(uint32(b-66940) < uint32(cf))|base.B2i32(uint32(b-66928) < uint32(fe))))))|(base.B2i32(uint32(b-66864) < uint32(fc))|base.B2i32(uint32(b-66816) < 40)|(base.B2i32(uint32(b-66776) < uint32(cg))|base.B2i32(uint32(b-66736) < uint32(cg)))|(base.B2i32(uint32(b-66560) < 158)|base.B2i32(uint32(b-66513) < 5)|(base.B2i32(bk == 66504)|base.B2i32(uint32(b-66464) < uint32(cg))))|(base.B2i32(uint32(b-66432) < uint32(ff))|base.B2i32(uint32(b-66384) < 38)|(base.B2i32(b&-32 == 66304)|base.B2i32(uint32(b-66349) < uint32(ff)))|(base.B2i32(uint32(b-66208) < 49)|base.B2i32(uint32(b-66176) < 29)|(base.B2i32(uint32(b-65856) < 53)|base.B2i32(uint32(b-65664) < 123))))|(base.B2i32(uint32(b-65616) < 14)|base.B2i32(uint32(b-65599) < uint32(cf))|(base.B2i32(w == 65596)|base.B2i32(uint32(b-65576) < uint32(e8)))|(base.B2i32(uint32(b-65536) < 12)|base.B2i32(uint32(b-65549) < uint32(ce))))) != 0 {
		goto d
	}
	switch b - 69956 {
	case 0, 3:
		goto g
	default:
	}
	if base.B2i32(uint32(b-70081) < 4)|base.B2i32(uint32(b-70019) < 48)|(base.B2i32(b == 70006)|base.B2i32(uint32(b-69968) < 35)) != 0 {
		goto d
	}
	switch b - 70106 {
	case 0, 2:
		goto g
	default:
	}
	fg = 7
	fh = 2
	if base.B2i32(w == 70450)|base.B2i32(uint32(b-70453) < 5)|(base.B2i32(uint32(b-70442) < uint32(fg))|base.B2i32(uint32(b-70419) < 22))|(base.B2i32(uint32(b-70415) < uint32(fh))|base.B2i32(uint32(b-70405) < 8)|(base.B2i32(uint32(b-70320) < 47)|base.B2i32(uint32(b-70303) < 10)))|(base.B2i32(uint32(b-70287) < 15)|base.B2i32(uint32(b-70282) < 4)|(base.B2i32(b == 70280)|base.B2i32(uint32(b-70272) < uint32(fg)))|(base.B2i32(uint32(b-70207) < uint32(fh))|base.B2i32(uint32(b-70144) < 18)|base.B2i32(uint32(b-70163) < 25))) != 0 {
		goto d
	}
	fi = b - 70461
	if base.B2i32(fi == 0)|base.B2i32(fi == 19) != 0 {
		goto g
	}
	if base.B2i32(uint32(b-70493) < 5)|base.B2i32(uint32(b-70528) < 10) != 0 {
		goto d
	}
	switch b - 70539 {
	case 0, 3:
		goto g
	default:
	}
	if uint32(b-70544) < 38 {
		goto d
	}
	fj = b - 70583
	fk = 0
	fl = 8
	fm = 48
	if base.B2i32(base.B2i32(28 < uint32(fj))|base.B2i32(int32(1)<<(uint(fj)%32)&335544321 == fk) == fk)|base.B2i32(uint32(b-71960) < 24)|(base.B2i32(uint32(b-71957) < 2)|base.B2i32(uint32(b-71948) < uint32(fl)))|(base.B2i32(b == 71945)|base.B2i32(uint32(b-71935) < uint32(fl))|(base.B2i32(uint32(b-71840) < 64)|base.B2i32(uint32(b-71680) < 44)))|(base.B2i32(uint32(b-71488) < 7)|base.B2i32(uint32(b-71424) < 27)|(base.B2i32(b == 71352)|base.B2i32(uint32(b-71296) < 43))|(base.B2i32(b == 71236)|base.B2i32(uint32(b-71168) < uint32(fm))|(base.B2i32(F == 71128)|base.B2i32(uint32(b-71040) < 47))))|(base.B2i32(b == 70855)|base.B2i32(w == 70852)|(base.B2i32(uint32(b-70784) < uint32(fm))|base.B2i32(uint32(b-70751) < 3))|(base.B2i32(uint32(b-70656) < 53)|base.B2i32(uint32(b-70727) < 4))) != 0 {
		goto d
	}
	switch b - 71999 {
	case 0, 2:
		goto g
	default:
	}
	if base.B2i32(bk == 72096)|base.B2i32(uint32(b-72106) < 39) != 0 {
		goto d
	}
	switch b - 72161 {
	case 0, 2:
		goto g
	case 1:
		goto ae
	default:
	}
	if b != 72192 {
		goto ae
	}
d:
	cl = 1
af:
	if cl != 0 {
		goto J
	}
	goto ac
g:
	cl = 1
	goto af
ae:
	aG = 2
	N = 7
	ch = 5
	fn = 3
	X = 31
	aH = 30
	fo = 28
	fp = 44
	fq = 45
	ci = 6
	fr = 8
	O = 25
	cj = 4
	fs = 9
	ck = 13
	ft = 32
	fu = 19
	if base.B2i32(b == 72250)|base.B2i32(uint32(b-72203) < 40)|(base.B2i32(b == 72272)|base.B2i32(uint32(b-126497) < uint32(aG)))|(base.B2i32(F == 126464)|base.B2i32(uint32(b-126469) < 27)|(base.B2i32(b == 125259)|base.B2i32(uint32(b-125184) < 68)))|(base.B2i32(uint32(b-124928) < 197)|base.B2i32(uint32(b-124912) < 15)|(base.B2i32(F == 124904)|base.B2i32(uint32(b-124909) < uint32(aG)))|(base.B2i32(w == 124670)|base.B2i32(uint32(b-124896) < uint32(N))|(base.B2i32(uint32(b-124656) < uint32(ch))|base.B2i32(uint32(b-124647) < uint32(N)))))|(base.B2i32(w == 124644)|base.B2i32(uint32(b-124640) < uint32(fn))|(base.B2i32(b == 124400)|base.B2i32(uint32(b-124608) < uint32(X)))|(base.B2i32(uint32(b-124368) < uint32(aH))|base.B2i32(uint32(b-124112) < uint32(fo))|(base.B2i32(uint32(b-123584) < uint32(fp))|base.B2i32(uint32(b-123536) < uint32(aH))))|(base.B2i32(b == 123214)|base.B2i32(uint32(b-123191) < uint32(N))|(base.B2i32(uint32(b-123136) < uint32(fq))|base.B2i32(uint32(b-122928) < 62))|(base.B2i32(uint32(b-122661) < uint32(ci))|base.B2i32(uint32(b-122624) < uint32(X))|(base.B2i32(uint32(b-120772) < uint32(fr))|base.B2i32(uint32(b-120746) < uint32(O))))))|(base.B2i32(uint32(b-120714) < uint32(X))|base.B2i32(uint32(b-120688) < uint32(O))|(base.B2i32(uint32(b-120656) < uint32(X))|base.B2i32(uint32(b-120630) < uint32(O)))|(base.B2i32(uint32(b-120598) < uint32(X))|base.B2i32(uint32(b-120572) < uint32(O))|(base.B2i32(uint32(b-120540) < uint32(X))|base.B2i32(uint32(b-120514) < uint32(O))))|(base.B2i32(uint32(b-120488) < uint32(O))|base.B2i32(uint32(b-120146) < 340)|(base.B2i32(b == 120134)|base.B2i32(uint32(b-120138) < uint32(N)))|(base.B2i32(uint32(b-120128) < uint32(ch))|base.B2i32(uint32(b-120123) < uint32(cj))|(base.B2i32(uint32(b-120094) < uint32(fo))|base.B2i32(uint32(b-120086) < uint32(N)))))|(base.B2i32(uint32(b-120077) < uint32(fr))|base.B2i32(uint32(b-120071) < uint32(cj))|(base.B2i32(uint32(b-120005) < 65)|base.B2i32(uint32(b-119997) < uint32(N)))|(base.B2i32(b == 119995)|base.B2i32(uint32(b-119982) < 12)|(base.B2i32(uint32(b-119977) < uint32(cj))|base.B2i32(uint32(b-119973) < uint32(aG))))|(base.B2i32(b == 119970)|base.B2i32(w == 119966)|(base.B2i32(uint32(b-119894) < 71)|base.B2i32(uint32(b-119808) < 85))|(base.B2i32(uint32(b-113808) < 10)|base.B2i32(uint32(b-113792) < uint32(fs))|(base.B2i32(uint32(b-113776) < uint32(ck))|base.B2i32(uint32(b-113664) < 107))))))|(base.B2i32(F == 110948)|base.B2i32(uint32(b-110960) < 396)|(base.B2i32(b == 110933)|base.B2i32(uint32(b-110928) < uint32(fn)))|(base.B2i32(b == 110898)|base.B2i32(uint32(b-110592) < 291)|(base.B2i32(uint32(b-110589) < uint32(aG))|base.B2i32(uint32(b-110581) < uint32(N))))|(base.B2i32(F == 110576)|base.B2i32(uint32(b-101760) < 115)|(base.B2i32(uint32(b-101631) < uint32(ft))|base.B2i32(uint32(b-94208) < 7382))|(base.B2i32(b == 94179)|base.B2i32(uint32(b-94194) < uint32(ch))|(base.B2i32(w == 94176)|base.B2i32(uint32(b-94099) < uint32(ck)))))|(base.B2i32(b == 94032)|base.B2i32(uint32(b-93952) < 75)|(base.B2i32(uint32(b-93883) < uint32(O))|base.B2i32(uint32(b-93856) < uint32(O)))|(base.B2i32(b&-64 == 93760)|base.B2i32(uint32(b-93504) < uint32(fq))|(base.B2i32(uint32(b-93053) < uint32(fu))|base.B2i32(uint32(b-93027) < 21)))|(base.B2i32(F == 92992)|base.B2i32(uint32(b-92928) < 48)|(base.B2i32(uint32(b-92880) < uint32(aH))|base.B2i32(uint32(b-92784) < 79))|(base.B2i32(uint32(b-92736) < uint32(X))|base.B2i32(uint32(b-92160) < 569)|(base.B2i32(uint32(b-90368) < uint32(aH))|base.B2i32(uint32(b-82944) < 583)))))|(base.B2i32(uint32(b-78944) < 3995)|base.B2i32(uint32(b-78913) < uint32(ci))|(base.B2i32(uint32(b-77824) < 1072)|base.B2i32(uint32(b-77712) < 97))|(base.B2i32(uint32(b-74880) < 196)|base.B2i32(uint32(b-74752) < 111)|(base.B2i32(b == 73648)|base.B2i32(uint32(b-73728) < 922)))|(base.B2i32(uint32(b-73490) < 34)|base.B2i32(uint32(b-73476) < uint32(ck))|(base.B2i32(b == 73474)|base.B2i32(uint32(b-73440) < uint32(fu)))|(base.B2i32(b == 73112)|base.B2i32(uint32(b-73136) < uint32(fp))|(base.B2i32(uint32(b-73066) < uint32(ft))|base.B2i32(uint32(b-73063) < uint32(aG)))))|(base.B2i32(b == 73030)|base.B2i32(uint32(b-73056) < uint32(ci))|(base.B2i32(w == 72968)|base.B2i32(uint32(b-72971) < 38))|(base.B2i32(uint32(b-72960) < uint32(N))|base.B2i32(uint32(b-72818) < uint32(aH))|(base.B2i32(b == 72768)|base.B2i32(uint32(b-72714) < 37)))|(base.B2i32(uint32(b-72704) < uint32(fs))|base.B2i32(uint32(b-72640) < 33)|(base.B2i32(b == 72349)|base.B2i32(uint32(b-72368) < 73))|base.B2i32(uint32(b-72284) < 46))))) != 0 {
		goto d
	}
	switch b - 126500 {
	case 0, 3:
		goto g
	default:
	}
	if base.B2i32(F == 126516)|base.B2i32(uint32(b-126505) < 10) != 0 {
		goto d
	}
	fv = b - 126521
	if base.B2i32(uint32(fv) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(fv))%64)))&1) != 0 {
		goto g
	}
	fw = 17
	fx = 4
	if base.B2i32(uint32(b-196608) < 4939)|base.B2i32(uint32(b-194560) < 542)|(base.B2i32(uint32(b-191472) < 622)|base.B2i32(uint32(b-183984) < 7473))|(base.B2i32(uint32(b-178208) < 5774)|base.B2i32(uint32(b-173824) < 4382)|(base.B2i32(uint32(b-131072) < 42720)|base.B2i32(uint32(b-126635) < uint32(fw))))|(base.B2i32(uint32(b-126629) < 5)|base.B2i32(uint32(b-126625) < 3)|(base.B2i32(uint32(b-126603) < uint32(fw))|base.B2i32(uint32(b-126592) < 10))|(base.B2i32(b == 126590)|base.B2i32(uint32(b-126585) < uint32(fx))|(base.B2i32(F == 126580)|base.B2i32(uint32(b-126572) < 7))))|(base.B2i32(b == 126564)|base.B2i32(uint32(b-126567) < uint32(fx))) != 0 {
		goto d
	}
	if uint32(b-126561) < 2 {
		goto g
	}
	cl = base.B2i32(uint32(b-201552) < 8490)
	goto af
cc:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))))
	if l8 == 0 {
		goto ac
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cD + cE
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	ah = 1
	goto u
cj:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[195]))))
	gg = 6
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf<<(uint(gg)%32)|cs)+uint32(_consts[196]))))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(mg*gg)+uint32(_consts[197]))))
	if mh&2 == 0 {
		goto k
	}
	cD = E
	cE = ct
	goto K
ch:
	fB = ag & 224
	if fB == 192 {
		goto ck
	}
	if ag&240 == 224 {
		goto cl
	}
	if ag&248 != 240 {
		goto k
	}
	cn = 7
	bl = 3
	co = ez
	cp = 65536
ag:
	if e2-ca < bl {
		goto k
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	if -65 < fC {
		goto k
	}
	fD = ag & cn
	fE = fD << 6
	fF = fC & 63
	cq = fE | fF
	if fB == 192 {
		goto cm
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if -65 < fG {
		goto k
	}
	fH = cq << 6
	fI = fG & 63
	cr = fH | fI
	if co != 0 {
		goto cn
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	if -65 < fJ {
		goto k
	}
	fK = cr << 6
	fL = fJ & 63
	bm = cr
	d = fK | fL
	aI = fK
	cs = fL
ah:
	if base.B2i32(bm&32736 == 864)|base.B2i32(1114111 < uint32(aI))|base.B2i32(uint32(d) < uint32(cp)) != 0 {
		goto k
	}
	ct = bl + 1
	if 65536 <= uint32(aI) {
		goto co
	}
	if 127 < uint32(aI) {
		goto cj
	}
	ge = d
	gf = ct
	goto ci
ck:
	cn = 31
	bl = b9
	co = ez
	cp = 128
	goto ag
cl:
	cn = 15
	bl = 2
	co = 1
	cp = 2048
	goto ag
cm:
	bm = fD
	d = cq
	aI = fE
	cs = fF
	goto ah
cn:
	bm = cq
	d = cr
	aI = fH
	cs = fI
	goto ah
co:
	if base.B2i32(uint32(d-69891) < 36)|base.B2i32(uint32(d-69840) < 25)|(base.B2i32(d == 69749)|base.B2i32(uint32(d-69763) < 45))|(base.B2i32(uint32(d-69745) < 2)|base.B2i32(uint32(d-69635) < 53)|(base.B2i32(uint32(d-69600) < 23)|base.B2i32(uint32(d-69552) < 21)))|(base.B2i32(uint32(d-69488) < 18)|base.B2i32(uint32(d-69424) < 22)|(base.B2i32(d == 69415)|base.B2i32(uint32(d-69376) < 29))|base.B2i32(uint32(d-69314) < 6)) != 0 {
		goto e
	}
	x = d & -2
	fM = 28
	if base.B2i32(x == 69296)|base.B2i32(uint32(d-69248) < 42)|(base.B2i32(uint32(d-68975) < 23)|base.B2i32(uint32(d-68938) < uint32(fM)))|(base.B2i32(uint32(d-68864) < 36)|base.B2i32(uint32(d&-65-68736) < 51)|(base.B2i32(uint32(d-68608) < 73)|base.B2i32(uint32(d-68480) < 18)))|(base.B2i32(uint32(d-68448) < 19)|base.B2i32(uint32(d-68416) < 22)|(base.B2i32(uint32(d-68352) < 54)|base.B2i32(uint32(d-68297) < uint32(fM)))) != 0 {
		goto e
	}
	bn = d & -8
	cu = 29
	if base.B2i32(bn == 68288)|base.B2i32(uint32(d-68224) < uint32(cu))|(base.B2i32(uint32(d-68192) < uint32(cu))|base.B2i32(uint32(d-68121) < uint32(cu)))|base.B2i32(uint32(d-68117) < 3) != 0 {
		goto e
	}
	G = d & -4
	cv = 26
	fN = 22
	fO = 19
	fP = 23
	fQ = 2
	fR = 6
	fS = 52
	fT = 7
	cw = 15
	fU = 11
	cx = 36
	fV = 30
	if base.B2i32(G == 68112)|base.B2i32(d == 68096)|(base.B2i32(x == 68030)|base.B2i32(uint32(d-67968) < 56))|(base.B2i32(uint32(d-67904) < uint32(cv))|base.B2i32(uint32(d-67872) < uint32(cv))|(base.B2i32(x == 67828)|base.B2i32(uint32(d-67840) < uint32(fN))))|(base.B2i32(uint32(d-67808) < uint32(fO))|base.B2i32(uint32(d-67712) < 31)|(base.B2i32(uint32(d-67680) < uint32(fP))|base.B2i32(uint32(d-67647) < uint32(fP)))|(base.B2i32(d == 67644)|base.B2i32(uint32(d-67639) < uint32(fQ))|(base.B2i32(d == 67592)|base.B2i32(uint32(d-67594) < 44))))|(base.B2i32(uint32(d-67584) < uint32(fR))|base.B2i32(uint32(d-67506) < 9)|(base.B2i32(uint32(d-67463) < 42)|base.B2i32(uint32(d-67456) < uint32(fR)))|(base.B2i32(bn == 67424)|base.B2i32(uint32(d-67392) < uint32(fN))|(base.B2i32(uint32(d-67072) < 311)|base.B2i32(uint32(d-67008) < uint32(fS))))|(base.B2i32(uint32(d-67003) < uint32(fQ))|base.B2i32(uint32(d-66995) < uint32(fT))|(base.B2i32(uint32(d-66979) < uint32(cw))|base.B2i32(uint32(d-66967) < uint32(fU)))|(base.B2i32(x == 66964)|base.B2i32(uint32(d-66956) < uint32(fT))|(base.B2i32(uint32(d-66940) < uint32(cw))|base.B2i32(uint32(d-66928) < uint32(fU))))))|(base.B2i32(uint32(d-66864) < uint32(fS))|base.B2i32(uint32(d-66816) < 40)|(base.B2i32(uint32(d-66776) < uint32(cx))|base.B2i32(uint32(d-66736) < uint32(cx)))|(base.B2i32(uint32(d-66560) < 158)|base.B2i32(uint32(d-66513) < 5)|(base.B2i32(bn == 66504)|base.B2i32(uint32(d-66464) < uint32(cx))))|(base.B2i32(uint32(d-66432) < uint32(fV))|base.B2i32(uint32(d-66384) < 38)|(base.B2i32(d&-32 == 66304)|base.B2i32(uint32(d-66349) < uint32(fV)))|(base.B2i32(uint32(d-66208) < 49)|base.B2i32(uint32(d-66176) < 29)|(base.B2i32(uint32(d-65856) < 53)|base.B2i32(uint32(d-65664) < 123))))|(base.B2i32(uint32(d-65616) < 14)|base.B2i32(uint32(d-65599) < uint32(cw))|(base.B2i32(x == 65596)|base.B2i32(uint32(d-65576) < uint32(fO)))|(base.B2i32(uint32(d-65536) < 12)|base.B2i32(uint32(d-65549) < uint32(cv))))) != 0 {
		goto e
	}
	switch d - 69956 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(uint32(d-70081) < 4)|base.B2i32(uint32(d-70019) < 48)|(base.B2i32(d == 70006)|base.B2i32(uint32(d-69968) < 35)) != 0 {
		goto e
	}
	switch d - 70106 {
	case 0, 2:
		goto h
	default:
	}
	fW = 7
	fX = 2
	if base.B2i32(x == 70450)|base.B2i32(uint32(d-70453) < 5)|(base.B2i32(uint32(d-70442) < uint32(fW))|base.B2i32(uint32(d-70419) < 22))|(base.B2i32(uint32(d-70415) < uint32(fX))|base.B2i32(uint32(d-70405) < 8)|(base.B2i32(uint32(d-70320) < 47)|base.B2i32(uint32(d-70303) < 10)))|(base.B2i32(uint32(d-70287) < 15)|base.B2i32(uint32(d-70282) < 4)|(base.B2i32(d == 70280)|base.B2i32(uint32(d-70272) < uint32(fW)))|(base.B2i32(uint32(d-70207) < uint32(fX))|base.B2i32(uint32(d-70144) < 18)|base.B2i32(uint32(d-70163) < 25))) != 0 {
		goto e
	}
	fY = d - 70461
	if base.B2i32(fY == 0)|base.B2i32(fY == 19) != 0 {
		goto h
	}
	if base.B2i32(uint32(d-70493) < 5)|base.B2i32(uint32(d-70528) < 10) != 0 {
		goto e
	}
	switch d - 70539 {
	case 0, 3:
		goto h
	default:
	}
	if uint32(d-70544) < 38 {
		goto e
	}
	fZ = d - 70583
	f0 = 0
	f1 = 8
	f2 = 48
	if base.B2i32(base.B2i32(28 < uint32(fZ))|base.B2i32(int32(1)<<(uint(fZ)%32)&335544321 == f0) == f0)|base.B2i32(uint32(d-71960) < 24)|(base.B2i32(uint32(d-71957) < 2)|base.B2i32(uint32(d-71948) < uint32(f1)))|(base.B2i32(d == 71945)|base.B2i32(uint32(d-71935) < uint32(f1))|(base.B2i32(uint32(d-71840) < 64)|base.B2i32(uint32(d-71680) < 44)))|(base.B2i32(uint32(d-71488) < 7)|base.B2i32(uint32(d-71424) < 27)|(base.B2i32(d == 71352)|base.B2i32(uint32(d-71296) < 43))|(base.B2i32(d == 71236)|base.B2i32(uint32(d-71168) < uint32(f2))|(base.B2i32(G == 71128)|base.B2i32(uint32(d-71040) < 47))))|(base.B2i32(d == 70855)|base.B2i32(x == 70852)|(base.B2i32(uint32(d-70784) < uint32(f2))|base.B2i32(uint32(d-70751) < 3))|(base.B2i32(uint32(d-70656) < 53)|base.B2i32(uint32(d-70727) < 4))) != 0 {
		goto e
	}
	switch d - 71999 {
	case 0, 2:
		goto h
	default:
	}
	if base.B2i32(bn == 72096)|base.B2i32(uint32(d-72106) < 39) != 0 {
		goto e
	}
	switch d - 72161 {
	case 0, 2:
		goto h
	case 1:
		goto ai
	default:
	}
	if d != 72192 {
		goto ai
	}
e:
	cC = 1
aj:
	if cC == 0 {
		goto k
	}
	md = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cD = md
	cE = ct
	goto K
h:
	cC = 1
	goto aj
ai:
	aJ = 2
	P = 7
	cy = 5
	f3 = 3
	Y = 31
	aK = 30
	f4 = 28
	f5 = 44
	f6 = 45
	cz = 6
	f7 = 8
	Q = 25
	cA = 4
	f8 = 9
	cB = 13
	f9 = 32
	ga = 19
	if base.B2i32(d == 72250)|base.B2i32(uint32(d-72203) < 40)|(base.B2i32(d == 72272)|base.B2i32(uint32(d-126497) < uint32(aJ)))|(base.B2i32(G == 126464)|base.B2i32(uint32(d-126469) < 27)|(base.B2i32(d == 125259)|base.B2i32(uint32(d-125184) < 68)))|(base.B2i32(uint32(d-124928) < 197)|base.B2i32(uint32(d-124912) < 15)|(base.B2i32(G == 124904)|base.B2i32(uint32(d-124909) < uint32(aJ)))|(base.B2i32(x == 124670)|base.B2i32(uint32(d-124896) < uint32(P))|(base.B2i32(uint32(d-124656) < uint32(cy))|base.B2i32(uint32(d-124647) < uint32(P)))))|(base.B2i32(x == 124644)|base.B2i32(uint32(d-124640) < uint32(f3))|(base.B2i32(d == 124400)|base.B2i32(uint32(d-124608) < uint32(Y)))|(base.B2i32(uint32(d-124368) < uint32(aK))|base.B2i32(uint32(d-124112) < uint32(f4))|(base.B2i32(uint32(d-123584) < uint32(f5))|base.B2i32(uint32(d-123536) < uint32(aK))))|(base.B2i32(d == 123214)|base.B2i32(uint32(d-123191) < uint32(P))|(base.B2i32(uint32(d-123136) < uint32(f6))|base.B2i32(uint32(d-122928) < 62))|(base.B2i32(uint32(d-122661) < uint32(cz))|base.B2i32(uint32(d-122624) < uint32(Y))|(base.B2i32(uint32(d-120772) < uint32(f7))|base.B2i32(uint32(d-120746) < uint32(Q))))))|(base.B2i32(uint32(d-120714) < uint32(Y))|base.B2i32(uint32(d-120688) < uint32(Q))|(base.B2i32(uint32(d-120656) < uint32(Y))|base.B2i32(uint32(d-120630) < uint32(Q)))|(base.B2i32(uint32(d-120598) < uint32(Y))|base.B2i32(uint32(d-120572) < uint32(Q))|(base.B2i32(uint32(d-120540) < uint32(Y))|base.B2i32(uint32(d-120514) < uint32(Q))))|(base.B2i32(uint32(d-120488) < uint32(Q))|base.B2i32(uint32(d-120146) < 340)|(base.B2i32(d == 120134)|base.B2i32(uint32(d-120138) < uint32(P)))|(base.B2i32(uint32(d-120128) < uint32(cy))|base.B2i32(uint32(d-120123) < uint32(cA))|(base.B2i32(uint32(d-120094) < uint32(f4))|base.B2i32(uint32(d-120086) < uint32(P)))))|(base.B2i32(uint32(d-120077) < uint32(f7))|base.B2i32(uint32(d-120071) < uint32(cA))|(base.B2i32(uint32(d-120005) < 65)|base.B2i32(uint32(d-119997) < uint32(P)))|(base.B2i32(d == 119995)|base.B2i32(uint32(d-119982) < 12)|(base.B2i32(uint32(d-119977) < uint32(cA))|base.B2i32(uint32(d-119973) < uint32(aJ))))|(base.B2i32(d == 119970)|base.B2i32(x == 119966)|(base.B2i32(uint32(d-119894) < 71)|base.B2i32(uint32(d-119808) < 85))|(base.B2i32(uint32(d-113808) < 10)|base.B2i32(uint32(d-113792) < uint32(f8))|(base.B2i32(uint32(d-113776) < uint32(cB))|base.B2i32(uint32(d-113664) < 107))))))|(base.B2i32(G == 110948)|base.B2i32(uint32(d-110960) < 396)|(base.B2i32(d == 110933)|base.B2i32(uint32(d-110928) < uint32(f3)))|(base.B2i32(d == 110898)|base.B2i32(uint32(d-110592) < 291)|(base.B2i32(uint32(d-110589) < uint32(aJ))|base.B2i32(uint32(d-110581) < uint32(P))))|(base.B2i32(G == 110576)|base.B2i32(uint32(d-101760) < 115)|(base.B2i32(uint32(d-101631) < uint32(f9))|base.B2i32(uint32(d-94208) < 7382))|(base.B2i32(d == 94179)|base.B2i32(uint32(d-94194) < uint32(cy))|(base.B2i32(x == 94176)|base.B2i32(uint32(d-94099) < uint32(cB)))))|(base.B2i32(d == 94032)|base.B2i32(uint32(d-93952) < 75)|(base.B2i32(uint32(d-93883) < uint32(Q))|base.B2i32(uint32(d-93856) < uint32(Q)))|(base.B2i32(d&-64 == 93760)|base.B2i32(uint32(d-93504) < uint32(f6))|(base.B2i32(uint32(d-93053) < uint32(ga))|base.B2i32(uint32(d-93027) < 21)))|(base.B2i32(G == 92992)|base.B2i32(uint32(d-92928) < 48)|(base.B2i32(uint32(d-92880) < uint32(aK))|base.B2i32(uint32(d-92784) < 79))|(base.B2i32(uint32(d-92736) < uint32(Y))|base.B2i32(uint32(d-92160) < 569)|(base.B2i32(uint32(d-90368) < uint32(aK))|base.B2i32(uint32(d-82944) < 583)))))|(base.B2i32(uint32(d-78944) < 3995)|base.B2i32(uint32(d-78913) < uint32(cz))|(base.B2i32(uint32(d-77824) < 1072)|base.B2i32(uint32(d-77712) < 97))|(base.B2i32(uint32(d-74880) < 196)|base.B2i32(uint32(d-74752) < 111)|(base.B2i32(d == 73648)|base.B2i32(uint32(d-73728) < 922)))|(base.B2i32(uint32(d-73490) < 34)|base.B2i32(uint32(d-73476) < uint32(cB))|(base.B2i32(d == 73474)|base.B2i32(uint32(d-73440) < uint32(ga)))|(base.B2i32(d == 73112)|base.B2i32(uint32(d-73136) < uint32(f5))|(base.B2i32(uint32(d-73066) < uint32(f9))|base.B2i32(uint32(d-73063) < uint32(aJ)))))|(base.B2i32(d == 73030)|base.B2i32(uint32(d-73056) < uint32(cz))|(base.B2i32(x == 72968)|base.B2i32(uint32(d-72971) < 38))|(base.B2i32(uint32(d-72960) < uint32(P))|base.B2i32(uint32(d-72818) < uint32(aK))|(base.B2i32(d == 72768)|base.B2i32(uint32(d-72714) < 37)))|(base.B2i32(uint32(d-72704) < uint32(f8))|base.B2i32(uint32(d-72640) < 33)|(base.B2i32(d == 72349)|base.B2i32(uint32(d-72368) < 73))|base.B2i32(uint32(d-72284) < 46))))) != 0 {
		goto e
	}
	switch d - 126500 {
	case 0, 3:
		goto h
	default:
	}
	if base.B2i32(G == 126516)|base.B2i32(uint32(d-126505) < 10) != 0 {
		goto e
	}
	gb = d - 126521
	if base.B2i32(uint32(gb) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(gb))%64)))&1) != 0 {
		goto h
	}
	gc = 17
	gd = 4
	if base.B2i32(uint32(d-196608) < 4939)|base.B2i32(uint32(d-194560) < 542)|(base.B2i32(uint32(d-191472) < 622)|base.B2i32(uint32(d-183984) < 7473))|(base.B2i32(uint32(d-178208) < 5774)|base.B2i32(uint32(d-173824) < 4382)|(base.B2i32(uint32(d-131072) < 42720)|base.B2i32(uint32(d-126635) < uint32(gc))))|(base.B2i32(uint32(d-126629) < 5)|base.B2i32(uint32(d-126625) < 3)|(base.B2i32(uint32(d-126603) < uint32(gc))|base.B2i32(uint32(d-126592) < 10))|(base.B2i32(d == 126590)|base.B2i32(uint32(d-126585) < uint32(gd))|(base.B2i32(G == 126580)|base.B2i32(uint32(d-126572) < 7))))|(base.B2i32(d == 126564)|base.B2i32(uint32(d-126567) < uint32(gd))) != 0 {
		goto e
	}
	if uint32(d-126561) < 2 {
		goto h
	}
	cC = base.B2i32(uint32(d-201552) < 8490)
	goto aj
ce:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mj = mi | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mj)
	l = 0
	goto b
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 109
	h = ai
	goto a
b6:
	cF = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cF
	gj = 86
	if uint32(k) <= uint32(cF) {
		g = gj
		h = ai
		goto a
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if mn != 61 {
		g = gj
		h = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 85
	h = ai
	goto a
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 111
	h = bo
	goto a
b5:
	if gl == 18 {
		goto cp
	}
	g = gk
	h = bo
	goto a
b1:
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gP = mp
	goto b4
b2:
	if base.B2i32(uint32(c-69891) < 36)|base.B2i32(uint32(c-69840) < 25)|(base.B2i32(c == 69749)|base.B2i32(uint32(c-69763) < 45))|(base.B2i32(uint32(c-69745) < 2)|base.B2i32(uint32(c-69635) < 53)|(base.B2i32(uint32(c-69600) < 23)|base.B2i32(uint32(c-69552) < 21)))|(base.B2i32(uint32(c-69488) < 18)|base.B2i32(uint32(c-69424) < 22)|(base.B2i32(c == 69415)|base.B2i32(uint32(c-69376) < 29))|base.B2i32(uint32(c-69314) < 6)) != 0 {
		goto f
	}
	y = c & -2
	gm = 28
	if base.B2i32(y == 69296)|base.B2i32(uint32(c-69248) < 42)|(base.B2i32(uint32(c-68975) < 23)|base.B2i32(uint32(c-68938) < uint32(gm)))|(base.B2i32(uint32(c-68864) < 36)|base.B2i32(uint32(c&-65-68736) < 51)|(base.B2i32(uint32(c-68608) < 73)|base.B2i32(uint32(c-68480) < 18)))|(base.B2i32(uint32(c-68448) < 19)|base.B2i32(uint32(c-68416) < 22)|(base.B2i32(uint32(c-68352) < 54)|base.B2i32(uint32(c-68297) < uint32(gm)))) != 0 {
		goto f
	}
	bp = c & -8
	cH = 29
	if base.B2i32(bp == 68288)|base.B2i32(uint32(c-68224) < uint32(cH))|(base.B2i32(uint32(c-68192) < uint32(cH))|base.B2i32(uint32(c-68121) < uint32(cH)))|base.B2i32(uint32(c-68117) < 3) != 0 {
		goto f
	}
	H = c & -4
	cI = 26
	gn = 22
	gp = 19
	gq = 23
	gr = 2
	gs = 6
	gt = 52
	gu = 7
	cJ = 15
	gv = 11
	cK = 36
	gw = 30
	if base.B2i32(H == 68112)|base.B2i32(c == 68096)|(base.B2i32(y == 68030)|base.B2i32(uint32(c-67968) < 56))|(base.B2i32(uint32(c-67904) < uint32(cI))|base.B2i32(uint32(c-67872) < uint32(cI))|(base.B2i32(y == 67828)|base.B2i32(uint32(c-67840) < uint32(gn))))|(base.B2i32(uint32(c-67808) < uint32(gp))|base.B2i32(uint32(c-67712) < 31)|(base.B2i32(uint32(c-67680) < uint32(gq))|base.B2i32(uint32(c-67647) < uint32(gq)))|(base.B2i32(c == 67644)|base.B2i32(uint32(c-67639) < uint32(gr))|(base.B2i32(c == 67592)|base.B2i32(uint32(c-67594) < 44))))|(base.B2i32(uint32(c-67584) < uint32(gs))|base.B2i32(uint32(c-67506) < 9)|(base.B2i32(uint32(c-67463) < 42)|base.B2i32(uint32(c-67456) < uint32(gs)))|(base.B2i32(bp == 67424)|base.B2i32(uint32(c-67392) < uint32(gn))|(base.B2i32(uint32(c-67072) < 311)|base.B2i32(uint32(c-67008) < uint32(gt))))|(base.B2i32(uint32(c-67003) < uint32(gr))|base.B2i32(uint32(c-66995) < uint32(gu))|(base.B2i32(uint32(c-66979) < uint32(cJ))|base.B2i32(uint32(c-66967) < uint32(gv)))|(base.B2i32(y == 66964)|base.B2i32(uint32(c-66956) < uint32(gu))|(base.B2i32(uint32(c-66940) < uint32(cJ))|base.B2i32(uint32(c-66928) < uint32(gv))))))|(base.B2i32(uint32(c-66864) < uint32(gt))|base.B2i32(uint32(c-66816) < 40)|(base.B2i32(uint32(c-66776) < uint32(cK))|base.B2i32(uint32(c-66736) < uint32(cK)))|(base.B2i32(uint32(c-66560) < 158)|base.B2i32(uint32(c-66513) < 5)|(base.B2i32(bp == 66504)|base.B2i32(uint32(c-66464) < uint32(cK))))|(base.B2i32(uint32(c-66432) < uint32(gw))|base.B2i32(uint32(c-66384) < 38)|(base.B2i32(c&-32 == 66304)|base.B2i32(uint32(c-66349) < uint32(gw)))|(base.B2i32(uint32(c-66208) < 49)|base.B2i32(uint32(c-66176) < 29)|(base.B2i32(uint32(c-65856) < 53)|base.B2i32(uint32(c-65664) < 123))))|(base.B2i32(uint32(c-65616) < 14)|base.B2i32(uint32(c-65599) < uint32(cJ))|(base.B2i32(y == 65596)|base.B2i32(uint32(c-65576) < uint32(gp)))|(base.B2i32(uint32(c-65536) < 12)|base.B2i32(uint32(c-65549) < uint32(cI))))) != 0 {
		goto f
	}
	switch c - 69956 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(uint32(c-70081) < 4)|base.B2i32(uint32(c-70019) < 48)|(base.B2i32(c == 70006)|base.B2i32(uint32(c-69968) < 35)) != 0 {
		goto f
	}
	switch c - 70106 {
	case 0, 2:
		goto i
	default:
	}
	gx = 7
	gy = 2
	if base.B2i32(y == 70450)|base.B2i32(uint32(c-70453) < 5)|(base.B2i32(uint32(c-70442) < uint32(gx))|base.B2i32(uint32(c-70419) < 22))|(base.B2i32(uint32(c-70415) < uint32(gy))|base.B2i32(uint32(c-70405) < 8)|(base.B2i32(uint32(c-70320) < 47)|base.B2i32(uint32(c-70303) < 10)))|(base.B2i32(uint32(c-70287) < 15)|base.B2i32(uint32(c-70282) < 4)|(base.B2i32(c == 70280)|base.B2i32(uint32(c-70272) < uint32(gx)))|(base.B2i32(uint32(c-70207) < uint32(gy))|base.B2i32(uint32(c-70144) < 18)|base.B2i32(uint32(c-70163) < 25))) != 0 {
		goto f
	}
	gz = c - 70461
	if base.B2i32(gz == 0)|base.B2i32(gz == 19) != 0 {
		goto i
	}
	if base.B2i32(uint32(c-70493) < 5)|base.B2i32(uint32(c-70528) < 10) != 0 {
		goto f
	}
	switch c - 70539 {
	case 0, 3:
		goto i
	default:
	}
	if uint32(c-70544) < 38 {
		goto f
	}
	gA = c - 70583
	gB = 0
	gC = 8
	gD = 48
	if base.B2i32(base.B2i32(28 < uint32(gA))|base.B2i32(int32(1)<<(uint(gA)%32)&335544321 == gB) == gB)|base.B2i32(uint32(c-71960) < 24)|(base.B2i32(uint32(c-71957) < 2)|base.B2i32(uint32(c-71948) < uint32(gC)))|(base.B2i32(c == 71945)|base.B2i32(uint32(c-71935) < uint32(gC))|(base.B2i32(uint32(c-71840) < 64)|base.B2i32(uint32(c-71680) < 44)))|(base.B2i32(uint32(c-71488) < 7)|base.B2i32(uint32(c-71424) < 27)|(base.B2i32(c == 71352)|base.B2i32(uint32(c-71296) < 43))|(base.B2i32(c == 71236)|base.B2i32(uint32(c-71168) < uint32(gD))|(base.B2i32(H == 71128)|base.B2i32(uint32(c-71040) < 47))))|(base.B2i32(c == 70855)|base.B2i32(y == 70852)|(base.B2i32(uint32(c-70784) < uint32(gD))|base.B2i32(uint32(c-70751) < 3))|(base.B2i32(uint32(c-70656) < 53)|base.B2i32(uint32(c-70727) < 4))) != 0 {
		goto f
	}
	switch c - 71999 {
	case 0, 2:
		goto i
	default:
	}
	if base.B2i32(bp == 72096)|base.B2i32(uint32(c-72106) < 39) != 0 {
		goto f
	}
	switch c - 72161 {
	case 0, 2:
		goto i
	case 1:
		goto ak
	default:
	}
	if c != 72192 {
		goto ak
	}
f:
	cP = 1
al:
	if cP != 0 {
		goto D
	}
	goto aa
i:
	cP = 1
	goto al
ak:
	aL = 2
	R = 7
	cL = 5
	gE = 3
	Z = 31
	aM = 30
	gF = 28
	gG = 44
	gH = 45
	cM = 6
	gI = 8
	S = 25
	cN = 4
	gJ = 9
	cO = 13
	gK = 32
	gL = 19
	if base.B2i32(c == 72250)|base.B2i32(uint32(c-72203) < 40)|(base.B2i32(c == 72272)|base.B2i32(uint32(c-126497) < uint32(aL)))|(base.B2i32(H == 126464)|base.B2i32(uint32(c-126469) < 27)|(base.B2i32(c == 125259)|base.B2i32(uint32(c-125184) < 68)))|(base.B2i32(uint32(c-124928) < 197)|base.B2i32(uint32(c-124912) < 15)|(base.B2i32(H == 124904)|base.B2i32(uint32(c-124909) < uint32(aL)))|(base.B2i32(y == 124670)|base.B2i32(uint32(c-124896) < uint32(R))|(base.B2i32(uint32(c-124656) < uint32(cL))|base.B2i32(uint32(c-124647) < uint32(R)))))|(base.B2i32(y == 124644)|base.B2i32(uint32(c-124640) < uint32(gE))|(base.B2i32(c == 124400)|base.B2i32(uint32(c-124608) < uint32(Z)))|(base.B2i32(uint32(c-124368) < uint32(aM))|base.B2i32(uint32(c-124112) < uint32(gF))|(base.B2i32(uint32(c-123584) < uint32(gG))|base.B2i32(uint32(c-123536) < uint32(aM))))|(base.B2i32(c == 123214)|base.B2i32(uint32(c-123191) < uint32(R))|(base.B2i32(uint32(c-123136) < uint32(gH))|base.B2i32(uint32(c-122928) < 62))|(base.B2i32(uint32(c-122661) < uint32(cM))|base.B2i32(uint32(c-122624) < uint32(Z))|(base.B2i32(uint32(c-120772) < uint32(gI))|base.B2i32(uint32(c-120746) < uint32(S))))))|(base.B2i32(uint32(c-120714) < uint32(Z))|base.B2i32(uint32(c-120688) < uint32(S))|(base.B2i32(uint32(c-120656) < uint32(Z))|base.B2i32(uint32(c-120630) < uint32(S)))|(base.B2i32(uint32(c-120598) < uint32(Z))|base.B2i32(uint32(c-120572) < uint32(S))|(base.B2i32(uint32(c-120540) < uint32(Z))|base.B2i32(uint32(c-120514) < uint32(S))))|(base.B2i32(uint32(c-120488) < uint32(S))|base.B2i32(uint32(c-120146) < 340)|(base.B2i32(c == 120134)|base.B2i32(uint32(c-120138) < uint32(R)))|(base.B2i32(uint32(c-120128) < uint32(cL))|base.B2i32(uint32(c-120123) < uint32(cN))|(base.B2i32(uint32(c-120094) < uint32(gF))|base.B2i32(uint32(c-120086) < uint32(R)))))|(base.B2i32(uint32(c-120077) < uint32(gI))|base.B2i32(uint32(c-120071) < uint32(cN))|(base.B2i32(uint32(c-120005) < 65)|base.B2i32(uint32(c-119997) < uint32(R)))|(base.B2i32(c == 119995)|base.B2i32(uint32(c-119982) < 12)|(base.B2i32(uint32(c-119977) < uint32(cN))|base.B2i32(uint32(c-119973) < uint32(aL))))|(base.B2i32(c == 119970)|base.B2i32(y == 119966)|(base.B2i32(uint32(c-119894) < 71)|base.B2i32(uint32(c-119808) < 85))|(base.B2i32(uint32(c-113808) < 10)|base.B2i32(uint32(c-113792) < uint32(gJ))|(base.B2i32(uint32(c-113776) < uint32(cO))|base.B2i32(uint32(c-113664) < 107))))))|(base.B2i32(H == 110948)|base.B2i32(uint32(c-110960) < 396)|(base.B2i32(c == 110933)|base.B2i32(uint32(c-110928) < uint32(gE)))|(base.B2i32(c == 110898)|base.B2i32(uint32(c-110592) < 291)|(base.B2i32(uint32(c-110589) < uint32(aL))|base.B2i32(uint32(c-110581) < uint32(R))))|(base.B2i32(H == 110576)|base.B2i32(uint32(c-101760) < 115)|(base.B2i32(uint32(c-101631) < uint32(gK))|base.B2i32(uint32(c-94208) < 7382))|(base.B2i32(c == 94179)|base.B2i32(uint32(c-94194) < uint32(cL))|(base.B2i32(y == 94176)|base.B2i32(uint32(c-94099) < uint32(cO)))))|(base.B2i32(c == 94032)|base.B2i32(uint32(c-93952) < 75)|(base.B2i32(uint32(c-93883) < uint32(S))|base.B2i32(uint32(c-93856) < uint32(S)))|(base.B2i32(c&-64 == 93760)|base.B2i32(uint32(c-93504) < uint32(gH))|(base.B2i32(uint32(c-93053) < uint32(gL))|base.B2i32(uint32(c-93027) < 21)))|(base.B2i32(H == 92992)|base.B2i32(uint32(c-92928) < 48)|(base.B2i32(uint32(c-92880) < uint32(aM))|base.B2i32(uint32(c-92784) < 79))|(base.B2i32(uint32(c-92736) < uint32(Z))|base.B2i32(uint32(c-92160) < 569)|(base.B2i32(uint32(c-90368) < uint32(aM))|base.B2i32(uint32(c-82944) < 583)))))|(base.B2i32(uint32(c-78944) < 3995)|base.B2i32(uint32(c-78913) < uint32(cM))|(base.B2i32(uint32(c-77824) < 1072)|base.B2i32(uint32(c-77712) < 97))|(base.B2i32(uint32(c-74880) < 196)|base.B2i32(uint32(c-74752) < 111)|(base.B2i32(c == 73648)|base.B2i32(uint32(c-73728) < 922)))|(base.B2i32(uint32(c-73490) < 34)|base.B2i32(uint32(c-73476) < uint32(cO))|(base.B2i32(c == 73474)|base.B2i32(uint32(c-73440) < uint32(gL)))|(base.B2i32(c == 73112)|base.B2i32(uint32(c-73136) < uint32(gG))|(base.B2i32(uint32(c-73066) < uint32(gK))|base.B2i32(uint32(c-73063) < uint32(aL)))))|(base.B2i32(c == 73030)|base.B2i32(uint32(c-73056) < uint32(cM))|(base.B2i32(y == 72968)|base.B2i32(uint32(c-72971) < 38))|(base.B2i32(uint32(c-72960) < uint32(R))|base.B2i32(uint32(c-72818) < uint32(aM))|(base.B2i32(c == 72768)|base.B2i32(uint32(c-72714) < 37)))|(base.B2i32(uint32(c-72704) < uint32(gJ))|base.B2i32(uint32(c-72640) < 33)|(base.B2i32(c == 72349)|base.B2i32(uint32(c-72368) < 73))|base.B2i32(uint32(c-72284) < 46))))) != 0 {
		goto f
	}
	switch c - 126500 {
	case 0, 3:
		goto i
	default:
	}
	if base.B2i32(H == 126516)|base.B2i32(uint32(c-126505) < 10) != 0 {
		goto f
	}
	gM = c - 126521
	if base.B2i32(uint32(gM) < 39)&(base.I32_wrap_i64(int64(base.Ui64(int64(366338195973))>>(uint(base.I64_extend_i32_u(gM))%64)))&1) != 0 {
		goto i
	}
	gN = 17
	gO = 4
	if base.B2i32(uint32(c-196608) < 4939)|base.B2i32(uint32(c-194560) < 542)|(base.B2i32(uint32(c-191472) < 622)|base.B2i32(uint32(c-183984) < 7473))|(base.B2i32(uint32(c-178208) < 5774)|base.B2i32(uint32(c-173824) < 4382)|(base.B2i32(uint32(c-131072) < 42720)|base.B2i32(uint32(c-126635) < uint32(gN))))|(base.B2i32(uint32(c-126629) < 5)|base.B2i32(uint32(c-126625) < 3)|(base.B2i32(uint32(c-126603) < uint32(gN))|base.B2i32(uint32(c-126592) < 10))|(base.B2i32(c == 126590)|base.B2i32(uint32(c-126585) < uint32(gO))|(base.B2i32(H == 126580)|base.B2i32(uint32(c-126572) < 7))))|(base.B2i32(c == 126564)|base.B2i32(uint32(c-126567) < uint32(gO))) != 0 {
		goto f
	}
	if uint32(c-126561) < 2 {
		goto i
	}
	cP = base.B2i32(uint32(c-201552) < 8490)
	goto al
b3:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))))
	if mq == 0 {
		goto aa
	}
	goto D
b0:
	if gT != 124 {
		g = gS
		h = aj
		goto a
	}
	cR = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cR
	gU = 80
	if uint32(k) <= uint32(cR) {
		g = gU
		h = aj
		goto a
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if mx != 61 {
		g = gU
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 114
	h = aj
	goto a
bZ:
	if gX != 38 {
		g = gW
		h = ak
		goto a
	}
	cT = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cT
	gY = 81
	if uint32(k) <= uint32(cT) {
		g = gY
		h = ak
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if mz != 61 {
		g = gY
		h = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 115
	h = ak
	goto a
cq:
	cW = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cW
	g0 = 79
	if uint32(k) <= uint32(cW) {
		g = g0
		h = T
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if mE != 61 {
		g = g0
		h = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 113
	h = T
	goto a
bW:
	if gZ == 17 {
		goto cq
	}
	g = cU
	h = T
	goto a
bX:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	mC = mB | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(mC)
	g = 10
	h = T
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	g = cU
	h = T
	goto a
bL:
	ac = j + r + (q ^ -1)
	goto E
bN:
	g5 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = g5
	c9 = g5
	da = g3
	goto bV
bO:
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	goto I
bP:
	mM = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(mM)
	*(*int32)(unsafe.Add(a, uint32(al))) = aP
	goto I
bU:
	*(*int32)(unsafe.Add(a, uint32(al))) = br
	mN = bq + 1
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(mN)
	goto I
bQ:
	bq = 1
	c2 = 128
	c3 = g6
	c4 = 31
	goto Y
bR:
	bq = 2
	c2 = 2048
	c3 = 1
	c4 = 15
	goto Y
bS:
	c7 = hc
	br = c5
	c8 = hd
	goto Z
bT:
	c7 = c5
	br = c6
	c8 = hf
	goto Z
bJ:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hk == 45 {
		goto cr
	}
	hC = j + r + (q ^ -1)
	if hk != 61 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 112
	h = hC
	goto a
cr:
	db = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = db
	mU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU)+23)))
	if mV != 1 {
		goto L
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if mW&2|base.B2i32(uint32(k) <= uint32(db)) != 0 {
		goto L
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if mX != 62 {
		goto L
	}
	dc = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dc
	if uint32(k) <= uint32(dc) {
		goto c
	}
	dd = dc
	hl = k
ct:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	switch hm - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(hm) {
		goto cu
	}
	am = n + 8
	ho = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(hp) <= uint32(aQ) {
		goto cv
	}
	hq = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	aR = hq & 255
	if 0 <= hq {
		goto cw
	}
	hr = aR & 224
	if hr == 192 {
		goto cx
	}
	if aR&240 == 224 {
		goto cy
	}
	if aR&248 != 240 {
		goto o
	}
	bs = 3
	de = 65536
	df = ho
	dg = 7
am:
	hs = aQ + 1
	if hp-hs < bs {
		goto o
	}
	ht = int32(*(*int8)(unsafe.Add(a, uint32(hs))))
	if -65 < ht {
		goto o
	}
	hu = aR & dg
	hv = hu << 6
	dh = hv | ht&63
	if hr == 192 {
		goto cz
	}
	hw = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+2)))
	if -65 < hw {
		goto o
	}
	hx = dh << 6
	di = hx | hw&63
	if df != 0 {
		goto cA
	}
	hy = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+3)))
	if -65 < hy {
		goto o
	}
	hz = di << 6
	dj = di
	bt = hz | hy&63
	dk = hz
an:
	if base.B2i32(dj&32736 == 864)|base.B2i32(1114111 < uint32(dk)) != 0 {
		goto o
	}
	if uint32(de) <= uint32(bt) {
		goto cB
	}
o:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
M:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if hA == 0 {
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if m0&-2 == 8232 {
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hB = m1 + hA
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hB
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dl = hB
	dm = m2
cC:
	if uint32(dl) < uint32(dm) {
		dd = dl
		hl = dm
		goto ct
	}
	goto c
L:
	g = 7
	h = j + r + (q ^ -1)
	goto a
cu:
	hn = dd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hn
	dl = hn
	dm = hl
	goto cC
cv:
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	goto M
cw:
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(mY)
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	goto M
cB:
	*(*int32)(unsafe.Add(a, uint32(am))) = bt
	mZ = bs + 1
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(mZ)
	goto M
cx:
	bs = 1
	de = 128
	df = ho
	dg = 31
	goto am
cy:
	bs = 2
	de = 2048
	df = 1
	dg = 15
	goto am
cz:
	dj = hu
	bt = dh
	dk = hv
	goto an
cA:
	dj = dh
	bt = di
	dk = hx
	goto an
cs:
	g = 100
	h = hC
	goto a
cD:
	dV = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dV
	if uint32(dV) < uint32(k) {
		goto cE
	}
cF:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ju = 1
	oV = oU | ju
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oV)
	jv = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 302, jv, ju)
	a = m.M
	e = m.StepsLeft
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oX = oW | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oX)
	l = jv
	goto b
cG:
	if hE != 61 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 123
	h = dA
	goto a
W:
	I = 0
	nf = m.G0
	u = nf - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l0
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(h2) < uint32(h3) {
		goto cI
	}
cJ:
	bG = l0 - 172
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	jn = 1
	oy = ox | jn
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(oy)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, jn)
	a = m.M
	e = m.StepsLeft
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	oA = oz | 4
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(oA)
	D = I
j:
	m.G0 = u + 32
	l = D
	goto b
cK:
	dA = j + r + (q ^ -1)
	if l2 != 1 {
		goto cG
	}
	h1 = dA
	goto W
bI:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch hE - 42 {
	case 0:
		goto cD
	default:
		goto cK
	case 5:
	}
	do = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = do
	if uint32(k) <= uint32(do) {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	dp = base.B2i32(hF == 64)
	hG = 0
	if base.B2i32(dp == hG)&base.B2i32(hF != 35) == hG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = do
ao:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(hI) <= uint32(hH) {
		goto c
	}
	dq = hH
	hJ = hI
cN:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	switch hK - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(hK) {
		goto cO
	}
	an = n + 8
	hM = 0
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(hN) <= uint32(aS) {
		goto cP
	}
	hO = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	aT = hO & 255
	if 0 <= hO {
		goto cQ
	}
	hP = aT & 224
	if hP == 192 {
		goto cR
	}
	if aT&240 == 224 {
		goto cS
	}
	if aT&248 != 240 {
		goto p
	}
	bu = 3
	dr = 65536
	ds = hM
	dt = 7
ap:
	hQ = aS + 1
	if hN-hQ < bu {
		goto p
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(hQ))))
	if -65 < hR {
		goto p
	}
	hS = aT & dt
	hT = hS << 6
	du = hT | hR&63
	if hP == 192 {
		goto cT
	}
	hU = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if -65 < hU {
		goto p
	}
	hV = du << 6
	dv = hV | hU&63
	if ds != 0 {
		goto cU
	}
	hW = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	if -65 < hW {
		goto p
	}
	hX = dv << 6
	dw = dv
	bv = hX | hW&63
	dx = hX
aq:
	if base.B2i32(dw&32736 == 864)|base.B2i32(1114111 < uint32(dx)) != 0 {
		goto p
	}
	if uint32(dr) <= uint32(bv) {
		goto cV
	}
p:
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
N:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if hY == 0 {
		goto c
	}
	nc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if nc&-2 == 8232 {
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hZ = nd + hY
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hZ
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dy = hZ
	dz = ne
cW:
	if uint32(dy) < uint32(dz) {
		dq = dy
		hJ = dz
		goto cN
	}
	goto c
cL:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m5 = m4 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m5)
	goto ao
cM:
	m.StepsLeft = e - 1
	m6 = Fn3327(m, l0, 0, dp, 25397416, 11, 8556395, eD)
	a = m.M
	e = m.StepsLeft
	if m6 != 0 {
		goto cX
	}
cY:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	m9 = m8 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(m9)
	l = 0
	goto b
cX:
	m.StepsLeft = e - 1
	m7 = Fn3327(m, l0, 0, dp, 25397440, 18, 8556378, eC)
	a = m.M
	e = m.StepsLeft
	if m7 != 0 {
		goto ao
	}
	goto cY
cO:
	hL = dq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hL
	dy = hL
	dz = hJ
	goto cW
cP:
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	goto N
cQ:
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(na)
	*(*int32)(unsafe.Add(a, uint32(an))) = aT
	goto N
cV:
	*(*int32)(unsafe.Add(a, uint32(an))) = bv
	nb = bu + 1
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(nb)
	goto N
cR:
	bu = 1
	dr = 128
	ds = hM
	dt = 31
	goto ap
cS:
	bu = 2
	dr = 2048
	ds = 1
	dt = 15
	goto ap
cT:
	dw = hS
	bv = du
	dx = hT
	goto aq
cU:
	dw = du
	bv = dv
	dx = hV
	goto aq
cZ:
	jo = l0 - 172
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	oC = oB | 4
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(oC)
	D = I
	goto j
cI:
	o = l0 + 8
	aU = I
	aV = h2
	dB = h3
c0:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	h4 = base.I32_extend8_s(aW)
	if h4 < 0 {
		goto c1
	}
	switch aW - 91 {
	case 0:
		dN = 1
		dO = aW
		goto O
	case 1:
		goto c2
	case 2:
		goto c3
	default:
	}
	if (base.B2i32(h4 != 47)|aU)&1 != 0 {
		dM = aW
		i2 = aV
		goto ar
	}
	iM = 0
	iN = aV + 1
	if uint32(iN) < uint32(dB) {
		goto c4
	}
	iU = iM
c5:
	dK = l0 - 936
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+764)))
	iV = oc | 1
	*(*uint8)(unsafe.Add(a, uint32(dK)+764)) = uint8(iV)
	iW = iV
	iX = iU
	a0 = dK
c6:
	od = iW | 2
	*(*uint8)(unsafe.Add(a, uint32(a0)+764)) = uint8(od)
	iY = 1
	oe = *(*int32)(unsafe.Add(a, uint32(a0)+752))
	iZ = (oe + iY) & 3
	*(*int32)(unsafe.Add(a, uint32(a0)+752)) = iZ
	dL = a0 + iZ<<5
	i0 = 24
	*(*uint8)(unsafe.Add(a, uint32(dL)+624)) = uint8(i0)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i0)
	of = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	og = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*uint8)(unsafe.Add(a, uint32(dL)+640)) = uint8(iX)
	*(*int64)(unsafe.Add(a, uint32(dL)+628)) = base.I64_extend_i32_u(h1) | base.I64_extend_i32_u(of+(oh-og))<<32
	D = iY
	goto j
P:
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(jl) < uint32(jm) {
		aU = dU
		aV = jl
		dB = jm
		goto c0
	}
	goto cJ
c1:
	h5 = 0
	ng = m.G0
	J = ng - 16
	m.G0 = J
	s = *(*int32)(unsafe.Add(a, uint32(u+28)))
	m.StepsLeft = e - 1
	nh = Fn3310(m, s+4, aW, J+8)
	a = m.M
	e = m.StepsLeft
	if nh == h5 {
		ao = h5
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aX&-2 == 8232 {
		goto c7
	}
	h7 = s + 8
	h8 = aX - 1114112
	if uint32(h8) <= 4293918719 {
		goto c8
	}
	nj = int32(uint32(aX)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(J)+14)) = uint16(nj)
	h9 = aX&1023 | -9216
	ia = J + 12
c9:
	*(*uint16)(unsafe.Add(a, uint32(ia))) = uint16(h9)
	ib = *(*int32)(unsafe.Add(a, uint32(s)+16))
	nk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ib == nk {
		goto da
	}
	ic = ib
db:
	bw = 1
	nn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	no = int32(*(*uint16)(unsafe.Add(a, uint32(J)+14)))
	*(*uint16)(unsafe.Add(a, uint32(nn+ic<<(uint(bw)%32)))) = uint16(no)
	np = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dC = np + bw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dC
	if uint32(h8) < 4293918720 {
		ao = bw
		goto v
	}
	nq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if nq == dC {
		goto dc
	}
	id = dC
dd:
	nt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ie = 1
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(J)+12)))
	*(*uint16)(unsafe.Add(a, uint32(nt+id<<(uint(ie)%32)))) = uint16(nu)
	nv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = nv + ie
	ao = bw
v:
	m.G0 = J + 16
	if ao != 0 {
		dU = aU
		goto P
	}
	ig = l0 - 172
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	nx = nw | 4
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(nx)
	D = I
	goto j
c7:
	ni = *(*int32)(unsafe.Add(a, uint32(s)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+104)) = ni - 3
	h6 = 0
	m.StepsLeft = e - 1
	Fn2644(m, s, 303, h6)
	a = m.M
	e = m.StepsLeft
	ao = h6
	goto v
c8:
	h9 = aX
	ia = J + 14
	goto c9
da:
	m.StepsLeft = e - 1
	nl = Fn2167(m, h7, 1)
	a = m.M
	e = m.StepsLeft
	if nl != 0 {
		nm = *(*int32)(unsafe.Add(a, uint32(s)+16))
		ic = nm
		goto db
	}
	ao = 0
	goto v
dc:
	m.StepsLeft = e - 1
	nr = Fn2167(m, h7, 1)
	a = m.M
	e = m.StepsLeft
	if nr != 0 {
		ns = *(*int32)(unsafe.Add(a, uint32(s)+16))
		id = ns
		goto dd
	}
	ao = 0
	goto v
O:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	om = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i4 == om {
		goto de
	}
	jj = i4
df:
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jk = 1
	*(*uint16)(unsafe.Add(a, uint32(ov+jj<<(uint(jk)%32)))) = uint16(dO)
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ow + jk
	dU = dN
	goto P
ar:
	switch dM - 10 {
	case 0, 3:
		goto dg
	default:
		dN = aU
		dO = dM
		goto O
	}
c3:
	dN = 0
	dO = 93
	goto O
dh:
	i1 = l0 - 172
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	oj = oi | 4
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(oj)
	D = I
	goto j
c2:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ih == ny {
		goto di
	}
	iw = ih
dj:
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ix = 1
	nI = 92
	*(*uint16)(unsafe.Add(a, uint32(nH+iw<<(uint(ix)%32)))) = uint16(nI)
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = nJ + ix
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(nK) <= uint32(bz) {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bz + 1
	iz = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	iA = iz & 255
	if 0 <= iz {
		dM = iA
		i2 = bz
		goto ar
	}
	iB = 0
	nP = m.G0
	K = nP - 16
	m.G0 = K
	t = *(*int32)(unsafe.Add(a, uint32(u+28)))
	m.StepsLeft = e - 1
	nQ = Fn3310(m, t+4, iA, K+8)
	a = m.M
	e = m.StepsLeft
	if nQ == iB {
		aq = iB
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aZ&-2 == 8232 {
		goto dl
	}
	iD = t + 8
	iE = aZ - 1114112
	if uint32(iE) <= 4293918719 {
		goto dm
	}
	nS = int32(uint32(aZ)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(nS)
	iF = aZ&1023 | -9216
	iG = K + 12
dn:
	*(*uint16)(unsafe.Add(a, uint32(iG))) = uint16(iF)
	iH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if iH == nT {
		goto do
	}
	iI = iH
dp:
	bB = 1
	nW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(K)+14)))
	*(*uint16)(unsafe.Add(a, uint32(nW+iI<<(uint(bB)%32)))) = uint16(nX)
	nY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dI = nY + bB
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dI
	if uint32(iE) < 4293918720 {
		aq = bB
		goto w
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if nZ == dI {
		goto dq
	}
	iJ = dI
dr:
	n2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	iK = 1
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+12)))
	*(*uint16)(unsafe.Add(a, uint32(n2+iJ<<(uint(iK)%32)))) = uint16(n3)
	n4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n4 + iK
	aq = bB
w:
	m.G0 = K + 16
	if aq != 0 {
		dU = aU
		goto P
	}
	iL = l0 - 172
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	n6 = n5 | 4
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(n6)
	D = I
	goto j
di:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aY == l0+24 {
		goto ds
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bx == 0 {
		goto dt
	}
	if 536870911 < uint32(bx) {
		goto du
	}
	by = 1
	ii = bx << 2
	ap = bx<<(uint(by)%32) | base.B2i32(uint32(by) < uint32(by<<(uint(0-base.I32_clz(ii-by))%32)-ii))
as:
	if l0+24 == aY {
		goto dv
	}
	ip = 1
	iq = ap << (uint(ip) % 32)
	m.StepsLeft = e - 1
	ir = Fn1064(m, aY, iq)
	a = m.M
	e = m.StepsLeft
	if ir != 0 {
		iu = ir
		goto at
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if dH&1 == 0 {
		goto dw
	}
	is = dH & -2
	nF = *(*int32)(unsafe.Add(a, uint32(is)+112))
	m.StepsLeft = e - 1
	it = Fn5610(m, nF, 2, iq, aY, is)
	a = m.M
	e = m.StepsLeft
	if it != 0 {
		iu = it
		goto at
	}
	aa = 0
q:
	if aa == 0 {
		goto dh
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iw = nG
	goto dj
du:
	dD = *(*int32)(unsafe.Add(a, uint32(o)))
	if dD&1 != 0 {
		goto dx
	}
	nz = 1
	*(*uint8)(unsafe.Add(a, uint32(dD)+74)) = uint8(nz)
	aa = 0
	goto q
ds:
	ap = 64
	goto as
dt:
	ap = 1
	goto as
dx:
	m.StepsLeft = e - 1
	Fn6732(m, dD&-2)
	a = m.M
	e = m.StepsLeft
	aa = 0
	goto q
au:
	aa = iv
	goto q
dv:
	ij = ap << 1
	m.StepsLeft = e - 1
	ik = Fn1061(m, ij)
	a = m.M
	e = m.StepsLeft
	if ik == 0 {
		goto dy
	}
	in = aY
	dG = ik
dz:
	nD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	io = nD << 1
	if io != 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dG
	aa = 1
	goto q
dy:
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if dE&1 == 0 {
		goto dC
	}
	il = dE & -2
	nB = *(*int32)(unsafe.Add(a, uint32(il)+112))
	dF = 0
	m.StepsLeft = e - 1
	im = Fn5610(m, nB, dF, ij, dF, il)
	a = m.M
	e = m.StepsLeft
	if im == dF {
		iv = 0
		goto au
	}
	nC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	in = nC
	dG = im
	goto dz
dC:
	nA = 1
	*(*uint8)(unsafe.Add(a, uint32(dE)+73)) = uint8(nA)
	aa = 0
	goto q
dA:
	base.MemoryCopy(m, dG, in, io)
	goto dB
at:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = iu
	iv = ip
	goto au
dw:
	nE = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+73)) = uint8(nE)
	aa = 0
	goto q
dk:
	bA = l0 - 172
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	iy = 1
	nM = nL | iy
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(nM)
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, iy)
	a = m.M
	e = m.StepsLeft
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	nO = nN | 4
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(nO)
	D = I
	goto j
dl:
	nR = *(*int32)(unsafe.Add(a, uint32(t)+104))
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = nR - 3
	iC = 0
	m.StepsLeft = e - 1
	Fn2644(m, t, 303, iC)
	a = m.M
	e = m.StepsLeft
	aq = iC
	goto w
dm:
	iF = aZ
	iG = K + 14
	goto dn
do:
	m.StepsLeft = e - 1
	nU = Fn2167(m, iD, 1)
	a = m.M
	e = m.StepsLeft
	if nU != 0 {
		nV = *(*int32)(unsafe.Add(a, uint32(t)+16))
		iI = nV
		goto dp
	}
	aq = 0
	goto w
dq:
	m.StepsLeft = e - 1
	n0 = Fn2167(m, iD, 1)
	a = m.M
	e = m.StepsLeft
	if n0 != 0 {
		n1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
		iJ = n1
		goto dr
	}
	aq = 0
	goto w
c4:
	ar = iN
	as = iM
dD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = 1
	dJ = ar + U
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dJ
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch bC - 100 {
	case 0:
		C = 64
		V = U
		goto l
	default:
	case 3:
		goto dE
	case 5:
		goto dF
	case 9:
		goto dG
	case 15:
		goto dH
	case 17:
		goto dI
	case 18:
		goto dJ
	case 21:
		goto dK
	}
	if uint32((bC&223-65)&255) < 26 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ar
	iQ = l0 - 936
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+764)))
	iW = n9
	iX = as
	a0 = iQ
	goto c6
dL:
	iU = iT
	goto c5
dM:
	iT = as | C
	if dJ != dB {
		ar = dJ
		as = iT
		goto dD
	}
	goto dL
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ar
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(iR)
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, u, 1)
	a = m.M
	e = m.StepsLeft
	iS = l0 - 172
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	ob = oa | 4
	*(*uint8)(unsafe.Add(a, uint32(iS))) = uint8(ob)
	D = iR
	goto j
l:
	if as&C != 0 {
		goto av
	}
	bD = 0
	if base.B2i32(base.B2i32(V == bD)&int32(uint32(as)>>4) == bD)&(base.B2i32(C&16 == bD)|base.B2i32(bD <= base.I32_extend8_s(as))) != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ar
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+27)) = uint8(iO)
	*(*uint8)(unsafe.Add(a, uint32(u)+26)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = u + 26
	m.StepsLeft = e - 1
	Fn11114(m, l0, 22, u+16, 1)
	a = m.M
	e = m.StepsLeft
	iP = l0 - 172
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	n8 = n7 | 4
	*(*uint8)(unsafe.Add(a, uint32(iP))) = uint8(n8)
	D = iO
	goto j
dE:
	C = 2
	V = U
	goto l
dK:
	C = 8
	V = U
	goto l
dJ:
	C = 128
	V = 0
	goto l
dI:
	C = 16
	V = U
	goto l
dH:
	C = 32
	V = U
	goto l
dG:
	C = 4
	V = U
	goto l
dF:
	C = 1
	V = U
	goto l
dg:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i2
	m.StepsLeft = e - 1
	Fn11114(m, l0, 303, 0, 1)
	a = m.M
	e = m.StepsLeft
	i3 = l0 - 172
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	ol = ok | 4
	*(*uint8)(unsafe.Add(a, uint32(i3))) = uint8(ol)
	D = I
	goto j
de:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a1 == l0+24 {
		goto dN
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bE == 0 {
		goto dO
	}
	if 536870911 < uint32(bE) {
		goto dP
	}
	bF = 1
	i5 = bE << 2
	at = bE<<(uint(bF)%32) | base.B2i32(uint32(bF) < uint32(bF<<(uint(0-base.I32_clz(i5-bF))%32)-i5))
aw:
	if l0+24 == a1 {
		goto dQ
	}
	jc = 1
	jd = at << (uint(jc) % 32)
	m.StepsLeft = e - 1
	je = Fn1064(m, a1, jd)
	a = m.M
	e = m.StepsLeft
	if je != 0 {
		jh = je
		goto ax
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if dT&1 == 0 {
		goto dR
	}
	jf = dT & -2
	ot = *(*int32)(unsafe.Add(a, uint32(jf)+112))
	m.StepsLeft = e - 1
	jg = Fn5610(m, ot, 2, jd, a1, jf)
	a = m.M
	e = m.StepsLeft
	if jg != 0 {
		jh = jg
		goto ax
	}
	ab = 0
r:
	if ab == 0 {
		goto cZ
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jj = ou
	goto df
dP:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if dP&1 != 0 {
		goto dS
	}
	on = 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+74)) = uint8(on)
	ab = 0
	goto r
dN:
	at = 64
	goto aw
dO:
	at = 1
	goto aw
dS:
	m.StepsLeft = e - 1
	Fn6732(m, dP&-2)
	a = m.M
	e = m.StepsLeft
	ab = 0
	goto r
ay:
	ab = ji
	goto r
dQ:
	i6 = at << 1
	m.StepsLeft = e - 1
	i7 = Fn1061(m, i6)
	a = m.M
	e = m.StepsLeft
	if i7 == 0 {
		goto dT
	}
	ja = a1
	dS = i7
dU:
	or = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jb = or << 1
	if jb != 0 {
		goto dV
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dS
	ab = 1
	goto r
dT:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if dQ&1 == 0 {
		goto dX
	}
	i8 = dQ & -2
	op = *(*int32)(unsafe.Add(a, uint32(i8)+112))
	dR = 0
	m.StepsLeft = e - 1
	i9 = Fn5610(m, op, dR, i6, dR, i8)
	a = m.M
	e = m.StepsLeft
	if i9 == dR {
		ji = 0
		goto ay
	}
	oq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = oq
	dS = i9
	goto dU
dX:
	oo = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ)+73)) = uint8(oo)
	ab = 0
	goto r
dV:
	base.MemoryCopy(m, dS, ja, jb)
	goto dW
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = jh
	ji = jc
	goto ay
dR:
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(dT)+73)) = uint8(os)
	ab = 0
	goto r
cH:
	g = 102
	h = dA
	goto a
cE:
	oD = *(*int32)(unsafe.Add(a, uint32(f)+760))
	bH = dV
	jp = k
dY:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	dW = bH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dW
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if au == 42 {
		goto dZ
	}
	jq = base.I32_extend8_s(au)
	if base.B2i32(au != 64)&base.B2i32(au != 35) == 0 {
		goto d0
	}
	if 0 <= jq {
		goto d1
	}
	m.StepsLeft = e - 1
	oO = Fn3311(m, p, au, n+8)
	a = m.M
	e = m.StepsLeft
	if oO == 0 {
		oP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
		oQ = oP | 4
		*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oQ)
		l = 0
		goto b
	}
x:
	js = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(js) < uint32(jt) {
		bH = js
		jp = jt
		goto dY
	}
	goto cF
d2:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bH + 2
	oR = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if oD == oR {
		goto c
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oT = oS & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oT)
	goto c
dZ:
	if uint32(jp) <= uint32(dW) {
		goto x
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if oE == 47 {
		goto d2
	}
	goto x
d0:
	jr = base.B2i32(jq == 64)
	m.StepsLeft = e - 1
	oF = Fn3327(m, l0, 1, jr, 25397416, 11, 8556395, eD)
	a = m.M
	e = m.StepsLeft
	if oF != 0 {
		goto d3
	}
d4:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oI = oH | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oI)
	l = 0
	goto b
d3:
	m.StepsLeft = e - 1
	oG = Fn3327(m, l0, 1, jr, 25397440, 18, 8556378, eC)
	a = m.M
	e = m.StepsLeft
	if oG != 0 {
		goto x
	}
	goto d4
d1:
	switch au - 10 {
	case 0:
	default:
		goto x
	case 3:
		goto d5
	}
d6:
	m.StepsLeft = e - 1
	oL = Fn11132(m, p, 940)
	a = m.M
	e = m.StepsLeft
	if oL != 0 {
		goto x
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	oN = oM | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(oN)
	l = 0
	goto b
d5:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+100))
	oJ = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if uint32(oJ) <= uint32(dX) {
		goto az
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if oK != 10 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p)+100)) = dX + 1
az:
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 122
	h = av
	goto a
a2:
	if jC == 19 {
		goto d7
	}
	g = jB
	h = av
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 92
	h = L
	goto a
a0:
	d0 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d0
	jF = 97
	if uint32(k) <= uint32(d0) {
		g = jF
		h = L
		goto a
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	switch pc - 61 {
	case 0:
	case 1:
		goto d8
	default:
		g = jF
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 120
	h = L
	goto a
d8:
	d1 = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d1
	jG = 98
	if uint32(k) <= uint32(d1) {
		g = jG
		h = L
		goto a
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if pd != 61 {
		g = jG
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	g = 121
	h = L
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 2
	g = 90
	h = ac
	goto a
aV:
	d2 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d2
	jI = 96
	if uint32(k) <= uint32(d2) {
		g = jI
		h = ac
		goto a
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if pf != 61 {
		g = jI
		h = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 3
	g = 119
	h = ac
	goto a
R:
	m.StepsLeft = e - 1
	q0 = Fn11138(m, l0, 48, aw, k6-1, l1, 172, 936)
	a = m.M
	e = m.StepsLeft
	l = q0
	goto b
aQ:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pr = pq | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pr)
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k6 = ps
	goto R
A:
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k2 = n + 4
	k3 = n + 8
	m.StepsLeft = e - 1
	qN = Fn1775(m, be, qM, bS, 1, k2, k3)
	a = m.M
	e = m.StepsLeft
	if qN != 0 {
		goto d9
	}
	qO = *(*int32)(unsafe.Add(a, uint32(k2)))
	m.StepsLeft = e - 1
	qP = Fn1776(m, be, qO, k3)
	a = m.M
	e = m.StepsLeft
	bT = qP
ea:
	if bT == 0 {
		goto eb
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qV = qU | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qV)
	qW = *(*int32)(unsafe.Add(a, uint32(f)+752))
	k4 = (qW + 1) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = k4
	q1 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	bU = f + k4<<5
	k5 = 19
	*(*uint8)(unsafe.Add(a, uint32(bU)+624)) = uint8(k5)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k5)
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bU)+648)) = 0
	*(*float64)(unsafe.Add(a, uint32(bU)+640)) = q1
	*(*int64)(unsafe.Add(a, uint32(bU)+628)) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(qX+(qZ-qY))<<32
	l = bT
	goto b
y:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qL = qK | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qL)
	bS = bd
	be = z
	goto A
aA:
	bd = 2
	goto y
B:
	if ax == -1 {
		bS = ay
		be = az
		goto A
	}
	if ax == 110 {
		goto ec
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ki = qe - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ki
	kj = ki
	eh = ax
	ei = 0
ed:
	if uint32(eh) <= 127 {
		goto ee
	}
	aA = n + 8
	kl = 0
	ba = *(*int32)(unsafe.Add(a, uint32(B)+12))
	km = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(km) <= uint32(ba) {
		goto ef
	}
	kn = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	bb = kn & 255
	if 0 <= kn {
		goto eg
	}
	ko = bb & 224
	if ko == 192 {
		goto eh
	}
	if bb&240 == 224 {
		goto ei
	}
	if bb&248 != 240 {
		goto s
	}
	bN = 3
	ej = 65536
	ek = kl
	el = 7
aB:
	kp = ba + 1
	if km-kp < bN {
		goto s
	}
	kq = int32(*(*int8)(unsafe.Add(a, uint32(kp))))
	if -65 < kq {
		goto s
	}
	kr = bb & el
	ks = kr << 6
	em = ks | kq&63
	if ko == 192 {
		goto ej
	}
	kt = int32(*(*int8)(unsafe.Add(a, uint32(ba)+2)))
	if -65 < kt {
		goto s
	}
	ku = em << 6
	en = ku | kt&63
	if ek != 0 {
		goto ek
	}
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ba)+3)))
	if -65 < kv {
		goto s
	}
	kw = en << 6
	eo = en
	bO = kw | kv&63
	ep = kw
aC:
	if base.B2i32(eo&32736 == 864)|base.B2i32(1114111 < uint32(ep)) != 0 {
		goto s
	}
	if uint32(ej) <= uint32(bO) {
		goto el
	}
s:
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
Q:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if qk != 0 {
		goto em
	}
en:
	if ei == 0 {
		bS = ay
		be = az
		goto A
	}
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	es = qq
aD:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kB = es + kz + (aw + kA ^ -1)
	if kB != 0 {
		goto eo
	}
ep:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qF = qE | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qF)
	kY = 1
	qG = *(*int32)(unsafe.Add(a, uint32(f)+752))
	kZ = (qG + kY) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = kZ
	k0 = f + kZ<<5
	k1 = 21
	*(*uint8)(unsafe.Add(a, uint32(k0)+624)) = uint8(k1)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k1)
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(k0)+628)) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(qH+(qI-qJ))<<32
	l = kY
	goto b
aR:
	if uint32(k) <= uint32(z) {
		goto eq
	}
	ee = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ee
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if p4&254 == 48 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
es:
	kb = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 244, kb, 1)
	a = m.M
	e = m.StepsLeft
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p6 = p5 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p6)
	l = kb
	goto b
aS:
	if uint32(k) <= uint32(z) {
		goto et
	}
	ea = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ea
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if pU&248 == 48 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
ev:
	j4 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 249, j4, 1)
	a = m.M
	e = m.StepsLeft
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pW = pV | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pW)
	l = j4
	goto b
aT:
	if uint32(k) <= uint32(z) {
		goto ew
	}
	d3 = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d3
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if uint32((jN-48)&255) < 10 {
		goto aE
	}
	switch jN - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
ex:
	jO = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 248, jO, 1)
	a = m.M
	e = m.StepsLeft
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pw = pv | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pw)
	l = jO
	goto b
aE:
	d4 = 16
	if uint32(k) <= uint32(d3) {
		bd = d4
		goto y
	}
	a3 = d3
ey:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if uint32((d5-48)&255) <= 9 {
		goto ez
	}
	switch d5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		a5 = a4
		goto C
	default:
	case 30:
		goto eA
	}
	ax = d5
	ay = d4
	az = z
	goto B
ew:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pu = pt | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pu)
	goto ex
eB:
	bd = d4
	goto y
C:
	if uint32(a5) < uint32(k) {
		a3 = a5
		goto ey
	}
	goto eB
ez:
	a5 = a4
	goto C
eA:
	if uint32(k) <= uint32(a4) {
		goto eC
	}
	bJ = a3 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bJ
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if uint32((jP-48)&255) < 10 {
		a5 = bJ
		goto C
	}
	switch jP - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		a5 = bJ
		goto C
	default:
	case 30:
		goto eD
	}
	d6 = a4
	d7 = 250
aF:
	jQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d6 - jQ
	jR = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, d7, jR, jQ)
	a = m.M
	e = m.StepsLeft
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pB = pA | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pB)
	l = jR
	goto b
eC:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	py = px | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(py)
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d6 = pz
	d7 = 250
	goto aF
eD:
	d6 = bJ
	d7 = 251
	goto aF
aG:
	if jY&1 == 0 {
		goto eE
	}
	m.StepsLeft = e - 1
	pR = Fn11138(m, l0, d9, aw, jV, l1, 172, 936)
	a = m.M
	e = m.StepsLeft
	l = pR
	goto b
aU:
	jS = 0
	pC = m.G0
	ad = pC - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = jS
	pD = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+8)) = uint8(pD)
	m.StepsLeft = e - 1
	pE = Fn2739(m, l0, ad+4, 208, ad+12)
	a = m.M
	e = m.StepsLeft
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if 3 <= uint32(pF) {
		goto eF
	}
	m.G0 = ad + 16
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	if pE == 0 {
		goto eG
	}
	pH = jT&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pH)
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	jV = jU - 1
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	jW = 0
	bK = jU
	jX = bI
eH:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	jY = base.B2i32(55 < uint32(jX)) | jW
	if uint32(pI) <= uint32(bK) {
		goto eI
	}
	d8 = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if uint32((bL-48)&255) < 10 {
		jW = jY
		bK = d8
		jX = bL
		goto eH
	}
	jZ = d8 - 1
	j0 = bL - 95
	if j0 != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = jZ
	j1 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 237, j1, 1)
	a = m.M
	e = m.StepsLeft
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pM = pL | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pM)
	l = j1
	goto b
eF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	pG = jT | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pG)
	l = jS
	goto b
eI:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pK = pJ | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pK)
	d9 = -1
	goto aG
eK:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = jZ
	j2 = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 698, j2, 1)
	a = m.M
	e = m.StepsLeft
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pO = pN | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pO)
	l = j2
	goto b
eJ:
	if j0 == 15 {
		goto eK
	}
	d9 = bL
	goto aG
eE:
	ax = d9
	ay = 8
	az = jV
	goto B
eu:
	eb = 8
	if uint32(k) <= uint32(ea) {
		bd = eb
		goto y
	}
	a6 = ea
eL:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a7
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ec&248 == 48 {
		goto eM
	}
	if ec != 95 {
		ax = ec
		ay = eb
		az = z
		goto B
	}
	if uint32(k) <= uint32(a7) {
		goto eN
	}
	j5 = a6 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j5
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if j6&248 == 48 {
		ed = j5
		goto aH
	}
	if j6 == 95 {
		j8 = a7
		j9 = 251
		goto eO
	}
	j7 = a7
eP:
	j8 = j7 - 1
	j9 = 250
eO:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j8
	ka = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, j9, ka, 1)
	a = m.M
	e = m.StepsLeft
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p1 = p0 | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p1)
	l = ka
	goto b
et:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pT = pS | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pT)
	goto ev
eQ:
	bd = eb
	goto y
aH:
	if uint32(ed) < uint32(k) {
		a6 = ed
		goto eL
	}
	goto eQ
eM:
	ed = a7
	goto aH
eN:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	pY = pX | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	j7 = pZ
	goto eP
er:
	if uint32(k) <= uint32(ee) {
		goto aA
	}
	a8 = ee
eR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a9
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ef&254 == 48 {
		goto eS
	}
	if ef != 95 {
		goto eT
	}
	if uint32(k) <= uint32(a9) {
		goto eU
	}
	kc = a8 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kc
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	if kd&254 == 48 {
		eg = kc
		goto aI
	}
	if kd == 95 {
		kf = a9
		kg = 251
		goto eV
	}
	ke = a9
eW:
	kf = ke - 1
	kg = 250
eV:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = kf
	kh = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, kg, kh, 1)
	a = m.M
	e = m.StepsLeft
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qb = qa | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qb)
	l = kh
	goto b
eq:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p3 = p2 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p3)
	goto es
aI:
	if uint32(eg) < uint32(k) {
		a8 = eg
		goto eR
	}
	goto aA
eS:
	eg = a9
	goto aI
eT:
	ax = ef
	ay = 2
	az = z
	goto B
eU:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	p8 = p7 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(p8)
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ke = p9
	goto eW
ec:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(qc) <= uint32(bM) {
		es = bM
		goto aD
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	kj = bM
	eh = qd
	ei = 1
	goto ed
eX:
	if ei == 0 {
		bS = ay
		be = az
		goto A
	}
	es = kj
	goto aD
ee:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[199]))))
	if qf != 1 {
		goto eX
	}
	kk = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, kk, 1)
	a = m.M
	e = m.StepsLeft
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qh = qg | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qh)
	l = kk
	goto b
ef:
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	goto Q
eg:
	qi = 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(qi)
	*(*int32)(unsafe.Add(a, uint32(aA))) = bb
	goto Q
el:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bO
	qj = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(qj)
	goto Q
eh:
	bN = 1
	ej = 128
	ek = kl
	el = 31
	goto aB
ei:
	bN = 2
	ej = 2048
	ek = 1
	el = 15
	goto aB
ej:
	eo = kr
	bO = em
	ep = ks
	goto aC
ek:
	eo = em
	bO = en
	ep = ku
	goto aC
eY:
	kx = 0
	m.StepsLeft = e - 1
	Fn11114(m, l0, 225, kx, 1)
	a = m.M
	e = m.StepsLeft
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qs = qr | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qs)
	l = kx
	goto b
em:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 65536 <= uint32(aB) {
		goto eZ
	}
	if uint32(aB) <= 127 {
		goto e0
	}
	eq = 6
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(eq)%32)))+uint32(_consts[195]))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(aB&63|qn<<(uint(eq)%32))+uint32(_consts[196]))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo*eq)+uint32(_consts[197]))))
	er = int32(uint32(qp&2) >> 1)
aJ:
	if er&1 != 0 {
		goto eY
	}
	goto en
eZ:
	m.StepsLeft = e - 1
	ql = Fn5146(m, aB)
	a = m.M
	e = m.StepsLeft
	er = ql
	goto aJ
e0:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[199]))))
	er = qm
	goto aJ
eo:
	A = l0 + 8
	kC = kB
	et = kA + (aw - kz)
	bP = ky
e1:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if kD != 95 {
		goto e2
	}
	kV = bP
e3:
	kW = 1
	kX = kC - kW
	if kX != 0 {
		kC = kX
		et = et + kW
		bP = kV
		goto e1
	}
	goto ep
e2:
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if qt == bP {
		goto e4
	}
	kS = bP
e5:
	qC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kT = 1
	*(*uint16)(unsafe.Add(a, uint32(qC+kS<<(uint(kT)%32)))) = uint16(kD)
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kU = qD + kT
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kU
	kV = kU
	goto e3
e4:
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bc == l0+24 {
		goto e6
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bQ == 0 {
		goto e7
	}
	if 536870911 < uint32(bQ) {
		goto e8
	}
	bR = 1
	kE = bQ << 2
	aC = bQ<<(uint(bR)%32) | base.B2i32(uint32(bR) < uint32(bR<<(uint(0-base.I32_clz(kE-bR))%32)-kE))
aK:
	if l0+24 == bc {
		goto e9
	}
	kL = 1
	kM = aC << (uint(kL) % 32)
	m.StepsLeft = e - 1
	kN = Fn1064(m, bc, kM)
	a = m.M
	e = m.StepsLeft
	if kN != 0 {
		kQ = kN
		goto aL
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if ey&1 == 0 {
		goto fa
	}
	kO = ey & -2
	qA = *(*int32)(unsafe.Add(a, uint32(kO)+112))
	m.StepsLeft = e - 1
	kP = Fn5610(m, qA, 2, kM, bc, kO)
	a = m.M
	e = m.StepsLeft
	if kP != 0 {
		kQ = kP
		goto aL
	}
	ae = 0
t:
	if ae == 0 {
		goto fb
	}
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kS = qB
	goto e5
e8:
	eu = *(*int32)(unsafe.Add(a, uint32(A)))
	if eu&1 != 0 {
		goto fc
	}
	qu = 1
	*(*uint8)(unsafe.Add(a, uint32(eu)+74)) = uint8(qu)
	ae = 0
	goto t
e6:
	aC = 64
	goto aK
e7:
	aC = 1
	goto aK
fc:
	m.StepsLeft = e - 1
	Fn6732(m, eu&-2)
	a = m.M
	e = m.StepsLeft
	ae = 0
	goto t
aM:
	ae = kR
	goto t
e9:
	kF = aC << 1
	m.StepsLeft = e - 1
	kG = Fn1061(m, kF)
	a = m.M
	e = m.StepsLeft
	if kG == 0 {
		goto fd
	}
	kJ = bc
	ex = kG
fe:
	qy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kK = qy << 1
	if kK != 0 {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ex
	ae = 1
	goto t
fd:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if ev&1 == 0 {
		goto fh
	}
	kH = ev & -2
	qw = *(*int32)(unsafe.Add(a, uint32(kH)+112))
	ew = 0
	m.StepsLeft = e - 1
	kI = Fn5610(m, qw, ew, kF, ew, kH)
	a = m.M
	e = m.StepsLeft
	if kI == ew {
		kR = 0
		goto aM
	}
	qx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kJ = qx
	ex = kI
	goto fe
fh:
	qv = 1
	*(*uint8)(unsafe.Add(a, uint32(ev)+73)) = uint8(qv)
	ae = 0
	goto t
ff:
	base.MemoryCopy(m, ex, kJ, kK)
	goto fg
aL:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = kQ
	kR = kL
	goto aM
fa:
	qz = 1
	*(*uint8)(unsafe.Add(a, uint32(ey)+73)) = uint8(qz)
	ae = 0
	goto t
fb:
	l = 0
	goto b
d9:
	bT = 1
	goto ea
eb:
	qQ = *(*int32)(unsafe.Add(a, uint32(p)))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ)+73)) = uint8(qR)
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	qT = qS | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(qT)
	l = bT
	goto b
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, hG, c, hH, hI, hJ, hK, hL, dD, hM, dE, dF, D, hN, dG, dH int32
	var dI, dJ, dK, hO, dL, dM, bD, hP, dN, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, v, hZ, h0, h1, h2, e, p, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, dO, dP, dQ, id, ie, ig, ih, dR, bE, y, ii, ij, dS int32
	var dT, dU, ik, dV, il, im, in, io, ip, iq, ir, z, bF, is, it, bG int32
	var bH, dW, iu, dX, dY, iv, iw, ix, iy, iz, iA, dZ, d0, bI, ay, az int32
	var d1, aA, d2, d3, d4, d5, aB, iB, bJ, d6, d7, d8, iC, iD, iE, iF int32
	var iG, iH, d9, iI, iJ, iK, iL, iM, iN, E, ea, iO, iP, iQ, eb, iR int32
	var iS, ec, ed, ee, iT, iU, iV, iW, ef, eg, eh, al, ei, ej, iX, ek int32
	var am, iY, bK, aC, iZ, el, i0, i1, i2, em, i3, i4, i5, en, bL, i6 int32
	var eo, i7, i8, ep, i9, ja, eq, er, es, bM, et, r, bN, jb, jc, jd int32
	var je, jf, jg, bO, jh, bP, aa, ji, aD, jj, eu, bQ, bR, jk, jl, bS int32
	var ev, ew, bT, jm, jn, bU, ex, bV, jo, jp, ey, jq, jr, ez, js, jt int32
	var V, ju, jv, eA, eB, jw, eC, bW, eD, jx, jy, F, eE, G, aE, jz int32
	var jA, aF, bX, bY, bZ, jB, jC, b0, an, eF, b1, jD, aG, jE, jF, aH int32
	var b2, b3, b4, jG, jH, b5, b6, aI, eG, jI, eH, jJ, aJ, eI, eJ, b7 int32
	var b8, eK, eL, eM, b9, ao, eN, ab, ca, eO, jK, jL, eP, jM, jN, cb int32
	var eQ, eR, eS, cc, eT, eU, jO, eV, eW, aK, eX, jP, jQ, jR, ap, eY int32
	var jS, aL, jT, jU, aM, cd, ce, cf, jV, jW, cg, aN, eZ, e0, aq, e1 int32
	var W, aO, ac, ad, e2, aP, e3, jX, e4, jY, e5, ch, jZ, j0, ci, cj int32
	var e6, ck, e7, e8, j1, e9, j2, fa, fb, fc, fd, j3, j4, fe, ff, ae int32
	var cl, cm, j5, j6, X, aQ, aR, j7, j8, j9, fg, ka, fh, aS, fi, fj int32
	var fk, fl, kb, fm, kc, H, cn, kd, co, fn, aT, cp, fo, ke, fp, ar int32
	var fq, fr, kf, kg, fs, cq, ft, kh, cr, fu, ki, fv, kj, kk, kl, km int32
	var fw, cs, fx, fy, fz, ct, fA, aU, aV, fB, kn, ko, kp, kq, kr, fC int32
	var fD, aW, aX, fE, ks, kt, ku, kv, kw, fF, cu, cv, aY, kx, ky, kz int32
	var kA, kB, Y, fG, I, aZ, kC, kD, a0, cw, cx, cy, kE, kF, cz, as int32
	var fH, cA, kG, a1, kH, kI, a2, cB, cC, cD, kJ, kK, cE, cF, cG, fI int32
	var fJ, J, kL, kM, fK, j, at, kN, kO, kP, kQ, fL, af, cH, fM, kR int32
	var cI, cJ, fN, K, ag, a3, fO, kS, kT, kU, cK, kV, kW, cL, fP, fQ int32
	var cM, kX, L, kY, kZ, fR, cN, k0, k1, fS, fT, k2, fU, fV, cO, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, fW, lc, ld, le, lf, lg, lh, cP int32
	var a4, fX, li, lj, fY, fZ, lk, ll, lm, ln, f0, lo, N, cQ, lp, lq int32
	var a5, lr, ls, O, cR, lt, lu, P, cS, lv, lw, a6, lx, f1, ly, a7 int32
	var lz, lA, a8, lB, lC, a9, lD, lE, ba, lF, lG, bb, lH, cT, f2, au int32
	var f3, f4, s, t, f5, lI, bc, bd, f6, lJ, lK, lL, cU, lM, cV, lN int32
	var be, cW, f7, lO, f8, cX, cY, lP, lQ, cZ, f9, ga, c0, lR, lS, c1 int32
	var gb, c2, lT, lU, gc, lV, c3, c4, gd, lW, c5, c6, ge, Q, f, bf int32
	var bg, u, q, av, d, w, h, x, aw, A, c7, bh, ah, bi, bj, bk int32
	var bl, lX, lY, gf, c8, B, lZ, g, c9, l7, da, l8, db, l9, ma, dc int32
	var mb, gg, gh, dd, gi, gj, mc, bm, gk, gl, i, gm, R, gn, de, gp int32
	var bn, gq, md, gr, me, gs, gt, gu, gv, gw, gx, mf, gy, gz, df, mg int32
	var mh, mi, mj, l, gA, mk, ml, mm, mn, mo, mp, mq, mr, ms, dg, mt int32
	var mu, mv, bo, dh, gB, mw, gC, mx, my, mz, mA, gD, gE, di, bp, bq int32
	var br, gF, gG, gH, gI, gJ, S, mB, ai, gK, gL, mC, mD, mE, mF, dj int32
	var gM, k, mG, mH, mI, mJ, mK, ax, mL, Z, mM, gN, gO, mN, gP, mO int32
	var gQ, mP, dk, gR, mQ, mR, mS, gS, mT, mU, gT, gU, mV, mW, mX, mY int32
	var mZ, gV, bs, m0, m1, bt, dl, dm, dn, m2, m3, do, gW, bu, bv, m4 int32
	var m5, m6, m7, m8, m9, gX, na, nb, nc, nd, ne, dp, gY, nf, ng, nh int32
	var ni, dq, nj, nk, bw, gZ, g0, nl, nm, g1, bx, nn, no, g2, np, nq int32
	var nr, ns, nt, nu, nv, nw, nx, dr, g3, ny, g4, by, bz, g5, nz, nA int32
	var g6, g7, nB, nC, nD, nE, g8, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, g9, ds, ha, nQ, hb, nR, hc, nS, dt, hd, nT, du, nU, he int32
	var nV, nW, nX, nY, nZ, hf, n0, n1, n2, n3, hg, hh, n4, n5, hi, hj int32
	var bA, hk, bB, dv, hl, C, hm, hn, ho, o, dw, hp, hq, hr, hs, ht int32
	var hu, hv, dx, hw, n6, n7, dy, dz, hx, hy, hz, hA, n8, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, ol, om, aj, ak, dA, dB, on int32
	var bC, oo, op, T, dC, oq int32
	var hB, hC, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, U, oP, oQ, hD, hE, hF int64
	var oR, oS, oT, oU, oV, oW, oX int64
	_, _, _, _, _, _ = jw, k5, k9, mi, mj, mN
	n = 0
	hG = m.G0
	c = hG - 656
	m.G0 = c
	hH = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if hH == 1 {
		goto R
	}
S:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dD == -1 {
		goto T
	}
	D = dD
U:
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if hN == 1 {
		goto V
	}
	if 0 < D {
		goto W
	}
	dM = D
X:
	bD = dM
Y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = bD
	hP = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dN = base.B2i32(hP == bD)
	*(*uint8)(unsafe.Add(a, uint32(l5)+1)) = uint8(dN)
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(dN)
	if l3 != 0 {
		goto a
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	if hQ != 1 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+44))
	m.StepsLeft = b - 1
	hT = m.T0[hS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if hT != 0 {
		goto Z
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	if v <= 3 {
		goto aa
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	switch p {
	case 0:
		goto ab
	case 1:
		goto q
	default:
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if h7 != 0 {
		goto q
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if h8 != 1 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+20))
	m.StepsLeft = b - 1
	ib = Fn3887(m, ia, 8449256, 62)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, ib)
	a = m.M
	b = m.StepsLeft
a:
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	f6 = 0
	lJ = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	lK = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+580)) = -2
	lL = base.I32_div_s(lI, bd)
	cU = -1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if lM&24 == f6 {
		goto ac
	}
	cV = 0
	lN = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if lN <= cV {
		c5 = cV
		c6 = cU
		goto k
	}
	be = 0
	cW = cV
	f7 = cU
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bc)))
	f8 = lO + be<<3
	cX = 100
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f8)))
	lP = *(*int32)(unsafe.Add(a, uint32(cY)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+36))
	m.StepsLeft = b - 1
	cZ = m.T0[lQ].(func(*base.Module, int32) int32)(m, cY)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		c2 = cY
		goto r
	}
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(cZ)+64))
	if base.B2i32(cX == f9)|(base.B2i32(9 < uint32(ga))|base.B2i32(int32(1)<<(uint(ga)%32)&775 == f9)) != 0 {
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+40))
	lR = *(*int32)(unsafe.Add(a, uint32(c0)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+36))
	m.StepsLeft = b - 1
	c1 = m.T0[lS].(func(*base.Module, int32) int32)(m, c0)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		c2 = c0
		goto r
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c1)+64))
	if base.B2i32(9 < uint32(gb))|base.B2i32(int32(1)<<(uint(gb)%32)&775 == 0) != 0 {
		goto e
	}
	f8 = c1 + 40
	cX = cX - 2
	goto ae
R:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	m.StepsLeft = b - 1
	hK = Fn3887(m, hJ, 8447991, 14)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, hK)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	hM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hM&3 != 0 {
		goto af
	}
	dE = 20
ag:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dE))))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = dF
	D = dF
	goto U
af:
	dE = 19
	goto ag
V:
	dG = 4
	if dG <= D {
		goto ah
	}
	dH = D
ai:
	if D == 3 {
		goto aj
	}
	dI = dH
ak:
	dJ = 2
	if dJ <= D {
		goto al
	}
	dK = D
am:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if hO != 0 {
		goto an
	}
	dL = dK
ao:
	bD = dL
	goto Y
ah:
	dH = dG
	goto ai
aj:
	dI = 2
	goto ak
al:
	dK = dJ
	goto am
an:
	dL = dI
	goto ao
W:
	dM = 1
	goto X
f:
	op = m.G0
	T = op - 1056
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 8402548
	dC = T + 32
	m.StepsLeft = b - 1
	Fn3720(m, dC, 8452071, T+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	oq = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn973(m, oq, 8631474, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dC
	base.Wasm_trap_unreachable()
	for {
	}
l:
	on = m.G0
	bC = on - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bC))) = dB
	m.StepsLeft = b - 1
	oo = Fn10873(m, 8584077, bC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = oo
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = ak + 656
	m.StepsLeft = b
	return aj
Z:
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if hU != 1 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+20))
	m.StepsLeft = b - 1
	hX = Fn3887(m, hW, 8520855, 33)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, hX)
	a = m.M
	b = m.StepsLeft
	goto a
aa:
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if hZ != 1 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	m.StepsLeft = b - 1
	h2 = Fn3887(m, h1, 8444140, 42)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, h2)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ic = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	dO = ic & 3
	if dO != 0 {
		goto ap
	}
	dP = 20
aq:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dP))))
	if dQ < p {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = 68719476736
	dR = c + 592
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = dR
	bE = n
	y = n
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	dS = ij + y<<3
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dU == 0 {
		goto s
	}
	ik = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if ik == 0 {
		goto s
	}
	dV = 0
	il = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if il != 1 {
		s = dV
		t = n
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	in = *(*int32)(unsafe.Add(a, uint32(im)+20))
	m.StepsLeft = b - 1
	io = Fn3887(m, in, 8628583, 34)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ip = Fn658(m, io, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iq = Fn3887(m, ip, 8531406, 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, iq)
	a = m.M
	b = m.StepsLeft
	s = dV
	t = n
b:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+580))
	if dR != f5 {
		goto at
	}
au:
	if t != 0 {
		aj = s
		ak = c
		goto c
	}
	goto a
ab:
	h3 = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if h3 != 1 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+20))
	m.StepsLeft = b - 1
	h6 = Fn3887(m, h5, 8531608, 39)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, h6)
	a = m.M
	b = m.StepsLeft
	goto a
ap:
	dP = 19
	goto aq
ar:
	id = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if id != 1 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	m.StepsLeft = b - 1
	ih = Fn3887(m, ig, 8532064, 47)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, ih)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if eg != f3 {
		goto av
	}
aw:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+504))
	if f4 == ef {
		s = au
		t = bN
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f4)
	a = m.M
	b = m.StepsLeft
	s = au
	t = bN
	goto b
t:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if f2 == cv {
		au = cT
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, f2)
	a = m.M
	b = m.StepsLeft
	au = cT
	goto g
ax:
	cT = 1
	goto t
ay:
	lG = m.G0
	bb = lG - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(bb))) = K
	m.StepsLeft = b - 1
	lH = Fn10873(m, 8584077, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lH
	base.Wasm_trap_unreachable()
	for {
	}
az:
	lE = m.G0
	ba = lE - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(ba))) = af - 1
	m.StepsLeft = b - 1
	lF = Fn10873(m, 8584077, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lF
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	lC = m.G0
	a9 = lC - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(a9))) = ar
	m.StepsLeft = b - 1
	lD = Fn10873(m, 8584077, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lD
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	lA = m.G0
	a8 = lA - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(a8))) = aT
	m.StepsLeft = b - 1
	lB = Fn10873(m, 8584077, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lB
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	f1 = 0
	ly = m.G0
	a7 = ly - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f1
	m.StepsLeft = b - 1
	lz = Fn10873(m, 8584077, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lz
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	lw = m.G0
	a6 = lw - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(a6))) = b8
	m.StepsLeft = b - 1
	lx = Fn10873(m, 8584077, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lx
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	lu = m.G0
	P = lu - 1056
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8487027
	cS = P + 32
	m.StepsLeft = b - 1
	Fn3720(m, cS, 8452071, P+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	lv = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn973(m, lv, 8631474, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cS
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ls = m.G0
	O = ls - 1056
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 8487027
	cR = O + 32
	m.StepsLeft = b - 1
	Fn3720(m, cR, 8452071, O+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(O))) = cR
	lt = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn973(m, lt, 8631474, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cR
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	lq = m.G0
	a5 = lq - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(a5))) = al
	m.StepsLeft = b - 1
	lr = Fn10873(m, 8584077, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lr
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	lo = m.G0
	N = lo - 1056
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 8487027
	cQ = N + 32
	m.StepsLeft = b - 1
	Fn3720(m, cQ, 8452071, N+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	lp = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn973(m, lp, 8631474, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cQ
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if E == 0 {
		goto aJ
	}
	hB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+508)) = hB
	ef = c + 516
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = ef
	eg = c + 440
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eg
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = hB
	eh = 0
	al = eh
	ei = eh
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if uint32(ej) <= uint32(al) {
		goto aG
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+580))
	ek = *(*int32)(unsafe.Add(a, uint32(iX+al<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if am == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+504))
	bK = iY
	aC = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ek != iZ {
		goto aM
	}
	if 0 <= aC {
		en = aC
		bL = ei
		goto aN
	}
u:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if am == i0 {
		goto aO
	}
	em = am
aP:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+504))
	*(*int32)(unsafe.Add(a, uint32(i3+em<<2))) = ek
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+508))
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = i4 + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	en = am
	bL = i5
aN:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+436))
	if i6 == bL {
		goto aQ
	}
	ep = bL
aR:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+428))
	*(*int32)(unsafe.Add(a, uint32(i9+ep<<2))) = en
	ja = *(*int32)(unsafe.Add(a, uint32(c)+432))
	eq = 1
	er = ja + eq
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = er
	es = al + eq
	if es != v {
		al = es
		ei = er
		goto aK
	}
	bM = 0
	et = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+508))
	bN = base.B2i32(2 < r)
	if bN == bM {
		goto aS
	}
	if et&1 != 0 {
		goto aT
	}
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	jh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bP = 0
	aa = c + 420
	*(*int64)(unsafe.Add(a, uint32(aa))) = -4294967296
	if base.B2i32(jh&24 != bP) == bP {
		goto m
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ji <= 0 {
		goto m
	}
	aD = bP
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bO)))
	eu = jj + aD<<3
	bQ = 100
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(eu)))
	jk = *(*int32)(unsafe.Add(a, uint32(bR)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+36))
	m.StepsLeft = b - 1
	bS = m.T0[jl].(func(*base.Module, int32) int32)(m, bR)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		bV = bR
		goto v
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(bS)+64))
	if base.B2i32(bQ == ev)|(base.B2i32(9 < uint32(ew))|base.B2i32(int32(1)<<(uint(ew)%32)&775 == ev)) != 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	jm = *(*int32)(unsafe.Add(a, uint32(bT)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+36))
	m.StepsLeft = b - 1
	bU = m.T0[jn].(func(*base.Module, int32) int32)(m, bT)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		bV = bT
		goto v
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	if base.B2i32(9 < uint32(ex))|base.B2i32(int32(1)<<(uint(ex)%32)&775 == 0) != 0 {
		goto h
	}
	eu = bU + 40
	bQ = bQ - 2
	goto aW
s:
	ir = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(ir+y<<2)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	bF = 0
	is = *(*int32)(unsafe.Add(a, uint32(dT)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+16))
	m.StepsLeft = b - 1
	m.T0[it].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, dT, z+28, l1, bF, base.B2i32(dO == bF), 200)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if bG <= bF {
		goto aX
	}
	bH = z + 41
	dW = bG
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if iu != 1 {
		goto aZ
	}
	dY = 0
	iv = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if iv != 1 {
		s = dY
		t = n
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+20))
	m.StepsLeft = b - 1
	iy = Fn3887(m, ix, 8628583, 34)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iz = Fn658(m, iy, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iA = Fn3887(m, iz, 8490750, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, iA)
	a = m.M
	b = m.StepsLeft
	s = dY
	t = n
	goto b
a0:
	if y == 0 {
		goto a1
	}
	if aB == bE {
		E = bE
		goto w
	}
	d9 = 0
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if iI != 1 {
		s = d9
		t = n
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	m.StepsLeft = b - 1
	iL = Fn3887(m, iK, 8628583, 34)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iM = Fn658(m, iL, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iN = Fn3887(m, iM, 8436176, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, iN)
	a = m.M
	b = m.StepsLeft
	s = d9
	t = n
	goto b
x:
	d8 = 0
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if iC != 1 {
		s = d8
		t = n
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+20))
	m.StepsLeft = b - 1
	iF = Fn3887(m, iE, 8628583, 34)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iG = Fn658(m, iF, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iH = Fn3887(m, iG, 8485109, 26)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, iH)
	a = m.M
	b = m.StepsLeft
	s = d8
	t = n
	goto b
aX:
	*(*int64)(unsafe.Add(a, uint32(z)+80)) = 0
	goto x
a2:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*int64)(unsafe.Add(a, uint32(z)+80)) = 0
	if dZ != 0 {
		goto a3
	}
	d0 = 16
a4:
	if dZ != 0 {
		goto a5
	}
	bI = 65535
a6:
	ay = 0
	az = z + 36
	d1 = ay
	aA = ay
	d2 = bG
	d3 = ay
	d4 = ay
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(az-4)))
	aB = int32(int64(d5&bI<<(uint(aA)%32)) | int64(d1))
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = aB
	iB = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = int32(int64(iB&bI<<(uint(aA)%32)) | int64(d4))
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = bJ
	d6 = base.B2i32(d5&255 != 0) | d3
	d7 = d2 - 1
	if d7 != 0 {
		az = az + 12
		d1 = aB
		aA = aA + d0
		d2 = d7
		d3 = d6
		d4 = bJ
		goto a7
	}
	if d6&1 != 0 {
		goto a0
	}
	goto x
aZ:
	dX = dW - 1
	if dX != 0 {
		bH = bH + 12
		dW = dX
		goto aY
	}
	goto a2
a3:
	d0 = 8
	goto a4
a5:
	bI = 255
	goto a6
w:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+584))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+588))
	if ea == iO {
		goto a8
	}
	eb = ea
a9:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+580))
	*(*int32)(unsafe.Add(a, uint32(iR+eb<<2))) = bJ
	iS = *(*int32)(unsafe.Add(a, uint32(c)+584))
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iS + ec
	ed = y + ec
	if ed != v {
		bE = E
		y = ed
		goto as
	}
	goto aI
a1:
	E = aB
	goto w
a8:
	m.StepsLeft = b - 1
	iP = Fn11123(m, c+580, 1, 32)
	a = m.M
	b = m.StepsLeft
	if iP == 0 {
		goto aH
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+584))
	eb = iQ
	goto a9
aJ:
	ee = 0
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if iT != 1 {
		s = ee
		t = n
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+20))
	m.StepsLeft = b - 1
	iW = Fn3887(m, iV, 8483814, 39)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, iW)
	a = m.M
	b = m.StepsLeft
	s = ee
	t = n
	goto b
aM:
	el = aC + 1
	if am != el {
		bK = bK + 4
		aC = el
		goto aL
	}
	goto u
aO:
	m.StepsLeft = b - 1
	i1 = Fn11123(m, c+504, 1, 32)
	a = m.M
	b = m.StepsLeft
	if i1 == 0 {
		goto aF
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+508))
	em = i2
	goto aP
aQ:
	eo = 3
	m.StepsLeft = b - 1
	i7 = Fn11094(m, c+428, 2, eo, eo, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if i7 == 0 {
		goto aE
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	ep = i8
	goto aR
aS:
	if et&1 == 0 {
		au = bM
		goto g
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+20))
	m.StepsLeft = b - 1
	jd = Fn3887(m, jc, 8444296, 45)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, jd)
	a = m.M
	b = m.StepsLeft
	au = bM
	goto g
aT:
	je = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+20))
	m.StepsLeft = b - 1
	jg = Fn3887(m, jf, 8490300, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, jg)
	a = m.M
	b = m.StepsLeft
	goto aU
m:
	jt = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if p != jt {
		goto ba
	}
bb:
	F = c + 404
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	if uint32(r) < 1073741824 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	goto m
y:
	ez = aD + 1
	js = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ez < js {
		aD = ez
		goto aV
	}
	goto bd
h:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aD
	jr = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = jr + 1
	goto y
be:
	jo = *(*int32)(unsafe.Add(a, uint32(bV)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+56))
	m.StepsLeft = b - 1
	ey = m.T0[jp].(func(*base.Module, int32) int32)(m, bV)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		goto h
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ey)+44))
	if jq == 1 {
		goto y
	}
	goto h
v:
	goto be
ba:
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	ju = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+1)))
	eA = 1
	eB = V - eA
	jw = base.B2i32(V < 0)
	if V < 0 {
		goto bf
	}
	eC = eB + p
bg:
	if V < 0 {
		goto bh
	}
	bW = eB + dQ
bi:
	if bW == -2147483648 {
		goto bj
	}
	eD = bW
bk:
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+204))
	m.StepsLeft = b - 1
	m.T0[jy].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, V, ju, (jv^-1)&eA, p, eD)
	a = m.M
	b = m.StepsLeft
	goto bb
bf:
	eC = V
	goto bg
bh:
	bW = V
	goto bi
bj:
	eD = eC
	goto bk
bl:
	eF = r
	b1 = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	if uint32(jE) <= 7 {
		goto bn
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	b3 = (0-b2)&7 + b2
	b4 = b3 + 8
	jG = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if base.B2i32(uint32(jG) < uint32(b4))|base.B2i32(uint32(b4) < uint32(b2)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = b4
	if b3 != 0 {
		b6 = b3
		goto bo
	}
z:
	m.StepsLeft = b - 1
	jH = Fn2611(m, aG, 8)
	a = m.M
	b = m.StepsLeft
	b5 = jH
bp:
	if b5 == 0 {
		goto f
	}
	b6 = b5
bo:
	*(*int64)(unsafe.Add(a, uint32(b6))) = -2
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aI+b1))) = b6
	eG = eF - 1
	if eG != 0 {
		eF = eG
		b1 = b1 + 4
		goto bm
	}
	switch p - 1 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
bs:
	aJ = -1
A:
	eI = r - 2
	eJ = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if uint32(b7) <= uint32(eJ) {
		goto bt
	}
	b8 = b7
bu:
	if uint32(b8-1) <= uint32(eI) {
		goto aD
	}
	eK = r - 1
	eL = 3
	eM = eK & eL
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+504))
	ao = *(*int32)(unsafe.Add(a, uint32(b9)))
	eN = 0
	if uint32(eL) <= uint32(eI) {
		goto bv
	}
	eR = eN
	eS = 1
bw:
	cc = b9 + eS<<2
	eT = eR
	eU = eM
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cc)))
	eV = jO ^ ao | eT
	eW = eU - 1
	if eW != 0 {
		cc = cc + 4
		eT = eV
		eU = eW
		goto bx
	}
	aK = eV
by:
	eX = 0
	jP = *(*int32)(unsafe.Add(a, uint32(e)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+160))
	m.StepsLeft = b - 1
	jR = m.T0[jQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aK == eX)|(base.B2i32(jR == eX)|base.B2i32(r < 6)) != 0 {
		goto B
	}
	ap = base.I32_ctz(aK)
	eY = ap + base.I32_clz(aK)
	if 5 < uint32(eY-26) {
		goto B
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(jT) <= 7 {
		goto bz
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ce = (0-cd)&7 + cd
	cf = ce + 8
	jV = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(jV) < uint32(cf))|base.B2i32(uint32(cf) < uint32(cd)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = cf
	if ce != 0 {
		aN = ce
		goto D
	}
C:
	m.StepsLeft = b - 1
	jW = Fn2611(m, aL, 8)
	a = m.M
	b = m.StepsLeft
	cg = jW
bA:
	if cg != 0 {
		aN = cg
		goto D
	}
	goto f
bB:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	G = r << 2
	if G < 0 {
		goto bC
	}
	aE = *(*int32)(unsafe.Add(a, uint32(eE)))
	jz = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if uint32(jz) < uint32(G) {
		goto bD
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bY = (0-bX)&7 + bX
	bZ = bY + G
	jB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if base.B2i32(uint32(jB) < uint32(bZ))|base.B2i32(uint32(bZ) < uint32(bX)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bZ
	if bY != 0 {
		an = bY
		goto bE
	}
E:
	m.StepsLeft = b - 1
	jC = Fn2611(m, aE, G)
	a = m.M
	b = m.StepsLeft
	b0 = jC
bF:
	if b0 == 0 {
		goto bB
	}
	an = b0
bE:
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = an + r<<2
	if G != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = an + G
	goto bl
bD:
	m.StepsLeft = b - 1
	jA = Fn2612(m, aE, G)
	a = m.M
	b = m.StepsLeft
	b0 = jA
	goto bF
bG:
	base.MemoryFill(m, an, int32(0), G)
	goto bH
bn:
	m.StepsLeft = b - 1
	jF = Fn2612(m, aG, 8)
	a = m.M
	b = m.StepsLeft
	b5 = jF
	goto bp
br:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if jJ != 0 {
		aJ = 65535
		goto A
	}
	goto bs
bq:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if jI != 0 {
		goto bI
	}
	eH = 65535
bJ:
	aJ = eH
	goto A
bI:
	eH = 255
	goto bJ
bt:
	b8 = eJ
	goto bu
bv:
	ab = b9 + 16
	ca = 0
	eO = eN
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ab-12)))
	jL = *(*int32)(unsafe.Add(a, uint32(ab-8)))
	eP = 4
	jM = *(*int32)(unsafe.Add(a, uint32(ab-eP)))
	jN = *(*int32)(unsafe.Add(a, uint32(ab)))
	cb = jK ^ ao | eO | (jL ^ ao) | (jM ^ ao) | (jN ^ ao)
	eQ = ca + eP
	if eK&-4 != eQ {
		ab = ab + 16
		ca = eQ
		eO = cb
		goto bK
	}
	if eM == 0 {
		aK = cb
		goto by
	}
	eR = cb
	eS = ca + 5
	goto bw
n:
	kx = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ky = *(*int32)(unsafe.Add(a, uint32(e)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+188))
	m.StepsLeft = b - 1
	m.T0[kz].(func(*base.Module, int32, int32))(m, e, kx)
	a = m.M
	b = m.StepsLeft
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	kB = base.I32_div_u_s(kA, v)
	Y = c + 112
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	if uint32(v) < 1073741824 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 274877906944
	ct = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -2
	if aJ != aJ&E {
		goto bM
	}
	fD = 0
	aW = fD
	aX = fD
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if uint32(fE) <= uint32(aX) {
		dA = fE
		dB = aX
		goto l
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+504))
	kt = *(*int32)(unsafe.Add(a, uint32(ks+aW)))
	ku = *(*int32)(unsafe.Add(a, uint32(aW+aI)))
	kv = *(*int32)(unsafe.Add(a, uint32(e)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+32))
	m.StepsLeft = b - 1
	m.T0[kw].(func(*base.Module, int32, int32, int32))(m, e, kt, ku)
	a = m.M
	b = m.StepsLeft
	fF = aX + 1
	if r != fF {
		aW = aW + 4
		aX = fF
		goto bN
	}
	cu = n
	cv = ct
	aY = 0
	goto n
D:
	hC = -2
	*(*int64)(unsafe.Add(a, uint32(aN))) = hC
	eZ = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = eZ
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = hC
	e0 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if p < e0 {
		goto bO
	}
	aq = e0
bP:
	if aq <= 0 {
		goto bQ
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if e1 != 0 {
		goto bR
	}
	W = 65535
bS:
	if e1 != 0 {
		goto bT
	}
	aO = 4
bU:
	ac = 0
	if aq != 1 {
		goto bV
	}
	e6 = ac
	ck = ac
	e7 = ac
bW:
	e8 = l4 + 36 + ck*12
	j1 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	e9 = ck << (uint(aO) % 32)
	j2 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = int32(int64(j2&W<<(uint(e9)%32)) | int64(e6))
	fb = int32(int64(j1&W<<(uint(e9)%32)) | int64(e7))
bX:
	fc = fb
	fd = fa ^ -1
bY:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if j3 == 0 {
		goto aC
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+504))
	fe = *(*int32)(unsafe.Add(a, uint32(j4)))
	ff = 1
	ae = ff << (uint(32-eY) % 32)
	cl = ae - ff
	cm = (fe ^ fc | fd) & int32(int64(cl<<(uint(ap)%32))^int64(int32(-1))) & E
	if cm != 0 {
		goto bZ
	}
b0:
	X = c + 136
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(aQ) < uint32(ae) {
		goto b1
	}
	fm = ae
b2:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = fm
	co = cl & (int32(uint32(E)>>(uint(ap)%32)) ^ -1)
	fn = 0
	aT = fn
	cp = fn
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(fo) <= uint32(aT) {
		goto aB
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(ke+cp))) = c + 128
	fp = aT + 1
	if ae != fp {
		aT = fp
		cp = cp + 4
		goto b3
	}
	ar = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if uint32(fq) <= uint32(ar) {
		goto aA
	}
	fr = ar << 2
	kf = *(*int32)(unsafe.Add(a, uint32(c)+504))
	kg = *(*int32)(unsafe.Add(a, uint32(fr+kf)))
	fs = int32(uint32(kg&E)>>(uint(ap)%32)) & cl
	cq = fs | co
	ft = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(cq) < uint32(ft) {
		goto b5
	}
	fy = ft
	fz = cq
b6:
	dA = fy
	dB = fz
	goto l
bz:
	m.StepsLeft = b - 1
	jU = Fn2612(m, aL, 8)
	a = m.M
	b = m.StepsLeft
	cg = jU
	goto bA
bO:
	aq = p
	goto bP
bQ:
	fc = 0
	fd = -1
	goto bY
bR:
	W = 255
	goto bS
bT:
	aO = 3
	goto bU
bV:
	ad = l4 + 52
	e2 = ac
	aP = ac
	e3 = ac
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ad-12)))
	e4 = aP << (uint(aO) % 32)
	jY = *(*int32)(unsafe.Add(a, uint32(ad)))
	e5 = (aP + 1) << (uint(aO) % 32)
	ch = int32(int64(int32(int64(jX&W<<(uint(e4)%32))|int64(e3))) | int64(jY&W<<(uint(e5)%32)))
	jZ = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	ci = int32(int64(int32(int64(jZ&W<<(uint(e4)%32))|int64(e2))) | int64(j0&W<<(uint(e5)%32)))
	cj = aP + 2
	if cj != aq&2147483646 {
		ad = ad + 24
		e2 = ci
		aP = cj
		e3 = ch
		goto b7
	}
	if aq&1 == 0 {
		fa = ci
		fb = ch
		goto bX
	}
	e6 = ci
	ck = cj
	e7 = ch
	goto bW
bZ:
	j5 = *(*int32)(unsafe.Add(a, uint32(e)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	m.StepsLeft = b - 1
	m.T0[j6].(func(*base.Module, int32, int32, int32, int32))(m, e, fe&cm, cm, c+128)
	a = m.M
	b = m.StepsLeft
	goto b0
b8:
	kc = m.G0
	H = kc - 1056
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8498611
	cn = H + 32
	m.StepsLeft = b - 1
	Fn3720(m, cn, 8452071, H+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	kd = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Fn973(m, kd, 8631474, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cn
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	aR = ae - aQ
	j7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(j7-aQ) < uint32(aR) {
		goto b9
	}
	fg = aQ
ca:
	ka = *(*int32)(unsafe.Add(a, uint32(X)))
	fh = 2
	aS = ka + fg<<(uint(fh)%32)
	fi = aS + aR<<(uint(fh)%32)
	fj = aS + 4
	if uint32(fj) < uint32(fi) {
		goto cb
	}
	fk = fj
cc:
	fl = (fk+(aS^-1))&-4 + 4
	if fl != 0 {
		goto cd
	}
ce:
	kb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fm = kb + aR
	goto b2
b9:
	m.StepsLeft = b - 1
	j8 = Fn11123(m, X, aR, 128)
	a = m.M
	b = m.StepsLeft
	if j8 == 0 {
		goto b8
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fg = j9
	goto ca
cb:
	fk = fi
	goto cc
cd:
	base.MemoryFill(m, aS, int32(0), fl)
	goto ce
b5:
	kh = *(*int32)(unsafe.Add(a, uint32(fr+aI)))
	cr = co
	fu = cq
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(ki+fu<<2))) = kh
	if cr == 0 {
		goto cg
	}
	fw = (cr - 1) & co
	cs = fw | fs
	fx = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(cs) < uint32(fx) {
		cr = fw
		fu = cs
		goto cf
	}
	fy = fx
	fz = cs
	goto b6
cg:
	fv = ar + 1
	if fv != r {
		ar = fv
		goto b4
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+164))
	m.StepsLeft = b - 1
	m.T0[kk].(func(*base.Module, int32, int32, int32, int32))(m, e, ap, ae, aN)
	a = m.M
	b = m.StepsLeft
	kl = *(*int32)(unsafe.Add(a, uint32(e)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+180))
	m.StepsLeft = b - 1
	m.T0[km].(func(*base.Module, int32, int32))(m, e, c+128)
	a = m.M
	b = m.StepsLeft
	cu = aN
	cv = eZ
	aY = 1
	goto n
bM:
	fA = 0
	aU = fA
	aV = fA
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if uint32(fB) <= uint32(aV) {
		dA = fB
		dB = aV
		goto l
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+504))
	ko = *(*int32)(unsafe.Add(a, uint32(kn+aU)))
	kp = *(*int32)(unsafe.Add(a, uint32(aU+aI)))
	kq = *(*int32)(unsafe.Add(a, uint32(e)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+36))
	m.StepsLeft = b - 1
	m.T0[kr].(func(*base.Module, int32, int32, int32, int32))(m, e, ko, E, kp)
	a = m.M
	b = m.StepsLeft
	fC = aV + 1
	if r != fC {
		aU = aU + 4
		aV = fC
		goto ch
	}
	cu = n
	cv = ct
	aY = 0
	goto n
ci:
	fH = v
	cA = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	if uint32(kH) <= 7 {
		goto ck
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cC = (0-cB)&7 + cB
	cD = cC + 8
	kJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if base.B2i32(uint32(kJ) < uint32(cD))|base.B2i32(uint32(cD) < uint32(cB)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cD
	if cC != 0 {
		cF = cC
		goto cl
	}
F:
	m.StepsLeft = b - 1
	kK = Fn2611(m, a1, 8)
	a = m.M
	b = m.StepsLeft
	cE = kK
cm:
	if cE == 0 {
		goto f
	}
	cF = cE
cl:
	*(*int64)(unsafe.Add(a, uint32(cF))) = -2
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(cG+cA))) = cF
	fI = fH - 1
	if fI != 0 {
		fH = fI
		cA = cA + 4
		goto cj
	}
	if aY != 0 {
		goto cn
	}
	fJ = 28
co:
	J = l4 + 32
	kL = *(*int32)(unsafe.Add(a, uint32(F)))
	kM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = c + 48
	at = 0
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = *(*int32)(unsafe.Add(a, uint32(kL+at<<2)))
	kO = *(*int32)(unsafe.Add(a, uint32(e)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+fJ)))
	m.StepsLeft = b - 1
	m.T0[kP].(func(*base.Module, int32, int32))(m, e, kN)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+428))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+432))
	af = v
	cH = kQ + (v<<2 - 4)
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < af {
		goto cr
	}
cs:
	cI = 0
	if cI < af {
		goto ct
	}
	cJ = cI
cu:
	fN = 0
	K = fN
	ag = fN
	a3 = cI
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if uint32(fO) <= uint32(K) {
		goto ay
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+428))
	kT = *(*int32)(unsafe.Add(a, uint32(kS+ag)))
	if kT != at {
		goto G
	}
	or = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(j))) = or
	os = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(J)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ox
	kU = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = kU
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cK
	kV = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kV
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(kW)
	cL = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cL
	oy = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = oy
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l4
	fP = 1
	if base.B2i32(base.B2i32(fK == fP)&base.B2i32(K != kM) == cK)&base.B2i32(fK <= fP) == cK {
		goto cw
	}
	cM = cL
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	kX = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(kX+ag)))
	oz = *(*int64)(unsafe.Add(a, uint32(L)+28))
	*(*int64)(unsafe.Add(a, uint32(j))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(L)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(L)+44))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(L)+52))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(L)+60))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(L)+68))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(L)+76))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = oF
	kY = *(*int32)(unsafe.Add(a, uint32(L)+84))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if kZ == 1 {
		goto cy
	}
	cN = cM
cz:
	k0 = base.B2i32(K == cJ-1)
	if k0 == 0 {
		goto cA
	}
	fT = cN
cB:
	if fT&4 != 0 {
		goto cC
	}
cD:
	k2 = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if k2 == 1 {
		goto cE
	}
cF:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	fW = *(*int32)(unsafe.Add(a, uint32(lb+a3)))
	lc = *(*int32)(unsafe.Add(a, uint32(fW)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	m.StepsLeft = b - 1
	le = m.T0[ld].(func(*base.Module, int32, int32, int32) int32)(m, fW, l1, c+16)
	a = m.M
	b = m.StepsLeft
	if le == 1 {
		goto ax
	}
	if K == cJ-1 {
		goto G
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ag+cG)))
	lg = *(*int32)(unsafe.Add(a, uint32(e)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+28))
	m.StepsLeft = b - 1
	m.T0[lh].(func(*base.Module, int32, int32))(m, e, lf)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(l4)))
	a4 = 0
	if a4 <= cP {
		goto cG
	}
	fX = a4
cH:
	li = *(*int32)(unsafe.Add(a, uint32(e)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+204))
	m.StepsLeft = b - 1
	m.T0[lj].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, cP, a4, a4, p, cP+fX)
	a = m.M
	b = m.StepsLeft
G:
	fY = K + 1
	if v != fY {
		K = fY
		ag = ag + 4
		a3 = a3 + 8
		goto cv
	}
	fZ = at + 1
	if fZ != r {
		at = fZ
		goto cp
	}
	if aY != 0 {
		goto cI
	}
cJ:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(f0)
	cT = f0
	goto t
cK:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	I = v << 2
	if I < 0 {
		goto cL
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(fG)))
	kC = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(kC) < uint32(I) {
		goto cM
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cx = (0-cw)&7 + cw
	cy = cx + I
	kE = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(kE) < uint32(cy))|base.B2i32(uint32(cy) < uint32(cw)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cy
	if cx != 0 {
		as = cx
		goto cN
	}
H:
	m.StepsLeft = b - 1
	kF = Fn2611(m, aZ, I)
	a = m.M
	b = m.StepsLeft
	cz = kF
cO:
	if cz == 0 {
		goto cK
	}
	as = cz
cN:
	*(*int32)(unsafe.Add(a, uint32(Y))) = as
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = as + v<<2
	if I != 0 {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = as + I
	goto ci
cM:
	m.StepsLeft = b - 1
	kD = Fn2612(m, aZ, I)
	a = m.M
	b = m.StepsLeft
	cz = kD
	goto cO
cP:
	base.MemoryFill(m, as, int32(0), I)
	goto cQ
ck:
	m.StepsLeft = b - 1
	kI = Fn2612(m, a1, 8)
	a = m.M
	b = m.StepsLeft
	cE = kI
	goto cm
cn:
	fJ = 180
	goto co
cr:
	fM = af - 1
	if uint32(fL) <= uint32(fM) {
		goto az
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if at != kR {
		af = fM
		cH = cH - 4
		goto cq
	}
	goto cs
ct:
	cJ = af
	goto cu
cw:
	fQ = cL & -25
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fQ
	cM = fQ
	goto cx
cy:
	fR = cM & -4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fR
	cN = fR
	goto cz
cA:
	k1 = *(*int32)(unsafe.Add(a, uint32(ag+cG)))
	fS = cN & -25
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k1
	fT = fS
	goto cB
cC:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(kB)
	goto cD
cE:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	m.StepsLeft = b - 1
	k3 = Fn3887(m, cO, 8628649, 18)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k4 = Fn658(m, k3, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k5 = Fn3887(m, k4, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+a3)))
	m.StepsLeft = b - 1
	Fn4071(m, fV, k8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k9 = Fn3887(m, cO, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, fV, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, cO)
	a = m.M
	b = m.StepsLeft
	goto cF
cG:
	fX = p - 1
	goto cH
cI:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ll & 1073741823
	lm = *(*int32)(unsafe.Add(a, uint32(e)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+168))
	oG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = oG
	m.StepsLeft = b - 1
	m.T0[ln].(func(*base.Module, int32, int32, int32))(m, e, cu, c)
	a = m.M
	b = m.StepsLeft
	goto cJ
av:
	m.StepsLeft = b - 1
	Fn1062(m, f3)
	a = m.M
	b = m.StepsLeft
	goto aw
at:
	m.StepsLeft = b - 1
	Fn1062(m, f5)
	a = m.M
	b = m.StepsLeft
	goto au
k:
	if bd <= l3 {
		aj = f6
		ak = c
		goto c
	}
	ge = 1
	Q = l0
	f = l1
	bf = l2
	bg = l3
	u = l4
	q = l5
	av = l6
	d = c
	w = l3
	h = c + 168
	x = l4 + 32
	aw = c5
	A = hL
	c7 = bd
	bh = c6
	ah = bd - ge
	bi = l6 << 3
	bj = c + 172
	bk = lK & lJ & ge
	bl = lL
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	gf = lY + w<<3
	c8 = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	B = *(*int32)(unsafe.Add(a, uint32(gf)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	g = *(*int32)(unsafe.Add(a, uint32(lZ+w<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = c9
	if c8 != 0 {
		goto cS
	}
	da = 0
cT:
	oH = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(h))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = oN
	l8 = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = l8
	db = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = db
	l9 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = l9
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+140)) = uint16(ma)
	dc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = dc
	oO = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = oO
	mb = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = mb
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = u
	gg = 1
	if base.B2i32(base.B2i32(aw == gg)&base.B2i32(w != bh) == db)&base.B2i32(aw <= gg) == db {
		goto cU
	}
	dd = dc
cV:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if gi != 0 {
		goto cW
	}
	gj = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = gj
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if mc == 1 {
		goto cY
	}
cZ:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if bm <= 0 {
		goto I
	}
	gk = bm & 7
	gl = 0
	if 8 <= uint32(bm) {
		goto c0
	}
	gp = gl
c1:
	bn = bj + gp*12
	gq = gk
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = 0
	*(*uint16)(unsafe.Add(a, uint32(bn)+8)) = uint16(md)
	*(*int64)(unsafe.Add(a, uint32(bn))) = 0
	gr = gq - 1
	if gr != 0 {
		bn = bn + 12
		gq = gr
		goto c2
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	me = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if me == 1 {
		goto c3
	}
	gt = dd
c4:
	gu = base.B2i32(w == ah)
	if gu == 0 {
		goto c5
	}
c6:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(gi)
	mf = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if mf == 1 {
		goto c7
	}
c8:
	l = g + 28
	if bk == 0 {
		goto i
	}
	gA = 0
	mk = *(*int32)(unsafe.Add(a, uint32(Q)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+80))
	m.StepsLeft = b - 1
	mm = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, Q, base.B2i32(w == gA))
	a = m.M
	b = m.StepsLeft
	if mm == gA {
		goto i
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l)))
	if mn == 0 {
		goto c9
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	dg = 0
	mt = *(*int32)(unsafe.Add(a, uint32(d)+144))
	mu = *(*int32)(unsafe.Add(a, uint32(B)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+16))
	m.StepsLeft = b - 1
	m.T0[mv].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, B, l, f, dg, base.B2i32(mt&3 == dg), 200)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if bo <= dg {
		goto da
	}
	dh = g + 41
	gB = bo
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if mw != 1 {
		goto dc
	}
	mx = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if mx != 1 {
		goto i
	}
	my = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+20))
	m.StepsLeft = b - 1
	mA = Fn3887(m, mz, 8490738, 25)
	a = m.M
	b = m.StepsLeft
	dj = mA
J:
	m.StepsLeft = b - 1
	Fn3986(m, dj)
	a = m.M
	b = m.StepsLeft
i:
	gM = *(*int32)(unsafe.Add(a, uint32(l)))
	if gM <= 0 {
		goto o
	}
	ds = g + 41
	ha = gM
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if nQ != 1 {
		goto de
	}
	if w != ah {
		hi = Q
		hj = f
		bA = bf
		hk = bg
		bB = u
		dv = q
		hl = av
		C = d
		hm = h
		hn = x
		ho = aw
		o = A
		dw = c7
		hp = bh
		hq = ah
		hr = bi
		hs = bj
		ht = bk
		hu = bl
		goto df
	}
	nR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hg = nR
	hh = 188
dg:
	n4 = *(*int32)(unsafe.Add(a, uint32(A)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4+hh)))
	m.StepsLeft = b - 1
	m.T0[n5].(func(*base.Module, int32, int32))(m, A, hg)
	a = m.M
	b = m.StepsLeft
	hi = Q
	hj = f
	bA = bf
	hk = bg
	bB = u
	dv = q
	hl = av
	C = d
	hm = h
	hn = x
	ho = aw
	o = A
	dw = c7
	hp = bh
	hq = ah
	hr = bi
	hs = bj
	ht = bk
	hu = bl
df:
	hv = w + 1
	if hv != dw {
		Q = hi
		f = hj
		bf = bA
		bg = hk
		u = bB
		q = dv
		av = hl
		d = C
		w = hv
		h = hm
		x = hn
		aw = ho
		A = o
		c7 = dw
		bh = hp
		ah = hq
		bi = hr
		bj = hs
		bk = ht
		bl = hu
		goto cR
	}
	dx = 0
	hw = *(*int32)(unsafe.Add(a, uint32(C)+580))
	if base.B2i32(4294967293 < uint32(hw))|hw&1 != 0 {
		aj = dx
		ak = C
		goto c
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(o)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+28))
	m.StepsLeft = b - 1
	m.T0[n7].(func(*base.Module, int32, int32))(m, o, C+580)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if 0 < dy {
		goto dh
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bA)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(o)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+188))
	m.StepsLeft = b - 1
	m.T0[om].(func(*base.Module, int32, int32))(m, o, ok+16)
	a = m.M
	b = m.StepsLeft
	aj = dx
	ak = C
	goto c
ac:
	c5 = 0
	c6 = cU
	goto k
di:
	c5 = c3
	c6 = c4
	goto k
K:
	gd = be + 1
	lW = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if gd < lW {
		be = gd
		cW = c3
		f7 = c4
		goto ad
	}
	goto di
e:
	c3 = cW + 1
	c4 = be
	goto K
dj:
	lT = *(*int32)(unsafe.Add(a, uint32(c2)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+56))
	m.StepsLeft = b - 1
	gc = m.T0[lU].(func(*base.Module, int32) int32)(m, c2)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto e
	}
	lV = *(*int32)(unsafe.Add(a, uint32(gc)+44))
	if lV == 1 {
		c3 = cW
		c4 = f7
		goto K
	}
	goto e
r:
	goto dj
dk:
	aj = 1
	ak = d
	goto c
cS:
	l7 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	da = l7
	goto cT
cU:
	gh = dc & -25
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = gh
	dd = gh
	goto cV
cW:
	gj = c9
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = c9
	goto cZ
c0:
	i = d + 136
	gm = gl
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(i+44))) = uint16(R)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(i+36))) = U
	*(*int64)(unsafe.Add(a, uint32(i+48))) = U
	*(*uint16)(unsafe.Add(a, uint32(i+56))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i+60))) = U
	*(*uint16)(unsafe.Add(a, uint32(i+68))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i+72))) = U
	*(*uint16)(unsafe.Add(a, uint32(i+80))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i+84))) = U
	*(*uint16)(unsafe.Add(a, uint32(i+92))) = uint16(R)
	gn = i + 96
	*(*int64)(unsafe.Add(a, uint32(gn))) = U
	*(*uint16)(unsafe.Add(a, uint32(i+104))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i+108))) = U
	*(*uint16)(unsafe.Add(a, uint32(i+116))) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(i+128))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i+120))) = U
	de = gm + 8
	if bm&2147483640 != de {
		i = gn
		gm = de
		goto dl
	}
	if gk == 0 {
		goto I
	}
	gp = de
	goto c1
c3:
	gs = dd & -4
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = gs
	gt = gs
	goto c4
c5:
	if av != 0 {
		goto dm
	}
	gv = g + 16
dn:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = gv
	gw = gt & -25
	if av != 0 {
		goto do
	}
	gx = gw
dp:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = gx
	goto c6
dm:
	gv = d + 580
	goto dn
do:
	gx = gw | bi
	goto dp
c7:
	gy = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	df = *(*int32)(unsafe.Add(a, uint32(gy)+20))
	m.StepsLeft = b - 1
	mg = Fn3887(m, df, 8628668, 9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mh = Fn658(m, mg, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mi = Fn3887(m, mh, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, gz, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mj = Fn3887(m, df, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, gz, d+136)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, df)
	a = m.M
	b = m.StepsLeft
	goto c8
j:
	hg = g + 16
	hh = 28
	goto dg
p:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	if nS&4 != 0 {
		goto dq
	}
dr:
	if 0 < da {
		goto ds
	}
dt:
	n0 = *(*int32)(unsafe.Add(a, uint32(B)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+12))
	m.StepsLeft = b - 1
	n2 = m.T0[n1].(func(*base.Module, int32, int32, int32) int32)(m, B, f, d+136)
	a = m.M
	b = m.StepsLeft
	if n2 == 1 {
		goto dk
	}
	n3 = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(n3)
	goto j
o:
	if bg == w {
		goto p
	}
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hc
	goto p
du:
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mG = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if mG == 1 {
		goto dv
	}
	ax = bo
dw:
	mL = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if ax != mL {
		goto dx
	}
	gS = ax
dy:
	if gS != 1 {
		goto d
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if mT != 0 {
		goto d
	}
	mU = *(*int32)(unsafe.Add(a, uint32(d)+144))
	gT = mU & 3
	if gT != 0 {
		goto dz
	}
	gU = 20
dA:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(B+gU))))
	if mV == 0 {
		goto dB
	}
	gV = *(*int32)(unsafe.Add(a, uint32(B)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(gV)))
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	if uint32(m0) <= 19 {
		goto dC
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto L
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dm = (0-dl)&7 + dl
	dn = dm + 20
	m2 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if base.B2i32(uint32(m2) < uint32(dn))|base.B2i32(uint32(dn) < uint32(dl)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = dn
	if dm != 0 {
		gW = dm
		goto dD
	}
L:
	m.StepsLeft = b - 1
	m3 = Fn2611(m, bs, 20)
	a = m.M
	b = m.StepsLeft
	do = m3
dE:
	if do == 0 {
		goto f
	}
	gW = do
dD:
	m.StepsLeft = b - 1
	bu = Fn3994(m, gW, 1, f, gV)
	a = m.M
	b = m.StepsLeft
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(bu)+16)) = uint8(bv)
	m4 = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	m5 = *(*int32)(unsafe.Add(a, uint32(B)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+28))
	m.StepsLeft = b - 1
	m.T0[m6].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, B, m4, bv, 200, bu, base.B2i32(gT == bv))
	a = m.M
	b = m.StepsLeft
	m7 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	gX = *(*int32)(unsafe.Add(a, uint32(m9)+16))
	if gX == bv {
		goto dF
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if ne != 0 {
		goto dG
	}
	dp = 65535
dH:
	gY = 1
	if gX*int32(uint32(dp+gY)>>7) < gY<<(uint(base.I32_popcnt(dp&(S^-1)))%32) {
		goto dI
	}
	nf = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if nf != 1 {
		goto d
	}
	ng = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+20))
	m.StepsLeft = b - 1
	ni = Fn3887(m, nh, 8492825, 59)
	a = m.M
	b = m.StepsLeft
	dq = ni
M:
	m.StepsLeft = b - 1
	Fn3986(m, dq)
	a = m.M
	b = m.StepsLeft
d:
	nj = *(*int32)(unsafe.Add(a, uint32(l)))
	switch nj - 1 {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
	}
dL:
	by = S
	bz = base.B2i32(S != -1)
N:
	if gu == 0 {
		goto dM
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(k)))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if bz != 0 {
		goto dN
	}
	nC = *(*int32)(unsafe.Add(a, uint32(g6)+68))
	m.StepsLeft = b - 1
	m.T0[nC].(func(*base.Module, int32, int32, int32))(m, k, ai, g7)
	a = m.M
	b = m.StepsLeft
O:
	nM = 257
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(nM)
	nN = *(*int32)(unsafe.Add(a, uint32(A)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+28))
	m.StepsLeft = b - 1
	m.T0[nO].(func(*base.Module, int32, int32))(m, A, g)
	a = m.M
	b = m.StepsLeft
	nP = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = nP
	oR = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = oX
	g9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = g9
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = g9
	goto p
c9:
	mo = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if mo != 1 {
		goto o
	}
	mp = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+20))
	m.StepsLeft = b - 1
	mr = Fn3887(m, mq, 8522372, 32)
	a = m.M
	b = m.StepsLeft
	dj = mr
	goto J
P:
	mC = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if mC != 1 {
		goto i
	}
	mD = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+20))
	m.StepsLeft = b - 1
	mF = Fn3887(m, mE, 8472911, 43)
	a = m.M
	b = m.StepsLeft
	dj = mF
	goto J
da:
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = 0
	goto P
dO:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = 0
	if gD != 0 {
		goto dP
	}
	gE = 16
dQ:
	if gD != 0 {
		goto dR
	}
	di = 65535
dS:
	bp = 0
	bq = g + 36
	br = bp
	gF = bo
	gG = bp
	gH = bp
	gI = bp
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	S = int32(int64(gJ&di<<(uint(br)%32)) | int64(gH))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = S
	mB = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = int32(int64(mB&di<<(uint(br)%32)) | int64(gI))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = ai
	gK = base.B2i32(gJ&255 != 0) | gG
	gL = gF - 1
	if gL != 0 {
		bq = bq + 12
		br = br + gE
		gF = gL
		gG = gK
		gH = S
		gI = ai
		goto dT
	}
	if gK&1 != 0 {
		goto du
	}
	goto P
dc:
	gC = gB - 1
	if gC != 0 {
		dh = dh + 12
		gB = gC
		goto db
	}
	goto dO
dP:
	gE = 8
	goto dQ
dR:
	di = 255
	goto dS
dv:
	mH = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+20))
	m.StepsLeft = b - 1
	mJ = Fn3887(m, mI, 8485360, 17)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, mJ)
	a = m.M
	b = m.StepsLeft
	mK = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = mK
	goto dw
dU:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2
	g8 = d + 16
	nF = *(*int32)(unsafe.Add(a, uint32(k)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+96))
	m.StepsLeft = b - 1
	m.T0[nG].(func(*base.Module, int32, int32, int32))(m, k, bw, g8)
	a = m.M
	b = m.StepsLeft
	nH = *(*int32)(unsafe.Add(a, uint32(d)+152))
	nI = *(*int32)(unsafe.Add(a, uint32(k)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+188))
	m.StepsLeft = b - 1
	m.T0[nJ].(func(*base.Module, int32, int32))(m, k, nH)
	a = m.M
	b = m.StepsLeft
	nK = *(*int32)(unsafe.Add(a, uint32(k)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+28))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32, int32))(m, k, g8)
	a = m.M
	b = m.StepsLeft
	goto O
dK:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if ny != 1 {
		goto dL
	}
	g4 = 65535
	by = S
	bz = base.B2i32(S&g4 != g4)
	goto N
dJ:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if nx != 0 {
		goto dV
	}
	dr = 65535
dW:
	g3 = dr & S
	by = g3
	bz = base.B2i32(g3 != dr)
	goto N
dI:
	nk = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	m.StepsLeft = b - 1
	bw = Fn11151(m, nk, 128, 8398136)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 != 0 {
		goto dX
	}
dY:
	nl = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	g1 = *(*int32)(unsafe.Add(a, uint32(nm)))
	oP = *(*int64)(unsafe.Add(a, uint32(g1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(g1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = oQ
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(hD == 0) == 0 {
		goto d0
	}
	hE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if hE == 0 {
		goto d1
	}
	bx = base.I32_wrap_i64(base.I64_ctz(hE)) | 64
d2:
	nn = *(*int32)(unsafe.Add(a, uint32(bw)))
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(bx+nn)+4)) = uint8(no)
	g2 = d + 16 + int32(uint32(bx)>>3)&12
	np = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = np & base.I32_rotl(int32(-2), bx)
	goto dZ
dx:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+136))
	mM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gN = 1
	gO = Z - gN
	mN = base.B2i32(Z < 0)
	if Z < 0 {
		goto d3
	}
	gP = ax + gO
d4:
	mO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if mO&3 != 0 {
		goto d5
	}
	gQ = 20
d6:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(Q+gQ))))
	if Z < 0 {
		goto d7
	}
	dk = gO + mP
d8:
	if dk == -2147483648 {
		goto d9
	}
	gR = dk
ea:
	mQ = *(*int32)(unsafe.Add(a, uint32(k)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+204))
	m.StepsLeft = b - 1
	m.T0[mR].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, k, Z, mM, (ms^-1)&gN, ax, gR)
	a = m.M
	b = m.StepsLeft
	mS = *(*int32)(unsafe.Add(a, uint32(l)))
	gS = mS
	goto dy
d3:
	gP = Z
	goto d4
d5:
	gQ = 19
	goto d6
d7:
	dk = Z
	goto d8
d9:
	gR = gP
	goto ea
dz:
	gU = 19
	goto dA
dB:
	mW = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if mW != 1 {
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+20))
	m.StepsLeft = b - 1
	mZ = Fn3887(m, mY, 8495290, 40)
	a = m.M
	b = m.StepsLeft
	dq = mZ
	goto M
dC:
	m.StepsLeft = b - 1
	m1 = Fn2612(m, bs, 20)
	a = m.M
	b = m.StepsLeft
	do = m1
	goto dE
dF:
	na = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if na != 1 {
		goto d
	}
	nb = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+20))
	m.StepsLeft = b - 1
	nd = Fn3887(m, nc, 8469354, 39)
	a = m.M
	b = m.StepsLeft
	dq = nd
	goto M
dG:
	dp = 255
	goto dH
dX:
	base.MemoryFill(m, gZ+4, int32(0), g0)
	goto dY
d1:
	nq = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if nq != 0 {
		goto eb
	}
ec:
	hF = 0
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = hF
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = hF
	if w == ah {
		goto dU
	}
	nu = *(*int32)(unsafe.Add(a, uint32(k)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+96))
	m.StepsLeft = b - 1
	m.T0[nv].(func(*base.Module, int32, int32, int32))(m, k, bw, g)
	a = m.M
	b = m.StepsLeft
	nw = 257
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(nw)
	goto j
d0:
	bx = base.I32_wrap_i64(base.I64_ctz(hD))
	goto d2
eb:
	nr = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+20))
	m.StepsLeft = b - 1
	nt = Fn3887(m, ns, 8514675, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, nt)
	a = m.M
	b = m.StepsLeft
	goto ec
dV:
	dr = 255
	goto dW
ed:
	nD = *(*int32)(unsafe.Add(a, uint32(g5)+32))
	m.StepsLeft = b - 1
	m.T0[nD].(func(*base.Module, int32, int32, int32))(m, k, ai, g)
	a = m.M
	b = m.StepsLeft
	nE = 257
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(nE)
	goto j
dM:
	g5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if bz == 0 {
		goto ed
	}
	nz = *(*int32)(unsafe.Add(a, uint32(g5)+36))
	m.StepsLeft = b - 1
	m.T0[nz].(func(*base.Module, int32, int32, int32, int32))(m, k, ai, by, g)
	a = m.M
	b = m.StepsLeft
	nA = 257
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(nA)
	goto j
dN:
	nB = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32, int32, int32, int32))(m, k, ai, by, g7)
	a = m.M
	b = m.StepsLeft
	goto O
de:
	hb = ha - 1
	if hb != 0 {
		ds = ds + 12
		ha = hb
		goto dd
	}
	goto o
dq:
	*(*uint16)(unsafe.Add(a, uint32(d)+140)) = uint16(bl)
	goto dr
ds:
	dt = 0
	hd = da
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c8)))
	du = *(*int32)(unsafe.Add(a, uint32(nT+dt)))
	nU = *(*int32)(unsafe.Add(a, uint32(du)+4))
	switch nU {
	case 0:
		he = 192
		goto Q
	case 1:
		goto ef
	default:
	}
eg:
	hf = hd - 1
	if hf != 0 {
		dt = dt + 4
		hd = hf
		goto ee
	}
	goto dt
Q:
	nV = *(*int32)(unsafe.Add(a, uint32(du)))
	nW = *(*int32)(unsafe.Add(a, uint32(du)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(d)+152))
	nY = *(*int32)(unsafe.Add(a, uint32(A)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY+he)))
	m.StepsLeft = b - 1
	m.T0[nZ].(func(*base.Module, int32, int32, int32, int32))(m, A, nV, nW, nX)
	a = m.M
	b = m.StepsLeft
	goto eg
ef:
	he = 196
	goto Q
dh:
	*(*int64)(unsafe.Add(a, uint32(C)+136)) = -2
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	hx = C + 136
	hy = 1
	hz = 0
	if hz <= dz {
		goto eh
	}
	hA = hz
ei:
	n8 = *(*int32)(unsafe.Add(a, uint32(o)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+204))
	m.StepsLeft = b - 1
	m.T0[n9].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, o, dz, hx, hy, dy, dz+hA)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(bA)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(o)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+188))
	m.StepsLeft = b - 1
	m.T0[od].(func(*base.Module, int32, int32))(m, o, ob+16)
	a = m.M
	b = m.StepsLeft
	oe = *(*int32)(unsafe.Add(a, uint32(o)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+28))
	m.StepsLeft = b - 1
	m.T0[of].(func(*base.Module, int32, int32))(m, o, hx)
	a = m.M
	b = m.StepsLeft
	og = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(o)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+188))
	m.StepsLeft = b - 1
	m.T0[oi].(func(*base.Module, int32, int32))(m, o, og)
	a = m.M
	b = m.StepsLeft
	aj = dx
	ak = C
	goto c
eh:
	hA = dy - hy
	goto ei
}
func Fn6140(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jo, g, jp, h, jq, c5, O, jr, js, c6, jt, ju, jv, jw, k, c7 int32
	var jx, jy, c8, jz, jA, jB, jC, jD, jE, jF, c9, jG, jH, as, da, db int32
	var dc, bw, jI, bx, jJ, jK, dd, jL, jM, de, jN, df, at, dg, jO, dh int32
	var di, dj, dk, jP, i, dl, P, jQ, jR, dm, jS, jT, jU, jV, l, dn int32
	var jW, jX, do, jY, jZ, j0, j1, j2, j3, j4, j5, j6, au, dp, dq, dr int32
	var by, j7, ds, j8, av, bz, dt, du, j9, dv, f, e, b, ka, kb, bA int32
	var dw, dx, dy, kc, kd, ke, dz, dA, dB, kf, kg, dC, Q, kh, ki, dD int32
	var kj, kk, kl, km, n, dE, kn, ko, dF, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, aw, dG, dH, dI, bB, ky, dJ, kz, dK, kA, bC, bD, kB, dL int32
	var R, kC, kD, dM, kE, kF, kG, kH, o, dN, kI, kJ, dO, kK, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, ax, dP, dQ, dR, bE, kT, dS, kU, dT, kV int32
	var bF, bG, kW, kX, kY, dU, dV, dW, kZ, k0, dX, S, k1, k2, dY, k3 int32
	var k4, k5, k6, p, dZ, k7, k8, d0, k9, la, lb, lc, ld, le, lf, lg int32
	var lh, ay, d1, d2, d3, bH, li, d4, lj, d5, lk, bI, bJ, ll, d6, T int32
	var lm, ln, d7, lo, lp, lq, lr, q, d8, ls, lt, d9, lu, lv, lw, lx int32
	var ly, lz, lA, lB, lC, az, ea, eb, ec, bK, lD, ed, lE, ee, lF, bL int32
	var bM, lG, lH, lI, ef, eg, eh, lJ, lK, ei, U, lL, lM, ej, lN, lO int32
	var lP, lQ, r, ek, lR, lS, el, lT, lU, lV, lW, lX, lY, lZ, l2, l3 int32
	var aA, em, en, eo, bN, l4, ep, l5, eq, l6, er, bO, bP, es, l7, et int32
	var V, l8, l9, eu, ma, mb, mc, md, s, ev, me, mf, ew, mg, mh, mi int32
	var mj, mk, ml, mm, mn, mo, aB, ex, ey, ez, bQ, mp, eA, mq, eB, mr int32
	var eC, bR, bS, eD, ms, mt, mu, eE, eF, eG, mv, mw, eH, W, mx, my int32
	var eI, mz, mA, mB, mC, t, eJ, mD, mE, eK, mF, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, aC, eL, eM, eN, bT, mO, eO, mP, eP, mQ, eQ, bU, bV int32
	var eR, mR, eS, X, mS, mT, eT, mU, mV, mW, mX, u, eU, mY, mZ, eV int32
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, aD, eW, eX, eY, bW, m9, eZ int32
	var na, e0, nb, e1, bX, bY, e2, nc, nd, ne, e3, e4, e5, nf, ng, e6 int32
	var Y, nh, ni, e7, nj, nk, nl, nm, v, e8, nn, no, e9, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, aE, fa, fb, fc, bZ, ny, fd, nz, fe, nA int32
	var b0, b1, ff, nB, fg, Z, nC, nD, fh, nE, nF, nG, nH, w, fi, nI int32
	var nJ, fj, nK, nL, nM, nN, nO, nP, nQ, nR, nS, aF, fk, fl, fm, b2 int32
	var nT, fn, nU, fo, nV, b3, b4, fp, nW, nX, nY, fq, fr, fs, nZ, n0 int32
	var ft, aa, n1, n2, fu, n3, n4, n5, n6, x, fv, n7, n8, fw, n9, oa int32
	var ob, oc, od, oe, of, og, oh, aG, fx, fy, fz, b5, oi, fA, oj, fB int32
	var ok, b6, b7, fC, ol, fD, ab, om, on, fE, oo, op, oq, or, y, fF int32
	var os, ot, fG, ou, ov, ow, ox, oy, oz, oA, oB, oC, aH, fH, fI, fJ int32
	var b8, oD, fK, oE, fL, oF, b9, ca, fM, oG, oH, oI, fN, oJ, oK, fO int32
	var ac, oL, oM, fP, oN, oO, oP, oQ, z, fQ, oR, oS, fR, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, aI, fS, fT, fU, cb, o2, fV, o3, fW, o4 int32
	var cc, cd, fX, fY, ad, o5, o6, fZ, o7, o8, o9, pa, A, f0, pb, pc int32
	var f1, pd, pe, pf, pg, ph, pi, pj, pk, pl, aJ, f2, f3, f4, ce, pm int32
	var f5, pn, f6, po, cf, cg, f7, pp, pq, f8, pr, ps, f9, ae, pt, pu int32
	var ga, pv, pw, px, py, B, gb, pz, pA, gc, pB, pC, pD, pE, pF, pG int32
	var pH, pI, pJ, aK, gd, ge, gf, ch, pK, gg, pL, gh, pM, ci, cj, gi int32
	var gj, af, pN, pO, gk, pP, pQ, pR, pS, C, gl, pT, pU, gm, pV, pW int32
	var pX, pY, pZ, p0, p1, p2, p3, aL, gn, gp, gq, ck, p4, gr, p5, gs int32
	var p6, cl, cm, gt, p7, p8, gu, gv, gw, p9, qa, gx, ag, qb, qc, gy int32
	var qd, qe, qf, qg, D, gz, qh, qi, gA, qj, qk, ql, qm, qn, qo, qp int32
	var qq, qr, aM, gB, gC, gD, cn, qs, gE, qt, gF, qu, co, cp, qv, gG int32
	var ah, qw, qx, gH, qy, qz, qA, qB, E, gI, qC, qD, gJ, qE, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, aN, gK, gL, gM, cq, qN, gN, qO, gO, qP int32
	var cr, cs, qQ, qR, qS, gP, bl, ct, qT, qU, qV, gQ, ai, qW, qX, gR int32
	var qY, qZ, q0, q1, F, gS, q2, q3, gT, q4, q5, q6, q7, q8, q9, ra int32
	var rb, rc, aO, gU, gV, gW, cu, rd, gX, re, gY, rf, cv, cw, gZ, g0 int32
	var aj, rg, rh, g1, ri, rj, rk, rl, G, g2, rm, rn, g3, ro, rp, rq int32
	var rr, rs, rt, ru, rv, rw, aP, g4, g5, g6, cx, rx, g7, ry, g8, rz int32
	var cy, cz, g9, rA, rB, ha, bm, cA, rC, rD, rE, hb, ak, rF, rG, hc int32
	var rH, rI, rJ, rK, H, hd, rL, rM, he, rN, rO, rP, rQ, rR, rS, rT int32
	var rU, rV, aQ, hf, hg, hh, cB, rW, hi, rX, hj, rY, cC, cD, hk, hl int32
	var al, rZ, r0, hm, r1, r2, r3, r4, I, hn, r5, r6, ho, r7, r8, r9 int32
	var sa, sb, sc, sd, se, sf, aR, hp, hq, hr, cE, sg, hs, sh, ht, si int32
	var cF, cG, hu, sj, sk, hv, aS, am, aT, hw, hx, hy, cH, hz, hA, hB int32
	var hC, j, hD, J, hE, hF, hG, hH, hI, sl, sm, hJ, an, sn, so, hK int32
	var sp, sq, sr, ss, K, hL, st, su, hM, sv, sw, sx, sy, sz, sA, sB int32
	var sC, sD, aU, hN, hO, hP, cI, sE, hQ, sF, hR, hS, cJ, cK, hT, hU int32
	var hV, hW, hX, cL, cM, hY, hZ, h0, h1, h2, ao, sG, sH, h3, sI, sJ int32
	var sK, sL, L, h4, sM, sN, h5, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var aV, h6, h7, h8, cN, sX, h9, sY, ia, ib, cO, cP, ic, id, ie, ig int32
	var ih, cQ, cR, ii, ij, ik, il, sZ, cS, s0, s1 int32
	var im, in, io, aW, ip, iq, ir, aX, aY, cT, is, it, iu, iv, aZ, a0 int64
	var cU, iw, ix, iy, iz, a1, a2, cV, iA, iB, iC, iD, a3, a4, cW, iE int64
	var iF, iG, iH, a5, a6, cX, iI, iJ, iK, iL, a7, a8, cY, iM, iN, iO int64
	var iP, bn, bo, iQ, iR, iS, iT, bp, bq, iU, iV, iW, iX, a9, ba, cZ int64
	var iY, iZ, i0, i1, ap, i2, i3, s2, bb, br, i4, i5, s3, i6, i7, s4 int64
	var bc, i8, i9, s5, bs, ja, jb, s6, jc, jd, s7, aq, bt, bu, je, jf int64
	var c0, jg, jh, c1, d, ji int64
	var jj, s8, N, ar, bv, jk, jl, jm, jn, bd, be, bf, bg, bh, bi, c2 float64
	var bj, s9, ta, bk, c3 float64
	var c4, tb, tc float32
	jo = m.G0
	g = jo - 32
	m.G0 = g
	jp = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(jp-8)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = jq
	c5 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if c5 != 0 {
		at = c5
		goto J
	}
	O = 0
	jr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(jr-16))))
	if js&8 != 0 {
		k = O
		goto d
	}
	im = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if im&-4294967296 == -515396075520 {
		k = O
		goto d
	}
	c6 = base.I32_wrap_i64(im)
	if c6 == 0 {
		k = O
		goto d
	}
	in = *(*int64)(unsafe.Add(a, uint32(c6+40)))
	if base.B2i32(in&8 == 0) == 0 {
		goto Q
	}
	if in&16 == 0 {
		k = O
		goto d
	}
	jt = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if jt != 0 {
		k = O
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if ju != 0 {
		k = O
		goto d
	}
	jv = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if jv != 0 {
		k = 1
		goto d
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	k = base.B2i32(jw != 0)
d:
	c7 = k
R:
	if c7 == 0 {
		goto S
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jL = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(jL-16))))
	if jM&8 != 0 {
		goto F
	}
	io = *(*int64)(unsafe.Add(a, uint32(dd+16)))
	if io&-4294967296 == -515396075520 {
		goto F
	}
	de = base.I32_wrap_i64(io)
	if de == 0 {
		goto F
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(de+40))))
	if jN&8 != 0 {
		df = 602
		goto T
	}
F:
	df = 605
T:
	m.StepsLeft = c - 1
	Fn11038(m, l0, df, 0, 1)
	a = m.M
	c = m.StepsLeft
	cS = 0
K:
	s0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s1
	m.G0 = g + 32
	m.StepsLeft = c
	return cS
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cS = 1
	goto K
J:
	dg = at - 1
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(jO) < 2 {
		dv = dg
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	ip = aW & -4294967296
	if ip == -541165879296 {
		goto U
	}
	if uint64(aW) < 18446743528248705024 {
		goto V
	}
	if ip != -489626271744 {
		goto M
	}
	di = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aW))))
	if di&2048 == 0 {
		goto M
	}
	jj = base.F64_convert_i32_u(int32(uint32(di) >> 16))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = jj
	bv = jj
N:
	jk = base.F64_convert_i32_u(dg)
	if base.F64_lt(jk, bv) != 0 {
		goto W
	}
	jl = bv
X:
	jn = jl
Y:
	i = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if dl == 0 {
		goto Z
	}
	av = dl
aa:
	bz = base.I32_trunc_sat_f64_u(jn)
	if uint32(at) <= uint32(av) {
		dv = bz
		goto L
	}
	if av == 0 {
		goto D
	}
	dt = av - 1
	if uint32(dt) < uint32(bz) {
		goto ab
	}
	du = bz
ac:
	f = av
	e = du
ad:
	b = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ka = *(*int32)(unsafe.Add(a, uint32(b)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	bA = *(*int32)(unsafe.Add(a, uint32(kb)))
	dw = 25494368
	if uint32(bA) < uint32(dw) {
		goto ae
	}
	dx = dw
af:
	if uint32(bA) < 25494080 {
		goto ag
	}
	dy = dx
ah:
	kc = base.I32_div_s(bA-dy, int32(24))
	switch kc {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto aq
	case 9:
		goto ar
	case 10:
		goto as
	case 11:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c7 = 1
	goto R
S:
	jx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx-16))))
	if jy&8 == 0 {
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	jz = *(*int32)(unsafe.Add(a, uint32(c8)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	if jB != 25489056 {
		goto H
	}
	jC = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if jC == 0 {
		goto H
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c8+16)))
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jD)+8))))
	jF = *(*int32)(unsafe.Add(a, uint32(h+32)))
	c9 = jE - jF
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	as = *(*int32)(unsafe.Add(a, uint32(jH)))
	if base.B2i32(uint32(as) < 25493792)|base.B2i32(25494656 <= uint32(as)) != 0 {
		goto au
	}
	da = 25494368
	if uint32(as) < uint32(da) {
		goto av
	}
	db = da
aw:
	if uint32(as) < 25494080 {
		goto ax
	}
	dc = db
ay:
	bw = base.I32_div_s(as-dc, int32(24))
	if base.B2i32(14 < uint32(bw))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bw)%32))&1 == 0) != 0 {
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[205])))
	bx = jI
aA:
	jJ = base.I32_div_u_s(c9, bx)
	if uint32(bx) <= uint32(c9) {
		at = jJ
		goto J
	}
H:
	jK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(jK-16))) = -536870912001
	goto G
az:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bx = 1
	goto aA
av:
	db = 25494080
	goto aw
ax:
	dc = 25493792
	goto ay
L:
	f = at
	e = dv
	goto ad
D:
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(j9-16))) = -536870912001
	goto G
aB:
	jm = base.F64_add(ar, base.F64_convert_i32_u(at))
	if base.F64_lt(jm, float64(0)) != 0 {
		goto D
	}
	jn = jm
	goto Y
I:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ar
	if base.F64_ge(ar, float64(0)) == 0 {
		goto aB
	}
	bv = ar
	goto N
U:
	ar = base.F64_convert_i32_s(base.I32_wrap_i64(aW))
	goto I
aC:
	ar = base.F64_add(base.F64_trunc(N), float64(0))
	goto I
V:
	N = base.F64_reinterpret_i64(aW)
aD:
	if base.F64_ne(N, float64(0)) != 0 {
		goto aE
	}
aF:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = float64(0)
	bv = float64(0)
	goto N
M:
	dj = 0
	dk = 8
	m.StepsLeft = c - 1
	jP = Fn1672(m, l0, dh+dk, g+dk)
	a = m.M
	c = m.StepsLeft
	if jP == dj {
		cS = dj
		goto K
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	N = s8
	goto aD
aE:
	if uint64(base.I64_reinterpret_f64(N)&9223372036854775807) < 9218868437227405312 {
		goto aC
	}
	if base.F64_eq(N, N) != 0 {
		ar = N
		goto I
	}
	goto aF
W:
	jl = jk
	goto X
Z:
	P = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ-16))))
	if jR&8 != 0 {
		l = P
		goto e
	}
	iq = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if iq&-4294967296 == -515396075520 {
		l = P
		goto e
	}
	dm = base.I32_wrap_i64(iq)
	if dm == 0 {
		l = P
		goto e
	}
	ir = *(*int64)(unsafe.Add(a, uint32(dm+40)))
	if base.B2i32(ir&8 == 0) == 0 {
		goto aG
	}
	if ir&16 == 0 {
		l = P
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if jS != 0 {
		l = P
		goto e
	}
	jT = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if jT != 0 {
		l = P
		goto e
	}
	jU = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if jU != 0 {
		l = 1
		goto e
	}
	jV = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	l = base.B2i32(jV != 0)
e:
	dn = l
aH:
	if dn != 0 {
		goto D
	}
	jW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(jW-16))))
	if jX&8 == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(i+16)))
	jY = *(*int32)(unsafe.Add(a, uint32(do)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if j0 != 25489056 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if j1 == 0 {
		goto D
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(do+16)))
	j3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j2)+8))))
	j4 = *(*int32)(unsafe.Add(a, uint32(i+32)))
	j5 = *(*int32)(unsafe.Add(a, uint32(i)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	au = *(*int32)(unsafe.Add(a, uint32(j6)))
	if base.B2i32(uint32(au) < 25493792)|base.B2i32(25494656 <= uint32(au)) != 0 {
		goto aI
	}
	dp = 25494368
	if uint32(au) < uint32(dp) {
		goto aJ
	}
	dq = dp
aK:
	if uint32(au) < 25494080 {
		goto aL
	}
	dr = dq
aM:
	by = base.I32_div_s(au-dr, int32(24))
	if base.B2i32(14 < uint32(by))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(by)%32))&1 == 0) != 0 {
		goto aN
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[205])))
	ds = j7
aO:
	j8 = base.I32_div_u_s(j3-j4, ds)
	av = j8
	goto aa
aG:
	dn = 1
	goto aH
aN:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ds = 1
	goto aO
aJ:
	dq = 25494080
	goto aK
aL:
	dr = 25493792
	goto aM
ab:
	du = dt
	goto ac
b:
	sZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < 2147483648 {
		goto aP
	}
	ji = base.I64_reinterpret_f64(base.F64_convert_i64_u(d))
aQ:
	*(*int64)(unsafe.Add(a, uint32(sZ-16))) = ji
	goto G
aR:
	d = base.I64_extend_i32_u(0 - cM)
	goto b
at:
	aq = -1
	sj = *(*int32)(unsafe.Add(a, uint32(l1)))
	sk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if sk != 0 {
		goto aS
	}
	hv = 8637704
aT:
	bt = *(*int64)(unsafe.Add(a, uint32(hv)))
	if 18446743536838639615 < uint64(bt) {
		d = aq
		goto b
	}
	if uint64(bt) < 18446743528248705024 {
		goto aU
	}
	c3 = base.F64_convert_i32_s(base.I32_wrap_i64(bt))
aV:
	bu = base.I64_reinterpret_f64(c3)
	aS = base.I32_wrap_i64(int64(uint64(bu)>>48)) & 32768
	am = base.I32_wrap_i64(int64(uint64(bu) >> 32))
	aT = am & 2147483647
	if 2146435072 <= uint32(aT) {
		goto aW
	}
	if 1089470464 <= uint32(aT) {
		goto aX
	}
	hx = base.I32_wrap_i64(bu)
	if 1058013184 <= uint32(aT) {
		goto aY
	}
	if uint32(aT) < 1046478848 {
		j = aS
		goto E
	}
	cH = am&1048575 | 1048576
	hz = int32(uint32(aT) >> 20)
	hA = 1018 - hz
	hB = int32(uint32(cH) >> (uint(1019-hz) % 32))
	hC = -1
	j = int32(uint32(cH)>>(uint(hA)%32))&(hB|base.B2i32(cH&int32(int64(hC<<(uint(hA)%32))^int64(hC))|hx != 0))&1 + (hB | aS)
E:
	hD = j << 16 & -2147483648
	J = j & 32767
	if J != 0 {
		goto aZ
	}
	hI = hD
a0:
	if base.F64_ne(c3, base.F64_reinterpret_i64(base.I64_extend_i32_u(hI)<<32)) != 0 {
		d = aq
		goto b
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl-16))))
	if sm&8 != 0 {
		goto a1
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if h2 != 0 {
		goto a2
	}
	ao = 0
	sG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(sG-16))))
	if sH&8 != 0 {
		L = ao
		goto f
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if jg&-4294967296 == -515396075520 {
		L = ao
		goto f
	}
	h3 = base.I32_wrap_i64(jg)
	if h3 == 0 {
		L = ao
		goto f
	}
	jh = *(*int64)(unsafe.Add(a, uint32(h3+40)))
	if base.B2i32(jh&8 == 0) == 0 {
		goto a3
	}
	if jh&16 == 0 {
		L = ao
		goto f
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if sI != 0 {
		L = ao
		goto f
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if sJ != 0 {
		L = ao
		goto f
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if sK != 0 {
		L = 1
		goto f
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	L = base.B2i32(sL != 0)
f:
	h4 = L
a4:
	if h4 != 0 {
		goto a
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(sM-16))))
	if sN&8 == 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	sO = *(*int32)(unsafe.Add(a, uint32(h5)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	if sQ != 25489056 {
		goto a
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if sR == 0 {
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(h5+16)))
	sT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sS)+8))))
	sU = *(*int32)(unsafe.Add(a, uint32(b+32)))
	sV = *(*int32)(unsafe.Add(a, uint32(b)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	aV = *(*int32)(unsafe.Add(a, uint32(sW)))
	if base.B2i32(uint32(aV) < 25493792)|base.B2i32(25494656 <= uint32(aV)) != 0 {
		goto a5
	}
	h6 = 25494368
	if uint32(aV) < uint32(h6) {
		goto a6
	}
	h7 = h6
a7:
	if uint32(aV) < 25494080 {
		goto a8
	}
	h8 = h7
a9:
	cN = base.I32_div_s(aV-h8, int32(24))
	if base.B2i32(14 < uint32(cN))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cN)%32))&1 == 0) != 0 {
		goto ba
	}
	sX = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[205])))
	h9 = sX
bb:
	sY = base.I32_div_u_s(sT-sU, h9)
	ia = sY
bc:
	if uint32(ia) < uint32(f) {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if J != 0 {
		goto bd
	}
	cQ = ib + e<<1
	cR = 0 - e
	c1 = base.I64_extend_i32_u(e)
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	ij = ii & 32767
	if ij == 0 {
		goto bf
	}
	if base.B2i32(ii == j&65535)&base.B2i32(uint32(ij) < 31745) == 0 {
		goto bg
	}
	d = base.I64_extend_i32_u(0 - cR)
	goto b
as:
	bc = -1
	rA = *(*int32)(unsafe.Add(a, uint32(l1)))
	rB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if rB != 0 {
		goto bh
	}
	ha = 8637704
bi:
	i8 = *(*int64)(unsafe.Add(a, uint32(ha)))
	if i8&-4294967296 != -493921239040 {
		d = bc
		goto b
	}
	bm = base.I32_wrap_i64(i8)
	cA = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if 2 < uint32(cA) {
		d = bc
		goto b
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if rC&8 != 0 {
		d = bc
		goto b
	}
	if cA == 0 {
		bs = 0
		goto O
	}
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(bm)+8)))
	if cA != 2 {
		bs = i9
		goto O
	}
	s5 = int64(*(*uint32)(unsafe.Add(a, uint32(bm)+12)))
	bs = s5<<32 | i9
O:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(rD-16))))
	if rE&8 != 0 {
		goto bj
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hl != 0 {
		goto bk
	}
	al = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(rZ-16))))
	if r0&8 != 0 {
		I = al
		goto g
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if jc&-4294967296 == -515396075520 {
		I = al
		goto g
	}
	hm = base.I32_wrap_i64(jc)
	if hm == 0 {
		I = al
		goto g
	}
	jd = *(*int64)(unsafe.Add(a, uint32(hm+40)))
	if base.B2i32(jd&8 == 0) == 0 {
		goto bl
	}
	if jd&16 == 0 {
		I = al
		goto g
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if r1 != 0 {
		I = al
		goto g
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if r2 != 0 {
		I = al
		goto g
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if r3 != 0 {
		I = 1
		goto g
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	I = base.B2i32(r4 != 0)
g:
	hn = I
bm:
	if hn != 0 {
		goto a
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(r5-16))))
	if r6&8 == 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b+16)))
	r7 = *(*int32)(unsafe.Add(a, uint32(ho)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	if r9 != 25489056 {
		goto a
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if sa == 0 {
		goto a
	}
	sb = *(*int32)(unsafe.Add(a, uint32(ho+16)))
	sc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sb)+8))))
	sd = *(*int32)(unsafe.Add(a, uint32(b+32)))
	se = *(*int32)(unsafe.Add(a, uint32(b)))
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	aR = *(*int32)(unsafe.Add(a, uint32(sf)))
	if base.B2i32(uint32(aR) < 25493792)|base.B2i32(25494656 <= uint32(aR)) != 0 {
		goto bn
	}
	hp = 25494368
	if uint32(aR) < uint32(hp) {
		goto bo
	}
	hq = hp
bp:
	if uint32(aR) < 25494080 {
		goto bq
	}
	hr = hq
br:
	cE = base.I32_div_s(aR-hr, int32(24))
	if base.B2i32(14 < uint32(cE))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cE)%32))&1 == 0) != 0 {
		goto bs
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cE<<2)+uint32(_consts[205])))
	hs = sg
bt:
	sh = base.I32_div_u_s(sc-sd, hs)
	ht = sh
bu:
	if uint32(ht) < uint32(f) {
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cF = e + 1
	cG = si + e<<3
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cF == 0 {
		d = bc
		goto b
	}
	hu = cF - 1
	s7 = *(*int64)(unsafe.Add(a, uint32(cG)))
	if bs != s7 {
		cF = hu
		cG = cG - 8
		goto bv
	}
	d = base.I64_extend_i32_u(hu)
	goto b
ar:
	ap = -1
	qR = *(*int32)(unsafe.Add(a, uint32(l1)))
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if qS != 0 {
		goto bw
	}
	gP = 8637704
bx:
	i2 = *(*int64)(unsafe.Add(a, uint32(gP)))
	if i2&-4294967296 != -493921239040 {
		d = ap
		goto b
	}
	bl = base.I32_wrap_i64(i2)
	ct = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if 2 < uint32(ct) {
		d = ap
		goto b
	}
	if ct == 0 {
		goto by
	}
	i3 = int64(*(*uint32)(unsafe.Add(a, uint32(bl)+8)))
	if ct == 2 {
		goto bz
	}
	bb = i3
bA:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if qT&8 != 0 {
		goto bB
	}
	if bb < 0 {
		d = ap
		goto b
	}
	br = bb
P:
	qU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(qU-16))))
	if qV&8 != 0 {
		goto bC
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if g0 != 0 {
		goto bD
	}
	aj = 0
	rg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(rg-16))))
	if rh&8 != 0 {
		G = aj
		goto h
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if i6&-4294967296 == -515396075520 {
		G = aj
		goto h
	}
	g1 = base.I32_wrap_i64(i6)
	if g1 == 0 {
		G = aj
		goto h
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(g1+40)))
	if base.B2i32(i7&8 == 0) == 0 {
		goto bE
	}
	if i7&16 == 0 {
		G = aj
		goto h
	}
	ri = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ri != 0 {
		G = aj
		goto h
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if rj != 0 {
		G = aj
		goto h
	}
	rk = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if rk != 0 {
		G = 1
		goto h
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	G = base.B2i32(rl != 0)
h:
	g2 = G
bF:
	if g2 != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(rm-16))))
	if rn&8 == 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ro = *(*int32)(unsafe.Add(a, uint32(g3)))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	if rq != 25489056 {
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if rr == 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(g3+16)))
	rt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rs)+8))))
	ru = *(*int32)(unsafe.Add(a, uint32(b+32)))
	rv = *(*int32)(unsafe.Add(a, uint32(b)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	aP = *(*int32)(unsafe.Add(a, uint32(rw)))
	if base.B2i32(uint32(aP) < 25493792)|base.B2i32(25494656 <= uint32(aP)) != 0 {
		goto bG
	}
	g4 = 25494368
	if uint32(aP) < uint32(g4) {
		goto bH
	}
	g5 = g4
bI:
	if uint32(aP) < 25494080 {
		goto bJ
	}
	g6 = g5
bK:
	cx = base.I32_div_s(aP-g6, int32(24))
	if base.B2i32(14 < uint32(cx))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cx)%32))&1 == 0) != 0 {
		goto bL
	}
	rx = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[205])))
	g7 = rx
bM:
	ry = base.I32_div_u_s(rt-ru, g7)
	g8 = ry
bN:
	if uint32(g8) < uint32(f) {
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cy = e + 1
	cz = rz + e<<3
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cy == 0 {
		d = ap
		goto b
	}
	g9 = cy - 1
	s4 = *(*int64)(unsafe.Add(a, uint32(cz)))
	if br != s4 {
		cy = g9
		cz = cz - 8
		goto bO
	}
	d = base.I64_extend_i32_u(g9)
	goto b
aq:
	a9 = -1
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	p8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p8 != 0 {
		goto bP
	}
	gu = 8637704
bQ:
	ba = *(*int64)(unsafe.Add(a, uint32(gu)))
	if 18446743536838639615 < uint64(ba) {
		d = a9
		goto b
	}
	if 18446743532543672320 <= uint64(ba) {
		goto bR
	}
	bk = base.F64_reinterpret_i64(ba)
	gv = 0
	if base.B2i32(base.F64_ge(bk, float64(-9.223372036854776e+18)) == gv)|base.B2i32(9218868437227405311 < uint64(ba&9223372036854775807))|(base.B2i32(base.F64_le(bk, float64(9.223372036854775e+18)) == gv)|base.F64_ne(bk, base.F64_trunc(bk))) != 0 {
		d = a9
		goto b
	}
	cZ = base.I64_trunc_sat_f64_s(bk)
bS:
	if 255 < uint64(cZ) {
		d = a9
		goto b
	}
	gw = base.I32_wrap_i64(cZ)
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9-16))))
	if qa&8 != 0 {
		goto bT
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gG != 0 {
		goto bU
	}
	ah = 0
	qw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(qw-16))))
	if qx&8 != 0 {
		E = ah
		goto i
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if i0&-4294967296 == -515396075520 {
		E = ah
		goto i
	}
	gH = base.I32_wrap_i64(i0)
	if gH == 0 {
		E = ah
		goto i
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(gH+40)))
	if base.B2i32(i1&8 == 0) == 0 {
		goto bV
	}
	if i1&16 == 0 {
		E = ah
		goto i
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if qy != 0 {
		E = ah
		goto i
	}
	qz = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if qz != 0 {
		E = ah
		goto i
	}
	qA = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if qA != 0 {
		E = 1
		goto i
	}
	qB = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	E = base.B2i32(qB != 0)
i:
	gI = E
bW:
	if gI != 0 {
		goto a
	}
	qC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC-16))))
	if qD&8 == 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	qE = *(*int32)(unsafe.Add(a, uint32(gJ)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	if qG != 25489056 {
		goto a
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if qH == 0 {
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(gJ+16)))
	qJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qI)+8))))
	qK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	qL = *(*int32)(unsafe.Add(a, uint32(b)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	aN = *(*int32)(unsafe.Add(a, uint32(qM)))
	if base.B2i32(uint32(aN) < 25493792)|base.B2i32(25494656 <= uint32(aN)) != 0 {
		goto bX
	}
	gK = 25494368
	if uint32(aN) < uint32(gK) {
		goto bY
	}
	gL = gK
bZ:
	if uint32(aN) < 25494080 {
		goto b0
	}
	gM = gL
b1:
	cq = base.I32_div_s(aN-gM, int32(24))
	if base.B2i32(14 < uint32(cq))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cq)%32))&1 == 0) != 0 {
		goto b2
	}
	qN = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[205])))
	gN = qN
b3:
	qO = base.I32_div_u_s(qJ-qK, gN)
	gO = qO
b4:
	if uint32(gO) < uint32(f) {
		goto a
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cr = e + 1
b5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cr == 0 {
		d = a9
		goto b
	}
	cs = cr - 1
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(cs+qP))))
	if qQ != gw&255 {
		cr = cs
		goto b5
	}
	d = base.I64_extend_i32_u(cs)
	goto b
ap:
	bp = -1
	pp = *(*int32)(unsafe.Add(a, uint32(l1)))
	pq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if pq != 0 {
		goto b6
	}
	f8 = 8637704
b7:
	bq = *(*int64)(unsafe.Add(a, uint32(f8)))
	if 18446743536838639615 < uint64(bq) {
		d = bp
		goto b
	}
	if uint64(bq) < 18446743528248705024 {
		goto b8
	}
	bj = base.F64_convert_i32_s(base.I32_wrap_i64(bq))
b9:
	if base.F64_ne(bj, bj) != 0 {
		d = bp
		goto b
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(pr-16))))
	if ps&8 != 0 {
		goto ca
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gj != 0 {
		goto cb
	}
	af = 0
	pN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN-16))))
	if pO&8 != 0 {
		C = af
		goto j
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iW&-4294967296 == -515396075520 {
		C = af
		goto j
	}
	gk = base.I32_wrap_i64(iW)
	if gk == 0 {
		C = af
		goto j
	}
	iX = *(*int64)(unsafe.Add(a, uint32(gk+40)))
	if base.B2i32(iX&8 == 0) == 0 {
		goto cc
	}
	if iX&16 == 0 {
		C = af
		goto j
	}
	pP = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if pP != 0 {
		C = af
		goto j
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if pQ != 0 {
		C = af
		goto j
	}
	pR = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if pR != 0 {
		C = 1
		goto j
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	C = base.B2i32(pS != 0)
j:
	gl = C
cd:
	if gl != 0 {
		goto a
	}
	pT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(pT-16))))
	if pU&8 == 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b+16)))
	pV = *(*int32)(unsafe.Add(a, uint32(gm)))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	if pX != 25489056 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if pY == 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(gm+16)))
	p0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pZ)+8))))
	p1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	aL = *(*int32)(unsafe.Add(a, uint32(p3)))
	if base.B2i32(uint32(aL) < 25493792)|base.B2i32(25494656 <= uint32(aL)) != 0 {
		goto ce
	}
	gn = 25494368
	if uint32(aL) < uint32(gn) {
		goto cf
	}
	gp = gn
cg:
	if uint32(aL) < 25494080 {
		goto ch
	}
	gq = gp
ci:
	ck = base.I32_div_s(aL-gq, int32(24))
	if base.B2i32(14 < uint32(ck))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ck)%32))&1 == 0) != 0 {
		goto cj
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[205])))
	gr = p4
ck:
	p5 = base.I32_div_u_s(p0-p1, gr)
	gs = p5
cl:
	if uint32(gs) < uint32(f) {
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cl = e + 1
	cm = p6 + e<<3
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cl == 0 {
		d = bp
		goto b
	}
	gt = cl - 1
	ta = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_ne(bj, ta) != 0 {
		cl = gt
		cm = cm - 8
		goto cm
	}
	d = base.I64_extend_i32_u(gt)
	goto b
ao:
	bn = -1
	oH = *(*int32)(unsafe.Add(a, uint32(l1)))
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if oI != 0 {
		goto cn
	}
	fN = 8637704
co:
	bo = *(*int64)(unsafe.Add(a, uint32(fN)))
	if 18446743536838639615 < uint64(bo) {
		d = bn
		goto b
	}
	if uint64(bo) < 18446743528248705024 {
		goto cp
	}
	c2 = base.F64_convert_i32_s(base.I32_wrap_i64(bo))
cq:
	c4 = base.F32_demote_f64(c2)
	if base.F64_ne(c2, base.F64_promote_f32(c4)) != 0 {
		d = bn
		goto b
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(oJ-16))))
	if oK&8 != 0 {
		goto cr
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fY != 0 {
		goto cs
	}
	ad = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5-16))))
	if o6&8 != 0 {
		A = ad
		goto k
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iS&-4294967296 == -515396075520 {
		A = ad
		goto k
	}
	fZ = base.I32_wrap_i64(iS)
	if fZ == 0 {
		A = ad
		goto k
	}
	iT = *(*int64)(unsafe.Add(a, uint32(fZ+40)))
	if base.B2i32(iT&8 == 0) == 0 {
		goto ct
	}
	if iT&16 == 0 {
		A = ad
		goto k
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if o7 != 0 {
		A = ad
		goto k
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if o8 != 0 {
		A = ad
		goto k
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if o9 != 0 {
		A = 1
		goto k
	}
	pa = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	A = base.B2i32(pa != 0)
k:
	f0 = A
cu:
	if f0 != 0 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb-16))))
	if pc&8 == 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	pd = *(*int32)(unsafe.Add(a, uint32(f1)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	if pf != 25489056 {
		goto a
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if pg == 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(f1+16)))
	pi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ph)+8))))
	pj = *(*int32)(unsafe.Add(a, uint32(b+32)))
	pk = *(*int32)(unsafe.Add(a, uint32(b)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	aJ = *(*int32)(unsafe.Add(a, uint32(pl)))
	if base.B2i32(uint32(aJ) < 25493792)|base.B2i32(25494656 <= uint32(aJ)) != 0 {
		goto cv
	}
	f2 = 25494368
	if uint32(aJ) < uint32(f2) {
		goto cw
	}
	f3 = f2
cx:
	if uint32(aJ) < 25494080 {
		goto cy
	}
	f4 = f3
cz:
	ce = base.I32_div_s(aJ-f4, int32(24))
	if base.B2i32(14 < uint32(ce))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ce)%32))&1 == 0) != 0 {
		goto cA
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[205])))
	f5 = pm
cB:
	pn = base.I32_div_u_s(pi-pj, f5)
	f6 = pn
cC:
	if uint32(f6) < uint32(f) {
		goto a
	}
	po = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cf = e + 1
	cg = po + e<<2
cD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cf == 0 {
		d = bn
		goto b
	}
	f7 = cf - 1
	tc = *(*float32)(unsafe.Add(a, uint32(cg)))
	if base.F32_ne(tc, c4) != 0 {
		cf = f7
		cg = cg - 4
		goto cD
	}
	d = base.I64_extend_i32_u(f7)
	goto b
an:
	a7 = -1
	nX = *(*int32)(unsafe.Add(a, uint32(l1)))
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if nY != 0 {
		goto cE
	}
	fq = 8637704
cF:
	a8 = *(*int64)(unsafe.Add(a, uint32(fq)))
	if 18446743536838639615 < uint64(a8) {
		d = a7
		goto b
	}
	if 18446743532543672320 <= uint64(a8) {
		goto cG
	}
	bi = base.F64_reinterpret_i64(a8)
	fr = 0
	if base.B2i32(base.F64_ge(bi, float64(-9.223372036854776e+18)) == fr)|base.B2i32(9218868437227405311 < uint64(a8&9223372036854775807))|(base.B2i32(base.F64_le(bi, float64(9.223372036854775e+18)) == fr)|base.F64_ne(bi, base.F64_trunc(bi))) != 0 {
		d = a7
		goto b
	}
	cY = base.I64_trunc_sat_f64_s(bi)
cH:
	if 4294967295 < uint64(cY) {
		d = a7
		goto b
	}
	fs = base.I32_wrap_i64(cY)
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ-16))))
	if n0&8 != 0 {
		goto cI
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fD != 0 {
		goto cJ
	}
	ab = 0
	om = *(*int32)(unsafe.Add(a, uint32(b)+12))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(om-16))))
	if on&8 != 0 {
		y = ab
		goto l
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iO&-4294967296 == -515396075520 {
		y = ab
		goto l
	}
	fE = base.I32_wrap_i64(iO)
	if fE == 0 {
		y = ab
		goto l
	}
	iP = *(*int64)(unsafe.Add(a, uint32(fE+40)))
	if base.B2i32(iP&8 == 0) == 0 {
		goto cK
	}
	if iP&16 == 0 {
		y = ab
		goto l
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if oo != 0 {
		y = ab
		goto l
	}
	op = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if op != 0 {
		y = ab
		goto l
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if oq != 0 {
		y = 1
		goto l
	}
	or = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	y = base.B2i32(or != 0)
l:
	fF = y
cL:
	if fF != 0 {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(os-16))))
	if ot&8 == 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ou = *(*int32)(unsafe.Add(a, uint32(fG)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	if ow != 25489056 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ox == 0 {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(fG+16)))
	oz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oy)+8))))
	oA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	oB = *(*int32)(unsafe.Add(a, uint32(b)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	aH = *(*int32)(unsafe.Add(a, uint32(oC)))
	if base.B2i32(uint32(aH) < 25493792)|base.B2i32(25494656 <= uint32(aH)) != 0 {
		goto cM
	}
	fH = 25494368
	if uint32(aH) < uint32(fH) {
		goto cN
	}
	fI = fH
cO:
	if uint32(aH) < 25494080 {
		goto cP
	}
	fJ = fI
cQ:
	b8 = base.I32_div_s(aH-fJ, int32(24))
	if base.B2i32(14 < uint32(b8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(b8)%32))&1 == 0) != 0 {
		goto cR
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[205])))
	fK = oD
cS:
	oE = base.I32_div_u_s(oz-oA, fK)
	fL = oE
cT:
	if uint32(fL) < uint32(f) {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	b9 = e + 1
	ca = oF + e<<2
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b9 == 0 {
		d = a7
		goto b
	}
	fM = b9 - 1
	oG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if oG != fs {
		b9 = fM
		ca = ca - 4
		goto cU
	}
	d = base.I64_extend_i32_u(fM)
	goto b
am:
	a5 = -1
	nd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ne = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ne != 0 {
		goto cV
	}
	e3 = 8637704
cW:
	a6 = *(*int64)(unsafe.Add(a, uint32(e3)))
	if 18446743536838639615 < uint64(a6) {
		d = a5
		goto b
	}
	if 18446743532543672320 <= uint64(a6) {
		goto cX
	}
	bh = base.F64_reinterpret_i64(a6)
	e4 = 0
	if base.B2i32(base.F64_ge(bh, float64(-9.223372036854776e+18)) == e4)|base.B2i32(9218868437227405311 < uint64(a6&9223372036854775807))|(base.B2i32(base.F64_le(bh, float64(9.223372036854775e+18)) == e4)|base.F64_ne(bh, base.F64_trunc(bh))) != 0 {
		d = a5
		goto b
	}
	cX = base.I64_trunc_sat_f64_s(bh)
cY:
	if 4294967295 < uint64(cX+2147483648) {
		d = a5
		goto b
	}
	e5 = base.I32_wrap_i64(cX)
	nf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf-16))))
	if ng&8 != 0 {
		goto cZ
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fg != 0 {
		goto c0
	}
	Z = 0
	nC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC-16))))
	if nD&8 != 0 {
		w = Z
		goto m
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iK&-4294967296 == -515396075520 {
		w = Z
		goto m
	}
	fh = base.I32_wrap_i64(iK)
	if fh == 0 {
		w = Z
		goto m
	}
	iL = *(*int64)(unsafe.Add(a, uint32(fh+40)))
	if base.B2i32(iL&8 == 0) == 0 {
		goto c1
	}
	if iL&16 == 0 {
		w = Z
		goto m
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if nE != 0 {
		w = Z
		goto m
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if nF != 0 {
		w = Z
		goto m
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if nG != 0 {
		w = 1
		goto m
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	w = base.B2i32(nH != 0)
m:
	fi = w
c2:
	if fi != 0 {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI-16))))
	if nJ&8 == 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	nK = *(*int32)(unsafe.Add(a, uint32(fj)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	if nM != 25489056 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if nN == 0 {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(fj+16)))
	nP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nO)+8))))
	nQ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	nR = *(*int32)(unsafe.Add(a, uint32(b)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	aF = *(*int32)(unsafe.Add(a, uint32(nS)))
	if base.B2i32(uint32(aF) < 25493792)|base.B2i32(25494656 <= uint32(aF)) != 0 {
		goto c3
	}
	fk = 25494368
	if uint32(aF) < uint32(fk) {
		goto c4
	}
	fl = fk
c5:
	if uint32(aF) < 25494080 {
		goto c6
	}
	fm = fl
c7:
	b2 = base.I32_div_s(aF-fm, int32(24))
	if base.B2i32(14 < uint32(b2))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(b2)%32))&1 == 0) != 0 {
		goto c8
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[205])))
	fn = nT
c9:
	nU = base.I32_div_u_s(nP-nQ, fn)
	fo = nU
da:
	if uint32(fo) < uint32(f) {
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	b3 = e + 1
	b4 = nV + e<<2
db:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b3 == 0 {
		d = a5
		goto b
	}
	fp = b3 - 1
	nW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if nW != e5 {
		b3 = fp
		b4 = b4 - 4
		goto db
	}
	d = base.I64_extend_i32_u(fp)
	goto b
al:
	a3 = -1
	mt = *(*int32)(unsafe.Add(a, uint32(l1)))
	mu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if mu != 0 {
		goto dc
	}
	eE = 8637704
dd:
	a4 = *(*int64)(unsafe.Add(a, uint32(eE)))
	if 18446743536838639615 < uint64(a4) {
		d = a3
		goto b
	}
	if 18446743532543672320 <= uint64(a4) {
		goto de
	}
	bg = base.F64_reinterpret_i64(a4)
	eF = 0
	if base.B2i32(base.F64_ge(bg, float64(-9.223372036854776e+18)) == eF)|base.B2i32(9218868437227405311 < uint64(a4&9223372036854775807))|(base.B2i32(base.F64_le(bg, float64(9.223372036854775e+18)) == eF)|base.F64_ne(bg, base.F64_trunc(bg))) != 0 {
		d = a3
		goto b
	}
	cW = base.I64_trunc_sat_f64_s(bg)
df:
	if 65535 < uint64(cW) {
		d = a3
		goto b
	}
	eG = base.I32_wrap_i64(cW)
	mv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(mv-16))))
	if mw&8 != 0 {
		goto dg
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eS != 0 {
		goto dh
	}
	X = 0
	mS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS-16))))
	if mT&8 != 0 {
		u = X
		goto n
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iG&-4294967296 == -515396075520 {
		u = X
		goto n
	}
	eT = base.I32_wrap_i64(iG)
	if eT == 0 {
		u = X
		goto n
	}
	iH = *(*int64)(unsafe.Add(a, uint32(eT+40)))
	if base.B2i32(iH&8 == 0) == 0 {
		goto di
	}
	if iH&16 == 0 {
		u = X
		goto n
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if mU != 0 {
		u = X
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if mV != 0 {
		u = X
		goto n
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if mW != 0 {
		u = 1
		goto n
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	u = base.B2i32(mX != 0)
n:
	eU = u
dj:
	if eU != 0 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY-16))))
	if mZ&8 == 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	m0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	if m2 != 25489056 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if m3 == 0 {
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(eV+16)))
	m5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m4)+8))))
	m6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	aD = *(*int32)(unsafe.Add(a, uint32(m8)))
	if base.B2i32(uint32(aD) < 25493792)|base.B2i32(25494656 <= uint32(aD)) != 0 {
		goto dk
	}
	eW = 25494368
	if uint32(aD) < uint32(eW) {
		goto dl
	}
	eX = eW
dm:
	if uint32(aD) < 25494080 {
		goto dn
	}
	eY = eX
do:
	bW = base.I32_div_s(aD-eY, int32(24))
	if base.B2i32(14 < uint32(bW))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bW)%32))&1 == 0) != 0 {
		goto dp
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[205])))
	eZ = m9
dq:
	na = base.I32_div_u_s(m5-m6, eZ)
	e0 = na
dr:
	if uint32(e0) < uint32(f) {
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b+40)))
	e1 = 1
	bX = e + e1
	bY = nb + e<<(uint(e1)%32)
ds:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bX == 0 {
		d = a3
		goto b
	}
	e2 = bX - 1
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if nc != eG&65535 {
		bX = e2
		bY = bY - 2
		goto ds
	}
	d = base.I64_extend_i32_u(e2)
	goto b
ak:
	a1 = -1
	lH = *(*int32)(unsafe.Add(a, uint32(l1)))
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lI != 0 {
		goto dt
	}
	ef = 8637704
du:
	a2 = *(*int64)(unsafe.Add(a, uint32(ef)))
	if 18446743536838639615 < uint64(a2) {
		d = a1
		goto b
	}
	if 18446743532543672320 <= uint64(a2) {
		goto dv
	}
	bf = base.F64_reinterpret_i64(a2)
	eg = 0
	if base.B2i32(base.F64_ge(bf, float64(-9.223372036854776e+18)) == eg)|base.B2i32(9218868437227405311 < uint64(a2&9223372036854775807))|(base.B2i32(base.F64_le(bf, float64(9.223372036854775e+18)) == eg)|base.F64_ne(bf, base.F64_trunc(bf))) != 0 {
		d = a1
		goto b
	}
	cV = base.I64_trunc_sat_f64_s(bf)
dw:
	if 65535 < uint64(cV+32768) {
		d = a1
		goto b
	}
	eh = base.I32_wrap_i64(cV)
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ-16))))
	if lK&8 != 0 {
		goto dx
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if et != 0 {
		goto dy
	}
	V = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8-16))))
	if l9&8 != 0 {
		s = V
		goto o
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iC&-4294967296 == -515396075520 {
		s = V
		goto o
	}
	eu = base.I32_wrap_i64(iC)
	if eu == 0 {
		s = V
		goto o
	}
	iD = *(*int64)(unsafe.Add(a, uint32(eu+40)))
	if base.B2i32(iD&8 == 0) == 0 {
		goto dz
	}
	if iD&16 == 0 {
		s = V
		goto o
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ma != 0 {
		s = V
		goto o
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if mb != 0 {
		s = V
		goto o
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if mc != 0 {
		s = 1
		goto o
	}
	md = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	s = base.B2i32(md != 0)
o:
	ev = s
dA:
	if ev != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me-16))))
	if mf&8 == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b+16)))
	mg = *(*int32)(unsafe.Add(a, uint32(ew)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	if mi != 25489056 {
		goto a
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if mj == 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ew+16)))
	ml = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mk)+8))))
	mm = *(*int32)(unsafe.Add(a, uint32(b+32)))
	mn = *(*int32)(unsafe.Add(a, uint32(b)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	aB = *(*int32)(unsafe.Add(a, uint32(mo)))
	if base.B2i32(uint32(aB) < 25493792)|base.B2i32(25494656 <= uint32(aB)) != 0 {
		goto dB
	}
	ex = 25494368
	if uint32(aB) < uint32(ex) {
		goto dC
	}
	ey = ex
dD:
	if uint32(aB) < 25494080 {
		goto dE
	}
	ez = ey
dF:
	bQ = base.I32_div_s(aB-ez, int32(24))
	if base.B2i32(14 < uint32(bQ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bQ)%32))&1 == 0) != 0 {
		goto dG
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[205])))
	eA = mp
dH:
	mq = base.I32_div_u_s(ml-mm, eA)
	eB = mq
dI:
	if uint32(eB) < uint32(f) {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eC = 1
	bR = e + eC
	bS = mr + e<<(uint(eC)%32)
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bR == 0 {
		d = a1
		goto b
	}
	eD = bR - 1
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if ms != eh&65535 {
		bR = eD
		bS = bS - 2
		goto dJ
	}
	d = base.I64_extend_i32_u(eD)
	goto b
aj:
	aZ = -1
	kX = *(*int32)(unsafe.Add(a, uint32(l1)))
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kY != 0 {
		goto dK
	}
	dU = 8637704
dL:
	a0 = *(*int64)(unsafe.Add(a, uint32(dU)))
	if 18446743536838639615 < uint64(a0) {
		d = aZ
		goto b
	}
	if 18446743532543672320 <= uint64(a0) {
		goto dM
	}
	be = base.F64_reinterpret_i64(a0)
	dV = 0
	if base.B2i32(base.F64_ge(be, float64(-9.223372036854776e+18)) == dV)|base.B2i32(9218868437227405311 < uint64(a0&9223372036854775807))|(base.B2i32(base.F64_le(be, float64(9.223372036854775e+18)) == dV)|base.F64_ne(be, base.F64_trunc(be))) != 0 {
		d = aZ
		goto b
	}
	cU = base.I64_trunc_sat_f64_s(be)
dN:
	if 255 < uint64(cU) {
		d = aZ
		goto b
	}
	dW = base.I32_wrap_i64(cU)
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ-16))))
	if k0&8 != 0 {
		goto dO
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if d6 != 0 {
		goto dP
	}
	T = 0
	lm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm-16))))
	if ln&8 != 0 {
		q = T
		goto p
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iy&-4294967296 == -515396075520 {
		q = T
		goto p
	}
	d7 = base.I32_wrap_i64(iy)
	if d7 == 0 {
		q = T
		goto p
	}
	iz = *(*int64)(unsafe.Add(a, uint32(d7+40)))
	if base.B2i32(iz&8 == 0) == 0 {
		goto dQ
	}
	if iz&16 == 0 {
		q = T
		goto p
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if lo != 0 {
		q = T
		goto p
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if lp != 0 {
		q = T
		goto p
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if lq != 0 {
		q = 1
		goto p
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	q = base.B2i32(lr != 0)
p:
	d8 = q
dR:
	if d8 != 0 {
		goto a
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ls-16))))
	if lt&8 == 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	lu = *(*int32)(unsafe.Add(a, uint32(d9)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	if lw != 25489056 {
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if lx == 0 {
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d9+16)))
	lz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ly)+8))))
	lA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	lB = *(*int32)(unsafe.Add(a, uint32(b)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	az = *(*int32)(unsafe.Add(a, uint32(lC)))
	if base.B2i32(uint32(az) < 25493792)|base.B2i32(25494656 <= uint32(az)) != 0 {
		goto dS
	}
	ea = 25494368
	if uint32(az) < uint32(ea) {
		goto dT
	}
	eb = ea
dU:
	if uint32(az) < 25494080 {
		goto dV
	}
	ec = eb
dW:
	bK = base.I32_div_s(az-ec, int32(24))
	if base.B2i32(14 < uint32(bK))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bK)%32))&1 == 0) != 0 {
		goto dX
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bK<<2)+uint32(_consts[205])))
	ed = lD
dY:
	lE = base.I32_div_u_s(lz-lA, ed)
	ee = lE
dZ:
	if uint32(ee) < uint32(f) {
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bL = e + 1
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bL == 0 {
		d = aZ
		goto b
	}
	bM = bL - 1
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bM+lF))))
	if lG != dW&255 {
		bL = bM
		goto d0
	}
	d = base.I64_extend_i32_u(bM)
	goto b
ai:
	aX = -1
	kd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ke = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ke != 0 {
		goto d1
	}
	dz = 8637704
d2:
	aY = *(*int64)(unsafe.Add(a, uint32(dz)))
	if 18446743536838639615 < uint64(aY) {
		d = aX
		goto b
	}
	if 18446743532543672320 <= uint64(aY) {
		goto d3
	}
	bd = base.F64_reinterpret_i64(aY)
	dA = 0
	if base.B2i32(base.F64_ge(bd, float64(-9.223372036854776e+18)) == dA)|base.B2i32(9218868437227405311 < uint64(aY&9223372036854775807))|(base.B2i32(base.F64_le(bd, float64(9.223372036854775e+18)) == dA)|base.F64_ne(bd, base.F64_trunc(bd))) != 0 {
		d = aX
		goto b
	}
	cT = base.I64_trunc_sat_f64_s(bd)
d4:
	if 255 < uint64(cT+128) {
		d = aX
		goto b
	}
	dB = base.I32_wrap_i64(cT)
	kf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf-16))))
	if kg&8 != 0 {
		goto d5
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dL != 0 {
		goto d6
	}
	R = 0
	kC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC-16))))
	if kD&8 != 0 {
		o = R
		goto q
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iu&-4294967296 == -515396075520 {
		o = R
		goto q
	}
	dM = base.I32_wrap_i64(iu)
	if dM == 0 {
		o = R
		goto q
	}
	iv = *(*int64)(unsafe.Add(a, uint32(dM+40)))
	if base.B2i32(iv&8 == 0) == 0 {
		goto d7
	}
	if iv&16 == 0 {
		o = R
		goto q
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if kE != 0 {
		o = R
		goto q
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if kF != 0 {
		o = R
		goto q
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if kG != 0 {
		o = 1
		goto q
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	o = base.B2i32(kH != 0)
q:
	dN = o
d8:
	if dN != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI-16))))
	if kJ&8 == 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	kK = *(*int32)(unsafe.Add(a, uint32(dO)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	if kM != 25489056 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if kN == 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dO+16)))
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kO)+8))))
	kQ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	kR = *(*int32)(unsafe.Add(a, uint32(b)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	ax = *(*int32)(unsafe.Add(a, uint32(kS)))
	if base.B2i32(uint32(ax) < 25493792)|base.B2i32(25494656 <= uint32(ax)) != 0 {
		goto d9
	}
	dP = 25494368
	if uint32(ax) < uint32(dP) {
		goto ea
	}
	dQ = dP
eb:
	if uint32(ax) < 25494080 {
		goto ec
	}
	dR = dQ
ed:
	bE = base.I32_div_s(ax-dR, int32(24))
	if base.B2i32(14 < uint32(bE))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bE)%32))&1 == 0) != 0 {
		goto ee
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bE<<2)+uint32(_consts[205])))
	dS = kT
ef:
	kU = base.I32_div_u_s(kP-kQ, dS)
	dT = kU
eg:
	if uint32(dT) < uint32(f) {
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bF = e + 1
eh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bF == 0 {
		d = aX
		goto b
	}
	bG = bF - 1
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bG+kV))))
	if kW != dB&255 {
		bF = bG
		goto eh
	}
	d = base.I64_extend_i32_u(bG)
	goto b
ae:
	dx = 25494080
	goto af
ag:
	dy = 25493792
	goto ah
d1:
	dz = kd
	goto d2
d3:
	cT = base.I64_extend32_s(aY)
	goto d4
d5:
	if uint32(f) <= uint32(e) {
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dC != 0 {
		goto ei
	}
	Q = 0
	kh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh-16))))
	if ki&8 != 0 {
		n = Q
		goto r
	}
	is = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if is&-4294967296 == -515396075520 {
		n = Q
		goto r
	}
	dD = base.I32_wrap_i64(is)
	if dD == 0 {
		n = Q
		goto r
	}
	it = *(*int64)(unsafe.Add(a, uint32(dD+40)))
	if base.B2i32(it&8 == 0) == 0 {
		goto ej
	}
	if it&16 == 0 {
		n = Q
		goto r
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if kj != 0 {
		n = Q
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if kk != 0 {
		n = Q
		goto r
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if kl != 0 {
		n = 1
		goto r
	}
	km = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	n = base.B2i32(km != 0)
r:
	dE = n
ek:
	if dE != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn-16))))
	if ko&8 == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	kp = *(*int32)(unsafe.Add(a, uint32(dF)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	if kr != 25489056 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ks == 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dF+16)))
	ku = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kt)+8))))
	kv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	aw = *(*int32)(unsafe.Add(a, uint32(kx)))
	if base.B2i32(uint32(aw) < 25493792)|base.B2i32(25494656 <= uint32(aw)) != 0 {
		goto el
	}
	dG = 25494368
	if uint32(aw) < uint32(dG) {
		goto em
	}
	dH = dG
en:
	if uint32(aw) < 25494080 {
		goto eo
	}
	dI = dH
ep:
	bB = base.I32_div_s(aw-dI, int32(24))
	if base.B2i32(14 < uint32(bB))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bB)%32))&1 == 0) != 0 {
		goto eq
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bB<<2)+uint32(_consts[205])))
	dJ = ky
er:
	kz = base.I32_div_u_s(ku-kv, dJ)
	dK = kz
es:
	if uint32(dK) < uint32(f) {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bC = e + 1
et:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bC == 0 {
		d = aX
		goto b
	}
	bD = bC - 1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(bD+kA))))
	if kB != dB&255 {
		bC = bD
		goto et
	}
	d = base.I64_extend_i32_u(bD)
	goto b
ei:
	dK = dC
	goto es
ej:
	dE = 1
	goto ek
eq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
el:
	dJ = 1
	goto er
em:
	dH = 25494080
	goto en
eo:
	dI = 25493792
	goto ep
d6:
	dT = dL
	goto eg
d7:
	dN = 1
	goto d8
ee:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	dS = 1
	goto ef
ea:
	dQ = 25494080
	goto eb
ec:
	dR = 25493792
	goto ed
dK:
	dU = kX
	goto dL
dM:
	cU = base.I64_extend32_s(a0)
	goto dN
dO:
	if uint32(f) <= uint32(e) {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dX != 0 {
		goto eu
	}
	S = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k1-16))))
	if k2&8 != 0 {
		p = S
		goto s
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iw&-4294967296 == -515396075520 {
		p = S
		goto s
	}
	dY = base.I32_wrap_i64(iw)
	if dY == 0 {
		p = S
		goto s
	}
	ix = *(*int64)(unsafe.Add(a, uint32(dY+40)))
	if base.B2i32(ix&8 == 0) == 0 {
		goto ev
	}
	if ix&16 == 0 {
		p = S
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if k3 != 0 {
		p = S
		goto s
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if k4 != 0 {
		p = S
		goto s
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if k5 != 0 {
		p = 1
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	p = base.B2i32(k6 != 0)
s:
	dZ = p
ew:
	if dZ != 0 {
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7-16))))
	if k8&8 == 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	k9 = *(*int32)(unsafe.Add(a, uint32(d0)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	if lb != 25489056 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if lc == 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(d0+16)))
	le = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ld)+8))))
	lf = *(*int32)(unsafe.Add(a, uint32(b+32)))
	lg = *(*int32)(unsafe.Add(a, uint32(b)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	ay = *(*int32)(unsafe.Add(a, uint32(lh)))
	if base.B2i32(uint32(ay) < 25493792)|base.B2i32(25494656 <= uint32(ay)) != 0 {
		goto ex
	}
	d1 = 25494368
	if uint32(ay) < uint32(d1) {
		goto ey
	}
	d2 = d1
ez:
	if uint32(ay) < 25494080 {
		goto eA
	}
	d3 = d2
eB:
	bH = base.I32_div_s(ay-d3, int32(24))
	if base.B2i32(14 < uint32(bH))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bH)%32))&1 == 0) != 0 {
		goto eC
	}
	li = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[205])))
	d4 = li
eD:
	lj = base.I32_div_u_s(le-lf, d4)
	d5 = lj
eE:
	if uint32(d5) < uint32(f) {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bI = e + 1
eF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bI == 0 {
		d = aZ
		goto b
	}
	bJ = bI - 1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+lk))))
	if ll != dW&255 {
		bI = bJ
		goto eF
	}
	d = base.I64_extend_i32_u(bJ)
	goto b
eu:
	d5 = dX
	goto eE
ev:
	dZ = 1
	goto ew
eC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	d4 = 1
	goto eD
ey:
	d2 = 25494080
	goto ez
eA:
	d3 = 25493792
	goto eB
dP:
	ee = d6
	goto dZ
dQ:
	d8 = 1
	goto dR
dX:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	ed = 1
	goto dY
dT:
	eb = 25494080
	goto dU
dV:
	ec = 25493792
	goto dW
dt:
	ef = lH
	goto du
dv:
	cV = base.I64_extend32_s(a2)
	goto dw
dx:
	if uint32(f) <= uint32(e) {
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ei != 0 {
		goto eG
	}
	U = 0
	lL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL-16))))
	if lM&8 != 0 {
		r = U
		goto t
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iA&-4294967296 == -515396075520 {
		r = U
		goto t
	}
	ej = base.I32_wrap_i64(iA)
	if ej == 0 {
		r = U
		goto t
	}
	iB = *(*int64)(unsafe.Add(a, uint32(ej+40)))
	if base.B2i32(iB&8 == 0) == 0 {
		goto eH
	}
	if iB&16 == 0 {
		r = U
		goto t
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if lN != 0 {
		r = U
		goto t
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if lO != 0 {
		r = U
		goto t
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if lP != 0 {
		r = 1
		goto t
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	r = base.B2i32(lQ != 0)
t:
	ek = r
eI:
	if ek != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR-16))))
	if lS&8 == 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b+16)))
	lT = *(*int32)(unsafe.Add(a, uint32(el)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	if lV != 25489056 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if lW == 0 {
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(el+16)))
	lY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lX)+8))))
	lZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(uint32(aA) < 25493792)|base.B2i32(25494656 <= uint32(aA)) != 0 {
		goto eJ
	}
	em = 25494368
	if uint32(aA) < uint32(em) {
		goto eK
	}
	en = em
eL:
	if uint32(aA) < 25494080 {
		goto eM
	}
	eo = en
eN:
	bN = base.I32_div_s(aA-eo, int32(24))
	if base.B2i32(14 < uint32(bN))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bN)%32))&1 == 0) != 0 {
		goto eO
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[205])))
	ep = l4
eP:
	l5 = base.I32_div_u_s(lY-lZ, ep)
	eq = l5
eQ:
	if uint32(eq) < uint32(f) {
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	er = 1
	bO = e + er
	bP = l6 + e<<(uint(er)%32)
eR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bO == 0 {
		d = a1
		goto b
	}
	es = bO - 1
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if l7 != eh&65535 {
		bO = es
		bP = bP - 2
		goto eR
	}
	d = base.I64_extend_i32_u(es)
	goto b
eG:
	eq = ei
	goto eQ
eH:
	ek = 1
	goto eI
eO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	ep = 1
	goto eP
eK:
	en = 25494080
	goto eL
eM:
	eo = 25493792
	goto eN
dy:
	eB = et
	goto dI
dz:
	ev = 1
	goto dA
dG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	eA = 1
	goto dH
dC:
	ey = 25494080
	goto dD
dE:
	ez = 25493792
	goto dF
dc:
	eE = mt
	goto dd
de:
	cW = base.I64_extend32_s(a4)
	goto df
dg:
	if uint32(f) <= uint32(e) {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eH != 0 {
		goto eS
	}
	W = 0
	mx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(mx-16))))
	if my&8 != 0 {
		t = W
		goto u
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iE&-4294967296 == -515396075520 {
		t = W
		goto u
	}
	eI = base.I32_wrap_i64(iE)
	if eI == 0 {
		t = W
		goto u
	}
	iF = *(*int64)(unsafe.Add(a, uint32(eI+40)))
	if base.B2i32(iF&8 == 0) == 0 {
		goto eT
	}
	if iF&16 == 0 {
		t = W
		goto u
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if mz != 0 {
		t = W
		goto u
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if mA != 0 {
		t = W
		goto u
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if mB != 0 {
		t = 1
		goto u
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	t = base.B2i32(mC != 0)
u:
	eJ = t
eU:
	if eJ != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD-16))))
	if mE&8 == 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	mF = *(*int32)(unsafe.Add(a, uint32(eK)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	if mH != 25489056 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if mI == 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(eK+16)))
	mK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mJ)+8))))
	mL = *(*int32)(unsafe.Add(a, uint32(b+32)))
	mM = *(*int32)(unsafe.Add(a, uint32(b)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	aC = *(*int32)(unsafe.Add(a, uint32(mN)))
	if base.B2i32(uint32(aC) < 25493792)|base.B2i32(25494656 <= uint32(aC)) != 0 {
		goto eV
	}
	eL = 25494368
	if uint32(aC) < uint32(eL) {
		goto eW
	}
	eM = eL
eX:
	if uint32(aC) < 25494080 {
		goto eY
	}
	eN = eM
eZ:
	bT = base.I32_div_s(aC-eN, int32(24))
	if base.B2i32(14 < uint32(bT))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bT)%32))&1 == 0) != 0 {
		goto e0
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[205])))
	eO = mO
e1:
	mP = base.I32_div_u_s(mK-mL, eO)
	eP = mP
e2:
	if uint32(eP) < uint32(f) {
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eQ = 1
	bU = e + eQ
	bV = mQ + e<<(uint(eQ)%32)
e3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bU == 0 {
		d = a3
		goto b
	}
	eR = bU - 1
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if mR != eG&65535 {
		bU = eR
		bV = bV - 2
		goto e3
	}
	d = base.I64_extend_i32_u(eR)
	goto b
eS:
	eP = eH
	goto e2
eT:
	eJ = 1
	goto eU
e0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	eO = 1
	goto e1
eW:
	eM = 25494080
	goto eX
eY:
	eN = 25493792
	goto eZ
dh:
	e0 = eS
	goto dr
di:
	eU = 1
	goto dj
dp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	eZ = 1
	goto dq
dl:
	eX = 25494080
	goto dm
dn:
	eY = 25493792
	goto do
cV:
	e3 = nd
	goto cW
cX:
	cX = base.I64_extend32_s(a6)
	goto cY
cZ:
	if uint32(f) <= uint32(e) {
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if e6 != 0 {
		goto e4
	}
	Y = 0
	nh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh-16))))
	if ni&8 != 0 {
		v = Y
		goto v
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iI&-4294967296 == -515396075520 {
		v = Y
		goto v
	}
	e7 = base.I32_wrap_i64(iI)
	if e7 == 0 {
		v = Y
		goto v
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(e7+40)))
	if base.B2i32(iJ&8 == 0) == 0 {
		goto e5
	}
	if iJ&16 == 0 {
		v = Y
		goto v
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if nj != 0 {
		v = Y
		goto v
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if nk != 0 {
		v = Y
		goto v
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if nl != 0 {
		v = 1
		goto v
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	v = base.B2i32(nm != 0)
v:
	e8 = v
e6:
	if e8 != 0 {
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn-16))))
	if no&8 == 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	np = *(*int32)(unsafe.Add(a, uint32(e9)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	if nr != 25489056 {
		goto a
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ns == 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e9+16)))
	nu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nt)+8))))
	nv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	nw = *(*int32)(unsafe.Add(a, uint32(b)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	aE = *(*int32)(unsafe.Add(a, uint32(nx)))
	if base.B2i32(uint32(aE) < 25493792)|base.B2i32(25494656 <= uint32(aE)) != 0 {
		goto e7
	}
	fa = 25494368
	if uint32(aE) < uint32(fa) {
		goto e8
	}
	fb = fa
e9:
	if uint32(aE) < 25494080 {
		goto fa
	}
	fc = fb
fb:
	bZ = base.I32_div_s(aE-fc, int32(24))
	if base.B2i32(14 < uint32(bZ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bZ)%32))&1 == 0) != 0 {
		goto fc
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[205])))
	fd = ny
fd:
	nz = base.I32_div_u_s(nu-nv, fd)
	fe = nz
fe:
	if uint32(fe) < uint32(f) {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	b0 = e + 1
	b1 = nA + e<<2
ff:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b0 == 0 {
		d = a5
		goto b
	}
	ff = b0 - 1
	nB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if nB != e5 {
		b0 = ff
		b1 = b1 - 4
		goto ff
	}
	d = base.I64_extend_i32_u(ff)
	goto b
e4:
	fe = e6
	goto fe
e5:
	e8 = 1
	goto e6
fc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	fd = 1
	goto fd
e8:
	fb = 25494080
	goto e9
fa:
	fc = 25493792
	goto fb
c0:
	fo = fg
	goto da
c1:
	fi = 1
	goto c2
c8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	fn = 1
	goto c9
c4:
	fl = 25494080
	goto c5
c6:
	fm = 25493792
	goto c7
cE:
	fq = nX
	goto cF
cG:
	cY = base.I64_extend32_s(a8)
	goto cH
cI:
	if uint32(f) <= uint32(e) {
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ft != 0 {
		goto fg
	}
	aa = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n1-16))))
	if n2&8 != 0 {
		x = aa
		goto w
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iM&-4294967296 == -515396075520 {
		x = aa
		goto w
	}
	fu = base.I32_wrap_i64(iM)
	if fu == 0 {
		x = aa
		goto w
	}
	iN = *(*int64)(unsafe.Add(a, uint32(fu+40)))
	if base.B2i32(iN&8 == 0) == 0 {
		goto fh
	}
	if iN&16 == 0 {
		x = aa
		goto w
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n3 != 0 {
		x = aa
		goto w
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if n4 != 0 {
		x = aa
		goto w
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if n5 != 0 {
		x = 1
		goto w
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	x = base.B2i32(n6 != 0)
w:
	fv = x
fi:
	if fv != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7-16))))
	if n8&8 == 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n9 = *(*int32)(unsafe.Add(a, uint32(fw)))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	if ob != 25489056 {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if oc == 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(fw+16)))
	oe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(od)+8))))
	of = *(*int32)(unsafe.Add(a, uint32(b+32)))
	og = *(*int32)(unsafe.Add(a, uint32(b)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	aG = *(*int32)(unsafe.Add(a, uint32(oh)))
	if base.B2i32(uint32(aG) < 25493792)|base.B2i32(25494656 <= uint32(aG)) != 0 {
		goto fj
	}
	fx = 25494368
	if uint32(aG) < uint32(fx) {
		goto fk
	}
	fy = fx
fl:
	if uint32(aG) < 25494080 {
		goto fm
	}
	fz = fy
fn:
	b5 = base.I32_div_s(aG-fz, int32(24))
	if base.B2i32(14 < uint32(b5))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(b5)%32))&1 == 0) != 0 {
		goto fo
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[205])))
	fA = oi
fp:
	oj = base.I32_div_u_s(oe-of, fA)
	fB = oj
fq:
	if uint32(fB) < uint32(f) {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b+40)))
	b6 = e + 1
	b7 = ok + e<<2
fr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b6 == 0 {
		d = a7
		goto b
	}
	fC = b6 - 1
	ol = *(*int32)(unsafe.Add(a, uint32(b7)))
	if ol != fs {
		b6 = fC
		b7 = b7 - 4
		goto fr
	}
	d = base.I64_extend_i32_u(fC)
	goto b
fg:
	fB = ft
	goto fq
fh:
	fv = 1
	goto fi
fo:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	fA = 1
	goto fp
fk:
	fy = 25494080
	goto fl
fm:
	fz = 25493792
	goto fn
cJ:
	fL = fD
	goto cT
cK:
	fF = 1
	goto cL
cR:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	fK = 1
	goto cS
cN:
	fI = 25494080
	goto cO
cP:
	fJ = 25493792
	goto cQ
cn:
	fN = oH
	goto co
cp:
	c2 = base.F64_reinterpret_i64(bo)
	goto cq
cr:
	if uint32(f) <= uint32(e) {
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fO != 0 {
		goto fs
	}
	ac = 0
	oL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(oL-16))))
	if oM&8 != 0 {
		z = ac
		goto x
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iQ&-4294967296 == -515396075520 {
		z = ac
		goto x
	}
	fP = base.I32_wrap_i64(iQ)
	if fP == 0 {
		z = ac
		goto x
	}
	iR = *(*int64)(unsafe.Add(a, uint32(fP+40)))
	if base.B2i32(iR&8 == 0) == 0 {
		goto ft
	}
	if iR&16 == 0 {
		z = ac
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if oN != 0 {
		z = ac
		goto x
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if oO != 0 {
		z = ac
		goto x
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if oP != 0 {
		z = 1
		goto x
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	z = base.B2i32(oQ != 0)
x:
	fQ = z
fu:
	if fQ != 0 {
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(oR-16))))
	if oS&8 == 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b+16)))
	oT = *(*int32)(unsafe.Add(a, uint32(fR)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	if oV != 25489056 {
		goto a
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if oW == 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(fR+16)))
	oY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oX)+8))))
	oZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	aI = *(*int32)(unsafe.Add(a, uint32(o1)))
	if base.B2i32(uint32(aI) < 25493792)|base.B2i32(25494656 <= uint32(aI)) != 0 {
		goto fv
	}
	fS = 25494368
	if uint32(aI) < uint32(fS) {
		goto fw
	}
	fT = fS
fx:
	if uint32(aI) < 25494080 {
		goto fy
	}
	fU = fT
fz:
	cb = base.I32_div_s(aI-fU, int32(24))
	if base.B2i32(14 < uint32(cb))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cb)%32))&1 == 0) != 0 {
		goto fA
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[205])))
	fV = o2
fB:
	o3 = base.I32_div_u_s(oY-oZ, fV)
	fW = o3
fC:
	if uint32(fW) < uint32(f) {
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cc = e + 1
	cd = o4 + e<<2
fD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cc == 0 {
		d = bn
		goto b
	}
	fX = cc - 1
	tb = *(*float32)(unsafe.Add(a, uint32(cd)))
	if base.F32_ne(tb, c4) != 0 {
		cc = fX
		cd = cd - 4
		goto fD
	}
	d = base.I64_extend_i32_u(fX)
	goto b
fs:
	fW = fO
	goto fC
ft:
	fQ = 1
	goto fu
fA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	fV = 1
	goto fB
fw:
	fT = 25494080
	goto fx
fy:
	fU = 25493792
	goto fz
cs:
	f6 = fY
	goto cC
ct:
	f0 = 1
	goto cu
cA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	f5 = 1
	goto cB
cw:
	f3 = 25494080
	goto cx
cy:
	f4 = 25493792
	goto cz
b6:
	f8 = pp
	goto b7
b8:
	bj = base.F64_reinterpret_i64(bq)
	goto b9
ca:
	if uint32(f) <= uint32(e) {
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f9 != 0 {
		goto fE
	}
	ae = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(pt-16))))
	if pu&8 != 0 {
		B = ae
		goto y
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iU&-4294967296 == -515396075520 {
		B = ae
		goto y
	}
	ga = base.I32_wrap_i64(iU)
	if ga == 0 {
		B = ae
		goto y
	}
	iV = *(*int64)(unsafe.Add(a, uint32(ga+40)))
	if base.B2i32(iV&8 == 0) == 0 {
		goto fF
	}
	if iV&16 == 0 {
		B = ae
		goto y
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if pv != 0 {
		B = ae
		goto y
	}
	pw = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if pw != 0 {
		B = ae
		goto y
	}
	px = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if px != 0 {
		B = 1
		goto y
	}
	py = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	B = base.B2i32(py != 0)
y:
	gb = B
fG:
	if gb != 0 {
		goto a
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(pz-16))))
	if pA&8 == 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	pB = *(*int32)(unsafe.Add(a, uint32(gc)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	if pD != 25489056 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if pE == 0 {
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(gc+16)))
	pG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(pF)+8))))
	pH = *(*int32)(unsafe.Add(a, uint32(b+32)))
	pI = *(*int32)(unsafe.Add(a, uint32(b)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	aK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if base.B2i32(uint32(aK) < 25493792)|base.B2i32(25494656 <= uint32(aK)) != 0 {
		goto fH
	}
	gd = 25494368
	if uint32(aK) < uint32(gd) {
		goto fI
	}
	ge = gd
fJ:
	if uint32(aK) < 25494080 {
		goto fK
	}
	gf = ge
fL:
	ch = base.I32_div_s(aK-gf, int32(24))
	if base.B2i32(14 < uint32(ch))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ch)%32))&1 == 0) != 0 {
		goto fM
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ch<<2)+uint32(_consts[205])))
	gg = pK
fN:
	pL = base.I32_div_u_s(pG-pH, gg)
	gh = pL
fO:
	if uint32(gh) < uint32(f) {
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ci = e + 1
	cj = pM + e<<3
fP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ci == 0 {
		d = bp
		goto b
	}
	gi = ci - 1
	s9 = *(*float64)(unsafe.Add(a, uint32(cj)))
	if base.F64_ne(bj, s9) != 0 {
		ci = gi
		cj = cj - 8
		goto fP
	}
	d = base.I64_extend_i32_u(gi)
	goto b
fE:
	gh = f9
	goto fO
fF:
	gb = 1
	goto fG
fM:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	gg = 1
	goto fN
fI:
	ge = 25494080
	goto fJ
fK:
	gf = 25493792
	goto fL
cb:
	gs = gj
	goto cl
cc:
	gl = 1
	goto cd
cj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	gr = 1
	goto ck
cf:
	gp = 25494080
	goto cg
ch:
	gq = 25493792
	goto ci
bP:
	gu = p7
	goto bQ
bR:
	cZ = base.I64_extend32_s(ba)
	goto bS
bT:
	if uint32(f) <= uint32(e) {
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gx != 0 {
		goto fQ
	}
	ag = 0
	qb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(qb-16))))
	if qc&8 != 0 {
		D = ag
		goto z
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if iY&-4294967296 == -515396075520 {
		D = ag
		goto z
	}
	gy = base.I32_wrap_i64(iY)
	if gy == 0 {
		D = ag
		goto z
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(gy+40)))
	if base.B2i32(iZ&8 == 0) == 0 {
		goto fR
	}
	if iZ&16 == 0 {
		D = ag
		goto z
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if qd != 0 {
		D = ag
		goto z
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if qe != 0 {
		D = ag
		goto z
	}
	qf = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if qf != 0 {
		D = 1
		goto z
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	D = base.B2i32(qg != 0)
z:
	gz = D
fS:
	if gz != 0 {
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh-16))))
	if qi&8 == 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	qj = *(*int32)(unsafe.Add(a, uint32(gA)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	if ql != 25489056 {
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if qm == 0 {
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(gA+16)))
	qo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qn)+8))))
	qp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	qq = *(*int32)(unsafe.Add(a, uint32(b)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	aM = *(*int32)(unsafe.Add(a, uint32(qr)))
	if base.B2i32(uint32(aM) < 25493792)|base.B2i32(25494656 <= uint32(aM)) != 0 {
		goto fT
	}
	gB = 25494368
	if uint32(aM) < uint32(gB) {
		goto fU
	}
	gC = gB
fV:
	if uint32(aM) < 25494080 {
		goto fW
	}
	gD = gC
fX:
	cn = base.I32_div_s(aM-gD, int32(24))
	if base.B2i32(14 < uint32(cn))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cn)%32))&1 == 0) != 0 {
		goto fY
	}
	qs = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[205])))
	gE = qs
fZ:
	qt = base.I32_div_u_s(qo-qp, gE)
	gF = qt
f0:
	if uint32(gF) < uint32(f) {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b+40)))
	co = e + 1
f1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if co == 0 {
		d = a9
		goto b
	}
	cp = co - 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(cp+qu))))
	if qv != gw&255 {
		co = cp
		goto f1
	}
	d = base.I64_extend_i32_u(cp)
	goto b
fQ:
	gF = gx
	goto f0
fR:
	gz = 1
	goto fS
fY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	gE = 1
	goto fZ
fU:
	gC = 25494080
	goto fV
fW:
	gD = 25493792
	goto fX
bU:
	gO = gG
	goto b4
bV:
	gI = 1
	goto bW
b2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	gN = 1
	goto b3
bY:
	gL = 25494080
	goto bZ
b0:
	gM = 25493792
	goto b1
bw:
	gP = qR
	goto bx
by:
	br = 0
	goto P
bz:
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(bl)+12)))
	bb = s2<<32 | i3
	goto bA
bB:
	if 9223372036854775808 < uint64(bb) {
		d = ap
		goto b
	}
	br = 0 - bb
	goto P
bC:
	if uint32(f) <= uint32(e) {
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gQ != 0 {
		goto f2
	}
	ai = 0
	qW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW-16))))
	if qX&8 != 0 {
		F = ai
		goto A
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if i4&-4294967296 == -515396075520 {
		F = ai
		goto A
	}
	gR = base.I32_wrap_i64(i4)
	if gR == 0 {
		F = ai
		goto A
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(gR+40)))
	if base.B2i32(i5&8 == 0) == 0 {
		goto f3
	}
	if i5&16 == 0 {
		F = ai
		goto A
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if qY != 0 {
		F = ai
		goto A
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if qZ != 0 {
		F = ai
		goto A
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if q0 != 0 {
		F = 1
		goto A
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	F = base.B2i32(q1 != 0)
A:
	gS = F
f4:
	if gS != 0 {
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2-16))))
	if q3&8 == 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q4 = *(*int32)(unsafe.Add(a, uint32(gT)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	if q6 != 25489056 {
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if q7 == 0 {
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(gT+16)))
	q9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q8)+8))))
	ra = *(*int32)(unsafe.Add(a, uint32(b+32)))
	rb = *(*int32)(unsafe.Add(a, uint32(b)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	aO = *(*int32)(unsafe.Add(a, uint32(rc)))
	if base.B2i32(uint32(aO) < 25493792)|base.B2i32(25494656 <= uint32(aO)) != 0 {
		goto f5
	}
	gU = 25494368
	if uint32(aO) < uint32(gU) {
		goto f6
	}
	gV = gU
f7:
	if uint32(aO) < 25494080 {
		goto f8
	}
	gW = gV
f9:
	cu = base.I32_div_s(aO-gW, int32(24))
	if base.B2i32(14 < uint32(cu))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cu)%32))&1 == 0) != 0 {
		goto ga
	}
	rd = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[205])))
	gX = rd
gb:
	re = base.I32_div_u_s(q9-ra, gX)
	gY = re
gc:
	if uint32(gY) < uint32(f) {
		goto a
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cv = e + 1
	cw = rf + e<<3
gd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cv == 0 {
		d = ap
		goto b
	}
	gZ = cv - 1
	s3 = *(*int64)(unsafe.Add(a, uint32(cw)))
	if br != s3 {
		cv = gZ
		cw = cw - 8
		goto gd
	}
	d = base.I64_extend_i32_u(gZ)
	goto b
f2:
	gY = gQ
	goto gc
f3:
	gS = 1
	goto f4
ga:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	gX = 1
	goto gb
f6:
	gV = 25494080
	goto f7
f8:
	gW = 25493792
	goto f9
bD:
	g8 = g0
	goto bN
bE:
	g2 = 1
	goto bF
bL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	g7 = 1
	goto bM
bH:
	g5 = 25494080
	goto bI
bJ:
	g6 = 25493792
	goto bK
bh:
	ha = rA
	goto bi
bj:
	if uint32(f) <= uint32(e) {
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hb != 0 {
		goto ge
	}
	ak = 0
	rF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(rF-16))))
	if rG&8 != 0 {
		H = ak
		goto B
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if ja&-4294967296 == -515396075520 {
		H = ak
		goto B
	}
	hc = base.I32_wrap_i64(ja)
	if hc == 0 {
		H = ak
		goto B
	}
	jb = *(*int64)(unsafe.Add(a, uint32(hc+40)))
	if base.B2i32(jb&8 == 0) == 0 {
		goto gf
	}
	if jb&16 == 0 {
		H = ak
		goto B
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if rH != 0 {
		H = ak
		goto B
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if rI != 0 {
		H = ak
		goto B
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if rJ != 0 {
		H = 1
		goto B
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	H = base.B2i32(rK != 0)
B:
	hd = H
gg:
	if hd != 0 {
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rL-16))))
	if rM&8 == 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+16)))
	rN = *(*int32)(unsafe.Add(a, uint32(he)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	if rP != 25489056 {
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if rQ == 0 {
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(he+16)))
	rS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rR)+8))))
	rT = *(*int32)(unsafe.Add(a, uint32(b+32)))
	rU = *(*int32)(unsafe.Add(a, uint32(b)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	aQ = *(*int32)(unsafe.Add(a, uint32(rV)))
	if base.B2i32(uint32(aQ) < 25493792)|base.B2i32(25494656 <= uint32(aQ)) != 0 {
		goto gh
	}
	hf = 25494368
	if uint32(aQ) < uint32(hf) {
		goto gi
	}
	hg = hf
gj:
	if uint32(aQ) < 25494080 {
		goto gk
	}
	hh = hg
gl:
	cB = base.I32_div_s(aQ-hh, int32(24))
	if base.B2i32(14 < uint32(cB))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cB)%32))&1 == 0) != 0 {
		goto gm
	}
	rW = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[205])))
	hi = rW
gn:
	rX = base.I32_div_u_s(rS-rT, hi)
	hj = rX
gp:
	if uint32(hj) < uint32(f) {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cC = e + 1
	cD = rY + e<<3
gq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cC == 0 {
		d = bc
		goto b
	}
	hk = cC - 1
	s6 = *(*int64)(unsafe.Add(a, uint32(cD)))
	if bs != s6 {
		cC = hk
		cD = cD - 8
		goto gq
	}
	d = base.I64_extend_i32_u(hk)
	goto b
ge:
	hj = hb
	goto gp
gf:
	hd = 1
	goto gg
gm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	hi = 1
	goto gn
gi:
	hg = 25494080
	goto gj
gk:
	hh = 25493792
	goto gl
bk:
	ht = hl
	goto bu
bl:
	hn = 1
	goto bm
bs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	hs = 1
	goto bt
bo:
	hq = 25494080
	goto bp
bq:
	hr = 25493792
	goto br
aS:
	hv = sj
	goto aT
aU:
	c3 = base.F64_reinterpret_i64(bt)
	goto aV
aW:
	if bu&4503599627370495 == 0 {
		goto gr
	}
	hw = int32(uint32(am)>>10)&511 | 512
gs:
	j = aS | hw | 31744
	goto E
gr:
	hw = 0
	goto gs
aX:
	j = aS | 31744
	goto E
aY:
	hy = int32(uint32(am) >> 10)
	j = (hy|base.B2i32(am&511|hx != 0))&int32(uint32(am)>>9)&1 + (hy&2097151 - 1032192 | aS)
	goto E
aZ:
	hE = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(J)))%32)) | int64(hD))
	if 1023 < uint32(J) {
		goto gt
	}
	hF = base.I32_clz(J) - 21
	hG = J << (uint(hF) % 32)
	hH = hE - hF<<20
gu:
	hI = hH + hG<<10
	goto a0
gt:
	hG = J
	hH = hE
	goto gu
a1:
	if uint32(f) <= uint32(e) {
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hJ != 0 {
		goto gv
	}
	an = 0
	sn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sn-16))))
	if so&8 != 0 {
		K = an
		goto C
	}
	je = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if je&-4294967296 == -515396075520 {
		K = an
		goto C
	}
	hK = base.I32_wrap_i64(je)
	if hK == 0 {
		K = an
		goto C
	}
	jf = *(*int64)(unsafe.Add(a, uint32(hK+40)))
	if base.B2i32(jf&8 == 0) == 0 {
		goto gw
	}
	if jf&16 == 0 {
		K = an
		goto C
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if sp != 0 {
		K = an
		goto C
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if sq != 0 {
		K = an
		goto C
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if sr != 0 {
		K = 1
		goto C
	}
	ss = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	K = base.B2i32(ss != 0)
C:
	hL = K
gx:
	if hL != 0 {
		goto a
	}
	st = *(*int32)(unsafe.Add(a, uint32(b)+12))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(st-16))))
	if su&8 == 0 {
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	sv = *(*int32)(unsafe.Add(a, uint32(hM)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	if sx != 25489056 {
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if sy == 0 {
		goto a
	}
	sz = *(*int32)(unsafe.Add(a, uint32(hM+16)))
	sA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sz)+8))))
	sB = *(*int32)(unsafe.Add(a, uint32(b+32)))
	sC = *(*int32)(unsafe.Add(a, uint32(b)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	aU = *(*int32)(unsafe.Add(a, uint32(sD)))
	if base.B2i32(uint32(aU) < 25493792)|base.B2i32(25494656 <= uint32(aU)) != 0 {
		goto gy
	}
	hN = 25494368
	if uint32(aU) < uint32(hN) {
		goto gz
	}
	hO = hN
gA:
	if uint32(aU) < 25494080 {
		goto gB
	}
	hP = hO
gC:
	cI = base.I32_div_s(aU-hP, int32(24))
	if base.B2i32(14 < uint32(cI))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cI)%32))&1 == 0) != 0 {
		goto gD
	}
	sE = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[205])))
	hQ = sE
gE:
	sF = base.I32_div_u_s(sA-sB, hQ)
	hR = sF
gF:
	if uint32(hR) < uint32(f) {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if J != 0 {
		goto gG
	}
	cL = hS + e<<1
	cM = 0 - e
	c0 = base.I64_extend_i32_u(e)
gH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	hZ = hY & 32767
	if hZ == 0 {
		goto gI
	}
	if base.B2i32(hY == j&65535)&base.B2i32(uint32(hZ) < 31745) != 0 {
		goto aR
	}
	h0 = 1
	h1 = cM + h0
	if h1 != h0 {
		cL = cL - 2
		cM = h1
		c0 = c0 - 1
		goto gH
	}
	d = aq
	goto b
gv:
	hR = hJ
	goto gF
gw:
	hL = 1
	goto gx
gD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	hQ = 1
	goto gE
gz:
	hO = 25494080
	goto gA
gB:
	hP = 25493792
	goto gC
gJ:
	d = base.I64_extend_i32_u(0 - cK)
	goto b
gG:
	cJ = hS + e<<1
	cK = 0 - e
gK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	hU = hT & 32767
	hV = 0
	if base.B2i32(base.B2i32(hU == hV)|base.B2i32(hT != j&65535) == hV)&base.B2i32(uint32(hU) < 31745) != 0 {
		goto gJ
	}
	hW = 1
	hX = cK + hW
	if hX != hW {
		cJ = cJ - 2
		cK = hX
		goto gK
	}
	d = aq
	goto b
gI:
	d = c0
	goto b
a2:
	ia = h2
	goto bc
a3:
	h4 = 1
	goto a4
ba:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	h9 = 1
	goto bb
a6:
	h7 = 25494080
	goto a7
a8:
	h8 = 25493792
	goto a9
gL:
	d = base.I64_extend_i32_u(0 - cP)
	goto b
bd:
	cO = ib + e<<1
	cP = 0 - e
gM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	id = ic & 32767
	ie = 0
	if base.B2i32(base.B2i32(id == ie)|base.B2i32(ic != j&65535) == ie)&base.B2i32(uint32(id) < 31745) != 0 {
		goto gL
	}
	ig = 1
	ih = cP + ig
	if ih != ig {
		cO = cO - 2
		cP = ih
		goto gM
	}
	d = aq
	goto b
bf:
	d = c1
	goto b
bg:
	ik = 1
	il = cR + ik
	if il != ik {
		cQ = cQ - 2
		cR = il
		c1 = c1 - 1
		goto be
	}
	d = aq
	goto b
aP:
	ji = d&4294967295 | -541165879296
	goto aQ
}
func Fn6455(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, wl, wm, y, ei, iN, fB, fC, iO, iP, iQ, fD, A, B, aH, bC int32
	var wn, wo, c, wp, dg, wq, wr, ws, wt, iR, wu, f, iS, iT, iU, wv int32
	var ww, iV, wx, wy, iW, iX, wz, wA, wB, wC, iY, iZ, fE, aI, wD, wE int32
	var wF, wG, wH, wI, i0, wJ, wK, i1, wL, wM, i2, i3, ej, wN, wO, wP int32
	var i4, wQ, fF, i5, ek, i6, wR, i7, wS, el, wT, i8, wU, i9, wV, wW int32
	var wX, ja, jb, em, wY, wZ, jc, w0, w1, jd, je, w2, w3, jf, w4, g int32
	var jg, jh, ji, w5, w6, jj, w7, w8, jk, jl, w9, xa, xb, xc, jm, jn int32
	var jo, aJ, xd, xe, xf, xg, xh, xi, jp, xj, xk, xl, fG, jq, fH, xm int32
	var xn, jr, xo, xp, js, xq, xr, cQ, jt, dh, xs, di, ju, xt, jv, xu int32
	var jw, xv, jx, xw, jy, jz, xx, jA, jB, jC, jD, jE, xy, jF, xz, xA int32
	var h, jG, jH, jI, xB, xC, jJ, xD, xE, jK, jL, xF, xG, xH, xI, jM int32
	var jN, jO, aK, xJ, xK, xL, xM, xN, xO, jP, xP, xQ, xR, xS, xT, xU int32
	var xV, jQ, jR, xW, jS, jT, jU, jV, jW, xX, xY, xZ, jX, en, x0, x1 int32
	var x2, jY, x3, x4, x5, x6, jZ, x7, x8, x9, j0, ya, j1, j2, yb, j3 int32
	var j4, j5, j6, j7, yc, yd, ye, j8, yf, fI, yg, yh, j9, ka, yi, yj int32
	var yk, kb, yl, ym, yn, kc, yo, yp, al, cd, bf, eo, yq, yr, fJ, kd int32
	var ke, fK, kf, ys, fL, yt, fM, kg, fN, kh, yu, yv, fO, fP, ki, fQ int32
	var kj, yw, yx, kk, cR, ce, cS, fR, kl, km, cf, kn, ko, kp, kq, kr int32
	var yy, ep, dj, ad, yz, dk, dl, yA, dm, yB, dn, yC, ks, yD, eq, yE int32
	var yF, yG, yH, kt, yI, er, yJ, yK, yL, yM, ku, yN, es, yO, yP, yQ int32
	var yR, kv, yS, et, yT, yU, yV, yW, kw, kx, ky, kz, cg, kA, kB, kC int32
	var kD, yX, yY, yZ, y0, y1, kE, D, E, F, y2, kF, y3, kG, y4, kH int32
	var y5, kI, y6, kJ, y7, kK, y8, kL, y9, kM, za, kN, zb, kO, zc, kP int32
	var zd, kQ, ze, kR, zf, kS, zg, kT, zh, kU, zi, kV, zj, kW, zk, kX int32
	var zl, fS, fT, eu, fU, aL, kY, zm, bD, bg, zn, aM, kZ, zo, zp, k0 int32
	var zq, zr, k1, zs, zt, k2, zu, zv, k3, zw, zx, k4, zy, zz, k5, k6 int32
	var zA, zB, k7, k8, fV, ev, bE, bF, zC, zD, fW, zE, k9, zF, fX, zG int32
	var zH, fY, zI, zJ, fZ, zK, zL, f0, zM, zN, f1, zO, zP, bG, la, zQ int32
	var lb, lc, f2, ld, zR, f3, f4, ch, ew, zS, f5, zT, zU, le, zV, zW int32
	var am, ci, bh, ex, zX, zY, f6, lf, lg, f7, lh, zZ, f8, z0, f9, li int32
	var ga, lj, z1, z2, gb, gc, lk, gd, ll, z3, z4, lm, cT, cj, cU, ge int32
	var ln, lo, ck, lp, lq, lr, ls, lt, z5, ey, do, ae, z6, dp, dq, z7 int32
	var dr, z8, ds, z9, lu, Aa, ez, Ab, Ac, Ad, Ae, lv, Af, eA, Ag, Ah int32
	var Ai, Aj, lw, Ak, eB, Al, Am, An, Ao, lx, Ap, eC, Aq, Ar, As, At int32
	var ly, lz, lA, lB, cl, lC, lD, lE, lF, Au, Av, Aw, Ax, Ay, lG, G int32
	var H, I, Az, lH, AA, lI, AB, lJ, AC, lK, AD, lL, AE, lM, AF, lN int32
	var AG, lO, AH, lP, AI, lQ, AJ, lR, AK, lS, AL, lT, AM, lU, AN, lV int32
	var AO, lW, AP, lX, AQ, lY, AR, lZ, AS, gf, gg, eD, gh, aN, l1, AT int32
	var bH, bi, AU, aO, l2, AV, AW, l3, AX, AY, l4, AZ, A0, l5, A1, A2 int32
	var l6, A3, A4, l7, A5, A6, l8, l9, A7, A8, ma, mb, gi, eE, bI, bJ int32
	var A9, Ba, gj, Bb, mc, Bc, gk, Bd, Be, gl, Bf, Bg, gm, Bh, Bi, gn int32
	var Bj, Bk, gp, Bl, Bm, bK, md, Bn, i, me, mf, mg, Bo, Bp, mh, Bq int32
	var Br, mi, mj, Bs, Bt, Bu, Bv, mk, ml, mm, aP, Bw, Bx, By, Bz, BA int32
	var BB, mn, BC, BD, gq, mo, mp, dt, BE, BF, BG, BH, bj, BI, BJ, gr int32
	var BK, an, bk, eF, BL, BM, gs, mq, mr, gt, ms, BN, gu, BO, gv, mt int32
	var gw, mu, BP, BQ, gx, gy, mv, gz, mw, BR, BS, mx, cV, cm, cW, gA int32
	var my, mz, cn, mA, mB, mC, mD, mE, BT, eG, du, af, BU, dv, dw, BV int32
	var dx, BW, dy, BX, mF, BY, eH, BZ, B0, B1, B2, mG, B3, eI, B4, B5 int32
	var B6, B7, mH, B8, eJ, B9, Ca, Cb, Cc, mI, Cd, eK, Ce, Cf, Cg, Ch int32
	var mJ, mK, mL, mM, co, mN, mO, mP, mQ, Ci, Cj, Ck, Cl, Cm, mR, J int32
	var K, L, Cn, mS, Co, mT, Cp, mU, Cq, mV, Cr, mW, Cs, mX, Ct, mY int32
	var Cu, mZ, Cv, m0, Cw, m1, Cx, m2, Cy, m3, Cz, m4, CA, m5, CB, m6 int32
	var CC, m7, CD, m8, CE, m9, CF, na, CG, gB, gC, eL, gD, aQ, nb, CH int32
	var bL, bl, CI, aR, nc, CJ, CK, nd, CL, CM, ne, CN, CO, nf, CP, CQ int32
	var ng, CR, CS, nh, CT, CU, ni, nj, CV, CW, nk, nl, gE, eM, bM, bN int32
	var CX, CY, gF, CZ, nm, C0, gG, C1, C2, gH, C3, C4, gI, C5, C6, gJ int32
	var C7, C8, gK, C9, Da, bO, nn, Db, j, no, np, nq, Dc, Dd, nr, De int32
	var Df, ns, nt, Dg, Dh, Di, Dj, nu, nv, nw, aS, Dk, Dl, Dm, Dn, Do int32
	var Dp, nx, Dq, Dr, gL, ny, nz, Ds, Dt, Du, dz, eN, nA, nB, Dv, Dw int32
	var gM, Dx, Dy, nC, Dz, DA, ao, cp, bm, eO, DB, DC, gN, nD, nE, gO int32
	var nF, DD, gP, DE, gQ, nG, gR, nH, DF, DG, gS, gT, nI, gU, nJ, DH int32
	var DI, nK, cX, cq, cY, gV, nL, nM, cr, nN, nO, nP, nQ, nR, DJ, eP int32
	var dA, ag, DK, dB, dC, DL, dD, DM, dE, DN, nS, DO, eQ, DP, DQ, DR int32
	var DS, nT, DT, eR, DU, DV, DW, DX, nU, DY, eS, DZ, D0, D1, D2, nV int32
	var D3, eT, D4, D5, D6, D7, nW, nX, nY, nZ, cs, n0, n1, n2, n3, D8 int32
	var D9, Ea, Eb, Ec, n4, N, O, P, Ed, n5, Ee, n6, Ef, n7, Eg, n8 int32
	var Eh, n9, Ei, oa, Ej, ob, Ek, oc, El, od, Em, oe, En, of, Eo, og int32
	var Ep, oh, Eq, oi, Er, oj, Es, ok, Et, ol, Eu, om, Ev, on, Ew, gW int32
	var gX, eU, gY, aT, oo, Ex, bP, bn, Ey, aU, op, Ez, EA, oq, EB, EC int32
	var or, ED, EE, os, EF, EG, ot, EH, EI, ou, EJ, EK, ov, ow, EL, EM int32
	var ox, oy, gZ, eV, bQ, bR, EN, EO, g0, EP, oz, EQ, g1, ER, ES, g2 int32
	var ET, EU, g3, EV, EW, g4, EX, EY, g5, EZ, E0, bS, oA, E1, E2, E3 int32
	var dF, oB, eW, E4, E5, oC, E6, E7, ap, ct, bo, eX, E8, E9, g6, oD int32
	var oE, g7, oF, Fa, g8, Fb, g9, oG, ha, oH, Fc, Fd, hb, hc, oI, hd int32
	var oJ, Fe, Ff, oK, cZ, cu, c0, he, oL, oM, cv, oN, oO, oP, oQ, oR int32
	var Fg, eY, dG, ah, Fh, dH, dI, Fi, dJ, Fj, dK, Fk, oS, Fl, eZ, Fm int32
	var Fn, Fo, Fp, oT, Fq, e0, Fr, Fs, Ft, Fu, oU, Fv, e1, Fw, Fx, Fy int32
	var Fz, oV, FA, e2, FB, FC, FD, FE, oW, oX, oY, oZ, cw, o0, o1, o2 int32
	var o3, FF, FG, FH, FI, FJ, o4, Q, R, S, FK, o5, FL, o6, FM, o7 int32
	var FN, o8, FO, o9, FP, pa, FQ, pb, FR, pc, FS, pd, FT, pe, FU, pf int32
	var FV, pg, FW, ph, FX, pi, FY, pj, FZ, pk, F0, pl, F1, pm, F2, pn int32
	var F3, hf, hg, e3, hh, aV, po, F4, bT, bp, F5, aW, pp, F6, F7, pq int32
	var F8, F9, pr, Ga, Gb, ps, Gc, Gd, pt, Ge, Gf, pu, Gg, Gh, pv, pw int32
	var Gi, Gj, px, py, hi, e4, bU, bV, Gk, Gl, hj, Gm, pz, Gn, hk, Go int32
	var Gp, hl, Gq, Gr, hm, Gs, Gt, hn, Gu, Gv, ho, Gw, Gx, bW, pA, k int32
	var pB, pC, pD, Gy, Gz, pE, GA, GB, pF, pG, GC, GD, GE, GF, pH, pI int32
	var pJ, aX, GG, GH, GI, GJ, GK, GL, pK, GM, GN, GO, pL, hp, dL, pM int32
	var GP, pN, pO, pP, GQ, GR, GS, pQ, GT, GU, aq, cx, bq, e5, GV, GW int32
	var hq, pR, pS, hr, pT, GX, hs, GY, ht, pU, hu, pV, GZ, G0, hv, hw int32
	var pW, hx, pX, G1, G2, pY, c1, cy, c2, hy, pZ, p0, cz, p1, p2, p3 int32
	var p4, p5, G3, e6, dM, ai, G4, dN, dO, G5, dP, G6, dQ, G7, p6, G8 int32
	var e7, G9, Ha, Hb, Hc, p7, Hd, e8, He, Hf, Hg, Hh, p8, Hi, e9, Hj int32
	var Hk, Hl, Hm, p9, Hn, fa, Ho, Hp, Hq, Hr, qa, qb, qc, qd, cA, qe int32
	var qf, qg, qh, Hs, Ht, Hu, Hv, Hw, qi, T, U, V, Hx, qj, Hy, qk int32
	var Hz, ql, HA, qm, HB, qn, HC, qo, HD, qp, HE, qq, HF, qr, HG, qs int32
	var HH, qt, HI, qu, HJ, qv, HK, qw, HL, qx, HM, qy, HN, qz, HO, qA int32
	var HP, qB, HQ, hz, hA, fb, hB, aY, qC, HR, bX, br, HS, aZ, qD, HT int32
	var HU, qE, HV, HW, qF, HX, HY, qG, HZ, H0, qH, H1, H2, qI, H3, H4 int32
	var qJ, qK, H5, H6, qL, qM, hC, fc, bY, bZ, H7, H8, hD, H9, qN, Ia int32
	var hE, Ib, Ic, hF, Id, Ie, hG, If, Ig, hH, Ih, Ii, hI, Ij, Ik, b0 int32
	var qO, Il, Im, In, dR, qP, fd, Io, Ip, qQ, Iq, Ir, ar, cB, bs, fe int32
	var Is, It, hJ, qR, qS, hK, qT, Iu, hL, Iv, hM, qU, hN, qV, Iw, Ix int32
	var hO, hP, qW, hQ, qX, Iy, Iz, qY, c3, cC, c4, hR, qZ, q0, cD, q1 int32
	var q2, q3, q4, q5, IA, ff, dS, aj, IB, dT, dU, IC, dV, ID, dW, IE int32
	var q6, IF, fg, IG, IH, II, IJ, q7, IK, fh, IL, IM, IN, IO, q8, IP int32
	var fi, IQ, IR, IS, IT, q9, IU, fj, IV, IW, IX, IY, ra, rb, rc, rd int32
	var cE, re, rf, rg, rh, IZ, I0, I1, I2, I3, ri, W, X, Y, I4, rj int32
	var I5, rk, I6, rl, I7, rm, I8, rn, I9, ro, Ja, rp, Jb, rq, Jc, rr int32
	var Jd, rs, Je, rt, Jf, ru, Jg, rv, Jh, rw, Ji, rx, Jj, ry, Jk, rz int32
	var Jl, rA, Jm, rB, Jn, hS, hT, fk, hU, a0, rC, Jo, b1, bt, Jp, a1 int32
	var rD, Jq, Jr, rE, Js, Jt, rF, Ju, Jv, rG, Jw, Jx, rH, Jy, Jz, rI int32
	var JA, JB, rJ, rK, JC, JD, rL, rM, hV, fl, b2, b3, JE, JF, hW, JG int32
	var rN, JH, hX, JI, JJ, hY, JK, JL, hZ, JM, JN, h0, JO, JP, h1, JQ int32
	var JR, b4, rO, l, rP, rQ, rR, JS, JT, rS, JU, JV, rT, rU, JW, JX int32
	var JY, JZ, rV, rW, rX, a2, J0, J1, J2, J3, J4, J5, rY, J6, J7, J8 int32
	var rZ, h2, dX, r0, J9, r1, r2, r3, Ka, Kb, Kc, r4, Kd, Ke, as, cF int32
	var bu, fm, Kf, Kg, h3, r5, r6, h4, r7, Kh, h5, Ki, h6, r8, h7, r9 int32
	var Kj, Kk, h8, h9, sa, ia, sb, Kl, Km, sc, c5, cG, c6, ib, sd, se int32
	var cH, sf, sg, sh, si, sj, Kn, fn, dY, ak, Ko, dZ, d0, Kp, d1, Kq int32
	var d2, Kr, sk, Ks, fo, Kt, Ku, Kv, Kw, sl, Kx, fp, Ky, Kz, KA, KB int32
	var sm, KC, fq, KD, KE, KF, KG, sn, KH, fr, KI, KJ, KK, KL, so, sp int32
	var sq, sr, cI, ss, st, su, sv, KM, KN, KO, KP, KQ, sw, Z, aa, ab int32
	var KR, sx, KS, sy, KT, sz, KU, sA, KV, sB, KW, sC, KX, sD, KY, sE int32
	var KZ, sF, K0, sG, K1, sH, K2, sI, K3, sJ, K4, sK, K5, sL, K6, sM int32
	var K7, sN, K8, sO, K9, sP, La, ic, id, fs, ie, a3, sQ, Lb, b5, bv int32
	var Lc, a4, sR, Ld, Le, sS, Lf, Lg, sT, Lh, Li, sU, Lj, Lk, sV, Ll int32
	var Lm, sW, Ln, Lo, sX, sY, Lp, Lq, sZ, s0, ig, ft, b6, b7, Lr, Ls int32
	var ih, Lt, s1, Lu, ii, Lv, Lw, ij, Lx, Ly, ik, Lz, LA, il, LB, LC int32
	var im, LD, LE, b8, s2, LF, LG, LH, s3, n, s4, s5, s6, LI, LJ, s7 int32
	var LK, LL, s8, s9, LM, LN, LO, LP, ta, tb, tc, a5, LQ, LR, LS, LT int32
	var LU, LV, td, LW, LX, in, LY, te, LZ, L0, tf, L3, L5, o, tg, th int32
	var ti, L7, Ma, tj, Mb, Mc, tk, tl, Md, Me, Mf, Mg, tm, tn, to, a6 int32
	var Mh, Mi, Mj, Mk, Ml, Mm, tp, Mn, Mo, Mp, d3, c7, d4, d5, d6, d7 int32
	var d8, Mq, tq, Mr, ac, b, at, cJ, cK, cL, cM, tr, Ms, Mt, Mu, Mv int32
	var io, Mw, Mx, ts, tt, c8, My, tu, Mz, tv, MA, tw, MB, MC, MD, ME int32
	var tx, MF, MG, ip, MH, ty, MI, bw, p, tz, tA, tB, MJ, MK, tC, ML int32
	var MM, tD, tE, MN, MO, MP, MQ, tF, tG, tH, a7, MR, MS, MT, MU, MV int32
	var MW, tI, MX, MY, MZ, iq, M0, tJ, M1, M2, bx, q, tK, tL, tM, M3 int32
	var M4, tN, M5, M6, tO, tP, M7, M8, M9, Na, tQ, tR, tS, a8, Nb, Nc int32
	var Nd, Ne, Nf, Ng, tT, Nh, Ni, Nj, tU, Nk, Nl, Nm, ir, Nn, tV, No int32
	var Np, by, r, tW, tX, tY, Nq, Nr, tZ, Ns, Nt, t0, t1, Nu, Nv, Nw int32
	var Nx, t2, t3, t4, a9, Ny, Nz, NA, NB, NC, ND, t5, NE, NF, NG, is int32
	var d9, t6, t7, NH, t8, fu, t9, NI, it, NJ, ua, NK, NL, bz, s, ub int32
	var uc, ud, NM, NN, ue, NO, NP, uf, ug, NQ, NR, NS, NT, uh, ui, uj int32
	var ba, NU, NV, NW, NX, NY, NZ, uk, N0, N1, N2, ul, N3, N4, N5, iu int32
	var N6, um, N7, N8, bA, t, un, uo, up, N9, Oa, uq, Ob, Oc, ur, us int32
	var Od, Oe, Of, Og, ut, uu, uv, bb, Oh, Oi, Oj, Ok, Ol, Om, uw, On int32
	var Oo, Op, iv, b9, iw, ca, ea, au, Oq, Or, Os, ix, iy, cb, ux, Ot int32
	var uy, Ou, uz, Ov, uA, Ow, uB, Ox, uC, Oy, uD, Oz, uE, OA, cc, uF int32
	var fv, iz, c9, OB, uG, OC, uH, uI, OD, uJ, uK, OE, uL, OF, OG, OH int32
	var OI, OJ, OK, uM, eb, ec, OL, uN, uO, iA, uP, da, OM, uQ, uR, ON int32
	var uS, OO, uT, OP, OQ, OR, OS, uU, uV, OT, OU, iB, OV, uW, OW, bB int32
	var u, uX, uY, uZ, OX, OY, u0, OZ, O0, u1, u2, O1, O2, O3, O4, u3 int32
	var u4, u5, bc, O5, O6, O7, O8, O9, Pa, u6, Pb, Pc, Pd, ed, Pe, Pf int32
	var db, Pg, Ph, iC, iD, u7, u8, Pi, u9, Pj, Pk, va, vb, iE, fw, vc int32
	var vd, Pl, ve, Pm, Pn, vf, Po, iF, fx, vg, vh, Pp, vi, Pq, Pr, vj int32
	var vk, Ps, Pt, Pu, vl, fy, fz, Pv, vm, vn, vo, Pw, vp, Px, Py, vq int32
	var vr, Pz, vs, iG, fA, vt, vu, PA, vv, PB, PC, vw, PD, iH, PE, vx int32
	var dc, PF, vy, PG, vz, PH, PI, vA, PJ, PK, PL, PM, PN, vB, vC, PO int32
	var PP, vD, PQ, PR, iI, v, vE, vF, vG, PS, PT, vH, PU, PV, vI, vJ int32
	var PW, PX, PY, PZ, vK, vL, vM, bd, P0, P1, P2, P3, P4, P5, vN, P6 int32
	var P7, z, e, iJ, ee, ef, eg, eh, vO, iK, vP, cN, P8, P9, vQ, Qa int32
	var vR, Qb, Qc, vS, Qd, Qe, vT, Qf, Qg, vU, Qh, Qi, vV, Qj, Qk, Ql int32
	var vW, Qm, Qn, vX, iL, Qo, Qp, vY, Qq, Qr, vZ, v0, Qs, Qt, v1, v2 int32
	var Qu, w, v3, v4, v5, Qv, Qw, v6, Qx, Qy, v7, v8, Qz, QA, QB, QC int32
	var v9, wa, wb, be, QD, QE, QF, QG, QH, QI, wc, QJ, wd, QK, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, C, cO, dd, de, cP, df int32
	var QL, QM, we, QN, QO, wf, QP, wg, wh, QQ, QR, QS, QT, wi, wj, QU int32
	var QV, wk, iM int32
	x = 0
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = wl + (wm - y)
	if 2049 <= uint32(ei) {
		goto ap
	}
	fB = ei
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fB
	fC = fB
ar:
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 65536 <= uint32(iO+fC) {
		goto as
	}
	iQ = x
	fD = fC
at:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = base.B2i32(ei == fD)
	if ei == fD {
		goto au
	}
	aH = iQ
av:
	bC = -2
	if l0 == 0 {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if wn == 0 {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if wo == 0 {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
	wp = *(*int32)(unsafe.Add(a, uint32(c)))
	if wp != l0 {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch dg - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	default:
	}
	if dg == 666 {
		goto G
	}
	if dg != 42 {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
G:
	if 5 < uint32(aH) {
		av = l0
		aw = bC
		ax = B
		ay = y
		az = A
		aA = x
		goto a
	}
	wq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if wq == 0 {
		goto H
	}
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if wr != 0 {
		goto aw
	}
ax:
	if base.B2i32(aH == 4)|base.B2i32(dg != 666) != 0 {
		goto ay
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8455840
	C = l0
	cO = B
	dd = y
	de = A
	cP = x
	df = -2
l:
	QL = *(*int32)(unsafe.Add(a, uint32(C)+64))
	QM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	we = QL + (QM - de)
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = we
	QN = *(*int32)(unsafe.Add(a, uint32(C)+72))
	QO = *(*int32)(unsafe.Add(a, uint32(C)))
	wf = QN + (QO - dd)
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = wf
	switch df + 5 {
	case 0:
		iM = cP
		goto I
	case 1:
		goto az
	default:
	case 5:
		goto aA
	}
aB:
	wg = 0
	if base.B2i32(cO == wg)&base.B2i32(wf != 65536) == wg {
		goto aC
	}
aD:
	if cO != 0 {
		goto aE
	}
	wk = 2
aF:
	iM = wk
I:
	m.StepsLeft = d
	return iM
ap:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if iN != 0 {
		fC = iN
		goto ar
	}
	fB = 2048
	goto aq
as:
	iP = 65536 - iO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iP
	iQ = 3
	fD = iP
	goto at
au:
	aH = 4
	goto av
b:
	*(*int32)(unsafe.Add(a, uint32(aC)+40)) = -1
	C = aB
	cO = aD
	dd = aE
	de = aF
	cP = aG
	df = 0
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8455827
	C = l0
	cO = B
	dd = y
	de = A
	cP = x
	df = -5
	goto l
a:
	C = av
	cO = ax
	dd = ay
	de = az
	cP = aA
	df = aw
	goto l
ay:
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if wt == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aH
	wu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wu != 0 {
		goto aG
	}
	wM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH == 5 {
		goto aH
	}
	i2 = 0
aI:
	if 4 < iR {
		goto aJ
	}
	i3 = 0
aK:
	if wM|base.B2i32(aH == 4)|base.B2i32(iR<<1+i3 < aH<<1+i2) != 0 {
		ej = dg
		goto J
	}
	goto y
aw:
	ws = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ws == 0 {
		goto H
	}
	goto ax
J:
	if ej != 42 {
		goto aL
	}
	wO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if wO == 0 {
		goto aM
	}
	wP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i4 = 0
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 1 < wQ {
		ek = i4
		goto z
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fF < 2 {
		ek = i4
		goto z
	}
	if uint32(fF) < 6 {
		ek = 64
		goto z
	}
	if fF == 6 {
		goto aN
	}
	i5 = 192
aO:
	ek = i5
z:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i6 + 1
	wR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i7 = ek | (wP<<12 - 30720)
	wS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if wS != 0 {
		goto aP
	}
	el = i7
aQ:
	wT = int32(uint32(el) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i6+wR))) = uint8(wT)
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i8 + 1
	wU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i9 = 31
	wV = base.I32_rem_u_s(el, i9)
	wW = wV | el ^ i9
	*(*uint8)(unsafe.Add(a, uint32(i8+wU))) = uint8(wW)
	wX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if wX != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	if jg == 16 {
		goto aT
	}
	if jg < 8 {
		goto aU
	}
	jl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jl + 1
	w9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(jl+w9))) = uint8(xa)
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))) = uint16(xb)
	xc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	jm = xc - 8
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206]))) = jm
aU:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(jn) < uint32(jo) {
		goto aW
	}
	aJ = jo
aX:
	if aJ == 0 {
		goto K
	}
	if aJ != 0 {
		goto aY
	}
aZ:
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = xf + aJ
	xg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = xg + aJ
	xh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = xh + aJ
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = xi - aJ
	jp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jp - aJ
	if jp != aJ {
		goto K
	}
	xj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = xj
K:
	xk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if xk != 0 {
		aB = l0
		aC = c
		aD = B
		aE = y
		aF = A
		aG = x
		goto b
	}
	xl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = xl
a0:
	if fG == 57 {
		goto a1
	}
	lb = fG
a2:
	switch lb - 69 {
	case 0:
		goto L
	default:
	case 4:
		goto M
	case 22:
		goto N
	case 34:
		goto O
	}
P:
	Mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Mp != 0 {
		ac = l0
		b = c
		at = aH
		cJ = B
		cK = y
		cL = A
		cM = x
		goto Q
	}
	d3 = l0
	c7 = c
	d4 = aH
	d5 = B
	d6 = y
	d7 = A
	d8 = x
a3:
	Mq = *(*int32)(unsafe.Add(a, uint32(c7)+116))
	if Mq != 0 {
		ac = d3
		b = c7
		at = d4
		cJ = d5
		cK = d6
		cL = d7
		cM = d8
		goto Q
	}
	tq = 0
	if d4 == tq {
		C = d3
		cO = d5
		dd = d6
		de = d7
		cP = d8
		df = tq
		goto l
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if Mr == 666 {
		z = d3
		e = c7
		iJ = d4
		ee = d5
		ef = d6
		eg = d7
		eh = d8
		goto A
	}
	ac = d3
	b = c7
	at = d4
	cJ = d5
	cK = d6
	cL = d7
	cM = d8
Q:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if tr == 0 {
		goto a4
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch Mt - 2 {
	case 0:
		goto B
	case 1:
		goto a5
	default:
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(tr*12)+uint32(_consts[209])))
	m.StepsLeft = d - 1
	Pf = m.T0[Pe].(func(*base.Module, int32, int32) int32)(m, b, at)
	a = m.M
	d = m.StepsLeft
	db = Pf
C:
	if db&-2 == 2 {
		goto a6
	}
a7:
	if db&-3 == 0 {
		goto a8
	}
	if db != 1 {
		z = ac
		e = b
		iJ = at
		ee = cJ
		ef = cK
		eg = cL
		eh = cM
		goto A
	}
	switch at - 1 {
	case 0:
		goto a9
	default:
	case 4:
		goto n
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if 14 <= fz {
		goto ba
	}
	Pz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))))
	vs = int32(int64(Pz) | int64(fy<<(uint(fz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(vs)
	iG = vs
	fA = fz + 3
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fA
	if 9 <= fA {
		goto bc
	}
	if fA <= 0 {
		goto R
	}
	vw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vw + 1
	PD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vw+PD))) = uint8(iG)
R:
	iH = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(iH)
	PE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = iH
	vx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vx + dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = (PE-dc)&7 + dc
	PF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vx+PF))) = uint8(fy)
	vy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vy + dc
	PG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vy+PG))) = uint8(iH)
	vz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vz + dc
	PH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	PI = 65535
	*(*uint8)(unsafe.Add(a, uint32(vz+PH))) = uint8(PI)
	vA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vA + dc
	PJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	PK = 255
	*(*uint8)(unsafe.Add(a, uint32(vA+PJ))) = uint8(PK)
	PL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = PL + fy
	if at != 3 {
		goto n
	}
	PM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vB = 1
	vC = 2
	PO = 0
	*(*uint16)(unsafe.Add(a, uint32(PM+PN<<(uint(vB)%32)-vC))) = uint16(PO)
	PP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vD = PP<<(uint(vB)%32) - vC
	if vD != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = 0
	PR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if PR != 0 {
		goto n
	}
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iI
n:
	v = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	vE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	if vE == 16 {
		goto bf
	}
	if vE < 8 {
		goto bg
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = vJ + 1
	PW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(vJ+PW))) = uint8(PX)
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[207]))) = uint16(PY)
	PZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	vK = PZ - 8
bh:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206]))) = vK
bg:
	vL = *(*int32)(unsafe.Add(a, uint32(v)+20))
	vM = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if uint32(vL) < uint32(vM) {
		goto bi
	}
	bd = vM
bj:
	if bd == 0 {
		goto S
	}
	if bd != 0 {
		goto bk
	}
bl:
	P2 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = P2 + bd
	P3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = P3 + bd
	P4 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = P4 + bd
	P5 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = P5 - bd
	vN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = vN - bd
	if vN != bd {
		goto S
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = P6
S:
	P7 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if P7 != 0 {
		z = ac
		e = b
		iJ = at
		ee = cJ
		ef = cK
		eg = cL
		eh = cM
		goto A
	}
	aB = ac
	aC = b
	aD = cJ
	aE = cK
	aF = cL
	aG = cM
	goto b
aG:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	if iS == 16 {
		goto bm
	}
	if iS < 8 {
		goto bn
	}
	iX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = iX + 1
	wz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(iX+wz))) = uint8(wA)
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = uint16(wB)
	wC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	iY = wC - 8
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = iY
bn:
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iZ) < uint32(fE) {
		goto bp
	}
	aI = fE
bq:
	if aI != 0 {
		goto br
	}
	i1 = fE
bs:
	if i1 != 0 {
		goto bt
	}
	aB = l0
	aC = c
	aD = B
	aE = y
	aF = A
	aG = x
	goto b
bm:
	iT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	iU = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = iT + iU
	wv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(iT+wv))) = uint8(ww)
	iV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = iV + iU
	wx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(iV+wx))) = uint8(wy)
	iW = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = uint16(iW)
	iY = iW
	goto bo
bp:
	aI = iZ
	goto bq
br:
	if aI != 0 {
		goto bu
	}
bv:
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = wF + aI
	wG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = wG + aI
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wH + aI
	wI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = wI - aI
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i0 - aI
	if aI == i0 {
		goto bw
	}
bx:
	wK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i1 = wK
	goto bs
bu:
	wD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, wD, wE, aI)
	goto bv
bw:
	wJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = wJ
	goto bx
bt:
	wL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = wL
	goto J
aH:
	i2 = -9
	goto aI
aJ:
	i3 = -9
	goto aK
A:
	if iJ != 4 {
		C = z
		cO = ee
		dd = ef
		de = eg
		cP = eh
		df = 0
		goto l
	}
	vO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if vO <= 0 {
		av = z
		aw = 1
		ax = ee
		ay = ef
		az = eg
		aA = eh
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if vO == 2 {
		goto by
	}
	vX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iL = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vX + iL
	Qo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Qp = int32(uint32(iK) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(vX+Qo))) = uint8(Qp)
	vY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vY + iL
	Qq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Qr = int32(uint32(iK) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(vY+Qq))) = uint8(Qr)
	vZ = *(*int32)(unsafe.Add(a, uint32(z)+48))
	v0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v0 + iL
	Qs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Qt = int32(uint32(vZ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(v0+Qs))) = uint8(Qt)
	v1 = vZ
bz:
	v2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v2 + 1
	Qu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(v2+Qu))) = uint8(v1)
	w = *(*int32)(unsafe.Add(a, uint32(z)+28))
	v3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	if v3 == 16 {
		goto bA
	}
	if v3 < 8 {
		goto bB
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = v8 + 1
	Qz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(v8+Qz))) = uint8(QA)
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))) = uint16(QB)
	QC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	v9 = QC - 8
bC:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206]))) = v9
bB:
	wa = *(*int32)(unsafe.Add(a, uint32(w)+20))
	wb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if uint32(wa) < uint32(wb) {
		goto bD
	}
	be = wb
bE:
	if be == 0 {
		goto T
	}
	if be != 0 {
		goto bF
	}
bG:
	QF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = QF + be
	QG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = QG + be
	QH = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = QH + be
	QI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = QI - be
	wc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = wc - be
	if wc != be {
		goto T
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = QJ
T:
	wd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < wd {
		goto bH
	}
bI:
	QK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = z
	aw = base.B2i32(QK == 0)
	ax = ee
	ay = ef
	az = eg
	aA = eh
	goto a
aL:
	if ej != 666 {
		fG = ej
		goto a0
	}
	wN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if wN == 0 {
		d3 = l0
		c7 = c
		d4 = aH
		d5 = B
		d6 = y
		d7 = A
		d8 = x
		goto a3
	}
	goto y
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	goto P
aN:
	i5 = 128
	goto aO
aP:
	el = i7 | 32
	goto aQ
aR:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	em = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jb + em
	wY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wZ = int32(uint32(ja) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(jb+wY))) = uint8(wZ)
	jc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jc + em
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w1 = int32(uint32(ja) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(jc+w0))) = uint8(w1)
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	je = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = je + em
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w3 = int32(uint32(jd) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(je+w2))) = uint8(w3)
	jf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jf + em
	w4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jf+w4))) = uint8(jd)
	goto aS
aT:
	jh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ji = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jh + ji
	w5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(jh+w5))) = uint8(w6)
	jj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jj + ji
	w7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(jj+w7))) = uint8(w8)
	jk = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))) = uint16(jk)
	jm = jk
	goto aV
aW:
	aJ = jn
	goto aX
aY:
	xd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	xe = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, xd, xe, aJ)
	goto aZ
O:
	LF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+44))
	if LG != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	tg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	if tg == 16 {
		goto bL
	}
	if tg < 8 {
		goto bM
	}
	tl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tl + 1
	Md = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(tl+Md))) = uint8(Me)
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[207]))) = uint16(Mf)
	Mg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	tm = Mg - 8
bN:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206]))) = tm
bM:
	tn = *(*int32)(unsafe.Add(a, uint32(o)+20))
	to = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(tn) < uint32(to) {
		goto bO
	}
	a6 = to
bP:
	if a6 == 0 {
		goto U
	}
	if a6 != 0 {
		goto bQ
	}
bR:
	Mj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Mj + a6
	Mk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = Mk + a6
	Ml = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ml + a6
	Mm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Mm - a6
	tp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tp - a6
	if tp != a6 {
		goto U
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = Mn
U:
	Mo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Mo == 0 {
		goto P
	}
	aB = l0
	aC = c
	aD = B
	aE = y
	aF = A
	aG = x
	goto b
N:
	Il = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+36))
	if Im == 0 {
		goto D
	}
	In = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = In
bS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Io = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fd == Io {
		goto bT
	}
	h2 = fd
	dX = dR
	r0 = qP
bU:
	J9 = *(*int32)(unsafe.Add(a, uint32(r0)+36))
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r1 + r2
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(J9+r1))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h2 + r2
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(Ka+h2))) = uint8(r3)
	if r3 != 0 {
		dR = dX
		goto bS
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+44))
	if Kc == 0 {
		goto D
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(r4) <= uint32(dX) {
		goto D
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = Ke + dX
	cF = r4 - dX
	bu = 0
	if as == bu {
		goto bV
	}
	fm = Kd ^ -1
	if 23 <= uint32(cF) {
		goto bW
	}
	ic = fm
	id = as
	fs = cF
bX:
	if 8 <= uint32(fs) {
		goto bY
	}
	ft = ic
	b6 = id
	b7 = fs
bZ:
	if b7 == 0 {
		b8 = ft
		goto c
	}
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	Ls = *(*int32)(unsafe.Add(a, uint32((Lr^ft)&255<<2)+uint32(_consts[213])))
	ih = Ls ^ int32(uint32(ft)>>8)
	if b7 == 1 {
		b8 = ih
		goto c
	}
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1)))
	s1 = 2
	Lu = *(*int32)(unsafe.Add(a, uint32((Lt^ih)&255<<(uint(s1)%32))+uint32(_consts[213])))
	ii = Lu ^ int32(uint32(ih)>>8)
	if b7 == s1 {
		b8 = ii
		goto c
	}
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+2)))
	Lw = *(*int32)(unsafe.Add(a, uint32((Lv^ii)&255<<2)+uint32(_consts[213])))
	ij = Lw ^ int32(uint32(ii)>>8)
	if b7 == 3 {
		b8 = ij
		goto c
	}
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+3)))
	Ly = *(*int32)(unsafe.Add(a, uint32((Lx^ij)&255<<2)+uint32(_consts[213])))
	ik = Ly ^ int32(uint32(ij)>>8)
	if b7 == 4 {
		b8 = ik
		goto c
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	LA = *(*int32)(unsafe.Add(a, uint32((Lz^ik)&255<<2)+uint32(_consts[213])))
	il = LA ^ int32(uint32(ik)>>8)
	if b7 == 5 {
		b8 = il
		goto c
	}
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+5)))
	LC = *(*int32)(unsafe.Add(a, uint32((LB^il)&255<<2)+uint32(_consts[213])))
	im = LC ^ int32(uint32(il)>>8)
	if b7 == 6 {
		b8 = im
		goto c
	}
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+6)))
	LE = *(*int32)(unsafe.Add(a, uint32((LD^im)&255<<2)+uint32(_consts[213])))
	b8 = LE ^ int32(uint32(im)>>8)
c:
	s2 = b8 ^ -1
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s2
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 103
	goto O
M:
	E1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+28))
	if E2 != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 91
	goto N
L:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(lc)+16))
	if f2 != 0 {
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 73
	goto M
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jq + fH
	xm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xn = 31
	*(*uint8)(unsafe.Add(a, uint32(jq+xm))) = uint8(xn)
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jr + fH
	xo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xp = 139
	*(*uint8)(unsafe.Add(a, uint32(jr+xo))) = uint8(xp)
	js = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = js + fH
	xq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xr = 8
	*(*uint8)(unsafe.Add(a, uint32(js+xq))) = uint8(xr)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cQ == 0 {
		goto b5
	}
	xR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	xS = *(*int32)(unsafe.Add(a, uint32(cQ)+28))
	xT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	xU = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	xV = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jQ + 1
	jR = 2
	xW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jS = 0
	if xU != 0 {
		goto b6
	}
	jT = jS
b7:
	if xV != 0 {
		goto b8
	}
	jU = 0
b9:
	if xS != 0 {
		goto ca
	}
	jV = 0
cb:
	if xR != 0 {
		goto cc
	}
	jW = 0
cd:
	xX = base.B2i32(xT != jS) | jT | jU | jV | jW
	*(*uint8)(unsafe.Add(a, uint32(jQ+xW))) = uint8(xX)
	xY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	en = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jX + en
	x0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jX+x0))) = uint8(xZ)
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jY + en
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x4 = int32(uint32(x2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(jY+x3))) = uint8(x4)
	x5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(x5)+6)))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jZ + en
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jZ+x7))) = uint8(x6)
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(x8)+7)))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j0 + en
	ya = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(j0+ya))) = uint8(x9)
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if j1 != 9 {
		goto ce
	}
	j5 = jR
cf:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j6 + j7
	yc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(j6+yc))) = uint8(j5)
	yd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j8 + j7
	yf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(j8+yf))) = uint8(ye)
	fI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	yg = *(*int32)(unsafe.Add(a, uint32(fI)+16))
	if yg != 0 {
		goto cg
	}
	kc = fI
ch:
	yo = *(*int32)(unsafe.Add(a, uint32(kc)+44))
	if yo != 0 {
		goto ci
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto L
ck:
	zQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lb = zQ
	goto a2
b5:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jt + dh
	xs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(jt+xs))) = uint8(di)
	ju = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ju + dh
	xt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ju+xt))) = uint8(di)
	jv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jv + dh
	xu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jv+xu))) = uint8(di)
	jw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jw + dh
	xv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jw+xv))) = uint8(di)
	jx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jx + dh
	xw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jx+xw))) = uint8(di)
	jy = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if jy != 9 {
		goto cl
	}
	jC = 2
cm:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jD + jE
	xy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(jD+xy))) = uint8(jC)
	jF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jF + jE
	xz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xA = 3
	*(*uint8)(unsafe.Add(a, uint32(jF+xz))) = uint8(xA)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	if jG == 16 {
		goto cn
	}
	if jG < 8 {
		goto co
	}
	jL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jL + 1
	xF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(jL+xF))) = uint8(xG)
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))) = uint16(xH)
	xI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	jM = xI - 8
cp:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206]))) = jM
co:
	jN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(jN) < uint32(jO) {
		goto cq
	}
	aK = jO
cr:
	if aK == 0 {
		goto V
	}
	if aK != 0 {
		goto cs
	}
ct:
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = xL + aK
	xM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = xM + aK
	xN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = xN + aK
	xO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = xO - aK
	jP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jP - aK
	if jP != aK {
		goto V
	}
	xP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = xP
V:
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if xQ == 0 {
		goto ck
	}
	aB = l0
	aC = c
	aD = B
	aE = y
	aF = A
	aG = x
	goto b
cl:
	jz = 4
	xx = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 1 < xx {
		goto cu
	}
	jA = 0
cv:
	if jy < 2 {
		goto cw
	}
	jB = jA
cx:
	jC = jB
	goto cm
cu:
	jA = jz
	goto cv
cw:
	jB = jz
	goto cx
cn:
	jH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jI = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jH + jI
	xB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(jH+xB))) = uint8(xC)
	jJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jJ + jI
	xD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(jJ+xD))) = uint8(xE)
	jK = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))) = uint16(jK)
	jM = jK
	goto cp
cq:
	aK = jN
	goto cr
cs:
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	xK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, xJ, xK, aK)
	goto ct
b6:
	jT = jR
	goto b7
b8:
	jU = 4
	goto b9
ca:
	jV = 8
	goto cb
cc:
	jW = 16
	goto cd
ce:
	j2 = 4
	yb = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 1 < yb {
		goto cy
	}
	j3 = 0
cz:
	if j1 < 2 {
		goto cA
	}
	j4 = j3
cB:
	j5 = j4
	goto cf
cy:
	j3 = j2
	goto cz
cA:
	j4 = j2
	goto cB
cg:
	yh = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ka = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j9 + ka
	yi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(j9+yi))) = uint8(yh)
	yj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kb + ka
	yl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ym = int32(uint32(yk) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(kb+yl))) = uint8(ym)
	yn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kc = yn
	goto ch
ci:
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = 0
	if al == bf {
		goto cC
	}
	eo = yp ^ -1
	if 23 <= uint32(cd) {
		goto cD
	}
	fS = eo
	fT = al
	eu = cd
cE:
	if 8 <= uint32(eu) {
		goto cF
	}
	ev = fS
	bE = fT
	bF = eu
cG:
	if bF == 0 {
		bG = ev
		goto d
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	zD = *(*int32)(unsafe.Add(a, uint32((zC^ev)&255<<2)+uint32(_consts[213])))
	fW = zD ^ int32(uint32(ev)>>8)
	if bF == 1 {
		bG = fW
		goto d
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	k9 = 2
	zF = *(*int32)(unsafe.Add(a, uint32((zE^fW)&255<<(uint(k9)%32))+uint32(_consts[213])))
	fX = zF ^ int32(uint32(fW)>>8)
	if bF == k9 {
		bG = fX
		goto d
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	zH = *(*int32)(unsafe.Add(a, uint32((zG^fX)&255<<2)+uint32(_consts[213])))
	fY = zH ^ int32(uint32(fX)>>8)
	if bF == 3 {
		bG = fY
		goto d
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	zJ = *(*int32)(unsafe.Add(a, uint32((zI^fY)&255<<2)+uint32(_consts[213])))
	fZ = zJ ^ int32(uint32(fY)>>8)
	if bF == 4 {
		bG = fZ
		goto d
	}
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	zL = *(*int32)(unsafe.Add(a, uint32((zK^fZ)&255<<2)+uint32(_consts[213])))
	f0 = zL ^ int32(uint32(fZ)>>8)
	if bF == 5 {
		bG = f0
		goto d
	}
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	zN = *(*int32)(unsafe.Add(a, uint32((zM^f0)&255<<2)+uint32(_consts[213])))
	f1 = zN ^ int32(uint32(f0)>>8)
	if bF == 6 {
		bG = f1
		goto d
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+6)))
	zP = *(*int32)(unsafe.Add(a, uint32((zO^f1)&255<<2)+uint32(_consts[213])))
	bG = zP ^ int32(uint32(f1)>>8)
d:
	la = bG ^ -1
cH:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = la
	goto cj
cC:
	la = 0
	goto cH
cD:
	if al&3 == 0 {
		cR = eo
		ce = al
		cS = cd
		goto o
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	yr = *(*int32)(unsafe.Add(a, uint32((yq^eo)&255<<2)+uint32(_consts[213])))
	fJ = yr ^ int32(uint32(eo)>>8)
	kd = 1
	ke = cd - kd
	fK = 0
	kf = al + kd
	if base.B2i32(ke == fK)|base.B2i32(kf&3 == fK) == fK {
		goto cI
	}
	cR = fJ
	ce = kf
	cS = ke
o:
	fR = base.I32_div_u_s(cS, int32(20))
	kl = fR - 1
	if kl != 0 {
		goto cJ
	}
	kz = cR
	cg = ce
	kA = bf
	kB = bf
	kC = bf
	kD = bf
cK:
	yX = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	yY = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	yZ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	y0 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	y1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	kE = y1 ^ kz
	D = 8
	E = 255
	F = 2
	y2 = *(*int32)(unsafe.Add(a, uint32(kE&E<<(uint(F)%32))+uint32(_consts[213])))
	kF = int32(uint32(kE)>>(uint(D)%32)) ^ y2
	y3 = *(*int32)(unsafe.Add(a, uint32(kF&E<<(uint(F)%32))+uint32(_consts[213])))
	kG = int32(uint32(kF)>>(uint(D)%32)) ^ y3
	y4 = *(*int32)(unsafe.Add(a, uint32(kG&E<<(uint(F)%32))+uint32(_consts[213])))
	kH = int32(uint32(kG)>>(uint(D)%32)) ^ y4
	y5 = *(*int32)(unsafe.Add(a, uint32(kH&E<<(uint(F)%32))+uint32(_consts[213])))
	kI = y0 ^ (y5 ^ kD) ^ int32(uint32(kH)>>(uint(D)%32))
	y6 = *(*int32)(unsafe.Add(a, uint32(kI&E<<(uint(F)%32))+uint32(_consts[213])))
	kJ = int32(uint32(kI)>>(uint(D)%32)) ^ y6
	y7 = *(*int32)(unsafe.Add(a, uint32(kJ&E<<(uint(F)%32))+uint32(_consts[213])))
	kK = int32(uint32(kJ)>>(uint(D)%32)) ^ y7
	y8 = *(*int32)(unsafe.Add(a, uint32(kK&E<<(uint(F)%32))+uint32(_consts[213])))
	kL = int32(uint32(kK)>>(uint(D)%32)) ^ y8
	y9 = *(*int32)(unsafe.Add(a, uint32(kL&E<<(uint(F)%32))+uint32(_consts[213])))
	kM = yZ ^ (y9 ^ kC) ^ int32(uint32(kL)>>(uint(D)%32))
	za = *(*int32)(unsafe.Add(a, uint32(kM&E<<(uint(F)%32))+uint32(_consts[213])))
	kN = int32(uint32(kM)>>(uint(D)%32)) ^ za
	zb = *(*int32)(unsafe.Add(a, uint32(kN&E<<(uint(F)%32))+uint32(_consts[213])))
	kO = int32(uint32(kN)>>(uint(D)%32)) ^ zb
	zc = *(*int32)(unsafe.Add(a, uint32(kO&E<<(uint(F)%32))+uint32(_consts[213])))
	kP = int32(uint32(kO)>>(uint(D)%32)) ^ zc
	zd = *(*int32)(unsafe.Add(a, uint32(kP&E<<(uint(F)%32))+uint32(_consts[213])))
	kQ = yY ^ (zd ^ kB) ^ int32(uint32(kP)>>(uint(D)%32))
	ze = *(*int32)(unsafe.Add(a, uint32(kQ&E<<(uint(F)%32))+uint32(_consts[213])))
	kR = int32(uint32(kQ)>>(uint(D)%32)) ^ ze
	zf = *(*int32)(unsafe.Add(a, uint32(kR&E<<(uint(F)%32))+uint32(_consts[213])))
	kS = int32(uint32(kR)>>(uint(D)%32)) ^ zf
	zg = *(*int32)(unsafe.Add(a, uint32(kS&E<<(uint(F)%32))+uint32(_consts[213])))
	kT = int32(uint32(kS)>>(uint(D)%32)) ^ zg
	zh = *(*int32)(unsafe.Add(a, uint32(kT&E<<(uint(F)%32))+uint32(_consts[213])))
	kU = yX ^ (zh ^ kA) ^ int32(uint32(kT)>>(uint(D)%32))
	zi = *(*int32)(unsafe.Add(a, uint32(kU&E<<(uint(F)%32))+uint32(_consts[213])))
	kV = int32(uint32(kU)>>(uint(D)%32)) ^ zi
	zj = *(*int32)(unsafe.Add(a, uint32(kV&E<<(uint(F)%32))+uint32(_consts[213])))
	kW = int32(uint32(kV)>>(uint(D)%32)) ^ zj
	zk = *(*int32)(unsafe.Add(a, uint32(kW&E<<(uint(F)%32))+uint32(_consts[213])))
	kX = int32(uint32(kW)>>(uint(D)%32)) ^ zk
	zl = *(*int32)(unsafe.Add(a, uint32(kX&E<<(uint(F)%32))+uint32(_consts[213])))
	fS = int32(uint32(kX)>>(uint(D)%32)) ^ zl
	fT = cg + 20
	eu = fR*-20 + cS
	goto cE
cI:
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	fL = 2
	yt = *(*int32)(unsafe.Add(a, uint32((ys^fJ)&255<<(uint(fL)%32))+uint32(_consts[213])))
	fM = yt ^ int32(uint32(fJ)>>8)
	kg = cd - fL
	fN = 0
	kh = al + fL
	if base.B2i32(kg == fN)|base.B2i32(kh&3 == fN) != fN {
		cR = fM
		ce = kh
		cS = kg
		goto o
	}
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	yv = *(*int32)(unsafe.Add(a, uint32((yu^fM)&255<<2)+uint32(_consts[213])))
	fO = yv ^ int32(uint32(fM)>>8)
	fP = 3
	ki = cd - fP
	fQ = 0
	kj = al + fP
	if base.B2i32(ki == fQ)|base.B2i32(kj&fP == fQ) != fQ {
		cR = fO
		ce = kj
		cS = ki
		goto o
	}
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	yx = *(*int32)(unsafe.Add(a, uint32((yw^fO)&255<<2)+uint32(_consts[213])))
	kk = 4
	cR = yx ^ int32(uint32(fO)>>8)
	ce = al + kk
	cS = cd - kk
	goto o
cJ:
	km = cR
	cf = ce
	kn = kl
	ko = bf
	kp = bf
	kq = bf
	kr = bf
cL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	yy = *(*int32)(unsafe.Add(a, uint32(cf)))
	ep = yy ^ km
	dj = 6
	ad = 1020
	yz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dj)%32))&ad)+uint32(_consts[214])))
	dk = 255
	dl = 2
	yA = *(*int32)(unsafe.Add(a, uint32(ep&dk<<(uint(dl)%32))+uint32(_consts[215])))
	dm = 14
	yB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dm)%32))&ad)+uint32(_consts[216])))
	dn = 22
	yC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dn)%32))&ad)+uint32(_consts[217])))
	ks = yz ^ yA ^ yB ^ yC
	yD = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	eq = yD ^ ko
	yE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dj)%32))&ad)+uint32(_consts[214])))
	yF = *(*int32)(unsafe.Add(a, uint32(eq&dk<<(uint(dl)%32))+uint32(_consts[215])))
	yG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dm)%32))&ad)+uint32(_consts[216])))
	yH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dn)%32))&ad)+uint32(_consts[217])))
	kt = yE ^ yF ^ yG ^ yH
	yI = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	er = yI ^ kp
	yJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dj)%32))&ad)+uint32(_consts[214])))
	yK = *(*int32)(unsafe.Add(a, uint32(er&dk<<(uint(dl)%32))+uint32(_consts[215])))
	yL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dm)%32))&ad)+uint32(_consts[216])))
	yM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dn)%32))&ad)+uint32(_consts[217])))
	ku = yJ ^ yK ^ yL ^ yM
	yN = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	es = yN ^ kq
	yO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(es)>>(uint(dj)%32))&ad)+uint32(_consts[214])))
	yP = *(*int32)(unsafe.Add(a, uint32(es&dk<<(uint(dl)%32))+uint32(_consts[215])))
	yQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(es)>>(uint(dm)%32))&ad)+uint32(_consts[216])))
	yR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(es)>>(uint(dn)%32))&ad)+uint32(_consts[217])))
	kv = yO ^ yP ^ yQ ^ yR
	yS = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	et = yS ^ kr
	yT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(et)>>(uint(dj)%32))&ad)+uint32(_consts[214])))
	yU = *(*int32)(unsafe.Add(a, uint32(et&dk<<(uint(dl)%32))+uint32(_consts[215])))
	yV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(et)>>(uint(dm)%32))&ad)+uint32(_consts[216])))
	yW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(et)>>(uint(dn)%32))&ad)+uint32(_consts[217])))
	kw = yT ^ yU ^ yV ^ yW
	kx = kn - 1
	if kx != 0 {
		km = ks
		cf = cf + 20
		kn = kx
		ko = kt
		kp = ku
		kq = kv
		kr = kw
		goto cL
	}
	ky = 20
	kz = ks
	cg = ce + fR*ky - ky
	kA = kt
	kB = ku
	kC = kv
	kD = kw
	goto cK
cF:
	fU = fS
	aL = fT
	kY = eu
cM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bD = 255
	bg = 2
	zn = *(*int32)(unsafe.Add(a, uint32((zm^fU)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	aM = 8
	kZ = zn ^ int32(uint32(fU)>>(uint(aM)%32))
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	zp = *(*int32)(unsafe.Add(a, uint32((zo^kZ)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k0 = int32(uint32(kZ)>>(uint(aM)%32)) ^ zp
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(aL+bg))))
	zr = *(*int32)(unsafe.Add(a, uint32((zq^k0)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k1 = int32(uint32(k0)>>(uint(aM)%32)) ^ zr
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(aL+3))))
	zt = *(*int32)(unsafe.Add(a, uint32((zs^k1)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k2 = int32(uint32(k1)>>(uint(aM)%32)) ^ zt
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(aL+4))))
	zv = *(*int32)(unsafe.Add(a, uint32((zu^k2)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k3 = int32(uint32(k2)>>(uint(aM)%32)) ^ zv
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(aL+5))))
	zx = *(*int32)(unsafe.Add(a, uint32((zw^k3)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k4 = int32(uint32(k3)>>(uint(aM)%32)) ^ zx
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(aL+6))))
	zz = *(*int32)(unsafe.Add(a, uint32((zy^k4)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k5 = int32(uint32(k4)>>(uint(aM)%32)) ^ zz
	k6 = 7
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(aL+k6))))
	zB = *(*int32)(unsafe.Add(a, uint32((zA^k5)&bD<<(uint(bg)%32))+uint32(_consts[213])))
	k7 = int32(uint32(k5)>>(uint(aM)%32)) ^ zB
	k8 = aL + aM
	fV = kY - aM
	if uint32(k6) < uint32(fV) {
		fU = k7
		aL = k8
		kY = fV
		goto cM
	}
	ev = k7
	bE = k8
	bF = fV
	goto cG
b3:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+12))
	zR = int32(*(*uint16)(unsafe.Add(a, uint32(lc)+20)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f4 = zR - f3
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ld) < uint32(f4+ch) {
		goto cN
	}
	dz = ch
	eN = f4
	nA = f2
	nB = f3
cO:
	if eN != 0 {
		goto cP
	}
cQ:
	Dw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gM = Dw + eN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gM
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+44))
	nC = 0
	if base.B2i32(Dy == nC)|base.B2i32(uint32(gM) <= uint32(dz)) == nC {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b4
cN:
	ew = ld - ch
	if ew != 0 {
		goto cT
	}
cU:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f5
	zT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+44))
	le = 0
	if base.B2i32(zU == le)|base.B2i32(uint32(f5) <= uint32(ch)) == le {
		goto cV
	}
cW:
	Bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Bn + ew
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	me = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	if me == 16 {
		goto cX
	}
	if me < 8 {
		goto cY
	}
	mj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mj + 1
	Bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(mj+Bs))) = uint8(Bt)
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))) = uint16(Bu)
	Bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	mk = Bv - 8
cZ:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206]))) = mk
cY:
	ml = *(*int32)(unsafe.Add(a, uint32(i)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ml) < uint32(mm) {
		goto c0
	}
	aP = mm
c1:
	if aP == 0 {
		goto W
	}
	if aP != 0 {
		goto c2
	}
c3:
	By = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = By + aP
	Bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Bz + aP
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BA + aP
	BB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = BB - aP
	mn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mn - aP
	if aP != mn {
		goto W
	}
	BC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = BC
W:
	BD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if BD != 0 {
		aB = l0
		aC = c
		aD = B
		aE = y
		aF = A
		aG = x
		goto b
	}
	gq = f4 - ew
	mo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(mo) < uint32(gq) {
		goto c4
	}
	nz = gq
c5:
	Ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+16))
	dz = 0
	eN = nz
	nA = Du
	nB = Ds
	goto cO
cT:
	zS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, zS+ch, f2+f3, ew)
	goto cU
cV:
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	zW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = zW + ch
	ci = f5 - ch
	bh = 0
	if am == bh {
		goto c6
	}
	ex = zV ^ -1
	if 23 <= uint32(ci) {
		goto c7
	}
	gf = ex
	gg = am
	eD = ci
c8:
	if 8 <= uint32(eD) {
		goto c9
	}
	eE = gf
	bI = gg
	bJ = eD
da:
	if bJ == 0 {
		bK = eE
		goto e
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	Ba = *(*int32)(unsafe.Add(a, uint32((A9^eE)&255<<2)+uint32(_consts[213])))
	gj = Ba ^ int32(uint32(eE)>>8)
	if bJ == 1 {
		bK = gj
		goto e
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+1)))
	mc = 2
	Bc = *(*int32)(unsafe.Add(a, uint32((Bb^gj)&255<<(uint(mc)%32))+uint32(_consts[213])))
	gk = Bc ^ int32(uint32(gj)>>8)
	if bJ == mc {
		bK = gk
		goto e
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	Be = *(*int32)(unsafe.Add(a, uint32((Bd^gk)&255<<2)+uint32(_consts[213])))
	gl = Be ^ int32(uint32(gk)>>8)
	if bJ == 3 {
		bK = gl
		goto e
	}
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+3)))
	Bg = *(*int32)(unsafe.Add(a, uint32((Bf^gl)&255<<2)+uint32(_consts[213])))
	gm = Bg ^ int32(uint32(gl)>>8)
	if bJ == 4 {
		bK = gm
		goto e
	}
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	Bi = *(*int32)(unsafe.Add(a, uint32((Bh^gm)&255<<2)+uint32(_consts[213])))
	gn = Bi ^ int32(uint32(gm)>>8)
	if bJ == 5 {
		bK = gn
		goto e
	}
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	Bk = *(*int32)(unsafe.Add(a, uint32((Bj^gn)&255<<2)+uint32(_consts[213])))
	gp = Bk ^ int32(uint32(gn)>>8)
	if bJ == 6 {
		bK = gp
		goto e
	}
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+6)))
	Bm = *(*int32)(unsafe.Add(a, uint32((Bl^gp)&255<<2)+uint32(_consts[213])))
	bK = Bm ^ int32(uint32(gp)>>8)
e:
	md = bK ^ -1
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = md
	goto cW
c6:
	md = 0
	goto db
c7:
	if am&3 == 0 {
		cT = ex
		cj = am
		cU = ci
		goto p
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	zY = *(*int32)(unsafe.Add(a, uint32((zX^ex)&255<<2)+uint32(_consts[213])))
	f6 = zY ^ int32(uint32(ex)>>8)
	lf = 1
	lg = ci - lf
	f7 = 0
	lh = am + lf
	if base.B2i32(lg == f7)|base.B2i32(lh&3 == f7) == f7 {
		goto dc
	}
	cT = f6
	cj = lh
	cU = lg
p:
	ge = base.I32_div_u_s(cU, int32(20))
	ln = ge - 1
	if ln != 0 {
		goto dd
	}
	lB = cT
	cl = cj
	lC = bh
	lD = bh
	lE = bh
	lF = bh
de:
	Au = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	Av = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Aw = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Ax = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(cl)))
	lG = Ay ^ lB
	G = 8
	H = 255
	I = 2
	Az = *(*int32)(unsafe.Add(a, uint32(lG&H<<(uint(I)%32))+uint32(_consts[213])))
	lH = int32(uint32(lG)>>(uint(G)%32)) ^ Az
	AA = *(*int32)(unsafe.Add(a, uint32(lH&H<<(uint(I)%32))+uint32(_consts[213])))
	lI = int32(uint32(lH)>>(uint(G)%32)) ^ AA
	AB = *(*int32)(unsafe.Add(a, uint32(lI&H<<(uint(I)%32))+uint32(_consts[213])))
	lJ = int32(uint32(lI)>>(uint(G)%32)) ^ AB
	AC = *(*int32)(unsafe.Add(a, uint32(lJ&H<<(uint(I)%32))+uint32(_consts[213])))
	lK = Ax ^ (AC ^ lF) ^ int32(uint32(lJ)>>(uint(G)%32))
	AD = *(*int32)(unsafe.Add(a, uint32(lK&H<<(uint(I)%32))+uint32(_consts[213])))
	lL = int32(uint32(lK)>>(uint(G)%32)) ^ AD
	AE = *(*int32)(unsafe.Add(a, uint32(lL&H<<(uint(I)%32))+uint32(_consts[213])))
	lM = int32(uint32(lL)>>(uint(G)%32)) ^ AE
	AF = *(*int32)(unsafe.Add(a, uint32(lM&H<<(uint(I)%32))+uint32(_consts[213])))
	lN = int32(uint32(lM)>>(uint(G)%32)) ^ AF
	AG = *(*int32)(unsafe.Add(a, uint32(lN&H<<(uint(I)%32))+uint32(_consts[213])))
	lO = Aw ^ (AG ^ lE) ^ int32(uint32(lN)>>(uint(G)%32))
	AH = *(*int32)(unsafe.Add(a, uint32(lO&H<<(uint(I)%32))+uint32(_consts[213])))
	lP = int32(uint32(lO)>>(uint(G)%32)) ^ AH
	AI = *(*int32)(unsafe.Add(a, uint32(lP&H<<(uint(I)%32))+uint32(_consts[213])))
	lQ = int32(uint32(lP)>>(uint(G)%32)) ^ AI
	AJ = *(*int32)(unsafe.Add(a, uint32(lQ&H<<(uint(I)%32))+uint32(_consts[213])))
	lR = int32(uint32(lQ)>>(uint(G)%32)) ^ AJ
	AK = *(*int32)(unsafe.Add(a, uint32(lR&H<<(uint(I)%32))+uint32(_consts[213])))
	lS = Av ^ (AK ^ lD) ^ int32(uint32(lR)>>(uint(G)%32))
	AL = *(*int32)(unsafe.Add(a, uint32(lS&H<<(uint(I)%32))+uint32(_consts[213])))
	lT = int32(uint32(lS)>>(uint(G)%32)) ^ AL
	AM = *(*int32)(unsafe.Add(a, uint32(lT&H<<(uint(I)%32))+uint32(_consts[213])))
	lU = int32(uint32(lT)>>(uint(G)%32)) ^ AM
	AN = *(*int32)(unsafe.Add(a, uint32(lU&H<<(uint(I)%32))+uint32(_consts[213])))
	lV = int32(uint32(lU)>>(uint(G)%32)) ^ AN
	AO = *(*int32)(unsafe.Add(a, uint32(lV&H<<(uint(I)%32))+uint32(_consts[213])))
	lW = Au ^ (AO ^ lC) ^ int32(uint32(lV)>>(uint(G)%32))
	AP = *(*int32)(unsafe.Add(a, uint32(lW&H<<(uint(I)%32))+uint32(_consts[213])))
	lX = int32(uint32(lW)>>(uint(G)%32)) ^ AP
	AQ = *(*int32)(unsafe.Add(a, uint32(lX&H<<(uint(I)%32))+uint32(_consts[213])))
	lY = int32(uint32(lX)>>(uint(G)%32)) ^ AQ
	AR = *(*int32)(unsafe.Add(a, uint32(lY&H<<(uint(I)%32))+uint32(_consts[213])))
	lZ = int32(uint32(lY)>>(uint(G)%32)) ^ AR
	AS = *(*int32)(unsafe.Add(a, uint32(lZ&H<<(uint(I)%32))+uint32(_consts[213])))
	gf = int32(uint32(lZ)>>(uint(G)%32)) ^ AS
	gg = cl + 20
	eD = ge*-20 + cU
	goto c8
dc:
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	f8 = 2
	z0 = *(*int32)(unsafe.Add(a, uint32((zZ^f6)&255<<(uint(f8)%32))+uint32(_consts[213])))
	f9 = z0 ^ int32(uint32(f6)>>8)
	li = ci - f8
	ga = 0
	lj = am + f8
	if base.B2i32(li == ga)|base.B2i32(lj&3 == ga) != ga {
		cT = f9
		cj = lj
		cU = li
		goto p
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	z2 = *(*int32)(unsafe.Add(a, uint32((z1^f9)&255<<2)+uint32(_consts[213])))
	gb = z2 ^ int32(uint32(f9)>>8)
	gc = 3
	lk = ci - gc
	gd = 0
	ll = am + gc
	if base.B2i32(lk == gd)|base.B2i32(ll&gc == gd) != gd {
		cT = gb
		cj = ll
		cU = lk
		goto p
	}
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	z4 = *(*int32)(unsafe.Add(a, uint32((z3^gb)&255<<2)+uint32(_consts[213])))
	lm = 4
	cT = z4 ^ int32(uint32(gb)>>8)
	cj = am + lm
	cU = ci - lm
	goto p
dd:
	lo = cT
	ck = cj
	lp = ln
	lq = bh
	lr = bh
	ls = bh
	lt = bh
df:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	ey = z5 ^ lo
	do = 6
	ae = 1020
	z6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(do)%32))&ae)+uint32(_consts[214])))
	dp = 255
	dq = 2
	z7 = *(*int32)(unsafe.Add(a, uint32(ey&dp<<(uint(dq)%32))+uint32(_consts[215])))
	dr = 14
	z8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dr)%32))&ae)+uint32(_consts[216])))
	ds = 22
	z9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(ds)%32))&ae)+uint32(_consts[217])))
	lu = z6 ^ z7 ^ z8 ^ z9
	Aa = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	ez = Aa ^ lq
	Ab = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(do)%32))&ae)+uint32(_consts[214])))
	Ac = *(*int32)(unsafe.Add(a, uint32(ez&dp<<(uint(dq)%32))+uint32(_consts[215])))
	Ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(dr)%32))&ae)+uint32(_consts[216])))
	Ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(ds)%32))&ae)+uint32(_consts[217])))
	lv = Ab ^ Ac ^ Ad ^ Ae
	Af = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	eA = Af ^ lr
	Ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>(uint(do)%32))&ae)+uint32(_consts[214])))
	Ah = *(*int32)(unsafe.Add(a, uint32(eA&dp<<(uint(dq)%32))+uint32(_consts[215])))
	Ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>(uint(dr)%32))&ae)+uint32(_consts[216])))
	Aj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>(uint(ds)%32))&ae)+uint32(_consts[217])))
	lw = Ag ^ Ah ^ Ai ^ Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	eB = Ak ^ ls
	Al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>(uint(do)%32))&ae)+uint32(_consts[214])))
	Am = *(*int32)(unsafe.Add(a, uint32(eB&dp<<(uint(dq)%32))+uint32(_consts[215])))
	An = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>(uint(dr)%32))&ae)+uint32(_consts[216])))
	Ao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>(uint(ds)%32))&ae)+uint32(_consts[217])))
	lx = Al ^ Am ^ An ^ Ao
	Ap = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	eC = Ap ^ lt
	Aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eC)>>(uint(do)%32))&ae)+uint32(_consts[214])))
	Ar = *(*int32)(unsafe.Add(a, uint32(eC&dp<<(uint(dq)%32))+uint32(_consts[215])))
	As = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eC)>>(uint(dr)%32))&ae)+uint32(_consts[216])))
	At = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eC)>>(uint(ds)%32))&ae)+uint32(_consts[217])))
	ly = Aq ^ Ar ^ As ^ At
	lz = lp - 1
	if lz != 0 {
		lo = lu
		ck = ck + 20
		lp = lz
		lq = lv
		lr = lw
		ls = lx
		lt = ly
		goto df
	}
	lA = 20
	lB = lu
	cl = cj + ge*lA - lA
	lC = lv
	lD = lw
	lE = lx
	lF = ly
	goto de
c9:
	gh = gf
	aN = gg
	l1 = eD
dg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bH = 255
	bi = 2
	AU = *(*int32)(unsafe.Add(a, uint32((AT^gh)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	aO = 8
	l2 = AU ^ int32(uint32(gh)>>(uint(aO)%32))
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	AW = *(*int32)(unsafe.Add(a, uint32((AV^l2)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	l3 = int32(uint32(l2)>>(uint(aO)%32)) ^ AW
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(aN+bi))))
	AY = *(*int32)(unsafe.Add(a, uint32((AX^l3)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	l4 = int32(uint32(l3)>>(uint(aO)%32)) ^ AY
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+3))))
	A0 = *(*int32)(unsafe.Add(a, uint32((AZ^l4)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	l5 = int32(uint32(l4)>>(uint(aO)%32)) ^ A0
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+4))))
	A2 = *(*int32)(unsafe.Add(a, uint32((A1^l5)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	l6 = int32(uint32(l5)>>(uint(aO)%32)) ^ A2
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+5))))
	A4 = *(*int32)(unsafe.Add(a, uint32((A3^l6)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	l7 = int32(uint32(l6)>>(uint(aO)%32)) ^ A4
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+6))))
	A6 = *(*int32)(unsafe.Add(a, uint32((A5^l7)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	l8 = int32(uint32(l7)>>(uint(aO)%32)) ^ A6
	l9 = 7
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+l9))))
	A8 = *(*int32)(unsafe.Add(a, uint32((A7^l8)&bH<<(uint(bi)%32))+uint32(_consts[213])))
	ma = int32(uint32(l8)>>(uint(aO)%32)) ^ A8
	mb = aN + aO
	gi = l1 - aO
	if uint32(l9) < uint32(gi) {
		gh = ma
		aN = mb
		l1 = gi
		goto dg
	}
	eE = ma
	bI = mb
	bJ = gi
	goto da
cX:
	mf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	mg = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mf + mg
	Bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(mf+Bo))) = uint8(Bp)
	mh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mh + mg
	Bq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(mh+Bq))) = uint8(Br)
	mi = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))) = uint16(mi)
	mk = mi
	goto cZ
c0:
	aP = ml
	goto c1
c2:
	Bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, Bw, Bx, aP)
	goto c3
c4:
	mp = gq
	dt = mo
dh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if dt != 0 {
		goto di
	}
dj:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	BI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+44))
	gr = 0
	if base.B2i32(BJ == gr)|base.B2i32(bj == gr) == gr {
		goto dk
	}
dl:
	Db = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Db + dt
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	no = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	if no == 16 {
		goto dm
	}
	if no < 8 {
		goto dn
	}
	nt = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = nt + 1
	Dg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(nt+Dg))) = uint8(Dh)
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))) = uint16(Di)
	Dj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	nu = Dj - 8
do:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206]))) = nu
dn:
	nv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(nv) < uint32(nw) {
		goto dp
	}
	aS = nw
dq:
	if aS == 0 {
		goto X
	}
	if aS != 0 {
		goto dr
	}
ds:
	Dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Dm + aS
	Dn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Dn + aS
	Do = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Do + aS
	Dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Dp - aS
	nx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = nx - aS
	if aS != nx {
		goto X
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Dq
X:
	Dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Dr != 0 {
		aB = l0
		aC = c
		aD = B
		aE = y
		aF = A
		aG = x
		goto b
	}
	gL = mp - dt
	ny = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ny) < uint32(gL) {
		mp = gL
		dt = ny
		goto dh
	}
	nz = gL
	goto c5
di:
	BE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	BF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+16))
	BH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, BE, BG+BH, dt)
	goto dj
dk:
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = 0
	if an == bk {
		goto dt
	}
	eF = BK ^ -1
	if 23 <= uint32(bj) {
		goto du
	}
	gB = eF
	gC = an
	eL = bj
dv:
	if 8 <= uint32(eL) {
		goto dw
	}
	eM = gB
	bM = gC
	bN = eL
dx:
	if bN == 0 {
		bO = eM
		goto f
	}
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	CY = *(*int32)(unsafe.Add(a, uint32((CX^eM)&255<<2)+uint32(_consts[213])))
	gF = CY ^ int32(uint32(eM)>>8)
	if bN == 1 {
		bO = gF
		goto f
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+1)))
	nm = 2
	C0 = *(*int32)(unsafe.Add(a, uint32((CZ^gF)&255<<(uint(nm)%32))+uint32(_consts[213])))
	gG = C0 ^ int32(uint32(gF)>>8)
	if bN == nm {
		bO = gG
		goto f
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+2)))
	C2 = *(*int32)(unsafe.Add(a, uint32((C1^gG)&255<<2)+uint32(_consts[213])))
	gH = C2 ^ int32(uint32(gG)>>8)
	if bN == 3 {
		bO = gH
		goto f
	}
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+3)))
	C4 = *(*int32)(unsafe.Add(a, uint32((C3^gH)&255<<2)+uint32(_consts[213])))
	gI = C4 ^ int32(uint32(gH)>>8)
	if bN == 4 {
		bO = gI
		goto f
	}
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	C6 = *(*int32)(unsafe.Add(a, uint32((C5^gI)&255<<2)+uint32(_consts[213])))
	gJ = C6 ^ int32(uint32(gI)>>8)
	if bN == 5 {
		bO = gJ
		goto f
	}
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+5)))
	C8 = *(*int32)(unsafe.Add(a, uint32((C7^gJ)&255<<2)+uint32(_consts[213])))
	gK = C8 ^ int32(uint32(gJ)>>8)
	if bN == 6 {
		bO = gK
		goto f
	}
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+6)))
	Da = *(*int32)(unsafe.Add(a, uint32((C9^gK)&255<<2)+uint32(_consts[213])))
	bO = Da ^ int32(uint32(gK)>>8)
f:
	nn = bO ^ -1
dy:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = nn
	goto dl
dt:
	nn = 0
	goto dy
du:
	if an&3 == 0 {
		cV = eF
		cm = an
		cW = bj
		goto q
	}
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	BM = *(*int32)(unsafe.Add(a, uint32((BL^eF)&255<<2)+uint32(_consts[213])))
	gs = BM ^ int32(uint32(eF)>>8)
	mq = 1
	mr = bj - mq
	gt = 0
	ms = an + mq
	if base.B2i32(mr == gt)|base.B2i32(ms&3 == gt) == gt {
		goto dz
	}
	cV = gs
	cm = ms
	cW = mr
q:
	gA = base.I32_div_u_s(cW, int32(20))
	my = gA - 1
	if my != 0 {
		goto dA
	}
	mM = cV
	co = cm
	mN = bk
	mO = bk
	mP = bk
	mQ = bk
dB:
	Ci = *(*int32)(unsafe.Add(a, uint32(co)+16))
	Cj = *(*int32)(unsafe.Add(a, uint32(co)+12))
	Ck = *(*int32)(unsafe.Add(a, uint32(co)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(co)+4))
	Cm = *(*int32)(unsafe.Add(a, uint32(co)))
	mR = Cm ^ mM
	J = 8
	K = 255
	L = 2
	Cn = *(*int32)(unsafe.Add(a, uint32(mR&K<<(uint(L)%32))+uint32(_consts[213])))
	mS = int32(uint32(mR)>>(uint(J)%32)) ^ Cn
	Co = *(*int32)(unsafe.Add(a, uint32(mS&K<<(uint(L)%32))+uint32(_consts[213])))
	mT = int32(uint32(mS)>>(uint(J)%32)) ^ Co
	Cp = *(*int32)(unsafe.Add(a, uint32(mT&K<<(uint(L)%32))+uint32(_consts[213])))
	mU = int32(uint32(mT)>>(uint(J)%32)) ^ Cp
	Cq = *(*int32)(unsafe.Add(a, uint32(mU&K<<(uint(L)%32))+uint32(_consts[213])))
	mV = Cl ^ (Cq ^ mQ) ^ int32(uint32(mU)>>(uint(J)%32))
	Cr = *(*int32)(unsafe.Add(a, uint32(mV&K<<(uint(L)%32))+uint32(_consts[213])))
	mW = int32(uint32(mV)>>(uint(J)%32)) ^ Cr
	Cs = *(*int32)(unsafe.Add(a, uint32(mW&K<<(uint(L)%32))+uint32(_consts[213])))
	mX = int32(uint32(mW)>>(uint(J)%32)) ^ Cs
	Ct = *(*int32)(unsafe.Add(a, uint32(mX&K<<(uint(L)%32))+uint32(_consts[213])))
	mY = int32(uint32(mX)>>(uint(J)%32)) ^ Ct
	Cu = *(*int32)(unsafe.Add(a, uint32(mY&K<<(uint(L)%32))+uint32(_consts[213])))
	mZ = Ck ^ (Cu ^ mP) ^ int32(uint32(mY)>>(uint(J)%32))
	Cv = *(*int32)(unsafe.Add(a, uint32(mZ&K<<(uint(L)%32))+uint32(_consts[213])))
	m0 = int32(uint32(mZ)>>(uint(J)%32)) ^ Cv
	Cw = *(*int32)(unsafe.Add(a, uint32(m0&K<<(uint(L)%32))+uint32(_consts[213])))
	m1 = int32(uint32(m0)>>(uint(J)%32)) ^ Cw
	Cx = *(*int32)(unsafe.Add(a, uint32(m1&K<<(uint(L)%32))+uint32(_consts[213])))
	m2 = int32(uint32(m1)>>(uint(J)%32)) ^ Cx
	Cy = *(*int32)(unsafe.Add(a, uint32(m2&K<<(uint(L)%32))+uint32(_consts[213])))
	m3 = Cj ^ (Cy ^ mO) ^ int32(uint32(m2)>>(uint(J)%32))
	Cz = *(*int32)(unsafe.Add(a, uint32(m3&K<<(uint(L)%32))+uint32(_consts[213])))
	m4 = int32(uint32(m3)>>(uint(J)%32)) ^ Cz
	CA = *(*int32)(unsafe.Add(a, uint32(m4&K<<(uint(L)%32))+uint32(_consts[213])))
	m5 = int32(uint32(m4)>>(uint(J)%32)) ^ CA
	CB = *(*int32)(unsafe.Add(a, uint32(m5&K<<(uint(L)%32))+uint32(_consts[213])))
	m6 = int32(uint32(m5)>>(uint(J)%32)) ^ CB
	CC = *(*int32)(unsafe.Add(a, uint32(m6&K<<(uint(L)%32))+uint32(_consts[213])))
	m7 = Ci ^ (CC ^ mN) ^ int32(uint32(m6)>>(uint(J)%32))
	CD = *(*int32)(unsafe.Add(a, uint32(m7&K<<(uint(L)%32))+uint32(_consts[213])))
	m8 = int32(uint32(m7)>>(uint(J)%32)) ^ CD
	CE = *(*int32)(unsafe.Add(a, uint32(m8&K<<(uint(L)%32))+uint32(_consts[213])))
	m9 = int32(uint32(m8)>>(uint(J)%32)) ^ CE
	CF = *(*int32)(unsafe.Add(a, uint32(m9&K<<(uint(L)%32))+uint32(_consts[213])))
	na = int32(uint32(m9)>>(uint(J)%32)) ^ CF
	CG = *(*int32)(unsafe.Add(a, uint32(na&K<<(uint(L)%32))+uint32(_consts[213])))
	gB = int32(uint32(na)>>(uint(J)%32)) ^ CG
	gC = co + 20
	eL = gA*-20 + cW
	goto dv
dz:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	gu = 2
	BO = *(*int32)(unsafe.Add(a, uint32((BN^gs)&255<<(uint(gu)%32))+uint32(_consts[213])))
	gv = BO ^ int32(uint32(gs)>>8)
	mt = bj - gu
	gw = 0
	mu = an + gu
	if base.B2i32(mt == gw)|base.B2i32(mu&3 == gw) != gw {
		cV = gv
		cm = mu
		cW = mt
		goto q
	}
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	BQ = *(*int32)(unsafe.Add(a, uint32((BP^gv)&255<<2)+uint32(_consts[213])))
	gx = BQ ^ int32(uint32(gv)>>8)
	gy = 3
	mv = bj - gy
	gz = 0
	mw = an + gy
	if base.B2i32(mv == gz)|base.B2i32(mw&gy == gz) != gz {
		cV = gx
		cm = mw
		cW = mv
		goto q
	}
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+3)))
	BS = *(*int32)(unsafe.Add(a, uint32((BR^gx)&255<<2)+uint32(_consts[213])))
	mx = 4
	cV = BS ^ int32(uint32(gx)>>8)
	cm = an + mx
	cW = bj - mx
	goto q
dA:
	mz = cV
	cn = cm
	mA = my
	mB = bk
	mC = bk
	mD = bk
	mE = bk
dC:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	BT = *(*int32)(unsafe.Add(a, uint32(cn)))
	eG = BT ^ mz
	du = 6
	af = 1020
	BU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(du)%32))&af)+uint32(_consts[214])))
	dv = 255
	dw = 2
	BV = *(*int32)(unsafe.Add(a, uint32(eG&dv<<(uint(dw)%32))+uint32(_consts[215])))
	dx = 14
	BW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dx)%32))&af)+uint32(_consts[216])))
	dy = 22
	BX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dy)%32))&af)+uint32(_consts[217])))
	mF = BU ^ BV ^ BW ^ BX
	BY = *(*int32)(unsafe.Add(a, uint32(cn+16)))
	eH = BY ^ mB
	BZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(du)%32))&af)+uint32(_consts[214])))
	B0 = *(*int32)(unsafe.Add(a, uint32(eH&dv<<(uint(dw)%32))+uint32(_consts[215])))
	B1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dx)%32))&af)+uint32(_consts[216])))
	B2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dy)%32))&af)+uint32(_consts[217])))
	mG = BZ ^ B0 ^ B1 ^ B2
	B3 = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	eI = B3 ^ mC
	B4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(du)%32))&af)+uint32(_consts[214])))
	B5 = *(*int32)(unsafe.Add(a, uint32(eI&dv<<(uint(dw)%32))+uint32(_consts[215])))
	B6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(dx)%32))&af)+uint32(_consts[216])))
	B7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(dy)%32))&af)+uint32(_consts[217])))
	mH = B4 ^ B5 ^ B6 ^ B7
	B8 = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	eJ = B8 ^ mD
	B9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eJ)>>(uint(du)%32))&af)+uint32(_consts[214])))
	Ca = *(*int32)(unsafe.Add(a, uint32(eJ&dv<<(uint(dw)%32))+uint32(_consts[215])))
	Cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eJ)>>(uint(dx)%32))&af)+uint32(_consts[216])))
	Cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eJ)>>(uint(dy)%32))&af)+uint32(_consts[217])))
	mI = B9 ^ Ca ^ Cb ^ Cc
	Cd = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	eK = Cd ^ mE
	Ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>(uint(du)%32))&af)+uint32(_consts[214])))
	Cf = *(*int32)(unsafe.Add(a, uint32(eK&dv<<(uint(dw)%32))+uint32(_consts[215])))
	Cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>(uint(dx)%32))&af)+uint32(_consts[216])))
	Ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>(uint(dy)%32))&af)+uint32(_consts[217])))
	mJ = Ce ^ Cf ^ Cg ^ Ch
	mK = mA - 1
	if mK != 0 {
		mz = mF
		cn = cn + 20
		mA = mK
		mB = mG
		mC = mH
		mD = mI
		mE = mJ
		goto dC
	}
	mL = 20
	mM = mF
	co = cm + gA*mL - mL
	mN = mG
	mO = mH
	mP = mI
	mQ = mJ
	goto dB
dw:
	gD = gB
	aQ = gC
	nb = eL
dD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bL = 255
	bl = 2
	CI = *(*int32)(unsafe.Add(a, uint32((CH^gD)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	aR = 8
	nc = CI ^ int32(uint32(gD)>>(uint(aR)%32))
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	CK = *(*int32)(unsafe.Add(a, uint32((CJ^nc)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	nd = int32(uint32(nc)>>(uint(aR)%32)) ^ CK
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+bl))))
	CM = *(*int32)(unsafe.Add(a, uint32((CL^nd)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	ne = int32(uint32(nd)>>(uint(aR)%32)) ^ CM
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	CO = *(*int32)(unsafe.Add(a, uint32((CN^ne)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	nf = int32(uint32(ne)>>(uint(aR)%32)) ^ CO
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+4))))
	CQ = *(*int32)(unsafe.Add(a, uint32((CP^nf)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	ng = int32(uint32(nf)>>(uint(aR)%32)) ^ CQ
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+5))))
	CS = *(*int32)(unsafe.Add(a, uint32((CR^ng)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	nh = int32(uint32(ng)>>(uint(aR)%32)) ^ CS
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+6))))
	CU = *(*int32)(unsafe.Add(a, uint32((CT^nh)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	ni = int32(uint32(nh)>>(uint(aR)%32)) ^ CU
	nj = 7
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+nj))))
	CW = *(*int32)(unsafe.Add(a, uint32((CV^ni)&bL<<(uint(bl)%32))+uint32(_consts[213])))
	nk = int32(uint32(ni)>>(uint(aR)%32)) ^ CW
	nl = aQ + aR
	gE = nb - aR
	if uint32(nj) < uint32(gE) {
		gD = nk
		aQ = nl
		nb = gE
		goto dD
	}
	eM = nk
	bM = nl
	bN = gE
	goto dx
dm:
	np = *(*int32)(unsafe.Add(a, uint32(j)+20))
	nq = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = np + nq
	Dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(np+Dc))) = uint8(Dd)
	nr = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = nr + nq
	De = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(nr+De))) = uint8(Df)
	ns = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))) = uint16(ns)
	nu = ns
	goto do
dp:
	aS = nv
	goto dq
dr:
	Dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Dl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, Dk, Dl, aS)
	goto ds
cP:
	Dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, Dv+dz, nA+nB, eN)
	goto cQ
cR:
	Dz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	DA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = DA + dz
	cp = gM - dz
	bm = 0
	if ao == bm {
		goto dE
	}
	eO = Dz ^ -1
	if 23 <= uint32(cp) {
		goto dF
	}
	gW = eO
	gX = ao
	eU = cp
dG:
	if 8 <= uint32(eU) {
		goto dH
	}
	eV = gW
	bQ = gX
	bR = eU
dI:
	if bR == 0 {
		bS = eV
		goto g
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	EO = *(*int32)(unsafe.Add(a, uint32((EN^eV)&255<<2)+uint32(_consts[213])))
	g0 = EO ^ int32(uint32(eV)>>8)
	if bR == 1 {
		bS = g0
		goto g
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	oz = 2
	EQ = *(*int32)(unsafe.Add(a, uint32((EP^g0)&255<<(uint(oz)%32))+uint32(_consts[213])))
	g1 = EQ ^ int32(uint32(g0)>>8)
	if bR == oz {
		bS = g1
		goto g
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+2)))
	ES = *(*int32)(unsafe.Add(a, uint32((ER^g1)&255<<2)+uint32(_consts[213])))
	g2 = ES ^ int32(uint32(g1)>>8)
	if bR == 3 {
		bS = g2
		goto g
	}
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+3)))
	EU = *(*int32)(unsafe.Add(a, uint32((ET^g2)&255<<2)+uint32(_consts[213])))
	g3 = EU ^ int32(uint32(g2)>>8)
	if bR == 4 {
		bS = g3
		goto g
	}
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+4)))
	EW = *(*int32)(unsafe.Add(a, uint32((EV^g3)&255<<2)+uint32(_consts[213])))
	g4 = EW ^ int32(uint32(g3)>>8)
	if bR == 5 {
		bS = g4
		goto g
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+5)))
	EY = *(*int32)(unsafe.Add(a, uint32((EX^g4)&255<<2)+uint32(_consts[213])))
	g5 = EY ^ int32(uint32(g4)>>8)
	if bR == 6 {
		bS = g5
		goto g
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+6)))
	E0 = *(*int32)(unsafe.Add(a, uint32((EZ^g5)&255<<2)+uint32(_consts[213])))
	bS = E0 ^ int32(uint32(g5)>>8)
g:
	oA = bS ^ -1
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = oA
	goto cS
dE:
	oA = 0
	goto dJ
dF:
	if ao&3 == 0 {
		cX = eO
		cq = ao
		cY = cp
		goto r
	}
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	DC = *(*int32)(unsafe.Add(a, uint32((DB^eO)&255<<2)+uint32(_consts[213])))
	gN = DC ^ int32(uint32(eO)>>8)
	nD = 1
	nE = cp - nD
	gO = 0
	nF = ao + nD
	if base.B2i32(nE == gO)|base.B2i32(nF&3 == gO) == gO {
		goto dK
	}
	cX = gN
	cq = nF
	cY = nE
r:
	gV = base.I32_div_u_s(cY, int32(20))
	nL = gV - 1
	if nL != 0 {
		goto dL
	}
	nZ = cX
	cs = cq
	n0 = bm
	n1 = bm
	n2 = bm
	n3 = bm
dM:
	D8 = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	D9 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Ea = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	Eb = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Ec = *(*int32)(unsafe.Add(a, uint32(cs)))
	n4 = Ec ^ nZ
	N = 8
	O = 255
	P = 2
	Ed = *(*int32)(unsafe.Add(a, uint32(n4&O<<(uint(P)%32))+uint32(_consts[213])))
	n5 = int32(uint32(n4)>>(uint(N)%32)) ^ Ed
	Ee = *(*int32)(unsafe.Add(a, uint32(n5&O<<(uint(P)%32))+uint32(_consts[213])))
	n6 = int32(uint32(n5)>>(uint(N)%32)) ^ Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(n6&O<<(uint(P)%32))+uint32(_consts[213])))
	n7 = int32(uint32(n6)>>(uint(N)%32)) ^ Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(n7&O<<(uint(P)%32))+uint32(_consts[213])))
	n8 = Eb ^ (Eg ^ n3) ^ int32(uint32(n7)>>(uint(N)%32))
	Eh = *(*int32)(unsafe.Add(a, uint32(n8&O<<(uint(P)%32))+uint32(_consts[213])))
	n9 = int32(uint32(n8)>>(uint(N)%32)) ^ Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(n9&O<<(uint(P)%32))+uint32(_consts[213])))
	oa = int32(uint32(n9)>>(uint(N)%32)) ^ Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(oa&O<<(uint(P)%32))+uint32(_consts[213])))
	ob = int32(uint32(oa)>>(uint(N)%32)) ^ Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(ob&O<<(uint(P)%32))+uint32(_consts[213])))
	oc = Ea ^ (Ek ^ n2) ^ int32(uint32(ob)>>(uint(N)%32))
	El = *(*int32)(unsafe.Add(a, uint32(oc&O<<(uint(P)%32))+uint32(_consts[213])))
	od = int32(uint32(oc)>>(uint(N)%32)) ^ El
	Em = *(*int32)(unsafe.Add(a, uint32(od&O<<(uint(P)%32))+uint32(_consts[213])))
	oe = int32(uint32(od)>>(uint(N)%32)) ^ Em
	En = *(*int32)(unsafe.Add(a, uint32(oe&O<<(uint(P)%32))+uint32(_consts[213])))
	of = int32(uint32(oe)>>(uint(N)%32)) ^ En
	Eo = *(*int32)(unsafe.Add(a, uint32(of&O<<(uint(P)%32))+uint32(_consts[213])))
	og = D9 ^ (Eo ^ n1) ^ int32(uint32(of)>>(uint(N)%32))
	Ep = *(*int32)(unsafe.Add(a, uint32(og&O<<(uint(P)%32))+uint32(_consts[213])))
	oh = int32(uint32(og)>>(uint(N)%32)) ^ Ep
	Eq = *(*int32)(unsafe.Add(a, uint32(oh&O<<(uint(P)%32))+uint32(_consts[213])))
	oi = int32(uint32(oh)>>(uint(N)%32)) ^ Eq
	Er = *(*int32)(unsafe.Add(a, uint32(oi&O<<(uint(P)%32))+uint32(_consts[213])))
	oj = int32(uint32(oi)>>(uint(N)%32)) ^ Er
	Es = *(*int32)(unsafe.Add(a, uint32(oj&O<<(uint(P)%32))+uint32(_consts[213])))
	ok = D8 ^ (Es ^ n0) ^ int32(uint32(oj)>>(uint(N)%32))
	Et = *(*int32)(unsafe.Add(a, uint32(ok&O<<(uint(P)%32))+uint32(_consts[213])))
	ol = int32(uint32(ok)>>(uint(N)%32)) ^ Et
	Eu = *(*int32)(unsafe.Add(a, uint32(ol&O<<(uint(P)%32))+uint32(_consts[213])))
	om = int32(uint32(ol)>>(uint(N)%32)) ^ Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(om&O<<(uint(P)%32))+uint32(_consts[213])))
	on = int32(uint32(om)>>(uint(N)%32)) ^ Ev
	Ew = *(*int32)(unsafe.Add(a, uint32(on&O<<(uint(P)%32))+uint32(_consts[213])))
	gW = int32(uint32(on)>>(uint(N)%32)) ^ Ew
	gX = cs + 20
	eU = gV*-20 + cY
	goto dG
dK:
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	gP = 2
	DE = *(*int32)(unsafe.Add(a, uint32((DD^gN)&255<<(uint(gP)%32))+uint32(_consts[213])))
	gQ = DE ^ int32(uint32(gN)>>8)
	nG = cp - gP
	gR = 0
	nH = ao + gP
	if base.B2i32(nG == gR)|base.B2i32(nH&3 == gR) != gR {
		cX = gQ
		cq = nH
		cY = nG
		goto r
	}
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	DG = *(*int32)(unsafe.Add(a, uint32((DF^gQ)&255<<2)+uint32(_consts[213])))
	gS = DG ^ int32(uint32(gQ)>>8)
	gT = 3
	nI = cp - gT
	gU = 0
	nJ = ao + gT
	if base.B2i32(nI == gU)|base.B2i32(nJ&gT == gU) != gU {
		cX = gS
		cq = nJ
		cY = nI
		goto r
	}
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	DI = *(*int32)(unsafe.Add(a, uint32((DH^gS)&255<<2)+uint32(_consts[213])))
	nK = 4
	cX = DI ^ int32(uint32(gS)>>8)
	cq = ao + nK
	cY = cp - nK
	goto r
dL:
	nM = cX
	cr = cq
	nN = nL
	nO = bm
	nP = bm
	nQ = bm
	nR = bm
dN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(cr)))
	eP = DJ ^ nM
	dA = 6
	ag = 1020
	DK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dA)%32))&ag)+uint32(_consts[214])))
	dB = 255
	dC = 2
	DL = *(*int32)(unsafe.Add(a, uint32(eP&dB<<(uint(dC)%32))+uint32(_consts[215])))
	dD = 14
	DM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dD)%32))&ag)+uint32(_consts[216])))
	dE = 22
	DN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dE)%32))&ag)+uint32(_consts[217])))
	nS = DK ^ DL ^ DM ^ DN
	DO = *(*int32)(unsafe.Add(a, uint32(cr+16)))
	eQ = DO ^ nO
	DP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dA)%32))&ag)+uint32(_consts[214])))
	DQ = *(*int32)(unsafe.Add(a, uint32(eQ&dB<<(uint(dC)%32))+uint32(_consts[215])))
	DR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dD)%32))&ag)+uint32(_consts[216])))
	DS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dE)%32))&ag)+uint32(_consts[217])))
	nT = DP ^ DQ ^ DR ^ DS
	DT = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	eR = DT ^ nP
	DU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eR)>>(uint(dA)%32))&ag)+uint32(_consts[214])))
	DV = *(*int32)(unsafe.Add(a, uint32(eR&dB<<(uint(dC)%32))+uint32(_consts[215])))
	DW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eR)>>(uint(dD)%32))&ag)+uint32(_consts[216])))
	DX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eR)>>(uint(dE)%32))&ag)+uint32(_consts[217])))
	nU = DU ^ DV ^ DW ^ DX
	DY = *(*int32)(unsafe.Add(a, uint32(cr+8)))
	eS = DY ^ nQ
	DZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eS)>>(uint(dA)%32))&ag)+uint32(_consts[214])))
	D0 = *(*int32)(unsafe.Add(a, uint32(eS&dB<<(uint(dC)%32))+uint32(_consts[215])))
	D1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eS)>>(uint(dD)%32))&ag)+uint32(_consts[216])))
	D2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eS)>>(uint(dE)%32))&ag)+uint32(_consts[217])))
	nV = DZ ^ D0 ^ D1 ^ D2
	D3 = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	eT = D3 ^ nR
	D4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eT)>>(uint(dA)%32))&ag)+uint32(_consts[214])))
	D5 = *(*int32)(unsafe.Add(a, uint32(eT&dB<<(uint(dC)%32))+uint32(_consts[215])))
	D6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eT)>>(uint(dD)%32))&ag)+uint32(_consts[216])))
	D7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eT)>>(uint(dE)%32))&ag)+uint32(_consts[217])))
	nW = D4 ^ D5 ^ D6 ^ D7
	nX = nN - 1
	if nX != 0 {
		nM = nS
		cr = cr + 20
		nN = nX
		nO = nT
		nP = nU
		nQ = nV
		nR = nW
		goto dN
	}
	nY = 20
	nZ = nS
	cs = cq + gV*nY - nY
	n0 = nT
	n1 = nU
	n2 = nV
	n3 = nW
	goto dM
dH:
	gY = gW
	aT = gX
	oo = eU
dO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bP = 255
	bn = 2
	Ey = *(*int32)(unsafe.Add(a, uint32((Ex^gY)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	aU = 8
	op = Ey ^ int32(uint32(gY)>>(uint(aU)%32))
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(aT+1))))
	EA = *(*int32)(unsafe.Add(a, uint32((Ez^op)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	oq = int32(uint32(op)>>(uint(aU)%32)) ^ EA
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(aT+bn))))
	EC = *(*int32)(unsafe.Add(a, uint32((EB^oq)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	or = int32(uint32(oq)>>(uint(aU)%32)) ^ EC
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(aT+3))))
	EE = *(*int32)(unsafe.Add(a, uint32((ED^or)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	os = int32(uint32(or)>>(uint(aU)%32)) ^ EE
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(aT+4))))
	EG = *(*int32)(unsafe.Add(a, uint32((EF^os)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	ot = int32(uint32(os)>>(uint(aU)%32)) ^ EG
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(aT+5))))
	EI = *(*int32)(unsafe.Add(a, uint32((EH^ot)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	ou = int32(uint32(ot)>>(uint(aU)%32)) ^ EI
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(aT+6))))
	EK = *(*int32)(unsafe.Add(a, uint32((EJ^ou)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	ov = int32(uint32(ou)>>(uint(aU)%32)) ^ EK
	ow = 7
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(aT+ow))))
	EM = *(*int32)(unsafe.Add(a, uint32((EL^ov)&bP<<(uint(bn)%32))+uint32(_consts[213])))
	ox = int32(uint32(ov)>>(uint(aU)%32)) ^ EM
	oy = aT + aU
	gZ = oo - aU
	if uint32(ow) < uint32(gZ) {
		gY = ox
		aT = oy
		oo = gZ
		goto dO
	}
	eV = ox
	bQ = oy
	bR = gZ
	goto dI
b1:
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dF = E3
dP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	oB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eW == E4 {
		goto dQ
	}
	hp = eW
	dL = dF
	pM = oB
dR:
	GP = *(*int32)(unsafe.Add(a, uint32(pM)+28))
	pN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	pO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pN + pO
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(GP+pN))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hp + pO
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(GQ+hp))) = uint8(pP)
	if pP != 0 {
		dF = dL
		goto dP
	}
	GR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+44))
	if GS == 0 {
		goto Y
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(pQ) <= uint32(dL) {
		goto Y
	}
	GT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	GU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = GU + dL
	cx = pQ - dL
	bq = 0
	if aq == bq {
		goto dS
	}
	e5 = GT ^ -1
	if 23 <= uint32(cx) {
		goto dT
	}
	hz = e5
	hA = aq
	fb = cx
dU:
	if 8 <= uint32(fb) {
		goto dV
	}
	fc = hz
	bY = hA
	bZ = fb
dW:
	if bZ == 0 {
		b0 = fc
		goto h
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	H8 = *(*int32)(unsafe.Add(a, uint32((H7^fc)&255<<2)+uint32(_consts[213])))
	hD = H8 ^ int32(uint32(fc)>>8)
	if bZ == 1 {
		b0 = hD
		goto h
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+1)))
	qN = 2
	Ia = *(*int32)(unsafe.Add(a, uint32((H9^hD)&255<<(uint(qN)%32))+uint32(_consts[213])))
	hE = Ia ^ int32(uint32(hD)>>8)
	if bZ == qN {
		b0 = hE
		goto h
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+2)))
	Ic = *(*int32)(unsafe.Add(a, uint32((Ib^hE)&255<<2)+uint32(_consts[213])))
	hF = Ic ^ int32(uint32(hE)>>8)
	if bZ == 3 {
		b0 = hF
		goto h
	}
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+3)))
	Ie = *(*int32)(unsafe.Add(a, uint32((Id^hF)&255<<2)+uint32(_consts[213])))
	hG = Ie ^ int32(uint32(hF)>>8)
	if bZ == 4 {
		b0 = hG
		goto h
	}
	If = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	Ig = *(*int32)(unsafe.Add(a, uint32((If^hG)&255<<2)+uint32(_consts[213])))
	hH = Ig ^ int32(uint32(hG)>>8)
	if bZ == 5 {
		b0 = hH
		goto h
	}
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	Ii = *(*int32)(unsafe.Add(a, uint32((Ih^hH)&255<<2)+uint32(_consts[213])))
	hI = Ii ^ int32(uint32(hH)>>8)
	if bZ == 6 {
		b0 = hI
		goto h
	}
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+6)))
	Ik = *(*int32)(unsafe.Add(a, uint32((Ij^hI)&255<<2)+uint32(_consts[213])))
	b0 = Ik ^ int32(uint32(hI)>>8)
h:
	qO = b0 ^ -1
dX:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = qO
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b2
dQ:
	E5 = *(*int32)(unsafe.Add(a, uint32(oB)+44))
	oC = 0
	if base.B2i32(E5 == oC)|base.B2i32(uint32(eW) <= uint32(dF)) == oC {
		goto dY
	}
dZ:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	pB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	if pB == 16 {
		goto d0
	}
	if pB < 8 {
		goto d1
	}
	pG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = pG + 1
	GC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(pG+GC))) = uint8(GD)
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[207]))) = uint16(GE)
	GF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	pH = GF - 8
d2:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206]))) = pH
d1:
	pI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(pI) < uint32(pJ) {
		goto d3
	}
	aX = pJ
d4:
	if aX == 0 {
		goto Z
	}
	if aX != 0 {
		goto d5
	}
d6:
	GI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = GI + aX
	GJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = GJ + aX
	GK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = GK + aX
	GL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = GL - aX
	pK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = pK - aX
	if aX != pK {
		goto Z
	}
	GM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = GM
Z:
	GN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GN != 0 {
		aB = l0
		aC = c
		aD = B
		aE = y
		aF = A
		aG = x
		goto b
	}
	GO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pL = 0
	hp = pL
	dL = pL
	pM = GO
	goto dR
dY:
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = E7 + dF
	ct = eW - dF
	bo = 0
	if ap == bo {
		goto d7
	}
	eX = E6 ^ -1
	if 23 <= uint32(ct) {
		goto d8
	}
	hf = eX
	hg = ap
	e3 = ct
d9:
	if 8 <= uint32(e3) {
		goto ea
	}
	e4 = hf
	bU = hg
	bV = e3
eb:
	if bV == 0 {
		bW = e4
		goto i
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	Gl = *(*int32)(unsafe.Add(a, uint32((Gk^e4)&255<<2)+uint32(_consts[213])))
	hj = Gl ^ int32(uint32(e4)>>8)
	if bV == 1 {
		bW = hj
		goto i
	}
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	pz = 2
	Gn = *(*int32)(unsafe.Add(a, uint32((Gm^hj)&255<<(uint(pz)%32))+uint32(_consts[213])))
	hk = Gn ^ int32(uint32(hj)>>8)
	if bV == pz {
		bW = hk
		goto i
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	Gp = *(*int32)(unsafe.Add(a, uint32((Go^hk)&255<<2)+uint32(_consts[213])))
	hl = Gp ^ int32(uint32(hk)>>8)
	if bV == 3 {
		bW = hl
		goto i
	}
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+3)))
	Gr = *(*int32)(unsafe.Add(a, uint32((Gq^hl)&255<<2)+uint32(_consts[213])))
	hm = Gr ^ int32(uint32(hl)>>8)
	if bV == 4 {
		bW = hm
		goto i
	}
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	Gt = *(*int32)(unsafe.Add(a, uint32((Gs^hm)&255<<2)+uint32(_consts[213])))
	hn = Gt ^ int32(uint32(hm)>>8)
	if bV == 5 {
		bW = hn
		goto i
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+5)))
	Gv = *(*int32)(unsafe.Add(a, uint32((Gu^hn)&255<<2)+uint32(_consts[213])))
	ho = Gv ^ int32(uint32(hn)>>8)
	if bV == 6 {
		bW = ho
		goto i
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+6)))
	Gx = *(*int32)(unsafe.Add(a, uint32((Gw^ho)&255<<2)+uint32(_consts[213])))
	bW = Gx ^ int32(uint32(ho)>>8)
i:
	pA = bW ^ -1
ec:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = pA
	goto dZ
d7:
	pA = 0
	goto ec
d8:
	if ap&3 == 0 {
		cZ = eX
		cu = ap
		c0 = ct
		goto s
	}
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	E9 = *(*int32)(unsafe.Add(a, uint32((E8^eX)&255<<2)+uint32(_consts[213])))
	g6 = E9 ^ int32(uint32(eX)>>8)
	oD = 1
	oE = ct - oD
	g7 = 0
	oF = ap + oD
	if base.B2i32(oE == g7)|base.B2i32(oF&3 == g7) == g7 {
		goto ed
	}
	cZ = g6
	cu = oF
	c0 = oE
s:
	he = base.I32_div_u_s(c0, int32(20))
	oL = he - 1
	if oL != 0 {
		goto ee
	}
	oZ = cZ
	cw = cu
	o0 = bo
	o1 = bo
	o2 = bo
	o3 = bo
ef:
	FF = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	FG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	FH = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	FI = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	o4 = FJ ^ oZ
	Q = 8
	R = 255
	S = 2
	FK = *(*int32)(unsafe.Add(a, uint32(o4&R<<(uint(S)%32))+uint32(_consts[213])))
	o5 = int32(uint32(o4)>>(uint(Q)%32)) ^ FK
	FL = *(*int32)(unsafe.Add(a, uint32(o5&R<<(uint(S)%32))+uint32(_consts[213])))
	o6 = int32(uint32(o5)>>(uint(Q)%32)) ^ FL
	FM = *(*int32)(unsafe.Add(a, uint32(o6&R<<(uint(S)%32))+uint32(_consts[213])))
	o7 = int32(uint32(o6)>>(uint(Q)%32)) ^ FM
	FN = *(*int32)(unsafe.Add(a, uint32(o7&R<<(uint(S)%32))+uint32(_consts[213])))
	o8 = FI ^ (FN ^ o3) ^ int32(uint32(o7)>>(uint(Q)%32))
	FO = *(*int32)(unsafe.Add(a, uint32(o8&R<<(uint(S)%32))+uint32(_consts[213])))
	o9 = int32(uint32(o8)>>(uint(Q)%32)) ^ FO
	FP = *(*int32)(unsafe.Add(a, uint32(o9&R<<(uint(S)%32))+uint32(_consts[213])))
	pa = int32(uint32(o9)>>(uint(Q)%32)) ^ FP
	FQ = *(*int32)(unsafe.Add(a, uint32(pa&R<<(uint(S)%32))+uint32(_consts[213])))
	pb = int32(uint32(pa)>>(uint(Q)%32)) ^ FQ
	FR = *(*int32)(unsafe.Add(a, uint32(pb&R<<(uint(S)%32))+uint32(_consts[213])))
	pc = FH ^ (FR ^ o2) ^ int32(uint32(pb)>>(uint(Q)%32))
	FS = *(*int32)(unsafe.Add(a, uint32(pc&R<<(uint(S)%32))+uint32(_consts[213])))
	pd = int32(uint32(pc)>>(uint(Q)%32)) ^ FS
	FT = *(*int32)(unsafe.Add(a, uint32(pd&R<<(uint(S)%32))+uint32(_consts[213])))
	pe = int32(uint32(pd)>>(uint(Q)%32)) ^ FT
	FU = *(*int32)(unsafe.Add(a, uint32(pe&R<<(uint(S)%32))+uint32(_consts[213])))
	pf = int32(uint32(pe)>>(uint(Q)%32)) ^ FU
	FV = *(*int32)(unsafe.Add(a, uint32(pf&R<<(uint(S)%32))+uint32(_consts[213])))
	pg = FG ^ (FV ^ o1) ^ int32(uint32(pf)>>(uint(Q)%32))
	FW = *(*int32)(unsafe.Add(a, uint32(pg&R<<(uint(S)%32))+uint32(_consts[213])))
	ph = int32(uint32(pg)>>(uint(Q)%32)) ^ FW
	FX = *(*int32)(unsafe.Add(a, uint32(ph&R<<(uint(S)%32))+uint32(_consts[213])))
	pi = int32(uint32(ph)>>(uint(Q)%32)) ^ FX
	FY = *(*int32)(unsafe.Add(a, uint32(pi&R<<(uint(S)%32))+uint32(_consts[213])))
	pj = int32(uint32(pi)>>(uint(Q)%32)) ^ FY
	FZ = *(*int32)(unsafe.Add(a, uint32(pj&R<<(uint(S)%32))+uint32(_consts[213])))
	pk = FF ^ (FZ ^ o0) ^ int32(uint32(pj)>>(uint(Q)%32))
	F0 = *(*int32)(unsafe.Add(a, uint32(pk&R<<(uint(S)%32))+uint32(_consts[213])))
	pl = int32(uint32(pk)>>(uint(Q)%32)) ^ F0
	F1 = *(*int32)(unsafe.Add(a, uint32(pl&R<<(uint(S)%32))+uint32(_consts[213])))
	pm = int32(uint32(pl)>>(uint(Q)%32)) ^ F1
	F2 = *(*int32)(unsafe.Add(a, uint32(pm&R<<(uint(S)%32))+uint32(_consts[213])))
	pn = int32(uint32(pm)>>(uint(Q)%32)) ^ F2
	F3 = *(*int32)(unsafe.Add(a, uint32(pn&R<<(uint(S)%32))+uint32(_consts[213])))
	hf = int32(uint32(pn)>>(uint(Q)%32)) ^ F3
	hg = cw + 20
	e3 = he*-20 + c0
	goto d9
ed:
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	g8 = 2
	Fb = *(*int32)(unsafe.Add(a, uint32((Fa^g6)&255<<(uint(g8)%32))+uint32(_consts[213])))
	g9 = Fb ^ int32(uint32(g6)>>8)
	oG = ct - g8
	ha = 0
	oH = ap + g8
	if base.B2i32(oG == ha)|base.B2i32(oH&3 == ha) != ha {
		cZ = g9
		cu = oH
		c0 = oG
		goto s
	}
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	Fd = *(*int32)(unsafe.Add(a, uint32((Fc^g9)&255<<2)+uint32(_consts[213])))
	hb = Fd ^ int32(uint32(g9)>>8)
	hc = 3
	oI = ct - hc
	hd = 0
	oJ = ap + hc
	if base.B2i32(oI == hd)|base.B2i32(oJ&hc == hd) != hd {
		cZ = hb
		cu = oJ
		c0 = oI
		goto s
	}
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	Ff = *(*int32)(unsafe.Add(a, uint32((Fe^hb)&255<<2)+uint32(_consts[213])))
	oK = 4
	cZ = Ff ^ int32(uint32(hb)>>8)
	cu = ap + oK
	c0 = ct - oK
	goto s
ee:
	oM = cZ
	cv = cu
	oN = oL
	oO = bo
	oP = bo
	oQ = bo
	oR = bo
eg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(cv)))
	eY = Fg ^ oM
	dG = 6
	ah = 1020
	Fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eY)>>(uint(dG)%32))&ah)+uint32(_consts[214])))
	dH = 255
	dI = 2
	Fi = *(*int32)(unsafe.Add(a, uint32(eY&dH<<(uint(dI)%32))+uint32(_consts[215])))
	dJ = 14
	Fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eY)>>(uint(dJ)%32))&ah)+uint32(_consts[216])))
	dK = 22
	Fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eY)>>(uint(dK)%32))&ah)+uint32(_consts[217])))
	oS = Fh ^ Fi ^ Fj ^ Fk
	Fl = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	eZ = Fl ^ oO
	Fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eZ)>>(uint(dG)%32))&ah)+uint32(_consts[214])))
	Fn = *(*int32)(unsafe.Add(a, uint32(eZ&dH<<(uint(dI)%32))+uint32(_consts[215])))
	Fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eZ)>>(uint(dJ)%32))&ah)+uint32(_consts[216])))
	Fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eZ)>>(uint(dK)%32))&ah)+uint32(_consts[217])))
	oT = Fm ^ Fn ^ Fo ^ Fp
	Fq = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	e0 = Fq ^ oP
	Fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e0)>>(uint(dG)%32))&ah)+uint32(_consts[214])))
	Fs = *(*int32)(unsafe.Add(a, uint32(e0&dH<<(uint(dI)%32))+uint32(_consts[215])))
	Ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e0)>>(uint(dJ)%32))&ah)+uint32(_consts[216])))
	Fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e0)>>(uint(dK)%32))&ah)+uint32(_consts[217])))
	oU = Fr ^ Fs ^ Ft ^ Fu
	Fv = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	e1 = Fv ^ oQ
	Fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e1)>>(uint(dG)%32))&ah)+uint32(_consts[214])))
	Fx = *(*int32)(unsafe.Add(a, uint32(e1&dH<<(uint(dI)%32))+uint32(_consts[215])))
	Fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e1)>>(uint(dJ)%32))&ah)+uint32(_consts[216])))
	Fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e1)>>(uint(dK)%32))&ah)+uint32(_consts[217])))
	oV = Fw ^ Fx ^ Fy ^ Fz
	FA = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	e2 = FA ^ oR
	FB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e2)>>(uint(dG)%32))&ah)+uint32(_consts[214])))
	FC = *(*int32)(unsafe.Add(a, uint32(e2&dH<<(uint(dI)%32))+uint32(_consts[215])))
	FD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e2)>>(uint(dJ)%32))&ah)+uint32(_consts[216])))
	FE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e2)>>(uint(dK)%32))&ah)+uint32(_consts[217])))
	oW = FB ^ FC ^ FD ^ FE
	oX = oN - 1
	if oX != 0 {
		oM = oS
		cv = cv + 20
		oN = oX
		oO = oT
		oP = oU
		oQ = oV
		oR = oW
		goto eg
	}
	oY = 20
	oZ = oS
	cw = cu + he*oY - oY
	o0 = oT
	o1 = oU
	o2 = oV
	o3 = oW
	goto ef
ea:
	hh = hf
	aV = hg
	po = e3
eh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	bT = 255
	bp = 2
	F5 = *(*int32)(unsafe.Add(a, uint32((F4^hh)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	aW = 8
	pp = F5 ^ int32(uint32(hh)>>(uint(aW)%32))
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	F7 = *(*int32)(unsafe.Add(a, uint32((F6^pp)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	pq = int32(uint32(pp)>>(uint(aW)%32)) ^ F7
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+bp))))
	F9 = *(*int32)(unsafe.Add(a, uint32((F8^pq)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	pr = int32(uint32(pq)>>(uint(aW)%32)) ^ F9
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	Gb = *(*int32)(unsafe.Add(a, uint32((Ga^pr)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	ps = int32(uint32(pr)>>(uint(aW)%32)) ^ Gb
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(aV+4))))
	Gd = *(*int32)(unsafe.Add(a, uint32((Gc^ps)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	pt = int32(uint32(ps)>>(uint(aW)%32)) ^ Gd
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(aV+5))))
	Gf = *(*int32)(unsafe.Add(a, uint32((Ge^pt)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	pu = int32(uint32(pt)>>(uint(aW)%32)) ^ Gf
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(aV+6))))
	Gh = *(*int32)(unsafe.Add(a, uint32((Gg^pu)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	pv = int32(uint32(pu)>>(uint(aW)%32)) ^ Gh
	pw = 7
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(aV+pw))))
	Gj = *(*int32)(unsafe.Add(a, uint32((Gi^pv)&bT<<(uint(bp)%32))+uint32(_consts[213])))
	px = int32(uint32(pv)>>(uint(aW)%32)) ^ Gj
	py = aV + aW
	hi = po - aW
	if uint32(pw) < uint32(hi) {
		hh = px
		aV = py
		po = hi
		goto eh
	}
	e4 = px
	bU = py
	bV = hi
	goto eb
d0:
	pC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	pD = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = pC + pD
	Gy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(pC+Gy))) = uint8(Gz)
	pE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = pE + pD
	GA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(pE+GA))) = uint8(GB)
	pF = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[207]))) = uint16(pF)
	pH = pF
	goto d2
d3:
	aX = pI
	goto d4
d5:
	GG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	GH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, GG, GH, aX)
	goto d6
dS:
	qO = 0
	goto dX
dT:
	if aq&3 == 0 {
		c1 = e5
		cy = aq
		c2 = cx
		goto t
	}
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	GW = *(*int32)(unsafe.Add(a, uint32((GV^e5)&255<<2)+uint32(_consts[213])))
	hq = GW ^ int32(uint32(e5)>>8)
	pR = 1
	pS = cx - pR
	hr = 0
	pT = aq + pR
	if base.B2i32(pS == hr)|base.B2i32(pT&3 == hr) == hr {
		goto ei
	}
	c1 = hq
	cy = pT
	c2 = pS
t:
	hy = base.I32_div_u_s(c2, int32(20))
	pZ = hy - 1
	if pZ != 0 {
		goto ej
	}
	qd = c1
	cA = cy
	qe = bq
	qf = bq
	qg = bq
	qh = bq
ek:
	Hs = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	Ht = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	Hu = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	Hv = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	Hw = *(*int32)(unsafe.Add(a, uint32(cA)))
	qi = Hw ^ qd
	T = 8
	U = 255
	V = 2
	Hx = *(*int32)(unsafe.Add(a, uint32(qi&U<<(uint(V)%32))+uint32(_consts[213])))
	qj = int32(uint32(qi)>>(uint(T)%32)) ^ Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(qj&U<<(uint(V)%32))+uint32(_consts[213])))
	qk = int32(uint32(qj)>>(uint(T)%32)) ^ Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(qk&U<<(uint(V)%32))+uint32(_consts[213])))
	ql = int32(uint32(qk)>>(uint(T)%32)) ^ Hz
	HA = *(*int32)(unsafe.Add(a, uint32(ql&U<<(uint(V)%32))+uint32(_consts[213])))
	qm = Hv ^ (HA ^ qh) ^ int32(uint32(ql)>>(uint(T)%32))
	HB = *(*int32)(unsafe.Add(a, uint32(qm&U<<(uint(V)%32))+uint32(_consts[213])))
	qn = int32(uint32(qm)>>(uint(T)%32)) ^ HB
	HC = *(*int32)(unsafe.Add(a, uint32(qn&U<<(uint(V)%32))+uint32(_consts[213])))
	qo = int32(uint32(qn)>>(uint(T)%32)) ^ HC
	HD = *(*int32)(unsafe.Add(a, uint32(qo&U<<(uint(V)%32))+uint32(_consts[213])))
	qp = int32(uint32(qo)>>(uint(T)%32)) ^ HD
	HE = *(*int32)(unsafe.Add(a, uint32(qp&U<<(uint(V)%32))+uint32(_consts[213])))
	qq = Hu ^ (HE ^ qg) ^ int32(uint32(qp)>>(uint(T)%32))
	HF = *(*int32)(unsafe.Add(a, uint32(qq&U<<(uint(V)%32))+uint32(_consts[213])))
	qr = int32(uint32(qq)>>(uint(T)%32)) ^ HF
	HG = *(*int32)(unsafe.Add(a, uint32(qr&U<<(uint(V)%32))+uint32(_consts[213])))
	qs = int32(uint32(qr)>>(uint(T)%32)) ^ HG
	HH = *(*int32)(unsafe.Add(a, uint32(qs&U<<(uint(V)%32))+uint32(_consts[213])))
	qt = int32(uint32(qs)>>(uint(T)%32)) ^ HH
	HI = *(*int32)(unsafe.Add(a, uint32(qt&U<<(uint(V)%32))+uint32(_consts[213])))
	qu = Ht ^ (HI ^ qf) ^ int32(uint32(qt)>>(uint(T)%32))
	HJ = *(*int32)(unsafe.Add(a, uint32(qu&U<<(uint(V)%32))+uint32(_consts[213])))
	qv = int32(uint32(qu)>>(uint(T)%32)) ^ HJ
	HK = *(*int32)(unsafe.Add(a, uint32(qv&U<<(uint(V)%32))+uint32(_consts[213])))
	qw = int32(uint32(qv)>>(uint(T)%32)) ^ HK
	HL = *(*int32)(unsafe.Add(a, uint32(qw&U<<(uint(V)%32))+uint32(_consts[213])))
	qx = int32(uint32(qw)>>(uint(T)%32)) ^ HL
	HM = *(*int32)(unsafe.Add(a, uint32(qx&U<<(uint(V)%32))+uint32(_consts[213])))
	qy = Hs ^ (HM ^ qe) ^ int32(uint32(qx)>>(uint(T)%32))
	HN = *(*int32)(unsafe.Add(a, uint32(qy&U<<(uint(V)%32))+uint32(_consts[213])))
	qz = int32(uint32(qy)>>(uint(T)%32)) ^ HN
	HO = *(*int32)(unsafe.Add(a, uint32(qz&U<<(uint(V)%32))+uint32(_consts[213])))
	qA = int32(uint32(qz)>>(uint(T)%32)) ^ HO
	HP = *(*int32)(unsafe.Add(a, uint32(qA&U<<(uint(V)%32))+uint32(_consts[213])))
	qB = int32(uint32(qA)>>(uint(T)%32)) ^ HP
	HQ = *(*int32)(unsafe.Add(a, uint32(qB&U<<(uint(V)%32))+uint32(_consts[213])))
	hz = int32(uint32(qB)>>(uint(T)%32)) ^ HQ
	hA = cA + 20
	fb = hy*-20 + c2
	goto dU
ei:
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	hs = 2
	GY = *(*int32)(unsafe.Add(a, uint32((GX^hq)&255<<(uint(hs)%32))+uint32(_consts[213])))
	ht = GY ^ int32(uint32(hq)>>8)
	pU = cx - hs
	hu = 0
	pV = aq + hs
	if base.B2i32(pU == hu)|base.B2i32(pV&3 == hu) != hu {
		c1 = ht
		cy = pV
		c2 = pU
		goto t
	}
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	G0 = *(*int32)(unsafe.Add(a, uint32((GZ^ht)&255<<2)+uint32(_consts[213])))
	hv = G0 ^ int32(uint32(ht)>>8)
	hw = 3
	pW = cx - hw
	hx = 0
	pX = aq + hw
	if base.B2i32(pW == hx)|base.B2i32(pX&hw == hx) != hx {
		c1 = hv
		cy = pX
		c2 = pW
		goto t
	}
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	G2 = *(*int32)(unsafe.Add(a, uint32((G1^hv)&255<<2)+uint32(_consts[213])))
	pY = 4
	c1 = G2 ^ int32(uint32(hv)>>8)
	cy = aq + pY
	c2 = cx - pY
	goto t
ej:
	p0 = c1
	cz = cy
	p1 = pZ
	p2 = bq
	p3 = bq
	p4 = bq
	p5 = bq
el:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	e6 = G3 ^ p0
	dM = 6
	ai = 1020
	G4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e6)>>(uint(dM)%32))&ai)+uint32(_consts[214])))
	dN = 255
	dO = 2
	G5 = *(*int32)(unsafe.Add(a, uint32(e6&dN<<(uint(dO)%32))+uint32(_consts[215])))
	dP = 14
	G6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e6)>>(uint(dP)%32))&ai)+uint32(_consts[216])))
	dQ = 22
	G7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e6)>>(uint(dQ)%32))&ai)+uint32(_consts[217])))
	p6 = G4 ^ G5 ^ G6 ^ G7
	G8 = *(*int32)(unsafe.Add(a, uint32(cz+16)))
	e7 = G8 ^ p2
	G9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e7)>>(uint(dM)%32))&ai)+uint32(_consts[214])))
	Ha = *(*int32)(unsafe.Add(a, uint32(e7&dN<<(uint(dO)%32))+uint32(_consts[215])))
	Hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e7)>>(uint(dP)%32))&ai)+uint32(_consts[216])))
	Hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e7)>>(uint(dQ)%32))&ai)+uint32(_consts[217])))
	p7 = G9 ^ Ha ^ Hb ^ Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	e8 = Hd ^ p3
	He = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e8)>>(uint(dM)%32))&ai)+uint32(_consts[214])))
	Hf = *(*int32)(unsafe.Add(a, uint32(e8&dN<<(uint(dO)%32))+uint32(_consts[215])))
	Hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e8)>>(uint(dP)%32))&ai)+uint32(_consts[216])))
	Hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e8)>>(uint(dQ)%32))&ai)+uint32(_consts[217])))
	p8 = He ^ Hf ^ Hg ^ Hh
	Hi = *(*int32)(unsafe.Add(a, uint32(cz+8)))
	e9 = Hi ^ p4
	Hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e9)>>(uint(dM)%32))&ai)+uint32(_consts[214])))
	Hk = *(*int32)(unsafe.Add(a, uint32(e9&dN<<(uint(dO)%32))+uint32(_consts[215])))
	Hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e9)>>(uint(dP)%32))&ai)+uint32(_consts[216])))
	Hm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e9)>>(uint(dQ)%32))&ai)+uint32(_consts[217])))
	p9 = Hj ^ Hk ^ Hl ^ Hm
	Hn = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	fa = Hn ^ p5
	Ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fa)>>(uint(dM)%32))&ai)+uint32(_consts[214])))
	Hp = *(*int32)(unsafe.Add(a, uint32(fa&dN<<(uint(dO)%32))+uint32(_consts[215])))
	Hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fa)>>(uint(dP)%32))&ai)+uint32(_consts[216])))
	Hr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fa)>>(uint(dQ)%32))&ai)+uint32(_consts[217])))
	qa = Ho ^ Hp ^ Hq ^ Hr
	qb = p1 - 1
	if qb != 0 {
		p0 = p6
		cz = cz + 20
		p1 = qb
		p2 = p7
		p3 = p8
		p4 = p9
		p5 = qa
		goto el
	}
	qc = 20
	qd = p6
	cA = cy + hy*qc - qc
	qe = p7
	qf = p8
	qg = p9
	qh = qa
	goto ek
dV:
	hB = hz
	aY = hA
	qC = fb
em:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	bX = 255
	br = 2
	HS = *(*int32)(unsafe.Add(a, uint32((HR^hB)&bX<<(uint(br)%32))+uint32(_consts[213])))
	aZ = 8
	qD = HS ^ int32(uint32(hB)>>(uint(aZ)%32))
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(aY+1))))
	HU = *(*int32)(unsafe.Add(a, uint32((HT^qD)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qE = int32(uint32(qD)>>(uint(aZ)%32)) ^ HU
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(aY+br))))
	HW = *(*int32)(unsafe.Add(a, uint32((HV^qE)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qF = int32(uint32(qE)>>(uint(aZ)%32)) ^ HW
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(aY+3))))
	HY = *(*int32)(unsafe.Add(a, uint32((HX^qF)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qG = int32(uint32(qF)>>(uint(aZ)%32)) ^ HY
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+4))))
	H0 = *(*int32)(unsafe.Add(a, uint32((HZ^qG)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qH = int32(uint32(qG)>>(uint(aZ)%32)) ^ H0
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+5))))
	H2 = *(*int32)(unsafe.Add(a, uint32((H1^qH)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qI = int32(uint32(qH)>>(uint(aZ)%32)) ^ H2
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+6))))
	H4 = *(*int32)(unsafe.Add(a, uint32((H3^qI)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qJ = int32(uint32(qI)>>(uint(aZ)%32)) ^ H4
	qK = 7
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+qK))))
	H6 = *(*int32)(unsafe.Add(a, uint32((H5^qJ)&bX<<(uint(br)%32))+uint32(_consts[213])))
	qL = int32(uint32(qJ)>>(uint(aZ)%32)) ^ H6
	qM = aY + aZ
	hC = qC - aZ
	if uint32(qK) < uint32(hC) {
		hB = qL
		aY = qM
		qC = hC
		goto em
	}
	fc = qL
	bY = qM
	bZ = hC
	goto dW
bT:
	Ip = *(*int32)(unsafe.Add(a, uint32(qP)+44))
	qQ = 0
	if base.B2i32(Ip == qQ)|base.B2i32(uint32(fd) <= uint32(dR)) == qQ {
		goto en
	}
eo:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	rP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	if rP == 16 {
		goto ep
	}
	if rP < 8 {
		goto eq
	}
	rU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rU + 1
	JW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(rU+JW))) = uint8(JX)
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))) = uint16(JY)
	JZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	rV = JZ - 8
er:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))) = rV
eq:
	rW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(rW) < uint32(rX) {
		goto es
	}
	a2 = rX
et:
	if a2 == 0 {
		goto aa
	}
	if a2 != 0 {
		goto eu
	}
ev:
	J2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J2 + a2
	J3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J3 + a2
	J4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J4 + a2
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J5 - a2
	rY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rY - a2
	if a2 != rY {
		goto aa
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J6
aa:
	J7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J7 != 0 {
		aB = l0
		aC = c
		aD = B
		aE = y
		aF = A
		aG = x
		goto b
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rZ = 0
	h2 = rZ
	dX = rZ
	r0 = J8
	goto bU
en:
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = Ir + dR
	cB = fd - dR
	bs = 0
	if ar == bs {
		goto ew
	}
	fe = Iq ^ -1
	if 23 <= uint32(cB) {
		goto ex
	}
	hS = fe
	hT = ar
	fk = cB
ey:
	if 8 <= uint32(fk) {
		goto ez
	}
	fl = hS
	b2 = hT
	b3 = fk
eA:
	if b3 == 0 {
		b4 = fl
		goto j
	}
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	JF = *(*int32)(unsafe.Add(a, uint32((JE^fl)&255<<2)+uint32(_consts[213])))
	hW = JF ^ int32(uint32(fl)>>8)
	if b3 == 1 {
		b4 = hW
		goto j
	}
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	rN = 2
	JH = *(*int32)(unsafe.Add(a, uint32((JG^hW)&255<<(uint(rN)%32))+uint32(_consts[213])))
	hX = JH ^ int32(uint32(hW)>>8)
	if b3 == rN {
		b4 = hX
		goto j
	}
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+2)))
	JJ = *(*int32)(unsafe.Add(a, uint32((JI^hX)&255<<2)+uint32(_consts[213])))
	hY = JJ ^ int32(uint32(hX)>>8)
	if b3 == 3 {
		b4 = hY
		goto j
	}
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+3)))
	JL = *(*int32)(unsafe.Add(a, uint32((JK^hY)&255<<2)+uint32(_consts[213])))
	hZ = JL ^ int32(uint32(hY)>>8)
	if b3 == 4 {
		b4 = hZ
		goto j
	}
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	JN = *(*int32)(unsafe.Add(a, uint32((JM^hZ)&255<<2)+uint32(_consts[213])))
	h0 = JN ^ int32(uint32(hZ)>>8)
	if b3 == 5 {
		b4 = h0
		goto j
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+5)))
	JP = *(*int32)(unsafe.Add(a, uint32((JO^h0)&255<<2)+uint32(_consts[213])))
	h1 = JP ^ int32(uint32(h0)>>8)
	if b3 == 6 {
		b4 = h1
		goto j
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+6)))
	JR = *(*int32)(unsafe.Add(a, uint32((JQ^h1)&255<<2)+uint32(_consts[213])))
	b4 = JR ^ int32(uint32(h1)>>8)
j:
	rO = b4 ^ -1
eB:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = rO
	goto eo
ew:
	rO = 0
	goto eB
ex:
	if ar&3 == 0 {
		c3 = fe
		cC = ar
		c4 = cB
		goto u
	}
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	It = *(*int32)(unsafe.Add(a, uint32((Is^fe)&255<<2)+uint32(_consts[213])))
	hJ = It ^ int32(uint32(fe)>>8)
	qR = 1
	qS = cB - qR
	hK = 0
	qT = ar + qR
	if base.B2i32(qS == hK)|base.B2i32(qT&3 == hK) == hK {
		goto eC
	}
	c3 = hJ
	cC = qT
	c4 = qS
u:
	hR = base.I32_div_u_s(c4, int32(20))
	qZ = hR - 1
	if qZ != 0 {
		goto eD
	}
	rd = c3
	cE = cC
	re = bs
	rf = bs
	rg = bs
	rh = bs
eE:
	IZ = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	I0 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	I1 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	I2 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	I3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	ri = I3 ^ rd
	W = 8
	X = 255
	Y = 2
	I4 = *(*int32)(unsafe.Add(a, uint32(ri&X<<(uint(Y)%32))+uint32(_consts[213])))
	rj = int32(uint32(ri)>>(uint(W)%32)) ^ I4
	I5 = *(*int32)(unsafe.Add(a, uint32(rj&X<<(uint(Y)%32))+uint32(_consts[213])))
	rk = int32(uint32(rj)>>(uint(W)%32)) ^ I5
	I6 = *(*int32)(unsafe.Add(a, uint32(rk&X<<(uint(Y)%32))+uint32(_consts[213])))
	rl = int32(uint32(rk)>>(uint(W)%32)) ^ I6
	I7 = *(*int32)(unsafe.Add(a, uint32(rl&X<<(uint(Y)%32))+uint32(_consts[213])))
	rm = I2 ^ (I7 ^ rh) ^ int32(uint32(rl)>>(uint(W)%32))
	I8 = *(*int32)(unsafe.Add(a, uint32(rm&X<<(uint(Y)%32))+uint32(_consts[213])))
	rn = int32(uint32(rm)>>(uint(W)%32)) ^ I8
	I9 = *(*int32)(unsafe.Add(a, uint32(rn&X<<(uint(Y)%32))+uint32(_consts[213])))
	ro = int32(uint32(rn)>>(uint(W)%32)) ^ I9
	Ja = *(*int32)(unsafe.Add(a, uint32(ro&X<<(uint(Y)%32))+uint32(_consts[213])))
	rp = int32(uint32(ro)>>(uint(W)%32)) ^ Ja
	Jb = *(*int32)(unsafe.Add(a, uint32(rp&X<<(uint(Y)%32))+uint32(_consts[213])))
	rq = I1 ^ (Jb ^ rg) ^ int32(uint32(rp)>>(uint(W)%32))
	Jc = *(*int32)(unsafe.Add(a, uint32(rq&X<<(uint(Y)%32))+uint32(_consts[213])))
	rr = int32(uint32(rq)>>(uint(W)%32)) ^ Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(rr&X<<(uint(Y)%32))+uint32(_consts[213])))
	rs = int32(uint32(rr)>>(uint(W)%32)) ^ Jd
	Je = *(*int32)(unsafe.Add(a, uint32(rs&X<<(uint(Y)%32))+uint32(_consts[213])))
	rt = int32(uint32(rs)>>(uint(W)%32)) ^ Je
	Jf = *(*int32)(unsafe.Add(a, uint32(rt&X<<(uint(Y)%32))+uint32(_consts[213])))
	ru = I0 ^ (Jf ^ rf) ^ int32(uint32(rt)>>(uint(W)%32))
	Jg = *(*int32)(unsafe.Add(a, uint32(ru&X<<(uint(Y)%32))+uint32(_consts[213])))
	rv = int32(uint32(ru)>>(uint(W)%32)) ^ Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(rv&X<<(uint(Y)%32))+uint32(_consts[213])))
	rw = int32(uint32(rv)>>(uint(W)%32)) ^ Jh
	Ji = *(*int32)(unsafe.Add(a, uint32(rw&X<<(uint(Y)%32))+uint32(_consts[213])))
	rx = int32(uint32(rw)>>(uint(W)%32)) ^ Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(rx&X<<(uint(Y)%32))+uint32(_consts[213])))
	ry = IZ ^ (Jj ^ re) ^ int32(uint32(rx)>>(uint(W)%32))
	Jk = *(*int32)(unsafe.Add(a, uint32(ry&X<<(uint(Y)%32))+uint32(_consts[213])))
	rz = int32(uint32(ry)>>(uint(W)%32)) ^ Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(rz&X<<(uint(Y)%32))+uint32(_consts[213])))
	rA = int32(uint32(rz)>>(uint(W)%32)) ^ Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(rA&X<<(uint(Y)%32))+uint32(_consts[213])))
	rB = int32(uint32(rA)>>(uint(W)%32)) ^ Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(rB&X<<(uint(Y)%32))+uint32(_consts[213])))
	hS = int32(uint32(rB)>>(uint(W)%32)) ^ Jn
	hT = cE + 20
	fk = hR*-20 + c4
	goto ey
eC:
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	hL = 2
	Iv = *(*int32)(unsafe.Add(a, uint32((Iu^hJ)&255<<(uint(hL)%32))+uint32(_consts[213])))
	hM = Iv ^ int32(uint32(hJ)>>8)
	qU = cB - hL
	hN = 0
	qV = ar + hL
	if base.B2i32(qU == hN)|base.B2i32(qV&3 == hN) != hN {
		c3 = hM
		cC = qV
		c4 = qU
		goto u
	}
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	Ix = *(*int32)(unsafe.Add(a, uint32((Iw^hM)&255<<2)+uint32(_consts[213])))
	hO = Ix ^ int32(uint32(hM)>>8)
	hP = 3
	qW = cB - hP
	hQ = 0
	qX = ar + hP
	if base.B2i32(qW == hQ)|base.B2i32(qX&hP == hQ) != hQ {
		c3 = hO
		cC = qX
		c4 = qW
		goto u
	}
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+3)))
	Iz = *(*int32)(unsafe.Add(a, uint32((Iy^hO)&255<<2)+uint32(_consts[213])))
	qY = 4
	c3 = Iz ^ int32(uint32(hO)>>8)
	cC = ar + qY
	c4 = cB - qY
	goto u
eD:
	q0 = c3
	cD = cC
	q1 = qZ
	q2 = bs
	q3 = bs
	q4 = bs
	q5 = bs
eF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	IA = *(*int32)(unsafe.Add(a, uint32(cD)))
	ff = IA ^ q0
	dS = 6
	aj = 1020
	IB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ff)>>(uint(dS)%32))&aj)+uint32(_consts[214])))
	dT = 255
	dU = 2
	IC = *(*int32)(unsafe.Add(a, uint32(ff&dT<<(uint(dU)%32))+uint32(_consts[215])))
	dV = 14
	ID = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ff)>>(uint(dV)%32))&aj)+uint32(_consts[216])))
	dW = 22
	IE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ff)>>(uint(dW)%32))&aj)+uint32(_consts[217])))
	q6 = IB ^ IC ^ ID ^ IE
	IF = *(*int32)(unsafe.Add(a, uint32(cD+16)))
	fg = IF ^ q2
	IG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fg)>>(uint(dS)%32))&aj)+uint32(_consts[214])))
	IH = *(*int32)(unsafe.Add(a, uint32(fg&dT<<(uint(dU)%32))+uint32(_consts[215])))
	II = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fg)>>(uint(dV)%32))&aj)+uint32(_consts[216])))
	IJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fg)>>(uint(dW)%32))&aj)+uint32(_consts[217])))
	q7 = IG ^ IH ^ II ^ IJ
	IK = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	fh = IK ^ q3
	IL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fh)>>(uint(dS)%32))&aj)+uint32(_consts[214])))
	IM = *(*int32)(unsafe.Add(a, uint32(fh&dT<<(uint(dU)%32))+uint32(_consts[215])))
	IN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fh)>>(uint(dV)%32))&aj)+uint32(_consts[216])))
	IO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fh)>>(uint(dW)%32))&aj)+uint32(_consts[217])))
	q8 = IL ^ IM ^ IN ^ IO
	IP = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	fi = IP ^ q4
	IQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fi)>>(uint(dS)%32))&aj)+uint32(_consts[214])))
	IR = *(*int32)(unsafe.Add(a, uint32(fi&dT<<(uint(dU)%32))+uint32(_consts[215])))
	IS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fi)>>(uint(dV)%32))&aj)+uint32(_consts[216])))
	IT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fi)>>(uint(dW)%32))&aj)+uint32(_consts[217])))
	q9 = IQ ^ IR ^ IS ^ IT
	IU = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	fj = IU ^ q5
	IV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fj)>>(uint(dS)%32))&aj)+uint32(_consts[214])))
	IW = *(*int32)(unsafe.Add(a, uint32(fj&dT<<(uint(dU)%32))+uint32(_consts[215])))
	IX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fj)>>(uint(dV)%32))&aj)+uint32(_consts[216])))
	IY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fj)>>(uint(dW)%32))&aj)+uint32(_consts[217])))
	ra = IV ^ IW ^ IX ^ IY
	rb = q1 - 1
	if rb != 0 {
		q0 = q6
		cD = cD + 20
		q1 = rb
		q2 = q7
		q3 = q8
		q4 = q9
		q5 = ra
		goto eF
	}
	rc = 20
	rd = q6
	cE = cC + hR*rc - rc
	re = q7
	rf = q8
	rg = q9
	rh = ra
	goto eE
ez:
	hU = hS
	a0 = hT
	rC = fk
eG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	b1 = 255
	bt = 2
	Jp = *(*int32)(unsafe.Add(a, uint32((Jo^hU)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	a1 = 8
	rD = Jp ^ int32(uint32(hU)>>(uint(a1)%32))
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	Jr = *(*int32)(unsafe.Add(a, uint32((Jq^rD)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rE = int32(uint32(rD)>>(uint(a1)%32)) ^ Jr
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(a0+bt))))
	Jt = *(*int32)(unsafe.Add(a, uint32((Js^rE)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rF = int32(uint32(rE)>>(uint(a1)%32)) ^ Jt
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(a0+3))))
	Jv = *(*int32)(unsafe.Add(a, uint32((Ju^rF)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rG = int32(uint32(rF)>>(uint(a1)%32)) ^ Jv
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(a0+4))))
	Jx = *(*int32)(unsafe.Add(a, uint32((Jw^rG)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rH = int32(uint32(rG)>>(uint(a1)%32)) ^ Jx
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(a0+5))))
	Jz = *(*int32)(unsafe.Add(a, uint32((Jy^rH)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rI = int32(uint32(rH)>>(uint(a1)%32)) ^ Jz
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(a0+6))))
	JB = *(*int32)(unsafe.Add(a, uint32((JA^rI)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rJ = int32(uint32(rI)>>(uint(a1)%32)) ^ JB
	rK = 7
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(a0+rK))))
	JD = *(*int32)(unsafe.Add(a, uint32((JC^rJ)&b1<<(uint(bt)%32))+uint32(_consts[213])))
	rL = int32(uint32(rJ)>>(uint(a1)%32)) ^ JD
	rM = a0 + a1
	hV = rC - a1
	if uint32(rK) < uint32(hV) {
		hU = rL
		a0 = rM
		rC = hV
		goto eG
	}
	fl = rL
	b2 = rM
	b3 = hV
	goto eA
ep:
	rQ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	rR = 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rQ + rR
	JS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(rQ+JS))) = uint8(JT)
	rS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rS + rR
	JU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(rS+JU))) = uint8(JV)
	rT = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))) = uint16(rT)
	rV = rT
	goto er
es:
	a2 = rW
	goto et
eu:
	J0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, J0, J1, a2)
	goto ev
bV:
	s2 = 0
	goto b0
bW:
	if as&3 == 0 {
		c5 = fm
		cG = as
		c6 = cF
		goto v
	}
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	Kg = *(*int32)(unsafe.Add(a, uint32((Kf^fm)&255<<2)+uint32(_consts[213])))
	h3 = Kg ^ int32(uint32(fm)>>8)
	r5 = 1
	r6 = cF - r5
	h4 = 0
	r7 = as + r5
	if base.B2i32(r6 == h4)|base.B2i32(r7&3 == h4) == h4 {
		goto eH
	}
	c5 = h3
	cG = r7
	c6 = r6
v:
	ib = base.I32_div_u_s(c6, int32(20))
	sd = ib - 1
	if sd != 0 {
		goto eI
	}
	sr = c5
	cI = cG
	ss = bu
	st = bu
	su = bu
	sv = bu
eJ:
	KM = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	KN = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	KO = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	KP = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	KQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	sw = KQ ^ sr
	Z = 8
	aa = 255
	ab = 2
	KR = *(*int32)(unsafe.Add(a, uint32(sw&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sx = int32(uint32(sw)>>(uint(Z)%32)) ^ KR
	KS = *(*int32)(unsafe.Add(a, uint32(sx&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sy = int32(uint32(sx)>>(uint(Z)%32)) ^ KS
	KT = *(*int32)(unsafe.Add(a, uint32(sy&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sz = int32(uint32(sy)>>(uint(Z)%32)) ^ KT
	KU = *(*int32)(unsafe.Add(a, uint32(sz&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sA = KP ^ (KU ^ sv) ^ int32(uint32(sz)>>(uint(Z)%32))
	KV = *(*int32)(unsafe.Add(a, uint32(sA&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sB = int32(uint32(sA)>>(uint(Z)%32)) ^ KV
	KW = *(*int32)(unsafe.Add(a, uint32(sB&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sC = int32(uint32(sB)>>(uint(Z)%32)) ^ KW
	KX = *(*int32)(unsafe.Add(a, uint32(sC&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sD = int32(uint32(sC)>>(uint(Z)%32)) ^ KX
	KY = *(*int32)(unsafe.Add(a, uint32(sD&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sE = KO ^ (KY ^ su) ^ int32(uint32(sD)>>(uint(Z)%32))
	KZ = *(*int32)(unsafe.Add(a, uint32(sE&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sF = int32(uint32(sE)>>(uint(Z)%32)) ^ KZ
	K0 = *(*int32)(unsafe.Add(a, uint32(sF&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sG = int32(uint32(sF)>>(uint(Z)%32)) ^ K0
	K1 = *(*int32)(unsafe.Add(a, uint32(sG&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sH = int32(uint32(sG)>>(uint(Z)%32)) ^ K1
	K2 = *(*int32)(unsafe.Add(a, uint32(sH&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sI = KN ^ (K2 ^ st) ^ int32(uint32(sH)>>(uint(Z)%32))
	K3 = *(*int32)(unsafe.Add(a, uint32(sI&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sJ = int32(uint32(sI)>>(uint(Z)%32)) ^ K3
	K4 = *(*int32)(unsafe.Add(a, uint32(sJ&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sK = int32(uint32(sJ)>>(uint(Z)%32)) ^ K4
	K5 = *(*int32)(unsafe.Add(a, uint32(sK&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sL = int32(uint32(sK)>>(uint(Z)%32)) ^ K5
	K6 = *(*int32)(unsafe.Add(a, uint32(sL&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sM = KM ^ (K6 ^ ss) ^ int32(uint32(sL)>>(uint(Z)%32))
	K7 = *(*int32)(unsafe.Add(a, uint32(sM&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sN = int32(uint32(sM)>>(uint(Z)%32)) ^ K7
	K8 = *(*int32)(unsafe.Add(a, uint32(sN&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sO = int32(uint32(sN)>>(uint(Z)%32)) ^ K8
	K9 = *(*int32)(unsafe.Add(a, uint32(sO&aa<<(uint(ab)%32))+uint32(_consts[213])))
	sP = int32(uint32(sO)>>(uint(Z)%32)) ^ K9
	La = *(*int32)(unsafe.Add(a, uint32(sP&aa<<(uint(ab)%32))+uint32(_consts[213])))
	ic = int32(uint32(sP)>>(uint(Z)%32)) ^ La
	id = cI + 20
	fs = ib*-20 + c6
	goto bX
eH:
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	h5 = 2
	Ki = *(*int32)(unsafe.Add(a, uint32((Kh^h3)&255<<(uint(h5)%32))+uint32(_consts[213])))
	h6 = Ki ^ int32(uint32(h3)>>8)
	r8 = cF - h5
	h7 = 0
	r9 = as + h5
	if base.B2i32(r8 == h7)|base.B2i32(r9&3 == h7) != h7 {
		c5 = h6
		cG = r9
		c6 = r8
		goto v
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	Kk = *(*int32)(unsafe.Add(a, uint32((Kj^h6)&255<<2)+uint32(_consts[213])))
	h8 = Kk ^ int32(uint32(h6)>>8)
	h9 = 3
	sa = cF - h9
	ia = 0
	sb = as + h9
	if base.B2i32(sa == ia)|base.B2i32(sb&h9 == ia) != ia {
		c5 = h8
		cG = sb
		c6 = sa
		goto v
	}
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	Km = *(*int32)(unsafe.Add(a, uint32((Kl^h8)&255<<2)+uint32(_consts[213])))
	sc = 4
	c5 = Km ^ int32(uint32(h8)>>8)
	cG = as + sc
	c6 = cF - sc
	goto v
eI:
	se = c5
	cH = cG
	sf = sd
	sg = bu
	sh = bu
	si = bu
	sj = bu
eK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(cH)))
	fn = Kn ^ se
	dY = 6
	ak = 1020
	Ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fn)>>(uint(dY)%32))&ak)+uint32(_consts[214])))
	dZ = 255
	d0 = 2
	Kp = *(*int32)(unsafe.Add(a, uint32(fn&dZ<<(uint(d0)%32))+uint32(_consts[215])))
	d1 = 14
	Kq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fn)>>(uint(d1)%32))&ak)+uint32(_consts[216])))
	d2 = 22
	Kr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fn)>>(uint(d2)%32))&ak)+uint32(_consts[217])))
	sk = Ko ^ Kp ^ Kq ^ Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(cH+16)))
	fo = Ks ^ sg
	Kt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fo)>>(uint(dY)%32))&ak)+uint32(_consts[214])))
	Ku = *(*int32)(unsafe.Add(a, uint32(fo&dZ<<(uint(d0)%32))+uint32(_consts[215])))
	Kv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fo)>>(uint(d1)%32))&ak)+uint32(_consts[216])))
	Kw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fo)>>(uint(d2)%32))&ak)+uint32(_consts[217])))
	sl = Kt ^ Ku ^ Kv ^ Kw
	Kx = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	fp = Kx ^ sh
	Ky = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fp)>>(uint(dY)%32))&ak)+uint32(_consts[214])))
	Kz = *(*int32)(unsafe.Add(a, uint32(fp&dZ<<(uint(d0)%32))+uint32(_consts[215])))
	KA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fp)>>(uint(d1)%32))&ak)+uint32(_consts[216])))
	KB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fp)>>(uint(d2)%32))&ak)+uint32(_consts[217])))
	sm = Ky ^ Kz ^ KA ^ KB
	KC = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	fq = KC ^ si
	KD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fq)>>(uint(dY)%32))&ak)+uint32(_consts[214])))
	KE = *(*int32)(unsafe.Add(a, uint32(fq&dZ<<(uint(d0)%32))+uint32(_consts[215])))
	KF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fq)>>(uint(d1)%32))&ak)+uint32(_consts[216])))
	KG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fq)>>(uint(d2)%32))&ak)+uint32(_consts[217])))
	sn = KD ^ KE ^ KF ^ KG
	KH = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	fr = KH ^ sj
	KI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fr)>>(uint(dY)%32))&ak)+uint32(_consts[214])))
	KJ = *(*int32)(unsafe.Add(a, uint32(fr&dZ<<(uint(d0)%32))+uint32(_consts[215])))
	KK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fr)>>(uint(d1)%32))&ak)+uint32(_consts[216])))
	KL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fr)>>(uint(d2)%32))&ak)+uint32(_consts[217])))
	so = KI ^ KJ ^ KK ^ KL
	sp = sf - 1
	if sp != 0 {
		se = sk
		cH = cH + 20
		sf = sp
		sg = sl
		sh = sm
		si = sn
		sj = so
		goto eK
	}
	sq = 20
	sr = sk
	cI = cG + ib*sq - sq
	ss = sl
	st = sm
	su = sn
	sv = so
	goto eJ
bY:
	ie = ic
	a3 = id
	sQ = fs
eL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	b5 = 255
	bv = 2
	Lc = *(*int32)(unsafe.Add(a, uint32((Lb^ie)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	a4 = 8
	sR = Lc ^ int32(uint32(ie)>>(uint(a4)%32))
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(a3+1))))
	Le = *(*int32)(unsafe.Add(a, uint32((Ld^sR)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sS = int32(uint32(sR)>>(uint(a4)%32)) ^ Le
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(a3+bv))))
	Lg = *(*int32)(unsafe.Add(a, uint32((Lf^sS)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sT = int32(uint32(sS)>>(uint(a4)%32)) ^ Lg
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(a3+3))))
	Li = *(*int32)(unsafe.Add(a, uint32((Lh^sT)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sU = int32(uint32(sT)>>(uint(a4)%32)) ^ Li
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(a3+4))))
	Lk = *(*int32)(unsafe.Add(a, uint32((Lj^sU)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sV = int32(uint32(sU)>>(uint(a4)%32)) ^ Lk
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(a3+5))))
	Lm = *(*int32)(unsafe.Add(a, uint32((Ll^sV)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sW = int32(uint32(sV)>>(uint(a4)%32)) ^ Lm
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(a3+6))))
	Lo = *(*int32)(unsafe.Add(a, uint32((Ln^sW)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sX = int32(uint32(sW)>>(uint(a4)%32)) ^ Lo
	sY = 7
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(a3+sY))))
	Lq = *(*int32)(unsafe.Add(a, uint32((Lp^sX)&b5<<(uint(bv)%32))+uint32(_consts[213])))
	sZ = int32(uint32(sX)>>(uint(a4)%32)) ^ Lq
	s0 = a3 + a4
	ig = sQ - a4
	if uint32(sY) < uint32(ig) {
		ie = sZ
		a3 = s0
		sQ = ig
		goto eL
	}
	ft = sZ
	b6 = s0
	b7 = ig
	goto bZ
bJ:
	LH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(LH) < uint32(s3+2) {
		goto eM
	}
	in = s3
eN:
	LY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	te = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = in + te
	LZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(LZ+in))) = uint8(LY)
	L0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	tf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tf + te
	L3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L5 = int32(uint32(L0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(tf+L3))) = uint8(L5)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto bK
eM:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	if s4 == 16 {
		goto eO
	}
	if s4 < 8 {
		goto eP
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s9 + 1
	LM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(s9+LM))) = uint8(LN)
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[207]))) = uint16(LO)
	LP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	ta = LP - 8
eQ:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206]))) = ta
eP:
	tb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(tb) < uint32(tc) {
		goto eR
	}
	a5 = tc
eS:
	if a5 == 0 {
		goto ab
	}
	if a5 != 0 {
		goto eT
	}
eU:
	LS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = LS + a5
	LT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = LT + a5
	LU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = LU + a5
	LV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = LV - a5
	td = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = td - a5
	if td != a5 {
		goto ab
	}
	LW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = LW
ab:
	LX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if LX != 0 {
		aB = l0
		aC = c
		aD = B
		aE = y
		aF = A
		aG = x
		goto b
	}
	in = 0
	goto eN
eO:
	s5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	s6 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s5 + s6
	LI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(s5+LI))) = uint8(LJ)
	s7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s7 + s6
	LK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(s7+LK))) = uint8(LL)
	s8 = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[207]))) = uint16(s8)
	ta = s8
	goto eQ
eR:
	a5 = tb
	goto eS
eT:
	LQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	LR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	base.MemoryCopy(m, LQ, LR, a5)
	goto eU
bL:
	th = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ti = 1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = th + ti
	L7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(th+L7))) = uint8(Ma)
	tj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tj + ti
	Mb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(tj+Mb))) = uint8(Mc)
	tk = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[207]))) = uint16(tk)
	tm = tk
	goto bN
bO:
	a6 = tn
	goto bP
bQ:
	Mh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Mi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, Mh, Mi, a6)
	goto bR
a4:
	m.StepsLeft = d - 1
	Ms = Fn10851(m, b, at)
	a = m.M
	d = m.StepsLeft
	db = Ms
	goto C
a5:
	t6 = b + 148
ac:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 259 <= uint32(t7) {
		goto eV
	}
	m.StepsLeft = d - 1
	Fn10849(m, b)
	a = m.M
	d = m.StepsLeft
	t8 = 0
	fu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at|base.B2i32(259 <= uint32(fu)) == t8 {
		ed = t8
		goto w
	}
	if fu != 0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 0
	if at == 4 {
		goto eX
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if N5 == 0 {
		goto ad
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= iu {
		goto eY
	}
	um = 0
eZ:
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn10863(m, b, um, N7-iu, 0)
	a = m.M
	d = m.StepsLeft
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N8
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(bA)+28))
	un = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	if un == 16 {
		goto e0
	}
	if un < 8 {
		goto e1
	}
	us = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = us + 1
	Od = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(us+Od))) = uint8(Oe)
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[207]))) = uint16(Of)
	Og = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	ut = Og - 8
e2:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206]))) = ut
e1:
	uu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	uv = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if uint32(uu) < uint32(uv) {
		goto e3
	}
	bb = uv
e4:
	if bb == 0 {
		goto ae
	}
	if bb != 0 {
		goto e5
	}
e6:
	Oj = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = Oj + bb
	Ok = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Ok + bb
	Ol = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = Ol + bb
	Om = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = Om - bb
	uw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = uw - bb
	if uw != bb {
		goto ae
	}
	On = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = On
ae:
	Oo = *(*int32)(unsafe.Add(a, uint32(b)))
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+16))
	if Op != 0 {
		goto ad
	}
	ed = 0
w:
	db = ed
	goto C
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Mu != 0 {
		goto af
	}
	m.StepsLeft = d - 1
	Fn10849(m, b)
	a = m.M
	d = m.StepsLeft
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Mv != 0 {
		goto af
	}
	if at != 0 {
		goto e7
	}
	d9 = 0
x:
	db = d9
	goto C
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 0
	if at == 4 {
		goto e8
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if Nm == 0 {
		goto ag
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= ir {
		goto e9
	}
	tV = 0
fa:
	No = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn10863(m, b, tV, No-ir, 0)
	a = m.M
	d = m.StepsLeft
	Np = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Np
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(by)+28))
	tW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[206])))
	if tW == 16 {
		goto fb
	}
	if tW < 8 {
		goto fc
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = t1 + 1
	Nu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(t1+Nu))) = uint8(Nv)
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[207]))) = uint16(Nw)
	Nx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[206])))
	t2 = Nx - 8
fd:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[206]))) = t2
fc:
	t3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t4 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if uint32(t3) < uint32(t4) {
		goto fe
	}
	a9 = t4
ff:
	if a9 == 0 {
		goto ah
	}
	if a9 != 0 {
		goto fg
	}
fh:
	NA = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = NA + a9
	NB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = NB + a9
	NC = *(*int32)(unsafe.Add(a, uint32(by)+20))
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = NC + a9
	ND = *(*int32)(unsafe.Add(a, uint32(by)+16))
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = ND - a9
	t5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = t5 - a9
	if t5 != a9 {
		goto ah
	}
	NE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = NE
ah:
	NF = *(*int32)(unsafe.Add(a, uint32(b)))
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+16))
	if NG != 0 {
		goto ag
	}
	d9 = 0
	goto x
fi:
	d9 = 0
	goto x
af:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = io
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(Mw+Mx))))
	tt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = tt + c8
	My = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*uint8)(unsafe.Add(a, uint32(tt+My))) = uint8(io)
	tu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = tu + c8
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*uint8)(unsafe.Add(a, uint32(tu+Mz))) = uint8(io)
	tv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = tv + c8
	MA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*uint8)(unsafe.Add(a, uint32(tv+MA))) = uint8(ts)
	tw = b + 148 + ts<<2
	MB = int32(*(*uint16)(unsafe.Add(a, uint32(tw))))
	MC = MB + c8
	*(*uint16)(unsafe.Add(a, uint32(tw))) = uint16(MC)
	MD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = MD - c8
	ME = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tx = ME + c8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = tx
	MF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	MG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	if MF != MG {
		goto B
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= ip {
		goto fj
	}
	ty = 0
fk:
	m.StepsLeft = d - 1
	Fn10863(m, b, ty, tx-ip, 0)
	a = m.M
	d = m.StepsLeft
	MI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = MI
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	tz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	if tz == 16 {
		goto fl
	}
	if tz < 8 {
		goto fm
	}
	tE = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tE + 1
	MN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(tE+MN))) = uint8(MO)
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))) = uint16(MP)
	MQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	tF = MQ - 8
fn:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = tF
fm:
	tG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	tH = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if uint32(tG) < uint32(tH) {
		goto fo
	}
	a7 = tH
fp:
	if a7 == 0 {
		goto ai
	}
	if a7 != 0 {
		goto fq
	}
fr:
	MT = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = MT + a7
	MU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = MU + a7
	MV = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = MV + a7
	MW = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = MW - a7
	tI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tI - a7
	if tI != a7 {
		goto ai
	}
	MX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = MX
ai:
	MY = *(*int32)(unsafe.Add(a, uint32(b)))
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)+16))
	if MZ != 0 {
		goto B
	}
	goto fi
fj:
	MH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ty = MH + ip
	goto fk
fl:
	tA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	tB = 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tA + tB
	MJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(tA+MJ))) = uint8(MK)
	tC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tC + tB
	ML = *(*int32)(unsafe.Add(a, uint32(p)+8))
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(tC+ML))) = uint8(MM)
	tD = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))) = uint16(tD)
	tF = tD
	goto fn
fo:
	a7 = tG
	goto fp
fq:
	MR = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	MS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	base.MemoryCopy(m, MR, MS, a7)
	goto fr
E:
	d9 = is
	goto x
e8:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= iq {
		goto fs
	}
	tJ = 0
ft:
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn10863(m, b, tJ, M1-iq, 1)
	a = m.M
	d = m.StepsLeft
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = M2
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	tK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	if tK == 16 {
		goto fu
	}
	if tK < 8 {
		goto fv
	}
	tP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tP + 1
	M7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(tP+M7))) = uint8(M8)
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[207]))) = uint16(M9)
	Na = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	tQ = Na - 8
fw:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206]))) = tQ
fv:
	tR = *(*int32)(unsafe.Add(a, uint32(q)+20))
	tS = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if uint32(tR) < uint32(tS) {
		goto fx
	}
	a8 = tS
fy:
	if a8 == 0 {
		goto aj
	}
	if a8 != 0 {
		goto fz
	}
fA:
	Nd = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = Nd + a8
	Ne = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Ne + a8
	Nf = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = Nf + a8
	Ng = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = Ng - a8
	tT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tT - a8
	if tT != a8 {
		goto aj
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Nh
aj:
	Ni = *(*int32)(unsafe.Add(a, uint32(b)))
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+16))
	if Nj == 0 {
		goto fB
	}
fC:
	d9 = 3
	goto x
fs:
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tJ = M0 + iq
	goto ft
fu:
	tL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	tM = 1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tL + tM
	M3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(tL+M3))) = uint8(M4)
	tN = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tN + tM
	M5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(tN+M5))) = uint8(M6)
	tO = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[207]))) = uint16(tO)
	tQ = tO
	goto fw
fx:
	a8 = tR
	goto fy
fz:
	Nb = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Nc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	base.MemoryCopy(m, Nb, Nc, a8)
	goto fA
fB:
	tU = 2
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Nk != 0 {
		is = tU
		goto E
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Nl != 0 {
		is = tU
		goto E
	}
	goto fC
ag:
	is = 1
	goto E
e9:
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tV = Nn + ir
	goto fa
fb:
	tX = *(*int32)(unsafe.Add(a, uint32(r)+20))
	tY = 1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = tX + tY
	Nq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(tX+Nq))) = uint8(Nr)
	tZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = tZ + tY
	Ns = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(tZ+Ns))) = uint8(Nt)
	t0 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[207]))) = uint16(t0)
	t2 = t0
	goto fd
fe:
	a9 = t3
	goto ff
fg:
	Ny = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Nz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	base.MemoryCopy(m, Ny, Nz, a9)
	goto fh
fD:
	ed = 0
	goto w
ak:
	OT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	OU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	if OT != OU {
		goto ac
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= iB {
		goto fE
	}
	uW = 0
fF:
	m.StepsLeft = d - 1
	Fn10863(m, b, uW, uV-iB, 0)
	a = m.M
	d = m.StepsLeft
	OW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = OW
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	uX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	if uX == 16 {
		goto fG
	}
	if uX < 8 {
		goto fH
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u2 + 1
	O1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(u2+O1))) = uint8(O2)
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[207]))) = uint16(O3)
	O4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	u3 = O4 - 8
fI:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206]))) = u3
fH:
	u4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	u5 = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if uint32(u4) < uint32(u5) {
		goto fJ
	}
	bc = u5
fK:
	if bc == 0 {
		goto al
	}
	if bc != 0 {
		goto fL
	}
fM:
	O7 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = O7 + bc
	O8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O8 + bc
	O9 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = O9 + bc
	Pa = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = Pa - bc
	u6 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u6 - bc
	if u6 != bc {
		goto al
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Pb
al:
	Pc = *(*int32)(unsafe.Add(a, uint32(b)))
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)+16))
	if Pd != 0 {
		goto ac
	}
	goto fD
am:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(uN+uO))))
	da = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = iA + da
	OM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	uQ = 0
	*(*uint8)(unsafe.Add(a, uint32(OM+iA))) = uint8(uQ)
	uR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = uR + da
	ON = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*uint8)(unsafe.Add(a, uint32(uR+ON))) = uint8(uQ)
	uS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = uS + da
	OO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*uint8)(unsafe.Add(a, uint32(uS+OO))) = uint8(uP)
	uT = t6 + uP<<2
	OP = int32(*(*uint16)(unsafe.Add(a, uint32(uT))))
	OQ = OP + da
	*(*uint16)(unsafe.Add(a, uint32(uT))) = uint16(OQ)
	OR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = OR - da
	OS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uU = OS + da
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uU
	uV = uU
	goto ak
m:
	OL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	uN = eb
	uO = ec
	iA = OL
	goto am
an:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b9 == 0 {
		goto fN
	}
	ea = b9 + ca
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ea-1))))
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if au != Oq {
		eb = b9
		ec = ca
		goto m
	}
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+1)))
	if au != Or {
		eb = b9
		ec = ca
		goto m
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+2)))
	if au != Os {
		eb = b9
		ec = ca
		goto m
	}
	ix = b9
	iy = 2
fO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cb = ix + ca
	ux = cb + 3
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(ux))))
	if au != Ot {
		cc = ux
		goto k
	}
	uy = cb + 4
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(uy))))
	if au != Ou {
		cc = uy
		goto k
	}
	uz = cb + 5
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(uz))))
	if au != Ov {
		cc = uz
		goto k
	}
	uA = cb + 6
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(uA))))
	if au != Ow {
		cc = uA
		goto k
	}
	uB = cb + 7
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(uB))))
	if au != Ox {
		cc = uB
		goto k
	}
	uC = cb + 8
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(uC))))
	if au != Oy {
		cc = uC
		goto k
	}
	uD = cb + 9
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(uD))))
	if au != Oz {
		cc = uD
		goto k
	}
	uE = ix + 8
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(cb+10))))
	if OA == au {
		goto fP
	}
fQ:
	cc = uE + ca + 2
k:
	uF = cc - (ea + 258) + 258
	if uint32(uF) < uint32(iw) {
		goto fR
	}
	fv = iw
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	iz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	if uint32(fv) < 3 {
		uN = b9
		uO = ca
		iA = iz
		goto am
	}
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = iz + c9
	OB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*uint8)(unsafe.Add(a, uint32(OB+iz))) = uint8(c9)
	uG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = uG + c9
	OC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	uH = 0
	*(*uint8)(unsafe.Add(a, uint32(uG+OC))) = uint8(uH)
	uI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = uI + c9
	OD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	uJ = fv - 3
	*(*uint8)(unsafe.Add(a, uint32(uI+OD))) = uint8(uJ)
	uK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = uH
	OE = int32(*(*uint8)(unsafe.Add(a, uint32(uJ&255)+uint32(_consts[221]))))
	uL = t6 + OE<<2
	OF = int32(*(*uint16)(unsafe.Add(a, uint32(uL)+1028)))
	OG = OF + c9
	*(*uint16)(unsafe.Add(a, uint32(uL)+1028)) = uint16(OG)
	OH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2440)))
	OI = OH + c9
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(OI)
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = OJ - uK
	OK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uM = uK + OK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uM
	uV = uM
	goto ak
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	NH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b9 = NH
	iw = t7
	goto an
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 2 < uint32(fu) {
		b9 = t9
		iw = fu
		goto an
	}
	NI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eb = t9
	ec = NI
	goto m
F:
	ed = iv
	goto w
eX:
	it = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= it {
		goto fT
	}
	ua = 0
fU:
	NK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn10863(m, b, ua, NK-it, 1)
	a = m.M
	d = m.StepsLeft
	NL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = NL
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	ub = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	if ub == 16 {
		goto fV
	}
	if ub < 8 {
		goto fW
	}
	ug = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ug + 1
	NQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(ug+NQ))) = uint8(NR)
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[207]))) = uint16(NS)
	NT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	uh = NT - 8
fX:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206]))) = uh
fW:
	ui = *(*int32)(unsafe.Add(a, uint32(s)+20))
	uj = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if uint32(ui) < uint32(uj) {
		goto fY
	}
	ba = uj
fZ:
	if ba == 0 {
		goto ao
	}
	if ba != 0 {
		goto f0
	}
f1:
	NW = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = NW + ba
	NX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = NX + ba
	NY = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = NY + ba
	NZ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = NZ - ba
	uk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = uk - ba
	if uk != ba {
		goto ao
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = N0
ao:
	N1 = *(*int32)(unsafe.Add(a, uint32(b)))
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)+16))
	if N2 == 0 {
		goto f2
	}
f3:
	ed = 3
	goto w
fT:
	NJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ua = NJ + it
	goto fU
fV:
	uc = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ud = 1
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = uc + ud
	NM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(uc+NM))) = uint8(NN)
	ue = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ue + ud
	NO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(ue+NO))) = uint8(NP)
	uf = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[207]))) = uint16(uf)
	uh = uf
	goto fX
fY:
	ba = ui
	goto fZ
f0:
	NU = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	NV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	base.MemoryCopy(m, NU, NV, ba)
	goto f1
f2:
	ul = 2
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N3 != 0 {
		iv = ul
		goto F
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N4 != 0 {
		iv = ul
		goto F
	}
	goto f3
ad:
	iv = 1
	goto F
eY:
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	um = N6 + iu
	goto eZ
e0:
	uo = *(*int32)(unsafe.Add(a, uint32(t)+20))
	up = 1
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = uo + up
	N9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(uo+N9))) = uint8(Oa)
	uq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = uq + up
	Ob = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(uq+Ob))) = uint8(Oc)
	ur = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[207]))) = uint16(ur)
	ut = ur
	goto e2
e3:
	bb = uu
	goto e4
e5:
	Oh = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	Oi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	base.MemoryCopy(m, Oh, Oi, bb)
	goto e6
fN:
	eb = 0
	ec = ca
	goto m
fP:
	if uint32(iy) < 250 {
		ix = uE
		iy = iy + 8
		goto fO
	}
	goto fQ
fR:
	fv = uF
	goto fS
fE:
	OV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uW = OV + iB
	goto fF
fG:
	uY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	uZ = 1
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = uY + uZ
	OX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(uY+OX))) = uint8(OY)
	u0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u0 + uZ
	OZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(u0+OZ))) = uint8(O0)
	u1 = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[207]))) = uint16(u1)
	u3 = u1
	goto fI
fJ:
	bc = u4
	goto fK
fL:
	O5 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	O6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	base.MemoryCopy(m, O5, O6, bc)
	goto fM
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	goto a7
a8:
	Pg = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if Pg != 0 {
		av = ac
		aw = 0
		ax = cJ
		ay = cK
		az = cL
		aA = cM
		goto a
	}
	aB = ac
	aC = b
	aD = cJ
	aE = cK
	aF = cL
	aG = cM
	goto b
a9:
	Ph = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	iD = int32(int64(Ph) | int64(int32(2)<<(uint(iC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(iD)
	if 14 <= iC {
		goto f4
	}
	iE = iD
	fw = iC + 3
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fw
	if 10 <= fw {
		goto f6
	}
	iF = iE
	fx = fw + 7
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fx
	if fx == 16 {
		goto f8
	}
	if fx < 8 {
		goto f9
	}
	vk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vk + 1
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vk+Ps))) = uint8(iF)
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(Pt)
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	vl = Pu - 8
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = vl
f9:
	goto n
f4:
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u7 + u8
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(u7+Pi))) = uint8(iD)
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u9 + u8
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(u9+Pj))) = uint8(Pk)
	va = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	vb = int32(base.Ui32(int32(2)) >> (uint(16-va) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(vb)
	iE = vb
	fw = va - 13
	goto f5
f6:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vc + vd
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vc+Pl))) = uint8(iE)
	ve = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ve + vd
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(ve+Pm))) = uint8(Pn)
	vf = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(vf)
	Po = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	iF = vf
	fx = Po - 9
	goto f7
f8:
	vg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vh = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vg + vh
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vg+Pp))) = uint8(iF)
	vi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vi + vh
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Pr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(vi+Pq))) = uint8(Pr)
	vj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(vj)
	vl = vj
	goto ga
ba:
	Pv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))))
	vm = int32(int64(Pv) | int64(fy<<(uint(fz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(vm)
	vn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vo = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vn + vo
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vn+Pw))) = uint8(vm)
	vp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vp + vo
	Px = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(vp+Px))) = uint8(Py)
	vq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	vr = int32(base.Ui32(int32(0)) >> (uint(16-vq) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = uint16(vr)
	iG = vr
	fA = vq - 13
	goto bb
bc:
	vt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vt + vu
	PA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(vt+PA))) = uint8(iG)
	vv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vv + vu
	PB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(vv+PB))) = uint8(PC)
	goto R
bd:
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	base.MemoryFill(m, PQ, int32(0), vD)
	goto be
bf:
	vF = *(*int32)(unsafe.Add(a, uint32(v)+20))
	vG = 1
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = vF + vG
	PS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(vF+PS))) = uint8(PT)
	vH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = vH + vG
	PU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(vH+PU))) = uint8(PV)
	vI = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[207]))) = uint16(vI)
	vK = vI
	goto bh
bi:
	bd = vL
	goto bj
bk:
	P0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	P1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	base.MemoryCopy(m, P0, P1, bd)
	goto bl
by:
	vP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vP + cN
	P8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(vP+P8))) = uint8(iK)
	P9 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	vQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vQ + cN
	Qa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	vR = 8
	Qb = int32(uint32(P9) >> (uint(vR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(vQ+Qa))) = uint8(Qb)
	Qc = int32(*(*uint16)(unsafe.Add(a, uint32(z)+50)))
	vS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vS + cN
	Qd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(vS+Qd))) = uint8(Qc)
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(z)+51)))
	vT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vT + cN
	Qf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(vT+Qf))) = uint8(Qe)
	Qg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	vU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vU + cN
	Qh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(vU+Qh))) = uint8(Qg)
	Qi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vV + cN
	Qj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Qk = int32(uint32(Qi) >> (uint(vR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(vV+Qj))) = uint8(Qk)
	Ql = int32(*(*uint16)(unsafe.Add(a, uint32(z)+10)))
	vW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vW + cN
	Qm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(vW+Qm))) = uint8(Ql)
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(z)+11)))
	v1 = Qn
	goto bz
bA:
	v4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	v5 = 1
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = v4 + v5
	Qv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))))
	*(*uint8)(unsafe.Add(a, uint32(v4+Qv))) = uint8(Qw)
	v6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = v6 + v5
	Qx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[208]))))
	*(*uint8)(unsafe.Add(a, uint32(v6+Qx))) = uint8(Qy)
	v7 = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))) = uint16(v7)
	v9 = v7
	goto bC
bD:
	be = wa
	goto bE
bF:
	QD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	QE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	base.MemoryCopy(m, QD, QE, be)
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0 - wd
	goto bI
aA:
	QP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if QP == 0 {
		iM = cP
		goto I
	}
	goto aB
az:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	m.StepsLeft = d
	return 3
aC:
	wh = *(*int32)(unsafe.Add(a, uint32(C)+80))
	QQ = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if wh == QQ {
		goto gb
	}
	wi = we
	wj = wh
gc:
	QU = *(*int32)(unsafe.Add(a, uint32(C)+76))
	*(*int32)(unsafe.Add(a, uint32(QU+wj<<2))) = wi
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = 0
	QV = *(*int32)(unsafe.Add(a, uint32(C)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = QV + 1
	goto aD
gb:
	m.StepsLeft = d - 1
	QR = Fn11123(m, C+76, 1, 16)
	a = m.M
	d = m.StepsLeft
	if QR != 0 {
		QS = *(*int32)(unsafe.Add(a, uint32(C)+80))
		QT = *(*int32)(unsafe.Add(a, uint32(C)+64))
		wi = QT
		wj = QS
		goto gc
	}
	m.StepsLeft = d
	return 3
aE:
	wk = 1
	goto aF
}
func Fn10538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var gl, aa, gm, gn, cX, gp, gq, f, aV, h, i, j, e, ac, d, b int32
	var aW, g, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, Z, cY, gr, aK, cZ, gs, c0, bL, bm, c1, c2, bn, gt, c3, c4 int32
	var c5, c6, c7, aX, bM, c8, bN, c9, aL, bo, bp, bq, br, da, gu, bs int32
	var db, dc, gv, dd, gw, gx, gy, gz, gA, de, df, dg, gB, dh, gC, di int32
	var gD, dj, gE, gF, aE, gG, gH, dk, aY, dl, gI, dm, gJ, gK, dn, gL int32
	var do, bO, bP, gM, dp, gN, aM, gO, gP, gQ, gR, bQ, dq, gS, gT, gU int32
	var aZ, gV, dr, gW, ds, dt, gX, du, gY, gZ, g0, g1, g2, bR, dv, dw int32
	var g3, dx, g4, dy, g5, dz, dA, dB, g6, g7, bS, bT, g8, dC, bU, bt int32
	var dD, dE, bu, dF, dG, dH, dI, dJ, dK, bV, dL, bW, a0, dM, bX, bY int32
	var bZ, b0, b1, dN, g9, b2, aN, ha, dO, dP, dQ, hb, dR, hc, dS, aO int32
	var dT, b3, dU, hd, b4, he, dV, hf, hg, hh, hi, hj, dW, dX, hk, hl int32
	var dY, hm, dZ, hn, d0, d1, d2, ho, hp, hq, hr, Y, hs, b5, ht, hu int32
	var d3, hv, hw, hx, a1, hy, d4, hz, d5, d6, hA, d7, hB, hC, hD, hE int32
	var hF, b6, d8, d9, hG, ea, hH, eb, hI, ec, ed, aF, hJ, hK, hL, ee int32
	var hM, ef, eg, hN, eh, hO, hP, hQ, hR, hS, b7, ei, b8, af, hT, a2 int32
	var ej, ek, b9, hU, bv, el, hV, em, en, eo, bw, ep, hW, eq, er, bx int32
	var es, hX, et, eu, ev, ew, ex, ey, by, hY, hZ, aP, ez, eA, h0, eB int32
	var h1, eC, eD, bz, ca, cb, h2, bA, bB, h3, h4, a3, cc, eE, cd, eF int32
	var ce, bC, h5, h6, a4, cf, eG, cg, eH, h7, h8, eI, h9, ia, eJ, eK int32
	var ib, ic, id, ie, ig, ch, eL, eM, ih, eN, ii, eO, ij, eP, a5, eQ int32
	var ik, il, eR, a6, eS, im, eT, in, io, eU, ip, eV, ci, cj, iq, eW int32
	var ir, aQ, is, it, iu, iv, ck, eX, iw, ix, iy, a7, iz, eY, iA, eZ int32
	var e0, iB, e1, iC, iD, iE, iF, iG, cl, e2, e3, iH, e4, iI, e5, iJ int32
	var e6, e7, cm, iK, cn, iL, e8, iM, aH, e9, co, fa, iN, cp, iO, fb int32
	var iP, iQ, iR, iS, iT, fc, fd, bD, fe, ff, iU, a8, fg, cq, iV, bE int32
	var a9, fh, cr, fi, fj, iW, fk, fl, iX, fm, fn, iY, fo, bF, cs, ct int32
	var iZ, i0, i1, fp, i2, ba, fq, cu, fr, bb, fs, ft, i3, cv, fu, i4 int32
	var i5, i6, fv, fw, fx, i7, i8, i9, bc, fy, cw, ja, fz, fA, fB, fC int32
	var jb, jc, fD, jd, fE, je, fF, jf, bd, fG, cx, jg, fH, jh, ji, jj int32
	var fI, jk, fJ, jl, fK, jm, jn, fL, jo, fM, jp, fN, jq, jr, fO, js int32
	var be, cy, jt, ju, jv, cz, fP, bf, fQ, bG, jw, cA, fR, jx, cB, cC int32
	var jy, fS, aI, fT, cD, fU, jz, cE, aG, bg, jA, aR, fV, cF, fW, fX int32
	var cG, fY, bh, cH, cI, fZ, cJ, f0, cK, jB, jC, f1, f2, f3, bH, f4 int32
	var cL, f5, f6, cM, f7, aJ, aS, bi, jD, jE, jF, jG, jH, f8, ab, f9 int32
	var ga, gb, cN, cO, cP, bI, jI, jJ, gc, jK, gd, jL, ge, B, C, D int32
	var E, F, G, A, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, jM, cQ, gf, gg, jN, jO, jP, jQ, gh, jR, gi, jS int32
	var gj, ag, ah, ai, aj, ak, al, am, ad, ae, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, jT, bJ, cR, jU, jV int32
	var jW, cS, jX, aT, jY, bK, jZ, bj, cT, j0, bk, cU, j1, bl float64
	var cV, aU, j2, cW, j3, gk, j4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gU, g0, hh, hq, hx, hD, hQ, hU, h3, h5, h9, id, iy, iE, iR
	gl = m.G0
	aa = gl - 464
	m.G0 = aa
	gm = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < gm {
		bJ = aa
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	cX = gn + l1<<4
	gp = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+8)))
	f = l0
	aV = l1
	h = l2
	i = l3
	j = l4
	e = l5
	ac = l6
	d = l7
	b = aa
	aW = gp + gq
	g = l0 + 112
	k = l0 + 126
	l = aa + 200
	n = aa + 24
	o = aa + 22
	p = l0 + 76
	q = l2 + 8
	r = aa + 228
	s = l2 + 120
	t = aa + 252
	u = l0 + 80
	v = aa + 111
	w = aa + 96
	x = aa + 60
	y = aa + 310
	z = aa + 374
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = aV + 1
	cY = Z << 4
	gr = *(*int32)(unsafe.Add(a, uint32(f)+188))
	aK = cY + gr
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	gs = *(*int32)(unsafe.Add(a, uint32(f)+128))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+124)))
	bL = base.I32_extend16_s(c0)
	if bL < 0 {
		goto X
	}
	bm = bL >> 5
Y:
	if aW < bm {
		goto Z
	}
	c1 = bm
aa:
	c2 = 0
	if c2 <= aW {
		goto ab
	}
	bn = c2
ac:
	if c0&17 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	c4 = 1
	c5 = 0
	bo = k + bn<<(uint(c4)%32)
	bp = c5
	bq = c5
	br = c4
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if bs&2 != 0 {
		goto af
	}
	db = gu
ag:
	if bs&17 != 0 {
		goto ah
	}
	dc = db
ai:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bs < 0 {
		goto aj
	}
	dd = bs >> 5
ak:
	gw = *(*int32)(unsafe.Add(a, uint32(da)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+20))
	m.StepsLeft = c - 1
	gy = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, da, dc, dd)
	a = m.M
	c = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	df = base.I32_extend16_s(de)
	if df < 0 {
		goto al
	}
	dg = df >> 5
am:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = gz + dg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if de&4 == 0 {
		goto l
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dh = gB - 4
	gC = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = gC - 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if di != 0 {
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dj = gD - 4
	if dj == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, dj)
	a = m.M
	c = m.StepsLeft
l:
	if cZ == 1 {
		bJ = b
		goto j
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+8)))
	aE = gE + gF
	switch cZ - 4 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		ag = f
		ah = Z
		ai = h
		aj = i
		ak = j
		al = e
		am = ac
		ad = d
		ae = b
		an = aE
		ao = g
		ap = k
		aq = l
		ar = n
		as = o
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
	}
c:
	jT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if jT <= 0 {
		f = ag
		aV = ah
		h = ai
		i = aj
		j = ak
		e = al
		ac = am
		d = ad
		b = ae
		aW = an
		g = ao
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		goto W
	}
	bJ = ae
j:
	m.G0 = bJ + 464
	m.StepsLeft = c
	return
x:
	jU = *(*int32)(unsafe.Add(a, uint32(cR)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	m.StepsLeft = c - 1
	m.T0[jV].(func(*base.Module, int32))(m, cR)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bm = gs
	goto Y
Z:
	c1 = aW
	goto aa
ab:
	bn = c1
	goto ac
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	c7 = 1
	aX = c6 + bn<<(uint(c7)%32)
	bM = gt - aW
	c8 = bm - bn
	if bM < c8 {
		goto ap
	}
	bN = c8
aq:
	c9 = 0
	if c9 <= bM {
		goto ar
	}
	aL = c9
as:
	if aL < 0 {
		goto at
	}
	if uint32(aL) <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	bo = aX
	bp = bN
	bq = aX
	br = 65512
	goto k
ad:
	gt = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bL&2 != 0 {
		c6 = k
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if c3 != 0 {
		c6 = c3
		goto y
	}
	goto ae
ap:
	bN = bM
	goto aq
ar:
	aL = bN
	goto as
at:
	bo = aX
	bp = 0
	bq = 0
	br = c7
	goto k
au:
	bo = aX
	bp = aL
	bq = aX
	br = aL<<5 | 8
	goto k
af:
	db = o
	goto ag
ah:
	dc = 0
	goto ai
aj:
	dd = gv
	goto ak
al:
	dg = gA
	goto am
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+188))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+cY)+12))
	g6 = int32(*(*int16)(unsafe.Add(a, uint32(aK)+10)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bS = dA + aV<<4
	bT = *(*int32)(unsafe.Add(a, uint32(bS+36)))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+124)))
	bU = base.I32_extend16_s(dC)
	if bU < 0 {
		goto av
	}
	bt = bU >> 5
aw:
	if bT < bt {
		goto ax
	}
	dD = bt
ay:
	dE = 0
	if dE <= bT {
		goto az
	}
	bu = dE
aA:
	if dC&17 == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25837860
	dH = 1
	dI = 0
	bX = dI
	bY = dI
	bZ = k + bu<<(uint(dH)%32)
	b0 = dH
z:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bX
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(bS+42))))
	dN = 0
	if base.B2i32(dN <= b1)&base.B2i32(b1 < j) == dN {
		goto aD
	}
	if i == 0 {
		goto aE
	}
	Y = i + b1*96
	if h == 0 {
		goto A
	}
	hs = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if hs != Z {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+116))
	jW = *(*float64)(unsafe.Add(a, uint32(h)+104))
	if base.F64_eq(jW, float64(0)) != 0 {
		goto aF
	}
	ht = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(ht)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < hu {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25872676
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d3
	hv = *(*int32)(unsafe.Add(a, uint32(b5)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	m.StepsLeft = c - 1
	hx = m.T0[hw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b5, Y, b+16, b+368, d)
	a = m.M
	c = m.StepsLeft
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if hy <= d3 {
		goto aG
	}
	d9 = a1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if d9&4 == 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ea = hG - 4
	hH = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = hH - 1
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	if eb != 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ec = hI - 4
	if ec == 25542640 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ec)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
a:
	jM = *(*int32)(unsafe.Add(a, uint32(B)+188))
	if Z < dB {
		goto aI
	}
	cQ = Z
aJ:
	gf = 4
	gg = jM + cQ<<(uint(gf)%32)
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(gg)+8)))
	jO = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+304)) = 25837860
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+308)))
	if jP&gf == 0 {
		goto m
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+320))
	gh = jQ - 4
	jR = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = jR - 1
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	if gi != 0 {
		goto m
	}
	jS = *(*int32)(unsafe.Add(a, uint32(A)+320))
	gj = jS - 4
	if gj == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, gj)
	a = m.M
	c = m.StepsLeft
m:
	ag = B
	ah = cQ
	ai = C
	aj = D
	ak = E
	al = F
	am = 0
	ad = G
	ae = A
	an = jO + jN
	ao = H
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = O
	av = P
	aw = Q
	ax = R
	ay = S
	az = T
	aA = U
	aB = V
	aC = W
	aD = X
	goto c
an:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+184)))
	if gG != 0 {
		goto aK
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+236))
	if dk == 0 {
		goto aL
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(gR)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if 0 < gQ {
		ag = f
		ah = Z
		ai = h
		aj = i
		ak = j
		al = e
		am = ac
		ad = d
		ae = b
		an = aE
		ao = g
		ap = k
		aq = l
		ar = n
		as = o
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		goto c
	}
	bQ = dk
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25872676
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dq
	gS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	m.StepsLeft = c - 1
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bQ, q, b+16, b+368, d)
	a = m.M
	c = m.StepsLeft
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if gV <= dq {
		goto aN
	}
	dw = aZ
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if dw&4 == 0 {
		ag = f
		ah = Z
		ai = h
		aj = i
		ak = j
		al = e
		am = ac
		ad = d
		ae = b
		an = aE
		ao = g
		ap = k
		aq = l
		ar = n
		as = o
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dx = g3 - 4
	g4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = g4 - 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if dy != 0 {
		ag = f
		ah = Z
		ai = h
		aj = i
		ak = j
		al = e
		am = ac
		ad = d
		ae = b
		an = aE
		ao = g
		ap = k
		aq = l
		ar = n
		as = o
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dz = g5 - 4
	if dz == 25542640 {
		ag = f
		ah = Z
		ai = h
		aj = i
		ak = j
		al = e
		am = ac
		ad = d
		ae = b
		an = aE
		ao = g
		ap = k
		aq = l
		ar = n
		as = o
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		aC = y
		aD = z
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, dz)
	a = m.M
	c = m.StepsLeft
	ag = f
	ah = Z
	ai = h
	aj = i
	ak = j
	al = e
	am = ac
	ad = d
	ae = b
	an = aE
	ao = g
	ap = k
	aq = l
	ar = n
	as = o
	at = p
	au = q
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	goto c
aK:
	gH = *(*int32)(unsafe.Add(a, uint32(h)+116))
	m.StepsLeft = c - 1
	Fn10539(m, e, gH, q, s, d)
	a = m.M
	c = m.StepsLeft
	ag = f
	ah = Z
	ai = h
	aj = i
	ak = j
	al = e
	am = ac
	ad = d
	ae = b
	an = aE
	ao = g
	ap = k
	aq = l
	ar = n
	as = o
	at = p
	au = q
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	goto c
aL:
	m.StepsLeft = c - 1
	aY = Fn11024(m, p, d, 25895896)
	a = m.M
	c = m.StepsLeft
	dl = 0
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dl < gI {
		aM = dl
		goto B
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+16))
	m.StepsLeft = c - 1
	dn = m.T0[gK].(func(*base.Module, int32) int32)(m, dm)
	a = m.M
	c = m.StepsLeft
	gL = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	do = gL - 1
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = do
	if do == 0 {
		goto aP
	}
aQ:
	if dn != 0 {
		aM = dn
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	aM = 0
B:
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = aM
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gO {
		cR = aM
		goto x
	}
	if aM != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	ag = f
	ah = Z
	ai = h
	aj = i
	ak = j
	al = e
	am = ac
	ad = d
	ae = b
	an = aE
	ao = g
	ap = k
	aq = l
	ar = n
	as = o
	at = p
	au = q
	av = r
	aw = s
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	aC = y
	aD = z
	goto c
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if bO != 0 {
		goto aS
	}
	bP = aY
aT:
	gM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bO != 0 {
		goto aU
	}
	dp = 4
aV:
	gN = *(*int32)(unsafe.Add(a, uint32(gM+dp)))
	m.StepsLeft = c - 1
	m.T0[gN].(func(*base.Module, int32))(m, bP)
	a = m.M
	c = m.StepsLeft
	goto aQ
aS:
	bP = bO
	goto aT
aU:
	dp = 12
	goto aV
aR:
	gP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	bQ = aM
	goto aM
aN:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aZ&2 != 0 {
		goto aW
	}
	ds = gW
aX:
	if aZ&17 != 0 {
		goto aY
	}
	dt = ds
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aZ < 0 {
		goto a0
	}
	du = aZ >> 5
a1:
	gY = *(*int32)(unsafe.Add(a, uint32(dr)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+20))
	m.StepsLeft = c - 1
	g0 = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, dr, dt, du)
	a = m.M
	c = m.StepsLeft
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if bR < 0 {
		goto a2
	}
	dv = bR >> 5
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g1 + dv
	dw = bR
	goto aO
aW:
	ds = o
	goto aX
aY:
	dt = 0
	goto aZ
a0:
	du = gX
	goto a1
a2:
	dv = g2
	goto a3
av:
	bt = g8
	goto aw
ax:
	dD = bT
	goto ay
az:
	bu = dD
	goto aA
C:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25837860
	dK = 1
	bV = dJ + bu<<(uint(dK)%32)
	dL = 0
	bW = bt - bu
	if bW < dL {
		goto a4
	}
	if dF < bW {
		goto a5
	}
	a0 = bW
a6:
	if uint32(a0) <= 1023 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a0
	dM = 65512
a8:
	bX = bV
	bY = a0
	bZ = bV
	b0 = dM
	goto z
aB:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bS+40))))
	if bU&2 != 0 {
		dJ = k
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if dG != 0 {
		dJ = dG
		goto C
	}
	goto aC
a4:
	bX = dL
	bY = 0
	bZ = bV
	b0 = dK
	goto z
a5:
	a0 = dF
	goto a6
a7:
	dM = a0<<5 | 8
	goto a8
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8060962
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if b2 < 0 {
		goto a9
	}
	aN = b2 >> 5
ba:
	if aN != 0 {
		goto bb
	}
	dR = b + 16
bc:
	hc = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(hc)
	dS = 0
	m.StepsLeft = c - 1
	aO = Fn8749(m, dR, b+368, dS, 1)
	a = m.M
	c = m.StepsLeft
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+4)))
	b3 = base.I32_extend16_s(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if dT&17 != 0 {
		b4 = dS
		goto D
	}
	if b3&2 != 0 {
		goto bd
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	b4 = hd
D:
	he = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if b3 < 0 {
		goto be
	}
	dV = b3 >> 5
bf:
	hf = *(*int32)(unsafe.Add(a, uint32(dU)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+20))
	m.StepsLeft = c - 1
	hh = m.T0[hg].(func(*base.Module, int32, int32, int32) int32)(m, dU, b4, dV)
	a = m.M
	c = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(aO)+4)))
	if dW < 0 {
		goto bg
	}
	dX = dW >> 5
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hi + dX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if hk&4 == 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dY = hl - 4
	hm = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = hm - 1
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	if dZ != 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = hn - 4
	if d0 == 25542640 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, d0)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
a9:
	aN = g9
	goto ba
bb:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if b2&2 != 0 {
		goto bi
	}
	dO = ha
bj:
	dP = 0
	if dP < aN {
		goto bk
	}
	dQ = dP
bl:
	m.StepsLeft = c - 1
	hb = Fn8749(m, b+16, dO, aN>>31&aN, dQ)
	a = m.M
	c = m.StepsLeft
	dR = hb
	goto bc
bi:
	dO = y
	goto bj
bk:
	dQ = aN
	goto bl
bd:
	b4 = aO + 6
	goto D
be:
	dV = he
	goto bf
bg:
	dX = hj
	goto bh
aE:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	d2 = 4
	ho = *(*int32)(unsafe.Add(a, uint32(d1)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+20))
	m.StepsLeft = c - 1
	hq = m.T0[hp].(func(*base.Module, int32, int32, int32) int32)(m, d1, 25904946, d2)
	a = m.M
	c = m.StepsLeft
	hr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hr + d2
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
A:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if ed == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	aF = Fn8593(m, ed, Z)
	a = m.M
	c = m.StepsLeft
	if aF == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	hJ = Fn899(m, aF, 25872728, 25904896, 0)
	a = m.M
	c = m.StepsLeft
	if hJ != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	hK = Fn899(m, aF, 25872728, 25905584, 0)
	a = m.M
	c = m.StepsLeft
	if hK != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	hL = Fn899(m, aF, 25872728, 25897892, 0)
	a = m.M
	c = m.StepsLeft
	if hL != 0 {
		goto E
	}
	ee = 0
	m.StepsLeft = c - 1
	hM = Fn899(m, aF, 25872728, 25905632, ee)
	a = m.M
	c = m.StepsLeft
	if hM == ee {
		goto bm
	}
E:
	ef = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25837860
	eg = 0
	hN = *(*int32)(unsafe.Add(a, uint32(d)))
	if hN <= eg {
		goto bn
	}
	b8 = ef
	af = eg
bo:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if b8&2 != 0 {
		goto bp
	}
	a2 = hT
bq:
	ej = af >> 31 & af << 1
	ek = 0
	if ek < af {
		goto br
	}
	b9 = ek
bs:
	hU = base.B2i32(af <= 0)
	if af <= 0 {
		goto F
	}
	bv = ej
	el = b9 << 1
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(bv+a2))))
	if hV != 123 {
		goto bu
	}
	if 0 <= bv {
		goto bv
	}
F:
	eo = 0
	if af <= 0 {
		bx = eo
		goto G
	}
	bw = ej + a2
	ep = b9 << 1
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if hW == 39 {
		goto bx
	}
	eq = 2
	er = ep - eq
	if er != 0 {
		bw = bw + eq
		ep = er
		goto bw
	}
	bx = eo
G:
	es = 0
	if base.B2i32(bx == es)|base.B2i32(bx-a2 < es) != 0 {
		goto H
	}
	hX = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if hX == 1 {
		goto H
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25872636
	m.StepsLeft = c - 1
	et = Fn8492(m)
	a = m.M
	c = m.StepsLeft
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25543456
	if et != 0 {
		goto by
	}
	ev = eu
bz:
	m.StepsLeft = c - 1
	Fn8478(m, n, et+ev+4)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ew = Fn8492(m)
	a = m.M
	c = m.StepsLeft
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25543456
	if ew != 0 {
		goto bA
	}
	ey = ex
bB:
	m.StepsLeft = c - 1
	Fn8478(m, x, ew+ey+4)
	a = m.M
	c = m.StepsLeft
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25904796
	m.StepsLeft = c - 1
	Fn8478(m, w, u)
	a = m.M
	c = m.StepsLeft
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = cV
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(l)+23)) = by
	hY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(hY)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25897936
	hZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if by < hZ {
		goto I
	}
	m.StepsLeft = c - 1
	aP = Fn1061(m, 524)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		goto bC
	}
	base.MemoryFill(m, aP+8, int32(0), int32(516))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 32
	ez = aP + 12
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aP
I:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(r)+13)) = aU
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(r))) = aU
	*(*int64)(unsafe.Add(a, uint32(t))) = aU
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = 4294967296
	eA = 25905152
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eA
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	eB = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eB
	switch h0 {
	case 0:
		bz = 8637602
		goto o
	case 1:
		goto bD
	case 2:
		goto bE
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = c - 1
	Fn10539(m, e, b5, q, s, d)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
aG:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1&2 != 0 {
		goto bF
	}
	d5 = hz
bG:
	if a1&17 != 0 {
		goto bH
	}
	d6 = d5
bI:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 < 0 {
		goto bJ
	}
	d7 = a1 >> 5
bK:
	hB = *(*int32)(unsafe.Add(a, uint32(d4)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	m.StepsLeft = c - 1
	hD = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, d4, d6, d7)
	a = m.M
	c = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if b6 < 0 {
		goto bL
	}
	d8 = b6 >> 5
bM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hE + d8
	d9 = b6
	goto aH
bF:
	d5 = o
	goto bG
bH:
	d6 = 0
	goto bI
bJ:
	d7 = hA
	goto bK
bL:
	d8 = hF
	goto bM
bm:
	m.StepsLeft = c - 1
	Fn10540(m, e, aF, Y, d)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
n:
	if uint32(g7-5) < 2 {
		goto bN
	}
	a5 = 0
bO:
	if a5 != 0 {
		goto bP
	}
bQ:
	il = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	switch il {
	case 0:
		goto bR
	case 1, 2, 5:
		goto bS
	case 3:
		goto bT
	default:
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iL {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
p:
	aH = Y + 28
bU:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	co = base.I32_extend16_s(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if e9&17 != 0 {
		cp = 0
		goto J
	}
	if co&2 != 0 {
		cp = aH + 6
		goto J
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	cp = iN
J:
	iO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if co < 0 {
		goto bV
	}
	fb = co >> 5
bW:
	iP = *(*int32)(unsafe.Add(a, uint32(fa)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+20))
	m.StepsLeft = c - 1
	iR = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, fa, cp, fb)
	a = m.M
	c = m.StepsLeft
	iS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fc = int32(*(*int16)(unsafe.Add(a, uint32(aH)+4)))
	if fc < 0 {
		goto bX
	}
	fd = fc >> 5
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iS + fd
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25872676
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eh
	hO = *(*int32)(unsafe.Add(a, uint32(aF)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+20))
	m.StepsLeft = c - 1
	hQ = m.T0[hP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aF, Y, b+368, b+16, d)
	a = m.M
	c = m.StepsLeft
	hR = *(*int32)(unsafe.Add(a, uint32(b)+376))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+372)))
	b7 = base.I32_extend16_s(hS)
	if b7 < eh {
		goto bZ
	}
	ei = b7 >> 5
b0:
	b8 = b7
	af = ei
	goto bo
bZ:
	ei = hR
	goto b0
bp:
	a2 = z
	goto bq
br:
	b9 = af
	goto bs
K:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25837860
	if eM&4 == 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+384))
	eN = ih - 4
	ii = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = ii - 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	if eO != 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+384))
	eP = ij - 4
	if eP == 25542640 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, eP)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if b8&17 != 0 {
		goto b1
	}
	eK = a2
b2:
	ib = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	m.StepsLeft = c - 1
	id = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, eJ, eK, af)
	a = m.M
	c = m.StepsLeft
	ie = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ch = int32(*(*int16)(unsafe.Add(a, uint32(b)+372)))
	if ch < 0 {
		goto b3
	}
	eL = ch >> 5
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ie + eL
	eM = ch
	goto K
bu:
	em = 2
	en = el - em
	if en != 0 {
		bv = bv + em
		el = en
		goto bt
	}
	goto F
bx:
	bx = bw
	goto G
by:
	ev = 648
	goto bz
bA:
	ey = 648
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto I
o:
	ca = b + 16
	cb = 0
	h2 = m.G0
	bA = h2 - 48
	m.G0 = bA
	m.StepsLeft = c - 1
	bB = Fn8485(m, bA+12, bz, cb, cb, cb)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	h3 = Fn8486(m, b+20, bB)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB))) = 25543456
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if h4 != 2 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	if a3 == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	eE = 0
	if base.B2i32(cc == eE)|base.B2i32(cc == 25542640) == eE {
		goto b5
	}
b6:
	cd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	eF = 0
	if base.B2i32(cd == eF)|base.B2i32(cd == 25542640) == eF {
		goto b7
	}
b8:
	if a3 == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
q:
	ce = 0
	m.StepsLeft = c - 1
	bC = Fn8485(m, bA+12, bz, ce, ce, ce)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	h5 = Fn8486(m, b+56, bC)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bC))) = 25543456
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+4)))
	if h6 != 2 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	if a4 == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	eG = 0
	if base.B2i32(cf == eG)|base.B2i32(cf == 25542640) == eG {
		goto b9
	}
ca:
	cg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	eH = 0
	if base.B2i32(cg == eH)|base.B2i32(cg == 25542640) == eH {
		goto cb
	}
cc:
	if a4 == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, a4)
	a = m.M
	c = m.StepsLeft
r:
	m.G0 = bA + 48
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+40))
	m.StepsLeft = c - 1
	m.T0[h8].(func(*base.Module, int32, int32, int32))(m, ca, b+368, d)
	a = m.M
	c = m.StepsLeft
	eI = 0
	m.StepsLeft = c - 1
	Fn10538(m, ca, eI, eI, i, j, e, ac, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	h9 = Fn10516(m, ca)
	a = m.M
	c = m.StepsLeft
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(b)+372)))
	eM = ia
	goto K
bE:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eC = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	if eC != 0 {
		goto cd
	}
	eD = 8637602
ce:
	bz = eD
	goto o
bD:
	bz = v
	goto o
cd:
	eD = eC
	goto ce
b5:
	m.StepsLeft = c - 1
	Fn1062(m, cc)
	a = m.M
	c = m.StepsLeft
	goto b6
b7:
	m.StepsLeft = c - 1
	Fn1062(m, cd)
	a = m.M
	c = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = c - 1
	Fn1062(m, cf)
	a = m.M
	c = m.StepsLeft
	goto ca
cb:
	m.StepsLeft = c - 1
	Fn1062(m, cg)
	a = m.M
	c = m.StepsLeft
	goto cc
b1:
	eK = 0
	goto b2
b3:
	eL = ig
	goto b4
L:
	bD = aV + 3
	if a5 == 2 {
		goto cf
	}
	switch a5 - 3 {
	case 0, 2:
		goto cg
	case 1:
		goto ch
	default:
		cP = 5
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	bI = b + 304
	*(*int32)(unsafe.Add(a, uint32(bI))) = 25837860
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	if jI&4 == 0 {
		goto s
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	gc = jJ - 4
	jK = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = jK - 1
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	if gd != 0 {
		goto s
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	ge = jL - 4
	if ge == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, ge)
	a = m.M
	c = m.StepsLeft
s:
	bJ = b
	goto j
bN:
	a5 = g6
	goto bO
bP:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if eQ == 0 {
		goto L
	}
	m.StepsLeft = c - 1
	ik = Fn8593(m, eQ, Z)
	a = m.M
	c = m.StepsLeft
	if ik == 0 {
		goto L
	}
	goto bQ
bT:
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if e8 != 0 {
		aH = e8
		goto bU
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iM {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto p
bR:
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+240))
	if e7 != 0 {
		cn = e7
		goto N
	}
	m.StepsLeft = c - 1
	cm = Fn9233(m, 3, 7, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = cm
	if cm != 0 {
		cn = cm
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	iK = *(*int32)(unsafe.Add(a, uint32(f)+240))
	cn = iK
N:
	m.StepsLeft = c - 1
	Fn10540(m, e, cn, Y, d)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
bS:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+236))
	if eR == 0 {
		goto ci
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	iv = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if 0 < iu {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	ck = eR
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 25872676
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eX
	iw = *(*int32)(unsafe.Add(a, uint32(ck)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+20))
	m.StepsLeft = c - 1
	iy = m.T0[ix].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ck, Y, b+16, b+368, d)
	a = m.M
	c = m.StepsLeft
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if iz <= eX {
		goto ck
	}
	e3 = a7
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if e3&4 == 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e4 = iH - 4
	iI = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = iI - 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e5 != 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e6 = iJ - 4
	if e6 == 25542640 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, e6)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
ci:
	m.StepsLeft = c - 1
	a6 = Fn11024(m, p, d, 25895896)
	a = m.M
	c = m.StepsLeft
	eS = 0
	im = *(*int32)(unsafe.Add(a, uint32(d)))
	if eS < im {
		aQ = eS
		goto O
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	in = *(*int32)(unsafe.Add(a, uint32(eT)))
	io = *(*int32)(unsafe.Add(a, uint32(in)+16))
	m.StepsLeft = c - 1
	eU = m.T0[io].(func(*base.Module, int32) int32)(m, eT)
	a = m.M
	c = m.StepsLeft
	ip = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	eV = ip - 1
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eV
	if eV == 0 {
		goto cm
	}
cn:
	if eU != 0 {
		aQ = eU
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	aQ = 0
O:
	*(*int32)(unsafe.Add(a, uint32(f)+236)) = aQ
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < is {
		cR = aQ
		goto x
	}
	if aQ != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
cm:
	ci = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if ci != 0 {
		goto cp
	}
	cj = a6
cq:
	iq = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ci != 0 {
		goto cr
	}
	eW = 4
cs:
	ir = *(*int32)(unsafe.Add(a, uint32(iq+eW)))
	m.StepsLeft = c - 1
	m.T0[ir].(func(*base.Module, int32))(m, cj)
	a = m.M
	c = m.StepsLeft
	goto cn
cp:
	cj = ci
	goto cq
cr:
	eW = 12
	goto cs
co:
	it = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(it)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	ck = aQ
	goto cj
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7&2 != 0 {
		goto ct
	}
	eZ = iA
cu:
	if a7&17 != 0 {
		goto cv
	}
	e0 = eZ
cw:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a7 < 0 {
		goto cx
	}
	e1 = a7 >> 5
cy:
	iC = *(*int32)(unsafe.Add(a, uint32(eY)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	m.StepsLeft = c - 1
	iE = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, eY, e0, e1)
	a = m.M
	c = m.StepsLeft
	iF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if cl < 0 {
		goto cz
	}
	e2 = cl >> 5
cA:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iF + e2
	e3 = cl
	goto cl
ct:
	eZ = o
	goto cu
cv:
	e0 = 0
	goto cw
cx:
	e1 = iB
	goto cy
cz:
	e2 = iG
	goto cA
bV:
	fb = iO
	goto bW
bX:
	fd = iT
	goto bY
cf:
	fe = 1
	ff = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if base.B2i32(5 < uint32(ff))|base.B2i32(fe<<(uint(ff)%32)&38 == 0) != 0 {
		cP = fe
		goto M
	}
	cS = float64(0)
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iU {
		aT = cS
		goto e
	}
	a8 = Y
cB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if fg != 6 {
		goto cC
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if cq == 0 {
		goto cD
	}
	m.StepsLeft = c - 1
	iV = Fn899(m, cq, 25838104, 25879644, 0)
	a = m.M
	c = m.StepsLeft
	if iV != 0 {
		a8 = cq + 8
		goto cB
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	aT = cS
e:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+76))
	a9 = aV + 5
	fh = *(*int32)(unsafe.Add(a, uint32(bE+a9<<4)+12))
	if a9 < fh {
		goto cF
	}
	cr = a9
cG:
	fi = cr + 1
	fj = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if fj <= fi {
		bb = a9
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if fk&2 != 0 {
		goto cH
	}
	fl = iW
cI:
	iX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fm = base.I32_extend16_s(fk)
	if fm < 0 {
		goto cJ
	}
	fn = fm >> 5
cK:
	iY = *(*int32)(unsafe.Add(a, uint32(g)+88))
	fo = fi
	bF = a9
	cs = cr
cL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ct = bE + fo<<4
	iZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	switch iZ - 6 {
	case 0:
		bb = bF
		goto f
	default:
		bK = float64(-1.23456789e+08)
	case 6:
		goto cM
	case 7:
		goto cN
	}
P:
	fp = *(*int32)(unsafe.Add(a, uint32(bE+cs<<4+36)))
	if uint32(fn) <= uint32(fp) {
		goto Q
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(fl+fp<<1))))
	if i2 != 60 {
		goto Q
	}
	if base.F64_gt(aT, bK) != 0 {
		goto R
	}
	bb = bF
f:
	m.StepsLeft = c - 1
	Fn10541(m, f, bb, 0, i, j, e, d)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
cD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	aT = cS
	goto e
cO:
	jX = *(*float64)(unsafe.Add(a, uint32(a8)+8))
	aT = jX
	goto e
cP:
	j2 = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	aT = base.F64_convert_i64_s(j2)
	goto e
cC:
	switch fg - 1 {
	case 0:
		goto cO
	case 1, 4:
		goto cP
	default:
		goto cE
	}
cF:
	cr = fh
	goto cG
cH:
	fl = g + 14
	goto cI
cJ:
	fn = iX
	goto cK
cQ:
	bb = ba
	goto f
cN:
	i1 = int32(*(*int16)(unsafe.Add(a, uint32(ct)+10)))
	jY = *(*float64)(unsafe.Add(a, uint32(iY+i1<<3)))
	bK = jY
	goto P
cM:
	i0 = int32(*(*int16)(unsafe.Add(a, uint32(ct)+10)))
	bK = base.F64_convert_i32_s(i0)
	goto P
R:
	ba = cs + 3
	fq = *(*int32)(unsafe.Add(a, uint32(bE+ba<<4)+12))
	if ba < fq {
		goto cR
	}
	cu = ba
cS:
	fr = cu + 1
	if fr < fj {
		fo = fr
		bF = ba
		cs = cu
		goto cL
	}
	goto cQ
Q:
	if base.F64_ge(aT, bK) == 0 {
		bb = bF
		goto f
	}
	goto R
cR:
	cu = fq
	goto cS
ch:
	jq = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if jq != 3 {
		goto cT
	}
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fO != 0 {
		be = fO
		goto cU
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < js {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
t:
	be = Y + 28
cU:
	cy = 0
	jt = m.G0
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy < ju {
		cN = cy
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(jt-16)+12)) = 25905620
	jv = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	fP = base.I32_extend16_s(cz)
	if fP < 0 {
		goto cV
	}
	bf = fP >> 5
cW:
	fQ = 0
	if fQ < bf {
		goto cX
	}
	bG = fQ
cY:
	jw = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if cz&2 != 0 {
		goto cZ
	}
	cA = jw
c0:
	fR = cA + bf>>31&bf<<1
	jx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if cB&2 != 0 {
		goto c1
	}
	cC = jx
c2:
	jy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fS = base.I32_extend16_s(cB)
	if fS < 0 {
		goto c3
	}
	aI = fS >> 5
c4:
	fT = 1
	cD = cB & fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+76))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+80))
	cE = bD
	aG = cy
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = fU + cE<<4
	jA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if jA == 6 {
		cN = aG
		goto u
	}
	aR = cE + 1
	if cz&fT != 0 {
		bH = cD
		goto v
	}
	if cD != 0 {
		ab = aG
		goto b
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cF < aI {
		goto c6
	}
	fW = aI
c7:
	fX = 0
	if fX <= cF {
		goto c8
	}
	cG = fX
c9:
	fY = aI - cG
	if fV < fY {
		goto da
	}
	bh = fY
db:
	if cA == 0 {
		goto dc
	}
	cH = base.B2i32(bh == bG)
	if bh < bG {
		goto dd
	}
	cI = bG
de:
	if cI <= 0 {
		bH = cH
		goto v
	}
	fZ = cC + cG<<1
	if fZ == fR {
		bH = cH
		goto v
	}
	cJ = fR
	f0 = cI + 1
	cK = fZ
df:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	if jB != jC {
		goto S
	}
	f1 = 2
	f2 = 1
	f3 = f0 - f2
	if f2 < f3 {
		cJ = cJ + f1
		f0 = f3
		cK = cK + f1
		goto df
	}
	bH = cH
v:
	if bH == 0 {
		goto S
	}
	cO = aR
T:
	m.StepsLeft = c - 1
	Fn10541(m, f, cO, 0, i, j, e, d)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
cg:
	fs = 1
	ft = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if base.B2i32(5 < uint32(ft))|base.B2i32(fs<<(uint(ft)%32)&38 == 0) != 0 {
		cP = fs
		goto M
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	cv = i3 + bD<<4
	fu = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fu&-2 != 12 {
		bj = float64(0)
		goto U
	}
	if fu == 12 {
		goto dg
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(f)+200))
	i6 = int32(*(*int16)(unsafe.Add(a, uint32(cv)+10)))
	jZ = *(*float64)(unsafe.Add(a, uint32(i5+i6<<3)))
	bj = jZ
U:
	if a5 == 3 {
		goto dh
	}
	fv = 268
di:
	fw = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	fx = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fx
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	i7 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i7)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	i8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(i8)
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 304
	if base.F64_eq(bj, float64(0)) != 0 {
		goto dj
	}
	cT = float64(0)
	i9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < i9 {
		bk = cT
		goto g
	}
	bc = Y
dk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	if fy != 6 {
		goto dl
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if cw == 0 {
		goto dm
	}
	m.StepsLeft = c - 1
	ja = Fn899(m, cw, 25838104, 25879644, 0)
	a = m.M
	c = m.StepsLeft
	if ja != 0 {
		bc = cw + 8
		goto dk
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	bk = cT
g:
	fz = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fz
	fA = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fA
	fB = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+400)) = uint16(fB)
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fB
	*(*float64)(unsafe.Add(a, uint32(b)+376)) = base.F64_sub(bk, bj)
	fC = b + 368
	m.StepsLeft = c - 1
	Fn9333(m, n, fC)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fA
	m.StepsLeft = c - 1
	Fn9332(m, fC)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fz
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if jb&4 == 0 {
		goto h
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+412))
	fD = jc - 4
	jd = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = jd - 1
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	if fE != 0 {
		goto h
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+412))
	fF = je - 4
	if fF == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, fF)
	a = m.M
	c = m.StepsLeft
h:
	cU = float64(0)
	jf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jf {
		bl = cU
		goto i
	}
	bd = Y
do:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	if fG != 6 {
		goto dp
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if cx == 0 {
		goto dq
	}
	m.StepsLeft = c - 1
	jg = Fn899(m, cx, 25838104, 25879644, 0)
	a = m.M
	c = m.StepsLeft
	if jg != 0 {
		bd = cx + 8
		goto do
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	bl = cU
i:
	fH = b + 16
	m.StepsLeft = c - 1
	jh = Fn10287(m, g, bD, f+fv, fH, bl, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn10541(m, f, jh, fH, i, j, e, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25837860
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ji&4 == 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fI = jj - 4
	jk = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = jk - 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fJ != 0 {
		goto w
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fK = jl - 4
	if fK == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, fK)
	a = m.M
	c = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25837860
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if jm&4 == 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fL = jn - 4
	jo = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = jo - 1
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	if fM != 0 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fN = jp - 4
	if fN == 25542640 {
		B = f
		C = h
		D = i
		E = j
		F = e
		G = d
		A = b
		H = g
		I = k
		J = l
		K = n
		L = o
		N = p
		O = q
		P = r
		Q = s
		R = t
		S = u
		T = v
		U = w
		V = x
		W = y
		X = z
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, fN)
	a = m.M
	c = m.StepsLeft
	B = f
	C = h
	D = i
	E = j
	F = e
	G = d
	A = b
	H = g
	I = k
	J = l
	K = n
	L = o
	N = p
	O = q
	P = r
	Q = s
	R = t
	S = u
	T = v
	U = w
	V = x
	W = y
	X = z
	goto a
dg:
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(cv)+10)))
	bj = base.F64_convert_i32_s(i4)
	goto U
dh:
	fv = 252
	goto di
dj:
	m.StepsLeft = c - 1
	Fn9333(m, n, Y)
	a = m.M
	c = m.StepsLeft
	goto h
dm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	bk = cT
	goto g
ds:
	j0 = *(*float64)(unsafe.Add(a, uint32(bc)+8))
	bk = j0
	goto g
dt:
	j3 = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	bk = base.F64_convert_i64_s(j3)
	goto g
dl:
	switch fy - 1 {
	case 0:
		goto ds
	case 1, 4:
		goto dt
	default:
		goto dn
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	bl = cU
	goto i
du:
	j1 = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	bl = j1
	goto i
dv:
	j4 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	bl = base.F64_convert_i64_s(j4)
	goto i
dp:
	switch fG - 1 {
	case 0:
		goto du
	case 1, 4:
		goto dv
	default:
		goto dr
	}
cT:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jr {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto t
u:
	cO = cN
	goto T
cV:
	bf = jv
	goto cW
cX:
	bG = bf
	goto cY
cZ:
	cA = be + 6
	goto c0
c1:
	cC = g + 14
	goto c2
c3:
	aI = jy
	goto c4
dw:
	cN = ab
	goto u
b:
	f9 = *(*int32)(unsafe.Add(a, uint32(fU+aR<<4)+12))
	if aR < f9 {
		goto dx
	}
	ga = aR
dy:
	gb = ga + 1
	if gb < jz {
		cE = gb
		aG = ab
		goto c5
	}
	goto dw
V:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+8)))
	cL = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cL < aI {
		goto dz
	}
	f5 = aI
dA:
	f6 = 0
	if f6 <= cL {
		goto dB
	}
	cM = f6
dC:
	f7 = aI - cM
	if f4 < f7 {
		goto dD
	}
	aJ = f7
dE:
	if aJ <= 0 {
		goto d
	}
	aS = cC + cM<<1
	if aS == 25905620 {
		goto d
	}
	bi = 0
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if jD != 111 {
		ab = bi
		goto b
	}
	if uint32(aJ) < 2 {
		goto d
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+2)))
	if jE != 116 {
		ab = bi
		goto b
	}
	if aJ == 2 {
		goto d
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+4)))
	if jF != 104 {
		ab = bi
		goto b
	}
	if uint32(aJ) < 4 {
		goto d
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if jG != 101 {
		ab = bi
		goto b
	}
	if aJ == 4 {
		goto d
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+8)))
	if jH != 114 {
		ab = bi
		goto b
	}
d:
	if aJ == 5 {
		goto dF
	}
	f8 = 0
dG:
	ab = f8
	goto b
dH:
	if aG != 0 {
		ab = aG
		goto b
	}
	goto V
S:
	if aG != 0 {
		ab = aG
		goto b
	}
	if cD == 0 {
		goto V
	}
	ab = aG
	goto b
c6:
	fW = cF
	goto c7
c8:
	cG = fW
	goto c9
da:
	bh = fV
	goto db
dc:
	if bh != 0 {
		goto dH
	}
	cO = aR
	goto T
dd:
	cI = bh
	goto de
dz:
	f5 = cL
	goto dA
dB:
	cM = f5
	goto dC
dD:
	aJ = f4
	goto dE
dF:
	f8 = aR
	goto dG
dx:
	ga = f9
	goto dy
aI:
	cQ = dB
	goto aJ
}
func Fn10541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var co, c, cp, cq, cr, aA, aB, cs, ct, aC, S, x, T, d, y, aD int32
	var q, aE, z, h, aF, cu, aG, aH, cv, aI, A, aJ, aK, U, V, aL int32
	var aM, aN, aO, cw, cx, cy, W, f, cz, aP, aQ, aR, aS, aT, aU, cA int32
	var aV, r, aW, cB, aX, cC, cD, aY, cE, aZ, X, Y, cF, a0, cG, i int32
	var cH, cI, Z, cJ, cK, cL, l, cM, aa, n, cN, a1, a2, a3, cO, cP int32
	var cQ, cR, cS, a4, a5, cT, a6, B, a7, a8, ab, ac, a9, ba, bb, bc int32
	var cU, cV, ad, bd, ae, be, cW, cX, C, af, cY, D, bf, e, bg, E int32
	var bh, cZ, s, c0, j, t, bi, bj, bk, F, g, ag, bl, c1, u, bm int32
	var bn, bo, ah, bp, G, bq, c2, br, bs, H, k, bt, c3, bu, c4, bv int32
	var bw, ai, aj, bx, by, bz, bA, c5, bB, bC, bD, ak, al, bE, bF, bG int32
	var bH, c6, bI, bJ, c7, c8, bK, bL, c9, bM, I, bN, bO, am, an, bP int32
	var bQ, bR, bS, da, db, bT, ao, dc, ap, J, K, dd, bU, de, bV, bW int32
	var bX, bY, bZ, b0, L, df, dg, o, b1, b2, dh, b3, di, b4, b5, N int32
	var b6, aq, dj, O, P, dk, dl, v, ar, b7, as, b8, at, Q, dm, dn int32
	var w, au, b9, av, ca, do, dp, dq, aw, cb, cc, cd, ax, dr, ds, R int32
	var dt, du, dv, ce, dw, cf, dx, cg, dy, dz, dA, ch, ci, dB, dC, dD int32
	var dE, dF, ay, cj, ck, dG, cl, dH, cm, dI, cn int32
	var az, p int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cw, cA, cO, cU, c4, c5, c6, da, dk, dm, dt, dD
	co = m.G0
	c = co - 496
	m.G0 = c
	cp = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cp {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if cq != 1 {
		goto n
	}
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+364)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 25837860
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aB = aA + l1<<4
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+8)))
	aC = 126
	S = l0 + aC
	x = l0 + 120
	T = l1
	d = cs + ct
	y = aA
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	q = T + aD
	aE = q << 4
	z = y + aE
	h = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	switch aF - aD {
	case 0:
		goto o
	case 1, 3:
		goto p
	default:
		bI = q
		bJ = d
	case 4:
		goto q
	}
r:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	T = bI
	d = bJ
	y = c7
	goto h
a:
	m.G0 = c + 496
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn10538(m, l0, l1, l2, l3, l4, l5, 0, l6)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 25837860
	if ck&4 == 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cl = dG - 4
	dH = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = dH - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cn = dI - 4
	if cn == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	ch = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ap&17 != 0 {
		goto s
	}
	ci = ao
t:
	dB = *(*int32)(unsafe.Add(a, uint32(ch)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+20))
	m.StepsLeft = b - 1
	dD = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, ch, ci, J)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+368))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(c)+364)))
	if ay < 0 {
		goto u
	}
	cj = ay >> 5
v:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = dE + cj
	ck = ay
	goto i
w:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if d != h {
		goto y
	}
z:
	db = *(*int32)(unsafe.Add(a, uint32(c)+376))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+364)))
	if bT&2 != 0 {
		goto A
	}
	ao = db
B:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+368))
	ap = base.I32_extend16_s(bT)
	if ap < 0 {
		goto C
	}
	J = ap >> 5
D:
	if J <= 0 {
		goto c
	}
	K = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(ao+K))))
	if dd != 123 {
		goto F
	}
	if K < 0 {
		goto c
	}
	de = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+300)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 25837860
	m.StepsLeft = b - 1
	bV = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25543456
	if bV != 0 {
		goto G
	}
	bX = bW
H:
	m.StepsLeft = b - 1
	Fn8478(m, c+20, bV+bX+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bY = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25543456
	if bY != 0 {
		goto I
	}
	b0 = bZ
J:
	m.StepsLeft = b - 1
	Fn8478(m, c+56, bY+b0+4)
	a = m.M
	b = m.StepsLeft
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25904796
	m.StepsLeft = b - 1
	Fn8478(m, c+92, l0+80)
	a = m.M
	b = m.StepsLeft
	az = 0
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = az
	df = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 25897936
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+219)) = L
	dg = *(*int32)(unsafe.Add(a, uint32(l6)))
	if L < dg {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, 524)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto K
	}
	base.MemoryFill(m, o+8, int32(0), int32(516))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 32
	b1 = o + 12
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+237)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4294967296
	b2 = 25905152
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = b2
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	b3 = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = b3
	switch dh {
	case 0:
		N = 8637602
		goto d
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto x
q:
	if d != h {
		goto N
	}
	ad = y
O:
	bd = *(*int32)(unsafe.Add(a, uint32(ad+aE)+12))
	if q < bd {
		goto P
	}
	ae = q
Q:
	be = ad + ae<<4
	cW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(be)+8)))
	C = cW + cX
	af = c + 360
	cY = m.G0
	D = cY - 16
	m.G0 = D
	bf = h
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = bf
	bg = -1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	bh = E >> 5
	if e < 0 {
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if E < 0 {
		goto U
	}
	j = bh
V:
	if e < j {
		goto W
	}
	t = j
X:
	if t < j {
		goto Y
	}
	bi = j
Z:
	bj = 0
	if bj <= t {
		goto aa
	}
	bk = bj
ab:
	F = j - t
	g = j
	ag = bk
ac:
	bl = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if E&2 != 0 {
		goto ad
	}
	u = c1
ae:
	bm = g - ag
	if F < bm {
		goto af
	}
	bn = bm
ag:
	bo = 0
	if bo <= F {
		goto ah
	}
	ah = bo
ai:
	if ah <= 0 {
		H = bl
		goto k
	}
	bp = 1
	G = u + ag<<(uint(bp)%32)
	bq = ah << (uint(bp) % 32)
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if c2 == 39 {
		goto ak
	}
	br = 2
	bs = bq - br
	if bs != 0 {
		G = G + br
		bq = bs
		goto aj
	}
	H = bl
k:
	if H != 0 {
		goto al
	}
	k = -1
am:
	bt = 0
	if base.B2i32(k < bt)|base.B2i32(C <= k) == bt {
		goto an
	}
	if e != C {
		goto ao
	}
ap:
	m.G0 = D + 16
	bI = ae
	bJ = C
	goto r
p:
	if d != h {
		goto aq
	}
ar:
	if aF != 4 {
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if cx != 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if aV == 0 {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cI {
		l = c + 360
		goto l
	}
	Z = aV
au:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25872676
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Z, l2+8, c+360, c+12, l6)
	a = m.M
	b = m.StepsLeft
	l = cL
l:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if aa < 0 {
		goto av
	}
	n = aa >> 5
aw:
	if n == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aa&2 != 0 {
		goto ax
	}
	a1 = cN
ay:
	a2 = 0
	if a2 < n {
		goto az
	}
	a3 = a2
aA:
	m.StepsLeft = b - 1
	cO = Fn8749(m, c+360, a1, n>>31&n, a3)
	a = m.M
	b = m.StepsLeft
b:
	cP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	T = q
	d = cP + cQ
	y = cR
	goto h
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if aG&2 != 0 {
		goto aB
	}
	aH = cu
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aI = base.I32_extend16_s(aG)
	if aI < 0 {
		goto aD
	}
	A = aI >> 5
aE:
	if d < A {
		goto aF
	}
	aJ = A
aG:
	aK = 0
	if aK <= d {
		goto aH
	}
	U = aK
aI:
	V = h - d
	aL = A - U
	if V < aL {
		goto aJ
	}
	aM = aL
aK:
	aN = 0
	if aN <= V {
		goto aL
	}
	aO = aN
aM:
	m.StepsLeft = b - 1
	cw = Fn8749(m, c+360, aH, U, aO)
	a = m.M
	b = m.StepsLeft
	goto ar
aB:
	aH = S
	goto aC
aD:
	A = cv
	goto aE
aF:
	aJ = d
	goto aG
aH:
	U = aJ
	goto aI
aJ:
	aM = V
	goto aK
aL:
	aO = aM
	goto aM
as:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l2)+124)))
	if W < 0 {
		goto aN
	}
	f = W >> 5
aO:
	if f == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if W&2 != 0 {
		goto aP
	}
	aP = cz
aQ:
	aQ = f >> 31 & f
	aR = f - aQ
	if f < aR {
		goto aR
	}
	aS = aR
aS:
	aT = 0
	if aT <= f {
		goto aT
	}
	aU = aT
aU:
	m.StepsLeft = b - 1
	cA = Fn8749(m, c+360, aP, aQ, aU)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	f = cy
	goto aO
aP:
	aP = l2 + aC
	goto aQ
aR:
	aS = f
	goto aS
aT:
	aU = aS
	goto aU
at:
	m.StepsLeft = b - 1
	r = Fn11024(m, l0+76, l6, 25895896)
	a = m.M
	b = m.StepsLeft
	aW = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aW < cB {
		i = aW
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	m.StepsLeft = b - 1
	aY = m.T0[cD].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aZ = cE - 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	if aZ == 0 {
		goto aV
	}
aW:
	if aY != 0 {
		i = aY
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	i = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = i
	cH = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cH {
		goto w
	}
	if i != 0 {
		Z = i
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	l = c + 360
	goto l
aV:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if X != 0 {
		goto aX
	}
	Y = r
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X != 0 {
		goto aZ
	}
	a0 = 4
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(cF+a0)))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	Y = X
	goto aY
aZ:
	a0 = 12
	goto a0
av:
	n = cM
	goto aw
ax:
	a1 = l + 6
	goto ay
az:
	a3 = n
	goto aA
N:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if a4&2 != 0 {
		goto a1
	}
	a5 = cS
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a6 = base.I32_extend16_s(a4)
	if a6 < 0 {
		goto a3
	}
	B = a6 >> 5
a4:
	if d < B {
		goto a5
	}
	a7 = B
a6:
	a8 = 0
	if a8 <= d {
		goto a7
	}
	ab = a8
a8:
	ac = h - d
	a9 = B - ab
	if ac < a9 {
		goto a9
	}
	ba = a9
ba:
	bb = 0
	if bb <= ac {
		goto bb
	}
	bc = bb
bc:
	m.StepsLeft = b - 1
	cU = Fn8749(m, c+360, a5, ab, bc)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ad = cV
	goto O
a1:
	a5 = S
	goto a2
a3:
	B = cT
	goto a4
a5:
	a7 = d
	goto a6
a7:
	ab = a7
	goto a8
a9:
	ba = ac
	goto ba
bb:
	bc = ba
	goto bc
P:
	ae = bd
	goto Q
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if E < 0 {
		goto bd
	}
	s = bh
be:
	F = s
	g = s
	ag = s >> 31 & s
	goto ac
bd:
	s = cZ
	goto be
U:
	j = c0
	goto V
W:
	t = e
	goto X
Y:
	bi = t
	goto Z
aa:
	bk = bi
	goto ab
ad:
	u = l0 + 126
	goto ae
af:
	bn = F
	goto ag
ah:
	ah = bn
	goto ai
ak:
	H = G
	goto k
al:
	k = (H - u) >> 1
	goto am
an:
	if k == bg {
		goto bf
	}
	if e != k {
		goto bg
	}
bh:
	bB = k + 1
	e = bB
	bg = bB
	goto S
bf:
	c3 = 39
	*(*uint16)(unsafe.Add(a, uint32(D)+14)) = uint16(c3)
	bu = 1
	m.StepsLeft = b - 1
	c4 = Fn8749(m, af, D+14, 0, bu)
	a = m.M
	b = m.StepsLeft
	bf = e + bu
	goto R
bg:
	if e < g {
		goto bi
	}
	bv = g
bj:
	bw = 0
	if bw <= e {
		goto bk
	}
	ai = bw
bl:
	aj = k - e
	bx = g - ai
	if aj < bx {
		goto bm
	}
	by = bx
bn:
	bz = 0
	if bz <= aj {
		goto bo
	}
	bA = bz
bp:
	m.StepsLeft = b - 1
	c5 = Fn8749(m, af, u, ai, bA)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	bv = e
	goto bj
bk:
	ai = bv
	goto bl
bm:
	by = aj
	goto bn
bo:
	bA = by
	goto bp
ao:
	if e < g {
		goto bq
	}
	bC = g
br:
	bD = 0
	if bD <= e {
		goto bs
	}
	ak = bD
bt:
	al = C - e
	bE = g - ak
	if al < bE {
		goto bu
	}
	bF = bE
bv:
	bG = 0
	if bG <= al {
		goto bw
	}
	bH = bG
bx:
	m.StepsLeft = b - 1
	c6 = Fn8749(m, af, u, ak, bH)
	a = m.M
	b = m.StepsLeft
	goto ap
bq:
	bC = e
	goto br
bs:
	ak = bC
	goto bt
bu:
	bF = al
	goto bv
bw:
	bH = bF
	goto bx
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if bK&2 != 0 {
		goto by
	}
	bL = c8
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bM = base.I32_extend16_s(bK)
	if bM < 0 {
		goto bA
	}
	I = bM >> 5
bB:
	if d < I {
		goto bC
	}
	bN = I
bD:
	bO = 0
	if bO <= d {
		goto bE
	}
	am = bO
bF:
	an = h - d
	bP = I - am
	if an < bP {
		goto bG
	}
	bQ = bP
bH:
	bR = 0
	if bR <= an {
		goto bI
	}
	bS = bR
bJ:
	m.StepsLeft = b - 1
	da = Fn8749(m, c+360, bL, am, bS)
	a = m.M
	b = m.StepsLeft
	goto z
by:
	bL = S
	goto bz
bA:
	I = c9
	goto bB
bC:
	bN = d
	goto bD
bE:
	am = bN
	goto bF
bG:
	bQ = an
	goto bH
bI:
	bS = bQ
	goto bJ
A:
	ao = c + 366
	goto B
C:
	J = dc
	goto D
F:
	bU = K + 2
	if J<<1 != bU {
		K = bU
		goto E
	}
	goto c
G:
	bX = 648
	goto H
I:
	b0 = 648
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	goto j
d:
	b6 = 12
	aq = 0
	dj = m.G0
	O = dj - 48
	m.G0 = O
	m.StepsLeft = b - 1
	P = Fn8485(m, O+b6, N, aq, aq, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dk = Fn8486(m, c+16, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = 25543456
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dl != 2 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if v == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b7 = 0
	if base.B2i32(ar == b7)|base.B2i32(ar == 25542640) == b7 {
		goto bK
	}
bL:
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = 0
	if base.B2i32(as == b8)|base.B2i32(as == 25542640) == b8 {
		goto bM
	}
bN:
	if v == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
e:
	at = 0
	m.StepsLeft = b - 1
	Q = Fn8485(m, O+12, N, at, at, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn8486(m, c+52, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25543456
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if dn != 2 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if w == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = 0
	if base.B2i32(au == b9)|base.B2i32(au == 25542640) == b9 {
		goto bO
	}
bP:
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = 0
	if base.B2i32(av == ca)|base.B2i32(av == 25542640) == ca {
		goto bQ
	}
bR:
	if w == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = O + 48
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+40))
	m.StepsLeft = b - 1
	m.T0[dp].(func(*base.Module, int32, int32, int32))(m, c+b6, c+296, l6)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dq != 1 {
		goto bS
	}
bT:
	ax = c + 12
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+44))
	m.StepsLeft = b - 1
	m.T0[ds].(func(*base.Module, int32, int32, int32, int32))(m, ax, c+360, c+424, l6)
	a = m.M
	b = m.StepsLeft
	R = 0
	m.StepsLeft = b - 1
	Fn10538(m, ax, R, R, l3, l4, l5, R, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dt = Fn10516(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 25837860
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+300)))
	if du&4 == R {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ce = dv - 4
	dw = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = dw - 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if cf != 0 {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+312))
	cg = dx - 4
	if cg == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
g:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+364)))
	ck = dy
	goto i
M:
	di = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b4 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if b4 != 0 {
		goto bU
	}
	b5 = 8637602
bV:
	N = b5
	goto d
L:
	N = c + 107
	goto d
bU:
	b5 = b4
	goto bV
bK:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+219)) = aw
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+136)))
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cc
	if cb&cc != 0 {
		goto bW
	}
	cd = cb & 30
bX:
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(cd)
	goto bT
bW:
	cd = 2
	goto bX
s:
	ci = 0
	goto t
u:
	cj = dF
	goto v
}
