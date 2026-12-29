//go:build !arm64 && !amd64

package p29

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p28"
	"sync/atomic"
	"unsafe"
)

func Fn77(m *base.Module) int32 {
	return 0
}
func Fn105(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dQ, nO, p, a6, gh, nP, ck, gi, nQ, cl, nR, gj, nS, c, nT, nU int32
	var gk, gl, nV, nW, nX, gm, aL, gn, dR, y, dS, z, A, aM, gp, nY int32
	var nZ, n0, gq, n1, gr, n2, cm, n3, gs, n4, n5, n6, gt, n7, gu, gv int32
	var n8, bG, cn, dT, n9, oa, ob, a7, L, aN, gw, gx, gy, gz, co, bH int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, cp, gJ, gK, cq, gL, dU, oc int32
	var gM, dV, cr, gN, gO, gP, od, gQ, gR, cs, gS, gT, gU, dW, dX, oe int32
	var of, og, oh, oi, oj, dY, a8, dZ, g, ok, ol, bI, gV, om, on, bJ int32
	var d0, d1, oo, a9, N, aO, gW, gX, gY, gZ, ct, bK, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, cu, g9, ha, cv, hb, d2, op, hc, d3, cw, hd int32
	var he, hf, oq, hg, bL, cx, d4, or, ba, O, aP, hh, hi, hj, hk, cy int32
	var bM, hl, hm, hn, ho, hp, hq, hr, hs, ht, cz, hu, hv, cA, hw, d5 int32
	var os, hx, d6, cB, hy, hz, hA, ot, hB, G, d7, d8, d9, av, hC, bb int32
	var bc, cC, ou, ov, bd, P, aQ, hD, hE, hF, hG, cD, bN, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, cE, hQ, hR, cF, hS, ea, ow, hT, eb, cG int32
	var hU, hV, hW, ox, hX, oy, oz, oA, bO, cH, ec, cI, be, Q, aR, hY int32
	var hZ, h0, h1, cJ, bP, h2, h3, h4, h5, h6, h7, h8, h9, ia, cK, ib int32
	var ic, cL, id, ed, oB, ie, ee, cM, ig, ih, ii, oC, ij, bQ, cN, ef int32
	var bf, R, aS, ik, il, im, in, cO, bR, io, ip, iq, ir, is, it, iu int32
	var iv, iw, cP, ix, iy, cQ, iz, eg, oD, iA, eh, cR, iB, iC, iD, oE int32
	var iE, iF, oF, oG, oH, aw, oI, C, ab, iG, ei, bS, D, iH, bg, iI int32
	var oJ, oK, iJ, ej, ek, el, iK, oL, oM, oN, oO, oP, oQ, oR, em, iL int32
	var oS, al, oT, iM, iN, bT, oU, en, aT, eo, oV, oW, iO, iP, oX, oY int32
	var oZ, o0, o1, o2, ep, bU, o3, I, eq, cS, iQ, iR, o4, cT, bV, ax int32
	var iS, iT, er, iU, o5, o6, o7, iV, o8, iW, o9, ay, pa, pb, pc, pd int32
	var iX, iY, pe, iZ, i0, es, pf, pg, ph, i1, i2, et, pi, pj, eu, ev int32
	var cU, bW, pk, J, ew, cV, i3, i4, pl, cW, bX, az, i5, i6, ex, i7 int32
	var pm, pn, po, i8, pp, i9, pq, aA, pr, ps, pt, pu, ja, jb, pv, jc int32
	var jd, ey, pw, px, py, je, jf, ez, pz, pA, eA, eB, ac, pB, S, aU int32
	var bY, jg, jh, ji, jj, cX, bZ, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, cY, ju, jv, cZ, jw, eC, pC, jx, eD, c0, jy, jz, jA, pD, jB int32
	var c1, aB, pE, pF, pG, c2, eE, bh, T, aV, jC, jD, jE, jF, c3, b0 int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, c4, jP, jQ, c5, jR, eF, pH int32
	var jS, eG, c6, jT, jU, jV, pI, jW, jX, jY, jZ, pJ, pK, pL, pM, b1 int32
	var pN, pO, pP, pQ, pR, j0, eH, j1, pS, pT, pU, pV, pW, pX, pY, j2 int32
	var pZ, j3, p0, p1, j4, p2, p3, p4, p5, p6, j5, j6, p7, j7, p8, eI int32
	var eJ, j8, j9, bi, eK, p9, qa, eL, c7, ka, qb, c8, kb, c9, kc, da int32
	var eM, kd, qc, qd, eN, qe, qf, qg, qh, qi, ke, qj, qk, ql, qm, eO int32
	var qn, kf, kg, d, h, q, j, B, k, l, n, o, qo, kh, aW, eP int32
	var qp, db, eQ, qq, qr, qs, bj, U, aX, ki, kj, kk, kl, dc, b2, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, dd, kv, kw, de, kx, eR, qt, ky int32
	var eS, df, kz, kA, kB, qu, kC, kD, eT, kE, qv, qw, kF, dg, aY, kG int32
	var kH, qx, qy, eU, qz, kI, qA, qB, qC, qD, qE, qF, qG, qH, kJ, kK int32
	var b3, qI, qJ, ad, qK, b4, kL, eV, kM, dh, kN, kO, kP, kQ, eW, kR int32
	var kS, kT, qL, kU, kV, kW, kX, kY, eX, eY, eZ, kZ, qM, k0, k1, k2 int32
	var e0, e1, k3, qN, qO, k4, k5, qP, qQ, di, qR, qS, qT, b5, qU, e2 int32
	var qV, k6, qW, k7, k8, dj, b6, qX, qY, b7, k9, qZ, dk, la, q0, lb int32
	var lc, e3, q1, ld, e4, q2, q3, Z, e5, q4, e6, q5, dl, le, q6, q7 int32
	var q8, lf, lg, q9, lh, e7, ra, e8, rb, rc, rd, re, aZ, e9, rf, li int32
	var lj, rg, rh, lk, ri, bk, ll, rj, rk, rl, lm, rm, rn, ro, rp, rq int32
	var b8, dm, H, ln, b9, rr, rs, lo, fa, lp, fb, lq, lr, rt, ru, rv int32
	var rw, rx, ls, fc, lt, ry, rz, rA, rB, am, ca, rC, i, rD, rE, rF int32
	var fd, rG, fe, lu, rH, rI, ff, rJ, rK, lv, bl, fg, lw, lx, fh, rL int32
	var bm, bn, rM, a0, dn, rN, ly, fi, lz, rO, lA, lB, rP, lC, fj, lD int32
	var rQ, lE, lF, fk, do, lG, fl, lH, fm, rR, cb, dp, lI, rS, rT, rU int32
	var rV, rW, rX, rY, dq, K, rZ, r0, r1, r2, lJ, aC, V, cc, a1, r3 int32
	var a2, lK, lL, dr, fn, r4, r5, lM, fo, r6, lN, fp, fq, lO, lP, lQ int32
	var r7, ds, r8, dt, r9, sa, sb, sc, fr, sd, lR, se, fs, du, ft, sf int32
	var sg, lS, lT, fu, lU, lV, lW, fv, fw, sh, fx, E, dv, a3, lX, fy int32
	var bo, lY, si, sj, lZ, fz, fA, fB, l3, sk, sl, sm, sn, so, aa, sp int32
	var sq, cd, ae, dw, sr, ss, l4, st, l5, F, fC, l6, fD, bp, l7, su int32
	var sv, l8, fE, fF, fG, l9, sw, sx, sy, sz, sA, sB, sC, sD, aD, sE int32
	var sF, dx, ma, mb, mc, md, me, mf, mg, mh, mi, mj, sG, sH, mk, fH int32
	var ml, mm, mn, mo, mp, fI, fJ, fK, fL, fM, sI, mq, mr, sJ, sK, an int32
	var sL, e, dy, sM, W, ms, sN, mt, sO, mu, mv, aE, sP, mw, mx, sQ int32
	var sR, my, sS, sT, dz, mz, ce, dA, sU, fN, sV, sW, sX, sY, sZ, s0 int32
	var s1, s2, s3, s4, w, mA, cf, s5, s6, mB, fO, mC, fP, mD, mE, s7 int32
	var s8, s9, ta, tb, tc, mF, td, te, ao, mG, tf, tg, th, ti, tj, fQ int32
	var mH, tk, tl, tm, fR, tn, to, tp, aF, fS, tq, tr, ts, tt, tu, tv int32
	var tw, tx, ty, dB, tz, tA, tB, tC, mI, ap, tD, tE, tF, tG, tH, mJ int32
	var tI, tJ, tK, dC, mK, cg, dD, tL, fT, tM, tN, tO, tP, tQ, tR, tS int32
	var tT, tU, tV, x, mL, tW, tX, tY, fU, mM, mN, tZ, t0, t1, t2, t3 int32
	var t4, mO, t5, t6, aq, mP, t7, t8, t9, ua, ub, fV, mQ, uc, ud, ue int32
	var fW, uf, ug, uh, aG, fX, ui, uj, uk, mR, ul, um, ar, un, uo, up int32
	var uq, mS, mT, ur, us, ut, uu, aH, bq, br, bs, bt, bu, bv, bw, bx int32
	var uv, uw, X, as, at, au, af, ag, ah, ai, aj, ux, uy, mU, uz, uA int32
	var uB, uC, ak, by, bz, bA, bB, uD, uE, uF, uG, Y, fY, dE, dF, dG int32
	var dH, fZ, uH, mV, mW, uI, mX, uJ, uK, uL, uM, uN, uO, uP, uQ, uR int32
	var uS, uT, uU, uV, uW, uX, uY, uZ, u0, f, r, s, t, u, v, mY int32
	var ch, f0, mZ, m0, ci, m1, u1, u2, m2, dI, m3, m4, u3, m5, f1, m6 int32
	var m7, u4, u5, m8, bC, u6, dJ, u7, u8, f2, m9, u9, bD, aI, dK, na int32
	var f3, va, vb, vc, vd, ve, vf, vg, vh, vi, nb, f4, nc, cj, vj, vk int32
	var nd, vl, f5, vm, vn, ne, f6, f7, f8, vo, nf, ng, dL, vp, dM, vq int32
	var nh, vr, dN, vs int32
	var ni, nj, nk, nl, nm, f9, nn, no, dO, ga, vt, np, vu, nq, vv, nr int64
	var ns, vw, nt, vx, nu, vy, vz, vA, vB, vC, nv, vD, vE, vF, vG, vH int64
	var vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, nw, vT, vU, aJ, bE int64
	var aK, bF, nx, ny, nz, vV, nA, dP, gb, nB, nC, nD, nE, gc, gd, nF int64
	var ge, nG, nH, nI, gf, vW, nJ, nK, nL, nM, nN, gg, vX int64
	var a4, a5 float64
	_, _, _, _, _, _, _, _, _, _, _, _ = pa, pb, pc, pr, ps, pt, qR, te, tn, t6, uf, vo
	dQ = 0
	nO = m.G0
	p = nO - 16
	m.G0 = p
	a6 = base.I32_wrap_i64(l1)
	if a6 == dQ {
		goto aQ
	}
	m.StepsLeft = b - 1
	gh = Fn1044(m, 25936996)
	a = m.M
	b = m.StepsLeft
	if gh != 0 {
		goto aR
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	nQ = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+14)) = uint16(nQ)
	if gi == 5 {
		goto aS
	}
	cl = gi
aT:
	if cl == 1 {
		goto aU
	}
aV:
	gj = p + 14
	nS = m.G0
	c = nS - 752
	m.G0 = c
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+28)))
	if nT&7 != 0 {
		goto aW
	}
	ni = 0
	*(*int64)(unsafe.Add(a, uint32(c)+684)) = ni
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = ni
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = a6
	nU = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if nU != 0 {
		goto aX
	}
aY:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(gj))))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 500
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = cl
	gm = 8
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = gm
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 25489128
	gn = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = gm
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = aL
	dR = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = dR
	*(*uint16)(unsafe.Add(a, uint32(c)+288)) = uint16(nX)
	y = c + 336
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = y
	dS = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = nW
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = c + 428
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = c + 300
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c + 676
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = dS
	z = c + 536
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = c + 404
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = aL
	*(*uint8)(unsafe.Add(a, uint32(c)+620)) = uint8(aL)
	A = c + 612
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	nY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	if gp == nY {
		goto aZ
	}
	gq = gp
a0:
	n1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	gr = n1 + gq<<3
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(gr))) = 669
	n2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0]))) = n2 + 1
a1:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = cm
	*(*uint8)(unsafe.Add(a, uint32(c)+648)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = cm
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(cm)
	if cl == 2 {
		goto a2
	}
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+420))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if gs == n4 {
		goto a4
	}
	gt = gs
a5:
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	gu = n7 + gt<<3
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(gu)+4)) = uint8(gv)
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = n8 + gv
a6:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cn = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if uint32(cn) <= uint32(dT) {
		goto a7
	}
g:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nh = 0
	vr = m.G0
	dN = vr - 16
	m.G0 = dN
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = nh
	*(*int32)(unsafe.Add(a, uint32(dN))) = nh
	m.StepsLeft = b - 1
	vs = Fn10873(m, 8584077, dN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = vs
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
x:
	vp = m.G0
	dM = vp - 16
	m.G0 = dM
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(dM))) = aZ
	m.StepsLeft = b - 1
	vq = Fn10873(m, 8584077, dM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = vq
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = ng + 16
	m.StepsLeft = b
	return nf
aQ:
	nf = 0
	ng = p
	goto ab
aR:
	nP = m.G0
	ck = nP - 16
	m.G0 = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(ck))) = gh
	m.StepsLeft = b - 1
	Fn624(m, 8627643, ck)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	cl = 2
	goto aT
aU:
	nR = 257
	*(*uint16)(unsafe.Add(a, uint32(p)+14)) = uint16(nR)
	goto aV
a8:
	m.StepsLeft = b - 1
	vo = Fn1046(m, 25936996)
	a = m.M
	b = m.StepsLeft
	nf = f7
	ng = f8
	goto ab
y:
	goto J
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619816
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = f6 + 752
	goto a8
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 8529718
	m.StepsLeft = b - 1
	Fn11038(m, l0, 472, c+272, 1)
	a = m.M
	b = m.StepsLeft
	f6 = c
	f7 = dQ
	f8 = p
	goto L
aX:
	gk = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = gl
	nV = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = gl + nV
	goto aY
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = 0
	goto a1
aZ:
	m.StepsLeft = b - 1
	nZ = Fn11146(m, aM+5184, 8)
	a = m.M
	b = m.StepsLeft
	if nZ == 0 {
		goto a9
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	gq = n0
	goto a0
a:
	mY = *(*int32)(unsafe.Add(a, uint32(f)+612))
	if mY == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(mY)+112))
	f0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[0])))
	if f0 == 0 {
		goto M
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	m0 = f0 << 3
	ci = mZ
	m1 = m0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if u1 != 669 {
		goto ac
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if u2 != t {
		goto ac
	}
	m2 = ci + 8
	if uint32(m2) < uint32(mZ+m0) {
		goto bb
	}
	f1 = f0
bc:
	if f1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[0]))) = f1 - 1
M:
	*(*int32)(unsafe.Add(a, uint32(f)+496)) = 8637672
	u4 = *(*int32)(unsafe.Add(a, uint32(f)+500))
	u5 = *(*int32)(unsafe.Add(a, uint32(f)+504))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u5
	m8 = *(*int32)(unsafe.Add(a, uint32(f)+516))
	if v != m8 {
		goto bd
	}
be:
	bC = f + 400
	u6 = m.G0
	dJ = u6 - 16
	m.G0 = dJ
	*(*int32)(unsafe.Add(a, uint32(bC))) = 25489128
	u7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	u8 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u8
	f2 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	m9 = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if m9 != 0 {
		goto bf
	}
	f5 = f2
bg:
	if f+428 != f5 {
		goto bh
	}
bi:
	m.G0 = dJ + 16
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = 8637672
	vm = *(*int32)(unsafe.Add(a, uint32(f)+300))
	vn = *(*int32)(unsafe.Add(a, uint32(f)+304))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vn
	ne = *(*int32)(unsafe.Add(a, uint32(f)+316))
	if ne == u {
		f6 = f
		f7 = r
		f8 = s
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, ne)
	a = m.M
	b = m.StepsLeft
	f6 = f
	f7 = r
	f8 = s
	goto L
bj:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614940
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+1)))
	if n3&1 != 0 {
		goto bj
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	n5 = Fn6025(m, c+412)
	a = m.M
	b = m.StepsLeft
	if n5 == 0 {
		goto a6
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	gt = n6
	goto a5
a7:
	if 8 <= uint32(dT-cn) {
		goto bk
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, n9, 472, c+256, 1)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, ob, 472, c+240, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = dQ
	s = p
	t = A
	u = y
	v = z
	goto a
bl:
	nj = *(*int64)(unsafe.Add(a, uint32(cn)))
	if nj&-4294967296 == -4222124650659840 {
		goto bm
	}
	cs = 3
bn:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if gS == 3 {
		goto bo
	}
	dW = gS
	dX = cs
bp:
	if uint32(dX-4) <= 4294967292 {
		goto bq
	}
	if uint32(dX) < uint32(dW) {
		goto br
	}
	if dW == 2 {
		goto bs
	}
bt:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+280))
	a8 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if uint32(a8) <= uint32(dZ) {
		goto bu
	}
	goto g
bk:
	if cn != dT {
		goto bl
	}
	goto c
bv:
	uX = *(*int32)(unsafe.Add(a, uint32(c)+280))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+604))
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, uY, uZ, 10, u0)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
bm:
	a7 = 8
	L = bG + a7
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(gw) <= uint32(gx) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	gR = base.I32_wrap_i64(nj)
	if 655360 <= uint32(gR) {
		goto bv
	}
	cs = gR & 65535
	goto bn
by:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	gy = gx - gw
	if uint32(a7) <= uint32(gy) {
		goto bz
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	co = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(gz-co) < uint32(a7) {
		goto z
	}
	bH = a7 + co
	gA = gz - bH
	if uint32(a7-gy) < uint32(gA) {
		goto bA
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cp = gI - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	gJ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(cp) < uint32(gJ) {
		goto bB
	}
	gO = gJ
	gP = cp
bC:
	m.StepsLeft = b - 1
	Fn10874(m, gP, gO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto bx
ad:
	goto z
bz:
	m.StepsLeft = b - 1
	Fn2398(m, L, aN, a7)
	a = m.M
	b = m.StepsLeft
	goto ad
bA:
	if uint32(bH) <= uint32(co) {
		goto z
	}
	gB = co
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(gD) < uint32(gC) {
		goto by
	}
	gE = gD - gC
	gF = bH - gB
	if uint32(gE) < uint32(gF) {
		goto bE
	}
	gG = gF
bF:
	m.StepsLeft = b - 1
	Fn2398(m, L, aN, gG)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(gH) < uint32(bH) {
		gB = gH
		goto bD
	}
	goto z
bE:
	gG = gE
	goto bF
bG:
	od = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bH
	gQ = od + dV
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gQ - cq
	goto ad
bB:
	gK = 12
	cq = gA
	gL = cp
	dU = gI*gK - gK
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gM = oc + dU
	dV = *(*int32)(unsafe.Add(a, uint32(gM+4)))
	if uint32(cq) <= uint32(dV) {
		goto bG
	}
	cr = gL - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(cr) < uint32(gN) {
		cq = cq - dV
		gL = cr
		dU = dU - 12
		goto bH
	}
	gO = gN
	gP = cr
	goto bC
bo:
	gT = 2
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = gT
	if cs != 0 {
		goto bI
	}
	gU = gT
bJ:
	dW = 2
	dX = gU
	goto bp
bI:
	gU = cs
	goto bJ
bq:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+280))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8508393
	m.StepsLeft = b - 1
	Fn11038(m, of, 472, c, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
br:
	og = *(*int32)(unsafe.Add(a, uint32(c)+280))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8508357
	m.StepsLeft = b - 1
	Fn11038(m, oh, 472, c+16, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
bK:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620733
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620664
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if oi == 1 {
		goto bK
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+289)))
	if oj == 1 {
		goto bL
	}
	goto bt
bu:
	g = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 8 <= uint32(dZ-a8) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, g, 472, c+224, 1)
	a = m.M
	b = m.StepsLeft
	ok = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, ol, 472, c+208, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
bN:
	bI = c + 624
	nk = *(*int64)(unsafe.Add(a, uint32(a8)))
	if nk&-4294967296 != -279275953455104 {
		goto N
	}
	gV = base.I32_wrap_i64(nk)
	if 3 <= uint32(gV) {
		goto bO
	}
	switch gV - 1 {
	case 0:
		goto bP
	case 1:
		goto N
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(a8))) = -279275953455103
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if uint32(d1) < uint32(d0) {
		goto g
	}
	if 8 <= uint32(d1-d0) {
		goto bQ
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, oo, 472, c+192, 1)
	a = m.M
	b = m.StepsLeft
bR:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cx = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if uint32(d4) < uint32(cx) {
		goto g
	}
	if uint32(d4-cx) <= 7 {
		goto bS
	}
	if cx == d4 {
		goto c
	}
	nl = *(*int64)(unsafe.Add(a, uint32(cx)))
	ba = 8
	O = bL + ba
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(hh) <= uint32(hi) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	if dZ != a8 {
		goto bN
	}
	goto c
N:
	eO = 0
	m.StepsLeft = b - 1
	qn = Fn6019(m, c+280, l2, eO, c+720)
	a = m.M
	b = m.StepsLeft
	if qn == eO {
		f = c
		r = eO
		s = p
		t = A
		u = y
		v = z
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if kf == 0 {
		Y = c
		fY = bI
		dE = p
		dF = A
		dG = y
		dH = z
		goto ae
	}
	kg = kf
	d = c
	h = c + 728
	q = c + 712
	j = c + 748
	B = bI
	k = p
	l = A
	n = y
	o = z
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = *(*int32)(unsafe.Add(a, uint32(d)+316))
	kh = *(*int32)(unsafe.Add(a, uint32(qo+kg<<3-8)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+280))
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	qp = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = d + 704
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = kh
	*(*int32)(unsafe.Add(a, uint32(d)+704)) = eP + 12
	*(*int32)(unsafe.Add(a, uint32(d)+708)) = qp
	db = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if uint32(eQ) < uint32(db) {
		goto g
	}
	if 8 <= uint32(eQ-db) {
		goto bV
	}
	qq = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, qq, 472, d - -64, 1)
	a = m.M
	b = m.StepsLeft
	qr = *(*int32)(unsafe.Add(a, uint32(d)+704))
	qs = *(*int32)(unsafe.Add(a, uint32(d)+708))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qs
	f = d
	r = 0
	s = k
	t = l
	u = n
	v = o
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8463559
	m.StepsLeft = b - 1
	Fn11038(m, g, 472, c+32, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
bP:
	om = *(*int32)(unsafe.Add(a, uint32(c)+604))
	on = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, g, om, 9, on)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
bW:
	a9 = 8
	N = bJ + a9
	aO = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(gW) <= uint32(gX) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if d0 != d1 {
		goto bW
	}
	goto c
bY:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	gY = gX - gW
	if uint32(a9) <= uint32(gY) {
		goto bZ
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(gZ-ct) < uint32(a9) {
		goto A
	}
	bK = a9 + ct
	g0 = gZ - bK
	if uint32(a9-gY) < uint32(g0) {
		goto b0
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cu = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	g9 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(cu) < uint32(g9) {
		goto b1
	}
	he = g9
	hf = cu
b2:
	m.StepsLeft = b - 1
	Fn10874(m, hf, he)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto bR
af:
	goto A
bZ:
	m.StepsLeft = b - 1
	Fn2398(m, N, aO, a9)
	a = m.M
	b = m.StepsLeft
	goto af
b0:
	if uint32(bK) <= uint32(ct) {
		goto A
	}
	g1 = ct
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(g3) < uint32(g2) {
		goto bY
	}
	g4 = g3 - g2
	g5 = bK - g1
	if uint32(g4) < uint32(g5) {
		goto b4
	}
	g6 = g5
b5:
	m.StepsLeft = b - 1
	Fn2398(m, N, aO, g6)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(g7) < uint32(bK) {
		g1 = g7
		goto b3
	}
	goto A
b4:
	g6 = g4
	goto b5
b6:
	oq = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bK
	hg = oq + d3
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = hg - cv
	goto af
b1:
	ha = 12
	cv = g0
	hb = cu
	d2 = g8*ha - ha
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hc = op + d2
	d3 = *(*int32)(unsafe.Add(a, uint32(hc+4)))
	if uint32(cv) <= uint32(d3) {
		goto b6
	}
	cw = hb - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	hd = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(cw) < uint32(hd) {
		cv = cv - d3
		hb = cw
		d2 = d2 - 12
		goto b7
	}
	he = hd
	hf = cw
	goto b2
bS:
	or = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, or, 472, c+176, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
b8:
	if base.B2i32(nl == 0) == 0 {
		goto b9
	}
ca:
	*(*int64)(unsafe.Add(a, uint32(a8))) = -279275953455102
	goto N
cb:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	hj = hi - hh
	if uint32(ba) <= uint32(hj) {
		goto cc
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(hk-cy) < uint32(ba) {
		goto B
	}
	bM = ba + cy
	hl = hk - bM
	if uint32(ba-hj) < uint32(hl) {
		goto cd
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	cz = ht - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cz
	hu = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(cz) < uint32(hu) {
		goto ce
	}
	hz = hu
	hA = cz
cf:
	m.StepsLeft = b - 1
	Fn10874(m, hA, hz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto b8
ag:
	goto B
cc:
	m.StepsLeft = b - 1
	Fn2398(m, O, aP, ba)
	a = m.M
	b = m.StepsLeft
	goto ag
cd:
	if uint32(bM) <= uint32(cy) {
		goto B
	}
	hm = cy
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(ho) < uint32(hn) {
		goto cb
	}
	hp = ho - hn
	hq = bM - hm
	if uint32(hp) < uint32(hq) {
		goto ch
	}
	hr = hq
ci:
	m.StepsLeft = b - 1
	Fn2398(m, O, aP, hr)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(hs) < uint32(bM) {
		hm = hs
		goto cg
	}
	goto B
ch:
	hr = hp
	goto ci
cj:
	ot = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bM
	hB = ot + d6
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = hB
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = hB - cA
	goto ag
ce:
	hv = 12
	cA = hl
	hw = cz
	d5 = ht*hv - hv
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hx = os + d5
	d6 = *(*int32)(unsafe.Add(a, uint32(hx+4)))
	if uint32(cA) <= uint32(d6) {
		goto cj
	}
	cB = hw - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	hy = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(cB) < uint32(hy) {
		cA = cA - d6
		hw = cB
		d5 = d5 - 12
		goto ck
	}
	hz = hy
	hA = cB
	goto cf
b9:
	G = c + 512
	d7 = c + 648
	d8 = g + 52
	d9 = g + 12
	av = c + 724
	hC = c + 652
	nm = nl
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+280))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if uint32(bc) <= uint32(cC) {
		goto cm
	}
	goto g
ah:
	qj = *(*int32)(unsafe.Add(a, uint32(c)+516))
	*(*int64)(unsafe.Add(a, uint32(qj+ke<<3))) = vQ | -498216206336
	qk = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = qk + 1
	ql = *(*int32)(unsafe.Add(a, uint32(c)+740))
	qm = *(*int32)(unsafe.Add(a, uint32(c)+744))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qm
	nw = nm - 1
	if base.B2i32(nw == 0) == 0 {
		nm = nw
		goto cl
	}
	goto ca
d:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+740))
	qi = *(*int32)(unsafe.Add(a, uint32(c)+744))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qi
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
ai:
	if j5 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(bc))) = f9&-4294967296 | 1
	vQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+748)))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if j6 != p7 {
		ke = j6
		goto ah
	}
	j7 = c + 536
	p8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if p8 == j7 {
		eL = 16
		goto cn
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if eI == 0 {
		goto co
	}
	if 134217727 < uint32(eI) {
		bi = 0
		goto aj
	}
	eJ = 1
	j8 = eI << (uint(eJ) % 32)
	j9 = j8 << 3
	bi = base.B2i32(7 < uint32(eJ<<(uint(0-base.I32_clz(j9-eJ))%32)-j9)) | j8
aj:
	if bi == 0 {
		goto cp
	}
	qa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if qa != j7 {
		goto cq
	}
	eL = bi
cn:
	m.StepsLeft = b - 1
	c7 = Fn163(m, G, eL)
	a = m.M
	b = m.StepsLeft
	if c7 != 0 {
		goto cr
	}
cs:
	eN = base.B2i32(c7 != 0)
ak:
	if eN != 0 {
		goto ct
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+740))
	qg = *(*int32)(unsafe.Add(a, uint32(c)+744))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qg
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
O:
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+748))
	j5 = p6
	goto ai
cu:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8586271
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	if 8 <= uint32(cC-bc) {
		goto cv
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, ou, 472, c+160, 1)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
cw:
	ov = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	f9 = *(*int64)(unsafe.Add(a, uint32(bc)))
	bd = 8
	P = bb + bd
	nn = *(*int64)(unsafe.Add(a, uint32(bb)+4))
	aQ = base.I32_wrap_i64(nn)
	hD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(hD) <= uint32(hE) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	if bc != cC {
		goto cw
	}
	goto c
cy:
	no = int64(uint64(f9) >> 32)
	if no == 4294902273 {
		goto cz
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = c + 740
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = oA
	bO = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cH = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if uint32(ec) < uint32(cH) {
		goto g
	}
	if 8 <= uint32(ec-cH) {
		goto cA
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, p2, 472, c+144, 1)
	a = m.M
	b = m.StepsLeft
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+740))
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+744))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p4
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
cB:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	hF = hE - hD
	if uint32(bd) <= uint32(hF) {
		goto cC
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(hG-cD) < uint32(bd) {
		goto C
	}
	bN = bd + cD
	hH = hG - bN
	if uint32(bd-hF) < uint32(hH) {
		goto cD
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	cE = hP - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	hQ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(cE) < uint32(hQ) {
		goto cE
	}
	hV = hQ
	hW = cE
cF:
	m.StepsLeft = b - 1
	Fn10874(m, hW, hV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto cy
al:
	goto C
cC:
	m.StepsLeft = b - 1
	Fn2398(m, P, aQ, bd)
	a = m.M
	b = m.StepsLeft
	goto al
cD:
	if uint32(bN) <= uint32(cD) {
		goto C
	}
	hI = cD
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(hK) < uint32(hJ) {
		goto cB
	}
	hL = hK - hJ
	hM = bN - hI
	if uint32(hL) < uint32(hM) {
		goto cH
	}
	hN = hM
cI:
	m.StepsLeft = b - 1
	Fn2398(m, P, aQ, hN)
	a = m.M
	b = m.StepsLeft
	hO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(hO) < uint32(bN) {
		hI = hO
		goto cG
	}
	goto C
cH:
	hN = hL
	goto cI
cJ:
	ox = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bN
	hX = ox + eb
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hX
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = hX - cF
	goto al
cE:
	hR = 12
	cF = hH
	hS = cE
	ea = hP*hR - hR
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hT = ow + ea
	eb = *(*int32)(unsafe.Add(a, uint32(hT+4)))
	if uint32(cF) <= uint32(eb) {
		goto cJ
	}
	cG = hS - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = cG
	hU = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(cG) < uint32(hU) {
		cF = cF - eb
		hS = cG
		ea = ea - 12
		goto cK
	}
	hV = hU
	hW = cG
	goto cF
cz:
	oy = *(*int32)(unsafe.Add(a, uint32(c)+604))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, g, oy, 1, oz)
	a = m.M
	b = m.StepsLeft
	f = c
	r = 0
	s = p
	t = A
	u = y
	v = z
	goto a
cL:
	p5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, p5, 472, c+128, 1)
	a = m.M
	b = m.StepsLeft
	goto d
cA:
	if cH == ec {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	be = 8
	Q = bO + be
	aR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(hY) <= uint32(hZ) {
		goto cM
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cN = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if uint32(ef) < uint32(cN) {
		goto g
	}
	if uint32(ef-cN) < 8 {
		goto cL
	}
	if cN == ef {
		goto c
	}
	dO = *(*int64)(unsafe.Add(a, uint32(cN)))
	bf = 8
	R = bQ + bf
	aS = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(R)+4))
	il = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ik) <= uint32(il) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	h0 = hZ - hY
	if uint32(be) <= uint32(h0) {
		goto cQ
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(h1-cJ) < uint32(be) {
		goto D
	}
	bP = be + cJ
	h2 = h1 - bP
	if uint32(be-h0) < uint32(h2) {
		goto cR
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	cK = ia - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	ib = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(cK) < uint32(ib) {
		goto cS
	}
	ih = ib
	ii = cK
cT:
	m.StepsLeft = b - 1
	Fn10874(m, ii, ih)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto cN
am:
	goto D
cQ:
	m.StepsLeft = b - 1
	Fn2398(m, Q, aR, be)
	a = m.M
	b = m.StepsLeft
	goto am
cR:
	if uint32(bP) <= uint32(cJ) {
		goto D
	}
	h3 = cJ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(h5) < uint32(h4) {
		goto cP
	}
	h6 = h5 - h4
	h7 = bP - h3
	if uint32(h6) < uint32(h7) {
		goto cV
	}
	h8 = h7
cW:
	m.StepsLeft = b - 1
	Fn2398(m, Q, aR, h8)
	a = m.M
	b = m.StepsLeft
	h9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(h9) < uint32(bP) {
		h3 = h9
		goto cU
	}
	goto D
cV:
	h8 = h6
	goto cW
cX:
	oC = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bP
	ij = oC + ee
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ij
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ij - cL
	goto am
cS:
	ic = 12
	cL = h2
	id = cK
	ed = ia*ic - ic
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ie = oB + ed
	ee = *(*int32)(unsafe.Add(a, uint32(ie+4)))
	if uint32(cL) <= uint32(ee) {
		goto cX
	}
	cM = id - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	ig = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(cM) < uint32(ig) {
		cL = cL - ee
		id = cM
		ed = ed - 12
		goto cY
	}
	ih = ig
	ii = cM
	goto cT
cZ:
	iF = base.I32_wrap_i64(no)
	switch iF + 65022 {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+604))
	if eH != 0 {
		goto c2
	}
c3:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, g, eH, 1, pS)
	a = m.M
	b = m.StepsLeft
	goto d
c4:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	im = il - ik
	if uint32(bf) <= uint32(im) {
		goto c5
	}
	in = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(in-cO) < uint32(bf) {
		goto E
	}
	bR = bf + cO
	io = in - bR
	if uint32(bf-im) < uint32(io) {
		goto c6
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cP = iw - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	ix = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32(cP) < uint32(ix) {
		goto c7
	}
	iC = ix
	iD = cP
c8:
	m.StepsLeft = b - 1
	Fn10874(m, iD, iC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto cZ
an:
	goto E
c5:
	m.StepsLeft = b - 1
	Fn2398(m, R, aS, bf)
	a = m.M
	b = m.StepsLeft
	goto an
c6:
	if uint32(bR) <= uint32(cO) {
		goto E
	}
	ip = cO
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ir) < uint32(iq) {
		goto c4
	}
	is = ir - iq
	it = bR - ip
	if uint32(is) < uint32(it) {
		goto da
	}
	iu = it
db:
	m.StepsLeft = b - 1
	Fn2398(m, R, aS, iu)
	a = m.M
	b = m.StepsLeft
	iv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(iv) < uint32(bR) {
		ip = iv
		goto c9
	}
	goto E
da:
	iu = is
	goto db
dc:
	oE = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bR
	iE = oE + eh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = iE - cQ
	goto an
c7:
	iy = 12
	cQ = io
	iz = cP
	eg = iw*iy - iy
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iA = oD + eg
	eh = *(*int32)(unsafe.Add(a, uint32(iA+4)))
	if uint32(cQ) <= uint32(eh) {
		goto dc
	}
	cR = iz - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	iB = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32(cR) < uint32(iB) {
		cQ = cQ - eh
		iz = cR
		eg = eg - 12
		goto dd
	}
	iC = iB
	iD = cR
	goto c8
de:
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+704))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+708))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p1
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	vO = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(j4)+8)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(j4)+16)) = vP
	goto d
ao:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	vM = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(j3)+8)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(j3)+16)) = vN
	goto d
df:
	pZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, pZ, 472, c+96, 1)
	a = m.M
	b = m.StepsLeft
	goto ao
dg:
	pY = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8527521
	m.StepsLeft = b - 1
	Fn11038(m, pY, 472, c+112, 1)
	a = m.M
	b = m.StepsLeft
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	vK = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(j2)+8)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(j2)+16)) = vL
	goto d
c1:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+280))
	vy = *(*int64)(unsafe.Add(a, uint32(ac)+4))
	vz = int64(uint64(nn) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(ac)+8)) = uint32(vz)
	vA = *(*int64)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bc
	pB = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ov
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = vy
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = vA
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = pB
	S = ac + 8
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bY = base.I32_wrap_i64(dO)
	jg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(jg) <= uint32(jh) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if oF == 2 {
		goto di
	}
	if 2147483648 <= uint64(dO) {
		goto cu
	}
	aw = base.I32_wrap_i64(dO)
	switch base.I32_wrap_i64(f9) - 2 {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
		goto O
	}
di:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+604))
	oH = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, g, oG, 1, oH)
	a = m.M
	b = m.StepsLeft
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = eB
	j5 = eB
	goto ai
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = cI
	ns = 0
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = ns
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ns
	vw = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = vw
	cU = c + 80
	bW = 0
	pk = m.G0
	J = pk - 32
	m.G0 = J
	if aw < bW {
		goto dl
	}
	ew = 8
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	switch cV - 3 {
	case 0:
		cW = ew
		bX = bW
		goto P
	default:
	case 2:
		goto dm
	case 3:
		goto dn
	}
	cW = ew
	bX = aw
P:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = g
	m.StepsLeft = b - 1
	az = Fn5280(m, g, 8637760, cW)
	a = m.M
	b = m.StepsLeft
	i5 = g + 12
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i5
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = az
	i6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J + 8
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i6
	if az != 0 {
		goto do
	}
	je = i6
	jf = i5
	ez = bW
dp:
	*(*int32)(unsafe.Add(a, uint32(jf))) = je
	pz = *(*int32)(unsafe.Add(a, uint32(g)+88))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+796))
	if pA == 0 {
		eA = ez
		goto aq
	}
	m.StepsLeft = b - 1
	Fn5496(m, J+20)
	a = m.M
	b = m.StepsLeft
	eA = ez
aq:
	m.G0 = J + 32
	eB = eA
	goto ap
dj:
	oI = m.G0
	C = oI - 48
	m.G0 = C
	if cI == 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = cI
	np = 0
	*(*int64)(unsafe.Add(a, uint32(C)+28)) = np
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = np
	vu = *(*int64)(unsafe.Add(a, uint32(C)+20))
	*(*int64)(unsafe.Add(a, uint32(C))) = vu
	bU = 0
	o3 = m.G0
	I = o3 - 32
	m.G0 = I
	if aw < bU {
		goto dr
	}
	eq = 8
	cS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	switch cS - 3 {
	case 0:
		cT = eq
		bV = bU
		goto Q
	default:
	case 2:
		goto ds
	case 3:
		goto dt
	}
	cT = eq
	bV = aw
Q:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = g
	m.StepsLeft = b - 1
	ax = Fn5280(m, g, 8637760, cT)
	a = m.M
	b = m.StepsLeft
	iS = g + 12
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = iS
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ax
	iT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I + 8
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = iT
	if ax != 0 {
		goto du
	}
	i1 = iT
	i2 = iS
	et = bU
dv:
	*(*int32)(unsafe.Add(a, uint32(i2))) = i1
	pi = *(*int32)(unsafe.Add(a, uint32(g)+88))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+796))
	if pj == 0 {
		eu = et
		goto ar
	}
	m.StepsLeft = b - 1
	Fn5496(m, I+20)
	a = m.M
	b = m.StepsLeft
	eu = et
ar:
	m.G0 = I + 32
	ev = eu
as:
	m.G0 = C + 48
	eB = ev
	goto ap
dq:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = g
	m.StepsLeft = b - 1
	ab = Fn11186(m, g, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto dw
	}
dx:
	oQ = *(*int32)(unsafe.Add(a, uint32(g)+88))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+796))
	if oR == 0 {
		ev = ab
		goto as
	}
	em = C + 36
	iL = 0
	oS = m.G0
	al = oS - 16
	m.G0 = al
	oT = *(*int32)(unsafe.Add(a, uint32(em)))
	iM = *(*int32)(unsafe.Add(a, uint32(oT)+88))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+248))
	*(*int32)(unsafe.Add(a, uint32(iM)+248)) = iL
	if iN == iL {
		goto at
	}
	bT = *(*int32)(unsafe.Add(a, uint32(em)))
	oU = *(*int32)(unsafe.Add(a, uint32(bT)+1100))
	if 1 < oU {
		goto at
	}
	en = *(*int32)(unsafe.Add(a, uint32(bT)+160))
	*(*int32)(unsafe.Add(a, uint32(bT)+160)) = en + 1
	aT = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(aT)+84))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+1304)))
	if oV != 0 {
		ep = en
		goto au
	}
	oW = *(*int32)(unsafe.Add(a, uint32(aT)+1100))
	if oW == 4 {
		ep = en
		goto au
	}
	iO = 1
	*(*uint8)(unsafe.Add(a, uint32(eo)+1304)) = uint8(iO)
	iP = 12
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aT + iP
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = iN
	oX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = al + 4
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	m.StepsLeft = b - 1
	Fn5501(m, oY, aT, al+iP)
	a = m.M
	b = m.StepsLeft
	oZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o0
	o1 = 0
	*(*uint8)(unsafe.Add(a, uint32(eo)+1304)) = uint8(o1)
	o2 = *(*int32)(unsafe.Add(a, uint32(bT)+160))
	ep = o2 - iO
au:
	*(*int32)(unsafe.Add(a, uint32(bT)+160)) = ep
at:
	m.G0 = al + 16
	ev = ab
	goto as
dw:
	iG = 40
	ei = ab + iG
	*(*int64)(unsafe.Add(a, uint32(ei))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ab+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = -532575944704
	bS = 2
	ga = *(*int64)(unsafe.Add(a, uint32(C+iG)))
	*(*int64)(unsafe.Add(a, uint32(ab+32))) = ga
	if uint64(ga) < 18446743571198377984 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ga)&-1048576)))
	if D == 0 {
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(D)+188))
	if iH != ab {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)+192))
	if uint32(bS) < uint32(bg) {
		goto dy
	}
	oK = *(*int32)(unsafe.Add(a, uint32(D)+196))
	iJ = oK + bg
	if uint32(iJ) < uint32(bS) {
		goto R
	}
	ej = 3
	ek = iJ
dz:
	if uint32(bS) < uint32(bg) {
		goto dA
	}
	el = bg
dB:
	*(*int32)(unsafe.Add(a, uint32(D)+192)) = el
	if uint32(ej) < uint32(ek) {
		goto dC
	}
	iK = ej
dD:
	*(*int32)(unsafe.Add(a, uint32(D)+196)) = iK - el
dE:
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = base.I64_extend_i32_u(ab + 48)
	vt = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(ei))) = vt&4294967288 | -541165879296
	goto dx
dF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto dE
R:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if oL != 1 {
		goto k
	}
	oM = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if oM != 0 {
		goto k
	}
	if iH != 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(D)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+192)) = bS
	*(*int32)(unsafe.Add(a, uint32(D)+188)) = ab
	oO = *(*int32)(unsafe.Add(a, uint32(D)+172))
	oP = *(*int32)(unsafe.Add(a, uint32(D)+184))
	if uint32(oO) < uint32(oP) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, D, 21)
	a = m.M
	b = m.StepsLeft
	goto k
dy:
	iI = 3
	if uint32(iI) < uint32(bg) {
		goto R
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(D)+196))
	ej = iI
	ek = oJ + bg
	goto dz
dA:
	el = bS
	goto dB
dC:
	iK = ek
	goto dD
dG:
	m.StepsLeft = b - 1
	oN = Fn1126(m, D+160, D+188)
	a = m.M
	b = m.StepsLeft
	if oN == 0 {
		goto dF
	}
	goto dH
dr:
	m.StepsLeft = b - 1
	Fn1069(m, g, 33, 0)
	a = m.M
	b = m.StepsLeft
	eu = bU
	goto ar
dt:
	cT = 12
	bV = bU
	goto Q
ds:
	iQ = *(*int32)(unsafe.Add(a, _consts[4]))
	iR = aw + iQ - 1
	o4 = base.I32_rem_u_s(iR, iQ)
	cT = eq
	bV = iR - o4
	goto Q
du:
	er = ax + 40
	nq = -541165879296
	*(*int64)(unsafe.Add(a, uint32(er))) = nq
	iU = 24
	*(*int64)(unsafe.Add(a, uint32(ax+iU))) = base.I64_extend_i32_u(aw)
	o5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	vv = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = -532575944704
	m.StepsLeft = b - 1
	Fn1206(m, ax, 2, I+iU)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(ax+16))) = vv
	o7 = *(*int32)(unsafe.Add(a, uint32(er)))
	nr = base.I64_extend_i32_u(o7&-8 | cS)
	*(*int64)(unsafe.Add(a, uint32(er))) = nr | nq
	if nr&7 == 6 {
		goto dI
	}
dJ:
	iV = 0
	if base.B2i32(bV == iV)|(base.B2i32(int32(1)<<(uint(cS)%32)&162 == iV)|base.B2i32(7 < uint32(cS))) != 0 {
		goto q
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	iW = o8 & -1048576
	o9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if o9 != 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(iW)+32))
	pa = 48
	pb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+48))))
	pc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ay)+48)), base.Ui32(bV)))
	pd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+48))))
	iX = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	if uint32(pd) < uint32(iX) {
		goto q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ay)))
	pe = *(*int32)(unsafe.Add(a, uint32(iY)+968))
	if pe != 0 {
		goto q
	}
	iZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+48))))
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	if i0 == -1 {
		goto dK
	}
	es = i0
dL:
	if uint32(iZ) < uint32(es) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3485(m, iY+832, ay, 5, iZ, es)
	a = m.M
	b = m.StepsLeft
q:
	pf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ph = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i1 = ph
	i2 = pf
	et = pg
	goto dv
dI:
	*(*int32)(unsafe.Add(a, uint32(ax+52))) = o5
	*(*int32)(unsafe.Add(a, uint32(ax+48))) = o6
	goto dJ
dK:
	es = iX
	goto dL
dl:
	m.StepsLeft = b - 1
	Fn1069(m, g, 33, 0)
	a = m.M
	b = m.StepsLeft
	eA = bW
	goto aq
dn:
	cW = 12
	bX = bW
	goto P
dm:
	i3 = *(*int32)(unsafe.Add(a, _consts[4]))
	i4 = aw + i3 - 1
	pl = base.I32_rem_u_s(i4, i3)
	cW = ew
	bX = i4 - pl
	goto P
do:
	ex = az + 40
	nt = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ex))) = nt
	i7 = 24
	*(*int64)(unsafe.Add(a, uint32(az+i7))) = base.I64_extend_i32_u(aw)
	pm = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	vx = int64(*(*uint32)(unsafe.Add(a, uint32(cU))))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = -532575944704
	m.StepsLeft = b - 1
	Fn1206(m, az, 2, J+i7)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(az+16))) = vx
	po = *(*int32)(unsafe.Add(a, uint32(ex)))
	nu = base.I64_extend_i32_u(po&-8 | cV)
	*(*int64)(unsafe.Add(a, uint32(ex))) = nu | nt
	if nu&7 == 6 {
		goto dM
	}
dN:
	i8 = 0
	if base.B2i32(bX == i8)|(base.B2i32(int32(1)<<(uint(cV)%32)&162 == i8)|base.B2i32(7 < uint32(cV))) != 0 {
		goto r
	}
	pp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	i9 = pp & -1048576
	pq = *(*int32)(unsafe.Add(a, uint32(i9)))
	if pq != 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i9)+32))
	pr = 48
	ps = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+48))))
	pt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aA)+48)), base.Ui32(bX)))
	pu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+48))))
	ja = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	if uint32(pu) < uint32(ja) {
		goto r
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aA)))
	pv = *(*int32)(unsafe.Add(a, uint32(jb)+968))
	if pv != 0 {
		goto r
	}
	jc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+48))))
	jd = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	if jd == -1 {
		goto dO
	}
	ey = jd
dP:
	if uint32(jc) < uint32(ey) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3485(m, jb+832, aA, 5, jc, ey)
	a = m.M
	b = m.StepsLeft
r:
	pw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	px = *(*int32)(unsafe.Add(a, uint32(J)+16))
	py = *(*int32)(unsafe.Add(a, uint32(J)+12))
	je = py
	jf = pw
	ez = px
	goto dp
dM:
	*(*int32)(unsafe.Add(a, uint32(az+52))) = pm
	*(*int32)(unsafe.Add(a, uint32(az+48))) = pn
	goto dN
dO:
	ey = ja
	goto dP
dQ:
	if c1 == 0 {
		goto dg
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+280))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+644)))
	if pE == 0 {
		goto dR
	}
dS:
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if uint32(eE) < uint32(c2) {
		goto g
	}
	if uint32(eE-c2) < 8 {
		goto df
	}
	if c2 == eE {
		goto c
	}
	nv = *(*int64)(unsafe.Add(a, uint32(c2)))
	bh = 8
	T = aB + bh
	aV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(jC) <= uint32(jD) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	ji = jh - jg
	if uint32(bY) <= uint32(ji) {
		goto dV
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(jj-cX) < uint32(bY) {
		c1 = 0
		goto F
	}
	bZ = bY + cX
	jk = jj - bZ
	if uint32(bY-ji) < uint32(jk) {
		goto dW
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	cY = jt - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cY
	ju = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(cY) < uint32(ju) {
		goto dX
	}
	jz = ju
	jA = cY
dY:
	m.StepsLeft = b - 1
	Fn10874(m, jA, jz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto dQ
av:
	c1 = 1
	goto F
dV:
	m.StepsLeft = b - 1
	Fn2398(m, S, aU, bY)
	a = m.M
	b = m.StepsLeft
	goto av
dW:
	jl = 1
	if uint32(bZ) <= uint32(cX) {
		c1 = jl
		goto F
	}
	jm = cX
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(jo) < uint32(jn) {
		goto dU
	}
	jp = jo - jn
	jq = bZ - jm
	if uint32(jp) < uint32(jq) {
		goto d0
	}
	jr = jq
d1:
	m.StepsLeft = b - 1
	Fn2398(m, S, aU, jr)
	a = m.M
	b = m.StepsLeft
	js = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(js) < uint32(bZ) {
		jm = js
		goto dZ
	}
	c1 = jl
	goto F
d0:
	jr = jp
	goto d1
d2:
	pD = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bZ
	jB = pD + eD
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = jB
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = jB - cZ
	goto av
dX:
	jv = 12
	cZ = jk
	jw = cY
	eC = jt*jv - jv
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jx = pC + eC
	eD = *(*int32)(unsafe.Add(a, uint32(jx+4)))
	if uint32(cZ) <= uint32(eD) {
		goto d2
	}
	c0 = jw - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = c0
	jy = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(c0) < uint32(jy) {
		cZ = cZ - eD
		jw = c0
		eC = eC - 12
		goto d3
	}
	jz = jy
	jA = c0
	goto dY
dR:
	vB = *(*int64)(unsafe.Add(a, uint32(aB)+4))
	vC = *(*int64)(unsafe.Add(a, uint32(aB)+12))
	pF = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = pF
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(bI))) = vB
	pG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+644)) = uint8(pG)
	goto dS
d4:
	jX = base.I32_wrap_i64(int64(uint64(nv) >> 32))
	jY = jX + 65527
	if int32(1)<<(uint(jY)%32)&339738625 != 0 {
		goto d5
	}
	jZ = 0
d6:
	if jZ == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = d8
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = -523986010112
	pL = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = c + 704
	*(*int32)(unsafe.Add(a, uint32(c)+708)) = pL
	m.StepsLeft = b - 1
	pM = Fn6023(m, c+280, jX, base.I32_wrap_i64(nv), c+712)
	a = m.M
	b = m.StepsLeft
	if pM == 0 {
		goto de
	}
	vD = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*uint32)(unsafe.Add(a, uint32(c)+748)) = uint32(vD)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+668)))
	if pN != 0 {
		goto d8
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b1)+4))
	vH = *(*int64)(unsafe.Add(a, uint32(b1)+12))
	pO = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	*(*int32)(unsafe.Add(a, uint32(d7)+16)) = pO
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(d7))) = vG
	pP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+668)) = uint8(pP)
d9:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+704))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+708))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pR
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	vI = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(j0)+16)) = vJ
	goto O
ea:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	jE = jD - jC
	if uint32(bh) <= uint32(jE) {
		goto eb
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(jF-c3) < uint32(bh) {
		goto G
	}
	b0 = bh + c3
	jG = jF - b0
	if uint32(bh-jE) < uint32(jG) {
		goto ec
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	c4 = jO - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	jP = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(c4) < uint32(jP) {
		goto ed
	}
	jU = jP
	jV = c4
ee:
	m.StepsLeft = b - 1
	Fn10874(m, jV, jU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto d4
aw:
	goto G
eb:
	m.StepsLeft = b - 1
	Fn2398(m, T, aV, bh)
	a = m.M
	b = m.StepsLeft
	goto aw
ec:
	if uint32(b0) <= uint32(c3) {
		goto G
	}
	jH = c3
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(jJ) < uint32(jI) {
		goto ea
	}
	jK = jJ - jI
	jL = b0 - jH
	if uint32(jK) < uint32(jL) {
		goto eg
	}
	jM = jL
eh:
	m.StepsLeft = b - 1
	Fn2398(m, T, aV, jM)
	a = m.M
	b = m.StepsLeft
	jN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(jN) < uint32(b0) {
		jH = jN
		goto ef
	}
	goto G
eg:
	jM = jK
	goto eh
ei:
	pI = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b0
	jW = pI + eG
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jW
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = jW - c5
	goto aw
ed:
	jQ = 12
	c5 = jG
	jR = c4
	eF = jO*jQ - jQ
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jS = pH + eF
	eG = *(*int32)(unsafe.Add(a, uint32(jS+4)))
	if uint32(c5) <= uint32(eG) {
		goto ei
	}
	c6 = jR - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	jT = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(c6) < uint32(jT) {
		c5 = c5 - eG
		jR = c6
		eF = eF - 12
		goto ej
	}
	jU = jT
	jV = c6
	goto ee
d5:
	jZ = base.B2i32(uint32(jY) <= 28)
	goto d6
d7:
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+604))
	pK = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, g, pJ, 1, pK)
	a = m.M
	b = m.StepsLeft
	goto ao
d8:
	vE = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	vF = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(hC))) = vE
	goto d9
ek:
	pT = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	pU = m.T0[j1].(func(*base.Module, int32, int32, int32, int32, int32, int64, int32, int32) int32)(m, g, c+280, c+288, iF, cI, dO, pT, c+748)
	a = m.M
	b = m.StepsLeft
	if pU != 0 {
		goto O
	}
	pV = *(*int32)(unsafe.Add(a, uint32(g)+1100))
	if 1 < pV {
		goto d
	}
	pW = *(*int32)(unsafe.Add(a, uint32(c)+604))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+608))
	m.StepsLeft = b - 1
	Fn6010(m, g, pW, 1, pX)
	a = m.M
	b = m.StepsLeft
	goto d
c2:
	j1 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if j1 != 0 {
		goto ek
	}
	goto c3
cq:
	m.StepsLeft = b - 1
	c9 = Fn163(m, G, bi)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto el
	}
em:
	eN = base.B2i32(c9 != 0)
	goto ak
co:
	bi = 1
	goto aj
cp:
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if eK&1 != 0 {
		goto en
	}
	p9 = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+74)) = uint8(p9)
eo:
	eN = 0
	goto ak
en:
	m.StepsLeft = b - 1
	Fn6732(m, eK&-2)
	a = m.M
	b = m.StepsLeft
	goto eo
cr:
	ka = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c8 = 0
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = c8 + ka
	if !(uint32(kb) < uint32(ka+qb<<3)) {
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = eL
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = c7
		goto cs
	}
	vR = *(*int64)(unsafe.Add(a, uint32(kb)))
	*(*int64)(unsafe.Add(a, uint32(c8+c7))) = vR
	c8 = c8 + 8
	goto ep
el:
	kc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	da = 0
	eM = kc
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = da + kc
	qc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if !(uint32(kd) < uint32(eM+qc<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, eM)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = bi
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = c9
		goto em
	}
	vS = *(*int64)(unsafe.Add(a, uint32(kd)))
	*(*int64)(unsafe.Add(a, uint32(da+c9))) = vS
	qd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	da = da + 8
	eM = qd
	goto eq
ct:
	qe = *(*int32)(unsafe.Add(a, uint32(c)+520))
	ke = qe
	goto ah
er:
	dL = mT
	goto x
ae:
	*(*int32)(unsafe.Add(a, uint32(Y)+520)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+280))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+644)))
	if uH != 0 {
		goto es
	}
	uR = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	uS = *(*int32)(unsafe.Add(a, uint32(fZ)+16))
	if uR != uS {
		goto S
	}
	f = Y
	r = 1
	s = dE
	t = dF
	u = dG
	v = dH
	goto a
l:
	uD = *(*int32)(unsafe.Add(a, uint32(ak)+720))
	uE = *(*int32)(unsafe.Add(a, uint32(ak)+724))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(ak)+704))
	uG = *(*int32)(unsafe.Add(a, uint32(ak)+708))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uG
	f = ak
	r = 0
	s = by
	t = bz
	u = bA
	v = bB
	goto a
et:
	uB = *(*int32)(unsafe.Add(a, uint32(d)+740))
	uC = *(*int32)(unsafe.Add(a, uint32(d)+744))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uC
	ak = d
	by = k
	bz = l
	bA = n
	bB = o
	goto l
eu:
	uz = *(*int32)(unsafe.Add(a, uint32(d)+740))
	uA = *(*int32)(unsafe.Add(a, uint32(d)+744))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uA
	ak = d
	by = k
	bz = l
	bA = n
	bB = o
	goto l
ev:
	vT = int64(*(*uint32)(unsafe.Add(a, uint32(db)+4)))
	if vT<<32 == -281393372332032 {
		goto ew
	}
	qS = *(*int32)(unsafe.Add(a, uint32(kh)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	b5 = *(*int32)(unsafe.Add(a, uint32(qT)))
	qU = *(*int32)(unsafe.Add(a, uint32(d)+420))
	e2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+720)) = e2 + 52
	qV = *(*int32)(unsafe.Add(a, uint32(e2)+52))
	*(*int32)(unsafe.Add(a, uint32(e2)+52)) = d + 720
	*(*int32)(unsafe.Add(a, uint32(d)+724)) = qV
	k6 = base.B2i32(b5 != 25377296) & base.B2i32(b5 != 25377320) & base.B2i32(b5 != 25488168) & (base.B2i32(uint32(b5) < 25511696) | base.B2i32(25512032 <= uint32(b5)))
	m.StepsLeft = b - 1
	qW = Fn6019(m, d+280, h, k6, d+740)
	a = m.M
	b = m.StepsLeft
	if qW == 0 {
		ak = d
		by = k
		bz = l
		bA = n
		bB = o
		goto l
	}
	k7 = 0
	vU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+732)))
	if base.B2i32(k6 == k7)|base.B2i32(vU<<32 != -532575944704) == k7 {
		goto ex
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+280))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+712))
	qX = *(*int32)(unsafe.Add(a, uint32(b6)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	b7 = *(*int32)(unsafe.Add(a, uint32(qY)))
	if b7 == 25377320 {
		goto ey
	}
	if b7 == 25377296 {
		goto ez
	}
	aZ = qU - 1
	if b7 == 25488168 {
		goto eA
	}
	if base.B2i32(uint32(b7) < 25512032)&base.B2i32(25511696 <= uint32(b7)) == 0 {
		goto eB
	}
	fM = *(*int32)(unsafe.Add(a, uint32(dj)))
	sI = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = d + 740
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = fM + 12
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = sI
	mq = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if uint32(mq) <= uint32(aZ) {
		dL = mq
		goto x
	}
	mr = aZ << 3
	sJ = *(*int32)(unsafe.Add(a, uint32(d)+416))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(mr+sJ)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+703)) = uint8(sK)
	an = 0
	sL = m.G0
	e = sL - 144
	m.G0 = e
	dy = d + 280
	sM = *(*int32)(unsafe.Add(a, uint32(dy)))
	W = *(*int32)(unsafe.Add(a, uint32(sM)))
	ms = d + 703
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	if sN == 1 {
		goto eC
	}
	nF = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = nF
	mt = W + 52
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = mt
	sO = *(*int32)(unsafe.Add(a, uint32(W)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = sO
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = mt
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = nF
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = e + 112
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = e + 128
	mu = e + 136
	mv = 0
	aE = e + 96
	m.StepsLeft = b - 1
	sP = Fn6019(m, dy, mu, mv, aE)
	a = m.M
	b = m.StepsLeft
	if sP == mv {
		ar = an
		goto e
	}
	mw = e + 120
	mx = 0
	m.StepsLeft = b - 1
	sQ = Fn6019(m, dy, mw, mx, aE)
	a = m.M
	b = m.StepsLeft
	if sQ == mx {
		ar = an
		goto e
	}
	sR = *(*int32)(unsafe.Add(a, uint32(j)))
	ge = *(*int64)(unsafe.Add(a, uint32(sR - -64)))
	nG = ge & -4294967296
	if base.B2i32(base.I32_wrap_i64(ge) != 13)&base.B2i32(nG == -506806140928) == 0 {
		goto eD
	}
	goto K
bV:
	if db != eQ {
		goto ev
	}
	goto c
f:
	ux = *(*int32)(unsafe.Add(a, uint32(X)+704))
	uy = *(*int32)(unsafe.Add(a, uint32(X)+708))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uy
	mU = *(*int32)(unsafe.Add(a, uint32(X)+320))
	if mU == 0 {
		Y = X
		fY = af
		dE = ag
		dF = ah
		dG = ai
		dH = aj
		goto ae
	}
	kg = mU
	d = X
	h = as
	q = at
	j = au
	B = af
	k = ag
	l = ah
	n = ai
	o = aj
	goto bU
ew:
	bj = 8
	U = aW + bj
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(ki) <= uint32(kj) {
		goto eE
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	kD = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if kD == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = kD - 1
	eT = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if eT == 0 {
		goto y
	}
	kE = *(*int32)(unsafe.Add(a, uint32(d)+416))
	qv = *(*int32)(unsafe.Add(a, uint32(kE+eT<<3-8)))
	qw = *(*int32)(unsafe.Add(a, uint32(d)+712))
	if qv != qw {
		X = d
		as = h
		at = q
		au = j
		af = B
		ag = k
		ah = l
		ai = n
		aj = o
		goto f
	}
	kF = eT - 1
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = kF
	dg = kE + kF<<3
	aY = *(*int32)(unsafe.Add(a, uint32(dg)))
	if aY == 0 {
		X = d
		as = h
		at = q
		au = j
		af = B
		ag = k
		ah = l
		ai = n
		aj = o
		goto f
	}
	kG = aY & -1048576
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	if kH == 0 {
		goto eG
	}
	b3 = kH
eH:
	*(*int32)(unsafe.Add(a, uint32(d)+720)) = dg
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+273)))
	if qI != 1 {
		X = d
		as = h
		at = q
		au = j
		af = B
		ag = k
		ah = l
		ai = n
		aj = o
		goto f
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(b3)+156))
	if dg == qJ {
		goto eI
	}
	ad = b3 + 128
	qK = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if qK == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	kL = -2
	eV = *(*int32)(unsafe.Add(a, uint32(d+720)))
	kM = eV * -480352335
	if uint32(kM) <= 1 {
		goto eJ
	}
	dh = kM & kL
eK:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	kO = int32(uint32(dh) >> (uint(kN) % 32))
	kP = kO << 2
	kQ = b4 + kP
	eW = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if eW == 0 {
		goto m
	}
	kR = 32 - kN
	if b4 != 0 {
		goto eL
	}
	kS = 0
eM:
	kT = b4 + kS<<2
	if dh == eW&-2 {
		goto eN
	}
eO:
	kU = -1
	kV = int32(int64(kU<<(uint(kR)%32)) ^ int64(kU))
	kW = kV & (kO + 1)
	kX = b4 + kW<<2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	if kY == 0 {
		goto m
	}
	eX = 2
	eY = kY
	eZ = kW
	kZ = kX
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dh == eY&-2 {
		goto eQ
	}
eR:
	k0 = (eX + eZ) & kV
	k1 = b4 + k0<<2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if k2 != 0 {
		eX = eX + 1
		eY = k2
		eZ = k0
		kZ = k1
		goto eP
	}
m:
	X = d
	as = h
	at = q
	au = j
	af = B
	ag = k
	ah = l
	ai = n
	aj = o
	goto f
eS:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	kk = kj - ki
	if uint32(bj) <= uint32(kk) {
		goto eT
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if uint32(kl-dc) < uint32(bj) {
		goto H
	}
	b2 = bj + dc
	km = kl - b2
	if uint32(bj-kk) < uint32(km) {
		goto eU
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	dd = ku - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	kv = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(dd) < uint32(kv) {
		goto eV
	}
	kA = kv
	kB = dd
eW:
	m.StepsLeft = b - 1
	Fn10874(m, kB, kA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto eF
ax:
	goto H
eT:
	m.StepsLeft = b - 1
	Fn2398(m, U, aX, bj)
	a = m.M
	b = m.StepsLeft
	goto ax
eU:
	if uint32(b2) <= uint32(dc) {
		goto H
	}
	kn = dc
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(kp) < uint32(ko) {
		goto eS
	}
	kq = kp - ko
	kr = b2 - kn
	if uint32(kq) < uint32(kr) {
		goto eY
	}
	ks = kr
eZ:
	m.StepsLeft = b - 1
	Fn2398(m, U, aX, ks)
	a = m.M
	b = m.StepsLeft
	kt = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if uint32(kt) < uint32(b2) {
		kn = kt
		goto eX
	}
	goto H
eY:
	ks = kq
	goto eZ
e0:
	qu = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = b2
	kC = qu + eS
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = kC
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = kC - de
	goto ax
eV:
	kw = 12
	de = km
	kx = dd
	eR = ku*kw - kw
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ky = qt + eR
	eS = *(*int32)(unsafe.Add(a, uint32(ky+4)))
	if uint32(de) <= uint32(eS) {
		goto e0
	}
	df = kx - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	kz = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(df) < uint32(kz) {
		de = de - eS
		kx = df
		eR = eR - 12
		goto e1
	}
	kA = kz
	kB = df
	goto eW
eG:
	qx = *(*int32)(unsafe.Add(a, uint32(kG)+32))
	qy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qx)+8))))
	if qy == 0 {
		X = d
		as = h
		at = q
		au = j
		af = B
		ag = k
		ah = l
		ai = n
		aj = o
		goto f
	}
	eU = aY & -1048576
	qz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eU|int32(uint32(aY)>>6)&16380-192)))))
	if int32(uint32(qz)>>(uint(int32(uint32(aY)>>3))%32))&1 != 0 {
		goto ay
	}
	kI = *(*int32)(unsafe.Add(a, uint32(eU)+32))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+16)))
	if qA == 1 {
		goto e2
	}
e3:
	qF = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(aY&-4096)+4)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, qF, aY, qH)
	a = m.M
	b = m.StepsLeft
ay:
	kJ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if kJ == 0 {
		X = d
		as = h
		at = q
		au = j
		af = B
		ag = k
		ah = l
		ai = n
		aj = o
		goto f
	}
	kK = *(*int32)(unsafe.Add(a, uint32(kJ&-1048576)))
	if kK == 0 {
		X = d
		as = h
		at = q
		au = j
		af = B
		ag = k
		ah = l
		ai = n
		aj = o
		goto f
	}
	b3 = kK
	goto eH
e2:
	qB = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+68))
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD+172)))
	if qC != qE {
		goto ay
	}
	goto e3
eI:
	*(*int32)(unsafe.Add(a, uint32(b3)+156)) = 0
	X = d
	as = h
	at = q
	au = j
	af = B
	ag = k
	ah = l
	ai = n
	aj = o
	goto f
eJ:
	dh = kL
	goto eK
eL:
	kS = int32(1) << (uint(kR) % 32)
	goto eM
az:
	if uint32(e0) < 2 {
		goto m
	}
	if e0&1 != 0 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
e5:
	qO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	k4 = 1
	k5 = qO - k4
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = k5
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	qQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if qQ != 0 {
		goto e6
	}
	di = 0
e7:
	if base.B2i32(uint32(di) < 5)|base.B2i32(uint32(int32(uint32(di)>>2)) < uint32(k5)) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	qR = Fn1135(m, ad, int32(uint32(di)>>1))
	a = m.M
	b = m.StepsLeft
	goto m
eN:
	qL = *(*int32)(unsafe.Add(a, uint32(kP+kT)))
	if qL == eV {
		e0 = eW
		e1 = kQ
		goto az
	}
	goto eO
eQ:
	qM = *(*int32)(unsafe.Add(a, uint32(kT+eZ<<2)))
	if qM == eV {
		e0 = eY
		e1 = kZ
		goto az
	}
	goto eR
e4:
	k3 = 1
	*(*int32)(unsafe.Add(a, uint32(e1))) = k3
	qN = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = qN + k3
	goto e5
e6:
	di = k4 << (uint(32-qP) % 32)
	goto e7
n:
	uv = *(*int32)(unsafe.Add(a, uint32(aH)+720))
	uw = *(*int32)(unsafe.Add(a, uint32(aH)+724))
	*(*int32)(unsafe.Add(a, uint32(uv))) = uw
	X = aH
	as = bq
	at = br
	au = bs
	af = bt
	ag = bu
	ah = bv
	ai = bw
	aj = bx
	goto f
ex:
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if k8 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = k8 - 1
	aH = d
	bq = h
	br = q
	bs = j
	bt = B
	bu = k
	bv = l
	bw = n
	bx = o
	goto n
ey:
	k9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	qZ = m.G0
	dk = qZ - 16
	m.G0 = dk
	aJ = *(*int64)(unsafe.Add(a, uint32(h)))
	if aJ&-4294967296 == -489626271744 {
		goto e8
	}
	if 18446743528248705023 < uint64(aJ) {
		bE = aJ
		goto s
	}
	a4 = base.F64_reinterpret_i64(aJ)
	e3 = 0
	if base.B2i32(base.F64_ge(a4, float64(-2.147483648e+09)) == e3)|base.B2i32(9218868437227405311 < uint64(aJ&9223372036854775807))|(base.B2i32(base.F64_le(a4, float64(2.147483647e+09)) == e3)|base.F64_ne(a4, base.F64_trunc(a4))) == e3 {
		goto e9
	}
	if base.F64_eq(a4, a4) != 0 {
		bE = aJ
		goto s
	}
	bE = 9221120237041090560
s:
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = bE
	m.StepsLeft = b - 1
	q1 = Fn1647(m, b6, k9, dk+8)
	a = m.M
	b = m.StepsLeft
	ld = q1
fa:
	m.G0 = dk + 16
	if ld != 0 {
		aH = d
		bq = h
		br = q
		bs = j
		bt = B
		bu = k
		bv = l
		bw = n
		bx = o
		goto n
	}
	ak = d
	by = k
	bz = l
	bA = n
	bB = o
	goto l
e8:
	la = base.I32_wrap_i64(aJ)
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	if q0&8 != 0 {
		bE = aJ
		goto s
	}
	lb = 0
	m.StepsLeft = b - 1
	lc = Fn6706(m, k9, la)
	a = m.M
	b = m.StepsLeft
	if lc == lb {
		ld = lb
		goto fa
	}
	bE = base.I64_extend_i32_u(lc) | -489626271744
	goto s
e9:
	bE = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a4)) | -541165879296
	goto s
ez:
	e4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = e4 + 12
	q2 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = d + 740
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = q2
	q3 = m.G0
	Z = q3 - 32
	m.G0 = Z
	e5 = d + 280
	q4 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e6 + 52
	q5 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	*(*int32)(unsafe.Add(a, uint32(e6)+52)) = Z + 8
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = q5
	dl = 0
	le = Z + 16
	m.StepsLeft = b - 1
	q6 = Fn6019(m, e5, le, dl, Z+24)
	a = m.M
	b = m.StepsLeft
	if q6 == dl {
		e8 = dl
		goto aA
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(j)))
	q8 = *(*int32)(unsafe.Add(a, uint32(e5)))
	lf = *(*int32)(unsafe.Add(a, uint32(q8)))
	aK = *(*int64)(unsafe.Add(a, uint32(h)))
	if aK&-4294967296 == -489626271744 {
		goto fb
	}
	if 18446743528248705023 < uint64(aK) {
		bF = aK
		goto t
	}
	a5 = base.F64_reinterpret_i64(aK)
	e7 = 0
	if base.B2i32(base.F64_ge(a5, float64(-2.147483648e+09)) == e7)|base.B2i32(9218868437227405311 < uint64(aK&9223372036854775807))|(base.B2i32(base.F64_le(a5, float64(2.147483647e+09)) == e7)|base.F64_ne(a5, base.F64_trunc(a5))) == e7 {
		goto fc
	}
	if base.F64_eq(a5, a5) != 0 {
		bF = aK
		goto t
	}
	bF = 9221120237041090560
t:
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = bF
	m.StepsLeft = b - 1
	ra = Fn1607(m, q7, lf, Z+24, le)
	a = m.M
	b = m.StepsLeft
	e8 = ra
aA:
	rb = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rc
	m.G0 = Z + 32
	rd = *(*int32)(unsafe.Add(a, uint32(d)+740))
	re = *(*int32)(unsafe.Add(a, uint32(d)+744))
	*(*int32)(unsafe.Add(a, uint32(rd))) = re
	if e8 != 0 {
		aH = d
		bq = h
		br = q
		bs = j
		bt = B
		bu = k
		bv = l
		bw = n
		bx = o
		goto n
	}
	ak = d
	by = k
	bz = l
	bA = n
	bB = o
	goto l
fb:
	lg = base.I32_wrap_i64(aK)
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	if q9&8 != 0 {
		bF = aK
		goto t
	}
	m.StepsLeft = b - 1
	lh = Fn6706(m, lf, lg)
	a = m.M
	b = m.StepsLeft
	if lh == 0 {
		e8 = dl
		goto aA
	}
	bF = base.I64_extend_i32_u(lh) | -489626271744
	goto t
fc:
	bF = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a5)) | -541165879296
	goto t
eA:
	e9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	rf = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = d + 740
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = e9 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = rf
	li = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if uint32(li) <= uint32(aZ) {
		dL = li
		goto x
	}
	lj = aZ << 3
	rg = *(*int32)(unsafe.Add(a, uint32(d)+416))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(lj+rg)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+703)) = uint8(rh)
	lk = d + 280
	ri = m.G0
	bk = ri - 32
	m.G0 = bk
	ll = d + 703
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	if rj == 1 {
		goto fd
	}
	nx = *(*int64)(unsafe.Add(a, uint32(h)))
	ny = nx & -4294967296
	if ny == -532575944704 {
		goto fe
	}
	if ny == -498216206336 {
		goto ff
	}
fg:
	rp = *(*int32)(unsafe.Add(a, uint32(lk)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 8412139
	m.StepsLeft = b - 1
	Fn11038(m, rq, 472, bk+16, 1)
	a = m.M
	b = m.StepsLeft
	fc = 0
aB:
	m.G0 = bk + 32
	if fc == 0 {
		goto eu
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if uint32(lt) <= uint32(aZ) {
		dL = lt
		goto x
	}
	ry = *(*int32)(unsafe.Add(a, uint32(d)+416))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+703)))
	*(*uint8)(unsafe.Add(a, uint32(ry+lj)+4)) = uint8(rz)
	rA = *(*int32)(unsafe.Add(a, uint32(d)+740))
	rB = *(*int32)(unsafe.Add(a, uint32(d)+744))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rB
	aH = d
	bq = h
	br = q
	bs = j
	bt = B
	bu = k
	bv = l
	bw = n
	bx = o
	goto n
fd:
	rk = *(*int32)(unsafe.Add(a, uint32(lk)))
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 8432673
	m.StepsLeft = b - 1
	Fn11038(m, rl, 472, bk, 1)
	a = m.M
	b = m.StepsLeft
	fc = 0
	goto aB
aC:
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if b8 != 0 {
		goto fh
	}
	nz = -532575944704
fi:
	*(*int64)(unsafe.Add(a, uint32(dm - -64))) = nz
	if b8 == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(b8&-1048576)))
	if H == 0 {
		goto o
	}
	ln = *(*int32)(unsafe.Add(a, uint32(H)+188))
	if ln != dm {
		goto T
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+192))
	if 7 <= uint32(b9) {
		goto fj
	}
	rs = *(*int32)(unsafe.Add(a, uint32(H)+196))
	lo = rs + b9
	if uint32(lo) < 6 {
		goto T
	}
	fa = lo
fk:
	lp = 6
	if uint32(lp) <= uint32(b9) {
		goto fl
	}
	fb = b9
fm:
	*(*int32)(unsafe.Add(a, uint32(H)+192)) = fb
	lq = 7
	if uint32(fa) <= uint32(lq) {
		goto fn
	}
	lr = fa
fo:
	*(*int32)(unsafe.Add(a, uint32(H)+196)) = lr - fb
fp:
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(ls)
	fc = ls
	goto aB
fe:
	b8 = 0
	goto aC
ff:
	lm = base.I32_wrap_i64(nx)
	rm = *(*int32)(unsafe.Add(a, uint32(lm)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	if ro == 25488168 {
		b8 = lm
		goto aC
	}
	goto fg
fh:
	nz = base.I64_extend_i32_u(b8) | -498216206336
	goto fi
fq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto fp
T:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if rt != 1 {
		goto o
	}
	ru = *(*int32)(unsafe.Add(a, uint32(dm&-1048576)))
	if ru != 0 {
		goto o
	}
	if ln != 0 {
		goto fr
	}
fs:
	*(*int64)(unsafe.Add(a, uint32(H)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(H)+188)) = dm
	rw = *(*int32)(unsafe.Add(a, uint32(H)+172))
	rx = *(*int32)(unsafe.Add(a, uint32(H)+184))
	if uint32(rw) < uint32(rx) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, H, 21)
	a = m.M
	b = m.StepsLeft
	goto o
fj:
	if b9 != 7 {
		goto T
	}
	rr = *(*int32)(unsafe.Add(a, uint32(H)+196))
	fa = rr + 7
	goto fk
fl:
	fb = lp
	goto fm
fn:
	lr = lq
	goto fo
fr:
	m.StepsLeft = b - 1
	rv = Fn1126(m, H+160, H+188)
	a = m.M
	b = m.StepsLeft
	if rv == 0 {
		goto fq
	}
	goto fs
eB:
	am = d + 280
	ca = 0
	rC = m.G0
	i = rC - 48
	m.G0 = i
	vV = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	nA = vV << 32
	if base.B2i32(nA == -541165879296)|base.B2i32(nA == -489626271744) == ca {
		goto ft
	}
	rF = *(*int32)(unsafe.Add(a, uint32(am)))
	fd = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = fd + 52
	rG = *(*int32)(unsafe.Add(a, uint32(fd)+52))
	*(*int32)(unsafe.Add(a, uint32(fd)+52)) = i + 24
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = rG
	fe = i + 32
	lu = i + 12
	m.StepsLeft = b - 1
	rH = Fn6019(m, am, fe, 0, lu)
	a = m.M
	b = m.StepsLeft
	if rH != 0 {
		goto fu
	}
	dx = i
	ma = d
	mb = h
	mc = q
	md = j
	me = ca
	mf = B
	mg = k
	mh = l
	mi = n
	mj = o
fv:
	sG = *(*int32)(unsafe.Add(a, uint32(dx)+24))
	sH = *(*int32)(unsafe.Add(a, uint32(dx)+28))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sH
	mk = dx
	fH = ma
	ml = mb
	mm = mc
	mn = md
	mo = me
	mp = mf
	fI = mg
	fJ = mh
	fK = mi
	fL = mj
fw:
	m.G0 = mk + 48
	if mo == 0 {
		ak = fH
		by = fI
		bz = fJ
		bA = fK
		bB = fL
		goto l
	}
	aH = fH
	bq = ml
	br = mm
	bs = mn
	bt = mp
	bu = fI
	bv = fJ
	bw = fK
	bx = fL
	goto n
ft:
	rD = *(*int32)(unsafe.Add(a, uint32(am)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 8527130
	m.StepsLeft = b - 1
	Fn11038(m, rE, 472, i, 1)
	a = m.M
	b = m.StepsLeft
	mk = i
	fH = d
	ml = h
	mm = q
	mn = j
	mo = ca
	mp = B
	fI = k
	fJ = l
	fK = n
	fL = o
	goto fw
fu:
	rI = *(*int32)(unsafe.Add(a, uint32(am)))
	ff = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(ff)+48))
	*(*int32)(unsafe.Add(a, uint32(ff)+48)) = lu
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ff + 48
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(am)))
	lv = *(*int32)(unsafe.Add(a, uint32(rK)))
	bl = i + 20
	dP = *(*int64)(unsafe.Add(a, uint32(h)))
	gb = dP & -4294967296
	if gb != -541165879296 {
		goto fx
	}
	lH = base.I32_wrap_i64(dP)
	if lH < 0 {
		goto aD
	}
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lH<<(uint(fm)%32) | fm
	cb = fm
I:
	if cb == 0 {
		aD = ca
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if dp&7 != 0 {
		dq = dp
		goto aE
	}
	lI = *(*int32)(unsafe.Add(a, uint32(q)))
	rS = *(*int32)(unsafe.Add(a, uint32(lI)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	if rU != 25377512 {
		dq = dp
		goto aE
	}
	rV = *(*int32)(unsafe.Add(a, uint32(am)))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	m.StepsLeft = b - 1
	Fn6985(m, i+40, lI, rW, dp)
	a = m.M
	b = m.StepsLeft
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if rX == 0 {
		goto fy
	}
	rY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dq = rY
aE:
	if dq&1 == 0 {
		goto aF
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	rZ = *(*int32)(unsafe.Add(a, uint32(K)))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	if r1 != 25358736 {
		goto aF
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(am)))
	lJ = *(*int32)(unsafe.Add(a, uint32(r2)))
	aC = 2
	V = int32(uint32(dq) >> 1)
	cc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	a1 = cc - 16
	r3 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if uint32(r3) <= uint32(V) {
		aa = aC
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if uint32(V) < uint32(a2) {
		goto fz
	}
fA:
	lK = *(*int32)(unsafe.Add(a, uint32(K)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+8))
	if lL&4 != 0 {
		aa = aC
		goto b
	}
	dr = V + 1
	fn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if uint32(V) < uint32(fn) {
		goto fB
	}
	if uint32(V) < 1000 {
		goto aG
	}
	if 268435452 < uint32(V) {
		aa = aC
		goto b
	}
	fo = int32(uint32(dr)>>3) - 1
	if uint32(fn) < uint32(fo) {
		aa = aC
		goto b
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if r6&128 != 0 {
		goto fC
	}
	if uint32(fo) <= uint32(a2) {
		goto u
	}
	aa = aC
b:
	switch aa {
	case 0:
		aD = ca
		goto j
	case 1:
		goto fD
	default:
	}
aF:
	sB = *(*int32)(unsafe.Add(a, uint32(am)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	m.StepsLeft = b - 1
	sD = Fn6838(m, sC, q, bl, fe, 1)
	a = m.M
	b = m.StepsLeft
	aD = sD
j:
	sE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	sF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sF
	dx = i
	ma = d
	mb = h
	mc = q
	md = j
	me = aD
	mf = B
	mg = k
	mh = l
	mi = n
	mj = o
	goto fv
aD:
	m.StepsLeft = b - 1
	rR = Fn6727(m, lv, h, bl)
	a = m.M
	b = m.StepsLeft
	cb = rR
	goto I
fE:
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.I32_wrap_i64(dP) | 4
	cb = 1
	goto I
fx:
	if gb == -485331304448 {
		goto fE
	}
	if gb != -489626271744 {
		goto aD
	}
	fg = base.I32_wrap_i64(dP)
	lw = *(*int32)(unsafe.Add(a, uint32(fg)))
	if lw&8 == 0 {
		goto fF
	}
	bm = lw
	bn = fg
fG:
	if bm&512 == 0 {
		fl = bn
		goto aH
	}
	if bm&2048 != 0 {
		goto fH
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if bm&64 != 0 {
		goto fI
	}
	a0 = rM
fJ:
	dn = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if bm&1024 != 0 {
		goto fK
	}
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	lC = (rP + 208) & 255
	if uint32(dn) < 2 {
		do = lC
		goto U
	}
	fj = a0 + 2
	lD = lC
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
	lE = lD*10 + (rQ+208)&255
	lF = fj + 2
	if uint32(lF) < uint32(a0+dn<<1) {
		fj = lF
		lD = lE
		goto fL
	}
	fk = lE
fM:
	if fk < 0 {
		fl = bn
		goto aH
	}
	do = fk
U:
	lG = 1
	fl = do<<(uint(lG)%32) | lG
aH:
	*(*int32)(unsafe.Add(a, uint32(bl))) = fl
	cb = 1
	goto I
fF:
	lx = 0
	m.StepsLeft = b - 1
	fh = Fn6706(m, lv, fg)
	a = m.M
	b = m.StepsLeft
	if fh == lx {
		cb = lx
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(fh)))
	bm = rL
	bn = fh
	goto fG
fH:
	do = int32(uint32(bm) >> 16)
	goto U
fI:
	a0 = bn + 8
	goto fJ
fK:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ly = (rN - 48) & 255
	if uint32(dn) < 2 {
		do = ly
		goto U
	}
	fi = a0 + 1
	lz = ly
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	lA = lz*10 + (rO-48)&255
	lB = fi + 1
	if uint32(lB) < uint32(a0+dn) {
		fi = lB
		lz = lA
		goto fN
	}
	fk = lA
	goto fM
fD:
	aD = 1
	goto j
fy:
	sp = *(*int32)(unsafe.Add(a, uint32(am)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	m.StepsLeft = b - 1
	cd = Fn5893(m, sq, q, bl, 7, i+40)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		aD = cd
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	sr = *(*int32)(unsafe.Add(a, uint32(dw)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+4))
	l4 = int32(uint32(ss)>>6) & 31
	if uint32(ae) < uint32(l4) {
		goto fO
	}
	st = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	l5 = st + (ae-l4)<<3
fP:
	gd = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gd
	if uint64(gd) < 18446743571198377984 {
		aD = cd
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gd)&-1048576)))
	if F == 0 {
		aD = cd
		goto j
	}
	fC = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(F)+188))
	fD = dw | 0
	if l6 != fD {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+192))
	if uint32(ae) < uint32(bp) {
		goto fQ
	}
	sv = *(*int32)(unsafe.Add(a, uint32(F)+196))
	l8 = sv + bp
	if uint32(l8) < uint32(ae) {
		goto V
	}
	fE = ae + fC
	fF = l8
fR:
	if uint32(ae) < uint32(bp) {
		goto fS
	}
	fG = bp
fT:
	*(*int32)(unsafe.Add(a, uint32(F)+192)) = fG
	if uint32(fE) < uint32(fF) {
		goto fU
	}
	l9 = fE
fV:
	*(*int32)(unsafe.Add(a, uint32(F)+196)) = l9 - fG
fW:
	aD = cd
	goto j
fz:
	nB = *(*int64)(unsafe.Add(a, uint32(cc+V<<3)))
	nC = nB & -4294967296
	if base.B2i32(base.I32_wrap_i64(nB) != 1)&base.B2i32(nC == -506806140928) != 0 {
		goto K
	}
	if nC != -506806140928 {
		aa = aC
		goto b
	}
	goto fA
W:
	sh = *(*int32)(unsafe.Add(a, uint32(fv)))
	gc = *(*int64)(unsafe.Add(a, uint32(fe)))
	*(*int64)(unsafe.Add(a, uint32(fw+V<<3))) = gc
	fx = 1
	if uint64(gc) < 18446743571198377984 {
		aa = fx
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gc)&-1048576)))
	if E == 0 {
		aa = fx
		goto b
	}
	dv = 1
	a3 = int32(uint32(sh)>>21) + V
	lX = *(*int32)(unsafe.Add(a, uint32(E)+188))
	fy = K | dv
	if lX != fy {
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)+192))
	if uint32(a3) < uint32(bo) {
		goto fX
	}
	sj = *(*int32)(unsafe.Add(a, uint32(E)+196))
	lZ = sj + bo
	if uint32(lZ) < uint32(a3) {
		goto X
	}
	fz = a3 + dv
	fA = lZ
fY:
	if uint32(a3) < uint32(bo) {
		goto fZ
	}
	fB = bo
f0:
	*(*int32)(unsafe.Add(a, uint32(E)+192)) = fB
	if uint32(fz) < uint32(fA) {
		goto f1
	}
	l3 = fz
f2:
	*(*int32)(unsafe.Add(a, uint32(E)+196)) = l3 - fB
f3:
	aa = fx
	goto b
aI:
	fu = lT
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(fu))) = -506806140927
	lU = fu + 8
	lV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if lU != lV+dr<<3 {
		fu = lU
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(lV-12))) = dr
	lW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fv = lW - 16
	fw = lW
	goto W
fB:
	if uint32(V) < uint32(a2) {
		fv = a1
		fw = cc
		goto W
	}
	if uint32(a2) < uint32(V) {
		goto f5
	}
	lM = cc
f6:
	lT = lM + a2<<3
	goto aI
f5:
	r4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = r4 | 128
	r5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lM = r5
	goto f6
u:
	lR = 0
	m.StepsLeft = b - 1
	se = Fn6989(m, K, lJ, dr)
	a = m.M
	b = m.StepsLeft
	if se == lR {
		aa = lR
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	du = fs - 16
	ft = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if uint32(V) < uint32(ft) {
		fv = du
		fw = fs
		goto W
	}
	if uint32(ft) < uint32(V) {
		goto f7
	}
	lS = fs
f8:
	lT = lS + ft<<3
	goto aI
aG:
	if base.B2i32(lL&16384 == 0)|fn != 0 {
		goto u
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(lK)))
	ds = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(r8+56)))
	r9 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if r9 != K {
		goto f9
	}
	fr = ds + 1140
aJ:
	sd = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if sd != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6407(m, lJ, K)
	a = m.M
	b = m.StepsLeft
	goto u
fC:
	if a2 == 0 {
		aa = aC
		goto b
	}
	lN = a2
	fp = cc
	fq = fo
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = *(*int64)(unsafe.Add(a, uint32(fp)))
	nE = nD & -4294967296
	if base.B2i32(base.I32_wrap_i64(nD) != 1)&base.B2i32(nE == -506806140928) != 0 {
		goto K
	}
	if nE != -506806140928 {
		goto gb
	}
	lP = fq
gc:
	lQ = lN - 1
	if lQ != 0 {
		lN = lQ
		fp = fp + 8
		fq = lP
		goto ga
	}
	aa = aC
	goto b
gb:
	lO = fq - 1
	if lO == 0 {
		goto aG
	}
	lP = lO
	goto gc
gd:
	fr = ds + 1148
	goto aJ
f9:
	sa = *(*int32)(unsafe.Add(a, uint32(dt)+32))
	if sa != 0 {
		goto ge
	}
gf:
	sc = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	if K != sc {
		goto u
	}
	fr = ds + 1156
	goto aJ
ge:
	sb = *(*int32)(unsafe.Add(a, uint32(dt)+36))
	if K == sb {
		goto gd
	}
	goto gf
f7:
	sf = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = sf | 128
	sg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lS = sg
	goto f8
X:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if sk != 1 {
		goto Y
	}
	sl = *(*int32)(unsafe.Add(a, uint32(fy&-1048576)))
	if sl != 0 {
		goto Y
	}
	if lX != 0 {
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, uint32(E)+196)) = dv
	*(*int32)(unsafe.Add(a, uint32(E)+192)) = a3
	*(*int32)(unsafe.Add(a, uint32(E)+188)) = fy
	sn = *(*int32)(unsafe.Add(a, uint32(E)+172))
	so = *(*int32)(unsafe.Add(a, uint32(E)+184))
	if uint32(sn) < uint32(so) {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3388(m, E, 21)
	a = m.M
	b = m.StepsLeft
Y:
	goto f3
fX:
	lY = a3 + dv
	if uint32(lY) < uint32(bo) {
		goto X
	}
	si = *(*int32)(unsafe.Add(a, uint32(E)+196))
	fz = lY
	fA = si + bo
	goto fY
fZ:
	fB = a3
	goto f0
f1:
	l3 = fA
	goto f2
gi:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	m.StepsLeft = b - 1
	sm = Fn1126(m, E+160, E+188)
	a = m.M
	b = m.StepsLeft
	if sm == 0 {
		goto gi
	}
	goto gh
fO:
	l5 = dw + ae<<3 + 16
	goto fP
V:
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	if sw != 1 {
		goto Z
	}
	sx = *(*int32)(unsafe.Add(a, uint32(fD&-1048576)))
	if sx != 0 {
		goto Z
	}
	if l6 != 0 {
		goto gj
	}
gk:
	*(*int32)(unsafe.Add(a, uint32(F)+196)) = fC
	*(*int32)(unsafe.Add(a, uint32(F)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+188)) = fD
	sz = *(*int32)(unsafe.Add(a, uint32(F)+172))
	sA = *(*int32)(unsafe.Add(a, uint32(F)+184))
	if uint32(sz) < uint32(sA) {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn3388(m, F, 21)
	a = m.M
	b = m.StepsLeft
Z:
	goto fW
fQ:
	l7 = ae + fC
	if uint32(l7) < uint32(bp) {
		goto V
	}
	su = *(*int32)(unsafe.Add(a, uint32(F)+196))
	fE = l7
	fF = su + bp
	goto fR
fS:
	fG = ae
	goto fT
fU:
	l9 = fF
	goto fV
gl:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	m.StepsLeft = b - 1
	sy = Fn1126(m, F+160, F+188)
	a = m.M
	b = m.StepsLeft
	if sy == 0 {
		goto gl
	}
	goto gk
aK:
	m.G0 = e + 144
	if mS == 0 {
		goto et
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d)+420))
	if uint32(mT) <= uint32(aZ) {
		goto er
	}
	ur = *(*int32)(unsafe.Add(a, uint32(d)+416))
	us = int32(*(*uint8)(unsafe.Add(a, uint32(d)+703)))
	*(*uint8)(unsafe.Add(a, uint32(ur+mr)+4)) = uint8(us)
	ut = *(*int32)(unsafe.Add(a, uint32(d)+740))
	uu = *(*int32)(unsafe.Add(a, uint32(d)+744))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uu
	aH = d
	bq = h
	br = q
	bs = j
	bt = B
	bu = k
	bv = l
	bw = n
	bx = o
	goto n
eC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8426572
	m.StepsLeft = b - 1
	Fn11038(m, W, 472, e, 1)
	a = m.M
	b = m.StepsLeft
	mS = an
	goto aK
e:
	un = *(*int32)(unsafe.Add(a, uint32(e)+112))
	uo = *(*int32)(unsafe.Add(a, uint32(e)+116))
	*(*int32)(unsafe.Add(a, uint32(un))) = uo
	up = *(*int32)(unsafe.Add(a, uint32(e)+128))
	uq = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(up))) = uq
	mS = ar
	goto aK
aL:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	if sT != 0 {
		goto gm
	}
	vW = int64(*(*uint32)(unsafe.Add(a, uint32(h)+4)))
	if vW<<32 == -532575944704 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 8426656
	m.StepsLeft = b - 1
	Fn11038(m, W, 472, e+80, 1)
	a = m.M
	b = m.StepsLeft
	ar = an
	goto e
eD:
	if nG|4294967296 != -502511173632 {
		my = 0
		*(*int32)(unsafe.Add(a, uint32(aE)+9)) = my
		sS = 1
		*(*uint8)(unsafe.Add(a, uint32(aE)+8)) = uint8(sS)
		*(*int64)(unsafe.Add(a, uint32(aE))) = ge
		*(*int32)(unsafe.Add(a, uint32(aE)+12)) = my
		goto aL
	}
	nH = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = nH
	*(*int64)(unsafe.Add(a, uint32(aE))) = nH
	goto aL
h:
	nJ = *(*int64)(unsafe.Add(a, uint32(e)+136))
	nK = nJ & -4294967296
	tr = *(*int32)(unsafe.Add(a, uint32(j)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	if tu == 25511744 {
		goto gn
	}
	if nK == -532575944704 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 8456028
	m.StepsLeft = b - 1
	Fn11038(m, W, 472, e - -64, 1)
	a = m.M
	b = m.StepsLeft
	ar = an
	goto e
gm:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	mz = dz - -64
	nI = *(*int64)(unsafe.Add(a, uint32(mz)))
	if uint64(nI) < 18446743571198377984 {
		goto v
	}
	ce = base.I32_wrap_i64(nI)
	dA = ce & -1048576
	sU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if sU != 0 {
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	sV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fN)+8))))
	if sV == 0 {
		goto v
	}
	sW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dA+int32(uint32(ce)>>6)&16380-192)))))
	if int32(uint32(sW)>>(uint(int32(uint32(ce)>>3))%32))&1 != 0 {
		goto v
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+16)))
	if sX == 1 {
		goto gp
	}
gq:
	s2 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce&-4096)+4)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, s2, ce, s4)
	a = m.M
	b = m.StepsLeft
v:
	gf = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(mz))) = gf
	if uint64(gf) < 18446743571198377984 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gf)&-1048576)))
	if w == 0 {
		goto h
	}
	mA = *(*int32)(unsafe.Add(a, uint32(w)+188))
	if mA != dz {
		goto aa
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+192))
	if 7 <= uint32(cf) {
		goto gr
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(w)+196))
	mB = s6 + cf
	if uint32(mB) < 6 {
		goto aa
	}
	fO = mB
gs:
	mC = 6
	if uint32(mC) <= uint32(cf) {
		goto gt
	}
	fP = cf
gu:
	*(*int32)(unsafe.Add(a, uint32(w)+192)) = fP
	mD = 7
	if uint32(fO) <= uint32(mD) {
		goto gv
	}
	mE = fO
gw:
	*(*int32)(unsafe.Add(a, uint32(w)+196)) = mE - fP
	goto h
gp:
	sY = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+68))
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0+172)))
	if sZ != s1 {
		goto v
	}
	goto gq
aa:
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if s7 != 1 {
		goto h
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(dz&-1048576)))
	if s8 != 0 {
		goto h
	}
	if mA != 0 {
		goto gx
	}
gy:
	*(*int64)(unsafe.Add(a, uint32(w)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(w)+188)) = dz
	ta = *(*int32)(unsafe.Add(a, uint32(w)+172))
	tb = *(*int32)(unsafe.Add(a, uint32(w)+184))
	if uint32(ta) < uint32(tb) {
		goto h
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+272)))
	if tc == 0 {
		goto gz
	}
gA:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+256))
	mG = *(*int32)(unsafe.Add(a, uint32(ao)+144))
	tf = *(*int32)(unsafe.Add(a, uint32(mG)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+968))
	if tg == 3 {
		goto aN
	}
	th = *(*int32)(unsafe.Add(a, uint32(ao)+204))
	if th != 99 {
		goto aN
	}
	ti = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao)+208)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	fQ = tj - 1
	mH = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if uint32(mH) <= uint32(fQ) {
		goto gB
	}
	tk = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	tl = *(*int32)(unsafe.Add(a, uint32(tk+fQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(ao)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(ao))) = tl - -1048576
	tm = *(*int32)(unsafe.Add(a, uint32(mG)))
	fR = *(*int32)(unsafe.Add(a, uint32(tm)+68))
	tn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fR)+1260)), base.Ui32(int32(1))))
	to = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fR)+1276)), uint32(to))
	m.StepsLeft = b - 1
	Fn7353(m, fR)
	a = m.M
	b = m.StepsLeft
aN:
	goto h
gr:
	if cf != 7 {
		goto aa
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(w)+196))
	fO = s5 + 7
	goto gs
gt:
	fP = mC
	goto gu
gv:
	mE = mD
	goto gw
gC:
	tp = m.G0
	aF = tp - 1056
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 8579281
	fS = aF + 32
	m.StepsLeft = b - 1
	Fn3720(m, fS, 8452071, aF+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aF))) = fS
	tq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, tq, 8631474, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = fS
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	m.StepsLeft = b - 1
	s9 = Fn1126(m, w+160, w+188)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		goto gC
	}
	goto gy
gz:
	mF = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+272)) = uint8(mF)
	td = *(*int32)(unsafe.Add(a, uint32(w)+252))
	te = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(td)+2284)), base.Ui32(mF)))
	goto gA
gB:
	m.StepsLeft = b - 1
	Fn10874(m, fQ, mH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	nL = *(*int64)(unsafe.Add(a, uint32(e)+120))
	nM = nL & -4294967296
	if nM != -532575944704 {
		goto gD
	}
gE:
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(mR)
	ar = mR
	goto e
gF:
	ty = *(*int32)(unsafe.Add(a, uint32(dy)))
	dB = *(*int32)(unsafe.Add(a, uint32(ty)))
	tz = *(*int32)(unsafe.Add(a, uint32(W)+112))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[7])))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+500))
	tC = m.G0
	mI = 16
	ap = tC - mI
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = tB
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dB + 48
	tD = *(*int32)(unsafe.Add(a, uint32(dB)+48))
	*(*int32)(unsafe.Add(a, uint32(dB)+48)) = ap + 4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = tD
	m.StepsLeft = b - 1
	tE = Fn6838(m, dB, j, ap+12, mu, 0)
	a = m.M
	b = m.StepsLeft
	tF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tG
	m.G0 = ap + mI
	if tE == 0 {
		ar = an
		goto e
	}
	goto aM
gn:
	if nK == -498216206336 {
		goto gG
	}
gH:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8398724
	m.StepsLeft = b - 1
	Fn11038(m, W, 472, e+48, 1)
	a = m.M
	b = m.StepsLeft
	ar = an
	goto e
gG:
	tv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(nJ))))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	if tx == 25358736 {
		goto gF
	}
	goto gH
gI:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8426617
	m.StepsLeft = b - 1
	Fn11038(m, W, 472, e+16, 1)
	a = m.M
	b = m.StepsLeft
	ar = an
	goto e
gJ:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8426617
	m.StepsLeft = b - 1
	Fn11038(m, W, 472, e+32, 1)
	a = m.M
	b = m.StepsLeft
	ul = *(*int32)(unsafe.Add(a, uint32(e)+96))
	um = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(ul))) = um
	ar = an
	goto e
gD:
	if nM != -498216206336 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = W + 12
	tH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = e + 96
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = tH
	mJ = base.I32_wrap_i64(nL)
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = mJ
	tI = *(*int32)(unsafe.Add(a, uint32(mJ)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if tK != 25488168 {
		goto gJ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	mK = dC + 16
	nN = *(*int64)(unsafe.Add(a, uint32(mK)))
	if uint64(nN) < 18446743571198377984 {
		goto w
	}
	cg = base.I32_wrap_i64(nN)
	dD = cg & -1048576
	tL = *(*int32)(unsafe.Add(a, uint32(dD)))
	if tL != 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(dD)+32))
	tM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fT)+8))))
	if tM == 0 {
		goto w
	}
	tN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD+int32(uint32(cg)>>6)&16380-192)))))
	if int32(uint32(tN)>>(uint(int32(uint32(cg)>>3))%32))&1 != 0 {
		goto w
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+16)))
	if tO == 1 {
		goto gK
	}
gL:
	tT = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(cg&-4096)+4)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, tT, cg, tV)
	a = m.M
	b = m.StepsLeft
w:
	gg = *(*int64)(unsafe.Add(a, uint32(mw)))
	*(*int64)(unsafe.Add(a, uint32(mK))) = gg
	if uint64(gg) < 18446743571198377984 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gg)&-1048576)))
	if x == 0 {
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(x)+188))
	if mL != dC {
		goto gM
	}
	tW = *(*int32)(unsafe.Add(a, uint32(x)+192))
	switch tW {
	case 0:
		goto gN
	case 1:
		goto gO
	default:
	}
gM:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if tZ != 1 {
		goto i
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(dC&-1048576)))
	if t0 != 0 {
		goto i
	}
	if mL != 0 {
		goto gP
	}
gQ:
	*(*int64)(unsafe.Add(a, uint32(x)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = dC
	t2 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	t3 = *(*int32)(unsafe.Add(a, uint32(x)+184))
	if uint32(t2) < uint32(t3) {
		goto i
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+272)))
	if t4 == 0 {
		goto gR
	}
gS:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+256))
	mP = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	t7 = *(*int32)(unsafe.Add(a, uint32(mP)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+968))
	if t8 == 3 {
		goto i
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aq)+204))
	if t9 != 99 {
		goto i
	}
	ua = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq)+208)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	fV = ub - 1
	mQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if uint32(mQ) <= uint32(fV) {
		goto gT
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ud = *(*int32)(unsafe.Add(a, uint32(uc+fV<<2)))
	*(*int32)(unsafe.Add(a, uint32(aq)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(aq))) = ud - -1048576
	ue = *(*int32)(unsafe.Add(a, uint32(mP)))
	fW = *(*int32)(unsafe.Add(a, uint32(ue)+68))
	uf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fW)+1260)), base.Ui32(int32(1))))
	ug = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fW)+1276)), uint32(ug))
	m.StepsLeft = b - 1
	Fn7353(m, fW)
	a = m.M
	b = m.StepsLeft
i:
	uj = *(*int32)(unsafe.Add(a, uint32(e)+96))
	uk = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(uj))) = uk
	goto gE
gK:
	tP = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+68))
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR+172)))
	if tQ != tS {
		goto w
	}
	goto gL
aO:
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = 0
	mM = 1
	if uint32(fU) <= uint32(mM) {
		goto gU
	}
	mN = fU
gV:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = mN
	goto i
gN:
	tY = *(*int32)(unsafe.Add(a, uint32(x)+196))
	fU = tY
	goto aO
gO:
	tX = *(*int32)(unsafe.Add(a, uint32(x)+196))
	fU = tX + 1
	goto aO
gU:
	mN = mM
	goto gV
gW:
	uh = m.G0
	aG = uh - 1056
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 8579281
	fX = aG + 32
	m.StepsLeft = b - 1
	Fn3720(m, fX, 8452071, aG+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aG))) = fX
	ui = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, ui, 8631474, aG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = fX
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	m.StepsLeft = b - 1
	t1 = Fn1126(m, x+160, x+188)
	a = m.M
	b = m.StepsLeft
	if t1 == 0 {
		goto gW
	}
	goto gQ
gR:
	mO = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+272)) = uint8(mO)
	t5 = *(*int32)(unsafe.Add(a, uint32(x)+252))
	t6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t5)+2284)), base.Ui32(mO)))
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn10874(m, fV, mQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	uV = *(*int32)(unsafe.Add(a, uint32(Y)+280))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = 8523430
	m.StepsLeft = b - 1
	Fn11038(m, uW, 472, Y+48, 1)
	a = m.M
	b = m.StepsLeft
	f = Y
	r = 0
	s = dE
	t = dF
	u = dG
	v = dH
	goto a
gX:
	uT = *(*int32)(unsafe.Add(a, uint32(Y)+656))
	uU = *(*int32)(unsafe.Add(a, uint32(Y)+660))
	if uT != uU {
		goto S
	}
	f = Y
	r = 1
	s = dE
	t = dF
	u = dG
	v = dH
	goto a
es:
	mV = fZ + 4
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	uI = *(*int32)(unsafe.Add(a, uint32(mW)+8))
	if uI != 0 {
		goto gY
	}
	goto J
gZ:
	if base.B2i32(uL != uN)|base.B2i32(uO != uP) != 0 {
		goto S
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+668)))
	if uQ != 0 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	mX = *(*int32)(unsafe.Add(a, uint32(fY)))
	uJ = *(*int32)(unsafe.Add(a, uint32(mX)+8))
	if uJ == 0 {
		goto J
	}
	uK = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = *(*int32)(unsafe.Add(a, uint32(mV)+16))
	uP = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	goto gZ
ac:
	m6 = 8
	m7 = m1 - m6
	if m7 != 0 {
		ci = ci + m6
		m1 = m7
		goto ba
	}
	goto M
bb:
	dI = m2
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = 8
	vX = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(dI-m3))) = vX
	m4 = dI + m3
	u3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[0])))
	if uint32(m4) < uint32(u3+m5<<3) {
		dI = m4
		goto g0
	}
	f1 = m5
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1062(m, m8)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	u9 = m.G1
	bD = f2
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if aI == 0 {
		goto p
	}
	dK = aI & -1048576
	na = *(*int32)(unsafe.Add(a, uint32(dK)))
	if na == 0 {
		goto g2
	}
	cj = na
g3:
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bD
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+273)))
	if vj != 1 {
		goto p
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cj)+156))
	if vk == bD {
		goto g4
	}
	m.StepsLeft = b - 1
	Fn1413(m, cj+128, dJ+12)
	a = m.M
	b = m.StepsLeft
p:
	nd = bD + 8
	if uint32(nd) < uint32(f2+m9<<3) {
		bD = nd
		goto g1
	}
	vl = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	f5 = vl
	goto bg
g2:
	f3 = *(*int32)(unsafe.Add(a, uint32(dK)+32))
	va = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f3)+8))))
	if va == 0 {
		goto p
	}
	vb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dK+int32(uint32(aI)>>6)&16380-192)))))
	if int32(uint32(vb)>>(uint(int32(uint32(aI)>>3))%32))&1 != 0 {
		f4 = aI
		goto aP
	}
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+16)))
	if vc == 1 {
		goto g5
	}
g6:
	vg = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(aI&-4096)+4)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, vg, aI, vi)
	a = m.M
	b = m.StepsLeft
	nb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if nb == 0 {
		goto p
	}
	f4 = nb
aP:
	nc = *(*int32)(unsafe.Add(a, uint32(f4&-1048576)))
	if nc == 0 {
		goto p
	}
	cj = nc
	goto g3
g5:
	vd = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+68))
	vf = *(*int32)(unsafe.Add(a, uint32(u9+172)))
	if ve != vf {
		f4 = aI
		goto aP
	}
	goto g6
g4:
	*(*int32)(unsafe.Add(a, uint32(cj)+156)) = 0
	goto p
bh:
	m.StepsLeft = b - 1
	Fn1062(m, f5)
	a = m.M
	b = m.StepsLeft
	goto bi
}
func Fn3026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, p4, c, p5, p6, R, hT, aP, hU, hV, p7, dU, hW, p8, hX, p9 int32
	var qa, hY, bc, dV, S, dW, hZ, qb, h0, qc, dX, qd, qe, qf, bd, h1 int32
	var h2, h3, i, qg, bI, qh, qi, qj, qk, ql, bJ, qm, h4, qn, qo, dY int32
	var aD, qp, qq, qr, qs, qt, qu, h5, h6, dZ, bK, h7, bL, be, h8, qv int32
	var qw, qx, bM, h9, ia, d0, qy, d1, ib, bf, ic, qz, qA, qB, bN, id int32
	var qC, qD, qE, aQ, qF, qG, bO, qH, qI, ie, al, j, qJ, bP, qK, qL int32
	var qM, qN, qO, bQ, qP, s, qQ, qR, ig, as, e, qS, d, E, qT, d2 int32
	var qU, d3, qV, qW, qX, qY, qZ, bR, q0, q1, q2, q3, q4, bS, q5, ih int32
	var bT, ii, q6, bU, q7, bV, q8, ij, q9, ra, k, bg, T, aR, bh, ik int32
	var d4, rb, d5, il, bW, im, d6, d7, bX, d8, d9, in, io, rc, ip, iq int32
	var ir, is, ea, it, eb, ec, iu, iv, iw, ed, ix, ee, bY, bZ, b0, b1 int32
	var iy, b2, iz, iA, iB, iC, iD, iE, ef, eg, eh, ei, ej, ek, b3, b4 int32
	var iF, iG, iH, el, em, en, iI, rd, U, bi, iJ, iK, eo, re, rf, rg int32
	var iL, rh, ri, rj, rk, iM, rl, rm, iN, at, ep, rn, ro, eq, rp, rq int32
	var iO, rr, er, es, bj, b5, rs, rt, et, ru, rv, rw, rx, ry, b6, rz int32
	var iP, aS, iQ, rA, rB, rC, iR, rD, eu, rE, b7, l, bk, V, aT, bl int32
	var iS, ev, rF, ew, iT, b8, iU, ex, ey, b9, ez, eA, iV, iW, rG, iX int32
	var iY, iZ, i0, eB, i1, eC, eD, i2, i3, i4, eE, i5, eF, ca, cb, cc int32
	var cd, i6, ce, i7, i8, i9, ja, jb, jc, eG, eH, eI, eJ, eK, eL, cf int32
	var cg, jd, je, jf, eM, eN, eO, jg, rH, eP, rI, eQ, t, eR, jh, eS int32
	var ji, eT, jj, eU, jk, jl, rJ, eV, jm, eW, eX, aE, rK, jn, jo, eY int32
	var jp, eZ, jq, rL, jr, rM, js, aU, ch, e0, h, rN, rO, rP, n, bm int32
	var W, aV, bn, jt, e1, rQ, e2, ju, ci, jv, e3, e4, cj, e5, e6, jw int32
	var jx, rR, jy, jz, jA, jB, e7, jC, e8, e9, jD, jE, jF, fa, jG, fb int32
	var ck, cl, cm, cn, jH, co, jI, jJ, jK, jL, jM, jN, fc, fd, fe, ff int32
	var fg, fh, cp, cq, jO, jP, jQ, fi, fj, fk, jR, rS, bo, cr, jS, jT int32
	var rT, rU, rV, jU, rW, fl, rX, o, bp, X, aW, bq, jV, fm, rY, fn int32
	var jW, cs, jX, fo, fp, ct, fq, fr, jY, jZ, rZ, j0, j1, j2, j3, fs int32
	var j4, ft, fu, j5, j6, j7, fv, j8, fw, cu, cv, cw, cx, j9, cy, ka int32
	var kb, kc, kd, ke, kf, fx, fy, fz, fA, fB, fC, cz, cA, kg, kh, ki int32
	var fD, fE, fF, kj, r0, r1, r2, kk, kl, r3, r4, cB, r5, r6, r7, r8 int32
	var km, fG, kn, r9, sa, sb, sc, aF, fH, sd, ko, kp, kq, kr, ks, se int32
	var kt, sf, sg, sh, ku, si, sj, kv, kw, kx, ky, cC, cD, kz, kA, sk int32
	var kB, kC, kD, sl, kE, fI, sm, sn, so, kF, fJ, sp, sq, sr, ss, kG int32
	var kH, st, su, sv, cE, kI, sw, sx, sy, sz, sA, kJ, sB, sC, sD, sE int32
	var kK, kL, sF, sG, kM, sH, sI, fK, sJ, fL, fM, kN, sK, kO, sL, sM int32
	var sN, O, kP, kQ, kR, kS, fN, sO, br, fO, kT, kU, fP, kV, kW, fQ int32
	var sP, fR, sQ, cF, kX, sR, kY, sS, fS, fT, kZ, cG, cH, k0, k1, cI int32
	var k2, sT, k3, sU, sV, k4, fU, fV, cJ, cK, k5, k6, k7, sW, k8, k9 int32
	var la, fW, bs, sX, lb, sY, cL, sZ, lc, cM, ld, le, lf, s0, fX, lg int32
	var fY, s1, s2, s3, s4, lh, fZ, s5, cN, s6, s7, cO, s8, li, lj, s9 int32
	var am, lk, ll, lm, aG, ar, ln, lo, ta, f0, tb, tc, lp, td, f1, f2 int32
	var cP, aX, te, F, tf, lq, lr, tg, ls, th, ti, f3, lt, tj, tk, tl int32
	var tm, tn, lu, to, tp, tq, f4, f5, tr, aH, lv, bt, lw, f6, aY, ts int32
	var G, tt, lx, ly, tu, lz, tv, tw, f7, lA, tx, ty, tz, tA, tB, lB int32
	var tC, tD, tE, f8, f9, tF, aI, lC, ga, lD, tG, gb, lE, lF, lG, lH int32
	var lI, lJ, H, gc, lK, tH, tI, tJ, q, v, lL, bu, Y, gd, lM, tK int32
	var tL, tM, tN, tO, lN, tP, tQ, lO, tR, Z, ge, lP, tS, tT, tU, tV int32
	var tW, lQ, tX, tY, tZ, gf, t0, aa, gg, lR, t1, t2, t3, t4, t5, lS int32
	var t6, lT, t7, gh, t8, I, gi, lU, t9, ua, ub, uc, ud, lV, ue, lW int32
	var uf, ug, uh, gj, ui, an, r, uj, gk, uk, ul, lX, cQ, um, un, uo int32
	var up, uq, ur, lY, lZ, us, ut, bv, uu, l4, uv, uw, ux, uy, uz, uA int32
	var cR, ab, gl, l5, uB, uC, uD, uE, uF, l6, uG, uH, uI, gm, uJ, uK int32
	var uL, g, l7, uM, bw, uN, uO, l8, cS, uP, uQ, uR, uS, uT, uU, uV int32
	var uW, gn, cT, uX, cU, l9, ma, uY, cV, mb, mc, gp, cW, md, me, uZ int32
	var mf, u0, mg, u1, u2, cX, u3, u4, u5, u6, cY, w, u7, cZ, mh, u8 int32
	var u9, va, vb, vc, mi, vd, ve, vf, vg, mj, vh, vi, mk, vj, vk, gq int32
	var vl, gr, J, gs, ml, vm, vn, vo, vp, vq, mm, vr, mn, vs, mo, vt int32
	var vu, vv, gt, vw, gu, x, mp, c0, mq, vx, vy, vz, vA, vB, mr, vC int32
	var vD, vE, vF, ms, vG, vH, mt, vI, vJ, gv, vK, gw, vL, au, vM, vN int32
	var mu, c1, vO, vP, vQ, vR, vS, vT, c2, mv, vU, c3, mw, mx, vV, c4 int32
	var my, mz, gx, c5, mA, mB, c6, mC, gy, c7, mD, mE, vW, c8, mF, mG int32
	var gz, c9, mH, mI, da, y, vX, db, mJ, vY, vZ, v0, v1, v2, mK, v3 int32
	var v4, v5, v6, mL, v7, v8, mM, v9, wa, gA, wb, gB, z, wc, dc, mN int32
	var wd, we, wf, wg, wh, mO, wi, wj, wk, wl, mP, wm, wn, mQ, wo, wp int32
	var gC, wq, gD, p, wr, mR, dd, ws, wt, wu, wv, ww, wx, wy, wz, mS int32
	var wA, mT, wB, mU, wC, wD, gE, wE, mV, mW, wF, bx, mX, aJ, mY, wG int32
	var wH, wI, wJ, wK, mZ, m0, aK, wL, wM, de, wN, wO, wP, wQ, wR, df int32
	var wS, m1, wT, wU, m2, aL, wV, wW, wX, wY, wZ, aZ, ao, w0, m3, w1 int32
	var w2, gF, dg, m4, w3, m5, dh, gG, m6, w4, m7, w5, w6, m8, w7, ap int32
	var w8, w9, xa, ac, xb, m9, xc, xd, xe, di, na, a0, nb, xf, xg, nc int32
	var dj, xh, xi, xj, xk, xl, xm, xn, nd, dk, xo, xp, xq, xr, xs, xt int32
	var xu, xv, xw, dl, ne, a1, nf, xx, xy, ng, dm, xz, xA, xB, xC, xD int32
	var xE, nh, dn, xF, xG, xH, xI, xJ, xK, f, ni, P, nj, xL, nk, do int32
	var nl, xM, xN, xO, nm, xP, xQ, xR, gH, xS, xT, nn, no, xU, xV, gI int32
	var ad, gJ, np, xW, xX, xY, xZ, x0, nq, x1, x2, x3, gK, x4, nr, x5 int32
	var Q, x6, x7, ns, dp, nt, x8, x9, ya, nu, yb, yc, yd, gL, ye, yf int32
	var nv, nw, yg, yh, gM, ae, gN, nx, yi, yj, yk, ny, yl, ym, yn, gO int32
	var yo, aq, gP, nz, yp, yq, yr, nA, ys, yt, nB, yu, af, gQ, nC, yv int32
	var yw, yx, nD, yy, yz, yA, gR, yB, nE, yC, yD, yE, yF, gS, gT, yG int32
	var yH, by, gU, nF, yI, yJ, yK, yL, yM, K, ag, gV, nG, yN, yO, yP int32
	var yQ, yR, nH, yS, yT, yU, gW, yV, av, gX, gY, aw, bz, a2, yW, yX int32
	var bA, nI, nJ, dq, nK, gZ, g0, nL, nM, nN, nO, yY, nP, nQ, nR, nS int32
	var g1, g2, g3, nT, yZ, nU, nV, nW, dr, nX, y0, nY, nZ, n0, n1, n2 int32
	var g4, n3, y1, n4, y2, n5, y3, y4, n6, n7, y5, y6, bB, n8, y7, L int32
	var n9, oa, ds, ob, oc, y8, od, dt, oe, ax, bC, g5, a3, y9, za, bD int32
	var g6, of, g7, g8, og, oh, oi, oj, zb, ok, ol, om, on, g9, ha, hb int32
	var oo, zc, op, oq, or, du, os, zd, ot, ou, ov, ow, ox, hc, oy, ze int32
	var oz, zf, oA, zg, zh, dv, zi, dw, oB, bE, hd, oC, zj, zk, zl, zm int32
	var zn, oD, zo, zp, zq, he, zr, ah, zs, hf, oE, zt, zu, zv, zw, zx int32
	var oF, zy, oG, zz, zA, zB, hg, zC, a4, hh, oH, zD, zE, zF, oI, zG int32
	var zH, zI, hi, zJ, hj, oJ, zK, zL, zM, oK, zN, zO, zP, hk, zQ, zR int32
	var oL, dx, oM, zS, zT, zU, oN, zV, zW, zX, hl, zY, zZ, oO, oP, hm int32
	var z0, z1, ay, dy, oQ, z2, z3, z4, z5, z6, oR, z7, z8, oS, z9, Aa int32
	var Ab, oT, Ac, hn, Ad, ho, oU, Ae, Af, Ag, Ah, Ai, Aj, oV, oW, Ak int32
	var Al, hp, Am, oX, hq, oY, An, A, oZ, Ao, aM, Ap, hr, o0, Aq, Ar int32
	var o1, As, At, Au, o2, Av, Aw, Ax, hs, Ay, Az, ht, o3, AA, AB, AC int32
	var AD, AE, o4, AF, AG, AH, hu, hv, AI, az, o5, bF, AJ, AK, AL, AM int32
	var o6, hw, o7, AN, B, o8, AO, aN, AP, hx, o9, AQ, AR, pa, AS, AT int32
	var AU, pb, AV, AW, AX, hy, AY, AZ, hz, pc, A0, A1, A2, A3, A4, pd int32
	var A5, A6, A7, hA, hB, A8, aA, u, hC, A9, C, Ba, ai, Bb, pe, Bc int32
	var Bd, Be, dz, pf, a5, pg, Bf, Bg, ph, dA, Bh, Bi, Bj, Bk, Bl, Bm int32
	var Bn, pi, dB, Bo, Bp, Bq, Br, Bs, Bt, Bu, hD, aj, Bv, Bw, Bx, By int32
	var dC, pj, a6, pk, Bz, BA, pl, dD, BB, BC, BD, BE, BF, BG, BH, pm int32
	var dE, BI, BJ, BK, BL, BM, BN, hE, hF, aO, hG, aB, bG, a7, BO, BP int32
	var bH, pn, po, dF, pp, hH, hI, pq, pr, ps, pt, BQ, pu, pv, pw, px int32
	var hJ, hK, hL, py, BR, pz, pA, pB, dG, pC, BS, pD, pE, pF, pG, pH int32
	var hM, pI, BT, pJ, BU, pK, BV, BW, BX, dH, BY, ak, hN, pL, BZ, B0 int32
	var B1, B2, B3, pM, B4, B5, B6, hO, B7, pN, B8, B9, Ca, a8, D, Cb int32
	var Cc, Cd, dI, pO, a9, pP, Ce, Cf, pQ, dJ, Cg, Ch, Ci, Cj, Ck, Cl int32
	var pR, dK, Cm, Cn, Co, Cp, Cq, N, hP, Cr, Cs, Ct, Cu, Cv, dL, pS int32
	var ba, pT, Cw, Cx, pU, dM, Cy, Cz, CA, CB, CC, CD, pV, dN, CE, CF int32
	var CG, CH, CI, CJ, CK, dO, pW, bb, pX, CL, CM, pY, dP, CN, CO, CP int32
	var CQ, CR, CS, pZ, dQ, CT, CU, CV, CW, CX int32
	var p0, CY, hQ, hR, dR, dS, p1, hS, p2, dT, CZ, C0, C1, C2, C3, C4 int64
	var C5, C6, C7, C8, C9, Da, Db, p3, Dc, Dd, De, Df, Dg int64
	_, _, _, _, _, _ = sd, sB, vd, vC, v3, wi
	aC = 0
	p4 = m.G0
	c = p4 - 336
	m.G0 = c
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+20))
	R = *(*int32)(unsafe.Add(a, uint32(p6)+20))
	hT = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if hT == aC {
		bc = aC
		goto T
	}
	aP = hT
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if hU == 1077 {
		goto bf
	}
	dU = aP
	hW = hU
bg:
	if hW&65533 != 1100 {
		goto F
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+24)))
	if p8 != 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dU)+16))
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(hX))))
	switch p9 - 1031 {
	case 0, 5:
		goto bh
	default:
	}
F:
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if hY != 0 {
		aP = hY
		goto be
	}
	bc = 0
T:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+276)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = dW
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+33)))
	qb = hZ | 64
	*(*uint16)(unsafe.Add(a, uint32(dW)+33)) = uint16(qb)
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = S
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(S)
	p0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = p0
	*(*uint8)(unsafe.Add(a, uint32(c)+300)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = p0
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(S)
	h0 = 1
	qc = int32(uint32(hZ)>>6) & h0
	*(*uint8)(unsafe.Add(a, uint32(c)+284)) = uint8(qc)
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(h0)
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dX != 0 {
		goto bi
	}
	bd = aC
	h1 = aC
bj:
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h2 == 0 {
		goto G
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+16))
	if h3 == 0 {
		goto G
	}
	i = c + 96
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if qg == 0 {
		goto bk
	}
H:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	hV = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	dU = hV
	hW = p7
	goto bg
bh:
	qa = *(*int32)(unsafe.Add(a, uint32(hX)+16))
	if qa != 536870971 {
		goto F
	}
	bc = aP
	goto T
bi:
	qd = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(dX)+20))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+16))
	bd = qf
	h1 = base.B2i32(qd != 0)
	goto bj
c:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if hP != 0 {
		goto bl
	}
bm:
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+276)))
	if Cu != 0 {
		goto bn
	}
bo:
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	if CD != 0 {
		goto bp
	}
bq:
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+188)))
	if CJ != 0 {
		goto br
	}
bs:
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if CS != 0 {
		goto bt
	}
bu:
	m.G0 = c + 336
	m.StepsLeft = b
	return N
G:
	if dV != 0 {
		goto bv
	}
bw:
	qI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(qI)+20))
	if ie == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(ie)+16))
	if al == 0 {
		goto s
	}
	j = c + 96
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+112)))
	if qJ == 0 {
		goto bx
	}
	goto H
by:
	if qq != 0 {
		goto G
	}
	N = 0
	goto c
bk:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bI + 424
	qh = *(*int32)(unsafe.Add(a, uint32(bI)+424))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = qh
	*(*int32)(unsafe.Add(a, uint32(bI)+424)) = c + 104
	qi = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+80))
	qk = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(qk)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = qj
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if ql != 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bJ + 420
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+420))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = qm
	h4 = c + 124
	*(*int32)(unsafe.Add(a, uint32(bJ)+420)) = h4
	qn = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+80))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = -4294967296
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+78)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(dY)
	*(*uint8)(unsafe.Add(a, uint32(i)+72)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(i)+56)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = aD
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	qq = Fn3100(m, h4, qp, 2, h3, dY)
	a = m.M
	b = m.StepsLeft
	goto by
bv:
	qr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	qs = Fn2985(m, l0, qr)
	a = m.M
	b = m.StepsLeft
	if qs == 0 {
		goto bz
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if qt == 0 {
		goto I
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if qu&1 != 0 {
		goto I
	}
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = dZ - h6
	if base.B2i32(h5 < h6) == base.B2i32(bK < dZ) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	N = 0
	goto c
I:
	bO = 0
	m.StepsLeft = b - 1
	qH = Fn3021(m, l0, dV, bO, bO)
	a = m.M
	b = m.StepsLeft
	if qH == bO {
		N = bO
		goto c
	}
	goto bw
m:
	if aQ == 0 {
		N = h5
		goto c
	}
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = qG
	CY = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = CY
	goto I
U:
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qE = 1
	*(*uint8)(unsafe.Add(a, uint32(qD)+74)) = uint8(qE)
	aQ = 0
	goto m
bB:
	m.StepsLeft = b - 1
	Fn10874(m, bf, bN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.StepsLeft = b - 1
	Fn10874(m, be, bM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	h7 = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = dZ
	if 16 <= bK {
		goto bD
	}
	ib = bK
bE:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ic = bf + 1
	if ic < 0 {
		goto U
	}
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bf == qz {
		goto bF
	}
	bN = ic
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bN
	if uint32(bN) <= uint32(bf) {
		goto bB
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if id == 0 {
		goto bH
	}
	qC = ib&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(id+bf))) = uint8(qC)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	aQ = 1
	goto m
bD:
	bL = bK
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h8 = be + 1
	if h8 < 0 {
		goto U
	}
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if be == qv {
		goto bJ
	}
	bM = h8
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bM
	if uint32(bM) <= uint32(be) {
		goto bC
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if h9 == 0 {
		goto bL
	}
	ia = 127
	if uint32(ia) <= uint32(bL) {
		goto bM
	}
	d0 = bL
bN:
	qy = d0 | 128
	*(*uint8)(unsafe.Add(a, uint32(h9+be))) = uint8(qy)
	d1 = bL - d0
	if 15 < d1 {
		bL = d1
		goto bI
	}
	ib = d1
	goto bE
bJ:
	m.StepsLeft = b - 1
	qw = Fn3002(m, h7, 1)
	a = m.M
	b = m.StepsLeft
	if qw != 0 {
		qx = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		bM = qx + 1
		goto bK
	}
	aQ = 0
	goto m
bL:
	aQ = 0
	goto m
bM:
	d0 = ia
	goto bN
bF:
	m.StepsLeft = b - 1
	qA = Fn3002(m, h7, 1)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		qB = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		bN = qB + 1
		goto bG
	}
	aQ = 0
	goto m
bH:
	aQ = 0
	goto m
s:
	if dV == 0 {
		goto bO
	}
	tJ = m.G0
	q = tJ - 48
	m.G0 = q
	v = c + 96
	*(*uint8)(unsafe.Add(a, uint32(v)+200)) = uint8(base.B2i32(l2 == 2))
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = l3
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = bd
	lL = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(lL)
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+44)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -1
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	gd = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	lM = gd + lL
	if lM < bu {
		goto bP
	}
	tM = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if gd == tM {
		goto bQ
	}
	lN = lM
bR:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = lN
	tP = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	tQ = 114
	*(*uint8)(unsafe.Add(a, uint32(tP+gd))) = uint8(tQ)
	lO = *(*int32)(unsafe.Add(a, uint32(Y)+184))
	tR = *(*int32)(unsafe.Add(a, uint32(Y)+180))
	if uint32(tR) < uint32(lO) {
		goto bS
	}
bT:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	ge = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	lP = ge + 1
	if lP < 0 {
		goto bU
	}
	tU = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if ge == tU {
		goto bV
	}
	lQ = lP
bW:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = lQ
	tX = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	tY = 228
	*(*uint8)(unsafe.Add(a, uint32(tX+ge))) = uint8(tY)
	tZ = *(*int32)(unsafe.Add(a, uint32(Z)+184))
	gf = tZ + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+184)) = gf
	t0 = *(*int32)(unsafe.Add(a, uint32(Z)+180))
	if uint32(t0) < uint32(gf) {
		goto bX
	}
bY:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	lR = gg + 1
	if lR < 0 {
		goto bZ
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if gg == t3 {
		goto b0
	}
	lS = lR
b1:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = lS
	t6 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(t6+gg))) = uint8(lT)
	t7 = *(*int32)(unsafe.Add(a, uint32(aa)+184))
	gh = t7 + lT
	*(*int32)(unsafe.Add(a, uint32(aa)+184)) = gh
	t8 = *(*int32)(unsafe.Add(a, uint32(aa)+180))
	if uint32(t8) < uint32(gh) {
		goto b2
	}
b3:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+20))
	lU = gi + 1
	if lU < 0 {
		goto b4
	}
	ub = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if gi == ub {
		goto b5
	}
	lV = lU
b6:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = lV
	ue = *(*int32)(unsafe.Add(a, uint32(I)+300))
	lW = 1
	*(*int32)(unsafe.Add(a, uint32(I)+300)) = ue + lW
	uf = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ug = 28
	*(*uint8)(unsafe.Add(a, uint32(uf+gi))) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(I)+184))
	gj = uh - lW
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = gj
	ui = *(*int32)(unsafe.Add(a, uint32(I)+180))
	if uint32(ui) < uint32(gj) {
		goto b7
	}
b8:
	an = 0
	r = q + 8
	uj = m.G0
	gk = uj - 16
	m.G0 = gk
	uk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if uk != 0 {
		goto V
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if ul == 0 {
		goto V
	}
	lX = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if lX != 0 {
		goto b9
	}
ca:
	up = *(*int32)(unsafe.Add(a, uint32(r)+20))
	uq = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(up))) = uq
	ur = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(ur)
V:
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	us = Fn2990(m, lZ, 154, q+12)
	a = m.M
	b = m.StepsLeft
	if us == 0 {
		cR = lY
		goto J
	}
	m.StepsLeft = b - 1
	ut = Fn2991(m, lZ, gk+12)
	a = m.M
	b = m.StepsLeft
	if ut == 0 {
		cR = lY
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	uu = *(*int32)(unsafe.Add(a, uint32(bv)+184))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = uu
	l4 = 1
	uv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if uv != 0 {
		cR = l4
		goto J
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if uw != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bv + 424
	ux = *(*int32)(unsafe.Add(a, uint32(bv)+424))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ux
	*(*int32)(unsafe.Add(a, uint32(bv)+424)) = q + 28
	uy = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+80))
	uA = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(uA)
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = uz
	cR = l4
J:
	m.G0 = gk + 16
	if cR == 0 {
		p = an
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	l5 = gl + 1
	if l5 < 0 {
		goto cc
	}
	uD = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if gl == uD {
		goto cd
	}
	l6 = l5
ce:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = l6
	uG = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	uH = 228
	*(*uint8)(unsafe.Add(a, uint32(uG+gl))) = uint8(uH)
	uI = *(*int32)(unsafe.Add(a, uint32(ab)+184))
	gm = uI + 1
	*(*int32)(unsafe.Add(a, uint32(ab)+184)) = gm
	uJ = *(*int32)(unsafe.Add(a, uint32(ab)+180))
	if uint32(uJ) < uint32(gm) {
		goto cf
	}
cg:
	uK = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	uL = Fn3011(m, uK, 76, 536871282)
	a = m.M
	b = m.StepsLeft
	if uL == 0 {
		p = an
		goto a
	}
	g = q + 8
	l7 = 0
	uM = m.G0
	bw = uM - 16
	m.G0 = bw
	uN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uN != 0 {
		goto W
	}
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if uO == 0 {
		goto W
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if l8 != 0 {
		goto ch
	}
ci:
	uS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	uT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uT
	uU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(uU)
W:
	uV = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	uW = Fn2990(m, uV, 153, q+16)
	a = m.M
	b = m.StepsLeft
	if uW == 0 {
		cY = l7
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cT != -1 {
		goto cj
	}
	mf = gn
ck:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	u0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(mf)+184)) = u0
	mg = 1
	u1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u1 != 0 {
		cY = mg
		goto K
	}
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if u2 != 0 {
		goto cl
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cX + 424
	u3 = *(*int32)(unsafe.Add(a, uint32(cX)+424))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u3
	*(*int32)(unsafe.Add(a, uint32(cX)+424)) = q + 28
	u4 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+80))
	u6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(u6)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u5
	cY = mg
K:
	m.G0 = bw + 16
	if cY == 0 {
		p = an
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	u7 = 226
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	mh = cZ + 1
	if mh < 0 {
		goto cm
	}
	va = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if cZ == va {
		goto cn
	}
	mi = mh
co:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = mi
	vd = 25498768
	ve = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if ve&1 != 0 {
		goto cp
	}
cq:
	vg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*uint8)(unsafe.Add(a, uint32(vg+cZ))) = uint8(u7)
	mj = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	if 0 <= mj {
		mk = mj
		goto cr
	}
	vh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(vh+cZ)+1)))
	mk = vi + 2
cr:
	vj = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	vk = *(*int32)(unsafe.Add(a, uint32(w)+184))
	gq = vj + (vk - mk)
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = gq
	vl = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(vl) < uint32(gq) {
		goto cs
	}
ct:
	gr = 1
X:
	if gr == 0 {
		p = an
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	gs = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ml = gs + 2
	if ml < 0 {
		goto cu
	}
	vo = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if uint32(vo-gs) <= 1 {
		goto cv
	}
	mm = ml
cw:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = mm
	vr = *(*int32)(unsafe.Add(a, uint32(J)+300))
	mn = 1
	*(*int32)(unsafe.Add(a, uint32(J)+300)) = vr + mn
	vs = *(*int32)(unsafe.Add(a, uint32(J)+16))
	mo = vs + gs
	vt = 6
	*(*uint8)(unsafe.Add(a, uint32(mo)+1)) = uint8(vt)
	vu = 116
	*(*uint8)(unsafe.Add(a, uint32(mo))) = uint8(vu)
	vv = *(*int32)(unsafe.Add(a, uint32(J)+184))
	gt = vv + mn
	*(*int32)(unsafe.Add(a, uint32(J)+184)) = gt
	vw = *(*int32)(unsafe.Add(a, uint32(J)+180))
	if uint32(vw) < uint32(gt) {
		goto cx
	}
cy:
	gu = 1
Y:
	if gu == 0 {
		p = an
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	mp = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	mq = c0 + mp
	if mq < 0 {
		goto cz
	}
	vz = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if c0 == vz {
		goto cA
	}
	mr = mq
cB:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = mr
	vC = 25496968
	vD = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if vD&1 != 0 {
		goto cC
	}
cD:
	vF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*uint8)(unsafe.Add(a, uint32(vF+c0))) = uint8(mp)
	ms = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if 0 <= ms {
		mt = ms
		goto cE
	}
	vG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(vG+c0)+1)))
	mt = vH + 2
cE:
	vI = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	vJ = *(*int32)(unsafe.Add(a, uint32(x)+184))
	gv = vI + (vJ - mt)
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = gv
	vK = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(vK) < uint32(gv) {
		goto cF
	}
cG:
	gw = 1
Z:
	if gw == 0 {
		p = an
		goto a
	}
	vL = m.G0
	au = vL - 16
	m.G0 = au
	vM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if vM != 0 {
		goto aa
	}
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if vN == 0 {
		goto aa
	}
	mu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if mu != 0 {
		goto cH
	}
cI:
	vR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	vS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vS
	vT = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(vT)
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c2 == -1 {
		goto ab
	}
	mv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = -1
	m.StepsLeft = b - 1
	vU = Fn2991(m, mv, au+8)
	a = m.M
	b = m.StepsLeft
	if vU == 0 {
		goto cJ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	mw = c3 - c2
	mx = 0
	if base.B2i32(mw < c3)^base.B2i32(mx < c2) == mx {
		goto cK
	}
v:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if am == 0 {
		goto cM
	}
	lk = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if lk == 0 {
		goto s
	}
	if l3 != 0 {
		goto cN
	}
	ll = 536870922
cO:
	if bd != 0 {
		goto cP
	}
	lm = ll
cQ:
	aG = 0
	ar = lk
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if ln&65533 != 1100 {
		goto cR
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(f0))))
	if tb != 1032 {
		bt = aG
		goto w
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+24)))
	if tc != 0 {
		f1 = aG
		f2 = f0
		goto ad
	}
	lp = 1
	td = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if td == 0 {
		goto cS
	}
	f1 = lp
	f2 = f0
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	aX = 0
	te = m.G0
	F = te - 48
	m.G0 = F
	m.StepsLeft = b - 1
	tf = Fn3011(m, l0, 88, cP)
	a = m.M
	b = m.StepsLeft
	if tf == aX {
		aH = aX
		goto n
	}
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = lq
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cP
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(lq)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l0
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, F+32, lr, cP)
	a = m.M
	b = m.StepsLeft
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+40)))
	if tg != 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn3088(m, F+24, lr, l0, cP)
	a = m.M
	b = m.StepsLeft
cU:
	ls = F + 4
	m.StepsLeft = b - 1
	th = Fn3142(m, ls)
	a = m.M
	b = m.StepsLeft
	if th == 0 {
		aH = aX
		goto n
	}
	m.StepsLeft = b - 1
	ti = Fn3143(m, ls)
	a = m.M
	b = m.StepsLeft
	if ti == 0 {
		aH = aX
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lt = f3 + 1
	if lt < 0 {
		goto cV
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f3 == tl {
		goto cW
	}
	lu = lt
cX:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lu
	to = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tp = 226
	*(*uint8)(unsafe.Add(a, uint32(to+f3))) = uint8(tp)
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	f4 = 1
	f5 = tq - f4
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = f5
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(f5) <= uint32(tr) {
		aH = f4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f5
	aH = f4
n:
	m.G0 = F + 48
	if aH != 0 {
		bt = f1
		goto w
	}
	N = 0
	goto c
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = bP + 424
	qK = *(*int32)(unsafe.Add(a, uint32(bP)+424))
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = qK
	*(*int32)(unsafe.Add(a, uint32(bP)+424)) = c + 192
	qL = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+80))
	qN = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+112)) = uint8(qN)
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = qM
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+180)))
	if qO != 0 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = bQ + 420
	qP = *(*int32)(unsafe.Add(a, uint32(bQ)+420))
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = qP
	s = c + 212
	*(*int32)(unsafe.Add(a, uint32(bQ)+420)) = s
	qQ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+80))
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+180)) = uint8(ig)
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+168)) = -4294967296
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+166)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(ig)
	*(*uint8)(unsafe.Add(a, uint32(j)+160)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(j)+148)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = as
	*(*uint8)(unsafe.Add(a, uint32(j)+132)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = qR
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	qS = m.G0
	d = qS - 112
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(E)+144))
	if d2 == as {
		goto cY
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(E)+140))
	bS = *(*int32)(unsafe.Add(a, uint32(q4+d2<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = d2 - 1
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+392)))
	if q5 == 0 {
		goto ae
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if ih == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, ih)
	a = m.M
	b = m.StepsLeft
ae:
	base.MemoryFill(m, bS, int32(0), int32(393))
	bT = bS
af:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bT
	if bT == 0 {
		am = aC
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ii != 0 {
		goto cZ
	}
	bU = aC
c0:
	q7 = *(*int32)(unsafe.Add(a, uint32(e)+424))
	hQ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hQ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hQ
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hQ
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bU
	*(*uint16)(unsafe.Add(a, uint32(d)+74)) = uint16(bV)
	q8 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(q8)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bV
	ij = al + 12
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ij
	q9 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ra
	k = d + 32
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if bg&16 == bV {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if T == aR {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if bg&7 == 0 {
		goto c1
	}
	il = bg & 1
	bW = *(*int32)(unsafe.Add(a, uint32(k)+48))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(k)+42)))
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bg&2 == 0 {
		goto c2
	}
	ix = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if il != 0 {
		goto c3
	}
	ej = T
	ek = bh + T<<2
	b3 = bW
	b4 = ix
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ek)))
	if iF&1073741823 != 0 {
		goto e
	}
	if iF&1073741824 != 0 {
		goto c5
	}
	if uint32(ej) < uint32(d6) {
		el = b3
		em = b4
		goto ag
	}
	iH = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = iH
	el = b3
	em = iH
ag:
	en = ej + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = en
	if en != aR {
		ej = en
		ek = ek + 4
		b3 = el
		b4 = em
		goto c4
	}
e:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	rd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if iI != rd {
		goto c6
	}
c7:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = eP
	rI = *(*int32)(unsafe.Add(a, uint32(e)+404))
	if uint32(rI) < uint32(eP) {
		goto c8
	}
c9:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eQ
	t = *(*int32)(unsafe.Add(a, uint32(e)+400))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if jh != 0 {
		eT = e
		jj = jh
		goto ah
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eS == 0 {
		goto da
	}
	ji = *(*int32)(unsafe.Add(a, uint32(eS)+420))
	if ji != 0 {
		eT = eS
		jj = ji
		goto ah
	}
	eW = 0
	eX = eQ
ai:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+95)) = uint8(aE)
	*(*uint16)(unsafe.Add(a, uint32(d)+93)) = uint16(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eW
	rK = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+111)) = uint8(rK)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bU
	jn = *(*int32)(unsafe.Add(a, uint32(al)))
	if jn != 0 {
		goto db
	}
dc:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aU
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(aU)
	ch = d + 96
	e0 = m.G0
	h = e0 + -64
	m.G0 = h
	hS = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hS
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hS
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hS
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = bU
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(aU)
	rN = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(rN)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = al + 12
	rO = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = rP
	n = e0 + -56
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if bm&16 == aU {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if W == aV {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if bm&7 == 0 {
		goto dd
	}
	ju = bm & 1
	ci = *(*int32)(unsafe.Add(a, uint32(n)+48))
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(n)+42)))
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bm&2 == 0 {
		goto de
	}
	jG = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if ju != 0 {
		goto df
	}
	fg = W
	fh = bn + W<<2
	cp = ci
	cq = jG
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = *(*int32)(unsafe.Add(a, uint32(fh)))
	if jO&1073741823 != 0 {
		goto f
	}
	if jO&1073741824 != 0 {
		goto dh
	}
	if uint32(fg) < uint32(e3) {
		fi = cp
		fj = cq
		goto aj
	}
	jQ = cq + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = jQ
	fi = cp
	fj = jQ
aj:
	fk = fg + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fk
	if fk != aV {
		fg = fk
		fh = fh + 4
		cp = fi
		cq = fj
		goto dg
	}
f:
	jR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	rS = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if jR != rS {
		goto di
	}
dj:
	r1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if r2&2 != 0 {
		goto dk
	}
	kk = 16777216
dl:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if kl != 4 {
		goto dm
	}
dn:
	m.G0 = h - -64
	cB = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = cB
	if 268435456 <= uint32(cB) {
		goto do
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if cB == r6 {
		goto dp
	}
	km = cB
dq:
	fG = km + 1
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = fG
	if fG != 0 {
		goto dr
	}
	kn = 0
	m.StepsLeft = b - 1
	Fn10874(m, kn, kn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	qU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = qU + 1
	qV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(qV) < uint32(d3) {
		goto ds
	}
dt:
	qX = *(*int32)(unsafe.Add(a, uint32(E)+148))
	if uint32(qX) < uint32(d3) {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	bR = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		base.MemoryFill(m, bR, int32(0), int32(400))
		q0 = *(*int32)(unsafe.Add(a, uint32(E)))
		q1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
		*(*int32)(unsafe.Add(a, uint32(q0+q1<<2))) = bR
		q2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = q2 + 1
		bT = bR
		goto af
	}
ak:
	q3 = 1
	*(*uint8)(unsafe.Add(a, uint32(qT)+73)) = uint8(q3)
	bT = 0
	goto af
ds:
	m.StepsLeft = b - 1
	qW = Fn2953(m, E, 1)
	a = m.M
	b = m.StepsLeft
	if qW == 0 {
		goto ak
	}
	goto dt
du:
	qY = *(*int32)(unsafe.Add(a, uint32(E)+144))
	m.StepsLeft = b - 1
	qZ = Fn2953(m, E+140, d3-qY)
	a = m.M
	b = m.StepsLeft
	if qZ == 0 {
		goto ak
	}
	goto dv
i:
	m.G0 = d + 112
	goto cL
cZ:
	q6 = *(*int32)(unsafe.Add(a, uint32(ii)+52))
	bU = q6
	goto c0
c1:
	ik = T
	d4 = bh + T<<2
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = *(*int32)(unsafe.Add(a, uint32(d4)))
	if rb&1073741823 != 0 {
		goto e
	}
	d5 = ik + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = d5
	if d5 != aR {
		ik = d5
		d4 = d4 + 4
		goto dw
	}
	goto e
c2:
	if il != 0 {
		goto dx
	}
	it = T
	eb = bh + T<<2
	ec = bW
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eb)))
	if iu&1073741823 != 0 {
		goto e
	}
	if iu&1073741824 != 0 {
		goto dz
	}
	iw = ec
dA:
	ed = it + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ed
	if ed != aR {
		it = ed
		eb = eb + 4
		ec = iw
		goto dy
	}
	goto e
dx:
	d7 = T
	bX = bh + T<<2
	d8 = bW
	d9 = im
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(bX)))
	if in&1073741823 != 0 {
		goto e
	}
	if uint32(d7) < uint32(d6) {
		goto dC
	}
	ip = d9
	iq = in
dD:
	if iq&1073741824 != 0 {
		goto dE
	}
	is = d8
dF:
	ea = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ea
	if ea != aR {
		d7 = ea
		bX = bX + 4
		d8 = is
		d9 = ip
		goto dB
	}
	goto e
dC:
	io = d9 + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(io)
	rc = *(*int32)(unsafe.Add(a, uint32(bX)))
	ip = io
	iq = rc
	goto dD
dE:
	ir = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ir
	is = ir
	goto dF
dz:
	iv = ec + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iv
	iw = iv
	goto dA
c3:
	ee = T
	bY = bh + T<<2
	bZ = bW
	b0 = im
	b1 = ix
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if iy&1073741823 != 0 {
		goto e
	}
	if uint32(ee) < uint32(d6) {
		goto dH
	}
	if iy&1073741824 == 0 {
		iD = b0
		goto al
	}
	iB = b0
dI:
	iC = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iC
	ef = iC
	eg = iB
	eh = b1
am:
	ei = ee + 1
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ei
	if ei != aR {
		ee = ei
		bY = bY + 4
		bZ = ef
		b0 = eg
		b1 = eh
		goto dG
	}
	goto e
al:
	iE = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = iE
	ef = bZ
	eg = iD
	eh = iE
	goto am
dH:
	b2 = b0 + 1
	*(*uint16)(unsafe.Add(a, uint32(k)+42)) = uint16(b2)
	iz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if iz&1073741824 != 0 {
		iB = b2
		goto dI
	}
	iA = 0
	if base.B2i32(bg&8 == iA)|base.B2i32(iz&1073741823 == iA) != 0 {
		ef = bZ
		eg = b2
		eh = b1
		goto am
	}
	iD = b2
	goto al
c5:
	iG = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iG
	el = iG
	em = b4
	goto ag
c6:
	U = iI
	bi = aC
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(iJ) <= 16777215 {
		goto dK
	}
dL:
	eo = 0
	m.StepsLeft = b - 1
	Fn2962(m, e, eo, 293, eo)
	a = m.M
	b = m.StepsLeft
	am = eo
	goto i
dM:
	re = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(re) <= uint32(U) {
		goto dN
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if rq&7 != 0 {
		goto dO
	}
	iO = 0
dP:
	er = bi & -16777216
	es = iO
	hR = 1
an:
	bj = er
	b5 = es
	dR = hR
	dS = 4294901760
L:
	p1 = base.I64_extend_i32_u(bj)<<32 | dS | base.I64_extend_i32_u(b5)<<8 | dR
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p1
	rs = *(*int32)(unsafe.Add(a, uint32(d)+84))
	rt = *(*int32)(unsafe.Add(a, uint32(rs+U<<2)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p1
	et = 0
	m.StepsLeft = b - 1
	ru = Fn3096(m, s, e, rt&1073741823, d+8)
	a = m.M
	b = m.StepsLeft
	if ru == et {
		am = et
		goto i
	}
	rv = *(*int32)(unsafe.Add(a, uint32(d)+84))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+68))
	rx = *(*int32)(unsafe.Add(a, uint32(rv+rw<<2)))
	m.StepsLeft = b - 1
	ry = Fn3262(m, q7, e, rx&1073741823, 1)
	a = m.M
	b = m.StepsLeft
	if ry == 0 {
		am = et
		goto i
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if b6&7 == 0 {
		goto dQ
	}
	iP = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)+68))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if base.B2i32(b6&1 == iP)|base.B2i32(uint32(iQ) <= uint32(aS)) == iP {
		goto dR
	}
dS:
	rC = *(*int32)(unsafe.Add(a, uint32(d)+84))
	iR = *(*int32)(unsafe.Add(a, uint32(rC+aS<<2)))
	if iR&1073741824 != 0 {
		goto dT
	}
	eu = 0
	if base.B2i32(b6&2 == eu)|(base.B2i32(b6&8 == eu)|base.B2i32(iR&1073741823 == eu))&base.B2i32(uint32(aS) < uint32(iQ)) != 0 {
		b7 = aS
		goto M
	}
	rE = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = rE + 1
	b7 = aS
M:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = b7 + 1
	l = d + 32
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if bk&16 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if V == aT {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if bk&7 == 0 {
		goto dU
	}
	iT = bk & 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(l)+42)))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bk&2 == 0 {
		goto dV
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if iT != 0 {
		goto dW
	}
	eK = V
	eL = bl + V<<2
	cf = b8
	cg = i5
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(eL)))
	if jd&1073741823 != 0 {
		goto g
	}
	if jd&1073741824 != 0 {
		goto dY
	}
	if uint32(eK) < uint32(ex) {
		eM = cf
		eN = cg
		goto ao
	}
	jf = cg + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = jf
	eM = cf
	eN = jf
ao:
	eO = eK + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eO
	if eO != aT {
		eK = eO
		eL = eL + 4
		cf = eM
		cg = eN
		goto dX
	}
g:
	jg = *(*int32)(unsafe.Add(a, uint32(d)+68))
	rH = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if jg != rH {
		U = jg
		bi = bj
		goto dJ
	}
	goto c7
dK:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if uint32(iK) < 16777216 {
		goto dM
	}
	goto dL
dO:
	er = bi & -16777216
	es = 0
	hR = 8
	goto an
dZ:
	bj = iK | bi&-16777216
	b5 = at
	dR = 6
	dS = 0
	goto L
d0:
	bj = eq | iJ
	b5 = at
	dR = 5
	dS = 0
	goto L
d1:
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	bj = eq | rr
	b5 = 1
	dR = 4
	dS = 0
	goto L
dN:
	rf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(U) < uint32(rf) {
		goto d2
	}
	rh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(U) < uint32(rh) {
		at = 2
		goto t
	}
	ri = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(U) < uint32(ri) {
		at = 3
		goto t
	}
	rj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(U) < uint32(rj) {
		goto d3
	}
	rl = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(U) < uint32(rl) {
		at = 5
		goto t
	}
	rm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(U) < uint32(rm) {
		goto d4
	}
	iN = 8
d5:
	at = iN
t:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if ep&7 == 0 {
		iO = at
		goto dP
	}
	rn = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn+U<<2)+3)))
	if ro&64 != 0 {
		goto dZ
	}
	eq = bi & -16777216
	if ep&1 != 0 {
		goto d6
	}
d7:
	if ep&2 != 0 {
		goto d0
	}
	er = eq
	es = 6
	hR = 3
	goto an
d2:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if rg&8 != 0 {
		goto d8
	}
	iL = 1
d9:
	at = iL
	goto t
d8:
	iL = 3
	goto d9
d3:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if rk&32 != 0 {
		goto ea
	}
	iM = 4
eb:
	at = iM
	goto t
ea:
	iM = 6
	goto eb
d4:
	iN = 7
	goto d5
d6:
	rp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(U) < uint32(rp) {
		goto d1
	}
	goto d7
dQ:
	rz = *(*int32)(unsafe.Add(a, uint32(d)+68))
	b7 = rz
	goto M
dR:
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	rB = rA + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+74)) = uint16(rB)
	goto dS
dT:
	rD = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = rD + 1
	b7 = aS
	goto M
dU:
	iS = V
	ev = bl + V<<2
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ev)))
	if rF&1073741823 != 0 {
		goto g
	}
	ew = iS + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ew
	if ew != aT {
		iS = ew
		ev = ev + 4
		goto ec
	}
	goto g
dV:
	if iT != 0 {
		goto ed
	}
	i1 = V
	eC = bl + V<<2
	eD = b8
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if i2&1073741823 != 0 {
		goto g
	}
	if i2&1073741824 != 0 {
		goto ef
	}
	i4 = eD
eg:
	eE = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eE
	if eE != aT {
		i1 = eE
		eC = eC + 4
		eD = i4
		goto ee
	}
	goto g
ed:
	ey = V
	b9 = bl + V<<2
	ez = b8
	eA = iU
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if iV&1073741823 != 0 {
		goto g
	}
	if uint32(ey) < uint32(ex) {
		goto ei
	}
	iX = eA
	iY = iV
ej:
	if iY&1073741824 != 0 {
		goto ek
	}
	i0 = ez
el:
	eB = ey + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eB
	if eB != aT {
		ey = eB
		b9 = b9 + 4
		ez = i0
		eA = iX
		goto eh
	}
	goto g
ei:
	iW = eA + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+42)) = uint16(iW)
	rG = *(*int32)(unsafe.Add(a, uint32(b9)))
	iX = iW
	iY = rG
	goto ej
ek:
	iZ = ez + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = iZ
	i0 = iZ
	goto el
ef:
	i3 = eD + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = i3
	i4 = i3
	goto eg
dW:
	eF = V
	ca = bl + V<<2
	cb = b8
	cc = iU
	cd = i5
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if i6&1073741823 != 0 {
		goto g
	}
	if uint32(eF) < uint32(ex) {
		goto en
	}
	if i6&1073741824 == 0 {
		jb = cc
		goto ap
	}
	i9 = cc
eo:
	ja = cb + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = ja
	eG = ja
	eH = i9
	eI = cd
aq:
	eJ = eF + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eJ
	if eJ != aT {
		eF = eJ
		ca = ca + 4
		cb = eG
		cc = eH
		cd = eI
		goto em
	}
	goto g
ap:
	jc = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = jc
	eG = cb
	eH = jb
	eI = jc
	goto aq
en:
	ce = cc + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+42)) = uint16(ce)
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if i7&1073741824 != 0 {
		i9 = ce
		goto eo
	}
	i8 = 0
	if base.B2i32(bk&8 == i8)|base.B2i32(i7&1073741823 == i8) != 0 {
		eG = cb
		eH = ce
		eI = cd
		goto aq
	}
	jb = ce
	goto ap
dY:
	je = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = je
	eM = je
	eN = cg
	goto ao
c8:
	*(*int32)(unsafe.Add(a, uint32(e)+404)) = eP
	goto c9
ar:
	lj = 1
	s9 = li + lj
	*(*uint16)(unsafe.Add(a, uint32(s)+50)) = uint16(s9)
	am = lj
	goto i
as:
	li = 1
	goto ar
ep:
	s7 = m.G0
	cO = s7 - 16
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = jq
	*(*int32)(unsafe.Add(a, uint32(cO))) = eZ
	m.StepsLeft = b - 1
	s8 = Fn10873(m, 8584077, cO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = s8
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	s5 = m.G0
	cN = s5 - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU
	m.StepsLeft = b - 1
	s6 = Fn10873(m, 8584077, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = s6
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eU = *(*int32)(unsafe.Add(a, uint32(jj)+56))
	jk = *(*int32)(unsafe.Add(a, uint32(eT)+320))
	if uint32(jk) <= uint32(eU) {
		goto eq
	}
	jl = -1879048192
	rJ = *(*int32)(unsafe.Add(a, uint32(eT)+316))
	eV = *(*int32)(unsafe.Add(a, uint32(rJ+eU<<2)))
	if eV <= jl {
		goto er
	}
	jm = eV
es:
	eW = jm & 268435455
	eX = base.B2i32(-1879048193 < eV)
	goto ai
da:
	eW = 0
	eX = eQ
	goto ai
er:
	jm = jl
	goto es
db:
	jo = jn
	eY = ij
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eY)))
	if jp&805306368 == 268435456 {
		goto eu
	}
ev:
	js = jo - 1
	if js != 0 {
		jo = js
		eY = eY + 4
		goto et
	}
	goto dc
eu:
	eZ = jp & 268435455
	jq = *(*int32)(unsafe.Add(a, uint32(t)+276))
	if uint32(jq) <= uint32(eZ) {
		goto ep
	}
	rL = *(*int32)(unsafe.Add(a, uint32(t)+272))
	jr = *(*int32)(unsafe.Add(a, uint32(rL+eZ<<2)))
	rM = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = rM | 6
	goto ev
dd:
	jt = W
	e1 = bn + W<<2
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(e1)))
	if rQ&1073741823 != 0 {
		goto f
	}
	e2 = jt + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = e2
	if e2 != aV {
		jt = e2
		e1 = e1 + 4
		goto ew
	}
	goto f
de:
	if ju != 0 {
		goto ex
	}
	jC = W
	e8 = bn + W<<2
	e9 = ci
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jD&1073741823 != 0 {
		goto f
	}
	if jD&1073741824 != 0 {
		goto ez
	}
	jF = e9
eA:
	fa = jC + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fa
	if fa != aV {
		jC = fa
		e8 = e8 + 4
		e9 = jF
		goto ey
	}
	goto f
ex:
	e4 = W
	cj = bn + W<<2
	e5 = ci
	e6 = jv
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jw&1073741823 != 0 {
		goto f
	}
	if uint32(e4) < uint32(e3) {
		goto eC
	}
	jy = e6
	jz = jw
eD:
	if jz&1073741824 != 0 {
		goto eE
	}
	jB = e5
eF:
	e7 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = e7
	if e7 != aV {
		e4 = e7
		cj = cj + 4
		e5 = jB
		e6 = jy
		goto eB
	}
	goto f
eC:
	jx = e6 + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(jx)
	rR = *(*int32)(unsafe.Add(a, uint32(cj)))
	jy = jx
	jz = rR
	goto eD
eE:
	jA = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jA
	jB = jA
	goto eF
ez:
	jE = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jE
	jF = jE
	goto eA
df:
	fb = W
	ck = bn + W<<2
	cl = ci
	cm = jv
	cn = jG
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jH&1073741823 != 0 {
		goto f
	}
	if uint32(fb) < uint32(e3) {
		goto eH
	}
	if jH&1073741824 == 0 {
		jM = cm
		goto at
	}
	jK = cm
eI:
	jL = cl + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jL
	fc = jL
	fd = jK
	fe = cn
au:
	ff = fb + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ff
	if ff != aV {
		fb = ff
		ck = ck + 4
		cl = fc
		cm = fd
		cn = fe
		goto eG
	}
	goto f
at:
	jN = cn + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = jN
	fc = cl
	fd = jM
	fe = jN
	goto au
eH:
	co = cm + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(co)
	jI = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jI&1073741824 != 0 {
		jK = co
		goto eI
	}
	jJ = 0
	if base.B2i32(bm&8 == jJ)|base.B2i32(jI&1073741823 == jJ) != 0 {
		fc = cl
		fd = co
		fe = cn
		goto au
	}
	jM = co
	goto at
dh:
	jP = cp + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jP
	fi = jP
	fj = cq
	goto aj
di:
	bo = jR
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if cr&7 == 0 {
		goto N
	}
	jS = 0
	jT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(cr&1 == jS)|base.B2i32(uint32(jT) <= uint32(bo)) == jS {
		goto eK
	}
eL:
	rV = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jU = *(*int32)(unsafe.Add(a, uint32(rV+bo<<2)))
	if jU&1073741824 != 0 {
		goto eM
	}
	fl = 0
	if base.B2i32(cr&2 == fl)|(base.B2i32(cr&8 == fl)|base.B2i32(jU&1073741823 == fl))&base.B2i32(uint32(bo) < uint32(jT)) != 0 {
		goto N
	}
	rX = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = rX + 1
N:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bo + 1
	o = e0 + -56
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if bp&16 == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if X == aW {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if bp&7 == 0 {
		goto eN
	}
	jW = bp & 1
	cs = *(*int32)(unsafe.Add(a, uint32(o)+48))
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(o)+42)))
	fo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bp&2 == 0 {
		goto eO
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if jW != 0 {
		goto eP
	}
	fB = X
	fC = bq + X<<2
	cz = cs
	cA = j8
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = *(*int32)(unsafe.Add(a, uint32(fC)))
	if kg&1073741823 != 0 {
		goto h
	}
	if kg&1073741824 != 0 {
		goto eR
	}
	if uint32(fB) < uint32(fo) {
		fD = cz
		fE = cA
		goto av
	}
	ki = cA + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ki
	fD = cz
	fE = ki
av:
	fF = fB + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fF
	if fF != aW {
		fB = fF
		fC = fC + 4
		cz = fD
		cA = fE
		goto eQ
	}
h:
	kj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	r0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if kj != r0 {
		bo = kj
		goto eJ
	}
	goto dj
eK:
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	rU = rT + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(rU)
	goto eL
eM:
	rW = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = rW + 1
	goto N
eN:
	jV = X
	fm = bq + X<<2
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rY = *(*int32)(unsafe.Add(a, uint32(fm)))
	if rY&1073741823 != 0 {
		goto h
	}
	fn = jV + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fn
	if fn != aW {
		jV = fn
		fm = fm + 4
		goto eS
	}
	goto h
eO:
	if jW != 0 {
		goto eT
	}
	j4 = X
	ft = bq + X<<2
	fu = cs
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if j5&1073741823 != 0 {
		goto h
	}
	if j5&1073741824 != 0 {
		goto eV
	}
	j7 = fu
eW:
	fv = j4 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fv
	if fv != aW {
		j4 = fv
		ft = ft + 4
		fu = j7
		goto eU
	}
	goto h
eT:
	fp = X
	ct = bq + X<<2
	fq = cs
	fr = jX
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if jY&1073741823 != 0 {
		goto h
	}
	if uint32(fp) < uint32(fo) {
		goto eY
	}
	j0 = fr
	j1 = jY
eZ:
	if j1&1073741824 != 0 {
		goto e0
	}
	j3 = fq
e1:
	fs = fp + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fs
	if fs != aW {
		fp = fs
		ct = ct + 4
		fq = j3
		fr = j0
		goto eX
	}
	goto h
eY:
	jZ = fr + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(jZ)
	rZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	j0 = jZ
	j1 = rZ
	goto eZ
e0:
	j2 = fq + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = j2
	j3 = j2
	goto e1
eV:
	j6 = fu + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = j6
	j7 = j6
	goto eW
eP:
	fw = X
	cu = bq + X<<2
	cv = cs
	cw = jX
	cx = j8
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if j9&1073741823 != 0 {
		goto h
	}
	if uint32(fw) < uint32(fo) {
		goto e3
	}
	if j9&1073741824 == 0 {
		ke = cw
		goto aw
	}
	kc = cw
e4:
	kd = cv + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = kd
	fx = kd
	fy = kc
	fz = cx
ax:
	fA = fw + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fA
	if fA != aW {
		fw = fA
		cu = cu + 4
		cv = fx
		cw = fy
		cx = fz
		goto e2
	}
	goto h
aw:
	kf = cx + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = kf
	fx = cv
	fy = ke
	fz = kf
	goto ax
e3:
	cy = cw + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(cy)
	ka = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ka&1073741824 != 0 {
		kc = cy
		goto e4
	}
	kb = 0
	if base.B2i32(bp&8 == kb)|base.B2i32(ka&1073741823 == kb) != 0 {
		fx = cv
		fy = cy
		fz = cx
		goto ax
	}
	ke = cy
	goto aw
eR:
	kh = cz + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = kh
	fD = kh
	fE = cA
	goto av
dk:
	kk = r1
	goto dl
e5:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if r3 != 0 {
		goto e5
	}
	r4 = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+4)) = uint8(r4)
	*(*int32)(unsafe.Add(a, uint32(ch))) = kl
	goto dn
x:
	if cC == 0 {
		am = aE
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(e)+400))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+156))
	if uint32(cD) < uint32(kA) {
		goto e6
	}
	m.StepsLeft = b - 1
	Fn10874(m, cD, kA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
do:
	r5 = 1
	*(*uint8)(unsafe.Add(a, uint32(eR)+74)) = uint8(r5)
	cC = 0
	goto x
dr:
	p2 = *(*int64)(unsafe.Add(a, uint32(d+88)))
	dT = *(*int64)(unsafe.Add(a, uint32(ch)))
	sa = *(*int32)(unsafe.Add(a, uint32(d+104)))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(d+111))))
	sc = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aF = sc + fG*20
	fH = 0
	*(*uint16)(unsafe.Add(a, uint32(aF-2))) = uint16(fH)
	*(*uint8)(unsafe.Add(a, uint32(aF-4))) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(aF-8))) = fH
	*(*int32)(unsafe.Add(a, uint32(aF-16))) = sa
	sd = base.B2i32(dT&1095216660480 == 0)
	if dT&1095216660480 == 0 {
		goto e7
	}
	ko = base.I32_wrap_i64(dT)
e8:
	*(*int32)(unsafe.Add(a, uint32(aF-12))) = ko
	kp = base.I32_wrap_i64(int64(uint64(p2)>>32)) & 255
	if kp != 0 {
		goto e9
	}
	kq = 0
fa:
	*(*int32)(unsafe.Add(a, uint32(aF-20))) = kq
	kr = 0
	if dT&1095216660480 == 0 {
		goto fb
	}
	ks = 2
fc:
	se = base.B2i32(kp != kr) | ks
	*(*uint8)(unsafe.Add(a, uint32(aF-3))) = uint8(se)
	kt = *(*int32)(unsafe.Add(a, uint32(t)+188))
	sf = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if kt == sf {
		goto fd
	}
	ku = kt
fe:
	si = *(*int32)(unsafe.Add(a, uint32(t)+184))
	*(*int32)(unsafe.Add(a, uint32(si+ku<<2))) = al
	sj = *(*int32)(unsafe.Add(a, uint32(t)+188))
	kv = 1
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = sj + kv
	cC = kv
	goto x
ff:
	r9 = 1
	*(*uint8)(unsafe.Add(a, uint32(eR)+73)) = uint8(r9)
	cC = 0
	goto x
dp:
	m.StepsLeft = b - 1
	r7 = Fn3253(m, t+152)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		goto ff
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(t)+156))
	km = r8
	goto dq
e7:
	ko = fH
	goto e8
e9:
	kq = base.I32_wrap_i64(p2)
	goto fa
fb:
	ks = kr
	goto fc
fg:
	kw = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if kw != 0 {
		goto fh
	}
	ky = 0
	m.StepsLeft = b - 1
	Fn10874(m, ky, ky)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	m.StepsLeft = b - 1
	sg = Fn3372(m, t+184)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		goto fg
	}
	sh = *(*int32)(unsafe.Add(a, uint32(t)+188))
	ku = sh
	goto fe
fh:
	kx = 1
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = kw - kx
	*(*uint8)(unsafe.Add(a, uint32(eR)+73)) = uint8(kx)
	cC = 0
	goto x
ay:
	if kH == 0 {
		am = aE
		goto i
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if st == 1 {
		goto fi
	}
fj:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = fM
	kN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if kN != 0 {
		goto fk
	}
	kO = -1
fl:
	sL = *(*int32)(unsafe.Add(a, uint32(s)+56))
	sM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	sN = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if sN == fM {
		goto fm
	}
	lb = fM
fn:
	sY = *(*int32)(unsafe.Add(a, uint32(e)+208))
	cL = sY + lb<<4
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = kO
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = sM
	*(*int32)(unsafe.Add(a, uint32(cL))) = sL
	sZ = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = sZ + 1
	lc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if lc != 0 {
		goto fo
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cM == 0 {
		fX = e
		goto az
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cM)+420))
	if ld == 0 {
		fX = cM
		goto az
	}
	le = cM
	lf = ld
fp:
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(lf)+50)))
	lh = le
	fZ = s0
fq:
	if uint32(fZ) < 65535 {
		li = fZ
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8471142
	m.StepsLeft = b - 1
	Fn2962(m, lh, 0, 136, d)
	a = m.M
	b = m.StepsLeft
	am = aE
	goto i
fr:
	kG = 0
	m.StepsLeft = b - 1
	Fn10874(m, kG, kG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	sk = *(*int32)(unsafe.Add(a, uint32(kz)+152))
	kB = sk + cD*20
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+16)))
	if uint32(kC) <= 13 {
		goto fs
	}
ft:
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+17)))
	kE = int32(uint32(sl&2) >> 1)
fu:
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(kE)
	fI = *(*int32)(unsafe.Add(a, uint32(e)+320))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = fI
	sm = *(*int32)(unsafe.Add(a, uint32(e)+324))
	if sm == fI {
		goto fv
	}
	kF = fI
fw:
	fJ = kF + 1
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = fJ
	if fJ == 0 {
		goto fr
	}
	sp = *(*int32)(unsafe.Add(a, uint32(e)+316))
	*(*int32)(unsafe.Add(a, uint32(sp+fJ<<2-4))) = cD | 1610612736
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+364)))
	if sq == 0 {
		goto fx
	}
fy:
	kH = 1
	goto ay
fs:
	kD = 1
	if kD<<(uint(kC)%32)&12800 != 0 {
		kE = kD
		goto fu
	}
	goto ft
fv:
	m.StepsLeft = b - 1
	sn = Fn1084(m, e+312, 1)
	a = m.M
	b = m.StepsLeft
	if sn != 0 {
		so = *(*int32)(unsafe.Add(a, uint32(e)+320))
		kF = so
		goto fw
	}
	kH = 0
	goto ay
fx:
	sr = *(*int32)(unsafe.Add(a, uint32(s)+56))
	ss = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+364)) = uint8(ss)
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = sr
	goto fy
fi:
	su = 214
	sv = *(*int32)(unsafe.Add(a, uint32(s)+56))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kI = cE + 5
	if kI < 0 {
		goto fz
	}
	sy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(sy-cE) <= 4 {
		goto fA
	}
	kJ = kI
fB:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kJ
	sB = 25498672
	sC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if sC&1 != 0 {
		goto fC
	}
fD:
	sE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kK = sE + cE
	*(*int32)(unsafe.Add(a, uint32(kK)+1)) = sv
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(su)
	kL = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if 0 <= kL {
		kM = kL
		goto fE
	}
	sF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(sF+cE)+1)))
	kM = sG + 2
fE:
	sH = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	sI = *(*int32)(unsafe.Add(a, uint32(e)+184))
	fK = sH + (sI - kM)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = fK
	sJ = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(sJ) < uint32(fK) {
		goto fF
	}
fG:
	fL = 1
aA:
	if fL == 0 {
		am = aE
		goto i
	}
	goto fj
fz:
	sw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sx = 1
	*(*uint8)(unsafe.Add(a, uint32(sw)+74)) = uint8(sx)
	fL = 0
	goto aA
fA:
	m.StepsLeft = b - 1
	sz = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if sz != 0 {
		sA = *(*int32)(unsafe.Add(a, uint32(e)+20))
		kJ = sA + 5
		goto fB
	}
	fL = 0
	goto aA
fC:
	sD = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = sD + 1
	goto fD
fF:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = fK
	goto fG
fk:
	sK = *(*int32)(unsafe.Add(a, uint32(kN)+60))
	kO = sK
	goto fl
fm:
	O = e + 204
	kP = 1
	kQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kQ == 16 {
		goto fH
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if br == 0 {
		goto fI
	}
	if 67108863 < uint32(br) {
		goto fJ
	}
	fO = 1
	kT = br << 5
	kU = br
	fP = br<<(uint(fO)%32) | base.B2i32(15 < uint32(fO<<(uint(0-base.I32_clz(kT-fO))%32)-kT))
fK:
	kV = fP << 4
	m.StepsLeft = b - 1
	kW = Fn1061(m, kV)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		k4 = kU
		fU = kQ
		fV = kW
		goto aB
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if fQ&1 != 0 {
		goto fL
	}
	sP = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+73)) = uint8(sP)
	bs = 0
y:
	if bs == 0 {
		am = aE
		goto i
	}
	sX = *(*int32)(unsafe.Add(a, uint32(e)+212))
	lb = sX
	goto fn
O:
	bs = fW
	goto y
aC:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = la
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = k9
	fW = 1
	goto O
aB:
	if k4 == 0 {
		goto fM
	}
	cJ = fV
	cK = fU
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C1 = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = C2
	k5 = 16
	k6 = cK + k5
	k7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(k6) < uint32(k7+sW<<4) {
		cJ = cJ + k5
		cK = k6
		goto fN
	}
	k8 = k7
fO:
	m.StepsLeft = b - 1
	Fn1062(m, k8)
	a = m.M
	b = m.StepsLeft
	k9 = fV
	la = fP
	goto aC
fL:
	cI = 0
	k2 = fQ & -2
	sT = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	m.StepsLeft = b - 1
	k3 = Fn5610(m, sT, cI, kV, cI, k2)
	a = m.M
	b = m.StepsLeft
	if k3 == cI {
		fW = cI
		goto O
	}
	sU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k4 = sU
	fU = sV
	fV = k3
	goto aB
aD:
	kZ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if kZ != 0 {
		goto fP
	}
fQ:
	k9 = fT
	la = kP
	goto aC
fR:
	cF = 0
	kX = fN & -2
	sR = *(*int32)(unsafe.Add(a, uint32(kX)+112))
	m.StepsLeft = b - 1
	kY = Fn5610(m, sR, cF, 16, cF, kX)
	a = m.M
	b = m.StepsLeft
	if kY == cF {
		fW = cF
		goto O
	}
	sS = *(*int32)(unsafe.Add(a, uint32(e+208)))
	fS = sS
	fT = kY
	goto aD
fH:
	kR = 16
	m.StepsLeft = b - 1
	kS = Fn1061(m, kR)
	a = m.M
	b = m.StepsLeft
	if kS != 0 {
		fS = kR
		fT = kS
		goto aD
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)))
	if fN&1 != 0 {
		goto fR
	}
	sO = 1
	*(*uint8)(unsafe.Add(a, uint32(fN)+73)) = uint8(sO)
	bs = 0
	goto y
fJ:
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if fR&1 != 0 {
		goto fS
	}
	sQ = 1
	*(*uint8)(unsafe.Add(a, uint32(fR)+74)) = uint8(sQ)
	bs = 0
	goto y
fI:
	kU = 0
	fP = kP
	goto fK
fS:
	m.StepsLeft = b - 1
	Fn6732(m, fR&-2)
	a = m.M
	b = m.StepsLeft
	bs = 0
	goto y
fP:
	cG = fT
	cH = fS
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = C0
	k0 = 16
	k1 = cH + k0
	if uint32(k1) < uint32(fS+kZ<<4) {
		cG = cG + k0
		cH = k1
		goto fT
	}
	goto fQ
fM:
	k8 = fU
	goto fO
az:
	lg = *(*int32)(unsafe.Add(a, uint32(fX)+400))
	fY = *(*int32)(unsafe.Add(a, uint32(lg)+460))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+52)))
	switch s1 {
	case 0:
		goto fU
	case 1:
		goto fV
	case 2:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	le = e
	lf = lc
	goto fp
P:
	s4 = *(*int32)(unsafe.Add(a, uint32(lg)+388))
	lh = fX
	fZ = s4
	goto fq
fV:
	s3 = *(*int32)(unsafe.Add(a, uint32(fY)+48))
	if s3 == -1 {
		goto as
	}
	goto P
fU:
	s2 = *(*int32)(unsafe.Add(a, uint32(fY)+40))
	if s2 != 0 {
		goto P
	}
	goto as
cM:
	N = 0
	goto c
cN:
	ll = l3
	goto cO
cP:
	lm = bd
	goto cQ
aE:
	f6 = 536871018
	aY = 0
	ts = m.G0
	G = ts - 48
	m.G0 = G
	m.StepsLeft = b - 1
	tt = Fn3011(m, l0, 88, lm)
	a = m.M
	b = m.StepsLeft
	if tt == aY {
		aI = aY
		goto o
	}
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = lx
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = f6
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(lx)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l0
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, G+32, ly, f6)
	a = m.M
	b = m.StepsLeft
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+40)))
	if tu != 0 {
		goto fW
	}
	m.StepsLeft = b - 1
	Fn3088(m, G+24, ly, l0, f6)
	a = m.M
	b = m.StepsLeft
fX:
	lz = G + 4
	m.StepsLeft = b - 1
	tv = Fn3142(m, lz)
	a = m.M
	b = m.StepsLeft
	if tv == 0 {
		aI = aY
		goto o
	}
	m.StepsLeft = b - 1
	tw = Fn3143(m, lz)
	a = m.M
	b = m.StepsLeft
	if tw == 0 {
		aI = aY
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lA = f7 + 1
	if lA < 0 {
		goto fY
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f7 == tz {
		goto fZ
	}
	lB = lA
f0:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lB
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tD = 226
	*(*uint8)(unsafe.Add(a, uint32(tC+f7))) = uint8(tD)
	tE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	f8 = 1
	f9 = tE - f8
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = f9
	tF = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(f9) <= uint32(tF) {
		aI = f8
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f9
	aI = f8
o:
	m.G0 = G + 48
	if aI != 0 {
		goto s
	}
	N = 0
	goto c
f1:
	if bt&1 == 0 {
		goto s
	}
	goto aE
w:
	lw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if lw != 0 {
		aG = bt
		ar = lw
		goto ac
	}
	goto f1
cS:
	lv = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if lv != 0 {
		aG = lp
		ar = lv
		goto ac
	}
	goto aE
cR:
	if ln != 1104 {
		bt = aG
		goto w
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(lo))))
	if ta == 1032 {
		f1 = aG
		f2 = lo
		goto ad
	}
	bt = aG
	goto w
cT:
	C3 = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = C3
	goto cU
cV:
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tk = 1
	*(*uint8)(unsafe.Add(a, uint32(tj)+74)) = uint8(tk)
	aH = aX
	goto n
cW:
	m.StepsLeft = b - 1
	tm = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if tm == 0 {
		aH = aX
		goto n
	}
	tn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lu = tn + 1
	goto cX
fW:
	C4 = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = C4
	goto fX
fY:
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ty = 1
	*(*uint8)(unsafe.Add(a, uint32(tx)+74)) = uint8(ty)
	aI = aY
	goto o
fZ:
	m.StepsLeft = b - 1
	tA = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if tA == 0 {
		aI = aY
		goto o
	}
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lB = tB + 1
	goto f0
Q:
	mV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(mV)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mV)
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if wF != 1077 {
		aZ = mW
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(mW)+20))
	mX = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if mX == 0 {
		aZ = bx
		goto z
	}
	aJ = mX
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if mY != 1104 {
		goto f3
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+24)))
	if wK != 1 {
		goto aF
	}
A:
	mZ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if mZ != 0 {
		aJ = mZ
		goto f2
	}
	aZ = bx
z:
	ao = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	w0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if l2 != 1 {
		goto B
	}
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+68)))
	if m3&2048 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+60)) = l3
	w1 = m3 | 2048
	*(*uint16)(unsafe.Add(a, uint32(ao)+68)) = uint16(w1)
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+89)))
	if w2&1 == 0 {
		goto B
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	dg = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m4 = *(*int32)(unsafe.Add(a, uint32(dg)+68))
	if uint32(gF) < uint32(m4) {
		goto f4
	}
	m.StepsLeft = b - 1
	Fn10874(m, gF, m4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	wx = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if uint32(wx-gc) <= 1 {
		goto f6
	}
	mS = lK
f7:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = mS
	wA = *(*int32)(unsafe.Add(a, uint32(H)+300))
	mT = 1
	*(*int32)(unsafe.Add(a, uint32(H)+300)) = wA + mT
	wB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	mU = wB + gc
	*(*uint8)(unsafe.Add(a, uint32(mU)+1)) = uint8(lH)
	wC = 58
	*(*uint8)(unsafe.Add(a, uint32(mU))) = uint8(wC)
	wD = *(*int32)(unsafe.Add(a, uint32(H)+184))
	gE = wD + mT
	*(*int32)(unsafe.Add(a, uint32(H)+184)) = gE
	wE = *(*int32)(unsafe.Add(a, uint32(H)+180))
	if uint32(gE) <= uint32(wE) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H)+180)) = gE
	goto Q
bO:
	lC = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if lC != 0 {
		goto f8
	}
	lH = 0
f9:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = bd
	lI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(base.B2i32(l2 == lI))
	lJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(lJ)
	H = *(*int32)(unsafe.Add(a, uint32(c)+96))
	gc = *(*int32)(unsafe.Add(a, uint32(H)+20))
	lK = gc + lI
	if lJ <= lK {
		goto f5
	}
	tH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	tI = 1
	*(*uint8)(unsafe.Add(a, uint32(tH)+74)) = uint8(tI)
	N = 0
	goto c
f8:
	ga = lC
	lD = 0
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(ga))))
	gb = lD + base.B2i32(tG == 1104)
	lE = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	if lE != 0 {
		ga = lE
		lD = gb
		goto ga
	}
	lF = 255
	if lF <= gb {
		goto gb
	}
	lG = gb
gc:
	lH = lG
	goto f9
gb:
	lG = lF
	goto gc
a:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if wr != 0 {
		goto gd
	}
ge:
	m.G0 = q + 48
	if p != 0 {
		goto Q
	}
	N = 0
	goto c
bP:
	tK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	tL = 1
	*(*uint8)(unsafe.Add(a, uint32(tK)+74)) = uint8(tL)
	p = bu
	goto a
bQ:
	m.StepsLeft = b - 1
	tN = Fn11124(m, Y+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if tN == 0 {
		p = bu
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	lN = tO + 1
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(Y)+180)) = lO
	goto bT
bU:
	tS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tT = 1
	*(*uint8)(unsafe.Add(a, uint32(tS)+74)) = uint8(tT)
	p = 0
	goto a
bV:
	m.StepsLeft = b - 1
	tV = Fn11124(m, Z+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if tV != 0 {
		tW = *(*int32)(unsafe.Add(a, uint32(Z)+20))
		lQ = tW + 1
		goto bW
	}
	p = 0
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(Z)+180)) = gf
	goto bY
bZ:
	t1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t2 = 1
	*(*uint8)(unsafe.Add(a, uint32(t1)+74)) = uint8(t2)
	p = 0
	goto a
b0:
	m.StepsLeft = b - 1
	t4 = Fn11124(m, aa+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if t4 != 0 {
		t5 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
		lS = t5 + 1
		goto b1
	}
	p = 0
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(aa)+180)) = gh
	goto b3
b4:
	t9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ua = 1
	*(*uint8)(unsafe.Add(a, uint32(t9)+74)) = uint8(ua)
	p = 0
	goto a
b5:
	m.StepsLeft = b - 1
	uc = Fn11124(m, I+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if uc != 0 {
		ud = *(*int32)(unsafe.Add(a, uint32(I)+20))
		lV = ud + 1
		goto b6
	}
	p = 0
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(I)+180)) = gj
	goto b8
b9:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	um = *(*int32)(unsafe.Add(a, uint32(cQ)+140))
	un = *(*int32)(unsafe.Add(a, uint32(cQ)+144))
	*(*int32)(unsafe.Add(a, uint32(um+un<<2))) = lX
	uo = *(*int32)(unsafe.Add(a, uint32(cQ)+144))
	*(*int32)(unsafe.Add(a, uint32(cQ)+144)) = uo + 1
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	goto ca
cb:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	uB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	uC = 1
	*(*uint8)(unsafe.Add(a, uint32(uB)+74)) = uint8(uC)
	p = an
	goto a
cd:
	m.StepsLeft = b - 1
	uE = Fn11124(m, ab+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if uE == 0 {
		p = an
		goto a
	}
	uF = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	l6 = uF + 1
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(ab)+180)) = gm
	goto cg
ch:
	cS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	uP = *(*int32)(unsafe.Add(a, uint32(cS)+140))
	uQ = *(*int32)(unsafe.Add(a, uint32(cS)+144))
	*(*int32)(unsafe.Add(a, uint32(uP+uQ<<2))) = l8
	uR = *(*int32)(unsafe.Add(a, uint32(cS)+144))
	*(*int32)(unsafe.Add(a, uint32(cS)+144)) = uR + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto ci
cl:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = -1
	m.StepsLeft = b - 1
	uX = Fn2991(m, gn, bw+12)
	a = m.M
	b = m.StepsLeft
	if uX == 0 {
		cY = l7
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	l9 = cU - cT
	ma = 0
	if base.B2i32(l9 < cU)^base.B2i32(ma < cT) == ma {
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	uZ = *(*int32)(unsafe.Add(a, uint32(g)))
	mf = uZ
	goto ck
gg:
	uY = *(*int32)(unsafe.Add(a, uint32(gn)+16))
	cV = cT
	mb = l9
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = cV + (uY + 1)
	gp = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = mb
	if gp == 0 {
		goto gi
	}
	cW = cV + gp
	if base.B2i32(gp < 0) != base.B2i32(cW < cV) {
		goto gf
	}
	md = cU - cW
	me = 0
	if base.B2i32(md < cU)^base.B2i32(me < cW) == me {
		cV = cW
		mb = md
		goto gj
	}
	goto gh
cm:
	u8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	u9 = 1
	*(*uint8)(unsafe.Add(a, uint32(u8)+74)) = uint8(u9)
	gr = 0
	goto X
cn:
	m.StepsLeft = b - 1
	vb = Fn2959(m, w+12, 1)
	a = m.M
	b = m.StepsLeft
	if vb != 0 {
		vc = *(*int32)(unsafe.Add(a, uint32(w)+20))
		mi = vc + 1
		goto co
	}
	gr = 0
	goto X
cp:
	vf = *(*int32)(unsafe.Add(a, uint32(w)+300))
	*(*int32)(unsafe.Add(a, uint32(w)+300)) = vf + 1
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = gq
	goto ct
cu:
	vm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	vn = 1
	*(*uint8)(unsafe.Add(a, uint32(vm)+74)) = uint8(vn)
	gu = 0
	goto Y
cv:
	m.StepsLeft = b - 1
	vp = Fn11124(m, J+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if vp == 0 {
		gu = 0
		goto Y
	}
	vq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	mm = vq + 2
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(J)+180)) = gt
	goto cy
cz:
	vx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	vy = 1
	*(*uint8)(unsafe.Add(a, uint32(vx)+74)) = uint8(vy)
	gw = 0
	goto Z
cA:
	m.StepsLeft = b - 1
	vA = Fn2959(m, x+12, 1)
	a = m.M
	b = m.StepsLeft
	if vA != 0 {
		vB = *(*int32)(unsafe.Add(a, uint32(x)+20))
		mr = vB + 1
		goto cB
	}
	gw = 0
	goto Z
cC:
	vE = *(*int32)(unsafe.Add(a, uint32(x)+300))
	*(*int32)(unsafe.Add(a, uint32(x)+300)) = vE + 1
	goto cD
cF:
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = gv
	goto cG
gk:
	if da == 0 {
		p = an
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	vX = 61
	db = *(*int32)(unsafe.Add(a, uint32(y)+20))
	mJ = db + 1
	if mJ < 0 {
		goto gl
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if db == v0 {
		goto gm
	}
	mK = mJ
gn:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = mK
	v3 = 25497448
	v4 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if v4&1 != 0 {
		goto gp
	}
gq:
	v6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*uint8)(unsafe.Add(a, uint32(v6+db))) = uint8(vX)
	mL = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	if 0 <= mL {
		mM = mL
		goto gr
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	v8 = int32(*(*uint16)(unsafe.Add(a, uint32(v7+db)+1)))
	mM = v8 + 2
gr:
	v9 = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	wa = *(*int32)(unsafe.Add(a, uint32(y)+184))
	gA = v9 + (wa - mM)
	*(*int32)(unsafe.Add(a, uint32(y)+184)) = gA
	wb = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if uint32(wb) < uint32(gA) {
		goto gs
	}
gt:
	gB = 1
aG:
	if gB == 0 {
		p = an
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	wc = 231
	dc = *(*int32)(unsafe.Add(a, uint32(z)+20))
	mN = dc + 1
	if mN < 0 {
		goto gu
	}
	wf = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if dc == wf {
		goto gv
	}
	mO = mN
gw:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = mO
	wi = 25498808
	wj = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if wj&1 != 0 {
		goto gx
	}
gy:
	wl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*uint8)(unsafe.Add(a, uint32(wl+dc))) = uint8(wc)
	mP = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	if 0 <= mP {
		mQ = mP
		goto gz
	}
	wm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(wm+dc)+1)))
	mQ = wn + 2
gz:
	wo = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	wp = *(*int32)(unsafe.Add(a, uint32(z)+184))
	gC = wo + (wp - mQ)
	*(*int32)(unsafe.Add(a, uint32(z)+184)) = gC
	wq = *(*int32)(unsafe.Add(a, uint32(z)+180))
	if uint32(wq) < uint32(gC) {
		goto gA
	}
gB:
	gD = 1
aH:
	p = gD
	goto a
cH:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	vO = *(*int32)(unsafe.Add(a, uint32(c1)+140))
	vP = *(*int32)(unsafe.Add(a, uint32(c1)+144))
	*(*int32)(unsafe.Add(a, uint32(vO+vP<<2))) = mu
	vQ = *(*int32)(unsafe.Add(a, uint32(c1)+144))
	*(*int32)(unsafe.Add(a, uint32(c1)+144)) = vQ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto cI
C:
	m.G0 = au + 16
	goto gk
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c6 == -1 {
		goto gC
	}
	mC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = -1
	m.StepsLeft = b - 1
	gy = Fn2991(m, mC, au+12)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		da = gy
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mD = c7 - c6
	mE = 0
	if base.B2i32(mD < c7)^base.B2i32(mE < c6) == mE {
		goto gD
	}
gE:
	goto v
cJ:
	da = 0
	goto C
cK:
	vV = *(*int32)(unsafe.Add(a, uint32(mv)+16))
	c4 = c2
	my = mw
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = c4 + (vV + 1)
	gx = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = my
	if gx == 0 {
		goto ab
	}
	c5 = c4 + gx
	if base.B2i32(gx < 0) != base.B2i32(c5 < c4) {
		goto v
	}
	mA = c3 - c5
	mB = 0
	if base.B2i32(mA < c3)^base.B2i32(mB < c5) == mB {
		c4 = c5
		my = mA
		goto gF
	}
	goto v
gC:
	da = 1
	goto C
gD:
	vW = *(*int32)(unsafe.Add(a, uint32(mC)+16))
	c8 = c6
	mF = mD
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = c8 + (vW + 1)
	gz = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mF
	if gz == 0 {
		da = gy
		goto C
	}
	c9 = c8 + gz
	if base.B2i32(gz < 0) != base.B2i32(c9 < c8) {
		goto v
	}
	mH = c7 - c9
	mI = 0
	if base.B2i32(mH < c7)^base.B2i32(mI < c9) == mI {
		c8 = c9
		mF = mH
		goto gG
	}
	goto gE
gl:
	vY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vZ = 1
	*(*uint8)(unsafe.Add(a, uint32(vY)+74)) = uint8(vZ)
	gB = 0
	goto aG
gm:
	m.StepsLeft = b - 1
	v1 = Fn2959(m, y+12, 1)
	a = m.M
	b = m.StepsLeft
	if v1 != 0 {
		v2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
		mK = v2 + 1
		goto gn
	}
	gB = 0
	goto aG
gp:
	v5 = *(*int32)(unsafe.Add(a, uint32(y)+300))
	*(*int32)(unsafe.Add(a, uint32(y)+300)) = v5 + 1
	goto gq
gs:
	*(*int32)(unsafe.Add(a, uint32(y)+180)) = gA
	goto gt
gu:
	wd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	we = 1
	*(*uint8)(unsafe.Add(a, uint32(wd)+74)) = uint8(we)
	gD = 0
	goto aH
gv:
	m.StepsLeft = b - 1
	wg = Fn2959(m, z+12, 1)
	a = m.M
	b = m.StepsLeft
	if wg != 0 {
		wh = *(*int32)(unsafe.Add(a, uint32(z)+20))
		mO = wh + 1
		goto gw
	}
	gD = 0
	goto aH
gx:
	wk = *(*int32)(unsafe.Add(a, uint32(z)+300))
	*(*int32)(unsafe.Add(a, uint32(z)+300)) = wk + 1
	goto gy
gA:
	*(*int32)(unsafe.Add(a, uint32(z)+180)) = gC
	goto gB
gd:
	mR = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if mR != 0 {
		goto gH
	}
gI:
	wv = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ww = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(wv))) = ww
	goto ge
gH:
	dd = *(*int32)(unsafe.Add(a, uint32(q)+36))
	ws = *(*int32)(unsafe.Add(a, uint32(dd)+140))
	wt = *(*int32)(unsafe.Add(a, uint32(dd)+144))
	*(*int32)(unsafe.Add(a, uint32(ws+wt<<2))) = mR
	wu = *(*int32)(unsafe.Add(a, uint32(dd)+144))
	*(*int32)(unsafe.Add(a, uint32(dd)+144)) = wu + 1
	goto gI
f6:
	m.StepsLeft = b - 1
	wy = Fn11124(m, H+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if wy != 0 {
		wz = *(*int32)(unsafe.Add(a, uint32(H)+20))
		mS = wz + 2
		goto f7
	}
	N = 0
	goto c
d:
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if Cb == 0 {
		N = D
		goto c
	}
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if Cc != 0 {
		goto gJ
	}
gK:
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if Cl == 0 {
		N = D
		goto c
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pR != 0 {
		goto gL
	}
gM:
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cq
	N = D
	goto c
gN:
	m0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(m0)
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	wL = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if wM == aK {
		goto gO
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	goto gN
f3:
	if mY&65533 != 1100 {
		goto A
	}
	wG = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wH = int32(*(*uint16)(unsafe.Add(a, uint32(wG))))
	if wH != 1032 {
		goto A
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+24)))
	if wI != 0 {
		goto A
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if wJ == 0 {
		goto A
	}
	goto aF
gP:
	if wW == 0 {
		D = aK
		goto d
	}
	wX = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(wX)+76)))
	if wY&2 != 0 {
		aZ = bx
		goto z
	}
	m.StepsLeft = b - 1
	wZ = Fn3053(m, l0, c+96, R, 1)
	a = m.M
	b = m.StepsLeft
	if wZ == 0 {
		D = aK
		goto d
	}
	aZ = bx
	goto z
gQ:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = de + 424
	wN = *(*int32)(unsafe.Add(a, uint32(de)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = wN
	*(*int32)(unsafe.Add(a, uint32(de)+424)) = c + 4
	wO = *(*int32)(unsafe.Add(a, uint32(de)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+80))
	wQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(wQ)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = wP
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if wR != 0 {
		goto gQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = df + 420
	wS = *(*int32)(unsafe.Add(a, uint32(df)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = wS
	m1 = c + 24
	*(*int32)(unsafe.Add(a, uint32(df)+420)) = m1
	wT = *(*int32)(unsafe.Add(a, uint32(df)+4))
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+80))
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(m2)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = -4294967296
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+74)) = uint16(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(m2)
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = wU
	wV = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	wW = Fn3100(m, m1, wV, 2, wL, m0)
	a = m.M
	b = m.StepsLeft
	goto gP
B:
	ap = 0
	m.StepsLeft = b - 1
	w8 = Fn3022(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	if w8 == ap {
		D = ap
		goto d
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if w9 == 0 {
		goto aI
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if xa != 0 {
		goto gR
	}
gS:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if xn != 0 {
		goto gT
	}
gU:
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if xu == 0 {
		goto aI
	}
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if xv != 0 {
		goto gV
	}
gW:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if xE != 0 {
		goto gX
	}
gY:
	xK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(xK)
aI:
	f = c + 96
	if w0&262144 == 0 {
		goto aJ
	}
	ni = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	nj = 1
	xL = 0
	nk = nj
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)+20))
	nl = do + 4
	if nl < 0 {
		goto g0
	}
	xM = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if uint32(xM-do) <= 3 {
		goto g1
	}
	nm = nl
g2:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = nm
	xP = *(*int32)(unsafe.Add(a, uint32(P)+16))
	xQ = 230
	*(*uint8)(unsafe.Add(a, uint32(xP+do))) = uint8(xQ)
	xR = *(*int32)(unsafe.Add(a, uint32(P)+184))
	gH = xR + 1
	*(*int32)(unsafe.Add(a, uint32(P)+184)) = gH
	xS = *(*int32)(unsafe.Add(a, uint32(P)+180))
	if uint32(xS) < uint32(gH) {
		goto g3
	}
g4:
	xT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	nn = xT + do
	*(*uint16)(unsafe.Add(a, uint32(nn)+1)) = uint16(nj)
	*(*uint8)(unsafe.Add(a, uint32(nn+3))) = uint8(xL)
	no = nk - 1
	if no != 0 {
		nk = no
		goto gZ
	}
	gI = 1
aK:
	if gI == 0 {
		gU = ni
		goto aL
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	np = gJ + 1
	if np < 0 {
		goto g5
	}
	xY = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if gJ == xY {
		goto g6
	}
	nq = np
g7:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = nq
	x1 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	x2 = 113
	*(*uint8)(unsafe.Add(a, uint32(x1+gJ))) = uint8(x2)
	x3 = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	gK = x3 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+184)) = gK
	x4 = *(*int32)(unsafe.Add(a, uint32(ad)+180))
	if uint32(gK) <= uint32(x4) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+180)) = gK
aJ:
	nr = 0
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+200)))
	if x5 != 1 {
		goto aM
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	x6 = 2
	x7 = 0
	ns = 1
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	nt = dp + 4
	if nt < 0 {
		goto g9
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if uint32(x8-dp) <= 3 {
		goto ha
	}
	nu = nt
hb:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = nu
	yb = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	yc = 230
	*(*uint8)(unsafe.Add(a, uint32(yb+dp))) = uint8(yc)
	yd = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	gL = yd + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+184)) = gL
	ye = *(*int32)(unsafe.Add(a, uint32(Q)+180))
	if uint32(ye) < uint32(gL) {
		goto hc
	}
hd:
	yf = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	nv = yf + dp
	*(*uint16)(unsafe.Add(a, uint32(nv)+1)) = uint16(x6)
	*(*uint8)(unsafe.Add(a, uint32(nv+3))) = uint8(x7)
	nw = ns - 1
	if nw != 0 {
		ns = nw
		goto g8
	}
	gM = 1
aN:
	if gM == 0 {
		gS = nr
		goto aO
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	gN = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	nx = gN + 2
	if nx < 0 {
		gT = ae
		goto R
	}
	yi = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if uint32(yi-gN) <= 1 {
		goto he
	}
	ny = nx
hf:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ny
	yl = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ym = 112
	*(*uint16)(unsafe.Add(a, uint32(yl+gN))) = uint16(ym)
	yn = *(*int32)(unsafe.Add(a, uint32(ae)+184))
	gO = yn - 1
	*(*int32)(unsafe.Add(a, uint32(ae)+184)) = gO
	yo = *(*int32)(unsafe.Add(a, uint32(ae)+180))
	if uint32(gO) <= uint32(yo) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+180)) = gO
aM:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	gP = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	nz = gP + 1
	if nz < 0 {
		gT = aq
		goto R
	}
	yp = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if gP == yp {
		goto hg
	}
	nA = nz
hh:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = nA
	ys = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	yt = 231
	*(*uint8)(unsafe.Add(a, uint32(ys+gP))) = uint8(yt)
	nB = *(*int32)(unsafe.Add(a, uint32(aq)+184))
	yu = *(*int32)(unsafe.Add(a, uint32(aq)+180))
	if uint32(yu) < uint32(nB) {
		goto hi
	}
hj:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	gQ = *(*int32)(unsafe.Add(a, uint32(af)+20))
	nC = gQ + 1
	if nC < 0 {
		gT = af
		goto R
	}
	yv = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if gQ == yv {
		goto hk
	}
	nD = nC
hl:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = nD
	yy = *(*int32)(unsafe.Add(a, uint32(af)+16))
	yz = 229
	*(*uint8)(unsafe.Add(a, uint32(yy+gQ))) = uint8(yz)
	yA = *(*int32)(unsafe.Add(a, uint32(af)+184))
	gR = yA + 2
	*(*int32)(unsafe.Add(a, uint32(af)+184)) = gR
	yB = *(*int32)(unsafe.Add(a, uint32(af)+180))
	if uint32(yB) < uint32(gR) {
		goto hm
	}
hn:
	nE = 0
	yC = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	yD = Fn3011(m, yC, 64, 536871282)
	a = m.M
	b = m.StepsLeft
	if yD == nE {
		by = nE
		goto D
	}
	yE = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	yF = Fn3011(m, yE, 63, 536870971)
	a = m.M
	b = m.StepsLeft
	gS = yF
aO:
	by = gS
D:
	gU = by
aL:
	nF = gU
ho:
	if nF == 0 {
		D = ap
		goto d
	}
	m.StepsLeft = b - 1
	yI = Fn3054(m, l0, R, 1)
	a = m.M
	b = m.StepsLeft
	if yI == 0 {
		D = ap
		goto d
	}
	m.StepsLeft = b - 1
	yJ = Fn3053(m, l0, f, R, 2)
	a = m.M
	b = m.StepsLeft
	if yJ == 0 {
		D = ap
		goto d
	}
	m.StepsLeft = b - 1
	yK = Fn3054(m, l0, R, 2)
	a = m.M
	b = m.StepsLeft
	if yK == 0 {
		D = ap
		goto d
	}
	m.StepsLeft = b - 1
	yL = Fn3055(m, l0, R, f, 1)
	a = m.M
	b = m.StepsLeft
	if yL == 0 {
		D = ap
		goto d
	}
	yM = m.G0
	K = yM - 48
	m.G0 = K
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	gV = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	nG = gV + 1
	if nG < 0 {
		goto hp
	}
	yP = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if gV == yP {
		goto hq
	}
	nH = nG
hr:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = nH
	yS = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	yT = 226
	*(*uint8)(unsafe.Add(a, uint32(yS+gV))) = uint8(yT)
	yU = *(*int32)(unsafe.Add(a, uint32(ag)+184))
	gW = yU - 1
	*(*int32)(unsafe.Add(a, uint32(ag)+184)) = gW
	yV = *(*int32)(unsafe.Add(a, uint32(ag)+180))
	if uint32(yV) < uint32(gW) {
		goto hs
	}
ht:
	av = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if av == 0 {
		goto aP
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f)))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = gY
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = av
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = gX
	aw = K + 32
	bz = *(*int32)(unsafe.Add(a, uint32(gX)+420))
	a2 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+392)))
	if yW != 0 {
		goto hu
	}
	nW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if nW == 0 {
		goto p
	}
	dr = a2 + 8
	nX = nW << 4
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if y0 == av {
		n2 = dr
		g4 = gY
		goto aQ
	}
	nY = 16
	nZ = nX - nY
	if nZ != 0 {
		dr = dr + nY
		nX = nZ
		goto hv
	}
p:
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+24)))
	n5 = 0
	if base.B2i32(y2 == n5)|base.B2i32(av == 536871015) == n5 {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
aR:
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+40)))
	if y4 != 0 {
		goto hx
	}
	m.StepsLeft = b - 1
	Fn3088(m, K+24, bz, gX, av)
	a = m.M
	b = m.StepsLeft
hy:
	n6 = 0
	n7 = K + 4
	m.StepsLeft = b - 1
	y5 = Fn3142(m, n7)
	a = m.M
	b = m.StepsLeft
	if y5 == n6 {
		bB = n6
		goto E
	}
	m.StepsLeft = b - 1
	y6 = Fn3143(m, n7)
	a = m.M
	b = m.StepsLeft
	if y6 != 0 {
		goto aP
	}
	bB = 0
E:
	m.G0 = K + 48
	if bB == 0 {
		D = ap
		goto d
	}
	n8 = 0
	y7 = m.G0
	L = y7 - 48
	m.G0 = L
	n9 = 1
	oa = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if oa == n8 {
		u = n9
		goto b
	}
	ds = oa
	ob = n8
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	if oc == 1104 {
		goto hA
	}
	od = base.B2i32(oc == 1103)
hB:
	dt = od + ob
	oe = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if oe != 0 {
		ds = oe
		ob = dt
		goto hz
	}
	if dt == 0 {
		u = n9
		goto b
	}
	ax = L + 16
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	g5 = 536871020
	a3 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+392)))
	if y9 != 0 {
		goto hC
	}
	or = *(*int32)(unsafe.Add(a, uint32(a3)))
	if or == 0 {
		goto q
	}
	du = a3 + 8
	os = or << 4
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = *(*int32)(unsafe.Add(a, uint32(du)))
	if zd == g5 {
		ox = du
		hc = 0
		goto aS
	}
	ot = 16
	ou = os - ot
	if ou != 0 {
		du = du + ot
		os = ou
		goto hD
	}
q:
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+24)))
	oA = 0
	if base.B2i32(zf == oA)|0 == oA {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = 0
aT:
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	if zh != 0 {
		goto hF
	}
	m.StepsLeft = b - 1
	Fn3088(m, L+8, bC, l0, 536871020)
	a = m.M
	b = m.StepsLeft
	Db = *(*int64)(unsafe.Add(a, uint32(L)+8))
	p3 = Db
hG:
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = p3
	*(*int64)(unsafe.Add(a, uint32(L)+28)) = 536871020
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = dv
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = l0
	m.StepsLeft = b - 1
	zi = Fn3141(m, L+16)
	a = m.M
	b = m.StepsLeft
	if zi == dv {
		u = dv
		goto b
	}
	dw = l0 + 12
	oB = dt - 1
	bE = 0
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(oB) <= uint32(bE) {
		goto aU
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oC = hd + 1
	if oC < 0 {
		goto hI
	}
	zl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hd == zl {
		goto hJ
	}
	oD = oC
hK:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oD
	zo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zp = 228
	*(*uint8)(unsafe.Add(a, uint32(zo+hd))) = uint8(zp)
	zq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	he = zq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = he
	zr = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(he) <= uint32(zr) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = he
aU:
	ah = 0
	m.StepsLeft = b - 1
	zs = Fn3000(m, l0, base.F64_convert_i32_u(bE))
	a = m.M
	b = m.StepsLeft
	if zs == ah {
		u = ah
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oE = hf + 1
	if oE < 0 {
		goto hL
	}
	zv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hf == zv {
		goto hM
	}
	oF = oE
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF
	zy = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	oG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = zy + oG
	zz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zA = 77
	*(*uint8)(unsafe.Add(a, uint32(zz+hf))) = uint8(zA)
	zB = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hg = zB - oG
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hg
	zC = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(zC) < uint32(hg) {
		goto hO
	}
hP:
	if uint32(bE) < uint32(oB) {
		goto hQ
	}
	a4 = 1
hR:
	if a4|0 == 0 {
		goto hS
	}
	if base.B2i32(a4 != 1)|1 == 0 {
		goto hT
	}
	if 16777215 < uint32(a4) {
		goto hU
	}
	zR = int32(uint32(a4) >> 16)
	oL = 1
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oM = dx + 4
	if oM < 0 {
		goto S
	}
	zS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(zS-dx) <= 3 {
		goto hW
	}
	oN = oM
hX:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oN
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zW = 230
	*(*uint8)(unsafe.Add(a, uint32(zV+dx))) = uint8(zW)
	zX = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hl = zX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hl
	zY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(zY) < uint32(hl) {
		goto hY
	}
hZ:
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oO = zZ + dx
	*(*uint16)(unsafe.Add(a, uint32(oO)+1)) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(oO+3))) = uint8(zR)
	oP = oL - 1
	if oP != 0 {
		oL = oP
		goto hV
	}
aV:
	ay = 1
j:
	if ay == 0 {
		u = ah
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oQ = dy + 3
	if oQ < 0 {
		goto h0
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(z4-dy) <= 2 {
		goto h1
	}
	oR = oQ
h2:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oR
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = z7 + 1
	z8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oS = z8 + dy
	z9 = 0
	*(*uint8)(unsafe.Add(a, uint32(oS)+2)) = uint8(z9)
	Aa = 121
	*(*uint16)(unsafe.Add(a, uint32(oS))) = uint16(Aa)
	Ab = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ac = int32(*(*uint16)(unsafe.Add(a, uint32(dy+oT)+1)))
	hn = Ab + (Ac ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hn
	Ad = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Ad) < uint32(hn) {
		goto h3
	}
h4:
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oU = ho + 1
	if oU < 0 {
		goto h5
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ho == Ag {
		goto h6
	}
	oV = oT
	oW = oU
h7:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oW
	Ak = 226
	*(*uint8)(unsafe.Add(a, uint32(oV+ho))) = uint8(Ak)
	Al = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hp = Al - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hp
	Am = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Am) < uint32(hp) {
		goto h8
	}
h9:
	oX = bE + 1
	if dt != oX {
		bE = oX
		goto hH
	}
	hq = 536871020
	oY = 0
	An = m.G0
	A = An - 48
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = oY
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = hq
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(oY)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l0
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, A+32, oZ, hq)
	a = m.M
	b = m.StepsLeft
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(A)+40)))
	if Ao != 0 {
		goto ia
	}
	m.StepsLeft = b - 1
	Fn3088(m, A+24, oZ, l0, hq)
	a = m.M
	b = m.StepsLeft
ib:
	aM = 0
	m.StepsLeft = b - 1
	Ap = Fn3142(m, A+4)
	a = m.M
	b = m.StepsLeft
	if Ap == aM {
		az = aM
		goto k
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o0 = hr + 1
	if o0 < 0 {
		goto ic
	}
	o1 = l0 + 12
	As = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hr == As {
		goto id
	}
	o2 = o0
ie:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o2
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Aw = 0
	*(*uint8)(unsafe.Add(a, uint32(Av+hr))) = uint8(Aw)
	Ax = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hs = Ax + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hs
	Ay = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Ay) < uint32(hs) {
		goto ig
	}
ih:
	m.StepsLeft = b - 1
	Az = Fn3143(m, A+4)
	a = m.M
	b = m.StepsLeft
	if Az == 0 {
		az = aM
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o3 = ht + 1
	if o3 < 0 {
		goto ii
	}
	AC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ht == AC {
		goto ij
	}
	o4 = o3
ik:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o4
	AF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AG = 226
	*(*uint8)(unsafe.Add(a, uint32(AF+ht))) = uint8(AG)
	AH = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hu = 1
	hv = AH - hu
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hv
	AI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(hv) <= uint32(AI) {
		az = hu
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hv
	az = hu
k:
	m.G0 = A + 48
	if az == 0 {
		u = ah
		goto b
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if o5 == 0 {
		goto aW
	}
	bF = o5
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AJ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if AJ != 1104 {
		goto aX
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+24)))
	if AK != 1 {
		goto aX
	}
	AL = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(AL))))
	if AM == 1033 {
		goto im
	}
aX:
	o6 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if o6 != 0 {
		bF = o6
		goto il
	}
aW:
	u = 1
b:
	m.G0 = L + 48
	if u == 0 {
		D = ap
		goto d
	}
	hC = 0
	A9 = m.G0
	C = A9 - 48
	m.G0 = C
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+180)))
	if Ba == hC {
		goto aY
	}
	ai = c + 212
	Bb = *(*int32)(unsafe.Add(a, uint32(f)))
	pe = 0
	m.StepsLeft = b - 1
	Bc = Fn3103(m, ai, Bb, pe)
	a = m.M
	b = m.StepsLeft
	if Bc == pe {
		hE = hC
		goto aZ
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+64)))
	if Bd != 0 {
		goto in
	}
io:
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	if Bn == 0 {
		goto aY
	}
	pi = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if pi != 0 {
		goto ip
	}
iq:
	Br = *(*int32)(unsafe.Add(a, uint32(f)+96))
	Bs = *(*int32)(unsafe.Add(a, uint32(f)+100))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bs
	Bt = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(Bt)
aY:
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if Bu == 0 {
		goto a0
	}
	hD = 0
	aj = c + 124
	Bv = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Bw = Fn3103(m, aj, Bv, hD)
	a = m.M
	b = m.StepsLeft
	if Bw == hD {
		hE = hD
		goto aZ
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+64)))
	if Bx != 0 {
		goto ir
	}
is:
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if BH == 0 {
		goto a0
	}
	pm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if pm != 0 {
		goto it
	}
iu:
	BL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	BM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BM
	BN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(BN)
a0:
	hE = 1
aZ:
	if hE == 0 {
		a8 = hC
		goto u
	}
	if h1 == 0 {
		goto a1
	}
	hF = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+192))
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = hG
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aO
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(hG)
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = hF
	aB = C + 32
	bG = *(*int32)(unsafe.Add(a, uint32(hF)+420))
	a7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+392)))
	if BO != 0 {
		goto iv
	}
	pB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if pB == 0 {
		goto r
	}
	dG = a7 + 8
	pC = pB << 4
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BS = *(*int32)(unsafe.Add(a, uint32(dG)))
	if BS == aO {
		pH = dG
		hM = hG
		goto a2
	}
	pD = 16
	pE = pC - pD
	if pE != 0 {
		dG = dG + pD
		pC = pE
		goto iw
	}
r:
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+24)))
	pK = 0
	if base.B2i32(BU == pK)|base.B2i32(aO == 536871015) == pK {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
a3:
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if BW != 0 {
		goto iy
	}
	m.StepsLeft = b - 1
	Fn3088(m, C+24, bG, hF, aO)
	a = m.M
	b = m.StepsLeft
iz:
	m.StepsLeft = b - 1
	BX = Fn3142(m, C+4)
	a = m.M
	b = m.StepsLeft
	if BX == 0 {
		goto iA
	}
	dH = 0
	m.StepsLeft = b - 1
	BY = Fn3143(m, C+4)
	a = m.M
	b = m.StepsLeft
	if BY == dH {
		a8 = dH
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	hN = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	pL = hN + 1
	if pL < 0 {
		goto iB
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if hN == B1 {
		goto iC
	}
	pM = pL
iD:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = pM
	B4 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	B5 = 226
	*(*uint8)(unsafe.Add(a, uint32(B4+hN))) = uint8(B5)
	B6 = *(*int32)(unsafe.Add(a, uint32(ak)+184))
	hO = B6 - 1
	*(*int32)(unsafe.Add(a, uint32(ak)+184)) = hO
	B7 = *(*int32)(unsafe.Add(a, uint32(ak)+180))
	if uint32(hO) <= uint32(B7) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+180)) = hO
a1:
	pN = *(*int32)(unsafe.Add(a, uint32(f)+184))
	B8 = int32(*(*uint16)(unsafe.Add(a, uint32(pN)+33)))
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+188)))
	Ca = B8&65471 | B9<<6&64
	*(*uint16)(unsafe.Add(a, uint32(pN)+33)) = uint16(Ca)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = 0
	a8 = 1
u:
	m.G0 = C + 48
	D = a8
	goto d
iE:
	m.StepsLeft = b - 1
	Fn10874(m, gG, m6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	w3 = *(*int32)(unsafe.Add(a, uint32(dg)+64))
	m5 = w3 + gF*20
	dh = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if dh != 0 {
		goto iF
	}
iG:
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+68)))
	*(*uint16)(unsafe.Add(a, uint32(m5)+16)) = uint16(w7)
	goto B
iF:
	if dh&-268435456 == 268435456 {
		goto iH
	}
	m8 = dh
iI:
	*(*int32)(unsafe.Add(a, uint32(m5)+8)) = m8
	goto iG
iH:
	gG = dh & 268435455
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)+276))
	if uint32(m6) <= uint32(gG) {
		goto iE
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(dg)+272))
	m7 = *(*int32)(unsafe.Add(a, uint32(w4+gG<<2)))
	w5 = *(*int32)(unsafe.Add(a, uint32(m7)+8))
	*(*int32)(unsafe.Add(a, uint32(m7)+8)) = w5 | 6
	w6 = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	m8 = w6
	goto iI
gR:
	ac = c + 24
	xb = *(*int32)(unsafe.Add(a, uint32(c)))
	m9 = 0
	m.StepsLeft = b - 1
	xc = Fn3103(m, ac, xb, m9)
	a = m.M
	b = m.StepsLeft
	if xc == m9 {
		D = ap
		goto d
	}
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+64)))
	if xd != 0 {
		goto iJ
	}
iK:
	goto gS
iJ:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+44)))
	if xe == 0 {
		goto a4
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	na = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = na
	if di == na {
		goto a4
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = 0
	if a0 != 0 {
		goto iL
	}
iM:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
a4:
	nc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if nc != 0 {
		goto iN
	}
iO:
	xk = *(*int32)(unsafe.Add(a, uint32(ac)))
	xl = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xl
	xm = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+64)) = uint8(xm)
	goto iK
iL:
	nb = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if nb != a0+44 {
		goto iP
	}
iQ:
	xf = *(*int32)(unsafe.Add(a, uint32(a0)))
	xg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xg
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto iM
iP:
	m.StepsLeft = b - 1
	Fn1062(m, nb)
	a = m.M
	b = m.StepsLeft
	goto iQ
iN:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	xh = *(*int32)(unsafe.Add(a, uint32(dj)+140))
	xi = *(*int32)(unsafe.Add(a, uint32(dj)+144))
	*(*int32)(unsafe.Add(a, uint32(xh+xi<<2))) = nc
	xj = *(*int32)(unsafe.Add(a, uint32(dj)+144))
	*(*int32)(unsafe.Add(a, uint32(dj)+144)) = xj + 1
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	goto iO
gT:
	nd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nd != 0 {
		goto iR
	}
iS:
	xr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xs
	xt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(xt)
	goto gU
iR:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xo = *(*int32)(unsafe.Add(a, uint32(dk)+140))
	xp = *(*int32)(unsafe.Add(a, uint32(dk)+144))
	*(*int32)(unsafe.Add(a, uint32(xo+xp<<2))) = nd
	xq = *(*int32)(unsafe.Add(a, uint32(dk)+144))
	*(*int32)(unsafe.Add(a, uint32(dk)+144)) = xq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto iS
gV:
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if xw == 0 {
		goto a5
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ne
	if dl == ne {
		goto a5
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = 0
	if a1 != 0 {
		goto iT
	}
iU:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
a5:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ng != 0 {
		goto iV
	}
iW:
	xC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	xD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xD
	goto gW
iT:
	nf = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	if nf != a1+44 {
		goto iX
	}
iY:
	xx = *(*int32)(unsafe.Add(a, uint32(a1)))
	xy = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xy
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	goto iU
iX:
	m.StepsLeft = b - 1
	Fn1062(m, nf)
	a = m.M
	b = m.StepsLeft
	goto iY
iV:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xz = *(*int32)(unsafe.Add(a, uint32(dm)+140))
	xA = *(*int32)(unsafe.Add(a, uint32(dm)+144))
	*(*int32)(unsafe.Add(a, uint32(xz+xA<<2))) = ng
	xB = *(*int32)(unsafe.Add(a, uint32(dm)+144))
	*(*int32)(unsafe.Add(a, uint32(dm)+144)) = xB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto iW
gX:
	nh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nh != 0 {
		goto iZ
	}
i0:
	xI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(xI))) = xJ
	goto gY
iZ:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xF = *(*int32)(unsafe.Add(a, uint32(dn)+140))
	xG = *(*int32)(unsafe.Add(a, uint32(dn)+144))
	*(*int32)(unsafe.Add(a, uint32(xF+xG<<2))) = nh
	xH = *(*int32)(unsafe.Add(a, uint32(dn)+144))
	*(*int32)(unsafe.Add(a, uint32(dn)+144)) = xH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto i0
g0:
	xU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xV = 1
	*(*uint8)(unsafe.Add(a, uint32(xU)+74)) = uint8(xV)
	gI = 0
	goto aK
g1:
	m.StepsLeft = b - 1
	xN = Fn2959(m, P+12, 4)
	a = m.M
	b = m.StepsLeft
	if xN != 0 {
		xO = *(*int32)(unsafe.Add(a, uint32(P)+20))
		nm = xO + 4
		goto g2
	}
	gI = 0
	goto aK
g3:
	*(*int32)(unsafe.Add(a, uint32(P)+180)) = gH
	goto g4
g5:
	xW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	xX = 1
	*(*uint8)(unsafe.Add(a, uint32(xW)+74)) = uint8(xX)
	nF = 0
	goto ho
g6:
	m.StepsLeft = b - 1
	xZ = Fn11124(m, ad+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if xZ == 0 {
		gU = ni
		goto aL
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	nq = x0 + 1
	goto g7
R:
	yG = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	yH = 1
	*(*uint8)(unsafe.Add(a, uint32(yG)+74)) = uint8(yH)
	by = 0
	goto D
g9:
	yg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	yh = 1
	*(*uint8)(unsafe.Add(a, uint32(yg)+74)) = uint8(yh)
	gM = 0
	goto aN
ha:
	m.StepsLeft = b - 1
	x9 = Fn2959(m, Q+12, 4)
	a = m.M
	b = m.StepsLeft
	if x9 != 0 {
		ya = *(*int32)(unsafe.Add(a, uint32(Q)+20))
		nu = ya + 4
		goto hb
	}
	gM = 0
	goto aN
hc:
	*(*int32)(unsafe.Add(a, uint32(Q)+180)) = gL
	goto hd
he:
	m.StepsLeft = b - 1
	yj = Fn11124(m, ae+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if yj == 0 {
		gS = nr
		goto aO
	}
	yk = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ny = yk + 2
	goto hf
hg:
	m.StepsLeft = b - 1
	yq = Fn11124(m, aq+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yq == 0 {
		by = 0
		goto D
	}
	yr = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	nA = yr + 1
	goto hh
hi:
	*(*int32)(unsafe.Add(a, uint32(aq)+180)) = nB
	goto hj
hk:
	m.StepsLeft = b - 1
	yw = Fn11124(m, af+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yw == 0 {
		by = 0
		goto D
	}
	yx = *(*int32)(unsafe.Add(a, uint32(af)+20))
	nD = yx + 1
	goto hl
hm:
	*(*int32)(unsafe.Add(a, uint32(af)+180)) = gR
	goto hn
hp:
	yN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	yO = 1
	*(*uint8)(unsafe.Add(a, uint32(yN)+74)) = uint8(yO)
	bB = 0
	goto E
hq:
	m.StepsLeft = b - 1
	yQ = Fn11124(m, ag+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yQ == 0 {
		bB = 0
		goto E
	}
	yR = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	nH = yR + 1
	goto hr
hs:
	*(*int32)(unsafe.Add(a, uint32(ag)+180)) = gW
	goto ht
aP:
	bB = 1
	goto E
aQ:
	n3 = 0
	*(*uint16)(unsafe.Add(a, uint32(aw)+9)) = uint16(n3)
	y1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+8)) = uint8(y1)
	*(*uint8)(unsafe.Add(a, uint32(aw)+11)) = uint8(n3)
	if g4 != 0 {
		goto i1
	}
	n4 = n2
i2:
	C5 = *(*int64)(unsafe.Add(a, uint32(n4)+8))
	*(*int64)(unsafe.Add(a, uint32(aw))) = C5
	goto aR
a6:
	if uint32(n0) < 2 {
		goto p
	}
	n2 = 0
	g4 = n1
	goto aQ
hu:
	yX = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if yX == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	nI = -2
	nJ = av * -1640531527
	if uint32(nJ) <= 1 {
		goto i3
	}
	dq = nJ & nI
i4:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	gZ = int32(uint32(dq) >> (uint(nK) % 32))
	g0 = *(*int32)(unsafe.Add(a, uint32(bA+gZ<<2)))
	if g0 == 0 {
		goto p
	}
	nL = 32 - nK
	if bA != 0 {
		goto i5
	}
	nM = 0
i6:
	nN = bA + nM<<2
	if dq == g0&-2 {
		goto i7
	}
i8:
	nP = -1
	nQ = int32(int64(nP<<(uint(nL)%32)) ^ int64(nP))
	nR = nQ & (gZ + 1)
	nS = *(*int32)(unsafe.Add(a, uint32(bA+nR<<2)))
	if nS == 0 {
		goto p
	}
	g1 = 2
	g2 = nR
	g3 = nS
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == g3&-2 {
		goto ja
	}
jb:
	nU = (g1 + g2) & nQ
	nV = *(*int32)(unsafe.Add(a, uint32(bA+nU<<2)))
	if nV != 0 {
		g1 = g1 + 1
		g2 = nU
		g3 = nV
		goto i9
	}
	goto p
i3:
	dq = nI
	goto i4
i5:
	nM = int32(1) << (uint(nL) % 32)
	goto i6
i7:
	nO = nN + gZ<<4
	yY = *(*int32)(unsafe.Add(a, uint32(nO)))
	if av == yY {
		n0 = g0
		n1 = nO
		goto a6
	}
	goto i8
ja:
	nT = nN + g2<<4
	yZ = *(*int32)(unsafe.Add(a, uint32(nT)))
	if av == yZ {
		n0 = g3
		n1 = nT
		goto a6
	}
	goto jb
i1:
	n4 = g4
	goto i2
hw:
	y3 = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = y3
	C6 = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(aw))) = C6
	goto aR
hx:
	C7 = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = C7
	goto hy
hA:
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+24)))
	od = y8
	goto hB
aS:
	oy = 0
	*(*uint16)(unsafe.Add(a, uint32(ax)+9)) = uint16(oy)
	ze = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(ze)
	*(*uint8)(unsafe.Add(a, uint32(ax)+11)) = uint8(oy)
	if hc != 0 {
		goto jc
	}
	oz = ox
jd:
	C8 = *(*int64)(unsafe.Add(a, uint32(oz)+8))
	*(*int64)(unsafe.Add(a, uint32(ax))) = C8
	goto aT
a7:
	if uint32(ov) < 2 {
		goto q
	}
	ox = 0
	hc = ow
	goto aS
hC:
	za = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if za == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	g6 = -546874868
	of = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	g7 = int32(uint32(g6) >> (uint(of) % 32))
	g8 = *(*int32)(unsafe.Add(a, uint32(bD+g7<<2)))
	if g8 == 0 {
		goto q
	}
	og = 32 - of
	if bD != 0 {
		goto je
	}
	oh = 0
jf:
	oi = bD + oh<<2
	if g6 == g8&-2 {
		goto jg
	}
jh:
	ok = -1
	ol = int32(int64(ok<<(uint(og)%32)) ^ int64(ok))
	om = ol & (g7 + 1)
	on = *(*int32)(unsafe.Add(a, uint32(bD+om<<2)))
	if on == 0 {
		goto q
	}
	g9 = 2
	ha = om
	hb = on
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g6 == hb&-2 {
		goto jj
	}
jk:
	op = (g9 + ha) & ol
	oq = *(*int32)(unsafe.Add(a, uint32(bD+op<<2)))
	if oq != 0 {
		g9 = g9 + 1
		ha = op
		hb = oq
		goto ji
	}
	goto q
je:
	oh = int32(1) << (uint(og) % 32)
	goto jf
jg:
	oj = oi + g7<<4
	zb = *(*int32)(unsafe.Add(a, uint32(oj)))
	if g5 == zb {
		ov = g8
		ow = oj
		goto a7
	}
	goto jh
jj:
	oo = oi + ha<<4
	zc = *(*int32)(unsafe.Add(a, uint32(oo)))
	if g5 == zc {
		ov = hb
		ow = oo
		goto a7
	}
	goto jk
jc:
	oz = hc
	goto jd
hE:
	zg = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = zg
	C9 = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	*(*int64)(unsafe.Add(a, uint32(ax))) = C9
	goto aT
hF:
	Da = *(*int64)(unsafe.Add(a, uint32(L)+16))
	p3 = Da
	goto hG
hI:
	zj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zk = 1
	*(*uint8)(unsafe.Add(a, uint32(zj)+74)) = uint8(zk)
	u = 0
	goto b
hJ:
	m.StepsLeft = b - 1
	zm = Fn11124(m, dw, 1, 128)
	a = m.M
	b = m.StepsLeft
	if zm != 0 {
		zn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		oD = zn + 1
		goto hK
	}
	u = 0
	goto b
hL:
	zt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zu = 1
	*(*uint8)(unsafe.Add(a, uint32(zt)+74)) = uint8(zu)
	u = ah
	goto b
hM:
	m.StepsLeft = b - 1
	zw = Fn11124(m, dw, 1, 128)
	a = m.M
	b = m.StepsLeft
	if zw == 0 {
		u = ah
		goto b
	}
	zx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oF = zx + 1
	goto hN
hO:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hg
	goto hP
hQ:
	a4 = 2
	goto hR
S:
	z0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z1 = 1
	*(*uint8)(unsafe.Add(a, uint32(z0)+74)) = uint8(z1)
	ay = 0
	goto j
hU:
	hm = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, hm, 293, hm)
	a = m.M
	b = m.StepsLeft
	ay = hm
	goto j
hS:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oH = hh + 1
	if oH < 0 {
		goto S
	}
	zD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hh == zD {
		goto jl
	}
	oI = oH
jm:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oI
	zG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zH = 228
	*(*uint8)(unsafe.Add(a, uint32(zG+hh))) = uint8(zH)
	zI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hi = zI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hi
	zJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(hi) <= uint32(zJ) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hi
	ay = 1
	goto j
jl:
	m.StepsLeft = b - 1
	zE = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if zE != 0 {
		zF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		oI = zF + 1
		goto jm
	}
	ay = 0
	goto j
hT:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oJ = hj + 1
	if oJ < 0 {
		goto S
	}
	zK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hj == zK {
		goto jn
	}
	oK = oJ
jo:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oK
	zN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zO = 229
	*(*uint8)(unsafe.Add(a, uint32(zN+hj))) = uint8(zO)
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hk = zP + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hk
	zQ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(hk) <= uint32(zQ) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hk
	ay = 1
	goto j
jn:
	m.StepsLeft = b - 1
	zL = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if zL != 0 {
		zM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		oK = zM + 1
		goto jo
	}
	ay = 0
	goto j
hW:
	m.StepsLeft = b - 1
	zT = Fn2959(m, l0+12, 4)
	a = m.M
	b = m.StepsLeft
	if zT != 0 {
		zU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		oN = zU + 4
		goto hX
	}
	ay = 0
	goto j
hY:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hl
	goto hZ
h0:
	z2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z3 = 1
	*(*uint8)(unsafe.Add(a, uint32(z2)+74)) = uint8(z3)
	u = ah
	goto b
h1:
	m.StepsLeft = b - 1
	z5 = Fn11124(m, dw, 3, 128)
	a = m.M
	b = m.StepsLeft
	if z5 == 0 {
		u = ah
		goto b
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oR = z6 + 3
	goto h2
h3:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hn
	goto h4
h5:
	Ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Af = 1
	*(*uint8)(unsafe.Add(a, uint32(Ae)+74)) = uint8(Af)
	u = ah
	goto b
h6:
	m.StepsLeft = b - 1
	Ah = Fn11124(m, dw, 1, 128)
	a = m.M
	b = m.StepsLeft
	if Ah == 0 {
		u = ah
		goto b
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oV = Aj
	oW = Ai + 1
	goto h7
h8:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hp
	goto h9
ia:
	Dc = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = Dc
	goto ib
ic:
	Aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ar = 1
	*(*uint8)(unsafe.Add(a, uint32(Aq)+74)) = uint8(Ar)
	az = aM
	goto k
id:
	m.StepsLeft = b - 1
	At = Fn2959(m, o1, 1)
	a = m.M
	b = m.StepsLeft
	if At == 0 {
		az = aM
		goto k
	}
	Au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o2 = Au + 1
	goto ie
ig:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hs
	goto ih
ii:
	AA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	AB = 1
	*(*uint8)(unsafe.Add(a, uint32(AA)+74)) = uint8(AB)
	az = aM
	goto k
ij:
	m.StepsLeft = b - 1
	AD = Fn2959(m, o1, 1)
	a = m.M
	b = m.StepsLeft
	if AD == 0 {
		az = aM
		goto k
	}
	AE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o4 = AE + 1
	goto ik
im:
	hw = 536871019
	o7 = 0
	AN = m.G0
	B = AN - 48
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o7
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = hw
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(o7)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l0
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, B+32, o8, hw)
	a = m.M
	b = m.StepsLeft
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if AO != 0 {
		goto jp
	}
	m.StepsLeft = b - 1
	Fn3088(m, B+24, o8, l0, hw)
	a = m.M
	b = m.StepsLeft
jq:
	aN = 0
	m.StepsLeft = b - 1
	AP = Fn3142(m, B+4)
	a = m.M
	b = m.StepsLeft
	if AP == aN {
		aA = aN
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o9 = hx + 1
	if o9 < 0 {
		goto jr
	}
	pa = l0 + 12
	AS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hx == AS {
		goto js
	}
	pb = o9
jt:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pb
	AV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AW = 0
	*(*uint8)(unsafe.Add(a, uint32(AV+hx))) = uint8(AW)
	AX = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hy = AX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hy
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(AY) < uint32(hy) {
		goto ju
	}
jv:
	m.StepsLeft = b - 1
	AZ = Fn3143(m, B+4)
	a = m.M
	b = m.StepsLeft
	if AZ == 0 {
		aA = aN
		goto l
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pc = hz + 1
	if pc < 0 {
		goto jw
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hz == A2 {
		goto jx
	}
	pd = pc
jy:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pd
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A6 = 226
	*(*uint8)(unsafe.Add(a, uint32(A5+hz))) = uint8(A6)
	A7 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hA = 1
	hB = A7 - hA
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = hB
	A8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(hB) <= uint32(A8) {
		aA = hA
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hB
	aA = hA
l:
	m.G0 = B + 48
	if aA == 0 {
		u = ah
		goto b
	}
	goto aW
jp:
	Dd = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = Dd
	goto jq
jr:
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	AR = 1
	*(*uint8)(unsafe.Add(a, uint32(AQ)+74)) = uint8(AR)
	aA = aN
	goto l
js:
	m.StepsLeft = b - 1
	AT = Fn2959(m, pa, 1)
	a = m.M
	b = m.StepsLeft
	if AT == 0 {
		aA = aN
		goto l
	}
	AU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pb = AU + 1
	goto jt
ju:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = hy
	goto jv
jw:
	A0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A1 = 1
	*(*uint8)(unsafe.Add(a, uint32(A0)+74)) = uint8(A1)
	aA = aN
	goto l
jx:
	m.StepsLeft = b - 1
	A3 = Fn2959(m, pa, 1)
	a = m.M
	b = m.StepsLeft
	if A3 == 0 {
		aA = aN
		goto l
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pd = A4 + 1
	goto jy
in:
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+44)))
	if Be == 0 {
		goto a8
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = pf
	if dz == pf {
		goto a8
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = 0
	if a5 != 0 {
		goto jz
	}
jA:
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
a8:
	ph = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ph != 0 {
		goto jB
	}
jC:
	Bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	Bl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bl
	Bm = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+64)) = uint8(Bm)
	goto io
jz:
	pg = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	if pg != a5+44 {
		goto jD
	}
jE:
	Bf = *(*int32)(unsafe.Add(a, uint32(a5)))
	Bg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bg
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto jA
jD:
	m.StepsLeft = b - 1
	Fn1062(m, pg)
	a = m.M
	b = m.StepsLeft
	goto jE
jB:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	Bh = *(*int32)(unsafe.Add(a, uint32(dA)+140))
	Bi = *(*int32)(unsafe.Add(a, uint32(dA)+144))
	*(*int32)(unsafe.Add(a, uint32(Bh+Bi<<2))) = ph
	Bj = *(*int32)(unsafe.Add(a, uint32(dA)+144))
	*(*int32)(unsafe.Add(a, uint32(dA)+144)) = Bj + 1
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 0
	goto jC
ip:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+104))
	Bo = *(*int32)(unsafe.Add(a, uint32(dB)+140))
	Bp = *(*int32)(unsafe.Add(a, uint32(dB)+144))
	*(*int32)(unsafe.Add(a, uint32(Bo+Bp<<2))) = pi
	Bq = *(*int32)(unsafe.Add(a, uint32(dB)+144))
	*(*int32)(unsafe.Add(a, uint32(dB)+144)) = Bq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 0
	goto iq
ir:
	By = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+44)))
	if By == 0 {
		goto a9
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = pj
	if dC == pj {
		goto a9
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = 0
	if a6 != 0 {
		goto jF
	}
jG:
	m.StepsLeft = b - 1
	Fn1062(m, dC)
	a = m.M
	b = m.StepsLeft
a9:
	pl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if pl != 0 {
		goto jH
	}
jI:
	BE = *(*int32)(unsafe.Add(a, uint32(aj)))
	BF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(BE))) = BF
	BG = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+64)) = uint8(BG)
	goto is
jF:
	pk = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	if pk != a6+44 {
		goto jJ
	}
jK:
	Bz = *(*int32)(unsafe.Add(a, uint32(a6)))
	BA = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(Bz))) = BA
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto jG
jJ:
	m.StepsLeft = b - 1
	Fn1062(m, pk)
	a = m.M
	b = m.StepsLeft
	goto jK
jH:
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	BB = *(*int32)(unsafe.Add(a, uint32(dD)+140))
	BC = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	*(*int32)(unsafe.Add(a, uint32(BB+BC<<2))) = pl
	BD = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	*(*int32)(unsafe.Add(a, uint32(dD)+144)) = BD + 1
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	goto jI
it:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	BI = *(*int32)(unsafe.Add(a, uint32(dE)+140))
	BJ = *(*int32)(unsafe.Add(a, uint32(dE)+144))
	*(*int32)(unsafe.Add(a, uint32(BI+BJ<<2))) = pm
	BK = *(*int32)(unsafe.Add(a, uint32(dE)+144))
	*(*int32)(unsafe.Add(a, uint32(dE)+144)) = BK + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto iu
a2:
	pI = 0
	*(*uint16)(unsafe.Add(a, uint32(aB)+9)) = uint16(pI)
	BT = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+8)) = uint8(BT)
	*(*uint8)(unsafe.Add(a, uint32(aB)+11)) = uint8(pI)
	if hM != 0 {
		goto jL
	}
	pJ = pH
jM:
	De = *(*int64)(unsafe.Add(a, uint32(pJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aB))) = De
	goto a3
ba:
	if uint32(pF) < 2 {
		goto r
	}
	pH = 0
	hM = pG
	goto a2
iv:
	BP = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if BP == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	pn = -2
	po = aO * -1640531527
	if uint32(po) <= 1 {
		goto jN
	}
	dF = po & pn
jO:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	hH = int32(uint32(dF) >> (uint(pp) % 32))
	hI = *(*int32)(unsafe.Add(a, uint32(bH+hH<<2)))
	if hI == 0 {
		goto r
	}
	pq = 32 - pp
	if bH != 0 {
		goto jP
	}
	pr = 0
jQ:
	ps = bH + pr<<2
	if dF == hI&-2 {
		goto jR
	}
jS:
	pu = -1
	pv = int32(int64(pu<<(uint(pq)%32)) ^ int64(pu))
	pw = pv & (hH + 1)
	px = *(*int32)(unsafe.Add(a, uint32(bH+pw<<2)))
	if px == 0 {
		goto r
	}
	hJ = 2
	hK = pw
	hL = px
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF == hL&-2 {
		goto jU
	}
jV:
	pz = (hJ + hK) & pv
	pA = *(*int32)(unsafe.Add(a, uint32(bH+pz<<2)))
	if pA != 0 {
		hJ = hJ + 1
		hK = pz
		hL = pA
		goto jT
	}
	goto r
jN:
	dF = pn
	goto jO
jP:
	pr = int32(1) << (uint(pq) % 32)
	goto jQ
jR:
	pt = ps + hH<<4
	BQ = *(*int32)(unsafe.Add(a, uint32(pt)))
	if aO == BQ {
		pF = hI
		pG = pt
		goto ba
	}
	goto jS
jU:
	py = ps + hK<<4
	BR = *(*int32)(unsafe.Add(a, uint32(py)))
	if aO == BR {
		pF = hL
		pG = py
		goto ba
	}
	goto jV
jL:
	pJ = hM
	goto jM
ix:
	BV = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = BV
	Df = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(aB))) = Df
	goto a3
iy:
	Dg = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = Dg
	goto iz
iA:
	a8 = 0
	goto u
iB:
	BZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	B0 = 1
	*(*uint8)(unsafe.Add(a, uint32(BZ)+74)) = uint8(B0)
	a8 = dH
	goto u
iC:
	m.StepsLeft = b - 1
	B2 = Fn11124(m, ak+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if B2 == 0 {
		a8 = dH
		goto u
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	pM = B3 + 1
	goto iD
gJ:
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if Cd == 0 {
		goto bb
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pO
	if dI == pO {
		goto bb
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = 0
	if a9 != 0 {
		goto jW
	}
jX:
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
bb:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if pQ != 0 {
		goto jY
	}
jZ:
	Cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Ck
	goto gK
jW:
	pP = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if pP != a9+44 {
		goto j0
	}
j1:
	Ce = *(*int32)(unsafe.Add(a, uint32(a9)))
	Cf = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cf
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	goto jX
j0:
	m.StepsLeft = b - 1
	Fn1062(m, pP)
	a = m.M
	b = m.StepsLeft
	goto j1
jY:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Cg = *(*int32)(unsafe.Add(a, uint32(dJ)+140))
	Ch = *(*int32)(unsafe.Add(a, uint32(dJ)+144))
	*(*int32)(unsafe.Add(a, uint32(Cg+Ch<<2))) = pQ
	Ci = *(*int32)(unsafe.Add(a, uint32(dJ)+144))
	*(*int32)(unsafe.Add(a, uint32(dJ)+144)) = Ci + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto jZ
gL:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Cm = *(*int32)(unsafe.Add(a, uint32(dK)+140))
	Cn = *(*int32)(unsafe.Add(a, uint32(dK)+144))
	*(*int32)(unsafe.Add(a, uint32(Cm+Cn<<2))) = pR
	Co = *(*int32)(unsafe.Add(a, uint32(dK)+144))
	*(*int32)(unsafe.Add(a, uint32(dK)+144)) = Co + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto gM
bl:
	Cr = int32(*(*uint16)(unsafe.Add(a, uint32(hP)+33)))
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+284)))
	Ct = Cr&65471 | Cs<<6&64
	*(*uint16)(unsafe.Add(a, uint32(hP)+33)) = uint16(Ct)
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 0
	goto bm
bn:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if Cv == 0 {
		goto bc
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+244))
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = pS
	if dL == pS {
		goto bc
	}
	ba = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = 0
	if ba != 0 {
		goto j2
	}
j3:
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
bc:
	pU = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if pU != 0 {
		goto j4
	}
j5:
	CB = *(*int32)(unsafe.Add(a, uint32(c)+212))
	CC = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CC
	goto bo
j2:
	pT = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	if pT != ba+44 {
		goto j6
	}
j7:
	Cw = *(*int32)(unsafe.Add(a, uint32(ba)))
	Cx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cx
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto j3
j6:
	m.StepsLeft = b - 1
	Fn1062(m, pT)
	a = m.M
	b = m.StepsLeft
	goto j7
j4:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+220))
	Cy = *(*int32)(unsafe.Add(a, uint32(dM)+140))
	Cz = *(*int32)(unsafe.Add(a, uint32(dM)+144))
	*(*int32)(unsafe.Add(a, uint32(Cy+Cz<<2))) = pU
	CA = *(*int32)(unsafe.Add(a, uint32(dM)+144))
	*(*int32)(unsafe.Add(a, uint32(dM)+144)) = CA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
	goto j5
bp:
	pV = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if pV != 0 {
		goto j8
	}
j9:
	CH = *(*int32)(unsafe.Add(a, uint32(c)+192))
	CI = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(CH))) = CI
	goto bq
j8:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+200))
	CE = *(*int32)(unsafe.Add(a, uint32(dN)+140))
	CF = *(*int32)(unsafe.Add(a, uint32(dN)+144))
	*(*int32)(unsafe.Add(a, uint32(CE+CF<<2))) = pV
	CG = *(*int32)(unsafe.Add(a, uint32(dN)+144))
	*(*int32)(unsafe.Add(a, uint32(dN)+144)) = CG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	goto j9
br:
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if CK == 0 {
		goto bd
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+156))
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = pW
	if dO == pW {
		goto bd
	}
	bb = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = 0
	if bb != 0 {
		goto ka
	}
kb:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
bd:
	pY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if pY != 0 {
		goto kc
	}
kd:
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	CR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CR
	goto bs
ka:
	pX = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	if pX != bb+44 {
		goto ke
	}
kf:
	CL = *(*int32)(unsafe.Add(a, uint32(bb)))
	CM = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(CL))) = CM
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto kb
ke:
	m.StepsLeft = b - 1
	Fn1062(m, pX)
	a = m.M
	b = m.StepsLeft
	goto kf
kc:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+132))
	CN = *(*int32)(unsafe.Add(a, uint32(dP)+140))
	CO = *(*int32)(unsafe.Add(a, uint32(dP)+144))
	*(*int32)(unsafe.Add(a, uint32(CN+CO<<2))) = pY
	CP = *(*int32)(unsafe.Add(a, uint32(dP)+144))
	*(*int32)(unsafe.Add(a, uint32(dP)+144)) = CP + 1
	goto kd
bt:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if pZ != 0 {
		goto kg
	}
kh:
	CW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	CX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(CW))) = CX
	goto bu
kg:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	CT = *(*int32)(unsafe.Add(a, uint32(dQ)+140))
	CU = *(*int32)(unsafe.Add(a, uint32(dQ)+144))
	*(*int32)(unsafe.Add(a, uint32(CT+CU<<2))) = pZ
	CV = *(*int32)(unsafe.Add(a, uint32(dQ)+144))
	*(*int32)(unsafe.Add(a, uint32(dQ)+144)) = CV + 1
	goto kh
}
func Fn3122(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, tS, D, tT, kl, tU, km, tV, tW, b0, tX, ak, tY, tZ, kn, aq int32
	var A, b1, t0, e, H, t1, eD, t2, eE, t3, t4, t5, t6, t7, b2, t8 int32
	var t9, ua, ub, uc, b3, ud, ko, b4, kp, b5, b6, kq, ue, n, bd, U int32
	var aI, be, kr, eF, uf, eG, ks, b7, kt, eH, eI, b8, eJ, eK, ku, kv int32
	var ug, kw, kx, ky, kz, eL, kA, eM, eN, kB, kC, kD, eO, kE, eP, b9 int32
	var ca, cb, cc, kF, cd, kG, kH, kI, kJ, kK, kL, eQ, eR, eS, eT, eU int32
	var eV, ce, cf, kM, kN, kO, eW, eX, eY, al, uh, ui, uj, kP, uk, ul int32
	var um, un, kQ, uo, up, kR, av, bf, eZ, uq, ur, us, ut, uu, uv, uw int32
	var kS, bg, bh, bi, ux, kT, uy, cg, uz, kU, aJ, kV, uA, uB, uC, kW int32
	var uD, e0, uE, ch, o, bj, V, aK, bk, kX, e1, uF, e2, kY, ci, kZ int32
	var e3, e4, cj, e5, e6, k0, k1, uG, k2, k3, k4, k5, e7, k6, e8, e9 int32
	var k7, k8, k9, fa, la, fb, ck, cl, cm, cn, lb, co, lc, ld, le, lf int32
	var lg, lh, fc, fd, fe, ff, fg, fh, cp, cq, li, lj, lk, fi, fj, fk int32
	var uH, uI, ll, bl, z, cr, lm, fl, ln, fm, lo, fn, lp, uJ, lq, lr int32
	var uK, ls, lt, uL, Q, fo, lu, fp, lv, fq, lw, lx, fr, ly, uM, lz int32
	var uN, lA, lB, uO, uP, cs, fs, ft, fu, uQ, uR, fv, uS, ct, an, lC int32
	var fw, h, lD, uT, uU, uV, lE, lF, cu, lG, lH, uW, bm, cv, lI, lJ int32
	var uX, uY, uZ, lK, u0, fx, u1, lL, u2, u3, u4, lM, lN, u5, u6, cw int32
	var u7, u8, u9, va, lO, fy, lP, vb, vc, vd, ve, aw, fz, vf, lQ, lR int32
	var lS, lT, lU, vg, lV, vh, vi, vj, lW, vk, vl, lX, lY, lZ, l1, cx int32
	var l2, vm, cy, vn, cz, l3, l4, vo, l5, l6, l7, vp, l8, fA, vq, vr int32
	var vs, l9, fB, vt, vu, vv, vw, ma, mb, mc, cA, md, me, mf, vx, fC int32
	var mg, fD, vy, vz, vA, vB, mh, fE, mi, vC, cB, vD, mj, mk, vE, aL int32
	var vF, ml, vG, vH, vI, mm, vJ, vK, vL, vM, vN, vO, vP, vQ, cC, vR int32
	var vS, vT, vU, vV, cD, vW, p, vX, vY, fF, ao, g, W, vZ, c, v0 int32
	var I, v1, fG, v2, fH, v3, v4, v5, v6, v7, cE, v8, v9, wa, wb, wc int32
	var cF, wd, mn, j, ap, we, wf, aM, mo, fI, wg, fJ, mp, wh, q, bn int32
	var X, aN, bo, mq, fK, wi, fL, mr, cG, ms, fM, fN, cH, fO, fP, mt int32
	var mu, wj, mv, mw, mx, my, fQ, mz, fR, fS, mA, mB, mC, fT, mD, fU int32
	var cI, cJ, cK, cL, mE, cM, mF, mG, mH, mI, mJ, mK, fV, fW, fX, fY int32
	var fZ, f0, cN, cO, mL, mM, mN, f1, f2, f3, mO, wk, Y, mP, mQ, f4 int32
	var wl, wm, wn, mR, wo, wp, wq, wr, mS, ws, wt, mT, ar, f5, wu, mU int32
	var wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, mV, mW, wI int32
	var wJ, aO, wK, wL, aP, wM, mX, mY, bp, f6, cP, mZ, m0, f7, m1, f8 int32
	var m2, m3, f9, wN, m4, m5, ga, m6, gb, gc, m7, m8, m9, wO, aQ, gd int32
	var ge, gf, gg, na, nb, gh, wP, nc, nd, ne, cQ, wQ, nf, ng, gi, gj int32
	var wR, wS, nh, ni, wT, nj, wU, nk, gk, gl, nl, gm, nm, nn, wV, no int32
	var np, wW, nq, cR, nr, ns, nt, nu, cS, gn, nv, gp, gq, nw, nx, gr int32
	var ny, nz, nA, gs, nB, gt, gu, gv, wX, nC, nD, gw, nE, wY, nF, nG int32
	var wZ, w0, nH, w1, w2, gx, gy, w3, nI, cT, cU, cV, gz, w4, nJ, gA int32
	var nK, w5, w6, w7, w8, w9, xa, xb, cW, xc, nL, aR, nM, xd, xe, xf int32
	var nN, xg, gB, xh, cX, r, bq, Z, aS, br, nO, gC, xi, gD, nP, cY int32
	var nQ, gE, gF, cZ, gG, gH, nR, nS, xj, nT, nU, nV, nW, gI, nX, gJ int32
	var gK, nY, nZ, n0, gL, n1, gM, c0, c1, c2, c3, n2, c4, n3, n4, n5 int32
	var n6, n7, n8, gN, gO, gP, gQ, gR, gS, c5, c6, n9, oa, ob, gT, gU int32
	var gV, oc, xk, gW, xl, xm, xn, xo, xp, xq, xr, xs, xt, od, xu, xv int32
	var xw, xx, aT, oe, c7, xy, s, bs, aa, aU, bt, of, gX, xz, gY, og int32
	var c8, oh, gZ, g0, c9, g1, g2, oi, oj, xA, ok, ol, om, on, g3, oo int32
	var g4, g5, op, oq, or, g6, os, g7, da, db, dc, dd, ot, de, ou, ov int32
	var ow, ox, oy, oz, g8, g9, ha, hb, hc, hd, df, dg, oA, oB, oC, he int32
	var hf, hg, hh, xB, xC, R, aV, xD, xE, oD, xF, xG, xH, xI, oE, xJ int32
	var xK, oF, hi, ax, hj, xL, oG, oH, oI, xM, bu, hk, oJ, xN, xO, xP int32
	var hl, xQ, hm, xR, aW, t, bv, ab, aX, bw, oK, hn, xS, ho, oL, dh int32
	var oM, hp, hq, di, hr, hs, oN, oO, xT, oP, oQ, oR, oS, ht, oT, hu int32
	var hv, oU, oV, oW, hw, oX, hx, dj, dk, dl, dm, oY, dn, oZ, o0, o1 int32
	var o2, o3, o4, hy, hz, hA, hB, hC, hD, do, dp, o5, o6, o7, hE, hF int32
	var hG, hH, xU, xV, bx, hI, o8, xW, xX, hJ, xY, xZ, x0, o9, x1, x2 int32
	var x3, hK, x4, dq, dr, pa, x5, x6, x7, x8, x9, pb, ya, yb, pc, yc int32
	var yd, pd, ye, pe, hL, pf, yf, yg, yh, yi, yj, pg, yk, yl, ym, hM int32
	var yn, ph, yo, yp, hN, yq, by, l, ds, pi, hO, pj, hP, pk, hQ, pl int32
	var yr, pm, pn, ys, ay, yt, yu, E, po, hR, pp, pq, hS, pr, yv, ps int32
	var yw, pt, pu, yx, yy, dt, hT, hU, hV, yz, yA, hW, yB, du, am, aY int32
	var hX, az, hY, i, aZ, yC, yD, hZ, pv, yE, u, bz, ac, a0, bA, pw int32
	var h0, yF, h1, px, dv, py, h2, h3, dw, h4, h5, pz, pA, yG, pB, pC int32
	var pD, pE, h6, pF, h7, h8, pG, pH, pI, h9, pJ, ia, dx, dy, dz, dA int32
	var pK, dB, pL, pM, pN, pO, pP, pQ, ib, ic, id, ie, ig, ih, dC, dD int32
	var pR, pS, pT, ii, ij, ik, pU, yH, bB, dE, pV, pW, yI, yJ, yK, pX int32
	var yL, il, yM, v, bC, ad, a1, bD, pY, im, yN, in, pZ, dF, p0, io int32
	var ip, dG, iq, ir, p1, p2, yO, p3, p4, p5, p6, is, p7, it, iu, p8 int32
	var p9, qa, iv, qb, iw, dH, dI, dJ, dK, qc, dL, qd, qe, qf, qg, qh int32
	var qi, ix, iy, iz, iA, iB, iC, dM, dN, qj, qk, ql, iD, iE, iF, qm int32
	var yP, yQ, yR, qn, qo, yS, yT, yU, yV, yW, qp, yX, dO, yY, qq, aA int32
	var yZ, aB, dP, iG, qr, dQ, bE, qs, bF, bG, y0, qt, qu, qv, bH, bI int32
	var y1, qw, qx, dR, y2, qy, iH, y3, qz, aC, y4, y5, y6, y7, y8, qA int32
	var qB, y9, qC, qD, qE, qF, qG, qH, za, qI, zb, aD, dS, dT, iI, qJ int32
	var qK, bJ, qL, iJ, zc, qM, qN, dU, zd, qO, ze, zf, qP, qQ, qR, qS int32
	var zg, dV, zh, zi, qT, zj, dW, zk, dX, qU, zl, dY, zm, zn, dZ, qV int32
	var qW, zo, qX, qY, qZ, zp, q0, iK, zq, zr, zs, q1, iL, zt, zu, zv int32
	var zw, q2, q3, q4, d0, q5, q6, q7, zx, iM, q8, iN, zy, zz, zA, zB int32
	var q9, iO, ra, zC, d1, zD, rb, rc, zE, J, d, k, rd, bK, zF, zG int32
	var zH, a2, re, iP, rf, iQ, rg, zI, w, bL, ae, a3, bM, rh, iR, zJ int32
	var iS, ri, d2, rj, iT, iU, d3, iV, iW, rk, rl, zK, rm, rn, ro, rp int32
	var iX, rq, iY, iZ, rr, rs, rt, i0, ru, i1, d4, d5, d6, d7, rv, d8 int32
	var rw, rx, ry, rz, rA, rB, i2, i3, i4, i5, i6, i7, d9, ea, rC, rD int32
	var rE, i8, i9, ja, jb, zL, zM, rF, bN, zN, rG, K, as, rH, bO, a4 int32
	var zO, zP, bP, rI, rJ, eb, rK, jc, jd, rL, rM, rN, rO, zQ, rP, rQ int32
	var rR, rS, je, jf, jg, rT, zR, rU, rV, rW, ec, rX, zS, rY, rZ, r0 int32
	var r1, r2, jh, r3, zT, r4, zU, r5, zV, zW, af, ji, r6, zX, zY, zZ int32
	var z0, z1, r7, z2, z3, z4, jj, z5, ag, ed, r8, z6, z7, r9, z8, z9 int32
	var Aa, Ab, sa, Ac, Ad, sb, Ae, Af, jk, Ag, jl, jm, at, bQ, a5, Ah int32
	var Ai, bR, sc, sd, ee, se, jn, jo, sf, sg, sh, si, Aj, sj, sk, sl int32
	var sm, jp, jq, jr, sn, Ak, so, sp, sq, ef, sr, Al, ss, st, su, sv int32
	var sw, js, sx, Am, sy, An, sz, Ao, Ap, Aq, S, eg, sA, Ar, As, At int32
	var Au, Av, Aw, sB, Ax, Ay, Az, jt, AA, AB, AC, ah, ju, sC, AD, AE int32
	var AF, AG, AH, sD, AI, AJ, AK, jv, AL, bS, eh, AM, sE, a6, sF, AN int32
	var AO, AP, sG, AQ, jw, AR, ei, x, bT, ai, a7, bU, sH, jx, AS, jy int32
	var sI, ej, sJ, jz, jA, ek, jB, jC, sK, sL, AT, sM, sN, sO, sP, jD int32
	var sQ, jE, jF, sR, sS, sT, jG, sU, jH, el, em, en, eo, sV, ep, sW int32
	var sX, sY, sZ, s0, s1, jI, jJ, jK, jL, jM, jN, eq, er, s2, s3, s4 int32
	var jO, jP, jQ, jR, AU, AV, aj, jS, s5, AW, AX, AY, AZ, A0, s6, A1 int32
	var A2, A3, jT, A4, A5, A6, es, A7, A8, A9, f, et, s7, jU, jV, Ba int32
	var L, s8, Bb, a8, s9, Bc, Bd, Be, jW, ta, Bf, Bg, Bh, Bi, Bj, tb int32
	var Bk, Bl, Bm, jX, jY, Bn, aE, Bo, jZ, j0, j1, Bp, N, tc, Bq, a9 int32
	var td, Br, Bs, Bt, j2, te, Bu, Bv, Bw, Bx, By, tf, Bz, BA, BB, j3 int32
	var j4, BC, aF, BD, j5, j6, j7, BE, O, tg, BF, ba, th, BG, BH, BI int32
	var j8, ti, BJ, BK, BL, BM, BN, tj, BO, BP, BQ, j9, ka, BR, aG, BS int32
	var tk, kb, tl, BT, P, tm, BU, bb, tn, BV, BW, BX, kc, to, BY, BZ int32
	var B0, B1, B2, tp, B3, B4, B5, kd, ke, B6, aH, bV, tq, B7, eu, B8 int32
	var B9, Ca, Cb, bW, Cc, tr, Cd, au, Ce, Cf, Cg, G, Ch, Ci, bX, Cj int32
	var F, Ck, Cl, Cm, ts, Cn, kf, bc, tt, Co, Cp, Cq, kg, tu, tv, kh int32
	var tw, tx, ty, tz, tA, Cr, tB, Cs, T, ev, tC, Ct, Cu, Cv, Cw, Cx int32
	var tD, Cy, Cz, tE, CA, ew, CB, ex, CC, CD, CE, tF, CF, B, C int32
	var CG, tG, tH, tI, tJ, bY, bZ, tK, CH, tL, tM, tN, tO, ey, CI, tP int64
	var CJ, CK, CL, ki, kj, CM, CN, ez, eA, CO, CP, CQ, eB, CR, CS, tQ int64
	var CT, CU, CV, CW, eC, tR, kk, CX, CY, CZ, C0, C1, C2, C3, C4, C5 int64
	var C6 int64
	_, _, _ = vf, yt, y9
	y = 0
	tS = m.G0
	D = tS - 112
	m.G0 = D
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+284)))
	if tT == y {
		goto X
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+444)))
	if tU != 0 {
		goto X
	}
	CG = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+280)))
	*(*int64)(unsafe.Add(a, uint32(kl)+440)) = CG | 4294967296
X:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tV = *(*int32)(unsafe.Add(a, uint32(km)+48))
	if tV != 0 {
		goto bo
	}
	ml = km
bp:
	vG = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	if vG&49152 == 16384 {
		goto bq
	}
br:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if vK != 0 {
		goto bs
	}
bt:
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+284)))
	if vM == 0 {
		goto Y
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l0)))
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	m.StepsLeft = b - 1
	vP = Fn2986(m, vN, vO)
	a = m.M
	b = m.StepsLeft
	if vP != 0 {
		goto Y
	}
	B = D
	C = y
a:
	m.G0 = B + 112
	m.StepsLeft = b
	return C
m:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if tW != 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b0 + 420
	tX = *(*int32)(unsafe.Add(a, uint32(b0)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = tX
	ak = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b0)+420)) = ak
	tY = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+80))
	kn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(kn)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = -4294967296
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+58)) = uint16(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(kn)
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = tZ
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t0 = m.G0
	e = t0 - 112
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+144))
	if eD == aq {
		goto bu
	}
	uc = *(*int32)(unsafe.Add(a, uint32(H)+140))
	b3 = *(*int32)(unsafe.Add(a, uint32(uc+eD<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = eD - 1
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+392)))
	if ud == 0 {
		goto Z
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if ko == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, ko)
	a = m.M
	b = m.StepsLeft
Z:
	base.MemoryFill(m, b3, int32(0), int32(393))
	b4 = b3
aa:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b4
	if b4 == 0 {
		goto bv
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(kp)))
	tG = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = tG
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = tG
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = b6
	kq = 16
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = kp + kq
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = 17196646400
	*(*uint16)(unsafe.Add(a, uint32(e)+98)) = uint16(b6)
	ue = 36
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(ue)
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b5
	n = e + 56
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if bd&kq == b6 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if U == aI {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if bd&7 == 0 {
		goto bw
	}
	ks = bd & 1
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(n)+42)))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bd&2 == 0 {
		goto bx
	}
	kE = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if ks != 0 {
		goto by
	}
	eU = U
	eV = be + U<<2
	ce = b7
	cf = kE
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = *(*int32)(unsafe.Add(a, uint32(eV)))
	if kM&1073741823 != 0 {
		goto c
	}
	if kM&1073741824 != 0 {
		goto bA
	}
	if uint32(eU) < uint32(eH) {
		eW = ce
		eX = cf
		goto ab
	}
	kO = cf + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = kO
	eW = ce
	eX = kO
ab:
	eY = eU + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eY
	if eY != aI {
		eU = eY
		eV = eV + 4
		ce = eW
		cf = eX
		goto bz
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(e)+92))
	uh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if uint32(uh) <= uint32(al) {
		goto bB
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if uq&7 != 0 {
		goto bC
	}
	tI = 1
bD:
	ur = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bg = ur
	bh = y
	bi = y
	bY = tI
	bZ = 4294901760
z:
	tK = base.I64_extend_i32_u(bi)<<32 | bZ | base.I64_extend_i32_u(bh)<<8 | bY
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = tK
	ux = *(*int32)(unsafe.Add(a, uint32(bg+al<<2)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = tK
	kT = 0
	m.StepsLeft = b - 1
	uy = Fn3096(m, ak, A, ux&1073741823, e+24)
	a = m.M
	b = m.StepsLeft
	if uy == kT {
		aL = kT
		goto n
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if cg&7 == 0 {
		goto bE
	}
	kU = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kV = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if base.B2i32(cg&1 == kU)|base.B2i32(uint32(kV) <= uint32(aJ)) == kU {
		goto bF
	}
bG:
	uC = *(*int32)(unsafe.Add(a, uint32(e)+108))
	kW = *(*int32)(unsafe.Add(a, uint32(uC+aJ<<2)))
	if kW&1073741824 != 0 {
		goto bH
	}
	e0 = 0
	if base.B2i32(cg&2 == e0)|(base.B2i32(cg&8 == e0)|base.B2i32(kW&1073741823 == e0))&base.B2i32(uint32(aJ) < uint32(kV)) != 0 {
		ch = aJ
		goto E
	}
	uE = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = uE + 1
	ch = aJ
E:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = ch + 1
	o = e + 56
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if bj&16 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if V == aK {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if bj&7 == 0 {
		goto bI
	}
	kY = bj & 1
	ci = *(*int32)(unsafe.Add(a, uint32(o)+48))
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+42)))
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bj&2 == 0 {
		goto bJ
	}
	la = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if kY != 0 {
		goto bK
	}
	fg = V
	fh = bk + V<<2
	cp = ci
	cq = la
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = *(*int32)(unsafe.Add(a, uint32(fh)))
	if li&1073741823 != 0 {
		goto d
	}
	if li&1073741824 != 0 {
		goto bM
	}
	if uint32(fg) < uint32(e3) {
		fi = cp
		fj = cq
		goto ac
	}
	lk = cq + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = lk
	fi = cp
	fj = lk
ac:
	fk = fg + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fk
	if fk != aK {
		fg = fk
		fh = fh + 4
		cp = fi
		cq = fj
		goto bL
	}
d:
	uH = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+33)))
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ll
	bl = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	z = *(*int32)(unsafe.Add(a, uint32(A)+400))
	cr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if lm == ll {
		goto bN
	}
	fm = A
	lo = lm
bO:
	fn = *(*int32)(unsafe.Add(a, uint32(lo)+56))
	lp = *(*int32)(unsafe.Add(a, uint32(fm)+320))
	if uint32(lp) <= uint32(fn) {
		goto bP
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(fm)+316))
	lq = *(*int32)(unsafe.Add(a, uint32(uJ+fn<<2)))
	if lq <= -1879048193 {
		goto bQ
	}
	lr = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+37)) = uint16(lr)
	uK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(uK)
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(lr)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = lq & 268435455
ad:
	CH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = CH
	ls = 0
	lt = 16
	uL = m.G0
	Q = uL - lt
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 16777216
	fo = 6
	if int32(uint32(uI&64)>>(uint(fo)%32)) != 0 {
		goto bR
	}
	lu = 5
bS:
	if int32(uint32(uH&256)>>8) != 0 {
		goto bT
	}
	fp = lu
bU:
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(fp)
	if bl != 0 {
		goto bV
	}
	lB = z + 8
	uO = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if uint32(uO) <= 15 {
		goto bW
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cs == 0 {
		goto ae
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ft = (0-fs)&7 + fs
	fu = ft + 16
	uQ = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if base.B2i32(uint32(uQ) < uint32(fu))|base.B2i32(uint32(fu) < uint32(fs)) != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = fu
	if ft != 0 {
		ct = ft
		goto af
	}
ae:
	m.StepsLeft = b - 1
	uR = Fn2611(m, lB, 16)
	a = m.M
	b = m.StepsLeft
	fv = uR
bX:
	if fv != 0 {
		ct = fv
		goto af
	}
	uS = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+73)) = uint8(uS)
	l2 = 0
bY:
	m.G0 = Q + 16
	if l2 == 0 {
		aL = ls
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+44))
	l3 = *(*int32)(unsafe.Add(a, uint32(A)+400))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	if uint32(cz) < uint32(l4) {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn10874(m, cz, l4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	t2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eE = t2 + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(t3) < uint32(eE) {
		goto b0
	}
b1:
	t5 = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if uint32(t5) < uint32(eE) {
		goto b2
	}
b3:
	m.StepsLeft = b - 1
	b2 = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		base.MemoryFill(m, b2, int32(0), int32(400))
		t8 = *(*int32)(unsafe.Add(a, uint32(H)))
		t9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
		*(*int32)(unsafe.Add(a, uint32(t8+t9<<2))) = b2
		ua = *(*int32)(unsafe.Add(a, uint32(H)+4))
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = ua + 1
		b4 = b2
		goto aa
	}
ag:
	ub = 1
	*(*uint8)(unsafe.Add(a, uint32(t1)+73)) = uint8(ub)
	b4 = 0
	goto aa
b0:
	m.StepsLeft = b - 1
	t4 = Fn2953(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if t4 == 0 {
		goto ag
	}
	goto b1
b2:
	t6 = *(*int32)(unsafe.Add(a, uint32(H)+144))
	m.StepsLeft = b - 1
	t7 = Fn2953(m, H+140, eE-t6)
	a = m.M
	b = m.StepsLeft
	if t7 == 0 {
		goto ag
	}
	goto b3
n:
	m.G0 = e + 112
	if aL == 0 {
		B = D
		C = y
		goto a
	}
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ml = vF
	goto bp
bv:
	aL = 0
	goto n
bw:
	kr = U
	eF = be + U<<2
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = *(*int32)(unsafe.Add(a, uint32(eF)))
	if uf&1073741823 != 0 {
		goto c
	}
	eG = kr + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eG
	if eG != aI {
		kr = eG
		eF = eF + 4
		goto b4
	}
	goto c
bx:
	if ks != 0 {
		goto b5
	}
	kA = U
	eM = be + U<<2
	eN = b7
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if kB&1073741823 != 0 {
		goto c
	}
	if kB&1073741824 != 0 {
		goto b7
	}
	kD = eN
b8:
	eO = kA + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eO
	if eO != aI {
		kA = eO
		eM = eM + 4
		eN = kD
		goto b6
	}
	goto c
b5:
	eI = U
	b8 = be + U<<2
	eJ = b7
	eK = kt
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ku&1073741823 != 0 {
		goto c
	}
	if uint32(eI) < uint32(eH) {
		goto ca
	}
	kw = eK
	kx = ku
cb:
	if kx&1073741824 != 0 {
		goto cc
	}
	kz = eJ
cd:
	eL = eI + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eL
	if eL != aI {
		eI = eL
		b8 = b8 + 4
		eJ = kz
		eK = kw
		goto b9
	}
	goto c
ca:
	kv = eK + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(kv)
	ug = *(*int32)(unsafe.Add(a, uint32(b8)))
	kw = kv
	kx = ug
	goto cb
cc:
	ky = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = ky
	kz = ky
	goto cd
b7:
	kC = eN + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kC
	kD = kC
	goto b8
by:
	eP = U
	b9 = be + U<<2
	ca = b7
	cb = kt
	cc = kE
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if kF&1073741823 != 0 {
		goto c
	}
	if uint32(eP) < uint32(eH) {
		goto cf
	}
	if kF&1073741824 == 0 {
		kK = cb
		goto ah
	}
	kI = cb
cg:
	kJ = ca + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kJ
	eQ = kJ
	eR = kI
	eS = cc
ai:
	eT = eP + 1
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eT
	if eT != aI {
		eP = eT
		b9 = b9 + 4
		ca = eQ
		cb = eR
		cc = eS
		goto ce
	}
	goto c
ah:
	kL = cc + 1
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = kL
	eQ = ca
	eR = kK
	eS = kL
	goto ai
cf:
	cd = cb + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+42)) = uint16(cd)
	kG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if kG&1073741824 != 0 {
		kI = cd
		goto cg
	}
	kH = 0
	if base.B2i32(bd&8 == kH)|base.B2i32(kG&1073741823 == kH) != 0 {
		eQ = ca
		eR = cd
		eS = cc
		goto ai
	}
	kK = cd
	goto ah
bA:
	kN = ce + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kN
	eW = kN
	eX = cf
	goto ab
ch:
	us = int32(*(*uint8)(unsafe.Add(a, uint32(bf+al<<2)+3)))
	if us&64 == 0 {
		goto ci
	}
	uw = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kS = uw & 16777215
	tJ = 6
cj:
	bg = bf
	bh = av
	bi = kS
	bY = tJ
	bZ = 0
	goto z
bB:
	ui = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if uint32(al) < uint32(ui) {
		goto ck
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if uint32(al) < uint32(uk) {
		av = 2
		goto v
	}
	ul = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(al) < uint32(ul) {
		av = 3
		goto v
	}
	um = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if uint32(al) < uint32(um) {
		goto cl
	}
	uo = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if uint32(al) < uint32(uo) {
		av = 5
		goto v
	}
	up = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if uint32(al) < uint32(up) {
		goto cm
	}
	kR = 8
cn:
	av = kR
v:
	tH = 4294901760
	bf = *(*int32)(unsafe.Add(a, uint32(e)+108))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if eZ&7 != 0 {
		goto ch
	}
	bg = bf
	bh = av
	bi = y
	bY = 1
	bZ = tH
	goto z
ck:
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if uj&8 != 0 {
		goto co
	}
	kP = 1
cp:
	av = kP
	goto v
co:
	kP = 3
	goto cp
cl:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if un&32 != 0 {
		goto cq
	}
	kQ = 4
cr:
	av = kQ
	goto v
cq:
	kQ = 6
	goto cr
cm:
	kR = 7
	goto cn
bC:
	tI = 8
	goto bD
ci:
	if eZ&1 != 0 {
		goto cs
	}
ct:
	if eZ&2 == 0 {
		bg = bf
		bh = 6
		bi = y
		bY = 3
		bZ = tH
		goto z
	}
	uv = *(*int32)(unsafe.Add(a, uint32(e)+100))
	kS = uv & 16777215
	tJ = 5
	goto cj
cu:
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	bg = bf
	bh = 1
	bi = uu
	bY = 4
	bZ = 0
	goto z
cs:
	ut = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(al) < uint32(ut) {
		goto cu
	}
	goto ct
bE:
	uz = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ch = uz
	goto E
bF:
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	uB = uA + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+98)) = uint16(uB)
	goto bG
bH:
	uD = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = uD + 1
	ch = aJ
	goto E
bI:
	kX = V
	e1 = bk + V<<2
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if uF&1073741823 != 0 {
		goto d
	}
	e2 = kX + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = e2
	if e2 != aK {
		kX = e2
		e1 = e1 + 4
		goto cv
	}
	goto d
bJ:
	if kY != 0 {
		goto cw
	}
	k6 = V
	e8 = bk + V<<2
	e9 = ci
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if k7&1073741823 != 0 {
		goto d
	}
	if k7&1073741824 != 0 {
		goto cy
	}
	k9 = e9
cz:
	fa = k6 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fa
	if fa != aK {
		k6 = fa
		e8 = e8 + 4
		e9 = k9
		goto cx
	}
	goto d
cw:
	e4 = V
	cj = bk + V<<2
	e5 = ci
	e6 = kZ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if k0&1073741823 != 0 {
		goto d
	}
	if uint32(e4) < uint32(e3) {
		goto cB
	}
	k2 = e6
	k3 = k0
cC:
	if k3&1073741824 != 0 {
		goto cD
	}
	k5 = e5
cE:
	e7 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = e7
	if e7 != aK {
		e4 = e7
		cj = cj + 4
		e5 = k5
		e6 = k2
		goto cA
	}
	goto d
cB:
	k1 = e6 + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(k1)
	uG = *(*int32)(unsafe.Add(a, uint32(cj)))
	k2 = k1
	k3 = uG
	goto cC
cD:
	k4 = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = k4
	k5 = k4
	goto cE
cy:
	k8 = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = k8
	k9 = k8
	goto cz
bK:
	fb = V
	ck = bk + V<<2
	cl = ci
	cm = kZ
	cn = la
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if lb&1073741823 != 0 {
		goto d
	}
	if uint32(fb) < uint32(e3) {
		goto cG
	}
	if lb&1073741824 == 0 {
		lg = cm
		goto aj
	}
	le = cm
cH:
	lf = cl + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = lf
	fc = lf
	fd = le
	fe = cn
ak:
	ff = fb + 1
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = ff
	if ff != aK {
		fb = ff
		ck = ck + 4
		cl = fc
		cm = fd
		cn = fe
		goto cF
	}
	goto d
aj:
	lh = cn + 1
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = lh
	fc = cl
	fd = lg
	fe = lh
	goto ak
cG:
	co = cm + 1
	*(*uint16)(unsafe.Add(a, uint32(o)+42)) = uint16(co)
	lc = *(*int32)(unsafe.Add(a, uint32(ck)))
	if lc&1073741824 != 0 {
		le = co
		goto cH
	}
	ld = 0
	if base.B2i32(bj&8 == ld)|base.B2i32(lc&1073741823 == ld) != 0 {
		fc = cl
		fd = co
		fe = cn
		goto ak
	}
	lg = co
	goto aj
bM:
	lj = cp + 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = lj
	fi = lj
	fj = cq
	goto ac
al:
	mk = 1
	vE = mj + mk
	*(*uint16)(unsafe.Add(a, uint32(ak)+50)) = uint16(vE)
	aL = mk
	goto n
am:
	mj = 1
	goto al
bP:
	vC = m.G0
	cB = vC - 16
	m.G0 = cB
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = lp
	*(*int32)(unsafe.Add(a, uint32(cB))) = fn
	m.StepsLeft = b - 1
	vD = Fn10873(m, 8584077, cB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = vD
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	goto ad
bN:
	fl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fl == 0 {
		goto an
	}
	ln = *(*int32)(unsafe.Add(a, uint32(fl)+420))
	if ln == 0 {
		goto an
	}
	fm = fl
	lo = ln
	goto bO
bQ:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	goto ad
bR:
	lu = fo
	goto bS
bT:
	fp = fo
	goto bU
cI:
	vm = m.G0
	cy = vm - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ly
	*(*int32)(unsafe.Add(a, uint32(cy))) = fr
	m.StepsLeft = b - 1
	vn = Fn10873(m, 8584077, cy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = vn
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = lC
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(lC)
	fw = m.G0
	h = fw + -64
	m.G0 = h
	if uint32((fp-5)&255) <= 1 {
		goto cJ
	}
	tN = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = tN
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = tN
	uT = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(an)+12))
	uV = *(*int32)(unsafe.Add(a, uint32(an)))
	lE = 6
	lF = uU
	cu = uV
cK:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 16777216
	lG = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(lG)
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(lE)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = lG
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cu
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cu
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = lF
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = an + 16
	m.StepsLeft = b - 1
	Fn3101(m, fw+-56)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, uint32(h)+44))
	uW = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if lH != uW {
		goto cL
	}
cM:
	u3 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if u4&2 != 0 {
		goto cN
	}
	lM = 16777216
cO:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if lN != 4 {
		goto cP
	}
cQ:
	m.G0 = h - -64
	cw = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(e+44))) = cw
	if 268435456 <= uint32(cw) {
		goto cR
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(z)+160))
	if cw == u8 {
		goto cS
	}
	lO = cw
cT:
	fy = lO + 1
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = fy
	if fy != 0 {
		goto cU
	}
	lP = 0
	m.StepsLeft = b - 1
	Fn10874(m, lP, lP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	lv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if lv == 0 {
		an = bl
		goto F
	}
	fq = bl + 16
	lw = lv
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lx&805306368 == 268435456 {
		goto cW
	}
cX:
	lA = lw - 1
	if lA != 0 {
		fq = fq + 4
		lw = lA
		goto cV
	}
	an = bl
	goto F
cW:
	fr = lx & 268435455
	ly = *(*int32)(unsafe.Add(a, uint32(z)+276))
	if uint32(ly) <= uint32(fr) {
		goto cI
	}
	uM = *(*int32)(unsafe.Add(a, uint32(z)+272))
	lz = *(*int32)(unsafe.Add(a, uint32(uM+fr<<2)))
	uN = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	*(*int32)(unsafe.Add(a, uint32(lz)+8)) = uN | 6
	goto cX
af:
	tL = 0
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = tL
	*(*int64)(unsafe.Add(a, uint32(ct))) = tL
	an = ct
	goto F
bW:
	m.StepsLeft = b - 1
	uP = Fn2612(m, lB, 16)
	a = m.M
	b = m.StepsLeft
	fv = uP
	goto bX
cJ:
	tM = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = tM
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = tM
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	lD = *(*int32)(unsafe.Add(a, uint32(an)))
	lE = 36
	lF = lD
	cu = lD
	goto cK
cL:
	bm = lH
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	if cv&7 == 0 {
		goto G
	}
	lI = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(cv&1 == lI)|base.B2i32(uint32(lJ) <= uint32(bm)) == lI {
		goto cZ
	}
c0:
	uZ = *(*int32)(unsafe.Add(a, uint32(h)+60))
	lK = *(*int32)(unsafe.Add(a, uint32(uZ+bm<<2)))
	if lK&1073741824 != 0 {
		goto c1
	}
	fx = 0
	if base.B2i32(cv&2 == fx)|(base.B2i32(cv&8 == fx)|base.B2i32(lK&1073741823 == fx))&base.B2i32(uint32(bm) < uint32(lJ)) != 0 {
		goto G
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = u1 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bm + 1
	m.StepsLeft = b - 1
	Fn3101(m, fw+-56)
	a = m.M
	b = m.StepsLeft
	lL = *(*int32)(unsafe.Add(a, uint32(h)+44))
	u2 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if lL != u2 {
		bm = lL
		goto cY
	}
	goto cM
cZ:
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	uY = uX + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(uY)
	goto c0
c1:
	u0 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = u0 + 1
	goto G
cN:
	lM = u3
	goto cO
c2:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if u5 != 0 {
		goto c2
	}
	u6 = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(u6)
	*(*int32)(unsafe.Add(a, uint32(Q))) = lN
	goto cQ
A:
	l2 = cx
	goto bY
cR:
	u7 = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+74)) = uint8(u7)
	cx = 0
	goto A
cU:
	tO = *(*int64)(unsafe.Add(a, uint32(e+lt)))
	ey = *(*int64)(unsafe.Add(a, uint32(Q)))
	vc = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(Q+15))))
	ve = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aw = ve + fy*20
	fz = 0
	*(*uint16)(unsafe.Add(a, uint32(aw-2))) = uint16(fz)
	*(*uint8)(unsafe.Add(a, uint32(aw-4))) = uint8(vd)
	*(*int32)(unsafe.Add(a, uint32(aw-8))) = fz
	*(*int32)(unsafe.Add(a, uint32(aw-16))) = vc
	vf = base.B2i32(ey&1095216660480 == 0)
	if ey&1095216660480 == 0 {
		goto c3
	}
	lQ = base.I32_wrap_i64(ey)
c4:
	*(*int32)(unsafe.Add(a, uint32(aw-12))) = lQ
	lR = base.I32_wrap_i64(int64(uint64(tO)>>32)) & 255
	if lR != 0 {
		goto c5
	}
	lS = 0
c6:
	*(*int32)(unsafe.Add(a, uint32(aw-20))) = lS
	lT = 0
	if ey&1095216660480 == 0 {
		goto c7
	}
	lU = 2
c8:
	vg = base.B2i32(lR != lT) | lU
	*(*uint8)(unsafe.Add(a, uint32(aw-3))) = uint8(vg)
	lV = *(*int32)(unsafe.Add(a, uint32(z)+188))
	vh = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if lV == vh {
		goto c9
	}
	lW = lV
da:
	vk = *(*int32)(unsafe.Add(a, uint32(z)+184))
	*(*int32)(unsafe.Add(a, uint32(vk+lW<<2))) = an
	vl = *(*int32)(unsafe.Add(a, uint32(z)+188))
	lX = 1
	*(*int32)(unsafe.Add(a, uint32(z)+188)) = vl + lX
	cx = lX
	goto A
db:
	vb = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+73)) = uint8(vb)
	cx = 0
	goto A
cS:
	m.StepsLeft = b - 1
	u9 = Fn3253(m, z+152)
	a = m.M
	b = m.StepsLeft
	if u9 == 0 {
		goto db
	}
	va = *(*int32)(unsafe.Add(a, uint32(z)+156))
	lO = va
	goto cT
c3:
	lQ = fz
	goto c4
c5:
	lS = base.I32_wrap_i64(tO)
	goto c6
c7:
	lU = lT
	goto c8
dc:
	lY = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if lY != 0 {
		goto dd
	}
	l1 = 0
	m.StepsLeft = b - 1
	Fn10874(m, l1, l1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	m.StepsLeft = b - 1
	vi = Fn3372(m, z+184)
	a = m.M
	b = m.StepsLeft
	if vi == 0 {
		goto dc
	}
	vj = *(*int32)(unsafe.Add(a, uint32(z)+188))
	lW = vj
	goto da
dd:
	lZ = 1
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = lY - lZ
	*(*uint8)(unsafe.Add(a, uint32(cr)+73)) = uint8(lZ)
	cx = 0
	goto A
ao:
	if mb == 0 {
		aL = ls
		goto n
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if mc != 0 {
		goto de
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cA == 0 {
		fC = A
		goto ap
	}
	md = *(*int32)(unsafe.Add(a, uint32(cA)+420))
	if md == 0 {
		fC = cA
		goto ap
	}
	me = cA
	mf = md
df:
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(mf)+50)))
	mh = me
	fE = vx
dg:
	if uint32(fE) < 65535 {
		mj = fE
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 8471142
	mi = 0
	m.StepsLeft = b - 1
	Fn2962(m, mh, mi, 136, e)
	a = m.M
	b = m.StepsLeft
	aL = mi
	goto n
dh:
	ma = 0
	m.StepsLeft = b - 1
	Fn10874(m, ma, ma)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	vo = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	l5 = vo + cz*20
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if uint32(l6) <= 13 {
		goto di
	}
dj:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+17)))
	l8 = int32(uint32(vp&2) >> 1)
dk:
	*(*uint8)(unsafe.Add(a, uint32(ak)+28)) = uint8(l8)
	fA = *(*int32)(unsafe.Add(a, uint32(A)+320))
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = fA
	vq = *(*int32)(unsafe.Add(a, uint32(A)+324))
	if vq == fA {
		goto dl
	}
	l9 = fA
dm:
	fB = l9 + 1
	*(*int32)(unsafe.Add(a, uint32(A)+320)) = fB
	if fB == 0 {
		goto dh
	}
	vt = *(*int32)(unsafe.Add(a, uint32(A)+316))
	*(*int32)(unsafe.Add(a, uint32(vt+fB<<2-4))) = cz | 1610612736
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(A)+364)))
	if vu == 0 {
		goto dn
	}
do:
	mb = 1
	goto ao
di:
	l7 = 1
	if l7<<(uint(l6)%32)&12800 != 0 {
		l8 = l7
		goto dk
	}
	goto dj
dl:
	m.StepsLeft = b - 1
	vr = Fn1084(m, A+312, 1)
	a = m.M
	b = m.StepsLeft
	if vr != 0 {
		vs = *(*int32)(unsafe.Add(a, uint32(A)+320))
		l9 = vs
		goto dm
	}
	mb = 0
	goto ao
dn:
	vv = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	vw = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+364)) = uint8(vw)
	*(*int32)(unsafe.Add(a, uint32(A)+360)) = vv
	goto do
ap:
	mg = *(*int32)(unsafe.Add(a, uint32(fC)+400))
	fD = *(*int32)(unsafe.Add(a, uint32(mg)+460))
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+52)))
	switch vy {
	case 0:
		goto dp
	case 1:
		goto dq
	case 2:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
de:
	me = A
	mf = mc
	goto df
H:
	vB = *(*int32)(unsafe.Add(a, uint32(mg)+388))
	mh = fC
	fE = vB
	goto dg
dq:
	vA = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if vA == -1 {
		goto am
	}
	goto H
dp:
	vz = *(*int32)(unsafe.Add(a, uint32(fD)+40))
	if vz != 0 {
		goto H
	}
	goto am
bq:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if vH != 0 {
		goto m
	}
	vI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+276)) = uint8(vI)
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(mm)
	*(*uint8)(unsafe.Add(a, uint32(l0)+236)) = uint8(mm)
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = vJ
	goto br
bs:
	vL = *(*int32)(unsafe.Add(a, uint32(l0)))
	CI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+288)))
	*(*int64)(unsafe.Add(a, uint32(vL)+448)) = CI | 4294967296
	goto bt
Y:
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if vQ != 0 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = cC + 424
	vR = *(*int32)(unsafe.Add(a, uint32(cC)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = vR
	*(*int32)(unsafe.Add(a, uint32(cC)+424)) = l0 + 212
	vS = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+80))
	vU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(vU)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = vT
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if vV != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cD + 420
	vW = *(*int32)(unsafe.Add(a, uint32(cD)+420))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = vW
	p = l0 + 76
	*(*int32)(unsafe.Add(a, uint32(cD)+420)) = p
	vX = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+80))
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = -4294967296
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+126)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fF)
	*(*uint8)(unsafe.Add(a, uint32(l0)+120)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ao
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = vY
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vZ = m.G0
	c = vZ - 144
	m.G0 = c
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	if v0&fF == ao {
		goto dr
	}
ds:
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(I)+144))
	if fG == 0 {
		goto dt
	}
	wc = *(*int32)(unsafe.Add(a, uint32(I)+140))
	cF = *(*int32)(unsafe.Add(a, uint32(wc+fG<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(I)+144)) = fG - 1
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+392)))
	if wd == 0 {
		goto aq
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if mn == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, mn)
	a = m.M
	b = m.StepsLeft
aq:
	base.MemoryFill(m, cF, int32(0), int32(393))
	j = cF
ar:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	if j == 0 {
		J = ao
		d = D
		k = y
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if ap != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 0
as:
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	if xm&1 != 0 {
		goto dv
	}
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(W)+89)))
	if xo&4 == 0 {
		goto dw
	}
	xp = *(*int32)(unsafe.Add(a, uint32(g)+400))
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+460))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	if xr == 3 {
		goto dx
	}
	xt = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(xt)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 4294902273
at:
	od = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+27)) = uint8(od)
	*(*uint16)(unsafe.Add(a, uint32(p)+25)) = uint16(od)
dw:
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+88)))
	if xu&8 == 0 {
		goto o
	}
	xv = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if xv == 0 {
		goto o
	}
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+12)))
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+14)))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	oe = 16
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ap + oe
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	c7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(c7)
	xy = 30
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(xy)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = xx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = xw
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c7
	s = c + 72
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if bs&oe == c7 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if aa == aU {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if bs&7 == 0 {
		goto dy
	}
	og = bs & 1
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(s)+42)))
	gZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bs&2 == 0 {
		goto dz
	}
	os = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if og != 0 {
		goto dA
	}
	hc = aa
	hd = bt + aa<<2
	df = c8
	dg = os
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = *(*int32)(unsafe.Add(a, uint32(hd)))
	if oA&1073741823 != 0 {
		goto e
	}
	if oA&1073741824 != 0 {
		goto dC
	}
	if uint32(hc) < uint32(gZ) {
		he = df
		hf = dg
		goto au
	}
	oC = dg + 1
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = oC
	he = df
	hf = oC
au:
	hg = hc + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = hg
	if hg != aU {
		hc = hg
		hd = hd + 4
		df = he
		dg = hf
		goto dB
	}
e:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	xB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hh == xB {
		goto o
	}
	xC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(hh) < uint32(xC) {
		goto o
	}
	R = hh
	aV = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(R) < uint32(xD) {
		goto dE
	}
	xF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(R) < uint32(xF) {
		bx = aV
		goto I
	}
	xG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(R) < uint32(xG) {
		goto av
	}
	xH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(R) < uint32(xH) {
		goto dF
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(R) < uint32(xJ) {
		goto av
	}
	xK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(R) < uint32(xK) {
		goto dG
	}
	oF = 8
dH:
	hi = oF
aw:
	if 2 < uint32(hi-3) {
		bx = aV
		goto I
	}
av:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if ax&7 == 0 {
		aW = aV
		goto J
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	xL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oG = xL + R<<2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	if oH&1073741824 != 0 {
		goto dI
	}
	oI = ax & 1
	if base.B2i32(ax&2 == 0)|ax&base.B2i32(uint32(R) < uint32(hj)) != 0 {
		bu = aV
		hk = oI
		goto ax
	}
	xM = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bu = xM&16777215 + 1
	hk = oI
ax:
	oJ = 0
	if base.B2i32(hk == oJ)|base.B2i32(uint32(hj) <= uint32(R)) == oJ {
		goto dJ
	}
	hl = oH
dK:
	if hl&1073741824 != 0 {
		goto dL
	}
	hm = 0
	if base.B2i32(ax&2 == hm)|(base.B2i32(ax&8 == hm)|base.B2i32(hl&1073741823 == hm))&base.B2i32(uint32(R) < uint32(hj)) != 0 {
		aW = bu
		goto J
	}
	xR = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = xR + 1
	aW = bu
J:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R + 1
	t = c + 72
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	if bv&16 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if ab == aX {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if bv&7 == 0 {
		goto dM
	}
	oL = bv & 1
	dh = *(*int32)(unsafe.Add(a, uint32(t)+48))
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(t)+42)))
	hp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bv&2 == 0 {
		goto dN
	}
	oX = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if oL != 0 {
		goto dO
	}
	hC = ab
	hD = bw + ab<<2
	do = dh
	dp = oX
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if o5&1073741823 != 0 {
		goto f
	}
	if o5&1073741824 != 0 {
		goto dQ
	}
	if uint32(hC) < uint32(hp) {
		hE = do
		hF = dp
		goto ay
	}
	o7 = dp + 1
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = o7
	hE = do
	hF = o7
ay:
	hG = hC + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = hG
	if hG != aX {
		hC = hG
		hD = hD + 4
		do = hE
		dp = hF
		goto dP
	}
f:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	xU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hH == xU {
		bx = aW
		goto I
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(xV) <= uint32(hH) {
		R = hH
		aV = aW
		goto dD
	}
	bx = aW
I:
	if bx == 0 {
		goto o
	}
	hI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	o8 = hI + 1
	if o8 < 0 {
		goto dR
	}
	hJ = g + 12
	xY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if hI == xY {
		goto dS
	}
	o9 = o8
dT:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o9
	x1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x2 = 177
	*(*uint8)(unsafe.Add(a, uint32(x1+hI))) = uint8(x2)
	x3 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	hK = x3 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = hK
	x4 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(x4) < uint32(hK) {
		goto dU
	}
dV:
	dq = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	pa = dr + 4
	if pa < 0 {
		goto dX
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(x7-dr) <= 3 {
		goto dY
	}
	pb = pa
dZ:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pb
	ya = *(*int32)(unsafe.Add(a, uint32(g)+16))
	yb = 178
	*(*uint8)(unsafe.Add(a, uint32(ya+dr))) = uint8(yb)
	pc = *(*int32)(unsafe.Add(a, uint32(g)+184))
	yc = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(yc) < uint32(pc) {
		goto d0
	}
d1:
	yd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	pd = yd + dr
	*(*uint16)(unsafe.Add(a, uint32(pd)+1)) = uint16(dq)
	ye = int32(uint32(dq) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(pd+3))) = uint8(ye)
	pe = dq + 1
	if bx != pe {
		dq = pe
		goto dW
	}
	hL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	pf = hL + 1
	if pf < 0 {
		goto d2
	}
	yh = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if hL == yh {
		goto d3
	}
	pg = pf
d4:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = pg
	yk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	yl = 226
	*(*uint8)(unsafe.Add(a, uint32(yk+hL))) = uint8(yl)
	ym = *(*int32)(unsafe.Add(a, uint32(g)+184))
	hM = ym - 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = hM
	yn = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(hM) <= uint32(yn) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = hM
o:
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ph
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(W)+68)))
	yp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(W)+88)))
	yq = *(*int32)(unsafe.Add(a, uint32(W)+64))
	by = *(*int32)(unsafe.Add(a, uint32(W)+52))
	l = *(*int32)(unsafe.Add(a, uint32(g)+400))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if pi == ph {
		goto d5
	}
	hP = g
	pk = pi
d6:
	hQ = *(*int32)(unsafe.Add(a, uint32(pk)+56))
	pl = *(*int32)(unsafe.Add(a, uint32(hP)+320))
	if uint32(pl) <= uint32(hQ) {
		goto d7
	}
	yr = *(*int32)(unsafe.Add(a, uint32(hP)+316))
	pm = *(*int32)(unsafe.Add(a, uint32(yr+hQ<<2)))
	if pm <= -1879048193 {
		goto d8
	}
	pn = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+29)) = uint16(pn)
	ys = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ys)
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(pn)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pm & 268435455
az:
	CS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = CS
	ay = 0
	yt = base.B2i32(hN&8 != ay)
	yu = m.G0
	E = yu - 32
	m.G0 = E
	*(*uint8)(unsafe.Add(a, uint32(E)+31)) = uint8(base.B2i32(yo&7 == 1))
	*(*uint8)(unsafe.Add(a, uint32(E)+30)) = uint8(ay)
	if by != 0 {
		goto d9
	}
	pu = l + 8
	yx = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if uint32(yx) <= 15 {
		goto ea
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dt == 0 {
		goto aA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	hU = (0-hT)&7 + hT
	hV = hU + 16
	yz = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if base.B2i32(uint32(yz) < uint32(hV))|base.B2i32(uint32(hV) < uint32(hT)) != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = hV
	if hU != 0 {
		du = hU
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	yA = Fn2611(m, pu, 16)
	a = m.M
	b = m.StepsLeft
	hW = yA
eb:
	if hW != 0 {
		du = hW
		goto aB
	}
	yB = 1
	*(*uint8)(unsafe.Add(a, uint32(ds)+73)) = uint8(yB)
	qU = 0
ec:
	m.G0 = E + 32
	if qU == 0 {
		J = ay
		d = D
		k = y
		goto b
	}
	zn = *(*int32)(unsafe.Add(a, uint32(g)+320))
	*(*int32)(unsafe.Add(a, uint32(g)+408)) = zn
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	qV = *(*int32)(unsafe.Add(a, uint32(g)+400))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+156))
	if uint32(dZ) < uint32(qW) {
		goto ed
	}
	m.StepsLeft = b - 1
	Fn10874(m, dZ, qW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	if J == 0 {
		B = d
		C = k
		goto a
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(rd)+52))
	if bK == 0 {
		goto w
	}
	zF = int32(*(*uint16)(unsafe.Add(a, uint32(rd)+88)))
	zG = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+12)))
	zH = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+14)))
	a2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	re = 16
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bK + re
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 8589934592
	iP = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(iP)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = iP
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = zH
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = zG
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iP
	rf = zF & 8
	if rf != 0 {
		goto ef
	}
	iQ = re
eg:
	if iQ&8 != 0 {
		goto eh
	}
	rg = 7
ei:
	zI = rg | iQ
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(zI)
	w = d + 40
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if bL&16 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if ae == a3 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if bL&7 == 0 {
		goto ej
	}
	ri = bL & 1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+48))
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bL&2 == 0 {
		goto ek
	}
	ru = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if ri != 0 {
		goto el
	}
	i6 = ae
	i7 = bM + ae<<2
	d9 = d2
	ea = ru
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = *(*int32)(unsafe.Add(a, uint32(i7)))
	if rC&1073741823 != 0 {
		goto g
	}
	if rC&1073741824 != 0 {
		goto en
	}
	if uint32(i6) < uint32(iT) {
		i8 = d9
		i9 = ea
		goto aC
	}
	rE = ea + 1
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = rE
	i8 = d9
	i9 = rE
aC:
	ja = i6 + 1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = ja
	if ja != a3 {
		i6 = ja
		i7 = i7 + 4
		d9 = i8
		ea = i9
		goto em
	}
g:
	jb = *(*int32)(unsafe.Add(a, uint32(d)+76))
	zL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(zL) <= uint32(jb) {
		goto w
	}
	zM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if jb == zM {
		goto w
	}
	rF = jb
	bN = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	rG = *(*int32)(unsafe.Add(a, uint32(zN+rF<<2)))
	if rG&1073741824 == 0 {
		bS = bN
		goto K
	}
	K = rG & 1073741823
	if rf != 0 {
		goto ep
	}
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jl
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(jl)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8
	jm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jm
	at = d + 96
	bQ = *(*int32)(unsafe.Add(a, uint32(jm)+420))
	a5 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+392)))
	if Ah != 0 {
		goto eq
	}
	sq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if sq == 0 {
		goto p
	}
	ef = a5 + 8
	sr = sq << 4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Al = *(*int32)(unsafe.Add(a, uint32(ef)))
	if Al == K {
		sw = ef
		js = jl
		goto aD
	}
	ss = 16
	st = sr - ss
	if st != 0 {
		ef = ef + ss
		sr = st
		goto er
	}
p:
	An = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+24)))
	sz = 0
	if base.B2i32(An == sz)|base.B2i32(K == 536871015) == sz {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
aE:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if Ap != 0 {
		goto et
	}
	m.StepsLeft = b - 1
	Fn3088(m, d+28, bQ, jm, K)
	a = m.M
	b = m.StepsLeft
eu:
	m.StepsLeft = b - 1
	Aq = Fn3142(m, d+8)
	a = m.M
	b = m.StepsLeft
	if Aq == 0 {
		B = d
		C = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+20))
	sA = eg + 3
	if sA < 0 {
		goto ev
	}
	At = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Au = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if uint32(Au-eg) <= 2 {
		goto ew
	}
	sB = sA
ex:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = sB
	Ax = *(*int32)(unsafe.Add(a, uint32(S)+16))
	Ay = 190
	*(*uint8)(unsafe.Add(a, uint32(Ax+eg))) = uint8(Ay)
	Az = *(*int32)(unsafe.Add(a, uint32(S)+184))
	jt = Az + 1
	*(*int32)(unsafe.Add(a, uint32(S)+184)) = jt
	AA = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if uint32(AA) < uint32(jt) {
		goto ey
	}
ez:
	AB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*uint16)(unsafe.Add(a, uint32(AB+eg)+1)) = uint16(At)
	m.StepsLeft = b - 1
	AC = Fn3143(m, d+8)
	a = m.M
	b = m.StepsLeft
	if AC == 0 {
		B = d
		C = k
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ju = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	sC = ju + 1
	if sC < 0 {
		goto eA
	}
	AF = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if ju == AF {
		goto eB
	}
	sD = sC
eC:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = sD
	AI = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	AJ = 226
	*(*uint8)(unsafe.Add(a, uint32(AI+ju))) = uint8(AJ)
	AK = *(*int32)(unsafe.Add(a, uint32(ah)+184))
	jv = AK - 1
	*(*int32)(unsafe.Add(a, uint32(ah)+184)) = jv
	AL = *(*int32)(unsafe.Add(a, uint32(ah)+180))
	if uint32(jv) <= uint32(AL) {
		bS = bN
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+180)) = jv
	bS = bN
K:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if eh&7 == 0 {
		goto eD
	}
	sE = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	sF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(eh&1 == sE)|base.B2i32(uint32(sF) <= uint32(a6)) == sE {
		goto eE
	}
eF:
	AP = *(*int32)(unsafe.Add(a, uint32(d)+92))
	sG = *(*int32)(unsafe.Add(a, uint32(AP+a6<<2)))
	if sG&1073741824 != 0 {
		goto eG
	}
	jw = 0
	if base.B2i32(eh&2 == jw)|(base.B2i32(eh&8 == jw)|base.B2i32(sG&1073741823 == jw))&base.B2i32(uint32(a6) < uint32(sF)) != 0 {
		ei = a6
		goto L
	}
	AR = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = AR + 1
	ei = a6
L:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ei + 1
	x = d + 40
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if bT&16 == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if ai == a7 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if bT&7 == 0 {
		goto eH
	}
	sI = bT & 1
	ej = *(*int32)(unsafe.Add(a, uint32(x)+48))
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	jz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bT&2 == 0 {
		goto eI
	}
	sU = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if sI != 0 {
		goto eJ
	}
	jM = ai
	jN = bU + ai<<2
	eq = ej
	er = sU
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(jN)))
	if s2&1073741823 != 0 {
		goto h
	}
	if s2&1073741824 != 0 {
		goto eL
	}
	if uint32(jM) < uint32(jz) {
		jO = eq
		jP = er
		goto aF
	}
	s4 = er + 1
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s4
	jO = eq
	jP = s4
aF:
	jQ = jM + 1
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = jQ
	if jQ != a7 {
		jM = jQ
		jN = jN + 4
		eq = jO
		er = jP
		goto eK
	}
h:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+76))
	AU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(jR) < uint32(AU) {
		goto eM
	}
eN:
	if bS == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	jS = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	s5 = jS + 1
	if s5 < 0 {
		goto eO
	}
	AY = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if jS == AY {
		goto eP
	}
	s6 = s5
eQ:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = s6
	A1 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	A2 = 226
	*(*uint8)(unsafe.Add(a, uint32(A1+jS))) = uint8(A2)
	A3 = *(*int32)(unsafe.Add(a, uint32(aj)+184))
	jT = A3 - 1
	*(*int32)(unsafe.Add(a, uint32(aj)+184)) = jT
	A4 = *(*int32)(unsafe.Add(a, uint32(aj)+180))
	if uint32(jT) <= uint32(A4) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+180)) = jT
w:
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(A5)+88)))
	if A6&8 != 0 {
		goto eR
	}
eS:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	s7 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if s7&67108864 != 0 {
		goto eT
	}
	jZ = s7
eU:
	if jZ&131072 != 0 {
		goto eV
	}
	j5 = jZ
eW:
	if j5&536870912 != 0 {
		goto eX
	}
	tk = j5
eY:
	if tk&49152 != 16384 {
		goto aG
	}
	kb = 536871015
	tl = 0
	BT = m.G0
	P = BT - 48
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = tl
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = kb
	*(*uint8)(unsafe.Add(a, uint32(P)+12)) = uint8(tl)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = f
	tm = *(*int32)(unsafe.Add(a, uint32(f)+420))
	m.StepsLeft = b - 1
	Fn3087(m, P+32, tm, kb)
	a = m.M
	b = m.StepsLeft
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+40)))
	if BU != 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn3088(m, P+24, tm, f, kb)
	a = m.M
	b = m.StepsLeft
e0:
	bb = 0
	tn = P + 4
	m.StepsLeft = b - 1
	BV = Fn3142(m, tn)
	a = m.M
	b = m.StepsLeft
	if BV == bb {
		aH = bb
		goto q
	}
	m.StepsLeft = b - 1
	BW = Fn2960(m, f, 138)
	a = m.M
	b = m.StepsLeft
	if BW == 0 {
		aH = bb
		goto q
	}
	m.StepsLeft = b - 1
	BX = Fn3143(m, tn)
	a = m.M
	b = m.StepsLeft
	if BX == 0 {
		aH = bb
		goto q
	}
	kc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	to = kc + 1
	if to < 0 {
		goto e1
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if kc == B0 {
		goto e2
	}
	tp = to
e3:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = tp
	B3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B4 = 226
	*(*uint8)(unsafe.Add(a, uint32(B3+kc))) = uint8(B4)
	B5 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	kd = 1
	ke = B5 - kd
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = ke
	B6 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(ke) <= uint32(B6) {
		aH = kd
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = ke
	aH = kd
q:
	m.G0 = P + 48
	if aH != 0 {
		goto aG
	}
	bV = 0
B:
	if bV == 0 {
		B = d
		C = k
		goto a
	}
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(tq)+88)))
	if B7&8 == 0 {
		goto e4
	}
	bW = tq
e5:
	Cc = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if Cc&49152 != 16384 {
		ex = bW
		goto aH
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+88)))
	if Cd&24 != 0 {
		goto e6
	}
	if tr == 0 {
		goto e7
	}
	ex = bW
aH:
	CC = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+68)))
	if CC&7 != 3 {
		goto aI
	}
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+6)))
	if CD&8 != 0 {
		goto aI
	}
	CE = *(*int32)(unsafe.Add(a, uint32(l0)))
	tF = 0
	m.StepsLeft = b - 1
	CF = Fn3036(m, CE, tF)
	a = m.M
	b = m.StepsLeft
	if CF == tF {
		B = d
		C = k
		goto a
	}
aI:
	B = d
	C = 1
	goto a
dr:
	*(*int32)(unsafe.Add(a, uint32(g)+412)) = p
	goto ds
dt:
	v2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fH = v2 + 1
	v3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(v3) < uint32(fH) {
		goto e8
	}
e9:
	v5 = *(*int32)(unsafe.Add(a, uint32(I)+148))
	if uint32(v5) < uint32(fH) {
		goto fa
	}
fb:
	m.StepsLeft = b - 1
	cE = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		base.MemoryFill(m, cE, int32(0), int32(400))
		v8 = *(*int32)(unsafe.Add(a, uint32(I)))
		v9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
		*(*int32)(unsafe.Add(a, uint32(v8+v9<<2))) = cE
		wa = *(*int32)(unsafe.Add(a, uint32(I)+4))
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = wa + 1
		j = cE
		goto ar
	}
aJ:
	wb = 1
	*(*uint8)(unsafe.Add(a, uint32(v1)+73)) = uint8(wb)
	j = 0
	goto ar
e8:
	m.StepsLeft = b - 1
	v4 = Fn2953(m, I, 1)
	a = m.M
	b = m.StepsLeft
	if v4 == 0 {
		goto aJ
	}
	goto e9
fa:
	v6 = *(*int32)(unsafe.Add(a, uint32(I)+144))
	m.StepsLeft = b - 1
	v7 = Fn2953(m, I+140, fH-v6)
	a = m.M
	b = m.StepsLeft
	if v7 == 0 {
		goto aJ
	}
	goto fb
M:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 144
	goto ee
du:
	we = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+12)))
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+14)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	mo = 16
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ap + mo
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	fI = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fI
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = wf
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = we
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fI
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(W)+88)))
	if wg&8 != 0 {
		goto fc
	}
	fJ = mo
fd:
	if fJ&8 != 0 {
		goto fe
	}
	mp = 7
ff:
	wh = mp | fJ
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(wh)
	q = c + 72
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if bn&16 == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if X == aN {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if bn&7 == 0 {
		goto fg
	}
	mr = bn & 1
	cG = *(*int32)(unsafe.Add(a, uint32(q)+48))
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(q)+42)))
	fM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bn&2 == 0 {
		goto fh
	}
	mD = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if mr != 0 {
		goto fi
	}
	fZ = X
	f0 = bo + X<<2
	cN = cG
	cO = mD
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(f0)))
	if mL&1073741823 != 0 {
		goto i
	}
	if mL&1073741824 != 0 {
		goto fk
	}
	if uint32(fZ) < uint32(fM) {
		f1 = cN
		f2 = cO
		goto aK
	}
	mN = cO + 1
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = mN
	f1 = cN
	f2 = mN
aK:
	f3 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = f3
	if f3 != aN {
		fZ = f3
		f0 = f0 + 4
		cN = f1
		cO = f2
		goto fj
	}
i:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	wk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if mO != wk {
		goto fl
	}
fm:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = gW
	xl = *(*int32)(unsafe.Add(a, uint32(g)+404))
	if uint32(gW) <= uint32(xl) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g)+404)) = gW
	goto as
fc:
	fJ = 24
	goto fd
fe:
	mp = 6
	goto ff
fg:
	mq = X
	fK = bo + X<<2
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = *(*int32)(unsafe.Add(a, uint32(fK)))
	if wi&1073741823 != 0 {
		goto i
	}
	fL = mq + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fL
	if fL != aN {
		mq = fL
		fK = fK + 4
		goto fn
	}
	goto i
fh:
	if mr != 0 {
		goto fo
	}
	mz = X
	fR = bo + X<<2
	fS = cG
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mA = *(*int32)(unsafe.Add(a, uint32(fR)))
	if mA&1073741823 != 0 {
		goto i
	}
	if mA&1073741824 != 0 {
		goto fq
	}
	mC = fS
fr:
	fT = mz + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fT
	if fT != aN {
		mz = fT
		fR = fR + 4
		fS = mC
		goto fp
	}
	goto i
fo:
	fN = X
	cH = bo + X<<2
	fO = cG
	fP = ms
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if mt&1073741823 != 0 {
		goto i
	}
	if uint32(fN) < uint32(fM) {
		goto ft
	}
	mv = fP
	mw = mt
fu:
	if mw&1073741824 != 0 {
		goto fv
	}
	my = fO
fw:
	fQ = fN + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fQ
	if fQ != aN {
		fN = fQ
		cH = cH + 4
		fO = my
		fP = mv
		goto fs
	}
	goto i
ft:
	mu = fP + 1
	*(*uint16)(unsafe.Add(a, uint32(q)+42)) = uint16(mu)
	wj = *(*int32)(unsafe.Add(a, uint32(cH)))
	mv = mu
	mw = wj
	goto fu
fv:
	mx = fO + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = mx
	my = mx
	goto fw
fq:
	mB = fS + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = mB
	mC = mB
	goto fr
fi:
	fU = X
	cI = bo + X<<2
	cJ = cG
	cK = ms
	cL = mD
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if mE&1073741823 != 0 {
		goto i
	}
	if uint32(fU) < uint32(fM) {
		goto fy
	}
	if mE&1073741824 == 0 {
		mJ = cK
		goto aL
	}
	mH = cK
fz:
	mI = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = mI
	fV = mI
	fW = mH
	fX = cL
aM:
	fY = fU + 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fY
	if fY != aN {
		fU = fY
		cI = cI + 4
		cJ = fV
		cK = fW
		cL = fX
		goto fx
	}
	goto i
aL:
	mK = cL + 1
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = mK
	fV = cJ
	fW = mJ
	fX = mK
	goto aM
fy:
	cM = cK + 1
	*(*uint16)(unsafe.Add(a, uint32(q)+42)) = uint16(cM)
	mF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if mF&1073741824 != 0 {
		mH = cM
		goto fz
	}
	mG = 0
	if base.B2i32(bn&8 == mG)|base.B2i32(mF&1073741823 == mG) != 0 {
		fV = cJ
		fW = cM
		fX = cL
		goto aM
	}
	mJ = cM
	goto aL
fk:
	mM = cN + 1
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = mM
	f1 = mM
	f2 = cO
	goto aK
fl:
	Y = mO
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(mP) <= 16777215 {
		goto fB
	}
fC:
	f4 = 0
	m.StepsLeft = b - 1
	Fn2962(m, g, f4, 293, f4)
	a = m.M
	b = m.StepsLeft
	J = f4
	d = D
	k = y
	goto b
fD:
	wl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(wl) <= uint32(Y) {
		goto fE
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if wv&7 != 0 {
		goto fF
	}
	mV = mU
	mW = 0
fG:
	wI = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+66)) = uint16(wI)
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(mW)
	wJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(wJ)
	aO = mV & -16777216
x:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aO
	wK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	wL = *(*int32)(unsafe.Add(a, uint32(wK+Y<<2)))
	aP = wL & 1073741823
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+392)))
	if wM != 0 {
		goto fH
	}
	nd = *(*int32)(unsafe.Add(a, uint32(j)))
	ne = nd << 4
	if nd != 0 {
		goto fI
	}
fJ:
	ng = 0
	gi = ne | 8
fK:
	gj = j + gi
	if ng != 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aP
	if gi == 392 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = aP
	CQ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(gj)+8)) = CQ
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+392)))
	if w1 == 0 {
		goto fN
	}
	goto M
fB:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if uint32(mQ) < 16777216 {
		goto fD
	}
	goto fC
fO:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 260
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+71)))
	aO = wG | wH<<24
	goto x
fP:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -63997
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+71)))
	aO = wF << 24
	goto x
fF:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -65528
	aO = mU & -16777216
	goto x
fQ:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+124))
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(ww+Y<<2)+3)))
	if wx&64 == 0 {
		goto fR
	}
	wC = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+66)) = uint16(wC)
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(ar)
	wD = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(wD)
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+71)))
	aO = wE<<24 | mQ
	goto x
fE:
	wm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(Y) < uint32(wm) {
		goto fS
	}
	wo = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(Y) < uint32(wo) {
		ar = 2
		goto y
	}
	wp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(Y) < uint32(wp) {
		ar = 3
		goto y
	}
	wq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(Y) < uint32(wq) {
		goto fT
	}
	ws = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if uint32(Y) < uint32(ws) {
		ar = 5
		goto y
	}
	wt = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(Y) < uint32(wt) {
		goto fU
	}
	mT = 8
fV:
	ar = mT
y:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if f5&7 != 0 {
		goto fQ
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mV = wu
	mW = ar
	goto fG
fS:
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if wn&8 != 0 {
		goto fW
	}
	mR = 1
fX:
	ar = mR
	goto y
fW:
	mR = 3
	goto fX
fT:
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if wr&32 != 0 {
		goto fY
	}
	mS = 4
fZ:
	ar = mS
	goto y
fY:
	mS = 6
	goto fZ
fU:
	mT = 7
	goto fV
fR:
	if f5&1 != 0 {
		goto f0
	}
f1:
	if f5&2 == 0 {
		goto fP
	}
	wz = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+66)) = uint16(wz)
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(ar)
	wA = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(wA)
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+71)))
	aO = wB<<24 | mP
	goto x
f0:
	wy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(Y) < uint32(wy) {
		goto fO
	}
	goto f1
C:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if cW&7 == 0 {
		goto f2
	}
	nL = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	nM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(cW&1 == nL)|base.B2i32(uint32(nM) <= uint32(aR)) == nL {
		goto f3
	}
f4:
	xf = *(*int32)(unsafe.Add(a, uint32(c)+124))
	nN = *(*int32)(unsafe.Add(a, uint32(xf+aR<<2)))
	if nN&1073741824 != 0 {
		goto f5
	}
	gB = 0
	if base.B2i32(cW&2 == gB)|(base.B2i32(cW&8 == gB)|base.B2i32(nN&1073741823 == gB))&base.B2i32(uint32(aR) < uint32(nM)) != 0 {
		cX = aR
		goto N
	}
	xh = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = xh + 1
	cX = aR
N:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cX + 1
	r = c + 72
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+40)))
	if bq&16 == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if Z == aS {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if bq&7 == 0 {
		goto f6
	}
	nP = bq & 1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+48))
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+42)))
	gE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bq&2 == 0 {
		goto f7
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if nP != 0 {
		goto f8
	}
	gR = Z
	gS = br + Z<<2
	c5 = cY
	c6 = n1
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if n9&1073741823 != 0 {
		goto j
	}
	if n9&1073741824 != 0 {
		goto ga
	}
	if uint32(gR) < uint32(gE) {
		gT = c5
		gU = c6
		goto aN
	}
	ob = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = ob
	gT = c5
	gU = ob
aN:
	gV = gR + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = gV
	if gV != aS {
		gR = gV
		gS = gS + 4
		c5 = gT
		c6 = gU
		goto f9
	}
j:
	oc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	xk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if oc != xk {
		Y = oc
		goto fA
	}
	goto fm
O:
	xa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	xb = 1
	*(*uint8)(unsafe.Add(a, uint32(xa)+73)) = uint8(xb)
	J = 0
	d = D
	k = y
	goto b
aO:
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w7 = *(*int32)(unsafe.Add(a, uint32(w5+w6<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = w7 & 1073741823
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+392)))
	if w8 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	w9 = Fn3098(m, j, c+44, c+136, c - -64)
	a = m.M
	b = m.StepsLeft
	if w9 != 0 {
		goto C
	}
	goto O
aP:
	if gA != 0 {
		goto gb
	}
	nK = nJ
gc:
	CR = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(nK)+8)) = CR
	goto C
P:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gz
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cV
	if cT == gz {
		goto aO
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if uint32(w4) < 2 {
		goto aO
	}
	nJ = 0
	gA = cV
	goto aP
Q:
	gx = base.I32_wrap_i64(int64(uint64(eB) >> 32))
	gy = base.I32_wrap_i64(eB)
	if gy == 0 {
		goto gd
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1 < uint32(w3) {
		goto ge
	}
	nI = 0
gf:
	cT = gy
	cU = gx
	cV = nI
	goto P
fH:
	mX = -2
	mY = aP * -1640531527
	if uint32(mY) <= 1 {
		goto gg
	}
	bp = mY & mX
gh:
	f6 = 0
	cP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cP == f6 {
		goto gi
	}
	tP = *(*int64)(unsafe.Add(a, uint32(j)))
	m0 = base.I32_wrap_i64(tP) & 255
	f7 = int32(uint32(bp) >> (uint(m0) % 32))
	m1 = 2
	f8 = cP + f7<<(uint(m1)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f8
	m2 = 32 - m0
	m3 = cP + int32(1)<<(uint(m2)%32)<<(uint(m1)%32) + f7<<4
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = m3
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if f9 == 0 {
		goto gj
	}
	if f9&-2 != bp {
		goto aQ
	}
	wN = *(*int32)(unsafe.Add(a, uint32(m3)))
	if aP != wN {
		goto aQ
	}
	CK = *(*int64)(unsafe.Add(a, uint32(c)+136))
	eB = CK
	goto Q
gg:
	bp = mX
	goto gh
gi:
	mZ = 0
	cT = mZ
	cU = mZ
	cV = f6
	goto P
gj:
	CJ = *(*int64)(unsafe.Add(a, uint32(c)+136))
	eB = CJ
	goto Q
aQ:
	m4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(m4)
	m5 = -1
	CL = *(*int64)(unsafe.Add(a, uint32(c)+128))
	ga = cP
	m6 = f7
	gb = 1
	gc = f9
	m7 = m4
	m8 = f8
	ki = tP
	kj = CL
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = c + 128
	if m7 != 0 {
		aQ = ga
		gd = m9
		ez = ki
		eA = kj
		ge = 1
		goto aR
	}
	if gc == 1 {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(m8))) = gc | 1
	CN = *(*int64)(unsafe.Add(a, uint32(j)))
	wO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = wO
	gd = c + 136
	ez = CN
	eA = kj
	ge = 0
aR:
	gf = (m6 + gb) & int32(int64(m5<<(uint(m2)%32))^int64(m5))
	gg = aQ + gf<<2
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = gg
	if aQ != 0 {
		goto gm
	}
	na = 0
gn:
	nb = aQ + na<<2 + gf<<4
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = nb
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if gh != 0 {
		goto gp
	}
	nc = gd
gq:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = eA
	CO = *(*int64)(unsafe.Add(a, uint32(nc)))
	eB = CO
	goto Q
gl:
	CM = *(*int64)(unsafe.Add(a, uint32(c)+136))
	aQ = ga
	gd = m9
	ez = ki
	eA = CM
	ge = 1
	goto aR
gm:
	na = int32(1) << (uint(32-base.I32_wrap_i64(ez)&255) % 32)
	goto gn
aS:
	ga = aQ
	m6 = gf
	gb = gb + 1
	gc = gh
	m7 = ge
	m8 = gg
	ki = ez
	kj = eA
	goto gk
gp:
	if gh&-2 != bp {
		goto aS
	}
	wP = *(*int32)(unsafe.Add(a, uint32(nb)))
	if aP != wP {
		goto aS
	}
	nc = c + 136
	goto gq
gr:
	ng = 1
	gi = cQ + 8
	goto fK
fI:
	cQ = 0
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(cQ+(j+8))))
	if aP == wQ {
		goto gr
	}
	nf = cQ + 16
	if ne != nf {
		cQ = nf
		goto gs
	}
	goto fJ
fL:
	nJ = gj
	gA = 0
	goto aP
fM:
	m.StepsLeft = b - 1
	wR = Fn2773(m, j)
	a = m.M
	b = m.StepsLeft
	if wR == 0 {
		goto O
	}
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+392)))
	if wS == 0 {
		goto M
	}
	nh = c + 136
	ni = 0
	wT = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	wU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	gk = 32 - nk
	gl = int32(1) << (uint(gk) % 32)
	nl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if nl != 0 {
		goto gt
	}
	gm = ni
gu:
	if uint32(int32(uint32(gm*3)>>2)) <= uint32(nj+wU) {
		goto gv
	}
	nq = nk
	cR = nl
	nr = gk
	ns = gl
gw:
	nt = -2
	nu = wT * -1640531527
	if uint32(nu) <= 1 {
		goto gx
	}
	cS = nu & nt
gy:
	gn = int32(uint32(cS) >> (uint(nq) % 32))
	nv = 2
	gp = cR + gn<<(uint(nv)%32)
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if uint32(gq) < uint32(nv) {
		goto gz
	}
	nx = -1
	gr = 1
	ny = gn
	nz = gp
	nA = gq
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = 1
	*(*int32)(unsafe.Add(a, uint32(nz))) = nA | gs
	nB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gt = (gr + ny) & int32(int64(nx<<(uint(nr)%32))^int64(nx))
	gu = nB + gt<<2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if uint32(gs) < uint32(gv) {
		gr = gr + gs
		ny = gt
		nz = gu
		nA = gv
		goto gA
	}
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	nC = gu
	nD = gv
	gw = nB + int32(1)<<(uint(32-wX)%32)<<2 + gt<<4
gB:
	nE = 1
	if nD == nE {
		goto gC
	}
	nG = cS
gD:
	*(*int32)(unsafe.Add(a, uint32(nC))) = nG
	wZ = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = wZ
	CP = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	*(*int64)(unsafe.Add(a, uint32(gw)+8)) = CP
	w0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w0 + 1
	nH = nE
gE:
	if nH != 0 {
		goto C
	}
	goto O
gt:
	gm = gl
	goto gu
gv:
	nm = 2
	if uint32(nj) < uint32(int32(uint32(gm)>>(uint(nm)%32))) {
		goto gF
	}
	nn = gl
gG:
	m.StepsLeft = b - 1
	wV = Fn2954(m, j, nn)
	a = m.M
	b = m.StepsLeft
	if wV == 2 {
		nH = ni
		goto gE
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	np = 32 - no
	wW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	nq = no
	cR = wW
	nr = np
	ns = int32(1) << (uint(np) % 32)
	goto gw
gF:
	nn = nm << (uint(gk) % 32)
	goto gG
gx:
	cS = nt
	goto gy
gz:
	if cR != 0 {
		goto gH
	}
	nw = 0
gI:
	nC = gp
	nD = gq
	gw = cR + nw<<2 + gn<<4
	goto gB
gH:
	nw = ns
	goto gI
gC:
	wY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	nF = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = wY - nF
	nG = cS | nF
	goto gD
fN:
	w2 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w2 + 1
	goto C
gd:
	cT = 0
	cU = gx
	cV = f6
	goto P
ge:
	nI = gy
	goto gf
gb:
	nK = gA
	goto gc
f2:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cX = xc
	goto N
f3:
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	xe = xd + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(xe)
	goto f4
f5:
	xg = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = xg + 1
	cX = aR
	goto N
f6:
	nO = Z
	gC = br + Z<<2
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xi = *(*int32)(unsafe.Add(a, uint32(gC)))
	if xi&1073741823 != 0 {
		goto j
	}
	gD = nO + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = gD
	if gD != aS {
		nO = gD
		gC = gC + 4
		goto gJ
	}
	goto j
f7:
	if nP != 0 {
		goto gK
	}
	nX = Z
	gJ = br + Z<<2
	gK = cY
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if nY&1073741823 != 0 {
		goto j
	}
	if nY&1073741824 != 0 {
		goto gM
	}
	n0 = gK
gN:
	gL = nX + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = gL
	if gL != aS {
		nX = gL
		gJ = gJ + 4
		gK = n0
		goto gL
	}
	goto j
gK:
	gF = Z
	cZ = br + Z<<2
	gG = cY
	gH = nQ
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if nR&1073741823 != 0 {
		goto j
	}
	if uint32(gF) < uint32(gE) {
		goto gP
	}
	nT = gH
	nU = nR
gQ:
	if nU&1073741824 != 0 {
		goto gR
	}
	nW = gG
gS:
	gI = gF + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = gI
	if gI != aS {
		gF = gI
		cZ = cZ + 4
		gG = nW
		gH = nT
		goto gO
	}
	goto j
gP:
	nS = gH + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+42)) = uint16(nS)
	xj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	nT = nS
	nU = xj
	goto gQ
gR:
	nV = gG + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = nV
	nW = nV
	goto gS
gM:
	nZ = gK + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = nZ
	n0 = nZ
	goto gN
f8:
	gM = Z
	c0 = br + Z<<2
	c1 = cY
	c2 = nQ
	c3 = n1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if n2&1073741823 != 0 {
		goto j
	}
	if uint32(gM) < uint32(gE) {
		goto gU
	}
	if n2&1073741824 == 0 {
		n7 = c2
		goto aT
	}
	n5 = c2
gV:
	n6 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = n6
	gN = n6
	gO = n5
	gP = c3
aU:
	gQ = gM + 1
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = gQ
	if gQ != aS {
		gM = gQ
		c0 = c0 + 4
		c1 = gN
		c2 = gO
		c3 = gP
		goto gT
	}
	goto j
aT:
	n8 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = n8
	gN = c1
	gO = n7
	gP = n8
	goto aU
gU:
	c4 = c2 + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+42)) = uint16(c4)
	n3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if n3&1073741824 != 0 {
		n5 = c4
		goto gV
	}
	n4 = 0
	if base.B2i32(bq&8 == n4)|base.B2i32(n3&1073741823 == n4) != 0 {
		gN = c1
		gO = c4
		gP = c3
		goto aU
	}
	n7 = c4
	goto aT
ga:
	oa = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = oa
	gT = oa
	gU = c6
	goto aN
dv:
	xn = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(xn)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 4294901760
	goto at
dx:
	xs = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(xs)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 4294901760
	goto at
dy:
	of = aa
	gX = bt + aa<<2
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xz = *(*int32)(unsafe.Add(a, uint32(gX)))
	if xz&1073741823 != 0 {
		goto e
	}
	gY = of + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = gY
	if gY != aU {
		of = gY
		gX = gX + 4
		goto gW
	}
	goto e
dz:
	if og != 0 {
		goto gX
	}
	oo = aa
	g4 = bt + aa<<2
	g5 = c8
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(g4)))
	if op&1073741823 != 0 {
		goto e
	}
	if op&1073741824 != 0 {
		goto gZ
	}
	or = g5
g0:
	g6 = oo + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = g6
	if g6 != aU {
		oo = g6
		g4 = g4 + 4
		g5 = or
		goto gY
	}
	goto e
gX:
	g0 = aa
	c9 = bt + aa<<2
	g1 = c8
	g2 = oh
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c9)))
	if oi&1073741823 != 0 {
		goto e
	}
	if uint32(g0) < uint32(gZ) {
		goto g2
	}
	ok = g2
	ol = oi
g3:
	if ol&1073741824 != 0 {
		goto g4
	}
	on = g1
g5:
	g3 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = g3
	if g3 != aU {
		g0 = g3
		c9 = c9 + 4
		g1 = on
		g2 = ok
		goto g1
	}
	goto e
g2:
	oj = g2 + 1
	*(*uint16)(unsafe.Add(a, uint32(s)+42)) = uint16(oj)
	xA = *(*int32)(unsafe.Add(a, uint32(c9)))
	ok = oj
	ol = xA
	goto g3
g4:
	om = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = om
	on = om
	goto g5
gZ:
	oq = g5 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = oq
	or = oq
	goto g0
dA:
	g7 = aa
	da = bt + aa<<2
	db = c8
	dc = oh
	dd = os
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = *(*int32)(unsafe.Add(a, uint32(da)))
	if ot&1073741823 != 0 {
		goto e
	}
	if uint32(g7) < uint32(gZ) {
		goto g7
	}
	if ot&1073741824 == 0 {
		oy = dc
		goto aV
	}
	ow = dc
g8:
	ox = db + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = ox
	g8 = ox
	g9 = ow
	ha = dd
aW:
	hb = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = hb
	if hb != aU {
		g7 = hb
		da = da + 4
		db = g8
		dc = g9
		dd = ha
		goto g6
	}
	goto e
aV:
	oz = dd + 1
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = oz
	g8 = db
	g9 = oy
	ha = oz
	goto aW
g7:
	de = dc + 1
	*(*uint16)(unsafe.Add(a, uint32(s)+42)) = uint16(de)
	ou = *(*int32)(unsafe.Add(a, uint32(da)))
	if ou&1073741824 != 0 {
		ow = de
		goto g8
	}
	ov = 0
	if base.B2i32(bs&8 == ov)|base.B2i32(ou&1073741823 == ov) != 0 {
		g8 = db
		g9 = de
		ha = dd
		goto aW
	}
	oy = de
	goto aV
dC:
	oB = df + 1
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = oB
	he = oB
	hf = dg
	goto au
dE:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if xE&8 != 0 {
		goto g9
	}
	oD = 1
ha:
	hi = oD
	goto aw
g9:
	oD = 3
	goto ha
dF:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if xI&32 != 0 {
		goto hb
	}
	oE = 4
hc:
	hi = oE
	goto aw
hb:
	oE = 6
	goto hc
dG:
	oF = 7
	goto dH
dI:
	bu = aV
	hk = ax & 1
	goto ax
dJ:
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	xO = xN + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(xO)
	xP = *(*int32)(unsafe.Add(a, uint32(oG)))
	hl = xP
	goto dK
dL:
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = xQ + 1
	aW = bu
	goto J
dM:
	oK = ab
	hn = bw + ab<<2
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xS = *(*int32)(unsafe.Add(a, uint32(hn)))
	if xS&1073741823 != 0 {
		goto f
	}
	ho = oK + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ho
	if ho != aX {
		oK = ho
		hn = hn + 4
		goto hd
	}
	goto f
dN:
	if oL != 0 {
		goto he
	}
	oT = ab
	hu = bw + ab<<2
	hv = dh
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = *(*int32)(unsafe.Add(a, uint32(hu)))
	if oU&1073741823 != 0 {
		goto f
	}
	if oU&1073741824 != 0 {
		goto hg
	}
	oW = hv
hh:
	hw = oT + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = hw
	if hw != aX {
		oT = hw
		hu = hu + 4
		hv = oW
		goto hf
	}
	goto f
he:
	hq = ab
	di = bw + ab<<2
	hr = dh
	hs = oM
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = *(*int32)(unsafe.Add(a, uint32(di)))
	if oN&1073741823 != 0 {
		goto f
	}
	if uint32(hq) < uint32(hp) {
		goto hj
	}
	oP = hs
	oQ = oN
hk:
	if oQ&1073741824 != 0 {
		goto hl
	}
	oS = hr
hm:
	ht = hq + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ht
	if ht != aX {
		hq = ht
		di = di + 4
		hr = oS
		hs = oP
		goto hi
	}
	goto f
hj:
	oO = hs + 1
	*(*uint16)(unsafe.Add(a, uint32(t)+42)) = uint16(oO)
	xT = *(*int32)(unsafe.Add(a, uint32(di)))
	oP = oO
	oQ = xT
	goto hk
hl:
	oR = hr + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = oR
	oS = oR
	goto hm
hg:
	oV = hv + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = oV
	oW = oV
	goto hh
dO:
	hx = ab
	dj = bw + ab<<2
	dk = dh
	dl = oM
	dm = oX
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dj)))
	if oY&1073741823 != 0 {
		goto f
	}
	if uint32(hx) < uint32(hp) {
		goto ho
	}
	if oY&1073741824 == 0 {
		o3 = dl
		goto aX
	}
	o1 = dl
hp:
	o2 = dk + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = o2
	hy = o2
	hz = o1
	hA = dm
aY:
	hB = hx + 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = hB
	if hB != aX {
		hx = hB
		dj = dj + 4
		dk = hy
		dl = hz
		dm = hA
		goto hn
	}
	goto f
aX:
	o4 = dm + 1
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = o4
	hy = dk
	hz = o3
	hA = o4
	goto aY
ho:
	dn = dl + 1
	*(*uint16)(unsafe.Add(a, uint32(t)+42)) = uint16(dn)
	oZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if oZ&1073741824 != 0 {
		o1 = dn
		goto hp
	}
	o0 = 0
	if base.B2i32(bv&8 == o0)|base.B2i32(oZ&1073741823 == o0) != 0 {
		hy = dk
		hz = dn
		hA = dm
		goto aY
	}
	o3 = dn
	goto aX
dQ:
	o6 = do + 1
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = o6
	hE = o6
	hF = dp
	goto ay
dR:
	xW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	xX = 1
	*(*uint8)(unsafe.Add(a, uint32(xW)+74)) = uint8(xX)
	J = 0
	d = D
	k = y
	goto b
dS:
	m.StepsLeft = b - 1
	xZ = Fn11124(m, hJ, 1, 128)
	a = m.M
	b = m.StepsLeft
	if xZ != 0 {
		x0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
		o9 = x0 + 1
		goto dT
	}
	J = 0
	d = D
	k = y
	goto b
dU:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = hK
	goto dV
dX:
	x5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x6 = 1
	*(*uint8)(unsafe.Add(a, uint32(x5)+74)) = uint8(x6)
	J = 0
	d = D
	k = y
	goto b
dY:
	m.StepsLeft = b - 1
	x8 = Fn11124(m, hJ, 4, 128)
	a = m.M
	b = m.StepsLeft
	if x8 != 0 {
		x9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
		pb = x9 + 4
		goto dZ
	}
	J = 0
	d = D
	k = y
	goto b
d0:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = pc
	goto d1
d2:
	yf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yg = 1
	*(*uint8)(unsafe.Add(a, uint32(yf)+74)) = uint8(yg)
	J = 0
	d = D
	k = y
	goto b
d3:
	m.StepsLeft = b - 1
	yi = Fn11124(m, hJ, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yi != 0 {
		yj = *(*int32)(unsafe.Add(a, uint32(g)+20))
		pg = yj + 1
		goto d4
	}
	J = 0
	d = D
	k = y
	goto b
aZ:
	rc = 1
	zE = rb + rc
	*(*uint16)(unsafe.Add(a, uint32(p)+50)) = uint16(zE)
	J = rc
	d = D
	k = y
	goto b
a0:
	rb = 1
	goto aZ
d7:
	zC = m.G0
	d1 = zC - 16
	m.G0 = d1
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = pl
	*(*int32)(unsafe.Add(a, uint32(d1))) = hQ
	m.StepsLeft = b - 1
	zD = Fn10873(m, 8584077, d1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = zD
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	goto az
d5:
	hO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hO == 0 {
		goto a1
	}
	pj = *(*int32)(unsafe.Add(a, uint32(hO)+420))
	if pj == 0 {
		goto a1
	}
	hP = hO
	pk = pj
	goto d6
d8:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	goto az
hq:
	zl = m.G0
	dY = zl - 16
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = pr
	*(*int32)(unsafe.Add(a, uint32(dY))) = hS
	m.StepsLeft = b - 1
	zm = Fn10873(m, 8584077, dY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = zm
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aY
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(aY)
	hX = 16
	az = E + hX
	hY = m.G0
	i = hY + -64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = 8589934592
	*(*uint16)(unsafe.Add(a, uint32(i)+50)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = am + hX
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aZ
	yC = int32(*(*uint16)(unsafe.Add(a, uint32(am)+14)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = yC
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(am)+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = yD
	if hN&8 != ay {
		goto hr
	}
	hZ = hX
hs:
	if hZ&8 != 0 {
		goto ht
	}
	pv = 7
hu:
	yE = pv | hZ
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(yE)
	u = hY + -56
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+40)))
	if bz&16 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if ac == a0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if bz&7 == 0 {
		goto hv
	}
	px = bz & 1
	dv = *(*int32)(unsafe.Add(a, uint32(u)+48))
	py = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bz&2 == 0 {
		goto hw
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if px != 0 {
		goto hx
	}
	ig = ac
	ih = bA + ac<<2
	dC = dv
	dD = pJ
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ih)))
	if pR&1073741823 != 0 {
		goto k
	}
	if pR&1073741824 != 0 {
		goto hz
	}
	if uint32(ig) < uint32(h2) {
		ii = dC
		ij = dD
		goto a2
	}
	pT = dD + 1
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = pT
	ii = dC
	ij = pT
a2:
	ik = ig + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = ik
	if ik != a0 {
		ig = ik
		ih = ih + 4
		dC = ii
		dD = ij
		goto hy
	}
k:
	pU = *(*int32)(unsafe.Add(a, uint32(i)+44))
	yH = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if pU != yH {
		goto hA
	}
hB:
	yQ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	if yR&2 != 0 {
		goto hC
	}
	qn = 16777216
hD:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if qo != 2 {
		goto hE
	}
hF:
	if hN&8 != ay {
		goto hG
	}
hH:
	if base.B2i32(yp&114688 != ay) == 0 {
		goto a3
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if yV != 0 {
		goto a3
	}
	yW = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(yW)
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
a3:
	m.G0 = i - -64
	qp = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+13)) = uint16(qp)
	yX = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(yX)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = yq
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(qp)
	dO = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(c+72))) = dO
	if 268435456 <= uint32(dO) {
		goto hI
	}
	qq = E + 8
	aA = l + 152
	yZ = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if dO == yZ {
		goto hJ
	}
	qy = dO
hK:
	iH = qy + 1
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = iH
	if iH != 0 {
		goto hL
	}
	qS = 0
	zg = m.G0
	dV = zg - 16
	m.G0 = dV
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = qS
	*(*int32)(unsafe.Add(a, uint32(dV))) = qS
	m.StepsLeft = b - 1
	zh = Fn10873(m, 8584077, dV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = zh
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	po = *(*int32)(unsafe.Add(a, uint32(by)))
	if po == 0 {
		am = by
		goto R
	}
	hR = by + 16
	pp = po
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = *(*int32)(unsafe.Add(a, uint32(hR)))
	if pq&805306368 == 268435456 {
		goto hN
	}
hO:
	pt = pp - 1
	if pt != 0 {
		hR = hR + 4
		pp = pt
		goto hM
	}
	am = by
	goto R
hN:
	hS = pq & 268435455
	pr = *(*int32)(unsafe.Add(a, uint32(l)+276))
	if uint32(pr) <= uint32(hS) {
		goto hq
	}
	yv = *(*int32)(unsafe.Add(a, uint32(l)+272))
	ps = *(*int32)(unsafe.Add(a, uint32(yv+hS<<2)))
	yw = *(*int32)(unsafe.Add(a, uint32(ps)+8))
	*(*int32)(unsafe.Add(a, uint32(ps)+8)) = yw | 6
	goto hO
aB:
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = tQ
	*(*int64)(unsafe.Add(a, uint32(du))) = tQ
	am = du
	goto R
ea:
	m.StepsLeft = b - 1
	yy = Fn2612(m, pu, 16)
	a = m.M
	b = m.StepsLeft
	hW = yy
	goto eb
hr:
	hZ = 24
	goto hs
ht:
	pv = 6
	goto hu
hv:
	pw = ac
	h0 = bA + ac<<2
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yF = *(*int32)(unsafe.Add(a, uint32(h0)))
	if yF&1073741823 != 0 {
		goto k
	}
	h1 = pw + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = h1
	if h1 != a0 {
		pw = h1
		h0 = h0 + 4
		goto hP
	}
	goto k
hw:
	if px != 0 {
		goto hQ
	}
	pF = ac
	h7 = bA + ac<<2
	h8 = dv
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = *(*int32)(unsafe.Add(a, uint32(h7)))
	if pG&1073741823 != 0 {
		goto k
	}
	if pG&1073741824 != 0 {
		goto hS
	}
	pI = h8
hT:
	h9 = pF + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = h9
	if h9 != a0 {
		pF = h9
		h7 = h7 + 4
		h8 = pI
		goto hR
	}
	goto k
hQ:
	h3 = ac
	dw = bA + ac<<2
	h4 = dv
	h5 = py
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dw)))
	if pz&1073741823 != 0 {
		goto k
	}
	if uint32(h3) < uint32(h2) {
		goto hV
	}
	pB = h5
	pC = pz
hW:
	if pC&1073741824 != 0 {
		goto hX
	}
	pE = h4
hY:
	h6 = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = h6
	if h6 != a0 {
		h3 = h6
		dw = dw + 4
		h4 = pE
		h5 = pB
		goto hU
	}
	goto k
hV:
	pA = h5 + 1
	*(*uint16)(unsafe.Add(a, uint32(u)+42)) = uint16(pA)
	yG = *(*int32)(unsafe.Add(a, uint32(dw)))
	pB = pA
	pC = yG
	goto hW
hX:
	pD = h4 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = pD
	pE = pD
	goto hY
hS:
	pH = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = pH
	pI = pH
	goto hT
hx:
	ia = ac
	dx = bA + ac<<2
	dy = dv
	dz = py
	dA = pJ
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if pK&1073741823 != 0 {
		goto k
	}
	if uint32(ia) < uint32(h2) {
		goto h0
	}
	if pK&1073741824 == 0 {
		pP = dz
		goto a4
	}
	pN = dz
h1:
	pO = dy + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = pO
	ib = pO
	ic = pN
	id = dA
a5:
	ie = ia + 1
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = ie
	if ie != a0 {
		ia = ie
		dx = dx + 4
		dy = ib
		dz = ic
		dA = id
		goto hZ
	}
	goto k
a4:
	pQ = dA + 1
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = pQ
	ib = dy
	ic = pP
	id = pQ
	goto a5
h0:
	dB = dz + 1
	*(*uint16)(unsafe.Add(a, uint32(u)+42)) = uint16(dB)
	pL = *(*int32)(unsafe.Add(a, uint32(dx)))
	if pL&1073741824 != 0 {
		pN = dB
		goto h1
	}
	pM = 0
	if base.B2i32(bz&8 == pM)|base.B2i32(pL&1073741823 == pM) != 0 {
		ib = dy
		ic = dB
		id = dA
		goto a5
	}
	pP = dB
	goto a4
hz:
	pS = dC + 1
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = pS
	ii = pS
	ij = dD
	goto a2
hA:
	bB = pU
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	if dE&7 == 0 {
		goto S
	}
	pV = 0
	pW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(dE&1 == pV)|base.B2i32(uint32(pW) <= uint32(bB)) == pV {
		goto h3
	}
h4:
	yK = *(*int32)(unsafe.Add(a, uint32(i)+60))
	pX = *(*int32)(unsafe.Add(a, uint32(yK+bB<<2)))
	if pX&1073741824 != 0 {
		goto h5
	}
	il = 0
	if base.B2i32(dE&2 == il)|(base.B2i32(dE&8 == il)|base.B2i32(pX&1073741823 == il))&base.B2i32(uint32(bB) < uint32(pW)) != 0 {
		goto S
	}
	yM = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = yM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bB + 1
	v = hY + -56
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if bC&16 == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if ad == a1 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if bC&7 == 0 {
		goto h6
	}
	pZ = bC & 1
	dF = *(*int32)(unsafe.Add(a, uint32(v)+48))
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	io = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bC&2 == 0 {
		goto h7
	}
	qb = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if pZ != 0 {
		goto h8
	}
	iB = ad
	iC = bD + ad<<2
	dM = dF
	dN = qb
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = *(*int32)(unsafe.Add(a, uint32(iC)))
	if qj&1073741823 != 0 {
		goto l
	}
	if qj&1073741824 != 0 {
		goto ia
	}
	if uint32(iB) < uint32(io) {
		iD = dM
		iE = dN
		goto a6
	}
	ql = dN + 1
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = ql
	iD = dM
	iE = ql
a6:
	iF = iB + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = iF
	if iF != a1 {
		iB = iF
		iC = iC + 4
		dM = iD
		dN = iE
		goto h9
	}
l:
	qm = *(*int32)(unsafe.Add(a, uint32(i)+44))
	yP = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if qm != yP {
		bB = qm
		goto h2
	}
	goto hB
h3:
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	yJ = yI + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+50)) = uint16(yJ)
	goto h4
h5:
	yL = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = yL + 1
	goto S
h6:
	pY = ad
	im = bD + ad<<2
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yN = *(*int32)(unsafe.Add(a, uint32(im)))
	if yN&1073741823 != 0 {
		goto l
	}
	in = pY + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = in
	if in != a1 {
		pY = in
		im = im + 4
		goto ib
	}
	goto l
h7:
	if pZ != 0 {
		goto ic
	}
	p7 = ad
	it = bD + ad<<2
	iu = dF
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(it)))
	if p8&1073741823 != 0 {
		goto l
	}
	if p8&1073741824 != 0 {
		goto ie
	}
	qa = iu
ig:
	iv = p7 + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = iv
	if iv != a1 {
		p7 = iv
		it = it + 4
		iu = qa
		goto id
	}
	goto l
ic:
	ip = ad
	dG = bD + ad<<2
	iq = dF
	ir = p0
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if p1&1073741823 != 0 {
		goto l
	}
	if uint32(ip) < uint32(io) {
		goto ii
	}
	p3 = ir
	p4 = p1
ij:
	if p4&1073741824 != 0 {
		goto ik
	}
	p6 = iq
il:
	is = ip + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = is
	if is != a1 {
		ip = is
		dG = dG + 4
		iq = p6
		ir = p3
		goto ih
	}
	goto l
ii:
	p2 = ir + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+42)) = uint16(p2)
	yO = *(*int32)(unsafe.Add(a, uint32(dG)))
	p3 = p2
	p4 = yO
	goto ij
ik:
	p5 = iq + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = p5
	p6 = p5
	goto il
ie:
	p9 = iu + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = p9
	qa = p9
	goto ig
h8:
	iw = ad
	dH = bD + ad<<2
	dI = dF
	dJ = p0
	dK = qb
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if qc&1073741823 != 0 {
		goto l
	}
	if uint32(iw) < uint32(io) {
		goto in
	}
	if qc&1073741824 == 0 {
		qh = dJ
		goto a7
	}
	qf = dJ
io:
	qg = dI + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = qg
	ix = qg
	iy = qf
	iz = dK
a8:
	iA = iw + 1
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = iA
	if iA != a1 {
		iw = iA
		dH = dH + 4
		dI = ix
		dJ = iy
		dK = iz
		goto im
	}
	goto l
a7:
	qi = dK + 1
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = qi
	ix = dI
	iy = qh
	iz = qi
	goto a8
in:
	dL = dJ + 1
	*(*uint16)(unsafe.Add(a, uint32(v)+42)) = uint16(dL)
	qd = *(*int32)(unsafe.Add(a, uint32(dH)))
	if qd&1073741824 != 0 {
		qf = dL
		goto io
	}
	qe = 0
	if base.B2i32(bC&8 == qe)|base.B2i32(qd&1073741823 == qe) != 0 {
		ix = dI
		iy = dL
		iz = dK
		goto a8
	}
	qh = dL
	goto a7
ia:
	qk = dM + 1
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = qk
	iD = qk
	iE = dN
	goto a6
hC:
	qn = yQ
	goto hD
hE:
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if yS != 0 {
		goto m
	}
	yT = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(yT)
	*(*int32)(unsafe.Add(a, uint32(az))) = qo
	goto hF
hG:
	yU = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = yU | 1
	goto hH
D:
	qU = dX
	goto ec
hI:
	yY = 1
	*(*uint8)(unsafe.Add(a, uint32(ds)+74)) = uint8(yY)
	dX = 0
	goto D
ip:
	qT = 0
	zj = m.G0
	dW = zj - 16
	m.G0 = dW
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = qT
	*(*int32)(unsafe.Add(a, uint32(dW))) = qT
	m.StepsLeft = b - 1
	zk = Fn10873(m, 8584077, dW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = zk
	base.Wasm_trap_unreachable()
	for {
	}
iq:
	zi = 1
	*(*uint8)(unsafe.Add(a, uint32(ds)+73)) = uint8(zi)
	dX = 0
	goto D
hJ:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == l+164 {
		dQ = 3
		goto a9
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if dP == 0 {
		dQ = 1
		goto a9
	}
	if 53687091 < uint32(dP) {
		goto ir
	}
	iG = 1
	qr = dP * 40
	dQ = dP<<(uint(iG)%32) | base.B2i32(19 < uint32(iG<<(uint(0-base.I32_clz(qr-iG))%32)-qr))
a9:
	m.StepsLeft = b - 1
	bE = Fn1061(m, dQ*20)
	a = m.M
	b = m.StepsLeft
	if l+164 == aB {
		goto is
	}
	if bE == 0 {
		goto it
	}
	qv = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if qv != 0 {
		goto iu
	}
iv:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
ba:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE
	dR = 1
T:
	if dR == 0 {
		goto iq
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(l)+156))
	qy = y2
	goto hK
ir:
	dR = 0
	goto T
is:
	if bE == 0 {
		goto iw
	}
	qs = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if qs == 0 {
		goto ba
	}
	bF = bE
	bG = aB
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = y0
	CT = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = CU
	qt = 20
	qu = bG + qt
	if uint32(qu) < uint32(aB+qs*20) {
		bF = bF + qt
		bG = qu
		goto ix
	}
	goto ba
iw:
	dR = 0
	goto T
it:
	dR = 0
	goto T
iu:
	bH = aB
	bI = bE
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = y1
	CV = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = CW
	qw = 20
	qx = bH + qw
	if uint32(qx) < uint32(aB+qv*20) {
		bH = qx
		bI = bI + qw
		goto iy
	}
	goto iv
hL:
	y3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	qz = 20
	aC = y3 + iH*qz
	eC = *(*int64)(unsafe.Add(a, uint32(az)))
	y4 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	tR = *(*int64)(unsafe.Add(a, uint32(c+16)))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+30))))
	kk = *(*int64)(unsafe.Add(a, uint32(qq)))
	y6 = base.B2i32(kk&1095216660480 == 0)
	if y6 == 0 {
		goto iz
	}
iA:
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(E+31))))
	qA = 0
	*(*uint16)(unsafe.Add(a, uint32(aC-2))) = uint16(qA)
	*(*uint8)(unsafe.Add(a, uint32(aC-4))) = uint8(y5)
	*(*int32)(unsafe.Add(a, uint32(aC-16))) = y4
	if kk&1095216660480 == 0 {
		goto iB
	}
	qB = base.I32_wrap_i64(kk)
iC:
	*(*int32)(unsafe.Add(a, uint32(aC-8))) = qB
	y9 = base.B2i32(eC&1095216660480 == 0)
	if eC&1095216660480 == 0 {
		goto iD
	}
	qC = base.I32_wrap_i64(eC)
iE:
	*(*int32)(unsafe.Add(a, uint32(aC-12))) = qC
	qD = base.I32_wrap_i64(int64(uint64(tR)>>32)) & 255
	if qD != 0 {
		goto iF
	}
	qE = 0
iG:
	*(*int32)(unsafe.Add(a, uint32(aC-qz))) = qE
	qF = 2
	qG = 0
	if eC&1095216660480 == 0 {
		goto iH
	}
	qH = qF
iI:
	za = y8<<(uint(qF)%32) | base.B2i32(qD != qG) | qH
	*(*uint8)(unsafe.Add(a, uint32(aC-3))) = uint8(za)
	qI = *(*int32)(unsafe.Add(a, uint32(l)+188))
	zb = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if qI == zb {
		goto iJ
	}
	qO = qI
iK:
	ze = *(*int32)(unsafe.Add(a, uint32(l)+184))
	*(*int32)(unsafe.Add(a, uint32(ze+qO<<2))) = am
	zf = *(*int32)(unsafe.Add(a, uint32(l)+188))
	qP = 1
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = zf + qP
	dX = qP
	goto D
iz:
	y7 = 0
	*(*uint8)(unsafe.Add(a, uint32(qq)+4)) = uint8(y7)
	goto iA
iB:
	qB = qA
	goto iC
iD:
	qC = 0
	goto iE
iF:
	qE = base.I32_wrap_i64(tR)
	goto iG
iH:
	qH = qG
	goto iI
iL:
	qQ = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if qQ == 0 {
		goto ip
	}
	qR = 1
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = qQ - qR
	*(*uint8)(unsafe.Add(a, uint32(ds)+73)) = uint8(qR)
	dX = 0
	goto D
iJ:
	aD = l + 184
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dS == l+196 {
		bJ = 2
		goto bb
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if dT == 0 {
		bJ = 1
		goto bb
	}
	if 268435455 < uint32(dT) {
		goto iM
	}
	iI = 1
	qJ = 3
	qK = dT << (uint(qJ) % 32)
	bJ = dT<<(uint(iI)%32) | base.B2i32(uint32(qJ) < uint32(iI<<(uint(0-base.I32_clz(qK-iI))%32)-qK))
bb:
	qL = bJ << 2
	if l+196 == dS {
		goto iN
	}
	m.StepsLeft = b - 1
	qN = Fn1064(m, dS, qL)
	a = m.M
	b = m.StepsLeft
	if qN == 0 {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD))) = qN
iP:
	dU = 1
U:
	if dU == 0 {
		goto iL
	}
	zd = *(*int32)(unsafe.Add(a, uint32(l)+188))
	qO = zd
	goto iK
iM:
	dU = 0
	goto U
iN:
	m.StepsLeft = b - 1
	iJ = Fn1061(m, qL)
	a = m.M
	b = m.StepsLeft
	if iJ == 0 {
		goto iQ
	}
	zc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	qM = zc << 2
	if qM != 0 {
		goto iR
	}
iS:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ
	goto iP
iQ:
	dU = 0
	goto U
iR:
	base.MemoryCopy(m, iJ, dS, qM)
	goto iS
iO:
	dU = 0
	goto U
bc:
	if q3 == 0 {
		J = ay
		d = D
		k = y
		goto b
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q4 != 0 {
		goto iT
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d0 == 0 {
		iM = g
		goto bd
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(d0)+420))
	if q5 == 0 {
		iM = d0
		goto bd
	}
	q6 = d0
	q7 = q5
iU:
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(q7)+50)))
	q9 = q6
	iO = zx
iV:
	if uint32(iO) < 65535 {
		rb = iO
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8471142
	ra = 0
	m.StepsLeft = b - 1
	Fn2962(m, q9, ra, 136, c)
	a = m.M
	b = m.StepsLeft
	J = ra
	d = D
	k = y
	goto b
iW:
	q2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, q2, q2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	zo = *(*int32)(unsafe.Add(a, uint32(qV)+152))
	qX = zo + dZ*20
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+16)))
	if uint32(qY) <= 13 {
		goto iX
	}
iY:
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+17)))
	q0 = int32(uint32(zp&2) >> 1)
iZ:
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(q0)
	iK = *(*int32)(unsafe.Add(a, uint32(g)+320))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = iK
	zq = *(*int32)(unsafe.Add(a, uint32(g)+324))
	if zq == iK {
		goto i0
	}
	q1 = iK
i1:
	iL = q1 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = iL
	if iL == 0 {
		goto iW
	}
	zt = *(*int32)(unsafe.Add(a, uint32(g)+316))
	*(*int32)(unsafe.Add(a, uint32(zt+iL<<2-4))) = dZ | 1610612736
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+364)))
	if zu == 0 {
		goto i2
	}
i3:
	q3 = 1
	goto bc
iX:
	qZ = 1
	if qZ<<(uint(qY)%32)&12800 != 0 {
		q0 = qZ
		goto iZ
	}
	goto iY
i0:
	m.StepsLeft = b - 1
	zr = Fn1084(m, g+312, 1)
	a = m.M
	b = m.StepsLeft
	if zr != 0 {
		zs = *(*int32)(unsafe.Add(a, uint32(g)+320))
		q1 = zs
		goto i1
	}
	q3 = 0
	goto bc
i2:
	zv = *(*int32)(unsafe.Add(a, uint32(p)+56))
	zw = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+364)) = uint8(zw)
	*(*int32)(unsafe.Add(a, uint32(g)+360)) = zv
	goto i3
bd:
	q8 = *(*int32)(unsafe.Add(a, uint32(iM)+400))
	iN = *(*int32)(unsafe.Add(a, uint32(q8)+460))
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+52)))
	switch zy {
	case 0:
		goto i4
	case 1:
		goto i5
	case 2:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	q6 = g
	q7 = q4
	goto iU
V:
	zB = *(*int32)(unsafe.Add(a, uint32(q8)+388))
	q9 = iM
	iO = zB
	goto iV
i5:
	zA = *(*int32)(unsafe.Add(a, uint32(iN)+48))
	if zA == -1 {
		goto a0
	}
	goto V
i4:
	zz = *(*int32)(unsafe.Add(a, uint32(iN)+40))
	if zz != 0 {
		goto V
	}
	goto a0
ef:
	iQ = 24
	goto eg
eh:
	rg = 6
	goto ei
ej:
	rh = ae
	iR = bM + ae<<2
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if zJ&1073741823 != 0 {
		goto g
	}
	iS = rh + 1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = iS
	if iS != a3 {
		rh = iS
		iR = iR + 4
		goto i6
	}
	goto g
ek:
	if ri != 0 {
		goto i7
	}
	rq = ae
	iY = bM + ae<<2
	iZ = d2
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = *(*int32)(unsafe.Add(a, uint32(iY)))
	if rr&1073741823 != 0 {
		goto g
	}
	if rr&1073741824 != 0 {
		goto i9
	}
	rt = iZ
ja:
	i0 = rq + 1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = i0
	if i0 != a3 {
		rq = i0
		iY = iY + 4
		iZ = rt
		goto i8
	}
	goto g
i7:
	iU = ae
	d3 = bM + ae<<2
	iV = d2
	iW = rj
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = *(*int32)(unsafe.Add(a, uint32(d3)))
	if rk&1073741823 != 0 {
		goto g
	}
	if uint32(iU) < uint32(iT) {
		goto jc
	}
	rm = iW
	rn = rk
jd:
	if rn&1073741824 != 0 {
		goto je
	}
	rp = iV
jf:
	iX = iU + 1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = iX
	if iX != a3 {
		iU = iX
		d3 = d3 + 4
		iV = rp
		iW = rm
		goto jb
	}
	goto g
jc:
	rl = iW + 1
	*(*uint16)(unsafe.Add(a, uint32(w)+42)) = uint16(rl)
	zK = *(*int32)(unsafe.Add(a, uint32(d3)))
	rm = rl
	rn = zK
	goto jd
je:
	ro = iV + 1
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = ro
	rp = ro
	goto jf
i9:
	rs = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = rs
	rt = rs
	goto ja
el:
	i1 = ae
	d4 = bM + ae<<2
	d5 = d2
	d6 = rj
	d7 = ru
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if rv&1073741823 != 0 {
		goto g
	}
	if uint32(i1) < uint32(iT) {
		goto jh
	}
	if rv&1073741824 == 0 {
		rA = d6
		goto be
	}
	ry = d6
ji:
	rz = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = rz
	i2 = rz
	i3 = ry
	i4 = d7
bf:
	i5 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = i5
	if i5 != a3 {
		i1 = i5
		d4 = d4 + 4
		d5 = i2
		d6 = i3
		d7 = i4
		goto jg
	}
	goto g
be:
	rB = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = rB
	i2 = d5
	i3 = rA
	i4 = rB
	goto bf
jh:
	d8 = d6 + 1
	*(*uint16)(unsafe.Add(a, uint32(w)+42)) = uint16(d8)
	rw = *(*int32)(unsafe.Add(a, uint32(d4)))
	if rw&1073741824 != 0 {
		ry = d8
		goto ji
	}
	rx = 0
	if base.B2i32(bL&8 == rx)|base.B2i32(rw&1073741823 == rx) != 0 {
		i2 = d5
		i3 = d8
		i4 = d7
		goto bf
	}
	rA = d8
	goto be
en:
	rD = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = rD
	i8 = rD
	i9 = ea
	goto aC
ep:
	as = d + 8
	rH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(rH)+420))
	a4 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+392)))
	if zO != 0 {
		goto jj
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if rW == 0 {
		goto r
	}
	ec = a4 + 8
	rX = rW << 4
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zS = *(*int32)(unsafe.Add(a, uint32(ec)))
	if zS == K {
		r2 = ec
		jh = 0
		goto bg
	}
	rY = 16
	rZ = rX - rY
	if rZ != 0 {
		ec = ec + rY
		rX = rZ
		goto jk
	}
r:
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+24)))
	r5 = 0
	if base.B2i32(zU == r5)|base.B2i32(K == 536871015) == r5 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
bh:
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if zW != 0 {
		goto jm
	}
	m.StepsLeft = b - 1
	Fn3088(m, d+96, bO, rH, K)
	a = m.M
	b = m.StepsLeft
jn:
	if bN != 0 {
		goto bi
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ji = *(*int32)(unsafe.Add(a, uint32(af)+20))
	r6 = ji + 1
	if r6 < 0 {
		goto jo
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if ji == zZ {
		goto jp
	}
	r7 = r6
jq:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = r7
	z2 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	z3 = 177
	*(*uint8)(unsafe.Add(a, uint32(z2+ji))) = uint8(z3)
	z4 = *(*int32)(unsafe.Add(a, uint32(af)+184))
	jj = z4 + 1
	*(*int32)(unsafe.Add(a, uint32(af)+184)) = jj
	z5 = *(*int32)(unsafe.Add(a, uint32(af)+180))
	if uint32(jj) <= uint32(z5) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(af)+180)) = jj
bi:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	r8 = ed + 6
	if r8 < 0 {
		goto jr
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	z8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	z9 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if uint32(z9-ed) <= 5 {
		goto js
	}
	sa = r8
jt:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = sa
	Ac = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	Ad = 180
	*(*uint8)(unsafe.Add(a, uint32(Ac+ed))) = uint8(Ad)
	sb = *(*int32)(unsafe.Add(a, uint32(ag)+184))
	Ae = *(*int32)(unsafe.Add(a, uint32(ag)+180))
	if uint32(Ae) < uint32(sb) {
		goto ju
	}
jv:
	Af = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	jk = Af + ed
	*(*uint16)(unsafe.Add(a, uint32(jk)+3)) = uint16(r9)
	*(*uint16)(unsafe.Add(a, uint32(jk)+1)) = uint16(z8)
	Ag = int32(uint32(r9) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(jk+5))) = uint8(Ag)
	bS = 1
	goto K
bg:
	r3 = 0
	*(*uint16)(unsafe.Add(a, uint32(as)+9)) = uint16(r3)
	zT = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+8)) = uint8(zT)
	*(*uint8)(unsafe.Add(a, uint32(as)+11)) = uint8(r3)
	if jh != 0 {
		goto jw
	}
	r4 = r2
jx:
	CX = *(*int64)(unsafe.Add(a, uint32(r4)+8))
	*(*int64)(unsafe.Add(a, uint32(as))) = CX
	goto bh
bj:
	if uint32(r0) < 2 {
		goto r
	}
	r2 = 0
	jh = r1
	goto bg
jj:
	zP = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if zP == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	rI = -2
	rJ = K * -1640531527
	if uint32(rJ) <= 1 {
		goto jy
	}
	eb = rJ & rI
jz:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	jc = int32(uint32(eb) >> (uint(rK) % 32))
	jd = *(*int32)(unsafe.Add(a, uint32(bP+jc<<2)))
	if jd == 0 {
		goto r
	}
	rL = 32 - rK
	if bP != 0 {
		goto jA
	}
	rM = 0
jB:
	rN = bP + rM<<2
	if eb == jd&-2 {
		goto jC
	}
jD:
	rP = -1
	rQ = int32(int64(rP<<(uint(rL)%32)) ^ int64(rP))
	rR = rQ & (jc + 1)
	rS = *(*int32)(unsafe.Add(a, uint32(bP+rR<<2)))
	if rS == 0 {
		goto r
	}
	je = 2
	jf = rR
	jg = rS
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eb == jg&-2 {
		goto jF
	}
jG:
	rU = (je + jf) & rQ
	rV = *(*int32)(unsafe.Add(a, uint32(bP+rU<<2)))
	if rV != 0 {
		je = je + 1
		jf = rU
		jg = rV
		goto jE
	}
	goto r
jy:
	eb = rI
	goto jz
jA:
	rM = int32(1) << (uint(rL) % 32)
	goto jB
jC:
	rO = rN + jc<<4
	zQ = *(*int32)(unsafe.Add(a, uint32(rO)))
	if K == zQ {
		r0 = jd
		r1 = rO
		goto bj
	}
	goto jD
jF:
	rT = rN + jf<<4
	zR = *(*int32)(unsafe.Add(a, uint32(rT)))
	if K == zR {
		r0 = jg
		r1 = rT
		goto bj
	}
	goto jG
jw:
	r4 = jh
	goto jx
jl:
	zV = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = zV
	CY = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	*(*int64)(unsafe.Add(a, uint32(as))) = CY
	goto bh
jm:
	CZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = CZ
	goto jn
jo:
	zX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	zY = 1
	*(*uint8)(unsafe.Add(a, uint32(zX)+74)) = uint8(zY)
	B = d
	C = k
	goto a
jp:
	m.StepsLeft = b - 1
	z0 = Fn11124(m, af+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if z0 == 0 {
		B = d
		C = k
		goto a
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	r7 = z1 + 1
	goto jq
jr:
	z6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z7 = 1
	*(*uint8)(unsafe.Add(a, uint32(z6)+74)) = uint8(z7)
	B = d
	C = k
	goto a
js:
	m.StepsLeft = b - 1
	Aa = Fn11124(m, ag+12, 6, 128)
	a = m.M
	b = m.StepsLeft
	if Aa == 0 {
		B = d
		C = k
		goto a
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	sa = Ab + 6
	goto jt
ju:
	*(*int32)(unsafe.Add(a, uint32(ag)+180)) = sb
	goto jv
aD:
	sx = 0
	*(*uint16)(unsafe.Add(a, uint32(at)+9)) = uint16(sx)
	Am = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+8)) = uint8(Am)
	*(*uint8)(unsafe.Add(a, uint32(at)+11)) = uint8(sx)
	if js != 0 {
		goto jH
	}
	sy = sw
jI:
	C0 = *(*int64)(unsafe.Add(a, uint32(sy)+8))
	*(*int64)(unsafe.Add(a, uint32(at))) = C0
	goto aE
bk:
	if uint32(su) < 2 {
		goto p
	}
	sw = 0
	js = sv
	goto aD
eq:
	Ai = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if Ai == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	sc = -2
	sd = K * -1640531527
	if uint32(sd) <= 1 {
		goto jJ
	}
	ee = sd & sc
jK:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	jn = int32(uint32(ee) >> (uint(se) % 32))
	jo = *(*int32)(unsafe.Add(a, uint32(bR+jn<<2)))
	if jo == 0 {
		goto p
	}
	sf = 32 - se
	if bR != 0 {
		goto jL
	}
	sg = 0
jM:
	sh = bR + sg<<2
	if ee == jo&-2 {
		goto jN
	}
jO:
	sj = -1
	sk = int32(int64(sj<<(uint(sf)%32)) ^ int64(sj))
	sl = sk & (jn + 1)
	sm = *(*int32)(unsafe.Add(a, uint32(bR+sl<<2)))
	if sm == 0 {
		goto p
	}
	jp = 2
	jq = sl
	jr = sm
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ee == jr&-2 {
		goto jQ
	}
jR:
	so = (jp + jq) & sk
	sp = *(*int32)(unsafe.Add(a, uint32(bR+so<<2)))
	if sp != 0 {
		jp = jp + 1
		jq = so
		jr = sp
		goto jP
	}
	goto p
jJ:
	ee = sc
	goto jK
jL:
	sg = int32(1) << (uint(sf) % 32)
	goto jM
jN:
	si = sh + jn<<4
	Aj = *(*int32)(unsafe.Add(a, uint32(si)))
	if K == Aj {
		su = jo
		sv = si
		goto bk
	}
	goto jO
jQ:
	sn = sh + jq<<4
	Ak = *(*int32)(unsafe.Add(a, uint32(sn)))
	if K == Ak {
		su = jr
		sv = sn
		goto bk
	}
	goto jR
jH:
	sy = js
	goto jI
es:
	Ao = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = Ao
	C1 = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	*(*int64)(unsafe.Add(a, uint32(at))) = C1
	goto aE
et:
	C2 = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = C2
	goto eu
ev:
	Ar = *(*int32)(unsafe.Add(a, uint32(S)+4))
	As = 1
	*(*uint8)(unsafe.Add(a, uint32(Ar)+74)) = uint8(As)
	B = d
	C = k
	goto a
ew:
	m.StepsLeft = b - 1
	Av = Fn11124(m, S+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if Av == 0 {
		B = d
		C = k
		goto a
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(S)+20))
	sB = Aw + 3
	goto ex
ey:
	*(*int32)(unsafe.Add(a, uint32(S)+180)) = jt
	goto ez
eA:
	AD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	AE = 1
	*(*uint8)(unsafe.Add(a, uint32(AD)+74)) = uint8(AE)
	B = d
	C = k
	goto a
eB:
	m.StepsLeft = b - 1
	AG = Fn11124(m, ah+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if AG == 0 {
		B = d
		C = k
		goto a
	}
	AH = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	sD = AH + 1
	goto eC
eD:
	AM = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ei = AM
	goto L
eE:
	AN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+82)))
	AO = AN + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(AO)
	goto eF
eG:
	AQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = AQ + 1
	ei = a6
	goto L
eH:
	sH = ai
	jx = bU + ai<<2
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AS = *(*int32)(unsafe.Add(a, uint32(jx)))
	if AS&1073741823 != 0 {
		goto h
	}
	jy = sH + 1
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = jy
	if jy != a7 {
		sH = jy
		jx = jx + 4
		goto jS
	}
	goto h
eI:
	if sI != 0 {
		goto jT
	}
	sQ = ai
	jE = bU + ai<<2
	jF = ej
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sR = *(*int32)(unsafe.Add(a, uint32(jE)))
	if sR&1073741823 != 0 {
		goto h
	}
	if sR&1073741824 != 0 {
		goto jV
	}
	sT = jF
jW:
	jG = sQ + 1
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = jG
	if jG != a7 {
		sQ = jG
		jE = jE + 4
		jF = sT
		goto jU
	}
	goto h
jT:
	jA = ai
	ek = bU + ai<<2
	jB = ej
	jC = sJ
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ek)))
	if sK&1073741823 != 0 {
		goto h
	}
	if uint32(jA) < uint32(jz) {
		goto jY
	}
	sM = jC
	sN = sK
jZ:
	if sN&1073741824 != 0 {
		goto j0
	}
	sP = jB
j1:
	jD = jA + 1
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = jD
	if jD != a7 {
		jA = jD
		ek = ek + 4
		jB = sP
		jC = sM
		goto jX
	}
	goto h
jY:
	sL = jC + 1
	*(*uint16)(unsafe.Add(a, uint32(x)+42)) = uint16(sL)
	AT = *(*int32)(unsafe.Add(a, uint32(ek)))
	sM = sL
	sN = AT
	goto jZ
j0:
	sO = jB + 1
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = sO
	sP = sO
	goto j1
jV:
	sS = jF + 1
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = sS
	sT = sS
	goto jW
eJ:
	jH = ai
	el = bU + ai<<2
	em = ej
	en = sJ
	eo = sU
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sV = *(*int32)(unsafe.Add(a, uint32(el)))
	if sV&1073741823 != 0 {
		goto h
	}
	if uint32(jH) < uint32(jz) {
		goto j3
	}
	if sV&1073741824 == 0 {
		s0 = en
		goto bl
	}
	sY = en
j4:
	sZ = em + 1
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = sZ
	jI = sZ
	jJ = sY
	jK = eo
bm:
	jL = jH + 1
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = jL
	if jL != a7 {
		jH = jL
		el = el + 4
		em = jI
		en = jJ
		eo = jK
		goto j2
	}
	goto h
bl:
	s1 = eo + 1
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s1
	jI = em
	jJ = s0
	jK = s1
	goto bm
j3:
	ep = en + 1
	*(*uint16)(unsafe.Add(a, uint32(x)+42)) = uint16(ep)
	sW = *(*int32)(unsafe.Add(a, uint32(el)))
	if sW&1073741824 != 0 {
		sY = ep
		goto j4
	}
	sX = 0
	if base.B2i32(bT&8 == sX)|base.B2i32(sW&1073741823 == sX) != 0 {
		jI = em
		jJ = ep
		jK = eo
		goto bm
	}
	s0 = ep
	goto bl
eL:
	s3 = eq + 1
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = s3
	jO = s3
	jP = er
	goto aF
eM:
	AV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if jR != AV {
		rF = jR
		bN = bS
		goto eo
	}
	goto eN
eO:
	AW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	AX = 1
	*(*uint8)(unsafe.Add(a, uint32(AW)+74)) = uint8(AX)
	B = d
	C = k
	goto a
eP:
	m.StepsLeft = b - 1
	AZ = Fn11124(m, aj+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if AZ == 0 {
		B = d
		C = k
		goto a
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	s6 = A0 + 1
	goto eQ
eR:
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(es)+380)))
	if A7 != 0 {
		goto m
	}
	A8 = 1
	*(*uint8)(unsafe.Add(a, uint32(es)+380)) = uint8(A8)
	A9 = *(*int32)(unsafe.Add(a, uint32(es)+20))
	*(*int32)(unsafe.Add(a, uint32(es)+376)) = A9
	goto eS
eT:
	jU = 0
	jV = 536870925
	Ba = m.G0
	L = Ba - 48
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = jU
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = jV
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(jU)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	s8 = *(*int32)(unsafe.Add(a, uint32(f)+420))
	m.StepsLeft = b - 1
	Fn3087(m, L+32, s8, jV)
	a = m.M
	b = m.StepsLeft
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+40)))
	if Bb != 0 {
		goto j5
	}
	m.StepsLeft = b - 1
	Fn3088(m, L+24, s8, f, jV)
	a = m.M
	b = m.StepsLeft
j6:
	a8 = 0
	s9 = L + 4
	m.StepsLeft = b - 1
	Bc = Fn3142(m, s9)
	a = m.M
	b = m.StepsLeft
	if Bc == a8 {
		aE = a8
		goto s
	}
	m.StepsLeft = b - 1
	Bd = Fn2960(m, f, 223)
	a = m.M
	b = m.StepsLeft
	if Bd == 0 {
		aE = a8
		goto s
	}
	m.StepsLeft = b - 1
	Be = Fn3143(m, s9)
	a = m.M
	b = m.StepsLeft
	if Be == 0 {
		aE = a8
		goto s
	}
	jW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ta = jW + 1
	if ta < 0 {
		goto j7
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if jW == Bh {
		goto j8
	}
	tb = ta
j9:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = tb
	Bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Bl = 226
	*(*uint8)(unsafe.Add(a, uint32(Bk+jW))) = uint8(Bl)
	Bm = *(*int32)(unsafe.Add(a, uint32(f)+184))
	jX = 1
	jY = Bm - jX
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = jY
	Bn = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(jY) <= uint32(Bn) {
		aE = jX
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = jY
	aE = jX
s:
	m.G0 = L + 48
	if aE == 0 {
		bV = jU
		goto B
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(et)+4))
	jZ = Bo
	goto eU
j5:
	C3 = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = C3
	goto j6
j7:
	Bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Bg = 1
	*(*uint8)(unsafe.Add(a, uint32(Bf)+74)) = uint8(Bg)
	aE = a8
	goto s
j8:
	m.StepsLeft = b - 1
	Bi = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if Bi == 0 {
		aE = a8
		goto s
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	tb = Bj + 1
	goto j9
eV:
	j0 = 0
	j1 = 536871021
	Bp = m.G0
	N = Bp - 48
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = j0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = j1
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(j0)
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	tc = *(*int32)(unsafe.Add(a, uint32(f)+420))
	m.StepsLeft = b - 1
	Fn3087(m, N+32, tc, j1)
	a = m.M
	b = m.StepsLeft
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	if Bq != 0 {
		goto ka
	}
	m.StepsLeft = b - 1
	Fn3088(m, N+24, tc, f, j1)
	a = m.M
	b = m.StepsLeft
kb:
	a9 = 0
	td = N + 4
	m.StepsLeft = b - 1
	Br = Fn3142(m, td)
	a = m.M
	b = m.StepsLeft
	if Br == a9 {
		aF = a9
		goto t
	}
	m.StepsLeft = b - 1
	Bs = Fn2960(m, f, 225)
	a = m.M
	b = m.StepsLeft
	if Bs == 0 {
		aF = a9
		goto t
	}
	m.StepsLeft = b - 1
	Bt = Fn3143(m, td)
	a = m.M
	b = m.StepsLeft
	if Bt == 0 {
		aF = a9
		goto t
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	te = j2 + 1
	if te < 0 {
		goto kc
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j2 == Bw {
		goto kd
	}
	tf = te
ke:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = tf
	Bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	BA = 226
	*(*uint8)(unsafe.Add(a, uint32(Bz+j2))) = uint8(BA)
	BB = *(*int32)(unsafe.Add(a, uint32(f)+184))
	j3 = 1
	j4 = BB - j3
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = j4
	BC = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(j4) <= uint32(BC) {
		aF = j3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = j4
	aF = j3
t:
	m.G0 = N + 48
	if aF == 0 {
		bV = j0
		goto B
	}
	BD = *(*int32)(unsafe.Add(a, uint32(et)+4))
	j5 = BD
	goto eW
ka:
	C4 = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = C4
	goto kb
kc:
	Bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Bv = 1
	*(*uint8)(unsafe.Add(a, uint32(Bu)+74)) = uint8(Bv)
	aF = a9
	goto t
kd:
	m.StepsLeft = b - 1
	Bx = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if Bx == 0 {
		aF = a9
		goto t
	}
	By = *(*int32)(unsafe.Add(a, uint32(f)+20))
	tf = By + 1
	goto ke
aG:
	bV = 1
	goto B
eX:
	j6 = 0
	j7 = 536871017
	BE = m.G0
	O = BE - 48
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = j6
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = j7
	*(*uint8)(unsafe.Add(a, uint32(O)+12)) = uint8(j6)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = f
	tg = *(*int32)(unsafe.Add(a, uint32(f)+420))
	m.StepsLeft = b - 1
	Fn3087(m, O+32, tg, j7)
	a = m.M
	b = m.StepsLeft
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+40)))
	if BF != 0 {
		goto kf
	}
	m.StepsLeft = b - 1
	Fn3088(m, O+24, tg, f, j7)
	a = m.M
	b = m.StepsLeft
kg:
	ba = 0
	th = O + 4
	m.StepsLeft = b - 1
	BG = Fn3142(m, th)
	a = m.M
	b = m.StepsLeft
	if BG == ba {
		aG = ba
		goto u
	}
	m.StepsLeft = b - 1
	BH = Fn2960(m, f, 55)
	a = m.M
	b = m.StepsLeft
	if BH == 0 {
		aG = ba
		goto u
	}
	m.StepsLeft = b - 1
	BI = Fn3143(m, th)
	a = m.M
	b = m.StepsLeft
	if BI == 0 {
		aG = ba
		goto u
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ti = j8 + 1
	if ti < 0 {
		goto kh
	}
	BL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j8 == BL {
		goto ki
	}
	tj = ti
kj:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = tj
	BO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	BP = 226
	*(*uint8)(unsafe.Add(a, uint32(BO+j8))) = uint8(BP)
	BQ = *(*int32)(unsafe.Add(a, uint32(f)+184))
	j9 = 1
	ka = BQ - j9
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = ka
	BR = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(ka) <= uint32(BR) {
		aG = j9
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = ka
	aG = j9
u:
	m.G0 = O + 48
	if aG == 0 {
		bV = j6
		goto B
	}
	BS = *(*int32)(unsafe.Add(a, uint32(et)+4))
	tk = BS
	goto eY
kf:
	C5 = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = C5
	goto kg
kh:
	BJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BK = 1
	*(*uint8)(unsafe.Add(a, uint32(BJ)+74)) = uint8(BK)
	aG = ba
	goto u
ki:
	m.StepsLeft = b - 1
	BM = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if BM == 0 {
		aG = ba
		goto u
	}
	BN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	tj = BN + 1
	goto kj
eZ:
	C6 = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = C6
	goto e0
e1:
	BY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BZ = 1
	*(*uint8)(unsafe.Add(a, uint32(BY)+74)) = uint8(BZ)
	aH = bb
	goto q
e2:
	m.StepsLeft = b - 1
	B1 = Fn2959(m, f+12, 1)
	a = m.M
	b = m.StepsLeft
	if B1 == 0 {
		aH = bb
		goto q
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	tp = B2 + 1
	goto e3
e4:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+380)))
	if B8 != 0 {
		goto m
	}
	B9 = 1
	*(*uint8)(unsafe.Add(a, uint32(eu)+380)) = uint8(B9)
	Ca = *(*int32)(unsafe.Add(a, uint32(eu)+20))
	*(*int32)(unsafe.Add(a, uint32(eu)+376)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = Cb
	goto e5
e7:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
kk:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	if tr == 0 {
		goto kk
	}
	au = l0 + 232
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(au)+40)))
	if Ce != 0 {
		goto m
	}
	Cf = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+40)) = uint8(Cf)
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = -1
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4294967296
	Cg = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = Cg
	G = l0 + 236
	Ch = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Ch&-3 == 0 {
		goto kl
	}
	kh = *(*int32)(unsafe.Add(a, uint32(G)))
	tw = *(*int32)(unsafe.Add(a, uint32(kh)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if tx == 0 {
		T = kh
		goto bn
	}
	ty = kh
	tz = tx
	tA = tw
km:
	Cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tB = 1
	if uint32(tB) < uint32(Cr-tB) {
		T = ty
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(tz)+16)) = base.I64_extend_i32_u(tA) | 4294967296
	Cs = *(*int32)(unsafe.Add(a, uint32(G)))
	T = Cs
bn:
	ev = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ev
	tC = ev + 1
	if tC < 0 {
		goto kn
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if ev == Cv {
		goto ko
	}
	tD = tC
kp:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = tD
	Cy = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Cz = 172
	*(*uint8)(unsafe.Add(a, uint32(Cy+ev))) = uint8(Cz)
	tE = *(*int32)(unsafe.Add(a, uint32(T)+184))
	CA = *(*int32)(unsafe.Add(a, uint32(T)+180))
	if uint32(CA) < uint32(tE) {
		goto kq
	}
kr:
	ew = 1
W:
	if ew == 0 {
		B = d
		C = k
		goto a
	}
	CB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ex = CB
	goto aH
kl:
	Ci = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	Cj = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	m.StepsLeft = b - 1
	F = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bX + 416
	Cm = *(*int32)(unsafe.Add(a, uint32(bX)+416))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Cm
	*(*int32)(unsafe.Add(a, uint32(bX)+416)) = F
	if uint32(Ci-1) < 2 {
		goto kt
	}
	ts = 6
ku:
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(ts)
	Cn = *(*int32)(unsafe.Add(a, uint32(bX)+420))
	*(*int64)(unsafe.Add(a, uint32(F)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = -1
	kf = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(kf)
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = kf
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(kf)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Cn
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = F + 44
kv:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	if bc != 0 {
		goto kw
	}
	kg = F
kx:
	if kg == 0 {
		goto ky
	}
	tu = *(*int32)(unsafe.Add(a, uint32(G)))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = tv
	ty = tu
	tz = kg
	tA = tv
	goto km
ks:
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	Cl = 1
	*(*uint8)(unsafe.Add(a, uint32(Ck)+73)) = uint8(Cl)
	goto kv
kt:
	ts = 7
	goto ku
kw:
	tt = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	if tt != bc+44 {
		goto kz
	}
kA:
	Co = *(*int32)(unsafe.Add(a, uint32(bc)))
	Cp = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(Co))) = Cp
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	Cq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kg = Cq
	goto kx
kz:
	m.StepsLeft = b - 1
	Fn1062(m, tt)
	a = m.M
	b = m.StepsLeft
	goto kA
ky:
	ew = 0
	goto W
kn:
	Ct = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Cu = 1
	*(*uint8)(unsafe.Add(a, uint32(Ct)+74)) = uint8(Cu)
	ew = 0
	goto W
ko:
	m.StepsLeft = b - 1
	Cw = Fn2959(m, T+12, 1)
	a = m.M
	b = m.StepsLeft
	if Cw != 0 {
		Cx = *(*int32)(unsafe.Add(a, uint32(T)+20))
		tD = Cx + 1
		goto kp
	}
	ew = 0
	goto W
kq:
	*(*int32)(unsafe.Add(a, uint32(T)+180)) = tE
	goto kr
}
func Fn5615(m *base.Module, l0 int32) int32 {
	var a0 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h5, p6, u, p7, p8, p9, qa, as, qb, qc, qd, h6, ae, a1, qe, qf int32
	var h7, dT, h8, h9, qg, qh, T, ia, ib, qi, ic, id, ie, qj, q, cc int32
	var cd, y, af, ig, ih, ii, ce, ij, cf, dU, at, qk, ql, ik, a2, il int32
	var im, cg, a3, in, io, ip, v, qm, qn, qo, iq, qp, ir, is, qq, qr int32
	var qs, I, dV, ch, it, qt, iu, iv, ci, qu, iw, ix, iy, iz, dW, dX int32
	var dY, dZ, d0, qv, d1, cj, qw, d2, d3, qx, iA, d4, iB, qy, qz, qA int32
	var qB, iC, qC, d5, d6, qD, qE, qF, qG, qH, ag, qI, qJ, d7, qK, qL int32
	var iD, ck, qM, qN, qO, iE, qP, qQ, iF, qR, iG, qS, iH, iI, iJ, i int32
	var qT, iK, qU, d8, qV, qW, qX, iL, iM, iN, iO, iP, qY, a4, qZ, iQ int32
	var iR, iS, q0, iT, J, iU, iV, iW, q1, d9, iX, ea, iY, iZ, q2, cl int32
	var q3, a5, i0, au, cm, i1, i2, z, q4, q5, q6, q7, q8, i3, i4, q9 int32
	var ra, rb, rc, cn, co, rd, re, cp, eb, rf, i5, rg, rh, ri, i6, rj int32
	var rk, i7, rl, i8, rm, cq, rn, i9, ro, rp, a6, rq, ja, rr, cr, av int32
	var rs, rt, ru, jb, rv, jc, ec, jd, rw, rx, je, ry, h, jf, aw, ax int32
	var j, ay, az, aA, K, aB, ah, aC, aD, aE, rz, rA, rB, rC, rD, L int32
	var ed, cs, jg, rE, jh, ji, ct, rF, jj, jk, jl, jm, ee, ef, eg, eh int32
	var ei, rG, ej, cu, rH, ek, el, rI, jn, jo, em, rJ, rK, rL, rM, jp int32
	var rN, en, a7, cv, rO, rP, rQ, cw, rR, rS, rT, jq, w, rU, cx, eo int32
	var rV, jr, rW, rX, rY, js, rZ, r0, jt, r1, ju, r2, r3, a8, r4, jv int32
	var r5, jw, r6, jx, r7, jy, r8, F, r9, ep, sa, r, sb, sc, eq, sd int32
	var se, sf, sg, jz, sh, aF, jA, er, jB, jC, si, g, sj, jD, o, jE int32
	var cy, jF, t, es, cz, jG, et, jH, eu, jI, jJ, ev, sk, jK, jL, ew int32
	var ex, ey, jM, jN, sl, ez, aG, eA, eB, eC, jO, jP, eD, jQ, eE, eF int32
	var sm, a9, ba, eG, sn, jR, jS, A, so, cA, sp, cB, sq, U, l, sr int32
	var ss, cC, eH, jT, jU, eI, eJ, st, su, eK, eL, jV, jW, jX, jY, jZ int32
	var eM, j0, eN, j1, j2, cD, j3, j4, j5, j6, j7, j8, j9, eO, cE, ka int32
	var bb, V, sv, eP, sw, sx, sy, sz, cF, kb, kc, eQ, eR, kd, ke, eS int32
	var kf, eT, sA, cG, sB, W, n, sC, sD, cH, eU, kg, kh, eV, eW, sE int32
	var sF, eX, eY, ki, kj, kk, kl, km, eZ, kn, e0, ko, kp, cI, kq, kr int32
	var ks, kt, ku, kv, kw, e1, cJ, kx, bc, X, sG, e2, sH, sI, sJ, sK int32
	var cK, sL, sM, e3, e4, ky, kz, sN, sO, kA, kB, cL, sP, kC, sQ, sR int32
	var cM, kD, sS, sT, kE, kF, e5, e6, kG, e7, kH, kI, kJ, e8, kK, kL int32
	var kM, e9, kN, fa, fb, kO, sU, sV, sW, kP, kQ, sX, sY, kR, kS, sZ int32
	var fc, kT, kU, s0, kV, kW, fd, fe, kX, ff, kY, kZ, k0, fg, k1, k2 int32
	var k3, fh, k4, fi, fj, k5, s1, ai, aH, aI, s2, k6, s3, s4, aJ, k7 int32
	var k8, s5, bd, s6, k9, s7, s8, s9, ta, fk, tb, la, fl, fm, fn, k int32
	var fo, fp, be, fq, fr, tc, fs, td, ft, fu, fv, fw, fx, fy, te, fz int32
	var fA, fB, x, tf, tg, th, ti, tj, tk, lb, tl, N, aK, tm, f, tn int32
	var lc, to, ld, le, lf, s, Y, cN, fC, lg, cO, lh, cP, li, lj, B int32
	var lk, bf, ll, lm, tp, tq, tr, ln, ts, tt, tu, tv, lo, fD, tw, bg int32
	var lp, lq, cQ, lr, cR, fE, ls, lt, fF, tx, lu, lv, lw, lx, cS, fG int32
	var fH, ty, ly, lz, lA, lB, bh, fI, tz, lC, lD, lE, fJ, lF, lG, fK int32
	var lH, cT, fL, fM, fN, tA, lI, lJ, lK, C, bi, lL, lM, tB, tC, tD int32
	var lN, tE, tF, tG, tH, lO, fO, tI, bj, lP, lQ, cU, lR, cV, fP, lS int32
	var lT, fQ, tJ, lU, lV, lW, lX, cW, fR, fS, tK, lY, lZ, l1, l2, bk int32
	var fT, tL, tM, Z, fU, tN, tO, aa, fV, tP, fW, l3, l4, fX, l5, fY int32
	var fZ, f0, f1, l6, l7, l8, tQ, l9, ma, mb, f2, D, tR, aj, cX, tS int32
	var mc, f3, tT, tU, tV, tW, tX, tY, tZ, ak, cY, f4, md, cZ, bl, me int32
	var c0, c1, t0, mf, mg, mh, c2, c3, t1, mi, mj, c4, t2, mk, t3, ml int32
	var t4, mm, t5, bm, bn, al, t6, t7, t8, mn, mo, f5, f6, mp, f7, mq int32
	var mr, ms, f8, mt, mu, mv, f9, mw, ga, gb, mx, t9, ua, ub, my, mz int32
	var uc, ud, mA, mB, ue, gc, mC, mD, uf, mE, mF, gd, ge, mG, gf, mH int32
	var mI, mJ, gg, mK, mL, mM, gh, mN, gi, gj, mO, ug, aL, E, aM, uh int32
	var ui, c5, mP, mQ, c6, c7, uj, mR, mS, mT, uk, aN, bo, mU, bp, mV int32
	var am, c8, c9, da, ab, db, dc, mW, dd, de, df, dg, dh, di, dj, gk int32
	var dk, dl, dm, G, ul, mX, aO, um, mY, gl, gm, dn, un, aP, gn, uo int32
	var mZ, gp, m0, m1, up, uq, ur, m2, m3, us, do, ut, dp, bq, m4, gq int32
	var m5, uu, uv, uw, m6, br, dq, m7, ux, uy, gr, aQ, uz, m8, gs, gt int32
	var gu, m9, uA, aR, gv, uB, gw, gx, na, uC, gy, gz, gA, gB, dr, gC int32
	var gD, bs, ds, nb, gE, nc, nd, uD, uE, uF, ne, bt, bu, nf, uG, ng int32
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, uH, uI, bN, dt, bO, bP, bQ, aS, bR, bS, bT, bU, bV, bW int32
	var bX, aT, bY, bZ, b0, uJ, uK, p, nx, ny, nz, nA, nB, b1, b2, nC int32
	var nD, nE, nF, nG, nH, nI, uL, gF, nJ, uM, gG, nK, O, gH, gI, P int32
	var ac, gJ, gK, gL, gM, du, gN, gO, gP, gQ, gR, uN, uO, nL, nM, uP int32
	var uQ, uR, an, nN, nO, nP, nQ, b3, gS, uS, nR, uT, uU, uV, nS, uW int32
	var uX, nT, uY, nU, uZ, u0, b4, dv, u1, u2, u3, u4, nV, u5, ao, nW int32
	var u6, u7, u8, nX, u9, va, Q, nY, nZ, n0, gT, vb, n1, vc, vd, n2 int32
	var ve, vf, n3, vg, R, gU, dw, n4, vh, n5, n6, dx, vi, n7, n8, n9 int32
	var oa, gV, gW, gX, gY, gZ, vj, g0, dy, vk, g1, g2, vl, ob, oc, g3 int32
	var vm, vn, vo, vp, od, vq, oe, dz, dA, dB, dC, dD, dE, g4, vr, of int32
	var og, vs, vt, oh, vu, vv, oi, vw, vx, vy, vz, g5, vA, vB, oj, vC int32
	var g6, vD, ok, ol, vE, vF, om, vG, vH, on, vI, vJ, vK, vL, g7, vM int32
	var vN, oo, vO, c, e, g8, g9, ha, op, vP, oq, or, os, ot, ou, ov int32
	var ow, ox, oy, oz, aU, vQ, vR, oA, vS, vT, vU, vV, vW, vX, hb, oB int32
	var oC, oD, oE, oF, oG, hc, vY, vZ, oH, oI, oJ, oK, hd, v0, v1, v2 int32
	var ap, v3, v4, he, v5, oL, hf, hg, v6, oM, hh, hi, v7, v8, oN, v9 int32
	var oO, wa, wb, b5, wc, wd, we, wf, wg, wh, hj, oP, hk, wi, wj, wk int32
	var hl, wl, wm, dF, wn, wo, oQ, wp, oR, H, wq, oS, oT, wr, oU, ws int32
	var oV, oW, oX, wt, oY, b6, oZ, o0, o1, hm, o2, o3, dG, hn, ho, o4 int32
	var wu, o5, o6, hp, o7, o8, hq, o9, hr, pa, wv, hs, pb, pc, b7, ww int32
	var wx, wy, pd, wz, wA, wB, wC, wD, wE, wF, wG, d, pe, wH, pf, wI int32
	var wJ, ht, pg, hu, wK, hv, ph, hw, wL, hx, pi, wM, hy, wN, hz, pj int32
	var hA, wO, hB, pk, pl, wP, pm, wQ, pn, po, pp, wR, b8, pq, wS, wT int32
	var pr, wU, wV, hC, ps, pt, hD, wW, wX, wY, dH, wZ, w0, w1, pu, hE int32
	var w2, pv, w3, w4, w5, w6, pw, w7, w8, w9, xa, xb, xc, px, b9, xd int32
	var xe, xf, xg, xh, S, xi, hF, hG, xj, hH, py, pz, aq, xk, hI, hJ int32
	var pA, xl, xm, xn, xo, xp, pB, aV, hK, pC, dI, pD, hL, xq, xr, xs int32
	var xt, xu, xv, xw, xx, dJ, hM, xy, aW, ar, xz, pE, dK, pF, dL, hN int32
	var hO, xA, pG, xB, pH, xC, pI, xD, ca, xE, hP, xF, hQ, pJ, hR, xG int32
	var hS, pK, pL, pM, pN, hT, xH, pO, hU, pP, xI, hV, xJ, hW, pQ, hX int32
	var xK, hY, pR, dM, aX, pS, pT int32
	var xL, pU, pV, xM, xN, xO, xP, hZ, h0, xQ, xR, dN, dO, xS, xT, xU int64
	var dP, xV, xW, xX, xY, xZ, x0, x1, x2, cb, x3, x4, x5, x6, pW, x7 int64
	var pX, x8, x9, ya, pY, pZ, h1, yb, aY, p0, yc, p1, yd, ye, h2, p2 int64
	var yf, yg, p3, dQ, h3, p4, h4, yh, dR, yi, yj, yk, yl, ym, p5, ad int64
	var aZ, dS, yn, yo int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = qb, qr, qw, ra, rH, vk, vA, vC, vM, vO, v8, wW, xI
	h5 = 0
	p6 = m.G0
	u = p6 - 400
	m.G0 = u
	p7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if p7 == h5 {
		goto aX
	}
aY:
	p9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if p9&8 == 0 {
		goto aZ
	}
	as = h5
a0:
	qb = 1260
	qc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	qd = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260)), uint32(qd))
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1276)), uint32(h6))
	*(*int32)(unsafe.Add(a, uint32(l0)+1280)) = h6
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+838)))
	qe = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+838)) = uint8(qe)
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3487(m, qf+832)
	a = m.M
	b = m.StepsLeft
	if qc&32 != 0 {
		goto a1
	}
	qh = m.G0
	T = qh - 48
	m.G0 = T
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+776))
	if ib == 0 {
		dz = l0
		dA = u
		dB = as
		dC = T
		dD = ae
		dE = a1
		goto k
	}
	qi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib)+444))))
	if qi == 0 {
		dz = l0
		dA = u
		dB = as
		dC = T
		dD = ae
		dE = a1
		goto k
	}
	ic = 25954296
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ic
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 4294967296
	id = T + 20
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = id
	m.StepsLeft = b - 1
	ie = Fn1044(m, ic)
	a = m.M
	b = m.StepsLeft
	if ie == 0 {
		goto a2
	}
	g6 = ie
T:
	vD = m.G1
	ok = 40
	*(*int32)(unsafe.Add(a, uint32(vD+ok))) = g6
	ol = 8530256
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE+ok)))
	m.StepsLeft = b - 1
	om = Fn927(m, vF)
	a = m.M
	b = m.StepsLeft
	vG = *(*int32)(unsafe.Add(a, _consts[23]))
	if vG < 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	vH = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	on = vH
a4:
	vI = *(*int32)(unsafe.Add(a, _consts[24]))
	vJ = *(*int32)(unsafe.Add(a, _consts[25]))
	vK = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if vK == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	vL = Fn1018(m, ol)
	a = m.M
	b = m.StepsLeft
	g7 = 25925896
	m.StepsLeft = b - 1
	vM = Fn985(m, ol, vL, 1, g7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, g7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, g7)
	a = m.M
	b = m.StepsLeft
a5:
	m.StepsLeft = b - 1
	vN = Fn1018(m, om)
	a = m.M
	b = m.StepsLeft
	oo = 25925896
	m.StepsLeft = b - 1
	vO = Fn985(m, om, vN, 1, oo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, oo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[25])) = vJ
	*(*int32)(unsafe.Add(a, _consts[24])) = vI
	if base.B2i32(on == 0) == 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = pT + 400
	m.StepsLeft = b
	return pS
aX:
	p8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1276))))
	if p8 != -1 {
		pS = 1
		pT = u
		goto U
	}
	goto aY
aZ:
	qa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	as = base.B2i32(qa&16 == 0)
	goto a0
x:
	op = 1
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1256)))
	if (g8|vP)&op != 0 {
		aX = op
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+1240))
	if oq != 0 {
		goto a8
	}
a9:
	hd = 1
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(v0)+832)))
	if v1&hd == 0 {
		aX = hd
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e + 132
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = ad
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = ap
	*(*uint8)(unsafe.Add(a, uint32(e)+120)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ap
	v3 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(v3)
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = ap
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v4
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = v2
	he = e + 192
	v5 = m.G0
	oL = v5 - 16
	m.G0 = oL
	*(*int64)(unsafe.Add(a, uint32(he))) = ad
	*(*int32)(unsafe.Add(a, uint32(he)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(he)+8)) = ad
	m.G0 = oL + 16
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+236)) = aZ
	*(*int64)(unsafe.Add(a, uint32(e)+228)) = aZ
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = hf
	*(*int64)(unsafe.Add(a, uint32(e)+248)) = aZ
	*(*int64)(unsafe.Add(a, uint32(e)+256)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = hf
	hg = e + 288
	v6 = m.G0
	oM = v6 - 16
	m.G0 = oM
	*(*int64)(unsafe.Add(a, uint32(hg))) = aZ
	*(*int32)(unsafe.Add(a, uint32(hg)+32)) = hf
	*(*int64)(unsafe.Add(a, uint32(hg)+8)) = aZ
	m.G0 = oM + 16
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(e)+332)) = dS
	*(*int64)(unsafe.Add(a, uint32(e)+324)) = dS
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+396)) = uint8(hh)
	*(*int64)(unsafe.Add(a, uint32(e)+352)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(e)+360)) = dS
	*(*int64)(unsafe.Add(a, uint32(e)+368)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = hh
	m.StepsLeft = b - 1
	Fn4940(m, e+128, hh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6591(m, e+8)
	a = m.M
	b = m.StepsLeft
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hi == 0 {
		goto b
	}
	if hi != 2 {
		goto V
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if v7 != 2 {
		goto V
	}
	m.StepsLeft = b - 1
	v8 = Fn6593(m, e+8)
	a = m.M
	b = m.StepsLeft
	goto ba
a1:
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1308)) = uint8(h7)
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+1304))
	if dT == h7 {
		c = l0
		e = u
		g8 = as
		g9 = ae
		ha = a1
		goto x
	}
	h8 = 4096
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = h8
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25456160
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(h9)
	base.MemoryFill(m, dT, h9, h8)
	m.StepsLeft = b - 1
	Fn6876(m, l0, u+8)
	a = m.M
	b = m.StepsLeft
	qg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1308)) = uint8(qg)
	c = l0
	e = u
	g8 = as
	g9 = ae
	ha = a1
	goto x
bb:
	c = dz
	e = dA
	g8 = dB
	g9 = dD
	ha = dE
	goto x
y:
	vr = m.G1
	of = 40
	*(*int32)(unsafe.Add(a, uint32(vr+of))) = g4
	og = 8530192
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs+of)))
	m.StepsLeft = b - 1
	oh = Fn927(m, vt)
	a = m.M
	b = m.StepsLeft
	vu = *(*int32)(unsafe.Add(a, _consts[23]))
	if vu < 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	vv = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	oi = vv
bd:
	vw = *(*int32)(unsafe.Add(a, _consts[24]))
	vx = *(*int32)(unsafe.Add(a, _consts[25]))
	vy = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if vy == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	vz = Fn1018(m, og)
	a = m.M
	b = m.StepsLeft
	g5 = 25925896
	m.StepsLeft = b - 1
	vA = Fn985(m, og, vz, 1, g5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, g5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, g5)
	a = m.M
	b = m.StepsLeft
be:
	m.StepsLeft = b - 1
	vB = Fn1018(m, oh)
	a = m.M
	b = m.StepsLeft
	oj = 25925896
	m.StepsLeft = b - 1
	vC = Fn985(m, oh, vB, 1, oj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, oj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[25])) = vx
	*(*int32)(unsafe.Add(a, _consts[24])) = vw
	if base.B2i32(oi == 0) == 0 {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = dC + 48
	goto bb
bh:
	R = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gU = 0
	dw = *(*int32)(unsafe.Add(a, uint32(R)))
	n4 = dw & 128
	vh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	n5 = dw & 15
	if n5 == gU {
		gW = gU
		gX = gU
		goto z
	}
	n6 = m.G1
	dx = n6 + 52
	vi = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	n7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if vi != n7&1073741823 {
		g1 = 63
		goto A
	}
	if dw&3 != 1 {
		goto W
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if n8 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = n8 - 1
	g2 = 0
bi:
	if g2 != 0 {
		g4 = g2
		goto y
	}
	vl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if vl != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if oe == dU {
		dz = q
		dA = cc
		dB = cd
		dC = y
		dD = ce
		dE = cf
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, oe)
	a = m.M
	b = m.StepsLeft
	dz = q
	dA = cc
	dB = cd
	dC = y
	dD = ce
	dE = cf
	goto k
a2:
	qj = m.G1
	q = l0
	cc = u
	cd = as
	y = T
	af = ia
	ig = l0 + 1128
	ih = l0 + 1104
	ii = l0 + 16
	ce = ae
	ij = qj + 164
	cf = a1
	dU = id
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = y + 8
	qk = *(*int32)(unsafe.Add(a, _consts[28]))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+112))
	if ql == 0 {
		goto X
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+112))
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[28]))
	il = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if il == 0 {
		goto X
	}
	im = 0
	cg = il
	a3 = im
	in = im
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(a2)+108))
	ip = io + a3<<2
	v = *(*int32)(unsafe.Add(a, uint32(ip)))
	qm = *(*int32)(unsafe.Add(a, uint32(v)+24))
	qn = *(*int32)(unsafe.Add(a, uint32(qm-32)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn&-1048576)+4))
	if ik == qo {
		goto bo
	}
	d9 = cg
	iX = a3
	ea = in
bp:
	iY = iX + 1
	if uint32(iY) < uint32(d9) {
		cg = d9
		a3 = iY
		in = ea
		goto bn
	}
	if ea&1 != 0 {
		goto bm
	}
X:
	a5 = *(*int32)(unsafe.Add(a, _consts[28]))
	i0 = *(*int32)(unsafe.Add(a, uint32(a5)+140))
	if i0 != 0 {
		goto bq
	}
br:
	rw = *(*int32)(unsafe.Add(a, uint32(af)+776))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+472)))
	if uint32(rx) < 101 {
		goto bh
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)+112))
	ry = *(*int32)(unsafe.Add(a, uint32(je)+776))
	h = q
	jf = ry
	aw = cc
	ax = cd
	j = y
	ay = af
	az = ig
	aA = ih
	K = ii
	aB = ce
	ah = ij
	aC = cf
	aD = dU
	aE = je
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = *(*int32)(unsafe.Add(a, uint32(jf)+464))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = K
	rA = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(rz)+12))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = rD
	*(*int32)(unsafe.Add(a, uint32(K))) = j + 28
	L = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ed = 0
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	jg = cs & 128
	rE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jh = cs & 15
	if jh == ed {
		ef = ed
		eg = ed
		goto B
	}
	ji = m.G1
	ct = ji + 52
	rF = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if rF != jj&1073741823 {
		ek = 63
		goto C
	}
	if cs&3 != 1 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if jk == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = jk - 1
	el = 0
bt:
	if el == 0 {
		goto bu
	}
	g4 = el
	goto y
bv:
	g6 = n2
	goto T
bw:
	g6 = iF
	goto T
bx:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
by:
	iZ = 0
	q2 = m.G0
	cl = q2 - 16
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(cl))) = iZ
	m.StepsLeft = b - 1
	q3 = Fn10873(m, 8584077, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = q3
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	iq = cg - 1
	if iq != a3 {
		goto bz
	}
	is = iq
bA:
	*(*int32)(unsafe.Add(a, uint32(a2)+112)) = is
	qq = *(*int32)(unsafe.Add(a, uint32(ik)+776))
	qr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(qq)+444)), base.Ui32(int32(1))))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if qs == 0 {
		goto bB
	}
bC:
	qR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(qR))) = iG
	qS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(iG)+4)) = qS
	iH = v + 4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(v)+24))
	iJ = v + 24
	if iI != iJ {
		goto bD
	}
bE:
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J != 0 {
		goto bF
	}
bG:
	q1 = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	d9 = q1
	iX = a3 - 1
	ea = 1
	goto bp
bz:
	qp = *(*int32)(unsafe.Add(a, uint32(io+cg<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = qp
	ir = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if ir == 0 {
		goto by
	}
	is = ir - 1
	goto bA
bB:
	I = *(*int32)(unsafe.Add(a, uint32(at)+16))
	dV = 0
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	it = ch & 128
	qt = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iu = ch & 15
	if iu == dV {
		dX = dV
		dY = dV
		goto D
	}
	iv = m.G1
	ci = iv + 52
	qu = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if qu != iw&1073741823 {
		d2 = 63
		goto E
	}
	if ch&3 != 1 {
		goto Z
	}
	ix = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ix == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ix - 1
	d3 = 0
bH:
	if d3 != 0 {
		g4 = d3
		goto y
	}
	qx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if qx != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	d6 = v + 24
	qD = *(*int32)(unsafe.Add(a, uint32(d6)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD-32)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+12))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	ag = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(ag)+792))
	*(*int32)(unsafe.Add(a, uint32(ag)+792)) = qI + 1
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = ag
	qJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = qJ
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d6 != d7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = d5
	if d5 != 0 {
		goto bL
	}
	iE = 0
bM:
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = iE
	if ag != 0 {
		goto bN
	}
bO:
	qQ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	m.StepsLeft = b - 1
	iF = Fn1044(m, qQ)
	a = m.M
	b = m.StepsLeft
	if iF != 0 {
		goto bw
	}
	goto bC
E:
	d3 = d2
	goto bH
D:
	dZ = I + 4
bP:
	a0++
	if a0&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	qv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dZ))), base.Ui32(d0), base.Ui32(dX)))
	if d0 != qv {
		goto bP
	}
	d1 = 0
	if base.B2i32(iu == d1)|base.B2i32(it == d1) == d1 {
		goto bQ
	}
bR:
	cj = 0
	if base.B2i32(qt == cj)&base.B2i32(cj <= d0) != 0 {
		d2 = cj
		goto E
	}
	qw = base.AtomicNotify(m, dZ, int32(0), int32(1))
	d2 = cj
	goto E
Z:
	if it != 0 {
		goto bS
	}
bT:
	iy = iw << 1 & (ch << 29) >> 31 & 2147483647
	iz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(iz))) = dW
	if dW == iv+124 {
		dX = iy
		dY = ci
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(dW-4))) = iz
	dX = iy
	dY = ci
	goto D
bS:
	*(*int32)(unsafe.Add(a, uint32(ci)+80)) = I + 16
	goto bT
bQ:
	*(*int32)(unsafe.Add(a, uint32(dY)+80)) = 0
	goto bR
bI:
	iA = 0
	d4 = iA
	iB = iA
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = *(*int32)(unsafe.Add(a, uint32(at)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy+d4)))
	qA = *(*int32)(unsafe.Add(a, _consts[28]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+324))
	m.StepsLeft = b - 1
	m.T0[qB].(func(*base.Module, int32))(m, qz)
	a = m.M
	b = m.StepsLeft
	iC = iB + 1
	qC = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if uint32(iC) < uint32(qC) {
		d4 = d4 + 4
		iB = iC
		goto bU
	}
	goto bJ
bK:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+2632)))
	if qK == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	qL = m.G0
	iD = 16
	ck = qL - iD
	qM = *(*int32)(unsafe.Add(a, uint32(d7+1880)+428))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = qM
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = q + iD
	qN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ck + 4
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = qN
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	qO = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	iE = qO
	goto bM
bN:
	qP = *(*int32)(unsafe.Add(a, uint32(ag)+792))
	*(*int32)(unsafe.Add(a, uint32(ag)+792)) = qP - 1
	goto bO
bD:
	i = iI
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	iK = i - 32
	qU = *(*int32)(unsafe.Add(a, uint32(iK)))
	d8 = *(*int32)(unsafe.Add(a, uint32(qU)+4))
	if d8&3 != 0 {
		goto aa
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+37)))
	if qV != 3 {
		goto aa
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(d8)+37)) = uint8(qW)
aa:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2632)))
	if qX != 0 {
		goto bW
	}
bX:
	if qT != 0 {
		goto bY
	}
	a4 = iK
bZ:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1904)))
	if qZ != 0 {
		goto b0
	}
b1:
	iT = *(*int32)(unsafe.Add(a, uint32(i)))
	if iT != iJ {
		i = iT
		goto bV
	}
	goto bE
bW:
	m.StepsLeft = b - 1
	Fn4367(m, i+2596)
	a = m.M
	b = m.StepsLeft
	iL = *(*int32)(unsafe.Add(a, uint32(i)+2576))
	if iL != 8 {
		goto b2
	}
b3:
	iM = *(*int32)(unsafe.Add(a, uint32(i)+2436))
	if iM != i+2448 {
		goto b4
	}
b5:
	iN = *(*int32)(unsafe.Add(a, uint32(i)+2168))
	if iN != i+2180 {
		goto b6
	}
b7:
	iO = *(*int32)(unsafe.Add(a, uint32(i)+2092))
	if iO != i+2104 {
		goto b8
	}
b9:
	iP = *(*int32)(unsafe.Add(a, uint32(i)+1944))
	if iP != i+1956 {
		goto ca
	}
cb:
	qY = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+2632)) = uint8(qY)
	goto bX
b2:
	m.StepsLeft = b - 1
	Fn1062(m, iL)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, iM)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn1062(m, iN)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1062(m, iO)
	a = m.M
	b = m.StepsLeft
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn1062(m, iP)
	a = m.M
	b = m.StepsLeft
	goto cb
bY:
	a4 = 0
	goto bZ
b0:
	iQ = *(*int32)(unsafe.Add(a, uint32(i)+1856))
	if iQ != 4 {
		goto cc
	}
cd:
	iR = *(*int32)(unsafe.Add(a, uint32(i)+1364))
	if iR != a4+1408 {
		goto ce
	}
cf:
	iS = *(*int32)(unsafe.Add(a, uint32(i)+860))
	if iS != a4+904 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	Fn4725(m, i+16)
	a = m.M
	b = m.StepsLeft
	q0 = 0
	*(*uint8)(unsafe.Add(a, uint32(a4)+1904)) = uint8(q0)
	goto b1
cc:
	m.StepsLeft = b - 1
	Fn1062(m, iQ)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn1062(m, iR)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn1062(m, iS)
	a = m.M
	b = m.StepsLeft
	goto ch
bF:
	m.StepsLeft = b - 1
	Fn2610(m, J)
	a = m.M
	b = m.StepsLeft
	iU = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	if iU != 0 {
		goto ci
	}
cj:
	iV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	if iV != 0 {
		goto ck
	}
cl:
	iW = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	if iW != 0 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto bG
ci:
	m.StepsLeft = b - 1
	Fn2133(m, iU)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn2133(m, iV)
	a = m.M
	b = m.StepsLeft
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn2133(m, iW)
	a = m.M
	b = m.StepsLeft
	goto cn
bq:
	au = 0
	cm = i0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(a5)+136))
	i2 = i1 + au<<2
	z = *(*int32)(unsafe.Add(a, uint32(i2)))
	q4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+28))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6&-1048576)+4))
	if af == q7 {
		goto cp
	}
	jc = au
	ec = cm
cq:
	jd = jc + 1
	if uint32(jd) < uint32(ec) {
		au = jd
		cm = ec
		goto co
	}
	goto br
cp:
	if cm-1 != au {
		goto cr
	}
	i4 = au
cs:
	*(*int32)(unsafe.Add(a, uint32(a5)+140)) = i4
	q9 = *(*int32)(unsafe.Add(a, uint32(af)+776))
	ra = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q9)+444)), base.Ui32(int32(1))))
	rb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(rc)+28))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(co&-4)+24))
	if co&3 != 0 {
		goto ab
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(co)+38)))
	if re != 3 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4981(m, co, cn)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(rd)+4)) = z
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if cp&3 == 0 {
		goto ct
	}
cu:
	a6 = 0
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cn))), uint32(a6))
	rq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(rq))) = ja
	rr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = rr
	cr = z + 4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cr
	av = *(*int32)(unsafe.Add(a, uint32(af)+776))
	rs = *(*int32)(unsafe.Add(a, uint32(av)+460))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av + 460
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(av)+460))
	*(*int32)(unsafe.Add(a, uint32(rt)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(av)+460)) = cr
	ru = *(*int32)(unsafe.Add(a, uint32(av)+472))
	jb = 1
	*(*int32)(unsafe.Add(a, uint32(av)+472)) = ru + jb
	rv = *(*int32)(unsafe.Add(a, uint32(a5)+140))
	jc = au - jb
	ec = rv
	goto cq
ac:
	ro = *(*int32)(unsafe.Add(a, uint32(i9)+44))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	a6 = rp
	goto l
cv:
	i8 = 0
	rm = m.G0
	cq = rm - 16
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(cq))) = i8
	m.StepsLeft = b - 1
	rn = Fn10873(m, 8584077, cq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = rn
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	q8 = *(*int32)(unsafe.Add(a, uint32(i1+cm<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = q8
	i3 = *(*int32)(unsafe.Add(a, uint32(a5)+140))
	if i3 == 0 {
		goto cv
	}
	i4 = i3 - 1
	goto cs
ct:
	eb = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	if eb != 0 {
		goto cw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	if i7 != 0 {
		i9 = i7
		goto ac
	}
	rl = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if rl != 0 {
		a6 = 8
		goto l
	}
	goto cu
cw:
	rf = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if rf != 0 {
		goto cx
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	if i6 != 0 {
		i9 = i6
		goto ac
	}
	rj = *(*int32)(unsafe.Add(a, uint32(eb)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	a6 = rk
	goto l
cx:
	i5 = *(*int32)(unsafe.Add(a, uint32(af)+776))
	rg = *(*int32)(unsafe.Add(a, uint32(i5)+252))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(i5)+112))
	a6 = rh + ri
	goto l
c:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cv))), uint32(a8))
	r4 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	jv = *(*int32)(unsafe.Add(a, uint32(r4)+776))
	r5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(r5))) = jw
	r6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(jw)+4)) = r6
	jx = w + 4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = jx
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = jx
	r7 = *(*int32)(unsafe.Add(a, uint32(jv)+472))
	jy = 1
	*(*int32)(unsafe.Add(a, uint32(jv)+472)) = r7 - jy
	r8 = *(*int32)(unsafe.Add(a, uint32(h)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = r8 + jy
	F = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if F != 0 {
		goto cy
	}
	p = h
	nx = aw
	ny = ax
	nz = j
	nA = w
	nB = ay
	b1 = az
	b2 = aA
	nC = K
	nD = a7
	nE = aB
	nF = ah
	nG = aC
	nH = aD
	nI = aE
cz:
	*(*int32)(unsafe.Add(a, uint32(p)+1100)) = 0
	uL = *(*int32)(unsafe.Add(a, uint32(p)+1104))
	if b2 == uL {
		goto cA
	}
cB:
	*(*int64)(unsafe.Add(a, uint32(p)+1120)) = -523986010112
	uM = *(*int32)(unsafe.Add(a, uint32(p)+1128))
	if b1 == uM {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(p)+1140)) = 0
	O = p
	gH = nx
	gI = ny
	P = nz
	ac = nA
	gJ = nB
	gK = b1
	gL = b2
	gM = nC
	du = nD
	gN = nE
	gO = nF
	gP = nG
	gQ = nH
	gR = nI
cE:
	uN = *(*int32)(unsafe.Add(a, uint32(O)+160))
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = uN - 1
	uO = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+44)) = uint8(uO)
	nL = *(*int32)(unsafe.Add(a, uint32(O)+112))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+776))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = nM
	uP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uP == ac+4 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8615690
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	r2 = *(*int32)(unsafe.Add(a, uint32(ju)+44))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	a8 = r3
	goto c
C:
	el = ek
	goto bt
B:
	eh = L + 4
cG:
	a0++
	if a0&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	rG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(eh))), base.Ui32(ei), base.Ui32(ef)))
	if ei != rG {
		goto cG
	}
	ej = 0
	if base.B2i32(jh == ej)|base.B2i32(jg == ej) == ej {
		goto cH
	}
cI:
	cu = 0
	if base.B2i32(rE == cu)&base.B2i32(cu <= ei) != 0 {
		ek = cu
		goto C
	}
	rH = base.AtomicNotify(m, eh, int32(0), int32(1))
	ek = cu
	goto C
Y:
	if jg != 0 {
		goto cJ
	}
cK:
	jl = jj << 1 & (cs << 29) >> 31 & 2147483647
	jm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(jm))) = ee
	if ee == ji+124 {
		ef = jl
		eg = ct
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ee-4))) = jm
	ef = jl
	eg = ct
	goto B
cJ:
	*(*int32)(unsafe.Add(a, uint32(ct)+80)) = L + 16
	goto cK
cH:
	*(*int32)(unsafe.Add(a, uint32(eg)+80)) = 0
	goto cI
bu:
	rI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if rI != 0 {
		goto cL
	}
cM:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = en
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+36))
	rO = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	cw = *(*int32)(unsafe.Add(a, uint32(rQ)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(cw)+792))
	*(*int32)(unsafe.Add(a, uint32(cw)+792)) = rR + 1
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = cw
	rS = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(rT&-4)+24))
	w = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(jq)+4)) = en
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cx&3 == en {
		goto cN
	}
cO:
	a8 = 0
	goto c
cL:
	jn = 0
	jo = jn
	em = jn
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ+em)))
	rL = *(*int32)(unsafe.Add(a, _consts[28]))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+324))
	m.StepsLeft = b - 1
	m.T0[rM].(func(*base.Module, int32))(m, rK)
	a = m.M
	b = m.StepsLeft
	jp = jo + 1
	rN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(jp) < uint32(rN) {
		jo = jp
		em = em + 4
		goto cP
	}
	goto cM
cN:
	eo = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	if eo != 0 {
		goto cQ
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	if jt != 0 {
		ju = jt
		goto ad
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if r1 != 0 {
		a8 = 8
		goto c
	}
	goto cO
cQ:
	rV = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if rV != 0 {
		goto cR
	}
	js = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	if js != 0 {
		ju = js
		goto ad
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	a8 = r0
	goto c
cR:
	jr = *(*int32)(unsafe.Add(a, uint32(rU)+776))
	rW = *(*int32)(unsafe.Add(a, uint32(jr)+252))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(jr)+112))
	a8 = rX + rY
	goto c
cy:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(ah))) = j + 40
	r9 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = r9
	ep = 0
	sa = m.G0
	r = sa - 32
	m.G0 = r
	sb = *(*int32)(unsafe.Add(a, uint32(F)+1876))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(sc)+28))
	sd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = sd
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = eq
	se = *(*int32)(unsafe.Add(a, uint32(F)+2336))
	if se == ep {
		goto F
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+45)))
	if sf&4 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	sg = Fn6885(m, eq, h)
	a = m.M
	b = m.StepsLeft
	if sg != 0 {
		goto F
	}
	bN = h
	dt = 0
	bO = aw
	bP = ax
	bQ = j
	aS = r
	bR = w
	bS = ay
	bT = az
	bU = aA
	bV = K
	bW = a7
	bX = aB
	aT = ah
	bY = aC
	bZ = aD
	b0 = aE
G:
	uJ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uK
	m.G0 = aS + 32
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	if dt != 0 {
		O = bN
		gH = bO
		gI = bP
		P = bQ
		ac = bR
		gJ = bS
		gK = bT
		gL = bU
		gM = bV
		du = bW
		gN = bX
		gO = aT
		gP = bY
		gQ = bZ
		gR = b0
		goto cE
	}
	p = bN
	nx = bO
	ny = bP
	nz = bQ
	nA = bR
	nB = bS
	b1 = bT
	b2 = bU
	nC = bV
	nD = bW
	nE = bX
	nF = aT
	nG = bY
	nH = bZ
	nI = b0
	goto cz
F:
	jz = *(*int32)(unsafe.Add(a, uint32(F)+2328))
	if jz == 0 {
		goto ae
	}
	sh = *(*int32)(unsafe.Add(a, uint32(F)+2324))
	aF = sh + 8
	jA = jz * 12
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	jB = *(*int32)(unsafe.Add(a, uint32(F)+2280))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+68))
	if uint32(jC) <= uint32(er) {
		goto cT
	}
	si = *(*int32)(unsafe.Add(a, uint32(jB)+64))
	xL = *(*int64)(unsafe.Add(a, uint32(si+er<<3)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = xL
	g = *(*int32)(unsafe.Add(a, uint32(F)+1880))
	sj = m.G0
	jD = 16
	o = sj - jD
	m.G0 = o
	jE = -2
	cy = r + jD
	pU = *(*int64)(unsafe.Add(a, uint32(cy)))
	jF = base.I32_wrap_i64(pU) * -1640531527
	if uint32(jF) <= 1 {
		goto cU
	}
	t = jF & jE
cV:
	es = 0
	cz = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if cz == es {
		goto cW
	}
	pV = *(*int64)(unsafe.Add(a, uint32(g)+32))
	jG = base.I32_wrap_i64(pV) & 255
	et = int32(uint32(t) >> (uint(jG) % 32))
	jH = 2
	eu = cz + et<<(uint(jH)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eu
	jI = 32 - jG
	jJ = cz + int32(1)<<(uint(jI)%32)<<(uint(jH)%32) + et<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = jJ
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev == 0 {
		goto cX
	}
	if ev&-2 != t {
		goto af
	}
	xN = *(*int64)(unsafe.Add(a, uint32(jJ)))
	if xN != pU {
		goto af
	}
	xO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	dP = xO
ag:
	eE = base.I32_wrap_i64(int64(uint64(dP) >> 32))
	eF = base.I32_wrap_i64(dP)
	if eF == 0 {
		a9 = es
		ba = eE
		goto ah
	}
	sm = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 2 <= uint32(sm) {
		goto cY
	}
	a9 = eF
	ba = eE
ah:
	eG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(aF))) = eG
	sn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if sn == eG {
		goto cZ
	}
	kC = eG
c0:
	sQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x1 = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(sQ+kC<<3))) = x1
	sR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = sR + 1
	cM = 0
	if t == cM {
		aJ = cM
		goto d
	}
	kD = g + 24
	if a9 == 0 {
		goto c1
	}
	sV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if sV == 1 {
		goto c2
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	sX = *(*int32)(unsafe.Add(a, uint32(g)+44))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	kR = 32 - sY
	kS = int32(1) << (uint(kR) % 32)
	sZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if sZ != 0 {
		goto c3
	}
	fc = 0
c4:
	if uint32(kQ+sX) < uint32(int32(uint32(fc*3)>>2)) {
		ai = a9
		aH = ba
		aI = t
		goto e
	}
	kT = 2
	if uint32(kQ) < uint32(int32(uint32(fc)>>(uint(kT)%32))) {
		goto c5
	}
	kU = kS
c6:
	m.StepsLeft = b - 1
	s0 = Fn4994(m, kD, kU)
	a = m.M
	b = m.StepsLeft
	if s0 == 2 {
		aJ = cM
		goto d
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	kW = 32 - kV
	fd = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fe = int32(uint32(t) >> (uint(kV) % 32))
	kX = 2
	ff = fd + fe<<(uint(kX)%32)
	kY = *(*int32)(unsafe.Add(a, uint32(ff)))
	if uint32(kY) < uint32(kX) {
		goto c7
	}
	k0 = -1
	fg = 1
	k1 = ff
	k2 = fe
	k3 = kY
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 | fh
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fi = int32(int64(k0<<(uint(kW)%32))^int64(k0)) & (fg + k2)
	fj = k4 + fi<<2
	k5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if uint32(fh) < uint32(k5) {
		fg = fg + fh
		k1 = fj
		k2 = fi
		k3 = k5
		goto c8
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	ai = k4 + int32(1)<<(uint(32-s1)%32)<<2 + fi<<4
	aH = fj
	aI = t
e:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	x2 = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = x2
	s2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = s2
	k6 = 1
	s3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s3 + k6
	aJ = k6
d:
	m.G0 = o + 16
	if aJ != 0 {
		goto c9
	}
	bN = h
	dt = 0
	bO = aw
	bP = ax
	bQ = j
	aS = r
	bR = w
	bS = ay
	bT = az
	bU = aA
	bV = K
	bW = a7
	bX = aB
	aT = ah
	bY = aC
	bZ = aD
	b0 = aE
	goto G
m:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+156)))
	if uH == 0 {
		bN = bv
		dt = bM
		bO = bw
		bP = bx
		bQ = by
		aS = bz
		bR = bB
		bS = bC
		bT = bD
		bU = bE
		bV = bF
		bW = bG
		bX = bH
		aT = bI
		bY = bJ
		bZ = bK
		b0 = bL
		goto G
	}
	uI = 0
	*(*uint8)(unsafe.Add(a, uint32(bA)+156)) = uint8(uI)
	bN = bv
	dt = bM
	bO = bw
	bP = bx
	bQ = by
	aS = bz
	bR = bB
	bS = bC
	bT = bD
	bU = bE
	bV = bF
	bW = bG
	bX = bH
	aT = bI
	bY = bJ
	bZ = bK
	b0 = bL
	goto G
ai:
	bv = ng
	bw = nh
	bx = ni
	by = nj
	bz = nk
	bA = nl
	bB = nm
	bC = nn
	bD = no
	bE = np
	bF = nq
	bG = nr
	bH = ns
	bI = nt
	bJ = nu
	bK = nv
	bL = nw
	bM = 0
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = p5
	uy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = uy
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(G)+196)))
	if gr != 0 {
		goto da
	}
	na = G + 164
	uC = *(*int32)(unsafe.Add(a, uint32(G)+160))
	gy = 0
	gz = gy
	gA = gy
	gB = na
	dr = gy
	gC = na + uC<<2
aj:
	gD = gz
	bs = gA
	ds = gB
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gr == 0 {
		goto db
	}
	if bs == dr {
		goto ak
	}
	nb = 0
	gE = bs
dc:
	if gE != 0 {
		goto dd
	}
	nc = nb
de:
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	uD = *(*int32)(unsafe.Add(a, uint32(nd)))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+12))
	m.StepsLeft = b - 1
	uF = m.T0[uE].(func(*base.Module, int32, int32, int32) int32)(m, nd, am, ab+16)
	a = m.M
	b = m.StepsLeft
	if uF == 0 {
		ng = am
		nh = c8
		ni = c9
		nj = da
		nk = ab
		nl = db
		nm = dc
		nn = dd
		no = de
		np = df
		nq = dg
		nr = dh
		ns = di
		nt = dj
		nu = dk
		nv = dl
		nw = dm
		goto ai
	}
	if gr == 0 {
		goto df
	}
	ne = 4
	bt = bs + ne
	bu = gD + ne
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dr) <= uint32(bt) {
		gD = bu
		bs = bt
		goto H
	}
	nf = 4
	uG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(uG) <= 1 {
		bt = bt + nf
		bu = bu + nf
		goto dg
	}
	gD = bu
	bs = bt
	goto H
o:
	if bq == dn {
		goto n
	}
	m4 = dp
	gq = bq
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)))
	uu = *(*int32)(unsafe.Add(a, uint32(m5)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+8))
	m.StepsLeft = b - 1
	uw = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, m5, am)
	a = m.M
	b = m.StepsLeft
	if uw == 0 {
		bv = am
		bw = c8
		bx = c9
		by = da
		bz = ab
		bA = db
		bB = dc
		bC = dd
		bD = de
		bE = df
		bF = dg
		bG = dh
		bH = di
		bI = dj
		bJ = dk
		bK = dl
		bL = dm
		bM = 1
		goto m
	}
	m6 = 4
	br = gq + m6
	dq = m4 + m6
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dn) <= uint32(br) {
		goto dj
	}
	m7 = 4
	ux = *(*int32)(unsafe.Add(a, uint32(dq)))
	if uint32(ux) < 2 {
		br = br + m7
		dq = dq + m7
		goto di
	}
dj:
	if br != dn {
		m4 = dq
		gq = br
		goto dh
	}
	goto n
al:
	bv = fl
	bw = fn
	bx = fo
	by = fp
	bz = be
	bA = fq
	bB = fr
	bC = fs
	bD = ft
	bE = fu
	bF = fv
	bG = fw
	bH = fx
	bI = fy
	bJ = fz
	bK = fA
	bL = fB
	bM = 1
	goto m
dk:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	us = m.G0
	do = us - 16
	m.G0 = do
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(do))) = er
	m.StepsLeft = b - 1
	ut = Fn10873(m, 8584077, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ut
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	s5 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	bd = *(*int32)(unsafe.Add(a, uint32(s5)+2308))
	s6 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	k9 = *(*int32)(unsafe.Add(a, uint32(s6)+776))
	cb = *(*int64)(unsafe.Add(a, uint32(k9)))
	*(*int64)(unsafe.Add(a, uint32(k9))) = cb + 1
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+156)))
	if s7 != 0 {
		goto dk
	}
	s8 = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+156)) = uint8(s8)
	*(*int64)(unsafe.Add(a, uint32(bd)+148)) = cb
	s9 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	ta = *(*int32)(unsafe.Add(a, uint32(s9+2308)))
	fk = *(*int32)(unsafe.Add(a, uint32(F)+2280))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = cb
	tb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = tb
	la = *(*int32)(unsafe.Add(a, uint32(fk)))
	if la != fk {
		goto dl
	}
	am = h
	c8 = aw
	c9 = ax
	da = j
	ab = r
	db = bd
	dc = w
	mW = F
	dd = ay
	de = az
	df = aA
	dg = K
	dh = a7
	di = aB
	dj = ah
	gk = ep
	dk = aC
	dl = aD
	dm = aE
	p5 = cb
dm:
	G = *(*int32)(unsafe.Add(a, uint32(mW)+1876))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(G)+196)))
	if ul != 0 {
		goto dn
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(G)+160))
	if mZ == 0 {
		goto n
	}
	gp = G + 164
	m0 = mZ << 2
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(gp)))
	up = *(*int32)(unsafe.Add(a, uint32(m1)))
	uq = *(*int32)(unsafe.Add(a, uint32(up)+8))
	m.StepsLeft = b - 1
	ur = m.T0[uq].(func(*base.Module, int32, int32) int32)(m, m1, am)
	a = m.M
	b = m.StepsLeft
	if ur == 0 {
		bv = am
		bw = c8
		bx = c9
		by = da
		bz = ab
		bA = db
		bB = dc
		bC = dd
		bD = de
		bE = df
		bF = dg
		bG = dh
		bH = di
		bI = dj
		bJ = dk
		bK = dl
		bL = dm
		bM = 1
		goto m
	}
	m2 = 4
	m3 = m0 - m2
	if m3 != 0 {
		gp = gp + m2
		m0 = m3
		goto do
	}
	goto n
cU:
	t = jE
	goto cV
cY:
	s4 = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = s4
	aJ = 1
	goto d
cW:
	a9 = es
	ba = 0
	goto ah
cX:
	xM = *(*int64)(unsafe.Add(a, uint32(o)+8))
	dP = xM
	goto ag
af:
	sk = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(sk)
	jK = -1
	xP = *(*int64)(unsafe.Add(a, uint32(o)))
	jL = et
	ew = cz
	ex = 1
	ey = ev
	jM = eu
	jN = 0
	hZ = pV
	h0 = xP
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jN != 0 {
		ez = o
		aG = ew
		dN = hZ
		dO = h0
		eA = 1
		goto am
	}
	if ey == 1 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = ey | 1
	xR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	sl = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ez = o + 8
	aG = sl
	dN = xR
	dO = h0
	eA = 0
am:
	eB = (jL + ex) & int32(int64(jK<<(uint(jI)%32))^int64(jK))
	eC = aG + eB<<2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eC
	if aG != 0 {
		goto dr
	}
	jO = 0
ds:
	jP = aG + jO<<2 + eB<<4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = jP
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD != 0 {
		goto dt
	}
	jQ = ez
du:
	*(*int64)(unsafe.Add(a, uint32(o))) = dO
	xU = *(*int64)(unsafe.Add(a, uint32(jQ)))
	dP = xU
	goto ag
dq:
	xQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ez = o
	aG = ew
	dN = hZ
	dO = xQ
	eA = 1
	goto am
dr:
	jO = int32(1) << (uint(32-base.I32_wrap_i64(dN)&255) % 32)
	goto ds
an:
	jL = eB
	ew = aG
	ex = ex + 1
	ey = eD
	jM = eC
	jN = eA
	hZ = dN
	h0 = dO
	goto dp
dt:
	if eD&-2 != t {
		goto an
	}
	xS = *(*int64)(unsafe.Add(a, uint32(jP)))
	xT = *(*int64)(unsafe.Add(a, uint32(cy)))
	if xS != xT {
		goto an
	}
	jQ = o + 8
	goto du
cZ:
	jR = 1
	jS = 8
	A = g + jS
	so = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if so != jS {
		goto dv
	}
	sp = *(*int32)(unsafe.Add(a, uint32(A)))
	cB = 8
	sq = m.G0
	U = sq - 32
	m.G0 = U
	l = *(*int32)(unsafe.Add(a, uint32(sp)))
	m.StepsLeft = b - 1
	Fn2613(m, U+16, l)
	a = m.M
	b = m.StepsLeft
	sr = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(sr) < uint32(cB) {
		goto dw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cC == 0 {
		goto ao
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	jT = eH & 7
	if jT != 0 {
		goto dx
	}
	jU = 0
dy:
	eI = jU + eH
	eJ = eI + cB
	st = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if base.B2i32(uint32(st) < uint32(eJ))|base.B2i32(uint32(eJ) < uint32(eH)) != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = eJ
	if eI != 0 {
		eK = eI
		goto ap
	}
ao:
	m.StepsLeft = b - 1
	su = Fn2611(m, l, cB)
	a = m.M
	b = m.StepsLeft
	eK = su
ap:
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eL != 0 {
		goto dz
	}
	j0 = 0
dA:
	eN = l + 16
	j1 = j0
	j2 = eN
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j2)))
	if cD != 0 {
		goto dC
	}
	j9 = 16400
	eO = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if uint32(eO) < uint32(j9) {
		bb = j9
		goto aq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if uint32(cE) <= 1048575 {
		goto dD
	}
	bb = (int32(uint32(cE)>>3) + 1048575) & 1072693248
aq:
	m.StepsLeft = b - 1
	V = Fn1061(m, bb)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = V + bb
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = V + 16
	sv = *(*int32)(unsafe.Add(a, uint32(l)+36))
	eP = sv + bb
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eP
	sw = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if uint32(sw) < uint32(eP) {
		goto dF
	}
dG:
	sx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if sx == 0 {
		goto dH
	}
dI:
	sy = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = sy
	*(*int32)(unsafe.Add(a, uint32(eN))) = V
ar:
	sz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = sz - 1
	cF = eK
dJ:
	m.G0 = U + 32
	if cF == 0 {
		cL = 0
		goto I
	}
	kb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if kb != 0 {
		goto dK
	}
dL:
	kA = cF
	kB = jR
dM:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = kB
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = kA
	cL = 1
I:
	if cL == 0 {
		goto dN
	}
	sP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kC = sP
	goto c0
as:
	sA = *(*int32)(unsafe.Add(a, uint32(A)))
	cG = eT << 3
	sB = m.G0
	W = sB - 32
	m.G0 = W
	n = *(*int32)(unsafe.Add(a, uint32(sA)))
	m.StepsLeft = b - 1
	Fn2613(m, W+16, n)
	a = m.M
	b = m.StepsLeft
	sC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(sC) < uint32(cG) {
		goto dO
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cH == 0 {
		goto at
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	kg = eU & 7
	if kg != 0 {
		goto dP
	}
	kh = 0
dQ:
	eV = kh + eU
	eW = eV + cG
	sE = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if base.B2i32(uint32(sE) < uint32(eW))|base.B2i32(uint32(eW) < uint32(eU)) != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = eW
	if eV != 0 {
		eX = eV
		goto au
	}
at:
	m.StepsLeft = b - 1
	sF = Fn2611(m, n, cG)
	a = m.M
	b = m.StepsLeft
	eX = sF
au:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eY != 0 {
		goto dR
	}
	kn = 0
dS:
	e0 = n + 16
	ko = kn
	kp = e0
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(kp)))
	if cI != 0 {
		goto dU
	}
	kw = 16400
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(e1) < uint32(kw) {
		bc = kw
		goto av
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if uint32(cJ) <= 1048575 {
		goto dV
	}
	bc = (int32(uint32(cJ)>>3) + 1048575) & 1072693248
av:
	m.StepsLeft = b - 1
	X = Fn1061(m, bc)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + bc
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = X + 16
	sG = *(*int32)(unsafe.Add(a, uint32(n)+36))
	e2 = sG + bc
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = e2
	sH = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if uint32(sH) < uint32(e2) {
		goto dX
	}
dY:
	sI = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if sI == 0 {
		goto dZ
	}
d0:
	sJ = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(X))) = sJ
	*(*int32)(unsafe.Add(a, uint32(e0))) = X
aw:
	sK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = sK - 1
	cK = eX
d1:
	m.G0 = W + 32
	if cK == 0 {
		cL = 0
		goto I
	}
	sL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if sL != 0 {
		goto d2
	}
d3:
	kA = cK
	kB = eT
	goto dM
d4:
	eS = 1
	kf = cA << 4
	eT = cA<<(uint(eS)%32) | base.B2i32(7 < uint32(eS<<(uint(0-base.I32_clz(kf-eS))%32)-kf))
	goto as
dv:
	cA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cA == 0 {
		eT = jR
		goto as
	}
	if uint32(cA) <= 134217727 {
		goto d4
	}
	cL = 0
	goto I
dw:
	m.StepsLeft = b - 1
	ss = Fn2612(m, l, cB)
	a = m.M
	b = m.StepsLeft
	eK = ss
	goto ap
dx:
	jU = 8 - jT
	goto dy
dE:
	xV = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(U))) = xW
	m.StepsLeft = b - 1
	Fn2614(m, l, U)
	a = m.M
	b = m.StepsLeft
	cF = 0
	goto dJ
dz:
	jV = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	jX = jW & 7
	if jX != 0 {
		goto d5
	}
	jY = 0
d6:
	jZ = jY + jW
	if uint32(jZ) < uint32(jV) {
		goto d7
	}
	eM = 0
d8:
	if 16383 < uint32(eM) {
		goto ar
	}
	j0 = eM
	goto dA
d5:
	jY = 8 - jX
	goto d6
d7:
	eM = jV - jZ
	goto d8
dC:
	j3 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	j6 = (j4-j5)&7 + j5
	if uint32(j6) < uint32(j3) {
		goto d9
	}
	j7 = j4
ea:
	j8 = j1 + j7
	if uint32(j8) < 16384 {
		j1 = j8
		j2 = cD
		goto dB
	}
	goto ar
d9:
	j7 = j3 - j6
	goto ea
dD:
	if uint32(cE) < uint32(eO) {
		goto eb
	}
	ka = cE
ec:
	bb = ka
	goto aq
eb:
	ka = eO
	goto ec
dF:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = eP
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = V
	goto dI
dK:
	kc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eQ = cF
	eR = kc
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(eQ))) = xX
	kd = 8
	ke = eR + kd
	if uint32(ke) < uint32(kc+kb<<3) {
		eQ = eQ + kd
		eR = ke
		goto ed
	}
	goto dL
dO:
	m.StepsLeft = b - 1
	sD = Fn2612(m, n, cG)
	a = m.M
	b = m.StepsLeft
	eX = sD
	goto au
dP:
	kh = 8 - kg
	goto dQ
dW:
	xY = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = xZ
	m.StepsLeft = b - 1
	Fn2614(m, n, W)
	a = m.M
	b = m.StepsLeft
	cK = 0
	goto d1
dR:
	ki = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	kk = kj & 7
	if kk != 0 {
		goto ee
	}
	kl = 0
ef:
	km = kl + kj
	if uint32(km) < uint32(ki) {
		goto eg
	}
	eZ = 0
eh:
	if 16383 < uint32(eZ) {
		goto aw
	}
	kn = eZ
	goto dS
ee:
	kl = 8 - kk
	goto ef
eg:
	eZ = ki - km
	goto eh
dU:
	kq = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	kr = 0
	ks = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	kt = (kr-ks)&7 + ks
	if uint32(kt) < uint32(kq) {
		goto ei
	}
	ku = kr
ej:
	kv = ko + ku
	if uint32(kv) < 16384 {
		ko = kv
		kp = cI
		goto dT
	}
	goto aw
ei:
	ku = kq - kt
	goto ej
dV:
	if uint32(cJ) < uint32(e1) {
		goto ek
	}
	kx = cJ
el:
	bc = kx
	goto av
ek:
	kx = e1
	goto el
dX:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = e2
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = X
	goto d0
d2:
	sM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	e3 = cK
	e4 = sM
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(e4)))
	*(*int64)(unsafe.Add(a, uint32(e3))) = x0
	ky = 8
	kz = e4 + ky
	sN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(kz) < uint32(sN+sO<<3) {
		e3 = e3 + ky
		e4 = kz
		goto em
	}
	goto d3
dN:
	aJ = 0
	goto d
c1:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	m.StepsLeft = b - 1
	sT = Fn4994(m, kD, int32(1)<<(uint(32-sS)%32))
	a = m.M
	b = m.StepsLeft
	if sT == 2 {
		aJ = cM
		goto d
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	kF = 32 - kE
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e6 = int32(uint32(t) >> (uint(kE) % 32))
	kG = 2
	e7 = e5 + e6<<(uint(kG)%32)
	kH = *(*int32)(unsafe.Add(a, uint32(e7)))
	if uint32(kH) < uint32(kG) {
		goto en
	}
	kJ = -1
	e8 = 1
	kK = e7
	kL = e6
	kM = kH
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM | e9
	kN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fa = int32(int64(kJ<<(uint(kF)%32))^int64(kJ)) & (e8 + kL)
	fb = kN + fa<<2
	kO = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(e9) < uint32(kO) {
		e8 = e8 + e9
		kK = fb
		kL = fa
		kM = kO
		goto eo
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	ai = kN + int32(1)<<(uint(32-sU)%32)<<2 + fa<<4
	aH = fb
	aI = t
	goto e
en:
	if e5 != 0 {
		goto ep
	}
	kI = 0
eq:
	ai = e5 + kI<<2 + e6<<4
	aH = e7
	aI = t
	goto e
ep:
	kI = int32(1) << (uint(kF) % 32)
	goto eq
c2:
	sW = *(*int32)(unsafe.Add(a, uint32(g)+48))
	kP = 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = sW - kP
	ai = a9
	aH = ba
	aI = t | kP
	goto e
c3:
	fc = kS
	goto c4
c5:
	kU = kT << (uint(kR) % 32)
	goto c6
c7:
	if fd != 0 {
		goto er
	}
	kZ = 0
es:
	ai = fd + kZ<<2 + fe<<4
	aH = ff
	aI = t
	goto e
er:
	kZ = int32(1) << (uint(kW) % 32)
	goto es
c9:
	k7 = 12
	k8 = jA - k7
	if k8 == 0 {
		goto ae
	}
	aF = aF + k7
	jA = k8
	goto cS
dl:
	fl = h
	fm = la
	fn = aw
	k = ta
	fo = ax
	fp = j
	be = r
	fq = bd
	fr = w
	tc = F
	fs = ay
	td = fk
	ft = az
	fu = aA
	fv = K
	fw = a7
	fx = aB
	fy = ah
	te = ep
	fz = aC
	fA = aD
	fB = aE
	x3 = cb
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	tf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if x != tf {
		goto eu
	}
ev:
	mV = *(*int32)(unsafe.Add(a, uint32(fm)))
	if mV != td {
		fm = mV
		goto et
	}
	am = fl
	c8 = fn
	c9 = fo
	da = fp
	ab = be
	db = fq
	dc = fr
	mW = tc
	dd = fs
	de = ft
	df = fu
	dg = fv
	dh = fw
	di = fx
	dj = fy
	gk = te
	dk = fz
	dl = fA
	dm = fB
	p5 = x3
	goto dm
eu:
	tg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+832))
	lb = 3
	if tk&lb == lb {
		goto al
	}
	tl = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if tl&2048 != 0 {
		goto al
	}
	N = be + 16
	aK = 0
	tm = m.G0
	f = tm - 48
	m.G0 = f
	if x != 0 {
		goto ew
	}
	s = -2
ex:
	Y = k + 80
	cN = 0
	fC = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if fC == cN {
		bm = aK
		bn = cN
		goto J
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cO = int32(uint32(s) >> (uint(lg) % 32))
	lh = 2
	cP = fC + cO<<(uint(lh)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cP
	li = fC + int32(1)<<(uint(32-lg)%32)<<(uint(lh)%32) + cO*28
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(cP)))
	if lj == 0 {
		goto ey
	}
	if lj&-2 != s {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(li)))
	if x != B {
		goto ez
	}
eA:
	ya = *(*int64)(unsafe.Add(a, uint32(f)+32))
	dR = ya
ax:
	f2 = base.I32_wrap_i64(int64(uint64(dR) >> 32))
	D = base.I32_wrap_i64(dR)
	if D == 0 {
		goto eB
	}
	tR = *(*int32)(unsafe.Add(a, uint32(f2)))
	if uint32(tR) < 2 {
		bm = f2
		bn = D
		goto J
	}
	aj = D + 4
	cX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cX == 0 {
		goto q
	}
	tS = *(*int32)(unsafe.Add(a, uint32(aj)))
	mc = 12
	f3 = tS + cX*mc
	tT = *(*int32)(unsafe.Add(a, uint32(f3-mc)))
	tU = *(*int32)(unsafe.Add(a, uint32(N)))
	if tT != tU {
		goto q
	}
	tV = *(*int32)(unsafe.Add(a, uint32(f3-8)))
	tW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if tV != tW {
		goto q
	}
	tX = *(*int32)(unsafe.Add(a, uint32(f3-4)))
	tY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if tX != tY {
		goto q
	}
	bp = 1
r:
	m.G0 = f + 48
	if bp == 0 {
		ng = fl
		nh = fn
		ni = fo
		nj = fp
		nk = be
		nl = fq
		nm = fr
		nn = fs
		no = ft
		np = fu
		nq = fv
		nr = fw
		ns = fx
		nt = fy
		nu = fz
		nv = fA
		nw = fB
		goto ai
	}
	goto ev
f:
	mU = *(*int32)(unsafe.Add(a, uint32(f)))
	if mU == bo {
		bp = aN
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, mU)
	a = m.M
	b = m.StepsLeft
	bp = aN
	goto r
ew:
	m.StepsLeft = b - 1
	tn = Fn1423(m, x, f)
	a = m.M
	b = m.StepsLeft
	if tn == 0 {
		goto eC
	}
	ld = -2
	x5 = *(*int64)(unsafe.Add(a, uint32(f)))
	le = base.I32_wrap_i64(x5) * -1640531527
	if uint32(le) <= 1 {
		goto eD
	}
	lf = le & ld
eE:
	s = lf
	goto ex
eC:
	lc = f + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = lc
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967297
	x4 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = x4
	to = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = to
	aN = aK
	bo = lc
	goto f
eD:
	lf = ld
	goto eE
J:
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967297
	al = f + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	yl = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = yl
	t6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t6
	if uint32(s) < 2 {
		aN = aK
		bo = al
		goto f
	}
	if bn == 0 {
		goto eF
	}
	ua = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ua == 1 {
		goto eG
	}
	mz = *(*int32)(unsafe.Add(a, uint32(k)+96))
	uc = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	mA = 32 - ud
	mB = int32(1) << (uint(mA) % 32)
	ue = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ue != 0 {
		goto eH
	}
	gc = 0
eI:
	if uint32(mz+uc) < uint32(int32(uint32(gc*3)>>2)) {
		aL = bm
		E = bn
		aM = s
		goto g
	}
	mC = 2
	if uint32(mz) < uint32(int32(uint32(gc)>>(uint(mC)%32))) {
		goto eJ
	}
	mD = mB
eK:
	m.StepsLeft = b - 1
	uf = Fn4918(m, Y, mD)
	a = m.M
	b = m.StepsLeft
	if uf == 2 {
		aN = aK
		bo = al
		goto f
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	mF = 32 - mE
	gd = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ge = int32(uint32(s) >> (uint(mE) % 32))
	mG = 2
	gf = gd + ge<<(uint(mG)%32)
	mH = *(*int32)(unsafe.Add(a, uint32(gf)))
	if uint32(mH) < uint32(mG) {
		goto eL
	}
	mJ = -1
	gg = 1
	mK = gf
	mL = ge
	mM = mH
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = 1
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM | gh
	mN = *(*int32)(unsafe.Add(a, uint32(k)+88))
	gi = (gg + mL) & int32(int64(mJ<<(uint(mF)%32))^int64(mJ))
	gj = mN + gi<<2
	mO = *(*int32)(unsafe.Add(a, uint32(gj)))
	if uint32(gh) < uint32(mO) {
		gg = gg + gh
		mK = gj
		mL = gi
		mM = mO
		goto eM
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aL = gj
	E = mN + int32(1)<<(uint(32-ug)%32)<<2 + gi*28
	aM = s
g:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	uh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = uh
	ui = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ui
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == c5 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967296
ay:
	mT = 1
	uk = *(*int32)(unsafe.Add(a, uint32(k)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = uk + mT
	aN = mT
	bo = al
	goto f
ey:
	x6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	dR = x6
	goto ax
az:
	yh = *(*int64)(unsafe.Add(a, uint32(mb)))
	dR = yh
	goto ax
K:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h4
	mb = f + 32
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p4
	if l9 != 0 {
		goto eO
	}
	ma = f + 32
eP:
	mb = ma
	goto az
eQ:
	fW = cP
	l3 = cO
	l4 = cN
	fX = 1
	h2 = pZ
	p2 = pY
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4 == 0 {
		goto eS
	}
	p3 = h2
eT:
	dQ = p3
	h3 = p2
	fY = 1
eU:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	f0 = (l3 + fX) & lE
	f1 = fZ + f0<<2
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = f1
	if fZ != 0 {
		goto eV
	}
	l6 = 0
eW:
	l7 = fZ + l6<<2 + f0*28
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if l8 == 0 {
		l9 = fY
		p4 = dQ
		goto aA
	}
	if s == l8&-2 {
		goto eX
	}
eY:
	fW = f1
	l3 = f0
	l4 = fY
	fX = fX + 1
	h2 = dQ
	p2 = h3
	goto eR
eZ:
	tO = m.G0
	aa = tO - 1056
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 8524949
	fV = aa + 32
	m.StepsLeft = b - 1
	Fn3720(m, fV, 8452071, aa+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aa))) = fV
	tP = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, tP, 8631474, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = fV
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	tM = m.G0
	Z = tM - 1056
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 8524949
	fU = Z + 32
	m.StepsLeft = b - 1
	Fn3720(m, fU, 8452071, Z+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	tN = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, tN, 8631474, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = fU
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pY = *(*int64)(unsafe.Add(a, uint32(Y)))
	lC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(lC)
	lD = -1
	lE = int32(int64(lD<<(uint(32-base.I32_wrap_i64(pY)&255)%32)) ^ int64(lD))
	pZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if x == lC {
		goto eQ
	}
	fJ = cP
	lF = cO
	lG = cN
	fK = 1
	h1 = pZ
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lG != 0 {
		aY = h1
		cT = 1
		goto aB
	}
	lH = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if lH == 1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = lH | 1
	aY = h1
	cT = 0
aB:
	fL = *(*int32)(unsafe.Add(a, uint32(k)+88))
	fM = (lF + fK) & lE
	fN = fL + fM<<2
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fN
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	if fL != 0 {
		goto e3
	}
	lI = 0
e4:
	lJ = fL + lI<<2 + fM*28
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(fN)))
	if lK == 0 {
		l9 = cT
		p4 = aY
		goto aA
	}
	if lK&-2 != s {
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if C == x {
		h4 = aY
		goto K
	}
	if C == 0 {
		goto L
	}
	bi = 0
	lL = C & -1048576
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	if lM == bi {
		goto e5
	}
	tD = *(*int32)(unsafe.Add(a, uint32(C-8)))
	lN = tD & 3
e6:
	if lN != 0 {
		goto aC
	}
	tE = *(*int32)(unsafe.Add(a, uint32(C)))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(tE)+4)))
	if tF&16 == 0 {
		goto aC
	}
	tG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	p0 = *(*int64)(unsafe.Add(a, uint32(tG-8)))
	if 1 < uint64(p0) {
		p1 = p0
		goto aD
	}
	fT = 0
aE:
	if fT == 0 {
		goto L
	}
	yd = *(*int64)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	tL = Fn1423(m, x, f)
	a = m.M
	b = m.StepsLeft
	if tL == 0 {
		goto eZ
	}
	ye = *(*int64)(unsafe.Add(a, uint32(f)))
	if yd == ye {
		h4 = aY
		goto K
	}
L:
	fJ = fN
	lF = fM
	lG = cT
	fK = fK + 1
	h1 = aY
	goto e1
ez:
	lk = 0
	if base.B2i32(x == lk)|base.B2i32(B == lk) != 0 {
		goto p
	}
	bf = 0
	ll = B & -1048576
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	if lm == bf {
		goto e7
	}
	tr = *(*int32)(unsafe.Add(a, uint32(B-8)))
	ln = tr & 3
e8:
	if ln != 0 {
		goto aF
	}
	ts = *(*int32)(unsafe.Add(a, uint32(B)))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(ts)+4)))
	if tt&16 == 0 {
		goto aF
	}
	tu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	pW = *(*int64)(unsafe.Add(a, uint32(tu-8)))
	if 1 < uint64(pW) {
		pX = pW
		goto aG
	}
	fI = 0
aH:
	if fI == 0 {
		goto p
	}
	x8 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	tz = Fn1423(m, x, f)
	a = m.M
	b = m.StepsLeft
	if tz == 0 {
		goto e0
	}
	x9 = *(*int64)(unsafe.Add(a, uint32(f)))
	if x8 != x9 {
		goto p
	}
	goto eA
h:
	fI = bh
	goto aH
aG:
	*(*int64)(unsafe.Add(a, uint32(f+40))) = pX
	bh = 1
	goto h
aF:
	if lm != 0 {
		goto e9
	}
	lo = ll + 32
fa:
	fD = *(*int32)(unsafe.Add(a, uint32(lo)))
	tw = *(*int32)(unsafe.Add(a, uint32(fD)+1724))
	if tw == 0 {
		goto fb
	}
	bg = *(*int32)(unsafe.Add(a, uint32(fD)+1720))
	lp = -2
	lq = B * -480352335
	if uint32(lq) <= 1 {
		goto fc
	}
	cQ = lq & lp
fd:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+1712)))
	cR = int32(uint32(cQ) >> (uint(lr) % 32))
	fE = *(*int32)(unsafe.Add(a, uint32(bg+cR<<2)))
	if fE == 0 {
		bh = bf
		goto h
	}
	ls = 32 - lr
	if bg != 0 {
		goto fe
	}
	lt = 0
ff:
	fF = bg + lt<<2
	if cQ == fE&-2 {
		goto fg
	}
fh:
	lu = -1
	lv = int32(int64(lu<<(uint(ls)%32)) ^ int64(lu))
	lw = lv & (cR + 1)
	lx = *(*int32)(unsafe.Add(a, uint32(bg+lw<<2)))
	if lx == 0 {
		bh = bf
		goto h
	}
	cS = lw
	fG = lx
	fH = 2
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ == fG&-2 {
		goto fj
	}
fk:
	ly = (cS + fH) & lv
	lz = *(*int32)(unsafe.Add(a, uint32(bg+ly<<2)))
	if lz != 0 {
		cS = ly
		fG = lz
		fH = fH + 1
		goto fi
	}
	bh = bf
	goto h
e7:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp<<2)+uint32(_consts[30])))
	ln = tq
	goto e8
e9:
	tv = *(*int32)(unsafe.Add(a, uint32(B-8)))
	lo = tv & -4
	goto fa
fb:
	fI = 0
	goto aH
fc:
	cQ = lp
	goto fd
fe:
	lt = int32(1) << (uint(ls) % 32)
	goto ff
aI:
	if uint32(lB) < 2 {
		bh = bf
		goto h
	}
	x7 = *(*int64)(unsafe.Add(a, uint32(fF+lA<<4)+8))
	pX = x7
	goto aG
fg:
	tx = *(*int32)(unsafe.Add(a, uint32(fF+cR<<4)))
	if tx == B {
		lA = cR
		lB = fE
		goto aI
	}
	goto fh
fj:
	ty = *(*int32)(unsafe.Add(a, uint32(fF+cS<<4)))
	if ty == B {
		lA = cS
		lB = fG
		goto aI
	}
	goto fk
e2:
	yb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	aY = yb
	cT = 1
	goto aB
e3:
	lI = int32(1) << (uint(32-tA) % 32)
	goto e4
i:
	fT = bk
	goto aE
aD:
	*(*int64)(unsafe.Add(a, uint32(f+40))) = p1
	bk = 1
	goto i
aC:
	if lM != 0 {
		goto fl
	}
	lO = lL + 32
fm:
	fO = *(*int32)(unsafe.Add(a, uint32(lO)))
	tI = *(*int32)(unsafe.Add(a, uint32(fO)+1724))
	if tI == 0 {
		goto fn
	}
	bj = *(*int32)(unsafe.Add(a, uint32(fO)+1720))
	lP = -2
	lQ = C * -480352335
	if uint32(lQ) <= 1 {
		goto fo
	}
	cU = lQ & lP
fp:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+1712)))
	cV = int32(uint32(cU) >> (uint(lR) % 32))
	fP = *(*int32)(unsafe.Add(a, uint32(bj+cV<<2)))
	if fP == 0 {
		bk = bi
		goto i
	}
	lS = 32 - lR
	if bj != 0 {
		goto fq
	}
	lT = 0
fr:
	fQ = bj + lT<<2
	if cU == fP&-2 {
		goto fs
	}
ft:
	lU = -1
	lV = int32(int64(lU<<(uint(lS)%32)) ^ int64(lU))
	lW = lV & (cV + 1)
	lX = *(*int32)(unsafe.Add(a, uint32(bj+lW<<2)))
	if lX == 0 {
		bk = bi
		goto i
	}
	cW = lW
	fR = lX
	fS = 2
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cU == fR&-2 {
		goto fv
	}
fw:
	lY = (cW + fS) & lV
	lZ = *(*int32)(unsafe.Add(a, uint32(bj+lY<<2)))
	if lZ != 0 {
		cW = lY
		fR = lZ
		fS = fS + 1
		goto fu
	}
	bk = bi
	goto i
e5:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB<<2)+uint32(_consts[30])))
	lN = tC
	goto e6
fl:
	tH = *(*int32)(unsafe.Add(a, uint32(C-8)))
	lO = tH & -4
	goto fm
fn:
	fT = 0
	goto aE
fo:
	cU = lP
	goto fp
fq:
	lT = int32(1) << (uint(lS) % 32)
	goto fr
aJ:
	if uint32(l2) < 2 {
		bk = bi
		goto i
	}
	yc = *(*int64)(unsafe.Add(a, uint32(fQ+l1<<4)+8))
	p1 = yc
	goto aD
fs:
	tJ = *(*int32)(unsafe.Add(a, uint32(fQ+cV<<4)))
	if tJ == C {
		l1 = cV
		l2 = fP
		goto aJ
	}
	goto ft
fv:
	tK = *(*int32)(unsafe.Add(a, uint32(fQ+cW<<4)))
	if tK == C {
		l1 = cW
		l2 = fR
		goto aJ
	}
	goto fw
eS:
	l5 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if l5 == 1 {
		yg = *(*int64)(unsafe.Add(a, uint32(f)+32))
		p3 = yg
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = l5 | 1
	yf = *(*int64)(unsafe.Add(a, uint32(Y)))
	dQ = h2
	h3 = yf
	fY = 0
	goto eU
eV:
	l6 = int32(1) << (uint(32-base.I32_wrap_i64(h3)&255) % 32)
	goto eW
eX:
	tQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if tQ == 0 {
		h4 = dQ
		goto K
	}
	goto eY
eO:
	ma = f + 24
	goto eP
eB:
	bm = f2
	bn = 0
	goto J
q:
	tZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if tZ == cX {
		goto fx
	}
	mk = cX
fy:
	t3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ml = t3 + mk*12
	t4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(ml)+8)) = t4
	yk = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(ml))) = yk
	mm = 1
	t5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t5 + mm
	bp = mm
	goto r
fx:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == D+16 {
		cZ = 2
		goto aK
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cY == 0 {
		cZ = 1
		goto aK
	}
	if 89478485 < uint32(cY) {
		goto fz
	}
	f4 = 1
	md = cY * 24
	cZ = cY<<(uint(f4)%32) | base.B2i32(11 < uint32(f4<<(uint(0-base.I32_clz(md-f4))%32)-md))
aK:
	m.StepsLeft = b - 1
	bl = Fn1061(m, cZ*12)
	a = m.M
	b = m.StepsLeft
	if D+16 == ak {
		goto fA
	}
	if bl == 0 {
		goto fB
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if mh != 0 {
		goto fC
	}
fD:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
aL:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	c4 = 1
M:
	if c4 == 0 {
		bp = aK
		goto r
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mk = t2
	goto fy
fz:
	c4 = 0
	goto M
fA:
	if bl == 0 {
		goto fE
	}
	me = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if me == 0 {
		goto aL
	}
	c0 = bl
	c1 = ak
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = t0
	yi = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = yi
	mf = 12
	mg = c1 + mf
	if uint32(mg) < uint32(ak+me*12) {
		c0 = c0 + mf
		c1 = mg
		goto fF
	}
	goto aL
fE:
	c4 = 0
	goto M
fB:
	c4 = 0
	goto M
fC:
	c2 = ak
	c3 = bl
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = t1
	yj = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = yj
	mi = 12
	mj = c2 + mi
	if uint32(mj) < uint32(ak+mh*12) {
		c2 = mj
		c3 = c3 + mi
		goto fG
	}
	goto fD
eF:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	m.StepsLeft = b - 1
	t8 = Fn4918(m, Y, int32(1)<<(uint(32-t7)%32))
	a = m.M
	b = m.StepsLeft
	if t8 == 2 {
		aN = aK
		bo = al
		goto f
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	mo = 32 - mn
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	f6 = int32(uint32(s) >> (uint(mn) % 32))
	mp = 2
	f7 = f5 + f6<<(uint(mp)%32)
	mq = *(*int32)(unsafe.Add(a, uint32(f7)))
	if uint32(mq) < uint32(mp) {
		goto fH
	}
	ms = -1
	f8 = 1
	mt = f7
	mu = f6
	mv = mq
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 1
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv | f9
	mw = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ga = (f8 + mu) & int32(int64(ms<<(uint(mo)%32))^int64(ms))
	gb = mw + ga<<2
	mx = *(*int32)(unsafe.Add(a, uint32(gb)))
	if uint32(f9) < uint32(mx) {
		f8 = f8 + f9
		mt = gb
		mu = ga
		mv = mx
		goto fI
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aL = gb
	E = mw + int32(1)<<(uint(32-t9)%32)<<2 + ga*28
	aM = s
	goto g
fH:
	if f5 != 0 {
		goto fJ
	}
	mr = 0
fK:
	aL = f7
	E = f5 + mr<<2 + f6*28
	aM = s
	goto g
fJ:
	mr = int32(1) << (uint(mo) % 32)
	goto fK
eG:
	ub = *(*int32)(unsafe.Add(a, uint32(k)+96))
	my = 1
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = ub - my
	aL = bm
	E = bn
	aM = s | my
	goto g
eH:
	gc = mB
	goto eI
eJ:
	mD = mC << (uint(mA) % 32)
	goto eK
eL:
	if gd != 0 {
		goto fL
	}
	mI = 0
fM:
	aL = gf
	E = gd + mI<<2 + ge*28
	aM = s
	goto g
fL:
	mI = int32(1) << (uint(mF) % 32)
	goto fM
eN:
	mP = E + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if mQ == 0 {
		goto ay
	}
	c6 = mP
	c7 = c5
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = uj
	ym = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(c6))) = ym
	mR = 12
	mS = c7 + mR
	if uint32(mS) < uint32(c5+mQ*12) {
		c6 = c6 + mR
		c7 = mS
		goto fN
	}
	goto ay
dn:
	mX = 0
	aO = *(*int32)(unsafe.Add(a, uint32(G)+168))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(G)+160)))
	if aO != 0 {
		goto fO
	}
	mY = mX
fP:
	gl = mY << 2
	gm = aO + gl
	dn = gm + gl
	if aO == 0 {
		dp = mX
		bq = gm
		goto o
	}
	un = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1 < uint32(un) {
		goto fQ
	}
	aP = aO + 4
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = aP + gl
	if uint32(dn) <= uint32(gn) {
		dp = aP
		bq = gn
		goto o
	}
	uo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(uo) <= 1 {
		aP = aP + 4
		goto fR
	}
	dp = aP
	bq = gn
	goto o
fO:
	mY = int32(1) << (uint(32-um) % 32)
	goto fP
fQ:
	dp = aO
	bq = gm
	goto o
da:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+168))
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(G)+160)))
	if aQ != 0 {
		goto fS
	}
	m8 = 0
fT:
	gs = m8 << 2
	gt = aQ + gs
	gu = gt + gs
	if aQ == 0 {
		goto fU
	}
	uA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1 < uint32(uA) {
		gw = aQ
		gx = gt
		goto aM
	}
	aR = aQ + 4
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = aR + gs
	if uint32(gu) <= uint32(gv) {
		gw = aR
		gx = gv
		goto aM
	}
	uB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(uB) <= 1 {
		aR = aR + 4
		goto fV
	}
	gw = aR
	gx = gv
aM:
	gz = gw
	gA = gx
	gB = 0
	dr = gu
	gC = gk
	goto aj
fS:
	m8 = int32(1) << (uint(32-uz) % 32)
	goto fT
fU:
	m9 = 0
	gz = m9
	gA = gt
	gB = m9
	dr = gu
	gC = gk
	goto aj
df:
	ds = ds + 4
	goto H
ak:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
db:
	if ds == gC {
		goto ak
	}
	nb = ds
	gE = 0
	goto dc
dd:
	nc = gE
	goto de
cA:
	*(*int64)(unsafe.Add(a, uint32(p)+1120)) = -523986010112
	gF = *(*int32)(unsafe.Add(a, uint32(p)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+1104)) = gF + 3936
	nJ = *(*int32)(unsafe.Add(a, uint32(gF)+3940))
	*(*int32)(unsafe.Add(a, uint32(p)+1108)) = nJ
	*(*int32)(unsafe.Add(a, uint32(nJ))) = b2
	*(*int32)(unsafe.Add(a, uint32(gF)+3940)) = b2
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(p)+1140)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(p)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+1128)) = gG + 3816
	nK = *(*int32)(unsafe.Add(a, uint32(gG)+3820))
	*(*int32)(unsafe.Add(a, uint32(p)+1132)) = nK
	*(*int32)(unsafe.Add(a, uint32(nK))) = b1
	*(*int32)(unsafe.Add(a, uint32(gG)+3820)) = b1
	goto cD
aN:
	m.StepsLeft = b - 1
	Fn6652(m, nM, 0)
	a = m.M
	b = m.StepsLeft
	gT = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = du
	if du != 0 {
		goto fW
	}
	n1 = 0
fX:
	*(*int32)(unsafe.Add(a, uint32(O)+84)) = n1
	if gT != 0 {
		goto fY
	}
fZ:
	vd = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	n2 = Fn1044(m, vd)
	a = m.M
	b = m.StepsLeft
	if n2 == 0 {
		goto f0
	}
	goto bv
aO:
	if dv&3 != 0 {
		goto s
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+38)))
	if u1 != 3 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4981(m, dv, an)
	a = m.M
	b = m.StepsLeft
	u2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(u2)+28)))
	if u3 != 5 {
		goto s
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(an)+44))
	*(*int32)(unsafe.Add(a, uint32(an)+44)) = u4 | 262144
	nV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if nV&3 != 0 {
		goto s
	}
	u5 = 4
	*(*uint8)(unsafe.Add(a, uint32(nV)+38)) = uint8(u5)
s:
	ao = *(*int32)(unsafe.Add(a, uint32(P+40)))
	nW = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	u6 = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if nW == u6 {
		goto f1
	}
	nX = nW
f2:
	u9 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(u9+nX<<2))) = ac
	va = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = va + 1
	goto aN
j:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(an))), uint32(b4))
	dv = b3
	goto aO
aP:
	uZ = *(*int32)(unsafe.Add(a, uint32(nU)+44))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	b4 = u0
	goto j
cF:
	uQ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+8))
	an = *(*int32)(unsafe.Add(a, uint32(uR)+28))
	nN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(nN&-4)+24))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	if base.B2i32(nP == 0)|base.B2i32(ac != nP) != 0 {
		dv = nN
		goto aO
	}
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(nO)+4)) = nQ
	b3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if b3&3 == nQ {
		goto f3
	}
f4:
	b4 = 0
	goto j
f3:
	gS = *(*int32)(unsafe.Add(a, uint32(b3)+24))
	if gS != 0 {
		goto f5
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	if nT != 0 {
		nU = nT
		goto aP
	}
	uY = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if uY != 0 {
		b4 = 8
		goto j
	}
	goto f4
f5:
	uS = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	if uS != 0 {
		goto f6
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	if nS != 0 {
		nU = nS
		goto aP
	}
	uW = *(*int32)(unsafe.Add(a, uint32(gS)))
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	b4 = uX
	goto j
f6:
	nR = *(*int32)(unsafe.Add(a, uint32(nL)+776))
	uT = *(*int32)(unsafe.Add(a, uint32(nR)+252))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(nR)+112))
	b4 = uU + uV
	goto j
f7:
	m.StepsLeft = b - 1
	Q = Fn4915(m, ac)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto f8
	}
f9:
	goto aN
f1:
	m.StepsLeft = b - 1
	u7 = Fn3515(m, ao+16, 1)
	a = m.M
	b = m.StepsLeft
	if u7 == 0 {
		goto f7
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	nX = u8
	goto f2
f8:
	m.StepsLeft = b - 1
	Fn2610(m, Q)
	a = m.M
	b = m.StepsLeft
	nY = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	if nY != 0 {
		goto ga
	}
gb:
	nZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	if nZ != 0 {
		goto gc
	}
gd:
	n0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if n0 != 0 {
		goto ge
	}
gf:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn2133(m, nY)
	a = m.M
	b = m.StepsLeft
	goto gb
gc:
	m.StepsLeft = b - 1
	Fn2133(m, nZ)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn2133(m, n0)
	a = m.M
	b = m.StepsLeft
	goto gf
fW:
	vb = *(*int32)(unsafe.Add(a, uint32(du)+4))
	n1 = vb
	goto fX
fY:
	vc = *(*int32)(unsafe.Add(a, uint32(gT)+792))
	*(*int32)(unsafe.Add(a, uint32(gT)+792)) = vc - 1
	goto fZ
f0:
	ve = *(*int32)(unsafe.Add(a, uint32(P)+28))
	vf = *(*int32)(unsafe.Add(a, uint32(P)+32))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vf
	n3 = *(*int32)(unsafe.Add(a, uint32(gR)+776))
	vg = *(*int32)(unsafe.Add(a, uint32(n3+472)))
	if uint32(vg) <= 100 {
		q = O
		cc = gH
		cd = gI
		y = P
		af = gJ
		ig = gK
		ih = gL
		ii = gM
		ce = gN
		ij = gO
		cf = gP
		dU = gQ
		goto bl
	}
	h = O
	jf = n3
	aw = gH
	ax = gI
	j = P
	ay = gJ
	az = gK
	aA = gL
	K = gM
	aB = gN
	ah = gO
	aC = gP
	aD = gQ
	aE = gR
	goto bs
A:
	g2 = g1
	goto bi
z:
	gY = R + 4
gg:
	a0++
	if a0&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	vj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(gY))), base.Ui32(gZ), base.Ui32(gW)))
	if gZ != vj {
		goto gg
	}
	g0 = 0
	if base.B2i32(n5 == g0)|base.B2i32(n4 == g0) == g0 {
		goto gh
	}
gi:
	dy = 0
	if base.B2i32(vh == dy)&base.B2i32(dy <= gZ) != 0 {
		g1 = dy
		goto A
	}
	vk = base.AtomicNotify(m, gY, int32(0), int32(1))
	g1 = dy
	goto A
W:
	if n4 != 0 {
		goto gj
	}
gk:
	n9 = n7 << 1 & (dw << 29) >> 31 & 2147483647
	oa = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(oa))) = gV
	if gV == n6+124 {
		gW = n9
		gX = dx
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(gV-4))) = oa
	gW = n9
	gX = dx
	goto z
gj:
	*(*int32)(unsafe.Add(a, uint32(dx)+80)) = R + 16
	goto gk
gh:
	*(*int32)(unsafe.Add(a, uint32(gX)+80)) = 0
	goto gi
bj:
	ob = 0
	oc = ob
	g3 = ob
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	vn = *(*int32)(unsafe.Add(a, uint32(vm+g3)))
	vo = *(*int32)(unsafe.Add(a, _consts[28]))
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+324))
	m.StepsLeft = b - 1
	m.T0[vp].(func(*base.Module, int32))(m, vn)
	a = m.M
	b = m.StepsLeft
	od = oc + 1
	vq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(od) < uint32(vq) {
		oc = od
		g3 = g3 + 4
		goto gl
	}
	goto bk
bc:
	oi = 0
	goto bd
bf:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bg
a3:
	on = 0
	goto a4
a6:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto a7
a:
	*(*uint8)(unsafe.Add(a, uint32(g9)+838)) = uint8(ha)
	pS = aX
	pT = e
	goto U
aQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = pN
	xH = m.G0
	pO = 16
	hU = xH - pO
	m.G0 = hU
	*(*int32)(unsafe.Add(a, uint32(hU)+12)) = e
	pP = 0
	m.StepsLeft = b - 1
	xI = Fn6547(m, c, 1, 78, pP, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = hU + pO
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = pP
	hV = c + 1104
	xJ = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if hV == xJ {
		goto gm
	}
gn:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hX = c + 1128
	xK = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if hX == xK {
		goto gp
	}
gq:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = dM
	if hT == dM {
		aX = dM
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, hT)
	a = m.M
	b = m.StepsLeft
	aX = dM
	goto a
aR:
	pN = 25487470
	hT = pM
	goto aQ
aS:
	pM = 0
	goto aR
gr:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	wG = m.G0
	d = wG - 96
	m.G0 = d
	pe = *(*int32)(unsafe.Add(a, uint32(c)+112))
	wH = *(*int32)(unsafe.Add(a, uint32(pe)+360))
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(pe)+360)) = pf
	wI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d + 32
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = pf
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c + 52
	ht = c + 12
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ht
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = wH
	pg = *(*int32)(unsafe.Add(a, uint32(c)+1100))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = pg
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = wI
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = wJ
	if 2 <= pg {
		goto gt
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 0
	hy = c + 1104
	wN = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if hy == wN {
		goto gv
	}
gw:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hA = c + 1128
	wO = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if hA == wO {
		goto gx
	}
gy:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = pl
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = pl
	wP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pm = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pm
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = wP
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 128
	wQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(wQ)
	pn = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if pn != 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	or = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	os = 1
	ot = (oq - os) & 1073741823
	ou = ot + os
	ov = 3
	ow = ou & ov
	ox = 0
	if uint32(ov) <= uint32(ot) {
		goto gA
	}
	oD = ox
	oE = or
gB:
	oF = oD
	oG = ow
	hc = oE
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vY = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.StepsLeft = b - 1
	vZ = m.T0[vY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	oH = 1
	oI = vZ ^ oH | oF
	oJ = oG - oH
	if oJ != 0 {
		oF = oI
		oG = oJ
		hc = hc + 4
		goto gC
	}
	oK = oI
gD:
	if oK&1 != 0 {
		goto gs
	}
	goto a9
gA:
	oy = ox
	oz = ou & 2147483644
	aU = or
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	vR = m.T0[vQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	oA = 4
	vS = *(*int32)(unsafe.Add(a, uint32(aU+oA)))
	m.StepsLeft = b - 1
	vT = m.T0[vS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	vU = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	vV = m.T0[vU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	vW = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	m.StepsLeft = b - 1
	vX = m.T0[vW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	hb = vX&(vV&(vR&vT)) ^ 1 | oy
	oB = aU + 16
	oC = oz - oA
	if oC != 0 {
		oy = hb
		oz = oC
		aU = oB
		goto gE
	}
	if ow == 0 {
		oK = hb
		goto gD
	}
	oD = hb
	oE = oB
	goto gB
gF:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 25432296
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+396)))
	if 3 <= uint32(wD) {
		goto w
	}
	wE = *(*int32)(unsafe.Add(a, uint32(e)+136))
	wF = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(wE))) = wF
	aX = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 25432296
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+396)))
	if 3 <= uint32(wA) {
		goto w
	}
	wB = *(*int32)(unsafe.Add(a, uint32(e)+136))
	wC = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wC
	aX = hd
	goto a
gG:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if oN != 0 {
		goto gH
	}
	oO = 0
gI:
	if 3 <= uint32(hi) {
		goto gr
	}
	wa = *(*int32)(unsafe.Add(a, uint32(e)+44))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	if oO != wb {
		goto b
	}
	b5 = e + 8
	wc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if wc == 1 {
		goto gJ
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b5)+48))
	if wf == 0 {
		goto gK
	}
	wh = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	hj = *(*int32)(unsafe.Add(a, uint32(wh)+12))
	oP = hj & 3
	if 2 <= uint32(oP) {
		goto gL
	}
	hl = hj & -4
	wl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hl)))))
	if wl&1 != 0 {
		goto gM
	}
	dF = hl
gN:
	wn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dF)))))
	if wn&1 != 0 {
		goto gO
	}
	oQ = dF
gP:
	wp = *(*int32)(unsafe.Add(a, uint32(oQ+32)))
	oR = wp
gQ:
	H = oR
N:
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+45)))
	if wq&8 == 0 {
		goto b
	}
	oS = H & -1048576
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+32))
	wr = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	if wr != 4 {
		goto O
	}
	oU = oS - -64
	ws = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oU+int32(uint32(H)>>6)&16380-256)))))
	oV = int32(uint32(H) >> 3)
	if int32(uint32(ws)>>(uint(oV)%32))&1 != 0 {
		goto O
	}
	oW = 1
	oX = oV&131071 + oW
	wt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oU+int32(uint32(oX)>>3)&32764-256)))))
	if int32(uint32(wt)>>(uint(oX)%32))&oW != 0 {
		goto O
	}
	pd = 0
gR:
	if pd == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	wz = Fn2483(m, c)
	a = m.M
	b = m.StepsLeft
	if wz == 0 {
		goto gF
	}
	goto b
V:
	goto gG
gH:
	v9 = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = v9
	goto gI
gJ:
	wd = *(*int32)(unsafe.Add(a, uint32(b5)+24))
	we = *(*int32)(unsafe.Add(a, uint32(wd)+8))
	H = we
	goto N
gK:
	wg = *(*int32)(unsafe.Add(a, uint32(b5)+360))
	H = wg
	goto N
gS:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	if oP == 3 {
		goto gS
	}
	hk = hj & -4
	wi = 0
	wj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hk)))))
	if wj&1 == wi {
		oR = hk
		goto gQ
	}
	wk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hk)))))
	H = wk & -8
	goto N
gM:
	wm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hl)))))
	dF = wm & -8
	goto gN
gO:
	wo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dF)))))
	oQ = wo & -8
	goto gP
O:
	oY = *(*int32)(unsafe.Add(a, uint32(oT)+1324))
	b6 = *(*int32)(unsafe.Add(a, uint32(oY)+48))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(oY)+40)))
	o0 = 32 - oZ
	if b6 != 0 {
		goto gT
	}
	o1 = 0
gU:
	hm = b6 + o1<<2
	o2 = -2
	o3 = H * -480352335
	if uint32(o3) <= 1 {
		goto gV
	}
	dG = o3 & o2
gW:
	hn = int32(uint32(dG) >> (uint(oZ) % 32))
	ho = hm + hn<<3
	o4 = *(*int32)(unsafe.Add(a, uint32(b6+hn<<2)))
	if o4 == 0 {
		b7 = ho
		goto t
	}
	if dG == o4&-2 {
		goto gX
	}
gY:
	o5 = -1
	o6 = int32(int64(o5<<(uint(o0)%32)) ^ int64(o5))
	hp = o6 & (hn + 1)
	o7 = hm + hp<<3
	o8 = *(*int32)(unsafe.Add(a, uint32(b6+hp<<2)))
	if o8 == 0 {
		b7 = o7
		goto t
	}
	hq = o7
	o9 = hp
	hr = 2
	pa = o8
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == pa&-2 {
		goto g0
	}
g1:
	hs = (o9 + hr) & o6
	pb = hm + hs<<3
	pc = *(*int32)(unsafe.Add(a, uint32(b6+hs<<2)))
	if pc != 0 {
		hq = pb
		o9 = hs
		hr = hr + 1
		pa = pc
		goto gZ
	}
	b7 = pb
t:
	ww = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(ww+16)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+4))
	pd = base.B2i32(wy != 0)
	goto gR
gT:
	o1 = int32(1) << (uint(o0) % 32)
	goto gU
gV:
	dG = o2
	goto gW
gX:
	wu = *(*int32)(unsafe.Add(a, uint32(ho)))
	if wu == H {
		b7 = ho
		goto t
	}
	goto gY
g0:
	wv = *(*int32)(unsafe.Add(a, uint32(hq)))
	if wv == H {
		b7 = hq
		goto t
	}
	goto g1
g2:
	if b9 == 0 {
		goto aS
	}
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if xp&16 != 0 {
		aV = b9
		goto aT
	}
	m.StepsLeft = b - 1
	pB = Fn5955(m, b9, c)
	a = m.M
	b = m.StepsLeft
	if pB != 0 {
		aV = pB
		goto aT
	}
	ca = 0
aU:
	if ca != 0 {
		pN = ca
		hT = ca
		goto aQ
	}
	xE = *(*int32)(unsafe.Add(a, uint32(c)+1100))
	if xE < 2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 0
	hP = c + 1104
	xF = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if hP == xF {
		goto g3
	}
g4:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hR = c + 1128
	xG = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if hR == xG {
		goto g5
	}
g6:
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = pL
	pM = pL
	goto aR
gt:
	hu = c + 1104
	wK = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if hu == wK {
		goto g7
	}
g8:
	yn = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = yn
	hw = c + 1128
	wL = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if hw == wL {
		goto g9
	}
ha:
	wM = *(*int32)(unsafe.Add(a, uint32(c)+1140))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = wM
	goto gu
g7:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = hv + 3936
	ph = *(*int32)(unsafe.Add(a, uint32(hv)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = ph
	*(*int32)(unsafe.Add(a, uint32(ph))) = hu
	*(*int32)(unsafe.Add(a, uint32(hv)+3940)) = hu
	goto g8
g9:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = hx + 3816
	pi = *(*int32)(unsafe.Add(a, uint32(hx)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = pi
	*(*int32)(unsafe.Add(a, uint32(pi))) = hw
	*(*int32)(unsafe.Add(a, uint32(hx)+3820)) = hw
	goto ha
gv:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = hz + 3936
	pj = *(*int32)(unsafe.Add(a, uint32(hz)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = pj
	*(*int32)(unsafe.Add(a, uint32(pj))) = hy
	*(*int32)(unsafe.Add(a, uint32(hz)+3940)) = hy
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = hB + 3816
	pk = *(*int32)(unsafe.Add(a, uint32(hB)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = pk
	*(*int32)(unsafe.Add(a, uint32(pk))) = hA
	*(*int32)(unsafe.Add(a, uint32(hB)+3820)) = hA
	goto gy
gz:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ht
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = pm
	po = pn + 664
	pp = d + 92
	wR = m.G0
	b8 = wR - 16
	m.G0 = b8
	pq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if pq != 0 {
		goto hb
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	if dH != 0 {
		goto hd
	}
he:
	w0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	w1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if uint32(pu) < 2 {
		goto P
	}
	if pu != 2 {
		goto w
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if hE == 0 {
		goto P
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	pv = 1
	w3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hE)+4)), base.Ui32(pv)))
	if w3 != pv {
		goto P
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(w2)+112))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+348))
	m.StepsLeft = b - 1
	m.T0[w5].(func(*base.Module, int32))(m, hE)
	a = m.M
	b = m.StepsLeft
P:
	if dH != 0 {
		goto hf
	}
	b9 = 0
hg:
	xd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xe
	xf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+112))
	xh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(xg)+360)) = xh
	S = *(*int32)(unsafe.Add(a, uint32(d)+24))
	xi = *(*int32)(unsafe.Add(a, uint32(S)+1100))
	if 1 < xi {
		goto u
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if hF == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S)+1100)) = hF
	if hF < 2 {
		goto u
	}
	hG = S + 1104
	xj = *(*int32)(unsafe.Add(a, uint32(S)+1104))
	if hG == xj {
		goto hh
	}
hi:
	yo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(S)+1120)) = yo
	pz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if pz == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	xk = *(*int32)(unsafe.Add(a, uint32(aq)+1128))
	hI = aq + 1128
	if xk == hI {
		goto hj
	}
hk:
	*(*int32)(unsafe.Add(a, uint32(aq)+1140)) = pz
u:
	xl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	xm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xm
	xn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	xo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xo
	m.G0 = d + 96
	goto g2
hb:
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(po)+72)))
	if wS != 0 {
		goto Q
	}
	wT = *(*int32)(unsafe.Add(a, uint32(c)+1100))
	if 1 < wT {
		goto Q
	}
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if pr == 0 {
		goto Q
	}
	wU = *(*int32)(unsafe.Add(a, uint32(pr+56)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+8))
	if wV != 0 {
		goto hl
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(pp))) = 0
	dH = 1
aV:
	m.G0 = b8 + 16
	goto hc
hl:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = hC
	if hC != 0 {
		goto hm
	}
hn:
	m.StepsLeft = b - 1
	pt = Fn5648(m, po, c, pp, d+68, 8637760)
	a = m.M
	b = m.StepsLeft
	hD = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if hD == 0 {
		dH = pt
		goto aV
	}
	wW = 8
	wX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hD)+8))))
	wY = wX - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hD)+8)), uint32(wY))
	dH = pt
	goto aV
hm:
	ps = 0
	m.StepsLeft = b - 1
	Fn1154(m, hC, 8485822, ps, b8+12, 13, ps)
	a = m.M
	b = m.StepsLeft
	goto hn
hd:
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = wZ
	goto he
hf:
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 68
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = pw
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = w6
	w7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+296))
	m.StepsLeft = b - 1
	w9 = Fn5629(m, c, w8, d+12, d+76)
	a = m.M
	b = m.StepsLeft
	xa = *(*int32)(unsafe.Add(a, uint32(d)+76))
	xb = *(*int32)(unsafe.Add(a, uint32(d)+68))
	xc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xc
	if w9 != 0 {
		goto ho
	}
	px = pw
hp:
	b9 = px
	goto hg
ho:
	px = xa
	goto hp
hh:
	*(*int64)(unsafe.Add(a, uint32(S)+1120)) = -523986010112
	hH = *(*int32)(unsafe.Add(a, uint32(S)+112))
	*(*int32)(unsafe.Add(a, uint32(S)+1104)) = hH + 3936
	py = *(*int32)(unsafe.Add(a, uint32(hH)+3940))
	*(*int32)(unsafe.Add(a, uint32(S)+1108)) = py
	*(*int32)(unsafe.Add(a, uint32(py))) = hG
	*(*int32)(unsafe.Add(a, uint32(hH)+3940)) = hG
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(aq)+1140)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	*(*int32)(unsafe.Add(a, uint32(aq)+1128)) = hJ + 3816
	pA = *(*int32)(unsafe.Add(a, uint32(hJ)+3820))
	*(*int32)(unsafe.Add(a, uint32(aq)+1132)) = pA
	*(*int32)(unsafe.Add(a, uint32(pA))) = hI
	*(*int32)(unsafe.Add(a, uint32(hJ)+3820)) = hI
	goto hk
aT:
	hK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	pC = hK + 1
	if !(0 <= pC) {
		xC = *(*int32)(unsafe.Add(a, uint32(c)+160))
		pI = 1
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = xC + pI
		m.StepsLeft = b - 1
		Fn1069(m, c, 129, 0)
		a = m.M
		b = m.StepsLeft
		xD = *(*int32)(unsafe.Add(a, uint32(c)+160))
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = xD - pI
		ca = 0
		goto aU
	}
	dI = pC << 1
	m.StepsLeft = b - 1
	pD = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	if pD == 0 {
		goto hq
	}
	aW = pD
	ar = hK
hr:
	xz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if pE&64 != 0 {
		goto hs
	}
	dK = xz
ht:
	if pE&1024 == 0 {
		goto hu
	}
	if dK != 0 {
		goto hv
	}
	dL = 1
hw:
	if uint32(ar) <= 15 {
		goto hx
	}
	m.StepsLeft = b - 1
	Fn316(m, dL, ar, aW, ar)
	a = m.M
	b = m.StepsLeft
v:
	xB = 0
	*(*uint16)(unsafe.Add(a, uint32(aW+hK<<1))) = uint16(xB)
	pH = aW
hy:
	ca = pH
	goto aU
hq:
	hL = 0
	xq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr+172)))
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+112))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+968))
	if xu != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn3511(m, xq+832)
	a = m.M
	b = m.StepsLeft
	switch hL {
	case 0:
		goto hz
	case 1:
		goto hA
	case 2:
		goto hB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	if hM == 0 {
		pH = hL
		goto hy
	}
	xy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = hM
	ar = xy
	goto hr
aW:
	goto hC
R:
	hM = 0
	goto aW
S:
	if dJ != 0 {
		hM = dJ
		goto aW
	}
	if c == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn6684(m, c)
	a = m.M
	b = m.StepsLeft
	goto R
hz:
	m.StepsLeft = b - 1
	xx = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	dJ = xx
	goto S
hB:
	m.StepsLeft = b - 1
	xw = Fn1064(m, hL, dI)
	a = m.M
	b = m.StepsLeft
	dJ = xw
	goto S
hA:
	m.StepsLeft = b - 1
	xv = Fn1063(m, dI, 1)
	a = m.M
	b = m.StepsLeft
	dJ = xv
	goto S
hs:
	dK = aV + 8
	goto ht
hu:
	pF = ar << 1
	if pF == 0 {
		goto v
	}
	base.MemoryCopy(m, aW, dK, pF)
	goto v
hv:
	dL = dK
	goto hw
hx:
	if ar == 0 {
		goto v
	}
	hN = dL
	hO = aW
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	*(*uint16)(unsafe.Add(a, uint32(hO))) = uint16(xA)
	pG = hN + 1
	if uint32(pG) < uint32(dL+ar) {
		hN = pG
		hO = hO + 2
		goto hD
	}
	goto v
g3:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = hQ + 3936
	pJ = *(*int32)(unsafe.Add(a, uint32(hQ)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = pJ
	*(*int32)(unsafe.Add(a, uint32(pJ))) = hP
	*(*int32)(unsafe.Add(a, uint32(hQ)+3940)) = hP
	goto g4
g5:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = hS + 3816
	pK = *(*int32)(unsafe.Add(a, uint32(hS)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = pK
	*(*int32)(unsafe.Add(a, uint32(pK))) = hR
	*(*int32)(unsafe.Add(a, uint32(hS)+3820)) = hR
	goto g6
gm:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	hW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = hW + 3936
	pQ = *(*int32)(unsafe.Add(a, uint32(hW)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = pQ
	*(*int32)(unsafe.Add(a, uint32(pQ))) = hV
	*(*int32)(unsafe.Add(a, uint32(hW)+3940)) = hV
	goto gn
gp:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = hY + 3816
	pR = *(*int32)(unsafe.Add(a, uint32(hY)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = pR
	*(*int32)(unsafe.Add(a, uint32(pR))) = hX
	*(*int32)(unsafe.Add(a, uint32(hY)+3820)) = hX
	goto gq
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fL, ng, l, b8, nh, fM, fN, ni, c, fO, nj, fP, bb, nk, nl, fQ int32
	var nm, fR, c9, fS, as, b9, nn, da, fT, fU, ca, no, db, np, nq, f int32
	var B, nr, fV, cb, d, ns, fW, cc, nt, dc, nu, at, nv, nw, nx, ny int32
	var J, q, ak, bc, nz, fX, nA, dd, nB, aV, nC, fY, nD, nE, cd, bd int32
	var fZ, nF, f0, nG, nH, de, nI, nJ, nK, df, nL, au, nM, nN, nO, nP int32
	var x, r, aW, av, nQ, f1, nR, dg, nS, aX, nT, f2, nU, nV, be, f3 int32
	var nW, f4, nX, nY, dh, nZ, n0, n1, di, n2, aw, n3, n4, n5, n6, K int32
	var s, al, bf, n7, f5, n8, dj, n9, aY, oa, f6, ob, oc, ce, bg, f7 int32
	var od, f8, oe, of, dk, og, oh, dl, f9, oi, oj, ok, ol, y, aZ, t int32
	var a0, a1, om, ga, cf, dm, on, oo, gb, op, dn, oq, gc, L, gd, or int32
	var do, os, ot, ou, ax, dp, dq, a2, cg, ov, ge, ch, ow, ox, az, oy int32
	var dr, oz, a3, oA, gf, oB, oC, gg, bh, gh, oD, oE, oF, oG, oH, ci int32
	var ds, cj, dt, ck, z, du, dv, gi, gj, gk, oI, bi, gl, gm, oJ, oK int32
	var oL, oM, gn, gp, oN, oO, gq, oP, dw, oQ, gr, dx, gs, oR, oS, gt int32
	var gu, oT, oU, bj, cl, oV, gv, cm, dy, dz, g, dA, dB, gw, gx, gy int32
	var oW, bk, gz, gA, oX, oY, oZ, o0, gB, gC, o1, o2, gD, o3, dC, o4 int32
	var gE, dD, gF, o5, o6, gG, gH, o7, o8, bl, gI, gJ, gK, o9, bm, gL int32
	var gM, pa, pb, pc, pd, gN, gO, pe, pf, gP, pg, dE, ph, gQ, dF, gR int32
	var pi, pj, gS, gT, pk, pl, bn, dG, gU, gV, dH, C, dI, dJ, gW, gX int32
	var gY, pm, bo, gZ, g0, pn, po, pp, pq, g1, g2, pr, ps, g3, pt, dK int32
	var pu, g4, dL, g5, pv, pw, g6, g7, px, py, bp, g8, g9, pz, pA, pB int32
	var pC, bq, pD, ha, hb, pE, hc, pF, pG, pH, u, pI, hd, he, hf, hg int32
	var pJ, dM, pK, pL, pM, ai, dN, dO, br, hh, cn, pN, hi, hj, co, pO int32
	var pP, aA, pQ, dP, pR, a4, pS, hk, pT, pU, hl, bs, hm, pV, pW, pX int32
	var pY, pZ, cp, dQ, cq, dR, cr, A, dS, dT, hn, ho, hp, p0, bt, hq int32
	var hr, p1, p2, p3, p4, hs, ht, p5, p6, hu, p7, dU, p8, hv, dV, hw int32
	var p9, qa, hx, hy, qb, qc, bu, cs, qd, hz, hA, ct, dW, dX, h, dY int32
	var dZ, hB, hC, hD, qe, bv, hE, hF, qf, qg, qh, qi, hG, hH, qj, qk int32
	var hI, ql, d0, qm, hJ, d1, hK, qn, qo, hL, hM, qp, qq, bw, P, hN int32
	var aB, qr, qs, qt, qu, hO, qv, qw, qx, qy, qz, hP, d2, cu, hQ, hR int32
	var hS, d3, d4, qA, hT, d5, d6, hU, hV, d7, D, d8, d9, hW, hX, hY int32
	var qB, bx, hZ, h0, qC, qD, qE, qF, h1, h2, qG, qH, h3, qI, ea, qJ int32
	var h4, eb, h5, qK, qL, h6, h7, qM, qN, by, h8, h9, qO, qP, qQ, qR int32
	var bz, qS, ia, ib, qT, ic, qU, qV, qW, v, qX, id, ie, ig, ih, qY int32
	var ec, qZ, q0, q1, ay, ed, ee, a5, cv, q2, ii, cw, q3, q4, aC, q5 int32
	var ef, q6, a6, q7, ij, q8, q9, ik, bA, il, ra, rb, rc, rd, re, aD int32
	var eg, cx, im, cy, N, bB, in, Q, io, aE, rf, rg, rh, ri, ip, rj int32
	var rk, rl, rm, rn, iq, eh, cz, ir, is, it, ei, ej, ro, iu, ek, cA int32
	var rp, iv, cB, iw, el, i, bC, ix, R, iy, aF, rq, rr, rs, rt, iz int32
	var ru, rv, rw, rx, ry, iA, em, cC, iB, iC, iD, en, eo, rz, iE, ep int32
	var iF, iG, iH, rA, bD, iI, iJ, rB, rC, rD, rE, iK, iL, rF, rG, iM int32
	var rH, eq, rI, iN, er, iO, rJ, rK, iP, iQ, rL, rM, bE, es, iR, iS int32
	var iT, S, bF, iU, T, iV, aG, rN, rO, rP, rQ, iW, rR, rS, rT, rU int32
	var rV, iX, et, cD, iY, iZ, i0, eu, ev, rW, i1, ew, i2, i3, rX, rY int32
	var rZ, r0, bG, r1, i4, i5, r2, i6, r3, r4, r5, w, r6, i7, i8, i9 int32
	var ex, ey, ja, r7, r8, aj, ez, bH, cE, jb, r9, jc, jd, cF, sa, sb int32
	var aH, je, eA, sc, sd, jf, se, eB, sf, aI, eC, cG, jg, cH, O, bI int32
	var jh, U, ji, aJ, sg, sh, si, sj, jj, sk, sl, sm, sn, so, jk, eD int32
	var cI, jl, jm, jn, eE, eF, sp, jo, eG, cJ, sq, jp, jq, cK, jr, eH int32
	var o, bJ, js, V, jt, aK, sr, ss, st, su, ju, sv, sw, sx, sy, sz int32
	var jv, eI, cL, jw, jx, jy, eJ, eK, sA, jz, eL, W, jA, aL, sB, sC int32
	var sD, sE, jB, sF, sG, sH, sI, sJ, jC, eM, cM, jD, jE, jF, eN, eO int32
	var sK, jG, eP, eQ, jH, jI, jJ, X, bK, jK, Y, jL, aM, sL, sM, sN int32
	var sO, jM, sP, sQ, sR, sS, sT, jN, eR, cN, jO, jP, jQ, eS, eT, sU int32
	var jR, eU, jS, jT, sV, sW, sX, sY, bL, sZ, jU, jV, s0, jW, s1, s2 int32
	var s3, E, s4, jX, jY, jZ, a7, cO, j0, j1, j2, cP, s5, eV, s6, j3 int32
	var s7, aN, eW, s8, s9, j4, ta, j5, j6, eX, tb, Z, bM, bN, cQ, eY int32
	var bO, tc, j7, j8, cR, td, te, tf, j9, tg, th, ti, ka, tj, tk, kb int32
	var kc, eZ, kd, aa, ab, ke, aO, tl, tm, tn, to, kf, tp, tq, tr, ts int32
	var tt, kg, e0, cS, kh, ki, kj, e1, e2, tu, kk, e3, kl, km, cT, tv int32
	var tw, tx, kn, ty, tz, tA, ko, tB, tC, e4, kp, tD, ac, ad, kq, aP int32
	var tE, tF, tG, tH, kr, tI, tJ, tK, tL, tM, ks, e5, cU, kt, ku, kv int32
	var e6, e7, tN, kw, e8, kx, ky, tO, tP, tQ, tR, bP, tS, kz, kA, tT int32
	var kB, tU, tV, tW, p, tX, kC, kD, kE, e9, cV, kF, kG, kH, cW, tY int32
	var fa, tZ, kI, t0, aQ, t1, fb, t2, a8, t3, kJ, t4, t5, bQ, bR, kK int32
	var t6, kL, t7, t8, kM, t9, ua, am, an, fc, bS, ub, kN, kO, cX, uc int32
	var ud, ue, kP, uf, ug, uh, kQ, ui, uj, kR, kS, fd, kT, F, kU, kV int32
	var kW, uk, bT, kX, kY, ul, um, un, uo, kZ, k0, up, uq, k1, ur, fe int32
	var us, k2, ff, k3, ut, uu, k4, k5, uv, uw, bU, k6, k7, cY, ux, uy int32
	var uz, k8, uA, uB, uC, k9, uD, uE, fg, la, uF, G, lb, lc, ld, uG int32
	var bV, le, lf, uH, uI, uJ, uK, lg, lh, uL, uM, li, uN, fh, uO, lj int32
	var fi, lk, uP, uQ, ll, lm, uR, uS, bW, ln, lo, uT, uU, uV, uW, bX int32
	var uX, lp, lq, uY, lr, uZ, u0, u1, n, u2, ls, lt, lu, fj, cZ, lv int32
	var lw, lx, c0, u3, fk, u4, ly, u5, aR, u6, fl, u7, a9, u8, lz, u9 int32
	var va, bY, bZ, lA, vb, lB, vc, vd, lC, ve, vf, ao, ap, c1, fm, fn int32
	var c2, vg, fo, vh, lD, vi, vj, vk, lE, vl, vm, lF, vn, vo, vp, lG int32
	var vq, vr, lH, lI, fp, lJ, ae, af, lK, aS, vs, vt, vu, vv, lL, vw int32
	var vx, vy, vz, vA, lM, fq, c3, lN, lO, lP, fr, fs, vB, lQ, ft, fu int32
	var vC, vD, lR, vE, vF, vG, lS, vH, lT, vI, vJ, vK, lU, vL, vM, lV int32
	var lW, vN, ag, ah, lX, aT, vO, vP, vQ, vR, lY, vS, vT, vU, vV, vW int32
	var lZ, fv, c4, l3, l4, l5, fw, fx, vX, l6, fy, l7, l8, vY, vZ, v0 int32
	var v1, b0, v2, l9, ma, v3, mb, v4, v5, v6, j, v7, mc, md, me, fz int32
	var c5, mf, mg, mh, c6, v8, fA, v9, mi, wa, aU, wb, fB, wc, ba, wd int32
	var mj, we, wf, b1, b2, mk, wg, ml, wh, wi, mm, wj, wk, aq, ar, fC int32
	var fD, c7, wl, fE, wm, mn, wn, wo, wp, mo, wq, wr, mp, ws, wt, wu int32
	var mq, wv, ww, mr, ms, fF, mt, H, mu, mv, mw, wx, b3, mx, my, wy int32
	var wz, wA, wB, mz, mA, wC, wD, mB, wE, fG, wF, mC, fH, mD, wG, wH int32
	var mE, mF, wI, wJ, b4, fI, wK, wL, mG, wM, wN, wO, mH, wP, mI, wQ int32
	var wR, wS, mJ, wT, wU, mK, mL, wV, I, mM, mN, mO, wW, b5, mP, mQ int32
	var wX, wY, wZ, w0, mR, mS, w1, w2, mT, w3, fJ, w4, mU, fK, mV, w5 int32
	var w6, mW, mX, w7, w8, b6, mY, mZ, w9, xa, xb, xc, b7, xd, m0, m1 int32
	var xe, m2, xf, xg, xh, k, xi, m3, m4, m5, e, xj, xk, xl, xm, m6 int32
	var m7, m8, xn, xo, m9, na, nb, c8, xp, xq, xr, xs, xt, xu int32
	var xv, xw, xx, nc, nd, ne, nf int64
	_, _, _, _ = s5, tY, u3, v8
	fL = 0
	ng = m.G0
	l = ng - 48
	m.G0 = l
	if l1 != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	xv = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(l)+44)) = uint32(xv)
	b8 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = b8
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fM = l + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fM
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = nh
	if l1 == 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = b8
	xw = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(l)+32)) = uint32(xw)
	fN = l + 24
	*(*int32)(unsafe.Add(a, uint32(b8))) = fN
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = fM
	if uint32(l1) <= 2 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b8
	xx = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*uint32)(unsafe.Add(a, uint32(l)+20)) = uint32(xx)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fN
	ni = m.G0
	c = ni - 160
	m.G0 = c
	fO = l + 32
	nj = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l+44)))
	nk = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if uint32(fP) <= uint32(nk) {
		goto bb
	}
	c8 = bb
bc:
	m.G0 = c + 160
	if c8 != 0 {
		goto bd
	}
be:
	xp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	xq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	xs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xs
	xt = *(*int32)(unsafe.Add(a, uint32(l)+36))
	xu = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xu
	m.G0 = l + 48
	m.StepsLeft = b
	return base.B2i32(c8 != 0)
V:
	goto ba
bb:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if nl&16 != 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	fR = Fn5955(m, bb, l0)
	a = m.M
	b = m.StepsLeft
	c9 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c9
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fS
	if fR != 0 {
		as = c9
		goto W
	}
	m9 = 0
	na = fS
	nb = c9
bg:
	*(*int32)(unsafe.Add(a, uint32(nb))) = na
	c8 = m9
	goto bc
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if nn&16 != 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	da = Fn5955(m, b9, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = da
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fT
	if da != 0 {
		fU = da
		goto X
	}
	m6 = 0
	m7 = fT
	m8 = as
bi:
	*(*int32)(unsafe.Add(a, uint32(m8))) = m7
	xn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m9 = m6
	na = xo
	nb = xn
	goto bg
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bb
	fQ = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fQ
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nm
	as = fQ
	goto W
X:
	ca = *(*int32)(unsafe.Add(a, uint32(fO)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if no&16 != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	db = Fn5955(m, ca, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = db
	np = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = np
	if db == 0 {
		goto bk
	}
	nq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = nq
	B = db
bl:
	nr = *(*int32)(unsafe.Add(a, uint32(f)))
	fV = 1024
	cb = nr & fV
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ns = *(*int32)(unsafe.Add(a, uint32(d)))
	fW = ns & fV
	if fP == 0 {
		goto bm
	}
	gc = 0
	m.StepsLeft = b - 1
	L = Fn2007(m, d, B, gc)
	a = m.M
	b = m.StepsLeft
	if fW == gc {
		goto bn
	}
	if cb == 0 {
		goto bo
	}
	ex = 0
	if L < ex {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	ey = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ey
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 | 1
	ja = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(ja)
	r7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r8&64 != 0 {
		goto bq
	}
	aj = r7
br:
	ez = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bH == 0 {
		cF = ex
		goto Y
	}
	cE = aj
	jb = bH
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if r9 == 36 {
		goto bt
	}
	jc = 1
	jd = jb - jc
	if jd != 0 {
		cE = cE + jc
		jb = jd
		goto bs
	}
	cF = ex
Y:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	sb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bH) < uint32(ez) {
		goto C
	}
	je = 0
	if uint32(aH) <= 1073741822 {
		goto bu
	}
bv:
	if l0 != 0 {
		goto bw
	}
bx:
	E = je
i:
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch s4 - 1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
		e = E
	}
a:
	xj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xk
	xl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	xm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m6 = e
	m7 = xm
	m8 = xl
	goto bi
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(as))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	fU = b9
	goto X
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(as))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	f = fU
	B = ca
	goto bl
bk:
	e = 0
	goto a
b:
	xi = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch xi - 1 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
		e = k
		goto a
	}
j:
	if q == 0 {
		goto D
	}
	if nv&64 != 0 {
		goto bC
	}
	fC = nw
bD:
	if aq == 0 {
		goto bE
	}
	fF = fC
	mt = q
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = c + 44
	mu = c + 48
	mv = 1
	mw = J + ak<<(uint(mv)%32)
	wx = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if wx != mv {
		fG = J
		goto Z
	}
	if ak == 0 {
		goto bG
	}
	b3 = J
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if uint32(mx) <= 255 {
		goto bI
	}
	m.StepsLeft = b - 1
	wE = Fn5134(m, H)
	a = m.M
	b = m.StepsLeft
	if wE != 0 {
		fG = b3
		goto Z
	}
	b4 = 0
p:
	if b4 == 0 {
		goto bJ
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	wK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if wK != 1 {
		goto aa
	}
	if uint32(fI) < 256 {
		goto bK
	}
	m.StepsLeft = b - 1
	wL = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if wL != 0 {
		goto aa
	}
	k = 0
	goto b
E:
	fz = 0
	c5 = q + 1
	if c5 == fz {
		goto ab
	}
	nf = base.I64_extend_i32_u(c5) * base.I64_extend_i32_u(ak)
	mf = base.I32_wrap_i64(int64(uint64(nf) >> 32))
	if mf != 0 {
		goto bL
	}
	mg = base.I32_wrap_i64(nf)
bM:
	if c5 != 0 {
		goto bN
	}
	mh = 0
bO:
	c6 = q + mh
	v8 = base.B2i32(uint32(c6) < uint32(q))
	if uint32(c6) < uint32(q) {
		goto ab
	}
	fA = 0
	if base.B2i32(mf != fA)&base.B2i32(c5 != fA) == fA {
		goto bP
	}
ab:
	if l0 != 0 {
		goto bQ
	}
bR:
	k = fz
	goto b
c:
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch v7 - 1 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
		e = j
		goto a
	}
k:
	c1 = x + aW
	if r == 0 {
		goto F
	}
	if nM&64 != 0 {
		goto bU
	}
	fm = nN
bV:
	if ao == 0 {
		goto bW
	}
	fp = fm
	lJ = r
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = c + 44
	af = c1 - x
	lK = c + 48
	aS = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	vs = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	if vs == 1 {
		goto bY
	}
	vy = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(vy-aS) < uint32(af) {
		goto bZ
	}
	lM = aS
b0:
	fq = lM + af
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fq
	if uint32(fq) < uint32(aS) {
		goto b1
	}
	if x != 0 {
		goto b2
	}
	c3 = 1
b3:
	lN = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if lN != 0 {
		goto b4
	}
	lO = 2
b5:
	lP = aS<<1 + lO
	if uint32(af) <= 15 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn315(m, c3, af, lP, fq-aS)
	a = m.M
	b = m.StepsLeft
G:
	ft = 1
ac:
	if ft == 0 {
		goto b7
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(fp))))
	vC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if vC != 1 {
		goto ad
	}
	if uint32(fu) < 256 {
		goto b8
	}
	m.StepsLeft = b - 1
	vD = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if vD != 0 {
		goto ad
	}
	j = 0
	goto c
H:
	fj = 0
	cZ = r + 1
	if cZ == fj {
		goto ae
	}
	ne = base.I64_extend_i32_u(cZ) * base.I64_extend_i32_u(aW)
	lv = base.I32_wrap_i64(int64(uint64(ne) >> 32))
	if lv != 0 {
		goto b9
	}
	lw = base.I32_wrap_i64(ne)
ca:
	if cZ != 0 {
		goto cb
	}
	lx = 0
cc:
	c0 = r + lx
	u3 = base.B2i32(uint32(c0) < uint32(r))
	if uint32(c0) < uint32(r) {
		goto ae
	}
	fk = 0
	if base.B2i32(lv != fk)&base.B2i32(cZ != fk) == fk {
		goto cd
	}
ae:
	if l0 != 0 {
		goto ce
	}
cf:
	j = fj
	goto c
d:
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch u2 - 1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
		e = n
		goto a
	}
l:
	if s == 0 {
		goto af
	}
	if n3&64 != 0 {
		goto ci
	}
	fc = n4
cj:
	if am == 0 {
		goto ck
	}
	fd = fc
	kT = s
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + 44
	kU = c + 48
	kV = 1
	kW = K + al<<(uint(kV)%32)
	uk = *(*int32)(unsafe.Add(a, uint32(F)+104))
	if uk != kV {
		fe = K
		goto ag
	}
	if al == 0 {
		goto cm
	}
	bT = K
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if uint32(kX) <= 255 {
		goto co
	}
	m.StepsLeft = b - 1
	ur = Fn5134(m, F)
	a = m.M
	b = m.StepsLeft
	if ur != 0 {
		fe = bT
		goto ag
	}
	bU = 0
q:
	if bU == 0 {
		goto cp
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ux = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if ux != 1 {
		goto cq
	}
	if cY == k7 {
		goto cr
	}
	k9 = cY
cs:
	uD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(k9+uD))) = uint8(k6)
ct:
	uE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = uE + fg
	la = kT - fg
	if la != 0 {
		fd = fd + fg
		kT = la
		goto cl
	}
af:
	if am == 0 {
		goto cu
	}
	G = c + 44
	lb = c + 48
	lc = 1
	ld = K + al<<(uint(lc)%32)
	uG = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if uG != lc {
		fh = K
		goto ah
	}
	if al == 0 {
		goto cv
	}
	bV = K
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	if uint32(le) <= 255 {
		goto cx
	}
	m.StepsLeft = b - 1
	uN = Fn5134(m, G)
	a = m.M
	b = m.StepsLeft
	if uN != 0 {
		fh = bV
		goto ah
	}
	bW = 0
r:
	if bW == 0 {
		n = 0
		goto d
	}
cy:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if ln == lo {
		goto cz
	}
	if 1073741823 <= uint32(ln-lo) {
		goto cA
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uZ == 1 {
		goto cB
	}
	m.StepsLeft = b - 1
	u1 = Fn5138(m, c+44, lr, 0)
	a = m.M
	b = m.StepsLeft
	n = u1
	goto d
I:
	e9 = 0
	cV = s + 1
	if cV == e9 {
		goto ai
	}
	nd = base.I64_extend_i32_u(cV) * base.I64_extend_i32_u(al)
	kF = base.I32_wrap_i64(int64(uint64(nd) >> 32))
	if kF != 0 {
		goto cC
	}
	kG = base.I32_wrap_i64(nd)
cD:
	if cV != 0 {
		goto cE
	}
	kH = 0
cF:
	cW = s + kH
	tY = base.B2i32(uint32(cW) < uint32(s))
	if uint32(cW) < uint32(s) {
		goto ai
	}
	fa = 0
	if base.B2i32(kF != fa)&base.B2i32(cV != fa) == fa {
		goto cG
	}
ai:
	if l0 != 0 {
		goto cH
	}
cI:
	n = e9
	goto d
e:
	tX = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch tX - 1 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
		e = p
		goto a
	}
s:
	cQ = y + a0
	if t == 0 {
		goto aj
	}
	if oi&64 != 0 {
		goto cL
	}
	eY = oj
cM:
	if bN == 0 {
		goto cN
	}
	eZ = eY
	kd = t
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = c + 44
	ab = cQ - y
	ke = c + 48
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	tl = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	if tl == 1 {
		goto cP
	}
	tr = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(tr-aO) < uint32(ab) {
		goto cQ
	}
	kg = aO
cR:
	e0 = kg + ab
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = e0
	if uint32(e0) < uint32(aO) {
		goto cS
	}
	if y != 0 {
		goto cT
	}
	cS = 1
cU:
	kh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if kh != 0 {
		goto cV
	}
	ki = 2
cW:
	kj = aO<<1 + ki
	if uint32(ab) <= 15 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn315(m, cS, ab, kj, e0-aO)
	a = m.M
	b = m.StepsLeft
J:
	e3 = 1
ak:
	if e3 == 0 {
		p = Z
		goto e
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	km = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	tv = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if tv != 1 {
		goto cY
	}
	if cT == km {
		goto cZ
	}
	ko = cT
c0:
	tB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(ko+tB))) = uint8(kl)
c1:
	tC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = tC + e4
	kp = kd - e4
	if kp != 0 {
		eZ = eZ + e4
		kd = kp
		goto cO
	}
aj:
	if bN == 0 {
		goto c2
	}
	ac = c + 44
	ad = cQ - y
	kq = c + 48
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	tE = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	if tE == 1 {
		goto c3
	}
	tK = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if uint32(tK-aP) < uint32(ad) {
		goto c4
	}
	ks = aP
c5:
	e5 = ks + ad
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = e5
	if uint32(e5) < uint32(aP) {
		goto c6
	}
	if y != 0 {
		goto c7
	}
	cU = 1
c8:
	kt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if kt != 0 {
		goto c9
	}
	ku = 2
da:
	kv = aP<<1 + ku
	if uint32(ad) <= 15 {
		goto db
	}
	m.StepsLeft = b - 1
	Fn315(m, cU, ad, kv, e5-aP)
	a = m.M
	b = m.StepsLeft
K:
	e8 = 1
al:
	if e8 != 0 {
		goto am
	}
	p = Z
	goto e
L:
	a7 = 0
	cO = t + 1
	if cO == a7 {
		goto an
	}
	nc = base.I64_extend_i32_u(cO) * base.I64_extend_i32_u(a0)
	j0 = base.I32_wrap_i64(int64(uint64(nc) >> 32))
	if j0 != 0 {
		goto dc
	}
	j1 = base.I32_wrap_i64(nc)
dd:
	if cO != 0 {
		goto de
	}
	j2 = 0
df:
	cP = t + j2
	s5 = base.B2i32(uint32(cP) < uint32(t))
	if uint32(cP) < uint32(t) {
		goto an
	}
	eV = 0
	if base.B2i32(j0 != eV)&base.B2i32(cO != eV) == eV {
		goto dg
	}
an:
	if l0 != 0 {
		goto dh
	}
di:
	p = a7
	goto e
bm:
	cc = l0 | 1
	if fW == 0 {
		goto dj
	}
	if cb == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	dl = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dl
	f9 = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(f9)
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	oj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ol&64 != 0 {
		goto dl
	}
	y = ok
dm:
	aZ = c + 48
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 == 0 {
		goto L
	}
	a1 = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(a1+y))))
	if om != 36 {
		goto do
	}
	if a1 == -1 {
		goto L
	}
	cf = 0
	if uint32(t) <= 1073741822 {
		goto dp
	}
dq:
	if l0 != 0 {
		goto dr
	}
ds:
	p = cf
	goto e
dj:
	if cb == 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	nK = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(nK)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	df = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = df
	m.StepsLeft = b - 1
	nL = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if nL == 0 {
		goto du
	}
	au = c + 48
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	nN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if nP&64 != 0 {
		goto dv
	}
	x = nO
dw:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW == 0 {
		goto H
	}
	av = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(av+x))))
	if nQ != 36 {
		goto dy
	}
	if av == -1 {
		goto H
	}
	if uint32(r) <= 1073741822 {
		goto dz
	}
dA:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aX != 0 {
		goto dB
	}
dC:
	j = 0
	goto c
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	nt = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(nt)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	dc = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dc
	m.StepsLeft = b - 1
	nu = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		goto dD
	}
	at = c + 48
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	nw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ny&64 != 0 {
		goto dE
	}
	J = nx
dF:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak == 0 {
		goto E
	}
	bc = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(bc+J))))
	if nz != 36 {
		goto dH
	}
	if bc == -2 {
		goto E
	}
	if uint32(q) <= 1073741822 {
		goto dI
	}
dJ:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aV != 0 {
		goto dK
	}
dL:
	k = 0
	goto b
dD:
	k = 0
	goto b
dE:
	J = f + 8
	goto dF
dH:
	fX = bc + 2
	if uint32(J+fX) < uint32(J+ak<<1) {
		bc = fX
		goto dG
	}
	goto E
dM:
	nE = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(nE) < uint32(q) {
		goto dN
	}
dO:
	cd = bc >> 1
	if uint32(dd) < uint32(q) {
		goto dP
	}
	bd = dd
dQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if nF == 1 {
		goto dR
	}
	if uint32(bd) <= uint32(fZ) {
		goto dS
	}
	f0 = 0
	nG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	nH = Fn1106(m, at, bd-nG)
	a = m.M
	b = m.StepsLeft
	if nH != 0 {
		aq = f0
		ar = cd
		goto j
	}
	k = f0
	goto b
dI:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	dd = q + nA
	nB = base.B2i32(uint32(dd) < uint32(q))
	if nB == 0 {
		goto dM
	}
	goto dJ
dK:
	nC = *(*int32)(unsafe.Add(a, uint32(aV)+160))
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(aV)+160)) = nC + fY
	m.StepsLeft = b - 1
	Fn1069(m, aV, 129, 0)
	a = m.M
	b = m.StepsLeft
	nD = *(*int32)(unsafe.Add(a, uint32(aV)+160))
	*(*int32)(unsafe.Add(a, uint32(aV)+160)) = nD - fY
	goto dL
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = q
	goto dO
dP:
	bd = 0
	goto dQ
dT:
	de = 0
	nI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	nJ = Fn1105(m, at, bd-nI)
	a = m.M
	b = m.StepsLeft
	if nJ == de {
		k = de
		goto b
	}
	aq = de
	ar = cd
	goto j
dR:
	if uint32(fZ) < uint32(bd) {
		goto dT
	}
	aq = 0
	ar = cd
	goto j
dS:
	aq = 0
	ar = cd
	goto j
du:
	j = 0
	goto c
dv:
	x = f + 8
	goto dw
dy:
	f1 = av + 1
	if aW != f1 {
		av = f1
		goto dx
	}
	goto H
dU:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(nV) < uint32(r) {
		goto dV
	}
dW:
	if uint32(dg) < uint32(r) {
		goto dX
	}
	be = dg
dY:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if nW == 1 {
		goto dZ
	}
	if uint32(be) <= uint32(f3) {
		goto d0
	}
	f4 = 0
	nX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	nY = Fn1106(m, au, be-nX)
	a = m.M
	b = m.StepsLeft
	if nY != 0 {
		ao = f4
		ap = av
		goto k
	}
	j = f4
	goto c
dz:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	dg = r + nR
	nS = base.B2i32(uint32(dg) < uint32(r))
	if nS == 0 {
		goto dU
	}
	goto dA
dB:
	nT = *(*int32)(unsafe.Add(a, uint32(aX)+160))
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(aX)+160)) = nT + f2
	m.StepsLeft = b - 1
	Fn1069(m, aX, 129, 0)
	a = m.M
	b = m.StepsLeft
	nU = *(*int32)(unsafe.Add(a, uint32(aX)+160))
	*(*int32)(unsafe.Add(a, uint32(aX)+160)) = nU - f2
	goto dC
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	goto dW
dX:
	be = 0
	goto dY
d1:
	dh = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	n0 = Fn1105(m, au, be-nZ)
	a = m.M
	b = m.StepsLeft
	if n0 == dh {
		j = dh
		goto c
	}
	ao = dh
	ap = av
	goto k
dZ:
	if uint32(f3) < uint32(be) {
		goto d1
	}
	ao = 0
	ap = av
	goto k
d0:
	ao = 0
	ap = av
	goto k
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	n1 = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(n1)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	di = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = di
	m.StepsLeft = b - 1
	n2 = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if n2 == 0 {
		goto d2
	}
	aw = c + 48
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n6&64 != 0 {
		goto d3
	}
	K = n5
d4:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al == 0 {
		goto I
	}
	bf = 0
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(bf+K))))
	if n7 != 36 {
		goto d6
	}
	if bf == -2 {
		goto I
	}
	if uint32(s) <= 1073741822 {
		goto d7
	}
d8:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != 0 {
		goto d9
	}
ea:
	n = 0
	goto d
d2:
	n = 0
	goto d
d3:
	K = f + 8
	goto d4
d6:
	f5 = bf + 2
	if uint32(K+f5) < uint32(K+al<<1) {
		bf = f5
		goto d5
	}
	goto I
eb:
	oc = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(oc) < uint32(s) {
		goto ec
	}
ed:
	ce = bf >> 1
	if uint32(dj) < uint32(s) {
		goto ee
	}
	bg = dj
ef:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	od = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if od == 1 {
		goto eg
	}
	if uint32(bg) <= uint32(f7) {
		goto eh
	}
	f8 = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	of = Fn1106(m, aw, bg-oe)
	a = m.M
	b = m.StepsLeft
	if of != 0 {
		am = f8
		an = ce
		goto l
	}
	n = f8
	goto d
d7:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	dj = s + n8
	n9 = base.B2i32(uint32(dj) < uint32(s))
	if n9 == 0 {
		goto eb
	}
	goto d8
d9:
	oa = *(*int32)(unsafe.Add(a, uint32(aY)+160))
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(aY)+160)) = oa + f6
	m.StepsLeft = b - 1
	Fn1069(m, aY, 129, 0)
	a = m.M
	b = m.StepsLeft
	ob = *(*int32)(unsafe.Add(a, uint32(aY)+160))
	*(*int32)(unsafe.Add(a, uint32(aY)+160)) = ob - f6
	goto ea
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = s
	goto ed
ee:
	bg = 0
	goto ef
ei:
	dk = 0
	og = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	oh = Fn1105(m, aw, bg-og)
	a = m.M
	b = m.StepsLeft
	if oh == dk {
		n = dk
		goto d
	}
	am = dk
	an = ce
	goto l
eg:
	if uint32(f7) < uint32(bg) {
		goto ei
	}
	am = 0
	an = ce
	goto l
eh:
	am = 0
	an = ce
	goto l
dl:
	y = f + f9
	goto dm
do:
	ga = a1 + 1
	if a0 != ga {
		a1 = ga
		goto dn
	}
	goto L
ej:
	if t != 0 {
		goto ek
	}
el:
	if uint32(dm) < uint32(t) {
		goto em
	}
	dn = dm
en:
	if uint32(dn) < 81 {
		Z = cf
		bM = a1
		bN = fL
		goto s
	}
	m.StepsLeft = b - 1
	oq = Fn1105(m, aZ, dn-8)
	a = m.M
	b = m.StepsLeft
	if oq == 0 {
		p = cf
		goto e
	}
	Z = cf
	bM = a1
	bN = fL
	goto s
dp:
	dm = t + 8
	on = base.B2i32(uint32(dm) < uint32(t))
	if on == 0 {
		goto ej
	}
	goto dq
dr:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = oo + gb
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	op = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = op - gb
	goto ds
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = t
	goto el
em:
	dn = 0
	goto en
bn:
	if cb == 0 {
		goto eo
	}
	hg = 0
	if L < hg {
		goto ep
	}
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	pJ = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(pJ)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	dM = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 | 1
	m.StepsLeft = b - 1
	pK = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if pK == 0 {
		v = hg
		goto f
	}
	pL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if pM&64 != 0 {
		goto eq
	}
	ai = pL
er:
	dN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dO = 0
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if br == dO {
		co = dO
		goto ao
	}
	hh = br
	cn = ai
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if pN == 36 {
		goto et
	}
	hi = 1
	hj = hh - hi
	if hj != 0 {
		hh = hj
		cn = cn + hi
		goto es
	}
	co = dO
ao:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	pP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(br) < uint32(dN) {
		goto m
	}
	if uint32(aA) <= 1073741822 {
		goto eu
	}
ev:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a4 != 0 {
		goto ew
	}
ex:
	v = 0
f:
	qX = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch qX - 1 {
	case 0:
		goto ey
	case 1:
		goto ez
	default:
		e = v
		goto a
	}
eo:
	gd = 0
	if L < gd {
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	or = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(or)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	do = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 | 1
	m.StepsLeft = b - 1
	os = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if os == 0 {
		u = gd
		goto g
	}
	ot = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ou&64 != 0 {
		goto eB
	}
	ax = ot
eC:
	dp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dq = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2 == dq {
		ch = dq
		goto ap
	}
	cg = ax
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if ov == 36 {
		goto eE
	}
	ge = cg + 2
	if uint32(ge) < uint32(ax+a2<<1) {
		cg = ge
		goto eD
	}
	ch = dq
ap:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ox = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(a2) < uint32(dp) {
		goto n
	}
	if uint32(az) <= 1073741822 {
		goto eF
	}
eG:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a3 != 0 {
		goto eH
	}
eI:
	u = 0
g:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch pI - 1 {
	case 0:
		goto eJ
	case 1:
		goto eK
	default:
		e = u
		goto a
	}
eA:
	e = d
	goto a
eB:
	ax = f + 8
	goto eC
eE:
	ch = cg
	goto ap
n:
	if ow&64 != 0 {
		goto eL
	}
	ci = ox
eM:
	if ch != 0 {
		goto eN
	}
	ds = -1
eO:
	if ds != -1 {
		goto eP
	}
	cm = 0
	dy = cm
	dz = L
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + 44
	dA = 1
	dB = ci + dy<<(uint(dA)%32)
	gw = dz - dy
	gx = c + 48
	gy = dB + gw<<(uint(dA)%32)
	oW = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if oW != dA {
		dC = dB
		goto aq
	}
	if gw == 0 {
		goto eR
	}
	bk = dB
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if uint32(gz) <= 255 {
		goto eT
	}
	m.StepsLeft = b - 1
	o3 = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if o3 != 0 {
		dC = bk
		goto aq
	}
	bl = 0
t:
	if bl == 0 {
		u = cm
		goto g
	}
	gI = c + 48
	gJ = 1
	gK = ax + a2<<(uint(gJ)%32)
	o9 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if o9 != gJ {
		dE = ax
		goto ar
	}
	if a2 == 0 {
		goto eU
	}
	bm = ax
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if uint32(gL) <= 255 {
		goto eW
	}
	m.StepsLeft = b - 1
	pg = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if pg != 0 {
		dE = bm
		goto ar
	}
	bn = 0
u:
	if bn == 0 {
		u = cm
		goto g
	}
	dG = dz + dp
	m.StepsLeft = b - 1
	gU = Fn2007(m, d, B, dG)
	a = m.M
	b = m.StepsLeft
	if 0 <= gU {
		dy = dG
		dz = gU
		goto eQ
	}
	gV = cm
	dH = dG
eX:
	C = c + 44
	dI = 1
	dJ = ci + dH<<(uint(dI)%32)
	gW = az - dH
	gX = c + 48
	gY = dJ + gW<<(uint(dI)%32)
	pm = *(*int32)(unsafe.Add(a, uint32(C)+104))
	if pm != dI {
		dK = dJ
		goto as
	}
	if gW == 0 {
		goto eY
	}
	bo = dJ
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if uint32(gZ) <= 255 {
		goto e0
	}
	m.StepsLeft = b - 1
	pt = Fn5134(m, C)
	a = m.M
	b = m.StepsLeft
	if pt != 0 {
		dK = bo
		goto as
	}
	bp = 0
v:
	if bp == 0 {
		u = gV
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if g8 == g9 {
		goto e1
	}
	if 1073741823 <= uint32(g8-g9) {
		goto e2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if pF == 1 {
		goto e3
	}
	m.StepsLeft = b - 1
	pH = Fn5138(m, c+44, hc, 0)
	a = m.M
	b = m.StepsLeft
	u = pH
	goto g
e4:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(oC) < uint32(az) {
		goto e5
	}
e6:
	gg = c + 48
	if uint32(dr) < uint32(az) {
		goto e7
	}
	bh = dr
e8:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if oD == 1 {
		goto e9
	}
	if uint32(bh) <= uint32(gh) {
		goto n
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	oH = Fn1106(m, gg, bh-oG)
	a = m.M
	b = m.StepsLeft
	if oH != 0 {
		goto n
	}
	u = 0
	goto g
eF:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	dr = az + oy
	oz = base.B2i32(uint32(dr) < uint32(az))
	if oz == 0 {
		goto e4
	}
	goto eG
eH:
	oA = *(*int32)(unsafe.Add(a, uint32(a3)+160))
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+160)) = oA + gf
	m.StepsLeft = b - 1
	Fn1069(m, a3, 129, 0)
	a = m.M
	b = m.StepsLeft
	oB = *(*int32)(unsafe.Add(a, uint32(a3)+160))
	*(*int32)(unsafe.Add(a, uint32(a3)+160)) = oB - gf
	goto eI
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = az
	goto e6
e7:
	bh = 0
	goto e8
e9:
	if uint32(bh) <= uint32(gh) {
		goto n
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	oF = Fn1105(m, gg, bh-oE)
	a = m.M
	b = m.StepsLeft
	if oF != 0 {
		goto n
	}
	u = 0
	goto g
eL:
	ci = d + 8
	goto eM
eN:
	ds = (ch - ax) >> 1
	goto eO
eP:
	cj = 0
	dt = cj
	ck = L
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = c + 44
	du = 1
	dv = ci + dt<<(uint(du)%32)
	gi = ck - dt
	gj = c + 48
	gk = dv + gi<<(uint(du)%32)
	oI = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if oI != du {
		dw = dv
		goto at
	}
	if gi == 0 {
		goto fb
	}
	bi = dv
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if uint32(gl) <= 255 {
		goto fd
	}
	m.StepsLeft = b - 1
	oP = Fn5134(m, z)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		dw = bi
		goto at
	}
	bj = 0
w:
	if bj == 0 {
		u = cj
		goto g
	}
	cl = ck + dp
	m.StepsLeft = b - 1
	oV = Fn2016(m, z, ds, ck, cl, d, ax, a2)
	a = m.M
	b = m.StepsLeft
	if oV == 0 {
		u = cj
		goto g
	}
	m.StepsLeft = b - 1
	gv = Fn2007(m, d, B, cl)
	a = m.M
	b = m.StepsLeft
	if 0 <= gv {
		dt = cl
		ck = gv
		goto fa
	}
	gV = cj
	dH = cl
	goto eX
au:
	bj = 1
	goto w
at:
	oQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gr = gk - dw
	dx = int32(uint32(gr) >> 1)
	gs = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if uint32(oQ) < uint32(dx+gs) {
		goto fe
	}
	gt = gs
ff:
	gu = gr & -2
	if gu != 0 {
		goto fg
	}
fh:
	oU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = oU + dx
	goto au
fb:
	bj = 1
	goto w
fd:
	gm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	oJ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if gm == oJ {
		goto fi
	}
	gn = gl
	gp = gm
fj:
	oN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*uint8)(unsafe.Add(a, uint32(oN+gp))) = uint8(gn)
	oO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = oO + 1
	gq = bi + 2
	if uint32(gq) < uint32(gk) {
		bi = gq
		goto fc
	}
	goto au
fi:
	m.StepsLeft = b - 1
	oK = Fn1105(m, gj, 1)
	a = m.M
	b = m.StepsLeft
	if oK != 0 {
		oL = *(*int32)(unsafe.Add(a, uint32(z)+16))
		oM = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
		gn = oM
		gp = oL
		goto fj
	}
	bj = 0
	goto w
fe:
	m.StepsLeft = b - 1
	oR = Fn1106(m, gj, dx)
	a = m.M
	b = m.StepsLeft
	if oR != 0 {
		oS = *(*int32)(unsafe.Add(a, uint32(z)+16))
		gt = oS
		goto ff
	}
	bj = 0
	goto w
fg:
	oT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, oT+gt<<1, dw, gu)
	goto fh
av:
	bl = 1
	goto t
aq:
	o4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gE = gy - dC
	dD = int32(uint32(gE) >> 1)
	gF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(o4) < uint32(dD+gF) {
		goto fk
	}
	gG = gF
fl:
	gH = gE & -2
	if gH != 0 {
		goto fm
	}
fn:
	o8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o8 + dD
	goto av
eR:
	bl = 1
	goto t
eT:
	gA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	oX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if gA == oX {
		goto fo
	}
	gB = gz
	gC = gA
fp:
	o1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(o1+gC))) = uint8(gB)
	o2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o2 + 1
	gD = bk + 2
	if uint32(gD) < uint32(gy) {
		bk = gD
		goto eS
	}
	goto av
fo:
	m.StepsLeft = b - 1
	oY = Fn1105(m, gx, 1)
	a = m.M
	b = m.StepsLeft
	if oY != 0 {
		oZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
		o0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
		gB = o0
		gC = oZ
		goto fp
	}
	bl = 0
	goto t
fk:
	m.StepsLeft = b - 1
	o5 = Fn1106(m, gx, dD)
	a = m.M
	b = m.StepsLeft
	if o5 != 0 {
		o6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
		gG = o6
		goto fl
	}
	bl = 0
	goto t
fm:
	o7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, o7+gG<<1, dC, gH)
	goto fn
aw:
	bn = 1
	goto u
ar:
	ph = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gQ = gK - dE
	dF = int32(uint32(gQ) >> 1)
	gR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(ph) < uint32(dF+gR) {
		goto fq
	}
	gS = gR
fr:
	gT = gQ & -2
	if gT != 0 {
		goto fs
	}
ft:
	pl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = pl + dF
	goto aw
eU:
	bn = 1
	goto u
eW:
	gM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	pa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if gM == pa {
		goto fu
	}
	gN = gL
	gO = gM
fv:
	pe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(pe+gO))) = uint8(gN)
	pf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = pf + 1
	gP = bm + 2
	if uint32(gP) < uint32(gK) {
		bm = gP
		goto eV
	}
	goto aw
fu:
	m.StepsLeft = b - 1
	pb = Fn1105(m, gI, 1)
	a = m.M
	b = m.StepsLeft
	if pb != 0 {
		pc = *(*int32)(unsafe.Add(a, uint32(g)+16))
		pd = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
		gN = pd
		gO = pc
		goto fv
	}
	bn = 0
	goto u
fq:
	m.StepsLeft = b - 1
	pi = Fn1106(m, gI, dF)
	a = m.M
	b = m.StepsLeft
	if pi != 0 {
		pj = *(*int32)(unsafe.Add(a, uint32(g)+16))
		gS = pj
		goto fr
	}
	bn = 0
	goto u
fs:
	pk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, pk+gS<<1, dE, gT)
	goto ft
ax:
	bp = 1
	goto v
as:
	pu = *(*int32)(unsafe.Add(a, uint32(C)+20))
	g4 = gY - dK
	dL = int32(uint32(g4) >> 1)
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if uint32(pu) < uint32(dL+g5) {
		goto fw
	}
	g6 = g5
fx:
	g7 = g4 & -2
	if g7 != 0 {
		goto fy
	}
fz:
	py = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = py + dL
	goto ax
eY:
	bp = 1
	goto v
e0:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	pn = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if g0 == pn {
		goto fA
	}
	g1 = gZ
	g2 = g0
fB:
	pr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(pr+g2))) = uint8(g1)
	ps = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ps + 1
	g3 = bo + 2
	if uint32(g3) < uint32(gY) {
		bo = g3
		goto eZ
	}
	goto ax
fA:
	m.StepsLeft = b - 1
	po = Fn1105(m, gX, 1)
	a = m.M
	b = m.StepsLeft
	if po != 0 {
		pp = *(*int32)(unsafe.Add(a, uint32(C)+16))
		pq = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
		g1 = pq
		g2 = pp
		goto fB
	}
	bp = 0
	goto v
fw:
	m.StepsLeft = b - 1
	pv = Fn1106(m, gX, dL)
	a = m.M
	b = m.StepsLeft
	if pv != 0 {
		pw = *(*int32)(unsafe.Add(a, uint32(C)+16))
		g6 = pw
		goto fx
	}
	bp = 0
	goto v
fy:
	px = *(*int32)(unsafe.Add(a, uint32(C)+12))
	base.MemoryCopy(m, px+g6<<1, dK, g7)
	goto fz
e1:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+112))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[7])))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+448))
	u = pC
	goto g
e2:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pD = *(*int32)(unsafe.Add(a, uint32(bq)+160))
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+160)) = pD + ha
	hb = 0
	m.StepsLeft = b - 1
	Fn11038(m, bq, 129, hb, ha)
	a = m.M
	b = m.StepsLeft
	pE = *(*int32)(unsafe.Add(a, uint32(bq)+160))
	*(*int32)(unsafe.Add(a, uint32(bq)+160)) = pE - 1
	u = hb
	goto g
e3:
	m.StepsLeft = b - 1
	pG = Fn5137(m, c+44, hc, 0)
	a = m.M
	b = m.StepsLeft
	u = pG
	goto g
ay:
	m.StepsLeft = b - 1
	Fn1062(m, hf)
	a = m.M
	b = m.StepsLeft
	e = u
	goto a
eK:
	he = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if he == do {
		e = u
		goto a
	}
	hf = he
	goto ay
eJ:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if hd != do {
		hf = hd
		goto ay
	}
	e = u
	goto a
ep:
	e = d
	goto a
eq:
	ai = f + 8
	goto er
et:
	co = cn
	goto ao
m:
	if pO&64 != 0 {
		goto fC
	}
	cp = pP
fD:
	if co != 0 {
		goto fE
	}
	dQ = -1
fF:
	if dQ != -1 {
		goto fG
	}
	hA = br + ai
	ct = 0
	dW = ct
	dX = L
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = c + 44
	dY = 1
	dZ = cp + dW<<(uint(dY)%32)
	hB = dX - dW
	hC = c + 48
	hD = dZ + hB<<(uint(dY)%32)
	qe = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if qe != dY {
		d0 = dZ
		goto az
	}
	if hB == 0 {
		goto fI
	}
	bv = dZ
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if uint32(hE) <= 255 {
		goto fK
	}
	m.StepsLeft = b - 1
	ql = Fn5134(m, h)
	a = m.M
	b = m.StepsLeft
	if ql != 0 {
		d0 = bv
		goto az
	}
	bw = 0
x:
	if bw == 0 {
		v = ct
		goto f
	}
	P = hA - ai
	hN = c + 48
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	qr = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if qr == 1 {
		goto fL
	}
	qx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(qx-aB) < uint32(P) {
		goto fM
	}
	hP = aB
fN:
	d2 = hP + P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d2
	if uint32(d2) < uint32(aB) {
		goto fO
	}
	if ai != 0 {
		goto fP
	}
	cu = 1
fQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hQ != 0 {
		goto fR
	}
	hR = 2
fS:
	hS = aB<<1 + hR
	if uint32(P) <= 15 {
		goto fT
	}
	m.StepsLeft = b - 1
	Fn315(m, cu, P, hS, d2-aB)
	a = m.M
	b = m.StepsLeft
M:
	d5 = 1
aA:
	if d5 == 0 {
		v = ct
		goto f
	}
	d6 = dX + dN
	m.StepsLeft = b - 1
	hU = Fn2007(m, d, B, d6)
	a = m.M
	b = m.StepsLeft
	if 0 <= hU {
		dW = d6
		dX = hU
		goto fH
	}
	hV = ct
	d7 = d6
fU:
	D = c + 44
	d8 = 1
	d9 = cp + d7<<(uint(d8)%32)
	hW = aA - d7
	hX = c + 48
	hY = d9 + hW<<(uint(d8)%32)
	qB = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if qB != d8 {
		ea = d9
		goto aB
	}
	if hW == 0 {
		goto fV
	}
	bx = d9
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if uint32(hZ) <= 255 {
		goto fX
	}
	m.StepsLeft = b - 1
	qI = Fn5134(m, D)
	a = m.M
	b = m.StepsLeft
	if qI != 0 {
		ea = bx
		goto aB
	}
	by = 0
y:
	if by == 0 {
		v = hV
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if h8 == h9 {
		goto fY
	}
	if 1073741823 <= uint32(h8-h9) {
		goto fZ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+44))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if qU == 1 {
		goto f0
	}
	m.StepsLeft = b - 1
	qW = Fn5138(m, c+44, ic, 0)
	a = m.M
	b = m.StepsLeft
	v = qW
	goto f
f1:
	pU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(pU) < uint32(aA) {
		goto f2
	}
f3:
	hl = c + 48
	if uint32(dP) < uint32(aA) {
		goto f4
	}
	bs = dP
f5:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	pV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if pV == 1 {
		goto f6
	}
	if uint32(bs) <= uint32(hm) {
		goto m
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	pZ = Fn1106(m, hl, bs-pY)
	a = m.M
	b = m.StepsLeft
	if pZ != 0 {
		goto m
	}
	v = 0
	goto f
eu:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	dP = aA + pQ
	pR = base.B2i32(uint32(dP) < uint32(aA))
	if pR == 0 {
		goto f1
	}
	goto ev
ew:
	pS = *(*int32)(unsafe.Add(a, uint32(a4)+160))
	hk = 1
	*(*int32)(unsafe.Add(a, uint32(a4)+160)) = pS + hk
	m.StepsLeft = b - 1
	Fn1069(m, a4, 129, 0)
	a = m.M
	b = m.StepsLeft
	pT = *(*int32)(unsafe.Add(a, uint32(a4)+160))
	*(*int32)(unsafe.Add(a, uint32(a4)+160)) = pT - hk
	goto ex
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aA
	goto f3
f4:
	bs = 0
	goto f5
f6:
	if uint32(bs) <= uint32(hm) {
		goto m
	}
	pW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	pX = Fn1105(m, hl, bs-pW)
	a = m.M
	b = m.StepsLeft
	if pX != 0 {
		goto m
	}
	v = 0
	goto f
fC:
	cp = d + 8
	goto fD
fE:
	dQ = co - ai
	goto fF
fG:
	cq = 0
	dR = cq
	cr = L
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c + 44
	dS = 1
	dT = cp + dR<<(uint(dS)%32)
	hn = cr - dR
	ho = c + 48
	hp = dT + hn<<(uint(dS)%32)
	p0 = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if p0 != dS {
		dU = dT
		goto aC
	}
	if hn == 0 {
		goto f8
	}
	bt = dT
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if uint32(hq) <= 255 {
		goto ga
	}
	m.StepsLeft = b - 1
	p7 = Fn5134(m, A)
	a = m.M
	b = m.StepsLeft
	if p7 != 0 {
		dU = bt
		goto aC
	}
	bu = 0
z:
	if bu == 0 {
		v = cq
		goto f
	}
	cs = cr + dN
	m.StepsLeft = b - 1
	qd = Fn2015(m, A, dQ, cr, cs, d, ai, br)
	a = m.M
	b = m.StepsLeft
	if qd == 0 {
		v = cq
		goto f
	}
	m.StepsLeft = b - 1
	hz = Fn2007(m, d, B, cs)
	a = m.M
	b = m.StepsLeft
	if 0 <= hz {
		dR = cs
		cr = hz
		goto f7
	}
	hV = cq
	d7 = cs
	goto fU
aD:
	bu = 1
	goto z
aC:
	p8 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hv = hp - dU
	dV = int32(uint32(hv) >> 1)
	hw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if uint32(p8) < uint32(dV+hw) {
		goto gb
	}
	hx = hw
gc:
	hy = hv & -2
	if hy != 0 {
		goto gd
	}
ge:
	qc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = qc + dV
	goto aD
f8:
	bu = 1
	goto z
ga:
	hr = *(*int32)(unsafe.Add(a, uint32(A)+16))
	p1 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if hr == p1 {
		goto gf
	}
	hs = hq
	ht = hr
gg:
	p5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(p5+ht))) = uint8(hs)
	p6 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p6 + 1
	hu = bt + 2
	if uint32(hu) < uint32(hp) {
		bt = hu
		goto f9
	}
	goto aD
gf:
	m.StepsLeft = b - 1
	p2 = Fn1105(m, ho, 1)
	a = m.M
	b = m.StepsLeft
	if p2 != 0 {
		p3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
		p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
		hs = p4
		ht = p3
		goto gg
	}
	bu = 0
	goto z
gb:
	m.StepsLeft = b - 1
	p9 = Fn1106(m, ho, dV)
	a = m.M
	b = m.StepsLeft
	if p9 != 0 {
		qa = *(*int32)(unsafe.Add(a, uint32(A)+16))
		hx = qa
		goto gc
	}
	bu = 0
	goto z
gd:
	qb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	base.MemoryCopy(m, qb+hx<<1, dU, hy)
	goto ge
aE:
	bw = 1
	goto x
az:
	qm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hJ = hD - d0
	d1 = int32(uint32(hJ) >> 1)
	hK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(qm) < uint32(d1+hK) {
		goto gh
	}
	hL = hK
gi:
	hM = hJ & -2
	if hM != 0 {
		goto gj
	}
gk:
	qq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = qq + d1
	goto aE
fI:
	bw = 1
	goto x
fK:
	hF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if hF == qf {
		goto gl
	}
	hG = hE
	hH = hF
gm:
	qj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(qj+hH))) = uint8(hG)
	qk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = qk + 1
	hI = bv + 2
	if uint32(hI) < uint32(hD) {
		bv = hI
		goto fJ
	}
	goto aE
gl:
	m.StepsLeft = b - 1
	qg = Fn1105(m, hC, 1)
	a = m.M
	b = m.StepsLeft
	if qg != 0 {
		qh = *(*int32)(unsafe.Add(a, uint32(h)+16))
		qi = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
		hG = qi
		hH = qh
		goto gm
	}
	bw = 0
	goto x
gh:
	m.StepsLeft = b - 1
	qn = Fn1106(m, hC, d1)
	a = m.M
	b = m.StepsLeft
	if qn != 0 {
		qo = *(*int32)(unsafe.Add(a, uint32(h)+16))
		hL = qo
		goto gi
	}
	bw = 0
	goto x
gj:
	qp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, qp+hL<<1, d0, hM)
	goto gk
fO:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	qs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(qs) < uint32(P+aB) {
		goto gn
	}
	hO = aB
gp:
	if P != 0 {
		goto gq
	}
gr:
	qw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = qw + P
	goto M
gn:
	m.StepsLeft = b - 1
	qt = Fn1105(m, hN, P)
	a = m.M
	b = m.StepsLeft
	if qt != 0 {
		qu = *(*int32)(unsafe.Add(a, uint32(h)+16))
		hO = qu
		goto gp
	}
	d5 = 0
	goto aA
gq:
	qv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, qv+hO, ai, P)
	goto gr
fM:
	m.StepsLeft = b - 1
	qy = Fn1106(m, hN, P)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		qz = *(*int32)(unsafe.Add(a, uint32(h)+16))
		hP = qz
		goto fN
	}
	d5 = 0
	goto aA
fP:
	cu = ai
	goto fQ
fR:
	hR = hQ
	goto fS
fT:
	if ai == hA {
		goto M
	}
	d3 = hS
	d4 = cu
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(qA)
	hT = d4 + 1
	if uint32(hT) < uint32(P+cu) {
		d3 = d3 + 2
		d4 = hT
		goto gs
	}
	goto M
aF:
	by = 1
	goto y
aB:
	qJ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	h4 = hY - ea
	eb = int32(uint32(h4) >> 1)
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if uint32(qJ) < uint32(eb+h5) {
		goto gt
	}
	h6 = h5
gu:
	h7 = h4 & -2
	if h7 != 0 {
		goto gv
	}
gw:
	qN = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = qN + eb
	goto aF
fV:
	by = 1
	goto y
fX:
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if h0 == qC {
		goto gx
	}
	h1 = hZ
	h2 = h0
gy:
	qG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*uint8)(unsafe.Add(a, uint32(qG+h2))) = uint8(h1)
	qH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = qH + 1
	h3 = bx + 2
	if uint32(h3) < uint32(hY) {
		bx = h3
		goto fW
	}
	goto aF
gx:
	m.StepsLeft = b - 1
	qD = Fn1105(m, hX, 1)
	a = m.M
	b = m.StepsLeft
	if qD != 0 {
		qE = *(*int32)(unsafe.Add(a, uint32(D)+16))
		qF = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
		h1 = qF
		h2 = qE
		goto gy
	}
	by = 0
	goto y
gt:
	m.StepsLeft = b - 1
	qK = Fn1106(m, hX, eb)
	a = m.M
	b = m.StepsLeft
	if qK != 0 {
		qL = *(*int32)(unsafe.Add(a, uint32(D)+16))
		h6 = qL
		goto gu
	}
	by = 0
	goto y
gv:
	qM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	base.MemoryCopy(m, qM+h6<<1, ea, h7)
	goto gw
fY:
	qO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+112))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[7])))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+448))
	v = qR
	goto f
fZ:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	qS = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(bz)+160)) = qS + ia
	ib = 0
	m.StepsLeft = b - 1
	Fn11038(m, bz, 129, ib, ia)
	a = m.M
	b = m.StepsLeft
	qT = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	*(*int32)(unsafe.Add(a, uint32(bz)+160)) = qT - 1
	v = ib
	goto f
f0:
	m.StepsLeft = b - 1
	qV = Fn5137(m, c+44, ic, 0)
	a = m.M
	b = m.StepsLeft
	v = qV
	goto f
aG:
	m.StepsLeft = b - 1
	Fn1062(m, ig)
	a = m.M
	b = m.StepsLeft
	e = v
	goto a
ez:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ie == dM {
		e = v
		goto a
	}
	ig = ie
	goto aG
ey:
	id = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if id != dM {
		ig = id
		goto aG
	}
	e = v
	goto a
bo:
	ih = 0
	if L < ih {
		goto gz
	}
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25954168
	qY = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(qY)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 343597383688
	ec = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 | 1
	m.StepsLeft = b - 1
	qZ = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if qZ == 0 {
		w = ih
		goto h
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q1&64 != 0 {
		goto gA
	}
	ay = q0
gB:
	ed = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ee = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 == ee {
		cw = ee
		goto aH
	}
	cv = ay
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if q2 == 36 {
		goto gD
	}
	ii = cv + 2
	if uint32(ii) < uint32(ay+a5<<1) {
		cv = ii
		goto gC
	}
	cw = ee
aH:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(a5) < uint32(ed) {
		goto o
	}
	if uint32(aC) <= 1073741822 {
		goto gE
	}
gF:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a6 != 0 {
		goto gG
	}
gH:
	w = 0
h:
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch r6 - 1 {
	case 0:
		goto gI
	case 1:
		goto gJ
	default:
		e = w
		goto a
	}
gz:
	e = d
	goto a
gA:
	ay = f + 8
	goto gB
gD:
	cw = cv
	goto aH
o:
	if q3&64 != 0 {
		goto gK
	}
	aD = q4
gL:
	if cw != 0 {
		goto gM
	}
	eg = -1
gN:
	if eg != -1 {
		goto gO
	}
	cB = 0
	iw = cB
	el = L
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = c + 44
	bC = iw + aD
	ix = el + aD
	R = ix - bC
	iy = c + 48
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rq = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if rq == 1 {
		goto gQ
	}
	rw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(rw-aF) < uint32(R) {
		goto gR
	}
	iA = aF
gS:
	em = iA + R
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = em
	if uint32(em) < uint32(aF) {
		goto gT
	}
	if bC != 0 {
		goto gU
	}
	cC = 1
gV:
	iB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iB != 0 {
		goto gW
	}
	iC = 2
gX:
	iD = aF<<1 + iC
	if uint32(R) <= 15 {
		goto gY
	}
	m.StepsLeft = b - 1
	Fn315(m, cC, R, iD, em-aF)
	a = m.M
	b = m.StepsLeft
N:
	ep = 1
aI:
	if ep == 0 {
		w = cB
		goto h
	}
	iF = c + 48
	iG = 1
	iH = ay + a5<<(uint(iG)%32)
	rA = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if rA != iG {
		eq = ay
		goto aJ
	}
	if a5 == 0 {
		goto gZ
	}
	bD = ay
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if uint32(iI) <= 255 {
		goto g1
	}
	m.StepsLeft = b - 1
	rH = Fn5134(m, i)
	a = m.M
	b = m.StepsLeft
	if rH != 0 {
		eq = bD
		goto aJ
	}
	bE = 0
A:
	if bE == 0 {
		w = cB
		goto h
	}
	es = el + ed
	m.StepsLeft = b - 1
	iR = Fn2007(m, d, B, es)
	a = m.M
	b = m.StepsLeft
	if 0 <= iR {
		iw = es
		el = iR
		goto gP
	}
	iS = cB
	iT = es
g2:
	S = c + 44
	bF = iT + aD
	iU = aC + aD
	T = iU - bF
	iV = c + 48
	aG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	rN = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if rN == 1 {
		goto g3
	}
	rT = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if uint32(rT-aG) < uint32(T) {
		goto g4
	}
	iX = aG
g5:
	et = iX + T
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = et
	if uint32(et) < uint32(aG) {
		goto g6
	}
	if bF != 0 {
		goto g7
	}
	cD = 1
g8:
	iY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if iY != 0 {
		goto g9
	}
	iZ = 2
ha:
	i0 = aG<<1 + iZ
	if uint32(T) <= 15 {
		goto hb
	}
	m.StepsLeft = b - 1
	Fn315(m, cD, T, i0, et-aG)
	a = m.M
	b = m.StepsLeft
O:
	ew = 1
aK:
	if ew == 0 {
		w = iS
		goto h
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if i2 == i3 {
		goto hc
	}
	if 1073741823 <= uint32(i2-i3) {
		goto hd
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if r3 == 1 {
		goto he
	}
	m.StepsLeft = b - 1
	r5 = Fn5138(m, c+44, i6, 0)
	a = m.M
	b = m.StepsLeft
	w = r5
	goto h
hf:
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(q9) < uint32(aC) {
		goto hg
	}
hh:
	ik = c + 48
	if uint32(ef) < uint32(aC) {
		goto hi
	}
	bA = ef
hj:
	il = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if ra == 1 {
		goto hk
	}
	if uint32(bA) <= uint32(il) {
		goto o
	}
	rd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	re = Fn1106(m, ik, bA-rd)
	a = m.M
	b = m.StepsLeft
	if re != 0 {
		goto o
	}
	w = 0
	goto h
gE:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	ef = aC + q5
	q6 = base.B2i32(uint32(ef) < uint32(aC))
	if q6 == 0 {
		goto hf
	}
	goto gF
gG:
	q7 = *(*int32)(unsafe.Add(a, uint32(a6)+160))
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(a6)+160)) = q7 + ij
	m.StepsLeft = b - 1
	Fn1069(m, a6, 129, 0)
	a = m.M
	b = m.StepsLeft
	q8 = *(*int32)(unsafe.Add(a, uint32(a6)+160))
	*(*int32)(unsafe.Add(a, uint32(a6)+160)) = q8 - ij
	goto gH
hg:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aC
	goto hh
hi:
	bA = 0
	goto hj
hk:
	if uint32(bA) <= uint32(il) {
		goto o
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	rc = Fn1105(m, ik, bA-rb)
	a = m.M
	b = m.StepsLeft
	if rc != 0 {
		goto o
	}
	w = 0
	goto h
gK:
	aD = d + 8
	goto gL
gM:
	eg = (cw - ay) >> 1
	goto gN
gO:
	cx = 0
	im = cx
	cy = L
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = c + 44
	bB = im + aD
	in = cy + aD
	Q = in - bB
	io = c + 48
	aE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	rf = *(*int32)(unsafe.Add(a, uint32(N)+104))
	if rf == 1 {
		goto hm
	}
	rl = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if uint32(rl-aE) < uint32(Q) {
		goto hn
	}
	iq = aE
ho:
	eh = iq + Q
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eh
	if uint32(eh) < uint32(aE) {
		goto hp
	}
	if bB != 0 {
		goto hq
	}
	cz = 1
hr:
	ir = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ir != 0 {
		goto hs
	}
	is = 2
ht:
	it = aE<<1 + is
	if uint32(Q) <= 15 {
		goto hu
	}
	m.StepsLeft = b - 1
	Fn315(m, cz, Q, it, eh-aE)
	a = m.M
	b = m.StepsLeft
P:
	ek = 1
aL:
	if ek == 0 {
		w = cx
		goto h
	}
	cA = cy + ed
	m.StepsLeft = b - 1
	rp = Fn2016(m, N, eg, cy, cA, d, ay, a5)
	a = m.M
	b = m.StepsLeft
	if rp == 0 {
		w = cx
		goto h
	}
	m.StepsLeft = b - 1
	iv = Fn2007(m, d, B, cA)
	a = m.M
	b = m.StepsLeft
	if 0 <= iv {
		im = cA
		cy = iv
		goto hl
	}
	iS = cx
	iT = cA
	goto g2
hp:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	rg = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if uint32(rg) < uint32(Q+aE) {
		goto hv
	}
	ip = aE
hw:
	if Q != 0 {
		goto hx
	}
hy:
	rk = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = rk + Q
	goto P
hv:
	m.StepsLeft = b - 1
	rh = Fn1105(m, io, Q)
	a = m.M
	b = m.StepsLeft
	if rh != 0 {
		ri = *(*int32)(unsafe.Add(a, uint32(N)+16))
		ip = ri
		goto hw
	}
	ek = 0
	goto aL
hx:
	rj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	base.MemoryCopy(m, rj+ip, bB, Q)
	goto hy
hn:
	m.StepsLeft = b - 1
	rm = Fn1106(m, io, Q)
	a = m.M
	b = m.StepsLeft
	if rm != 0 {
		rn = *(*int32)(unsafe.Add(a, uint32(N)+16))
		iq = rn
		goto ho
	}
	ek = 0
	goto aL
hq:
	cz = bB
	goto hr
hs:
	is = ir
	goto ht
hu:
	if bB == in {
		goto P
	}
	ei = it
	ej = cz
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(ro)
	iu = ej + 1
	if uint32(iu) < uint32(Q+cz) {
		ei = ei + 2
		ej = iu
		goto hz
	}
	goto P
gT:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	rr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(rr) < uint32(R+aF) {
		goto hA
	}
	iz = aF
hB:
	if R != 0 {
		goto hC
	}
hD:
	rv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = rv + R
	goto N
hA:
	m.StepsLeft = b - 1
	rs = Fn1105(m, iy, R)
	a = m.M
	b = m.StepsLeft
	if rs != 0 {
		rt = *(*int32)(unsafe.Add(a, uint32(i)+16))
		iz = rt
		goto hB
	}
	ep = 0
	goto aI
hC:
	ru = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, ru+iz, bC, R)
	goto hD
gR:
	m.StepsLeft = b - 1
	rx = Fn1106(m, iy, R)
	a = m.M
	b = m.StepsLeft
	if rx != 0 {
		ry = *(*int32)(unsafe.Add(a, uint32(i)+16))
		iA = ry
		goto gS
	}
	ep = 0
	goto aI
gU:
	cC = bC
	goto gV
gW:
	iC = iB
	goto gX
gY:
	if bC == ix {
		goto N
	}
	en = iD
	eo = cC
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	*(*uint16)(unsafe.Add(a, uint32(en))) = uint16(rz)
	iE = eo + 1
	if uint32(iE) < uint32(R+cC) {
		en = en + 2
		eo = iE
		goto hE
	}
	goto N
aM:
	bE = 1
	goto A
aJ:
	rI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	iN = iH - eq
	er = int32(uint32(iN) >> 1)
	iO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(rI) < uint32(er+iO) {
		goto hF
	}
	iP = iO
hG:
	iQ = iN & -2
	if iQ != 0 {
		goto hH
	}
hI:
	rM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = rM + er
	goto aM
gZ:
	bE = 1
	goto A
g1:
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if iJ == rB {
		goto hJ
	}
	iK = iI
	iL = iJ
hK:
	rF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(rF+iL))) = uint8(iK)
	rG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = rG + 1
	iM = bD + 2
	if uint32(iM) < uint32(iH) {
		bD = iM
		goto g0
	}
	goto aM
hJ:
	m.StepsLeft = b - 1
	rC = Fn1105(m, iF, 1)
	a = m.M
	b = m.StepsLeft
	if rC != 0 {
		rD = *(*int32)(unsafe.Add(a, uint32(i)+16))
		rE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
		iK = rE
		iL = rD
		goto hK
	}
	bE = 0
	goto A
hF:
	m.StepsLeft = b - 1
	rJ = Fn1106(m, iF, er)
	a = m.M
	b = m.StepsLeft
	if rJ != 0 {
		rK = *(*int32)(unsafe.Add(a, uint32(i)+16))
		iP = rK
		goto hG
	}
	bE = 0
	goto A
hH:
	rL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, rL+iP<<1, eq, iQ)
	goto hI
g6:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	rO = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if uint32(rO) < uint32(T+aG) {
		goto hL
	}
	iW = aG
hM:
	if T != 0 {
		goto hN
	}
hO:
	rS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = rS + T
	goto O
hL:
	m.StepsLeft = b - 1
	rP = Fn1105(m, iV, T)
	a = m.M
	b = m.StepsLeft
	if rP != 0 {
		rQ = *(*int32)(unsafe.Add(a, uint32(S)+16))
		iW = rQ
		goto hM
	}
	ew = 0
	goto aK
hN:
	rR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	base.MemoryCopy(m, rR+iW, bF, T)
	goto hO
g4:
	m.StepsLeft = b - 1
	rU = Fn1106(m, iV, T)
	a = m.M
	b = m.StepsLeft
	if rU != 0 {
		rV = *(*int32)(unsafe.Add(a, uint32(S)+16))
		iX = rV
		goto g5
	}
	ew = 0
	goto aK
g7:
	cD = bF
	goto g8
g9:
	iZ = iY
	goto ha
hb:
	if bF == iU {
		goto O
	}
	eu = i0
	ev = cD
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	*(*uint16)(unsafe.Add(a, uint32(eu))) = uint16(rW)
	i1 = ev + 1
	if uint32(i1) < uint32(T+cD) {
		eu = eu + 2
		ev = i1
		goto hP
	}
	goto O
hc:
	rX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+112))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[7])))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+448))
	w = r0
	goto h
hd:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r1 = *(*int32)(unsafe.Add(a, uint32(bG)+160))
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+160)) = r1 + i4
	i5 = 0
	m.StepsLeft = b - 1
	Fn11038(m, bG, 129, i5, i4)
	a = m.M
	b = m.StepsLeft
	r2 = *(*int32)(unsafe.Add(a, uint32(bG)+160))
	*(*int32)(unsafe.Add(a, uint32(bG)+160)) = r2 - 1
	w = i5
	goto h
he:
	m.StepsLeft = b - 1
	r4 = Fn5137(m, c+44, i6, 0)
	a = m.M
	b = m.StepsLeft
	w = r4
	goto h
aN:
	m.StepsLeft = b - 1
	Fn1062(m, i9)
	a = m.M
	b = m.StepsLeft
	e = w
	goto a
gJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if i8 == ec {
		e = w
		goto a
	}
	i9 = i8
	goto aN
gI:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if i7 != ec {
		i9 = i7
		goto aN
	}
	e = w
	goto a
bp:
	e = d
	goto a
bq:
	aj = f + ja
	goto br
bt:
	cF = cE
	goto Y
C:
	if sa&64 != 0 {
		goto hQ
	}
	aI = sb
hR:
	if cF != 0 {
		goto hS
	}
	eC = -1
hT:
	if eC != -1 {
		goto hU
	}
	jq = bH + aj
	cK = 0
	jr = cK
	eH = L
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + 44
	bJ = jr + aI
	js = eH + aI
	V = js - bJ
	jt = c + 48
	aK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	sr = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if sr == 1 {
		goto hW
	}
	sx = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(sx-aK) < uint32(V) {
		goto hX
	}
	jv = aK
hY:
	eI = jv + V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eI
	if uint32(eI) < uint32(aK) {
		goto hZ
	}
	if bJ != 0 {
		goto h0
	}
	cL = 1
h1:
	jw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if jw != 0 {
		goto h2
	}
	jx = 2
h3:
	jy = aK<<1 + jx
	if uint32(V) <= 15 {
		goto h4
	}
	m.StepsLeft = b - 1
	Fn315(m, cL, V, jy, eI-aK)
	a = m.M
	b = m.StepsLeft
Q:
	eL = 1
aO:
	if eL == 0 {
		E = cK
		goto i
	}
	W = jq - aj
	jA = c + 48
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	sB = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if sB == 1 {
		goto h5
	}
	sH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(sH-aL) < uint32(W) {
		goto h6
	}
	jC = aL
h7:
	eM = jC + W
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eM
	if uint32(eM) < uint32(aL) {
		goto h8
	}
	if aj != 0 {
		goto h9
	}
	cM = 1
ia:
	jD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if jD != 0 {
		goto ib
	}
	jE = 2
ic:
	jF = aL<<1 + jE
	if uint32(W) <= 15 {
		goto id
	}
	m.StepsLeft = b - 1
	Fn315(m, cM, W, jF, eM-aL)
	a = m.M
	b = m.StepsLeft
R:
	eP = 1
aP:
	if eP == 0 {
		E = cK
		goto i
	}
	eQ = eH + ez
	m.StepsLeft = b - 1
	jH = Fn2007(m, d, B, eQ)
	a = m.M
	b = m.StepsLeft
	if 0 <= jH {
		jr = eQ
		eH = jH
		goto hV
	}
	jI = cK
	jJ = eQ
ie:
	X = c + 44
	bK = jJ + aI
	jK = aH + aI
	Y = jK - bK
	jL = c + 48
	aM = *(*int32)(unsafe.Add(a, uint32(X)+16))
	sL = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if sL == 1 {
		goto ig
	}
	sR = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(sR-aM) < uint32(Y) {
		goto ih
	}
	jN = aM
ii:
	eR = jN + Y
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = eR
	if uint32(eR) < uint32(aM) {
		goto ij
	}
	if bK != 0 {
		goto ik
	}
	cN = 1
il:
	jO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if jO != 0 {
		goto im
	}
	jP = 2
in:
	jQ = aM<<1 + jP
	if uint32(Y) <= 15 {
		goto io
	}
	m.StepsLeft = b - 1
	Fn315(m, cN, Y, jQ, eR-aM)
	a = m.M
	b = m.StepsLeft
S:
	eU = 1
aQ:
	if eU == 0 {
		E = jI
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if jS == jT {
		goto ip
	}
	if 1073741823 <= uint32(jS-jT) {
		goto iq
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if s1 == 1 {
		goto ir
	}
	m.StepsLeft = b - 1
	s3 = Fn5138(m, c+44, jW, 0)
	a = m.M
	b = m.StepsLeft
	E = s3
	goto i
is:
	if aH != 0 {
		goto it
	}
iu:
	if uint32(eA) < uint32(aH) {
		goto iv
	}
	eB = eA
iw:
	if uint32(eB) < 81 {
		goto C
	}
	m.StepsLeft = b - 1
	sf = Fn1105(m, c+48, eB-8)
	a = m.M
	b = m.StepsLeft
	if sf != 0 {
		goto C
	}
	E = je
	goto i
bu:
	eA = aH + 8
	sc = base.B2i32(uint32(eA) < uint32(aH))
	if sc == 0 {
		goto is
	}
	goto bv
bw:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = sd + jf
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	se = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = se - jf
	goto bx
it:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aH
	goto iu
iv:
	eB = 0
	goto iw
hQ:
	aI = d + 8
	goto hR
hS:
	eC = cF - aj
	goto hT
hU:
	cG = 0
	jg = cG
	cH = L
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = c + 44
	bI = jg + aI
	jh = cH + aI
	U = jh - bI
	ji = c + 48
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	sg = *(*int32)(unsafe.Add(a, uint32(O)+104))
	if sg == 1 {
		goto iy
	}
	sm = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if uint32(sm-aJ) < uint32(U) {
		goto iz
	}
	jk = aJ
iA:
	eD = jk + U
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = eD
	if uint32(eD) < uint32(aJ) {
		goto iB
	}
	if bI != 0 {
		goto iC
	}
	cI = 1
iD:
	jl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if jl != 0 {
		goto iE
	}
	jm = 2
iF:
	jn = aJ<<1 + jm
	if uint32(U) <= 15 {
		goto iG
	}
	m.StepsLeft = b - 1
	Fn315(m, cI, U, jn, eD-aJ)
	a = m.M
	b = m.StepsLeft
T:
	eG = 1
aR:
	if eG == 0 {
		E = cG
		goto i
	}
	cJ = cH + ez
	m.StepsLeft = b - 1
	sq = Fn2015(m, O, eC, cH, cJ, d, aj, bH)
	a = m.M
	b = m.StepsLeft
	if sq == 0 {
		E = cG
		goto i
	}
	m.StepsLeft = b - 1
	jp = Fn2007(m, d, B, cJ)
	a = m.M
	b = m.StepsLeft
	if 0 <= jp {
		jg = cJ
		cH = jp
		goto ix
	}
	jI = cG
	jJ = cJ
	goto ie
iB:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
iy:
	sh = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if uint32(sh) < uint32(U+aJ) {
		goto iH
	}
	jj = aJ
iI:
	if U != 0 {
		goto iJ
	}
iK:
	sl = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = sl + U
	goto T
iH:
	m.StepsLeft = b - 1
	si = Fn1105(m, ji, U)
	a = m.M
	b = m.StepsLeft
	if si != 0 {
		sj = *(*int32)(unsafe.Add(a, uint32(O)+16))
		jj = sj
		goto iI
	}
	eG = 0
	goto aR
iJ:
	sk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	base.MemoryCopy(m, sk+jj, bI, U)
	goto iK
iz:
	m.StepsLeft = b - 1
	sn = Fn1106(m, ji, U)
	a = m.M
	b = m.StepsLeft
	if sn != 0 {
		so = *(*int32)(unsafe.Add(a, uint32(O)+16))
		jk = so
		goto iA
	}
	eG = 0
	goto aR
iC:
	cI = bI
	goto iD
iE:
	jm = jl
	goto iF
iG:
	if bI == jh {
		goto T
	}
	eE = jn
	eF = cI
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(sp)
	jo = eF + 1
	if uint32(jo) < uint32(U+cI) {
		eE = eE + 2
		eF = jo
		goto iL
	}
	goto T
hZ:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	ss = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(ss) < uint32(V+aK) {
		goto iM
	}
	ju = aK
iN:
	if V != 0 {
		goto iO
	}
iP:
	sw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = sw + V
	goto Q
iM:
	m.StepsLeft = b - 1
	st = Fn1105(m, jt, V)
	a = m.M
	b = m.StepsLeft
	if st != 0 {
		su = *(*int32)(unsafe.Add(a, uint32(o)+16))
		ju = su
		goto iN
	}
	eL = 0
	goto aO
iO:
	sv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	base.MemoryCopy(m, sv+ju, bJ, V)
	goto iP
hX:
	m.StepsLeft = b - 1
	sy = Fn1106(m, jt, V)
	a = m.M
	b = m.StepsLeft
	if sy != 0 {
		sz = *(*int32)(unsafe.Add(a, uint32(o)+16))
		jv = sz
		goto hY
	}
	eL = 0
	goto aO
h0:
	cL = bJ
	goto h1
h2:
	jx = jw
	goto h3
h4:
	if bJ == js {
		goto Q
	}
	eJ = jy
	eK = cL
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	*(*uint16)(unsafe.Add(a, uint32(eJ))) = uint16(sA)
	jz = eK + 1
	if uint32(jz) < uint32(V+cL) {
		eJ = eJ + 2
		eK = jz
		goto iQ
	}
	goto Q
h8:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	sC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(sC) < uint32(W+aL) {
		goto iR
	}
	jB = aL
iS:
	if W != 0 {
		goto iT
	}
iU:
	sG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = sG + W
	goto R
iR:
	m.StepsLeft = b - 1
	sD = Fn1105(m, jA, W)
	a = m.M
	b = m.StepsLeft
	if sD != 0 {
		sE = *(*int32)(unsafe.Add(a, uint32(o)+16))
		jB = sE
		goto iS
	}
	eP = 0
	goto aP
iT:
	sF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	base.MemoryCopy(m, sF+jB, aj, W)
	goto iU
h6:
	m.StepsLeft = b - 1
	sI = Fn1106(m, jA, W)
	a = m.M
	b = m.StepsLeft
	if sI != 0 {
		sJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
		jC = sJ
		goto h7
	}
	eP = 0
	goto aP
h9:
	cM = aj
	goto ia
ib:
	jE = jD
	goto ic
id:
	if aj == jq {
		goto R
	}
	eN = jF
	eO = cM
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	*(*uint16)(unsafe.Add(a, uint32(eN))) = uint16(sK)
	jG = eO + 1
	if uint32(jG) < uint32(W+cM) {
		eN = eN + 2
		eO = jG
		goto iV
	}
	goto R
ij:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	sM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(sM) < uint32(Y+aM) {
		goto iW
	}
	jM = aM
iX:
	if Y != 0 {
		goto iY
	}
iZ:
	sQ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = sQ + Y
	goto S
iW:
	m.StepsLeft = b - 1
	sN = Fn1105(m, jL, Y)
	a = m.M
	b = m.StepsLeft
	if sN != 0 {
		sO = *(*int32)(unsafe.Add(a, uint32(X)+16))
		jM = sO
		goto iX
	}
	eU = 0
	goto aQ
iY:
	sP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	base.MemoryCopy(m, sP+jM, bK, Y)
	goto iZ
ih:
	m.StepsLeft = b - 1
	sS = Fn1106(m, jL, Y)
	a = m.M
	b = m.StepsLeft
	if sS != 0 {
		sT = *(*int32)(unsafe.Add(a, uint32(X)+16))
		jN = sT
		goto ii
	}
	eU = 0
	goto aQ
ik:
	cN = bK
	goto il
im:
	jP = jO
	goto in
io:
	if bK == jK {
		goto S
	}
	eS = jQ
	eT = cN
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	*(*uint16)(unsafe.Add(a, uint32(eS))) = uint16(sU)
	jR = eT + 1
	if uint32(jR) < uint32(Y+cN) {
		eS = eS + 2
		eT = jR
		goto i0
	}
	goto S
ip:
	sV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+112))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[7])))
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+448))
	E = sY
	goto i
iq:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sZ = *(*int32)(unsafe.Add(a, uint32(bL)+160))
	jU = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+160)) = sZ + jU
	jV = 0
	m.StepsLeft = b - 1
	Fn11038(m, bL, 129, jV, jU)
	a = m.M
	b = m.StepsLeft
	s0 = *(*int32)(unsafe.Add(a, uint32(bL)+160))
	*(*int32)(unsafe.Add(a, uint32(bL)+160)) = s0 - 1
	E = jV
	goto i
ir:
	m.StepsLeft = b - 1
	s2 = Fn5137(m, c+44, jW, 0)
	a = m.M
	b = m.StepsLeft
	E = s2
	goto i
aS:
	m.StepsLeft = b - 1
	Fn1062(m, jZ)
	a = m.M
	b = m.StepsLeft
	e = E
	goto a
bz:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if jY == ey {
		e = E
		goto a
	}
	jZ = jY
	goto aS
by:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if jX != ey {
		jZ = jX
		goto aS
	}
	e = E
	goto a
dg:
	if uint32(cP) < uint32(t) {
		goto i1
	}
	aN = cP
i2:
	if uint32(aN) <= 1073741822 {
		goto i3
	}
i4:
	if l0 != 0 {
		goto i5
	}
i6:
	p = a7
	goto e
dc:
	j1 = 0
	goto dd
de:
	j2 = j1
	goto df
dh:
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	j3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s6 + j3
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s7 - j3
	goto di
i7:
	if aN != 0 {
		goto i8
	}
i9:
	j5 = -1
	j6 = 1
	if uint32(eW) < uint32(aN) {
		goto ja
	}
	eX = eW
jb:
	if uint32(eX) < 81 {
		Z = a7
		bM = j5
		bN = j6
		goto s
	}
	m.StepsLeft = b - 1
	tb = Fn1105(m, aZ, eX-8)
	a = m.M
	b = m.StepsLeft
	if tb != 0 {
		Z = a7
		bM = j5
		bN = j6
		goto s
	}
	p = a7
	goto e
i1:
	aN = 0
	goto i2
i3:
	eW = aN + 8
	s8 = base.B2i32(uint32(eW) < uint32(aN))
	if s8 == 0 {
		goto i7
	}
	goto i4
i5:
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	j4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s9 + j4
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ta - j4
	goto i6
i8:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aN
	goto i9
ja:
	eX = 0
	goto jb
cL:
	eY = d + 8
	goto cM
cN:
	bO = 0
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	tc = Fn2015(m, c+44, bM, bO, bO, d, y, a0)
	a = m.M
	b = m.StepsLeft
	if tc == 0 {
		p = Z
		goto e
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bO+eY))))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	td = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if td == 1 {
		goto jd
	}
	if cR == j8 {
		goto je
	}
	ka = cR
jf:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(tj+ka<<1))) = uint16(j7)
jg:
	tk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = tk + kb
	kc = bO + kb
	if t != kc {
		bO = kc
		goto jc
	}
	goto aj
jd:
	if cR == j8 {
		goto jh
	}
	j9 = cR
ji:
	tg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(j9+tg))) = uint8(j7)
	goto jg
jh:
	m.StepsLeft = b - 1
	te = Fn1105(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if te == 0 {
		p = Z
		goto e
	}
	tf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j9 = tf
	goto ji
je:
	m.StepsLeft = b - 1
	th = Fn1106(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if th == 0 {
		p = Z
		goto e
	}
	ti = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ka = ti
	goto jf
cS:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	tm = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(tm) < uint32(ab+aO) {
		goto jj
	}
	kf = aO
jk:
	if ab != 0 {
		goto jl
	}
jm:
	tq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = tq + ab
	goto J
jj:
	m.StepsLeft = b - 1
	tn = Fn1105(m, ke, ab)
	a = m.M
	b = m.StepsLeft
	if tn != 0 {
		to = *(*int32)(unsafe.Add(a, uint32(aa)+16))
		kf = to
		goto jk
	}
	e3 = 0
	goto ak
jl:
	tp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	base.MemoryCopy(m, tp+kf, y, ab)
	goto jm
cQ:
	m.StepsLeft = b - 1
	ts = Fn1106(m, ke, ab)
	a = m.M
	b = m.StepsLeft
	if ts != 0 {
		tt = *(*int32)(unsafe.Add(a, uint32(aa)+16))
		kg = tt
		goto cR
	}
	e3 = 0
	goto ak
cT:
	cS = y
	goto cU
cV:
	ki = kh
	goto cW
cX:
	if y == cQ {
		goto J
	}
	e1 = kj
	e2 = cS
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	*(*uint16)(unsafe.Add(a, uint32(e1))) = uint16(tu)
	kk = e2 + 1
	if uint32(kk) < uint32(ab+cS) {
		e1 = e1 + 2
		e2 = kk
		goto jn
	}
	goto J
cY:
	if cT == km {
		goto jo
	}
	kn = cT
jp:
	ty = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(ty+kn<<1))) = uint16(kl)
	goto c1
jo:
	m.StepsLeft = b - 1
	tw = Fn1106(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if tw == 0 {
		p = Z
		goto e
	}
	tx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kn = tx
	goto jp
cZ:
	m.StepsLeft = b - 1
	tz = Fn1105(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if tz == 0 {
		p = Z
		goto e
	}
	tA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ko = tA
	goto c0
am:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if kx == ky {
		goto jq
	}
	if 1073741823 <= uint32(kx-ky) {
		goto jr
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if tU == 1 {
		goto js
	}
	m.StepsLeft = b - 1
	tW = Fn5138(m, c+44, kB, 0)
	a = m.M
	b = m.StepsLeft
	p = tW
	goto e
c2:
	m.StepsLeft = b - 1
	tD = Fn2015(m, c+44, bM, t, t, d, y, a0)
	a = m.M
	b = m.StepsLeft
	if tD != 0 {
		goto am
	}
	p = Z
	goto e
c6:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	tF = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if uint32(tF) < uint32(ad+aP) {
		goto jt
	}
	kr = aP
ju:
	if ad != 0 {
		goto jv
	}
jw:
	tJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = tJ + ad
	goto K
jt:
	m.StepsLeft = b - 1
	tG = Fn1105(m, kq, ad)
	a = m.M
	b = m.StepsLeft
	if tG != 0 {
		tH = *(*int32)(unsafe.Add(a, uint32(ac)+16))
		kr = tH
		goto ju
	}
	e8 = 0
	goto al
jv:
	tI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	base.MemoryCopy(m, tI+kr, y, ad)
	goto jw
c4:
	m.StepsLeft = b - 1
	tL = Fn1106(m, kq, ad)
	a = m.M
	b = m.StepsLeft
	if tL != 0 {
		tM = *(*int32)(unsafe.Add(a, uint32(ac)+16))
		ks = tM
		goto c5
	}
	e8 = 0
	goto al
c7:
	cU = y
	goto c8
c9:
	ku = kt
	goto da
db:
	if y == cQ {
		goto K
	}
	e6 = kv
	e7 = cU
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(tN)
	kw = e7 + 1
	if uint32(kw) < uint32(ad+cU) {
		e6 = e6 + 2
		e7 = kw
		goto jx
	}
	goto K
jq:
	tO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+112))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[7])))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+448))
	p = tR
	goto e
jr:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tS = *(*int32)(unsafe.Add(a, uint32(bP)+160))
	kz = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+160)) = tS + kz
	kA = 0
	m.StepsLeft = b - 1
	Fn11038(m, bP, 129, kA, kz)
	a = m.M
	b = m.StepsLeft
	tT = *(*int32)(unsafe.Add(a, uint32(bP)+160))
	*(*int32)(unsafe.Add(a, uint32(bP)+160)) = tT - 1
	p = kA
	goto e
js:
	m.StepsLeft = b - 1
	tV = Fn5137(m, c+44, kB, 0)
	a = m.M
	b = m.StepsLeft
	p = tV
	goto e
aT:
	m.StepsLeft = b - 1
	Fn1062(m, kE)
	a = m.M
	b = m.StepsLeft
	e = p
	goto a
cK:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kD == dl {
		e = p
		goto a
	}
	kE = kD
	goto aT
cJ:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kC != dl {
		kE = kC
		goto aT
	}
	e = p
	goto a
cG:
	if uint32(cW) < uint32(s) {
		goto jy
	}
	aQ = cW
jz:
	if uint32(aQ) <= 1073741822 {
		goto jA
	}
jB:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a8 != 0 {
		goto jC
	}
jD:
	n = e9
	goto d
cC:
	kG = 0
	goto cD
cE:
	kH = kG
	goto cF
cH:
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	kI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = tZ + kI
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = t0 - kI
	goto cI
jE:
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(t5) < uint32(aQ) {
		goto jF
	}
jG:
	if uint32(fb) < uint32(aQ) {
		goto jH
	}
	bQ = fb
jI:
	bR = 1
	kK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if t6 == bR {
		goto jJ
	}
	kM = -1
	if uint32(bQ) <= uint32(kK) {
		am = bR
		an = kM
		goto l
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	ua = Fn1106(m, aw, bQ-t9)
	a = m.M
	b = m.StepsLeft
	if ua != 0 {
		am = bR
		an = kM
		goto l
	}
	n = 0
	goto d
jy:
	aQ = 0
	goto jz
jA:
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	fb = aQ + t1
	t2 = base.B2i32(uint32(fb) < uint32(aQ))
	if t2 == 0 {
		goto jE
	}
	goto jB
jC:
	t3 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	kJ = 1
	*(*int32)(unsafe.Add(a, uint32(a8)+160)) = t3 + kJ
	m.StepsLeft = b - 1
	Fn1069(m, a8, 129, 0)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	*(*int32)(unsafe.Add(a, uint32(a8)+160)) = t4 - kJ
	goto jD
jF:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aQ
	goto jG
jH:
	bQ = 0
	goto jI
jJ:
	kL = -1
	if uint32(bQ) <= uint32(kK) {
		am = bR
		an = kL
		goto l
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	t8 = Fn1105(m, aw, bQ-t7)
	a = m.M
	b = m.StepsLeft
	if t8 != 0 {
		am = bR
		an = kL
		goto l
	}
	n = 0
	goto d
ci:
	fc = d + 8
	goto cj
ck:
	bS = 0
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ub = Fn2016(m, c+44, an, bS, bS, d, K, al)
	a = m.M
	b = m.StepsLeft
	if ub == 0 {
		goto jL
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bS+fc))))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uc = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uc == 1 {
		goto jM
	}
	if cX == kO {
		goto jN
	}
	kQ = cX
jO:
	ui = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(ui+kQ<<1))) = uint16(kN)
jP:
	uj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = uj + kR
	kS = bS + kR
	if s != kS {
		bS = kS
		goto jK
	}
	goto af
jL:
	n = 0
	goto d
jM:
	if cX == kO {
		goto jQ
	}
	kP = cX
jR:
	uf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(kP+uf))) = uint8(kN)
	goto jP
jQ:
	m.StepsLeft = b - 1
	ud = Fn1105(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	if ud != 0 {
		ue = *(*int32)(unsafe.Add(a, uint32(c)+60))
		kP = ue
		goto jR
	}
	n = 0
	goto d
jN:
	m.StepsLeft = b - 1
	ug = Fn1106(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	if ug != 0 {
		uh = *(*int32)(unsafe.Add(a, uint32(c)+60))
		kQ = uh
		goto jO
	}
	n = 0
	goto d
aU:
	bU = 1
	goto q
ag:
	us = *(*int32)(unsafe.Add(a, uint32(F)+20))
	k2 = kW - fe
	ff = int32(uint32(k2) >> 1)
	k3 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(us) < uint32(ff+k3) {
		goto jS
	}
	k4 = k3
jT:
	k5 = k2 & -2
	if k5 != 0 {
		goto jU
	}
jV:
	uw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = uw + ff
	goto aU
cm:
	bU = 1
	goto q
co:
	kY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ul = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if kY == ul {
		goto jW
	}
	kZ = kX
	k0 = kY
jX:
	up = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(up+k0))) = uint8(kZ)
	uq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = uq + 1
	k1 = bT + 2
	if uint32(k1) < uint32(kW) {
		bT = k1
		goto cn
	}
	goto aU
jW:
	m.StepsLeft = b - 1
	um = Fn1105(m, kU, 1)
	a = m.M
	b = m.StepsLeft
	if um != 0 {
		un = *(*int32)(unsafe.Add(a, uint32(F)+16))
		uo = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
		kZ = uo
		k0 = un
		goto jX
	}
	bU = 0
	goto q
jS:
	m.StepsLeft = b - 1
	ut = Fn1106(m, kU, ff)
	a = m.M
	b = m.StepsLeft
	if ut != 0 {
		uu = *(*int32)(unsafe.Add(a, uint32(F)+16))
		k4 = uu
		goto jT
	}
	bU = 0
	goto q
jU:
	uv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	base.MemoryCopy(m, uv+k4<<1, fe, k5)
	goto jV
cp:
	n = 0
	goto d
cq:
	if cY == k7 {
		goto jY
	}
	k8 = cY
jZ:
	uA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(uA+k8<<1))) = uint16(k6)
	goto ct
jY:
	m.StepsLeft = b - 1
	uy = Fn1106(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	if uy != 0 {
		uz = *(*int32)(unsafe.Add(a, uint32(c)+60))
		k8 = uz
		goto jZ
	}
	n = 0
	goto d
cr:
	m.StepsLeft = b - 1
	uB = Fn1105(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	if uB != 0 {
		uC = *(*int32)(unsafe.Add(a, uint32(c)+60))
		k9 = uC
		goto cs
	}
	n = 0
	goto d
cu:
	m.StepsLeft = b - 1
	uF = Fn2016(m, c+44, an, s, s, d, K, al)
	a = m.M
	b = m.StepsLeft
	if uF != 0 {
		goto cy
	}
	n = 0
	goto d
aV:
	bW = 1
	goto r
ah:
	uO = *(*int32)(unsafe.Add(a, uint32(G)+20))
	lj = ld - fh
	fi = int32(uint32(lj) >> 1)
	lk = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if uint32(uO) < uint32(fi+lk) {
		goto j0
	}
	ll = lk
j1:
	lm = lj & -2
	if lm != 0 {
		goto j2
	}
j3:
	uS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = uS + fi
	goto aV
cv:
	bW = 1
	goto r
cx:
	lf = *(*int32)(unsafe.Add(a, uint32(G)+16))
	uH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if lf == uH {
		goto j4
	}
	lg = le
	lh = lf
j5:
	uL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint8)(unsafe.Add(a, uint32(uL+lh))) = uint8(lg)
	uM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = uM + 1
	li = bV + 2
	if uint32(li) < uint32(ld) {
		bV = li
		goto cw
	}
	goto aV
j4:
	m.StepsLeft = b - 1
	uI = Fn1105(m, lb, 1)
	a = m.M
	b = m.StepsLeft
	if uI != 0 {
		uJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
		uK = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
		lg = uK
		lh = uJ
		goto j5
	}
	bW = 0
	goto r
j0:
	m.StepsLeft = b - 1
	uP = Fn1106(m, lb, fi)
	a = m.M
	b = m.StepsLeft
	if uP != 0 {
		uQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
		ll = uQ
		goto j1
	}
	bW = 0
	goto r
j2:
	uR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	base.MemoryCopy(m, uR+ll<<1, fh, lm)
	goto j3
cz:
	uT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+112))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[7])))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+448))
	n = uW
	goto d
cA:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uX = *(*int32)(unsafe.Add(a, uint32(bX)+160))
	lp = 1
	*(*int32)(unsafe.Add(a, uint32(bX)+160)) = uX + lp
	lq = 0
	m.StepsLeft = b - 1
	Fn11038(m, bX, 129, lq, lp)
	a = m.M
	b = m.StepsLeft
	uY = *(*int32)(unsafe.Add(a, uint32(bX)+160))
	*(*int32)(unsafe.Add(a, uint32(bX)+160)) = uY - 1
	n = lq
	goto d
cB:
	m.StepsLeft = b - 1
	u0 = Fn5137(m, c+44, lr, 0)
	a = m.M
	b = m.StepsLeft
	n = u0
	goto d
aW:
	m.StepsLeft = b - 1
	Fn1062(m, lu)
	a = m.M
	b = m.StepsLeft
	e = n
	goto a
ch:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if lt == di {
		e = n
		goto a
	}
	lu = lt
	goto aW
cg:
	ls = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ls != di {
		lu = ls
		goto aW
	}
	e = n
	goto a
cd:
	if uint32(c0) < uint32(r) {
		goto j6
	}
	aR = c0
j7:
	if uint32(aR) <= 1073741822 {
		goto j8
	}
j9:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a9 != 0 {
		goto ka
	}
kb:
	j = fj
	goto c
b9:
	lw = 0
	goto ca
cb:
	lx = lw
	goto cc
ce:
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ly = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = u4 + ly
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = u5 - ly
	goto cf
kc:
	va = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(va) < uint32(aR) {
		goto kd
	}
ke:
	if uint32(fl) < uint32(aR) {
		goto kf
	}
	bY = fl
kg:
	bZ = 1
	lA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	vb = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if vb == bZ {
		goto kh
	}
	lC = -1
	if uint32(bY) <= uint32(lA) {
		ao = bZ
		ap = lC
		goto k
	}
	ve = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	vf = Fn1106(m, au, bY-ve)
	a = m.M
	b = m.StepsLeft
	if vf != 0 {
		ao = bZ
		ap = lC
		goto k
	}
	j = 0
	goto c
j6:
	aR = 0
	goto j7
j8:
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	fl = aR + u6
	u7 = base.B2i32(uint32(fl) < uint32(aR))
	if u7 == 0 {
		goto kc
	}
	goto j9
ka:
	u8 = *(*int32)(unsafe.Add(a, uint32(a9)+160))
	lz = 1
	*(*int32)(unsafe.Add(a, uint32(a9)+160)) = u8 + lz
	m.StepsLeft = b - 1
	Fn1069(m, a9, 129, 0)
	a = m.M
	b = m.StepsLeft
	u9 = *(*int32)(unsafe.Add(a, uint32(a9)+160))
	*(*int32)(unsafe.Add(a, uint32(a9)+160)) = u9 - lz
	goto kb
kd:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aR
	goto ke
kf:
	bY = 0
	goto kg
kh:
	lB = -1
	if uint32(bY) <= uint32(lA) {
		ao = bZ
		ap = lB
		goto k
	}
	vc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	vd = Fn1105(m, au, bY-vc)
	a = m.M
	b = m.StepsLeft
	if vd != 0 {
		ao = bZ
		ap = lB
		goto k
	}
	j = 0
	goto c
F:
	if ao == 0 {
		goto ki
	}
	ag = c + 44
	ah = c1 - x
	lX = c + 48
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	vO = *(*int32)(unsafe.Add(a, uint32(ag)+104))
	if vO == 1 {
		goto kj
	}
	vU = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if uint32(vU-aT) < uint32(ah) {
		goto kk
	}
	lZ = aT
kl:
	fv = lZ + ah
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = fv
	if uint32(fv) < uint32(aT) {
		goto km
	}
	if x != 0 {
		goto kn
	}
	c4 = 1
ko:
	l3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if l3 != 0 {
		goto kp
	}
	l4 = 2
kq:
	l5 = aT<<1 + l4
	if uint32(ah) <= 15 {
		goto kr
	}
	m.StepsLeft = b - 1
	Fn315(m, c4, ah, l5, fv-aT)
	a = m.M
	b = m.StepsLeft
U:
	fy = 1
aX:
	if fy == 0 {
		j = 0
		goto c
	}
ks:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if l7 == l8 {
		goto kt
	}
	if 1073741823 <= uint32(l7-l8) {
		goto ku
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if v4 == 1 {
		goto kv
	}
	m.StepsLeft = b - 1
	v6 = Fn5138(m, c+44, mb, 0)
	a = m.M
	b = m.StepsLeft
	j = v6
	goto c
bU:
	fm = d + 8
	goto bV
bW:
	fn = fm
	c2 = 0
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	vg = Fn2015(m, c+44, ap, c2, c2, d, x, aW)
	a = m.M
	b = m.StepsLeft
	if vg == 0 {
		goto kx
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	vh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if vh != 1 {
		goto aY
	}
	if uint32(fo) <= 255 {
		goto ky
	}
	m.StepsLeft = b - 1
	vm = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if vm != 0 {
		goto aY
	}
	j = 0
	goto c
kx:
	j = 0
	goto c
aZ:
	vr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = vr + lH
	lI = c2 + lH
	if r != lI {
		fn = fn + 2
		c2 = lI
		goto kw
	}
	goto F
aY:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if lF == vn {
		goto kz
	}
	lG = lF
kA:
	vq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(vq+lG<<1))) = uint16(fo)
	goto aZ
ky:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if lD == vi {
		goto kB
	}
	lE = lD
kC:
	vl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(lE+vl))) = uint8(fo)
	goto aZ
kB:
	m.StepsLeft = b - 1
	vj = Fn1105(m, au, 1)
	a = m.M
	b = m.StepsLeft
	if vj != 0 {
		vk = *(*int32)(unsafe.Add(a, uint32(c)+60))
		lE = vk
		goto kC
	}
	j = 0
	goto c
kz:
	m.StepsLeft = b - 1
	vo = Fn1106(m, au, 1)
	a = m.M
	b = m.StepsLeft
	if vo != 0 {
		vp = *(*int32)(unsafe.Add(a, uint32(c)+60))
		lG = vp
		goto kA
	}
	j = 0
	goto c
b1:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	vt = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(vt) < uint32(af+aS) {
		goto kD
	}
	lL = aS
kE:
	if af != 0 {
		goto kF
	}
kG:
	vx = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = vx + af
	goto G
kD:
	m.StepsLeft = b - 1
	vu = Fn1105(m, lK, af)
	a = m.M
	b = m.StepsLeft
	if vu != 0 {
		vv = *(*int32)(unsafe.Add(a, uint32(ae)+16))
		lL = vv
		goto kE
	}
	ft = 0
	goto ac
kF:
	vw = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	base.MemoryCopy(m, vw+lL, x, af)
	goto kG
bZ:
	m.StepsLeft = b - 1
	vz = Fn1106(m, lK, af)
	a = m.M
	b = m.StepsLeft
	if vz != 0 {
		vA = *(*int32)(unsafe.Add(a, uint32(ae)+16))
		lM = vA
		goto b0
	}
	ft = 0
	goto ac
b2:
	c3 = x
	goto b3
b4:
	lO = lN
	goto b5
b6:
	if x == c1 {
		goto G
	}
	fr = lP
	fs = c3
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	*(*uint16)(unsafe.Add(a, uint32(fr))) = uint16(vB)
	lQ = fs + 1
	if uint32(lQ) < uint32(af+c3) {
		fr = fr + 2
		fs = lQ
		goto kH
	}
	goto G
b7:
	j = 0
	goto c
a0:
	vM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = vM + lV
	lW = lJ - lV
	if lW != 0 {
		fp = fp + 2
		lJ = lW
		goto bX
	}
	goto F
b8:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if lT == vI {
		goto kI
	}
	lU = lT
kJ:
	vL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(lU+vL))) = uint8(fu)
	goto a0
ad:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if lR == vE {
		goto kK
	}
	lS = lR
kL:
	vH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(vH+lS<<1))) = uint16(fu)
	goto a0
kK:
	m.StepsLeft = b - 1
	vF = Fn1106(m, au, 1)
	a = m.M
	b = m.StepsLeft
	if vF != 0 {
		vG = *(*int32)(unsafe.Add(a, uint32(c)+60))
		lS = vG
		goto kL
	}
	j = 0
	goto c
kI:
	m.StepsLeft = b - 1
	vJ = Fn1105(m, au, 1)
	a = m.M
	b = m.StepsLeft
	if vJ != 0 {
		vK = *(*int32)(unsafe.Add(a, uint32(c)+60))
		lU = vK
		goto kJ
	}
	j = 0
	goto c
ki:
	m.StepsLeft = b - 1
	vN = Fn2015(m, c+44, ap, r, r, d, x, aW)
	a = m.M
	b = m.StepsLeft
	if vN != 0 {
		goto ks
	}
	j = 0
	goto c
km:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
kj:
	vP = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if uint32(vP) < uint32(ah+aT) {
		goto kM
	}
	lY = aT
kN:
	if ah != 0 {
		goto kO
	}
kP:
	vT = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = vT + ah
	goto U
kM:
	m.StepsLeft = b - 1
	vQ = Fn1105(m, lX, ah)
	a = m.M
	b = m.StepsLeft
	if vQ != 0 {
		vR = *(*int32)(unsafe.Add(a, uint32(ag)+16))
		lY = vR
		goto kN
	}
	fy = 0
	goto aX
kO:
	vS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	base.MemoryCopy(m, vS+lY, x, ah)
	goto kP
kk:
	m.StepsLeft = b - 1
	vV = Fn1106(m, lX, ah)
	a = m.M
	b = m.StepsLeft
	if vV != 0 {
		vW = *(*int32)(unsafe.Add(a, uint32(ag)+16))
		lZ = vW
		goto kl
	}
	fy = 0
	goto aX
kn:
	c4 = x
	goto ko
kp:
	l4 = l3
	goto kq
kr:
	if x == c1 {
		goto U
	}
	fw = l5
	fx = c4
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(vX)
	l6 = fx + 1
	if uint32(l6) < uint32(ah+c4) {
		fw = fw + 2
		fx = l6
		goto kQ
	}
	goto U
kt:
	vY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+112))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[7])))
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+448))
	j = v1
	goto c
ku:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v2 = *(*int32)(unsafe.Add(a, uint32(b0)+160))
	l9 = 1
	*(*int32)(unsafe.Add(a, uint32(b0)+160)) = v2 + l9
	ma = 0
	m.StepsLeft = b - 1
	Fn11038(m, b0, 129, ma, l9)
	a = m.M
	b = m.StepsLeft
	v3 = *(*int32)(unsafe.Add(a, uint32(b0)+160))
	*(*int32)(unsafe.Add(a, uint32(b0)+160)) = v3 - 1
	j = ma
	goto c
kv:
	m.StepsLeft = b - 1
	v5 = Fn5137(m, c+44, mb, 0)
	a = m.M
	b = m.StepsLeft
	j = v5
	goto c
a1:
	m.StepsLeft = b - 1
	Fn1062(m, me)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
bT:
	md = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if md == df {
		e = j
		goto a
	}
	me = md
	goto a1
bS:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if mc != df {
		me = mc
		goto a1
	}
	e = j
	goto a
bP:
	if uint32(c6) < uint32(q) {
		goto kR
	}
	aU = c6
kS:
	if uint32(aU) <= 1073741822 {
		goto kT
	}
kU:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ba != 0 {
		goto kV
	}
kW:
	k = fz
	goto b
bL:
	mg = 0
	goto bM
bN:
	mh = mg
	goto bO
bQ:
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	mi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = v9 + mi
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = wa - mi
	goto bR
kX:
	wf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(wf) < uint32(aU) {
		goto kY
	}
kZ:
	if uint32(fB) < uint32(aU) {
		goto k0
	}
	b1 = fB
k1:
	b2 = 1
	mk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	wg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if wg == b2 {
		goto k2
	}
	mm = -1
	if uint32(b1) <= uint32(mk) {
		aq = b2
		ar = mm
		goto j
	}
	wj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	wk = Fn1106(m, at, b1-wj)
	a = m.M
	b = m.StepsLeft
	if wk != 0 {
		aq = b2
		ar = mm
		goto j
	}
	k = 0
	goto b
kR:
	aU = 0
	goto kS
kT:
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	fB = aU + wb
	wc = base.B2i32(uint32(fB) < uint32(aU))
	if wc == 0 {
		goto kX
	}
	goto kU
kV:
	wd = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	mj = 1
	*(*int32)(unsafe.Add(a, uint32(ba)+160)) = wd + mj
	m.StepsLeft = b - 1
	Fn1069(m, ba, 129, 0)
	a = m.M
	b = m.StepsLeft
	we = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	*(*int32)(unsafe.Add(a, uint32(ba)+160)) = we - mj
	goto kW
kY:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aU
	goto kZ
k0:
	b1 = 0
	goto k1
k2:
	ml = -1
	if uint32(b1) <= uint32(mk) {
		aq = b2
		ar = ml
		goto j
	}
	wh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	wi = Fn1105(m, at, b1-wh)
	a = m.M
	b = m.StepsLeft
	if wi != 0 {
		aq = b2
		ar = ml
		goto j
	}
	k = 0
	goto b
D:
	if aq == 0 {
		goto k3
	}
	I = c + 44
	mM = c + 48
	mN = 1
	mO = J + ak<<(uint(mN)%32)
	wW = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if wW != mN {
		fJ = J
		goto a2
	}
	if ak == 0 {
		goto k4
	}
	b5 = J
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if uint32(mP) <= 255 {
		goto k6
	}
	m.StepsLeft = b - 1
	w3 = Fn5134(m, I)
	a = m.M
	b = m.StepsLeft
	if w3 != 0 {
		fJ = b5
		goto a2
	}
	b6 = 0
B:
	if b6 == 0 {
		k = 0
		goto b
	}
k7:
	mY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if mY == mZ {
		goto k8
	}
	if 1073741823 <= uint32(mY-mZ) {
		goto k9
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if xf == 1 {
		goto la
	}
	m.StepsLeft = b - 1
	xh = Fn5138(m, c+44, m2, 0)
	a = m.M
	b = m.StepsLeft
	k = xh
	goto b
bC:
	fC = d + 8
	goto bD
bE:
	fD = fC
	c7 = 0
lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	wl = Fn2016(m, c+44, ar, c7, c7, d, J, ak)
	a = m.M
	b = m.StepsLeft
	if wl == 0 {
		goto lc
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(fD))))
	wm = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if wm != 1 {
		goto a3
	}
	if uint32(fE) <= 255 {
		goto ld
	}
	m.StepsLeft = b - 1
	wr = Fn5134(m, c+44)
	a = m.M
	b = m.StepsLeft
	if wr != 0 {
		goto a3
	}
	k = 0
	goto b
lc:
	k = 0
	goto b
a4:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mr = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ww + mr
	ms = c7 + mr
	if q != ms {
		fD = fD + 2
		c7 = ms
		goto lb
	}
	goto D
a3:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ws = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mp == ws {
		goto le
	}
	mq = mp
lf:
	wv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(wv+mq<<1))) = uint16(fE)
	goto a4
ld:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	wn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mn == wn {
		goto lg
	}
	mo = mn
lh:
	wq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(mo+wq))) = uint8(fE)
	goto a4
lg:
	m.StepsLeft = b - 1
	wo = Fn1105(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if wo != 0 {
		wp = *(*int32)(unsafe.Add(a, uint32(c)+60))
		mo = wp
		goto lh
	}
	k = 0
	goto b
le:
	m.StepsLeft = b - 1
	wt = Fn1106(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if wt != 0 {
		wu = *(*int32)(unsafe.Add(a, uint32(c)+60))
		mq = wu
		goto lf
	}
	k = 0
	goto b
a5:
	b4 = 1
	goto p
Z:
	wF = *(*int32)(unsafe.Add(a, uint32(H)+20))
	mC = mw - fG
	fH = int32(uint32(mC) >> 1)
	mD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if uint32(wF) < uint32(fH+mD) {
		goto li
	}
	mE = mD
lj:
	mF = mC & -2
	if mF != 0 {
		goto lk
	}
ll:
	wJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = wJ + fH
	goto a5
bG:
	b4 = 1
	goto p
bI:
	my = *(*int32)(unsafe.Add(a, uint32(H)+16))
	wy = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if my == wy {
		goto lm
	}
	mz = mx
	mA = my
ln:
	wC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*uint8)(unsafe.Add(a, uint32(wC+mA))) = uint8(mz)
	wD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = wD + 1
	mB = b3 + 2
	if uint32(mB) < uint32(mw) {
		b3 = mB
		goto bH
	}
	goto a5
lm:
	m.StepsLeft = b - 1
	wz = Fn1105(m, mu, 1)
	a = m.M
	b = m.StepsLeft
	if wz != 0 {
		wA = *(*int32)(unsafe.Add(a, uint32(H)+16))
		wB = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
		mz = wB
		mA = wA
		goto ln
	}
	b4 = 0
	goto p
li:
	m.StepsLeft = b - 1
	wG = Fn1106(m, mu, fH)
	a = m.M
	b = m.StepsLeft
	if wG != 0 {
		wH = *(*int32)(unsafe.Add(a, uint32(H)+16))
		mE = wH
		goto lj
	}
	b4 = 0
	goto p
lk:
	wI = *(*int32)(unsafe.Add(a, uint32(H)+12))
	base.MemoryCopy(m, wI+mE<<1, fG, mF)
	goto ll
bJ:
	k = 0
	goto b
a6:
	wU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = wU + mK
	mL = mt - mK
	if mL != 0 {
		fF = fF + 2
		mt = mL
		goto bF
	}
	goto D
bK:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mI == wQ {
		goto lo
	}
	mJ = mI
lp:
	wT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(mJ+wT))) = uint8(fI)
	goto a6
aa:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	wM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mG == wM {
		goto lq
	}
	mH = mG
lr:
	wP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint16)(unsafe.Add(a, uint32(wP+mH<<1))) = uint16(fI)
	goto a6
lq:
	m.StepsLeft = b - 1
	wN = Fn1106(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if wN != 0 {
		wO = *(*int32)(unsafe.Add(a, uint32(c)+60))
		mH = wO
		goto lr
	}
	k = 0
	goto b
lo:
	m.StepsLeft = b - 1
	wR = Fn1105(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if wR != 0 {
		wS = *(*int32)(unsafe.Add(a, uint32(c)+60))
		mJ = wS
		goto lp
	}
	k = 0
	goto b
k3:
	m.StepsLeft = b - 1
	wV = Fn2016(m, c+44, ar, q, q, d, J, ak)
	a = m.M
	b = m.StepsLeft
	if wV != 0 {
		goto k7
	}
	k = 0
	goto b
a7:
	b6 = 1
	goto B
a2:
	w4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	mU = mO - fJ
	fK = int32(uint32(mU) >> 1)
	mV = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if uint32(w4) < uint32(fK+mV) {
		goto ls
	}
	mW = mV
lt:
	mX = mU & -2
	if mX != 0 {
		goto lu
	}
lv:
	w8 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = w8 + fK
	goto a7
k4:
	b6 = 1
	goto B
k6:
	mQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	wX = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if mQ == wX {
		goto lw
	}
	mR = mP
	mS = mQ
lx:
	w1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*uint8)(unsafe.Add(a, uint32(w1+mS))) = uint8(mR)
	w2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = w2 + 1
	mT = b5 + 2
	if uint32(mT) < uint32(mO) {
		b5 = mT
		goto k5
	}
	goto a7
lw:
	m.StepsLeft = b - 1
	wY = Fn1105(m, mM, 1)
	a = m.M
	b = m.StepsLeft
	if wY != 0 {
		wZ = *(*int32)(unsafe.Add(a, uint32(I)+16))
		w0 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
		mR = w0
		mS = wZ
		goto lx
	}
	b6 = 0
	goto B
ls:
	m.StepsLeft = b - 1
	w5 = Fn1106(m, mM, fK)
	a = m.M
	b = m.StepsLeft
	if w5 != 0 {
		w6 = *(*int32)(unsafe.Add(a, uint32(I)+16))
		mW = w6
		goto lt
	}
	b6 = 0
	goto B
lu:
	w7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	base.MemoryCopy(m, w7+mW<<1, fJ, mX)
	goto lv
k8:
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+112))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[7])))
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+448))
	k = xc
	goto b
k9:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xd = *(*int32)(unsafe.Add(a, uint32(b7)+160))
	m0 = 1
	*(*int32)(unsafe.Add(a, uint32(b7)+160)) = xd + m0
	m1 = 0
	m.StepsLeft = b - 1
	Fn11038(m, b7, 129, m1, m0)
	a = m.M
	b = m.StepsLeft
	xe = *(*int32)(unsafe.Add(a, uint32(b7)+160))
	*(*int32)(unsafe.Add(a, uint32(b7)+160)) = xe - 1
	k = m1
	goto b
la:
	m.StepsLeft = b - 1
	xg = Fn5137(m, c+44, m2, 0)
	a = m.M
	b = m.StepsLeft
	k = xg
	goto b
a8:
	m.StepsLeft = b - 1
	Fn1062(m, m5)
	a = m.M
	b = m.StepsLeft
	e = k
	goto a
bB:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if m4 == dc {
		e = k
		goto a
	}
	m5 = m4
	goto a8
bA:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if m3 != dc {
		m5 = m3
		goto a8
	}
	e = k
	goto a
bd:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c8) | -489626271744
	goto be
}
func Fn5955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s7, A, X, s8, s9, ta, tb, jc, tc, td, te, be, tf, tg, th int32
	var ti, tj, tk, jd, tl, tm, je, tn, to, tp, jf, tq, af, ag, c, ah int32
	var jg, h, bf, el, em, jh, tr, ts, en, ji, jj, bX, jk, tt, eo, jl int32
	var tu, jm, jn, jo, tv, ep, jp, tw, jq, jr, js, jt, tx, ju, bY, ty int32
	var jv, jw, tz, bZ, tA, jx, jy, tB, bg, jz, jA, tC, tD, jB, jC, tE int32
	var jD, jE, jF, b0, jG, b1, jH, tF, tG, jI, tH, ai, eq, jJ, jK, jL int32
	var er, jM, B, tI, tJ, jN, jO, tK, jP, tL, jQ, es, et, jR, eu, jS int32
	var jT, tM, jU, jV, tN, jW, b2, jX, jY, jZ, j0, b3, ev, j1, ew, ex int32
	var j2, j3, ey, j4, j5, j6, ez, j7, eA, eB, eC, tO, j8, j9, eD, ka int32
	var tP, kb, kc, tQ, tR, tS, kd, tT, tU, tV, ke, tW, kf, tX, tY, tZ int32
	var t0, t1, eE, kg, t2, t3, t4, eF, t5, t6, kh, t7, t8, t9, aJ, b4 int32
	var b5, b6, ua, ki, eG, eH, aj, kj, kk, eI, u, eJ, kl, eK, aK, b7 int32
	var ub, eL, uc, km, ud, kn, ue, ko, uf, ug, uh, ui, uj, uk, ul, um int32
	var aL, b8, un, eM, uo, kp, up, kq, uq, kr, ur, us, ut, uu, uv, uw int32
	var ux, uy, aM, uz, uA, uB, eN, uC, b9, aN, ks, eO, ca, eP, eQ, uD int32
	var kt, uE, ku, eR, kv, eS, bh, eT, bi, kw, uF, cb, aO, kx, eU, cc int32
	var eV, eW, uG, ky, uH, eX, l, bj, kz, kA, uI, uJ, cd, uK, ce, kB int32
	var eY, uL, bk, uM, cf, uN, uO, cg, eZ, e0, e1, uP, uQ, e2, bl, ch int32
	var ci, e3, uR, uS, uT, cj, kC, ck, kD, uU, kE, kF, kG, uV, uW, kH int32
	var uX, uY, C, kI, uZ, u0, u1, u2, u3, e4, kJ, u4, u5, u6, e5, u7 int32
	var u8, e6, kK, kL, u9, kM, va, kN, vb, vc, vd, kO, ve, D, vf, vg int32
	var vh, vi, kP, kQ, vj, kR, kS, e7, E, vk, vl, e8, vm, vn, vo, kT int32
	var kU, vp, e9, vq, vr, vs, kV, cl, vt, kW, fa, kX, fb, kY, fc, kZ int32
	var vu, k0, k1, k2, k3, w, vv, Y, vw, vx, vy, vz, vA, vB, vC, k4 int32
	var vD, vE, vF, vG, vH, fd, vI, vJ, cm, ak, k5, k6, k7, cn, k8, vK int32
	var fe, k9, vL, la, lb, lc, ld, vM, ff, le, vN, lf, lg, vO, co, lh int32
	var vP, li, vQ, vR, vS, bm, vT, vU, lj, vV, cp, fg, vW, cq, lk, fh int32
	var vX, bn, vY, cr, vZ, v0, cs, fi, fj, fk, v1, v2, fl, bo, ct, cu int32
	var fm, v3, v4, v5, cv, ll, cw, lm, v6, ln, lo, lp, v7, v8, lq, v9 int32
	var wa, F, lr, wb, wc, wd, we, wf, fn, ls, wg, wh, wi, fo, wj, wk int32
	var fp, lt, lu, wl, aP, wm, wn, lv, fq, lw, aQ, wo, al, am, d, an int32
	var lx, i, bp, fr, fs, ly, wp, wq, ft, lz, lA, cx, lB, wr, fu, lC int32
	var ws, lD, lE, lF, wt, fv, lG, wu, lH, lI, lJ, wv, lK, bq, ww, lL int32
	var lM, wx, cy, wy, lN, lO, wz, br, lP, lQ, wA, wB, lR, lS, wC, lT int32
	var lU, lV, cz, lW, cA, lX, wD, wE, lY, wF, ao, fw, lZ, l2, l3, cB int32
	var G, l4, wG, l5, l6, wH, l7, wI, l8, fx, fy, l9, fz, ma, mb, wJ int32
	var mc, md, wK, me, cC, mf, mg, mh, mi, cD, fA, mj, fB, fC, mk, ml int32
	var fD, mm, mn, mo, fE, mp, fF, fG, fH, wL, mq, mr, fI, ms, wM, mt int32
	var mu, wN, wO, wP, mv, wQ, wR, wS, mw, wT, mx, wU, wV, wW, wX, wY int32
	var fJ, my, wZ, w0, w1, fK, w2, w3, cE, aR, bs, cF, w4, mz, fL, fM int32
	var ap, mA, mB, fN, v, fO, mC, fP, aS, cG, w5, fQ, w6, mD, w7, mE int32
	var w8, mF, w9, xa, xb, xc, xd, xe, xf, xg, aT, cH, xh, fR, xi, mG int32
	var xj, mH, xk, mI, xl, xm, xn, xo, xp, xq, xr, xs, H, xt, xu, xv int32
	var cI, mJ, xw, mK, xx, fS, aq, aU, q, fT, fU, xy, mL, mM, cJ, cK int32
	var mN, mO, mP, mQ, mR, mS, fV, mT, mU, aV, fW, cL, xz, mV, xA, mW int32
	var xB, xC, fX, fY, mX, fZ, f0, mY, xD, mZ, m0, xE, m1, f1, m2, f2 int32
	var Z, cM, bt, m3, m4, xF, m5, xG, f3, ar, aW, r, f4, f5, xH, m6 int32
	var m7, cN, cO, m8, m9, na, nb, nc, nd, f6, ne, nf, aX, f7, cP, xI int32
	var ng, xJ, nh, xK, xL, f8, f9, ni, ga, gb, nj, xM, nk, nl, xN, gc int32
	var n, bu, nm, nn, xO, xP, cQ, xQ, cR, no, gd, xR, bv, xS, cS, xT int32
	var xU, cT, ge, gf, gg, xV, xW, gh, bw, cU, cV, gi, xX, xY, xZ, cW int32
	var np, cX, nq, x0, nr, ns, nt, x1, x2, nu, x3, x4, I, nv, x5, x6 int32
	var x7, x8, x9, gj, nw, ya, yb, yc, gk, yd, ye, gl, nx, ny, yf, nz int32
	var yg, nA, yh, yi, yj, yk, J, yl, ym, yn, yo, nB, nC, yp, nD, nE int32
	var gm, K, yq, yr, gn, ys, yt, yu, nF, nG, yv, gp, yw, yx, yy, nH int32
	var cY, yz, nI, gq, nJ, gr, nK, gs, nL, yA, nM, nN, nO, nP, x, yB int32
	var aa, yC, yD, yE, yF, yG, yH, yI, nQ, yJ, yK, yL, yM, yN, gt, yO int32
	var yP, cZ, as, nR, nS, nT, c0, nU, yQ, gu, nV, yR, nW, nX, nY, nZ int32
	var yS, gv, n0, yT, n1, n2, yU, c1, n3, yV, n4, yW, yX, yY, bx, yZ int32
	var y0, n5, y1, c2, gw, y2, c3, n6, gx, y3, by, y4, c4, y5, y6, c5 int32
	var gy, gz, gA, y7, y8, gB, bz, c6, c7, gC, y9, za, zb, c8, n7, c9 int32
	var n8, zc, n9, oa, ob, zd, ze, oc, zf, zg, L, od, zh, zi, zj, zk int32
	var zl, gD, oe, zm, zn, zo, gE, zp, zq, gF, of, og, zr, aY, zs, zt int32
	var oh, gG, oi, oj, zu, zv, aZ, zw, at, au, e, av, ok, j, bA, gH int32
	var gI, ol, zx, zy, gJ, om, on, da, oo, zz, gK, op, zA, oq, or, os int32
	var zB, gL, ot, zC, ou, ov, ow, ox, zD, oy, db, zE, oz, oA, zF, dc int32
	var zG, oB, oC, zH, bB, oD, oE, zI, zJ, oF, oG, zK, oH, oI, oJ, dd int32
	var oK, de, oL, zL, zM, oM, zN, aw, gM, oN, oO, oP, gN, oQ, N, zO int32
	var zP, oR, oS, zQ, oT, zR, oU, gO, gP, oV, gQ, oW, oX, zS, oY, oZ int32
	var zT, o0, df, o1, o2, o3, o4, dg, gR, o5, gS, gT, o6, o7, gU, o8 int32
	var o9, pa, gV, pb, gW, gX, gY, zU, pc, pd, gZ, pe, zV, pf, pg, zW int32
	var zX, zY, ph, zZ, z0, z1, pi, z2, pj, z3, z4, z5, z6, z7, g0, pk int32
	var z8, z9, Aa, g1, Ab, Ac, pl, Ad, Ae, Af, a0, dh, di, dj, Ag, pm int32
	var g2, ax, pn, ay, g3, g4, Ah, g5, a1, g6, po, g7, pp, g8, g9, Ai int32
	var Aj, ha, dk, bC, hb, Ak, dl, a2, pq, hc, dm, hd, he, Al, pr, Am int32
	var ps, hf, hg, hh, bD, pt, bE, hi, An, dn, a3, pu, hj, do, hk, hl int32
	var Ao, pv, Ap, hm, o, bF, pw, px, Aq, Ar, dp, As, dq, py, hn, At int32
	var bG, Au, dr, Av, Aw, ds, ho, hp, hq, Ax, Ay, hr, bH, dt, du, hs int32
	var Az, AA, AB, dv, pz, dw, pA, AC, pB, pC, pD, AD, AE, pE, AF, AG int32
	var O, pF, AH, AI, AJ, AK, AL, ht, pG, AM, AN, AO, hu, AP, AQ, hv int32
	var pH, pI, AR, pJ, AS, pK, AT, AU, AV, pL, AW, P, AX, AY, AZ, A0 int32
	var pM, pN, A1, pO, pP, hw, Q, A2, A3, hx, A4, A5, A6, pQ, pR, A7 int32
	var hy, A8, A9, Ba, pS, dx, Bb, pT, hz, pU, hA, pV, hB, pW, Bc, pX int32
	var pY, pZ, p0, y, Bd, ab, Be, Bf, Bg, Bh, Bi, Bj, Bk, p1, Bl, Bm int32
	var Bn, Bo, Bp, hC, Bq, Br, dy, az, p2, p3, p4, dz, p5, Bs, hD, p6 int32
	var Bt, p7, p8, p9, qa, Bu, hE, qb, Bv, qc, qd, Bw, dA, qe, Bx, qf int32
	var By, Bz, BA, bI, BB, BC, qg, BD, dB, hF, BE, dC, qh, hG, BF, bJ int32
	var BG, dD, BH, BI, dE, hH, hI, hJ, BJ, BK, hK, bK, dF, dG, hL, BL int32
	var BM, BN, dH, qi, dI, qj, BO, qk, ql, qm, BP, BQ, qn, BR, BS, R int32
	var qo, BT, BU, BV, BW, BX, hM, qp, BY, BZ, B0, hN, B1, B2, hO, qq int32
	var qr, B3, a4, B4, B5, qs, hP, hQ, a5, B6, aA, aB, f, aC, qt, k int32
	var bL, hR, hS, qu, B7, B8, hT, qv, qw, dJ, qx, B9, hU, qy, Ca, qz int32
	var qA, qB, Cb, hV, qC, Cc, qD, qE, qF, Cd, qG, bM, Ce, qH, qI, Cf int32
	var dK, Cg, qJ, qK, Ch, bN, qL, qM, Ci, Cj, qN, qO, Ck, qP, qQ, qR int32
	var dL, qS, dM, qT, Cl, Cm, qU, Cn, aD, hW, qV, qW, qX, dN, S, qY int32
	var Co, qZ, q0, Cp, q1, Cq, q2, hX, hY, q3, hZ, q4, q5, Cr, q6, q7 int32
	var Cs, q8, dO, q9, ra, rb, rc, dP, h0, rd, h1, h2, re, rf, h3, rg int32
	var rh, ri, h4, rj, h5, h6, h7, Ct, rk, rl, h8, rm, Cu, rn, ro, Cv int32
	var Cw, Cx, rp, Cy, Cz, CA, rq, CB, rr, CC, CD, CE, CF, CG, h9, rs int32
	var CH, CI, CJ, ia, CK, CL, dQ, a6, dR, bO, CM, rt, ib, aE, ic, aF int32
	var ru, id, CN, ie, a7, ig, rv, ih, rw, ii, ij, CO, CP, ik, dS, ac int32
	var dT, rx, CQ, ry, CR, il, aG, a8, s, im, in, CS, rz, rA, dU, dV int32
	var rB, rC, rD, rE, rF, rG, io, rH, rI, a9, ip, dW, CT, rJ, CU, rK int32
	var CV, CW, iq, ir, rL, is, it, rM, CX, rN, rO, CY, rP, iu, iv, iw int32
	var ad, dX, bP, rQ, rR, CZ, rS, C0, ix, aH, ba, t, iy, iz, C1, rT int32
	var rU, dY, dZ, rV, rW, rX, rY, rZ, r0, iA, r1, r2, bb, iB, d0, C2 int32
	var r3, C3, r4, C4, C5, iC, iD, r5, iE, iF, r6, C6, r7, r8, C7, iG int32
	var p, bQ, r9, sa, C8, C9, d1, Da, d2, sb, iH, Db, bR, Dc, d3, Dd int32
	var De, d4, iI, iJ, iK, Df, Dg, iL, bS, d5, d6, iM, Dh, Di, Dj, d7 int32
	var sc, d8, sd, Dk, se, sf, sg, Dl, Dm, sh, Dn, Do, T, si, Dp, Dq int32
	var Dr, Ds, Dt, iN, sj, Du, Dv, Dw, iO, Dx, Dy, iP, sk, sl, Dz, sm int32
	var DA, sn, DB, DC, DD, DE, U, DF, DG, DH, DI, so, sp, DJ, sq, sr int32
	var iQ, V, DK, DL, iR, DM, DN, DO, ss, st, DP, iS, DQ, DR, DS, su int32
	var d9, DT, sv, iT, sw, iU, sx, iV, sy, DU, sz, sA, sB, sC, z, DV int32
	var ae, DW, DX, DY, DZ, D0, D1, D2, sD, D3, D4, D5, D6, D7, iW, D8 int32
	var D9, ea, aI, sE, sF, sG, eb, sH, Ea, iX, sI, Eb, sJ, sK, sL, sM int32
	var Ec, iY, sN, Ed, sO, sP, Ee, ec, sQ, Ef, sR, Eg, Eh, Ei, bT, Ej int32
	var Ek, sS, El, ed, iZ, Em, ee, sT, i0, En, bU, Eo, ef, Ep, Eq, eg int32
	var i1, i2, i3, Er, Es, i4, bV, eh, ei, i5, Et, Eu, Ev, ej, sU, ek int32
	var sV, Ew, sW, sX, sY, Ex, Ey, sZ, Ez, EA, W, s0, EB, EC, ED, EE int32
	var EF, i6, s1, EG, EH, EI, i7, EJ, EK, i8, s2, s3, EL, bc, EM, EN int32
	var s4, i9, ja, s5, EO, EP, bd, bW, s6, EQ, jb, ER, ES, ET int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = td, tg, t5, t9, uY, u7, vf, vg, vh, vt, vD, vI, vR, wa, wj, w2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x4, yd, yl, ym, yn, yz, yJ, yO, yX, zg, zp, zv, Ab, Af, AG, AP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AX, AY, AZ, Bb, Bl, Bq, Bz, BS, B1, CK, Do, Dx, DF, DG, DH, DT
	_, _, _, _, _, _, _ = D3, D8, Eh, EA, EJ, EP, ER
	g = 0
	s7 = m.G0
	A = s7 - 16
	m.G0 = A
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(g)
	if l1 != 0 {
		goto a2
	}
a3:
	jd = l0 & -1048576
	tl = *(*int32)(unsafe.Add(a, uint32(jd)))
	if tl == 0 {
		goto a4
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	je = tm & -4
a5:
	tn = *(*int32)(unsafe.Add(a, uint32(je)))
	to = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tn)+8))))
	tp = *(*int32)(unsafe.Add(a, uint32(l0)))
	jf = tp & 1024
	if to != 0 {
		goto a6
	}
	if jf == 0 {
		goto a7
	}
	B6 = m.G0
	aA = B6 - 16
	m.G0 = aA
	aB = l0 & -1048576
	f = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qt = l0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(qt)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if bL&16 == 0 {
		qt = k
		goto a8
	}
	hR = f + 5824
	hS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bL&1016 != 144 {
		goto e
	}
	qu = bL & 4096
	if qu != 0 {
		goto a9
	}
ba:
	hT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(hT) < uint32(aC) {
		goto e
	}
	if base.B2i32(bL&5120 != 1024)|hS == 0 {
		goto bb
	}
	if bL&1024 == 0 {
		goto e
	}
X:
	qF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Cd = Fn6041(m, hR, k, l0, qF, hT)
	a = m.M
	b = m.StepsLeft
	if Cd == 0 {
		bd = g
		goto f
	}
	dQ = 1
	a6 = qF
	dR = base.B2i32(qu != 0)
	bO = hT
ar:
	CM = *(*int32)(unsafe.Add(a, uint32(l0)))
	rt = 0
	ib = rt
	aE = l0
	ic = CM
	aF = a6
	ru = rt
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	CN = ic | 32768
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aE))), uint32(CN))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ib
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie&16 != 0 {
		goto bc
	}
	ig = id
	ih = aE
	ii = ie
	a7 = ig
	rv = ih
	rw = ii
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	CO = rw | 16384
	CP = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a7))), uint32(CO))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = rv
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik&16 == CP {
		ig = ij
		ih = a7
		ii = ik
		a7 = ig
		rv = ih
		rw = ii
		goto bd
	}
	dS = a7
	ac = ij
	dT = ik
be:
	if dQ&base.B2i32(aF == a6) != 0 {
		goto g
	}
	if dT&1024 != 0 {
		goto bf
	}
	CR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dT&64 != 0 {
		goto bg
	}
	il = CR
bh:
	if il != 0 {
		goto bi
	}
	aG = 2
bj:
	if aF != 0 {
		goto bk
	}
	a8 = 1
bl:
	s = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(s) <= 15 {
		goto bm
	}
	if uint32(s) <= uint32(s) {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	if X != 0 {
		goto bo
	}
bp:
	tk = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(tk)
	goto a3
bo:
	s8 = 8476844
	s9 = 0
	ta = 8
	tb = A + ta
	jc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	tc = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(tc) <= uint32(jc) {
		goto bq
	}
br:
	td = 4
	te = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+4))))
	be = te + jc*40
	tf = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be))), uint32(s8))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be)+4)), uint32(s9))
	tg = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be)+8)), uint32(tb))
	th = 851969
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be)+32)), uint32(th))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be)+24)), uint32(tf))
	ti = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	tj = ti + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+8)), uint32(tj))
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5250(m, X)
	a = m.M
	b = m.StepsLeft
	goto br
a4:
	je = jd + 32
	goto a5
E:
	s6 = 0
	if bW|base.B2i32(l1 == s6) == s6 {
		goto bs
	}
bt:
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if EQ == 0 {
		goto at
	}
	jb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if jb == 0 {
		goto at
	}
	ER = 8
	ES = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jb)+8))))
	ET = ES - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(jb)+8)), uint32(ET))
at:
	m.G0 = A + 16
	m.StepsLeft = b
	return bW
a6:
	if jf == 0 {
		goto bu
	}
	wo = m.G0
	al = wo - 16
	m.G0 = al
	am = l0 & -1048576
	d = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lx = l0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if bp&16 == 0 {
		lx = i
		goto bv
	}
	fr = d + 5824
	fs = *(*int32)(unsafe.Add(a, uint32(am)))
	if bp&1016 != 144 {
		goto h
	}
	ly = bp & 4096
	if ly != 0 {
		goto bw
	}
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ft) < uint32(an) {
		goto h
	}
	if base.B2i32(bp&5120 != 1024)|fs == 0 {
		goto by
	}
	if bp&1024 == 0 {
		goto h
	}
Y:
	lJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	wv = Fn6041(m, fr, i, l0, lJ, ft)
	a = m.M
	b = m.StepsLeft
	if wv == 0 {
		aZ = g
		goto i
	}
	cE = 1
	aR = lJ
	bs = ft
	cF = base.B2i32(ly != 0)
au:
	w4 = m.G1
	mz = w4 + 172
	fL = 0
	fM = l0
	ap = aR
	mA = g
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = fL
	fO = fM
	fP = 32768
	mB = fN
	v = fO
	mC = fP
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cG = aS & -1048576
	w5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if w5 != 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cG)+32))
	w6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fQ)+8))))
	if w6 == 0 {
		goto m
	}
	mD = int32(1) << (uint(int32(uint32(aS)>>3)) % 32)
	w7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	mE = cG + int32(uint32(aS)>>6)&16380 - 192
	w8 = 0
	mF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mE)))))
	if w7&16 == w8 {
		goto bA
	}
	if mD&mF != 0 {
		goto m
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if xa == 1 {
		goto bB
	}
bC:
	xe = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(aS&-4096)+4)))
	xg = *(*int32)(unsafe.Add(a, uint32(xf<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, xe, aS, xg)
	a = m.M
	b = m.StepsLeft
m:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cH = aT & -1048576
	xh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if xh != 0 {
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cH)+32))
	xi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fR)+8))))
	if xi == 0 {
		goto n
	}
	mG = int32(1) << (uint(int32(uint32(aT)>>3)) % 32)
	xj = *(*int32)(unsafe.Add(a, uint32(aT)))
	mH = cH + int32(uint32(aT)>>6)&16380 - 192
	xk = 0
	mI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mH)))))
	if xj&16 == xk {
		goto bD
	}
	if mG&mI != 0 {
		goto n
	}
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+16)))
	if xm == 1 {
		goto bE
	}
bF:
	xq = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(aT&-4096)+4)))
	xs = *(*int32)(unsafe.Add(a, uint32(xr<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, xq, aT, xs)
	a = m.M
	b = m.StepsLeft
n:
	H = *(*int32)(unsafe.Add(a, uint32(v)+8))
	xt = *(*int32)(unsafe.Add(a, uint32(v)))
	xu = xt | mC
	xv = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(xu))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = mB
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if cI&16 == xv {
		fN = v
		fO = H
		fP = 16384
		mB = fN
		v = fO
		mC = fP
		goto bz
	}
	if cE&base.B2i32(ap == aR) != 0 {
		goto j
	}
	if cI&1024 != 0 {
		goto bG
	}
	xx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cI&64 != 0 {
		goto bH
	}
	fS = xx
bI:
	if fS != 0 {
		goto bJ
	}
	aq = 2
bK:
	if ap != 0 {
		goto bL
	}
	aU = 1
bM:
	q = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(q) <= 15 {
		goto bN
	}
	if uint32(q) <= uint32(q) {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	tq = m.G0
	af = tq - 16
	m.G0 = af
	ag = l0 & -1048576
	c = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jg = l0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf&16 == 0 {
		jg = h
		goto bP
	}
	el = c + 5824
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bf&1016 != 144 {
		goto k
	}
	jh = bf & 4096
	if jh != 0 {
		goto bQ
	}
bR:
	en = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(en) < uint32(ah) {
		goto k
	}
	if bf&5120|em == 0 {
		goto bS
	}
	if bf&1024 != 0 {
		goto k
	}
Z:
	js = 1
	jt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	tx = Fn6041(m, el, h, l0, jt, en<<(uint(js)%32))
	a = m.M
	b = m.StepsLeft
	if tx == 0 {
		goto bT
	}
	aJ = jt
	b4 = en
	b5 = base.B2i32(jh != 0)
	b6 = js
aw:
	ua = m.G1
	ki = ua + 172
	eG = 0
	eH = l0
	aj = aJ
	kj = g
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = eG
	eJ = eH
	eK = 32768
	kk = eI
	u = eJ
	kl = eK
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b7 = aK & -1048576
	ub = *(*int32)(unsafe.Add(a, uint32(b7)))
	if ub != 0 {
		goto o
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	uc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eL)+8))))
	if uc == 0 {
		goto o
	}
	km = int32(1) << (uint(int32(uint32(aK)>>3)) % 32)
	ud = *(*int32)(unsafe.Add(a, uint32(aK)))
	kn = b7 + int32(uint32(aK)>>6)&16380 - 192
	ue = 0
	ko = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kn)))))
	if ud&16 == ue {
		goto bV
	}
	if km&ko != 0 {
		goto o
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+16)))
	if ug == 1 {
		goto bW
	}
bX:
	uk = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(aK&-4096)+4)))
	um = *(*int32)(unsafe.Add(a, uint32(ul<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, uk, aK, um)
	a = m.M
	b = m.StepsLeft
o:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b8 = aL & -1048576
	un = *(*int32)(unsafe.Add(a, uint32(b8)))
	if un != 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	uo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eM)+8))))
	if uo == 0 {
		goto p
	}
	kp = int32(1) << (uint(int32(uint32(aL)>>3)) % 32)
	up = *(*int32)(unsafe.Add(a, uint32(aL)))
	kq = b8 + int32(uint32(aL)>>6)&16380 - 192
	uq = 0
	kr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kq)))))
	if up&16 == uq {
		goto bY
	}
	if kp&kr != 0 {
		goto p
	}
	us = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+16)))
	if us == 1 {
		goto bZ
	}
b0:
	uw = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(aL&-4096)+4)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, uw, aL, uy)
	a = m.M
	b = m.StepsLeft
p:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(u)))
	uA = uz | kl
	uB = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(uA))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = kk
	eN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if eN&16 == uB {
		eI = u
		eJ = aM
		eK = 16384
		kk = eI
		u = eJ
		kl = eK
		goto bU
	}
	if b6&base.B2i32(aj == aJ) != 0 {
		goto q
	}
	uC = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if eN&64 != 0 {
		goto b1
	}
	b9 = uC
b2:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if eN&1024 == 0 {
		goto b3
	}
	if aj != 0 {
		goto b4
	}
	eO = 2
b5:
	if b9 != 0 {
		goto b6
	}
	ca = 1
b7:
	if uint32(aN) <= 15 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn316(m, ca, aN, eO, aN)
	a = m.M
	b = m.StepsLeft
q:
	uE = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ku = aj + uE<<1
	eR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(eR)))
	if kv&16 == 0 {
		eG = u
		eH = eR
		aj = ku
		goto ax
	}
	eS = u
	bh = eR
	eT = kv
	bi = ku
	kw = kj
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if eT&64 != 0 {
		goto ca
	}
	cb = uF
cb:
	aO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if eT&1024 == 0 {
		goto cc
	}
	if bi != 0 {
		goto cd
	}
	eU = 2
ce:
	if cb != 0 {
		goto cf
	}
	cc = 1
cg:
	if uint32(aO) <= 15 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn316(m, cc, aO, eU, aO)
	a = m.M
	b = m.StepsLeft
F:
	if eS != l0 {
		goto ci
	}
	kM = kw
cj:
	va = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 != 0 {
		goto ck
	}
	kN = 144
cl:
	vb = va&8192 | kN
	if b5 != 0 {
		goto cm
	}
cn:
	vd = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(vb))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	kO = b4 << 1
	if kO == vd {
		goto a
	}
	ve = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ve != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	vf = 48
	vg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	vh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+48)), base.Ui32(kO)))
	vi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	kP = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if uint32(vi) < uint32(kP) {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(D)))
	vj = *(*int32)(unsafe.Add(a, uint32(kQ)+968))
	if vj != 0 {
		goto a
	}
	kR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	kS = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if kS == -1 {
		goto co
	}
	e7 = kS
cp:
	if uint32(kR) < uint32(e7) {
		goto a
	}
	E = kQ + 832
	vk = 5
	vl = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(vl+172)))
	vm = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+968))
	if vn != 0 {
		goto a
	}
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	kT = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+2349)) = uint16(kT)
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+2348)) = uint8(kU)
	*(*uint8)(unsafe.Add(a, uint32(E)+2351)) = uint8(kT)
	*(*int64)(unsafe.Add(a, uint32(E)+2340)) = base.I64_extend_i32_u(kR) | base.I64_extend_i32_u(e7)<<32
	if vo == kU {
		goto cq
	}
	vF = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2316)) = uint8(vF)
	vG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+3196))))
	if vG != 99 {
		goto a
	}
cr:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+3196)), uint32(vk))
	vH = *(*int32)(unsafe.Add(a, uint32(E)))
	fd = *(*int32)(unsafe.Add(a, uint32(vH)+68))
	vI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fd)+1260)), base.Ui32(int32(2))))
	vJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fd)+1276)), uint32(vJ))
	m.StepsLeft = b - 1
	Fn7353(m, fd)
	a = m.M
	b = m.StepsLeft
a:
	if b6 == 0 {
		aP = kM
		goto r
	}
	cm = h & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	k5 = ak & 1016
	if base.B2i32(k5 == 272)|base.B2i32(ak&4208 != 16) != 0 {
		goto aa
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if k6 == 0 {
		goto cs
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(k6)+256))
	k8 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if k8 != 0 {
		goto ct
	}
cu:
	lc = 1
	ld = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if ld == 0 {
		co = lc
		goto ab
	}
	vM = *(*int32)(unsafe.Add(a, uint32(cn)+80))
	ff = vM
	le = ld << 2
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vN = *(*int32)(unsafe.Add(a, uint32(ff)))
	if uint32(k7-vN) <= 1048575 {
		goto aa
	}
	lf = 4
	lg = le - lf
	if lg != 0 {
		ff = ff + lf
		le = lg
		goto cv
	}
	co = lc
ab:
	if co != 0 {
		bm = ak
		goto ac
	}
	if k5 == 144 {
		goto cw
	}
	lh = 4
cx:
	vP = *(*int32)(unsafe.Add(a, uint32(h+lh)))
	li = vP << (uint(int32(uint32(ak^-1)>>10)&1) % 32)
	if li == 0 {
		bm = ak
		goto ac
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(cm)+32))
	vR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(vQ)+48)), base.Ui32(li)))
	vS = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = vS
ac:
	vT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vU = bm&-38912 | 48
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(vU))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = vT
	lj = bm&32768 | 16384
	vV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if vV != 0 {
		aP = lj
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cp == 0 {
		aP = lj
		goto r
	}
	fg = 49152
	vW = *(*int32)(unsafe.Add(a, uint32(cp)+240))
	if h == vW {
		aP = fg
		goto r
	}
	cq = h & -4096
	lk = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if lk == 25952916 {
		goto cy
	}
	lt = lk
cz:
	lu = lt + int32(uint32(h)>>6)&60
	wl = *(*int32)(unsafe.Add(a, uint32(lu)+8))
	*(*int32)(unsafe.Add(a, uint32(lu)+8)) = int32(int64(wl) | int64(int32(1)<<(uint(int32(uint32(h)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(cp)+240)) = h
	aP = fg
r:
	wm = *(*int32)(unsafe.Add(a, uint32(l0)))
	wn = wm | aP
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(wn))
	aQ = l0
s:
	m.G0 = af + 16
	bW = aQ
	goto E
k:
	if uint32(ah) <= 256 {
		goto cA
	}
	eq = ah + 5
	if 1048577 <= uint32(eq) {
		goto cB
	}
	er = int32(1) << (uint(0-base.I32_clz(ah+4)) % 32)
cC:
	jM = er << 1
	m.StepsLeft = b - 1
	B = Fn1061(m, jM)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	tI = 1
	tJ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(tI))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = jM - 8
	if em == tJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	jN = af + 12
	jO = 0
	tK = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	tL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	es = 32 - jQ
	et = int32(1) << (uint(es) % 32)
	jR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if jR != 0 {
		goto cE
	}
	eu = jO
cF:
	if uint32(int32(uint32(eu*3)>>2)) <= uint32(jP+tL) {
		goto cG
	}
	jW = jQ
	b2 = jR
	jX = es
	jY = et
cH:
	jZ = -2
	j0 = tK * -480352335
	if uint32(j0) <= 1 {
		goto cI
	}
	b3 = j0 & jZ
cJ:
	ev = int32(uint32(b3) >> (uint(jW) % 32))
	j1 = 2
	ew = b2 + ev<<(uint(j1)%32)
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if uint32(ex) < uint32(j1) {
		goto cK
	}
	j3 = -1
	ey = 1
	j4 = ev
	j5 = ew
	j6 = ex
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6 | ez
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	eA = (ey + j4) & int32(int64(j3<<(uint(jX)%32))^int64(j3))
	eB = j7 + eA<<2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if uint32(ez) < uint32(eC) {
		ey = ey + ez
		j4 = eA
		j5 = eB
		j6 = eC
		goto cL
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	j8 = eB
	j9 = eC
	eD = j7 + int32(1)<<(uint(32-tO)%32)<<2 + eA<<3
cM:
	ka = 1
	if j9 == ka {
		goto cN
	}
	kc = b3
cO:
	*(*int32)(unsafe.Add(a, uint32(j8))) = kc
	tQ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(af+8)))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = tR
	tS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = tS + 1
	kd = ka
cP:
	if kd == 0 {
		goto cQ
	}
	tT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+4))
	tV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	ke = tU + tV + 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = ke
	tW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if uint32(ke) <= uint32(tW<<3) {
		goto G
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	tX = *(*int32)(unsafe.Add(a, uint32(kf)))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+968))
	if tY == 3 {
		goto G
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if tZ != 99 {
		goto G
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	eE = t1 - 1
	kg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if uint32(kg) <= uint32(eE) {
		goto cR
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2+eE<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = t3 - -1048576
	t4 = *(*int32)(unsafe.Add(a, uint32(kf)))
	eF = *(*int32)(unsafe.Add(a, uint32(t4)+68))
	t5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eF)+1260)), base.Ui32(int32(1))))
	t6 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(eF)+1276)), uint32(t6))
	m.StepsLeft = b - 1
	Fn7353(m, eF)
	a = m.M
	b = m.StepsLeft
G:
	aJ = B + 8
	b4 = er - 5
	b5 = 1
	b6 = g
	goto aw
bQ:
	tr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ts = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(tr-8)))))
	if 1 < uint32(ts) {
		goto k
	}
	goto bR
bS:
	ji = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if ji == 0 {
		goto Z
	}
	jj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ji)+256))
	jk = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if jk != 0 {
		goto cS
	}
cT:
	jo = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if jo == 0 {
		goto Z
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bX)+80))
	ep = tv
	jp = jo << 2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = *(*int32)(unsafe.Add(a, uint32(ep)))
	if uint32(jj-tw) <= 1048575 {
		goto k
	}
	jq = 4
	jr = jp - jq
	if jr != 0 {
		ep = ep + jq
		jp = jr
		goto cU
	}
	goto Z
cS:
	tt = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	eo = tt
	jl = jk << 2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tu = *(*int32)(unsafe.Add(a, uint32(eo)))
	if uint32(jj-tu) <= 1048575 {
		goto k
	}
	jm = 4
	jn = jl - jm
	if jn != 0 {
		eo = eo + jm
		jl = jn
		goto cV
	}
	goto cT
bT:
	aQ = 0
	goto s
cA:
	ju = 0 - base.I32_clz(ah-1)
	bY = int32(2) << (uint(ju) % 32)
	if em != 0 {
		goto cW
	}
	jv = ag + 32
cX:
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	tz = m.G0
	bZ = tz - 16
	m.G0 = bZ
	tA = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if tA == 0 {
		goto cY
	}
	bg = int32(int64(bY)+int64(int32(7))) & -8
	if 1024 < uint32(bg) {
		goto ad
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	jA = jz + bg
	tC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if uint32(tC) < uint32(jA) {
		goto cZ
	}
	jD = jz
	jE = jA
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = jE
	ai = jD
t:
	m.G0 = bZ + 16
	if ai == 0 {
		goto c1
	}
	aJ = ai
	b4 = int32(1) << (uint(ju) % 32)
	b5 = g
	b6 = g
	goto aw
cW:
	ty = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	jv = ty & -4
	goto cX
cY:
	m.StepsLeft = b - 1
	jx = Fn1061(m, bY)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		ai = jx
		goto t
	}
	jy = 0
	m.StepsLeft = b - 1
	tB = Fn3834(m, jw, jy, bY, jy)
	a = m.M
	b = m.StepsLeft
	ai = tB
	goto t
ad:
	m.StepsLeft = b - 1
	jF = Fn1061(m, bg)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		goto c2
	}
	b1 = jF
c3:
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = b1
	jH = bZ + 12
	m.StepsLeft = b - 1
	tF = Fn3682(m, c+5864, jH, jH)
	a = m.M
	b = m.StepsLeft
	if tF != 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	ai = 0
	goto t
cZ:
	m.StepsLeft = b - 1
	tD = Fn3680(m, el)
	a = m.M
	b = m.StepsLeft
	if tD != 99 {
		goto ad
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	jC = jB + bg
	tE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if uint32(tE) < uint32(jC) {
		goto ad
	}
	jD = jB
	jE = jC
	goto c0
c2:
	b0 = 0
	m.StepsLeft = b - 1
	jG = Fn3834(m, jw, b0, bg, b0)
	a = m.M
	b = m.StepsLeft
	if jG == b0 {
		ai = b0
		goto t
	}
	b1 = jG
	goto c3
c4:
	tG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	jI = int32(int64(tG) + int64(bY))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = jI
	tH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if uint32(tH<<3) < uint32(jI) {
		goto c5
	}
c6:
	ai = b1
	goto t
c5:
	m.StepsLeft = b - 1
	Fn3683(m, el)
	a = m.M
	b = m.StepsLeft
	goto c6
c1:
	aQ = 0
	goto s
cB:
	jJ = 1073741827
	jK = int32(uint32(eq)>>3) + eq
	if uint32(jJ) <= uint32(jK) {
		goto c7
	}
	jL = jK
c8:
	er = jL
	goto cC
c7:
	jL = jJ
	goto c8
cD:
	aQ = 0
	goto s
cQ:
	kh = 1
	t7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(kh)))
	if t7 != kh {
		goto c9
	}
	t8 = 0
	t9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	aQ = t8
	goto s
cE:
	eu = et
	goto cF
cG:
	jS = 2
	if uint32(jP) < uint32(int32(uint32(eu)>>(uint(jS)%32))) {
		goto da
	}
	jT = et
db:
	m.StepsLeft = b - 1
	tM = Fn2608(m, c+6768, jT)
	a = m.M
	b = m.StepsLeft
	if tM == 2 {
		kd = jO
		goto cP
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	jV = 32 - jU
	tN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	jW = jU
	b2 = tN
	jX = jV
	jY = int32(1) << (uint(jV) % 32)
	goto cH
da:
	jT = jS << (uint(es) % 32)
	goto db
cI:
	b3 = jZ
	goto cJ
cK:
	if b2 != 0 {
		goto dc
	}
	j2 = 0
dd:
	j8 = ew
	j9 = ex
	eD = b2 + j2<<2 + ev<<3
	goto cM
dc:
	j2 = jY
	goto dd
cN:
	tP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	kb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = tP - kb
	kc = b3 | kb
	goto cO
cR:
	m.StepsLeft = b - 1
	Fn10874(m, eE, kg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	aQ = 0
	goto s
bV:
	uf = int32(int64(km) | int64(ko))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(kn))), uint32(uf))
	goto o
bW:
	uh = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+68))
	uj = *(*int32)(unsafe.Add(a, uint32(ki)))
	if ui != uj {
		goto o
	}
	goto bX
bY:
	ur = int32(int64(kp) | int64(kr))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(kq))), uint32(ur))
	goto p
bZ:
	ut = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+68))
	uv = *(*int32)(unsafe.Add(a, uint32(ki)))
	if uu != uv {
		goto p
	}
	goto b0
b1:
	b9 = aM + 8
	goto b2
b3:
	ks = aN << 1
	if ks == 0 {
		goto q
	}
	base.MemoryCopy(m, aj, b9, ks)
	goto q
b4:
	eO = aj
	goto b5
b6:
	ca = b9
	goto b7
b8:
	if aN == 0 {
		goto q
	}
	eP = eO
	eQ = ca
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	*(*uint16)(unsafe.Add(a, uint32(eP))) = uint16(uD)
	kt = eQ + 1
	if uint32(kt) < uint32(ca+aN) {
		eP = eP + 2
		eQ = kt
		goto de
	}
	goto q
df:
	eG = bj
	eH = fq
	aj = eX
	kj = lv
	goto ax
ca:
	cb = bh + 8
	goto cb
cc:
	kx = aO << 1
	if kx == 0 {
		goto F
	}
	base.MemoryCopy(m, bi, cb, kx)
	goto F
cd:
	eU = bi
	goto ce
cf:
	cc = cb
	goto cg
ch:
	if aO == 0 {
		goto F
	}
	eV = eU
	eW = cc
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	*(*uint16)(unsafe.Add(a, uint32(eV))) = uint16(uG)
	ky = eW + 1
	if uint32(ky) < uint32(cc+aO) {
		eV = eV + 2
		eW = ky
		goto dg
	}
	goto F
dh:
	lv = 16384
	fq = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lw&16 != 0 {
		eS = bj
		bh = fq
		eT = lw
		bi = eX
		kw = lv
		goto b9
	}
	goto df
ci:
	uH = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	eX = bi + uH<<1
	l = eS
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eX - kz<<1
	kA = *(*int32)(unsafe.Add(a, uint32(l)))
	uI = kA&8192 | 48
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(uI))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = kz
	uJ = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if uJ != 0 {
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cd == 0 {
		goto H
	}
	uK = *(*int32)(unsafe.Add(a, uint32(cd)+240))
	if l == uK {
		goto H
	}
	ce = l & -4096
	kB = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if kB == 25952916 {
		goto dj
	}
	kK = kB
dk:
	kL = kK + int32(uint32(l)>>6)&60
	u9 = *(*int32)(unsafe.Add(a, uint32(kL)+8))
	*(*int32)(unsafe.Add(a, uint32(kL)+8)) = int32(int64(u9) | int64(int32(1)<<(uint(int32(uint32(l)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(cd)+240)) = l
H:
	if kA&32768 == 0 {
		goto dh
	}
	if bj != l0 {
		l = bj
		goto di
	}
	kM = 16384
	goto cj
dj:
	eY = cd + 232
	uL = *(*int32)(unsafe.Add(a, uint32(ce&-1048576)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(uL)))
	uM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[36])))
	if uM == 0 {
		goto dl
	}
	cf = *(*int32)(unsafe.Add(a, uint32(eY)))
	uN = *(*int32)(unsafe.Add(a, uint32(cf)+32))
	if uint32(uN) <= 71 {
		goto dm
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto ay
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	e0 = (0-eZ)&7 + eZ
	e1 = e0 + 72
	uP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if base.B2i32(uint32(uP) < uint32(e1))|base.B2i32(uint32(e1) < uint32(eZ)) != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = e1
	if e0 != 0 {
		bl = e0
		goto dn
	}
ay:
	m.StepsLeft = b - 1
	uQ = Fn2611(m, cf, 72)
	a = m.M
	b = m.StepsLeft
	e2 = uQ
do:
	if e2 == 0 {
		goto dp
	}
	bl = e2
dn:
	*(*int32)(unsafe.Add(a, uint32(bl))) = ce
	base.MemoryFill(m, bl+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = bl
	ch = *(*int32)(unsafe.Add(a, uint32(eY)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci != 0 {
		goto dq
	}
dr:
	uS = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if uS == 0 {
		goto I
	}
	uT = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = uT
az:
	kC = 0
	if cj != 0 {
		goto ds
	}
	kG = kC
dt:
	uV = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if uint32(kG) < uint32(uV) {
		goto I
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[45]))))
	if uW == 0 {
		goto du
	}
dv:
	C = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[46])))
	kI = *(*int32)(unsafe.Add(a, uint32(C)+144))
	uZ = *(*int32)(unsafe.Add(a, uint32(kI)))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+968))
	if u0 == 3 {
		goto I
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(C)+204))
	if u1 != 99 {
		goto I
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C)+208)) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e4 = u3 - 1
	kJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(kJ) <= uint32(e4) {
		goto dw
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4+e4<<2)))
	*(*int32)(unsafe.Add(a, uint32(C)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(C))) = u5 - -1048576
	u6 = *(*int32)(unsafe.Add(a, uint32(kI)))
	e5 = *(*int32)(unsafe.Add(a, uint32(u6)+68))
	u7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(e5)+1260)), base.Ui32(int32(1))))
	u8 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e5)+1276)), uint32(u8))
	m.StepsLeft = b - 1
	Fn7353(m, e5)
	a = m.M
	b = m.StepsLeft
I:
	e6 = bl
dx:
	if e6 == 0 {
		goto H
	}
	kK = e6
	goto dk
dl:
	e6 = 0
	goto dx
dw:
	m.StepsLeft = b - 1
	Fn10874(m, e4, kJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	m.StepsLeft = b - 1
	uO = Fn2612(m, cf, 72)
	a = m.M
	b = m.StepsLeft
	e2 = uO
	goto do
dq:
	e3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if e3 != ci {
		cj = e3
		goto az
	}
	uR = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if uR != ci+16 {
		cj = e3
		goto az
	}
	goto dr
ds:
	ck = cj
	kD = kC
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	kE = uU + (kD - ck) - 16
	kF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if kF != 0 {
		ck = kF
		kD = kE
		goto dy
	}
	kG = kE
	goto dt
du:
	kH = 1
	*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[45]))) = uint8(kH)
	uX = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[47])))
	uY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(uX)+2284)), base.Ui32(kH)))
	goto dv
ck:
	kN = 4240
	goto cl
cm:
	vc = 0
	*(*uint16)(unsafe.Add(a, uint32(aJ+ah<<1))) = uint16(vc)
	goto cn
co:
	e7 = kP
	goto cp
cq:
	vp = *(*int32)(unsafe.Add(a, uint32(E)))
	e9 = *(*int32)(unsafe.Add(a, uint32(vp)+68))
	if e9 != e8 {
		goto aA
	}
	vq = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+968))
	if vr&-2 == 2 {
		goto aA
	}
	vs = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	kV = 1
	*(*uint8)(unsafe.Add(a, uint32(vs)+3668)) = uint8(kV)
	cl = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	vt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cl)+4020)), base.Ui32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(cl)+944))
	if kW == 0 {
		goto aB
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cl)+940))
	kX = kW << 2
	fb = kX - 4
	kY = 28
	if fb&kY != kY {
		goto dz
	}
	k3 = fa
dA:
	if uint32(fb) < 28 {
		goto aB
	}
	w = k3
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vv = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(vv)+2316)) = uint8(Y)
	vw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*uint8)(unsafe.Add(a, uint32(vw)+2316)) = uint8(Y)
	vx = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*uint8)(unsafe.Add(a, uint32(vx)+2316)) = uint8(Y)
	vy = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*uint8)(unsafe.Add(a, uint32(vy)+2316)) = uint8(Y)
	vz = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint8)(unsafe.Add(a, uint32(vz)+2316)) = uint8(Y)
	vA = *(*int32)(unsafe.Add(a, uint32(w+20)))
	*(*uint8)(unsafe.Add(a, uint32(vA)+2316)) = uint8(Y)
	vB = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*uint8)(unsafe.Add(a, uint32(vB)+2316)) = uint8(Y)
	vC = *(*int32)(unsafe.Add(a, uint32(w+28)))
	*(*uint8)(unsafe.Add(a, uint32(vC)+2316)) = uint8(Y)
	k4 = w + 32
	if k4 != fa+kX {
		w = k4
		goto dB
	}
aB:
	vD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cl)+4020)), base.Ui32(int32(1))))
	vE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+3196))))
	if vE == 99 {
		goto cr
	}
	goto a
aA:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	fc = fa
	kZ = 0 - (int32(uint32(fb)>>2)+1)&7
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vu = *(*int32)(unsafe.Add(a, uint32(fc)))
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(vu)+2316)) = uint8(k0)
	k1 = fc + 4
	k2 = kZ + k0
	if k2 != 0 {
		fc = k1
		kZ = k2
		goto dC
	}
	k3 = k1
	goto dA
aa:
	if ak&4096 == 0 {
		bm = ak
		goto ac
	}
	vO = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = base.B2i32(vO != 0)
	goto ab
cs:
	co = 0
	goto ab
ct:
	vK = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	fe = vK
	k9 = k8 << 2
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = *(*int32)(unsafe.Add(a, uint32(fe)))
	if uint32(k7-vL) <= 1048575 {
		goto aa
	}
	la = 4
	lb = k9 - la
	if lb != 0 {
		fe = fe + la
		k9 = lb
		goto dD
	}
	goto cu
cw:
	lh = 12
	goto cx
cy:
	fh = cp + 232
	vX = *(*int32)(unsafe.Add(a, uint32(cq&-1048576)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(vX)))
	vY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[36])))
	if vY == 0 {
		goto dE
	}
	cr = *(*int32)(unsafe.Add(a, uint32(fh)))
	vZ = *(*int32)(unsafe.Add(a, uint32(cr)+32))
	if uint32(vZ) <= 71 {
		goto dF
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto aC
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fj = (0-fi)&7 + fi
	fk = fj + 72
	v1 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if base.B2i32(uint32(v1) < uint32(fk))|base.B2i32(uint32(fk) < uint32(fi)) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = fk
	if fj != 0 {
		bo = fj
		goto dG
	}
aC:
	m.StepsLeft = b - 1
	v2 = Fn2611(m, cr, 72)
	a = m.M
	b = m.StepsLeft
	fl = v2
dH:
	if fl == 0 {
		goto dI
	}
	bo = fl
dG:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq
	base.MemoryFill(m, bo+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = bo
	ct = *(*int32)(unsafe.Add(a, uint32(fh)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu != 0 {
		goto dJ
	}
dK:
	v4 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if v4 == 0 {
		goto J
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = v5
aD:
	ll = 0
	if cv != 0 {
		goto dL
	}
	lp = ll
dM:
	v7 = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if uint32(lp) < uint32(v7) {
		goto J
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[45]))))
	if v8 == 0 {
		goto dN
	}
dO:
	F = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	lr = *(*int32)(unsafe.Add(a, uint32(F)+144))
	wb = *(*int32)(unsafe.Add(a, uint32(lr)))
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+968))
	if wc == 3 {
		goto J
	}
	wd = *(*int32)(unsafe.Add(a, uint32(F)+204))
	if wd != 99 {
		goto J
	}
	we = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F)+208)) = we
	wf = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fn = wf - 1
	ls = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(ls) <= uint32(fn) {
		goto dP
	}
	wg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(wg+fn<<2)))
	*(*int32)(unsafe.Add(a, uint32(F)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(F))) = wh - -1048576
	wi = *(*int32)(unsafe.Add(a, uint32(lr)))
	fo = *(*int32)(unsafe.Add(a, uint32(wi)+68))
	wj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fo)+1260)), base.Ui32(int32(1))))
	wk = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fo)+1276)), uint32(wk))
	m.StepsLeft = b - 1
	Fn7353(m, fo)
	a = m.M
	b = m.StepsLeft
J:
	fp = bo
dQ:
	if fp == 0 {
		aP = fg
		goto r
	}
	lt = fp
	goto cz
dE:
	fp = 0
	goto dQ
dP:
	m.StepsLeft = b - 1
	Fn10874(m, fn, ls)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	v0 = Fn2612(m, cr, 72)
	a = m.M
	b = m.StepsLeft
	fl = v0
	goto dH
dJ:
	fm = *(*int32)(unsafe.Add(a, uint32(ct)))
	if fm != cu {
		cv = fm
		goto aD
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if v3 != cu+16 {
		cv = fm
		goto aD
	}
	goto dK
dL:
	cw = cv
	lm = ll
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	ln = v6 + (lm - cw) - 16
	lo = *(*int32)(unsafe.Add(a, uint32(cw)))
	if lo != 0 {
		cw = lo
		lm = ln
		goto dR
	}
	lp = ln
	goto dM
dN:
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[45]))) = uint8(lq)
	v9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[47])))
	wa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v9)+2284)), base.Ui32(lq)))
	goto dO
i:
	m.G0 = al + 16
	bW = aZ
	goto E
dS:
	oj = 1
	zu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(oj)))
	if zu != oj {
		aZ = g
		goto i
	}
	zv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	aZ = g
	goto i
h:
	if uint32(an) <= 513 {
		goto dT
	}
	fw = an + 9
	if 1048577 <= uint32(fw) {
		goto dU
	}
	cB = int32(1) << (uint(0-base.I32_clz(an+8)) % 32)
dV:
	m.StepsLeft = b - 1
	G = Fn1061(m, cB)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		aZ = g
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	l4 = 1
	wG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(l4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cB - 8
	if fs == wG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = G
	l5 = al + 12
	l6 = 0
	wH = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	wI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	fx = 32 - l8
	fy = int32(1) << (uint(fx) % 32)
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if l9 != 0 {
		goto dW
	}
	fz = l6
dX:
	if uint32(int32(uint32(fz*3)>>2)) <= uint32(l7+wI) {
		goto dY
	}
	me = l8
	cC = l9
	mf = fx
	mg = fy
dZ:
	mh = -2
	mi = wH * -480352335
	if uint32(mi) <= 1 {
		goto d0
	}
	cD = mi & mh
d1:
	fA = int32(uint32(cD) >> (uint(me) % 32))
	mj = 2
	fB = cC + fA<<(uint(mj)%32)
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if uint32(fC) < uint32(mj) {
		goto d2
	}
	ml = -1
	fD = 1
	mm = fA
	mn = fB
	mo = fC
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(mn))) = mo | fE
	mp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	fF = (fD + mm) & int32(int64(ml<<(uint(mf)%32))^int64(ml))
	fG = mp + fF<<2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if uint32(fE) < uint32(fH) {
		fD = fD + fE
		mm = fF
		mn = fG
		mo = fH
		goto d3
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	mq = fG
	mr = fH
	fI = mp + int32(1)<<(uint(32-wL)%32)<<2 + fF<<3
d4:
	ms = 1
	if mr == ms {
		goto d5
	}
	mu = cD
d6:
	*(*int32)(unsafe.Add(a, uint32(mq))) = mu
	wN = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = wN
	wO = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = wO
	wP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = wP + 1
	mv = ms
d7:
	if mv == 0 {
		goto dS
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)+4))
	wS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	mw = wR + wS + 8
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = mw
	wT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if uint32(mw) <= uint32(wT<<3) {
		goto K
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	wU = *(*int32)(unsafe.Add(a, uint32(mx)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+968))
	if wV == 3 {
		goto K
	}
	wW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if wW != 99 {
		goto K
	}
	wX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = wX
	wY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	fJ = wY - 1
	my = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if uint32(my) <= uint32(fJ) {
		goto d8
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ+fJ<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = w0 - -1048576
	w1 = *(*int32)(unsafe.Add(a, uint32(mx)))
	fK = *(*int32)(unsafe.Add(a, uint32(w1)+68))
	w2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fK)+1260)), base.Ui32(int32(1))))
	w3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fK)+1276)), uint32(w3))
	m.StepsLeft = b - 1
	Fn7353(m, fK)
	a = m.M
	b = m.StepsLeft
K:
	cE = g
	aR = G + 8
	bs = cB - 9
	cF = l4
	goto au
bw:
	wp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	wq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wp-8)))))
	if 1 < uint32(wq) {
		goto h
	}
	goto bx
by:
	lz = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if lz == 0 {
		goto Y
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(lz)+256))
	lB = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if lB != 0 {
		goto d9
	}
ea:
	lF = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if lF == 0 {
		goto Y
	}
	wt = *(*int32)(unsafe.Add(a, uint32(cx)+80))
	fv = wt
	lG = lF << 2
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wu = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(lA-wu) <= 1048575 {
		goto h
	}
	lH = 4
	lI = lG - lH
	if lI != 0 {
		fv = fv + lH
		lG = lI
		goto eb
	}
	goto Y
d9:
	wr = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	fu = wr
	lC = lB << 2
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ws = *(*int32)(unsafe.Add(a, uint32(fu)))
	if uint32(lA-ws) <= 1048575 {
		goto h
	}
	lD = 4
	lE = lC - lD
	if lE != 0 {
		fu = fu + lD
		lC = lE
		goto ec
	}
	goto ea
dT:
	lK = 1
	bq = lK << (uint(0-base.I32_clz(an-lK)) % 32)
	if fs != 0 {
		goto ed
	}
	lL = am + 32
ee:
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	wx = m.G0
	cy = wx - 16
	m.G0 = cy
	wy = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if wy == 0 {
		goto ef
	}
	br = int32(int64(bq)+int64(int32(7))) & -8
	if 1024 < uint32(br) {
		goto ae
	}
	lP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	lQ = lP + br
	wA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if uint32(wA) < uint32(lQ) {
		goto eg
	}
	lT = lP
	lU = lQ
eh:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = lU
	ao = lT
u:
	m.G0 = cy + 16
	if ao != 0 {
		cE = g
		aR = ao
		bs = bq
		cF = g
		goto au
	}
	aZ = g
	goto i
ed:
	ww = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	lL = ww & -4
	goto ee
ef:
	m.StepsLeft = b - 1
	lN = Fn1061(m, bq)
	a = m.M
	b = m.StepsLeft
	if lN != 0 {
		ao = lN
		goto u
	}
	lO = 0
	m.StepsLeft = b - 1
	wz = Fn3834(m, lM, lO, bq, lO)
	a = m.M
	b = m.StepsLeft
	ao = wz
	goto u
ae:
	m.StepsLeft = b - 1
	lV = Fn1061(m, br)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		goto ei
	}
	cA = lV
ej:
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = cA
	lX = cy + 12
	m.StepsLeft = b - 1
	wD = Fn3682(m, d+5864, lX, lX)
	a = m.M
	b = m.StepsLeft
	if wD != 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	ao = 0
	goto u
eg:
	m.StepsLeft = b - 1
	wB = Fn3680(m, fr)
	a = m.M
	b = m.StepsLeft
	if wB != 99 {
		goto ae
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	lS = lR + br
	wC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if uint32(wC) < uint32(lS) {
		goto ae
	}
	lT = lR
	lU = lS
	goto eh
ei:
	cz = 0
	m.StepsLeft = b - 1
	lW = Fn3834(m, lM, cz, br, cz)
	a = m.M
	b = m.StepsLeft
	if lW == cz {
		ao = cz
		goto u
	}
	cA = lW
	goto ej
ek:
	wE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	lY = int32(int64(wE) + int64(bq))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = lY
	wF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if uint32(wF<<3) < uint32(lY) {
		goto el
	}
em:
	ao = cA
	goto u
el:
	m.StepsLeft = b - 1
	Fn3683(m, fr)
	a = m.M
	b = m.StepsLeft
	goto em
dU:
	lZ = 1073741831
	l2 = int32(uint32(fw)>>3) + fw
	if uint32(lZ) <= uint32(l2) {
		goto en
	}
	l3 = l2
eo:
	cB = l3
	goto dV
en:
	l3 = lZ
	goto eo
dW:
	fz = fy
	goto dX
dY:
	ma = 2
	if uint32(l7) < uint32(int32(uint32(fz)>>(uint(ma)%32))) {
		goto ep
	}
	mb = fy
eq:
	m.StepsLeft = b - 1
	wJ = Fn2608(m, d+6768, mb)
	a = m.M
	b = m.StepsLeft
	if wJ == 2 {
		mv = l6
		goto d7
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	md = 32 - mc
	wK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	me = mc
	cC = wK
	mf = md
	mg = int32(1) << (uint(md) % 32)
	goto dZ
ep:
	mb = ma << (uint(fx) % 32)
	goto eq
d0:
	cD = mh
	goto d1
d2:
	if cC != 0 {
		goto er
	}
	mk = 0
es:
	mq = fB
	mr = fC
	fI = cC + mk<<2 + fA<<3
	goto d4
er:
	mk = mg
	goto es
d5:
	wM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	mt = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = wM - mt
	mu = cD | mt
	goto d6
d8:
	m.StepsLeft = b - 1
	Fn10874(m, fJ, my)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	w9 = int32(int64(mD) | int64(mF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mE))), uint32(w9))
	goto m
bB:
	xb = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+68))
	xd = *(*int32)(unsafe.Add(a, uint32(mz)))
	if xc != xd {
		goto m
	}
	goto bC
bD:
	xl = int32(int64(mG) | int64(mI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(mH))), uint32(xl))
	goto n
bE:
	xn = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+68))
	xp = *(*int32)(unsafe.Add(a, uint32(mz)))
	if xo != xp {
		goto n
	}
	goto bF
j:
	xE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m1 = ap + xE
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if m2&16 == 0 {
		fL = v
		fM = f1
		ap = m1
		goto av
	}
	f2 = v
	Z = f1
	cM = m2
	bt = m1
	m3 = mA
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM&1024 != 0 {
		goto eu
	}
	xG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if cM&64 != 0 {
		goto ev
	}
	f3 = xG
ew:
	if f3 != 0 {
		goto ex
	}
	ar = 2
ey:
	if bt != 0 {
		goto ez
	}
	aW = 1
eA:
	r = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(r) <= 15 {
		goto eB
	}
	if uint32(r) <= uint32(r) {
		goto eC
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	mJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if mJ == 0 {
		goto j
	}
	xw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cI&64 != 0 {
		goto eD
	}
	mK = xw
eE:
	base.MemoryCopy(m, ap, mK, mJ)
	goto j
eD:
	mK = H + 8
	goto eE
bH:
	fS = H + 8
	goto bI
bJ:
	aq = fS
	goto bK
bL:
	aU = ap
	goto bM
bN:
	if q == 0 {
		goto j
	}
	fT = aU
	fU = aq
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(xy)
	mL = fU + 2
	if uint32(mL) < uint32(aq+q<<1) {
		fT = fT + 1
		fU = mL
		goto eF
	}
	goto j
bO:
	mM = int32(uint32(q) >> 5)
	if mM != 0 {
		goto eG
	}
eH:
	if q&16 != 0 {
		goto eI
	}
eJ:
	mS = q & 15
	if mS == 0 {
		goto aE
	}
	fV = q & 1073741808
	mT = q & 3
	mU = 0
	if 4 <= uint32(mS) {
		goto eK
	}
	fY = mU
eL:
	mX = 1
	fZ = aq + (q<<(uint(mX)%32)&2147483616 + fY<<(uint(mX)%32))
	f0 = aU + (fY + fV)
	mY = mT
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(xD)
	mZ = 1
	m0 = mY - mZ
	if m0 != 0 {
		fZ = fZ + 2
		f0 = f0 + mZ
		mY = m0
		goto eM
	}
aE:
	goto j
eG:
	cJ = aq
	cK = aU
	mN = mM
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, cJ, cK)
	a = m.M
	b = m.StepsLeft
	mO = 32
	m.StepsLeft = b - 1
	Fn321(m, cJ+mO, cK+16)
	a = m.M
	b = m.StepsLeft
	mP = mN - 1
	if mP != 0 {
		cJ = cJ - -64
		cK = cK + mO
		mN = mP
		goto eN
	}
	goto eH
eI:
	mQ = 4
	mR = int32(uint32(q)>>(uint(mQ)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, aq+mR<<5, aU+mR<<(uint(mQ)%32))
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	aV = aq + fV<<1
	fW = mU
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = fW + (aU + fV)
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(xz)
	mV = 2
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(aV+mV))))
	*(*uint8)(unsafe.Add(a, uint32(cL+1))) = uint8(xA)
	mW = 4
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(aV+mW))))
	*(*uint8)(unsafe.Add(a, uint32(cL+mV))) = uint8(xB)
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(aV+6))))
	*(*uint8)(unsafe.Add(a, uint32(cL+3))) = uint8(xC)
	fX = fW + mW
	if q&12 != fX {
		aV = aV + 8
		fW = fX
		goto eO
	}
	if mT == 0 {
		goto aE
	}
	fY = fX
	goto eL
eP:
	fL = bu
	fM = gG
	ap = gc
	mA = oh
	goto av
v:
	if f2 != l0 {
		goto eQ
	}
	nz = m3
eR:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cF != 0 {
		goto eS
	}
	nA = 1168
eT:
	yh = yg&8192 | nA
	if cF != 0 {
		goto eU
	}
eV:
	yj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(yh))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	if bs == yj {
		goto b
	}
	yk = *(*int32)(unsafe.Add(a, uint32(am)))
	if yk != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(am)+32))
	yl = 48
	ym = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	yn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+48)), base.Ui32(bs)))
	yo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	nB = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if uint32(yo) < uint32(nB) {
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(J)))
	yp = *(*int32)(unsafe.Add(a, uint32(nC)+968))
	if yp != 0 {
		goto b
	}
	nD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	nE = *(*int32)(unsafe.Add(a, uint32(J)+68))
	if nE == -1 {
		goto eW
	}
	gm = nE
eX:
	if uint32(nD) < uint32(gm) {
		goto b
	}
	K = nC + 832
	yq = 5
	yr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(yr+172)))
	ys = *(*int32)(unsafe.Add(a, uint32(gn)+112))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+968))
	if yt != 0 {
		goto b
	}
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	nF = 0
	*(*uint16)(unsafe.Add(a, uint32(K)+2349)) = uint16(nF)
	nG = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+2348)) = uint8(nG)
	*(*uint8)(unsafe.Add(a, uint32(K)+2351)) = uint8(nF)
	*(*int64)(unsafe.Add(a, uint32(K)+2340)) = base.I64_extend_i32_u(nD) | base.I64_extend_i32_u(gm)<<32
	if yu == nG {
		goto eY
	}
	yL = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+2316)) = uint8(yL)
	yM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+3196))))
	if yM != 99 {
		goto b
	}
eZ:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+3196)), uint32(yq))
	yN = *(*int32)(unsafe.Add(a, uint32(K)))
	gt = *(*int32)(unsafe.Add(a, uint32(yN)+68))
	yO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gt)+1260)), base.Ui32(int32(2))))
	yP = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(gt)+1276)), uint32(yP))
	m.StepsLeft = b - 1
	Fn7353(m, gt)
	a = m.M
	b = m.StepsLeft
b:
	if cE == 0 {
		aY = nz
		goto w
	}
	cZ = i & -1048576
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	nR = as & 1016
	if base.B2i32(nR == 272)|base.B2i32(as&4208 != 16) != 0 {
		goto af
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if nS == 0 {
		goto e0
	}
	nT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(nS)+256))
	nU = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if nU != 0 {
		goto e1
	}
e2:
	nY = 1
	nZ = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if nZ == 0 {
		c1 = nY
		goto ag
	}
	yS = *(*int32)(unsafe.Add(a, uint32(c0)+80))
	gv = yS
	n0 = nZ << 2
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yT = *(*int32)(unsafe.Add(a, uint32(gv)))
	if uint32(nT-yT) <= 1048575 {
		goto af
	}
	n1 = 4
	n2 = n0 - n1
	if n2 != 0 {
		gv = gv + n1
		n0 = n2
		goto e3
	}
	c1 = nY
ag:
	if c1 != 0 {
		bx = as
		goto ah
	}
	if nR == 144 {
		goto e4
	}
	n3 = 4
e5:
	yV = *(*int32)(unsafe.Add(a, uint32(i+n3)))
	n4 = yV << (uint(int32(uint32(as^-1)>>10)&1) % 32)
	if n4 == 0 {
		bx = as
		goto ah
	}
	yW = *(*int32)(unsafe.Add(a, uint32(cZ)+32))
	yX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(yW)+48)), base.Ui32(n4)))
	yY = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = yY
ah:
	yZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y0 = bx&-38912 | 1072
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(y0))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = yZ
	n5 = bx&32768 | 16384
	y1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if y1 != 0 {
		aY = n5
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c2 == 0 {
		aY = n5
		goto w
	}
	gw = 49152
	y2 = *(*int32)(unsafe.Add(a, uint32(c2)+240))
	if i == y2 {
		aY = gw
		goto w
	}
	c3 = i & -4096
	n6 = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if n6 == 25952916 {
		goto e6
	}
	of = n6
e7:
	og = of + int32(uint32(i)>>6)&60
	zr = *(*int32)(unsafe.Add(a, uint32(og)+8))
	*(*int32)(unsafe.Add(a, uint32(og)+8)) = int32(int64(zr) | int64(int32(1)<<(uint(int32(uint32(i)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(c2)+240)) = i
	aY = gw
w:
	zs = *(*int32)(unsafe.Add(a, uint32(l0)))
	zt = zs | aY
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(zt))
	aZ = l0
	goto i
eu:
	m4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if m4 == 0 {
		goto v
	}
	xF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if cM&64 != 0 {
		goto e8
	}
	m5 = xF
e9:
	base.MemoryCopy(m, bt, m5, m4)
	goto v
e8:
	m5 = Z + 8
	goto e9
ev:
	f3 = Z + 8
	goto ew
ex:
	ar = f3
	goto ey
ez:
	aW = bt
	goto eA
eB:
	if r == 0 {
		goto v
	}
	f4 = aW
	f5 = ar
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(xH)
	m6 = f5 + 2
	if uint32(m6) < uint32(ar+r<<1) {
		f4 = f4 + 1
		f5 = m6
		goto fa
	}
	goto v
eC:
	m7 = int32(uint32(r) >> 5)
	if m7 != 0 {
		goto fb
	}
fc:
	if r&16 != 0 {
		goto fd
	}
fe:
	nd = r & 15
	if nd == 0 {
		goto aF
	}
	f6 = r & 1073741808
	ne = r & 3
	nf = 0
	if 4 <= uint32(nd) {
		goto ff
	}
	f9 = nf
fg:
	ni = 1
	ga = ar + (r<<(uint(ni)%32)&2147483616 + f9<<(uint(ni)%32))
	gb = aW + (f9 + f6)
	nj = ne
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	*(*uint8)(unsafe.Add(a, uint32(gb))) = uint8(xM)
	nk = 1
	nl = nj - nk
	if nl != 0 {
		ga = ga + 2
		gb = gb + nk
		nj = nl
		goto fh
	}
aF:
	goto v
fb:
	cN = ar
	cO = aW
	m8 = m7
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, cN, cO)
	a = m.M
	b = m.StepsLeft
	m9 = 32
	m.StepsLeft = b - 1
	Fn321(m, cN+m9, cO+16)
	a = m.M
	b = m.StepsLeft
	na = m8 - 1
	if na != 0 {
		cN = cN - -64
		cO = cO + m9
		m8 = na
		goto fi
	}
	goto fc
fd:
	nb = 4
	nc = int32(uint32(r)>>(uint(nb)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, ar+nc<<5, aW+nc<<(uint(nb)%32))
	a = m.M
	b = m.StepsLeft
	goto fe
ff:
	aX = ar + f6<<1
	f7 = nf
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = f7 + (aW + f6)
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(xI)
	ng = 2
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ng))))
	*(*uint8)(unsafe.Add(a, uint32(cP+1))) = uint8(xJ)
	nh = 4
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(aX+nh))))
	*(*uint8)(unsafe.Add(a, uint32(cP+ng))) = uint8(xK)
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+6))))
	*(*uint8)(unsafe.Add(a, uint32(cP+3))) = uint8(xL)
	f8 = f7 + nh
	if r&12 != f8 {
		aX = aX + 8
		f7 = f8
		goto fj
	}
	if ne == 0 {
		goto aF
	}
	f9 = f8
	goto fg
fk:
	oh = 16384
	gG = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	oi = *(*int32)(unsafe.Add(a, uint32(gG)))
	if oi&16 != 0 {
		f2 = bu
		Z = gG
		cM = oi
		bt = gc
		m3 = oh
		goto et
	}
	goto eP
eQ:
	xN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gc = bt + xN
	n = f2
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	nm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gc - nm
	nn = *(*int32)(unsafe.Add(a, uint32(n)))
	xO = nn&8192 | 1072
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(xO))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = nm
	xP = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if xP != 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ == 0 {
		goto L
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(cQ)+240))
	if n == xQ {
		goto L
	}
	cR = n & -4096
	no = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	if no == 25952916 {
		goto fm
	}
	nx = no
fn:
	ny = nx + int32(uint32(n)>>6)&60
	yf = *(*int32)(unsafe.Add(a, uint32(ny)+8))
	*(*int32)(unsafe.Add(a, uint32(ny)+8)) = int32(int64(yf) | int64(int32(1)<<(uint(int32(uint32(n)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(cQ)+240)) = n
L:
	if nn&32768 == 0 {
		goto fk
	}
	if bu != l0 {
		n = bu
		goto fl
	}
	nz = 16384
	goto eR
fm:
	gd = cQ + 232
	xR = *(*int32)(unsafe.Add(a, uint32(cR&-1048576)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(xR)))
	xS = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[36])))
	if xS == 0 {
		goto fo
	}
	cS = *(*int32)(unsafe.Add(a, uint32(gd)))
	xT = *(*int32)(unsafe.Add(a, uint32(cS)+32))
	if uint32(xT) <= 71 {
		goto fp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto aG
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gf = (0-ge)&7 + ge
	gg = gf + 72
	xV = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if base.B2i32(uint32(xV) < uint32(gg))|base.B2i32(uint32(gg) < uint32(ge)) != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = gg
	if gf != 0 {
		bw = gf
		goto fq
	}
aG:
	m.StepsLeft = b - 1
	xW = Fn2611(m, cS, 72)
	a = m.M
	b = m.StepsLeft
	gh = xW
fr:
	if gh == 0 {
		goto fs
	}
	bw = gh
fq:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cR
	base.MemoryFill(m, bw+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = bw
	cU = *(*int32)(unsafe.Add(a, uint32(gd)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if cV != 0 {
		goto ft
	}
fu:
	xY = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if xY == 0 {
		goto M
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = xZ
aH:
	np = 0
	if cW != 0 {
		goto fv
	}
	nt = np
fw:
	x1 = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if uint32(nt) < uint32(x1) {
		goto M
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[45]))))
	if x2 == 0 {
		goto fx
	}
fy:
	I = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[46])))
	nv = *(*int32)(unsafe.Add(a, uint32(I)+144))
	x5 = *(*int32)(unsafe.Add(a, uint32(nv)))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+968))
	if x6 == 3 {
		goto M
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(I)+204))
	if x7 != 99 {
		goto M
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I)+208)) = x8
	x9 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gj = x9 - 1
	nw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(nw) <= uint32(gj) {
		goto fz
	}
	ya = *(*int32)(unsafe.Add(a, uint32(I)+8))
	yb = *(*int32)(unsafe.Add(a, uint32(ya+gj<<2)))
	*(*int32)(unsafe.Add(a, uint32(I)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(I))) = yb - -1048576
	yc = *(*int32)(unsafe.Add(a, uint32(nv)))
	gk = *(*int32)(unsafe.Add(a, uint32(yc)+68))
	yd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gk)+1260)), base.Ui32(int32(1))))
	ye = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(gk)+1276)), uint32(ye))
	m.StepsLeft = b - 1
	Fn7353(m, gk)
	a = m.M
	b = m.StepsLeft
M:
	gl = bw
fA:
	if gl == 0 {
		goto L
	}
	nx = gl
	goto fn
fo:
	gl = 0
	goto fA
fz:
	m.StepsLeft = b - 1
	Fn10874(m, gj, nw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	m.StepsLeft = b - 1
	xU = Fn2612(m, cS, 72)
	a = m.M
	b = m.StepsLeft
	gh = xU
	goto fr
ft:
	gi = *(*int32)(unsafe.Add(a, uint32(cU)))
	if gi != cV {
		cW = gi
		goto aH
	}
	xX = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if xX != cV+16 {
		cW = gi
		goto aH
	}
	goto fu
fv:
	cX = cW
	nq = np
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	nr = x0 + (nq - cX) - 16
	ns = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ns != 0 {
		cX = ns
		nq = nr
		goto fB
	}
	nt = nr
	goto fw
fx:
	nu = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[45]))) = uint8(nu)
	x3 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[47])))
	x4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x3)+2284)), base.Ui32(nu)))
	goto fy
eS:
	nA = 5264
	goto eT
eU:
	yi = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+an))) = uint8(yi)
	goto eV
eW:
	gm = nB
	goto eX
eY:
	yv = *(*int32)(unsafe.Add(a, uint32(K)))
	gp = *(*int32)(unsafe.Add(a, uint32(yv)+68))
	if gp != gn {
		goto aI
	}
	yw = *(*int32)(unsafe.Add(a, uint32(gn)+112))
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+968))
	if yx&-2 == 2 {
		goto aI
	}
	yy = *(*int32)(unsafe.Add(a, uint32(gp)+112))
	nH = 1
	*(*uint8)(unsafe.Add(a, uint32(yy)+3668)) = uint8(nH)
	cY = *(*int32)(unsafe.Add(a, uint32(gp)+112))
	yz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cY)+4020)), base.Ui32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(cY)+944))
	if nI == 0 {
		goto aJ
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cY)+940))
	nJ = nI << 2
	gr = nJ - 4
	nK = 28
	if gr&nK != nK {
		goto fC
	}
	nP = gq
fD:
	if uint32(gr) < 28 {
		goto aJ
	}
	x = nP
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yB = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(yB)+2316)) = uint8(aa)
	yC = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*uint8)(unsafe.Add(a, uint32(yC)+2316)) = uint8(aa)
	yD = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*uint8)(unsafe.Add(a, uint32(yD)+2316)) = uint8(aa)
	yE = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*uint8)(unsafe.Add(a, uint32(yE)+2316)) = uint8(aa)
	yF = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*uint8)(unsafe.Add(a, uint32(yF)+2316)) = uint8(aa)
	yG = *(*int32)(unsafe.Add(a, uint32(x+20)))
	*(*uint8)(unsafe.Add(a, uint32(yG)+2316)) = uint8(aa)
	yH = *(*int32)(unsafe.Add(a, uint32(x+24)))
	*(*uint8)(unsafe.Add(a, uint32(yH)+2316)) = uint8(aa)
	yI = *(*int32)(unsafe.Add(a, uint32(x+28)))
	*(*uint8)(unsafe.Add(a, uint32(yI)+2316)) = uint8(aa)
	nQ = x + 32
	if nQ != gq+nJ {
		x = nQ
		goto fE
	}
aJ:
	yJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cY)+4020)), base.Ui32(int32(1))))
	yK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+3196))))
	if yK == 99 {
		goto eZ
	}
	goto b
aI:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	gs = gq
	nL = 0 - (int32(uint32(gr)>>2)+1)&7
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yA = *(*int32)(unsafe.Add(a, uint32(gs)))
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(yA)+2316)) = uint8(nM)
	nN = gs + 4
	nO = nL + nM
	if nO != 0 {
		gs = nN
		nL = nO
		goto fF
	}
	nP = nN
	goto fD
af:
	if as&4096 == 0 {
		bx = as
		goto ah
	}
	yU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = base.B2i32(yU != 0)
	goto ag
e0:
	c1 = 0
	goto ag
e1:
	yQ = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	gu = yQ
	nV = nU << 2
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yR = *(*int32)(unsafe.Add(a, uint32(gu)))
	if uint32(nT-yR) <= 1048575 {
		goto af
	}
	nW = 4
	nX = nV - nW
	if nX != 0 {
		gu = gu + nW
		nV = nX
		goto fG
	}
	goto e2
e4:
	n3 = 12
	goto e5
e6:
	gx = c2 + 232
	y3 = *(*int32)(unsafe.Add(a, uint32(c3&-1048576)+32))
	by = *(*int32)(unsafe.Add(a, uint32(y3)))
	y4 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[36])))
	if y4 == 0 {
		goto fH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(gx)))
	y5 = *(*int32)(unsafe.Add(a, uint32(c4)+32))
	if uint32(y5) <= 71 {
		goto fI
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 == 0 {
		goto aK
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gz = (0-gy)&7 + gy
	gA = gz + 72
	y7 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if base.B2i32(uint32(y7) < uint32(gA))|base.B2i32(uint32(gA) < uint32(gy)) != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = gA
	if gz != 0 {
		bz = gz
		goto fJ
	}
aK:
	m.StepsLeft = b - 1
	y8 = Fn2611(m, c4, 72)
	a = m.M
	b = m.StepsLeft
	gB = y8
fK:
	if gB == 0 {
		goto fL
	}
	bz = gB
fJ:
	*(*int32)(unsafe.Add(a, uint32(bz))) = c3
	base.MemoryFill(m, bz+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = bz
	c6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if c7 != 0 {
		goto fM
	}
fN:
	za = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if za == 0 {
		goto N
	}
	zb = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = zb
aL:
	n7 = 0
	if c8 != 0 {
		goto fO
	}
	ob = n7
fP:
	zd = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	if uint32(ob) < uint32(zd) {
		goto N
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[45]))))
	if ze == 0 {
		goto fQ
	}
fR:
	L = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
	od = *(*int32)(unsafe.Add(a, uint32(L)+144))
	zh = *(*int32)(unsafe.Add(a, uint32(od)))
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+968))
	if zi == 3 {
		goto N
	}
	zj = *(*int32)(unsafe.Add(a, uint32(L)+204))
	if zj != 99 {
		goto N
	}
	zk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L)+208)) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gD = zl - 1
	oe = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(oe) <= uint32(gD) {
		goto fS
	}
	zm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	zn = *(*int32)(unsafe.Add(a, uint32(zm+gD<<2)))
	*(*int32)(unsafe.Add(a, uint32(L)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(L))) = zn - -1048576
	zo = *(*int32)(unsafe.Add(a, uint32(od)))
	gE = *(*int32)(unsafe.Add(a, uint32(zo)+68))
	zp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gE)+1260)), base.Ui32(int32(1))))
	zq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(gE)+1276)), uint32(zq))
	m.StepsLeft = b - 1
	Fn7353(m, gE)
	a = m.M
	b = m.StepsLeft
N:
	gF = bz
fT:
	if gF == 0 {
		aY = gw
		goto w
	}
	of = gF
	goto e7
fH:
	gF = 0
	goto fT
fS:
	m.StepsLeft = b - 1
	Fn10874(m, gD, oe)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	m.StepsLeft = b - 1
	y6 = Fn2612(m, c4, 72)
	a = m.M
	b = m.StepsLeft
	gB = y6
	goto fK
fM:
	gC = *(*int32)(unsafe.Add(a, uint32(c6)))
	if gC != c7 {
		c8 = gC
		goto aL
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if y9 != c7+16 {
		c8 = gC
		goto aL
	}
	goto fN
fO:
	c9 = c8
	n8 = n7
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zc = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	n9 = zc + (n8 - c9) - 16
	oa = *(*int32)(unsafe.Add(a, uint32(c9)))
	if oa != 0 {
		c9 = oa
		n8 = n9
		goto fU
	}
	ob = n9
	goto fP
fQ:
	oc = 1
	*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[45]))) = uint8(oc)
	zf = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47])))
	zg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zf)+2284)), base.Ui32(oc)))
	goto fR
a7:
	zw = m.G0
	at = zw - 16
	m.G0 = at
	au = l0 & -1048576
	e = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ok = l0
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(ok)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if bA&16 == 0 {
		ok = j
		goto fV
	}
	gH = e + 5824
	gI = *(*int32)(unsafe.Add(a, uint32(au)))
	if bA&1016 != 144 {
		goto l
	}
	ol = bA & 4096
	if ol != 0 {
		goto fW
	}
fX:
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(gJ) < uint32(av) {
		goto l
	}
	if bA&5120|gI == 0 {
		goto fY
	}
	if bA&1024 != 0 {
		goto l
	}
ai:
	ow = 1
	ox = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	zD = Fn6041(m, gH, j, l0, ox, gJ<<(uint(ow)%32))
	a = m.M
	b = m.StepsLeft
	if zD == 0 {
		goto fZ
	}
	a0 = ox
	dh = gJ
	di = ow
	dj = base.B2i32(ol != 0)
aM:
	Ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	pm = 0
	g2 = pm
	ax = l0
	pn = pm
	ay = a0
	g3 = Ag
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	Ah = g3 | 32768
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ax))), uint32(Ah))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = g2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if g5&16 != 0 {
		goto f0
	}
	g6 = g4
	g7 = ax
	g8 = g5
	a1 = g6
	po = g7
	pp = g8
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	Ai = pp | 16384
	Aj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a1))), uint32(Ai))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = po
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if ha&16 == Aj {
		g6 = g9
		g7 = a1
		g8 = ha
		a1 = g6
		po = g7
		pp = g8
		goto f1
	}
	dk = a1
	bC = g9
	hb = ha
f2:
	if di&base.B2i32(ay == a0) != 0 {
		goto x
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if hb&64 != 0 {
		goto f3
	}
	dl = Ak
f4:
	a2 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if hb&1024 == 0 {
		goto f5
	}
	if ay != 0 {
		goto f6
	}
	hc = 2
f7:
	if dl != 0 {
		goto f8
	}
	dm = 1
f9:
	if uint32(a2) <= 15 {
		goto ga
	}
	m.StepsLeft = b - 1
	Fn316(m, dm, a2, hc, a2)
	a = m.M
	b = m.StepsLeft
x:
	Am = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ps = ay + Am<<1
	hf = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if hg&16 == 0 {
		g2 = dk
		ax = hf
		ay = ps
		g3 = hg
		goto aN
	}
	hh = dk
	bD = hf
	pt = pn
	bE = ps
	hi = hg
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	An = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if hi&64 != 0 {
		goto gc
	}
	dn = An
gd:
	a3 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if hi&1024 == 0 {
		goto ge
	}
	if bE != 0 {
		goto gf
	}
	hj = 2
gg:
	if dn != 0 {
		goto gh
	}
	do = 1
gi:
	if uint32(a3) <= 15 {
		goto gj
	}
	m.StepsLeft = b - 1
	Fn316(m, do, a3, hj, a3)
	a = m.M
	b = m.StepsLeft
O:
	if hh != l0 {
		goto gk
	}
	pJ = pt
gl:
	AS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dj != 0 {
		goto gm
	}
	pK = 144
gn:
	AT = AS&8192 | pK
	if dj != 0 {
		goto gp
	}
gq:
	AV = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(AT))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	pL = dh << 1
	if pL == AV {
		goto c
	}
	AW = *(*int32)(unsafe.Add(a, uint32(au)))
	if AW != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(au)+32))
	AX = 48
	AY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+48))))
	AZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(P)+48)), base.Ui32(pL)))
	A0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+48))))
	pM = *(*int32)(unsafe.Add(a, uint32(P)+60))
	if uint32(A0) < uint32(pM) {
		goto c
	}
	pN = *(*int32)(unsafe.Add(a, uint32(P)))
	A1 = *(*int32)(unsafe.Add(a, uint32(pN)+968))
	if A1 != 0 {
		goto c
	}
	pO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+48))))
	pP = *(*int32)(unsafe.Add(a, uint32(P)+68))
	if pP == -1 {
		goto gr
	}
	hw = pP
gs:
	if uint32(pO) < uint32(hw) {
		goto c
	}
	Q = pN + 832
	A2 = 5
	A3 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(A3+172)))
	A4 = *(*int32)(unsafe.Add(a, uint32(hx)+112))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+968))
	if A5 != 0 {
		goto c
	}
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	pQ = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+2349)) = uint16(pQ)
	pR = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+2348)) = uint8(pR)
	*(*uint8)(unsafe.Add(a, uint32(Q)+2351)) = uint8(pQ)
	*(*int64)(unsafe.Add(a, uint32(Q)+2340)) = base.I64_extend_i32_u(pO) | base.I64_extend_i32_u(hw)<<32
	if A6 == pR {
		goto gt
	}
	Bn = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+2316)) = uint8(Bn)
	Bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+3196))))
	if Bo != 99 {
		goto c
	}
gu:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+3196)), uint32(A2))
	Bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	hC = *(*int32)(unsafe.Add(a, uint32(Bp)+68))
	Bq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hC)+1260)), base.Ui32(int32(2))))
	Br = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hC)+1276)), uint32(Br))
	m.StepsLeft = b - 1
	Fn7353(m, hC)
	a = m.M
	b = m.StepsLeft
c:
	if di == 0 {
		a4 = pJ
		goto y
	}
	dy = j & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	p2 = az & 1016
	if base.B2i32(p2 == 272)|base.B2i32(az&4208 != 16) != 0 {
		goto aj
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if p3 == 0 {
		goto gv
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(p3)+256))
	p5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	if p5 != 0 {
		goto gw
	}
gx:
	p9 = 1
	qa = *(*int32)(unsafe.Add(a, uint32(dz)+84))
	if qa == 0 {
		dA = p9
		goto ak
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(dz)+80))
	hE = Bu
	qb = qa << 2
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(hE)))
	if uint32(p4-Bv) <= 1048575 {
		goto aj
	}
	qc = 4
	qd = qb - qc
	if qd != 0 {
		hE = hE + qc
		qb = qd
		goto gy
	}
	dA = p9
ak:
	if dA != 0 {
		bI = az
		goto al
	}
	if p2 == 144 {
		goto gz
	}
	qe = 4
gA:
	Bx = *(*int32)(unsafe.Add(a, uint32(j+qe)))
	qf = Bx << (uint(int32(uint32(az^-1)>>10)&1) % 32)
	if qf == 0 {
		bI = az
		goto al
	}
	By = *(*int32)(unsafe.Add(a, uint32(dy)+32))
	Bz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(By)+48)), base.Ui32(qf)))
	BA = *(*int32)(unsafe.Add(a, uint32(j)))
	bI = BA
al:
	BB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BC = bI&-38912 | 48
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(BC))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = BB
	qg = bI&32768 | 16384
	BD = *(*int32)(unsafe.Add(a, uint32(dy)))
	if BD != 0 {
		a4 = qg
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(au)))
	if dB == 0 {
		a4 = qg
		goto y
	}
	hF = 49152
	BE = *(*int32)(unsafe.Add(a, uint32(dB)+240))
	if j == BE {
		a4 = hF
		goto y
	}
	dC = j & -4096
	qh = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	if qh == 25952916 {
		goto gB
	}
	qq = qh
gC:
	qr = qq + int32(uint32(j)>>6)&60
	B3 = *(*int32)(unsafe.Add(a, uint32(qr)+8))
	*(*int32)(unsafe.Add(a, uint32(qr)+8)) = int32(int64(B3) | int64(int32(1)<<(uint(int32(uint32(j)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(dB)+240)) = j
	a4 = hF
y:
	B4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	B5 = B4 | a4
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(B5))
	a5 = l0
z:
	m.G0 = at + 16
	bW = a5
	goto E
l:
	if uint32(av) <= 256 {
		goto gD
	}
	gM = av + 5
	if 1048577 <= uint32(gM) {
		goto gE
	}
	gN = int32(1) << (uint(0-base.I32_clz(av+4)) % 32)
gF:
	oQ = gN << 1
	m.StepsLeft = b - 1
	N = Fn1061(m, oQ)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto gG
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	zO = 1
	zP = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(zO))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = oQ - 8
	if gI == zP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = N
	oR = at + 12
	oS = 0
	zQ = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	zR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	gO = 32 - oU
	gP = int32(1) << (uint(gO) % 32)
	oV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if oV != 0 {
		goto gH
	}
	gQ = oS
gI:
	if uint32(int32(uint32(gQ*3)>>2)) <= uint32(oT+zR) {
		goto gJ
	}
	o0 = oU
	df = oV
	o1 = gO
	o2 = gP
gK:
	o3 = -2
	o4 = zQ * -480352335
	if uint32(o4) <= 1 {
		goto gL
	}
	dg = o4 & o3
gM:
	gR = int32(uint32(dg) >> (uint(o0) % 32))
	o5 = 2
	gS = df + gR<<(uint(o5)%32)
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if uint32(gT) < uint32(o5) {
		goto gN
	}
	o7 = -1
	gU = 1
	o8 = gR
	o9 = gS
	pa = gT
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = 1
	*(*int32)(unsafe.Add(a, uint32(o9))) = pa | gV
	pb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	gW = (gU + o8) & int32(int64(o7<<(uint(o1)%32))^int64(o7))
	gX = pb + gW<<2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if uint32(gV) < uint32(gY) {
		gU = gU + gV
		o8 = gW
		o9 = gX
		pa = gY
		goto gO
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	pc = gX
	pd = gY
	gZ = pb + int32(1)<<(uint(32-zU)%32)<<2 + gW<<3
gP:
	pe = 1
	if pd == pe {
		goto gQ
	}
	pg = dg
gR:
	*(*int32)(unsafe.Add(a, uint32(pc))) = pg
	zW = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = zW
	zX = *(*int32)(unsafe.Add(a, uint32(at+8)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = zX
	zY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = zY + 1
	ph = pe
gS:
	if ph == 0 {
		goto gT
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	pi = z0 + z1 + 8
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = pi
	z2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if uint32(pi) <= uint32(z2<<3) {
		goto P
	}
	pj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	z3 = *(*int32)(unsafe.Add(a, uint32(pj)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+968))
	if z4 == 3 {
		goto P
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if z5 != 99 {
		goto P
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = z6
	z7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	g0 = z7 - 1
	pk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if uint32(pk) <= uint32(g0) {
		goto gU
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8+g0<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = z9 - -1048576
	Aa = *(*int32)(unsafe.Add(a, uint32(pj)))
	g1 = *(*int32)(unsafe.Add(a, uint32(Aa)+68))
	Ab = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(g1)+1260)), base.Ui32(int32(1))))
	Ac = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g1)+1276)), uint32(Ac))
	m.StepsLeft = b - 1
	Fn7353(m, g1)
	a = m.M
	b = m.StepsLeft
P:
	a0 = N + 8
	dh = gN - 5
	di = g
	dj = 1
	goto aM
fW:
	zx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	zy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(zx-8)))))
	if 1 < uint32(zy) {
		goto l
	}
	goto fX
fY:
	om = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if om == 0 {
		goto ai
	}
	on = *(*int32)(unsafe.Add(a, uint32(j)+8))
	da = *(*int32)(unsafe.Add(a, uint32(om)+256))
	oo = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if oo != 0 {
		goto gV
	}
gW:
	os = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if os == 0 {
		goto ai
	}
	zB = *(*int32)(unsafe.Add(a, uint32(da)+80))
	gL = zB
	ot = os << 2
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zC = *(*int32)(unsafe.Add(a, uint32(gL)))
	if uint32(on-zC) <= 1048575 {
		goto l
	}
	ou = 4
	ov = ot - ou
	if ov != 0 {
		gL = gL + ou
		ot = ov
		goto gX
	}
	goto ai
gV:
	zz = *(*int32)(unsafe.Add(a, uint32(da)+8))
	gK = zz
	op = oo << 2
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zA = *(*int32)(unsafe.Add(a, uint32(gK)))
	if uint32(on-zA) <= 1048575 {
		goto l
	}
	oq = 4
	or = op - oq
	if or != 0 {
		gK = gK + oq
		op = or
		goto gY
	}
	goto gW
fZ:
	a5 = 0
	goto z
gD:
	oy = 0 - base.I32_clz(av-1)
	db = int32(2) << (uint(oy) % 32)
	if gI != 0 {
		goto gZ
	}
	oz = au + 32
g0:
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	zF = m.G0
	dc = zF - 16
	m.G0 = dc
	zG = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if zG == 0 {
		goto g1
	}
	bB = int32(int64(db)+int64(int32(7))) & -8
	if 1024 < uint32(bB) {
		goto am
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	oE = oD + bB
	zI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if uint32(zI) < uint32(oE) {
		goto g2
	}
	oH = oD
	oI = oE
g3:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = oI
	aw = oH
A:
	m.G0 = dc + 16
	if aw == 0 {
		goto g4
	}
	a0 = aw
	dh = int32(1) << (uint(oy) % 32)
	di = g
	dj = g
	goto aM
gZ:
	zE = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	oz = zE & -4
	goto g0
g1:
	m.StepsLeft = b - 1
	oB = Fn1061(m, db)
	a = m.M
	b = m.StepsLeft
	if oB != 0 {
		aw = oB
		goto A
	}
	oC = 0
	m.StepsLeft = b - 1
	zH = Fn3834(m, oA, oC, db, oC)
	a = m.M
	b = m.StepsLeft
	aw = zH
	goto A
am:
	m.StepsLeft = b - 1
	oJ = Fn1061(m, bB)
	a = m.M
	b = m.StepsLeft
	if oJ == 0 {
		goto g5
	}
	de = oJ
g6:
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = de
	oL = dc + 12
	m.StepsLeft = b - 1
	zL = Fn3682(m, e+5864, oL, oL)
	a = m.M
	b = m.StepsLeft
	if zL != 0 {
		goto g7
	}
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	aw = 0
	goto A
g2:
	m.StepsLeft = b - 1
	zJ = Fn3680(m, gH)
	a = m.M
	b = m.StepsLeft
	if zJ != 99 {
		goto am
	}
	oF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	oG = oF + bB
	zK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if uint32(zK) < uint32(oG) {
		goto am
	}
	oH = oF
	oI = oG
	goto g3
g5:
	dd = 0
	m.StepsLeft = b - 1
	oK = Fn3834(m, oA, dd, bB, dd)
	a = m.M
	b = m.StepsLeft
	if oK == dd {
		aw = dd
		goto A
	}
	de = oK
	goto g6
g7:
	zM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	oM = int32(int64(zM) + int64(db))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = oM
	zN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if uint32(zN<<3) < uint32(oM) {
		goto g8
	}
g9:
	aw = de
	goto A
g8:
	m.StepsLeft = b - 1
	Fn3683(m, gH)
	a = m.M
	b = m.StepsLeft
	goto g9
g4:
	a5 = 0
	goto z
gE:
	oN = 1073741827
	oO = int32(uint32(gM)>>3) + gM
	if uint32(oN) <= uint32(oO) {
		goto ha
	}
	oP = oO
hb:
	gN = oP
	goto gF
ha:
	oP = oN
	goto hb
gG:
	a5 = 0
	goto z
gT:
	pl = 1
	Ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(pl)))
	if Ad != pl {
		goto hc
	}
	Ae = 0
	Af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	a5 = Ae
	goto z
gH:
	gQ = gP
	goto gI
gJ:
	oW = 2
	if uint32(oT) < uint32(int32(uint32(gQ)>>(uint(oW)%32))) {
		goto hd
	}
	oX = gP
he:
	m.StepsLeft = b - 1
	zS = Fn2608(m, e+6768, oX)
	a = m.M
	b = m.StepsLeft
	if zS == 2 {
		ph = oS
		goto gS
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	oZ = 32 - oY
	zT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	o0 = oY
	df = zT
	o1 = oZ
	o2 = int32(1) << (uint(oZ) % 32)
	goto gK
hd:
	oX = oW << (uint(gO) % 32)
	goto he
gL:
	dg = o3
	goto gM
gN:
	if df != 0 {
		goto hf
	}
	o6 = 0
hg:
	pc = gS
	pd = gT
	gZ = df + o6<<2 + gR<<3
	goto gP
hf:
	o6 = o2
	goto hg
gQ:
	zV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	pf = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = zV - pf
	pg = dg | pf
	goto gR
gU:
	m.StepsLeft = b - 1
	Fn10874(m, g0, pk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	a5 = 0
	goto z
f0:
	dk = ax
	bC = g4
	hb = g5
	goto f2
f3:
	dl = bC + 8
	goto f4
f5:
	pq = a2 << 1
	if pq == 0 {
		goto x
	}
	base.MemoryCopy(m, ay, dl, pq)
	goto x
f6:
	hc = ay
	goto f7
f8:
	dm = dl
	goto f9
ga:
	if a2 == 0 {
		goto x
	}
	hd = dm
	he = hc
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	*(*uint16)(unsafe.Add(a, uint32(he))) = uint16(Al)
	pr = hd + 1
	if uint32(pr) < uint32(dm+a2) {
		hd = pr
		he = he + 2
		goto hh
	}
	goto x
hi:
	g2 = bF
	ax = hP
	pn = qs
	ay = hm
	g3 = hQ
	goto aN
gc:
	dn = bD + 8
	goto gd
ge:
	pu = a3 << 1
	if pu == 0 {
		goto O
	}
	base.MemoryCopy(m, bE, dn, pu)
	goto O
gf:
	hj = bE
	goto gg
gh:
	do = dn
	goto gi
gj:
	if a3 == 0 {
		goto O
	}
	hk = do
	hl = hj
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	*(*uint16)(unsafe.Add(a, uint32(hl))) = uint16(Ao)
	pv = hk + 1
	if uint32(pv) < uint32(do+a3) {
		hk = pv
		hl = hl + 2
		goto hj
	}
	goto O
hk:
	qs = 16384
	hP = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if hQ&16 != 0 {
		hh = bF
		bD = hP
		pt = qs
		bE = hm
		hi = hQ
		goto gb
	}
	goto hi
gk:
	Ap = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	hm = bE + Ap<<1
	o = hh
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hm - pw<<1
	px = *(*int32)(unsafe.Add(a, uint32(o)))
	Aq = px&8192 | 48
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(Aq))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = pw
	Ar = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if Ar != 0 {
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(au)))
	if dp == 0 {
		goto Q
	}
	As = *(*int32)(unsafe.Add(a, uint32(dp)+240))
	if o == As {
		goto Q
	}
	dq = o & -4096
	py = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	if py == 25952916 {
		goto hm
	}
	pH = py
hn:
	pI = pH + int32(uint32(o)>>6)&60
	AR = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = int32(int64(AR) | int64(int32(1)<<(uint(int32(uint32(o)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(dp)+240)) = o
Q:
	if px&32768 == 0 {
		goto hk
	}
	if bF != l0 {
		o = bF
		goto hl
	}
	pJ = 16384
	goto gl
hm:
	hn = dp + 232
	At = *(*int32)(unsafe.Add(a, uint32(dq&-1048576)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(At)))
	Au = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[36])))
	if Au == 0 {
		goto ho
	}
	dr = *(*int32)(unsafe.Add(a, uint32(hn)))
	Av = *(*int32)(unsafe.Add(a, uint32(dr)+32))
	if uint32(Av) <= 71 {
		goto hp
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if ds == 0 {
		goto aO
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	hp = (0-ho)&7 + ho
	hq = hp + 72
	Ax = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if base.B2i32(uint32(Ax) < uint32(hq))|base.B2i32(uint32(hq) < uint32(ho)) != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = hq
	if hp != 0 {
		bH = hp
		goto hq
	}
aO:
	m.StepsLeft = b - 1
	Ay = Fn2611(m, dr, 72)
	a = m.M
	b = m.StepsLeft
	hr = Ay
hr:
	if hr == 0 {
		goto hs
	}
	bH = hr
hq:
	*(*int32)(unsafe.Add(a, uint32(bH))) = dq
	base.MemoryFill(m, bH+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(dq)+16)) = bH
	dt = *(*int32)(unsafe.Add(a, uint32(hn)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du != 0 {
		goto ht
	}
hu:
	AA = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if AA == 0 {
		goto R
	}
	AB = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = AB
aP:
	pz = 0
	if dv != 0 {
		goto hv
	}
	pD = pz
hw:
	AD = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	if uint32(pD) < uint32(AD) {
		goto R
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[45]))))
	if AE == 0 {
		goto hx
	}
hy:
	O = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	pF = *(*int32)(unsafe.Add(a, uint32(O)+144))
	AH = *(*int32)(unsafe.Add(a, uint32(pF)))
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+968))
	if AI == 3 {
		goto R
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(O)+204))
	if AJ != 99 {
		goto R
	}
	AK = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O)+208)) = AK
	AL = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ht = AL - 1
	pG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(pG) <= uint32(ht) {
		goto hz
	}
	AM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	AN = *(*int32)(unsafe.Add(a, uint32(AM+ht<<2)))
	*(*int32)(unsafe.Add(a, uint32(O)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(O))) = AN - -1048576
	AO = *(*int32)(unsafe.Add(a, uint32(pF)))
	hu = *(*int32)(unsafe.Add(a, uint32(AO)+68))
	AP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hu)+1260)), base.Ui32(int32(1))))
	AQ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hu)+1276)), uint32(AQ))
	m.StepsLeft = b - 1
	Fn7353(m, hu)
	a = m.M
	b = m.StepsLeft
R:
	hv = bH
hA:
	if hv == 0 {
		goto Q
	}
	pH = hv
	goto hn
ho:
	hv = 0
	goto hA
hz:
	m.StepsLeft = b - 1
	Fn10874(m, ht, pG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	m.StepsLeft = b - 1
	Aw = Fn2612(m, dr, 72)
	a = m.M
	b = m.StepsLeft
	hr = Aw
	goto hr
ht:
	hs = *(*int32)(unsafe.Add(a, uint32(dt)))
	if hs != du {
		dv = hs
		goto aP
	}
	Az = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if Az != du+16 {
		dv = hs
		goto aP
	}
	goto hu
hv:
	dw = dv
	pA = pz
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AC = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	pB = AC + (pA - dw) - 16
	pC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if pC != 0 {
		dw = pC
		pA = pB
		goto hB
	}
	pD = pB
	goto hw
hx:
	pE = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[45]))) = uint8(pE)
	AF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[47])))
	AG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(AF)+2284)), base.Ui32(pE)))
	goto hy
gm:
	pK = 4240
	goto gn
gp:
	AU = 0
	*(*uint16)(unsafe.Add(a, uint32(a0+av<<1))) = uint16(AU)
	goto gq
gr:
	hw = pM
	goto gs
gt:
	A7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	hy = *(*int32)(unsafe.Add(a, uint32(A7)+68))
	if hy != hx {
		goto aQ
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(hx)+112))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+968))
	if A9&-2 == 2 {
		goto aQ
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(hy)+112))
	pS = 1
	*(*uint8)(unsafe.Add(a, uint32(Ba)+3668)) = uint8(pS)
	dx = *(*int32)(unsafe.Add(a, uint32(hy)+112))
	Bb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dx)+4020)), base.Ui32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(dx)+944))
	if pT == 0 {
		goto aR
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dx)+940))
	pU = pT << 2
	hA = pU - 4
	pV = 28
	if hA&pV != pV {
		goto hC
	}
	p0 = hz
hD:
	if uint32(hA) < 28 {
		goto aR
	}
	y = p0
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(Bd)+2316)) = uint8(ab)
	Be = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*uint8)(unsafe.Add(a, uint32(Be)+2316)) = uint8(ab)
	Bf = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*uint8)(unsafe.Add(a, uint32(Bf)+2316)) = uint8(ab)
	Bg = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*uint8)(unsafe.Add(a, uint32(Bg)+2316)) = uint8(ab)
	Bh = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*uint8)(unsafe.Add(a, uint32(Bh)+2316)) = uint8(ab)
	Bi = *(*int32)(unsafe.Add(a, uint32(y+20)))
	*(*uint8)(unsafe.Add(a, uint32(Bi)+2316)) = uint8(ab)
	Bj = *(*int32)(unsafe.Add(a, uint32(y+24)))
	*(*uint8)(unsafe.Add(a, uint32(Bj)+2316)) = uint8(ab)
	Bk = *(*int32)(unsafe.Add(a, uint32(y+28)))
	*(*uint8)(unsafe.Add(a, uint32(Bk)+2316)) = uint8(ab)
	p1 = y + 32
	if p1 != hz+pU {
		y = p1
		goto hE
	}
aR:
	Bl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dx)+4020)), base.Ui32(int32(1))))
	Bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+3196))))
	if Bm == 99 {
		goto gu
	}
	goto c
aQ:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	hB = hz
	pW = 0 - (int32(uint32(hA)>>2)+1)&7
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(hB)))
	pX = 1
	*(*uint8)(unsafe.Add(a, uint32(Bc)+2316)) = uint8(pX)
	pY = hB + 4
	pZ = pW + pX
	if pZ != 0 {
		hB = pY
		pW = pZ
		goto hF
	}
	p0 = pY
	goto hD
aj:
	if az&4096 == 0 {
		bI = az
		goto al
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = base.B2i32(Bw != 0)
	goto ak
gv:
	dA = 0
	goto ak
gw:
	Bs = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	hD = Bs
	p6 = p5 << 2
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(hD)))
	if uint32(p4-Bt) <= 1048575 {
		goto aj
	}
	p7 = 4
	p8 = p6 - p7
	if p8 != 0 {
		hD = hD + p7
		p6 = p8
		goto hG
	}
	goto gx
gz:
	qe = 12
	goto gA
gB:
	hG = dB + 232
	BF = *(*int32)(unsafe.Add(a, uint32(dC&-1048576)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(BF)))
	BG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36])))
	if BG == 0 {
		goto hH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(hG)))
	BH = *(*int32)(unsafe.Add(a, uint32(dD)+32))
	if uint32(BH) <= 71 {
		goto hI
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if dE == 0 {
		goto aS
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	hI = (0-hH)&7 + hH
	hJ = hI + 72
	BJ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if base.B2i32(uint32(BJ) < uint32(hJ))|base.B2i32(uint32(hJ) < uint32(hH)) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = hJ
	if hI != 0 {
		bK = hI
		goto hJ
	}
aS:
	m.StepsLeft = b - 1
	BK = Fn2611(m, dD, 72)
	a = m.M
	b = m.StepsLeft
	hK = BK
hK:
	if hK == 0 {
		goto hL
	}
	bK = hK
hJ:
	*(*int32)(unsafe.Add(a, uint32(bK))) = dC
	base.MemoryFill(m, bK+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = bK
	dF = *(*int32)(unsafe.Add(a, uint32(hG)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if dG != 0 {
		goto hM
	}
hN:
	BM = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if BM == 0 {
		goto S
	}
	BN = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = BN
aT:
	qi = 0
	if dH != 0 {
		goto hO
	}
	qm = qi
hP:
	BP = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	if uint32(qm) < uint32(BP) {
		goto S
	}
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[45]))))
	if BQ == 0 {
		goto hQ
	}
hR:
	R = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	qo = *(*int32)(unsafe.Add(a, uint32(R)+144))
	BT = *(*int32)(unsafe.Add(a, uint32(qo)))
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+968))
	if BU == 3 {
		goto S
	}
	BV = *(*int32)(unsafe.Add(a, uint32(R)+204))
	if BV != 99 {
		goto S
	}
	BW = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R)+208)) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hM = BX - 1
	qp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(qp) <= uint32(hM) {
		goto hS
	}
	BY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY+hM<<2)))
	*(*int32)(unsafe.Add(a, uint32(R)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(R))) = BZ - -1048576
	B0 = *(*int32)(unsafe.Add(a, uint32(qo)))
	hN = *(*int32)(unsafe.Add(a, uint32(B0)+68))
	B1 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hN)+1260)), base.Ui32(int32(1))))
	B2 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hN)+1276)), uint32(B2))
	m.StepsLeft = b - 1
	Fn7353(m, hN)
	a = m.M
	b = m.StepsLeft
S:
	hO = bK
hT:
	if hO == 0 {
		a4 = hF
		goto y
	}
	qq = hO
	goto gC
hH:
	hO = 0
	goto hT
hS:
	m.StepsLeft = b - 1
	Fn10874(m, hM, qp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hL:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	m.StepsLeft = b - 1
	BI = Fn2612(m, dD, 72)
	a = m.M
	b = m.StepsLeft
	hK = BI
	goto hK
hM:
	hL = *(*int32)(unsafe.Add(a, uint32(dF)))
	if hL != dG {
		dH = hL
		goto aT
	}
	BL = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if BL != dG+16 {
		dH = hL
		goto aT
	}
	goto hN
hO:
	dI = dH
	qj = qi
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BO = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	qk = BO + (qj - dI) - 16
	ql = *(*int32)(unsafe.Add(a, uint32(dI)))
	if ql != 0 {
		dI = ql
		qj = qk
		goto hU
	}
	qm = qk
	goto hP
hQ:
	qn = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[45]))) = uint8(qn)
	BR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[47])))
	BS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(BR)+2284)), base.Ui32(qn)))
	goto hR
f:
	m.G0 = aA + 16
	bW = bd
	goto E
hV:
	s5 = 1
	EO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(s5)))
	if EO != s5 {
		bd = g
		goto f
	}
	EP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	bd = g
	goto f
e:
	if uint32(aC) <= 513 {
		goto hW
	}
	hW = aC + 9
	if 1048577 <= uint32(hW) {
		goto hX
	}
	dN = int32(1) << (uint(0-base.I32_clz(aC+8)) % 32)
hY:
	m.StepsLeft = b - 1
	S = Fn1061(m, dN)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		bd = g
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	qY = 1
	Co = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S))), uint32(qY))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dN - 8
	if hS == Co {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = S
	qZ = aA + 12
	q0 = 0
	Cp = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	Cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	hX = 32 - q2
	hY = int32(1) << (uint(hX) % 32)
	q3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if q3 != 0 {
		goto hZ
	}
	hZ = q0
h0:
	if uint32(int32(uint32(hZ*3)>>2)) <= uint32(q1+Cq) {
		goto h1
	}
	q8 = q2
	dO = q3
	q9 = hX
	ra = hY
h2:
	rb = -2
	rc = Cp * -480352335
	if uint32(rc) <= 1 {
		goto h3
	}
	dP = rc & rb
h4:
	h0 = int32(uint32(dP) >> (uint(q8) % 32))
	rd = 2
	h1 = dO + h0<<(uint(rd)%32)
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if uint32(h2) < uint32(rd) {
		goto h5
	}
	rf = -1
	h3 = 1
	rg = h0
	rh = h1
	ri = h2
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = 1
	*(*int32)(unsafe.Add(a, uint32(rh))) = ri | h4
	rj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	h5 = (h3 + rg) & int32(int64(rf<<(uint(q9)%32))^int64(rf))
	h6 = rj + h5<<2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if uint32(h4) < uint32(h7) {
		h3 = h3 + h4
		rg = h5
		rh = h6
		ri = h7
		goto h6
	}
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	rk = h6
	rl = h7
	h8 = rj + int32(1)<<(uint(32-Ct)%32)<<2 + h5<<3
h7:
	rm = 1
	if rl == rm {
		goto h8
	}
	ro = dP
h9:
	*(*int32)(unsafe.Add(a, uint32(rk))) = ro
	Cv = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = Cv
	Cw = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	*(*int32)(unsafe.Add(a, uint32(h8)+4)) = Cw
	Cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = Cx + 1
	rp = rm
ia:
	if rp == 0 {
		goto hV
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+4))
	CA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	rq = Cz + CA + 8
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = rq
	CB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if uint32(rq) <= uint32(CB<<3) {
		goto T
	}
	rr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	CC = *(*int32)(unsafe.Add(a, uint32(rr)))
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+968))
	if CD == 3 {
		goto T
	}
	CE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if CE != 99 {
		goto T
	}
	CF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))) = CF
	CG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	h9 = CG - 1
	rs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if uint32(rs) <= uint32(h9) {
		goto ib
	}
	CH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	CI = *(*int32)(unsafe.Add(a, uint32(CH+h9<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = CI - -1048576
	CJ = *(*int32)(unsafe.Add(a, uint32(rr)))
	ia = *(*int32)(unsafe.Add(a, uint32(CJ)+68))
	CK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ia)+1260)), base.Ui32(int32(1))))
	CL = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ia)+1276)), uint32(CL))
	m.StepsLeft = b - 1
	Fn7353(m, ia)
	a = m.M
	b = m.StepsLeft
T:
	dQ = g
	a6 = S + 8
	dR = qY
	bO = dN - 9
	goto ar
a9:
	B7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	B8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B7-8)))))
	if 1 < uint32(B8) {
		goto e
	}
	goto ba
bb:
	qv = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if qv == 0 {
		goto X
	}
	qw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(qv)+256))
	qx = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	if qx != 0 {
		goto ic
	}
id:
	qB = *(*int32)(unsafe.Add(a, uint32(dJ)+84))
	if qB == 0 {
		goto X
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(dJ)+80))
	hV = Cb
	qC = qB << 2
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(hV)))
	if uint32(qw-Cc) <= 1048575 {
		goto e
	}
	qD = 4
	qE = qC - qD
	if qE != 0 {
		hV = hV + qD
		qC = qE
		goto ie
	}
	goto X
ic:
	B9 = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	hU = B9
	qy = qx << 2
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(hU)))
	if uint32(qw-Ca) <= 1048575 {
		goto e
	}
	qz = 4
	qA = qy - qz
	if qA != 0 {
		hU = hU + qz
		qy = qA
		goto ig
	}
	goto id
hW:
	qG = 1
	bM = qG << (uint(0-base.I32_clz(aC-qG)) % 32)
	if hS != 0 {
		goto ih
	}
	qH = aB + 32
ii:
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	Cf = m.G0
	dK = Cf - 16
	m.G0 = dK
	Cg = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if Cg == 0 {
		goto ij
	}
	bN = int32(int64(bM)+int64(int32(7))) & -8
	if 1024 < uint32(bN) {
		goto an
	}
	qL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	qM = qL + bN
	Ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if uint32(Ci) < uint32(qM) {
		goto ik
	}
	qP = qL
	qQ = qM
il:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = qQ
	aD = qP
B:
	m.G0 = dK + 16
	if aD != 0 {
		dQ = g
		a6 = aD
		dR = g
		bO = bM
		goto ar
	}
	bd = g
	goto f
ih:
	Ce = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	qH = Ce & -4
	goto ii
ij:
	m.StepsLeft = b - 1
	qJ = Fn1061(m, bM)
	a = m.M
	b = m.StepsLeft
	if qJ != 0 {
		aD = qJ
		goto B
	}
	qK = 0
	m.StepsLeft = b - 1
	Ch = Fn3834(m, qI, qK, bM, qK)
	a = m.M
	b = m.StepsLeft
	aD = Ch
	goto B
an:
	m.StepsLeft = b - 1
	qR = Fn1061(m, bN)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		goto im
	}
	dM = qR
in:
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = dM
	qT = dK + 12
	m.StepsLeft = b - 1
	Cl = Fn3682(m, f+5864, qT, qT)
	a = m.M
	b = m.StepsLeft
	if Cl != 0 {
		goto io
	}
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	aD = 0
	goto B
ik:
	m.StepsLeft = b - 1
	Cj = Fn3680(m, hR)
	a = m.M
	b = m.StepsLeft
	if Cj != 99 {
		goto an
	}
	qN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	qO = qN + bN
	Ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if uint32(Ck) < uint32(qO) {
		goto an
	}
	qP = qN
	qQ = qO
	goto il
im:
	dL = 0
	m.StepsLeft = b - 1
	qS = Fn3834(m, qI, dL, bN, dL)
	a = m.M
	b = m.StepsLeft
	if qS == dL {
		aD = dL
		goto B
	}
	dM = qS
	goto in
io:
	Cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	qU = int32(int64(Cm) + int64(bM))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = qU
	Cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if uint32(Cn<<3) < uint32(qU) {
		goto ip
	}
iq:
	aD = dM
	goto B
ip:
	m.StepsLeft = b - 1
	Fn3683(m, hR)
	a = m.M
	b = m.StepsLeft
	goto iq
hX:
	qV = 1073741831
	qW = int32(uint32(hW)>>3) + hW
	if uint32(qV) <= uint32(qW) {
		goto ir
	}
	qX = qW
is:
	dN = qX
	goto hY
ir:
	qX = qV
	goto is
hZ:
	hZ = hY
	goto h0
h1:
	q4 = 2
	if uint32(q1) < uint32(int32(uint32(hZ)>>(uint(q4)%32))) {
		goto it
	}
	q5 = hY
iu:
	m.StepsLeft = b - 1
	Cr = Fn2608(m, f+6768, q5)
	a = m.M
	b = m.StepsLeft
	if Cr == 2 {
		rp = q0
		goto ia
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	q7 = 32 - q6
	Cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	q8 = q6
	dO = Cs
	q9 = q7
	ra = int32(1) << (uint(q7) % 32)
	goto h2
it:
	q5 = q4 << (uint(hX) % 32)
	goto iu
h3:
	dP = rb
	goto h4
h5:
	if dO != 0 {
		goto iv
	}
	re = 0
iw:
	rk = h1
	rl = h2
	h8 = dO + re<<2 + h0<<3
	goto h7
iv:
	re = ra
	goto iw
h8:
	Cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	rn = 1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = Cu - rn
	ro = dP | rn
	goto h9
ib:
	m.StepsLeft = b - 1
	Fn10874(m, h9, rs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	dS = aE
	ac = id
	dT = ie
	goto be
g:
	CY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	rP = aF + CY
	iu = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if iv&16 == 0 {
		ib = dS
		aE = iu
		ic = iv
		aF = rP
		goto as
	}
	iw = dS
	ad = iu
	dX = iv
	bP = rP
	rQ = ru
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX&1024 != 0 {
		goto iy
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dX&64 != 0 {
		goto iz
	}
	ix = C0
iA:
	if ix != 0 {
		goto iB
	}
	aH = 2
iC:
	if bP != 0 {
		goto iD
	}
	ba = 1
iE:
	t = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if uint32(t) <= 15 {
		goto iF
	}
	if uint32(t) <= uint32(t) {
		goto iG
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	rx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if rx == 0 {
		goto g
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dT&64 != 0 {
		goto iH
	}
	ry = CQ
iI:
	base.MemoryCopy(m, aF, ry, rx)
	goto g
iH:
	ry = ac + 8
	goto iI
bg:
	il = ac + 8
	goto bh
bi:
	aG = il
	goto bj
bk:
	a8 = aF
	goto bl
bm:
	if s == 0 {
		goto g
	}
	im = aG
	in = a8
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	*(*uint8)(unsafe.Add(a, uint32(in))) = uint8(CS)
	rz = im + 2
	if uint32(rz) < uint32(aG+s<<1) {
		im = rz
		in = in + 1
		goto iJ
	}
	goto g
bn:
	rA = int32(uint32(s) >> 5)
	if rA != 0 {
		goto iK
	}
iL:
	if s&16 != 0 {
		goto iM
	}
iN:
	rG = s & 15
	if rG == 0 {
		goto aU
	}
	io = s & 1073741808
	rH = s & 3
	rI = 0
	if 4 <= uint32(rG) {
		goto iO
	}
	ir = rI
iP:
	rL = 1
	is = aG + (s<<(uint(rL)%32)&2147483616 + ir<<(uint(rL)%32))
	it = a8 + (ir + io)
	rM = rH
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(CX)
	rN = 1
	rO = rM - rN
	if rO != 0 {
		is = is + 2
		it = it + rN
		rM = rO
		goto iQ
	}
aU:
	goto g
iK:
	dU = aG
	dV = a8
	rB = rA
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, dU, dV)
	a = m.M
	b = m.StepsLeft
	rC = 32
	m.StepsLeft = b - 1
	Fn321(m, dU+rC, dV+16)
	a = m.M
	b = m.StepsLeft
	rD = rB - 1
	if rD != 0 {
		dU = dU - -64
		dV = dV + rC
		rB = rD
		goto iR
	}
	goto iL
iM:
	rE = 4
	rF = int32(uint32(s)>>(uint(rE)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, aG+rF<<5, a8+rF<<(uint(rE)%32))
	a = m.M
	b = m.StepsLeft
	goto iN
iO:
	a9 = aG + io<<1
	ip = rI
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = ip + (a8 + io)
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(CT)
	rJ = 2
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+rJ))))
	*(*uint8)(unsafe.Add(a, uint32(dW+1))) = uint8(CU)
	rK = 4
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(a9+rK))))
	*(*uint8)(unsafe.Add(a, uint32(dW+rJ))) = uint8(CV)
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(a9+6))))
	*(*uint8)(unsafe.Add(a, uint32(dW+3))) = uint8(CW)
	iq = ip + rK
	if s&12 != iq {
		a9 = a9 + 8
		ip = iq
		goto iS
	}
	if rH == 0 {
		goto aU
	}
	ir = iq
	goto iP
iT:
	ib = bQ
	aE = i9
	ic = ja
	aF = iG
	ru = s4
	goto as
C:
	if iw != l0 {
		goto iU
	}
	sm = rQ
iV:
	DA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dR != 0 {
		goto iW
	}
	sn = 1168
iX:
	DB = DA&8192 | sn
	if dR != 0 {
		goto iY
	}
iZ:
	DD = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(DB))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	if bO == DD {
		goto d
	}
	DE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if DE != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	DF = 48
	DG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+48))))
	DH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(U)+48)), base.Ui32(bO)))
	DI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+48))))
	so = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if uint32(DI) < uint32(so) {
		goto d
	}
	sp = *(*int32)(unsafe.Add(a, uint32(U)))
	DJ = *(*int32)(unsafe.Add(a, uint32(sp)+968))
	if DJ != 0 {
		goto d
	}
	sq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+48))))
	sr = *(*int32)(unsafe.Add(a, uint32(U)+68))
	if sr == -1 {
		goto i0
	}
	iQ = sr
i1:
	if uint32(sq) < uint32(iQ) {
		goto d
	}
	V = sp + 832
	DK = 5
	DL = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(DL+172)))
	DM = *(*int32)(unsafe.Add(a, uint32(iR)+112))
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+968))
	if DN != 0 {
		goto d
	}
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	ss = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+2349)) = uint16(ss)
	st = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+2348)) = uint8(st)
	*(*uint8)(unsafe.Add(a, uint32(V)+2351)) = uint8(ss)
	*(*int64)(unsafe.Add(a, uint32(V)+2340)) = base.I64_extend_i32_u(sq) | base.I64_extend_i32_u(iQ)<<32
	if DO == st {
		goto i2
	}
	D5 = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+2316)) = uint8(D5)
	D6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+3196))))
	if D6 != 99 {
		goto d
	}
i3:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+3196)), uint32(DK))
	D7 = *(*int32)(unsafe.Add(a, uint32(V)))
	iW = *(*int32)(unsafe.Add(a, uint32(D7)+68))
	D8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(iW)+1260)), base.Ui32(int32(2))))
	D9 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iW)+1276)), uint32(D9))
	m.StepsLeft = b - 1
	Fn7353(m, iW)
	a = m.M
	b = m.StepsLeft
d:
	if dQ == 0 {
		bc = sm
		goto D
	}
	ea = k & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	sE = aI & 1016
	if base.B2i32(sE == 272)|base.B2i32(aI&4208 != 16) != 0 {
		goto ao
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if sF == 0 {
		goto i4
	}
	sG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(sF)+256))
	sH = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	if sH != 0 {
		goto i5
	}
i6:
	sL = 1
	sM = *(*int32)(unsafe.Add(a, uint32(eb)+84))
	if sM == 0 {
		ec = sL
		goto ap
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(eb)+80))
	iY = Ec
	sN = sM << 2
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(iY)))
	if uint32(sG-Ed) <= 1048575 {
		goto ao
	}
	sO = 4
	sP = sN - sO
	if sP != 0 {
		iY = iY + sO
		sN = sP
		goto i7
	}
	ec = sL
ap:
	if ec != 0 {
		bT = aI
		goto aq
	}
	if sE == 144 {
		goto i8
	}
	sQ = 4
i9:
	Ef = *(*int32)(unsafe.Add(a, uint32(k+sQ)))
	sR = Ef << (uint(int32(uint32(aI^-1)>>10)&1) % 32)
	if sR == 0 {
		bT = aI
		goto aq
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(ea)+32))
	Eh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Eg)+48)), base.Ui32(sR)))
	Ei = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = Ei
aq:
	Ej = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ek = bT&-38912 | 1072
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(Ek))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Ej
	sS = bT&32768 | 16384
	El = *(*int32)(unsafe.Add(a, uint32(ea)))
	if El != 0 {
		bc = sS
		goto D
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ed == 0 {
		bc = sS
		goto D
	}
	iZ = 49152
	Em = *(*int32)(unsafe.Add(a, uint32(ed)+240))
	if k == Em {
		bc = iZ
		goto D
	}
	ee = k & -4096
	sT = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	if sT == 25952916 {
		goto ja
	}
	s2 = sT
jb:
	s3 = s2 + int32(uint32(k)>>6)&60
	EL = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	*(*int32)(unsafe.Add(a, uint32(s3)+8)) = int32(int64(EL) | int64(int32(1)<<(uint(int32(uint32(k)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(ed)+240)) = k
	bc = iZ
D:
	EM = *(*int32)(unsafe.Add(a, uint32(l0)))
	EN = EM | bc
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(EN))
	bd = l0
	goto f
iy:
	rR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if rR == 0 {
		goto C
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dX&64 != 0 {
		goto jc
	}
	rS = CZ
jd:
	base.MemoryCopy(m, bP, rS, rR)
	goto C
jc:
	rS = ad + 8
	goto jd
iz:
	ix = ad + 8
	goto iA
iB:
	aH = ix
	goto iC
iD:
	ba = bP
	goto iE
iF:
	if t == 0 {
		goto C
	}
	iy = aH
	iz = ba
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(C1)
	rT = iy + 2
	if uint32(rT) < uint32(aH+t<<1) {
		iy = rT
		iz = iz + 1
		goto je
	}
	goto C
iG:
	rU = int32(uint32(t) >> 5)
	if rU != 0 {
		goto jf
	}
jg:
	if t&16 != 0 {
		goto jh
	}
ji:
	r0 = t & 15
	if r0 == 0 {
		goto aV
	}
	iA = t & 1073741808
	r1 = t & 3
	r2 = 0
	if 4 <= uint32(r0) {
		goto jj
	}
	iD = r2
jk:
	r5 = 1
	iE = aH + (t<<(uint(r5)%32)&2147483616 + iD<<(uint(r5)%32))
	iF = ba + (iD + iA)
	r6 = r1
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iF))) = uint8(C6)
	r7 = 1
	r8 = r6 - r7
	if r8 != 0 {
		iE = iE + 2
		iF = iF + r7
		r6 = r8
		goto jl
	}
aV:
	goto C
jf:
	dY = aH
	dZ = ba
	rV = rU
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, dY, dZ)
	a = m.M
	b = m.StepsLeft
	rW = 32
	m.StepsLeft = b - 1
	Fn321(m, dY+rW, dZ+16)
	a = m.M
	b = m.StepsLeft
	rX = rV - 1
	if rX != 0 {
		dY = dY - -64
		dZ = dZ + rW
		rV = rX
		goto jm
	}
	goto jg
jh:
	rY = 4
	rZ = int32(uint32(t)>>(uint(rY)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, aH+rZ<<5, ba+rZ<<(uint(rY)%32))
	a = m.M
	b = m.StepsLeft
	goto ji
jj:
	bb = aH + iA<<1
	iB = r2
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = iB + (ba + iA)
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(C2)
	r3 = 2
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+r3))))
	*(*uint8)(unsafe.Add(a, uint32(d0+1))) = uint8(C3)
	r4 = 4
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+r4))))
	*(*uint8)(unsafe.Add(a, uint32(d0+r3))) = uint8(C4)
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+6))))
	*(*uint8)(unsafe.Add(a, uint32(d0+3))) = uint8(C5)
	iC = iB + r4
	if t&12 != iC {
		bb = bb + 8
		iB = iC
		goto jn
	}
	if r1 == 0 {
		goto aV
	}
	iD = iC
	goto jk
jo:
	s4 = 16384
	i9 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ja&16 != 0 {
		iw = bQ
		ad = i9
		dX = ja
		bP = iG
		rQ = s4
		goto ix
	}
	goto iT
iU:
	C7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iG = bP + C7
	p = iw
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = iG - r9
	sa = *(*int32)(unsafe.Add(a, uint32(p)))
	C8 = sa&8192 | 1072
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(C8))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r9
	C9 = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if C9 != 0 {
		goto U
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if d1 == 0 {
		goto U
	}
	Da = *(*int32)(unsafe.Add(a, uint32(d1)+240))
	if p == Da {
		goto U
	}
	d2 = p & -4096
	sb = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	if sb == 25952916 {
		goto jq
	}
	sk = sb
jr:
	sl = sk + int32(uint32(p)>>6)&60
	Dz = *(*int32)(unsafe.Add(a, uint32(sl)+8))
	*(*int32)(unsafe.Add(a, uint32(sl)+8)) = int32(int64(Dz) | int64(int32(1)<<(uint(int32(uint32(p)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(d1)+240)) = p
U:
	if sa&32768 == 0 {
		goto jo
	}
	if bQ != l0 {
		p = bQ
		goto jp
	}
	sm = 16384
	goto iV
jq:
	iH = d1 + 232
	Db = *(*int32)(unsafe.Add(a, uint32(d2&-1048576)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(Db)))
	Dc = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	if Dc == 0 {
		goto js
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(iH)))
	Dd = *(*int32)(unsafe.Add(a, uint32(d3)+32))
	if uint32(Dd) <= 71 {
		goto jt
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto aW
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	iJ = (0-iI)&7 + iI
	iK = iJ + 72
	Df = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if base.B2i32(uint32(Df) < uint32(iK))|base.B2i32(uint32(iK) < uint32(iI)) != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = iK
	if iJ != 0 {
		bS = iJ
		goto ju
	}
aW:
	m.StepsLeft = b - 1
	Dg = Fn2611(m, d3, 72)
	a = m.M
	b = m.StepsLeft
	iL = Dg
jv:
	if iL == 0 {
		goto jw
	}
	bS = iL
ju:
	*(*int32)(unsafe.Add(a, uint32(bS))) = d2
	base.MemoryFill(m, bS+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = bS
	d5 = *(*int32)(unsafe.Add(a, uint32(iH)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 != 0 {
		goto jx
	}
jy:
	Di = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	if Di == 0 {
		goto V
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = Dj
aX:
	sc = 0
	if d7 != 0 {
		goto jz
	}
	sg = sc
jA:
	Dl = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if uint32(sg) < uint32(Dl) {
		goto V
	}
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[45]))))
	if Dm == 0 {
		goto jB
	}
jC:
	T = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[46])))
	si = *(*int32)(unsafe.Add(a, uint32(T)+144))
	Dp = *(*int32)(unsafe.Add(a, uint32(si)))
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+968))
	if Dq == 3 {
		goto V
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(T)+204))
	if Dr != 99 {
		goto V
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T)+208)) = Ds
	Dt = *(*int32)(unsafe.Add(a, uint32(T)+20))
	iN = Dt - 1
	sj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(sj) <= uint32(iN) {
		goto jD
	}
	Du = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Dv = *(*int32)(unsafe.Add(a, uint32(Du+iN<<2)))
	*(*int32)(unsafe.Add(a, uint32(T)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(T))) = Dv - -1048576
	Dw = *(*int32)(unsafe.Add(a, uint32(si)))
	iO = *(*int32)(unsafe.Add(a, uint32(Dw)+68))
	Dx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(iO)+1260)), base.Ui32(int32(1))))
	Dy = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(iO)+1276)), uint32(Dy))
	m.StepsLeft = b - 1
	Fn7353(m, iO)
	a = m.M
	b = m.StepsLeft
V:
	iP = bS
jE:
	if iP == 0 {
		goto U
	}
	sk = iP
	goto jr
js:
	iP = 0
	goto jE
jD:
	m.StepsLeft = b - 1
	Fn10874(m, iN, sj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jw:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jt:
	m.StepsLeft = b - 1
	De = Fn2612(m, d3, 72)
	a = m.M
	b = m.StepsLeft
	iL = De
	goto jv
jx:
	iM = *(*int32)(unsafe.Add(a, uint32(d5)))
	if iM != d6 {
		d7 = iM
		goto aX
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if Dh != d6+16 {
		d7 = iM
		goto aX
	}
	goto jy
jz:
	d8 = d7
	sd = sc
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	se = Dk + (sd - d8) - 16
	sf = *(*int32)(unsafe.Add(a, uint32(d8)))
	if sf != 0 {
		d8 = sf
		sd = se
		goto jF
	}
	sg = se
	goto jA
jB:
	sh = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[45]))) = uint8(sh)
	Dn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	Do = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Dn)+2284)), base.Ui32(sh)))
	goto jC
iW:
	sn = 5264
	goto iX
iY:
	DC = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+aC))) = uint8(DC)
	goto iZ
i0:
	iQ = so
	goto i1
i2:
	DP = *(*int32)(unsafe.Add(a, uint32(V)))
	iS = *(*int32)(unsafe.Add(a, uint32(DP)+68))
	if iS != iR {
		goto aY
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(iR)+112))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+968))
	if DR&-2 == 2 {
		goto aY
	}
	DS = *(*int32)(unsafe.Add(a, uint32(iS)+112))
	su = 1
	*(*uint8)(unsafe.Add(a, uint32(DS)+3668)) = uint8(su)
	d9 = *(*int32)(unsafe.Add(a, uint32(iS)+112))
	DT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d9)+4020)), base.Ui32(su)))
	sv = *(*int32)(unsafe.Add(a, uint32(d9)+944))
	if sv == 0 {
		goto aZ
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d9)+940))
	sw = sv << 2
	iU = sw - 4
	sx = 28
	if iU&sx != sx {
		goto jG
	}
	sC = iT
jH:
	if uint32(iU) < 28 {
		goto aZ
	}
	z = sC
jI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DV = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(DV)+2316)) = uint8(ae)
	DW = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*uint8)(unsafe.Add(a, uint32(DW)+2316)) = uint8(ae)
	DX = *(*int32)(unsafe.Add(a, uint32(z+8)))
	*(*uint8)(unsafe.Add(a, uint32(DX)+2316)) = uint8(ae)
	DY = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*uint8)(unsafe.Add(a, uint32(DY)+2316)) = uint8(ae)
	DZ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*uint8)(unsafe.Add(a, uint32(DZ)+2316)) = uint8(ae)
	D0 = *(*int32)(unsafe.Add(a, uint32(z+20)))
	*(*uint8)(unsafe.Add(a, uint32(D0)+2316)) = uint8(ae)
	D1 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	*(*uint8)(unsafe.Add(a, uint32(D1)+2316)) = uint8(ae)
	D2 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*uint8)(unsafe.Add(a, uint32(D2)+2316)) = uint8(ae)
	sD = z + 32
	if sD != iT+sw {
		z = sD
		goto jI
	}
aZ:
	D3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d9)+4020)), base.Ui32(int32(1))))
	D4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+3196))))
	if D4 == 99 {
		goto i3
	}
	goto d
aY:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
jG:
	iV = iT
	sy = 0 - (int32(uint32(iU)>>2)+1)&7
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DU = *(*int32)(unsafe.Add(a, uint32(iV)))
	sz = 1
	*(*uint8)(unsafe.Add(a, uint32(DU)+2316)) = uint8(sz)
	sA = iV + 4
	sB = sy + sz
	if sB != 0 {
		iV = sA
		sy = sB
		goto jJ
	}
	sC = sA
	goto jH
ao:
	if aI&4096 == 0 {
		bT = aI
		goto aq
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = base.B2i32(Ee != 0)
	goto ap
i4:
	ec = 0
	goto ap
i5:
	Ea = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	iX = Ea
	sI = sH << 2
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(iX)))
	if uint32(sG-Eb) <= 1048575 {
		goto ao
	}
	sJ = 4
	sK = sI - sJ
	if sK != 0 {
		iX = iX + sJ
		sI = sK
		goto jK
	}
	goto i6
i8:
	sQ = 12
	goto i9
ja:
	i0 = ed + 232
	En = *(*int32)(unsafe.Add(a, uint32(ee&-1048576)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(En)))
	Eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[36])))
	if Eo == 0 {
		goto jL
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i0)))
	Ep = *(*int32)(unsafe.Add(a, uint32(ef)+32))
	if uint32(Ep) <= 71 {
		goto jM
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto a0
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	i2 = (0-i1)&7 + i1
	i3 = i2 + 72
	Er = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if base.B2i32(uint32(Er) < uint32(i3))|base.B2i32(uint32(i3) < uint32(i1)) != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = i3
	if i2 != 0 {
		bV = i2
		goto jN
	}
a0:
	m.StepsLeft = b - 1
	Es = Fn2611(m, ef, 72)
	a = m.M
	b = m.StepsLeft
	i4 = Es
jO:
	if i4 == 0 {
		goto jP
	}
	bV = i4
jN:
	*(*int32)(unsafe.Add(a, uint32(bV))) = ee
	base.MemoryFill(m, bV+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(ee)+16)) = bV
	eh = *(*int32)(unsafe.Add(a, uint32(i0)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if ei != 0 {
		goto jQ
	}
jR:
	Eu = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if Eu == 0 {
		goto W
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = Ev
a1:
	sU = 0
	if ej != 0 {
		goto jS
	}
	sY = sU
jT:
	Ex = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	if uint32(sY) < uint32(Ex) {
		goto W
	}
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[45]))))
	if Ey == 0 {
		goto jU
	}
jV:
	W = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46])))
	s0 = *(*int32)(unsafe.Add(a, uint32(W)+144))
	EB = *(*int32)(unsafe.Add(a, uint32(s0)))
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+968))
	if EC == 3 {
		goto W
	}
	ED = *(*int32)(unsafe.Add(a, uint32(W)+204))
	if ED != 99 {
		goto W
	}
	EE = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W)+208)) = EE
	EF = *(*int32)(unsafe.Add(a, uint32(W)+20))
	i6 = EF - 1
	s1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if uint32(s1) <= uint32(i6) {
		goto jW
	}
	EG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	EH = *(*int32)(unsafe.Add(a, uint32(EG+i6<<2)))
	*(*int32)(unsafe.Add(a, uint32(W)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(W))) = EH - -1048576
	EI = *(*int32)(unsafe.Add(a, uint32(s0)))
	i7 = *(*int32)(unsafe.Add(a, uint32(EI)+68))
	EJ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(i7)+1260)), base.Ui32(int32(1))))
	EK = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i7)+1276)), uint32(EK))
	m.StepsLeft = b - 1
	Fn7353(m, i7)
	a = m.M
	b = m.StepsLeft
W:
	i8 = bV
jX:
	if i8 == 0 {
		bc = iZ
		goto D
	}
	s2 = i8
	goto jb
jL:
	i8 = 0
	goto jX
jW:
	m.StepsLeft = b - 1
	Fn10874(m, i6, s1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jP:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	m.StepsLeft = b - 1
	Eq = Fn2612(m, ef, 72)
	a = m.M
	b = m.StepsLeft
	i4 = Eq
	goto jO
jQ:
	i5 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if i5 != ei {
		ej = i5
		goto a1
	}
	Et = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if Et != ei+16 {
		ej = i5
		goto a1
	}
	goto jR
jS:
	ek = ej
	sV = sU
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	sW = Ew + (sV - ek) - 16
	sX = *(*int32)(unsafe.Add(a, uint32(ek)))
	if sX != 0 {
		ek = sX
		sV = sW
		goto jY
	}
	sY = sW
	goto jT
jU:
	sZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[45]))) = uint8(sZ)
	Ez = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47])))
	EA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Ez)+2284)), base.Ui32(sZ)))
	goto jV
bs:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto bt
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var hE, b, d, e, au, av, aw, ax, hF, L, ay, az, hG, aA, aB, aC int32
	var hH, aD, aE, aF, aG, aH, hI, aI, aJ, aK, hJ, aL, aM, hK, aN, aO int32
	var aP, hL, aQ, aR, aS, hM, aT, aU, aV, hN, aW, aX, aY, aZ, hO, a0 int32
	var a1, a2, hP, a3, a4, a5, a6, hQ, a7, a8, a9, hR, ba, bb, hS, bc int32
	var bd, be, hT, bf, bg, bh, hU, bi, bj, bk, hV, bl, bm, hW, bn, bo int32
	var bp, hX, bq, br, bs, hY, bt, bu, bv, hZ, bw, bx, h0, by, bz, bA int32
	var h1, bB, bC, bD, h2, bE, bF, bG, h3, bH, bI, h4, bJ, bK, bL, h5 int32
	var bM, bN, bO, h6, bP, bQ, bR, h7, bS, bT, h8, bU, bV, bW, h9, bX int32
	var bY, bZ, b0, ia, b1, b2, b3, ib, b4, b5, ic, b6, b7, b8, id, b9 int32
	var ca, cb, ie, cc, cd, ce, ig, cf, cg, ih, ch, ci, cj, ii, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, ij, cH, cI, cJ, ik, cK, cL, il, cM, cN, cO int32
	var im, cP, in, g, cQ, io, cR, cS, ip, cT, cU, cV, i, iq, cW, ir int32
	var cX, is, cY, cZ, it, c0, c1, c2, iu, c3, iv, c4, iw, c5, c6, ix int32
	var c7, c8, c9, iy, da, iz, db, iA, dc, dd, iB, de, df, dg, iC, dh int32
	var iD, di, iE, dj, dk, iF, dl, dm, dn, iG, do, iH, dp, iI, dq, dr int32
	var iJ, ds, dt, du, iK, dv, iL, dw, iM, dx, dy, iN, dz, dA, dB, iO int32
	var dC, iP, dD, iQ, dE, dF, iR, dG, dH, dI, iS, dJ, iT, dK, iU, dL int32
	var dM, iV, dN, dO, dP, iW, dQ, iX, dR, iY, dS, dT, iZ, dU, dV, dW int32
	var i0, dX, dY, i1, dZ, d0, d1, u, d2, i2, d3, d4, d5, i3, i4, d6 int32
	var i5, d7, i6, d8, i7, i8, d9, i9, ea, ja, eb, ec, jb, jc, N, O int32
	var v, ed, ee, f, ef, eg, j, jd, eh, ei, je, ej, jf, jg, ek, jh int32
	var el, P, em, en, ji, jj, eo, ep, eq, er, jk, jl, y, es, Q, o int32
	var R, S, et, jm, eu, T, z, ev, jn, A, ew, jo, ex, ey, ez, eA int32
	var eB, w, eC, B, eD, U, eE, s, l, C, q, D, V, jp, eF, jq int32
	var eG, W, eH, E, eI, eJ, eK, jr, eL, eM, X, Y, Z, eN, eO, eP int32
	var aa, eQ, ab, eR, eS, eT, js, eU, jt, eV, ju, ac, p, jv, eW, eX int32
	var eY, eZ, e0, e1, jw, e2, ad, jx, e3, ae, jy, e4, e5, af, F, ag int32
	var e6, e7, jz, e8, ah, G, e9, H, fa, jA, fb, fc, fd, fe, ff, x int32
	var fg, I, fh, ai, fi, t, n, J, r, K, jB, fj, jC, fk, aj, jD int32
	var ak, fl, fm, jE, fn, fo, al, am, an, fp, fq, fr, ao, fs, ap, jF int32
	var jG, ft, fu, jH, aq, jI, fv, ar, jJ, fw, fx, jK, fy, jL, fz, jM int32
	var jN, k, h, fA, jO, as, at, jP, jQ, jR, jS, fB, jT, fC, jU, fD int32
	var jV, jW, fE, jX, fF, jY, fG, jZ, j0, fH, j1, fI, j2, fJ, j3, j4 int32
	var fK, j5, fL, j6, fM, j7, j8, fN, j9, fO, ka, fP, kb, kc, fQ, kd int32
	var fR, ke, fS, kf, kg, fT, kh, fU, ki, fV, kj, kk, fW, kl, fX, km int32
	var fY, kn, ko, fZ, kp, f0, kq, f1, kr, ks, f2, kt, f3, ku, f4, kv int32
	var kw, f5, kx, f6, ky, f7, kz, kA, f8, kB, f9, kC, ga, kD, kE, gb int32
	var kF, gc, kG, gd, kH, kI, ge, kJ, gf, kK, gg, kL, kM, gh, kN, gi int32
	var kO, gj, kP, kQ, gk, kR, gl, kS, gm, kT, kU, gn, kV, gp, kW, gq int32
	var kX, kY, gr, kZ, gs, k0, gt, k1, k2, gu, k3, gv, k4, gw, k5, k6 int32
	var gx, k7, gy, k8, gz, k9, la, gA, lb, gB, lc, gC, ld, le, gD, lf int32
	var gE, lg, gF, lh, li, gG, lj, gH, lk, gI, ll, lm, gJ, ln, gK, lo int32
	var gL, lp, lq, gM, lr, gN, ls, gO, lt, lu, gP, lv, gQ, lw, gR, lx int32
	var ly, gS, lz, gT, lA, gU, lB, lC, gV, lD, gW, lE, gX, lF, lG, gY int32
	var lH, gZ, lI, g0, lJ, lK, g1, lL, g2, lM, g3, lN, lO, g4, lP, g5 int32
	var lQ, g6, lR, lS, g7, lT, g8, lU, g9, lV, lW, ha, lX, hb, lY, hc int32
	var lZ, l5, hd, l6, he, l7, hf, l8, l9, hg, ma, hh, mb, hi, mc, md int32
	var hj, me, hk, mf, hl, mg, mh, hm, mi, hn, mj, ho, mk, ml, hp, mm int32
	var hq, mn, hr, mo, mp, hs, mq, ht, mr, hu, ms, mt, hv, mu, hw, mv int32
	var hx, mw, mx, hy, my, hz, mz, hA, mA, mB, hB, mC, hC, mD, hD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hH, hI, hL, hM, hP, hQ, hT, hU, hX, hY, h1, h2, h5, h6, h9, ia
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = id, ie, ii, ij, im, in, iq, ir, iu, iv, iy, iz, iC, iD, iG, iH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iK, iL, iO, iP, iS, iT, iW, iX, i0, i1, jf, jh, ji, jj, jk, jl
	_, _, _, _, _, _, _, _, _ = jn, jt, jw, jG, jH, jL, jM, jN, jQ
	hE = m.G0
	b = hE - 2832
	m.G0 = b
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2772)) = uint16(d)
	e = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+2768)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2704)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2644)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2640)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2580)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2576)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2448)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2388)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2324)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2260)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2196)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2132)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2068)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+2004)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1940)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1936)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1876)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1812)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1808)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1748)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1684)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1680)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1620)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1556)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1492)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1428)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1364)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1300)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1236)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1108)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1044)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+980)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+916)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+852)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+788)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+724)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+660)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+596)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+532)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+404)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	au = b + 208
	if l3 != 0 {
		goto ah
	}
	av = 68
ai:
	aw = b + 144 + av
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if ax&1 != 0 {
		goto aj
	}
	if ax&16 != 0 {
		goto ak
	}
al:
	L = b + 144
	if l3 != 0 {
		goto am
	}
	ay = au
an:
	if l3 != 0 {
		goto ao
	}
	az = 72
ap:
	hG = *(*int32)(unsafe.Add(a, uint32(az+L)))
	if l3 != 0 {
		goto aq
	}
	aA = b + 212
ar:
	aB = int32(*(*int16)(unsafe.Add(a, uint32(aA))))
	if aB < 0 {
		goto as
	}
	aC = aB >> 5
at:
	m.StepsLeft = c - 1
	hH = Fn8759(m, ay, 0, aC, 25888122, 0, 1)
	a = m.M
	c = m.StepsLeft
ak:
	aD = b + 336
	aE = b + 272
	aF = b + 144
	if l3 != 0 {
		goto au
	}
	aG = aF
av:
	aH = 196
	m.StepsLeft = c - 1
	hI = Fn8750(m, aG, l2+aH, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto aw
	}
	aI = aH
ax:
	aJ = aI + aF
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if aK&1 != 0 {
		goto ay
	}
	if aK&16 != 0 {
		goto az
	}
aA:
	if l3 != 0 {
		goto aB
	}
	aL = aD
aC:
	if l3 != 0 {
		goto aD
	}
	aM = 200
aE:
	hK = *(*int32)(unsafe.Add(a, uint32(b+144+aM)))
	if l3 != 0 {
		goto aF
	}
	aN = b + 340
aG:
	aO = int32(*(*int16)(unsafe.Add(a, uint32(aN))))
	if aO < 0 {
		goto aH
	}
	aP = aO >> 5
aI:
	m.StepsLeft = c - 1
	hL = Fn8759(m, aL, 0, aP, 25888126, 0, 1)
	a = m.M
	c = m.StepsLeft
az:
	aQ = b + 464
	aR = b + 400
	if l3 != 0 {
		goto aJ
	}
	aS = aE
aK:
	m.StepsLeft = c - 1
	hM = Fn8750(m, aS, l2+772, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto aL
	}
	aT = 324
aM:
	aU = b + 144 + aT
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if aV&1 != 0 {
		goto aN
	}
	aW = l2 + 4
	if aV&16 != 0 {
		a3 = aW
		goto aO
	}
	aX = aW
aP:
	if l3 != 0 {
		goto aQ
	}
	aY = aQ
aR:
	if l3 != 0 {
		goto aS
	}
	aZ = 328
aT:
	hO = *(*int32)(unsafe.Add(a, uint32(b+144+aZ)))
	if l3 != 0 {
		goto aU
	}
	a0 = b + 468
aV:
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	if a1 < 0 {
		goto aW
	}
	a2 = a1 >> 5
aX:
	m.StepsLeft = c - 1
	hP = Fn8759(m, aY, 0, a2, 25888130, 0, 1)
	a = m.M
	c = m.StepsLeft
	a3 = aX
aO:
	a4 = b + 592
	a5 = b + 528
	if l3 != 0 {
		goto aY
	}
	a6 = aR
aZ:
	m.StepsLeft = c - 1
	hQ = Fn8750(m, a6, a3, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto a0
	}
	a7 = 452
a1:
	a8 = b + 144 + a7
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if a9&1 != 0 {
		goto a2
	}
	if a9&16 != 0 {
		goto a3
	}
a4:
	if l3 != 0 {
		goto a5
	}
	ba = a4
a6:
	if l3 != 0 {
		goto a7
	}
	bb = 456
a8:
	hS = *(*int32)(unsafe.Add(a, uint32(b+144+bb)))
	if l3 != 0 {
		goto a9
	}
	bc = b + 596
ba:
	bd = int32(*(*int16)(unsafe.Add(a, uint32(bc))))
	if bd < 0 {
		goto bb
	}
	be = bd >> 5
bc:
	m.StepsLeft = c - 1
	hT = Fn8759(m, ba, 0, be, 25888134, 0, 1)
	a = m.M
	c = m.StepsLeft
a3:
	bf = b + 720
	bg = b + 656
	if l3 != 0 {
		goto bd
	}
	bh = a5
be:
	m.StepsLeft = c - 1
	hU = Fn8750(m, bh, l2+68, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto bf
	}
	bi = 580
bg:
	bj = b + 144 + bi
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if bk&1 != 0 {
		goto bh
	}
	if bk&16 != 0 {
		goto bi
	}
bj:
	if l3 != 0 {
		goto bk
	}
	bl = bf
bl:
	if l3 != 0 {
		goto bm
	}
	bm = 584
bn:
	hW = *(*int32)(unsafe.Add(a, uint32(b+144+bm)))
	if l3 != 0 {
		goto bo
	}
	bn = b + 724
bp:
	bo = int32(*(*int16)(unsafe.Add(a, uint32(bn))))
	if bo < 0 {
		goto bq
	}
	bp = bo >> 5
br:
	m.StepsLeft = c - 1
	hX = Fn8759(m, bl, 0, bp, 25888138, 0, 1)
	a = m.M
	c = m.StepsLeft
bi:
	bq = b + 848
	br = b + 784
	if l3 != 0 {
		goto bs
	}
	bs = bg
bt:
	m.StepsLeft = c - 1
	hY = Fn8750(m, bs, l2+388, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto bu
	}
	bt = 708
bv:
	bu = b + 144 + bt
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if bv&1 != 0 {
		goto bw
	}
	if bv&16 != 0 {
		goto bx
	}
by:
	if l3 != 0 {
		goto bz
	}
	bw = bq
bA:
	if l3 != 0 {
		goto bB
	}
	bx = 712
bC:
	h0 = *(*int32)(unsafe.Add(a, uint32(b+144+bx)))
	if l3 != 0 {
		goto bD
	}
	by = b + 852
bE:
	bz = int32(*(*int16)(unsafe.Add(a, uint32(by))))
	if bz < 0 {
		goto bF
	}
	bA = bz >> 5
bG:
	m.StepsLeft = c - 1
	h1 = Fn8759(m, bw, 0, bA, 25888142, 0, 1)
	a = m.M
	c = m.StepsLeft
bx:
	bB = b + 976
	bC = b + 912
	if l3 != 0 {
		goto bH
	}
	bD = br
bI:
	m.StepsLeft = c - 1
	h2 = Fn8750(m, bD, l2+452, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto bJ
	}
	bE = 836
bK:
	bF = b + 144 + bE
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if bG&1 != 0 {
		goto bL
	}
	if bG&16 != 0 {
		goto bM
	}
bN:
	if l3 != 0 {
		goto bO
	}
	bH = bB
bP:
	if l3 != 0 {
		goto bQ
	}
	bI = 840
bR:
	h4 = *(*int32)(unsafe.Add(a, uint32(b+144+bI)))
	if l3 != 0 {
		goto bS
	}
	bJ = b + 980
bT:
	bK = int32(*(*int16)(unsafe.Add(a, uint32(bJ))))
	if bK < 0 {
		goto bU
	}
	bL = bK >> 5
bV:
	m.StepsLeft = c - 1
	h5 = Fn8759(m, bH, 0, bL, 25888146, 0, 1)
	a = m.M
	c = m.StepsLeft
bM:
	bM = b + 1104
	bN = b + 1040
	if l3 != 0 {
		goto bW
	}
	bO = bC
bX:
	m.StepsLeft = c - 1
	h6 = Fn8750(m, bO, l2+132, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto bY
	}
	bP = 964
bZ:
	bQ = b + 144 + bP
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if bR&1 != 0 {
		goto b0
	}
	if bR&16 != 0 {
		goto b1
	}
b2:
	if l3 != 0 {
		goto b3
	}
	bS = bM
b4:
	if l3 != 0 {
		goto b5
	}
	bT = 968
b6:
	h8 = *(*int32)(unsafe.Add(a, uint32(b+144+bT)))
	if l3 != 0 {
		goto b7
	}
	bU = b + 1108
b8:
	bV = int32(*(*int16)(unsafe.Add(a, uint32(bU))))
	if bV < 0 {
		goto b9
	}
	bW = bV >> 5
ca:
	m.StepsLeft = c - 1
	h9 = Fn8759(m, bS, 0, bW, 25888150, 0, 1)
	a = m.M
	c = m.StepsLeft
b1:
	bX = b + 1232
	bY = b + 1168
	if l3 != 0 {
		goto cb
	}
	bZ = bN
cc:
	b0 = 1028
	m.StepsLeft = c - 1
	ia = Fn8750(m, bZ, l2+b0, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto cd
	}
	b1 = 1092
ce:
	b2 = b + 144 + b1
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if b3&1 != 0 {
		goto cf
	}
	if b3&16 != 0 {
		goto cg
	}
ch:
	if l3 != 0 {
		goto ci
	}
	b4 = bX
cj:
	if l3 != 0 {
		goto ck
	}
	b5 = 1096
cl:
	ic = *(*int32)(unsafe.Add(a, uint32(b+144+b5)))
	if l3 != 0 {
		goto cm
	}
	b6 = b + 1236
cn:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b6))))
	if b7 < 0 {
		goto co
	}
	b8 = b7 >> 5
cp:
	m.StepsLeft = c - 1
	id = Fn8759(m, b4, 0, b8, 25888154, 0, 1)
	a = m.M
	c = m.StepsLeft
cg:
	b9 = b + 1360
	ca = b + 1296
	if l3 != 0 {
		goto cq
	}
	cb = bY
cr:
	m.StepsLeft = c - 1
	ie = Fn8750(m, cb, l2+708, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto cs
	}
	cc = 1220
ct:
	cd = b + 144 + cc
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if ce&1 != 0 {
		goto cu
	}
	if ce&16 != 0 {
		goto cv
	}
cw:
	if l3 != 0 {
		goto cx
	}
	cf = b9
cy:
	if l3 != 0 {
		goto cz
	}
	cg = 1224
cA:
	ih = *(*int32)(unsafe.Add(a, uint32(b+144+cg)))
	if l3 != 0 {
		goto cB
	}
	ch = b + 1364
cC:
	ci = int32(*(*int16)(unsafe.Add(a, uint32(ch))))
	if ci < 0 {
		goto cD
	}
	cj = ci >> 5
cE:
	m.StepsLeft = c - 1
	ii = Fn8759(m, cf, 0, cj, 25888158, 0, 1)
	a = m.M
	c = m.StepsLeft
cv:
	ck = b + 1488
	cl = b + 1424
	cm = b + 2768
	cn = b + 2704
	co = b + 2640
	cp = b + 2576
	cq = b + 2512
	cr = b + 2448
	cs = b + 2384
	ct = b + 2320
	cu = b + 2256
	cv = b + 2192
	cw = b + 2128
	cx = b + 2064
	cy = b + 2000
	cz = b + 1936
	cA = b + 1872
	cB = b + 1808
	cC = b + 1744
	cD = b + 1680
	cE = b + 1616
	cF = b + 1552
	if l3 != 0 {
		goto cF
	}
	cG = ca
cG:
	m.StepsLeft = c - 1
	ij = Fn8750(m, cG, l2+836, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto cH
	}
	cH = 1348
cI:
	cI = b + 144 + cH
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if cJ&1 != 0 {
		goto cJ
	}
	if cJ&16 != 0 {
		goto cK
	}
cL:
	if l3 != 0 {
		goto cM
	}
	cK = ck
cN:
	if l3 != 0 {
		goto cO
	}
	cL = 1352
cP:
	il = *(*int32)(unsafe.Add(a, uint32(b+144+cL)))
	if l3 != 0 {
		goto cQ
	}
	cM = b + 1492
cR:
	cN = int32(*(*int16)(unsafe.Add(a, uint32(cM))))
	if cN < 0 {
		goto cS
	}
	cO = cN >> 5
cT:
	m.StepsLeft = c - 1
	im = Fn8759(m, cK, 0, cO, 25888162, 0, 1)
	a = m.M
	c = m.StepsLeft
cK:
	if l3 != 0 {
		goto cU
	}
	cP = cl
cV:
	m.StepsLeft = c - 1
	in = Fn8750(m, cP, l2+324, 0)
	a = m.M
	c = m.StepsLeft
	g = b + 144
	if l3 != 0 {
		goto cW
	}
	cQ = 1480
cX:
	io = *(*int32)(unsafe.Add(a, uint32(g+cQ)))
	if l3 != 0 {
		goto cY
	}
	cR = b + 1620
cZ:
	cS = int32(*(*int16)(unsafe.Add(a, uint32(cR))))
	ip = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ip)
	if l3 != 0 {
		goto c0
	}
	cT = cE
c1:
	cU = 0
	if cS < cU {
		goto c2
	}
	cV = cS >> 5
c3:
	i = b + 80
	m.StepsLeft = c - 1
	iq = Fn8759(m, cT, cU, cV, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto c4
	}
	cW = cF
c5:
	m.StepsLeft = c - 1
	ir = Fn8750(m, cW, l2+260, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto c6
	}
	cX = 1608
c7:
	is = *(*int32)(unsafe.Add(a, uint32(cX+g)))
	if l3 != 0 {
		goto c8
	}
	cY = b + 1748
c9:
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(cY))))
	it = 49
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(it)
	if l3 != 0 {
		goto da
	}
	c0 = cC
db:
	c1 = 0
	if cZ < c1 {
		goto dc
	}
	c2 = cZ >> 5
dd:
	m.StepsLeft = c - 1
	iu = Fn8759(m, c0, c1, c2, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto de
	}
	c3 = cD
df:
	m.StepsLeft = c - 1
	iv = Fn8750(m, c3, l2+1156, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dg
	}
	c4 = 1736
dh:
	iw = *(*int32)(unsafe.Add(a, uint32(c4+g)))
	if l3 != 0 {
		goto di
	}
	c5 = b + 1876
dj:
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c5))))
	ix = 50
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ix)
	if l3 != 0 {
		goto dk
	}
	c7 = cA
dl:
	c8 = 0
	if c6 < c8 {
		goto dm
	}
	c9 = c6 >> 5
dn:
	m.StepsLeft = c - 1
	iy = Fn8759(m, c7, c8, c9, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto do
	}
	da = cB
dp:
	m.StepsLeft = c - 1
	iz = Fn8750(m, da, l2+1220, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dq
	}
	db = 1864
dr:
	iA = *(*int32)(unsafe.Add(a, uint32(db+g)))
	if l3 != 0 {
		goto ds
	}
	dc = b + 2004
dt:
	dd = int32(*(*int16)(unsafe.Add(a, uint32(dc))))
	iB = 51
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iB)
	if l3 != 0 {
		goto du
	}
	de = cy
dv:
	df = 0
	if dd < df {
		goto dw
	}
	dg = dd >> 5
dx:
	m.StepsLeft = c - 1
	iC = Fn8759(m, de, df, dg, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dy
	}
	dh = cz
dz:
	m.StepsLeft = c - 1
	iD = Fn8750(m, dh, l2+1284, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dA
	}
	di = 1992
dB:
	iE = *(*int32)(unsafe.Add(a, uint32(di+g)))
	if l3 != 0 {
		goto dC
	}
	dj = b + 2132
dD:
	dk = int32(*(*int16)(unsafe.Add(a, uint32(dj))))
	iF = 52
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iF)
	if l3 != 0 {
		goto dE
	}
	dl = cw
dF:
	dm = 0
	if dk < dm {
		goto dG
	}
	dn = dk >> 5
dH:
	m.StepsLeft = c - 1
	iG = Fn8759(m, dl, dm, dn, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dI
	}
	do = cx
dJ:
	m.StepsLeft = c - 1
	iH = Fn8750(m, do, l2+1348, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dK
	}
	dp = 2120
dL:
	iI = *(*int32)(unsafe.Add(a, uint32(dp+g)))
	if l3 != 0 {
		goto dM
	}
	dq = b + 2260
dN:
	dr = int32(*(*int16)(unsafe.Add(a, uint32(dq))))
	iJ = 53
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iJ)
	if l3 != 0 {
		goto dO
	}
	ds = cu
dP:
	dt = 0
	if dr < dt {
		goto dQ
	}
	du = dr >> 5
dR:
	m.StepsLeft = c - 1
	iK = Fn8759(m, ds, dt, du, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dS
	}
	dv = cv
dT:
	m.StepsLeft = c - 1
	iL = Fn8750(m, dv, l2+1412, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto dU
	}
	dw = 2248
dV:
	iM = *(*int32)(unsafe.Add(a, uint32(dw+g)))
	if l3 != 0 {
		goto dW
	}
	dx = b + 2388
dX:
	dy = int32(*(*int16)(unsafe.Add(a, uint32(dx))))
	iN = 54
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iN)
	if l3 != 0 {
		goto dY
	}
	dz = cs
dZ:
	dA = 0
	if dy < dA {
		goto d0
	}
	dB = dy >> 5
d1:
	m.StepsLeft = c - 1
	iO = Fn8759(m, dz, dA, dB, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto d2
	}
	dC = ct
d3:
	m.StepsLeft = c - 1
	iP = Fn8750(m, dC, l2+1476, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto d4
	}
	dD = 2376
d5:
	iQ = *(*int32)(unsafe.Add(a, uint32(dD+g)))
	if l3 != 0 {
		goto d6
	}
	dE = b + 2516
d7:
	dF = int32(*(*int16)(unsafe.Add(a, uint32(dE))))
	iR = 55
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iR)
	if l3 != 0 {
		goto d8
	}
	dG = cq
d9:
	dH = 0
	if dF < dH {
		goto ea
	}
	dI = dF >> 5
eb:
	m.StepsLeft = c - 1
	iS = Fn8759(m, dG, dH, dI, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto ec
	}
	dJ = cr
ed:
	m.StepsLeft = c - 1
	iT = Fn8750(m, dJ, l2+1540, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto ee
	}
	dK = 2504
ef:
	iU = *(*int32)(unsafe.Add(a, uint32(dK+g)))
	if l3 != 0 {
		goto eg
	}
	dL = b + 2644
eh:
	dM = int32(*(*int16)(unsafe.Add(a, uint32(dL))))
	iV = 56
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iV)
	if l3 != 0 {
		goto ei
	}
	dN = co
ej:
	dO = 0
	if dM < dO {
		goto ek
	}
	dP = dM >> 5
el:
	m.StepsLeft = c - 1
	iW = Fn8759(m, dN, dO, dP, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto em
	}
	dQ = cp
en:
	m.StepsLeft = c - 1
	iX = Fn8750(m, dQ, l2+1604, 0)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto eo
	}
	dR = 2632
ep:
	iY = *(*int32)(unsafe.Add(a, uint32(dR+g)))
	if l3 != 0 {
		goto eq
	}
	dS = b + 2772
er:
	dT = int32(*(*int16)(unsafe.Add(a, uint32(dS))))
	iZ = 57
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(iZ)
	if l3 != 0 {
		goto es
	}
	dU = cm
et:
	dV = 0
	if dT < dV {
		goto eu
	}
	dW = dT >> 5
ev:
	m.StepsLeft = c - 1
	i0 = Fn8759(m, dU, dV, dW, i, 0, 1)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto ew
	}
	dX = cn
ex:
	dY = 0
	m.StepsLeft = c - 1
	i1 = Fn8750(m, dX, l2+1668, dY)
	a = m.M
	c = m.StepsLeft
	if l3 != 0 {
		goto ey
	}
	dZ = dY
ez:
	if l3 != 0 {
		goto eA
	}
	d0 = 4
eB:
	if l3 != 0 {
		goto eC
	}
	d1 = 8
eD:
	u = 0
eE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2555938
	d2 = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 538509346
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d2
	i2 = *(*int32)(unsafe.Add(a, uint32(u+(d1+g))))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(u+(d0+g)))))
	if d3 < 0 {
		goto eF
	}
	d4 = d3 >> 5
eG:
	d5 = 1
	m.StepsLeft = c - 1
	Fn8777(m, dZ+g+u, d4, b+80, d5, b+16, d5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if i3&4 == 0 {
		goto d
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d6 = i4 - 4
	i5 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = i5 - 1
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	if d7 != 0 {
		goto d
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d8 = i6 - 4
	if d8 == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, d8)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if i7&4 == 0 {
		goto e
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d9 = i8 - 4
	i9 = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = i9 - 1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	if ea != 0 {
		goto e
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eb = ja - 4
	if eb == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, eb)
	a = m.M
	c = m.StepsLeft
e:
	ec = u + 128
	if ec != 2688 {
		u = ec
		goto eE
	}
	jb = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(jb)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if N < 0 {
		goto eH
	}
	O = N >> 5
eI:
	if O <= 0 {
		goto f
	}
	v = l1 + 6
	ed = b + 86
	ee = 0
	f = ee
	ef = N
	eg = O
	j = ee
eJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eg) <= uint32(f) {
		y = 65535
		goto Y
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ef&2 != 0 {
		goto eK
	}
	eh = jd
eL:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+eh))))
	if ei != 39 {
		y = ei
		goto Y
	}
	switch j {
	case 0:
		goto eM
	case 1:
		goto eN
	case 2:
		k = f
		h = 3
		goto a
	case 3:
		goto eO
	case 4:
		goto eP
	default:
	}
	eo = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(eo)
	ep = b + 80
	eq = 0
	er = 1
	m.StepsLeft = c - 1
	jk = Fn8749(m, l0, ep, eq, er)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(eo)
	m.StepsLeft = c - 1
	jl = Fn8749(m, l0, ep, eq, er)
	a = m.M
	c = m.StepsLeft
	k = f
	h = 4
a:
	fA = k + 1
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if as < 0 {
		goto eQ
	}
	at = as >> 5
eR:
	if fA < at {
		f = fA
		ef = as
		eg = at
		j = h
		goto eJ
	}
	if uint32(h-3) < 2 {
		goto eS
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65799
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2768)) = 25837860
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2772)))
	if jR&4 == 0 {
		goto g
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+2784))
	fB = jS - 4
	jT = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = jT - 1
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC
	if fC != 0 {
		goto g
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+2784))
	fD = jU - 4
	if fD == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, fD)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2704)) = 25837860
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2708)))
	if jV&4 == 0 {
		goto h
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+2720))
	fE = jW - 4
	jX = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = jX - 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	if fF != 0 {
		goto h
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+2720))
	fG = jY - 4
	if fG == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, fG)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2640)) = 25837860
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2644)))
	if jZ&4 == 0 {
		goto i
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+2656))
	fH = j0 - 4
	j1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = j1 - 1
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	if fI != 0 {
		goto i
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+2656))
	fJ = j2 - 4
	if fJ == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, fJ)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2576)) = 25837860
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2580)))
	if j3&4 == 0 {
		goto j
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+2592))
	fK = j4 - 4
	j5 = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = j5 - 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	if fL != 0 {
		goto j
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+2592))
	fM = j6 - 4
	if fM == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, fM)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = 25837860
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2516)))
	if j7&4 == 0 {
		goto k
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+2528))
	fN = j8 - 4
	j9 = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	if fO != 0 {
		goto k
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+2528))
	fP = ka - 4
	if fP == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, fP)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2448)) = 25837860
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2452)))
	if kb&4 == 0 {
		goto l
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+2464))
	fQ = kc - 4
	kd = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = kd - 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	if fR != 0 {
		goto l
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+2464))
	fS = ke - 4
	if fS == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, fS)
	a = m.M
	c = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(b)+2384)) = 25837860
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2388)))
	if kf&4 == 0 {
		goto m
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+2400))
	fT = kg - 4
	kh = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = kh - 1
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	if fU != 0 {
		goto m
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)+2400))
	fV = ki - 4
	if fV == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, fV)
	a = m.M
	c = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2320)) = 25837860
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2324)))
	if kj&4 == 0 {
		goto n
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+2336))
	fW = kk - 4
	kl = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = kl - 1
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	if fX != 0 {
		goto n
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+2336))
	fY = km - 4
	if fY == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, fY)
	a = m.M
	c = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(b)+2256)) = 25837860
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2260)))
	if kn&4 == 0 {
		goto o
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+2272))
	fZ = ko - 4
	kp = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = kp - 1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	if f0 != 0 {
		goto o
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+2272))
	f1 = kq - 4
	if f1 == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, f1)
	a = m.M
	c = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(b)+2192)) = 25837860
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2196)))
	if kr&4 == 0 {
		goto p
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+2208))
	f2 = ks - 4
	kt = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = kt - 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	if f3 != 0 {
		goto p
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+2208))
	f4 = ku - 4
	if f4 == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, f4)
	a = m.M
	c = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2128)) = 25837860
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2132)))
	if kv&4 == 0 {
		goto q
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+2144))
	f5 = kw - 4
	kx = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = kx - 1
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	if f6 != 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+2144))
	f7 = ky - 4
	if f7 == 25542640 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn1062(m, f7)
	a = m.M
	c = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(b)+2064)) = 25837860
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2068)))
	if kz&4 == 0 {
		goto r
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+2080))
	f8 = kA - 4
	kB = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = kB - 1
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	if f9 != 0 {
		goto r
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+2080))
	ga = kC - 4
	if ga == 25542640 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, ga)
	a = m.M
	c = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2000)) = 25837860
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2004)))
	if kD&4 == 0 {
		goto s
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+2016))
	gb = kE - 4
	kF = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = kF - 1
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc
	if gc != 0 {
		goto s
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+2016))
	gd = kG - 4
	if gd == 25542640 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn1062(m, gd)
	a = m.M
	c = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(b)+1936)) = 25837860
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1940)))
	if kH&4 == 0 {
		goto t
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+1952))
	ge = kI - 4
	kJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = kJ - 1
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	if gf != 0 {
		goto t
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+1952))
	gg = kK - 4
	if gg == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, gg)
	a = m.M
	c = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(b)+1872)) = 25837860
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1876)))
	if kL&4 == 0 {
		goto u
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+1888))
	gh = kM - 4
	kN = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = kN - 1
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	if gi != 0 {
		goto u
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+1888))
	gj = kO - 4
	if gj == 25542640 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, gj)
	a = m.M
	c = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1808)) = 25837860
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1812)))
	if kP&4 == 0 {
		goto v
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+1824))
	gk = kQ - 4
	kR = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = kR - 1
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	if gl != 0 {
		goto v
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+1824))
	gm = kS - 4
	if gm == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, gm)
	a = m.M
	c = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = 25837860
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1748)))
	if kT&4 == 0 {
		goto w
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+1760))
	gn = kU - 4
	kV = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = kV - 1
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	if gp != 0 {
		goto w
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b)+1760))
	gq = kW - 4
	if gq == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, gq)
	a = m.M
	c = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1680)) = 25837860
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1684)))
	if kX&4 == 0 {
		goto x
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+1696))
	gr = kY - 4
	kZ = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = kZ - 1
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	if gs != 0 {
		goto x
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+1696))
	gt = k0 - 4
	if gt == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, gt)
	a = m.M
	c = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = 25837860
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1620)))
	if k1&4 == 0 {
		goto y
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+1632))
	gu = k2 - 4
	k3 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = k3 - 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	if gv != 0 {
		goto y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+1632))
	gw = k4 - 4
	if gw == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, gw)
	a = m.M
	c = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = 25837860
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1556)))
	if k5&4 == 0 {
		goto z
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+1568))
	gx = k6 - 4
	k7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = k7 - 1
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	if gy != 0 {
		goto z
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+1568))
	gz = k8 - 4
	if gz == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, gz)
	a = m.M
	c = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 25837860
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1492)))
	if k9&4 == 0 {
		goto A
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+1504))
	gA = la - 4
	lb = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = lb - 1
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	if gB != 0 {
		goto A
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+1504))
	gC = lc - 4
	if gC == 25542640 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn1062(m, gC)
	a = m.M
	c = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 25837860
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1428)))
	if ld&4 == 0 {
		goto B
	}
	le = *(*int32)(unsafe.Add(a, uint32(b)+1440))
	gD = le - 4
	lf = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = lf - 1
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE
	if gE != 0 {
		goto B
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b)+1440))
	gF = lg - 4
	if gF == 25542640 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, gF)
	a = m.M
	c = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = 25837860
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1364)))
	if lh&4 == 0 {
		goto C
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+1376))
	gG = li - 4
	lj = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = lj - 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	if gH != 0 {
		goto C
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+1376))
	gI = lk - 4
	if gI == 25542640 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn1062(m, gI)
	a = m.M
	c = m.StepsLeft
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 25837860
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1300)))
	if ll&4 == 0 {
		goto D
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	gJ = lm - 4
	ln = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = ln - 1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	if gK != 0 {
		goto D
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+1312))
	gL = lo - 4
	if gL == 25542640 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn1062(m, gL)
	a = m.M
	c = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 25837860
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1236)))
	if lp&4 == 0 {
		goto E
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+1248))
	gM = lq - 4
	lr = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = lr - 1
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	if gN != 0 {
		goto E
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+1248))
	gO = ls - 4
	if gO == 25542640 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn1062(m, gO)
	a = m.M
	c = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 25837860
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1172)))
	if lt&4 == 0 {
		goto F
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	gP = lu - 4
	lv = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = lv - 1
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	if gQ != 0 {
		goto F
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	gR = lw - 4
	if gR == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, gR)
	a = m.M
	c = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 25837860
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1108)))
	if lx&4 == 0 {
		goto G
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b)+1120))
	gS = ly - 4
	lz = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = lz - 1
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	if gT != 0 {
		goto G
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+1120))
	gU = lA - 4
	if gU == 25542640 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn1062(m, gU)
	a = m.M
	c = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 25837860
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1044)))
	if lB&4 == 0 {
		goto H
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	gV = lC - 4
	lD = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = lD - 1
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW
	if gW != 0 {
		goto H
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	gX = lE - 4
	if gX == 25542640 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn1062(m, gX)
	a = m.M
	c = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 25837860
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+980)))
	if lF&4 == 0 {
		goto I
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+992))
	gY = lG - 4
	lH = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = lH - 1
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	if gZ != 0 {
		goto I
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+992))
	g0 = lI - 4
	if g0 == 25542640 {
		goto I
	}
	m.StepsLeft = c - 1
	Fn1062(m, g0)
	a = m.M
	c = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 25837860
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+916)))
	if lJ&4 == 0 {
		goto J
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+928))
	g1 = lK - 4
	lL = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = lL - 1
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	if g2 != 0 {
		goto J
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+928))
	g3 = lM - 4
	if g3 == 25542640 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn1062(m, g3)
	a = m.M
	c = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 25837860
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+852)))
	if lN&4 == 0 {
		goto K
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+864))
	g4 = lO - 4
	lP = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = lP - 1
	*(*int32)(unsafe.Add(a, uint32(g4))) = g5
	if g5 != 0 {
		goto K
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+864))
	g6 = lQ - 4
	if g6 == 25542640 {
		goto K
	}
	m.StepsLeft = c - 1
	Fn1062(m, g6)
	a = m.M
	c = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = 25837860
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+788)))
	if lR&4 == 0 {
		goto L
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+800))
	g7 = lS - 4
	lT = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = lT - 1
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	if g8 != 0 {
		goto L
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+800))
	g9 = lU - 4
	if g9 == 25542640 {
		goto L
	}
	m.StepsLeft = c - 1
	Fn1062(m, g9)
	a = m.M
	c = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 25837860
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+724)))
	if lV&4 == 0 {
		goto M
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+736))
	ha = lW - 4
	lX = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = lX - 1
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	if hb != 0 {
		goto M
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+736))
	hc = lY - 4
	if hc == 25542640 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn1062(m, hc)
	a = m.M
	c = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 25837860
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+660)))
	if lZ&4 == 0 {
		goto N
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	hd = l5 - 4
	l6 = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = l6 - 1
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	if he != 0 {
		goto N
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	hf = l7 - 4
	if hf == 25542640 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn1062(m, hf)
	a = m.M
	c = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 25837860
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+596)))
	if l8&4 == 0 {
		goto O
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+608))
	hg = l9 - 4
	ma = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = ma - 1
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	if hh != 0 {
		goto O
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+608))
	hi = mb - 4
	if hi == 25542640 {
		goto O
	}
	m.StepsLeft = c - 1
	Fn1062(m, hi)
	a = m.M
	c = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 25837860
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+532)))
	if mc&4 == 0 {
		goto P
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+544))
	hj = md - 4
	me = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = me - 1
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk
	if hk != 0 {
		goto P
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b)+544))
	hl = mf - 4
	if hl == 25542640 {
		goto P
	}
	m.StepsLeft = c - 1
	Fn1062(m, hl)
	a = m.M
	c = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 25837860
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+468)))
	if mg&4 == 0 {
		goto Q
	}
	mh = *(*int32)(unsafe.Add(a, uint32(b)+480))
	hm = mh - 4
	mi = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = mi - 1
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn
	if hn != 0 {
		goto Q
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+480))
	ho = mj - 4
	if ho == 25542640 {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn1062(m, ho)
	a = m.M
	c = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 25837860
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+404)))
	if mk&4 == 0 {
		goto R
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hp = ml - 4
	mm = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = mm - 1
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	if hq != 0 {
		goto R
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hr = mn - 4
	if hr == 25542640 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn1062(m, hr)
	a = m.M
	c = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 25837860
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+340)))
	if mo&4 == 0 {
		goto S
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+352))
	hs = mp - 4
	mq = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = mq - 1
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht
	if ht != 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	hu = mr - 4
	if hu == 25542640 {
		goto S
	}
	m.StepsLeft = c - 1
	Fn1062(m, hu)
	a = m.M
	c = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 25837860
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	if ms&4 == 0 {
		goto T
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hv = mt - 4
	mu = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = mu - 1
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	if hw != 0 {
		goto T
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hx = mv - 4
	if hx == 25542640 {
		goto T
	}
	m.StepsLeft = c - 1
	Fn1062(m, hx)
	a = m.M
	c = m.StepsLeft
T:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25837860
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	if mw&4 == 0 {
		goto U
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hy = mx - 4
	my = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = my - 1
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz
	if hz != 0 {
		goto U
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hA = mz - 4
	if hA == 25542640 {
		goto U
	}
	m.StepsLeft = c - 1
	Fn1062(m, hA)
	a = m.M
	c = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25837860
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if mA&4 == 0 {
		goto V
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hB = mB - 4
	mC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = mC - 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	if hC != 0 {
		goto V
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hD = mD - 4
	if hD == 25542640 {
		goto V
	}
	m.StepsLeft = c - 1
	Fn1062(m, hD)
	a = m.M
	c = m.StepsLeft
V:
	m.G0 = b + 2832
	m.StepsLeft = c
	return
ah:
	av = 4
	goto ai
aj:
	hF = 2
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(hF)
	goto al
am:
	ay = L
	goto an
ao:
	az = 8
	goto ap
aq:
	aA = L | 4
	goto ar
as:
	aC = hG
	goto at
au:
	aG = au
	goto av
aw:
	aI = 132
	goto ax
ay:
	hJ = 2
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(hJ)
	goto aA
aB:
	aL = aE
	goto aC
aD:
	aM = 136
	goto aE
aF:
	aN = b + 276
	goto aG
aH:
	aP = hK
	goto aI
aJ:
	aS = aD
	goto aK
aL:
	aT = 260
	goto aM
aN:
	hN = 2
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(hN)
	aX = l2 + 4
	goto aP
aQ:
	aY = aR
	goto aR
aS:
	aZ = 264
	goto aT
aU:
	a0 = b + 404
	goto aV
aW:
	a2 = hO
	goto aX
aY:
	a6 = aQ
	goto aZ
a0:
	a7 = 388
	goto a1
a2:
	hR = 2
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(hR)
	goto a4
a5:
	ba = a5
	goto a6
a7:
	bb = 392
	goto a8
a9:
	bc = b + 532
	goto ba
bb:
	be = hS
	goto bc
bd:
	bh = a4
	goto be
bf:
	bi = 516
	goto bg
bh:
	hV = 2
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hV)
	goto bj
bk:
	bl = bg
	goto bl
bm:
	bm = 520
	goto bn
bo:
	bn = b + 660
	goto bp
bq:
	bp = hW
	goto br
bs:
	bs = bf
	goto bt
bu:
	bt = 644
	goto bv
bw:
	hZ = 2
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(hZ)
	goto by
bz:
	bw = br
	goto bA
bB:
	bx = 648
	goto bC
bD:
	by = b + 788
	goto bE
bF:
	bA = h0
	goto bG
bH:
	bD = bq
	goto bI
bJ:
	bE = 772
	goto bK
bL:
	h3 = 2
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(h3)
	goto bN
bO:
	bH = bC
	goto bP
bQ:
	bI = 776
	goto bR
bS:
	bJ = b + 916
	goto bT
bU:
	bL = h4
	goto bV
bW:
	bO = bB
	goto bX
bY:
	bP = 900
	goto bZ
b0:
	h7 = 2
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(h7)
	goto b2
b3:
	bS = bN
	goto b4
b5:
	bT = 904
	goto b6
b7:
	bU = b + 1044
	goto b8
b9:
	bW = h8
	goto ca
cb:
	bZ = bM
	goto cc
cd:
	b1 = b0
	goto ce
cf:
	ib = 2
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(ib)
	goto ch
ci:
	b4 = bY
	goto cj
ck:
	b5 = 1032
	goto cl
cm:
	b6 = b + 1172
	goto cn
co:
	b8 = ic
	goto cp
cq:
	cb = bX
	goto cr
cs:
	cc = 1156
	goto ct
cu:
	ig = 2
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(ig)
	goto cw
cx:
	cf = ca
	goto cy
cz:
	cg = 1160
	goto cA
cB:
	ch = b + 1300
	goto cC
cD:
	cj = ih
	goto cE
cF:
	cG = b9
	goto cG
cH:
	cH = 1284
	goto cI
cJ:
	ik = 2
	*(*uint16)(unsafe.Add(a, uint32(cI))) = uint16(ik)
	goto cL
cM:
	cK = cl
	goto cN
cO:
	cL = 1288
	goto cP
cQ:
	cM = b + 1428
	goto cR
cS:
	cO = il
	goto cT
cU:
	cP = ck
	goto cV
cW:
	cQ = 1416
	goto cX
cY:
	cR = b + 1556
	goto cZ
c0:
	cT = cF
	goto c1
c2:
	cV = io
	goto c3
c4:
	cW = cE
	goto c5
c6:
	cX = 1544
	goto c7
c8:
	cY = b + 1684
	goto c9
da:
	c0 = cD
	goto db
dc:
	c2 = is
	goto dd
de:
	c3 = cC
	goto df
dg:
	c4 = 1672
	goto dh
di:
	c5 = b + 1812
	goto dj
dk:
	c7 = cB
	goto dl
dm:
	c9 = iw
	goto dn
do:
	da = cA
	goto dp
dq:
	db = 1800
	goto dr
ds:
	dc = b + 1940
	goto dt
du:
	de = cz
	goto dv
dw:
	dg = iA
	goto dx
dy:
	dh = cy
	goto dz
dA:
	di = 1928
	goto dB
dC:
	dj = b + 2068
	goto dD
dE:
	dl = cx
	goto dF
dG:
	dn = iE
	goto dH
dI:
	do = cw
	goto dJ
dK:
	dp = 2056
	goto dL
dM:
	dq = b + 2196
	goto dN
dO:
	ds = cv
	goto dP
dQ:
	du = iI
	goto dR
dS:
	dv = cu
	goto dT
dU:
	dw = 2184
	goto dV
dW:
	dx = b + 2324
	goto dX
dY:
	dz = ct
	goto dZ
d0:
	dB = iM
	goto d1
d2:
	dC = cs
	goto d3
d4:
	dD = 2312
	goto d5
d6:
	dE = b + 2452
	goto d7
d8:
	dG = cr
	goto d9
ea:
	dI = iQ
	goto eb
ec:
	dJ = cq
	goto ed
ee:
	dK = 2440
	goto ef
eg:
	dL = b + 2580
	goto eh
ei:
	dN = cp
	goto ej
ek:
	dP = iU
	goto el
em:
	dQ = co
	goto en
eo:
	dR = 2568
	goto ep
eq:
	dS = b + 2708
	goto er
es:
	dU = cn
	goto et
eu:
	dW = iY
	goto ev
ew:
	dX = cm
	goto ex
ey:
	dZ = 64
	goto ez
eA:
	d0 = 68
	goto eB
eC:
	d1 = 72
	goto eD
eF:
	d4 = i2
	goto eG
eH:
	O = jc
	goto eI
Y:
	es = 0
	if base.B2i32(int32(1)<<(uint(j)%32)&25 == es)|base.B2i32(4 < uint32(j)) == es {
		goto eT
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(y)
	m.StepsLeft = c - 1
	jN = Fn8749(m, l0, b+80, 0, 1)
	a = m.M
	c = m.StepsLeft
	k = f
	h = 2
	goto a
eK:
	eh = v
	goto eL
eP:
	k = f
	h = 5
	goto a
eO:
	el = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(el)
	P = 1
	em = b + 80
	en = 0
	m.StepsLeft = c - 1
	ji = Fn8749(m, l0, em, en, P)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(el)
	m.StepsLeft = c - 1
	jj = Fn8749(m, l0, em, en, P)
	a = m.M
	c = m.StepsLeft
	k = f
	h = P
	goto a
eN:
	jg = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(jg)
	ek = 0
	m.StepsLeft = c - 1
	jh = Fn8749(m, l0, b+80, ek, 1)
	a = m.M
	c = m.StepsLeft
	k = f
	h = ek
	goto a
eM:
	je = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(je)
	ej = 1
	m.StepsLeft = c - 1
	jf = Fn8749(m, l0, b+80, 0, ej)
	a = m.M
	c = m.StepsLeft
	k = f
	h = ej
	goto a
eT:
	Q = 0
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = b + 144 + Q
	R = o + 4
	S = o + 8
	et = 0
	jm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	T = base.I32_extend16_s(eu)
	if T < et {
		goto eV
	}
	z = T >> 5
eW:
	if f < z {
		goto eX
	}
	ev = z
eY:
	jn = base.B2i32(f < 0)
	if f < 0 {
		goto eZ
	}
	A = ev
e0:
	if eu&17 == 0 {
		goto e1
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	ey = 1
	ez = 0
	l = ey
	C = v + A<<(uint(ey)%32)
	q = ez
	D = ez
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(l)
	if l&1 != 0 {
		goto e3
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if eF&1 != 0 {
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eG = base.I32_extend16_s(l)
	if eG < 0 {
		goto e4
	}
	W = eG >> 5
e5:
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	E = base.I32_extend16_s(eF)
	eI = E >> 5
	if E < 0 {
		goto e6
	}
	eJ = eI
e7:
	if W != eJ {
		goto b
	}
	if l&2 != 0 {
		goto e8
	}
	eK = q
e9:
	jr = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if E&2 != 0 {
		goto fa
	}
	eL = jr
fb:
	eM = W << 1
	X = 0
	if eM == X {
		ab = X
		goto Z
	}
	Y = eK
	Z = eL
	eN = eM
fc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if eO == eP {
		goto fd
	}
	ab = eO - eP
Z:
	if ab != 0 {
		goto b
	}
	eR = eH
	eS = E
	eT = eI
fe:
	if uint32(j-3) <= 1 {
		goto ff
	}
	eV = j
fg:
	ju = *(*int32)(unsafe.Add(a, uint32(o+72)))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(o+68))))
	if ac < 0 {
		goto fh
	}
	p = ac >> 5
fi:
	if p != 0 {
		goto fj
	}
fk:
	if base.I32_extend16_s(eS) < 0 {
		goto fl
	}
	e2 = eT
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if l&4 == 0 {
		goto aa
	}
	ad = q - 4
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	e3 = jx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto aa
	}
	m.StepsLeft = c - 1
	Fn1062(m, ad)
	a = m.M
	c = m.StepsLeft
aa:
	k = e2 + f - 1
	h = eV
	goto a
fn:
	af = 0
fo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = b + 144 + af
	ag = F + 68
	e6 = F + 72
	e7 = 0
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	ah = base.I32_extend16_s(e8)
	if ah < e7 {
		goto fp
	}
	G = ah >> 5
fq:
	if f < G {
		goto fr
	}
	e9 = G
fs:
	if f < 0 {
		goto ft
	}
	H = e9
fu:
	if e8&17 == 0 {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	fc = 1
	fd = 0
	n = fc
	J = v + H<<(uint(fc)%32)
	r = fd
	K = fd
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(n)
	if n&1 != 0 {
		goto fx
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if fj&1 != 0 {
		goto c
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fk = base.I32_extend16_s(n)
	if fk < 0 {
		goto fy
	}
	aj = fk >> 5
fz:
	jD = *(*int32)(unsafe.Add(a, uint32(e6)))
	ak = base.I32_extend16_s(fj)
	if ak < 0 {
		goto fA
	}
	fl = ak >> 5
fB:
	if aj != fl {
		goto c
	}
	if n&2 != 0 {
		goto fC
	}
	fm = r
fD:
	jE = *(*int32)(unsafe.Add(a, uint32(F+80)))
	if ak&2 != 0 {
		goto fE
	}
	fn = jE
fF:
	fo = aj << 1
	al = 0
	if fo == al {
		ap = al
		goto ab
	}
	am = fm
	an = fn
	fp = fo
fG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fq == fr {
		goto fH
	}
	ap = fq - fr
ab:
	if ap != 0 {
		goto c
	}
fI:
	if j == 0 {
		goto fJ
	}
	ft = j
fK:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(y)
	fu = 0
	m.StepsLeft = c - 1
	jH = Fn8749(m, l0, b+16, fu, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if n&4 == fu {
		goto ac
	}
	aq = r - 4
	jI = *(*int32)(unsafe.Add(a, uint32(aq)))
	fv = jI - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fv
	if fv != 0 {
		goto ac
	}
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
ac:
	k = f
	h = ft
	goto a
eV:
	z = jm
	goto eW
eX:
	ev = f
	goto eY
eZ:
	A = et
	goto e0
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	eB = 1
	w = eA + A<<(uint(eB)%32)
	eC = 0
	if ew < eC {
		goto fL
	}
	B = ew >> 5
fM:
	eD = z - A
	if B < eD {
		goto fN
	}
	U = eD
fO:
	eE = 0
	if eE <= B {
		goto fP
	}
	s = eE
fQ:
	if s < 0 {
		goto fR
	}
	if uint32(s) <= 1023 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	l = 65512
	C = w
	q = w
	D = U
	goto W
e1:
	ew = int32(*(*int16)(unsafe.Add(a, uint32(R))))
	jo = *(*int32)(unsafe.Add(a, uint32(S)))
	if T&2 != 0 {
		eA = v
		goto ad
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ex != 0 {
		eA = ex
		goto ad
	}
	goto e2
fL:
	B = jo
	goto fM
fN:
	U = B
	goto fO
fP:
	s = U
	goto fQ
fR:
	l = eB
	C = w
	q = eC
	D = 0
	goto W
fS:
	l = s<<5 | 8
	C = w
	q = w
	D = s
	goto W
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if l&4 == 0 {
		goto ae
	}
	ae = q - 4
	jy = *(*int32)(unsafe.Add(a, uint32(ae)))
	e4 = jy - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	Fn1062(m, ae)
	a = m.M
	c = m.StepsLeft
ae:
	e5 = Q + 128
	if e5 != 2688 {
		Q = e5
		goto eU
	}
	goto fn
e3:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if V&1 == 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(S)))
	eR = jp
	eS = V
	eT = base.I32_extend16_s(V) >> 5
	goto fe
e4:
	W = jq
	goto e5
e6:
	eJ = eH
	goto e7
e8:
	eK = ed
	goto e9
fa:
	eL = o + 6
	goto fb
fd:
	aa = 1
	eQ = eN - aa
	if eQ != 0 {
		Y = Y + aa
		Z = Z + aa
		eN = eQ
		goto fc
	}
	ab = X
	goto Z
ff:
	js = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(js)
	eU = 0
	m.StepsLeft = c - 1
	jt = Fn8749(m, l0, b+16, eU, 1)
	a = m.M
	c = m.StepsLeft
	eV = eU
	goto fg
fh:
	p = ju
	goto fi
fj:
	jv = *(*int32)(unsafe.Add(a, uint32(o+80)))
	if ac&2 != 0 {
		goto fT
	}
	eW = jv
fU:
	eX = p >> 31 & p
	eY = p - eX
	if p < eY {
		goto fV
	}
	eZ = eY
fW:
	e0 = 0
	if e0 <= p {
		goto fX
	}
	e1 = e0
fY:
	m.StepsLeft = c - 1
	jw = Fn8749(m, l0, eW, eX, e1)
	a = m.M
	c = m.StepsLeft
	goto fk
fT:
	eW = o + 70
	goto fU
fV:
	eZ = p
	goto fW
fX:
	e1 = eZ
	goto fY
fl:
	e2 = eR
	goto fm
fZ:
	if uint32(j-3) <= 1 {
		goto f0
	}
	fz = j
f1:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(y)
	m.StepsLeft = c - 1
	jM = Fn8749(m, l0, b+80, 0, 1)
	a = m.M
	c = m.StepsLeft
	k = f
	h = fz
	goto a
fp:
	G = jz
	goto fq
fr:
	e9 = f
	goto fs
ft:
	H = e7
	goto fu
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	ff = 1
	x = fe + H<<(uint(ff)%32)
	fg = 0
	if fa < fg {
		goto f2
	}
	I = fa >> 5
f3:
	fh = G - H
	if I < fh {
		goto f4
	}
	ai = fh
f5:
	fi = 0
	if fi <= I {
		goto f6
	}
	t = fi
f7:
	if t < 0 {
		goto f8
	}
	if uint32(t) <= 1023 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	n = 65512
	J = x
	r = x
	K = ai
	goto X
fv:
	fa = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
	jA = *(*int32)(unsafe.Add(a, uint32(e6)))
	if ah&2 != 0 {
		fe = v
		goto af
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fb != 0 {
		fe = fb
		goto af
	}
	goto fw
f2:
	I = jA
	goto f3
f4:
	ai = I
	goto f5
f6:
	t = ai
	goto f7
f8:
	n = ff
	J = x
	r = fg
	K = 0
	goto X
f9:
	n = t<<5 | 8
	J = x
	r = x
	K = t
	goto X
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if n&4 == 0 {
		goto ag
	}
	ar = r - 4
	jJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	fw = jJ - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fw
	if fw != 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
ag:
	fx = af + 128
	if fx != 2688 {
		af = fx
		goto fo
	}
	goto fZ
fx:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if jB&1 != 0 {
		goto fI
	}
	goto c
fy:
	aj = jC
	goto fz
fA:
	fl = jD
	goto fB
fC:
	fm = ed
	goto fD
fE:
	fn = F + 70
	goto fF
fH:
	ao = 1
	fs = fp - ao
	if fs != 0 {
		am = am + ao
		an = an + ao
		fp = fs
		goto fG
	}
	ap = al
	goto ab
fJ:
	jF = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(jF)
	m.StepsLeft = c - 1
	jG = Fn8749(m, l0, b+16, 0, 1)
	a = m.M
	c = m.StepsLeft
	ft = 4
	goto fK
f0:
	jK = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(jK)
	fy = 0
	m.StepsLeft = c - 1
	jL = Fn8749(m, l0, b+80, fy, 1)
	a = m.M
	c = m.StepsLeft
	fz = fy
	goto f1
eQ:
	at = jO
	goto eR
eS:
	jP = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(jP)
	m.StepsLeft = c - 1
	jQ = Fn8749(m, l0, b+80, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto f
}
func Fn10042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b7, ej, c, ek, el, b8, b9, ay, az, o, em, d, a1, t, Q, R int32
	var ca, a2, en, eo, ep, p, eq, cb, er, es, et, cc, cd, aA, eu, ce int32
	var a3, cf, aB, cg, ev, ew, ex, aC, aD, ey, ch, ez, aE, ci, eA, a4 int32
	var a5, eB, Y, a6, cj, a7, ck, eC, eD, eE, cl, eF, aF, cm, eG, a8 int32
	var a9, eH, Z, ba, cn, bb, co, eI, eJ, cp, eK, aG, cq, eL, bc, bd int32
	var eM, aa, be, cr, bf, cs, eN, bg, eO, L, bh, h, eP, bi, eQ, bj int32
	var eR, bk, eS, bl, eT, bm, eU, bn, eV, N, eW, eX, eY, eZ, e0, e1 int32
	var e2, O, e3, e4, e5, e6, e7, e8, e9, k, fa, ab, bo, ct, bp, cu int32
	var fb, ac, bq, cv, br, cw, fc, fd, cx, fe, cy, ff, cz, fg, ad, bs int32
	var cA, bt, cB, fh, fi, cC, fj, cD, fk, cE, fl, ae, bu, cF, bv, cG int32
	var fm, fn, cH, fo, fp, af, bw, cI, bx, cJ, cK, fq, fr, fs, by, l int32
	var ag, S, bz, y, ft, bA, ah, cL, fu, cM, fv, fw, bB, fx, fy, fz int32
	var bC, fA, cN, cO, fB, fC, fD, fE, cP, fF, fG, e, I, aH, bD, z int32
	var fH, cQ, cR, fI, A, bE, ai, cS, fJ, cT, fK, fL, bF, fM, fN, fO int32
	var bG, fP, cU, cV, fQ, fR, fS, fT, cW, fU, fV, i, aj, T, bH, B int32
	var fW, bI, ak, cX, fX, cY, fY, fZ, bJ, f0, f1, f2, f3, f4, cZ, c0 int32
	var f5, f6, f7, f8, c1, f9, ga, gb, c2, g, gc, gd, aI, ge, n, al int32
	var U, bK, C, gf, bL, am, c3, gg, c4, gh, gi, bM, gj, gk, gl, bN int32
	var gm, c5, c6, gn, gp, gq, gr, c7, gs, gt, f, J, aJ, bO, D, gu int32
	var c8, c9, gv, E, bP, an, da, gw, db, gx, gy, bQ, gz, gA, gB, bR int32
	var gC, dc, dd, gD, gE, gF, gG, de, gH, gI, j, ao, V, bS, F, gJ int32
	var bT, ap, df, gK, dg, gL, gM, bU, gN, gO, gP, gQ, gR, dh, di, gS int32
	var gT, gU, gV, dj, gW, gX, gY, u, dk, aK, gZ, dl, bV, dm, aL, dn int32
	var do, g0, g1, bW, g2, g3, H, W, aM, g4, aN, g5, g6, aq, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, v, hg, q, ar, aO, aP, hh, dp, hi int32
	var dq, hj, dr, hk, ds, dt, hl, hm, du, hn, dv, ho, dw, hp, hq, dx int32
	var hr, dy, hs, dz, bX, dA, ht, as, dB, G, X, aQ, hu, aR, hv, hw int32
	var at, hx, hy, hz, hA, hB, hC, hD, hE, hF, w, hG, r, au, aS, aT int32
	var hH, dC, hI, dD, hJ, dE, hK, dF, dG, hL, hM, dH, hN, dI, hO, dJ int32
	var hP, hQ, dK, hR, dL, hS, dM, bY, dN, hT, av, dO, hU, K, x, hV int32
	var hW, dP, hX, dQ, hY, dR, bZ, dS, dT, hZ, h0, h1, h2, h3, h4, dU int32
	var h5, dV, h6, dW, aU, s, b0, h7, dX, dY, aV, h8, dZ, b1, d0, aW int32
	var d1, d2, h9, ia, b2, ib, aw, b3, d3, b4, d4, ax, b5, P, ic, id int32
	var d5, ie, d6, ig, d7, ih, ii, ij, d8, ik, d9, il, ea, im, in, io int32
	var aX, ip, iq, eb, ir, ec, is, ed, aY, ee, aZ, it, ef, b6, eg, a0 int32
	var eh, ei, iu, iv int32
	var iw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4
	_, _, _, _, _, _, _, _, _, _, _, _, _ = e5, e6, e7, e8, e9, fx, fM, f0, f3, gj, gz, gN, gQ
	b7 = 0
	ej = m.G0
	c = ej - 784
	m.G0 = c
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch ek {
	case 0:
		ay = 8637602
		goto k
	case 1:
		goto ab
	case 2:
		goto ac
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	az = 0
	m.StepsLeft = b - 1
	o = Fn8848(m, az, az, ay, az, l2)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az < em {
		aY = b7
		goto l
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 20256)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	aY = b7
l:
	if o == 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ee != 0 {
		goto ae
	}
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eg = 0
	if base.B2i32(b6 == eg)|base.B2i32(b6 == 25542640) == eg {
		goto ag
	}
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eh = 0
	if base.B2i32(a0 == 25542640)|base.B2i32(a0 == eh)|base.B2i32(a0 == o+20) == eh {
		goto ai
	}
aj:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ei
	iu = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(iu != 19700503) != 0 {
		goto m
	}
	iv = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if iv != 19641227 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = c + 784
	m.StepsLeft = b
	return aY
ab:
	ay = l0 + 31
	goto k
ac:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if b8 != 0 {
		goto ak
	}
	b9 = 8637602
al:
	ay = b9
	goto k
ak:
	b9 = b8
	goto al
am:
	io = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = io + 1
	aX = c + 52
	*(*int32)(unsafe.Add(a, uint32(aX))) = 25837860
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if ip&4 == 0 {
		goto n
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	eb = iq - 4
	ir = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = ir - 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	if ec != 0 {
		goto n
	}
	is = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	ed = is - 4
	if ed == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
n:
	aY = d
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25894376
	a1 = -17280
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = d + a1
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[48]))) = uint16(Q)
	R = 25837860
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))) = R
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[50]))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = R
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[52]))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53]))) = R
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[54]))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55]))) = R
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[56]))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57]))) = R
	*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[58]))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59]))) = R
	ca = a1 + 384
	if ca != 0 {
		a1 = ca
		goto an
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = a2
	en = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = uint16(en)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = 25837860
	base.MemoryFill(m, d+17296, a2, int32(2880))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 25894712
	eo = 8449147
	ep = m.G0
	p = ep - 144
	m.G0 = p
	eq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 < eq {
		goto o
	}
	cb = p + 32
	base.MemoryFill(m, cb, int32(0), int32(112))
	er = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if er != 0 {
		goto ao
	}
	cc = o
ap:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, cc, p+12, c+680, l2)
	a = m.M
	b = m.StepsLeft
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if cd != 0 {
		goto ar
	}
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	cf = 0
	if base.B2i32(a3 == cf)|base.B2i32(a3 == 25542640) == cf {
		goto at
	}
au:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cg = 0
	if base.B2i32(aB == 25542640)|base.B2i32(aB == cg)|base.B2i32(aB == p+52) == cg {
		goto av
	}
aw:
	ev = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if ev != 19700503 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if ew != 19641227 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, p+32)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = p + 144
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ex {
		goto i
	}
	aC = 0
	m.StepsLeft = b - 1
	aD = Fn8485(m, c+52, ay, aC, aC, aC)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+436)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 25543456
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+284)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25901288
	ch = c + 432
	ez = m.G0
	aE = ez - 32
	m.G0 = aE
	ci = *(*int32)(unsafe.Add(a, _consts[66]))
	if ci == 0 {
		goto ax
	}
	a4 = ci
ay:
	if ch == a4 {
		goto az
	}
	a5 = c + 436
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if eB != 2 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	if Y == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cj = 0
	if base.B2i32(a6 == cj)|base.B2i32(a6 == 25542640) == cj {
		goto aA
	}
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ck = 0
	if base.B2i32(a7 == ck)|base.B2i32(a7 == 25542640) == ck {
		goto aC
	}
aD:
	if Y == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
p:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(eC)
	m.StepsLeft = b - 1
	Fn8478(m, a5, a4+4)
	a = m.M
	b = m.StepsLeft
az:
	m.G0 = aE + 32
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+612)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 25543456
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+472)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 25837860
	cl = c + 608
	eF = m.G0
	aF = eF - 32
	m.G0 = aF
	cm = *(*int32)(unsafe.Add(a, _consts[66]))
	if cm == 0 {
		goto aE
	}
	a8 = cm
aF:
	if cl == a8 {
		goto aG
	}
	a9 = c + 612
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if eH != 2 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	if Z == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cn = 0
	if base.B2i32(ba == cn)|base.B2i32(ba == 25542640) == cn {
		goto aH
	}
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	co = 0
	if base.B2i32(bb == co)|base.B2i32(bb == 25542640) == co {
		goto aJ
	}
aK:
	if Z == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
q:
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(eI)
	m.StepsLeft = b - 1
	Fn8478(m, a9, a8+4)
	a = m.M
	b = m.StepsLeft
aG:
	m.G0 = aF + 32
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+648)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = 25543456
	cp = c + 644
	eK = m.G0
	aG = eK - 32
	m.G0 = aG
	cq = *(*int32)(unsafe.Add(a, _consts[66]))
	if cq == 0 {
		goto aL
	}
	bc = cq
aM:
	if cp == bc {
		goto aN
	}
	bd = c + 648
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eM != 2 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	if aa == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cr = 0
	if base.B2i32(be == cr)|base.B2i32(be == 25542640) == cr {
		goto aO
	}
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cs = 0
	if base.B2i32(bf == cs)|base.B2i32(bf == 25542640) == cs {
		goto aQ
	}
aR:
	if aa == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
r:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(eN)
	m.StepsLeft = b - 1
	Fn8478(m, bd, bc+4)
	a = m.M
	b = m.StepsLeft
aN:
	m.G0 = aG + 32
	bg = 0
	m.StepsLeft = b - 1
	Fn10401(m, c+116, aD, bg, l2, bg)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eO <= bg {
		goto aS
	}
aT:
	k = c + 116
	m.StepsLeft = b - 1
	Fn10398(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+528)) = 25543456
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+532)))
	if fa != 2 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+556))
	if ab == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ct = 0
	if base.B2i32(bo == ct)|base.B2i32(bo == 25542640) == ct {
		goto aU
	}
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cu = 0
	if base.B2i32(bp == cu)|base.B2i32(bp == 25542640) == cu {
		goto aW
	}
aX:
	if ab == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(k)+492)) = 25543456
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+496)))
	if fb != 2 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+520))
	if ac == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cv = 0
	if base.B2i32(bq == cv)|base.B2i32(bq == 25542640) == cv {
		goto aY
	}
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cw = 0
	if base.B2i32(br == cw)|base.B2i32(br == 25542640) == cw {
		goto a0
	}
a1:
	if ac == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(k)+352)) = 25837860
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+356)))
	if fc&4 == 0 {
		goto u
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)+368))
	cx = fd - 4
	fe = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fe - 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cy != 0 {
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(k)+368))
	cz = ff - 4
	if cz == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(k)+316)) = 25543456
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+320)))
	if fg != 2 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+344))
	if ad == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cA = 0
	if base.B2i32(bs == cA)|base.B2i32(bs == 25542640) == cA {
		goto a2
	}
a3:
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cB = 0
	if base.B2i32(bt == cB)|base.B2i32(bt == 25542640) == cB {
		goto a4
	}
a5:
	if ad == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = 25837860
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+168)))
	if fh&4 == 0 {
		goto w
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)+180))
	cC = fi - 4
	fj = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = fj - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto w
	}
	fk = *(*int32)(unsafe.Add(a, uint32(k)+180))
	cE = fk - 4
	if cE == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 25543456
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if fl != 2 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if ae == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cF = 0
	if base.B2i32(bu == cF)|base.B2i32(bu == 25542640) == cF {
		goto a6
	}
a7:
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cG = 0
	if base.B2i32(bv == cG)|base.B2i32(bv == 25542640) == cG {
		goto a8
	}
a9:
	if ae == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
x:
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fm {
		goto i
	}
	fn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25837860
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+20, l0+16)
	a = m.M
	b = m.StepsLeft
	fo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cH < fo {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn8965(m, c+16, c+736, 32, l2)
	a = m.M
	b = m.StepsLeft
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+768)) = uint8(cK)
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fq <= cK {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	iw = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = iw
	fs = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(c)+744)) = uint16(fs)
bd:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+688)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = c + 689
	l = c + 680
	ag = 8579076
	S = 9
	bz = m.G0
	y = bz + -64
	m.G0 = y
	ft = *(*int32)(unsafe.Add(a, uint32(l2)))
	if by < ft {
		e = l
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+52))
	cL = bA + ah
	if cL == ag {
		goto be
	}
	if base.B2i32(uint32(ag) < uint32(bA))|base.B2i32(uint32(cL) <= uint32(ag)) != 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if S < fw-ah {
		goto O
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = bB
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bz + -47
	m.StepsLeft = b - 1
	fx = Fn8440(m, bz+-56, ag, S, l2)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+60))
	m.StepsLeft = b - 1
	bC = Fn8440(m, l, fy, fz, l2)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if fA == bB {
		e = bC
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cN == 25542640 {
		e = bC
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	e = bC
e:
	m.G0 = y - -64
	I = c + 736
	m.StepsLeft = b - 1
	aH = Fn1018(m, I)
	a = m.M
	b = m.StepsLeft
	bD = m.G0
	z = bD + -64
	m.G0 = z
	fH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fH {
		i = e
		goto a
	}
	cQ = 0
	if I|base.B2i32(aH == cQ) != 0 {
		goto bf
	}
	cR = cQ
bg:
	if cR == 0 {
		goto bh
	}
	if aH < 0 {
		goto bi
	}
	A = aH
bj:
	if A <= 0 {
		i = e
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cS = bE + ai
	if cS == I {
		goto bk
	}
	if base.B2i32(uint32(I) < uint32(bE))|base.B2i32(uint32(cS) <= uint32(I)) != 0 {
		goto P
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A < fL-ai {
		goto P
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = bF
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bD + -47
	m.StepsLeft = b - 1
	fM = Fn8440(m, bD+-56, I, A, l2)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(z)+60))
	m.StepsLeft = b - 1
	bG = Fn8440(m, e, fN, fO, l2)
	a = m.M
	b = m.StepsLeft
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if fP == bF {
		i = bG
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cU == 25542640 {
		i = bG
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	i = bG
a:
	m.G0 = z - -64
	aj = 8510799
	T = 24
	bH = m.G0
	B = bH + -64
	m.G0 = B
	fW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fW {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+52))
	cX = bI + ak
	if cX == aj {
		goto bl
	}
	if base.B2i32(uint32(aj) < uint32(bI))|base.B2i32(uint32(cX) <= uint32(aj)) != 0 {
		goto Q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T < fZ-ak {
		goto Q
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bH + -47
	m.StepsLeft = b - 1
	f0 = Fn8440(m, bH+-56, aj, T, l2)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	f3 = Fn8440(m, i, f1, f2, l2)
	a = m.M
	b = m.StepsLeft
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if f4 == bJ {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cZ == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = B - -64
	gb = *(*int32)(unsafe.Add(a, uint32(c)+680))
	c2 = 0
	m.StepsLeft = b - 1
	g = Fn8850(m, o, gb, c2, l2)
	a = m.M
	b = m.StepsLeft
	if g == c2 {
		goto R
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gc {
		goto R
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 3 < gd {
		goto bm
	}
R:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = aI
	ge = *(*int32)(unsafe.Add(a, uint32(c)+680))
	*(*uint8)(unsafe.Add(a, uint32(ge))) = uint8(aI)
	n = c + 680
	al = 8579076
	U = 9
	bK = m.G0
	C = bK + -64
	m.G0 = C
	gf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI < gf {
		f = n
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+52))
	c3 = bL + am
	if c3 == al {
		goto bn
	}
	if base.B2i32(uint32(al) < uint32(bL))|base.B2i32(uint32(c3) <= uint32(al)) != 0 {
		goto S
	}
	gi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if U < gi-am {
		goto S
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = bM
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bK + -47
	m.StepsLeft = b - 1
	gj = Fn8440(m, bK+-56, al, U, l2)
	a = m.M
	b = m.StepsLeft
	gk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(C)+60))
	m.StepsLeft = b - 1
	bN = Fn8440(m, n, gk, gl, l2)
	a = m.M
	b = m.StepsLeft
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if gm == bM {
		f = bN
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c5 == 25542640 {
		f = bN
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	f = bN
g:
	m.G0 = C - -64
	J = c + 736
	m.StepsLeft = b - 1
	aJ = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	bO = m.G0
	D = bO + -64
	m.G0 = D
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gu {
		j = f
		goto b
	}
	c8 = 0
	if J|base.B2i32(aJ == c8) != 0 {
		goto bo
	}
	c9 = c8
bp:
	if c9 == 0 {
		goto bq
	}
	if aJ < 0 {
		goto br
	}
	E = aJ
bs:
	if E <= 0 {
		j = f
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+52))
	da = bP + an
	if da == J {
		goto bt
	}
	if base.B2i32(uint32(J) < uint32(bP))|base.B2i32(uint32(da) <= uint32(J)) != 0 {
		goto T
	}
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E < gy-an {
		goto T
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = bQ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bO + -47
	m.StepsLeft = b - 1
	gz = Fn8440(m, bO+-56, J, E, l2)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(D)+60))
	m.StepsLeft = b - 1
	bR = Fn8440(m, f, gA, gB, l2)
	a = m.M
	b = m.StepsLeft
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if gC == bQ {
		j = bR
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if dc == 25542640 {
		j = bR
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dc)
	a = m.M
	b = m.StepsLeft
	j = bR
b:
	m.G0 = D - -64
	ao = 8440308
	V = 17
	bS = m.G0
	F = bS + -64
	m.G0 = F
	gJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gJ {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+52))
	df = bT + ap
	if df == ao {
		goto bu
	}
	if base.B2i32(uint32(ao) < uint32(bT))|base.B2i32(uint32(df) <= uint32(ao)) != 0 {
		goto U
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if V < gM-ap {
		goto U
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = bU
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bS + -47
	m.StepsLeft = b - 1
	gN = Fn8440(m, bS+-56, ao, V, l2)
	a = m.M
	b = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	gQ = Fn8440(m, j, gO, gP, l2)
	a = m.M
	b = m.StepsLeft
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if gR == bU {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dh == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = F - -64
	gY = *(*int32)(unsafe.Add(a, uint32(c)+680))
	m.StepsLeft = b - 1
	u = Fn8850(m, o, gY, 0, l2)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto bv
	}
bw:
	bW = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bW < g2 {
		aU = bW
		goto y
	}
	if u == 0 {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if g3 < 9 {
		goto V
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = H
	W = 8
	aM = c + 116
	g4 = m.G0
	aN = g4 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	if l2 == H {
		v = H
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g5 {
		v = H
		goto c
	}
	if u == 0 {
		goto bx
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if g6 <= W {
		goto by
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)+88))
	switch int32(uint32(aq) >> 28) {
	case 0, 6:
		goto bz
	case 1, 7, 14:
		goto bA
	case 2, 4, 5:
		goto bB
	case 3:
		goto bC
	case 8, 9:
		goto bD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	v = H
c:
	m.G0 = aN + 16
	hg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hg {
		aU = bW
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = v
	q = c + 52
	ar = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aO&16 == 0 {
		goto bE
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	aU = 1
y:
	s = u
	b0 = aU
W:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	if h7 == 0 {
		goto X
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if dX == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
X:
	if s != 0 {
		goto bF
	}
bG:
	b2 = c + 16
	*(*int32)(unsafe.Add(a, uint32(b2))) = 25543456
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if ib != 2 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	if aw == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	d3 = 0
	if base.B2i32(b3 == d3)|base.B2i32(b3 == 25542640) == d3 {
		goto bH
	}
bI:
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d4 = 0
	if base.B2i32(b4 == d4)|base.B2i32(b4 == 25542640) == d4 {
		goto bJ
	}
bK:
	if aw == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
A:
	if b0 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ax = Fn1061(m, 68)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto bL
	}
bM:
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if P == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 25837860
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if ic&4 == 0 {
		goto B
	}
	id = *(*int32)(unsafe.Add(a, uint32(P)+20))
	d5 = id - 4
	ie = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = ie - 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	if d6 != 0 {
		goto B
	}
	ig = *(*int32)(unsafe.Add(a, uint32(P)+20))
	d7 = ig - 4
	if d7 == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
B:
	if P == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = ax
	ih = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ih <= 0 {
		goto am
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25837860
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ii&4 == 0 {
		goto i
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d8 = ij - 4
	ik = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = ik - 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	if d9 != 0 {
		goto i
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ea = il - 4
	if ea == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
i:
	im = *(*int32)(unsafe.Add(a, uint32(d)))
	in = *(*int32)(unsafe.Add(a, uint32(im)+4))
	m.StepsLeft = b - 1
	m.T0[in].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aY = 0
	goto l
ao:
	m.StepsLeft = b - 1
	es = Fn8850(m, o, eo, cb, l2)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < et {
		goto aq
	}
	cc = es
	goto ap
ar:
	aA = cd
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = eu - 1
	ce = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if ce != 0 {
		aA = ce
		goto bN
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = 0
	m.StepsLeft = b - 1
	eA = Fn8475(m, aE+28)
	a = m.M
	b = m.StepsLeft
	a4 = eA
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = 0
	m.StepsLeft = b - 1
	eG = Fn8475(m, aF+28)
	a = m.M
	b = m.StepsLeft
	a8 = eG
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = 0
	m.StepsLeft = b - 1
	eL = Fn8475(m, aG+28)
	a = m.M
	b = m.StepsLeft
	bc = eL
	goto aM
aO:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	L = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bh = -64
	h = 1
	m.StepsLeft = b - 1
	eP = Fn8750(m, d+336, L-bh, h)
	a = m.M
	b = m.StepsLeft
	bi = 128
	m.StepsLeft = b - 1
	eQ = Fn8750(m, d+720, L+bi, h)
	a = m.M
	b = m.StepsLeft
	bj = 192
	m.StepsLeft = b - 1
	eR = Fn8750(m, d+1104, L+bj, h)
	a = m.M
	b = m.StepsLeft
	bk = 256
	m.StepsLeft = b - 1
	eS = Fn8750(m, d+1488, L+bk, h)
	a = m.M
	b = m.StepsLeft
	bl = 320
	m.StepsLeft = b - 1
	eT = Fn8750(m, d+1872, L+bl, h)
	a = m.M
	b = m.StepsLeft
	bm = 384
	m.StepsLeft = b - 1
	eU = Fn8750(m, d+2256, L+bm, h)
	a = m.M
	b = m.StepsLeft
	bn = 448
	m.StepsLeft = b - 1
	eV = Fn8750(m, d+2640, L+bn, h)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+240))
	m.StepsLeft = b - 1
	eW = Fn8750(m, d+6096, N-bh, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eX = Fn8750(m, d+6480, N+bi, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eY = Fn8750(m, d+6864, N+bj, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eZ = Fn8750(m, d+7248, N+bk, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e0 = Fn8750(m, d+7632, N+bl, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e1 = Fn8750(m, d+8016, N+bm, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e2 = Fn8750(m, d+8400, N+bn, h)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	e3 = Fn8750(m, d+11856, O-bh, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e4 = Fn8750(m, d+12240, O+bi, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e5 = Fn8750(m, d+12624, O+bj, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e6 = Fn8750(m, d+13008, O+bk, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e7 = Fn8750(m, d+13392, O+bl, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e8 = Fn8750(m, d+13776, O+bm, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e9 = Fn8750(m, d+14160, O+bn, h)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25543456
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if fp != 2 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if af == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cI = 0
	if base.B2i32(bw == cI)|base.B2i32(bw == 25542640) == cI {
		goto bO
	}
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cJ = 0
	if base.B2i32(bx == cJ)|base.B2i32(bx == 25542640) == cJ {
		goto bQ
	}
bR:
	if af == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto j
bO:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto bR
bb:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+736)))
	if fr != 0 {
		goto bd
	}
	goto bc
be:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(fu-ah <= S) {
		cM = S + ah
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = cM
		fv = 0
		*(*uint8)(unsafe.Add(a, uint32(cM+bA))) = uint8(fv)
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	e = l
	goto e
O:
	cO = 0
	m.StepsLeft = b - 1
	fB = Fn8438(m, l, ah+10, cO, l2)
	a = m.M
	b = m.StepsLeft
	if fB == cO {
		e = l
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	fD = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, fC+fD, ag, S)
	fE = *(*int32)(unsafe.Add(a, uint32(l)+52))
	cP = fE + S
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = cP
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(fF+cP))) = uint8(fG)
	e = l
	goto e
bf:
	cR = base.B2i32(-1 <= aH)
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	i = e
	goto a
bi:
	m.StepsLeft = b - 1
	fI = Fn1018(m, I)
	a = m.M
	b = m.StepsLeft
	A = fI
	goto bj
bk:
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(fJ-ai <= A) {
		cT = A + ai
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = cT
		fK = 0
		*(*uint8)(unsafe.Add(a, uint32(cT+bE))) = uint8(fK)
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	i = e
	goto a
P:
	cV = 0
	m.StepsLeft = b - 1
	fQ = Fn8438(m, e, A+ai+1, cV, l2)
	a = m.M
	b = m.StepsLeft
	if fQ == cV {
		i = e
		goto a
	}
	if A != 0 {
		goto bS
	}
bT:
	fT = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cW = fT + A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cW
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(fU+cW))) = uint8(fV)
	i = e
	goto a
bS:
	fR = *(*int32)(unsafe.Add(a, uint32(e)))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, fR+fS, I, A)
	goto bT
bl:
	fX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(fX-ak <= T) {
		cY = T + ak
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = cY
		fY = 0
		*(*uint8)(unsafe.Add(a, uint32(cY+bI))) = uint8(fY)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto f
Q:
	c0 = 0
	m.StepsLeft = b - 1
	f5 = Fn8438(m, i, ak+25, c0, l2)
	a = m.M
	b = m.StepsLeft
	if f5 == c0 {
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, f6+f7, aj, T)
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	c1 = f8 + T
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = c1
	f9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(f9+c1))) = uint8(ga)
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25894814
	hU = 232
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(hU)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8
	K = c + 52
	x = c + 116
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if hV&4 == 0 {
		goto C
	}
	hW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dP = hW - 4
	hX = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = hX - 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		goto C
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dR = hY - 4
	if dR == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
C:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(bZ)
	dS = base.I32_extend16_s(bZ)
	if bZ&2 != 0 {
		goto bU
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = h0
	if dS < 0 {
		goto bV
	}
bW:
	h2 = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(h2)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
D:
	*(*int32)(unsafe.Add(a, uint32(x))) = 25837860
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if h3&4 == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dU = h4 - 4
	h5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	if dV != 0 {
		goto E
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dW = h6 - 4
	if dW == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25894814
	aU = 1
	goto y
bm:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = G
	X = 2
	aQ = c + 116
	hu = m.G0
	aR = hu - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = G
	if l2 == G {
		w = G
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hv {
		w = G
		goto d
	}
	if g == 0 {
		goto bX
	}
	hw = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if hw <= X {
		goto bY
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(at) >> 28) {
	case 0, 6:
		goto bZ
	case 1, 7, 14:
		goto b0
	case 2, 4, 5:
		goto b1
	case 3:
		goto b2
	case 8, 9:
		goto b3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	w = G
d:
	m.G0 = aR + 16
	hG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hG {
		s = g
		b0 = G
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = w
	r = c + 52
	au = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if aS&16 == 0 {
		goto b4
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	s = g
	b0 = 1
	goto W
bn:
	gg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(gg-am <= U) {
		c4 = U + am
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = c4
		gh = 0
		*(*uint8)(unsafe.Add(a, uint32(c4+bL))) = uint8(gh)
		f = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = n
	goto g
S:
	c6 = 0
	m.StepsLeft = b - 1
	gn = Fn8438(m, n, am+10, c6, l2)
	a = m.M
	b = m.StepsLeft
	if gn == c6 {
		f = n
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, gp+gq, al, U)
	gr = *(*int32)(unsafe.Add(a, uint32(n)+52))
	c7 = gr + U
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = c7
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(gs+c7))) = uint8(gt)
	f = n
	goto g
bo:
	c9 = base.B2i32(-1 <= aJ)
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	j = f
	goto b
br:
	m.StepsLeft = b - 1
	gv = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	E = gv
	goto bs
bt:
	gw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(gw-an <= E) {
		db = E + an
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = db
		gx = 0
		*(*uint8)(unsafe.Add(a, uint32(db+bP))) = uint8(gx)
		j = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	j = f
	goto b
T:
	dd = 0
	m.StepsLeft = b - 1
	gD = Fn8438(m, f, E+an+1, dd, l2)
	a = m.M
	b = m.StepsLeft
	if gD == dd {
		j = f
		goto b
	}
	if E != 0 {
		goto b5
	}
b6:
	gG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	de = gG + E
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = de
	gH = *(*int32)(unsafe.Add(a, uint32(f)))
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(gH+de))) = uint8(gI)
	j = f
	goto b
b5:
	gE = *(*int32)(unsafe.Add(a, uint32(f)))
	gF = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, gE+gF, J, E)
	goto b6
bu:
	gK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(gK-ap <= V) {
		dg = V + ap
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = dg
		gL = 0
		*(*uint8)(unsafe.Add(a, uint32(dg+bT))) = uint8(gL)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto h
U:
	di = 0
	m.StepsLeft = b - 1
	gS = Fn8438(m, j, ap+18, di, l2)
	a = m.M
	b = m.StepsLeft
	if gS == di {
		goto h
	}
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, gT+gU, ao, V)
	gV = *(*int32)(unsafe.Add(a, uint32(j)+52))
	dj = gV + V
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = dj
	gW = *(*int32)(unsafe.Add(a, uint32(j)))
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(gW+dj))) = uint8(gX)
	goto h
bv:
	if g == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dk != 0 {
		goto b7
	}
b8:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dm = 0
	if base.B2i32(bV == dm)|base.B2i32(bV == 25542640) == dm {
		goto b9
	}
ca:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dn = 0
	if base.B2i32(aL == 25542640)|base.B2i32(aL == dn)|base.B2i32(aL == g+20) == dn {
		goto cb
	}
cc:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = do
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = do
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(g0 != 19700503) != 0 {
		goto G
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if g1 != 19641227 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
G:
	goto bw
b7:
	aK = dk
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = gZ - 1
	dl = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if dl != 0 {
		aK = dl
		goto cd
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto cc
bx:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	v = H
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	v = H
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	v = H
	goto c
bC:
	m.StepsLeft = b - 1
	hf = Fn8843(m, u, aq, W, aM, l2)
	a = m.M
	b = m.StepsLeft
	v = hf
	goto c
bD:
	hc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	hd = Fn8894(m, hc+20, aq, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	he = Fn8843(m, u, hd, W, aM, l2)
	a = m.M
	b = m.StepsLeft
	v = he
	goto c
bB:
	g9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	ha = Fn8892(m, g9+20, aq, W, aN+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hb = Fn8843(m, u, ha, W, aM, l2)
	a = m.M
	b = m.StepsLeft
	v = hb
	goto c
bz:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	g8 = Fn8876(m, g7+20, aq, aM)
	a = m.M
	b = m.StepsLeft
	v = g8
	goto c
bE:
	aP = *(*int32)(unsafe.Add(a, uint32(c+780)))
	if aP == 0 {
		goto ce
	}
	ds = -1
	dt = base.B2i32(ar == ds)
	if dt&0|base.B2i32(ar < ds) == 0 {
		goto cf
	}
cg:
	if aO&4 == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	du = hm - 4
	hn = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = hn - 1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	if dv != 0 {
		goto H
	}
	ho = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dw = ho - 4
	if dw == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
H:
	hp = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	goto z
ce:
	if aO&4 == 0 {
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dp = hh - 4
	hi = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = hi - 1
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	if dq != 0 {
		goto I
	}
	hj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dr = hj - 4
	if dr == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
I:
	hk = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(hk)
	goto z
Z:
	if aO&4 == 0 {
		goto J
	}
	hq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dx = hq - 4
	hr = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = hr - 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if dy != 0 {
		goto J
	}
	hs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dz = hs - 4
	if dz == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
J:
	if ar == -1 {
		goto ch
	}
	as = ar
ci:
	if as <= 1023 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = as
	dB = 65512
ck:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aP
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(dB)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as + 1
	goto z
cf:
	if dt|0 != 0 {
		goto Z
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(aP+ar<<1))))
	if hl == 0 {
		goto Z
	}
	goto cg
ch:
	bX = 0
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = bX + 2
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(aP+bX))))
	if ht != 0 {
		bX = dA
		goto cl
	}
	as = (dA - 2) >> 1
	goto ci
cj:
	dB = as<<5 | 8
	goto ck
bX:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	w = G
	goto d
bY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	w = G
	goto d
b0:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	w = G
	goto d
b2:
	m.StepsLeft = b - 1
	hF = Fn8843(m, g, at, X, aQ, l2)
	a = m.M
	b = m.StepsLeft
	w = hF
	goto d
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	hD = Fn8894(m, hC+20, at, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hE = Fn8843(m, g, hD, X, aQ, l2)
	a = m.M
	b = m.StepsLeft
	w = hE
	goto d
b1:
	hz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	hA = Fn8892(m, hz+20, at, X, aR+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hB = Fn8843(m, g, hA, X, aQ, l2)
	a = m.M
	b = m.StepsLeft
	w = hB
	goto d
bZ:
	hx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	hy = Fn8876(m, hx+20, at, aQ)
	a = m.M
	b = m.StepsLeft
	w = hy
	goto d
b4:
	aT = *(*int32)(unsafe.Add(a, uint32(c+780)))
	if aT == 0 {
		goto cm
	}
	dF = -1
	dG = base.B2i32(au == dF)
	if dG&0|base.B2i32(au < dF) == 0 {
		goto cn
	}
co:
	if aS&4 == 0 {
		goto K
	}
	hM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dH = hM - 4
	hN = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = hN - 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dI != 0 {
		goto K
	}
	hO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dJ = hO - 4
	if dJ == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
K:
	hP = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(hP)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	goto F
cm:
	if aS&4 == 0 {
		goto L
	}
	hH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dC = hH - 4
	hI = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = hI - 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		goto L
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dE = hJ - 4
	if dE == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
L:
	hK = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(hK)
	goto F
aa:
	if aS&4 == 0 {
		goto M
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dK = hQ - 4
	hR = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = hR - 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	if dL != 0 {
		goto M
	}
	hS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dM = hS - 4
	if dM == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
M:
	if au == -1 {
		goto cp
	}
	av = au
cq:
	if av <= 1023 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = av
	dO = 65512
cs:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(dO)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = av + 1
	goto F
cn:
	if dG|0 != 0 {
		goto aa
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(aT+au<<1))))
	if hL == 0 {
		goto aa
	}
	goto co
cp:
	bY = 0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = bY + 2
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(aT+bY))))
	if hT != 0 {
		bY = dN
		goto ct
	}
	av = (dN - 2) >> 1
	goto cq
cr:
	dO = av<<5 | 8
	goto cs
bU:
	if K == x {
		goto D
	}
	dT = dS >> 5 << 1
	if dT == 0 {
		goto D
	}
	base.MemoryCopy(m, c+58, c+122, dT)
	goto D
bV:
	h1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h1
	goto bW
bF:
	if s == 0 {
		goto N
	}
	dY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dY != 0 {
		goto cu
	}
cv:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d0 = 0
	if base.B2i32(b1 == d0)|base.B2i32(b1 == 25542640) == d0 {
		goto cw
	}
cx:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d1 = 0
	if base.B2i32(aW == 25542640)|base.B2i32(aW == d1)|base.B2i32(aW == s+20) == d1 {
		goto cy
	}
cz:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d2
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if base.B2i32(s == 25542640)|base.B2i32(h9 != 19700503) != 0 {
		goto N
	}
	ia = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if ia != 19641227 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
N:
	goto bG
cu:
	aV = dY
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aV)+64))
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = h8 - 1
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if dZ != 0 {
		aV = dZ
		goto cA
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto cz
bH:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(ax)+8)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 25837860
	m.StepsLeft = b - 1
	Fn8545(m, ax, c+52, b5, b5, l2)
	a = m.M
	b = m.StepsLeft
	goto bM
ae:
	aZ = ee
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = it - 1
	ef = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ef != 0 {
		aZ = ef
		goto cB
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto aj
}
