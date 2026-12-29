//go:build !arm64 && !amd64

package p38

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p37"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kG, e, X, kH, kI, kJ, eB, kK, kL, kM, a8, kN, kO, kP, kQ, kR int32
	var eC, kS, kT, aH, cr, eD, kU, bB, eE, eF, cs, kV, eG, eH, kW, kX int32
	var kY, N, a9, bC, ct, eI, eJ, cu, kZ, ba, eK, eL, cv, k0, bD, eM int32
	var k1, eN, k2, cw, eO, k3, eP, eQ, eR, cx, k4, eS, k5, eT, eU, eV int32
	var eW, aI, k6, k7, k8, eX, eY, eZ, j, k9, Y, e0, la, lb, lc, ld int32
	var le, e1, lf, e2, lg, i, lh, li, lj, lk, ll, lm, ln, lo, e3, lp int32
	var e4, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, O, bb, lC int32
	var cy, lD, lE, lF, cz, cA, e5, lG, e6, lH, lI, e7, lJ, cB, lK, lL int32
	var lM, lN, e8, cC, aJ, lO, cD, lP, aK, lQ, e9, lR, lS, fa, bc, fb int32
	var lT, lU, lV, lW, lX, fc, g, lY, p, cE, fd, cF, lZ, l3, cG, bd int32
	var l4, l5, l6, fe, ff, l7, l8, l9, ma, mb, mc, md, me, bE, fg, fh int32
	var cH, cI, mf, mg, mh, mi, cJ, mj, mk, fi, P, cK, ml, fj, mm, mn int32
	var fk, be, mo, mp, fl, mq, fm, mr, ms, mt, fn, bF, ar, v, mu, mv int32
	var mw, fo, cL, bG, fp, fq, fr, cM, cN, mx, fs, my, mz, mA, ft, fu int32
	var mB, mC, Z, mD, mE, fv, aL, mF, mG, mH, mI, fw, mJ, mK, mL, mM int32
	var mN, mO, fx, fy, fz, fA, bH, mP, mQ, mR, mS, bI, mT, fB, aM, mU int32
	var mV, mW, mX, fC, mY, fD, mZ, m0, m1, m2, m3, m4, fE, fF, fG, fH int32
	var bf, m5, m6, m7, m8, m9, bJ, fI, aN, fJ, cO, fK, fL, na, nb, fM int32
	var cP, fN, fO, fP, fQ, nc, nd, ne, cQ, nf, ng, fR, Q, cR, nh, fS int32
	var ni, nj, fT, bg, nk, nl, fU, nm, fV, nn, no, np, fW, bK, as, w int32
	var nq, nr, ns, fX, cS, bL, fY, fZ, f0, cT, cU, nt, f1, nu, nv, nw int32
	var f2, f3, nx, ny, aa, nz, k, nA, f4, nB, cV, nC, nD, f5, f6, nE int32
	var nF, f7, nG, nH, nI, nJ, nK, nL, nM, f8, nN, f9, nO, nP, nQ, nR int32
	var nS, nT, H, nU, nV, nW, nX, nY, nZ, ga, gb, cW, cX, gc, c, n0 int32
	var q, cY, gd, cZ, n1, n2, c0, bh, n3, n4, n5, ge, gf, n6, n7, n8 int32
	var n9, oa, ob, oc, od, bM, gg, c1, c2, oe, of, og, oh, c3, oi, oj int32
	var gh, R, c4, ok, gi, ol, om, gj, bi, on, oo, gk, op, gl, oq, or int32
	var os, gm, bN, at, x, ot, ou, ov, gn, c5, bO, gp, gq, gr, c6, c7 int32
	var ow, gs, ox, oy, oz, gt, gu, oA, oB, ab, oC, oD, gv, aO, oE, oF int32
	var oG, oH, gw, oI, oJ, oK, oL, oM, oN, gx, gy, gz, gA, bP, oO, oP int32
	var oQ, oR, bQ, oS, gB, aP, oT, oU, oV, oW, gC, oX, gD, oY, oZ, o0 int32
	var o1, o2, o3, gE, gF, gG, gH, bj, o4, o5, o6, o7, o8, bR, ac, c8 int32
	var o9, gI, pa, pb, gJ, bk, pc, pd, gK, pe, gL, pf, pg, ph, gM, bS int32
	var au, y, pi, pj, pk, gN, c9, bT, gO, gP, gQ, da, db, pl, gR, pm int32
	var pn, po, gS, gT, pp, pq, ad, aQ, dc, dd, gU, gV, pr, ps, ae, de int32
	var pt, gW, pu, pv, gX, bl, pw, px, gY, py, gZ, pz, pA, pB, g0, bU int32
	var av, z, pC, pD, pE, g1, df, bV, g2, g3, g4, dg, dh, pF, g5, pG int32
	var pH, pI, g6, g7, pJ, pK, af, g8, di, g9, ha, hb, hc, pL, pM, pN int32
	var dj, pO, pP, hd, S, dk, pQ, he, pR, pS, hf, bm, pT, pU, hg, pV int32
	var hh, pW, pX, pY, hi, bW, aw, A, pZ, p0, p1, hj, dl, bX, hk, hl int32
	var hm, dm, dn, p2, hn, p3, p4, p5, ho, hp, p6, p7, ag, p8, l, p9 int32
	var hq, qa, do, qb, qc, hr, hs, qd, qe, ht, qf, qg, qh, qi, qj, qk int32
	var ql, hu, qm, hv, qn, qo, qp, qq, qr, qs, I, qt, qu, ah, dp, qv int32
	var hw, qw, qx, hx, bn, qy, qz, hy, qA, hz, qB, qC, qD, hA, bY, ax int32
	var B, qE, qF, qG, hB, dq, bZ, hC, hD, hE, dr, ds, qH, hF, qI, qJ int32
	var qK, hG, hH, qL, qM, ai, qN, qO, qP, qQ, hI, hJ, ay, dt, qR, hK int32
	var du, qS, u, az, hL, f, qT, r, dv, hM, dw, qU, qV, dx, bo, qW int32
	var qX, qY, hN, hO, qZ, q0, q1, q2, q3, q4, q5, q6, b0, q7, hP, hQ int32
	var dy, dz, q8, q9, ra, rb, dA, rc, rd, hR, T, dB, re, hS, rf, rg int32
	var hT, bp, rh, ri, hU, rj, hV, rk, rl, rm, hW, b1, aA, C, rn, ro int32
	var rp, hX, dC, b2, hY, hZ, h0, dD, dE, rq, h1, rr, rs, rt, h2, h3 int32
	var ru, rv, aj, rw, rx, h4, aR, ry, rz, rA, rB, h5, rC, rD, rE, rF int32
	var rG, rH, h6, h7, h8, h9, b3, rI, rJ, rK, rL, b4, rM, ia, aS, rN int32
	var rO, rP, rQ, ib, rR, ic, rS, rT, rU, rV, rW, rX, id, ie, ig, ih int32
	var bq, rY, rZ, r0, r1, r2, b5, ii, b6, r3, r4, r5, ij, r6, r7, r8 int32
	var ik, r9, sa, aT, dF, dG, il, sb, im, in, sc, sd, io, b7, se, sf int32
	var sg, ip, sh, si, sj, iq, sk, sl, ir, dH, is, it, iu, iv, sm, iw int32
	var sn, so, sp, dI, sq, sr, ix, U, dJ, ss, iy, st, su, iz, br, sv int32
	var sw, iA, sx, iB, sy, sz, sA, iC, b8, aB, D, sB, sC, sD, iD, dK int32
	var b9, iE, iF, iG, dL, dM, sE, iH, sF, sG, sH, iI, iJ, sI, sJ, ak int32
	var sK, n, sL, iK, sM, dN, sN, sO, iL, iM, sP, sQ, iN, sR, sS, sT int32
	var sU, sV, sW, sX, iO, sY, iP, sZ, s0, s1, s2, s3, s4, J, s5, s6 int32
	var iQ, ca, s7, s8, s9, iR, ta, tb, tc, iS, td, te, tf, tg, th, ti int32
	var iT, iU, al, iV, d, tj, s, dO, iW, dP, tk, tl, dQ, bs, tm, tn int32
	var to, iX, iY, tp, tq, tr, ts, tt, tu, tv, tw, cb, iZ, i0, dR, dS int32
	var tx, ty, tz, tA, dT, tB, tC, i1, V, dU, tD, i2, tE, tF, i3, bt int32
	var tG, tH, i4, tI, i5, tJ, tK, tL, i6, cc, aC, E, tM, tN, tO, i7 int32
	var dV, cd, i8, i9, ja, dW, dX, tP, jb, tQ, tR, tS, jc, jd, tT, tU int32
	var am, tV, tW, je, aU, tX, tY, tZ, t0, jf, t1, t2, t3, t4, t5, t6 int32
	var jg, jh, ji, jj, ce, t7, t8, t9, ua, cf, ub, jk, aV, uc, ud, ue int32
	var uf, jl, ug, jm, uh, ui, uj, uk, ul, um, jn, jo, jp, jq, bu, un int32
	var uo, up, uq, ur, cg, us, jr, ut, uu, uv, js, uw, ux, jt, uy, uz int32
	var uA, ju, uB, uC, aD, ch, ci, jv, dY, jw, uD, uE, uF, uG, jx, uH int32
	var uI, uJ, jy, uK, jz, uL, jA, jB, uM, uN, jC, cj, uO, uP, uQ, uR int32
	var jD, uS, uT, jE, uU, uV, jF, dZ, jG, jH, jI, jJ, jK, uW, uX, uY int32
	var d0, uZ, u0, jL, W, d1, u1, jM, u2, u3, jN, bv, u4, u5, jO, u6 int32
	var jP, u7, u8, u9, jQ, ck, aE, F, va, vb, vc, jR, d2, cl, jS, jT int32
	var jU, d3, d4, vd, jV, ve, vf, vg, jW, jX, vh, vi, an, vj, o, vk int32
	var jY, vl, d5, vm, vn, jZ, j0, vo, vp, j1, vq, vr, vs, vt, vu, vv int32
	var vw, j2, vx, j3, vy, vz, vA, vB, vC, vD, K, vE, vF, vG, j4, vH int32
	var vI, vJ, j5, vK, vL, j6, vM, vN, vO, j7, vP, vQ, vR, vS, vT, vU int32
	var j8, j9, G, ao, ka, kb, vV, vW, vX, vY, bw, vZ, kc, kd, v0, ke int32
	var v1, v2, v3, bx, v4, kf, v5, t, v6, kg, kh, ki, ap, v7, v8, cm int32
	var L, v9, aF, kj, kk, kl, wa, wb, wc, wd, d6, d7, cn, d8, d9, we int32
	var wf, wg int32
	var ea, km, wh, wi, kn, ko, eb, wj, aq, aG, h, wk, kp, kq, ec, co int64
	var aW, kr, ed, ee, ef, eg, wl, aX, aY, ks, eh, by, kt, ei, aZ, ku int64
	var kv, kw, ej, ek, el, em, en, wm, a0, a1, kx, eo, bz, ky, ep, a2 int64
	var kz, kA, kB, eq, er, cp, es, et, wn, a3, a4, eu, bA, kC, ev, a5 int64
	var kD, kE, kF, ew, ex, ey, cq, ez, eA, wo, a6, a7 int64
	_, _, _, _, _, _, _, _, _, _, _ = kL, kO, mE, mT, oD, oS, rx, rM, tW, ub, we
	kG = m.G0
	e = kG - 192
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = X
	if X != 0 {
		goto a5
	}
a6:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	km = ea & -4294967296
	if km == -498216206336 {
		goto a7
	}
	if ea&-17179869184 == -532575944704 {
		goto a8
	}
	m.StepsLeft = b - 1
	kT = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	aH = kT
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = aH
	cr = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cr
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 176
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = eD
	if aH == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 160
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = cr
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(kU)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = e + 176
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	if bB == 0 {
		goto ao
	}
	eF = bB << 2
	cs = eE
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if kV != aH {
		goto bc
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[0])))
	wh = int64(*(*uint32)(unsafe.Add(a, uint32(kX)+448)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = wh | -489626271744
	cm = 1
	L = e
T:
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+172)))
	if v9 != 0 {
		goto U
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)+156))
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+1168))
	if 2 <= uint32(kj) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+1168)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(aF)+1164))
	kl = aF + 1176
	if kk == kl {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, kk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+1172)) = 8
	*(*int32)(unsafe.Add(a, uint32(aF)+1164)) = kl
U:
	wa = *(*int32)(unsafe.Add(a, uint32(L)+160))
	wb = *(*int32)(unsafe.Add(a, uint32(L)+164))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wb
	wc = *(*int32)(unsafe.Add(a, uint32(L)+176))
	wd = *(*int32)(unsafe.Add(a, uint32(L)+180))
	d6 = cm
	d7 = wc
	cn = L
	d8 = wd
ap:
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(cn)+188))
	if d9 != 0 {
		goto be
	}
bf:
	m.G0 = cn + 192
	m.StepsLeft = b
	return d6
a5:
	kH = 8506399
	kI = 8476137
	kJ = e + 188
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	kK = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(kK) <= uint32(eB) {
		goto bg
	}
bh:
	kL = 4
	kM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+4))))
	a8 = kM + eB*40
	kN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8))), uint32(kH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8)+4)), uint32(kI))
	kO = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8)+8)), uint32(kJ))
	kP = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8)+32)), uint32(kP))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8)+24)), uint32(kN))
	kQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	kR = kQ + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+8)), uint32(kR))
	goto a6
bg:
	m.StepsLeft = b - 1
	Fn5250(m, X)
	a = m.M
	b = m.StepsLeft
	goto bh
a7:
	aH = base.I32_wrap_i64(ea)
	goto a9
a8:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8428180
	if km == -532575944704 {
		goto bi
	}
	eC = 8529440
bj:
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, e, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 176
	d6 = 0
	d7 = l0 + 12
	cn = e
	d8 = kS
	goto ap
bi:
	eC = 8480040
	goto bj
ba:
	d6 = 0
	d7 = cr
	cn = e
	d8 = eD
	goto ap
ao:
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if kY == bB {
		goto bk
	}
	eX = aH
	eY = bB
	eZ = eE
bl:
	j = e + 184
	*(*int32)(unsafe.Add(a, uint32(eZ+eY<<2))) = eX
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = k9 + 1
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(Y)
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	la = *(*int32)(unsafe.Add(a, uint32(e0)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	if lc == 25358736 {
		goto bm
	}
	m.StepsLeft = b - 1
	le = Fn1138(m, l0, j, e+144)
	a = m.M
	b = m.StepsLeft
	if le == 0 {
		cm = Y
		L = e
		goto T
	}
bn:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = e1
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = l0 + 24
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 132
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = lf
	if l1 == e1 {
		goto aq
	}
	e2 = l2 + 16
	kn = *(*int64)(unsafe.Add(a, uint32(e2)))
	ko = kn & -4294967296
	if ko == -523986010112 {
		goto aq
	}
	if ko == -489626271744 {
		goto bo
	}
	lg = m.G0
	i = lg - 16
	m.G0 = i
	eb = *(*int64)(unsafe.Add(a, uint32(e2)))
	if eb&-4294967296 == -498216206336 {
		goto bp
	}
	aq = eb
bq:
	aG = aq & -4294967296
	if aG != -541165879296 {
		goto br
	}
	m.StepsLeft = b - 1
	ll = Fn1778(m, l0, base.I32_wrap_i64(aq), 0)
	a = m.M
	b = m.StepsLeft
	O = ll
g:
	m.G0 = i + 16
	bb = O
bs:
	if bb == 0 {
		ap = Y
		goto k
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if lC&16 != 0 {
		cz = bb
		goto ar
	}
	m.StepsLeft = b - 1
	cy = Fn5955(m, bb, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cy
	if cy != 0 {
		cA = cy
		goto as
	}
	ap = Y
k:
	v7 = *(*int32)(unsafe.Add(a, uint32(e)+132))
	v8 = *(*int32)(unsafe.Add(a, uint32(e)+136))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v8
	cm = ap
	L = e
	goto T
bc:
	eG = 4
	eH = eF - eG
	if eH != 0 {
		eF = eH
		cs = cs + eG
		goto bb
	}
	goto ao
bk:
	N = l0 + 1160
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a9 == l0+1176 {
		ba = 16
		goto at
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bC == 0 {
		goto bt
	}
	if 268435455 < uint32(bC) {
		goto bu
	}
	ct = 1
	eI = 3
	eJ = bC << (uint(eI) % 32)
	ba = bC<<(uint(ct)%32) | base.B2i32(uint32(eI) < uint32(ct<<(uint(0-base.I32_clz(eJ-ct))%32)-eJ))
at:
	if l0+1176 == a9 {
		goto bv
	}
	eQ = ba << 2
	m.StepsLeft = b - 1
	eR = Fn1064(m, a9, eQ)
	a = m.M
	b = m.StepsLeft
	if eR != 0 {
		eU = eR
		goto au
	}
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if cx&1 == 0 {
		goto bw
	}
	eS = cx & -2
	k5 = *(*int32)(unsafe.Add(a, uint32(eS)+112))
	m.StepsLeft = b - 1
	eT = Fn5610(m, k5, 2, eQ, a9, eS)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		eU = eT
		goto au
	}
	aI = 0
F:
	if aI == 0 {
		goto bx
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+168))
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	eX = k7
	eY = k6
	eZ = k8
	goto bl
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if cu&1 != 0 {
		goto by
	}
	kZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cu)+74)) = uint8(kZ)
	aI = 0
	goto F
bt:
	ba = 1
	goto at
by:
	m.StepsLeft = b - 1
	Fn6732(m, cu&-2)
	a = m.M
	b = m.StepsLeft
	aI = 0
	goto F
av:
	aI = eW
	goto F
aw:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = eV
	eW = 1
	goto av
bv:
	eK = ba << 2
	m.StepsLeft = b - 1
	eL = Fn1061(m, eK)
	a = m.M
	b = m.StepsLeft
	if eL == 0 {
		goto bz
	}
	cw = eL
	eO = a9
bA:
	k3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eP = k3 << 2
	if eP != 0 {
		goto bB
	}
bC:
	eV = cw
	goto aw
bz:
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if cv&1 == 0 {
		goto bD
	}
	bD = 0
	eM = cv & -2
	k1 = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	m.StepsLeft = b - 1
	eN = Fn5610(m, k1, bD, eK, bD, eM)
	a = m.M
	b = m.StepsLeft
	if eN == bD {
		eW = bD
		goto av
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cw = eN
	eO = k2
	goto bA
bD:
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cv)+73)) = uint8(k0)
	aI = 0
	goto F
bB:
	base.MemoryCopy(m, cw, eO, eP)
	goto bC
au:
	eV = eU
	goto aw
bw:
	k4 = 1
	*(*uint8)(unsafe.Add(a, uint32(cx)+73)) = uint8(k4)
	aI = 0
	goto F
bx:
	cm = 0
	L = e
	goto T
bm:
	ld = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	wi = int64(*(*uint32)(unsafe.Add(a, uint32(ld-4))))
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = wi
	goto bn
as:
	h = *(*int64)(unsafe.Add(a, uint32(e)+144))
	e5 = base.I32_wrap_i64(h)
	if 1 < uint64(h) {
		goto H
	}
	if e5 != 1 {
		goto bE
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	lH = *(*int32)(unsafe.Add(a, uint32(e6)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH)+4)))
	if lI&16 == 0 {
		goto H
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(e7-12)))
	if lJ != 1 {
		goto H
	}
	kp = *(*int64)(unsafe.Add(a, uint32(e7)))
	if kp&-4294967296 != -489626271744 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = kp
	ap = 1
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cz
	cA = cz
	goto as
aq:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[0])))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+204))
	cz = lF
	goto ar
bo:
	bb = base.I32_wrap_i64(kn)
	goto bs
bF:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[0])))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+1300))
	O = lB
	goto g
bG:
	lx = *(*int32)(unsafe.Add(a, uint32(i)))
	ly = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(lx))) = ly
	O = 0
	goto g
bp:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 52
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = lh
	m.StepsLeft = b - 1
	li = Fn6869(m, l0, 3, i+8)
	a = m.M
	b = m.StepsLeft
	if li == 0 {
		goto bG
	}
	wj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(i)))
	lk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk
	aq = wj
	goto bq
bH:
	if uint64(aq) <= 18446743528248705023 {
		goto bI
	}
	if aG <= -493921239041 {
		goto bJ
	}
	if aG != -493921239040 {
		goto bK
	}
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(aq)
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 32
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = lq
	m.StepsLeft = b - 1
	lr = Fn5390(m, l0, i+8, 10)
	a = m.M
	b = m.StepsLeft
	ls = *(*int32)(unsafe.Add(a, uint32(i)))
	lt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lt
	O = lr
	goto g
br:
	if aG != -489626271744 {
		goto bH
	}
	O = base.I32_wrap_i64(aq)
	goto g
bI:
	m.StepsLeft = b - 1
	lm = Fn1790(m, l0, base.F64_reinterpret_i64(aq), 10)
	a = m.M
	b = m.StepsLeft
	O = lm
	goto g
ax:
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[0])))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+2112))
	O = lw
	goto g
bJ:
	if aG == -532575944704 {
		goto bF
	}
	if aG != -515396075520 {
		goto ax
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[0])))
	if base.I32_wrap_i64(aq) != 0 {
		goto bL
	}
	e3 = 544
bM:
	lp = *(*int32)(unsafe.Add(a, uint32(lo+e3)))
	O = lp
	goto g
bL:
	e3 = 1876
	goto bM
bK:
	if aG != -485331304448 {
		goto ax
	}
	e4 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, e4)
	a = m.M
	b = m.StepsLeft
	O = e4
	goto g
H:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = 1
	cB = e + 40
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 | 1
	lK = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+128)) = uint8(lK)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+1)))
	if lL&4 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	lM = Fn5134(m, e+16)
	a = m.M
	b = m.StepsLeft
	if lM == 0 {
		t = Y
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(e)+140))
	e8 = lN
bO:
	cC = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if cC != 0 {
		goto bP
	}
	fc = 16
	g = e + fc
	lY = m.G0
	p = lY - fc
	m.G0 = p
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	fd = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(fd)))
	lZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if lZ != 25358736 {
		goto V
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cG = l3 - 16
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if base.B2i32(bd != l4)|base.B2i32(h != base.I64_extend_i32_u(bd)) == 0 {
		goto bQ
	}
bR:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+8)))
	if l6&4 != 0 {
		goto V
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if fe == 0 {
		bE = bd
		goto W
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7+56)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+36))
	if fe != l9 {
		goto V
	}
	ma = *(*int32)(unsafe.Add(a, uint32(ff)+1152))
	if ma == 0 {
		bE = bd
		goto W
	}
V:
	m.StepsLeft = b - 1
	mb = Fn1136(m, cE)
	a = m.M
	b = m.StepsLeft
	if mb != 0 {
		cP = 0
		goto X
	}
	mc = *(*int32)(unsafe.Add(a, uint32(j)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	me = *(*int32)(unsafe.Add(a, uint32(md-12)))
	bE = me
W:
	ec = base.I64_extend_i32_u(bE)
	if uint64(h) < uint64(ec) {
		goto bS
	}
	co = ec
bT:
	if co == 0 {
		goto bU
	}
	fg = base.I32_wrap_i64(co)
	fh = 0
	cH = fh
	cI = fh
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if mf != 0 {
		goto bW
	}
bX:
	mh = *(*int32)(unsafe.Add(a, uint32(j)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+12))
	aW = *(*int64)(unsafe.Add(a, uint32(mi+cI)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aW
	if aW&-4294967296 == -489626271744 {
		goto bY
	}
	if uint64(aW) <= 18446743536838639615 {
		goto bZ
	}
	kr = int64(uint64(aW+515396075520) >> 32)
	if 7 < uint64(kr) {
		goto z
	}
	switch base.I32_wrap_i64(kr) - 1 {
	case 0, 1, 2, 5:
		goto z
	case 3, 4, 6:
		aN = cH
		goto Y
	default:
	}
	if base.I32_wrap_i64(aW) != 0 {
		goto b0
	}
	mT = 8505038
	fB = e + 20
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if mU == 1 {
		goto b1
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(m2-aM) <= 4 {
		goto b2
	}
	fE = aM
b3:
	fF = fE + 5
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fF
	if uint32(aM) <= uint32(fF) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	wk = int64(*(*uint32)(unsafe.Add(a, uint32(lG)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = wk | -489626271744
	ap = 1
	goto k
a:
	v6 = *(*int32)(unsafe.Add(a, uint32(e)+120))
	switch v6 - 1 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
		ap = t
		goto k
	}
ay:
	if l0 != 0 {
		goto b7
	}
b8:
	t = Y
	goto a
I:
	ao = e + 16
	ka = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+112)))
	if ka == kb {
		goto b9
	}
	if 1073741823 <= uint32(ka-kb) {
		goto ca
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ao)))
	v1 = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	if v1 == 1 {
		goto cb
	}
	m.StepsLeft = b - 1
	v3 = Fn5138(m, ao, ke, 0)
	a = m.M
	b = m.StepsLeft
	bx = v3
Z:
	if bx == 0 {
		t = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bx) | -489626271744
	t = 1
	goto a
J:
	if cC != 1 {
		goto cc
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+140))
	qR = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(dt)))
	if hK&64 != 0 {
		goto cd
	}
	du = qR
ce:
	if hK&1024 != 0 {
		goto cf
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if 255 < uint32(u) {
		goto cg
	}
	az = u
ch:
	hL = 16
	f = e + hL
	qT = m.G0
	r = qT - hL
	m.G0 = r
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	hM = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(hM)))
	qU = *(*int32)(unsafe.Add(a, uint32(dw)))
	if qU != 25358736 {
		goto aa
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	dx = qV - 16
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if base.B2i32(bo != qW)|base.B2i32(h != base.I64_extend_i32_u(bo)) == 0 {
		goto ci
	}
cj:
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+8)))
	if qY&4 != 0 {
		goto aa
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if hN == 0 {
		b0 = bo
		goto ab
	}
	hO = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ+56)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+36))
	if hN != q1 {
		goto aa
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(hO)+1152))
	if q2 == 0 {
		b0 = bo
		goto ab
	}
aa:
	m.StepsLeft = b - 1
	q3 = Fn1136(m, dv)
	a = m.M
	b = m.StepsLeft
	if q3 != 0 {
		dH = 0
		goto ac
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(j)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+12))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5-12)))
	b0 = q6
ab:
	eo = base.I64_extend_i32_u(b0)
	if uint64(h) < uint64(eo) {
		goto ck
	}
	bz = eo
cl:
	if bz == 0 {
		goto cm
	}
	q7 = az & 255
	hP = e + 20
	hQ = 0
	dy = hQ
	dz = hQ
	ky = bz
	ep = h - 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if q8 == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	q9 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if q9 != 0 {
		goto az
	}
	al = 0
l:
	m.G0 = r + 16
	if al != 0 {
		goto I
	}
	t = 0
	goto a
bN:
	e8 = cA
	goto bO
bP:
	if 4294967296 <= uint64(h) {
		goto ay
	}
	kq = base.I64_extend_i32_u(cC) * base.I64_extend_i32_u(e5-1)
	if base.I32_wrap_i64(int64(uint64(kq)>>32)) != 0 {
		goto ay
	}
	aJ = base.I32_wrap_i64(kq)
	if uint32(aJ) <= 1073741822 {
		goto co
	}
cp:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aK != 0 {
		goto cq
	}
cr:
	t = Y
	goto a
cs:
	lS = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if uint32(lS) < uint32(aJ) {
		goto ct
	}
cu:
	fa = e + 20
	if uint32(cD) < uint32(aJ) {
		goto cv
	}
	bc = cD
cw:
	fb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	lT = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if lT == 1 {
		goto cx
	}
	if uint32(bc) <= uint32(fb) {
		goto J
	}
	lW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	lX = Fn1106(m, fa, bc-lW)
	a = m.M
	b = m.StepsLeft
	if lX != 0 {
		goto J
	}
	t = 0
	goto a
co:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	cD = aJ + lO
	lP = base.B2i32(uint32(cD) < uint32(aJ))
	if lP == 0 {
		goto cs
	}
	goto cp
cq:
	lQ = *(*int32)(unsafe.Add(a, uint32(aK)+160))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(aK)+160)) = lQ + e9
	m.StepsLeft = b - 1
	Fn1069(m, aK, 129, 0)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(aK)+160))
	*(*int32)(unsafe.Add(a, uint32(aK)+160)) = lR - e9
	goto cr
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = aJ
	goto cu
cv:
	bc = 0
	goto cw
cx:
	if uint32(bc) <= uint32(fb) {
		goto J
	}
	lU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	lV = Fn1105(m, fa, bc-lU)
	a = m.M
	b = m.StepsLeft
	if lV != 0 {
		goto J
	}
	t = 0
	goto a
ad:
	m.G0 = p + 16
	if cW != 0 {
		goto I
	}
	t = Y
	goto a
h:
	cW = 0
	goto ad
X:
	fN = 1
	ed = base.I64_extend_i32_u(cP)
	if h == ed {
		cW = fN
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = -523986010112
	fO = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fP
	if uint64(ed) < uint64(h) {
		goto cy
	}
	ga = fP
	gb = fO
cz:
	*(*int32)(unsafe.Add(a, uint32(gb))) = ga
	cW = fN
	goto ad
bQ:
	l5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if l5&128 == 0 {
		bE = bd
		goto W
	}
	goto bR
Y:
	if base.B2i32(co != base.I64_extend_i32_u(aN))|base.B2i32(4294967294 < uint64(h))|base.B2i32(uint64(h) <= uint64(ec)) != 0 {
		cP = aN
		goto X
	}
	fJ = aN + 1
	cO = base.I32_wrap_i64(h)
	if uint32(cO) < uint32(fJ) {
		goto cA
	}
	fK = cO
cB:
	fL = aN
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if na != 0 {
		goto cD
	}
cE:
	fM = fL + 1
	if uint32(fM) < uint32(cO) {
		fL = fM
		goto cC
	}
	cP = fK
	goto X
bS:
	co = h
	goto bT
bU:
	aN = 0
	goto Y
cF:
	aN = fg
	goto Y
bW:
	m.StepsLeft = b - 1
	mg = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if mg == 0 {
		goto h
	}
	goto bX
z:
	fI = cH + 1
	if fg != fI {
		cH = fI
		cI = cI + 8
		goto bV
	}
	goto cF
bY:
	cJ = base.I32_wrap_i64(aW)
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if mj&16 == 0 {
		goto cG
	}
	P = cJ
cH:
	cK = e + 20
	ml = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if ml != 1 {
		goto aA
	}
	fj = *(*int32)(unsafe.Add(a, uint32(P)))
	if fj&1024 != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	ms = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if ms != 0 {
		goto aA
	}
	Z = 0
m:
	if Z != 0 {
		goto z
	}
	goto h
cG:
	mk = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	fi = Fn5955(m, cJ, mk)
	a = m.M
	b = m.StepsLeft
	if fi == 0 {
		goto h
	}
	P = fi
	goto cH
aA:
	mt = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if fn&64 != 0 {
		goto cJ
	}
	bF = mt
cK:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fn&1024 != 0 {
		goto cL
	}
	my = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(my) < uint32(v+ar) {
		goto cM
	}
	ft = ar
cN:
	fu = v << 1
	if fu != 0 {
		goto cO
	}
cP:
	mC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = mC + v
cQ:
	Z = 1
	goto m
cI:
	mm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(mn) < uint32(fk+be) {
		goto cR
	}
	fl = fk
cS:
	if be != 0 {
		goto cT
	}
cU:
	mr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = mr + be
	Z = 1
	goto m
cR:
	m.StepsLeft = b - 1
	mo = Fn1105(m, cK, be)
	a = m.M
	b = m.StepsLeft
	if mo != 0 {
		mp = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fl = mp
		goto cS
	}
	Z = 0
	goto m
cT:
	mq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fj&64 != 0 {
		goto cV
	}
	fm = mm
cW:
	base.MemoryCopy(m, mq+fl, fm, be)
	goto cU
cV:
	fm = P + 8
	goto cW
cJ:
	bF = P + 8
	goto cK
cX:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	mu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(mu-ar) < uint32(v) {
		goto cY
	}
	fo = ar
cZ:
	cL = fo + v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cL
	if uint32(cL) < uint32(ar) {
		goto cX
	}
	if bF != 0 {
		goto c0
	}
	bG = 1
c1:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fp != 0 {
		goto c2
	}
	fq = 2
c3:
	fr = ar<<1 + fq
	if uint32(v) <= 15 {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn315(m, bG, v, fr, cL-ar)
	a = m.M
	b = m.StepsLeft
	Z = 1
	goto m
cY:
	m.StepsLeft = b - 1
	mv = Fn1106(m, cK, v)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		mw = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fo = mw
		goto cZ
	}
	Z = 0
	goto m
c0:
	bG = bF
	goto c1
c2:
	fq = fp
	goto c3
c4:
	if v == 0 {
		goto c5
	}
	cM = fr
	cN = bG
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	*(*uint16)(unsafe.Add(a, uint32(cM))) = uint16(mx)
	fs = cN + 1
	if uint32(fs) < uint32(bG+v) {
		cM = cM + 2
		cN = fs
		goto c6
	}
	goto cQ
c5:
	Z = 1
	goto m
cM:
	m.StepsLeft = b - 1
	mz = Fn1106(m, cK, v)
	a = m.M
	b = m.StepsLeft
	if mz != 0 {
		mA = *(*int32)(unsafe.Add(a, uint32(g)+16))
		ft = mA
		goto cN
	}
	Z = 0
	goto m
cO:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, mB+ft<<1, bF, fu)
	goto cP
bZ:
	m.StepsLeft = b - 1
	mD = Fn1798(m, p, g)
	a = m.M
	b = m.StepsLeft
	if mD != 0 {
		goto z
	}
	goto h
b0:
	mE = 8500503
	fv = e + 20
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	mF = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if mF == 1 {
		goto c7
	}
	mM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(mM-aL) <= 3 {
		goto c8
	}
	fx = aL
c9:
	fy = fx + 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fy
	if uint32(aL) <= uint32(fy) {
		goto da
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if bI != 0 {
		goto z
	}
	goto h
c7:
	mG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(mG) < uint32(aL+4) {
		goto db
	}
	fw = aL
dc:
	mJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fw+mJ))) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = mL + 4
	bI = 1
	goto K
db:
	m.StepsLeft = b - 1
	mH = Fn1105(m, fv, 4)
	a = m.M
	b = m.StepsLeft
	if mH != 0 {
		mI = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fw = mI
		goto dc
	}
	bI = 0
	goto K
c8:
	m.StepsLeft = b - 1
	mN = Fn1106(m, fv, 4)
	a = m.M
	b = m.StepsLeft
	if mN != 0 {
		mO = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fx = mO
		goto c9
	}
	bI = 0
	goto K
da:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fz != 0 {
		goto dd
	}
	fA = 2
de:
	bH = aL<<1 + fA
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(mP)
	mQ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+2)) = uint16(mQ)
	mR = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+4)) = uint16(mR)
	mS = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+6)) = uint16(mS)
	bI = 1
	goto K
dd:
	fA = fz
	goto de
L:
	if bJ == 0 {
		goto h
	}
	goto z
b1:
	mV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(mV) < uint32(aM+5) {
		goto df
	}
	fC = aM
dg:
	mY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fD = fC + mY
	mZ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(fD)+4)) = uint8(mZ)
	m0 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(fD))) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = m1 + 5
	bJ = 1
	goto L
df:
	m.StepsLeft = b - 1
	mW = Fn1105(m, fB, 5)
	a = m.M
	b = m.StepsLeft
	if mW != 0 {
		mX = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fC = mX
		goto dg
	}
	bJ = 0
	goto L
b2:
	m.StepsLeft = b - 1
	m3 = Fn1106(m, fB, 5)
	a = m.M
	b = m.StepsLeft
	if m3 != 0 {
		m4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fE = m4
		goto b3
	}
	bJ = 0
	goto L
b4:
	fG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fG != 0 {
		goto dh
	}
	fH = 2
di:
	bf = aM<<1 + fH
	m5 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(m5)
	m6 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(bf)+2)) = uint16(m6)
	m7 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(bf)+4)) = uint16(m7)
	m8 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(bf)+6)) = uint16(m8)
	m9 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(bf)+8)) = uint16(m9)
	bJ = 1
	goto L
dh:
	fH = fG
	goto di
cA:
	fK = fJ
	goto cB
cD:
	m.StepsLeft = b - 1
	nb = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		goto h
	}
	goto cE
cy:
	fQ = p + 8
	ee = ed
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if nc != 0 {
		goto dk
	}
dl:
	m.StepsLeft = b - 1
	ne = Fn1160(m, l0, j, ee, fQ)
	a = m.M
	b = m.StepsLeft
	if ne == 0 {
		goto M
	}
	ef = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ef&-17179869184 == -532575944704 {
		goto ae
	}
	if ef&-4294967296 == -489626271744 {
		goto dm
	}
	nz = m.G0
	k = nz - 32
	m.G0 = k
	eg = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eg
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l0 + 52
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = nA
	f4 = k + 24
	if eg&-4294967296 == -498216206336 {
		goto dn
	}
	aX = eg
do:
	aY = aX & -4294967296
	if aY == -489626271744 {
		goto dp
	}
	if uint64(aX) <= 18446743536838639615 {
		goto dq
	}
	if aY <= -493921239041 {
		goto dr
	}
	if aY == -493921239040 {
		goto ds
	}
	if aY != -485331304448 {
		goto aB
	}
	f7 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, f7)
	a = m.M
	b = m.StepsLeft
	H = f7
c:
	nU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nV
	m.G0 = k + 32
	if H != 0 {
		goto ae
	}
M:
	nW = *(*int32)(unsafe.Add(a, uint32(p)))
	nX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nX
	goto h
dt:
	nY = *(*int32)(unsafe.Add(a, uint32(p)))
	nZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ga = nZ
	gb = nY
	goto cz
ae:
	ks = ee + 1
	if h != ks {
		ee = ks
		goto dj
	}
	goto dt
dk:
	m.StepsLeft = b - 1
	nd = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if nd == 0 {
		goto M
	}
	goto dl
dm:
	cQ = base.I32_wrap_i64(ef)
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if nf&16 == 0 {
		goto du
	}
	Q = cQ
dv:
	cR = e + 20
	nh = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if nh != 1 {
		goto aC
	}
	fS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fS&1024 != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	no = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if no != 0 {
		goto aC
	}
	aa = 0
n:
	if aa == 0 {
		goto M
	}
	goto ae
du:
	ng = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	fR = Fn5955(m, cQ, ng)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		goto M
	}
	Q = fR
	goto dv
aC:
	np = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fW&64 != 0 {
		goto dx
	}
	bK = np
dy:
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if fW&1024 != 0 {
		goto dz
	}
	nu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(nu) < uint32(w+as) {
		goto dA
	}
	f2 = as
dB:
	f3 = w << 1
	if f3 != 0 {
		goto dC
	}
dD:
	ny = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ny + w
dE:
	aa = 1
	goto n
dw:
	ni = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(nj) < uint32(fT+bg) {
		goto dF
	}
	fU = fT
dG:
	if bg != 0 {
		goto dH
	}
dI:
	nn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = nn + bg
	aa = 1
	goto n
dF:
	m.StepsLeft = b - 1
	nk = Fn1105(m, cR, bg)
	a = m.M
	b = m.StepsLeft
	if nk != 0 {
		nl = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fU = nl
		goto dG
	}
	aa = 0
	goto n
dH:
	nm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fS&64 != 0 {
		goto dJ
	}
	fV = ni
dK:
	base.MemoryCopy(m, nm+fU, fV, bg)
	goto dI
dJ:
	fV = Q + 8
	goto dK
dx:
	bK = Q + 8
	goto dy
dL:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	nq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(nq-as) < uint32(w) {
		goto dM
	}
	fX = as
dN:
	cS = fX + w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cS
	if uint32(cS) < uint32(as) {
		goto dL
	}
	if bK != 0 {
		goto dO
	}
	bL = 1
dP:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fY != 0 {
		goto dQ
	}
	fZ = 2
dR:
	f0 = as<<1 + fZ
	if uint32(w) <= 15 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn315(m, bL, w, f0, cS-as)
	a = m.M
	b = m.StepsLeft
	aa = 1
	goto n
dM:
	m.StepsLeft = b - 1
	nr = Fn1106(m, cR, w)
	a = m.M
	b = m.StepsLeft
	if nr != 0 {
		ns = *(*int32)(unsafe.Add(a, uint32(g)+16))
		fX = ns
		goto dN
	}
	aa = 0
	goto n
dO:
	bL = bK
	goto dP
dQ:
	fZ = fY
	goto dR
dS:
	if w == 0 {
		goto dT
	}
	cT = f0
	cU = bL
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	*(*uint16)(unsafe.Add(a, uint32(cT))) = uint16(nt)
	f1 = cU + 1
	if uint32(f1) < uint32(bL+w) {
		cT = cT + 2
		cU = f1
		goto dU
	}
	goto dE
dT:
	aa = 1
	goto n
dA:
	m.StepsLeft = b - 1
	nv = Fn1106(m, cR, w)
	a = m.M
	b = m.StepsLeft
	if nv != 0 {
		nw = *(*int32)(unsafe.Add(a, uint32(g)+16))
		f2 = nw
		goto dB
	}
	aa = 0
	goto n
dC:
	nx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, nx+f2<<1, bK, f3)
	goto dD
dn:
	m.StepsLeft = b - 1
	nB = Fn6869(m, l0, 3, f4)
	a = m.M
	b = m.StepsLeft
	if nB != 0 {
		wl = *(*int64)(unsafe.Add(a, uint32(k)+24))
		aX = wl
		goto do
	}
	H = 0
	goto c
dp:
	cV = base.I32_wrap_i64(aX)
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if nC&16 != 0 {
		f6 = cV
		goto aD
	}
	nD = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	f5 = Fn5955(m, cV, nD)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		f6 = f5
		goto aD
	}
	H = 0
	goto c
aD:
	m.StepsLeft = b - 1
	nE = Fn1104(m, g, f6)
	a = m.M
	b = m.StepsLeft
	H = nE
	goto c
dq:
	m.StepsLeft = b - 1
	nF = Fn1798(m, f4, g)
	a = m.M
	b = m.StepsLeft
	H = nF
	goto c
aB:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[0])))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+2112))
	m.StepsLeft = b - 1
	nT = Fn1104(m, g, nS)
	a = m.M
	b = m.StepsLeft
	H = nT
	goto c
ds:
	*(*uint32)(unsafe.Add(a, uint32(k)+12)) = uint32(aX)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 32
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = nM
	m.StepsLeft = b - 1
	f8 = Fn5390(m, l0, k+12, 10)
	a = m.M
	b = m.StepsLeft
	if f8 != 0 {
		goto dV
	}
	f9 = 0
dW:
	nO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nP
	H = f9
	goto c
dX:
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[0])))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+1300))
	m.StepsLeft = b - 1
	nL = Fn1104(m, g, nK)
	a = m.M
	b = m.StepsLeft
	H = nL
	goto c
dY:
	if base.I32_wrap_i64(aX) != 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	nH = Fn1159(m, g, 8505038)
	a = m.M
	b = m.StepsLeft
	H = nH
	goto c
dr:
	if aY == -532575944704 {
		goto dX
	}
	if aY == -515396075520 {
		goto dY
	}
	goto aB
dZ:
	m.StepsLeft = b - 1
	nG = Fn1158(m, g, 8500503)
	a = m.M
	b = m.StepsLeft
	H = nG
	goto c
dV:
	m.StepsLeft = b - 1
	nN = Fn1104(m, g, f8)
	a = m.M
	b = m.StepsLeft
	f9 = nN
	goto dW
cc:
	cX = e + 140
	gc = 16
	c = e + gc
	n0 = m.G0
	q = n0 - gc
	m.G0 = q
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	gd = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(gd)))
	n1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if n1 != 25358736 {
		goto af
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	c0 = n2 - 16
	bh = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if base.B2i32(bh != n3)|base.B2i32(h != base.I64_extend_i32_u(bh)) == 0 {
		goto d0
	}
d1:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+8)))
	if n5&4 != 0 {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if ge == 0 {
		bM = bh
		goto ag
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+56)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+36))
	if ge != n8 {
		goto af
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(gf)+1152))
	if n9 == 0 {
		bM = bh
		goto ag
	}
af:
	m.StepsLeft = b - 1
	oa = Fn1136(m, cY)
	a = m.M
	b = m.StepsLeft
	if oa != 0 {
		di = 0
		goto ah
	}
	ob = *(*int32)(unsafe.Add(a, uint32(j)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+12))
	od = *(*int32)(unsafe.Add(a, uint32(oc-12)))
	bM = od
ag:
	eh = base.I64_extend_i32_u(bM)
	if uint64(h) < uint64(eh) {
		goto d2
	}
	by = eh
d3:
	if by == 0 {
		goto d4
	}
	gg = 0
	c1 = gg
	c2 = gg
	kt = by
	ei = h - 1
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if oe == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	of = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if of != 0 {
		goto aE
	}
	ay = 0
A:
	m.G0 = q + 16
	if ay != 0 {
		goto I
	}
	t = 0
	goto a
ah:
	g9 = 1
	ek = base.I64_extend_i32_u(di)
	if h == ek {
		ay = g9
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = -523986010112
	ha = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(q))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = hb
	if uint64(ek) < uint64(h) {
		goto d6
	}
	hI = hb
	hJ = ha
d7:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hI
	ay = g9
	goto A
d0:
	n4 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if n4&128 == 0 {
		bM = bh
		goto ag
	}
	goto d1
ai:
	if base.B2i32(h == 4294967295)|base.B2i32(by != base.I64_extend_i32_u(aQ))|base.B2i32(uint64(h) <= uint64(eh)) != 0 {
		di = aQ
		goto ah
	}
	dc = aQ + 1
	dd = base.I32_wrap_i64(h)
	if uint32(dd) < uint32(dc) {
		goto d8
	}
	gU = dd
d9:
	gV = aQ
	ej = h - base.I64_extend_i32_u(dc)
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if pr == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	ps = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if ps != 0 {
		goto aF
	}
	ay = 0
	goto A
d2:
	by = h
	goto d3
d4:
	aQ = 0
	goto ai
eb:
	aQ = base.I32_wrap_i64(by)
	goto ai
aE:
	og = *(*int32)(unsafe.Add(a, uint32(j)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+12))
	aZ = *(*int64)(unsafe.Add(a, uint32(oh+c2)))
	*(*int64)(unsafe.Add(a, uint32(q))) = aZ
	if aZ&-4294967296 == -489626271744 {
		goto ec
	}
	if uint64(aZ) <= 18446743536838639615 {
		goto ed
	}
	ku = int64(uint64(aZ+515396075520) >> 32)
	if 7 < uint64(ku) {
		goto B
	}
	switch base.I32_wrap_i64(ku) - 1 {
	case 0, 1, 2, 5:
		goto B
	case 3, 4, 6:
		aQ = c1
		goto ai
	default:
	}
	if base.I32_wrap_i64(aZ) != 0 {
		goto ee
	}
	oS = 8505038
	gB = e + 20
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if oT == 1 {
		goto ef
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(o1-aP) <= 4 {
		goto eg
	}
	gE = aP
eh:
	gF = gE + 5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gF
	if uint32(aP) <= uint32(gF) {
		goto ei
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	kv = 1
	kw = kt - kv
	if kw != 0 {
		c1 = c1 + 1
		c2 = c2 + 8
		kt = kw
		ei = ei - kv
		goto d5
	}
	goto eb
C:
	ay = 0
	goto A
B:
	if ei == 0 {
		goto aG
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cX)))
	c8 = e + 20
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if o9 != 1 {
		goto aH
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gI&1024 != 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	pg = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if pg != 0 {
		goto aH
	}
	ad = 0
o:
	if ad != 0 {
		goto aG
	}
	goto C
ec:
	c3 = base.I32_wrap_i64(aZ)
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if oi&16 == 0 {
		goto ek
	}
	R = c3
el:
	c4 = e + 20
	ok = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ok != 1 {
		goto aI
	}
	gi = *(*int32)(unsafe.Add(a, uint32(R)))
	if gi&1024 != 0 {
		goto em
	}
	m.StepsLeft = b - 1
	or = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if or != 0 {
		goto aI
	}
	ab = 0
p:
	if ab != 0 {
		goto B
	}
	goto C
ek:
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	gh = Fn5955(m, c3, oj)
	a = m.M
	b = m.StepsLeft
	if gh == 0 {
		goto C
	}
	R = gh
	goto el
aI:
	os = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	if gm&64 != 0 {
		goto en
	}
	bN = os
eo:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if gm&1024 != 0 {
		goto ep
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ox) < uint32(x+at) {
		goto eq
	}
	gt = at
er:
	gu = x << 1
	if gu != 0 {
		goto es
	}
et:
	oB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oB + x
eu:
	ab = 1
	goto p
em:
	ol = *(*int32)(unsafe.Add(a, uint32(R)+8))
	om = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(om) < uint32(gj+bi) {
		goto ev
	}
	gk = gj
ew:
	if bi != 0 {
		goto ex
	}
ey:
	oq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oq + bi
	ab = 1
	goto p
ev:
	m.StepsLeft = b - 1
	on = Fn1105(m, c4, bi)
	a = m.M
	b = m.StepsLeft
	if on != 0 {
		oo = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gk = oo
		goto ew
	}
	ab = 0
	goto p
ex:
	op = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gi&64 != 0 {
		goto ez
	}
	gl = ol
eA:
	base.MemoryCopy(m, op+gk, gl, bi)
	goto ey
ez:
	gl = R + 8
	goto eA
en:
	bN = R + 8
	goto eo
eB:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ot-at) < uint32(x) {
		goto eC
	}
	gn = at
eD:
	c5 = gn + x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c5
	if uint32(c5) < uint32(at) {
		goto eB
	}
	if bN != 0 {
		goto eE
	}
	bO = 1
eF:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gp != 0 {
		goto eG
	}
	gq = 2
eH:
	gr = at<<1 + gq
	if uint32(x) <= 15 {
		goto eI
	}
	m.StepsLeft = b - 1
	Fn315(m, bO, x, gr, c5-at)
	a = m.M
	b = m.StepsLeft
	ab = 1
	goto p
eC:
	m.StepsLeft = b - 1
	ou = Fn1106(m, c4, x)
	a = m.M
	b = m.StepsLeft
	if ou != 0 {
		ov = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gn = ov
		goto eD
	}
	ab = 0
	goto p
eE:
	bO = bN
	goto eF
eG:
	gq = gp
	goto eH
eI:
	if x == 0 {
		goto eJ
	}
	c6 = gr
	c7 = bO
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	*(*uint16)(unsafe.Add(a, uint32(c6))) = uint16(ow)
	gs = c7 + 1
	if uint32(gs) < uint32(bO+x) {
		c6 = c6 + 2
		c7 = gs
		goto eK
	}
	goto eu
eJ:
	ab = 1
	goto p
eq:
	m.StepsLeft = b - 1
	oy = Fn1106(m, c4, x)
	a = m.M
	b = m.StepsLeft
	if oy != 0 {
		oz = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gt = oz
		goto er
	}
	ab = 0
	goto p
es:
	oA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, oA+gt<<1, bN, gu)
	goto et
ed:
	m.StepsLeft = b - 1
	oC = Fn1798(m, q, c)
	a = m.M
	b = m.StepsLeft
	if oC != 0 {
		goto B
	}
	goto C
ee:
	oD = 8500503
	gv = e + 20
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if oE == 1 {
		goto eL
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(oL-aO) <= 3 {
		goto eM
	}
	gx = aO
eN:
	gy = gx + 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gy
	if uint32(aO) <= uint32(gy) {
		goto eO
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if bQ != 0 {
		goto B
	}
	goto C
eL:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(oF) < uint32(aO+4) {
		goto eP
	}
	gw = aO
eQ:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gw+oI))) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oK + 4
	bQ = 1
	goto N
eP:
	m.StepsLeft = b - 1
	oG = Fn1105(m, gv, 4)
	a = m.M
	b = m.StepsLeft
	if oG != 0 {
		oH = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gw = oH
		goto eQ
	}
	bQ = 0
	goto N
eM:
	m.StepsLeft = b - 1
	oM = Fn1106(m, gv, 4)
	a = m.M
	b = m.StepsLeft
	if oM != 0 {
		oN = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gx = oN
		goto eN
	}
	bQ = 0
	goto N
eO:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gz != 0 {
		goto eR
	}
	gA = 2
eS:
	bP = aO<<1 + gA
	oO = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(oO)
	oP = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(bP)+2)) = uint16(oP)
	oQ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(bP)+4)) = uint16(oQ)
	oR = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(bP)+6)) = uint16(oR)
	bQ = 1
	goto N
eR:
	gA = gz
	goto eS
O:
	if bR == 0 {
		goto C
	}
	goto B
ef:
	oU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(oU) < uint32(aP+5) {
		goto eT
	}
	gC = aP
eU:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gD = gC + oX
	oY = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(gD)+4)) = uint8(oY)
	oZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(gD))) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o0 + 5
	bR = 1
	goto O
eT:
	m.StepsLeft = b - 1
	oV = Fn1105(m, gB, 5)
	a = m.M
	b = m.StepsLeft
	if oV != 0 {
		oW = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gC = oW
		goto eU
	}
	bR = 0
	goto O
eg:
	m.StepsLeft = b - 1
	o2 = Fn1106(m, gB, 5)
	a = m.M
	b = m.StepsLeft
	if o2 != 0 {
		o3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gE = o3
		goto eh
	}
	bR = 0
	goto O
ei:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gG != 0 {
		goto eV
	}
	gH = 2
eW:
	bj = aP<<1 + gH
	o4 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(o4)
	o5 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(bj)+2)) = uint16(o5)
	o6 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(o6)
	o7 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(bj)+6)) = uint16(o7)
	o8 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(bj)+8)) = uint16(o8)
	bR = 1
	goto O
eV:
	gH = gG
	goto eW
aH:
	ph = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gM&64 != 0 {
		goto eX
	}
	bS = ph
eY:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if gM&1024 != 0 {
		goto eZ
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(pm) < uint32(y+au) {
		goto e0
	}
	gS = au
e1:
	gT = y << 1
	if gT != 0 {
		goto e2
	}
e3:
	pq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = pq + y
e4:
	ad = 1
	goto o
ej:
	pa = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	pb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(pb) < uint32(gJ+bk) {
		goto e5
	}
	gK = gJ
e6:
	if bk != 0 {
		goto e7
	}
e8:
	pf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = pf + bk
	ad = 1
	goto o
e5:
	m.StepsLeft = b - 1
	pc = Fn1105(m, c8, bk)
	a = m.M
	b = m.StepsLeft
	if pc != 0 {
		pd = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gK = pd
		goto e6
	}
	ad = 0
	goto o
e7:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gI&64 != 0 {
		goto e9
	}
	gL = pa
fa:
	base.MemoryCopy(m, pe+gK, gL, bk)
	goto e8
e9:
	gL = ac + 8
	goto fa
eX:
	bS = ac + 8
	goto eY
fb:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	pi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(pi-au) < uint32(y) {
		goto fc
	}
	gN = au
fd:
	c9 = gN + y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	if uint32(c9) < uint32(au) {
		goto fb
	}
	if bS != 0 {
		goto fe
	}
	bT = 1
ff:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gO != 0 {
		goto fg
	}
	gP = 2
fh:
	gQ = au<<1 + gP
	if uint32(y) <= 15 {
		goto fi
	}
	m.StepsLeft = b - 1
	Fn315(m, bT, y, gQ, c9-au)
	a = m.M
	b = m.StepsLeft
	ad = 1
	goto o
fc:
	m.StepsLeft = b - 1
	pj = Fn1106(m, c8, y)
	a = m.M
	b = m.StepsLeft
	if pj != 0 {
		pk = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gN = pk
		goto fd
	}
	ad = 0
	goto o
fe:
	bT = bS
	goto ff
fg:
	gP = gO
	goto fh
fi:
	if y == 0 {
		goto fj
	}
	da = gQ
	db = bT
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	*(*uint16)(unsafe.Add(a, uint32(da))) = uint16(pl)
	gR = db + 1
	if uint32(gR) < uint32(bT+y) {
		da = da + 2
		db = gR
		goto fk
	}
	goto e4
fj:
	ad = 1
	goto o
e0:
	m.StepsLeft = b - 1
	pn = Fn1106(m, c8, y)
	a = m.M
	b = m.StepsLeft
	if pn != 0 {
		po = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gS = po
		goto e1
	}
	ad = 0
	goto o
e2:
	pp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, pp+gS<<1, bS, gT)
	goto e3
d8:
	gU = dc
	goto d9
fl:
	di = gU
	goto ah
aF:
	if ej == 0 {
		goto fm
	}
	ae = *(*int32)(unsafe.Add(a, uint32(cX)))
	de = e + 20
	pt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if pt != 1 {
		goto aJ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gW&1024 != 0 {
		goto fn
	}
	m.StepsLeft = b - 1
	pA = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if pA != 0 {
		goto aJ
	}
	af = 0
q:
	if af == 0 {
		ay = 0
		goto A
	}
fm:
	g8 = gV + 1
	if uint32(g8) < uint32(dd) {
		gV = g8
		ej = ej - 1
		goto ea
	}
	goto fl
aJ:
	pB = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if g0&64 != 0 {
		goto fo
	}
	bU = pB
fp:
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if g0&1024 != 0 {
		goto fq
	}
	pG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(pG) < uint32(z+av) {
		goto fr
	}
	g6 = av
fs:
	g7 = z << 1
	if g7 != 0 {
		goto ft
	}
fu:
	pK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = pK + z
fv:
	af = 1
	goto q
fn:
	pu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(pv) < uint32(gX+bl) {
		goto fw
	}
	gY = gX
fx:
	if bl != 0 {
		goto fy
	}
fz:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = pz + bl
	af = 1
	goto q
fw:
	m.StepsLeft = b - 1
	pw = Fn1105(m, de, bl)
	a = m.M
	b = m.StepsLeft
	if pw != 0 {
		px = *(*int32)(unsafe.Add(a, uint32(c)+16))
		gY = px
		goto fx
	}
	af = 0
	goto q
fy:
	py = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gW&64 != 0 {
		goto fA
	}
	gZ = pu
fB:
	base.MemoryCopy(m, py+gY, gZ, bl)
	goto fz
fA:
	gZ = ae + 8
	goto fB
fo:
	bU = ae + 8
	goto fp
fC:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	pC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(pC-av) < uint32(z) {
		goto fD
	}
	g1 = av
fE:
	df = g1 + z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
	if uint32(df) < uint32(av) {
		goto fC
	}
	if bU != 0 {
		goto fF
	}
	bV = 1
fG:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g2 != 0 {
		goto fH
	}
	g3 = 2
fI:
	g4 = av<<1 + g3
	if uint32(z) <= 15 {
		goto fJ
	}
	m.StepsLeft = b - 1
	Fn315(m, bV, z, g4, df-av)
	a = m.M
	b = m.StepsLeft
	af = 1
	goto q
fD:
	m.StepsLeft = b - 1
	pD = Fn1106(m, de, z)
	a = m.M
	b = m.StepsLeft
	if pD != 0 {
		pE = *(*int32)(unsafe.Add(a, uint32(c)+16))
		g1 = pE
		goto fE
	}
	af = 0
	goto q
fF:
	bV = bU
	goto fG
fH:
	g3 = g2
	goto fI
fJ:
	if z == 0 {
		goto fK
	}
	dg = g4
	dh = bV
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	*(*uint16)(unsafe.Add(a, uint32(dg))) = uint16(pF)
	g5 = dh + 1
	if uint32(g5) < uint32(bV+z) {
		dg = dg + 2
		dh = g5
		goto fL
	}
	goto fv
fK:
	af = 1
	goto q
fr:
	m.StepsLeft = b - 1
	pH = Fn1106(m, de, z)
	a = m.M
	b = m.StepsLeft
	if pH != 0 {
		pI = *(*int32)(unsafe.Add(a, uint32(c)+16))
		g6 = pI
		goto fs
	}
	af = 0
	goto q
ft:
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, pJ+g6<<1, bU, g7)
	goto fu
d6:
	hc = q + 8
	el = ek
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if pL != 0 {
		goto fN
	}
fO:
	m.StepsLeft = b - 1
	pN = Fn1160(m, l0, j, el, hc)
	a = m.M
	b = m.StepsLeft
	if pN == 0 {
		goto G
	}
	em = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if em&-17179869184 == -532575944704 {
		goto aK
	}
	if em&-4294967296 == -489626271744 {
		goto fP
	}
	p8 = m.G0
	l = p8 - 32
	m.G0 = l
	en = *(*int64)(unsafe.Add(a, uint32(hc)))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = en
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0 + 52
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = p9
	hq = l + 24
	if en&-4294967296 == -498216206336 {
		goto fQ
	}
	a0 = en
fR:
	a1 = a0 & -4294967296
	if a1 == -489626271744 {
		goto fS
	}
	if uint64(a0) <= 18446743536838639615 {
		goto fT
	}
	if a1 <= -493921239041 {
		goto fU
	}
	if a1 == -493921239040 {
		goto fV
	}
	if a1 != -485331304448 {
		goto aL
	}
	ht = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ht)
	a = m.M
	b = m.StepsLeft
	I = ht
d:
	qt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	qu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qu
	m.G0 = l + 32
	if I == 0 {
		goto G
	}
aK:
	kx = el + 1
	if h == kx {
		goto fW
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	dp = e + 20
	qv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if qv != 1 {
		goto aM
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hw&1024 != 0 {
		goto fX
	}
	m.StepsLeft = b - 1
	qC = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if qC != 0 {
		goto aM
	}
	ai = 0
r:
	if ai != 0 {
		el = kx
		goto fM
	}
G:
	qN = *(*int32)(unsafe.Add(a, uint32(q)))
	qO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qO
	ay = 0
	goto A
fW:
	qP = *(*int32)(unsafe.Add(a, uint32(q)))
	qQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hI = qQ
	hJ = qP
	goto d7
fN:
	m.StepsLeft = b - 1
	pM = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if pM == 0 {
		goto G
	}
	goto fO
fP:
	dj = base.I32_wrap_i64(em)
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if pO&16 == 0 {
		goto fY
	}
	S = dj
fZ:
	dk = e + 20
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if pQ != 1 {
		goto aN
	}
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if he&1024 != 0 {
		goto f0
	}
	m.StepsLeft = b - 1
	pX = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if pX != 0 {
		goto aN
	}
	ag = 0
s:
	if ag == 0 {
		goto G
	}
	goto aK
fY:
	pP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	hd = Fn5955(m, dj, pP)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		goto G
	}
	S = hd
	goto fZ
aN:
	pY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if hi&64 != 0 {
		goto f1
	}
	bW = pY
f2:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hi&1024 != 0 {
		goto f3
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(p3) < uint32(A+aw) {
		goto f4
	}
	ho = aw
f5:
	hp = A << 1
	if hp != 0 {
		goto f6
	}
f7:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p7 + A
f8:
	ag = 1
	goto s
f0:
	pR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(pS) < uint32(hf+bm) {
		goto f9
	}
	hg = hf
ga:
	if bm != 0 {
		goto gb
	}
gc:
	pW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = pW + bm
	ag = 1
	goto s
f9:
	m.StepsLeft = b - 1
	pT = Fn1105(m, dk, bm)
	a = m.M
	b = m.StepsLeft
	if pT != 0 {
		pU = *(*int32)(unsafe.Add(a, uint32(c)+16))
		hg = pU
		goto ga
	}
	ag = 0
	goto s
gb:
	pV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if he&64 != 0 {
		goto gd
	}
	hh = pR
ge:
	base.MemoryCopy(m, pV+hg, hh, bm)
	goto gc
gd:
	hh = S + 8
	goto ge
f1:
	bW = S + 8
	goto f2
gf:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(pZ-aw) < uint32(A) {
		goto gg
	}
	hj = aw
gh:
	dl = hj + A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dl
	if uint32(dl) < uint32(aw) {
		goto gf
	}
	if bW != 0 {
		goto gi
	}
	bX = 1
gj:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hk != 0 {
		goto gk
	}
	hl = 2
gl:
	hm = aw<<1 + hl
	if uint32(A) <= 15 {
		goto gm
	}
	m.StepsLeft = b - 1
	Fn315(m, bX, A, hm, dl-aw)
	a = m.M
	b = m.StepsLeft
	ag = 1
	goto s
gg:
	m.StepsLeft = b - 1
	p0 = Fn1106(m, dk, A)
	a = m.M
	b = m.StepsLeft
	if p0 != 0 {
		p1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		hj = p1
		goto gh
	}
	ag = 0
	goto s
gi:
	bX = bW
	goto gj
gk:
	hl = hk
	goto gl
gm:
	if A == 0 {
		goto gn
	}
	dm = hm
	dn = bX
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint16)(unsafe.Add(a, uint32(dm))) = uint16(p2)
	hn = dn + 1
	if uint32(hn) < uint32(bX+A) {
		dm = dm + 2
		dn = hn
		goto gp
	}
	goto f8
gn:
	ag = 1
	goto s
f4:
	m.StepsLeft = b - 1
	p4 = Fn1106(m, dk, A)
	a = m.M
	b = m.StepsLeft
	if p4 != 0 {
		p5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		ho = p5
		goto f5
	}
	ag = 0
	goto s
f6:
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, p6+ho<<1, bW, hp)
	goto f7
fQ:
	m.StepsLeft = b - 1
	qa = Fn6869(m, l0, 3, hq)
	a = m.M
	b = m.StepsLeft
	if qa != 0 {
		wm = *(*int64)(unsafe.Add(a, uint32(l)+24))
		a0 = wm
		goto fR
	}
	I = 0
	goto d
fS:
	do = base.I32_wrap_i64(a0)
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if qb&16 != 0 {
		hs = do
		goto aO
	}
	qc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	hr = Fn5955(m, do, qc)
	a = m.M
	b = m.StepsLeft
	if hr != 0 {
		hs = hr
		goto aO
	}
	I = 0
	goto d
aO:
	m.StepsLeft = b - 1
	qd = Fn1104(m, c, hs)
	a = m.M
	b = m.StepsLeft
	I = qd
	goto d
fT:
	m.StepsLeft = b - 1
	qe = Fn1798(m, hq, c)
	a = m.M
	b = m.StepsLeft
	I = qe
	goto d
aL:
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[0])))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+2112))
	m.StepsLeft = b - 1
	qs = Fn1104(m, c, qr)
	a = m.M
	b = m.StepsLeft
	I = qs
	goto d
fV:
	*(*uint32)(unsafe.Add(a, uint32(l)+12)) = uint32(a0)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 32
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ql
	m.StepsLeft = b - 1
	hu = Fn5390(m, l0, l+12, 10)
	a = m.M
	b = m.StepsLeft
	if hu != 0 {
		goto gq
	}
	hv = 0
gr:
	qn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qo
	I = hv
	goto d
gs:
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[0])))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+1300))
	m.StepsLeft = b - 1
	qk = Fn1104(m, c, qj)
	a = m.M
	b = m.StepsLeft
	I = qk
	goto d
gt:
	if base.I32_wrap_i64(a0) != 0 {
		goto gu
	}
	m.StepsLeft = b - 1
	qg = Fn1159(m, c, 8505038)
	a = m.M
	b = m.StepsLeft
	I = qg
	goto d
fU:
	if a1 == -532575944704 {
		goto gs
	}
	if a1 == -515396075520 {
		goto gt
	}
	goto aL
gu:
	m.StepsLeft = b - 1
	qf = Fn1158(m, c, 8500503)
	a = m.M
	b = m.StepsLeft
	I = qf
	goto d
gq:
	m.StepsLeft = b - 1
	qm = Fn1104(m, c, hu)
	a = m.M
	b = m.StepsLeft
	hv = qm
	goto gr
aM:
	qD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hA&64 != 0 {
		goto gv
	}
	bY = qD
gw:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if hA&1024 != 0 {
		goto gx
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(qI) < uint32(B+ax) {
		goto gy
	}
	hG = ax
gz:
	hH = B << 1
	if hH != 0 {
		goto gA
	}
gB:
	qM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qM + B
gC:
	ai = 1
	goto r
fX:
	qw = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if uint32(qx) < uint32(hx+bn) {
		goto gD
	}
	hy = hx
gE:
	if bn != 0 {
		goto gF
	}
gG:
	qB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qB + bn
	ai = 1
	goto r
gD:
	m.StepsLeft = b - 1
	qy = Fn1105(m, dp, bn)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		qz = *(*int32)(unsafe.Add(a, uint32(c)+16))
		hy = qz
		goto gE
	}
	ai = 0
	goto r
gF:
	qA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hw&64 != 0 {
		goto gH
	}
	hz = qw
gI:
	base.MemoryCopy(m, qA+hy, hz, bn)
	goto gG
gH:
	hz = ah + 8
	goto gI
gv:
	bY = ah + 8
	goto gw
gJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	qE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(qE-ax) < uint32(B) {
		goto gK
	}
	hB = ax
gL:
	dq = hB + B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dq
	if uint32(dq) < uint32(ax) {
		goto gJ
	}
	if bY != 0 {
		goto gM
	}
	bZ = 1
gN:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hC != 0 {
		goto gO
	}
	hD = 2
gP:
	hE = ax<<1 + hD
	if uint32(B) <= 15 {
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn315(m, bZ, B, hE, dq-ax)
	a = m.M
	b = m.StepsLeft
	ai = 1
	goto r
gK:
	m.StepsLeft = b - 1
	qF = Fn1106(m, dp, B)
	a = m.M
	b = m.StepsLeft
	if qF != 0 {
		qG = *(*int32)(unsafe.Add(a, uint32(c)+16))
		hB = qG
		goto gL
	}
	ai = 0
	goto r
gM:
	bZ = bY
	goto gN
gO:
	hD = hC
	goto gP
gQ:
	if B == 0 {
		goto gR
	}
	dr = hE
	ds = bZ
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(qH)
	hF = ds + 1
	if uint32(hF) < uint32(bZ+B) {
		dr = dr + 2
		ds = hF
		goto gS
	}
	goto gC
gR:
	ai = 1
	goto r
gy:
	m.StepsLeft = b - 1
	qJ = Fn1106(m, dp, B)
	a = m.M
	b = m.StepsLeft
	if qJ != 0 {
		qK = *(*int32)(unsafe.Add(a, uint32(c)+16))
		hG = qK
		goto gz
	}
	ai = 0
	goto r
gA:
	qL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, qL+hG<<1, bY, hH)
	goto gB
cd:
	du = dt + 8
	goto ce
cg:
	iV = 16
	d = e + iV
	tj = m.G0
	s = tj - iV
	m.G0 = s
	dO = *(*int32)(unsafe.Add(a, uint32(j)))
	iW = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(iW)))
	tk = *(*int32)(unsafe.Add(a, uint32(dP)))
	if tk != 25358736 {
		goto aj
	}
	tl = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dQ = tl - 16
	bs = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	if base.B2i32(bs != tm)|base.B2i32(h != base.I64_extend_i32_u(bs)) == 0 {
		goto gT
	}
gU:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+8)))
	if to&4 != 0 {
		goto aj
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if iX == 0 {
		cb = bs
		goto ak
	}
	iY = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	tp = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	tq = *(*int32)(unsafe.Add(a, uint32(tp+56)))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+36))
	if iX != tr {
		goto aj
	}
	ts = *(*int32)(unsafe.Add(a, uint32(iY)+1152))
	if ts == 0 {
		cb = bs
		goto ak
	}
aj:
	m.StepsLeft = b - 1
	tt = Fn1136(m, dO)
	a = m.M
	b = m.StepsLeft
	if tt != 0 {
		dZ = 0
		goto al
	}
	tu = *(*int32)(unsafe.Add(a, uint32(j)))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+12))
	tw = *(*int32)(unsafe.Add(a, uint32(tv-12)))
	cb = tw
ak:
	eu = base.I64_extend_i32_u(cb)
	if uint64(h) < uint64(eu) {
		goto gV
	}
	bA = eu
gW:
	if bA == 0 {
		goto gX
	}
	iZ = e + 20
	i0 = 0
	dR = i0
	dS = i0
	kC = bA
	ev = h - 1
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if tx == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	ty = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if ty != 0 {
		goto aP
	}
	G = 0
b:
	m.G0 = s + 16
	if G != 0 {
		goto I
	}
	t = 0
	goto a
cf:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	az = qS
	goto ch
t:
	al = 0
	goto l
ac:
	is = 1
	er = base.I64_extend_i32_u(dH)
	if h == er {
		al = is
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = -523986010112
	it = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = iu
	if uint64(er) < uint64(h) {
		goto gZ
	}
	iT = iu
	iU = it
g0:
	*(*int32)(unsafe.Add(a, uint32(iU))) = iT
	al = is
	goto l
ci:
	qX = *(*int32)(unsafe.Add(a, uint32(dx)))
	if qX&128 == 0 {
		b0 = bo
		goto ab
	}
	goto cj
am:
	if base.B2i32(h == 4294967295)|base.B2i32(bz != base.I64_extend_i32_u(aT))|base.B2i32(uint64(h) <= uint64(eo)) != 0 {
		dH = aT
		goto ac
	}
	dF = aT + 1
	dG = base.I32_wrap_i64(h)
	if uint32(dG) < uint32(dF) {
		goto g1
	}
	il = dG
g2:
	sb = az & 255
	im = e + 20
	in = aT
	eq = h - base.I64_extend_i32_u(dF)
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if sc == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	sd = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if sd != 0 {
		goto aQ
	}
	al = 0
	goto l
ck:
	bz = h
	goto cl
cm:
	aT = 0
	goto am
g4:
	aT = base.I32_wrap_i64(bz)
	goto am
az:
	ra = *(*int32)(unsafe.Add(a, uint32(j)))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+12))
	a2 = *(*int64)(unsafe.Add(a, uint32(rb+dz)))
	*(*int64)(unsafe.Add(a, uint32(r))) = a2
	if a2&-4294967296 == -489626271744 {
		goto g5
	}
	if uint64(a2) <= 18446743536838639615 {
		goto g6
	}
	kz = int64(uint64(a2+515396075520) >> 32)
	if 7 < uint64(kz) {
		goto D
	}
	switch base.I32_wrap_i64(kz) - 1 {
	case 0, 1, 2, 5:
		goto D
	case 3, 4, 6:
		aT = dy
		goto am
	default:
	}
	if base.I32_wrap_i64(a2) != 0 {
		goto g7
	}
	rM = 8505038
	ia = e + 20
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rN = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if rN == 1 {
		goto g8
	}
	rV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(rV-aS) <= 4 {
		goto g9
	}
	id = aS
ha:
	ie = id + 5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ie
	if uint32(aS) <= uint32(ie) {
		goto hb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if base.B2i32(ep == 0) == 0 {
		goto hc
	}
hd:
	kA = 1
	kB = ky - kA
	if kB != 0 {
		dy = dy + 1
		dz = dz + 8
		ky = kB
		ep = ep - kA
		goto cn
	}
	goto g4
g5:
	dA = base.I32_wrap_i64(a2)
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if rc&16 == 0 {
		goto he
	}
	T = dA
hf:
	dB = e + 20
	re = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if re != 1 {
		goto aR
	}
	hS = *(*int32)(unsafe.Add(a, uint32(T)))
	if hS&1024 != 0 {
		goto hg
	}
	m.StepsLeft = b - 1
	rl = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if rl != 0 {
		goto aR
	}
	aj = 0
u:
	if aj == 0 {
		goto t
	}
	goto D
he:
	rd = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	hR = Fn5955(m, dA, rd)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		goto t
	}
	T = hR
	goto hf
aR:
	rm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(T)))
	if hW&64 != 0 {
		goto hh
	}
	b1 = rm
hi:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hW&1024 != 0 {
		goto hj
	}
	rr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(rr) < uint32(C+aA) {
		goto hk
	}
	h2 = aA
hl:
	h3 = C << 1
	if h3 != 0 {
		goto hm
	}
hn:
	rv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = rv + C
ho:
	aj = 1
	goto u
hg:
	rf = *(*int32)(unsafe.Add(a, uint32(T)+8))
	rg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(rg) < uint32(hT+bp) {
		goto hp
	}
	hU = hT
hq:
	if bp != 0 {
		goto hr
	}
hs:
	rk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = rk + bp
	aj = 1
	goto u
hp:
	m.StepsLeft = b - 1
	rh = Fn1105(m, dB, bp)
	a = m.M
	b = m.StepsLeft
	if rh != 0 {
		ri = *(*int32)(unsafe.Add(a, uint32(f)+16))
		hU = ri
		goto hq
	}
	aj = 0
	goto u
hr:
	rj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hS&64 != 0 {
		goto ht
	}
	hV = rf
hu:
	base.MemoryCopy(m, rj+hU, hV, bp)
	goto hs
ht:
	hV = T + 8
	goto hu
hh:
	b1 = T + 8
	goto hi
hv:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	rn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(rn-aA) < uint32(C) {
		goto hw
	}
	hX = aA
hx:
	dC = hX + C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dC
	if uint32(dC) < uint32(aA) {
		goto hv
	}
	if b1 != 0 {
		goto hy
	}
	b2 = 1
hz:
	hY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hY != 0 {
		goto hA
	}
	hZ = 2
hB:
	h0 = aA<<1 + hZ
	if uint32(C) <= 15 {
		goto hC
	}
	m.StepsLeft = b - 1
	Fn315(m, b2, C, h0, dC-aA)
	a = m.M
	b = m.StepsLeft
	aj = 1
	goto u
hw:
	m.StepsLeft = b - 1
	ro = Fn1106(m, dB, C)
	a = m.M
	b = m.StepsLeft
	if ro != 0 {
		rp = *(*int32)(unsafe.Add(a, uint32(f)+16))
		hX = rp
		goto hx
	}
	aj = 0
	goto u
hy:
	b2 = b1
	goto hz
hA:
	hZ = hY
	goto hB
hC:
	if C == 0 {
		goto hD
	}
	dD = h0
	dE = b2
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(rq)
	h1 = dE + 1
	if uint32(h1) < uint32(b2+C) {
		dD = dD + 2
		dE = h1
		goto hE
	}
	goto ho
hD:
	aj = 1
	goto u
hk:
	m.StepsLeft = b - 1
	rs = Fn1106(m, dB, C)
	a = m.M
	b = m.StepsLeft
	if rs != 0 {
		rt = *(*int32)(unsafe.Add(a, uint32(f)+16))
		h2 = rt
		goto hl
	}
	aj = 0
	goto u
hm:
	ru = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ru+h2<<1, b1, h3)
	goto hn
g6:
	m.StepsLeft = b - 1
	rw = Fn1798(m, r, f)
	a = m.M
	b = m.StepsLeft
	if rw == 0 {
		goto t
	}
	goto D
g7:
	rx = 8500503
	h4 = e + 20
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ry = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if ry == 1 {
		goto hF
	}
	rF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(rF-aR) <= 3 {
		goto hG
	}
	h6 = aR
hH:
	h7 = h6 + 4
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h7
	if uint32(aR) <= uint32(h7) {
		goto hI
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if b4 != 0 {
		goto D
	}
	goto t
hF:
	rz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(rz) < uint32(aR+4) {
		goto hJ
	}
	h5 = aR
hK:
	rC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	rD = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(h5+rC))) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = rE + 4
	b4 = 1
	goto P
hJ:
	m.StepsLeft = b - 1
	rA = Fn1105(m, h4, 4)
	a = m.M
	b = m.StepsLeft
	if rA != 0 {
		rB = *(*int32)(unsafe.Add(a, uint32(f)+16))
		h5 = rB
		goto hK
	}
	b4 = 0
	goto P
hG:
	m.StepsLeft = b - 1
	rG = Fn1106(m, h4, 4)
	a = m.M
	b = m.StepsLeft
	if rG != 0 {
		rH = *(*int32)(unsafe.Add(a, uint32(f)+16))
		h6 = rH
		goto hH
	}
	b4 = 0
	goto P
hI:
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h8 != 0 {
		goto hL
	}
	h9 = 2
hM:
	b3 = aR<<1 + h9
	rI = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(rI)
	rJ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(b3)+2)) = uint16(rJ)
	rK = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(b3)+4)) = uint16(rK)
	rL = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(b3)+6)) = uint16(rL)
	b4 = 1
	goto P
hL:
	h9 = h8
	goto hM
Q:
	if b5 == 0 {
		goto t
	}
	goto D
g8:
	rO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(rO) < uint32(aS+5) {
		goto hN
	}
	ib = aS
hO:
	rR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ic = ib + rR
	rS = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(ic)+4)) = uint8(rS)
	rT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ic))) = rT
	rU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = rU + 5
	b5 = 1
	goto Q
hN:
	m.StepsLeft = b - 1
	rP = Fn1105(m, ia, 5)
	a = m.M
	b = m.StepsLeft
	if rP != 0 {
		rQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
		ib = rQ
		goto hO
	}
	b5 = 0
	goto Q
g9:
	m.StepsLeft = b - 1
	rW = Fn1106(m, ia, 5)
	a = m.M
	b = m.StepsLeft
	if rW != 0 {
		rX = *(*int32)(unsafe.Add(a, uint32(f)+16))
		id = rX
		goto ha
	}
	b5 = 0
	goto Q
hb:
	ig = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ig != 0 {
		goto hP
	}
	ih = 2
hQ:
	bq = aS<<1 + ih
	rY = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(rY)
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(bq)+2)) = uint16(rZ)
	r0 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(bq)+4)) = uint16(r0)
	r1 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(bq)+6)) = uint16(r1)
	r2 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(bq)+8)) = uint16(r2)
	b5 = 1
	goto Q
hP:
	ih = ig
	goto hQ
hc:
	ii = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if r3 == 1 {
		goto hR
	}
	if b6 == ii {
		goto hS
	}
	ik = b6
hT:
	r9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint16)(unsafe.Add(a, uint32(r9+ik<<1))) = uint16(q7)
hU:
	sa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = sa + 1
	goto hd
hR:
	if b6 == ii {
		goto hV
	}
	ij = b6
hW:
	r6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ij+r6))) = uint8(az)
	goto hU
hV:
	m.StepsLeft = b - 1
	r4 = Fn1105(m, hP, 1)
	a = m.M
	b = m.StepsLeft
	if r4 == 0 {
		goto t
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ij = r5
	goto hW
hS:
	m.StepsLeft = b - 1
	r7 = Fn1106(m, hP, 1)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		goto t
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ik = r8
	goto hT
g1:
	il = dF
	goto g2
hX:
	dH = il
	goto ac
aQ:
	if base.B2i32(eq == 0) == 0 {
		goto hY
	}
hZ:
	ir = in + 1
	if uint32(ir) < uint32(dG) {
		in = ir
		eq = eq - 1
		goto g3
	}
	goto hX
hY:
	io = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	se = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if se == 1 {
		goto h0
	}
	if b7 == io {
		goto h1
	}
	iq = b7
h2:
	sk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint16)(unsafe.Add(a, uint32(sk+iq<<1))) = uint16(sb)
h3:
	sl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = sl + 1
	goto hZ
h0:
	if b7 == io {
		goto h4
	}
	ip = b7
h5:
	sh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ip+sh))) = uint8(az)
	goto h3
h4:
	m.StepsLeft = b - 1
	sf = Fn1105(m, im, 1)
	a = m.M
	b = m.StepsLeft
	if sf != 0 {
		sg = *(*int32)(unsafe.Add(a, uint32(f)+16))
		ip = sg
		goto h5
	}
	al = 0
	goto l
h1:
	m.StepsLeft = b - 1
	si = Fn1106(m, im, 1)
	a = m.M
	b = m.StepsLeft
	if si != 0 {
		sj = *(*int32)(unsafe.Add(a, uint32(f)+16))
		iq = sj
		goto h2
	}
	al = 0
	goto l
gZ:
	iv = r + 8
	sm = az & 255
	iw = e + 20
	cp = er
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if sn != 0 {
		goto h7
	}
h8:
	m.StepsLeft = b - 1
	sp = Fn1160(m, l0, j, cp, iv)
	a = m.M
	b = m.StepsLeft
	if sp == 0 {
		goto v
	}
	es = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if es&-17179869184 == -532575944704 {
		goto aS
	}
	if es&-4294967296 == -489626271744 {
		goto h9
	}
	sK = m.G0
	n = sK - 32
	m.G0 = n
	et = *(*int64)(unsafe.Add(a, uint32(iv)))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = et
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l0 + 52
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = sL
	iK = n + 24
	if et&-4294967296 == -498216206336 {
		goto ia
	}
	a3 = et
ib:
	a4 = a3 & -4294967296
	if a4 == -489626271744 {
		goto ic
	}
	if uint64(a3) <= 18446743536838639615 {
		goto id
	}
	if a4 <= -493921239041 {
		goto ie
	}
	if a4 == -493921239040 {
		goto ig
	}
	if a4 != -485331304448 {
		goto aT
	}
	iN = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, iN)
	a = m.M
	b = m.StepsLeft
	J = iN
e:
	s5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s6
	m.G0 = n + 32
	if J == 0 {
		goto v
	}
aS:
	if cp == h-1 {
		goto ih
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if s7 == 1 {
		goto ii
	}
	if ca == iQ {
		goto ij
	}
	iS = ca
ik:
	td = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint16)(unsafe.Add(a, uint32(td+iS<<1))) = uint16(sm)
il:
	te = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = te + 1
	cp = cp + 1
	goto h6
ih:
	th = *(*int32)(unsafe.Add(a, uint32(r)))
	ti = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iT = ti
	iU = th
	goto g0
im:
	tf = *(*int32)(unsafe.Add(a, uint32(r)))
	tg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(tf))) = tg
	al = 0
	goto l
v:
	goto im
h7:
	m.StepsLeft = b - 1
	so = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if so == 0 {
		goto v
	}
	goto h8
h9:
	dI = base.I32_wrap_i64(es)
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if sq&16 == 0 {
		goto in
	}
	U = dI
io:
	dJ = e + 20
	ss = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if ss != 1 {
		goto aU
	}
	iy = *(*int32)(unsafe.Add(a, uint32(U)))
	if iy&1024 != 0 {
		goto ip
	}
	m.StepsLeft = b - 1
	sz = Fn5134(m, f)
	a = m.M
	b = m.StepsLeft
	if sz != 0 {
		goto aU
	}
	ak = 0
w:
	if ak == 0 {
		goto v
	}
	goto aS
in:
	sr = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	ix = Fn5955(m, dI, sr)
	a = m.M
	b = m.StepsLeft
	if ix == 0 {
		goto v
	}
	U = ix
	goto io
aU:
	sA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(U)))
	if iC&64 != 0 {
		goto iq
	}
	b8 = sA
ir:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if iC&1024 != 0 {
		goto is
	}
	sF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(sF) < uint32(D+aB) {
		goto it
	}
	iI = aB
iu:
	iJ = D << 1
	if iJ != 0 {
		goto iv
	}
iw:
	sJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = sJ + D
ix:
	ak = 1
	goto w
ip:
	st = *(*int32)(unsafe.Add(a, uint32(U)+8))
	su = *(*int32)(unsafe.Add(a, uint32(f)+20))
	iz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	br = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(su) < uint32(iz+br) {
		goto iy
	}
	iA = iz
iz:
	if br != 0 {
		goto iA
	}
iB:
	sy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = sy + br
	ak = 1
	goto w
iy:
	m.StepsLeft = b - 1
	sv = Fn1105(m, dJ, br)
	a = m.M
	b = m.StepsLeft
	if sv != 0 {
		sw = *(*int32)(unsafe.Add(a, uint32(f)+16))
		iA = sw
		goto iz
	}
	ak = 0
	goto w
iA:
	sx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if iy&64 != 0 {
		goto iC
	}
	iB = st
iD:
	base.MemoryCopy(m, sx+iA, iB, br)
	goto iB
iC:
	iB = U + 8
	goto iD
iq:
	b8 = U + 8
	goto ir
iE:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
is:
	sB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(sB-aB) < uint32(D) {
		goto iF
	}
	iD = aB
iG:
	dK = iD + D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dK
	if uint32(dK) < uint32(aB) {
		goto iE
	}
	if b8 != 0 {
		goto iH
	}
	b9 = 1
iI:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if iE != 0 {
		goto iJ
	}
	iF = 2
iK:
	iG = aB<<1 + iF
	if uint32(D) <= 15 {
		goto iL
	}
	m.StepsLeft = b - 1
	Fn315(m, b9, D, iG, dK-aB)
	a = m.M
	b = m.StepsLeft
	ak = 1
	goto w
iF:
	m.StepsLeft = b - 1
	sC = Fn1106(m, dJ, D)
	a = m.M
	b = m.StepsLeft
	if sC != 0 {
		sD = *(*int32)(unsafe.Add(a, uint32(f)+16))
		iD = sD
		goto iG
	}
	ak = 0
	goto w
iH:
	b9 = b8
	goto iI
iJ:
	iF = iE
	goto iK
iL:
	if D == 0 {
		goto iM
	}
	dL = iG
	dM = b9
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	*(*uint16)(unsafe.Add(a, uint32(dL))) = uint16(sE)
	iH = dM + 1
	if uint32(iH) < uint32(b9+D) {
		dL = dL + 2
		dM = iH
		goto iN
	}
	goto ix
iM:
	ak = 1
	goto w
it:
	m.StepsLeft = b - 1
	sG = Fn1106(m, dJ, D)
	a = m.M
	b = m.StepsLeft
	if sG != 0 {
		sH = *(*int32)(unsafe.Add(a, uint32(f)+16))
		iI = sH
		goto iu
	}
	ak = 0
	goto w
iv:
	sI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, sI+iI<<1, b8, iJ)
	goto iw
ia:
	m.StepsLeft = b - 1
	sM = Fn6869(m, l0, 3, iK)
	a = m.M
	b = m.StepsLeft
	if sM != 0 {
		wn = *(*int64)(unsafe.Add(a, uint32(n)+24))
		a3 = wn
		goto ib
	}
	J = 0
	goto e
ic:
	dN = base.I32_wrap_i64(a3)
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if sN&16 != 0 {
		iM = dN
		goto aV
	}
	sO = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	iL = Fn5955(m, dN, sO)
	a = m.M
	b = m.StepsLeft
	if iL != 0 {
		iM = iL
		goto aV
	}
	J = 0
	goto e
aV:
	m.StepsLeft = b - 1
	sP = Fn1104(m, f, iM)
	a = m.M
	b = m.StepsLeft
	J = sP
	goto e
id:
	m.StepsLeft = b - 1
	sQ = Fn1798(m, iK, f)
	a = m.M
	b = m.StepsLeft
	J = sQ
	goto e
aT:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[0])))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+2112))
	m.StepsLeft = b - 1
	s4 = Fn1104(m, f, s3)
	a = m.M
	b = m.StepsLeft
	J = s4
	goto e
ig:
	*(*uint32)(unsafe.Add(a, uint32(n)+12)) = uint32(a3)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0 + 32
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = sX
	m.StepsLeft = b - 1
	iO = Fn5390(m, l0, n+12, 10)
	a = m.M
	b = m.StepsLeft
	if iO != 0 {
		goto iO
	}
	iP = 0
iP:
	sZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s0
	J = iP
	goto e
iQ:
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[0])))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+1300))
	m.StepsLeft = b - 1
	sW = Fn1104(m, f, sV)
	a = m.M
	b = m.StepsLeft
	J = sW
	goto e
iR:
	if base.I32_wrap_i64(a3) != 0 {
		goto iS
	}
	m.StepsLeft = b - 1
	sS = Fn1159(m, f, 8505038)
	a = m.M
	b = m.StepsLeft
	J = sS
	goto e
ie:
	if a4 == -532575944704 {
		goto iQ
	}
	if a4 == -515396075520 {
		goto iR
	}
	goto aT
iS:
	m.StepsLeft = b - 1
	sR = Fn1158(m, f, 8500503)
	a = m.M
	b = m.StepsLeft
	J = sR
	goto e
iO:
	m.StepsLeft = b - 1
	sY = Fn1104(m, f, iO)
	a = m.M
	b = m.StepsLeft
	iP = sY
	goto iP
ii:
	if ca == iQ {
		goto iT
	}
	iR = ca
iU:
	ta = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(iR+ta))) = uint8(az)
	goto il
iT:
	m.StepsLeft = b - 1
	s8 = Fn1105(m, iw, 1)
	a = m.M
	b = m.StepsLeft
	if s8 == 0 {
		goto v
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iR = s9
	goto iU
ij:
	m.StepsLeft = b - 1
	tb = Fn1106(m, iw, 1)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		goto v
	}
	tc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iS = tc
	goto ik
i:
	G = 0
	goto b
al:
	jG = 1
	ey = base.I64_extend_i32_u(dZ)
	if h == ey {
		G = jG
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = -523986010112
	jH = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = jI
	if uint64(ey) < uint64(h) {
		goto iV
	}
	j8 = jI
	j9 = jH
iW:
	*(*int32)(unsafe.Add(a, uint32(j9))) = j8
	G = jG
	goto b
gT:
	tn = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if tn&128 == 0 {
		cb = bs
		goto ak
	}
	goto gU
an:
	if base.B2i32(h == 4294967295)|base.B2i32(bA != base.I64_extend_i32_u(aD))|base.B2i32(uint64(h) <= uint64(eu)) != 0 {
		dZ = aD
		goto al
	}
	ch = aD + 1
	ci = base.I32_wrap_i64(h)
	if uint32(ci) < uint32(ch) {
		goto iX
	}
	jv = ci
iY:
	dY = e + 20
	if 256 <= uint32(u&65535) {
		goto iZ
	}
	jB = aD
	ex = h - base.I64_extend_i32_u(ch)
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if uM == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	uN = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if uN != 0 {
		goto aW
	}
	G = 0
	goto b
gV:
	bA = h
	goto gW
gX:
	aD = 0
	goto an
i1:
	aD = base.I32_wrap_i64(bA)
	goto an
aP:
	tz = *(*int32)(unsafe.Add(a, uint32(j)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+12))
	a5 = *(*int64)(unsafe.Add(a, uint32(tA+dS)))
	*(*int64)(unsafe.Add(a, uint32(s))) = a5
	if a5&-4294967296 == -489626271744 {
		goto i2
	}
	if uint64(a5) <= 18446743536838639615 {
		goto i3
	}
	kD = int64(uint64(a5+515396075520) >> 32)
	if 7 < uint64(kD) {
		goto E
	}
	switch base.I32_wrap_i64(kD) - 1 {
	case 0, 1, 2, 5:
		goto E
	case 3, 4, 6:
		aD = dR
		goto an
	default:
	}
	if base.I32_wrap_i64(a5) != 0 {
		goto i4
	}
	ub = 8505038
	jk = e + 20
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uc = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if uc == 1 {
		goto i5
	}
	uk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(uk-aV) <= 4 {
		goto i6
	}
	jn = aV
i7:
	jo = jn + 5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jo
	if uint32(aV) <= uint32(jo) {
		goto i8
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if base.B2i32(ev == 0) == 0 {
		goto i9
	}
ja:
	kE = 1
	kF = kC - kE
	if kF != 0 {
		dR = dR + 1
		dS = dS + 8
		kC = kF
		ev = ev - kE
		goto gY
	}
	goto i1
i2:
	dT = base.I32_wrap_i64(a5)
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if tB&16 == 0 {
		goto jb
	}
	V = dT
jc:
	dU = e + 20
	tD = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if tD != 1 {
		goto aX
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if i2&1024 != 0 {
		goto jd
	}
	m.StepsLeft = b - 1
	tK = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if tK != 0 {
		goto aX
	}
	am = 0
x:
	if am == 0 {
		goto i
	}
	goto E
jb:
	tC = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	i1 = Fn5955(m, dT, tC)
	a = m.M
	b = m.StepsLeft
	if i1 == 0 {
		goto i
	}
	V = i1
	goto jc
aX:
	tL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if i6&64 != 0 {
		goto je
	}
	cc = tL
jf:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if i6&1024 != 0 {
		goto jg
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(tQ) < uint32(E+aC) {
		goto jh
	}
	jc = aC
ji:
	jd = E << 1
	if jd != 0 {
		goto jj
	}
jk:
	tU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = tU + E
jl:
	am = 1
	goto x
jd:
	tE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	tF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(tF) < uint32(i3+bt) {
		goto jm
	}
	i4 = i3
jn:
	if bt != 0 {
		goto jo
	}
jp:
	tJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = tJ + bt
	am = 1
	goto x
jm:
	m.StepsLeft = b - 1
	tG = Fn1105(m, dU, bt)
	a = m.M
	b = m.StepsLeft
	if tG != 0 {
		tH = *(*int32)(unsafe.Add(a, uint32(d)+16))
		i4 = tH
		goto jn
	}
	am = 0
	goto x
jo:
	tI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i2&64 != 0 {
		goto jq
	}
	i5 = tE
jr:
	base.MemoryCopy(m, tI+i4, i5, bt)
	goto jp
jq:
	i5 = V + 8
	goto jr
je:
	cc = V + 8
	goto jf
js:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
jg:
	tM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(tM-aC) < uint32(E) {
		goto jt
	}
	i7 = aC
ju:
	dV = i7 + E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dV
	if uint32(dV) < uint32(aC) {
		goto js
	}
	if cc != 0 {
		goto jv
	}
	cd = 1
jw:
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i8 != 0 {
		goto jx
	}
	i9 = 2
jy:
	ja = aC<<1 + i9
	if uint32(E) <= 15 {
		goto jz
	}
	m.StepsLeft = b - 1
	Fn315(m, cd, E, ja, dV-aC)
	a = m.M
	b = m.StepsLeft
	am = 1
	goto x
jt:
	m.StepsLeft = b - 1
	tN = Fn1106(m, dU, E)
	a = m.M
	b = m.StepsLeft
	if tN != 0 {
		tO = *(*int32)(unsafe.Add(a, uint32(d)+16))
		i7 = tO
		goto ju
	}
	am = 0
	goto x
jv:
	cd = cc
	goto jw
jx:
	i9 = i8
	goto jy
jz:
	if E == 0 {
		goto jA
	}
	dW = ja
	dX = cd
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	*(*uint16)(unsafe.Add(a, uint32(dW))) = uint16(tP)
	jb = dX + 1
	if uint32(jb) < uint32(cd+E) {
		dW = dW + 2
		dX = jb
		goto jB
	}
	goto jl
jA:
	am = 1
	goto x
jh:
	m.StepsLeft = b - 1
	tR = Fn1106(m, dU, E)
	a = m.M
	b = m.StepsLeft
	if tR != 0 {
		tS = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jc = tS
		goto ji
	}
	am = 0
	goto x
jj:
	tT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, tT+jc<<1, cc, jd)
	goto jk
i3:
	m.StepsLeft = b - 1
	tV = Fn1798(m, s, d)
	a = m.M
	b = m.StepsLeft
	if tV == 0 {
		goto i
	}
	goto E
i4:
	tW = 8500503
	je = e + 20
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if tX == 1 {
		goto jC
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(t4-aU) <= 3 {
		goto jD
	}
	jg = aU
jE:
	jh = jg + 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jh
	if uint32(aU) <= uint32(jh) {
		goto jF
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if cf != 0 {
		goto E
	}
	goto i
jC:
	tY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(tY) < uint32(aU+4) {
		goto jG
	}
	jf = aU
jH:
	t1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t2 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(jf+t1))) = t2
	t3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t3 + 4
	cf = 1
	goto R
jG:
	m.StepsLeft = b - 1
	tZ = Fn1105(m, je, 4)
	a = m.M
	b = m.StepsLeft
	if tZ != 0 {
		t0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jf = t0
		goto jH
	}
	cf = 0
	goto R
jD:
	m.StepsLeft = b - 1
	t5 = Fn1106(m, je, 4)
	a = m.M
	b = m.StepsLeft
	if t5 != 0 {
		t6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jg = t6
		goto jE
	}
	cf = 0
	goto R
jF:
	ji = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ji != 0 {
		goto jI
	}
	jj = 2
jJ:
	ce = aU<<1 + jj
	t7 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(t7)
	t8 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(ce)+2)) = uint16(t8)
	t9 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(ce)+4)) = uint16(t9)
	ua = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(ce)+6)) = uint16(ua)
	cf = 1
	goto R
jI:
	jj = ji
	goto jJ
S:
	if cg == 0 {
		goto i
	}
	goto E
i5:
	ud = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ud) < uint32(aV+5) {
		goto jK
	}
	jl = aV
jL:
	ug = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jm = jl + ug
	uh = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(jm)+4)) = uint8(uh)
	ui = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(jm))) = ui
	uj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = uj + 5
	cg = 1
	goto S
jK:
	m.StepsLeft = b - 1
	ue = Fn1105(m, jk, 5)
	a = m.M
	b = m.StepsLeft
	if ue != 0 {
		uf = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jl = uf
		goto jL
	}
	cg = 0
	goto S
i6:
	m.StepsLeft = b - 1
	ul = Fn1106(m, jk, 5)
	a = m.M
	b = m.StepsLeft
	if ul != 0 {
		um = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jn = um
		goto i7
	}
	cg = 0
	goto S
i8:
	jp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jp != 0 {
		goto jM
	}
	jq = 2
jN:
	bu = aV<<1 + jq
	un = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(un)
	uo = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+2)) = uint16(uo)
	up = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+4)) = uint16(up)
	uq = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+6)) = uint16(uq)
	ur = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(bu)+8)) = uint16(ur)
	cg = 1
	goto S
jM:
	jq = jp
	goto jN
i9:
	us = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if us == 1 {
		goto jO
	}
jP:
	jt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if jt == uy {
		goto jQ
	}
	ju = jt
jR:
	uB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(uB+ju<<1))) = uint16(u)
jS:
	uC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = uC + 1
	goto ja
jO:
	if base.B2i32(255 < uint32(u&65535)) == 0 {
		goto jT
	}
	m.StepsLeft = b - 1
	ux = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if ux == 0 {
		goto i
	}
	goto jP
jT:
	jr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ut = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if jr == ut {
		goto jU
	}
	js = jr
jV:
	uw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(js+uw))) = uint8(u)
	goto jS
jU:
	m.StepsLeft = b - 1
	uu = Fn1105(m, iZ, 1)
	a = m.M
	b = m.StepsLeft
	if uu == 0 {
		goto i
	}
	uv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	js = uv
	goto jV
jQ:
	m.StepsLeft = b - 1
	uz = Fn1106(m, iZ, 1)
	a = m.M
	b = m.StepsLeft
	if uz == 0 {
		goto i
	}
	uA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ju = uA
	goto jR
iX:
	jv = ch
	goto iY
aY:
	dZ = jv
	goto al
iZ:
	jw = aD
	ew = h - base.I64_extend_i32_u(ch)
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if uD == 0 {
		goto jX
	}
	m.StepsLeft = b - 1
	uE = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if uE == 0 {
		G = 0
		goto b
	}
jX:
	if base.B2i32(ew == 0) == 0 {
		goto jY
	}
jZ:
	jA = jw + 1
	if uint32(jA) < uint32(ci) {
		jw = jA
		ew = ew - 1
		goto jW
	}
	goto aY
jY:
	uF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if uF != 1 {
		goto j0
	}
	m.StepsLeft = b - 1
	uG = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if uG == 0 {
		G = 0
		goto b
	}
j0:
	jx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if jx == uH {
		goto j1
	}
	jy = jx
j2:
	uK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jz = 1
	*(*uint16)(unsafe.Add(a, uint32(uK+jy<<(uint(jz)%32)))) = uint16(u)
	uL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = uL + jz
	goto jZ
j1:
	m.StepsLeft = b - 1
	uI = Fn1106(m, dY, 1)
	a = m.M
	b = m.StepsLeft
	if uI != 0 {
		uJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jy = uJ
		goto j2
	}
	G = 0
	goto b
aW:
	if base.B2i32(ex == 0) == 0 {
		goto j3
	}
j4:
	jF = jB + 1
	if uint32(jF) < uint32(ci) {
		jB = jF
		ex = ex - 1
		goto i0
	}
	goto aY
j3:
	jC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uO = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if uO == 1 {
		goto j5
	}
	if cj == jC {
		goto j6
	}
	jD = cj
j7:
	uS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(uS+jD<<1))) = uint16(u)
j8:
	uV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = uV + 1
	goto j4
aZ:
	uU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(uU+jE))) = uint8(u)
	goto j8
j9:
	uT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jE = uT
	goto aZ
j5:
	if cj != jC {
		jE = cj
		goto aZ
	}
	m.StepsLeft = b - 1
	uP = Fn1105(m, dY, 1)
	a = m.M
	b = m.StepsLeft
	if uP != 0 {
		goto j9
	}
	G = 0
	goto b
j6:
	m.StepsLeft = b - 1
	uQ = Fn1106(m, dY, 1)
	a = m.M
	b = m.StepsLeft
	if uQ != 0 {
		uR = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jD = uR
		goto j7
	}
	G = 0
	goto b
iV:
	jJ = s + 8
	jK = e + 20
	cq = ey
ka:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if uW != 0 {
		goto kb
	}
kc:
	m.StepsLeft = b - 1
	uY = Fn1160(m, l0, j, cq, jJ)
	a = m.M
	b = m.StepsLeft
	if uY == 0 {
		goto j
	}
	ez = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if ez&-17179869184 == -532575944704 {
		goto a0
	}
	if ez&-4294967296 == -489626271744 {
		goto kd
	}
	vj = m.G0
	o = vj - 32
	m.G0 = o
	eA = *(*int64)(unsafe.Add(a, uint32(jJ)))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eA
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l0 + 52
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = vk
	jY = o + 24
	if eA&-4294967296 == -498216206336 {
		goto ke
	}
	a6 = eA
kf:
	a7 = a6 & -4294967296
	if a7 == -489626271744 {
		goto kg
	}
	if uint64(a6) <= 18446743536838639615 {
		goto kh
	}
	if a7 <= -493921239041 {
		goto ki
	}
	if a7 == -493921239040 {
		goto kj
	}
	if a7 != -485331304448 {
		goto a1
	}
	j1 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, j1)
	a = m.M
	b = m.StepsLeft
	K = j1
f:
	vE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	vF = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vF
	m.G0 = o + 32
	if K == 0 {
		goto j
	}
a0:
	if cq == h-1 {
		goto kk
	}
	vG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if vG == 1 {
		goto kl
	}
km:
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	vM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if j6 == vM {
		goto kn
	}
	j7 = j6
ko:
	vP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(vP+j7<<1))) = uint16(u)
kp:
	vQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = vQ + 1
	cq = cq + 1
	goto ka
kk:
	vT = *(*int32)(unsafe.Add(a, uint32(s)))
	vU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j8 = vU
	j9 = vT
	goto iW
kq:
	vR = *(*int32)(unsafe.Add(a, uint32(s)))
	vS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vS
	G = 0
	goto b
j:
	goto kq
kb:
	m.StepsLeft = b - 1
	uX = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if uX == 0 {
		goto j
	}
	goto kc
kd:
	d0 = base.I32_wrap_i64(ez)
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if uZ&16 == 0 {
		goto kr
	}
	W = d0
ks:
	d1 = e + 20
	u1 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if u1 != 1 {
		goto a2
	}
	jM = *(*int32)(unsafe.Add(a, uint32(W)))
	if jM&1024 != 0 {
		goto kt
	}
	m.StepsLeft = b - 1
	u8 = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if u8 != 0 {
		goto a2
	}
	an = 0
y:
	if an == 0 {
		goto j
	}
	goto a0
kr:
	u0 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	jL = Fn5955(m, d0, u0)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		goto j
	}
	W = jL
	goto ks
a2:
	u9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if jQ&64 != 0 {
		goto ku
	}
	ck = u9
kv:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if jQ&1024 != 0 {
		goto kw
	}
	ve = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ve) < uint32(F+aE) {
		goto kx
	}
	jW = aE
ky:
	jX = F << 1
	if jX != 0 {
		goto kz
	}
kA:
	vi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = vi + F
kB:
	an = 1
	goto y
kt:
	u2 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	u3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(u3) < uint32(jN+bv) {
		goto kC
	}
	jO = jN
kD:
	if bv != 0 {
		goto kE
	}
kF:
	u7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u7 + bv
	an = 1
	goto y
kC:
	m.StepsLeft = b - 1
	u4 = Fn1105(m, d1, bv)
	a = m.M
	b = m.StepsLeft
	if u4 != 0 {
		u5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jO = u5
		goto kD
	}
	an = 0
	goto y
kE:
	u6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jM&64 != 0 {
		goto kG
	}
	jP = u2
kH:
	base.MemoryCopy(m, u6+jO, jP, bv)
	goto kF
kG:
	jP = W + 8
	goto kH
ku:
	ck = W + 8
	goto kv
kI:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
kw:
	va = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(va-aE) < uint32(F) {
		goto kJ
	}
	jR = aE
kK:
	d2 = jR + F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d2
	if uint32(d2) < uint32(aE) {
		goto kI
	}
	if ck != 0 {
		goto kL
	}
	cl = 1
kM:
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jS != 0 {
		goto kN
	}
	jT = 2
kO:
	jU = aE<<1 + jT
	if uint32(F) <= 15 {
		goto kP
	}
	m.StepsLeft = b - 1
	Fn315(m, cl, F, jU, d2-aE)
	a = m.M
	b = m.StepsLeft
	an = 1
	goto y
kJ:
	m.StepsLeft = b - 1
	vb = Fn1106(m, d1, F)
	a = m.M
	b = m.StepsLeft
	if vb != 0 {
		vc = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jR = vc
		goto kK
	}
	an = 0
	goto y
kL:
	cl = ck
	goto kM
kN:
	jT = jS
	goto kO
kP:
	if F == 0 {
		goto kQ
	}
	d3 = jU
	d4 = cl
kR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(vd)
	jV = d4 + 1
	if uint32(jV) < uint32(cl+F) {
		d3 = d3 + 2
		d4 = jV
		goto kR
	}
	goto kB
kQ:
	an = 1
	goto y
kx:
	m.StepsLeft = b - 1
	vf = Fn1106(m, d1, F)
	a = m.M
	b = m.StepsLeft
	if vf != 0 {
		vg = *(*int32)(unsafe.Add(a, uint32(d)+16))
		jW = vg
		goto ky
	}
	an = 0
	goto y
kz:
	vh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, vh+jW<<1, ck, jX)
	goto kA
ke:
	m.StepsLeft = b - 1
	vl = Fn6869(m, l0, 3, jY)
	a = m.M
	b = m.StepsLeft
	if vl != 0 {
		wo = *(*int64)(unsafe.Add(a, uint32(o)+24))
		a6 = wo
		goto kf
	}
	K = 0
	goto f
kg:
	d5 = base.I32_wrap_i64(a6)
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if vm&16 != 0 {
		j0 = d5
		goto a3
	}
	vn = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	jZ = Fn5955(m, d5, vn)
	a = m.M
	b = m.StepsLeft
	if jZ != 0 {
		j0 = jZ
		goto a3
	}
	K = 0
	goto f
a3:
	m.StepsLeft = b - 1
	vo = Fn1104(m, d, j0)
	a = m.M
	b = m.StepsLeft
	K = vo
	goto f
kh:
	m.StepsLeft = b - 1
	vp = Fn1798(m, jY, d)
	a = m.M
	b = m.StepsLeft
	K = vp
	goto f
a1:
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[0])))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+2112))
	m.StepsLeft = b - 1
	vD = Fn1104(m, d, vC)
	a = m.M
	b = m.StepsLeft
	K = vD
	goto f
kj:
	*(*uint32)(unsafe.Add(a, uint32(o)+12)) = uint32(a6)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0 + 32
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = vw
	m.StepsLeft = b - 1
	j2 = Fn5390(m, l0, o+12, 10)
	a = m.M
	b = m.StepsLeft
	if j2 != 0 {
		goto kS
	}
	j3 = 0
kT:
	vy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	vz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vz
	K = j3
	goto f
kU:
	vs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[0])))
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+1300))
	m.StepsLeft = b - 1
	vv = Fn1104(m, d, vu)
	a = m.M
	b = m.StepsLeft
	K = vv
	goto f
kV:
	if base.I32_wrap_i64(a6) != 0 {
		goto kW
	}
	m.StepsLeft = b - 1
	vr = Fn1159(m, d, 8505038)
	a = m.M
	b = m.StepsLeft
	K = vr
	goto f
ki:
	if a7 == -532575944704 {
		goto kU
	}
	if a7 == -515396075520 {
		goto kV
	}
	goto a1
kW:
	m.StepsLeft = b - 1
	vq = Fn1158(m, d, 8500503)
	a = m.M
	b = m.StepsLeft
	K = vq
	goto f
kS:
	m.StepsLeft = b - 1
	vx = Fn1104(m, d, j2)
	a = m.M
	b = m.StepsLeft
	j3 = vx
	goto kT
kl:
	if base.B2i32(255 < uint32(u&65535)) == 0 {
		goto kX
	}
	m.StepsLeft = b - 1
	vL = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if vL == 0 {
		goto j
	}
	goto km
kX:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	vH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if j4 == vH {
		goto kY
	}
	j5 = j4
kZ:
	vK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(j5+vK))) = uint8(u)
	goto kp
kY:
	m.StepsLeft = b - 1
	vI = Fn1105(m, jK, 1)
	a = m.M
	b = m.StepsLeft
	if vI == 0 {
		goto j
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j5 = vJ
	goto kZ
kn:
	m.StepsLeft = b - 1
	vN = Fn1106(m, jK, 1)
	a = m.M
	b = m.StepsLeft
	if vN == 0 {
		goto j
	}
	vO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j7 = vO
	goto ko
b9:
	vV = *(*int32)(unsafe.Add(a, uint32(ao)))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+112))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[0])))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+448))
	bx = vY
	goto Z
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	vZ = *(*int32)(unsafe.Add(a, uint32(bw)+160))
	kc = 1
	*(*int32)(unsafe.Add(a, uint32(bw)+160)) = vZ + kc
	kd = 0
	m.StepsLeft = b - 1
	Fn1069(m, bw, 129, kd)
	a = m.M
	b = m.StepsLeft
	v0 = *(*int32)(unsafe.Add(a, uint32(bw)+160))
	*(*int32)(unsafe.Add(a, uint32(bw)+160)) = v0 - kc
	bx = kd
	goto Z
cb:
	m.StepsLeft = b - 1
	v2 = Fn5137(m, ao, ke, 0)
	a = m.M
	b = m.StepsLeft
	bx = v2
	goto Z
b7:
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	kf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = v4 + kf
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = v5 - kf
	goto b8
a4:
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
	ap = t
	goto k
b6:
	kh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if kh == cB {
		ap = t
		goto k
	}
	ki = kh
	goto a4
b5:
	kg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if kg != cB {
		ki = kg
		goto a4
	}
	ap = t
	goto k
bd:
	*(*int32)(unsafe.Add(a, uint32(aF)+1168)) = kj - 1
	goto U
be:
	we = 8
	wf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+8))))
	wg = wf - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d9)+8)), uint32(wg))
	goto bf
}
func Fn2779(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, i, g, e, d int32
	h = m.G0
	c = h - 48
	m.G0 = c
	f = l0 - 936
	i = *(*int32)(unsafe.Add(b, uint32(f)+752))
	g = f + i<<5
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g)+648)))
	if e == 0 {
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(g+624)+20))
		switch e - 1 {
		case 0:
			*(*int32)(unsafe.Add(b, uint32(c))) = 8482838
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 243, c)
			b = m.M
			a = m.StepsLeft
		case 1:
			*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8518779
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 243, c+16)
			b = m.M
			a = m.StepsLeft
		case 2:
			*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8520197
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 573, c+32)
			b = m.M
			a = m.StepsLeft
		case 3:
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 209, 0)
			b = m.M
			a = m.StepsLeft
		case 4:
			m.StepsLeft = a - 1
			Fn2623(m, l0, d, 210, 0)
			b = m.M
			a = m.StepsLeft
		default:
		}
	}
	m.G0 = c + 48
	m.StepsLeft = a
	return base.B2i32(e == 0)
}
func Fn6138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Fi, d, Fj, ai, Fk, j5, cC, Fl, Fm, j6, Fn, Fo, Fp, Fq, bp int32
	var j7, do, Fr, Fs, j8, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, cM, j9 int32
	var ka, kb, e5, FC, kc, FD, aV, FE, FF, kd, FG, FH, FI, ke, FJ, FK int32
	var kf, FL, kg, FM, ad, FN, FO, FP, FQ, FR, FS, FT, FU, kh, FV, ki int32
	var FW, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6, F7, bb, cN, F8, e6 int32
	var e7, kj, F9, Ga, e8, Gb, Gc, Gd, aj, kk, aW, Ge, Gf, kl, Gg, Gh int32
	var Gi, Gj, bq, km, Gk, Gl, kn, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu int32
	var cO, ko, kp, kq, e9, Gv, kr, Gw, cD, ks, h, Gx, kt, ku, kv, kw int32
	var fa, Gy, kx, bN, Gz, fb, GA, cE, GB, ky, GC, GD, kz, cP, kA, GE int32
	var GF, GG, GH, GI, J, ak, GJ, GK, GL, fc, kB, kC, kD, GM, p, GN int32
	var bc, GO, GP, bO, kE, GQ, GR, fd, kF, GS, i, C, dp, kG, kH, kI int32
	var GT, GU, GV, kJ, fe, GW, GX, GY, kK, GZ, G1, ff, G2, kL, kM, kN int32
	var kO, G3, G4, fg, G5, kP, kQ, kR, kS, G6, G7, fh, G8, kT, kU, kV int32
	var fi, G9, kW, kX, kY, kZ, Ha, Hb, dq, Hc, k0, k1, k2, Hd, k3, k4 int32
	var k5, k6, He, Hf, fj, Hg, k7, k8, k9, dr, Hh, la, lb, lc, Hi, ld int32
	var le, lf, lg, Hj, Hk, cQ, Hl, lh, li, lj, Hm, lk, ll, lm, Hn, ln int32
	var lo, lp, lq, Ho, Hp, aX, fk, am, lr, bP, Hq, Hr, Hs, Ht, ls, Hu int32
	var Hv, Hw, Hx, Hy, lt, fl, ds, lu, lv, lw, fm, fn, Hz, lx, fo, ly int32
	var fp, HA, HB, bd, HC, fq, HD, lz, HE, HF, lA, cR, HG, HH, lB, HI int32
	var lC, HJ, HK, HL, lD, dt, bQ, an, HM, HN, HO, lE, fr, du, lF, lG int32
	var lH, fs, ft, HP, lI, HQ, HR, HS, lJ, lK, HT, HU, br, HV, HW, fu int32
	var lL, cF, HX, j, D, lM, lN, lO, HY, HZ, H0, lP, fv, H1, H2, H3 int32
	var lQ, H4, H5, fw, H6, lR, lS, lT, lU, H7, H8, fx, H9, lV, lW, lX int32
	var lY, Ia, Ib, fy, Ic, lZ, l2, l3, fz, Id, l4, l5, l6, l7, Ie, If int32
	var dv, Ig, l8, l9, ma, Ih, mb, mc, md, me, Ii, Ij, fA, Ik, mf, mg int32
	var mh, dw, Il, mi, mj, mk, Im, ml, mm, mn, mo, In, Io, cS, Ip, mp int32
	var mq, mr, Iq, ms, mt, mu, Ir, mv, mw, mx, my, Is, It, aY, fB, ao int32
	var mz, bR, Iu, Iv, Iw, Ix, mA, Iy, Iz, IA, IB, IC, mB, fC, dx, mC int32
	var mD, mE, fD, fE, ID, mF, fF, mG, mH, dy, fG, mI, IE, bs, IF, IG int32
	var IH, II, IJ, fH, mJ, IK, IL, mK, fI, IM, IN, mL, IO, IP, IQ, IR int32
	var IS, dz, mM, IT, IU, mN, mO, bt, q, IV, al, IW, IX, mP, IY, IZ int32
	var fJ, fK, cG, I0, k, E, dA, mQ, mR, mS, I1, I2, I3, mT, fL, I4 int32
	var I5, I6, mU, I7, I8, fM, I9, mV, mW, mX, mY, Ja, Jb, fN, Jc, mZ int32
	var m0, m1, m2, Jd, Je, fO, Jf, m3, m4, m5, fP, Jg, m6, m7, m8, m9 int32
	var Jh, Ji, dB, Jj, na, nb, nc, Jk, nd, ne, nf, ng, Jl, Jm, fQ, Jn int32
	var nh, ni, nj, dC, Jo, nk, nl, nm, Jp, nn, no, np, nq, Jq, Jr, cT int32
	var Js, nr, ns, nt, Jt, nu, nv, nw, Ju, nx, ny, nz, nA, Jv, Jw, aZ int32
	var fR, ap, nB, bS, Jx, Jy, Jz, JA, nC, JB, JC, JD, JE, JF, nD, fS int32
	var dD, nE, nF, nG, fT, fU, JG, nH, fV, nI, fW, nJ, JH, JI, be, JJ int32
	var fX, JK, nK, JL, JM, nL, cU, JN, JO, nM, JP, nN, JQ, JR, JS, nO int32
	var dE, bT, aq, JT, JU, JV, nP, fY, dF, nQ, nR, nS, fZ, f0, JW, nT int32
	var JX, JY, JZ, nU, nV, J0, J1, bu, J2, J3, f1, f2, cH, J4, l, F int32
	var nW, nX, nY, J5, J6, J7, nZ, f3, J8, J9, Ka, n0, Kb, Kc, f4, Kd int32
	var n1, n2, n3, n4, Ke, Kf, f5, Kg, n5, n6, n7, n8, Kh, Ki, f6, Kj int32
	var n9, oa, ob, f7, Kk, oc, od, oe, of, Kl, Km, dG, Kn, og, oh, oi int32
	var Ko, oj, ok, ol, om, Kp, Kq, f8, Kr, on, oo, op, dH, Ks, oq, or int32
	var os, Kt, ot, ou, ov, ow, Ku, Kv, cV, Kw, ox, oy, oz, Kx, oA, oB int32
	var oC, Ky, oD, oE, oF, oG, Kz, KA, a0, f9, ar, oH, bU, KB, KC, KD int32
	var KE, oI, KF, KG, KH, KI, KJ, oJ, ga, dI, oK, oL, oM, gb, gc, KK int32
	var oN, gd, oO, dJ, r, oP, KL, B, KM, KN, KO, KP, Q, oQ, z, KQ int32
	var KR, oR, ge, KS, KT, KU, oS, KV, KW, gf, KX, oT, oU, oV, oW, KY int32
	var KZ, gg, K0, oX, oY, oZ, o0, K1, K2, gh, K3, o1, o2, o3, gi, K4 int32
	var o4, o5, o6, o7, K5, K6, dK, K7, o8, o9, pa, K8, pb, pc, pd, pe int32
	var K9, La, gj, Lb, pf, pg, ph, dL, Lc, pi, pj, pk, Ld, pl, pm, pn int32
	var po, Le, Lf, cW, Lg, pp, pq, pr, Lh, ps, pt, pu, Li, pv, pw, px int32
	var py, Lj, Lk, as, at, pz, bV, Ll, Lm, Ln, Lo, pA, Lp, Lq, Lr, Ls int32
	var Lt, pB, gk, dM, pC, pD, pE, gl, gm, Lu, pF, gn, pG, gp, Lv, Lw int32
	var bf, Lx, gq, Ly, pH, Lz, LA, pI, cX, LB, LC, pJ, LD, pK, LE, LF int32
	var LG, pL, dN, bW, au, LH, LI, LJ, pM, gr, dO, pN, pO, pP, gs, gt int32
	var LK, pQ, LL, LM, LN, pR, pS, LO, LP, bv, LQ, LR, R, gu, A, LS int32
	var LT, pT, gv, LU, LV, LW, pU, LX, LY, gw, LZ, pV, pW, pX, pY, L0 int32
	var L8, gx, Ma, pZ, p0, p1, p2, Mb, Mc, gy, Md, p3, p4, p5, gz, Me int32
	var p6, p7, p8, p9, Mf, Mg, dP, Mh, qa, qb, qc, Mi, qd, qe, qf, qg int32
	var Mj, Mk, gA, Ml, qh, qi, qj, dQ, Mm, qk, ql, qm, Mn, qn, qo, qp int32
	var qq, Mo, Mp, cY, Mq, qr, qs, qt, Mr, qu, qv, qw, Ms, qx, qy, qz int32
	var qA, Mt, Mu, av, aw, qB, bX, Mv, Mw, Mx, My, qC, Mz, MA, MB, MC int32
	var MD, qD, gB, dR, qE, qF, qG, gC, gD, ME, qH, gE, qI, bw, s, MF int32
	var S, MG, MH, qJ, MI, MJ, gF, qK, MK, n, G, dS, qL, qM, qN, ML int32
	var MM, MN, qO, gG, MO, MP, MQ, qP, MR, MS, gH, MT, qQ, qR, qS, qT int32
	var MU, MV, gI, MW, qU, qV, qW, qX, MX, MY, gJ, MZ, qY, qZ, q0, gK int32
	var M0, q1, q2, q3, q4, M1, M2, dT, M3, q5, q6, q7, M4, q8, q9, ra int32
	var rb, M5, M6, gL, M7, rc, rd, re, dU, M8, rf, rg, rh, M9, ri, rj int32
	var rk, rl, Na, Nb, cZ, Nc, rm, rn, ro, Nd, rp, rq, rr, Ne, rs, rt int32
	var ru, rv, Nf, Ng, a1, gM, ax, rw, bY, Nh, Ni, Nj, Nk, rx, Nl, Nm int32
	var Nn, No, Np, ry, gN, dV, rz, rA, rB, gO, gP, Nq, rC, gQ, rD, gR int32
	var rE, Nr, Ns, bg, Nt, gS, Nu, rF, Nv, Nw, rG, c0, Nx, Ny, rH, Nz int32
	var rI, NA, NB, NC, rJ, dW, bZ, ay, ND, NE, NF, rK, gT, dX, rL, rM int32
	var rN, gU, gV, NG, rO, NH, NI, NJ, rP, rQ, NK, NL, bx, NM, NN, gW int32
	var rR, NO, o, H, rS, rT, rU, NP, NQ, NR, rV, gX, NS, NT, NU, rW int32
	var NV, NW, gY, NX, rX, rY, rZ, r0, NY, NZ, gZ, N0, r1, r2, r3, r4 int32
	var N1, N2, g0, N3, r5, r6, r7, g1, N4, r8, r9, sa, sb, N5, N6, dY int32
	var N7, sc, sd, se, N8, sf, sg, sh, si, N9, Oa, g2, Ob, sj, sk, sl int32
	var dZ, Oc, sm, sn, so, Od, sp, sq, sr, ss, Oe, Of, c1, Og, st, su int32
	var sv, Oh, sw, sx, sy, Oi, sz, sA, sB, sC, Oj, Ok, a2, g3, az, sD int32
	var b0, Ol, Om, On, Oo, sE, Op, Oq, Or, Os, Ot, sF, g4, d0, sG, sH int32
	var sI, g5, g6, Ou, sJ, g7, sK, d1, t, Ov, e, Ow, Ox, Oy, Oz, T int32
	var OA, OB, OC, sL, g8, OD, OE, OF, sM, OG, OH, g9, OI, sN, sO, sP int32
	var sQ, OJ, OK, ha, OL, sR, sS, sT, sU, OM, ON, hb, OO, sV, sW, sX int32
	var hc, OP, sY, sZ, s0, s1, OQ, OR, d2, OS, s2, s3, s4, OT, s5, s6 int32
	var s7, s8, OU, OV, hd, OW, s9, ta, tb, d3, OX, tc, td, te, OY, tf int32
	var tg, th, ti, OZ, O0, c2, O1, tj, tk, tl, O2, tm, tn, to, O3, tp int32
	var tq, tr, ts, O4, O5, aA, aB, tt, b1, O6, O7, O8, O9, tu, Pa, Pb int32
	var Pc, Pd, Pe, tv, he, d4, tw, tx, ty, hf, hg, Pf, tz, hh, tA, tB int32
	var hi, Pg, Ph, bh, Pi, hj, Pj, tC, Pk, Pl, tD, c3, Pm, Pn, tE, Po int32
	var tF, Pp, Pq, Pr, tG, d5, b2, aC, Ps, Pt, Pu, tH, hk, d6, tI, tJ int32
	var tK, hl, hm, Pv, tL, Pw, Px, Py, tM, tN, Pz, PA, by, PB, PC, U int32
	var hn, PD, PE, tO, ho, PF, PG, PH, tP, PI, PJ, hp, PK, tQ, tR, tS int32
	var tT, PL, PM, hq, PN, tU, tV, tW, tX, PO, PP, hr, PQ, tY, tZ, t0 int32
	var hs, PR, t1, t2, t3, t4, PS, PT, d7, PU, t5, t6, t7, PV, t8, t9 int32
	var ua, ub, PW, PX, ht, PY, uc, ud, ue, d8, PZ, uf, ug, uh, P0, ui int32
	var uj, uk, ul, P1, P2, c4, P3, um, un, uo, P4, up, uq, ur, P5, us int32
	var ut, uu, uv, P6, P7, aD, aE, uw, b3, P8, P9, Qa, Qb, ux, Qc, Qd int32
	var Qe, Qf, Qg, uy, hu, d9, uz, uA, uB, hv, hw, Qh, uC, hx, uD, bz int32
	var u, Qi, af, Qj, Qk, Ql, Qm, uE, K, uF, hy, Qn, b4, uG, hz, Qo int32
	var ea, hA, uH, uI, uJ, Qp, Qq, hB, Qr, Qs, Qt, Qu, uK, Qv, Qw, uL int32
	var Qx, uM, aF, uN, b5, Qy, Qz, QA, QB, uO, QC, QD, QE, QF, QG, uP int32
	var hC, eb, uQ, uR, uS, hD, hE, QH, uT, hF, hG, uU, QI, QJ, bi, QK int32
	var hH, QL, uV, QM, QN, uW, c5, QO, QP, uX, QQ, uY, QR, QS, QT, uZ int32
	var ec, b6, aG, QU, QV, QW, u0, hI, ed, u1, u2, u3, hJ, hK, QX, u4 int32
	var QY, QZ, Q0, u5, u6, Q1, Q2, bA, Q3, Q4, u7, hL, Q5, b7, u8, hM int32
	var Q6, ee, hN, u9, va, vb, Q7, Q8, hO, Q9, Ra, Rb, Rc, vc, Rd, Re int32
	var vd, Rf, ve, aH, vf, b8, Rg, Rh, Ri, Rj, vg, Rk, Rl, Rm, Rn, Ro int32
	var vh, hP, ef, vi, vj, vk, hQ, hR, Rp, vl, hS, vm, bB, v, Rq, ag int32
	var Rr, Rs, Rt, Ru, vn, L, vo, hT, Rv, b9, vp, hU, Rw, eg, hV, vq int32
	var vr, vs, Rx, Ry, hW, Rz, RA, RB, RC, vt, RD, RE, vu, RF, vv, aI int32
	var vw, ca, RG, RH, RI, RJ, vx, RK, RL, RM, RN, RO, vy, hX, eh, vz int32
	var vA, vB, hY, hZ, RP, vC, h0, h1, vD, RQ, RR, bj, RS, h2, RT, vE int32
	var RU, RV, vF, c6, RW, RX, vG, RY, vH, RZ, R0, R1, vI, ei, cb, aJ int32
	var R2, R3, R4, vJ, h3, ej, vK, vL, vM, h4, h5, R5, vN, R6, R7, R8 int32
	var vO, vP, R9, Sa, bC, Sb, Sc, vQ, h6, Sd, cc, vR, h7, Se, ek, h8 int32
	var vS, vT, vU, Sf, Sg, h9, Sh, Si, Sj, Sk, vV, Sl, Sm, vW, Sn, vX int32
	var aK, vY, cd, So, Sp, Sq, Sr, vZ, Ss, St, Su, Sv, Sw, v0, ia, el int32
	var v1, v2, v3, ib, ic, Sx, v4, id, v5, bD, ie, v6, Sy, bE, Sz, SA int32
	var SB, SC, SD, ig, v7, SE, SF, v8, ih, SG, SH, v9, SI, SJ, SK, SL int32
	var SM, em, wa, SN, SO, wb, wc, bF, w, SP, N, SQ, SR, wd, SS, ST int32
	var en, SU, f, we, wf, V, SV, SW, wg, ii, SX, SY, SZ, wh, S0, S1 int32
	var ij, S2, wi, wj, wk, wl, S3, S4, ik, S5, wm, wn, wo, wp, S6, S7 int32
	var il, S8, wq, wr, ws, im, S9, wt, wu, wv, ww, Ta, Tb, eo, Tc, wx int32
	var wy, wz, Td, wA, wB, wC, wD, Te, Tf, in, Tg, wE, wF, wG, ep, Th int32
	var wH, wI, wJ, Ti, wK, wL, wM, wN, Tj, Tk, c7, Tl, wO, wP, wQ, Tm int32
	var wR, wS, wT, Tn, wU, wV, wW, wX, To, Tp, a3, ce, c8, Tq, wY, wZ int32
	var w0, Tr, w1, w2, w3, Ts, w4, w5, w6, w7, Tt, Tu, W, Tv, Tw, w8 int32
	var io, Tx, Ty, Tz, w9, TA, TB, ip, TC, xa, xb, xc, xd, TD, TE, iq int32
	var TF, xe, xf, xg, xh, TG, TH, ir, TI, xi, xj, xk, is, TJ, xl, xm int32
	var xn, xo, TK, TL, eq, TM, xp, xq, xr, TN, xs, xt, xu, xv, TO, TP int32
	var it, TQ, xw, xx, xy, er, TR, xz, xA, xB, TS, xC, xD, xE, xF, TT int32
	var TU, c9, TV, xG, xH, xI, TW, xJ, xK, xL, TX, xM, xN, xO, xP, TY int32
	var TZ, a4, es, aL, xQ, cf, T0, T1, T2, T3, xR, T4, T5, T6, T7, T8 int32
	var xS, iu, et, xT, xU, xV, iv, iw, T9, xW, ix, xX, xY, iy, Ua, Ub int32
	var bk, Uc, iz, Ud, xZ, Ue, Uf, x0, da, Ug, Uh, x1, Ui, x2, Uj, Uk int32
	var Ul, x3, eu, cg, aM, Um, Un, Uo, x4, iA, ev, x5, x6, x7, iB, iC int32
	var Up, x8, Uq, Ur, Us, x9, ya, Ut, Uu, bG, Uv, Uw, Ux, g, yb, yc int32
	var X, Uy, Uz, yd, iD, UA, UB, UC, ye, UD, UE, iE, UF, yf, yg, yh int32
	var yi, UG, UH, iF, UI, yj, yk, yl, ym, UJ, UK, iG, UL, yn, yo, yp int32
	var iH, UM, yq, yr, ys, yt, UN, UO, ew, UP, yu, yv, yw, UQ, yx, yy int32
	var yz, yA, UR, US, iI, UT, yB, yC, yD, ex, UU, yE, yF, yG, UV, yH int32
	var yI, yJ, yK, UW, UX, db, UY, yL, yM, yN, UZ, yO, yP, yQ, U0, yR int32
	var yS, yT, yU, U1, U2, a5, Y, U3, U4, yV, iJ, U5, U6, U7, yW, U8 int32
	var U9, iK, Va, yX, yY, yZ, y0, Vb, Vc, iL, Vd, y1, y2, y3, y4, Ve int32
	var Vf, iM, Vg, y5, y6, y7, iN, Vh, y8, y9, za, zb, Vi, Vj, ey, Vk int32
	var zc, zd, ze, Vl, zf, zg, zh, zi, Vm, Vn, iO, Vo, zj, zk, zl, ez int32
	var Vp, zm, zn, zo, Vq, zp, zq, zr, zs, Vr, Vs, dc, Vt, zt, zu, zv int32
	var Vu, zw, zx, zy, Vv, zz, zA, zB, zC, Vw, Vx, a6, ch, dd, Vy, zD int32
	var zE, zF, Vz, zG, zH, zI, VA, zJ, zK, zL, zM, VB, VC, eA, aN, zN int32
	var ci, VD, VE, VF, VG, zO, VH, VI, VJ, VK, VL, zP, iP, eB, zQ, zR int32
	var zS, iQ, iR, VM, zT, iS, zU, eC, x, VN, c, VO, VP, VQ, VR, Z int32
	var VS, VT, zV, iT, VU, VV, VW, zW, VX, VY, iU, VZ, zX, zY, zZ, z0 int32
	var V0, V1, iV, V2, z1, z2, z3, z4, V3, V4, iW, V5, z5, z6, z7, iX int32
	var V6, z8, z9, Aa, Ab, V7, V8, eD, V9, Ac, Ad, Ae, Wa, Af, Ag, Ah int32
	var Ai, Wb, Wc, iY, Wd, Aj, Ak, Al, eE, We, Am, An, Ao, Wf, Ap, Aq int32
	var Ar, As, Wg, Wh, de, Wi, At, Au, Av, Wj, Aw, Ax, Ay, Wk, Az, AA int32
	var AB, AC, Wl, Wm, a7, cj, df, Wn, AD, AE, AF, Wo, AG, AH, AI, Wp int32
	var AJ, AK, AL, AM, Wq, Wr, aa, Ws, Wt, AN, iZ, Wu, Wv, Ww, AO, Wx int32
	var Wy, i0, Wz, AP, AQ, AR, AS, WA, WB, i1, WC, AT, AU, AV, AW, WD int32
	var WE, i2, WF, AX, AY, AZ, i3, WG, A0, A1, A2, A3, WH, WI, eF, WJ int32
	var A4, A5, A6, WK, A7, A8, A9, Ba, WL, WM, i4, WN, Bb, Bc, Bd, eG int32
	var WO, Be, Bf, Bg, WP, Bh, Bi, Bj, Bk, WQ, WR, dg, WS, Bl, Bm, Bn int32
	var WT, Bo, Bp, Bq, WU, Br, Bs, Bt, Bu, WV, WW, a8, i5, aO, Bv, ck int32
	var WX, WY, WZ, W0, Bw, W1, W2, W3, W4, W5, Bx, i6, eH, By, Bz, BA int32
	var i7, i8, W6, BB, i9, BC, ja, BD, W7, W8, bl, W9, jb, Xa, BE, Xb int32
	var Xc, BF, dh, Xd, Xe, BG, Xf, BH, Xg, Xh, Xi, BI, eI, cl, aP, Xj int32
	var Xk, Xl, BJ, jc, eJ, BK, BL, BM, jd, je, Xm, BN, Xn, Xo, Xp, BO int32
	var BP, Xq, Xr, bH, Xs, Xt, ab, Xu, Xv, BQ, jf, Xw, Xx, Xy, BR, Xz int32
	var XA, jg, XB, BS, BT, BU, BV, XC, XD, jh, XE, BW, BX, BY, BZ, XF int32
	var XG, ji, XH, B0, B1, B2, jj, XI, B3, B4, B5, B6, XJ, XK, eK, XL int32
	var B7, B8, B9, XM, Ca, Cb, Cc, Cd, XN, XO, jk, XP, Ce, Cf, Cg, eL int32
	var XQ, Ch, Ci, Cj, XR, Ck, Cl, Cm, Cn, XS, XT, di, XU, Co, Cp, Cq int32
	var XV, Cr, Cs, Ct, XW, Cu, Cv, Cw, Cx, XX, XY, a9, ac, XZ, X0, Cy int32
	var jl, X1, X2, X3, Cz, X4, X5, jm, X6, CA, CB, CC, CD, X7, X8, jn int32
	var X9, CE, CF, CG, CH, Ya, Yb, jo, Yc, CI, CJ, CK, jp, Yd, CL, CM int32
	var CN, CO, Ye, Yf, eM, Yg, CP, CQ, CR, Yh, CS, CT, CU, CV, Yi, Yj int32
	var jq, Yk, CW, CX, CY, eN, Yl, CZ, C0, C1, Ym, C2, C3, C4, C5, Yn int32
	var Yo, dj, Yp, C6, C7, C8, Yq, C9, Da, Db, Yr, Dc, Dd, De, Df, Ys int32
	var Yt, ba, cm, dk, Yu, Dg, Dh, Di, Yv, Dj, Dk, Dl, Yw, Dm, Dn, Do int32
	var Dp, Yx, Yy, jr, aQ, Dq, cn, Yz, YA, YB, YC, Dr, YD, YE, YF, YG int32
	var YH, Ds, js, eO, Dt, Du, Dv, jt, ju, YI, Dw, jv, Dx, eP, y, YJ int32
	var ah, YK, YL, YM, YN, Dy, Dz, DA, O, cI, DB, DC, DD, DE, DF, DG int32
	var jw, YO, co, DH, jx, YP, eQ, jy, DI, DJ, DK, YQ, YR, jz, YS, YT int32
	var YU, YV, DL, YW, YX, DM, YY, DN, aR, DO, cp, YZ, Y0, Y1, Y2, DP int32
	var Y3, Y4, Y5, Y6, Y7, DQ, jA, eR, DR, DS, DT, jB, jC, Y8, DU, jD int32
	var jE, DV, Y9, Za, bm, Zb, jF, Zc, DW, Zd, Ze, DX, dl, Zf, Zg, DY int32
	var Zh, DZ, Zi, Zj, Zk, D0, eS, cq, aS, Zl, Zm, Zn, D1, jG, eT, D2 int32
	var D3, D4, jH, jI, Zo, D5, Zp, Zq, Zr, D6, D7, Zs, Zt, bI, Zu, Zv int32
	var D8, D9, cJ, Ea, Eb, Ec, Ed, Ee, Ef, jJ, Zw, cr, Eg, jK, Zx, eU int32
	var jL, Eh, Ei, Ej, Zy, Zz, jM, ZA, ZB, ZC, ZD, Ek, ZE, ZF, El, ZG int32
	var Em, aT, En, cs, ZH, ZI, ZJ, ZK, Eo, ZL, ZM, ZN, ZO, ZP, Ep, jN int32
	var eV, Eq, Er, Es, jO, jP, ZQ, Et, jQ, Eu, bJ, jR, ZR, ZS, ae, bK int32
	var jS, ZT, Ev, ZU, ZV, Ew, dm, ZW, ZX, Ex, ZY, Ey, ZZ, Z0, Z1, Ez int32
	var eW, ct, aU, Z2, Z3, Z4, EA, jT, eX, EB, EC, ED, jU, jV, Z5, EE int32
	var Z6, Z7, Z8, EF, EG, Z9, aaa, bL, EH, EI, EJ, aab, aac, aad, aae, dn int32
	var aaf, EK, EL, aag, EM, aah, aai, aaj, eY, aak, aal, EN, aam, I, aan, EO int32
	var EP, EQ, cu, aao, aap, ER, aaq, aar int32
	var ES, ET, EU, EV, EW, jW, aas, bM, cv, aat, EX, EY, EZ, eZ, e0, e1 int64
	var e2, jX, jY, bn, aau, E0, E1, jZ, E2, E3, j0, j1, bo, aav, E4, E5 int64
	var j2, E6, E7, cK, E8, E9, Fa, j3, Fb, Fc, cL, Fd, Fe, Ff, j4, Fg int64
	var Fh, e3, e4 int64
	var aaw, aax float32
	var cw, cx, cy, cz, cA, cB float64
	P = 0
	Fi = m.G0
	d = Fi - 144
	m.G0 = d
	Fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Fj-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ai
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 132
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = Fk
	j5 = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	if j5 != 0 {
		aV = j5
		goto V
	}
	cC = 0
	Fl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(Fl-16))))
	if Fm&8 != 0 {
		bp = cC
		goto v
	}
	ES = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	if ES&-4294967296 == -515396075520 {
		bp = cC
		goto v
	}
	j6 = base.I32_wrap_i64(ES)
	if j6 == 0 {
		bp = cC
		goto v
	}
	ET = *(*int64)(unsafe.Add(a, uint32(j6+40)))
	if base.B2i32(ET&8 == 0) == 0 {
		goto bq
	}
	if ET&16 == 0 {
		bp = cC
		goto v
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	if Fn != 0 {
		bp = cC
		goto v
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	if Fo != 0 {
		bp = cC
		goto v
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(ai+56)))
	if Fp != 0 {
		bp = 1
		goto v
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(ai - -64)))
	bp = base.B2i32(Fq != 0)
v:
	j7 = bp
br:
	if j7 != 0 {
		goto bs
	}
	do = 0
	Fr = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(Fr-16))))
	if Fs&8 == do {
		aV = do
		goto V
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	Ft = *(*int32)(unsafe.Add(a, uint32(j8)))
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)))
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	if Fv != 25489056 {
		aV = do
		goto V
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(ai+48)))
	if Fw == 0 {
		aV = do
		goto V
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(j8+16)))
	Fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Fx)+8))))
	Fz = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	FA = *(*int32)(unsafe.Add(a, uint32(ai)))
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	cM = *(*int32)(unsafe.Add(a, uint32(FB)))
	if base.B2i32(uint32(cM) < 25493792)|base.B2i32(25494656 <= uint32(cM)) != 0 {
		goto bt
	}
	j9 = 25494368
	if uint32(cM) < uint32(j9) {
		goto bu
	}
	ka = j9
bv:
	if uint32(cM) < 25494080 {
		goto bw
	}
	kb = ka
bx:
	e5 = base.I32_div_s(cM-kb, int32(24))
	if base.B2i32(14 < uint32(e5))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(e5)%32))&1 == 0) != 0 {
		goto by
	}
	FC = *(*int32)(unsafe.Add(a, uint32(e5<<2)+uint32(_consts[12])))
	kc = FC
bz:
	FD = base.I32_div_u_s(Fy-Fz, kc)
	aV = FD
V:
	FE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = FE
	FF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if FF != 0 {
		goto bA
	}
bB:
	FG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[0])))
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+204))
	e7 = FI
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = e7
	kj = e7
bD:
	if aV == 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = 1
	e8 = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 | 1
	Gb = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+116)) = uint8(Gb)
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+1)))
	if Gc&4 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Gd = Fn5134(m, d+4)
	a = m.M
	b = m.StepsLeft
	if Gd != 0 {
		goto ay
	}
	I = P
a:
	aan = *(*int32)(unsafe.Add(a, uint32(d)+108))
	switch aan - 1 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
		cu = I
	}
P:
	aao = *(*int32)(unsafe.Add(a, uint32(d)+120))
	aap = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(aao))) = aap
	ER = cu
bH:
	aaq = *(*int32)(unsafe.Add(a, uint32(d)+132))
	aar = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(aaq))) = aar
	m.G0 = d + 144
	m.StepsLeft = b
	return ER
bI:
	if EV == -489626271744 {
		goto bJ
	}
	FM = m.G0
	ad = FM - 16
	m.G0 = ad
	jW = *(*int64)(unsafe.Add(a, uint32(kd)))
	if jW&-4294967296 == -498216206336 {
		goto bK
	}
	bM = jW
bL:
	cv = bM & -4294967296
	if cv != -541165879296 {
		goto bM
	}
	m.StepsLeft = b - 1
	FR = Fn1778(m, l0, base.I32_wrap_i64(bM), 0)
	a = m.M
	b = m.StepsLeft
	bb = FR
u:
	m.G0 = ad + 16
	cN = bb
bN:
	if cN == 0 {
		cu = P
		goto P
	}
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if F8&16 != 0 {
		e7 = cN
		goto bC
	}
	m.StepsLeft = b - 1
	e6 = Fn5955(m, cN, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = e6
	if e6 == 0 {
		cu = P
		goto P
	}
	kj = e6
	goto bD
bs:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+140))
	FJ = *(*int32)(unsafe.Add(a, uint32(ke)+12))
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(FJ-16))))
	if FK&8 != 0 {
		goto Y
	}
	EW = *(*int64)(unsafe.Add(a, uint32(ke+16)))
	if EW&-4294967296 == -515396075520 {
		goto Y
	}
	kf = base.I32_wrap_i64(EW)
	if kf == 0 {
		goto Y
	}
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(kf+40))))
	if FL&8 != 0 {
		kg = 602
		goto bO
	}
Y:
	kg = 605
bO:
	m.StepsLeft = b - 1
	Fn11038(m, l0, kg, 0, 1)
	a = m.M
	b = m.StepsLeft
	ER = P
	goto bH
bq:
	j7 = 1
	goto br
by:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	kc = 1
	goto bz
bu:
	ka = 25494080
	goto bv
bw:
	kb = 25493792
	goto bx
bA:
	kd = *(*int32)(unsafe.Add(a, uint32(l1)))
	EU = *(*int64)(unsafe.Add(a, uint32(kd)))
	EV = EU & -4294967296
	if EV != -523986010112 {
		goto bI
	}
	goto bB
bJ:
	cN = base.I32_wrap_i64(EU)
	goto bN
bP:
	F5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[0])))
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+1300))
	bb = F7
	goto u
bQ:
	F3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	F4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(F3))) = F4
	bb = 0
	goto u
bK:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = jW
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0 + 52
	FN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = FN
	m.StepsLeft = b - 1
	FO = Fn6869(m, l0, 3, ad+8)
	a = m.M
	b = m.StepsLeft
	if FO == 0 {
		goto bQ
	}
	aas = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	FP = *(*int32)(unsafe.Add(a, uint32(ad)))
	FQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(FP))) = FQ
	bM = aas
	goto bL
bR:
	if uint64(bM) <= 18446743528248705023 {
		goto bS
	}
	if cv <= -493921239041 {
		goto bT
	}
	if cv != -493921239040 {
		goto bU
	}
	*(*uint32)(unsafe.Add(a, uint32(ad)+8)) = uint32(bM)
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0 + 32
	FW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = FW
	m.StepsLeft = b - 1
	FX = Fn5390(m, l0, ad+8, 10)
	a = m.M
	b = m.StepsLeft
	FY = *(*int32)(unsafe.Add(a, uint32(ad)))
	FZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(FY))) = FZ
	bb = FX
	goto u
bM:
	if cv != -489626271744 {
		goto bR
	}
	bb = base.I32_wrap_i64(bM)
	goto u
bS:
	m.StepsLeft = b - 1
	FS = Fn1790(m, l0, base.F64_reinterpret_i64(bM), 10)
	a = m.M
	b = m.StepsLeft
	bb = FS
	goto u
az:
	F0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[0])))
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+2112))
	bb = F2
	goto u
bT:
	if cv == -532575944704 {
		goto bP
	}
	if cv != -515396075520 {
		goto az
	}
	FT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[0])))
	if base.I32_wrap_i64(bM) != 0 {
		goto bV
	}
	kh = 544
bW:
	FV = *(*int32)(unsafe.Add(a, uint32(FU+kh)))
	bb = FV
	goto u
bV:
	kh = 1876
	goto bW
bU:
	if cv != -485331304448 {
		goto az
	}
	ki = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ki)
	a = m.M
	b = m.StepsLeft
	bb = ki
	goto u
bE:
	F9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Ga = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aat = int64(*(*uint32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(F9-16))) = aat | -489626271744
	cu = 1
	goto P
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kk = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	if kk != 0 {
		cD = kk
		goto W
	}
	aW = 0
	Ge = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(Ge-16))))
	if Gf&8 != 0 {
		bq = aW
		goto w
	}
	EX = *(*int64)(unsafe.Add(a, uint32(aj+16)))
	if EX&-4294967296 == -515396075520 {
		bq = aW
		goto w
	}
	kl = base.I32_wrap_i64(EX)
	if kl == 0 {
		bq = aW
		goto w
	}
	EY = *(*int64)(unsafe.Add(a, uint32(kl+40)))
	if base.B2i32(EY&8 == 0) == 0 {
		goto bX
	}
	if EY&16 == 0 {
		bq = aW
		goto w
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	if Gg != 0 {
		bq = aW
		goto w
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	if Gh != 0 {
		bq = aW
		goto w
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(aj+56)))
	if Gi != 0 {
		bq = 1
		goto w
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(aj - -64)))
	bq = base.B2i32(Gj != 0)
w:
	km = bq
bY:
	if km != 0 {
		h = aW
		goto bZ
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(Gk-16))))
	if Gl&8 == 0 {
		cD = aW
		goto W
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	Gm = *(*int32)(unsafe.Add(a, uint32(kn)))
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)))
	if Go != 25489056 {
		cD = aW
		goto W
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(aj+48)))
	if Gp == 0 {
		cD = aW
		goto W
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(kn+16)))
	Gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Gq)+8))))
	Gs = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	Gt = *(*int32)(unsafe.Add(a, uint32(aj)))
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	cO = *(*int32)(unsafe.Add(a, uint32(Gu)))
	if base.B2i32(uint32(cO) < 25493792)|base.B2i32(25494656 <= uint32(cO)) != 0 {
		goto b0
	}
	ko = 25494368
	if uint32(cO) < uint32(ko) {
		goto b1
	}
	kp = ko
b2:
	if uint32(cO) < 25494080 {
		goto b3
	}
	kq = kp
b4:
	e9 = base.I32_div_s(cO-kq, int32(24))
	if base.B2i32(14 < uint32(e9))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(e9)%32))&1 == 0) != 0 {
		goto b5
	}
	Gv = *(*int32)(unsafe.Add(a, uint32(e9<<2)+uint32(_consts[12])))
	kr = Gv
b6:
	Gw = base.I32_div_u_s(Gr-Gs, kr)
	cD = Gw
W:
	if uint32(cD) < uint32(aV) {
		goto b7
	}
	ks = aV
b8:
	h = ks
bZ:
	Gx = *(*int32)(unsafe.Add(a, uint32(d)+128))
	kt = *(*int32)(unsafe.Add(a, uint32(Gx)+4))
	if kt != 0 {
		goto b9
	}
	bN = h
ca:
	if uint32(bN) <= 1073741822 {
		goto cb
	}
cc:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cE != 0 {
		goto cd
	}
ce:
	I = 0
	goto a
bX:
	km = 1
	goto bY
b5:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	kr = 1
	goto b6
b1:
	kp = 25494080
	goto b2
b3:
	kq = 25493792
	goto b4
b7:
	ks = cD
	goto b8
cf:
	if l0 != 0 {
		goto cg
	}
ch:
	I = ku
	goto a
b9:
	ku = 0
	EZ = base.I64_extend_i32_u(kt) * base.I64_extend_i32_u(aV-1)
	kv = base.I32_wrap_i64(int64(uint64(EZ) >> 32))
	if kv != 0 {
		goto ci
	}
	kw = base.I32_wrap_i64(EZ)
cj:
	fa = h + kw
	Gy = base.B2i32(uint32(fa) < uint32(h))
	if Gy|kv != 0 {
		goto cf
	}
	if uint32(fa) < uint32(h) {
		goto ck
	}
	kx = fa
cl:
	bN = kx
	goto ca
ci:
	kw = ku
	goto cj
ck:
	kx = 0
	goto cl
cm:
	GD = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if uint32(GD) < uint32(bN) {
		goto cn
	}
co:
	kz = d + 8
	if uint32(fb) < uint32(bN) {
		goto cp
	}
	cP = fb
cq:
	kA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	GE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if GE == 1 {
		goto cr
	}
	if uint32(cP) <= uint32(kA) {
		goto X
	}
	GH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	GI = Fn1106(m, kz, cP-GH)
	a = m.M
	b = m.StepsLeft
	if GI != 0 {
		goto X
	}
	I = 0
	goto a
cb:
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	fb = bN + Gz
	GA = base.B2i32(uint32(fb) < uint32(bN))
	if GA == 0 {
		goto cm
	}
	goto cc
cd:
	GB = *(*int32)(unsafe.Add(a, uint32(cE)+160))
	ky = 1
	*(*int32)(unsafe.Add(a, uint32(cE)+160)) = GB + ky
	m.StepsLeft = b - 1
	Fn1069(m, cE, 129, 0)
	a = m.M
	b = m.StepsLeft
	GC = *(*int32)(unsafe.Add(a, uint32(cE)+160))
	*(*int32)(unsafe.Add(a, uint32(cE)+160)) = GC - ky
	goto ce
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bN
	goto co
cp:
	cP = 0
	goto cq
X:
	J = d + 140
	ak = d + 128
	GJ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	fc = *(*int32)(unsafe.Add(a, uint32(GL)))
	kB = 25494368
	if uint32(fc) < uint32(kB) {
		goto cs
	}
	kC = kB
ct:
	if uint32(fc) < 25494080 {
		goto cu
	}
	kD = kC
cv:
	GM = base.I32_div_s(fc-kD, int32(24))
	switch GM {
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
	case 10:
		goto cG
	case 11:
		goto cH
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if uint32(cP) <= uint32(kA) {
		goto X
	}
	GF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	GG = Fn1105(m, kz, cP-GF)
	a = m.M
	b = m.StepsLeft
	if GG != 0 {
		goto X
	}
	I = 0
	goto a
b:
	if uint32(h) < uint32(aV) {
		goto cI
	}
cJ:
	EI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	if EI == EJ {
		goto cK
	}
	if 1073741823 <= uint32(EI-EJ) {
		goto cL
	}
	EM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aah = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aah == 1 {
		goto cM
	}
	m.StepsLeft = b - 1
	aaj = Fn5138(m, d+4, EM, 0)
	a = m.M
	b = m.StepsLeft
	eY = aaj
aA:
	if eY == 0 {
		goto cN
	}
	aak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aak-16))) = base.I64_extend_i32_u(eY) | -489626271744
	I = 1
	goto a
cH:
	y = d + 4
	YJ = m.G0
	ah = YJ - 48
	m.G0 = ah
	if h == 0 {
		goto cO
	}
	YK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if YK == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	YL = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if YL != 0 {
		goto aB
	}
	bJ = P
x:
	m.G0 = ah + 48
	if bJ != 0 {
		goto b
	}
	I = 0
	goto a
cG:
	x = d + 4
	VN = m.G0
	c = VN - 32
	m.G0 = c
	if h == 0 {
		eP = 1
		goto Z
	}
	VO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if VO != 0 {
		goto cP
	}
cQ:
	VQ = *(*int32)(unsafe.Add(a, uint32(J)))
	VR = *(*int32)(unsafe.Add(a, uint32(VQ+40)))
	cK = *(*int64)(unsafe.Add(a, uint32(VR)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E8
	*(*int64)(unsafe.Add(a, uint32(c))) = E8
	if 4294967296 <= uint64(cK) {
		goto cR
	}
	aa = base.I32_wrap_i64(cK)
	if uint32(aa) <= 999999 {
		goto cS
	}
	if uint32(aa) <= 99999999 {
		goto cT
	}
	i4 = base.I32_div_u_s(aa, int32(100000000))
	if uint32(aa) <= 999999999 {
		goto cU
	}
	dg = 1
	WS = int32(*(*uint16)(unsafe.Add(a, uint32(i4<<(uint(dg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(WS)
	Bl = aa - i4*100000000
	Bm = 1000000
	Bn = base.I32_div_u_s(Bl, Bm)
	WT = int32(*(*uint16)(unsafe.Add(a, uint32(Bn<<(uint(dg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(WT)
	Bo = Bl - Bn*Bm
	Bp = 10000
	Bq = base.I32_div_u_s(Bo, Bp)
	WU = int32(*(*uint16)(unsafe.Add(a, uint32(Bq<<(uint(dg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(WU)
	Br = Bo - Bq*Bp
	Bs = 65535
	Bt = 100
	Bu = base.I32_div_u_s(Br&Bs, Bt)
	WV = int32(*(*uint16)(unsafe.Add(a, uint32(Bu<<(uint(dg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(WV)
	WW = int32(*(*uint16)(unsafe.Add(a, uint32((Br-Bu*Bt)&Bs<<(uint(dg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(WW)
	a8 = c + 10
c:
	i5 = a8
cV:
	aO = i5 - c
	Bv = d + 8
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	WX = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if WX == 1 {
		goto cW
	}
	W3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(W3-ck) < uint32(aO) {
		goto cX
	}
	Bx = ck
cY:
	i6 = Bx + aO
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i6
	if uint32(i6) < uint32(ck) {
		goto cZ
	}
	if c != 0 {
		goto c0
	}
	eH = 1
c1:
	By = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if By != 0 {
		goto c2
	}
	Bz = 2
c3:
	BA = ck<<1 + Bz
	if uint32(aO) <= 15 {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn315(m, eH, aO, BA, i6-ck)
	a = m.M
	b = m.StepsLeft
aa:
	i9 = 1
aC:
	if i9 == 0 {
		goto Q
	}
	BC = 1
	if h == BC {
		eP = BC
		goto Z
	}
	ja = 8
	BD = h - 1
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if W7 != 0 {
		goto c6
	}
c7:
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	W9 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if W9 != 0 {
		goto c8
	}
c9:
	Xs = *(*int32)(unsafe.Add(a, uint32(J)))
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs+40)))
	cL = *(*int64)(unsafe.Add(a, uint32(Xt+ja)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Fd
	*(*int64)(unsafe.Add(a, uint32(c))) = Fd
	if uint64(cL) <= 4294967295 {
		goto da
	}
	if 10000000000 <= uint64(cL) {
		goto db
	}
	cm = c
	j4 = cL
dc:
	Fg = 100000000
	Fh = base.I64_div_u_s(j4, Fg)
	dk = 1
	Yu = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fh)<<(uint(dk)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(Yu)
	Dg = base.I32_wrap_i64(j4 - Fh*Fg)
	Dh = 1000000
	Di = base.I32_div_u_s(Dg, Dh)
	Yv = int32(*(*uint16)(unsafe.Add(a, uint32(Di<<(uint(dk)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cm)+2)) = uint16(Yv)
	Dj = Dg - Di*Dh
	Dk = 10000
	Dl = base.I32_div_u_s(Dj, Dk)
	Yw = int32(*(*uint16)(unsafe.Add(a, uint32(Dl<<(uint(dk)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cm)+4)) = uint16(Yw)
	Dm = Dj - Dl*Dk
	Dn = 65535
	Do = 100
	Dp = base.I32_div_u_s(Dm&Dn, Do)
	Yx = int32(*(*uint16)(unsafe.Add(a, uint32(Dp<<(uint(dk)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cm)+6)) = uint16(Yx)
	Yy = int32(*(*uint16)(unsafe.Add(a, uint32((Dm-Dp*Do)&Dn<<(uint(dk)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cm)+8)) = uint16(Yy)
	jr = cm + 10
dd:
	aQ = jr - c
	Dq = d + 8
	cn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Yz = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if Yz == 1 {
		goto de
	}
	YF = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(YF-cn) < uint32(aQ) {
		goto df
	}
	Ds = cn
dg:
	js = Ds + aQ
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = js
	if uint32(js) < uint32(cn) {
		goto dh
	}
	if c != 0 {
		goto di
	}
	eO = 1
dj:
	Dt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if Dt != 0 {
		goto dk
	}
	Du = 2
dl:
	Dv = cn<<1 + Du
	if uint32(aQ) <= 15 {
		goto dm
	}
	m.StepsLeft = b - 1
	Fn315(m, eO, aQ, Dv, js-cn)
	a = m.M
	b = m.StepsLeft
ab:
	jv = 1
aD:
	if jv == 0 {
		goto Q
	}
	Dx = BD - 1
	if Dx != 0 {
		ja = ja + 8
		BD = Dx
		goto c5
	}
	eP = 1
Z:
	m.G0 = c + 32
	if eP != 0 {
		goto b
	}
	I = 0
	goto a
cF:
	w = d + 4
	SP = m.G0
	N = SP - 32
	m.G0 = N
	if h == 0 {
		eC = 1
		goto ac
	}
	SQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if SQ != 0 {
		goto dn
	}
do:
	wd = N | 1
	SS = *(*int32)(unsafe.Add(a, uint32(J)))
	ST = *(*int32)(unsafe.Add(a, uint32(SS+40)))
	jX = *(*int64)(unsafe.Add(a, uint32(ST)))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	jY = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = jY
	*(*int64)(unsafe.Add(a, uint32(N))) = jY
	en = N + 20
	if jX < jY {
		goto dp
	}
	f = N
	bn = jX
dq:
	we = en - f
	if we <= 19 {
		goto dr
	}
ds:
	if 4294967296 <= uint64(bn) {
		goto dt
	}
	W = base.I32_wrap_i64(bn)
	if uint32(W) <= 999999 {
		goto du
	}
	if uint32(W) <= 99999999 {
		goto dv
	}
	it = base.I32_div_u_s(W, int32(100000000))
	if uint32(W) <= 999999999 {
		goto dw
	}
	c9 = 1
	TV = int32(*(*uint16)(unsafe.Add(a, uint32(it<<(uint(c9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(TV)
	xG = W - it*100000000
	xH = 1000000
	xI = base.I32_div_u_s(xG, xH)
	TW = int32(*(*uint16)(unsafe.Add(a, uint32(xI<<(uint(c9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(TW)
	xJ = xG - xI*xH
	xK = 10000
	xL = base.I32_div_u_s(xJ, xK)
	TX = int32(*(*uint16)(unsafe.Add(a, uint32(xL<<(uint(c9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(TX)
	xM = xJ - xL*xK
	xN = 65535
	xO = 100
	xP = base.I32_div_u_s(xM&xN, xO)
	TY = int32(*(*uint16)(unsafe.Add(a, uint32(xP<<(uint(c9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(TY)
	TZ = int32(*(*uint16)(unsafe.Add(a, uint32((xM-xP*xO)&xN<<(uint(c9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(TZ)
	a4 = f + 10
d:
	es = a4
aE:
	aL = es - N
	xQ = d + 8
	cf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T0 = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if T0 == 1 {
		goto dx
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(T6-cf) < uint32(aL) {
		goto dy
	}
	xS = cf
dz:
	iu = xS + aL
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iu
	if uint32(iu) < uint32(cf) {
		goto dA
	}
	if N != 0 {
		goto dB
	}
	et = 1
dC:
	xT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if xT != 0 {
		goto dD
	}
	xU = 2
dE:
	xV = cf<<1 + xU
	if uint32(aL) <= 15 {
		goto dF
	}
	m.StepsLeft = b - 1
	Fn315(m, et, aL, xV, iu-cf)
	a = m.M
	b = m.StepsLeft
ad:
	ix = 1
aF:
	if ix == 0 {
		goto R
	}
	xX = 1
	if h == xX {
		eC = xX
		goto ac
	}
	xY = h - 1
	iy = 8
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ua = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Ua != 0 {
		goto dH
	}
dI:
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	Uc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if Uc != 0 {
		goto dJ
	}
dK:
	Uv = *(*int32)(unsafe.Add(a, uint32(J)))
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv+40)))
	j0 = *(*int64)(unsafe.Add(a, uint32(Uw+iy)))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	j1 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = j1
	*(*int64)(unsafe.Add(a, uint32(N))) = j1
	if j0 < j1 {
		goto dL
	}
	g = N
	bo = j0
dM:
	yb = en - g
	if yb <= 19 {
		goto dN
	}
dO:
	if uint64(bo) <= 4294967295 {
		goto dP
	}
	if 10000000000 <= uint64(bo) {
		goto dQ
	}
	ch = g
	j2 = bo
dR:
	E6 = 100000000
	E7 = base.I64_div_u_s(j2, E6)
	dd = 1
	Vy = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(E7)<<(uint(dd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(Vy)
	zD = base.I32_wrap_i64(j2 - E7*E6)
	zE = 1000000
	zF = base.I32_div_u_s(zD, zE)
	Vz = int32(*(*uint16)(unsafe.Add(a, uint32(zF<<(uint(dd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ch)+2)) = uint16(Vz)
	zG = zD - zF*zE
	zH = 10000
	zI = base.I32_div_u_s(zG, zH)
	VA = int32(*(*uint16)(unsafe.Add(a, uint32(zI<<(uint(dd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ch)+4)) = uint16(VA)
	zJ = zG - zI*zH
	zK = 65535
	zL = 100
	zM = base.I32_div_u_s(zJ&zK, zL)
	VB = int32(*(*uint16)(unsafe.Add(a, uint32(zM<<(uint(dd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ch)+6)) = uint16(VB)
	VC = int32(*(*uint16)(unsafe.Add(a, uint32((zJ-zM*zL)&zK<<(uint(dd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ch)+8)) = uint16(VC)
	eA = ch + 10
aG:
	aN = eA - N
	zN = d + 8
	ci = *(*int32)(unsafe.Add(a, uint32(w)+16))
	VD = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if VD == 1 {
		goto dS
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(VJ-ci) < uint32(aN) {
		goto dT
	}
	zP = ci
dU:
	iP = zP + aN
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iP
	if uint32(iP) < uint32(ci) {
		goto dV
	}
	if N != 0 {
		goto dW
	}
	eB = 1
dX:
	zQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if zQ != 0 {
		goto dY
	}
	zR = 2
dZ:
	zS = ci<<1 + zR
	if uint32(aN) <= 15 {
		goto d0
	}
	m.StepsLeft = b - 1
	Fn315(m, eB, aN, zS, iP-ci)
	a = m.M
	b = m.StepsLeft
ae:
	iS = 1
aH:
	if iS == 0 {
		goto R
	}
	zU = xY - 1
	if zU != 0 {
		xY = zU
		iy = iy + 8
		goto dG
	}
	eC = 1
ac:
	m.G0 = N + 32
	if eC != 0 {
		goto b
	}
	I = 0
	goto a
cE:
	ie = d + 4
	v6 = 0
	Sy = m.G0
	bE = Sy - 16
	m.G0 = bE
	if h == v6 {
		goto d1
	}
	Sz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Sz == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	SA = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if SA != 0 {
		goto aI
	}
	bF = v6
y:
	m.G0 = bE + 16
	if bF != 0 {
		goto b
	}
	I = 0
	goto a
cD:
	v = d + 4
	Rq = m.G0
	ag = Rq - 48
	m.G0 = ag
	if h == 0 {
		goto d2
	}
	Rr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Rr == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Rs = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Rs != 0 {
		goto aJ
	}
	bD = P
z:
	m.G0 = ag + 48
	if bD != 0 {
		goto b
	}
	I = 0
	goto a
cC:
	u = d + 4
	Qi = m.G0
	af = Qi - 48
	m.G0 = af
	if h == 0 {
		goto d3
	}
	Qj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Qj == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Qk = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Qk != 0 {
		goto aK
	}
	bB = P
A:
	m.G0 = af + 48
	if bB != 0 {
		goto b
	}
	I = 0
	goto a
cB:
	t = d + 4
	Ov = m.G0
	e = Ov - 16
	m.G0 = e
	if h == 0 {
		goto d4
	}
	Ow = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Ow == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Ox = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Ox != 0 {
		goto aL
	}
	bz = P
B:
	m.G0 = e + 16
	if bz != 0 {
		goto b
	}
	I = 0
	goto a
cA:
	s = d + 4
	MF = m.G0
	S = MF - 16
	m.G0 = S
	if h == 0 {
		d1 = 1
		goto af
	}
	MG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if MG != 0 {
		goto d5
	}
d6:
	qJ = S + 1
	MI = *(*int32)(unsafe.Add(a, uint32(J)))
	MJ = *(*int32)(unsafe.Add(a, uint32(MI+40)))
	gF = *(*int32)(unsafe.Add(a, uint32(MJ)))
	qK = 0
	*(*int32)(unsafe.Add(a, uint32(S)+7)) = qK
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	if gF < qK {
		goto d7
	}
	n = S
	G = gF
d8:
	dS = S + 11
	qL = dS - n
	if qL <= 9 {
		goto d9
	}
ea:
	if uint32(G) <= 999999 {
		goto eb
	}
	if uint32(G) <= 99999999 {
		goto ec
	}
	gL = base.I32_div_u_s(G, int32(100000000))
	if uint32(G) <= 999999999 {
		goto ed
	}
	cZ = 1
	Nc = int32(*(*uint16)(unsafe.Add(a, uint32(gL<<(uint(cZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(Nc)
	rm = G - gL*100000000
	rn = 1000000
	ro = base.I32_div_u_s(rm, rn)
	Nd = int32(*(*uint16)(unsafe.Add(a, uint32(ro<<(uint(cZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(Nd)
	rp = rm - ro*rn
	rq = 10000
	rr = base.I32_div_u_s(rp, rq)
	Ne = int32(*(*uint16)(unsafe.Add(a, uint32(rr<<(uint(cZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(Ne)
	rs = rp - rr*rq
	rt = 65535
	ru = 100
	rv = base.I32_div_u_s(rs&rt, ru)
	Nf = int32(*(*uint16)(unsafe.Add(a, uint32(rv<<(uint(cZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(Nf)
	Ng = int32(*(*uint16)(unsafe.Add(a, uint32((rs-rv*ru)&rt<<(uint(cZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(Ng)
	a1 = n + 10
e:
	gM = a1
ee:
	ax = gM - S
	rw = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Nh = *(*int32)(unsafe.Add(a, uint32(s)+104))
	if Nh == 1 {
		goto ef
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(Nn-bY) < uint32(ax) {
		goto eg
	}
	ry = bY
eh:
	gN = ry + ax
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = gN
	if uint32(gN) < uint32(bY) {
		goto ei
	}
	if S != 0 {
		goto ej
	}
	dV = 1
ek:
	rz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if rz != 0 {
		goto el
	}
	rA = 2
em:
	rB = bY<<1 + rA
	if uint32(ax) <= 15 {
		goto en
	}
	m.StepsLeft = b - 1
	Fn315(m, dV, ax, rB, gN-bY)
	a = m.M
	b = m.StepsLeft
ag:
	gQ = 1
aM:
	if gQ == 0 {
		goto S
	}
	rD = 1
	if h == rD {
		d1 = rD
		goto af
	}
	gR = 4
	rE = h - 1
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Nr != 0 {
		goto ep
	}
eq:
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	Nt = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if Nt != 0 {
		goto er
	}
es:
	NM = *(*int32)(unsafe.Add(a, uint32(J)))
	NN = *(*int32)(unsafe.Add(a, uint32(NM+40)))
	gW = *(*int32)(unsafe.Add(a, uint32(NN+gR)))
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(S)+7)) = rR
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	if gW < rR {
		goto et
	}
	o = S
	H = gW
eu:
	rS = dS - o
	if rS <= 9 {
		goto ev
	}
ew:
	if uint32(H) <= 999999 {
		goto ex
	}
	if uint32(H) <= 99999999 {
		goto ey
	}
	g2 = base.I32_div_u_s(H, int32(100000000))
	if uint32(H) <= 999999999 {
		goto ez
	}
	c1 = 1
	Og = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<(uint(c1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(Og)
	st = H - g2*100000000
	su = 1000000
	sv = base.I32_div_u_s(st, su)
	Oh = int32(*(*uint16)(unsafe.Add(a, uint32(sv<<(uint(c1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(Oh)
	sw = st - sv*su
	sx = 10000
	sy = base.I32_div_u_s(sw, sx)
	Oi = int32(*(*uint16)(unsafe.Add(a, uint32(sy<<(uint(c1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(Oi)
	sz = sw - sy*sx
	sA = 65535
	sB = 100
	sC = base.I32_div_u_s(sz&sA, sB)
	Oj = int32(*(*uint16)(unsafe.Add(a, uint32(sC<<(uint(c1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(Oj)
	Ok = int32(*(*uint16)(unsafe.Add(a, uint32((sz-sC*sB)&sA<<(uint(c1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(Ok)
	a2 = o + 10
f:
	g3 = a2
eA:
	az = g3 - S
	sD = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Ol = *(*int32)(unsafe.Add(a, uint32(s)+104))
	if Ol == 1 {
		goto eB
	}
	Or = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(Or-b0) < uint32(az) {
		goto eC
	}
	sF = b0
eD:
	g4 = sF + az
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g4
	if uint32(g4) < uint32(b0) {
		goto eE
	}
	if S != 0 {
		goto eF
	}
	d0 = 1
eG:
	sG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if sG != 0 {
		goto eH
	}
	sH = 2
eI:
	sI = b0<<1 + sH
	if uint32(az) <= 15 {
		goto eJ
	}
	m.StepsLeft = b - 1
	Fn315(m, d0, az, sI, g4-b0)
	a = m.M
	b = m.StepsLeft
ah:
	g7 = 1
aN:
	if g7 == 0 {
		goto S
	}
	sK = rE - 1
	if sK != 0 {
		gR = gR + 4
		rE = sK
		goto eo
	}
	d1 = 1
af:
	m.G0 = S + 16
	if d1 != 0 {
		goto b
	}
	I = 0
	goto a
cz:
	r = d + 4
	oP = 0
	KL = m.G0
	B = KL - 16
	m.G0 = B
	if h == oP {
		goto eK
	}
	KM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if KM == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	KN = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if KN != 0 {
		goto aO
	}
	bw = oP
C:
	m.G0 = B + 16
	if bw != 0 {
		goto b
	}
	I = 0
	goto a
cy:
	q = d + 4
	IV = m.G0
	al = IV - 16
	m.G0 = al
	if h == 0 {
		dJ = 1
		goto ai
	}
	IW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if IW != 0 {
		goto eL
	}
eM:
	mP = al + 9
	IY = *(*int32)(unsafe.Add(a, uint32(J)))
	IZ = *(*int32)(unsafe.Add(a, uint32(IY+40)))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(IZ))))
	fK = 0
	*(*uint16)(unsafe.Add(a, uint32(al)+12)) = uint16(fK)
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fK
	cG = al + 8
	if fJ < fK {
		goto eN
	}
	k = cG
	E = fJ
eO:
	dA = al + 14
	mQ = dA - k
	if mQ <= 9 {
		goto eP
	}
eQ:
	if uint32(E) <= 999999 {
		goto eR
	}
	if uint32(E) <= 99999999 {
		goto eS
	}
	fQ = base.I32_div_u_s(E, int32(100000000))
	if uint32(E) <= 999999999 {
		goto eT
	}
	cT = 1
	Js = int32(*(*uint16)(unsafe.Add(a, uint32(fQ<<(uint(cT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Js)
	nr = E - fQ*100000000
	ns = 1000000
	nt = base.I32_div_u_s(nr, ns)
	Jt = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<(uint(cT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(Jt)
	nu = nr - nt*ns
	nv = 10000
	nw = base.I32_div_u_s(nu, nv)
	Ju = int32(*(*uint16)(unsafe.Add(a, uint32(nw<<(uint(cT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(Ju)
	nx = nu - nw*nv
	ny = 65535
	nz = 100
	nA = base.I32_div_u_s(nx&ny, nz)
	Jv = int32(*(*uint16)(unsafe.Add(a, uint32(nA<<(uint(cT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(Jv)
	Jw = int32(*(*uint16)(unsafe.Add(a, uint32((nx-nA*nz)&ny<<(uint(cT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(Jw)
	aZ = k + 10
g:
	fR = aZ
eU:
	ap = fR - cG
	nB = d + 8
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Jx = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if Jx == 1 {
		goto eV
	}
	JD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(JD-bS) < uint32(ap) {
		goto eW
	}
	nD = bS
eX:
	fS = nD + ap
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = fS
	if uint32(fS) < uint32(bS) {
		goto eY
	}
	if cG != 0 {
		goto eZ
	}
	dD = 1
e0:
	nE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nE != 0 {
		goto e1
	}
	nF = 2
e2:
	nG = bS<<1 + nF
	if uint32(ap) <= 15 {
		goto e3
	}
	m.StepsLeft = b - 1
	Fn315(m, dD, ap, nG, fS-bS)
	a = m.M
	b = m.StepsLeft
aj:
	fV = 1
aP:
	if fV == 0 {
		goto T
	}
	nI = 1
	if h == nI {
		dJ = nI
		goto ai
	}
	fW = 2
	nJ = h - 1
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if JH != 0 {
		goto e5
	}
e6:
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	JJ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if JJ != 0 {
		goto e7
	}
e8:
	J2 = *(*int32)(unsafe.Add(a, uint32(J)))
	J3 = *(*int32)(unsafe.Add(a, uint32(J2+40)))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(J3+fW))))
	f2 = 0
	*(*uint16)(unsafe.Add(a, uint32(al)+12)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = f2
	cH = al + 8
	if f1 < f2 {
		goto e9
	}
	l = cH
	F = f1
fa:
	nW = dA - l
	if nW <= 9 {
		goto fb
	}
fc:
	if uint32(F) <= 999999 {
		goto fd
	}
	if uint32(F) <= 99999999 {
		goto fe
	}
	f8 = base.I32_div_u_s(F, int32(100000000))
	if uint32(F) <= 999999999 {
		goto ff
	}
	cV = 1
	Kw = int32(*(*uint16)(unsafe.Add(a, uint32(f8<<(uint(cV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Kw)
	ox = F - f8*100000000
	oy = 1000000
	oz = base.I32_div_u_s(ox, oy)
	Kx = int32(*(*uint16)(unsafe.Add(a, uint32(oz<<(uint(cV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Kx)
	oA = ox - oz*oy
	oB = 10000
	oC = base.I32_div_u_s(oA, oB)
	Ky = int32(*(*uint16)(unsafe.Add(a, uint32(oC<<(uint(cV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Ky)
	oD = oA - oC*oB
	oE = 65535
	oF = 100
	oG = base.I32_div_u_s(oD&oE, oF)
	Kz = int32(*(*uint16)(unsafe.Add(a, uint32(oG<<(uint(cV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(Kz)
	KA = int32(*(*uint16)(unsafe.Add(a, uint32((oD-oG*oF)&oE<<(uint(cV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(KA)
	a0 = l + 10
h:
	f9 = a0
fg:
	ar = f9 - cH
	oH = d + 8
	bU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	KB = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if KB == 1 {
		goto fh
	}
	KH = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(KH-bU) < uint32(ar) {
		goto fi
	}
	oJ = bU
fj:
	ga = oJ + ar
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ga
	if uint32(ga) < uint32(bU) {
		goto fk
	}
	if cH != 0 {
		goto fl
	}
	dI = 1
fm:
	oK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if oK != 0 {
		goto fn
	}
	oL = 2
fo:
	oM = bU<<1 + oL
	if uint32(ar) <= 15 {
		goto fp
	}
	m.StepsLeft = b - 1
	Fn315(m, dI, ar, oM, ga-bU)
	a = m.M
	b = m.StepsLeft
ak:
	gd = 1
aQ:
	if gd == 0 {
		goto T
	}
	oO = nJ - 1
	if oO != 0 {
		fW = fW + 2
		nJ = oO
		goto e4
	}
	dJ = 1
ai:
	m.G0 = al + 16
	if dJ != 0 {
		goto b
	}
	I = 0
	goto a
cx:
	fG = d + 4
	mI = 0
	IE = m.G0
	bs = IE - 16
	m.G0 = bs
	if h == mI {
		goto fq
	}
	IF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if IF == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	IG = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if IG != 0 {
		goto aR
	}
	bt = mI
D:
	m.G0 = bs + 16
	if bt != 0 {
		goto b
	}
	I = 0
	goto a
cw:
	p = d + 4
	GN = m.G0
	bc = GN - 16
	m.G0 = bc
	if h == 0 {
		goto fr
	}
	GO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if GO != 0 {
		goto fs
	}
ft:
	bO = bc + 12
	kE = bO | 1
	GQ = *(*int32)(unsafe.Add(a, uint32(J)))
	GR = *(*int32)(unsafe.Add(a, uint32(GQ+40)))
	fd = int32(*(*int8)(unsafe.Add(a, uint32(GR))))
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = kF
	if fd < kF {
		goto fu
	}
	i = bO
	C = fd
fv:
	dp = bc + 16
	kG = dp - i
	if kG <= 9 {
		goto fw
	}
fx:
	if uint32(C) <= 999999 {
		goto fy
	}
	if uint32(C) <= 99999999 {
		goto fz
	}
	fj = base.I32_div_u_s(C, int32(100000000))
	if uint32(C) <= 999999999 {
		goto fA
	}
	cQ = 1
	Hl = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<(uint(cQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Hl)
	lh = C - fj*100000000
	li = 1000000
	lj = base.I32_div_u_s(lh, li)
	Hm = int32(*(*uint16)(unsafe.Add(a, uint32(lj<<(uint(cQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Hm)
	lk = lh - lj*li
	ll = 10000
	lm = base.I32_div_u_s(lk, ll)
	Hn = int32(*(*uint16)(unsafe.Add(a, uint32(lm<<(uint(cQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Hn)
	ln = lk - lm*ll
	lo = 65535
	lp = 100
	lq = base.I32_div_u_s(ln&lo, lp)
	Ho = int32(*(*uint16)(unsafe.Add(a, uint32(lq<<(uint(cQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Ho)
	Hp = int32(*(*uint16)(unsafe.Add(a, uint32((ln-lq*lp)&lo<<(uint(cQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(Hp)
	aX = i + 10
i:
	fk = aX
fB:
	am = fk - bO
	lr = d + 8
	bP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Hq = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if Hq == 1 {
		goto fC
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(Hw-bP) < uint32(am) {
		goto fD
	}
	lt = bP
fE:
	fl = lt + am
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = fl
	if uint32(fl) < uint32(bP) {
		goto fF
	}
	if bO != 0 {
		goto fG
	}
	ds = 1
fH:
	lu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if lu != 0 {
		goto fI
	}
	lv = 2
fJ:
	lw = bP<<1 + lv
	if uint32(am) <= 15 {
		goto fK
	}
	m.StepsLeft = b - 1
	Fn315(m, ds, am, lw, fl-bP)
	a = m.M
	b = m.StepsLeft
al:
	fo = 1
aS:
	if fo == 0 {
		goto U
	}
	ly = 1
	if h == ly {
		dy = ly
		goto am
	}
	fp = 1
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if HA != 0 {
		goto fM
	}
fN:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	HC = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if HC != 0 {
		goto fO
	}
fP:
	HV = *(*int32)(unsafe.Add(a, uint32(J)))
	HW = *(*int32)(unsafe.Add(a, uint32(HV+40)))
	fu = int32(*(*int8)(unsafe.Add(a, uint32(HW+fp))))
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = lL
	cF = bc + 12
	if fu < lL {
		goto fQ
	}
	j = cF
	D = fu
fR:
	lM = dp - j
	if lM <= 9 {
		goto fS
	}
fT:
	if uint32(D) <= 999999 {
		goto fU
	}
	if uint32(D) <= 99999999 {
		goto fV
	}
	fA = base.I32_div_u_s(D, int32(100000000))
	if uint32(D) <= 999999999 {
		goto fW
	}
	cS = 1
	Ip = int32(*(*uint16)(unsafe.Add(a, uint32(fA<<(uint(cS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Ip)
	mp = D - fA*100000000
	mq = 1000000
	mr = base.I32_div_u_s(mp, mq)
	Iq = int32(*(*uint16)(unsafe.Add(a, uint32(mr<<(uint(cS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(Iq)
	ms = mp - mr*mq
	mt = 10000
	mu = base.I32_div_u_s(ms, mt)
	Ir = int32(*(*uint16)(unsafe.Add(a, uint32(mu<<(uint(cS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(Ir)
	mv = ms - mu*mt
	mw = 65535
	mx = 100
	my = base.I32_div_u_s(mv&mw, mx)
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(my<<(uint(cS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Is)
	It = int32(*(*uint16)(unsafe.Add(a, uint32((mv-my*mx)&mw<<(uint(cS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(It)
	aY = j + 10
j:
	fB = aY
fX:
	ao = fB - cF
	mz = d + 8
	bR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Iu = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if Iu == 1 {
		goto fY
	}
	IA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(IA-bR) < uint32(ao) {
		goto fZ
	}
	mB = bR
f0:
	fC = mB + ao
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = fC
	if uint32(fC) < uint32(bR) {
		goto f1
	}
	if cF != 0 {
		goto f2
	}
	dx = 1
f3:
	mC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if mC != 0 {
		goto f4
	}
	mD = 2
f5:
	mE = bR<<1 + mD
	if uint32(ao) <= 15 {
		goto f6
	}
	m.StepsLeft = b - 1
	Fn315(m, dx, ao, mE, fC-bR)
	a = m.M
	b = m.StepsLeft
an:
	fF = 1
aT:
	if fF == 0 {
		goto U
	}
	mG = 1
	mH = fp + mG
	if mH != h {
		fp = mH
		goto fL
	}
	dy = mG
am:
	m.G0 = bc + 16
	if dy != 0 {
		goto b
	}
	I = 0
	goto a
cs:
	kC = 25494080
	goto ct
cu:
	kD = 25493792
	goto cv
fr:
	dy = 1
	goto am
U:
	dy = 0
	goto am
fs:
	m.StepsLeft = b - 1
	GP = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if GP == 0 {
		goto U
	}
	goto ft
fu:
	GS = 45
	*(*uint8)(unsafe.Add(a, uint32(bc)+12)) = uint8(GS)
	i = kE
	C = 0 - fd
	goto fv
fw:
	kH = 1
	kI = int32(uint32((32-base.I32_clz(C|kH))*1233) >> 12)
	GT = *(*int32)(unsafe.Add(a, uint32(kI<<2)+uint32(_consts[14])))
	if kG < kI-base.B2i32(uint32(C) < uint32(GT))+kH {
		fk = dp
		goto fB
	}
	goto fx
fy:
	if uint32(C) <= 9999 {
		goto f7
	}
	ff = base.I32_div_u_s(C, int32(10000))
	if uint32(C) <= 99999 {
		goto f8
	}
	fg = 1
	G5 = int32(*(*uint16)(unsafe.Add(a, uint32(ff<<(uint(fg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(G5)
	kP = C - ff*10000
	kQ = 65535
	kR = 100
	kS = base.I32_div_u_s(kP&kQ, kR)
	G6 = int32(*(*uint16)(unsafe.Add(a, uint32(kS<<(uint(fg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(G6)
	G7 = int32(*(*uint16)(unsafe.Add(a, uint32((kP-kS*kR)&kQ<<(uint(fg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(G7)
	aX = i + 6
	goto i
f7:
	if uint32(C) <= 99 {
		goto f9
	}
	kJ = C & 65535
	fe = base.I32_div_u_s(kJ, int32(100))
	if uint32(C) <= 999 {
		goto ga
	}
	kK = 1
	GZ = int32(*(*uint16)(unsafe.Add(a, uint32(fe<<(uint(kK)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(GZ)
	G1 = int32(*(*uint16)(unsafe.Add(a, uint32((C-fe*100)&65535<<(uint(kK)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(G1)
	aX = i + 4
	goto i
f9:
	if !(uint32(C) <= 9) {
		GV = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(GV)
		aX = i + 2
		goto i
	}
	GU = C | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(GU)
	aX = i + 1
	goto i
ga:
	GW = fe | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(GW)
	GX = base.I32_rem_u_s(kJ, int32(100))
	GY = int32(*(*uint16)(unsafe.Add(a, uint32(GX<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(GY)
	aX = i + 3
	goto i
f8:
	G2 = ff | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(G2)
	kL = base.I32_rem_u_s(C, int32(10000))
	kM = 100
	kN = base.I32_div_u_s(kL, kM)
	kO = 1
	G3 = int32(*(*uint16)(unsafe.Add(a, uint32(kN<<(uint(kO)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(G3)
	G4 = int32(*(*uint16)(unsafe.Add(a, uint32((kL-kN*kM)&65535<<(uint(kO)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+3)) = uint16(G4)
	aX = i + 5
	goto i
fz:
	fh = base.I32_div_u_s(C, int32(1000000))
	if !(uint32(C) <= 9999999) {
		dq = 1
		Hc = int32(*(*uint16)(unsafe.Add(a, uint32(fh<<(uint(dq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Hc)
		k0 = C - fh*1000000
		k1 = 10000
		k2 = base.I32_div_u_s(k0, k1)
		Hd = int32(*(*uint16)(unsafe.Add(a, uint32(k2<<(uint(dq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Hd)
		k3 = k0 - k2*k1
		k4 = 65535
		k5 = 100
		k6 = base.I32_div_u_s(k3&k4, k5)
		He = int32(*(*uint16)(unsafe.Add(a, uint32(k6<<(uint(dq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(He)
		Hf = int32(*(*uint16)(unsafe.Add(a, uint32((k3-k6*k5)&k4<<(uint(dq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Hf)
		aX = i + 8
		goto i
	}
	G8 = fh + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(G8)
	kT = base.I32_rem_u_s(C, int32(1000000))
	kU = 10000
	kV = base.I32_div_u_s(kT, kU)
	fi = 1
	G9 = int32(*(*uint16)(unsafe.Add(a, uint32(kV<<(uint(fi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(G9)
	kW = kT - kV*kU
	kX = 65535
	kY = 100
	kZ = base.I32_div_u_s(kW&kX, kY)
	Ha = int32(*(*uint16)(unsafe.Add(a, uint32(kZ<<(uint(fi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+3)) = uint16(Ha)
	Hb = int32(*(*uint16)(unsafe.Add(a, uint32((kW-kZ*kY)&kX<<(uint(fi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+5)) = uint16(Hb)
	aX = i + 7
	goto i
fA:
	Hg = fj | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Hg)
	k7 = base.I32_rem_u_s(C, int32(100000000))
	k8 = 1000000
	k9 = base.I32_div_u_s(k7, k8)
	dr = 1
	Hh = int32(*(*uint16)(unsafe.Add(a, uint32(k9<<(uint(dr)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(Hh)
	la = k7 - k9*k8
	lb = 10000
	lc = base.I32_div_u_s(la, lb)
	Hi = int32(*(*uint16)(unsafe.Add(a, uint32(lc<<(uint(dr)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+3)) = uint16(Hi)
	ld = la - lc*lb
	le = 65535
	lf = 100
	lg = base.I32_div_u_s(ld&le, lf)
	Hj = int32(*(*uint16)(unsafe.Add(a, uint32(lg<<(uint(dr)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+5)) = uint16(Hj)
	Hk = int32(*(*uint16)(unsafe.Add(a, uint32((ld-lg*lf)&le<<(uint(dr)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+7)) = uint16(Hk)
	aX = i + 9
	goto i
fF:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	Hr = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(Hr) < uint32(am+bP) {
		goto gb
	}
	ls = bP
gc:
	if am != 0 {
		goto gd
	}
ge:
	Hv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Hv + am
	goto al
gb:
	m.StepsLeft = b - 1
	Hs = Fn1105(m, lr, am)
	a = m.M
	b = m.StepsLeft
	if Hs != 0 {
		Ht = *(*int32)(unsafe.Add(a, uint32(p)+16))
		ls = Ht
		goto gc
	}
	fo = 0
	goto aS
gd:
	Hu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, Hu+ls, bO, am)
	goto ge
fD:
	m.StepsLeft = b - 1
	Hx = Fn1106(m, lr, am)
	a = m.M
	b = m.StepsLeft
	if Hx != 0 {
		Hy = *(*int32)(unsafe.Add(a, uint32(p)+16))
		lt = Hy
		goto fE
	}
	fo = 0
	goto aS
fG:
	ds = bO
	goto fH
fI:
	lv = lu
	goto fJ
fK:
	if bO == fk {
		goto al
	}
	fm = lw
	fn = ds
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	*(*uint16)(unsafe.Add(a, uint32(fm))) = uint16(Hz)
	lx = fn + 1
	if uint32(lx) < uint32(am+ds) {
		fm = fm + 2
		fn = lx
		goto gf
	}
	goto al
fM:
	m.StepsLeft = b - 1
	HB = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if HB == 0 {
		goto U
	}
	goto fN
fO:
	fq = d + 8
	HD = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if HD != 1 {
		goto aU
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if lz&1024 != 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	HK = Fn5134(m, p)
	a = m.M
	b = m.StepsLeft
	if HK != 0 {
		goto aU
	}
	br = 0
E:
	if br == 0 {
		goto U
	}
	goto fP
aU:
	HL = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if lD&64 != 0 {
		goto gh
	}
	dt = HL
gi:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if lD&1024 != 0 {
		goto gj
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(HQ) < uint32(an+bQ) {
		goto gk
	}
	lJ = bQ
gl:
	lK = an << 1
	if lK != 0 {
		goto gm
	}
gn:
	HU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = HU + an
gp:
	br = 1
	goto E
gg:
	HE = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	HF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	lA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if uint32(HF) < uint32(lA+cR) {
		goto gq
	}
	lB = lA
gr:
	if cR != 0 {
		goto gs
	}
gt:
	HJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = HJ + cR
	br = 1
	goto E
gq:
	m.StepsLeft = b - 1
	HG = Fn1105(m, fq, cR)
	a = m.M
	b = m.StepsLeft
	if HG != 0 {
		HH = *(*int32)(unsafe.Add(a, uint32(p)+16))
		lB = HH
		goto gr
	}
	br = 0
	goto E
gs:
	HI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if lz&64 != 0 {
		goto gu
	}
	lC = HE
gv:
	base.MemoryCopy(m, HI+lB, lC, cR)
	goto gt
gu:
	lC = bd + 8
	goto gv
gh:
	dt = bd + 8
	goto gi
gw:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	HM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(HM-bQ) < uint32(an) {
		goto gx
	}
	lE = bQ
gy:
	fr = lE + an
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = fr
	if uint32(fr) < uint32(bQ) {
		goto gw
	}
	if dt != 0 {
		goto gz
	}
	du = 1
gA:
	lF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if lF != 0 {
		goto gB
	}
	lG = 2
gC:
	lH = bQ<<1 + lG
	if uint32(an) <= 15 {
		goto gD
	}
	m.StepsLeft = b - 1
	Fn315(m, du, an, lH, fr-bQ)
	a = m.M
	b = m.StepsLeft
	br = 1
	goto E
gx:
	m.StepsLeft = b - 1
	HN = Fn1106(m, fq, an)
	a = m.M
	b = m.StepsLeft
	if HN != 0 {
		HO = *(*int32)(unsafe.Add(a, uint32(p)+16))
		lE = HO
		goto gy
	}
	br = 0
	goto E
gz:
	du = dt
	goto gA
gB:
	lG = lF
	goto gC
gD:
	if an == 0 {
		goto gE
	}
	fs = lH
	ft = du
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	*(*uint16)(unsafe.Add(a, uint32(fs))) = uint16(HP)
	lI = ft + 1
	if uint32(lI) < uint32(du+an) {
		fs = fs + 2
		ft = lI
		goto gF
	}
	goto gp
gE:
	br = 1
	goto E
gk:
	m.StepsLeft = b - 1
	HR = Fn1106(m, fq, an)
	a = m.M
	b = m.StepsLeft
	if HR != 0 {
		HS = *(*int32)(unsafe.Add(a, uint32(p)+16))
		lJ = HS
		goto gl
	}
	br = 0
	goto E
gm:
	HT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, HT+lJ<<1, dt, lK)
	goto gn
fQ:
	HX = 45
	*(*uint8)(unsafe.Add(a, uint32(bc)+12)) = uint8(HX)
	j = kE
	D = 0 - fu
	goto fR
fS:
	lN = 1
	lO = int32(uint32((32-base.I32_clz(D|lN))*1233) >> 12)
	HY = *(*int32)(unsafe.Add(a, uint32(lO<<2)+uint32(_consts[14])))
	if lM < lO-base.B2i32(uint32(D) < uint32(HY))+lN {
		fB = dp
		goto fX
	}
	goto fT
fU:
	if uint32(D) <= 9999 {
		goto gG
	}
	fw = base.I32_div_u_s(D, int32(10000))
	if uint32(D) <= 99999 {
		goto gH
	}
	fx = 1
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(fw<<(uint(fx)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(H9)
	lV = D - fw*10000
	lW = 65535
	lX = 100
	lY = base.I32_div_u_s(lV&lW, lX)
	Ia = int32(*(*uint16)(unsafe.Add(a, uint32(lY<<(uint(fx)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(Ia)
	Ib = int32(*(*uint16)(unsafe.Add(a, uint32((lV-lY*lX)&lW<<(uint(fx)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(Ib)
	aY = j + 6
	goto j
gG:
	if uint32(D) <= 99 {
		goto gI
	}
	lP = D & 65535
	fv = base.I32_div_u_s(lP, int32(100))
	if uint32(D) <= 999 {
		goto gJ
	}
	lQ = 1
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(fv<<(uint(lQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(H4)
	H5 = int32(*(*uint16)(unsafe.Add(a, uint32((D-fv*100)&65535<<(uint(lQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(H5)
	aY = j + 4
	goto j
gI:
	if !(uint32(D) <= 9) {
		H0 = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(H0)
		aY = j + 2
		goto j
	}
	HZ = D | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(HZ)
	aY = j + 1
	goto j
gJ:
	H1 = fv | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H1)
	H2 = base.I32_rem_u_s(lP, int32(100))
	H3 = int32(*(*uint16)(unsafe.Add(a, uint32(H2<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(H3)
	aY = j + 3
	goto j
gH:
	H6 = fw | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H6)
	lR = base.I32_rem_u_s(D, int32(10000))
	lS = 100
	lT = base.I32_div_u_s(lR, lS)
	lU = 1
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(lT<<(uint(lU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(H7)
	H8 = int32(*(*uint16)(unsafe.Add(a, uint32((lR-lT*lS)&65535<<(uint(lU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+3)) = uint16(H8)
	aY = j + 5
	goto j
fV:
	fy = base.I32_div_u_s(D, int32(1000000))
	if !(uint32(D) <= 9999999) {
		dv = 1
		Ig = int32(*(*uint16)(unsafe.Add(a, uint32(fy<<(uint(dv)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Ig)
		l8 = D - fy*1000000
		l9 = 10000
		ma = base.I32_div_u_s(l8, l9)
		Ih = int32(*(*uint16)(unsafe.Add(a, uint32(ma<<(uint(dv)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(Ih)
		mb = l8 - ma*l9
		mc = 65535
		md = 100
		me = base.I32_div_u_s(mb&mc, md)
		Ii = int32(*(*uint16)(unsafe.Add(a, uint32(me<<(uint(dv)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(Ii)
		Ij = int32(*(*uint16)(unsafe.Add(a, uint32((mb-me*md)&mc<<(uint(dv)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Ij)
		aY = j + 8
		goto j
	}
	Ic = fy + 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Ic)
	lZ = base.I32_rem_u_s(D, int32(1000000))
	l2 = 10000
	l3 = base.I32_div_u_s(lZ, l2)
	fz = 1
	Id = int32(*(*uint16)(unsafe.Add(a, uint32(l3<<(uint(fz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(Id)
	l4 = lZ - l3*l2
	l5 = 65535
	l6 = 100
	l7 = base.I32_div_u_s(l4&l5, l6)
	Ie = int32(*(*uint16)(unsafe.Add(a, uint32(l7<<(uint(fz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+3)) = uint16(Ie)
	If = int32(*(*uint16)(unsafe.Add(a, uint32((l4-l7*l6)&l5<<(uint(fz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+5)) = uint16(If)
	aY = j + 7
	goto j
fW:
	Ik = fA | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Ik)
	mf = base.I32_rem_u_s(D, int32(100000000))
	mg = 1000000
	mh = base.I32_div_u_s(mf, mg)
	dw = 1
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(mh<<(uint(dw)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(Il)
	mi = mf - mh*mg
	mj = 10000
	mk = base.I32_div_u_s(mi, mj)
	Im = int32(*(*uint16)(unsafe.Add(a, uint32(mk<<(uint(dw)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+3)) = uint16(Im)
	ml = mi - mk*mj
	mm = 65535
	mn = 100
	mo = base.I32_div_u_s(ml&mm, mn)
	In = int32(*(*uint16)(unsafe.Add(a, uint32(mo<<(uint(dw)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+5)) = uint16(In)
	Io = int32(*(*uint16)(unsafe.Add(a, uint32((ml-mo*mn)&mm<<(uint(dw)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+7)) = uint16(Io)
	aY = j + 9
	goto j
f1:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	Iv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(Iv) < uint32(ao+bR) {
		goto gK
	}
	mA = bR
gL:
	if ao != 0 {
		goto gM
	}
gN:
	Iz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Iz + ao
	goto an
gK:
	m.StepsLeft = b - 1
	Iw = Fn1105(m, mz, ao)
	a = m.M
	b = m.StepsLeft
	if Iw != 0 {
		Ix = *(*int32)(unsafe.Add(a, uint32(p)+16))
		mA = Ix
		goto gL
	}
	fF = 0
	goto aT
gM:
	Iy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, Iy+mA, cF, ao)
	goto gN
fZ:
	m.StepsLeft = b - 1
	IB = Fn1106(m, mz, ao)
	a = m.M
	b = m.StepsLeft
	if IB != 0 {
		IC = *(*int32)(unsafe.Add(a, uint32(p)+16))
		mB = IC
		goto f0
	}
	fF = 0
	goto aT
f2:
	dx = cF
	goto f3
f4:
	mD = mC
	goto f5
f6:
	if cF == fB {
		goto an
	}
	fD = mE
	fE = dx
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ID = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	*(*uint16)(unsafe.Add(a, uint32(fD))) = uint16(ID)
	mF = fE + 1
	if uint32(mF) < uint32(ao+dx) {
		fD = fD + 2
		fE = mF
		goto gO
	}
	goto an
fq:
	bt = 1
	goto D
aR:
	IH = *(*int32)(unsafe.Add(a, uint32(J)))
	II = *(*int32)(unsafe.Add(a, uint32(IH+40)))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(II))))
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(bs)+14)) = uint8(fH)
	*(*uint16)(unsafe.Add(a, uint32(bs)+12)) = uint16(fH)
	mJ = bs + 12
	m.StepsLeft = b - 1
	IK = Fn622(m, mJ, IJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	IL = Fn1520(m, fG, mJ, IK)
	a = m.M
	b = m.StepsLeft
	if IL == fH {
		goto gP
	}
	mK = 1
	if h == mK {
		bt = mK
		goto D
	}
	fI = 1
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if IM == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	IN = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if IN != 0 {
		goto aV
	}
	bt = 0
	goto D
gP:
	bt = 0
	goto D
gR:
	bt = mN
	goto D
aV:
	mL = *(*int32)(unsafe.Add(a, uint32(ak)))
	IO = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	if IO == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	IP = Fn1104(m, fG, mL)
	a = m.M
	b = m.StepsLeft
	if IP == 0 {
		bt = 0
		goto D
	}
gS:
	IQ = *(*int32)(unsafe.Add(a, uint32(J)))
	IR = *(*int32)(unsafe.Add(a, uint32(IQ+40)))
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(IR+fI))))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(bs)+14)) = uint8(dz)
	*(*uint16)(unsafe.Add(a, uint32(bs)+12)) = uint16(dz)
	mM = bs + 12
	m.StepsLeft = b - 1
	IT = Fn622(m, mM, IS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	IU = Fn1520(m, fG, mM, IT)
	a = m.M
	b = m.StepsLeft
	if IU == dz {
		bt = dz
		goto D
	}
	mN = 1
	mO = fI + mN
	if h != mO {
		fI = mO
		goto gQ
	}
	goto gR
T:
	dJ = 0
	goto ai
eL:
	m.StepsLeft = b - 1
	IX = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if IX == 0 {
		goto T
	}
	goto eM
eN:
	I0 = 45
	*(*uint8)(unsafe.Add(a, uint32(al)+8)) = uint8(I0)
	k = mP
	E = 0 - fJ
	goto eO
eP:
	mR = 1
	mS = int32(uint32((32-base.I32_clz(E|mR))*1233) >> 12)
	I1 = *(*int32)(unsafe.Add(a, uint32(mS<<2)+uint32(_consts[14])))
	if mQ < mS-base.B2i32(uint32(E) < uint32(I1))+mR {
		fR = dA
		goto eU
	}
	goto eQ
eR:
	if uint32(E) <= 9999 {
		goto gT
	}
	fM = base.I32_div_u_s(E, int32(10000))
	if uint32(E) <= 99999 {
		goto gU
	}
	fN = 1
	Jc = int32(*(*uint16)(unsafe.Add(a, uint32(fM<<(uint(fN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Jc)
	mZ = E - fM*10000
	m0 = 65535
	m1 = 100
	m2 = base.I32_div_u_s(mZ&m0, m1)
	Jd = int32(*(*uint16)(unsafe.Add(a, uint32(m2<<(uint(fN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(Jd)
	Je = int32(*(*uint16)(unsafe.Add(a, uint32((mZ-m2*m1)&m0<<(uint(fN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(Je)
	aZ = k + 6
	goto g
gT:
	if uint32(E) <= 99 {
		goto gV
	}
	mT = E & 65535
	fL = base.I32_div_u_s(mT, int32(100))
	if uint32(E) <= 999 {
		goto gW
	}
	mU = 1
	I7 = int32(*(*uint16)(unsafe.Add(a, uint32(fL<<(uint(mU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(I7)
	I8 = int32(*(*uint16)(unsafe.Add(a, uint32((E-fL*100)&65535<<(uint(mU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(I8)
	aZ = k + 4
	goto g
gV:
	if !(uint32(E) <= 9) {
		I3 = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(I3)
		aZ = k + 2
		goto g
	}
	I2 = E | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I2)
	aZ = k + 1
	goto g
gW:
	I4 = fL | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I4)
	I5 = base.I32_rem_u_s(mT, int32(100))
	I6 = int32(*(*uint16)(unsafe.Add(a, uint32(I5<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+1)) = uint16(I6)
	aZ = k + 3
	goto g
gU:
	I9 = fM | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I9)
	mV = base.I32_rem_u_s(E, int32(10000))
	mW = 100
	mX = base.I32_div_u_s(mV, mW)
	mY = 1
	Ja = int32(*(*uint16)(unsafe.Add(a, uint32(mX<<(uint(mY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+1)) = uint16(Ja)
	Jb = int32(*(*uint16)(unsafe.Add(a, uint32((mV-mX*mW)&65535<<(uint(mY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+3)) = uint16(Jb)
	aZ = k + 5
	goto g
eS:
	fO = base.I32_div_u_s(E, int32(1000000))
	if !(uint32(E) <= 9999999) {
		dB = 1
		Jj = int32(*(*uint16)(unsafe.Add(a, uint32(fO<<(uint(dB)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Jj)
		na = E - fO*1000000
		nb = 10000
		nc = base.I32_div_u_s(na, nb)
		Jk = int32(*(*uint16)(unsafe.Add(a, uint32(nc<<(uint(dB)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(Jk)
		nd = na - nc*nb
		ne = 65535
		nf = 100
		ng = base.I32_div_u_s(nd&ne, nf)
		Jl = int32(*(*uint16)(unsafe.Add(a, uint32(ng<<(uint(dB)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(Jl)
		Jm = int32(*(*uint16)(unsafe.Add(a, uint32((nd-ng*nf)&ne<<(uint(dB)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(Jm)
		aZ = k + 8
		goto g
	}
	Jf = fO + 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Jf)
	m3 = base.I32_rem_u_s(E, int32(1000000))
	m4 = 10000
	m5 = base.I32_div_u_s(m3, m4)
	fP = 1
	Jg = int32(*(*uint16)(unsafe.Add(a, uint32(m5<<(uint(fP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+1)) = uint16(Jg)
	m6 = m3 - m5*m4
	m7 = 65535
	m8 = 100
	m9 = base.I32_div_u_s(m6&m7, m8)
	Jh = int32(*(*uint16)(unsafe.Add(a, uint32(m9<<(uint(fP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+3)) = uint16(Jh)
	Ji = int32(*(*uint16)(unsafe.Add(a, uint32((m6-m9*m8)&m7<<(uint(fP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+5)) = uint16(Ji)
	aZ = k + 7
	goto g
eT:
	Jn = fQ | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Jn)
	nh = base.I32_rem_u_s(E, int32(100000000))
	ni = 1000000
	nj = base.I32_div_u_s(nh, ni)
	dC = 1
	Jo = int32(*(*uint16)(unsafe.Add(a, uint32(nj<<(uint(dC)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+1)) = uint16(Jo)
	nk = nh - nj*ni
	nl = 10000
	nm = base.I32_div_u_s(nk, nl)
	Jp = int32(*(*uint16)(unsafe.Add(a, uint32(nm<<(uint(dC)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+3)) = uint16(Jp)
	nn = nk - nm*nl
	no = 65535
	np = 100
	nq = base.I32_div_u_s(nn&no, np)
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(nq<<(uint(dC)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+5)) = uint16(Jq)
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32((nn-nq*np)&no<<(uint(dC)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+7)) = uint16(Jr)
	aZ = k + 9
	goto g
eY:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	Jy = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(Jy) < uint32(ap+bS) {
		goto gX
	}
	nC = bS
gY:
	if ap != 0 {
		goto gZ
	}
g0:
	JC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = JC + ap
	goto aj
gX:
	m.StepsLeft = b - 1
	Jz = Fn1105(m, nB, ap)
	a = m.M
	b = m.StepsLeft
	if Jz != 0 {
		JA = *(*int32)(unsafe.Add(a, uint32(q)+16))
		nC = JA
		goto gY
	}
	fV = 0
	goto aP
gZ:
	JB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, JB+nC, cG, ap)
	goto g0
eW:
	m.StepsLeft = b - 1
	JE = Fn1106(m, nB, ap)
	a = m.M
	b = m.StepsLeft
	if JE != 0 {
		JF = *(*int32)(unsafe.Add(a, uint32(q)+16))
		nD = JF
		goto eX
	}
	fV = 0
	goto aP
eZ:
	dD = cG
	goto e0
e1:
	nF = nE
	goto e2
e3:
	if cG == fR {
		goto aj
	}
	fT = nG
	fU = dD
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint16)(unsafe.Add(a, uint32(fT))) = uint16(JG)
	nH = fU + 1
	if uint32(nH) < uint32(ap+dD) {
		fT = fT + 2
		fU = nH
		goto g1
	}
	goto aj
e5:
	m.StepsLeft = b - 1
	JI = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if JI == 0 {
		goto T
	}
	goto e6
e7:
	fX = d + 8
	JK = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if JK != 1 {
		goto aW
	}
	nK = *(*int32)(unsafe.Add(a, uint32(be)))
	if nK&1024 != 0 {
		goto g2
	}
	m.StepsLeft = b - 1
	JR = Fn5134(m, q)
	a = m.M
	b = m.StepsLeft
	if JR != 0 {
		goto aW
	}
	bu = 0
F:
	if bu == 0 {
		goto T
	}
	goto e8
aW:
	JS = *(*int32)(unsafe.Add(a, uint32(be)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(be)))
	if nO&64 != 0 {
		goto g3
	}
	dE = JS
g4:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if nO&1024 != 0 {
		goto g5
	}
	JX = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(JX) < uint32(aq+bT) {
		goto g6
	}
	nU = bT
g7:
	nV = aq << 1
	if nV != 0 {
		goto g8
	}
g9:
	J1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J1 + aq
ha:
	bu = 1
	goto F
g2:
	JL = *(*int32)(unsafe.Add(a, uint32(be)+8))
	JM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	nL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if uint32(JM) < uint32(nL+cU) {
		goto hb
	}
	nM = nL
hc:
	if cU != 0 {
		goto hd
	}
he:
	JQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = JQ + cU
	bu = 1
	goto F
hb:
	m.StepsLeft = b - 1
	JN = Fn1105(m, fX, cU)
	a = m.M
	b = m.StepsLeft
	if JN != 0 {
		JO = *(*int32)(unsafe.Add(a, uint32(q)+16))
		nM = JO
		goto hc
	}
	bu = 0
	goto F
hd:
	JP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nK&64 != 0 {
		goto hf
	}
	nN = JL
hg:
	base.MemoryCopy(m, JP+nM, nN, cU)
	goto he
hf:
	nN = be + 8
	goto hg
g3:
	dE = be + 8
	goto g4
hh:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	JT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(JT-bT) < uint32(aq) {
		goto hi
	}
	nP = bT
hj:
	fY = nP + aq
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = fY
	if uint32(fY) < uint32(bT) {
		goto hh
	}
	if dE != 0 {
		goto hk
	}
	dF = 1
hl:
	nQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nQ != 0 {
		goto hm
	}
	nR = 2
hn:
	nS = bT<<1 + nR
	if uint32(aq) <= 15 {
		goto ho
	}
	m.StepsLeft = b - 1
	Fn315(m, dF, aq, nS, fY-bT)
	a = m.M
	b = m.StepsLeft
	bu = 1
	goto F
hi:
	m.StepsLeft = b - 1
	JU = Fn1106(m, fX, aq)
	a = m.M
	b = m.StepsLeft
	if JU != 0 {
		JV = *(*int32)(unsafe.Add(a, uint32(q)+16))
		nP = JV
		goto hj
	}
	bu = 0
	goto F
hk:
	dF = dE
	goto hl
hm:
	nR = nQ
	goto hn
ho:
	if aq == 0 {
		goto hp
	}
	fZ = nS
	f0 = dF
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	*(*uint16)(unsafe.Add(a, uint32(fZ))) = uint16(JW)
	nT = f0 + 1
	if uint32(nT) < uint32(dF+aq) {
		fZ = fZ + 2
		f0 = nT
		goto hq
	}
	goto ha
hp:
	bu = 1
	goto F
g6:
	m.StepsLeft = b - 1
	JY = Fn1106(m, fX, aq)
	a = m.M
	b = m.StepsLeft
	if JY != 0 {
		JZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
		nU = JZ
		goto g7
	}
	bu = 0
	goto F
g8:
	J0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, J0+nU<<1, dE, nV)
	goto g9
e9:
	J4 = 45
	*(*uint8)(unsafe.Add(a, uint32(al)+8)) = uint8(J4)
	l = mP
	F = 0 - f1
	goto fa
fb:
	nX = 1
	nY = int32(uint32((32-base.I32_clz(F|nX))*1233) >> 12)
	J5 = *(*int32)(unsafe.Add(a, uint32(nY<<2)+uint32(_consts[14])))
	if nW < nY-base.B2i32(uint32(F) < uint32(J5))+nX {
		f9 = dA
		goto fg
	}
	goto fc
fd:
	if uint32(F) <= 9999 {
		goto hr
	}
	f4 = base.I32_div_u_s(F, int32(10000))
	if uint32(F) <= 99999 {
		goto hs
	}
	f5 = 1
	Kg = int32(*(*uint16)(unsafe.Add(a, uint32(f4<<(uint(f5)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Kg)
	n5 = F - f4*10000
	n6 = 65535
	n7 = 100
	n8 = base.I32_div_u_s(n5&n6, n7)
	Kh = int32(*(*uint16)(unsafe.Add(a, uint32(n8<<(uint(f5)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Kh)
	Ki = int32(*(*uint16)(unsafe.Add(a, uint32((n5-n8*n7)&n6<<(uint(f5)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Ki)
	a0 = l + 6
	goto h
hr:
	if uint32(F) <= 99 {
		goto ht
	}
	nZ = F & 65535
	f3 = base.I32_div_u_s(nZ, int32(100))
	if uint32(F) <= 999 {
		goto hu
	}
	n0 = 1
	Kb = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<(uint(n0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Kb)
	Kc = int32(*(*uint16)(unsafe.Add(a, uint32((F-f3*100)&65535<<(uint(n0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Kc)
	a0 = l + 4
	goto h
ht:
	if !(uint32(F) <= 9) {
		J7 = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(J7)
		a0 = l + 2
		goto h
	}
	J6 = F | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J6)
	a0 = l + 1
	goto h
hu:
	J8 = f3 | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J8)
	J9 = base.I32_rem_u_s(nZ, int32(100))
	Ka = int32(*(*uint16)(unsafe.Add(a, uint32(J9<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(Ka)
	a0 = l + 3
	goto h
hs:
	Kd = f4 | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Kd)
	n1 = base.I32_rem_u_s(F, int32(10000))
	n2 = 100
	n3 = base.I32_div_u_s(n1, n2)
	n4 = 1
	Ke = int32(*(*uint16)(unsafe.Add(a, uint32(n3<<(uint(n4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(Ke)
	Kf = int32(*(*uint16)(unsafe.Add(a, uint32((n1-n3*n2)&65535<<(uint(n4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+3)) = uint16(Kf)
	a0 = l + 5
	goto h
fe:
	f6 = base.I32_div_u_s(F, int32(1000000))
	if !(uint32(F) <= 9999999) {
		dG = 1
		Kn = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<(uint(dG)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Kn)
		og = F - f6*1000000
		oh = 10000
		oi = base.I32_div_u_s(og, oh)
		Ko = int32(*(*uint16)(unsafe.Add(a, uint32(oi<<(uint(dG)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Ko)
		oj = og - oi*oh
		ok = 65535
		ol = 100
		om = base.I32_div_u_s(oj&ok, ol)
		Kp = int32(*(*uint16)(unsafe.Add(a, uint32(om<<(uint(dG)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Kp)
		Kq = int32(*(*uint16)(unsafe.Add(a, uint32((oj-om*ol)&ok<<(uint(dG)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(Kq)
		a0 = l + 8
		goto h
	}
	Kj = f6 + 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Kj)
	n9 = base.I32_rem_u_s(F, int32(1000000))
	oa = 10000
	ob = base.I32_div_u_s(n9, oa)
	f7 = 1
	Kk = int32(*(*uint16)(unsafe.Add(a, uint32(ob<<(uint(f7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(Kk)
	oc = n9 - ob*oa
	od = 65535
	oe = 100
	of = base.I32_div_u_s(oc&od, oe)
	Kl = int32(*(*uint16)(unsafe.Add(a, uint32(of<<(uint(f7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+3)) = uint16(Kl)
	Km = int32(*(*uint16)(unsafe.Add(a, uint32((oc-of*oe)&od<<(uint(f7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(Km)
	a0 = l + 7
	goto h
ff:
	Kr = f8 | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Kr)
	on = base.I32_rem_u_s(F, int32(100000000))
	oo = 1000000
	op = base.I32_div_u_s(on, oo)
	dH = 1
	Ks = int32(*(*uint16)(unsafe.Add(a, uint32(op<<(uint(dH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+1)) = uint16(Ks)
	oq = on - op*oo
	or = 10000
	os = base.I32_div_u_s(oq, or)
	Kt = int32(*(*uint16)(unsafe.Add(a, uint32(os<<(uint(dH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+3)) = uint16(Kt)
	ot = oq - os*or
	ou = 65535
	ov = 100
	ow = base.I32_div_u_s(ot&ou, ov)
	Ku = int32(*(*uint16)(unsafe.Add(a, uint32(ow<<(uint(dH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(Ku)
	Kv = int32(*(*uint16)(unsafe.Add(a, uint32((ot-ow*ov)&ou<<(uint(dH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+7)) = uint16(Kv)
	a0 = l + 9
	goto h
fk:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	KC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(KC) < uint32(ar+bU) {
		goto hv
	}
	oI = bU
hw:
	if ar != 0 {
		goto hx
	}
hy:
	KG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = KG + ar
	goto ak
hv:
	m.StepsLeft = b - 1
	KD = Fn1105(m, oH, ar)
	a = m.M
	b = m.StepsLeft
	if KD != 0 {
		KE = *(*int32)(unsafe.Add(a, uint32(q)+16))
		oI = KE
		goto hw
	}
	gd = 0
	goto aQ
hx:
	KF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, KF+oI, cH, ar)
	goto hy
fi:
	m.StepsLeft = b - 1
	KI = Fn1106(m, oH, ar)
	a = m.M
	b = m.StepsLeft
	if KI != 0 {
		KJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
		oJ = KJ
		goto fj
	}
	gd = 0
	goto aQ
fl:
	dI = cH
	goto fm
fn:
	oL = oK
	goto fo
fp:
	if cH == f9 {
		goto ak
	}
	gb = oM
	gc = dI
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	*(*uint16)(unsafe.Add(a, uint32(gb))) = uint16(KK)
	oN = gc + 1
	if uint32(oN) < uint32(ar+dI) {
		gb = gb + 2
		gc = oN
		goto hz
	}
	goto ak
eK:
	bw = 1
	goto C
aO:
	KO = *(*int32)(unsafe.Add(a, uint32(J)))
	KP = *(*int32)(unsafe.Add(a, uint32(KO+40)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(KP))))
	oQ = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(oQ)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oQ
	z = B + 8
	if uint32(Q) <= 999999 {
		goto hA
	}
	if uint32(Q) <= 99999999 {
		goto hB
	}
	gj = base.I32_div_u_s(Q, int32(100000000))
	if uint32(Q) <= 999999999 {
		goto hC
	}
	cW = 1
	Lg = int32(*(*uint16)(unsafe.Add(a, uint32(gj<<(uint(cW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(Lg)
	pp = Q - gj*100000000
	pq = 1000000
	pr = base.I32_div_u_s(pp, pq)
	Lh = int32(*(*uint16)(unsafe.Add(a, uint32(pr<<(uint(cW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(Lh)
	ps = pp - pr*pq
	pt = 10000
	pu = base.I32_div_u_s(ps, pt)
	Li = int32(*(*uint16)(unsafe.Add(a, uint32(pu<<(uint(cW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(Li)
	pv = ps - pu*pt
	pw = 65535
	px = 100
	py = base.I32_div_u_s(pv&pw, px)
	Lj = int32(*(*uint16)(unsafe.Add(a, uint32(py<<(uint(cW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(Lj)
	Lk = int32(*(*uint16)(unsafe.Add(a, uint32((pv-py*px)&pw<<(uint(cW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(Lk)
	as = B + 18
k:
	at = as - z
	pz = d + 8
	bV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Ll = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if Ll == 1 {
		goto hD
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(Lr-bV) < uint32(at) {
		goto hE
	}
	pB = bV
hF:
	gk = pB + at
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = gk
	if uint32(gk) < uint32(bV) {
		goto hG
	}
	if z != 0 {
		goto hH
	}
	dM = 1
hI:
	pC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if pC != 0 {
		goto hJ
	}
	pD = 2
hK:
	pE = bV<<1 + pD
	if uint32(at) <= 15 {
		goto hL
	}
	m.StepsLeft = b - 1
	Fn315(m, dM, at, pE, gk-bV)
	a = m.M
	b = m.StepsLeft
ao:
	gn = 1
aX:
	if gn == 0 {
		goto hM
	}
	if h == 1 {
		goto hN
	}
	pG = h - 1
	gp = 2
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Lv == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Lw = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Lw != 0 {
		goto aY
	}
	bw = 0
	goto C
hA:
	if uint32(Q) <= 9999 {
		goto hP
	}
	gf = base.I32_div_u_s(Q, int32(10000))
	if uint32(Q) <= 99999 {
		goto hQ
	}
	gg = 1
	K0 = int32(*(*uint16)(unsafe.Add(a, uint32(gf<<(uint(gg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(K0)
	oX = Q - gf*10000
	oY = 65535
	oZ = 100
	o0 = base.I32_div_u_s(oX&oY, oZ)
	K1 = int32(*(*uint16)(unsafe.Add(a, uint32(o0<<(uint(gg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(K1)
	K2 = int32(*(*uint16)(unsafe.Add(a, uint32((oX-o0*oZ)&oY<<(uint(gg)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(K2)
	as = B + 14
	goto k
hP:
	if uint32(Q) <= 99 {
		goto hR
	}
	oR = Q & 65535
	ge = base.I32_div_u_s(oR, int32(100))
	if uint32(Q) <= 999 {
		goto hS
	}
	oS = 1
	KV = int32(*(*uint16)(unsafe.Add(a, uint32(ge<<(uint(oS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(KV)
	KW = int32(*(*uint16)(unsafe.Add(a, uint32((Q-ge*100)&65535<<(uint(oS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(KW)
	as = B + 12
	goto k
hR:
	if !(uint32(Q) <= 9) {
		KR = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(KR)
		as = B + 10
		goto k
	}
	KQ = Q | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(KQ)
	as = B + 9
	goto k
hS:
	KS = ge | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(KS)
	KT = base.I32_rem_u_s(oR, int32(100))
	KU = int32(*(*uint16)(unsafe.Add(a, uint32(KT<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(KU)
	as = B + 11
	goto k
hQ:
	KX = gf | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(KX)
	oT = base.I32_rem_u_s(Q, int32(10000))
	oU = 100
	oV = base.I32_div_u_s(oT, oU)
	oW = 1
	KY = int32(*(*uint16)(unsafe.Add(a, uint32(oV<<(uint(oW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(KY)
	KZ = int32(*(*uint16)(unsafe.Add(a, uint32((oT-oV*oU)&65535<<(uint(oW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+3)) = uint16(KZ)
	as = B + 13
	goto k
hB:
	gh = base.I32_div_u_s(Q, int32(1000000))
	if !(uint32(Q) <= 9999999) {
		dK = 1
		K7 = int32(*(*uint16)(unsafe.Add(a, uint32(gh<<(uint(dK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(K7)
		o8 = Q - gh*1000000
		o9 = 10000
		pa = base.I32_div_u_s(o8, o9)
		K8 = int32(*(*uint16)(unsafe.Add(a, uint32(pa<<(uint(dK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(K8)
		pb = o8 - pa*o9
		pc = 65535
		pd = 100
		pe = base.I32_div_u_s(pb&pc, pd)
		K9 = int32(*(*uint16)(unsafe.Add(a, uint32(pe<<(uint(dK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(K9)
		La = int32(*(*uint16)(unsafe.Add(a, uint32((pb-pe*pd)&pc<<(uint(dK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(La)
		as = B + 16
		goto k
	}
	K3 = gh + 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(K3)
	o1 = base.I32_rem_u_s(Q, int32(1000000))
	o2 = 10000
	o3 = base.I32_div_u_s(o1, o2)
	gi = 1
	K4 = int32(*(*uint16)(unsafe.Add(a, uint32(o3<<(uint(gi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(K4)
	o4 = o1 - o3*o2
	o5 = 65535
	o6 = 100
	o7 = base.I32_div_u_s(o4&o5, o6)
	K5 = int32(*(*uint16)(unsafe.Add(a, uint32(o7<<(uint(gi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+3)) = uint16(K5)
	K6 = int32(*(*uint16)(unsafe.Add(a, uint32((o4-o7*o6)&o5<<(uint(gi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+5)) = uint16(K6)
	as = B + 15
	goto k
hC:
	Lb = gj | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(Lb)
	pf = base.I32_rem_u_s(Q, int32(100000000))
	pg = 1000000
	ph = base.I32_div_u_s(pf, pg)
	dL = 1
	Lc = int32(*(*uint16)(unsafe.Add(a, uint32(ph<<(uint(dL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(Lc)
	pi = pf - ph*pg
	pj = 10000
	pk = base.I32_div_u_s(pi, pj)
	Ld = int32(*(*uint16)(unsafe.Add(a, uint32(pk<<(uint(dL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+3)) = uint16(Ld)
	pl = pi - pk*pj
	pm = 65535
	pn = 100
	po = base.I32_div_u_s(pl&pm, pn)
	Le = int32(*(*uint16)(unsafe.Add(a, uint32(po<<(uint(dL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+5)) = uint16(Le)
	Lf = int32(*(*uint16)(unsafe.Add(a, uint32((pl-po*pn)&pm<<(uint(dL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+7)) = uint16(Lf)
	as = B + 17
	goto k
hG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
hD:
	Lm = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(Lm) < uint32(at+bV) {
		goto hT
	}
	pA = bV
hU:
	if at != 0 {
		goto hV
	}
hW:
	Lq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Lq + at
	goto ao
hT:
	m.StepsLeft = b - 1
	Ln = Fn1105(m, pz, at)
	a = m.M
	b = m.StepsLeft
	if Ln != 0 {
		Lo = *(*int32)(unsafe.Add(a, uint32(r)+16))
		pA = Lo
		goto hU
	}
	gn = 0
	goto aX
hV:
	Lp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	base.MemoryCopy(m, Lp+pA, z, at)
	goto hW
hE:
	m.StepsLeft = b - 1
	Ls = Fn1106(m, pz, at)
	a = m.M
	b = m.StepsLeft
	if Ls != 0 {
		Lt = *(*int32)(unsafe.Add(a, uint32(r)+16))
		pB = Lt
		goto hF
	}
	gn = 0
	goto aX
hH:
	dM = z
	goto hI
hJ:
	pD = pC
	goto hK
hL:
	if z == as {
		goto ao
	}
	gl = pE
	gm = dM
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	*(*uint16)(unsafe.Add(a, uint32(gl))) = uint16(Lu)
	pF = gm + 1
	if uint32(pF) < uint32(at+dM) {
		gl = gl + 2
		gm = pF
		goto hX
	}
	goto ao
hM:
	bw = 0
	goto C
hN:
	bw = 1
	goto C
hY:
	bw = 1
	goto C
aY:
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	Lx = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if Lx == 0 {
		goto hZ
	}
	gq = d + 8
	Ly = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if Ly != 1 {
		goto aZ
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if pH&1024 != 0 {
		goto h0
	}
	m.StepsLeft = b - 1
	LF = Fn5134(m, r)
	a = m.M
	b = m.StepsLeft
	if LF != 0 {
		goto aZ
	}
	bv = 0
G:
	if bv == 0 {
		bw = 0
		goto C
	}
hZ:
	LQ = *(*int32)(unsafe.Add(a, uint32(J)))
	LR = *(*int32)(unsafe.Add(a, uint32(LQ+40)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(LR+gp))))
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = gu
	A = B + 8
	if uint32(R) <= 999999 {
		goto h1
	}
	if uint32(R) <= 99999999 {
		goto h2
	}
	gA = base.I32_div_u_s(R, int32(100000000))
	if uint32(R) <= 999999999 {
		goto h3
	}
	cY = 1
	Mq = int32(*(*uint16)(unsafe.Add(a, uint32(gA<<(uint(cY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(Mq)
	qr = R - gA*100000000
	qs = 1000000
	qt = base.I32_div_u_s(qr, qs)
	Mr = int32(*(*uint16)(unsafe.Add(a, uint32(qt<<(uint(cY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(Mr)
	qu = qr - qt*qs
	qv = 10000
	qw = base.I32_div_u_s(qu, qv)
	Ms = int32(*(*uint16)(unsafe.Add(a, uint32(qw<<(uint(cY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(Ms)
	qx = qu - qw*qv
	qy = 65535
	qz = 100
	qA = base.I32_div_u_s(qx&qy, qz)
	Mt = int32(*(*uint16)(unsafe.Add(a, uint32(qA<<(uint(cY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(Mt)
	Mu = int32(*(*uint16)(unsafe.Add(a, uint32((qx-qA*qz)&qy<<(uint(cY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(Mu)
	av = B + 18
l:
	aw = av - A
	qB = d + 8
	bX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Mv = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if Mv == 1 {
		goto h4
	}
	MB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(MB-bX) < uint32(aw) {
		goto h5
	}
	qD = bX
h6:
	gB = qD + aw
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = gB
	if uint32(gB) < uint32(bX) {
		goto h7
	}
	if A != 0 {
		goto h8
	}
	dR = 1
h9:
	qE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if qE != 0 {
		goto ia
	}
	qF = 2
ib:
	qG = bX<<1 + qF
	if uint32(aw) <= 15 {
		goto ic
	}
	m.StepsLeft = b - 1
	Fn315(m, dR, aw, qG, gB-bX)
	a = m.M
	b = m.StepsLeft
ap:
	gE = 1
a0:
	if gE == 0 {
		bw = gu
		goto C
	}
	qI = pG - 1
	if qI != 0 {
		pG = qI
		gp = gp + 2
		goto hO
	}
	goto hY
aZ:
	LG = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	pL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if pL&64 != 0 {
		goto id
	}
	dN = LG
ie:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	au = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if pL&1024 != 0 {
		goto ig
	}
	LL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(LL) < uint32(au+bW) {
		goto ih
	}
	pR = bW
ii:
	pS = au << 1
	if pS != 0 {
		goto ij
	}
ik:
	LP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = LP + au
il:
	bv = 1
	goto G
h0:
	Lz = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	LA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if uint32(LA) < uint32(pI+cX) {
		goto im
	}
	pJ = pI
in:
	if cX != 0 {
		goto io
	}
ip:
	LE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = LE + cX
	bv = 1
	goto G
im:
	m.StepsLeft = b - 1
	LB = Fn1105(m, gq, cX)
	a = m.M
	b = m.StepsLeft
	if LB != 0 {
		LC = *(*int32)(unsafe.Add(a, uint32(r)+16))
		pJ = LC
		goto in
	}
	bv = 0
	goto G
io:
	LD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if pH&64 != 0 {
		goto iq
	}
	pK = Lz
ir:
	base.MemoryCopy(m, LD+pJ, pK, cX)
	goto ip
iq:
	pK = bf + 8
	goto ir
id:
	dN = bf + 8
	goto ie
is:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	LH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(LH-bW) < uint32(au) {
		goto it
	}
	pM = bW
iu:
	gr = pM + au
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = gr
	if uint32(gr) < uint32(bW) {
		goto is
	}
	if dN != 0 {
		goto iv
	}
	dO = 1
iw:
	pN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if pN != 0 {
		goto ix
	}
	pO = 2
iy:
	pP = bW<<1 + pO
	if uint32(au) <= 15 {
		goto iz
	}
	m.StepsLeft = b - 1
	Fn315(m, dO, au, pP, gr-bW)
	a = m.M
	b = m.StepsLeft
	bv = 1
	goto G
it:
	m.StepsLeft = b - 1
	LI = Fn1106(m, gq, au)
	a = m.M
	b = m.StepsLeft
	if LI != 0 {
		LJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
		pM = LJ
		goto iu
	}
	bv = 0
	goto G
iv:
	dO = dN
	goto iw
ix:
	pO = pN
	goto iy
iz:
	if au == 0 {
		goto iA
	}
	gs = pP
	gt = dO
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	*(*uint16)(unsafe.Add(a, uint32(gs))) = uint16(LK)
	pQ = gt + 1
	if uint32(pQ) < uint32(dO+au) {
		gs = gs + 2
		gt = pQ
		goto iB
	}
	goto il
iA:
	bv = 1
	goto G
ih:
	m.StepsLeft = b - 1
	LM = Fn1106(m, gq, au)
	a = m.M
	b = m.StepsLeft
	if LM != 0 {
		LN = *(*int32)(unsafe.Add(a, uint32(r)+16))
		pR = LN
		goto ii
	}
	bv = 0
	goto G
ij:
	LO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	base.MemoryCopy(m, LO+pR<<1, dN, pS)
	goto ik
h1:
	if uint32(R) <= 9999 {
		goto iC
	}
	gw = base.I32_div_u_s(R, int32(10000))
	if uint32(R) <= 99999 {
		goto iD
	}
	gx = 1
	Ma = int32(*(*uint16)(unsafe.Add(a, uint32(gw<<(uint(gx)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(Ma)
	pZ = R - gw*10000
	p0 = 65535
	p1 = 100
	p2 = base.I32_div_u_s(pZ&p0, p1)
	Mb = int32(*(*uint16)(unsafe.Add(a, uint32(p2<<(uint(gx)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(Mb)
	Mc = int32(*(*uint16)(unsafe.Add(a, uint32((pZ-p2*p1)&p0<<(uint(gx)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(Mc)
	av = B + 14
	goto l
iC:
	if uint32(R) <= 99 {
		goto iE
	}
	pT = R & 65535
	gv = base.I32_div_u_s(pT, int32(100))
	if uint32(R) <= 999 {
		goto iF
	}
	pU = 1
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(gv<<(uint(pU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(LX)
	LY = int32(*(*uint16)(unsafe.Add(a, uint32((R-gv*100)&65535<<(uint(pU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(LY)
	av = B + 12
	goto l
iE:
	if !(uint32(R) <= 9) {
		LT = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(LT)
		av = B + 10
		goto l
	}
	LS = R | 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(LS)
	av = B + 9
	goto l
iF:
	LU = gv | 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(LU)
	LV = base.I32_rem_u_s(pT, int32(100))
	LW = int32(*(*uint16)(unsafe.Add(a, uint32(LV<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(LW)
	av = B + 11
	goto l
iD:
	LZ = gw | 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(LZ)
	pV = base.I32_rem_u_s(R, int32(10000))
	pW = 100
	pX = base.I32_div_u_s(pV, pW)
	pY = 1
	L0 = int32(*(*uint16)(unsafe.Add(a, uint32(pX<<(uint(pY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(L0)
	L8 = int32(*(*uint16)(unsafe.Add(a, uint32((pV-pX*pW)&65535<<(uint(pY)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+3)) = uint16(L8)
	av = B + 13
	goto l
h2:
	gy = base.I32_div_u_s(R, int32(1000000))
	if !(uint32(R) <= 9999999) {
		dP = 1
		Mh = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<(uint(dP)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(Mh)
		qa = R - gy*1000000
		qb = 10000
		qc = base.I32_div_u_s(qa, qb)
		Mi = int32(*(*uint16)(unsafe.Add(a, uint32(qc<<(uint(dP)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(Mi)
		qd = qa - qc*qb
		qe = 65535
		qf = 100
		qg = base.I32_div_u_s(qd&qe, qf)
		Mj = int32(*(*uint16)(unsafe.Add(a, uint32(qg<<(uint(dP)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(Mj)
		Mk = int32(*(*uint16)(unsafe.Add(a, uint32((qd-qg*qf)&qe<<(uint(dP)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(Mk)
		av = B + 16
		goto l
	}
	Md = gy + 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Md)
	p3 = base.I32_rem_u_s(R, int32(1000000))
	p4 = 10000
	p5 = base.I32_div_u_s(p3, p4)
	gz = 1
	Me = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<(uint(gz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(Me)
	p6 = p3 - p5*p4
	p7 = 65535
	p8 = 100
	p9 = base.I32_div_u_s(p6&p7, p8)
	Mf = int32(*(*uint16)(unsafe.Add(a, uint32(p9<<(uint(gz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+3)) = uint16(Mf)
	Mg = int32(*(*uint16)(unsafe.Add(a, uint32((p6-p9*p8)&p7<<(uint(gz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+5)) = uint16(Mg)
	av = B + 15
	goto l
h3:
	Ml = gA | 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Ml)
	qh = base.I32_rem_u_s(R, int32(100000000))
	qi = 1000000
	qj = base.I32_div_u_s(qh, qi)
	dQ = 1
	Mm = int32(*(*uint16)(unsafe.Add(a, uint32(qj<<(uint(dQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(Mm)
	qk = qh - qj*qi
	ql = 10000
	qm = base.I32_div_u_s(qk, ql)
	Mn = int32(*(*uint16)(unsafe.Add(a, uint32(qm<<(uint(dQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+3)) = uint16(Mn)
	qn = qk - qm*ql
	qo = 65535
	qp = 100
	qq = base.I32_div_u_s(qn&qo, qp)
	Mo = int32(*(*uint16)(unsafe.Add(a, uint32(qq<<(uint(dQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+5)) = uint16(Mo)
	Mp = int32(*(*uint16)(unsafe.Add(a, uint32((qn-qq*qp)&qo<<(uint(dQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(A)+7)) = uint16(Mp)
	av = B + 17
	goto l
h7:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	Mw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(Mw) < uint32(aw+bX) {
		goto iG
	}
	qC = bX
iH:
	if aw != 0 {
		goto iI
	}
iJ:
	MA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = MA + aw
	goto ap
iG:
	m.StepsLeft = b - 1
	Mx = Fn1105(m, qB, aw)
	a = m.M
	b = m.StepsLeft
	if Mx != 0 {
		My = *(*int32)(unsafe.Add(a, uint32(r)+16))
		qC = My
		goto iH
	}
	gE = 0
	goto a0
iI:
	Mz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	base.MemoryCopy(m, Mz+qC, A, aw)
	goto iJ
h5:
	m.StepsLeft = b - 1
	MC = Fn1106(m, qB, aw)
	a = m.M
	b = m.StepsLeft
	if MC != 0 {
		MD = *(*int32)(unsafe.Add(a, uint32(r)+16))
		qD = MD
		goto h6
	}
	gE = 0
	goto a0
h8:
	dR = A
	goto h9
ia:
	qF = qE
	goto ib
ic:
	if A == av {
		goto ap
	}
	gC = qG
	gD = dR
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	*(*uint16)(unsafe.Add(a, uint32(gC))) = uint16(ME)
	qH = gD + 1
	if uint32(qH) < uint32(aw+dR) {
		gC = gC + 2
		gD = qH
		goto iK
	}
	goto ap
S:
	d1 = 0
	goto af
d5:
	m.StepsLeft = b - 1
	MH = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if MH == 0 {
		goto S
	}
	goto d6
d7:
	MK = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(MK)
	n = qJ
	G = 0 - gF
	goto d8
d9:
	qM = 1
	qN = int32(uint32((32-base.I32_clz(G|qM))*1233) >> 12)
	ML = *(*int32)(unsafe.Add(a, uint32(qN<<2)+uint32(_consts[14])))
	if qL < qN-base.B2i32(uint32(G) < uint32(ML))+qM {
		gM = dS
		goto ee
	}
	goto ea
eb:
	if uint32(G) <= 9999 {
		goto iL
	}
	gH = base.I32_div_u_s(G, int32(10000))
	if uint32(G) <= 99999 {
		goto iM
	}
	gI = 1
	MW = int32(*(*uint16)(unsafe.Add(a, uint32(gH<<(uint(gI)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(MW)
	qU = G - gH*10000
	qV = 65535
	qW = 100
	qX = base.I32_div_u_s(qU&qV, qW)
	MX = int32(*(*uint16)(unsafe.Add(a, uint32(qX<<(uint(gI)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(MX)
	MY = int32(*(*uint16)(unsafe.Add(a, uint32((qU-qX*qW)&qV<<(uint(gI)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(MY)
	a1 = n + 6
	goto e
iL:
	if uint32(G) <= 99 {
		goto iN
	}
	qO = G & 65535
	gG = base.I32_div_u_s(qO, int32(100))
	if uint32(G) <= 999 {
		goto iO
	}
	qP = 1
	MR = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<(uint(qP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(MR)
	MS = int32(*(*uint16)(unsafe.Add(a, uint32((G-gG*100)&65535<<(uint(qP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(MS)
	a1 = n + 4
	goto e
iN:
	if !(uint32(G) <= 9) {
		MN = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(MN)
		a1 = n + 2
		goto e
	}
	MM = G | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(MM)
	a1 = n + 1
	goto e
iO:
	MO = gG | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(MO)
	MP = base.I32_rem_u_s(qO, int32(100))
	MQ = int32(*(*uint16)(unsafe.Add(a, uint32(MP<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+1)) = uint16(MQ)
	a1 = n + 3
	goto e
iM:
	MT = gH | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(MT)
	qQ = base.I32_rem_u_s(G, int32(10000))
	qR = 100
	qS = base.I32_div_u_s(qQ, qR)
	qT = 1
	MU = int32(*(*uint16)(unsafe.Add(a, uint32(qS<<(uint(qT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+1)) = uint16(MU)
	MV = int32(*(*uint16)(unsafe.Add(a, uint32((qQ-qS*qR)&65535<<(uint(qT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+3)) = uint16(MV)
	a1 = n + 5
	goto e
ec:
	gJ = base.I32_div_u_s(G, int32(1000000))
	if !(uint32(G) <= 9999999) {
		dT = 1
		M3 = int32(*(*uint16)(unsafe.Add(a, uint32(gJ<<(uint(dT)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(M3)
		q5 = G - gJ*1000000
		q6 = 10000
		q7 = base.I32_div_u_s(q5, q6)
		M4 = int32(*(*uint16)(unsafe.Add(a, uint32(q7<<(uint(dT)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(M4)
		q8 = q5 - q7*q6
		q9 = 65535
		ra = 100
		rb = base.I32_div_u_s(q8&q9, ra)
		M5 = int32(*(*uint16)(unsafe.Add(a, uint32(rb<<(uint(dT)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(M5)
		M6 = int32(*(*uint16)(unsafe.Add(a, uint32((q8-rb*ra)&q9<<(uint(dT)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(M6)
		a1 = n + 8
		goto e
	}
	MZ = gJ + 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(MZ)
	qY = base.I32_rem_u_s(G, int32(1000000))
	qZ = 10000
	q0 = base.I32_div_u_s(qY, qZ)
	gK = 1
	M0 = int32(*(*uint16)(unsafe.Add(a, uint32(q0<<(uint(gK)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+1)) = uint16(M0)
	q1 = qY - q0*qZ
	q2 = 65535
	q3 = 100
	q4 = base.I32_div_u_s(q1&q2, q3)
	M1 = int32(*(*uint16)(unsafe.Add(a, uint32(q4<<(uint(gK)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+3)) = uint16(M1)
	M2 = int32(*(*uint16)(unsafe.Add(a, uint32((q1-q4*q3)&q2<<(uint(gK)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(M2)
	a1 = n + 7
	goto e
ed:
	M7 = gL | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(M7)
	rc = base.I32_rem_u_s(G, int32(100000000))
	rd = 1000000
	re = base.I32_div_u_s(rc, rd)
	dU = 1
	M8 = int32(*(*uint16)(unsafe.Add(a, uint32(re<<(uint(dU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+1)) = uint16(M8)
	rf = rc - re*rd
	rg = 10000
	rh = base.I32_div_u_s(rf, rg)
	M9 = int32(*(*uint16)(unsafe.Add(a, uint32(rh<<(uint(dU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+3)) = uint16(M9)
	ri = rf - rh*rg
	rj = 65535
	rk = 100
	rl = base.I32_div_u_s(ri&rj, rk)
	Na = int32(*(*uint16)(unsafe.Add(a, uint32(rl<<(uint(dU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(Na)
	Nb = int32(*(*uint16)(unsafe.Add(a, uint32((ri-rl*rk)&rj<<(uint(dU)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+7)) = uint16(Nb)
	a1 = n + 9
	goto e
ei:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	Ni = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(Ni) < uint32(ax+bY) {
		goto iP
	}
	rx = bY
iQ:
	if ax != 0 {
		goto iR
	}
iS:
	Nm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Nm + ax
	goto ag
iP:
	m.StepsLeft = b - 1
	Nj = Fn1105(m, rw, ax)
	a = m.M
	b = m.StepsLeft
	if Nj != 0 {
		Nk = *(*int32)(unsafe.Add(a, uint32(s)+16))
		rx = Nk
		goto iQ
	}
	gQ = 0
	goto aM
iR:
	Nl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	base.MemoryCopy(m, Nl+rx, S, ax)
	goto iS
eg:
	m.StepsLeft = b - 1
	No = Fn1106(m, rw, ax)
	a = m.M
	b = m.StepsLeft
	if No != 0 {
		Np = *(*int32)(unsafe.Add(a, uint32(s)+16))
		ry = Np
		goto eh
	}
	gQ = 0
	goto aM
ej:
	dV = S
	goto ek
el:
	rA = rz
	goto em
en:
	if S == gM {
		goto ag
	}
	gO = rB
	gP = dV
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(Nq)
	rC = gP + 1
	if uint32(rC) < uint32(ax+dV) {
		gO = gO + 2
		gP = rC
		goto iT
	}
	goto ag
ep:
	m.StepsLeft = b - 1
	Ns = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Ns == 0 {
		goto S
	}
	goto eq
er:
	gS = d + 8
	Nu = *(*int32)(unsafe.Add(a, uint32(s)+104))
	if Nu != 1 {
		goto a1
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if rF&1024 != 0 {
		goto iU
	}
	m.StepsLeft = b - 1
	NB = Fn5134(m, s)
	a = m.M
	b = m.StepsLeft
	if NB != 0 {
		goto a1
	}
	bx = 0
H:
	if bx == 0 {
		goto S
	}
	goto es
a1:
	NC = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if rJ&64 != 0 {
		goto iV
	}
	dW = NC
iW:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if rJ&1024 != 0 {
		goto iX
	}
	NH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(NH) < uint32(ay+bZ) {
		goto iY
	}
	rP = bZ
iZ:
	rQ = ay << 1
	if rQ != 0 {
		goto i0
	}
i1:
	NL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = NL + ay
i2:
	bx = 1
	goto H
iU:
	Nv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	Nw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	rG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if uint32(Nw) < uint32(rG+c0) {
		goto i3
	}
	rH = rG
i4:
	if c0 != 0 {
		goto i5
	}
i6:
	NA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = NA + c0
	bx = 1
	goto H
i3:
	m.StepsLeft = b - 1
	Nx = Fn1105(m, gS, c0)
	a = m.M
	b = m.StepsLeft
	if Nx != 0 {
		Ny = *(*int32)(unsafe.Add(a, uint32(s)+16))
		rH = Ny
		goto i4
	}
	bx = 0
	goto H
i5:
	Nz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if rF&64 != 0 {
		goto i7
	}
	rI = Nv
i8:
	base.MemoryCopy(m, Nz+rH, rI, c0)
	goto i6
i7:
	rI = bg + 8
	goto i8
iV:
	dW = bg + 8
	goto iW
i9:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	ND = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(ND-bZ) < uint32(ay) {
		goto ja
	}
	rK = bZ
jb:
	gT = rK + ay
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = gT
	if uint32(gT) < uint32(bZ) {
		goto i9
	}
	if dW != 0 {
		goto jc
	}
	dX = 1
jd:
	rL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if rL != 0 {
		goto je
	}
	rM = 2
jf:
	rN = bZ<<1 + rM
	if uint32(ay) <= 15 {
		goto jg
	}
	m.StepsLeft = b - 1
	Fn315(m, dX, ay, rN, gT-bZ)
	a = m.M
	b = m.StepsLeft
	bx = 1
	goto H
ja:
	m.StepsLeft = b - 1
	NE = Fn1106(m, gS, ay)
	a = m.M
	b = m.StepsLeft
	if NE != 0 {
		NF = *(*int32)(unsafe.Add(a, uint32(s)+16))
		rK = NF
		goto jb
	}
	bx = 0
	goto H
jc:
	dX = dW
	goto jd
je:
	rM = rL
	goto jf
jg:
	if ay == 0 {
		goto jh
	}
	gU = rN
	gV = dX
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	*(*uint16)(unsafe.Add(a, uint32(gU))) = uint16(NG)
	rO = gV + 1
	if uint32(rO) < uint32(dX+ay) {
		gU = gU + 2
		gV = rO
		goto ji
	}
	goto i2
jh:
	bx = 1
	goto H
iY:
	m.StepsLeft = b - 1
	NI = Fn1106(m, gS, ay)
	a = m.M
	b = m.StepsLeft
	if NI != 0 {
		NJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
		rP = NJ
		goto iZ
	}
	bx = 0
	goto H
i0:
	NK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	base.MemoryCopy(m, NK+rP<<1, dW, rQ)
	goto i1
et:
	NO = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(NO)
	o = qJ
	H = 0 - gW
	goto eu
ev:
	rT = 1
	rU = int32(uint32((32-base.I32_clz(H|rT))*1233) >> 12)
	NP = *(*int32)(unsafe.Add(a, uint32(rU<<2)+uint32(_consts[14])))
	if rS < rU-base.B2i32(uint32(H) < uint32(NP))+rT {
		g3 = dS
		goto eA
	}
	goto ew
ex:
	if uint32(H) <= 9999 {
		goto jj
	}
	gY = base.I32_div_u_s(H, int32(10000))
	if uint32(H) <= 99999 {
		goto jk
	}
	gZ = 1
	N0 = int32(*(*uint16)(unsafe.Add(a, uint32(gY<<(uint(gZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(N0)
	r1 = H - gY*10000
	r2 = 65535
	r3 = 100
	r4 = base.I32_div_u_s(r1&r2, r3)
	N1 = int32(*(*uint16)(unsafe.Add(a, uint32(r4<<(uint(gZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(N1)
	N2 = int32(*(*uint16)(unsafe.Add(a, uint32((r1-r4*r3)&r2<<(uint(gZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(N2)
	a2 = o + 6
	goto f
jj:
	if uint32(H) <= 99 {
		goto jl
	}
	rV = H & 65535
	gX = base.I32_div_u_s(rV, int32(100))
	if uint32(H) <= 999 {
		goto jm
	}
	rW = 1
	NV = int32(*(*uint16)(unsafe.Add(a, uint32(gX<<(uint(rW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(NV)
	NW = int32(*(*uint16)(unsafe.Add(a, uint32((H-gX*100)&65535<<(uint(rW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(NW)
	a2 = o + 4
	goto f
jl:
	if !(uint32(H) <= 9) {
		NR = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(NR)
		a2 = o + 2
		goto f
	}
	NQ = H | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(NQ)
	a2 = o + 1
	goto f
jm:
	NS = gX | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(NS)
	NT = base.I32_rem_u_s(rV, int32(100))
	NU = int32(*(*uint16)(unsafe.Add(a, uint32(NT<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(NU)
	a2 = o + 3
	goto f
jk:
	NX = gY | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(NX)
	rX = base.I32_rem_u_s(H, int32(10000))
	rY = 100
	rZ = base.I32_div_u_s(rX, rY)
	r0 = 1
	NY = int32(*(*uint16)(unsafe.Add(a, uint32(rZ<<(uint(r0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(NY)
	NZ = int32(*(*uint16)(unsafe.Add(a, uint32((rX-rZ*rY)&65535<<(uint(r0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+3)) = uint16(NZ)
	a2 = o + 5
	goto f
ey:
	g0 = base.I32_div_u_s(H, int32(1000000))
	if !(uint32(H) <= 9999999) {
		dY = 1
		N7 = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<(uint(dY)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(N7)
		sc = H - g0*1000000
		sd = 10000
		se = base.I32_div_u_s(sc, sd)
		N8 = int32(*(*uint16)(unsafe.Add(a, uint32(se<<(uint(dY)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(N8)
		sf = sc - se*sd
		sg = 65535
		sh = 100
		si = base.I32_div_u_s(sf&sg, sh)
		N9 = int32(*(*uint16)(unsafe.Add(a, uint32(si<<(uint(dY)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(N9)
		Oa = int32(*(*uint16)(unsafe.Add(a, uint32((sf-si*sh)&sg<<(uint(dY)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(Oa)
		a2 = o + 8
		goto f
	}
	N3 = g0 + 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(N3)
	r5 = base.I32_rem_u_s(H, int32(1000000))
	r6 = 10000
	r7 = base.I32_div_u_s(r5, r6)
	g1 = 1
	N4 = int32(*(*uint16)(unsafe.Add(a, uint32(r7<<(uint(g1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(N4)
	r8 = r5 - r7*r6
	r9 = 65535
	sa = 100
	sb = base.I32_div_u_s(r8&r9, sa)
	N5 = int32(*(*uint16)(unsafe.Add(a, uint32(sb<<(uint(g1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+3)) = uint16(N5)
	N6 = int32(*(*uint16)(unsafe.Add(a, uint32((r8-sb*sa)&r9<<(uint(g1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(N6)
	a2 = o + 7
	goto f
ez:
	Ob = g2 | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Ob)
	sj = base.I32_rem_u_s(H, int32(100000000))
	sk = 1000000
	sl = base.I32_div_u_s(sj, sk)
	dZ = 1
	Oc = int32(*(*uint16)(unsafe.Add(a, uint32(sl<<(uint(dZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(Oc)
	sm = sj - sl*sk
	sn = 10000
	so = base.I32_div_u_s(sm, sn)
	Od = int32(*(*uint16)(unsafe.Add(a, uint32(so<<(uint(dZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+3)) = uint16(Od)
	sp = sm - so*sn
	sq = 65535
	sr = 100
	ss = base.I32_div_u_s(sp&sq, sr)
	Oe = int32(*(*uint16)(unsafe.Add(a, uint32(ss<<(uint(dZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(Oe)
	Of = int32(*(*uint16)(unsafe.Add(a, uint32((sp-ss*sr)&sq<<(uint(dZ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+7)) = uint16(Of)
	a2 = o + 9
	goto f
eE:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	Om = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(Om) < uint32(az+b0) {
		goto jn
	}
	sE = b0
jo:
	if az != 0 {
		goto jp
	}
jq:
	Oq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Oq + az
	goto ah
jn:
	m.StepsLeft = b - 1
	On = Fn1105(m, sD, az)
	a = m.M
	b = m.StepsLeft
	if On != 0 {
		Oo = *(*int32)(unsafe.Add(a, uint32(s)+16))
		sE = Oo
		goto jo
	}
	g7 = 0
	goto aN
jp:
	Op = *(*int32)(unsafe.Add(a, uint32(s)+12))
	base.MemoryCopy(m, Op+sE, S, az)
	goto jq
eC:
	m.StepsLeft = b - 1
	Os = Fn1106(m, sD, az)
	a = m.M
	b = m.StepsLeft
	if Os != 0 {
		Ot = *(*int32)(unsafe.Add(a, uint32(s)+16))
		sF = Ot
		goto eD
	}
	g7 = 0
	goto aN
eF:
	d0 = S
	goto eG
eH:
	sH = sG
	goto eI
eJ:
	if S == g3 {
		goto ah
	}
	g5 = sI
	g6 = d0
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	*(*uint16)(unsafe.Add(a, uint32(g5))) = uint16(Ou)
	sJ = g6 + 1
	if uint32(sJ) < uint32(az+d0) {
		g5 = g5 + 2
		g6 = sJ
		goto jr
	}
	goto ah
d4:
	bz = 1
	goto B
aL:
	Oy = *(*int32)(unsafe.Add(a, uint32(J)))
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy+40)))
	T = *(*int32)(unsafe.Add(a, uint32(Oz)))
	OA = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(OA)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if uint32(T) <= 999999 {
		goto js
	}
	if uint32(T) <= 99999999 {
		goto jt
	}
	hd = base.I32_div_u_s(T, int32(100000000))
	if uint32(T) <= 999999999 {
		goto ju
	}
	c2 = 1
	O1 = int32(*(*uint16)(unsafe.Add(a, uint32(hd<<(uint(c2)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(O1)
	tj = T - hd*100000000
	tk = 1000000
	tl = base.I32_div_u_s(tj, tk)
	O2 = int32(*(*uint16)(unsafe.Add(a, uint32(tl<<(uint(c2)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(O2)
	tm = tj - tl*tk
	tn = 10000
	to = base.I32_div_u_s(tm, tn)
	O3 = int32(*(*uint16)(unsafe.Add(a, uint32(to<<(uint(c2)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(O3)
	tp = tm - to*tn
	tq = 65535
	tr = 100
	ts = base.I32_div_u_s(tp&tq, tr)
	O4 = int32(*(*uint16)(unsafe.Add(a, uint32(ts<<(uint(c2)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(O4)
	O5 = int32(*(*uint16)(unsafe.Add(a, uint32((tp-ts*tr)&tq<<(uint(c2)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(O5)
	aA = e + 10
m:
	aB = aA - e
	tt = d + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O6 = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if O6 == 1 {
		goto jv
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(Pc-b1) < uint32(aB) {
		goto jw
	}
	tv = b1
jx:
	he = tv + aB
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = he
	if uint32(he) < uint32(b1) {
		goto jy
	}
	if e != 0 {
		goto jz
	}
	d4 = 1
jA:
	tw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if tw != 0 {
		goto jB
	}
	tx = 2
jC:
	ty = b1<<1 + tx
	if uint32(aB) <= 15 {
		goto jD
	}
	m.StepsLeft = b - 1
	Fn315(m, d4, aB, ty, he-b1)
	a = m.M
	b = m.StepsLeft
aq:
	hh = 1
a2:
	if hh == 0 {
		bz = P
		goto B
	}
	if h == 1 {
		goto jE
	}
	tA = h - 1
	tB = P
	hi = 4
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Pg == 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Ph = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Ph != 0 {
		goto a3
	}
	bz = tB
	goto B
js:
	if uint32(T) <= 9999 {
		goto jG
	}
	g9 = base.I32_div_u_s(T, int32(10000))
	if uint32(T) <= 99999 {
		goto jH
	}
	ha = 1
	OL = int32(*(*uint16)(unsafe.Add(a, uint32(g9<<(uint(ha)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(OL)
	sR = T - g9*10000
	sS = 65535
	sT = 100
	sU = base.I32_div_u_s(sR&sS, sT)
	OM = int32(*(*uint16)(unsafe.Add(a, uint32(sU<<(uint(ha)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(OM)
	ON = int32(*(*uint16)(unsafe.Add(a, uint32((sR-sU*sT)&sS<<(uint(ha)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ON)
	aA = e + 6
	goto m
jG:
	if uint32(T) <= 99 {
		goto jI
	}
	sL = T & 65535
	g8 = base.I32_div_u_s(sL, int32(100))
	if uint32(T) <= 999 {
		goto jJ
	}
	sM = 1
	OG = int32(*(*uint16)(unsafe.Add(a, uint32(g8<<(uint(sM)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(OG)
	OH = int32(*(*uint16)(unsafe.Add(a, uint32((T-g8*100)&65535<<(uint(sM)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(OH)
	aA = e + 4
	goto m
jI:
	if !(uint32(T) <= 9) {
		OC = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(OC)
		aA = e + 2
		goto m
	}
	OB = T | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(OB)
	aA = e + 1
	goto m
jJ:
	OD = g8 | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(OD)
	OE = base.I32_rem_u_s(sL, int32(100))
	OF = int32(*(*uint16)(unsafe.Add(a, uint32(OE<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(OF)
	aA = e + 3
	goto m
jH:
	OI = g9 | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(OI)
	sN = base.I32_rem_u_s(T, int32(10000))
	sO = 100
	sP = base.I32_div_u_s(sN, sO)
	sQ = 1
	OJ = int32(*(*uint16)(unsafe.Add(a, uint32(sP<<(uint(sQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(OJ)
	OK = int32(*(*uint16)(unsafe.Add(a, uint32((sN-sP*sO)&65535<<(uint(sQ)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(OK)
	aA = e + 5
	goto m
jt:
	hb = base.I32_div_u_s(T, int32(1000000))
	if !(uint32(T) <= 9999999) {
		d2 = 1
		OS = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<(uint(d2)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(OS)
		s2 = T - hb*1000000
		s3 = 10000
		s4 = base.I32_div_u_s(s2, s3)
		OT = int32(*(*uint16)(unsafe.Add(a, uint32(s4<<(uint(d2)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(OT)
		s5 = s2 - s4*s3
		s6 = 65535
		s7 = 100
		s8 = base.I32_div_u_s(s5&s6, s7)
		OU = int32(*(*uint16)(unsafe.Add(a, uint32(s8<<(uint(d2)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(OU)
		OV = int32(*(*uint16)(unsafe.Add(a, uint32((s5-s8*s7)&s6<<(uint(d2)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(OV)
		aA = e + 8
		goto m
	}
	OO = hb + 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(OO)
	sV = base.I32_rem_u_s(T, int32(1000000))
	sW = 10000
	sX = base.I32_div_u_s(sV, sW)
	hc = 1
	OP = int32(*(*uint16)(unsafe.Add(a, uint32(sX<<(uint(hc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(OP)
	sY = sV - sX*sW
	sZ = 65535
	s0 = 100
	s1 = base.I32_div_u_s(sY&sZ, s0)
	OQ = int32(*(*uint16)(unsafe.Add(a, uint32(s1<<(uint(hc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(OQ)
	OR = int32(*(*uint16)(unsafe.Add(a, uint32((sY-s1*s0)&sZ<<(uint(hc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(OR)
	aA = e + 7
	goto m
ju:
	OW = hd | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(OW)
	s9 = base.I32_rem_u_s(T, int32(100000000))
	ta = 1000000
	tb = base.I32_div_u_s(s9, ta)
	d3 = 1
	OX = int32(*(*uint16)(unsafe.Add(a, uint32(tb<<(uint(d3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(OX)
	tc = s9 - tb*ta
	td = 10000
	te = base.I32_div_u_s(tc, td)
	OY = int32(*(*uint16)(unsafe.Add(a, uint32(te<<(uint(d3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(OY)
	tf = tc - te*td
	tg = 65535
	th = 100
	ti = base.I32_div_u_s(tf&tg, th)
	OZ = int32(*(*uint16)(unsafe.Add(a, uint32(ti<<(uint(d3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(OZ)
	O0 = int32(*(*uint16)(unsafe.Add(a, uint32((tf-ti*th)&tg<<(uint(d3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+7)) = uint16(O0)
	aA = e + 9
	goto m
jy:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	O7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(O7) < uint32(aB+b1) {
		goto jK
	}
	tu = b1
jL:
	if aB != 0 {
		goto jM
	}
jN:
	Pb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Pb + aB
	goto aq
jK:
	m.StepsLeft = b - 1
	O8 = Fn1105(m, tt, aB)
	a = m.M
	b = m.StepsLeft
	if O8 != 0 {
		O9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
		tu = O9
		goto jL
	}
	hh = 0
	goto a2
jM:
	Pa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	base.MemoryCopy(m, Pa+tu, e, aB)
	goto jN
jw:
	m.StepsLeft = b - 1
	Pd = Fn1106(m, tt, aB)
	a = m.M
	b = m.StepsLeft
	if Pd != 0 {
		Pe = *(*int32)(unsafe.Add(a, uint32(t)+16))
		tv = Pe
		goto jx
	}
	hh = 0
	goto a2
jz:
	d4 = e
	goto jA
jB:
	tx = tw
	goto jC
jD:
	if e == aA {
		goto aq
	}
	hf = ty
	hg = d4
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	*(*uint16)(unsafe.Add(a, uint32(hf))) = uint16(Pf)
	tz = hg + 1
	if uint32(tz) < uint32(aB+d4) {
		hf = hf + 2
		hg = tz
		goto jO
	}
	goto aq
jE:
	bz = 1
	goto B
jP:
	bz = 1
	goto B
a3:
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	Pi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if Pi == 0 {
		goto jQ
	}
	hj = d + 8
	Pj = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if Pj != 1 {
		goto a4
	}
	tC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if tC&1024 != 0 {
		goto jR
	}
	m.StepsLeft = b - 1
	Pq = Fn5134(m, t)
	a = m.M
	b = m.StepsLeft
	if Pq != 0 {
		goto a4
	}
	by = 0
I:
	if by == 0 {
		bz = 0
		goto B
	}
jQ:
	PB = *(*int32)(unsafe.Add(a, uint32(J)))
	PC = *(*int32)(unsafe.Add(a, uint32(PB+40)))
	U = *(*int32)(unsafe.Add(a, uint32(PC+hi)))
	hn = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(hn)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if uint32(U) <= 999999 {
		goto jS
	}
	if uint32(U) <= 99999999 {
		goto jT
	}
	ht = base.I32_div_u_s(U, int32(100000000))
	if uint32(U) <= 999999999 {
		goto jU
	}
	c4 = 1
	P3 = int32(*(*uint16)(unsafe.Add(a, uint32(ht<<(uint(c4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(P3)
	um = U - ht*100000000
	un = 1000000
	uo = base.I32_div_u_s(um, un)
	P4 = int32(*(*uint16)(unsafe.Add(a, uint32(uo<<(uint(c4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(P4)
	up = um - uo*un
	uq = 10000
	ur = base.I32_div_u_s(up, uq)
	P5 = int32(*(*uint16)(unsafe.Add(a, uint32(ur<<(uint(c4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(P5)
	us = up - ur*uq
	ut = 65535
	uu = 100
	uv = base.I32_div_u_s(us&ut, uu)
	P6 = int32(*(*uint16)(unsafe.Add(a, uint32(uv<<(uint(c4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(P6)
	P7 = int32(*(*uint16)(unsafe.Add(a, uint32((us-uv*uu)&ut<<(uint(c4)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(P7)
	aD = e + 10
n:
	aE = aD - e
	uw = d + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	P8 = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if P8 == 1 {
		goto jV
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(Qe-b3) < uint32(aE) {
		goto jW
	}
	uy = b3
jX:
	hu = uy + aE
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hu
	if uint32(hu) < uint32(b3) {
		goto jY
	}
	if e != 0 {
		goto jZ
	}
	d9 = 1
j0:
	uz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uz != 0 {
		goto j1
	}
	uA = 2
j2:
	uB = b3<<1 + uA
	if uint32(aE) <= 15 {
		goto j3
	}
	m.StepsLeft = b - 1
	Fn315(m, d9, aE, uB, hu-b3)
	a = m.M
	b = m.StepsLeft
ar:
	hx = 1
a5:
	if hx == 0 {
		bz = hn
		goto B
	}
	uD = tA - 1
	if uD != 0 {
		tA = uD
		tB = hn
		hi = hi + 4
		goto jF
	}
	goto jP
a4:
	Pr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if tG&64 != 0 {
		goto j4
	}
	d5 = Pr
j5:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if tG&1024 != 0 {
		goto j6
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(Pw) < uint32(aC+b2) {
		goto j7
	}
	tM = b2
j8:
	tN = aC << 1
	if tN != 0 {
		goto j9
	}
ka:
	PA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = PA + aC
kb:
	by = 1
	goto I
jR:
	Pk = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	Pl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if uint32(Pl) < uint32(tD+c3) {
		goto kc
	}
	tE = tD
kd:
	if c3 != 0 {
		goto ke
	}
kf:
	Pp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Pp + c3
	by = 1
	goto I
kc:
	m.StepsLeft = b - 1
	Pm = Fn1105(m, hj, c3)
	a = m.M
	b = m.StepsLeft
	if Pm != 0 {
		Pn = *(*int32)(unsafe.Add(a, uint32(t)+16))
		tE = Pn
		goto kd
	}
	by = 0
	goto I
ke:
	Po = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if tC&64 != 0 {
		goto kg
	}
	tF = Pk
kh:
	base.MemoryCopy(m, Po+tE, tF, c3)
	goto kf
kg:
	tF = bh + 8
	goto kh
j4:
	d5 = bh + 8
	goto j5
ki:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	Ps = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(Ps-b2) < uint32(aC) {
		goto kj
	}
	tH = b2
kk:
	hk = tH + aC
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hk
	if uint32(hk) < uint32(b2) {
		goto ki
	}
	if d5 != 0 {
		goto kl
	}
	d6 = 1
km:
	tI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if tI != 0 {
		goto kn
	}
	tJ = 2
ko:
	tK = b2<<1 + tJ
	if uint32(aC) <= 15 {
		goto kp
	}
	m.StepsLeft = b - 1
	Fn315(m, d6, aC, tK, hk-b2)
	a = m.M
	b = m.StepsLeft
	by = 1
	goto I
kj:
	m.StepsLeft = b - 1
	Pt = Fn1106(m, hj, aC)
	a = m.M
	b = m.StepsLeft
	if Pt != 0 {
		Pu = *(*int32)(unsafe.Add(a, uint32(t)+16))
		tH = Pu
		goto kk
	}
	by = 0
	goto I
kl:
	d6 = d5
	goto km
kn:
	tJ = tI
	goto ko
kp:
	if aC == 0 {
		goto kq
	}
	hl = tK
	hm = d6
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	*(*uint16)(unsafe.Add(a, uint32(hl))) = uint16(Pv)
	tL = hm + 1
	if uint32(tL) < uint32(d6+aC) {
		hl = hl + 2
		hm = tL
		goto kr
	}
	goto kb
kq:
	by = 1
	goto I
j7:
	m.StepsLeft = b - 1
	Px = Fn1106(m, hj, aC)
	a = m.M
	b = m.StepsLeft
	if Px != 0 {
		Py = *(*int32)(unsafe.Add(a, uint32(t)+16))
		tM = Py
		goto j8
	}
	by = 0
	goto I
j9:
	Pz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	base.MemoryCopy(m, Pz+tM<<1, d5, tN)
	goto ka
jS:
	if uint32(U) <= 9999 {
		goto ks
	}
	hp = base.I32_div_u_s(U, int32(10000))
	if uint32(U) <= 99999 {
		goto kt
	}
	hq = 1
	PN = int32(*(*uint16)(unsafe.Add(a, uint32(hp<<(uint(hq)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(PN)
	tU = U - hp*10000
	tV = 65535
	tW = 100
	tX = base.I32_div_u_s(tU&tV, tW)
	PO = int32(*(*uint16)(unsafe.Add(a, uint32(tX<<(uint(hq)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(PO)
	PP = int32(*(*uint16)(unsafe.Add(a, uint32((tU-tX*tW)&tV<<(uint(hq)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(PP)
	aD = e + 6
	goto n
ks:
	if uint32(U) <= 99 {
		goto ku
	}
	tO = U & 65535
	ho = base.I32_div_u_s(tO, int32(100))
	if uint32(U) <= 999 {
		goto kv
	}
	tP = 1
	PI = int32(*(*uint16)(unsafe.Add(a, uint32(ho<<(uint(tP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(PI)
	PJ = int32(*(*uint16)(unsafe.Add(a, uint32((U-ho*100)&65535<<(uint(tP)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(PJ)
	aD = e + 4
	goto n
ku:
	if !(uint32(U) <= 9) {
		PE = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(PE)
		aD = e + 2
		goto n
	}
	PD = U | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(PD)
	aD = e + 1
	goto n
kv:
	PF = ho | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(PF)
	PG = base.I32_rem_u_s(tO, int32(100))
	PH = int32(*(*uint16)(unsafe.Add(a, uint32(PG<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(PH)
	aD = e + 3
	goto n
kt:
	PK = hp | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(PK)
	tQ = base.I32_rem_u_s(U, int32(10000))
	tR = 100
	tS = base.I32_div_u_s(tQ, tR)
	tT = 1
	PL = int32(*(*uint16)(unsafe.Add(a, uint32(tS<<(uint(tT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(PL)
	PM = int32(*(*uint16)(unsafe.Add(a, uint32((tQ-tS*tR)&65535<<(uint(tT)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(PM)
	aD = e + 5
	goto n
jT:
	hr = base.I32_div_u_s(U, int32(1000000))
	if !(uint32(U) <= 9999999) {
		d7 = 1
		PU = int32(*(*uint16)(unsafe.Add(a, uint32(hr<<(uint(d7)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(PU)
		t5 = U - hr*1000000
		t6 = 10000
		t7 = base.I32_div_u_s(t5, t6)
		PV = int32(*(*uint16)(unsafe.Add(a, uint32(t7<<(uint(d7)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(PV)
		t8 = t5 - t7*t6
		t9 = 65535
		ua = 100
		ub = base.I32_div_u_s(t8&t9, ua)
		PW = int32(*(*uint16)(unsafe.Add(a, uint32(ub<<(uint(d7)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(PW)
		PX = int32(*(*uint16)(unsafe.Add(a, uint32((t8-ub*ua)&t9<<(uint(d7)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(PX)
		aD = e + 8
		goto n
	}
	PQ = hr + 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(PQ)
	tY = base.I32_rem_u_s(U, int32(1000000))
	tZ = 10000
	t0 = base.I32_div_u_s(tY, tZ)
	hs = 1
	PR = int32(*(*uint16)(unsafe.Add(a, uint32(t0<<(uint(hs)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(PR)
	t1 = tY - t0*tZ
	t2 = 65535
	t3 = 100
	t4 = base.I32_div_u_s(t1&t2, t3)
	PS = int32(*(*uint16)(unsafe.Add(a, uint32(t4<<(uint(hs)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(PS)
	PT = int32(*(*uint16)(unsafe.Add(a, uint32((t1-t4*t3)&t2<<(uint(hs)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(PT)
	aD = e + 7
	goto n
jU:
	PY = ht | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(PY)
	uc = base.I32_rem_u_s(U, int32(100000000))
	ud = 1000000
	ue = base.I32_div_u_s(uc, ud)
	d8 = 1
	PZ = int32(*(*uint16)(unsafe.Add(a, uint32(ue<<(uint(d8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(PZ)
	uf = uc - ue*ud
	ug = 10000
	uh = base.I32_div_u_s(uf, ug)
	P0 = int32(*(*uint16)(unsafe.Add(a, uint32(uh<<(uint(d8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(P0)
	ui = uf - uh*ug
	uj = 65535
	uk = 100
	ul = base.I32_div_u_s(ui&uj, uk)
	P1 = int32(*(*uint16)(unsafe.Add(a, uint32(ul<<(uint(d8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(P1)
	P2 = int32(*(*uint16)(unsafe.Add(a, uint32((ui-ul*uk)&uj<<(uint(d8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+7)) = uint16(P2)
	aD = e + 9
	goto n
jY:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
jV:
	P9 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(P9) < uint32(aE+b3) {
		goto kw
	}
	ux = b3
kx:
	if aE != 0 {
		goto ky
	}
kz:
	Qd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Qd + aE
	goto ar
kw:
	m.StepsLeft = b - 1
	Qa = Fn1105(m, uw, aE)
	a = m.M
	b = m.StepsLeft
	if Qa != 0 {
		Qb = *(*int32)(unsafe.Add(a, uint32(t)+16))
		ux = Qb
		goto kx
	}
	hx = 0
	goto a5
ky:
	Qc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	base.MemoryCopy(m, Qc+ux, e, aE)
	goto kz
jW:
	m.StepsLeft = b - 1
	Qf = Fn1106(m, uw, aE)
	a = m.M
	b = m.StepsLeft
	if Qf != 0 {
		Qg = *(*int32)(unsafe.Add(a, uint32(t)+16))
		uy = Qg
		goto jX
	}
	hx = 0
	goto a5
jZ:
	d9 = e
	goto j0
j1:
	uA = uz
	goto j2
j3:
	if e == aD {
		goto ar
	}
	hv = uB
	hw = d9
kA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(Qh)
	uC = hw + 1
	if uint32(uC) < uint32(aE+d9) {
		hv = hv + 2
		hw = uC
		goto kA
	}
	goto ar
d3:
	bB = 1
	goto A
aK:
	Ql = *(*int32)(unsafe.Add(a, uint32(J)))
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql+40)))
	aaw = *(*float32)(unsafe.Add(a, uint32(Qm)))
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = eZ
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = eZ
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = eZ
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = eZ
	uE = 16
	K = af + uE
	cw = base.F64_promote_f32(aaw)
	uF = af + 12
	hy = 0
	Qn = m.G0
	b4 = Qn - uE
	m.G0 = b4
	if base.B2i32(base.F64_ge(cw, float64(-2.147483648e+09)) == hy)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(cw)&9223372036854775807))|(base.B2i32(base.F64_le(cw, float64(2.147483647e+09)) == hy)|base.F64_ne(cw, base.F64_trunc(cw))) == hy {
		goto kB
	}
	Qs = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if Qs&1 != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Qt = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if Qt == 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = 6
	*(*int64)(unsafe.Add(a, _consts[16])) = 94489280506
	Qu = 101
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(Qu)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[19])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[20])) = 9
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
a6:
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = K
	m.StepsLeft = b - 1
	Fn10886(m, cw, b4+4)
	a = m.M
	b = m.StepsLeft
	uK = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	Qv = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	Qw = 0
	*(*uint8)(unsafe.Add(a, uint32(uK+Qv))) = uint8(Qw)
	uL = uK
kC:
	if uF != 0 {
		goto kD
	}
kE:
	m.G0 = b4 + 16
	Qx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	uM = K + Qx
	aF = uM - K
	uN = d + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Qy = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if Qy == 1 {
		goto kF
	}
	QE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(QE-b5) < uint32(aF) {
		goto kG
	}
	uP = b5
kH:
	hC = uP + aF
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = hC
	if uint32(hC) < uint32(b5) {
		goto kI
	}
	if K != 0 {
		goto kJ
	}
	eb = 1
kK:
	uQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uQ != 0 {
		goto kL
	}
	uR = 2
kM:
	uS = b5<<1 + uR
	if uint32(aF) <= 15 {
		goto kN
	}
	m.StepsLeft = b - 1
	Fn315(m, eb, aF, uS, hC-b5)
	a = m.M
	b = m.StepsLeft
as:
	hF = 1
a7:
	if hF == 0 {
		bB = P
		goto A
	}
	if h == 1 {
		goto kO
	}
	hG = 4
	uU = h - 1
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if QI != 0 {
		goto kQ
	}
kR:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	QK = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if QK != 0 {
		goto kS
	}
kT:
	Q3 = *(*int32)(unsafe.Add(a, uint32(J)))
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3+40)))
	aax = *(*float32)(unsafe.Add(a, uint32(Q4+hG)))
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = e0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = e0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = e0
	*(*int64)(unsafe.Add(a, uint32(K))) = e0
	cx = base.F64_promote_f32(aax)
	u7 = af + 12
	hL = 0
	Q5 = m.G0
	b7 = Q5 - 16
	m.G0 = b7
	if base.B2i32(base.F64_ge(cx, float64(-2.147483648e+09)) == hL)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(cx)&9223372036854775807))|(base.B2i32(base.F64_le(cx, float64(2.147483647e+09)) == hL)|base.F64_ne(cx, base.F64_trunc(cx))) == hL {
		goto kU
	}
	Ra = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if Ra&1 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Rb = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if Rb == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = 6
	*(*int64)(unsafe.Add(a, _consts[16])) = 94489280506
	Rc = 101
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(Rc)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[19])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[20])) = 9
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
a8:
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = K
	m.StepsLeft = b - 1
	Fn10886(m, cx, b7+4)
	a = m.M
	b = m.StepsLeft
	vc = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	Rd = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	Re = 0
	*(*uint8)(unsafe.Add(a, uint32(vc+Rd))) = uint8(Re)
	vd = vc
kV:
	if u7 != 0 {
		goto kW
	}
kX:
	m.G0 = b7 + 16
	Rf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ve = K + Rf
	aH = ve - K
	vf = d + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Rg = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if Rg == 1 {
		goto kY
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(Rm-b8) < uint32(aH) {
		goto kZ
	}
	vh = b8
k0:
	hP = vh + aH
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = hP
	if uint32(hP) < uint32(b8) {
		goto k1
	}
	if K != 0 {
		goto k2
	}
	ef = 1
k3:
	vi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if vi != 0 {
		goto k4
	}
	vj = 2
k5:
	vk = b8<<1 + vj
	if uint32(aH) <= 15 {
		goto k6
	}
	m.StepsLeft = b - 1
	Fn315(m, ef, aH, vk, hP-b8)
	a = m.M
	b = m.StepsLeft
at:
	hS = 1
a9:
	if hS == 0 {
		bB = P
		goto A
	}
	vm = uU - 1
	if vm != 0 {
		hG = hG + 4
		uU = vm
		goto kP
	}
	bB = 1
	goto A
kB:
	uG = af + 47
	hz = base.I32_trunc_sat_f64_s(cw)
	if 0 <= hz {
		goto k7
	}
	Qo = 45
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(Qo)
	ea = 0 - hz
	hA = af + 17
k8:
	uH = uG - hA
	if uH <= 9 {
		goto k9
	}
la:
	m.StepsLeft = b - 1
	Qq = Fn622(m, hA, ea)
	a = m.M
	b = m.StepsLeft
	hB = Qq
lb:
	Qr = 0
	*(*uint8)(unsafe.Add(a, uint32(hB))) = uint8(Qr)
	uL = hB - K
	goto kC
k7:
	ea = hz
	hA = K
	goto k8
k9:
	uI = 1
	uJ = int32(uint32((32-base.I32_clz(ea|uI))*1233) >> 12)
	Qp = *(*int32)(unsafe.Add(a, uint32(uJ<<2)+uint32(_consts[14])))
	if uH < uJ-base.B2i32(uint32(ea) < uint32(Qp))+uI {
		hB = uG
		goto lb
	}
	goto la
kD:
	*(*int32)(unsafe.Add(a, uint32(uF))) = uL
	goto kE
kI:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
kF:
	Qz = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(Qz) < uint32(aF+b5) {
		goto lc
	}
	uO = b5
ld:
	if aF != 0 {
		goto le
	}
lf:
	QD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = QD + aF
	goto as
lc:
	m.StepsLeft = b - 1
	QA = Fn1105(m, uN, aF)
	a = m.M
	b = m.StepsLeft
	if QA != 0 {
		QB = *(*int32)(unsafe.Add(a, uint32(u)+16))
		uO = QB
		goto ld
	}
	hF = 0
	goto a7
le:
	QC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	base.MemoryCopy(m, QC+uO, K, aF)
	goto lf
kG:
	m.StepsLeft = b - 1
	QF = Fn1106(m, uN, aF)
	a = m.M
	b = m.StepsLeft
	if QF != 0 {
		QG = *(*int32)(unsafe.Add(a, uint32(u)+16))
		uP = QG
		goto kH
	}
	hF = 0
	goto a7
kJ:
	eb = K
	goto kK
kL:
	uR = uQ
	goto kM
kN:
	if K == uM {
		goto as
	}
	hD = uS
	hE = eb
lg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	*(*uint16)(unsafe.Add(a, uint32(hD))) = uint16(QH)
	uT = hE + 1
	if uint32(uT) < uint32(aF+eb) {
		hD = hD + 2
		hE = uT
		goto lg
	}
	goto as
kO:
	bB = 1
	goto A
kQ:
	m.StepsLeft = b - 1
	QJ = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if QJ == 0 {
		bB = P
		goto A
	}
	goto kR
kS:
	hH = d + 8
	QL = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if QL != 1 {
		goto ba
	}
	uV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uV&1024 != 0 {
		goto lh
	}
	m.StepsLeft = b - 1
	QS = Fn5134(m, u)
	a = m.M
	b = m.StepsLeft
	if QS != 0 {
		goto ba
	}
	bA = 0
J:
	if bA == 0 {
		bB = P
		goto A
	}
	goto kT
ba:
	QT = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uZ&64 != 0 {
		goto li
	}
	ec = QT
lj:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if uZ&1024 != 0 {
		goto lk
	}
	QY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(QY) < uint32(aG+b6) {
		goto ll
	}
	u5 = b6
lm:
	u6 = aG << 1
	if u6 != 0 {
		goto ln
	}
lo:
	Q2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Q2 + aG
lp:
	bA = 1
	goto J
lh:
	QM = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	QN = *(*int32)(unsafe.Add(a, uint32(u)+20))
	uW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if uint32(QN) < uint32(uW+c5) {
		goto lq
	}
	uX = uW
lr:
	if c5 != 0 {
		goto ls
	}
lt:
	QR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = QR + c5
	bA = 1
	goto J
lq:
	m.StepsLeft = b - 1
	QO = Fn1105(m, hH, c5)
	a = m.M
	b = m.StepsLeft
	if QO != 0 {
		QP = *(*int32)(unsafe.Add(a, uint32(u)+16))
		uX = QP
		goto lr
	}
	bA = 0
	goto J
ls:
	QQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uV&64 != 0 {
		goto lu
	}
	uY = QM
lv:
	base.MemoryCopy(m, QQ+uX, uY, c5)
	goto lt
lu:
	uY = bi + 8
	goto lv
li:
	ec = bi + 8
	goto lj
lw:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
lk:
	QU = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(QU-b6) < uint32(aG) {
		goto lx
	}
	u0 = b6
ly:
	hI = u0 + aG
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = hI
	if uint32(hI) < uint32(b6) {
		goto lw
	}
	if ec != 0 {
		goto lz
	}
	ed = 1
lA:
	u1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if u1 != 0 {
		goto lB
	}
	u2 = 2
lC:
	u3 = b6<<1 + u2
	if uint32(aG) <= 15 {
		goto lD
	}
	m.StepsLeft = b - 1
	Fn315(m, ed, aG, u3, hI-b6)
	a = m.M
	b = m.StepsLeft
	bA = 1
	goto J
lx:
	m.StepsLeft = b - 1
	QV = Fn1106(m, hH, aG)
	a = m.M
	b = m.StepsLeft
	if QV != 0 {
		QW = *(*int32)(unsafe.Add(a, uint32(u)+16))
		u0 = QW
		goto ly
	}
	bA = 0
	goto J
lz:
	ed = ec
	goto lA
lB:
	u2 = u1
	goto lC
lD:
	if aG == 0 {
		goto lE
	}
	hJ = u3
	hK = ed
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	*(*uint16)(unsafe.Add(a, uint32(hJ))) = uint16(QX)
	u4 = hK + 1
	if uint32(u4) < uint32(ed+aG) {
		hJ = hJ + 2
		hK = u4
		goto lF
	}
	goto lp
lE:
	bA = 1
	goto J
ll:
	m.StepsLeft = b - 1
	QZ = Fn1106(m, hH, aG)
	a = m.M
	b = m.StepsLeft
	if QZ != 0 {
		Q0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
		u5 = Q0
		goto lm
	}
	bA = 0
	goto J
ln:
	Q1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	base.MemoryCopy(m, Q1+u5<<1, ec, u6)
	goto lo
kU:
	u8 = af + 47
	hM = base.I32_trunc_sat_f64_s(cx)
	if 0 <= hM {
		goto lG
	}
	Q6 = 45
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(Q6)
	ee = 0 - hM
	hN = af + 17
lH:
	u9 = u8 - hN
	if u9 <= 9 {
		goto lI
	}
lJ:
	m.StepsLeft = b - 1
	Q8 = Fn622(m, hN, ee)
	a = m.M
	b = m.StepsLeft
	hO = Q8
lK:
	Q9 = 0
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(Q9)
	vd = hO - K
	goto kV
lG:
	ee = hM
	hN = K
	goto lH
lI:
	va = 1
	vb = int32(uint32((32-base.I32_clz(ee|va))*1233) >> 12)
	Q7 = *(*int32)(unsafe.Add(a, uint32(vb<<2)+uint32(_consts[14])))
	if u9 < vb-base.B2i32(uint32(ee) < uint32(Q7))+va {
		hO = u8
		goto lK
	}
	goto lJ
kW:
	*(*int32)(unsafe.Add(a, uint32(u7))) = vd
	goto kX
k1:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
kY:
	Rh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(Rh) < uint32(aH+b8) {
		goto lL
	}
	vg = b8
lM:
	if aH != 0 {
		goto lN
	}
lO:
	Rl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Rl + aH
	goto at
lL:
	m.StepsLeft = b - 1
	Ri = Fn1105(m, vf, aH)
	a = m.M
	b = m.StepsLeft
	if Ri != 0 {
		Rj = *(*int32)(unsafe.Add(a, uint32(u)+16))
		vg = Rj
		goto lM
	}
	hS = 0
	goto a9
lN:
	Rk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	base.MemoryCopy(m, Rk+vg, K, aH)
	goto lO
kZ:
	m.StepsLeft = b - 1
	Rn = Fn1106(m, vf, aH)
	a = m.M
	b = m.StepsLeft
	if Rn != 0 {
		Ro = *(*int32)(unsafe.Add(a, uint32(u)+16))
		vh = Ro
		goto k0
	}
	hS = 0
	goto a9
k2:
	ef = K
	goto k3
k4:
	vj = vi
	goto k5
k6:
	if K == ve {
		goto at
	}
	hQ = vk
	hR = ef
lP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	*(*uint16)(unsafe.Add(a, uint32(hQ))) = uint16(Rp)
	vl = hR + 1
	if uint32(vl) < uint32(aH+ef) {
		hQ = hQ + 2
		hR = vl
		goto lP
	}
	goto at
d2:
	bD = 1
	goto z
aJ:
	Rt = *(*int32)(unsafe.Add(a, uint32(J)))
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt+40)))
	cy = *(*float64)(unsafe.Add(a, uint32(Ru)))
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = e1
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = e1
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = e1
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = e1
	vn = 16
	L = ag + vn
	vo = ag + 12
	hT = 0
	Rv = m.G0
	b9 = Rv - vn
	m.G0 = b9
	if base.B2i32(base.F64_ge(cy, float64(-2.147483648e+09)) == hT)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(cy)&9223372036854775807))|(base.B2i32(base.F64_le(cy, float64(2.147483647e+09)) == hT)|base.F64_ne(cy, base.F64_trunc(cy))) == hT {
		goto lQ
	}
	RA = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if RA&1 != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	RB = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if RB == 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = 6
	*(*int64)(unsafe.Add(a, _consts[16])) = 94489280506
	RC = 101
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(RC)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[19])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[20])) = 9
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bb:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = L
	m.StepsLeft = b - 1
	Fn10886(m, cy, b9+4)
	a = m.M
	b = m.StepsLeft
	vt = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	RD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	RE = 0
	*(*uint8)(unsafe.Add(a, uint32(vt+RD))) = uint8(RE)
	vu = vt
lR:
	if vo != 0 {
		goto lS
	}
lT:
	m.G0 = b9 + 16
	RF = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	vv = L + RF
	aI = vv - L
	vw = d + 8
	ca = *(*int32)(unsafe.Add(a, uint32(v)+16))
	RG = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if RG == 1 {
		goto lU
	}
	RM = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(RM-ca) < uint32(aI) {
		goto lV
	}
	vy = ca
lW:
	hX = vy + aI
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = hX
	if uint32(hX) < uint32(ca) {
		goto lX
	}
	if L != 0 {
		goto lY
	}
	eh = 1
lZ:
	vz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if vz != 0 {
		goto l0
	}
	vA = 2
l1:
	vB = ca<<1 + vA
	if uint32(aI) <= 15 {
		goto l2
	}
	m.StepsLeft = b - 1
	Fn315(m, eh, aI, vB, hX-ca)
	a = m.M
	b = m.StepsLeft
au:
	h0 = 1
bc:
	if h0 == 0 {
		bD = P
		goto z
	}
	if h == 1 {
		goto l3
	}
	h1 = 8
	vD = h - 1
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if RQ != 0 {
		goto l5
	}
l6:
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	RS = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if RS != 0 {
		goto l7
	}
l8:
	Sb = *(*int32)(unsafe.Add(a, uint32(J)))
	Sc = *(*int32)(unsafe.Add(a, uint32(Sb+40)))
	cz = *(*float64)(unsafe.Add(a, uint32(Sc+h1)))
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = e2
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = e2
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = e2
	*(*int64)(unsafe.Add(a, uint32(L))) = e2
	vQ = ag + 12
	h6 = 0
	Sd = m.G0
	cc = Sd - 16
	m.G0 = cc
	if base.B2i32(base.F64_ge(cz, float64(-2.147483648e+09)) == h6)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(cz)&9223372036854775807))|(base.B2i32(base.F64_le(cz, float64(2.147483647e+09)) == h6)|base.F64_ne(cz, base.F64_trunc(cz))) == h6 {
		goto l9
	}
	Si = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if Si&1 != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	Sj = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if Sj == 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = 6
	*(*int64)(unsafe.Add(a, _consts[16])) = 94489280506
	Sk = 101
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(Sk)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[19])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[20])) = 9
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bd:
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = L
	m.StepsLeft = b - 1
	Fn10886(m, cz, cc+4)
	a = m.M
	b = m.StepsLeft
	vV = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	Sl = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	Sm = 0
	*(*uint8)(unsafe.Add(a, uint32(vV+Sl))) = uint8(Sm)
	vW = vV
ma:
	if vQ != 0 {
		goto mb
	}
mc:
	m.G0 = cc + 16
	Sn = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	vX = L + Sn
	aK = vX - L
	vY = d + 8
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	So = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if So == 1 {
		goto md
	}
	Su = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(Su-cd) < uint32(aK) {
		goto me
	}
	v0 = cd
mf:
	ia = v0 + aK
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ia
	if uint32(ia) < uint32(cd) {
		goto mg
	}
	if L != 0 {
		goto mh
	}
	el = 1
mi:
	v1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if v1 != 0 {
		goto mj
	}
	v2 = 2
mk:
	v3 = cd<<1 + v2
	if uint32(aK) <= 15 {
		goto ml
	}
	m.StepsLeft = b - 1
	Fn315(m, el, aK, v3, ia-cd)
	a = m.M
	b = m.StepsLeft
av:
	id = 1
be:
	if id == 0 {
		bD = P
		goto z
	}
	v5 = vD - 1
	if v5 != 0 {
		h1 = h1 + 8
		vD = v5
		goto l4
	}
	bD = 1
	goto z
lQ:
	vp = ag + 47
	hU = base.I32_trunc_sat_f64_s(cy)
	if 0 <= hU {
		goto mm
	}
	Rw = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Rw)
	eg = 0 - hU
	hV = ag + 17
mn:
	vq = vp - hV
	if vq <= 9 {
		goto mo
	}
mp:
	m.StepsLeft = b - 1
	Ry = Fn622(m, hV, eg)
	a = m.M
	b = m.StepsLeft
	hW = Ry
mq:
	Rz = 0
	*(*uint8)(unsafe.Add(a, uint32(hW))) = uint8(Rz)
	vu = hW - L
	goto lR
mm:
	eg = hU
	hV = L
	goto mn
mo:
	vr = 1
	vs = int32(uint32((32-base.I32_clz(eg|vr))*1233) >> 12)
	Rx = *(*int32)(unsafe.Add(a, uint32(vs<<2)+uint32(_consts[14])))
	if vq < vs-base.B2i32(uint32(eg) < uint32(Rx))+vr {
		hW = vp
		goto mq
	}
	goto mp
lS:
	*(*int32)(unsafe.Add(a, uint32(vo))) = vu
	goto lT
lX:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
lU:
	RH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(RH) < uint32(aI+ca) {
		goto mr
	}
	vx = ca
ms:
	if aI != 0 {
		goto mt
	}
mu:
	RL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = RL + aI
	goto au
mr:
	m.StepsLeft = b - 1
	RI = Fn1105(m, vw, aI)
	a = m.M
	b = m.StepsLeft
	if RI != 0 {
		RJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
		vx = RJ
		goto ms
	}
	h0 = 0
	goto bc
mt:
	RK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, RK+vx, L, aI)
	goto mu
lV:
	m.StepsLeft = b - 1
	RN = Fn1106(m, vw, aI)
	a = m.M
	b = m.StepsLeft
	if RN != 0 {
		RO = *(*int32)(unsafe.Add(a, uint32(v)+16))
		vy = RO
		goto lW
	}
	h0 = 0
	goto bc
lY:
	eh = L
	goto lZ
l0:
	vA = vz
	goto l1
l2:
	if L == vv {
		goto au
	}
	hY = vB
	hZ = eh
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	*(*uint16)(unsafe.Add(a, uint32(hY))) = uint16(RP)
	vC = hZ + 1
	if uint32(vC) < uint32(aI+eh) {
		hY = hY + 2
		hZ = vC
		goto mv
	}
	goto au
l3:
	bD = 1
	goto z
l5:
	m.StepsLeft = b - 1
	RR = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if RR == 0 {
		bD = P
		goto z
	}
	goto l6
l7:
	h2 = d + 8
	RT = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if RT != 1 {
		goto bf
	}
	vE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if vE&1024 != 0 {
		goto mw
	}
	m.StepsLeft = b - 1
	R0 = Fn5134(m, v)
	a = m.M
	b = m.StepsLeft
	if R0 != 0 {
		goto bf
	}
	bC = 0
K:
	if bC == 0 {
		bD = P
		goto z
	}
	goto l8
bf:
	R1 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if vI&64 != 0 {
		goto mx
	}
	ei = R1
my:
	cb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if vI&1024 != 0 {
		goto mz
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(R6) < uint32(aJ+cb) {
		goto mA
	}
	vO = cb
mB:
	vP = aJ << 1
	if vP != 0 {
		goto mC
	}
mD:
	Sa = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Sa + aJ
mE:
	bC = 1
	goto K
mw:
	RU = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	RV = *(*int32)(unsafe.Add(a, uint32(v)+20))
	vF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if uint32(RV) < uint32(vF+c6) {
		goto mF
	}
	vG = vF
mG:
	if c6 != 0 {
		goto mH
	}
mI:
	RZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = RZ + c6
	bC = 1
	goto K
mF:
	m.StepsLeft = b - 1
	RW = Fn1105(m, h2, c6)
	a = m.M
	b = m.StepsLeft
	if RW != 0 {
		RX = *(*int32)(unsafe.Add(a, uint32(v)+16))
		vG = RX
		goto mG
	}
	bC = 0
	goto K
mH:
	RY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if vE&64 != 0 {
		goto mJ
	}
	vH = RU
mK:
	base.MemoryCopy(m, RY+vG, vH, c6)
	goto mI
mJ:
	vH = bj + 8
	goto mK
mx:
	ei = bj + 8
	goto my
mL:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
mz:
	R2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(R2-cb) < uint32(aJ) {
		goto mM
	}
	vJ = cb
mN:
	h3 = vJ + aJ
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h3
	if uint32(h3) < uint32(cb) {
		goto mL
	}
	if ei != 0 {
		goto mO
	}
	ej = 1
mP:
	vK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if vK != 0 {
		goto mQ
	}
	vL = 2
mR:
	vM = cb<<1 + vL
	if uint32(aJ) <= 15 {
		goto mS
	}
	m.StepsLeft = b - 1
	Fn315(m, ej, aJ, vM, h3-cb)
	a = m.M
	b = m.StepsLeft
	bC = 1
	goto K
mM:
	m.StepsLeft = b - 1
	R3 = Fn1106(m, h2, aJ)
	a = m.M
	b = m.StepsLeft
	if R3 != 0 {
		R4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
		vJ = R4
		goto mN
	}
	bC = 0
	goto K
mO:
	ej = ei
	goto mP
mQ:
	vL = vK
	goto mR
mS:
	if aJ == 0 {
		goto mT
	}
	h4 = vM
	h5 = ej
mU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint16)(unsafe.Add(a, uint32(h4))) = uint16(R5)
	vN = h5 + 1
	if uint32(vN) < uint32(ej+aJ) {
		h4 = h4 + 2
		h5 = vN
		goto mU
	}
	goto mE
mT:
	bC = 1
	goto K
mA:
	m.StepsLeft = b - 1
	R7 = Fn1106(m, h2, aJ)
	a = m.M
	b = m.StepsLeft
	if R7 != 0 {
		R8 = *(*int32)(unsafe.Add(a, uint32(v)+16))
		vO = R8
		goto mB
	}
	bC = 0
	goto K
mC:
	R9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, R9+vO<<1, ei, vP)
	goto mD
l9:
	vR = ag + 47
	h7 = base.I32_trunc_sat_f64_s(cz)
	if 0 <= h7 {
		goto mV
	}
	Se = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Se)
	ek = 0 - h7
	h8 = ag + 17
mW:
	vS = vR - h8
	if vS <= 9 {
		goto mX
	}
mY:
	m.StepsLeft = b - 1
	Sg = Fn622(m, h8, ek)
	a = m.M
	b = m.StepsLeft
	h9 = Sg
mZ:
	Sh = 0
	*(*uint8)(unsafe.Add(a, uint32(h9))) = uint8(Sh)
	vW = h9 - L
	goto ma
mV:
	ek = h7
	h8 = L
	goto mW
mX:
	vT = 1
	vU = int32(uint32((32-base.I32_clz(ek|vT))*1233) >> 12)
	Sf = *(*int32)(unsafe.Add(a, uint32(vU<<2)+uint32(_consts[14])))
	if vS < vU-base.B2i32(uint32(ek) < uint32(Sf))+vT {
		h9 = vR
		goto mZ
	}
	goto mY
mb:
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vW
	goto mc
mg:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
md:
	Sp = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(Sp) < uint32(aK+cd) {
		goto m0
	}
	vZ = cd
m1:
	if aK != 0 {
		goto m2
	}
m3:
	St = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = St + aK
	goto av
m0:
	m.StepsLeft = b - 1
	Sq = Fn1105(m, vY, aK)
	a = m.M
	b = m.StepsLeft
	if Sq != 0 {
		Sr = *(*int32)(unsafe.Add(a, uint32(v)+16))
		vZ = Sr
		goto m1
	}
	id = 0
	goto be
m2:
	Ss = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, Ss+vZ, L, aK)
	goto m3
me:
	m.StepsLeft = b - 1
	Sv = Fn1106(m, vY, aK)
	a = m.M
	b = m.StepsLeft
	if Sv != 0 {
		Sw = *(*int32)(unsafe.Add(a, uint32(v)+16))
		v0 = Sw
		goto mf
	}
	id = 0
	goto be
mh:
	el = L
	goto mi
mj:
	v2 = v1
	goto mk
ml:
	if L == vX {
		goto av
	}
	ib = v3
	ic = el
m4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	*(*uint16)(unsafe.Add(a, uint32(ib))) = uint16(Sx)
	v4 = ic + 1
	if uint32(v4) < uint32(aK+el) {
		ib = ib + 2
		ic = v4
		goto m4
	}
	goto av
d1:
	bF = 1
	goto y
aI:
	SB = *(*int32)(unsafe.Add(a, uint32(J)))
	SC = *(*int32)(unsafe.Add(a, uint32(SB+40)))
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(SC))))
	ig = 0
	*(*uint8)(unsafe.Add(a, uint32(bE)+14)) = uint8(ig)
	*(*uint16)(unsafe.Add(a, uint32(bE)+12)) = uint16(ig)
	v7 = bE + 12
	m.StepsLeft = b - 1
	SE = Fn622(m, v7, SD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	SF = Fn1520(m, ie, v7, SE)
	a = m.M
	b = m.StepsLeft
	if SF == ig {
		goto m5
	}
	v8 = 1
	if h == v8 {
		bF = v8
		goto y
	}
	ih = 1
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if SG == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	SH = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if SH != 0 {
		goto bg
	}
	bF = 0
	goto y
m5:
	bF = 0
	goto y
m7:
	bF = wb
	goto y
bg:
	v9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	SI = *(*int32)(unsafe.Add(a, uint32(v9)+4))
	if SI == 0 {
		goto m8
	}
	m.StepsLeft = b - 1
	SJ = Fn1104(m, ie, v9)
	a = m.M
	b = m.StepsLeft
	if SJ == 0 {
		bF = 0
		goto y
	}
m8:
	SK = *(*int32)(unsafe.Add(a, uint32(J)))
	SL = *(*int32)(unsafe.Add(a, uint32(SK+40)))
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(SL+ih))))
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(bE)+14)) = uint8(em)
	*(*uint16)(unsafe.Add(a, uint32(bE)+12)) = uint16(em)
	wa = bE + 12
	m.StepsLeft = b - 1
	SN = Fn622(m, wa, SM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	SO = Fn1520(m, ie, wa, SN)
	a = m.M
	b = m.StepsLeft
	if SO == em {
		bF = em
		goto y
	}
	wb = 1
	wc = ih + wb
	if h != wc {
		ih = wc
		goto m6
	}
	goto m7
R:
	eC = 0
	goto ac
dn:
	m.StepsLeft = b - 1
	SR = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if SR == 0 {
		goto R
	}
	goto do
dp:
	SU = 45
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(SU)
	f = wd
	bn = 0 - jX
	goto dq
dr:
	wf = int32(uint32((64-base.I32_wrap_i64(base.I64_clz(bn|1)))*1233) >> 12)
	aau = *(*int64)(unsafe.Add(a, uint32(wf<<3)+uint32(_consts[22])))
	if we < wf-base.B2i32(uint64(bn) < uint64(aau))+1 {
		es = en
		goto aE
	}
	goto ds
dt:
	if 10000000000 <= uint64(bn) {
		goto m9
	}
	ce = f
	jZ = bn
na:
	E2 = 100000000
	E3 = base.I64_div_u_s(jZ, E2)
	c8 = 1
	Tq = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(E3)<<(uint(c8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(Tq)
	wY = base.I32_wrap_i64(jZ - E3*E2)
	wZ = 1000000
	w0 = base.I32_div_u_s(wY, wZ)
	Tr = int32(*(*uint16)(unsafe.Add(a, uint32(w0<<(uint(c8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ce)+2)) = uint16(Tr)
	w1 = wY - w0*wZ
	w2 = 10000
	w3 = base.I32_div_u_s(w1, w2)
	Ts = int32(*(*uint16)(unsafe.Add(a, uint32(w3<<(uint(c8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ce)+4)) = uint16(Ts)
	w4 = w1 - w3*w2
	w5 = 65535
	w6 = 100
	w7 = base.I32_div_u_s(w4&w5, w6)
	Tt = int32(*(*uint16)(unsafe.Add(a, uint32(w7<<(uint(c8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ce)+6)) = uint16(Tt)
	Tu = int32(*(*uint16)(unsafe.Add(a, uint32((w4-w7*w6)&w5<<(uint(c8)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(ce)+8)) = uint16(Tu)
	es = ce + 10
	goto aE
m9:
	E0 = 10000000000
	E1 = base.I64_div_u_s(bn, E0)
	V = base.I32_wrap_i64(E1)
	if uint32(V) <= 999999 {
		goto nb
	}
	if uint32(V) <= 99999999 {
		goto nc
	}
	in = base.I32_div_u_s(V, int32(100000000))
	if uint32(V) <= 999999999 {
		goto nd
	}
	c7 = 1
	Tl = int32(*(*uint16)(unsafe.Add(a, uint32(in<<(uint(c7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Tl)
	wO = V - in*100000000
	wP = 1000000
	wQ = base.I32_div_u_s(wO, wP)
	Tm = int32(*(*uint16)(unsafe.Add(a, uint32(wQ<<(uint(c7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Tm)
	wR = wO - wQ*wP
	wS = 10000
	wT = base.I32_div_u_s(wR, wS)
	Tn = int32(*(*uint16)(unsafe.Add(a, uint32(wT<<(uint(c7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Tn)
	wU = wR - wT*wS
	wV = 65535
	wW = 100
	wX = base.I32_div_u_s(wU&wV, wW)
	To = int32(*(*uint16)(unsafe.Add(a, uint32(wX<<(uint(c7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(To)
	Tp = int32(*(*uint16)(unsafe.Add(a, uint32((wU-wX*wW)&wV<<(uint(c7)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(Tp)
	a3 = f + 10
o:
	ce = a3
	jZ = bn - E1*E0
	goto na
nb:
	if uint32(V) <= 9999 {
		goto ne
	}
	ij = base.I32_div_u_s(V, int32(10000))
	if uint32(V) <= 99999 {
		goto nf
	}
	ik = 1
	S5 = int32(*(*uint16)(unsafe.Add(a, uint32(ij<<(uint(ik)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S5)
	wm = V - ij*10000
	wn = 65535
	wo = 100
	wp = base.I32_div_u_s(wm&wn, wo)
	S6 = int32(*(*uint16)(unsafe.Add(a, uint32(wp<<(uint(ik)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(S6)
	S7 = int32(*(*uint16)(unsafe.Add(a, uint32((wm-wp*wo)&wn<<(uint(ik)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(S7)
	a3 = f + 6
	goto o
ne:
	if uint32(V) <= 99 {
		goto ng
	}
	wg = V & 65535
	ii = base.I32_div_u_s(wg, int32(100))
	if uint32(V) <= 999 {
		goto nh
	}
	wh = 1
	S0 = int32(*(*uint16)(unsafe.Add(a, uint32(ii<<(uint(wh)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S0)
	S1 = int32(*(*uint16)(unsafe.Add(a, uint32((V-ii*100)&65535<<(uint(wh)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(S1)
	a3 = f + 4
	goto o
ng:
	if !(uint32(V) <= 9) {
		SW = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(SW)
		a3 = f + 2
		goto o
	}
	SV = V | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(SV)
	a3 = f + 1
	goto o
nh:
	SX = ii | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(SX)
	SY = base.I32_rem_u_s(wg, int32(100))
	SZ = int32(*(*uint16)(unsafe.Add(a, uint32(SY<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(SZ)
	a3 = f + 3
	goto o
nf:
	S2 = ij | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S2)
	wi = base.I32_rem_u_s(V, int32(10000))
	wj = 100
	wk = base.I32_div_u_s(wi, wj)
	wl = 1
	S3 = int32(*(*uint16)(unsafe.Add(a, uint32(wk<<(uint(wl)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(S3)
	S4 = int32(*(*uint16)(unsafe.Add(a, uint32((wi-wk*wj)&65535<<(uint(wl)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(S4)
	a3 = f + 5
	goto o
nc:
	il = base.I32_div_u_s(V, int32(1000000))
	if !(uint32(V) <= 9999999) {
		eo = 1
		Tc = int32(*(*uint16)(unsafe.Add(a, uint32(il<<(uint(eo)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Tc)
		wx = V - il*1000000
		wy = 10000
		wz = base.I32_div_u_s(wx, wy)
		Td = int32(*(*uint16)(unsafe.Add(a, uint32(wz<<(uint(eo)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Td)
		wA = wx - wz*wy
		wB = 65535
		wC = 100
		wD = base.I32_div_u_s(wA&wB, wC)
		Te = int32(*(*uint16)(unsafe.Add(a, uint32(wD<<(uint(eo)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Te)
		Tf = int32(*(*uint16)(unsafe.Add(a, uint32((wA-wD*wC)&wB<<(uint(eo)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Tf)
		a3 = f + 8
		goto o
	}
	S8 = il + 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S8)
	wq = base.I32_rem_u_s(V, int32(1000000))
	wr = 10000
	ws = base.I32_div_u_s(wq, wr)
	im = 1
	S9 = int32(*(*uint16)(unsafe.Add(a, uint32(ws<<(uint(im)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(S9)
	wt = wq - ws*wr
	wu = 65535
	wv = 100
	ww = base.I32_div_u_s(wt&wu, wv)
	Ta = int32(*(*uint16)(unsafe.Add(a, uint32(ww<<(uint(im)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(Ta)
	Tb = int32(*(*uint16)(unsafe.Add(a, uint32((wt-ww*wv)&wu<<(uint(im)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+5)) = uint16(Tb)
	a3 = f + 7
	goto o
nd:
	Tg = in | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Tg)
	wE = base.I32_rem_u_s(V, int32(100000000))
	wF = 1000000
	wG = base.I32_div_u_s(wE, wF)
	ep = 1
	Th = int32(*(*uint16)(unsafe.Add(a, uint32(wG<<(uint(ep)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(Th)
	wH = wE - wG*wF
	wI = 10000
	wJ = base.I32_div_u_s(wH, wI)
	Ti = int32(*(*uint16)(unsafe.Add(a, uint32(wJ<<(uint(ep)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(Ti)
	wK = wH - wJ*wI
	wL = 65535
	wM = 100
	wN = base.I32_div_u_s(wK&wL, wM)
	Tj = int32(*(*uint16)(unsafe.Add(a, uint32(wN<<(uint(ep)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+5)) = uint16(Tj)
	Tk = int32(*(*uint16)(unsafe.Add(a, uint32((wK-wN*wM)&wL<<(uint(ep)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+7)) = uint16(Tk)
	a3 = f + 9
	goto o
du:
	if uint32(W) <= 9999 {
		goto ni
	}
	ip = base.I32_div_u_s(W, int32(10000))
	if uint32(W) <= 99999 {
		goto nj
	}
	iq = 1
	TF = int32(*(*uint16)(unsafe.Add(a, uint32(ip<<(uint(iq)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(TF)
	xe = W - ip*10000
	xf = 65535
	xg = 100
	xh = base.I32_div_u_s(xe&xf, xg)
	TG = int32(*(*uint16)(unsafe.Add(a, uint32(xh<<(uint(iq)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(TG)
	TH = int32(*(*uint16)(unsafe.Add(a, uint32((xe-xh*xg)&xf<<(uint(iq)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(TH)
	a4 = f + 6
	goto d
ni:
	if uint32(W) <= 99 {
		goto nk
	}
	w8 = W & 65535
	io = base.I32_div_u_s(w8, int32(100))
	if uint32(W) <= 999 {
		goto nl
	}
	w9 = 1
	TA = int32(*(*uint16)(unsafe.Add(a, uint32(io<<(uint(w9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(TA)
	TB = int32(*(*uint16)(unsafe.Add(a, uint32((W-io*100)&65535<<(uint(w9)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(TB)
	a4 = f + 4
	goto d
nk:
	if !(uint32(W) <= 9) {
		Tw = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Tw)
		a4 = f + 2
		goto d
	}
	Tv = W | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Tv)
	a4 = f + 1
	goto d
nl:
	Tx = io | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Tx)
	Ty = base.I32_rem_u_s(w8, int32(100))
	Tz = int32(*(*uint16)(unsafe.Add(a, uint32(Ty<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(Tz)
	a4 = f + 3
	goto d
nj:
	TC = ip | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(TC)
	xa = base.I32_rem_u_s(W, int32(10000))
	xb = 100
	xc = base.I32_div_u_s(xa, xb)
	xd = 1
	TD = int32(*(*uint16)(unsafe.Add(a, uint32(xc<<(uint(xd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(TD)
	TE = int32(*(*uint16)(unsafe.Add(a, uint32((xa-xc*xb)&65535<<(uint(xd)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(TE)
	a4 = f + 5
	goto d
dv:
	ir = base.I32_div_u_s(W, int32(1000000))
	if !(uint32(W) <= 9999999) {
		eq = 1
		TM = int32(*(*uint16)(unsafe.Add(a, uint32(ir<<(uint(eq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(TM)
		xp = W - ir*1000000
		xq = 10000
		xr = base.I32_div_u_s(xp, xq)
		TN = int32(*(*uint16)(unsafe.Add(a, uint32(xr<<(uint(eq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(TN)
		xs = xp - xr*xq
		xt = 65535
		xu = 100
		xv = base.I32_div_u_s(xs&xt, xu)
		TO = int32(*(*uint16)(unsafe.Add(a, uint32(xv<<(uint(eq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(TO)
		TP = int32(*(*uint16)(unsafe.Add(a, uint32((xs-xv*xu)&xt<<(uint(eq)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(TP)
		a4 = f + 8
		goto d
	}
	TI = ir + 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(TI)
	xi = base.I32_rem_u_s(W, int32(1000000))
	xj = 10000
	xk = base.I32_div_u_s(xi, xj)
	is = 1
	TJ = int32(*(*uint16)(unsafe.Add(a, uint32(xk<<(uint(is)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(TJ)
	xl = xi - xk*xj
	xm = 65535
	xn = 100
	xo = base.I32_div_u_s(xl&xm, xn)
	TK = int32(*(*uint16)(unsafe.Add(a, uint32(xo<<(uint(is)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(TK)
	TL = int32(*(*uint16)(unsafe.Add(a, uint32((xl-xo*xn)&xm<<(uint(is)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+5)) = uint16(TL)
	a4 = f + 7
	goto d
dw:
	TQ = it | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(TQ)
	xw = base.I32_rem_u_s(W, int32(100000000))
	xx = 1000000
	xy = base.I32_div_u_s(xw, xx)
	er = 1
	TR = int32(*(*uint16)(unsafe.Add(a, uint32(xy<<(uint(er)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(TR)
	xz = xw - xy*xx
	xA = 10000
	xB = base.I32_div_u_s(xz, xA)
	TS = int32(*(*uint16)(unsafe.Add(a, uint32(xB<<(uint(er)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+3)) = uint16(TS)
	xC = xz - xB*xA
	xD = 65535
	xE = 100
	xF = base.I32_div_u_s(xC&xD, xE)
	TT = int32(*(*uint16)(unsafe.Add(a, uint32(xF<<(uint(er)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+5)) = uint16(TT)
	TU = int32(*(*uint16)(unsafe.Add(a, uint32((xC-xF*xE)&xD<<(uint(er)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+7)) = uint16(TU)
	a4 = f + 9
	goto d
dA:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	T1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(T1) < uint32(aL+cf) {
		goto nm
	}
	xR = cf
nn:
	if aL != 0 {
		goto no
	}
np:
	T5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = T5 + aL
	goto ad
nm:
	m.StepsLeft = b - 1
	T2 = Fn1105(m, xQ, aL)
	a = m.M
	b = m.StepsLeft
	if T2 != 0 {
		T3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
		xR = T3
		goto nn
	}
	ix = 0
	goto aF
no:
	T4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	base.MemoryCopy(m, T4+xR, N, aL)
	goto np
dy:
	m.StepsLeft = b - 1
	T7 = Fn1106(m, xQ, aL)
	a = m.M
	b = m.StepsLeft
	if T7 != 0 {
		T8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
		xS = T8
		goto dz
	}
	ix = 0
	goto aF
dB:
	et = N
	goto dC
dD:
	xU = xT
	goto dE
dF:
	if N == es {
		goto ad
	}
	iv = xV
	iw = et
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	*(*uint16)(unsafe.Add(a, uint32(iv))) = uint16(T9)
	xW = iw + 1
	if uint32(xW) < uint32(aL+et) {
		iv = iv + 2
		iw = xW
		goto nq
	}
	goto ad
dH:
	m.StepsLeft = b - 1
	Ub = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Ub == 0 {
		goto R
	}
	goto dI
dJ:
	iz = d + 8
	Ud = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if Ud != 1 {
		goto bh
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if xZ&1024 != 0 {
		goto nr
	}
	m.StepsLeft = b - 1
	Uk = Fn5134(m, w)
	a = m.M
	b = m.StepsLeft
	if Uk != 0 {
		goto bh
	}
	bG = 0
L:
	if bG == 0 {
		goto R
	}
	goto dK
bh:
	Ul = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	x3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if x3&64 != 0 {
		goto ns
	}
	eu = Ul
nt:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if x3&1024 != 0 {
		goto nu
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(Uq) < uint32(aM+cg) {
		goto nv
	}
	x9 = cg
nw:
	ya = aM << 1
	if ya != 0 {
		goto nx
	}
ny:
	Uu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = Uu + aM
nz:
	bG = 1
	goto L
nr:
	Ue = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	Uf = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	da = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if uint32(Uf) < uint32(x0+da) {
		goto nA
	}
	x1 = x0
nB:
	if da != 0 {
		goto nC
	}
nD:
	Uj = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = Uj + da
	bG = 1
	goto L
nA:
	m.StepsLeft = b - 1
	Ug = Fn1105(m, iz, da)
	a = m.M
	b = m.StepsLeft
	if Ug != 0 {
		Uh = *(*int32)(unsafe.Add(a, uint32(w)+16))
		x1 = Uh
		goto nB
	}
	bG = 0
	goto L
nC:
	Ui = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if xZ&64 != 0 {
		goto nE
	}
	x2 = Ue
nF:
	base.MemoryCopy(m, Ui+x1, x2, da)
	goto nD
nE:
	x2 = bk + 8
	goto nF
ns:
	eu = bk + 8
	goto nt
nG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
nu:
	Um = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(Um-cg) < uint32(aM) {
		goto nH
	}
	x4 = cg
nI:
	iA = x4 + aM
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iA
	if uint32(iA) < uint32(cg) {
		goto nG
	}
	if eu != 0 {
		goto nJ
	}
	ev = 1
nK:
	x5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x5 != 0 {
		goto nL
	}
	x6 = 2
nM:
	x7 = cg<<1 + x6
	if uint32(aM) <= 15 {
		goto nN
	}
	m.StepsLeft = b - 1
	Fn315(m, ev, aM, x7, iA-cg)
	a = m.M
	b = m.StepsLeft
	bG = 1
	goto L
nH:
	m.StepsLeft = b - 1
	Un = Fn1106(m, iz, aM)
	a = m.M
	b = m.StepsLeft
	if Un != 0 {
		Uo = *(*int32)(unsafe.Add(a, uint32(w)+16))
		x4 = Uo
		goto nI
	}
	bG = 0
	goto L
nJ:
	ev = eu
	goto nK
nL:
	x6 = x5
	goto nM
nN:
	if aM == 0 {
		goto nO
	}
	iB = x7
	iC = ev
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	*(*uint16)(unsafe.Add(a, uint32(iB))) = uint16(Up)
	x8 = iC + 1
	if uint32(x8) < uint32(ev+aM) {
		iB = iB + 2
		iC = x8
		goto nP
	}
	goto nz
nO:
	bG = 1
	goto L
nv:
	m.StepsLeft = b - 1
	Ur = Fn1106(m, iz, aM)
	a = m.M
	b = m.StepsLeft
	if Ur != 0 {
		Us = *(*int32)(unsafe.Add(a, uint32(w)+16))
		x9 = Us
		goto nw
	}
	bG = 0
	goto L
nx:
	Ut = *(*int32)(unsafe.Add(a, uint32(w)+12))
	base.MemoryCopy(m, Ut+x9<<1, eu, ya)
	goto ny
dL:
	Ux = 45
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Ux)
	g = wd
	bo = 0 - j0
	goto dM
dN:
	yc = int32(uint32((64-base.I32_wrap_i64(base.I64_clz(bo|1)))*1233) >> 12)
	aav = *(*int64)(unsafe.Add(a, uint32(yc<<3)+uint32(_consts[22])))
	if yb < yc-base.B2i32(uint64(bo) < uint64(aav))+1 {
		eA = en
		goto aG
	}
	goto dO
dP:
	X = base.I32_wrap_i64(bo)
	if uint32(X) <= 999999 {
		goto nQ
	}
	if uint32(X) <= 99999999 {
		goto nR
	}
	iI = base.I32_div_u_s(X, int32(100000000))
	if uint32(X) <= 999999999 {
		goto nS
	}
	db = 1
	UY = int32(*(*uint16)(unsafe.Add(a, uint32(iI<<(uint(db)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(UY)
	yL = X - iI*100000000
	yM = 1000000
	yN = base.I32_div_u_s(yL, yM)
	UZ = int32(*(*uint16)(unsafe.Add(a, uint32(yN<<(uint(db)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(UZ)
	yO = yL - yN*yM
	yP = 10000
	yQ = base.I32_div_u_s(yO, yP)
	U0 = int32(*(*uint16)(unsafe.Add(a, uint32(yQ<<(uint(db)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(U0)
	yR = yO - yQ*yP
	yS = 65535
	yT = 100
	yU = base.I32_div_u_s(yR&yS, yT)
	U1 = int32(*(*uint16)(unsafe.Add(a, uint32(yU<<(uint(db)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(U1)
	U2 = int32(*(*uint16)(unsafe.Add(a, uint32((yR-yU*yT)&yS<<(uint(db)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(U2)
	a5 = g + 10
p:
	eA = a5
	goto aG
nQ:
	if uint32(X) <= 9999 {
		goto nT
	}
	iE = base.I32_div_u_s(X, int32(10000))
	if uint32(X) <= 99999 {
		goto nU
	}
	iF = 1
	UI = int32(*(*uint16)(unsafe.Add(a, uint32(iE<<(uint(iF)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(UI)
	yj = X - iE*10000
	yk = 65535
	yl = 100
	ym = base.I32_div_u_s(yj&yk, yl)
	UJ = int32(*(*uint16)(unsafe.Add(a, uint32(ym<<(uint(iF)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(UJ)
	UK = int32(*(*uint16)(unsafe.Add(a, uint32((yj-ym*yl)&yk<<(uint(iF)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(UK)
	a5 = g + 6
	goto p
nT:
	if uint32(X) <= 99 {
		goto nV
	}
	yd = X & 65535
	iD = base.I32_div_u_s(yd, int32(100))
	if uint32(X) <= 999 {
		goto nW
	}
	ye = 1
	UD = int32(*(*uint16)(unsafe.Add(a, uint32(iD<<(uint(ye)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(UD)
	UE = int32(*(*uint16)(unsafe.Add(a, uint32((X-iD*100)&65535<<(uint(ye)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(UE)
	a5 = g + 4
	goto p
nV:
	if !(uint32(X) <= 9) {
		Uz = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Uz)
		a5 = g + 2
		goto p
	}
	Uy = X | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Uy)
	a5 = g + 1
	goto p
nW:
	UA = iD | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(UA)
	UB = base.I32_rem_u_s(yd, int32(100))
	UC = int32(*(*uint16)(unsafe.Add(a, uint32(UB<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(UC)
	a5 = g + 3
	goto p
nU:
	UF = iE | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(UF)
	yf = base.I32_rem_u_s(X, int32(10000))
	yg = 100
	yh = base.I32_div_u_s(yf, yg)
	yi = 1
	UG = int32(*(*uint16)(unsafe.Add(a, uint32(yh<<(uint(yi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(UG)
	UH = int32(*(*uint16)(unsafe.Add(a, uint32((yf-yh*yg)&65535<<(uint(yi)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+3)) = uint16(UH)
	a5 = g + 5
	goto p
nR:
	iG = base.I32_div_u_s(X, int32(1000000))
	if !(uint32(X) <= 9999999) {
		ew = 1
		UP = int32(*(*uint16)(unsafe.Add(a, uint32(iG<<(uint(ew)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(UP)
		yu = X - iG*1000000
		yv = 10000
		yw = base.I32_div_u_s(yu, yv)
		UQ = int32(*(*uint16)(unsafe.Add(a, uint32(yw<<(uint(ew)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(UQ)
		yx = yu - yw*yv
		yy = 65535
		yz = 100
		yA = base.I32_div_u_s(yx&yy, yz)
		UR = int32(*(*uint16)(unsafe.Add(a, uint32(yA<<(uint(ew)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(UR)
		US = int32(*(*uint16)(unsafe.Add(a, uint32((yx-yA*yz)&yy<<(uint(ew)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(US)
		a5 = g + 8
		goto p
	}
	UL = iG + 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(UL)
	yn = base.I32_rem_u_s(X, int32(1000000))
	yo = 10000
	yp = base.I32_div_u_s(yn, yo)
	iH = 1
	UM = int32(*(*uint16)(unsafe.Add(a, uint32(yp<<(uint(iH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(UM)
	yq = yn - yp*yo
	yr = 65535
	ys = 100
	yt = base.I32_div_u_s(yq&yr, ys)
	UN = int32(*(*uint16)(unsafe.Add(a, uint32(yt<<(uint(iH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+3)) = uint16(UN)
	UO = int32(*(*uint16)(unsafe.Add(a, uint32((yq-yt*ys)&yr<<(uint(iH)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+5)) = uint16(UO)
	a5 = g + 7
	goto p
nS:
	UT = iI | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(UT)
	yB = base.I32_rem_u_s(X, int32(100000000))
	yC = 1000000
	yD = base.I32_div_u_s(yB, yC)
	ex = 1
	UU = int32(*(*uint16)(unsafe.Add(a, uint32(yD<<(uint(ex)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(UU)
	yE = yB - yD*yC
	yF = 10000
	yG = base.I32_div_u_s(yE, yF)
	UV = int32(*(*uint16)(unsafe.Add(a, uint32(yG<<(uint(ex)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+3)) = uint16(UV)
	yH = yE - yG*yF
	yI = 65535
	yJ = 100
	yK = base.I32_div_u_s(yH&yI, yJ)
	UW = int32(*(*uint16)(unsafe.Add(a, uint32(yK<<(uint(ex)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+5)) = uint16(UW)
	UX = int32(*(*uint16)(unsafe.Add(a, uint32((yH-yK*yJ)&yI<<(uint(ex)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+7)) = uint16(UX)
	a5 = g + 9
	goto p
dQ:
	E4 = 10000000000
	E5 = base.I64_div_u_s(bo, E4)
	Y = base.I32_wrap_i64(E5)
	if uint32(Y) <= 999999 {
		goto nX
	}
	if uint32(Y) <= 99999999 {
		goto nY
	}
	iO = base.I32_div_u_s(Y, int32(100000000))
	if uint32(Y) <= 999999999 {
		goto nZ
	}
	dc = 1
	Vt = int32(*(*uint16)(unsafe.Add(a, uint32(iO<<(uint(dc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Vt)
	zt = Y - iO*100000000
	zu = 1000000
	zv = base.I32_div_u_s(zt, zu)
	Vu = int32(*(*uint16)(unsafe.Add(a, uint32(zv<<(uint(dc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Vu)
	zw = zt - zv*zu
	zx = 10000
	zy = base.I32_div_u_s(zw, zx)
	Vv = int32(*(*uint16)(unsafe.Add(a, uint32(zy<<(uint(dc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Vv)
	zz = zw - zy*zx
	zA = 65535
	zB = 100
	zC = base.I32_div_u_s(zz&zA, zB)
	Vw = int32(*(*uint16)(unsafe.Add(a, uint32(zC<<(uint(dc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Vw)
	Vx = int32(*(*uint16)(unsafe.Add(a, uint32((zz-zC*zB)&zA<<(uint(dc)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(Vx)
	a6 = g + 10
q:
	ch = a6
	j2 = bo - E5*E4
	goto dR
nX:
	if uint32(Y) <= 9999 {
		goto n0
	}
	iK = base.I32_div_u_s(Y, int32(10000))
	if uint32(Y) <= 99999 {
		goto n1
	}
	iL = 1
	Vd = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<(uint(iL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Vd)
	y1 = Y - iK*10000
	y2 = 65535
	y3 = 100
	y4 = base.I32_div_u_s(y1&y2, y3)
	Ve = int32(*(*uint16)(unsafe.Add(a, uint32(y4<<(uint(iL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Ve)
	Vf = int32(*(*uint16)(unsafe.Add(a, uint32((y1-y4*y3)&y2<<(uint(iL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Vf)
	a6 = g + 6
	goto q
n0:
	if uint32(Y) <= 99 {
		goto n2
	}
	yV = Y & 65535
	iJ = base.I32_div_u_s(yV, int32(100))
	if uint32(Y) <= 999 {
		goto n3
	}
	yW = 1
	U8 = int32(*(*uint16)(unsafe.Add(a, uint32(iJ<<(uint(yW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U8)
	U9 = int32(*(*uint16)(unsafe.Add(a, uint32((Y-iJ*100)&65535<<(uint(yW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(U9)
	a6 = g + 4
	goto q
n2:
	if !(uint32(Y) <= 9) {
		U4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U4)
		a6 = g + 2
		goto q
	}
	U3 = Y | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U3)
	a6 = g + 1
	goto q
n3:
	U5 = iJ | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U5)
	U6 = base.I32_rem_u_s(yV, int32(100))
	U7 = int32(*(*uint16)(unsafe.Add(a, uint32(U6<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(U7)
	a6 = g + 3
	goto q
n1:
	Va = iK | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Va)
	yX = base.I32_rem_u_s(Y, int32(10000))
	yY = 100
	yZ = base.I32_div_u_s(yX, yY)
	y0 = 1
	Vb = int32(*(*uint16)(unsafe.Add(a, uint32(yZ<<(uint(y0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(Vb)
	Vc = int32(*(*uint16)(unsafe.Add(a, uint32((yX-yZ*yY)&65535<<(uint(y0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+3)) = uint16(Vc)
	a6 = g + 5
	goto q
nY:
	iM = base.I32_div_u_s(Y, int32(1000000))
	if !(uint32(Y) <= 9999999) {
		ey = 1
		Vk = int32(*(*uint16)(unsafe.Add(a, uint32(iM<<(uint(ey)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Vk)
		zc = Y - iM*1000000
		zd = 10000
		ze = base.I32_div_u_s(zc, zd)
		Vl = int32(*(*uint16)(unsafe.Add(a, uint32(ze<<(uint(ey)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Vl)
		zf = zc - ze*zd
		zg = 65535
		zh = 100
		zi = base.I32_div_u_s(zf&zg, zh)
		Vm = int32(*(*uint16)(unsafe.Add(a, uint32(zi<<(uint(ey)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Vm)
		Vn = int32(*(*uint16)(unsafe.Add(a, uint32((zf-zi*zh)&zg<<(uint(ey)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Vn)
		a6 = g + 8
		goto q
	}
	Vg = iM + 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Vg)
	y5 = base.I32_rem_u_s(Y, int32(1000000))
	y6 = 10000
	y7 = base.I32_div_u_s(y5, y6)
	iN = 1
	Vh = int32(*(*uint16)(unsafe.Add(a, uint32(y7<<(uint(iN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(Vh)
	y8 = y5 - y7*y6
	y9 = 65535
	za = 100
	zb = base.I32_div_u_s(y8&y9, za)
	Vi = int32(*(*uint16)(unsafe.Add(a, uint32(zb<<(uint(iN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+3)) = uint16(Vi)
	Vj = int32(*(*uint16)(unsafe.Add(a, uint32((y8-zb*za)&y9<<(uint(iN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+5)) = uint16(Vj)
	a6 = g + 7
	goto q
nZ:
	Vo = iO | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Vo)
	zj = base.I32_rem_u_s(Y, int32(100000000))
	zk = 1000000
	zl = base.I32_div_u_s(zj, zk)
	ez = 1
	Vp = int32(*(*uint16)(unsafe.Add(a, uint32(zl<<(uint(ez)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(Vp)
	zm = zj - zl*zk
	zn = 10000
	zo = base.I32_div_u_s(zm, zn)
	Vq = int32(*(*uint16)(unsafe.Add(a, uint32(zo<<(uint(ez)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+3)) = uint16(Vq)
	zp = zm - zo*zn
	zq = 65535
	zr = 100
	zs = base.I32_div_u_s(zp&zq, zr)
	Vr = int32(*(*uint16)(unsafe.Add(a, uint32(zs<<(uint(ez)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+5)) = uint16(Vr)
	Vs = int32(*(*uint16)(unsafe.Add(a, uint32((zp-zs*zr)&zq<<(uint(ez)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+7)) = uint16(Vs)
	a6 = g + 9
	goto q
dV:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	VE = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(VE) < uint32(aN+ci) {
		goto n4
	}
	zO = ci
n5:
	if aN != 0 {
		goto n6
	}
n7:
	VI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = VI + aN
	goto ae
n4:
	m.StepsLeft = b - 1
	VF = Fn1105(m, zN, aN)
	a = m.M
	b = m.StepsLeft
	if VF != 0 {
		VG = *(*int32)(unsafe.Add(a, uint32(w)+16))
		zO = VG
		goto n5
	}
	iS = 0
	goto aH
n6:
	VH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	base.MemoryCopy(m, VH+zO, N, aN)
	goto n7
dT:
	m.StepsLeft = b - 1
	VK = Fn1106(m, zN, aN)
	a = m.M
	b = m.StepsLeft
	if VK != 0 {
		VL = *(*int32)(unsafe.Add(a, uint32(w)+16))
		zP = VL
		goto dU
	}
	iS = 0
	goto aH
dW:
	eB = N
	goto dX
dY:
	zR = zQ
	goto dZ
d0:
	if N == eA {
		goto ae
	}
	iQ = zS
	iR = eB
n8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(VM)
	zT = iR + 1
	if uint32(zT) < uint32(aN+eB) {
		iQ = iQ + 2
		iR = zT
		goto n8
	}
	goto ae
Q:
	eP = 0
	goto Z
cP:
	m.StepsLeft = b - 1
	VP = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if VP == 0 {
		goto Q
	}
	goto cQ
cR:
	if 10000000000 <= uint64(cK) {
		goto n9
	}
	cj = c
	j3 = cK
oa:
	Fb = 100000000
	Fc = base.I64_div_u_s(j3, Fb)
	df = 1
	Wn = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fc)<<(uint(df)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cj))) = uint16(Wn)
	AD = base.I32_wrap_i64(j3 - Fc*Fb)
	AE = 1000000
	AF = base.I32_div_u_s(AD, AE)
	Wo = int32(*(*uint16)(unsafe.Add(a, uint32(AF<<(uint(df)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cj)+2)) = uint16(Wo)
	AG = AD - AF*AE
	AH = 10000
	AI = base.I32_div_u_s(AG, AH)
	Wp = int32(*(*uint16)(unsafe.Add(a, uint32(AI<<(uint(df)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cj)+4)) = uint16(Wp)
	AJ = AG - AI*AH
	AK = 65535
	AL = 100
	AM = base.I32_div_u_s(AJ&AK, AL)
	Wq = int32(*(*uint16)(unsafe.Add(a, uint32(AM<<(uint(df)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cj)+6)) = uint16(Wq)
	Wr = int32(*(*uint16)(unsafe.Add(a, uint32((AJ-AM*AL)&AK<<(uint(df)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(cj)+8)) = uint16(Wr)
	i5 = cj + 10
	goto cV
n9:
	E9 = 10000000000
	Fa = base.I64_div_u_s(cK, E9)
	Z = base.I32_wrap_i64(Fa)
	if uint32(Z) <= 999999 {
		goto ob
	}
	if uint32(Z) <= 99999999 {
		goto oc
	}
	iY = base.I32_div_u_s(Z, int32(100000000))
	if uint32(Z) <= 999999999 {
		goto od
	}
	de = 1
	Wi = int32(*(*uint16)(unsafe.Add(a, uint32(iY<<(uint(de)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Wi)
	At = Z - iY*100000000
	Au = 1000000
	Av = base.I32_div_u_s(At, Au)
	Wj = int32(*(*uint16)(unsafe.Add(a, uint32(Av<<(uint(de)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Wj)
	Aw = At - Av*Au
	Ax = 10000
	Ay = base.I32_div_u_s(Aw, Ax)
	Wk = int32(*(*uint16)(unsafe.Add(a, uint32(Ay<<(uint(de)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Wk)
	Az = Aw - Ay*Ax
	AA = 65535
	AB = 100
	AC = base.I32_div_u_s(Az&AA, AB)
	Wl = int32(*(*uint16)(unsafe.Add(a, uint32(AC<<(uint(de)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(Wl)
	Wm = int32(*(*uint16)(unsafe.Add(a, uint32((Az-AC*AB)&AA<<(uint(de)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(Wm)
	a7 = c + 10
r:
	cj = a7
	j3 = cK - Fa*E9
	goto oa
ob:
	if uint32(Z) <= 9999 {
		goto oe
	}
	iU = base.I32_div_u_s(Z, int32(10000))
	if uint32(Z) <= 99999 {
		goto of
	}
	iV = 1
	V2 = int32(*(*uint16)(unsafe.Add(a, uint32(iU<<(uint(iV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(V2)
	z1 = Z - iU*10000
	z2 = 65535
	z3 = 100
	z4 = base.I32_div_u_s(z1&z2, z3)
	V3 = int32(*(*uint16)(unsafe.Add(a, uint32(z4<<(uint(iV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(V3)
	V4 = int32(*(*uint16)(unsafe.Add(a, uint32((z1-z4*z3)&z2<<(uint(iV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(V4)
	a7 = c + 6
	goto r
oe:
	if uint32(Z) <= 99 {
		goto og
	}
	zV = Z & 65535
	iT = base.I32_div_u_s(zV, int32(100))
	if uint32(Z) <= 999 {
		goto oh
	}
	zW = 1
	VX = int32(*(*uint16)(unsafe.Add(a, uint32(iT<<(uint(zW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(VX)
	VY = int32(*(*uint16)(unsafe.Add(a, uint32((Z-iT*100)&65535<<(uint(zW)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(VY)
	a7 = c + 4
	goto r
og:
	if !(uint32(Z) <= 9) {
		VT = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(VT)
		a7 = c + 2
		goto r
	}
	VS = Z | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(VS)
	a7 = c + 1
	goto r
oh:
	VU = iT | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(VU)
	VV = base.I32_rem_u_s(zV, int32(100))
	VW = int32(*(*uint16)(unsafe.Add(a, uint32(VV<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(VW)
	a7 = c + 3
	goto r
of:
	VZ = iU | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(VZ)
	zX = base.I32_rem_u_s(Z, int32(10000))
	zY = 100
	zZ = base.I32_div_u_s(zX, zY)
	z0 = 1
	V0 = int32(*(*uint16)(unsafe.Add(a, uint32(zZ<<(uint(z0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(V0)
	V1 = int32(*(*uint16)(unsafe.Add(a, uint32((zX-zZ*zY)&65535<<(uint(z0)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(V1)
	a7 = c + 5
	goto r
oc:
	iW = base.I32_div_u_s(Z, int32(1000000))
	if !(uint32(Z) <= 9999999) {
		eD = 1
		V9 = int32(*(*uint16)(unsafe.Add(a, uint32(iW<<(uint(eD)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(V9)
		Ac = Z - iW*1000000
		Ad = 10000
		Ae = base.I32_div_u_s(Ac, Ad)
		Wa = int32(*(*uint16)(unsafe.Add(a, uint32(Ae<<(uint(eD)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Wa)
		Af = Ac - Ae*Ad
		Ag = 65535
		Ah = 100
		Ai = base.I32_div_u_s(Af&Ag, Ah)
		Wb = int32(*(*uint16)(unsafe.Add(a, uint32(Ai<<(uint(eD)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Wb)
		Wc = int32(*(*uint16)(unsafe.Add(a, uint32((Af-Ai*Ah)&Ag<<(uint(eD)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(Wc)
		a7 = c + 8
		goto r
	}
	V5 = iW + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V5)
	z5 = base.I32_rem_u_s(Z, int32(1000000))
	z6 = 10000
	z7 = base.I32_div_u_s(z5, z6)
	iX = 1
	V6 = int32(*(*uint16)(unsafe.Add(a, uint32(z7<<(uint(iX)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(V6)
	z8 = z5 - z7*z6
	z9 = 65535
	Aa = 100
	Ab = base.I32_div_u_s(z8&z9, Aa)
	V7 = int32(*(*uint16)(unsafe.Add(a, uint32(Ab<<(uint(iX)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(V7)
	V8 = int32(*(*uint16)(unsafe.Add(a, uint32((z8-Ab*Aa)&z9<<(uint(iX)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(V8)
	a7 = c + 7
	goto r
od:
	Wd = iY | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Wd)
	Aj = base.I32_rem_u_s(Z, int32(100000000))
	Ak = 1000000
	Al = base.I32_div_u_s(Aj, Ak)
	eE = 1
	We = int32(*(*uint16)(unsafe.Add(a, uint32(Al<<(uint(eE)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(We)
	Am = Aj - Al*Ak
	An = 10000
	Ao = base.I32_div_u_s(Am, An)
	Wf = int32(*(*uint16)(unsafe.Add(a, uint32(Ao<<(uint(eE)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(Wf)
	Ap = Am - Ao*An
	Aq = 65535
	Ar = 100
	As = base.I32_div_u_s(Ap&Aq, Ar)
	Wg = int32(*(*uint16)(unsafe.Add(a, uint32(As<<(uint(eE)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(Wg)
	Wh = int32(*(*uint16)(unsafe.Add(a, uint32((Ap-As*Ar)&Aq<<(uint(eE)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(Wh)
	a7 = c + 9
	goto r
cS:
	if uint32(aa) <= 9999 {
		goto oi
	}
	i0 = base.I32_div_u_s(aa, int32(10000))
	if uint32(aa) <= 99999 {
		goto oj
	}
	i1 = 1
	WC = int32(*(*uint16)(unsafe.Add(a, uint32(i0<<(uint(i1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(WC)
	AT = aa - i0*10000
	AU = 65535
	AV = 100
	AW = base.I32_div_u_s(AT&AU, AV)
	WD = int32(*(*uint16)(unsafe.Add(a, uint32(AW<<(uint(i1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(WD)
	WE = int32(*(*uint16)(unsafe.Add(a, uint32((AT-AW*AV)&AU<<(uint(i1)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(WE)
	a8 = c + 6
	goto c
oi:
	if uint32(aa) <= 99 {
		goto ok
	}
	AN = aa & 65535
	iZ = base.I32_div_u_s(AN, int32(100))
	if uint32(aa) <= 999 {
		goto ol
	}
	AO = 1
	Wx = int32(*(*uint16)(unsafe.Add(a, uint32(iZ<<(uint(AO)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Wx)
	Wy = int32(*(*uint16)(unsafe.Add(a, uint32((aa-iZ*100)&65535<<(uint(AO)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Wy)
	a8 = c + 4
	goto c
ok:
	if !(uint32(aa) <= 9) {
		Wt = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Wt)
		a8 = c + 2
		goto c
	}
	Ws = aa | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Ws)
	a8 = c + 1
	goto c
ol:
	Wu = iZ | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Wu)
	Wv = base.I32_rem_u_s(AN, int32(100))
	Ww = int32(*(*uint16)(unsafe.Add(a, uint32(Wv<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(Ww)
	a8 = c + 3
	goto c
oj:
	Wz = i0 | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Wz)
	AP = base.I32_rem_u_s(aa, int32(10000))
	AQ = 100
	AR = base.I32_div_u_s(AP, AQ)
	AS = 1
	WA = int32(*(*uint16)(unsafe.Add(a, uint32(AR<<(uint(AS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(WA)
	WB = int32(*(*uint16)(unsafe.Add(a, uint32((AP-AR*AQ)&65535<<(uint(AS)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(WB)
	a8 = c + 5
	goto c
cT:
	i2 = base.I32_div_u_s(aa, int32(1000000))
	if !(uint32(aa) <= 9999999) {
		eF = 1
		WJ = int32(*(*uint16)(unsafe.Add(a, uint32(i2<<(uint(eF)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(WJ)
		A4 = aa - i2*1000000
		A5 = 10000
		A6 = base.I32_div_u_s(A4, A5)
		WK = int32(*(*uint16)(unsafe.Add(a, uint32(A6<<(uint(eF)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(WK)
		A7 = A4 - A6*A5
		A8 = 65535
		A9 = 100
		Ba = base.I32_div_u_s(A7&A8, A9)
		WL = int32(*(*uint16)(unsafe.Add(a, uint32(Ba<<(uint(eF)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(WL)
		WM = int32(*(*uint16)(unsafe.Add(a, uint32((A7-Ba*A9)&A8<<(uint(eF)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(WM)
		a8 = c + 8
		goto c
	}
	WF = i2 + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(WF)
	AX = base.I32_rem_u_s(aa, int32(1000000))
	AY = 10000
	AZ = base.I32_div_u_s(AX, AY)
	i3 = 1
	WG = int32(*(*uint16)(unsafe.Add(a, uint32(AZ<<(uint(i3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(WG)
	A0 = AX - AZ*AY
	A1 = 65535
	A2 = 100
	A3 = base.I32_div_u_s(A0&A1, A2)
	WH = int32(*(*uint16)(unsafe.Add(a, uint32(A3<<(uint(i3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(WH)
	WI = int32(*(*uint16)(unsafe.Add(a, uint32((A0-A3*A2)&A1<<(uint(i3)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(WI)
	a8 = c + 7
	goto c
cU:
	WN = i4 | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(WN)
	Bb = base.I32_rem_u_s(aa, int32(100000000))
	Bc = 1000000
	Bd = base.I32_div_u_s(Bb, Bc)
	eG = 1
	WO = int32(*(*uint16)(unsafe.Add(a, uint32(Bd<<(uint(eG)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(WO)
	Be = Bb - Bd*Bc
	Bf = 10000
	Bg = base.I32_div_u_s(Be, Bf)
	WP = int32(*(*uint16)(unsafe.Add(a, uint32(Bg<<(uint(eG)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(WP)
	Bh = Be - Bg*Bf
	Bi = 65535
	Bj = 100
	Bk = base.I32_div_u_s(Bh&Bi, Bj)
	WQ = int32(*(*uint16)(unsafe.Add(a, uint32(Bk<<(uint(eG)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(WQ)
	WR = int32(*(*uint16)(unsafe.Add(a, uint32((Bh-Bk*Bj)&Bi<<(uint(eG)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(WR)
	a8 = c + 9
	goto c
cZ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	WY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(WY) < uint32(aO+ck) {
		goto om
	}
	Bw = ck
on:
	if aO != 0 {
		goto oo
	}
op:
	W2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = W2 + aO
	goto aa
om:
	m.StepsLeft = b - 1
	WZ = Fn1105(m, Bv, aO)
	a = m.M
	b = m.StepsLeft
	if WZ != 0 {
		W0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
		Bw = W0
		goto on
	}
	i9 = 0
	goto aC
oo:
	W1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryCopy(m, W1+Bw, c, aO)
	goto op
cX:
	m.StepsLeft = b - 1
	W4 = Fn1106(m, Bv, aO)
	a = m.M
	b = m.StepsLeft
	if W4 != 0 {
		W5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
		Bx = W5
		goto cY
	}
	i9 = 0
	goto aC
c0:
	eH = c
	goto c1
c2:
	Bz = By
	goto c3
c4:
	if c == i5 {
		goto aa
	}
	i7 = BA
	i8 = eH
oq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	*(*uint16)(unsafe.Add(a, uint32(i7))) = uint16(W6)
	BB = i8 + 1
	if uint32(BB) < uint32(aO+eH) {
		i7 = i7 + 2
		i8 = BB
		goto oq
	}
	goto aa
c6:
	m.StepsLeft = b - 1
	W8 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if W8 == 0 {
		goto Q
	}
	goto c7
c8:
	jb = d + 8
	Xa = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if Xa != 1 {
		goto bi
	}
	BE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if BE&1024 != 0 {
		goto or
	}
	m.StepsLeft = b - 1
	Xh = Fn5134(m, x)
	a = m.M
	b = m.StepsLeft
	if Xh != 0 {
		goto bi
	}
	bH = 0
M:
	if bH == 0 {
		goto Q
	}
	goto c9
bi:
	Xi = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	BI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if BI&64 != 0 {
		goto os
	}
	eI = Xi
ot:
	cl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if BI&1024 != 0 {
		goto ou
	}
	Xn = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(Xn) < uint32(aP+cl) {
		goto ov
	}
	BO = cl
ow:
	BP = aP << 1
	if BP != 0 {
		goto ox
	}
oy:
	Xr = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Xr + aP
oz:
	bH = 1
	goto M
or:
	Xb = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Xc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	BF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if uint32(Xc) < uint32(BF+dh) {
		goto oA
	}
	BG = BF
oB:
	if dh != 0 {
		goto oC
	}
oD:
	Xg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Xg + dh
	bH = 1
	goto M
oA:
	m.StepsLeft = b - 1
	Xd = Fn1105(m, jb, dh)
	a = m.M
	b = m.StepsLeft
	if Xd != 0 {
		Xe = *(*int32)(unsafe.Add(a, uint32(x)+16))
		BG = Xe
		goto oB
	}
	bH = 0
	goto M
oC:
	Xf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if BE&64 != 0 {
		goto oE
	}
	BH = Xb
oF:
	base.MemoryCopy(m, Xf+BG, BH, dh)
	goto oD
oE:
	BH = bl + 8
	goto oF
os:
	eI = bl + 8
	goto ot
oG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ou:
	Xj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(Xj-cl) < uint32(aP) {
		goto oH
	}
	BJ = cl
oI:
	jc = BJ + aP
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = jc
	if uint32(jc) < uint32(cl) {
		goto oG
	}
	if eI != 0 {
		goto oJ
	}
	eJ = 1
oK:
	BK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if BK != 0 {
		goto oL
	}
	BL = 2
oM:
	BM = cl<<1 + BL
	if uint32(aP) <= 15 {
		goto oN
	}
	m.StepsLeft = b - 1
	Fn315(m, eJ, aP, BM, jc-cl)
	a = m.M
	b = m.StepsLeft
	bH = 1
	goto M
oH:
	m.StepsLeft = b - 1
	Xk = Fn1106(m, jb, aP)
	a = m.M
	b = m.StepsLeft
	if Xk != 0 {
		Xl = *(*int32)(unsafe.Add(a, uint32(x)+16))
		BJ = Xl
		goto oI
	}
	bH = 0
	goto M
oJ:
	eJ = eI
	goto oK
oL:
	BL = BK
	goto oM
oN:
	if aP == 0 {
		goto oO
	}
	jd = BM
	je = eJ
oP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	*(*uint16)(unsafe.Add(a, uint32(jd))) = uint16(Xm)
	BN = je + 1
	if uint32(BN) < uint32(eJ+aP) {
		jd = jd + 2
		je = BN
		goto oP
	}
	goto oz
oO:
	bH = 1
	goto M
ov:
	m.StepsLeft = b - 1
	Xo = Fn1106(m, jb, aP)
	a = m.M
	b = m.StepsLeft
	if Xo != 0 {
		Xp = *(*int32)(unsafe.Add(a, uint32(x)+16))
		BO = Xp
		goto ow
	}
	bH = 0
	goto M
ox:
	Xq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryCopy(m, Xq+BO<<1, eI, BP)
	goto oy
da:
	ab = base.I32_wrap_i64(cL)
	if uint32(ab) <= 999999 {
		goto oQ
	}
	if uint32(ab) <= 99999999 {
		goto oR
	}
	jk = base.I32_div_u_s(ab, int32(100000000))
	if uint32(ab) <= 999999999 {
		goto oS
	}
	di = 1
	XU = int32(*(*uint16)(unsafe.Add(a, uint32(jk<<(uint(di)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(XU)
	Co = ab - jk*100000000
	Cp = 1000000
	Cq = base.I32_div_u_s(Co, Cp)
	XV = int32(*(*uint16)(unsafe.Add(a, uint32(Cq<<(uint(di)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(XV)
	Cr = Co - Cq*Cp
	Cs = 10000
	Ct = base.I32_div_u_s(Cr, Cs)
	XW = int32(*(*uint16)(unsafe.Add(a, uint32(Ct<<(uint(di)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(XW)
	Cu = Cr - Ct*Cs
	Cv = 65535
	Cw = 100
	Cx = base.I32_div_u_s(Cu&Cv, Cw)
	XX = int32(*(*uint16)(unsafe.Add(a, uint32(Cx<<(uint(di)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(XX)
	XY = int32(*(*uint16)(unsafe.Add(a, uint32((Cu-Cx*Cw)&Cv<<(uint(di)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(XY)
	a9 = c + 10
s:
	jr = a9
	goto dd
oQ:
	if uint32(ab) <= 9999 {
		goto oT
	}
	jg = base.I32_div_u_s(ab, int32(10000))
	if uint32(ab) <= 99999 {
		goto oU
	}
	jh = 1
	XE = int32(*(*uint16)(unsafe.Add(a, uint32(jg<<(uint(jh)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(XE)
	BW = ab - jg*10000
	BX = 65535
	BY = 100
	BZ = base.I32_div_u_s(BW&BX, BY)
	XF = int32(*(*uint16)(unsafe.Add(a, uint32(BZ<<(uint(jh)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(XF)
	XG = int32(*(*uint16)(unsafe.Add(a, uint32((BW-BZ*BY)&BX<<(uint(jh)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(XG)
	a9 = c + 6
	goto s
oT:
	if uint32(ab) <= 99 {
		goto oV
	}
	BQ = ab & 65535
	jf = base.I32_div_u_s(BQ, int32(100))
	if uint32(ab) <= 999 {
		goto oW
	}
	BR = 1
	Xz = int32(*(*uint16)(unsafe.Add(a, uint32(jf<<(uint(BR)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Xz)
	XA = int32(*(*uint16)(unsafe.Add(a, uint32((ab-jf*100)&65535<<(uint(BR)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(XA)
	a9 = c + 4
	goto s
oV:
	if !(uint32(ab) <= 9) {
		Xv = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Xv)
		a9 = c + 2
		goto s
	}
	Xu = ab | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Xu)
	a9 = c + 1
	goto s
oW:
	Xw = jf | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Xw)
	Xx = base.I32_rem_u_s(BQ, int32(100))
	Xy = int32(*(*uint16)(unsafe.Add(a, uint32(Xx<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(Xy)
	a9 = c + 3
	goto s
oU:
	XB = jg | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(XB)
	BS = base.I32_rem_u_s(ab, int32(10000))
	BT = 100
	BU = base.I32_div_u_s(BS, BT)
	BV = 1
	XC = int32(*(*uint16)(unsafe.Add(a, uint32(BU<<(uint(BV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(XC)
	XD = int32(*(*uint16)(unsafe.Add(a, uint32((BS-BU*BT)&65535<<(uint(BV)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(XD)
	a9 = c + 5
	goto s
oR:
	ji = base.I32_div_u_s(ab, int32(1000000))
	if !(uint32(ab) <= 9999999) {
		eK = 1
		XL = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<(uint(eK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(XL)
		B7 = ab - ji*1000000
		B8 = 10000
		B9 = base.I32_div_u_s(B7, B8)
		XM = int32(*(*uint16)(unsafe.Add(a, uint32(B9<<(uint(eK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(XM)
		Ca = B7 - B9*B8
		Cb = 65535
		Cc = 100
		Cd = base.I32_div_u_s(Ca&Cb, Cc)
		XN = int32(*(*uint16)(unsafe.Add(a, uint32(Cd<<(uint(eK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(XN)
		XO = int32(*(*uint16)(unsafe.Add(a, uint32((Ca-Cd*Cc)&Cb<<(uint(eK)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(XO)
		a9 = c + 8
		goto s
	}
	XH = ji + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(XH)
	B0 = base.I32_rem_u_s(ab, int32(1000000))
	B1 = 10000
	B2 = base.I32_div_u_s(B0, B1)
	jj = 1
	XI = int32(*(*uint16)(unsafe.Add(a, uint32(B2<<(uint(jj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(XI)
	B3 = B0 - B2*B1
	B4 = 65535
	B5 = 100
	B6 = base.I32_div_u_s(B3&B4, B5)
	XJ = int32(*(*uint16)(unsafe.Add(a, uint32(B6<<(uint(jj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(XJ)
	XK = int32(*(*uint16)(unsafe.Add(a, uint32((B3-B6*B5)&B4<<(uint(jj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(XK)
	a9 = c + 7
	goto s
oS:
	XP = jk | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(XP)
	Ce = base.I32_rem_u_s(ab, int32(100000000))
	Cf = 1000000
	Cg = base.I32_div_u_s(Ce, Cf)
	eL = 1
	XQ = int32(*(*uint16)(unsafe.Add(a, uint32(Cg<<(uint(eL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(XQ)
	Ch = Ce - Cg*Cf
	Ci = 10000
	Cj = base.I32_div_u_s(Ch, Ci)
	XR = int32(*(*uint16)(unsafe.Add(a, uint32(Cj<<(uint(eL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(XR)
	Ck = Ch - Cj*Ci
	Cl = 65535
	Cm = 100
	Cn = base.I32_div_u_s(Ck&Cl, Cm)
	XS = int32(*(*uint16)(unsafe.Add(a, uint32(Cn<<(uint(eL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(XS)
	XT = int32(*(*uint16)(unsafe.Add(a, uint32((Ck-Cn*Cm)&Cl<<(uint(eL)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(XT)
	a9 = c + 9
	goto s
db:
	Fe = 10000000000
	Ff = base.I64_div_u_s(cL, Fe)
	ac = base.I32_wrap_i64(Ff)
	if uint32(ac) <= 999999 {
		goto oX
	}
	if uint32(ac) <= 99999999 {
		goto oY
	}
	jq = base.I32_div_u_s(ac, int32(100000000))
	if uint32(ac) <= 999999999 {
		goto oZ
	}
	dj = 1
	Yp = int32(*(*uint16)(unsafe.Add(a, uint32(jq<<(uint(dj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Yp)
	C6 = ac - jq*100000000
	C7 = 1000000
	C8 = base.I32_div_u_s(C6, C7)
	Yq = int32(*(*uint16)(unsafe.Add(a, uint32(C8<<(uint(dj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Yq)
	C9 = C6 - C8*C7
	Da = 10000
	Db = base.I32_div_u_s(C9, Da)
	Yr = int32(*(*uint16)(unsafe.Add(a, uint32(Db<<(uint(dj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Yr)
	Dc = C9 - Db*Da
	Dd = 65535
	De = 100
	Df = base.I32_div_u_s(Dc&Dd, De)
	Ys = int32(*(*uint16)(unsafe.Add(a, uint32(Df<<(uint(dj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(Ys)
	Yt = int32(*(*uint16)(unsafe.Add(a, uint32((Dc-Df*De)&Dd<<(uint(dj)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(Yt)
	ba = c + 10
t:
	cm = ba
	j4 = cL - Ff*Fe
	goto dc
oX:
	if uint32(ac) <= 9999 {
		goto o0
	}
	jm = base.I32_div_u_s(ac, int32(10000))
	if uint32(ac) <= 99999 {
		goto o1
	}
	jn = 1
	X9 = int32(*(*uint16)(unsafe.Add(a, uint32(jm<<(uint(jn)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X9)
	CE = ac - jm*10000
	CF = 65535
	CG = 100
	CH = base.I32_div_u_s(CE&CF, CG)
	Ya = int32(*(*uint16)(unsafe.Add(a, uint32(CH<<(uint(jn)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Ya)
	Yb = int32(*(*uint16)(unsafe.Add(a, uint32((CE-CH*CG)&CF<<(uint(jn)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Yb)
	ba = c + 6
	goto t
o0:
	if uint32(ac) <= 99 {
		goto o2
	}
	Cy = ac & 65535
	jl = base.I32_div_u_s(Cy, int32(100))
	if uint32(ac) <= 999 {
		goto o3
	}
	Cz = 1
	X4 = int32(*(*uint16)(unsafe.Add(a, uint32(jl<<(uint(Cz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X4)
	X5 = int32(*(*uint16)(unsafe.Add(a, uint32((ac-jl*100)&65535<<(uint(Cz)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(X5)
	ba = c + 4
	goto t
o2:
	if !(uint32(ac) <= 9) {
		X0 = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X0)
		ba = c + 2
		goto t
	}
	XZ = ac | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(XZ)
	ba = c + 1
	goto t
o3:
	X1 = jl | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X1)
	X2 = base.I32_rem_u_s(Cy, int32(100))
	X3 = int32(*(*uint16)(unsafe.Add(a, uint32(X2<<1)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(X3)
	ba = c + 3
	goto t
o1:
	X6 = jm | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X6)
	CA = base.I32_rem_u_s(ac, int32(10000))
	CB = 100
	CC = base.I32_div_u_s(CA, CB)
	CD = 1
	X7 = int32(*(*uint16)(unsafe.Add(a, uint32(CC<<(uint(CD)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(X7)
	X8 = int32(*(*uint16)(unsafe.Add(a, uint32((CA-CC*CB)&65535<<(uint(CD)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(X8)
	ba = c + 5
	goto t
oY:
	jo = base.I32_div_u_s(ac, int32(1000000))
	if !(uint32(ac) <= 9999999) {
		eM = 1
		Yg = int32(*(*uint16)(unsafe.Add(a, uint32(jo<<(uint(eM)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Yg)
		CP = ac - jo*1000000
		CQ = 10000
		CR = base.I32_div_u_s(CP, CQ)
		Yh = int32(*(*uint16)(unsafe.Add(a, uint32(CR<<(uint(eM)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Yh)
		CS = CP - CR*CQ
		CT = 65535
		CU = 100
		CV = base.I32_div_u_s(CS&CT, CU)
		Yi = int32(*(*uint16)(unsafe.Add(a, uint32(CV<<(uint(eM)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Yi)
		Yj = int32(*(*uint16)(unsafe.Add(a, uint32((CS-CV*CU)&CT<<(uint(eM)%32))+uint32(_consts[13]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(Yj)
		ba = c + 8
		goto t
	}
	Yc = jo + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Yc)
	CI = base.I32_rem_u_s(ac, int32(1000000))
	CJ = 10000
	CK = base.I32_div_u_s(CI, CJ)
	jp = 1
	Yd = int32(*(*uint16)(unsafe.Add(a, uint32(CK<<(uint(jp)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(Yd)
	CL = CI - CK*CJ
	CM = 65535
	CN = 100
	CO = base.I32_div_u_s(CL&CM, CN)
	Ye = int32(*(*uint16)(unsafe.Add(a, uint32(CO<<(uint(jp)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(Ye)
	Yf = int32(*(*uint16)(unsafe.Add(a, uint32((CL-CO*CN)&CM<<(uint(jp)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(Yf)
	ba = c + 7
	goto t
oZ:
	Yk = jq | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Yk)
	CW = base.I32_rem_u_s(ac, int32(100000000))
	CX = 1000000
	CY = base.I32_div_u_s(CW, CX)
	eN = 1
	Yl = int32(*(*uint16)(unsafe.Add(a, uint32(CY<<(uint(eN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(Yl)
	CZ = CW - CY*CX
	C0 = 10000
	C1 = base.I32_div_u_s(CZ, C0)
	Ym = int32(*(*uint16)(unsafe.Add(a, uint32(C1<<(uint(eN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(Ym)
	C2 = CZ - C1*C0
	C3 = 65535
	C4 = 100
	C5 = base.I32_div_u_s(C2&C3, C4)
	Yn = int32(*(*uint16)(unsafe.Add(a, uint32(C5<<(uint(eN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(Yn)
	Yo = int32(*(*uint16)(unsafe.Add(a, uint32((C2-C5*C4)&C3<<(uint(eN)%32))+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(Yo)
	ba = c + 9
	goto t
dh:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
de:
	YA = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(YA) < uint32(aQ+cn) {
		goto o4
	}
	Dr = cn
o5:
	if aQ != 0 {
		goto o6
	}
o7:
	YE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = YE + aQ
	goto ab
o4:
	m.StepsLeft = b - 1
	YB = Fn1105(m, Dq, aQ)
	a = m.M
	b = m.StepsLeft
	if YB != 0 {
		YC = *(*int32)(unsafe.Add(a, uint32(x)+16))
		Dr = YC
		goto o5
	}
	jv = 0
	goto aD
o6:
	YD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryCopy(m, YD+Dr, c, aQ)
	goto o7
df:
	m.StepsLeft = b - 1
	YG = Fn1106(m, Dq, aQ)
	a = m.M
	b = m.StepsLeft
	if YG != 0 {
		YH = *(*int32)(unsafe.Add(a, uint32(x)+16))
		Ds = YH
		goto dg
	}
	jv = 0
	goto aD
di:
	eO = c
	goto dj
dk:
	Du = Dt
	goto dl
dm:
	if c == jr {
		goto ab
	}
	jt = Dv
	ju = eO
o8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YI = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	*(*uint16)(unsafe.Add(a, uint32(jt))) = uint16(YI)
	Dw = ju + 1
	if uint32(Dw) < uint32(aQ+eO) {
		jt = jt + 2
		ju = Dw
		goto o8
	}
	goto ab
cO:
	bJ = 1
	goto x
aB:
	YM = *(*int32)(unsafe.Add(a, uint32(J)))
	YN = *(*int32)(unsafe.Add(a, uint32(YM+40)))
	Dy = int32(*(*uint16)(unsafe.Add(a, uint32(YN))))
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = e3
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = e3
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = e3
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = e3
	Dz = 16
	DA = Dy << (uint(Dz) % 32) & -2147483648
	O = ah + Dz
	cI = Dy & 32767
	if cI != 0 {
		goto o9
	}
	DF = DA
pa:
	cA = base.F64_reinterpret_i64(base.I64_extend_i32_u(DF) << 32)
	DG = ah + 12
	jw = 0
	YO = m.G0
	co = YO - 16
	m.G0 = co
	if base.B2i32(base.F64_ge(cA, float64(-2.147483648e+09)) == jw)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(cA)&9223372036854775807))|(base.B2i32(base.F64_le(cA, float64(2.147483647e+09)) == jw)|base.F64_ne(cA, base.F64_trunc(cA))) == jw {
		goto pb
	}
	YT = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if YT&1 != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	YU = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if YU == 0 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = 6
	*(*int64)(unsafe.Add(a, _consts[16])) = 94489280506
	YV = 101
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(YV)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[19])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[20])) = 9
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bj:
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = O
	m.StepsLeft = b - 1
	Fn10886(m, cA, co+4)
	a = m.M
	b = m.StepsLeft
	DL = *(*int32)(unsafe.Add(a, uint32(co)+12))
	YW = *(*int32)(unsafe.Add(a, uint32(co)+4))
	YX = 0
	*(*uint8)(unsafe.Add(a, uint32(DL+YW))) = uint8(YX)
	DM = DL
pc:
	if DG != 0 {
		goto pd
	}
pe:
	m.G0 = co + 16
	YY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	DN = O + YY
	aR = DN - O
	DO = d + 8
	cp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	YZ = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if YZ == 1 {
		goto pf
	}
	Y5 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(Y5-cp) < uint32(aR) {
		goto pg
	}
	DQ = cp
ph:
	jA = DQ + aR
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = jA
	if uint32(jA) < uint32(cp) {
		goto pi
	}
	if O != 0 {
		goto pj
	}
	eR = 1
pk:
	DR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if DR != 0 {
		goto pl
	}
	DS = 2
pm:
	DT = cp<<1 + DS
	if uint32(aR) <= 15 {
		goto pn
	}
	m.StepsLeft = b - 1
	Fn315(m, eR, aR, DT, jA-cp)
	a = m.M
	b = m.StepsLeft
aw:
	jD = 1
bk:
	if jD == 0 {
		bJ = P
		goto x
	}
	if h == 1 {
		goto po
	}
	jE = 2
	DV = h - 1
pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if Y9 != 0 {
		goto pq
	}
pr:
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	Zb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if Zb != 0 {
		goto ps
	}
pt:
	Zu = *(*int32)(unsafe.Add(a, uint32(J)))
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu+40)))
	D8 = int32(*(*uint16)(unsafe.Add(a, uint32(Zv+jE))))
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(O))) = e4
	D9 = D8 << 16 & -2147483648
	cJ = D8 & 32767
	if cJ != 0 {
		goto pu
	}
	Ee = D9
pv:
	cB = base.F64_reinterpret_i64(base.I64_extend_i32_u(Ee) << 32)
	Ef = ah + 12
	jJ = 0
	Zw = m.G0
	cr = Zw - 16
	m.G0 = cr
	if base.B2i32(base.F64_ge(cB, float64(-2.147483648e+09)) == jJ)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(cB)&9223372036854775807))|(base.B2i32(base.F64_le(cB, float64(2.147483647e+09)) == jJ)|base.F64_ne(cB, base.F64_trunc(cB))) == jJ {
		goto pw
	}
	ZB = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ZB&1 != 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	ZC = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ZC == 0 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, _consts[15])) = 6
	*(*int64)(unsafe.Add(a, _consts[16])) = 94489280506
	ZD = 101
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(ZD)
	*(*int32)(unsafe.Add(a, _consts[18])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[19])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[20])) = 9
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bl:
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = O
	m.StepsLeft = b - 1
	Fn10886(m, cB, cr+4)
	a = m.M
	b = m.StepsLeft
	Ek = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	ZE = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ZF = 0
	*(*uint8)(unsafe.Add(a, uint32(Ek+ZE))) = uint8(ZF)
	El = Ek
px:
	if Ef != 0 {
		goto py
	}
pz:
	m.G0 = cr + 16
	ZG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	Em = O + ZG
	aT = Em - O
	En = d + 8
	cs = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ZH = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if ZH == 1 {
		goto pA
	}
	ZN = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(ZN-cs) < uint32(aT) {
		goto pB
	}
	Ep = cs
pC:
	jN = Ep + aT
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = jN
	if uint32(jN) < uint32(cs) {
		goto pD
	}
	if O != 0 {
		goto pE
	}
	eV = 1
pF:
	Eq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if Eq != 0 {
		goto pG
	}
	Er = 2
pH:
	Es = cs<<1 + Er
	if uint32(aT) <= 15 {
		goto pI
	}
	m.StepsLeft = b - 1
	Fn315(m, eV, aT, Es, jN-cs)
	a = m.M
	b = m.StepsLeft
ax:
	jQ = 1
bm:
	if jQ == 0 {
		bJ = P
		goto x
	}
	Eu = DV - 1
	if Eu != 0 {
		jE = jE + 2
		DV = Eu
		goto pp
	}
	bJ = 1
	goto x
o9:
	DB = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(cI)))%32)) | int64(DA))
	if uint32(cI) <= 1023 {
		goto pJ
	}
	DD = DB
	DE = cI
pK:
	DF = DD + DE<<10
	goto pa
pJ:
	DC = base.I32_clz(cI) - 21
	DD = DB - DC<<20
	DE = cI << (uint(DC) % 32)
	goto pK
pb:
	DH = ah + 47
	jx = base.I32_trunc_sat_f64_s(cA)
	if 0 <= jx {
		goto pL
	}
	YP = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(YP)
	eQ = 0 - jx
	jy = ah + 17
pM:
	DI = DH - jy
	if DI <= 9 {
		goto pN
	}
pO:
	m.StepsLeft = b - 1
	YR = Fn622(m, jy, eQ)
	a = m.M
	b = m.StepsLeft
	jz = YR
pP:
	YS = 0
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(YS)
	DM = jz - O
	goto pc
pL:
	eQ = jx
	jy = O
	goto pM
pN:
	DJ = 1
	DK = int32(uint32((32-base.I32_clz(eQ|DJ))*1233) >> 12)
	YQ = *(*int32)(unsafe.Add(a, uint32(DK<<2)+uint32(_consts[14])))
	if DI < DK-base.B2i32(uint32(eQ) < uint32(YQ))+DJ {
		jz = DH
		goto pP
	}
	goto pO
pd:
	*(*int32)(unsafe.Add(a, uint32(DG))) = DM
	goto pe
pi:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
pf:
	Y0 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(Y0) < uint32(aR+cp) {
		goto pQ
	}
	DP = cp
pR:
	if aR != 0 {
		goto pS
	}
pT:
	Y4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Y4 + aR
	goto aw
pQ:
	m.StepsLeft = b - 1
	Y1 = Fn1105(m, DO, aR)
	a = m.M
	b = m.StepsLeft
	if Y1 != 0 {
		Y2 = *(*int32)(unsafe.Add(a, uint32(y)+16))
		DP = Y2
		goto pR
	}
	jD = 0
	goto bk
pS:
	Y3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	base.MemoryCopy(m, Y3+DP, O, aR)
	goto pT
pg:
	m.StepsLeft = b - 1
	Y6 = Fn1106(m, DO, aR)
	a = m.M
	b = m.StepsLeft
	if Y6 != 0 {
		Y7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
		DQ = Y7
		goto ph
	}
	jD = 0
	goto bk
pj:
	eR = O
	goto pk
pl:
	DS = DR
	goto pm
pn:
	if O == DN {
		goto aw
	}
	jB = DT
	jC = eR
pU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y8 = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	*(*uint16)(unsafe.Add(a, uint32(jB))) = uint16(Y8)
	DU = jC + 1
	if uint32(DU) < uint32(aR+eR) {
		jB = jB + 2
		jC = DU
		goto pU
	}
	goto aw
po:
	bJ = 1
	goto x
pq:
	m.StepsLeft = b - 1
	Za = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if Za == 0 {
		bJ = P
		goto x
	}
	goto pr
ps:
	jF = d + 8
	Zc = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if Zc != 1 {
		goto bn
	}
	DW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if DW&1024 != 0 {
		goto pV
	}
	m.StepsLeft = b - 1
	Zj = Fn5134(m, y)
	a = m.M
	b = m.StepsLeft
	if Zj != 0 {
		goto bn
	}
	bI = 0
N:
	if bI == 0 {
		bJ = P
		goto x
	}
	goto pt
bn:
	Zk = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	D0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if D0&64 != 0 {
		goto pW
	}
	eS = Zk
pX:
	cq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if D0&1024 != 0 {
		goto pY
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(Zp) < uint32(aS+cq) {
		goto pZ
	}
	D6 = cq
p0:
	D7 = aS << 1
	if D7 != 0 {
		goto p1
	}
p2:
	Zt = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Zt + aS
p3:
	bI = 1
	goto N
pV:
	Zd = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	Ze = *(*int32)(unsafe.Add(a, uint32(y)+20))
	DX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if uint32(Ze) < uint32(DX+dl) {
		goto p4
	}
	DY = DX
p5:
	if dl != 0 {
		goto p6
	}
p7:
	Zi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Zi + dl
	bI = 1
	goto N
p4:
	m.StepsLeft = b - 1
	Zf = Fn1105(m, jF, dl)
	a = m.M
	b = m.StepsLeft
	if Zf != 0 {
		Zg = *(*int32)(unsafe.Add(a, uint32(y)+16))
		DY = Zg
		goto p5
	}
	bI = 0
	goto N
p6:
	Zh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if DW&64 != 0 {
		goto p8
	}
	DZ = Zd
p9:
	base.MemoryCopy(m, Zh+DY, DZ, dl)
	goto p7
p8:
	DZ = bm + 8
	goto p9
pW:
	eS = bm + 8
	goto pX
qa:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
pY:
	Zl = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(Zl-cq) < uint32(aS) {
		goto qb
	}
	D1 = cq
qc:
	jG = D1 + aS
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = jG
	if uint32(jG) < uint32(cq) {
		goto qa
	}
	if eS != 0 {
		goto qd
	}
	eT = 1
qe:
	D2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if D2 != 0 {
		goto qf
	}
	D3 = 2
qg:
	D4 = cq<<1 + D3
	if uint32(aS) <= 15 {
		goto qh
	}
	m.StepsLeft = b - 1
	Fn315(m, eT, aS, D4, jG-cq)
	a = m.M
	b = m.StepsLeft
	bI = 1
	goto N
qb:
	m.StepsLeft = b - 1
	Zm = Fn1106(m, jF, aS)
	a = m.M
	b = m.StepsLeft
	if Zm != 0 {
		Zn = *(*int32)(unsafe.Add(a, uint32(y)+16))
		D1 = Zn
		goto qc
	}
	bI = 0
	goto N
qd:
	eT = eS
	goto qe
qf:
	D3 = D2
	goto qg
qh:
	if aS == 0 {
		goto qi
	}
	jH = D4
	jI = eT
qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	*(*uint16)(unsafe.Add(a, uint32(jH))) = uint16(Zo)
	D5 = jI + 1
	if uint32(D5) < uint32(eT+aS) {
		jH = jH + 2
		jI = D5
		goto qj
	}
	goto p3
qi:
	bI = 1
	goto N
pZ:
	m.StepsLeft = b - 1
	Zq = Fn1106(m, jF, aS)
	a = m.M
	b = m.StepsLeft
	if Zq != 0 {
		Zr = *(*int32)(unsafe.Add(a, uint32(y)+16))
		D6 = Zr
		goto p0
	}
	bI = 0
	goto N
p1:
	Zs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	base.MemoryCopy(m, Zs+D6<<1, eS, D7)
	goto p2
pu:
	Ea = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(cJ)))%32)) | int64(D9))
	if uint32(cJ) <= 1023 {
		goto qk
	}
	Ec = Ea
	Ed = cJ
ql:
	Ee = Ec + Ed<<10
	goto pv
qk:
	Eb = base.I32_clz(cJ) - 21
	Ec = Ea - Eb<<20
	Ed = cJ << (uint(Eb) % 32)
	goto ql
pw:
	Eg = ah + 47
	jK = base.I32_trunc_sat_f64_s(cB)
	if 0 <= jK {
		goto qm
	}
	Zx = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Zx)
	eU = 0 - jK
	jL = ah + 17
qn:
	Eh = Eg - jL
	if Eh <= 9 {
		goto qo
	}
qp:
	m.StepsLeft = b - 1
	Zz = Fn622(m, jL, eU)
	a = m.M
	b = m.StepsLeft
	jM = Zz
qq:
	ZA = 0
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(ZA)
	El = jM - O
	goto px
qm:
	eU = jK
	jL = O
	goto qn
qo:
	Ei = 1
	Ej = int32(uint32((32-base.I32_clz(eU|Ei))*1233) >> 12)
	Zy = *(*int32)(unsafe.Add(a, uint32(Ej<<2)+uint32(_consts[14])))
	if Eh < Ej-base.B2i32(uint32(eU) < uint32(Zy))+Ei {
		jM = Eg
		goto qq
	}
	goto qp
py:
	*(*int32)(unsafe.Add(a, uint32(Ef))) = El
	goto pz
pD:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
pA:
	ZI = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(ZI) < uint32(aT+cs) {
		goto qr
	}
	Eo = cs
qs:
	if aT != 0 {
		goto qt
	}
qu:
	ZM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ZM + aT
	goto ax
qr:
	m.StepsLeft = b - 1
	ZJ = Fn1105(m, En, aT)
	a = m.M
	b = m.StepsLeft
	if ZJ != 0 {
		ZK = *(*int32)(unsafe.Add(a, uint32(y)+16))
		Eo = ZK
		goto qs
	}
	jQ = 0
	goto bm
qt:
	ZL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	base.MemoryCopy(m, ZL+Eo, O, aT)
	goto qu
pB:
	m.StepsLeft = b - 1
	ZO = Fn1106(m, En, aT)
	a = m.M
	b = m.StepsLeft
	if ZO != 0 {
		ZP = *(*int32)(unsafe.Add(a, uint32(y)+16))
		Ep = ZP
		goto pC
	}
	jQ = 0
	goto bm
pE:
	eV = O
	goto pF
pG:
	Er = Eq
	goto pH
pI:
	if O == Em {
		goto ax
	}
	jO = Es
	jP = eV
qv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	*(*uint16)(unsafe.Add(a, uint32(jO))) = uint16(ZQ)
	Et = jP + 1
	if uint32(Et) < uint32(aT+eV) {
		jO = jO + 2
		jP = Et
		goto qv
	}
	goto ax
cI:
	jR = h
qw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ZR == 0 {
		goto qx
	}
	m.StepsLeft = b - 1
	ZS = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if ZS == 0 {
		I = 0
		goto a
	}
qx:
	if jR == 0 {
		goto qy
	}
	ae = d + 4
	bK = *(*int32)(unsafe.Add(a, uint32(d)+128))
	jS = d + 8
	ZT = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	if ZT != 1 {
		goto bo
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(bK)))
	if Ev&1024 != 0 {
		goto qz
	}
	m.StepsLeft = b - 1
	Z0 = Fn5134(m, ae)
	a = m.M
	b = m.StepsLeft
	if Z0 != 0 {
		goto bo
	}
	bL = 0
O:
	if bL == 0 {
		I = 0
		goto a
	}
qy:
	EH = jR + 1
	if aV != EH {
		jR = EH
		goto qw
	}
	goto cJ
bo:
	Z1 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	Ez = *(*int32)(unsafe.Add(a, uint32(bK)))
	if Ez&64 != 0 {
		goto qA
	}
	eW = Z1
qB:
	ct = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if Ez&1024 != 0 {
		goto qC
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(Z6) < uint32(aU+ct) {
		goto qD
	}
	EF = ct
qE:
	EG = aU << 1
	if EG != 0 {
		goto qF
	}
qG:
	aaa = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aaa + aU
qH:
	bL = 1
	goto O
qz:
	ZU = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	ZV = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	Ew = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if uint32(ZV) < uint32(Ew+dm) {
		goto qI
	}
	Ex = Ew
qJ:
	if dm != 0 {
		goto qK
	}
qL:
	ZZ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ZZ + dm
	bL = 1
	goto O
qI:
	m.StepsLeft = b - 1
	ZW = Fn1105(m, jS, dm)
	a = m.M
	b = m.StepsLeft
	if ZW != 0 {
		ZX = *(*int32)(unsafe.Add(a, uint32(ae)+16))
		Ex = ZX
		goto qJ
	}
	bL = 0
	goto O
qK:
	ZY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if Ev&64 != 0 {
		goto qM
	}
	Ey = ZU
qN:
	base.MemoryCopy(m, ZY+Ex, Ey, dm)
	goto qL
qM:
	Ey = bK + 8
	goto qN
qA:
	eW = bK + 8
	goto qB
qO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
qC:
	Z2 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(Z2-ct) < uint32(aU) {
		goto qP
	}
	EA = ct
qQ:
	jT = EA + aU
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = jT
	if uint32(jT) < uint32(ct) {
		goto qO
	}
	if eW != 0 {
		goto qR
	}
	eX = 1
qS:
	EB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if EB != 0 {
		goto qT
	}
	EC = 2
qU:
	ED = ct<<1 + EC
	if uint32(aU) <= 15 {
		goto qV
	}
	m.StepsLeft = b - 1
	Fn315(m, eX, aU, ED, jT-ct)
	a = m.M
	b = m.StepsLeft
	bL = 1
	goto O
qP:
	m.StepsLeft = b - 1
	Z3 = Fn1106(m, jS, aU)
	a = m.M
	b = m.StepsLeft
	if Z3 != 0 {
		Z4 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
		EA = Z4
		goto qQ
	}
	bL = 0
	goto O
qR:
	eX = eW
	goto qS
qT:
	EC = EB
	goto qU
qV:
	if aU == 0 {
		goto qW
	}
	jU = ED
	jV = eX
qX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	*(*uint16)(unsafe.Add(a, uint32(jU))) = uint16(Z5)
	EE = jV + 1
	if uint32(EE) < uint32(eX+aU) {
		jU = jU + 2
		jV = EE
		goto qX
	}
	goto qH
qW:
	bL = 1
	goto O
qD:
	m.StepsLeft = b - 1
	Z7 = Fn1106(m, jS, aU)
	a = m.M
	b = m.StepsLeft
	if Z7 != 0 {
		Z8 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
		EF = Z8
		goto qE
	}
	bL = 0
	goto O
qF:
	Z9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	base.MemoryCopy(m, Z9+EF<<1, eW, EG)
	goto qG
cK:
	aab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aac = *(*int32)(unsafe.Add(a, uint32(aab)+112))
	aad = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[0])))
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+448))
	eY = aae
	goto aA
cL:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaf = *(*int32)(unsafe.Add(a, uint32(dn)+160))
	EK = 1
	*(*int32)(unsafe.Add(a, uint32(dn)+160)) = aaf + EK
	EL = 0
	m.StepsLeft = b - 1
	Fn11038(m, dn, 129, EL, EK)
	a = m.M
	b = m.StepsLeft
	aag = *(*int32)(unsafe.Add(a, uint32(dn)+160))
	*(*int32)(unsafe.Add(a, uint32(dn)+160)) = aag - 1
	I = EL
	goto a
cM:
	m.StepsLeft = b - 1
	aai = Fn5137(m, d+4, EM, 0)
	a = m.M
	b = m.StepsLeft
	eY = aai
	goto aA
cN:
	I = 0
	goto a
cg:
	aal = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	EN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aal + EN
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	aam = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aam - EN
	goto ch
bp:
	m.StepsLeft = b - 1
	Fn1062(m, EQ)
	a = m.M
	b = m.StepsLeft
	cu = I
	goto P
bG:
	EP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if EP == e8 {
		cu = I
		goto P
	}
	EQ = EP
	goto bp
bF:
	EO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if EO != e8 {
		EQ = EO
		goto bp
	}
	cu = I
	goto P
}
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fT, e, fU, fV, b5, b6, K, c, ba, bb, I, W, fW, X, cy, cz int32
	var fX, Q, Y, p, g, cA, q, cB, cC, cD, Z, aa, cE, cF, cG, cH int32
	var ab, cI, cJ, ac, fY, ad, cK, cL, fZ, ae, r, cM, cN, f0, af, cO int32
	var cP, f1, f2, cQ, f3, bc, cR, cS, cT, cU, cV, E, cW, L, cX, f4 int32
	var b7, f5, f6, ag, cY, f7, b8, f8, f9, ah, cZ, ga, gb, b9, gc, gd int32
	var ai, c0, ge, aj, gf, gg, gh, ak, ca, s, h, c1, t, c2, c3, c4 int32
	var al, am, c5, c6, c7, c8, an, c9, da, bd, be, db, dc, cb, dd, bf int32
	var gi, bg, bh, bi, bj, ao, in, gj, gk, bk, cc, R, N, cd, gl, gm int32
	var gn, gp, gq, de, ce, df, dg, dh, gr, di, dj, gs, dk, bl, gt, bm int32
	var bn, bo, bp, ap, io, gu, gv, dl, gw, aq, dm, gx, gy, dn, cf, do int32
	var dp, dq, gz, dr, ds, gA, dt, bq, gB, br, bs, bt, bu, ar, ip, gC int32
	var gD, du, gE, as, dv, gF, gG, dw, cg, dx, dy, dz, gH, dA, dB, gI int32
	var dC, bv, gJ, bw, bx, by, bz, at, iq, gK, gL, dD, gM, au, dE, av int32
	var bA, gN, gO, gP, dF, gQ, dG, gR, dH, gS, gT, gU, gV, bB, bC, bD int32
	var bE, aw, ir, gW, gX, dI, F, is, ch, it, gY, gZ, g0, ci, O, cj int32
	var dJ, S, g1, g2, g3, g4, ck, dK, g5, dL, g6, dM, dN, dO, g7, g8 int32
	var ax, dP, g9, cl, dQ, ha, dR, hb, dS, dT, dU, hc, hd, ay, dV, he int32
	var cm, dW, hf, dX, hg, dY, dZ, d0, hh, hi, az, d1, aA, f, u, i int32
	var d2, v, d3, d4, d5, aB, aC, d6, d7, d8, d9, aD, ea, eb, hj, bF int32
	var G, w, j, ec, x, ed, ee, ef, aE, aF, eg, eh, ei, ej, aG, ek int32
	var el, bG, J, y, k, em, z, en, eo, ep, aH, aI, eq, er, es, et int32
	var aJ, eu, ev, A, l, ew, B, ex, ey, ez, aK, aL, eA, eB, eC, eD int32
	var aM, eE, eF, iu, iv, C, n, eG, D, eH, eI, eJ, aN, aO, eK, eL int32
	var eM, eN, aP, eO, eP, hk, bH, d, hl, bI, cn, iw, hm, hn, eQ, ho int32
	var bJ, eR, bK, bL, hp, aQ, bM, eS, aR, bN, eT, hq, hr, hs, eU, eV int32
	var eW, T, eX, eY, ht, hu, eZ, bO, e0, hv, e1, bP, e2, hw, e3, bQ int32
	var e4, hx, hy, e5, bR, e6, hz, aS, bS, e7, hA, o, hB, hC, hD, e8 int32
	var bT, e9, co, ix, iy, hE, hF, hG, bU, hH, hI, fa, hJ, fb, aT, fc int32
	var hK, fd, aU, fe, hL, hM, ff, aV, fg, hN, bV, fh, hO, cp, aW, fi int32
	var fj, fk, iz, aX, aY, fl, iA, hP, fm, aZ, fn, hQ, hR, fo, a0, fp int32
	var hS, fq, cq, hT, fr, bW, fs, hU, hV, hW, ft, fu, cr, fv, fw, hX int32
	var cs, fx, bX, fy, hY, fz, bY, fA, hZ, h0, ct, U, bZ, V, b0, b1 int32
	var iB, h1, h2, h3, b2, h4, h5, fB, h6, fC, a1, fD, h7, fE, a2, fF int32
	var h8, h9, fG, a3, fH, ia, b3, fI, ib, cu, a4, fJ, b4, a5, iC, ic int32
	var iD, a6, fK, fL, fM, H, fN, P, fO, id, cv, ie, a7, fP, ig, cw int32
	var ih, a8, fQ, ii, ij, cx, ik, a9, fR, il, fS, im int32
	_, _, _, _, _ = in, io, ip, iq, ir
	fT = l0
	e = l1
	fU = l2
	fV = l3
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = e - 6
	b6 = e - 4
	K = e - 2
	c = fT
	ba = fU
	bb = fV
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = (e - c) >> 1
	switch I {
	case 0, 1:
		goto a
	case 2:
		goto bN
	case 3:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	default:
	}
	if 23 < I {
		goto bR
	}
	cQ = c + 2
	f3 = base.B2i32(e == c) | base.B2i32(cQ == e)
	if bb&1 == 0 {
		goto bS
	}
	if f3 != 0 {
		goto a
	}
	cR = 0
	cT = c
	cV = cQ
	bc = cR
	cS = cT
	cU = cV
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+2)))
	if 64512 < uint32(E) {
		cW = E
		goto q
	}
	if base.I32_extend16_s(E) < 0 {
		goto bU
	}
	cW = E | -32768
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if 64512 < uint32(L&65535) {
		cX = L
		goto r
	}
	if base.I32_extend16_s(L) < 0 {
		goto bV
	}
	cX = L | -32768
r:
	f4 = 65535
	if uint32(cW&f4) < uint32(cX&f4) {
		goto bW
	}
bX:
	gf = 2
	gg = cU + gf
	if gg != e {
		cR = bc + gf
		cT = cU
		cV = gg
		bc = cR
		cS = cT
		cU = cV
		goto bT
	}
a:
	m.StepsLeft = b
	return
bS:
	if f3 != 0 {
		goto a
	}
	fK = cQ
	fM = c
	a6 = fK
	fL = fM
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(fL)+2)))
	if 64512 < uint32(H) {
		fN = H
		goto s
	}
	if base.I32_extend16_s(H) < 0 {
		goto bZ
	}
	fN = H | -32768
s:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if 64512 < uint32(P&65535) {
		fO = P
		goto t
	}
	if base.I32_extend16_s(P) < 0 {
		goto b0
	}
	fO = P | -32768
t:
	id = 65535
	if uint32(fN&id) < uint32(fO&id) {
		goto b1
	}
b2:
	im = a6 + 2
	if im != e {
		fK = im
		fM = a6
		a6 = fK
		fL = fM
		goto bY
	}
	goto a
bR:
	if ba == 0 {
		goto b3
	}
	f = c + I&-2
	if 129 <= uint32(I) {
		goto b4
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 64512 < uint32(n) {
		eG = n
		goto u
	}
	if base.I32_extend16_s(n) < 0 {
		goto b5
	}
	eG = n | -32768
u:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if 64512 < uint32(C) {
		eH = C
		goto v
	}
	if base.I32_extend16_s(C) < 0 {
		eH = C ^ -1
		goto v
	}
	eH = C | -32768
v:
	if uint32(eH&65535) <= uint32(eG&65535) {
		goto b6
	}
	if 64512 < uint32(D) {
		eM = D
		goto w
	}
	if base.I32_extend16_s(D) < 0 {
		eM = D ^ -1
		goto w
	}
	eM = D | -32768
w:
	if 64512 < uint32(n) {
		eN = n
		goto x
	}
	if base.I32_extend16_s(n) < 0 {
		eN = n ^ -1
		goto x
	}
	eN = n | -32768
x:
	if uint32(eM&65535) < uint32(eN&65535) {
		goto b7
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if 64512 < uint32(aP) {
		eO = aP
		goto y
	}
	if base.I32_extend16_s(aP) < 0 {
		goto b8
	}
	eO = aP | -32768
y:
	if 64512 < uint32(C) {
		eP = C
		goto z
	}
	if base.I32_extend16_s(C) < 0 {
		eP = C ^ -1
		goto z
	}
	eP = C | -32768
z:
	if uint32(eP&65535) <= uint32(eO&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aP)
b9:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(C)
c:
	hk = 1
	bH = ba - hk
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	hl = bb & hk
	if hl == 0 {
		goto ca
	}
	hr = d | -32768
	hs = d ^ -1
	if uint32(d) < 64513 {
		aX = hr
		aY = hs
		goto A
	}
	eU = hr
	eV = hs
cb:
	eW = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(eW+c+2))))
	if 64512 < uint32(T) {
		eX = T
		goto B
	}
	if base.I32_extend16_s(T) < 0 {
		goto cd
	}
	eX = T | -32768
B:
	eY = eW + 2
	if uint32(eX&65535) < uint32(d) {
		eW = eY
		goto cc
	}
	ht = eY + c
	if eY == 2 {
		goto ce
	}
	hu = e
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = hu - 2
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	if 64512 < uint32(bO) {
		e0 = bO
		goto C
	}
	if base.I32_extend16_s(bO) < 0 {
		goto cg
	}
	e0 = bO | -32768
C:
	if uint32(d) <= uint32(e0&65535) {
		hu = eZ
		goto cf
	}
	ct = T
	U = eZ
	bZ = eU
	V = ht
	b0 = eV
	b1 = 1
o:
	if uint32(V) < uint32(U) {
		goto ch
	}
	b4 = V
ci:
	a5 = b4 - 2
	if a5 != c {
		goto cj
	}
ck:
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(d)
	if uint32(U) <= uint32(V) {
		goto cl
	}
cm:
	m.StepsLeft = b - 1
	Fn6382(m, c, a5, bH, hl)
	a = m.M
	b = m.StepsLeft
	c = b4
	ba = bH
	bb = 0
	goto n
bO:
	gh = 2
	ak = c + gh
	ca = e - gh
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if 64512 < uint32(h) {
		c1 = h
		goto D
	}
	if base.I32_extend16_s(h) < 0 {
		goto cn
	}
	c1 = h | -32768
D:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if 64512 < uint32(s) {
		c2 = s
		goto E
	}
	if base.I32_extend16_s(s) < 0 {
		c2 = s ^ -1
		goto E
	}
	c2 = s | -32768
E:
	if uint32(c2&65535) <= uint32(c1&65535) {
		goto co
	}
	if 64512 < uint32(t) {
		c7 = t
		goto F
	}
	if base.I32_extend16_s(t) < 0 {
		c7 = t ^ -1
		goto F
	}
	c7 = t | -32768
F:
	if 64512 < uint32(h) {
		c8 = h
		goto G
	}
	if base.I32_extend16_s(h) < 0 {
		c8 = h ^ -1
		goto G
	}
	c8 = h | -32768
G:
	if uint32(c7&65535) < uint32(c8&65535) {
		goto cp
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(s)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if 64512 < uint32(an) {
		c9 = an
		goto H
	}
	if base.I32_extend16_s(an) < 0 {
		goto cq
	}
	c9 = an | -32768
H:
	if 64512 < uint32(s) {
		da = s
		goto I
	}
	if base.I32_extend16_s(s) < 0 {
		da = s ^ -1
		goto I
	}
	da = s | -32768
I:
	if uint32(da&65535) <= uint32(c9&65535) {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(an)
cr:
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(s)
g:
	goto a
bQ:
	f2 = 2
	m.StepsLeft = b - 1
	Fn6394(m, c, c+f2, c+4, c+6, e-f2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
bP:
	Q = c + 2
	Y = c + 4
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if 64512 < uint32(g) {
		cA = g
		goto J
	}
	if base.I32_extend16_s(g) < 0 {
		goto cs
	}
	cA = g | -32768
J:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if 64512 < uint32(p) {
		cB = p
		goto K
	}
	if base.I32_extend16_s(p) < 0 {
		cB = p ^ -1
		goto K
	}
	cB = p | -32768
K:
	if uint32(cB&65535) <= uint32(cA&65535) {
		goto ct
	}
	if 64512 < uint32(q) {
		cG = q
		goto L
	}
	if base.I32_extend16_s(q) < 0 {
		cG = q ^ -1
		goto L
	}
	cG = q | -32768
L:
	if 64512 < uint32(g) {
		cH = g
		goto M
	}
	if base.I32_extend16_s(g) < 0 {
		cH = g ^ -1
		goto M
	}
	cH = g | -32768
M:
	if uint32(cG&65535) < uint32(cH&65535) {
		goto cu
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(p)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if 64512 < uint32(ab) {
		cI = ab
		goto N
	}
	if base.I32_extend16_s(ab) < 0 {
		goto cv
	}
	cI = ab | -32768
N:
	if 64512 < uint32(p) {
		cJ = p
		goto O
	}
	if base.I32_extend16_s(p) < 0 {
		cJ = p ^ -1
		goto O
	}
	cJ = p | -32768
O:
	if uint32(cJ&65535) <= uint32(cI&65535) {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(ab)
cw:
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(p)
h:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	fY = e - 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if 64512 < uint32(ad) {
		cK = ad
		goto P
	}
	if base.I32_extend16_s(ad) < 0 {
		goto cx
	}
	cK = ad | -32768
P:
	if 64512 < uint32(ac) {
		cL = ac
		goto Q
	}
	if base.I32_extend16_s(ac) < 0 {
		goto cy
	}
	cL = ac | -32768
Q:
	fZ = 65535
	if uint32(cL&fZ) <= uint32(cK&fZ) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(ad)
	*(*uint16)(unsafe.Add(a, uint32(fY))) = uint16(ac)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if 64512 < uint32(r) {
		cM = r
		goto R
	}
	if base.I32_extend16_s(r) < 0 {
		goto cz
	}
	cM = r | -32768
R:
	if 64512 < uint32(ae) {
		cN = ae
		goto S
	}
	if base.I32_extend16_s(ae) < 0 {
		goto cA
	}
	cN = ae | -32768
S:
	f0 = 65535
	if uint32(cN&f0) <= uint32(cM&f0) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ae)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(r)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 64512 < uint32(r) {
		cO = r
		goto T
	}
	if base.I32_extend16_s(r) < 0 {
		goto cB
	}
	cO = r | -32768
T:
	if 64512 < uint32(af) {
		cP = af
		goto U
	}
	if base.I32_extend16_s(af) < 0 {
		goto cC
	}
	cP = af | -32768
U:
	f1 = 65535
	if uint32(cP&f1) <= uint32(cO&f1) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(af)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	m.StepsLeft = b
	return
bN:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	fW = e - 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(fW))))
	if 64512 < uint32(X) {
		cy = X
		goto V
	}
	if base.I32_extend16_s(X) < 0 {
		goto cD
	}
	cy = X | -32768
V:
	if 64512 < uint32(W) {
		cz = W
		goto W
	}
	if base.I32_extend16_s(W) < 0 {
		goto cE
	}
	cz = W | -32768
W:
	fX = 65535
	if uint32(cz&fX) <= uint32(cy&fX) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(fW))) = uint16(W)
	m.StepsLeft = b
	return
cD:
	cy = X ^ -1
	goto V
cE:
	cz = W ^ -1
	goto W
cs:
	cA = g ^ -1
	goto J
ct:
	if 64512 < uint32(q) {
		cC = q
		goto X
	}
	if base.I32_extend16_s(q) < 0 {
		cC = q ^ -1
		goto X
	}
	cC = q | -32768
X:
	if 64512 < uint32(g) {
		cD = g
		goto Y
	}
	if base.I32_extend16_s(g) < 0 {
		cD = g ^ -1
		goto Y
	}
	cD = g | -32768
Y:
	if uint32(cD&65535) <= uint32(cC&65535) {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(g)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if 64512 < uint32(aa) {
		cE = aa
		goto Z
	}
	if base.I32_extend16_s(aa) < 0 {
		goto cF
	}
	cE = aa | -32768
Z:
	if 64512 < uint32(Z) {
		cF = Z
		goto aa
	}
	if base.I32_extend16_s(Z) < 0 {
		cF = Z ^ -1
		goto aa
	}
	cF = Z | -32768
aa:
	if uint32(cF&65535) <= uint32(cE&65535) {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(Z)
	goto h
cF:
	cE = aa ^ -1
	goto Z
cu:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(q)
	goto cw
cv:
	cI = ab ^ -1
	goto N
cx:
	cK = ad ^ -1
	goto P
cy:
	cL = ac ^ -1
	goto Q
cz:
	cM = r ^ -1
	goto R
cA:
	cN = ae ^ -1
	goto S
cB:
	cO = r ^ -1
	goto T
cC:
	cP = af ^ -1
	goto U
bU:
	cW = E ^ -1
	goto q
bV:
	cX = L ^ -1
	goto r
bW:
	if 64513 <= uint32(E) {
		goto cG
	}
	if base.I32_extend16_s(E) < 0 {
		goto cH
	}
	b9 = bc
	gc = L
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = b9 + c
	*(*uint16)(unsafe.Add(a, uint32(gd+2))) = uint16(gc)
	if b9 == 0 {
		aj = c
		goto d
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(gd-2))))
	if 64512 < uint32(ai) {
		c0 = ai
		goto ab
	}
	if base.I32_extend16_s(ai) < 0 {
		goto cJ
	}
	c0 = ai | -32768
ab:
	ge = b9 - 2
	if uint32((E|-32768)&65535) < uint32(c0&65535) {
		b9 = ge
		gc = ai
		goto cI
	}
	aj = ge + c + 2
d:
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(E)
	goto bX
cG:
	b7 = bc
	f5 = L
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = b7 + c
	*(*uint16)(unsafe.Add(a, uint32(f6+2))) = uint16(f5)
	if b7 == 0 {
		aj = c
		goto d
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f6-2))))
	if 64512 < uint32(ag) {
		cY = ag
		goto ac
	}
	if base.I32_extend16_s(ag) < 0 {
		goto cL
	}
	cY = ag | -32768
ac:
	f7 = b7 - 2
	if uint32(E) < uint32(cY&65535) {
		b7 = f7
		f5 = ag
		goto cK
	}
	aj = f7 + c + 2
	goto d
cL:
	cY = ag ^ -1
	goto ac
cH:
	b8 = bc
	f8 = L
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = b8 + c
	*(*uint16)(unsafe.Add(a, uint32(f9+2))) = uint16(f8)
	if b8 == 0 {
		aj = c
		goto d
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f9-2))))
	if 64512 < uint32(ah) {
		cZ = ah
		goto ad
	}
	if base.I32_extend16_s(ah) < 0 {
		goto cN
	}
	cZ = ah | -32768
ad:
	ga = b8 - 2
	gb = 65535
	if uint32((E^-1)&gb) < uint32(cZ&gb) {
		b8 = ga
		f8 = ah
		goto cM
	}
	aj = ga + c + 2
	goto d
cN:
	cZ = ah ^ -1
	goto ad
cJ:
	c0 = ai ^ -1
	goto ab
cn:
	c1 = h ^ -1
	goto D
co:
	if 64512 < uint32(t) {
		c3 = t
		goto ae
	}
	if base.I32_extend16_s(t) < 0 {
		c3 = t ^ -1
		goto ae
	}
	c3 = t | -32768
ae:
	if 64512 < uint32(h) {
		c4 = h
		goto af
	}
	if base.I32_extend16_s(h) < 0 {
		c4 = h ^ -1
		goto af
	}
	c4 = h | -32768
af:
	if uint32(c4&65535) <= uint32(c3&65535) {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(h)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if 64512 < uint32(am) {
		c5 = am
		goto ag
	}
	if base.I32_extend16_s(am) < 0 {
		goto cO
	}
	c5 = am | -32768
ag:
	if 64512 < uint32(al) {
		c6 = al
		goto ah
	}
	if base.I32_extend16_s(al) < 0 {
		c6 = al ^ -1
		goto ah
	}
	c6 = al | -32768
ah:
	if uint32(c6&65535) <= uint32(c5&65535) {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	goto g
cO:
	c5 = am ^ -1
	goto ag
cp:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	goto cr
cq:
	c9 = an ^ -1
	goto H
b3:
	if e == c {
		goto a
	}
	bd = int32(uint32(I-2) >> 1)
	be = bd
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd < be {
		goto p
	}
	db = 1
	dc = be << (uint(db) % 32)
	cb = c + dc
	dd = dc | db
	bf = c + dd<<(uint(db)%32)
	gi = dc + 2
	if gi < I {
		goto cQ
	}
	bk = bf
	cc = dd
cR:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if 64512 < uint32(N) {
		cd = N
		goto ai
	}
	if base.I32_extend16_s(N) < 0 {
		goto cS
	}
	cd = N | -32768
ai:
	if uint32(R) <= 64512 {
		goto cT
	}
	if uint32(cd&65535) < uint32(R) {
		goto p
	}
	dw = N
	dx = bk
	dz = cc
	dA = cb
	gG = dw
	cg = dx
	dy = dz
	gH = dA
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(gH))) = uint16(gG)
	if bd < dy {
		av = cg
		goto e
	}
	dB = 1
	gI = dy << (uint(dB) % 32)
	dC = gI | dB
	bv = c + dC<<(uint(dB)%32)
	gJ = gI + 2
	if gJ < I {
		goto cV
	}
	dD = bv
	gM = dC
cW:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if 64512 < uint32(au) {
		dE = au
		goto aj
	}
	if base.I32_extend16_s(au) < 0 {
		goto cX
	}
	dE = au | -32768
aj:
	if uint32(R) <= uint32(dE&65535) {
		dw = au
		dx = dD
		dz = gM
		dA = cg
		gG = dw
		cg = dx
		dy = dz
		gH = dA
		goto cU
	}
	av = cg
e:
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(R)
p:
	if be != 0 {
		be = be - 1
		goto cP
	}
	bA = I
	gN = e
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	gP = 0
	dF = c
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = 1
	dG = gP << (uint(gQ) % 32)
	gR = dG | gQ
	dH = dG + dF
	gS = 2
	gT = dH + gS
	gU = dG + gS
	if gU < bA {
		goto c0
	}
	dI = gR
	F = gT
c1:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(dF))) = uint16(is)
	if dI <= int32(uint32(bA-2)>>1) {
		gP = dI
		dF = F
		goto cZ
	}
	ch = gN - 2
	if ch == F {
		goto c2
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(it)
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(gO)
	gY = 2
	gZ = (F - c + gY) >> 1
	if gZ < gY {
		goto i
	}
	g0 = gZ - 2
	ci = c + g0&-2
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if 64512 < uint32(O) {
		cj = O
		goto ak
	}
	if base.I32_extend16_s(O) < 0 {
		goto c3
	}
	cj = O | -32768
ak:
	dJ = int32(uint32(g0) >> 1)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(S) <= 64512 {
		goto c4
	}
	if uint32(S) <= uint32(cj&65535) {
		goto i
	}
	dW = ci
	dX = O
	dY = F
	d0 = dJ
	cm = dW
	hf = dX
	hg = dY
	dZ = d0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(hg))) = uint16(hf)
	if dZ == 0 {
		aA = cm
		goto f
	}
	hh = dZ - 1
	hi = c + hh&-2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	if 64512 < uint32(az) {
		d1 = az
		goto al
	}
	if base.I32_extend16_s(az) < 0 {
		goto c6
	}
	d1 = az | -32768
al:
	if uint32(d1&65535) < uint32(S) {
		dW = hi
		dX = az
		dY = cm
		d0 = int32(uint32(hh) >> 1)
		cm = dW
		hf = dX
		hg = dY
		dZ = d0
		goto c5
	}
	aA = cm
f:
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(S)
i:
	if 2 < bA {
		bA = bA - 1
		gN = ch
		goto cY
	}
	goto a
cQ:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+2)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if 64512 < uint32(bh) {
		bi = bh
		goto am
	}
	if base.I32_extend16_s(bh) < 0 {
		goto c7
	}
	bi = bh | -32768
am:
	if 64512 < uint32(bg&65535) {
		bj = bg
		goto an
	}
	if base.I32_extend16_s(bg) < 0 {
		goto c8
	}
	bj = bg | -32768
an:
	ao = 65535
	in = base.B2i32(uint32(bi&ao) < uint32(bj&ao))
	if uint32(bi&ao) < uint32(bj&ao) {
		goto c9
	}
	gj = dd
da:
	if uint32(bi&ao) < uint32(bj&ao) {
		goto db
	}
	gk = bf
dc:
	bk = gk
	cc = gj
	goto cR
c7:
	bi = bh ^ -1
	goto am
c8:
	bj = bg ^ -1
	goto an
c9:
	gj = gi
	goto da
db:
	gk = bf + 2
	goto dc
cS:
	cd = N ^ -1
	goto ai
cT:
	gl = R ^ -1
	gm = R | -32768
	gn = base.I32_extend16_s(R)
	if gn < 0 {
		goto dd
	}
	gp = gm
de:
	if uint32(cd&65535) < uint32(gp&65535) {
		goto p
	}
	if 0 <= gn {
		goto df
	}
	dn = N
	do = bk
	dq = cc
	dr = cb
	gy = dn
	cf = do
	dp = dq
	gz = dr
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(gz))) = uint16(gy)
	if bd < dp {
		av = cf
		goto e
	}
	ds = 1
	gA = dp << (uint(ds) % 32)
	dt = gA | ds
	bq = c + dt<<(uint(ds)%32)
	gB = gA + 2
	if gB < I {
		goto dh
	}
	du = bq
	gE = dt
di:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if 64512 < uint32(as) {
		dv = as
		goto ao
	}
	if base.I32_extend16_s(as) < 0 {
		goto dj
	}
	dv = as | -32768
ao:
	gF = 65535
	if uint32(gl&gF) <= uint32(dv&gF) {
		dn = as
		do = du
		dq = gE
		dr = cf
		gy = dn
		cf = do
		dp = dq
		gz = dr
		goto dg
	}
	av = cf
	goto e
dd:
	gp = gl
	goto de
df:
	de = N
	df = bk
	dh = cc
	di = cb
	gq = de
	ce = df
	dg = dh
	gr = di
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(gr))) = uint16(gq)
	if bd < dg {
		av = ce
		goto e
	}
	dj = 1
	gs = dg << (uint(dj) % 32)
	dk = gs | dj
	bl = c + dk<<(uint(dj)%32)
	gt = gs + 2
	if gt < I {
		goto dl
	}
	dl = bl
	gw = dk
dm:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	if 64512 < uint32(aq) {
		dm = aq
		goto ap
	}
	if base.I32_extend16_s(aq) < 0 {
		goto dn
	}
	dm = aq | -32768
ap:
	gx = 65535
	if uint32(gm&gx) <= uint32(dm&gx) {
		de = aq
		df = dl
		dh = gw
		di = ce
		gq = de
		ce = df
		dg = dh
		gr = di
		goto dk
	}
	av = ce
	goto e
dl:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+2)))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if 64512 < uint32(bn) {
		bo = bn
		goto aq
	}
	if base.I32_extend16_s(bn) < 0 {
		goto do
	}
	bo = bn | -32768
aq:
	if 64512 < uint32(bm&65535) {
		bp = bm
		goto ar
	}
	if base.I32_extend16_s(bm) < 0 {
		goto dp
	}
	bp = bm | -32768
ar:
	ap = 65535
	io = base.B2i32(uint32(bo&ap) < uint32(bp&ap))
	if uint32(bo&ap) < uint32(bp&ap) {
		goto dq
	}
	gu = dk
dr:
	if uint32(bo&ap) < uint32(bp&ap) {
		goto ds
	}
	gv = bl
dt:
	dl = gv
	gw = gu
	goto dm
do:
	bo = bn ^ -1
	goto aq
dp:
	bp = bm ^ -1
	goto ar
dq:
	gu = gt
	goto dr
ds:
	gv = bl + 2
	goto dt
dn:
	dm = aq ^ -1
	goto ap
dh:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if 64512 < uint32(bs) {
		bt = bs
		goto as
	}
	if base.I32_extend16_s(bs) < 0 {
		goto du
	}
	bt = bs | -32768
as:
	if 64512 < uint32(br&65535) {
		bu = br
		goto at
	}
	if base.I32_extend16_s(br) < 0 {
		goto dv
	}
	bu = br | -32768
at:
	ar = 65535
	ip = base.B2i32(uint32(bt&ar) < uint32(bu&ar))
	if uint32(bt&ar) < uint32(bu&ar) {
		goto dw
	}
	gC = dt
dx:
	if uint32(bt&ar) < uint32(bu&ar) {
		goto dy
	}
	gD = bq
dz:
	du = gD
	gE = gC
	goto di
du:
	bt = bs ^ -1
	goto as
dv:
	bu = br ^ -1
	goto at
dw:
	gC = gB
	goto dx
dy:
	gD = bq + 2
	goto dz
dj:
	dv = as ^ -1
	goto ao
cV:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if 64512 < uint32(bx) {
		by = bx
		goto au
	}
	if base.I32_extend16_s(bx) < 0 {
		goto dA
	}
	by = bx | -32768
au:
	if 64512 < uint32(bw&65535) {
		bz = bw
		goto av
	}
	if base.I32_extend16_s(bw) < 0 {
		goto dB
	}
	bz = bw | -32768
av:
	at = 65535
	iq = base.B2i32(uint32(by&at) < uint32(bz&at))
	if uint32(by&at) < uint32(bz&at) {
		goto dC
	}
	gK = dC
dD:
	if uint32(by&at) < uint32(bz&at) {
		goto dE
	}
	gL = bv
dF:
	dD = gL
	gM = gK
	goto cW
dA:
	by = bx ^ -1
	goto au
dB:
	bz = bw ^ -1
	goto av
dC:
	gK = gJ
	goto dD
dE:
	gL = bv + 2
	goto dF
cX:
	dE = au ^ -1
	goto aj
c0:
	gV = dH + 4
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(dH+2))))
	if 64512 < uint32(bC) {
		bD = bC
		goto aw
	}
	if base.I32_extend16_s(bC) < 0 {
		goto dG
	}
	bD = bC | -32768
aw:
	if 64512 < uint32(bB&65535) {
		bE = bB
		goto ax
	}
	if base.I32_extend16_s(bB) < 0 {
		goto dH
	}
	bE = bB | -32768
ax:
	aw = 65535
	ir = base.B2i32(uint32(bD&aw) < uint32(bE&aw))
	if uint32(bD&aw) < uint32(bE&aw) {
		goto dI
	}
	gW = gR
dJ:
	if uint32(bD&aw) < uint32(bE&aw) {
		goto dK
	}
	gX = gT
dL:
	dI = gW
	F = gX
	goto c1
dG:
	bD = bC ^ -1
	goto aw
dH:
	bE = bB ^ -1
	goto ax
dI:
	gW = gU
	goto dJ
dK:
	gX = gV
	goto dL
c2:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gO)
	goto i
c3:
	cj = O ^ -1
	goto ak
c4:
	g1 = S ^ -1
	g2 = S | -32768
	g3 = base.I32_extend16_s(S)
	if g3 < 0 {
		goto dM
	}
	g4 = g2
dN:
	if uint32(g4&65535) <= uint32(cj&65535) {
		goto i
	}
	if 0 <= g3 {
		goto dO
	}
	dQ = ci
	dR = O
	dS = F
	dU = dJ
	cl = dQ
	ha = dR
	hb = dS
	dT = dU
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(hb))) = uint16(ha)
	if dT == 0 {
		aA = cl
		goto f
	}
	hc = dT - 1
	hd = c + hc&-2
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	if 64512 < uint32(ay) {
		dV = ay
		goto ay
	}
	if base.I32_extend16_s(ay) < 0 {
		goto dQ
	}
	dV = ay | -32768
ay:
	he = 65535
	if uint32(dV&he) < uint32(g1&he) {
		dQ = hd
		dR = ay
		dS = cl
		dU = int32(uint32(hc) >> 1)
		cl = dQ
		ha = dR
		hb = dS
		dT = dU
		goto dP
	}
	aA = cl
	goto f
dM:
	g4 = g1
	goto dN
dO:
	dK = ci
	dL = O
	dM = F
	dO = dJ
	ck = dK
	g5 = dL
	g6 = dM
	dN = dO
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(g6))) = uint16(g5)
	if dN == 0 {
		aA = ck
		goto f
	}
	g7 = dN - 1
	g8 = c + g7&-2
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	if 64512 < uint32(ax) {
		dP = ax
		goto az
	}
	if base.I32_extend16_s(ax) < 0 {
		goto dS
	}
	dP = ax | -32768
az:
	g9 = 65535
	if uint32(dP&g9) < uint32(g2&g9) {
		dK = g8
		dL = ax
		dM = ck
		dO = int32(uint32(g7) >> 1)
		ck = dK
		g5 = dL
		g6 = dM
		dN = dO
		goto dR
	}
	aA = ck
	goto f
dS:
	dP = ax ^ -1
	goto az
dQ:
	dV = ay ^ -1
	goto ay
c6:
	d1 = az ^ -1
	goto al
b4:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 64512 < uint32(i) {
		d2 = i
		goto aA
	}
	if base.I32_extend16_s(i) < 0 {
		goto dT
	}
	d2 = i | -32768
aA:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if 64512 < uint32(u) {
		d3 = u
		goto aB
	}
	if base.I32_extend16_s(u) < 0 {
		d3 = u ^ -1
		goto aB
	}
	d3 = u | -32768
aB:
	if uint32(d3&65535) <= uint32(d2&65535) {
		goto dU
	}
	if 64512 < uint32(v) {
		d8 = v
		goto aC
	}
	if base.I32_extend16_s(v) < 0 {
		d8 = v ^ -1
		goto aC
	}
	d8 = v | -32768
aC:
	if 64512 < uint32(i) {
		d9 = i
		goto aD
	}
	if base.I32_extend16_s(i) < 0 {
		d9 = i ^ -1
		goto aD
	}
	d9 = i | -32768
aD:
	if uint32(d8&65535) < uint32(d9&65535) {
		goto dV
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if 64512 < uint32(aD) {
		ea = aD
		goto aE
	}
	if base.I32_extend16_s(aD) < 0 {
		goto dW
	}
	ea = aD | -32768
aE:
	if 64512 < uint32(u) {
		eb = u
		goto aF
	}
	if base.I32_extend16_s(u) < 0 {
		eb = u ^ -1
		goto aF
	}
	eb = u | -32768
aF:
	if uint32(eb&65535) <= uint32(ea&65535) {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aD)
dX:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(u)
j:
	hj = 2
	bF = c + hj
	G = f - hj
	w = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if 64512 < uint32(j) {
		ec = j
		goto aG
	}
	if base.I32_extend16_s(j) < 0 {
		goto dY
	}
	ec = j | -32768
aG:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if 64512 < uint32(w) {
		ed = w
		goto aH
	}
	if base.I32_extend16_s(w) < 0 {
		ed = w ^ -1
		goto aH
	}
	ed = w | -32768
aH:
	if uint32(ed&65535) <= uint32(ec&65535) {
		goto dZ
	}
	if 64512 < uint32(x) {
		ei = x
		goto aI
	}
	if base.I32_extend16_s(x) < 0 {
		ei = x ^ -1
		goto aI
	}
	ei = x | -32768
aI:
	if 64512 < uint32(j) {
		ej = j
		goto aJ
	}
	if base.I32_extend16_s(j) < 0 {
		ej = j ^ -1
		goto aJ
	}
	ej = j | -32768
aJ:
	if uint32(ei&65535) < uint32(ej&65535) {
		goto d0
	}
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(w)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if 64512 < uint32(aG) {
		ek = aG
		goto aK
	}
	if base.I32_extend16_s(aG) < 0 {
		goto d1
	}
	ek = aG | -32768
aK:
	if 64512 < uint32(w) {
		el = w
		goto aL
	}
	if base.I32_extend16_s(w) < 0 {
		el = w ^ -1
		goto aL
	}
	el = w | -32768
aL:
	if uint32(el&65535) <= uint32(ek&65535) {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aG)
d2:
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(w)
k:
	bG = c + 4
	J = f + 2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if 64512 < uint32(k) {
		em = k
		goto aM
	}
	if base.I32_extend16_s(k) < 0 {
		goto d3
	}
	em = k | -32768
aM:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if 64512 < uint32(y) {
		en = y
		goto aN
	}
	if base.I32_extend16_s(y) < 0 {
		en = y ^ -1
		goto aN
	}
	en = y | -32768
aN:
	if uint32(en&65535) <= uint32(em&65535) {
		goto d4
	}
	if 64512 < uint32(z) {
		es = z
		goto aO
	}
	if base.I32_extend16_s(z) < 0 {
		es = z ^ -1
		goto aO
	}
	es = z | -32768
aO:
	if 64512 < uint32(k) {
		et = k
		goto aP
	}
	if base.I32_extend16_s(k) < 0 {
		et = k ^ -1
		goto aP
	}
	et = k | -32768
aP:
	if uint32(es&65535) < uint32(et&65535) {
		goto d5
	}
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(y)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if 64512 < uint32(aJ) {
		eu = aJ
		goto aQ
	}
	if base.I32_extend16_s(aJ) < 0 {
		goto d6
	}
	eu = aJ | -32768
aQ:
	if 64512 < uint32(y) {
		ev = y
		goto aR
	}
	if base.I32_extend16_s(y) < 0 {
		ev = y ^ -1
		goto aR
	}
	ev = y | -32768
aR:
	if uint32(ev&65535) <= uint32(eu&65535) {
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aJ)
d7:
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(y)
l:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 64512 < uint32(l) {
		ew = l
		goto aS
	}
	if base.I32_extend16_s(l) < 0 {
		goto d8
	}
	ew = l | -32768
aS:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if 64512 < uint32(A) {
		ex = A
		goto aT
	}
	if base.I32_extend16_s(A) < 0 {
		ex = A ^ -1
		goto aT
	}
	ex = A | -32768
aT:
	if uint32(ex&65535) <= uint32(ew&65535) {
		goto d9
	}
	if 64512 < uint32(B) {
		eC = B
		goto aU
	}
	if base.I32_extend16_s(B) < 0 {
		eC = B ^ -1
		goto aU
	}
	eC = B | -32768
aU:
	if 64512 < uint32(l) {
		eD = l
		goto aV
	}
	if base.I32_extend16_s(l) < 0 {
		eD = l ^ -1
		goto aV
	}
	eD = l | -32768
aV:
	if uint32(eC&65535) < uint32(eD&65535) {
		goto ea
	}
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if 64512 < uint32(aM) {
		eE = aM
		goto aW
	}
	if base.I32_extend16_s(aM) < 0 {
		goto eb
	}
	eE = aM | -32768
aW:
	if 64512 < uint32(A) {
		eF = A
		goto aX
	}
	if base.I32_extend16_s(A) < 0 {
		eF = A ^ -1
		goto aX
	}
	eF = A | -32768
aX:
	if uint32(eF&65535) <= uint32(eE&65535) {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aM)
ec:
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(A)
m:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(iv)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(iu)
	goto c
dT:
	d2 = i ^ -1
	goto aA
dU:
	if 64512 < uint32(v) {
		d4 = v
		goto aY
	}
	if base.I32_extend16_s(v) < 0 {
		d4 = v ^ -1
		goto aY
	}
	d4 = v | -32768
aY:
	if 64512 < uint32(i) {
		d5 = i
		goto aZ
	}
	if base.I32_extend16_s(i) < 0 {
		d5 = i ^ -1
		goto aZ
	}
	d5 = i | -32768
aZ:
	if uint32(d5&65535) <= uint32(d4&65535) {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(i)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 64512 < uint32(aC) {
		d6 = aC
		goto a0
	}
	if base.I32_extend16_s(aC) < 0 {
		goto ed
	}
	d6 = aC | -32768
a0:
	if 64512 < uint32(aB) {
		d7 = aB
		goto a1
	}
	if base.I32_extend16_s(aB) < 0 {
		d7 = aB ^ -1
		goto a1
	}
	d7 = aB | -32768
a1:
	if uint32(d7&65535) <= uint32(d6&65535) {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aC)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aB)
	goto j
ed:
	d6 = aC ^ -1
	goto a0
dV:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	goto dX
dW:
	ea = aD ^ -1
	goto aE
dY:
	ec = j ^ -1
	goto aG
dZ:
	if 64512 < uint32(x) {
		ee = x
		goto a2
	}
	if base.I32_extend16_s(x) < 0 {
		ee = x ^ -1
		goto a2
	}
	ee = x | -32768
a2:
	if 64512 < uint32(j) {
		ef = j
		goto a3
	}
	if base.I32_extend16_s(j) < 0 {
		ef = j ^ -1
		goto a3
	}
	ef = j | -32768
a3:
	if uint32(ef&65535) <= uint32(ee&65535) {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(j)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if 64512 < uint32(aF) {
		eg = aF
		goto a4
	}
	if base.I32_extend16_s(aF) < 0 {
		goto ee
	}
	eg = aF | -32768
a4:
	if 64512 < uint32(aE) {
		eh = aE
		goto a5
	}
	if base.I32_extend16_s(aE) < 0 {
		eh = aE ^ -1
		goto a5
	}
	eh = aE | -32768
a5:
	if uint32(eh&65535) <= uint32(eg&65535) {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aE)
	goto k
ee:
	eg = aF ^ -1
	goto a4
d0:
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(x)
	goto d2
d1:
	ek = aG ^ -1
	goto aK
d3:
	em = k ^ -1
	goto aM
d4:
	if 64512 < uint32(z) {
		eo = z
		goto a6
	}
	if base.I32_extend16_s(z) < 0 {
		eo = z ^ -1
		goto a6
	}
	eo = z | -32768
a6:
	if 64512 < uint32(k) {
		ep = k
		goto a7
	}
	if base.I32_extend16_s(k) < 0 {
		ep = k ^ -1
		goto a7
	}
	ep = k | -32768
a7:
	if uint32(ep&65535) <= uint32(eo&65535) {
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(k)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if 64512 < uint32(aI) {
		eq = aI
		goto a8
	}
	if base.I32_extend16_s(aI) < 0 {
		goto ef
	}
	eq = aI | -32768
a8:
	if 64512 < uint32(aH) {
		er = aH
		goto a9
	}
	if base.I32_extend16_s(aH) < 0 {
		er = aH ^ -1
		goto a9
	}
	er = aH | -32768
a9:
	if uint32(er&65535) <= uint32(eq&65535) {
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aH)
	goto l
ef:
	eq = aI ^ -1
	goto a8
d5:
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(z)
	goto d7
d6:
	eu = aJ ^ -1
	goto aQ
d8:
	ew = l ^ -1
	goto aS
d9:
	if 64512 < uint32(B) {
		ey = B
		goto ba
	}
	if base.I32_extend16_s(B) < 0 {
		ey = B ^ -1
		goto ba
	}
	ey = B | -32768
ba:
	if 64512 < uint32(l) {
		ez = l
		goto bb
	}
	if base.I32_extend16_s(l) < 0 {
		ez = l ^ -1
		goto bb
	}
	ez = l | -32768
bb:
	if uint32(ez&65535) <= uint32(ey&65535) {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(l)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 64512 < uint32(aL) {
		eA = aL
		goto bc
	}
	if base.I32_extend16_s(aL) < 0 {
		goto eg
	}
	eA = aL | -32768
bc:
	if 64512 < uint32(aK) {
		eB = aK
		goto bd
	}
	if base.I32_extend16_s(aK) < 0 {
		eB = aK ^ -1
		goto bd
	}
	eB = aK | -32768
bd:
	if uint32(eB&65535) <= uint32(eA&65535) {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aK)
	goto m
eg:
	eA = aL ^ -1
	goto bc
ea:
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(B)
	goto ec
eb:
	eE = aM ^ -1
	goto aW
b5:
	eG = n ^ -1
	goto u
b6:
	if 64512 < uint32(D) {
		eI = D
		goto be
	}
	if base.I32_extend16_s(D) < 0 {
		eI = D ^ -1
		goto be
	}
	eI = D | -32768
be:
	if 64512 < uint32(n) {
		eJ = n
		goto bf
	}
	if base.I32_extend16_s(n) < 0 {
		eJ = n ^ -1
		goto bf
	}
	eJ = n | -32768
bf:
	if uint32(eJ&65535) <= uint32(eI&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(n)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 64512 < uint32(aO) {
		eK = aO
		goto bg
	}
	if base.I32_extend16_s(aO) < 0 {
		goto eh
	}
	eK = aO | -32768
bg:
	if 64512 < uint32(aN) {
		eL = aN
		goto bh
	}
	if base.I32_extend16_s(aN) < 0 {
		eL = aN ^ -1
		goto bh
	}
	eL = aN | -32768
bh:
	if uint32(eL&65535) <= uint32(eK&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aO)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aN)
	goto c
eh:
	eK = aO ^ -1
	goto bg
b7:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	goto b9
b8:
	eO = aP ^ -1
	goto y
bi:
	ct = fq
	U = h0
	bZ = aX
	V = cq
	b0 = aY
	b1 = 0
	goto o
ei:
	hY = e
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = hY - 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	if 64512 < uint32(bY) {
		fA = bY
		goto bj
	}
	if base.I32_extend16_s(bY) < 0 {
		goto ek
	}
	fA = bY | -32768
bj:
	hZ = 65535
	if uint32(aY&hZ) <= uint32(fA&hZ) {
		hY = fz
		goto ej
	}
	h0 = fz
	goto bi
bk:
	cs = e
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cs) <= uint32(cr) {
		ct = ft
		U = cs
		bZ = fu
		V = cr
		b0 = fv
		b1 = fw
		goto o
	}
	fx = cs - 2
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(fx))))
	if 64512 < uint32(bX) {
		fy = bX
		goto bl
	}
	if base.I32_extend16_s(bX) < 0 {
		goto em
	}
	fy = bX | -32768
bl:
	if uint32(hX&65535) <= uint32(fy&65535) {
		cs = fx
		goto el
	}
	ct = ft
	U = fx
	bZ = fu
	V = cr
	b0 = fv
	b1 = fw
	goto o
A:
	fl = base.I32_extend16_s(d)
	iA = base.B2i32(0 <= fl)
	if 0 <= fl {
		goto en
	}
	hR = c
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = hR + 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	if 64512 < uint32(a0) {
		fp = a0
		goto bm
	}
	if base.I32_extend16_s(a0) < 0 {
		goto ep
	}
	fp = a0 | -32768
bm:
	hS = 65535
	if uint32(fp&hS) < uint32(aY&hS) {
		hR = fo
		goto eo
	}
	fq = a0
	cq = fo
eq:
	if cq-2 != c {
		goto er
	}
	hV = 0
	if fl < hV {
		goto es
	}
	hW = aX
et:
	ft = fq
	fu = aX
	cr = cq
	fv = aY
	fw = hV
	hX = hW
	goto bk
b:
	if uint32(o) < uint32(e) {
		goto eu
	}
	co = e
ev:
	if uint32(o) < uint32(co) {
		goto ew
	}
	fj = o
ex:
	fk = fj - 2
	if fk != c {
		goto ey
	}
ez:
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(d)
	c = fj
	ba = bH
	bb = 0
	goto n
eA:
	aS = c + 2
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aS) {
		o = aS
		goto b
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if 64512 < uint32(bS) {
		e7 = bS
		goto bn
	}
	if base.I32_extend16_s(bS) < 0 {
		goto eC
	}
	e7 = bS | -32768
bn:
	hA = 65535
	if uint32(e7&hA) <= uint32(bK&hA) {
		aS = aS + 2
		goto eB
	}
	o = aS
	goto b
eD:
	if 64513 <= uint32(d) {
		goto eE
	}
	if 0 <= base.I32_extend16_s(d) {
		goto eF
	}
	hy = c
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = hy + 2
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if 64512 < uint32(bR) {
		e6 = bR
		goto bo
	}
	if base.I32_extend16_s(bR) < 0 {
		goto eH
	}
	e6 = bR | -32768
bo:
	hz = 65535
	if uint32(e6&hz) <= uint32(bL&hz) {
		hy = e5
		goto eG
	}
	o = e5
	goto b
eI:
	eU = d
	eV = d ^ -1
	goto cb
ca:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if 64512 < uint32(bI) {
		cn = bI
		goto bp
	}
	if base.I32_extend16_s(bI) < 0 {
		goto eJ
	}
	cn = bI | -32768
bp:
	iw = base.B2i32(64512 < uint32(d))
	if iw == 0 {
		goto eK
	}
	if uint32(cn&65535) < uint32(d) {
		goto eI
	}
	ho = d
eL:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if 64512 < uint32(bJ) {
		eR = bJ
		goto bq
	}
	if base.I32_extend16_s(bJ) < 0 {
		goto eM
	}
	eR = bJ | -32768
bq:
	bK = d | -32768
	bL = d ^ -1
	hp = 65535
	if uint32(ho&hp) < uint32(eR&hp) {
		goto eD
	}
	if 64513 <= uint32(d) {
		goto eN
	}
	if 0 <= base.I32_extend16_s(d) {
		goto eA
	}
	aR = c + 2
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aR) {
		o = aR
		goto b
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if 64512 < uint32(bN) {
		eT = bN
		goto br
	}
	if base.I32_extend16_s(bN) < 0 {
		goto eP
	}
	eT = bN | -32768
br:
	hq = 65535
	if uint32(eT&hq) <= uint32(bL&hq) {
		aR = aR + 2
		goto eO
	}
	o = aR
	goto b
eJ:
	cn = bI ^ -1
	goto bp
eK:
	hm = d ^ -1
	hn = d | -32768
	if base.I32_extend16_s(d) < 0 {
		goto eQ
	}
	eQ = hn
eR:
	if uint32(eQ&65535) <= uint32(cn&65535) {
		ho = eQ
		goto eL
	}
	aX = hn
	aY = hm
	goto A
eQ:
	eQ = hm
	goto eR
eM:
	eR = bJ ^ -1
	goto bq
eN:
	aQ = c + 2
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aQ) {
		o = aQ
		goto b
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if 64512 < uint32(bM) {
		eS = bM
		goto bs
	}
	if base.I32_extend16_s(bM) < 0 {
		goto eT
	}
	eS = bM | -32768
bs:
	if uint32(eS&65535) <= uint32(d) {
		aQ = aQ + 2
		goto eS
	}
	o = aQ
	goto b
eT:
	eS = bM ^ -1
	goto bs
eP:
	eT = bN ^ -1
	goto br
cd:
	eX = T ^ -1
	goto B
ce:
	ft = T
	fu = eU
	cr = ht
	fv = eV
	fw = 1
	hX = d
	goto bk
cg:
	e0 = bO ^ -1
	goto C
eE:
	hv = c
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = hv + 2
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	if 64512 < uint32(bP) {
		e2 = bP
		goto bt
	}
	if base.I32_extend16_s(bP) < 0 {
		goto eV
	}
	e2 = bP | -32768
bt:
	if uint32(e2&65535) <= uint32(d) {
		hv = e1
		goto eU
	}
	o = e1
	goto b
eV:
	e2 = bP ^ -1
	goto bt
eF:
	hw = c
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = hw + 2
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if 64512 < uint32(bQ) {
		e4 = bQ
		goto bu
	}
	if base.I32_extend16_s(bQ) < 0 {
		goto eX
	}
	e4 = bQ | -32768
bu:
	hx = 65535
	if uint32(e4&hx) <= uint32(bK&hx) {
		hw = e3
		goto eW
	}
	o = e3
	goto b
eX:
	e4 = bQ ^ -1
	goto bu
eH:
	e6 = bR ^ -1
	goto bo
eC:
	e7 = bS ^ -1
	goto bn
eu:
	if base.I32_extend16_s(d) < 0 {
		goto eY
	}
	hB = bK
eZ:
	if 64512 < uint32(d) {
		goto e0
	}
	hC = hB
e1:
	hD = e
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = hD - 2
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if 64512 < uint32(bT) {
		e9 = bT
		goto bv
	}
	if base.I32_extend16_s(bT) < 0 {
		goto e3
	}
	e9 = bT | -32768
bv:
	if uint32(hC&65535) < uint32(e9&65535) {
		hD = e8
		goto e2
	}
	co = e8
	goto ev
eY:
	hB = bL
	goto eZ
e0:
	hC = d
	goto e1
e3:
	e9 = bT ^ -1
	goto bv
ew:
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	hE = base.I32_extend16_s(d)
	if hE < 0 {
		goto e4
	}
	hF = bK
e5:
	if 64512 < uint32(d) {
		goto e6
	}
	hG = hF
e7:
	bU = o
	hH = ix
	hI = iy
	fa = co
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(hH)
	*(*uint16)(unsafe.Add(a, uint32(fa))) = uint16(hI)
	if 64513 <= uint32(d) {
		goto e9
	}
	if 0 <= hE {
		goto fa
	}
	hM = bU
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = hM + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
	if 64512 < uint32(aV) {
		fg = aV
		goto bw
	}
	if base.I32_extend16_s(aV) < 0 {
		goto fc
	}
	fg = aV | -32768
bw:
	hN = 65535
	if uint32(fg&hN) <= uint32(bL&hN) {
		hM = ff
		goto fb
	}
	bV = ff
	fh = aV
bx:
	hO = fa
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = hO - 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if 64512 < uint32(aW) {
		fi = aW
		goto by
	}
	if base.I32_extend16_s(aW) < 0 {
		goto fe
	}
	fi = aW | -32768
by:
	if uint32(hG&65535) < uint32(fi&65535) {
		hO = cp
		goto fd
	}
	if uint32(bV) < uint32(cp) {
		bU = bV
		hH = aW
		hI = fh
		fa = cp
		goto e8
	}
	fj = bV
	goto ex
e4:
	hF = bL
	goto e5
e6:
	hG = d
	goto e7
e9:
	hJ = bU
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = hJ + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if 64512 < uint32(aT) {
		fc = aT
		goto bz
	}
	if base.I32_extend16_s(aT) < 0 {
		goto fg
	}
	fc = aT | -32768
bz:
	if uint32(fc&65535) <= uint32(d) {
		hJ = fb
		goto ff
	}
	bV = fb
	fh = aT
	goto bx
fg:
	fc = aT ^ -1
	goto bz
fa:
	hK = bU
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = hK + 2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	if 64512 < uint32(aU) {
		fe = aU
		goto bA
	}
	if base.I32_extend16_s(aU) < 0 {
		goto fi
	}
	fe = aU | -32768
bA:
	hL = 65535
	if uint32(fe&hL) <= uint32(bK&hL) {
		hK = fd
		goto fh
	}
	bV = fd
	fh = aU
	goto bx
fi:
	fe = aU ^ -1
	goto bA
fc:
	fg = aV ^ -1
	goto bw
fe:
	fi = aW ^ -1
	goto by
ey:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(iz)
	goto ez
en:
	hP = c
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = hP + 2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	if 64512 < uint32(aZ) {
		fn = aZ
		goto bB
	}
	if base.I32_extend16_s(aZ) < 0 {
		goto fk
	}
	fn = aZ | -32768
bB:
	hQ = 65535
	if uint32(fn&hQ) < uint32(aX&hQ) {
		hP = fm
		goto fj
	}
	fq = aZ
	cq = fm
	goto eq
fk:
	fn = aZ ^ -1
	goto bB
ep:
	fp = a0 ^ -1
	goto bm
er:
	if iA == 0 {
		goto ei
	}
	hT = e
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = hT - 2
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	if 64512 < uint32(bW) {
		fs = bW
		goto bC
	}
	if base.I32_extend16_s(bW) < 0 {
		goto fm
	}
	fs = bW | -32768
bC:
	hU = 65535
	if uint32(aX&hU) <= uint32(fs&hU) {
		hT = fr
		goto fl
	}
	h0 = fr
	goto bi
fm:
	fs = bW ^ -1
	goto bC
es:
	hW = aY
	goto et
em:
	fy = bX ^ -1
	goto bl
ek:
	fA = bY ^ -1
	goto bj
ch:
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	h1 = base.I32_extend16_s(d)
	if h1 < 0 {
		goto fn
	}
	h2 = bZ
fo:
	if b1 != 0 {
		goto fp
	}
	h3 = h2
fq:
	b2 = V
	h4 = iB
	h5 = ct
	fB = U
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(h4)
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(h5)
	if b1 != 0 {
		goto fs
	}
	if 0 <= h1 {
		goto ft
	}
	h9 = b2
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = h9 + 2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	if 64512 < uint32(a3) {
		fH = a3
		goto bD
	}
	if base.I32_extend16_s(a3) < 0 {
		goto fv
	}
	fH = a3 | -32768
bD:
	ia = 65535
	if uint32(fH&ia) < uint32(b0&ia) {
		h9 = fG
		goto fu
	}
	b3 = fG
	fI = a3
bE:
	ib = fB
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = ib - 2
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if 64512 < uint32(a4) {
		fJ = a4
		goto bF
	}
	if base.I32_extend16_s(a4) < 0 {
		goto fx
	}
	fJ = a4 | -32768
bF:
	if uint32(h3&65535) <= uint32(fJ&65535) {
		ib = cu
		goto fw
	}
	if uint32(b3) < uint32(cu) {
		b2 = b3
		h4 = a4
		h5 = fI
		fB = cu
		goto fr
	}
	b4 = b3
	goto ci
fn:
	h2 = b0
	goto fo
fp:
	h3 = d
	goto fq
fs:
	h6 = b2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = h6 + 2
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(fC))))
	if 64512 < uint32(a1) {
		fD = a1
		goto bG
	}
	if base.I32_extend16_s(a1) < 0 {
		goto fz
	}
	fD = a1 | -32768
bG:
	if uint32(fD&65535) < uint32(d) {
		h6 = fC
		goto fy
	}
	b3 = fC
	fI = a1
	goto bE
fz:
	fD = a1 ^ -1
	goto bG
ft:
	h7 = b2
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = h7 + 2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	if 64512 < uint32(a2) {
		fF = a2
		goto bH
	}
	if base.I32_extend16_s(a2) < 0 {
		goto fB
	}
	fF = a2 | -32768
bH:
	h8 = 65535
	if uint32(fF&h8) < uint32(bZ&h8) {
		h7 = fE
		goto fA
	}
	b3 = fE
	fI = a2
	goto bE
fB:
	fF = a2 ^ -1
	goto bH
fv:
	fH = a3 ^ -1
	goto bD
fx:
	fJ = a4 ^ -1
	goto bF
cj:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(iC)
	goto ck
cl:
	m.StepsLeft = b - 1
	ic = Fn6395(m, c, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iD = Fn6395(m, b4, e)
	a = m.M
	b = m.StepsLeft
	if iD != 0 {
		goto fC
	}
	if ic != 0 {
		c = b4
		ba = bH
		goto n
	}
	goto cm
fC:
	if ic == 0 {
		fT = c
		e = a5
		fU = bH
		fV = bb
		goto bM
	}
	goto a
bZ:
	fN = H ^ -1
	goto s
b0:
	fO = P ^ -1
	goto t
b1:
	if 64513 <= uint32(H) {
		goto fD
	}
	if base.I32_extend16_s(H) < 0 {
		goto fE
	}
	cx = a6
	ik = P
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(ik)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(cx-4))))
	if 64512 < uint32(a9) {
		fR = a9
		goto bI
	}
	if base.I32_extend16_s(a9) < 0 {
		goto fG
	}
	fR = a9 | -32768
bI:
	il = cx - 2
	if uint32((H|-32768)&65535) < uint32(fR&65535) {
		cx = il
		ik = a9
		goto fF
	}
	fS = il
bJ:
	*(*uint16)(unsafe.Add(a, uint32(fS))) = uint16(H)
	goto b2
fD:
	cv = a6
	ie = P
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(ie)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(cv-4))))
	if 64512 < uint32(a7) {
		fP = a7
		goto bK
	}
	if base.I32_extend16_s(a7) < 0 {
		goto fI
	}
	fP = a7 | -32768
bK:
	ig = cv - 2
	if uint32(H) < uint32(fP&65535) {
		cv = ig
		ie = a7
		goto fH
	}
	fS = ig
	goto bJ
fI:
	fP = a7 ^ -1
	goto bK
fE:
	cw = a6
	ih = P
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(ih)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(cw-4))))
	if 64512 < uint32(a8) {
		fQ = a8
		goto bL
	}
	if base.I32_extend16_s(a8) < 0 {
		goto fK
	}
	fQ = a8 | -32768
bL:
	ii = cw - 2
	ij = 65535
	if uint32((H^-1)&ij) < uint32(fQ&ij) {
		cw = ii
		ih = a8
		goto fJ
	}
	fS = ii
	goto bJ
fK:
	fQ = a8 ^ -1
	goto bL
fG:
	fR = a9 ^ -1
	goto bI
}
func Fn6433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d3, jY, c, d4, aV, g, d5, jZ, j0, d6, j1, ai, j2, aC, d7, d8 int32
	var aW, d9, aX, bL, ea, eb, bM, j3, ec, ed, ee, ef, bN, bO, aY, j4 int32
	var eg, eh, ei, ej, ek, v, bP, j5, j6, j7, j8, el, j9, ka, kb, kc int32
	var kd, em, ke, en, eo, ep, kf, kg, eq, kh, er, es, bQ, bR, ki, x int32
	var kj, et, bS, eu, ev, ew, bT, kk, kl, ex, km, kn, ey, ko, kp, kq int32
	var kr, ez, bU, ks, kt, ku, eA, kv, d, bV, kw, eB, kx, ky, aD, kz int32
	var bW, aE, kA, bX, eC, kB, eD, eE, kC, kD, kE, k, Q, aF, kF, eF int32
	var kG, bY, eG, eH, kH, kI, bZ, kJ, aG, kK, kL, kM, aZ, eI, eJ, kN int32
	var eK, kO, y, eL, eM, eN, kP, kQ, kR, eO, b0, kS, eP, eQ, eR, kT int32
	var kU, kV, eS, kW, eT, eU, kX, kY, kZ, k0, F, k1, k2, k3, k4, k5 int32
	var eV, eW, k6, eX, k7, eY, b1, eZ, aj, k8, k9, la, lb, lc, b2, e0 int32
	var ld, le, lf, aH, lg, b3, aI, lh, b4, e1, li, e2, e3, lj, lk, ll int32
	var l, R, a0, lm, e4, ln, b5, b6, e5, e6, lo, lp, b7, lq, aJ, lr int32
	var ls, lt, a1, e7, e8, lu, e9, lv, z, fa, fb, fc, lw, lx, ly, fd int32
	var b8, lz, fe, ff, fg, lA, lB, lC, fh, lD, fi, fj, lE, lF, lG, lH int32
	var G, lI, lJ, lK, lL, lM, fk, fl, lN, fm, lO, fn, b9, fo, ak, lP int32
	var lQ, lR, lS, lT, ca, fp, lU, lV, lW, H, fq, fr, cb, fs, ft, fu int32
	var fv, fw, lX, fx, fy, lY, fz, lZ, cc, fA, fB, a2, fC, fD, fE, fF int32
	var fG, fH, l3, fI, l4, fJ, l5, e, i, fK, S, aK, l6, cd, fL, l7 int32
	var fM, fN, l8, fO, al, l9, ce, fP, fQ, ma, mb, fR, mc, a3, T, a4 int32
	var fS, md, fT, me, mf, fU, fV, fW, fX, mg, am, mh, U, aL, mi, cf int32
	var fY, mj, fZ, f0, mk, f1, an, ml, cg, f2, f3, mm, mn, f4, mo, a5 int32
	var V, a6, f5, mp, f6, mq, mr, f7, f8, f9, ga, ms, ao, mt, aM, gb int32
	var mu, mv, ch, ap, mw, gc, gd, mx, ge, gf, my, gg, gh, gi, a7, gj int32
	var ci, mz, mA, mB, mC, mD, mE, mF, mG, a8, cj, ck, mH, gk, mI, gl int32
	var cl, aN, gm, mJ, gn, gp, a9, ba, bb, bc, bd, aO, be, mK, mL, cm int32
	var mM, cn, gq, co, mN, cp, gr, gs, gt, A, mO, W, aP, mP, cq, gu int32
	var mQ, gv, gw, mR, gx, aq, mS, cr, gy, gz, mT, mU, gA, mV, bf, X int32
	var bg, gB, mW, gC, mX, mY, gD, gE, gF, gG, mZ, t, cs, gH, m0, gI int32
	var m1, ct, cu, gJ, gK, bh, m2, m3, r, m4, s, gL, gM, m5, gN, m6 int32
	var gO, cv, cw, gP, cx, gQ, gR, m7, m8, gS, gT, gU, gV, gW, cy, gX int32
	var gY, bi, gZ, g0, bj, cz, g1, g2, cA, g3, g4, g5, cB, g6, cC, cD int32
	var cE, m9, g7, g8, g9, ha, hb, na, hc, hd, nb, nc, he, nd, hf, ne int32
	var hg, nf, ng, nh, ni, nj, cF, hh, nk, nl, nm, cG, nn, no, h, Y int32
	var hi, np, Z, bk, cH, hj, bl, aQ, hk, cI, cJ, hl, hm, hn, cK, cL int32
	var ho, hp, bm, nq, hq, cM, nr, hr, hs, ht, ns, nt, nu, hu, nv, hv int32
	var nw, nx, ny, nz, nA, cN, hw, nB, nC, nD, cO, nE, nF, nG, nH, nI int32
	var B, nJ, nK, nL, nM, hx, hy, nN, hz, hA, cP, C, nO, nP, cQ, nQ int32
	var nR, nS, hB, hC, nT, cR, nU, nV, nW, hD, bn, nX, hE, cS, hF, cT int32
	var hG, cU, hH, nY, hI, hJ, hK, hL, w, nZ, I, n0, n1, n2, n3, n4 int32
	var n5, n6, hM, n7, n8, n9, oa, ob, cV, oc, od, J, oe, of, og, oh int32
	var oi, cW, hN, oj, ok, hO, D, ol, K, cX, om, hP, on, bo, oo, cY int32
	var hQ, cZ, ar, op, oq, as, or, hR, hS, c0, hT, hU, hV, hW, hX, os int32
	var hY, hZ, ot, h0, ou, c1, h1, h2, bp, h3, h4, h5, h6, h7, h8, ov int32
	var h9, ia, ow, ib, ox, c2, ic, c3, oy, id, oz, oA, ie, oB, n, aR int32
	var c4, oC, ig, oD, oE, oF, oG, oH, oI, oJ, bq, ih, c5, oK, ii, br int32
	var ij, bs, ik, L, c6, oL, oM, il, oN, oO, im, oP, oQ, in, oR, oS int32
	var bt, j, aa, ab, c7, c8, oT, io, ip, bu, bv, iq, ir, is, it, iu int32
	var iv, c9, iw, ix, at, da, bw, oU, iy, oV, iz, oW, oX, db, dc, iA int32
	var dd, de, iB, oY, iC, iD, df, dg, dh, iE, oZ, o0, iF, bx, o1, iG int32
	var o2, o, aS, by, iH, o3, iI, o4, o5, o6, o7, o8, o9, pa, bz, iJ int32
	var pb, di, pc, iK, bA, iL, iM, bB, N, dj, pd, pe, iN, pf, pg, iO int32
	var ph, pi, iP, pj, pk, bC, au, dk, bD, bE, dl, dm, pl, iQ, dn, do int32
	var dp, iR, pm, pn, iS, po, iT, pp, av, pq, u, aT, f, aw, pr, ps int32
	var iU, pt, p, dq, aU, E, pu, pv, pw, px, iV, iW, py, iX, iY, dr int32
	var ds, iZ, bF, dt, i0, i1, ax, du, i2, ac, i3, i4, O, pz, pA, pB int32
	var pC, i5, i6, pD, i7, i8, dv, pE, bG, i9, ad, ay, pF, ja, pG, jb int32
	var dw, pH, jc, pI, pJ, jd, je, q, dx, az, jf, jg, dy, jh, dz, ji int32
	var jj, dA, pK, pL, jk, jl, dB, dC, jm, dD, jn, jo, pM, dE, ae, dF int32
	var dG, dH, jp, jq, dI, pN, jr, bH, dJ, dK, pO, aA, dL, aB, js, jt int32
	var pP, pQ, ju, jv, dM, dN, jw, dO, jx, jy, jz, dP, jA, jB, jC, dQ int32
	var jD, dR, dS, jE, pR, pS, pT, jF, jG, pU, pV, jH, jI, dT, jJ, jK int32
	var jL, pW, jM, jN, dU, dV, jO, dW, jP, jQ, jR, dX, jS, jT, jU, dY int32
	var jV, dZ, d0, jW, pX, P, af, ag, pY, ah int32
	var pZ, p0, jX, p1, p2, p3, d1, d2, p4, p5, bI, bJ, p6, bK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ks, kw, k1, k2, k3, le, lI, lJ, lK, lV, nn, nE, nJ, nK, nL, nX
	_, _, _, _, _, _, _, _, _ = n7, oc, ok, pu, pv, pw, pz, pA, pB
	d3 = 0
	jY = m.G0
	c = jY - 80
	m.G0 = c
	d4 = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	d5 = g & -1048576
	jZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if jZ == d3 {
		goto aF
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	d6 = j0 & -4
aG:
	j1 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if aV == j1 {
		ah = d4
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai&8 != 0 {
		goto aH
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aV)+1788))
	if j2 == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aV)+1784))
	d7 = -2
	d8 = g * -480352335
	if uint32(d8) <= 1 {
		goto aI
	}
	aW = d8 & d7
aJ:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1776)))
	aX = int32(uint32(aW) >> (uint(d9) % 32))
	bL = *(*int32)(unsafe.Add(a, uint32(aC+aX<<2)))
	if bL == 0 {
		goto q
	}
	ea = 32 - d9
	if aC != 0 {
		goto aK
	}
	eb = 0
aL:
	bM = aC + eb<<2
	if aW == bL&-2 {
		goto aM
	}
aN:
	ec = -1
	ed = int32(int64(ec<<(uint(ea)%32)) ^ int64(ec))
	ee = ed & (aX + 1)
	ef = *(*int32)(unsafe.Add(a, uint32(aC+ee<<2)))
	if ef == 0 {
		goto q
	}
	bN = ef
	bO = 2
	aY = ee
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == bN&-2 {
		goto aP
	}
aQ:
	eg = ed & (bO + aY)
	eh = *(*int32)(unsafe.Add(a, uint32(aC+eg<<2)))
	if eh != 0 {
		bN = eh
		bO = bO + 1
		aY = eg
		goto aO
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai&16 != 0 {
		goto aR
	}
	ie = 0
	if ai&1024 != 0 {
		goto aS
	}
	iG = 0
	o2 = m.G0
	o = o2 - 48
	m.G0 = o
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l1 != 0 {
		goto aT
	}
	if aS < 0 {
		av = iG
		goto r
	}
	m.StepsLeft = b - 1
	pb = Fn1061(m, aS<<1)
	a = m.M
	b = m.StepsLeft
	di = pb
aU:
	if di == 0 {
		goto aV
	}
	pc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = pc
	bA = di
aW:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 34359738368
	iL = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = iL
	iM = bA + iK<<1
	bB = 0
	N = g
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if dj&16 == 0 {
		goto aX
	}
	pk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dj&64 != 0 {
		goto aY
	}
	bC = pk
aZ:
	au = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dk = au << 1
	bD = iM - dk
	if dj&1024 == 0 {
		goto a0
	}
	if bC != 0 {
		goto a1
	}
	bE = 1
a2:
	if uint32(au) <= 15 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn316(m, bE, au, bD, au)
	a = m.M
	b = m.StepsLeft
s:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dn != 0 {
		goto a4
	}
	do = bA
	dp = 0
a5:
	iR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if iL != iR {
		goto a6
	}
a7:
	if dp == 0 {
		av = do
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
	av = do
r:
	m.G0 = o + 48
	if av == 0 {
		ah = ie
		goto i
	}
	m.StepsLeft = b - 1
	pq = Fn5973(m, l1, av, d)
	a = m.M
	b = m.StepsLeft
	u = pq
b:
	if u != 0 {
		aT = u
		goto S
	}
	ah = 0
i:
	m.G0 = c + 80
	m.StepsLeft = b
	return ah
aF:
	d6 = d5 + 32
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3402(m, l1, g)
	a = m.M
	b = m.StepsLeft
	ah = d4
	goto i
T:
	ah = 1
	goto i
aI:
	aW = d7
	goto aJ
aK:
	eb = int32(1) << (uint(ea) % 32)
	goto aL
U:
	if uint32(ei) < 2 {
		goto q
	}
	ek = bM + ej<<3
	v = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if v == 0 {
		goto m
	}
	bP = v & -1048576
	j5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if j5 != 0 {
		goto m
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	j7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j6)+8))))
	if j7 != 0 {
		goto a8
	}
	em = bP - -64
	ke = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(em+int32(uint32(v)>>6)&16380-256)))))
	en = int32(uint32(v) >> 3)
	if int32(uint32(ke)>>(uint(en)%32))&1 != 0 {
		goto m
	}
	eo = 1
	ep = en&131071 + eo
	kf = 0
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(em+int32(uint32(ep)>>3)&32764-256)))))
	if int32(uint32(kg)>>(uint(ep)%32))&eo == kf {
		goto m
	}
	eq = 7
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	er = *(*int32)(unsafe.Add(a, uint32(kh<<2)+uint32(_consts[23])))
	if uint32(eq) <= uint32(er) {
		goto a9
	}
	es = er
ba:
	bQ = v | es
	bR = 0
	ki = m.G0
	x = ki - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bR)
	kj = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kj+172)))
	if et != 0 {
		goto bb
	}
	ew = bR
bc:
	bT = bQ & -1048576
	kk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if kk == 0 {
		goto bd
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bQ&-8-8)))
	ex = kl & -4
be:
	km = *(*int32)(unsafe.Add(a, uint32(ex)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+12))
	if kn != 1 {
		goto bf
	}
	ez = ew
bg:
	if ez == 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bU == 0 {
		goto V
	}
	ks = 8
	kt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)+8))))
	ku = kt - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bU)+8)), uint32(ku))
V:
	m.G0 = x + 16
m:
	kv = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = kv
	goto T
aM:
	j3 = *(*int32)(unsafe.Add(a, uint32(bM+aX<<3)))
	if j3 == g {
		ei = bL
		ej = aX
		goto U
	}
	goto aN
aP:
	j4 = *(*int32)(unsafe.Add(a, uint32(bM+aY<<3)))
	if j4 == g {
		ei = bN
		ej = aY
		goto U
	}
	goto aQ
a8:
	j8 = 0
	el = v & -1048576
	j9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(el|int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(j9)>>(uint(int32(uint32(v)>>3))%32))&1 == j8 {
		goto bh
	}
bi:
	goto m
bh:
	ka = *(*int32)(unsafe.Add(a, uint32(el)+32))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc<<2)+uint32(_consts[23])))
	m.StepsLeft = b - 1
	Fn3508(m, kb, v, kd)
	a = m.M
	b = m.StepsLeft
	goto bi
a9:
	es = eq
	goto ba
bb:
	bS = *(*int32)(unsafe.Add(a, uint32(et)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bS
	if bS != 0 {
		goto bj
	}
bk:
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(ev)
	ew = ev
	goto bc
bj:
	eu = 0
	m.StepsLeft = b - 1
	Fn1154(m, bS, 8495374, eu, x+8, 31, eu)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	eA = 0
	m.StepsLeft = b - 1
	Fn10874(m, eA, eA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	ex = bT + 32
	goto be
bf:
	ey = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(ey)+3444))
	if ko == 0 {
		goto bl
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ey)+3440))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.StepsLeft = b - 1
	Fn3524(m, kq, bQ)
	a = m.M
	b = m.StepsLeft
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	ez = kr
	goto bg
S:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	pr = *(*int32)(unsafe.Add(a, uint32(aw&-1048576)))
	if pr == 0 {
		goto bm
	}
bn:
	iU = *(*int32)(unsafe.Add(a, uint32(f)+1808))
	pt = *(*int32)(unsafe.Add(a, uint32(f)+1812))
	if iU == pt {
		goto bo
	}
	jc = iU
bp:
	pI = *(*int32)(unsafe.Add(a, uint32(f)+1804))
	*(*int32)(unsafe.Add(a, uint32(pI+jc<<2))) = aw
	pJ = *(*int32)(unsafe.Add(a, uint32(f)+1808))
	*(*int32)(unsafe.Add(a, uint32(f)+1808)) = pJ + 1
bq:
	jd = -2
	je = aw * -480352335
	if uint32(je) <= 1 {
		goto br
	}
	q = je & jd
bs:
	dx = 0
	az = *(*int32)(unsafe.Add(a, uint32(f)+1784))
	if az == dx {
		goto bt
	}
	jX = *(*int64)(unsafe.Add(a, uint32(f)+1776))
	jg = base.I32_wrap_i64(jX) & 255
	dy = int32(uint32(q) >> (uint(jg) % 32))
	jh = 2
	dz = az + dy<<(uint(jh)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dz
	ji = 32 - jg
	jj = az + int32(1)<<(uint(ji)%32)<<(uint(jh)%32) + dy<<3
	*(*int32)(unsafe.Add(a, uint32(c))) = jj
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if dA == 0 {
		goto bu
	}
	if dA&-2 != q {
		goto W
	}
	pK = *(*int32)(unsafe.Add(a, uint32(jj)))
	if pK != aw {
		goto W
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(c)))
	bH = az
	bK = p2
X:
	dJ = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	dK = base.I32_wrap_i64(bK)
	if dK == 0 {
		aA = dx
		dL = bH
		aB = dJ
		goto Y
	}
	pO = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 2 <= uint32(pO) {
		goto bv
	}
	aA = dK
	dL = bH
	aB = dJ
Y:
	if q == 0 {
		goto t
	}
	js = f + 1768
	if aA == 0 {
		goto bw
	}
	pS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if pS == 1 {
		goto bx
	}
	jG = *(*int32)(unsafe.Add(a, uint32(f)+1792))
	pU = *(*int32)(unsafe.Add(a, uint32(f)+1788))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1776)))
	jH = 32 - pV
	jI = int32(1) << (uint(jH) % 32)
	if dL != 0 {
		goto by
	}
	dT = 0
bz:
	if uint32(jG+pU) < uint32(int32(uint32(dT*3)>>2)) {
		P = aA
		af = q
		ag = aB
		goto j
	}
	jJ = 2
	if uint32(jG) < uint32(int32(uint32(dT)>>(uint(jJ)%32))) {
		goto bA
	}
	jK = jI
bB:
	jL = 1
	m.StepsLeft = b - 1
	pW = Fn3869(m, js, jK, jL)
	a = m.M
	b = m.StepsLeft
	switch pW - jL {
	case 0:
		goto bC
	case 1:
		goto t
	default:
		P = aA
		af = q
		ag = aB
	}
j:
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	pY = *(*int32)(unsafe.Add(a, uint32(f)+1788))
	*(*int32)(unsafe.Add(a, uint32(f)+1788)) = pY + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	goto T
aR:
	if ai&4096 != 0 {
		goto bE
	}
	lW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai&64 != 0 {
		goto bF
	}
	H = lW
bG:
	if ai&1024 != 0 {
		goto bH
	}
	if uint32(d) <= 2 {
		goto bI
	}
	if uint32(d) < 1073741823 {
		goto c
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	fI = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = l3 + fI
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, 0, fI)
	a = m.M
	b = m.StepsLeft
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = l4 - 1
	hQ = 0
bJ:
	cZ = hQ
bK:
	if cZ != 0 {
		aT = cZ
		goto S
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 24
	op = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = op
	m.StepsLeft = b - 1
	oq = Fn5968(m, c, l1, g)
	a = m.M
	b = m.StepsLeft
	if oq == ar {
		c3 = ar
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	or = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if or == 1 {
		goto bL
	}
	if uint32(d) <= 2 {
		goto bM
	}
	if uint32(d) < 1073741823 {
		goto d
	}
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	h9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ov + h9
	ia = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, ia)
	a = m.M
	b = m.StepsLeft
	ow = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ow - h9
	ic = ia
bN:
	c3 = ic
Z:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if oy == 0 {
		goto aa
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if id == c+36 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
aa:
	oz = *(*int32)(unsafe.Add(a, uint32(c)))
	oA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oA
	u = c3
	goto b
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bV-8))), base.Ui32(int32(1))))
	eB = l1 + 56
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kx&4 != 0 {
		goto bO
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lf
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 12
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1312)))
	if 0 < uint32(lg) {
		goto bP
	}
	m.StepsLeft = b - 1
	ll = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	l = ll
v:
	if l != 0 {
		goto bQ
	}
bR:
	if l == 0 {
		goto bS
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if lp != 0 {
		goto bT
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	lI = 48
	lJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+48))))
	lK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(G)+48)), base.Ui32(lH<<1)))
	lL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+48))))
	lM = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if uint32(lL) < uint32(lM) {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(G)))
	fl = G + 60
	lN = *(*int32)(unsafe.Add(a, uint32(fk)+968))
	if lN != 0 {
		goto k
	}
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+48)))))
	lO = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if fn == -1 {
		goto bU
	}
	b9 = fn
bV:
	if uint32(fm) < uint32(b9) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3485(m, fk+832, G, 5, fm, b9)
	a = m.M
	b = m.StepsLeft
k:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(fo)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	ak = l
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380908
	lP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch lR - 2 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
		u = ak
		goto b
	}
bO:
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 12
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1312)))
	if 0 < uint32(kz) {
		goto bY
	}
	m.StepsLeft = b - 1
	kE = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	k = kE
w:
	if k != 0 {
		goto bZ
	}
b0:
	if k == 0 {
		goto b1
	}
	kI = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if kI != 0 {
		goto b2
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	k1 = 48
	k2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+48))))
	k3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(F)+48)), base.Ui32(k0)))
	k4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+48))))
	k5 = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if uint32(k4) < uint32(k5) {
		goto l
	}
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	eW = F + 60
	k6 = *(*int32)(unsafe.Add(a, uint32(eV)+968))
	if k6 != 0 {
		goto l
	}
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+48)))))
	k7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	if eY == -1 {
		goto b3
	}
	b1 = eY
b4:
	if uint32(eX) < uint32(b1) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3485(m, eV+832, F, 5, eX, b1)
	a = m.M
	b = m.StepsLeft
l:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(eZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	aj = k
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380888
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9
	la = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch la - 2 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
		u = aj
		goto b
	}
bY:
	bW = aD + 1448
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	kA = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	eC = bX + 24
	if !(uint32(eC) <= uint32(kA)) {
		m.StepsLeft = b - 1
		kD = Fn3395(m, l1, 2, 44, 16, bW)
		a = m.M
		b = m.StepsLeft
		k = kD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eC
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW | 2
	kB = *(*int32)(unsafe.Add(a, uint32(aD)+1464))
	eD = kB + 1
	*(*int32)(unsafe.Add(a, uint32(aD)+1464)) = eD
	eE = bX + 8
	if eD != 200 {
		k = eE
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aE)+156))
	*(*int32)(unsafe.Add(a, uint32(aD)+1456)) = kC
	*(*int32)(unsafe.Add(a, uint32(aE)+156)) = bW
	k = eE
	goto w
b7:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Q = *(*int32)(unsafe.Add(a, uint32(c+72)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	kF = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if kF|base.B2i32(eF != 1) == 0 {
		goto b8
	}
	if eF == 3 {
		goto b9
	}
	eG = 1040
ca:
	eH = eG
cb:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(eH))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aF
	kH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = kH
	goto b0
b8:
	kG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	bY = Fn1061(m, aF)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto b7
	}
	if aF != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	eH = 1040
	goto cb
cc:
	base.MemoryCopy(m, bY, kG, aF)
	goto cd
b9:
	eG = 5136
	goto ca
b1:
	aj = 0
	goto ac
b2:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kJ = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	switch kJ - 2 {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
		goto l
	}
ad:
	kX = 1040
	kY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(kX))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = kY
	goto ac
cf:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	eL = y + 868
	eM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(y)+872))
	kP = *(*int32)(unsafe.Add(a, uint32(y)+876))
	if eN == kP {
		goto cg
	}
	eO = eN
ch:
	b0 = eO + 1
	*(*int32)(unsafe.Add(a, uint32(y)+872)) = b0
	if b0 != 0 {
		goto ci
	}
	eT = 0
	m.StepsLeft = b - 1
	Fn10874(m, eT, eT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	kK = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	kM = m.G0
	aZ = kM - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = kK
	eI = aZ + 12
	m.StepsLeft = b - 1
	eJ = Fn3682(m, aG+40, eI, eI)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto ae
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	eK = kN + kL
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = eK
	kO = *(*int32)(unsafe.Add(a, uint32(aG)+148))
	if uint32(eK) <= uint32(kO<<3) {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn3683(m, aG)
	a = m.M
	b = m.StepsLeft
ae:
	m.G0 = aZ + 16
	if eJ == 0 {
		goto ad
	}
	goto l
af:
	if eU != 0 {
		goto l
	}
	goto ad
cg:
	m.StepsLeft = b - 1
	kQ = Fn2418(m, eL, 1)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		kR = *(*int32)(unsafe.Add(a, uint32(y)+872))
		eO = kR
		goto ch
	}
	eU = 0
	goto af
ci:
	kS = *(*int32)(unsafe.Add(a, uint32(eL)))
	eP = kS + b0<<3
	eQ = 8
	eR = eM - eQ
	*(*int32)(unsafe.Add(a, uint32(eP-4))) = eR
	*(*int32)(unsafe.Add(a, uint32(eP-eQ))) = k
	kT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eR)))))
	if 1 < uint32(kT) {
		goto ag
	}
	kU = *(*int32)(unsafe.Add(a, uint32(eM-4)))
	kV = *(*int32)(unsafe.Add(a, uint32(y)+64))
	eS = kU + kV + 8
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = eS
	kW = *(*int32)(unsafe.Add(a, uint32(y)+148))
	if uint32(eS) <= uint32(kW<<3) {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn3683(m, y)
	a = m.M
	b = m.StepsLeft
ag:
	eU = 1
	goto af
b3:
	b1 = k7
	goto b4
b6:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = lc - 8
	e0 = 1
	ld = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b2))), base.Ui32(e0)))
	if ld != e0 {
		u = aj
		goto b
	}
	le = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b2)))))
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
	u = aj
	goto b
b5:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, lb)
	a = m.M
	b = m.StepsLeft
	u = aj
	goto b
bP:
	b3 = aH + 1448
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	lh = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	e1 = b4 + 24
	if !(uint32(e1) <= uint32(lh)) {
		m.StepsLeft = b - 1
		lk = Fn3395(m, l1, 2, 44, 16, b3)
		a = m.M
		b = m.StepsLeft
		l = lk
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 | 2
	li = *(*int32)(unsafe.Add(a, uint32(aH)+1464))
	e2 = li + 1
	*(*int32)(unsafe.Add(a, uint32(aH)+1464)) = e2
	e3 = b4 + 8
	if e2 != 200 {
		l = e3
		goto v
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aI)+156))
	*(*int32)(unsafe.Add(a, uint32(aH)+1456)) = lj
	*(*int32)(unsafe.Add(a, uint32(aI)+156)) = b3
	l = e3
	goto v
ah:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	R = *(*int32)(unsafe.Add(a, uint32(c+72)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	lm = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if lm|base.B2i32(e4 != 1) == 0 {
		goto cj
	}
	if e4 == 3 {
		goto ck
	}
	e5 = 16
cl:
	e6 = e5
cm:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(e6))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a0
	lo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = lo
	goto bR
cj:
	if a0 < 0 {
		goto ah
	}
	ln = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b5 = a0 << 1
	m.StepsLeft = b - 1
	b6 = Fn1061(m, b5)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto ah
	}
	if b5 != 0 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	e6 = 16
	goto cm
cn:
	base.MemoryCopy(m, b6, ln, b5)
	goto co
ck:
	e5 = 4112
	goto cl
bS:
	ak = 0
	goto ab
bT:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lq = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	switch lq - 2 {
	case 0:
		goto cp
	case 1:
		goto cq
	default:
		goto k
	}
ai:
	lE = 1040
	lF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(lE))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ak = lF
	goto ab
cq:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	fa = z + 868
	fb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(z)+872))
	lw = *(*int32)(unsafe.Add(a, uint32(z)+876))
	if fc == lw {
		goto cr
	}
	fd = fc
cs:
	b8 = fd + 1
	*(*int32)(unsafe.Add(a, uint32(z)+872)) = b8
	if b8 != 0 {
		goto ct
	}
	fi = 0
	m.StepsLeft = b - 1
	Fn10874(m, fi, fi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	lr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(b7)))
	lt = m.G0
	a1 = lt - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = lr
	e7 = a1 + 12
	m.StepsLeft = b - 1
	e8 = Fn3682(m, aJ+40, e7, e7)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		goto aj
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	e9 = lu + ls<<1
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = e9
	lv = *(*int32)(unsafe.Add(a, uint32(aJ)+148))
	if uint32(e9) <= uint32(lv<<3) {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3683(m, aJ)
	a = m.M
	b = m.StepsLeft
aj:
	m.G0 = a1 + 16
	if e8 == 0 {
		goto ai
	}
	goto k
ak:
	if fj != 0 {
		goto k
	}
	goto ai
cr:
	m.StepsLeft = b - 1
	lx = Fn2418(m, fa, 1)
	a = m.M
	b = m.StepsLeft
	if lx != 0 {
		ly = *(*int32)(unsafe.Add(a, uint32(z)+872))
		fd = ly
		goto cs
	}
	fj = 0
	goto ak
ct:
	lz = *(*int32)(unsafe.Add(a, uint32(fa)))
	fe = lz + b8<<3
	ff = 8
	fg = fb - ff
	*(*int32)(unsafe.Add(a, uint32(fe-4))) = fg
	*(*int32)(unsafe.Add(a, uint32(fe-ff))) = l
	lA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fg)))))
	if 1 < uint32(lA) {
		goto al
	}
	lB = *(*int32)(unsafe.Add(a, uint32(fb-4)))
	lC = *(*int32)(unsafe.Add(a, uint32(z)+64))
	fh = lB + lC + 8
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = fh
	lD = *(*int32)(unsafe.Add(a, uint32(z)+148))
	if uint32(fh) <= uint32(lD<<3) {
		goto al
	}
	m.StepsLeft = b - 1
	Fn3683(m, z)
	a = m.M
	b = m.StepsLeft
al:
	fj = 1
	goto ak
bU:
	b9 = lO
	goto bV
bX:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = lT - 8
	fp = 1
	lU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ca))), base.Ui32(fp)))
	if lU != fp {
		u = ak
		goto b
	}
	lV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ca)))))
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	u = ak
	goto b
bW:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, lS)
	a = m.M
	b = m.StepsLeft
	u = ak
	goto b
bF:
	H = g + 8
	goto bG
bH:
	if uint32(d) <= 2 {
		goto cu
	}
	if uint32(d) < 1073741823 {
		goto f
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = lX + fx
	fy = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, fy)
	a = m.M
	b = m.StepsLeft
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = lY - fx
	fA = fy
cv:
	cZ = fA
	goto bK
x:
	fA = cc
	goto cv
f:
	m.StepsLeft = b - 1
	lZ = Fn5978(m, l1, H, d)
	a = m.M
	b = m.StepsLeft
	cc = lZ
	goto x
cw:
	fz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	if fz != 0 {
		cc = fz
		goto x
	}
	goto f
cu:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d == 0 {
		goto cw
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[24])))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if d == 1 {
		goto cx
	}
	if base.I32_extend8_s(cb) < 0 {
		goto f
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[25]))))
	if fs == 255 {
		goto f
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	if ft < 0 {
		goto f
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[25]))))
	if fu == 255 {
		goto f
	}
	fv = fr + fs<<8 + fu<<2
cy:
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw == 0 {
		goto f
	}
	cc = fw
	goto x
cx:
	fv = fr + cb<<2 + 16384
	goto cy
y:
	hQ = cY
	goto bJ
c:
	l5 = m.G0
	e = l5 - 32
	m.G0 = e
	if uint32(d) <= 12 {
		goto cz
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(mu)+1308)))
	if mv != 1 {
		goto u
	}
	ch = (d<<1 + 7) & -8
	if 1024 < uint32(ch) {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	mw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ap)))
	gd = gc + ch
	if uint32(mw) < uint32(gd) {
		goto cA
	}
	gg = gd
	gh = gc
cB:
	*(*int32)(unsafe.Add(a, uint32(ap))) = gg
	a9 = 0
	ba = gh
	bb = 1
z:
	bc = d
	bd = a9
	aO = ba
	be = bb
A:
	mK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = mK
	if bd != 0 {
		goto cC
	}
	gt = d << 1
	if gt != 0 {
		goto cD
	}
cE:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1312)))
	if mO != 0 {
		goto cF
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)+568))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	if uint32(bg) < uint32(gB) {
		goto cG
	}
	if bg == 0 {
		goto cH
	}
	gC = X + gB
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(mX)
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(gC)+2)))
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(mY)
cI:
	gD = X + bg
	if gD != 0 {
		gG = gD
		goto cJ
	}
cH:
	gE = 0
	m.StepsLeft = b - 1
	gF = Fn3394(m, A+208, 44, 1)
	a = m.M
	b = m.StepsLeft
	if gF == gE {
		J = gE
		goto n
	}
	gG = gF
cJ:
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+1736))
	*(*int32)(unsafe.Add(a, uint32(A)+1736)) = mZ + 1
	t = gG
B:
	if t == 0 {
		goto cK
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gH = t & -1048576
	m0 = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if m0|base.B2i32(gI != 1) == 0 {
		goto cL
	}
	if gI == 3 {
		goto cM
	}
	gJ = 16
cN:
	gK = gJ
cO:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(gK))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cs
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh
	m2 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if m2 != 0 {
		goto cP
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	nJ = 48
	nK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+48))))
	nL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+48)), base.Ui32(nI<<1)))
	nM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+48))))
	hx = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if uint32(nM) < uint32(hx) {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(B)))
	nN = *(*int32)(unsafe.Add(a, uint32(hy)+968))
	if nN != 0 {
		goto a
	}
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+48))))
	hA = *(*int32)(unsafe.Add(a, uint32(B)+68))
	if hA == -1 {
		goto cQ
	}
	cP = hA
cR:
	if uint32(hz) < uint32(cP) {
		goto a
	}
	C = hy + 832
	nO = 5
	nP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(nP+172)))
	nQ = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+968))
	if nR != 0 {
		goto a
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	hB = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+2349)) = uint16(hB)
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+2348)) = uint8(hC)
	*(*uint8)(unsafe.Add(a, uint32(C)+2351)) = uint8(hB)
	*(*int64)(unsafe.Add(a, uint32(C)+2340)) = base.I64_extend_i32_u(hz) | base.I64_extend_i32_u(cP)<<32
	if nS == hC {
		goto cS
	}
	n9 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2316)) = uint8(n9)
	oa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+3196))))
	if oa != 99 {
		goto a
	}
cT:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+3196)), uint32(nO))
	ob = *(*int32)(unsafe.Add(a, uint32(C)))
	cV = *(*int32)(unsafe.Add(a, uint32(ob)+68))
	oc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cV)+1260)), base.Ui32(int32(2))))
	od = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cV)+1276)), uint32(od))
	m.StepsLeft = b - 1
	Fn7353(m, cV)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 8589934592
	J = t
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25380908
	oe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	of = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oe))) = of
	og = *(*int32)(unsafe.Add(a, uint32(e)+24))
	switch og - 2 {
	case 0:
		goto cU
	case 1:
		goto cV
	default:
		D = J
	}
e:
	m.G0 = e + 32
	cY = D
	goto y
cW:
	fJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[2])))
	if fJ != 0 {
		cY = fJ
		goto y
	}
	goto c
bI:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d == 0 {
		goto cW
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[24])))
	if d == 1 {
		goto cX
	}
	if 127 < uint32(a2) {
		goto c
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[25]))))
	if fD == 255 {
		goto c
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if 127 < uint32(fE) {
		goto c
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[25]))))
	if fF == 255 {
		goto c
	}
	fG = fC + fD<<8 + fF<<2
cY:
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH == 0 {
		goto c
	}
	cY = fH
	goto y
cX:
	if 255 < uint32(a2) {
		goto c
	}
	fG = fC + a2<<2 + 16384
	goto cY
cZ:
	hP = 0
	on = m.G0
	bo = on - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(bo))) = hP
	m.StepsLeft = b - 1
	oo = Fn10873(m, 8584077, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = oo
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ol = m.G0
	K = ol - 1056
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 8467171
	cX = K + 32
	m.StepsLeft = b - 1
	Fn3720(m, cX, 8452071, K+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	om = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn973(m, om, 8631474, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cX
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1312)))
	if uint32(d) <= 4 {
		goto c0
	}
	if fK != 0 {
		goto c1
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+564))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	if uint32(a6) < uint32(f5) {
		goto c2
	}
	if a6 == 0 {
		goto c3
	}
	f6 = V + f5
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(mq)
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(f6)+2)))
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(mr)
c4:
	f7 = V + a6
	if f7 != 0 {
		ga = f7
		goto c5
	}
c3:
	f8 = 0
	m.StepsLeft = b - 1
	f9 = Fn3394(m, i+208, 43, 1)
	a = m.M
	b = m.StepsLeft
	if f9 == f8 {
		D = f8
		goto e
	}
	ga = f9
c5:
	ms = *(*int32)(unsafe.Add(a, uint32(i)+1736))
	*(*int32)(unsafe.Add(a, uint32(i)+1736)) = ms + 1
	ao = ga
C:
	if ao == 0 {
		goto c6
	}
	mt = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao))), uint32(mt))
	aM = ao
c7:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d
	gb = d << 1
	if gb == 0 {
		goto c8
	}
	base.MemoryCopy(m, aM+8, H, gb)
	D = aM
	goto e
c0:
	if fK != 0 {
		goto c9
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+568))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if uint32(a4) < uint32(fS) {
		goto da
	}
	if a4 == 0 {
		goto db
	}
	fT = T + fS
	me = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(me)
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(fT)+2)))
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(mf)
dc:
	fU = T + a4
	if fU != 0 {
		fX = fU
		goto dd
	}
db:
	fV = 0
	m.StepsLeft = b - 1
	fW = Fn3394(m, i+208, 44, 1)
	a = m.M
	b = m.StepsLeft
	if fW == fV {
		D = fV
		goto e
	}
	fX = fW
dd:
	mg = *(*int32)(unsafe.Add(a, uint32(i)+1736))
	*(*int32)(unsafe.Add(a, uint32(i)+1736)) = mg + 1
	am = fX
D:
	if am == 0 {
		goto de
	}
	mh = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(am))), uint32(mh))
	aM = am
	goto c7
c9:
	S = i + 1448
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	l6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	fL = cd + 24
	if uint32(fL) <= uint32(l6) {
		goto df
	}
	fO = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	l9 = Fn3680(m, al)
	a = m.M
	b = m.StepsLeft
	if l9 != 99 {
		a3 = fO
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(al)))
	fP = ce + 8
	fQ = ce + 24
	ma = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(ma) < uint32(fQ) {
		a3 = fO
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fQ
	*(*int32)(unsafe.Add(a, uint32(ce))) = 2 | S
	mb = *(*int32)(unsafe.Add(a, uint32(S)+16))
	fR = mb + 1
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = fR
	if fR != 200 {
		a3 = fP
		goto E
	}
	mc = *(*int32)(unsafe.Add(a, uint32(al)+156))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = mc
	*(*int32)(unsafe.Add(a, uint32(al)+156)) = S
	a3 = fP
E:
	am = a3
	goto D
df:
	*(*int32)(unsafe.Add(a, uint32(aK))) = fL
	*(*int32)(unsafe.Add(a, uint32(cd))) = S | 2
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+1464))
	fM = l7 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+1464)) = fM
	fN = cd + 8
	if fM != 200 {
		am = fN
		goto D
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(aK)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1456)) = l8
	*(*int32)(unsafe.Add(a, uint32(aK)+156)) = S
	am = fN
	goto D
da:
	md = a4 + 16
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(md)
	goto dc
de:
	D = 0
	goto e
c1:
	U = i + 1448
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	mi = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)))
	fY = cf + 40
	if uint32(fY) <= uint32(mi) {
		goto dg
	}
	f1 = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	ml = Fn3680(m, an)
	a = m.M
	b = m.StepsLeft
	if ml != 99 {
		a5 = f1
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	f2 = cg + 8
	f3 = cg + 40
	mm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if uint32(mm) < uint32(f3) {
		a5 = f1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f3
	*(*int32)(unsafe.Add(a, uint32(cg))) = 2 | U
	mn = *(*int32)(unsafe.Add(a, uint32(U)+16))
	f4 = mn + 1
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = f4
	if f4 != 200 {
		a5 = f2
		goto F
	}
	mo = *(*int32)(unsafe.Add(a, uint32(an)+156))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = mo
	*(*int32)(unsafe.Add(a, uint32(an)+156)) = U
	a5 = f2
F:
	ao = a5
	goto C
dg:
	*(*int32)(unsafe.Add(a, uint32(aL))) = fY
	*(*int32)(unsafe.Add(a, uint32(cf))) = U | 2
	mj = *(*int32)(unsafe.Add(a, uint32(i)+1464))
	fZ = mj + 1
	*(*int32)(unsafe.Add(a, uint32(i)+1464)) = fZ
	f0 = cf + 8
	if fZ != 200 {
		ao = f0
		goto C
	}
	mk = *(*int32)(unsafe.Add(a, uint32(aL)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1456)) = mk
	*(*int32)(unsafe.Add(a, uint32(aL)+156)) = U
	ao = f0
	goto C
c2:
	mp = a6 + 32
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(mp)
	goto c4
c6:
	D = 0
	goto e
c8:
	D = aM
	goto e
u:
	if uint32(d) <= 256 {
		goto dh
	}
	if 2147483643 <= uint32(d) {
		goto di
	}
	gl = 1
	cl = d << (uint(gl) % 32)
	m.StepsLeft = b - 1
	aN = Fn1061(m, cl+10)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto dj
	}
	*(*int64)(unsafe.Add(a, uint32(aN))) = 0
	mJ = 1
	gn = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aN))), uint32(mJ))
	gp = aN + 8
	*(*uint16)(unsafe.Add(a, uint32(gp+cl))) = uint16(gn)
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cl + 2
	a9 = gn
	ba = gp
	bb = 3
	goto z
cA:
	m.StepsLeft = b - 1
	mx = Fn3680(m, ap)
	a = m.M
	b = m.StepsLeft
	if mx != 99 {
		goto u
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	gf = ge + ch
	my = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if uint32(my) < uint32(gf) {
		goto u
	}
	gg = gf
	gh = ge
	goto cB
dh:
	gi = 0
	a7 = d << 1
	m.StepsLeft = b - 1
	gj = Fn1061(m, a7)
	a = m.M
	b = m.StepsLeft
	if gj != 0 {
		a9 = gi
		ba = gj
		bb = 2
		goto z
	}
	ci = 0
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA+172)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+112))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+968))
	if mD != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3511(m, mz+832)
	a = m.M
	b = m.StepsLeft
	switch ci {
	case 0:
		goto dk
	case 1:
		goto dl
	case 2:
		goto dm
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	if cj == 0 {
		goto do
	}
	a9 = gi
	ba = cj
	bb = 2
	goto z
an:
	goto dn
G:
	cj = 0
	goto an
H:
	if a8 != 0 {
		cj = a8
		goto an
	}
	if l1 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto G
dk:
	m.StepsLeft = b - 1
	mG = Fn1061(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = mG
	goto H
dm:
	m.StepsLeft = b - 1
	mF = Fn1064(m, ci, a7)
	a = m.M
	b = m.StepsLeft
	a8 = mF
	goto H
dl:
	m.StepsLeft = b - 1
	mE = Fn1063(m, a7, 1)
	a = m.M
	b = m.StepsLeft
	a8 = mE
	goto H
do:
	bc = ci
	bd = 1
	aO = 2
	be = 0
	goto A
di:
	ck = 1
	mH = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = mH + ck
	gk = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, gk, ck)
	a = m.M
	b = m.StepsLeft
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = mI - 1
	bc = gk
	bd = ck
	aO = 2
	be = 0
	goto A
dj:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	gm = 0
	bc = gm
	bd = gl
	aO = 2
	be = gm
	goto A
cC:
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if mL < 2 {
		J = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	cm = l1 + 1104
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if cm == mM {
		goto dp
	}
dq:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	co = l1 + 1128
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if co == mN {
		goto dr
	}
ds:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = gs
	J = gs
	goto n
dp:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = cn + 3936
	gq = *(*int32)(unsafe.Add(a, uint32(cn)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = gq
	*(*int32)(unsafe.Add(a, uint32(gq))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn)+3940)) = cm
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = cp + 3816
	gr = *(*int32)(unsafe.Add(a, uint32(cp)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = gr
	*(*int32)(unsafe.Add(a, uint32(gr))) = co
	*(*int32)(unsafe.Add(a, uint32(cp)+3820)) = co
	goto ds
cD:
	base.MemoryCopy(m, aO, H, gt)
	goto cE
cF:
	W = A + 1448
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	mP = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	gu = cq + 24
	if uint32(gu) <= uint32(mP) {
		goto dt
	}
	gx = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	mS = Fn3680(m, aq)
	a = m.M
	b = m.StepsLeft
	if mS != 99 {
		bf = gx
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	gy = cr + 8
	gz = cr + 24
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if uint32(mT) < uint32(gz) {
		bf = gx
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gz
	*(*int32)(unsafe.Add(a, uint32(cr))) = 2 | W
	mU = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gA = mU + 1
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = gA
	if gA != 200 {
		bf = gy
		goto I
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aq)+156))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = mV
	*(*int32)(unsafe.Add(a, uint32(aq)+156)) = W
	bf = gy
I:
	t = bf
	goto B
dt:
	*(*int32)(unsafe.Add(a, uint32(aP))) = gu
	*(*int32)(unsafe.Add(a, uint32(cq))) = W | 2
	mQ = *(*int32)(unsafe.Add(a, uint32(A)+1464))
	gv = mQ + 1
	*(*int32)(unsafe.Add(a, uint32(A)+1464)) = gv
	gw = cq + 8
	if gv != 200 {
		t = gw
		goto B
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aP)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1456)) = mR
	*(*int32)(unsafe.Add(a, uint32(aP)+156)) = W
	t = gw
	goto B
cG:
	mW = bg + 16
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(mW)
	goto cI
cK:
	J = 0
	goto n
cL:
	if cs < 0 {
		goto am
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ct = cs << 1
	m.StepsLeft = b - 1
	cu = Fn1061(m, ct)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto am
	}
	if ct != 0 {
		goto du
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cu
	gK = 16
	goto cO
du:
	base.MemoryCopy(m, cu, m1, ct)
	goto dv
cM:
	gJ = 4112
	goto cN
cP:
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	switch m3 - 2 {
	case 0:
		goto dw
	case 1:
		goto dx
	default:
		goto a
	}
ao:
	nG = 1040
	nH = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(nG))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 0
	J = nH
	goto n
dx:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	Y = h + 868
	hi = *(*int32)(unsafe.Add(a, uint32(h)+872))
	np = *(*int32)(unsafe.Add(a, uint32(h)+876))
	if hi == np {
		goto dy
	}
	hq = hi
dz:
	cM = hq + 1
	*(*int32)(unsafe.Add(a, uint32(h)+872)) = cM
	if cM == 0 {
		goto cZ
	}
	nr = *(*int32)(unsafe.Add(a, uint32(Y)))
	hr = nr + cM<<3
	hs = 8
	ht = bh - hs
	*(*int32)(unsafe.Add(a, uint32(hr-4))) = ht
	*(*int32)(unsafe.Add(a, uint32(hr-hs))) = t
	ns = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ht)))))
	if 1 < uint32(ns) {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	nu = *(*int32)(unsafe.Add(a, uint32(h)+64))
	hu = nt + nu + 8
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = hu
	nv = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(hu) <= uint32(nv<<3) {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+144))
	nw = *(*int32)(unsafe.Add(a, uint32(hv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+968))
	if nx == 3 {
		goto ap
	}
	ny = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if ny != 99 {
		goto ap
	}
	nz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cN = nA - 1
	hw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(hw) <= uint32(cN) {
		goto dA
	}
	nB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(nB+cN<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(h))) = nC - -1048576
	nD = *(*int32)(unsafe.Add(a, uint32(hv)))
	cO = *(*int32)(unsafe.Add(a, uint32(nD)+68))
	nE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cO)+1260)), base.Ui32(int32(1))))
	nF = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cO)+1276)), uint32(nF))
	m.StepsLeft = b - 1
	Fn7353(m, cO)
	a = m.M
	b = m.StepsLeft
ap:
	goto a
dw:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bh
	s = r + 40
	gL = e + 28
	gM = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	cv = 32 - gO
	cw = int32(1) << (uint(cv) % 32)
	gP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gP != 0 {
		goto dB
	}
	cx = gM
dC:
	if uint32(int32(uint32(cx*3)>>2)) <= uint32(gN+m6) {
		goto dD
	}
	gU = gO
	gV = cv
	gW = cw
	cy = gP
dE:
	gX = -2
	gY = m5 * -480352335
	if uint32(gY) <= 1 {
		goto dF
	}
	bi = gY & gX
dG:
	gZ = int32(uint32(bi) >> (uint(gU) % 32))
	g0 = 2
	bj = cy + gZ<<(uint(g0)%32)
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(cz) < uint32(g0) {
		goto dH
	}
	g2 = -1
	cA = 1
	g3 = bj
	g4 = gZ
	g5 = cz
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 | cB
	g6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cC = (cA + g4) & int32(int64(g2<<(uint(gV)%32))^int64(g2))
	cD = g6 + cC<<2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if uint32(cB) < uint32(cE) {
		cA = cA + cB
		g3 = cD
		g4 = cC
		g5 = cE
		goto dI
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	g7 = 2
	g8 = cD
	g9 = cE
	ha = g6 + int32(1)<<(uint(32-m9)%32)<<(uint(g7)%32) + cC<<(uint(g7)%32)
dJ:
	hb = 1
	if g9 == hb {
		goto dK
	}
	hd = bi
dL:
	*(*int32)(unsafe.Add(a, uint32(g8))) = hd
	nb = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = nc + 1
	he = hb
dM:
	if he == 0 {
		goto ao
	}
	nd = *(*int32)(unsafe.Add(a, uint32(r)+64))
	hf = nd + m4<<1
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = hf
	ne = *(*int32)(unsafe.Add(a, uint32(r)+148))
	if uint32(hf) <= uint32(ne<<3) {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(r)+144))
	nf = *(*int32)(unsafe.Add(a, uint32(hg)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+968))
	if ng == 3 {
		goto aq
	}
	nh = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if nh != 99 {
		goto aq
	}
	ni = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cF = nj - 1
	hh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(hh) <= uint32(cF) {
		goto dN
	}
	nk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(nk+cF<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(r))) = nl - -1048576
	nm = *(*int32)(unsafe.Add(a, uint32(hg)))
	cG = *(*int32)(unsafe.Add(a, uint32(nm)+68))
	nn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cG)+1260)), base.Ui32(int32(1))))
	no = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cG)+1276)), uint32(no))
	m.StepsLeft = b - 1
	Fn7353(m, cG)
	a = m.M
	b = m.StepsLeft
aq:
	goto a
dB:
	cx = cw
	goto dC
dD:
	gQ = 2
	if uint32(gN) < uint32(int32(uint32(cx)>>(uint(gQ)%32))) {
		goto dO
	}
	gR = cw
dP:
	m.StepsLeft = b - 1
	m7 = Fn1135(m, s, gR)
	a = m.M
	b = m.StepsLeft
	if m7 == 2 {
		he = gM
		goto dM
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	gT = 32 - gS
	gU = gS
	gV = gT
	gW = int32(1) << (uint(gT) % 32)
	cy = m8
	goto dE
dO:
	gR = gQ << (uint(cv) % 32)
	goto dP
dF:
	bi = gX
	goto dG
dH:
	if cy != 0 {
		goto dQ
	}
	g1 = 0
dR:
	g8 = bj
	g9 = cz
	ha = bj + g1<<2
	goto dJ
dQ:
	g1 = gW
	goto dR
dK:
	na = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hc = 1
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = na - hc
	hd = bi | hc
	goto dL
dN:
	m.StepsLeft = b - 1
	Fn10874(m, cF, hh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == h+880 {
		bl = 16
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bk == 0 {
		bl = 1
		goto ar
	}
	if 134217727 < uint32(bk) {
		goto dS
	}
	cH = 1
	hj = bk << 4
	bl = bk<<(uint(cH)%32) | base.B2i32(7 < uint32(cH<<(uint(0-base.I32_clz(hj-cH))%32)-hj))
ar:
	m.StepsLeft = b - 1
	aQ = Fn1061(m, bl<<3)
	a = m.M
	b = m.StepsLeft
	if h+880 == Z {
		goto dT
	}
	if aQ == 0 {
		goto dU
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hn != 0 {
		goto dV
	}
dW:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
as:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ
	bm = 1
J:
	if bm == 0 {
		goto ao
	}
	nq = *(*int32)(unsafe.Add(a, uint32(h)+872))
	hq = nq
	goto dz
dS:
	bm = 0
	goto J
dT:
	if aQ == 0 {
		goto dX
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hk == 0 {
		goto as
	}
	cI = aQ
	cJ = Z
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = pZ
	hl = 8
	hm = cJ + hl
	if uint32(hm) < uint32(Z+hk<<3) {
		cI = cI + hl
		cJ = hm
		goto dY
	}
	goto as
dX:
	bm = 0
	goto J
dU:
	bm = 0
	goto J
dV:
	cK = aQ
	cL = Z
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = p0
	ho = 8
	hp = cL + ho
	if uint32(hp) < uint32(Z+hn<<3) {
		cK = cK + ho
		cL = hp
		goto dZ
	}
	goto dW
dA:
	m.StepsLeft = b - 1
	Fn10874(m, cN, hw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	cP = hx
	goto cR
cS:
	nT = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = *(*int32)(unsafe.Add(a, uint32(nT)+68))
	if cR != cQ {
		goto at
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+968))
	if nV&-2 == 2 {
		goto at
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(nW)+3668)) = uint8(hD)
	bn = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	nX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bn)+4020)), base.Ui32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bn)+944))
	if hE == 0 {
		goto au
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bn)+940))
	hF = hE << 2
	cT = hF - 4
	hG = 28
	if cT&hG != hG {
		goto d0
	}
	hL = cS
d1:
	if uint32(cT) < 28 {
		goto au
	}
	w = hL
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(w)))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(nZ)+2316)) = uint8(I)
	n0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*uint8)(unsafe.Add(a, uint32(n0)+2316)) = uint8(I)
	n1 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*uint8)(unsafe.Add(a, uint32(n1)+2316)) = uint8(I)
	n2 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*uint8)(unsafe.Add(a, uint32(n2)+2316)) = uint8(I)
	n3 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint8)(unsafe.Add(a, uint32(n3)+2316)) = uint8(I)
	n4 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	*(*uint8)(unsafe.Add(a, uint32(n4)+2316)) = uint8(I)
	n5 = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*uint8)(unsafe.Add(a, uint32(n5)+2316)) = uint8(I)
	n6 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	*(*uint8)(unsafe.Add(a, uint32(n6)+2316)) = uint8(I)
	hM = w + 32
	if hM != cS+hF {
		w = hM
		goto d2
	}
au:
	n7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bn)+4020)), base.Ui32(int32(1))))
	n8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+3196))))
	if n8 == 99 {
		goto cT
	}
	goto a
at:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	cU = cS
	hH = 0 - (int32(uint32(cT)>>2)+1)&7
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cU)))
	hI = 1
	*(*uint8)(unsafe.Add(a, uint32(nY)+2316)) = uint8(hI)
	hJ = cU + 4
	hK = hH + hI
	if hK != 0 {
		cU = hJ
		hH = hK
		goto d3
	}
	hL = hJ
	goto d1
av:
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
	D = J
	goto e
cV:
	oi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cW = oi - 8
	hN = 1
	oj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cW))), base.Ui32(hN)))
	if oj != hN {
		D = J
		goto e
	}
	ok = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	hO = cW
	goto av
cU:
	oh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hO = oh
	goto av
bL:
	if uint32(d) <= 2 {
		goto d4
	}
	if uint32(d) < 1073741823 {
		goto g
	}
	os = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	hY = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = os + hY
	hZ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, hZ)
	a = m.M
	b = m.StepsLeft
	ot = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ot - hY
	h1 = hZ
d5:
	c3 = h1
	goto Z
K:
	h1 = c1
	goto d5
g:
	m.StepsLeft = b - 1
	ou = Fn5977(m, l1, as, d, 0)
	a = m.M
	b = m.StepsLeft
	c1 = ou
	goto K
d6:
	h0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[2])))
	if h0 != 0 {
		c1 = h0
		goto K
	}
	goto g
d4:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d == 0 {
		goto d6
	}
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[24])))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if d == 1 {
		goto d7
	}
	if base.I32_extend8_s(c0) < 0 {
		goto g
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[25]))))
	if hT == 255 {
		goto g
	}
	hU = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	if hU < 0 {
		goto g
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[25]))))
	if hV == 255 {
		goto g
	}
	hW = hS + hT<<8 + hV<<2
d8:
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if hX == 0 {
		goto g
	}
	c1 = hX
	goto K
d7:
	hW = hS + c0<<2 + 16384
	goto d8
L:
	ic = c2
	goto bN
d:
	m.StepsLeft = b - 1
	ox = Fn5976(m, l1, as, d, 0)
	a = m.M
	b = m.StepsLeft
	c2 = ox
	goto L
d9:
	ib = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[2])))
	if ib != 0 {
		c2 = ib
		goto L
	}
	goto d
bM:
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d == 0 {
		goto d9
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[24])))
	if d == 1 {
		goto ea
	}
	if 127 < uint32(bp) {
		goto d
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[25]))))
	if h4 == 255 {
		goto d
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if 127 < uint32(h5) {
		goto d
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+uint32(_consts[25]))))
	if h6 == 255 {
		goto d
	}
	h7 = h3 + h4<<8 + h6<<2
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if h8 == 0 {
		goto d
	}
	c2 = h8
	goto L
ea:
	if 255 < uint32(bp) {
		goto d
	}
	h7 = h3 + bp<<2 + 16384
	goto eb
aS:
	oB = m.G0
	n = oB - 48
	m.G0 = n
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	c4 = Fn1061(m, aR)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		goto ec
	}
	c5 = c4
ed:
	if c5 == 0 {
		goto ee
	}
	oK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ii = oK
	br = c5
ef:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 34359738368
	ij = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ij
	bs = 0
	ik = ii + br
	L = g
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if c6&16 == 0 {
		goto eg
	}
	oS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if c6&64 != 0 {
		goto eh
	}
	bt = oS
ei:
	j = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aa = ik - j
	if c6&1024 != 0 {
		goto ej
	}
	if bt != 0 {
		goto ek
	}
	ab = 2
el:
	if uint32(j) <= 15 {
		goto em
	}
	if uint32(j) <= uint32(j) {
		goto en
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = n + 48
	if bx == 0 {
		ah = ie
		goto i
	}
	m.StepsLeft = b - 1
	o1 = Fn5974(m, l1, bx, d)
	a = m.M
	b = m.StepsLeft
	u = o1
	goto b
ec:
	if c4 != 0 {
		ii = aR
		br = c4
		goto ef
	}
	oC = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ig = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD+172)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+112))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+968))
	if oG != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3511(m, oC+832)
	a = m.M
	b = m.StepsLeft
	switch ig {
	case 0:
		goto eo
	case 1:
		goto ep
	case 2:
		goto eq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
er:
	c5 = ih
	goto ed
ax:
	goto er
N:
	ih = 0
	goto ax
O:
	if bq != 0 {
		ih = bq
		goto ax
	}
	if l1 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto N
eo:
	m.StepsLeft = b - 1
	oJ = Fn1061(m, aR)
	a = m.M
	b = m.StepsLeft
	bq = oJ
	goto O
eq:
	m.StepsLeft = b - 1
	oI = Fn1064(m, ig, aR)
	a = m.M
	b = m.StepsLeft
	bq = oI
	goto O
ep:
	m.StepsLeft = b - 1
	oH = Fn1063(m, aR, 1)
	a = m.M
	b = m.StepsLeft
	bq = oH
	goto O
ee:
	bx = 0
	goto M
es:
	oZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ+df<<2-4)))
	iF = df - 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = iF
	bs = iF
	ik = aa
	L = o0
	goto aw
ay:
	iE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ij != iE {
		goto et
	}
eu:
	if dh == 0 {
		bx = dg
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	bx = dg
	goto M
eg:
	oL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if oM == bs {
		goto ev
	}
	im = bs
ew:
	oP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(oP+im<<2))) = oL
	oQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	in = oQ + 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = in
	oR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bs = in
	L = oR
	goto aw
ex:
	if l1 != 0 {
		goto ey
	}
ez:
	dg = 0
	dh = br
	goto ay
ev:
	il = 3
	m.StepsLeft = b - 1
	oN = Fn11094(m, n+4, 2, il, il, 16, 64, 268435455)
	a = m.M
	b = m.StepsLeft
	if oN == 0 {
		goto ex
	}
	oO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	im = oO
	goto ew
ey:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto ez
eh:
	bt = L + 8
	goto ei
o:
	df = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if df != 0 {
		goto es
	}
	dg = br
	dh = 0
	goto ay
ej:
	if j == 0 {
		goto o
	}
	base.MemoryCopy(m, aa, bt, j)
	goto o
ek:
	ab = bt
	goto el
em:
	if j == 0 {
		goto o
	}
	c7 = aa
	c8 = ab
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(oT)
	io = c8 + 2
	if uint32(io) < uint32(ab+j<<1) {
		c7 = c7 + 1
		c8 = io
		goto eA
	}
	goto o
en:
	ip = int32(uint32(j) >> 5)
	if ip != 0 {
		goto eB
	}
eC:
	if j&16 != 0 {
		goto eD
	}
eE:
	iv = j & 15
	if iv == 0 {
		goto az
	}
	c9 = j & 1073741808
	iw = j & 3
	ix = 0
	if 4 <= uint32(iv) {
		goto eF
	}
	dc = ix
eG:
	iA = 1
	dd = ab + (j<<(uint(iA)%32)&2147483616 + dc<<(uint(iA)%32))
	de = aa + (dc + c9)
	iB = iw
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(oY)
	iC = 1
	iD = iB - iC
	if iD != 0 {
		dd = dd + 2
		de = de + iC
		iB = iD
		goto eH
	}
az:
	goto o
eB:
	bu = ab
	bv = aa
	iq = ip
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, bu, bv)
	a = m.M
	b = m.StepsLeft
	ir = 32
	m.StepsLeft = b - 1
	Fn321(m, bu+ir, bv+16)
	a = m.M
	b = m.StepsLeft
	is = iq - 1
	if is != 0 {
		bu = bu - -64
		bv = bv + ir
		iq = is
		goto eI
	}
	goto eC
eD:
	it = 4
	iu = int32(uint32(j)>>(uint(it)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, ab+iu<<5, aa+iu<<(uint(it)%32))
	a = m.M
	b = m.StepsLeft
	goto eE
eF:
	at = ab + c9<<1
	da = ix
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = da + (aa + c9)
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(oU)
	iy = 2
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(at+iy))))
	*(*uint8)(unsafe.Add(a, uint32(bw+1))) = uint8(oV)
	iz = 4
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(at+iz))))
	*(*uint8)(unsafe.Add(a, uint32(bw+iy))) = uint8(oW)
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	*(*uint8)(unsafe.Add(a, uint32(bw+3))) = uint8(oX)
	db = da + iz
	if j&12 != db {
		at = at + 8
		da = db
		goto eJ
	}
	if iw == 0 {
		goto az
	}
	dc = db
	goto eG
et:
	m.StepsLeft = b - 1
	Fn1062(m, iE)
	a = m.M
	b = m.StepsLeft
	goto eu
eK:
	po = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	iT = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = po + iT
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = pp - iT
	av = iG
	goto r
aT:
	if aS < 0 {
		goto eK
	}
	by = aS << 1
	m.StepsLeft = b - 1
	iH = Fn1061(m, by)
	a = m.M
	b = m.StepsLeft
	if iH != 0 {
		iK = aS
		bA = iH
		goto aW
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	iI = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4+172)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+112))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+968))
	if o7 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3511(m, o3+832)
	a = m.M
	b = m.StepsLeft
	switch iI {
	case 0:
		goto eL
	case 1:
		goto eM
	case 2:
		goto eN
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	di = iJ
	goto aU
aA:
	goto eO
P:
	iJ = 0
	goto aA
Q:
	if bz != 0 {
		iJ = bz
		goto aA
	}
	if l1 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto P
eL:
	m.StepsLeft = b - 1
	pa = Fn1061(m, by)
	a = m.M
	b = m.StepsLeft
	bz = pa
	goto Q
eN:
	m.StepsLeft = b - 1
	o9 = Fn1064(m, iI, by)
	a = m.M
	b = m.StepsLeft
	bz = o9
	goto Q
eM:
	m.StepsLeft = b - 1
	o8 = Fn1063(m, by, 1)
	a = m.M
	b = m.StepsLeft
	bz = o8
	goto Q
aV:
	av = 0
	goto r
a4:
	pm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+dn<<2-4)))
	iS = dn - 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = iS
	iM = bD
	bB = iS
	N = pn
	goto R
aX:
	pd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if pe == bB {
		goto eP
	}
	iO = bB
eQ:
	ph = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(ph+iO<<2))) = pd
	pi = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iP = pi + 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = iP
	pj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bB = iP
	N = pj
	goto R
eR:
	if l1 != 0 {
		goto eS
	}
eT:
	do = 0
	dp = bA
	goto a5
eP:
	iN = 3
	m.StepsLeft = b - 1
	pf = Fn11094(m, o+4, 2, iN, iN, 16, 64, 268435455)
	a = m.M
	b = m.StepsLeft
	if pf == 0 {
		goto eR
	}
	pg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iO = pg
	goto eQ
eS:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto eT
aY:
	bC = N + 8
	goto aZ
a0:
	if dk == 0 {
		goto s
	}
	base.MemoryCopy(m, bD, bC, dk)
	goto s
a1:
	bE = bC
	goto a2
a3:
	if au == 0 {
		goto s
	}
	dl = bD
	dm = bE
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	*(*uint16)(unsafe.Add(a, uint32(dl))) = uint16(pl)
	iQ = dm + 1
	if uint32(iQ) < uint32(au+bE) {
		dl = dl + 2
		dm = iQ
		goto eU
	}
	goto s
a6:
	m.StepsLeft = b - 1
	Fn1062(m, iR)
	a = m.M
	b = m.StepsLeft
	goto a7
bv:
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = aT
	goto bD
t:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ah = 0
	goto i
bm:
	ps = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)))
	if ps == 0 {
		goto bq
	}
	goto bn
bo:
	p = f + 1800
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dq == 4 {
		goto eV
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bF != 0 {
		goto eW
	}
	ax = 1
eX:
	du = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i2 = ax << 2
	m.StepsLeft = b - 1
	ac = Fn1064(m, dq, i2)
	a = m.M
	b = m.StepsLeft
	i3 = base.B2i32(uint32(ax) <= uint32(du))
	i4 = 0
	if i3|base.B2i32(ac == i4) == i4 {
		goto eY
	}
	if ac != 0 {
		ad = ac
		goto h
	}
	pE = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	bG = Fn3834(m, pE, 2, i2, dq)
	a = m.M
	b = m.StepsLeft
	i9 = 0
	if i3|base.B2i32(bG == i9) == i9 {
		goto eZ
	}
	if bG != 0 {
		ad = bG
		goto h
	}
aB:
	dw = 0
aC:
	if dw == 0 {
		goto t
	}
	pH = *(*int32)(unsafe.Add(a, uint32(f)+1808))
	jc = pH
	goto bp
p:
	pF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ja = pF << 2
	if ja != 0 {
		goto e0
	}
e1:
	jb = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ay
	dw = jb
	goto aC
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ad
	dw = 1
	goto aC
eV:
	m.StepsLeft = b - 1
	aU = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU != 0 {
		goto e2
	}
	ds = 0
	m.StepsLeft = b - 1
	iZ = Fn3834(m, E, ds, 4, ds)
	a = m.M
	b = m.StepsLeft
	if iZ == ds {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1132(m, p, 4)
	a = m.M
	b = m.StepsLeft
	ay = iZ
	goto p
e2:
	pu = 48
	pv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+48))))
	pw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E)+48)), base.Ui32(int32(4))))
	px = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+48))))
	iV = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if uint32(px) < uint32(iV) {
		ay = aU
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(E)))
	py = *(*int32)(unsafe.Add(a, uint32(iW)+968))
	if py != 0 {
		ay = aU
		goto p
	}
	iX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+48))))
	iY = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if iY == -1 {
		goto e3
	}
	dr = iY
e4:
	if uint32(iX) < uint32(dr) {
		ay = aU
		goto p
	}
	m.StepsLeft = b - 1
	Fn3485(m, iW+832, E, 5, iX, dr)
	a = m.M
	b = m.StepsLeft
	ay = aU
	goto p
e3:
	dr = iV
	goto e4
eW:
	if 268435455 < uint32(bF) {
		goto aB
	}
	dt = 1
	i0 = 3
	i1 = bF << (uint(i0) % 32)
	ax = bF<<(uint(dt)%32) | base.B2i32(uint32(i0) < uint32(dt<<(uint(0-base.I32_clz(i1-dt))%32)-i1))
	goto eX
eY:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	pz = 48
	pA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	pB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(O)+48)), base.Ui32((ax-du)<<2)))
	pC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+60))
	if uint32(pC) < uint32(i5) {
		ad = ac
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	pD = *(*int32)(unsafe.Add(a, uint32(i6)+968))
	if pD != 0 {
		ad = ac
		goto h
	}
	i7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+48))))
	i8 = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if i8 == -1 {
		goto e5
	}
	dv = i8
e6:
	if uint32(i7) < uint32(dv) {
		ad = ac
		goto h
	}
	m.StepsLeft = b - 1
	Fn3485(m, i6+832, O, 5, i7, dv)
	a = m.M
	b = m.StepsLeft
	ad = ac
	goto h
e5:
	dv = i5
	goto e6
eZ:
	m.StepsLeft = b - 1
	Fn1132(m, p, (ax-du)<<2)
	a = m.M
	b = m.StepsLeft
	ad = bG
	goto h
e0:
	pG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	base.MemoryCopy(m, ay, pG, ja)
	goto e1
br:
	q = jd
	goto bs
bt:
	jf = 0
	aA = dx
	dL = jf
	aB = jf
	goto Y
bu:
	p1 = *(*int64)(unsafe.Add(a, uint32(c)))
	bH = az
	bK = p1
	goto X
W:
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(pL)
	jk = -1
	p3 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	jl = dz
	dB = az
	dC = dA
	jm = dy
	dD = 1
	jn = d3
	d1 = jX
	d2 = p3
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = c + 72
	if jn != 0 {
		dE = jo
		ae = dB
		bI = d1
		bJ = d2
		dF = 1
		goto aD
	}
	if dC == 1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = dC | 1
	p5 = *(*int64)(unsafe.Add(a, uint32(f)+1776))
	pM = *(*int32)(unsafe.Add(a, uint32(f)+1784))
	dE = c
	ae = pM
	bI = p5
	bJ = d2
	dF = 0
aD:
	dG = (jm + dD) & int32(int64(jk<<(uint(ji)%32))^int64(jk))
	dH = ae + dG<<2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dH
	if ae != 0 {
		goto e9
	}
	jp = 0
fa:
	jq = ae + jp<<2 + dG<<3
	*(*int32)(unsafe.Add(a, uint32(c))) = jq
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != 0 {
		goto fb
	}
	jr = dE
fc:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bJ
	p6 = *(*int64)(unsafe.Add(a, uint32(jr)))
	bH = ae
	bK = p6
	goto X
e8:
	p4 = *(*int64)(unsafe.Add(a, uint32(c)))
	dE = jo
	ae = dB
	bI = d1
	bJ = p4
	dF = 1
	goto aD
e9:
	jp = int32(1) << (uint(32-base.I32_wrap_i64(bI)&255) % 32)
	goto fa
aE:
	jl = dH
	dB = ae
	dC = dI
	jm = dG
	dD = dD + 1
	jn = dF
	d1 = bI
	d2 = bJ
	goto e7
fb:
	if dI&-2 != q {
		goto aE
	}
	pN = *(*int32)(unsafe.Add(a, uint32(jq)))
	if pN != aw {
		goto aE
	}
	jr = c
	goto fc
bw:
	jt = 1
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1776)))
	m.StepsLeft = b - 1
	pQ = Fn3869(m, js, jt<<(uint(32-pP)%32), jt)
	a = m.M
	b = m.StepsLeft
	if pQ == 2 {
		goto t
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1776)))
	jv = 32 - ju
	dM = *(*int32)(unsafe.Add(a, uint32(f)+1784))
	dN = int32(uint32(q) >> (uint(ju) % 32))
	jw = 2
	dO = dM + dN<<(uint(jw)%32)
	jx = *(*int32)(unsafe.Add(a, uint32(dO)))
	if uint32(jx) < uint32(jw) {
		goto fd
	}
	jz = -1
	dP = 1
	jA = jx
	jB = dO
	jC = dN
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(jB))) = jA | dQ
	jD = *(*int32)(unsafe.Add(a, uint32(f)+1784))
	dR = int32(int64(jz<<(uint(jv)%32))^int64(jz)) & (dP + jC)
	dS = jD + dR<<2
	jE = *(*int32)(unsafe.Add(a, uint32(dS)))
	if uint32(dQ) < uint32(jE) {
		dP = dP + dQ
		jA = jE
		jB = dS
		jC = dR
		goto fe
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1776)))
	P = jD + int32(1)<<(uint(32-pR)%32)<<2 + dR<<3
	af = q
	ag = dS
	goto j
fd:
	if dM != 0 {
		goto ff
	}
	jy = 0
fg:
	P = dM + jy<<2 + dN<<3
	af = q
	ag = dO
	goto j
ff:
	jy = int32(1) << (uint(jv) % 32)
	goto fg
bx:
	pT = *(*int32)(unsafe.Add(a, uint32(f)+1792))
	jF = 1
	*(*int32)(unsafe.Add(a, uint32(f)+1792)) = pT - jF
	P = aA
	af = q | jF
	ag = aB
	goto j
by:
	dT = jI
	goto bz
bC:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1776)))
	jN = 32 - jM
	dU = *(*int32)(unsafe.Add(a, uint32(f)+1784))
	dV = int32(uint32(q) >> (uint(jM) % 32))
	jO = 2
	dW = dU + dV<<(uint(jO)%32)
	jP = *(*int32)(unsafe.Add(a, uint32(dW)))
	if uint32(jP) < uint32(jO) {
		goto fh
	}
	jR = -1
	dX = 1
	jS = jP
	jT = dW
	jU = dV
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(jT))) = jS | dY
	jV = *(*int32)(unsafe.Add(a, uint32(f)+1784))
	dZ = int32(int64(jR<<(uint(jN)%32))^int64(jR)) & (dX + jU)
	d0 = jV + dZ<<2
	jW = *(*int32)(unsafe.Add(a, uint32(d0)))
	if uint32(dY) < uint32(jW) {
		dX = dX + dY
		jS = jW
		jT = d0
		jU = dZ
		goto fi
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1776)))
	P = jV + int32(1)<<(uint(32-pX)%32)<<2 + dZ<<3
	af = q
	ag = d0
	goto j
bA:
	jK = jJ << (uint(jH) % 32)
	goto bB
fh:
	if dU != 0 {
		goto fj
	}
	jQ = 0
fk:
	P = dU + jQ<<2 + dV<<3
	af = q
	ag = dW
	goto j
fj:
	jQ = int32(1) << (uint(jN) % 32)
	goto fk
}
func Fn6823(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mt, t, dD, w, bY, mu, fF, bZ, dE, av, v, dF, fG, J, mv, fH int32
	var fI, dG, b0, K, fJ, mw, b1, fK, fL, mx, fM, fN, aV, b2, aW, fO int32
	var dH, dI, fP, my, c, fQ, mz, aX, aE, fR, fS, fT, fU, mA, dJ, mB int32
	var fV, mC, mD, fW, mE, fX, b3, fY, fZ, mF, mG, mH, L, f0, N, mI int32
	var b4, f1, dK, b5, O, f2, mJ, b6, f3, f4, mK, f5, f6, aY, b7, aZ int32
	var f7, dL, dM, f8, mL, d, f9, mM, a0, aF, ga, gb, gc, gd, mN, dN int32
	var mO, ge, mP, mQ, gf, mR, gg, b8, gh, gi, mS, mT, dO, gj, P, mU int32
	var gk, gl, dP, b9, Q, gm, mV, ca, gn, gp, mW, gq, gr, a1, cb, a2 int32
	var gs, dQ, dR, gt, mX, e, gu, mY, a3, aG, gv, gw, gx, gy, mZ, dS int32
	var m0, gz, m1, m2, gA, m3, gB, cc, gC, gD, m4, m5, m6, m7, m8, dT int32
	var gE, R, m9, gF, gG, dU, cd, S, gH, na, ce, gI, gJ, nb, gK, gL int32
	var a4, cf, a5, gM, dV, dW, gN, nc, f, gO, nd, a6, aH, gP, gQ, gR int32
	var gS, ne, dX, nf, gT, ng, nh, gU, ni, gV, cg, gW, gX, nj, nk, gY int32
	var nl, nm, nn, no, dY, gZ, T, np, g0, g1, dZ, ch, U, g2, nq, ci int32
	var g3, g4, nr, g5, g6, a7, cj, a8, g7, d0, d1, g8, ns, g, g9, nt int32
	var a9, aI, ha, hb, hc, hd, nu, d2, nv, he, nw, nx, hf, ny, hg, ck int32
	var hh, hi, nz, nA, nB, nC, nD, d3, hj, V, nE, hk, hl, d4, cl, W int32
	var hm, nF, cm, hn, ho, nG, hp, hq, ba, cn, bb, hr, d5, d6, hs, nH int32
	var h, ht, nI, bc, aJ, hu, hv, hw, hx, nJ, d7, nK, hy, nL, nM, hz int32
	var nN, hA, co, hB, hC, nO, nP, bd, cp, nQ, x, hD, d8, hE, X, nR int32
	var hF, hG, d9, cq, Y, hH, nS, cr, hI, hJ, nT, hK, hL, be, cs, bf int32
	var hM, ea, eb, hN, nU, i, hO, nV, bg, aK, hP, hQ, hR, hS, nW, ec int32
	var nX, hT, nY, nZ, hU, n0, hV, ct, hW, hX, n1, n2, cu, n3, cv, n4 int32
	var ed, z, ee, ef, n5, hY, n6, hZ, h0, h1, cw, bh, bi, eg, eh, n7 int32
	var ei, h2, h3, ej, ek, bj, n8, u, cx, el, n9, h4, h5, h6, oa, ob int32
	var h7, em, aL, h8, h9, oc, en, ia, ib, od, eo, ep, ic, eq, er, oe int32
	var of, og, es, et, id, Z, oh, cy, ie, eu, cz, aa, ig, oi, cA, ih int32
	var ii, oj, ij, ik, bk, cB, bl, il, ev, ew, im, ok, j, in, ol, bm int32
	var aM, io, ip, iq, ir, om, ex, on, is, oo, op, it, oq, iu, cC, iv int32
	var iw, or, os, ot, aw, ou, H, ov, cD, ix, ab, ow, cE, iy, ey, cF int32
	var ac, iz, ox, cG, iA, iB, oy, iC, iD, bn, cH, bo, iE, ez, eA, iF int32
	var oz, k, iG, oA, bp, aN, iH, iI, iJ, iK, oB, eB, oC, iL, oD, oE int32
	var iM, oF, iN, cI, iO, iP, oG, oH, eC, cJ, oI, iQ, iR, eD, ad, iS int32
	var cK, oJ, cL, iT, iU, oK, iV, iW, cM, bq, br, iX, iY, iZ, i0, cN int32
	var oL, i1, i2, ax, oM, ae, eE, oN, B, bs, eF, oO, i3, af, eG, i4 int32
	var i5, i6, eH, cO, oP, oQ, eI, eJ, cP, oR, i7, i8, eK, ag, i9, cQ int32
	var oS, cR, ja, jb, oT, jc, jd, cS, bt, bu, je, jf, jg, eL, cT, oU int32
	var jh, ji, eM, ah, jj, cU, oV, cV, jk, jl, oW, jm, jn, cW, bv, bw int32
	var jo, jp, jq, jr, ai, oX, cX, js, eN, cY, aj, jt, oY, cZ, ju, jv int32
	var oZ, jw, jx, bx, c0, by, jy, eO, eP, jz, o0, l, jA, o1, bz, aO int32
	var jB, jC, jD, jE, o2, eQ, o3, jF, o4, o5, jG, o6, jH, c1, jI, jJ int32
	var o7, o8, jK, ay, jL, eR, eS, eT, c2, eU, c3, jM, jN, jO, I, jP int32
	var bA, jQ, az, eV, eW, aA, o9, jR, jS, eX, jT, jU, jV, jW, jX, pa int32
	var jY, jZ, pb, j0, pc, eY, eZ, e0, j1, ak, pd, j2, j3, e1, c4, al int32
	var j4, pe, c5, j5, j6, pf, j7, j8, bB, c6, bC, j9, e2, e3, ka, pg int32
	var n, kb, ph, bD, aP, kc, kd, ke, kf, pi, e4, pj, kg, pk, pl, kh int32
	var pm, ki, c7, kj, kk, pn, po, e5, kl, km, e6, pp, kn, pq, e7, ko int32
	var bE, kp, aB, C, D, kq, aC, pr, ps, pt, pu, kr, pv, pw, px, py int32
	var pz, ks, e8, c8, kt, ku, kv, e9, fa, pA, kw, fb, pB, pC, A, am int32
	var fc, kx, ky, kz, kA, pD, pE, pF, pG, bF, pH, kB, pI, kC, kD, pJ int32
	var pK, pL, c9, fd, kE, an, pM, kF, kG, fe, da, ao, kH, pN, db, kI int32
	var kJ, pO, kK, kL, bG, dc, bH, kM, ff, fg, kN, pP, o, kO, pQ, bI int32
	var aQ, kP, kQ, kR, kS, pR, fh, pS, kT, pT, pU, kU, pV, kV, dd, kW int32
	var kX, pW, pX, bJ, kY, pY, bK, de, pZ, bL, df, p0, bM, dg, p1, bN int32
	var dh, p2, kZ, di, k0, dj, k1, dk, k2, aR, fi, k3, ap, p3, k4, k5 int32
	var fj, dl, aq, k6, p4, dm, k7, k8, p5, k9, la, bO, dn, bP, lb, fk int32
	var fl, lc, p6, p, ld, p7, bQ, aS, le, lf, lg, lh, p8, fm, p9, li int32
	var qa, qb, lj, qc, lk, do, ll, lm, qd, qe, fn, ln, ar, qf, lo, lp int32
	var fo, dp, as, lq, qg, dq, lr, ls, qh, lt, lu, bR, dr, bS, lv, fp int32
	var fq, lw, qi, q, lx, qj, bT, aT, ly, lz, lA, lB, qk, fr, ql, lC int32
	var qm, qn, lD, qo, lE, ds, lF, lG, qp, qq, fs, ft, fu, fv, E, qr int32
	var lH, qs, qt, qu, lI, qv, qw, lJ, qx, qy, qz, lK, qA, qB, dt, bU int32
	var du, fw, fx, dv, fy, lL, at, qC, lM, lN, fz, dw, au, lO, qD, dx int32
	var lP, lQ, qE, lR, lS, bV, dy, bW, lT, fA, fB, lU, qF, r, lV, qG int32
	var bX, aU, lW, lX, lY, lZ, qH, fC, qI, l1, qJ, qK, l2, qL, l3, dz int32
	var l4, l5, qM, qN, y, qO, l6, l7, l8, s int32
	var l9, ma, mb, mc, fD, fE, md, me, mf, mg, mh, qP, mi, mj, mk, ml int64
	var mm, aD, mn, dA, mo, dB, qQ, qR, mp, F, mq, qS, mr, dC, G, ms float64
	_, _, _, _ = pZ, p0, p1, p2
	mt = m.G0
	t = mt - 128
	m.G0 = t
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) <= uint32(dD) {
		dE = dD
		goto J
	}
	bY = dD
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	fF = mu - 9
	if base.B2i32(23 < uint32(fF))|base.B2i32(int32(1)<<(uint(fF)%32)&8388627 == 0) != 0 {
		dE = bY
		goto J
	}
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	if bZ != w {
		bY = bZ
		goto ay
	}
	av = bZ
	v = w
az:
	if uint32(w) <= uint32(v) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch mH - 34 {
	case 0:
		goto aB
	default:
	case 10:
		goto aC
	case 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto aD
	case 24:
		goto aE
	case 57:
		goto aF
	case 59:
		goto aG
	case 68:
		goto aH
	case 76:
		goto aI
	case 82:
		goto aJ
	case 89:
		goto aK
	case 91:
		goto aL
	}
	dO = 1
	gj = 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if mU == dO {
		s = gj
		goto a
	}
	gk = 1
	gl = *(*int32)(unsafe.Add(a, uint32(P)+120))
	dP = *(*int32)(unsafe.Add(a, uint32(P)+116))
	if uint32(gl) < uint32(dP) {
		goto aM
	}
	dQ = gk
	dR = dO
aN:
	gt = 8459872
	mX = m.G0
	e = mX - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dR
	gu = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, gu, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dQ
	m.StepsLeft = b - 1
	Fn2728(m, e+202, gu, e+32)
	a = m.M
	b = m.StepsLeft
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if mY == 1 {
		goto aO
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, m5, 87, e+16)
	a = m.M
	b = m.StepsLeft
aP:
	m.G0 = e + 224
	s = gj
a:
	m.G0 = t + 128
	m.StepsLeft = b
	return s
J:
	av = dE
	v = dE
	goto az
aA:
	dF = 1
	fG = 12
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mv = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if mv == dF {
		s = fG
		goto a
	}
	fH = 1
	fI = *(*int32)(unsafe.Add(a, uint32(J)+120))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+116))
	if uint32(fI) < uint32(dG) {
		goto aQ
	}
	dH = fH
	dI = dF
aR:
	fP = 8536476
	my = m.G0
	c = my - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dI
	fQ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, fQ, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dH
	m.StepsLeft = b - 1
	Fn2728(m, c+202, fQ, c+32)
	a = m.M
	b = m.StepsLeft
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if mz == 1 {
		goto aS
	}
	mG = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, mG, 87, c+16)
	a = m.M
	b = m.StepsLeft
aT:
	m.G0 = c + 224
	s = fG
	goto a
aQ:
	b0 = fH
	K = fI
	fJ = dF
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch mw - 10 {
	case 0:
		goto aV
	default:
	case 3:
		goto aW
	}
	aV = b0
	b2 = K
	aW = fJ + 1
k:
	fO = b2 + 1
	if uint32(fO) < uint32(dG) {
		b0 = aV
		K = fO
		fJ = aW
		goto aU
	}
	dH = aV
	dI = aW
	goto aR
aV:
	fN = 1
	aV = b0 + fN
	b2 = K
	aW = fN
	goto k
aW:
	b1 = 1
	fK = b0 + b1
	fL = K + b1
	if uint32(dG) <= uint32(fL) {
		aV = fK
		b2 = K
		aW = b1
		goto k
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if mx == 10 {
		goto aX
	}
	fM = K
aY:
	aV = fK
	b2 = fM
	aW = b1
	goto k
aX:
	fM = fL
	goto aY
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aX
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aE
	fR = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fR + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aE + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	fS = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	if fS != 0 {
		goto aZ
	}
a0:
	dJ = 1
K:
	mB = *(*int32)(unsafe.Add(a, uint32(aE+dJ<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = mB
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fV
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dH
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	mD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = fP
	if mC != 0 {
		goto a1
	}
	fW = 8637602
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fW
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	mE = m.G0
	fX = 16
	b3 = mE - fX
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, b3+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = b3 + fX
	fY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fY != 0 {
		goto a3
	}
a4:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if fZ != 0 {
		goto a5
	}
a6:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto aT
aZ:
	fT = 2
	fU = *(*int32)(unsafe.Add(a, uint32(fR)+568))
	if fU == 0 {
		dJ = fT
		goto K
	}
	mA = *(*int32)(unsafe.Add(a, uint32(fS)+296))
	if mA != fU {
		dJ = fT
		goto K
	}
	goto a0
a1:
	fW = mD
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, fY)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	mF = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, fZ, mF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto a6
a7:
	jK = w - L
	if uint32(jK) < 4 {
		I = L
		goto L
	}
	ay = av + 4
	jL = jK
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(eR) < 32 {
		goto f
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	if uint32(eS) < 32 {
		goto f
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ay-2))))
	if uint32(eT) < 32 {
		goto f
	}
	c2 = 34
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ay-3))))
	c3 = 92
	if base.B2i32(eR == c2)|base.B2i32(uint32(eU) < 32)|(base.B2i32(eS == c2)|base.B2i32(eT == c2))|(base.B2i32(eU == c2)|base.B2i32(eU == c3)|(base.B2i32(eT == c3)|base.B2i32(eS == c3)))|base.B2i32(eR == c3) != 0 {
		goto f
	}
	jM = 4
	jN = ay + jM
	jO = jL - jM
	if 3 < uint32(jO) {
		ay = jN
		jL = jO
		goto a8
	}
	I = jN - 3
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	if uint32(w) <= uint32(I) {
		e6 = I
		goto M
	}
	jP = w - I
	bA = I
	jQ = jP
	az = av ^ -1 + I
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if eV == 92 {
		e6 = bA
		goto M
	}
	if eV == 34 {
		goto ba
	}
	if uint32(eV) <= 31 {
		goto bb
	}
	e5 = 1
	kl = bA + e5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kl
	km = jQ - e5
	if km != 0 {
		bA = kl
		jQ = km
		az = az + e5
		goto a9
	}
	e6 = I + jP
M:
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kn = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = kn
	*(*int64)(unsafe.Add(a, uint32(t)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 25954168
	pq = 8
	*(*uint8)(unsafe.Add(a, uint32(t)+120)) = uint8(pq)
	e7 = t + 32
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = e7
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = kn | 1
	ko = t + 12
	bE = e6
	kp = w
	aB = L
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aB) < uint32(bE) {
		goto bd
	}
	A = bE
	am = kp
be:
	if uint32(am) <= uint32(A) {
		goto l
	}
	fc = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fc
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if kx != 92 {
		goto bf
	}
	if uint32(am) <= uint32(fc) {
		goto l
	}
	bJ = A + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ
	kY = 34
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	switch pY - kY {
	case 0:
		E = kY
		goto c
	default:
	case 13:
		goto bg
	case 58:
		goto bh
	case 64:
		goto bi
	case 68:
		goto bj
	case 76:
		goto bk
	case 80:
		goto bl
	case 82:
		goto bm
	case 83:
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fc
	fn = 1
	ln = 12
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if qf == fn {
		y = ln
		goto b
	}
	lo = 1
	lp = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	if uint32(lp) < uint32(fo) {
		goto bo
	}
	fp = lo
	fq = fn
bp:
	lw = 8459893
	qi = m.G0
	q = qi - 224
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = fq
	lx = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, q+213, lx, q+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = fp
	m.StepsLeft = b - 1
	Fn2728(m, q+202, lx, q+32)
	a = m.M
	b = m.StepsLeft
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if qj == 1 {
		goto bq
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lw
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = q + 213
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 202
	m.StepsLeft = b - 1
	Fn1069(m, qq, 87, q+16)
	a = m.M
	b = m.StepsLeft
br:
	m.G0 = q + 224
	y = ln
b:
	qO = *(*int32)(unsafe.Add(a, uint32(t)+112))
	switch qO - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		s = y
		goto a
	}
aD:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bd != 45 {
		goto bu
	}
	cp = av + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	if cp == w {
		goto bv
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	x = cp
	hD = nQ
bw:
	if 10 <= uint32((hD-48)&255) {
		goto bx
	}
	cu = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cu
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(n3 == 48)|base.B2i32(uint32(w) <= uint32(cu)) != 0 {
		z = cu
		goto N
	}
	cv = cu
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if 9 < uint32((n4-48)&255) {
		z = cv
		goto N
	}
	ed = cv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ed
	if ed != w {
		cv = ed
		goto by
	}
	z = w
N:
	if z != w {
		goto bz
	}
bA:
	if uint32(z-x) <= 15 {
		goto bB
	}
	h0 = 10
	h1 = t + 124
	cw = t + 8
	mn = float64(0)
	if uint32(z) <= uint32(x) {
		goto bC
	}
	bh = x
	dA = mn
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	eg = bi - 48
	eh = 255
	n7 = base.B2i32(uint32(eg&eh) < 10)
	if n7|base.B2i32(uint32((bi&-33-65)&eh) < 26) == 0 {
		goto bE
	}
	if uint32(eg&eh) < 10 {
		ei = eg
		goto O
	}
	if uint32((bi-65)&255) <= 25 {
		goto bF
	}
	ei = bi - 87
O:
	h2 = ei & 255
	if h0 <= h2 {
		ej = bh
		dB = dA
		goto P
	}
	mo = base.F64_add(base.F64_mul(dA, base.F64_convert_i32_u(h0)), base.F64_convert_i32_u(h2))
	h3 = bh + 1
	if h3 != z {
		bh = h3
		dA = mo
		goto bD
	}
	ej = z
	dB = mo
P:
	*(*int32)(unsafe.Add(a, uint32(h1))) = ej
	*(*float64)(unsafe.Add(a, uint32(cw))) = dB
	if base.F64_lt(dB, float64(9.007199254740992e+15)) != 0 {
		ek = 1
		goto Q
	}
	ek = 0
Q:
	if ek != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+124))
	n8 = m.G0
	u = n8 - 96
	m.G0 = u
	cx = bj - x
	if x == bj {
		goto S
	}
	el = x
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if n9 != 95 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 137438953472
	h5 = u + 20
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h5
	h6 = 0
	if 33 <= uint32(cx) {
		goto bI
	}
	h7 = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h7 + cx
	if uint32(x) < uint32(bj) {
		goto bK
	}
	ib = h6
bL:
	od = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = fD
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eo
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = fD
	*(*int64)(unsafe.Add(a, uint32(u)+80)) = fD
	*(*uint16)(unsafe.Add(a, uint32(u)+88)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = eo
	m.StepsLeft = b - 1
	qQ = Fn10893(m, u+56, od, ib, u+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cw))) = qQ
	ep = 1
bM:
	ic = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ic == h5 {
		er = ep
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, ic)
	a = m.M
	b = m.StepsLeft
	er = ep
T:
	m.G0 = u + 96
	if er != 0 {
		goto R
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	m.StepsLeft = b - 1
	Fn6684(m, of)
	a = m.M
	b = m.StepsLeft
	s = 11
	goto a
aJ:
	if uint32(w-v) < 4 {
		goto m
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if nB != 114 {
		goto m
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if nC != 117 {
		goto m
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if nD == 101 {
		goto bN
	}
m:
	d3 = 1
	hj = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if nE == d3 {
		s = hj
		goto a
	}
	hk = 1
	hl = *(*int32)(unsafe.Add(a, uint32(V)+120))
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+116))
	if uint32(hl) < uint32(d4) {
		goto bO
	}
	d5 = hk
	d6 = d3
bP:
	hs = 8521471
	nH = m.G0
	h = nH - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = d6
	ht = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, ht, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d5
	m.StepsLeft = b - 1
	Fn2728(m, h+202, ht, h+32)
	a = m.M
	b = m.StepsLeft
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if nI == 1 {
		goto bQ
	}
	nP = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hs
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, nP, 87, h+16)
	a = m.M
	b = m.StepsLeft
bR:
	m.G0 = h + 224
	s = hj
	goto a
aH:
	if uint32(w-v) < 5 {
		goto g
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if nl != 97 {
		goto g
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if nm != 108 {
		goto g
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if nn != 115 {
		goto g
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if no == 101 {
		goto bS
	}
g:
	dY = 1
	gZ = 12
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	np = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if np == dY {
		s = gZ
		goto a
	}
	g0 = 1
	g1 = *(*int32)(unsafe.Add(a, uint32(T)+120))
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+116))
	if uint32(g1) < uint32(dZ) {
		goto bT
	}
	d0 = g0
	d1 = dY
bU:
	g8 = 8521471
	ns = m.G0
	g = ns - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d1
	g9 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, g9, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d0
	m.StepsLeft = b - 1
	Fn2728(m, g+202, g9, g+32)
	a = m.M
	b = m.StepsLeft
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if nt == 1 {
		goto bV
	}
	nA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g8
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, nA, 87, g+16)
	a = m.M
	b = m.StepsLeft
bW:
	m.G0 = g + 224
	s = gZ
	goto a
aI:
	if uint32(w-v) < 4 {
		goto n
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if m6 != 117 {
		goto n
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if m7 != 108 {
		goto n
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if m8 == 108 {
		goto bX
	}
n:
	dT = 1
	gE = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m9 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if m9 == dT {
		s = gE
		goto a
	}
	gF = 1
	gG = *(*int32)(unsafe.Add(a, uint32(R)+120))
	dU = *(*int32)(unsafe.Add(a, uint32(R)+116))
	if uint32(gG) < uint32(dU) {
		goto bY
	}
	dV = gF
	dW = dT
bZ:
	gN = 8521471
	nc = m.G0
	f = nc - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dW
	gO = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, gO, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dV
	m.StepsLeft = b - 1
	Fn2728(m, f+202, gO, f+32)
	a = m.M
	b = m.StepsLeft
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if nd == 1 {
		goto b0
	}
	nk = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gN
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, nk, 87, f+16)
	a = m.M
	b = m.StepsLeft
b1:
	m.G0 = f + 224
	s = gE
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	s = 5
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	s = 6
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	s = 7
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	s = 8
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	s = 10
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	s = 9
	goto a
aB:
	L = av + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	if w != L {
		goto a7
	}
	f0 = 12
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mI = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if mI == 1 {
		s = f0
		goto a
	}
	b4 = 1
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+120))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+116))
	if uint32(f1) < uint32(dK) {
		goto b2
	}
	dL = b4
	dM = b4
b3:
	f8 = 8482690
	mL = m.G0
	d = mL - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dM
	f9 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, f9, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dL
	m.StepsLeft = b - 1
	Fn2728(m, d+202, f9, d+32)
	a = m.M
	b = m.StepsLeft
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if mM == 1 {
		goto b4
	}
	mT = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f8
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, mT, 87, d+16)
	a = m.M
	b = m.StepsLeft
b5:
	m.G0 = d + 224
	s = f0
	goto a
b2:
	b5 = b4
	O = f1
	f2 = b4
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch mJ - 10 {
	case 0:
		goto b7
	default:
	case 3:
		goto b8
	}
	aY = b5
	b7 = O
	aZ = f2 + 1
o:
	f7 = b7 + 1
	if uint32(f7) < uint32(dK) {
		b5 = aY
		O = f7
		f2 = aZ
		goto b6
	}
	dL = aY
	dM = aZ
	goto b3
b7:
	f6 = 1
	aY = b5 + f6
	b7 = O
	aZ = f6
	goto o
b8:
	b6 = 1
	f3 = b5 + b6
	f4 = O + b6
	if uint32(dK) <= uint32(f4) {
		aY = f3
		b7 = O
		aZ = b6
		goto o
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if mK == 10 {
		goto b9
	}
	f5 = O
ca:
	aY = f3
	b7 = f5
	aZ = b6
	goto o
b9:
	f5 = f4
	goto ca
b4:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = a0
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aF
	ga = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = ga + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aF + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	gb = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	if gb != 0 {
		goto cb
	}
cc:
	dN = 1
U:
	mO = *(*int32)(unsafe.Add(a, uint32(aF+dN<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = mO
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(ge)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ge
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dM
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dL
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	mQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = f8
	if mP != 0 {
		goto cd
	}
	gf = 8637602
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gf
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	mR = m.G0
	gg = 16
	b8 = mR - gg
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, b8+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = b8 + gg
	gh = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gh != 0 {
		goto cf
	}
cg:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if gi != 0 {
		goto ch
	}
ci:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto b5
cb:
	gc = 2
	gd = *(*int32)(unsafe.Add(a, uint32(ga)+568))
	if gd == 0 {
		dN = gc
		goto U
	}
	mN = *(*int32)(unsafe.Add(a, uint32(gb)+296))
	if mN != gd {
		dN = gc
		goto U
	}
	goto cc
cd:
	gf = mQ
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn1062(m, gh)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	mS = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, gi, mS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto ci
aM:
	b9 = gk
	Q = gl
	gm = dO
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch mV - 10 {
	case 0:
		goto ck
	default:
	case 3:
		goto cl
	}
	a1 = b9
	cb = Q
	a2 = gm + 1
p:
	gs = cb + 1
	if uint32(gs) < uint32(dP) {
		b9 = a1
		Q = gs
		gm = a2
		goto cj
	}
	dQ = a1
	dR = a2
	goto aN
ck:
	gr = 1
	a1 = b9 + gr
	cb = Q
	a2 = gr
	goto p
cl:
	ca = 1
	gn = b9 + ca
	gp = Q + ca
	if uint32(dP) <= uint32(gp) {
		a1 = gn
		cb = Q
		a2 = ca
		goto p
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if mW == 10 {
		goto cm
	}
	gq = Q
cn:
	a1 = gn
	cb = gq
	a2 = ca
	goto p
cm:
	gq = gp
	goto cn
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = a3
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = aG
	gv = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = gv + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = aG + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if gw != 0 {
		goto co
	}
cp:
	dS = 1
V:
	m0 = *(*int32)(unsafe.Add(a, uint32(aG+dS<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = m0
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = gz
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dR
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dQ
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	m2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = gt
	if m1 != 0 {
		goto cq
	}
	gA = 8637602
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = gA
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	m3 = m.G0
	gB = 16
	cc = m3 - gB
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, cc+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cc + gB
	gC = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if gC != 0 {
		goto cs
	}
ct:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if gD != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto aP
co:
	gx = 2
	gy = *(*int32)(unsafe.Add(a, uint32(gv)+568))
	if gy == 0 {
		dS = gx
		goto V
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(gw)+296))
	if mZ != gy {
		dS = gx
		goto V
	}
	goto cp
cq:
	gA = m2
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn1062(m, gC)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, gD, m4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto cv
bX:
	gY = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + gY
	s = gY
	goto a
bY:
	cd = gF
	S = gG
	gH = dT
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch na - 10 {
	case 0:
		goto cx
	default:
	case 3:
		goto cy
	}
	a4 = cd
	cf = S
	a5 = gH + 1
q:
	gM = cf + 1
	if uint32(gM) < uint32(dU) {
		cd = a4
		S = gM
		gH = a5
		goto cw
	}
	dV = a4
	dW = a5
	goto bZ
cx:
	gL = 1
	a4 = cd + gL
	cf = S
	a5 = gL
	goto q
cy:
	ce = 1
	gI = cd + ce
	gJ = S + ce
	if uint32(dU) <= uint32(gJ) {
		a4 = gI
		cf = S
		a5 = ce
		goto q
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if nb == 10 {
		goto cz
	}
	gK = S
cA:
	a4 = gI
	cf = gK
	a5 = ce
	goto q
cz:
	gK = gJ
	goto cA
b0:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = a6
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aH
	gP = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = gP + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = aH + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	if gQ != 0 {
		goto cB
	}
cC:
	dX = 1
W:
	nf = *(*int32)(unsafe.Add(a, uint32(aH+dX<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = nf
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(gT)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = gT
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dW
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dV
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	nh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if ng != 0 {
		goto cD
	}
	gU = 8637602
cE:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = gU
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	ni = m.G0
	gV = 16
	cg = ni - gV
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, cg+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cg + gV
	gW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if gW != 0 {
		goto cF
	}
cG:
	gX = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if gX != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto b1
cB:
	gR = 2
	gS = *(*int32)(unsafe.Add(a, uint32(gP)+568))
	if gS == 0 {
		dX = gR
		goto W
	}
	ne = *(*int32)(unsafe.Add(a, uint32(gQ)+296))
	if ne != gS {
		dX = gR
		goto W
	}
	goto cC
cD:
	gU = nh
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1062(m, gW)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	nj = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, gX, nj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto cI
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 5
	s = 3
	goto a
bT:
	ch = g0
	U = g1
	g2 = dY
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch nq - 10 {
	case 0:
		goto cK
	default:
	case 3:
		goto cL
	}
	a7 = ch
	cj = U
	a8 = g2 + 1
r:
	g7 = cj + 1
	if uint32(g7) < uint32(dZ) {
		ch = a7
		U = g7
		g2 = a8
		goto cJ
	}
	d0 = a7
	d1 = a8
	goto bU
cK:
	g6 = 1
	a7 = ch + g6
	cj = U
	a8 = g6
	goto r
cL:
	ci = 1
	g3 = ch + ci
	g4 = U + ci
	if uint32(dZ) <= uint32(g4) {
		a7 = g3
		cj = U
		a8 = ci
		goto r
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if nr == 10 {
		goto cM
	}
	g5 = U
cN:
	a7 = g3
	cj = g5
	a8 = ci
	goto r
cM:
	g5 = g4
	goto cN
bV:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = a9
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = aI
	ha = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = ha + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = aI + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	hb = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if hb != 0 {
		goto cO
	}
cP:
	d2 = 1
X:
	nv = *(*int32)(unsafe.Add(a, uint32(aI+d2<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = nv
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(he)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = he
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = d1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = d0
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	nx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = g8
	if nw != 0 {
		goto cQ
	}
	hf = 8637602
cR:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = hf
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	ny = m.G0
	hg = 16
	ck = ny - hg
	m.G0 = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, ck+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ck + hg
	hh = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if hh != 0 {
		goto cS
	}
cT:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if hi != 0 {
		goto cU
	}
cV:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto bW
cO:
	hc = 2
	hd = *(*int32)(unsafe.Add(a, uint32(ha)+568))
	if hd == 0 {
		d2 = hc
		goto X
	}
	nu = *(*int32)(unsafe.Add(a, uint32(hb)+296))
	if nu != hd {
		d2 = hc
		goto X
	}
	goto cP
cQ:
	hf = nx
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	nz = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, hi, nz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto cV
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 4
	s = 2
	goto a
bO:
	cl = hk
	W = hl
	hm = d3
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch nF - 10 {
	case 0:
		goto cX
	default:
	case 3:
		goto cY
	}
	ba = cl
	cn = W
	bb = hm + 1
s:
	hr = cn + 1
	if uint32(hr) < uint32(d4) {
		cl = ba
		W = hr
		hm = bb
		goto cW
	}
	d5 = ba
	d6 = bb
	goto bP
cX:
	hq = 1
	ba = cl + hq
	cn = W
	bb = hq
	goto s
cY:
	cm = 1
	hn = cl + cm
	ho = W + cm
	if uint32(d4) <= uint32(ho) {
		ba = hn
		cn = W
		bb = cm
		goto s
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if nG == 10 {
		goto cZ
	}
	hp = W
c0:
	ba = hn
	cn = hp
	bb = cm
	goto s
cZ:
	hp = ho
	goto c0
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = bc
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = aJ
	hu = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = hu + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = aJ + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	hv = *(*int32)(unsafe.Add(a, uint32(aJ)+88))
	if hv != 0 {
		goto c1
	}
c2:
	d7 = 1
Y:
	nK = *(*int32)(unsafe.Add(a, uint32(aJ+d7<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = nK
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = hy
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = d6
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = d5
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(V)+12)))
	nM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = hs
	if nL != 0 {
		goto c3
	}
	hz = 8637602
c4:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = hz
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	nN = m.G0
	hA = 16
	co = nN - hA
	m.G0 = co
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, co+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = co + hA
	hB = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if hB != 0 {
		goto c5
	}
c6:
	hC = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if hC != 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto bR
c1:
	hw = 2
	hx = *(*int32)(unsafe.Add(a, uint32(hu)+568))
	if hx == 0 {
		d7 = hw
		goto Y
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(hv)+296))
	if nJ != hx {
		d7 = hw
		goto Y
	}
	goto c2
c3:
	hz = nM
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	nO = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, hC, nO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto c8
bv:
	jr = 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oX = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if oX == 1 {
		s = jr
		goto a
	}
	cX = 1
	js = *(*int32)(unsafe.Add(a, uint32(ai)+120))
	eN = *(*int32)(unsafe.Add(a, uint32(ai)+116))
	if uint32(js) < uint32(eN) {
		goto c9
	}
	eO = cX
	eP = cX
da:
	jz = 8476654
	o0 = m.G0
	l = o0 - 224
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = eP
	jA = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, l+213, jA, l+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = eO
	m.StepsLeft = b - 1
	Fn2728(m, l+202, jA, l+32)
	a = m.M
	b = m.StepsLeft
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if o1 == 1 {
		goto db
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = jz
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l + 213
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 202
	m.StepsLeft = b - 1
	Fn1069(m, o8, 87, l+16)
	a = m.M
	b = m.StepsLeft
dc:
	m.G0 = l + 224
	s = jr
	goto a
bu:
	x = av
	hD = bd
	goto bw
bx:
	d8 = 1
	hE = 12
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nR = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if nR == d8 {
		s = hE
		goto a
	}
	hF = 1
	hG = *(*int32)(unsafe.Add(a, uint32(X)+120))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+116))
	if uint32(hG) < uint32(d9) {
		goto dd
	}
	ea = hF
	eb = d8
de:
	hN = 8422631
	nU = m.G0
	i = nU - 224
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = eb
	hO = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i+213, hO, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ea
	m.StepsLeft = b - 1
	Fn2728(m, i+202, hO, i+32)
	a = m.M
	b = m.StepsLeft
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if nV == 1 {
		goto df
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hN
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 213
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 202
	m.StepsLeft = b - 1
	Fn1069(m, n2, 87, i+16)
	a = m.M
	b = m.StepsLeft
dg:
	m.G0 = i + 224
	s = hE
	goto a
dd:
	cq = hF
	Y = hG
	hH = d8
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	switch nS - 10 {
	case 0:
		goto di
	default:
	case 3:
		goto dj
	}
	be = cq
	cs = Y
	bf = hH + 1
t:
	hM = cs + 1
	if uint32(hM) < uint32(d9) {
		cq = be
		Y = hM
		hH = bf
		goto dh
	}
	ea = be
	eb = bf
	goto de
di:
	hL = 1
	be = cq + hL
	cs = Y
	bf = hL
	goto t
dj:
	cr = 1
	hI = cq + cr
	hJ = Y + cr
	if uint32(d9) <= uint32(hJ) {
		be = hI
		cs = Y
		bf = cr
		goto t
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if nT == 10 {
		goto dk
	}
	hK = Y
dl:
	be = hI
	cs = hK
	bf = cr
	goto t
dk:
	hK = hJ
	goto dl
df:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = bg
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aK
	hP = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = hP + 7456
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(i)+164)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(i)+172)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = aK + 184
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = i + 88
	hQ = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if hQ != 0 {
		goto dm
	}
dn:
	ec = 1
Z:
	nX = *(*int32)(unsafe.Add(a, uint32(aK+ec<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = nX
	hT = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(hT)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = hT
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = eb
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ea
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+12)))
	nZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = hN
	if nY != 0 {
		goto do
	}
	hU = 8637602
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hU
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 202
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 213
	n0 = m.G0
	hV = 16
	ct = n0 - hV
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = i
	m.StepsLeft = b - 1
	Fn6544(m, i+88, i+60, 0, 87, ct+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ct + hV
	hW = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if hW != 0 {
		goto dq
	}
dr:
	hX = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if hX != 0 {
		goto ds
	}
dt:
	m.StepsLeft = b - 1
	Fn3107(m, i+88)
	a = m.M
	b = m.StepsLeft
	goto dg
dm:
	hR = 2
	hS = *(*int32)(unsafe.Add(a, uint32(hP)+568))
	if hS == 0 {
		ec = hR
		goto Z
	}
	nW = *(*int32)(unsafe.Add(a, uint32(hQ)+296))
	if nW != hS {
		ec = hR
		goto Z
	}
	goto dn
do:
	hU = nZ
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1062(m, hW)
	a = m.M
	b = m.StepsLeft
	goto dr
ds:
	n1 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	m.StepsLeft = b - 1
	Fn3111(m, i+88, hX, n1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	goto dt
du:
	eL = 1
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oU = *(*int32)(unsafe.Add(a, uint32(cT)+24))
	if oU != eL {
		goto dv
	}
dw:
	s = 12
	goto a
dx:
	eJ = 1
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(cP)+24))
	if oR != eJ {
		goto dy
	}
dz:
	s = 12
	goto a
h:
	eE = t + 8
	oN = m.G0
	B = oN - 48
	m.G0 = B
	if uint32(ae) <= uint32(x) {
		af = x
		goto u
	}
	bs = x
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	if 0 <= eF {
		goto dB
	}
	if eF != -96 {
		af = bs
		goto u
	}
dC:
	i3 = bs + 1
	if i3 != ae {
		bs = i3
		goto dA
	}
	af = ae
u:
	eG = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+40)) = uint16(eG)
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = mh
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = mh
	i4 = 4
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eG
	i5 = ae - af
	m.StepsLeft = b - 1
	qS = Fn10893(m, B+8, af, i5, B+i4)
	a = m.M
	b = m.StepsLeft
	i6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if eG < i6 {
		goto dD
	}
	if uint32(i5) < 8 {
		goto v
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cO = af + (base.B2i32(eH == 45) | base.B2i32(eH == 43))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if base.B2i32(oP != 73)|base.B2i32(uint32(ae-cO) < 8) != 0 {
		goto v
	}
	qP = *(*int64)(unsafe.Add(a, uint32(cO)))
	if qP != 8751735898823355977 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = cO + 8
	if eH == 45 {
		goto dE
	}
	mr = math.Float64frombits(uint64(0x7ff0000000000000))
dF:
	dC = mr
aa:
	m.G0 = B + 48
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 45 {
		goto dG
	}
	G = dC
dH:
	mi = base.I64_reinterpret_f64(G)
	mj = mi & 9223372036854775807
	mk = 9218868437227405312
	eI = 0
	if base.B2i32(mi == int64(-9223372036854775807-1))|base.B2i32(mj == mk)|base.B2i32(uint64(mk) < uint64(mj))|base.B2i32(base.F64_ge(G, float64(-2.147483648e+09)) == eI)|(base.B2i32(base.F64_le(G, float64(2.147483647e+09)) == eI)|base.F64_ne(G, base.F64_trunc(G))) == eI {
		goto dI
	}
	if base.F64_ne(G, G) != 0 {
		goto dJ
	}
	ms = G
dK:
	ml = base.I64_reinterpret_f64(ms)
dL:
	*(*int64)(unsafe.Add(a, uint32(oQ)+16)) = ml
	s = 1
	goto a
dM:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	switch i0 - 43 {
	case 0, 2:
		goto dN
	default:
		i1 = cD
		i2 = i0
	}
dO:
	if 9 < uint32((i2-48)&255) {
		goto du
	}
	ax = i1 + 1
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	if uint32(w) <= uint32(ax) {
		ae = ax
		goto h
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if uint32((oM-48)&255) < 10 {
		ax = ax + 1
		goto dP
	}
	ae = ax
	goto h
dQ:
	eC = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oI = *(*int32)(unsafe.Add(a, uint32(cJ)+24))
	if oI != eC {
		goto dR
	}
dS:
	s = 12
	goto a
i:
	if uint32(w) <= uint32(H) {
		ae = H
		goto h
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ov|32 != 101 {
		ae = H
		goto h
	}
	cD = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	if w != cD {
		goto dM
	}
	ix = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ow = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if ow == 1 {
		s = ix
		goto a
	}
	cE = 1
	iy = *(*int32)(unsafe.Add(a, uint32(ab)+120))
	ey = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	if uint32(iy) < uint32(ey) {
		goto dT
	}
	ez = cE
	eA = cE
dU:
	iF = 8455634
	oz = m.G0
	k = oz - 224
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eA
	iG = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, k+213, iG, k+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ez
	m.StepsLeft = b - 1
	Fn2728(m, k+202, iG, k+32)
	a = m.M
	b = m.StepsLeft
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if oA == 1 {
		goto dV
	}
	oH = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iF
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 213
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 202
	m.StepsLeft = b - 1
	Fn1069(m, oH, 87, k+16)
	a = m.M
	b = m.StepsLeft
dW:
	m.G0 = k + 224
	s = ix
	goto a
dX:
	if uint32(w) <= uint32(z) {
		H = z
		goto i
	}
	et = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = et
	if w == et {
		goto dY
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if 9 < uint32((ot-48)&255) {
		goto dQ
	}
	aw = z + 2
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	if uint32(w) <= uint32(aw) {
		H = aw
		goto i
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32((ou-48)&255) < 10 {
		aw = aw + 1
		goto dZ
	}
	H = aw
	goto i
bz:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ee == 46 {
		goto dX
	}
	if base.B2i32(ee == 69)|base.B2i32(ee == 101) != 0 {
		H = z
		goto i
	}
	goto bA
bB:
	ef = x
	l9 = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	ma = l9*10 + base.I64_extend_i32_u(n5-48)&255
	hY = ef + 1
	if uint32(hY) < uint32(z) {
		ef = hY
		l9 = ma
		goto d0
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mm = base.F64_convert_i64_u(ma)
	if bd == 45 {
		goto d1
	}
	aD = mm
d2:
	mb = base.I64_reinterpret_f64(aD)
	hZ = 0
	if base.B2i32(mb == int64(-9223372036854775807-1))|base.B2i32(base.F64_ge(aD, float64(-2.147483648e+09)) == hZ)|(base.B2i32(base.F64_le(aD, float64(2.147483647e+09)) == hZ)|base.F64_ne(aD, base.F64_trunc(aD))) != 0 {
		goto d3
	}
	mc = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(aD)) | -541165879296
d4:
	*(*int64)(unsafe.Add(a, uint32(n6)+16)) = mc
	s = 1
	goto a
d1:
	aD = base.F64_neg(mm)
	goto d2
d3:
	mc = mb
	goto d4
R:
	og = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mp = *(*float64)(unsafe.Add(a, uint32(t)+8))
	if bd == 45 {
		goto d5
	}
	F = mp
d6:
	md = base.I64_reinterpret_f64(F)
	me = md & 9223372036854775807
	mf = 9218868437227405312
	es = 0
	if base.B2i32(md == int64(-9223372036854775807-1))|base.B2i32(me == mf)|base.B2i32(uint64(mf) < uint64(me))|base.B2i32(base.F64_ge(F, float64(-2.147483648e+09)) == es)|(base.B2i32(base.F64_le(F, float64(2.147483647e+09)) == es)|base.F64_ne(F, base.F64_trunc(F))) == es {
		goto d7
	}
	if base.F64_ne(F, F) != 0 {
		goto d8
	}
	mq = F
d9:
	mg = base.I64_reinterpret_f64(mq)
ea:
	*(*int64)(unsafe.Add(a, uint32(og)+16)) = mg
	s = 1
	goto a
eb:
	*(*float64)(unsafe.Add(a, uint32(cw))) = mn
	ek = 1
	goto Q
bC:
	*(*int32)(unsafe.Add(a, uint32(h1))) = x
	goto eb
bE:
	ej = bh
	dB = dA
	goto P
bF:
	ei = bi - 55
	goto O
ec:
	m.StepsLeft = b - 1
	Fn10874(m, aL, h9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fE
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fE
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = fE
	*(*uint16)(unsafe.Add(a, uint32(u)+40)) = uint16(eq)
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eq
	m.StepsLeft = b - 1
	qR = Fn10893(m, u+8, x, cx, u+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cw))) = qR
	er = 1
	goto T
bH:
	h4 = el + 1
	if bj != h4 {
		el = h4
		goto bG
	}
	goto S
bI:
	m.StepsLeft = b - 1
	oa = Fn1773(m, u+8, cx)
	a = m.M
	b = m.StepsLeft
	if oa != 0 {
		ob = *(*int32)(unsafe.Add(a, uint32(u)+12))
		h7 = ob
		goto bJ
	}
	ep = 0
	goto bM
bK:
	em = x
	aL = h6
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if h8 != 95 {
		goto ee
	}
	en = aL
ef:
	ia = em + 1
	if ia != bj {
		em = ia
		aL = en
		goto ed
	}
	ib = en
	goto bL
ee:
	h9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(h9) <= uint32(aL) {
		goto ec
	}
	oc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*uint8)(unsafe.Add(a, uint32(oc+aL))) = uint8(h8)
	en = aL + 1
	goto ef
d5:
	F = base.F64_neg(mp)
	goto d6
d7:
	mg = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(F)) | -541165879296
	goto ea
d8:
	mq = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d9
dY:
	id = 12
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oh = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if oh == 1 {
		s = id
		goto a
	}
	cy = 1
	ie = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(Z)+116))
	if uint32(ie) < uint32(eu) {
		goto eg
	}
	ev = cy
	ew = cy
eh:
	im = 8411268
	ok = m.G0
	j = ok - 224
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ew
	in = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, j+213, in, j+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ev
	m.StepsLeft = b - 1
	Fn2728(m, j+202, in, j+32)
	a = m.M
	b = m.StepsLeft
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if ol == 1 {
		goto ei
	}
	os = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 213
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 202
	m.StepsLeft = b - 1
	Fn1069(m, os, 87, j+16)
	a = m.M
	b = m.StepsLeft
ej:
	m.G0 = j + 224
	s = id
	goto a
eg:
	cz = cy
	aa = ie
	ig = cy
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	switch oi - 10 {
	case 0:
		goto el
	default:
	case 3:
		goto em
	}
	bk = cz
	cB = aa
	bl = ig + 1
w:
	il = cB + 1
	if uint32(il) < uint32(eu) {
		cz = bk
		aa = il
		ig = bl
		goto ek
	}
	ev = bk
	ew = bl
	goto eh
el:
	ik = 1
	bk = cz + ik
	cB = aa
	bl = ik
	goto w
em:
	cA = 1
	ih = cz + cA
	ii = aa + cA
	if uint32(eu) <= uint32(ii) {
		bk = ih
		cB = aa
		bl = cA
		goto w
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if oj == 10 {
		goto en
	}
	ij = aa
eo:
	bk = ih
	cB = ij
	bl = cA
	goto w
en:
	ij = ii
	goto eo
ei:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = bm
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aM
	io = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = io + 7456
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(j)+92)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = aM + 184
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = j + 88
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if ip != 0 {
		goto ep
	}
eq:
	ex = 1
ab:
	on = *(*int32)(unsafe.Add(a, uint32(aM+ex<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = on
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(is)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = is
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = ew
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = ev
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	op = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = im
	if oo != 0 {
		goto er
	}
	it = 8637602
es:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = it
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 202
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 213
	oq = m.G0
	iu = 16
	cC = oq - iu
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = j
	m.StepsLeft = b - 1
	Fn6544(m, j+88, j+60, 0, 87, cC+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cC + iu
	iv = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if iv != 0 {
		goto et
	}
eu:
	iw = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if iw != 0 {
		goto ev
	}
ew:
	m.StepsLeft = b - 1
	Fn3107(m, j+88)
	a = m.M
	b = m.StepsLeft
	goto ej
ep:
	iq = 2
	ir = *(*int32)(unsafe.Add(a, uint32(io)+568))
	if ir == 0 {
		ex = iq
		goto ab
	}
	om = *(*int32)(unsafe.Add(a, uint32(ip)+296))
	if om != ir {
		ex = iq
		goto ab
	}
	goto eq
er:
	it = op
	goto es
et:
	m.StepsLeft = b - 1
	Fn1062(m, iv)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	or = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	Fn3111(m, j+88, iw, or)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	goto ew
dT:
	cF = cE
	ac = iy
	iz = cE
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch ox - 10 {
	case 0:
		goto ey
	default:
	case 3:
		goto ez
	}
	bn = cF
	cH = ac
	bo = iz + 1
x:
	iE = cH + 1
	if uint32(iE) < uint32(ey) {
		cF = bn
		ac = iE
		iz = bo
		goto ex
	}
	ez = bn
	eA = bo
	goto dU
ey:
	iD = 1
	bn = cF + iD
	cH = ac
	bo = iD
	goto x
ez:
	cG = 1
	iA = cF + cG
	iB = ac + cG
	if uint32(ey) <= uint32(iB) {
		bn = iA
		cH = ac
		bo = cG
		goto x
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if oy == 10 {
		goto eA
	}
	iC = ac
eB:
	bn = iA
	cH = iC
	bo = cG
	goto x
eA:
	iC = iB
	goto eB
dV:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = bp
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aN
	iH = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = iH + 7456
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(k)+172)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = aN + 184
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = k + 88
	iI = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	if iI != 0 {
		goto eC
	}
eD:
	eB = 1
ac:
	oC = *(*int32)(unsafe.Add(a, uint32(aN+eB<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = oC
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = iL
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = eA
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = ez
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+12)))
	oE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = iF
	if oD != 0 {
		goto eE
	}
	iM = 8637602
eF:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = iM
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 202
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 213
	oF = m.G0
	iN = 16
	cI = oF - iN
	m.G0 = cI
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = k
	m.StepsLeft = b - 1
	Fn6544(m, k+88, k+60, 0, 87, cI+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cI + iN
	iO = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if iO != 0 {
		goto eG
	}
eH:
	iP = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if iP != 0 {
		goto eI
	}
eJ:
	m.StepsLeft = b - 1
	Fn3107(m, k+88)
	a = m.M
	b = m.StepsLeft
	goto dW
eC:
	iJ = 2
	iK = *(*int32)(unsafe.Add(a, uint32(iH)+568))
	if iK == 0 {
		eB = iJ
		goto ac
	}
	oB = *(*int32)(unsafe.Add(a, uint32(iI)+296))
	if oB != iK {
		eB = iJ
		goto ac
	}
	goto eD
eE:
	iM = oE
	goto eF
eG:
	m.StepsLeft = b - 1
	Fn1062(m, iO)
	a = m.M
	b = m.StepsLeft
	goto eH
eI:
	oG = *(*int32)(unsafe.Add(a, uint32(k)+196))
	m.StepsLeft = b - 1
	Fn3111(m, k+88, iP, oG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	goto eJ
dR:
	iQ = 1
	iR = *(*int32)(unsafe.Add(a, uint32(cJ)+120))
	eD = *(*int32)(unsafe.Add(a, uint32(cJ)+116))
	if uint32(iR) < uint32(eD) {
		goto eK
	}
	iY = eC
	iZ = iQ
eL:
	m.StepsLeft = b - 1
	Fn6818(m, cJ, 8463657, iZ, iY)
	a = m.M
	b = m.StepsLeft
	goto dS
eK:
	ad = iR
	iS = eC
	cK = iQ
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	switch oJ - 10 {
	case 0:
		goto eN
	default:
	case 3:
		goto eO
	}
	cM = ad
	bq = iS + 1
	br = cK
y:
	iX = cM + 1
	if uint32(iX) < uint32(eD) {
		ad = iX
		iS = bq
		cK = br
		goto eM
	}
	iY = bq
	iZ = br
	goto eL
eN:
	iW = 1
	cM = ad
	bq = iW
	br = cK + iW
	goto y
eO:
	cL = 1
	iT = cK + cL
	iU = ad + cL
	if uint32(eD) <= uint32(iU) {
		cM = ad
		bq = cL
		br = iT
		goto y
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if oK == 10 {
		goto eP
	}
	iV = ad
eQ:
	cM = iV
	bq = cL
	br = iT
	goto y
eP:
	iV = iU
	goto eQ
dN:
	cN = H + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN
	if w == cN {
		goto dx
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	i1 = cN
	i2 = oL
	goto dO
dB:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[27]))))
	if oO != 0 {
		goto dC
	}
	af = bs
	goto u
dD:
	*(*int32)(unsafe.Add(a, uint32(eE))) = af + i6
	dC = qS
	goto aa
v:
	*(*int32)(unsafe.Add(a, uint32(eE))) = x
	dC = float64(0)
	goto aa
dE:
	mr = math.Float64frombits(uint64(0xfff0000000000000))
	goto dF
dG:
	G = base.F64_neg(dC)
	goto dH
dI:
	ml = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(G)) | -541165879296
	goto dL
dJ:
	ms = math.Float64frombits(uint64(0x7ff8000000000000))
	goto dK
dy:
	i7 = 1
	i8 = *(*int32)(unsafe.Add(a, uint32(cP)+120))
	eK = *(*int32)(unsafe.Add(a, uint32(cP)+116))
	if uint32(i8) < uint32(eK) {
		goto eR
	}
	jf = eJ
	jg = i7
eS:
	m.StepsLeft = b - 1
	Fn6818(m, cP, 8476619, jg, jf)
	a = m.M
	b = m.StepsLeft
	goto dz
eR:
	ag = i8
	i9 = eJ
	cQ = i7
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	switch oS - 10 {
	case 0:
		goto eU
	default:
	case 3:
		goto eV
	}
	cS = ag
	bt = i9 + 1
	bu = cQ
z:
	je = cS + 1
	if uint32(je) < uint32(eK) {
		ag = je
		i9 = bt
		cQ = bu
		goto eT
	}
	jf = bt
	jg = bu
	goto eS
eU:
	jd = 1
	cS = ag
	bt = jd
	bu = cQ + jd
	goto z
eV:
	cR = 1
	ja = cQ + cR
	jb = ag + cR
	if uint32(eK) <= uint32(jb) {
		cS = ag
		bt = cR
		bu = ja
		goto z
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if oT == 10 {
		goto eW
	}
	jc = ag
eX:
	cS = jc
	bt = cR
	bu = ja
	goto z
eW:
	jc = jb
	goto eX
dv:
	jh = 1
	ji = *(*int32)(unsafe.Add(a, uint32(cT)+120))
	eM = *(*int32)(unsafe.Add(a, uint32(cT)+116))
	if uint32(ji) < uint32(eM) {
		goto eY
	}
	jp = eL
	jq = jh
eZ:
	m.StepsLeft = b - 1
	Fn6818(m, cT, 8463906, jq, jp)
	a = m.M
	b = m.StepsLeft
	goto dw
eY:
	ah = ji
	jj = eL
	cU = jh
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch oV - 10 {
	case 0:
		goto e1
	default:
	case 3:
		goto e2
	}
	cW = ah
	bv = jj + 1
	bw = cU
A:
	jo = cW + 1
	if uint32(jo) < uint32(eM) {
		ah = jo
		jj = bv
		cU = bw
		goto e0
	}
	jp = bv
	jq = bw
	goto eZ
e1:
	jn = 1
	cW = ah
	bv = jn
	bw = cU + jn
	goto A
e2:
	cV = 1
	jk = cU + cV
	jl = ah + cV
	if uint32(eM) <= uint32(jl) {
		cW = ah
		bv = cV
		bw = jk
		goto A
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if oW == 10 {
		goto e3
	}
	jm = ah
e4:
	cW = jm
	bv = cV
	bw = jk
	goto A
e3:
	jm = jl
	goto e4
c9:
	cY = cX
	aj = js
	jt = cX
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch oY - 10 {
	case 0:
		goto e6
	default:
	case 3:
		goto e7
	}
	bx = cY
	c0 = aj
	by = jt + 1
B:
	jy = c0 + 1
	if uint32(jy) < uint32(eN) {
		cY = bx
		aj = jy
		jt = by
		goto e5
	}
	eO = bx
	eP = by
	goto da
e6:
	jx = 1
	bx = cY + jx
	c0 = aj
	by = jx
	goto B
e7:
	cZ = 1
	ju = cY + cZ
	jv = aj + cZ
	if uint32(eN) <= uint32(jv) {
		bx = ju
		c0 = aj
		by = cZ
		goto B
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if oZ == 10 {
		goto e8
	}
	jw = aj
e9:
	bx = ju
	c0 = jw
	by = cZ
	goto B
e8:
	jw = jv
	goto e9
db:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = bz
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = aO
	jB = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = jB + 7456
	*(*uint8)(unsafe.Add(a, uint32(l)+144)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(l)+92)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(l)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+164)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(l)+172)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = aO + 184
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 88
	jC = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if jC != 0 {
		goto fa
	}
fb:
	eQ = 1
ad:
	o3 = *(*int32)(unsafe.Add(a, uint32(aO+eQ<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = o3
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(jF)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jF
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = eP
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = eO
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+12)))
	o5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = jz
	if o4 != 0 {
		goto fc
	}
	jG = 8637602
fd:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = jG
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 202
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 213
	o6 = m.G0
	jH = 16
	c1 = o6 - jH
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = l
	m.StepsLeft = b - 1
	Fn6544(m, l+88, l+60, 0, 87, c1+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c1 + jH
	jI = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if jI != 0 {
		goto fe
	}
ff:
	jJ = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if jJ != 0 {
		goto fg
	}
fh:
	m.StepsLeft = b - 1
	Fn3107(m, l+88)
	a = m.M
	b = m.StepsLeft
	goto dc
fa:
	jD = 2
	jE = *(*int32)(unsafe.Add(a, uint32(jB)+568))
	if jE == 0 {
		eQ = jD
		goto ad
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(jC)+296))
	if o2 != jE {
		eQ = jD
		goto ad
	}
	goto fb
fc:
	jG = o5
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn1062(m, jI)
	a = m.M
	b = m.StepsLeft
	goto ff
fg:
	o7 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	m.StepsLeft = b - 1
	Fn3111(m, l+88, jJ, o7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = 0
	goto fh
f:
	I = ay - 3
	goto L
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA + 1
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(eW)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+36)))
	if uint32(az) <= 2 {
		goto fi
	}
	if uint32(az) < 1073741823 {
		goto d
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aA)+160))
	jY = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+160)) = pa + jY
	jZ = 0
	m.StepsLeft = b - 1
	Fn1069(m, aA, 129, jZ)
	a = m.M
	b = m.StepsLeft
	pb = *(*int32)(unsafe.Add(a, uint32(aA)+160))
	*(*int32)(unsafe.Add(a, uint32(aA)+160)) = pb - jY
	eZ = jZ
fj:
	if eZ == 0 {
		goto fk
	}
	*(*int64)(unsafe.Add(a, uint32(eW)+16)) = base.I64_extend_i32_u(eZ) | -489626271744
	s = 0
	goto a
C:
	eZ = eY
	goto fj
d:
	m.StepsLeft = b - 1
	pc = Fn5977(m, aA, L, az, o9)
	a = m.M
	b = m.StepsLeft
	eY = pc
	goto C
fl:
	j0 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[2])))
	if j0 != 0 {
		eY = j0
		goto C
	}
	goto d
fi:
	jR = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if az == 0 {
		goto fl
	}
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[24])))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if az == 1 {
		goto fm
	}
	if base.I32_extend8_s(eX) < 0 {
		goto d
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[25]))))
	if jT == 255 {
		goto d
	}
	jU = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	if jU < 0 {
		goto d
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[25]))))
	if jV == 255 {
		goto d
	}
	jW = jS + jT<<8 + jV<<2
fn:
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	if jX == 0 {
		goto d
	}
	eY = jX
	goto C
fm:
	jW = jS + eX<<2 + 16384
	goto fn
fk:
	s = 11
	goto a
bb:
	e0 = 1
	j1 = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pd = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if pd == e0 {
		s = j1
		goto a
	}
	j2 = 1
	j3 = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	if uint32(j3) < uint32(e1) {
		goto fo
	}
	e2 = j2
	e3 = e0
fp:
	ka = 8482594
	pg = m.G0
	n = pg - 224
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = e3
	kb = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, n+213, kb, n+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e2
	m.StepsLeft = b - 1
	Fn2728(m, n+202, kb, n+32)
	a = m.M
	b = m.StepsLeft
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if ph == 1 {
		goto fq
	}
	po = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ka
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 213
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 202
	m.StepsLeft = b - 1
	Fn1069(m, po, 87, n+16)
	a = m.M
	b = m.StepsLeft
fr:
	m.G0 = n + 224
	s = j1
	goto a
fo:
	c4 = j2
	al = j3
	j4 = e0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch pe - 10 {
	case 0:
		goto ft
	default:
	case 3:
		goto fu
	}
	bB = c4
	c6 = al
	bC = j4 + 1
D:
	j9 = c6 + 1
	if uint32(j9) < uint32(e1) {
		c4 = bB
		al = j9
		j4 = bC
		goto fs
	}
	e2 = bB
	e3 = bC
	goto fp
ft:
	j8 = 1
	bB = c4 + j8
	c6 = al
	bC = j8
	goto D
fu:
	c5 = 1
	j5 = c4 + c5
	j6 = al + c5
	if uint32(e1) <= uint32(j6) {
		bB = j5
		c6 = al
		bC = c5
		goto D
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if pf == 10 {
		goto fv
	}
	j7 = al
fw:
	bB = j5
	c6 = j7
	bC = c5
	goto D
fv:
	j7 = j6
	goto fw
fq:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = bD
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = aP
	kc = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = kc + 7456
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(n)+92)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(n)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(n)+172)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = aP + 184
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = n + 88
	kd = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if kd != 0 {
		goto fx
	}
fy:
	e4 = 1
ae:
	pj = *(*int32)(unsafe.Add(a, uint32(aP+e4<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = pj
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(kg)
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = kg
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = e3
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = e2
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	pl = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = ka
	if pk != 0 {
		goto fz
	}
	kh = 8637602
fA:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = kh
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 202
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 213
	pm = m.G0
	ki = 16
	c7 = pm - ki
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = n
	m.StepsLeft = b - 1
	Fn6544(m, n+88, n+60, 0, 87, c7+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c7 + ki
	kj = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if kj != 0 {
		goto fB
	}
fC:
	kk = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if kk != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn3107(m, n+88)
	a = m.M
	b = m.StepsLeft
	goto fr
fx:
	ke = 2
	kf = *(*int32)(unsafe.Add(a, uint32(kc)+568))
	if kf == 0 {
		e4 = ke
		goto ae
	}
	pi = *(*int32)(unsafe.Add(a, uint32(kd)+296))
	if pi != kf {
		e4 = ke
		goto ae
	}
	goto fy
fz:
	kh = pl
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn1062(m, kj)
	a = m.M
	b = m.StepsLeft
	goto fC
fD:
	pn = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	Fn3111(m, n+88, kk, pn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = 0
	goto fE
fF:
	fy = 1
	lL = 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if qC == fy {
		y = lL
		goto b
	}
	lM = 1
	lN = *(*int32)(unsafe.Add(a, uint32(at)+120))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+116))
	if uint32(lN) < uint32(fz) {
		goto fG
	}
	fA = lM
	fB = fy
fH:
	lU = 8493761
	qF = m.G0
	r = qF - 224
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = fB
	lV = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, r+213, lV, r+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = fA
	m.StepsLeft = b - 1
	Fn2728(m, r+202, lV, r+32)
	a = m.M
	b = m.StepsLeft
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if qG == 1 {
		goto fI
	}
	qN = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = lU
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = r + 213
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 202
	m.StepsLeft = b - 1
	Fn1069(m, qN, 87, r+16)
	a = m.M
	b = m.StepsLeft
fJ:
	m.G0 = r + 224
	y = lL
	goto b
l:
	goto fF
bd:
	C = t + 8
	D = bE - aB
	kq = t + 12
	aC = *(*int32)(unsafe.Add(a, uint32(C)+16))
	pr = *(*int32)(unsafe.Add(a, uint32(C)+104))
	if pr == 1 {
		goto fK
	}
	px = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(px-aC) < uint32(D) {
		goto fL
	}
	ks = aC
fM:
	e8 = ks + D
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = e8
	if uint32(e8) < uint32(aC) {
		goto fN
	}
	if aB != 0 {
		goto fO
	}
	c8 = 1
fP:
	kt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if kt != 0 {
		goto fQ
	}
	ku = 2
fR:
	kv = aC<<1 + ku
	if uint32(D) <= 15 {
		goto fS
	}
	m.StepsLeft = b - 1
	Fn315(m, c8, D, kv, e8-aC)
	a = m.M
	b = m.StepsLeft
E:
	fb = 1
af:
	if fb == 0 {
		goto fT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = pC
	am = pB
	goto be
fN:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	ps = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(ps) < uint32(D+aC) {
		goto fU
	}
	kr = aC
fV:
	if D != 0 {
		goto fW
	}
fX:
	pw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = pw + D
	goto E
fU:
	m.StepsLeft = b - 1
	pt = Fn1105(m, kq, D)
	a = m.M
	b = m.StepsLeft
	if pt != 0 {
		pu = *(*int32)(unsafe.Add(a, uint32(C)+16))
		kr = pu
		goto fV
	}
	fb = 0
	goto af
fW:
	pv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	base.MemoryCopy(m, pv+kr, aB, D)
	goto fX
fL:
	m.StepsLeft = b - 1
	py = Fn1106(m, kq, D)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		pz = *(*int32)(unsafe.Add(a, uint32(C)+16))
		ks = pz
		goto fM
	}
	fb = 0
	goto af
fO:
	c8 = aB
	goto fP
fQ:
	ku = kt
	goto fR
fS:
	if aB == bE {
		goto E
	}
	e9 = kv
	fa = c8
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	*(*uint16)(unsafe.Add(a, uint32(e9))) = uint16(pA)
	kw = fa + 1
	if uint32(kw) < uint32(D+c8) {
		e9 = e9 + 2
		fa = kw
		goto fY
	}
	goto E
fT:
	y = 11
	goto b
bf:
	if kx == 34 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	fd = 1
	kE = 12
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pM = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if pM == fd {
		y = kE
		goto b
	}
	kF = 1
	kG = *(*int32)(unsafe.Add(a, uint32(an)+120))
	fe = *(*int32)(unsafe.Add(a, uint32(an)+116))
	if uint32(kG) < uint32(fe) {
		goto f0
	}
	ff = kF
	fg = fd
f1:
	kN = 8482634
	pP = m.G0
	o = pP - 224
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = fg
	kO = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, o+213, kO, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ff
	m.StepsLeft = b - 1
	Fn2728(m, o+202, kO, o+32)
	a = m.M
	b = m.StepsLeft
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if pQ == 1 {
		goto f2
	}
	pX = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = kN
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 213
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 202
	m.StepsLeft = b - 1
	Fn1069(m, pX, 87, o+16)
	a = m.M
	b = m.StepsLeft
f3:
	m.G0 = o + 224
	y = kE
	goto b
fZ:
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(t)+24))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+120)))
	if kz == kA {
		goto f4
	}
	if 1073741823 <= uint32(kz-kA) {
		goto f5
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(ky)+36)))
	kD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if pJ == 1 {
		goto f6
	}
	m.StepsLeft = b - 1
	pL = Fn5138(m, t+8, kD, kC)
	a = m.M
	b = m.StepsLeft
	c9 = pL
ag:
	if c9 == 0 {
		goto f7
	}
	*(*int64)(unsafe.Add(a, uint32(ky)+16)) = base.I64_extend_i32_u(c9) | -489626271744
	y = 0
	goto b
f4:
	pD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+112))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[0])))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+448))
	c9 = pG
	goto ag
f5:
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(bF)+160))
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+160)) = pH + kB
	m.StepsLeft = b - 1
	Fn11038(m, bF, 129, 0, kB)
	a = m.M
	b = m.StepsLeft
	pI = *(*int32)(unsafe.Add(a, uint32(bF)+160))
	*(*int32)(unsafe.Add(a, uint32(bF)+160)) = pI - 1
	y = 11
	goto b
f6:
	m.StepsLeft = b - 1
	pK = Fn5137(m, t+8, kD, kC)
	a = m.M
	b = m.StepsLeft
	c9 = pK
	goto ag
f7:
	y = 11
	goto b
f0:
	da = kF
	ao = kG
	kH = fd
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	switch pN - 10 {
	case 0:
		goto f9
	default:
	case 3:
		goto ga
	}
	bG = da
	dc = ao
	bH = kH + 1
F:
	kM = dc + 1
	if uint32(kM) < uint32(fe) {
		da = bG
		ao = kM
		kH = bH
		goto f8
	}
	ff = bG
	fg = bH
	goto f1
f9:
	kL = 1
	bG = da + kL
	dc = ao
	bH = kL
	goto F
ga:
	db = 1
	kI = da + db
	kJ = ao + db
	if uint32(fe) <= uint32(kJ) {
		bG = kI
		dc = ao
		bH = db
		goto F
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if pO == 10 {
		goto gb
	}
	kK = ao
gc:
	bG = kI
	dc = kK
	bH = db
	goto F
gb:
	kK = kJ
	goto gc
f2:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bI
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = aQ
	kP = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = kP + 7456
	*(*uint8)(unsafe.Add(a, uint32(o)+144)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(o)+92)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(o)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(o)+164)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(o)+172)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = aQ + 184
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = o + 88
	kQ = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	if kQ != 0 {
		goto gd
	}
ge:
	fh = 1
ah:
	pS = *(*int32)(unsafe.Add(a, uint32(aQ+fh<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = pS
	kT = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+84)) = uint8(kT)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = kT
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = fg
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = ff
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+12)))
	pU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = kN
	if pT != 0 {
		goto gf
	}
	kU = 8637602
gg:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = kU
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 202
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 213
	pV = m.G0
	kV = 16
	dd = pV - kV
	m.G0 = dd
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = o
	m.StepsLeft = b - 1
	Fn6544(m, o+88, o+60, 0, 87, dd+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + kV
	kW = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if kW != 0 {
		goto gh
	}
gi:
	kX = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if kX != 0 {
		goto gj
	}
gk:
	m.StepsLeft = b - 1
	Fn3107(m, o+88)
	a = m.M
	b = m.StepsLeft
	goto f3
gd:
	kR = 2
	kS = *(*int32)(unsafe.Add(a, uint32(kP)+568))
	if kS == 0 {
		fh = kR
		goto ah
	}
	pR = *(*int32)(unsafe.Add(a, uint32(kQ)+296))
	if pR != kS {
		fh = kR
		goto ah
	}
	goto ge
gf:
	kU = pU
	goto gg
gh:
	m.StepsLeft = b - 1
	Fn1062(m, kW)
	a = m.M
	b = m.StepsLeft
	goto gi
gj:
	pW = *(*int32)(unsafe.Add(a, uint32(o)+196))
	m.StepsLeft = b - 1
	Fn3111(m, o+88, kX, pW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	goto gk
c:
	qr = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if qr != 1 {
		goto ai
	}
	if uint32(E&65535) <= 255 {
		goto gl
	}
	m.StepsLeft = b - 1
	qw = Fn5134(m, t+8)
	a = m.M
	b = m.StepsLeft
	if qw != 0 {
		goto ai
	}
	y = 11
	goto b
aj:
	if uint32(de&255) < 10 {
		fs = de
		goto ak
	}
	if uint32((bK-65)&255) <= 25 {
		goto gm
	}
	fs = bK - 87
ak:
	if uint32(df&255) < 10 {
		ft = df
		goto al
	}
	if uint32((bL-65)&255) <= 25 {
		goto gn
	}
	ft = bL - 87
al:
	if uint32(dg&255) < 10 {
		fu = dg
		goto am
	}
	if uint32((bM-65)&255) <= 25 {
		goto gp
	}
	fu = bM - 87
am:
	if uint32(dh&255) < 10 {
		fv = dh
		goto an
	}
	if uint32((bN-65)&255) <= 25 {
		goto gq
	}
	fv = bN - 87
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + 6
	E = ft<<8 | fs<<12 | fu&255<<4 | fv&255
	goto c
bg:
	E = 47
	goto c
bn:
	if uint32(am-bJ) < 4 {
		goto j
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	de = bK - 48
	pZ = base.B2i32(uint32(de&255) < 10)
	if uint32(de&255) < 10 {
		goto ao
	}
	switch bK - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ao
	default:
	}
j:
	if am == bJ {
		goto ap
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if uint32((kZ-48)&255) < 10 {
		goto aq
	}
	switch kZ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aq
	default:
	}
ap:
	fi = 1
	k3 = 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p3 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if p3 == fi {
		y = k3
		goto b
	}
	k4 = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(ap)+120))
	fj = *(*int32)(unsafe.Add(a, uint32(ap)+116))
	if uint32(k5) < uint32(fj) {
		goto gr
	}
	fk = k4
	fl = fi
gs:
	lc = 8509093
	p6 = m.G0
	p = p6 - 224
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = fl
	ld = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, p+213, ld, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = fk
	m.StepsLeft = b - 1
	Fn2728(m, p+202, ld, p+32)
	a = m.M
	b = m.StepsLeft
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if p7 == 1 {
		goto gt
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = lc
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = p + 213
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 202
	m.StepsLeft = b - 1
	Fn1069(m, qe, 87, p+16)
	a = m.M
	b = m.StepsLeft
gu:
	m.G0 = p + 224
	y = k3
	goto b
bm:
	E = 9
	goto c
bl:
	E = 13
	goto c
bk:
	E = 10
	goto c
bj:
	E = 12
	goto c
bi:
	E = 8
	goto c
bh:
	E = 92
	goto c
ao:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	df = bL - 48
	p0 = base.B2i32(uint32(df&255) < 10)
	if uint32(df&255) < 10 {
		goto gv
	}
	switch bL - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto j
	}
gv:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	dg = bM - 48
	p1 = base.B2i32(uint32(dg&255) < 10)
	if uint32(dg&255) < 10 {
		goto gw
	}
	switch bM - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto j
	}
gw:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	dh = bN - 48
	p2 = base.B2i32(uint32(dh&255) < 10)
	if uint32(dh&255) < 10 {
		goto aj
	}
	switch bN - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aj
	default:
		goto j
	}
aq:
	di = A + 3
	if di == am {
		aR = di
		goto e
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if uint32((k0-48)&255) < 10 {
		goto ar
	}
	switch k0 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ar
	default:
		aR = di
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	goto ap
ar:
	dj = A + 4
	if dj == am {
		aR = dj
		goto e
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if uint32((k1-48)&255) < 10 {
		goto gx
	}
	switch k1 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		aR = dj
		goto e
	}
gx:
	dk = A + 5
	if dk == am {
		aR = dk
		goto e
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if uint32((k2-48)&255) < 10 {
		goto gy
	}
	switch k2 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		aR = dk
		goto e
	}
gy:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	dl = k4
	aq = k5
	k6 = fi
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	switch p4 - 10 {
	case 0:
		goto gA
	default:
	case 3:
		goto gB
	}
	bO = dl
	dn = aq
	bP = k6 + 1
G:
	lb = dn + 1
	if uint32(lb) < uint32(fj) {
		dl = bO
		aq = lb
		k6 = bP
		goto gz
	}
	fk = bO
	fl = bP
	goto gs
gA:
	la = 1
	bO = dl + la
	dn = aq
	bP = la
	goto G
gB:
	dm = 1
	k7 = dl + dm
	k8 = aq + dm
	if uint32(fj) <= uint32(k8) {
		bO = k7
		dn = aq
		bP = dm
		goto G
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if p5 == 10 {
		goto gC
	}
	k9 = aq
gD:
	bO = k7
	dn = k9
	bP = dm
	goto G
gC:
	k9 = k8
	goto gD
gt:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = bQ
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = aS
	le = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = le + 7456
	*(*uint8)(unsafe.Add(a, uint32(p)+144)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(p)+92)) = uint8(bQ)
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(p)+172)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = aS + 184
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 88
	lf = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	if lf != 0 {
		goto gE
	}
gF:
	fm = 1
as:
	p9 = *(*int32)(unsafe.Add(a, uint32(aS+fm<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = p9
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(li)
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = li
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = fl
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = fk
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	qb = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = lc
	if qa != 0 {
		goto gG
	}
	lj = 8637602
gH:
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = lj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 202
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 213
	qc = m.G0
	lk = 16
	do = qc - lk
	m.G0 = do
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = p
	m.StepsLeft = b - 1
	Fn6544(m, p+88, p+60, 0, 87, do+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = do + lk
	ll = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ll != 0 {
		goto gI
	}
gJ:
	lm = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if lm != 0 {
		goto gK
	}
gL:
	m.StepsLeft = b - 1
	Fn3107(m, p+88)
	a = m.M
	b = m.StepsLeft
	goto gu
gE:
	lg = 2
	lh = *(*int32)(unsafe.Add(a, uint32(le)+568))
	if lh == 0 {
		fm = lg
		goto as
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(lf)+296))
	if p8 != lh {
		fm = lg
		goto as
	}
	goto gF
gG:
	lj = qb
	goto gH
gI:
	m.StepsLeft = b - 1
	Fn1062(m, ll)
	a = m.M
	b = m.StepsLeft
	goto gJ
gK:
	qd = *(*int32)(unsafe.Add(a, uint32(p)+196))
	m.StepsLeft = b - 1
	Fn3111(m, p+88, lm, qd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	goto gL
bo:
	dp = lo
	as = lp
	lq = fn
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	switch qg - 10 {
	case 0:
		goto gN
	default:
	case 3:
		goto gO
	}
	bR = dp
	dr = as
	bS = lq + 1
H:
	lv = dr + 1
	if uint32(lv) < uint32(fo) {
		dp = bR
		as = lv
		lq = bS
		goto gM
	}
	fp = bR
	fq = bS
	goto bp
gN:
	lu = 1
	bR = dp + lu
	dr = as
	bS = lu
	goto H
gO:
	dq = 1
	lr = dp + dq
	ls = as + dq
	if uint32(fo) <= uint32(ls) {
		bR = lr
		dr = as
		bS = dq
		goto H
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if qh == 10 {
		goto gP
	}
	lt = as
gQ:
	bR = lr
	dr = lt
	bS = dq
	goto H
gP:
	lt = ls
	goto gQ
bq:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = bT
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = aT
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+176)) = ly + 7456
	*(*uint8)(unsafe.Add(a, uint32(q)+144)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(q)+92)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(q)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(q)+164)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(q)+172)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(q)+168)) = aT + 184
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = q + 88
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	if lz != 0 {
		goto gR
	}
gS:
	fr = 1
at:
	ql = *(*int32)(unsafe.Add(a, uint32(aT+fr<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = ql
	lC = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(lC)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = lC
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = fq
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = fp
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	qn = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = lw
	if qm != 0 {
		goto gT
	}
	lD = 8637602
gU:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = lD
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 202
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 213
	qo = m.G0
	lE = 16
	ds = qo - lE
	m.G0 = ds
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = q
	m.StepsLeft = b - 1
	Fn6544(m, q+88, q+60, 0, 87, ds+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ds + lE
	lF = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if lF != 0 {
		goto gV
	}
gW:
	lG = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if lG != 0 {
		goto gX
	}
gY:
	m.StepsLeft = b - 1
	Fn3107(m, q+88)
	a = m.M
	b = m.StepsLeft
	goto br
gR:
	lA = 2
	lB = *(*int32)(unsafe.Add(a, uint32(ly)+568))
	if lB == 0 {
		fr = lA
		goto at
	}
	qk = *(*int32)(unsafe.Add(a, uint32(lz)+296))
	if qk != lB {
		fr = lA
		goto at
	}
	goto gS
gT:
	lD = qn
	goto gU
gV:
	m.StepsLeft = b - 1
	Fn1062(m, lF)
	a = m.M
	b = m.StepsLeft
	goto gW
gX:
	qp = *(*int32)(unsafe.Add(a, uint32(q)+196))
	m.StepsLeft = b - 1
	Fn3111(m, q+88, lG, qp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = 0
	goto gY
gm:
	fs = bK - 55
	goto ak
gn:
	ft = bL - 55
	goto al
gp:
	fu = bM - 55
	goto am
gq:
	fv = bN - 55
	goto an
au:
	qB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = qB + 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bU) <= uint32(dt) {
		dv = dt
		goto av
	}
	du = dt
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if base.B2i32(fw == 34)|base.B2i32(fw == 92)|base.B2i32(uint32(fw) < 32) != 0 {
		dv = du
		goto av
	}
	fx = du + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	if fx != bU {
		du = fx
		goto gZ
	}
	dv = bU
av:
	if uint32(dv) < uint32(bU) {
		bE = dv
		kp = bU
		aB = dt
		goto bc
	}
	goto l
ai:
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	qx = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if lJ == qx {
		goto g0
	}
	lK = lJ
g1:
	qA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint16)(unsafe.Add(a, uint32(qA+lK<<1))) = uint16(E)
	goto au
gl:
	lH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	qs = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if lH == qs {
		goto g2
	}
	lI = lH
g3:
	qv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint8)(unsafe.Add(a, uint32(lI+qv))) = uint8(E)
	goto au
g2:
	m.StepsLeft = b - 1
	qt = Fn1105(m, ko, 1)
	a = m.M
	b = m.StepsLeft
	if qt != 0 {
		qu = *(*int32)(unsafe.Add(a, uint32(t)+24))
		lI = qu
		goto g3
	}
	y = 11
	goto b
g0:
	m.StepsLeft = b - 1
	qy = Fn1106(m, ko, 1)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		qz = *(*int32)(unsafe.Add(a, uint32(t)+24))
		lK = qz
		goto g1
	}
	y = 11
	goto b
fG:
	dw = lM
	au = lN
	lO = fy
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch qD - 10 {
	case 0:
		goto g5
	default:
	case 3:
		goto g6
	}
	bV = dw
	dy = au
	bW = lO + 1
I:
	lT = dy + 1
	if uint32(lT) < uint32(fz) {
		dw = bV
		au = lT
		lO = bW
		goto g4
	}
	fA = bV
	fB = bW
	goto fH
g5:
	lS = 1
	bV = dw + lS
	dy = au
	bW = lS
	goto I
g6:
	dx = 1
	lP = dw + dx
	lQ = au + dx
	if uint32(fz) <= uint32(lQ) {
		bV = lP
		dy = au
		bW = dx
		goto I
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if qE == 10 {
		goto g7
	}
	lR = au
g8:
	bV = lP
	dy = lR
	bW = dx
	goto I
g7:
	lR = lQ
	goto g8
fI:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = bX
	aU = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = aU
	lW = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = lW + 7456
	*(*uint8)(unsafe.Add(a, uint32(r)+144)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(r)+92)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(r)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(r)+164)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(r)+172)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(r)+168)) = aU + 184
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = r + 88
	lX = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	if lX != 0 {
		goto g9
	}
ha:
	fC = 1
aw:
	qI = *(*int32)(unsafe.Add(a, uint32(aU+fC<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = qI
	l1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+84)) = uint8(l1)
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = fB
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = fA
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+12)))
	qK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = lU
	if qJ != 0 {
		goto hb
	}
	l2 = 8637602
hc:
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + 202
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 213
	qL = m.G0
	l3 = 16
	dz = qL - l3
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = r
	m.StepsLeft = b - 1
	Fn6544(m, r+88, r+60, 0, 87, dz+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dz + l3
	l4 = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if l4 != 0 {
		goto hd
	}
he:
	l5 = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if l5 != 0 {
		goto hf
	}
hg:
	m.StepsLeft = b - 1
	Fn3107(m, r+88)
	a = m.M
	b = m.StepsLeft
	goto fJ
g9:
	lY = 2
	lZ = *(*int32)(unsafe.Add(a, uint32(lW)+568))
	if lZ == 0 {
		fC = lY
		goto aw
	}
	qH = *(*int32)(unsafe.Add(a, uint32(lX)+296))
	if qH != lZ {
		fC = lY
		goto aw
	}
	goto ha
hb:
	l2 = qK
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn1062(m, l4)
	a = m.M
	b = m.StepsLeft
	goto he
hf:
	qM = *(*int32)(unsafe.Add(a, uint32(r)+196))
	m.StepsLeft = b - 1
	Fn3111(m, r+88, l5, qM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = 0
	goto hg
ax:
	m.StepsLeft = b - 1
	Fn1062(m, l8)
	a = m.M
	b = m.StepsLeft
	s = y
	goto a
bt:
	l7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l7 == e7 {
		s = y
		goto a
	}
	l8 = l7
	goto ax
bs:
	l6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l6 != e7 {
		l8 = l6
		goto ax
	}
	s = y
	goto a
}
func Fn6828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mS, t, dl, w, b0, mT, fD, b1, u, dm, fE, K, mU, fF, fG, dn int32
	var L, b2, fH, mV, do, fI, fJ, mW, fK, fL, b3, aV, aW, fM, dp, dq int32
	var fN, mX, c, fO, mY, aX, aB, fP, fQ, fR, fS, mZ, dr, m0, fT, m1 int32
	var m2, fU, m3, fV, b4, fW, fX, m4, m5, aC, C, ds, fY, N, m6, fZ int32
	var f0, dt, O, b5, f1, m7, du, f2, f3, m8, f4, f5, b6, aY, aZ, f6 int32
	var dv, dw, f7, m9, d, f8, na, a0, aD, f9, ga, gb, gc, nb, dx, nc int32
	var gd, nd, ne, ge, nf, gf, b7, gg, gh, ng, nh, dy, gi, P, ni, gj int32
	var gk, dz, Q, b8, gl, nj, dA, gm, gn, nk, gp, gq, b9, a1, a2, gr int32
	var dB, dC, gs, nl, e, gt, nm, a3, aE, gu, gv, gw, gx, nn, dD, no int32
	var gy, np, nq, gz, nr, gA, ca, gB, gC, ns, nt, nu, nv, nw, dE, gD int32
	var R, nx, gE, gF, dF, S, cb, gG, ny, dG, gH, gI, nz, gJ, gK, cc int32
	var a4, a5, gL, dH, dI, gM, nA, f, gN, nB, a6, aF, gO, gP, gQ, gR int32
	var nC, dJ, nD, gS, nE, nF, gT, nG, gU, cd, gV, gW, nH, nI, nJ, nK int32
	var nL, nM, dK, gX, T, nN, gY, gZ, dL, U, ce, g0, nO, dM, g1, g2 int32
	var nP, g3, g4, cf, a7, a8, g5, dN, dO, g6, nQ, g, g7, nR, a9, aG int32
	var g8, g9, ha, hb, nS, dP, nT, hc, nU, nV, hd, nW, he, cg, hf, hg int32
	var nX, nY, nZ, n0, n1, dQ, hh, V, n2, hi, hj, dR, W, ch, hk, n3 int32
	var dS, hl, hm, n4, hn, ho, ci, ba, bb, hp, dT, dU, hq, n5, h, hr int32
	var n6, bc, aH, hs, ht, hu, hv, n7, dV, n8, hw, n9, oa, hx, ob, hy int32
	var cj, hz, hA, oc, od, ck, oe, x, hB, dW, hC, X, of, hD, hE, dX int32
	var Y, cl, hF, og, dY, hG, hH, oh, hI, hJ, cm, bd, be, hK, dZ, d0 int32
	var hL, oi, i, hM, oj, bf, aI, hN, hO, hP, hQ, ok, d1, ol, hR, om int32
	var on, hS, oo, hT, cn, hU, hV, op, oq, co, or, cp, os, cq, B, d2 int32
	var hW, d3, ot, hX, ou, hY, hZ, h0, cr, bg, bh, h1, h2, h3, d4, h4 int32
	var d5, d6, d7, bi, ov, v, h5, cs, d8, ow, h6, h7, d9, ox, oy, h8 int32
	var ea, aJ, h9, ia, oz, eb, ib, ic, oA, ec, ed, id, ee, ef, oB, oC int32
	var oD, eg, eh, ei, ie, Z, oE, ig, ih, ej, aa, ct, ii, oF, ek, ij int32
	var ik, oG, il, im, cu, bj, bk, in, el, em, io, oH, j, ip, oI, bl int32
	var aK, iq, ir, is, it, oJ, en, oK, iu, oL, oM, iv, oN, iw, cv, ix int32
	var iy, oO, oP, oQ, av, oR, I, oS, cw, eo, iz, ab, oT, iA, iB, ep int32
	var ac, cx, iC, oU, eq, iD, iE, oV, iF, iG, cy, bm, bn, iH, er, es int32
	var iI, oW, k, iJ, oX, bo, aL, iK, iL, iM, iN, oY, et, oZ, iO, o0 int32
	var o1, iP, o2, iQ, cz, iR, iS, o3, o4, eu, cA, o5, iT, iU, ev, ad int32
	var iV, cB, o6, ew, iW, iX, o7, iY, iZ, cC, bp, bq, i0, i1, i2, i3 int32
	var cD, o8, i4, i5, aw, o9, ax, ex, pa, D, br, bs, pb, i6, pc, pd int32
	var ey, ae, ez, i7, i8, i9, ja, cE, jb, pe, jc, F, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, eA, eB, cF, po, jd, je, eC, af, jf, cG, pp int32
	var eD, jg, jh, pq, ji, jj, cH, bt, bu, jk, jl, jm, eE, cI, pr, jn int32
	var jo, eF, ag, jp, cJ, ps, eG, jq, jr, pt, js, jt, cK, bv, bw, ju int32
	var jv, jw, eH, jx, ah, pu, jy, jz, eI, ai, cL, jA, pv, eJ, jB, jC int32
	var pw, jD, jE, cM, bx, by, jF, eK, eL, jG, px, l, jH, py, bz, aM int32
	var jI, jJ, jK, jL, pz, eM, pA, jM, pB, pC, jN, pD, jO, cN, jP, jQ int32
	var pE, pF, jR, ay, jS, eN, eO, eP, cO, eQ, cP, jT, jU, az, bA, eR int32
	var eS, jV, eT, aj, E, jW, bB, cQ, jX, aN, jY, jZ, pG, j0, pH, pI int32
	var pJ, eU, eV, j1, j2, eW, j3, j4, pK, j5, j6, j7, cR, pL, j8, j9 int32
	var ka, kb, kc, kd, pM, pN, ke, pO, kf, pP, pQ, cS, eX, kg, ak, pR int32
	var kh, ki, eY, al, cT, kj, pS, eZ, kk, kl, pT, km, kn, cU, bC, bD int32
	var ko, e0, e1, kp, pU, n, kq, pV, bE, aO, kr, ks, kt, ku, pW, e2 int32
	var pX, kv, pY, pZ, kw, p0, kx, cV, ky, kz, p1, p2, kA, cW, e3, p3 int32
	var kB, p4, e4, kC, aP, kD, bF, z, kE, p5, bG, kF, kG, p6, p7, p8 int32
	var p9, kH, kI, qa, qb, kJ, qc, e5, qd, kK, e6, kL, qe, qf, kM, kN int32
	var qg, qh, bH, qi, qj, A, am, e7, kO, kP, kQ, kR, qk, ql, qm, qn int32
	var bI, qo, kS, qp, kT, kU, qq, qr, qs, cX, e8, kV, an, qt, kW, kX int32
	var e9, ao, cY, kY, qu, fa, kZ, k0, qv, k1, k2, cZ, bJ, bK, k3, fb int32
	var fc, k4, qw, o, k5, qx, bL, aQ, k6, k7, k8, k9, qy, fd, qz, la int32
	var qA, qB, lb, qC, lc, c0, ld, le, qD, qE, bM, lf, bN, lg, lh, bO int32
	var li, lj, bP, lk, ll, bQ, lm, ln, lo, c1, lp, c2, lq, c3, lr, aR int32
	var fe, ls, ap, qF, lt, lu, ff, aq, c4, lv, qG, fg, lw, lx, qH, ly int32
	var lz, c5, bR, bS, lA, fh, fi, lB, qI, p, lC, qJ, bT, aS, lD, lE int32
	var lF, lG, qK, fj, qL, lH, qM, qN, lI, qO, lJ, c6, lK, lL, qP, qQ int32
	var fk, lM, ar, qR, lN, lO, fl, as, c7, lP, qS, fm, lQ, lR, qT, lS int32
	var lT, c8, bU, bV, lU, fn, fo, lV, qU, q, lW, qV, bW, aT, lX, lY int32
	var lZ, l1, qW, fp, qX, l2, qY, qZ, l3, q0, l4, c9, l5, l6, q1, q2 int32
	var fq, fr, fs, ft, J, q3, l7, q4, q5, q6, l8, q7, q8, l9, q9, ra int32
	var rb, ma, rc, rd, da, db, dc, fu, dd, de, fv, mb, at, re, mc, md int32
	var fw, au, df, me, rf, fx, mf, mg, rg, mh, mi, dg, bX, bY, mj, fy int32
	var fz, mk, rh, r, ml, ri, bZ, aU, mm, mn, mo, mp, rj, fA, rk, mq int32
	var rl, rm, mr, rn, ms, dh, mt, mu, ro, rp, y, rq, mv, mw, mx, s int32
	var my, mz, mA, mB, fB, fC, mC, mD, mE, mF, mG, mH, mI, mJ, mK int64
	var mL, aA, mM, di, mN, dj, rr, rs, mO, G, mP, rt, mQ, dk, H, mR float64
	_ = pe
	mS = m.G0
	t = mS - 128
	m.G0 = t
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) <= uint32(dl) {
		u = dl
		goto J
	}
	b0 = dl
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	fD = mT - 9
	if base.B2i32(23 < uint32(fD))|base.B2i32(int32(1)<<(uint(fD)%32)&8388627 == 0) != 0 {
		u = b0
		goto J
	}
	b1 = b0 + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1
	if uint32(b1) < uint32(w) {
		b0 = b1
		goto aB
	}
	u = b1
J:
	if uint32(w) <= uint32(u) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	switch aC - 34 {
	case 0:
		goto aD
	default:
	case 10:
		goto aE
	case 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto aF
	case 24:
		goto aG
	case 57:
		goto aH
	case 59:
		goto aI
	case 68:
		goto aJ
	case 76:
		goto aK
	case 82:
		goto aL
	case 89:
		goto aM
	case 91:
		goto aN
	}
	dy = 1
	gi = 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ni == dy {
		s = gi
		goto a
	}
	gj = 1
	gk = *(*int32)(unsafe.Add(a, uint32(P)+120))
	dz = *(*int32)(unsafe.Add(a, uint32(P)+116))
	if uint32(gk) < uint32(dz) {
		goto aO
	}
	dB = gj
	dC = dy
aP:
	gs = 8459872
	nl = m.G0
	e = nl - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dC
	gt = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, gt, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dB
	m.StepsLeft = b - 1
	Fn2728(m, e+202, gt, e+32)
	a = m.M
	b = m.StepsLeft
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if nm == 1 {
		goto aQ
	}
	nt = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, nt, 87, e+16)
	a = m.M
	b = m.StepsLeft
aR:
	m.G0 = e + 224
	s = gi
a:
	m.G0 = t + 128
	m.StepsLeft = b
	return s
aC:
	dm = 1
	fE = 12
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if mU == dm {
		s = fE
		goto a
	}
	fF = 1
	fG = *(*int32)(unsafe.Add(a, uint32(K)+120))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+116))
	if uint32(fG) < uint32(dn) {
		goto aS
	}
	dp = fF
	dq = dm
aT:
	fN = 8536476
	mX = m.G0
	c = mX - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	fO = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, fO, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dp
	m.StepsLeft = b - 1
	Fn2728(m, c+202, fO, c+32)
	a = m.M
	b = m.StepsLeft
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if mY == 1 {
		goto aU
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, m5, 87, c+16)
	a = m.M
	b = m.StepsLeft
aV:
	m.G0 = c + 224
	s = fE
	goto a
aS:
	L = fG
	b2 = fF
	fH = dm
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	switch mV - 10 {
	case 0:
		goto aX
	default:
	case 3:
		goto aY
	}
	b3 = L
	aV = b2
	aW = fH + 1
m:
	fM = b3 + 2
	if uint32(fM) < uint32(dn) {
		L = fM
		b2 = aV
		fH = aW
		goto aW
	}
	dp = aV
	dq = aW
	goto aT
aX:
	fL = 1
	b3 = L
	aV = b2 + fL
	aW = fL
	goto m
aY:
	do = 1
	fI = b2 + do
	fJ = L + 2
	if uint32(dn) <= uint32(fJ) {
		b3 = L
		aV = fI
		aW = do
		goto m
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if mW == 10 {
		goto aZ
	}
	fK = L
a0:
	b3 = fK
	aV = fI
	aW = do
	goto m
aZ:
	fK = fJ
	goto a0
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aX
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aB
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fP + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aB + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	if fQ != 0 {
		goto a1
	}
a2:
	dr = 1
K:
	m0 = *(*int32)(unsafe.Add(a, uint32(aB+dr<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = m0
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	m2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	if m1 != 0 {
		goto a3
	}
	fU = 8637602
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fU
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	m3 = m.G0
	fV = 16
	b4 = m3 - fV
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, b4+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = b4 + fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fW != 0 {
		goto a5
	}
a6:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if fX != 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto aV
a1:
	fR = 2
	fS = *(*int32)(unsafe.Add(a, uint32(fP)+568))
	if fS == 0 {
		dr = fR
		goto K
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(fQ)+296))
	if mZ != fS {
		dr = fR
		goto K
	}
	goto a2
a3:
	fU = m2
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, fW)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, fX, m4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto a8
a9:
	jR = w - C
	if uint32(jR) < 8 {
		az = C
		goto L
	}
	ay = u + 8
	jS = int32(uint32(jR) >> 1)
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if uint32(eN) < 32 {
		goto g
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(ay-2))))
	if uint32(eO) < 32 {
		goto g
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(ay-4))))
	if uint32(eP) < 32 {
		goto g
	}
	cO = 34
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(ay-6))))
	cP = 92
	if base.B2i32(eN == cO)|base.B2i32(uint32(eQ) < 32)|(base.B2i32(eO == cO)|base.B2i32(eP == cO))|(base.B2i32(eQ == cO)|base.B2i32(eQ == cP)|(base.B2i32(eP == cP)|base.B2i32(eO == cP)))|base.B2i32(eN == cP) != 0 {
		goto g
	}
	jT = ay + 8
	jU = jS - 4
	if 3 < uint32(jU) {
		ay = jT
		jS = jU
		goto ba
	}
	az = jT - 6
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	if uint32(w) <= uint32(az) {
		e3 = az
		goto M
	}
	bA = az
	eR = az - u - 2
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if eS == 92 {
		e3 = bA
		goto M
	}
	if eS == 34 {
		goto bc
	}
	if uint32(eS) <= 31 {
		goto bd
	}
	kA = 2
	cW = bA + kA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cW
	if uint32(cW) < uint32(w) {
		bA = cW
		eR = eR + kA
		goto bb
	}
	e3 = cW
M:
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = kB
	*(*int64)(unsafe.Add(a, uint32(t)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 25954168
	p4 = 8
	*(*uint8)(unsafe.Add(a, uint32(t)+120)) = uint8(p4)
	e4 = t + 32
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = e4
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = kB | 1
	kC = t + 12
	aP = e3
	kD = w
	bF = C
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) < uint32(aP) {
		goto bf
	}
	A = aP
	am = kD
bg:
	if uint32(am) <= uint32(A) {
		goto n
	}
	e7 = A + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e7
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if kO != 92 {
		goto bh
	}
	if uint32(am) <= uint32(e7) {
		goto n
	}
	bM = A + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	switch lf - 34 {
	case 0, 13, 58:
		J = lf
		goto e
	default:
	case 64:
		goto bi
	case 68:
		goto bj
	case 76:
		goto bk
	case 80:
		goto bl
	case 82:
		goto bm
	case 83:
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e7
	fk = 1
	lM = 12
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qR = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if qR == fk {
		y = lM
		goto b
	}
	lN = 1
	lO = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	fl = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	if uint32(lO) < uint32(fl) {
		goto bo
	}
	fn = lN
	fo = fk
bp:
	lV = 8459893
	qU = m.G0
	q = qU - 224
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = fo
	lW = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, q+213, lW, q+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = fn
	m.StepsLeft = b - 1
	Fn2728(m, q+202, lW, q+32)
	a = m.M
	b = m.StepsLeft
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if qV == 1 {
		goto bq
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lV
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = q + 213
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 202
	m.StepsLeft = b - 1
	Fn1069(m, q2, 87, q+16)
	a = m.M
	b = m.StepsLeft
br:
	m.G0 = q + 224
	y = lM
b:
	rq = *(*int32)(unsafe.Add(a, uint32(t)+112))
	switch rq - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		s = y
		goto a
	}
aF:
	if aC != 45 {
		goto bu
	}
	ck = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	if ck == w {
		goto bv
	}
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	x = ck
	hB = oe
bw:
	if 10 <= uint32((hB-48)&65535) {
		goto bx
	}
	co = x + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = co
	or = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if base.B2i32(or == 48)|base.B2i32(uint32(w) <= uint32(co)) != 0 {
		B = co
		goto N
	}
	cp = co
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if 9 < uint32((os-48)&65535) {
		B = cp
		goto N
	}
	cq = cp + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq
	if uint32(cq) < uint32(w) {
		cp = cq
		goto by
	}
	B = cq
N:
	if B != w {
		goto bz
	}
bA:
	hW = B - x
	if uint32(hW) <= 31 {
		goto bB
	}
	hZ = 10
	h0 = t + 124
	cr = t + 8
	mM = float64(0)
	if uint32(B) <= uint32(x) {
		goto bC
	}
	bg = x
	di = mM
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	h1 = bh - 48
	h2 = 65535
	h3 = h1 & h2
	if base.B2i32(uint32(h3) < 10)|base.B2i32(uint32((bh&-33-65)&h2) < 26) == 0 {
		goto bE
	}
	if uint32(h3) <= 9 {
		d4 = h1
		goto O
	}
	if uint32((bh-65)&65535) <= 25 {
		goto bF
	}
	d4 = bh - 87
O:
	h4 = d4 & 255
	if hZ <= h4 {
		d6 = bg
		dj = di
		goto P
	}
	mN = base.F64_add(base.F64_mul(di, base.F64_convert_i32_u(hZ)), base.F64_convert_i32_u(h4))
	d5 = bg + 2
	if uint32(d5) < uint32(B) {
		bg = d5
		di = mN
		goto bD
	}
	d6 = d5
	dj = mN
P:
	*(*int32)(unsafe.Add(a, uint32(h0))) = d6
	*(*float64)(unsafe.Add(a, uint32(cr))) = dj
	if base.F64_lt(dj, float64(9.007199254740992e+15)) != 0 {
		d7 = 1
		goto Q
	}
	d7 = 0
Q:
	if d7 != 0 {
		goto R
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+124))
	ov = m.G0
	v = ov - 96
	m.G0 = v
	h5 = 1
	cs = (bi - x) >> (uint(h5) % 32)
	if x == bi {
		goto S
	}
	d8 = x
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	if ow != 95 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 137438953472
	h7 = v + 20
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h7
	d9 = 0
	if 33 <= uint32(cs) {
		goto bI
	}
	h8 = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h8 + cs
	if uint32(x) < uint32(bi) {
		goto bK
	}
	ic = d9
bL:
	oA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = fB
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = ec
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = fB
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = fB
	*(*uint16)(unsafe.Add(a, uint32(v)+88)) = uint16(ec)
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ec
	m.StepsLeft = b - 1
	rr = Fn10893(m, v+56, oA, ic, v+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cr))) = rr
	ed = 1
bM:
	id = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if id == h7 {
		ef = ed
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
	ef = ed
T:
	m.G0 = v + 96
	if ef != 0 {
		goto R
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	m.StepsLeft = b - 1
	Fn6684(m, oC)
	a = m.M
	b = m.StepsLeft
	s = 11
	goto a
aL:
	if uint32(w-u) < 8 {
		goto o
	}
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if nZ != 114 {
		goto o
	}
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if n0 != 117 {
		goto o
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if n1 == 101 {
		goto bN
	}
o:
	dQ = 1
	hh = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n2 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if n2 == dQ {
		s = hh
		goto a
	}
	hi = 1
	hj = *(*int32)(unsafe.Add(a, uint32(V)+120))
	dR = *(*int32)(unsafe.Add(a, uint32(V)+116))
	if uint32(hj) < uint32(dR) {
		goto bO
	}
	dT = hi
	dU = dQ
bP:
	hq = 8521471
	n5 = m.G0
	h = n5 - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dU
	hr = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, hr, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dT
	m.StepsLeft = b - 1
	Fn2728(m, h+202, hr, h+32)
	a = m.M
	b = m.StepsLeft
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if n6 == 1 {
		goto bQ
	}
	od = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hq
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, od, 87, h+16)
	a = m.M
	b = m.StepsLeft
bR:
	m.G0 = h + 224
	s = hh
	goto a
aJ:
	if uint32(w-u) < 10 {
		goto h
	}
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if nJ != 97 {
		goto h
	}
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if nK != 108 {
		goto h
	}
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if nL != 115 {
		goto h
	}
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	if nM == 101 {
		goto bS
	}
h:
	dK = 1
	gX = 12
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nN = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if nN == dK {
		s = gX
		goto a
	}
	gY = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(T)+120))
	dL = *(*int32)(unsafe.Add(a, uint32(T)+116))
	if uint32(gZ) < uint32(dL) {
		goto bT
	}
	dN = gY
	dO = dK
bU:
	g6 = 8521471
	nQ = m.G0
	g = nQ - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dO
	g7 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, g7, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dN
	m.StepsLeft = b - 1
	Fn2728(m, g+202, g7, g+32)
	a = m.M
	b = m.StepsLeft
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if nR == 1 {
		goto bV
	}
	nY = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g6
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, nY, 87, g+16)
	a = m.M
	b = m.StepsLeft
bW:
	m.G0 = g + 224
	s = gX
	goto a
aK:
	if uint32(w-u) < 8 {
		goto p
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if nu != 117 {
		goto p
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if nv != 108 {
		goto p
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if nw == 108 {
		goto bX
	}
p:
	dE = 1
	gD = 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nx = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if nx == dE {
		s = gD
		goto a
	}
	gE = 1
	gF = *(*int32)(unsafe.Add(a, uint32(R)+120))
	dF = *(*int32)(unsafe.Add(a, uint32(R)+116))
	if uint32(gF) < uint32(dF) {
		goto bY
	}
	dH = gE
	dI = dE
bZ:
	gM = 8521471
	nA = m.G0
	f = nA - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dI
	gN = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, gN, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dH
	m.StepsLeft = b - 1
	Fn2728(m, f+202, gN, f+32)
	a = m.M
	b = m.StepsLeft
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if nB == 1 {
		goto b0
	}
	nI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, nI, 87, f+16)
	a = m.M
	b = m.StepsLeft
b1:
	m.G0 = f + 224
	s = gD
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	s = 5
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	s = 6
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	s = 7
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	s = 8
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	s = 10
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 2
	s = 9
	goto a
aD:
	C = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if w != C {
		goto a9
	}
	ds = 1
	fY = 12
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if m6 == ds {
		s = fY
		goto a
	}
	fZ = 1
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+120))
	dt = *(*int32)(unsafe.Add(a, uint32(N)+116))
	if uint32(f0) < uint32(dt) {
		goto b2
	}
	dv = fZ
	dw = ds
b3:
	f7 = 8482690
	m9 = m.G0
	d = m9 - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dw
	f8 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, f8, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dv
	m.StepsLeft = b - 1
	Fn2728(m, d+202, f8, d+32)
	a = m.M
	b = m.StepsLeft
	na = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if na == 1 {
		goto b4
	}
	nh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f7
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, nh, 87, d+16)
	a = m.M
	b = m.StepsLeft
b5:
	m.G0 = d + 224
	s = fY
	goto a
b2:
	O = f0
	b5 = fZ
	f1 = ds
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	switch m7 - 10 {
	case 0:
		goto b7
	default:
	case 3:
		goto b8
	}
	b6 = O
	aY = b5
	aZ = f1 + 1
q:
	f6 = b6 + 2
	if uint32(f6) < uint32(dt) {
		O = f6
		b5 = aY
		f1 = aZ
		goto b6
	}
	dv = aY
	dw = aZ
	goto b3
b7:
	f5 = 1
	b6 = O
	aY = b5 + f5
	aZ = f5
	goto q
b8:
	du = 1
	f2 = b5 + du
	f3 = O + 2
	if uint32(dt) <= uint32(f3) {
		b6 = O
		aY = f2
		aZ = du
		goto q
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	if m8 == 10 {
		goto b9
	}
	f4 = O
ca:
	b6 = f4
	aY = f2
	aZ = du
	goto q
b9:
	f4 = f3
	goto ca
b4:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = a0
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aD
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = f9 + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aD + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	ga = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	if ga != 0 {
		goto cb
	}
cc:
	dx = 1
U:
	nc = *(*int32)(unsafe.Add(a, uint32(aD+dx<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = nc
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gd
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dv
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	ne = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if nd != 0 {
		goto cd
	}
	ge = 8637602
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ge
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	nf = m.G0
	gf = 16
	b7 = nf - gf
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, b7+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = b7 + gf
	gg = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gg != 0 {
		goto cf
	}
cg:
	gh = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if gh != 0 {
		goto ch
	}
ci:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto b5
cb:
	gb = 2
	gc = *(*int32)(unsafe.Add(a, uint32(f9)+568))
	if gc == 0 {
		dx = gb
		goto U
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ga)+296))
	if nb != gc {
		dx = gb
		goto U
	}
	goto cc
cd:
	ge = ne
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn1062(m, gg)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	ng = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, gh, ng)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto ci
aO:
	Q = gk
	b8 = gj
	gl = dy
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	switch nj - 10 {
	case 0:
		goto ck
	default:
	case 3:
		goto cl
	}
	b9 = Q
	a1 = b8
	a2 = gl + 1
r:
	gr = b9 + 2
	if uint32(gr) < uint32(dz) {
		Q = gr
		b8 = a1
		gl = a2
		goto cj
	}
	dB = a1
	dC = a2
	goto aP
ck:
	gq = 1
	b9 = Q
	a1 = b8 + gq
	a2 = gq
	goto r
cl:
	dA = 1
	gm = b8 + dA
	gn = Q + 2
	if uint32(dz) <= uint32(gn) {
		b9 = Q
		a1 = gm
		a2 = dA
		goto r
	}
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if nk == 10 {
		goto cm
	}
	gp = Q
cn:
	b9 = gp
	a1 = gm
	a2 = dA
	goto r
cm:
	gp = gn
	goto cn
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = a3
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = aE
	gu = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = gu + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = aE + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	gv = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	if gv != 0 {
		goto co
	}
cp:
	dD = 1
V:
	no = *(*int32)(unsafe.Add(a, uint32(aE+dD<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = no
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = gy
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = dB
	np = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	nq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = gs
	if np != 0 {
		goto cq
	}
	gz = 8637602
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = gz
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	nr = m.G0
	gA = 16
	ca = nr - gA
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, ca+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ca + gA
	gB = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if gB != 0 {
		goto cs
	}
ct:
	gC = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if gC != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto aR
co:
	gw = 2
	gx = *(*int32)(unsafe.Add(a, uint32(gu)+568))
	if gx == 0 {
		dD = gw
		goto V
	}
	nn = *(*int32)(unsafe.Add(a, uint32(gv)+296))
	if nn != gx {
		dD = gw
		goto V
	}
	goto cp
cq:
	gz = nq
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	ns = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, gC, ns)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto cv
bX:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 8
	s = 4
	goto a
bY:
	S = gF
	cb = gE
	gG = dE
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	switch ny - 10 {
	case 0:
		goto cx
	default:
	case 3:
		goto cy
	}
	cc = S
	a4 = cb
	a5 = gG + 1
s:
	gL = cc + 2
	if uint32(gL) < uint32(dF) {
		S = gL
		cb = a4
		gG = a5
		goto cw
	}
	dH = a4
	dI = a5
	goto bZ
cx:
	gK = 1
	cc = S
	a4 = cb + gK
	a5 = gK
	goto s
cy:
	dG = 1
	gH = cb + dG
	gI = S + 2
	if uint32(dF) <= uint32(gI) {
		cc = S
		a4 = gH
		a5 = dG
		goto s
	}
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	if nz == 10 {
		goto cz
	}
	gJ = S
cA:
	cc = gJ
	a4 = gH
	a5 = dG
	goto s
cz:
	gJ = gI
	goto cA
b0:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = a6
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aF
	gO = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = gO + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = aF + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	gP = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	if gP != 0 {
		goto cB
	}
cC:
	dJ = 1
W:
	nD = *(*int32)(unsafe.Add(a, uint32(aF+dJ<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = nD
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = gS
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dH
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	nF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if nE != 0 {
		goto cD
	}
	gT = 8637602
cE:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = gT
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	nG = m.G0
	gU = 16
	cd = nG - gU
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, cd+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cd + gU
	gV = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if gV != 0 {
		goto cF
	}
cG:
	gW = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if gW != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto b1
cB:
	gQ = 2
	gR = *(*int32)(unsafe.Add(a, uint32(gO)+568))
	if gR == 0 {
		dJ = gQ
		goto W
	}
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+296))
	if nC != gR {
		dJ = gQ
		goto W
	}
	goto cC
cD:
	gT = nF
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1062(m, gV)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	nH = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, gW, nH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto cI
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 10
	s = 3
	goto a
bT:
	U = gZ
	ce = gY
	g0 = dK
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch nO - 10 {
	case 0:
		goto cK
	default:
	case 3:
		goto cL
	}
	cf = U
	a7 = ce
	a8 = g0 + 1
t:
	g5 = cf + 2
	if uint32(g5) < uint32(dL) {
		U = g5
		ce = a7
		g0 = a8
		goto cJ
	}
	dN = a7
	dO = a8
	goto bU
cK:
	g4 = 1
	cf = U
	a7 = ce + g4
	a8 = g4
	goto t
cL:
	dM = 1
	g1 = ce + dM
	g2 = U + 2
	if uint32(dL) <= uint32(g2) {
		cf = U
		a7 = g1
		a8 = dM
		goto t
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	if nP == 10 {
		goto cM
	}
	g3 = U
cN:
	cf = g3
	a7 = g1
	a8 = dM
	goto t
cM:
	g3 = g2
	goto cN
bV:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = a9
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = aG
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = g8 + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = aG + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if g9 != 0 {
		goto cO
	}
cP:
	dP = 1
X:
	nT = *(*int32)(unsafe.Add(a, uint32(aG+dP<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = nT
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = hc
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = dO
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = dN
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	nV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if nU != 0 {
		goto cQ
	}
	hd = 8637602
cR:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = hd
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	nW = m.G0
	he = 16
	cg = nW - he
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, cg+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cg + he
	hf = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if hf != 0 {
		goto cS
	}
cT:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if hg != 0 {
		goto cU
	}
cV:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto bW
cO:
	ha = 2
	hb = *(*int32)(unsafe.Add(a, uint32(g8)+568))
	if hb == 0 {
		dP = ha
		goto X
	}
	nS = *(*int32)(unsafe.Add(a, uint32(g9)+296))
	if nS != hb {
		dP = ha
		goto X
	}
	goto cP
cQ:
	hd = nV
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1062(m, hf)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, hg, nX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto cV
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 8
	s = 2
	goto a
bO:
	W = hj
	ch = hi
	hk = dQ
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	switch n3 - 10 {
	case 0:
		goto cX
	default:
	case 3:
		goto cY
	}
	ci = W
	ba = ch
	bb = hk + 1
u:
	hp = ci + 2
	if uint32(hp) < uint32(dR) {
		W = hp
		ch = ba
		hk = bb
		goto cW
	}
	dT = ba
	dU = bb
	goto bP
cX:
	ho = 1
	ci = W
	ba = ch + ho
	bb = ho
	goto u
cY:
	dS = 1
	hl = ch + dS
	hm = W + 2
	if uint32(dR) <= uint32(hm) {
		ci = W
		ba = hl
		bb = dS
		goto u
	}
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	if n4 == 10 {
		goto cZ
	}
	hn = W
c0:
	ci = hn
	ba = hl
	bb = dS
	goto u
cZ:
	hn = hm
	goto c0
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = bc
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = aH
	hs = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = hs + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = aH + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	ht = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	if ht != 0 {
		goto c1
	}
c2:
	dV = 1
Y:
	n8 = *(*int32)(unsafe.Add(a, uint32(aH+dV<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = n8
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(hw)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = hw
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = dU
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = dT
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+12)))
	oa = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = hq
	if n9 != 0 {
		goto c3
	}
	hx = 8637602
c4:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = hx
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	ob = m.G0
	hy = 16
	cj = ob - hy
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, cj+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cj + hy
	hz = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if hz != 0 {
		goto c5
	}
c6:
	hA = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if hA != 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto bR
c1:
	hu = 2
	hv = *(*int32)(unsafe.Add(a, uint32(hs)+568))
	if hv == 0 {
		dV = hu
		goto Y
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ht)+296))
	if n7 != hv {
		dV = hu
		goto Y
	}
	goto c2
c3:
	hx = oa
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	oc = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, hA, oc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto c8
bv:
	eH = 1
	jx = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pu = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if pu == eH {
		s = jx
		goto a
	}
	jy = 1
	jz = *(*int32)(unsafe.Add(a, uint32(ah)+120))
	eI = *(*int32)(unsafe.Add(a, uint32(ah)+116))
	if uint32(jz) < uint32(eI) {
		goto c9
	}
	eK = jy
	eL = eH
da:
	jG = 8476654
	px = m.G0
	l = px - 224
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = eL
	jH = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, l+213, jH, l+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = eK
	m.StepsLeft = b - 1
	Fn2728(m, l+202, jH, l+32)
	a = m.M
	b = m.StepsLeft
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if py == 1 {
		goto db
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = jG
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l + 213
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 202
	m.StepsLeft = b - 1
	Fn1069(m, pF, 87, l+16)
	a = m.M
	b = m.StepsLeft
dc:
	m.G0 = l + 224
	s = jx
	goto a
bu:
	x = u
	hB = aC
	goto bw
bx:
	dW = 1
	hC = 12
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	of = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if of == dW {
		s = hC
		goto a
	}
	hD = 1
	hE = *(*int32)(unsafe.Add(a, uint32(X)+120))
	dX = *(*int32)(unsafe.Add(a, uint32(X)+116))
	if uint32(hE) < uint32(dX) {
		goto dd
	}
	dZ = hD
	d0 = dW
de:
	hL = 8422631
	oi = m.G0
	i = oi - 224
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = d0
	hM = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i+213, hM, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dZ
	m.StepsLeft = b - 1
	Fn2728(m, i+202, hM, i+32)
	a = m.M
	b = m.StepsLeft
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if oj == 1 {
		goto df
	}
	oq = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hL
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 213
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 202
	m.StepsLeft = b - 1
	Fn1069(m, oq, 87, i+16)
	a = m.M
	b = m.StepsLeft
dg:
	m.G0 = i + 224
	s = hC
	goto a
dd:
	Y = hE
	cl = hD
	hF = dW
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	switch og - 10 {
	case 0:
		goto di
	default:
	case 3:
		goto dj
	}
	cm = Y
	bd = cl
	be = hF + 1
v:
	hK = cm + 2
	if uint32(hK) < uint32(dX) {
		Y = hK
		cl = bd
		hF = be
		goto dh
	}
	dZ = bd
	d0 = be
	goto de
di:
	hJ = 1
	cm = Y
	bd = cl + hJ
	be = hJ
	goto v
dj:
	dY = 1
	hG = cl + dY
	hH = Y + 2
	if uint32(dX) <= uint32(hH) {
		cm = Y
		bd = hG
		be = dY
		goto v
	}
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if oh == 10 {
		goto dk
	}
	hI = Y
dl:
	cm = hI
	bd = hG
	be = dY
	goto v
dk:
	hI = hH
	goto dl
df:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = bf
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aI
	hN = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = hN + 7456
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(i)+164)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(i)+172)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = aI + 184
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = i + 88
	hO = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if hO != 0 {
		goto dm
	}
dn:
	d1 = 1
Z:
	ol = *(*int32)(unsafe.Add(a, uint32(aI+d1<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = ol
	hR = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = hR
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = d0
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = dZ
	om = int32(*(*uint8)(unsafe.Add(a, uint32(X)+12)))
	on = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = hL
	if om != 0 {
		goto do
	}
	hS = 8637602
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hS
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 202
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 213
	oo = m.G0
	hT = 16
	cn = oo - hT
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = i
	m.StepsLeft = b - 1
	Fn6544(m, i+88, i+60, 0, 87, cn+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cn + hT
	hU = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if hU != 0 {
		goto dq
	}
dr:
	hV = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if hV != 0 {
		goto ds
	}
dt:
	m.StepsLeft = b - 1
	Fn3107(m, i+88)
	a = m.M
	b = m.StepsLeft
	goto dg
dm:
	hP = 2
	hQ = *(*int32)(unsafe.Add(a, uint32(hN)+568))
	if hQ == 0 {
		d1 = hP
		goto Z
	}
	ok = *(*int32)(unsafe.Add(a, uint32(hO)+296))
	if ok != hQ {
		d1 = hP
		goto Z
	}
	goto dn
do:
	hS = on
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1062(m, hU)
	a = m.M
	b = m.StepsLeft
	goto dr
ds:
	op = *(*int32)(unsafe.Add(a, uint32(i)+196))
	m.StepsLeft = b - 1
	Fn3111(m, i+88, hV, op)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	goto dt
du:
	eE = 1
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pr = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	if pr != eE {
		goto dv
	}
dw:
	s = 12
	goto a
dx:
	eB = 1
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	po = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	if po != eB {
		goto dy
	}
dz:
	s = 12
	goto a
i:
	ex = t + 8
	pa = m.G0
	D = pa - 48
	m.G0 = D
	if uint32(ax) <= uint32(x) {
		ae = x
		goto w
	}
	br = x
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if uint32(bs) <= 127 {
		goto dB
	}
	if bs == 160 {
		goto aa
	}
	i6 = 6
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(i6)%32)))+uint32(_consts[28]))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(bs&63|pc<<(uint(i6)%32))+uint32(_consts[29]))))
	if pd != 1 {
		ae = br
		goto w
	}
aa:
	ey = br + 2
	if uint32(ey) < uint32(ax) {
		br = ey
		goto dA
	}
	ae = ey
w:
	ez = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+40)) = uint16(ez)
	mG = 0
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = mG
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = mG
	i7 = 4
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i7
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ez
	i8 = (ax - ae) >> 1
	m.StepsLeft = b - 1
	rt = Fn10900(m, D+8, ae, i8, D+i7)
	a = m.M
	b = m.StepsLeft
	i9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ez < i9 {
		goto dC
	}
	if uint32(i8) < 8 {
		goto c
	}
	ja = 2
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if cE == 43 {
		goto dD
	}
	jb = 0
dE:
	pe = base.B2i32(cE == 45)
	if cE == 45 {
		goto dF
	}
	jc = jb
dG:
	F = ae + jc
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if base.B2i32(pf != 73)|base.B2i32(uint32(ax-F) < 16) != 0 {
		goto c
	}
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if pg != 110 {
		goto c
	}
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if ph != 102 {
		goto c
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if pi != 105 {
		goto c
	}
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	if pj != 110 {
		goto c
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(F)+10)))
	if pk != 105 {
		goto c
	}
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(F)+12)))
	if pl != 116 {
		goto c
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(F)+14)))
	if pm != 121 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = F + 16
	if cE == 45 {
		goto dH
	}
	mQ = math.Float64frombits(uint64(0x7ff0000000000000))
dI:
	dk = mQ
ab:
	m.G0 = D + 48
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 45 {
		goto dJ
	}
	H = dk
dK:
	mH = base.I64_reinterpret_f64(H)
	mI = mH & 9223372036854775807
	mJ = 9218868437227405312
	eA = 0
	if base.B2i32(mH == int64(-9223372036854775807-1))|base.B2i32(mI == mJ)|base.B2i32(uint64(mJ) < uint64(mI))|base.B2i32(base.F64_ge(H, float64(-2.147483648e+09)) == eA)|(base.B2i32(base.F64_le(H, float64(2.147483647e+09)) == eA)|base.F64_ne(H, base.F64_trunc(H))) == eA {
		goto dL
	}
	if base.F64_ne(H, H) != 0 {
		goto dM
	}
	mR = H
dN:
	mK = base.I64_reinterpret_f64(mR)
dO:
	*(*int64)(unsafe.Add(a, uint32(pn)+16)) = mK
	s = 1
	goto a
dP:
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	switch i3 - 43 {
	case 0, 2:
		goto dQ
	default:
		i4 = cw
		i5 = i3
	}
dR:
	if 9 < uint32((i5-48)&65535) {
		goto du
	}
	aw = i4 + 2
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	if uint32(w) <= uint32(aw) {
		ax = aw
		goto i
	}
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32((o9-48)&65535) < 10 {
		aw = aw + 2
		goto dS
	}
	ax = aw
	goto i
dT:
	eu = 1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o5 = *(*int32)(unsafe.Add(a, uint32(cA)+24))
	if o5 != eu {
		goto dU
	}
dV:
	s = 12
	goto a
j:
	if uint32(w) <= uint32(I) {
		ax = I
		goto i
	}
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if oS|32 != 101 {
		ax = I
		goto i
	}
	cw = I + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cw
	if w != cw {
		goto dP
	}
	eo = 1
	iz = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if oT == eo {
		s = iz
		goto a
	}
	iA = 1
	iB = *(*int32)(unsafe.Add(a, uint32(ab)+120))
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	if uint32(iB) < uint32(ep) {
		goto dW
	}
	er = iA
	es = eo
dX:
	iI = 8455634
	oW = m.G0
	k = oW - 224
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = es
	iJ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, k+213, iJ, k+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = er
	m.StepsLeft = b - 1
	Fn2728(m, k+202, iJ, k+32)
	a = m.M
	b = m.StepsLeft
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if oX == 1 {
		goto dY
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iI
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 213
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 202
	m.StepsLeft = b - 1
	Fn1069(m, o4, 87, k+16)
	a = m.M
	b = m.StepsLeft
dZ:
	m.G0 = k + 224
	s = iz
	goto a
d0:
	if uint32(w) <= uint32(B) {
		I = B
		goto j
	}
	eh = B + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eh
	if w == eh {
		goto d1
	}
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if 9 < uint32((oQ-48)&65535) {
		goto dT
	}
	av = B + 4
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	if uint32(w) <= uint32(av) {
		I = av
		goto j
	}
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if uint32((oR-48)&65535) < 10 {
		av = av + 2
		goto d2
	}
	I = av
	goto j
bz:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if d2 == 46 {
		goto d0
	}
	if base.B2i32(d2 == 69)|base.B2i32(d2 == 101) != 0 {
		I = B
		goto j
	}
	goto bA
bB:
	d3 = x
	my = 0
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	mz = base.I64_extend_i32_u((ot+208)&255) + my*10
	hX = d3 + 2
	if uint32(hX) < uint32(x+hW&-2) {
		d3 = hX
		my = mz
		goto d3
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mL = base.F64_convert_i64_u(mz)
	if aC == 45 {
		goto d4
	}
	aA = mL
d5:
	mA = base.I64_reinterpret_f64(aA)
	hY = 0
	if base.B2i32(mA == int64(-9223372036854775807-1))|base.B2i32(base.F64_ge(aA, float64(-2.147483648e+09)) == hY)|(base.B2i32(base.F64_le(aA, float64(2.147483647e+09)) == hY)|base.F64_ne(aA, base.F64_trunc(aA))) != 0 {
		goto d6
	}
	mB = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(aA)) | -541165879296
d7:
	*(*int64)(unsafe.Add(a, uint32(ou)+16)) = mB
	s = 1
	goto a
d4:
	aA = base.F64_neg(mL)
	goto d5
d6:
	mB = mA
	goto d7
R:
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mO = *(*float64)(unsafe.Add(a, uint32(t)+8))
	if aC == 45 {
		goto d8
	}
	G = mO
d9:
	mC = base.I64_reinterpret_f64(G)
	mD = mC & 9223372036854775807
	mE = 9218868437227405312
	eg = 0
	if base.B2i32(mC == int64(-9223372036854775807-1))|base.B2i32(mD == mE)|base.B2i32(uint64(mE) < uint64(mD))|base.B2i32(base.F64_ge(G, float64(-2.147483648e+09)) == eg)|(base.B2i32(base.F64_le(G, float64(2.147483647e+09)) == eg)|base.F64_ne(G, base.F64_trunc(G))) == eg {
		goto ea
	}
	if base.F64_ne(G, G) != 0 {
		goto eb
	}
	mP = G
ec:
	mF = base.I64_reinterpret_f64(mP)
ed:
	*(*int64)(unsafe.Add(a, uint32(oD)+16)) = mF
	s = 1
	goto a
ee:
	*(*float64)(unsafe.Add(a, uint32(cr))) = mM
	d7 = 1
	goto Q
bC:
	*(*int32)(unsafe.Add(a, uint32(h0))) = x
	goto ee
bE:
	d6 = bg
	dj = di
	goto P
bF:
	d4 = bh - 55
	goto O
ef:
	m.StepsLeft = b - 1
	Fn10874(m, aJ, ia)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = fC
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fC
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fC
	*(*uint16)(unsafe.Add(a, uint32(v)+40)) = uint16(ee)
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = ee
	m.StepsLeft = b - 1
	rs = Fn10900(m, v+8, x, cs, v+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(cr))) = rs
	ef = h5
	goto T
bH:
	h6 = d8 + 2
	if bi != h6 {
		d8 = h6
		goto bG
	}
	goto S
bI:
	m.StepsLeft = b - 1
	ox = Fn1773(m, v+8, cs)
	a = m.M
	b = m.StepsLeft
	if ox == 0 {
		ed = d9
		goto bM
	}
	oy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h8 = oy
	goto bJ
bK:
	ea = x
	aJ = d9
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if h9 != 95 {
		goto eh
	}
	eb = aJ
ei:
	ib = ea + 2
	if uint32(ib) < uint32(bi) {
		ea = ib
		aJ = eb
		goto eg
	}
	ic = eb
	goto bL
eh:
	ia = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(ia) <= uint32(aJ) {
		goto ef
	}
	oz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*uint8)(unsafe.Add(a, uint32(oz+aJ))) = uint8(h9)
	eb = aJ + 1
	goto ei
d8:
	G = base.F64_neg(mO)
	goto d9
ea:
	mF = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(G)) | -541165879296
	goto ed
eb:
	mP = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ec
d1:
	ei = 1
	ie = 12
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if oE == ei {
		s = ie
		goto a
	}
	ig = 1
	ih = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+116))
	if uint32(ih) < uint32(ej) {
		goto ej
	}
	el = ig
	em = ei
ek:
	io = 8411268
	oH = m.G0
	j = oH - 224
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = em
	ip = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, j+213, ip, j+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = el
	m.StepsLeft = b - 1
	Fn2728(m, j+202, ip, j+32)
	a = m.M
	b = m.StepsLeft
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if oI == 1 {
		goto el
	}
	oP = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = io
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 213
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 202
	m.StepsLeft = b - 1
	Fn1069(m, oP, 87, j+16)
	a = m.M
	b = m.StepsLeft
em:
	m.G0 = j + 224
	s = ie
	goto a
ej:
	aa = ih
	ct = ig
	ii = ei
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	switch oF - 10 {
	case 0:
		goto eo
	default:
	case 3:
		goto ep
	}
	cu = aa
	bj = ct
	bk = ii + 1
x:
	in = cu + 2
	if uint32(in) < uint32(ej) {
		aa = in
		ct = bj
		ii = bk
		goto en
	}
	el = bj
	em = bk
	goto ek
eo:
	im = 1
	cu = aa
	bj = ct + im
	bk = im
	goto x
ep:
	ek = 1
	ij = ct + ek
	ik = aa + 2
	if uint32(ej) <= uint32(ik) {
		cu = aa
		bj = ij
		bk = ek
		goto x
	}
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if oG == 10 {
		goto eq
	}
	il = aa
er:
	cu = il
	bj = ij
	bk = ek
	goto x
eq:
	il = ik
	goto er
el:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = bl
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aK
	iq = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = iq + 7456
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(j)+92)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = aK + 184
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = j + 88
	ir = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if ir != 0 {
		goto es
	}
et:
	en = 1
ac:
	oK = *(*int32)(unsafe.Add(a, uint32(aK+en<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = oK
	iu = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(iu)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = iu
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = el
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	oM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = io
	if oL != 0 {
		goto eu
	}
	iv = 8637602
ev:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = iv
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 202
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 213
	oN = m.G0
	iw = 16
	cv = oN - iw
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = j
	m.StepsLeft = b - 1
	Fn6544(m, j+88, j+60, 0, 87, cv+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cv + iw
	ix = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if ix != 0 {
		goto ew
	}
ex:
	iy = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if iy != 0 {
		goto ey
	}
ez:
	m.StepsLeft = b - 1
	Fn3107(m, j+88)
	a = m.M
	b = m.StepsLeft
	goto em
es:
	is = 2
	it = *(*int32)(unsafe.Add(a, uint32(iq)+568))
	if it == 0 {
		en = is
		goto ac
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(ir)+296))
	if oJ != it {
		en = is
		goto ac
	}
	goto et
eu:
	iv = oM
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn1062(m, ix)
	a = m.M
	b = m.StepsLeft
	goto ex
ey:
	oO = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	Fn3111(m, j+88, iy, oO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	goto ez
dW:
	ac = iB
	cx = iA
	iC = eo
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	switch oU - 10 {
	case 0:
		goto eB
	default:
	case 3:
		goto eC
	}
	cy = ac
	bm = cx
	bn = iC + 1
y:
	iH = cy + 2
	if uint32(iH) < uint32(ep) {
		ac = iH
		cx = bm
		iC = bn
		goto eA
	}
	er = bm
	es = bn
	goto dX
eB:
	iG = 1
	cy = ac
	bm = cx + iG
	bn = iG
	goto y
eC:
	eq = 1
	iD = cx + eq
	iE = ac + 2
	if uint32(ep) <= uint32(iE) {
		cy = ac
		bm = iD
		bn = eq
		goto y
	}
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if oV == 10 {
		goto eD
	}
	iF = ac
eE:
	cy = iF
	bm = iD
	bn = eq
	goto y
eD:
	iF = iE
	goto eE
dY:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = bo
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aL
	iK = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = iK + 7456
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(k)+172)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = aL + 184
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = k + 88
	iL = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if iL != 0 {
		goto eF
	}
eG:
	et = 1
ad:
	oZ = *(*int32)(unsafe.Add(a, uint32(aL+et<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = oZ
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = iO
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = es
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = er
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+12)))
	o1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = iI
	if o0 != 0 {
		goto eH
	}
	iP = 8637602
eI:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = iP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 202
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 213
	o2 = m.G0
	iQ = 16
	cz = o2 - iQ
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = k
	m.StepsLeft = b - 1
	Fn6544(m, k+88, k+60, 0, 87, cz+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cz + iQ
	iR = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if iR != 0 {
		goto eJ
	}
eK:
	iS = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if iS != 0 {
		goto eL
	}
eM:
	m.StepsLeft = b - 1
	Fn3107(m, k+88)
	a = m.M
	b = m.StepsLeft
	goto dZ
eF:
	iM = 2
	iN = *(*int32)(unsafe.Add(a, uint32(iK)+568))
	if iN == 0 {
		et = iM
		goto ad
	}
	oY = *(*int32)(unsafe.Add(a, uint32(iL)+296))
	if oY != iN {
		et = iM
		goto ad
	}
	goto eG
eH:
	iP = o1
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn1062(m, iR)
	a = m.M
	b = m.StepsLeft
	goto eK
eL:
	o3 = *(*int32)(unsafe.Add(a, uint32(k)+196))
	m.StepsLeft = b - 1
	Fn3111(m, k+88, iS, o3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	goto eM
dU:
	iT = 1
	iU = *(*int32)(unsafe.Add(a, uint32(cA)+120))
	ev = *(*int32)(unsafe.Add(a, uint32(cA)+116))
	if uint32(iU) < uint32(ev) {
		goto eN
	}
	i1 = eu
	i2 = iT
eO:
	m.StepsLeft = b - 1
	Fn6818(m, cA, 8463657, i2, i1)
	a = m.M
	b = m.StepsLeft
	goto dV
eN:
	ad = iU
	iV = eu
	cB = iT
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	switch o6 - 10 {
	case 0:
		goto eQ
	default:
	case 3:
		goto eR
	}
	cC = ad
	bp = iV + 1
	bq = cB
z:
	i0 = cC + 2
	if uint32(i0) < uint32(ev) {
		ad = i0
		iV = bp
		cB = bq
		goto eP
	}
	i1 = bp
	i2 = bq
	goto eO
eQ:
	iZ = 1
	cC = ad
	bp = iZ
	bq = cB + iZ
	goto z
eR:
	ew = 1
	iW = cB + ew
	iX = ad + 2
	if uint32(ev) <= uint32(iX) {
		cC = ad
		bp = ew
		bq = iW
		goto z
	}
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	if o7 == 10 {
		goto eS
	}
	iY = ad
eT:
	cC = iY
	bp = ew
	bq = iW
	goto z
eS:
	iY = iX
	goto eT
dQ:
	cD = I + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	if w == cD {
		goto dx
	}
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	i4 = cD
	i5 = o8
	goto dR
dB:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[27]))))
	if pb != 0 {
		goto aa
	}
	ae = br
	goto w
dC:
	*(*int32)(unsafe.Add(a, uint32(ex))) = ae + i9<<1
	dk = rt
	goto ab
c:
	*(*int32)(unsafe.Add(a, uint32(ex))) = x
	dk = float64(0)
	goto ab
dD:
	jb = ja
	goto dE
dF:
	jc = ja
	goto dG
dH:
	mQ = math.Float64frombits(uint64(0xfff0000000000000))
	goto dI
dJ:
	H = base.F64_neg(dk)
	goto dK
dL:
	mK = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(H)) | -541165879296
	goto dO
dM:
	mR = math.Float64frombits(uint64(0x7ff8000000000000))
	goto dN
dy:
	jd = 1
	je = *(*int32)(unsafe.Add(a, uint32(cF)+120))
	eC = *(*int32)(unsafe.Add(a, uint32(cF)+116))
	if uint32(je) < uint32(eC) {
		goto eU
	}
	jl = eB
	jm = jd
eV:
	m.StepsLeft = b - 1
	Fn6818(m, cF, 8476619, jm, jl)
	a = m.M
	b = m.StepsLeft
	goto dz
eU:
	af = je
	jf = eB
	cG = jd
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	switch pp - 10 {
	case 0:
		goto eX
	default:
	case 3:
		goto eY
	}
	cH = af
	bt = jf + 1
	bu = cG
A:
	jk = cH + 2
	if uint32(jk) < uint32(eC) {
		af = jk
		jf = bt
		cG = bu
		goto eW
	}
	jl = bt
	jm = bu
	goto eV
eX:
	jj = 1
	cH = af
	bt = jj
	bu = cG + jj
	goto A
eY:
	eD = 1
	jg = cG + eD
	jh = af + 2
	if uint32(eC) <= uint32(jh) {
		cH = af
		bt = eD
		bu = jg
		goto A
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
	if pq == 10 {
		goto eZ
	}
	ji = af
e0:
	cH = ji
	bt = eD
	bu = jg
	goto A
eZ:
	ji = jh
	goto e0
dv:
	jn = 1
	jo = *(*int32)(unsafe.Add(a, uint32(cI)+120))
	eF = *(*int32)(unsafe.Add(a, uint32(cI)+116))
	if uint32(jo) < uint32(eF) {
		goto e1
	}
	jv = eE
	jw = jn
e2:
	m.StepsLeft = b - 1
	Fn6818(m, cI, 8463906, jw, jv)
	a = m.M
	b = m.StepsLeft
	goto dw
e1:
	ag = jo
	jp = eE
	cJ = jn
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	switch ps - 10 {
	case 0:
		goto e4
	default:
	case 3:
		goto e5
	}
	cK = ag
	bv = jp + 1
	bw = cJ
B:
	ju = cK + 2
	if uint32(ju) < uint32(eF) {
		ag = ju
		jp = bv
		cJ = bw
		goto e3
	}
	jv = bv
	jw = bw
	goto e2
e4:
	jt = 1
	cK = ag
	bv = jt
	bw = cJ + jt
	goto B
e5:
	eG = 1
	jq = cJ + eG
	jr = ag + 2
	if uint32(eF) <= uint32(jr) {
		cK = ag
		bv = eG
		bw = jq
		goto B
	}
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	if pt == 10 {
		goto e6
	}
	js = ag
e7:
	cK = js
	bv = eG
	bw = jq
	goto B
e6:
	js = jr
	goto e7
c9:
	ai = jz
	cL = jy
	jA = eH
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	switch pv - 10 {
	case 0:
		goto e9
	default:
	case 3:
		goto fa
	}
	cM = ai
	bx = cL
	by = jA + 1
C:
	jF = cM + 2
	if uint32(jF) < uint32(eI) {
		ai = jF
		cL = bx
		jA = by
		goto e8
	}
	eK = bx
	eL = by
	goto da
e9:
	jE = 1
	cM = ai
	bx = cL + jE
	by = jE
	goto C
fa:
	eJ = 1
	jB = cL + eJ
	jC = ai + 2
	if uint32(eI) <= uint32(jC) {
		cM = ai
		bx = jB
		by = eJ
		goto C
	}
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	if pw == 10 {
		goto fb
	}
	jD = ai
fc:
	cM = jD
	bx = jB
	by = eJ
	goto C
fb:
	jD = jC
	goto fc
db:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = bz
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = aM
	jI = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = jI + 7456
	*(*uint8)(unsafe.Add(a, uint32(l)+144)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(l)+92)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(l)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+164)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(l)+172)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = aM + 184
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 88
	jJ = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if jJ != 0 {
		goto fd
	}
fe:
	eM = 1
ae:
	pA = *(*int32)(unsafe.Add(a, uint32(aM+eM<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = pA
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(jM)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jM
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = eL
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = eK
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	pC = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = jG
	if pB != 0 {
		goto ff
	}
	jN = 8637602
fg:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = jN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 202
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 213
	pD = m.G0
	jO = 16
	cN = pD - jO
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = l
	m.StepsLeft = b - 1
	Fn6544(m, l+88, l+60, 0, 87, cN+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cN + jO
	jP = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if jP != 0 {
		goto fh
	}
fi:
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if jQ != 0 {
		goto fj
	}
fk:
	m.StepsLeft = b - 1
	Fn3107(m, l+88)
	a = m.M
	b = m.StepsLeft
	goto dc
fd:
	jK = 2
	jL = *(*int32)(unsafe.Add(a, uint32(jI)+568))
	if jL == 0 {
		eM = jK
		goto ae
	}
	pz = *(*int32)(unsafe.Add(a, uint32(jJ)+296))
	if pz != jL {
		eM = jK
		goto ae
	}
	goto fe
ff:
	jN = pC
	goto fg
fh:
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
	goto fi
fj:
	pE = *(*int32)(unsafe.Add(a, uint32(l)+196))
	m.StepsLeft = b - 1
	Fn3111(m, l+88, jQ, pE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = 0
	goto fk
g:
	az = ay - 6
	goto L
bc:
	jV = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA + jV
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(eT)))
	E = int32(uint32(eR) >> 1)
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+36)))
	bB = 0
	if C != 0 {
		goto fl
	}
	cQ = jV
fm:
	if uint32(E) <= 15 {
		goto fn
	}
	m.StepsLeft = b - 1
	pM = Fn330(m, cQ, E)
	a = m.M
	b = m.StepsLeft
	if pM != 0 {
		goto D
	}
	if uint32(E) < 1073741823 {
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	ke = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = pN + ke
	m.StepsLeft = b - 1
	Fn1069(m, aj, 129, 0)
	a = m.M
	b = m.StepsLeft
	pO = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = pO - ke
	kf = bB
fo:
	cS = kf
af:
	if cS == 0 {
		goto fp
	}
	*(*int64)(unsafe.Add(a, uint32(eT)+16)) = base.I64_extend_i32_u(cS) | -489626271744
	s = 0
	goto a
fl:
	cQ = C
	goto fm
D:
	m.StepsLeft = b - 1
	pQ = Fn5975(m, aj, C, E, jW)
	a = m.M
	b = m.StepsLeft
	cS = pQ
	goto af
d:
	m.StepsLeft = b - 1
	pP = Fn5976(m, aj, C, E, jW)
	a = m.M
	b = m.StepsLeft
	cS = pP
	goto af
fn:
	if E == 0 {
		goto D
	}
	jX = E & 3
	if 4 <= uint32(E) {
		goto fq
	}
	j1 = bB
	j2 = bB
fr:
	eW = cQ + j2<<1
	j3 = j1
	j4 = jX
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	j5 = pK | j3
	j6 = j4 - 1
	if j6 != 0 {
		eW = eW + 2
		j3 = j5
		j4 = j6
		goto fs
	}
	j7 = j5
ft:
	if uint32(j7&65535) <= 255 {
		goto D
	}
	if 2 < uint32(E) {
		goto d
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	pL = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	j8 = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[24])))
	if E == 1 {
		goto fu
	}
	if 127 < uint32(cR) {
		goto d
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[25]))))
	if j9 == 255 {
		goto d
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if 127 < uint32(ka) {
		goto d
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+uint32(_consts[25]))))
	if kb == 255 {
		goto d
	}
	kc = j8 + j9<<8 + kb<<2
fv:
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	if kd != 0 {
		kf = kd
		goto fo
	}
	goto d
fq:
	aN = cQ
	jY = bB
	jZ = bB
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(aN+6))))
	j0 = 4
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(aN+j0))))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(aN+2))))
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	eU = pG | (pH | (pI | (pJ | jY)))
	eV = jZ + j0
	if E&12 != eV {
		aN = aN + 8
		jY = eU
		jZ = eV
		goto fw
	}
	if jX == 0 {
		j7 = eU
		goto ft
	}
	j1 = eU
	j2 = eV
	goto fr
fu:
	if 255 < uint32(cR) {
		goto d
	}
	kc = j8 + cR<<2 + 16384
	goto fv
fp:
	s = 11
	goto a
bd:
	eX = 1
	kg = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if pR == eX {
		s = kg
		goto a
	}
	kh = 1
	ki = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	if uint32(ki) < uint32(eY) {
		goto fx
	}
	e0 = kh
	e1 = eX
fy:
	kp = 8482594
	pU = m.G0
	n = pU - 224
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = e1
	kq = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, n+213, kq, n+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e0
	m.StepsLeft = b - 1
	Fn2728(m, n+202, kq, n+32)
	a = m.M
	b = m.StepsLeft
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if pV == 1 {
		goto fz
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = kp
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 213
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 202
	m.StepsLeft = b - 1
	Fn1069(m, p2, 87, n+16)
	a = m.M
	b = m.StepsLeft
fA:
	m.G0 = n + 224
	s = kg
	goto a
fx:
	al = ki
	cT = kh
	kj = eX
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	switch pS - 10 {
	case 0:
		goto fC
	default:
	case 3:
		goto fD
	}
	cU = al
	bC = cT
	bD = kj + 1
E:
	ko = cU + 2
	if uint32(ko) < uint32(eY) {
		al = ko
		cT = bC
		kj = bD
		goto fB
	}
	e0 = bC
	e1 = bD
	goto fy
fC:
	kn = 1
	cU = al
	bC = cT + kn
	bD = kn
	goto E
fD:
	eZ = 1
	kk = cT + eZ
	kl = al + 2
	if uint32(eY) <= uint32(kl) {
		cU = al
		bC = kk
		bD = eZ
		goto E
	}
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(al)+2)))
	if pT == 10 {
		goto fE
	}
	km = al
fF:
	cU = km
	bC = kk
	bD = eZ
	goto E
fE:
	km = kl
	goto fF
fz:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = bE
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = aO
	kr = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = kr + 7456
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(n)+92)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(n)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(n)+172)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = aO + 184
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = n + 88
	ks = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if ks != 0 {
		goto fG
	}
fH:
	e2 = 1
ag:
	pX = *(*int32)(unsafe.Add(a, uint32(aO+e2<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = pX
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = kv
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = e0
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	pZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = kp
	if pY != 0 {
		goto fI
	}
	kw = 8637602
fJ:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = kw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 202
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 213
	p0 = m.G0
	kx = 16
	cV = p0 - kx
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = n
	m.StepsLeft = b - 1
	Fn6544(m, n+88, n+60, 0, 87, cV+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cV + kx
	ky = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if ky != 0 {
		goto fK
	}
fL:
	kz = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if kz != 0 {
		goto fM
	}
fN:
	m.StepsLeft = b - 1
	Fn3107(m, n+88)
	a = m.M
	b = m.StepsLeft
	goto fA
fG:
	kt = 2
	ku = *(*int32)(unsafe.Add(a, uint32(kr)+568))
	if ku == 0 {
		e2 = kt
		goto ag
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ks)+296))
	if pW != ku {
		e2 = kt
		goto ag
	}
	goto fH
fI:
	kw = pZ
	goto fJ
fK:
	m.StepsLeft = b - 1
	Fn1062(m, ky)
	a = m.M
	b = m.StepsLeft
	goto fL
fM:
	p1 = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	Fn3111(m, n+88, kz, p1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = 0
	goto fN
fO:
	fv = 1
	mb = 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	re = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if re == fv {
		y = mb
		goto b
	}
	mc = 1
	md = *(*int32)(unsafe.Add(a, uint32(at)+120))
	fw = *(*int32)(unsafe.Add(a, uint32(at)+116))
	if uint32(md) < uint32(fw) {
		goto fP
	}
	fy = mc
	fz = fv
fQ:
	mk = 8493761
	rh = m.G0
	r = rh - 224
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = fz
	ml = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, r+213, ml, r+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = fy
	m.StepsLeft = b - 1
	Fn2728(m, r+202, ml, r+32)
	a = m.M
	b = m.StepsLeft
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if ri == 1 {
		goto fR
	}
	rp = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = mk
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = r + 213
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 202
	m.StepsLeft = b - 1
	Fn1069(m, rp, 87, r+16)
	a = m.M
	b = m.StepsLeft
fS:
	m.G0 = r + 224
	y = mb
	goto b
n:
	goto fO
bf:
	z = t + 8
	kE = t + 12
	p5 = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if p5 != 1 {
		e5 = bF
		goto ah
	}
	if uint32(aP) <= uint32(bF) {
		goto fT
	}
	bG = bF
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if uint32(kF) <= 255 {
		goto fV
	}
	m.StepsLeft = b - 1
	qc = Fn5134(m, z)
	a = m.M
	b = m.StepsLeft
	if qc != 0 {
		e5 = bG
		goto ah
	}
	bH = 0
k:
	if bH == 0 {
		goto fW
	}
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = qj
	am = qi
	goto bg
ai:
	bH = 1
	goto k
ah:
	qd = *(*int32)(unsafe.Add(a, uint32(z)+20))
	kK = aP - e5
	e6 = int32(uint32(kK) >> 1)
	kL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if uint32(qd) < uint32(e6+kL) {
		goto fX
	}
	kM = kL
fY:
	kN = kK & -2
	if kN != 0 {
		goto fZ
	}
f0:
	qh = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = qh + e6
	goto ai
fT:
	bH = 1
	goto k
fV:
	kG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	p6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if kG == p6 {
		goto f1
	}
	kH = kF
	kI = kG
f2:
	qa = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*uint8)(unsafe.Add(a, uint32(qa+kI))) = uint8(kH)
	qb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = qb + 1
	kJ = bG + 2
	if uint32(kJ) < uint32(aP) {
		bG = kJ
		goto fU
	}
	goto ai
f1:
	m.StepsLeft = b - 1
	p7 = Fn1105(m, kE, 1)
	a = m.M
	b = m.StepsLeft
	if p7 != 0 {
		p8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
		p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
		kH = p9
		kI = p8
		goto f2
	}
	bH = 0
	goto k
fX:
	m.StepsLeft = b - 1
	qe = Fn1106(m, kE, e6)
	a = m.M
	b = m.StepsLeft
	if qe != 0 {
		qf = *(*int32)(unsafe.Add(a, uint32(z)+16))
		kM = qf
		goto fY
	}
	bH = 0
	goto k
fZ:
	qg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, qg+kM<<1, e5, kN)
	goto f0
fW:
	y = 11
	goto b
bh:
	if kO == 34 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	e8 = 1
	kV = 12
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qt = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if qt == e8 {
		y = kV
		goto b
	}
	kW = 1
	kX = *(*int32)(unsafe.Add(a, uint32(an)+120))
	e9 = *(*int32)(unsafe.Add(a, uint32(an)+116))
	if uint32(kX) < uint32(e9) {
		goto f4
	}
	fb = kW
	fc = e8
f5:
	k4 = 8482634
	qw = m.G0
	o = qw - 224
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = fc
	k5 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, o+213, k5, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = fb
	m.StepsLeft = b - 1
	Fn2728(m, o+202, k5, o+32)
	a = m.M
	b = m.StepsLeft
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if qx == 1 {
		goto f6
	}
	qE = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k4
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 213
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 202
	m.StepsLeft = b - 1
	Fn1069(m, qE, 87, o+16)
	a = m.M
	b = m.StepsLeft
f7:
	m.G0 = o + 224
	y = kV
	goto b
f3:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+120)))
	if kQ == kR {
		goto f8
	}
	if 1073741823 <= uint32(kQ-kR) {
		goto f9
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+36)))
	kU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	qq = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if qq == 1 {
		goto ga
	}
	m.StepsLeft = b - 1
	qs = Fn5138(m, t+8, kU, kT)
	a = m.M
	b = m.StepsLeft
	cX = qs
aj:
	if cX == 0 {
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(kP)+16)) = base.I64_extend_i32_u(cX) | -489626271744
	y = 0
	goto b
f8:
	qk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+112))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[0])))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+448))
	cX = qn
	goto aj
f9:
	bI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(bI)+160))
	kS = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+160)) = qo + kS
	m.StepsLeft = b - 1
	Fn11038(m, bI, 129, 0, kS)
	a = m.M
	b = m.StepsLeft
	qp = *(*int32)(unsafe.Add(a, uint32(bI)+160))
	*(*int32)(unsafe.Add(a, uint32(bI)+160)) = qp - 1
	y = 11
	goto b
ga:
	m.StepsLeft = b - 1
	qr = Fn5137(m, t+8, kU, kT)
	a = m.M
	b = m.StepsLeft
	cX = qr
	goto aj
gb:
	y = 11
	goto b
f4:
	ao = kX
	cY = kW
	kY = e8
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	switch qu - 10 {
	case 0:
		goto gd
	default:
	case 3:
		goto ge
	}
	cZ = ao
	bJ = cY
	bK = kY + 1
F:
	k3 = cZ + 2
	if uint32(k3) < uint32(e9) {
		ao = k3
		cY = bJ
		kY = bK
		goto gc
	}
	fb = bJ
	fc = bK
	goto f5
gd:
	k2 = 1
	cZ = ao
	bJ = cY + k2
	bK = k2
	goto F
ge:
	fa = 1
	kZ = cY + fa
	k0 = ao + 2
	if uint32(e9) <= uint32(k0) {
		cZ = ao
		bJ = kZ
		bK = fa
		goto F
	}
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	if qv == 10 {
		goto gf
	}
	k1 = ao
gg:
	cZ = k1
	bJ = kZ
	bK = fa
	goto F
gf:
	k1 = k0
	goto gg
f6:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bL
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = aQ
	k6 = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = k6 + 7456
	*(*uint8)(unsafe.Add(a, uint32(o)+144)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(o)+92)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(o)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(o)+164)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(o)+172)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = aQ + 184
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = o + 88
	k7 = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	if k7 != 0 {
		goto gh
	}
gi:
	fd = 1
ak:
	qz = *(*int32)(unsafe.Add(a, uint32(aQ+fd<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = qz
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+84)) = uint8(la)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = la
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = fc
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = fb
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(an)+12)))
	qB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = k4
	if qA != 0 {
		goto gj
	}
	lb = 8637602
gk:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = lb
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 202
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 213
	qC = m.G0
	lc = 16
	c0 = qC - lc
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = o
	m.StepsLeft = b - 1
	Fn6544(m, o+88, o+60, 0, 87, c0+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c0 + lc
	ld = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if ld != 0 {
		goto gl
	}
gm:
	le = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if le != 0 {
		goto gn
	}
gp:
	m.StepsLeft = b - 1
	Fn3107(m, o+88)
	a = m.M
	b = m.StepsLeft
	goto f7
gh:
	k8 = 2
	k9 = *(*int32)(unsafe.Add(a, uint32(k6)+568))
	if k9 == 0 {
		fd = k8
		goto ak
	}
	qy = *(*int32)(unsafe.Add(a, uint32(k7)+296))
	if qy != k9 {
		fd = k8
		goto ak
	}
	goto gi
gj:
	lb = qB
	goto gk
gl:
	m.StepsLeft = b - 1
	Fn1062(m, ld)
	a = m.M
	b = m.StepsLeft
	goto gm
gn:
	qD = *(*int32)(unsafe.Add(a, uint32(o)+196))
	m.StepsLeft = b - 1
	Fn3111(m, o+88, le, qD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	goto gp
e:
	q3 = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if q3 != 1 {
		goto al
	}
	if uint32(J&65535) <= 255 {
		goto gq
	}
	m.StepsLeft = b - 1
	q8 = Fn5134(m, t+8)
	a = m.M
	b = m.StepsLeft
	if q8 != 0 {
		goto al
	}
	y = 11
	goto b
am:
	if uint32(lh) <= 9 {
		fq = lg
		goto an
	}
	if uint32((bN-65)&65535) <= 25 {
		goto gr
	}
	fq = bN - 87
an:
	if uint32(lj) <= 9 {
		fr = li
		goto ao
	}
	if uint32((bO-65)&65535) <= 25 {
		goto gs
	}
	fr = bO - 87
ao:
	if uint32(ll) <= 9 {
		fs = lk
		goto ap
	}
	if uint32((bP-65)&65535) <= 25 {
		goto gt
	}
	fs = bP - 87
ap:
	if uint32(ln) <= 9 {
		ft = lm
		goto aq
	}
	if uint32((bQ-65)&65535) <= 25 {
		goto gu
	}
	ft = bQ - 87
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + 12
	J = fr<<8 | fq<<12 | fs&255<<4 | ft&255
	goto e
bi:
	J = 8
	goto e
bn:
	if uint32(am-bM) < 8 {
		goto l
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	lg = bN - 48
	lh = lg & 65535
	if uint32(lh) < 10 {
		goto ar
	}
	switch bN - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ar
	default:
	}
l:
	if am == bM {
		goto as
	}
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if uint32((lo-48)&65535) < 10 {
		goto at
	}
	switch lo - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto at
	default:
	}
as:
	fe = 1
	ls = 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qF = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if qF == fe {
		y = ls
		goto b
	}
	lt = 1
	lu = *(*int32)(unsafe.Add(a, uint32(ap)+120))
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+116))
	if uint32(lu) < uint32(ff) {
		goto gv
	}
	fh = lt
	fi = fe
gw:
	lB = 8509093
	qI = m.G0
	p = qI - 224
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = fi
	lC = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, p+213, lC, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = fh
	m.StepsLeft = b - 1
	Fn2728(m, p+202, lC, p+32)
	a = m.M
	b = m.StepsLeft
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if qJ == 1 {
		goto gx
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = lB
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = p + 213
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 202
	m.StepsLeft = b - 1
	Fn1069(m, qQ, 87, p+16)
	a = m.M
	b = m.StepsLeft
gy:
	m.G0 = p + 224
	y = ls
	goto b
bm:
	J = 9
	goto e
bl:
	J = 13
	goto e
bk:
	J = 10
	goto e
bj:
	J = 12
	goto e
ar:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	li = bO - 48
	lj = li & 65535
	if uint32(lj) < 10 {
		goto gz
	}
	switch bO - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto l
	}
gz:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	lk = bP - 48
	ll = lk & 65535
	if uint32(ll) < 10 {
		goto gA
	}
	switch bP - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto l
	}
gA:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+10)))
	lm = bQ - 48
	ln = lm & 65535
	if uint32(ln) < 10 {
		goto am
	}
	switch bQ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto am
	default:
		goto l
	}
at:
	c1 = A + 6
	if c1 == am {
		aR = c1
		goto f
	}
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	if uint32((lp-48)&65535) < 10 {
		goto au
	}
	switch lp - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto au
	default:
		aR = c1
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	goto as
au:
	c2 = A + 8
	if c2 == am {
		aR = c2
		goto f
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if uint32((lq-48)&65535) < 10 {
		goto gB
	}
	switch lq - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		aR = c2
		goto f
	}
gB:
	c3 = A + 10
	if c3 == am {
		aR = c3
		goto f
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if uint32((lr-48)&65535) < 10 {
		goto gC
	}
	switch lr - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		aR = c3
		goto f
	}
gC:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	aq = lu
	c4 = lt
	lv = fe
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	switch qG - 10 {
	case 0:
		goto gE
	default:
	case 3:
		goto gF
	}
	c5 = aq
	bR = c4
	bS = lv + 1
G:
	lA = c5 + 2
	if uint32(lA) < uint32(ff) {
		aq = lA
		c4 = bR
		lv = bS
		goto gD
	}
	fh = bR
	fi = bS
	goto gw
gE:
	lz = 1
	c5 = aq
	bR = c4 + lz
	bS = lz
	goto G
gF:
	fg = 1
	lw = c4 + fg
	lx = aq + 2
	if uint32(ff) <= uint32(lx) {
		c5 = aq
		bR = lw
		bS = fg
		goto G
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	if qH == 10 {
		goto gG
	}
	ly = aq
gH:
	c5 = ly
	bR = lw
	bS = fg
	goto G
gG:
	ly = lx
	goto gH
gx:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = bT
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = aS
	lD = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = lD + 7456
	*(*uint8)(unsafe.Add(a, uint32(p)+144)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(p)+92)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(p)+172)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = aS + 184
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 88
	lE = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	if lE != 0 {
		goto gI
	}
gJ:
	fj = 1
av:
	qL = *(*int32)(unsafe.Add(a, uint32(aS+fj<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = qL
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(lH)
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = lH
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = fi
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = fh
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	qN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = lB
	if qM != 0 {
		goto gK
	}
	lI = 8637602
gL:
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = lI
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 202
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 213
	qO = m.G0
	lJ = 16
	c6 = qO - lJ
	m.G0 = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = p
	m.StepsLeft = b - 1
	Fn6544(m, p+88, p+60, 0, 87, c6+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c6 + lJ
	lK = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if lK != 0 {
		goto gM
	}
gN:
	lL = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if lL != 0 {
		goto gO
	}
gP:
	m.StepsLeft = b - 1
	Fn3107(m, p+88)
	a = m.M
	b = m.StepsLeft
	goto gy
gI:
	lF = 2
	lG = *(*int32)(unsafe.Add(a, uint32(lD)+568))
	if lG == 0 {
		fj = lF
		goto av
	}
	qK = *(*int32)(unsafe.Add(a, uint32(lE)+296))
	if qK != lG {
		fj = lF
		goto av
	}
	goto gJ
gK:
	lI = qN
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn1062(m, lK)
	a = m.M
	b = m.StepsLeft
	goto gN
gO:
	qP = *(*int32)(unsafe.Add(a, uint32(p)+196))
	m.StepsLeft = b - 1
	Fn3111(m, p+88, lL, qP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	goto gP
bo:
	as = lO
	c7 = lN
	lP = fk
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	switch qS - 10 {
	case 0:
		goto gR
	default:
	case 3:
		goto gS
	}
	c8 = as
	bU = c7
	bV = lP + 1
H:
	lU = c8 + 2
	if uint32(lU) < uint32(fl) {
		as = lU
		c7 = bU
		lP = bV
		goto gQ
	}
	fn = bU
	fo = bV
	goto bp
gR:
	lT = 1
	c8 = as
	bU = c7 + lT
	bV = lT
	goto H
gS:
	fm = 1
	lQ = c7 + fm
	lR = as + 2
	if uint32(fl) <= uint32(lR) {
		c8 = as
		bU = lQ
		bV = fm
		goto H
	}
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if qT == 10 {
		goto gT
	}
	lS = as
gU:
	c8 = lS
	bU = lQ
	bV = fm
	goto H
gT:
	lS = lR
	goto gU
bq:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = bW
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = aT
	lX = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+176)) = lX + 7456
	*(*uint8)(unsafe.Add(a, uint32(q)+144)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(q)+92)) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(q)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(q)+164)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(q)+172)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(q)+168)) = aT + 184
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = q + 88
	lY = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	if lY != 0 {
		goto gV
	}
gW:
	fp = 1
aw:
	qX = *(*int32)(unsafe.Add(a, uint32(aT+fp<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = qX
	l2 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(l2)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = fo
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = fn
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	qZ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = lV
	if qY != 0 {
		goto gX
	}
	l3 = 8637602
gY:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 202
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 213
	q0 = m.G0
	l4 = 16
	c9 = q0 - l4
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = q
	m.StepsLeft = b - 1
	Fn6544(m, q+88, q+60, 0, 87, c9+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c9 + l4
	l5 = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if l5 != 0 {
		goto gZ
	}
g0:
	l6 = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if l6 != 0 {
		goto g1
	}
g2:
	m.StepsLeft = b - 1
	Fn3107(m, q+88)
	a = m.M
	b = m.StepsLeft
	goto br
gV:
	lZ = 2
	l1 = *(*int32)(unsafe.Add(a, uint32(lX)+568))
	if l1 == 0 {
		fp = lZ
		goto aw
	}
	qW = *(*int32)(unsafe.Add(a, uint32(lY)+296))
	if qW != l1 {
		fp = lZ
		goto aw
	}
	goto gW
gX:
	l3 = qZ
	goto gY
gZ:
	m.StepsLeft = b - 1
	Fn1062(m, l5)
	a = m.M
	b = m.StepsLeft
	goto g0
g1:
	q1 = *(*int32)(unsafe.Add(a, uint32(q)+196))
	m.StepsLeft = b - 1
	Fn3111(m, q+88, l6, q1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = 0
	goto g2
gr:
	fq = bN - 55
	goto an
gs:
	fr = bO - 55
	goto ao
gt:
	fs = bP - 55
	goto ap
gu:
	ft = bQ - 55
	goto aq
ax:
	rd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = rd + 1
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(db) <= uint32(da) {
		de = da
		goto ay
	}
	dc = da
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	if base.B2i32(fu == 34)|base.B2i32(fu == 92)|base.B2i32(uint32(fu) < 32) != 0 {
		de = dc
		goto ay
	}
	dd = dc + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dd
	if uint32(dd) < uint32(db) {
		dc = dd
		goto g3
	}
	de = dd
ay:
	if uint32(de) < uint32(db) {
		aP = de
		kD = db
		bF = da
		goto be
	}
	goto n
al:
	l9 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	q9 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if l9 == q9 {
		goto g4
	}
	ma = l9
g5:
	rc = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint16)(unsafe.Add(a, uint32(rc+ma<<1))) = uint16(J)
	goto ax
gq:
	l7 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	q4 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if l7 == q4 {
		goto g6
	}
	l8 = l7
g7:
	q7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint8)(unsafe.Add(a, uint32(l8+q7))) = uint8(J)
	goto ax
g6:
	m.StepsLeft = b - 1
	q5 = Fn1105(m, kC, 1)
	a = m.M
	b = m.StepsLeft
	if q5 != 0 {
		q6 = *(*int32)(unsafe.Add(a, uint32(t)+24))
		l8 = q6
		goto g7
	}
	y = 11
	goto b
g4:
	m.StepsLeft = b - 1
	ra = Fn1106(m, kC, 1)
	a = m.M
	b = m.StepsLeft
	if ra != 0 {
		rb = *(*int32)(unsafe.Add(a, uint32(t)+24))
		ma = rb
		goto g5
	}
	y = 11
	goto b
fP:
	au = md
	df = mc
	me = fv
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	switch rf - 10 {
	case 0:
		goto g9
	default:
	case 3:
		goto ha
	}
	dg = au
	bX = df
	bY = me + 1
I:
	mj = dg + 2
	if uint32(mj) < uint32(fw) {
		au = mj
		df = bX
		me = bY
		goto g8
	}
	fy = bX
	fz = bY
	goto fQ
g9:
	mi = 1
	dg = au
	bX = df + mi
	bY = mi
	goto I
ha:
	fx = 1
	mf = df + fx
	mg = au + 2
	if uint32(fw) <= uint32(mg) {
		dg = au
		bX = mf
		bY = fx
		goto I
	}
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	if rg == 10 {
		goto hb
	}
	mh = au
hc:
	dg = mh
	bX = mf
	bY = fx
	goto I
hb:
	mh = mg
	goto hc
fR:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = bZ
	aU = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = aU
	mm = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = mm + 7456
	*(*uint8)(unsafe.Add(a, uint32(r)+144)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(r)+92)) = uint8(bZ)
	*(*int64)(unsafe.Add(a, uint32(r)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(r)+164)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(r)+172)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(r)+168)) = aU + 184
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = r + 88
	mn = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	if mn != 0 {
		goto hd
	}
he:
	fA = 1
az:
	rk = *(*int32)(unsafe.Add(a, uint32(aU+fA<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = rk
	mq = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+84)) = uint8(mq)
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = mq
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = fz
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = fy
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(at)+12)))
	rm = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = mk
	if rl != 0 {
		goto hf
	}
	mr = 8637602
hg:
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = mr
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + 202
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 213
	rn = m.G0
	ms = 16
	dh = rn - ms
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = r
	m.StepsLeft = b - 1
	Fn6544(m, r+88, r+60, 0, 87, dh+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dh + ms
	mt = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if mt != 0 {
		goto hh
	}
hi:
	mu = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if mu != 0 {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn3107(m, r+88)
	a = m.M
	b = m.StepsLeft
	goto fS
hd:
	mo = 2
	mp = *(*int32)(unsafe.Add(a, uint32(mm)+568))
	if mp == 0 {
		fA = mo
		goto az
	}
	rj = *(*int32)(unsafe.Add(a, uint32(mn)+296))
	if rj != mp {
		fA = mo
		goto az
	}
	goto he
hf:
	mr = rm
	goto hg
hh:
	m.StepsLeft = b - 1
	Fn1062(m, mt)
	a = m.M
	b = m.StepsLeft
	goto hi
hj:
	ro = *(*int32)(unsafe.Add(a, uint32(r)+196))
	m.StepsLeft = b - 1
	Fn3111(m, r+88, mu, ro)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = 0
	goto hk
aA:
	m.StepsLeft = b - 1
	Fn1062(m, mx)
	a = m.M
	b = m.StepsLeft
	s = y
	goto a
bt:
	mw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if mw == e4 {
		s = y
		goto a
	}
	mx = mw
	goto aA
bs:
	mv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if mv != e4 {
		mx = mv
		goto aA
	}
	s = y
	goto a
}
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, hE, b, hF, hG, cr, hH, hI, ba, e, p, cs, hJ, hK, ct, cu int32
	var cv, hL, cw, hM, hN, cx, cy, hO, cz, cA, hP, cB, cC, cD, hQ, cE int32
	var cF, cG, hR, cH, cI, hS, cJ, cK, hT, cL, cM, hU, cN, cO, cP, hV int32
	var cQ, cR, hW, cS, cT, hX, cU, hY, cV, hZ, h0, cW, h1, v, h2, i int32
	var h3, bb, bc, bd, h4, h5, cX, h6, cY, cZ, be, c0, c1, h7, h8, c2 int32
	var w, h9, ia, ib, ic, c3, N, c4, id, I, ie, ig, z, ih, O, c5 int32
	var ii, c6, n, c7, ij, ik, c8, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, c9, da, db, dc, dd, de, ix, iy, iz, df, iA, dg, dh int32
	var iB, di, X, iC, dj, iD, iE, iF, dk, dl, iG, iH, dm, dn, iI, iJ int32
	var Y, do, dp, dq, iK, r, iL, dr, iM, iN, ds, dt, du, dv, iO, dw int32
	var iP, iQ, bf, dx, dy, dz, P, bg, at, iR, iS, dA, iT, iU, Z, iV int32
	var dB, iW, iX, dC, dD, iY, iZ, i0, bh, i1, i2, i3, dE, dF, i4, i5 int32
	var k, i6, d, x, A, i7, dG, dH, dI, dJ, aa, dK, dL, dM, ab, i8 int32
	var dN, dO, au, dP, i9, ja, jb, jc, jd, dQ, dR, dS, bi, bj, dT, bk int32
	var bl, bm, av, dU, bn, bo, dV, dW, bp, dX, dY, dZ, je, y, jf, jg int32
	var jh, bq, aw, d0, ji, F, jj, jk, d1, jl, jm, Q, d2, ax, jn, jo int32
	var jp, jq, d3, jr, js, jt, ju, jv, br, d4, ac, ay, bs, jw, jx, jy int32
	var d5, d6, az, d7, aA, d8, o, d9, ea, bt, aB, bu, eb, ec, ed, ee int32
	var ef, jz, jA, eg, jB, jC, eh, jD, jE, ei, ej, jF, jG, ek, el, em int32
	var en, eo, ep, jH, eq, jI, j, bv, er, es, bw, q, jJ, jK, R, et int32
	var jL, jM, jN, jO, jP, jQ, bx, aC, by, jR, jS, eu, ev, bz, ew, ex int32
	var ey, bA, ez, eA, eB, jT, ad, aD, aE, eC, eD, eE, jU, eF, eG, bB int32
	var eH, aF, S, jV, G, jW, jX, eI, jY, jZ, j0, j1, eJ, j2, j3, T int32
	var eK, aG, j4, j5, j6, j7, eL, j8, j9, eM, ka, kb, kc, kd, ke, kf int32
	var kg, bC, eN, ae, aH, bD, kh, ki, kj, eO, eP, bE, eQ, eR, aI, eS int32
	var kk, eT, bF, kl, eU, km, eV, eW, eX, eY, kn, af, aJ, aK, eZ, e0 int32
	var e1, ko, kp, e2, bG, e3, kq, ag, e4, e5, e6, e7, e8, kr, s, ks int32
	var e9, kt, ku, fa, fb, fc, fd, kv, fe, kw, kx, bH, ff, fg, fh, U int32
	var bI, aL, fi, ky, fj, fk, D, fl, kz, kA, fm, aM, kB, kC, fn, fo int32
	var kD, kE, fp, fq, fr, fs, ft, kF, fu, fv, aN, fw, fx, bJ, kG, V int32
	var bK, kH, kI, fy, fz, aO, fA, fB, fC, B, fD, g, f, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, k9, la, fE, fF, lb, fG, bL, lc, fH int32
	var bM, ld, fI, bN, le, fJ, bO, lf, fK, fL, lg, bP, lh, fM, bQ, li int32
	var fN, fO, l, fP, lj, lk, fQ, ll, fR, bR, lm, ln, lo, lp, lq, fS int32
	var fT, lr, ls, fU, lt, fV, fW, aP, fX, lu, lv, fY, lw, bS, fZ, bT int32
	var E, f0, bU, f1, f2, f3, f4, f5, lx, f6, ly, ah, ai, aj, ak, al int32
	var am, an, ao, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, ap, bV int32
	var J, bW, C, bX, bY, aQ, W, bZ, aq, ar, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aR, gz, gA, gB, gC, gD int32
	var gE, gF, gG, lz, gH, gI, aS, aT, aU, aV, lA, gJ, lB, lC, lD, gK int32
	var gL, lE, lF, gM, lG, gN, gO, lH, t, lI, gP, lJ, lK, lL, lM, gQ int32
	var lN, H, lO, lP, lQ, lR, lS, gR, gS, lT, gT, lU, gU, b0, K int32
	var h, gV, as, gW, gX, gY, gZ, g0, g1, lV, lW, g2, g3, lX, lY, lZ int64
	var l3, g4, l4, l5, l6, l7, l8, g5, g6, l9, b1, b2, ma, g7, mb, g8 int64
	var mc, g9, md, me, mf, ha, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp int64
	var mq, mr, ms, hb, hc, mt, hd, he, mu, hf, hg, mv, hh, hi, mw, hj int64
	var hk, mx, my, hl, hm, hn, ho, mz, hp, hq, mA, hr, hs, mB, ht, hu int64
	var hv, mC, mD, b3, b4, b5, b6, b7, b8, b9, hw, ca, cb, aW, hx, hy int64
	var hz, hA, cc, cd, ce, cf, cg, ch, aX, ci, cj, ck, L, hB, hC, aY int64
	var aZ, a0, a1, a2, a3, cl, cm, cn, co, cp, cq, a4, a5, a6, a7, a8 int64
	var a9, hD, mE, mF int64
	_, _, _, _, _, _, _ = i8, ju, jP, kf, lO, lP, lQ
	u = 0
	h = 0
	hE = m.G0
	b = hE - 800
	m.G0 = b
	hF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Fn7459(m, hF, l2)
	a = m.M
	c = m.StepsLeft
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	gV = *(*int64)(unsafe.Add(a, uint32(hG+72)))
	if gV&-4294967296 != -523986010112 {
		goto W
	}
X:
	m.StepsLeft = c - 1
	hH = Fn7515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if hH == 0 {
		goto Y
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(hI+48)))
	if as&-4294967296 == -523986010112 {
		goto Z
	}
	e = b + 684
	p = base.I32_wrap_i64(as)
	cs = 3
	hJ = p & cs
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(hJ)
	hK = int32(uint32(p)>>2) & cs
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(hK)
	ct = 4
	cu = int32(uint32(p)>>(uint(ct)%32)) & 7
	if cu == ct {
		goto aa
	}
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(cv)
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hL)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cu
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(cv)
ab:
	cw = int32(uint32(p)>>7) & 3
	if cw == 2 {
		goto ac
	}
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(hN)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(base.B2i32(cw != 0))
ad:
	cx = int32(uint32(p)>>9) & 7
	if cx == 4 {
		goto ae
	}
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(cy)
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cx
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(cy)
af:
	cz = int32(uint32(p)>>12) & 7
	if cz == 4 {
		goto ag
	}
	cA = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+29)) = uint16(cA)
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(hP)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cz
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(cA)
ah:
	cB = 3
	cC = int32(uint32(p)>>15) & cB
	if cC == cB {
		goto ai
	}
	cD = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+37)) = uint16(cD)
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cC
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(cD)
aj:
	cE = 3
	cF = int32(uint32(p)>>17) & cE
	if cF == cE {
		goto ak
	}
	cG = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+45)) = uint16(cG)
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cF
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cG)
al:
	cH = int32(uint32(p)>>19) & 3
	if cH == 2 {
		goto am
	}
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+53)) = uint16(cI)
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(hS)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cH
	*(*uint8)(unsafe.Add(a, uint32(e)+55)) = uint8(cI)
an:
	cJ = int32(uint32(p)>>21) & 7
	if cJ == 5 {
		goto ao
	}
	cK = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+61)) = uint16(cK)
	hT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(hT)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cJ
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(cK)
ap:
	cL = int32(uint32(p)>>24) & 3
	if cL == 2 {
		goto aq
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+69)) = uint16(cM)
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cL
	*(*uint8)(unsafe.Add(a, uint32(e)+71)) = uint8(cM)
ar:
	cN = 3
	cO = int32(uint32(p)>>26) & cN
	if cO == cN {
		goto as
	}
	cP = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+77)) = uint16(cP)
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hV)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cO
	*(*uint8)(unsafe.Add(a, uint32(e)+79)) = uint8(cP)
at:
	cQ = int32(uint32(p)>>28) & 3
	if cQ == 2 {
		goto au
	}
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+85)) = uint16(cR)
	hW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(hW)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cQ
	*(*uint8)(unsafe.Add(a, uint32(e)+87)) = uint8(cR)
av:
	cS = int32(uint32(p) >> 30)
	if cS == 2 {
		goto aw
	}
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+93)) = uint16(cT)
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(hX)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = cS
	*(*uint8)(unsafe.Add(a, uint32(e)+95)) = uint8(cT)
ax:
	gX = int64(uint64(as)>>32) & 3
	if gX == 2 {
		goto ay
	}
	cU = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+101)) = uint16(cU)
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(hY)
	*(*uint32)(unsafe.Add(a, uint32(e)+96)) = uint32(gX)
	*(*uint8)(unsafe.Add(a, uint32(e)+103)) = uint8(cU)
az:
	cV = base.I32_wrap_i64(int64(uint64(as)>>34)) & 3
	if cV != 0 {
		goto aA
	}
	h0 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+104)) = uint16(h0)
aB:
	gY = int64(uint64(as)>>36) & 7
	if gY == 6 {
		goto aC
	}
	cW = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+113)) = uint16(cW)
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(h1)
	*(*uint32)(unsafe.Add(a, uint32(e)+108)) = uint32(gY)
	*(*uint8)(unsafe.Add(a, uint32(e)+115)) = uint8(cW)
t:
	v = 0
	h2 = m.G0
	i = h2 - 112
	m.G0 = i
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i + 24
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 34359738368
	bb = i + 48
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h3
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	gZ = *(*int64)(unsafe.Add(a, uint32(bc+32)))
	if gZ&-4294967296 != -523986010112 {
		goto aD
	}
	bd = v
aE:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[0])))
	cX = *(*int32)(unsafe.Add(a, uint32(h5)+316))
	if bd != cX {
		goto aF
	}
	cZ = v
aG:
	g0 = *(*int64)(unsafe.Add(a, uint32(bc+24)))
	if g0&-4294967296 != -523986010112 {
		goto aH
	}
	be = 0
aI:
	if cX != be {
		goto aJ
	}
aK:
	g1 = *(*int64)(unsafe.Add(a, uint32(bc+16)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0 + 24
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h8
	if g1&-4294967296 != -523986010112 {
		goto aL
	}
	c2 = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c2
	m.StepsLeft = c - 1
	w = Fn7574(m, l0, i+16, i+32)
	a = m.M
	c = m.StepsLeft
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 25524904
	ib = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bb != c3 {
		goto aN
	}
aO:
	m.G0 = i + 112
	if w == 0 {
		K = v
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+682)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+664)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+616)) = uint8(N)
	c4 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = c4
	id = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 596
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = id
	if uint32(l2) <= 7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604513
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 800
	m.StepsLeft = c
	return K
W:
	cr = base.I32_wrap_i64(gV)
	if cr != 0 {
		K = cr
		goto b
	}
	goto X
Y:
	K = 0
	goto b
Z:
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gW
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+684)) = uint16(ba)
	*(*uint16)(unsafe.Add(a, uint32(b)+696)) = uint16(ba)
	base.MemoryFill(m, b+700, ba, int32(90))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gW
	goto t
aa:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	goto ab
ac:
	hM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(hM)
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 0
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 0
	goto av
aw:
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = 0
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = 0
	goto az
aA:
	hZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+105)) = uint8(hZ)
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(cV)
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = 0
	goto t
aD:
	bd = base.I32_wrap_i64(gZ)
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = bd
	h6 = 24931
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(h6)
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cY
	cZ = cY
	goto aG
aH:
	be = base.I32_wrap_i64(g0)
	goto aI
aJ:
	c0 = cZ + 1
	c1 = bb + c0<<3
	*(*int32)(unsafe.Add(a, uint32(c1-4))) = be
	h7 = 30062
	*(*uint16)(unsafe.Add(a, uint32(c1-8))) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = c0
	goto aK
aL:
	c2 = base.I32_wrap_i64(g1)
	goto aM
aN:
	m.StepsLeft = c - 1
	Fn1062(m, c3)
	a = m.M
	c = m.StepsLeft
	goto aO
a:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+656)))
	if lI == 0 {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+620))
	if gP == b+632 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, gP)
	a = m.M
	c = m.StepsLeft
u:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+596))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lK
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto aQ
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(lL+72))) = base.I64_extend_i32_u(t)
	lM = *(*int32)(unsafe.Add(a, uint32(l1)))
	gQ = lM & -1048576
	lN = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if lN != 0 {
		K = t
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(gQ)+32))
	lO = 48
	lP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+48))))
	lQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(H)+48)), base.Ui32(int32(72440))))
	lR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+48))))
	lS = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if uint32(lR) < uint32(lS) {
		K = t
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(H)))
	gS = H + 60
	lT = *(*int32)(unsafe.Add(a, uint32(gR)+968))
	if lT != 0 {
		goto v
	}
	gT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+48)))))
	lU = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	if gU == -1 {
		goto aR
	}
	b0 = gU
aS:
	if uint32(gT) < uint32(b0) {
		goto v
	}
	m.StepsLeft = c - 1
	Fn3485(m, gR+832, H, 5, gT, b0)
	a = m.M
	c = m.StepsLeft
v:
	K = t
	goto b
f:
	L = 32
	gi = base.I32_wrap_i64(int64(uint64(b3) >> (uint(L) % 64)))
	gj = base.I32_wrap_i64(int64(uint64(b4) >> (uint(L) % 64)))
	gk = base.I32_wrap_i64(int64(uint64(b5) >> (uint(L) % 64)))
	gl = base.I32_wrap_i64(int64(uint64(b6) >> (uint(L) % 64)))
	gm = base.I32_wrap_i64(int64(uint64(b7) >> (uint(L) % 64)))
	gn = base.I32_wrap_i64(int64(uint64(b8) >> (uint(L) % 64)))
	gp = base.I32_wrap_i64(int64(uint64(b9) >> (uint(L) % 64)))
	if cb&1095216660480 == 0 {
		goto aT
	}
	gq = C & 1
	if gq != 0 {
		goto aU
	}
	hB = aX
aV:
	gr = base.B2i32(gq == 0)
	hC = hB
	gs = 1
aW:
	gt = 0
	gu = base.B2i32(C&256 == gt) | base.B2i32(gi&255 == gt)
	if gu != 0 {
		goto aX
	}
	aY = b3
aY:
	gv = 0
	gw = base.B2i32(C&128 == gv) | base.B2i32(gj&255 == gv)
	if gw != 0 {
		goto aZ
	}
	aZ = b4
a0:
	gx = 0
	gy = base.B2i32(C&64 == gx) | base.B2i32(gk&255 == gx)
	if gy != 0 {
		goto a1
	}
	a0 = b5
a2:
	aR = 0
	gz = 255
	gA = base.B2i32(C&32 == aR) | base.B2i32(gl&gz == aR)
	gB = base.B2i32(C&16 == aR) | base.B2i32(gm&gz == aR)
	if gB != 0 {
		goto a3
	}
	a1 = b7
a4:
	gC = 0
	gD = base.B2i32(C&8 == gC) | base.B2i32(gn&255 == gC)
	if gD != 0 {
		goto a5
	}
	a2 = b8
a6:
	gE = 0
	gF = base.B2i32(C&4 == gE) | base.B2i32(gp&255 == gE)
	if gF != 0 {
		goto a7
	}
	a3 = b9
a8:
	gG = 0
	if bX|base.B2i32(aQ == gG) == gG {
		goto a9
	}
	gH = 0
	if base.B2i32(gw&gu&gy&gA&gB&gD == gH)|base.B2i32(gF&gr == gH) != 0 {
		aS = ap
		aT = W
		aU = aq
		aV = ar
		a4 = aY
		a5 = a3
		a6 = a2
		a7 = a1
		a8 = a0
		a9 = aZ
		goto g
	}
	if bZ&gs != 0 {
		goto ba
	}
	if bY != 0 {
		goto bb
	}
	cl = 4294967296
bc:
	if J&128 != 0 {
		goto bd
	}
	cm = aZ
be:
	if J&64 != 0 {
		goto bf
	}
	cn = a0
bg:
	if J&16 != 0 {
		goto bh
	}
	co = a1
bi:
	if J&8 != 0 {
		goto bj
	}
	cp = a2
bk:
	if J&4 != 0 {
		goto bl
	}
	cq = a3
bm:
	if bW|W&255 != 0 {
		aS = ap
		aT = W
		aU = aq
		aV = ar
		a4 = cl
		a5 = cq
		a6 = cp
		a7 = co
		a8 = cn
		a9 = cm
		goto g
	}
	gI = 1
	aS = gI
	aT = gI
	aU = aq
	aV = 0
	a4 = cl
	a5 = cq
	a6 = cp
	a7 = co
	a8 = cn
	a9 = cm
g:
	*(*uint16)(unsafe.Add(a, uint32(b)+492)) = uint16(aU)
	if gA != 0 {
		goto bn
	}
	hD = b6
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = cc
	*(*uint16)(unsafe.Add(a, uint32(b)+472)) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = base.I64_extend_i32_u(aS) | (base.I64_extend_i32_u(aV)<<40 | base.I64_extend_i32_u(aT)&255<<32)
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	gJ = Fn7727(m, lA+7312, l0, w)
	a = m.M
	c = m.StepsLeft
	if gJ == 0 {
		goto bp
	}
	m.StepsLeft = c - 1
	lB = Fn1018(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if lC == 2 {
		goto bq
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+682)))
	if lE != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
w:
	mE = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mF
	lF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lF
	m.StepsLeft = c - 1
	Fn7565(m, b+204, b+112, b+400, gJ, b+96)
	a = m.M
	c = m.StepsLeft
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if gM != 0 {
		goto bs
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gN
	m.StepsLeft = c - 1
	Fn7521(m, b+304)
	a = m.M
	c = m.StepsLeft
	gO = lG
bt:
	m.StepsLeft = c - 1
	Fn7522(m, b+204)
	a = m.M
	c = m.StepsLeft
	t = gO
	goto a
x:
	ap = u
	bV = gh
	J = gd
	bW = E
	C = ge
	bX = gf
	bY = gg
	aQ = bS
	W = u
	bZ = E
	aq = u
	ar = u
	cc = hz
	cd = h
	ce = h
	cf = h
	cg = h
	ch = h
	aX = h
	ci = h
	cj = h
	ck = hA
	goto f
y:
	gd = gb
	ge = gc
	gf = E
	gg = E
	hz = h
	hA = hy
	gh = 0
	goto x
bu:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605724
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	I = b + 664
	if int32(1)<<(uint(l2)%32)&62 != 0 {
		goto bv
	}
	z = b + 596
	ih = *(*int32)(unsafe.Add(a, uint32(l1)))
	g2 = *(*int64)(unsafe.Add(a, uint32(ih+40)))
	if g2&-4294967296 != -523986010112 {
		goto bw
	}
	O = 0
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if c5 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596375
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iB = *(*int32)(unsafe.Add(a, uint32(l1)))
	g3 = *(*int64)(unsafe.Add(a, uint32(iB+56)))
	if g3&-4294967296 == -523986010112 {
		goto A
	}
	di = base.I32_wrap_i64(g3)
	if di == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c4
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+460)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+420)) = uint8(X)
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dj = b + 400
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iC
	m.StepsLeft = c - 1
	iD = Fn5971(m, dj, l0, di)
	a = m.M
	c = m.StepsLeft
	if iD == X {
		Z = v
		goto d
	}
	m.StepsLeft = c - 1
	iE = Fn1018(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iF
	dk = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if dk != 0 {
		goto bz
	}
	dl = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = dl
	iG = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if iG == 2 {
		goto bB
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+682)))
	if iI != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 0
B:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lZ
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iJ
	Y = b + 204
	do = b + 136
	dp = b + 120
	dq = 0
	iK = m.G0
	r = iK - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = dq
	l3 = *(*int64)(unsafe.Add(a, uint32(dp)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = l3
	iL = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = iL
	m.StepsLeft = c - 1
	Fn2448(m, r+24, r+8)
	a = m.M
	c = m.StepsLeft
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if dr != 0 {
		goto bD
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if iM != 0 {
		goto bE
	}
	ds = dq
	dt = -1
bF:
	du = -2
	dv = *(*int32)(unsafe.Add(a, uint32(b+144)+4))
	m.StepsLeft = c - 1
	iO = Fn1015(m, dv, 8522472)
	a = m.M
	c = m.StepsLeft
	if iO != 0 {
		goto bG
	}
	dw = 8637602
bH:
	iP = *(*int32)(unsafe.Add(a, uint32(do)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = c - 1
	bf = Fn10782(m, du, du, dw, ds, dt, iP, iQ, r+44)
	a = m.M
	c = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if 0 < dx {
		goto bI
	}
	m.StepsLeft = c - 1
	dz = Fn2229(m, bf)
	a = m.M
	c = m.StepsLeft
	if dz&1 != 0 {
		goto bJ
	}
	m.StepsLeft = c - 1
	P = Fn909(m, 48)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 68719476736
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = P + 16
	if bf == bg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = P
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	at = bg
h:
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(at)
	m.G0 = r + 48
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	switch iR {
	case 0:
		goto bL
	default:
	case 2:
		goto bM
	case 4:
		goto bN
	case 6:
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	ie = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(ie)
	lV = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(I))) = lW
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+682)) = uint8(ig)
	goto z
bw:
	O = base.I32_wrap_i64(g2)
	goto bx
C:
	if dh == 0 {
		t = v
		goto a
	}
	goto z
bP:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8595383
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ii = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c6&64 != 0 {
		goto bQ
	}
	n = ii
bR:
	c7 = c6 & 1024
	if c7 != 0 {
		goto bS
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	c8 = ik
bT:
	switch c8 - 43 {
	case 0, 2:
		goto bU
	default:
	}
	m.StepsLeft = c - 1
	iA = Fn5971(m, z, l0, O)
	a = m.M
	c = m.StepsLeft
	dg = iA
bV:
	dh = dg
	goto C
bQ:
	n = O + 8
	goto bR
bU:
	if c5 != 6 {
		goto bP
	}
	if c7 == 0 {
		goto bW
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c9 = iv
	da = ir
	db = it
	dc = is
	dd = iu
	de = iw
bX:
	*(*uint16)(unsafe.Add(a, uint32(z)+84)) = uint16(da)
	*(*uint16)(unsafe.Add(a, uint32(z)+82)) = uint16(dc)
	*(*uint16)(unsafe.Add(a, uint32(z)+80)) = uint16(db)
	*(*uint16)(unsafe.Add(a, uint32(z)+78)) = uint16(dd)
	*(*uint16)(unsafe.Add(a, uint32(z)+76)) = uint16(c9)
	*(*uint16)(unsafe.Add(a, uint32(z)+74)) = uint16(de)
	ix = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = ix
	iy = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(z)+72)) = uint16(iy)
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+86)))
	if iz != 0 {
		dg = 1
		goto bV
	}
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+86)) = uint8(df)
	dh = df
	goto C
bS:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c8 = ij
	goto bT
bW:
	il = int32(*(*uint16)(unsafe.Add(a, uint32(n)+10)))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	c9 = ip
	da = il
	db = in
	dc = im
	dd = io
	de = iq
	goto bX
A:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+704)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+712)))
	if dC|dD != 0 {
		goto bY
	}
	lu = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+492)) = uint16(lu)
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+789)))
	if lv != 0 {
		goto bZ
	}
	bS = u
b0:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+780))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+772))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+764))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+756))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+748))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+740))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+732))
	hw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+696)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+716))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+724))
	bT = 1021
	E = 1
	f0 = 476
	bU = 0
	switch l2 - E {
	case 0:
		ap = u
		bV = bU
		J = 28
		bW = E
		C = 29
		bX = E
		bY = E
		aQ = bS
		W = u
		bZ = E
		aq = u
		ar = u
		cc = h
		cd = h
		ce = h
		cf = h
		cg = h
		ch = h
		aX = h
		ci = h
		cj = h
		ck = aW
		goto f
	case 1:
		goto b1
	case 2:
		goto b2
	case 3:
		goto b3
	case 4:
		goto b4
	case 5:
		ak = bT
		al = u
		am = bU
		an = f0
		ao = u
		goto e
	case 6:
		goto b5
	default:
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if 3 <= uint32(f1) {
		goto bu
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+685)))
	if uint32(f2) < 3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8587643
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+460)))
	if iV == 0 {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if dB == b+436 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn1062(m, dB)
	a = m.M
	c = m.StepsLeft
D:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+400))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	t = Z
	goto a
bz:
	dl = dk
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 1
	iH = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iH
	dm = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if dm != 0 {
		goto b7
	}
	dn = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dn
	goto B
b7:
	dn = dm
	goto b8
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 1
	goto B
bK:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610741
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	at = dr
	goto h
bE:
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(iN)
	g4 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	ds = base.I32_wrap_i64(int64(uint64(g4) >> 32))
	dt = base.I32_wrap_i64(g4)
	goto bF
bG:
	dw = dv
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	if dx == 7 {
		goto b9
	}
	dy = 4
ca:
	at = dy
	goto h
b9:
	dy = 2
	goto ca
bJ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	at = dz & 254
	goto h
bL:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Z = iU
	goto d
bO:
	if l0 != 0 {
		goto cb
	}
cc:
	Z = v
	goto d
bN:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	Z = v
	goto d
bM:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	Z = v
	goto d
cb:
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iS + dA
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iT - dA
	goto cc
bY:
	switch l2 - 1 {
	case 0, 3, 4:
		goto cd
	case 1:
		goto ce
	default:
	}
E:
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+700))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+708))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l6
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+696)))
	*(*uint16)(unsafe.Add(a, uint32(b)+560)) = uint16(iZ)
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	bh = Fn7727(m, i0+7312, l0, w)
	a = m.M
	c = m.StepsLeft
	if bh == 0 {
		t = v
		goto a
	}
	m.StepsLeft = c - 1
	i1 = Fn1018(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if i2 == 2 {
		goto cf
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+682)))
	if i4 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
F:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l8
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i5
	k = b + 528
	i6 = m.G0
	d = i6 - 464
	m.G0 = d
	x = b + 536
	g5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(x)))
	A = b + 24
	l9 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = l9
	i7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = i7
	m.StepsLeft = c - 1
	Fn2448(m, d+448, d+56)
	a = m.M
	c = m.StepsLeft
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+460)))
	if dG != 0 {
		goto ch
	}
	dH = -1
	dI = base.I32_wrap_i64(g6)
	if 4 <= uint32(dI) {
		goto ci
	}
	dJ = dI
cj:
	if g6&1095216660480 == 0 {
		goto ck
	}
	aa = dJ
cl:
	dK = -1
	dL = base.I32_wrap_i64(g5)
	if 4 <= uint32(dL) {
		goto cm
	}
	dM = dL
cn:
	if g5&1095216660480 == 0 {
		goto co
	}
	ab = dM
cp:
	i8 = base.B2i32(aa&ab == -1)
	if aa&ab == -1 {
		goto cq
	}
	dN = aa
cr:
	if aa&ab == -1 {
		goto cs
	}
	dO = ab
ct:
	au = d + 457
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+448))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+456)))
	if dP == 0 {
		goto cu
	}
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(A)+9)) = uint16(jb)
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	*(*uint8)(unsafe.Add(a, uint32(A)+11)) = uint8(jc)
	jd = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+456)) = uint8(jd)
	dQ = base.I32_wrap_i64(b1)
	dR = base.I32_wrap_i64(int64(uint64(b1) >> 32))
cv:
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(A))) = b1
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+444)) = dS
	b2 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	bi = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if base.B2i32(bj == dS)|base.B2i32(bj != dT) != 0 {
		bn = bj
		bo = dT
		goto G
	}
	bk = bi + 1
	bl = 8522473
cw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if av == 0 {
		bn = av
		bo = bm
		goto G
	}
	dU = 1
	if av == bm {
		bk = bk + dU
		bl = bl + dU
		goto cw
	}
	bn = av
	bo = bm
G:
	if bn-bo != 0 {
		goto cx
	}
	dV = 8637602
cy:
	dW = 0
	m.StepsLeft = c - 1
	bp = Fn10782(m, dO, dN, dV, dR, dQ, dW, -1, d+444)
	a = m.M
	c = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(d)+444))
	if dW < dX {
		goto cz
	}
	m.StepsLeft = c - 1
	dZ = Fn2229(m, bp)
	a = m.M
	c = m.StepsLeft
	if dZ&1 != 0 {
		goto cA
	}
	m.StepsLeft = c - 1
	y = Fn909(m, 48)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = y + 16
	if bp != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610741
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	if dD != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8510860
	m.StepsLeft = c - 1
	Fn11038(m, l0, 555, b - -64, 1)
	a = m.M
	c = m.StepsLeft
	t = v
	goto a
cd:
	if dC != 0 {
		goto E
	}
	if !(8 <= uint32(l2)) {
		iY = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[36])))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
		m.StepsLeft = c - 1
		Fn11038(m, l0, 555, b+48, 1)
		a = m.M
		c = m.StepsLeft
		t = v
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604473
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = i3
	dE = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if dE != 0 {
		goto cC
	}
	dF = 2
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dF
	goto F
cC:
	dF = dE
	goto cD
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1
	goto F
c:
	m.G0 = d + 464
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+532)))
	if fz != 0 {
		goto cE
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aO
	fA = l2 - 1
	if 5 <= uint32(fA) {
		goto cF
	}
	m.StepsLeft = c - 1
	Fn7567(m, b+400, aO)
	a = m.M
	c = m.StepsLeft
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if fB != 0 {
		goto cG
	}
	fC = 2
	B = *(*int32)(unsafe.Add(a, uint32(fA<<(uint(fC)%32))+uint32(_consts[37])))
	fD = B & fC
	g = b + 304
	f = b + 400
	mh = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = mh
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if kJ != 0 {
		goto cH
	}
cI:
	mi = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = mi
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if kL != 0 {
		goto cJ
	}
cK:
	mj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = mj
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if kN != 0 {
		goto cL
	}
cM:
	mk = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = mk
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if kP != 0 {
		goto cN
	}
cO:
	ml = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ml
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if kR != 0 {
		goto cP
	}
cQ:
	mm = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = mm
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if kT != 0 {
		goto cR
	}
cS:
	mn = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = mn
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if kV != 0 {
		goto cT
	}
cU:
	mo = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = mo
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if kX != 0 {
		goto cV
	}
cW:
	mp = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = mp
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if kZ != 0 {
		goto cX
	}
cY:
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+72)))
	*(*uint16)(unsafe.Add(a, uint32(g)+72)) = uint16(k1)
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+73)))
	if k2 != 0 {
		goto cZ
	}
c0:
	mq = *(*int64)(unsafe.Add(a, uint32(f)+76))
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = mq
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if k4 != 0 {
		goto c1
	}
c2:
	mr = *(*int64)(unsafe.Add(a, uint32(f)+84))
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = mr
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+88)))
	if k6 != 0 {
		goto c3
	}
c4:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+92)))
	*(*uint16)(unsafe.Add(a, uint32(g)+92)) = uint16(k8)
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+93)))
	if k9 != 0 {
		goto c5
	}
c6:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	fF = base.B2i32(fD == 0) & base.B2i32(fE != 0)
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if lb != 0 {
		goto c7
	}
	bL = fF
	hc = h
c8:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if lc != 0 {
		goto c9
	}
	bM = bL
	he = h
da:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if ld != 0 {
		goto db
	}
	bN = bM
	hg = h
dc:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if le != 0 {
		goto dd
	}
	bO = bN
	hi = h
de:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if lf != 0 {
		goto df
	}
	fL = bO
	hk = h
dg:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if lg != 0 {
		goto dh
	}
	hl = h
	hm = 0
di:
	hn = hl
	ho = hm
	bP = fL
dj:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+52)))
	if lh != 0 {
		goto dk
	}
	bQ = bP
	hq = 0
dl:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	if li != 0 {
		goto dm
	}
	fO = bQ
	hs = h
dn:
	l = b + 204
	mB = *(*int64)(unsafe.Add(a, uint32(g)))
	fP = 0
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+93)))
	if lj != 0 {
		goto do
	}
	fQ = fP
dp:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	if (base.B2i32(ll != 0)|fO)&1 != 0 {
		fR = fQ
		goto H
	}
	base.MemoryFill(m, l, int32(0), int32(100))
dq:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(b)+300)))
	if ln == 0 {
		goto dr
	}
	m.StepsLeft = c - 1
	lo = Fn1018(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if lp == 2 {
		goto ds
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+682)))
	if lr != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
I:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = mD
	ls = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ls
	m.StepsLeft = c - 1
	Fn7565(m, b+196, b+16, b+204, bh, b)
	a = m.M
	c = m.StepsLeft
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if fU != 0 {
		goto du
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	m.StepsLeft = c - 1
	Fn7521(m, b+172)
	a = m.M
	c = m.StepsLeft
	fW = lt
dv:
	m.StepsLeft = c - 1
	Fn7522(m, b+196)
	a = m.M
	c = m.StepsLeft
	aP = fW
i:
	m.StepsLeft = c - 1
	Fn7521(m, b+500)
	a = m.M
	c = m.StepsLeft
	fX = aP
dw:
	m.StepsLeft = c - 1
	Fn7522(m, b+528)
	a = m.M
	c = m.StepsLeft
	t = fX
	goto a
ch:
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto c
ci:
	dJ = dH
	goto cj
ck:
	aa = dH
	goto cl
cm:
	dM = dK
	goto cn
co:
	ab = dK
	goto cp
cq:
	dN = 2
	goto cr
cs:
	dO = 2
	goto ct
cu:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	*(*uint8)(unsafe.Add(a, uint32(A)+11)) = uint8(i9)
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(A)+9)) = uint16(ja)
	dQ = -1
	dR = 0
	goto cv
cx:
	dV = bi
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if dX == 7 {
		goto dx
	}
	dY = 4
dy:
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(dY)
	goto c
dx:
	dY = 2
	goto dy
cA:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	je = dZ & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(je)
	goto c
j:
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if bK != 0 {
		goto dz
	}
dA:
	fy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if fy != V+16 {
		goto dB
	}
dC:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto c
dD:
	if aN == 0 {
		goto c
	}
	V = aN
	goto j
k:
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(kG)
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	goto c
J:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ei != fw {
		goto dE
	}
dF:
	fx = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if bq != fx {
		goto dG
	}
dH:
	if ej != 0 {
		goto dD
	}
	bJ = aN
	goto k
K:
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	aN = fv
	goto J
dI:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	if jf == 0 {
		bJ = y
		goto k
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if jg|jh == 0 {
		bJ = y
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = 549755813888
	bq = d + 188
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = d + 176
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = y
	aw = d + 172
	d0 = d + 112
	ji = m.G0
	F = ji - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(d0)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	jl = *(*int32)(unsafe.Add(a, uint32(d1)))
	jm = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	m.StepsLeft = c - 1
	Q = Fn10785(m, jk, jl, jm, F+12)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if d2 == 15 {
		goto dK
	}
	br = d2
dL:
	if br == 7 {
		goto dM
	}
	d4 = 5
dN:
	if 0 < br {
		az = d4
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(ay) < uint32(Q) {
		goto dO
	}
	d6 = Q
dP:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d6
dQ:
	az = 0
L:
	m.G0 = F + 16
	if az&1 == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	kF = az & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(kF)
	fu = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if fu == bq {
		V = y
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, fu)
	a = m.M
	c = m.StepsLeft
	V = y
	goto j
dK:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(jn) < uint32(Q) {
		goto dS
	}
	d3 = ax
dT:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(d0)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.StepsLeft = c - 1
	ju = Fn10785(m, js, jt, Q, F+12)
	a = m.M
	c = m.StepsLeft
	jv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	br = jv
	goto dL
dS:
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	m.StepsLeft = c - 1
	jp = Fn2271(m, ax, Q-jo)
	a = m.M
	c = m.StepsLeft
	if jp == 0 {
		az = 3
		goto L
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aw)))
	d3 = jq
	goto dT
dM:
	d4 = 3
	goto dN
dO:
	bs = Q - ay
	jw = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(jw-ay) < uint32(bs) {
		goto dU
	}
	d5 = ay
dV:
	d6 = d5 + bs
	goto dP
dU:
	m.StepsLeft = c - 1
	jx = Fn2271(m, ac, bs)
	a = m.M
	c = m.StepsLeft
	if jx == 0 {
		goto dQ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d5 = jy
	goto dV
dR:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = d7
	aA = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if aA != 0 {
		goto dW
	}
	d8 = 2
dX:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d8
	ma = *(*int64)(unsafe.Add(a, uint32(d)+156))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ma
	o = d + 164
	g7 = *(*int64)(unsafe.Add(a, uint32(d+48)))
	d9 = base.I32_wrap_i64(int64(uint64(g7) >> 32))
	ea = d9 + base.I32_wrap_i64(g7)<<1
	bt = d9
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bt) < uint32(ea) {
		goto dZ
	}
d0:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
M:
	ei = d + 124
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ei
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 68719476736
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+168)))
	if ej == 0 {
		goto l
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	if jF == 0 {
		goto d1
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	jH = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if (ep^base.B2i32(uint32(jH) < 2))&1 == 0 {
		goto K
	}
	eq = ep
d2:
	jI = m.G0
	j = jI - 48
	m.G0 = j
	bv = d + 176
	er = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	if es != 0 {
		goto d3
	}
	bw = 2
d4:
	q = d + 112
	jJ = *(*int32)(unsafe.Add(a, uint32(q)))
	jK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = c - 1
	R = Fn10788(m, bw, er, jJ, jK, j+28)
	a = m.M
	c = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if et == 15 {
		goto d5
	}
	bx = et
d6:
	if bx <= 0 {
		goto d7
	}
	if bx == 7 {
		goto d8
	}
	eR = 5
d9:
	aI = eR
m:
	m.G0 = j + 48
	eS = aI & 255
	if eS&1 != 0 {
		goto ea
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+180))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+176))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	if kl != 0 {
		e2 = eT
		bG = bF
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = eT
	if bF != 0 {
		goto eb
	}
	eU = 2
ec:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = eU
	km = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if km == 0 {
		goto dJ
	}
ed:
	eV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	mc = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = mc
	if uint32(eV) < 4 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8601426
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	d8 = aA
	goto dX
n:
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(jE)
	goto M
ef:
	eh = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(eh)
	jD = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(eh)
	goto M
eg:
	jB = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(jB)
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(jC)
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	goto n
eh:
	jA = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(jA)
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(o))) = eg
	goto n
ei:
	ef = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(ef)
	jz = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(jz)
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	goto n
ej:
	switch eb - 72 {
	case 0:
		goto eg
	default:
		bt = aB + 2
		goto dY
	case 3:
		goto ei
	case 32:
		goto eh
	case 35:
		goto ef
	}
dZ:
	aB = bt
	bu = 0
ek:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if eb == 39 {
		goto el
	}
	ec = 1
	if bu&ec == 0 {
		goto ej
	}
	ed = ec
em:
	ee = aB + 2
	if uint32(ee) < uint32(ea) {
		aB = ee
		bu = ed
		goto ek
	}
	goto d0
el:
	ed = bu ^ 1
	goto em
l:
	aN = y
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = e2
	if bG != 0 {
		goto en
	}
	e3 = 2
eo:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = e3
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = b2
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b2
	md = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = md
	me = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = me
	kq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kq
	ag = d + 96
	e4 = 24
	e5 = d + e4
	e6 = 8
	e7 = d + e6
	e8 = 0
	kr = m.G0
	s = kr - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = e8
	mf = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = mf
	ks = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ks
	m.StepsLeft = c - 1
	Fn2448(m, s+e4, s+e6)
	a = m.M
	c = m.StepsLeft
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+36)))
	if e9 != 0 {
		goto ep
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	if kt != 0 {
		goto eq
	}
	fa = e8
	fb = -1
er:
	fc = -2
	fd = *(*int32)(unsafe.Add(a, uint32(d+32)+4))
	m.StepsLeft = c - 1
	kv = Fn1015(m, fd, 8522472)
	a = m.M
	c = m.StepsLeft
	if kv != 0 {
		goto es
	}
	fe = 8637602
et:
	kw = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.StepsLeft = c - 1
	bH = Fn10782(m, fc, fc, fe, fa, fb, kw, kx, s+44)
	a = m.M
	c = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if 0 < ff {
		goto eu
	}
	m.StepsLeft = c - 1
	fh = Fn2229(m, bH)
	a = m.M
	c = m.StepsLeft
	if fh&1 != 0 {
		goto ev
	}
	m.StepsLeft = c - 1
	U = Fn909(m, 48)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 68719476736
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = U + 16
	if bH == bI {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = U
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	aL = bI
o:
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(aL)
	m.G0 = s + 48
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if fi != 0 {
		goto ex
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ky
	fj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if fj != 0 {
		goto ey
	}
	fk = 2
ez:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fk
	D = *(*int32)(unsafe.Add(a, uint32(d)+96))
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = fl
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = D
	mg = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(d))) = mg
	kz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(kA) < uint32(fm+aM) {
		goto eA
	}
	fn = fm
eB:
	fo = aM << 1
	if fo != 0 {
		goto eC
	}
eD:
	kE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = kE + aM
	fp = 0
eE:
	fq = fp & 255
	if fq&1 != 0 {
		goto eF
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fr
	fs = D
	ft = fr
eG:
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(k))) = fs
	m.StepsLeft = c - 1
	Fn7521(m, d+76)
	a = m.M
	c = m.StepsLeft
eH:
	m.StepsLeft = c - 1
	Fn7522(m, d+96)
	a = m.M
	c = m.StepsLeft
	goto l
d1:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if jG == 0 {
		goto dI
	}
	ek = *(*int32)(unsafe.Add(a, uint32(x)+16))
	el = 2
	em = base.B2i32(uint32(ek) < uint32(el))
	en = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if em^base.B2i32(uint32(en) < uint32(el)) != 0 {
		eq = em
		goto d2
	}
	if ek == en {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d7
	if aA != 0 {
		goto eI
	}
	eo = 2
eJ:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = eo
	goto ed
eI:
	eo = aA
	goto eJ
d3:
	bw = es
	goto d4
d5:
	jL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(R) <= uint32(jL) {
		goto eK
	}
	jM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = c - 1
	jN = Fn11068(m, q, R-jM, 32)
	a = m.M
	c = m.StepsLeft
	if jN == 0 {
		aI = 3
		goto m
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	jP = Fn10788(m, bw, er, jO, R, j+28)
	a = m.M
	c = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bx = jQ
	goto d6
d7:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(R) <= uint32(aC) {
		goto eL
	}
	by = R - aC
	jR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(jR-aC) < uint32(by) {
		goto eM
	}
	ev = aC
eN:
	bz = ev + by
eO:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bz
	ew = bz
eP:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if ex != 0 {
		goto eQ
	}
	ey = 2
eR:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ey
	mb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = mb
	if eq&1 != 0 {
		goto eS
	}
	bA = 2
eT:
	if uint32(bA) < 4 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8601426
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	bz = R
	goto eO
eM:
	m.StepsLeft = c - 1
	jS = Fn11068(m, q, by, 32)
	a = m.M
	c = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if jS == 0 {
		ew = eu
		goto eP
	}
	ev = eu
	goto eN
eQ:
	ey = ex
	goto eR
eS:
	bA = 1
	goto eT
eV:
	jU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if eF != 0 {
		goto eW
	}
	eG = 2
eX:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = eG
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = jU
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = bB
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = j + 40
	eH = 16
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = j + eH
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bv
	aF = j + 44
	S = j + 28
	jV = m.G0
	G = jV - eH
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bB
	jW = *(*int32)(unsafe.Add(a, uint32(S)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	eI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(eI)))
	j0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	j2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	m.StepsLeft = c - 1
	T = Fn10787(m, jX, jY, jZ, j1<<11&14336, j2, j3, G+12)
	a = m.M
	c = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eK == 15 {
		goto eY
	}
	bC = eK
eZ:
	if bC == 7 {
		goto e0
	}
	eN = 5
e1:
	if 0 < bC {
		bE = eN
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(aH) < uint32(T) {
		goto e2
	}
	eP = T
e3:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eP
e4:
	bE = 0
O:
	m.G0 = G + 16
	eQ = bE & 255
	if eQ&1 == 0 {
		aI = bB
		goto m
	}
	aI = eQ
	goto m
eU:
	g8 = *(*int64)(unsafe.Add(a, uint32(j)))
	ez = base.I32_wrap_i64(g8)
	if ez == 0 {
		goto P
	}
	eA = base.I32_wrap_i64(int64(uint64(g8) >> 32))
	eB = eA + ez<<1
	jT = base.I32_wrap_i64(int64(base.Ui64(int64(30118131752501323)) >> (uint(base.I64_extend_i32_u(bA<<4)) % 64)))
	ad = eA
	aD = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = ad + 2
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if eC == 39 {
		goto e5
	}
	eD = 1
	if aD&eD == 0 {
		goto e6
	}
	eE = eD
e7:
	if uint32(aE) < uint32(eB) {
		ad = aE
		aD = eE
		goto Q
	}
P:
	goto eV
e6:
	switch eC - 72 {
	case 0, 3, 32, 34, 35:
		goto e8
	default:
	}
e9:
	if uint32(aE) < uint32(eB) {
		ad = aE
		aD = 0
		goto Q
	}
	goto P
e5:
	eE = aD ^ 1
	goto e7
e8:
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(jT)
	goto e9
eW:
	eG = eF
	goto eX
eY:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	j4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(j4) < uint32(T) {
		goto fa
	}
	eL = aG
fb:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(S)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(eM)))
	kc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.StepsLeft = c - 1
	kf = Fn10787(m, j9, ka, kb, kd<<11&14336, ke, T, G+12)
	a = m.M
	c = m.StepsLeft
	kg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bC = kg
	goto eZ
fa:
	j5 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = c - 1
	j6 = Fn2271(m, aG, T-j5)
	a = m.M
	c = m.StepsLeft
	if j6 == 0 {
		bE = 3
		goto O
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	eL = j7
	goto fb
e0:
	eN = 3
	goto e1
e2:
	bD = T - aH
	kh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(kh-aH) < uint32(bD) {
		goto fc
	}
	eO = aH
fd:
	eP = eO + bD
	goto e3
fc:
	m.StepsLeft = c - 1
	ki = Fn2271(m, ae, bD)
	a = m.M
	c = m.StepsLeft
	if ki == 0 {
		goto e4
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eO = kj
	goto fd
d8:
	eR = 3
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	kk = eS & 6
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(kk)
	goto l
eb:
	eU = bF
	goto ec
fe:
	ko = *(*int32)(unsafe.Add(a, uint32(d)+180))
	kp = *(*int32)(unsafe.Add(a, uint32(d)+176))
	e2 = ko
	bG = kp
	goto N
ee:
	g9 = *(*int64)(unsafe.Add(a, uint32(d+40)))
	eW = base.I32_wrap_i64(g9)
	if eW == 0 {
		goto R
	}
	eX = base.I32_wrap_i64(int64(uint64(g9) >> 32))
	eY = eX + eW<<1
	kn = base.I32_wrap_i64(int64(base.Ui64(int64(30118131752501323)) >> (uint(base.I64_extend_i32_u(eV<<4)) % 64)))
	af = eX
	aJ = 0
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = af + 2
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if eZ == 39 {
		goto ff
	}
	e0 = 1
	if aJ&e0 == 0 {
		goto fg
	}
	e1 = e0
fh:
	if uint32(aK) < uint32(eY) {
		af = aK
		aJ = e1
		goto S
	}
R:
	goto fe
fg:
	switch eZ - 72 {
	case 0, 3, 32, 34, 35:
		goto fi
	default:
	}
fj:
	if uint32(aK) < uint32(eY) {
		af = aK
		aJ = 0
		goto S
	}
	goto R
ff:
	e1 = aJ ^ 1
	goto fh
fi:
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(kn)
	goto fj
en:
	e3 = bG
	goto eo
ew:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8610741
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	aL = e9
	goto o
eq:
	ku = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+32)) = uint8(ku)
	ha = *(*int64)(unsafe.Add(a, uint32(s)+24))
	fa = base.I32_wrap_i64(int64(uint64(ha) >> 32))
	fb = base.I32_wrap_i64(ha)
	goto er
es:
	fe = fd
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	if ff == 7 {
		goto fk
	}
	fg = 4
fl:
	aL = fg
	goto o
fk:
	fg = 2
	goto fl
ev:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	aL = fh & 254
	goto o
ex:
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto eH
ey:
	fk = fj
	goto ez
eA:
	m.StepsLeft = c - 1
	kB = Fn11068(m, D+4, aM, 32)
	a = m.M
	c = m.StepsLeft
	if kB == 0 {
		fp = 3
		goto eE
	}
	kC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fn = kC
	goto eB
eC:
	kD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	base.MemoryCopy(m, kD+fn<<1, kz, fo)
	goto eD
eF:
	fs = fl
	ft = fq & 2
	goto eG
dE:
	m.StepsLeft = c - 1
	Fn1062(m, fw)
	a = m.M
	c = m.StepsLeft
	goto dF
dG:
	m.StepsLeft = c - 1
	Fn1062(m, fx)
	a = m.M
	c = m.StepsLeft
	goto dH
dz:
	kH = *(*int32)(unsafe.Add(a, uint32(bK)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	m.StepsLeft = c - 1
	m.T0[kI].(func(*base.Module, int32))(m, bK)
	a = m.M
	c = m.StepsLeft
	goto dA
dB:
	m.StepsLeft = c - 1
	Fn1062(m, fy)
	a = m.M
	c = m.StepsLeft
	goto dC
cE:
	switch fz - 2 {
	case 0:
		goto fm
	default:
	case 2:
		goto fn
	case 4:
		goto fo
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fX = v
	goto dw
fm:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto p
fo:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto p
fn:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto p
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	aP = aO
	goto i
cG:
	switch fB - 2 {
	case 0:
		goto fp
	default:
	case 2:
		goto fq
	case 4:
		goto fr
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aP = 0
	goto i
fp:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto q
fr:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto q
fq:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto q
cH:
	kK = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(kK)
	goto cI
cJ:
	kM = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(kM)
	goto cK
cL:
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(kO)
	goto cM
cN:
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(kQ)
	goto cO
cP:
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(kS)
	goto cQ
cR:
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(kU)
	goto cS
cT:
	kW = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+52)) = uint8(kW)
	goto cU
cV:
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(kY)
	goto cW
cX:
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+68)) = uint8(k0)
	goto cY
cZ:
	k3 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+73)) = uint8(k3)
	goto c0
c1:
	k5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(k5)
	goto c2
c3:
	k7 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(k7)
	goto c4
c5:
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+93)) = uint8(la)
	goto c6
c7:
	ms = *(*int64)(unsafe.Add(a, uint32(g)+32))
	fG = B & 1
	if fG != 0 {
		goto fs
	}
	hb = 0
ft:
	bL = base.B2i32(fG == 0) | fF
	hc = hb
	goto c8
fs:
	hb = ms
	goto ft
c9:
	mt = *(*int64)(unsafe.Add(a, uint32(g)+8))
	fH = B & 4
	if fH != 0 {
		goto fu
	}
	hd = 0
fv:
	bM = base.B2i32(fH == 0) | bL
	he = hd
	goto da
fu:
	hd = mt
	goto fv
db:
	mu = *(*int64)(unsafe.Add(a, uint32(g)+16))
	fI = B & 8
	if fI != 0 {
		goto fw
	}
	hf = 0
fx:
	bN = base.B2i32(fI == 0) | bM
	hg = hf
	goto dc
fw:
	hf = mu
	goto fx
dd:
	mv = *(*int64)(unsafe.Add(a, uint32(g)+24))
	fJ = B & 16
	if fJ != 0 {
		goto fy
	}
	hh = 0
fz:
	bO = base.B2i32(fJ == 0) | bN
	hi = hh
	goto de
fy:
	hh = mv
	goto fz
df:
	mw = *(*int64)(unsafe.Add(a, uint32(g)+84))
	fK = B & 32
	if fK != 0 {
		goto fA
	}
	hj = 0
fB:
	fL = base.B2i32(fK == 0) | bO
	hk = hj
	goto dg
fA:
	hj = mw
	goto fB
dh:
	if B&64 == 0 {
		hn = h
		ho = h
		bP = 1
		goto dj
	}
	mx = *(*int64)(unsafe.Add(a, uint32(g)+40))
	my = *(*int64)(unsafe.Add(a, uint32(g)+76))
	hl = mx
	hm = my
	goto di
dk:
	mz = *(*int64)(unsafe.Add(a, uint32(g)+48))
	fM = B & 128
	if fM != 0 {
		goto fC
	}
	hp = 0
fD:
	bQ = base.B2i32(fM == 0) | bP
	hq = hp
	goto dl
fC:
	hp = mz
	goto fD
dm:
	mA = *(*int64)(unsafe.Add(a, uint32(g)+56))
	fN = B & 256
	if fN != 0 {
		goto fE
	}
	hr = 0
fF:
	fO = base.B2i32(fN == 0) | bQ
	hs = hr
	goto dn
fE:
	hr = mA
	goto fF
H:
	ht = 0
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = ht
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = hs
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = hq
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = hn
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = hc
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hg
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = he
	if fD != 0 {
		goto fG
	}
	hu = ht
fH:
	if fE != 0 {
		goto fI
	}
	hv = 0
fJ:
	*(*int64)(unsafe.Add(a, uint32(l))) = hv
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+72)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(l)+97)) = uint16(bR)
	lm = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+96)) = uint8(lm)
	*(*uint16)(unsafe.Add(a, uint32(l)+92)) = uint16(fR)
	*(*int64)(unsafe.Add(a, uint32(l)+84)) = hk
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = ho
	*(*uint8)(unsafe.Add(a, uint32(l)+99)) = uint8(bR)
	goto dq
do:
	if uint32(B) < 512 {
		fR = fP
		goto H
	}
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(g)+92)))
	fQ = lk
	goto dp
fG:
	hu = mB
	goto fH
fI:
	hv = hu
	goto fJ
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	aP = aO
	goto i
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	lq = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lq
	fS = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if fS != 0 {
		goto fK
	}
	fT = 2
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fT
	goto I
fK:
	fT = fS
	goto fL
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	goto I
du:
	switch fU - 2 {
	case 0:
		goto fM
	default:
	case 2:
		goto fN
	case 4:
		goto fO
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fW = 0
	goto dv
fM:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto r
fO:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto r
fN:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto r
bZ:
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+493)) = uint8(fY)
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+788)))
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(lw)
	bS = fY
	goto b0
T:
	gd = f8
	ge = ga
	gf = 0
	gg = f9
	hz = hw
	hA = hx
	gh = fZ
	goto x
b2:
	f8 = 476
	f9 = 0
	hx = aW
	ga = 1021
	goto T
e:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+492)))
	ap = base.I32_wrap_i64(ca)
	bV = fZ
	J = an
	bW = ao
	C = ak
	bX = am
	bY = al
	aQ = int32(uint32(f7) >> 8)
	W = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	bZ = 0
	aq = f7
	ar = base.I32_wrap_i64(int64(uint64(ca) >> 40))
	cc = hw
	cd = b9
	ce = b8
	cf = b7
	cg = b5
	ch = b4
	aX = cb
	ci = b3
	cj = b6
	ck = aW
	goto f
b5:
	ak = bT
	al = u
	am = bU
	an = f0
	ao = 1
	goto e
b6:
	f5 = 2
	lx = *(*int32)(unsafe.Add(a, uint32(f2<<(uint(f5)%32))+uint32(_consts[38])))
	f6 = 0
	ly = *(*int32)(unsafe.Add(a, uint32(f1<<(uint(f5)%32))+uint32(_consts[39])))
	switch ly - 1 {
	case 0:
		goto fP
	case 1, 2:
		goto U
	case 3:
		ah = bT
		ai = f6
		goto V
	default:
	}
	ah = 29
	ai = 1
V:
	aj = 1
	switch lx - aj {
	case 0:
		goto fQ
	case 1, 2, 3:
		goto U
	case 4:
		goto fR
	default:
		ak = ah
		al = aj
		am = ai
		an = 28
		ao = aj
		goto e
	}
b4:
	f4 = 24
	gb = f4
	gc = f4
	hy = 0
	goto y
b3:
	f3 = 12
	gb = f3
	gc = f3
	hy = aW
	goto y
b1:
	f8 = 448
	f9 = 0
	hx = 0
	ga = 992
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	ah = 992
	ai = f6
	goto V
fR:
	ak = ah
	al = 0
	am = ai
	an = 476
	ao = aj
	goto e
fQ:
	ak = ah
	al = 0
	am = ai
	an = 448
	ao = aj
	goto e
aT:
	gr = 1
	hC = aX
	gs = base.B2i32((gn|gp|gm|gl|gk|gj|gi|aQ)&255 != 0)
	goto aW
aU:
	hB = cb
	goto aV
aX:
	aY = ci
	goto aY
aZ:
	aZ = ch
	goto a0
a1:
	a0 = cg
	goto a2
a3:
	a1 = cf
	goto a4
a5:
	a2 = ce
	goto a6
a7:
	a3 = cd
	goto a8
ba:
	if 8 <= uint32(l2) {
		goto fS
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lH
	m.StepsLeft = c - 1
	Fn11038(m, l0, 555, b+80, 1)
	a = m.M
	c = m.StepsLeft
	t = 0
	goto a
a9:
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+492)))
	aS = ap
	aT = W
	aU = lz
	aV = ar
	a4 = aY
	a5 = a3
	a6 = a2
	a7 = a1
	a8 = a0
	a9 = aZ
	goto g
bb:
	cl = aY
	goto bc
bd:
	cm = 4294967296
	goto be
bf:
	cn = 4294967296
	goto bg
bh:
	co = 4294967296
	goto bi
bj:
	cp = 4294967296
	goto bk
bl:
	cq = 4294967296
	goto bm
bn:
	hD = cj
	goto bo
bp:
	t = 0
	goto a
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lD
	gK = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if gK != 0 {
		goto fT
	}
	gL = 2
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gL
	goto w
fT:
	gL = gK
	goto fU
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	goto w
bs:
	switch gM - 2 {
	case 0:
		goto fV
	default:
	case 2:
		goto fW
	case 4:
		goto fX
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gO = 0
	goto bt
fV:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto s
fX:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto s
fW:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto s
fS:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604473
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	K = 0
	goto b
aR:
	b0 = lU
	goto aS
}
func Fn9857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, c0, i3, c1, c2, c3 int32
	var K, i4, i5, i6, c4, i7, i8, c, i9, ja, jb, c5, jc, c6, jd, je int32
	var c7, jf, c8, jg, jh, ji, c9, aO, da, jj, db, jk, jl, dc, jm, dd int32
	var jn, de, jo, jp, jq, jr, js, jt, n, df, ju, dg, jv, dh, jw, di int32
	var jx, dj, jy, dk, jz, dl, jA, dm, jB, dn, jC, jD, do, jE, jF, aj int32
	var aP, f, jG, dp, ak, jH, jI, jJ, y, aQ, dq, dr, aR, ds, dt, jK int32
	var aS, du, jL, aT, dv, jM, dw, dx, jN, aU, aV, dy, aW, aX, aY, al int32
	var dz, aZ, a0, dA, jO, a1, a2, dB, a3, a4, a5, am, dC, a6, a7, ac int32
	var z, A, a8, dD, dE, a9, dF, dG, jP, ba, dH, jQ, bb, dI, jR, dJ int32
	var jS, jT, jU, B, bc, dK, dL, bd, dM, dN, jV, be, dO, jW, bf, dP int32
	var jX, dQ, C, bg, dR, dS, bh, dT, dU, jY, bi, dV, jZ, bj, dW, j0 int32
	var dX, dY, j1, bk, bl, dZ, bm, bn, bo, an, d0, bp, bq, d1, d2, d3 int32
	var j2, k, ao, br, d4, bs, d5, bt, bu, bv, ap, d6, bw, bx, d7, j3 int32
	var d8, d9, ea, eb, ec, j4, by, j5, aq, j6, j7, j8, ed, j9, ee, ka int32
	var D, bz, ef, eg, bA, eh, ei, kb, bB, ej, kc, bC, ek, kd, el, ke int32
	var bD, em, ar, kf, kg, kh, E, bE, en, eo, bF, ep, eq, ki, bG, er int32
	var kj, bH, es, kk, et, ad, eu, ev, ew, kl, bI, ex, bJ, ey, bK, bL int32
	var bM, as, ez, bN, bO, eA, eB, km, bP, kn, eC, at, bQ, eD, bR, bS int32
	var bT, au, eE, bU, bV, eF, ko, av, bW, eG, bX, bY, bZ, aw, eH, b0 int32
	var b1, eI, kp, b2, eJ, kq, eK, eL, eM, eN, eO, kr, b3, ks, b4, kt int32
	var ku, R, kv, ax, S, kw, eP, eQ, eR, kx, ky, eS, kz, eT, kA, eU int32
	var kB, eV, F, b5, eW, eX, b6, eY, eZ, kC, b7, e0, kD, b8, e1, kE int32
	var e2, kF, kG, G, b9, e3, e4, ca, e5, e6, kH, cb, e7, kI, cc, e8 int32
	var kJ, e9, H, cd, fa, fb, ce, fc, fd, kK, cf, fe, kL, cg, ff, kM int32
	var fg, I, ch, fh, fi, ci, fj, fk, kN, cj, fl, kO, ck, fm, kP, fn int32
	var kQ, kR, fo, kS, h, ay, kT, r, cl, kU, cm, kV, cn, fp, co, cp int32
	var fq, kW, fr, fs, ft, fu, fv, fw, fx, s, t, fy, kX, fz, kY, fA int32
	var kZ, fB, k0, az, k1, k2, k3, k4, fC, fD, fE, k5, k6, k7, fF, k8 int32
	var fG, k9, fH, la, lb, aA, T, lc, fI, fJ, fK, ld, le, fL, lf, fM int32
	var lg, fN, lh, fO, li, fP, lj, lk, ll, fQ, lm, aB, cq, ln, o, fR int32
	var lo, lp, fS, lq, fT, lr, fU, ls, fV, lt, lu, fW, fX, lv, fY, lw int32
	var fZ, f0, cr, f1, lx, f2, ly, f3, lz, lA, f4, f5, lB, f6, lC, f7 int32
	var aC, cs, lD, p, f8, lE, lF, f9, lG, ga, lH, gb, lI, gc, lJ, lK int32
	var gd, ge, lL, gf, lM, gg, lN, gh, lO, O, lP, lQ, gi, lR, gj, lS int32
	var gk, lT, lU, lV, gl, lW, lX, lY, gm, lZ, gn, l3, gp, ct, gq, l4 int32
	var gr, l5, gs, l6, l7, gt, gu, l8, gv, l9, gw, ma, mb, mc, md, me int32
	var gx, aD, mf, mg, gy, gz, mh, mi, mj, gA, mk, aE, U, ml, gB, gC int32
	var gD, mm, mn, gE, mo, gF, mp, gG, mq, gH, mr, gI, ms, gJ, mt, gK int32
	var mu, mv, gL, mw, mx, gM, my, mz, gN, mA, l, gO, mB, gP, mC, gQ int32
	var mD, gR, mE, gS, mF, gT, mG, gU, mH, gV, mI, gW, mJ, gX, mK, mL int32
	var gY, mM, mN, cu, mO, V, mP, mQ, gZ, mR, g0, mS, g1, mT, g2, mU int32
	var P, mV, mW, mX, cv, mY, u, mZ, cw, g3, g4, m0, g5, g6, m1, cx int32
	var g7, m2, m3, g8, g9, m4, ha, m5, hb, hc, hd, m6, he, m7, hf, W int32
	var m8, m9, na, nb, Q, cy, hg, ae, cz, hh, cA, cB, cC, aF, hi, cD int32
	var cE, hj, nc, hk, nd, i, ne, v, cF, nf, cG, ng, cH, hl, cI, cJ int32
	var hm, nh, hn, ho, hp, hq, hr, hs, ht, w, x, hu, ni, hv, nj, hw int32
	var nk, hx, nl, aG, nm, nn, no, np, hy, hz, hA, nq, nr, ns, hB, nt int32
	var hC, nu, hD, nv, nw, aH, X, nx, hE, hF, hG, ny, nz, hH, nA, hI int32
	var nB, hJ, nC, hK, nD, nE, nF, nG, L, nH, hL, nI, hM, nJ, hN, nK int32
	var hO, nL, hP, nM, hQ, nN, hR, nO, nP, nQ, hS, nR, q, hT, nS, hU int32
	var nT, hV, nU, hW, nV, hX, nW, hY, nX, hZ, nY, h0, nZ, h1, n0, h2 int32
	var n1, n2, n3, n4, cK, n5, h3, n6, h4, n7, n8, n9, oa, d, ob, oc int32
	var h5, h6, h7, aI, od, aJ, h8, e, oe, h9, of, af, og, ia, ib, ic int32
	var id, oh, cL, cM, cN, oi, oj, ok, ol, N, J, Y, cO, om, on, ag int32
	var ie, cP, cQ, ig, ih, oo, op, aK, oq, or, ii, os, ot, ou, ov, ow int32
	var ox, oy, ij, j, oz, g, oA, oB, cR, ik, il, im, oC, cS, oD, in int32
	var oE, oF, io, oG, cT, oH, oI, oJ, oK, oL, aL, Z, oM, ip, iq, ir int32
	var oN, oO, is, oP, it, oQ, iu, oR, iv, oS, iw, oT, oU, oV, oW, oX int32
	var oY, oZ, o0, ix, cU, iy, ah, iz, iA, o1, o2, aM, iB, o3, o4 int32
	var o5, iC, aa, ai, cV, aN, iD, iE, ab, iF, iG, o6, o7, iH, o8, o9 int64
	var cW, iI, iJ, iK, cX, cY, iL, iM, pa, iN, iO, iP, pb, pc, cZ int64
	var iQ, iR float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jc, jd, jf, jg, jj, jl, jn, jr, ju, jv, jw, jx, jy, jz, jA, jB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jC, jE, j2, ka, ko, kp, kq, kx, kG, kS, ld, lj, lm, lo, lq, ls
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lu, lw, ly, lA, lC, lE, lG, lI, lK, lM, lO, lS, lU, lW, lY, l3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l5, l7, l9, mc, me, mf, mm, mt, mu, mw, my, mB, mC, mD, mE, mF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mG, mH, mI, mJ, mK, mM, mR, mS, mT, mU, mW, m0, m1, m3, m5, m7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m9, nc, nd, ny, nE, nI, nJ, nK, nL, nM, nN, nP, nS, nT, nU, nV
	_, _, _, _, _, _, _, _, _, _, _ = nW, nX, nY, nZ, n0, n2, n6, n8, od, oN, oU
	iS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < iS {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if iU == 3 {
		goto aj
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if iW == 9 {
		goto ak
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iY == -3 {
		goto al
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if i0 == 1 {
		goto am
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	c0 = 1
	if uint32(i2-c0) <= uint32(c0) {
		goto an
	}
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if 0 < c1 {
		K = c1
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if 0 < c2 {
		K = c2
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if c3 <= 0 {
		goto ap
	}
	K = c3
f:
	i4 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
ai:
	iT = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(iT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
ap:
	i5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if i5 == 0 {
		goto aq
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[41]))
	if c4 <= 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c4
z:
	i7 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i7)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	i8 = m.G0
	c = i8 - 224
	m.G0 = c
	i9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i9 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch ja {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
at:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aj
	aP = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aP
	m.StepsLeft = b - 1
	f = Fn9504(m, c+96, l1+16)
	a = m.M
	b = m.StepsLeft
	jG = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+170)) = uint8(jG)
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aP
	dp = l1 + 28
	ak = c + 160
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+16))
	m.StepsLeft = b - 1
	jJ = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, dp, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP
	y = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if y != 0 {
		goto au
	}
av:
	if jJ == 0 {
		goto aw
	}
ax:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(f)+10)))
	if dY == -1 {
		goto ay
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(dY<<2)+uint32(_consts[42])))
	bk = j1
az:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if base.B2i32(bl == 0)|base.B2i32(bl != dZ) != 0 {
		bp = bl
		bq = dZ
		goto A
	}
	bm = 8397679
	bn = bk + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if an == 0 {
		bp = an
		bq = bo
		goto A
	}
	d0 = 1
	if an == bo {
		bm = bm + d0
		bn = bn + d0
		goto aA
	}
	bp = an
	bq = bo
A:
	if bp-bq == 0 {
		goto aB
	}
	ke = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+170)) = uint8(ke)
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bD
	em = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = em
	ar = c + 160
	kf = *(*int32)(unsafe.Add(a, uint32(f)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+16))
	m.StepsLeft = b - 1
	kh = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar))) = em
	E = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if E != 0 {
		goto aC
	}
aD:
	if kh != 0 {
		goto B
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f)+10)))
	if ad == -1 {
		goto aE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if eu == 0 {
		goto aF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eu)+52))
	if eC != 0 {
		goto aG
	}
	at = 8637602
aH:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(bQ == 0)|base.B2i32(bQ != eD) != 0 {
		bU = bQ
		bV = eD
		goto C
	}
	bR = 8414178
	bS = at + 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if au == 0 {
		bU = au
		bV = bT
		goto C
	}
	eE = 1
	if au == bT {
		bR = bR + eE
		bS = bS + eE
		goto aI
	}
	bU = au
	bV = bT
C:
	if bU-bV != 0 {
		av = at
		goto o
	}
aJ:
	eF = 25890116
	m.StepsLeft = b - 1
	ko = Fn8749(m, l0, eF, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eF
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879776
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F != 0 {
		goto aK
	}
aL:
	kF = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(kF)
	m.StepsLeft = b - 1
	kG = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
D:
	kQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < kQ {
		goto a
	}
	kR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+152)))
	if 0 < kR {
		goto aM
	}
aN:
	ll = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch ll - 1 {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4, 5, 6:
		goto aS
	case 7:
		goto aT
	default:
	}
aU:
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if gN != 4 {
		goto aV
	}
aW:
	cu = 0
	mO = m.G0
	V = mO - 16
	m.G0 = V
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+76)))
	if mP == 65533 {
		P = cu
		goto g
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch mQ {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		P = cu
		goto g
	case 3:
		goto aZ
	case 4:
		goto a0
	case 5:
		goto a1
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = iV
	goto f
ak:
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = iX
	goto f
al:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	K = iZ
	goto f
am:
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	K = i1
	goto f
an:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if i3 == 0 {
		K = 7
		goto f
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
	m.StepsLeft = b - 1
	Fn9853(m, l2)
	a = m.M
	b = m.StepsLeft
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[41])) = i6
	goto z
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return
l:
	jD = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(jD)
	do = 0
	m.StepsLeft = b - 1
	jE = Fn8749(m, l0, c+160, do, 1)
	a = m.M
	b = m.StepsLeft
	jF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if do < jF {
		goto a
	}
	goto at
ar:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if je == 3 {
		goto a2
	}
	c8 = 25890074
	m.StepsLeft = b - 1
	jg = Fn8749(m, l0, c8, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c8
a3:
	jh = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	if 2 <= jh {
		goto a4
	}
a5:
	jp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if jp == 0 {
		goto l
	}
	jq = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(jq)
	m.StepsLeft = b - 1
	jr = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	js = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jt = m.G0
	n = jt - 48
	m.G0 = n
	switch js {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	case 7:
		goto bd
	case 8:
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
as:
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch jb {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto a
bf:
	c6 = 25890022
	m.StepsLeft = b - 1
	jd = Fn8749(m, l0, c6, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c6
	goto l
bg:
	c5 = 25889996
	m.StepsLeft = b - 1
	jc = Fn8749(m, l0, c5, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c5
	goto l
a2:
	c7 = 25890050
	m.StepsLeft = b - 1
	jf = Fn8749(m, l0, c7, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c7
	goto a3
a4:
	ji = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(ji)
	c9 = c + 160
	aO = 0
	da = 1
	m.StepsLeft = b - 1
	jj = Fn8749(m, l0, c9, aO, da)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	jk = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(jk)
	m.StepsLeft = b - 1
	jl = Fn8749(m, l0, c9, aO, da)
	a = m.M
	b = m.StepsLeft
	if aO < db {
		goto bh
	}
bi:
	jo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jo {
		goto a
	}
	goto a5
bh:
	dc = db
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = 101
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(jm)
	dd = 1
	m.StepsLeft = b - 1
	jn = Fn8749(m, l0, c+160, 0, dd)
	a = m.M
	b = m.StepsLeft
	de = dc - dd
	if de != 0 {
		dc = de
		goto bj
	}
	goto bi
d:
	m.G0 = n + 48
	goto l
a6:
	dn = 25889588
	m.StepsLeft = b - 1
	jC = Fn8749(m, l0, dn, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dn
	goto d
be:
	dm = 25889850
	m.StepsLeft = b - 1
	jB = Fn8749(m, l0, dm, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = dm
	goto d
bd:
	dl = 25889822
	m.StepsLeft = b - 1
	jA = Fn8749(m, l0, dl, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = dl
	goto d
bc:
	dk = 25889766
	m.StepsLeft = b - 1
	jz = Fn8749(m, l0, dk, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = dk
	goto d
bb:
	dj = 25889732
	m.StepsLeft = b - 1
	jy = Fn8749(m, l0, dj, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = dj
	goto d
ba:
	di = 25889686
	m.StepsLeft = b - 1
	jx = Fn8749(m, l0, di, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = di
	goto d
a9:
	dh = 25889654
	m.StepsLeft = b - 1
	jw = Fn8749(m, l0, dh, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = dh
	goto d
a8:
	dg = 25889632
	m.StepsLeft = b - 1
	jv = Fn8749(m, l0, dg, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dg
	goto d
a7:
	df = 25889608
	m.StepsLeft = b - 1
	ju = Fn8749(m, l0, df, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = df
	goto d
au:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+52))
	dq = 0
	if base.B2i32(aQ == dq)|base.B2i32(aQ == 25542640) == dq {
		goto bk
	}
bl:
	dr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 < dr {
		goto bm
	}
bn:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if jM == 0 {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dw == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
E:
	if y != 25542640 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 0
	goto av
bk:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	aR = 0
	ds = dr
	dt = aj
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(jK+aR)))
	du = 0
	if base.B2i32(aS == du)|base.B2i32(aS == 25542640) == du {
		goto br
	}
	aT = ds
bs:
	dv = dt + 1
	if dv < aT {
		aR = aR + 4
		ds = aT
		dt = dv
		goto bq
	}
	goto bn
br:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	jL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aT = jL
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto bp
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879776
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I != 0 {
		goto bt
	}
bu:
	goto D
aw:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(l1)+26)))
	if dx == -1 {
		goto bv
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dx<<2)+uint32(_consts[42])))
	aU = jN
bw:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(aV == 0)|base.B2i32(aV != dy) != 0 {
		aZ = aV
		a0 = dy
		goto F
	}
	aW = 8397679
	aX = aU + 1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if al == 0 {
		aZ = al
		a0 = aY
		goto F
	}
	dz = 1
	if al == aY {
		aW = aW + dz
		aX = aX + dz
		goto bx
	}
	aZ = al
	a0 = aY
F:
	if aZ-a0 != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto B
bA:
	ac = c + 84
	m.StepsLeft = b - 1
	Fn9580(m, ac, dp, l2)
	a = m.M
	b = m.StepsLeft
	z = c + 160
	m.StepsLeft = b - 1
	Fn9581(m, z, f, ac, l2)
	a = m.M
	b = m.StepsLeft
	if f != z {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(z))) = 25879776
	B = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if B != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 25879776
	C = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if C != 0 {
		goto bF
	}
bG:
	goto ax
bv:
	aU = 8637602
	goto bw
by:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(l1)+38)))
	if dA == -1 {
		goto bH
	}
	jO = *(*int32)(unsafe.Add(a, uint32(dA<<2)+uint32(_consts[42])))
	a1 = jO
bI:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != dB) != 0 {
		a6 = a2
		a7 = dB
		goto G
	}
	a3 = 8397679
	a4 = a1 + 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if am == 0 {
		a6 = am
		a7 = a5
		goto G
	}
	dC = 1
	if am == a5 {
		a3 = a3 + dC
		a4 = a4 + dC
		goto bJ
	}
	a6 = am
	a7 = a5
G:
	if a6-a7 != 0 {
		goto bA
	}
	goto bz
bH:
	a1 = 8637602
	goto bI
bB:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 0 {
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	dD = 0
	if base.B2i32(a8 == dD)|base.B2i32(a8 == 25542640) == dD {
		goto bK
	}
bL:
	dE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 0 < dE {
		goto bM
	}
bN:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if jR == 0 {
		goto I
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dJ == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
I:
	if A == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
H:
	jS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jS
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+10)))
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(jT)
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(jU)
	goto bC
bK:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	a9 = 0
	dF = dE
	dG = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(jP+a9)))
	dH = 0
	if base.B2i32(ba == dH)|base.B2i32(ba == 25542640) == dH {
		goto bP
	}
	bb = dF
bQ:
	dI = dG + 1
	if dI < bb {
		a9 = a9 + 4
		dF = bb
		dG = dI
		goto bO
	}
	goto bN
bP:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bb = jQ
	goto bQ
bD:
	bc = *(*int32)(unsafe.Add(a, uint32(B)+52))
	dK = 0
	if base.B2i32(bc == dK)|base.B2i32(bc == 25542640) == dK {
		goto bR
	}
bS:
	dL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 0 < dL {
		goto bT
	}
bU:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if jX == 0 {
		goto J
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dQ == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
J:
	if B != 25542640 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	goto bE
bR:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	bd = 0
	dM = dL
	dN = 0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	be = *(*int32)(unsafe.Add(a, uint32(jV+bd)))
	dO = 0
	if base.B2i32(be == dO)|base.B2i32(be == 25542640) == dO {
		goto bY
	}
	bf = dM
bZ:
	dP = dN + 1
	if dP < bf {
		bd = bd + 4
		dM = bf
		dN = dP
		goto bX
	}
	goto bU
bY:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	jW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bf = jW
	goto bZ
bV:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto bW
bF:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+52))
	dR = 0
	if base.B2i32(bg == dR)|base.B2i32(bg == 25542640) == dR {
		goto b0
	}
b1:
	dS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if 0 < dS {
		goto b2
	}
b3:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if j0 == 0 {
		goto K
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dX == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
K:
	if C != 25542640 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	goto bG
b0:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	bh = 0
	dT = dS
	dU = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(jY+bh)))
	dV = 0
	if base.B2i32(bi == dV)|base.B2i32(bi == 25542640) == dV {
		goto b7
	}
	bj = dT
b8:
	dW = dU + 1
	if dW < bj {
		bh = bh + 4
		dT = bj
		dU = dW
		goto b6
	}
	goto b3
b7:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	jZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bj = jZ
	goto b8
b4:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto b5
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25879776
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G != 0 {
		goto b9
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25879776
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H != 0 {
		goto cb
	}
cc:
	goto D
ay:
	bk = 8637602
	goto az
aB:
	d1 = 25890096
	d2 = 0
	d3 = -1
	m.StepsLeft = b - 1
	j2 = Fn8749(m, l0, d1, d2, d3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25879776
	m.StepsLeft = b - 1
	k = Fn9504(m, c+160, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 25882852
	ao = int32(*(*int8)(unsafe.Add(a, uint32(k)+10)))
	if ao == d3 {
		goto cd
	}
	br = k + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[42])))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if base.B2i32(bs == 0)|base.B2i32(bs != d5) != 0 {
		bw = bs
		bx = d5
		goto M
	}
	bt = 8397679
	bu = d4 + 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if ap == 0 {
		bw = ap
		bx = bv
		goto M
	}
	d6 = 1
	if ap == bv {
		bt = bt + d6
		bu = bu + d6
		goto ce
	}
	bw = ap
	bx = bv
M:
	if bw-bx == 0 {
		goto cf
	}
	d7 = br
cg:
	j3 = 0
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(j3)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto L
cf:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if d8 != 0 {
		goto ch
	}
	eb = -1
	if ao < 0 {
		by = eb
		goto N
	}
	ec = int32(*(*int16)(unsafe.Add(a, uint32(k)+8)))
	if ec < 0 {
		by = eb
		goto N
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[45])))
	by = j4 + ec
N:
	j5 = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[46])))
	aq = j5
ci:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(j6)
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(j7)
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	ed = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(ed)
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ed < j9 {
		goto L
	}
	ee = 0
	m.StepsLeft = b - 1
	ka = Fn8749(m, l0, br, ee, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(k))) = 25879776
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if D != 0 {
		goto cj
	}
ck:
	goto h
cd:
	d7 = k + 12
	goto cg
ch:
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+52))
	if d9 != 0 {
		goto cl
	}
	ea = 8637602
cm:
	aq = ea
	goto ci
cl:
	ea = d9
	goto cm
cj:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+52))
	ef = 0
	if base.B2i32(bz == ef)|base.B2i32(bz == 25542640) == ef {
		goto cn
	}
co:
	eg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 0 < eg {
		goto cp
	}
cq:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if kd == 0 {
		goto O
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if el == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
O:
	if D != 25542640 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto ck
cn:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	bA = 0
	eh = eg
	ei = ee
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(kb+bA)))
	ej = 0
	if base.B2i32(bB == ej)|base.B2i32(bB == 25542640) == ej {
		goto cu
	}
	bC = eh
cv:
	ek = ei + 1
	if ek < bC {
		bA = bA + 4
		eh = bC
		ei = ek
		goto ct
	}
	goto cq
cu:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bC = kc
	goto cv
cr:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto cs
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(E)+52))
	en = 0
	if base.B2i32(bE == en)|base.B2i32(bE == 25542640) == en {
		goto cw
	}
cx:
	eo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 0 < eo {
		goto cy
	}
cz:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if kk == 0 {
		goto P
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if et == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
P:
	if E != 25542640 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	goto aD
cw:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto cx
cy:
	bF = 0
	ep = eo
	eq = bD
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ki+bF)))
	er = 0
	if base.B2i32(bG == er)|base.B2i32(bG == 25542640) == er {
		goto cD
	}
	bH = ep
cE:
	es = eq + 1
	if es < bH {
		bF = bF + 4
		ep = bH
		eq = es
		goto cC
	}
	goto cz
cD:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bH = kj
	goto cE
cA:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto cB
o:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(bW == 0)|base.B2i32(bW != eG) != 0 {
		b0 = bW
		b1 = eG
		goto Q
	}
	bX = 8513047
	bY = av + 1
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if aw == 0 {
		b0 = aw
		b1 = bZ
		goto Q
	}
	eH = 1
	if aw == bZ {
		bX = bX + eH
		bY = bY + eH
		goto cF
	}
	b0 = aw
	b1 = bZ
Q:
	if b0-b1 == 0 {
		goto cG
	}
	b2 = -1
	eJ = 25890150
	m.StepsLeft = b - 1
	kq = Fn8749(m, l0, eJ, 0, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if eK != 0 {
		goto cH
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(f)+10)))
	if eN < 0 {
		b3 = b2
		goto R
	}
	eO = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	if eO < 0 {
		b3 = b2
		goto R
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eN<<2)+uint32(_consts[45])))
	b3 = kr + eO
R:
	ks = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[46])))
	b4 = ks
cI:
	kt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(kt)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b4
	m.StepsLeft = b - 1
	ku = Fn1018(m, b4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ku
	o5 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o5
	m.StepsLeft = b - 1
	R = Fn8758(m, c+160, c+48)
	a = m.M
	b = m.StepsLeft
	kv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if ax < 0 {
		goto cJ
	}
	S = ax >> 5
cK:
	if S != 0 {
		goto cL
	}
	eS = ax
cM:
	*(*int32)(unsafe.Add(a, uint32(R))) = 25837860
	if eS&4 == 0 {
		goto h
	}
	kz = *(*int32)(unsafe.Add(a, uint32(R)+16))
	eT = kz - 4
	kA = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = kA - 1
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	if eU != 0 {
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(R)+16))
	eV = kB - 4
	if eV == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto h
aE:
	av = 8637602
	goto o
aF:
	ev = -1
	if ad < 0 {
		bI = ev
		goto S
	}
	ew = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	if ew < 0 {
		bI = ev
		goto S
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[45])))
	bI = kl + ew
S:
	ex = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[46])))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if base.B2i32(bJ == 0)|base.B2i32(bJ != ey) != 0 {
		bN = bJ
		bO = ey
		goto T
	}
	bK = 8414178
	bL = ex + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if as == 0 {
		bN = as
		bO = bM
		goto T
	}
	ez = 1
	if as == bM {
		bK = bK + ez
		bL = bL + ez
		goto cN
	}
	bN = as
	bO = bM
T:
	if bN-bO == 0 {
		goto aJ
	}
	eA = -1
	if ad < 0 {
		bP = eA
		goto U
	}
	eB = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	if eB < 0 {
		bP = eA
		goto U
	}
	km = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[45])))
	bP = km + eB
U:
	kn = *(*int32)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[46])))
	av = kn
	goto o
aG:
	at = eC
	goto aH
cG:
	eI = 25890132
	m.StepsLeft = b - 1
	kp = Fn8749(m, l0, eI, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eI
	goto h
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+52))
	if eL != 0 {
		goto cO
	}
	eM = 8637602
cP:
	b4 = eM
	goto cI
cO:
	eM = eL
	goto cP
cJ:
	S = kv
	goto cK
cL:
	kw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ax&2 != 0 {
		goto cQ
	}
	eP = kw
cR:
	eQ = 0
	if eQ < S {
		goto cS
	}
	eR = eQ
cT:
	m.StepsLeft = b - 1
	kx = Fn8749(m, l0, eP, S>>31&S, eR)
	a = m.M
	b = m.StepsLeft
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(c)+164)))
	eS = ky
	goto cM
cQ:
	eP = R + 6
	goto cR
cS:
	eR = S
	goto cT
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	eW = 0
	if base.B2i32(b5 == eW)|base.B2i32(b5 == 25542640) == eW {
		goto cU
	}
cV:
	eX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if 0 < eX {
		goto cW
	}
cX:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if kE == 0 {
		goto V
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if e2 == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
V:
	if F != 25542640 {
		goto cY
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto aL
cU:
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto cV
cW:
	b6 = 0
	eY = eX
	eZ = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(kC+b6)))
	e0 = 0
	if base.B2i32(b7 == e0)|base.B2i32(b7 == 25542640) == e0 {
		goto c1
	}
	b8 = eY
c2:
	e1 = eZ + 1
	if e1 < b8 {
		b6 = b6 + 4
		eY = b8
		eZ = e1
		goto c0
	}
	goto cX
c1:
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	kD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b8 = kD
	goto c2
cY:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto cZ
b9:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	e3 = 0
	if base.B2i32(b9 == e3)|base.B2i32(b9 == 25542640) == e3 {
		goto c3
	}
c4:
	e4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < e4 {
		goto c5
	}
c6:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if kJ == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if e9 == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
W:
	if G != 25542640 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto ca
c3:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto c4
c5:
	ca = 0
	e5 = e4
	e6 = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(kH+ca)))
	e7 = 0
	if base.B2i32(cb == e7)|base.B2i32(cb == 25542640) == e7 {
		goto da
	}
	cc = e5
db:
	e8 = e6 + 1
	if e8 < cc {
		ca = ca + 4
		e5 = cc
		e6 = e8
		goto c9
	}
	goto c6
da:
	m.StepsLeft = b - 1
	Fn1062(m, cb)
	a = m.M
	b = m.StepsLeft
	kI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cc = kI
	goto db
c7:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto c8
cb:
	cd = *(*int32)(unsafe.Add(a, uint32(H)+52))
	fa = 0
	if base.B2i32(cd == fa)|base.B2i32(cd == 25542640) == fa {
		goto dc
	}
dd:
	fb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if 0 < fb {
		goto de
	}
df:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if kM == 0 {
		goto X
	}
	fg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if fg == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, fg)
	a = m.M
	b = m.StepsLeft
X:
	if H != 25542640 {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto cc
dc:
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	ce = 0
	fc = fb
	fd = 0
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(kK+ce)))
	fe = 0
	if base.B2i32(cf == fe)|base.B2i32(cf == 25542640) == fe {
		goto dj
	}
	cg = fc
dk:
	ff = fd + 1
	if ff < cg {
		ce = ce + 4
		fc = cg
		fd = ff
		goto di
	}
	goto df
dj:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	kL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cg = kL
	goto dk
dg:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto dh
bt:
	ch = *(*int32)(unsafe.Add(a, uint32(I)+52))
	fh = 0
	if base.B2i32(ch == fh)|base.B2i32(ch == 25542640) == fh {
		goto dl
	}
dm:
	fi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if 0 < fi {
		goto dn
	}
do:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if kP == 0 {
		goto Y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if fn == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, fn)
	a = m.M
	b = m.StepsLeft
Y:
	if I != 25542640 {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto bu
dl:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	ci = 0
	fj = fi
	fk = 0
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(kN+ci)))
	fl = 0
	if base.B2i32(cj == fl)|base.B2i32(cj == 25542640) == fl {
		goto ds
	}
	ck = fj
dt:
	fm = fk + 1
	if fm < ck {
		ci = ci + 4
		fj = ck
		fk = fm
		goto dr
	}
	goto do
ds:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	kO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ck = kO
	goto dt
dp:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto dq
aM:
	fo = 25890162
	m.StepsLeft = b - 1
	kS = Fn8749(m, l0, fo, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fo
	h = c + 160
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	kT = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(kT)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	if ay != 0 {
		goto du
	}
p:
	lb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if aA < 0 {
		goto dv
	}
	T = aA >> 5
dw:
	if T != 0 {
		goto dx
	}
	fL = aA
dy:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	if fL&4 == 0 {
		goto q
	}
	lf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fM = lf - 4
	lg = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = lg - 1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	if fN != 0 {
		goto q
	}
	lh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fO = lh - 4
	if fO == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, fO)
	a = m.M
	b = m.StepsLeft
q:
	li = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(li)
	fP = 0
	m.StepsLeft = b - 1
	lj = Fn8749(m, l0, c+160, fP, 1)
	a = m.M
	b = m.StepsLeft
	lk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fP < lk {
		goto a
	}
	goto aN
du:
	m.StepsLeft = b - 1
	r = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	cl = 0
	m.StepsLeft = b - 1
	kU = Fn8754(m, h, r, r, cl, cl, cl)
	a = m.M
	b = m.StepsLeft
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if kU != 0 {
		goto dz
	}
	if cm&4 == 0 {
		goto r
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fF = k7 - 4
	k8 = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = k8 - 1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	if fG != 0 {
		goto r
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fH = k9 - 4
	if fH == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, fH)
	a = m.M
	b = m.StepsLeft
r:
	la = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(la)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto p
dz:
	if 0 < r {
		goto dA
	}
	fE = cm
dB:
	k5 = fE&31 | r<<5
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(k5)
	goto p
dC:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	k6 = fD | 65504
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(k6)
	goto p
dA:
	kV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cm&2 != 0 {
		goto dD
	}
	cn = kV
dE:
	fp = r & 7
	if fp == 0 {
		goto dF
	}
	co = ay
	cp = cn
	fq = fp
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(kW)
	fr = cp + 2
	fs = 1
	ft = co + fs
	fu = fq - fs
	if fu != 0 {
		co = ft
		cp = fr
		fq = fu
		goto dG
	}
	fv = ft
	fw = fr
	fx = r & -8
dH:
	if 8 <= uint32(r) {
		goto dI
	}
dJ:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if 1023 < uint32(r) {
		goto dC
	}
	fE = fD
	goto dB
dD:
	cn = c + 166
	goto dE
dF:
	fv = ay
	fw = cn
	fx = r
	goto dH
dI:
	s = fv
	t = fw
	fy = fx + 8
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(kX)
	fz = 2
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*uint16)(unsafe.Add(a, uint32(t+fz))) = uint16(kY)
	fA = 4
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+fz))))
	*(*uint16)(unsafe.Add(a, uint32(t+fA))) = uint16(kZ)
	fB = 6
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*uint16)(unsafe.Add(a, uint32(t+fB))) = uint16(k0)
	az = 8
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fA))))
	*(*uint16)(unsafe.Add(a, uint32(t+az))) = uint16(k1)
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(t+10))) = uint16(k2)
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fB))))
	*(*uint16)(unsafe.Add(a, uint32(t+12))) = uint16(k3)
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(t+14))) = uint16(k4)
	fC = fy - az
	if az < fC {
		s = s + az
		t = t + 16
		fy = fC
		goto dK
	}
	goto dJ
dv:
	T = lb
	goto dw
dx:
	lc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aA&2 != 0 {
		goto dL
	}
	fI = lc
dM:
	fJ = 0
	if fJ < T {
		goto dN
	}
	fK = fJ
dO:
	m.StepsLeft = b - 1
	ld = Fn8749(m, l0, fI, T>>31&T, fK)
	a = m.M
	b = m.StepsLeft
	le = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	fL = le
	goto dy
dL:
	fI = c + 166
	goto dM
dN:
	fK = T
	goto dO
b:
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if mv == 1 {
		goto dP
	}
dQ:
	mx = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(mx)
	gM = 0
	m.StepsLeft = b - 1
	my = Fn8749(m, l0, c+160, gM, 1)
	a = m.M
	b = m.StepsLeft
	mz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gM < mz {
		goto a
	}
	goto aU
aT:
	ms = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ms == 0 {
		goto dR
	}
	gK = 25890314
	m.StepsLeft = b - 1
	mu = Fn8749(m, l0, gK, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gK
	goto b
aS:
	gx = 25890216
	aD = 0
	m.StepsLeft = b - 1
	mf = Fn8749(m, l0, gx, aD, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gx
	mg = int32(*(*int16)(unsafe.Add(a, uint32(l1)+58)))
	gy = int32(*(*int16)(unsafe.Add(a, uint32(l1)+56)))
	iC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aa
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = aa
	*(*uint16)(unsafe.Add(a, uint32(c)+216)) = uint16(aD)
	if iC == aa {
		goto Z
	}
	gz = c + 160
	m.StepsLeft = b - 1
	Fn9518(m, gz, iC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, gz)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if mh == 0 {
		goto Z
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = mi + gy
	mj = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = mj + gy
Z:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = gA - mg
	m.StepsLeft = b - 1
	Fn9538(m, c+96, c+160)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(c)+100)))
	if aE < gA {
		goto dS
	}
	U = aE >> 5
dT:
	if U != 0 {
		goto dU
	}
	gE = aE
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	if gE&4 == 0 {
		goto s
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	gF = mo - 4
	mp = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = mp - 1
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	if gG != 0 {
		goto s
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	gH = mq - 4
	if gH == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, gH)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25882208
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+216)))
	if mr != 1 {
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if gI == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, gI)
	a = m.M
	b = m.StepsLeft
	goto b
aR:
	aC = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	lD = m.G0
	p = lD - 16
	m.G0 = p
	if aC|cs == 0 {
		goto dW
	}
	lF = 46
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(lF)
	f9 = 0
	m.StepsLeft = b - 1
	lG = Fn8749(m, l0, p+12, f9, 1)
	a = m.M
	b = m.StepsLeft
	if f9 < aC {
		goto dX
	}
dY:
	if cs == -1 {
		goto dZ
	}
	gd = cs - aC
	if gd <= 0 {
		goto t
	}
	ge = gd
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = 35
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(lL)
	gf = 1
	m.StepsLeft = b - 1
	lM = Fn8749(m, l0, p+12, 0, gf)
	a = m.M
	b = m.StepsLeft
	gg = ge - gf
	if gg != 0 {
		ge = gg
		goto d0
	}
t:
	m.G0 = p + 16
	lN = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lN)
	gh = 1
	m.StepsLeft = b - 1
	lO = Fn8749(m, l0, c+160, 0, gh)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if lP == gh {
		goto d1
	}
	ct = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < ct {
		goto d2
	}
d3:
	if O == -1 {
		goto d4
	}
	gt = O - ct
	if gt <= 0 {
		goto aa
	}
	gu = gt
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(l8)
	gv = 1
	m.StepsLeft = b - 1
	l9 = Fn8749(m, l0, c+160, 0, gv)
	a = m.M
	b = m.StepsLeft
	gw = gu - gv
	if gw != 0 {
		gu = gw
		goto d5
	}
aa:
	ma = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ma == 0 {
		goto d6
	}
	md = 115
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(md)
	m.StepsLeft = b - 1
	me = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
aQ:
	f0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < cr {
		goto d7
	}
d8:
	if f0 == -1 {
		goto d9
	}
	f4 = f0 - cr
	if f4 <= 0 {
		goto b
	}
	f5 = f4
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lB = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lB)
	f6 = 1
	m.StepsLeft = b - 1
	lC = Fn8749(m, l0, c+160, 0, f6)
	a = m.M
	b = m.StepsLeft
	f7 = f5 - f6
	if f7 != 0 {
		f5 = f7
		goto ea
	}
	goto b
aP:
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	ln = m.G0
	o = ln - 16
	m.G0 = o
	if aB|cq == 0 {
		goto eb
	}
	lp = 46
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(lp)
	fS = 0
	m.StepsLeft = b - 1
	lq = Fn8749(m, l0, o+12, fS, 1)
	a = m.M
	b = m.StepsLeft
	if fS < aB {
		goto ec
	}
ed:
	if cq == -1 {
		goto ee
	}
	fW = cq - aB
	if fW <= 0 {
		goto u
	}
	fX = fW
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = 35
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(lv)
	fY = 1
	m.StepsLeft = b - 1
	lw = Fn8749(m, l0, o+12, 0, fY)
	a = m.M
	b = m.StepsLeft
	fZ = fX - fY
	if fZ != 0 {
		fX = fZ
		goto ef
	}
u:
	m.G0 = o + 16
	goto b
aO:
	fQ = 25890176
	m.StepsLeft = b - 1
	lm = Fn8749(m, l0, fQ, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fQ
	goto b
eb:
	fR = 25889956
	m.StepsLeft = b - 1
	lo = Fn8749(m, l0, fR, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fR
	goto u
ec:
	fT = aB
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = 48
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(lr)
	fU = 1
	m.StepsLeft = b - 1
	ls = Fn8749(m, l0, o+12, 0, fU)
	a = m.M
	b = m.StepsLeft
	fV = fT - fU
	if fV != 0 {
		fT = fV
		goto eg
	}
	goto ed
ee:
	lt = 42
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(lt)
	m.StepsLeft = b - 1
	lu = Fn8749(m, l0, o+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto u
d7:
	f1 = cr
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lx)
	f2 = 1
	m.StepsLeft = b - 1
	ly = Fn8749(m, l0, c+160, 0, f2)
	a = m.M
	b = m.StepsLeft
	f3 = f1 - f2
	if f3 != 0 {
		f1 = f3
		goto eh
	}
	goto d8
d9:
	lz = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lz)
	m.StepsLeft = b - 1
	lA = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
dW:
	f8 = 25889956
	m.StepsLeft = b - 1
	lE = Fn8749(m, l0, f8, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f8
	goto t
dX:
	ga = aC
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = 48
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(lH)
	gb = 1
	m.StepsLeft = b - 1
	lI = Fn8749(m, l0, p+12, 0, gb)
	a = m.M
	b = m.StepsLeft
	gc = ga - gb
	if gc != 0 {
		ga = gc
		goto ei
	}
	goto dY
dZ:
	lJ = 42
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(lJ)
	m.StepsLeft = b - 1
	lK = Fn8749(m, l0, p+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto t
d1:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if lQ == 0 {
		goto ej
	}
	lV = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lV)
	gl = c + 160
	m.StepsLeft = b - 1
	lW = Fn8749(m, l0, gl, 0, 1)
	a = m.M
	b = m.StepsLeft
	if O == -1 {
		goto ek
	}
	if O < 2 {
		goto b
	}
	gm = (O-2)&65535 + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lZ)
	gn = 1
	m.StepsLeft = b - 1
	l3 = Fn8749(m, l0, c+160, 0, gn)
	a = m.M
	b = m.StepsLeft
	gp = gm - gn
	if gp != 0 {
		gm = gp
		goto el
	}
	goto b
ej:
	if 0 < O {
		goto em
	}
en:
	lT = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lT)
	m.StepsLeft = b - 1
	lU = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
em:
	gi = O
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lR)
	gj = 1
	m.StepsLeft = b - 1
	lS = Fn8749(m, l0, c+160, 0, gj)
	a = m.M
	b = m.StepsLeft
	gk = gi - gj
	if gk != 0 {
		gi = gk
		goto eo
	}
	goto en
ek:
	lX = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(lX)
	m.StepsLeft = b - 1
	lY = Fn8749(m, l0, gl, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
d2:
	gq = ct
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(l4)
	gr = 1
	m.StepsLeft = b - 1
	l5 = Fn8749(m, l0, c+160, 0, gr)
	a = m.M
	b = m.StepsLeft
	gs = gq - gr
	if gs != 0 {
		gq = gs
		goto ep
	}
	goto d3
d4:
	l6 = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(l6)
	m.StepsLeft = b - 1
	l7 = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto aa
d6:
	mb = 114
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(mb)
	m.StepsLeft = b - 1
	mc = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
dS:
	U = mk
	goto dT
dU:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aE&2 != 0 {
		goto eq
	}
	gB = ml
er:
	gC = 0
	if gC < U {
		goto es
	}
	gD = gC
et:
	m.StepsLeft = b - 1
	mm = Fn8749(m, l0, gB, U>>31&U, gD)
	a = m.M
	b = m.StepsLeft
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	gE = mn
	goto dV
eq:
	gB = c + 102
	goto er
es:
	gD = U
	goto et
dR:
	gJ = 25890258
	m.StepsLeft = b - 1
	mt = Fn8749(m, l0, gJ, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gJ
	goto b
dP:
	gL = 25890362
	m.StepsLeft = b - 1
	mw = Fn8749(m, l0, gL, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gL
	goto dQ
aV:
	mA = m.G0
	l = mA - 48
	m.G0 = l
	switch gN {
	case 0:
		goto eu
	case 1:
		goto ev
	case 2:
		goto ew
	case 3:
		goto ex
	default:
	case 5:
		goto ey
	case 6:
		goto ez
	case 7:
		goto eA
	case 8:
		goto eB
	case 9:
		goto eC
	case 10:
		goto eD
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = l + 48
	mL = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(mL)
	gY = 0
	m.StepsLeft = b - 1
	mM = Fn8749(m, l0, c+160, gY, 1)
	a = m.M
	b = m.StepsLeft
	mN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gY < mN {
		goto a
	}
	goto aW
eu:
	gX = 25888698
	m.StepsLeft = b - 1
	mK = Fn8749(m, l0, gX, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gX
	goto c
eA:
	gW = 25889144
	m.StepsLeft = b - 1
	mJ = Fn8749(m, l0, gW, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = gW
	goto c
ez:
	gV = 25889100
	m.StepsLeft = b - 1
	mI = Fn8749(m, l0, gV, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = gV
	goto c
ey:
	gU = 25889052
	m.StepsLeft = b - 1
	mH = Fn8749(m, l0, gU, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = gU
	goto c
eD:
	gT = 25889002
	m.StepsLeft = b - 1
	mG = Fn8749(m, l0, gT, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = gT
	goto c
eC:
	gS = 25888948
	m.StepsLeft = b - 1
	mF = Fn8749(m, l0, gS, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = gS
	goto c
eB:
	gR = 25888902
	m.StepsLeft = b - 1
	mE = Fn8749(m, l0, gR, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = gR
	goto c
ex:
	gQ = 25888820
	m.StepsLeft = b - 1
	mD = Fn8749(m, l0, gQ, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = gQ
	goto c
ew:
	gP = 25888782
	m.StepsLeft = b - 1
	mC = Fn8749(m, l0, gP, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = gP
	goto c
ev:
	gO = 25888742
	m.StepsLeft = b - 1
	mB = Fn8749(m, l0, gO, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gO
	goto c
g:
	m.G0 = V + 16
	if P != 0 {
		goto eE
	}
eF:
	mX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < mX {
		goto a
	}
	cv = 0
	mY = m.G0
	u = mY - 16
	m.G0 = u
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if mZ != 0 {
		W = cv
		goto k
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if cw == 65535 {
		W = cv
		goto k
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	if base.B2i32(cw == 1)&base.B2i32(g3 == 65535) != 0 {
		W = cv
		goto k
	}
	if cw|g3 == 0 {
		goto eG
	}
	g5 = 25890408
	g6 = -1
	m.StepsLeft = b - 1
	m1 = Fn8749(m, l0, g5, 0, g6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g5
	cx = int32(*(*int16)(unsafe.Add(a, uint32(l1)+100)))
	g7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+102)))
	if g7 == g6 {
		goto eH
	}
	g8 = g7 - cx
	if g8 <= 0 {
		goto ab
	}
	g9 = g8
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = 35
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(m4)
	ha = 1
	m.StepsLeft = b - 1
	m5 = Fn8749(m, l0, u+12, 0, ha)
	a = m.M
	b = m.StepsLeft
	hb = g9 - ha
	if hb != 0 {
		g9 = hb
		goto eI
	}
ab:
	hc = 1
	if cx <= 0 {
		W = hc
		goto k
	}
	hd = cx
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = 48
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(m6)
	he = 1
	m.StepsLeft = b - 1
	m7 = Fn8749(m, l0, u+12, 0, he)
	a = m.M
	b = m.StepsLeft
	hf = hd - he
	if hf != 0 {
		hd = hf
		goto eJ
	}
	W = hc
k:
	m.G0 = u + 16
	if W != 0 {
		goto eK
	}
eL:
	na = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < na {
		goto a
	}
	nb = m.G0
	Q = nb - 80
	m.G0 = Q
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if cy == 2 {
		goto eM
	}
	if cy != 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
i:
	m.G0 = Q + 80
	if cy == 2 {
		goto eN
	}
eO:
	nF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < nF {
		goto a
	}
	nG = m.G0
	L = nG - 32
	m.G0 = L
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	switch nH {
	case 0:
		goto eP
	case 1, 7:
		hR = 0
		goto ac
	case 2:
		goto eQ
	case 3:
		goto eR
	case 4:
		goto eS
	case 5:
		goto eT
	case 6:
		goto eU
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	P = cu
	goto g
a0:
	g2 = 25889294
	m.StepsLeft = b - 1
	mU = Fn8749(m, l0, g2, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g2
	P = 1
	goto g
aZ:
	g1 = 25889260
	m.StepsLeft = b - 1
	mT = Fn8749(m, l0, g1, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = g1
	P = 1
	goto g
aY:
	g0 = 25889216
	m.StepsLeft = b - 1
	mS = Fn8749(m, l0, g0, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g0
	P = 1
	goto g
aX:
	gZ = 25889196
	m.StepsLeft = b - 1
	mR = Fn8749(m, l0, gZ, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	P = 1
	goto g
eE:
	mV = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(mV)
	m.StepsLeft = b - 1
	mW = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto eF
eG:
	g4 = 25890368
	m.StepsLeft = b - 1
	m0 = Fn8749(m, l0, g4, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g4
	W = 1
	goto k
eH:
	m2 = 42
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(m2)
	m.StepsLeft = b - 1
	m3 = Fn8749(m, l0, u+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto ab
eK:
	m8 = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(m8)
	m.StepsLeft = b - 1
	m9 = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto eL
eM:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	ae = hg + 73
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(cz == 0)|base.B2i32(cz != hh) != 0 {
		cD = cz
		cE = hh
		goto ad
	}
	cA = hg + 74
	cB = 8469586
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if aF == 0 {
		cD = aF
		cE = cC
		goto ad
	}
	hi = 1
	if aF == cC {
		cA = cA + hi
		cB = cB + hi
		goto eV
	}
	cD = aF
	cE = cC
ad:
	if cD-cE == 0 {
		goto eW
	}
	hk = 25890450
	m.StepsLeft = b - 1
	nd = Fn8749(m, l0, hk, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = hk
	i = Q + 16
	ne = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ne)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	if ae != 0 {
		goto eX
	}
v:
	nw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aH < 0 {
		goto eY
	}
	X = aH >> 5
eZ:
	if X != 0 {
		goto e0
	}
	hH = aH
e1:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	if hH&4 == 0 {
		goto i
	}
	nA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hI = nA - 4
	nB = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = nB - 1
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	if hJ != 0 {
		goto i
	}
	nC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hK = nC - 4
	if hK == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	goto i
eW:
	hj = 25890438
	m.StepsLeft = b - 1
	nc = Fn8749(m, l0, hj, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = hj
	goto i
eX:
	m.StepsLeft = b - 1
	v = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	cF = 0
	m.StepsLeft = b - 1
	nf = Fn8754(m, i, v, v, cF, cF, cF)
	a = m.M
	b = m.StepsLeft
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if nf != 0 {
		goto e2
	}
	if cG&4 == 0 {
		goto w
	}
	ns = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hB = ns - 4
	nt = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = nt - 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	if hC != 0 {
		goto w
	}
	nu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hD = nu - 4
	if hD == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
w:
	nv = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(nv)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto v
e2:
	if 0 < v {
		goto e3
	}
	hA = cG
e4:
	nq = hA&31 | v<<5
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(nq)
	goto v
e5:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	nr = hz | 65504
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(nr)
	goto v
e3:
	ng = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cG&2 != 0 {
		goto e6
	}
	cH = ng
e7:
	hl = v & 7
	if hl == 0 {
		goto e8
	}
	cI = ae
	cJ = cH
	hm = hl
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	*(*uint16)(unsafe.Add(a, uint32(cJ))) = uint16(nh)
	hn = cJ + 2
	ho = 1
	hp = cI + ho
	hq = hm - ho
	if hq != 0 {
		cI = hp
		cJ = hn
		hm = hq
		goto e9
	}
	hr = hp
	hs = hn
	ht = v & -8
fa:
	if 8 <= uint32(v) {
		goto fb
	}
fc:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if 1023 < uint32(v) {
		goto e5
	}
	hA = hz
	goto e4
e6:
	cH = Q + 22
	goto e7
e8:
	hr = ae
	hs = cH
	ht = v
	goto fa
fb:
	w = hr
	x = hs
	hu = ht + 8
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ni)
	hv = 2
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+hv))) = uint16(nj)
	hw = 4
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(w+hv))))
	*(*uint16)(unsafe.Add(a, uint32(x+hw))) = uint16(nk)
	hx = 6
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+hx))) = uint16(nl)
	aG = 8
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(w+hw))))
	*(*uint16)(unsafe.Add(a, uint32(x+aG))) = uint16(nm)
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*uint16)(unsafe.Add(a, uint32(x+10))) = uint16(nn)
	no = int32(*(*uint8)(unsafe.Add(a, uint32(w+hx))))
	*(*uint16)(unsafe.Add(a, uint32(x+12))) = uint16(no)
	np = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*uint16)(unsafe.Add(a, uint32(x+14))) = uint16(np)
	hy = hu - aG
	if aG < hy {
		w = w + aG
		x = x + 16
		hu = hy
		goto fd
	}
	goto fc
eY:
	X = nw
	goto eZ
e0:
	nx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aH&2 != 0 {
		goto fe
	}
	hE = nx
ff:
	hF = 0
	if hF < X {
		goto fg
	}
	hG = hF
fh:
	m.StepsLeft = b - 1
	ny = Fn8749(m, l0, hE, X>>31&X, hG)
	a = m.M
	b = m.StepsLeft
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	hH = nz
	goto e1
fe:
	hE = Q + 22
	goto ff
fg:
	hG = X
	goto fh
eN:
	nD = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(nD)
	m.StepsLeft = b - 1
	nE = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto eO
ac:
	m.G0 = L + 32
	if hR != 0 {
		goto fi
	}
fj:
	nQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < nQ {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	switch hS {
	case 0, 9:
		h2 = 0
		goto ae
	default:
	}
	nR = m.G0
	q = nR - 48
	m.G0 = q
	switch hS {
	case 0:
		goto fk
	case 1:
		goto fl
	case 2:
		goto fm
	case 3:
		goto fn
	case 4:
		goto fo
	case 5:
		goto fp
	case 6:
		goto fq
	case 7:
		goto fr
	case 8:
		goto fs
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hR = 1
	goto ac
eP:
	hQ = 25889326
	m.StepsLeft = b - 1
	nN = Fn8749(m, l0, hQ, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = hQ
	goto j
eU:
	hP = 25889552
	m.StepsLeft = b - 1
	nM = Fn8749(m, l0, hP, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = hP
	goto j
eT:
	hO = 25889514
	m.StepsLeft = b - 1
	nL = Fn8749(m, l0, hO, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = hO
	goto j
eS:
	hN = 25889478
	m.StepsLeft = b - 1
	nK = Fn8749(m, l0, hN, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = hN
	goto j
eR:
	hM = 25889438
	m.StepsLeft = b - 1
	nJ = Fn8749(m, l0, hM, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = hM
	goto j
eQ:
	hL = 25889396
	m.StepsLeft = b - 1
	nI = Fn8749(m, l0, hL, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = hL
	goto j
fi:
	nO = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(nO)
	m.StepsLeft = b - 1
	nP = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto fj
ae:
	if h2 != 0 {
		goto ft
	}
fu:
	n3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n3 {
		goto a
	}
	n4 = m.G0
	cK = n4 - 16
	m.G0 = cK
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch n5 {
	case 0, 2:
		h4 = 0
		goto af
	case 1:
		goto fv
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	h2 = 1
	goto ae
e:
	m.G0 = q + 48
	goto fw
fk:
	h1 = 25889588
	m.StepsLeft = b - 1
	n0 = Fn8749(m, l0, h1, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h1
	goto e
fs:
	h0 = 25889850
	m.StepsLeft = b - 1
	nZ = Fn8749(m, l0, h0, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = h0
	goto e
fr:
	hZ = 25889822
	m.StepsLeft = b - 1
	nY = Fn8749(m, l0, hZ, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = hZ
	goto e
fq:
	hY = 25889766
	m.StepsLeft = b - 1
	nX = Fn8749(m, l0, hY, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = hY
	goto e
fp:
	hX = 25889732
	m.StepsLeft = b - 1
	nW = Fn8749(m, l0, hX, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = hX
	goto e
fo:
	hW = 25889686
	m.StepsLeft = b - 1
	nV = Fn8749(m, l0, hW, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = hW
	goto e
fn:
	hV = 25889654
	m.StepsLeft = b - 1
	nU = Fn8749(m, l0, hV, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = hV
	goto e
fm:
	hU = 25889632
	m.StepsLeft = b - 1
	nT = Fn8749(m, l0, hU, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = hU
	goto e
fl:
	hT = 25889608
	m.StepsLeft = b - 1
	nS = Fn8749(m, l0, hT, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hT
	goto e
ft:
	n1 = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(n1)
	m.StepsLeft = b - 1
	n2 = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto fu
af:
	m.G0 = cK + 16
	if h4 != 0 {
		goto fx
	}
fy:
	n9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n9 {
		goto a
	}
	oa = m.G0
	d = oa - 144
	m.G0 = d
	ob = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	oc = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	h5 = ob | oc
	h6 = 0
	if h5 == h6 {
		goto x
	}
	h7 = 25890486
	aI = 0
	m.StepsLeft = b - 1
	od = Fn8749(m, l0, h7, aI, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h7
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = ai
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(aI)
	if aJ != 0 {
		goto fz
	}
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = 1
	m.StepsLeft = b - 1
	Fn9517(m, d+80)
	a = m.M
	b = m.StepsLeft
fA:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if ow != 0 {
		goto fB
	}
fC:
	ij = 80
	j = d + ij
	oz = m.G0
	g = oz - ij
	m.G0 = g
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if oA != 0 {
		goto fD
	}
fE:
	m.G0 = g + 80
	m.StepsLeft = b - 1
	Fn9538(m, d+16, j)
	a = m.M
	b = m.StepsLeft
	oL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
	if aL < 0 {
		goto fF
	}
	Z = aL >> 5
fG:
	if Z != 0 {
		goto fH
	}
	is = aL
fI:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	if is&4 == 0 {
		goto m
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	it = oP - 4
	oQ = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = oQ - 1
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	if iu != 0 {
		goto m
	}
	oR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iv = oR - 4
	if iv == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, iv)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25882208
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if oS != 1 {
		goto x
	}
	iw = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if iw == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = d + 144
	if h5 != h6 {
		goto fJ
	}
fK:
	oV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < oV {
		goto a
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if oW != -2 {
		goto fL
	}
	oX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+164)))
	if 0 < oX {
		goto fM
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if oY != 0 {
		goto fN
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if oZ != 0 {
		goto fO
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ix = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ix < 0 {
		goto fP
	}
	cU = ix >> 5
fQ:
	if cU <= 0 {
		goto a
	}
	iy = 1
	ah = cU - iy
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	iA = 0
	if ah|base.B2i32(iz&iy == iA) == iA {
		goto fR
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = base.I32_extend16_s(iz)
	if aM < 0 {
		goto fS
	}
	iB = aM >> 5
fT:
	if uint32(ah) < uint32(iB) {
		goto fU
	}
ag:
	goto a
fv:
	h3 = 25889926
	m.StepsLeft = b - 1
	n6 = Fn8749(m, l0, h3, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = h3
	h4 = 1
	goto af
fx:
	n7 = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(n7)
	m.StepsLeft = b - 1
	n8 = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto fy
fz:
	e = d + 80
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if oe == 1 {
		goto fV
	}
fW:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cV
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cV
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(af)
	og = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af < og {
		goto n
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ib = int32(*(*int8)(unsafe.Add(a, uint32(ia)+8)))
	if ib < 0 {
		goto fX
	}
	cL = ia
	cM = af
	cN = ib
fY:
	if cN&48 != 0 {
		goto fZ
	}
	if cN&64 != 0 {
		goto f0
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+9)))
	if ok == 0 {
		goto f1
	}
f2:
	aN = 0
	N = *(*int32)(unsafe.Add(a, uint32(aJ)))
	J = *(*int32)(unsafe.Add(a, uint32(N)))
	if J <= 16 {
		goto f3
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if om == 0 {
		goto f4
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if J <= ag {
		goto f5
	}
	ie = J << 1
	m.StepsLeft = b - 1
	cP = Fn1061(m, ie)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ag != 0 {
		goto f6
	}
f7:
	ig = J - ag
	if ig != 0 {
		goto f8
	}
f9:
	if cQ != 25542640 {
		goto ga
	}
gb:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cP
	ih = ie
gc:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ih
f5:
	oo = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(oo)
	op = *(*int32)(unsafe.Add(a, uint32(N)))
	if op <= 0 {
		goto y
	}
	aK = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(aK+N+9))))
	*(*uint8)(unsafe.Add(a, uint32(oq+aK))) = uint8(or)
	ii = aK + 1
	os = *(*int32)(unsafe.Add(a, uint32(N)))
	if ii < os {
		aK = ii
		goto gd
	}
y:
	ot = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ou
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
n:
	ov = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ov <= 0 {
		goto fA
	}
	goto m
fV:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if h9 != 25542640 {
		goto ge
	}
gf:
	of = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(of)
	goto fW
ge:
	m.StepsLeft = b - 1
	Fn1062(m, h9)
	a = m.M
	b = m.StepsLeft
	goto gf
fX:
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ic)
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(id)+8)))
	cL = id
	cM = ic
	cN = oh
	goto fY
fZ:
	oi = cM | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(oi)
	goto n
f0:
	oj = cM | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(oj)
	goto n
f1:
	ol = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ol == 1 {
		goto n
	}
	goto f2
f3:
	if J <= 0 {
		goto gg
	}
	iD = base.I64_extend_i32_u(J)
	iE = iD & 3
	if 4 <= uint32(J) {
		goto gh
	}
	iK = aN
	cX = aN
gi:
	cO = base.I32_wrap_i64(cX) + N + 9
	cY = cX << 2
	iL = iK
	iM = iE
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = int64(*(*uint8)(unsafe.Add(a, uint32(cO))))
	iN = pa<<(uint(cY)%64) | iL
	iO = iM - 1
	if iO != 0 {
		cO = cO + 1
		cY = cY + 4
		iL = iN
		iM = iO
		goto gj
	}
	iP = iN
gk:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = iP
	goto y
gg:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	goto y
gh:
	Y = N + 12
	ab = 0
	iF = aN
	iG = aN
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = int64(*(*uint8)(unsafe.Add(a, uint32(Y-3))))
	o7 = int64(*(*uint8)(unsafe.Add(a, uint32(Y-2))))
	iH = 4
	o8 = int64(*(*uint8)(unsafe.Add(a, uint32(Y-1))))
	o9 = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cW = o6<<(uint(ab)%64) | iF | o7<<(uint(ab+iH)%64) | o8<<(uint(ab+8)%64) | o9<<(uint(ab+12)%64)
	iI = iG + iH
	iJ = ab + 16
	if iD<<2&8589934576 != iJ {
		Y = Y + 4
		ab = iJ
		iF = cW
		iG = iI
		goto gl
	}
	if iE == 0 {
		iP = cW
		goto gk
	}
	iK = cW
	cX = iI
	goto gi
f4:
	m.StepsLeft = b - 1
	on = Fn1063(m, 1, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = on
	ih = J
	goto gc
f6:
	base.MemoryCopy(m, cP, cQ, ag)
	goto f7
f8:
	base.MemoryFill(m, ag+cP, int32(0), ig)
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto gb
fB:
	ox = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ox + h8
	oy = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = oy + h8
	goto fC
fD:
	oB = *(*int32)(unsafe.Add(a, uint32(j)+32))
	iQ = *(*float64)(unsafe.Add(a, uint32(j)+24))
	if base.F64_ne(iQ, float64(0)) != 0 {
		goto gm
	}
	in = 1
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = in
	oE = 48
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(oE)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = in
ah:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+56)))
	if oF == 1 {
		goto gn
	}
gp:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = cT
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cT
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cZ
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = cZ
	oH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	oI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	Fn9531(m, j, g+32, oH, oI)
	a = m.M
	b = m.StepsLeft
	oJ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+57)) = uint8(oJ)
	oK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = oK + oB
	goto fE
gm:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 18
	cR = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = cR
	pb = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = pb
	iR = base.F64_abs(iQ)
	ik = 0
	il = g + 28
	im = g + 24
	m.StepsLeft = b - 1
	oC = Fn10887(m, iR, ik, ik, g+16, il, im)
	a = m.M
	b = m.StepsLeft
	if oC != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cR
	pc = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = pc
	cS = 0
	m.StepsLeft = b - 1
	Fn10875(m, iR, cS, cS, g+8, il, im)
	a = m.M
	b = m.StepsLeft
	oD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*uint8)(unsafe.Add(a, uint32(cR+oD))) = uint8(cS)
	goto ah
gn:
	io = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if io != 25542640 {
		goto gq
	}
gr:
	oG = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+56)) = uint8(oG)
	goto gp
gq:
	m.StepsLeft = b - 1
	Fn1062(m, io)
	a = m.M
	b = m.StepsLeft
	goto gr
fF:
	Z = oL
	goto fG
fH:
	oM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aL&2 != 0 {
		goto gs
	}
	ip = oM
gt:
	iq = 0
	if iq < Z {
		goto gu
	}
	ir = iq
gv:
	m.StepsLeft = b - 1
	oN = Fn8749(m, l0, ip, Z>>31&Z, ir)
	a = m.M
	b = m.StepsLeft
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	is = oO
	goto fI
gs:
	ip = d + 22
	goto gt
gu:
	ir = Z
	goto gv
fJ:
	oT = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(oT)
	m.StepsLeft = b - 1
	oU = Fn8749(m, l0, c+160, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto fK
fL:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto a
fM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto a
fN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto a
fO:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto a
fP:
	cU = o0
	goto fQ
fR:
	o1 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o1)
	goto ag
fS:
	iB = o2
	goto fT
fU:
	if ah <= 1023 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	o4 = aM | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o4)
gx:
	goto ag
gw:
	o3 = aM&31 | ah<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o3)
	goto gx
}
func Fn10220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, H, c, gV, cz, cA, g, aI, aJ, gW, j, cB, o, aK, cC, gX int32
	var cD, cE, br, bs, cF, aL, gY, cG, cH, bt, cI, aM, gZ, cJ, cK, bu int32
	var cL, aN, g0, cM, cN, bv, cO, aO, g1, cP, cQ, bw, cR, aP, g2, cS int32
	var cT, bx, aQ, cU, g3, cV, cW, by, cX, aR, g4, cY, cZ, bz, c0, aS int32
	var g5, c1, c2, bA, aT, c3, g6, c4, c5, bB, aU, c6, g7, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, W, dj, X, dk, dl, Y, Z, dm, dn, aa, ab, do, dp int32
	var ac, ad, dq, dr, ae, af, ds, dt, ag, ah, du, dv, ai, aj, dw, dx int32
	var ak, al, dy, dz, am, an, dA, dB, ao, ap, dC, dD, h, dE, s, dF int32
	var bM, dG, aV, dH, dI, bN, d, dJ, dK, t, g8, dL, Q, aW, bO, w int32
	var dM, bP, aX, dN, dO, dP, dQ, bQ, g9, ha, hb, dR, dS, dT, bR, dU int32
	var l, dV, dW, dX, dY, bS, dZ, d0, d1, d2, bT, d3, d4, d5, d6, d7 int32
	var bU, R, d8, aY, hc, hd, d9, bV, ea, aq, x, aZ, eb, he, ec, ed int32
	var ar, ee, ef, eg, I, bW, bX, bY, a0, eh, hf, ei, hg, hh, hi, a1 int32
	var ej, ek, el, u, as, em, hj, a2, hk, hl, en, hm, hn, ho, v, bZ int32
	var a3, eo, at, au, hp, av, ep, eq, b0, er, es, aw, b1, et, a4, eu int32
	var ev, b2, ew, ex, ey, p, e, ez, S, a5, b3, y, eA, b4, a6, eB int32
	var eC, eD, eE, eF, b5, hq, hr, hs, eG, eH, eI, b6, eJ, k, eK, eL int32
	var eM, eN, b7, eO, eP, eQ, eR, b8, eS, eT, eU, eV, eW, b9, T, eX int32
	var a7, ht, hu, eY, ca, eZ, ax, z, a8, e0, hv, e1, e2, e3, cb, e4 int32
	var e5, e6, e7, A, hw, hx, e8, hy, cc, e9, fa, B, ay, hz, hA, hB int32
	var hC, C, az, aA, a9, fb, hD, fc, fd, aB, D, cd, hE, fe, aC, ba int32
	var bb, ff, fg, fh, fi, fj, hF, fk, fl, bc, fm, fn, ce, bd, fo, fp int32
	var fq, fr, hG, hH, n, hI, be, hJ, hK, cf, fs, ft, hL, fu, hM, fv int32
	var fw, hN, fx, hO, hP, i, fy, hQ, cg, bf, fz, ch, fA, fB, fC, fD int32
	var hR, ci, fE, fF, fG, bg, hS, hT, fH, fI, hU, fJ, fK, hV, fL, fM int32
	var aD, fN, fO, hW, hX, hY, aE, hZ, h0, fP, h1, fQ, h2, fR, fS, fT int32
	var fU, h3, cj, bh, fV, ck, fW, fX, fY, h4, cl, fZ, f0, bi, f1, f2 int32
	var f3, f4, f5, aF, f6, E, f7, cm, bj, f8, f9, ga, h5, J, K, h6 int32
	var gb, h7, gc, h8, cn, gd, h9, L, ge, N, gf, gg, gh, q, ia, ib int32
	var bk, gi, ic, id, ie, F, ig, gj, gk, ih, co, O, ii, gl, bl, ij int32
	var ik, il, im, gm, in, io, gn, ip, bm, G, gp, cp, bn, gq, iq, gr int32
	var gs, ir, gt, gu, gv, is, cq, P, it, gw, bo, iu, iv, iw, gx, bp int32
	var gy, ix, cr, U, iy, gz, cs, iz, iA, f, gA, bq, iB, iC, iD, gB int32
	var iE, gC, iF, gD, V int32
	var gE, gF, gG, gH, gI, gJ, ct, gK, cu, gL, gM, cv, iG, gN, gO, cw int64
	var gP, cx, gQ, gR, gS, cy int64
	var aG, gT, aH, gU float64
	_, _, _, _, _ = g8, hG, hW, hY, iB
	r = 0
	H = m.G0
	c = H + -64
	m.G0 = c
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	cA = base.I32_extend16_s(cz)
	if cA < r {
		goto V
	}
	g = cA >> 5
W:
	aI = g >> 31 & g
	aJ = l0 + 22
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cz&2 != 0 {
		goto X
	}
	j = gW
Y:
	if g <= 0 {
		goto Z
	}
	cB = 1
	o = j + aI<<(uint(cB)%32)
	aK = o
	cC = g << (uint(cB) % 32)
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if gX == 60 {
		br = aK
		goto ab
	}
	cD = 2
	cE = cC - cD
	if cE != 0 {
		aK = aK + cD
		cC = cE
		goto aa
	}
	br = 0
ab:
	if br != 0 {
		goto ac
	}
	bs = -1
ad:
	cF = g << 1
	aL = o
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if gY == 60 {
		bt = aL
		goto af
	}
	cG = 2
	cH = cF - cG
	if cH != 0 {
		cF = cH
		aL = aL + cG
		goto ae
	}
	bt = 0
af:
	cI = g << 1
	aM = o
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if gZ == 60 {
		bu = aM
		goto ah
	}
	cJ = 2
	cK = cI - cJ
	if cK != 0 {
		cI = cK
		aM = aM + cJ
		goto ag
	}
	bu = 0
ah:
	cL = g << 1
	aN = o
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if g0 == 60 {
		bv = aN
		goto aj
	}
	cM = 2
	cN = cL - cM
	if cN != 0 {
		cL = cN
		aN = aN + cM
		goto ai
	}
	bv = 0
aj:
	cO = g << 1
	aO = o
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if g1 == 62 {
		bw = aO
		goto al
	}
	cP = 2
	cQ = cO - cP
	if cQ != 0 {
		cO = cQ
		aO = aO + cP
		goto ak
	}
	bw = 0
al:
	cR = g << 1
	aP = o
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if g2 == 62 {
		bx = aP
		goto an
	}
	cS = 2
	cT = cR - cS
	if cT != 0 {
		cR = cT
		aP = aP + cS
		goto am
	}
	bx = 0
an:
	aQ = o
	cU = g << 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if g3 == 62 {
		by = aQ
		goto ap
	}
	cV = 2
	cW = cU - cV
	if cW != 0 {
		aQ = aQ + cV
		cU = cW
		goto ao
	}
	by = 0
ap:
	cX = g << 1
	aR = o
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if g4 == 62 {
		bz = aR
		goto ar
	}
	cY = 2
	cZ = cX - cY
	if cZ != 0 {
		cX = cZ
		aR = aR + cY
		goto aq
	}
	bz = 0
ar:
	c0 = g << 1
	aS = o
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if g5 == 61 {
		bA = aS
		goto at
	}
	c1 = 2
	c2 = c0 - c1
	if c2 != 0 {
		c0 = c2
		aS = aS + c1
		goto as
	}
	bA = 0
at:
	aT = o
	c3 = g << 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if g6 == 61 {
		bB = aT
		goto av
	}
	c4 = 2
	c5 = c3 - c4
	if c5 != 0 {
		aT = aT + c4
		c3 = c5
		goto au
	}
	bB = 0
av:
	aU = o
	c6 = g << 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if g7 == 61 {
		bC = aU
		bD = by
		bE = bB
		bF = bt
		bG = bz
		bH = bu
		bI = bv
		bJ = bw
		bK = bA
		bL = bx
		W = bs
		goto ax
	}
	c7 = 2
	c8 = c6 - c7
	if c8 != 0 {
		aU = aU + c7
		c6 = c8
		goto aw
	}
	c9 = by
	da = bB
	db = bt
	dc = bz
	dd = bu
	de = bv
	df = bw
	dg = bA
	dh = bx
	di = bs
ay:
	bC = 0
	bD = c9
	bE = da
	bF = db
	bG = dc
	bH = dd
	bI = de
	bJ = df
	bK = dg
	bL = dh
	W = di
ax:
	dj = 0
	if bF != 0 {
		goto az
	}
	X = -1
aA:
	if X < W {
		goto aB
	}
	dk = W
aC:
	if W == -1 {
		goto aD
	}
	dl = dk
aE:
	if X == -1 {
		goto aF
	}
	Y = dl
aG:
	if bH != 0 {
		goto aH
	}
	Z = -1
aI:
	if Z < Y {
		goto aJ
	}
	dm = Y
aK:
	if Y == -1 {
		goto aL
	}
	dn = dm
aM:
	if Z == -1 {
		goto aN
	}
	aa = dn
aO:
	if bI != 0 {
		goto aP
	}
	ab = -1
aQ:
	if ab < aa {
		goto aR
	}
	do = aa
aS:
	if aa == -1 {
		goto aT
	}
	dp = do
aU:
	if ab == -1 {
		goto aV
	}
	ac = dp
aW:
	if bJ != 0 {
		goto aX
	}
	ad = -1
aY:
	if ad < ac {
		goto aZ
	}
	dq = ac
a0:
	if ac == -1 {
		goto a1
	}
	dr = dq
a2:
	if ad == -1 {
		goto a3
	}
	ae = dr
a4:
	if bL != 0 {
		goto a5
	}
	af = -1
a6:
	if af < ae {
		goto a7
	}
	ds = ae
a8:
	if ae == -1 {
		goto a9
	}
	dt = ds
ba:
	if af == -1 {
		goto bb
	}
	ag = dt
bc:
	if bD != 0 {
		goto bd
	}
	ah = -1
be:
	if ah < ag {
		goto bf
	}
	du = ag
bg:
	if ag == -1 {
		goto bh
	}
	dv = du
bi:
	if ah == -1 {
		goto bj
	}
	ai = dv
bk:
	if bG != 0 {
		goto bl
	}
	aj = -1
bm:
	if aj < ai {
		goto bn
	}
	dw = ai
bo:
	if ai == -1 {
		goto bp
	}
	dx = dw
bq:
	if aj == -1 {
		goto br
	}
	ak = dx
bs:
	if bK != 0 {
		goto bt
	}
	al = -1
bu:
	if al < ak {
		goto bv
	}
	dy = ak
bw:
	if ak == -1 {
		goto bx
	}
	dz = dy
by:
	if al == -1 {
		goto bz
	}
	am = dz
bA:
	if bE != 0 {
		goto bB
	}
	an = -1
bC:
	if an < am {
		goto bD
	}
	dA = am
bE:
	if am == -1 {
		goto bF
	}
	dB = dA
bG:
	if an == -1 {
		goto bH
	}
	ao = dB
bI:
	if bC != 0 {
		goto bJ
	}
	ap = -1
bK:
	if ap < ao {
		goto bL
	}
	dC = ao
bM:
	if ao == -1 {
		goto bN
	}
	dD = dC
bO:
	if ap == -1 {
		goto bP
	}
	h = dD
bQ:
	if h == -1 {
		V = dj
		goto i
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	s = base.I32_extend16_s(dE)
	if dE&1 != 0 {
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s&2 != 0 {
		goto bR
	}
	bM = dF
bS:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s < 0 {
		goto bT
	}
	aV = s >> 5
bU:
	if aI < aV {
		goto bV
	}
	dH = aV
bW:
	dI = 0
	if dI <= g {
		goto bX
	}
	bN = dI
bY:
	d = bM + bN<<1
	dJ = g - aI
	dK = aV - bN
	if dJ < dK {
		goto bZ
	}
	t = dK
b0:
	g8 = 25896744
	dL = 3
	if base.B2i32(d == 0)|base.B2i32(t < -1) != 0 {
		goto b
	}
	if t&dL < 0 {
		goto b1
	}
	l = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if base.B2i32(l&-2048 == 55296)|1 == 0 {
		goto b2
	}
	ar = 6
	if t < 0 {
		goto b3
	}
	if t < dL {
		goto b
	}
	ek = t << 1
	if ek == 4 {
		goto b
	}
	el = d + ek
	u = d
	as = d + ar
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = u + 2
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if hj != l {
		goto t
	}
	a2 = 2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(u+a2))))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+uint32(_consts[49]))))
	if hk != hl {
		goto t
	}
	en = a2 + 2
	if ar != en {
		a2 = en
		goto b5
	}
	if base.B2i32(l&64512 != 56320)|base.B2i32(d == u) == 0 {
		goto b6
	}
b7:
	if as == el {
		v = u
		goto d
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(as-2))))
	if hn&-1024 != 55296 {
		v = u
		goto d
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if ho&64512 != 56320 {
		v = u
		goto d
	}
t:
	if em != el-ar+2 {
		u = em
		as = as + 2
		goto b4
	}
b:
	v = 0
d:
	a3 = v
G:
	if a3 != 0 {
		goto b8
	}
	eo = -1
b9:
	if eo != h {
		goto F
	}
	aC = h + 2
	ba = dF
	bb = dG
u:
	if aC == -1 {
		V = dj
		goto i
	}
	ff = aC
	fg = ba
	fh = bb
	fi = s >> 5
	fj = s & 2
ca:
	hF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(hF)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	fk = 0
	if fj != 0 {
		goto cb
	}
	fl = fg
cc:
	if s < 0 {
		goto cd
	}
	bc = fi
ce:
	if h < bc {
		goto cf
	}
	fm = bc
cg:
	fn = 0
	if fn <= h {
		goto ch
	}
	ce = fn
ci:
	bd = ff - h + 1
	fo = bc - ce
	if bd < fo {
		goto cj
	}
	fp = fo
ck:
	fq = 0
	if fq <= bd {
		goto cl
	}
	fr = fq
cm:
	m.StepsLeft = b - 1
	hG = Fn8759(m, c, fk, fk, fl, ce, fr)
	a = m.M
	b = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = 0
	hI = m.G0
	be = hI - 16
	m.G0 = be
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < hJ {
		f = n
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cf < 0 {
		goto cn
	}
	fs = cf >> 5
co:
	if fs == 0 {
		f = n
		goto a
	}
	ft = H + -58
	hL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cf&2 != 0 {
		goto cp
	}
	fu = hL
cq:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
	switch hM - 60 {
	case 0:
		goto cr
	case 1:
		goto cs
	case 2:
		goto ct
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	f = n
a:
	gA = 16
	m.G0 = be + gA
	bq = 0
	m.StepsLeft = b - 1
	iB = Fn8759(m, l0+gA, h, bd, bq, bq, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iC&4 == bq {
		V = f
		goto i
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gB = iD - 4
	iE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = iE - 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	if gC != 0 {
		V = f
		goto i
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gD = iF - 4
	if gD == 25542640 {
		V = f
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	V = f
i:
	m.G0 = c - -64
	m.StepsLeft = b
	return V
V:
	g = gV
	goto W
X:
	j = aJ
	goto Y
Z:
	c9 = 0
	da = r
	db = r
	dc = r
	dd = r
	de = r
	df = r
	dg = r
	dh = r
	di = -1
	goto ay
ac:
	bs = (br - j) >> 1
	goto ad
az:
	X = (bF - j) >> 1
	goto aA
aB:
	dk = X
	goto aC
aD:
	dl = X
	goto aE
aF:
	Y = W
	goto aG
aH:
	Z = (bH - j) >> 1
	goto aI
aJ:
	dm = Z
	goto aK
aL:
	dn = Z
	goto aM
aN:
	aa = Y
	goto aO
aP:
	ab = (bI - j) >> 1
	goto aQ
aR:
	do = ab
	goto aS
aT:
	dp = ab
	goto aU
aV:
	ac = aa
	goto aW
aX:
	ad = (bJ - j) >> 1
	goto aY
aZ:
	dq = ad
	goto a0
a1:
	dr = ad
	goto a2
a3:
	ae = ac
	goto a4
a5:
	af = (bL - j) >> 1
	goto a6
a7:
	ds = af
	goto a8
a9:
	dt = af
	goto ba
bb:
	ag = ae
	goto bc
bd:
	ah = (bD - j) >> 1
	goto be
bf:
	du = ah
	goto bg
bh:
	dv = ah
	goto bi
bj:
	ai = ag
	goto bk
bl:
	aj = (bG - j) >> 1
	goto bm
bn:
	dw = aj
	goto bo
bp:
	dx = aj
	goto bq
br:
	ak = ai
	goto bs
bt:
	al = (bK - j) >> 1
	goto bu
bv:
	dy = al
	goto bw
bx:
	dz = al
	goto by
bz:
	am = ak
	goto bA
bB:
	an = (bE - j) >> 1
	goto bC
bD:
	dA = an
	goto bE
bF:
	dB = an
	goto bG
bH:
	ao = am
	goto bI
bJ:
	ap = (bC - j) >> 1
	goto bK
bL:
	dC = ap
	goto bM
bN:
	dD = ap
	goto bO
bP:
	h = ao
	goto bQ
F:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(h) < uint32(g) {
		goto cu
	}
	av = 65535
cv:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(av)
	ep = 0
	eq = s & 2
	if eq != 0 {
		goto cw
	}
	b0 = at
cx:
	er = h + 1
	if er < g {
		goto cy
	}
	es = g
cz:
	if -1 <= h {
		goto cA
	}
	aw = 0
cB:
	b1 = g - aw
	et = s >> 5
	if s < 0 {
		goto cC
	}
	a4 = et
cD:
	if aw < a4 {
		goto cE
	}
	eu = a4
cF:
	ev = 0
	if ev <= aw {
		goto cG
	}
	b2 = ev
cH:
	ew = a4 - b2
	if b1 < ew {
		goto cI
	}
	ex = ew
cJ:
	ey = 0
	if ey <= b1 {
		goto cK
	}
	p = ey
cL:
	if p <= 0 {
		aB = ep
		goto v
	}
	e = b0 + b2<<1
	if av&63488 == 55296 {
		goto cM
	}
	a9 = e
	fb = p << 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if av&65535 == hD {
		goto cO
	}
	fc = 2
	fd = fb - fc
	if fd != 0 {
		a9 = a9 + fc
		fb = fd
		goto cN
	}
	aB = ep
v:
	if aB != 0 {
		goto cP
	}
	D = -1
cQ:
	if base.B2i32(D == -1)|base.B2i32(av&65535 != 60) != 0 {
		aC = D
		ba = at
		bb = au
		goto u
	}
	if g-1 <= D {
		ff = D
		fg = at
		fh = au
		fi = et
		fj = eq
		goto ca
	}
	cd = D + 1
	if uint32(g) <= uint32(cd) {
		aC = D
		ba = at
		bb = au
		goto u
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(j+cd<<1))))
	if hE == 60 {
		goto cR
	}
	fe = D
cS:
	aC = fe
	ba = at
	bb = au
	goto u
bR:
	bM = aJ
	goto bS
bT:
	aV = dG
	goto bU
bV:
	dH = aI
	goto bW
bX:
	bN = dH
	goto bY
bZ:
	t = dJ
	goto b0
w:
	a3 = bZ
	goto G
b1:
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if Q == 0 {
		bZ = d
		goto w
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bO = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	if bO|base.B2i32(Q&63488 == 55296) == 0 {
		goto cT
	}
	if aW&65535 == 0 {
		goto b
	}
	w = d
	dM = aW
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = w + 2
	if dM&65535 != Q {
		goto x
	}
	if bO != 0 {
		goto cV
	}
	bQ = bP
cW:
	if base.B2i32(Q&64512 != 56320)|base.B2i32(d == w) == 0 {
		goto cX
	}
cY:
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(bQ-2))))
	if ha&64512 != 55296 {
		v = w
		goto d
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if hb&64512 != 56320 {
		v = w
		goto d
	}
x:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if dR != 0 {
		w = bP
		dM = dR
		goto cU
	}
	goto b
cZ:
	dS = d
	dT = aW
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT&65535 == 0 {
		goto b
	}
	bR = dS + 2
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if dU != Q {
		dS = bR
		dT = dU
		goto c0
	}
	v = bR
	goto d
cT:
	if aW&65535 != Q {
		goto cZ
	}
	bZ = d
	goto w
cV:
	aX = 2
	dN = bO
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(w+aX))))
	if dO == 0 {
		goto b
	}
	if dO != dN&65535 {
		goto x
	}
	dP = aX + 2
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+uint32(_consts[50]))))
	if dQ != 0 {
		aX = dP
		dN = dQ
		goto c1
	}
	bQ = w + dP
	goto cW
cX:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if g9&64512 == 55296 {
		goto x
	}
	goto cY
b2:
	if t < 0 {
		goto c2
	}
	if t == 0 {
		goto b
	}
	aZ = d
	eb = t << 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if l == he {
		bZ = aZ
		goto w
	}
	ec = 2
	ed = eb - ec
	if ed != 0 {
		aZ = aZ + ec
		eb = ed
		goto c3
	}
	goto b
c2:
	if l&63488 != 55296 {
		goto c4
	}
	d0 = 0
	if d == d0 {
		x = d0
		goto e
	}
	d1 = 0
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if d2 == d1 {
		x = d1
		goto e
	}
	bT = d + 2
	if d2 == l {
		goto c5
	}
	d5 = 0
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if d6 == d5 {
		x = d5
		goto e
	}
	d7 = d6
	bU = l & 56320
c6:
	R = d
	d8 = d7
	aY = bT
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8 != l {
		goto H
	}
	if bU == 55296 {
		goto c8
	}
	if bU != 56320 {
		x = aY
		goto e
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if hc&64512 == 55296 {
		goto H
	}
	x = aY
e:
	a3 = x
	goto G
j:
	x = aq
	goto e
c4:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dV == l {
		aq = d
		goto j
	}
	dW = d
	dX = dV
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 0
	if dX == dY {
		x = dY
		goto e
	}
	bS = dW + 2
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if dZ != l {
		dW = bS
		dX = dZ
		goto c9
	}
	aq = bS
	goto j
c5:
	d3 = 55296
	if l&56320 != d3 {
		aq = d
		goto j
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if d4&64512 == 56320 {
		d7 = d4
		bU = d3
		goto c6
	}
	aq = d
	goto j
da:
	x = 0
	goto e
I:
	ea = 2
	if bV != 0 {
		R = R + ea
		d8 = bV
		aY = aY + ea
		goto c7
	}
	goto da
c8:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(R+4))))
	if d9&64512 == 56320 {
		bV = d9
		goto I
	}
	aq = R + 2
	goto j
H:
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(R+4))))
	bV = hd
	goto I
b3:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ee == 0 {
		goto b
	}
	ef = d + ar
	eg = ee
	I = d
	bW = d + 2
	bX = ef
	bY = ef - 2
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg&65535 != l {
		goto y
	}
	a0 = 2
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(I+a0))))
	if eh == 0 {
		goto b
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+uint32(_consts[49]))))
	if eh != hf {
		goto y
	}
	ei = a0 + 2
	if ar != ei {
		a0 = ei
		goto dc
	}
	if base.B2i32(d == I)|base.B2i32(l&64512 != 56320) == 0 {
		goto dd
	}
de:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if hh&64512 != 55296 {
		v = I
		goto d
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if hi&64512 != 56320 {
		v = I
		goto d
	}
y:
	a1 = 2
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if ej != 0 {
		eg = ej
		I = I + a1
		bW = bW + a1
		bX = bX + a1
		bY = bY + a1
		goto db
	}
	goto b
dd:
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(I-2))))
	if hg&64512 == 55296 {
		goto y
	}
	goto de
b6:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if hm&64512 == 55296 {
		goto t
	}
	goto b7
b8:
	eo = (a3 - bM) >> 1
	goto b9
cu:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(j+h<<1))))
	av = hp
	goto cv
cw:
	b0 = aJ
	goto cx
cy:
	es = er
	goto cz
cA:
	aw = es
	goto cB
cC:
	a4 = au
	goto cD
cE:
	eu = aw
	goto cF
cG:
	b2 = eu
	goto cH
cI:
	ex = b1
	goto cJ
cK:
	p = ex
	goto cL
cM:
	ez = 1
	if base.B2i32(c == 0)|0 != 0 {
		az = e
		goto k
	}
	if base.B2i32(e == 0)|base.B2i32(p < -1) != 0 {
		goto c
	}
	if p&ez < 0 {
		goto df
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if base.B2i32(k&-2048 == 55296)|0 == 0 {
		goto dg
	}
	if p < 0 {
		goto dh
	}
	if p < ez {
		goto c
	}
	e9 = p << 1
	if e9 == 0 {
		goto c
	}
	fa = e + e9
	B = e
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = B + 2
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if hz != k {
		goto J
	}
	if base.B2i32(k&64512 != 56320)|base.B2i32(e == B) == 0 {
		goto dj
	}
dk:
	if ay == fa {
		C = B
		goto f
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(ay-2))))
	if hB&-1024 != 55296 {
		C = B
		goto f
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if hC&64512 != 56320 {
		C = B
		goto f
	}
J:
	if ay != fa-2+2 {
		B = ay
		goto di
	}
c:
	C = 0
f:
	aA = C
p:
	aB = aA
	goto v
k:
	aA = az
	goto p
df:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if S == 0 {
		az = e
		goto k
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if b3|base.B2i32(S&63488 == 55296) == 0 {
		goto dl
	}
	if a5&65535 == 0 {
		goto c
	}
	y = e
	eA = a5
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = y + 2
	if eA&65535 != S {
		goto z
	}
	if b3 != 0 {
		goto dn
	}
	b5 = b4
do:
	if base.B2i32(S&64512 != 56320)|base.B2i32(e == y) == 0 {
		goto dp
	}
dq:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(b5-2))))
	if hr&64512 != 55296 {
		C = y
		goto f
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if hs&64512 != 56320 {
		C = y
		goto f
	}
z:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if eG != 0 {
		y = b4
		eA = eG
		goto dm
	}
	goto c
dr:
	eH = e
	eI = a5
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eI&65535 == 0 {
		goto c
	}
	b6 = eH + 2
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if eJ != S {
		eH = b6
		eI = eJ
		goto ds
	}
	C = b6
	goto f
dl:
	if a5&65535 != S {
		goto dr
	}
	az = e
	goto k
dn:
	a6 = 2
	eB = b3
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(y+a6))))
	if eC == 0 {
		goto c
	}
	if eC != eB&65535 {
		goto z
	}
	eD = 2
	eE = a6 + eD
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c+a6+eD))))
	if eF != 0 {
		a6 = eE
		eB = eF
		goto dt
	}
	b5 = y + eE
	goto do
dp:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if hq&64512 == 55296 {
		goto z
	}
	goto dq
dg:
	if p < 0 {
		goto du
	}
	if p == 0 {
		goto c
	}
	a8 = e
	e0 = p << 1
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if k == hv {
		az = a8
		goto k
	}
	e1 = 2
	e2 = e0 - e1
	if e2 != 0 {
		a8 = a8 + e1
		e0 = e2
		goto dv
	}
	goto c
du:
	if k&63488 != 55296 {
		goto dw
	}
	eP = 0
	if e == eP {
		z = eP
		goto g
	}
	eQ = 0
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eR == eQ {
		z = eQ
		goto g
	}
	b8 = e + 2
	if eR == k {
		goto dx
	}
	eU = 0
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if eV == eU {
		z = eU
		goto g
	}
	eW = eV
	b9 = k & 56320
dy:
	T = e
	eX = eW
	a7 = b8
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != k {
		goto K
	}
	if b9 == 55296 {
		goto dA
	}
	if b9 != 56320 {
		z = a7
		goto g
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if ht&64512 == 55296 {
		goto K
	}
	z = a7
g:
	aA = z
	goto p
l:
	z = ax
	goto g
dw:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eK == k {
		ax = e
		goto l
	}
	eL = e
	eM = eK
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 0
	if eM == eN {
		z = eN
		goto g
	}
	b7 = eL + 2
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if eO != k {
		eL = b7
		eM = eO
		goto dB
	}
	ax = b7
	goto l
dx:
	eS = 55296
	if k&56320 != eS {
		ax = e
		goto l
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if eT&64512 == 56320 {
		eW = eT
		b9 = eS
		goto dy
	}
	ax = e
	goto l
dC:
	z = 0
	goto g
L:
	eZ = 2
	if ca != 0 {
		T = T + eZ
		eX = ca
		a7 = a7 + eZ
		goto dz
	}
	goto dC
dA:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(T+4))))
	if eY&64512 == 56320 {
		ca = eY
		goto L
	}
	ax = T + 2
	goto l
K:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(T+4))))
	ca = hu
	goto L
dh:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if e3 == 0 {
		goto c
	}
	cb = e + 2
	if e3 == k {
		goto dD
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if e4 != 0 {
		e6 = e4
		goto M
	}
	goto c
M:
	e7 = e6
	A = cb
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7&65535 != k {
		goto N
	}
	if base.B2i32(k&64512 != 56320) == 0 {
		goto dF
	}
dG:
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if hx&64512 != 55296 {
		goto dH
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if e8&64512 == 56320 {
		cc = e8
		goto O
	}
	aA = A
	goto p
dI:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if e5&64512 != 56320 {
		C = e
		goto f
	}
	e6 = e5
	goto M
dD:
	if k&64512 == 55296 {
		goto dI
	}
	az = e
	goto k
O:
	if cc&65535 != 0 {
		e7 = cc
		A = A + 2
		goto dE
	}
	goto c
N:
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	cc = hy
	goto O
dF:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if hw&64512 == 55296 {
		goto N
	}
	goto dG
dH:
	aA = A
	goto p
dj:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(B-2))))
	if hA&64512 == 55296 {
		goto J
	}
	goto dk
cO:
	aB = a9
	goto v
cP:
	D = (aB - b0) >> 1
	goto cQ
cR:
	fe = cd
	goto cS
cb:
	fl = aJ
	goto cc
cd:
	bc = fh
	goto ce
cf:
	fm = h
	goto cg
ch:
	ce = fm
	goto ci
cj:
	fp = bd
	goto ck
cl:
	fr = fp
	goto cm
cn:
	fs = hK
	goto co
cs:
	m.StepsLeft = b - 1
	gx = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if gx == 0 {
		f = n
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn10231(m, gx, h, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp))) = 25896828
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if gy&1 != 0 {
		goto P
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = base.I32_extend16_s(gy)
	if cr < 0 {
		goto dJ
	}
	U = cr >> 5
dK:
	if U <= 0 {
		goto q
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cr&2 != 0 {
		goto dL
	}
	gz = iy
dM:
	cs = U>>31&U<<1 + gz
	if cs == 25896888 {
		goto q
	}
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	if iz != 61 {
		goto P
	}
	if uint32(U) < 2 {
		goto q
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+2)))
	if iA == 61 {
		goto q
	}
P:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 25896888
	f = bp
	goto a
ct:
	iG = *(*int64)(unsafe.Add(a, uint32(l0)))
	gN = iG + 4
	if uint64(gN) <= 3 {
		goto dN
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if io != 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	gn = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		f = n
		goto a
	}
	ip = m.G0
	bm = ip - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	G = Fn10231(m, gn, h, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = 25896904
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gp != 0 {
		goto dP
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = gs
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gs < ir {
		goto r
	}
	gt = G + 24
dQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	gu = gt
dR:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if gv&1 != 0 {
		goto A
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = base.I32_extend16_s(gv)
	if cq < 0 {
		goto dS
	}
	P = cq >> 5
dT:
	if P <= 0 {
		goto m
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cq&2 != 0 {
		goto dU
	}
	gw = it
dV:
	bo = P>>31&P<<1 + gw
	if bo == 25896964 {
		goto m
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if iu != 62 {
		goto A
	}
	if uint32(P) < 2 {
		goto m
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if iv != 62 {
		goto A
	}
	if P == 2 {
		goto m
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+4)))
	if iw == 62 {
		goto m
	}
A:
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = 25896964
r:
	m.G0 = bm + 16
	f = G
	goto a
cr:
	gE = *(*int64)(unsafe.Add(a, uint32(l0)))
	gF = gE + 4
	if uint64(gF) <= 3 {
		goto dW
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if hN != 0 {
		goto dX
	}
	m.StepsLeft = b - 1
	f6 = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		f = n
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn10231(m, f6, h, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = 25897148
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f7 == 0 {
		goto dY
	}
	gJ = base.I64_extend_i32_u(f7)
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if cm&1 != 0 {
		goto dZ
	}
	ct = 1
d0:
	if uint32(cm) < 2 {
		goto d1
	}
	bj = cm
	gK = ct
	cu = gJ
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = cu * cu
	if bj&2 != 0 {
		goto d3
	}
	gM = 1
d4:
	cv = gM * gK
	if 3 < uint32(bj) {
		bj = int32(uint32(bj) >> 1)
		gK = cv
		cu = gL
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cv
	if cv != 0 {
		goto Q
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
Q:
	f = E
	goto a
cp:
	fu = ft
	goto cq
dW:
	if base.I32_wrap_i64(gF) == 3 {
		goto d6
	}
	m.StepsLeft = b - 1
	fv = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		f = n
		goto a
	}
	m.StepsLeft = b - 1
	fw = Fn10231(m, fv, h, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fw))) = 25897308
	f = fw
	goto a
d6:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	f = n
	goto a
dX:
	m.StepsLeft = b - 1
	fx = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if fx == 0 {
		f = n
		goto a
	}
	aG = base.F64_convert_i64_s(gE)
	hO = *(*int32)(unsafe.Add(a, uint32(hH)+124))
	hP = m.G0
	i = hP - 80
	m.G0 = i
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fy&1 != 0 {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = base.I32_extend16_s(fy)
	if cg < 0 {
		goto d7
	}
	bf = cg >> 5
d8:
	fz = 2
	if bf <= fz {
		goto d9
	}
	ch = bf
ea:
	fA = 2
	fB = ch - fA
	fC = bf - fB
	if fC < fA {
		goto B
	}
	fD = H + -58
	hR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cg&2 != 0 {
		goto eb
	}
	ci = hR
ec:
	fE = ci + fB<<1
	if fE != 25897046 {
		goto ed
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25897046
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fJ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(fJ)
	fK = 0
	hV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fI&fJ != 0 {
		goto ef
	}
	fL = hV
eg:
	fM = base.I32_extend16_s(fI)
	if fM < 0 {
		goto eh
	}
	aD = fM >> 5
ei:
	fN = 1
	if aD <= fN {
		goto ej
	}
	fO = aD
ek:
	m.StepsLeft = b - 1
	hW = Fn8759(m, i+16, fK, fK, fL, aD>>31&aD, fO-1)
	a = m.M
	b = m.StepsLeft
el:
	m.StepsLeft = b - 1
	aE = Fn10231(m, fx, h, hO, i+16, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if hZ&4 == 0 {
		goto C
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fP = h0 - 4
	h1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = h1 - 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	if fQ != 0 {
		goto C
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fR = h2 - 4
	if fR == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, fR)
	a = m.M
	b = m.StepsLeft
C:
	*(*float64)(unsafe.Add(a, uint32(aE)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(aE))) = 25897596
	if uint64(base.I64_reinterpret_f64(aG)&9223372036854775807) <= 9218868437227405312 {
		goto em
	}
	gI = 0
en:
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = gI
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fT&1 != 0 {
		goto eo
	}
	fU = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = base.I32_extend16_s(fT)
	if cj < fU {
		goto ep
	}
	bh = cj >> 5
eq:
	fV = 2
	if bh <= fV {
		goto er
	}
	ck = bh
es:
	fW = 2
	fX = ck - fW
	fY = bh - fX
	if fY < fW {
		aF = fU
		goto s
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cj&2 != 0 {
		goto et
	}
	cl = h4
eu:
	fZ = cl + fX<<1
	if fZ == 25897046 {
		goto ev
	}
	f0 = 1
	bi = 0
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = bi + (cl + ck<<(uint(f0)%32))
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f1-4))))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+uint32(_consts[51]))))
	f4 = base.B2i32(f2 == f3)
	if f2 != f3 {
		aF = f4
		goto s
	}
	f5 = 2
	if uint32(f1-f5) < uint32(fZ+fY<<(uint(f0)%32)) {
		bi = bi + f5
		goto ew
	}
	aF = f4
s:
	*(*uint8)(unsafe.Add(a, uint32(aE)+32)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25897046
	m.G0 = i + 80
	f = aE
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25897046
	hX = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25837860
	m.StepsLeft = b - 1
	hY = Fn8750(m, i+16, c, 0)
	a = m.M
	b = m.StepsLeft
	goto el
d7:
	bf = hQ
	goto d8
d9:
	ch = fz
	goto ea
eb:
	ci = fD
	goto ec
ed:
	fF = 1
	fG = ci + ch<<(uint(fF)%32)
	bg = -4
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(fG+bg))))
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+uint32(_consts[52]))))
	if hS != hT {
		goto B
	}
	fH = bg + 2
	if uint32(fG+fH) < uint32(fE+fC<<(uint(fF)%32)) {
		bg = fH
		goto ex
	}
	goto ee
ef:
	fL = fD
	goto eg
eh:
	aD = hU
	goto ei
ej:
	fO = fN
	goto ek
em:
	gT = float64(-1.8014398509481984e+16)
	if base.F64_lt(aG, gT) != 0 {
		aH = gT
		goto R
	}
	if base.F64_gt(aG, float64(1.8014398509481984e+16)) == 0 {
		aH = aG
		goto R
	}
	aH = float64(1.8014398509481984e+16)
R:
	fS = base.F64_lt(aH, float64(0))
	if fS != 0 {
		goto ey
	}
	gU = aH
ez:
	gG = base.I64_trunc_sat_f64_s(base.F64_floor(gU))
	if fS != 0 {
		goto eA
	}
	gH = gG
eB:
	gI = gH
	goto en
ey:
	gU = base.F64_neg(aH)
	goto ez
eA:
	gH = 0 - gG
	goto eB
eo:
	aF = 0
	goto s
ep:
	bh = h3
	goto eq
er:
	ck = fV
	goto es
et:
	cl = H + -58
	goto eu
ev:
	aF = 1
	goto s
d1:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ct
	goto Q
dY:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	goto d5
dZ:
	ct = gJ
	goto d0
d3:
	gM = gL
	goto d4
dN:
	if base.I32_wrap_i64(gN) == 3 {
		goto eC
	}
	m.StepsLeft = b - 1
	ga = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		f = n
		goto a
	}
	h5 = m.G0
	J = h5 - 32
	m.G0 = J
	m.StepsLeft = b - 1
	K = Fn10231(m, ga, h, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	h6 = 256
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(h6)
	*(*int32)(unsafe.Add(a, uint32(K))) = 25896980
	gb = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gb < h7 {
		goto n
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if gc&1 != 0 {
		F = gb
		goto h
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = base.I32_extend16_s(gc)
	if cn&2 != 0 {
		goto eD
	}
	gd = h8
eE:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cn < 0 {
		goto eF
	}
	L = cn >> 5
eG:
	ge = L >> 31 & L
	N = gd + ge<<1
	gf = L - ge
	if L < gf {
		goto eH
	}
	gg = gf
eI:
	gh = 0
	if gh <= L {
		goto eJ
	}
	q = gh
eK:
	if base.B2i32(N == 25897040)|base.B2i32(q <= 0) != 0 {
		goto S
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if ia != 62 {
		goto D
	}
	if uint32(q) < 2 {
		goto S
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if ib != 62 {
		goto D
	}
	if q == 2 {
		goto T
	}
D:
	bk = base.B2i32(q == 3)
	if q <= 0 {
		goto eL
	}
	if N == 25896964 {
		goto eM
	}
	gi = 0
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if ic != 62 {
		F = gi
		goto h
	}
	if uint32(q) < 2 {
		goto eN
	}
	id = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if id != 62 {
		F = gi
		goto h
	}
	if q == 2 {
		F = bk
		goto h
	}
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	F = base.B2i32(ie == 62) & base.B2i32(q == 3)
h:
	ig = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = 25896964
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 25897040
	if F != 0 {
		goto U
	}
	if ig != l1 {
		goto eO
	}
U:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(gj)
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if gk&gj != 0 {
		goto E
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = base.I32_extend16_s(gk)
	if co < 0 {
		goto eP
	}
	O = co >> 5
eQ:
	if O <= 0 {
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if co&2 != 0 {
		goto eR
	}
	gl = ii
eS:
	bl = O>>31&O<<1 + gl
	if bl == 25896964 {
		goto o
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if ij != 62 {
		goto E
	}
	if uint32(O) < 2 {
		goto o
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+2)))
	if ik != 62 {
		goto E
	}
	if O == 2 {
		goto o
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+4)))
	if il == 62 {
		goto o
	}
E:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 25896964
n:
	m.G0 = J + 32
	f = K
	goto a
eC:
	m.StepsLeft = b - 1
	f8 = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if f8 == 0 {
		f = n
		goto a
	}
	m.StepsLeft = b - 1
	f9 = Fn10231(m, f8, h, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f9))) = 25897476
	f = f9
	goto a
eO:
	gm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if gm != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto n
T:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 25897040
	goto U
S:
	if q != 2 {
		goto D
	}
	goto T
eD:
	gd = H + -58
	goto eE
eF:
	L = h9
	goto eG
eH:
	gg = L
	goto eI
eJ:
	q = gg
	goto eK
eL:
	F = bk
	goto h
eM:
	F = bk
	goto h
eN:
	F = bk
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 25896964
	if O != 3 {
		goto n
	}
	im = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+17)) = uint8(im)
	goto n
eP:
	O = ih
	goto eQ
eR:
	gl = H + -58
	goto eS
eT:
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(gm)+120)) = uint8(in)
	goto n
dO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	f = n
	goto a
dP:
	gO = base.I64_extend_i32_u(gp)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if cp&1 != 0 {
		goto eU
	}
	cw = 1
eV:
	if 2 <= uint32(cp) {
		goto eW
	}
	cy = cw
eX:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = gq
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cy
	iq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gq < iq {
		goto r
	}
	gr = G + 24
	if cy == 0 {
		gt = gr
		goto dQ
	}
	gu = gr
	goto dR
eU:
	cw = gO
	goto eV
eW:
	bn = cp
	gP = cw
	cx = gO
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = cx * cx
	if bn&2 != 0 {
		goto eZ
	}
	gR = 1
e0:
	gS = gR * gP
	if 3 < uint32(bn) {
		bn = int32(uint32(bn) >> 1)
		gP = gS
		cx = gQ
		goto eY
	}
	cy = gS
	goto eX
eZ:
	gR = gQ
	goto e0
m:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 25896964
	if P != 3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = l2
	goto r
dS:
	P = is
	goto dT
dU:
	gw = H + -58
	goto dV
q:
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 25896888
	if U != 2 {
		f = bp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	f = bp
	goto a
dJ:
	U = ix
	goto dK
dL:
	gz = ft
	goto dM
}
func Fn10398(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, b1, h, i, fU, b2, fV, b3, fW, b4, fX, b5, b6, j, k int32
	var b7, l, n, fY, b8, fZ, b9, f0, ca, f1, cb, cc, o, p, cd, q int32
	var r, f2, ce, f3, cf, f4, cg, f5, ch, ci, s, t, cj, u, v, f6 int32
	var ck, f7, cl, f8, cm, f9, cn, co, w, x, cp, y, z, ga, cq, gb int32
	var cr, gc, cs, gd, ct, cu, A, B, cv, C, D, ge, cw, gf, cx, gg int32
	var cy, gh, cz, cA, E, F, cB, G, H, gi, cC, gj, cD, gk, cE, gl int32
	var cF, cG, I, J, cH, K, L, gm, cI, gn, cJ, gp, cK, gq, cL, cM int32
	var N, O, cN, P, Q, gr, cO, gs, cP, gt, cQ, gu, cR, cS, R, S int32
	var cT, T, U, gv, cU, gw, cV, gx, cW, gy, cX, cY, V, W, cZ, X int32
	var Y, gz, c0, gA, c1, gB, c2, gC, c3, c4, Z, aa, c5, ab, ac, gD int32
	var c6, gE, c7, gF, c8, gG, c9, da, ad, ae, db, af, ag, gH, dc, gI int32
	var dd, gJ, de, gK, df, dg, ah, ai, dh, aj, ak, gL, di, gM, dj, gN int32
	var dk, gO, dl, dm, al, am, dn, an, ao, gP, do, gQ, dp, gR, dq, gS int32
	var dr, ds, ap, aq, dt, ar, as, gT, du, gU, dv, gV, dw, gW, dx, dy int32
	var at, au, dz, av, aw, gX, dA, gY, dB, gZ, dC, g0, dD, dE, ax, ay int32
	var dF, az, aA, g1, dG, g2, dH, g3, dI, g4, dJ, dK, aB, aC, dL, aD int32
	var aE, g5, dM, g6, dN, g7, dO, g8, dP, dQ, aF, aG, dR, aH, aI, g9 int32
	var dS, ha, dT, hb, dU, hc, dV, dW, aJ, aK, dX, aL, aM, hd, dY, he int32
	var dZ, hf, d0, hg, d1, d2, aN, aO, d3, aP, aQ, hh, d4, hi, d5, hj int32
	var d6, hk, d7, d8, aR, aS, d9, aT, aU, hl, ea, hm, eb, hn, ec, ho int32
	var ed, ee, aV, aW, ef, aX, aY, hp, eg, hq, eh, hr, ei, hs, ej, ek int32
	var aZ, a0, el, a1, a2, ht, em, hu, en, hv, eo, hw, ep, eq, a3, a4 int32
	var er, a5, a6, hx, es, hy, et, hz, eu, hA, ev, ew, a7, a8, ex, a9 int32
	var ba, hB, ey, hC, ez, hD, eA, hE, eB, eC, bb, bc, eD, bd, be, hF int32
	var eE, hG, eF, hH, eG, hI, eH, eI, bf, bg, eJ, bh, bi, hJ, eK, hK int32
	var eL, hL, eM, hM, eN, eO, bj, bk, eP, bl, bm, hN, eQ, hO, eR, hP int32
	var eS, hQ, eT, eU, bn, bo, eV, bp, bq, hR, eW, hS, eX, hT, eY, hU int32
	var eZ, e0, br, bs, e1, bt, bu, hV, e2, hW, e3, hX, e4, hY, e5, e6 int32
	var bv, bw, e7, bx, by, hZ, e8, h0, e9, h1, fa, h2, fb, fc, bz, bA int32
	var fd, bB, bC, h3, fe, h4, ff, h5, fg, h6, fh, fi, bD, bE, fj, bF int32
	var bG, h7, fk, h8, fl, h9, fm, ia, fn, fo, fp, fq, fr, bH, ib, c int32
	var bI, fs, bJ, ft, ic, fu, fv, fw, bK, id, d, bL, fx, bM, fy, ie int32
	var e, fz, fA, fB, bN, ig, bO, bP, fC, bQ, bR, ih, fD, ii, fE, ij int32
	var fF, ik, fG, fH, il, bS, fI, im, bT, fJ, fK, fL, bU, in, bV, bW int32
	var fM, bX, bY, io, fN, ip, fO, iq, fP, ir, fQ, fR, is, bZ, fS, it int32
	var b0 int32
	var fT int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
	} else {
		g = f - 4
		b1 = *(*int32)(unsafe.Add(a, uint32(g)))
		if b1 != 0 {
			h = b1 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				i = h + f
				*(*int32)(unsafe.Add(a, uint32(i+-64))) = 25837860
				fU = int32(*(*uint8)(unsafe.Add(a, uint32(i-60))))
				if fU&4 == 0 {
				} else {
					b2 = i - 48
					fV = *(*int32)(unsafe.Add(a, uint32(b2)))
					b3 = fV - 4
					fW = *(*int32)(unsafe.Add(a, uint32(b3)))
					b4 = fW - 1
					*(*int32)(unsafe.Add(a, uint32(b3))) = b4
					if b4 != 0 {
					} else {
						fX = *(*int32)(unsafe.Add(a, uint32(b2)))
						b5 = fX - 4
						if b5 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, b5)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				b6 = h + -64
				if b6 != 0 {
					h = b6
					continue
				}
				break
				break
			}
		} else {
		}
		if g == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
	} else {
		k = j - 4
		b7 = *(*int32)(unsafe.Add(a, uint32(k)))
		if b7 != 0 {
			l = b7 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				n = l + j
				*(*int32)(unsafe.Add(a, uint32(n+-64))) = 25837860
				fY = int32(*(*uint8)(unsafe.Add(a, uint32(n-60))))
				if fY&4 == 0 {
				} else {
					b8 = n - 48
					fZ = *(*int32)(unsafe.Add(a, uint32(b8)))
					b9 = fZ - 4
					f0 = *(*int32)(unsafe.Add(a, uint32(b9)))
					ca = f0 - 1
					*(*int32)(unsafe.Add(a, uint32(b9))) = ca
					if ca != 0 {
					} else {
						f1 = *(*int32)(unsafe.Add(a, uint32(b8)))
						cb = f1 - 4
						if cb == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cb)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cc = l + -64
				if cc != 0 {
					l = cc
					continue
				}
				break
				break
			}
		} else {
		}
		if k == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
	} else {
		p = o - 4
		cd = *(*int32)(unsafe.Add(a, uint32(p)))
		if cd != 0 {
			q = cd << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				r = q + o
				*(*int32)(unsafe.Add(a, uint32(r+-64))) = 25837860
				f2 = int32(*(*uint8)(unsafe.Add(a, uint32(r-60))))
				if f2&4 == 0 {
				} else {
					ce = r - 48
					f3 = *(*int32)(unsafe.Add(a, uint32(ce)))
					cf = f3 - 4
					f4 = *(*int32)(unsafe.Add(a, uint32(cf)))
					cg = f4 - 1
					*(*int32)(unsafe.Add(a, uint32(cf))) = cg
					if cg != 0 {
					} else {
						f5 = *(*int32)(unsafe.Add(a, uint32(ce)))
						ch = f5 - 4
						if ch == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ch)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				ci = q + -64
				if ci != 0 {
					q = ci
					continue
				}
				break
				break
			}
		} else {
		}
		if p == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, p)
			a = m.M
			b = m.StepsLeft
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
	} else {
		t = s - 4
		cj = *(*int32)(unsafe.Add(a, uint32(t)))
		if cj != 0 {
			u = cj << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				v = u + s
				*(*int32)(unsafe.Add(a, uint32(v+-64))) = 25837860
				f6 = int32(*(*uint8)(unsafe.Add(a, uint32(v-60))))
				if f6&4 == 0 {
				} else {
					ck = v - 48
					f7 = *(*int32)(unsafe.Add(a, uint32(ck)))
					cl = f7 - 4
					f8 = *(*int32)(unsafe.Add(a, uint32(cl)))
					cm = f8 - 1
					*(*int32)(unsafe.Add(a, uint32(cl))) = cm
					if cm != 0 {
					} else {
						f9 = *(*int32)(unsafe.Add(a, uint32(ck)))
						cn = f9 - 4
						if cn == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cn)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				co = u + -64
				if co != 0 {
					u = co
					continue
				}
				break
				break
			}
		} else {
		}
		if t == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, t)
			a = m.M
			b = m.StepsLeft
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == 0 {
	} else {
		x = w - 4
		cp = *(*int32)(unsafe.Add(a, uint32(x)))
		if cp != 0 {
			y = cp << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				z = y + w
				*(*int32)(unsafe.Add(a, uint32(z+-64))) = 25837860
				ga = int32(*(*uint8)(unsafe.Add(a, uint32(z-60))))
				if ga&4 == 0 {
				} else {
					cq = z - 48
					gb = *(*int32)(unsafe.Add(a, uint32(cq)))
					cr = gb - 4
					gc = *(*int32)(unsafe.Add(a, uint32(cr)))
					cs = gc - 1
					*(*int32)(unsafe.Add(a, uint32(cr))) = cs
					if cs != 0 {
					} else {
						gd = *(*int32)(unsafe.Add(a, uint32(cq)))
						ct = gd - 4
						if ct == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ct)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cu = y + -64
				if cu != 0 {
					y = cu
					continue
				}
				break
				break
			}
		} else {
		}
		if x == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, x)
			a = m.M
			b = m.StepsLeft
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
	} else {
		B = A - 4
		cv = *(*int32)(unsafe.Add(a, uint32(B)))
		if cv != 0 {
			C = cv << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				D = C + A
				*(*int32)(unsafe.Add(a, uint32(D+-64))) = 25837860
				ge = int32(*(*uint8)(unsafe.Add(a, uint32(D-60))))
				if ge&4 == 0 {
				} else {
					cw = D - 48
					gf = *(*int32)(unsafe.Add(a, uint32(cw)))
					cx = gf - 4
					gg = *(*int32)(unsafe.Add(a, uint32(cx)))
					cy = gg - 1
					*(*int32)(unsafe.Add(a, uint32(cx))) = cy
					if cy != 0 {
					} else {
						gh = *(*int32)(unsafe.Add(a, uint32(cw)))
						cz = gh - 4
						if cz == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cz)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cA = C + -64
				if cA != 0 {
					C = cA
					continue
				}
				break
				break
			}
		} else {
		}
		if B == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, B)
			a = m.M
			b = m.StepsLeft
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if E == 0 {
	} else {
		F = E - 4
		cB = *(*int32)(unsafe.Add(a, uint32(F)))
		if cB != 0 {
			G = cB << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				H = G + E
				*(*int32)(unsafe.Add(a, uint32(H+-64))) = 25837860
				gi = int32(*(*uint8)(unsafe.Add(a, uint32(H-60))))
				if gi&4 == 0 {
				} else {
					cC = H - 48
					gj = *(*int32)(unsafe.Add(a, uint32(cC)))
					cD = gj - 4
					gk = *(*int32)(unsafe.Add(a, uint32(cD)))
					cE = gk - 1
					*(*int32)(unsafe.Add(a, uint32(cD))) = cE
					if cE != 0 {
					} else {
						gl = *(*int32)(unsafe.Add(a, uint32(cC)))
						cF = gl - 4
						if cF == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cF)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cG = G + -64
				if cG != 0 {
					G = cG
					continue
				}
				break
				break
			}
		} else {
		}
		if F == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, F)
			a = m.M
			b = m.StepsLeft
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if I == 0 {
	} else {
		J = I - 4
		cH = *(*int32)(unsafe.Add(a, uint32(J)))
		if cH != 0 {
			K = cH << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				L = K + I
				*(*int32)(unsafe.Add(a, uint32(L+-64))) = 25837860
				gm = int32(*(*uint8)(unsafe.Add(a, uint32(L-60))))
				if gm&4 == 0 {
				} else {
					cI = L - 48
					gn = *(*int32)(unsafe.Add(a, uint32(cI)))
					cJ = gn - 4
					gp = *(*int32)(unsafe.Add(a, uint32(cJ)))
					cK = gp - 1
					*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
					if cK != 0 {
					} else {
						gq = *(*int32)(unsafe.Add(a, uint32(cI)))
						cL = gq - 4
						if cL == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cL)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cM = K + -64
				if cM != 0 {
					K = cM
					continue
				}
				break
				break
			}
		} else {
		}
		if J == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, J)
			a = m.M
			b = m.StepsLeft
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if N == 0 {
	} else {
		O = N - 4
		cN = *(*int32)(unsafe.Add(a, uint32(O)))
		if cN != 0 {
			P = cN << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Q = P + N
				*(*int32)(unsafe.Add(a, uint32(Q+-64))) = 25837860
				gr = int32(*(*uint8)(unsafe.Add(a, uint32(Q-60))))
				if gr&4 == 0 {
				} else {
					cO = Q - 48
					gs = *(*int32)(unsafe.Add(a, uint32(cO)))
					cP = gs - 4
					gt = *(*int32)(unsafe.Add(a, uint32(cP)))
					cQ = gt - 1
					*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
					if cQ != 0 {
					} else {
						gu = *(*int32)(unsafe.Add(a, uint32(cO)))
						cR = gu - 4
						if cR == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cR)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cS = P + -64
				if cS != 0 {
					P = cS
					continue
				}
				break
				break
			}
		} else {
		}
		if O == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, O)
			a = m.M
			b = m.StepsLeft
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R == 0 {
	} else {
		S = R - 4
		cT = *(*int32)(unsafe.Add(a, uint32(S)))
		if cT != 0 {
			T = cT << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				U = T + R
				*(*int32)(unsafe.Add(a, uint32(U+-64))) = 25837860
				gv = int32(*(*uint8)(unsafe.Add(a, uint32(U-60))))
				if gv&4 == 0 {
				} else {
					cU = U - 48
					gw = *(*int32)(unsafe.Add(a, uint32(cU)))
					cV = gw - 4
					gx = *(*int32)(unsafe.Add(a, uint32(cV)))
					cW = gx - 1
					*(*int32)(unsafe.Add(a, uint32(cV))) = cW
					if cW != 0 {
					} else {
						gy = *(*int32)(unsafe.Add(a, uint32(cU)))
						cX = gy - 4
						if cX == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, cX)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				cY = T + -64
				if cY != 0 {
					T = cY
					continue
				}
				break
				break
			}
		} else {
		}
		if S == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, S)
			a = m.M
			b = m.StepsLeft
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == 0 {
	} else {
		W = V - 4
		cZ = *(*int32)(unsafe.Add(a, uint32(W)))
		if cZ != 0 {
			X = cZ << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Y = X + V
				*(*int32)(unsafe.Add(a, uint32(Y+-64))) = 25837860
				gz = int32(*(*uint8)(unsafe.Add(a, uint32(Y-60))))
				if gz&4 == 0 {
				} else {
					c0 = Y - 48
					gA = *(*int32)(unsafe.Add(a, uint32(c0)))
					c1 = gA - 4
					gB = *(*int32)(unsafe.Add(a, uint32(c1)))
					c2 = gB - 1
					*(*int32)(unsafe.Add(a, uint32(c1))) = c2
					if c2 != 0 {
					} else {
						gC = *(*int32)(unsafe.Add(a, uint32(c0)))
						c3 = gC - 4
						if c3 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, c3)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				c4 = X + -64
				if c4 != 0 {
					X = c4
					continue
				}
				break
				break
			}
		} else {
		}
		if W == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, W)
			a = m.M
			b = m.StepsLeft
		}
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Z == 0 {
	} else {
		aa = Z - 4
		c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
		if c5 != 0 {
			ab = c5 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ac = ab + Z
				*(*int32)(unsafe.Add(a, uint32(ac+-64))) = 25837860
				gD = int32(*(*uint8)(unsafe.Add(a, uint32(ac-60))))
				if gD&4 == 0 {
				} else {
					c6 = ac - 48
					gE = *(*int32)(unsafe.Add(a, uint32(c6)))
					c7 = gE - 4
					gF = *(*int32)(unsafe.Add(a, uint32(c7)))
					c8 = gF - 1
					*(*int32)(unsafe.Add(a, uint32(c7))) = c8
					if c8 != 0 {
					} else {
						gG = *(*int32)(unsafe.Add(a, uint32(c6)))
						c9 = gG - 4
						if c9 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, c9)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				da = ab + -64
				if da != 0 {
					ab = da
					continue
				}
				break
				break
			}
		} else {
		}
		if aa == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aa)
			a = m.M
			b = m.StepsLeft
		}
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ad == 0 {
	} else {
		ae = ad - 4
		db = *(*int32)(unsafe.Add(a, uint32(ae)))
		if db != 0 {
			af = db << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ag = af + ad
				*(*int32)(unsafe.Add(a, uint32(ag+-64))) = 25837860
				gH = int32(*(*uint8)(unsafe.Add(a, uint32(ag-60))))
				if gH&4 == 0 {
				} else {
					dc = ag - 48
					gI = *(*int32)(unsafe.Add(a, uint32(dc)))
					dd = gI - 4
					gJ = *(*int32)(unsafe.Add(a, uint32(dd)))
					de = gJ - 1
					*(*int32)(unsafe.Add(a, uint32(dd))) = de
					if de != 0 {
					} else {
						gK = *(*int32)(unsafe.Add(a, uint32(dc)))
						df = gK - 4
						if df == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, df)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dg = af + -64
				if dg != 0 {
					af = dg
					continue
				}
				break
				break
			}
		} else {
		}
		if ae == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ae)
			a = m.M
			b = m.StepsLeft
		}
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ah == 0 {
	} else {
		ai = ah - 4
		dh = *(*int32)(unsafe.Add(a, uint32(ai)))
		if dh != 0 {
			aj = dh << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ak = aj + ah
				*(*int32)(unsafe.Add(a, uint32(ak+-64))) = 25837860
				gL = int32(*(*uint8)(unsafe.Add(a, uint32(ak-60))))
				if gL&4 == 0 {
				} else {
					di = ak - 48
					gM = *(*int32)(unsafe.Add(a, uint32(di)))
					dj = gM - 4
					gN = *(*int32)(unsafe.Add(a, uint32(dj)))
					dk = gN - 1
					*(*int32)(unsafe.Add(a, uint32(dj))) = dk
					if dk != 0 {
					} else {
						gO = *(*int32)(unsafe.Add(a, uint32(di)))
						dl = gO - 4
						if dl == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dl)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dm = aj + -64
				if dm != 0 {
					aj = dm
					continue
				}
				break
				break
			}
		} else {
		}
		if ai == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ai)
			a = m.M
			b = m.StepsLeft
		}
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if al == 0 {
	} else {
		am = al - 4
		dn = *(*int32)(unsafe.Add(a, uint32(am)))
		if dn != 0 {
			an = dn << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ao = an + al
				*(*int32)(unsafe.Add(a, uint32(ao+-64))) = 25837860
				gP = int32(*(*uint8)(unsafe.Add(a, uint32(ao-60))))
				if gP&4 == 0 {
				} else {
					do = ao - 48
					gQ = *(*int32)(unsafe.Add(a, uint32(do)))
					dp = gQ - 4
					gR = *(*int32)(unsafe.Add(a, uint32(dp)))
					dq = gR - 1
					*(*int32)(unsafe.Add(a, uint32(dp))) = dq
					if dq != 0 {
					} else {
						gS = *(*int32)(unsafe.Add(a, uint32(do)))
						dr = gS - 4
						if dr == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dr)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				ds = an + -64
				if ds != 0 {
					an = ds
					continue
				}
				break
				break
			}
		} else {
		}
		if am == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, am)
			a = m.M
			b = m.StepsLeft
		}
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ap == 0 {
	} else {
		aq = ap - 4
		dt = *(*int32)(unsafe.Add(a, uint32(aq)))
		if dt != 0 {
			ar = dt << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				as = ar + ap
				*(*int32)(unsafe.Add(a, uint32(as+-64))) = 25837860
				gT = int32(*(*uint8)(unsafe.Add(a, uint32(as-60))))
				if gT&4 == 0 {
				} else {
					du = as - 48
					gU = *(*int32)(unsafe.Add(a, uint32(du)))
					dv = gU - 4
					gV = *(*int32)(unsafe.Add(a, uint32(dv)))
					dw = gV - 1
					*(*int32)(unsafe.Add(a, uint32(dv))) = dw
					if dw != 0 {
					} else {
						gW = *(*int32)(unsafe.Add(a, uint32(du)))
						dx = gW - 4
						if dx == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dx)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dy = ar + -64
				if dy != 0 {
					ar = dy
					continue
				}
				break
				break
			}
		} else {
		}
		if aq == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aq)
			a = m.M
			b = m.StepsLeft
		}
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if at == 0 {
	} else {
		au = at - 4
		dz = *(*int32)(unsafe.Add(a, uint32(au)))
		if dz != 0 {
			av = dz << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aw = av + at
				*(*int32)(unsafe.Add(a, uint32(aw+-64))) = 25837860
				gX = int32(*(*uint8)(unsafe.Add(a, uint32(aw-60))))
				if gX&4 == 0 {
				} else {
					dA = aw - 48
					gY = *(*int32)(unsafe.Add(a, uint32(dA)))
					dB = gY - 4
					gZ = *(*int32)(unsafe.Add(a, uint32(dB)))
					dC = gZ - 1
					*(*int32)(unsafe.Add(a, uint32(dB))) = dC
					if dC != 0 {
					} else {
						g0 = *(*int32)(unsafe.Add(a, uint32(dA)))
						dD = g0 - 4
						if dD == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dD)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dE = av + -64
				if dE != 0 {
					av = dE
					continue
				}
				break
				break
			}
		} else {
		}
		if au == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, au)
			a = m.M
			b = m.StepsLeft
		}
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ax == 0 {
	} else {
		ay = ax - 4
		dF = *(*int32)(unsafe.Add(a, uint32(ay)))
		if dF != 0 {
			az = dF << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aA = az + ax
				*(*int32)(unsafe.Add(a, uint32(aA+-64))) = 25837860
				g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
				if g1&4 == 0 {
				} else {
					dG = aA - 48
					g2 = *(*int32)(unsafe.Add(a, uint32(dG)))
					dH = g2 - 4
					g3 = *(*int32)(unsafe.Add(a, uint32(dH)))
					dI = g3 - 1
					*(*int32)(unsafe.Add(a, uint32(dH))) = dI
					if dI != 0 {
					} else {
						g4 = *(*int32)(unsafe.Add(a, uint32(dG)))
						dJ = g4 - 4
						if dJ == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dJ)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dK = az + -64
				if dK != 0 {
					az = dK
					continue
				}
				break
				break
			}
		} else {
		}
		if ay == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ay)
			a = m.M
			b = m.StepsLeft
		}
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if aB == 0 {
	} else {
		aC = aB - 4
		dL = *(*int32)(unsafe.Add(a, uint32(aC)))
		if dL != 0 {
			aD = dL << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aE = aD + aB
				*(*int32)(unsafe.Add(a, uint32(aE+-64))) = 25837860
				g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE-60))))
				if g5&4 == 0 {
				} else {
					dM = aE - 48
					g6 = *(*int32)(unsafe.Add(a, uint32(dM)))
					dN = g6 - 4
					g7 = *(*int32)(unsafe.Add(a, uint32(dN)))
					dO = g7 - 1
					*(*int32)(unsafe.Add(a, uint32(dN))) = dO
					if dO != 0 {
					} else {
						g8 = *(*int32)(unsafe.Add(a, uint32(dM)))
						dP = g8 - 4
						if dP == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dP)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dQ = aD + -64
				if dQ != 0 {
					aD = dQ
					continue
				}
				break
				break
			}
		} else {
		}
		if aC == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aC)
			a = m.M
			b = m.StepsLeft
		}
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aF == 0 {
	} else {
		aG = aF - 4
		dR = *(*int32)(unsafe.Add(a, uint32(aG)))
		if dR != 0 {
			aH = dR << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aI = aH + aF
				*(*int32)(unsafe.Add(a, uint32(aI+-64))) = 25837860
				g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aI-60))))
				if g9&4 == 0 {
				} else {
					dS = aI - 48
					ha = *(*int32)(unsafe.Add(a, uint32(dS)))
					dT = ha - 4
					hb = *(*int32)(unsafe.Add(a, uint32(dT)))
					dU = hb - 1
					*(*int32)(unsafe.Add(a, uint32(dT))) = dU
					if dU != 0 {
					} else {
						hc = *(*int32)(unsafe.Add(a, uint32(dS)))
						dV = hc - 4
						if dV == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, dV)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				dW = aH + -64
				if dW != 0 {
					aH = dW
					continue
				}
				break
				break
			}
		} else {
		}
		if aG == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aG)
			a = m.M
			b = m.StepsLeft
		}
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if aJ == 0 {
	} else {
		aK = aJ - 4
		dX = *(*int32)(unsafe.Add(a, uint32(aK)))
		if dX != 0 {
			aL = dX << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aM = aL + aJ
				*(*int32)(unsafe.Add(a, uint32(aM+-64))) = 25837860
				hd = int32(*(*uint8)(unsafe.Add(a, uint32(aM-60))))
				if hd&4 == 0 {
				} else {
					dY = aM - 48
					he = *(*int32)(unsafe.Add(a, uint32(dY)))
					dZ = he - 4
					hf = *(*int32)(unsafe.Add(a, uint32(dZ)))
					d0 = hf - 1
					*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
					if d0 != 0 {
					} else {
						hg = *(*int32)(unsafe.Add(a, uint32(dY)))
						d1 = hg - 4
						if d1 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, d1)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				d2 = aL + -64
				if d2 != 0 {
					aL = d2
					continue
				}
				break
				break
			}
		} else {
		}
		if aK == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aK)
			a = m.M
			b = m.StepsLeft
		}
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if aN == 0 {
	} else {
		aO = aN - 4
		d3 = *(*int32)(unsafe.Add(a, uint32(aO)))
		if d3 != 0 {
			aP = d3 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aQ = aP + aN
				*(*int32)(unsafe.Add(a, uint32(aQ+-64))) = 25837860
				hh = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-60))))
				if hh&4 == 0 {
				} else {
					d4 = aQ - 48
					hi = *(*int32)(unsafe.Add(a, uint32(d4)))
					d5 = hi - 4
					hj = *(*int32)(unsafe.Add(a, uint32(d5)))
					d6 = hj - 1
					*(*int32)(unsafe.Add(a, uint32(d5))) = d6
					if d6 != 0 {
					} else {
						hk = *(*int32)(unsafe.Add(a, uint32(d4)))
						d7 = hk - 4
						if d7 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, d7)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				d8 = aP + -64
				if d8 != 0 {
					aP = d8
					continue
				}
				break
				break
			}
		} else {
		}
		if aO == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aO)
			a = m.M
			b = m.StepsLeft
		}
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aR == 0 {
	} else {
		aS = aR - 4
		d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
		if d9 != 0 {
			aT = d9 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aU = aT + aR
				*(*int32)(unsafe.Add(a, uint32(aU+-64))) = 25837860
				hl = int32(*(*uint8)(unsafe.Add(a, uint32(aU-60))))
				if hl&4 == 0 {
				} else {
					ea = aU - 48
					hm = *(*int32)(unsafe.Add(a, uint32(ea)))
					eb = hm - 4
					hn = *(*int32)(unsafe.Add(a, uint32(eb)))
					ec = hn - 1
					*(*int32)(unsafe.Add(a, uint32(eb))) = ec
					if ec != 0 {
					} else {
						ho = *(*int32)(unsafe.Add(a, uint32(ea)))
						ed = ho - 4
						if ed == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ed)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				ee = aT + -64
				if ee != 0 {
					aT = ee
					continue
				}
				break
				break
			}
		} else {
		}
		if aS == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aS)
			a = m.M
			b = m.StepsLeft
		}
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if aV == 0 {
	} else {
		aW = aV - 4
		ef = *(*int32)(unsafe.Add(a, uint32(aW)))
		if ef != 0 {
			aX = ef << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aY = aX + aV
				*(*int32)(unsafe.Add(a, uint32(aY+-64))) = 25837860
				hp = int32(*(*uint8)(unsafe.Add(a, uint32(aY-60))))
				if hp&4 == 0 {
				} else {
					eg = aY - 48
					hq = *(*int32)(unsafe.Add(a, uint32(eg)))
					eh = hq - 4
					hr = *(*int32)(unsafe.Add(a, uint32(eh)))
					ei = hr - 1
					*(*int32)(unsafe.Add(a, uint32(eh))) = ei
					if ei != 0 {
					} else {
						hs = *(*int32)(unsafe.Add(a, uint32(eg)))
						ej = hs - 4
						if ej == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ej)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				ek = aX + -64
				if ek != 0 {
					aX = ek
					continue
				}
				break
				break
			}
		} else {
		}
		if aW == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, aW)
			a = m.M
			b = m.StepsLeft
		}
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if aZ == 0 {
	} else {
		a0 = aZ - 4
		el = *(*int32)(unsafe.Add(a, uint32(a0)))
		if el != 0 {
			a1 = el << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				a2 = a1 + aZ
				*(*int32)(unsafe.Add(a, uint32(a2+-64))) = 25837860
				ht = int32(*(*uint8)(unsafe.Add(a, uint32(a2-60))))
				if ht&4 == 0 {
				} else {
					em = a2 - 48
					hu = *(*int32)(unsafe.Add(a, uint32(em)))
					en = hu - 4
					hv = *(*int32)(unsafe.Add(a, uint32(en)))
					eo = hv - 1
					*(*int32)(unsafe.Add(a, uint32(en))) = eo
					if eo != 0 {
					} else {
						hw = *(*int32)(unsafe.Add(a, uint32(em)))
						ep = hw - 4
						if ep == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ep)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				eq = a1 + -64
				if eq != 0 {
					a1 = eq
					continue
				}
				break
				break
			}
		} else {
		}
		if a0 == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, a0)
			a = m.M
			b = m.StepsLeft
		}
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if a3 == 0 {
	} else {
		a4 = a3 - 4
		er = *(*int32)(unsafe.Add(a, uint32(a4)))
		if er != 0 {
			a5 = er << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				a6 = a5 + a3
				*(*int32)(unsafe.Add(a, uint32(a6+-64))) = 25837860
				hx = int32(*(*uint8)(unsafe.Add(a, uint32(a6-60))))
				if hx&4 == 0 {
				} else {
					es = a6 - 48
					hy = *(*int32)(unsafe.Add(a, uint32(es)))
					et = hy - 4
					hz = *(*int32)(unsafe.Add(a, uint32(et)))
					eu = hz - 1
					*(*int32)(unsafe.Add(a, uint32(et))) = eu
					if eu != 0 {
					} else {
						hA = *(*int32)(unsafe.Add(a, uint32(es)))
						ev = hA - 4
						if ev == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, ev)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				ew = a5 + -64
				if ew != 0 {
					a5 = ew
					continue
				}
				break
				break
			}
		} else {
		}
		if a4 == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, a4)
			a = m.M
			b = m.StepsLeft
		}
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if a7 == 0 {
	} else {
		a8 = a7 - 4
		ex = *(*int32)(unsafe.Add(a, uint32(a8)))
		if ex != 0 {
			a9 = ex << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ba = a9 + a7
				*(*int32)(unsafe.Add(a, uint32(ba+-64))) = 25837860
				hB = int32(*(*uint8)(unsafe.Add(a, uint32(ba-60))))
				if hB&4 == 0 {
				} else {
					ey = ba - 48
					hC = *(*int32)(unsafe.Add(a, uint32(ey)))
					ez = hC - 4
					hD = *(*int32)(unsafe.Add(a, uint32(ez)))
					eA = hD - 1
					*(*int32)(unsafe.Add(a, uint32(ez))) = eA
					if eA != 0 {
					} else {
						hE = *(*int32)(unsafe.Add(a, uint32(ey)))
						eB = hE - 4
						if eB == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, eB)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				eC = a9 + -64
				if eC != 0 {
					a9 = eC
					continue
				}
				break
				break
			}
		} else {
		}
		if a8 == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, a8)
			a = m.M
			b = m.StepsLeft
		}
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if bb == 0 {
	} else {
		bc = bb - 4
		eD = *(*int32)(unsafe.Add(a, uint32(bc)))
		if eD != 0 {
			bd = eD << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				be = bd + bb
				*(*int32)(unsafe.Add(a, uint32(be+-64))) = 25837860
				hF = int32(*(*uint8)(unsafe.Add(a, uint32(be-60))))
				if hF&4 == 0 {
				} else {
					eE = be - 48
					hG = *(*int32)(unsafe.Add(a, uint32(eE)))
					eF = hG - 4
					hH = *(*int32)(unsafe.Add(a, uint32(eF)))
					eG = hH - 1
					*(*int32)(unsafe.Add(a, uint32(eF))) = eG
					if eG != 0 {
					} else {
						hI = *(*int32)(unsafe.Add(a, uint32(eE)))
						eH = hI - 4
						if eH == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, eH)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				eI = bd + -64
				if eI != 0 {
					bd = eI
					continue
				}
				break
				break
			}
		} else {
		}
		if bc == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bc)
			a = m.M
			b = m.StepsLeft
		}
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if bf == 0 {
	} else {
		bg = bf - 4
		eJ = *(*int32)(unsafe.Add(a, uint32(bg)))
		if eJ != 0 {
			bh = eJ << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bi = bh + bf
				*(*int32)(unsafe.Add(a, uint32(bi+-64))) = 25837860
				hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bi-60))))
				if hJ&4 == 0 {
				} else {
					eK = bi - 48
					hK = *(*int32)(unsafe.Add(a, uint32(eK)))
					eL = hK - 4
					hL = *(*int32)(unsafe.Add(a, uint32(eL)))
					eM = hL - 1
					*(*int32)(unsafe.Add(a, uint32(eL))) = eM
					if eM != 0 {
					} else {
						hM = *(*int32)(unsafe.Add(a, uint32(eK)))
						eN = hM - 4
						if eN == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, eN)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				eO = bh + -64
				if eO != 0 {
					bh = eO
					continue
				}
				break
				break
			}
		} else {
		}
		if bg == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bg)
			a = m.M
			b = m.StepsLeft
		}
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if bj == 0 {
	} else {
		bk = bj - 4
		eP = *(*int32)(unsafe.Add(a, uint32(bk)))
		if eP != 0 {
			bl = eP << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bm = bl + bj
				*(*int32)(unsafe.Add(a, uint32(bm+-64))) = 25837860
				hN = int32(*(*uint8)(unsafe.Add(a, uint32(bm-60))))
				if hN&4 == 0 {
				} else {
					eQ = bm - 48
					hO = *(*int32)(unsafe.Add(a, uint32(eQ)))
					eR = hO - 4
					hP = *(*int32)(unsafe.Add(a, uint32(eR)))
					eS = hP - 1
					*(*int32)(unsafe.Add(a, uint32(eR))) = eS
					if eS != 0 {
					} else {
						hQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
						eT = hQ - 4
						if eT == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, eT)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				eU = bl + -64
				if eU != 0 {
					bl = eU
					continue
				}
				break
				break
			}
		} else {
		}
		if bk == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bk)
			a = m.M
			b = m.StepsLeft
		}
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if bn == 0 {
	} else {
		bo = bn - 4
		eV = *(*int32)(unsafe.Add(a, uint32(bo)))
		if eV != 0 {
			bp = eV << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bq = bp + bn
				*(*int32)(unsafe.Add(a, uint32(bq+-64))) = 25837860
				hR = int32(*(*uint8)(unsafe.Add(a, uint32(bq-60))))
				if hR&4 == 0 {
				} else {
					eW = bq - 48
					hS = *(*int32)(unsafe.Add(a, uint32(eW)))
					eX = hS - 4
					hT = *(*int32)(unsafe.Add(a, uint32(eX)))
					eY = hT - 1
					*(*int32)(unsafe.Add(a, uint32(eX))) = eY
					if eY != 0 {
					} else {
						hU = *(*int32)(unsafe.Add(a, uint32(eW)))
						eZ = hU - 4
						if eZ == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, eZ)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				e0 = bp + -64
				if e0 != 0 {
					bp = e0
					continue
				}
				break
				break
			}
		} else {
		}
		if bo == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bo)
			a = m.M
			b = m.StepsLeft
		}
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if br == 0 {
	} else {
		bs = br - 4
		e1 = *(*int32)(unsafe.Add(a, uint32(bs)))
		if e1 != 0 {
			bt = e1 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bu = bt + br
				*(*int32)(unsafe.Add(a, uint32(bu+-64))) = 25837860
				hV = int32(*(*uint8)(unsafe.Add(a, uint32(bu-60))))
				if hV&4 == 0 {
				} else {
					e2 = bu - 48
					hW = *(*int32)(unsafe.Add(a, uint32(e2)))
					e3 = hW - 4
					hX = *(*int32)(unsafe.Add(a, uint32(e3)))
					e4 = hX - 1
					*(*int32)(unsafe.Add(a, uint32(e3))) = e4
					if e4 != 0 {
					} else {
						hY = *(*int32)(unsafe.Add(a, uint32(e2)))
						e5 = hY - 4
						if e5 == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, e5)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				e6 = bt + -64
				if e6 != 0 {
					bt = e6
					continue
				}
				break
				break
			}
		} else {
		}
		if bs == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bs)
			a = m.M
			b = m.StepsLeft
		}
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if bv == 0 {
	} else {
		bw = bv - 4
		e7 = *(*int32)(unsafe.Add(a, uint32(bw)))
		if e7 != 0 {
			bx = e7 << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				by = bx + bv
				*(*int32)(unsafe.Add(a, uint32(by+-64))) = 25837860
				hZ = int32(*(*uint8)(unsafe.Add(a, uint32(by-60))))
				if hZ&4 == 0 {
				} else {
					e8 = by - 48
					h0 = *(*int32)(unsafe.Add(a, uint32(e8)))
					e9 = h0 - 4
					h1 = *(*int32)(unsafe.Add(a, uint32(e9)))
					fa = h1 - 1
					*(*int32)(unsafe.Add(a, uint32(e9))) = fa
					if fa != 0 {
					} else {
						h2 = *(*int32)(unsafe.Add(a, uint32(e8)))
						fb = h2 - 4
						if fb == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, fb)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				fc = bx + -64
				if fc != 0 {
					bx = fc
					continue
				}
				break
				break
			}
		} else {
		}
		if bw == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bw)
			a = m.M
			b = m.StepsLeft
		}
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if bz == 0 {
	} else {
		bA = bz - 4
		fd = *(*int32)(unsafe.Add(a, uint32(bA)))
		if fd != 0 {
			bB = fd << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bC = bB + bz
				*(*int32)(unsafe.Add(a, uint32(bC+-64))) = 25837860
				h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bC-60))))
				if h3&4 == 0 {
				} else {
					fe = bC - 48
					h4 = *(*int32)(unsafe.Add(a, uint32(fe)))
					ff = h4 - 4
					h5 = *(*int32)(unsafe.Add(a, uint32(ff)))
					fg = h5 - 1
					*(*int32)(unsafe.Add(a, uint32(ff))) = fg
					if fg != 0 {
					} else {
						h6 = *(*int32)(unsafe.Add(a, uint32(fe)))
						fh = h6 - 4
						if fh == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, fh)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				fi = bB + -64
				if fi != 0 {
					bB = fi
					continue
				}
				break
				break
			}
		} else {
		}
		if bA == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bA)
			a = m.M
			b = m.StepsLeft
		}
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if bD == 0 {
	} else {
		bE = bD - 4
		fj = *(*int32)(unsafe.Add(a, uint32(bE)))
		if fj != 0 {
			bF = fj << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				bG = bF + bD
				*(*int32)(unsafe.Add(a, uint32(bG+-64))) = 25837860
				h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bG-60))))
				if h7&4 == 0 {
				} else {
					fk = bG - 48
					h8 = *(*int32)(unsafe.Add(a, uint32(fk)))
					fl = h8 - 4
					h9 = *(*int32)(unsafe.Add(a, uint32(fl)))
					fm = h9 - 1
					*(*int32)(unsafe.Add(a, uint32(fl))) = fm
					if fm != 0 {
					} else {
						ia = *(*int32)(unsafe.Add(a, uint32(fk)))
						fn = ia - 4
						if fn == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, fn)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				fo = bF + -64
				if fo != 0 {
					bF = fo
					continue
				}
				break
				break
			}
		} else {
		}
		if bE == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bE)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b - 1
	fp = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		fq = 648
	} else {
		fq = 0
	}
	fr = fp + fq
	if fr != l0+528 {
		bH = l0 + 532
		ib = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
		if ib != 2 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+556))
			if c == 0 {
			} else {
				bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
				fs = 0
				if base.B2i32(bI == fs)|base.B2i32(bI == 25542640) == fs {
					m.StepsLeft = b - 1
					Fn1062(m, bI)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
				ft = 0
				if base.B2i32(bJ == ft)|base.B2i32(bJ == 25542640) == ft {
					m.StepsLeft = b - 1
					Fn1062(m, bJ)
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
		ic = 0
		*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(ic)
		m.StepsLeft = b - 1
		Fn8478(m, bH, fr+4)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	fu = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	if fu != 0 {
		fv = 648
	} else {
		fv = 0
	}
	fw = fu + fv
	if fw != l0+492 {
		bK = l0 + 496
		id = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
		if id != 2 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+520))
			if d == 0 {
			} else {
				bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
				fx = 0
				if base.B2i32(bL == fx)|base.B2i32(bL == 25542640) == fx {
					m.StepsLeft = b - 1
					Fn1062(m, bL)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
				fy = 0
				if base.B2i32(bM == fy)|base.B2i32(bM == 25542640) == fy {
					m.StepsLeft = b - 1
					Fn1062(m, bM)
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
		ie = 0
		*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(ie)
		m.StepsLeft = b - 1
		Fn8478(m, bK, fw+4)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	e = l0 + 300
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if fz == 0 {
	} else {
		fA = *(*int32)(unsafe.Add(a, uint32(l0)+308))
		if 0 < fA {
			fB = fA
			bN = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ig = *(*int32)(unsafe.Add(a, uint32(e)))
				bO = *(*int32)(unsafe.Add(a, uint32(ig+bN<<2)))
				if bO != 0 {
					bP = bO - 4
					fC = *(*int32)(unsafe.Add(a, uint32(bP)))
					if fC != 0 {
						bQ = fC << 6
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							bR = bO + bQ
							*(*int32)(unsafe.Add(a, uint32(bR+-64))) = 25837860
							ih = int32(*(*uint8)(unsafe.Add(a, uint32(bR-60))))
							if ih&4 == 0 {
							} else {
								fD = bR - 48
								ii = *(*int32)(unsafe.Add(a, uint32(fD)))
								fE = ii - 4
								ij = *(*int32)(unsafe.Add(a, uint32(fE)))
								fF = ij - 1
								*(*int32)(unsafe.Add(a, uint32(fE))) = fF
								if fF != 0 {
								} else {
									ik = *(*int32)(unsafe.Add(a, uint32(fD)))
									fG = ik - 4
									if fG == 25542640 {
									} else {
										m.StepsLeft = b - 1
										Fn1062(m, fG)
										a = m.M
										b = m.StepsLeft
									}
								}
							}
							fH = bQ + -64
							if fH != 0 {
								bQ = fH
								continue
							}
							break
							break
						}
					} else {
					}
					if bP != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, bP)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					il = *(*int32)(unsafe.Add(a, uint32(l0)+308))
					bS = il
				} else {
					bS = fB
				}
				fI = bN + 1
				if fI < bS {
					fB = bS
					bN = fI
					continue
				}
				break
				break
			}
			im = *(*int32)(unsafe.Add(a, uint32(e)))
			bT = im
		} else {
			bT = fz
		}
		if bT == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, bT)
			a = m.M
			b = m.StepsLeft
		}
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if fJ == 0 {
	} else {
		fK = *(*int32)(unsafe.Add(a, uint32(l0)+308))
		if 0 < fK {
			fL = fK
			bU = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				in = *(*int32)(unsafe.Add(a, uint32(l0)+304))
				bV = *(*int32)(unsafe.Add(a, uint32(in+bU<<2)))
				if bV != 0 {
					bW = bV - 4
					fM = *(*int32)(unsafe.Add(a, uint32(bW)))
					if fM != 0 {
						bX = fM << 6
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							bY = bV + bX
							*(*int32)(unsafe.Add(a, uint32(bY+-64))) = 25837860
							io = int32(*(*uint8)(unsafe.Add(a, uint32(bY-60))))
							if io&4 == 0 {
							} else {
								fN = bY - 48
								ip = *(*int32)(unsafe.Add(a, uint32(fN)))
								fO = ip - 4
								iq = *(*int32)(unsafe.Add(a, uint32(fO)))
								fP = iq - 1
								*(*int32)(unsafe.Add(a, uint32(fO))) = fP
								if fP != 0 {
								} else {
									ir = *(*int32)(unsafe.Add(a, uint32(fN)))
									fQ = ir - 4
									if fQ == 25542640 {
									} else {
										m.StepsLeft = b - 1
										Fn1062(m, fQ)
										a = m.M
										b = m.StepsLeft
									}
								}
							}
							fR = bX + -64
							if fR != 0 {
								bX = fR
								continue
							}
							break
							break
						}
					} else {
					}
					if bW != 25542640 {
						m.StepsLeft = b - 1
						Fn1062(m, bW)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					is = *(*int32)(unsafe.Add(a, uint32(l0)+308))
					bZ = is
				} else {
					bZ = fL
				}
				fS = bU + 1
				if fS < bZ {
					fL = bZ
					bU = fS
					continue
				}
				break
				break
			}
			it = *(*int32)(unsafe.Add(a, uint32(l0)+304))
			b0 = it
		} else {
			b0 = fJ
		}
		if b0 == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, b0)
			a = m.M
			b = m.StepsLeft
		}
	}
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(e))) = fT
	m.StepsLeft = b
	return
}
func Fn10893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, gU, d, H, aF, cl, l, be, T, dM, dN, gV, dO, cm, cn, c int32
	var dP, co, bf, bg, r, bh, U, dQ, dR, gW, cp, ap, n, dS, h, dT int32
	var gX, dU, gY, gZ, cq, dV, g0, dW, g1, g2, aG, aq, g3, g4, bi, cr int32
	var s, bj, V, dX, dY, g5, g6, bk, cs, t, bl, W, dZ, d0, P, f int32
	var bm, d1, d2, aH, g7, I, ct, cu, cv, aI, bn, d3, aJ, d4, aK, cw int32
	var g8, d5, d6, aL, o, aM, d7, d8, aN, bo, g9, d9, ea, eb, ar, cx int32
	var cy, as, bp, bq, aO, aP, cz, ha, ec, ed, ee, aQ, p, aR, ef, eg int32
	var aS, br, hb, eh, ei, ej, ek, el, aT, cA, bs, em, en, eo, ep, eq int32
	var hc, er, cB, es, et, aU, eu, ev, ew, bt, u, bu, X, cC, v, bv int32
	var ex, cD, ey, Y, at, hd, he, ez, bw, hf, g, bx, eA, cE, au, by int32
	var eB, eC, eD, bz, hg, cF, cG, aV, eE, eF, cH, cI, w, x, y, Q int32
	var aW, cJ, hh, cK, cL, z, bA, Z, cM, eG, hi, cN, j, cO, eH, cP int32
	var eI, eJ, eK, aX, eL, eM, aY, cQ, cR, aZ, cS, bB, eN, aa, bC, hj int32
	var eO, eP, bD, J, eQ, eR, eS, cT, eT, hk, cU, bE, cV, cW, eU, eV int32
	var eW, cX, A, eX, bF, hl, hm, hn, eY, eZ, bG, cY, cZ, a0, bH, bI int32
	var ho, hp, av, c0, B, bJ, ab, c1, e0, e1, R, e2, e3, c2, e4, c3 int32
	var hq, e5, e6, e7, e8, c4, aw, e9, c5, fa, c6, c7, fb, c8, fc, hr int32
	var c9, bK, C, bL, ac, fd, da, bM, bN, bO, db, dc, fe, ff, fg, bP int32
	var dd, bQ, hs, fh, ax, ht, de, df, bR, fi, ay, dg, fj, bS, dh, bT int32
	var di, fk, dj, ad, ae, a1, hu, a2, dk, D, fl, dl, dm, hv, fm, fn int32
	var fo, fp, fq, fr, fs, af, dn, bU, ft, fu, ag, K, ah, a3, bV, az int32
	var fv, bW, aA, bX, fw, fx, do, fy, fz, bY, dp, hw, fA, a4, fB, fC int32
	var fD, dq, bZ, b0, fE, fF, dr, fG, fH, b1, ds, hx, fI, a5, fJ, hy int32
	var fK, fL, fM, dt, du, dv, a6, dw, b2, b3, b4, dx, fN, dy, b5, a7 int32
	var b6, dz, E, fO, dA, hz, fP, fQ, fR, dB, fS, ai, fT, dC, fU, fV int32
	var fW, fX, L, fY, aj, q, aB, hA, fZ, b7, f0, f1, f2, dD, f3, b8 int32
	var f4, f5, b9, ca, f6, f7, cb, f8, f9, dE, ga, aC, dF, gb, gc, dG int32
	var F, cc, ak, gd, al, ge, cd, G, ce, am, gf, dH, gg, a8, a9, gh int32
	var hB, gi, gj, dI, ba, bb, cf, aD, an, hC, gk, ao, N, gl, cg, gm int32
	var hD, dJ, hE, gn int32
	var hF, hG, hH, hI, hJ, hK, hL, gp, hM, hN, gq, hO, ch, gr, gs, gt float64
	var bc, bd, hP, hQ, gu, hR, hS, hT, hU, hV, hW, hX, hY, hZ, gv, gw float64
	var gx, h0, gy, e float64
	var dK, O, i, ci, dL, cj, ck, gz, S, gA, aE, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, h1 int64
	k = 0
	gU = m.G0
	d = gU - 848
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = l1
	if l2 == k {
		goto aC
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H&24 != 0 {
		goto aD
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dO = l1
	cm = gV
	cn = l1
aE:
	c = l1 + l2
	dP = cm & 255
	switch dP - 43 {
	case 0, 2:
		goto aF
	default:
		cp = cm
		ap = cn
		n = k
	}
aG:
	dS = H & 64
	h = H & 4
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dT != 0 {
		goto aH
	}
	cq = cp
aI:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dV != 0 {
		goto aJ
	}
	aG = cq
aK:
	aq = H & 16
	if aG&255 == 48 {
		goto aL
	}
	de = ap
	df = 0
	bR = aG
aM:
	if 9 < uint32((bR-48)&255) {
		goto aN
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	ay = de
	dg = bR
	fj = df
	bS = k
	dh = 0
	bT = k
	di = k
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS <= 771 {
		goto aP
	}
	dj = bS
	ad = dh + 1
	ae = bT
	a1 = base.B2i32(dg&255 != 48) | di
aQ:
	if fj&1 != 0 {
		goto aR
	}
	a2 = 0
aS:
	if fi == 0 {
		goto aT
	}
	D = ay + 1
	fl = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(uint32(fl) <= 57)&base.B2i32(uint32(fl-48) < 10) != 0 {
		goto aU
	}
	if c != D {
		af = D
		goto s
	}
	dl = D
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dl
	if a2 == 0 {
		goto aW
	}
	a8 = dl
	a9 = ae
w:
	gh = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gh
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	gi = 0
	hX = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	hY = Fn10898(m, d+40, gh+a9, n, hB, base.B2i32(h != gi), base.B2i32(aq != gi), hX, d+47)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = a8 - l1
	e = hY
a:
	m.G0 = d + 848
	m.StepsLeft = b
	return e
aC:
	hF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = hF
	goto a
aD:
	aF = k
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = l1 + aF
	l = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	if 128 <= l {
		goto aY
	}
	if 33 <= uint32(l) {
		T = 0
		goto f
	}
	T = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(l)) % 64)))
f:
	if T&1 == 0 {
		goto aZ
	}
	dM = aF + 1
	if l2 != dM {
		aF = dM
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	hG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = hG
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = cl
	if aF != 0 {
		goto a0
	}
	dN = 1
a1:
	if dN != 0 {
		goto a2
	}
	hH = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hH
	goto a
aY:
	be = 1
	if l <= 8191 {
		goto a3
	}
	switch l + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		T = be
		goto f
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto P
	default:
	}
	if base.B2i32(l == 12288)|base.B2i32(l == 65279) != 0 {
		T = be
		goto f
	}
P:
	T = 0
	goto f
a3:
	if base.B2i32(l == 160)|base.B2i32(l == 5760) != 0 {
		T = be
		goto f
	}
	if l != 6158 {
		goto P
	}
	T = be
	goto f
a0:
	dN = H & 8
	goto a1
a2:
	dO = l1 + aF
	cm = l
	cn = cl
	goto aE
aF:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = co
	if co != c {
		goto a4
	}
a5:
	hI = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hI
	goto a
a6:
	dR = 0
	if H&32|base.B2i32(bf == dR) == dR {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bg
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cp = gW
	ap = bg
	n = base.B2i32(dP == 45)
	goto aG
a4:
	bf = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf + co
	r = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if 128 <= r {
		goto a9
	}
	if 33 <= uint32(r) {
		U = 0
		goto g
	}
	U = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(r)) % 64)))
g:
	if U&1 == 0 {
		goto a6
	}
	dQ = bf + 1
	if l1+l2+(dO^-1) != dQ {
		bf = dQ
		goto a8
	}
	goto a5
a9:
	bh = 1
	if r <= 8191 {
		goto ba
	}
	switch r + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		U = bh
		goto g
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto Q
	default:
	}
	if base.B2i32(r == 12288)|base.B2i32(r == 65279) != 0 {
		U = bh
		goto g
	}
Q:
	U = 0
	goto g
ba:
	if base.B2i32(r == 160)|base.B2i32(r == 5760) != 0 {
		U = bh
		goto g
	}
	if r != 6158 {
		goto Q
	}
	U = bh
	goto g
a7:
	hJ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hJ
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	if n != 0 {
		goto bb
	}
	gy = float64(0)
bc:
	e = gy
	goto a
bd:
	h0 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = h0
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = gn - l1
	if n != 0 {
		goto be
	}
	gx = float64(0)
bf:
	e = gx
	goto a
d:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(d+48+N))) = uint8(gl)
	cg = N
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg <= 0 {
		dJ = gl
		goto bh
	}
	gm = cg - 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d+47+cg))))
	if hD == 48 {
		cg = gm
		goto bg
	}
	dJ = gm + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 48
	h1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h1
	m.StepsLeft = b - 1
	gv = Fn10899(m, d+8, N-dJ+ao)
	a = m.M
	b = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = hE - l1
	if n != 0 {
		goto bi
	}
	gw = gv
bj:
	e = gw
	goto a
h:
	hC = 49
	*(*uint8)(unsafe.Add(a, uint32(d+48+an))) = uint8(hC)
	gk = 1
	ao = aD - gk
	N = an + gk
	goto d
x:
	if cf&1 == 0 {
		ao = ba
		N = bb
		goto d
	}
	aD = ba
	an = bb
	goto h
bk:
	gj = 1073741823
	if gj <= K {
		goto bl
	}
	dI = K
bm:
	if a3&1 != 0 {
		aD = dI
		an = ah
		goto h
	}
	ao = dI
	N = ah
	goto d
bn:
	gR = 1073741823
	gS = base.I64_extend_i32_s(dF) + base.I64_extend_i32_s(K)
	if gR <= gS {
		goto bo
	}
	gT = gS
bp:
	ba = base.I32_wrap_i64(gT)
	bb = q
	cf = aB
	goto x
F:
	hZ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hZ
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bU
	bV = 0
	az = base.B2i32(ag != bV) & fu
	if ft&255 == 46 {
		goto bq
	}
	L = bU
	fY = ag
	aj = bV
	q = ah
	aB = a3
br:
	if fY|(base.B2i32(aG&255 == 48)|aj) == 0 {
		goto bs
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if hA|32 == 101 {
		goto bt
	}
	aC = L
	dF = aj
bu:
	if H&20|base.B2i32(aC == c) != 0 {
		goto bv
	}
	hV = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hV
	goto a
aL:
	P = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = P
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	if f == 0 {
		goto bw
	}
	if P == c {
		goto R
	}
	bm = ap + 2
	if bm == c {
		aH = P
		goto G
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if d1 != f {
		I = P
		ct = d1
		goto bx
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	if base.B2i32(57 < uint32(d2))|base.B2i32(9 < uint32(d2-48)) != 0 {
		aH = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bm
	aH = bm
G:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	I = aH
	ct = g7
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cu&129 != 0 {
		goto by
	}
	if ct&255 != 48 {
		ax = I
		goto H
	}
bz:
	if f != 0 {
		goto bA
	}
	bQ = I + 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == c {
		goto bC
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fh = bQ + 1
	if hs == 48 {
		bQ = fh
		goto bB
	}
	ax = fh - 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = ax
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	de = ax
	df = int32(uint32(cu&2) >> 1)
	bR = ht
	goto aM
bD:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	g6 = Fn10896(m, d+844, c, g5, dW)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		goto bE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if H&20|base.B2i32(c == bk) == 0 {
		goto bF
	}
	if h|base.B2i32(bk == c) != 0 {
		goto bG
	}
	cs = bk
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	if 128 <= t {
		goto bI
	}
	if 33 <= uint32(t) {
		W = 0
		goto i
	}
	W = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(t)) % 64)))
i:
	if W&1 == 0 {
		goto F
	}
	dZ = cs + 1
	if dZ != c {
		cs = dZ
		goto bH
	}
	d0 = l1 + l2
bJ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d0 - l1
	if n != 0 {
		goto bK
	}
	gq = math.Float64frombits(uint64(0x7ff8000000000000))
bL:
	e = gq
	goto a
bM:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	g4 = Fn10896(m, d+844, c, g3, dU)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		goto bN
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if H&20|base.B2i32(c == bi) == 0 {
		goto bO
	}
	if h|base.B2i32(bi == c) != 0 {
		goto bP
	}
	cr = bi
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	if 128 <= s {
		goto bR
	}
	if 33 <= uint32(s) {
		V = 0
		goto j
	}
	V = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(s)) % 64)))
j:
	if V&1 == 0 {
		goto F
	}
	dX = cr + 1
	if dX != c {
		cr = dX
		goto bQ
	}
	dY = l1 + l2
bS:
	*(*int32)(unsafe.Add(a, uint32(l3))) = dY - l1
	if n != 0 {
		goto bT
	}
	gp = math.Float64frombits(uint64(0x7ff0000000000000))
bU:
	e = gp
	goto a
aH:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	dU = base.B2i32(dS != 0)
	m.StepsLeft = b - 1
	gY = Fn10895(m, base.I32_extend8_s(cp), gX, dU)
	a = m.M
	b = m.StepsLeft
	if gY != 0 {
		goto bM
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cq = gZ
	goto aI
aJ:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	dW = base.B2i32(dS != 0)
	m.StepsLeft = b - 1
	g1 = Fn10895(m, base.I32_extend8_s(cq), g0, dW)
	a = m.M
	b = m.StepsLeft
	if g1 != 0 {
		goto bD
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aG = g2
	goto aK
bN:
	hK = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hK
	goto a
bO:
	hL = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hL
	goto a
bP:
	dY = bi
	goto bS
bR:
	bj = 1
	if s <= 8191 {
		goto bV
	}
	switch s + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		V = bj
		goto j
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto U
	default:
	}
	if base.B2i32(s == 12288)|base.B2i32(s == 65279) != 0 {
		V = bj
		goto j
	}
U:
	V = 0
	goto j
bV:
	if base.B2i32(s == 160)|base.B2i32(s == 5760) != 0 {
		V = bj
		goto j
	}
	if s != 6158 {
		goto U
	}
	V = bj
	goto j
bT:
	gp = math.Float64frombits(uint64(0xfff0000000000000))
	goto bU
bE:
	hM = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hM
	goto a
bF:
	hN = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hN
	goto a
bG:
	d0 = bk
	goto bJ
bI:
	bl = 1
	if t <= 8191 {
		goto bW
	}
	switch t + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		W = bl
		goto i
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto V
	default:
	}
	if base.B2i32(t == 12288)|base.B2i32(t == 65279) != 0 {
		W = bl
		goto i
	}
V:
	W = 0
	goto i
bW:
	if base.B2i32(t == 160)|base.B2i32(t == 5760) != 0 {
		W = bl
		goto i
	}
	if t != 6158 {
		goto V
	}
	W = bl
	goto i
bK:
	gq = math.Float64frombits(uint64(0xfff8000000000000))
	goto bL
bw:
	if P != c {
		aH = P
		goto G
	}
	goto R
by:
	cv = ct & 255
	if cv == 48 {
		goto bz
	}
	if base.B2i32(cv != 120)&base.B2i32(cv != 88) != 0 {
		ax = I
		goto H
	}
	aI = I + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = aI
	if c == aI {
		goto bX
	}
	if cu&128 != 0 {
		goto bY
	}
bZ:
	ex = 0
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if base.B2i32(uint32(cD) < 64)&base.B2i32(uint32(base.I32_extend8_s(cD)-48) < 10) != 0 {
		Y = ex
		goto W
	}
	ey = cD - 65
	if base.B2i32(38 <= uint32(ey&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(270582939711))>>(uint(base.I64_extend_i32_u(ey))%64)))&1 == 0) != 0 {
		goto bd
	}
	Y = ex
W:
	at = 0
	hd = base.B2i32(h != at)
	he = base.B2i32(aq != at)
	ch = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	ez = 48
	bw = d + ez
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(hf)
	g = d + 844
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if eA != ez {
		cH = bx
		cI = eA
		goto X
	}
	if f != 0 {
		goto b0
	}
	aV = bx + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV == c {
		goto Y
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	eF = aV + 1
	if eE == 48 {
		aV = eF
		goto b1
	}
	cH = eF - 1
	cI = eE
X:
	if Y|1 != 0 {
		goto b2
	}
	dK = 24
b3:
	w = cH
	x = cI
	y = at
	Q = at
	O = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = base.I32_extend8_s(x)
	cJ = aW - 48
	hh = base.B2i32(uint32(cJ) < 10)
	if uint32(cJ) < 10 {
		cN = cJ
		goto Z
	}
	if 97 <= aW {
		goto b4
	}
	if 5 < uint32((x-65)&255) {
		goto aa
	}
	cN = aW - 55
Z:
	if Q != 0 {
		goto b5
	}
	j = y
b6:
	i = base.I64_extend_i32_u(cN) + O<<4
	cO = base.I32_wrap_i64(i >> (uint(dK) % 64))
	if cO != 0 {
		goto b7
	}
	if f == 0 {
		goto b8
	}
	A = w + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	eX = 255
	if base.B2i32(uint32(x&eX) < 64)&hh|(base.B2i32(uint32((x-65)&eX) < 6)|base.B2i32(96 < aW)) == 0 {
		goto b9
	}
	if A == c {
		R = j
		S = i
		goto e
	}
	bF = w + 2
	if c == bF {
		goto ca
	}
	hm = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if hm != f {
		goto cb
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	eZ = eY & 255
	if base.B2i32(uint32(eZ) < 64)&base.B2i32(uint32(eY-48) < 10) != 0 {
		bG = bF
		cY = j
		cZ = Q
		dL = i
		goto J
	}
	switch eZ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bG = bF
		cY = j
		cZ = Q
		dL = i
		goto J
	default:
		a0 = A
		bH = j
		bI = Q
		cj = i
	}
K:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	w = a0
	x = ho
	y = bH
	Q = bI
	O = cj
	goto I
bX:
	hO = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hO
	goto a
bY:
	bn = 0
	d3 = base.B2i32(h != bn)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if base.B2i32(uint32(aJ) <= 63)&base.B2i32(uint32(base.I32_extend8_s(aJ)-48) < 10)|base.B2i32(uint32((aJ-97)&255) < 6) == bn {
		goto cc
	}
	if f == 0 {
		goto ab
	}
cd:
	aK = I + 2
	if c == aK {
		goto b
	}
	cw = I + 3
	if cw == c {
		aL = aK
		goto y
	}
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if g8 != f {
		aL = aK
		goto y
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	d6 = d5 & 255
	if base.B2i32(uint32(d6) < 64)&base.B2i32(uint32(d5-48) < 10) != 0 {
		goto ac
	}
	switch d6 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ac
	default:
		aL = aK
	}
y:
	o = aL
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(uint32(aM) <= 63)&base.B2i32(uint32(base.I32_extend8_s(aM)-48) < 10) == 0 {
		goto ce
	}
	if f == 0 {
		goto ad
	}
cf:
	aN = o + 1
	if c == aN {
		goto b
	}
	bo = o + 2
	if bo == c {
		o = aN
		goto k
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if g9 != f {
		o = aN
		goto k
	}
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	ea = d9 & 255
	if base.B2i32(uint32(ea) < 64)&base.B2i32(uint32(d9-48) < 10) != 0 {
		o = bo
		goto k
	}
	switch ea - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto cg
	default:
		o = aN
		goto k
	}
z:
	if bv != 0 {
		Y = 1
		goto W
	}
	goto bZ
b:
	bv = 0
	goto z
ae:
	if cx != 46 {
		goto ch
	}
	as = ar + 1
	if f == 0 {
		goto ci
	}
	if as != c {
		goto cj
	}
	goto b
ab:
	d4 = I + 2
	if d4 != c {
		aL = d4
		goto y
	}
	goto b
ck:
	if f != 0 {
		goto cd
	}
	goto ab
cc:
	if uint32((aJ-65)&255) <= 5 {
		goto ck
	}
	ar = aI
	cx = aJ
	cy = k
	goto ae
ac:
	aL = cw
	goto y
ad:
	eb = o + 1
	if eb != c {
		o = eb
		goto k
	}
	goto b
ce:
	d7 = 255
	d8 = 6
	if base.B2i32(uint32((aM-97)&d7) < uint32(d8))|base.B2i32(uint32((aM-65)&d7) < uint32(d8)) == 0 {
		goto cl
	}
	if f != 0 {
		goto cf
	}
	goto ad
cl:
	ar = o
	cx = aM
	cy = 1
	goto ae
cg:
	o = bo
	goto k
c:
	bv = v
	goto z
L:
	bs = 0
	if cA|32 != 112 {
		v = bs
		goto c
	}
	em = 1
	en = aT + em
	if en == c {
		v = bs
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	switch eo - 43 {
	case 0, 2:
		goto cm
	default:
		er = em
		cB = eo
	}
cn:
	if base.B2i32(57 < uint32(cB))|base.B2i32(9 < uint32(base.I32_extend8_s(cB)-48)) != 0 {
		v = bs
		goto c
	}
	es = 1
	et = aT + er + es
	if et == c {
		v = es
		goto c
	}
	aU = et
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(57 < uint32(eu))|base.B2i32(9 < uint32(eu-48)) == 0 {
		goto cp
	}
	if h != bn {
		bv = d3
		goto z
	}
	if base.B2i32(aq != bn) == 0 {
		v = d3
		goto c
	}
	if aU == c {
		bv = 1
		goto z
	}
	bt = aU + 1
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(bt-1))))
	if 128 <= u {
		goto cr
	}
	if 33 <= uint32(u) {
		X = 0
		goto l
	}
	X = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(u)) % 64)))
l:
	cC = X & 1
	if cC == 0 {
		v = cC
		goto c
	}
	if bt != c {
		bt = bt + 1
		goto cq
	}
	v = cC
	goto c
af:
	if cy != 0 {
		aT = ek
		cA = el
		goto L
	}
	goto b
ch:
	ek = ar
	el = cx
	goto af
t:
	p = aQ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(uint32(aR) <= 63)&base.B2i32(uint32(base.I32_extend8_s(aR)-48) < 10) == 0 {
		goto cs
	}
	if f == 0 {
		goto ag
	}
ct:
	aS = p + 1
	if c == aS {
		goto b
	}
	br = p + 2
	if br == c {
		p = aS
		goto m
	}
	hb = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	if hb != f {
		p = aS
		goto m
	}
	eh = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	ei = eh & 255
	if base.B2i32(uint32(ei) < 64)&base.B2i32(uint32(eh-48) < 10) != 0 {
		p = br
		goto m
	}
	switch ei - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto cu
	default:
		p = aS
		goto m
	}
M:
	ee = ar + 2
	if ee != c {
		aQ = ee
		goto t
	}
	goto b
cv:
	if cy != 0 {
		aT = as
		cA = aO
		goto L
	}
	goto b
ah:
	aP = ar + 2
	if c == aP {
		goto b
	}
	cz = ar + 3
	if cz == c {
		aQ = aP
		goto t
	}
	ha = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if ha != f {
		aQ = aP
		goto t
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	ed = ec & 255
	if base.B2i32(uint32(ed) < 64)&base.B2i32(uint32(ec-48) < 10) != 0 {
		goto ai
	}
	switch ed - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ai
	default:
		aQ = aP
		goto t
	}
aj:
	if base.I32_extend8_s(aO) < 65 {
		goto cv
	}
	if 70 < uint32(aO) {
		ek = as
		el = aO
		goto af
	}
	if f == 0 {
		goto M
	}
	goto ah
cj:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(uint32((bq-97)&255) < 6)|base.B2i32(uint32(bq) < 64)&base.B2i32(uint32(base.I32_extend8_s(bq)-48) < 10) != 0 {
		goto ah
	}
	aO = bq
	goto aj
cw:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if uint32((bp-97)&255) < 6 {
		goto M
	}
	if base.B2i32(uint32(bp) < 64)&base.B2i32(uint32(base.I32_extend8_s(bp)-48) < 10) == 0 {
		aO = bp
		goto aj
	}
	goto M
ci:
	if as != c {
		goto cw
	}
	goto b
ai:
	aQ = cz
	goto t
cx:
	v = 0
	goto c
ag:
	ej = p + 1
	if ej != c {
		p = ej
		goto m
	}
	goto cx
cs:
	ef = 255
	eg = 6
	if base.B2i32(uint32(eg) <= uint32((aR-97)&ef))&base.B2i32(uint32(eg) <= uint32((aR-65)&ef)) != 0 {
		aT = p
		cA = aR
		goto L
	}
	if f != 0 {
		goto ct
	}
	goto ag
cu:
	p = br
	goto m
cm:
	ep = 2
	eq = aT + ep
	if eq == c {
		v = bs
		goto c
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	er = ep
	cB = hc
	goto cn
cp:
	ev = 1
	ew = aU + ev
	if ew != c {
		aU = ew
		goto co
	}
	v = ev
	goto c
cr:
	bu = 1
	if u <= 8191 {
		goto cy
	}
	switch u + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		X = bu
		goto l
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ak
	default:
	}
	if base.B2i32(u == 12288)|base.B2i32(u == 65279) != 0 {
		X = bu
		goto l
	}
ak:
	X = 0
	goto l
cy:
	if base.B2i32(u == 160)|base.B2i32(u == 5760) != 0 {
		X = bu
		goto l
	}
	if u != 6158 {
		goto ak
	}
	X = bu
	goto l
A:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if hr != 0 {
		e = bd
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if base.B2i32(aq == 0)|base.B2i32(c == c9) != 0 {
		da = c9
		goto al
	}
	bK = c9
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if 128 <= C {
		goto cA
	}
	if 33 <= uint32(C) {
		ac = 0
		goto n
	}
	ac = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(C)) % 64)))
n:
	if ac&1 == 0 {
		da = bK
		goto al
	}
	fd = bK + 1
	if fd != c {
		bK = fd
		goto cz
	}
	da = l1 + l2
al:
	*(*int32)(unsafe.Add(a, uint32(l3))) = da - l1
	e = bd
	goto a
u:
	bd = bc
	goto A
am:
	if aE != 0 {
		goto cB
	}
	fc = 0
cC:
	if fc == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	gs = Fn957(m, base.F64_convert_i64_s(aE), c8)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto cE
	}
	gt = gs
cF:
	bc = gt
	goto u
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	e4 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = e4
	c3 = 0
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1)))
	switch hq - 43 {
	case 0:
		e5 = c3
		goto ao
	default:
		e7 = e4
		e8 = c3
	case 2:
		goto cG
	}
cH:
	c4 = e7
	aw = c3
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	if uint32(e9-48) <= 9 {
		goto cJ
	}
	c7 = aw
cK:
	if e8 != 0 {
		goto cL
	}
	fb = c7
cM:
	c8 = fb + e3
	aE = gA
	goto am
e:
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(e2)
	if Y == e2 {
		c8 = R
		aE = S
		goto am
	}
	e3 = R
	gA = S
	goto an
B:
	if Y|hd != 0 {
		goto N
	}
	if aq != at {
		goto cN
	}
	if av != c {
		bc = ch
		goto u
	}
N:
	e0 = 1
	e1 = e0 << (uint(aX-e0) % 32)
	if e1 < eM {
		goto cO
	}
	if e1 != eM {
		ck = ci
		goto ap
	}
	ck = ci + base.I64_extend_i32_u(base.I32_wrap_i64(ci)|(cR^-1))&1
ap:
	gz = int64(uint64(ck) >> (uint(dK) % 64))
	R = aZ + base.I32_wrap_i64(gz)&1
	S = ck >> (uint(gz&1) % 64)
	goto e
Y:
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(hp)
	if n != 0 {
		goto cP
	}
	gr = float64(0)
cQ:
	bd = gr
	goto A
b0:
	cE = bx
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = cE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au == c {
		goto Y
	}
	by = cE + 2
	if c == by {
		goto cS
	}
	eB = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if f != eB {
		goto cT
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	eD = eC & 255
	if base.B2i32(uint32(eD) < 64)&base.B2i32(uint32(eC-48) < 10) != 0 {
		goto aq
	}
	switch eD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aq
	default:
		bz = au
	}
ar:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cF = bz
	cG = hg
cU:
	if cG&255 == 48 {
		cE = cF
		goto cR
	}
	cH = cF
	cI = cG
	goto X
cS:
	bz = au
	goto ar
cT:
	cF = au
	cG = eB
	goto cU
aq:
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	bz = by
	goto ar
b2:
	dK = 53
	goto b3
b9:
	if A == c {
		R = j
		S = i
		goto e
	}
	a0 = A
	bH = j
	bI = Q
	cj = i
	goto K
J:
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	a0 = bG
	bH = cY
	bI = cZ
	cj = dL
	goto K
aa:
	if Y != 0 {
		goto cV
	}
cW:
	if h != at {
		R = y
		S = O
		goto e
	}
	if he == 0 {
		bc = ch
		goto u
	}
	if w == c {
		R = y
		S = O
		goto e
	}
	cL = w
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	if 128 <= z {
		goto cY
	}
	if 33 <= uint32(z) {
		Z = 0
		goto o
	}
	Z = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(z)) % 64)))
o:
	if Z&1 == 0 {
		bc = ch
		goto u
	}
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != c {
		cL = cM
		goto cX
	}
	R = y
	S = O
	goto e
b4:
	if 102 < uint32(x&255) {
		goto aa
	}
	cN = aW - 87
	goto Z
cZ:
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(hi)
	e3 = y
	gA = O
	goto an
c0:
	eG = 1
	bG = w + eG
	cY = y
	cZ = eG
	dL = O
	goto J
cV:
	cK = x & 255
	if cK == 46 {
		goto c0
	}
	if base.B2i32(cK == 80)|base.B2i32(cK == 112) != 0 {
		goto cZ
	}
	goto cW
cY:
	bA = 1
	if z <= 8191 {
		goto c1
	}
	switch z + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		Z = bA
		goto o
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto as
	default:
	}
	if base.B2i32(z == 12288)|base.B2i32(z == 65279) != 0 {
		Z = bA
		goto o
	}
as:
	Z = 0
	goto o
c1:
	if base.B2i32(z == 160)|base.B2i32(z == 5760) != 0 {
		Z = bA
		goto o
	}
	if z != 6158 {
		goto as
	}
	Z = bA
	goto o
b5:
	j = y - 4
	goto b6
b7:
	eH = 1
	if 2 <= cO {
		goto c2
	}
	aX = eH
c3:
	ci = i >> (uint(base.I64_extend_i32_u(aX)) % 64)
	eL = -1
	eM = base.I32_wrap_i64(i) & int32(int64(eL<<(uint(aX)%32))^int64(eL))
	aY = w
	cQ = x
	cR = 1
	aZ = aX + j
	cS = Q
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto c5
	}
	eN = cQ & 255
	if base.B2i32(uint32(eN) < 64)&base.B2i32(uint32(base.I32_extend8_s(cQ)-48) < 10) != 0 {
		goto at
	}
	switch eN - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto at
	default:
	}
	bD = aY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD == c {
		av = bD
		goto B
	}
	J = bD
v:
	if Y != 0 {
		goto c6
	}
	cT = J
	eT = cS
c7:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = cT
	bE = hk
	cV = eT
c8:
	cW = bE & 255
	if base.B2i32(uint32(cW) < 64)&base.B2i32(uint32(base.I32_extend8_s(bE)-48) < 10) != 0 {
		goto au
	}
	switch cW - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto au
	default:
		av = cU
		goto B
	}
c2:
	cP = cO
	eI = eH
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 1
	eK = eI + eJ
	if 3 < uint32(cP) {
		cP = int32(uint32(cP) >> (uint(eJ) % 32))
		eI = eK
		goto c9
	}
	aX = eK
	goto c3
c5:
	bB = aY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != c {
		J = bB
		goto v
	}
	av = bB
	goto B
at:
	aa = aY + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa == c {
		av = aa
		goto B
	}
	bC = aY + 2
	if bC == c {
		J = aa
		goto v
	}
	hj = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if f != hj {
		J = aa
		goto v
	}
	eO = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	eP = eO & 255
	if base.B2i32(uint32(eP) < 64)&base.B2i32(uint32(eO-48) < 10) != 0 {
		goto da
	}
	switch eP - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		J = aa
		goto v
	}
da:
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	J = bC
	goto v
c6:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eQ != 46 {
		cU = J
		bE = eQ
		cV = cS
		goto c8
	}
	eR = 1
	eS = J + eR
	*(*int32)(unsafe.Add(a, uint32(g))) = eS
	cT = eS
	eT = eR
	goto c7
au:
	eU = 2147483643
	if eU <= aZ {
		goto db
	}
	eV = aZ
dc:
	if cV != 0 {
		goto dd
	}
	eW = eV + 4
de:
	aY = cU
	cQ = bE
	cR = cR & base.B2i32(cW == 48)
	aZ = eW
	cS = cV
	goto c4
db:
	eV = eU
	goto dc
dd:
	eW = aZ
	goto de
b8:
	cX = w + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != c {
		a0 = cX
		bH = j
		bI = Q
		cj = i
		goto K
	}
	R = j
	S = i
	goto e
ca:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	w = A
	x = hl
	y = j
	O = i
	goto I
cb:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	w = A
	x = hn
	y = j
	O = i
	goto I
cP:
	gr = math.Float64frombits(uint64(0x8000000000000000))
	goto cQ
cN:
	if av == c {
		goto N
	}
	c0 = av
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	if 128 <= B {
		goto dg
	}
	if 33 <= uint32(B) {
		ab = 0
		goto p
	}
	ab = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(B)) % 64)))
p:
	if ab&1 == 0 {
		bc = ch
		goto u
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != c {
		c0 = c1
		goto df
	}
	goto N
dg:
	bJ = 1
	if B <= 8191 {
		goto dh
	}
	switch B + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ab = bJ
		goto p
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto av
	default:
	}
	if base.B2i32(B == 12288)|base.B2i32(B == 65279) != 0 {
		ab = bJ
		goto p
	}
av:
	ab = 0
	goto p
dh:
	if base.B2i32(B == 160)|base.B2i32(B == 5760) != 0 {
		ab = bJ
		goto p
	}
	if B != 6158 {
		goto av
	}
	ab = bJ
	goto p
cO:
	ck = ci + 1
	goto ap
ao:
	e6 = c2 + 2
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	e7 = e6
	e8 = e5
	goto cH
cG:
	e5 = 1
	goto ao
cJ:
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	fa = aw >> 31
	if uint32(aw^fa-fa) < 97201 {
		goto di
	}
	c6 = aw
dj:
	if c5 != c {
		c4 = c5
		aw = c6
		goto cI
	}
	c7 = c6
	goto cK
di:
	c6 = aw*10 + e9 - 48
	goto dj
cL:
	fb = 0 - c7
	goto cM
cB:
	fc = c8
	goto cC
cD:
	if n != 0 {
		goto dk
	}
	gB = aE
dl:
	bd = base.F64_convert_i64_s(gB)
	goto A
dk:
	if aE == 0 {
		bd = math.Float64frombits(uint64(0x8000000000000000))
		goto A
	}
	gB = 0 - aE
	goto dl
cE:
	gt = base.F64_neg(gs)
	goto cF
cA:
	bL = 1
	if C <= 8191 {
		goto dm
	}
	switch C + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ac = bL
		goto n
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aw
	default:
	}
	if base.B2i32(C == 12288)|base.B2i32(C == 65279) != 0 {
		ac = bL
		goto n
	}
aw:
	ac = 0
	goto n
dm:
	if base.B2i32(C == 160)|base.B2i32(C == 5760) != 0 {
		ac = bL
		goto n
	}
	if C != 6158 {
		goto aw
	}
	ac = bL
	goto n
bA:
	bM = I
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = bM + 1
	if bN == c {
		gn = c
		goto S
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(bM)+1)))
	db = bM + 2
	if c == db {
		goto do
	}
	if bO != f {
		goto dp
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	fe = base.B2i32(uint32(dc) < 58) & base.B2i32(uint32(base.I32_extend8_s(dc)-48) < 10)
	if fe != 0 {
		goto dq
	}
	ff = bN
dr:
	if fe != 0 {
		goto ds
	}
	fg = bO
dt:
	bP = ff
	dd = fg
ax:
	if dd&255 == 48 {
		bM = bP
		goto dn
	}
	ax = bP
	goto H
do:
	bP = bN
	dd = bO
	goto ax
dp:
	bP = bN
	dd = bO
	goto ax
dq:
	ff = db
	goto dr
ds:
	fg = dc
	goto dt
bC:
	gn = l1 + l2
	goto S
aN:
	bU = de
	ft = bR
	fu = df
	ag = k
	K = 0
	ah = k
	a3 = k
	goto T
du:
	bU = af
	ft = dn
	fu = a2
	ag = dj
	K = ad
	ah = ae
	a3 = a1
	goto T
aP:
	*(*uint8)(unsafe.Add(a, uint32(d+48+bT))) = uint8(dg)
	fk = 1
	dj = bS + fk
	ad = dh
	ae = bT + fk
	a1 = di
	goto aQ
aR:
	hu = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	a2 = base.B2i32(hu < 56)
	goto aS
s:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((dn-48)&255) < 10 {
		ay = af
		dg = dn
		fj = a2
		bS = dj
		dh = ad
		bT = ae
		di = a1
		goto aO
	}
	goto du
dv:
	fr = 1073741823
	if fr <= ad {
		goto dw
	}
	fs = ad
dx:
	ba = fs
	bb = ae
	cf = a1
	goto x
aW:
	fp = 1073741823
	if fp <= ad {
		goto dy
	}
	fq = ad
dz:
	ba = fq
	bb = ae
	cf = a1
	goto x
aU:
	if D == c {
		goto dA
	}
	dm = ay + 2
	if c == dm {
		goto dB
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if fi != hv {
		goto dC
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	if uint32(fm-48) < 10 {
		goto dD
	}
	fn = D
dE:
	if uint32(fm) < 58 {
		goto dF
	}
	fo = D
dG:
	af = fo
	goto s
aT:
	dk = ay + 1
	if dk == c {
		dl = dk
		goto aV
	}
	af = dk
	goto s
dA:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = D
	if a2 == 0 {
		goto dv
	}
	a8 = c
	a9 = ae
	goto w
dB:
	af = D
	goto s
dC:
	af = D
	goto s
dD:
	fn = dm
	goto dE
dF:
	fo = fn
	goto dG
dy:
	fq = fp
	goto dz
dw:
	fs = fr
	goto dx
bq:
	fv = 0
	if base.B2i32(az == fv)|h == fv {
		goto dH
	}
	if az != 0 {
		a8 = bU
		a9 = ah
		goto w
	}
	bW = d + 844
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if aA == 0 {
		goto dI
	}
	fx = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	do = bX + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = do
	fy = base.B2i32(c == do)
	fz = base.B2i32(uint32(fx-58) < 4294967286) | base.B2i32(57 < uint32(fx))
	if fy|fz != 0 {
		a4 = fy | base.B2i32(fz == 0)
		goto C
	}
	bY = 0
	dp = bX + 2
	if c == dp {
		a4 = bY
		goto C
	}
	hw = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	if hw != aA {
		a4 = bY
		goto C
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	if base.B2i32(57 < uint32(fA))|base.B2i32(9 < uint32(fA-48)) != 0 {
		a4 = bY
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp
	a4 = bY
C:
	fB = a4
dJ:
	if fB != 0 {
		goto dK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+844))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if ag|base.B2i32(fD != 48) == 0 {
		goto dL
	}
	dt = fC
	du = fD
	dv = bV
dM:
	if uint32((du-48)&255) <= 9 {
		goto dN
	}
	dC = dt
	fU = ag
	fV = dv
	fW = ah
	fX = a3
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dC
	L = dC
	fY = fU
	aj = fV
	q = fW
	aB = fX
	goto br
dH:
	hP = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hP
	goto a
dI:
	fw = bX + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fw
	fB = base.B2i32(fw == c)
	goto dJ
dK:
	if base.B2i32(aG&255 == 48)|ag != 0 {
		goto bk
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hQ
	goto a
dL:
	dq = bV
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = d + 844
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aA == 0 {
		goto dQ
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	dr = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dr
	fG = base.B2i32(c == dr)
	fH = base.B2i32(uint32(fF-58) < 4294967286) | base.B2i32(57 < uint32(fF))
	if fG|fH != 0 {
		a5 = fG | base.B2i32(fH == 0)
		goto D
	}
	b1 = 0
	ds = b0 + 2
	if c == ds {
		a5 = b1
		goto D
	}
	hx = int32(*(*int8)(unsafe.Add(a, uint32(dr))))
	if hx != aA {
		a5 = b1
		goto D
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	if base.B2i32(57 < uint32(fI))|base.B2i32(9 < uint32(fI-48)) != 0 {
		a5 = b1
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ds
	a5 = b1
D:
	fJ = a5
dR:
	if fJ != 0 {
		goto dS
	}
	fK = dq - base.B2i32(-536870911 < dq)
	fL = *(*int32)(unsafe.Add(a, uint32(d)+844))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if fM == 48 {
		dq = fK
		goto dP
	}
	dt = fL
	du = fM
	dv = fK
	goto dM
dQ:
	fE = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fE
	fJ = base.B2i32(fE == c)
	goto dR
dS:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = hy - l1
	if n != 0 {
		goto dT
	}
	gu = float64(0)
dU:
	e = gu
	goto a
dT:
	gu = math.Float64frombits(uint64(0x8000000000000000))
	goto dU
dN:
	a6 = dt
	dw = du
	b2 = ag
	b3 = dv
	b4 = ah
	dx = a3
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 <= 771 {
		goto dW
	}
	dy = b2
	b5 = b3
	a7 = b4
	b6 = base.B2i32(dw&255 != 48) | dx
dX:
	if aA == 0 {
		goto dY
	}
	E = a6 + 1
	fO = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(uint32(fO) <= 57)&base.B2i32(uint32(fO-48) < 10) == 0 {
		goto dZ
	}
	if E == c {
		dB = E
		goto O
	}
	dA = a6 + 2
	if c == dA {
		goto d0
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if aA != hz {
		goto d1
	}
	fP = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	if uint32(fP-48) < 10 {
		goto d2
	}
	fQ = E
d3:
	if uint32(fP) < 58 {
		goto d4
	}
	fR = E
d5:
	ai = fR
E:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if uint32((fT-48)&255) < 10 {
		a6 = ai
		dw = fT
		b2 = dy
		b3 = b5
		b4 = a7
		dx = b6
		goto dV
	}
	dC = ai
	fU = dy
	fV = b5
	fW = a7
	fX = b6
	goto dO
dW:
	*(*uint8)(unsafe.Add(a, uint32(d+48+b4))) = uint8(dw)
	fN = 1
	dy = b2 + fN
	b5 = b3 - base.B2i32(-536870911 < b3)
	a7 = b4 + fN
	b6 = dx
	goto dX
O:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dB
	gC = 1073741823
	gD = base.I64_extend_i32_s(b5) + base.I64_extend_i32_s(K)
	if gC <= gD {
		goto d6
	}
	gE = gD
d7:
	fS = base.I32_wrap_i64(gE)
	if b6&1 != 0 {
		aD = fS
		an = a7
		goto h
	}
	ao = fS
	N = a7
	goto d
dY:
	dz = a6 + 1
	if dz == c {
		dB = dz
		goto O
	}
	ai = dz
	goto E
dZ:
	if c != E {
		ai = E
		goto E
	}
	dB = E
	goto O
d0:
	ai = E
	goto E
d1:
	ai = E
	goto E
d2:
	fQ = dA
	goto d3
d4:
	fR = fQ
	goto d5
d6:
	gE = gC
	goto d7
bs:
	hR = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hR
	goto a
bv:
	if h != 0 {
		goto d8
	}
	if aC == c {
		goto d9
	}
	gc = l1 + l2
	dG = aC
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(dG))))
	if 128 <= F {
		goto eb
	}
	if 33 <= uint32(F) {
		ak = 0
		goto q
	}
	ak = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(F)) % 64)))
q:
	if ak&1 == 0 {
		goto F
	}
	gd = dG + 1
	if gd != c {
		dG = gd
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = gc
	al = gc
ay:
	ge = 0
	if base.B2i32(aq == ge)|base.B2i32(al == c) == ge {
		goto ec
	}
	if az == 0 {
		goto bn
	}
	gg = al
ed:
	a8 = gg
	a9 = q
	goto w
az:
	if h != 0 {
		goto ee
	}
	hW = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hW
	goto a
bt:
	fZ = 0
	if base.B2i32(az == fZ)|h == fZ {
		goto ef
	}
	if az != 0 {
		a8 = L
		a9 = q
		goto w
	}
	b7 = L + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = b7
	if b7 == c {
		goto eg
	}
	f1 = 43
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	switch f2 - f1 {
	case 0, 2:
		goto eh
	default:
		b8 = b7
		f4 = f1
	}
ei:
	if b8 == c {
		goto az
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((f5-58)&255) < 246 {
		goto az
	}
	b9 = 0
	ca = b8 + 1
	f6 = f5
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = f6 & 255
	if 107374182 <= b9 {
		goto ek
	}
el:
	cb = f7 + b9*10 - 48
em:
	if ca == c {
		dE = l1 + l2
		goto en
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	f9 = ca + 1
	if uint32((f8-48)&255) < 10 {
		b9 = cb
		ca = f9
		f6 = f8
		goto ej
	}
	dE = f9 - 1
en:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dE
	if f4 == 45 {
		goto eo
	}
	ga = cb
ep:
	aC = dE
	dF = ga + aj
	goto bu
ef:
	hS = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = hS
	goto a
eg:
	if h == 0 {
		hT = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = hT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = L
	gF = 1073741823
	gG = base.I64_extend_i32_s(aj) + base.I64_extend_i32_s(K)
	if gF <= gG {
		goto eq
	}
	gH = gG
er:
	f0 = base.I32_wrap_i64(gH)
	if aB&1 != 0 {
		aD = f0
		an = q
		goto h
	}
	ao = f0
	N = q
	goto d
eq:
	gH = gF
	goto er
eh:
	dD = L + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dD
	if dD != c {
		b8 = dD
		f4 = f2
		goto ei
	}
	if h == 0 {
		hU = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = hU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = L
	gI = 1073741823
	gJ = base.I64_extend_i32_s(aj) + base.I64_extend_i32_s(K)
	if gI <= gJ {
		goto es
	}
	gK = gJ
et:
	f3 = base.I32_wrap_i64(gK)
	if aB&1 != 0 {
		aD = f3
		an = q
		goto h
	}
	ao = f3
	N = q
	goto d
es:
	gK = gI
	goto et
ek:
	if base.B2i32(b9 != 107374182)|base.B2i32(51 < uint32(f7)) != 0 {
		cb = 1073741823
		goto em
	}
	goto el
eo:
	ga = 0 - cb
	goto ep
ee:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = L
	gL = 1073741823
	gM = base.I64_extend_i32_s(aj) + base.I64_extend_i32_s(K)
	if gL <= gM {
		goto eu
	}
	gN = gM
ev:
	gb = base.I32_wrap_i64(gN)
	if aB&1 != 0 {
		aD = gb
		an = q
		goto h
	}
	ao = gb
	N = q
	goto d
eu:
	gN = gL
	goto ev
d8:
	al = aC
	goto ay
d9:
	al = aC
	goto ay
eb:
	cc = 1
	if F <= 8191 {
		goto ew
	}
	switch F + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ak = cc
		goto q
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aA
	default:
	}
	if base.B2i32(F == 12288)|base.B2i32(F == 65279) != 0 {
		ak = cc
		goto q
	}
aA:
	ak = 0
	goto q
ew:
	if base.B2i32(F == 160)|base.B2i32(F == 5760) != 0 {
		ak = cc
		goto q
	}
	if F != 6158 {
		goto aA
	}
	ak = cc
	goto q
ec:
	cd = al
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if 128 <= G {
		goto ey
	}
	if 33 <= uint32(G) {
		am = 0
		goto r
	}
	am = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(G)) % 64)))
r:
	if am&1 == 0 {
		dH = cd
		goto ez
	}
	gf = cd + 1
	if gf != c {
		cd = gf
		goto ex
	}
	dH = al + (l1 + l2 - al)
ez:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dH
	if az != 0 {
		gg = dH
		goto ed
	}
	gO = 1073741823
	gP = base.I64_extend_i32_s(dF) + base.I64_extend_i32_s(K)
	if gO <= gP {
		goto eA
	}
	gQ = gP
eB:
	ba = base.I32_wrap_i64(gQ)
	bb = q
	cf = aB
	goto x
ey:
	ce = 1
	if G <= 8191 {
		goto eC
	}
	switch G + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		am = ce
		goto r
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aB
	default:
	}
	if base.B2i32(G == 12288)|base.B2i32(G == 65279) != 0 {
		am = ce
		goto r
	}
aB:
	am = 0
	goto r
eC:
	if base.B2i32(G == 160)|base.B2i32(G == 5760) != 0 {
		am = ce
		goto r
	}
	if G != 6158 {
		goto aB
	}
	am = ce
	goto r
eA:
	gQ = gO
	goto eB
bo:
	gT = gR
	goto bp
bl:
	dI = gj
	goto bm
bi:
	gw = base.F64_neg(gv)
	goto bj
be:
	gx = math.Float64frombits(uint64(0x8000000000000000))
	goto bf
bb:
	gy = math.Float64frombits(uint64(0x8000000000000000))
	goto bc
}
