//go:build !arm64 && !amd64

package p35

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p34"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var qH, dN, qI, f, qJ, qK, dO, dP, qL, fW, cc, aG, cd, ce, qM, fX int32
	var cf, dQ, fY, cg, ch, fZ, f0, k, dR, y, qN, f1, qO, qP, qQ, qR int32
	var f2, bp, qS, f3, qT, f4, f5, bq, f6, f7, br, qU, f8, dS, f9, ga int32
	var gb, gc, qV, gd, dT, ge, gf, dU, qW, qX, gg, R, gh, qY, dV, qZ int32
	var gi, q0, q1, q2, q3, bb, bs, q4, gj, q5, gk, gl, bt, gm, gn, bu int32
	var q6, gp, dW, gq, gr, gs, gt, q7, gu, dX, gv, gw, dY, q8, q9, gx int32
	var S, gy, ra, dZ, rb, gz, bc, d0, bd, gA, rc, gB, rd, bv, gC, ci int32
	var cj, gD, gE, j, d1, bw, z, re, gF, rf, rg, rh, ri, bx, rj, gG int32
	var rk, gH, gI, by, gJ, gK, bz, rl, gL, d2, gM, gN, gO, gP, rm, gQ int32
	var d3, gR, gS, d4, rn, ro, gT, T, gU, rp, d5, rq, gV, rr, rs, rt int32
	var ru, be, bA, rv, gW, rw, gX, gY, bB, gZ, g0, bC, rx, g1, d6, g2 int32
	var g3, g4, g5, ry, g6, d7, g7, g8, d8, rz, rA, g9, U, ha, rB, d9 int32
	var rC, bD, ck, rD, rE, hb, rF, ea, rG, c, K, hc, rH, hd, rI, rJ int32
	var rK, rL, rM, rN, rO, he, cl, A, o, eb, hf, ec, hg, hh, bE, bf int32
	var hi, hj, ed, bF, p, ee, hk, ef, hl, hm, bG, bg, hn, ho, B, hp int32
	var eg, cm, d, e, hq, hr, bh, hs, ht, hu, hv, hw, rP, rQ, rR, rS int32
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, hx, eh, ei, hy, bH, hz int32
	var r3, r4, cn, hA, hB, bI, hC, ej, r5, r6, r7, co, hD, ek, r8, aH int32
	var hE, r9, hF, hG, el, hH, em, sa, sb, sc, sd, se, en, hI, sf, sg int32
	var sh, si, eo, hJ, hK, sj, sk, aI, bJ, ep, eq, sl, cp, er, hL, hM int32
	var es, hN, cq, sm, bi, sn, hO, cr, et, eu, cs, ct, ev, hP, bK, ew int32
	var V, so, ex, hQ, sp, hR, ey, ez, eA, eB, hS, g, hT, sq, sr, ss int32
	var st, su, sv, hU, hV, hW, eC, eD, cu, bL, eE, hX, sw, hY, sx, bj int32
	var bM, hZ, h0, eF, cv, h1, h2, eG, h3, h4, eH, h5, h6, h7, h8, cw int32
	var aJ, cx, cy, eI, h9, ia, ib, ic, cz, cA, cB, cC, cD, cE, cF, bN int32
	var eJ, id, sy, ie, eK, sz, ig, sA, ih, sB, eL, eM, sC, ii, eN, ij int32
	var h, ik, sD, sE, sF, sG, sH, sI, il, im, in, eO, eP, cG, bO, eQ int32
	var io, sJ, ip, sK, bk, bP, iq, ir, eR, cH, is, it, eS, iu, iv, eT int32
	var iw, ix, iy, iz, cI, aK, cJ, cK, eU, iA, iB, iC, iD, cL, cM, cN int32
	var cO, cP, cQ, cR, bQ, eV, iE, sL, iF, eW, sM, iG, sN, iH, sO, eX int32
	var eY, sP, iI, cS, cT, sQ, bl, iJ, iK, sR, iL, sS, iM, iN, sT, sU int32
	var eZ, iO, iP, e0, sV, iQ, iR, iS, iT, iU, cU, iV, cV, iW, e1, sW int32
	var sX, sY, iX, iY, cW, iZ, sZ, s0, e2, i0, e3, cX, s1, aL, i1, s2 int32
	var i2, i3, e4, i4, e5, s3, s4, s5, s6, s7, e6, i5, l, e7, s8, L int32
	var O, n, x, i6, i7, i8, cY, bR, s9, i9, e8, ja, bS, W, bT, jb int32
	var jc, jd, cZ, bU, ta, je, bV, jf, jg, c0, tb, tc, td, te, tf, tg int32
	var c1, c2, jh, ji, c3, e9, c4, fa, jj, jk, th, X, jl, ti, jm, c5 int32
	var jn, tj, aM, bm, jo, jp, tk, tl, jq, tm, tn, to, jr, tp, tq, js int32
	var jt, ju, jv, jw, jx, tr, jy, jz, jA, jB, c6, bW, ts, jC, jD, jE int32
	var jF, c7, bX, tt, jG, fb, jH, jI, jJ, tu, tv, v, r, fc, tw, jK int32
	var jL, jM, q, c8, jN, jO, jP, tx, ty, tz, w, P, tA, tB, tC, tD int32
	var tE, tF, s, jQ, jR, tG, bY, tH, t, c9, jS, jT, jU, jV, Y, jW int32
	var aN, aO, jX, jY, jZ, fd, da, Z, aa, j0, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, fe, j9, ka, kb, kc, kd, ab, ke, aP, aQ, kf, kg, kh, ff int32
	var db, ac, ad, ki, kj, kk, kl, km, kn, ko, kp, dc, kq, kr, ks, kt int32
	var ku, ae, kv, aR, aS, kw, kx, ky, fg, dd, af, ag, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, ah, kN, aT, aU, kO, kP int32
	var kQ, fh, de, ai, aj, kR, kS, kT, kU, kV, kW, kX, kY, ak, bZ, u int32
	var df, kZ, k0, k1, k2, al, k3, aV, aW, k4, k5, k6, fi, dg, am, an int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, fj, lg, lh, li, lj, lk, ao int32
	var ll, aX, aY, lm, ln, lo, fk, dh, ap, aq, lp, lq, lr, ls, lt, lu int32
	var lv, lw, di, lx, ly, lz, lA, lB, ar, lC, aZ, a0, lD, lE, lF, fl int32
	var dj, as, at, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, au, lU, a1, a2, lV, lW, lX, fm, dk, av, aw, lY, lZ, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, fn, dl, mb, mc, tI, tJ, tK, tL, tM, tN int32
	var tO, tP, tQ, tR, tS, tT, tU, dm, tV, dn, md, fo, tW, a3, me, tX int32
	var mf, mg, fp, mh, fq, tY, tZ, t0, t1, t2, do, b0, mi, t3, dp, dq int32
	var fr, fs, mj, bn, mk, ml, b1, dr, ax, ft, fu, a4, mm, mn, fv, mo int32
	var ds, mp, a5, mq, b2, t4, mr, ms, mt, b3, t5, mu, t6, mv, t7, mw int32
	var mx, t8, t9, ua, ub, dt, uc, my, b4, ud, ue, du, uf, dv, mz, fw int32
	var ug, a6, mA, uh, mB, mC, fx, mD, fy, ui, uj, uk, ul, um, un, uo int32
	var fz, up, uq, a7, fA, dw, dx, fB, fC, mE, fD, N, fE, Q, ur, fF int32
	var mF, us, ut, dy, fG, mG, fH, fI, fJ, uu, mH, uv, uw, ux, uy, mI int32
	var dz, i, a8, dA, mJ, uz, uA, uB, fK, uC, b5, dB, a9, mK, uD, mL int32
	var ba, mM, mN, b6, dC, mO, mP, fL, fM, mQ, mR, fN, dD, uE, uF, mS int32
	var dE, uG, uH, mT, b7, mU, fO, mV, mW, mX, mY, mZ, dF, dG, dH, fP int32
	var uI, m0, uJ, m1, uK, m2, uL, fQ, m3, m4, dI, uM, m5, m6, m7, m8 int32
	var uN, uO, uP, m9, uQ, b8, dJ, bo, dK, uR, uS int32
	var uT, uU, uV, uW, uX, uY, uZ, u0, b9, u1, u2, u3, u4, u5, u6, u7 int64
	var u8, u9, va, dL, na, vb, vc, nb, nc, vd, nd, ne, ve, vf, nf, ca int64
	var vg, ng, cb, vh, vi int64
	var fR, C, vj, vk, nh, vl, vm, ni, vn, vo, nj, vp, vq, nk, vr, vs float32
	var nl, vt, vu, nm, vv, vw, ay, nn, no, np, nq, nr, ns, nt, nu, vx float32
	var vy, nv, vz, vA, nw, vB, vC, nx, vD, vE, ny, vF, vG, nz, vH, vI float32
	var nA, vJ, vK, nB, vL, vM, nC, nD, nE, nF, nG, fS, D, vN, vO, nH float32
	var vP, vQ, nI, vR, vS, nJ, vT, vU, nK, vV, vW, nL, vX, vY, nM, vZ float32
	var v0, az, nN, nO, nP, nQ, nR, nS, nT, nU, v1, v2, nV, v3, v4, nW float32
	var v5, v6, nX, v7, v8, nY, v9, wa, nZ, wb, wc, n0, wd, we, n1, wf float32
	var wg, n2, n3, n4, n5, n6, fT, E, wh, wi, n7, wj, wk, n8, wl, wm float32
	var n9, wn, wo, oa, wp, wq, ob, wr, ws, oc, wt, wu, aA, od, oe, of float32
	var og, oh, oi, oj, ok, wv, ww, ol, wx, wy, om, wz, wA, on, wB, wC float32
	var oo, wD, wE, op, wF, wG, oq, wH, wI, or, wJ, wK, os, ot, ou, ov float32
	var ow, dM, F, wL, wM, ox, wN, wO, oy, wP, wQ, oz, wR, wS, oA, wT float32
	var wU, oB, wV, wW, oC, wX, wY, aB, oD, oE, oF, oG, oH, oI, oJ, oK float32
	var wZ, w0, oL, w1, w2, oM, w3, w4, oN, w5, w6, oO, w7, w8, oP, w9 float32
	var xa, oQ, xb, xc, oR, xd, xe, oS, oT, oU, oV, oW, fU, G, xf, xg float32
	var oX, xh, xi, oY, xj, xk, oZ, xl, xm, o0, xn, xo, o1, xp, xq, o2 float32
	var xr, xs, aC, o3, o4, o5, o6, o7, o8, o9, pa, xt, xu, pb, xv, xw float32
	var pc, xx, xy, pd, xz, xA, pe, xB, xC, pf, xD, xE, pg, xF, xG, ph float32
	var xH, xI, pi, pj, pk, pl, pm, pn, H, xJ, xK, po, xL, xM, pp, xN float32
	var xO, pq, xP, xQ, pr, xR, xS, ps, xT, xU, pt, xV, xW, aD, pu, pv float32
	var pw, px, py, pz, pA, pB, xX, xY, pC, xZ, x0, pD, x1, x2, pE, x3 float32
	var x4, pF, x5, x6, pG, x7, x8, pH, x9, ya, pI, yb, yc, pJ, pK, pL float32
	var pM, pN, pO, I, yd, ye, pP, yf, yg, pQ, yh, yi, pR, yj, yk, pS float32
	var yl, ym, pT, yn, yo, pU, yp, yq, aE, pV, pW, pX, pY, pZ, p0, p1 float32
	var p2, yr, ys, p3, yt, yu, p4, yv, yw, p5, yx, yy, p6, yz, yA, p7 float32
	var yB, yC, p8, yD, yE, p9, yF, yG, qa, qb, qc, qd, qe, qf, J, yH float32
	var yI, qg, yJ, yK, qh, yL, yM, qi, yN, yO, qj, yP, yQ, qk, yR, yS float32
	var ql, yT, yU, aF, qm, qn, qo, qp, qq, qr, qs, qt, yV, yW, qu, yX float32
	var yY, qv, yZ, y0, qw, y1, y2, qx, y3, y4, qy, y5, y6, qz, y7, y8 float32
	var qA, y9, za, qB, qC, qD, qE, qF, qG, zb, fV, zc, zd, ze float32
	_ = sl
	qH = l2
	dN = 0
	qI = m.G0
	f = qI - 96
	m.G0 = f
	qJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = qJ
	uT = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = uU
	qK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = qK
	m.StepsLeft = b - 1
	dO = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		goto ar
	}
	f2 = 2
	m.StepsLeft = b - 1
	Fn193(m, f2, f2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	uR = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	if uR != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b8))) = dK
	m.G0 = bo + 96
	m.StepsLeft = b
	return
t:
	rD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = rD
	uV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(fW))) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = uW
	rE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = rE
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hb != 3 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 25124728)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+76)))
	if rb != dZ&255 {
		bD = dQ
		ck = cf
		goto t
	}
	gz = k
	bc = dR
	d0 = 4
	bd = 3
	gA = cf
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if rc == bd-1 {
		goto aw
	}
	bv = gA
ax:
	*(*uint16)(unsafe.Add(a, uint32(d0+bv))) = uint16(gz)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bd
	if uint32(ce) <= uint32(bc) {
		bD = bd
		ck = bv
		goto t
	}
	gC = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(cd+bc<<(uint(gC)%32)))))
	cj = bc + gC
	if base.B2i32(ci&64512 != 55296)|base.B2i32(uint32(ce) <= uint32(cj)) != 0 {
		j = ci
		d1 = cj
		goto N
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(cd+cj<<1))))
	if gD&64512 != 56320 {
		j = ci
		d1 = cj
		goto N
	}
	gE = bc + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = gE
	j = ci<<10&1047552 | gD&1023 + 65536
	d1 = gE
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if z != 0 {
		goto ay
	}
az:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+64)))
	if rq != 0 {
		goto aA
	}
	gV = 65535
aB:
	if uint32(j) <= uint32(gV) {
		goto aC
	}
	be = bw + 24
	bA = *(*int32)(unsafe.Add(a, uint32(be)+16))
	rv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if uint32(j) < uint32(gW) {
		goto aD
	}
	U = bA - 2
i:
	if uint32(U) < uint32(bA) {
		goto aE
	}
	ha = bw + 68
aF:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	d9 = rB
O:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+76)))
	if rC == d9&255 {
		gz = j
		bc = d1
		d0 = d0 + 2
		bd = bd + 1
		gA = bv
		goto av
	}
	bD = bd
	ck = bv
	goto t
P:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+64)))
	if qZ != 0 {
		goto aG
	}
	gi = 65535
aH:
	if uint32(k) <= uint32(gi) {
		goto aI
	}
	bb = aG + 24
	bs = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	q4 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if uint32(k) < uint32(gj) {
		goto aJ
	}
	S = bs - 2
j:
	if uint32(S) < uint32(bs) {
		goto aK
	}
	gy = aG + 68
aL:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	dZ = ra
	goto x
Q:
	if dV&255 != 0 {
		dZ = dV
		goto x
	}
	goto P
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	qS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if uint32(k) < uint32(f3) {
		goto aN
	}
	R = bp - 2
k:
	if uint32(R) < uint32(bp) {
		goto aO
	}
	gh = y + 44
aP:
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	dV = qY
	goto Q
ar:
	*(*uint16)(unsafe.Add(a, uint32(dO))) = uint16(qH)
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dP
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dO
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dP
	qL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if qL&dP == 0 {
		b8 = l0
		dJ = l1
		bo = f
		dK = dN
		goto s
	}
	fW = l1 - -64
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	qM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fX = 2
	m.StepsLeft = b - 1
	Fn11168(m, f+32, fX, fX)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*uint16)(unsafe.Add(a, uint32(cf)+2)) = uint16(qM)
	dQ = 2
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dQ
	if uint32(ce) <= uint32(cc) {
		bD = dQ
		ck = cf
		goto t
	}
	fY = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cd+cc<<(uint(fY)%32)))))
	ch = cc + fY
	if base.B2i32(cg&64512 != 55296)|base.B2i32(uint32(ce) <= uint32(ch)) != 0 {
		k = cg
		dR = ch
		goto R
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(cd+ch<<1))))
	if fZ&64512 != 56320 {
		k = cg
		dR = ch
		goto R
	}
	f0 = cc + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f0
	k = cg<<10&1047552 | fZ&1023 + 65536
	dR = f0
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if y == 0 {
		goto P
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	if qN != 0 {
		goto aQ
	}
	f1 = 65535
aR:
	if uint32(f1) < uint32(k) {
		goto aM
	}
	qO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(y)))
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(qP+int32(uint32(k)>>5)&65534))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(qO+(qQ+k&63)))))
	dV = qR
	goto Q
aQ:
	f1 = 4095
	goto aR
S:
	R = gg + k&15
	goto k
aS:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	if qT != 0 {
		goto aT
	}
	f4 = 1020
aU:
	f5 = f4 + int32(uint32(k)>>14)
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(bq) <= uint32(f5) {
		R = bp - 1
		goto k
	}
	f6 = 1
	f7 = bp - f6
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(br+f5<<(uint(f6)%32)))))
	f8 = qU + int32(uint32(k)>>9)&31
	if uint32(bq) <= uint32(f8) {
		R = f7
		goto k
	}
	dS = int32(uint32(k) >> 4)
	f9 = dS & 31
	ga = int32(*(*int16)(unsafe.Add(a, uint32(br+f8<<1))))
	gb = ga & 65535
	if 0 <= ga {
		goto aV
	}
	gd = bp - 1
	dT = gb&32767 + (dS&24 | int32(uint32(f9)>>3))
	if uint32(bq) <= uint32(dT) {
		R = gd
		goto k
	}
	ge = dS & 7
	gf = ge + dT + 1
	if uint32(bq) <= uint32(gf) {
		R = gd
		goto k
	}
	dU = 1
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(br+gf<<(uint(dU)%32)))))
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(br+dT<<(uint(dU)%32)))))
	gg = qW | qX<<(uint(ge<<(uint(dU)%32)+2)%32)&196608
	goto S
aT:
	if uint32(f3) < 4097 {
		goto aS
	}
	f4 = 64
	goto aU
aV:
	gc = gb + f9
	if uint32(bq) <= uint32(gc) {
		R = f7
		goto k
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(br+gc<<1))))
	gg = qV
	goto S
aO:
	gh = qS + R
	goto aP
aG:
	gi = 4095
	goto aH
aI:
	q0 = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	q1 = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(q1+int32(uint32(k)>>5)&65534))))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q0+(q2+k&63)))))
	dZ = q3
	goto x
T:
	S = gx + k&15
	goto j
aW:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+40)))
	if q5 != 0 {
		goto aX
	}
	gk = 1020
aY:
	gl = gk + int32(uint32(k)>>14)
	bt = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if uint32(bt) <= uint32(gl) {
		S = bs - 1
		goto j
	}
	gm = 1
	gn = bs - gm
	bu = *(*int32)(unsafe.Add(a, uint32(bb)))
	q6 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+gl<<(uint(gm)%32)))))
	gp = q6 + int32(uint32(k)>>9)&31
	if uint32(bt) <= uint32(gp) {
		S = gn
		goto j
	}
	dW = int32(uint32(k) >> 4)
	gq = dW & 31
	gr = int32(*(*int16)(unsafe.Add(a, uint32(bu+gp<<1))))
	gs = gr & 65535
	if 0 <= gr {
		goto aZ
	}
	gu = bs - 1
	dX = gs&32767 + (dW&24 | int32(uint32(gq)>>3))
	if uint32(bt) <= uint32(dX) {
		S = gu
		goto j
	}
	gv = dW & 7
	gw = gv + dX + 1
	if uint32(bt) <= uint32(gw) {
		S = gu
		goto j
	}
	dY = 1
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+gw<<(uint(dY)%32)))))
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+dX<<(uint(dY)%32)))))
	gx = q8 | q9<<(uint(gv<<(uint(dY)%32)+2)%32)&196608
	goto T
aX:
	if uint32(gj) < 4097 {
		goto aW
	}
	gk = 64
	goto aY
aZ:
	gt = gs + gq
	if uint32(bt) <= uint32(gt) {
		S = gn
		goto j
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+gt<<1))))
	gx = q7
	goto T
aK:
	gy = q4 + S
	goto aL
aw:
	gB = 2
	m.StepsLeft = b - 1
	Fn11168(m, f+32, gB, gB)
	a = m.M
	b = m.StepsLeft
	rd = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bv = rd
	goto ax
ay:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if re != 0 {
		goto a0
	}
	gF = 65535
a1:
	if uint32(j) <= uint32(gF) {
		goto a2
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	rj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(j) < uint32(gG) {
		goto a3
	}
	T = bx - 2
l:
	if uint32(T) < uint32(bx) {
		goto a4
	}
	gU = z + 44
a5:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	d5 = rp
a6:
	if d5&255 != 0 {
		d9 = d5
		goto O
	}
	goto az
a0:
	gF = 4095
	goto a1
a2:
	rf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(z)))
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(rg+int32(uint32(j)>>5)&65534))))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(rf+(rh+j&63)))))
	d5 = ri
	goto a6
U:
	T = gT + j&15
	goto l
a7:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if rk != 0 {
		goto a8
	}
	gH = 1020
a9:
	gI = gH + int32(uint32(j)>>14)
	by = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(by) <= uint32(gI) {
		T = bx - 1
		goto l
	}
	gJ = 1
	gK = bx - gJ
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(bz+gI<<(uint(gJ)%32)))))
	gL = rl + int32(uint32(j)>>9)&31
	if uint32(by) <= uint32(gL) {
		T = gK
		goto l
	}
	d2 = int32(uint32(j) >> 4)
	gM = d2 & 31
	gN = int32(*(*int16)(unsafe.Add(a, uint32(bz+gL<<1))))
	gO = gN & 65535
	if 0 <= gN {
		goto ba
	}
	gQ = bx - 1
	d3 = gO&32767 + (d2&24 | int32(uint32(gM)>>3))
	if uint32(by) <= uint32(d3) {
		T = gQ
		goto l
	}
	gR = d2 & 7
	gS = gR + d3 + 1
	if uint32(by) <= uint32(gS) {
		T = gQ
		goto l
	}
	d4 = 1
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(bz+gS<<(uint(d4)%32)))))
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(bz+d3<<(uint(d4)%32)))))
	gT = rn | ro<<(uint(gR<<(uint(d4)%32)+2)%32)&196608
	goto U
a8:
	if uint32(gG) < 4097 {
		goto a7
	}
	gH = 64
	goto a9
ba:
	gP = gO + gM
	if uint32(by) <= uint32(gP) {
		T = gK
		goto l
	}
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(bz+gP<<1))))
	gT = rm
	goto U
a4:
	gU = rj + T
	goto a5
aA:
	gV = 4095
	goto aB
aC:
	rr = *(*int32)(unsafe.Add(a, uint32(bw)+36))
	rs = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(rs+int32(uint32(j)>>5)&65534))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rr+(rt+j&63)))))
	d9 = ru
	goto O
V:
	U = g9 + j&15
	goto i
bb:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(be)+40)))
	if rw != 0 {
		goto bc
	}
	gX = 1020
bd:
	gY = gX + int32(uint32(j)>>14)
	bB = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if uint32(bB) <= uint32(gY) {
		U = bA - 1
		goto i
	}
	gZ = 1
	g0 = bA - gZ
	bC = *(*int32)(unsafe.Add(a, uint32(be)))
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(bC+gY<<(uint(gZ)%32)))))
	g1 = rx + int32(uint32(j)>>9)&31
	if uint32(bB) <= uint32(g1) {
		U = g0
		goto i
	}
	d6 = int32(uint32(j) >> 4)
	g2 = d6 & 31
	g3 = int32(*(*int16)(unsafe.Add(a, uint32(bC+g1<<1))))
	g4 = g3 & 65535
	if 0 <= g3 {
		goto be
	}
	g6 = bA - 1
	d7 = g4&32767 + (d6&24 | int32(uint32(g2)>>3))
	if uint32(bB) <= uint32(d7) {
		U = g6
		goto i
	}
	g7 = d6 & 7
	g8 = g7 + d7 + 1
	if uint32(bB) <= uint32(g8) {
		U = g6
		goto i
	}
	d8 = 1
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(bC+g8<<(uint(d8)%32)))))
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(bC+d7<<(uint(d8)%32)))))
	g9 = rz | rA<<(uint(g7<<(uint(d8)%32)+2)%32)&196608
	goto V
bc:
	if uint32(gW) < 4097 {
		goto bb
	}
	gX = 64
	goto bd
be:
	g5 = g4 + g2
	if uint32(bB) <= uint32(g5) {
		U = g0
		goto i
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(bC+g5<<1))))
	g9 = ry
	goto V
aE:
	ha = rv + U
	goto aF
au:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = hb
	uX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = u0
	rF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = rF
	ea = 0
	rG = m.G0
	c = rG - 704
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ea
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ea
	if bD != 0 {
		goto bf
	}
	dz = l0
	i = l1
	a8 = f
	dA = dN
bg:
	mJ = a8 + 44
	uz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(mJ)+8)) = uz
	vh = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(mJ))) = vh
	m.G0 = c + 704
	uA = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if uA != 0 {
		goto bh
	}
bi:
	fK = i + 52
	uC = *(*int32)(unsafe.Add(a, uint32(a8)+52))
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = uC
	vi = *(*int64)(unsafe.Add(a, uint32(a8)+44))
	*(*int64)(unsafe.Add(a, uint32(fK))) = vi
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if b5 == 0 {
		b8 = dz
		dJ = i
		bo = a8
		dK = dA
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if a9 != 1 {
		goto bj
	}
bk:
	fN = b5 - base.B2i32(b5 != 0)
	if 536870912 <= uint32(fN) {
		goto bl
	}
	if b5 != 1 {
		goto bm
	}
	m6 = 4
	m7 = dA
	m8 = 0
bn:
	uN = *(*int32)(unsafe.Add(a, uint32(fK)))
	if uN != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = m8
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = m6
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = m7
	uO = *(*int32)(unsafe.Add(a, uint32(i)))
	uP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = dz
	dJ = uP
	bo = a8
	dK = uO & 1
	goto s
bf:
	K = f + 56
	hc = *(*int32)(unsafe.Add(a, uint32(K)+32))
	rH = *(*int32)(unsafe.Add(a, uint32(K)))
	hd = *(*int32)(unsafe.Add(a, uint32(K)+36))
	rI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	rK = *(*int32)(unsafe.Add(a, uint32(K)+24))
	rL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	rN = *(*int32)(unsafe.Add(a, uint32(K)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(K)+28))
	he = ea
	cl = bD
	A = ck
	b9 = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(o-3585) < 127 {
		goto br
	}
	eb = o & 2097024
	if eb == 3712 {
		goto bs
	}
	if uint32(o-4096) < 160 {
		goto bt
	}
	hf = 2
	if eb == 6016 {
		bE = hf
		goto u
	}
	ec = o & 2097120
	if ec == 6624 {
		bE = hf
		goto u
	}
	if base.B2i32(o&2097136 == 12784)|base.B2i32(eb == 11904)|(base.B2i32(uint32(o-12032) < 224)|base.B2i32(uint32(o-12352) < 192))|(base.B2i32(uint32(o-13008) < 47)|base.B2i32(uint32(o-13312) < 6592)|base.B2i32(uint32(o-19968) < 20992)) != 0 {
		goto y
	}
	if ec == 43488 {
		goto bu
	}
	if ec == 43616 {
		bE = 0
		goto u
	}
	if o == 127488 {
		goto y
	}
	hg = o & 2097150
	if base.B2i32(hg == 94192)|base.B2i32(hg == 94178)|(base.B2i32(uint32(o-63744) < 512)|base.B2i32(uint32(o-65382) < 56))|base.B2i32(uint32(o-110576) < 384) != 0 {
		goto y
	}
	if uint32(o-131072) <= 64031 {
		bE = 1
		goto u
	}
	if uint32(o-196608) < 4944 {
		goto bv
	}
	hh = 5
bw:
	bE = hh
u:
	bf = bE
n:
	hi = bf & 255
	hj = 0
	ed = hj
	bF = hj
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ed+A))))
	if uint32(p-3585) < 127 {
		goto by
	}
	ee = p & 2097024
	if ee == 3712 {
		goto bz
	}
	if uint32(p-4096) < 160 {
		goto bA
	}
	hk = 2
	if ee == 6016 {
		bG = hk
		goto v
	}
	ef = p & 2097120
	if ef == 6624 {
		bG = hk
		goto v
	}
	if base.B2i32(p&2097136 == 12784)|base.B2i32(ee == 11904)|(base.B2i32(uint32(p-12032) < 224)|base.B2i32(uint32(p-12352) < 192))|(base.B2i32(uint32(p-13008) < 47)|base.B2i32(uint32(p-13312) < 6592)|base.B2i32(uint32(p-19968) < 20992)) != 0 {
		goto z
	}
	if ef == 43488 {
		goto bB
	}
	if ef == 43616 {
		bG = 0
		goto v
	}
	if p == 127488 {
		goto z
	}
	hl = p & 2097150
	if base.B2i32(hl == 94192)|base.B2i32(hl == 94178)|(base.B2i32(uint32(p-63744) < 512)|base.B2i32(uint32(p-65382) < 56))|base.B2i32(uint32(p-110576) < 384) != 0 {
		goto z
	}
	if uint32(p-131072) <= 64031 {
		bG = 1
		goto v
	}
	if uint32(p-196608) < 4944 {
		goto bC
	}
	hm = 5
bD:
	bG = hm
v:
	bg = bG
o:
	if bg&255 != hi {
		goto bE
	}
	hn = 2
	ho = ed + hn
	if cl<<1 != ho {
		ed = ho
		bF = bF + 1
		goto bx
	}
	B = cl
	hp = hn
	eg = 0
bF:
	switch hi - 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto A
	default:
		cm = rH
		d = rL
	}
B:
	switch cm {
	case 0:
		do = d
		goto W
	default:
	case 2:
		goto A
	}
	e = c + 220
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+168)))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+166)))
	bh = hq * hr
	hs = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if uint32(bh) <= uint32(hs) {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788652)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	dz = l0
	i = l1
	a8 = f
	dA = dN
	goto bg
br:
	bf = 4
	goto n
bs:
	bf = 3
	goto n
bt:
	bf = 0
	goto n
y:
	bf = 1
	goto n
bu:
	bf = 0
	goto n
bv:
	hh = 1
	goto bw
bE:
	B = bF
	hp = A + bF<<1
	eg = cl - bF
	goto bF
by:
	bg = 4
	goto o
bz:
	bg = 3
	goto o
bA:
	bg = 0
	goto o
z:
	bg = 1
	goto o
bB:
	bg = 0
	goto o
bC:
	hm = 1
	goto bD
p:
	uy = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mI = uy + B
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = mI
	if eg != 0 {
		he = mI
		cl = eg
		A = hp
		b9 = cb
		goto bq
	}
	goto bL
A:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	up = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fz == up {
		goto bM
	}
bN:
	ux = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(ux+fz<<2))) = he + B
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fz + 1
	cb = b9
	goto p
bO:
	m.StepsLeft = b - 1
	Fn193(m, 4, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn193(m, 2, er)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn193(m, 2, iU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(do)))
	t3 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if t3 == 0 {
		goto bR
	}
	if b0 == 0 {
		fr = 1
		goto X
	}
	dp = b0 << 1
	m.StepsLeft = b - 1
	dq = Fn1061(m, dp)
	a = m.M
	b = m.StepsLeft
	if dq == 0 {
		goto bS
	}
	if dp == 0 {
		fr = dq
		goto X
	}
	base.MemoryCopy(m, dq, mi, dp)
	fr = dq
X:
	fs = fr
	mj = b0
bT:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 56
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = bn
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = mj
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = c + 88
	mk = b0
	ml = fs
	nf = b9
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = mk
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ml
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = b1
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = 1
	dr = b1
	ax = b1
	ft = b1
	fu = b1
	ca = nf
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(a4) < uint32(mm) {
		goto bV
	}
	if ax|ft != 0 {
		goto bW
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if t8 != 0 {
		goto bX
	}
bY:
	ua = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ua == 0 {
		cb = ca
		goto p
	}
	ub = *(*int32)(unsafe.Add(a, uint32(c)+176))
	m.StepsLeft = b - 1
	Fn1062(m, ub)
	a = m.M
	b = m.StepsLeft
	cb = ca
	goto p
bG:
	if hd == 0 {
		goto A
	}
	do = hd
	goto W
bJ:
	cm = rK
	d = rO
	goto B
bI:
	cm = rJ
	d = rN
	goto B
bH:
	cm = rI
	d = rM
	goto B
bZ:
	ht = *(*int32)(unsafe.Add(a, uint32(d)+152))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+92))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+148))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+188)))
	u1 = *(*int64)(unsafe.Add(a, uint32(d)+4))
	u2 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	u3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	u4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+54)))
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	u5 = *(*int64)(unsafe.Add(a, uint32(d)+60))
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+76)))
	u6 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	u7 = *(*int64)(unsafe.Add(a, uint32(d)+96))
	rW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+112)))
	u8 = *(*int64)(unsafe.Add(a, uint32(d)+116))
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+128)))
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+130)))
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+132)))
	u9 = *(*int64)(unsafe.Add(a, uint32(d)+136))
	va = *(*int64)(unsafe.Add(a, uint32(d)+172))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+184)))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = r2
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = va
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ht
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = u9
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = r1
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = r0
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = rZ
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = u8
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = rY
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = rX
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = rW
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = u7
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = u6
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = rV
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = rU
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = rT
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = u5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = rS
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = rR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = rQ
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u4
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u3
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(e))) = u1
	if rP != 0 {
		goto b0
	}
	hx = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = hx
	dL = 32
	na = base.I64_extend_i32_u(hr) | base.I64_extend_i32_u(hq)<<(uint(dL)%64)
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = na
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = ht + bh<<2
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = na
	eh = 65535
	ei = 16
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = base.I64_extend_i32_u(hw&eh) | base.I64_extend_i32_u(int32(uint32(hw)>>(uint(ei)%32)))<<(uint(dL)%64)
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = base.I64_extend_i32_u(hv&eh) | base.I64_extend_i32_u(int32(uint32(hv)>>(uint(ei)%32)))<<(uint(dL)%64)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(hu&eh) | base.I64_extend_i32_u(int32(uint32(hu)>>(uint(ei)%32)))<<(uint(dL)%64)
	hy = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if hy != 0 {
		goto b2
	}
	sR = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+496)) = uint16(sR)
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = A
	iL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = A + B<<(uint(iL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = c + 220
	m.StepsLeft = b - 1
	Fn515(m, c+8, c+496)
	a = m.M
	b = m.StepsLeft
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if sS&iL != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = 8589934592
E:
	l = c + 592
	e7 = c + 692
	s8 = m.G0
	L = s8 - 32
	m.G0 = L
	O = c + 220
	n = *(*int32)(unsafe.Add(a, uint32(O)+64))
	if 1073741823 < uint32(n) {
		goto w
	}
	x = n << 2
	if 2147483645 <= uint32(x) {
		goto w
	}
	if x == 0 {
		goto b4
	}
	i6 = 1
	nb = base.I64_extend_i32_u(i6) * base.I64_extend_i32_u(x)
	i7 = base.I32_wrap_i64(nb)
	if uint32(i6|x) < 65536 {
		cY = i7
		goto b5
	}
	if base.I32_wrap_i64(int64(uint64(nb)>>32)) != 0 {
		goto b6
	}
	i8 = i7
b7:
	cY = i8
b5:
	m.StepsLeft = b - 1
	bR = Fn1061(m, cY)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto Y
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(bR-4))))
	i9 = 0
	if base.B2i32(s9&3 == i9)|base.B2i32(cY == i9) != 0 {
		goto Y
	}
	base.MemoryFill(m, bR, int32(0), cY)
Y:
	if bR == 0 {
		goto b8
	}
	e8 = bR
	ja = base.B2i32(n == 0)
b9:
	bS = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	W = bS * n
	if 1073741823 < uint32(W) {
		goto w
	}
	bT = W << 2
	if 2147483645 <= uint32(bT) {
		goto w
	}
	if bT == 0 {
		goto ca
	}
	jb = 1
	nc = base.I64_extend_i32_u(jb) * base.I64_extend_i32_u(bT)
	jc = base.I32_wrap_i64(nc)
	if uint32(jb|bT) < 65536 {
		cZ = jc
		goto cb
	}
	if base.I32_wrap_i64(int64(uint64(nc)>>32)) != 0 {
		goto cc
	}
	jd = jc
cd:
	cZ = jd
cb:
	m.StepsLeft = b - 1
	bU = Fn1061(m, cZ)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto Z
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(bU-4))))
	je = 0
	if base.B2i32(ta&3 == je)|base.B2i32(cZ == je) != 0 {
		goto Z
	}
	base.MemoryFill(m, bU, int32(0), cZ)
Z:
	if bU == 0 {
		goto ce
	}
	bV = bU
	jf = W
cf:
	jg = bS << 1
	c0 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if bS != 0 {
		goto cg
	}
ch:
	tr = *(*int32)(unsafe.Add(a, uint32(e7)))
	if x == 0 {
		goto ci
	}
	jz = 1
	nd = base.I64_extend_i32_u(jz) * base.I64_extend_i32_u(x)
	jA = base.I32_wrap_i64(nd)
	if uint32(jz|x) < 65536 {
		c6 = jA
		goto cj
	}
	if base.I32_wrap_i64(int64(uint64(nd)>>32)) != 0 {
		goto ck
	}
	jB = jA
cl:
	c6 = jB
cj:
	m.StepsLeft = b - 1
	bW = Fn1061(m, c6)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto aa
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(bW-4))))
	jC = 0
	if base.B2i32(ts&3 == jC)|base.B2i32(c6 == jC) != 0 {
		goto aa
	}
	base.MemoryFill(m, bW, int32(0), c6)
aa:
	if bW == 0 {
		goto F
	}
	jD = 1
	ne = base.I64_extend_i32_u(jD) * base.I64_extend_i32_u(x)
	jE = base.I32_wrap_i64(ne)
	if uint32(jD|x) < 65536 {
		c7 = jE
		goto cm
	}
	if base.I32_wrap_i64(int64(uint64(ne)>>32)) != 0 {
		goto cn
	}
	jF = jE
co:
	c7 = jF
cm:
	m.StepsLeft = b - 1
	bX = Fn1061(m, c7)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto ab
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(bX-4))))
	jG = 0
	if base.B2i32(tt&3 == jG)|base.B2i32(c7 == jG) != 0 {
		goto ab
	}
	base.MemoryFill(m, bX, int32(0), c7)
ab:
	if bX == 0 {
		goto F
	}
	fb = n
	jH = bX
	jI = bW
cp:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jJ
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = jg + c0
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = tr
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = c0
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = c0
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = jI
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = fb
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = jH
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fb
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = base.I64_extend_i32_u(bS) | base.I64_extend_i32_u(n)<<32
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(l))) = jf
	if ja == jJ {
		goto cq
	}
cr:
	m.G0 = L + 32
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = 0
	base.MemoryCopy(m, c+412, l, int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = c + 88
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c)+488))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = tu + 1
	fR = float32(0)
	tv = m.G0
	v = tv - 48
	m.G0 = v
	r = c + 412
	fc = *(*int32)(unsafe.Add(a, uint32(r)+60))
	tw = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if fc == tw {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = fc + 2
	jK = *(*int32)(unsafe.Add(a, uint32(r)+72))
	jL = 1
	jM = jK + jL
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = jM
	q = *(*int32)(unsafe.Add(a, uint32(r)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(fc))))
	jO = c8 * (jN + jL)
	jP = jN * c8
	if uint32(jO) < uint32(jP) {
		goto ad
	}
	tx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(tx) < uint32(jO) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c8
	ty = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ty + jP<<2
	tz = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = tz
	w = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = w
	P = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = P
	tA = *(*int32)(unsafe.Add(a, uint32(r)+40))
	tB = *(*int32)(unsafe.Add(a, uint32(r)+44))
	tC = *(*int32)(unsafe.Add(a, uint32(q)+32))
	tD = *(*int32)(unsafe.Add(a, uint32(q)+36))
	tE = *(*int32)(unsafe.Add(a, uint32(q)+52))
	tF = *(*int32)(unsafe.Add(a, uint32(q)+56))
	ve = *(*int64)(unsafe.Add(a, uint32(q)+80))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(q)+72))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = vf
	m.StepsLeft = b - 1
	Fn508(m, v+8, v+20, tA, tB, tC, tD, tE, tF, v+32)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	jQ = jM * s
	jR = jK * s
	if uint32(jQ) < uint32(jR) {
		goto ae
	}
	tG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(tG) < uint32(jQ) {
		goto ae
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+144))
	tH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(q)+156))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+148))
	if uint32(t) <= uint32(c9) {
		goto ct
	}
	fS = fR
cu:
	j8 = 0
	fe = t << 1
	if base.B2i32(t < j8)|base.B2i32(uint32(c9) < uint32(fe)) == j8 {
		goto cv
	}
	fT = fR
cw:
	dc = t * 3
	if uint32(dc) < uint32(fe) {
		dM = float32(0)
		goto af
	}
	if uint32(c9) < uint32(dc) {
		dM = float32(0)
		goto af
	}
	kq = bY + fe<<2
	E = float32(0)
	kr = t & 536870904
	ks = 7
	kt = t & ks
	ku = w & ks
	if uint32(kt) < uint32(ku) {
		goto cx
	}
	ae = ku
cy:
	if ae == 0 {
		aA = math.Float32frombits(uint32(0x80000000))
		goto a
	}
	kv = 2
	aR = kq + kr<<(uint(kv)%32)
	wh = *(*float32)(unsafe.Add(a, uint32(aR)))
	aS = P + w&536870904<<(uint(kv)%32)
	wi = *(*float32)(unsafe.Add(a, uint32(aS)))
	n7 = base.F32_mul(wh, wi)
	if ae == 1 {
		aA = n7
		goto a
	}
	wj = *(*float32)(unsafe.Add(a, uint32(aR)+4))
	wk = *(*float32)(unsafe.Add(a, uint32(aS)+4))
	n8 = base.F32_add(n7, base.F32_mul(wj, wk))
	if ae == 2 {
		aA = n8
		goto a
	}
	wl = *(*float32)(unsafe.Add(a, uint32(aR)+8))
	wm = *(*float32)(unsafe.Add(a, uint32(aS)+8))
	n9 = base.F32_add(n8, base.F32_mul(wl, wm))
	if ae == 3 {
		aA = n9
		goto a
	}
	wn = *(*float32)(unsafe.Add(a, uint32(aR)+12))
	wo = *(*float32)(unsafe.Add(a, uint32(aS)+12))
	oa = base.F32_add(n9, base.F32_mul(wn, wo))
	if ae == 4 {
		aA = oa
		goto a
	}
	wp = *(*float32)(unsafe.Add(a, uint32(aR)+16))
	wq = *(*float32)(unsafe.Add(a, uint32(aS)+16))
	ob = base.F32_add(oa, base.F32_mul(wp, wq))
	if ae == 5 {
		aA = ob
		goto a
	}
	wr = *(*float32)(unsafe.Add(a, uint32(aR)+20))
	ws = *(*float32)(unsafe.Add(a, uint32(aS)+20))
	oc = base.F32_add(ob, base.F32_mul(wr, ws))
	if ae == 6 {
		aA = oc
		goto a
	}
	wt = *(*float32)(unsafe.Add(a, uint32(aR)+24))
	wu = *(*float32)(unsafe.Add(a, uint32(aS)+24))
	aA = base.F32_add(oc, base.F32_mul(wt, wu))
a:
	kw = 3
	kx = int32(uint32(kr) >> (uint(kw) % 32))
	ky = int32(uint32(w) >> (uint(kw) % 32))
	if uint32(kx) < uint32(ky) {
		goto cz
	}
	fg = ky
cA:
	if fg != 0 {
		goto cB
	}
	ot = E
	ou = E
	ov = E
	ow = float32(0)
cC:
	dM = base.F32_add(base.F32_add(ot, base.F32_add(ou, base.F32_add(ov, base.F32_add(aA, ow)))), float32(0))
af:
	kH = t << 2
	if base.B2i32(uint32(kH) < uint32(dc))|base.B2i32(uint32(c9) < uint32(kH)) == 0 {
		goto cD
	}
	fU = fR
cE:
	ak = tH + jR<<2
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+160))
	u = *(*int32)(unsafe.Add(a, uint32(q)+172))
	df = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if uint32(u) <= uint32(df) {
		goto cF
	}
	pn = fS
cG:
	lf = 0
	fj = u << 1
	if base.B2i32(u < lf)|base.B2i32(uint32(df) < uint32(fj)) == lf {
		goto cH
	}
	pO = fT
cI:
	di = u * 3
	if base.B2i32(uint32(di) < uint32(fj))|base.B2i32(uint32(df) < uint32(di)) == 0 {
		goto cJ
	}
	qf = dM
cK:
	lO = u << 2
	if base.B2i32(uint32(lO) < uint32(di))|base.B2i32(uint32(df) < uint32(lO)) == 0 {
		goto cL
	}
	qG = fU
cM:
	l9 = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if l9 == 0 {
		goto ag
	}
	ma = 1
	fn = l9 - ma
	if base.B2i32(fn == 0)|base.B2i32(fn == ma)|base.B2i32(fn == 2) != 0 {
		goto ag
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+176))
	zb = *(*float32)(unsafe.Add(a, uint32(dl)+8))
	fV = base.F32_add(zb, qf)
	zc = *(*float32)(unsafe.Add(a, uint32(dl)))
	zd = *(*float32)(unsafe.Add(a, uint32(dl)+4))
	ze = *(*float32)(unsafe.Add(a, uint32(dl)+12))
	mb = base.F32_gt(fV, base.F32_add(zc, pn)) & base.F32_gt(fV, base.F32_add(zd, pO)) & base.F32_gt(fV, base.F32_add(ze, qG))
cN:
	m.G0 = v + 48
	mc = mb & 255
	if mc != 0 {
		goto cO
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+480))
	tR = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if tQ != tR {
		goto ac
	}
cP:
	tS = *(*int32)(unsafe.Add(a, uint32(c)+492))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(c)+488))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	tV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if dm == tV {
		goto cQ
	}
cR:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(t2+dm<<2))) = tT + tU
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dm + 1
	goto ac
bK:
	if base.B2i32(uint32(bh<<1) <= uint32(hs))&base.B2i32(0 <= bh) != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788668)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	hx = hc
	goto b1
b2:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+588)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 56
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = hy
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+548)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = bH
	hz = c + 496
	m.StepsLeft = b - 1
	Fn513(m, c+40, hz)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r3 == 1 {
		goto cS
	}
	eo = 0
	hJ = 4
	hK = 1
	sj = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if sj == eo {
		aI = eo
		bJ = hJ
		ep = hK
		goto ah
	}
	sk = *(*int32)(unsafe.Add(a, uint32(c)+552))
	m.StepsLeft = b - 1
	Fn1062(m, sk)
	a = m.M
	b = m.StepsLeft
	aI = eo
	bJ = hJ
	ep = hK
ah:
	eq = aI - 1
	sl = base.B2i32(uint32(aI) < 2)
	if uint32(aI) < 2 {
		goto cT
	}
	cp = eq
cU:
	if cp < 0 {
		goto C
	}
	er = cp << 1
	if 2147483647 <= uint32(er) {
		goto C
	}
	if cp == 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	hL = Fn1061(m, er)
	a = m.M
	b = m.StepsLeft
	if hL == 0 {
		goto bP
	}
	hM = eq
	es = hL
cW:
	if uint32(aI) < 2 {
		goto cX
	}
	hN = 2
	cq = *(*int32)(unsafe.Add(a, uint32(c)+220))
	sm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+232))
	sn = *(*int32)(unsafe.Add(a, uint32(c)+228))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+224))
	cr = 0
	et = sm
	eu = bJ
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if uint32(cs) < uint32(et) {
		bl = bi
		goto m
	}
	if base.B2i32(hO == 0)|base.B2i32(uint32(B) < uint32(cs)) != 0 {
		bl = bi
		goto m
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if ct == 0 {
		bl = bi
		goto m
	}
	ev = 1
	hP = ct << (uint(ev) % 32)
	bK = 0
	ew = ct
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(uint32(ew-bK)>>1) + bK
	if V != 0 {
		goto c0
	}
	ex = 0
c1:
	hQ = V + 1
	if ct != hQ {
		goto c2
	}
	hR = hO - hP
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = A + cs<<(uint(ev)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = A + et<<(uint(ev)%32)
	ey = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+632)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = ey
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = ey
	ez = hR - ex
	eA = ex + (cq + hP)
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez == 0 {
		goto c5
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	hS = c + 24
	g = c + 592
	hT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	sr = *(*int32)(unsafe.Add(a, uint32(g)))
	ss = *(*int32)(unsafe.Add(a, uint32(g)+44))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(g)+42)))
	su = int32(*(*uint16)(unsafe.Add(a, uint32(g)+40)))
	sv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(g)+48))
	hV = base.B2i32(hT == sq)
	hW = sr
	eC = sv
	eD = hT
	cu = st
	bL = ss
	eE = su
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hW&1 != 0 {
		goto c7
	}
c8:
	if eE == 2 {
		goto ai
	}
	sw = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(sw)
	if eE&1 != 0 {
		goto c9
	}
	if bL == hU {
		goto ai
	}
	hY = bL + 2
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = hY
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	bj = hY
	bM = sx
da:
	if bM&63488 == 55296 {
		goto db
	}
	h2 = 0
	eG = bM & 65535
	if uint32(eG) < 128 {
		goto dc
	}
	h3 = eG
	h4 = h2
dd:
	h6 = h3
	h7 = bj
	h8 = h4
de:
	cw = cu
	aJ = h6
	cx = h7
	cy = h8
df:
	eI = aJ&63 | -128
	h9 = int32(uint32(aJ) >> 6)
	if uint32(aJ) <= 2047 {
		goto dg
	}
	ib = int32(uint32(aJ) >> 12)
	ic = h9&63 | -128
	if uint32(aJ) <= 65535 {
		goto dh
	}
	cz = ic
	cA = ib&63 | -128
	cB = int32(uint32(aJ)>>18) | 240
	cC = eI << 24
	cD = cw
	cE = cx
	cF = cy
	bN = 4
G:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	eJ = 255
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cB&eJ | (cz&eJ<<16 | cC | cA&eJ<<8)
	id = 0
	hV = id
	hW = 1
	eC = bN
	eD = id
	cu = cD
	bL = cE
	eE = cF
	goto c6
cS:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	cn = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = r4
	hA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = hA
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = cn
	hB = 4
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = hB
	base.MemoryCopy(m, c+592, hz, int32(96))
	bI = hA
	hC = cn
	ej = hB
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn513(m, c+32, c+592)
	a = m.M
	b = m.StepsLeft
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if r5 != 1 {
		goto dj
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+692))
	if r7 == bI {
		goto dk
	}
	en = hC
dl:
	*(*int32)(unsafe.Add(a, uint32(en+ej))) = r6
	hI = bI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = hI
	bI = hI
	hC = en
	ej = ej + 4
	goto di
dj:
	sf = *(*int32)(unsafe.Add(a, uint32(c)+644))
	if sf != 0 {
		goto dm
	}
dn:
	sh = *(*int32)(unsafe.Add(a, uint32(c)+696))
	si = *(*int32)(unsafe.Add(a, uint32(c)+692))
	aI = bI
	bJ = sh
	ep = base.B2i32(si == 0)
	goto ah
dk:
	co = c + 692
	hD = 1
	ek = 4
	r8 = m.G0
	aH = r8 - 16
	m.G0 = aH
	hE = *(*int32)(unsafe.Add(a, uint32(co)))
	r9 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	hF = bI + hD
	hG = hE << (uint(hD) % 32)
	if uint32(hG) < uint32(hF) {
		goto do
	}
	el = hG
dp:
	hH = 4
	if uint32(hH) < uint32(el) {
		goto dq
	}
	em = hH
dr:
	m.StepsLeft = b - 1
	Fn477(m, aH+ek, hE, r9, em, ek, ek)
	a = m.M
	b = m.StepsLeft
	sa = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if sa == 1 {
		goto ds
	}
	sd = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = em
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = sd
	m.G0 = aH + 16
	se = *(*int32)(unsafe.Add(a, uint32(c)+696))
	en = se
	goto dl
do:
	el = hF
	goto dp
dq:
	em = el
	goto dr
ds:
	sb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	sc = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.StepsLeft = b - 1
	Fn191(m, sb, sc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	sg = *(*int32)(unsafe.Add(a, uint32(c)+648))
	m.StepsLeft = b - 1
	Fn1062(m, sg)
	a = m.M
	b = m.StepsLeft
	goto dn
cT:
	cp = 0
	goto cU
cV:
	hM = 0
	es = 2
	goto cW
cX:
	iK = 0
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = iK
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = hM
	if ep != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto E
du:
	iK = eq
	goto dt
m:
	iJ = 1
	*(*uint16)(unsafe.Add(a, uint32(es+cr<<(uint(iJ)%32)))) = uint16(bl)
	if cr != aI-hN {
		cr = cr + iJ
		et = cs
		eu = eu + 4
		goto cY
	}
	goto du
dv:
	if uint32(bi) <= uint32(V) {
		bl = bi
		goto m
	}
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(sn+V<<1))))
	bl = sQ
	goto m
dw:
	bl = bi
	goto m
c0:
	so = int32(*(*uint16)(unsafe.Add(a, uint32(cq+V<<1))))
	ex = so
	goto c1
c2:
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(cq+hN+V<<1))))
	hR = sp
	goto c3
H:
	if uint32(cS) < uint32(cT) {
		bK = cS
		ew = cT
		goto cZ
	}
	goto dw
dx:
	cS = hQ
	cT = ew
	goto H
aj:
	switch iI & 255 {
	case 0:
		goto dv
	case 1:
		cS = bK
		cT = V
		goto H
	default:
		goto dx
	}
c5:
	ij = c + 16
	h = c + 592
	ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(h)))
	sF = *(*int32)(unsafe.Add(a, uint32(h)+44))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+42)))
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+40)))
	sI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	il = *(*int32)(unsafe.Add(a, uint32(h)+48))
	im = base.B2i32(ik == sD)
	in = sE
	eO = sI
	eP = ik
	cG = sG
	bO = sF
	eQ = sH
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if in&1 != 0 {
		goto dz
	}
dA:
	if eQ == 2 {
		goto ak
	}
	sJ = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+40)) = uint16(sJ)
	if eQ&1 != 0 {
		goto dB
	}
	if bO == il {
		goto ak
	}
	ip = bO + 2
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ip
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	bk = ip
	bP = sK
dC:
	if bP&63488 == 55296 {
		goto dD
	}
	it = 0
	eS = bP & 65535
	if uint32(eS) < 128 {
		goto dE
	}
	iu = eS
	iv = it
dF:
	ix = iu
	iy = bk
	iz = iv
dG:
	cI = cG
	aK = ix
	cJ = iy
	cK = iz
dH:
	eU = aK&63 | -128
	iA = int32(uint32(aK) >> 6)
	if uint32(aK) <= 2047 {
		goto dI
	}
	iC = int32(uint32(aK) >> 12)
	iD = iA&63 | -128
	if uint32(aK) <= 65535 {
		goto dJ
	}
	cL = iD
	cM = iC&63 | -128
	cN = int32(uint32(aK)>>18) | 240
	cO = eU << 24
	cP = cI
	cQ = cJ
	cR = cK
	bQ = 4
I:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	eV = 255
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cN&eV | (cL&eV<<16 | cO | cM&eV<<8)
	iE = 0
	im = iE
	in = 1
	eO = bQ
	eP = iE
	cG = cP
	bO = cQ
	eQ = cR
	goto dy
dK:
	iI = base.B2i32(uint32(eN) < uint32(eB)) - base.B2i32(uint32(eB) < uint32(eN))
	goto aj
dL:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if sC == 0 {
		cS = bK
		cT = V
		goto H
	}
	ii = 1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if eN == eB {
		ez = ez - ii
		eA = eA + ii
		goto c4
	}
	goto dK
J:
	*(*uint8)(unsafe.Add(a, uint32(hS)+1)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(eM)
	goto dL
dM:
	ih = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eD + ih
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(eD+(c+604)))))
	eL = sB
	eM = ih
	goto J
dN:
	sy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if sy == 1 {
		goto dO
	}
dP:
	eL = g
	eM = 0
	goto J
c7:
	if eC != 0 {
		goto dQ
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c8
dQ:
	hX = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eC - hX
	if hV&hX == 0 {
		goto dM
	}
	goto dR
ai:
	goto dN
dS:
	h5 = 1023
	h6 = cv&h5 | bM&h5<<10 + 65536
	h7 = eF
	h8 = h0
	goto de
dc:
	eH = 0
	cz = eH
	cA = eH
	cB = eG
	cC = eH
	cD = cu
	cE = bj
	cF = h2
	bN = 1
	goto G
c9:
	bj = bL
	bM = cu
	goto da
db:
	hZ = 65533
	h0 = 0
	if base.B2i32(bj == hU)|base.B2i32(56319 < uint32(bM&65535)) != 0 {
		h3 = hZ
		h4 = h0
		goto dd
	}
	eF = bj + 2
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = eF
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if 64511 < uint32((cv - -8192)&65535) {
		goto dS
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+42)) = uint16(cv)
	h1 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(h1)
	cw = cv
	aJ = hZ
	cx = eF
	cy = h1
	goto df
dg:
	ia = 0
	cz = ia
	cA = eI
	cB = h9 | 192
	cC = ia
	cD = cw
	cE = cx
	cF = cy
	bN = 2
	goto G
dh:
	cz = eI
	cA = ic
	cB = ib | 224
	cC = 0
	cD = cw
	cE = cx
	cF = cy
	bN = 3
	goto G
dO:
	ie = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if ie == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ie - 1
	eK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	sz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if eK != sz {
		ig = 1
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = eK + ig
		sA = int32(*(*uint8)(unsafe.Add(a, uint32(g+eK)+32)))
		eL = sA
		eM = ig
		goto J
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto dP
dU:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	iI = 0 - sP&1
	goto aj
K:
	*(*uint8)(unsafe.Add(a, uint32(ij)+1)) = uint8(eX)
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(eY)
	goto dU
dV:
	iH = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eP + iH
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(eP+(c+604)))))
	eX = sO
	eY = iH
	goto K
dW:
	sL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if sL == 1 {
		goto dX
	}
dY:
	eX = h
	eY = 0
	goto K
dz:
	if eO != 0 {
		goto dZ
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto dA
dZ:
	io = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eO - io
	if im&io == 0 {
		goto dV
	}
	goto d0
ak:
	goto dW
d1:
	iw = 1023
	ix = cH&iw | bP&iw<<10 + 65536
	iy = eR
	iz = ir
	goto dG
dE:
	eT = 0
	cL = eT
	cM = eT
	cN = eS
	cO = eT
	cP = cG
	cQ = bk
	cR = it
	bQ = 1
	goto I
dB:
	bk = bO
	bP = cG
	goto dC
dD:
	iq = 65533
	ir = 0
	if base.B2i32(bk == il)|base.B2i32(56319 < uint32(bP&65535)) != 0 {
		iu = iq
		iv = ir
		goto dF
	}
	eR = bk + 2
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = eR
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if 64511 < uint32((cH - -8192)&65535) {
		goto d1
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(cH)
	is = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+40)) = uint16(is)
	cI = cH
	aK = iq
	cJ = eR
	cK = is
	goto dH
dI:
	iB = 0
	cL = iB
	cM = eU
	cN = iA | 192
	cO = iB
	cP = cI
	cQ = cJ
	cR = cK
	bQ = 2
	goto I
dJ:
	cL = eU
	cM = iD
	cN = iC | 224
	cO = 0
	cP = cI
	cQ = cJ
	cR = cK
	bQ = 3
	goto I
dX:
	iF = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if iF == 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = iF - 1
	eW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	sM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if eW != sM {
		iG = 1
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = eW + iG
		sN = int32(*(*uint8)(unsafe.Add(a, uint32(h+eW)+32)))
		eX = sN
		eY = iG
		goto K
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto dY
b3:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+500))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+504))
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+496)))
	if sT != 1 {
		eZ = 0
		goto al
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+498)))
	if sU&63488 != 55296 {
		eZ = 1
		goto al
	}
	eZ = base.B2i32(iN == iM)
al:
	iO = iN - iM
	iP = 1
	e0 = eZ + (int32(uint32(iO)>>(uint(iP)%32))&iP + int32(uint32(iO)>>2))
	if 1073741823 <= uint32(e0) {
		goto C
	}
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	iQ = 3
	if uint32(e0) <= uint32(iQ) {
		goto d3
	}
	iR = e0
d4:
	iS = 1
	iT = iR + iS
	iU = iT << (uint(iS) % 32)
	m.StepsLeft = b - 1
	cU = Fn1061(m, iU)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto bQ
	}
	*(*uint16)(unsafe.Add(a, uint32(cU))) = uint16(sV)
	iV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = iV
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = iT
	vb = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = vc
	cV = iV
	iW = cU
	e1 = 2
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn515(m, c, c+592)
	a = m.M
	b = m.StepsLeft
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if sW&1 == 0 {
		goto E
	}
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	sY = *(*int32)(unsafe.Add(a, uint32(c)+692))
	if sY == cV {
		goto d6
	}
	e6 = iW
d7:
	*(*uint16)(unsafe.Add(a, uint32(e6+e1))) = uint16(sX)
	i5 = cV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = i5
	cV = i5
	iW = e6
	e1 = e1 + 2
	goto d5
d3:
	iR = iQ
	goto d4
d6:
	iX = *(*int32)(unsafe.Add(a, uint32(c)+596))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+600))
	cW = c + 692
	iZ = 0
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+592)))
	if sZ&1 == iZ {
		e2 = iZ
		goto am
	}
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+594)))
	if s0&63488 != 55296 {
		e2 = 1
		goto am
	}
	e2 = base.B2i32(iY == iX)
am:
	i0 = iY - iX
	e3 = 2
	cX = 1
	s1 = m.G0
	aL = s1 - 16
	m.G0 = aL
	i1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	s2 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	i2 = cV + (e2 + (int32(uint32(i0)>>(uint(e3)%32)) + int32(uint32(i0)>>(uint(cX)%32))&cX) + cX)
	i3 = i1 << (uint(cX) % 32)
	if uint32(i3) < uint32(i2) {
		goto d8
	}
	e4 = i3
d9:
	i4 = 4
	if uint32(i4) < uint32(e4) {
		goto ea
	}
	e5 = i4
eb:
	m.StepsLeft = b - 1
	Fn477(m, aL+4, i1, s2, e5, e3, e3)
	a = m.M
	b = m.StepsLeft
	s3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if s3 == 1 {
		goto ec
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e5
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = s6
	m.G0 = aL + 16
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+696))
	e6 = s7
	goto d7
d8:
	e4 = i2
	goto d9
ea:
	e5 = e4
	goto eb
ec:
	s4 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	s5 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m.StepsLeft = b - 1
	Fn191(m, s4, s5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn193(m, 4, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	goto F
b4:
	e8 = 4
	ja = 1
	goto b9
b6:
	i8 = -1
	goto b7
ce:
	m.StepsLeft = b - 1
	Fn193(m, 4, bT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	bV = 4
	jf = 0
	goto cf
cc:
	jd = -1
	goto cd
ed:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788636)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788620)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	tb = *(*int32)(unsafe.Add(a, uint32(O)+112))
	tc = *(*int32)(unsafe.Add(a, uint32(O)+108))
	td = *(*int32)(unsafe.Add(a, uint32(O)+92))
	te = *(*int32)(unsafe.Add(a, uint32(O)+88))
	tf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	tg = *(*int32)(unsafe.Add(a, uint32(O)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+28))
	c2 = jg - 2
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(c2+c0))))
	ji = 1
	c3 = int32(uint32(c2) >> (uint(ji) % 32))
	e9 = c3 + ji
	if uint32(bS) <= uint32(e9) {
		goto q
	}
	c4 = n * e9
	fa = n * c3
	if base.B2i32(uint32(c4) < uint32(fa))|base.B2i32(uint32(W) < uint32(c4)) != 0 {
		goto q
	}
	jj = (c3 + 2) * n
	if base.B2i32(uint32(jj) < uint32(c4))|base.B2i32(uint32(W) < uint32(jj)) != 0 {
		goto q
	}
	if uint32(fa) <= uint32(W-n) {
		goto eg
	}
	th = m.G0
	X = th - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 43
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 25124568
	jl = 1
	*(*uint16)(unsafe.Add(a, uint32(X)+28)) = uint16(jl)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 22788684
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = X + 12
	ti = m.G0
	jm = 16
	c5 = ti - jm
	m.G0 = c5
	jn = X + 20
	vd = *(*int64)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = jn
	*(*int64)(unsafe.Add(a, uint32(c5)+4)) = vd
	tj = m.G0
	aM = tj - jm
	m.G0 = aM
	bm = c5 + 4
	jo = *(*int32)(unsafe.Add(a, uint32(bm)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	if jp&jl != 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bm
	to = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+8)))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+9)))
	m.StepsLeft = b - 1
	Fn535(m, aM, 25335264, to, tp, tq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	goto ch
q:
	js = c1 * (jh + 1)
	jt = c1 * jh
	if base.B2i32(uint32(js) < uint32(jt))|base.B2i32(uint32(tg) < uint32(js)) != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = tf + jt<<2
	ju = n * e9
	jv = n * c3
	if base.B2i32(uint32(ju) < uint32(jv))|base.B2i32(uint32(W) < uint32(ju)) != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = n
	jw = 2
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bV + jv<<(uint(jw)%32)
	m.StepsLeft = b - 1
	Fn508(m, L+8, L+20, e8, n, te, td, tc, tb, c+348)
	a = m.M
	b = m.StepsLeft
	jx = c2 - jw
	if jx != -2 {
		c2 = jx
		goto ef
	}
	goto ei
eg:
	if x == 0 {
		goto q
	}
	jk = 2
	base.MemoryCopy(m, bV+fa<<(uint(jk)%32), bV+c4<<(uint(jk)%32), x)
	goto q
eh:
	tk = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = int32(uint32(jp) >> 1)
	*(*int32)(unsafe.Add(a, uint32(aM))) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+8)))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+9)))
	m.StepsLeft = b - 1
	Fn535(m, aM, 25335236, tl, tm, tn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	jy = 4
	fb = 0
	jH = jy
	jI = jy
	goto cp
ck:
	jB = -1
	goto cl
cn:
	jF = -1
	goto co
cq:
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
	goto cr
ag:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22761348)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	mb = 2
	goto cN
ct:
	C = float32(0)
	jS = t & 536870904
	jT = 7
	jU = t & jT
	jV = w & jT
	if uint32(jU) < uint32(jV) {
		goto ej
	}
	Y = jV
ek:
	if Y == 0 {
		ay = math.Float32frombits(uint32(0x80000000))
		goto b
	}
	jW = 2
	aN = bY + jS<<(uint(jW)%32)
	vj = *(*float32)(unsafe.Add(a, uint32(aN)))
	aO = P + w&536870904<<(uint(jW)%32)
	vk = *(*float32)(unsafe.Add(a, uint32(aO)))
	nh = base.F32_mul(vj, vk)
	if Y == 1 {
		ay = nh
		goto b
	}
	vl = *(*float32)(unsafe.Add(a, uint32(aN)+4))
	vm = *(*float32)(unsafe.Add(a, uint32(aO)+4))
	ni = base.F32_add(nh, base.F32_mul(vl, vm))
	if Y == 2 {
		ay = ni
		goto b
	}
	vn = *(*float32)(unsafe.Add(a, uint32(aN)+8))
	vo = *(*float32)(unsafe.Add(a, uint32(aO)+8))
	nj = base.F32_add(ni, base.F32_mul(vn, vo))
	if Y == 3 {
		ay = nj
		goto b
	}
	vp = *(*float32)(unsafe.Add(a, uint32(aN)+12))
	vq = *(*float32)(unsafe.Add(a, uint32(aO)+12))
	nk = base.F32_add(nj, base.F32_mul(vp, vq))
	if Y == 4 {
		ay = nk
		goto b
	}
	vr = *(*float32)(unsafe.Add(a, uint32(aN)+16))
	vs = *(*float32)(unsafe.Add(a, uint32(aO)+16))
	nl = base.F32_add(nk, base.F32_mul(vr, vs))
	if Y == 5 {
		ay = nl
		goto b
	}
	vt = *(*float32)(unsafe.Add(a, uint32(aN)+20))
	vu = *(*float32)(unsafe.Add(a, uint32(aO)+20))
	nm = base.F32_add(nl, base.F32_mul(vt, vu))
	if Y == 6 {
		ay = nm
		goto b
	}
	vv = *(*float32)(unsafe.Add(a, uint32(aN)+24))
	vw = *(*float32)(unsafe.Add(a, uint32(aO)+24))
	ay = base.F32_add(nm, base.F32_mul(vv, vw))
b:
	jX = 3
	jY = int32(uint32(jS) >> (uint(jX) % 32))
	jZ = int32(uint32(w) >> (uint(jX) % 32))
	if uint32(jY) < uint32(jZ) {
		goto el
	}
	fd = jZ
em:
	if fd != 0 {
		goto en
	}
	nD = C
	nE = C
	nF = C
	nG = float32(0)
eo:
	fS = base.F32_add(base.F32_add(nD, base.F32_add(nE, base.F32_add(nF, base.F32_add(ay, nG)))), float32(0))
	goto cu
ae:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22761332)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22761316)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	Y = jU
	goto ek
el:
	fd = jY
	goto em
en:
	da = 0
	nn = C
	no = C
	np = C
	nq = C
	nr = C
	ns = C
	nt = C
	nu = C
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = P + da
	vx = *(*float32)(unsafe.Add(a, uint32(Z)))
	aa = bY + da
	vy = *(*float32)(unsafe.Add(a, uint32(aa)))
	nv = base.F32_add(nn, base.F32_mul(vx, vy))
	j0 = 28
	vz = *(*float32)(unsafe.Add(a, uint32(Z+j0)))
	vA = *(*float32)(unsafe.Add(a, uint32(aa+j0)))
	nw = base.F32_add(nr, base.F32_mul(vz, vA))
	j1 = 24
	vB = *(*float32)(unsafe.Add(a, uint32(Z+j1)))
	vC = *(*float32)(unsafe.Add(a, uint32(aa+j1)))
	nx = base.F32_add(ns, base.F32_mul(vB, vC))
	j2 = 20
	vD = *(*float32)(unsafe.Add(a, uint32(Z+j2)))
	vE = *(*float32)(unsafe.Add(a, uint32(aa+j2)))
	ny = base.F32_add(nt, base.F32_mul(vD, vE))
	j3 = 16
	vF = *(*float32)(unsafe.Add(a, uint32(Z+j3)))
	vG = *(*float32)(unsafe.Add(a, uint32(aa+j3)))
	nz = base.F32_add(nu, base.F32_mul(vF, vG))
	j4 = 12
	vH = *(*float32)(unsafe.Add(a, uint32(Z+j4)))
	vI = *(*float32)(unsafe.Add(a, uint32(aa+j4)))
	nA = base.F32_add(no, base.F32_mul(vH, vI))
	j5 = 8
	vJ = *(*float32)(unsafe.Add(a, uint32(Z+j5)))
	vK = *(*float32)(unsafe.Add(a, uint32(aa+j5)))
	nB = base.F32_add(np, base.F32_mul(vJ, vK))
	j6 = 4
	vL = *(*float32)(unsafe.Add(a, uint32(Z+j6)))
	vM = *(*float32)(unsafe.Add(a, uint32(aa+j6)))
	nC = base.F32_add(nq, base.F32_mul(vL, vM))
	j7 = da + 32
	if fd<<5 != j7 {
		da = j7
		nn = nv
		no = nA
		np = nB
		nq = nC
		nr = nw
		ns = nx
		nt = ny
		nu = nz
		goto ep
	}
	nD = base.F32_add(nw, nA)
	nE = base.F32_add(nx, nB)
	nF = base.F32_add(ny, nC)
	nG = base.F32_add(nz, nv)
	goto eo
cv:
	j9 = bY + t<<2
	D = float32(0)
	ka = t & 536870904
	kb = 7
	kc = t & kb
	kd = w & kb
	if uint32(kc) < uint32(kd) {
		goto eq
	}
	ab = kd
er:
	if ab == 0 {
		az = math.Float32frombits(uint32(0x80000000))
		goto c
	}
	ke = 2
	aP = j9 + ka<<(uint(ke)%32)
	vN = *(*float32)(unsafe.Add(a, uint32(aP)))
	aQ = P + w&536870904<<(uint(ke)%32)
	vO = *(*float32)(unsafe.Add(a, uint32(aQ)))
	nH = base.F32_mul(vN, vO)
	if ab == 1 {
		az = nH
		goto c
	}
	vP = *(*float32)(unsafe.Add(a, uint32(aP)+4))
	vQ = *(*float32)(unsafe.Add(a, uint32(aQ)+4))
	nI = base.F32_add(nH, base.F32_mul(vP, vQ))
	if ab == 2 {
		az = nI
		goto c
	}
	vR = *(*float32)(unsafe.Add(a, uint32(aP)+8))
	vS = *(*float32)(unsafe.Add(a, uint32(aQ)+8))
	nJ = base.F32_add(nI, base.F32_mul(vR, vS))
	if ab == 3 {
		az = nJ
		goto c
	}
	vT = *(*float32)(unsafe.Add(a, uint32(aP)+12))
	vU = *(*float32)(unsafe.Add(a, uint32(aQ)+12))
	nK = base.F32_add(nJ, base.F32_mul(vT, vU))
	if ab == 4 {
		az = nK
		goto c
	}
	vV = *(*float32)(unsafe.Add(a, uint32(aP)+16))
	vW = *(*float32)(unsafe.Add(a, uint32(aQ)+16))
	nL = base.F32_add(nK, base.F32_mul(vV, vW))
	if ab == 5 {
		az = nL
		goto c
	}
	vX = *(*float32)(unsafe.Add(a, uint32(aP)+20))
	vY = *(*float32)(unsafe.Add(a, uint32(aQ)+20))
	nM = base.F32_add(nL, base.F32_mul(vX, vY))
	if ab == 6 {
		az = nM
		goto c
	}
	vZ = *(*float32)(unsafe.Add(a, uint32(aP)+24))
	v0 = *(*float32)(unsafe.Add(a, uint32(aQ)+24))
	az = base.F32_add(nM, base.F32_mul(vZ, v0))
c:
	kf = 3
	kg = int32(uint32(ka) >> (uint(kf) % 32))
	kh = int32(uint32(w) >> (uint(kf) % 32))
	if uint32(kg) < uint32(kh) {
		goto es
	}
	ff = kh
et:
	if ff != 0 {
		goto eu
	}
	n3 = D
	n4 = D
	n5 = D
	n6 = float32(0)
ev:
	fT = base.F32_add(base.F32_add(n3, base.F32_add(n4, base.F32_add(n5, base.F32_add(az, n6)))), float32(0))
	goto cw
eq:
	ab = kc
	goto er
es:
	ff = kg
	goto et
eu:
	db = 0
	nN = D
	nO = D
	nP = D
	nQ = D
	nR = D
	nS = D
	nT = D
	nU = D
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = P + db
	v1 = *(*float32)(unsafe.Add(a, uint32(ac)))
	ad = j9 + db
	v2 = *(*float32)(unsafe.Add(a, uint32(ad)))
	nV = base.F32_add(nN, base.F32_mul(v1, v2))
	ki = 28
	v3 = *(*float32)(unsafe.Add(a, uint32(ac+ki)))
	v4 = *(*float32)(unsafe.Add(a, uint32(ad+ki)))
	nW = base.F32_add(nR, base.F32_mul(v3, v4))
	kj = 24
	v5 = *(*float32)(unsafe.Add(a, uint32(ac+kj)))
	v6 = *(*float32)(unsafe.Add(a, uint32(ad+kj)))
	nX = base.F32_add(nS, base.F32_mul(v5, v6))
	kk = 20
	v7 = *(*float32)(unsafe.Add(a, uint32(ac+kk)))
	v8 = *(*float32)(unsafe.Add(a, uint32(ad+kk)))
	nY = base.F32_add(nT, base.F32_mul(v7, v8))
	kl = 16
	v9 = *(*float32)(unsafe.Add(a, uint32(ac+kl)))
	wa = *(*float32)(unsafe.Add(a, uint32(ad+kl)))
	nZ = base.F32_add(nU, base.F32_mul(v9, wa))
	km = 12
	wb = *(*float32)(unsafe.Add(a, uint32(ac+km)))
	wc = *(*float32)(unsafe.Add(a, uint32(ad+km)))
	n0 = base.F32_add(nO, base.F32_mul(wb, wc))
	kn = 8
	wd = *(*float32)(unsafe.Add(a, uint32(ac+kn)))
	we = *(*float32)(unsafe.Add(a, uint32(ad+kn)))
	n1 = base.F32_add(nP, base.F32_mul(wd, we))
	ko = 4
	wf = *(*float32)(unsafe.Add(a, uint32(ac+ko)))
	wg = *(*float32)(unsafe.Add(a, uint32(ad+ko)))
	n2 = base.F32_add(nQ, base.F32_mul(wf, wg))
	kp = db + 32
	if ff<<5 != kp {
		db = kp
		nN = nV
		nO = n0
		nP = n1
		nQ = n2
		nR = nW
		nS = nX
		nT = nY
		nU = nZ
		goto ew
	}
	n3 = base.F32_add(nW, n0)
	n4 = base.F32_add(nX, n1)
	n5 = base.F32_add(nY, n2)
	n6 = base.F32_add(nZ, nV)
	goto ev
cx:
	ae = kt
	goto cy
cz:
	fg = kx
	goto cA
cB:
	dd = 0
	od = E
	oe = E
	of = E
	og = E
	oh = E
	oi = E
	oj = E
	ok = E
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = P + dd
	wv = *(*float32)(unsafe.Add(a, uint32(af)))
	ag = kq + dd
	ww = *(*float32)(unsafe.Add(a, uint32(ag)))
	ol = base.F32_add(od, base.F32_mul(wv, ww))
	kz = 28
	wx = *(*float32)(unsafe.Add(a, uint32(af+kz)))
	wy = *(*float32)(unsafe.Add(a, uint32(ag+kz)))
	om = base.F32_add(oh, base.F32_mul(wx, wy))
	kA = 24
	wz = *(*float32)(unsafe.Add(a, uint32(af+kA)))
	wA = *(*float32)(unsafe.Add(a, uint32(ag+kA)))
	on = base.F32_add(oi, base.F32_mul(wz, wA))
	kB = 20
	wB = *(*float32)(unsafe.Add(a, uint32(af+kB)))
	wC = *(*float32)(unsafe.Add(a, uint32(ag+kB)))
	oo = base.F32_add(oj, base.F32_mul(wB, wC))
	kC = 16
	wD = *(*float32)(unsafe.Add(a, uint32(af+kC)))
	wE = *(*float32)(unsafe.Add(a, uint32(ag+kC)))
	op = base.F32_add(ok, base.F32_mul(wD, wE))
	kD = 12
	wF = *(*float32)(unsafe.Add(a, uint32(af+kD)))
	wG = *(*float32)(unsafe.Add(a, uint32(ag+kD)))
	oq = base.F32_add(oe, base.F32_mul(wF, wG))
	kE = 8
	wH = *(*float32)(unsafe.Add(a, uint32(af+kE)))
	wI = *(*float32)(unsafe.Add(a, uint32(ag+kE)))
	or = base.F32_add(of, base.F32_mul(wH, wI))
	kF = 4
	wJ = *(*float32)(unsafe.Add(a, uint32(af+kF)))
	wK = *(*float32)(unsafe.Add(a, uint32(ag+kF)))
	os = base.F32_add(og, base.F32_mul(wJ, wK))
	kG = dd + 32
	if fg<<5 != kG {
		dd = kG
		od = ol
		oe = oq
		of = or
		og = os
		oh = om
		oi = on
		oj = oo
		ok = op
		goto ex
	}
	ot = base.F32_add(om, oq)
	ou = base.F32_add(on, or)
	ov = base.F32_add(oo, os)
	ow = base.F32_add(op, ol)
	goto cC
cD:
	kI = bY + dc<<2
	F = float32(0)
	kJ = t & 536870904
	kK = 7
	kL = t & kK
	kM = w & kK
	if uint32(kL) < uint32(kM) {
		goto ey
	}
	ah = kM
ez:
	if ah == 0 {
		aB = math.Float32frombits(uint32(0x80000000))
		goto d
	}
	kN = 2
	aT = kI + kJ<<(uint(kN)%32)
	wL = *(*float32)(unsafe.Add(a, uint32(aT)))
	aU = P + w&536870904<<(uint(kN)%32)
	wM = *(*float32)(unsafe.Add(a, uint32(aU)))
	ox = base.F32_mul(wL, wM)
	if ah == 1 {
		aB = ox
		goto d
	}
	wN = *(*float32)(unsafe.Add(a, uint32(aT)+4))
	wO = *(*float32)(unsafe.Add(a, uint32(aU)+4))
	oy = base.F32_add(ox, base.F32_mul(wN, wO))
	if ah == 2 {
		aB = oy
		goto d
	}
	wP = *(*float32)(unsafe.Add(a, uint32(aT)+8))
	wQ = *(*float32)(unsafe.Add(a, uint32(aU)+8))
	oz = base.F32_add(oy, base.F32_mul(wP, wQ))
	if ah == 3 {
		aB = oz
		goto d
	}
	wR = *(*float32)(unsafe.Add(a, uint32(aT)+12))
	wS = *(*float32)(unsafe.Add(a, uint32(aU)+12))
	oA = base.F32_add(oz, base.F32_mul(wR, wS))
	if ah == 4 {
		aB = oA
		goto d
	}
	wT = *(*float32)(unsafe.Add(a, uint32(aT)+16))
	wU = *(*float32)(unsafe.Add(a, uint32(aU)+16))
	oB = base.F32_add(oA, base.F32_mul(wT, wU))
	if ah == 5 {
		aB = oB
		goto d
	}
	wV = *(*float32)(unsafe.Add(a, uint32(aT)+20))
	wW = *(*float32)(unsafe.Add(a, uint32(aU)+20))
	oC = base.F32_add(oB, base.F32_mul(wV, wW))
	if ah == 6 {
		aB = oC
		goto d
	}
	wX = *(*float32)(unsafe.Add(a, uint32(aT)+24))
	wY = *(*float32)(unsafe.Add(a, uint32(aU)+24))
	aB = base.F32_add(oC, base.F32_mul(wX, wY))
d:
	kO = 3
	kP = int32(uint32(kJ) >> (uint(kO) % 32))
	kQ = int32(uint32(w) >> (uint(kO) % 32))
	if uint32(kP) < uint32(kQ) {
		goto eA
	}
	fh = kQ
eB:
	if fh != 0 {
		goto eC
	}
	oT = F
	oU = F
	oV = F
	oW = float32(0)
eD:
	fU = base.F32_add(base.F32_add(oT, base.F32_add(oU, base.F32_add(oV, base.F32_add(aB, oW)))), float32(0))
	goto cE
ey:
	ah = kL
	goto ez
eA:
	fh = kP
	goto eB
eC:
	de = 0
	oD = F
	oE = F
	oF = F
	oG = F
	oH = F
	oI = F
	oJ = F
	oK = F
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = P + de
	wZ = *(*float32)(unsafe.Add(a, uint32(ai)))
	aj = kI + de
	w0 = *(*float32)(unsafe.Add(a, uint32(aj)))
	oL = base.F32_add(oD, base.F32_mul(wZ, w0))
	kR = 28
	w1 = *(*float32)(unsafe.Add(a, uint32(ai+kR)))
	w2 = *(*float32)(unsafe.Add(a, uint32(aj+kR)))
	oM = base.F32_add(oH, base.F32_mul(w1, w2))
	kS = 24
	w3 = *(*float32)(unsafe.Add(a, uint32(ai+kS)))
	w4 = *(*float32)(unsafe.Add(a, uint32(aj+kS)))
	oN = base.F32_add(oI, base.F32_mul(w3, w4))
	kT = 20
	w5 = *(*float32)(unsafe.Add(a, uint32(ai+kT)))
	w6 = *(*float32)(unsafe.Add(a, uint32(aj+kT)))
	oO = base.F32_add(oJ, base.F32_mul(w5, w6))
	kU = 16
	w7 = *(*float32)(unsafe.Add(a, uint32(ai+kU)))
	w8 = *(*float32)(unsafe.Add(a, uint32(aj+kU)))
	oP = base.F32_add(oK, base.F32_mul(w7, w8))
	kV = 12
	w9 = *(*float32)(unsafe.Add(a, uint32(ai+kV)))
	xa = *(*float32)(unsafe.Add(a, uint32(aj+kV)))
	oQ = base.F32_add(oE, base.F32_mul(w9, xa))
	kW = 8
	xb = *(*float32)(unsafe.Add(a, uint32(ai+kW)))
	xc = *(*float32)(unsafe.Add(a, uint32(aj+kW)))
	oR = base.F32_add(oF, base.F32_mul(xb, xc))
	kX = 4
	xd = *(*float32)(unsafe.Add(a, uint32(ai+kX)))
	xe = *(*float32)(unsafe.Add(a, uint32(aj+kX)))
	oS = base.F32_add(oG, base.F32_mul(xd, xe))
	kY = de + 32
	if fh<<5 != kY {
		de = kY
		oD = oL
		oE = oQ
		oF = oR
		oG = oS
		oH = oM
		oI = oN
		oJ = oO
		oK = oP
		goto eE
	}
	oT = base.F32_add(oM, oQ)
	oU = base.F32_add(oN, oR)
	oV = base.F32_add(oO, oS)
	oW = base.F32_add(oP, oL)
	goto eD
cF:
	G = float32(0)
	kZ = u & 536870904
	k0 = 7
	k1 = u & k0
	k2 = s & k0
	if uint32(k1) < uint32(k2) {
		goto eF
	}
	al = k2
eG:
	if al == 0 {
		aC = math.Float32frombits(uint32(0x80000000))
		goto e
	}
	k3 = 2
	aV = bZ + kZ<<(uint(k3)%32)
	xf = *(*float32)(unsafe.Add(a, uint32(aV)))
	aW = ak + s&536870904<<(uint(k3)%32)
	xg = *(*float32)(unsafe.Add(a, uint32(aW)))
	oX = base.F32_mul(xf, xg)
	if al == 1 {
		aC = oX
		goto e
	}
	xh = *(*float32)(unsafe.Add(a, uint32(aV)+4))
	xi = *(*float32)(unsafe.Add(a, uint32(aW)+4))
	oY = base.F32_add(oX, base.F32_mul(xh, xi))
	if al == 2 {
		aC = oY
		goto e
	}
	xj = *(*float32)(unsafe.Add(a, uint32(aV)+8))
	xk = *(*float32)(unsafe.Add(a, uint32(aW)+8))
	oZ = base.F32_add(oY, base.F32_mul(xj, xk))
	if al == 3 {
		aC = oZ
		goto e
	}
	xl = *(*float32)(unsafe.Add(a, uint32(aV)+12))
	xm = *(*float32)(unsafe.Add(a, uint32(aW)+12))
	o0 = base.F32_add(oZ, base.F32_mul(xl, xm))
	if al == 4 {
		aC = o0
		goto e
	}
	xn = *(*float32)(unsafe.Add(a, uint32(aV)+16))
	xo = *(*float32)(unsafe.Add(a, uint32(aW)+16))
	o1 = base.F32_add(o0, base.F32_mul(xn, xo))
	if al == 5 {
		aC = o1
		goto e
	}
	xp = *(*float32)(unsafe.Add(a, uint32(aV)+20))
	xq = *(*float32)(unsafe.Add(a, uint32(aW)+20))
	o2 = base.F32_add(o1, base.F32_mul(xp, xq))
	if al == 6 {
		aC = o2
		goto e
	}
	xr = *(*float32)(unsafe.Add(a, uint32(aV)+24))
	xs = *(*float32)(unsafe.Add(a, uint32(aW)+24))
	aC = base.F32_add(o2, base.F32_mul(xr, xs))
e:
	k4 = 3
	k5 = int32(uint32(kZ) >> (uint(k4) % 32))
	k6 = int32(uint32(s) >> (uint(k4) % 32))
	if uint32(k5) < uint32(k6) {
		goto eH
	}
	fi = k6
eI:
	if fi != 0 {
		goto eJ
	}
	pj = G
	pk = G
	pl = G
	pm = float32(0)
eK:
	pn = base.F32_add(base.F32_add(pj, base.F32_add(pk, base.F32_add(pl, base.F32_add(aC, pm)))), fS)
	goto cG
eF:
	al = k1
	goto eG
eH:
	fi = k5
	goto eI
eJ:
	dg = 0
	o3 = G
	o4 = G
	o5 = G
	o6 = G
	o7 = G
	o8 = G
	o9 = G
	pa = G
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = ak + dg
	xt = *(*float32)(unsafe.Add(a, uint32(am)))
	an = bZ + dg
	xu = *(*float32)(unsafe.Add(a, uint32(an)))
	pb = base.F32_add(o3, base.F32_mul(xt, xu))
	k7 = 28
	xv = *(*float32)(unsafe.Add(a, uint32(am+k7)))
	xw = *(*float32)(unsafe.Add(a, uint32(an+k7)))
	pc = base.F32_add(o7, base.F32_mul(xv, xw))
	k8 = 24
	xx = *(*float32)(unsafe.Add(a, uint32(am+k8)))
	xy = *(*float32)(unsafe.Add(a, uint32(an+k8)))
	pd = base.F32_add(o8, base.F32_mul(xx, xy))
	k9 = 20
	xz = *(*float32)(unsafe.Add(a, uint32(am+k9)))
	xA = *(*float32)(unsafe.Add(a, uint32(an+k9)))
	pe = base.F32_add(o9, base.F32_mul(xz, xA))
	la = 16
	xB = *(*float32)(unsafe.Add(a, uint32(am+la)))
	xC = *(*float32)(unsafe.Add(a, uint32(an+la)))
	pf = base.F32_add(pa, base.F32_mul(xB, xC))
	lb = 12
	xD = *(*float32)(unsafe.Add(a, uint32(am+lb)))
	xE = *(*float32)(unsafe.Add(a, uint32(an+lb)))
	pg = base.F32_add(o4, base.F32_mul(xD, xE))
	lc = 8
	xF = *(*float32)(unsafe.Add(a, uint32(am+lc)))
	xG = *(*float32)(unsafe.Add(a, uint32(an+lc)))
	ph = base.F32_add(o5, base.F32_mul(xF, xG))
	ld = 4
	xH = *(*float32)(unsafe.Add(a, uint32(am+ld)))
	xI = *(*float32)(unsafe.Add(a, uint32(an+ld)))
	pi = base.F32_add(o6, base.F32_mul(xH, xI))
	le = dg + 32
	if fi<<5 != le {
		dg = le
		o3 = pb
		o4 = pg
		o5 = ph
		o6 = pi
		o7 = pc
		o8 = pd
		o9 = pe
		pa = pf
		goto eL
	}
	pj = base.F32_add(pc, pg)
	pk = base.F32_add(pd, ph)
	pl = base.F32_add(pe, pi)
	pm = base.F32_add(pf, pb)
	goto eK
cH:
	lg = bZ + u<<2
	H = float32(0)
	lh = u & 536870904
	li = 7
	lj = u & li
	lk = s & li
	if uint32(lj) < uint32(lk) {
		goto eM
	}
	ao = lk
eN:
	if ao == 0 {
		aD = math.Float32frombits(uint32(0x80000000))
		goto f
	}
	ll = 2
	aX = lg + lh<<(uint(ll)%32)
	xJ = *(*float32)(unsafe.Add(a, uint32(aX)))
	aY = ak + s&536870904<<(uint(ll)%32)
	xK = *(*float32)(unsafe.Add(a, uint32(aY)))
	po = base.F32_mul(xJ, xK)
	if ao == 1 {
		aD = po
		goto f
	}
	xL = *(*float32)(unsafe.Add(a, uint32(aX)+4))
	xM = *(*float32)(unsafe.Add(a, uint32(aY)+4))
	pp = base.F32_add(po, base.F32_mul(xL, xM))
	if ao == 2 {
		aD = pp
		goto f
	}
	xN = *(*float32)(unsafe.Add(a, uint32(aX)+8))
	xO = *(*float32)(unsafe.Add(a, uint32(aY)+8))
	pq = base.F32_add(pp, base.F32_mul(xN, xO))
	if ao == 3 {
		aD = pq
		goto f
	}
	xP = *(*float32)(unsafe.Add(a, uint32(aX)+12))
	xQ = *(*float32)(unsafe.Add(a, uint32(aY)+12))
	pr = base.F32_add(pq, base.F32_mul(xP, xQ))
	if ao == 4 {
		aD = pr
		goto f
	}
	xR = *(*float32)(unsafe.Add(a, uint32(aX)+16))
	xS = *(*float32)(unsafe.Add(a, uint32(aY)+16))
	ps = base.F32_add(pr, base.F32_mul(xR, xS))
	if ao == 5 {
		aD = ps
		goto f
	}
	xT = *(*float32)(unsafe.Add(a, uint32(aX)+20))
	xU = *(*float32)(unsafe.Add(a, uint32(aY)+20))
	pt = base.F32_add(ps, base.F32_mul(xT, xU))
	if ao == 6 {
		aD = pt
		goto f
	}
	xV = *(*float32)(unsafe.Add(a, uint32(aX)+24))
	xW = *(*float32)(unsafe.Add(a, uint32(aY)+24))
	aD = base.F32_add(pt, base.F32_mul(xV, xW))
f:
	lm = 3
	ln = int32(uint32(lh) >> (uint(lm) % 32))
	lo = int32(uint32(s) >> (uint(lm) % 32))
	if uint32(ln) < uint32(lo) {
		goto eO
	}
	fk = lo
eP:
	if fk != 0 {
		goto eQ
	}
	pK = H
	pL = H
	pM = H
	pN = float32(0)
eR:
	pO = base.F32_add(base.F32_add(pK, base.F32_add(pL, base.F32_add(pM, base.F32_add(aD, pN)))), fT)
	goto cI
eM:
	ao = lj
	goto eN
eO:
	fk = ln
	goto eP
eQ:
	dh = 0
	pu = H
	pv = H
	pw = H
	px = H
	py = H
	pz = H
	pA = H
	pB = H
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ak + dh
	xX = *(*float32)(unsafe.Add(a, uint32(ap)))
	aq = lg + dh
	xY = *(*float32)(unsafe.Add(a, uint32(aq)))
	pC = base.F32_add(pu, base.F32_mul(xX, xY))
	lp = 28
	xZ = *(*float32)(unsafe.Add(a, uint32(ap+lp)))
	x0 = *(*float32)(unsafe.Add(a, uint32(aq+lp)))
	pD = base.F32_add(py, base.F32_mul(xZ, x0))
	lq = 24
	x1 = *(*float32)(unsafe.Add(a, uint32(ap+lq)))
	x2 = *(*float32)(unsafe.Add(a, uint32(aq+lq)))
	pE = base.F32_add(pz, base.F32_mul(x1, x2))
	lr = 20
	x3 = *(*float32)(unsafe.Add(a, uint32(ap+lr)))
	x4 = *(*float32)(unsafe.Add(a, uint32(aq+lr)))
	pF = base.F32_add(pA, base.F32_mul(x3, x4))
	ls = 16
	x5 = *(*float32)(unsafe.Add(a, uint32(ap+ls)))
	x6 = *(*float32)(unsafe.Add(a, uint32(aq+ls)))
	pG = base.F32_add(pB, base.F32_mul(x5, x6))
	lt = 12
	x7 = *(*float32)(unsafe.Add(a, uint32(ap+lt)))
	x8 = *(*float32)(unsafe.Add(a, uint32(aq+lt)))
	pH = base.F32_add(pv, base.F32_mul(x7, x8))
	lu = 8
	x9 = *(*float32)(unsafe.Add(a, uint32(ap+lu)))
	ya = *(*float32)(unsafe.Add(a, uint32(aq+lu)))
	pI = base.F32_add(pw, base.F32_mul(x9, ya))
	lv = 4
	yb = *(*float32)(unsafe.Add(a, uint32(ap+lv)))
	yc = *(*float32)(unsafe.Add(a, uint32(aq+lv)))
	pJ = base.F32_add(px, base.F32_mul(yb, yc))
	lw = dh + 32
	if fk<<5 != lw {
		dh = lw
		pu = pC
		pv = pH
		pw = pI
		px = pJ
		py = pD
		pz = pE
		pA = pF
		pB = pG
		goto eS
	}
	pK = base.F32_add(pD, pH)
	pL = base.F32_add(pE, pI)
	pM = base.F32_add(pF, pJ)
	pN = base.F32_add(pG, pC)
	goto eR
cJ:
	lx = bZ + fj<<2
	I = float32(0)
	ly = u & 536870904
	lz = 7
	lA = u & lz
	lB = s & lz
	if uint32(lA) < uint32(lB) {
		goto eT
	}
	ar = lB
eU:
	if ar == 0 {
		aE = math.Float32frombits(uint32(0x80000000))
		goto g
	}
	lC = 2
	aZ = lx + ly<<(uint(lC)%32)
	yd = *(*float32)(unsafe.Add(a, uint32(aZ)))
	a0 = ak + s&536870904<<(uint(lC)%32)
	ye = *(*float32)(unsafe.Add(a, uint32(a0)))
	pP = base.F32_mul(yd, ye)
	if ar == 1 {
		aE = pP
		goto g
	}
	yf = *(*float32)(unsafe.Add(a, uint32(aZ)+4))
	yg = *(*float32)(unsafe.Add(a, uint32(a0)+4))
	pQ = base.F32_add(pP, base.F32_mul(yf, yg))
	if ar == 2 {
		aE = pQ
		goto g
	}
	yh = *(*float32)(unsafe.Add(a, uint32(aZ)+8))
	yi = *(*float32)(unsafe.Add(a, uint32(a0)+8))
	pR = base.F32_add(pQ, base.F32_mul(yh, yi))
	if ar == 3 {
		aE = pR
		goto g
	}
	yj = *(*float32)(unsafe.Add(a, uint32(aZ)+12))
	yk = *(*float32)(unsafe.Add(a, uint32(a0)+12))
	pS = base.F32_add(pR, base.F32_mul(yj, yk))
	if ar == 4 {
		aE = pS
		goto g
	}
	yl = *(*float32)(unsafe.Add(a, uint32(aZ)+16))
	ym = *(*float32)(unsafe.Add(a, uint32(a0)+16))
	pT = base.F32_add(pS, base.F32_mul(yl, ym))
	if ar == 5 {
		aE = pT
		goto g
	}
	yn = *(*float32)(unsafe.Add(a, uint32(aZ)+20))
	yo = *(*float32)(unsafe.Add(a, uint32(a0)+20))
	pU = base.F32_add(pT, base.F32_mul(yn, yo))
	if ar == 6 {
		aE = pU
		goto g
	}
	yp = *(*float32)(unsafe.Add(a, uint32(aZ)+24))
	yq = *(*float32)(unsafe.Add(a, uint32(a0)+24))
	aE = base.F32_add(pU, base.F32_mul(yp, yq))
g:
	lD = 3
	lE = int32(uint32(ly) >> (uint(lD) % 32))
	lF = int32(uint32(s) >> (uint(lD) % 32))
	if uint32(lE) < uint32(lF) {
		goto eV
	}
	fl = lF
eW:
	if fl != 0 {
		goto eX
	}
	qb = I
	qc = I
	qd = I
	qe = float32(0)
eY:
	qf = base.F32_add(base.F32_add(qb, base.F32_add(qc, base.F32_add(qd, base.F32_add(aE, qe)))), dM)
	goto cK
eT:
	ar = lA
	goto eU
eV:
	fl = lE
	goto eW
eX:
	dj = 0
	pV = I
	pW = I
	pX = I
	pY = I
	pZ = I
	p0 = I
	p1 = I
	p2 = I
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = ak + dj
	yr = *(*float32)(unsafe.Add(a, uint32(as)))
	at = lx + dj
	ys = *(*float32)(unsafe.Add(a, uint32(at)))
	p3 = base.F32_add(pV, base.F32_mul(yr, ys))
	lG = 28
	yt = *(*float32)(unsafe.Add(a, uint32(as+lG)))
	yu = *(*float32)(unsafe.Add(a, uint32(at+lG)))
	p4 = base.F32_add(pZ, base.F32_mul(yt, yu))
	lH = 24
	yv = *(*float32)(unsafe.Add(a, uint32(as+lH)))
	yw = *(*float32)(unsafe.Add(a, uint32(at+lH)))
	p5 = base.F32_add(p0, base.F32_mul(yv, yw))
	lI = 20
	yx = *(*float32)(unsafe.Add(a, uint32(as+lI)))
	yy = *(*float32)(unsafe.Add(a, uint32(at+lI)))
	p6 = base.F32_add(p1, base.F32_mul(yx, yy))
	lJ = 16
	yz = *(*float32)(unsafe.Add(a, uint32(as+lJ)))
	yA = *(*float32)(unsafe.Add(a, uint32(at+lJ)))
	p7 = base.F32_add(p2, base.F32_mul(yz, yA))
	lK = 12
	yB = *(*float32)(unsafe.Add(a, uint32(as+lK)))
	yC = *(*float32)(unsafe.Add(a, uint32(at+lK)))
	p8 = base.F32_add(pW, base.F32_mul(yB, yC))
	lL = 8
	yD = *(*float32)(unsafe.Add(a, uint32(as+lL)))
	yE = *(*float32)(unsafe.Add(a, uint32(at+lL)))
	p9 = base.F32_add(pX, base.F32_mul(yD, yE))
	lM = 4
	yF = *(*float32)(unsafe.Add(a, uint32(as+lM)))
	yG = *(*float32)(unsafe.Add(a, uint32(at+lM)))
	qa = base.F32_add(pY, base.F32_mul(yF, yG))
	lN = dj + 32
	if fl<<5 != lN {
		dj = lN
		pV = p3
		pW = p8
		pX = p9
		pY = qa
		pZ = p4
		p0 = p5
		p1 = p6
		p2 = p7
		goto eZ
	}
	qb = base.F32_add(p4, p8)
	qc = base.F32_add(p5, p9)
	qd = base.F32_add(p6, qa)
	qe = base.F32_add(p7, p3)
	goto eY
cL:
	lP = bZ + di<<2
	J = float32(0)
	lQ = u & 536870904
	lR = 7
	lS = u & lR
	lT = s & lR
	if uint32(lS) < uint32(lT) {
		goto e0
	}
	au = lT
e1:
	if au == 0 {
		aF = math.Float32frombits(uint32(0x80000000))
		goto h
	}
	lU = 2
	a1 = lP + lQ<<(uint(lU)%32)
	yH = *(*float32)(unsafe.Add(a, uint32(a1)))
	a2 = ak + s&536870904<<(uint(lU)%32)
	yI = *(*float32)(unsafe.Add(a, uint32(a2)))
	qg = base.F32_mul(yH, yI)
	if au == 1 {
		aF = qg
		goto h
	}
	yJ = *(*float32)(unsafe.Add(a, uint32(a1)+4))
	yK = *(*float32)(unsafe.Add(a, uint32(a2)+4))
	qh = base.F32_add(qg, base.F32_mul(yJ, yK))
	if au == 2 {
		aF = qh
		goto h
	}
	yL = *(*float32)(unsafe.Add(a, uint32(a1)+8))
	yM = *(*float32)(unsafe.Add(a, uint32(a2)+8))
	qi = base.F32_add(qh, base.F32_mul(yL, yM))
	if au == 3 {
		aF = qi
		goto h
	}
	yN = *(*float32)(unsafe.Add(a, uint32(a1)+12))
	yO = *(*float32)(unsafe.Add(a, uint32(a2)+12))
	qj = base.F32_add(qi, base.F32_mul(yN, yO))
	if au == 4 {
		aF = qj
		goto h
	}
	yP = *(*float32)(unsafe.Add(a, uint32(a1)+16))
	yQ = *(*float32)(unsafe.Add(a, uint32(a2)+16))
	qk = base.F32_add(qj, base.F32_mul(yP, yQ))
	if au == 5 {
		aF = qk
		goto h
	}
	yR = *(*float32)(unsafe.Add(a, uint32(a1)+20))
	yS = *(*float32)(unsafe.Add(a, uint32(a2)+20))
	ql = base.F32_add(qk, base.F32_mul(yR, yS))
	if au == 6 {
		aF = ql
		goto h
	}
	yT = *(*float32)(unsafe.Add(a, uint32(a1)+24))
	yU = *(*float32)(unsafe.Add(a, uint32(a2)+24))
	aF = base.F32_add(ql, base.F32_mul(yT, yU))
h:
	lV = 3
	lW = int32(uint32(lQ) >> (uint(lV) % 32))
	lX = int32(uint32(s) >> (uint(lV) % 32))
	if uint32(lW) < uint32(lX) {
		goto e2
	}
	fm = lX
e3:
	if fm != 0 {
		goto e4
	}
	qC = J
	qD = J
	qE = J
	qF = float32(0)
e5:
	qG = base.F32_add(base.F32_add(qC, base.F32_add(qD, base.F32_add(qE, base.F32_add(aF, qF)))), fU)
	goto cM
e0:
	au = lS
	goto e1
e2:
	fm = lW
	goto e3
e4:
	dk = 0
	qm = J
	qn = J
	qo = J
	qp = J
	qq = J
	qr = J
	qs = J
	qt = J
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = ak + dk
	yV = *(*float32)(unsafe.Add(a, uint32(av)))
	aw = lP + dk
	yW = *(*float32)(unsafe.Add(a, uint32(aw)))
	qu = base.F32_add(qm, base.F32_mul(yV, yW))
	lY = 28
	yX = *(*float32)(unsafe.Add(a, uint32(av+lY)))
	yY = *(*float32)(unsafe.Add(a, uint32(aw+lY)))
	qv = base.F32_add(qq, base.F32_mul(yX, yY))
	lZ = 24
	yZ = *(*float32)(unsafe.Add(a, uint32(av+lZ)))
	y0 = *(*float32)(unsafe.Add(a, uint32(aw+lZ)))
	qw = base.F32_add(qr, base.F32_mul(yZ, y0))
	l3 = 20
	y1 = *(*float32)(unsafe.Add(a, uint32(av+l3)))
	y2 = *(*float32)(unsafe.Add(a, uint32(aw+l3)))
	qx = base.F32_add(qs, base.F32_mul(y1, y2))
	l4 = 16
	y3 = *(*float32)(unsafe.Add(a, uint32(av+l4)))
	y4 = *(*float32)(unsafe.Add(a, uint32(aw+l4)))
	qy = base.F32_add(qt, base.F32_mul(y3, y4))
	l5 = 12
	y5 = *(*float32)(unsafe.Add(a, uint32(av+l5)))
	y6 = *(*float32)(unsafe.Add(a, uint32(aw+l5)))
	qz = base.F32_add(qn, base.F32_mul(y5, y6))
	l6 = 8
	y7 = *(*float32)(unsafe.Add(a, uint32(av+l6)))
	y8 = *(*float32)(unsafe.Add(a, uint32(aw+l6)))
	qA = base.F32_add(qo, base.F32_mul(y7, y8))
	l7 = 4
	y9 = *(*float32)(unsafe.Add(a, uint32(av+l7)))
	za = *(*float32)(unsafe.Add(a, uint32(aw+l7)))
	qB = base.F32_add(qp, base.F32_mul(y9, za))
	l8 = dk + 32
	if fm<<5 != l8 {
		dk = l8
		qm = qu
		qn = qz
		qo = qA
		qp = qB
		qq = qv
		qr = qw
		qs = qx
		qt = qy
		goto e6
	}
	qC = base.F32_add(qv, qz)
	qD = base.F32_add(qw, qA)
	qE = base.F32_add(qx, qB)
	qF = base.F32_add(qy, qu)
	goto e5
cO:
	if mc != 2 {
		goto cP
	}
	tI = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if tI != 0 {
		goto e7
	}
e8:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if tK != 0 {
		goto e9
	}
fa:
	tM = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if tM != 0 {
		goto fb
	}
fc:
	tO = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if tO == 0 {
		cb = b9
		goto p
	}
	tP = *(*int32)(unsafe.Add(a, uint32(c)+452))
	m.StepsLeft = b - 1
	Fn1062(m, tP)
	a = m.M
	b = m.StepsLeft
	cb = b9
	goto p
e7:
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+468))
	m.StepsLeft = b - 1
	Fn1062(m, tJ)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	tL = *(*int32)(unsafe.Add(a, uint32(c)+416))
	m.StepsLeft = b - 1
	Fn1062(m, tL)
	a = m.M
	b = m.StepsLeft
	goto fa
fb:
	tN = *(*int32)(unsafe.Add(a, uint32(c)+436))
	m.StepsLeft = b - 1
	Fn1062(m, tN)
	a = m.M
	b = m.StepsLeft
	goto fc
cQ:
	dn = c + 76
	md = 1
	fo = 4
	tW = m.G0
	a3 = tW - 16
	m.G0 = a3
	me = *(*int32)(unsafe.Add(a, uint32(dn)))
	tX = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	mf = dm + md
	mg = me << (uint(md) % 32)
	if uint32(mg) < uint32(mf) {
		goto fd
	}
	fp = mg
fe:
	mh = 4
	if uint32(mh) < uint32(fp) {
		goto ff
	}
	fq = mh
fg:
	m.StepsLeft = b - 1
	Fn477(m, a3+fo, me, tX, fq, fo, fo)
	a = m.M
	b = m.StepsLeft
	tY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if tY == 1 {
		goto fh
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fq
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = t1
	m.G0 = a3 + 16
	goto cR
fd:
	fp = mf
	goto fe
ff:
	fq = fp
	goto fg
fh:
	tZ = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	t0 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.StepsLeft = b - 1
	Fn191(m, tZ, t0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn193(m, 1, dp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fs = mi
	mj = 0
	goto bT
r:
	ud = *(*int32)(unsafe.Add(a, uint32(c)+216))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	du = *(*int32)(unsafe.Add(a, uint32(c)+84))
	uf = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if du == uf {
		goto fi
	}
fj:
	um = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(um+du<<2))) = ue + b4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = du + 1
	un = *(*int32)(unsafe.Add(a, uint32(c)+96))
	uo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	mk = un
	ml = uo
	nf = ca
	goto bU
fk:
	if 65535 < uint32(a5) {
		goto fl
	}
	my = 1
fm:
	b4 = my + a4
	goto r
L:
	if dt != b3 {
		dr = dt
		goto D
	}
	vg = *(*int64)(unsafe.Add(a, uint32(c)+108))
	uc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dr = b3
	ax = b3
	fu = uc
	ca = vg
	goto D
bV:
	mn = 1
	fv = a4 + mn
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fv
	mo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(mo+a4<<(uint(mn)%32)))))
	if base.B2i32(ds&64512 != 55296)|base.B2i32(uint32(mm) <= uint32(fv)) != 0 {
		a5 = ds
		goto an
	}
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(mo+fv<<1))))
	if mp&64512 != 56320 {
		a5 = ds
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a4 + 2
	a5 = ds<<10&1047552 | mp&1023 + 65536
an:
	mq = c + 220
	if uint32(a5^55296-1114112) < 4293855232 {
		goto fn
	}
	b2 = a5
fo:
	if 65536 <= uint32(b2) {
		goto fp
	}
	mr = b2
fq:
	m.StepsLeft = b - 1
	Fn412(m, c+56, mq, mr)
	a = m.M
	b = m.StepsLeft
	ms = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ms == 3 {
		goto fr
	}
	switch ms - 1 {
	case 0:
		goto fs
	case 1:
		goto ft
	default:
	}
fu:
	if ax == 0 {
		goto fk
	}
	if fu == 0 {
		b4 = ax
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fu
	b4 = ax
	goto r
ft:
	if 65535 < uint32(a5) {
		goto fv
	}
	mv = 1
fw:
	b4 = mv + a4
	goto r
fr:
	if 65535 < uint32(a5) {
		goto fx
	}
	mt = 1
fy:
	b3 = mt + a4
	if uint32(b3) <= uint32(dr) {
		dt = dr
		goto L
	}
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn513(m, c+48, c+120)
	a = m.M
	b = m.StepsLeft
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if t5&1 == 0 {
		goto fA
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(mu) < uint32(b3) {
		goto fz
	}
	dt = mu
	goto L
fn:
	b2 = 65533
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn412(m, c - -64, mq, int32(uint32(b2)>>10)-10304)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	switch t4 - 1 {
	case 0, 2:
	default:
		goto fu
	}
	mr = b2&1023 | -9216
	goto fq
fs:
	ft = 1
	goto D
fx:
	mt = 2
	goto fy
fA:
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dt = t6
	goto L
fv:
	mv = 2
	goto fw
bW:
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ft != 0 {
		goto fB
	}
	mw = ax
fC:
	if ax != 0 {
		goto fD
	}
	mx = mw
fE:
	b4 = mx
	goto r
fB:
	mw = t7
	goto fC
fD:
	mx = ax
	goto fE
bX:
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn1062(m, t9)
	a = m.M
	b = m.StepsLeft
	goto bY
fl:
	my = 2
	goto fm
fi:
	dv = c + 76
	mz = 1
	fw = 4
	ug = m.G0
	a6 = ug - 16
	m.G0 = a6
	mA = *(*int32)(unsafe.Add(a, uint32(dv)))
	uh = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	mB = du + mz
	mC = mA << (uint(mz) % 32)
	if uint32(mC) < uint32(mB) {
		goto fF
	}
	fx = mC
fG:
	mD = 4
	if uint32(mD) < uint32(fx) {
		goto fH
	}
	fy = mD
fI:
	m.StepsLeft = b - 1
	Fn477(m, a6+fw, mA, uh, fy, fw, fw)
	a = m.M
	b = m.StepsLeft
	ui = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if ui == 1 {
		goto fJ
	}
	ul = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(dv))) = fy
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = ul
	m.G0 = a6 + 16
	goto fj
fF:
	fx = mB
	goto fG
fH:
	fy = fx
	goto fI
fJ:
	uj = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	m.StepsLeft = b - 1
	Fn191(m, uj, uk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	uq = m.G0
	a7 = uq - 16
	m.G0 = a7
	fA = 4
	dw = a7 + fA
	dx = c + 76
	fB = *(*int32)(unsafe.Add(a, uint32(dx)))
	fC = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	mE = fB << 1
	if uint32(mE) <= uint32(fA) {
		goto fK
	}
	fD = mE
fL:
	N = 4
	fE = 1
	ng = base.I64_extend_i32_u(N) * base.I64_extend_i32_u(fD)
	if base.B2i32(int64(uint64(ng)>>32) == 0) == 0 {
		goto fM
	}
	Q = base.I32_wrap_i64(ng)
	if 2147483644 < uint32(Q) {
		goto fN
	}
	if fB != 0 {
		goto fO
	}
	if Q == 0 {
		goto fP
	}
	if uint32(N) <= uint32(Q) {
		goto fQ
	}
	m.StepsLeft = b - 1
	ut = Fn10868(m, N, Q)
	a = m.M
	b = m.StepsLeft
	dy = ut
ao:
	if dy != 0 {
		fG = dy
		goto M
	}
fR:
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = N
	mG = fE
fS:
	fH = Q
	fI = 8
	fJ = mG
ap:
	*(*int32)(unsafe.Add(a, uint32(dw+fI))) = fH
	*(*int32)(unsafe.Add(a, uint32(dw))) = fJ
	uu = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if uu == 1 {
		goto fT
	}
	uw = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(dx))) = fD
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = uw
	m.G0 = a7 + 16
	goto bN
fK:
	fD = fA
	goto fL
fM:
	fH = 0
	fI = N
	fJ = fE
	goto ap
fN:
	fH = 0
	fI = N
	fJ = fE
	goto ap
M:
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = fG
	mG = 0
	goto fS
fO:
	if uint32(N) <= uint32(Q) {
		goto fU
	}
	m.StepsLeft = b - 1
	fF = Fn10868(m, N, Q)
	a = m.M
	b = m.StepsLeft
	if fF == 0 {
		goto fR
	}
	mF = fB * N
	if mF != 0 {
		goto fV
	}
fW:
	m.StepsLeft = b - 1
	Fn1062(m, fC)
	a = m.M
	b = m.StepsLeft
	fG = fF
	goto M
fU:
	m.StepsLeft = b - 1
	ur = Fn1064(m, fC, Q)
	a = m.M
	b = m.StepsLeft
	dy = ur
	goto ao
fV:
	base.MemoryCopy(m, fF, fC, mF)
	goto fW
fP:
	fG = N
	goto M
fQ:
	m.StepsLeft = b - 1
	us = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	dy = us
	goto ao
fT:
	mH = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	uv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if mH != 0 {
		goto fX
	}
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	m.StepsLeft = b - 1
	Fn193(m, mH, uv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	uB = *(*int32)(unsafe.Add(a, uint32(i)+56))
	m.StepsLeft = b - 1
	Fn1062(m, uB)
	a = m.M
	b = m.StepsLeft
	goto bi
fY:
	m.StepsLeft = b - 1
	Fn193(m, 4, dD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = m9
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(i))) = m9
	uQ = *(*int32)(unsafe.Add(a, uint32(i)+84))
	b8 = dz
	dJ = uQ
	bo = a8
	dK = 1
	goto s
bj:
	mK = *(*int32)(unsafe.Add(a, uint32(i)+64))
	uD = *(*int32)(unsafe.Add(a, uint32(i)+72))
	mL = *(*int32)(unsafe.Add(a, uint32(i)+68))
	ba = uD
	mM = a9 - 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mL) <= uint32(ba) {
		goto fZ
	}
	mN = 1
	b6 = ba + mN
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = b6
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(mK+ba<<(uint(mN)%32)))))
	if base.B2i32(dC&64512 != 55296)|base.B2i32(uint32(mL) <= uint32(b6)) != 0 {
		fL = b6
		fM = dC
		goto aq
	}
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(mK+b6<<1))))
	if mO&64512 != 56320 {
		fL = b6
		fM = dC
		goto aq
	}
	mP = ba + 2
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = mP
	fL = mP
	fM = dC<<10&1047552 | mO&1023 + 65536
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ba
	mQ = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = mQ
	mR = mM - mQ
	if mR != 0 {
		ba = fL
		mM = mR
		goto f0
	}
	goto bk
bm:
	dD = fN << 2
	if 4 <= uint32(dD) {
		goto f1
	}
	uF = m.G0
	mS = 16
	dE = uF - mS
	m.G0 = dE
	m.StepsLeft = b - 1
	uG = Fn1066(m, dE+12, 4, dD)
	a = m.M
	b = m.StepsLeft
	uH = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	m.G0 = dE + mS
	if uG != 0 {
		goto f2
	}
	mT = uH
f3:
	b7 = mT
f4:
	if b7 == 0 {
		goto fY
	}
	mU = 1073741823
	fO = b5 + mU
	mV = 3
	mW = fO & mV
	mX = 0
	mY = fO & mU
	if uint32(mV) <= uint32(mY-1) {
		goto f5
	}
	m3 = mX
f6:
	m4 = mW
	dI = m3 << 2
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uM = *(*int32)(unsafe.Add(a, uint32(dB+4+dI)))
	*(*int32)(unsafe.Add(a, uint32(b7+dI))) = uM - a9
	m5 = m4 - 1
	if m5 != 0 {
		m4 = m5
		dI = dI + 4
		goto f7
	}
f8:
	m6 = b7
	m7 = fN
	m8 = mY
	goto bn
f1:
	m.StepsLeft = b - 1
	uE = Fn1061(m, dD)
	a = m.M
	b = m.StepsLeft
	b7 = uE
	goto f4
f2:
	mT = 0
	goto f3
f5:
	mZ = mX
	dF = dA
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = b7 + dF
	dH = dF + dB
	fP = 4
	uI = *(*int32)(unsafe.Add(a, uint32(dH+fP)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = uI - a9
	m0 = 8
	uJ = *(*int32)(unsafe.Add(a, uint32(dH+m0)))
	*(*int32)(unsafe.Add(a, uint32(dG+fP))) = uJ - a9
	m1 = 12
	uK = *(*int32)(unsafe.Add(a, uint32(dH+m1)))
	*(*int32)(unsafe.Add(a, uint32(dG+m0))) = uK - a9
	m2 = 16
	uL = *(*int32)(unsafe.Add(a, uint32(dH+m2)))
	*(*int32)(unsafe.Add(a, uint32(dG+m1))) = uL - a9
	fQ = mZ + fP
	if fO&1073741820 != fQ {
		mZ = fQ
		dF = dF + m2
		goto f9
	}
	if mW == 0 {
		goto f8
	}
	m3 = fQ
	goto f6
bo:
	m.StepsLeft = b - 1
	Fn1062(m, dB)
	a = m.M
	b = m.StepsLeft
	goto bp
as:
	uS = *(*int32)(unsafe.Add(a, uint32(bo)+36))
	m.StepsLeft = b - 1
	Fn1062(m, uS)
	a = m.M
	b = m.StepsLeft
	goto at
}
func Fn801(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k2, k3, cV, k4, aV, k5, k6, cW, gp, k7, k8, cX, cY, k9, la, gq int32
	var lb, c, lc, gr, cZ, c0, ld, le, lf, I, gs, lg, c1, lh, gt, li int32
	var d, c2, J, bX, aZ, gu, c3, c4, lj, gv, gw, a0, lk, ll, c5, gx int32
	var c6, c7, gy, lm, gz, bY, ln, lo, lp, lq, lr, ls, lt, K, gA, lu int32
	var gB, lv, gC, lw, e, c8, L, bZ, a1, gD, c9, da, lx, gE, gF, a2 int32
	var ly, lz, db, gG, dc, dd, gH, lA, gI, gJ, b0, lB, lC, lD, lE, de int32
	var lF, lG, lH, N, gK, lI, df, lJ, gL, lK, f, dg, O, b1, a3, gM int32
	var dh, di, lL, gN, gO, a4, lM, lN, dj, gP, dk, dl, gQ, lO, gR, b2 int32
	var lP, lQ, lR, lS, lT, lU, lV, P, gS, lW, gT, lX, gU, lY, g, dm int32
	var Q, b3, a5, gV, dn, do, lZ, gW, gX, a6, l0, l1, dp, gY, dq, dr int32
	var gZ, l2, g0, g1, b4, l3, l4, l5, l6, l7, l8, l9, R, g2, ma, ds int32
	var mb, g3, mc, h, dt, S, b5, a7, g4, du, dv, md, g5, g6, a8, me int32
	var mf, dw, g7, dx, dy, g8, mg, g9, b6, mh, mi, mj, mk, ha, ml, mm int32
	var dz, mn, aW, mo, mp, dA, hb, mq, mr, dB, dC, ms, mt, hc, mu, mv int32
	var hd, mw, aR, mx, my, mz, mA, mB, mC, mD, mE, mF, T, he, mG, hf int32
	var mH, hg, mI, i, dD, U, b7, a9, hh, dE, dF, mJ, hi, hj, ba, mK int32
	var mL, dG, hk, dH, dI, hl, mM, hm, hn, b8, mN, mO, mP, mQ, mR, mS int32
	var mT, V, ho, mU, dJ, mV, hp, mW, j, dK, W, b9, bb, hq, dL, dM int32
	var mX, hr, hs, bc, mY, mZ, dN, ht, dO, dP, hu, m0, hv, ca, m1, m2 int32
	var m3, m4, m5, m6, m7, X, hw, m8, hx, m9, hy, na, k, dQ, Y, cb int32
	var bd, hz, dR, dS, nb, hA, hB, be, nc, nd, dT, hC, dU, dV, hD, ne int32
	var hE, hF, cc, nf, ng, nh, ni, nj, nk, nl, Z, hG, nm, dW, nn, hH int32
	var no, l, dX, aa, cd, bf, hI, dY, dZ, np, hJ, hK, bg, nq, nr, d0 int32
	var hL, d1, d2, hM, ns, hN, ce, nt, nu, nv, nw, nx, ny, nz, ab, hO int32
	var nA, hP, nB, hQ, nC, n, d3, ac, cf, bh, hR, d4, d5, nD, hS, hT int32
	var bi, nE, nF, d6, hU, d7, d8, hV, nG, hW, hX, cg, nH, nI, nJ, nK int32
	var nL, hY, nM, nN, ad, hZ, nO, d9, nP, h0, nQ, o, ea, ae, ch, bj int32
	var h1, eb, ec, nR, h2, h3, bk, nS, nT, ed, h4, ee, ef, h5, nU, h6 int32
	var ci, nV, nW, nX, nY, h7, nZ, n0, af, h8, n1, h9, n2, ia, n3, p int32
	var eg, ag, cj, bl, ib, eh, ei, n4, ic, id, bm, n5, n6, ej, ie, ek int32
	var el, ig, n7, ih, ii, ck, n8, n9, oa, ob, oc, od, oe, ah, ij, of int32
	var em, og, ik, oh, q, en, ai, cl, bn, il, eo, ep, oi, im, in, bo int32
	var oj, ok, eq, io, er, es, ip, ol, iq, cm, om, on, oo, op, oq, or int32
	var os, aj, ir, ot, is, ou, it, ov, r, et, ak, cn, bp, iu, eu, ev int32
	var ow, iv, iw, bq, ox, oy, ew, ix, ex, ey, iy, oz, iz, iA, co, oA int32
	var oB, oC, oD, oE, oF, oG, al, iB, oH, ez, oI, iC, oJ, s, eA, am int32
	var cp, br, iD, eB, eC, oK, iE, iF, bs, oL, oM, eD, iG, eE, eF, iH int32
	var oN, iI, cq, oO, oP, oQ, oR, oS, oT, oU, an, iJ, oV, iK, oW, iL int32
	var oX, t, eG, ao, cr, bt, iM, eH, eI, oY, iN, iO, bu, oZ, o0, eJ int32
	var iP, eK, eL, iQ, o1, iR, iS, cs, o2, o3, o4, o5, o6, o7, o8, ap int32
	var iT, o9, eM, pa, iU, pb, u, eN, aq, ct, bv, iV, eO, eP, pc, iW int32
	var iX, bw, pd, pe, eQ, iY, eR, eS, iZ, pf, i0, cu, pg, ph, pi, pj int32
	var pk, pl, pm, ar, i1, pn, i2, po, i3, pp, v, eT, as, cv, bx, i4 int32
	var eU, eV, pq, i5, i6, by, pr, ps, eW, i7, eX, eY, i8, pt, i9, ja int32
	var cw, pu, pv, pw, px, py, pz, pA, at, jb, pB, eZ, pC, jc, pD, w int32
	var e0, au, cx, bz, jd, e1, e2, pE, je, jf, bA, pF, pG, e3, jg, e4 int32
	var e5, jh, pH, ji, cy, pI, pJ, pK, pL, pM, pN, pO, av, jj, pP, jk int32
	var pQ, jl, pR, x, e6, aw, cz, bB, jm, e7, e8, pS, jn, jo, bC, pT int32
	var pU, e9, jp, fa, fb, jq, pV, jr, js, cA, pW, pX, pY, pZ, p0, p1 int32
	var p2, ax, jt, p3, fc, p4, ju, p5, y, fd, ay, cB, bD, jv, fe, ff int32
	var p6, jw, jx, bE, p7, p8, fg, jy, fh, fi, jz, p9, jA, cC, qa, qb int32
	var qc, qd, qe, qf, qg, az, jB, qh, jC, qi, jD, qj, z, fj, aA, cD int32
	var bF, jE, fk, fl, qk, jF, jG, bG, ql, qm, fm, jH, fn, fo, jI, qn int32
	var jJ, jK, cE, qo, qp, qq, qr, qs, qt, qu, aB, jL, qv, fp, qw, jM int32
	var qx, A, fq, aC, cF, bH, jN, fr, fs, qy, jO, jP, bI, qz, qA, ft int32
	var jQ, fu, fv, jR, qB, jS, cG, qC, qD, qE, qF, qG, qH, qI, aD, jT int32
	var qJ, jU, qK, jV, qL, B, fw, aE, cH, bJ, jW, fx, fy, qM, jX, jY int32
	var bK, qN, qO, fz, jZ, fA, fB, j0, qP, j1, j2, cI, qQ, qR, qS, qT int32
	var qU, qV, qW, aF, j3, qX, fC, qY, j4, qZ, C, fD, aG, cJ, bL, j5 int32
	var fE, fF, q0, j6, j7, bM, q1, q2, fG, j8, fH, fI, j9, q3, ka, cK int32
	var q4, q5, q6, q7, q8, q9, ra, aH, kb, rb, kc, rc, kd, rd, D, fJ int32
	var aI, cL, bN, ke, fK, fL, re, kf, kg, bO, rf, rg, fM, kh, fN, fO int32
	var ki, rh, kj, kk, cM, ri, rj, rk, rl, kl, rm, rn, fP, ro, aX, rp int32
	var rq, fQ, km, rr, rs, fR, fS, rt, ru, kn, rv, rw, ko, rx, aS, ry int32
	var rz, rA, rB, rC, rD, rE, rF, rG, aJ, kp, rH, fT, rI, kq, rJ, E int32
	var fU, aK, cN, bP, kr, fV, fW, rK, ks, kt, bQ, rL, rM, fX, ku, fY int32
	var fZ, kv, rN, kw, cO, rO, rP, rQ, rR, kx, rS, rT, f0, rU, aY, rV int32
	var rW, f1, ky, rX, rY, f2, f3, rZ, r0, kz, r1, r2, kA, r3, aT, r4 int32
	var r5, r6, r7, r8, r9, sa, sb, sc, aL, kB, sd, f4, se, kC, sf, F int32
	var f5, aM, cP, bR, kD, f6, f7, sg, kE, kF, bS, sh, si, f8, kG, f9 int32
	var ga, kH, sj, kI, cQ, sk, sl, sm, sn, so, sp, sq, aN, kJ, sr, kK int32
	var ss, kL, st, G, gb, aO, cR, bT, kM, gc, gd, su, kN, kO, bU, sv int32
	var sw, ge, kP, gf, gg, kQ, sx, kR, kS, cS, sy, sz, sA, sB, sC, sD int32
	var sE, aP, kT, sF, gh, sG, kU, sH, H, gi, aQ, cT, bV, kV, gj, gk int32
	var sI, kW, kX, bW, sJ, sK, gl, kY, gm, gn, kZ, sL, k0, cU, sM, sN int32
	var sO, sP, sQ, k1, sR, aU, sS, sT, sU, sV, sW, sX int32
	var sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td int64
	var te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k8, lg, lu, lF, lI, lW, ma, mr, mG, mU, m8, nm, nA, nO, n1, of
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ot, oH, oV, o9, pn, pB, pP, p3, qh, qv, qJ, qX, rb, rs, rH, rY
	_, _, _ = sd, sr, sF
	k2 = base.AtomicLoad32_8u(m, int32(25946904), int32(0))
	if k2&1 != 0 {
		goto E
	}
	k3 = 25946904
	cV = 0
	k4 = m.G0
	aV = k4 - 32
	m.G0 = aV
	k5 = base.AtomicLoad32_8u(m, k3, cV)
	if k5 == cV {
		goto an
	}
	gq = cV
ao:
	m.G0 = aV + 32
	if gq == 0 {
		goto E
	}
	lb = m.G0
	c = lb - 16
	m.G0 = c
	lc = 25946884
	gr = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(gr)
	*(*int32)(unsafe.Add(a, _consts[2])) = 25342984
	cZ = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = cZ
	*(*int32)(unsafe.Add(a, _consts[4])) = lc
	c0 = 25946764
	*(*int32)(unsafe.Add(a, _consts[5])) = c0
	base.MemoryFill(m, c0, cZ, int32(120))
	ld = 67
	*(*uint16)(unsafe.Add(a, _consts[6])) = uint16(ld)
	*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(gr)
	*(*int32)(unsafe.Add(a, _consts[8])) = c0
	*(*int32)(unsafe.Add(a, _consts[9])) = 25345576
	*(*int32)(unsafe.Add(a, _consts[10])) = cZ
	le = 25946576
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = le
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[11]))))
	if lf != -1 {
		goto ap
	}
aq:
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	gs = 1
	lg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[10])), base.Ui32(gs)))
	c1 = I - gs
	lh = *(*int32)(unsafe.Add(a, _consts[8]))
	gt = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((lh-gt)>>2) <= uint32(c1) {
		goto ar
	}
	gz = gt
as:
	bY = *(*int32)(unsafe.Add(a, uint32(gz+c1<<2)))
	if bY == 0 {
		goto I
	}
	ln = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bY)+4)), base.Ui32(int32(-1))))
	if ln != 0 {
		goto I
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bY)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	m.StepsLeft = b - 1
	m.T0[lp].(func(*base.Module, int32))(m, bY)
	a = m.M
	b = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, _consts[13])) = 25345608
	lq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(lq+c1<<2))) = 25948172
	lr = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = lr
	ls = 25946584
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ls
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if lt != -1 {
		goto at
	}
au:
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	gA = 1
	lu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[14])), base.Ui32(gA)))
	gB = K - gA
	lv = *(*int32)(unsafe.Add(a, _consts[8]))
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((lv-gC)>>2) <= uint32(gB) {
		goto av
	}
	gI = gC
aw:
	gJ = gB << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(gI+gJ)))
	if b0 == 0 {
		goto J
	}
	lB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b0)+4)), base.Ui32(int32(-1))))
	if lB != 0 {
		goto J
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b0)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+8))
	m.StepsLeft = b - 1
	m.T0[lD].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
J:
	lE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(lE+gJ))) = 25948180
	de = 0
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(de)
	lF = 25948196
	*(*int32)(unsafe.Add(a, _consts[18])) = de
	*(*int32)(unsafe.Add(a, _consts[19])) = 25343004
	*(*int32)(unsafe.Add(a, _consts[20])) = de
	*(*int32)(unsafe.Add(a, _consts[18])) = 25343056
	lG = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lG
	lH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[21]))))
	if lH != -1 {
		goto ax
	}
ay:
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	gK = 1
	lI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[20])), base.Ui32(gK)))
	df = N - gK
	lJ = *(*int32)(unsafe.Add(a, _consts[8]))
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((lJ-gL)>>2) <= uint32(df) {
		goto az
	}
	gR = gL
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(gR+df<<2)))
	if b2 == 0 {
		goto K
	}
	lP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b2)+4)), base.Ui32(int32(-1))))
	if lP != 0 {
		goto K
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	m.StepsLeft = b - 1
	m.T0[lR].(func(*base.Module, int32))(m, b2)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, _consts[23])) = 25344520
	lS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(lS+df<<2))) = 25948188
	lT = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = lT
	lU = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lU
	lV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[25]))))
	if lV != -1 {
		goto aB
	}
aC:
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	gS = 1
	lW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[24])), base.Ui32(gS)))
	gT = P - gS
	lX = *(*int32)(unsafe.Add(a, _consts[8]))
	gU = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((lX-gU)>>2) <= uint32(gT) {
		goto aD
	}
	g0 = gU
aE:
	g1 = gT << 2
	b4 = *(*int32)(unsafe.Add(a, uint32(g0+g1)))
	if b4 == 0 {
		goto L
	}
	l3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b4)+4)), base.Ui32(int32(-1))))
	if l3 != 0 {
		goto L
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32))(m, b4)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, _consts[27])) = 25344672
	l6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l6+g1))) = 25948204
	l7 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = l7
	l8 = 25946936
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l8
	l9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[29]))))
	if l9 != -1 {
		goto aF
	}
aG:
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	g2 = 1
	ma = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[28])), base.Ui32(g2)))
	ds = R - g2
	mb = *(*int32)(unsafe.Add(a, _consts[8]))
	g3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((mb-g3)>>2) <= uint32(ds) {
		goto aH
	}
	g9 = g3
aI:
	b6 = *(*int32)(unsafe.Add(a, uint32(g9+ds<<2)))
	if b6 == 0 {
		goto M
	}
	mh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b6)+4)), base.Ui32(int32(-1))))
	if mh != 0 {
		goto M
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b6)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+8))
	m.StepsLeft = b - 1
	m.T0[mj].(func(*base.Module, int32))(m, b6)
	a = m.M
	b = m.StepsLeft
M:
	mk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(mk+ds<<2))) = 25948212
	*(*int32)(unsafe.Add(a, _consts[31])) = 25344088
	ha = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ha
	ml = base.AtomicLoad32_8u(m, int32(25946740), ha)
	if ml&1 != 0 {
		goto F
	}
	mm = 25946740
	dz = 0
	mn = m.G0
	aW = mn - 32
	m.G0 = aW
	mo = base.AtomicLoad32_8u(m, mm, dz)
	if mo == dz {
		goto aJ
	}
	hc = dz
aK:
	m.G0 = aW + 32
	if hc == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	mu = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = mu
	mv = 25946740
	hd = 0
	mw = m.G0
	aR = mw - 48
	m.G0 = aR
	mx = 1
	base.AtomicStore32_8(m, mv, hd, mx)
	m.StepsLeft = b - 1
	my = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if my == hd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aR+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b
	return 25946900
aM:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aV+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	k6 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if k6 != 0 {
		goto aN
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if cW&2 != 0 {
		goto aO
	}
	cY = cW
aP:
	if cY != 1 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	la = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if la != 0 {
		goto aM
	}
	gq = base.B2i32(cY != 1)
	goto ao
aO:
	gp = cW
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = gp | 4
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(k7)
	m.StepsLeft = b - 1
	k8 = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if cX&2 != 0 {
		gp = cX
		goto aS
	}
	cY = cX
	goto aP
aQ:
	k9 = 2
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(k9)
	goto aR
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946576, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	li = m.G0
	d = li - 144
	m.G0 = d
	c2 = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	bX = c2 - J
	aZ = bX >> 2
	if uint32(aZ) < uint32(I) {
		goto aT
	}
	if uint32(aZ) <= uint32(I) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = J + I<<2
a:
	m.G0 = d + 144
	lm = *(*int32)(unsafe.Add(a, _consts[5]))
	gz = lm
	goto as
aU:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	gu = *(*int32)(unsafe.Add(a, _consts[4]))
	c3 = gu - J
	if uint32(I) <= uint32(c3>>2) {
		goto aW
	}
	if 1073741824 <= uint32(I) {
		goto aV
	}
	lj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(lj)
	gv = c3 >> 1
	if uint32(I) < uint32(gv) {
		goto aX
	}
	gw = I
aY:
	if 2147483644 <= uint32(c3) {
		goto aZ
	}
	a0 = gw
a0:
	if uint32(a0) <= 30 {
		goto a1
	}
	if 1073741824 <= uint32(a0) {
		goto aU
	}
	m.StepsLeft = b - 1
	ll = Fn909(m, a0<<2)
	a = m.M
	b = m.StepsLeft
	c5 = ll
a2:
	gx = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c5 + a0<<(uint(gx)%32)
	c6 = c5 + bX
	c7 = (I - aZ) << (uint(gx) % 32)
	if c7 != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c7 + c6
	gy = c6 - aZ<<2
	if bX != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, _consts[5])) = gy
	sY = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = sY
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	if base.B2i32(J == 0)|base.B2i32(J == d+20) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto a
aW:
	c4 = (I - aZ) << 2
	if c4 != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, _consts[8])) = c4 + c2
	goto a
a7:
	base.MemoryFill(m, c2, int32(0), c4)
	goto a8
aX:
	gw = gv
	goto aY
aZ:
	a0 = 1073741823
	goto a0
a1:
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(lk)
	c5 = d + 20
	goto a2
a3:
	base.MemoryFill(m, c6, int32(0), c7)
	goto a4
a5:
	base.MemoryCopy(m, gy, J, bX)
	goto a6
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946584, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	lw = m.G0
	e = lw - 144
	m.G0 = e
	c8 = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	bZ = c8 - L
	a1 = bZ >> 2
	if uint32(a1) < uint32(K) {
		goto a9
	}
	if uint32(a1) <= uint32(K) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = L + K<<2
b:
	m.G0 = e + 144
	lA = *(*int32)(unsafe.Add(a, _consts[5]))
	gI = lA
	goto aw
ba:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	gD = *(*int32)(unsafe.Add(a, _consts[4]))
	c9 = gD - L
	if uint32(K) <= uint32(c9>>2) {
		goto bc
	}
	if 1073741824 <= uint32(K) {
		goto bb
	}
	lx = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(lx)
	gE = c9 >> 1
	if uint32(K) < uint32(gE) {
		goto bd
	}
	gF = K
be:
	if 2147483644 <= uint32(c9) {
		goto bf
	}
	a2 = gF
bg:
	if uint32(a2) <= 30 {
		goto bh
	}
	if 1073741824 <= uint32(a2) {
		goto ba
	}
	m.StepsLeft = b - 1
	lz = Fn909(m, a2<<2)
	a = m.M
	b = m.StepsLeft
	db = lz
bi:
	gG = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = db + a2<<(uint(gG)%32)
	dc = db + bZ
	dd = (K - a1) << (uint(gG) % 32)
	if dd != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dd + dc
	gH = dc - a1<<2
	if bZ != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, _consts[5])) = gH
	sZ = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = sZ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gD
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if base.B2i32(L == 0)|base.B2i32(L == e+20) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto b
bc:
	da = (K - a1) << 2
	if da != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, _consts[8])) = da + c8
	goto b
bn:
	base.MemoryFill(m, c8, int32(0), da)
	goto bo
bd:
	gF = gE
	goto be
bf:
	a2 = 1073741823
	goto bg
bh:
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(ly)
	db = e + 20
	goto bi
bj:
	base.MemoryFill(m, dc, int32(0), dd)
	goto bk
bl:
	base.MemoryCopy(m, gH, L, bZ)
	goto bm
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	lK = m.G0
	f = lK - 144
	m.G0 = f
	dg = *(*int32)(unsafe.Add(a, _consts[8]))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	b1 = dg - O
	a3 = b1 >> 2
	if uint32(a3) < uint32(N) {
		goto bp
	}
	if uint32(a3) <= uint32(N) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = O + N<<2
c:
	m.G0 = f + 144
	lO = *(*int32)(unsafe.Add(a, _consts[5]))
	gR = lO
	goto aA
bq:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	gM = *(*int32)(unsafe.Add(a, _consts[4]))
	dh = gM - O
	if uint32(N) <= uint32(dh>>2) {
		goto bs
	}
	if 1073741824 <= uint32(N) {
		goto br
	}
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(lL)
	gN = dh >> 1
	if uint32(N) < uint32(gN) {
		goto bt
	}
	gO = N
bu:
	if 2147483644 <= uint32(dh) {
		goto bv
	}
	a4 = gO
bw:
	if uint32(a4) <= 30 {
		goto bx
	}
	if 1073741824 <= uint32(a4) {
		goto bq
	}
	m.StepsLeft = b - 1
	lN = Fn909(m, a4<<2)
	a = m.M
	b = m.StepsLeft
	dj = lN
by:
	gP = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dj + a4<<(uint(gP)%32)
	dk = dj + b1
	dl = (N - a3) << (uint(gP) % 32)
	if dl != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dl + dk
	gQ = dk - a3<<2
	if b1 != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, _consts[5])) = gQ
	s0 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	if base.B2i32(O == 0)|base.B2i32(O == f+20) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto c
bs:
	di = (N - a3) << 2
	if di != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, _consts[8])) = di + dg
	goto c
bD:
	base.MemoryFill(m, dg, int32(0), di)
	goto bE
bt:
	gO = gN
	goto bu
bv:
	a4 = 1073741823
	goto bw
bx:
	lM = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(lM)
	dj = f + 20
	goto by
bz:
	base.MemoryFill(m, dk, int32(0), dl)
	goto bA
bB:
	base.MemoryCopy(m, gQ, O, b1)
	goto bC
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	lY = m.G0
	g = lY - 144
	m.G0 = g
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = dm - Q
	a5 = b3 >> 2
	if uint32(a5) < uint32(P) {
		goto bF
	}
	if uint32(a5) <= uint32(P) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = Q + P<<2
d:
	m.G0 = g + 144
	l2 = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = l2
	goto aE
bG:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gV = *(*int32)(unsafe.Add(a, _consts[4]))
	dn = gV - Q
	if uint32(P) <= uint32(dn>>2) {
		goto bI
	}
	if 1073741824 <= uint32(P) {
		goto bH
	}
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+140)) = uint8(lZ)
	gW = dn >> 1
	if uint32(P) < uint32(gW) {
		goto bJ
	}
	gX = P
bK:
	if 2147483644 <= uint32(dn) {
		goto bL
	}
	a6 = gX
bM:
	if uint32(a6) <= 30 {
		goto bN
	}
	if 1073741824 <= uint32(a6) {
		goto bG
	}
	m.StepsLeft = b - 1
	l1 = Fn909(m, a6<<2)
	a = m.M
	b = m.StepsLeft
	dp = l1
bO:
	gY = 2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dp + a6<<(uint(gY)%32)
	dq = dp + b3
	dr = (P - a5) << (uint(gY) % 32)
	if dr != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dr + dq
	gZ = dq - a5<<2
	if b3 != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[5])) = gZ
	s1 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gV
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	if base.B2i32(Q == 0)|base.B2i32(Q == g+20) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto d
bI:
	do = (P - a5) << 2
	if do != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, _consts[8])) = do + dm
	goto d
bT:
	base.MemoryFill(m, dm, int32(0), do)
	goto bU
bJ:
	gX = gW
	goto bK
bL:
	a6 = 1073741823
	goto bM
bN:
	l0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+140)) = uint8(l0)
	dp = g + 20
	goto bO
bP:
	base.MemoryFill(m, dq, int32(0), dr)
	goto bQ
bR:
	base.MemoryCopy(m, gZ, Q, b3)
	goto bS
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946936, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	mc = m.G0
	h = mc - 144
	m.G0 = h
	dt = *(*int32)(unsafe.Add(a, _consts[8]))
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = dt - S
	a7 = b5 >> 2
	if uint32(a7) < uint32(R) {
		goto bV
	}
	if uint32(a7) <= uint32(R) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = S + R<<2
e:
	m.G0 = h + 144
	mg = *(*int32)(unsafe.Add(a, _consts[5]))
	g9 = mg
	goto aI
bW:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	g4 = *(*int32)(unsafe.Add(a, _consts[4]))
	du = g4 - S
	if uint32(R) <= uint32(du>>2) {
		goto bY
	}
	if 1073741824 <= uint32(R) {
		goto bX
	}
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(md)
	g5 = du >> 1
	if uint32(R) < uint32(g5) {
		goto bZ
	}
	g6 = R
b0:
	if 2147483644 <= uint32(du) {
		goto b1
	}
	a8 = g6
b2:
	if uint32(a8) <= 30 {
		goto b3
	}
	if 1073741824 <= uint32(a8) {
		goto bW
	}
	m.StepsLeft = b - 1
	mf = Fn909(m, a8<<2)
	a = m.M
	b = m.StepsLeft
	dw = mf
b4:
	g7 = 2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dw + a8<<(uint(g7)%32)
	dx = dw + b5
	dy = (R - a7) << (uint(g7) % 32)
	if dy != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dy + dx
	g8 = dx - a7<<2
	if b5 != 0 {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, _consts[5])) = g8
	s2 = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	if base.B2i32(S == 0)|base.B2i32(S == h+20) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto e
bY:
	dv = (R - a7) << 2
	if dv != 0 {
		goto b9
	}
ca:
	*(*int32)(unsafe.Add(a, _consts[8])) = dv + dt
	goto e
b9:
	base.MemoryFill(m, dt, int32(0), dv)
	goto ca
bZ:
	g6 = g5
	goto b0
b1:
	a8 = 1073741823
	goto b2
b3:
	me = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(me)
	dw = h + 20
	goto b4
b5:
	base.MemoryFill(m, dx, int32(0), dy)
	goto b6
b7:
	base.MemoryCopy(m, g8, S, b5)
	goto b8
F:
	mD = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[34])) = mD
	mE = 25946944
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mE
	mF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[35]))))
	if mF != -1 {
		goto cb
	}
cc:
	T = *(*int32)(unsafe.Add(a, _consts[36]))
	he = 1
	mG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[32])), base.Ui32(he)))
	hf = T - he
	mH = *(*int32)(unsafe.Add(a, _consts[8]))
	hg = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((mH-hg)>>2) <= uint32(hf) {
		goto cd
	}
	hm = hg
ce:
	hn = hf << 2
	b8 = *(*int32)(unsafe.Add(a, uint32(hm+hn)))
	if b8 == 0 {
		goto N
	}
	mN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b8)+4)), base.Ui32(int32(-1))))
	if mN != 0 {
		goto N
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b8)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+8))
	m.StepsLeft = b - 1
	m.T0[mP].(func(*base.Module, int32))(m, b8)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, _consts[37])) = 25344820
	mQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(mQ+hn))) = 25948220
	mR = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = mR
	mS = 25946952
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mS
	mT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[39]))))
	if mT != -1 {
		goto cf
	}
cg:
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	ho = 1
	mU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[38])), base.Ui32(ho)))
	dJ = V - ho
	mV = *(*int32)(unsafe.Add(a, _consts[8]))
	hp = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((mV-hp)>>2) <= uint32(dJ) {
		goto ch
	}
	hv = hp
ci:
	ca = *(*int32)(unsafe.Add(a, uint32(hv+dJ<<2)))
	if ca == 0 {
		goto O
	}
	m1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ca)+4)), base.Ui32(int32(-1))))
	if m1 != 0 {
		goto O
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+8))
	m.StepsLeft = b - 1
	m.T0[m3].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, _consts[41])) = 25345052
	m4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(m4+dJ<<2))) = 25948232
	m5 = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = m5
	m6 = 25946968
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = m6
	m7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[43]))))
	if m7 != -1 {
		goto cj
	}
ck:
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	hw = 1
	m8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[42])), base.Ui32(hw)))
	hx = X - hw
	m9 = *(*int32)(unsafe.Add(a, _consts[8]))
	hy = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((m9-hy)>>2) <= uint32(hx) {
		goto cl
	}
	hE = hy
cm:
	hF = hx << 2
	cc = *(*int32)(unsafe.Add(a, uint32(hE+hF)))
	if cc == 0 {
		goto P
	}
	nf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cc)+4)), base.Ui32(int32(-1))))
	if nf != 0 {
		goto P
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cc)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+8))
	m.StepsLeft = b - 1
	m.T0[nh].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, _consts[45])) = 25344936
	ni = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ni+hF))) = 25948240
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nj
	nk = 25946960
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nk
	nl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[47]))))
	if nl != -1 {
		goto cn
	}
co:
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	hG = 1
	nm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[46])), base.Ui32(hG)))
	dW = Z - hG
	nn = *(*int32)(unsafe.Add(a, _consts[8]))
	hH = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((nn-hH)>>2) <= uint32(dW) {
		goto cp
	}
	hN = hH
cq:
	ce = *(*int32)(unsafe.Add(a, uint32(hN+dW<<2)))
	if ce == 0 {
		goto Q
	}
	nt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ce)+4)), base.Ui32(int32(-1))))
	if nt != 0 {
		goto Q
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ce)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+8))
	m.StepsLeft = b - 1
	m.T0[nv].(func(*base.Module, int32))(m, ce)
	a = m.M
	b = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, _consts[49])) = 25345168
	nw = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(nw+dW<<2))) = 25948248
	nx = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = nx
	ny = 25946976
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ny
	nz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if nz != -1 {
		goto cr
	}
cs:
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	hO = 1
	nA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[50])), base.Ui32(hO)))
	hP = ab - hO
	nB = *(*int32)(unsafe.Add(a, _consts[8]))
	hQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((nB-hQ)>>2) <= uint32(hP) {
		goto ct
	}
	hW = hQ
cu:
	hX = hP << 2
	cg = *(*int32)(unsafe.Add(a, uint32(hW+hX)))
	if cg == 0 {
		goto R
	}
	nH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cg)+4)), base.Ui32(int32(-1))))
	if nH != 0 {
		goto R
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cg)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+8))
	m.StepsLeft = b - 1
	m.T0[nJ].(func(*base.Module, int32))(m, cg)
	a = m.M
	b = m.StepsLeft
R:
	nK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(nK+hX))) = 25948256
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	nL = 11310
	*(*uint16)(unsafe.Add(a, _consts[54])) = uint16(nL)
	hY = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = hY
	*(*int32)(unsafe.Add(a, _consts[56])) = 25344136
	*(*int32)(unsafe.Add(a, _consts[57])) = hY
	nM = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nM
	nN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[58]))))
	if nN != -1 {
		goto cv
	}
cw:
	ad = *(*int32)(unsafe.Add(a, _consts[59]))
	hZ = 1
	nO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[57])), base.Ui32(hZ)))
	d9 = ad - hZ
	nP = *(*int32)(unsafe.Add(a, _consts[8]))
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((nP-h0)>>2) <= uint32(d9) {
		goto cx
	}
	h6 = h0
cy:
	ci = *(*int32)(unsafe.Add(a, uint32(h6+d9<<2)))
	if ci == 0 {
		goto S
	}
	nV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ci)+4)), base.Ui32(int32(-1))))
	if nV != 0 {
		goto S
	}
	nW = *(*int32)(unsafe.Add(a, uint32(ci)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+8))
	m.StepsLeft = b - 1
	m.T0[nX].(func(*base.Module, int32))(m, ci)
	a = m.M
	b = m.StepsLeft
S:
	nY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(nY+d9<<2))) = 25948264
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = 188978561070
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = h7
	*(*int32)(unsafe.Add(a, _consts[63])) = 25344176
	*(*int32)(unsafe.Add(a, _consts[64])) = h7
	nZ = 25946992
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nZ
	n0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[65]))))
	if n0 != -1 {
		goto cz
	}
cA:
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	h8 = 1
	n1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[64])), base.Ui32(h8)))
	h9 = af - h8
	n2 = *(*int32)(unsafe.Add(a, _consts[8]))
	ia = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((n2-ia)>>2) <= uint32(h9) {
		goto cB
	}
	ih = ia
cC:
	ii = h9 << 2
	ck = *(*int32)(unsafe.Add(a, uint32(ih+ii)))
	if ck == 0 {
		goto T
	}
	n8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ck)+4)), base.Ui32(int32(-1))))
	if n8 != 0 {
		goto T
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+8))
	m.StepsLeft = b - 1
	m.T0[oa].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
T:
	*(*int32)(unsafe.Add(a, _consts[67])) = 25345640
	ob = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ob+ii))) = 25948288
	oc = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = oc
	od = 25946592
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = od
	oe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[69]))))
	if oe != -1 {
		goto cD
	}
cE:
	ah = *(*int32)(unsafe.Add(a, _consts[70]))
	ij = 1
	of = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[68])), base.Ui32(ij)))
	em = ah - ij
	og = *(*int32)(unsafe.Add(a, _consts[8]))
	ik = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((og-ik)>>2) <= uint32(em) {
		goto cF
	}
	iq = ik
cG:
	cm = *(*int32)(unsafe.Add(a, uint32(iq+em<<2)))
	if cm == 0 {
		goto U
	}
	om = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cm)+4)), base.Ui32(int32(-1))))
	if om != 0 {
		goto U
	}
	on = *(*int32)(unsafe.Add(a, uint32(cm)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+8))
	m.StepsLeft = b - 1
	m.T0[oo].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, _consts[71])) = 25345888
	op = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(op+em<<2))) = 25948316
	oq = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = oq
	or = 25946600
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = or
	os = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[73]))))
	if os != -1 {
		goto cH
	}
cI:
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	ir = 1
	ot = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[72])), base.Ui32(ir)))
	is = aj - ir
	ou = *(*int32)(unsafe.Add(a, _consts[8]))
	it = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((ou-it)>>2) <= uint32(is) {
		goto cJ
	}
	iz = it
cK:
	iA = is << 2
	co = *(*int32)(unsafe.Add(a, uint32(iz+iA)))
	if co == 0 {
		goto V
	}
	oA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(co)+4)), base.Ui32(int32(-1))))
	if oA != 0 {
		goto V
	}
	oB = *(*int32)(unsafe.Add(a, uint32(co)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+8))
	m.StepsLeft = b - 1
	m.T0[oC].(func(*base.Module, int32))(m, co)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, _consts[75])) = 25346100
	oD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(oD+iA))) = 25948324
	oE = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = oE
	oF = 25946608
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oF
	oG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[77]))))
	if oG != -1 {
		goto cL
	}
cM:
	al = *(*int32)(unsafe.Add(a, _consts[78]))
	iB = 1
	oH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[76])), base.Ui32(iB)))
	ez = al - iB
	oI = *(*int32)(unsafe.Add(a, _consts[8]))
	iC = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((oI-iC)>>2) <= uint32(ez) {
		goto cN
	}
	iI = iC
cO:
	cq = *(*int32)(unsafe.Add(a, uint32(iI+ez<<2)))
	if cq == 0 {
		goto W
	}
	oO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cq)+4)), base.Ui32(int32(-1))))
	if oO != 0 {
		goto W
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cq)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+8))
	m.StepsLeft = b - 1
	m.T0[oQ].(func(*base.Module, int32))(m, cq)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, _consts[79])) = 25346336
	oR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(oR+ez<<2))) = 25948332
	oS = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = oS
	oT = 25946616
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oT
	oU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[81]))))
	if oU != -1 {
		goto cP
	}
cQ:
	an = *(*int32)(unsafe.Add(a, _consts[82]))
	iJ = 1
	oV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[80])), base.Ui32(iJ)))
	iK = an - iJ
	oW = *(*int32)(unsafe.Add(a, _consts[8]))
	iL = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((oW-iL)>>2) <= uint32(iK) {
		goto cR
	}
	iR = iL
cS:
	iS = iK << 2
	cs = *(*int32)(unsafe.Add(a, uint32(iR+iS)))
	if cs == 0 {
		goto X
	}
	o2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cs)+4)), base.Ui32(int32(-1))))
	if o2 != 0 {
		goto X
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+8))
	m.StepsLeft = b - 1
	m.T0[o4].(func(*base.Module, int32))(m, cs)
	a = m.M
	b = m.StepsLeft
X:
	*(*int32)(unsafe.Add(a, _consts[83])) = 25347332
	o5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(o5+iS))) = 25948340
	o6 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = o6
	o7 = 25946656
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o7
	o8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[85]))))
	if o8 != -1 {
		goto cT
	}
cU:
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	iT = 1
	o9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[84])), base.Ui32(iT)))
	eM = ap - iT
	pa = *(*int32)(unsafe.Add(a, _consts[8]))
	iU = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((pa-iU)>>2) <= uint32(eM) {
		goto cV
	}
	i0 = iU
cW:
	cu = *(*int32)(unsafe.Add(a, uint32(i0+eM<<2)))
	if cu == 0 {
		goto Y
	}
	pg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cu)+4)), base.Ui32(int32(-1))))
	if pg != 0 {
		goto Y
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cu)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+8))
	m.StepsLeft = b - 1
	m.T0[pi].(func(*base.Module, int32))(m, cu)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, _consts[87])) = 25347480
	pj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(pj+eM<<2))) = 25948348
	pk = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = pk
	pl = 25946664
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pl
	pm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[89]))))
	if pm != -1 {
		goto cX
	}
cY:
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	i1 = 1
	pn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[88])), base.Ui32(i1)))
	i2 = ar - i1
	po = *(*int32)(unsafe.Add(a, _consts[8]))
	i3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((po-i3)>>2) <= uint32(i2) {
		goto cZ
	}
	i9 = i3
c0:
	ja = i2 << 2
	cw = *(*int32)(unsafe.Add(a, uint32(i9+ja)))
	if cw == 0 {
		goto Z
	}
	pu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cw)+4)), base.Ui32(int32(-1))))
	if pu != 0 {
		goto Z
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cw)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+8))
	m.StepsLeft = b - 1
	m.T0[pw].(func(*base.Module, int32))(m, cw)
	a = m.M
	b = m.StepsLeft
Z:
	*(*int32)(unsafe.Add(a, _consts[91])) = 25347596
	px = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(px+ja))) = 25948356
	py = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = py
	pz = 25946672
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pz
	pA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[93]))))
	if pA != -1 {
		goto c1
	}
c2:
	at = *(*int32)(unsafe.Add(a, _consts[94]))
	jb = 1
	pB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[92])), base.Ui32(jb)))
	eZ = at - jb
	pC = *(*int32)(unsafe.Add(a, _consts[8]))
	jc = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((pC-jc)>>2) <= uint32(eZ) {
		goto c3
	}
	ji = jc
c4:
	cy = *(*int32)(unsafe.Add(a, uint32(ji+eZ<<2)))
	if cy == 0 {
		goto aa
	}
	pI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cy)+4)), base.Ui32(int32(-1))))
	if pI != 0 {
		goto aa
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+8))
	m.StepsLeft = b - 1
	m.T0[pK].(func(*base.Module, int32))(m, cy)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, _consts[95])) = 25347712
	pL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(pL+eZ<<2))) = 25948364
	pM = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = pM
	pN = 25946680
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pN
	pO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[97]))))
	if pO != -1 {
		goto c5
	}
c6:
	av = *(*int32)(unsafe.Add(a, _consts[98]))
	jj = 1
	pP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[96])), base.Ui32(jj)))
	jk = av - jj
	pQ = *(*int32)(unsafe.Add(a, _consts[8]))
	jl = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((pQ-jl)>>2) <= uint32(jk) {
		goto c7
	}
	jr = jl
c8:
	js = jk << 2
	cA = *(*int32)(unsafe.Add(a, uint32(jr+js)))
	if cA == 0 {
		goto ab
	}
	pW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cA)+4)), base.Ui32(int32(-1))))
	if pW != 0 {
		goto ab
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cA)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+8))
	m.StepsLeft = b - 1
	m.T0[pY].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, _consts[99])) = 25347828
	pZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(pZ+js))) = 25948372
	p0 = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = p0
	p1 = 25946688
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p1
	p2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[101]))))
	if p2 != -1 {
		goto c9
	}
da:
	ax = *(*int32)(unsafe.Add(a, _consts[102]))
	jt = 1
	p3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[100])), base.Ui32(jt)))
	fc = ax - jt
	p4 = *(*int32)(unsafe.Add(a, _consts[8]))
	ju = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((p4-ju)>>2) <= uint32(fc) {
		goto db
	}
	jA = ju
dc:
	cC = *(*int32)(unsafe.Add(a, uint32(jA+fc<<2)))
	if cC == 0 {
		goto ac
	}
	qa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cC)+4)), base.Ui32(int32(-1))))
	if qa != 0 {
		goto ac
	}
	qb = *(*int32)(unsafe.Add(a, uint32(cC)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+8))
	m.StepsLeft = b - 1
	m.T0[qc].(func(*base.Module, int32))(m, cC)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, _consts[103])) = 25347996
	qd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(qd+fc<<2))) = 25948380
	qe = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = qe
	qf = 25946696
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qf
	qg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[105]))))
	if qg != -1 {
		goto dd
	}
de:
	az = *(*int32)(unsafe.Add(a, _consts[106]))
	jB = 1
	qh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[104])), base.Ui32(jB)))
	jC = az - jB
	qi = *(*int32)(unsafe.Add(a, _consts[8]))
	jD = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((qi-jD)>>2) <= uint32(jC) {
		goto df
	}
	jJ = jD
dg:
	jK = jC << 2
	cE = *(*int32)(unsafe.Add(a, uint32(jJ+jK)))
	if cE == 0 {
		goto ad
	}
	qo = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cE)+4)), base.Ui32(int32(-1))))
	if qo != 0 {
		goto ad
	}
	qp = *(*int32)(unsafe.Add(a, uint32(cE)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+8))
	m.StepsLeft = b - 1
	m.T0[qq].(func(*base.Module, int32))(m, cE)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, _consts[107])) = 25348164
	qr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(qr+jK))) = 25948388
	qs = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = qs
	qt = 25946704
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qt
	qu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[109]))))
	if qu != -1 {
		goto dh
	}
di:
	aB = *(*int32)(unsafe.Add(a, _consts[110]))
	jL = 1
	qv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[108])), base.Ui32(jL)))
	fp = aB - jL
	qw = *(*int32)(unsafe.Add(a, _consts[8]))
	jM = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((qw-jM)>>2) <= uint32(fp) {
		goto dj
	}
	jS = jM
dk:
	cG = *(*int32)(unsafe.Add(a, uint32(jS+fp<<2)))
	if cG == 0 {
		goto ae
	}
	qC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cG)+4)), base.Ui32(int32(-1))))
	if qC != 0 {
		goto ae
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cG)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+8))
	m.StepsLeft = b - 1
	m.T0[qE].(func(*base.Module, int32))(m, cG)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, _consts[111])) = 25348332
	qF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(qF+fp<<2))) = 25948396
	qG = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = qG
	qH = 25946712
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qH
	qI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[113]))))
	if qI != -1 {
		goto dl
	}
dm:
	aD = *(*int32)(unsafe.Add(a, _consts[114]))
	jT = 1
	qJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[112])), base.Ui32(jT)))
	jU = aD - jT
	qK = *(*int32)(unsafe.Add(a, _consts[8]))
	jV = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((qK-jV)>>2) <= uint32(jU) {
		goto dn
	}
	j1 = jV
do:
	j2 = jU << 2
	cI = *(*int32)(unsafe.Add(a, uint32(j1+j2)))
	if cI == 0 {
		goto af
	}
	qQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cI)+4)), base.Ui32(int32(-1))))
	if qQ != 0 {
		goto af
	}
	qR = *(*int32)(unsafe.Add(a, uint32(cI)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+8))
	m.StepsLeft = b - 1
	m.T0[qS].(func(*base.Module, int32))(m, cI)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, _consts[115])) = 25346584
	*(*int32)(unsafe.Add(a, _consts[116])) = 25346536
	qT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(qT+j2))) = 25948404
	qU = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = qU
	qV = 25946624
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qV
	qW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[118]))))
	if qW != -1 {
		goto dp
	}
dq:
	aF = *(*int32)(unsafe.Add(a, _consts[119]))
	j3 = 1
	qX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[117])), base.Ui32(j3)))
	fC = aF - j3
	qY = *(*int32)(unsafe.Add(a, _consts[8]))
	j4 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((qY-j4)>>2) <= uint32(fC) {
		goto dr
	}
	ka = j4
ds:
	cK = *(*int32)(unsafe.Add(a, uint32(ka+fC<<2)))
	if cK == 0 {
		goto ag
	}
	q4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cK)+4)), base.Ui32(int32(-1))))
	if q4 != 0 {
		goto ag
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	m.StepsLeft = b - 1
	m.T0[q6].(func(*base.Module, int32))(m, cK)
	a = m.M
	b = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, _consts[120])) = 25346852
	*(*int32)(unsafe.Add(a, _consts[121])) = 25346804
	q7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(q7+fC<<2))) = 25948412
	q8 = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = q8
	q9 = 25946632
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q9
	ra = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[123]))))
	if ra != -1 {
		goto dt
	}
du:
	aH = *(*int32)(unsafe.Add(a, _consts[124]))
	kb = 1
	rb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[122])), base.Ui32(kb)))
	kc = aH - kb
	rc = *(*int32)(unsafe.Add(a, _consts[8]))
	kd = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((rc-kd)>>2) <= uint32(kc) {
		goto dv
	}
	kj = kd
dw:
	kk = kc << 2
	cM = *(*int32)(unsafe.Add(a, uint32(kj+kk)))
	if cM == 0 {
		goto ah
	}
	ri = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cM)+4)), base.Ui32(int32(-1))))
	if ri != 0 {
		goto ah
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cM)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+8))
	m.StepsLeft = b - 1
	m.T0[rk].(func(*base.Module, int32))(m, cM)
	a = m.M
	b = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, _consts[125])) = 25344464
	rl = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(rl+kk))) = 25948424
	kl = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = kl
	rm = base.AtomicLoad32_8u(m, int32(25946740), kl)
	if rm&1 != 0 {
		goto G
	}
	rn = 25946740
	fP = 0
	ro = m.G0
	aX = ro - 32
	m.G0 = aX
	rp = base.AtomicLoad32_8u(m, rn, fP)
	if rp == fP {
		goto dx
	}
	kn = fP
dy:
	m.G0 = aX + 32
	if kn == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	rv = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = rv
	rw = 25946740
	ko = 0
	rx = m.G0
	aS = rx - 48
	m.G0 = aS
	ry = 1
	base.AtomicStore32_8(m, rw, ko, ry)
	m.StepsLeft = b - 1
	rz = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if rz == ko {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aS+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aW+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	mp = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if mp != 0 {
		goto dB
	}
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if dA&2 != 0 {
		goto dC
	}
	dC = dA
dD:
	if dC != 1 {
		goto dE
	}
dF:
	m.StepsLeft = b - 1
	mt = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if mt != 0 {
		goto dA
	}
	hc = base.B2i32(dC != 1)
	goto aK
dC:
	hb = dA
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = hb | 4
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(mq)
	m.StepsLeft = b - 1
	mr = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if dB&2 != 0 {
		hb = dB
		goto dG
	}
	dC = dB
	goto dD
dE:
	ms = 2
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(ms)
	goto dF
dH:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, aR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aR+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mz = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	mA = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(mA)
	m.StepsLeft = b - 1
	mB = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if mB != 0 {
		goto dI
	}
	if mz&4 != 0 {
		goto dJ
	}
dK:
	m.G0 = aR + 48
	goto F
dJ:
	m.StepsLeft = b - 1
	mC = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if mC != 0 {
		goto dH
	}
	goto dK
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946944, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	mI = m.G0
	i = mI - 144
	m.G0 = i
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = dD - U
	a9 = b7 >> 2
	if uint32(a9) < uint32(T) {
		goto dL
	}
	if uint32(a9) <= uint32(T) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = U + T<<2
f:
	m.G0 = i + 144
	mM = *(*int32)(unsafe.Add(a, _consts[5]))
	hm = mM
	goto ce
dM:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	hh = *(*int32)(unsafe.Add(a, _consts[4]))
	dE = hh - U
	if uint32(T) <= uint32(dE>>2) {
		goto dO
	}
	if 1073741824 <= uint32(T) {
		goto dN
	}
	mJ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+140)) = uint8(mJ)
	hi = dE >> 1
	if uint32(T) < uint32(hi) {
		goto dP
	}
	hj = T
dQ:
	if 2147483644 <= uint32(dE) {
		goto dR
	}
	ba = hj
dS:
	if uint32(ba) <= 30 {
		goto dT
	}
	if 1073741824 <= uint32(ba) {
		goto dM
	}
	m.StepsLeft = b - 1
	mL = Fn909(m, ba<<2)
	a = m.M
	b = m.StepsLeft
	dG = mL
dU:
	hk = 2
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dG + ba<<(uint(hk)%32)
	dH = dG + b7
	dI = (T - a9) << (uint(hk) % 32)
	if dI != 0 {
		goto dV
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dI + dH
	hl = dH - a9<<2
	if b7 != 0 {
		goto dX
	}
dY:
	*(*int32)(unsafe.Add(a, _consts[5])) = hl
	s3 = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hh
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	if base.B2i32(U == 0)|base.B2i32(U == i+20) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto f
dO:
	dF = (T - a9) << 2
	if dF != 0 {
		goto dZ
	}
d0:
	*(*int32)(unsafe.Add(a, _consts[8])) = dF + dD
	goto f
dZ:
	base.MemoryFill(m, dD, int32(0), dF)
	goto d0
dP:
	hj = hi
	goto dQ
dR:
	ba = 1073741823
	goto dS
dT:
	mK = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+140)) = uint8(mK)
	dG = i + 20
	goto dU
dV:
	base.MemoryFill(m, dH, int32(0), dI)
	goto dW
dX:
	base.MemoryCopy(m, hl, U, b7)
	goto dY
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946952, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	mW = m.G0
	j = mW - 144
	m.G0 = j
	dK = *(*int32)(unsafe.Add(a, _consts[8]))
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	b9 = dK - W
	bb = b9 >> 2
	if uint32(bb) < uint32(V) {
		goto d1
	}
	if uint32(bb) <= uint32(V) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = W + V<<2
g:
	m.G0 = j + 144
	m0 = *(*int32)(unsafe.Add(a, _consts[5]))
	hv = m0
	goto ci
d2:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	hq = *(*int32)(unsafe.Add(a, _consts[4]))
	dL = hq - W
	if uint32(V) <= uint32(dL>>2) {
		goto d4
	}
	if 1073741824 <= uint32(V) {
		goto d3
	}
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+140)) = uint8(mX)
	hr = dL >> 1
	if uint32(V) < uint32(hr) {
		goto d5
	}
	hs = V
d6:
	if 2147483644 <= uint32(dL) {
		goto d7
	}
	bc = hs
d8:
	if uint32(bc) <= 30 {
		goto d9
	}
	if 1073741824 <= uint32(bc) {
		goto d2
	}
	m.StepsLeft = b - 1
	mZ = Fn909(m, bc<<2)
	a = m.M
	b = m.StepsLeft
	dN = mZ
ea:
	ht = 2
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dN + bc<<(uint(ht)%32)
	dO = dN + b9
	dP = (V - bb) << (uint(ht) % 32)
	if dP != 0 {
		goto eb
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dP + dO
	hu = dO - bb<<2
	if b9 != 0 {
		goto ed
	}
ee:
	*(*int32)(unsafe.Add(a, _consts[5])) = hu
	s4 = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = hq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	if base.B2i32(W == 0)|base.B2i32(W == j+20) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto g
d4:
	dM = (V - bb) << 2
	if dM != 0 {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, _consts[8])) = dM + dK
	goto g
ef:
	base.MemoryFill(m, dK, int32(0), dM)
	goto eg
d5:
	hs = hr
	goto d6
d7:
	bc = 1073741823
	goto d8
d9:
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+140)) = uint8(mY)
	dN = j + 20
	goto ea
eb:
	base.MemoryFill(m, dO, int32(0), dP)
	goto ec
ed:
	base.MemoryCopy(m, hu, W, b9)
	goto ee
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946968, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto ck
cl:
	na = m.G0
	k = na - 144
	m.G0 = k
	dQ = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = dQ - Y
	bd = cb >> 2
	if uint32(bd) < uint32(X) {
		goto eh
	}
	if uint32(bd) <= uint32(X) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = Y + X<<2
h:
	m.G0 = k + 144
	ne = *(*int32)(unsafe.Add(a, _consts[5]))
	hE = ne
	goto cm
ei:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	hz = *(*int32)(unsafe.Add(a, _consts[4]))
	dR = hz - Y
	if uint32(X) <= uint32(dR>>2) {
		goto ek
	}
	if 1073741824 <= uint32(X) {
		goto ej
	}
	nb = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+140)) = uint8(nb)
	hA = dR >> 1
	if uint32(X) < uint32(hA) {
		goto el
	}
	hB = X
em:
	if 2147483644 <= uint32(dR) {
		goto en
	}
	be = hB
eo:
	if uint32(be) <= 30 {
		goto ep
	}
	if 1073741824 <= uint32(be) {
		goto ei
	}
	m.StepsLeft = b - 1
	nd = Fn909(m, be<<2)
	a = m.M
	b = m.StepsLeft
	dT = nd
eq:
	hC = 2
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dT + be<<(uint(hC)%32)
	dU = dT + cb
	dV = (X - bd) << (uint(hC) % 32)
	if dV != 0 {
		goto er
	}
es:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dV + dU
	hD = dU - bd<<2
	if cb != 0 {
		goto et
	}
eu:
	*(*int32)(unsafe.Add(a, _consts[5])) = hD
	s5 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = hz
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	if base.B2i32(Y == 0)|base.B2i32(Y == k+20) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto h
ek:
	dS = (X - bd) << 2
	if dS != 0 {
		goto ev
	}
ew:
	*(*int32)(unsafe.Add(a, _consts[8])) = dS + dQ
	goto h
ev:
	base.MemoryFill(m, dQ, int32(0), dS)
	goto ew
el:
	hB = hA
	goto em
en:
	be = 1073741823
	goto eo
ep:
	nc = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+140)) = uint8(nc)
	dT = k + 20
	goto eq
er:
	base.MemoryFill(m, dU, int32(0), dV)
	goto es
et:
	base.MemoryCopy(m, hD, Y, cb)
	goto eu
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946960, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	no = m.G0
	l = no - 144
	m.G0 = l
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = dX - aa
	bf = cd >> 2
	if uint32(bf) < uint32(Z) {
		goto ex
	}
	if uint32(bf) <= uint32(Z) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aa + Z<<2
i:
	m.G0 = l + 144
	ns = *(*int32)(unsafe.Add(a, _consts[5]))
	hN = ns
	goto cq
ey:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	hI = *(*int32)(unsafe.Add(a, _consts[4]))
	dY = hI - aa
	if uint32(Z) <= uint32(dY>>2) {
		goto eA
	}
	if 1073741824 <= uint32(Z) {
		goto ez
	}
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+140)) = uint8(np)
	hJ = dY >> 1
	if uint32(Z) < uint32(hJ) {
		goto eB
	}
	hK = Z
eC:
	if 2147483644 <= uint32(dY) {
		goto eD
	}
	bg = hK
eE:
	if uint32(bg) <= 30 {
		goto eF
	}
	if 1073741824 <= uint32(bg) {
		goto ey
	}
	m.StepsLeft = b - 1
	nr = Fn909(m, bg<<2)
	a = m.M
	b = m.StepsLeft
	d0 = nr
eG:
	hL = 2
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d0 + bg<<(uint(hL)%32)
	d1 = d0 + cd
	d2 = (Z - bf) << (uint(hL) % 32)
	if d2 != 0 {
		goto eH
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d2 + d1
	hM = d1 - bf<<2
	if cd != 0 {
		goto eJ
	}
eK:
	*(*int32)(unsafe.Add(a, _consts[5])) = hM
	s6 = *(*int64)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s6
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = hI
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	if base.B2i32(aa == 0)|base.B2i32(aa == l+20) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto i
eA:
	dZ = (Z - bf) << 2
	if dZ != 0 {
		goto eL
	}
eM:
	*(*int32)(unsafe.Add(a, _consts[8])) = dZ + dX
	goto i
eL:
	base.MemoryFill(m, dX, int32(0), dZ)
	goto eM
eB:
	hK = hJ
	goto eC
eD:
	bg = 1073741823
	goto eE
eF:
	nq = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+140)) = uint8(nq)
	d0 = l + 20
	goto eG
eH:
	base.MemoryFill(m, d1, int32(0), d2)
	goto eI
eJ:
	base.MemoryCopy(m, hM, aa, cd)
	goto eK
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946976, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cs
ct:
	nC = m.G0
	n = nC - 144
	m.G0 = n
	d3 = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = d3 - ac
	bh = cf >> 2
	if uint32(bh) < uint32(ab) {
		goto eN
	}
	if uint32(bh) <= uint32(ab) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ac + ab<<2
j:
	m.G0 = n + 144
	nG = *(*int32)(unsafe.Add(a, _consts[5]))
	hW = nG
	goto cu
eO:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	hR = *(*int32)(unsafe.Add(a, _consts[4]))
	d4 = hR - ac
	if uint32(ab) <= uint32(d4>>2) {
		goto eQ
	}
	if 1073741824 <= uint32(ab) {
		goto eP
	}
	nD = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+140)) = uint8(nD)
	hS = d4 >> 1
	if uint32(ab) < uint32(hS) {
		goto eR
	}
	hT = ab
eS:
	if 2147483644 <= uint32(d4) {
		goto eT
	}
	bi = hT
eU:
	if uint32(bi) <= 30 {
		goto eV
	}
	if 1073741824 <= uint32(bi) {
		goto eO
	}
	m.StepsLeft = b - 1
	nF = Fn909(m, bi<<2)
	a = m.M
	b = m.StepsLeft
	d6 = nF
eW:
	hU = 2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d6 + bi<<(uint(hU)%32)
	d7 = d6 + cf
	d8 = (ab - bh) << (uint(hU) % 32)
	if d8 != 0 {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d8 + d7
	hV = d7 - bh<<2
	if cf != 0 {
		goto eZ
	}
e0:
	*(*int32)(unsafe.Add(a, _consts[5])) = hV
	s7 = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s7
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = hR
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	if base.B2i32(ac == 0)|base.B2i32(ac == n+20) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto j
eQ:
	d5 = (ab - bh) << 2
	if d5 != 0 {
		goto e1
	}
e2:
	*(*int32)(unsafe.Add(a, _consts[8])) = d5 + d3
	goto j
e1:
	base.MemoryFill(m, d3, int32(0), d5)
	goto e2
eR:
	hT = hS
	goto eS
eT:
	bi = 1073741823
	goto eU
eV:
	nE = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+140)) = uint8(nE)
	d6 = n + 20
	goto eW
eX:
	base.MemoryFill(m, d7, int32(0), d8)
	goto eY
eZ:
	base.MemoryCopy(m, hV, ac, cf)
	goto e0
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cw
cx:
	nQ = m.G0
	o = nQ - 144
	m.G0 = o
	ea = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = ea - ae
	bj = ch >> 2
	if uint32(bj) < uint32(ad) {
		goto e3
	}
	if uint32(bj) <= uint32(ad) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ae + ad<<2
k:
	m.G0 = o + 144
	nU = *(*int32)(unsafe.Add(a, _consts[5]))
	h6 = nU
	goto cy
e4:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	h1 = *(*int32)(unsafe.Add(a, _consts[4]))
	eb = h1 - ae
	if uint32(ad) <= uint32(eb>>2) {
		goto e6
	}
	if 1073741824 <= uint32(ad) {
		goto e5
	}
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+140)) = uint8(nR)
	h2 = eb >> 1
	if uint32(ad) < uint32(h2) {
		goto e7
	}
	h3 = ad
e8:
	if 2147483644 <= uint32(eb) {
		goto e9
	}
	bk = h3
fa:
	if uint32(bk) <= 30 {
		goto fb
	}
	if 1073741824 <= uint32(bk) {
		goto e4
	}
	m.StepsLeft = b - 1
	nT = Fn909(m, bk<<2)
	a = m.M
	b = m.StepsLeft
	ed = nT
fc:
	h4 = 2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ed + bk<<(uint(h4)%32)
	ee = ed + ch
	ef = (ad - bj) << (uint(h4) % 32)
	if ef != 0 {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ef + ee
	h5 = ee - bj<<2
	if ch != 0 {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, _consts[5])) = h5
	s8 = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s8
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ae
	if base.B2i32(ae == 0)|base.B2i32(ae == o+20) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto k
e6:
	ec = (ad - bj) << 2
	if ec != 0 {
		goto fh
	}
fi:
	*(*int32)(unsafe.Add(a, _consts[8])) = ec + ea
	goto k
fh:
	base.MemoryFill(m, ea, int32(0), ec)
	goto fi
e7:
	h3 = h2
	goto e8
e9:
	bk = 1073741823
	goto fa
fb:
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+140)) = uint8(nS)
	ed = o + 20
	goto fc
fd:
	base.MemoryFill(m, ee, int32(0), ef)
	goto fe
ff:
	base.MemoryCopy(m, h5, ae, ch)
	goto fg
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946992, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	n3 = m.G0
	p = n3 - 144
	m.G0 = p
	eg = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = eg - ag
	bl = cj >> 2
	if uint32(bl) < uint32(af) {
		goto fj
	}
	if uint32(bl) <= uint32(af) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ag + af<<2
l:
	m.G0 = p + 144
	n7 = *(*int32)(unsafe.Add(a, _consts[5]))
	ih = n7
	goto cC
fk:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	ib = *(*int32)(unsafe.Add(a, _consts[4]))
	eh = ib - ag
	if uint32(af) <= uint32(eh>>2) {
		goto fm
	}
	if 1073741824 <= uint32(af) {
		goto fl
	}
	n4 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+140)) = uint8(n4)
	ic = eh >> 1
	if uint32(af) < uint32(ic) {
		goto fn
	}
	id = af
fo:
	if 2147483644 <= uint32(eh) {
		goto fp
	}
	bm = id
fq:
	if uint32(bm) <= 30 {
		goto fr
	}
	if 1073741824 <= uint32(bm) {
		goto fk
	}
	m.StepsLeft = b - 1
	n6 = Fn909(m, bm<<2)
	a = m.M
	b = m.StepsLeft
	ej = n6
fs:
	ie = 2
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ej + bm<<(uint(ie)%32)
	ek = ej + cj
	el = (af - bl) << (uint(ie) % 32)
	if el != 0 {
		goto ft
	}
fu:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = el + ek
	ig = ek - bl<<2
	if cj != 0 {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, _consts[5])) = ig
	s9 = *(*int64)(unsafe.Add(a, uint32(p)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = s9
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ag
	if base.B2i32(ag == 0)|base.B2i32(ag == p+20) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto l
fm:
	ei = (af - bl) << 2
	if ei != 0 {
		goto fx
	}
fy:
	*(*int32)(unsafe.Add(a, _consts[8])) = ei + eg
	goto l
fx:
	base.MemoryFill(m, eg, int32(0), ei)
	goto fy
fn:
	id = ic
	goto fo
fp:
	bm = 1073741823
	goto fq
fr:
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+140)) = uint8(n5)
	ej = p + 20
	goto fs
ft:
	base.MemoryFill(m, ek, int32(0), el)
	goto fu
fv:
	base.MemoryCopy(m, ig, ag, cj)
	goto fw
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946592, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	oh = m.G0
	q = oh - 144
	m.G0 = q
	en = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	cl = en - ai
	bn = cl >> 2
	if uint32(bn) < uint32(ah) {
		goto fz
	}
	if uint32(bn) <= uint32(ah) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ai + ah<<2
m:
	m.G0 = q + 144
	ol = *(*int32)(unsafe.Add(a, _consts[5]))
	iq = ol
	goto cG
fA:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	il = *(*int32)(unsafe.Add(a, _consts[4]))
	eo = il - ai
	if uint32(ah) <= uint32(eo>>2) {
		goto fC
	}
	if 1073741824 <= uint32(ah) {
		goto fB
	}
	oi = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+140)) = uint8(oi)
	im = eo >> 1
	if uint32(ah) < uint32(im) {
		goto fD
	}
	in = ah
fE:
	if 2147483644 <= uint32(eo) {
		goto fF
	}
	bo = in
fG:
	if uint32(bo) <= 30 {
		goto fH
	}
	if 1073741824 <= uint32(bo) {
		goto fA
	}
	m.StepsLeft = b - 1
	ok = Fn909(m, bo<<2)
	a = m.M
	b = m.StepsLeft
	eq = ok
fI:
	io = 2
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = eq + bo<<(uint(io)%32)
	er = eq + cl
	es = (ah - bn) << (uint(io) % 32)
	if es != 0 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = es + er
	ip = er - bn<<2
	if cl != 0 {
		goto fL
	}
fM:
	*(*int32)(unsafe.Add(a, _consts[5])) = ip
	ta = *(*int64)(unsafe.Add(a, uint32(q)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = ta
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = il
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	if base.B2i32(ai == 0)|base.B2i32(ai == q+20) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto m
fC:
	ep = (ah - bn) << 2
	if ep != 0 {
		goto fN
	}
fO:
	*(*int32)(unsafe.Add(a, _consts[8])) = ep + en
	goto m
fN:
	base.MemoryFill(m, en, int32(0), ep)
	goto fO
fD:
	in = im
	goto fE
fF:
	bo = 1073741823
	goto fG
fH:
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+140)) = uint8(oj)
	eq = q + 20
	goto fI
fJ:
	base.MemoryFill(m, er, int32(0), es)
	goto fK
fL:
	base.MemoryCopy(m, ip, ai, cl)
	goto fM
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946600, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	ov = m.G0
	r = ov - 144
	m.G0 = r
	et = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	cn = et - ak
	bp = cn >> 2
	if uint32(bp) < uint32(aj) {
		goto fP
	}
	if uint32(bp) <= uint32(aj) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ak + aj<<2
n:
	m.G0 = r + 144
	oz = *(*int32)(unsafe.Add(a, _consts[5]))
	iz = oz
	goto cK
fQ:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	iu = *(*int32)(unsafe.Add(a, _consts[4]))
	eu = iu - ak
	if uint32(aj) <= uint32(eu>>2) {
		goto fS
	}
	if 1073741824 <= uint32(aj) {
		goto fR
	}
	ow = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+140)) = uint8(ow)
	iv = eu >> 1
	if uint32(aj) < uint32(iv) {
		goto fT
	}
	iw = aj
fU:
	if 2147483644 <= uint32(eu) {
		goto fV
	}
	bq = iw
fW:
	if uint32(bq) <= 30 {
		goto fX
	}
	if 1073741824 <= uint32(bq) {
		goto fQ
	}
	m.StepsLeft = b - 1
	oy = Fn909(m, bq<<2)
	a = m.M
	b = m.StepsLeft
	ew = oy
fY:
	ix = 2
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ew + bq<<(uint(ix)%32)
	ex = ew + cn
	ey = (aj - bp) << (uint(ix) % 32)
	if ey != 0 {
		goto fZ
	}
f0:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ey + ex
	iy = ex - bp<<2
	if cn != 0 {
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, _consts[5])) = iy
	tb = *(*int64)(unsafe.Add(a, uint32(r)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tb
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = iu
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ak
	if base.B2i32(ak == 0)|base.B2i32(ak == r+20) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto n
fS:
	ev = (aj - bp) << 2
	if ev != 0 {
		goto f3
	}
f4:
	*(*int32)(unsafe.Add(a, _consts[8])) = ev + et
	goto n
f3:
	base.MemoryFill(m, et, int32(0), ev)
	goto f4
fT:
	iw = iv
	goto fU
fV:
	bq = 1073741823
	goto fW
fX:
	ox = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+140)) = uint8(ox)
	ew = r + 20
	goto fY
fZ:
	base.MemoryFill(m, ex, int32(0), ey)
	goto f0
f1:
	base.MemoryCopy(m, iy, ak, cn)
	goto f2
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946608, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	oJ = m.G0
	s = oJ - 144
	m.G0 = s
	eA = *(*int32)(unsafe.Add(a, _consts[8]))
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	cp = eA - am
	br = cp >> 2
	if uint32(br) < uint32(al) {
		goto f5
	}
	if uint32(br) <= uint32(al) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = am + al<<2
o:
	m.G0 = s + 144
	oN = *(*int32)(unsafe.Add(a, _consts[5]))
	iI = oN
	goto cO
f6:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	iD = *(*int32)(unsafe.Add(a, _consts[4]))
	eB = iD - am
	if uint32(al) <= uint32(eB>>2) {
		goto f8
	}
	if 1073741824 <= uint32(al) {
		goto f7
	}
	oK = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+140)) = uint8(oK)
	iE = eB >> 1
	if uint32(al) < uint32(iE) {
		goto f9
	}
	iF = al
ga:
	if 2147483644 <= uint32(eB) {
		goto gb
	}
	bs = iF
gc:
	if uint32(bs) <= 30 {
		goto gd
	}
	if 1073741824 <= uint32(bs) {
		goto f6
	}
	m.StepsLeft = b - 1
	oM = Fn909(m, bs<<2)
	a = m.M
	b = m.StepsLeft
	eD = oM
ge:
	iG = 2
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eD + bs<<(uint(iG)%32)
	eE = eD + cp
	eF = (al - br) << (uint(iG) % 32)
	if eF != 0 {
		goto gf
	}
gg:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = eF + eE
	iH = eE - br<<2
	if cp != 0 {
		goto gh
	}
gi:
	*(*int32)(unsafe.Add(a, _consts[5])) = iH
	tc = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tc
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = iD
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	if base.B2i32(am == 0)|base.B2i32(am == s+20) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto o
f8:
	eC = (al - br) << 2
	if eC != 0 {
		goto gj
	}
gk:
	*(*int32)(unsafe.Add(a, _consts[8])) = eC + eA
	goto o
gj:
	base.MemoryFill(m, eA, int32(0), eC)
	goto gk
f9:
	iF = iE
	goto ga
gb:
	bs = 1073741823
	goto gc
gd:
	oL = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+140)) = uint8(oL)
	eD = s + 20
	goto ge
gf:
	base.MemoryFill(m, eE, int32(0), eF)
	goto gg
gh:
	base.MemoryCopy(m, iH, am, cp)
	goto gi
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946616, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cQ
cR:
	oX = m.G0
	t = oX - 144
	m.G0 = t
	eG = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = eG - ao
	bt = cr >> 2
	if uint32(bt) < uint32(an) {
		goto gl
	}
	if uint32(bt) <= uint32(an) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ao + an<<2
p:
	m.G0 = t + 144
	o1 = *(*int32)(unsafe.Add(a, _consts[5]))
	iR = o1
	goto cS
gm:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	iM = *(*int32)(unsafe.Add(a, _consts[4]))
	eH = iM - ao
	if uint32(an) <= uint32(eH>>2) {
		goto gp
	}
	if 1073741824 <= uint32(an) {
		goto gn
	}
	oY = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+140)) = uint8(oY)
	iN = eH >> 1
	if uint32(an) < uint32(iN) {
		goto gq
	}
	iO = an
gr:
	if 2147483644 <= uint32(eH) {
		goto gs
	}
	bu = iO
gt:
	if uint32(bu) <= 30 {
		goto gu
	}
	if 1073741824 <= uint32(bu) {
		goto gm
	}
	m.StepsLeft = b - 1
	o0 = Fn909(m, bu<<2)
	a = m.M
	b = m.StepsLeft
	eJ = o0
gv:
	iP = 2
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eJ + bu<<(uint(iP)%32)
	eK = eJ + cr
	eL = (an - bt) << (uint(iP) % 32)
	if eL != 0 {
		goto gw
	}
gx:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = eL + eK
	iQ = eK - bt<<2
	if cr != 0 {
		goto gy
	}
gz:
	*(*int32)(unsafe.Add(a, _consts[5])) = iQ
	td = *(*int64)(unsafe.Add(a, uint32(t)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = td
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = iM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ao
	if base.B2i32(ao == 0)|base.B2i32(ao == t+20) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto p
gp:
	eI = (an - bt) << 2
	if eI != 0 {
		goto gA
	}
gB:
	*(*int32)(unsafe.Add(a, _consts[8])) = eI + eG
	goto p
gA:
	base.MemoryFill(m, eG, int32(0), eI)
	goto gB
gq:
	iO = iN
	goto gr
gs:
	bu = 1073741823
	goto gt
gu:
	oZ = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+140)) = uint8(oZ)
	eJ = t + 20
	goto gv
gw:
	base.MemoryFill(m, eK, int32(0), eL)
	goto gx
gy:
	base.MemoryCopy(m, iQ, ao, cr)
	goto gz
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946656, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cU
cV:
	pb = m.G0
	u = pb - 144
	m.G0 = u
	eN = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ct = eN - aq
	bv = ct >> 2
	if uint32(bv) < uint32(ap) {
		goto gC
	}
	if uint32(bv) <= uint32(ap) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aq + ap<<2
q:
	m.G0 = u + 144
	pf = *(*int32)(unsafe.Add(a, _consts[5]))
	i0 = pf
	goto cW
gD:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	iV = *(*int32)(unsafe.Add(a, _consts[4]))
	eO = iV - aq
	if uint32(ap) <= uint32(eO>>2) {
		goto gF
	}
	if 1073741824 <= uint32(ap) {
		goto gE
	}
	pc = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+140)) = uint8(pc)
	iW = eO >> 1
	if uint32(ap) < uint32(iW) {
		goto gG
	}
	iX = ap
gH:
	if 2147483644 <= uint32(eO) {
		goto gI
	}
	bw = iX
gJ:
	if uint32(bw) <= 30 {
		goto gK
	}
	if 1073741824 <= uint32(bw) {
		goto gD
	}
	m.StepsLeft = b - 1
	pe = Fn909(m, bw<<2)
	a = m.M
	b = m.StepsLeft
	eQ = pe
gL:
	iY = 2
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = eQ + bw<<(uint(iY)%32)
	eR = eQ + ct
	eS = (ap - bv) << (uint(iY) % 32)
	if eS != 0 {
		goto gM
	}
gN:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eS + eR
	iZ = eR - bv<<2
	if ct != 0 {
		goto gO
	}
gP:
	*(*int32)(unsafe.Add(a, _consts[5])) = iZ
	te = *(*int64)(unsafe.Add(a, uint32(u)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = te
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = iV
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aq
	if base.B2i32(aq == 0)|base.B2i32(aq == u+20) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto q
gF:
	eP = (ap - bv) << 2
	if eP != 0 {
		goto gQ
	}
gR:
	*(*int32)(unsafe.Add(a, _consts[8])) = eP + eN
	goto q
gQ:
	base.MemoryFill(m, eN, int32(0), eP)
	goto gR
gG:
	iX = iW
	goto gH
gI:
	bw = 1073741823
	goto gJ
gK:
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+140)) = uint8(pd)
	eQ = u + 20
	goto gL
gM:
	base.MemoryFill(m, eR, int32(0), eS)
	goto gN
gO:
	base.MemoryCopy(m, iZ, aq, ct)
	goto gP
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946664, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	pp = m.G0
	v = pp - 144
	m.G0 = v
	eT = *(*int32)(unsafe.Add(a, _consts[8]))
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	cv = eT - as
	bx = cv >> 2
	if uint32(bx) < uint32(ar) {
		goto gS
	}
	if uint32(bx) <= uint32(ar) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = as + ar<<2
r:
	m.G0 = v + 144
	pt = *(*int32)(unsafe.Add(a, _consts[5]))
	i9 = pt
	goto c0
gT:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	i4 = *(*int32)(unsafe.Add(a, _consts[4]))
	eU = i4 - as
	if uint32(ar) <= uint32(eU>>2) {
		goto gV
	}
	if 1073741824 <= uint32(ar) {
		goto gU
	}
	pq = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+140)) = uint8(pq)
	i5 = eU >> 1
	if uint32(ar) < uint32(i5) {
		goto gW
	}
	i6 = ar
gX:
	if 2147483644 <= uint32(eU) {
		goto gY
	}
	by = i6
gZ:
	if uint32(by) <= 30 {
		goto g0
	}
	if 1073741824 <= uint32(by) {
		goto gT
	}
	m.StepsLeft = b - 1
	ps = Fn909(m, by<<2)
	a = m.M
	b = m.StepsLeft
	eW = ps
g1:
	i7 = 2
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = eW + by<<(uint(i7)%32)
	eX = eW + cv
	eY = (ar - bx) << (uint(i7) % 32)
	if eY != 0 {
		goto g2
	}
g3:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = eY + eX
	i8 = eX - bx<<2
	if cv != 0 {
		goto g4
	}
g5:
	*(*int32)(unsafe.Add(a, _consts[5])) = i8
	tf = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tf
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i4
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	if base.B2i32(as == 0)|base.B2i32(as == v+20) != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto r
gV:
	eV = (ar - bx) << 2
	if eV != 0 {
		goto g6
	}
g7:
	*(*int32)(unsafe.Add(a, _consts[8])) = eV + eT
	goto r
g6:
	base.MemoryFill(m, eT, int32(0), eV)
	goto g7
gW:
	i6 = i5
	goto gX
gY:
	by = 1073741823
	goto gZ
g0:
	pr = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+140)) = uint8(pr)
	eW = v + 20
	goto g1
g2:
	base.MemoryFill(m, eX, int32(0), eY)
	goto g3
g4:
	base.MemoryCopy(m, i8, as, cv)
	goto g5
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946672, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto c2
c3:
	pD = m.G0
	w = pD - 144
	m.G0 = w
	e0 = *(*int32)(unsafe.Add(a, _consts[8]))
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = e0 - au
	bz = cx >> 2
	if uint32(bz) < uint32(at) {
		goto g8
	}
	if uint32(bz) <= uint32(at) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = au + at<<2
s:
	m.G0 = w + 144
	pH = *(*int32)(unsafe.Add(a, _consts[5]))
	ji = pH
	goto c4
g9:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	jd = *(*int32)(unsafe.Add(a, _consts[4]))
	e1 = jd - au
	if uint32(at) <= uint32(e1>>2) {
		goto hb
	}
	if 1073741824 <= uint32(at) {
		goto ha
	}
	pE = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+140)) = uint8(pE)
	je = e1 >> 1
	if uint32(at) < uint32(je) {
		goto hc
	}
	jf = at
hd:
	if 2147483644 <= uint32(e1) {
		goto he
	}
	bA = jf
hf:
	if uint32(bA) <= 30 {
		goto hg
	}
	if 1073741824 <= uint32(bA) {
		goto g9
	}
	m.StepsLeft = b - 1
	pG = Fn909(m, bA<<2)
	a = m.M
	b = m.StepsLeft
	e3 = pG
hh:
	jg = 2
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e3 + bA<<(uint(jg)%32)
	e4 = e3 + cx
	e5 = (at - bz) << (uint(jg) % 32)
	if e5 != 0 {
		goto hi
	}
hj:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e5 + e4
	jh = e4 - bz<<2
	if cx != 0 {
		goto hk
	}
hl:
	*(*int32)(unsafe.Add(a, _consts[5])) = jh
	tg = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tg
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = jd
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	if base.B2i32(au == 0)|base.B2i32(au == w+20) != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto s
hb:
	e2 = (at - bz) << 2
	if e2 != 0 {
		goto hm
	}
hn:
	*(*int32)(unsafe.Add(a, _consts[8])) = e2 + e0
	goto s
hm:
	base.MemoryFill(m, e0, int32(0), e2)
	goto hn
hc:
	jf = je
	goto hd
he:
	bA = 1073741823
	goto hf
hg:
	pF = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+140)) = uint8(pF)
	e3 = w + 20
	goto hh
hi:
	base.MemoryFill(m, e4, int32(0), e5)
	goto hj
hk:
	base.MemoryCopy(m, jh, au, cx)
	goto hl
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946680, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	pR = m.G0
	x = pR - 144
	m.G0 = x
	e6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = e6 - aw
	bB = cz >> 2
	if uint32(bB) < uint32(av) {
		goto ho
	}
	if uint32(bB) <= uint32(av) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aw + av<<2
t:
	m.G0 = x + 144
	pV = *(*int32)(unsafe.Add(a, _consts[5]))
	jr = pV
	goto c8
hp:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	e7 = jm - aw
	if uint32(av) <= uint32(e7>>2) {
		goto hr
	}
	if 1073741824 <= uint32(av) {
		goto hq
	}
	pS = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+140)) = uint8(pS)
	jn = e7 >> 1
	if uint32(av) < uint32(jn) {
		goto hs
	}
	jo = av
ht:
	if 2147483644 <= uint32(e7) {
		goto hu
	}
	bC = jo
hv:
	if uint32(bC) <= 30 {
		goto hw
	}
	if 1073741824 <= uint32(bC) {
		goto hp
	}
	m.StepsLeft = b - 1
	pU = Fn909(m, bC<<2)
	a = m.M
	b = m.StepsLeft
	e9 = pU
hx:
	jp = 2
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = e9 + bC<<(uint(jp)%32)
	fa = e9 + cz
	fb = (av - bB) << (uint(jp) % 32)
	if fb != 0 {
		goto hy
	}
hz:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fb + fa
	jq = fa - bB<<2
	if cz != 0 {
		goto hA
	}
hB:
	*(*int32)(unsafe.Add(a, _consts[5])) = jq
	th = *(*int64)(unsafe.Add(a, uint32(x)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = th
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = jm
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	if base.B2i32(aw == 0)|base.B2i32(aw == x+20) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto t
hr:
	e8 = (av - bB) << 2
	if e8 != 0 {
		goto hC
	}
hD:
	*(*int32)(unsafe.Add(a, _consts[8])) = e8 + e6
	goto t
hC:
	base.MemoryFill(m, e6, int32(0), e8)
	goto hD
hs:
	jo = jn
	goto ht
hu:
	bC = 1073741823
	goto hv
hw:
	pT = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+140)) = uint8(pT)
	e9 = x + 20
	goto hx
hy:
	base.MemoryFill(m, fa, int32(0), fb)
	goto hz
hA:
	base.MemoryCopy(m, jq, aw, cz)
	goto hB
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946688, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	p5 = m.G0
	y = p5 - 144
	m.G0 = y
	fd = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = fd - ay
	bD = cB >> 2
	if uint32(bD) < uint32(ax) {
		goto hE
	}
	if uint32(bD) <= uint32(ax) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ay + ax<<2
u:
	m.G0 = y + 144
	p9 = *(*int32)(unsafe.Add(a, _consts[5]))
	jA = p9
	goto dc
hF:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hE:
	jv = *(*int32)(unsafe.Add(a, _consts[4]))
	fe = jv - ay
	if uint32(ax) <= uint32(fe>>2) {
		goto hH
	}
	if 1073741824 <= uint32(ax) {
		goto hG
	}
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+140)) = uint8(p6)
	jw = fe >> 1
	if uint32(ax) < uint32(jw) {
		goto hI
	}
	jx = ax
hJ:
	if 2147483644 <= uint32(fe) {
		goto hK
	}
	bE = jx
hL:
	if uint32(bE) <= 30 {
		goto hM
	}
	if 1073741824 <= uint32(bE) {
		goto hF
	}
	m.StepsLeft = b - 1
	p8 = Fn909(m, bE<<2)
	a = m.M
	b = m.StepsLeft
	fg = p8
hN:
	jy = 2
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = fg + bE<<(uint(jy)%32)
	fh = fg + cB
	fi = (ax - bD) << (uint(jy) % 32)
	if fi != 0 {
		goto hO
	}
hP:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fi + fh
	jz = fh - bD<<2
	if cB != 0 {
		goto hQ
	}
hR:
	*(*int32)(unsafe.Add(a, _consts[5])) = jz
	ti = *(*int64)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = ti
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = jv
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ay
	if base.B2i32(ay == 0)|base.B2i32(ay == y+20) != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto u
hH:
	ff = (ax - bD) << 2
	if ff != 0 {
		goto hS
	}
hT:
	*(*int32)(unsafe.Add(a, _consts[8])) = ff + fd
	goto u
hS:
	base.MemoryFill(m, fd, int32(0), ff)
	goto hT
hI:
	jx = jw
	goto hJ
hK:
	bE = 1073741823
	goto hL
hM:
	p7 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+140)) = uint8(p7)
	fg = y + 20
	goto hN
hO:
	base.MemoryFill(m, fh, int32(0), fi)
	goto hP
hQ:
	base.MemoryCopy(m, jz, ay, cB)
	goto hR
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946696, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto de
df:
	qj = m.G0
	z = qj - 144
	m.G0 = z
	fj = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	cD = fj - aA
	bF = cD >> 2
	if uint32(bF) < uint32(az) {
		goto hU
	}
	if uint32(bF) <= uint32(az) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aA + az<<2
v:
	m.G0 = z + 144
	qn = *(*int32)(unsafe.Add(a, _consts[5]))
	jJ = qn
	goto dg
hV:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hU:
	jE = *(*int32)(unsafe.Add(a, _consts[4]))
	fk = jE - aA
	if uint32(az) <= uint32(fk>>2) {
		goto hX
	}
	if 1073741824 <= uint32(az) {
		goto hW
	}
	qk = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+140)) = uint8(qk)
	jF = fk >> 1
	if uint32(az) < uint32(jF) {
		goto hY
	}
	jG = az
hZ:
	if 2147483644 <= uint32(fk) {
		goto h0
	}
	bG = jG
h1:
	if uint32(bG) <= 30 {
		goto h2
	}
	if 1073741824 <= uint32(bG) {
		goto hV
	}
	m.StepsLeft = b - 1
	qm = Fn909(m, bG<<2)
	a = m.M
	b = m.StepsLeft
	fm = qm
h3:
	jH = 2
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fm + bG<<(uint(jH)%32)
	fn = fm + cD
	fo = (az - bF) << (uint(jH) % 32)
	if fo != 0 {
		goto h4
	}
h5:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fo + fn
	jI = fn - bF<<2
	if cD != 0 {
		goto h6
	}
h7:
	*(*int32)(unsafe.Add(a, _consts[5])) = jI
	tj = *(*int64)(unsafe.Add(a, uint32(z)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = jE
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aA
	if base.B2i32(aA == 0)|base.B2i32(aA == z+20) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto v
hX:
	fl = (az - bF) << 2
	if fl != 0 {
		goto h8
	}
h9:
	*(*int32)(unsafe.Add(a, _consts[8])) = fl + fj
	goto v
h8:
	base.MemoryFill(m, fj, int32(0), fl)
	goto h9
hY:
	jG = jF
	goto hZ
h0:
	bG = 1073741823
	goto h1
h2:
	ql = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+140)) = uint8(ql)
	fm = z + 20
	goto h3
h4:
	base.MemoryFill(m, fn, int32(0), fo)
	goto h5
h6:
	base.MemoryCopy(m, jI, aA, cD)
	goto h7
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946704, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto di
dj:
	qx = m.G0
	A = qx - 144
	m.G0 = A
	fq = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	cF = fq - aC
	bH = cF >> 2
	if uint32(bH) < uint32(aB) {
		goto ia
	}
	if uint32(bH) <= uint32(aB) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aC + aB<<2
w:
	m.G0 = A + 144
	qB = *(*int32)(unsafe.Add(a, _consts[5]))
	jS = qB
	goto dk
ib:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ic:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ia:
	jN = *(*int32)(unsafe.Add(a, _consts[4]))
	fr = jN - aC
	if uint32(aB) <= uint32(fr>>2) {
		goto id
	}
	if 1073741824 <= uint32(aB) {
		goto ic
	}
	qy = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+140)) = uint8(qy)
	jO = fr >> 1
	if uint32(aB) < uint32(jO) {
		goto ie
	}
	jP = aB
ig:
	if 2147483644 <= uint32(fr) {
		goto ih
	}
	bI = jP
ii:
	if uint32(bI) <= 30 {
		goto ij
	}
	if 1073741824 <= uint32(bI) {
		goto ib
	}
	m.StepsLeft = b - 1
	qA = Fn909(m, bI<<2)
	a = m.M
	b = m.StepsLeft
	ft = qA
ik:
	jQ = 2
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ft + bI<<(uint(jQ)%32)
	fu = ft + cF
	fv = (aB - bH) << (uint(jQ) % 32)
	if fv != 0 {
		goto il
	}
im:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fv + fu
	jR = fu - bH<<2
	if cF != 0 {
		goto in
	}
io:
	*(*int32)(unsafe.Add(a, _consts[5])) = jR
	tk = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tk
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = jN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aC
	if base.B2i32(aC == 0)|base.B2i32(aC == A+20) != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto w
id:
	fs = (aB - bH) << 2
	if fs != 0 {
		goto ip
	}
iq:
	*(*int32)(unsafe.Add(a, _consts[8])) = fs + fq
	goto w
ip:
	base.MemoryFill(m, fq, int32(0), fs)
	goto iq
ie:
	jP = jO
	goto ig
ih:
	bI = 1073741823
	goto ii
ij:
	qz = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+140)) = uint8(qz)
	ft = A + 20
	goto ik
il:
	base.MemoryFill(m, fu, int32(0), fv)
	goto im
in:
	base.MemoryCopy(m, jR, aC, cF)
	goto io
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946712, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	qL = m.G0
	B = qL - 144
	m.G0 = B
	fw = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	cH = fw - aE
	bJ = cH >> 2
	if uint32(bJ) < uint32(aD) {
		goto ir
	}
	if uint32(bJ) <= uint32(aD) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aE + aD<<2
x:
	m.G0 = B + 144
	qP = *(*int32)(unsafe.Add(a, _consts[5]))
	j1 = qP
	goto do
is:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
it:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	jW = *(*int32)(unsafe.Add(a, _consts[4]))
	fx = jW - aE
	if uint32(aD) <= uint32(fx>>2) {
		goto iu
	}
	if 1073741824 <= uint32(aD) {
		goto it
	}
	qM = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+140)) = uint8(qM)
	jX = fx >> 1
	if uint32(aD) < uint32(jX) {
		goto iv
	}
	jY = aD
iw:
	if 2147483644 <= uint32(fx) {
		goto ix
	}
	bK = jY
iy:
	if uint32(bK) <= 30 {
		goto iz
	}
	if 1073741824 <= uint32(bK) {
		goto is
	}
	m.StepsLeft = b - 1
	qO = Fn909(m, bK<<2)
	a = m.M
	b = m.StepsLeft
	fz = qO
iA:
	jZ = 2
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = fz + bK<<(uint(jZ)%32)
	fA = fz + cH
	fB = (aD - bJ) << (uint(jZ) % 32)
	if fB != 0 {
		goto iB
	}
iC:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fB + fA
	j0 = fA - bJ<<2
	if cH != 0 {
		goto iD
	}
iE:
	*(*int32)(unsafe.Add(a, _consts[5])) = j0
	tl = *(*int64)(unsafe.Add(a, uint32(B)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tl
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = jW
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aE
	if base.B2i32(aE == 0)|base.B2i32(aE == B+20) != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto x
iu:
	fy = (aD - bJ) << 2
	if fy != 0 {
		goto iF
	}
iG:
	*(*int32)(unsafe.Add(a, _consts[8])) = fy + fw
	goto x
iF:
	base.MemoryFill(m, fw, int32(0), fy)
	goto iG
iv:
	jY = jX
	goto iw
ix:
	bK = 1073741823
	goto iy
iz:
	qN = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+140)) = uint8(qN)
	fz = B + 20
	goto iA
iB:
	base.MemoryFill(m, fA, int32(0), fB)
	goto iC
iD:
	base.MemoryCopy(m, j0, aE, cH)
	goto iE
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946624, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto dq
dr:
	qZ = m.G0
	C = qZ - 144
	m.G0 = C
	fD = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	cJ = fD - aG
	bL = cJ >> 2
	if uint32(bL) < uint32(aF) {
		goto iH
	}
	if uint32(bL) <= uint32(aF) {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aG + aF<<2
y:
	m.G0 = C + 144
	q3 = *(*int32)(unsafe.Add(a, _consts[5]))
	ka = q3
	goto ds
iI:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iH:
	j5 = *(*int32)(unsafe.Add(a, _consts[4]))
	fE = j5 - aG
	if uint32(aF) <= uint32(fE>>2) {
		goto iK
	}
	if 1073741824 <= uint32(aF) {
		goto iJ
	}
	q0 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+140)) = uint8(q0)
	j6 = fE >> 1
	if uint32(aF) < uint32(j6) {
		goto iL
	}
	j7 = aF
iM:
	if 2147483644 <= uint32(fE) {
		goto iN
	}
	bM = j7
iO:
	if uint32(bM) <= 30 {
		goto iP
	}
	if 1073741824 <= uint32(bM) {
		goto iI
	}
	m.StepsLeft = b - 1
	q2 = Fn909(m, bM<<2)
	a = m.M
	b = m.StepsLeft
	fG = q2
iQ:
	j8 = 2
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fG + bM<<(uint(j8)%32)
	fH = fG + cJ
	fI = (aF - bL) << (uint(j8) % 32)
	if fI != 0 {
		goto iR
	}
iS:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fI + fH
	j9 = fH - bL<<2
	if cJ != 0 {
		goto iT
	}
iU:
	*(*int32)(unsafe.Add(a, _consts[5])) = j9
	tm = *(*int64)(unsafe.Add(a, uint32(C)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tm
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j5
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aG
	if base.B2i32(aG == 0)|base.B2i32(aG == C+20) != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto y
iK:
	fF = (aF - bL) << 2
	if fF != 0 {
		goto iV
	}
iW:
	*(*int32)(unsafe.Add(a, _consts[8])) = fF + fD
	goto y
iV:
	base.MemoryFill(m, fD, int32(0), fF)
	goto iW
iL:
	j7 = j6
	goto iM
iN:
	bM = 1073741823
	goto iO
iP:
	q1 = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+140)) = uint8(q1)
	fG = C + 20
	goto iQ
iR:
	base.MemoryFill(m, fH, int32(0), fI)
	goto iS
iT:
	base.MemoryCopy(m, j9, aG, cJ)
	goto iU
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946632, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto du
dv:
	rd = m.G0
	D = rd - 144
	m.G0 = D
	fJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = fJ - aI
	bN = cL >> 2
	if uint32(bN) < uint32(aH) {
		goto iX
	}
	if uint32(bN) <= uint32(aH) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aI + aH<<2
z:
	m.G0 = D + 144
	rh = *(*int32)(unsafe.Add(a, _consts[5]))
	kj = rh
	goto dw
iY:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iZ:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	ke = *(*int32)(unsafe.Add(a, _consts[4]))
	fK = ke - aI
	if uint32(aH) <= uint32(fK>>2) {
		goto i0
	}
	if 1073741824 <= uint32(aH) {
		goto iZ
	}
	re = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+140)) = uint8(re)
	kf = fK >> 1
	if uint32(aH) < uint32(kf) {
		goto i1
	}
	kg = aH
i2:
	if 2147483644 <= uint32(fK) {
		goto i3
	}
	bO = kg
i4:
	if uint32(bO) <= 30 {
		goto i5
	}
	if 1073741824 <= uint32(bO) {
		goto iY
	}
	m.StepsLeft = b - 1
	rg = Fn909(m, bO<<2)
	a = m.M
	b = m.StepsLeft
	fM = rg
i6:
	kh = 2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = fM + bO<<(uint(kh)%32)
	fN = fM + cL
	fO = (aH - bN) << (uint(kh) % 32)
	if fO != 0 {
		goto i7
	}
i8:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = fO + fN
	ki = fN - bN<<2
	if cL != 0 {
		goto i9
	}
ja:
	*(*int32)(unsafe.Add(a, _consts[5])) = ki
	tn = *(*int64)(unsafe.Add(a, uint32(D)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tn
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ke
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aI
	if base.B2i32(aI == 0)|base.B2i32(aI == D+20) != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto z
i0:
	fL = (aH - bN) << 2
	if fL != 0 {
		goto jb
	}
jc:
	*(*int32)(unsafe.Add(a, _consts[8])) = fL + fJ
	goto z
jb:
	base.MemoryFill(m, fJ, int32(0), fL)
	goto jc
i1:
	kg = kf
	goto i2
i3:
	bO = 1073741823
	goto i4
i5:
	rf = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+140)) = uint8(rf)
	fM = D + 20
	goto i6
i7:
	base.MemoryFill(m, fN, int32(0), fO)
	goto i8
i9:
	base.MemoryCopy(m, ki, aI, cL)
	goto ja
G:
	rE = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[128])) = rE
	*(*int32)(unsafe.Add(a, _consts[125])) = 25347044
	rF = 25946640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = rF
	rG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[129]))))
	if rG != -1 {
		goto jd
	}
je:
	aJ = *(*int32)(unsafe.Add(a, _consts[130]))
	kp = 1
	rH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[126])), base.Ui32(kp)))
	fT = aJ - kp
	rI = *(*int32)(unsafe.Add(a, _consts[8]))
	kq = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((rI-kq)>>2) <= uint32(fT) {
		goto jf
	}
	kw = kq
jg:
	cO = *(*int32)(unsafe.Add(a, uint32(kw+fT<<2)))
	if cO == 0 {
		goto ai
	}
	rO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cO)+4)), base.Ui32(int32(-1))))
	if rO != 0 {
		goto ai
	}
	rP = *(*int32)(unsafe.Add(a, uint32(cO)))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+8))
	m.StepsLeft = b - 1
	m.T0[rQ].(func(*base.Module, int32))(m, cO)
	a = m.M
	b = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, _consts[131])) = 25344464
	rR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(rR+fT<<2))) = 25948436
	kx = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = kx
	rS = base.AtomicLoad32_8u(m, int32(25946740), kx)
	if rS&1 != 0 {
		goto H
	}
	rT = 25946740
	f0 = 0
	rU = m.G0
	aY = rU - 32
	m.G0 = aY
	rV = base.AtomicLoad32_8u(m, rT, f0)
	if rV == f0 {
		goto jh
	}
	kz = f0
ji:
	m.G0 = aY + 32
	if kz == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	r1 = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = r1
	r2 = 25946740
	kA = 0
	r3 = m.G0
	aT = r3 - 48
	m.G0 = aT
	r4 = 1
	base.AtomicStore32_8(m, r2, kA, r4)
	m.StepsLeft = b - 1
	r5 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if r5 == kA {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aT+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jk:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jl:
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aX+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	rq = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if rq != 0 {
		goto jl
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if fQ&2 != 0 {
		goto jm
	}
	fS = fQ
jn:
	if fS != 1 {
		goto jo
	}
jp:
	m.StepsLeft = b - 1
	ru = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ru != 0 {
		goto jk
	}
	kn = base.B2i32(fS != 1)
	goto dy
jm:
	km = fQ
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = km | 4
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(rr)
	m.StepsLeft = b - 1
	rs = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if fR&2 != 0 {
		km = fR
		goto jq
	}
	fS = fR
	goto jn
jo:
	rt = 2
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(rt)
	goto jp
jr:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, aS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
js:
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aS+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	rA = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	rB = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(rB)
	m.StepsLeft = b - 1
	rC = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if rC != 0 {
		goto js
	}
	if rA&4 != 0 {
		goto jt
	}
ju:
	m.G0 = aS + 48
	goto G
jt:
	m.StepsLeft = b - 1
	rD = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if rD != 0 {
		goto jr
	}
	goto ju
jd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946640, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto je
jf:
	rJ = m.G0
	E = rJ - 144
	m.G0 = E
	fU = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = fU - aK
	bP = cN >> 2
	if uint32(bP) < uint32(aJ) {
		goto jv
	}
	if uint32(bP) <= uint32(aJ) {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aK + aJ<<2
A:
	m.G0 = E + 144
	rN = *(*int32)(unsafe.Add(a, _consts[5]))
	kw = rN
	goto jg
jw:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jv:
	kr = *(*int32)(unsafe.Add(a, _consts[4]))
	fV = kr - aK
	if uint32(aJ) <= uint32(fV>>2) {
		goto jy
	}
	if 1073741824 <= uint32(aJ) {
		goto jx
	}
	rK = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+140)) = uint8(rK)
	ks = fV >> 1
	if uint32(aJ) < uint32(ks) {
		goto jz
	}
	kt = aJ
jA:
	if 2147483644 <= uint32(fV) {
		goto jB
	}
	bQ = kt
jC:
	if uint32(bQ) <= 30 {
		goto jD
	}
	if 1073741824 <= uint32(bQ) {
		goto jw
	}
	m.StepsLeft = b - 1
	rM = Fn909(m, bQ<<2)
	a = m.M
	b = m.StepsLeft
	fX = rM
jE:
	ku = 2
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fX + bQ<<(uint(ku)%32)
	fY = fX + cN
	fZ = (aJ - bP) << (uint(ku) % 32)
	if fZ != 0 {
		goto jF
	}
jG:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fZ + fY
	kv = fY - bP<<2
	if cN != 0 {
		goto jH
	}
jI:
	*(*int32)(unsafe.Add(a, _consts[5])) = kv
	to = *(*int64)(unsafe.Add(a, uint32(E)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = to
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = kr
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aK
	if base.B2i32(aK == 0)|base.B2i32(aK == E+20) != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto A
jy:
	fW = (aJ - bP) << 2
	if fW != 0 {
		goto jJ
	}
jK:
	*(*int32)(unsafe.Add(a, _consts[8])) = fW + fU
	goto A
jJ:
	base.MemoryFill(m, fU, int32(0), fW)
	goto jK
jz:
	kt = ks
	goto jA
jB:
	bQ = 1073741823
	goto jC
jD:
	rL = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+140)) = uint8(rL)
	fX = E + 20
	goto jE
jF:
	base.MemoryFill(m, fY, int32(0), fZ)
	goto jG
jH:
	base.MemoryCopy(m, kv, aK, cN)
	goto jI
H:
	sa = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[133])) = sa
	*(*int32)(unsafe.Add(a, _consts[131])) = 25347204
	sb = 25946648
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sb
	sc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[134]))))
	if sc != -1 {
		goto jL
	}
jM:
	aL = *(*int32)(unsafe.Add(a, _consts[135]))
	kB = 1
	sd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[132])), base.Ui32(kB)))
	f4 = aL - kB
	se = *(*int32)(unsafe.Add(a, _consts[8]))
	kC = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((se-kC)>>2) <= uint32(f4) {
		goto jN
	}
	kI = kC
jO:
	cQ = *(*int32)(unsafe.Add(a, uint32(kI+f4<<2)))
	if cQ == 0 {
		goto aj
	}
	sk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cQ)+4)), base.Ui32(int32(-1))))
	if sk != 0 {
		goto aj
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+8))
	m.StepsLeft = b - 1
	m.T0[sm].(func(*base.Module, int32))(m, cQ)
	a = m.M
	b = m.StepsLeft
aj:
	*(*int32)(unsafe.Add(a, _consts[136])) = 25348500
	sn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(sn+f4<<2))) = 25948448
	so = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = so
	sp = 25946720
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sp
	sq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[138]))))
	if sq != -1 {
		goto jP
	}
jQ:
	aN = *(*int32)(unsafe.Add(a, _consts[139]))
	kJ = 1
	sr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[137])), base.Ui32(kJ)))
	kK = aN - kJ
	ss = *(*int32)(unsafe.Add(a, _consts[8]))
	kL = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((ss-kL)>>2) <= uint32(kK) {
		goto jR
	}
	kR = kL
jS:
	kS = kK << 2
	cS = *(*int32)(unsafe.Add(a, uint32(kR+kS)))
	if cS == 0 {
		goto ak
	}
	sy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cS)+4)), base.Ui32(int32(-1))))
	if sy != 0 {
		goto ak
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cS)))
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+8))
	m.StepsLeft = b - 1
	m.T0[sA].(func(*base.Module, int32))(m, cS)
	a = m.M
	b = m.StepsLeft
ak:
	*(*int32)(unsafe.Add(a, _consts[140])) = 25348620
	sB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(sB+kS))) = 25948460
	sC = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = sC
	sD = 25946728
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sD
	sE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[142]))))
	if sE != -1 {
		goto jT
	}
jU:
	aP = *(*int32)(unsafe.Add(a, _consts[143]))
	kT = 1
	sF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[141])), base.Ui32(kT)))
	gh = aP - kT
	sG = *(*int32)(unsafe.Add(a, _consts[8]))
	kU = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32((sG-kU)>>2) <= uint32(gh) {
		goto jV
	}
	k0 = kU
jW:
	cU = *(*int32)(unsafe.Add(a, uint32(k0+gh<<2)))
	if cU == 0 {
		goto al
	}
	sM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cU)+4)), base.Ui32(int32(-1))))
	if sM != 0 {
		goto al
	}
	sN = *(*int32)(unsafe.Add(a, uint32(cU)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+8))
	m.StepsLeft = b - 1
	m.T0[sO].(func(*base.Module, int32))(m, cU)
	a = m.M
	b = m.StepsLeft
al:
	sP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(sP+gh<<2))) = 25948468
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, _consts[144])) = 25946744
	sQ = 25946904
	k1 = 0
	sR = m.G0
	aU = sR - 48
	m.G0 = aU
	sS = 1
	base.AtomicStore32_8(m, sQ, k1, sS)
	m.StepsLeft = b - 1
	sT = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if sT == k1 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aU+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jY:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jZ:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, aY+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	m.StepsLeft = b - 1
	rW = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if rW != 0 {
		goto jZ
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if f1&2 != 0 {
		goto j0
	}
	f3 = f1
j1:
	if f3 != 1 {
		goto j2
	}
j3:
	m.StepsLeft = b - 1
	r0 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if r0 != 0 {
		goto jY
	}
	kz = base.B2i32(f3 != 1)
	goto ji
j0:
	ky = f1
j4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = ky | 4
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(rX)
	m.StepsLeft = b - 1
	rY = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if f2&2 != 0 {
		ky = f2
		goto j4
	}
	f3 = f2
	goto j1
j2:
	rZ = 2
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(rZ)
	goto j3
j5:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, aT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j6:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aT+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jj:
	r6 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	r7 = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(r7)
	m.StepsLeft = b - 1
	r8 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if r8 != 0 {
		goto j6
	}
	if r6&4 != 0 {
		goto j7
	}
j8:
	m.G0 = aT + 48
	goto H
j7:
	m.StepsLeft = b - 1
	r9 = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if r9 != 0 {
		goto j5
	}
	goto j8
jL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946648, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto jM
jN:
	sf = m.G0
	F = sf - 144
	m.G0 = F
	f5 = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	cP = f5 - aM
	bR = cP >> 2
	if uint32(bR) < uint32(aL) {
		goto j9
	}
	if uint32(bR) <= uint32(aL) {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aM + aL<<2
B:
	m.G0 = F + 144
	sj = *(*int32)(unsafe.Add(a, _consts[5]))
	kI = sj
	goto jO
ka:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j9:
	kD = *(*int32)(unsafe.Add(a, _consts[4]))
	f6 = kD - aM
	if uint32(aL) <= uint32(f6>>2) {
		goto kc
	}
	if 1073741824 <= uint32(aL) {
		goto kb
	}
	sg = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+140)) = uint8(sg)
	kE = f6 >> 1
	if uint32(aL) < uint32(kE) {
		goto kd
	}
	kF = aL
ke:
	if 2147483644 <= uint32(f6) {
		goto kf
	}
	bS = kF
kg:
	if uint32(bS) <= 30 {
		goto kh
	}
	if 1073741824 <= uint32(bS) {
		goto ka
	}
	m.StepsLeft = b - 1
	si = Fn909(m, bS<<2)
	a = m.M
	b = m.StepsLeft
	f8 = si
ki:
	kG = 2
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = f8 + bS<<(uint(kG)%32)
	f9 = f8 + cP
	ga = (aL - bR) << (uint(kG) % 32)
	if ga != 0 {
		goto kj
	}
kk:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ga + f9
	kH = f9 - bR<<2
	if cP != 0 {
		goto kl
	}
km:
	*(*int32)(unsafe.Add(a, _consts[5])) = kH
	tp = *(*int64)(unsafe.Add(a, uint32(F)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tp
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = kD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aM
	if base.B2i32(aM == 0)|base.B2i32(aM == F+20) != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto B
kc:
	f7 = (aL - bR) << 2
	if f7 != 0 {
		goto kn
	}
ko:
	*(*int32)(unsafe.Add(a, _consts[8])) = f7 + f5
	goto B
kn:
	base.MemoryFill(m, f5, int32(0), f7)
	goto ko
kd:
	kF = kE
	goto ke
kf:
	bS = 1073741823
	goto kg
kh:
	sh = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+140)) = uint8(sh)
	f8 = F + 20
	goto ki
kj:
	base.MemoryFill(m, f9, int32(0), ga)
	goto kk
kl:
	base.MemoryCopy(m, kH, aM, cP)
	goto km
jP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946720, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto jQ
jR:
	st = m.G0
	G = st - 144
	m.G0 = G
	gb = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = gb - aO
	bT = cR >> 2
	if uint32(bT) < uint32(aN) {
		goto kp
	}
	if uint32(bT) <= uint32(aN) {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aO + aN<<2
C:
	m.G0 = G + 144
	sx = *(*int32)(unsafe.Add(a, _consts[5]))
	kR = sx
	goto jS
kq:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kr:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kp:
	kM = *(*int32)(unsafe.Add(a, _consts[4]))
	gc = kM - aO
	if uint32(aN) <= uint32(gc>>2) {
		goto ks
	}
	if 1073741824 <= uint32(aN) {
		goto kr
	}
	su = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+140)) = uint8(su)
	kN = gc >> 1
	if uint32(aN) < uint32(kN) {
		goto kt
	}
	kO = aN
ku:
	if 2147483644 <= uint32(gc) {
		goto kv
	}
	bU = kO
kw:
	if uint32(bU) <= 30 {
		goto kx
	}
	if 1073741824 <= uint32(bU) {
		goto kq
	}
	m.StepsLeft = b - 1
	sw = Fn909(m, bU<<2)
	a = m.M
	b = m.StepsLeft
	ge = sw
ky:
	kP = 2
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ge + bU<<(uint(kP)%32)
	gf = ge + cR
	gg = (aN - bT) << (uint(kP) % 32)
	if gg != 0 {
		goto kz
	}
kA:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = gg + gf
	kQ = gf - bT<<2
	if cR != 0 {
		goto kB
	}
kC:
	*(*int32)(unsafe.Add(a, _consts[5])) = kQ
	tq = *(*int64)(unsafe.Add(a, uint32(G)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = kM
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aO
	if base.B2i32(aO == 0)|base.B2i32(aO == G+20) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto C
ks:
	gd = (aN - bT) << 2
	if gd != 0 {
		goto kD
	}
kE:
	*(*int32)(unsafe.Add(a, _consts[8])) = gd + gb
	goto C
kD:
	base.MemoryFill(m, gb, int32(0), gd)
	goto kE
kt:
	kO = kN
	goto ku
kv:
	bU = 1073741823
	goto kw
kx:
	sv = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+140)) = uint8(sv)
	ge = G + 20
	goto ky
kz:
	base.MemoryFill(m, gf, int32(0), gg)
	goto kA
kB:
	base.MemoryCopy(m, kQ, aO, cR)
	goto kC
jT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946728, c+8, 186)
	a = m.M
	b = m.StepsLeft
	goto jU
jV:
	sH = m.G0
	H = sH - 144
	m.G0 = H
	gi = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = gi - aQ
	bV = cT >> 2
	if uint32(bV) < uint32(aP) {
		goto kF
	}
	if uint32(bV) <= uint32(aP) {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aQ + aP<<2
D:
	m.G0 = H + 144
	sL = *(*int32)(unsafe.Add(a, _consts[5]))
	k0 = sL
	goto jW
kG:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kH:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kF:
	kV = *(*int32)(unsafe.Add(a, _consts[4]))
	gj = kV - aQ
	if uint32(aP) <= uint32(gj>>2) {
		goto kI
	}
	if 1073741824 <= uint32(aP) {
		goto kH
	}
	sI = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+140)) = uint8(sI)
	kW = gj >> 1
	if uint32(aP) < uint32(kW) {
		goto kJ
	}
	kX = aP
kK:
	if 2147483644 <= uint32(gj) {
		goto kL
	}
	bW = kX
kM:
	if uint32(bW) <= 30 {
		goto kN
	}
	if 1073741824 <= uint32(bW) {
		goto kG
	}
	m.StepsLeft = b - 1
	sK = Fn909(m, bW<<2)
	a = m.M
	b = m.StepsLeft
	gl = sK
kO:
	kY = 2
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = gl + bW<<(uint(kY)%32)
	gm = gl + cT
	gn = (aP - bV) << (uint(kY) % 32)
	if gn != 0 {
		goto kP
	}
kQ:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = gn + gm
	kZ = gm - bV<<2
	if cT != 0 {
		goto kR
	}
kS:
	*(*int32)(unsafe.Add(a, _consts[5])) = kZ
	tr = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, _consts[8])) = tr
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = kV
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aQ
	if base.B2i32(aQ == 0)|base.B2i32(aQ == H+20) != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto D
kI:
	gk = (aP - bV) << 2
	if gk != 0 {
		goto kT
	}
kU:
	*(*int32)(unsafe.Add(a, _consts[8])) = gk + gi
	goto D
kT:
	base.MemoryFill(m, gi, int32(0), gk)
	goto kU
kJ:
	kX = kW
	goto kK
kL:
	bW = 1073741823
	goto kM
kN:
	sJ = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+140)) = uint8(sJ)
	gl = H + 20
	goto kO
kP:
	base.MemoryFill(m, gm, int32(0), gn)
	goto kQ
kR:
	base.MemoryCopy(m, kZ, aQ, cT)
	goto kS
kV:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
kW:
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, aU+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jX:
	sU = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	sV = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(sV)
	m.StepsLeft = b - 1
	sW = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if sW != 0 {
		goto kW
	}
	if sU&4 != 0 {
		goto kX
	}
am:
	m.G0 = aU + 48
	goto E
kX:
	m.StepsLeft = b - 1
	sX = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if sX != 0 {
		goto kV
	}
	goto am
	goto am
}
func Fn2499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var lf uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, lg, i, lh, r, fa, be, fb, li, lj, fc, lk, ll, fd, lm, fe int32
	var ln, lo, cz, aD, lp, ff, aE, t, lq, cA, fg, cB, lr, ls, lt, cC int32
	var lu, lv, bf, lw, lx, fh, ly, lz, aF, lA, bg, cD, lB, cE, fi, lC int32
	var lD, lE, bh, lF, fj, lG, w, P, g, fk, fl, lH, lI, aG, fm, lJ int32
	var C, x, fn, lK, fo, D, fp, fq, fr, ak, aH, bi, lL, lM, lN, fs int32
	var bj, lO, bk, cF, aI, V, bl, lP, lQ, cG, cH, lR, lS, bm, lT, bn int32
	var lU, bo, cI, al, bp, lV, cJ, cK, ft, fu, cL, fv, fw, bq, lW, lX int32
	var lY, lZ, l6, l7, l8, l9, fx, ma, fy, E, fz, fA, fB, am, aJ, br int32
	var mb, mc, md, fC, bs, me, bt, cM, aK, W, bu, mf, mg, cN, cO, mh int32
	var mi, bv, mj, bw, mk, bx, cP, an, by, ml, cQ, cR, fD, fE, cS, fF int32
	var fG, bz, cT, A, bA, mm, fH, mn, mo, mp, mq, mr, ms, fI, mt, fJ int32
	var fK, fL, mu, mv, fM, mw, fN, fO, mx, fP, my, fQ, mz, mA, fR, f int32
	var ao, mB, mC, bB, mD, mE, y, aL, mF, mG, fS, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, fT, mP, fU, fV, fW, mQ, mR, fX, mS, fY, fZ, cU, cV int32
	var mT, F, mU, f0, cW, f1, f2, f3, cX, mV, mW, f4, mX, mY, f5, mZ int32
	var m0, m1, m2, f6, cY, m3, m4, m5, f7, m6, m7, m8, e, m9, na, nb int32
	var f8, cZ, bC, aM, nc, nd, ne, nf, ng, ap, nh, ni, X, nj, nk, nl int32
	var Y, f9, bD, bE, nm, nn, aN, ga, gb, gc, aO, gd, ge, gf, gg, gh int32
	var no, c0, gi, np, gj, nq, nr, ns, c1, nt, Q, gk, nu, gl, c2, gm int32
	var nv, gn, c3, gp, R, bF, nw, aP, bG, nx, j, c4, gq, ny, nz, gr int32
	var bH, nA, nB, nC, nD, gs, gt, gu, nE, nF, nG, gv, nH, aQ, nI, gw int32
	var gx, gy, gz, nJ, gA, nK, gB, gC, aR, bI, nL, k, c5, gD, nM, nN int32
	var gE, bJ, nO, nP, nQ, nR, gF, gG, gH, nS, nT, nU, gI, nV, aS, nW int32
	var gJ, gK, gL, gM, nX, gN, nY, gO, gP, bK, c6, aq, ar, gQ, nZ, gR int32
	var bL, gS, n0, c7, gT, n1, gU, gV, gW, n2, c8, gX, n3, gY, gZ, n4 int32
	var n5, n6, n7, n8, n9, c9, oa, ob, g0, oc, od, bM, oe, of, og, oh int32
	var g1, aT, g2, oi, oj, g3, g4, bN, g5, aU, bO, ok, da, ol, om, on int32
	var oo, op, oq, or, os, ot, ou, n, g6, aV, ov, ow, g7, db, g8, dc int32
	var g9, ha, ox, oy, oz, oA, oB, oC, hb, oD, oE, G, hc, oF, oG, oH int32
	var oI, oJ, dd, hd, oK, oL, oM, de, oN, oO, oP, oQ, oR, he, hf, hg int32
	var df, dg, hh, oS, bP, oT, d, oU, hi, oV, oW, oX, hj, hk, hl, oY int32
	var oZ, o0, o1, Z, dh, bQ, bR, aW, o2, o3, aX, hm, hn, ho, aY, hp int32
	var hq, hr, hs, ht, o4, di, hu, o5, hv, o6, o7, o8, dj, o9, S, hw int32
	var pa, hx, dk, hy, pb, hz, dl, hA, aa, pc, pd, pe, aZ, hB, dm, dn int32
	var pf, pg, hC, ph, hD, bS, pi, pj, pk, pl, hE, hF, hG, pm, pn, po int32
	var hH, pp, bT, pq, hI, hJ, hK, hL, pr, hM, ps, hN, ab, pt, hO, pu int32
	var pv, bU, pw, px, do, hP, py, pz, pA, pB, pC, pD, pE, hQ, u, hR int32
	var pF, hS, dp, dq, hT, dr, hU, hV, pG, pH, hW, hX, hY, hZ, h0, bV int32
	var h1, h2, bW, ds, h3, dt, du, h4, h5, dv, h6, h7, h8, dw, h9, dx int32
	var dy, dz, pI, ia, ib, dA, pJ, ic, id, pK, ie, pL, pM, T, dB, pN int32
	var dC, pO, pP, pQ, pR, ig, ih, ii, bX, pS, pT, pU, pV, pW, dD, ij int32
	var dE, pX, pY, pZ, dF, p0, p1, bY, p2, p3, ik, p4, p5, p6, U, il int32
	var p7, im, ac, in, p8, io, ip, iq, ir, is, it, iu, iv, dG, iw, as int32
	var ix, dH, a0, bZ, dI, iy, dJ, iz, iA, a1, dK, b0, a2, p9, b1, b2 int32
	var qa, qb, dL, qc, qd, iB, b3, dM, dN, dO, a3, dP, a4, qe, b4, b5 int32
	var qf, qg, iC, qh, dQ, dR, b6, dS, qi, qj, iD, qk, iE, dT, iF, ql int32
	var iG, iH, qm, qn, qo, qp, ad, z, b7, iI, a5, H, qq, dU, iJ, dV int32
	var qr, qs, qt, dW, qu, qv, b8, qw, qx, iK, qy, qz, at, dX, qA, qB int32
	var iL, qC, iM, dY, dZ, qD, d0, iN, qE, qF, d1, qG, iO, qH, qI, qJ int32
	var qK, iP, qL, qM, a6, qN, d2, iQ, d3, qO, qP, qQ, d4, qR, qS, b9 int32
	var qT, qU, iR, qV, qW, au, iS, d5, qX, iT, d6, iU, qY, qZ, iV, av int32
	var iW, q0, q1, q2, iX, q3, iY, ca, q4, q5, q6, I, iZ, i0, d7, q7 int32
	var d8, i1, d9, q8, q9, ra, ea, rb, rc, cb, rd, re, i2, rf, rg, aw int32
	var i3, eb, rh, i4, ec, i5, ri, rj, i6, rk, c, rl, i7, i8, cc, rm int32
	var rn, ro, i9, ja, ed, jb, rp, jc, a7, jd, je, cd, jf, rq, jg, jh int32
	var ee, ji, ce, jj, rr, jk, J, ef, rs, eg, rt, eh, ei, ru, rv, ej int32
	var ae, cf, jl, jm, rw, rx, K, ry, rz, jn, rA, jo, rB, rC, rD, L int32
	var rE, ek, el, rF, rG, jp, rH, jq, jr, em, js, rI, a8, jt, en, ju int32
	var cg, jv, jw, jx, jy, ch, jz, jA, jB, jC, rJ, jD, rK, eo, rL, rM int32
	var rN, h, jE, jF, rO, af, ax, jG, rP, rQ, rR, rS, ep, eq, rT, rU int32
	var ci, jH, jI, ay, rV, rW, rX, rY, er, jJ, jK, jL, es, jM, jN, jO int32
	var rZ, r0, r1, N, r2, jP, jQ, r3, r4, a9, et, jR, r5, jS, O, ba int32
	var jT, jU, r6, r7, jV, r8, r9, sa, jW, eu, jX, sb, jY, az, sc, sd int32
	var se, ev, sf, sg, ew, sh, si, jZ, sj, j0, ag, sk, j1, j2, sl, sm int32
	var sn, ex, so, j3, sp, bb, v, ah, aA, j4, ey, sq, ez, j5, bc, j6 int32
	var cj, eA, ck, eB, eC, j7, j8, sr, j9, ka, kb, kc, eD, kd, eE, eF int32
	var ke, kf, kg, eG, kh, eH, eI, cl, cm, cn, eJ, ki, kj, kk, ss, kl int32
	var eK, km, kn, ko, eL, eM, eN, eO, eP, co, cp, kp, kq, kr, eQ, eR int32
	var eS, eT, eU, cq, cr, ks, kt, ku, eV, eW, eX, kv, st, su, sv, kw int32
	var kx, sw, sx, sy, cs, sz, sA, aB, aC, sB, sC, sD, sE, sF, s, ct int32
	var eY, o, sG, sH, ky, kz, sI, sJ, sK, sL, sM, sN, kA, sO, sP, kB int32
	var kC, eZ, sQ, sR, sS, sT, sU, sV, sW, kD, sX, sY, sZ, s0, s1, s2 int32
	var kE, s3, s4, s5, s6, e0, s7, kF, s8, s9, kG, ta, tb, tc, td, te int32
	var tf, tg, l, B, th, ti, tj, tk, cu, kH, e1, tl, tm, tn, e2, to int32
	var tp, cv, tq, tr, kI, ts, kJ, e3, e4, tt, tu, kK, tv, kL, e5, kM int32
	var tw, tx, ty, tz, tA, tB, ai, tC, tD, tE, kN, bd, tF, kO, kP, tG int32
	var kQ, kR, tH, tI, tJ, tK, e6, tL, tM, tN, tO, e7, tP, tQ, cw, tR int32
	var tS, e8, e9, tT, kS, tU, tV, tW, kT, tX, tY, p, q, kU int32
	var kV, kW, kX, kY, kZ, k0, tZ, k1, k2, k3, k4, k5, k6, k7, cx, k8 int64
	var k9, t0, t1, t2, t3, t4, t5, la, lb, lc, t6, cy, t7, ld, le, t8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lN, lR, lS, lV, md, mh, mi, ml, m3, np, nq, nr, ns, oE, oN, o5
	_, _, _, _ = o6, o7, o8, s9
	aj = 0
	lg = m.G0
	i = lg - 32
	m.G0 = i
	lh = m.G0
	r = lh - 48
	m.G0 = r
	kV = *(*int64)(unsafe.Add(a, uint32(l5)))
	if kV&-4294967296 != -498216206336 {
		cz = 1
		goto V
	}
	fa = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = fa
	be = base.I32_wrap_i64(kV)
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = be
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r + 36
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = fb
	li = *(*int32)(unsafe.Add(a, uint32(be)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	fc = *(*int32)(unsafe.Add(a, uint32(lj)))
	if fc != 25396072 {
		goto aO
	}
	ll = *(*int32)(unsafe.Add(a, uint32(be+24)))
	kW = *(*int64)(unsafe.Add(a, uint32(ll+72)))
	if kW&-4294967296 != -523986010112 {
		goto aP
	}
	fd = 0
aQ:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kX = *(*int64)(unsafe.Add(a, uint32(lm+72)))
	if kX&-4294967296 != -523986010112 {
		goto aR
	}
	fe = 0
aS:
	if fd == fe {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 8429776
	m.StepsLeft = b - 1
	Fn11038(m, l1, 502, r, 1)
	a = m.M
	b = m.StepsLeft
aU:
	ln = *(*int32)(unsafe.Add(a, uint32(r)+36))
	lo = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lo
	cz = 0
V:
	m.G0 = r + 48
	if cz == 0 {
		p = i
		q = aj
		goto a
	}
	aD = 1
	lp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(l2 == 0)|base.B2i32(lp != 3) != 0 {
		p = i
		q = aD
		goto a
	}
	ff = 3
	aE = l2 & ff
	if aE == ff {
		p = i
		q = aD
		goto a
	}
	t = l2 & -4
	switch aE {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
	lz = *(*int32)(unsafe.Add(a, uint32(t)+24))
	aF = lz
k:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+42)))
	if lA&8 == 0 {
		l = i
		B = aD
		goto y
	}
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+4)))
	k1 = tZ << 32
	if k1 != -523986010112 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l1 + 52
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = lB
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i + 16
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if uint32(aE) < 2 {
		goto aY
	}
	fi = 28
aZ:
	lC = *(*int32)(unsafe.Add(a, uint32(t+fi)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	bh = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(bh)+792))
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(bh)+792)) = lF + fj
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bh
	lG = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = lG
	w = i + 24
	P = m.G0
	g = P + -64
	m.G0 = g
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = fk
	fl = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = fl
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = P + -12
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = lH
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fk
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P + -24
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = lI
	kU = -4
	aG = P + kU
	fm = P + -16
	lJ = m.G0
	C = lJ - 16
	m.G0 = C
	x = l2 & kU
	switch l2&3 - fj {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
	}
	pU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	U = pV
l:
	il = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if il == 0 {
		goto a3
	}
	im = *(*int32)(unsafe.Add(a, uint32(il)+8))
	ac = im
	in = im + 33
a4:
	p8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	io = p8 + ac
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ac+32))))
	iq = 2
	ir = int32(uint32(ip)>>(uint(iq)%32)) & 3
	if ir != 0 {
		goto a5
	}
	is = ac
a6:
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = ip & 3
	if iu != 0 {
		goto a7
	}
	iv = ac
a8:
	dG = *(*int32)(unsafe.Add(a, uint32(iv)))
	if it == dG {
		goto a9
	}
	iw = 4
	as = (it - dG) >> (uint(iw) % 32)
	ix = ac + dG
	if ix != 0 {
		goto ba
	}
	dH = iw
bb:
	if dH != 0 {
		goto bc
	}
	a0 = 4
bd:
	bZ = l3 - in
	dI = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if dI != 0 {
		goto be
	}
	a3 = 0
	dP = as
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(uint32(dP-a3)>>1) + a3
	if uint32(as) <= uint32(a4) {
		goto e
	}
	qe = *(*int32)(unsafe.Add(a, uint32(a0+a4<<4)+4))
	if uint32(bZ) < uint32(qe) {
		goto bg
	}
	b4 = a4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b4) < uint32(a3) {
		goto W
	}
	if uint32(as) <= uint32(b4) {
		goto e
	}
	b5 = a0 + b4<<4
	qf = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if uint32(qf+qg) <= uint32(bZ) {
		goto bi
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b5)))
	if qh != -1 {
		goto e
	}
W:
	dQ = a4 + 1
	dR = dP
bj:
	if uint32(dQ) < uint32(dR) {
		a3 = dQ
		dP = dR
		goto bf
	}
	b6 = 0
X:
	if b6 != 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if dS == 0 {
		goto Y
	}
	qi = *(*int32)(unsafe.Add(a, uint32(U)+52))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(qj)+20))
	qk = *(*int32)(unsafe.Add(a, uint32(dS)))
	if uint32(qk) <= uint32(iD) {
		goto Y
	}
	iE = dS + 8
	if iE != 0 {
		goto bl
	}
	dT = 4
bm:
	if dT != 0 {
		goto bn
	}
	iF = 4
bo:
	ql = *(*int32)(unsafe.Add(a, uint32(iD<<2+iF)))
	iG = ql & -8
bp:
	*(*int32)(unsafe.Add(a, uint32(fm))) = iG
bq:
	iH = 1
br:
	m.G0 = C + 16
	if iH != 0 {
		goto bs
	}
	kE = aj
bt:
	s3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	s4 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	s6 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s6
	m.G0 = g - -64
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cE
	if cE != 0 {
		goto bu
	}
	kF = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = kF
	if e0 != 0 {
		goto bw
	}
bx:
	if kE == 0 {
		goto Z
	}
	cy = *(*int64)(unsafe.Add(a, uint32(i)+24))
	s9 = base.B2i32(cy&-4294967296 == -506806140928)
	if cy&-4294967296 == -506806140928 {
		goto by
	}
	kG = 0
bz:
	if kG != 0 {
		goto bA
	}
	if cy&-4294967296 == -506806140928 {
		goto bB
	}
	ta = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	m.StepsLeft = b - 1
	tc = Fn1079(m, tb, l1, w)
	a = m.M
	b = m.StepsLeft
	if tc != 0 {
		goto bC
	}
Z:
	td = *(*int32)(unsafe.Add(a, uint32(i)+16))
	te = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(td))) = te
	p = i
	q = 0
a:
	m.G0 = p + 32
	m.StepsLeft = b
	return q
aT:
	kY = -498216206336
	kZ = *(*int64)(unsafe.Add(a, uint32(be+16)))
	if kZ&-4294967296 == -523986010112 {
		goto bD
	}
	k0 = kZ&4294967295 | kY
bE:
	*(*int64)(unsafe.Add(a, uint32(l5))) = k0
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	cz = 1
	goto V
aO:
	lk = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = lk
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 8429776
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8461572
	m.StepsLeft = b - 1
	Fn11038(m, l1, 69, r+16, 1)
	a = m.M
	b = m.StepsLeft
	goto aU
aP:
	fd = base.I32_wrap_i64(kW)
	goto aQ
aR:
	fe = base.I32_wrap_i64(kX)
	goto aS
bD:
	k0 = kY
	goto bE
bA:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(t)+60))
	fg = cA & 3
	if 2 <= uint32(fg) {
		goto bF
	}
	cC = cA & -4
	lu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cC)))))
	if lu&1 != 0 {
		goto bG
	}
	bf = cC
bH:
	lw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	if lw&1 != 0 {
		goto bI
	}
	fh = bf
bJ:
	ly = *(*int32)(unsafe.Add(a, uint32(fh+32)))
	aF = ly
	goto k
aV:
	lq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = lq
	goto k
bK:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	if fg == 3 {
		goto bK
	}
	cB = cA & -4
	lr = 0
	ls = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	if ls&1 == lr {
		aF = cB
		goto k
	}
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	aF = lt & -8
	goto k
bG:
	lv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cC)))))
	bf = lv & -8
	goto bH
bI:
	lx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	fh = lx & -8
	goto bJ
y:
	switch aE - 1 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	th = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(th)+40)))
	if ti&4 == 0 {
		p = l
		q = B
		goto a
	}
	tj = *(*int32)(unsafe.Add(a, uint32(t)+44))
	tk = *(*int32)(unsafe.Add(a, uint32(tj-16)))
	ai = tk
aa:
	ld = *(*int64)(unsafe.Add(a, uint32(ai+16)))
	if base.B2i32(ld&32 == 0) == 0 {
		goto bN
	}
	if ld&64 == 0 {
		p = l
		q = B
		goto a
	}
	tE = m.G0
	kN = 16
	bd = tE - kN
	m.G0 = bd
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(ai+kN))))
	if tF&8 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if k1 == -498216206336 {
		l = i
		B = aD
		goto y
	}
	bg = 0
	m.StepsLeft = b - 1
	cD = Fn6416(m, l1, bg, l5, 25355324)
	a = m.M
	b = m.StepsLeft
	if cD == bg {
		p = i
		q = bg
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	m.StepsLeft = b - 1
	Fn11038(m, l1, 81, i, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	p = i
	q = bg
	goto a
aY:
	fi = 12
	goto aZ
Y:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	p5 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(aG))) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	U = p6
	goto l
a0:
	pW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = pW
	dD = *(*int32)(unsafe.Add(a, uint32(x)+60))
	ij = dD & 3
	if 2 <= uint32(ij) {
		goto bP
	}
	dF = dD & -4
	p0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dF)))))
	if p0&1 != 0 {
		goto bQ
	}
	bY = dF
bR:
	p2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)))))
	if p2&1 != 0 {
		goto bS
	}
	ik = bY
bT:
	p4 = *(*int32)(unsafe.Add(a, uint32(ik+32)))
	U = p4
	goto l
a2:
	fn = 0
	lK = m.G0
	fo = 32
	D = lK - fo
	m.G0 = D
	fp = *(*int32)(unsafe.Add(a, uint32(x)+36))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fn
	fq = x + fo
	m.StepsLeft = b - 1
	fr = Fn7352(m, fp, D+8)
	a = m.M
	b = m.StepsLeft
	if fr == fn {
		bq = fq
		goto z
	}
	ak = fp
	aH = fr
	bi = fq
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+24)))
	if uint32((lM-1)&255) < 2 {
		bq = bi
		goto z
	}
	lN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aH)+280)), base.Ui32(int32(1))))
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+276))))
	bj = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if bj != 0 {
		goto bV
	}
bW:
	lR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aH)+280)), base.Ui32(int32(1))))
m:
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	fv = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	m.StepsLeft = b - 1
	fw = Fn7352(m, fv, D+8)
	a = m.M
	b = m.StepsLeft
	if fw != 0 {
		ak = fv
		aH = fw
		bi = cL
		goto bU
	}
	bq = cL
z:
	lW = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	lX = Fn7170(m, lW)
	a = m.M
	b = m.StepsLeft
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l6 = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	m.G0 = D + 32
	l8 = *(*int32)(unsafe.Add(a, uint32(l7+56)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+836))
	*(*int32)(unsafe.Add(a, uint32(aG))) = l9
	fx = 0
	ma = m.G0
	fy = 32
	E = ma - fy
	m.G0 = E
	fz = *(*int32)(unsafe.Add(a, uint32(x)+36))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fx
	fA = x + fy
	m.StepsLeft = b - 1
	fB = Fn7352(m, fz, E+8)
	a = m.M
	b = m.StepsLeft
	if fB == fx {
		bz = fA
		goto A
	}
	am = fz
	aJ = fB
	br = fA
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+24)))
	if uint32((mc-1)&255) < 2 {
		bz = br
		goto A
	}
	md = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aJ)+280)), base.Ui32(int32(1))))
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+276))))
	bs = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if bs != 0 {
		goto bY
	}
bZ:
	mh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aJ)+280)), base.Ui32(int32(1))))
n:
	cS = *(*int32)(unsafe.Add(a, uint32(br)))
	fF = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	m.StepsLeft = b - 1
	fG = Fn7352(m, fF, E+8)
	a = m.M
	b = m.StepsLeft
	if fG != 0 {
		am = fF
		aJ = fG
		br = cS
		goto bX
	}
	bz = cS
A:
	cT = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.G0 = E + 32
	A = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	if A == 0 {
		goto g
	}
	bA = A & -1048576
	mm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if mm != 0 {
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+32))
	mn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fH)+8))))
	if mn != 0 {
		goto b0
	}
	fI = bA - -64
	mt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fI+int32(uint32(A)>>6)&16380-256)))))
	fJ = int32(uint32(A) >> 3)
	if int32(uint32(mt)>>(uint(fJ)%32))&1 != 0 {
		goto g
	}
	fK = 1
	fL = fJ&131071 + fK
	mu = 0
	mv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fI+int32(uint32(fL)>>3)&32764-256)))))
	if int32(uint32(mv)>>(uint(fL)%32))&fK == mu {
		goto g
	}
	fM = 7
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(mw<<2)+uint32(_consts[146])))
	if uint32(fM) <= uint32(fN) {
		goto b1
	}
	fO = fN
b2:
	m.StepsLeft = b - 1
	Fn3593(m, A|fO)
	a = m.M
	b = m.StepsLeft
g:
	mx = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	fP = mx
b3:
	my = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 4
	fQ = 12
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l1 + fQ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fP
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	mA = m.G0
	fR = 32
	f = mA - fR
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = mz
	ao = C + fQ
	mB = *(*int32)(unsafe.Add(a, uint32(ao)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB+fR)))
	m.StepsLeft = b - 1
	Fn7205(m, f+20, mC, f+16)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bB == 0 {
		goto ab
	}
	mD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if uint32(mE) < 2 {
		goto ab
	}
	y = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if y == 0 {
		goto o
	}
	aL = y & -1048576
	mF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if mF == 0 {
		goto b4
	}
	mG = *(*int32)(unsafe.Add(a, uint32(y-8)))
	fS = mG & -4
b5:
	mH = *(*int32)(unsafe.Add(a, uint32(fS)))
	mI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mH)+8))))
	if mI != 0 {
		goto b6
	}
	fT = aL - -64
	mP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fT+int32(uint32(y)>>6)&16380-256)))))
	fU = int32(uint32(y) >> 3)
	if int32(uint32(mP)>>(uint(fU)%32))&1 != 0 {
		goto o
	}
	fV = 1
	fW = fU&131071 + fV
	mQ = 0
	mR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fT+int32(uint32(fW)>>3)&32764-256)))))
	if int32(uint32(mR)>>(uint(fW)%32))&fV == mQ {
		goto o
	}
	fX = 7
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	fY = *(*int32)(unsafe.Add(a, uint32(mS<<2)+uint32(_consts[146])))
	if uint32(fX) <= uint32(fY) {
		goto b7
	}
	fZ = fY
b8:
	cU = y | fZ
	cV = 0
	mT = m.G0
	F = mT - 16
	m.G0 = F
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(cV)
	mU = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(mU+172)))
	if f0 != 0 {
		goto b9
	}
	f3 = cV
ca:
	cX = cU & -1048576
	mV = *(*int32)(unsafe.Add(a, uint32(cX)))
	if mV == 0 {
		goto cb
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cU&-8-8)))
	f4 = mW & -4
cc:
	mX = *(*int32)(unsafe.Add(a, uint32(f4)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+12))
	if mY != 1 {
		goto cd
	}
	f6 = f3
ce:
	if f6 == 0 {
		goto ac
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if cY == 0 {
		goto ac
	}
	m3 = 8
	m4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY)+8))))
	m5 = m4 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cY)+8)), uint32(m5))
ac:
	m.G0 = F + 16
o:
	m6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bX = m6
ad:
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(fm))) = bX
	pS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pT
	if bX != 0 {
		goto bq
	}
	iH = 0
	goto br
cf:
	m.StepsLeft = b - 1
	Fn10874(m, al, bm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	Fn10874(m, aI, bj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	lS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aH)+280)), base.Ui32(int32(1))))
	bm = *(*int32)(unsafe.Add(a, uint32(V)+132))
	if bm == 0 {
		goto m
	}
	lT = *(*int32)(unsafe.Add(a, uint32(V)+16))
	bn = ak - lT
	lU = *(*int32)(unsafe.Add(a, uint32(V)+128))
	bo = 0
	cI = bm
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(uint32(cI-bo)>>1) + bo
	if uint32(bm) <= uint32(al) {
		goto cf
	}
	bp = *(*int32)(unsafe.Add(a, uint32(lU+al<<2)))
	if bp != bn {
		goto cj
	}
	ft = 12
	m.StepsLeft = b - 1
	Fn7090(m, D+ft, V+104, al, V+84)
	a = m.M
	b = m.StepsLeft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	if uint32(ft) < uint32(fu) {
		goto m
	}
	if int32(1)<<(uint(fu)%32)&4246 != 0 {
		bq = bi
		goto z
	}
	goto m
bV:
	lO = *(*int32)(unsafe.Add(a, uint32(fs)))
	bk = 0
	cF = bj
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(uint32(cF-bk)>>1) + bk
	if uint32(bj) <= uint32(aI) {
		goto cg
	}
	V = *(*int32)(unsafe.Add(a, uint32(lO+aI<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(V)+16))
	lP = base.B2i32(uint32(ak) < uint32(bl))
	if lP == 0 {
		goto cl
	}
cm:
	if uint32(ak) < uint32(bl) {
		goto cn
	}
	cG = cF
co:
	if uint32(ak) < uint32(bl) {
		goto cp
	}
	cH = aI + 1
cq:
	if cG != cH {
		bk = cH
		cF = cG
		goto ck
	}
	goto bW
cl:
	lQ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(ak) < uint32(bl+lQ) {
		goto ch
	}
	goto cm
cn:
	cG = aI
	goto co
cp:
	cH = bk
	goto cq
cj:
	lV = base.B2i32(uint32(bn) < uint32(bp))
	if uint32(bn) < uint32(bp) {
		goto cr
	}
	cJ = cI
cs:
	if uint32(bn) < uint32(bp) {
		goto ct
	}
	cK = al + 1
cu:
	if cJ != cK {
		bo = cK
		cI = cJ
		goto ci
	}
	goto m
cr:
	cJ = al
	goto cs
ct:
	cK = bo
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn10874(m, an, bv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn10874(m, aK, bs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	mi = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aJ)+280)), base.Ui32(int32(1))))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+132))
	if bv == 0 {
		goto n
	}
	mj = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bw = am - mj
	mk = *(*int32)(unsafe.Add(a, uint32(W)+128))
	bx = 0
	cP = bv
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(uint32(cP-bx)>>1) + bx
	if uint32(bv) <= uint32(an) {
		goto cv
	}
	by = *(*int32)(unsafe.Add(a, uint32(mk+an<<2)))
	if by != bw {
		goto cz
	}
	fD = 12
	m.StepsLeft = b - 1
	Fn7090(m, E+fD, W+104, an, W+84)
	a = m.M
	b = m.StepsLeft
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if uint32(fD) < uint32(fE) {
		goto n
	}
	if int32(1)<<(uint(fE)%32)&4246 != 0 {
		bz = br
		goto A
	}
	goto n
bY:
	me = *(*int32)(unsafe.Add(a, uint32(fC)))
	bt = 0
	cM = bs
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(uint32(cM-bt)>>1) + bt
	if uint32(bs) <= uint32(aK) {
		goto cw
	}
	W = *(*int32)(unsafe.Add(a, uint32(me+aK<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(W)+16))
	mf = base.B2i32(uint32(am) < uint32(bu))
	if mf == 0 {
		goto cB
	}
cC:
	if uint32(am) < uint32(bu) {
		goto cD
	}
	cN = cM
cE:
	if uint32(am) < uint32(bu) {
		goto cF
	}
	cO = aK + 1
cG:
	if cN != cO {
		bt = cO
		cM = cN
		goto cA
	}
	goto bZ
cB:
	mg = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if uint32(am) < uint32(bu+mg) {
		goto cx
	}
	goto cC
cD:
	cN = aK
	goto cE
cF:
	cO = bt
	goto cG
cz:
	ml = base.B2i32(uint32(bw) < uint32(by))
	if uint32(bw) < uint32(by) {
		goto cH
	}
	cQ = cP
cI:
	if uint32(bw) < uint32(by) {
		goto cJ
	}
	cR = an + 1
cK:
	if cQ != cR {
		bx = cR
		cP = cQ
		goto cy
	}
	goto n
cH:
	cQ = an
	goto cI
cJ:
	cR = bx
	goto cK
b0:
	mo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(mo)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto g
	}
	mp = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq<<2)+uint32(_consts[146])))
	m.StepsLeft = b - 1
	Fn3508(m, mp, A, mr)
	a = m.M
	b = m.StepsLeft
	ms = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	fP = ms
	goto b3
b1:
	fO = fM
	goto b2
ab:
	m7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	k2 = *(*int64)(unsafe.Add(a, uint32(m7+40)))
	if k2&-4294967296 != -523986010112 {
		goto cL
	}
	m8 = m.G0
	e = m8 - 48
	m.G0 = e
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	na = *(*int32)(unsafe.Add(a, uint32(m9+16)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+96))
	f8 = *(*int32)(unsafe.Add(a, uint32(nb)+288))
	cZ = *(*int32)(unsafe.Add(a, uint32(f8)+144))
	bC = *(*int32)(unsafe.Add(a, uint32(f8)+68))
	aM = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	nf = *(*int32)(unsafe.Add(a, uint32(ne+56)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+832))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ng
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 32
	m.StepsLeft = b - 1
	ap = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto cM
	}
	ni = *(*int32)(unsafe.Add(a, uint32(e)+40))
	X = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ap))), uint32(X))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = X
	nj = 15
	*(*uint8)(unsafe.Add(a, uint32(ap)+4)) = uint8(nj)
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ni
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ap
	nk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Y = nl + 996
	f9 = bC + cZ
	bD = f9 << 2
	bE = bD + 24
	if 1044481 <= uint32(bE) {
		goto cN
	}
	if uint32(bE) <= 4080 {
		goto cO
	}
	aN = (bD + 4119) & 2093056
	ga = 28 - base.I32_clz(aN-1)
	m.StepsLeft = b - 1
	gb = Fn3409(m, Y, aN, ga, 16, X)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		goto cP
	}
	aO = gb
cQ:
	gd = aO & -1048576
	ge = gd | int32(uint32(aO)>>15)&28
	gf = 1
	gg = 12
	gh = int32(uint32(aO) >> (uint(gg) % 32))
	no = *(*int32)(unsafe.Add(a, uint32(ge)+52))
	*(*int32)(unsafe.Add(a, uint32(ge)+52)) = int32(int64(gf<<(uint(gh)%32)) | int64(no))
	c0 = gh&255 + int32(uint32(aN)>>(uint(gg)%32)) - gf
	gi = int32(uint32(c0) >> 5)
	if uint32(c0) < 256 {
		goto cR
	}
	m.StepsLeft = b - 1
	Fn10874(m, gi, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	fS = aL + 32
	goto b5
b6:
	mJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(mJ)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto o
	}
	mK = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM<<2)+uint32(_consts[146])))
	m.StepsLeft = b - 1
	Fn3508(m, mL, y, mN)
	a = m.M
	b = m.StepsLeft
	mO = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bX = mO
	goto ad
b7:
	fZ = fX
	goto b8
b9:
	cW = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cW
	if cW != 0 {
		goto cS
	}
cT:
	f2 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(f2)
	f3 = f2
	goto ca
cS:
	f1 = 0
	m.StepsLeft = b - 1
	Fn1154(m, cW, 8495374, f1, F+8, 31, f1)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	f7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, f7, f7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	f4 = cX + 32
	goto cc
cd:
	f5 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(f5)+3444))
	if mZ == 0 {
		goto cU
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(f5)+3440))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m.StepsLeft = b - 1
	Fn3524(m, m1, cU)
	a = m.M
	b = m.StepsLeft
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	f6 = m2
	goto ce
ae:
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	bX = ig
	goto ad
B:
	pO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	pR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ig = dC
	ih = pQ
	ii = pR
	goto ae
cV:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	dC = 0
	goto B
cW:
	pM = m.G0
	T = pM - 1056
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 8579281
	dB = T + 32
	m.StepsLeft = b - 1
	Fn3720(m, dB, 8452071, T+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	pN = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	Fn973(m, pN, 8631474, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = dB
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = df
	dg = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dg
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = hh
	if df == 0 {
		goto cX
	}
	oS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bP = 0
	oT = m.G0
	d = oT - 320
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bP
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = l1 + 8
	oU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d + 180
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = oU
	hi = f + 28
	oV = *(*int32)(unsafe.Add(a, uint32(hi)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = l1 + 12
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = oX
	hj = *(*int32)(unsafe.Add(a, uint32(oW)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = hj
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 168
	hk = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hk
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 68719476736
	hl = 16
	oY = *(*int32)(unsafe.Add(a, uint32(hj+hl)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+136))
	m.StepsLeft = b - 1
	o0 = Fn7116(m, oZ, oS, d+24, d+20, d+hl)
	a = m.M
	b = m.StepsLeft
	if o0 == bP {
		goto cY
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Z = o1 + 996
	dh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bQ = dh << 2
	bR = bQ + 8
	aW = 0
	if 1044481 <= uint32(bR) {
		goto cZ
	}
	if uint32(bR) <= 4080 {
		goto c0
	}
	aX = (bQ + 4103) & 2093056
	hm = 28 - base.I32_clz(aX-1)
	m.StepsLeft = b - 1
	hn = Fn3409(m, Z, aX, hm, 16, aW)
	a = m.M
	b = m.StepsLeft
	if hn == 0 {
		goto c1
	}
	aY = hn
c2:
	hp = aY & -1048576
	hq = hp | int32(uint32(aY)>>15)&28
	hr = 1
	hs = 12
	ht = int32(uint32(aY) >> (uint(hs) % 32))
	o4 = *(*int32)(unsafe.Add(a, uint32(hq)+52))
	*(*int32)(unsafe.Add(a, uint32(hq)+52)) = int32(int64(hr<<(uint(ht)%32)) | int64(o4))
	di = ht&255 + int32(uint32(aX)>>(uint(hs)%32)) - hr
	hu = int32(uint32(di) >> 5)
	if uint32(di) < 256 {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn10874(m, hu, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	df = base.I32_wrap_i64(k2)
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	oi = *(*int32)(unsafe.Add(a, uint32(e)+32))
	oj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(oi))) = oj
	m.G0 = e + 48
	g3 = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g3
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g4
	if aT != 0 {
		goto c4
	}
	he = g4
	hf = g3
	hg = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(hf))) = he
	df = hg
	goto af
cM:
	nh = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = e + 20
	g1 = aM
	aT = aj
	g2 = nh
	goto ag
p:
	oe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	of = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oe))) = of
	og = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g1 = og
	aT = bM
	g2 = oh
	goto ag
C:
	if R != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	od = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = od
	bM = aj
	goto p
cN:
	m.StepsLeft = b - 1
	nm = Fn3407(m, Y, bE, X, 0)
	a = m.M
	b = m.StepsLeft
	R = nm
	goto C
cO:
	m.StepsLeft = b - 1
	nn = Fn3408(m, Y, bE, X, 0)
	a = m.M
	b = m.StepsLeft
	R = nn
	goto C
ah:
	R = gp
	goto C
cP:
	m.StepsLeft = b - 1
	gc = Fn3410(m, Y, aN, ga, X)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		gp = X
		goto ah
	}
	aO = gc
	goto cQ
ai:
	gp = aO
	goto ah
cR:
	np = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gd+gi<<2)+84)), base.Ui32(int32(1)<<(uint(c0)%32))))
	gj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	nq = 48
	nr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gj)+48))))
	ns = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gj)+48)), base.Ui32(aN)))
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(c1)+136))
	if nt != 0 {
		goto aj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+48))))
	nu = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	gl = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	if gl == -1 {
		goto c7
	}
	c2 = gl
c8:
	if uint32(c2) <= uint32(gk) {
		goto c9
	}
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+72))))
	nv = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	gn = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if gn == -1 {
		goto da
	}
	c3 = gn
db:
	if uint32(gm) < uint32(c3) {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3485(m, c1, Q, 29, gm, c3)
	a = m.M
	b = m.StepsLeft
aj:
	goto ai
c7:
	c2 = nu
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn3485(m, c1, Q, 5, gk, c2)
	a = m.M
	b = m.StepsLeft
	goto ai
da:
	c3 = nv
	goto db
c6:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bF
	k3 = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = k3
	*(*int64)(unsafe.Add(a, uint32(R))) = k3
	if base.B2i32(f9 == bF)|base.B2i32(bD == bF) == bF {
		goto dc
	}
dd:
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25487804
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = nw
	if bC != 0 {
		goto de
	}
df:
	if cZ != 0 {
		goto dg
	}
dh:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = c6
	if c6 == 0 {
		c9 = bK
		goto ak
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c6&-1048576)))
	if aq == 0 {
		c9 = bK
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bK + 16
	ar = aq + 128
	gQ = e + 44
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+273)))
	if nZ != 1 {
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+256))
	gS = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if gS != 0 {
		goto di
	}
dj:
	gW = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	if gW != 0 {
		goto dk
	}
dl:
	n4 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if n4 != 0 {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if uint32(n7) < uint32(n8) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3388(m, aq, 20)
	a = m.M
	b = m.StepsLeft
q:
	n9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c9 = n9
ak:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ob)+12)) = bC
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	oc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g0))), uint32(oc))
	bM = g0
	goto p
dc:
	base.MemoryFill(m, R+24, int32(204), bD)
	goto dd
de:
	aP = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	nx = m.G0
	j = nx - 128
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+124)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(j)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 25954156
	c4 = j + 36
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1 | 1
	gq = j + 12
	m.StepsLeft = b - 1
	ny = Fn1818(m, gq, 8396298)
	a = m.M
	b = m.StepsLeft
	if ny == bG {
		aQ = bG
		goto D
	}
	if aP < 0 {
		goto dp
	}
	k4 = base.I64_extend_i32_u(aP) | -541165879296
dq:
	*(*int64)(unsafe.Add(a, uint32(j))) = k4
	m.StepsLeft = b - 1
	nz = Fn1798(m, j, gq)
	a = m.M
	b = m.StepsLeft
	if nz == 0 {
		aQ = bG
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	if gr == bH {
		goto dr
	}
	gs = gr - bH
	gt = *(*int32)(unsafe.Add(a, uint32(j)+24))
	gu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if nE == 1 {
		goto ds
	}
	m.StepsLeft = b - 1
	nG = Fn6721(m, gu, gt+bH<<1, gs)
	a = m.M
	b = m.StepsLeft
	gv = nG
dt:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = nH
	aQ = gv
D:
	nI = *(*int32)(unsafe.Add(a, uint32(j)+116))
	switch nI - 1 {
	case 0:
		goto du
	case 1:
		goto dv
	default:
	}
E:
	m.G0 = j + 128
	if aQ == 0 {
		bM = aj
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nJ = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz+nJ<<2)+24)) = aQ
	gA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(gA))) = nK + gB
	gC = aP + gB
	if bC != gC {
		aP = gC
		goto do
	}
	goto df
dp:
	k4 = base.I64_reinterpret_f64(base.F64_convert_i32_u(aP))
	goto dq
dr:
	nA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+112))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[148])))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+448))
	aQ = nD
	goto D
ds:
	m.StepsLeft = b - 1
	nF = Fn6720(m, gu, bH+gt, gs)
	a = m.M
	b = m.StepsLeft
	gv = nF
	goto dt
al:
	m.StepsLeft = b - 1
	Fn1062(m, gy)
	a = m.M
	b = m.StepsLeft
	goto E
dv:
	gx = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if gx == c4 {
		goto E
	}
	gy = gx
	goto al
du:
	gw = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if gw != c4 {
		gy = gw
		goto al
	}
	goto E
dg:
	aR = 0
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 0
	nL = m.G0
	k = nL - 128
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+124)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(k)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 25954156
	c5 = k + 36
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c5
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l1 | 1
	gD = k + 12
	m.StepsLeft = b - 1
	nM = Fn1818(m, gD, 8483554)
	a = m.M
	b = m.StepsLeft
	if nM == bI {
		aS = bI
		goto F
	}
	if aR < 0 {
		goto dx
	}
	k5 = base.I64_extend_i32_u(aR) | -541165879296
dy:
	*(*int64)(unsafe.Add(a, uint32(k))) = k5
	m.StepsLeft = b - 1
	nN = Fn1798(m, k, gD)
	a = m.M
	b = m.StepsLeft
	if nN == 0 {
		aS = bI
		goto F
	}
	gE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+124)))
	if gE == bJ {
		goto dz
	}
	gF = gE - bJ
	gG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if nS == 1 {
		goto dA
	}
	m.StepsLeft = b - 1
	nU = Fn6721(m, gH, gG+bJ<<1, gF)
	a = m.M
	b = m.StepsLeft
	gI = nU
dB:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+124)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = nV
	aS = gI
F:
	nW = *(*int32)(unsafe.Add(a, uint32(k)+116))
	switch nW - 1 {
	case 0:
		goto dC
	case 1:
		goto dD
	default:
	}
G:
	m.G0 = k + 128
	if aS == 0 {
		bM = aj
		goto p
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM+nX<<2)+24)) = aS
	gN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = 1
	*(*int32)(unsafe.Add(a, uint32(gN))) = nY + gO
	gP = aR + gO
	if cZ != gP {
		aR = gP
		goto dw
	}
	goto dh
dx:
	k5 = base.I64_reinterpret_f64(base.F64_convert_i32_u(aR))
	goto dy
dz:
	nO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+112))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[148])))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+448))
	aS = nR
	goto F
dA:
	m.StepsLeft = b - 1
	nT = Fn6720(m, gH, bJ+gG, gF)
	a = m.M
	b = m.StepsLeft
	gI = nT
	goto dB
am:
	m.StepsLeft = b - 1
	Fn1062(m, gL)
	a = m.M
	b = m.StepsLeft
	goto G
dD:
	gK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gK == c5 {
		goto G
	}
	gL = gK
	goto am
dC:
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gJ != c5 {
		gL = gJ
		goto am
	}
	goto G
dE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
di:
	n0 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	c7 = n0
	gT = gS << 2
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if uint32(gR-n1) <= 1048575 {
		goto q
	}
	gU = 4
	gV = gT - gU
	if gV != 0 {
		c7 = c7 + gU
		gT = gV
		goto dF
	}
	goto dj
dk:
	n2 = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	c8 = n2
	gX = gW << 2
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if uint32(gR-n3) <= 1048575 {
		goto q
	}
	gY = 4
	gZ = gX - gY
	if gZ != 0 {
		c8 = c8 + gY
		gX = gZ
		goto dG
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	n5 = Fn1535(m, ar, aq+156)
	a = m.M
	b = m.StepsLeft
	if n5 == 0 {
		goto dE
	}
	goto dn
c4:
	k6 = -502511173632
	bN = *(*int32)(unsafe.Add(a, uint32(ao)))
	g5 = bN + 40
	k7 = *(*int64)(unsafe.Add(a, uint32(g5)))
	if uint64(k7) < uint64(k6) {
		goto h
	}
	aU = base.I32_wrap_i64(k7)
	bO = aU & -1048576
	ok = *(*int32)(unsafe.Add(a, uint32(bO)))
	if ok != 0 {
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	ol = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da)+8))))
	if ol == 0 {
		goto h
	}
	om = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO+int32(uint32(aU)>>6)&16380-192)))))
	if int32(uint32(om)>>(uint(int32(uint32(aU)>>3))%32))&1 != 0 {
		goto h
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(da)+16)))
	if on == 1 {
		goto dH
	}
dI:
	os = *(*int32)(unsafe.Add(a, uint32(da)+4))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aU&-4096)+4)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot<<2)+uint32(_consts[146])))
	m.StepsLeft = b - 1
	Fn3508(m, os, aU, ou)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(g5))) = base.I64_extend_i32_u(aT) | k6
	n = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)))
	if n == 0 {
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if g6 != bN {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if 4 <= uint32(aV) {
		goto dJ
	}
	ow = *(*int32)(unsafe.Add(a, uint32(n)+196))
	g7 = ow + aV
	if uint32(g7) < 3 {
		goto H
	}
	db = g7
dK:
	g8 = 3
	if uint32(g8) <= uint32(aV) {
		goto dL
	}
	dc = aV
dM:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = dc
	g9 = 4
	if uint32(db) <= uint32(g9) {
		goto dN
	}
	ha = db
dO:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = ha - dc
i:
	oP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	oR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	he = oQ
	hf = oP
	hg = oR
	goto c5
dH:
	oo = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+68))
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq+172)))
	if op != or {
		goto h
	}
	goto dI
H:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if ox != 1 {
		goto i
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bN&-1048576)))
	if oy != 0 {
		goto i
	}
	if g6 != 0 {
		goto dP
	}
dQ:
	*(*int64)(unsafe.Add(a, uint32(n)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = bN
	oA = *(*int32)(unsafe.Add(a, uint32(n)+172))
	oB = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(oA) < uint32(oB) {
		goto i
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+272)))
	if oC == 0 {
		goto dR
	}
dS:
	G = *(*int32)(unsafe.Add(a, uint32(n)+256))
	hc = *(*int32)(unsafe.Add(a, uint32(G)+144))
	oF = *(*int32)(unsafe.Add(a, uint32(hc)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+968))
	if oG == 3 {
		goto an
	}
	oH = *(*int32)(unsafe.Add(a, uint32(G)+204))
	if oH != 99 {
		goto an
	}
	oI = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G)+208)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dd = oJ - 1
	hd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(hd) <= uint32(dd) {
		goto dT
	}
	oK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(oK+dd<<2)))
	*(*int32)(unsafe.Add(a, uint32(G)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(G))) = oL - -1048576
	oM = *(*int32)(unsafe.Add(a, uint32(hc)))
	de = *(*int32)(unsafe.Add(a, uint32(oM)+68))
	oN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(de)+1260)), base.Ui32(int32(1))))
	oO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(de)+1276)), uint32(oO))
	m.StepsLeft = b - 1
	Fn7353(m, de)
	a = m.M
	b = m.StepsLeft
an:
	goto i
dJ:
	if aV != 4 {
		goto H
	}
	ov = *(*int32)(unsafe.Add(a, uint32(n)+196))
	db = ov + 4
	goto dK
dL:
	dc = g8
	goto dM
dN:
	ha = g9
	goto dO
dP:
	m.StepsLeft = b - 1
	oz = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if oz == 0 {
		goto cW
	}
	goto dQ
dR:
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+272)) = uint8(hb)
	oD = *(*int32)(unsafe.Add(a, uint32(n)+252))
	oE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(oD)+2284)), base.Ui32(hb)))
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn10874(m, dd, hd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	ig = 0
	ih = dg
	ii = hh
	goto ae
ao:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if hk != hP {
		goto dU
	}
dV:
	py = *(*int32)(unsafe.Add(a, uint32(d)+168))
	pz = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(py))) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(d)+180))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pB
	m.G0 = d + 320
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = do
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = pC
	if do == 0 {
		goto dW
	}
	pD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	pE = *(*int32)(unsafe.Add(a, uint32(ao)))
	hQ = 32
	u = *(*int32)(unsafe.Add(a, uint32(pE+hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(u)+40))
	pF = *(*int32)(unsafe.Add(a, uint32(u)+36))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	dp = hQ - hS
	dq = int32(1) << (uint(dp) % 32)
	hT = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if hT != 0 {
		goto dX
	}
	dr = 0
dY:
	if uint32(int32(uint32(dr*3)>>2)) <= uint32(hR+pF) {
		goto dZ
	}
	hY = dq
	hZ = dp
	h0 = hS
	bV = hT
d0:
	h1 = -2
	h2 = pD * -1640531527
	if uint32(h2) <= 1 {
		goto d1
	}
	bW = h2 & h1
d2:
	ds = int32(uint32(bW) >> (uint(h0) % 32))
	h3 = 2
	dt = bV + ds<<(uint(h3)%32)
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(du) < uint32(h3) {
		goto d3
	}
	h5 = -1
	dv = 1
	h6 = ds
	h7 = du
	h8 = dt
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 | dw
	h9 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dx = int32(int64(h5<<(uint(hZ)%32))^int64(h5)) & (dv + h6)
	dy = h9 + dx<<2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(dw) < uint32(dz) {
		dv = dv + dw
		h6 = dx
		h7 = dz
		h8 = dy
		goto d4
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	ia = dz
	ib = dy
	dA = h9 + int32(1)<<(uint(32-pI)%32)<<2 + dx<<3
d5:
	if ia == 1 {
		goto d6
	}
	id = bW
d7:
	*(*int32)(unsafe.Add(a, uint32(ib))) = id
	pK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(dA))) = pK
	ie = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = ie
	pL = *(*int32)(unsafe.Add(a, uint32(u)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = pL + 1
	dC = ie
	goto B
cY:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	do = bP
	goto ao
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25487604
	pw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	px = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(pw))) = px
	do = bU
	goto ao
ap:
	m.StepsLeft = b - 1
	ab = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto d8
	}
	pt = *(*int32)(unsafe.Add(a, uint32(hi)))
	hO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab))), uint32(hO))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = pt
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = hO
	pu = 16
	*(*uint8)(unsafe.Add(a, uint32(ab)+4)) = uint8(pu)
	pv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab))), uint32(pv))
	bU = ab
	goto r
d9:
	if bQ != 0 {
		goto ea
	}
eb:
	pe = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = 25487824
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pe
	aZ = d + 228
	hB = d + 312
	dm = 0
	cx = 0
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(hB))) = dn
	*(*uint8)(unsafe.Add(a, uint32(hB)+4)) = uint8(dn)
	pf = int32(*(*uint16)(unsafe.Add(a, _consts[149])))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(pf)
	pg = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2)) = uint8(pg)
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 25954156
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+220)) = 343597383683
	if base.I32_wrap_i64(cx) < dn {
		goto ed
	}
	k8 = cx | -541165879296
ee:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = k8
	hC = 0
	m.StepsLeft = b - 1
	ph = Fn1798(m, d+192, d+204)
	a = m.M
	b = m.StepsLeft
	if ph == hC {
		bT = hC
		goto aq
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+220))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+316)))
	if hD == bS {
		goto ef
	}
	hE = hD - bS
	hF = *(*int32)(unsafe.Add(a, uint32(d)+216))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+204))
	pm = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if pm == 1 {
		goto eg
	}
	m.StepsLeft = b - 1
	po = Fn6721(m, hG, hF+bS<<1, hE)
	a = m.M
	b = m.StepsLeft
	hH = po
eh:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+316)))
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = pp
	bT = hH
aq:
	pq = *(*int32)(unsafe.Add(a, uint32(d)+308))
	switch pq - 1 {
	case 0:
		goto ei
	case 1:
		goto ej
	default:
	}
I:
	if bT == 0 {
		goto ek
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pr = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL+pr<<2)+8)) = bT
	hM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = 1
	*(*int32)(unsafe.Add(a, uint32(hM))) = ps + hN
	k9 = cx + 1
	if k9 != base.I64_extend_i32_u(dh) {
		dm = dm + hN
		cx = k9
		goto ec
	}
	goto ap
J:
	if aa != 0 {
		goto el
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pd
	bU = bP
	goto r
cZ:
	m.StepsLeft = b - 1
	o2 = Fn3407(m, Z, bR, aW, 0)
	a = m.M
	b = m.StepsLeft
	aa = o2
	goto J
c0:
	m.StepsLeft = b - 1
	o3 = Fn3408(m, Z, bR, aW, 0)
	a = m.M
	b = m.StepsLeft
	aa = o3
	goto J
ar:
	aa = hA
	goto J
c1:
	m.StepsLeft = b - 1
	ho = Fn3410(m, Z, aX, hm, aW)
	a = m.M
	b = m.StepsLeft
	if ho == 0 {
		hA = aW
		goto ar
	}
	aY = ho
	goto c2
as:
	hA = aY
	goto ar
c3:
	o5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hp+hu<<2)+84)), base.Ui32(int32(1)<<(uint(di)%32))))
	hv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	o6 = 48
	o7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hv)+48))))
	o8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hv)+48)), base.Ui32(aX)))
	dj = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(dj)+136))
	if o9 != 0 {
		goto at
	}
	S = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+48))))
	pa = *(*int32)(unsafe.Add(a, uint32(S)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(S)+68))
	if hx == -1 {
		goto em
	}
	dk = hx
en:
	if uint32(dk) <= uint32(hw) {
		goto eo
	}
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+72))))
	pb = *(*int32)(unsafe.Add(a, uint32(S)+84))
	hz = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if hz == -1 {
		goto ep
	}
	dl = hz
eq:
	if uint32(hy) < uint32(dl) {
		goto at
	}
	m.StepsLeft = b - 1
	Fn3485(m, dj, S, 29, hy, dl)
	a = m.M
	b = m.StepsLeft
at:
	goto as
em:
	dk = pa
	goto en
eo:
	m.StepsLeft = b - 1
	Fn3485(m, dj, S, 5, hw, dk)
	a = m.M
	b = m.StepsLeft
	goto as
ep:
	dl = pb
	goto eq
el:
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	if dh != 0 {
		goto d9
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = 25487824
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pc
	goto ap
ea:
	base.MemoryFill(m, aa+8, int32(204), bQ)
	goto eb
ed:
	k8 = base.I64_reinterpret_f64(base.F64_convert_i32_u(dm))
	goto ee
ef:
	pi = *(*int32)(unsafe.Add(a, uint32(d)+204))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+112))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[148])))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+448))
	bT = pl
	goto aq
eg:
	m.StepsLeft = b - 1
	pn = Fn6720(m, hG, bS+hF, hE)
	a = m.M
	b = m.StepsLeft
	hH = pn
	goto eh
au:
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	goto I
ej:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if hJ == aZ {
		goto I
	}
	hK = hJ
	goto au
ei:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if hI != aZ {
		hK = hI
		goto au
	}
	goto I
ek:
	bU = 0
	goto r
d8:
	bU = 0
	goto r
dU:
	m.StepsLeft = b - 1
	Fn1062(m, hP)
	a = m.M
	b = m.StepsLeft
	goto dV
dW:
	dC = 0
	goto B
dX:
	dr = dq
	goto dY
dZ:
	hU = 2
	if uint32(hR) < uint32(int32(uint32(dr)>>(uint(hU)%32))) {
		goto er
	}
	hV = dq
es:
	m.StepsLeft = b - 1
	pG = Fn7206(m, u+16, hV, 1)
	a = m.M
	b = m.StepsLeft
	if pG == 2 {
		goto cV
	}
	pH = *(*int32)(unsafe.Add(a, uint32(u)+32))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	hX = 32 - hW
	hY = int32(1) << (uint(hX) % 32)
	hZ = hX
	h0 = hW
	bV = pH
	goto d0
er:
	hV = hU << (uint(dp) % 32)
	goto es
d1:
	bW = h1
	goto d2
d3:
	if bV != 0 {
		goto et
	}
	h4 = 0
eu:
	ia = du
	ib = dt
	dA = bV + h4<<2 + ds<<3
	goto d5
et:
	h4 = hY
	goto eu
d6:
	pJ = *(*int32)(unsafe.Add(a, uint32(u)+40))
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = pJ - ic
	id = bW | ic
	goto d7
ev:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if ij == 3 {
		goto ev
	}
	dE = dD & -4
	pX = 0
	pY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)))))
	if pY&1 == pX {
		U = dE
		goto l
	}
	pZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)))))
	U = pZ & -8
	goto l
bQ:
	p1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dF)))))
	bY = p1 & -8
	goto bR
bS:
	p3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)))))
	ik = p3 & -8
	goto bT
a3:
	p7 = *(*int32)(unsafe.Add(a, 8))
	ac = p7
	in = 0
	goto a4
a5:
	is = io - ir<<(uint(iq)%32)
	goto a6
a7:
	iv = io - iu<<2
	goto a8
a9:
	b6 = 0
	goto X
ba:
	dH = ix
	goto bb
bc:
	a0 = dH
	goto bd
e:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
be:
	iy = dI + 8
	if iy != 0 {
		goto ew
	}
	dJ = 4
ex:
	if dJ != 0 {
		goto ey
	}
	iz = 4
ez:
	iA = 0
	a1 = iA
	dK = as
	b0 = iA
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(uint32(dK-a1)>>1) + a1
	if uint32(as) <= uint32(a2) {
		goto e
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(a0+a2<<4)+4))
	if uint32(bZ) < uint32(p9) {
		goto eB
	}
	b1 = a2
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b1) < uint32(a1) {
		b3 = b0
		goto K
	}
	if uint32(as) <= uint32(b1) {
		goto e
	}
	b2 = a0 + b1<<4
	qa = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	qb = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if uint32(bZ) < uint32(qa+qb) {
		goto eD
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if iB != -1 {
		b1 = iB
		goto eC
	}
	b3 = b0
K:
	dM = a2 + 1
	dN = dK
	dO = b3
eE:
	if uint32(dM) < uint32(dN) {
		a1 = dM
		dK = dN
		b0 = dO
		goto eA
	}
	b6 = dO
	goto X
ew:
	dJ = iy
	goto ex
ey:
	iz = dJ
	goto ez
eB:
	dM = a1
	dN = a2
	dO = b0
	goto eE
eD:
	dL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dL == -1 {
		goto eF
	}
	qc = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(qc) <= uint32(dL) {
		goto e
	}
	qd = *(*int32)(unsafe.Add(a, uint32(iz+dL<<2)))
	b3 = qd & -8
	goto K
eF:
	b3 = 0
	goto K
bg:
	dQ = a3
	dR = a4
	goto bj
bi:
	iC = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if iC != -1 {
		b4 = iC
		goto bh
	}
	goto W
bk:
	iG = b6
	goto bp
bl:
	dT = iE
	goto bm
bn:
	iF = dT
	goto bo
bs:
	qm = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = P + -52
	qn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = P + -40
	qo = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = qo
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25412632
	qp = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = qp
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = fl
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l2
	ad = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = qm
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = qn
	z = P + -56
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if b7 == 0 {
		goto L
	}
	iI = 3
	a5 = b7 & iI
	if a5 != iI {
		goto eG
	}
	iP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if iP == 0 {
		goto M
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+4)))
	if qL == 16 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
L:
	rk = m.G0
	c = rk - 128
	m.G0 = c
	rl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i7 = c + 108
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = i7
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25500352
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = i8
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = rl
	cc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 76
	rm = *(*int32)(unsafe.Add(a, uint32(z)+24))
	rn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25412632
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i7
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = rn
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = rm
	ro = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ro
	i9 = 1
	if cc == i8 {
		aB = cc
		aC = i9
		goto j
	}
	ja = c + 120
	ed = cc
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+4)))
	if jb != 0 {
		goto eI
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ed)))
	jc = *(*int32)(unsafe.Add(a, uint32(rp)+16))
	t0 = *(*int64)(unsafe.Add(a, uint32(jc+16)))
	if t0&7 == 1 {
		goto av
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(jc+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a7
	jd = *(*int32)(unsafe.Add(a, uint32(a7)+40))
	je = jd & 131072
	cd = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cd != 0 {
		goto eJ
	}
	if je != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = -506806140919
ax:
	aB = 1
	aC = 0
j:
	sB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	sC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sC
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25412632
	sD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sE
	if aC != 0 {
		goto eK
	}
	kD = aB
eL:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sY
	m.G0 = c + 128
	sZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	s0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s2
	kE = kD & 1
	goto bt
f:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if i0 == 0 {
		goto M
	}
	d7 = b7 & -4
	switch a5 {
	case 0:
		goto eM
	case 1:
		goto eN
	default:
	}
	rg = *(*int32)(unsafe.Add(a, uint32(d7)+24))
	aw = rg
s:
	i3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if i3&3 == 2 {
		goto eO
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if eb == 0 {
		goto f
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eb)))
	if rh == 0 {
		goto f
	}
	i4 = eb + 8
	if i4 != 0 {
		goto eP
	}
	ec = 4
eQ:
	if ec != 0 {
		goto eR
	}
	i5 = 4
eS:
	ri = *(*int32)(unsafe.Add(a, uint32(i5)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri&-8)+12))
	i6 = rj
eT:
	if i6 != i0 {
		goto L
	}
	goto M
O:
	qM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a6 = qM
ay:
	lf++
	if lf&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch a5 {
	case 0:
		goto eU
	case 1:
		goto eV
	default:
	}
	qW = *(*int32)(unsafe.Add(a, uint32(H)+24))
	au = qW
t:
	iS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if iS&3 == 2 {
		goto eW
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if d5 == 0 {
		goto f
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d5)))
	if qX == 0 {
		goto f
	}
	iT = d5 + 8
	if iT != 0 {
		goto eX
	}
	d6 = 4
eY:
	if d6 != 0 {
		goto eZ
	}
	iU = 4
e0:
	qY = *(*int32)(unsafe.Add(a, uint32(iU)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY&-8)+12))
	iV = qZ
e1:
	if iV == a6 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)+24))
	iW = *(*int32)(unsafe.Add(a, uint32(av)))
	q0 = *(*int32)(unsafe.Add(a, uint32(iW)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	if q1 != 25511608 {
		ca = av
		goto P
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+8)))
	if q2&2 == 0 {
		ca = av
		goto P
	}
	iX = *(*int32)(unsafe.Add(a, uint32(av+32)))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+4)))
	if base.B2i32(q3 == 8)|base.B2i32(a6 != iX) != 0 {
		ca = av
		goto P
	}
	iY = *(*int32)(unsafe.Add(a, uint32(av+16)))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = iY
	ca = iY
P:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if q4&254 == 12 {
		goto e2
	}
e3:
	iZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = iZ
	a6 = iZ
	goto ay
eG:
	H = b7 & -4
	switch a5 {
	case 0:
		goto e4
	case 1:
		goto e5
	default:
	}
	qz = *(*int32)(unsafe.Add(a, uint32(H)+24))
	at = qz
u:
	dX = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if dX == 0 {
		goto f
	}
	qA = *(*int32)(unsafe.Add(a, uint32(at)+52))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(qB)+20))
	qC = *(*int32)(unsafe.Add(a, uint32(dX)))
	if uint32(qC) <= uint32(iL) {
		goto f
	}
	iM = dX + 8
	if iM != 0 {
		goto e6
	}
	dY = 4
e7:
	if dY != 0 {
		goto e8
	}
	dZ = 4
e9:
	qD = *(*int32)(unsafe.Add(a, uint32(dZ+iL<<2)))
	d0 = qD & -8
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+4)))
	if iN == 0 {
		goto fa
	}
	if iN&254 != 10 {
		goto c
	}
	iO = d0
fb:
	qH = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	if qH == 0 {
		goto c
	}
fc:
	switch a5 {
	case 0:
		goto fd
	case 1:
		goto fe
	default:
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if qJ != 0 {
		goto c
	}
	goto O
e5:
	dU = *(*int32)(unsafe.Add(a, uint32(H)+60))
	iJ = dU & 3
	if 2 <= uint32(iJ) {
		goto ff
	}
	dW = dU & -4
	qu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW)))))
	if qu&1 != 0 {
		goto fg
	}
	b8 = dW
fh:
	qw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	if qw&1 != 0 {
		goto fi
	}
	iK = b8
fj:
	qy = *(*int32)(unsafe.Add(a, uint32(iK+32)))
	at = qy
	goto u
e4:
	qq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	at = qq
	goto u
ff:
	if iJ == 3 {
		goto N
	}
	dV = dU & -4
	qr = 0
	qs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)))))
	if qs&1 == qr {
		at = dV
		goto u
	}
	qt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)))))
	at = qt & -8
	goto u
fg:
	qv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW)))))
	b8 = qv & -8
	goto fh
fi:
	qx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	iK = qx & -8
	goto fj
e6:
	dY = iM
	goto e7
e8:
	dZ = dY
	goto e9
fa:
	qE = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if qE != 0 {
		goto fc
	}
	qF = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = qF & -8
	if d1 == 0 {
		goto c
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+4)))
	if 254 <= uint32((qG-7)&255) {
		iO = d1
		goto fb
	}
	goto c
fd:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if qK&4 == 0 {
		goto O
	}
	goto c
fe:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(H)+32)))
	if qI&4 == 0 {
		goto O
	}
	goto c
eV:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	iQ = d2 & 3
	if 2 <= uint32(iQ) {
		goto fk
	}
	d4 = d2 & -4
	qR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d4)))))
	if qR&1 != 0 {
		goto fl
	}
	b9 = d4
fm:
	qT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)))))
	if qT&1 != 0 {
		goto fn
	}
	iR = b9
fo:
	qV = *(*int32)(unsafe.Add(a, uint32(iR+32)))
	au = qV
	goto t
eU:
	qN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = qN
	goto t
fk:
	if iQ == 3 {
		goto N
	}
	d3 = d2 & -4
	qO = 0
	qP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d3)))))
	if qP&1 == qO {
		au = d3
		goto t
	}
	qQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d3)))))
	au = qQ & -8
	goto t
fl:
	qS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d4)))))
	b9 = qS & -8
	goto fm
fn:
	qU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)))))
	iR = qU & -8
	goto fo
eW:
	iV = iS & -4
	goto e1
eX:
	d6 = iT
	goto eY
eZ:
	iU = d6
	goto e0
e2:
	q5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	I = *(*int32)(unsafe.Add(a, uint32(q6)))
	if base.B2i32(I == 25511560)|base.B2i32(I == 25511672)|(base.B2i32(I == 25511648)|base.B2i32(I == 25511608))|(base.B2i32(I == 25511536)|base.B2i32(I == 25511512)|(base.B2i32(I == 25511488)|base.B2i32(I == 25511584)))|base.B2i32(I == 25511464) != 0 {
		goto ay
	}
	goto e3
eN:
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+60))
	i1 = d8 & 3
	if 2 <= uint32(i1) {
		goto fp
	}
	ea = d8 & -4
	rb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea)))))
	if rb&1 != 0 {
		goto fq
	}
	cb = ea
fr:
	rd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)))))
	if rd&1 != 0 {
		goto fs
	}
	i2 = cb
ft:
	rf = *(*int32)(unsafe.Add(a, uint32(i2+32)))
	aw = rf
	goto s
eM:
	q7 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	aw = q7
	goto s
fp:
	if i1 == 3 {
		goto N
	}
	d9 = d8 & -4
	q8 = 0
	q9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)))))
	if q9&1 == q8 {
		aw = d9
		goto s
	}
	ra = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)))))
	aw = ra & -8
	goto s
fq:
	rc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea)))))
	cb = rc & -8
	goto fr
fs:
	re = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)))))
	i2 = re & -8
	goto ft
eO:
	i6 = i3 & -4
	goto eT
eP:
	ec = i4
	goto eQ
eR:
	i5 = ec
	goto eS
aw:
	el = *(*int32)(unsafe.Add(a, uint32(a7)+48))
	if el != 0 {
		goto fu
	}
fv:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	aB = ek
	aC = i9
	goto j
av:
	ae = c + 72
	cf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+4)))
	switch jl - 9 {
	case 0, 3:
		goto fx
	default:
	case 4:
		goto fy
	}
	ry = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if ry == 0 {
		jo = jl
		goto fz
	}
fx:
	rz = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	jn = rz
fA:
	t4 = *(*int64)(unsafe.Add(a, uint32(jn+16)))
	*(*uint32)(unsafe.Add(a, uint32(ae)+24)) = uint32(t4)
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+4)))
	jo = rA
fz:
	if jo&254 != 12 {
		goto fB
	}
fC:
	rB = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	L = *(*int32)(unsafe.Add(a, uint32(rD)))
	if base.B2i32(L == 25511560)|base.B2i32(L == 25511672)|(base.B2i32(L == 25511648)|base.B2i32(L == 25511608))|(base.B2i32(L == 25511536)|base.B2i32(L == 25511512)|(base.B2i32(L == 25511488)|base.B2i32(L == 25511584)))|base.B2i32(L == 25511464) != 0 {
		goto fD
	}
fB:
	rE = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = rE
fD:
	m.StepsLeft = b - 1
	Fn6496(m, ae)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ek != 0 {
		ed = ek
		goto eH
	}
	goto fw
eI:
	if jb != 14 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = -523986010112
	goto ax
eJ:
	if je == 0 {
		goto Q
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	if jf == 0 {
		goto fE
	}
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+8))
	jh = jg
	ee = jg + 33
fF:
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	if ji == 0 {
		goto Q
	}
	ce = ee
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if jj == 225 {
		goto fH
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(jj<<3)+uint32(_consts[151]))))
	jk = ce + rr
	if ee+ji != jk {
		ce = jk
		goto fG
	}
Q:
	J = cd & -4
	ef = cd & 3
	switch ef {
	case 0:
		goto fI
	case 1:
		goto fJ
	default:
	}
	eg = J + 48
az:
	if jd&256 == 0 {
		goto fK
	}
fL:
	switch ef {
	case 0:
		goto fM
	case 1:
		goto fN
	default:
	}
	eh = J + 48
aA:
	t2 = *(*int64)(unsafe.Add(a, uint32(eh)))
	*(*int64)(unsafe.Add(a, uint32(w))) = t2
	goto ax
fE:
	rq = *(*int32)(unsafe.Add(a, 8))
	jh = rq
	ee = 0
	goto fF
fH:
	if uint32(l3) <= uint32(ce+1) {
		goto Q
	}
	goto aw
fJ:
	eg = J - -64
	goto az
fI:
	rs = *(*int32)(unsafe.Add(a, uint32(J)+44))
	eg = rs - 8
	goto az
fO:
	ei = 0
	m.StepsLeft = b - 1
	ru = Fn5150(m, l1, cd, w)
	a = m.M
	b = m.StepsLeft
	if ru == ei {
		goto fP
	}
	switch ef {
	case 0:
		goto fQ
	case 1:
		goto fR
	default:
	}
	ej = J + 48
aB:
	t3 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = t3
	aB = 1
	aC = ei
	goto j
fK:
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(eg)+4)))
	if t1<<32 != -498216206336 {
		goto fO
	}
	goto fL
fN:
	eh = J - -64
	goto aA
fM:
	rt = *(*int32)(unsafe.Add(a, uint32(J)+44))
	eh = rt - 8
	goto aA
fP:
	aB = 0
	aC = ei
	goto j
fR:
	ej = J - -64
	goto aB
fQ:
	rv = *(*int32)(unsafe.Add(a, uint32(J)+44))
	ej = rv - 8
	goto aB
fy:
	jm = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	rw = *(*int32)(unsafe.Add(a, uint32(jm)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	K = *(*int32)(unsafe.Add(a, uint32(rx)))
	if base.B2i32(K == 25511560)|base.B2i32(K == 25511672)|(base.B2i32(K == 25511648)|base.B2i32(K == 25511608))|(base.B2i32(K == 25511536)|base.B2i32(K == 25511512)|(base.B2i32(K == 25511488)|base.B2i32(K == 25511584)))|base.B2i32(K == 25511464) != 0 {
		jn = jm
		goto fA
	}
	goto fC
fS:
	jq = c + 16
	jr = el + 8
	if jr != 0 {
		goto fT
	}
	em = 4
fU:
	if em != 0 {
		goto fV
	}
	js = 4
fW:
	rI = *(*int32)(unsafe.Add(a, uint32(jp<<2+js)))
	a8 = rI & -8
	jt = *(*int32)(unsafe.Add(a, uint32(a8)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	switch en - 1 {
	case 0:
		goto fX
	case 1, 2, 3, 6:
		goto fY
	case 4, 5:
		jD = 16777216
		goto fZ
	case 7:
		goto f0
	default:
	}
R:
	jD = 0
fZ:
	m.StepsLeft = b - 1
	rK = Fn5666(m, jq, en, jt, jD)
	a = m.M
	b = m.StepsLeft
	h = rK
f1:
	jE = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25488152
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	rO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if jF != rO {
		goto f2
	}
	kw = jE
	kx = ad
f3:
	*(*int32)(unsafe.Add(a, uint32(kx))) = kw
	*(*int32)(unsafe.Add(a, _consts[145])) = 8603958
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	rF = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(rG)+20))
	rH = *(*int32)(unsafe.Add(a, uint32(el)))
	if uint32(jp) < uint32(rH) {
		goto fS
	}
	goto fv
fT:
	em = jr
	goto fU
fV:
	js = em
	goto fW
S:
	rL = *(*int32)(unsafe.Add(a, uint32(eo)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+4))
	m.StepsLeft = b - 1
	rN = Fn5666(m, jq, en, jt, rM)
	a = m.M
	b = m.StepsLeft
	h = rN
	goto f1
fX:
	jC = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+4)))
	if rJ != 0 {
		goto R
	}
	eo = jC
	goto S
f0:
	jy = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if jy != 0 {
		goto f4
	}
f5:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	ju = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if ju != 0 {
		goto f6
	}
f7:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	eo = cg
	goto S
f6:
	cg = ju
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+4)))
	if uint32(jv) <= 14 {
		goto ga
	}
gb:
	jx = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	if jx != 0 {
		cg = jx
		goto f9
	}
	goto f7
ga:
	jw = int32(1) << (uint(jv) % 32)
	if jw&19871 != 0 {
		goto f8
	}
	if jw&12384 != 0 {
		goto R
	}
	goto gb
gc:
	eo = ch
	goto S
f4:
	ch = jy
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if uint32(jz) <= 14 {
		goto ge
	}
gf:
	jB = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if jB != 0 {
		ch = jB
		goto gd
	}
	goto f5
ge:
	jA = int32(1) << (uint(jz) % 32)
	if jA&19871 != 0 {
		goto gc
	}
	if jA&12384 != 0 {
		goto R
	}
	goto gf
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25488152
	sz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sA
	aB = cs
	aC = 0
	goto j
gg:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	sy = Fn2284(m, l1, ja, ja, sx&-4, w)
	a = m.M
	b = m.StepsLeft
	cs = sy
	goto v
f2:
	af = jF
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	jG = ax & 7
	rP = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[148])))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+436))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ep = rS + af<<2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if rR == eq&-4 {
		goto gi
	}
	if jG == 0 {
		goto T
	}
	j1 = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(ax&1 == j1)|base.B2i32(uint32(j2) <= uint32(af)) == j1 {
		goto gj
	}
	ex = eq
gk:
	if ex&1 != 0 {
		goto gl
	}
	j3 = 0
	if base.B2i32(ax&2 == j3)|(base.B2i32(ax&8 == j3)|base.B2i32(uint32(ex) < 4))&base.B2i32(uint32(af) < uint32(j2)) != 0 {
		goto T
	}
	sp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = sp + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af + 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if bb&16 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if v == ah {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if bb&7 == 0 {
		goto gm
	}
	j5 = bb & 1
	bc = *(*int32)(unsafe.Add(a, uint32(h)+48))
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+42)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bb&2 == 0 {
		goto gn
	}
	kh = bb & 8
	eH = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if j5 != 0 {
		goto gp
	}
	if kh != 0 {
		goto gq
	}
	eT = v
	eU = aA + v<<2
	cq = eH
	cr = bc
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 3 < uint32(ks) {
		goto b
	}
	if ks&1 != 0 {
		goto gs
	}
	if uint32(eT) < uint32(cj) {
		eV = cq
		eW = cr
		goto aC
	}
	ku = cq + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ku
	eV = ku
	eW = cr
aC:
	eX = eT + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = eX
	if eX != ah {
		eT = eX
		eU = eU + 4
		cq = eV
		cr = eW
		goto gr
	}
b:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	st = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if kv != st {
		af = kv
		goto gh
	}
	su = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kw = su
	kx = sv
	goto f3
gi:
	if jG == 0 {
		goto d
	}
	rT = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(af) < uint32(rT) {
		goto d
	}
	if eq&1 != 0 {
		goto gg
	}
	if ax&2 == 0 {
		goto d
	}
	rU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ax&base.B2i32(uint32(af) < uint32(rU)) != 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if jH != 0 {
		goto gt
	}
	jM = c + 72
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+4)))
	switch jO - 9 {
	case 0, 3:
		goto U
	default:
	case 4:
		goto gu
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	if r2 != 0 {
		goto U
	}
	jP = 0
gv:
	jQ = jP
gw:
	if jQ == 0 {
		goto d
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = r3
	r4 = m.G0
	a9 = r4 - 16
	m.G0 = a9
	et = *(*int32)(unsafe.Add(a, uint32(c+124)))
	jR = *(*int32)(unsafe.Add(a, uint32(et)))
	r5 = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(r5)))
	if jS == 25511584 {
		az = et
		goto aD
	}
	O = jS
	ba = et
	jT = jR
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(base.B2i32(O == 25511560)|base.B2i32(O == 25511672)|(base.B2i32(O == 25511648)|base.B2i32(O == 25511608))|(base.B2i32(O == 25511536)|base.B2i32(O == 25511512)|base.B2i32(O == 25511488)) == 0)&base.B2i32(O != 25511464) != 0 {
		goto gy
	}
	jW = ba + 16
gz:
	eu = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(eu)))
	sb = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(sb)))
	if jY != 25511584 {
		O = jY
		ba = eu
		jT = jX
		goto gx
	}
	az = eu
aD:
	sc = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[148])))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+412))
	m.StepsLeft = b - 1
	Fn6985(m, a9+8, az, l1, se)
	a = m.M
	b = m.StepsLeft
	ev = 0
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+12)))
	if sf == ev {
		ag = ev
		goto w
	}
	sg = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ew = int32(uint32(sg) >> 8)
	sh = *(*int32)(unsafe.Add(a, uint32(az)))
	si = *(*int32)(unsafe.Add(a, uint32(sh)+4))
	jZ = int32(uint32(si)>>6) & 31
	if uint32(ew) < uint32(jZ) {
		goto gA
	}
	sj = *(*int32)(unsafe.Add(a, uint32(az)+8))
	j0 = sj + (ew-jZ)<<3
gB:
	la = *(*int64)(unsafe.Add(a, uint32(j0)))
	if la&-4294967296 != -498216206336 {
		ag = ev
		goto w
	}
	ag = base.I32_wrap_i64(la)
w:
	m.G0 = a9 + 16
	if ag == 0 {
		goto d
	}
	lb = *(*int64)(unsafe.Add(a, uint32(ag+48)))
	if base.B2i32(lb&-4294967296 != -541165879296)|base.B2i32(lb&4294967295 == 2147483647) != 0 {
		goto d
	}
	lc = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if lc&-4294967296 == -498216206336 {
		sk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lc))+12))
		t6 = *(*int64)(unsafe.Add(a, uint32(sk+ci<<3)))
		*(*int64)(unsafe.Add(a, uint32(w))) = t6
		cs = 1
		goto v
	}
d:
	*(*int64)(unsafe.Add(a, uint32(w))) = -506806140919
	cs = 1
	goto v
gt:
	*(*int32)(unsafe.Add(a, uint32(c))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = jI & -4
	switch jI & 3 {
	case 0:
		goto gC
	case 1:
		goto gD
	default:
	}
	rV = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(rV)+40)))
	if rW&4 != 0 {
		goto gE
	}
	er = 0
gF:
	jJ = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if uint32(jJ) < uint32(er) {
		goto gG
	}
	jK = jJ
gH:
	jL = 3
	es = ay + jK<<(uint(jL)%32) + ci<<(uint(jL)%32) + 56
aE:
	t5 = *(*int64)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(w))) = t5
	cs = 1
	goto v
gD:
	es = ay + (ci^-1)<<3
	goto aE
gC:
	es = ay + ci<<3 - -64
	goto aE
gE:
	rX = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(rX+18))))
	er = rY
	goto gF
gG:
	jK = er
	goto gH
U:
	jQ = base.B2i32(jO != 13)
	goto gw
gu:
	rZ = *(*int32)(unsafe.Add(a, uint32(jM)+24))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	N = *(*int32)(unsafe.Add(a, uint32(r1)))
	if base.B2i32(N == 25511560)|base.B2i32(N == 25511672)|(base.B2i32(N == 25511648)|base.B2i32(N == 25511608))|(base.B2i32(N == 25511536)|base.B2i32(N == 25511512)|(base.B2i32(N == 25511488)|base.B2i32(N == 25511584)))|base.B2i32(N == 25511464) != 0 {
		jP = 1
		goto gv
	}
	goto U
gy:
	jU = 0
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+4)))
	if r6&48 != 0 {
		ag = jU
		goto w
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if r7 != 25500332 {
		ag = jU
		goto w
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	r8 = *(*int32)(unsafe.Add(a, uint32(jV)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	if sa == 25511584 {
		az = jV
		goto aD
	}
	jW = ba + 24
	goto gz
gA:
	j0 = az + ew<<3 + 16
	goto gB
gj:
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+58)))
	sm = sl + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+58)) = uint16(sm)
	sn = *(*int32)(unsafe.Add(a, uint32(ep)))
	ex = sn
	goto gk
gl:
	so = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = so + 1
	goto T
gm:
	j4 = v
	ey = aA + v<<2
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 3 < uint32(sq) {
		goto b
	}
	ez = j4 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ez
	if ez != ah {
		j4 = ez
		ey = ey + 4
		goto gI
	}
	goto b
gn:
	if j5 != 0 {
		goto gJ
	}
	kd = v
	eE = aA + v<<2
	eF = bc
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 3 < uint32(ke) {
		goto b
	}
	if ke&1 != 0 {
		goto gL
	}
	kg = eF
gM:
	eG = kd + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = eG
	if eG != ah {
		kd = eG
		eE = eE + 4
		eF = kg
		goto gK
	}
	goto b
gJ:
	eA = v
	ck = aA + v<<2
	eB = bc
	eC = j6
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 3 < uint32(j7) {
		goto b
	}
	if uint32(eA) < uint32(cj) {
		goto gO
	}
	j9 = eC
	ka = j7
gP:
	if ka&1 != 0 {
		goto gQ
	}
	kc = eB
gR:
	eD = eA + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = eD
	if eD != ah {
		eA = eD
		ck = ck + 4
		eB = kc
		eC = j9
		goto gN
	}
	goto b
gO:
	j8 = eC + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(j8)
	sr = *(*int32)(unsafe.Add(a, uint32(ck)))
	j9 = j8
	ka = sr
	goto gP
gQ:
	kb = eB + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = kb
	kc = kb
	goto gR
gL:
	kf = eF + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = kf
	kg = kf
	goto gM
gp:
	eI = v
	cl = aA + v<<2
	cm = eH
	cn = bc
	eJ = j6
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 3 < uint32(ki) {
		goto b
	}
	kj = base.B2i32(uint32(cj) <= uint32(eI))
	if kj == 0 {
		goto gT
	}
	kl = eJ
	eK = ki
gU:
	if eK&1 != 0 {
		goto gV
	}
	kn = 0
	if base.B2i32(kj == kn)&(base.B2i32(kh == kn)|base.B2i32(uint32(eK) < 4)) != 0 {
		eL = cm
		eM = cn
		goto aF
	}
	ko = cm + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ko
	eL = ko
	eM = cn
aF:
	eN = eI + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = eN
	if eN != ah {
		eI = eN
		cl = cl + 4
		cm = eL
		cn = eM
		eJ = kl
		goto gS
	}
	goto b
gT:
	kk = eJ + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+42)) = uint16(kk)
	ss = *(*int32)(unsafe.Add(a, uint32(cl)))
	kl = kk
	eK = ss
	goto gU
gV:
	km = cn + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = km
	eL = cm
	eM = km
	goto aF
gq:
	eO = v
	eP = aA + v<<2
	co = eH
	cp = bc
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 3 < uint32(kp) {
		goto b
	}
	if kp&1 != 0 {
		goto gX
	}
	if uint32(eO) < uint32(cj) {
		eQ = co
		eR = cp
		goto aG
	}
	kr = co + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = kr
	eQ = kr
	eR = cp
aG:
	eS = eO + 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = eS
	if eS != ah {
		eO = eS
		eP = eP + 4
		co = eQ
		cp = eR
		goto gW
	}
	goto b
gX:
	kq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = kq
	eQ = co
	eR = kq
	goto aG
gs:
	kt = cr + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = kt
	eV = cq
	eW = kt
	goto aC
eK:
	sF = *(*int32)(unsafe.Add(a, uint32(aG)))
	s = sF
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	eY = *(*int32)(unsafe.Add(a, uint32(ct)))
	o = *(*int32)(unsafe.Add(a, uint32(eY)))
	if o != 25511608 {
		goto aH
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+8)))
	if sG&2 != 0 {
		goto aH
	}
	sH = *(*int32)(unsafe.Add(a, uint32(s+32)))
	eZ = sH
aI:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(eZ) | -498216206336
	kD = 1
	goto eL
aJ:
	if base.B2i32(o == 25511560)|base.B2i32(o == 25511672)|base.B2i32(o == 25511648)|(ky|kz) != 0 {
		goto gY
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	if sR&48 != 0 {
		goto aK
	}
	sS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if sS != 25500332 {
		goto aK
	}
	sT = *(*int32)(unsafe.Add(a, uint32(s+24)))
	s = sT
	goto x
aH:
	ky = base.B2i32(o == 25511584) | base.B2i32(o == 25511464) | base.B2i32(o == 25511488) | base.B2i32(o == 25511512) | base.B2i32(o == 25511536)
	kz = base.B2i32(o == 25511608)
	if ky|(kz|base.B2i32(o == 25511560)|(base.B2i32(o == 25511672)|base.B2i32(o == 25511648))) != 0 {
		goto gZ
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	if sJ&48 == 0 {
		goto g0
	}
g1:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if sL&2 != 0 {
		goto g2
	}
	sM = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	kA = sN
g3:
	if kA != 0 {
		goto aJ
	}
g2:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if sO&2 == 0 {
		eZ = s
		goto aI
	}
	sP = *(*int32)(unsafe.Add(a, uint32(s+56)))
	kB = *(*int32)(unsafe.Add(a, uint32(sP)+840))
	if kB != 0 {
		goto g4
	}
	kC = s
g5:
	eZ = kC
	goto aI
gZ:
	sI = *(*int32)(unsafe.Add(a, uint32(s+16)))
	kA = sI
	goto g3
g0:
	sK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if sK == 25500332 {
		goto aJ
	}
	goto g1
g4:
	kC = kB
	goto g5
gY:
	sQ = *(*int32)(unsafe.Add(a, uint32(s+16)))
	s = sQ
	goto x
aK:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if sU&2 != 0 {
		s = 0
		goto x
	}
	sV = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+72))
	s = sW
	goto x
bu:
	s7 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	kF = s7
	goto bv
bw:
	s8 = *(*int32)(unsafe.Add(a, uint32(e0)+792))
	*(*int32)(unsafe.Add(a, uint32(e0)+792)) = s8 - 1
	goto bx
bC:
	t7 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l5))) = t7
	tf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	tg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(tf))) = tg
	l = i
	B = aD
	goto y
by:
	kG = base.I32_wrap_i64(cy)
	goto bz
bB:
	m.StepsLeft = b - 1
	Fn11038(m, l1, 80, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto Z
aL:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l1 + 12
	tK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = tK
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	switch aE {
	case 0:
		goto g6
	case 1:
		goto g7
	default:
	}
	tO = *(*int32)(unsafe.Add(a, uint32(t)+32))
	e7 = tO
aM:
	tP = *(*int32)(unsafe.Add(a, uint32(e7)))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	cw = *(*int32)(unsafe.Add(a, uint32(tQ)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(cw)+792))
	*(*int32)(unsafe.Add(a, uint32(cw)+792)) = tR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cw
	tS = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = tS
	m.StepsLeft = b - 1
	e8 = Fn6613(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e6
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = e8
	if e6 != 0 {
		goto g8
	}
	kS = 0
g9:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = kS
	if e9 != 0 {
		goto ha
	}
hb:
	if e8 == 0 {
		goto aN
	}
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(e8+52))))
	if t8<<32 == -523986010112 {
		goto aN
	}
	tV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	tW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tW
	p = l
	q = B
	goto a
bM:
	tz = *(*int32)(unsafe.Add(a, uint32(t)+24))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(tz)+40)))
	if tA&4 == 0 {
		p = l
		q = B
		goto a
	}
	tB = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ai = tB
	goto aa
bL:
	cu = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if cu&2 != 0 {
		p = l
		q = B
		goto a
	}
	kH = cu & 3
	if 2 <= uint32(kH) {
		goto hc
	}
	e2 = cu & -4
	to = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e2)))))
	if to&1 != 0 {
		goto hd
	}
	cv = e2
he:
	tq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)))))
	if tq&1 != 0 {
		goto hf
	}
	kI = cv
hg:
	ts = *(*int32)(unsafe.Add(a, uint32(kI+32)))
	kJ = ts
hh:
	e3 = kJ
hi:
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+48))
	if e4 != 0 {
		goto hj
	}
hk:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	if kH == 3 {
		goto hl
	}
	e1 = cu & -4
	tl = 0
	tm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e1)))))
	if tm&1 == tl {
		kJ = e1
		goto hh
	}
	tn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e1)))))
	e3 = tn & -8
	goto hi
hd:
	tp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e2)))))
	cv = tp & -8
	goto he
hf:
	tr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)))))
	kI = tr & -8
	goto hg
hm:
	if tx == 14 {
		p = l
		q = B
		goto a
	}
	ty = *(*int32)(unsafe.Add(a, uint32(t)+60))
	ai = ty & -4
	goto aa
hn:
	kL = e4 + 8
	if kL != 0 {
		goto ho
	}
	e5 = 4
hp:
	if e5 != 0 {
		goto hq
	}
	kM = 4
hr:
	tw = *(*int32)(unsafe.Add(a, uint32(kK<<2+kM)))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(tw&-8)+4)))
	goto hm
hj:
	tt = *(*int32)(unsafe.Add(a, uint32(e3)+52))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(tu)+20))
	tv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if uint32(kK) < uint32(tv) {
		goto hn
	}
	goto hk
ho:
	e5 = kL
	goto hp
hq:
	kM = e5
	goto hr
bN:
	tC = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(tC)+41)))
	if tD&128 != 0 {
		goto aL
	}
	p = l
	q = B
	goto a
hs:
	if int32(uint32(tJ)>>7) == 0 {
		p = l
		q = B
		goto a
	}
	goto aL
ht:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	kO = *(*int32)(unsafe.Add(a, uint32(ai&-1048576)+4))
	le = *(*int64)(unsafe.Add(a, uint32(ai+48)))
	if le&-4294967296 == -489626271744 {
		goto hv
	}
	kP = 0
hw:
	m.StepsLeft = b - 1
	Fn5688(m, bd+4, kO, kP)
	a = m.M
	b = m.StepsLeft
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+12)))
	if tG == 0 {
		goto hu
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kO)+376))
	tH = *(*int32)(unsafe.Add(a, uint32(kR)+84))
	if uint32(tH) <= uint32(kQ) {
		goto ht
	}
	tI = *(*int32)(unsafe.Add(a, uint32(kR)+88))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(tI+kQ*36)+1)))
	m.G0 = bd + 16
	goto hs
hv:
	kP = base.I32_wrap_i64(le)
	goto hw
g7:
	tN = *(*int32)(unsafe.Add(a, uint32(t)+60))
	e7 = tN & -4
	goto aM
g6:
	tL = *(*int32)(unsafe.Add(a, uint32(t)+44))
	tM = *(*int32)(unsafe.Add(a, uint32(tL-16)))
	e7 = tM
	goto aM
g8:
	tT = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	kS = tT
	goto g9
ha:
	tU = *(*int32)(unsafe.Add(a, uint32(e9)+792))
	*(*int32)(unsafe.Add(a, uint32(e9)+792)) = tU - 1
	goto hb
aN:
	kT = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 505, kT, 1)
	a = m.M
	b = m.StepsLeft
	tX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	tY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tY
	p = l
	q = kT
	goto a
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, iB, c, X, iC, p, iD, dy, bX, iE, iF, iG, iH, iI, L, dz int32
	var dA, iJ, dB, dC, dD, iK, iL, bY, dE, iM, Y, dF, dG, dH, aH, aI int32
	var iN, iO, aJ, bZ, dI, dJ, iP, iQ, iR, b0, iS, al, dK, dL, iT, iU int32
	var dM, dN, am, b1, iV, dO, iW, iX, iY, iZ, i0, an, i1, dP, i2, dQ int32
	var i3, dR, u, dS, b2, dT, ao, i4, i5, dU, b3, dV, dW, dX, aK, aL int32
	var s, i6, b4, i7, dY, b5, i8, i9, k, dZ, d0, d1, d2, ja, jb, jc int32
	var b6, jd, b7, je, jf, jg, jh, ji, aM, jj, jk, jl, jm, jn, aN, jo int32
	var d3, aO, d4, d5, jp, d6, d7, d8, jq, d9, ea, jr, eb, ec, js, ed int32
	var ee, jt, ef, eg, eh, ju, jv, ei, ej, ek, jw, jx, b8, ap, el, jy int32
	var em, en, jz, jA, eo, aq, b9, ep, ca, jB, cb, jC, jD, l, eq, er int32
	var es, et, jE, jF, jG, cc, jH, cd, jI, jJ, jK, jL, jM, aP, jN, jO int32
	var jP, jQ, jR, aQ, jS, eu, aR, ce, aS, ev, ew, ex, jT, ey, ez, jU int32
	var jV, eA, eB, jW, jX, jY, jZ, eC, j0, j1, j2, D, j3, e, eD, eE int32
	var cf, j4, j5, n, eF, eG, eH, E, eI, j6, j7, j8, cg, j9, ch, ka int32
	var kb, kc, kd, ke, aT, kf, kg, kh, ki, kj, aU, kk, eJ, aV, kl, eK int32
	var km, kn, ko, kp, kq, kr, eL, ks, eM, ci, f, o, aW, aX, kt, F int32
	var ku, eN, kv, kw, eO, kx, eP, ky, eQ, kz, eR, kA, eS, eT, cj, kB int32
	var kC, eU, kD, eV, eW, eX, eY, eZ, aY, kE, e0, kF, kG, e1, kH, e2 int32
	var kI, kJ, Z, kK, ck, e3, cl, kL, e4, cm, aZ, kM, kN, cn, e5, co int32
	var kO, e6, cp, kP, kQ, kR, kS, e7, kT, z, d, aa, cq, ab, w, kU int32
	var kV, kW, kX, e8, cr, kY, kZ, k0, k1, cs, k2, k3, ct, k4, e9, fa int32
	var k5, cu, k6, k7, cv, k8, fb, fc, a0, ac, k9, la, a1, cw, lb, lc int32
	var ld, le, lf, lg, lh, fd, li, fe, ff, fg, fh, lj, lk, fi, ll, fj int32
	var lm, ln, fk, fl, lo, lp, lq, lr, ls, lt, lu, fm, cx, lv, fn, lw int32
	var fo, G, ad, N, v, ar, lx, as, ly, at, lz, a2, lA, a3, fp, a4 int32
	var cy, fq, fr, a5, cz, lB, cA, a6, cB, cC, O, a7, fs, lC, lD, ft int32
	var cD, fu, fv, fw, fx, fy, lE, lF, fz, fA, cE, lG, fB, au, lH, x int32
	var fC, lI, lJ, lK, lL, lM, lN, lO, fD, lP, lQ, lR, cF, lS, lT, lU int32
	var lV, cG, lW, fE, lX, lY, P, fF, lZ, l3, l4, fG, l5, fH, l6, l7 int32
	var l8, a8, fI, cH, l9, av, cI, ma, fJ, mb, mc, md, me, mf, mg, mh int32
	var mi, mj, fK, mk, cJ, ml, mm, mn, cK, a9, fL, mo, mp, mq, mr, ms int32
	var mt, mu, mv, mw, fM, mx, my, Q, fN, mz, mA, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, fO, mK, mL, ae, fP, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, fQ, mX, mY, af, fR, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, fS, na, nb, R, cL, nc, cM, ba, nd, aw, fT, cN int32
	var fU, fV, fW, fX, fY, ne, fZ, f0, f1, f2, cO, cP, f3, f4, nf, f5 int32
	var f6, cQ, f7, ng, nh, ni, nj, nk, nl, f8, f9, ga, gb, cR, nm, cS int32
	var ax, cT, nn, cU, cV, no, ay, gc, cW, gd, ge, gf, gg, gh, np, gi int32
	var gj, gk, gl, cX, cY, gm, gn, nq, gp, gq, cZ, gr, nr, ns, nt, nu int32
	var nv, gs, gt, gu, gv, c0, nw, c1, nx, ny, nz, gw, nA, az, nB, gx int32
	var nC, nD, nE, nF, bb, nG, nH, gy, nI, nJ, nK, gz, nL, nM, bc, gA int32
	var nN, gB, gC, nO, nP, gD, nQ, q, gE, gF, bd, nR, nS, nT, gG, be int32
	var nU, nV, nW, nX, gH, bf, nY, nZ, n0, gI, bg, n1, n2, n3, n4, n5 int32
	var n6, gJ, bh, n7, n8, n9, gK, bi, oa, ob, oc, od, oe, of, og, oh int32
	var ag, gL, bj, oi, oj, ok, gM, bk, ol, om, on, oo, op, gN, oq, g int32
	var gO, or, c2, gP, gQ, os, c3, gR, ot, gS, ou, gT, gU, ov, ow, c4 int32
	var bl, bm, ox, oy, bn, c5, c6, c7, oz, oA, ah, gV, gW, oB, gX, gY int32
	var c8, gZ, g0, aA, oC, oD, c9, g1, g2, oE, oF, da, g3, g4, oG, g5 int32
	var g6, oH, g7, oI, oJ, db, g8, g9, oK, oL, oM, S, oN, bo, oO, oP int32
	var bp, oQ, A, oR, ha, bq, oS, oT, oU, hb, br, oV, oW, oX, oY, oZ int32
	var o0, o1, aB, o2, hc, o3, o4, hd, o5, he, o6, hf, o7, o8, hg, o9 int32
	var hh, hi, pa, pb, hj, hk, pc, pd, dc, dd, hl, pe, hm, hn, pf, de int32
	var H, pg, ph, pi, ho, pj, hp, hq, B, df, dg, aC, T, pk, bs, hr int32
	var U, pl, h, pm, dh, bt, hs, ht, hu, hv, hw, hx, hy, bu, bv, bw int32
	var bx, by, pn, po, pp, pq, pr, hz, ps, ai, hA, pt, pu, pv, pw, hB int32
	var px, py, pz, hC, pA, di, bz, pB, pC, I, pD, J, hD, bA, dj, hE int32
	var pE, pF, aD, pG, j, pH, dk, pI, pJ, pK, pL, hF, bB, hG, pM, hH int32
	var hI, hJ, pN, pO, pP, hK, pQ, aj, pR, hL, hM, hN, pS, pT, hO, bC int32
	var dl, pU, pV, pW, pX, r, pY, bD, dm, pZ, p0, p1, dn, p2, p3, hP int32
	var hQ, hR, p4, hS, p5, bE, p6, p7, p8, p9, qa, hT, hU, qb, hV, qc int32
	var do, dp, hW, qd, qe, bF, hX, V, qf, i, qg, dq, bG, hY, hZ, h0 int32
	var h1, h2, h3, h4, bH, bI, bJ, bK, bL, qh, qi, qj, qk, ql, h5, qm int32
	var ak, h6, qn, qo, qp, qq, h7, qr, qs, qt, h8, qu, dr, bM, h9, qv int32
	var qw, qx, qy, qz, y, qA, ia, bN, qB, qC, qD, ib, bO, qE, qF, qG int32
	var qH, qI, qJ, qK, ic, id, bP, qL, qM, qN, ie, bQ, qO, qP, qQ, qR int32
	var qS, K, ig, bR, qT, qU, qV, ih, bS, qW, qX, qY, qZ, q0, q1, q2 int32
	var W, ii, C, ij, bT, q3, q4, q5, ik, bU, q6, q7, q8, q9, ra, rb int32
	var rc, il, ds, im, rd, in, re, rf, io, rg, rh, ip, iq, ri, rj, ir int32
	var is, it, bV, rk, iu, rl, rm, iv, iw, rn, dt, ro, rp, aE, rq, rr int32
	var aF, du, dv, rs, bW, rt int32
	var t, dw, ix, ru, rv, rw, rx, ry, rz, rA, rB, dx, iy, rC, iz, iA int64
	var rD int64
	_ = lB
	aG = 0
	iB = m.G0
	c = iB - 528
	m.G0 = c
	X = l0 + 628
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	p = *(*int32)(unsafe.Add(a, uint32(X+iC<<5)))
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(iD)+8))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(dy)+33)))
	iE = bX | 64
	*(*uint16)(unsafe.Add(a, uint32(dy)+33)) = uint16(iE)
	iF = *(*int32)(unsafe.Add(a, uint32(l0)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	m.StepsLeft = b - 1
	iH = m.T0[iG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+20)))
	if iI == 1 {
		goto aG
	}
	L = l0 + 936
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dz != 0 {
		goto aH
	}
	dD = 0
	m.StepsLeft = b - 1
	iK = Fn3341(m, L, c+447, dD)
	a = m.M
	b = m.StepsLeft
	if iK == dD {
		aF = aG
		goto k
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	bY = iL
aI:
	if uint32((bY-56)&255) < 16 {
		goto K
	}
	dE = bY & 255
	if uint32(dE-73) < 6 {
		goto K
	}
	if dE != 17 {
		goto aJ
	}
K:
	iM = m.G0
	Y = iM - 32
	m.G0 = Y
	dF = l0 + 624
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = dG << 5
	aH = dF + dH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if uint32((aI-17)&255) <= 1 {
		goto aK
	}
	m.StepsLeft = b - 1
	iU = Fn3364(m, aI&255)
	a = m.M
	b = m.StepsLeft
	dM = aI
	dN = dH
	am = iU
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+dN+628)))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(iV)+8))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+5)))
	if iW&1 == 0 {
		goto aM
	}
aN:
	if am == 536871040 {
		goto aO
	}
	if am != 536870925 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 8432773
	m.StepsLeft = b - 1
	iY = Fn2688(m, l0, b1, 171, Y)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		goto v
	}
	an = 536870925
w:
	m.G0 = Y + 32
	if an == 0 {
		goto aP
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u = an
	dS = i1
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = b2 + 16
	ao = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+33)))
	if i5&32 != 0 {
		goto aR
	}
	if ao == 0 {
		goto aS
	}
	b3 = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	dW = base.B2i32(dV == 14)
	if dV == 14 {
		aK = ao
		aL = dW
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if dX != 0 {
		b3 = dX
		goto aT
	}
	aK = ao
	aL = dW
x:
	t = *(*int64)(unsafe.Add(a, uint32(X+dS<<5)))
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = dT
	*(*int32)(unsafe.Add(a, uint32(dT))) = c + 428
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = s
	i6 = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+436)) = uint8(i6)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = b4 + 16
	i7 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = i7
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(dY)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = c + 384
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i9)+80))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+36))
	d1 = d0 + dY
	*(*int32)(unsafe.Add(a, uint32(dZ)+36)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = b5 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = i8
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = d0
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = k
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d1 == s {
		goto aU
	}
	jb = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if b6 == 0 {
		goto aV
	}
	jn = *(*int32)(unsafe.Add(a, uint32(k)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(jn+b6<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = b6 - 1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+392)))
	if jo == 0 {
		goto M
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if d3 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
M:
	base.MemoryFill(m, aN, int32(0), int32(393))
	aO = aN
N:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aO
	if aO == 0 {
		C = s
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d4 != 0 {
		goto aW
	}
	d7 = c + 208
	d8 = 0
	m.StepsLeft = b - 1
	jq = Fn3341(m, L, d7, d8)
	a = m.M
	b = m.StepsLeft
	if jq == d8 {
		C = s
		goto c
	}
	d9 = d7
aX:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if ea != 54 {
		goto aY
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ed != 0 {
		goto aZ
	}
	eh = 0
	m.StepsLeft = b - 1
	ju = Fn3341(m, L, c+447, eh)
	a = m.M
	b = m.StepsLeft
	if ju == eh {
		C = s
		goto c
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	ei = jv
a0:
	ej = 1
	ek = 0
	m.StepsLeft = b - 1
	jw = Fn2811(m, l0, l1, ej, ei&255, ek)
	a = m.M
	b = m.StepsLeft
	if jw == ek {
		C = s
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b8 = jx
	ap = ej
a1:
	if b8 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	jz = Fn3341(m, L, c+208, 2)
	a = m.M
	b = m.StepsLeft
	if jz == 0 {
		C = s
		goto c
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	eo = jA
a3:
	if eo&255 != 13 {
		goto a4
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aq
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = 34359738368
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(b9)
	ep = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ep
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ca + 16
	jB = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = jB
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	*(*int32)(unsafe.Add(a, uint32(cb)+20)) = c + 164
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(jD)+80))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+36))
	es = er + b9
	*(*int32)(unsafe.Add(a, uint32(eq)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cb + 20
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = jC
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l
	et = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if es == aq {
		goto a5
	}
	jF = *(*int32)(unsafe.Add(a, uint32(et)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if cc == 0 {
		goto a6
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l)+140))
	aQ = *(*int32)(unsafe.Add(a, uint32(jR+cc<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = cc - 1
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+392)))
	if jS == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if eu == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, eu)
	a = m.M
	b = m.StepsLeft
O:
	base.MemoryFill(m, aQ, int32(0), int32(393))
	aR = aQ
P:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aR
	if aR == 0 {
		goto a
	}
	if ea == 54 {
		goto a7
	}
	ce = 9
a8:
	aS = l0 + 624
	ev = l0 + 756
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ew != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	jU = Fn3341(m, L, c+527, 2)
	a = m.M
	b = m.StepsLeft
	if jU == 0 {
		goto a
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+527)))
	eA = jV
ba:
	eB = eA & 255
	switch eB - 2 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto y
	case 12:
		goto bb
	default:
	}
	if eB == 67 {
		goto bc
	}
y:
	pe = *(*int32)(unsafe.Add(a, uint32(ev)))
	hm = 1
	hn = pe + hm
	*(*int32)(unsafe.Add(a, uint32(ev))) = hn
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (pf - hm) & 3
	de = hn
	H = 0
Q:
	if de != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	ph = Fn3341(m, L, c+468, 2)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ho = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pi + ho
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hp = (pj - ho) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hp
	hq = hp
be:
	B = *(*int32)(unsafe.Add(a, uint32(l0+628+(hq<<5+32)&96)))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = df
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(df)
	m.StepsLeft = b - 1
	dg = Fn2812(m, l0, l1, 2, c+468, c+516, c+520)
	a = m.M
	b = m.StepsLeft
	if dg == df {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+516))
	if uint32(aC-11) <= 1 {
		goto bf
	}
	if uint32(aC-9) <= 4294967289 {
		goto bg
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if H == 0 {
		goto bh
	}
	if I != 536871282 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 186, 0)
	a = m.M
	b = m.StepsLeft
a:
	K = c + 164
	ig = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ig != 0 {
		goto bi
	}
bj:
	ih = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ih != 0 {
		goto bk
	}
bl:
	qZ = *(*int32)(unsafe.Add(a, uint32(K)))
	q0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q2
	W = 0
h:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if ii == ep {
		C = W
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ii)
	a = m.M
	b = m.StepsLeft
	C = W
c:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if ij != 0 {
		goto bm
	}
bn:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if ik != 0 {
		goto bo
	}
bp:
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+388))
	*(*int32)(unsafe.Add(a, uint32(q9))) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(c)+416))
	rc = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rc
	if C == 0 {
		goto S
	}
	il = 0
	if l2|base.B2i32(u == il) == il {
		goto bq
	}
br:
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	io = *(*int32)(unsafe.Add(a, uint32(rf)+8))
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(io)+33)))
	rh = rg&65471 | bX&64
	*(*uint16)(unsafe.Add(a, uint32(io)+33)) = uint16(rh)
	if aL != 0 {
		goto bs
	}
	ip = 1
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+40)))
	if ri != ip {
		aE = ip
		goto m
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = rj
	ir = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ir
	m.StepsLeft = b - 1
	is = Fn3152(m, iq, c+208)
	a = m.M
	b = m.StepsLeft
	it = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+212))
	rk = *(*int32)(unsafe.Add(a, uint32(c)+216))
	iu = is & base.B2i32(rk != it)
	if iu != 0 {
		goto bt
	}
	iv = it
	iw = bX
bu:
	if bV != ir {
		goto bv
	}
bw:
	if iu == 0 {
		aE = is
		goto m
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dt = Fn3183(m, rn+240, iv)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	m.StepsLeft = b - 1
	Fn2623(m, l0, iw, 229, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
S:
	aE = 0
m:
	rq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	rr = *(*int32)(unsafe.Add(a, uint32(c)+432))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	aF = aE
k:
	m.G0 = c + 528
	m.StepsLeft = b
	return aF
z:
	rs = m.G0
	bW = rs - 16
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bW))) = du
	m.StepsLeft = b - 1
	rt = Fn10873(m, 8584077, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = rt
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 281, 0, 1)
	a = m.M
	b = m.StepsLeft
	aF = aG
	goto k
aH:
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dz - dA
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dB = (iJ + dA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dB<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(dC)
	bY = dC
	goto aI
aJ:
	if l2 == 0 {
		goto by
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i2 + dQ
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dR = (i3 - dQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dR
	u = aG
	dS = dR
	goto aQ
bz:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, dJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	iN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if aJ&-268435456 == 268435456 {
		goto bA
	}
	b0 = aJ & -268238848
	if b0 != 537001984 {
		goto bB
	}
	al = 2
n:
	if al != iO-iN {
		goto bC
	}
	dK = aI
bD:
	dL = dG << 5
	iT = *(*int32)(unsafe.Add(a, uint32(dF+dL)+16))
	dM = dK
	dN = dL
	am = iT
	goto aL
bA:
	bZ = aJ & 268435455
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+276))
	if uint32(dJ) <= uint32(bZ) {
		goto bz
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dI)+272))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+bZ<<2)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	al = iR
	goto n
bE:
	al = 3
	goto n
bB:
	if b0 == 536936448 {
		al = 1
		goto n
	}
	if b0 != 536870912 {
		goto bE
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aJ&65535*12)+uint32(_consts[152])))
	al = iS
	goto n
bC:
	dK = 126
	goto bD
v:
	an = 0
	goto w
aO:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 8482065
	m.StepsLeft = b - 1
	i0 = Fn2688(m, l0, b1, 171, Y+16)
	a = m.M
	b = m.StepsLeft
	if i0 != 0 {
		an = 536871040
		goto w
	}
	goto v
L:
	m.StepsLeft = b - 1
	iZ = Fn2679(m, l0, am, b1, l1, dM&255)
	a = m.M
	b = m.StepsLeft
	if iZ == 0 {
		goto v
	}
	an = am
	goto w
aM:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(dO)+33)))
	if iX&64 == 0 {
		goto L
	}
	goto aN
aP:
	aF = 0
	goto k
by:
	dP = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 299, dP, 1)
	a = m.M
	b = m.StepsLeft
	aF = dP
	goto k
aR:
	aK = ao
	aL = 1
	goto x
aS:
	dU = 0
	aK = dU
	aL = dU
	goto x
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, ja, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	C = s
	goto c
aV:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = jd + 1
	je = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(je) < uint32(b7) {
		goto bF
	}
bG:
	jg = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if uint32(jg) < uint32(b7) {
		goto bH
	}
bI:
	m.StepsLeft = b - 1
	aM = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		base.MemoryFill(m, aM, int32(0), int32(400))
		jj = *(*int32)(unsafe.Add(a, uint32(k)))
		jk = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(jj+jk<<2))) = aM
		jl = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = jl + 1
		aO = aM
		goto N
	}
T:
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(jc)+73)) = uint8(jm)
	aO = 0
	goto N
bF:
	m.StepsLeft = b - 1
	jf = Fn2953(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		goto T
	}
	goto bG
bH:
	jh = *(*int32)(unsafe.Add(a, uint32(k)+144))
	m.StepsLeft = b - 1
	ji = Fn2953(m, k+140, b7-jh)
	a = m.M
	b = m.StepsLeft
	if ji == 0 {
		goto T
	}
	goto bI
aW:
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d4 - d5
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d6 = (jp + d5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d6
	d9 = l0 + d6<<5 + 624
	goto aX
aY:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eb = 1
	ec = jr + eb
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ec
	js = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (js - eb) & 3
	b8 = ec
	ap = aG
	goto a1
aZ:
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ed - ee
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ef = (jt + ee) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ef<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(eg)
	ei = eg
	goto a0
a2:
	el = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b8 - el
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	em = (jy + el) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = em
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0+em<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(en)
	eo = en
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 199, 0, 1)
	a = m.M
	b = m.StepsLeft
	C = s
	goto c
a5:
	jE = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, jE, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	goto a
a6:
	jH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = jH + 1
	jI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(jI) < uint32(cd) {
		goto bJ
	}
bK:
	jK = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if uint32(jK) < uint32(cd) {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	aP = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		base.MemoryFill(m, aP, int32(0), int32(400))
		jN = *(*int32)(unsafe.Add(a, uint32(l)))
		jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(jN+jO<<2))) = aP
		jP = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = jP + 1
		aR = aP
		goto P
	}
U:
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(jG)+73)) = uint8(jQ)
	aR = 0
	goto P
bJ:
	m.StepsLeft = b - 1
	jJ = Fn2953(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if jJ == 0 {
		goto U
	}
	goto bK
bL:
	jL = *(*int32)(unsafe.Add(a, uint32(l)+144))
	m.StepsLeft = b - 1
	jM = Fn2953(m, l+140, cd-jL)
	a = m.M
	b = m.StepsLeft
	if jM == 0 {
		goto U
	}
	goto bM
a7:
	ce = 10
	goto a8
bN:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ex = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ew - ex
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ey = (jT + ex) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ey
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aS+ey<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+527)) = uint8(ez)
	eA = ez
	goto ba
V:
	dj = J - 3
	switch dj {
	case 0, 1:
		goto bP
	default:
	case 6, 7:
		bC = u
		goto A
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+pS<<5))))
	if pT != 12 {
		goto bQ
	}
	hO = 0
bR:
	bC = hO
A:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+500)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(c)+468)) = uint8(dl)
	if hD == dl {
		do = B
		goto W
	}
	pU = *(*int32)(unsafe.Add(a, uint32(l0)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	m.StepsLeft = b - 1
	pW = m.T0[pV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW)+20)))
	if pX != 0 {
		do = p
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = l0
	r = c + 468
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if pY != 0 {
		goto bS
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+464)))
	dm = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(r))) = dm + 20
	pZ = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = pZ
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = r
	p0 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+80))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p3
	hP = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+36))
	hR = 1
	*(*int32)(unsafe.Add(a, uint32(hP)+36)) = hQ + hR
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = dn
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = hQ
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if p4 == 0 {
		goto bO
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p5 = m.G0
	bE = p5 - 16
	m.G0 = bE
	p6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if p6 == -1 {
		goto bT
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	m.StepsLeft = b - 1
	hT = Fn2640(m, p8, qa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = hT
	hU = base.B2i32(hT != 0)
bU:
	m.G0 = bE + 16
	if hU == 0 {
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iz = *(*int64)(unsafe.Add(a, uint32(X+qb<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = iz
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = iz
	hV = 0
	m.StepsLeft = b - 1
	qc = Fn2806(m, l0, 536871016, 4, c - -64, hV)
	a = m.M
	b = m.StepsLeft
	if qc == hV {
		goto d
	}
	do = p
W:
	if 8 <= uint32(dj) {
		goto bN
	}
	dp = 0
	hW = base.B2i32(J == 6) | base.B2i32(J == 8)
	m.StepsLeft = b - 1
	qd = Fn2807(m, l0, 10, do, dp, hW, bC, base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272))>>(uint(base.I64_extend_i32_u(dj<<3))%64)))&15, hW, base.B2i32(uint32(J-7) < 2), dp)
	a = m.M
	b = m.StepsLeft
	if qd == dp {
		goto d
	}
	if dg != 20 {
		goto B
	}
	if I == 536871105 {
		goto bV
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iA = *(*int64)(unsafe.Add(a, uint32(X+qe<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = iA
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iA
	if H != 0 {
		goto bW
	}
	bF = 1
bX:
	hX = c + 56
	V = 0
	qf = m.G0
	i = qf - 80
	m.G0 = i
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(qg)+20))
	m.StepsLeft = b - 1
	Fn2725(m, i+32, dq, I)
	a = m.M
	b = m.StepsLeft
	bG = 17
	switch J - 3 {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2, 3, 4, 5:
		goto b0
	default:
	case 8:
		bH = 1
		bI = V
		bJ = V
		bK = bG
		bL = V
		goto o
	case 9:
		goto b1
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
R:
	J = aC
	hD = 0
	bA = I
	goto V
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	goto a
bc:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hg != 0 {
		goto b3
	}
	hi = 0
	m.StepsLeft = b - 1
	pa = Fn3341(m, L, c+527, hi)
	a = m.M
	b = m.StepsLeft
	if pa == hi {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hj = 1
	hk = pb + hj
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hk
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (pc - hj) & 3
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+527)))
	dc = hk
	dd = pd
b4:
	hl = 1
	switch dd - 2 {
	case 0, 12, 13:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		de = dc
		H = hl
		goto Q
	case 11:
		goto b2
	default:
	}
	if dd != 110 {
		de = dc
		H = hl
		goto Q
	}
	goto y
bb:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if jW != 0-jX {
		goto b5
	}
b6:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if jZ != 0 {
		goto b7
	}
b8:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j2 = *(*int32)(unsafe.Add(a, uint32(X+j1<<5)+4))
	D = c + 208
	j3 = m.G0
	e = j3 - 336
	m.G0 = e
	eD = c + 428
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if eE == 0 {
		goto b9
	}
	g = eE
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j2
	gO = 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if or&gO != 0 {
		goto cb
	}
cc:
	gR = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ot = *(*int32)(unsafe.Add(a, uint32(D)))
	gS = gR + ot
	ou = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gT = ou | gR
	if gS|gT == 0 {
		S = gO
		goto f
	}
	gU = base.B2i32(gT != 0)
	if ap|gU != 0 {
		goto p
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(g)+88)))
	if ov&1 == 0 {
		goto p
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(D)+28)))
	if ow&1 == 0 {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if c4 == 0 {
		goto p
	}
	if 268435455 < uint32(c4) {
		goto X
	}
	bl = c4 << 4
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	if uint32(ox) < uint32(bl) {
		goto cd
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto Y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	c6 = (0-c5)&7 + c5
	c7 = c6 + bl
	oz = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if base.B2i32(uint32(oz) < uint32(c7))|base.B2i32(uint32(c7) < uint32(c5)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = c7
	if c6 != 0 {
		ah = c6
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	oA = Fn2611(m, bm, bl)
	a = m.M
	b = m.StepsLeft
	ah = oA
Z:
	if ah == 0 {
		goto X
	}
	gV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if gV != 0 {
		goto ce
	}
	c8 = 0
	dx = base.I64_extend_i32_u(ah) << 32
aa:
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = dx
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g0 = gZ | 2097152
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = c8 | gS<<2
	aA = 1
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if oC&aA == 0 {
		goto cf
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if oD&2 == 0 {
		goto ab
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+100))
	if uint32(g2) <= uint32(c9) {
		goto cg
	}
	oE = *(*int32)(unsafe.Add(a, uint32(g1)+96))
	*(*int32)(unsafe.Add(a, uint32(oE+c9*36))) = g0
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if oF&2 == 0 {
		goto ab
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+64))
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+100))
	if uint32(g4) <= uint32(da) {
		du = da
		dv = g4
		goto z
	}
	oG = *(*int32)(unsafe.Add(a, uint32(g3)+96))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	g6 = base.I32_rotr(g5&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(oG+da*36)+28)) = g6<<5&1073741824 | g6<<7 | int32(uint32(g5)>>2)
ab:
	oH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g7 = oH | 131072
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g7
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	if oI&256 == 0 {
		S = aA
		goto f
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if oJ&2 == 0 {
		S = aA
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+64))
	g8 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+100))
	if uint32(g9) <= uint32(db) {
		goto ch
	}
	oK = *(*int32)(unsafe.Add(a, uint32(g8)+96))
	*(*int32)(unsafe.Add(a, uint32(oK+db*36))) = g7
	S = aA
f:
	m.G0 = e + 336
	if S == 0 {
		goto a
	}
	A = c + 164
	m.StepsLeft = b - 1
	oR = Fn2633(m, l0, A)
	a = m.M
	b = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ha != 0 {
		goto ci
	}
cj:
	hb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if hb != 0 {
		goto ck
	}
cl:
	oY = *(*int32)(unsafe.Add(a, uint32(A)))
	oZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(oY))) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o1
	aB = 0
	if oR == aB {
		W = aB
		goto h
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if o2 != 0 {
		goto cm
	}
cn:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if o4 != 0 {
		goto co
	}
cp:
	if u != 0 {
		goto cq
	}
cr:
	m.StepsLeft = b - 1
	o8 = Fn2633(m, l0, c+384)
	a = m.M
	b = m.StepsLeft
	W = o8
	goto h
b5:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = t
	m.StepsLeft = b - 1
	jY = Fn2806(m, l0, 536871018, 18, c+104, 1)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		goto a
	}
	goto b6
b7:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = t
	eC = 0
	m.StepsLeft = b - 1
	j0 = Fn2806(m, l0, 536871014, 18, c+96, eC)
	a = m.M
	b = m.StepsLeft
	if j0 == eC {
		goto a
	}
	goto b8
ch:
	du = db
	dv = g9
	goto z
cg:
	oP = m.G0
	bp = oP - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(bp))) = c9
	m.StepsLeft = b - 1
	oQ = Fn10873(m, 8584077, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = oQ
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	oN = m.G0
	bo = oN - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(bo))) = O
	m.StepsLeft = b - 1
	oO = Fn10873(m, 8584077, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = oO
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j4 = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	*(*int32)(unsafe.Add(a, uint32(cf)+20)) = e + 116
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(j5)+80))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+36))
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(eF)+36)) = eH
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = cf + 20
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = j4
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = eG
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = n
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eH == E {
		goto cu
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+144))
	if cg == 0 {
		goto cv
	}
	kj = *(*int32)(unsafe.Add(a, uint32(n)+140))
	aU = *(*int32)(unsafe.Add(a, uint32(kj+cg<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = cg - 1
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+392)))
	if kk == 0 {
		goto ac
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if eJ == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
ac:
	base.MemoryFill(m, aU, int32(0), int32(393))
	aV = aU
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = aV
	if aV == 0 {
		ag = E
		goto g
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ix = *(*int64)(unsafe.Add(a, uint32(l0+kl<<5+628)))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = ix
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = ix
	eK = 0
	m.StepsLeft = b - 1
	km = Fn2806(m, l0, 536871016, 4, e+96, eK)
	a = m.M
	b = m.StepsLeft
	if km == eK {
		ag = E
		goto g
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	m.StepsLeft = b - 1
	kp = m.T0[ko].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(kp)+20)))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = ks | 1024
	if kq != 0 {
		goto cw
	}
	eM = 291
cx:
	ci = 0
	m.StepsLeft = b - 1
	f = Fn2636(m, l0, u, eM, p, 1, ci, ci)
	a = m.M
	b = m.StepsLeft
	if f == ci {
		ag = E
		goto g
	}
	o = l0 + 16
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto cy
	}
	aX = 6
cz:
	kt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kt&-513 | ku&512
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if eN&7 == 1 {
		goto cA
	}
	eS = aX & 254
	if eS == 6 {
		goto cB
	}
	eU = eN
cC:
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	eV = 2
	eW = eU & 6
	if eW == 4 {
		goto cD
	}
	eX = 0
cE:
	if eW == 2 {
		goto cF
	}
	eY = eX
cG:
	eZ = kD&-4 | eY
	aY = eZ | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(aY)
	if aX == 7 {
		goto cH
	}
	kG = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(kG)
	if eS != 4 {
		goto cI
	}
	e1 = aY & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e1)
	kH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kH | 1048576
	if aX != 5 {
		Z = e1
		goto q
	}
	e2 = aY & 65523
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e2)
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	kJ = kI & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(kJ)
	Z = e2
q:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+33)))
	if kK&16 != 0 {
		goto cJ
	}
	ck = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	if e3 == ck {
		cm = ck
		goto ae
	}
	cl = e3
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cl+8))))
	if kL == 4 {
		goto cL
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if e4 != 0 {
		cl = e4
		goto cK
	}
	cm = ck
ae:
	aZ = cm | Z&-17
cM:
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(aZ)
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+33)))
	if kM&32 != 0 {
		goto cN
	}
	cn = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	if e5 == cn {
		cp = cn
		goto af
	}
	co = e5
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(co+8))))
	if kO == 14 {
		goto cP
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if e6 != 0 {
		co = e6
		goto cO
	}
	cp = cn
af:
	kP = cp | aZ&65503
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(kP)
cQ:
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	if kR == 0 {
		goto cR
	}
cS:
	kT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kT | 1048576
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = e + 148
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = l0 + 936
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	kU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kU
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(w)
	kV = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = kX
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = e + 280
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)+440))
	*(*int32)(unsafe.Add(a, uint32(ab)+440)) = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = e8
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if kY&4 != 0 {
		goto cT
	}
cU:
	a0 = m.G0
	ac = a0 + -64
	m.G0 = ac
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if k9 == -1 {
		goto cV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(a1)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if lb&4 != 0 {
		goto cW
	}
cX:
	lw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	fo = Fn3154(m, lw+280, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fo
	G = base.B2i32(fo != 0)
e:
	m.G0 = ac - -64
	if G == 0 {
		goto cY
	}
	ad = cq - 848
	N = *(*int32)(unsafe.Add(a, uint32(ad)+532))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(N) < uint32(v) {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn10874(m, N, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gL = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if gL != 0 {
		goto c0
	}
c1:
	gM = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if gM != 0 {
		goto c2
	}
c3:
	oo = *(*int32)(unsafe.Add(a, uint32(e)+116))
	op = *(*int32)(unsafe.Add(a, uint32(e)+120))
	*(*int32)(unsafe.Add(a, uint32(oo))) = op
	gN = 0
	if ag == gN {
		S = gN
		goto f
	}
	oq = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	g = oq
	goto ca
cu:
	j6 = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, j6, 133, e, 2)
	a = m.M
	b = m.StepsLeft
	ag = E
	goto g
cv:
	j9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = j9 + 1
	ka = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ka) < uint32(ch) {
		goto c4
	}
c5:
	kc = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if uint32(kc) < uint32(ch) {
		goto c6
	}
c7:
	m.StepsLeft = b - 1
	aT = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		base.MemoryFill(m, aT, int32(0), int32(400))
		kf = *(*int32)(unsafe.Add(a, uint32(n)))
		kg = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(kf+kg<<2))) = aT
		kh = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = kh + 1
		aV = aT
		goto ad
	}
ag:
	ki = 1
	*(*uint8)(unsafe.Add(a, uint32(j8)+73)) = uint8(ki)
	aV = 0
	goto ad
c4:
	m.StepsLeft = b - 1
	kb = Fn2953(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if kb == 0 {
		goto ag
	}
	goto c5
c6:
	kd = *(*int32)(unsafe.Add(a, uint32(n)+144))
	m.StepsLeft = b - 1
	ke = Fn2953(m, n+140, ch-kd)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		goto ag
	}
	goto c7
cw:
	eM = 51
	goto cx
cy:
	aX = 7
	goto cz
cA:
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(F)+33)))
	eO = kv&-2 | kw&1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eO)
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(F)+33)))
	eP = eO&-3 | kx&2
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eP)
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(F)+33)))
	eQ = eP&-5 | ky&4
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eQ)
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(F)+33)))
	eR = eQ&-9 | kz&8
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eR)
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+32)))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(kA)
	Z = eR
	goto q
cB:
	eT = aW + 16
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(eT)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+8)))
	if kB != 14 {
		eT = cj + 4
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = f
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	eU = kC
	goto cC
cD:
	eX = eV
	goto cE
cF:
	eY = eV
	goto cG
cH:
	kE = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(kE)
	e0 = eZ | 5
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e0)
	kF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kF | 524288
	Z = e0
	goto q
cI:
	Z = aY
	goto q
cJ:
	aZ = Z | 16
	goto cM
cL:
	cm = 16
	goto ae
cN:
	kN = aZ | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(kN)
	goto cQ
cP:
	cp = 32
	goto af
cR:
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+kS<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e7
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e7
	goto cS
b:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if gE != e+280 {
		goto c9
	}
da:
	gF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if gF != 0 {
		goto db
	}
dc:
	gG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if gG != 0 {
		goto dd
	}
de:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if nX != 0 {
		goto df
	}
dg:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if n6 != 0 {
		goto dh
	}
di:
	of = *(*int32)(unsafe.Add(a, uint32(d)))
	og = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(of))) = og
	if q != 0 {
		ag = 0
		goto g
	}
	m.StepsLeft = b - 1
	oh = Fn2633(m, l0, e+116)
	a = m.M
	b = m.StepsLeft
	ag = oh
	goto g
dj:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+68)))
	if kZ&6656 != 512 {
		goto ah
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cr)+60))
	if k0 == 0 {
		goto ah
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if k1 != 0 {
		goto dk
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cs + 20
	k2 = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k2
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = e + 172
	k3 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ct
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ct
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k4
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)+444))
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+444)) = e9 + fa
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(fa)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ct
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e9
ah:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if k5 != 0 {
		goto dj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cu + 20
	k6 = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k6
	*(*int32)(unsafe.Add(a, uint32(cu)+20)) = e + 208
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = k8
	fb = *(*int32)(unsafe.Add(a, uint32(ab)+444))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+444)) = fb + fc
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fb
	goto cU
r:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	la = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, la, 133, ac)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto e
cW:
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+68)))
	if lc&6656 != 512 {
		goto ai
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a1)+60))
	if ld == 0 {
		goto ai
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if le == 0 {
		goto r
	}
	lf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if lf == -1 {
		goto dl
	}
	lh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	fd = Fn2640(m, lh, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fd
	if fd == 0 {
		goto dm
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if li == 0 {
		goto r
	}
	fe = 0
	ff = a0 + -28
	fg = e + 172
	fh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(fh)+60))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(fh)+68)))
	if lk&6144 != 0 {
		goto dn
	}
	fi = lj
do:
	m.StepsLeft = b - 1
	Fn2725(m, ff, fg, fi)
	a = m.M
	b = m.StepsLeft
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ll == 0 {
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(fj)+60))
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(fj)+68)))
	if ln&6144 != 0 {
		goto dp
	}
	fk = lm
dq:
	fl = 0
	m.StepsLeft = b - 1
	lo = Fn2726(m, fg, d, ff, fk, 5, -1, fl)
	a = m.M
	b = m.StepsLeft
	if lo == fl {
		G = fe
		goto e
	}
ai:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if lp == 0 {
		goto r
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if lq == -1 {
		goto dr
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+68))
	lt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	m.StepsLeft = b - 1
	fm = Fn2640(m, ls, lu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fm
	cx = 0
	if fm == cx {
		G = cx
		goto e
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	fn = Fn3154(m, lv+280, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = fn
	if fn == 0 {
		G = cx
		goto e
	}
	goto cX
dl:
	lg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, lg, 133, a0+-48)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto e
dm:
	G = 0
	goto e
dn:
	fi = fe
	goto do
dp:
	fk = 0
	goto dq
dr:
	lr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, lr, 133, a0+-32)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto e
cY:
	q = 1
	goto b
aj:
	a7 = cq - 936
	fs = *(*int32)(unsafe.Add(a, uint32(a7)+96))
	if uint32(fs) <= uint32(O) {
		goto ct
	}
	lC = *(*int32)(unsafe.Add(a, uint32(a7)+616))
	lD = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	ft = *(*int32)(unsafe.Add(a, uint32(lD+O<<2)))
	m.StepsLeft = b - 1
	cD = Fn3281(m, a7+24, O, p, ft, p-ft, l0+1028)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto ds
	}
	fx = 1073741823
	if uint32(cD-fx) < 3221225472 {
		cE = fx
		goto ak
	}
	fy = 1073741823
	lE = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+52))
	fz = lF + cD
	if uint32(fy) <= uint32(fz) {
		goto dt
	}
	fA = fz
du:
	cE = fA
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = lC + O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	if ap == 0 {
		goto dv
	}
	lG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lG | 4194304
	fB = 1
	au = 536871013
	lH = m.G0
	x = lH - 32
	m.G0 = x
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+92)))
	if lI != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	Fn10874(m, a5, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	m.StepsLeft = b - 1
	Fn10874(m, a2, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.StepsLeft = b - 1
	Fn10874(m, at, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn10874(m, as, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	ar = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(ar+N<<2)))
	if uint32(lx) <= uint32(p) {
		goto dB
	}
	a3 = 0
dC:
	fp = v - 2
	if uint32(fp) <= uint32(a3) {
		goto dD
	}
	a4 = a3
	cy = fp
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 1
	fr = int32(uint32(cy-a4)>>(uint(fq)%32)) + a4
	a5 = fr + fq
	if uint32(v) <= uint32(a5) {
		goto dx
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ar+a5<<2)))
	lB = base.B2i32(uint32(p) < uint32(cz))
	if uint32(p) < uint32(cz) {
		goto dF
	}
	cA = cy
dG:
	if uint32(p) < uint32(cz) {
		goto dH
	}
	a6 = a5
dI:
	if uint32(a6) < uint32(cA) {
		a4 = a6
		cy = cA
		goto dE
	}
	cB = a6
dJ:
	*(*int32)(unsafe.Add(a, uint32(ad)+532)) = cB
	cC = cB
al:
	O = cC
	goto aj
dB:
	as = N + 1
	if uint32(v) <= uint32(as) {
		goto dA
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ar+as<<2)))
	if uint32(p) < uint32(ly) {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+532)) = as
	at = N + 2
	if uint32(v) <= uint32(at) {
		goto dz
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ar+at<<2)))
	if uint32(p) < uint32(lz) {
		cC = as
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+532)) = at
	a2 = N + 3
	if uint32(v) <= uint32(a2) {
		goto dy
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ar+a2<<2)))
	if uint32(p) < uint32(lA) {
		cC = at
		goto al
	}
	a3 = a2
	goto dC
dK:
	O = N
	goto aj
dD:
	cB = a3
	goto dJ
dF:
	cA = fr
	goto dG
dH:
	a6 = a4
	goto dI
ds:
	fu = 1073741823
	fv = cD + 1
	if uint32(fu) <= uint32(fv) {
		goto dL
	}
	fw = fv
dM:
	cE = fw
	goto ak
dL:
	fw = fu
	goto dM
dt:
	fA = fy
	goto du
am:
	*(*uint16)(unsafe.Add(a, uint32(f)+72)) = uint16(fI)
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+92)))
	if l9 == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+96)) = cH + 60
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	cI = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	if fJ&7 != 0 {
		goto an
	}
	mb = *(*int32)(unsafe.Add(a, uint32(av)+96))
	if cI != mb {
		goto an
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+460))
	me = *(*int32)(unsafe.Add(a, uint32(md)+32))
	if me == 0 {
		cK = cI
		a9 = av
		fL = fJ
		goto dN
	}
an:
	mf = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(av)+160))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mj = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = mj
	ru = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = ru
	fK = 0
	m.StepsLeft = b - 1
	mk = Fn3150(m, mi, mh, 536871021, fK, mg, mf, e+80)
	a = m.M
	b = m.StepsLeft
	if mk == fK {
		goto dO
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	ml = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	cK = ml
	a9 = cJ
	fL = mn
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	if fL&7 != 0 {
		goto ao
	}
	mo = *(*int32)(unsafe.Add(a, uint32(a9)+96))
	if cK != mo {
		goto ao
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+460))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+32))
	if mr == 0 {
		Q = a9
		goto dP
	}
ao:
	ms = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	mt = *(*int32)(unsafe.Add(a, uint32(a9)+160))
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = mw
	rv = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = rv
	fM = 0
	m.StepsLeft = b - 1
	mx = Fn3150(m, mv, mu, 536871016, fM, mt, ms, e - -64)
	a = m.M
	b = m.StepsLeft
	if mx == fM {
		goto dQ
	}
	my = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = my
dP:
	if ap == 0 {
		R = Q
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+4)))
	if mA&7 != 0 {
		goto aq
	}
	mB = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	if fN != mB {
		goto aq
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+460))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+32))
	if mE == 0 {
		ae = Q
		goto dR
	}
aq:
	mF = *(*int32)(unsafe.Add(a, uint32(fN)+24))
	mG = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mJ = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mJ
	rw = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = rw
	fO = 0
	m.StepsLeft = b - 1
	mK = Fn3150(m, mI, mH, 536871017, fO, mG, mF, e+48)
	a = m.M
	b = m.StepsLeft
	if mK == fO {
		goto dS
	}
	mL = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = mL
dR:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+4)))
	if mN&7 != 0 {
		goto ar
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ae)+96))
	if fP != mO {
		goto ar
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+460))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+32))
	if mR == 0 {
		af = ae
		goto dT
	}
ar:
	mS = *(*int32)(unsafe.Add(a, uint32(fP)+24))
	mT = *(*int32)(unsafe.Add(a, uint32(ae)+160))
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mW = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mW
	rx = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = rx
	fQ = 0
	m.StepsLeft = b - 1
	mX = Fn3150(m, mV, mU, 536871021, fQ, mT, mS, e+32)
	a = m.M
	b = m.StepsLeft
	if mX == fQ {
		goto dU
	}
	mY = *(*int32)(unsafe.Add(a, uint32(o)))
	af = mY
dT:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871013
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(af)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+4)))
	if m0&7 != 0 {
		goto as
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(af)+96))
	if fR != m1 {
		goto as
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+460))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+32))
	if m4 == 0 {
		R = af
		goto ap
	}
as:
	m5 = *(*int32)(unsafe.Add(a, uint32(fR)+24))
	m6 = *(*int32)(unsafe.Add(a, uint32(af)+160))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = m9
	ry = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ry
	fS = 0
	m.StepsLeft = b - 1
	na = Fn3150(m, m8, m7, 536871013, fS, m6, m5, e+16)
	a = m.M
	b = m.StepsLeft
	if na == fS {
		goto dV
	}
	nb = *(*int32)(unsafe.Add(a, uint32(o)))
	R = nb
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nc = m.G0
	cM = nc - 32
	m.G0 = cM
	ba = *(*int32)(unsafe.Add(a, uint32(R)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if nd == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+8)))
	cN = int32(base.Ui32(int32(2107560900)) >> (uint(fT) % 32))
	fU = *(*int32)(unsafe.Add(a, uint32(aw+cN<<2)))
	if fU == 0 {
		goto i
	}
	fV = 32 - fT
	if aw != 0 {
		goto dW
	}
	fW = 0
dX:
	fX = aw + fW<<2
	if fU&-2 == 2107560900 {
		goto dY
	}
dZ:
	fZ = -1
	f0 = int32(int64(fZ<<(uint(fV)%32)) ^ int64(fZ))
	f1 = f0 & (cN + 1)
	f2 = *(*int32)(unsafe.Add(a, uint32(aw+f1<<2)))
	if f2 == 0 {
		goto i
	}
	cO = 2
	cP = f1
	f3 = f2
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f3&-2 == 2107560900 {
		goto d1
	}
d2:
	f5 = (cO + cP) & f0
	f6 = *(*int32)(unsafe.Add(a, uint32(aw+f5<<2)))
	if f6 != 0 {
		cO = cO + 1
		cP = f5
		f3 = f6
		goto d0
	}
i:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+5)))
	if nj&16 != 0 {
		goto C
	}
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+68)))
	if nk&7 == 3 {
		goto C
	}
	cS = 1
at:
	m.G0 = cM + 32
	if cS == 0 {
		goto d3
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nn = m.G0
	cU = nn - 32
	m.G0 = cU
	cV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	no = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if no == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+8)))
	cW = int32(base.Ui32(int32(79752416)) >> (uint(gc) % 32))
	gd = *(*int32)(unsafe.Add(a, uint32(ay+cW<<2)))
	if gd == 0 {
		goto j
	}
	ge = 32 - gc
	if ay != 0 {
		goto d4
	}
	gf = 0
d5:
	gg = ay + gf<<2
	if gd&-2 == 79752416 {
		goto d6
	}
d7:
	gi = -1
	gj = int32(int64(gi<<(uint(ge)%32)) ^ int64(gi))
	gk = gj & (cW + 1)
	gl = *(*int32)(unsafe.Add(a, uint32(ay+gk<<2)))
	if gl == 0 {
		goto j
	}
	cX = 2
	cY = gk
	gm = gl
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gm&-2 == 79752416 {
		goto d9
	}
ea:
	gp = (cX + cY) & gj
	gq = *(*int32)(unsafe.Add(a, uint32(ay+gp<<2)))
	if gq != 0 {
		cX = cX + 1
		cY = gp
		gm = gq
		goto d8
	}
j:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+5)))
	if nu&16 != 0 {
		goto au
	}
	c1 = 1
av:
	m.G0 = cU + 32
	if c1 == 0 {
		goto eb
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+96))
	m.StepsLeft = b - 1
	nz = Fn2633(m, l0, ny)
	a = m.M
	b = m.StepsLeft
	if nz == 0 {
		goto ec
	}
	gw = 1
	m.StepsLeft = b - 1
	nA = Fn2817(m, l0)
	a = m.M
	b = m.StepsLeft
	if nA == 0 {
		q = gw
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(az)+164)))
	if nB != 1 {
		bb = az
		goto D
	}
	gx = *(*int32)(unsafe.Add(a, uint32(az)+8))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+4)))
	if nC&4 == 0 {
		bb = az
		goto D
	}
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(gx)+68)))
	if nD&7 != 1 {
		bb = az
		goto D
	}
	nE = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+164)) = uint8(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(o)))
	bb = nF
D:
	nG = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(z)+124))
	nI = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if gy == nI {
		goto ed
	}
	gz = gy
ee:
	nL = *(*int32)(unsafe.Add(a, uint32(z)+120))
	*(*int32)(unsafe.Add(a, uint32(nL+gz<<2))) = nH
	nM = *(*int32)(unsafe.Add(a, uint32(z)+124))
	*(*int32)(unsafe.Add(a, uint32(z)+124)) = nM + 1
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gA = 0
	nN = *(*int32)(unsafe.Add(a, uint32(o)))
	gB = *(*int32)(unsafe.Add(a, uint32(nN)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	if gC&4096 != 0 {
		goto ef
	}
	gD = gC
eg:
	if gD&2048 == 0 {
		q = gA
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = nQ | 2048
	q = gA
	goto b
dv:
	fI = 0
	goto am
eh:
	if a8 == 0 {
		q = fB
		goto b
	}
	fI = fB
	goto am
s:
	m.G0 = x + 32
	goto eh
ei:
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l7)+73)) = uint8(l8)
	a8 = 0
	goto s
ej:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(lY)+104))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if fF == lZ {
		goto ek
	}
	fG = fF
el:
	l5 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l5+fG<<2))) = au
	fH = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l6 + fH
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = au
	a8 = fH
	goto s
ax:
	a8 = 0
	goto s
E:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+92)))
	if lW == 0 {
		goto ej
	}
	fE = 0
	m.StepsLeft = b - 1
	lX = Fn2726(m, cG+60, cG, x+4, au, fE, p, fE)
	a = m.M
	b = m.StepsLeft
	if lX != 0 {
		goto aw
	}
	goto ax
dw:
	m.StepsLeft = b - 1
	Fn2725(m, x+4, fC+60, au)
	a = m.M
	b = m.StepsLeft
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if lJ == 1 {
		goto em
	}
	lL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if lL == 0 {
		goto E
	}
	lM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	if uint32(lN) < 2 {
		goto E
	}
en:
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+5)))
	if lP&1 == 0 {
		goto eo
	}
ep:
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cF = Fn3183(m, lR+240, au)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	m.StepsLeft = b - 1
	lU = Fn2693(m, l0, 214, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		goto ax
	}
er:
	lV = 1
	*(*uint8)(unsafe.Add(a, 0)) = uint8(lV)
	goto aw
em:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+29)))
	if lK != 0 {
		goto en
	}
	goto E
eo:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+33)))
	if lQ&64 == 0 {
		goto er
	}
	goto ep
eq:
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(lS)+73)) = uint8(lT)
	a8 = 0
	goto s
ek:
	m.StepsLeft = b - 1
	l3 = Fn2018(m, P)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		goto ei
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fG = l4
	goto el
dO:
	q = 1
	goto b
dQ:
	q = 1
	goto b
dS:
	q = 1
	goto b
dU:
	q = 1
	goto b
dV:
	q = 1
	goto b
es:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+92)))
	if nl == 0 {
		goto es
	}
	f8 = cM + 4
	f9 = R + 60
	ga = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, f8, f9, ga)
	a = m.M
	b = m.StepsLeft
	gb = 0
	m.StepsLeft = b - 1
	cR = Fn2726(m, f9, R, f8, ga, 3, -1, gb)
	a = m.M
	b = m.StepsLeft
	if cR == gb {
		cS = cR
		goto at
	}
	nm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = nm | 131072
	cS = cR
	goto at
dW:
	fW = int32(1) << (uint(fV) % 32)
	goto dX
ay:
	f7 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if f7 == 0 {
		goto i
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+f7<<3-8)))
	ni = *(*int32)(unsafe.Add(a, uint32(R)+160))
	if uint32(ni) <= uint32(nh) {
		goto C
	}
	goto i
dY:
	fY = fX + cN*84
	ne = *(*int32)(unsafe.Add(a, uint32(fY)))
	if ne == 536871021 {
		cQ = fY
		goto ay
	}
	goto dZ
d1:
	f4 = fX + cP*84
	nf = *(*int32)(unsafe.Add(a, uint32(f4)))
	if nf == 536871021 {
		cQ = f4
		goto ay
	}
	goto d2
d3:
	q = 1
	goto b
et:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
au:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+92)))
	if nv == 0 {
		goto et
	}
	gs = cU + 4
	gt = ax + 60
	gu = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, gs, gt, gu)
	a = m.M
	b = m.StepsLeft
	gv = 0
	m.StepsLeft = b - 1
	c0 = Fn2726(m, gt, ax, gs, gu, 3, -1, gv)
	a = m.M
	b = m.StepsLeft
	if c0 == gv {
		c1 = c0
		goto av
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = nw | 536870912
	c1 = c0
	goto av
d4:
	gf = int32(1) << (uint(ge) % 32)
	goto d5
az:
	gr = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if gr == 0 {
		goto j
	}
	nr = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(nr+gr<<3-8)))
	nt = *(*int32)(unsafe.Add(a, uint32(ax)+160))
	if uint32(nt) <= uint32(ns) {
		goto au
	}
	goto j
d6:
	gh = gg + cW*84
	np = *(*int32)(unsafe.Add(a, uint32(gh)))
	if np == 536871017 {
		cZ = gh
		goto az
	}
	goto d7
d9:
	gn = gg + cY*84
	nq = *(*int32)(unsafe.Add(a, uint32(gn)))
	if nq == 536871017 {
		cZ = gn
		goto az
	}
	goto ea
eb:
	q = 1
	goto b
ec:
	q = 1
	goto b
ed:
	m.StepsLeft = b - 1
	nJ = Fn11120(m, z+116, 8)
	a = m.M
	b = m.StepsLeft
	if nJ == 0 {
		q = gw
		goto b
	}
	nK = *(*int32)(unsafe.Add(a, uint32(z)+124))
	gz = nK
	goto ee
ef:
	nO = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = nO | 4096
	nP = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gD = nP
	goto eg
c9:
	m.StepsLeft = b - 1
	Fn1062(m, gE)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+420))
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+424))
	*(*int32)(unsafe.Add(a, uint32(nR+nS<<2))) = gF
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+424))
	*(*int32)(unsafe.Add(a, uint32(bd)+424)) = nT + 1
	goto dc
dd:
	be = *(*int32)(unsafe.Add(a, uint32(d)+100))
	nU = *(*int32)(unsafe.Add(a, uint32(be)+420))
	nV = *(*int32)(unsafe.Add(a, uint32(be)+424))
	*(*int32)(unsafe.Add(a, uint32(nU+nV<<2))) = gG
	nW = *(*int32)(unsafe.Add(a, uint32(be)+424))
	*(*int32)(unsafe.Add(a, uint32(be)+424)) = nW + 1
	goto de
df:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if gH != 0 {
		goto eu
	}
ev:
	gI = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gI != 0 {
		goto ew
	}
ex:
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n5
	goto dg
eu:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+76))
	nY = *(*int32)(unsafe.Add(a, uint32(bf)+700))
	nZ = *(*int32)(unsafe.Add(a, uint32(bf)+704))
	*(*int32)(unsafe.Add(a, uint32(nY+nZ<<2))) = gH
	n0 = *(*int32)(unsafe.Add(a, uint32(bf)+704))
	*(*int32)(unsafe.Add(a, uint32(bf)+704)) = n0 + 1
	goto ev
ew:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+68))
	n1 = *(*int32)(unsafe.Add(a, uint32(bg)+140))
	n2 = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(n1+n2<<2))) = gI
	n3 = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(bg)+144)) = n3 + 1
	goto ex
dh:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if gJ != 0 {
		goto ey
	}
ez:
	gK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if gK != 0 {
		goto eA
	}
eB:
	od = *(*int32)(unsafe.Add(a, uint32(d)+24))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(od))) = oe
	goto di
ey:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n7 = *(*int32)(unsafe.Add(a, uint32(bh)+700))
	n8 = *(*int32)(unsafe.Add(a, uint32(bh)+704))
	*(*int32)(unsafe.Add(a, uint32(n7+n8<<2))) = gJ
	n9 = *(*int32)(unsafe.Add(a, uint32(bh)+704))
	*(*int32)(unsafe.Add(a, uint32(bh)+704)) = n9 + 1
	goto ez
eA:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	oa = *(*int32)(unsafe.Add(a, uint32(bi)+140))
	ob = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	*(*int32)(unsafe.Add(a, uint32(oa+ob<<2))) = gK
	oc = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	*(*int32)(unsafe.Add(a, uint32(bi)+144)) = oc + 1
	goto eB
c0:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+132))
	oi = *(*int32)(unsafe.Add(a, uint32(bj)+700))
	oj = *(*int32)(unsafe.Add(a, uint32(bj)+704))
	*(*int32)(unsafe.Add(a, uint32(oi+oj<<2))) = gL
	ok = *(*int32)(unsafe.Add(a, uint32(bj)+704))
	*(*int32)(unsafe.Add(a, uint32(bj)+704)) = ok + 1
	goto c1
c2:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+124))
	ol = *(*int32)(unsafe.Add(a, uint32(bk)+140))
	om = *(*int32)(unsafe.Add(a, uint32(bk)+144))
	*(*int32)(unsafe.Add(a, uint32(ol+om<<2))) = gM
	on = *(*int32)(unsafe.Add(a, uint32(bk)+144))
	*(*int32)(unsafe.Add(a, uint32(bk)+144)) = on + 1
	goto c3
cb:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	gP = *(*int32)(unsafe.Add(a, uint32(g)+36))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+100))
	if uint32(gQ) <= uint32(c2) {
		du = c2
		dv = gQ
		goto z
	}
	os = *(*int32)(unsafe.Add(a, uint32(gP)+96))
	c3 = os + c2*36
	rz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c3)+20)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c3)+12)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c3)+4)) = rB
	goto cc
X:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(oL)+73)) = uint8(oM)
	S = 0
	goto f
ce:
	gW = gV << 4
	if gW != 0 {
		goto eC
	}
eD:
	gX = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if gX != 0 {
		goto eE
	}
	gY = 0
eF:
	c8 = gY
	dx = base.I64_extend_i32_u(gX) | base.I64_extend_i32_u(ah)<<32
	goto aa
p:
	c8 = gU
	dx = 34359738368
	goto aa
cd:
	m.StepsLeft = b - 1
	oy = Fn2612(m, bm, bl)
	a = m.M
	b = m.StepsLeft
	ah = oy
	goto Z
eC:
	oB = *(*int32)(unsafe.Add(a, uint32(D)+32))
	base.MemoryCopy(m, ah, oB, gW)
	goto eD
eE:
	gY = 2
	goto eF
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gZ | 2228224
	S = aA
	goto f
ci:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(bq)+700))
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+704))
	*(*int32)(unsafe.Add(a, uint32(oS+oT<<2))) = ha
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+704))
	*(*int32)(unsafe.Add(a, uint32(bq)+704)) = oU + 1
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 0
	goto cj
ck:
	br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(br)+140))
	oW = *(*int32)(unsafe.Add(a, uint32(br)+144))
	*(*int32)(unsafe.Add(a, uint32(oV+oW<<2))) = hb
	oX = *(*int32)(unsafe.Add(a, uint32(br)+144))
	*(*int32)(unsafe.Add(a, uint32(br)+144)) = oX + 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	goto cl
cm:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = t
	hc = 0
	m.StepsLeft = b - 1
	o3 = Fn2806(m, l0, 536871020, 4, c+88, hc)
	a = m.M
	b = m.StepsLeft
	if o3 == hc {
		W = aB
		goto h
	}
	goto cn
co:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = t
	hd = 0
	m.StepsLeft = b - 1
	o5 = Fn2806(m, l0, 536871019, 4, c+80, hd)
	a = m.M
	b = m.StepsLeft
	if o5 == hd {
		W = aB
		goto h
	}
	goto cp
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = t
	he = 0
	m.StepsLeft = b - 1
	o6 = Fn2806(m, l0, u, 5, c+72, he)
	a = m.M
	b = m.StepsLeft
	if o6 == he {
		W = aB
		goto h
	}
	if u == 536870925 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = u
	goto cr
eG:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o7 = *(*int32)(unsafe.Add(a, uint32(hf)+168))
	*(*int32)(unsafe.Add(a, uint32(hf)+168)) = o7 + 1
	goto eH
b3:
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(o9+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+527)) = uint8(hh)
	dc = hg
	dd = hh
	goto b4
bd:
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hq = pg
	goto be
bf:
	T = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if base.B2i32(T == 536871282)&H != 0 {
		goto eI
	}
	if T == 536870971 {
		goto eJ
	}
	if dg == 20 {
		goto eK
	}
eL:
	if H != 0 {
		goto eM
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = pC + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	goto a
eI:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 186, 0)
	a = m.M
	b = m.StepsLeft
	goto a
eJ:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto a
eK:
	if T == 536871105 {
		goto eO
	}
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iy = *(*int64)(unsafe.Add(a, uint32(X+pk<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = iy
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = iy
	if H != 0 {
		goto eP
	}
	bs = 1
eQ:
	hr = c + 48
	U = 0
	pl = m.G0
	h = pl - 80
	m.G0 = h
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(pm)+20))
	m.StepsLeft = b - 1
	Fn2725(m, h+32, dh, T)
	a = m.M
	b = m.StepsLeft
	bt = 17
	switch aC - 3 {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2, 3, 4, 5:
		goto eT
	default:
	case 8:
		bu = 1
		bv = U
		bw = U
		bx = bt
		by = U
		goto t
	case 9:
		goto eU
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto a
eP:
	bs = 2
	goto eQ
eV:
	if bz == 0 {
		goto a
	}
	goto eL
t:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if pn == 1 {
		goto eW
	}
	pp = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if pp == 0 {
		goto F
	}
	pq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	if uint32(pr) < 2 {
		goto F
	}
eX:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ps = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if hz != 0 {
		goto eY
	}
	ai = ps
eZ:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+14)))
	if bv&base.B2i32(hA == 3)|by&base.B2i32(hA == 4) == 0 {
		goto aA
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+15)))
	if bs != pt {
		goto aA
	}
	pu = 5
	*(*uint8)(unsafe.Add(a, uint32(ai)+14)) = uint8(pu)
	bz = 1
G:
	m.G0 = h + 80
	goto eV
aB:
	bu = hy
	bv = U
	bw = hw
	bx = hx
	by = U
	goto t
eU:
	hw = 1
	hx = bt
	hy = 5
	goto aB
eS:
	hv = 1
	bu = 4
	bv = hv
	bw = hv
	bx = bt
	by = U
	goto t
eR:
	hu = 1
	bu = 3
	bv = U
	bw = hu
	bx = bt
	by = hu
	goto t
eT:
	hs = 1
	if bs == hs {
		goto e0
	}
	ht = 17
e1:
	hw = hs
	hx = ht
	hy = 2
	goto aB
e0:
	ht = 19
	goto e1
F:
	hB = 0
	px = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	py = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.StepsLeft = b - 1
	pz = Fn2726(m, dh, px, h+32, T, bx, py, bw)
	a = m.M
	b = m.StepsLeft
	if pz == hB {
		bz = hB
		goto G
	}
	m.StepsLeft = b - 1
	Fn2618(m, h+8, dh, T)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hC != 0 {
		goto e2
	}
	di = pA
e3:
	*(*uint8)(unsafe.Add(a, uint32(di)+15)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(di)+14)) = uint8(bu)
	bz = 1
	goto G
eW:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(h)+57)))
	if po != 0 {
		goto eX
	}
	goto F
aA:
	pv = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+12)))
	rC = *(*int64)(unsafe.Add(a, uint32(hr)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = rC
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = T
	*(*uint8)(unsafe.Add(a, uint32(h)+75)) = uint8(pw)
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = pv
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 35
	m.StepsLeft = b - 1
	Fn2818(m, l0, h+76, h+75, h+8, h+68, h - -64, h+60)
	a = m.M
	b = m.StepsLeft
	bz = 0
	goto G
eY:
	ai = hz
	goto eZ
e2:
	di = hC
	goto e3
eM:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = pB + 1
	goto eN
bg:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 150, 0)
	a = m.M
	b = m.StepsLeft
	goto a
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = ce
	J = ce
	hD = 1
	bA = 536870971
	goto V
bh:
	if I != 536870971 {
		goto R
	}
	if aC != 5 {
		goto e5
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if pD == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 212, 0)
	a = m.M
	b = m.StepsLeft
	goto a
e5:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto a
bP:
	hE = 0
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aS+pE<<5))))
	if base.B2i32(bA == hE)|base.B2i32(pF == 12) != 0 {
		bC = hE
		goto A
	}
	aD = 0
	pG = m.G0
	j = pG - 128
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	*(*uint8)(unsafe.Add(a, uint32(j)+124)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 25954156
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = pH
	dk = j + 36
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dk
	if J == 4 {
		goto e6
	}
	m.StepsLeft = b - 1
	pJ = Fn1158(m, j+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		aj = aD
		goto u
	}
e7:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	pL = Fn3185(m, pK+240, j+12, bA)
	a = m.M
	b = m.StepsLeft
	if pL == 0 {
		aj = aD
		goto u
	}
	hF = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	if hF == bB {
		aj = 536871024
		goto u
	}
	hG = hF - bB
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hH = pM + 240
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	pN = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if pN == 1 {
		goto e8
	}
	m.StepsLeft = b - 1
	pP = Fn3179(m, hH, hI, hJ+bB<<1, hG)
	a = m.M
	b = m.StepsLeft
	hK = pP
e9:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = pQ
	aj = hK
u:
	pR = *(*int32)(unsafe.Add(a, uint32(j)+116))
	switch pR - 1 {
	case 0:
		goto fa
	case 1:
		goto fb
	default:
	}
H:
	m.G0 = j + 128
	if aj != 0 {
		bC = aj
		goto A
	}
	goto a
e6:
	m.StepsLeft = b - 1
	pI = Fn1158(m, j+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto e7
	}
	aj = aD
	goto u
e8:
	m.StepsLeft = b - 1
	pO = Fn3173(m, hH, hI, bB+hJ, hG)
	a = m.M
	b = m.StepsLeft
	hK = pO
	goto e9
aC:
	m.StepsLeft = b - 1
	Fn1062(m, hN)
	a = m.M
	b = m.StepsLeft
	goto H
fb:
	hM = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if hM == dk {
		goto H
	}
	hN = hM
	goto aC
fa:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if hL != dk {
		hN = hL
		goto aC
	}
	goto H
bQ:
	hO = bA
	goto bR
aD:
	id = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if id != 0 {
		goto fc
	}
fd:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if ie != 0 {
		goto fe
	}
ff:
	qR = *(*int32)(unsafe.Add(a, uint32(c)+468))
	qS = *(*int32)(unsafe.Add(a, uint32(c)+472))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qS
	if ic != 0 {
		goto l
	}
	goto a
fg:
	y = c + 468
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	if qA != 0 {
		goto fh
	}
fi:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if qK == 0 {
		goto l
	}
	ic = 1
	goto aD
d:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if qz == 0 {
		goto a
	}
	ic = 0
	goto aD
bS:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	p7 = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, p7, 133, bE)
	a = m.M
	b = m.StepsLeft
	hU = 0
	goto bU
B:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if qx == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	qy = Fn2633(m, l0, c+468)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		goto fg
	}
	goto d
bV:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto d
bW:
	bF = 2
	goto bX
fj:
	if bM == 0 {
		goto d
	}
	if H != 0 {
		goto B
	}
	if J <= 4 {
		goto fk
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = qw + 1
	goto B
o:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if qh == 1 {
		goto fl
	}
	qj = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if qj == 0 {
		goto I
	}
	qk = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	if uint32(ql) < 2 {
		goto I
	}
fm:
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	qm = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if h5 != 0 {
		goto fn
	}
	ak = qm
fo:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+14)))
	if bI&base.B2i32(h6 == 3)|bL&base.B2i32(h6 == 4) == 0 {
		goto aE
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+15)))
	if bF != qn {
		goto aE
	}
	qo = 5
	*(*uint8)(unsafe.Add(a, uint32(ak)+14)) = uint8(qo)
	bM = 1
J:
	m.G0 = i + 80
	goto fj
aF:
	bH = h4
	bI = V
	bJ = h2
	bK = h3
	bL = V
	goto o
b1:
	h2 = 1
	h3 = bG
	h4 = 5
	goto aF
bZ:
	h1 = 1
	bH = 4
	bI = h1
	bJ = h1
	bK = bG
	bL = V
	goto o
bY:
	h0 = 1
	bH = 3
	bI = V
	bJ = h0
	bK = bG
	bL = h0
	goto o
b0:
	hY = 1
	if bF == hY {
		goto fp
	}
	hZ = 17
fq:
	h2 = hY
	h3 = hZ
	h4 = 2
	goto aF
fp:
	hZ = 19
	goto fq
I:
	h7 = 0
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qs = *(*int32)(unsafe.Add(a, uint32(hX)))
	m.StepsLeft = b - 1
	qt = Fn2726(m, dq, qr, i+32, I, bK, qs, bJ)
	a = m.M
	b = m.StepsLeft
	if qt == h7 {
		bM = h7
		goto J
	}
	m.StepsLeft = b - 1
	Fn2618(m, i+8, dq, I)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h8 != 0 {
		goto fr
	}
	dr = qu
fs:
	*(*uint8)(unsafe.Add(a, uint32(dr)+15)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(dr)+14)) = uint8(bH)
	bM = 1
	goto J
fl:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+57)))
	if qi != 0 {
		goto fm
	}
	goto I
aE:
	qp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	rD = *(*int64)(unsafe.Add(a, uint32(hX)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = rD
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = I
	*(*uint8)(unsafe.Add(a, uint32(i)+75)) = uint8(qq)
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = qp
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 35
	m.StepsLeft = b - 1
	Fn2818(m, l0, i+76, i+75, i+8, i+68, i - -64, i+60)
	a = m.M
	b = m.StepsLeft
	bM = 0
	goto J
fn:
	ak = h5
	goto fo
fr:
	dr = h8
	goto fs
fk:
	h9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = h9
	qv = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = qv + h9
	goto d
fh:
	ia = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ia != 0 {
		goto ft
	}
fu:
	ib = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ib != 0 {
		goto fv
	}
fw:
	qH = *(*int32)(unsafe.Add(a, uint32(y)))
	qI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qI
	qJ = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(qJ)
	goto fi
ft:
	bN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	qB = *(*int32)(unsafe.Add(a, uint32(bN)+700))
	qC = *(*int32)(unsafe.Add(a, uint32(bN)+704))
	*(*int32)(unsafe.Add(a, uint32(qB+qC<<2))) = ia
	qD = *(*int32)(unsafe.Add(a, uint32(bN)+704))
	*(*int32)(unsafe.Add(a, uint32(bN)+704)) = qD + 1
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 0
	goto fu
fv:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(bO)+140))
	qF = *(*int32)(unsafe.Add(a, uint32(bO)+144))
	*(*int32)(unsafe.Add(a, uint32(qE+qF<<2))) = ib
	qG = *(*int32)(unsafe.Add(a, uint32(bO)+144))
	*(*int32)(unsafe.Add(a, uint32(bO)+144)) = qG + 1
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	goto fw
fc:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+484))
	qL = *(*int32)(unsafe.Add(a, uint32(bP)+700))
	qM = *(*int32)(unsafe.Add(a, uint32(bP)+704))
	*(*int32)(unsafe.Add(a, uint32(qL+qM<<2))) = id
	qN = *(*int32)(unsafe.Add(a, uint32(bP)+704))
	*(*int32)(unsafe.Add(a, uint32(bP)+704)) = qN + 1
	goto fd
fe:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+476))
	qO = *(*int32)(unsafe.Add(a, uint32(bQ)+140))
	qP = *(*int32)(unsafe.Add(a, uint32(bQ)+144))
	*(*int32)(unsafe.Add(a, uint32(qO+qP<<2))) = ie
	qQ = *(*int32)(unsafe.Add(a, uint32(bQ)+144))
	*(*int32)(unsafe.Add(a, uint32(bQ)+144)) = qQ + 1
	goto ff
bi:
	bR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	qT = *(*int32)(unsafe.Add(a, uint32(bR)+700))
	qU = *(*int32)(unsafe.Add(a, uint32(bR)+704))
	*(*int32)(unsafe.Add(a, uint32(qT+qU<<2))) = ig
	qV = *(*int32)(unsafe.Add(a, uint32(bR)+704))
	*(*int32)(unsafe.Add(a, uint32(bR)+704)) = qV + 1
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	goto bj
bk:
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(bS)+140))
	qX = *(*int32)(unsafe.Add(a, uint32(bS)+144))
	*(*int32)(unsafe.Add(a, uint32(qW+qX<<2))) = ih
	qY = *(*int32)(unsafe.Add(a, uint32(bS)+144))
	*(*int32)(unsafe.Add(a, uint32(bS)+144)) = qY + 1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	goto bl
bm:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+400))
	q3 = *(*int32)(unsafe.Add(a, uint32(bT)+700))
	q4 = *(*int32)(unsafe.Add(a, uint32(bT)+704))
	*(*int32)(unsafe.Add(a, uint32(q3+q4<<2))) = ij
	q5 = *(*int32)(unsafe.Add(a, uint32(bT)+704))
	*(*int32)(unsafe.Add(a, uint32(bT)+704)) = q5 + 1
	goto bn
bo:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+392))
	q6 = *(*int32)(unsafe.Add(a, uint32(bU)+140))
	q7 = *(*int32)(unsafe.Add(a, uint32(bU)+144))
	*(*int32)(unsafe.Add(a, uint32(q6+q7<<2))) = ik
	q8 = *(*int32)(unsafe.Add(a, uint32(bU)+144))
	*(*int32)(unsafe.Add(a, uint32(bU)+144)) = q8 + 1
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = t
	ds = 0
	im = 8
	m.StepsLeft = b - 1
	rd = Fn2806(m, l0, u, im, c+im, ds)
	a = m.M
	b = m.StepsLeft
	if rd == ds {
		aE = ds
		goto m
	}
	if u == 536870925 {
		goto fx
	}
fy:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = u
	goto br
fx:
	in = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	re = *(*int32)(unsafe.Add(a, uint32(in)+168))
	*(*int32)(unsafe.Add(a, uint32(in)+168)) = re + 1
	goto fy
bs:
	aE = 1
	goto m
bt:
	rl = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(bV)))
	iv = rm
	iw = rl
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rp = 1
	*(*uint8)(unsafe.Add(a, uint32(ro)+73)) = uint8(rp)
	goto S
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, iA, c, V, iB, r, iC, dz, bY, iD, iE, iF, iG, iH, K, dA int32
	var dB, iI, dC, dD, dE, iJ, iK, bZ, dF, iL, W, dG, dH, dI, aH, aI int32
	var iM, iN, aJ, b0, dJ, dK, iO, iP, iQ, b1, iR, ak, dL, dM, iS, iT int32
	var dN, dO, al, b2, iU, dP, iV, iW, iX, iY, iZ, am, i0, dQ, i1, dR int32
	var i2, dS, u, dT, b3, dU, an, i3, i4, dV, b4, dW, dX, dY, aK, aL int32
	var s, i5, b5, i6, dZ, b6, i7, i8, k, d0, d1, d2, d3, i9, ja, jb int32
	var b7, jc, b8, jd, je, jf, jg, jh, aM, ji, jj, jk, jl, jm, aN, jn int32
	var d4, aO, d5, d6, jo, d7, d8, d9, jp, ea, eb, jq, ec, ed, jr, ee int32
	var ef, js, eg, eh, ei, jt, ju, ej, ek, el, jv, jw, b9, ao, em, jx int32
	var en, eo, jy, jz, ep, ap, ca, eq, cb, jA, cc, jB, jC, l, er, es int32
	var et, eu, jD, jE, jF, cd, jG, ce, jH, jI, jJ, jK, jL, aP, jM, jN int32
	var jO, jP, jQ, aQ, jR, ev, aR, cf, aS, ew, ex, ey, jS, ez, eA, jT int32
	var jU, eB, eC, jV, jW, jX, jY, eD, jZ, j0, j1, D, aq, j2, e, eE int32
	var eF, cg, j3, j4, n, eG, eH, eI, aT, eJ, j5, j6, j7, ch, j8, ci int32
	var j9, ka, kb, kc, kd, aU, ke, kf, kg, kh, ki, aV, kj, eK, aW, kk int32
	var eL, kl, km, kn, ko, kp, kq, eM, kr, eN, cj, f, o, aX, aY, ks int32
	var E, kt, eO, ku, kv, eP, kw, eQ, kx, eR, ky, eS, kz, eT, eU, ck int32
	var kA, kB, eV, kC, eW, eX, eY, eZ, e0, aZ, kD, e1, kE, kF, e2, kG int32
	var e3, kH, kI, X, kJ, cl, e4, cm, kK, e5, cn, a0, kL, kM, co, e6 int32
	var cp, kN, e7, cq, kO, kP, kQ, kR, e8, kS, z, d, Y, cr, Z, w int32
	var kT, kU, kV, kW, e9, cs, kX, kY, kZ, k0, ct, k1, k2, cu, k3, fa int32
	var fb, k4, cv, k5, k6, cw, k7, fc, fd, a1, aa, k8, k9, a2, cx, la int32
	var lb, lc, ld, le, lf, lg, fe, lh, ff, fg, fh, fi, li, lj, fj, lk int32
	var fk, ll, lm, fl, fm, ln, lo, lp, lq, lr, ls, lt, fn, cy, lu, fo int32
	var lv, fp, F, ab, L, v, ar, lw, as, lx, at, ly, a3, lz, a4, fq int32
	var a5, cz, fr, fs, a6, cA, lA, cB, a7, cC, cD, ac, a8, ft, lB, lC int32
	var lD, cE, fu, fv, fw, fx, fy, lE, lF, fz, fA, cF, lG, fB, au, lH int32
	var x, fC, lI, lJ, lK, lL, lM, lN, lO, fD, lP, lQ, lR, cG, lS, lT int32
	var lU, lV, cH, lW, fE, lX, lY, N, fF, lZ, l3, l4, fG, l5, fH, l6 int32
	var l7, l8, a9, fI, cI, l9, av, cJ, ma, fJ, mb, mc, md, me, mf, mg int32
	var mh, mi, mj, fK, mk, cK, ml, mm, mn, cL, ba, fL, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, fM, mx, my, O, fN, mz, mA, mB, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, fO, mK, mL, ad, fP, mM, mN, mO, mP, mQ, mR int32
	var mS, mT, mU, mV, mW, fQ, mX, mY, ae, fR, mZ, m0, m1, m2, m3, m4 int32
	var m5, m6, m7, m8, m9, fS, na, nb, P, cM, nc, cN, bb, nd, aw, fT int32
	var cO, fU, fV, fW, fX, fY, ne, fZ, f0, f1, f2, cP, cQ, f3, f4, nf int32
	var f5, f6, cR, f7, ng, nh, ni, nj, nk, nl, f8, f9, ga, gb, cS, nm int32
	var cT, ax, cU, nn, cV, cW, no, ay, gc, cX, gd, ge, gf, gg, gh, np int32
	var gi, gj, gk, gl, cY, cZ, gm, gn, nq, gp, gq, c0, gr, nr, ns, nt int32
	var nu, nv, gs, gt, gu, gv, c1, nw, c2, nx, ny, nz, nA, az, nB, gw int32
	var nC, nD, nE, nF, bc, nG, nH, gx, nI, nJ, nK, gy, nL, nM, bd, gz int32
	var nN, gA, gB, nO, nP, gC, nQ, p, gD, gE, be, nR, nS, nT, gF, bf int32
	var nU, nV, nW, nX, gG, bg, nY, nZ, n0, gH, bh, n1, n2, n3, n4, n5 int32
	var n6, gI, bi, n7, n8, n9, gJ, bj, oa, ob, oc, od, oe, of, og, oh int32
	var af, gK, bk, oi, oj, ok, gL, bl, ol, om, on, oo, op, gM, oq, g int32
	var gN, or, c3, gO, gP, os, c4, gQ, ot, gR, ou, gS, gT, ov, ow, c5 int32
	var bm, bn, ox, oy, bo, c6, c7, c8, oz, oA, ag, gU, gV, oB, gW, gX int32
	var c9, gY, gZ, aA, oC, oD, da, g0, g1, oE, oF, db, g2, g3, oG, g4 int32
	var g5, oH, g6, oI, oJ, dc, g7, g8, oK, oL, oM, Q, oN, bp, oO, oP int32
	var bq, oQ, A, oR, g9, br, oS, oT, oU, ha, bs, oV, oW, oX, oY, oZ int32
	var o0, o1, aB, o2, hb, o3, o4, hc, o5, hd, o6, he, o7, o8, hf, o9 int32
	var hg, hh, pa, pb, hi, hj, pc, pd, dd, de, hk, pe, hl, hm, pf, df int32
	var G, pg, ph, pi, hn, pj, ho, hp, B, dg, dh, aC, R, pk, bt, hq int32
	var S, pl, h, pm, di, bu, hr, hs, ht, hu, hv, hw, hx, bv, bw, bx int32
	var by, bz, pn, po, pp, pq, pr, hy, ps, ah, hz, pt, pu, pv, pw, hA int32
	var px, py, pz, hB, pA, dj, bA, pB, pC, H, pD, I, hC, bB, dk, hD int32
	var pE, pF, aD, pG, j, pH, dl, pI, pJ, pK, pL, hE, bC, hF, pM, hG int32
	var hH, hI, pN, pO, pP, hJ, pQ, ai, pR, hK, hL, hM, pS, pT, hN, bD int32
	var dm, pU, pV, pW, pX, q, pY, bE, dn, pZ, p0, p1, do, p2, p3, hO int32
	var hP, hQ, p4, hR, p5, bF, p6, p7, p8, p9, qa, hS, hT, qb, hU, qc int32
	var dp, dq, hV, qd, qe, bG, hW, T, qf, i, qg, dr, bH, hX, hY, hZ int32
	var h0, h1, h2, h3, bI, bJ, bK, bL, bM, qh, qi, qj, qk, ql, h4, qm int32
	var aj, h5, qn, qo, qp, qq, h6, qr, qs, qt, h7, qu, ds, bN, h8, qv int32
	var qw, qx, qy, qz, y, qA, h9, bO, qB, qC, qD, ia, bP, qE, qF, qG int32
	var qH, qI, qJ, qK, ib, ic, bQ, qL, qM, qN, id, bR, qO, qP, qQ, qR int32
	var qS, J, ie, bS, qT, qU, qV, ig, bT, qW, qX, qY, qZ, q0, q1, q2 int32
	var U, ih, C, ii, bU, q3, q4, q5, ij, bV, q6, q7, q8, q9, ra, rb int32
	var rc, ik, dt, il, rd, im, re, rf, in, rg, rh, io, ip, ri, rj, iq int32
	var ir, is, bW, rk, it, rl, rm, iu, iv, rn, du, ro, rp, aE, rq, rr int32
	var aF, dv, dw, rs, bX, rt int32
	var t, dx, iw, ru, rv, rw, rx, ry, rz, rA, rB, dy, ix, rC, iy, iz int64
	var rD int64
	_ = lA
	aG = 0
	iA = m.G0
	c = iA - 528
	m.G0 = c
	V = l0 + 628
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r = *(*int32)(unsafe.Add(a, uint32(V+iB<<5)))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+33)))
	iD = bY | 64
	*(*uint16)(unsafe.Add(a, uint32(dz)+33)) = uint16(iD)
	iE = *(*int32)(unsafe.Add(a, uint32(l0)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	m.StepsLeft = b - 1
	iG = m.T0[iF].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+20)))
	if iH == 1 {
		goto aG
	}
	K = l0 + 936
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dA != 0 {
		goto aH
	}
	dE = 0
	m.StepsLeft = b - 1
	iJ = Fn3359(m, K, c+447, dE)
	a = m.M
	b = m.StepsLeft
	if iJ == dE {
		aF = aG
		goto k
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	bZ = iK
aI:
	if uint32((bZ-56)&255) < 16 {
		goto K
	}
	dF = bZ & 255
	if uint32(dF-73) < 6 {
		goto K
	}
	if dF != 17 {
		goto aJ
	}
K:
	iL = m.G0
	W = iL - 32
	m.G0 = W
	dG = l0 + 624
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dI = dH << 5
	aH = dG + dI
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if uint32((aI-17)&255) <= 1 {
		goto aK
	}
	m.StepsLeft = b - 1
	iT = Fn3364(m, aI&255)
	a = m.M
	b = m.StepsLeft
	dN = aI
	dO = dI
	al = iT
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+dO+628)))
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+5)))
	if iV&1 == 0 {
		goto aM
	}
aN:
	if al == 536871040 {
		goto aO
	}
	if al != 536870925 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 8432773
	m.StepsLeft = b - 1
	iX = Fn2688(m, l0, b2, 171, W)
	a = m.M
	b = m.StepsLeft
	if iX == 0 {
		goto v
	}
	am = 536870925
w:
	m.G0 = W + 32
	if am == 0 {
		goto aP
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	u = am
	dT = i0
aQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dU = b3 + 16
	an = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+33)))
	if i4&32 != 0 {
		goto aR
	}
	if an == 0 {
		goto aS
	}
	b4 = an
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+8)))
	dX = base.B2i32(dW == 14)
	if dW == 14 {
		aK = an
		aL = dX
		goto x
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if dY != 0 {
		b4 = dY
		goto aT
	}
	aK = an
	aL = dX
x:
	t = *(*int64)(unsafe.Add(a, uint32(V+dT<<5)))
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = dU
	*(*int32)(unsafe.Add(a, uint32(dU))) = c + 428
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = s
	i5 = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+436)) = uint8(i5)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = b5 + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = i6
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(dZ)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = c + 384
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i8)+80))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+36))
	d2 = d1 + dZ
	*(*int32)(unsafe.Add(a, uint32(d0)+36)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = b6 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = i7
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = k
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d2 == s {
		goto aU
	}
	ja = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if b7 == 0 {
		goto aV
	}
	jm = *(*int32)(unsafe.Add(a, uint32(k)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(jm+b7<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = b7 - 1
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+392)))
	if jn == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if d4 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, d4)
	a = m.M
	b = m.StepsLeft
M:
	base.MemoryFill(m, aN, int32(0), int32(393))
	aO = aN
N:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aO
	if aO == 0 {
		C = s
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d5 != 0 {
		goto aW
	}
	d8 = c + 208
	d9 = 0
	m.StepsLeft = b - 1
	jp = Fn3359(m, K, d8, d9)
	a = m.M
	b = m.StepsLeft
	if jp == d9 {
		C = s
		goto c
	}
	ea = d8
aX:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if eb != 54 {
		goto aY
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ee != 0 {
		goto aZ
	}
	ei = 0
	m.StepsLeft = b - 1
	jt = Fn3359(m, K, c+447, ei)
	a = m.M
	b = m.StepsLeft
	if jt == ei {
		C = s
		goto c
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	ej = ju
a0:
	ek = 1
	el = 0
	m.StepsLeft = b - 1
	jv = Fn2935(m, l0, l1, ek, ej&255, el)
	a = m.M
	b = m.StepsLeft
	if jv == el {
		C = s
		goto c
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b9 = jw
	ao = ek
a1:
	if b9 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	jy = Fn3359(m, K, c+208, 2)
	a = m.M
	b = m.StepsLeft
	if jy == 0 {
		C = s
		goto c
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	ep = jz
a3:
	if ep&255 != 13 {
		goto a4
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = ap
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = 34359738368
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(ca)
	eq = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = eq
	*(*uint8)(unsafe.Add(a, uint32(c)+204)) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = cb + 16
	jA = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = jA
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	*(*int32)(unsafe.Add(a, uint32(cc)+20)) = c + 164
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(jC)+80))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	es = *(*int32)(unsafe.Add(a, uint32(er)+36))
	et = es + ca
	*(*int32)(unsafe.Add(a, uint32(er)+36)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cc + 20
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = jB
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = es
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if et == ap {
		goto a5
	}
	jE = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if cd == 0 {
		goto a6
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+140))
	aQ = *(*int32)(unsafe.Add(a, uint32(jQ+cd<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = cd - 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+392)))
	if jR == 0 {
		goto O
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if ev == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
O:
	base.MemoryFill(m, aQ, int32(0), int32(393))
	aR = aQ
P:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aR
	if aR == 0 {
		goto a
	}
	if eb == 54 {
		goto a7
	}
	cf = 9
a8:
	aS = l0 + 624
	ew = l0 + 756
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ex != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	jT = Fn3359(m, K, c+527, 2)
	a = m.M
	b = m.StepsLeft
	if jT == 0 {
		goto a
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+527)))
	eB = jU
ba:
	eC = eB & 255
	switch eC - 2 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto y
	case 12:
		goto bb
	default:
	}
	if eC == 67 {
		goto bc
	}
y:
	pe = *(*int32)(unsafe.Add(a, uint32(ew)))
	hl = 1
	hm = pe + hl
	*(*int32)(unsafe.Add(a, uint32(ew))) = hm
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (pf - hl) & 3
	df = hm
	G = 0
Q:
	if df != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	ph = Fn3359(m, K, c+468, 2)
	a = m.M
	b = m.StepsLeft
	if ph == 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = pi + hn
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ho = (pj - hn) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ho
	hp = ho
be:
	B = *(*int32)(unsafe.Add(a, uint32(l0+628+(hp<<5+32)&96)))
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = dg
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(dg)
	m.StepsLeft = b - 1
	dh = Fn2936(m, l0, l1, 2, c+468, c+516, c+520)
	a = m.M
	b = m.StepsLeft
	if dh == dg {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+516))
	if uint32(aC-11) <= 1 {
		goto bf
	}
	if uint32(aC-9) <= 4294967289 {
		goto bg
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if G == 0 {
		goto bh
	}
	if H != 536871282 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 186, 0)
	a = m.M
	b = m.StepsLeft
a:
	J = c + 164
	ie = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ie != 0 {
		goto bi
	}
bj:
	ig = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ig != 0 {
		goto bk
	}
bl:
	qZ = *(*int32)(unsafe.Add(a, uint32(J)))
	q0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q2
	U = 0
h:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if ih == eq {
		C = U
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ih)
	a = m.M
	b = m.StepsLeft
	C = U
c:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if ii != 0 {
		goto bm
	}
bn:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if ij != 0 {
		goto bo
	}
bp:
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+388))
	*(*int32)(unsafe.Add(a, uint32(q9))) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(c)+416))
	rc = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rc
	if C == 0 {
		goto S
	}
	ik = 0
	if l2|base.B2i32(u == ik) == ik {
		goto bq
	}
br:
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	in = *(*int32)(unsafe.Add(a, uint32(rf)+8))
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(in)+33)))
	rh = rg&65471 | bY&64
	*(*uint16)(unsafe.Add(a, uint32(in)+33)) = uint16(rh)
	if aL != 0 {
		goto bs
	}
	io = 1
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+40)))
	if ri != io {
		aE = io
		goto m
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = rj
	iq = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = iq
	m.StepsLeft = b - 1
	ir = Fn3152(m, ip, c+208)
	a = m.M
	b = m.StepsLeft
	is = 0
	bW = *(*int32)(unsafe.Add(a, uint32(c)+212))
	rk = *(*int32)(unsafe.Add(a, uint32(c)+216))
	it = ir & base.B2i32(rk != is)
	if it != 0 {
		goto bt
	}
	iu = is
	iv = bY
bu:
	if iq != bW {
		goto bv
	}
bw:
	if it == 0 {
		aE = ir
		goto m
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	du = Fn3183(m, rn+240, iu)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	m.StepsLeft = b - 1
	Fn2623(m, l0, iv, 229, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
S:
	aE = 0
m:
	rq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	rr = *(*int32)(unsafe.Add(a, uint32(c)+432))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	aF = aE
k:
	m.G0 = c + 528
	m.StepsLeft = b
	return aF
z:
	rs = m.G0
	bX = rs - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(bX))) = dv
	m.StepsLeft = b - 1
	rt = Fn10873(m, 8584077, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = rt
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 281, 0, 1)
	a = m.M
	b = m.StepsLeft
	aF = aG
	goto k
aH:
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dA - dB
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dC = (iI + dB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dC<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(dD)
	bZ = dD
	goto aI
aJ:
	if l2 == 0 {
		goto by
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i1 + dR
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dS = (i2 - dR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dS
	u = aG
	dT = dS
	goto aQ
bz:
	m.StepsLeft = b - 1
	Fn10874(m, b0, dK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	iM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if aJ&-268435456 == 268435456 {
		goto bA
	}
	b1 = aJ & -268238848
	if b1 != 537001984 {
		goto bB
	}
	ak = 2
n:
	if ak != iN-iM {
		goto bC
	}
	dL = aI
bD:
	dM = dH << 5
	iS = *(*int32)(unsafe.Add(a, uint32(dG+dM)+16))
	dN = dL
	dO = dM
	al = iS
	goto aL
bA:
	b0 = aJ & 268435455
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+276))
	if uint32(dK) <= uint32(b0) {
		goto bz
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dJ)+272))
	iP = *(*int32)(unsafe.Add(a, uint32(iO+b0<<2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	ak = iQ
	goto n
bE:
	ak = 3
	goto n
bB:
	if b1 == 536936448 {
		ak = 1
		goto n
	}
	if b1 != 536870912 {
		goto bE
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aJ&65535*12)+uint32(_consts[152])))
	ak = iR
	goto n
bC:
	dL = 126
	goto bD
v:
	am = 0
	goto w
aO:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8482065
	m.StepsLeft = b - 1
	iZ = Fn2688(m, l0, b2, 171, W+16)
	a = m.M
	b = m.StepsLeft
	if iZ != 0 {
		am = 536871040
		goto w
	}
	goto v
L:
	m.StepsLeft = b - 1
	iY = Fn2679(m, l0, al, b2, l1, dN&255)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		goto v
	}
	am = al
	goto w
aM:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+33)))
	if iW&64 == 0 {
		goto L
	}
	goto aN
aP:
	aF = 0
	goto k
by:
	dQ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 299, dQ, 1)
	a = m.M
	b = m.StepsLeft
	aF = dQ
	goto k
aR:
	aK = an
	aL = 1
	goto x
aS:
	dV = 0
	aK = dV
	aL = dV
	goto x
aU:
	i9 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, i9, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	C = s
	goto c
aV:
	jc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b8 = jc + 1
	jd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(jd) < uint32(b8) {
		goto bF
	}
bG:
	jf = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if uint32(jf) < uint32(b8) {
		goto bH
	}
bI:
	m.StepsLeft = b - 1
	aM = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		base.MemoryFill(m, aM, int32(0), int32(400))
		ji = *(*int32)(unsafe.Add(a, uint32(k)))
		jj = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(ji+jj<<2))) = aM
		jk = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = jk + 1
		aO = aM
		goto N
	}
T:
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(jb)+73)) = uint8(jl)
	aO = 0
	goto N
bF:
	m.StepsLeft = b - 1
	je = Fn2953(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if je == 0 {
		goto T
	}
	goto bG
bH:
	jg = *(*int32)(unsafe.Add(a, uint32(k)+144))
	m.StepsLeft = b - 1
	jh = Fn2953(m, k+140, b8-jg)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		goto T
	}
	goto bI
aW:
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d5 - d6
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d7 = (jo + d6) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d7
	ea = l0 + d7<<5 + 624
	goto aX
aY:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ec = 1
	ed = jq + ec
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ed
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jr - ec) & 3
	b9 = ed
	ao = aG
	goto a1
aZ:
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ee - ef
	js = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eg = (js + ef) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eg
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eg<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(eh)
	ej = eh
	goto a0
a2:
	em = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b9 - em
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	en = (jx + em) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0+en<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(eo)
	ep = eo
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 199, 0, 1)
	a = m.M
	b = m.StepsLeft
	C = s
	goto c
a5:
	jD = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, jD, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	goto a
a6:
	jG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ce = jG + 1
	jH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(jH) < uint32(ce) {
		goto bJ
	}
bK:
	jJ = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if uint32(jJ) < uint32(ce) {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	aP = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		base.MemoryFill(m, aP, int32(0), int32(400))
		jM = *(*int32)(unsafe.Add(a, uint32(l)))
		jN = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(jM+jN<<2))) = aP
		jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = jO + 1
		aR = aP
		goto P
	}
U:
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jF)+73)) = uint8(jP)
	aR = 0
	goto P
bJ:
	m.StepsLeft = b - 1
	jI = Fn2953(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		goto U
	}
	goto bK
bL:
	jK = *(*int32)(unsafe.Add(a, uint32(l)+144))
	m.StepsLeft = b - 1
	jL = Fn2953(m, l+140, ce-jK)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		goto U
	}
	goto bM
a7:
	cf = 10
	goto a8
bN:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8599151
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ex - ey
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ez = (jS + ey) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aS+ez<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+527)) = uint8(eA)
	eB = eA
	goto ba
V:
	dk = I - 3
	switch dk {
	case 0, 1:
		goto bP
	default:
	case 6, 7:
		bD = u
		goto A
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+pS<<5))))
	if pT != 12 {
		goto bQ
	}
	hN = 0
bR:
	bD = hN
A:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+500)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(c)+468)) = uint8(dm)
	if hC == dm {
		dp = B
		goto W
	}
	pU = *(*int32)(unsafe.Add(a, uint32(l0)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	m.StepsLeft = b - 1
	pW = m.T0[pV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW)+20)))
	if pX != 0 {
		dp = r
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = l0
	q = c + 468
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	if pY != 0 {
		goto bS
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+464)))
	dn = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = dn + 20
	pZ = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = pZ
	*(*int32)(unsafe.Add(a, uint32(dn)+20)) = q
	p0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+80))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = do
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p3
	hO = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+36))
	hQ = 1
	*(*int32)(unsafe.Add(a, uint32(hO)+36)) = hP + hQ
	*(*uint8)(unsafe.Add(a, uint32(q)+32)) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = do
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = hP
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if p4 == 0 {
		goto bO
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p5 = m.G0
	bF = p5 - 16
	m.G0 = bF
	p6 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if p6 == -1 {
		goto bT
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	m.StepsLeft = b - 1
	hS = Fn2640(m, p8, qa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = hS
	hT = base.B2i32(hS != 0)
bU:
	m.G0 = bF + 16
	if hT == 0 {
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iy = *(*int64)(unsafe.Add(a, uint32(V+qb<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = iy
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = iy
	hU = 0
	m.StepsLeft = b - 1
	qc = Fn2867(m, l0, 536871016, 4, c - -64, hU)
	a = m.M
	b = m.StepsLeft
	if qc == hU {
		goto d
	}
	dp = r
W:
	if 8 <= uint32(dk) {
		goto bN
	}
	dq = 0
	hV = base.B2i32(I == 6) | base.B2i32(I == 8)
	m.StepsLeft = b - 1
	qd = Fn2931(m, l0, 10, dp, dq, hV, bD, base.I32_wrap_i64(int64(base.Ui64(int64(506095319596075272))>>(uint(base.I64_extend_i32_u(dk<<3))%64)))&15, hV, base.B2i32(uint32(I-7) < 2), dq)
	a = m.M
	b = m.StepsLeft
	if qd == dq {
		goto d
	}
	if dh != 20 {
		goto B
	}
	if H == 536871105 {
		goto bV
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iz = *(*int64)(unsafe.Add(a, uint32(V+qe<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = iz
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iz
	if G != 0 {
		goto bW
	}
	bG = 1
bX:
	hW = c + 56
	T = 0
	qf = m.G0
	i = qf - 80
	m.G0 = i
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(qg)+20))
	m.StepsLeft = b - 1
	Fn2725(m, i+32, dr, H)
	a = m.M
	b = m.StepsLeft
	bH = 17
	switch I - 3 {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2, 3, 4, 5:
		goto b0
	default:
	case 8:
		bI = 1
		bJ = T
		bK = T
		bL = bH
		bM = T
		goto o
	case 9:
		goto b1
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
R:
	I = aC
	hC = 0
	bB = H
	goto V
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	goto a
bc:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hf != 0 {
		goto b3
	}
	hh = 0
	m.StepsLeft = b - 1
	pa = Fn3359(m, K, c+527, hh)
	a = m.M
	b = m.StepsLeft
	if pa == hh {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hi = 1
	hj = pb + hi
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hj
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (pc - hi) & 3
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+527)))
	dd = pd
	de = hj
b4:
	hk = 1
	switch dd - 2 {
	case 0, 12, 13:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		df = de
		G = hk
		goto Q
	case 11:
		goto b2
	default:
	}
	if dd != 110 {
		df = de
		G = hk
		goto Q
	}
	goto y
bb:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if jV != 0-jW {
		goto b5
	}
b6:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if jY != 0 {
		goto b7
	}
b8:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j1 = *(*int32)(unsafe.Add(a, uint32(V+j0<<5)+4))
	D = c + 208
	aq = 0
	j2 = m.G0
	e = j2 - 336
	m.G0 = e
	eE = c + 428
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	if eF == aq {
		goto b9
	}
	g = eF
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j1
	gN = 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if or&gN != 0 {
		goto cb
	}
cc:
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ot = *(*int32)(unsafe.Add(a, uint32(D)))
	gR = gQ + ot
	ou = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gS = ou | gQ
	if gR|gS == 0 {
		Q = gN
		goto f
	}
	gT = base.B2i32(gS != 0)
	if ao|gT != 0 {
		goto p
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(g)+88)))
	if ov&1 == 0 {
		goto p
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(D)+28)))
	if ow&1 == 0 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if c5 == 0 {
		goto p
	}
	if 268435455 < uint32(c5) {
		goto X
	}
	bm = c5 << 4
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	if uint32(ox) < uint32(bm) {
		goto cd
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if bo == 0 {
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	c7 = (0-c6)&7 + c6
	c8 = c7 + bm
	oz = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if base.B2i32(uint32(oz) < uint32(c8))|base.B2i32(uint32(c8) < uint32(c6)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = c8
	if c7 != 0 {
		ag = c7
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	oA = Fn2611(m, bn, bm)
	a = m.M
	b = m.StepsLeft
	ag = oA
Z:
	if ag == 0 {
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if gU != 0 {
		goto ce
	}
	c9 = 0
	dy = base.I64_extend_i32_u(ag) << 32
aa:
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = dy
	gY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gZ = gY | 2097152
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = c9 | gR<<2
	aA = 1
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+34)))
	if oC&aA == 0 {
		goto cf
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if oD&2 == 0 {
		goto ab
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+64))
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+100))
	if uint32(g1) <= uint32(da) {
		goto cg
	}
	oE = *(*int32)(unsafe.Add(a, uint32(g0)+96))
	*(*int32)(unsafe.Add(a, uint32(oE+da*36))) = gZ
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if oF&2 == 0 {
		goto ab
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+64))
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+100))
	if uint32(g3) <= uint32(db) {
		dv = db
		dw = g3
		goto z
	}
	oG = *(*int32)(unsafe.Add(a, uint32(g2)+96))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	g5 = base.I32_rotr(g4&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(oG+db*36)+28)) = g5<<5&1073741824 | g5<<7 | int32(uint32(g4)>>2)
ab:
	oH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g6 = oH | 131072
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g6
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+33)))
	if oI&256 == 0 {
		Q = aA
		goto f
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+89)))
	if oJ&2 == 0 {
		Q = aA
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+64))
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+100))
	if uint32(g8) <= uint32(dc) {
		goto ch
	}
	oK = *(*int32)(unsafe.Add(a, uint32(g7)+96))
	*(*int32)(unsafe.Add(a, uint32(oK+dc*36))) = g6
	Q = aA
f:
	m.G0 = e + 336
	if Q == 0 {
		goto a
	}
	A = c + 164
	m.StepsLeft = b - 1
	oR = Fn2633(m, l0, A)
	a = m.M
	b = m.StepsLeft
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if g9 != 0 {
		goto ci
	}
cj:
	ha = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ha != 0 {
		goto ck
	}
cl:
	oY = *(*int32)(unsafe.Add(a, uint32(A)))
	oZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(oY))) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o1
	aB = 0
	if oR == aB {
		U = aB
		goto h
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if o2 != 0 {
		goto cm
	}
cn:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if o4 != 0 {
		goto co
	}
cp:
	if u != 0 {
		goto cq
	}
cr:
	m.StepsLeft = b - 1
	o8 = Fn2633(m, l0, c+384)
	a = m.M
	b = m.StepsLeft
	U = o8
	goto h
b5:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = t
	m.StepsLeft = b - 1
	jX = Fn2867(m, l0, 536871018, 18, c+104, 1)
	a = m.M
	b = m.StepsLeft
	if jX == 0 {
		goto a
	}
	goto b6
b7:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = t
	eD = 0
	m.StepsLeft = b - 1
	jZ = Fn2867(m, l0, 536871014, 18, c+96, eD)
	a = m.M
	b = m.StepsLeft
	if jZ == eD {
		goto a
	}
	goto b8
ch:
	dv = dc
	dw = g8
	goto z
cg:
	oP = m.G0
	bq = oP - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = g1
	*(*int32)(unsafe.Add(a, uint32(bq))) = da
	m.StepsLeft = b - 1
	oQ = Fn10873(m, 8584077, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = oQ
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	oN = m.G0
	bp = oN - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac
	m.StepsLeft = b - 1
	oO = Fn10873(m, 8584077, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = oO
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j3 = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = e + 116
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(j4)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+36))
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(eG)+36)) = eI
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = cg + 20
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = j3
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = eH
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = n
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eI == aT {
		goto cu
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+144))
	if ch == 0 {
		goto cv
	}
	ki = *(*int32)(unsafe.Add(a, uint32(n)+140))
	aV = *(*int32)(unsafe.Add(a, uint32(ki+ch<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = ch - 1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+392)))
	if kj == 0 {
		goto ac
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if eK == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
ac:
	base.MemoryFill(m, aV, int32(0), int32(393))
	aW = aV
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = aW
	if aW == 0 {
		af = aq
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iw = *(*int64)(unsafe.Add(a, uint32(l0+kk<<5+628)))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = iw
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = iw
	eL = 0
	m.StepsLeft = b - 1
	kl = Fn2867(m, l0, 536871016, 4, e+96, eL)
	a = m.M
	b = m.StepsLeft
	if kl == eL {
		af = aq
		goto g
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	m.StepsLeft = b - 1
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+20)))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = kr | 1024
	if kp != 0 {
		goto cw
	}
	eN = 291
cx:
	cj = 0
	m.StepsLeft = b - 1
	f = Fn2636(m, l0, u, eN, r, 1, cj, cj)
	a = m.M
	b = m.StepsLeft
	if f == cj {
		af = aq
		goto g
	}
	o = l0 + 16
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao != 0 {
		goto cy
	}
	aY = 6
cz:
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ks&-513 | kt&512
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if eO&7 == 1 {
		goto cA
	}
	eT = aY & 254
	if eT == 6 {
		goto cB
	}
	eV = eO
cC:
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	eW = 2
	eX = eV & 6
	if eX == 4 {
		goto cD
	}
	eY = 0
cE:
	if eX == 2 {
		goto cF
	}
	eZ = eY
cG:
	e0 = kC&-4 | eZ
	aZ = e0 | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(aZ)
	if aY == 7 {
		goto cH
	}
	kF = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(kF)
	if eT != 4 {
		goto cI
	}
	e2 = aZ & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e2)
	kG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kG | 1048576
	if aY != 5 {
		X = e2
		goto q
	}
	e3 = aZ & 65523
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e3)
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	kI = kH & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(kI)
	X = e3
q:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+33)))
	if kJ&16 != 0 {
		goto cJ
	}
	cl = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	if e4 == cl {
		cn = cl
		goto ae
	}
	cm = e4
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(cm+8))))
	if kK == 4 {
		goto cL
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if e5 != 0 {
		cm = e5
		goto cK
	}
	cn = cl
ae:
	a0 = cn | X&-17
cM:
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(a0)
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+33)))
	if kL&32 != 0 {
		goto cN
	}
	co = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	if e6 == co {
		cq = co
		goto af
	}
	cp = e6
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cp+8))))
	if kN == 14 {
		goto cP
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if e7 != 0 {
		cp = e7
		goto cO
	}
	cq = co
af:
	kO = cq | a0&65503
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(kO)
cQ:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	if kQ == 0 {
		goto cR
	}
cS:
	kS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kS | 1048576
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = e + 148
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = l0 + 936
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	kT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kT
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(w)
	kU = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = kW
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = e + 280
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)+440))
	*(*int32)(unsafe.Add(a, uint32(Z)+440)) = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = e9
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+4)))
	if kX&4 != 0 {
		goto cT
	}
cU:
	a1 = m.G0
	aa = a1 + -64
	m.G0 = aa
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if k8 == -1 {
		goto cV
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(a2)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if la&4 != 0 {
		goto cW
	}
cX:
	lv = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	fp = Fn3154(m, lv+280, cx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fp
	F = base.B2i32(fp != 0)
e:
	m.G0 = aa - -64
	if F == 0 {
		goto cY
	}
	ab = cr - 848
	L = *(*int32)(unsafe.Add(a, uint32(ab)+532))
	v = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(L) < uint32(v) {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn10874(m, L, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if gK != 0 {
		goto c0
	}
c1:
	gL = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if gL != 0 {
		goto c2
	}
c3:
	oo = *(*int32)(unsafe.Add(a, uint32(e)+116))
	op = *(*int32)(unsafe.Add(a, uint32(e)+120))
	*(*int32)(unsafe.Add(a, uint32(oo))) = op
	gM = 0
	if af == gM {
		Q = gM
		goto f
	}
	oq = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	g = oq
	goto ca
cu:
	j5 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, j5, 133, e, 2)
	a = m.M
	b = m.StepsLeft
	af = aq
	goto g
cv:
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = j8 + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(j9) < uint32(ci) {
		goto c4
	}
c5:
	kb = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if uint32(kb) < uint32(ci) {
		goto c6
	}
c7:
	m.StepsLeft = b - 1
	aU = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		base.MemoryFill(m, aU, int32(0), int32(400))
		ke = *(*int32)(unsafe.Add(a, uint32(n)))
		kf = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(ke+kf<<2))) = aU
		kg = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = kg + 1
		aW = aU
		goto ad
	}
ag:
	kh = 1
	*(*uint8)(unsafe.Add(a, uint32(j7)+73)) = uint8(kh)
	aW = 0
	goto ad
c4:
	m.StepsLeft = b - 1
	ka = Fn2953(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if ka == 0 {
		goto ag
	}
	goto c5
c6:
	kc = *(*int32)(unsafe.Add(a, uint32(n)+144))
	m.StepsLeft = b - 1
	kd = Fn2953(m, n+140, ci-kc)
	a = m.M
	b = m.StepsLeft
	if kd == 0 {
		goto ag
	}
	goto c7
cw:
	eN = 51
	goto cx
cy:
	aY = 7
	goto cz
cA:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(E)+33)))
	eP = ku&-2 | kv&1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eP)
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(E)+33)))
	eQ = eP&-3 | kw&2
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eQ)
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(E)+33)))
	eR = eQ&-5 | kx&4
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eR)
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(E)+33)))
	eS = eR&-9 | ky&8
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(eS)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+32)))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(kz)
	X = eS
	goto q
cB:
	eU = aX + 16
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(eU)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+8)))
	if kA != 14 {
		eU = ck + 4
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = f
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	eV = kB
	goto cC
cD:
	eY = eW
	goto cE
cF:
	eZ = eW
	goto cG
cH:
	kD = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(kD)
	e1 = e0 | 5
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e1)
	kE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = kE | 524288
	X = e1
	goto q
cI:
	X = aZ
	goto q
cJ:
	a0 = X | 16
	goto cM
cL:
	cn = 16
	goto ae
cN:
	kM = a0 | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(kM)
	goto cQ
cP:
	cq = 32
	goto af
cR:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+kR<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e8
	goto cS
b:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if gD != e+280 {
		goto c9
	}
da:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if gE != 0 {
		goto db
	}
dc:
	gF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if gF != 0 {
		goto dd
	}
de:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if nX != 0 {
		goto df
	}
dg:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if n6 != 0 {
		goto dh
	}
di:
	of = *(*int32)(unsafe.Add(a, uint32(d)))
	og = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(of))) = og
	if p != 0 {
		af = 0
		goto g
	}
	m.StepsLeft = b - 1
	oh = Fn2633(m, l0, e+116)
	a = m.M
	b = m.StepsLeft
	af = oh
	goto g
dj:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+68)))
	if kY&6656 != 512 {
		goto ah
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cs)+60))
	if kZ == 0 {
		goto ah
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if k0 != 0 {
		goto dk
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ct + 20
	k1 = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k1
	*(*int32)(unsafe.Add(a, uint32(ct)+20)) = e + 172
	k2 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k3
	fa = *(*int32)(unsafe.Add(a, uint32(Z)+444))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+444)) = fa + fb
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fa
ah:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if k4 != 0 {
		goto dj
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cv + 20
	k5 = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k5
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = e + 208
	k6 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = k7
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+444))
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+444)) = fc + fd
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fc
	goto cU
r:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, k9, 133, aa)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto e
cW:
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+68)))
	if lb&6656 != 512 {
		goto ai
	}
	lc = *(*int32)(unsafe.Add(a, uint32(a2)+60))
	if lc == 0 {
		goto ai
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ld == 0 {
		goto r
	}
	le = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if le == -1 {
		goto dl
	}
	lg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	fe = Fn2640(m, lg, cx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fe
	if fe == 0 {
		goto dm
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if lh == 0 {
		goto r
	}
	ff = 0
	fg = a1 + -28
	fh = e + 172
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	li = *(*int32)(unsafe.Add(a, uint32(fi)+60))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(fi)+68)))
	if lj&6144 != 0 {
		goto dn
	}
	fj = li
do:
	m.StepsLeft = b - 1
	Fn2725(m, fg, fh, fj)
	a = m.M
	b = m.StepsLeft
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if lk == 0 {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(fk)+60))
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+68)))
	if lm&6144 != 0 {
		goto dp
	}
	fl = ll
dq:
	fm = 0
	m.StepsLeft = b - 1
	ln = Fn2726(m, fh, d, fg, fl, 5, -1, fm)
	a = m.M
	b = m.StepsLeft
	if ln == fm {
		F = ff
		goto e
	}
ai:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if lo == 0 {
		goto r
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if lp == -1 {
		goto dr
	}
	lr = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ls = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	m.StepsLeft = b - 1
	fn = Fn2640(m, lr, lt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fn
	cy = 0
	if fn == cy {
		F = cy
		goto e
	}
	lu = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	fo = Fn3154(m, lu+280, cx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = fo
	if fo == 0 {
		F = cy
		goto e
	}
	goto cX
dl:
	lf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, lf, 133, a1+-48)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto e
dm:
	F = 0
	goto e
dn:
	fj = ff
	goto do
dp:
	fl = 0
	goto dq
dr:
	lq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, lq, 133, a1+-32)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto e
cY:
	p = 1
	goto b
aj:
	a8 = cr - 936
	ft = *(*int32)(unsafe.Add(a, uint32(a8)+96))
	if uint32(ft) <= uint32(ac) {
		goto ct
	}
	lB = *(*int32)(unsafe.Add(a, uint32(a8)+616))
	lC = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	lD = *(*int32)(unsafe.Add(a, uint32(lC+ac<<2)))
	cE = r - lD
	if ac != 0 {
		goto ds
	}
	fx = 1073741823
	if uint32(cE-fx) < 3221225472 {
		cF = fx
		goto ak
	}
	fy = 1073741823
	lE = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+52))
	fz = lF + cE
	if uint32(fy) <= uint32(fz) {
		goto dt
	}
	fA = fz
du:
	cF = fA
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = lB + ac
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	if ao == 0 {
		goto dv
	}
	lG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lG | 4194304
	fB = 1
	au = 536871013
	lH = m.G0
	x = lH - 32
	m.G0 = x
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+92)))
	if lI != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	Fn10874(m, a6, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	m.StepsLeft = b - 1
	Fn10874(m, a3, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.StepsLeft = b - 1
	Fn10874(m, at, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn10874(m, as, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	ar = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(ar+L<<2)))
	if uint32(lw) <= uint32(r) {
		goto dB
	}
	a4 = 0
dC:
	fq = v - 2
	if uint32(fq) <= uint32(a4) {
		goto dD
	}
	a5 = a4
	cz = fq
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = 1
	fs = int32(uint32(cz-a5)>>(uint(fr)%32)) + a5
	a6 = fs + fr
	if uint32(v) <= uint32(a6) {
		goto dx
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar+a6<<2)))
	lA = base.B2i32(uint32(r) < uint32(cA))
	if uint32(r) < uint32(cA) {
		goto dF
	}
	cB = cz
dG:
	if uint32(r) < uint32(cA) {
		goto dH
	}
	a7 = a6
dI:
	if uint32(a7) < uint32(cB) {
		a5 = a7
		cz = cB
		goto dE
	}
	cC = a7
dJ:
	*(*int32)(unsafe.Add(a, uint32(ab)+532)) = cC
	cD = cC
al:
	ac = cD
	goto aj
dB:
	as = L + 1
	if uint32(v) <= uint32(as) {
		goto dA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ar+as<<2)))
	if uint32(r) < uint32(lx) {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+532)) = as
	at = L + 2
	if uint32(v) <= uint32(at) {
		goto dz
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ar+at<<2)))
	if uint32(r) < uint32(ly) {
		cD = as
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+532)) = at
	a3 = L + 3
	if uint32(v) <= uint32(a3) {
		goto dy
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ar+a3<<2)))
	if uint32(r) < uint32(lz) {
		cD = at
		goto al
	}
	a4 = a3
	goto dC
dK:
	ac = L
	goto aj
dD:
	cC = a4
	goto dJ
dF:
	cB = fs
	goto dG
dH:
	a7 = a5
	goto dI
ds:
	fu = 1073741823
	fv = cE + 1
	if uint32(fu) <= uint32(fv) {
		goto dL
	}
	fw = fv
dM:
	cF = fw
	goto ak
dL:
	fw = fu
	goto dM
dt:
	fA = fy
	goto du
am:
	*(*uint16)(unsafe.Add(a, uint32(f)+72)) = uint16(fI)
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+92)))
	if l9 == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+96)) = cI + 60
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	cJ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	if fJ&7 != 0 {
		goto an
	}
	mb = *(*int32)(unsafe.Add(a, uint32(av)+96))
	if cJ != mb {
		goto an
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+460))
	me = *(*int32)(unsafe.Add(a, uint32(md)+32))
	if me == 0 {
		cL = cJ
		ba = av
		fL = fJ
		goto dN
	}
an:
	mf = *(*int32)(unsafe.Add(a, uint32(cJ)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(av)+160))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mj = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = mj
	ru = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = ru
	fK = 0
	m.StepsLeft = b - 1
	mk = Fn3150(m, mi, mh, 536871021, fK, mg, mf, e+80)
	a = m.M
	b = m.StepsLeft
	if mk == fK {
		goto dO
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	ml = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	cL = ml
	ba = cK
	fL = mn
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	if fL&7 != 0 {
		goto ao
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ba)+96))
	if cL != mo {
		goto ao
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+460))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+32))
	if mr == 0 {
		O = ba
		goto dP
	}
ao:
	ms = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = mw
	rv = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = rv
	fM = 0
	m.StepsLeft = b - 1
	mx = Fn3150(m, mv, mu, 536871016, fM, mt, ms, e - -64)
	a = m.M
	b = m.StepsLeft
	if mx == fM {
		goto dQ
	}
	my = *(*int32)(unsafe.Add(a, uint32(o)))
	O = my
dP:
	if ao == 0 {
		P = O
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(O)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+4)))
	if mA&7 != 0 {
		goto aq
	}
	mB = *(*int32)(unsafe.Add(a, uint32(O)+96))
	if fN != mB {
		goto aq
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+460))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+32))
	if mE == 0 {
		ad = O
		goto dR
	}
aq:
	mF = *(*int32)(unsafe.Add(a, uint32(fN)+24))
	mG = *(*int32)(unsafe.Add(a, uint32(O)+160))
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mJ = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mJ
	rw = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = rw
	fO = 0
	m.StepsLeft = b - 1
	mK = Fn3150(m, mI, mH, 536871017, fO, mG, mF, e+48)
	a = m.M
	b = m.StepsLeft
	if mK == fO {
		goto dS
	}
	mL = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = mL
dR:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871021
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+4)))
	if mN&7 != 0 {
		goto ar
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	if fP != mO {
		goto ar
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+460))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+32))
	if mR == 0 {
		ae = ad
		goto dT
	}
ar:
	mS = *(*int32)(unsafe.Add(a, uint32(fP)+24))
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mW = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = mW
	rx = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = rx
	fQ = 0
	m.StepsLeft = b - 1
	mX = Fn3150(m, mV, mU, 536871021, fQ, mT, mS, e+32)
	a = m.M
	b = m.StepsLeft
	if mX == fQ {
		goto dU
	}
	mY = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = mY
dT:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536871013
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+4)))
	if m0&7 != 0 {
		goto as
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ae)+96))
	if fR != m1 {
		goto as
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+460))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+32))
	if m4 == 0 {
		P = ae
		goto ap
	}
as:
	m5 = *(*int32)(unsafe.Add(a, uint32(fR)+24))
	m6 = *(*int32)(unsafe.Add(a, uint32(ae)+160))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = m9
	ry = *(*int64)(unsafe.Add(a, uint32(e)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ry
	fS = 0
	m.StepsLeft = b - 1
	na = Fn3150(m, m8, m7, 536871013, fS, m6, m5, e+16)
	a = m.M
	b = m.StepsLeft
	if na == fS {
		goto dV
	}
	nb = *(*int32)(unsafe.Add(a, uint32(o)))
	P = nb
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nc = m.G0
	cN = nc - 32
	m.G0 = cN
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if nd == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+8)))
	cO = int32(base.Ui32(int32(2107560900)) >> (uint(fT) % 32))
	fU = *(*int32)(unsafe.Add(a, uint32(aw+cO<<2)))
	if fU == 0 {
		goto i
	}
	fV = 32 - fT
	if aw != 0 {
		goto dW
	}
	fW = 0
dX:
	fX = aw + fW<<2
	if fU&-2 == 2107560900 {
		goto dY
	}
dZ:
	fZ = -1
	f0 = int32(int64(fZ<<(uint(fV)%32)) ^ int64(fZ))
	f1 = f0 & (cO + 1)
	f2 = *(*int32)(unsafe.Add(a, uint32(aw+f1<<2)))
	if f2 == 0 {
		goto i
	}
	cP = 2
	cQ = f1
	f3 = f2
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f3&-2 == 2107560900 {
		goto d1
	}
d2:
	f5 = (cP + cQ) & f0
	f6 = *(*int32)(unsafe.Add(a, uint32(aw+f5<<2)))
	if f6 != 0 {
		cP = cP + 1
		cQ = f5
		f3 = f6
		goto d0
	}
i:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+5)))
	if nj&16 != 0 {
		goto C
	}
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+68)))
	if nk&7 == 3 {
		goto C
	}
	cT = 1
at:
	m.G0 = cN + 32
	if cT == 0 {
		goto d3
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nn = m.G0
	cV = nn - 32
	m.G0 = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	no = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	if no == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+8)))
	cX = int32(base.Ui32(int32(79752416)) >> (uint(gc) % 32))
	gd = *(*int32)(unsafe.Add(a, uint32(ay+cX<<2)))
	if gd == 0 {
		goto j
	}
	ge = 32 - gc
	if ay != 0 {
		goto d4
	}
	gf = 0
d5:
	gg = ay + gf<<2
	if gd&-2 == 79752416 {
		goto d6
	}
d7:
	gi = -1
	gj = int32(int64(gi<<(uint(ge)%32)) ^ int64(gi))
	gk = gj & (cX + 1)
	gl = *(*int32)(unsafe.Add(a, uint32(ay+gk<<2)))
	if gl == 0 {
		goto j
	}
	cY = 2
	cZ = gk
	gm = gl
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gm&-2 == 79752416 {
		goto d9
	}
ea:
	gp = (cY + cZ) & gj
	gq = *(*int32)(unsafe.Add(a, uint32(ay+gp<<2)))
	if gq != 0 {
		cY = cY + 1
		cZ = gp
		gm = gq
		goto d8
	}
j:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+5)))
	if nu&16 != 0 {
		goto au
	}
	c2 = 1
av:
	m.G0 = cV + 32
	if c2 == 0 {
		goto eb
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+96))
	m.StepsLeft = b - 1
	nz = Fn2633(m, l0, ny)
	a = m.M
	b = m.StepsLeft
	if nz == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	nA = Fn2817(m, l0)
	a = m.M
	b = m.StepsLeft
	if nA == 0 {
		p = 1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(az)+164)))
	if nB != 1 {
		bc = az
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(az)+8))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+4)))
	if nC&4 == 0 {
		bc = az
		goto D
	}
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(gw)+68)))
	if nD&7 != 1 {
		bc = az
		goto D
	}
	nE = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+164)) = uint8(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(o)))
	bc = nF
D:
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+64))
	gx = *(*int32)(unsafe.Add(a, uint32(z)+124))
	nI = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if gx == nI {
		goto ed
	}
	gy = gx
ee:
	nL = *(*int32)(unsafe.Add(a, uint32(z)+120))
	*(*int32)(unsafe.Add(a, uint32(nL+gy<<2))) = nH
	nM = *(*int32)(unsafe.Add(a, uint32(z)+124))
	*(*int32)(unsafe.Add(a, uint32(z)+124)) = nM + 1
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gz = 0
	nN = *(*int32)(unsafe.Add(a, uint32(o)))
	gA = *(*int32)(unsafe.Add(a, uint32(nN)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if gB&4096 != 0 {
		goto ef
	}
	gC = gB
eg:
	if gC&2048 == 0 {
		p = gz
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = nQ | 2048
	p = gz
	goto b
dv:
	fI = 0
	goto am
eh:
	if a9 == 0 {
		p = fB
		goto b
	}
	fI = fB
	goto am
s:
	m.G0 = x + 32
	goto eh
ei:
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l7)+73)) = uint8(l8)
	a9 = 0
	goto s
ej:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(lY)+104))
	fF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fF == lZ {
		goto ek
	}
	fG = fF
el:
	l5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l5+fG<<2))) = au
	fH = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l6 + fH
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = au
	a9 = fH
	goto s
ax:
	a9 = 0
	goto s
E:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+92)))
	if lW == 0 {
		goto ej
	}
	fE = 0
	m.StepsLeft = b - 1
	lX = Fn2726(m, cH+60, cH, x+4, au, fE, r, fE)
	a = m.M
	b = m.StepsLeft
	if lX != 0 {
		goto aw
	}
	goto ax
dw:
	m.StepsLeft = b - 1
	Fn2725(m, x+4, fC+60, au)
	a = m.M
	b = m.StepsLeft
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if lJ == 1 {
		goto em
	}
	lL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if lL == 0 {
		goto E
	}
	lM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	if uint32(lN) < 2 {
		goto E
	}
en:
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+5)))
	if lP&1 == 0 {
		goto eo
	}
ep:
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cG = Fn3183(m, lR+240, au)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	m.StepsLeft = b - 1
	lU = Fn2693(m, l0, 214, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		goto ax
	}
er:
	lV = 1
	*(*uint8)(unsafe.Add(a, 0)) = uint8(lV)
	goto aw
em:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+29)))
	if lK != 0 {
		goto en
	}
	goto E
eo:
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+33)))
	if lQ&64 == 0 {
		goto er
	}
	goto ep
eq:
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(lS)+73)) = uint8(lT)
	a9 = 0
	goto s
ek:
	m.StepsLeft = b - 1
	l3 = Fn2018(m, N)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		goto ei
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fG = l4
	goto el
dO:
	p = 1
	goto b
dQ:
	p = 1
	goto b
dS:
	p = 1
	goto b
dU:
	p = 1
	goto b
dV:
	p = 1
	goto b
es:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+92)))
	if nl == 0 {
		goto es
	}
	f8 = cN + 4
	f9 = P + 60
	ga = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, f8, f9, ga)
	a = m.M
	b = m.StepsLeft
	gb = 0
	m.StepsLeft = b - 1
	cS = Fn2726(m, f9, P, f8, ga, 3, -1, gb)
	a = m.M
	b = m.StepsLeft
	if cS == gb {
		cT = cS
		goto at
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = nm | 131072
	cT = cS
	goto at
dW:
	fW = int32(1) << (uint(fV) % 32)
	goto dX
ay:
	f7 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if f7 == 0 {
		goto i
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+f7<<3-8)))
	ni = *(*int32)(unsafe.Add(a, uint32(P)+160))
	if uint32(ni) <= uint32(nh) {
		goto C
	}
	goto i
dY:
	fY = fX + cO*84
	ne = *(*int32)(unsafe.Add(a, uint32(fY)))
	if ne == 536871021 {
		cR = fY
		goto ay
	}
	goto dZ
d1:
	f4 = fX + cQ*84
	nf = *(*int32)(unsafe.Add(a, uint32(f4)))
	if nf == 536871021 {
		cR = f4
		goto ay
	}
	goto d2
d3:
	p = 1
	goto b
et:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
au:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+92)))
	if nv == 0 {
		goto et
	}
	gs = cV + 4
	gt = ax + 60
	gu = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, gs, gt, gu)
	a = m.M
	b = m.StepsLeft
	gv = 0
	m.StepsLeft = b - 1
	c1 = Fn2726(m, gt, ax, gs, gu, 3, -1, gv)
	a = m.M
	b = m.StepsLeft
	if c1 == gv {
		c2 = c1
		goto av
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = nw | 536870912
	c2 = c1
	goto av
d4:
	gf = int32(1) << (uint(ge) % 32)
	goto d5
az:
	gr = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if gr == 0 {
		goto j
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(nr+gr<<3-8)))
	nt = *(*int32)(unsafe.Add(a, uint32(ax)+160))
	if uint32(nt) <= uint32(ns) {
		goto au
	}
	goto j
d6:
	gh = gg + cX*84
	np = *(*int32)(unsafe.Add(a, uint32(gh)))
	if np == 536871017 {
		c0 = gh
		goto az
	}
	goto d7
d9:
	gn = gg + cZ*84
	nq = *(*int32)(unsafe.Add(a, uint32(gn)))
	if nq == 536871017 {
		c0 = gn
		goto az
	}
	goto ea
eb:
	p = 1
	goto b
ec:
	p = 1
	goto b
ed:
	m.StepsLeft = b - 1
	nJ = Fn11120(m, z+116, 8)
	a = m.M
	b = m.StepsLeft
	if nJ != 0 {
		nK = *(*int32)(unsafe.Add(a, uint32(z)+124))
		gy = nK
		goto ee
	}
	p = 1
	goto b
ef:
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = nO | 4096
	nP = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gC = nP
	goto eg
c9:
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	be = *(*int32)(unsafe.Add(a, uint32(d)+108))
	nR = *(*int32)(unsafe.Add(a, uint32(be)+420))
	nS = *(*int32)(unsafe.Add(a, uint32(be)+424))
	*(*int32)(unsafe.Add(a, uint32(nR+nS<<2))) = gE
	nT = *(*int32)(unsafe.Add(a, uint32(be)+424))
	*(*int32)(unsafe.Add(a, uint32(be)+424)) = nT + 1
	goto dc
dd:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+100))
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+420))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+424))
	*(*int32)(unsafe.Add(a, uint32(nU+nV<<2))) = gF
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+424))
	*(*int32)(unsafe.Add(a, uint32(bf)+424)) = nW + 1
	goto de
df:
	gG = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if gG != 0 {
		goto eu
	}
ev:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gH != 0 {
		goto ew
	}
ex:
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n5
	goto dg
eu:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+76))
	nY = *(*int32)(unsafe.Add(a, uint32(bg)+700))
	nZ = *(*int32)(unsafe.Add(a, uint32(bg)+704))
	*(*int32)(unsafe.Add(a, uint32(nY+nZ<<2))) = gG
	n0 = *(*int32)(unsafe.Add(a, uint32(bg)+704))
	*(*int32)(unsafe.Add(a, uint32(bg)+704)) = n0 + 1
	goto ev
ew:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+68))
	n1 = *(*int32)(unsafe.Add(a, uint32(bh)+140))
	n2 = *(*int32)(unsafe.Add(a, uint32(bh)+144))
	*(*int32)(unsafe.Add(a, uint32(n1+n2<<2))) = gH
	n3 = *(*int32)(unsafe.Add(a, uint32(bh)+144))
	*(*int32)(unsafe.Add(a, uint32(bh)+144)) = n3 + 1
	goto ex
dh:
	gI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if gI != 0 {
		goto ey
	}
ez:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if gJ != 0 {
		goto eA
	}
eB:
	od = *(*int32)(unsafe.Add(a, uint32(d)+24))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(od))) = oe
	goto di
ey:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)+700))
	n8 = *(*int32)(unsafe.Add(a, uint32(bi)+704))
	*(*int32)(unsafe.Add(a, uint32(n7+n8<<2))) = gI
	n9 = *(*int32)(unsafe.Add(a, uint32(bi)+704))
	*(*int32)(unsafe.Add(a, uint32(bi)+704)) = n9 + 1
	goto ez
eA:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	oa = *(*int32)(unsafe.Add(a, uint32(bj)+140))
	ob = *(*int32)(unsafe.Add(a, uint32(bj)+144))
	*(*int32)(unsafe.Add(a, uint32(oa+ob<<2))) = gJ
	oc = *(*int32)(unsafe.Add(a, uint32(bj)+144))
	*(*int32)(unsafe.Add(a, uint32(bj)+144)) = oc + 1
	goto eB
c0:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+132))
	oi = *(*int32)(unsafe.Add(a, uint32(bk)+700))
	oj = *(*int32)(unsafe.Add(a, uint32(bk)+704))
	*(*int32)(unsafe.Add(a, uint32(oi+oj<<2))) = gK
	ok = *(*int32)(unsafe.Add(a, uint32(bk)+704))
	*(*int32)(unsafe.Add(a, uint32(bk)+704)) = ok + 1
	goto c1
c2:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+124))
	ol = *(*int32)(unsafe.Add(a, uint32(bl)+140))
	om = *(*int32)(unsafe.Add(a, uint32(bl)+144))
	*(*int32)(unsafe.Add(a, uint32(ol+om<<2))) = gL
	on = *(*int32)(unsafe.Add(a, uint32(bl)+144))
	*(*int32)(unsafe.Add(a, uint32(bl)+144)) = on + 1
	goto c3
cb:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	gO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+100))
	if uint32(gP) <= uint32(c3) {
		dv = c3
		dw = gP
		goto z
	}
	os = *(*int32)(unsafe.Add(a, uint32(gO)+96))
	c4 = os + c3*36
	rz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c4)+20)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c4)+12)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c4)+4)) = rB
	goto cc
X:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oM = 1
	*(*uint8)(unsafe.Add(a, uint32(oL)+73)) = uint8(oM)
	Q = 0
	goto f
ce:
	gV = gU << 4
	if gV != 0 {
		goto eC
	}
eD:
	gW = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if gW != 0 {
		goto eE
	}
	gX = 0
eF:
	c9 = gX
	dy = base.I64_extend_i32_u(gW) | base.I64_extend_i32_u(ag)<<32
	goto aa
p:
	c9 = gT
	dy = 34359738368
	goto aa
cd:
	m.StepsLeft = b - 1
	oy = Fn2612(m, bn, bm)
	a = m.M
	b = m.StepsLeft
	ag = oy
	goto Z
eC:
	oB = *(*int32)(unsafe.Add(a, uint32(D)+32))
	base.MemoryCopy(m, ag, oB, gV)
	goto eD
eE:
	gX = 2
	goto eF
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gY | 2228224
	Q = aA
	goto f
ci:
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(br)+700))
	oT = *(*int32)(unsafe.Add(a, uint32(br)+704))
	*(*int32)(unsafe.Add(a, uint32(oS+oT<<2))) = g9
	oU = *(*int32)(unsafe.Add(a, uint32(br)+704))
	*(*int32)(unsafe.Add(a, uint32(br)+704)) = oU + 1
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 0
	goto cj
ck:
	bs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(bs)+140))
	oW = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(oV+oW<<2))) = ha
	oX = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(bs)+144)) = oX + 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	goto cl
cm:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = t
	hb = 0
	m.StepsLeft = b - 1
	o3 = Fn2867(m, l0, 536871020, 4, c+88, hb)
	a = m.M
	b = m.StepsLeft
	if o3 == hb {
		U = aB
		goto h
	}
	goto cn
co:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = t
	hc = 0
	m.StepsLeft = b - 1
	o5 = Fn2867(m, l0, 536871019, 4, c+80, hc)
	a = m.M
	b = m.StepsLeft
	if o5 == hc {
		U = aB
		goto h
	}
	goto cp
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = t
	hd = 0
	m.StepsLeft = b - 1
	o6 = Fn2867(m, l0, u, 5, c+72, hd)
	a = m.M
	b = m.StepsLeft
	if o6 == hd {
		U = aB
		goto h
	}
	if u == 536870925 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = u
	goto cr
eG:
	he = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o7 = *(*int32)(unsafe.Add(a, uint32(he)+168))
	*(*int32)(unsafe.Add(a, uint32(he)+168)) = o7 + 1
	goto eH
b3:
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(o9+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+527)) = uint8(hg)
	dd = hg
	de = hf
	goto b4
bd:
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hp = pg
	goto be
bf:
	R = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if base.B2i32(R == 536871282)&G != 0 {
		goto eI
	}
	if R == 536870971 {
		goto eJ
	}
	if dh == 20 {
		goto eK
	}
eL:
	if G != 0 {
		goto eM
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = pC + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	goto a
eI:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 186, 0)
	a = m.M
	b = m.StepsLeft
	goto a
eJ:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto a
eK:
	if R == 536871105 {
		goto eO
	}
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ix = *(*int64)(unsafe.Add(a, uint32(V+pk<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ix
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ix
	if G != 0 {
		goto eP
	}
	bt = 1
eQ:
	hq = c + 48
	S = 0
	pl = m.G0
	h = pl - 80
	m.G0 = h
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	di = *(*int32)(unsafe.Add(a, uint32(pm)+20))
	m.StepsLeft = b - 1
	Fn2725(m, h+32, di, R)
	a = m.M
	b = m.StepsLeft
	bu = 17
	switch aC - 3 {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2, 3, 4, 5:
		goto eT
	default:
	case 8:
		bv = 1
		bw = S
		bx = S
		by = bu
		bz = S
		goto t
	case 9:
		goto eU
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto a
eP:
	bt = 2
	goto eQ
eV:
	if bA == 0 {
		goto a
	}
	goto eL
t:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if pn == 1 {
		goto eW
	}
	pp = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if pp == 0 {
		goto F
	}
	pq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	if uint32(pr) < 2 {
		goto F
	}
eX:
	hy = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ps = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if hy != 0 {
		goto eY
	}
	ah = ps
eZ:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+14)))
	if bw&base.B2i32(hz == 3)|bz&base.B2i32(hz == 4) == 0 {
		goto aA
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+15)))
	if bt != pt {
		goto aA
	}
	pu = 5
	*(*uint8)(unsafe.Add(a, uint32(ah)+14)) = uint8(pu)
	bA = 1
G:
	m.G0 = h + 80
	goto eV
aB:
	bv = hx
	bw = S
	bx = hv
	by = hw
	bz = S
	goto t
eU:
	hv = 1
	hw = bu
	hx = 5
	goto aB
eS:
	hu = 1
	bv = 4
	bw = hu
	bx = hu
	by = bu
	bz = S
	goto t
eR:
	ht = 1
	bv = 3
	bw = S
	bx = ht
	by = bu
	bz = ht
	goto t
eT:
	hr = 1
	if bt == hr {
		goto e0
	}
	hs = 17
e1:
	hv = hr
	hw = hs
	hx = 2
	goto aB
e0:
	hs = 19
	goto e1
F:
	hA = 0
	px = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	py = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.StepsLeft = b - 1
	pz = Fn2726(m, di, px, h+32, R, by, py, bx)
	a = m.M
	b = m.StepsLeft
	if pz == hA {
		bA = hA
		goto G
	}
	m.StepsLeft = b - 1
	Fn2618(m, h+8, di, R)
	a = m.M
	b = m.StepsLeft
	hB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hB != 0 {
		goto e2
	}
	dj = pA
e3:
	*(*uint8)(unsafe.Add(a, uint32(dj)+15)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(dj)+14)) = uint8(bv)
	bA = 1
	goto G
eW:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(h)+57)))
	if po != 0 {
		goto eX
	}
	goto F
aA:
	pv = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	rC = *(*int64)(unsafe.Add(a, uint32(hq)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = rC
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = R
	*(*uint8)(unsafe.Add(a, uint32(h)+75)) = uint8(pw)
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = pv
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 35
	m.StepsLeft = b - 1
	Fn2886(m, l0, h+76, h+75, h+8, h+68, h - -64, h+60)
	a = m.M
	b = m.StepsLeft
	bA = 0
	goto G
eY:
	ah = hy
	goto eZ
e2:
	dj = hB
	goto e3
eM:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = pB + 1
	goto eN
bg:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 150, 0)
	a = m.M
	b = m.StepsLeft
	goto a
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = cf
	I = cf
	hC = 1
	bB = 536870971
	goto V
bh:
	if H != 536870971 {
		goto R
	}
	if aC != 5 {
		goto e5
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if pD == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 212, 0)
	a = m.M
	b = m.StepsLeft
	goto a
e5:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto a
bP:
	hD = 0
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aS+pE<<5))))
	if base.B2i32(bB == hD)|base.B2i32(pF == 12) != 0 {
		bD = hD
		goto A
	}
	aD = 0
	pG = m.G0
	j = pG - 128
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	*(*uint8)(unsafe.Add(a, uint32(j)+124)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 25954156
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = pH
	dl = j + 36
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dl
	if I == 4 {
		goto e6
	}
	m.StepsLeft = b - 1
	pJ = Fn1158(m, j+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		ai = aD
		goto u
	}
e7:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	pL = Fn3185(m, pK+240, j+12, bB)
	a = m.M
	b = m.StepsLeft
	if pL == 0 {
		ai = aD
		goto u
	}
	hE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	if hE == bC {
		ai = 536871024
		goto u
	}
	hF = hE - bC
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hG = pM + 240
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	pN = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if pN == 1 {
		goto e8
	}
	m.StepsLeft = b - 1
	pP = Fn3179(m, hG, hH, hI+bC<<1, hF)
	a = m.M
	b = m.StepsLeft
	hJ = pP
e9:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+124)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = pQ
	ai = hJ
u:
	pR = *(*int32)(unsafe.Add(a, uint32(j)+116))
	switch pR - 1 {
	case 0:
		goto fa
	case 1:
		goto fb
	default:
	}
H:
	m.G0 = j + 128
	if ai != 0 {
		bD = ai
		goto A
	}
	goto a
e6:
	m.StepsLeft = b - 1
	pI = Fn1158(m, j+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto e7
	}
	ai = aD
	goto u
e8:
	m.StepsLeft = b - 1
	pO = Fn3173(m, hG, hH, bC+hI, hF)
	a = m.M
	b = m.StepsLeft
	hJ = pO
	goto e9
aC:
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	goto H
fb:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if hL == dl {
		goto H
	}
	hM = hL
	goto aC
fa:
	hK = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if hK != dl {
		hM = hK
		goto aC
	}
	goto H
bQ:
	hN = bB
	goto bR
aD:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if ic != 0 {
		goto fc
	}
fd:
	id = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if id != 0 {
		goto fe
	}
ff:
	qR = *(*int32)(unsafe.Add(a, uint32(c)+468))
	qS = *(*int32)(unsafe.Add(a, uint32(c)+472))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qS
	if ib != 0 {
		goto l
	}
	goto a
fg:
	y = c + 468
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	if qA != 0 {
		goto fh
	}
fi:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if qK == 0 {
		goto l
	}
	ib = 1
	goto aD
d:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if qz == 0 {
		goto a
	}
	ib = 0
	goto aD
bS:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	p7 = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, p7, 133, bF)
	a = m.M
	b = m.StepsLeft
	hT = 0
	goto bU
B:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+500)))
	if qx == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	qy = Fn2633(m, l0, c+468)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		goto fg
	}
	goto d
bV:
	m.StepsLeft = b - 1
	Fn2623(m, l0, B, 155, 0)
	a = m.M
	b = m.StepsLeft
	goto d
bW:
	bG = 2
	goto bX
fj:
	if bN == 0 {
		goto d
	}
	if G != 0 {
		goto B
	}
	if I <= 4 {
		goto fk
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = qw + 1
	goto B
o:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if qh == 1 {
		goto fl
	}
	qj = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if qj == 0 {
		goto I
	}
	qk = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	if uint32(ql) < 2 {
		goto I
	}
fm:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	qm = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if h4 != 0 {
		goto fn
	}
	aj = qm
fo:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if bJ&base.B2i32(h5 == 3)|bM&base.B2i32(h5 == 4) == 0 {
		goto aE
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+15)))
	if bG != qn {
		goto aE
	}
	qo = 5
	*(*uint8)(unsafe.Add(a, uint32(aj)+14)) = uint8(qo)
	bN = 1
J:
	m.G0 = i + 80
	goto fj
aF:
	bI = h3
	bJ = T
	bK = h1
	bL = h2
	bM = T
	goto o
b1:
	h1 = 1
	h2 = bH
	h3 = 5
	goto aF
bZ:
	h0 = 1
	bI = 4
	bJ = h0
	bK = h0
	bL = bH
	bM = T
	goto o
bY:
	hZ = 1
	bI = 3
	bJ = T
	bK = hZ
	bL = bH
	bM = hZ
	goto o
b0:
	hX = 1
	if bG == hX {
		goto fp
	}
	hY = 17
fq:
	h1 = hX
	h2 = hY
	h3 = 2
	goto aF
fp:
	hY = 19
	goto fq
I:
	h6 = 0
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qs = *(*int32)(unsafe.Add(a, uint32(hW)))
	m.StepsLeft = b - 1
	qt = Fn2726(m, dr, qr, i+32, H, bL, qs, bK)
	a = m.M
	b = m.StepsLeft
	if qt == h6 {
		bN = h6
		goto J
	}
	m.StepsLeft = b - 1
	Fn2618(m, i+8, dr, H)
	a = m.M
	b = m.StepsLeft
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h7 != 0 {
		goto fr
	}
	ds = qu
fs:
	*(*uint8)(unsafe.Add(a, uint32(ds)+15)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(ds)+14)) = uint8(bI)
	bN = 1
	goto J
fl:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+57)))
	if qi != 0 {
		goto fm
	}
	goto I
aE:
	qp = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+12)))
	rD = *(*int64)(unsafe.Add(a, uint32(hW)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = rD
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = H
	*(*uint8)(unsafe.Add(a, uint32(i)+75)) = uint8(qq)
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = qp
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 35
	m.StepsLeft = b - 1
	Fn2886(m, l0, i+76, i+75, i+8, i+68, i - -64, i+60)
	a = m.M
	b = m.StepsLeft
	bN = 0
	goto J
fn:
	aj = h4
	goto fo
fr:
	ds = h7
	goto fs
fk:
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = h8
	qv = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = qv + h8
	goto d
fh:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if h9 != 0 {
		goto ft
	}
fu:
	ia = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ia != 0 {
		goto fv
	}
fw:
	qH = *(*int32)(unsafe.Add(a, uint32(y)))
	qI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qI
	qJ = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+32)) = uint8(qJ)
	goto fi
ft:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	qB = *(*int32)(unsafe.Add(a, uint32(bO)+700))
	qC = *(*int32)(unsafe.Add(a, uint32(bO)+704))
	*(*int32)(unsafe.Add(a, uint32(qB+qC<<2))) = h9
	qD = *(*int32)(unsafe.Add(a, uint32(bO)+704))
	*(*int32)(unsafe.Add(a, uint32(bO)+704)) = qD + 1
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 0
	goto fu
fv:
	bP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(bP)+140))
	qF = *(*int32)(unsafe.Add(a, uint32(bP)+144))
	*(*int32)(unsafe.Add(a, uint32(qE+qF<<2))) = ia
	qG = *(*int32)(unsafe.Add(a, uint32(bP)+144))
	*(*int32)(unsafe.Add(a, uint32(bP)+144)) = qG + 1
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	goto fw
fc:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+484))
	qL = *(*int32)(unsafe.Add(a, uint32(bQ)+700))
	qM = *(*int32)(unsafe.Add(a, uint32(bQ)+704))
	*(*int32)(unsafe.Add(a, uint32(qL+qM<<2))) = ic
	qN = *(*int32)(unsafe.Add(a, uint32(bQ)+704))
	*(*int32)(unsafe.Add(a, uint32(bQ)+704)) = qN + 1
	goto fd
fe:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+476))
	qO = *(*int32)(unsafe.Add(a, uint32(bR)+140))
	qP = *(*int32)(unsafe.Add(a, uint32(bR)+144))
	*(*int32)(unsafe.Add(a, uint32(qO+qP<<2))) = id
	qQ = *(*int32)(unsafe.Add(a, uint32(bR)+144))
	*(*int32)(unsafe.Add(a, uint32(bR)+144)) = qQ + 1
	goto ff
bi:
	bS = *(*int32)(unsafe.Add(a, uint32(J)+16))
	qT = *(*int32)(unsafe.Add(a, uint32(bS)+700))
	qU = *(*int32)(unsafe.Add(a, uint32(bS)+704))
	*(*int32)(unsafe.Add(a, uint32(qT+qU<<2))) = ie
	qV = *(*int32)(unsafe.Add(a, uint32(bS)+704))
	*(*int32)(unsafe.Add(a, uint32(bS)+704)) = qV + 1
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	goto bj
bk:
	bT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(bT)+140))
	qX = *(*int32)(unsafe.Add(a, uint32(bT)+144))
	*(*int32)(unsafe.Add(a, uint32(qW+qX<<2))) = ig
	qY = *(*int32)(unsafe.Add(a, uint32(bT)+144))
	*(*int32)(unsafe.Add(a, uint32(bT)+144)) = qY + 1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	goto bl
bm:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+400))
	q3 = *(*int32)(unsafe.Add(a, uint32(bU)+700))
	q4 = *(*int32)(unsafe.Add(a, uint32(bU)+704))
	*(*int32)(unsafe.Add(a, uint32(q3+q4<<2))) = ii
	q5 = *(*int32)(unsafe.Add(a, uint32(bU)+704))
	*(*int32)(unsafe.Add(a, uint32(bU)+704)) = q5 + 1
	goto bn
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+392))
	q6 = *(*int32)(unsafe.Add(a, uint32(bV)+140))
	q7 = *(*int32)(unsafe.Add(a, uint32(bV)+144))
	*(*int32)(unsafe.Add(a, uint32(q6+q7<<2))) = ij
	q8 = *(*int32)(unsafe.Add(a, uint32(bV)+144))
	*(*int32)(unsafe.Add(a, uint32(bV)+144)) = q8 + 1
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = t
	dt = 0
	il = 8
	m.StepsLeft = b - 1
	rd = Fn2867(m, l0, u, il, c+il, dt)
	a = m.M
	b = m.StepsLeft
	if rd == dt {
		aE = dt
		goto m
	}
	if u == 536870925 {
		goto fx
	}
fy:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = u
	goto br
fx:
	im = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	re = *(*int32)(unsafe.Add(a, uint32(im)+168))
	*(*int32)(unsafe.Add(a, uint32(im)+168)) = re + 1
	goto fy
bs:
	aE = 1
	goto m
bt:
	rl = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(bW)))
	iu = rm
	iv = rl
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rp = 1
	*(*uint8)(unsafe.Add(a, uint32(ro)+73)) = uint8(rp)
	goto S
}
func Fn6740(m *base.Module, l0 int32, l1 int32) {
	var ga uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var gb, d, gc, gd, a0, a1, ch, ci, f, ge, cj, gf, ck, gg, gh, cl int32
	var gi, e, gj, gk, gl, cm, gm, gn, a2, au, cn, O, co, cp, av, aw int32
	var cq, cr, ax, gp, gq, cs, k, l, ct, cu, cv, a3, ay, cw, P, cx int32
	var cy, az, aA, cz, cA, aB, gr, gs, cB, n, o, cC, cD, cE, gt, gu int32
	var gv, cF, cG, gw, gx, gy, a4, cH, gz, U, cI, gA, gB, gC, gD, gE int32
	var gF, t, a5, gG, cJ, gH, cK, a6, gI, gJ, cL, cM, gK, gL, cN, gM int32
	var cO, cP, gN, gO, cQ, gP, V, cR, gQ, gR, cS, cT, a7, cU, gS, W int32
	var cV, gT, gU, gV, gW, gX, gY, u, a8, gZ, cW, g0, cX, a9, g1, g2 int32
	var cY, cZ, g3, g4, c0, g5, c1, c2, g6, g7, c3, g8, al, ba, g9, ha int32
	var bb, hb, hc, c4, bc, hd, he, aC, hf, hg, hh, hi, b, c5, q, aD int32
	var hj, c6, aE, Q, hk, hl, hm, am, X, hn, bd, be, c7, c8, bf, aF int32
	var ho, c9, da, hp, hq, db, hr, dc, hs, Y, ht, bg, dd, hu, bh, hv int32
	var bi, de, hw, bj, df, dg, hx, hy, bk, hz, hA, bl, hB, hC, hD, hE int32
	var hF, hG, hH, hI, dh, hJ, hK, hL, hM, hN, hO, R, hP, v, hQ, di int32
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, dj, h2, I, aG, dk int32
	var dl, an, h3, dm, dn, do, ao, h4, h5, bm, h6, h7, h8, h9, bn, ia int32
	var ib, dp, dq, ic, id, ie, dr, ds, dt, ig, ih, ii, du, ij, ik, Z int32
	var il, bo, dv, im, bp, in, bq, dw, io, br, dx, dy, ip, iq, bs, ir int32
	var is, g, dz, it, iu, dA, dB, iv, iw, ix, iy, iz, dC, dD, dE, iA int32
	var aH, iB, iC, dF, iD, iE, iF, iG, C, iH, aI, dG, iI, aa, dH, iJ int32
	var iK, iL, iM, iN, iO, w, bt, iP, dI, iQ, dJ, bu, iR, iS, dK, dL int32
	var iT, iU, dM, iV, dN, dO, iW, iX, dP, iY, x, iZ, i0, i1, bv, i2 int32
	var dQ, dR, ab, dS, i3, dT, i4, i5, dU, i6, ac, dV, i7, i8, i9, ja int32
	var jb, jc, y, bw, jd, dW, je, dX, bx, jf, jg, dY, dZ, jh, ji, d0 int32
	var jj, d1, d2, jk, jl, d3, jm, S, d4, jn, jo, d5, d6, jp, jq, aJ int32
	var jr, js, jt, aK, J, d7, aL, by, bz, z, d8, d9, bA, aM, ju, ea int32
	var eb, ec, jv, jw, ed, jx, ee, jy, ad, jz, bB, ef, jA, bC, jB, bD int32
	var eg, jC, bE, eh, ei, jD, jE, bF, bG, jF, jG, jH, jI, ej, jJ, jK int32
	var jL, jM, jN, jO, ek, el, jP, jQ, jR, jS, em, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, T, j2, en, eo, j3, A, j4, ep, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, eq, kg, K, aN, er, es, ap, kh, et int32
	var eu, ev, ew, ex, aq, ki, kj, bH, kk, kl, km, kn, bI, ko, kp, ey int32
	var ez, kq, kr, ks, eA, eB, eC, kt, ku, kv, eD, kw, kx, ae, ky, bJ int32
	var eE, kz, bK, kA, bL, eF, kB, bM, eG, eH, kC, kD, bN, eI, kE, h int32
	var eJ, kF, kG, eK, eL, kH, kI, kJ, kK, kL, eM, eN, eO, kM, aO, kN int32
	var kO, bO, kP, kQ, eP, eQ, kR, kS, kT, kU, eR, kV, i, eS, kW, kX int32
	var eT, eU, kY, kZ, k0, k1, k2, eV, eW, eX, k3, aP, aQ, k4, k5, B int32
	var k6, k7, bP, k8, eY, k9, aR, la, lb, bQ, lc, ld, le, lf, lg, j int32
	var eZ, lh, li, e0, e1, lj, lk, ll, lm, ln, e2, e3, e4, lo, aS, aT int32
	var lp, lq, D, lr, ls, lt, lu, lv, lw, bR, lx, ly, lz, lA, bS, e5 int32
	var lB, bT, e6, lC, bU, lD, lE, lF, lG, lH, bV, lI, e7, lJ, bW, e8 int32
	var lK, lL, bX, lM, lN, aU, ar, lO, bY, lP, s, e9, fa, fb, lQ, lR int32
	var lS, E, bZ, aV, fc, lT, fd, fe, aW, lU, ff, fg, fh, fi, b0, b1 int32
	var b2, b3, b4, lV, b5, aX, lW, b6, b7, lX, fj, b8, fk, lY, lZ, l2 int32
	var l3, fl, l4, fm, l5, fn, fo, l6, l7, fp, l8, l9, fq, ma, mb, mc int32
	var md, b9, me, mf, fr, mg, mh, fs, ft, mi, mj, fu, mk, ml, fv, mm int32
	var mn, mo, mp, ca, mq, mr, fw, ms, fx, fy, mt, mu int32
	var L, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ int64
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ int64
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int64
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv int64
	var N, F, fz, cb, fA, nw, p, fB, fC, G, H, as, fD, cc, fE, fF int64
	var fG, fH, nx, ny, af, fI, fJ, ag, fK, fL, ah, at, aY, fM, nz, cd int64
	var fN, fO, fP, nA, nB, nC, fQ, fR, nD, nE, fS, nF, fT, nG, nH, nI int64
	var nJ, nK, fU, ce, r, fV, nL, fW, fX, nM, nN, nO, ai, nP, nQ, aj int64
	var nR, nS, ak, cf, aZ, fY, nT, cg, fZ, f0, f1, nU, f2, nV, nW, f3 int64
	var nX, f4, nY, nZ, f5, n0, n1, n2, n3, n4, n5, n6, n7, n8, f6, n9 int64
	var f7, oa, ob, oc, od, f8, oe, f9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = hn, hF, hP, h3, ir, jO, j2, kh, kO, lW, me, mg, mq, ms
	gb = m.G0
	d = gb - 208
	m.G0 = d
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if gc != 0 {
		goto r
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if gd != 0 {
		goto r
	}
	a0 = l1 + 1128
	a1 = l1 + 1104
	ch = d + 160
	ci = d + 145
	f = d + 88
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = c - 1
	Fn5429(m, ge+88, l1)
	a = m.M
	c = m.StepsLeft
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cj)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 72 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gf
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25515352
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1 + 56
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	gg = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if base.B2i32(gg|gh == 0)|cl&cj != 0 {
		bX = cl
		goto I
	}
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = c - 1
	Fn5429(m, gi+88, l1)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	gj = *(*int32)(unsafe.Add(a, _consts[153]))
	if gj == 0 {
		goto j
	}
	gk = *(*int32)(unsafe.Add(a, _consts[154]))
	if gk == 0 {
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, _consts[155]))
	if gl == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, _consts[156]))
	if cm == 0 {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, _consts[157]))
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gm)))))
	if gn < 3 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn2034(m, 25926304, cm, 3, 8502020, 0)
	a = m.M
	c = m.StepsLeft
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if a2 != 0 {
		goto ai
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 == 0 {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = 56
	P = ay + a3*cw - cw
	mX = *(*int64)(unsafe.Add(a, uint32(P)+48))
	mY = *(*int64)(unsafe.Add(a, uint32(P)+40))
	mZ = *(*int64)(unsafe.Add(a, uint32(P)+32))
	m0 = *(*int64)(unsafe.Add(a, uint32(P)+24))
	m1 = *(*int64)(unsafe.Add(a, uint32(P)+16))
	m2 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	m3 = *(*int64)(unsafe.Add(a, uint32(P)))
	cx = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cx
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+11)) = cy
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = m3
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = m2
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = m1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = m0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = mZ
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = mY
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = mX
	if cx != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if az == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ay != 56 {
		goto ak
	}
	cA = 56
	if aA == cA {
		aB = cA
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 56
al:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aA
	aB = aA
J:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	gr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gs
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = gr
	if az == 1 {
		goto e
	}
	cB = 56
	n = aB + az*cB - cB
	o = aB
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(o)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(d)+200))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(d)+192))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(d)+176))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(n))) = no
	cC = 56
	cD = o + cC
	cE = n - cC
	if uint32(cD) < uint32(cE) {
		n = cE
		o = cD
		goto am
	}
e:
	np = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = nv
	gt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ci))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d)+11))
	*(*int32)(unsafe.Add(a, uint32(ci)+3)) = gu
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(gv)
	cF = 0
an:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	gw = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cG)+40))
	if gw|gx == 0 {
		goto ao
	}
ap:
	if cF != 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+4)))
	if gz&48 != 0 {
		V = a4
		goto s
	}
	U = a4
	cI = cH
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if gB != 25437567 {
		V = U
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(U&-1048576)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+672))
	gE = *(*int32)(unsafe.Add(a, uint32(cI)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gD == gF {
		V = U
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if t == 0 {
		goto f
	}
	a5 = t & -1048576
	gG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gG != 0 {
		goto f
	}
	cJ = a5 - -64
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ+int32(uint32(t)>>6)&16380-256)))))
	cK = int32(uint32(t) >> 3)
	if int32(uint32(gH)>>(uint(cK)%32))&1 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	gI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)+8))))
	if gI != 0 {
		goto as
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if gM == 1 {
		goto f
	}
	cO = 1
	cP = cK&131071 + cO
	gN = 0
	gO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ+int32(uint32(cP)>>3)&32764-256)))))
	if int32(uint32(gO)>>(uint(cP)%32))&cO == gN {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3593(m, t)
	a = m.M
	c = m.StepsLeft
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+4)))
	if gP&48 == 0 {
		U = t
		cI = cQ
		goto ar
	}
	V = t
s:
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+4)))
	if gQ&48 == 0 {
		goto at
	}
au:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if uint32(cS-2) < 5 {
		bb = cR
		goto K
	}
	if cS != 1 {
		goto av
	}
	cT = 48
	a7 = *(*int32)(unsafe.Add(a, uint32(V+cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(a7)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+4)))
	if gS&cT != 0 {
		al = a7
		goto t
	}
	W = a7
	cV = cU
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	if gU != 25437567 {
		al = W
		goto t
	}
	gV = *(*int32)(unsafe.Add(a, uint32(W&-1048576)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+672))
	gX = *(*int32)(unsafe.Add(a, uint32(cV)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if gW == gY {
		al = W
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if u == 0 {
		goto g
	}
	a8 = u & -1048576
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gZ != 0 {
		goto g
	}
	cW = a8 - -64
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW+int32(uint32(u)>>6)&16380-256)))))
	cX = int32(uint32(u) >> 3)
	if int32(uint32(g0)>>(uint(cX)%32))&1 != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	g1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)+8))))
	if g1 != 0 {
		goto ax
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if g5 == 1 {
		goto g
	}
	c1 = 1
	c2 = cX&131071 + c1
	g6 = 0
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW+int32(uint32(c2)>>3)&32764-256)))))
	if int32(uint32(g7)>>(uint(c2)%32))&c1 == g6 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3593(m, u)
	a = m.M
	c = m.StepsLeft
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+4)))
	if g8&48 == 0 {
		W = u
		cV = c3
		goto aw
	}
	al = u
t:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if g9&48 != 0 {
		bb = ba
		goto K
	}
	ha = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if ha == 25436536 {
		goto m
	}
	bb = ba
K:
	hb = *(*int32)(unsafe.Add(a, uint32(bb)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if c4 == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hd = *(*int32)(unsafe.Add(a, uint32(c4)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	aC = *(*int32)(unsafe.Add(a, uint32(he)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(aC)+792))
	*(*int32)(unsafe.Add(a, uint32(aC)+792)) = hf + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aC
	hg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = hg
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	if hh != 0 {
		goto ay
	}
az:
	lx = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if lx < 2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = -523986010112
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 152
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ly
	m.StepsLeft = c - 1
	lz = Fn6741(m, l1, ch)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if a1 == lA {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if a0 == lB {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	if lz != 0 {
		goto aE
	}
aF:
	lG = *(*int32)(unsafe.Add(a, uint32(d)+152))
	lH = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lH
L:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bc
	if bc != 0 {
		goto aG
	}
	e7 = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = e7
	if bV == 0 {
		goto m
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)+792))
	*(*int32)(unsafe.Add(a, uint32(bV)+792)) = lJ - 1
m:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(e8)+40))
	if lK|lL == 0 {
		bX = bW
		goto I
	}
	if bW&1 == 0 {
		goto ah
	}
	bX = bW
I:
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(lM)
	if bX&1 != 0 {
		goto aI
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(aU)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ar
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bY = lO + 88
	lP = m.G0
	s = lP - 32
	m.G0 = s
	e9 = 25954296
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = e9
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 4294967296
	fa = s + 24
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = fa
	m.StepsLeft = c - 1
	fb = Fn1044(m, e9)
	a = m.M
	c = m.StepsLeft
	if fb == ar {
		goto aJ
	}
	l5 = m.G1
	fn = 40
	*(*int32)(unsafe.Add(a, uint32(l5+fn))) = fb
	fo = 8530256
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6+fn)))
	m.StepsLeft = c - 1
	fp = Fn927(m, l7)
	a = m.M
	c = m.StepsLeft
	l8 = *(*int32)(unsafe.Add(a, _consts[158]))
	if l8 < 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	l9 = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	fq = l9
aL:
	ma = *(*int32)(unsafe.Add(a, _consts[159]))
	mb = *(*int32)(unsafe.Add(a, _consts[160]))
	mc = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if mc == 0 {
		goto aM
	}
	m.StepsLeft = c - 1
	md = Fn1018(m, fo)
	a = m.M
	c = m.StepsLeft
	b9 = 25925896
	m.StepsLeft = c - 1
	me = Fn985(m, fo, md, 1, b9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, b9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, b9)
	a = m.M
	c = m.StepsLeft
aM:
	m.StepsLeft = c - 1
	mf = Fn1018(m, fp)
	a = m.M
	c = m.StepsLeft
	fr = 25925896
	m.StepsLeft = c - 1
	mg = Fn985(m, fp, mf, 1, fr)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, fr)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[160])) = mb
	*(*int32)(unsafe.Add(a, _consts[159])) = ma
	if base.B2i32(fq == 0) == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = d + 208
	m.StepsLeft = c
	return
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25515352
	mu = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(mu))) = fx
	goto ag
aQ:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8595008
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8604405
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	cF = 1
	goto an
ai:
	au = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cn = 56
	O = au + a2*cn - cn
	mv = *(*int64)(unsafe.Add(a, uint32(O)+48))
	mw = *(*int64)(unsafe.Add(a, uint32(O)+40))
	mx = *(*int64)(unsafe.Add(a, uint32(O)+32))
	my = *(*int64)(unsafe.Add(a, uint32(O)+24))
	mz = *(*int64)(unsafe.Add(a, uint32(O)+16))
	mA = *(*int64)(unsafe.Add(a, uint32(O)+8))
	mB = *(*int64)(unsafe.Add(a, uint32(O)))
	co = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = co
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+11)) = cp
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = mB
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = mA
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = mz
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = my
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = mx
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = mw
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = mv
	if co != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if au != 56 {
		goto aR
	}
	cr = 56
	if aw == cr {
		ax = cr
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 56
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw
	ax = aw
M:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av
	gp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = gq
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = gp
	if av == 1 {
		goto e
	}
	cs = 56
	k = ax + av*cs - cs
	l = ax
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mC = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(d)+200))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(d)+192))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(d)+176))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(k))) = mW
	ct = 56
	cu = l + ct
	cv = k - ct
	if uint32(cu) < uint32(cv) {
		k = cv
		l = cu
		goto aT
	}
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	goto aS
aR:
	if aw != 56 {
		goto aU
	}
	cq = 56
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	ax = cq
	goto M
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ay
	goto al
ak:
	if aA != 56 {
		goto aV
	}
	cz = 56
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ay
	aB = cz
	goto J
ao:
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+1292)) = uint8(gy)
	goto ap
as:
	gJ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cL = 7
	cM = t & cL
	if cM == cL {
		goto aW
	}
	cN = cM
aX:
	m.StepsLeft = c - 1
	Fn3508(m, gJ, t&-8, cN)
	a = m.M
	c = m.StepsLeft
	goto f
aW:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK<<2)+uint32(_consts[146])))
	cN = gL
	goto aX
at:
	gR = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if gR == 25436536 {
		goto m
	}
	goto au
ax:
	g2 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cY = 7
	cZ = u & cY
	if cZ == cY {
		goto aY
	}
	c0 = cZ
aZ:
	m.StepsLeft = c - 1
	Fn3508(m, g2, u&-8, c0)
	a = m.M
	c = m.StepsLeft
	goto g
aY:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3<<2)+uint32(_consts[146])))
	c0 = g4
	goto aZ
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = f
	hi = m.G0
	b = hi - 272
	m.G0 = b
	c5 = d + 152
	q = *(*int32)(unsafe.Add(a, uint32(c5)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch aD - 2 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25376204
	C = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	iH = *(*int32)(unsafe.Add(a, uint32(c5)))
	aI = *(*int32)(unsafe.Add(a, uint32(iH)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+4)))
	if iI&48 != 0 {
		x = aI
		goto u
	}
	aa = aI
	dH = dG
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if iK != 25437567 {
		x = aa
		goto u
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+672))
	iN = *(*int32)(unsafe.Add(a, uint32(dH)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	if iM == iO {
		x = aa
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if w == 0 {
		goto h
	}
	bt = w & -1048576
	iP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if iP != 0 {
		goto h
	}
	dI = bt - -64
	iQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI+int32(uint32(w)>>6)&16380-256)))))
	dJ = int32(uint32(w) >> 3)
	if int32(uint32(iQ)>>(uint(dJ)%32))&1 != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+8))))
	if iR != 0 {
		goto a3
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if iV == 1 {
		goto h
	}
	dN = 1
	dO = dJ&131071 + dN
	iW = 0
	iX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI+int32(uint32(dO)>>3)&32764-256)))))
	if int32(uint32(iX)>>(uint(dO)%32))&dN == iW {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3593(m, w)
	a = m.M
	c = m.StepsLeft
h:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+4)))
	if iY&48 == 0 {
		aa = w
		dH = dP
		goto a2
	}
	x = w
u:
	iZ = *(*int32)(unsafe.Add(a, uint32(x)))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+4)))
	if i0&48 != 0 {
		goto N
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if i1 != 25436536 {
		goto N
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	m.StepsLeft = c - 1
	Fn11038(m, l1, 123, bv, 1)
	a = m.M
	c = m.StepsLeft
	bQ = bv
O:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(lc))) = ld
	bR = bQ
P:
	m.G0 = b + 272
	if bR != 0 {
		goto L
	}
	goto az
n:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8617566
	base.Wasm_trap_unreachable()
	for {
	}
a:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(lr))) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lw
	bR = D
	goto P
o:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lq
	D = aT
	goto a
v:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+248)) = uint32(oc)
	od = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*uint32)(unsafe.Add(a, uint32(b)+252)) = uint32(od)
	lg = m.G0
	j = lg - 80
	m.G0 = j
	eZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if eZ != 0 {
		goto a4
	}
	e2 = 1
	e3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if e3 == 0 {
		aS = e2
		goto w
	}
	e4 = e3 + 16
	f9 = *(*int64)(unsafe.Add(a, uint32(e4)))
	if f9&25 != 8 {
		aS = e2
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e4))) = f9&4294967278 | -541165879280
	m.StepsLeft = c - 1
	lo = Fn1951(m, l1, bf, aF)
	a = m.M
	c = m.StepsLeft
	aS = lo
w:
	m.G0 = j + 80
	aT = aS
	goto o
Q:
	oa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(oa)
	ob = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint32)(unsafe.Add(a, uint32(b)+188)) = uint32(ob)
	le = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	lf = Fn1948(m, l1, dk, an, aG, dl, int32(uint32(le^-1)>>6)&1)
	a = m.M
	c = m.StepsLeft
	D = lf
	goto a
p:
	la = *(*int32)(unsafe.Add(a, uint32(b)+204))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(la))) = lb
	bQ = aR
	goto O
b:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k7
	if dT != 0 {
		aR = B
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = aL
	if aL != 0 {
		goto a5
	}
	eY = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(aK)+84)) = eY
	if bP == 0 {
		aR = B
		goto p
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bP)+792))
	*(*int32)(unsafe.Add(a, uint32(bP)+792)) = k9 - 1
	aR = B
	goto p
q:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5
	B = aQ
	goto b
x:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+216))
	n7 = *(*int64)(unsafe.Add(a, uint32(eR+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+184)) = uint32(n7)
	n8 = *(*int64)(unsafe.Add(a, uint32(eR+72)))
	*(*uint32)(unsafe.Add(a, uint32(b)+188)) = uint32(n8)
	kV = m.G0
	i = kV - 80
	m.G0 = i
	eS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if eS != 0 {
		goto a7
	}
	eV = 1
	eW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if eW == 0 {
		aP = eV
		goto y
	}
	eX = eW + 16
	f7 = *(*int64)(unsafe.Add(a, uint32(eX)))
	if f7&25 != 8 {
		aP = eV
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(eX))) = f7&4294967278 | -541165879280
	m.StepsLeft = c - 1
	k3 = Fn1951(m, l1, bA, aM)
	a = m.M
	c = m.StepsLeft
	aP = k3
y:
	m.G0 = i + 80
	aQ = aP
	goto q
a8:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8617388
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8622339
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8617510
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	nG = *(*int64)(unsafe.Add(a, uint32(q)+24))
	nH = *(*int64)(unsafe.Add(a, uint32(q)+40))
	nI = *(*int64)(unsafe.Add(a, uint32(q)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nJ = *(*int64)(unsafe.Add(a, uint32(q)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iC
	dF = 56
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + dF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b - -64
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(nJ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1 + dF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25378080
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(iB)
	nK = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nK
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(nI)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 80
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(nH)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 76
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(nG)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 72
	m.StepsLeft = c - 1
	iD = Fn1988(m, l1, b+32)
	a = m.M
	c = m.StepsLeft
	iE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	bR = iD
	goto P
a0:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	c6 = b + 124
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25380848
	F = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 32 | 4
	Q = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	fz = *(*int64)(unsafe.Add(a, uint32(q)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fz))))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	if aE != hm {
		goto ba
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cb = -532575944704
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	if am&256 != 0 {
		goto bb
	}
	fA = cb
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fA
	nw = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -532575944704
	p = base.I64_extend_i32_u(am & 255)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p | -541165879296
	fB = *(*int64)(unsafe.Add(a, uint32(q)+24))
	fC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	X = 3
	hn = base.B2i32(am&X == X)
	if am&X == X {
		goto bd
	}
	G = fC
be:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	if am&X == X {
		goto bf
	}
	H = fB
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	as = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	bd = b + 136 | 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = bd
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fD
	cc = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25378240
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	if base.B2i32(p&4 == fD) == be {
		goto bh
	}
	if base.B2i32(p&8 == 0) == 0 {
		goto bi
	}
	R = b + 152
	if base.B2i32(p&16 == 0) == 0 {
		goto bj
	}
	if base.B2i32(p&32 == 0) == 0 {
		goto bk
	}
	aG = b + 192
	dk = b + 188
	dl = b + 184
	an = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = -523986010112
	ah = 3
	h3 = base.B2i32(p&ah == ah)
	if p&ah == ah {
		goto bl
	}
	at = H
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	if p&ah == ah {
		goto bn
	}
	aY = G
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	if aY&-4294967296 == -541165879296 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 220
	fM = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 248
	ao = b + 200
	h4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	nz = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(h4-16))) = nz
	h5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	cd = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(h5-8))) = cd
	if cd&-4294967296 != -498216206336 {
		goto z
	}
	bm = base.I32_wrap_i64(cd)
	h6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+6)))
	if h9&2 == 0 {
		goto z
	}
	fN = *(*int64)(unsafe.Add(a, uint32(R)))
	if fN&-4294967296 != -498216206336 {
		goto k
	}
	bn = base.I32_wrap_i64(fN)
	ia = *(*int32)(unsafe.Add(a, uint32(bn)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	dp = *(*int32)(unsafe.Add(a, uint32(ib)))
	if base.B2i32(dp != 25515568)&base.B2i32(dp != 25515592) != 0 {
		goto k
	}
	fO = *(*int64)(unsafe.Add(a, uint32(bn+16)))
	if fO&96 != 0 {
		goto k
	}
	dq = base.I32_wrap_i64(fO)
	if dq&128|base.B2i32(dq&7 == 6) != 0 {
		goto k
	}
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(bn+32))))
	if fP == 0 {
		goto k
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fP))+8)))
	if ic&14 == 0 {
		goto z
	}
k:
	id = *(*int32)(unsafe.Add(a, uint32(ao)))
	ie = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	dr = *(*int32)(unsafe.Add(a, uint32(ie)+840))
	if dr != 0 {
		goto bq
	}
	ds = bm
br:
	*(*int64)(unsafe.Add(a, uint32(id-8))) = base.I64_extend_i32_u(ds) | -498216206336
z:
	m.StepsLeft = c - 1
	dt = Fn5155(m, l1, ao, 0, do)
	a = m.M
	c = m.StepsLeft
	if dt != 0 {
		goto bs
	}
bt:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii
	if dt != 0 {
		goto A
	}
	du = 0
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if ij < 2 {
		D = du
		goto a
	}
	m.StepsLeft = c - 1
	ik = Fn6741(m, l1, an)
	a = m.M
	c = m.StepsLeft
	if ik == 0 {
		goto bu
	}
	Z = l1 + 1128
	il = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if Z == il {
		goto bv
	}
bw:
	im = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(dl))) = im
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	bp = l1 + 1104
	in = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if bp == in {
		goto bx
	}
by:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	io = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if Z == io {
		goto bz
	}
bA:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = dy
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if ip == dy {
		goto bB
	}
	m.StepsLeft = c - 1
	iq = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	bs = iq
R:
	if bs == 0 {
		D = du
		goto a
	}
	goto Q
bb:
	fA = fz&4294967295 | -498216206336
	goto bc
bd:
	G = fB
	goto be
bf:
	H = fC
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(Q))) = b + 200 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	fE = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25378260
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fE
	c7 = base.I32_wrap_i64(as)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = b + 252
	bf = b + 248
	aF = b + 224
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c7+16))))
	if ho&1 != 0 {
		goto v
	}
	c9 = b + 240
	da = b + 216
	fF = 3
	fG = p & fF
	if fG == fF {
		goto bC
	}
	fH = H
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fH
	if fG == 3 {
		goto bE
	}
	m.StepsLeft = c - 1
	hq = Fn1950(m, l1, da, c9, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	if hq != 0 {
		goto v
	}
bF:
	db = 0
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if hr < 2 {
		aT = db
		goto o
	}
	dc = b + 232
	m.StepsLeft = c - 1
	hs = Fn6741(m, l1, aF)
	a = m.M
	c = m.StepsLeft
	if hs == 0 {
		goto bG
	}
	Y = l1 + 1128
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if Y == ht {
		goto bH
	}
bI:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(dc))) = hu
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	bh = l1 + 1104
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if bh == hv {
		goto bJ
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if Y == hw {
		goto bL
	}
bM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = dg
	hx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if hx == dg {
		goto bN
	}
	m.StepsLeft = c - 1
	hy = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	bk = hy
S:
	if bk == 0 {
		aT = db
		goto o
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+248)) = uint32(nx)
	ny = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint32)(unsafe.Add(a, uint32(b)+252)) = uint32(ny)
	hz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	hA = Fn1948(m, l1, c8, aF, bf, dc, int32(uint32(hz^-1)>>6)&1)
	a = m.M
	c = m.StepsLeft
	aT = hA
	goto o
bC:
	fH = G
	goto bD
bE:
	m.StepsLeft = c - 1
	hp = Fn1951(m, l1, da, c9)
	a = m.M
	c = m.StepsLeft
	if hp == 0 {
		goto bF
	}
	goto v
bG:
	bk = 0
	goto S
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bg + 3816
	dd = *(*int32)(unsafe.Add(a, uint32(bg)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = dd
	*(*int32)(unsafe.Add(a, uint32(dd))) = Y
	*(*int32)(unsafe.Add(a, uint32(bg)+3820)) = Y
	goto bI
bJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = bi + 3936
	de = *(*int32)(unsafe.Add(a, uint32(bi)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = de
	*(*int32)(unsafe.Add(a, uint32(de))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+3940)) = bh
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bj + 3816
	df = *(*int32)(unsafe.Add(a, uint32(bj)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = df
	*(*int32)(unsafe.Add(a, uint32(df))) = Y
	*(*int32)(unsafe.Add(a, uint32(bj)+3820)) = Y
	goto bM
bN:
	bk = 1
	goto S
bi:
	bl = base.I32_wrap_i64(as)
	hB = *(*int32)(unsafe.Add(a, uint32(bl)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	if aE != hD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1 + 52
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hE
	af = 3
	hF = base.B2i32(p&af == af)
	if p&af == af {
		goto bO
	}
	fI = H
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fI
	hG = *(*int32)(unsafe.Add(a, uint32(bl)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	if aE != hI {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	dh = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1 + dh
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + dh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hJ
	if p&af == af {
		goto bQ
	}
	fJ = G
bR:
	m.StepsLeft = c - 1
	hK = Fn5322(m, l1, b+20, base.B2i32(base.I32_wrap_i64(fJ) != 2), b+208)
	a = m.M
	c = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	D = hK
	goto a
bO:
	fI = G
	goto bP
bQ:
	fJ = H
	goto bR
bj:
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(as)
	ag = 3
	hP = base.B2i32(p&ag == ag)
	if p&ag == ag {
		goto bS
	}
	fK = H
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fK
	if p&ag == ag {
		goto bU
	}
	fL = G
bV:
	v = b + 160
	switch base.I32_wrap_i64(fL) - 4 {
	case 0:
		goto bW
	case 1, 5:
		goto bX
	case 2:
		goto bY
	case 3:
		goto bZ
	case 4:
		goto b0
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606721
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	fK = G
	goto bT
bU:
	fL = H
	goto bV
c:
	D = I
	goto a
bX:
	m.StepsLeft = c - 1
	h2 = Fn5340(m, l1, v, 2, R)
	a = m.M
	c = m.StepsLeft
	I = h2
	goto c
T:
	I = dj
	goto c
bW:
	m.StepsLeft = c - 1
	h1 = Fn5340(m, l1, v, 0, R)
	a = m.M
	c = m.StepsLeft
	dj = h1
	goto T
b0:
	m.StepsLeft = c - 1
	h0 = Fn5340(m, l1, v, 1, R)
	a = m.M
	c = m.StepsLeft
	I = h0
	goto c
bZ:
	hV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(hV+56))) = -541165879292
	m.StepsLeft = c - 1
	hW = Fn5341(m, l1, v, R)
	a = m.M
	c = m.StepsLeft
	if hW == 0 {
		goto b1
	}
	hX = *(*int32)(unsafe.Add(a, uint32(v)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+56)))
	if hY == 5 {
		goto b2
	}
	m.StepsLeft = c - 1
	hZ = Fn5342(m, l1, v)
	a = m.M
	c = m.StepsLeft
	I = hZ
	goto c
bY:
	hQ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(hQ+56))) = -541165879292
	di = 1
	m.StepsLeft = c - 1
	hR = Fn5343(m, l1, v, R, di)
	a = m.M
	c = m.StepsLeft
	if hR == 0 {
		goto b3
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS+56)))
	if hT == 5 {
		dj = di
		goto T
	}
	m.StepsLeft = c - 1
	hU = Fn5342(m, l1, v)
	a = m.M
	c = m.StepsLeft
	I = hU
	goto c
b3:
	I = 0
	goto c
b1:
	I = 0
	goto c
b2:
	I = 1
	goto c
bk:
	D = 1
	goto a
bl:
	at = G
	goto bm
bn:
	aY = H
	goto bo
A:
	nD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(nD)
	nE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*uint32)(unsafe.Add(a, uint32(b)+188)) = uint32(nE)
	is = m.G0
	g = is - 80
	m.G0 = g
	dz = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dz != 0 {
		goto b4
	}
	dC = 1
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dD == 0 {
		aH = dC
		goto B
	}
	dE = dD + 16
	fT = *(*int64)(unsafe.Add(a, uint32(dE)))
	if fT&25 != 8 {
		aH = dC
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(dE))) = fT&4294967278 | -541165879280
	m.StepsLeft = c - 1
	iA = Fn1951(m, l1, aG, an)
	a = m.M
	c = m.StepsLeft
	aH = iA
B:
	m.G0 = g + 80
	D = aH
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	goto A
b5:
	fR = base.I64_extend_i32_u(dn) | -498216206336
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fQ
	goto Q
b6:
	nB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(as)+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(nB)
	m.StepsLeft = c - 1
	ir = Fn5173(m, l1, aG, 2)
	a = m.M
	c = m.StepsLeft
	nC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	fQ = nC
	goto V
bp:
	dm = base.I32_wrap_i64(aY)
	switch dm {
	case 0:
		fR = at
		goto U
	case 1:
		fQ = at
		goto V
	default:
	case 12:
		goto b6
	case 13:
		goto A
	}
	m.StepsLeft = c - 1
	dn = Fn6690(m, l1, b+168, base.B2i32(dm == 10))
	a = m.M
	c = m.StepsLeft
	if dn != 0 {
		goto b5
	}
	D = 0
	goto a
bq:
	ds = dr
	goto br
bs:
	ig = *(*int32)(unsafe.Add(a, uint32(ao)))
	nA = *(*int64)(unsafe.Add(a, uint32(ig-16)))
	*(*int64)(unsafe.Add(a, uint32(an))) = nA
	goto bt
bu:
	bs = 0
	goto R
bv:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bo + 3816
	dv = *(*int32)(unsafe.Add(a, uint32(bo)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = dv
	*(*int32)(unsafe.Add(a, uint32(dv))) = Z
	*(*int32)(unsafe.Add(a, uint32(bo)+3820)) = Z
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = bq + 3936
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = dw
	*(*int32)(unsafe.Add(a, uint32(dw))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq)+3940)) = bp
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = br + 3816
	dx = *(*int32)(unsafe.Add(a, uint32(br)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = dx
	*(*int32)(unsafe.Add(a, uint32(dx))) = Z
	*(*int32)(unsafe.Add(a, uint32(br)+3820)) = Z
	goto bA
bB:
	bs = 1
	goto R
b4:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1 + 52
	it = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = it
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(dz) | -498216206336
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = g + 44
	fS = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = fS
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = fS
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l1 + 56
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 72
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iu
	nF = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = nF
	dB = g + 16
	m.StepsLeft = c - 1
	iv = Fn5157(m, l1, dB, 8637704, g+24, dB, dA)
	a = m.M
	c = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ix = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	aH = iv
	goto B
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if 3 <= uint32(aD-4) {
		goto b7
	}
	eP = 32
	n2 = *(*int64)(unsafe.Add(a, uint32(x+eP)))
	n3 = *(*int64)(unsafe.Add(a, uint32(x+24)))
	eQ = 56
	n4 = *(*int64)(unsafe.Add(a, uint32(x+eQ)))
	n5 = *(*int64)(unsafe.Add(a, uint32(x+48)))
	n6 = *(*int64)(unsafe.Add(a, uint32(x+16)))
	kR = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25378080
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + eQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b - -64
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(n6)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 72
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 76
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(n4)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 80
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(n3)
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(n2)
	m.StepsLeft = c - 1
	kS = Fn1988(m, l1, b+eP)
	a = m.M
	c = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kU
	bQ = kS
	goto O
a3:
	iS = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dK = 7
	dL = w & dK
	if dL == dK {
		goto b8
	}
	dM = dL
b9:
	m.StepsLeft = c - 1
	Fn3508(m, iS, w&-8, dM)
	a = m.M
	c = m.StepsLeft
	goto h
b8:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT<<2)+uint32(_consts[146])))
	dM = iU
	goto b9
b7:
	if aD == 1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8604405
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)))
	dQ = b + 204
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25378220
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i2
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	i3 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	dT = i3 & 48
	if dT != 0 {
		goto cb
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ab)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+4)))
	if i6&48 != 0 {
		S = ab
		goto C
	}
	ac = ab
	dV = dU
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 != 25437567 {
		S = ac
		goto C
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+672))
	jb = *(*int32)(unsafe.Add(a, uint32(dV)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	if ja == jc {
		S = ac
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if y == 0 {
		goto i
	}
	bw = y & -1048576
	jd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if jd != 0 {
		goto i
	}
	dW = bw - -64
	je = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW+int32(uint32(y)>>6)&16380-256)))))
	dX = int32(uint32(y) >> 3)
	if int32(uint32(je)>>(uint(dX)%32))&1 != 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	jf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)+8))))
	if jf != 0 {
		goto cd
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if jj == 1 {
		goto i
	}
	d1 = 1
	d2 = dX&131071 + d1
	jk = 0
	jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW+int32(uint32(d2)>>3)&32764-256)))))
	if int32(uint32(jl)>>(uint(d2)%32))&d1 == jk {
		goto i
	}
	m.StepsLeft = c - 1
	Fn3593(m, y)
	a = m.M
	c = m.StepsLeft
i:
	d3 = *(*int32)(unsafe.Add(a, uint32(y)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+4)))
	if jm&48 == 0 {
		ac = y
		dV = d3
		goto cc
	}
	S = y
C:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+4)))
	if jn&48 != 0 {
		goto W
	}
	jo = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if jo != 25436536 {
		goto W
	}
	d5 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 123, d5, 1)
	a = m.M
	c = m.StepsLeft
	aR = d5
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	by = b + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = by
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	ce = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25378240
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	z = J + 16
	r = *(*int64)(unsafe.Add(a, uint32(J+88)))
	if base.B2i32(r&4 == fU) == bz {
		goto ce
	}
	if base.B2i32(r&8 == 0) == 0 {
		goto cf
	}
	T = b + 48
	if base.B2i32(r&16 == 0) == 0 {
		goto cg
	}
	if base.B2i32(r&32 == 0) == 0 {
		goto ch
	}
	aN = b + 88
	er = b + 84
	es = b + 80
	ap = b + 72
	ak = 3
	kh = base.B2i32(r&ak == ak)
	if r&ak == ak {
		goto ci
	}
	et = 48
cj:
	cf = *(*int64)(unsafe.Add(a, uint32(z+et)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	if r&ak == ak {
		goto ck
	}
	eu = 40
cl:
	aZ = *(*int64)(unsafe.Add(a, uint32(z+eu)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if cf&-4294967296 == -541165879296 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 156
	fY = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 184
	aq = b + 136
	ki = *(*int32)(unsafe.Add(a, uint32(aq)))
	nT = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(ki-16))) = nT
	kj = *(*int32)(unsafe.Add(a, uint32(aq)))
	cg = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(kj-8))) = cg
	if cg&-4294967296 != -498216206336 {
		goto D
	}
	bH = base.I32_wrap_i64(cg)
	kk = *(*int32)(unsafe.Add(a, uint32(bH)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(km)+6)))
	if kn&2 == 0 {
		goto D
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(T)))
	if fZ&-4294967296 != -498216206336 {
		goto l
	}
	bI = base.I32_wrap_i64(fZ)
	ko = *(*int32)(unsafe.Add(a, uint32(bI)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	ey = *(*int32)(unsafe.Add(a, uint32(kp)))
	if base.B2i32(ey != 25515568)&base.B2i32(ey != 25515592) != 0 {
		goto l
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(bI+16)))
	if f0&96 != 0 {
		goto l
	}
	ez = base.I32_wrap_i64(f0)
	if ez&128|base.B2i32(ez&7 == 6) != 0 {
		goto l
	}
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(bI+32))))
	if f1 == 0 {
		goto l
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(f1))+8)))
	if kq&14 == 0 {
		goto D
	}
l:
	kr = *(*int32)(unsafe.Add(a, uint32(aq)))
	ks = *(*int32)(unsafe.Add(a, uint32(bH+56)))
	eA = *(*int32)(unsafe.Add(a, uint32(ks)+840))
	if eA != 0 {
		goto cn
	}
	eB = bH
co:
	*(*int64)(unsafe.Add(a, uint32(kr-8))) = base.I64_extend_i32_u(eB) | -498216206336
D:
	m.StepsLeft = c - 1
	eC = Fn5155(m, l1, aq, 0, ex)
	a = m.M
	c = m.StepsLeft
	if eC != 0 {
		goto cp
	}
cq:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv
	if eC != 0 {
		goto E
	}
	eD = 0
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if kw < 2 {
		B = eD
		goto b
	}
	m.StepsLeft = c - 1
	kx = Fn6741(m, l1, ap)
	a = m.M
	c = m.StepsLeft
	if kx == 0 {
		goto cr
	}
	ae = l1 + 1128
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if ae == ky {
		goto cs
	}
ct:
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(es))) = kz
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	bK = l1 + 1104
	kA = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if bK == kA {
		goto cu
	}
cv:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	kB = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if ae == kB {
		goto cw
	}
cx:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = eH
	kC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if kC == eH {
		goto cy
	}
	m.StepsLeft = c - 1
	kD = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	bN = kD
Y:
	if bN != 0 {
		goto Z
	}
	B = eD
	goto b
cb:
	i4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if i5 == 25377664 {
		aK = dR
		J = ab
		d7 = dQ
		aL = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8622339
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	jg = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dY = 7
	dZ = y & dY
	if dZ == dY {
		goto cz
	}
	d0 = dZ
cA:
	m.StepsLeft = c - 1
	Fn3508(m, jg, y&-8, d0)
	a = m.M
	c = m.StepsLeft
	goto i
cz:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh<<2)+uint32(_consts[146])))
	d0 = ji
	goto cA
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	jp = *(*int32)(unsafe.Add(a, uint32(d6)))
	if jp != 25377664 {
		goto a9
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(aJ)+792))
	*(*int32)(unsafe.Add(a, uint32(aJ)+792)) = jr + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aJ
	js = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aK = l1
	J = S
	d7 = jt
	aL = jq
	goto X
ce:
	*(*int32)(unsafe.Add(a, uint32(C))) = b + 136 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fV = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25378260
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d8
	d9 = b + 188
	bA = b + 184
	aM = b + 160
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(d8+16))))
	if ju&1 != 0 {
		goto x
	}
	ea = b + 176
	eb = b + 152
	nL = *(*int64)(unsafe.Add(a, uint32(z)+72))
	fW = 3
	fX = nL & fW
	if fX == fW {
		goto cB
	}
	ec = 40
cC:
	nM = *(*int64)(unsafe.Add(a, uint32(z+ec)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nM
	if fX == 3 {
		goto cD
	}
	m.StepsLeft = c - 1
	jw = Fn1950(m, l1, eb, ea, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	if jw != 0 {
		goto x
	}
cE:
	ed = 0
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if jx < 2 {
		aQ = ed
		goto q
	}
	ee = b + 168
	m.StepsLeft = c - 1
	jy = Fn6741(m, l1, aM)
	a = m.M
	c = m.StepsLeft
	if jy == 0 {
		goto cF
	}
	ad = l1 + 1128
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if ad == jz {
		goto cG
	}
cH:
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+1140))
	*(*int32)(unsafe.Add(a, uint32(ee))) = jA
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	bC = l1 + 1104
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if bC == jB {
		goto cI
	}
cJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if ad == jC {
		goto cK
	}
cL:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = ei
	jD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if jD == ei {
		goto cM
	}
	m.StepsLeft = c - 1
	jE = Fn5615(m, l1)
	a = m.M
	c = m.StepsLeft
	bF = jE
aa:
	if bF == 0 {
		aQ = ed
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	nN = *(*int64)(unsafe.Add(a, uint32(bG+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+184)) = uint32(nN)
	nO = *(*int64)(unsafe.Add(a, uint32(bG+80)))
	*(*uint32)(unsafe.Add(a, uint32(b)+188)) = uint32(nO)
	jF = *(*int32)(unsafe.Add(a, uint32(bG+88)))
	m.StepsLeft = c - 1
	jG = Fn1948(m, l1, d9, aM, bA, ee, int32(uint32(jF^-1)>>6)&1)
	a = m.M
	c = m.StepsLeft
	aQ = jG
	goto q
cB:
	ec = 48
	goto cC
cD:
	m.StepsLeft = c - 1
	jv = Fn1951(m, l1, eb, ea)
	a = m.M
	c = m.StepsLeft
	if jv == 0 {
		goto cE
	}
	goto x
cF:
	bF = 0
	goto aa
cG:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bB + 3816
	ef = *(*int32)(unsafe.Add(a, uint32(bB)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = ef
	*(*int32)(unsafe.Add(a, uint32(ef))) = ad
	*(*int32)(unsafe.Add(a, uint32(bB)+3820)) = ad
	goto cH
cI:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = bD + 3936
	eg = *(*int32)(unsafe.Add(a, uint32(bD)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = eg
	*(*int32)(unsafe.Add(a, uint32(eg))) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+3940)) = bC
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bE + 3816
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = eh
	*(*int32)(unsafe.Add(a, uint32(eh))) = ad
	*(*int32)(unsafe.Add(a, uint32(bE)+3820)) = ad
	goto cL
cM:
	bF = 1
	goto aa
cf:
	jH = *(*int32)(unsafe.Add(a, uint32(J)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	ej = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(J+96)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	if ej != jM {
		goto n
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ej != jN {
		goto a8
	}
	ai = 3
	jO = base.B2i32(r&ai == ai)
	if r&ai == ai {
		goto cN
	}
	ek = 48
cO:
	nP = int64(*(*uint32)(unsafe.Add(a, uint32(z+ek))))
	if r&ai == ai {
		goto cP
	}
	el = 40
cQ:
	nQ = *(*int64)(unsafe.Add(a, uint32(z+el)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nQ
	jP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(J)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	em = *(*int32)(unsafe.Add(a, uint32(J+96)))
	jT = *(*int32)(unsafe.Add(a, uint32(em)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	if jS != jV {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l1 + 12
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 260
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jW
	m.StepsLeft = c - 1
	jX = Fn5322(m, l1, b+268, base.B2i32(nP != 2), b+144)
	a = m.M
	c = m.StepsLeft
	jY = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1
	B = jX
	goto b
cN:
	ek = 40
	goto cO
cP:
	el = 48
	goto cQ
cg:
	aj = 3
	j2 = base.B2i32(r&aj == aj)
	if r&aj == aj {
		goto cR
	}
	en = 40
cS:
	nR = *(*int64)(unsafe.Add(a, uint32(z+en)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(z)+80))
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(nS)
	if r&aj == aj {
		goto cT
	}
	eo = 48
cU:
	j3 = *(*int32)(unsafe.Add(a, uint32(z+eo)))
	A = b + 56
	switch j3 - 4 {
	case 0:
		goto cV
	case 1, 5:
		goto cW
	case 2:
		goto cX
	case 3:
		goto cY
	case 4:
		goto cZ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606721
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	en = 48
	goto cS
cT:
	eo = 40
	goto cU
d:
	B = K
	goto b
cW:
	m.StepsLeft = c - 1
	kg = Fn5340(m, l1, A, 2, T)
	a = m.M
	c = m.StepsLeft
	K = kg
	goto d
ab:
	K = eq
	goto d
cV:
	m.StepsLeft = c - 1
	kf = Fn5340(m, l1, A, 0, T)
	a = m.M
	c = m.StepsLeft
	eq = kf
	goto ab
cZ:
	m.StepsLeft = c - 1
	ke = Fn5340(m, l1, A, 1, T)
	a = m.M
	c = m.StepsLeft
	K = ke
	goto d
cY:
	j9 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(j9+56))) = -541165879292
	m.StepsLeft = c - 1
	ka = Fn5341(m, l1, A, T)
	a = m.M
	c = m.StepsLeft
	if ka == 0 {
		goto c0
	}
	kb = *(*int32)(unsafe.Add(a, uint32(A)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+56)))
	if kc == 5 {
		goto c1
	}
	m.StepsLeft = c - 1
	kd = Fn5342(m, l1, A)
	a = m.M
	c = m.StepsLeft
	K = kd
	goto d
cX:
	j4 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(j4+56))) = -541165879292
	ep = 1
	m.StepsLeft = c - 1
	j5 = Fn5343(m, l1, A, T, ep)
	a = m.M
	c = m.StepsLeft
	if j5 == 0 {
		goto c2
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(A)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6+56)))
	if j7 == 5 {
		eq = ep
		goto ab
	}
	m.StepsLeft = c - 1
	j8 = Fn5342(m, l1, A)
	a = m.M
	c = m.StepsLeft
	K = j8
	goto d
c2:
	K = 0
	goto d
c0:
	K = 0
	goto d
c1:
	K = 1
	goto d
ch:
	B = 1
	goto b
ci:
	et = 40
	goto cj
ck:
	eu = 48
	goto cl
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	n0 = *(*int64)(unsafe.Add(a, uint32(bO+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(n0)
	n1 = *(*int64)(unsafe.Add(a, uint32(bO+80)))
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(n1)
	kP = *(*int32)(unsafe.Add(a, uint32(bO+88)))
	m.StepsLeft = c - 1
	kQ = Fn1948(m, l1, er, ap, aN, es, int32(uint32(kP^-1)>>6)&1)
	a = m.M
	c = m.StepsLeft
	B = kQ
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f5
	goto Z
c3:
	kN = *(*int32)(unsafe.Add(a, uint32(z)+80))
	nY = *(*int64)(unsafe.Add(a, uint32(kN+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(nY)
	m.StepsLeft = c - 1
	kO = Fn5173(m, l1, aN, 2)
	a = m.M
	c = m.StepsLeft
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	f5 = nZ
	goto ac
E:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	nV = *(*int64)(unsafe.Add(a, uint32(eI+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(nV)
	nW = *(*int64)(unsafe.Add(a, uint32(eI+72)))
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(nW)
	kE = m.G0
	h = kE - 80
	m.G0 = h
	eJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if eJ != 0 {
		goto c4
	}
	eM = 1
	eN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eN == 0 {
		aO = eM
		goto F
	}
	eO = eN + 16
	f4 = *(*int64)(unsafe.Add(a, uint32(eO)))
	if f4&25 != 8 {
		aO = eM
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(eO))) = f4&4294967278 | -541165879280
	m.StepsLeft = c - 1
	kM = Fn1951(m, l1, aN, ap)
	a = m.M
	c = m.StepsLeft
	aO = kM
F:
	m.G0 = h + 80
	B = aO
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f2
	goto E
c5:
	f2 = base.I64_extend_i32_u(ew) | -498216206336
	goto ad
cm:
	ev = base.I32_wrap_i64(cf)
	switch ev {
	case 0:
		f2 = aZ
		goto ad
	case 1:
		f5 = aZ
		goto ac
	default:
	case 12:
		goto c3
	case 13:
		goto E
	}
	m.StepsLeft = c - 1
	ew = Fn6690(m, l1, b - -64, base.B2i32(ev == 10))
	a = m.M
	c = m.StepsLeft
	if ew != 0 {
		goto c5
	}
	B = 0
	goto b
cn:
	eB = eA
	goto co
cp:
	kt = *(*int32)(unsafe.Add(a, uint32(aq)))
	nU = *(*int64)(unsafe.Add(a, uint32(kt-16)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = nU
	goto cq
cr:
	bN = 0
	goto Y
cs:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bJ + 3816
	eE = *(*int32)(unsafe.Add(a, uint32(bJ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = eE
	*(*int32)(unsafe.Add(a, uint32(eE))) = ae
	*(*int32)(unsafe.Add(a, uint32(bJ)+3820)) = ae
	goto ct
cu:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = bL + 3936
	eF = *(*int32)(unsafe.Add(a, uint32(bL)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = eF
	*(*int32)(unsafe.Add(a, uint32(eF))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+3940)) = bK
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bM + 3816
	eG = *(*int32)(unsafe.Add(a, uint32(bM)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = eG
	*(*int32)(unsafe.Add(a, uint32(eG))) = ae
	*(*int32)(unsafe.Add(a, uint32(bM)+3820)) = ae
	goto cx
cy:
	bN = 1
	goto Y
c4:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1 + 52
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = kF
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(eJ) | -498216206336
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = h + 44
	f3 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = f3
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = f3
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = l1 + 56
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 72
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = kG
	nX = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = nX
	eL = h + 16
	m.StepsLeft = c - 1
	kH = Fn5157(m, l1, eL, 8637704, h+24, eL, eK)
	a = m.M
	c = m.StepsLeft
	kI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kL
	aO = kH
	goto F
a7:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1 + 52
	kW = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = kW
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(eS) | -498216206336
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = i + 44
	f6 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = f6
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = f6
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = l1 + 56
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 72
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = kX
	n9 = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = n9
	eU = i + 16
	m.StepsLeft = c - 1
	kY = Fn5157(m, l1, eU, 8637704, i+24, eU, eT)
	a = m.M
	c = m.StepsLeft
	kZ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k2
	aP = kY
	goto y
a5:
	k8 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	eY = k8
	goto a6
a4:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1 + 52
	lh = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = lh
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(eZ) | -498216206336
	li = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = j + 44
	f8 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = f8
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = f8
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = l1 + 56
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(e0)
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 72
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = li
	oe = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = oe
	e1 = j + 16
	m.StepsLeft = c - 1
	lj = Fn5157(m, l1, e1, 8637704, j+24, e1, e0)
	a = m.M
	c = m.StepsLeft
	lk = *(*int32)(unsafe.Add(a, uint32(j)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(lm))) = ln
	aS = lj
	goto w
aA:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = bS + 3936
	e5 = *(*int32)(unsafe.Add(a, uint32(bS)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = e5
	*(*int32)(unsafe.Add(a, uint32(e5))) = a1
	*(*int32)(unsafe.Add(a, uint32(bS)+3940)) = a1
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = bT + 3816
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = e6
	*(*int32)(unsafe.Add(a, uint32(e6))) = a0
	*(*int32)(unsafe.Add(a, uint32(bT)+3820)) = a0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25511640
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(lC)+584))
	if bU == 0 {
		goto aQ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lE = *(*int32)(unsafe.Add(a, uint32(bU)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.StepsLeft = c - 1
	m.T0[lF].(func(*base.Module, int32, int32, int32))(m, bU, lD+72, d+16)
	a = m.M
	c = m.StepsLeft
	goto aF
aG:
	lI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	e7 = lI
	goto aH
ae:
	mt = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(mt))) = fy
	goto r
aI:
	lN = *(*int32)(unsafe.Add(a, uint32(d)+80))
	fy = lN
	goto ae
c6:
	fx = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if base.B2i32(lS != 0)|base.B2i32(uint32(lR) < uint32(lQ)) != 0 {
		goto aP
	}
	fy = fx
	goto ae
c7:
	mh = m.G1
	fs = 40
	*(*int32)(unsafe.Add(a, uint32(mh+fs))) = b7
	ft = 8530192
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi+fs)))
	m.StepsLeft = c - 1
	fu = Fn927(m, mj)
	a = m.M
	c = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, _consts[158]))
	if mk < 0 {
		goto c8
	}
	m.StepsLeft = c - 1
	ml = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	fv = ml
c9:
	mm = *(*int32)(unsafe.Add(a, _consts[159]))
	mn = *(*int32)(unsafe.Add(a, _consts[160]))
	mo = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if mo == 0 {
		goto da
	}
	m.StepsLeft = c - 1
	mp = Fn1018(m, ft)
	a = m.M
	c = m.StepsLeft
	ca = 25925896
	m.StepsLeft = c - 1
	mq = Fn985(m, ft, mp, 1, ca)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, ca)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, ca)
	a = m.M
	c = m.StepsLeft
da:
	m.StepsLeft = c - 1
	mr = Fn1018(m, fu)
	a = m.M
	c = m.StepsLeft
	fw = 25925896
	m.StepsLeft = c - 1
	ms = Fn985(m, fu, mr, 1, fw)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, fw)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[160])) = mn
	*(*int32)(unsafe.Add(a, _consts[159])) = mm
	if base.B2i32(fv == 0) == 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	lQ = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	lR = *(*int32)(unsafe.Add(a, uint32(bY)+44))
	lS = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	E = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bZ = 0
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	fc = aV & 128
	lT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fd = aV & 15
	if fd == bZ {
		b1 = bZ
		b2 = bZ
		goto G
	}
	fe = m.G1
	aW = fe + 52
	lU = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if lU != ff&1073741823 {
		b6 = 63
		goto H
	}
	if aV&3 != 1 {
		goto af
	}
	fg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if fg == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = fg - 1
	b7 = 0
dd:
	if b7 != 0 {
		goto c7
	}
	lX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if lX != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if fa != fm {
		goto dg
	}
dh:
	m.G0 = s + 32
	goto c6
H:
	b7 = b6
	goto dd
G:
	b3 = E + 4
di:
	ga++
	if ga&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	lV = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b3))), base.Ui32(b4), base.Ui32(b1)))
	if b4 != lV {
		goto di
	}
	b5 = 0
	if base.B2i32(fd == b5)|base.B2i32(fc == b5) == b5 {
		goto dj
	}
dk:
	aX = 0
	if base.B2i32(lT == aX)&base.B2i32(aX <= b4) != 0 {
		b6 = aX
		goto H
	}
	lW = base.AtomicNotify(m, b3, int32(0), int32(1))
	b6 = aX
	goto H
af:
	if fc != 0 {
		goto dl
	}
dm:
	fh = ff << 1 & (aV << 29) >> 31 & 2147483647
	fi = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(fi))) = b0
	if b0 == fe+124 {
		b1 = fh
		b2 = aW
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b0-4))) = fi
	b1 = fh
	b2 = aW
	goto G
dl:
	*(*int32)(unsafe.Add(a, uint32(aW)+80)) = E + 16
	goto dm
dj:
	*(*int32)(unsafe.Add(a, uint32(b2)+80)) = 0
	goto dk
de:
	fj = 0
	b8 = fj
	fk = fj
dn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+b8)))
	l2 = *(*int32)(unsafe.Add(a, _consts[164]))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+324))
	m.StepsLeft = c - 1
	m.T0[l3].(func(*base.Module, int32))(m, lZ)
	a = m.M
	c = m.StepsLeft
	fl = fk + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if uint32(fl) < uint32(l4) {
		b8 = b8 + 4
		fk = fl
		goto dn
	}
	goto df
dg:
	m.StepsLeft = c - 1
	Fn1062(m, fm)
	a = m.M
	c = m.StepsLeft
	goto dh
aK:
	fq = 0
	goto aL
aN:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto aO
c8:
	fv = 0
	goto c9
db:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto dc
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hZ, e, h0, dO, aK, o, dP, dQ, h1, h2, h3, h4, bc, b7, h5 int32
	var G, h6, h7, h8, h9, b8, aq, ia, ib, ic, id, dR, ie, ig, ih, b9 int32
	var ii, dS, dT, ca, ij, ik, ar, dU, il, i, im, in, io, ip, iq, ir int32
	var is, it, dV, iu, dW, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, H, as, iH, dX, iI, dY, cb, dZ, p, d0, iJ, d1, iK, cc, cd int32
	var j, k, iL, iM, iN, d2, iO, iP, iQ, iR, d3, iS, y, ce, iT, c int32
	var iU, d4, aL, iV, iW, l, iX, d5, bd, iY, d6, iZ, i0, cf, i1, i2 int32
	var i3, d7, at, i4, d8, aM, s, cg, ch, i5, d9, aN, ci, cj, i6, ea int32
	var eb, ck, ec, ed, ee, ef, cl, eg, cm, i7, eh, ei, ej, ek, N, I int32
	var i8, el, i9, em, ja, en, jb, eo, jc, jd, je, ep, jf, eq, ac, cn int32
	var jg, jh, er, ji, jj, es, be, jk, et, jl, jm, co, jn, jo, eu, V int32
	var jp, ev, aO, ew, au, jq, jr, js, jt, ju, aP, ex, ey, ez, eA, cp int32
	var aQ, jv, jw, eB, jx, jy, eC, bf, jz, eD, jA, jB, cq, jC, jD, eE int32
	var av, jE, eF, aR, O, ad, jF, jG, P, jH, jI, jJ, jK, jL, eG, eH int32
	var cr, eI, eJ, eK, cs, eL, eM, ct, jM, eN, eO, eP, eQ, Q, J, jN int32
	var eR, jO, eS, jP, eT, jQ, eU, jR, jS, jT, eV, jU, eW, jV, jW, jX int32
	var cu, W, jY, jZ, ae, j0, j1, bg, j2, eX, j3, j4, cv, j5, j6, aw int32
	var j7, f, bh, j8, eY, aS, E, ax, af, R, j9, eZ, aT, e0, ka, cw int32
	var e1, e2, e3, e4, kb, ag, bi, cx, e5, bj, aU, e6, bk, bl, e7, kc int32
	var e8, e9, fa, bm, bn, fb, kd, fc, fd, bo, ke, fe, cy, kf, ff, fg int32
	var fh, fi, cz, fj, fk, bp, aV, fl, aW, fm, kg, cA, fn, fo, fp, fq int32
	var kh, ah, bq, cB, fr, br, aX, fs, bs, bt, ft, ki, fu, fv, fw, bu int32
	var bv, fx, kj, fy, fz, bw, kk, fA, cC, kl, fB, fC, fD, fE, cD, aY int32
	var bx, ai, ay, km, cE, fF, cF, fG, kn, cG, fH, fI, fJ, fK, fL, fM int32
	var ko, aj, by, cH, fN, bz, aZ, fO, bA, bB, fP, kp, fQ, fR, fS, bC int32
	var bD, fT, kq, fU, fV, bE, kr, cI, cJ, fW, fX, fY, fZ, ks, cK, cL int32
	var kt, f0, f1, cM, bF, bG, cN, bH, f2, ku, f3, cO, f4, f5, f6, f7 int32
	var f8, f9, kv, ak, bI, cP, ga, bJ, a0, gb, bK, bL, gc, kw, gd, ge int32
	var gf, bM, bN, gg, kx, gh, gi, bO, ky, cQ, cR, gj, gk, gl, gm, kz int32
	var cS, gn, cT, kA, gp, gq, z, gr, kB, bP, kC, a1, kD, kE, cU, bQ int32
	var cV, cW, F, gs, cX, cY, cZ, c0, c1, c2, c3, c4, kF, gt, kG, gu int32
	var c5, X, kH, kI, gv, gw, gx, gy, bR, a2, kJ, gz, gA, kK, gB, gC int32
	var kL, kM, gD, az, aA, aB, al, aC, aD, aE, aF, aG, aH, a3, aI, gE int32
	var c6, g, B, d, t, C, r, n, D, u, v, w, kN, kO, kP, gF int32
	var q, kQ, gG, kR, kS, a4, kT, gH, kU, kV, kW, gI, c7, kX, kY, c8 int32
	var kZ, k0, gJ, gK, gL, k1, gM, k2, k3, a5, k4, gN, k5, k6, k7, gO int32
	var c9, k8, k9, da, la, lb, gP, gQ, lc, gR, bS, ld, le, gS, lf, K int32
	var lg, lh, bT, li, gT, db, dc, lj, lk, am, ll, lm, gU, dd, ln, lo int32
	var de, lp, lq, bU, gV, a6, lr, gW, ls, lt, lu, gX, df, lv, lw, dg int32
	var lx, ly, gY, gZ, lz, lA, lB, lC, lD, lE, dh, lF, S, g0, g1, lG int32
	var lH, lI, g2, lJ, lK, lL, a7, lM, g3, lN, lO, lP, g4, di, lQ, lR int32
	var dj, lS, lT, g5, g6, lU, lV, g7, dk, lW, T, g8, g9, lX, lY, lZ int32
	var ha, l3, l4, l5, l6, a8, l7, hb, l8, l9, ma, hc, dl, mb, mc, dm int32
	var md, me, hd, he, hf, mf, mg, mh, mi, mj, mk, ml, hg, mm, a9, hh int32
	var mn, A, bV, hi, bW, dn, hj, bX, do, bY, dp, mo, dq, mp, bZ, hk int32
	var mq, hl, mr, b0, dr, hm, ds, dt, hn, ho, du, ms, b1, hp, mt, hq int32
	var mu, dv, dw, mv, dx, dy, hr, hs, ht, mw, hu, dz, dA, ba, mx, hv int32
	var dB, my, hw, mz, mA, hx, mB, b2, mC, hy, hz, mD, hA, mE, mF, bb int32
	var mG, hB, mH, mI, mJ, hC, dC, mK, mL, dD, mM, mN, hD, hE, mO, dE int32
	var mP, mQ, L, mR, mS, dF, mT, mU, mV, mW, hF, dG, hG, U, hH, b3 int32
	var b4, dH, mX, mY, hI, hJ, x, an, ao, Y, hK, dI, hL, b5, hM, hN int32
	var mZ, dJ, hO, Z, b6, m0, m1, m2, m3, hP, hQ, hR, hS, aa, aJ, m4 int32
	var m5, hT, hU int32
	var m6, dK, hV, m7, hW, dL, m8, ab, ap, dM, dN, hX, hY, m9, na, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn int64
	_, _, _, _, _, _ = kT, k4, lr, lM, l7, mG
	h = 0
	hZ = m.G0
	e = hZ - 288
	m.G0 = e
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m6 != -506806140923 {
		goto aq
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = e + 276
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = 0
	aK = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = h0
	o = e + 284
	dP = l2 + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+l1<<3)))
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dQ != h1 {
		goto ar
	}
as:
	if l1 != 0 {
		goto at
	}
	bc = 8637704
au:
	dK = *(*int64)(unsafe.Add(a, uint32(bc)))
	hV = dK & -4294967296
	if hV != -489626271744 {
		goto av
	}
	as = base.I32_wrap_i64(dK)
q:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if iH&16 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	dY = Fn5955(m, as, l0)
	a = m.M
	b = m.StepsLeft
	cb = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = cb
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 264
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = dZ
	if dY == 0 {
		hP = e
		hQ = dZ
		hR = cb
		hS = h
		goto ax
	}
	p = cb
	d0 = e + 272
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = e + 252
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = iJ
	if uint32(l1) < 2 {
		goto r
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dN = dM & -4294967296
	if dN == -523986010112 {
		goto r
	}
	if dN == -498216206336 {
		goto az
	}
	if dM&-17179869184 == -532575944704 {
		goto aA
	}
	m.StepsLeft = b - 1
	iK = Fn6871(m, l0, l2+24)
	a = m.M
	b = m.StepsLeft
	cc = iK
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = cc
	if cc != 0 {
		goto r
	}
	Z = e
	b6 = h
s:
	m0 = *(*int32)(unsafe.Add(a, uint32(Z)+252))
	m1 = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(Z)+264))
	m3 = *(*int32)(unsafe.Add(a, uint32(Z)+268))
	hP = Z
	hQ = m3
	hR = m2
	hS = b6
ax:
	*(*int32)(unsafe.Add(a, uint32(hR))) = hQ
	aa = hP
	aJ = hS
h:
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+276))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+280))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m5
	hT = aa
	hU = aJ
aC:
	m.G0 = hT + 288
	m.StepsLeft = b
	return hU
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8515863
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, e+16, 1)
	a = m.M
	b = m.StepsLeft
	hT = e
	hU = h
	goto aC
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 84
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = dO
	m.StepsLeft = b - 1
	h2 = Fn6852(m, l0, e+92, 54, o)
	a = m.M
	b = m.StepsLeft
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h4
	if h2 == 0 {
		aa = e
		aJ = h
		goto h
	}
	goto as
at:
	bc = dP
	goto au
av:
	if hV != -498216206336 {
		m.StepsLeft = b - 1
		Fn11038(m, l0, 538, 0, 1)
		a = m.M
		b = m.StepsLeft
		aa = e
		aJ = h
		goto h
	}
	b7 = base.I32_wrap_i64(dK)
	h5 = m.G0
	G = h5 - 16
	m.G0 = G
	h6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if h8 == 25529704 {
		goto aD
	}
	b8 = b7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aq = Fn5120(m, b8)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto aF
	}
aG:
	if aq == 0 {
		goto aH
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aq)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if ic != 25529704 {
		ar = 0
		goto t
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(G)+12)) = uint32(m7)
	id = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G + 4
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = id
	dR = 3
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.StepsLeft = b - 1
	ih = Fn6433(m, ig, l0, G+12)
	a = m.M
	b = m.StepsLeft
	if ih == 0 {
		ca = dR
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ii&16 == 0 {
		goto aI
	}
	dT = b9
aJ:
	ca = dT
J:
	ij = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(ij))) = ik
	ar = ca
t:
	m.G0 = G + 16
	if ar&1 != 0 {
		aa = e
		aJ = h
		goto h
	}
	if ar != 0 {
		as = ar
		goto q
	}
	hW = *(*int64)(unsafe.Add(a, uint32(bc)))
	if hW&-4294967296 == -489626271744 {
		goto aK
	}
	il = m.G0
	i = il - 16
	m.G0 = i
	dL = *(*int64)(unsafe.Add(a, uint32(bc)))
	if dL&-4294967296 == -498216206336 {
		goto aL
	}
	ab = dL
aM:
	ap = ab & -4294967296
	if ap != -541165879296 {
		goto aN
	}
	m.StepsLeft = b - 1
	iq = Fn1778(m, l0, base.I32_wrap_i64(ab), 0)
	a = m.M
	b = m.StepsLeft
	H = iq
f:
	m.G0 = i + 16
	if H != 0 {
		as = H
		goto q
	}
	aa = e
	aJ = h
	goto h
aD:
	h9 = *(*int32)(unsafe.Add(a, uint32(b7+16)))
	ar = h9
	goto t
aF:
	if b8 != aq {
		b8 = aq
		goto aE
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, 0)
	a = m.M
	b = m.StepsLeft
	ar = 3
	goto t
aI:
	m.StepsLeft = b - 1
	dS = Fn5955(m, b9, l0)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		ca = dR
		goto J
	}
	dT = dS
	goto aJ
aK:
	dU = base.I32_wrap_i64(hW)
	if dU != 0 {
		as = dU
		goto q
	}
	aa = e
	aJ = h
	goto h
aO:
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[148])))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+1300))
	H = iG
	goto f
aP:
	iC = *(*int32)(unsafe.Add(a, uint32(i)))
	iD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	H = 0
	goto f
aL:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 52
	im = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = im
	m.StepsLeft = b - 1
	in = Fn6869(m, l0, 3, i+8)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		goto aP
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	io = *(*int32)(unsafe.Add(a, uint32(i)))
	ip = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	ab = m8
	goto aM
aQ:
	if uint64(ab) <= 18446743528248705023 {
		goto aR
	}
	if ap <= -493921239041 {
		goto aS
	}
	if ap != -493921239040 {
		goto aT
	}
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(ab)
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 32
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = iv
	m.StepsLeft = b - 1
	iw = Fn5390(m, l0, i+8, 10)
	a = m.M
	b = m.StepsLeft
	ix = *(*int32)(unsafe.Add(a, uint32(i)))
	iy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	H = iw
	goto f
aN:
	if ap != -489626271744 {
		goto aQ
	}
	H = base.I32_wrap_i64(ab)
	goto f
aR:
	m.StepsLeft = b - 1
	ir = Fn1790(m, l0, base.F64_reinterpret_i64(ab), 10)
	a = m.M
	b = m.StepsLeft
	H = ir
	goto f
K:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[148])))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+2112))
	H = iB
	goto f
aS:
	if ap == -532575944704 {
		goto aO
	}
	if ap != -515396075520 {
		goto K
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[148])))
	if base.I32_wrap_i64(ab) != 0 {
		goto aU
	}
	dV = 544
aV:
	iu = *(*int32)(unsafe.Add(a, uint32(it+dV)))
	H = iu
	goto f
aU:
	dV = 1876
	goto aV
aT:
	if ap != -485331304448 {
		goto K
	}
	dW = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, dW)
	a = m.M
	b = m.StepsLeft
	H = dW
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = as
	dX = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = dX
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 264
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = iI
	p = dX
	d0 = e + 272
	goto ay
aW:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8601389
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hX = 0
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = hX
	hY = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = hY
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = hX
	cd = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+192)) = uint16(cd)
	*(*int64)(unsafe.Add(a, uint32(e)+232)) = hY
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = cd
	j = e + 208
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = j
	k = e + 240
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = k
	m.StepsLeft = b - 1
	iL = Fn7572(m, l0, d0, e+176)
	a = m.M
	b = m.StepsLeft
	if iL == cd {
		x = e
		an = j
		ao = k
		Y = h
		goto g
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	if uint32(iM) < 5 {
		goto L
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d2 = *(*int32)(unsafe.Add(a, uint32(iN)+84))
	if d2 == 0 {
		goto L
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32, int32))(m, iP, 4)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	Fn2187(m, e+84, e+176)
	a = m.M
	b = m.StepsLeft
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+86)))
	if iQ == 0 {
		goto aX
	}
	iS = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if iS != 0 {
		goto aY
	}
	dG = l0
	hG = l2
	U = e
	hH = o
	b3 = j
	b4 = k
	dH = h
aZ:
	m.StepsLeft = b - 1
	Fn2195(m, U+84, U+176)
	a = m.M
	b = m.StepsLeft
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+86)))
	if mX == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	hJ = Fn7637(m, dG, hH, U+176)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		x = U
		an = b3
		ao = b4
		Y = dH
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(hG))) = base.I64_extend_i32_u(hJ) | -498216206336
	x = U
	an = b3
	ao = b4
	Y = 1
g:
	hK = *(*int32)(unsafe.Add(a, uint32(x)+248))
	*(*int32)(unsafe.Add(a, uint32(x)+248)) = 0
	if hK != 0 {
		goto a1
	}
a2:
	dI = *(*int32)(unsafe.Add(a, uint32(x)+228))
	hL = *(*int32)(unsafe.Add(a, uint32(x)+232))
	if hL != 0 {
		goto a3
	}
	dJ = dI
a4:
	if dJ != ao {
		goto a5
	}
a6:
	hO = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if hO == an {
		Z = x
		b6 = Y
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, hO)
	a = m.M
	b = m.StepsLeft
	Z = x
	b6 = Y
	goto s
az:
	cc = base.I32_wrap_i64(dM)
	goto aB
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8428180
	if dN == -532575944704 {
		goto a7
	}
	d1 = 8529440
a8:
	*(*int32)(unsafe.Add(a, uint32(e))) = d1
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, e, 1)
	a = m.M
	b = m.StepsLeft
	Z = e
	b6 = h
	goto s
a7:
	d1 = 8480040
	goto a8
aX:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if iR != 0 {
		goto a9
	}
	d3 = 531
ba:
	m.StepsLeft = b - 1
	Fn11038(m, l0, d3, 0, 1)
	a = m.M
	b = m.StepsLeft
	x = e
	an = j
	ao = k
	Y = h
	goto g
a9:
	d3 = 532
	goto ba
aY:
	y = e + 176
	ce = 0
	iT = m.G0
	c = iT - 128
	m.G0 = c
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d4 = c + 116
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ce
	aL = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d4
	l = e + 260
	m.StepsLeft = b - 1
	iX = Fn7688(m, l0, l, iW+984, c+72)
	a = m.M
	b = m.StepsLeft
	if iX != 0 {
		goto bb
	}
bc:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i0
	g = l0
	B = l2
	d = e
	t = c
	C = ce
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
b:
	kN = *(*int32)(unsafe.Add(a, uint32(t)+116))
	kO = *(*int32)(unsafe.Add(a, uint32(t)+120))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kO
	m.G0 = t + 128
	if C == 0 {
		x = d
		an = u
		ao = v
		Y = w
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = d + 88
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = g | 1
	gF = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gF
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g + 56
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = kP
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = r
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = q
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gG = d + 72
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gG
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = kQ
	m.StepsLeft = b - 1
	kR = Fn7687(m, g, n, q, d+80)
	a = m.M
	b = m.StepsLeft
	if kR == q {
		dF = q
		goto u
	}
	kS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if kS != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = r
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = gL
	k1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gM = d + 60
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gM
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k1
	m.StepsLeft = b - 1
	k2 = Fn7687(m, g, n, 1, d+68)
	a = m.M
	b = m.StepsLeft
	if k2 == gL {
		L = q
		goto d
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if k3 != 0 {
		goto bf
	}
bg:
	lc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gR = d + 48
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gR
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(g)+112))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[148])))
	gS = d + 56
	lf = m.G0
	K = lf - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g + 24
	lg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = K + 4
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = lg
	m.StepsLeft = b - 1
	lh = Fn7688(m, g, n, le+584, K+12)
	a = m.M
	b = m.StepsLeft
	if lh == bS {
		dc = bS
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bT == 0 {
		goto bh
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if li&16 != 0 {
		db = bT
		goto v
	}
	m.StepsLeft = b - 1
	gT = Fn5955(m, bT, g)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		db = gT
		goto v
	}
	dc = 0
M:
	lj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk
	m.G0 = K + 16
	if dc == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if am == 0 {
		goto N
	}
	ll = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ll != 1 {
		bU = am
		goto O
	}
	lm = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(am)))
	if gU&64 != 0 {
		goto bi
	}
	dd = lm
bj:
	if gU&1024 != 0 {
		goto bk
	}
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	de = lo
bl:
	if de&65528 != 48 {
		bU = am
		goto O
	}
	lp = *(*int32)(unsafe.Add(a, uint32(de<<2)+uint32(_consts[165])))
	m.StepsLeft = b - 1
	lq = Fn5977(m, g, lp, 3, 0)
	a = m.M
	b = m.StepsLeft
	bU = lq
O:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bU
	if bU == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	gV = Fn7702(m, g, 4, gS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gV
	if gV == 0 {
		goto k
	}
	a6 = d + 84
	lr = 8402388
	gW = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	if gW == ls {
		goto bm
	}
	gX = gW
bn:
	df = gX + 1
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = df
	if df != 0 {
		goto bo
	}
	gY = 0
	m.StepsLeft = b - 1
	Fn10874(m, gY, gY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cf
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i2
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 0
	i3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+107)) = uint8(i3)
	d7 = c + 108
	at = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if at != 0 {
		goto bp
	}
	cn = h
bq:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	er = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = er
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ji
	m.StepsLeft = b - 1
	jj = Fn7688(m, l0, l, jh+1608, c+72)
	a = m.M
	b = m.StepsLeft
	if jj != 0 {
		goto br
	}
bs:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jm
	g = l0
	B = l2
	d = e
	t = c
	C = er
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
bb:
	d5 = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bd == d5 {
		cf = d5
		goto w
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if iY&16 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	d6 = Fn5955(m, bd, l0)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		cf = d6
		goto w
	}
	goto bc
bt:
	cf = bd
	goto w
l:
	m.StepsLeft = b - 1
	c6 = Fn5450(m, l0, at, 34)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8517546
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c+48, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	g = l0
	B = l2
	d = e
	t = c
	C = 0
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
bp:
	i4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if d8&64 != 0 {
		goto bv
	}
	aM = i4
bw:
	s = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if d8&1024 != 0 {
		goto bx
	}
	if base.B2i32(int32(1)<<(uint(s)%32)&492 == 0)|base.B2i32(8 < uint32(s)) != 0 {
		goto l
	}
	if aM != 0 {
		goto by
	}
	aN = 2
bz:
	ci = s << 1
	cj = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(cj+aN))))
	if 26 <= uint32((i6&65503-65)&65535) {
		goto l
	}
	ea = cj + 2
	if ci != ea {
		cj = ea
		goto bA
	}
	if s == 0 {
		goto bB
	}
	eb = c + 107
	ck = ci - 2
	ec = 14
	if ck&ec != ec {
		goto bC
	}
	ej = eb
	ek = aN
bD:
	if uint32(ck) < 14 {
		ac = s
		goto i
	}
	N = ej
	I = ek
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(N+1))) = uint8(i8)
	el = 2
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(I+el))))
	*(*uint8)(unsafe.Add(a, uint32(N+el))) = uint8(i9)
	em = 4
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(I+em))))
	*(*uint8)(unsafe.Add(a, uint32(N+3))) = uint8(ja)
	en = 6
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(I+en))))
	*(*uint8)(unsafe.Add(a, uint32(N+em))) = uint8(jb)
	eo = 8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(I+eo))))
	*(*uint8)(unsafe.Add(a, uint32(N+5))) = uint8(jc)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(I+10))))
	*(*uint8)(unsafe.Add(a, uint32(N+en))) = uint8(jd)
	je = int32(*(*uint8)(unsafe.Add(a, uint32(I+12))))
	*(*uint8)(unsafe.Add(a, uint32(N+7))) = uint8(je)
	ep = N + eo
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(I+14))))
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(jf)
	eq = I + 16
	if eq != aN+ci {
		N = ep
		I = eq
		goto bE
	}
	ac = s
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+107)) = uint8(ac)
	cn = ac
	goto bq
bv:
	aM = at + 8
	goto bw
bx:
	if base.B2i32(int32(1)<<(uint(s)%32)&492 == 0)|base.B2i32(8 < uint32(s)) != 0 {
		goto l
	}
	if aM != 0 {
		goto bF
	}
	cg = 1
bG:
	ch = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+ch))))
	if 26 <= uint32((i5&223-65)&255) {
		goto l
	}
	d9 = ch + 1
	if s != d9 {
		ch = d9
		goto bH
	}
	if s == 0 {
		goto bI
	}
	if s == 0 {
		ac = s
		goto i
	}
	base.MemoryCopy(m, d7, cg, s)
	ac = s
	goto i
bF:
	cg = aM
	goto bG
bI:
	ac = 0
	goto i
by:
	aN = aM
	goto bz
bB:
	ac = 0
	goto i
bC:
	ed = 1
	ee = eb
	ef = 0 - (int32(uint32(ck)>>(uint(ed)%32))+ed)&7
	cl = aN
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 1
	cm = ee + eg
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(i7)
	eh = cl + 2
	ei = ef + eg
	if ei != 0 {
		ee = cm
		ef = ei
		cl = eh
		goto bJ
	}
	ej = cm
	ek = eh
	goto bD
x:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = co
	jn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jo
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eu
	V = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if V == eu {
		aQ = h
		goto P
	}
	jp = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if ev&64 != 0 {
		goto bK
	}
	aO = jp
bL:
	ew = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ev&1024 != 0 {
		goto bM
	}
	if ew != 4 {
		goto e
	}
	if aO != 0 {
		goto bN
	}
	aP = 2
bO:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if 25 < uint32((ex&65503-65)&65535) {
		goto e
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+2)))
	if 25 < uint32((ey&65503-65)&65535) {
		goto e
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	if 25 < uint32((ez&65503-65)&65535) {
		goto e
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+6)))
	if 25 < uint32((eA&65503-65)&65535) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(eA)
	*(*uint8)(unsafe.Add(a, uint32(c)+102)) = uint8(ez)
	*(*uint8)(unsafe.Add(a, uint32(c)+101)) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(ex)
	aQ = 4
P:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eB
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jx
	m.StepsLeft = b - 1
	jy = Fn7688(m, l0, l, jw+1544, c+72)
	a = m.M
	b = m.StepsLeft
	if jy != 0 {
		goto bP
	}
bQ:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	g = l0
	B = l2
	d = e
	t = c
	C = eB
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
br:
	es = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if be == es {
		co = es
		goto x
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if jk&16 != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	et = Fn5955(m, be, l0)
	a = m.M
	b = m.StepsLeft
	if et != 0 {
		co = et
		goto x
	}
	goto bs
bR:
	co = be
	goto x
bK:
	aO = V + 8
	goto bL
e:
	m.StepsLeft = b - 1
	cp = Fn5450(m, l0, V, 34)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c+32, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	g = l0
	B = l2
	d = e
	t = c
	C = 0
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
bM:
	if ew != 4 {
		goto e
	}
	if aO != 0 {
		goto bT
	}
	au = 1
bU:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 25 < uint32((jq&223-65)&255) {
		goto e
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if 25 < uint32((jr&223-65)&255) {
		goto e
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	if 25 < uint32((js&223-65)&255) {
		goto e
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	if 25 < uint32((jt&223-65)&255) {
		goto e
	}
	ju = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ju
	aQ = 4
	goto P
bT:
	au = aO
	goto bU
bN:
	aP = aO
	goto bO
bS:
	g = l0
	B = l2
	d = e
	t = c
	C = 0
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cq
	jC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eE
	av = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if av == eE {
		W = h
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(av)))
	if eF&64 != 0 {
		goto bV
	}
	aR = jE
bW:
	O = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if eF&1024 != 0 {
		goto bX
	}
	if aR != 0 {
		goto bY
	}
	P = 2
bZ:
	switch O - 2 {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
c:
	m.StepsLeft = b - 1
	cu = Fn5450(m, l0, av, 34)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8475707
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c+16, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	g = l0
	B = l2
	d = e
	t = c
	C = 0
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
bP:
	eC = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bf == eC {
		cq = eC
		goto y
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if jz&16 != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	eD = Fn5955(m, bf, l0)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		cq = eD
		goto y
	}
	goto bQ
b3:
	cq = bf
	goto y
j:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ae
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j0
	m.StepsLeft = b - 1
	j1 = Fn7688(m, l0, l, jZ+1992, c+72)
	a = m.M
	b = m.StepsLeft
	if j1 != 0 {
		goto b4
	}
b5:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j4
	g = l0
	B = l2
	d = e
	t = c
	C = ae
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
bV:
	aR = av + 8
	goto bW
Q:
	if O == 0 {
		W = O
		goto j
	}
	base.MemoryCopy(m, c+96|1, ad, O)
	W = O
	goto j
b6:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 10 <= uint32((jV-48)&255) {
		goto c
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if 9 < uint32((jW-48)&255) {
		goto c
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if 9 < uint32((jX-48)&255) {
		goto c
	}
	goto Q
bX:
	if aR != 0 {
		goto b7
	}
	ad = 1
b8:
	switch O - 2 {
	case 0:
		goto b9
	case 1:
		goto b6
	default:
		goto c
	}
b7:
	ad = aR
	goto b8
b9:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 25 < uint32((jF&223-65)&255) {
		goto c
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if uint32((jG&223-65)&255) < 26 {
		goto Q
	}
	goto c
bY:
	P = aR
	goto bZ
R:
	eG = c + 96
	eH = O << 1
	cr = eH - 2
	eI = 14
	if cr&eI != eI {
		goto ca
	}
	eP = eG
	eQ = P
cb:
	if uint32(cr) < 14 {
		W = O
		goto j
	}
	Q = eP
	J = eQ
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(Q+1))) = uint8(jN)
	eR = 2
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(J+eR))))
	*(*uint8)(unsafe.Add(a, uint32(Q+eR))) = uint8(jO)
	eS = 4
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(J+eS))))
	*(*uint8)(unsafe.Add(a, uint32(Q+3))) = uint8(jP)
	eT = 6
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+eT))))
	*(*uint8)(unsafe.Add(a, uint32(Q+eS))) = uint8(jQ)
	eU = 8
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(J+eU))))
	*(*uint8)(unsafe.Add(a, uint32(Q+5))) = uint8(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(J+10))))
	*(*uint8)(unsafe.Add(a, uint32(Q+eT))) = uint8(jS)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(J+12))))
	*(*uint8)(unsafe.Add(a, uint32(Q+7))) = uint8(jT)
	eV = Q + eU
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(J+14))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(jU)
	eW = J + 16
	if eW != P+eH {
		Q = eV
		J = eW
		goto cc
	}
	W = O
	goto j
b1:
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if 10 <= uint32((jJ-48)&65535) {
		goto c
	}
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32((jK-48)&65535) {
		goto c
	}
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if 9 < uint32((jL-48)&65535) {
		goto c
	}
	goto R
b0:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if 25 < uint32((jH&65503-65)&65535) {
		goto c
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if uint32((jI&65503-65)&65535) < 26 {
		goto R
	}
	goto c
ca:
	eJ = 1
	eK = eG
	cs = P
	eL = 0 - (int32(uint32(cr)>>(uint(eJ)%32))+eJ)&7
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = 1
	ct = eK + eM
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(jM)
	eN = cs + 2
	eO = eL + eM
	if eO != 0 {
		eK = ct
		cs = eN
		eL = eO
		goto cd
	}
	eP = ct
	eQ = eN
	goto cb
b2:
	g = l0
	B = l2
	d = e
	t = c
	C = 0
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cv
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	aw = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 8589934592
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if j7 == 0 {
		bQ = l0
		cV = l2
		cW = e
		F = c
		gs = ae
		cX = p
		cY = l
		cZ = o
		c0 = j
		c1 = k
		c2 = aw
		c3 = h
		goto S
	}
	f = c - -64
	bh = *(*int32)(unsafe.Add(a, uint32(c+124)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if eY&64 != 0 {
		goto ce
	}
	aS = j8
cf:
	E = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if eY&1024 != 0 {
		goto cg
	}
	if aS != 0 {
		goto ch
	}
	aY = 2
ci:
	if E != 0 {
		goto cj
	}
	bG = h
ck:
	cN = aY + bG<<1
	bH = E - bG
	if 4 <= uint32(bH-5) {
		goto cl
	}
cm:
	f3 = bH << 1
	cO = cN
	f4 = f3
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	f6 = 65535
	if base.B2i32(10 <= uint32((f5-48)&f6))&base.B2i32(26 <= uint32((f5&-33-65)&f6)) == 0 {
		goto co
	}
	z = 0
a:
	*(*uint8)(unsafe.Add(a, uint32(c+61))) = uint8(z)
	a1 = 1
m:
	if a1 == 0 {
		goto cp
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	if kD != 0 {
		bQ = l0
		cV = l2
		cW = e
		F = c
		gs = ae
		cX = p
		cY = l
		cZ = o
		c0 = j
		c1 = k
		c2 = aw
		c3 = h
		goto S
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	cU = Fn5450(m, l0, kE, 34)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		az = l0
		aA = l2
		aB = e
		al = c
		aC = ae
		aD = p
		aE = l
		aF = o
		aG = j
		aH = k
		a3 = aw
		aI = h
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(c))) = 8433639
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	az = l0
	aA = l2
	aB = e
	al = c
	aC = ae
	aD = p
	aE = l
	aF = o
	aG = j
	aH = k
	a3 = aw
	aI = h
n:
	gE = *(*int32)(unsafe.Add(a, uint32(al)+64))
	if gE == a3 {
		g = az
		B = aA
		d = aB
		t = al
		C = aC
		r = aD
		n = aE
		D = aF
		u = aG
		v = aH
		w = aI
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, gE)
	a = m.M
	b = m.StepsLeft
	g = az
	B = aA
	d = aB
	t = al
	C = aC
	r = aD
	n = aE
	D = aF
	u = aG
	v = aH
	w = aI
	goto b
b4:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bg == 0 {
		goto cq
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if j2&16 != 0 {
		cv = bg
		goto z
	}
	m.StepsLeft = b - 1
	eX = Fn5955(m, bg, l0)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		cv = eX
		goto z
	}
	goto b5
cq:
	cv = 0
	goto z
S:
	c4 = cn & 255
	if c4 == 0 {
		goto cr
	}
	if c4 != 0 {
		goto cs
	}
ct:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cn)
	if V == 0 {
		goto cu
	}
cv:
	if aQ != 0 {
		goto cw
	}
cx:
	*(*uint8)(unsafe.Add(a, uint32(y)+9)) = uint8(aQ)
cu:
	if W&255 == 0 {
		goto cy
	}
cz:
	gt = W & 255
	if gt != 0 {
		goto cA
	}
cB:
	*(*uint8)(unsafe.Add(a, uint32(y)+14)) = uint8(W)
cy:
	kG = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if kG == 0 {
		goto A
	}
cC:
	gu = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c5 = y + 32
	if gu != c5 {
		goto cD
	}
cE:
	X = F - -64
	kH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = kI
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	gw = X + 12
	if gv == gw {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(X))) = gw
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 8589934592
A:
	m.StepsLeft = b - 1
	Fn2187(m, F+61, y)
	a = m.M
	b = m.StepsLeft
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+63)))
	if kL != 0 {
		goto T
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+62)))
	if kM != 0 {
		goto cG
	}
	gD = 531
cH:
	m.StepsLeft = b - 1
	Fn11038(m, bQ, gD, 0, 1)
	a = m.M
	b = m.StepsLeft
	az = bQ
	aA = cV
	aB = cW
	al = F
	aC = gs
	aD = cX
	aE = cY
	aF = cZ
	aG = c0
	aH = c1
	a3 = c2
	aI = c3
	goto n
ce:
	aS = bh + 8
	goto cf
o:
	gr = 0
	kB = m.G0
	bP = kB - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(bP))) = gr
	m.StepsLeft = b - 1
	kC = Fn10873(m, 8584077, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = kC
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8605446
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8605446
	base.Wasm_trap_unreachable()
	for {
	}
U:
	z = 1
	goto a
cg:
	if aS != 0 {
		goto cM
	}
	ax = 1
cN:
	if E == 0 {
		goto cO
	}
	af = 0
	R = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+R))))
	if j9 != 45 {
		goto cQ
	}
	if uint32(R) < uint32(af) {
		goto cL
	}
	eZ = af + ax
	aT = R - af
	if 4 <= uint32(aT-5) {
		goto cR
	}
cS:
	cw = af
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cw+ax))))
	e2 = 255
	if base.B2i32(10 <= uint32((e1-48)&e2))&base.B2i32(26 <= uint32((e1&-33-65)&e2)) == 0 {
		goto cU
	}
	z = 0
	goto a
cM:
	ax = aS
	goto cN
V:
	fl = aV + ax
	aW = E - aV
	if 4 <= uint32(aW-5) {
		goto cV
	}
cW:
	cA = aV
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cA+ax))))
	fo = 255
	if base.B2i32(10 <= uint32((fn-48)&fo))&base.B2i32(26 <= uint32((fn&-33-65)&fo)) == 0 {
		goto cY
	}
	z = 0
	goto a
cO:
	aV = 0
	goto V
cZ:
	if uint32(E) < uint32(bp) {
		goto cK
	}
	aV = bp
	goto V
W:
	if fk != E {
		af = bp
		R = R + 1
		goto cP
	}
	goto cZ
cQ:
	fk = R + 1
	bp = af
	goto W
cR:
	e0 = 0
	if aT != 4 {
		z = e0
		goto a
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if 9 < uint32((ka-48)&255) {
		z = e0
		goto a
	}
	goto cS
c0:
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e4 == kb {
		goto c1
	}
	fe = e4
c2:
	cy = fe + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cy
	if cy == 0 {
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, uint32(f)))
	ff = 9
	fg = kf + cy*ff
	fh = fg - 8
	*(*int64)(unsafe.Add(a, uint32(fh))) = 0
	fi = fg - ff
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(cz)
	if base.B2i32(aT == cz)|base.B2i32(af == R) == cz {
		goto c3
	}
c4:
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(aT)
	fj = R + 1
	fk = fj
	bp = fj
	goto W
cU:
	e3 = cw + 1
	if e3 != R {
		cw = e3
		goto cT
	}
	goto c0
c1:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag == f+12 {
		bj = 3
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bi == 0 {
		bj = 1
		goto X
	}
	if 119304647 < uint32(bi) {
		goto c5
	}
	cx = 1
	e5 = bi * 18
	bj = bi<<(uint(cx)%32) | base.B2i32(8 < uint32(cx<<(uint(0-base.I32_clz(e5-cx))%32)-e5))
X:
	m.StepsLeft = b - 1
	aU = Fn1061(m, bj*9)
	a = m.M
	b = m.StepsLeft
	if f+12 == ag {
		goto c6
	}
	if aU == 0 {
		goto c7
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fa != 0 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	bo = 1
B:
	if bo == 0 {
		a1 = 0
		goto m
	}
	ke = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fe = ke
	goto c2
c5:
	bo = 0
	goto B
c6:
	if aU == 0 {
		goto da
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e6 == 0 {
		goto Y
	}
	bk = aU
	bl = ag
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 1
	m9 = *(*int64)(unsafe.Add(a, uint32(bl+e7)))
	*(*int64)(unsafe.Add(a, uint32(bk+e7))) = m9
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(kc)
	e8 = 9
	e9 = bl + e8
	if uint32(e9) < uint32(ag+e6*9) {
		bk = bk + e8
		bl = e9
		goto db
	}
	goto Y
da:
	bo = 0
	goto B
c7:
	bo = 0
	goto B
c8:
	bm = ag
	bn = aU
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 1
	na = *(*int64)(unsafe.Add(a, uint32(bm+fb)))
	*(*int64)(unsafe.Add(a, uint32(bn+fb))) = na
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(kd)
	fc = 9
	fd = bm + fc
	if uint32(fd) < uint32(ag+fa*9) {
		bm = fd
		bn = bn + fc
		goto dc
	}
	goto c9
c3:
	base.MemoryCopy(m, fh, eZ, aT)
	goto c4
cV:
	fm = 0
	if aW != 4 {
		z = fm
		goto a
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if 9 < uint32((kg-48)&255) {
		z = fm
		goto a
	}
	goto cW
dd:
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fq == kh {
		goto de
	}
	fA = fq
df:
	cC = fA + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cC
	if cC == 0 {
		goto o
	}
	kl = *(*int32)(unsafe.Add(a, uint32(f)))
	fB = 9
	fC = kl + cC*fB
	fD = fC - 8
	*(*int64)(unsafe.Add(a, uint32(fD))) = 0
	fE = fC - fB
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(cD)
	if base.B2i32(aW == cD)|base.B2i32(aV == E) == cD {
		goto dg
	}
dh:
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(aW)
	goto U
cY:
	fp = cA + 1
	if fp != E {
		cA = fp
		goto cX
	}
	goto dd
de:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah == f+12 {
		br = 3
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bq == 0 {
		br = 1
		goto Z
	}
	if 119304647 < uint32(bq) {
		goto di
	}
	cB = 1
	fr = bq * 18
	br = bq<<(uint(cB)%32) | base.B2i32(8 < uint32(cB<<(uint(0-base.I32_clz(fr-cB))%32)-fr))
Z:
	m.StepsLeft = b - 1
	aX = Fn1061(m, br*9)
	a = m.M
	b = m.StepsLeft
	if f+12 == ah {
		goto dj
	}
	if aX == 0 {
		goto dk
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fw != 0 {
		goto dl
	}
dm:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	bw = 1
C:
	if bw == 0 {
		a1 = 0
		goto m
	}
	kk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fA = kk
	goto df
di:
	bw = 0
	goto C
dj:
	if aX == 0 {
		goto dn
	}
	fs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fs == 0 {
		goto aa
	}
	bs = aX
	bt = ah
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 1
	nb = *(*int64)(unsafe.Add(a, uint32(bt+ft)))
	*(*int64)(unsafe.Add(a, uint32(bs+ft))) = nb
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(ki)
	fu = 9
	fv = bt + fu
	if uint32(fv) < uint32(ah+fs*9) {
		bs = bs + fu
		bt = fv
		goto do
	}
	goto aa
dn:
	bw = 0
	goto C
dk:
	bw = 0
	goto C
dl:
	bu = ah
	bv = aX
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	nc = *(*int64)(unsafe.Add(a, uint32(bu+fx)))
	*(*int64)(unsafe.Add(a, uint32(bv+fx))) = nc
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(kj)
	fy = 9
	fz = bu + fy
	if uint32(fz) < uint32(ah+fw*9) {
		bu = fz
		bv = bv + fy
		goto dp
	}
	goto dm
dg:
	base.MemoryCopy(m, fD, fl, aW)
	goto dh
ch:
	aY = aS
	goto ci
cj:
	bx = 0
	ai = h
	ay = h
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(aY+ai<<1))))
	if km != 45 {
		goto dr
	}
	if uint32(ai) < uint32(ay) {
		goto cJ
	}
	cE = ay << 1
	fF = aY + cE
	cF = ai - ay
	if 4 <= uint32(cF-5) {
		goto ds
	}
dt:
	cG = fF
	fH = bx - cE
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	fJ = 65535
	if base.B2i32(10 <= uint32((fI-48)&fJ))&base.B2i32(26 <= uint32((fI&-33-65)&fJ)) == 0 {
		goto dv
	}
	z = 0
	goto a
dw:
	if uint32(E) < uint32(bF) {
		goto cI
	}
	bG = bF
	goto ck
ab:
	if cM != E {
		bx = bx + 2
		ai = cM
		ay = bF
		goto dq
	}
	goto dw
dr:
	cM = ai + 1
	bF = ay
	goto ab
ds:
	fG = 0
	if cF != 4 {
		z = fG
		goto a
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if 9 < uint32((kn-48)&65535) {
		z = fG
		goto a
	}
	goto dt
dx:
	fM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fM == ko {
		goto dy
	}
	cI = fM
dz:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cJ
	if cJ == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	fX = 9
	fY = fW + cJ*fX
	*(*int64)(unsafe.Add(a, uint32(fY-8))) = 0
	fZ = fY - fX
	ks = 0
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(ks)
	if ai != ay {
		goto dA
	}
dB:
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(cF)
	f1 = ai + 1
	cM = f1
	bF = f1
	goto ab
dv:
	fK = 2
	fL = fH - fK
	if fL != 0 {
		cG = cG + fK
		fH = fL
		goto du
	}
	goto dx
dy:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == f+12 {
		bz = 3
		goto ac
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if by == 0 {
		bz = 1
		goto ac
	}
	if 119304647 < uint32(by) {
		goto dC
	}
	cH = 1
	fN = by * 18
	bz = by<<(uint(cH)%32) | base.B2i32(8 < uint32(cH<<(uint(0-base.I32_clz(fN-cH))%32)-fN))
ac:
	m.StepsLeft = b - 1
	aZ = Fn1061(m, bz*9)
	a = m.M
	b = m.StepsLeft
	if f+12 == aj {
		goto dD
	}
	if aZ == 0 {
		goto dE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fS != 0 {
		goto dF
	}
dG:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	bE = 1
D:
	if bE == 0 {
		a1 = 0
		goto m
	}
	kr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = kr
	goto dz
dC:
	bE = 0
	goto D
dD:
	if aZ == 0 {
		goto dH
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fO == 0 {
		goto ad
	}
	bA = aZ
	bB = aj
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 1
	nd = *(*int64)(unsafe.Add(a, uint32(bB+fP)))
	*(*int64)(unsafe.Add(a, uint32(bA+fP))) = nd
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(kp)
	fQ = 9
	fR = bB + fQ
	if uint32(fR) < uint32(aj+fO*9) {
		bA = bA + fQ
		bB = fR
		goto dI
	}
	goto ad
dH:
	bE = 0
	goto D
dE:
	bE = 0
	goto D
dF:
	bC = aj
	bD = aZ
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	ne = *(*int64)(unsafe.Add(a, uint32(bC+fT)))
	*(*int64)(unsafe.Add(a, uint32(bD+fT))) = ne
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(kq)
	fU = 9
	fV = bC + fU
	if uint32(fV) < uint32(aj+fS*9) {
		bC = fV
		bD = bD + fU
		goto dJ
	}
	goto dG
dA:
	cK = fW + cI*9 + 1
	cL = cE
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cL+aY))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(kt)
	f0 = cL + 2
	if bx != f0 {
		cK = cK + 1
		cL = f0
		goto dK
	}
	goto dB
cl:
	f2 = 0
	if bH != 4 {
		z = f2
		goto a
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(cN))))
	if 9 < uint32((ku-48)&65535) {
		z = f2
		goto a
	}
	goto cm
dL:
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f9 == kv {
		goto dM
	}
	cQ = f9
dN:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cR
	if cR == 0 {
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	gk = 9
	gl = gj + cR*gk
	*(*int64)(unsafe.Add(a, uint32(gl-8))) = 0
	gm = gl - gk
	kz = 0
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(kz)
	if E != bG {
		goto dO
	}
dP:
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(bH)
	goto U
co:
	f7 = 2
	f8 = f4 - f7
	if f8 != 0 {
		cO = cO + f7
		f4 = f8
		goto cn
	}
	goto dL
dM:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == f+12 {
		bJ = 3
		goto ae
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bI == 0 {
		bJ = 1
		goto ae
	}
	if 119304647 < uint32(bI) {
		goto dQ
	}
	cP = 1
	ga = bI * 18
	bJ = bI<<(uint(cP)%32) | base.B2i32(8 < uint32(cP<<(uint(0-base.I32_clz(ga-cP))%32)-ga))
ae:
	m.StepsLeft = b - 1
	a0 = Fn1061(m, bJ*9)
	a = m.M
	b = m.StepsLeft
	if f+12 == ak {
		goto dR
	}
	if a0 == 0 {
		goto dS
	}
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gf != 0 {
		goto dT
	}
dU:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	bO = 1
E:
	if bO == 0 {
		a1 = 0
		goto m
	}
	ky = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = ky
	goto dN
dQ:
	bO = 0
	goto E
dR:
	if a0 == 0 {
		goto dV
	}
	gb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gb == 0 {
		goto af
	}
	bK = a0
	bL = ak
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 1
	nf = *(*int64)(unsafe.Add(a, uint32(bL+gc)))
	*(*int64)(unsafe.Add(a, uint32(bK+gc))) = nf
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(kw)
	gd = 9
	ge = bL + gd
	if uint32(ge) < uint32(ak+gb*9) {
		bK = bK + gd
		bL = ge
		goto dW
	}
	goto af
dV:
	bO = 0
	goto E
dS:
	bO = 0
	goto E
dT:
	bM = ak
	bN = a0
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = 1
	ng = *(*int64)(unsafe.Add(a, uint32(bM+gg)))
	*(*int64)(unsafe.Add(a, uint32(bN+gg))) = ng
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(kx)
	gh = 9
	gi = bM + gh
	if uint32(gi) < uint32(ak+gf*9) {
		bM = gi
		bN = bN + gh
		goto dX
	}
	goto dU
dO:
	cS = cQ*9 + gj + 1
	gn = f3
	cT = cN
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(kA)
	gp = 2
	gq = gn - gp
	if gq != 0 {
		cS = cS + 1
		gn = gq
		cT = cT + gp
		goto dY
	}
	goto dP
cp:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	az = l0
	aA = l2
	aB = e
	al = c
	aC = ae
	aD = p
	aE = l
	aF = o
	aG = j
	aH = k
	a3 = aw
	aI = h
	goto n
T:
	az = bQ
	aA = cV
	aB = cW
	al = F
	aC = 1
	aD = cX
	aE = cY
	aF = cZ
	aG = c0
	aH = c1
	a3 = c2
	aI = c3
	goto n
cr:
	if V != 0 {
		goto cv
	}
	if W&255 != 0 {
		goto cz
	}
	kF = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if kF != 0 {
		goto cC
	}
	goto T
cs:
	base.MemoryCopy(m, y+1, d7, c4)
	goto ct
cw:
	base.MemoryCopy(m, y+10, F+100, aQ)
	goto cx
cA:
	base.MemoryCopy(m, y+15, F+96|1, gt)
	goto cB
cD:
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c5
	gx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if gx == 0 {
		goto A
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X)))
	bR = gy
	a2 = c5
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(kJ)
	gz = 1
	gA = a2 + gz
	*(*int64)(unsafe.Add(a, uint32(gA))) = 0
	nh = *(*int64)(unsafe.Add(a, uint32(bR+gz)))
	*(*int64)(unsafe.Add(a, uint32(gA))) = nh
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(kK)
	gB = 9
	gC = bR + gB
	if uint32(gC) < uint32(gy+gx*9) {
		bR = gC
		a2 = a2 + gB
		goto dZ
	}
	goto A
cG:
	gD = 532
	goto cH
bu:
	g = l0
	B = l2
	d = e
	t = c
	C = 0
	r = p
	n = l
	D = o
	u = j
	v = k
	w = h
	goto b
u:
	mT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mU
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 25524904
	mV = *(*int32)(unsafe.Add(a, uint32(d)+88))
	mW = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mW
	hF = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if gF != hF {
		goto d0
	}
d1:
	if dF == 0 {
		x = d
		an = u
		ao = v
		Y = w
		goto g
	}
	dG = g
	hG = B
	U = d
	hH = D
	b3 = u
	b4 = v
	dH = w
	goto aZ
bd:
	a4 = d + 84
	kT = 8537536
	gH = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if gH == kU {
		goto d2
	}
	gI = gH
d3:
	c7 = gI + 1
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = c7
	if c7 != 0 {
		goto d4
	}
	gJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, gJ, gJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if gK == 0 {
		dF = q
		goto u
	}
	goto be
d2:
	m.StepsLeft = b - 1
	kV = Fn6935(m, d+96)
	a = m.M
	b = m.StepsLeft
	if kV != 0 {
		kW = *(*int32)(unsafe.Add(a, uint32(a4)+20))
		gI = kW
		goto d3
	}
	gK = 0
	goto ag
d4:
	kX = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	c8 = kY + c7<<3
	kZ = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	*(*uint8)(unsafe.Add(a, uint32(c8-8))) = uint8(kZ)
	k0 = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	*(*int32)(unsafe.Add(a, uint32(c8-4))) = kX
	*(*uint8)(unsafe.Add(a, uint32(c8-7))) = uint8(k0)
	gK = 1
	goto ag
d:
	mR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	mS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mS
	dF = L
	goto u
bf:
	a5 = d + 84
	k4 = 8469226
	gN = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	k5 = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if gN == k5 {
		goto d5
	}
	gO = gN
d6:
	c9 = gO + 1
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = c9
	if c9 != 0 {
		goto d7
	}
	gP = 0
	m.StepsLeft = b - 1
	Fn10874(m, gP, gP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if gQ == 0 {
		L = q
		goto d
	}
	goto bg
d5:
	m.StepsLeft = b - 1
	k6 = Fn6935(m, d+96)
	a = m.M
	b = m.StepsLeft
	if k6 != 0 {
		k7 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
		gO = k7
		goto d6
	}
	gQ = 0
	goto ah
d7:
	k8 = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	da = k9 + c9<<3
	la = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	*(*uint8)(unsafe.Add(a, uint32(da-8))) = uint8(la)
	lb = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	*(*int32)(unsafe.Add(a, uint32(da-4))) = k8
	*(*uint8)(unsafe.Add(a, uint32(da-7))) = uint8(lb)
	gQ = 1
	goto ah
v:
	*(*int32)(unsafe.Add(a, uint32(gS))) = db
	dc = 1
	goto M
bh:
	db = 0
	goto v
N:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	lC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lC
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	lD = *(*int32)(unsafe.Add(a, uint32(g)+112))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[148])))
	dh = d + 40
	lF = m.G0
	S = lF - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 25529516
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 4
	ni = *(*int64)(unsafe.Add(a, uint32(S)+20))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = ni
	m.StepsLeft = b - 1
	g0 = Fn7685(m, g, n, lE+796, S+8, 540, S+28)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		goto F
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if uint32(g1) <= 3 {
		goto d8
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+4)))
	if lG == 0 {
		goto F
	}
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(dh)+4)) = uint8(lH)
F:
	m.G0 = S + 32
	if g0 == 0 {
		L = q
		goto d
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if lI != 0 {
		goto d9
	}
ea:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(g)+112))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[148])))
	g7 = 32
	dk = d + g7
	lW = m.G0
	T = lW - g7
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 25529560
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 3
	nk = *(*int64)(unsafe.Add(a, uint32(T)+20))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = nk
	m.StepsLeft = b - 1
	g8 = Fn7685(m, g, n, lV+164, T+8, 540, T+28)
	a = m.M
	b = m.StepsLeft
	if g8 == 0 {
		goto G
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if uint32(g9) <= 2 {
		goto eb
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+4)))
	if lX == 0 {
		goto G
	}
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(dk)+4)) = uint8(lY)
G:
	m.G0 = T + 32
	if g8 == 0 {
		L = q
		goto d
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if lZ != 0 {
		goto ec
	}
ed:
	hf = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(hf)
	mf = *(*int32)(unsafe.Add(a, uint32(g)+112))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[148])))
	m.StepsLeft = b - 1
	mh = Fn7701(m, g, n, mg+1308, d+30)
	a = m.M
	b = m.StepsLeft
	if mh == hf {
		L = q
		goto d
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if mi != 0 {
		goto ee
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hz
	mD = *(*int32)(unsafe.Add(a, uint32(g)+24))
	hA = d + 48
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hA
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = mD
	m.StepsLeft = b - 1
	mE = Fn7687(m, g, n, 6, d+56)
	a = m.M
	b = m.StepsLeft
	if mE == hz {
		dE = q
		goto ai
	}
	mF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if mF != 0 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	mO = Fn7575(m, g, d+176, d+96)
	a = m.M
	b = m.StepsLeft
	dE = mO
ai:
	mP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mQ
	L = dE
	goto d
k:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	lA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lA
	L = q
	goto d
bi:
	dd = am + 8
	goto bj
bk:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	de = ln
	goto bl
aj:
	if gZ != 0 {
		goto N
	}
	goto k
bm:
	m.StepsLeft = b - 1
	lt = Fn6935(m, d+96)
	a = m.M
	b = m.StepsLeft
	if lt != 0 {
		lu = *(*int32)(unsafe.Add(a, uint32(a6)+20))
		gX = lu
		goto bn
	}
	gZ = 0
	goto aj
bo:
	lv = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	dg = lw + df<<3
	lx = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	*(*uint8)(unsafe.Add(a, uint32(dg-8))) = uint8(lx)
	ly = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	*(*int32)(unsafe.Add(a, uint32(dg-4))) = lv
	*(*uint8)(unsafe.Add(a, uint32(dg-7))) = uint8(ly)
	gZ = 1
	goto aj
d8:
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(g1<<2)+uint32(_consts[172]))))
	*(*int64)(unsafe.Add(a, uint32(dh))) = nj | 4294967296
	goto F
d9:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 4 <= uint32(g2) {
		goto aW
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(g)+112))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[148])))
	lL = *(*int32)(unsafe.Add(a, uint32(lK+g2<<2)+752))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lL
	a7 = d + 84
	lM = 8534389
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if g3 == lN {
		goto ei
	}
	g4 = g3
ej:
	di = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = di
	if di != 0 {
		goto ek
	}
	g5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, g5, g5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if g6 == 0 {
		L = q
		goto d
	}
	goto ea
ei:
	m.StepsLeft = b - 1
	lO = Fn6935(m, d+96)
	a = m.M
	b = m.StepsLeft
	if lO != 0 {
		lP = *(*int32)(unsafe.Add(a, uint32(a7)+20))
		g4 = lP
		goto ej
	}
	g6 = 0
	goto ak
ek:
	lQ = *(*int32)(unsafe.Add(a, uint32(d+48)))
	lR = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	dj = lR + di<<3
	lS = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	*(*uint8)(unsafe.Add(a, uint32(dj-8))) = uint8(lS)
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	*(*int32)(unsafe.Add(a, uint32(dj-4))) = lQ
	*(*uint8)(unsafe.Add(a, uint32(dj-7))) = uint8(lT)
	g6 = 1
	goto ak
eb:
	nl = int64(*(*uint32)(unsafe.Add(a, uint32(g9<<2)+uint32(_consts[175]))))
	*(*int64)(unsafe.Add(a, uint32(dk))) = nl | 4294967296
	goto G
ec:
	ha = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 3 <= uint32(ha) {
		goto el
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[148])))
	l5 = *(*int32)(unsafe.Add(a, uint32(ha<<2)+uint32(_consts[176])))
	l6 = *(*int32)(unsafe.Add(a, uint32(l4+l5)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l6
	a8 = d + 84
	l7 = 8497375
	hb = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if hb == l8 {
		goto em
	}
	hc = hb
en:
	dl = hc + 1
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = dl
	if dl != 0 {
		goto eo
	}
	hd = 0
	m.StepsLeft = b - 1
	Fn10874(m, hd, hd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
el:
	*(*int32)(unsafe.Add(a, _consts[145])) = 8584935
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if he == 0 {
		L = q
		goto d
	}
	goto ed
em:
	m.StepsLeft = b - 1
	l9 = Fn6935(m, d+96)
	a = m.M
	b = m.StepsLeft
	if l9 != 0 {
		ma = *(*int32)(unsafe.Add(a, uint32(a8)+20))
		hc = ma
		goto en
	}
	he = 0
	goto al
eo:
	mb = *(*int32)(unsafe.Add(a, uint32(d+48)))
	mc = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	dm = mc + dl<<3
	md = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	*(*uint8)(unsafe.Add(a, uint32(dm-8))) = uint8(md)
	me = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	*(*int32)(unsafe.Add(a, uint32(dm-4))) = mb
	*(*uint8)(unsafe.Add(a, uint32(dm-7))) = uint8(me)
	he = 1
	goto al
ee:
	mj = *(*int32)(unsafe.Add(a, uint32(g)+112))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[148])))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	if ml != 0 {
		goto ep
	}
	hg = 544
eq:
	mm = *(*int32)(unsafe.Add(a, uint32(mk+hg)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = mm
	a9 = d + 84
	hh = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	mn = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	if hh == mn {
		goto er
	}
	hv = hh
es:
	dB = hv + 1
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dB
	if dB != 0 {
		goto et
	}
	hx = 0
	mB = m.G0
	b2 = mB - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(b2))) = hx
	m.StepsLeft = b - 1
	mC = Fn10873(m, 8584077, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[145])) = mC
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	hg = 1876
	goto eq
am:
	if hy == 0 {
		L = q
		goto d
	}
	goto ef
er:
	A = d + 96
	bV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hi = d + 112
	if bV == hi {
		bX = 16
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bW == 0 {
		bX = 1
		goto an
	}
	if 134217727 < uint32(bW) {
		goto eu
	}
	dn = 1
	hj = bW << 4
	bX = bW<<(uint(dn)%32) | base.B2i32(7 < uint32(dn<<(uint(0-base.I32_clz(hj-dn))%32)-hj))
an:
	do = bX << 3
	m.StepsLeft = b - 1
	bY = Fn1061(m, do)
	a = m.M
	b = m.StepsLeft
	if bV != hi {
		goto ev
	}
	if bY != 0 {
		b0 = bY
		dr = bV
		goto ao
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if dp&1 != 0 {
		goto ew
	}
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(dp)+73)) = uint8(mo)
	ba = 0
p:
	if ba == 0 {
		hy = 0
		goto am
	}
	mx = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	hv = mx
	goto es
H:
	ba = dA
	goto p
I:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dz
	dA = 1
	goto H
ev:
	if bY == 0 {
		goto ex
	}
	dv = bY
	dw = bV
ey:
	mv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if mv == 0 {
		goto ez
	}
	dx = dw
	dy = dv
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(dy))) = nn
	hr = 8
	hs = dx + hr
	ht = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(hs) < uint32(ht+mw<<3) {
		dx = hs
		dy = dy + hr
		goto eA
	}
	hu = ht
eB:
	m.StepsLeft = b - 1
	Fn1062(m, hu)
	a = m.M
	b = m.StepsLeft
	dz = dv
	goto I
ao:
	hm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hm == 0 {
		dz = b0
		goto I
	}
	ds = dr
	dt = b0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = nm
	hn = 8
	ho = ds + hn
	if uint32(ho) < uint32(dr+hm<<3) {
		ds = ho
		dt = dt + hn
		goto eC
	}
	dz = b0
	goto I
ew:
	bZ = 0
	hk = dp & -2
	mq = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	m.StepsLeft = b - 1
	hl = Fn5610(m, mq, bZ, do, bZ, hk)
	a = m.M
	b = m.StepsLeft
	if hl == bZ {
		dA = bZ
		goto H
	}
	mr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = hl
	dr = mr
	goto ao
eu:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if dq&1 == 0 {
		mp = 1
		*(*uint8)(unsafe.Add(a, uint32(dq)+74)) = uint8(mp)
		ba = 0
		goto p
	}
	m.StepsLeft = b - 1
	Fn6732(m, dq&-2)
	a = m.M
	b = m.StepsLeft
	ba = 0
	goto p
ex:
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if du&1 == 0 {
		goto eD
	}
	b1 = 0
	hp = du & -2
	mt = *(*int32)(unsafe.Add(a, uint32(hp)+112))
	m.StepsLeft = b - 1
	hq = Fn5610(m, mt, b1, do, b1, hp)
	a = m.M
	b = m.StepsLeft
	if hq == b1 {
		dA = b1
		goto H
	}
	mu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dv = hq
	dw = mu
	goto ey
eD:
	ms = 1
	*(*uint8)(unsafe.Add(a, uint32(du)+73)) = uint8(ms)
	ba = 0
	goto p
ez:
	hu = dw
	goto eB
et:
	my = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	hw = my + dB<<3
	mz = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(hw-4))) = mz
	mA = 28267
	*(*uint16)(unsafe.Add(a, uint32(hw-8))) = uint16(mA)
	hy = 1
	goto am
eg:
	bb = d + 84
	mG = 8403633
	hB = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	mH = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if hB == mH {
		goto eE
	}
	hC = hB
eF:
	dC = hC + 1
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = dC
	if dC != 0 {
		goto eG
	}
	hD = 0
	m.StepsLeft = b - 1
	Fn10874(m, hD, hD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if hE == 0 {
		dE = q
		goto ai
	}
	goto eh
eE:
	m.StepsLeft = b - 1
	mI = Fn6935(m, d+96)
	a = m.M
	b = m.StepsLeft
	if mI != 0 {
		mJ = *(*int32)(unsafe.Add(a, uint32(bb)+20))
		hC = mJ
		goto eF
	}
	hE = 0
	goto ap
eG:
	mK = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	dD = mL + dC<<3
	mM = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	*(*uint8)(unsafe.Add(a, uint32(dD-8))) = uint8(mM)
	mN = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	*(*int32)(unsafe.Add(a, uint32(dD-4))) = mK
	*(*uint8)(unsafe.Add(a, uint32(dD-7))) = uint8(mN)
	hE = 1
	goto ap
d0:
	m.StepsLeft = b - 1
	Fn1062(m, hF)
	a = m.M
	b = m.StepsLeft
	goto d1
a0:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if mY != 0 {
		goto eH
	}
	hI = 531
eI:
	m.StepsLeft = b - 1
	Fn11038(m, dG, hI, 0, 1)
	a = m.M
	b = m.StepsLeft
	x = U
	an = b3
	ao = b4
	Y = dH
	goto g
eH:
	hI = 532
	goto eI
a1:
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	b5 = dI
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	if hM != 0 {
		goto eK
	}
eL:
	hN = b5 + 4
	if uint32(hN) < uint32(dI+hL<<2) {
		b5 = hN
		goto eJ
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(x)+228))
	dJ = mZ
	goto a4
eK:
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	goto eL
a5:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto a6
}
func Fn8520(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, kt, c, ku, kv, bT, aD, E, F, eS, P, eT, kw, eU, eV, bU int32
	var kx, aE, ky, bV, Y, kz, eW, eX, eY, eZ, kA, e0, e1, e2, e3, kB int32
	var e4, e5, e6, bW, bX, e7, bY, aF, aG, aH, aI, aJ, s, Q, e8, bZ int32
	var e9, fa, aK, fb, b0, b1, fc, b2, kC, kD, fd, b3, fe, b4, b5, ff int32
	var kE, b6, b7, b8, aL, b9, kF, kG, fg, fh, ca, cb, cc, cd, fi, ce int32
	var fj, kH, fk, kI, kJ, fl, Z, R, kK, fm, cf, kL, kM, fn, kN, kO int32
	var kP, fo, kQ, fp, fq, fr, aM, aN, aO, cg, ch, ci, kR, kS, kT, aP int32
	var aQ, fs, kU, S, ft, cj, fu, fv, fw, aR, fx, ck, cl, fy, cm, kV int32
	var kW, fz, cn, fA, co, cp, fB, kX, cq, cr, cs, aS, ct, kY, kZ, fC int32
	var fD, cu, cv, cw, cx, fE, cy, fF, k0, fG, k1, k2, fH, aa, k3, fI int32
	var fJ, k4, k5, fK, fL, fM, p, cz, k6, k7, k8, k9, aT, la, lb, lc int32
	var ab, cA, i, cB, ld, fN, ac, le, lf, fO, fP, fQ, fR, lg, lh, fS int32
	var fT, fU, fV, fW, li, lj, fX, fY, fZ, cC, cD, f0, aU, aV, aW, aX int32
	var aY, aZ, lk, f1, f2, f3, f4, a0, f5, cE, cF, f6, cG, ll, lm, f7 int32
	var cH, f8, cI, cJ, f9, ln, cK, cL, cM, a1, cN, lo, lp, ga, gb, cO int32
	var cP, cQ, cR, gc, cS, gd, lq, ge, lr, ls, gf, ad, lt, gg, gh, lu int32
	var lv, gi, T, gj, cT, gk, gl, gm, a2, gn, cU, cV, gp, cW, lw, lx int32
	var gq, cX, gr, cY, cZ, gs, ly, c0, c1, c2, a3, c3, lz, lA, gt, gu int32
	var c4, c5, c6, c7, gv, c8, gw, lB, gx, lC, lD, gy, ae, lE, gz, gA int32
	var lF, lG, c9, lH, gB, v, af, lI, lJ, lK, lL, gC, gD, gE, gF, a4 int32
	var gG, da, db, gH, dc, lM, lN, gI, dd, gJ, de, df, gK, lO, dg, dh int32
	var di, a5, dj, lP, lQ, gL, gM, dk, dl, dm, dn, gN, do, gO, lR, gP int32
	var lS, lT, gQ, ag, lU, gR, gS, lV, lW, dp, lX, gT, gU, lY, lZ, gV int32
	var a6, gW, gX, gY, gZ, l1, l2, a7, a8, g0, l3, l4, dq, l5, g1, l6 int32
	var l7, a9, g2, g3, g4, g5, g6, l8, l9, ba, bb, g7, ma, mb, dr, mc int32
	var g8, g9, md, ds, bc, ha, dt, hb, hc, du, hd, dv, bd, he, hf, hg int32
	var hh, G, hi, hj, hk, hl, hm, f, be, w, hn, me, ho, mf, hp, ah int32
	var hq, dw, dx, hr, hs, ht, mg, mh, dy, dz, hu, hv, mi, mj, dA, dB int32
	var hw, mk, ml, x, H, dC, hx, hy, mm, hz, hA, mn, hB, mo, I, hC int32
	var mp, y, l, hD, dD, mq, mr, ms, mt, mu, hE, mv, hF, hG, dE, hH int32
	var hI, mw, ai, hJ, hK, bf, hL, aj, hM, mx, hN, hO, hP, hQ, my, mz int32
	var mA, dF, dG, hR, mB, mC, mD, dH, mE, dI, hS, hT, hU, mF, mG, mH int32
	var dJ, mI, dK, bg, hV, dL, hW, hX, dM, hY, dN, ak, hZ, h0, h1, h2 int32
	var J, h3, h4, h5, h6, h7, g, bh, z, h8, mJ, q, h9, dO, dP, ia int32
	var mK, dQ, ib, ic, mL, mM, dR, dS, id, ie, mN, mO, dT, dU, ig, mP int32
	var mQ, A, K, dV, ih, ii, mR, ij, ik, mS, il, mT, L, im, n, in int32
	var dW, mU, mV, mW, mX, mY, io, mZ, ip, iq, dX, ir, is, m0, it, iu int32
	var iv, iw, ix, t, iy, bi, m1, iz, dY, iA, bj, iB, iC, m2, m3, m4 int32
	var d, m5, m6, iD, N, m7, m8, m9, na, nb, nc, nd, e, bk, bl, dZ int32
	var bm, d0, ne, al, bn, bo, am, nf, iE, ng, iF, U, iG, d1, iH, iI int32
	var nh, ni, nj, nk, bp, bq, d2, br, d3, nl, an, bs, bt, ao, nm, iJ int32
	var nn, iK, V, iL, d4, iM, iN, no, np, nq, nr, bu, bv, d5, bw, d6 int32
	var ns, ap, bx, by, aq, nt, iO, nu, iP, W, iQ, d7, iR, iS, nv, B int32
	var bz, bA, nw, nx, ny, iT, iU, iV, nz, ar, nA, d8, bB, bC, bD, d9 int32
	var bE, ea, eb, iW, as, bF, bG, at, nB, iX, iY, iZ, i0, X, i1, ec int32
	var i2, i3, nC, i4, au, i5, bH, nD, nE, nF, nG, i6, nH, i7, nI, av int32
	var nJ, i8, ed, ee, i9, ef, eg, ja, jb, jc, eh, ei, jd, ej, ek, je int32
	var jf, jg, nK, nL, jh, nM, j, ji, jj, el, nN, bI, nO, em, jk, bJ int32
	var nP, nQ, nR, jl, bK, nS, nT, jm, nU, jn, nV, jo, nW, jp, aw, nX int32
	var en, u, bL, jq, nY, jr, js, eo, jt, bM, ju, jv, jw, jx, jy, ep int32
	var jz, nZ, eq, jA, n0, jB, n1, jC, jD, jE, jF, er, n2, jG, O, n3 int32
	var n4, es, jH, bN, n5, n6, n7, n8, jI, et, ax, n9, oa, ob, oc, bO int32
	var od, oe, jJ, of, jK, og, jL, jM, oh, oi, bP, oj, jN, k, jO, ok int32
	var ay, ol, jP, eu, ev, jQ, ew, ex, jR, jS, jT, ey, ez, jU, eA, eB int32
	var jV, jW, jX, om, on, jY, jZ, j0, j1, j2, oo, eC, eD, bQ, op, oq int32
	var eE, eF, h, o, j3, bR, or, j4, eG, j5, bS, j6, j7, os, ot, eH int32
	var eI, j8, eJ, eK, j9, ka, kb, eL, eM, kc, eN, eO, kd, ke, ou, ov int32
	var az, ow, kf, kg, kh, ki, eP, kj, ox, eQ, oy, oz, oA, eR, kk, oB int32
	var kl int32
	var km, aA, aB, aC, kn, ko, kp, kq, C, kr, ks, D, oC int64
	_, _, _, _, _, _ = nh, no, nv, nR, n7, oa
	r = 0
	kt = m.G0
	c = kt - 432
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 100
	ku = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ku <= r {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aB
	h = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if o == 0 {
		goto t
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if j3 != 0 {
		goto aQ
	}
aR:
	eG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	j5 = 0
	if base.B2i32(eG == j5)|base.B2i32(eG == 25542640) == j5 {
		goto aS
	}
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j6 = 0
	if base.B2i32(bS == 25542640)|base.B2i32(bS == j6)|base.B2i32(bS == o+20) == j6 {
		goto aU
	}
aV:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = j7
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j7
	os = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(os != 19700503) != 0 {
		goto t
	}
	ot = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if ot != 19641227 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
t:
	eH = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if eH == 0 {
		goto O
	}
	eI = eH - 4
	j8 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if j8 != 0 {
		goto aW
	}
aX:
	if eI == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, eI)
	a = m.M
	b = m.StepsLeft
O:
	kb = *(*int32)(unsafe.Add(a, uint32(h)+164))
	if kb != 25542640 {
		goto aY
	}
aZ:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if eL == 0 {
		goto P
	}
	eM = eL - 4
	kc = *(*int32)(unsafe.Add(a, uint32(eM)))
	if kc != 0 {
		goto a0
	}
a1:
	if eM == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, eM)
	a = m.M
	b = m.StepsLeft
P:
	ou = *(*int32)(unsafe.Add(a, uint32(h)+140))
	m.StepsLeft = b - 1
	Fn8591(m, ou)
	a = m.M
	b = m.StepsLeft
	ov = *(*int32)(unsafe.Add(a, uint32(h)+136))
	m.StepsLeft = b - 1
	Fn8591(m, ov)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8591(m, h+28)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if az == 0 {
		goto Q
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if ow == 0 {
		goto R
	}
	kf = *(*int32)(unsafe.Add(a, uint32(az)))
	if kf == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, kf)
	a = m.M
	b = m.StepsLeft
R:
	if az == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
Q:
	kg = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if 0 < kg {
		goto a2
	}
a3:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+96)))
	if oB == 0 {
		goto S
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if kl == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = h + 432
	m.StepsLeft = b
	return
a4:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 9
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = P
	m.StepsLeft = b - 1
	eT = Fn8848(m, P, P, 8469141, 2, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eT
	kw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P < kw {
		h = c
		goto e
	}
	eU = c + 312
	eV = 0
	base.MemoryFill(m, eU, eV, int32(112))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 25856216
	m.StepsLeft = b - 1
	bU = Fn8850(m, eT, 8397024, eU, l0)
	a = m.M
	b = m.StepsLeft
	kx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eV < kx {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = ky
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = aE + 20
	Y = bV & 268435455
	switch int32(uint32(bV)>>28) - 2 {
	case 0:
		goto a5
	default:
	case 2:
		goto a6
	case 3:
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
u:
	t = c + 312
	iy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if iy != 0 {
		goto a8
	}
a9:
	dY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	iA = 0
	if base.B2i32(dY == iA)|base.B2i32(dY == 25542640) == iA {
		goto ba
	}
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	iB = 0
	if base.B2i32(bj == 25542640)|base.B2i32(bj == iB)|base.B2i32(bj == c+332) == iB {
		goto bc
	}
bd:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = iC
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = iC
	m2 = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if base.B2i32(t == 25542640)|base.B2i32(m2 != 19700503) != 0 {
		goto T
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if m3 != 19641227 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
T:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < m4 {
		h = c
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 296)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto be
	}
	jh = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = jh
	nM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nM <= jh {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = 0
	eE = l0
	eF = c
V:
	*(*int32)(unsafe.Add(a, uint32(eE))) = 7
	h = eF
	goto e
aO:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 4745
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4744
	kv = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(kv)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 127
	m.StepsLeft = b - 1
	bT = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bT
	if bT == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 7
		goto aP
	}
	aD = r
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = bT + aD
	km = 2147483649
	*(*int64)(unsafe.Add(a, uint32(E))) = km
	*(*int64)(unsafe.Add(a, uint32(E+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(E+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(E+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(E+24))) = km
	if uint32(aD) <= 1487 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 63
	m.StepsLeft = b - 1
	F = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = eS
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eS
	h = c
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(E+36))) = 2147483649
	aD = aD + 48
	goto bf
j:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aI
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = s
	Q = c + 268
	e8 = 8573654
	bZ = c + 292
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e9 != 0 {
		goto bh
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ff <= 0 {
		goto bi
	}
	kE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b7 = ff
	b8 = s
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(uint32(b7+b8) >> 1)
	b9 = *(*int32)(unsafe.Add(a, uint32(kE+aL<<2)))
	if 0 <= b9 {
		goto bk
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	fg = kG + b9&2147483647
bl:
	m.StepsLeft = b - 1
	fh = Fn1015(m, e8, fg)
	a = m.M
	b = m.StepsLeft
	if fh < 0 {
		goto bm
	}
	if fh == 0 {
		cc = aL
		cd = b6
		goto W
	}
	ca = b7
	cb = aL + 1
bn:
	if cb < ca {
		b7 = ca
		b8 = cb
		goto bj
	}
	Z = 0
k:
	if Z != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
b:
	iv = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if iv != 25542640 {
		goto bp
	}
bq:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if iw != 25542640 {
		goto br
	}
bs:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if ix == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, ix)
	a = m.M
	b = m.StepsLeft
	goto u
X:
	bY = 0
	aF = bY
	aG = bY
	aH = r
	aI = r
	aJ = bY
	goto j
bt:
	kB = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e4 = 2
	e5 = kB + Y<<(uint(e4)%32)
	e6 = e5 + e4
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	bX = 1
	e7 = 0
	aF = bW
	aG = e7
	aH = e6 + bW<<(uint(bX)%32) + (bW^-1)&bX<<(uint(bX)%32)
	aI = e6
	aJ = e7
	goto j
a6:
	if Y == 0 {
		goto X
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e0 = 2
	e1 = kA + Y<<(uint(e0)%32)
	e2 = e1 + 4
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aF = e3
	aG = e2
	aH = e2 + e3<<(uint(e0)%32)
	aI = r
	aJ = 0
	goto j
a7:
	kz = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	eW = 1
	eX = kz + Y<<(uint(eW)%32)
	eY = eX + 2
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	aF = eZ
	aG = 0
	aH = r
	aI = eY
	aJ = eY + eZ<<(uint(eW)%32)
	goto j
a5:
	if Y != 0 {
		goto bt
	}
	goto X
a:
	it = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if it != 25542640 {
		goto bu
	}
bv:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if iu == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+132)) = uint8(gU)
	m.StepsLeft = b - 1
	lY = Fn8589(m, aP>>(uint(gU)%32), l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = lY
	if 0 < aP {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	l6 = Fn8589(m, aQ>>1, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l6
	if 0 < aQ {
		goto by
	}
bz:
	md = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < md {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+244))
	bc = base.I32_div_s(ds, int32(3))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bc
	ha = -1
	kp = base.I64_extend_i32_u(bc) * 28
	dt = base.I32_wrap_i64(kp)
	hb = dt + 4
	if uint32(hb) < uint32(dt) {
		goto bA
	}
	hc = hb
bB:
	if base.I32_wrap_i64(int64(uint64(kp)>>32)) != 0 {
		goto bC
	}
	du = hc
bD:
	if du == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	hd = Fn1061(m, du)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		goto bF
	}
	dv = hd
bG:
	*(*int32)(unsafe.Add(a, uint32(dv))) = bc
	bd = dv + 4
	if 5 <= uint32(ds+2) {
		goto bH
	}
	ho = ds
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bd
	if 0 < ho {
		goto bJ
	}
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if ai <= 0 {
		goto Y
	}
	hJ = ai << 2
	if hJ == 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	hK = Fn1061(m, hJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = hK
	if hK == 0 {
		goto bM
	}
bN:
	bf = 0
	hL = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if ai != 1 {
		goto bO
	}
	hS = bf
bP:
	hT = hS << 2
	hU = *(*int32)(unsafe.Add(a, uint32(hL+hT)))
	if hU <= 0 {
		dJ = bf
		goto Z
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if mF&1 == 0 {
		dJ = bf
		goto Z
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	dJ = mH + hU
Z:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(mI+hT))) = dJ
Y:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if dK <= 0 {
		goto a
	}
	bg = base.I32_div_u_s(dK, int32(3))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bg
	hV = -1
	kr = base.I64_extend_i32_u(bg) * 28
	dL = base.I32_wrap_i64(kr)
	hW = dL + 4
	if uint32(hW) < uint32(dL) {
		goto bQ
	}
	hX = hW
bR:
	if base.I32_wrap_i64(int64(uint64(kr)>>32)) != 0 {
		goto bS
	}
	dM = hX
bT:
	if dM == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	hY = Fn1061(m, dM)
	a = m.M
	b = m.StepsLeft
	if hY == 0 {
		goto bV
	}
	dN = hY
bW:
	*(*int32)(unsafe.Add(a, uint32(dN))) = bg
	ak = dN + 4
	if 3 <= uint32(dK) {
		goto bX
	}
bY:
	q = ak
	h9 = 0
	dO = 8
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	ia = 0
	mK = *(*int32)(unsafe.Add(a, uint32(c)+216))
	dQ = mK + dO
	ib = *(*int32)(unsafe.Add(a, uint32(dQ-8)))
	if ib <= ia {
		dR = ia
		goto aa
	}
	ic = 0
	if dP&1 == ic {
		dR = ic
		goto aa
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	dR = mM + ib
aa:
	dS = 0
	id = *(*int32)(unsafe.Add(a, uint32(dQ-4)))
	if id <= dS {
		dT = dS
		goto ab
	}
	ie = 0
	if dP&1 == ie {
		dT = ie
		goto ab
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	dT = mO + id
ab:
	dU = 0
	ig = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if base.B2i32(dP&1 == dU)|base.B2i32(ig <= dU) == dU {
		goto b0
	}
	A = dS
b1:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = dR
	dV = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if uint32((dV-48)&255) <= 9 {
		goto b2
	}
	ik = dV - 65
	if 25 < uint32(ik) {
		L = K
		goto c
	}
	mS = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	il = mS - 65
	if 25 < uint32(il) {
		L = K
		goto c
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if mT != 0 {
		L = K
		goto c
	}
	L = ik*26 + il + 1001
c:
	im = L
b3:
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = im
	n = c + 180
	in = 0
	dW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(dW == in)|base.B2i32(dW == 25542640) == in {
		goto b4
	}
b5:
	mU = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(q))) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = mY
	io = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = io
	mZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = mZ
	if io != 0 {
		goto b6
	}
b7:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+192))
	ir = 0
	if base.B2i32(dX == ir)|base.B2i32(dX == 25542640) == ir {
		goto b8
	}
b9:
	is = h9 + 3
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if is < m0 {
		q = q + 28
		h9 = is
		dO = dO + 12
		goto bZ
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ak
	goto a
W:
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if fi != 0 {
		goto cb
	}
	kI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI+cc<<2)))
	fl = kJ
cc:
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = fl
	Z = 1
	goto k
bh:
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fa <= 0 {
		goto cd
	}
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	b0 = fa
	b1 = s
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = b0 + b1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+fc&-2))))
	if b2 < fb {
		goto cf
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fd = kD + b2 + (0 - fb)
cg:
	b3 = int32(uint32(fc) >> 1)
	m.StepsLeft = b - 1
	fe = Fn1015(m, e8, fd)
	a = m.M
	b = m.StepsLeft
	if fe < 0 {
		goto ch
	}
	if fe == 0 {
		cc = b3
		cd = aK
		goto W
	}
	b4 = b0
	b5 = b3 + 1
ci:
	if b5 < b4 {
		b0 = b4
		b1 = b5
		goto ce
	}
	Z = 0
	goto k
cd:
	Z = 0
	goto k
cf:
	kC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fd = kC + b2
	goto cg
ch:
	b4 = b3
	b5 = b1
	goto ci
bi:
	Z = 0
	goto k
bk:
	kF = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fg = kF + b9
	goto bl
bm:
	ca = aL
	cb = b8
	goto bn
cb:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(fi+cc<<1))))
	fj = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	if fj <= ce {
		goto cj
	}
	fk = ce
ck:
	fl = fk | 1610612736
	goto cc
cj:
	kH = *(*int32)(unsafe.Add(a, uint32(cd)+28))
	fk = kH + (ce - fj)
	goto ck
bo:
	R = 0
	kK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R < kK {
		aM = s
		aN = R
		aO = R
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+304))
	cf = fm & 268435455
	switch int32(uint32(fm)>>28) - 8 {
	case 0:
		goto cl
	case 1:
		goto cm
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	fp = 0
	fq = fp
	fr = fp
cn:
	aM = fq
	aN = fr
	aO = R
w:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = aM
	cg = c + 24
	ch = c + 268
	ci = c + 292
	m.StepsLeft = b - 1
	kR = Fn8521(m, cg, ch, 8445190, ci, c+264, c+252, l0)
	a = m.M
	b = m.StepsLeft
	if kR == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kS = Fn8521(m, cg, ch, 8445176, ci, c+260, c+248, l0)
	a = m.M
	b = m.StepsLeft
	if kS == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kT = Fn8522(m, cg, ch, 8477561, ci, c+228, c+256, c+244, l0)
	a = m.M
	b = m.StepsLeft
	if kT == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if aP&1 != 0 {
		goto ac
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if aQ&1 != 0 {
		goto ac
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+244))
	kU = base.I32_rem_s(fs, int32(3))
	if kU == 0 {
		goto co
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
cm:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+296))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	fo = kP + cf<<1
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	fq = fo + 2
	fr = kQ
	goto cn
cl:
	if cf != 0 {
		kL = *(*int32)(unsafe.Add(a, uint32(c)+296))
		kM = *(*int32)(unsafe.Add(a, uint32(kL)+4))
		fn = kM + cf<<2
		kN = *(*int32)(unsafe.Add(a, uint32(fn)))
		aM = 0
		aN = kN
		aO = fn + 4
		goto w
	}
	aM = 0
	aN = R
	aO = R
	goto w
co:
	if fs == 0 {
		goto cp
	}
	S = c + 268
	ft = 8516109
	cj = c + 292
	fu = 0
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if fv != 0 {
		goto cq
	}
	fB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if fB <= 0 {
		goto cr
	}
	kX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	cr = fB
	cs = fu
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(uint32(cr+cs) >> 1)
	ct = *(*int32)(unsafe.Add(a, uint32(kX+aS<<2)))
	if 0 <= ct {
		goto ct
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	fC = kZ + ct&2147483647
cu:
	m.StepsLeft = b - 1
	fD = Fn1015(m, ft, fC)
	a = m.M
	b = m.StepsLeft
	if fD < 0 {
		goto cv
	}
	if fD == 0 {
		cw = aS
		cx = cq
		goto ad
	}
	cu = cr
	cv = aS + 1
cw:
	if cv < cu {
		cr = cu
		cs = cv
		goto cs
	}
	aa = 0
l:
	if aa == 0 {
		goto cx
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k3 <= 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
ad:
	fE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if fE != 0 {
		goto cA
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+cw<<2)))
	fH = k2
cB:
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = fH
	aa = 1
	goto l
cq:
	fw = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if fw <= 0 {
		goto cC
	}
	aR = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	ck = fw
	cl = fu
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = ck + cl
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(fv+fy&-2))))
	if cm < fx {
		goto cE
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	fz = kW + cm + (0 - fx)
cF:
	cn = int32(uint32(fy) >> 1)
	m.StepsLeft = b - 1
	fA = Fn1015(m, ft, fz)
	a = m.M
	b = m.StepsLeft
	if fA < 0 {
		goto cG
	}
	if fA == 0 {
		cw = cn
		cx = aR
		goto ad
	}
	co = ck
	cp = cn + 1
cH:
	if cp < co {
		ck = co
		cl = cp
		goto cD
	}
	aa = 0
	goto l
cC:
	aa = 0
	goto l
cE:
	kV = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fz = kV + cm
	goto cF
cG:
	co = cn
	cp = cl
	goto cH
cr:
	aa = 0
	goto l
ct:
	kY = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	fC = kY + ct
	goto cu
cv:
	cu = aS
	cv = cs
	goto cw
cA:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(fE+cw<<1))))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)+32))
	if fF <= cy {
		goto cI
	}
	fG = cy
cJ:
	fH = fG | 1610612736
	goto cB
cI:
	k0 = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	fG = k0 + (cy - fF)
	goto cJ
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fK + 4
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = c + 292
	cz = c + 224
	k6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if fL < k6 {
		goto af
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if k7 != 0 {
		goto cK
	}
	aT = fM
cL:
	la = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = la + 20
	lb = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = lc
af:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ab
	cA = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if cA <= ab {
		goto cM
	}
	if cA == 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA
	goto a
cN:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	fK = k5 + fJ<<2
	goto ae
cy:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if fI&-268435456 != 268435456 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 17
		goto cz
	}
	fJ = fI & 268435455
	if fJ != 0 {
		goto cN
	}
	fK = 25856200
	goto ae
cK:
	m.StepsLeft = b - 1
	k8 = Fn8850(m, fM, 8490758, c+312, cz)
	a = m.M
	b = m.StepsLeft
	k9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 0 < k9 {
		goto af
	}
	aT = k8
	goto cL
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto a
cM:
	i = c + 180
	cB = 0
	ld = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cB < ld {
		goto cO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = fN & 268435455
	switch int32(uint32(fN)>>28) - 2 {
	case 0:
		goto cP
	default:
	case 2:
		goto cQ
	case 3:
		goto cR
	}
	ko = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = ko
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ko
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
ag:
	lk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lk {
		goto a
	}
	f1 = 8516109
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f3 != 0 {
		goto cS
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f9 <= 0 {
		goto cT
	}
	ln = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cL = f9
	cM = f2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(uint32(cL+cM) >> 1)
	cN = *(*int32)(unsafe.Add(a, uint32(ln+a1<<2)))
	if 0 <= cN {
		goto cV
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	ga = lp + cN&2147483647
cW:
	m.StepsLeft = b - 1
	gb = Fn1015(m, f1, ga)
	a = m.M
	b = m.StepsLeft
	if gb < 0 {
		goto cX
	}
	if gb == 0 {
		cQ = a1
		cR = cK
		goto ah
	}
	cO = cL
	cP = a1 + 1
cY:
	if cP < cO {
		cL = cO
		cM = cP
		goto cU
	}
	ad = 0
m:
	if ad != 0 {
		goto cZ
	}
c0:
	T = c + 180
	gj = 8440532
	cT = c + 292
	gk = 0
	gl = *(*int32)(unsafe.Add(a, uint32(T)))
	if gl != 0 {
		goto c1
	}
	gs = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if gs <= 0 {
		goto c2
	}
	ly = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	c1 = gs
	c2 = gk
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(uint32(c1+c2) >> 1)
	c3 = *(*int32)(unsafe.Add(a, uint32(ly+a3<<2)))
	if 0 <= c3 {
		goto c4
	}
	lA = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	gt = lA + c3&2147483647
c5:
	m.StepsLeft = b - 1
	gu = Fn1015(m, gj, gt)
	a = m.M
	b = m.StepsLeft
	if gu < 0 {
		goto c6
	}
	if gu == 0 {
		c6 = a3
		c7 = c0
		goto ai
	}
	c4 = c1
	c5 = a3 + 1
c7:
	if c5 < c4 {
		c1 = c4
		c2 = c5
		goto c3
	}
	ae = 0
n:
	if ae != 0 {
		goto c8
	}
c9:
	gB = c + 24
	v = c + 180
	af = c + 292
	m.StepsLeft = b - 1
	lI = Fn8521(m, gB, v, 8440521, af, c+220, c+212, l0)
	a = m.M
	b = m.StepsLeft
	if lI == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lJ = Fn8522(m, gB, v, 8477568, af, c+228, c+216, c+208, l0)
	a = m.M
	b = m.StepsLeft
	if lJ == 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(c)+208))
	lL = base.I32_rem_s(lK, int32(3))
	if lL != 0 {
		goto x
	}
	gC = 8447981
	gD = 0
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if gE != 0 {
		goto da
	}
	gK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if gK <= 0 {
		goto db
	}
	lO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dh = gK
	di = gD
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(uint32(dh+di) >> 1)
	dj = *(*int32)(unsafe.Add(a, uint32(lO+a5<<2)))
	if 0 <= dj {
		goto dd
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	gL = lQ + dj&2147483647
de:
	m.StepsLeft = b - 1
	gM = Fn1015(m, gC, gL)
	a = m.M
	b = m.StepsLeft
	if gM < 0 {
		goto df
	}
	if gM == 0 {
		dm = a5
		dn = dg
		goto aj
	}
	dk = dh
	dl = a5 + 1
dg:
	if dl < dk {
		dh = dk
		di = dl
		goto dc
	}
	ag = 0
o:
	if ag == 0 {
		goto v
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lU <= 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	kn = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = kn
	*(*int64)(unsafe.Add(a, uint32(i))) = kn
	goto ag
p:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	goto ag
ak:
	aU = 0
	aV = aU
	aW = aU
	aX = aU
	aY = aU
	aZ = cB
	goto p
di:
	li = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+4))
	fX = 2
	fY = lj + ac<<(uint(fX)%32)
	fZ = fY + fX
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	cD = 1
	f0 = 0
	aV = f0
	aW = cC
	aX = fZ
	aY = f0
	aZ = fZ + cC<<(uint(cD)%32) + (cC^-1)&cD<<(uint(cD)%32)
	goto p
cQ:
	if ac == 0 {
		goto ak
	}
	lg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	fS = 2
	fT = lh + ac<<(uint(fS)%32)
	fU = fT + 4
	fV = *(*int32)(unsafe.Add(a, uint32(fT)))
	fW = 0
	aV = fU
	aW = fV
	aX = fW
	aY = fW
	aZ = fU + fV<<(uint(fS)%32)
	goto p
cR:
	le = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+8))
	fO = 1
	fP = lf + ac<<(uint(fO)%32)
	fQ = fP + 2
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	aV = 0
	aW = fR
	aX = fQ
	aY = fQ + fR<<(uint(fO)%32)
	aZ = cB
	goto p
cP:
	if ac != 0 {
		goto di
	}
	goto ak
ah:
	gc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gc != 0 {
		goto dj
	}
	lr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(lr+cQ<<2)))
	gf = ls
dk:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gf
	ad = 1
	goto m
cS:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f4 <= 0 {
		goto dl
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	cE = f4
	cF = f2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = cE + cF
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(f3+f6&-2))))
	if cG < f5 {
		goto dn
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	f7 = lm + cG + (0 - f5)
do:
	cH = int32(uint32(f6) >> 1)
	m.StepsLeft = b - 1
	f8 = Fn1015(m, f1, f7)
	a = m.M
	b = m.StepsLeft
	if f8 < 0 {
		goto dp
	}
	if f8 == 0 {
		cQ = cH
		cR = a0
		goto ah
	}
	cI = cE
	cJ = cH + 1
dq:
	if cJ < cI {
		cE = cI
		cF = cJ
		goto dm
	}
	ad = 0
	goto m
dl:
	ad = 0
	goto m
dn:
	ll = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f7 = ll + cG
	goto do
dp:
	cI = cH
	cJ = cF
	goto dq
cT:
	ad = 0
	goto m
cV:
	lo = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ga = lo + cN
	goto cW
cX:
	cO = a1
	cP = cM
	goto cY
dj:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(gc+cQ<<1))))
	gd = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	if gd <= cS {
		goto dr
	}
	ge = cS
ds:
	gf = ge | 1610612736
	goto dk
dr:
	lq = *(*int32)(unsafe.Add(a, uint32(cR)+28))
	ge = lq + (cS - gd)
	goto ds
cZ:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lt <= 0 {
		goto dt
	}
du:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gi + 4
	goto c0
dv:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+296))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	gi = lv + gh<<2
	goto al
dt:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if gg&-268435456 != 268435456 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 17
		goto du
	}
	gh = gg & 268435455
	if gh != 0 {
		goto dv
	}
	gi = 25856200
	goto al
ai:
	gv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if gv != 0 {
		goto dw
	}
	lC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(lC+c6<<2)))
	gy = lD
dx:
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = gy
	ae = 1
	goto n
c1:
	gm = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if gm <= 0 {
		goto dy
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	cU = gm
	cV = gk
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = cU + cV
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(gl+gp&-2))))
	if cW < gn {
		goto dA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	gq = lx + cW + (0 - gn)
dB:
	cX = int32(uint32(gp) >> 1)
	m.StepsLeft = b - 1
	gr = Fn1015(m, gj, gq)
	a = m.M
	b = m.StepsLeft
	if gr < 0 {
		goto dC
	}
	if gr == 0 {
		c6 = cX
		c7 = a2
		goto ai
	}
	cY = cU
	cZ = cX + 1
dD:
	if cZ < cY {
		cU = cY
		cV = cZ
		goto dz
	}
	ae = 0
	goto n
dy:
	ae = 0
	goto n
dA:
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gq = lw + cW
	goto dB
dC:
	cY = cX
	cZ = cV
	goto dD
c2:
	ae = 0
	goto n
c4:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gt = lz + c3
	goto c5
c6:
	c4 = a3
	c5 = c2
	goto c7
dw:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(gv+c6<<1))))
	gw = *(*int32)(unsafe.Add(a, uint32(c7)+32))
	if gw <= c8 {
		goto dE
	}
	gx = c8
dF:
	gy = gx | 1610612736
	goto dx
dE:
	lB = *(*int32)(unsafe.Add(a, uint32(c7)+28))
	gx = lB + (c8 - gw)
	goto dF
c8:
	lE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lE <= 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	goto a
am:
	lH = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c9 + 4
	if lH < 1677 {
		goto x
	}
	goto c9
dH:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+296))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	c9 = lG + gA<<2
	goto am
dI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	goto a
dG:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if gz&-268435456 != 268435456 {
		goto dI
	}
	gA = gz & 268435455
	if gA != 0 {
		goto dH
	}
	c9 = 25856200
	goto am
aj:
	gN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gN != 0 {
		goto dJ
	}
	lS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(lS+dm<<2)))
	gQ = lT
dK:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = gQ
	ag = 1
	goto o
da:
	gF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if gF <= 0 {
		goto dL
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	da = gF
	db = gD
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = da + db
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(gE+gH&-2))))
	if dc < gG {
		goto dN
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	gI = lN + dc + (0 - gG)
dO:
	dd = int32(uint32(gH) >> 1)
	m.StepsLeft = b - 1
	gJ = Fn1015(m, gC, gI)
	a = m.M
	b = m.StepsLeft
	if gJ < 0 {
		goto dP
	}
	if gJ == 0 {
		dm = dd
		dn = a4
		goto aj
	}
	de = da
	df = dd + 1
dQ:
	if df < de {
		da = de
		db = df
		goto dM
	}
	ag = 0
	goto o
dL:
	ag = 0
	goto o
dN:
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	gI = lM + dc
	goto dO
dP:
	de = dd
	df = db
	goto dQ
db:
	ag = 0
	goto o
dd:
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gL = lP + dj
	goto de
df:
	dk = a5
	dl = di
	goto dg
dJ:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(gN+dm<<1))))
	gO = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if gO <= do {
		goto dR
	}
	gP = do
dS:
	gQ = gP | 1610612736
	goto dK
dR:
	lR = *(*int32)(unsafe.Add(a, uint32(dn)+28))
	gP = lR + (do - gO)
	goto dS
an:
	lX = *(*int32)(unsafe.Add(a, uint32(dp)))
	gT = 4
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = dp + gT
	if lX < gT {
		goto x
	}
	goto v
dT:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+296))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+4))
	dp = lW + gS<<2
	goto an
dU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	goto a
dh:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if gR&-268435456 != -536870912 {
		goto dU
	}
	gS = gR & 268435455
	if gS != 0 {
		goto dT
	}
	dp = 25856200
	goto an
bw:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+264))
	gV = 0
	a6 = lZ
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	gX = 0
	gY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if gY <= gX {
		a7 = gX
		goto ao
	}
	gZ = 0
	if gW&1 == gZ {
		a7 = gZ
		goto ao
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = l2 + gY
ao:
	a8 = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if base.B2i32(gW&1 == a8)|base.B2i32(g0 <= a8) == a8 {
		goto dW
	}
	dq = a8
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dq
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = dq
	m.StepsLeft = b - 1
	Fn8594(m, c+180, l5, c+20, c+16, 3, l0)
	a = m.M
	b = m.StepsLeft
	g1 = gV + 2
	if g1 < aP {
		gV = g1
		a6 = a6 + 8
		goto dV
	}
	goto bx
dW:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	dq = l4 + g0
	goto dX
by:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	a9 = l7
	g2 = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if g5 <= g4 {
		ba = g4
		goto ap
	}
	g6 = 0
	if g3&1 == g6 {
		ba = g6
		goto ap
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ba = l9 + g5
ap:
	bb = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if base.B2i32(g3&1 == bb)|base.B2i32(g7 <= bb) == bb {
		goto dZ
	}
	dr = bb
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dr
	mc = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = dr
	g8 = 8
	m.StepsLeft = b - 1
	Fn8594(m, c+180, mc, c+12, c+g8, 3, l0)
	a = m.M
	b = m.StepsLeft
	g9 = g2 + 2
	if g9 < aQ {
		a9 = a9 + g8
		g2 = g9
		goto dY
	}
	goto bz
dZ:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	dr = mb + g7
	goto d0
bF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	goto a
bA:
	hc = ha
	goto bB
bC:
	du = ha
	goto bD
bE:
	dv = 25542640
	goto bG
bH:
	he = 28
	hf = dt - he
	hg = base.I32_div_u_s(hf, he)
	hh = 3
	if hg&hh != hh {
		goto d1
	}
	hm = bd
d2:
	if 84 <= uint32(hf) {
		goto d3
	}
d4:
	me = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ho = me
	goto bI
d1:
	G = bd
	hi = 0 - (hg+1)&3
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 8522472
	kq = 0
	*(*int64)(unsafe.Add(a, uint32(G+12))) = kq
	hj = 8637602
	*(*int32)(unsafe.Add(a, uint32(G+8))) = hj
	*(*int32)(unsafe.Add(a, uint32(G+4))) = hj
	*(*int64)(unsafe.Add(a, uint32(G+20))) = kq
	hk = G + 28
	hl = hi + 1
	if hl != 0 {
		G = hk
		hi = hl
		goto d5
	}
	hm = hk
	goto d2
d3:
	f = hm
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 8522472
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f+12))) = C
	w = 8637602
	*(*int32)(unsafe.Add(a, uint32(f+8))) = w
	*(*int32)(unsafe.Add(a, uint32(f+4))) = w
	*(*int64)(unsafe.Add(a, uint32(f+20))) = C
	*(*int64)(unsafe.Add(a, uint32(f+40))) = C
	*(*int32)(unsafe.Add(a, uint32(f+36))) = w
	*(*int32)(unsafe.Add(a, uint32(f+32))) = w
	*(*int32)(unsafe.Add(a, uint32(f+28))) = be
	*(*int64)(unsafe.Add(a, uint32(f+48))) = C
	*(*int64)(unsafe.Add(a, uint32(f+68))) = C
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = w
	*(*int32)(unsafe.Add(a, uint32(f+60))) = w
	*(*int32)(unsafe.Add(a, uint32(f+56))) = be
	*(*int64)(unsafe.Add(a, uint32(f+76))) = C
	*(*int32)(unsafe.Add(a, uint32(f+92))) = w
	*(*int32)(unsafe.Add(a, uint32(f+88))) = w
	*(*int32)(unsafe.Add(a, uint32(f+84))) = be
	*(*int64)(unsafe.Add(a, uint32(f+104))) = C
	*(*int64)(unsafe.Add(a, uint32(f+96))) = C
	hn = f + 112
	if hn != bd+bc*28 {
		f = hn
		goto d6
	}
	goto d4
bJ:
	mf = *(*int32)(unsafe.Add(a, uint32(c)+256))
	hp = 0
	ah = mf
	hq = hp
	dw = hp
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	hr = 0
	hs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hs <= hr {
		dy = hr
		goto aq
	}
	ht = 0
	if dx&1 == ht {
		dy = ht
		goto aq
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	dy = mh + hs
aq:
	dz = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hu <= dz {
		dA = dz
		goto ar
	}
	hv = 0
	if dx&1 == hv {
		dA = hv
		goto ar
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	dA = mj + hu
ar:
	dB = 0
	hw = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if base.B2i32(dx&1 == dB)|base.B2i32(hw <= dB) == dB {
		goto d8
	}
	x = dz
d9:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = dy
	dC = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if uint32((dC-48)&255) <= 9 {
		goto ea
	}
	hA = dC - 65
	if 25 < uint32(hA) {
		I = H
		goto d
	}
	mn = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	hB = mn - 65
	if 25 < uint32(hB) {
		I = H
		goto d
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if mo != 0 {
		I = H
		goto d
	}
	I = hA*26 + hB + 1001
d:
	hC = I
eb:
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = hC
	mp = *(*int32)(unsafe.Add(a, uint32(c)+148))
	y = mp + dw
	l = c + 180
	hD = 0
	dD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if base.B2i32(dD == hD)|base.B2i32(dD == 25542640) == hD {
		goto ec
	}
ed:
	mq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(y))) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = mu
	hE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hE
	mv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = mv
	if hE != 0 {
		goto ee
	}
ef:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+192))
	hH = 0
	if base.B2i32(dE == hH)|base.B2i32(dE == 25542640) == hH {
		goto eg
	}
eh:
	hI = hq + 3
	mw = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if hI < mw {
		ah = ah + 12
		hq = hI
		dw = dw + 28
		goto d7
	}
	goto bK
d8:
	mk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	x = ml + hw
	goto d9
ea:
	hx = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	if uint32((hx-58)&255) < 246 {
		I = H
		goto d
	}
	hy = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if uint32((hy-58)&255) < 246 {
		I = H
		goto d
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if mm != 0 {
		I = H
		goto d
	}
	hz = 10
	hC = (dC*hz+hx)*hz + hy - 5327
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hF
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hF
	hG = 8637602
	*(*int32)(unsafe.Add(a, uint32(l))) = hG
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = hG
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto eh
bM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25542640
	goto bN
bO:
	aj = 0
	hM = bf
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)+164))
	hN = 0
	hO = aj + hL
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP <= hN {
		dF = hN
		goto as
	}
	hQ = 0
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if my&1 == hQ {
		dF = hQ
		goto as
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	dF = mA + hP
as:
	*(*int32)(unsafe.Add(a, uint32(mx+aj))) = dF
	dG = 0
	hR = *(*int32)(unsafe.Add(a, uint32(hO+4)))
	if hR <= dG {
		dH = dG
		goto at
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if mB&1 == 0 {
		dH = dG
		goto at
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	dH = mD + hR
at:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(mE+aj+4))) = dH
	dI = hM + 2
	if ai&2147483646 != dI {
		aj = aj + 8
		hM = dI
		goto ei
	}
	if ai&1 == 0 {
		goto Y
	}
	hS = dI
	goto bP
bV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto a
bQ:
	hX = hV
	goto bR
bS:
	dM = hV
	goto bT
bU:
	dN = 25542640
	goto bW
bX:
	hZ = 28
	h0 = dL - hZ
	h1 = base.I32_div_u_s(h0, hZ)
	h2 = 3
	if h1&h2 != h2 {
		goto ej
	}
	h7 = ak
ek:
	if 84 <= uint32(h0) {
		goto el
	}
em:
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if mJ <= 0 {
		goto ca
	}
	goto bY
ej:
	J = ak
	h3 = (h1 + 1) & 3
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 8522472
	ks = 0
	*(*int64)(unsafe.Add(a, uint32(J+12))) = ks
	h4 = 8637602
	*(*int32)(unsafe.Add(a, uint32(J+8))) = h4
	*(*int32)(unsafe.Add(a, uint32(J+4))) = h4
	*(*int64)(unsafe.Add(a, uint32(J+20))) = ks
	h5 = J + 28
	h6 = h3 - 1
	if h6 != 0 {
		J = h5
		h3 = h6
		goto en
	}
	h7 = h5
	goto ek
el:
	g = h7
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 8522472
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	D = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = D
	z = 8637602
	*(*int32)(unsafe.Add(a, uint32(g+8))) = z
	*(*int32)(unsafe.Add(a, uint32(g+4))) = z
	*(*int64)(unsafe.Add(a, uint32(g+20))) = D
	*(*int64)(unsafe.Add(a, uint32(g+40))) = D
	*(*int32)(unsafe.Add(a, uint32(g+36))) = z
	*(*int32)(unsafe.Add(a, uint32(g+32))) = z
	*(*int32)(unsafe.Add(a, uint32(g+28))) = bh
	*(*int64)(unsafe.Add(a, uint32(g+48))) = D
	*(*int64)(unsafe.Add(a, uint32(g+68))) = D
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = z
	*(*int32)(unsafe.Add(a, uint32(g+60))) = z
	*(*int32)(unsafe.Add(a, uint32(g+56))) = bh
	*(*int64)(unsafe.Add(a, uint32(g+76))) = D
	*(*int32)(unsafe.Add(a, uint32(g+92))) = z
	*(*int32)(unsafe.Add(a, uint32(g+88))) = z
	*(*int32)(unsafe.Add(a, uint32(g+84))) = bh
	*(*int64)(unsafe.Add(a, uint32(g+104))) = D
	*(*int64)(unsafe.Add(a, uint32(g+96))) = D
	h8 = g + 112
	if h8 != ak+bg*28 {
		g = h8
		goto eo
	}
	goto em
b0:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	A = mQ + ig
	goto b1
b2:
	ih = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	if uint32((ih-58)&255) < 246 {
		L = K
		goto c
	}
	ii = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	if uint32((ii-58)&255) < 246 {
		L = K
		goto c
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if mR != 0 {
		L = K
		goto c
	}
	ij = 10
	im = (dV*ij+ih)*ij + ii - 5327
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ip
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ip
	iq = 8637602
	*(*int32)(unsafe.Add(a, uint32(n))) = iq
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = iq
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto b9
bu:
	m.StepsLeft = b - 1
	Fn1062(m, it)
	a = m.M
	b = m.StepsLeft
	goto bv
bp:
	m.StepsLeft = b - 1
	Fn1062(m, iv)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
	goto bs
a8:
	bi = iy
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bi)+64))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = m1 - 1
	iz = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if iz != 0 {
		bi = iz
		goto ep
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto bd
eq:
	*(*int32)(unsafe.Add(a, _consts[184])) = 4772
	h = c
	goto e
au:
	if bQ == 0 {
		eE = eC
		eF = eD
		goto V
	}
	op = *(*int32)(unsafe.Add(a, uint32(bQ)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+4))
	m.StepsLeft = b - 1
	m.T0[oq].(func(*base.Module, int32))(m, bQ)
	a = m.M
	b = m.StepsLeft
	eE = eC
	eF = eD
	goto V
av:
	oo = *(*int32)(unsafe.Add(a, _consts[182]))
	eC = j1
	eD = j2
	bQ = oo
	goto au
aw:
	m.StepsLeft = b - 1
	Fn1062(m, jZ)
	a = m.M
	b = m.StepsLeft
	j1 = jY
	j2 = j0
	goto av
U:
	m.StepsLeft = b - 1
	j = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 25857440
	m.StepsLeft = b - 1
	ji = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ji
	if ji == 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 8
	jj = c + 318
	el = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(nN)
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25837860
	bI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[185])))
	if bI == 0 {
		goto q
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if nO == 0 {
		goto q
	}
	em = bI + 2
	jk = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = jk + 1
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	if nP != 0 {
		em = em + 2
		jk = bJ
		goto eu
	}
	if bJ == 0 {
		goto q
	}
	if bJ < 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	nR = Fn8749(m, c+312, bI, 0, bJ)
	a = m.M
	b = m.StepsLeft
q:
	jl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < jl {
		goto ew
	}
	nW = *(*int32)(unsafe.Add(a, uint32(c)+328))
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+316)))
	if jp&2 != 0 {
		goto ex
	}
	aw = nW
ey:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+320))
	en = base.I32_extend16_s(jp)
	if en < 0 {
		goto ez
	}
	u = en >> 5
eA:
	if u <= 0 {
		goto eB
	}
	bL = aw
	jq = u << 1
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if nY == 126 {
		eo = bL
		goto eD
	}
	jr = 2
	js = jq - jr
	if js != 0 {
		bL = bL + jr
		jq = js
		goto eC
	}
	eo = 0
eD:
	if eo != 0 {
		goto eE
	}
	jt = -1
eF:
	bM = jt
eG:
	ju = 1
	if en&ju != 0 {
		ep = ju
		goto ax
	}
	jv = c + 180
	if base.B2i32(aw == jv)|base.B2i32(uint32(u-7) < 4294967290) == 0 {
		goto eH
	}
	if u < 0 {
		goto ay
	}
az:
	if uint32(u) <= 5 {
		goto eI
	}
	if u == 6 {
		goto eJ
	}
	jy = 15
eK:
	ep = jy
ax:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ep
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 180
	if 0 < bM {
		goto eL
	}
	m.StepsLeft = b - 1
	ax = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto eM
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ob {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
aA:
	m.StepsLeft = b - 1
	Fn8933(m, j, ax, l0)
	a = m.M
	b = m.StepsLeft
	oc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = oc
y:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25837860
	od = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	if od&4 == 0 {
		goto z
	}
	oe = *(*int32)(unsafe.Add(a, uint32(c)+328))
	jJ = oe - 4
	of = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = of - 1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jK
	if jK != 0 {
		goto z
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)+328))
	jL = og - 4
	if jL == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, jL)
	a = m.M
	b = m.StepsLeft
z:
	if 0 < bO {
		goto A
	}
	jM = el + 4
	if jM != 96 {
		el = jM
		goto et
	}
	bP = j
eN:
	oj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[182])) = bP
	jN = 0
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	if k != 0 {
		goto eO
	}
	jO = 1
eP:
	if jO == 0 {
		goto eq
	}
	if k == 0 {
		eC = l0
		eD = c
		bQ = bP
		goto au
	}
	ok = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn8838(m, ok)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ay == 0 {
		goto aB
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if ol == 0 {
		goto aC
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if jP == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
aC:
	if ay == 25542640 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
aB:
	eu = *(*int32)(unsafe.Add(a, uint32(k)+264))
	if eu == 0 {
		goto aD
	}
	ev = eu - 4
	jQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if jQ != 0 {
		goto eQ
	}
eR:
	if ev == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
aD:
	jT = *(*int32)(unsafe.Add(a, uint32(k)+276))
	if jT != 25542640 {
		goto eS
	}
eT:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+280))
	if ey == 0 {
		goto aE
	}
	ez = ey - 4
	jU = *(*int32)(unsafe.Add(a, uint32(ez)))
	if jU != 0 {
		goto eU
	}
eV:
	if ez == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
aE:
	jX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if jX != 25542640 {
		goto eW
	}
eX:
	om = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn8591(m, om)
	a = m.M
	b = m.StepsLeft
	on = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn8591(m, on)
	a = m.M
	b = m.StepsLeft
	if k == 25542640 {
		j1 = l0
		j2 = c
		goto av
	}
	jY = l0
	jZ = k
	j0 = c
	goto aw
be:
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = m6
	oC = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = oC
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = -1
	iD = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = iD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = iD
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = m8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = nd
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	e = d + 16
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bk == N {
		goto B
	}
	bl = bk + 1
	dZ = 42
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= d0 {
		goto eY
	}
	if 16 <= uint32(bm) {
		goto eZ
	}
	iH = bm
	iI = bl
e0:
	m.StepsLeft = b - 1
	nh = Fn8530(m, e, iI, iH, dZ)
	a = m.M
	b = m.StepsLeft
B:
	ni = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_s(ni-nj) | base.I64_extend_i32_u(nk+2)<<59
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp == 0 {
		goto C
	}
	bq = bp + 1
	d2 = 42
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= d3 {
		goto e1
	}
	if 16 <= uint32(br) {
		goto e2
	}
	iM = br
	iN = bq
e3:
	m.StepsLeft = b - 1
	no = Fn8530(m, e, iN, iM, d2)
	a = m.M
	b = m.StepsLeft
C:
	np = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_s(np-nq) | base.I64_extend_i32_u(nr+2)<<59
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu == 0 {
		goto D
	}
	bv = bu + 1
	d5 = 42
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= d6 {
		goto e4
	}
	if 16 <= uint32(bw) {
		goto e5
	}
	iR = bw
	iS = bv
e6:
	m.StepsLeft = b - 1
	nv = Fn8530(m, e, iS, iR, d5)
	a = m.M
	b = m.StepsLeft
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bA = int32(uint32(bz) >> 1)
	if uint32(bz) <= 161 {
		ar = bA - 16
		goto r
	}
	if uint32(bz) <= 215 {
		goto e7
	}
	if uint32(bz) <= 251 {
		goto e8
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bA == 126 {
		ar = iT | (iU<<8 | iV<<16)
		goto r
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	ar = nz | (iU<<16 | iV<<24 | iT<<8)
r:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = -1
	nA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = nA
	d8 = d + 56
	bB = 97
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC == 0 {
		goto fa
	}
	bD = bC + 1
	d9 = int32(uint32(bB)>>23)&256 + bB
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= ea {
		goto fb
	}
	if 16 <= uint32(bE) {
		goto fc
	}
	i2 = bE
	i3 = bD
fd:
	m.StepsLeft = b - 1
	nC = Fn8530(m, e, i3, i2, d9)
	a = m.M
	b = m.StepsLeft
	bH = nC
E:
	if bH == 1 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = -1
	nG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = nG
	i6 = bB + 1
	if i6 != 123 {
		d8 = d8 + 8
		bB = i6
		goto e9
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = d
	nH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nH <= 0 {
		goto U
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = i7
	nI = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn8838(m, nI)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av == i7 {
		goto aF
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if nJ == 0 {
		goto aG
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if i8 == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, i8)
	a = m.M
	b = m.StepsLeft
aG:
	if av == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
aF:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if ed == 0 {
		goto aH
	}
	ee = ed - 4
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if i9 != 0 {
		goto fg
	}
fh:
	if ee == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
aH:
	jc = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if jc != 25542640 {
		goto fi
	}
fj:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if eh == 0 {
		goto aI
	}
	ei = eh - 4
	jd = *(*int32)(unsafe.Add(a, uint32(ei)))
	if jd != 0 {
		goto fk
	}
fl:
	if ei == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
aI:
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if jg != 25542640 {
		goto fm
	}
fn:
	nK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn8591(m, nK)
	a = m.M
	b = m.StepsLeft
	nL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn8591(m, nL)
	a = m.M
	b = m.StepsLeft
	jY = l0
	jZ = d
	j0 = c
	goto aw
aJ:
	goto B
f:
	goto B
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto f
eY:
	if bm != dZ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d0 - 1
	if d0 != 0 {
		goto f
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32(ne) < 32 {
		goto f
	}
	goto aJ
eZ:
	al = bm
	bn = bk
	bo = bl
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al & 255
	if uint32(am) <= 31 {
		goto fp
	}
	if al&1 != 0 {
		goto F
	}
	if uint32(am) < 162 {
		U = bo
		goto G
	}
	if uint32(am) <= 215 {
		U = bn + 2
		goto G
	}
	if uint32(am) <= 251 {
		U = bn + 3
		goto G
	}
	iF = 1
	U = bo + int32(uint32(al)>>(uint(iF)%32))&iF + 3
G:
	iG = U + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 16 <= uint32(d1) {
		al = d1
		bn = U
		bo = iG
		goto fo
	}
	iH = d1
	iI = iG
	goto e0
fp:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dZ != nf {
		goto F
	}
	iE = bn + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al - 17
	if am != 16 {
		goto f
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if uint32(ng) < 32 {
		goto f
	}
	goto aJ
aK:
	goto C
g:
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto g
e1:
	if br != d2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d3 - 1
	if d3 != 0 {
		goto g
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if uint32(nl) < 32 {
		goto g
	}
	goto aK
e2:
	an = br
	bs = bp
	bt = bq
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = an & 255
	if uint32(ao) <= 31 {
		goto fr
	}
	if an&1 != 0 {
		goto H
	}
	if uint32(ao) < 162 {
		V = bt
		goto I
	}
	if uint32(ao) <= 215 {
		V = bs + 2
		goto I
	}
	if uint32(ao) <= 251 {
		V = bs + 3
		goto I
	}
	iK = 1
	V = bt + int32(uint32(an)>>(uint(iK)%32))&iK + 3
I:
	iL = V + 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 16 <= uint32(d4) {
		an = d4
		bs = V
		bt = iL
		goto fq
	}
	iM = d4
	iN = iL
	goto e3
fr:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if d2 != nm {
		goto H
	}
	iJ = bs + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an - 17
	if ao != 16 {
		goto g
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	if uint32(nn) < 32 {
		goto g
	}
	goto aK
aL:
	goto D
h:
	goto D
J:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto h
e4:
	if bw != d5 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d6 - 1
	if d6 != 0 {
		goto h
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if uint32(ns) < 32 {
		goto h
	}
	goto aL
e5:
	ap = bw
	bx = bu
	by = bv
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap & 255
	if uint32(aq) <= 31 {
		goto ft
	}
	if ap&1 != 0 {
		goto J
	}
	if uint32(aq) < 162 {
		W = by
		goto K
	}
	if uint32(aq) <= 215 {
		W = bx + 2
		goto K
	}
	if uint32(aq) <= 251 {
		W = bx + 3
		goto K
	}
	iP = 1
	W = by + int32(uint32(ap)>>(uint(iP)%32))&iP + 3
K:
	iQ = W + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 16 <= uint32(d7) {
		ap = d7
		bx = W
		by = iQ
		goto fs
	}
	iR = d7
	iS = iQ
	goto e6
ft:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if d5 != nt {
		goto J
	}
	iO = bx + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap - 17
	if aq != 16 {
		goto h
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	if uint32(nu) < 32 {
		goto h
	}
	goto aL
e7:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ar = nw | bA<<8 - 20736
	goto r
e8:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ar = nx | (bA<<16 | ny<<8) - 7077888
	goto r
fa:
	bH = 0
	goto E
aM:
	bH = i5&1 ^ 3
	goto E
i:
	bH = au
	goto E
L:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i4
	au = i4
	goto i
fb:
	if bE != d9 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ea - eb
	if ea != 0 {
		au = eb
		goto i
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if uint32(iW) < 32 {
		au = eb
		goto i
	}
	i5 = iW
	goto aM
fc:
	as = bE
	bF = bC
	bG = bD
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = as & 255
	if uint32(at) <= 31 {
		goto fv
	}
	if as&1 != 0 {
		goto L
	}
	if uint32(at) < 162 {
		X = bG
		goto M
	}
	if uint32(at) <= 215 {
		X = bF + 2
		goto M
	}
	if uint32(at) <= 251 {
		X = bF + 3
		goto M
	}
	i0 = 1
	X = bG + int32(uint32(as)>>(uint(i0)%32))&i0 + 3
M:
	i1 = X + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if 16 <= uint32(ec) {
		as = ec
		bF = X
		bG = i1
		goto fu
	}
	i2 = ec
	i3 = i1
	goto fd
fv:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if d9 != nB {
		goto L
	}
	iX = bF + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as - 17
	iY = 1
	if at != 16 {
		au = iY
		goto i
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	if uint32(iZ) < 32 {
		au = iY
		goto i
	}
	i5 = iZ
	goto aM
fe:
	nD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d8))) = base.I64_extend_i32_s(nD-nE) | base.I64_extend_i32_u(nF+2)<<59
	goto ff
fg:
	ef = i9 * 28
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef+(ed-16))))
	ja = 0
	if base.B2i32(eg == ja)|base.B2i32(eg == 25542640) == ja {
		goto fx
	}
fy:
	jb = ef - 28
	if jb != 0 {
		ef = jb
		goto fw
	}
	goto fh
fx:
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	goto fy
fi:
	m.StepsLeft = b - 1
	Fn1062(m, jc)
	a = m.M
	b = m.StepsLeft
	goto fj
fk:
	ej = jd * 28
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej+(eh-16))))
	je = 0
	if base.B2i32(ek == je)|base.B2i32(ek == 25542640) == je {
		goto fA
	}
fB:
	jf = ej - 28
	if jf != 0 {
		ej = jf
		goto fz
	}
	goto fl
fA:
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto fB
fm:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	goto fn
aN:
	bP = 0
	goto eN
er:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto aN
A:
	oh = *(*int32)(unsafe.Add(a, uint32(j)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+4))
	m.StepsLeft = b - 1
	m.T0[oi].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto aN
es:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto A
ev:
	nQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(nQ)
	*(*int64)(unsafe.Add(a, uint32(c)+324)) = 0
	goto q
ew:
	bK = c + 312
	*(*int32)(unsafe.Add(a, uint32(bK))) = 25837860
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+4)))
	if nS&4 == 0 {
		goto N
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	jm = nT - 4
	nU = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = nU - 1
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn
	if jn != 0 {
		goto N
	}
	nV = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	jo = nV - 4
	if jo == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, jo)
	a = m.M
	b = m.StepsLeft
N:
	goto A
ex:
	aw = jj
	goto ey
ez:
	u = nX
	goto eA
eB:
	bM = -1
	goto eG
eE:
	jt = (eo - aw) >> 1
	goto eF
eH:
	jw = u << 1
	if jw == 0 {
		goto az
	}
	base.MemoryCopy(m, jv, aw, jw)
	goto az
eI:
	jx = 0
	*(*uint16)(unsafe.Add(a, uint32(c+180+u<<1))) = uint16(jx)
	if jl == -124 {
		ep = jx
		goto ax
	}
	goto ay
eJ:
	jy = -124
	goto eK
eL:
	jz = bM + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+320))
	eq = int32(*(*int16)(unsafe.Add(a, uint32(c)+316)))
	if eq < 0 {
		goto fC
	}
	jA = eq >> 5
fD:
	if uint32(jz) < uint32(jA) {
		goto fE
	}
	jC = 65535
fF:
	jD = c + 180 + bM<<1
	jE = 0
	*(*uint16)(unsafe.Add(a, uint32(jD))) = uint16(jE)
	jF = jC & 65535
	er = jD - 2
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(uint32(jF) < uint32(n2))|base.B2i32(jE < jG) != 0 {
		bO = jG
		goto y
	}
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
s:
	m.StepsLeft = b - 1
	Fn8933(m, j, O, l0)
	a = m.M
	b = m.StepsLeft
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	jI = n8 + 1
	*(*uint16)(unsafe.Add(a, uint32(er))) = uint16(jI)
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(jF) < uint32(jI&65535) {
		bO = et
		goto y
	}
	if et <= 0 {
		goto fG
	}
	bO = et
	goto y
fC:
	jA = nZ
	goto fD
fE:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if eq&2 != 0 {
		goto fI
	}
	jB = n0
fJ:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(jz<<1+jB))))
	jC = n1
	goto fF
fI:
	jB = jj
	goto fJ
fH:
	n3 = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(n3)
	*(*int32)(unsafe.Add(a, uint32(O))) = 25837860
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+180)))
	if n4 == 0 {
		goto s
	}
	es = c + 182
	jH = 0
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = jH + 1
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if n5 != 0 {
		es = es + 2
		jH = bN
		goto fK
	}
	if bN == 0 {
		goto s
	}
	if !(bN < 0) {
		m.StepsLeft = b - 1
		n7 = Fn8749(m, O, c+180, 0, bN)
		a = m.M
		b = m.StepsLeft
		goto s
	}
	n6 = 1
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(n6)
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto s
eM:
	n9 = 2
	*(*uint16)(unsafe.Add(a, uint32(ax)+4)) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(ax))) = 25837860
	m.StepsLeft = b - 1
	oa = Fn8750(m, ax, c+312, 0)
	a = m.M
	b = m.StepsLeft
	goto aA
eO:
	jO = base.B2i32(bP == jN) | base.B2i32(jN < oj)
	goto eP
eQ:
	ew = jQ * 28
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew+(eu-16))))
	jR = 0
	if base.B2i32(ex == jR)|base.B2i32(ex == 25542640) == jR {
		goto fM
	}
fN:
	jS = ew - 28
	if jS != 0 {
		ew = jS
		goto fL
	}
	goto eR
fM:
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	goto fN
eS:
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto eT
eU:
	eA = jU * 28
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(eA+(ey-16))))
	jV = 0
	if base.B2i32(eB == jV)|base.B2i32(eB == 25542640) == jV {
		goto fP
	}
fQ:
	jW = eA - 28
	if jW != 0 {
		eA = jW
		goto fO
	}
	goto eV
fP:
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	goto fQ
eW:
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
	goto eX
aQ:
	bR = j3
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = or - 1
	j4 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if j4 != 0 {
		bR = j4
		goto fR
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	eJ = j8 * 28
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+(eH-16))))
	j9 = 0
	if base.B2i32(eK == j9)|base.B2i32(eK == 25542640) == j9 {
		goto fT
	}
fU:
	ka = eJ - 28
	if ka != 0 {
		eJ = ka
		goto fS
	}
	goto aX
fT:
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
	goto fU
aY:
	m.StepsLeft = b - 1
	Fn1062(m, kb)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	eN = kc * 28
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN+(eL-16))))
	kd = 0
	if base.B2i32(eO == kd)|base.B2i32(eO == 25542640) == kd {
		goto fW
	}
fX:
	ke = eN - 28
	if ke != 0 {
		eN = ke
		goto fV
	}
	goto a1
fW:
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
	goto fX
a2:
	kh = 0
	ki = kg
	eP = kh
	kj = kh
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(h)+88))
	eQ = *(*int32)(unsafe.Add(a, uint32(ox+eP)))
	if eQ != 0 {
		goto fZ
	}
	eR = ki
f0:
	kk = kj + 1
	if kk < eR {
		ki = eR
		eP = eP + 4
		kj = kk
		goto fY
	}
	goto a3
fZ:
	oy = *(*int32)(unsafe.Add(a, uint32(eQ)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	m.StepsLeft = b - 1
	m.T0[oz].(func(*base.Module, int32))(m, eQ)
	a = m.M
	b = m.StepsLeft
	oA = *(*int32)(unsafe.Add(a, uint32(h)+84))
	eR = oA
	goto f0
}
func Fn8949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dj, c, dk, dl, dm, dn, au, ac, u, av, j, ad, do, dp, dq, bC int32
	var bD, aw, ax, bE, dr, J, ay, bF, az, bG, ds, aA, bH, dt, v, bI int32
	var du, aB, aC, dv, K, aD, bJ, aE, bK, dw, dx, dy, dz, dA, bL, dB int32
	var f, dC, ae, bM, dD, aF, aG, dE, L, aH, bN, aI, bO, dF, bP, aJ int32
	var dG, aK, dH, dI, aL, dJ, aM, af, aN, k, dK, dL, dM, bQ, bR, aO int32
	var aP, bS, dN, N, aQ, bT, aR, bU, dO, dP, dQ, dR, dS, bV, bW, dT int32
	var aS, aT, bX, l, O, E, dU, P, aU, bY, aV, bZ, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, Q, aW, b0, aX, b1, d5, R, aY, b2, aZ int32
	var b3, d6, S, a0, b4, a1, b5, d7, d8, b6, b7, b8, b9, a2, d9, ca int32
	var ag, ah, e, cb, ea, q, eb, a3, cc, cd, ce, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, ai, eo, a4, cf, a5, a6, a7, aj, cg int32
	var a8, a9, ch, F, ep, ci, T, ba, eq, er, cj, g, bb, w, es, et int32
	var ck, bc, n, U, G, eu, V, bd, cl, be, cm, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, W, bf, cn, bg, co, eF, eG, eH, bh, x, bi int32
	var o, X, H, eI, Y, bj, cp, bk, cq, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, Z, bl, cr, bm, cs, eT, eU, ct, cu, bn, bo, d, cv int32
	var eV, r, eW, bp, cw, cx, cy, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, cz, A, e9, s, fa, bq, cA, cB, cC, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, B, cD, y, cE, fn, t, fo, br int32
	var cF, cG, cH, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, C int32
	var fB, h, cI, cJ, cK, fC, fD, p, fE, cL, fF, fG, fH, fI, cM, fJ int32
	var fK, cN, fL, fM, fN, fO, cO, ak, cP, I, fP, i, fQ, fR, cQ, cR int32
	var bs, fS, fT, fU, fV, fW, al, fX, cS, fY, cT, bt, fZ, z, D, f0 int32
	var f1, cU, am, f2, cV, bu, cW, an, cX, cY, f3, f4, cZ, ao, f5, c0 int32
	var bv, c1, ap, c2, c3, f6, f7, f8, c4, c5, aq, f9, c6, bw, c7, ar int32
	var c8, c9, ga, gb, da, as, gc, db, bx, dc, at, dd, de, gd, ge, gf int32
	var aa, by, df, bz, dg, gg, ab, bA, dh, bB, di int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy int64
	_, _, _, _, _, _, _, _ = dy, dQ, ej, en, ep, eq, e4, e8
	dj = m.G0
	c = dj - 304
	m.G0 = c
	dk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dk {
		goto i
	}
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(dl)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 371085174374400000
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	dn = dm&32775 | 2952
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(dn)
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = au
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 25543456
	ac = l1 + 4
	m.StepsLeft = b - 1
	Fn8478(m, c+268, ac)
	a = m.M
	b = m.StepsLeft
	u = c + 264
	av = m.G0
	j = av + -64
	m.G0 = j
	ad = c + 300
	do = *(*int32)(unsafe.Add(a, uint32(ad)))
	if au < do {
		goto k
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch dp {
	case 0:
		aw = 8637602
		goto q
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = c + 304
	m.StepsLeft = b
	return
k:
	m.G0 = j - -64
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 25543456
	f = c + 228
	dC = m.G0
	ae = dC - 32
	m.G0 = ae
	bM = *(*int32)(unsafe.Add(a, _consts[186]))
	if bM == 0 {
		goto ah
	}
	aF = bM
ai:
	if f == aF {
		goto aj
	}
	aG = c + 232
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dE != 2 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if L == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bN = 0
	if base.B2i32(aH == bN)|base.B2i32(aH == 25542640) == bN {
		goto ak
	}
al:
	aI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bO = 0
	if base.B2i32(aI == bO)|base.B2i32(aI == 25542640) == bO {
		goto am
	}
an:
	if L == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
r:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(dF)
	m.StepsLeft = b - 1
	Fn8478(m, aG, aF+4)
	a = m.M
	b = m.StepsLeft
aj:
	m.G0 = ae + 32
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bP {
	case 0:
		aJ = 8637602
		goto s
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
l:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(j))) = av + -55
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = j
	m.StepsLeft = b - 1
	Fn8517(m, aw, av+-8, ad)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ax < bE {
		goto aq
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = 0
	dt = m.G0
	v = dt - 32
	m.G0 = v
	if aA == bH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aA
	m.StepsLeft = b - 1
	dx = Fn1018(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dx
	gh = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gh
	m.StepsLeft = b - 1
	dy = Fn8479(m, u, v+8, bH)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = v + 32
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dz != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
t:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if dA == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if bL == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto k
af:
	aw = c + 283
	goto q
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if bC != 0 {
		goto as
	}
	bD = 8637602
at:
	aw = bD
	goto q
as:
	bD = bC
	goto at
aq:
	if bE != 7 {
		goto t
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dr != 2 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if J == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bF = 0
	if base.B2i32(ay == bF)|base.B2i32(ay == 25542640) == bF {
		goto au
	}
av:
	az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bG = 0
	if base.B2i32(az == bG)|base.B2i32(az == 25542640) == bG {
		goto aw
	}
ax:
	if J == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
u:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(ds)
	goto t
au:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto ax
ar:
	bI = *(*int32)(unsafe.Add(a, _consts[186]))
	if bI == 0 {
		goto ay
	}
	aB = bI
az:
	if u == aB {
		goto S
	}
	aC = c + 268
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dv != 2 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if K == 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = 0
	if base.B2i32(aD == bJ)|base.B2i32(aD == 25542640) == bJ {
		goto aA
	}
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = 0
	if base.B2i32(aE == bK)|base.B2i32(aE == 25542640) == bK {
		goto aC
	}
aD:
	if K == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
v:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(dw)
	m.StepsLeft = b - 1
	Fn8478(m, aC, aB+4)
	a = m.M
	b = m.StepsLeft
	goto S
ay:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 0
	m.StepsLeft = b - 1
	du = Fn8475(m, v+28)
	a = m.M
	b = m.StepsLeft
	aB = du
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aD
ah:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 0
	m.StepsLeft = b - 1
	dD = Fn8475(m, ae+28)
	a = m.M
	b = m.StepsLeft
	aF = dD
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto an
m:
	if g == 0 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c5 != 0 {
		goto aE
	}
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c7 = 0
	if base.B2i32(bw == c7)|base.B2i32(bw == 25542640) == c7 {
		goto aG
	}
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c8 = 0
	if base.B2i32(ar == 25542640)|base.B2i32(ar == c8)|base.B2i32(ar == g+20) == c8 {
		goto aI
	}
aJ:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = c9
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c9
	ga = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(ga != 19700503) != 0 {
		goto w
	}
	gb = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if gb != 19641227 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
w:
	if e == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if da != 0 {
		goto aK
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dc = 0
	if base.B2i32(bx == dc)|base.B2i32(bx == 25542640) == dc {
		goto aM
	}
aN:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dd = 0
	if base.B2i32(at == 25542640)|base.B2i32(at == dd)|base.B2i32(at == e+20) == dd {
		goto aO
	}
aP:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = de
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = de
	gd = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(gd != 19700503) != 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ge != 19641227 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	if gf != 2 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aa == 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	df = 0
	if base.B2i32(by == df)|base.B2i32(by == 25542640) == df {
		goto aQ
	}
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dg = 0
	if base.B2i32(bz == dg)|base.B2i32(bz == 25542640) == dg {
		goto aS
	}
aT:
	if aa == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 25543456
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+268)))
	if gg != 2 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if ab == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dh = 0
	if base.B2i32(bA == dh)|base.B2i32(bA == 25542640) == dh {
		goto aU
	}
aV:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	di = 0
	if base.B2i32(bB == di)|base.B2i32(bB == 25542640) == di {
		goto aW
	}
aX:
	if ab == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto i
aY:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	goto m
z:
	m.StepsLeft = b - 1
	Fn8518(m, c+172, bn, 1, l3)
	a = m.M
	b = m.StepsLeft
	bo = 0
	m.StepsLeft = b - 1
	d = Fn8848(m, bo, bo, 8536756, 2, l3)
	a = m.M
	b = m.StepsLeft
	cv = 8536789
	eV = m.G0
	r = eV - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cv
	if l3 == bo {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eW {
		goto b
	}
	if d == 0 {
		goto aZ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(bp&-268435456 != 536870912)&base.B2i32(bp&-536870912 != 1073741824) == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
b:
	m.G0 = r + 16
	cz = *(*int32)(unsafe.Add(a, uint32(c)+172))
	A = 0
	e9 = m.G0
	s = e9 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cz
	if l3 == A {
		B = A
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fa {
		B = A
		goto c
	}
	if d == 0 {
		goto a1
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(bq&-268435456 != 536870912)&base.B2i32(bq&-536870912 != 1073741824) == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	B = A
c:
	m.G0 = s + 16
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(d == 0)|base.B2i32(cD != 2) != 0 {
		goto a3
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	cE = 8578618
	fn = m.G0
	t = fn - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cE
	if l3 == y {
		C = y
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fo {
		C = y
		goto d
	}
	if d == 0 {
		goto a4
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(br&-268435456 != 536870912)&base.B2i32(br&-536870912 != 1073741824) == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	C = y
d:
	m.G0 = t + 16
	fB = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = C
	cI = fB
a6:
	if 0 < cI {
		goto a7
	}
	if h == 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if cJ&-268435456 != -536870912 {
		goto a
	}
	cK = cJ & 268435455
	if cK != 0 {
		goto a8
	}
	p = 25856200
a9:
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	if fE != 6 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 6 < uint32(cL-1) {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 6 < uint32(fF-1) {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 6 < uint32(fG-1) {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if 6 < uint32(fH-1) {
		goto a
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	cM = fI&-121 | cL<<3
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(cM)
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(fJ)
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(p)+12)))
	cN = fK<<7&1920 | cM&-1985
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(cN)
	fL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fL
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	fN = fM<<11&30720 | cN&34751
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fO
ba:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cO
	ak = 157
	base.MemoryFill(m, c, cO, ak)
	cP = 8402388
	I = c + 168
	fP = m.G0
	i = fP - 48
	m.G0 = i
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch fQ {
	case 0:
		bs = 8637602
		goto A
	case 1:
		goto bb
	case 2:
		goto bc
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bn = l1 + 19
	goto z
s:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dG != 0 {
		goto be
	}
bf:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+4, ac)
	a = m.M
	b = m.StepsLeft
	af = c + 300
	aN = m.G0
	k = aN + -64
	m.G0 = k
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	if aM < dK {
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch dL {
	case 0:
		aO = 8637602
		goto B
	case 1:
		goto bg
	case 2:
		goto bh
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aJ = l1 + 14
	goto s
ap:
	aJ = l1 + 23
	goto s
e:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	switch d8 {
	case 0:
		ag = 8637602
		goto o
	case 1:
		goto bi
	case 2:
		goto bj
	default:
		goto l
	}
T:
	if l1 == f {
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	if d6 != 2 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if S == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b4 = 0
	if base.B2i32(a0 == b4)|base.B2i32(a0 == 25542640) == b4 {
		goto bk
	}
bl:
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b5 = 0
	if base.B2i32(a1 == b5)|base.B2i32(a1 == 25542640) == b5 {
		goto bm
	}
bn:
	if S == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
C:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(d7)
	m.StepsLeft = b - 1
	Fn8478(m, c+232, ac)
	a = m.M
	b = m.StepsLeft
	goto e
be:
	switch bP - 1 {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
		aK = 8637602
	}
U:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dH == 0 {
		goto T
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+268)))
	switch dI {
	case 0:
		aL = 8637602
		goto D
	case 1:
		goto bq
	case 2:
		goto br
	default:
		goto l
	}
bp:
	aK = l1 + 17
	goto U
bo:
	aK = l1 + 9
	goto U
D:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dJ != 0 {
		goto T
	}
	goto bf
bq:
	aL = c + 273
	goto D
br:
	aL = c + 281
	goto D
bs:
	bW = 8637602
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch dT {
	case 0:
		aS = bW
		aT = bW
		goto E
	case 1:
		goto bt
	case 2:
		goto bu
	default:
		goto l
	}
n:
	m.G0 = k - -64
	goto bs
B:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + -55
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = k
	m.StepsLeft = b - 1
	Fn8515(m, aO, aN+-8, af)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if aP < bS {
		goto bv
	}
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	dQ = Fn8480(m, c, dP, 0)
	a = m.M
	b = m.StepsLeft
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dR != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
F:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if dS == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if bV == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto n
bg:
	aO = c + 19
	goto B
bh:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if bQ != 0 {
		goto bw
	}
	bR = 8637602
bx:
	aO = bR
	goto B
bw:
	bR = bQ
	goto bx
bv:
	if bS != 7 {
		goto F
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dN != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if N == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bT = 0
	if base.B2i32(aQ == bT)|base.B2i32(aQ == 25542640) == bT {
		goto by
	}
bz:
	aR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = 0
	if base.B2i32(aR == bU)|base.B2i32(aR == 25542640) == bU {
		goto bA
	}
bB:
	if N == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
G:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dO)
	goto F
by:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto bB
E:
	bX = 0
	m.StepsLeft = b - 1
	l = Fn8485(m, c+172, aS, aT, bX, bX)
	a = m.M
	b = m.StepsLeft
	if f == l {
		goto H
	}
	O = l + 4
	E = c + 232
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dU != 2 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if P == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bY = 0
	if base.B2i32(aU == bY)|base.B2i32(aU == 25542640) == bY {
		goto bC
	}
bD:
	aV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bZ = 0
	if base.B2i32(aV == bZ)|base.B2i32(aV == 25542640) == bZ {
		goto bE
	}
bF:
	if P == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
I:
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch dW {
	case 0:
		goto H
	case 1:
		goto bG
	case 2:
		goto bH
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	aS = c + 5
	aT = c + 23
	goto E
bt:
	aS = c + 5
	aT = c + 14
	goto E
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25543456
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if d4 != 2 {
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if Q == 0 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	b0 = 0
	if base.B2i32(aW == b0)|base.B2i32(aW == 25542640) == b0 {
		goto bI
	}
bJ:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b1 = 0
	if base.B2i32(aX == b1)|base.B2i32(aX == 25542640) == b1 {
		goto bK
	}
bL:
	if Q == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25543456
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if d5 != 2 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b2 = 0
	if base.B2i32(aY == b2)|base.B2i32(aY == 25542640) == b2 {
		goto bM
	}
bN:
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b3 = 0
	if base.B2i32(aZ == b3)|base.B2i32(aZ == 25542640) == b3 {
		goto bO
	}
bP:
	if R == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto e
H:
	goto V
bC:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	gj = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(E))) = gm
	goto H
bH:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dX
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+13))
	*(*int32)(unsafe.Add(a, uint32(f)+13)) = d0
	gi = *(*int64)(unsafe.Add(a, uint32(l)+5))
	*(*int64)(unsafe.Add(a, uint32(f)+5)) = gi
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+17))
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = d1
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+23))
	*(*int32)(unsafe.Add(a, uint32(f)+23)) = d3
	goto V
bI:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto bP
bk:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	goto bn
o:
	ah = 0
	m.StepsLeft = b - 1
	e = Fn8848(m, ah, ah, ag, ah, l3)
	a = m.M
	b = m.StepsLeft
	cb = 25857811
	ea = m.G0
	q = ea - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cb
	if l3 == ah {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eb {
		goto f
	}
	if e == 0 {
		goto bQ
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(a3&-268435456 != 536870912)&base.B2i32(a3&-536870912 != 1073741824) == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
f:
	m.G0 = q + 16
	ai = 0
	if l2 == ai {
		T = ai
		goto p
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eo == 0 {
		T = ai
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if base.B2i32(a4 == 0)|base.B2i32(a4 != cf) != 0 {
		a8 = a4
		a9 = cf
		goto W
	}
	a5 = l2 + 1
	a6 = 25861437
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if aj == 0 {
		a8 = aj
		a9 = a7
		goto W
	}
	cg = 1
	if aj == a7 {
		a5 = a5 + cg
		a6 = a6 + cg
		goto bS
	}
	a8 = aj
	a9 = a7
W:
	if a8-a9 == 0 {
		T = ai
		goto p
	}
	ch = 0
	m.StepsLeft = b - 1
	F = Fn8850(m, e, l2, ch, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ep = Fn8850(m, F, 25860960, F, l3)
	a = m.M
	b = m.StepsLeft
	if F == ch {
		T = F
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ci != 2 {
		cj = ci
		g = F
		goto bT
	}
	T = F
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	m.StepsLeft = b - 1
	ba = Fn8850(m, e, 25861436, T, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eq = Fn8850(m, ba, 25860960, ba, l3)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(l3)))
	cj = er
	g = ba
bT:
	if 0 < cj {
		goto aY
	}
	bb = 0
	w = l0 + 160
	if g == bb {
		goto bU
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ck = et
bV:
	bc = 0
	m.StepsLeft = b - 1
	n = Fn8485(m, c, ck, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	if w == n {
		goto K
	}
	U = n + 4
	G = l0 + 164
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if eu != 2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if V == 0 {
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cl = 0
	if base.B2i32(bd == cl)|base.B2i32(bd == 25542640) == cl {
		goto bW
	}
bX:
	be = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cm = 0
	if base.B2i32(be == cm)|base.B2i32(be == 25542640) == cm {
		goto bY
	}
bZ:
	if V == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
L:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch ew {
	case 0:
		goto K
	case 1:
		goto b0
	case 2:
		goto b1
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ag = c + 247
	goto o
bj:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if b7 != 0 {
		ag = b7
		goto o
	}
	b8 = 8637602
	b9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b9 != 0 {
		goto b2
	}
	a2 = b8
b3:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if d9 == 64 {
		goto b4
	}
	ca = a2
b5:
	ag = ca
	goto o
b2:
	a2 = b9
	goto b3
b4:
	ca = b8
	goto b5
bQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
bR:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = q + 8
	m.StepsLeft = b - 1
	ce = Fn8891(m, cc+20, a3, q+4, cd)
	a = m.M
	b = m.StepsLeft
	if ce == -1 {
		goto b6
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)+8))
	el = *(*int32)(unsafe.Add(a, uint32(e+12)))
	em = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	en = Fn8846(m, cc, ce, ek, -1, el, em, 0, e, l3)
	a = m.M
	b = m.StepsLeft
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto f
b6:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if ec == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	ed = Fn8856(m, e, cd, q+12, l3)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ee {
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ei = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	ej = Fn8846(m, ed, ef, eg, -1, eh, ei, 0, e, l3)
	a = m.M
	b = m.StepsLeft
	goto f
bU:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ck = 0
	goto bV
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25543456
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if eE != 2 {
		goto M
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if W == 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cn = 0
	if base.B2i32(bf == cn)|base.B2i32(bf == 25542640) == cn {
		goto b7
	}
b8:
	bg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	co = 0
	if base.B2i32(bg == co)|base.B2i32(bg == 25542640) == co {
		goto b9
	}
ca:
	if W == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
M:
	eF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eF {
		bh = bb
		goto Z
	}
	if g == 0 {
		goto cb
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bh = eH
Z:
	x = l0 + 196
	bi = 0
	m.StepsLeft = b - 1
	o = Fn8485(m, c, bh, bi, bi, bi)
	a = m.M
	b = m.StepsLeft
	if x == o {
		goto N
	}
	X = o + 4
	H = l0 + 200
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if eI != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if Y == 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cp = 0
	if base.B2i32(bj == cp)|base.B2i32(bj == 25542640) == cp {
		goto cc
	}
cd:
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cq = 0
	if base.B2i32(bk == cq)|base.B2i32(bk == 25542640) == cq {
		goto ce
	}
cf:
	if Y == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
O:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch eK {
	case 0:
		goto N
	case 1:
		goto cg
	case 2:
		goto ch
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto Y
bW:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	gp = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(G))) = gs
	goto K
b1:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ey = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ex
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(n)+13))
	*(*int32)(unsafe.Add(a, uint32(w)+13)) = eA
	gn = *(*int64)(unsafe.Add(a, uint32(n)+5))
	*(*int64)(unsafe.Add(a, uint32(w)+5)) = gn
	eB = *(*int32)(unsafe.Add(a, uint32(n)+17))
	*(*int32)(unsafe.Add(a, uint32(w)+17)) = eB
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+21)))
	*(*uint16)(unsafe.Add(a, uint32(w)+21)) = uint16(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(n)+23))
	*(*int32)(unsafe.Add(a, uint32(w)+23)) = eD
	goto Y
b7:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	bh = bb
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = 25543456
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if eS != 2 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if Z == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cr = 0
	if base.B2i32(bl == cr)|base.B2i32(bl == 25542640) == cr {
		goto ci
	}
cj:
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cs = 0
	if base.B2i32(bm == cs)|base.B2i32(bm == 25542640) == cs {
		goto ck
	}
cl:
	if Z == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
P:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch eT {
	case 0:
		bn = 8637602
		goto z
	case 1:
		goto bd
	case 2:
		goto cm
	default:
		goto l
	}
N:
	goto aa
cc:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	gu = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(H))) = gx
	goto N
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(o)+28))
	eM = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = eL
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(o)+13))
	*(*int32)(unsafe.Add(a, uint32(x)+13)) = eO
	gt = *(*int64)(unsafe.Add(a, uint32(o)+5))
	*(*int64)(unsafe.Add(a, uint32(x)+5)) = gt
	eP = *(*int32)(unsafe.Add(a, uint32(o)+17))
	*(*int32)(unsafe.Add(a, uint32(x)+17)) = eP
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+21)))
	*(*uint16)(unsafe.Add(a, uint32(x)+21)) = uint16(eQ)
	eR = *(*int32)(unsafe.Add(a, uint32(o)+23))
	*(*int32)(unsafe.Add(a, uint32(x)+23)) = eR
	goto aa
ci:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto cl
cm:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if ct != 0 {
		goto cn
	}
	cu = 8637602
co:
	bn = cu
	goto z
cn:
	cu = ct
	goto co
aZ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
a0:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = r + 8
	m.StepsLeft = b - 1
	cy = Fn8891(m, cw+20, bp, r+4, cx)
	a = m.M
	b = m.StepsLeft
	if cy == -1 {
		goto cp
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	e8 = Fn8846(m, cw, cy, e5, -1, e6, e7, 0, d, l3)
	a = m.M
	b = m.StepsLeft
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cv
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eX == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	eY = Fn8856(m, d, cx, r+12, l3)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eZ {
		goto ab
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	e4 = Fn8846(m, eY, e0, e1, -1, e2, e3, 0, d, l3)
	a = m.M
	b = m.StepsLeft
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	B = A
	goto c
a2:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = s + 8
	m.StepsLeft = b - 1
	cC = Fn8891(m, cA+20, bq, s+4, cB)
	a = m.M
	b = m.StepsLeft
	if cC == -1 {
		goto cq
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fm = Fn8846(m, cA, cC, fj, -1, fk, fl, 0, A, l3)
	a = m.M
	b = m.StepsLeft
	B = fm
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	B = A
	goto c
cq:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cz
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if fb == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	fc = Fn8856(m, d, cB, s+12, l3)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fd {
		goto ac
	}
	fe = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fi = Fn8846(m, fc, fe, ff, -1, fg, fh, 0, A, l3)
	a = m.M
	b = m.StepsLeft
	B = fi
	goto c
g:
	if h == 0 {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cU != 0 {
		goto cr
	}
cs:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cW = 0
	if base.B2i32(bu == cW)|base.B2i32(bu == 25542640) == cW {
		goto ct
	}
cu:
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cX = 0
	if base.B2i32(an == 25542640)|base.B2i32(an == cX)|base.B2i32(an == h+20) == cX {
		goto cv
	}
cw:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = cY
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cY
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(f3 != 19700503) != 0 {
		goto Q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if f4 != 19641227 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
Q:
	if d == 0 {
		goto R
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cZ != 0 {
		goto cx
	}
cy:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = 0
	if base.B2i32(bv == c1)|base.B2i32(bv == 25542640) == c1 {
		goto cz
	}
cA:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = 0
	if base.B2i32(ap == 25542640)|base.B2i32(ap == c2)|base.B2i32(ap == d+20) == c2 {
		goto cB
	}
cC:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = c3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c3
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(f6 != 19700503) != 0 {
		goto R
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if f7 != 19641227 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
R:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+180)))
	if f8 == 0 {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if c4 == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto m
a3:
	h = B
	cI = cD
	goto a6
a4:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	C = y
	goto d
a5:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = t + 8
	m.StepsLeft = b - 1
	cH = Fn8891(m, cF+20, br, t+4, cG)
	a = m.M
	b = m.StepsLeft
	if cH == -1 {
		goto cD
	}
	fx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fA = Fn8846(m, cF, cH, fx, -1, fy, fz, 0, y, l3)
	a = m.M
	b = m.StepsLeft
	C = fA
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	C = y
	goto d
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cE
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if fp == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	fq = Fn8856(m, d, cG, t+12, l3)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fr {
		goto ad
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fw = Fn8846(m, fq, fs, ft, -1, fu, fv, 0, y, l3)
	a = m.M
	b = m.StepsLeft
	C = fw
	goto d
a7:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto ba
a8:
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+24))
	p = fD + cK<<2
	goto a9
cE:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if 0 < fZ {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z <= 7237484 {
		goto cF
	}
	if z <= 7627122 {
		goto cG
	}
	if z == 7627123 {
		goto cH
	}
	if z != 7694452 {
		goto g
	}
	D = 40
h:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	f1 = D | f0&65415
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(f1)
	goto g
A:
	fS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 < fS {
		goto j
	}
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if fT != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
j:
	m.G0 = i + 48
	goto cE
bb:
	bs = l1 + 19
	goto A
bc:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	if cQ != 0 {
		goto cJ
	}
	cR = 8637602
cK:
	bs = cR
	goto A
cJ:
	cR = cQ
	goto cK
cI:
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25543348
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cP
	m.StepsLeft = b - 1
	fV = Fn1018(m, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = fV
	gy = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gy
	m.StepsLeft = b - 1
	Fn8629(m, bs, i+8, i+16, I)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 < fW {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if fX != 0 {
		bt = 15
		goto ae
	}
	if al < 0 {
		goto j
	}
	if al < ak {
		goto cL
	}
	if al == ak {
		goto cM
	}
	cT = 15
cN:
	bt = cT
ae:
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	goto j
cL:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(al+c))) = uint8(cS)
	fY = *(*int32)(unsafe.Add(a, uint32(I)))
	if fY == -124 {
		bt = cS
		goto ae
	}
	goto j
cM:
	cT = -124
	goto cN
cH:
	D = 56
	goto h
cO:
	D = 32
	goto h
cP:
	D = 24
	goto h
cF:
	if z == 6579575 {
		goto cO
	}
	if z == 6649204 {
		goto cP
	}
	if z != 6910566 {
		goto g
	}
	D = 48
	goto h
cQ:
	D = 16
	goto h
cG:
	if z == 7237485 {
		goto cQ
	}
	if z == 7239027 {
		D = 8
		goto h
	}
	goto g
cr:
	am = cU
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(am)+64))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = f2 - 1
	cV = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if cV != 0 {
		am = cV
		goto cR
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto cw
cx:
	ao = cZ
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = f5 - 1
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if c0 != 0 {
		ao = c0
		goto cS
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto cC
aE:
	aq = c5
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = f9 - 1
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if c6 != 0 {
		aq = c6
		goto cT
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	as = da
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(as)+64))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = gc - 1
	db = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if db != 0 {
		as = db
		goto cU
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto aX
}
func Fn11191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, fQ, aw, G, fR, b, cy, h, fS, fT, ax, fU, f, fV, ay, fW int32
	var cz, cA, cB, fX, fY, fZ, aO, f0, f1, f2, f3, f4, cC, az, cD, aP int32
	var f5, f6, f7, f8, aQ, aR, aA, ac, B, H, g, aS, aT, f9, ga, gb int32
	var cE, gc, gd, cF, cG, ge, gf, gg, cH, cI, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, cJ, gv, I, gw, aU, cK, gx, aV, gy int32
	var aW, cL, gz, aX, cM, gA, gB, gC, gD, ad, gE, gF, gG, gH, gI, gJ int32
	var gK, aY, gL, gM, cN, cO, gN, gO, gP, cP, cQ, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, cR, g3, J, g4, aZ, cS, g5, a0 int32
	var g6, a1, cT, g7, a2, cU, g8, g9, ha, hb, ae, hc, hd, he, hf, cV int32
	var hg, hh, hi, hj, cW, cX, hk, K, hl, a3, cY, hm, a4, hn, a5, cZ int32
	var ho, a6, c0, c1, hp, hq, a7, hr, hs, aB, ht, hu, hv, hw, hx, hy int32
	var hz, hA, c2, hB, v, hC, c3, hD, hE, aC, hF, c4, hG, hH, a8, hI int32
	var hJ, c5, hK, c6, c7, hL, hM, c8, hN, hO, hP, hQ, a9, hR, i, hS int32
	var hT, hU, c9, hV, L, hW, ba, da, hX, bb, hY, bc, db, hZ, bd, dc int32
	var be, h0, h1, h2, h3, af, h4, h5, h6, h7, h8, bf, h9, j, ia, ib int32
	var ic, dd, id, N, ie, bg, de, ig, bh, ih, bi, df, ii, bj, dg, bk int32
	var ij, ik, il, im, ag, in, io, ip, iq, ir, is, it, dh, di, bl, iu int32
	var k, iv, iw, ix, dj, iy, O, iz, bm, dk, iA, bn, iB, bo, dl, iC int32
	var bp, dm, bq, iD, iE, iF, iG, ah, iH, iI, iJ, iK, iL, br, iM, l int32
	var iN, iO, iP, dn, iQ, P, iR, bs, do, iS, bt, iT, bu, dp, iU, bv int32
	var dq, bw, iV, iW, iX, iY, ai, iZ, i0, i1, i2, i3, dr, i4, i5, bx int32
	var aj, i6, i7, by, i8, i9, ja, jb, bz, jc, jd, ds, dt, je, jf, jg int32
	var du, dv, dw, jh, ji, jj, jk, jl, dx, ak, jm, jn, bA, jo, jp, jq int32
	var jr, bB, js, jt, dy, dz, ju, jv, jw, dA, dB, dC, jx, jy, jz, jA int32
	var jB, jC, dD, jD, Q, jE, bC, dE, jF, bD, jG, bE, dF, jH, bF, dG int32
	var jI, jJ, jK, jL, al, jM, jN, jO, jP, dH, dI, dJ, jQ, C, jR, jS int32
	var jT, dK, jU, R, jV, bG, dL, jW, bH, jX, bI, dM, jY, bJ, dN, jZ int32
	var j0, j1, j2, am, j3, j4, j5, j6, bK, aD, dO, j7, j8, j9, bL, ka int32
	var dP, kb, dQ, dR, kc, kd, ke, dS, dT, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, dU, dV, ks, S, kt, bM, dW, ku, bN, kv int32
	var bO, dX, kw, bP, dY, dZ, kx, ky, bQ, kz, kA, aE, kB, kC, kD, kE int32
	var bR, bS, kF, kG, kH, kI, kJ, bT, kK, kL, kM, kN, d0, D, bU, kO int32
	var kP, kQ, d1, kR, kS, d2, d3, kT, kU, kV, d4, d5, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, bV, k6, n, k7, k8, k9, d6, la, T, lb int32
	var bW, d7, lc, bX, ld, bY, d8, le, bZ, d9, b0, lf, lg, lh, li, an int32
	var lj, lk, ll, lm, aF, ea, b1, eb, ec, ln, d, lo, ed, aG, lp, ee int32
	var lq, E, lr, ef, eg, ls, lt, lu, lv, aH, lw, lx, eh, U, ly, lz int32
	var ei, lA, lB, ej, lC, lD, y, ek, lE, el, lF, lG, lH, lI, lJ, lK int32
	var w, b2, lL, em, lM, en, eo, lN, lO, ep, eq, lP, lQ, F, x, lR int32
	var lS, lT, er, es, et, b3, lU, lV, lW, eu, ev, lX, lY, lZ, ew, l4 int32
	var l5, l6, l7, l8, l9, b4, ma, mb, mc, md, ex, p, ey, ez, b5, me int32
	var eA, mf, eB, mg, mh, eC, eD, mi, eE, eF, eG, eH, mj, eI, eJ, b6 int32
	var eK, mk, eL, ml, eM, mm, mn, mo, mp, mq, mr, ms, mt, ao, eN, eO int32
	var ap, aI, mu, b7, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, q, eP int32
	var V, eQ, mF, mG, eR, b8, b9, ca, eS, mH, mI, mJ, mK, mL, aq, eT int32
	var ar, aJ, mM, cb, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, r, eU int32
	var W, eV, mX, mY, eW, cc, cd, ce, eX, mZ, m0, m1, m2, m3, m4, as int32
	var eY, at, aK, m5, cf, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, s int32
	var eZ, X, e0, ng, nh, e1, cg, ch, ci, e2, ni, nj, nk, nl, nm, nn int32
	var e3, no, np, z, nq, u, nr, aL, Y, ns, nt, nu, e4, nv, nw, nx int32
	var e5, e6, e7, aM, ny, nz, nA, nB, au, nC, nD, nE, nF, cj, nG, o int32
	var nH, nI, nJ, e8, nK, Z, nL, ck, e9, nM, cl, nN, cm, fa, nO, cn int32
	var fb, co, nP, nQ, nR, nS, av, nT, nU, nV, nW, nX, t, nY, nZ int32
	var fc, n0, aa, fd, fe, n1, n2, n3, n4, n5, aN, n6, n7, n8, n9, oa int64
	var ob, oc, od, oe, ff, of, cp, fg, fh, fi, og, fj, oh, oi, cq, fk int64
	var fl, fm, oj, ok, cr, ol, om, ab, cs, ct, cu, on, fn, fo, fp, fq int64
	var fr, A, oo, op, fs, ft, fu, fv, fw, fx, fy, fz, fA, oq, or, fB int64
	var os, ot, ou, fC, fD, ov, fE, ow, fF, fG, ox, oy, fH, oz, fI, cv int64
	var oA, fJ, cw, oB, fK, fL, fM, fN, cx, oC, oD, oE, oF, oG, oH, oI int64
	var oJ, oK int64
	var fO, fP float64
	_ = nF
	e = 0
	fc = 0
	fQ = m.G0
	aw = 16
	G = fQ - aw
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l2 + aw
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(base.B2i32(n0 == -506806140923))
	fR = m.G0
	b = fR - 176
	m.G0 = b
	cy = 4
	h = G + cy
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + aw | cy
	aa = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25378160
	ax = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT
	fU = m.G0
	f = fU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	fV = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(fV)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fc
	m.StepsLeft = c - 1
	ay = Fn6851(m, l0, 25380976, 8637760, f+aw)
	a = m.M
	c = m.StepsLeft
	if ay == e {
		goto Z
	}
	cz = ay + 16
	*(*int64)(unsafe.Add(a, uint32(cz))) = -541165879296
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if cA&512 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fZ
	aP = cz
ac:
	f5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = base.I64_extend_i32_u(e|f5) | -541165879288
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = f7
	aR = f6
	aA = f8
J:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	if aA == 0 {
		t = e
		goto a
	}
	ac = b + 56
	B = b + 48
	H = b + 40
	g = b + 32
	aS = *(*int32)(unsafe.Add(a, uint32(fS-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	fd = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	aT = base.I32_wrap_i64(fd)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	fe = fd & 4294967295
	switch l3 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[148])))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+1780))
	aY = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fe | -498216206336
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gK
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gM
	cN = b + 116
	cO = b + 128
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cP = *(*int32)(unsafe.Add(a, uint32(gP)+20))
	if cP != 0 {
		goto af
	}
ag:
	m.StepsLeft = c - 1
	gQ = Fn6978(m, l0, H, cO, cN, B)
	a = m.M
	c = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if gQ == 0 {
		goto K
	}
ah:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if n4&-17179869184 != -532575944704 {
		goto z
	}
	cV = 0
	m.StepsLeft = c - 1
	hg = Fn5173(m, l0, H, cV)
	a = m.M
	c = m.StepsLeft
	if hg == cV {
		goto ai
	}
	aN = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 140
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -541165878616
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hx
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[148])))
	c2 = hA + 724
	hB = m.G0
	v = hB - 32
	m.G0 = v
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v + 8
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = hC
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hD = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(hE)+844))
	hF = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.StepsLeft = c - 1
	Fn6985(m, v+24, aC, l0, hF)
	a = m.M
	c = m.StepsLeft
	c4 = v + 16
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if hG != 0 {
		goto aj
	}
	c7 = 0
	m.StepsLeft = c - 1
	hL = Fn6640(m, l0, c3+72, c2, c4)
	a = m.M
	c = m.StepsLeft
	if hL == c7 {
		c8 = c7
		goto ak
	}
al:
	m.StepsLeft = c - 1
	hM = Fn5157(m, l0, c4, 25355312, b+120, ac, 0)
	a = m.M
	c = m.StepsLeft
	c8 = hM
ak:
	hN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	m.G0 = v + 32
	hP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	if c8 == 0 {
		goto am
	}
	m.StepsLeft = c - 1
	h8 = Fn1950(m, l0, g, ac, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	if h8 == 0 {
		goto an
	}
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	n9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(ir-16))) = n9 | -498216206336
	t = 1
a:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(nY))) = nZ
	m.G0 = b + 176
	m.G0 = G + 16
	m.StepsLeft = c
	return t
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	aQ = fW
	aR = l0 + 12
	aA = e
	goto J
A:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ay
	aO = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aO
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f0
	m.StepsLeft = c - 1
	f1 = Fn1962(m, l0, f+24)
	a = m.M
	c = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	cC = 0
	if f1 != 0 {
		goto ao
	}
	az = cC
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cD
	if az == 0 {
		aQ = cD
		aR = aO
		aA = cC
		goto J
	}
	aP = az + 16
	goto ac
aa:
	if cA&1024 == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+832)))
	if fX&1 != 0 {
		goto A
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+961)))
	if fY != 0 {
		goto A
	}
	goto ab
ao:
	az = f2
	goto ap
z:
	dr = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	oe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oe | -498216206336
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i4 == 0 {
		goto aq
	}
	jk = *(*int32)(unsafe.Add(a, uint32(h)))
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 140
	fj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jl
	oh = *(*int64)(unsafe.Add(a, uint32(jk)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oh
	ak = b + 120
	jm = *(*int32)(unsafe.Add(a, uint32(ak)))
	oi = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(jm-16))) = oi
	jn = *(*int32)(unsafe.Add(a, uint32(ak)))
	cq = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(jn-8))) = cq
	if cq&-4294967296 != -498216206336 {
		goto B
	}
	bA = base.I32_wrap_i64(cq)
	jo = *(*int32)(unsafe.Add(a, uint32(bA)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+6)))
	if jr&2 == 0 {
		goto B
	}
	fk = *(*int64)(unsafe.Add(a, uint32(B)))
	if fk&-4294967296 != -498216206336 {
		goto h
	}
	bB = base.I32_wrap_i64(fk)
	js = *(*int32)(unsafe.Add(a, uint32(bB)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	dy = *(*int32)(unsafe.Add(a, uint32(jt)))
	if base.B2i32(dy != 25515568)&base.B2i32(dy != 25515592) != 0 {
		goto h
	}
	fl = *(*int64)(unsafe.Add(a, uint32(bB+16)))
	if fl&96 != 0 {
		goto h
	}
	dz = base.I32_wrap_i64(fl)
	if dz&128|base.B2i32(dz&7 == 6) != 0 {
		goto h
	}
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(bB+32))))
	if fm == 0 {
		goto h
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fm))+8)))
	if ju&14 == 0 {
		goto B
	}
h:
	jv = *(*int32)(unsafe.Add(a, uint32(ak)))
	jw = *(*int32)(unsafe.Add(a, uint32(bA+56)))
	dA = *(*int32)(unsafe.Add(a, uint32(jw)+840))
	if dA != 0 {
		goto ar
	}
	dB = bA
as:
	*(*int64)(unsafe.Add(a, uint32(jv-8))) = base.I64_extend_i32_u(dB) | -498216206336
B:
	m.StepsLeft = c - 1
	dC = Fn5155(m, l0, ak, 0, dx)
	a = m.M
	c = m.StepsLeft
	if dC != 0 {
		goto at
	}
au:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz
	if dC != 0 {
		goto L
	}
av:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0 + 52
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if jC < 2 {
		al = e
		goto n
	}
	dD = b + 128
	m.StepsLeft = c - 1
	jD = Fn6741(m, l0, dD)
	a = m.M
	c = m.StepsLeft
	if jD == 0 {
		al = e
		goto n
	}
	Q = l0 + 1128
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Q == jE {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jF
	bD = l0 + 1104
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bD == jG {
		goto ay
	}
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Q == jH {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	jI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if jI != 0 {
		goto aC
	}
aD:
	m.StepsLeft = c - 1
	jK = Fn1948(m, l0, 8637760, dD, g, b+116, 1)
	a = m.M
	c = m.StepsLeft
	if jK == 0 {
		al = e
		goto n
	}
	jL = *(*int32)(unsafe.Add(a, uint32(h)))
	ok = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(jL-16))) = ok | -498216206336
	al = 1
n:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	t = al
	goto a
M:
	oa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if oa&-17179869184 != -532575944704 {
		goto z
	}
	is = *(*int32)(unsafe.Add(a, uint32(h)))
	it = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if it != 0 {
		goto aE
	}
	dh = 8637704
aF:
	m.StepsLeft = c - 1
	di = Fn6690(m, l0, dh, 1)
	a = m.M
	c = m.StepsLeft
	if di == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(di) | -498216206336
	m.StepsLeft = c - 1
	iL = Fn1951(m, l0, g, ac)
	a = m.M
	c = m.StepsLeft
	if iL == 0 {
		goto aH
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(h)))
	od = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(i3-16))) = od | -498216206336
	t = 1
	goto a
ad:
	n3 = *(*int64)(unsafe.Add(a, uint32(aS+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n3
	goto z
ae:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[148])))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+1584))
	cE = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fe | -498216206336
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gb
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gd
	cF = b + 116
	cG = b + 128
	ge = *(*int32)(unsafe.Add(a, uint32(aT)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cH = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	if cH != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = c - 1
	gh = Fn6978(m, l0, H, cG, cF, B)
	a = m.M
	c = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	if gh != 0 {
		goto M
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if gu < 2 {
		ad = e
		goto o
	}
	cJ = b + 128
	m.StepsLeft = c - 1
	gv = Fn6741(m, l0, cJ)
	a = m.M
	c = m.StepsLeft
	if gv == 0 {
		ad = e
		goto o
	}
	I = l0 + 1128
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if I == gw {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gx
	aV = l0 + 1104
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aV == gy {
		goto aN
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if I == gz {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if gA != 0 {
		goto aR
	}
aS:
	m.StepsLeft = c - 1
	gC = Fn1948(m, l0, 8637760, cJ, g, b+116, 1)
	a = m.M
	c = m.StepsLeft
	if gC == 0 {
		ad = e
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	n1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(gD-16))) = n1 | -498216206336
	ad = 1
o:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	t = ad
	goto a
aT:
	m.StepsLeft = c - 1
	gm = m.T0[cI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, H, cG, cF, B)
	a = m.M
	c = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	if gm != 0 {
		goto M
	}
	goto aK
aI:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	if cI != 0 {
		goto aT
	}
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aU + 3816
	cK = *(*int32)(unsafe.Add(a, uint32(aU)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cK
	*(*int32)(unsafe.Add(a, uint32(cK))) = I
	*(*int32)(unsafe.Add(a, uint32(aU)+3820)) = I
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aW + 3936
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cL
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+3940)) = aV
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aX + 3816
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cM
	*(*int32)(unsafe.Add(a, uint32(cM))) = I
	*(*int32)(unsafe.Add(a, uint32(aX)+3820)) = I
	goto aQ
aR:
	m.StepsLeft = c - 1
	gB = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if gB == 0 {
		ad = e
		goto o
	}
	goto aS
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if g2 < 2 {
		ae = e
		goto p
	}
	cR = b + 128
	m.StepsLeft = c - 1
	g3 = Fn6741(m, l0, cR)
	a = m.M
	c = m.StepsLeft
	if g3 == 0 {
		ae = e
		goto p
	}
	J = l0 + 1128
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if J == g4 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	a0 = l0 + 1104
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a0 == g6 {
		goto aW
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if J == g7 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if g8 != 0 {
		goto a0
	}
a1:
	m.StepsLeft = c - 1
	ha = Fn1948(m, l0, 8637760, cR, g, b+116, 1)
	a = m.M
	c = m.StepsLeft
	if ha == 0 {
		ae = e
		goto p
	}
	hb = *(*int32)(unsafe.Add(a, uint32(h)))
	n2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(hb-16))) = n2 | -498216206336
	ae = 1
p:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	he = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(he))) = hf
	t = ae
	goto a
a2:
	m.StepsLeft = c - 1
	gV = m.T0[cQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, H, cO, cN, B)
	a = m.M
	c = m.StepsLeft
	gW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	if gV != 0 {
		goto ah
	}
	goto K
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if cQ != 0 {
		goto a2
	}
	goto ag
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aZ + 3816
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cS
	*(*int32)(unsafe.Add(a, uint32(cS))) = J
	*(*int32)(unsafe.Add(a, uint32(aZ)+3820)) = J
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a1 + 3936
	cT = *(*int32)(unsafe.Add(a, uint32(a1)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cT
	*(*int32)(unsafe.Add(a, uint32(cT))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+3940)) = a0
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a2 + 3816
	cU = *(*int32)(unsafe.Add(a, uint32(a2)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cU
	*(*int32)(unsafe.Add(a, uint32(cU))) = J
	*(*int32)(unsafe.Add(a, uint32(a2)+3820)) = J
	goto aZ
a0:
	m.StepsLeft = c - 1
	g9 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if g9 == 0 {
		ae = e
		goto p
	}
	goto a1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hj < 2 {
		aB = e
		goto C
	}
	cW = b + 128
	cX = b + 116
	m.StepsLeft = c - 1
	hk = Fn6741(m, l0, cW)
	a = m.M
	c = m.StepsLeft
	if hk == 0 {
		goto a3
	}
	K = l0 + 1128
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if K == hl {
		goto a4
	}
a5:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(cX))) = hm
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a4 = l0 + 1104
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a4 == hn {
		goto a6
	}
a7:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if K == ho {
		goto a8
	}
a9:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = c1
	hp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if hp == c1 {
		goto ba
	}
	m.StepsLeft = c - 1
	hq = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	a7 = hq
N:
	if a7 == 0 {
		aB = e
		goto C
	}
	m.StepsLeft = c - 1
	hr = Fn1948(m, l0, 8637760, cW, g, cX, 1)
	a = m.M
	c = m.StepsLeft
	if hr == 0 {
		aB = e
		goto C
	}
	hs = *(*int32)(unsafe.Add(a, uint32(h)))
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(hs-16))) = n5 | -498216206336
	aB = 1
C:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	t = aB
	goto a
a3:
	a7 = 0
	goto N
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a3 + 3816
	cY = *(*int32)(unsafe.Add(a, uint32(a3)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cY
	*(*int32)(unsafe.Add(a, uint32(cY))) = K
	*(*int32)(unsafe.Add(a, uint32(a3)+3820)) = K
	goto a5
a6:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a5 + 3936
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+3940)) = a4
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a6 + 3816
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = c0
	*(*int32)(unsafe.Add(a, uint32(c0))) = K
	*(*int32)(unsafe.Add(a, uint32(a6)+3820)) = K
	goto a9
ba:
	a7 = 1
	goto N
aj:
	hH = *(*int32)(unsafe.Add(a, uint32(v)+24))
	a8 = int32(uint32(hH) >> 8)
	hI = *(*int32)(unsafe.Add(a, uint32(aC)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	c5 = int32(uint32(hJ)>>6) & 31
	if uint32(a8) < uint32(c5) {
		goto bb
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c6 = hK + (a8-c5)<<3
bc:
	n6 = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = n6
	goto al
bb:
	c6 = aC + a8<<3 + 16
	goto bc
am:
	a9 = 0
	hR = m.G0
	i = hR - 32
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0 + 52
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = hS
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a9
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hU < 2 {
		af = a9
		goto q
	}
	c9 = i + 24
	m.StepsLeft = c - 1
	hV = Fn6741(m, l0, c9)
	a = m.M
	c = m.StepsLeft
	if hV == 0 {
		af = a9
		goto q
	}
	L = l0 + 1128
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if L == hW {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hX
	bb = l0 + 1104
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bb == hY {
		goto bf
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if L == hZ {
		goto bh
	}
bi:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = be
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if h0 != 0 {
		goto bj
	}
bk:
	m.StepsLeft = c - 1
	h2 = Fn1948(m, l0, 8637760, c9, g, i+12, 1)
	a = m.M
	c = m.StepsLeft
	if h2 == 0 {
		af = be
		goto q
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h)))
	n7 = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h3-16))) = n7 | -498216206336
	af = 1
q:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	m.G0 = i + 32
	t = af
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ba + 3816
	da = *(*int32)(unsafe.Add(a, uint32(ba)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = da
	*(*int32)(unsafe.Add(a, uint32(da))) = L
	*(*int32)(unsafe.Add(a, uint32(ba)+3820)) = L
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bc + 3936
	db = *(*int32)(unsafe.Add(a, uint32(bc)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = db
	*(*int32)(unsafe.Add(a, uint32(db))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+3940)) = bb
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bd + 3816
	dc = *(*int32)(unsafe.Add(a, uint32(bd)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dc
	*(*int32)(unsafe.Add(a, uint32(dc))) = L
	*(*int32)(unsafe.Add(a, uint32(bd)+3820)) = L
	goto bi
bj:
	m.StepsLeft = c - 1
	h1 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if h1 == 0 {
		af = be
		goto q
	}
	goto bk
an:
	bf = 0
	h9 = m.G0
	j = h9 - 32
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l0 + 52
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ia
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bf
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ic < 2 {
		ag = bf
		goto r
	}
	dd = j + 24
	m.StepsLeft = c - 1
	id = Fn6741(m, l0, dd)
	a = m.M
	c = m.StepsLeft
	if id == 0 {
		ag = bf
		goto r
	}
	N = l0 + 1128
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if N == ie {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ig
	bh = l0 + 1104
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bh == ih {
		goto bn
	}
bo:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if N == ii {
		goto bp
	}
bq:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bk
	ij = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ij != 0 {
		goto br
	}
bs:
	m.StepsLeft = c - 1
	il = Fn1948(m, l0, 8637760, dd, g, j+12, 1)
	a = m.M
	c = m.StepsLeft
	if il == 0 {
		ag = bk
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	n8 = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(im-16))) = n8 | -498216206336
	ag = 1
r:
	in = *(*int32)(unsafe.Add(a, uint32(j)+4))
	io = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(j)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	m.G0 = j + 32
	t = ag
	goto a
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bg + 3816
	de = *(*int32)(unsafe.Add(a, uint32(bg)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = de
	*(*int32)(unsafe.Add(a, uint32(de))) = N
	*(*int32)(unsafe.Add(a, uint32(bg)+3820)) = N
	goto bm
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bi + 3936
	df = *(*int32)(unsafe.Add(a, uint32(bi)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = df
	*(*int32)(unsafe.Add(a, uint32(df))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+3940)) = bh
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bj + 3816
	dg = *(*int32)(unsafe.Add(a, uint32(bj)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dg
	*(*int32)(unsafe.Add(a, uint32(dg))) = N
	*(*int32)(unsafe.Add(a, uint32(bj)+3820)) = N
	goto bq
br:
	m.StepsLeft = c - 1
	ik = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if ik == 0 {
		ag = bk
		goto r
	}
	goto bs
aE:
	dh = is
	goto aF
aG:
	bl = 0
	iu = m.G0
	k = iu - 32
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l0 + 52
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = iv
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bl
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ix < 2 {
		ah = bl
		goto s
	}
	dj = k + 24
	m.StepsLeft = c - 1
	iy = Fn6741(m, l0, dj)
	a = m.M
	c = m.StepsLeft
	if iy == 0 {
		ah = bl
		goto s
	}
	O = l0 + 1128
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if O == iz {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = iA
	bn = l0 + 1104
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bn == iB {
		goto bv
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if O == iC {
		goto bx
	}
by:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bq
	iD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if iD != 0 {
		goto bz
	}
bA:
	m.StepsLeft = c - 1
	iF = Fn1948(m, l0, 8637760, dj, g, k+12, 1)
	a = m.M
	c = m.StepsLeft
	if iF == 0 {
		ah = bq
		goto s
	}
	iG = *(*int32)(unsafe.Add(a, uint32(h)))
	ob = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(iG-16))) = ob | -498216206336
	ah = 1
s:
	iH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	iK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	m.G0 = k + 32
	t = ah
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bm + 3816
	dk = *(*int32)(unsafe.Add(a, uint32(bm)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dk
	*(*int32)(unsafe.Add(a, uint32(dk))) = O
	*(*int32)(unsafe.Add(a, uint32(bm)+3820)) = O
	goto bu
bv:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bo + 3936
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dl
	*(*int32)(unsafe.Add(a, uint32(dl))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+3940)) = bn
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bp + 3816
	dm = *(*int32)(unsafe.Add(a, uint32(bp)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dm
	*(*int32)(unsafe.Add(a, uint32(dm))) = O
	*(*int32)(unsafe.Add(a, uint32(bp)+3820)) = O
	goto by
bz:
	m.StepsLeft = c - 1
	iE = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if iE == 0 {
		ah = bq
		goto s
	}
	goto bA
aH:
	br = 0
	iM = m.G0
	l = iM - 32
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0 + 52
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = iN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = br
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if iP < 2 {
		ai = br
		goto t
	}
	dn = l + 24
	m.StepsLeft = c - 1
	iQ = Fn6741(m, l0, dn)
	a = m.M
	c = m.StepsLeft
	if iQ == 0 {
		ai = br
		goto t
	}
	P = l0 + 1128
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if P == iR {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iS
	bt = l0 + 1104
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bt == iT {
		goto bD
	}
bE:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if P == iU {
		goto bF
	}
bG:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bw
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if iV != 0 {
		goto bH
	}
bI:
	m.StepsLeft = c - 1
	iX = Fn1948(m, l0, 8637760, dn, g, l+12, 1)
	a = m.M
	c = m.StepsLeft
	if iX == 0 {
		ai = bw
		goto t
	}
	iY = *(*int32)(unsafe.Add(a, uint32(h)))
	oc = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(iY-16))) = oc | -498216206336
	ai = 1
t:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i2
	m.G0 = l + 32
	t = ai
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bs + 3816
	do = *(*int32)(unsafe.Add(a, uint32(bs)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = do
	*(*int32)(unsafe.Add(a, uint32(do))) = P
	*(*int32)(unsafe.Add(a, uint32(bs)+3820)) = P
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bu + 3936
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dp
	*(*int32)(unsafe.Add(a, uint32(dp))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+3940)) = bt
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bv + 3816
	dq = *(*int32)(unsafe.Add(a, uint32(bv)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dq
	*(*int32)(unsafe.Add(a, uint32(dq))) = P
	*(*int32)(unsafe.Add(a, uint32(bv)+3820)) = P
	goto bG
bH:
	m.StepsLeft = c - 1
	iW = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if iW == 0 {
		ai = bw
		goto t
	}
	goto bI
L:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if cr&-4294967296 != -498216206336 {
		goto bJ
	}
	bK = b + 80
	aD = b + 72
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	dO = base.I32_wrap_i64(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[148])))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+396))
	bL = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ka
	dP = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j9
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kb
	dQ = b + 116
	dR = b + 128
	kc = *(*int32)(unsafe.Add(a, uint32(dO)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	dS = *(*int32)(unsafe.Add(a, uint32(ke)+20))
	if dS != 0 {
		goto bK
	}
bL:
	m.StepsLeft = c - 1
	kf = Fn6978(m, l0, aD, dR, dQ, bK)
	a = m.M
	c = m.StepsLeft
	kg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(kg))) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
	if kf == 0 {
		goto O
	}
bM:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+80))
	cs = ab & -4294967296
	if cs != -541165879296 {
		goto bN
	}
	D = base.B2i32(base.I32_wrap_i64(ab) != 0)
i:
	bU = b + 88
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[148])))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+1976))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(d1) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kQ
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kS
	d2 = b + 116
	d3 = b + 128
	kT = *(*int32)(unsafe.Add(a, uint32(d1)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	d4 = *(*int32)(unsafe.Add(a, uint32(kV)+20))
	if d4 != 0 {
		goto bO
	}
bP:
	m.StepsLeft = c - 1
	kW = Fn6978(m, l0, aD, d3, d2, bU)
	a = m.M
	c = m.StepsLeft
	kX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k0
	if kW == 0 {
		goto P
	}
bQ:
	aF = 1
	if l3 != aF {
		goto bR
	}
	ea = aF
bS:
	if D != 0 {
		goto bT
	}
	b1 = ea
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	if D != 0 {
		goto bV
	}
	eb = 11
bW:
	ec = 12
	fn = base.I64_extend_i32_u(b+120) | base.I64_extend_i32_u(b+ec)<<32
	ln = m.G0
	d = ln - 192
	m.G0 = d
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 8 | 4
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fo
	fp = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fp
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fp
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fo
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25380736
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	ed = 56
	aG = l0 + ed
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ee = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - -64
	E = l0 + ec
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = lq
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ee
	lr = *(*int32)(unsafe.Add(a, uint32(ee+ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(lr)+512))
	if ef != 0 {
		aH = ef
		goto Q
	}
	eg = 0
	m.StepsLeft = c - 1
	ls = Fn6632(m, l0, d+72, 64, 1)
	a = m.M
	c = m.StepsLeft
	if ls == eg {
		aH = eg
		goto Q
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)+72))
	lu = *(*int32)(unsafe.Add(a, uint32(lt+56)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+512))
	aH = lv
Q:
	lw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	lx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(lw))) = lx
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = E
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d + 168
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = eh
	if aH == 0 {
		goto bX
	}
	m.StepsLeft = c - 1
	U = Fn1976(m, l0, d+176, bU)
	a = m.M
	c = m.StepsLeft
	ly = *(*int32)(unsafe.Add(a, uint32(d)+168))
	lz = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lz
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	if U == 0 {
		goto bY
	}
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+4)))
	if lA&48 != 0 {
		goto R
	}
	lB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if lB == 25436536 {
		goto bZ
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ei)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	if lD == 25380976 {
		goto R
	}
	y = U
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(y)))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+4)))
	if lE&48 != 0 {
		goto b1
	}
	el = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if lF != 25437567 {
		goto b2
	}
	lG = *(*int32)(unsafe.Add(a, uint32(y&-1048576)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+672))
	lI = *(*int32)(unsafe.Add(a, uint32(ek)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	if lH == lJ {
		goto b3
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(el)+9)))
	if lK != 0 {
		F = 0
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if w == 0 {
		F = w
		goto c
	}
	b2 = w & -1048576
	lL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if lL != 0 {
		F = w
		goto c
	}
	em = b2 - -64
	lM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(em+int32(uint32(w)>>6)&16380-256)))))
	en = int32(uint32(w) >> 3)
	if int32(uint32(lM)>>(uint(en)%32))&1 != 0 {
		F = w
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	lN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo)+8))))
	if lN != 0 {
		goto b4
	}
	lO = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if lO == 1 {
		F = w
		goto c
	}
	ep = 1
	eq = en&131071 + ep
	lP = 0
	lQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(em+int32(uint32(eq)>>3)&32764-256)))))
	if int32(uint32(lQ)>>(uint(eq)%32))&ep == lP {
		F = w
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, w)
	a = m.M
	c = m.StepsLeft
	F = w
c:
	x = F
u:
	if x != 0 {
		goto b5
	}
b6:
	if x != 0 {
		goto b7
	}
	er = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, er, 1)
	a = m.M
	c = m.StepsLeft
	au = er
v:
	nC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nD
	m.G0 = d + 192
	if au == 0 {
		goto b8
	}
	nX = *(*int32)(unsafe.Add(a, uint32(h)))
	oK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(nX-16))) = oK | -498216206336
	t = aF
	goto a
aq:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 140
	ff = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 168
	aj = b + 120
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	of = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(i6-16))) = of
	i7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	cp = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(i7-8))) = cp
	if cp&-4294967296 != -498216206336 {
		goto D
	}
	by = base.I32_wrap_i64(cp)
	i8 = *(*int32)(unsafe.Add(a, uint32(by)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+6)))
	if jb&2 == 0 {
		goto D
	}
	fg = *(*int64)(unsafe.Add(a, uint32(B)))
	if fg&-4294967296 != -498216206336 {
		goto j
	}
	bz = base.I32_wrap_i64(fg)
	jc = *(*int32)(unsafe.Add(a, uint32(bz)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	ds = *(*int32)(unsafe.Add(a, uint32(jd)))
	if base.B2i32(ds != 25515568)&base.B2i32(ds != 25515592) != 0 {
		goto j
	}
	fh = *(*int64)(unsafe.Add(a, uint32(bz+16)))
	if fh&96 != 0 {
		goto j
	}
	dt = base.I32_wrap_i64(fh)
	if dt&128|base.B2i32(dt&7 == 6) != 0 {
		goto j
	}
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(bz+32))))
	if fi == 0 {
		goto j
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fi))+8)))
	if je&14 == 0 {
		goto D
	}
j:
	jf = *(*int32)(unsafe.Add(a, uint32(aj)))
	jg = *(*int32)(unsafe.Add(a, uint32(by+56)))
	du = *(*int32)(unsafe.Add(a, uint32(jg)+840))
	if du != 0 {
		goto b9
	}
	dv = by
ca:
	*(*int64)(unsafe.Add(a, uint32(jf-8))) = base.I64_extend_i32_u(dv) | -498216206336
D:
	m.StepsLeft = c - 1
	dw = Fn5155(m, l0, aj, 0, bx)
	a = m.M
	c = m.StepsLeft
	if dw != 0 {
		goto cb
	}
cc:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jj
	if dw == 0 {
		goto av
	}
	goto L
b9:
	dv = du
	goto ca
cb:
	jh = *(*int32)(unsafe.Add(a, uint32(aj)))
	og = *(*int64)(unsafe.Add(a, uint32(jh-16)))
	*(*int64)(unsafe.Add(a, uint32(dr))) = og
	goto cc
ar:
	dB = dA
	goto as
at:
	jx = *(*int32)(unsafe.Add(a, uint32(ak)))
	oj = *(*int64)(unsafe.Add(a, uint32(jx-16)))
	*(*int64)(unsafe.Add(a, uint32(dr))) = oj
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bC + 3816
	dE = *(*int32)(unsafe.Add(a, uint32(bC)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dE
	*(*int32)(unsafe.Add(a, uint32(dE))) = Q
	*(*int32)(unsafe.Add(a, uint32(bC)+3820)) = Q
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bE + 3936
	dF = *(*int32)(unsafe.Add(a, uint32(bE)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dF
	*(*int32)(unsafe.Add(a, uint32(dF))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE)+3940)) = bD
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bF + 3816
	dG = *(*int32)(unsafe.Add(a, uint32(bF)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dG
	*(*int32)(unsafe.Add(a, uint32(dG))) = Q
	*(*int32)(unsafe.Add(a, uint32(bF)+3820)) = Q
	goto aB
aC:
	m.StepsLeft = c - 1
	jJ = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if jJ == 0 {
		al = e
		goto n
	}
	goto aD
bJ:
	dH = 2
	if l3 == dH {
		goto cd
	}
	dI = 0
ce:
	if l3 == 1 {
		goto cf
	}
	dJ = dI
cg:
	jQ = m.G0
	C = jQ - 48
	m.G0 = C
	switch dJ {
	case 0:
		goto ch
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	case 4:
		goto cl
	case 5:
		goto cm
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8604345
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dI = dH
	goto ce
cf:
	dJ = 1
	goto cg
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if jT < 2 {
		am = e
		goto w
	}
	dK = b + 128
	m.StepsLeft = c - 1
	jU = Fn6741(m, l0, dK)
	a = m.M
	c = m.StepsLeft
	if jU == 0 {
		am = e
		goto w
	}
	R = l0 + 1128
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if R == jV {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jW
	bH = l0 + 1104
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bH == jX {
		goto cq
	}
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if R == jY {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	jZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if jZ != 0 {
		goto cu
	}
cv:
	m.StepsLeft = c - 1
	j1 = Fn1948(m, l0, 8637760, dK, g, b+116, 1)
	a = m.M
	c = m.StepsLeft
	if j1 == 0 {
		am = e
		goto w
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ol = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(j2-16))) = ol | -498216206336
	am = 1
w:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	t = am
	goto a
d:
	m.G0 = C + 48
	goto cn
ch:
	*(*int32)(unsafe.Add(a, uint32(C))) = 8407075
	m.StepsLeft = c - 1
	Fn1069(m, l0, 73, C)
	a = m.M
	c = m.StepsLeft
	goto d
cm:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 86, 0)
	a = m.M
	c = m.StepsLeft
	goto d
cl:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 685, 0)
	a = m.M
	c = m.StepsLeft
	goto d
ck:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 72, 0)
	a = m.M
	c = m.StepsLeft
	goto d
cj:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = 8401871
	m.StepsLeft = c - 1
	Fn1069(m, l0, 73, C+32)
	a = m.M
	c = m.StepsLeft
	goto d
ci:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 8469615
	m.StepsLeft = c - 1
	Fn1069(m, l0, 73, C+16)
	a = m.M
	c = m.StepsLeft
	goto d
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bG + 3816
	dL = *(*int32)(unsafe.Add(a, uint32(bG)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dL
	*(*int32)(unsafe.Add(a, uint32(dL))) = R
	*(*int32)(unsafe.Add(a, uint32(bG)+3820)) = R
	goto cp
cq:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bI + 3936
	dM = *(*int32)(unsafe.Add(a, uint32(bI)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dM
	*(*int32)(unsafe.Add(a, uint32(dM))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+3940)) = bH
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bJ + 3816
	dN = *(*int32)(unsafe.Add(a, uint32(bJ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dN
	*(*int32)(unsafe.Add(a, uint32(dN))) = R
	*(*int32)(unsafe.Add(a, uint32(bJ)+3820)) = R
	goto ct
cu:
	m.StepsLeft = c - 1
	j0 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if j0 == 0 {
		am = e
		goto w
	}
	goto cv
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if kr < 2 {
		aE = e
		goto E
	}
	dU = b + 128
	dV = b + 116
	m.StepsLeft = c - 1
	ks = Fn6741(m, l0, dU)
	a = m.M
	c = m.StepsLeft
	if ks == 0 {
		goto cw
	}
	S = l0 + 1128
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if S == kt {
		goto cx
	}
cy:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(dV))) = ku
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bN = l0 + 1104
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bN == kv {
		goto cz
	}
cA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if S == kw {
		goto cB
	}
cC:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = dZ
	kx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if kx == dZ {
		goto cD
	}
	m.StepsLeft = c - 1
	ky = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	bQ = ky
S:
	if bQ == 0 {
		aE = e
		goto E
	}
	m.StepsLeft = c - 1
	kz = Fn1948(m, l0, 8637760, dU, g, dV, 1)
	a = m.M
	c = m.StepsLeft
	if kz == 0 {
		aE = e
		goto E
	}
	kA = *(*int32)(unsafe.Add(a, uint32(h)))
	om = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(kA-16))) = om | -498216206336
	aE = 1
E:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kE
	t = aE
	goto a
cE:
	m.StepsLeft = c - 1
	kk = m.T0[dT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aD, dR, dQ, bK)
	a = m.M
	c = m.StepsLeft
	kl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	km = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(kl))) = km
	kn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(kn))) = ko
	if kk != 0 {
		goto bM
	}
	goto O
bK:
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if dT != 0 {
		goto cE
	}
	goto bL
cw:
	bQ = 0
	goto S
cx:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bM + 3816
	dW = *(*int32)(unsafe.Add(a, uint32(bM)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dW
	*(*int32)(unsafe.Add(a, uint32(dW))) = S
	*(*int32)(unsafe.Add(a, uint32(bM)+3820)) = S
	goto cy
cz:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bO + 3936
	dX = *(*int32)(unsafe.Add(a, uint32(bO)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dX
	*(*int32)(unsafe.Add(a, uint32(dX))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+3940)) = bN
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bP + 3816
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dY
	*(*int32)(unsafe.Add(a, uint32(dY))) = S
	*(*int32)(unsafe.Add(a, uint32(bP)+3820)) = S
	goto cC
cD:
	bQ = 1
	goto S
cF:
	if ab&-17179869184 == -532575944704 {
		D = 0
		goto i
	}
	if uint64(ab) <= 18446743528248705023 {
		goto cG
	}
	if cs == -485331304448 {
		D = 1
		goto i
	}
	ct = *(*int64)(unsafe.Add(a, uint32(bK)))
	cu = ct & -4294967296
	if cu != -493921239040 {
		goto cH
	}
cI:
	kN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ct))+4))
	d0 = base.B2i32(kN != 0)
cJ:
	D = d0
	goto i
bN:
	if cs != -515396075520 {
		goto cF
	}
	D = base.B2i32(base.I32_wrap_i64(ab) != 0)
	goto i
cG:
	fO = base.F64_reinterpret_i64(ab)
	fP = float64(0)
	D = base.F64_gt(fO, fP) | base.F64_lt(fO, fP)
	goto i
cK:
	bR = base.I32_wrap_i64(ct)
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+4)))
	if kF&48 != 0 {
		bT = bS
		goto T
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	if kH != 25437567 {
		bT = bS
		goto T
	}
	m.StepsLeft = c - 1
	kI = Fn5119(m, bR)
	a = m.M
	c = m.StepsLeft
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	bT = kJ
T:
	kK = *(*int32)(unsafe.Add(a, uint32(bT)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+4)))
	d0 = base.B2i32(kM&64 == 0)
	goto cJ
cH:
	if cu == -489626271744 {
		goto cI
	}
	if cu == -498216206336 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bV = 0
	k6 = m.G0
	n = k6 - 32
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l0 + 52
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = k7
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bV
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if k9 < 2 {
		an = bV
		goto x
	}
	d6 = n + 24
	m.StepsLeft = c - 1
	la = Fn6741(m, l0, d6)
	a = m.M
	c = m.StepsLeft
	if la == 0 {
		an = bV
		goto x
	}
	T = l0 + 1128
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if T == lb {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = lc
	bX = l0 + 1104
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bX == ld {
		goto cN
	}
cO:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	le = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if T == le {
		goto cP
	}
cQ:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = b0
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if lf != 0 {
		goto cR
	}
cS:
	m.StepsLeft = c - 1
	lh = Fn1948(m, l0, 8637760, d6, g, n+12, 1)
	a = m.M
	c = m.StepsLeft
	if lh == 0 {
		an = b0
		goto x
	}
	li = *(*int32)(unsafe.Add(a, uint32(h)))
	on = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(li-16))) = on | -498216206336
	an = 1
x:
	lj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(n)+16))
	lm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(ll))) = lm
	m.G0 = n + 32
	t = an
	goto a
cT:
	m.StepsLeft = c - 1
	k1 = m.T0[d5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aD, d3, d2, bU)
	a = m.M
	c = m.StepsLeft
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5
	if k1 != 0 {
		goto bQ
	}
	goto P
bO:
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if d5 != 0 {
		goto cT
	}
	goto bP
cL:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bW + 3816
	d7 = *(*int32)(unsafe.Add(a, uint32(bW)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = d7
	*(*int32)(unsafe.Add(a, uint32(d7))) = T
	*(*int32)(unsafe.Add(a, uint32(bW)+3820)) = T
	goto cM
cN:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bY + 3936
	d8 = *(*int32)(unsafe.Add(a, uint32(bY)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = d8
	*(*int32)(unsafe.Add(a, uint32(d8))) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+3940)) = bX
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bZ + 3816
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = d9
	*(*int32)(unsafe.Add(a, uint32(d9))) = T
	*(*int32)(unsafe.Add(a, uint32(bZ)+3820)) = T
	goto cQ
cR:
	m.StepsLeft = c - 1
	lg = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if lg == 0 {
		an = b0
		goto x
	}
	goto cS
bR:
	ea = 12
	goto bS
bT:
	b1 = aF
	goto bU
bV:
	eb = 10
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(E))) = eh
	au = 0
	goto v
bY:
	au = 0
	goto v
U:
	et = d + 48
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(et))) = fq
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = es
	lU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lU
	fr = -541165879296
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(b1) | fr
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(eb) | fr
	A = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aG
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = lW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 172
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 156
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = fq
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	ev = d + 180
	lX = *(*int32)(unsafe.Add(a, uint32(eu)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	m.StepsLeft = c - 1
	lZ = m.T0[lY].(func(*base.Module, int32, int32, int32, int32) int32)(m, eu, l0, ev, d+184)
	a = m.M
	c = m.StepsLeft
	if lZ == b3 {
		goto V
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if ew != 0 {
		goto cU
	}
	b4 = 0
cV:
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = -541165879296
	oo = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = op
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(d)+48)))
	if fs == 0 {
		goto cW
	}
	ft = fs | -498216206336
cX:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ft
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+184)))
	if fu == 0 {
		goto cY
	}
	fv = fu | -498216206336
cZ:
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = fv
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	if fw == 0 {
		goto c0
	}
	fx = fw | -498216206336
c1:
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = fx
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(d)+52)))
	if fy == 0 {
		goto c2
	}
	fz = fy | -498216206336
c3:
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = fz
	if b4 != 0 {
		goto c4
	}
	fA = -532575944704
c5:
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = fA
	ma = *(*int32)(unsafe.Add(a, uint32(d)+172))
	mb = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn))))
	if mc == 12 {
		goto c6
	}
c7:
	ex = d + 28
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fB = *(*int64)(unsafe.Add(a, uint32(p+16)))
	ey = base.I32_wrap_i64(fB)
	if ey&1 != 0 {
		goto c8
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	mm = *(*int32)(unsafe.Add(a, uint32(p)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	if eM != mo {
		goto b
	}
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(p+28))))
	if ov<<32 != -523986010112 {
		goto b
	}
	fE = *(*int64)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(fE&156 == 0) == 0 {
		goto c9
	}
da:
	fF = *(*int64)(unsafe.Add(a, uint32(d)+136))
	fG = fF & -4294967296
	if fG != -532575944704 {
		goto db
	}
	ms = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ms != 0 {
		goto b
	}
dc:
	mt = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if mt != 0 {
		goto b
	}
	oy = int64(*(*uint32)(unsafe.Add(a, uint32(d)+148)))
	if oy<<32 != -532575944704 {
		goto b
	}
	if fG == -532575944704 {
		goto dd
	}
	fH = 768
de:
	*(*int64)(unsafe.Add(a, uint32(p+16))) = (fE<<16|fB)&4294967039 | fH | -541165879296
	oz = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = oz
	ao = 1
	eN = d + 168
	eO = p + 24
	fI = *(*int64)(unsafe.Add(a, uint32(eO)))
	if uint64(fI) < 18446743571198377984 {
		goto k
	}
	ap = base.I32_wrap_i64(fI)
	aI = ap & -1048576
	mu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if mu != 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	mv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)+8))))
	if mv == 0 {
		goto k
	}
	mw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(ap)>>6)&16380-192)))))
	if int32(uint32(mw)>>(uint(int32(uint32(ap)>>3))%32))&1 != 0 {
		goto k
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	if mx == 1 {
		goto df
	}
dg:
	mC = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(ap&-4096)+4)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD<<2)+uint32(_consts[146])))
	m.StepsLeft = c - 1
	Fn3508(m, mC, ap, mE)
	a = m.M
	c = m.StepsLeft
k:
	cv = *(*int64)(unsafe.Add(a, uint32(eN)))
	*(*int64)(unsafe.Add(a, uint32(eO))) = cv
	if uint64(cv) < 18446743571198377984 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cv)&-1048576)))
	if q == 0 {
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if eP != p {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(ao) < uint32(V) {
		goto dh
	}
	mG = *(*int32)(unsafe.Add(a, uint32(q)+196))
	eR = mG + V
	if uint32(eR) < uint32(ao) {
		goto F
	}
	b8 = 2
	b9 = eR
di:
	if uint32(ao) < uint32(V) {
		goto dj
	}
	ca = V
dk:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = ca
	if uint32(b8) < uint32(b9) {
		goto dl
	}
	eS = b8
dm:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = eS - ca
dn:
	oA = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = oA
	aq = 4
	eT = p + 48
	fJ = *(*int64)(unsafe.Add(a, uint32(eT)))
	if uint64(fJ) < 18446743571198377984 {
		goto l
	}
	ar = base.I32_wrap_i64(fJ)
	aJ = ar & -1048576
	mM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if mM != 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	mN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)+8))))
	if mN == 0 {
		goto l
	}
	mO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ+int32(uint32(ar)>>6)&16380-192)))))
	if int32(uint32(mO)>>(uint(int32(uint32(ar)>>3))%32))&1 != 0 {
		goto l
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+16)))
	if mP == 1 {
		goto do
	}
dp:
	mU = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ar&-4096)+4)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV<<2)+uint32(_consts[146])))
	m.StepsLeft = c - 1
	Fn3508(m, mU, ar, mW)
	a = m.M
	c = m.StepsLeft
l:
	cw = *(*int64)(unsafe.Add(a, uint32(eN)))
	*(*int64)(unsafe.Add(a, uint32(eT))) = cw
	if uint64(cw) < 18446743571198377984 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cw)&-1048576)))
	if r == 0 {
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if eU != p {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if uint32(aq) < uint32(W) {
		goto dq
	}
	mY = *(*int32)(unsafe.Add(a, uint32(r)+196))
	eW = mY + W
	if uint32(eW) < uint32(aq) {
		goto G
	}
	cc = 5
	cd = eW
dr:
	if uint32(aq) < uint32(W) {
		goto ds
	}
	ce = W
dt:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = ce
	if uint32(cc) < uint32(cd) {
		goto du
	}
	eX = cc
dv:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = eX - ce
dw:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if m4&156 != 0 {
		goto dx
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+80)))
	if fK == 0 {
		goto dy
	}
	fL = fK | -498216206336
dz:
	fM = fL
dA:
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = fM
	as = 5
	eY = p + 56
	fN = *(*int64)(unsafe.Add(a, uint32(eY)))
	if uint64(fN) < 18446743571198377984 {
		goto m
	}
	at = base.I32_wrap_i64(fN)
	aK = at & -1048576
	m5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if m5 != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	m6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)+8))))
	if m6 == 0 {
		goto m
	}
	m7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK+int32(uint32(at)>>6)&16380-192)))))
	if int32(uint32(m7)>>(uint(int32(uint32(at)>>3))%32))&1 != 0 {
		goto m
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+16)))
	if m8 == 1 {
		goto dB
	}
dC:
	nd = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(at&-4096)+4)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne<<2)+uint32(_consts[146])))
	m.StepsLeft = c - 1
	Fn3508(m, nd, at, nf)
	a = m.M
	c = m.StepsLeft
m:
	cx = *(*int64)(unsafe.Add(a, uint32(d+168)))
	*(*int64)(unsafe.Add(a, uint32(eY))) = cx
	if uint64(cx) < 18446743571198377984 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cx)&-1048576)))
	if s == 0 {
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+188))
	if eZ != p {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if uint32(as) < uint32(X) {
		goto dD
	}
	nh = *(*int32)(unsafe.Add(a, uint32(s)+196))
	e1 = nh + X
	if uint32(e1) < uint32(as) {
		goto H
	}
	cg = 6
	ch = e1
dE:
	if uint32(as) < uint32(X) {
		goto dF
	}
	ci = X
dG:
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = ci
	if uint32(cg) < uint32(ch) {
		goto dH
	}
	e2 = cg
dI:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = e2 - ci
dJ:
	nn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e3 = nn + 16
	oC = *(*int64)(unsafe.Add(a, uint32(e3)))
	*(*int64)(unsafe.Add(a, uint32(e3))) = oC&4294967291 | -541165879292
	aM = 1
I:
	ny = *(*int32)(unsafe.Add(a, uint32(d)+156))
	nz = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	nB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nB
	au = aM
	goto v
R:
	es = U
	goto U
bZ:
	ej = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, ej, 1)
	a = m.M
	c = m.StepsLeft
	au = ej
	goto v
b1:
	x = y
	goto u
b2:
	x = y
	goto u
b3:
	x = y
	goto u
b4:
	m.StepsLeft = c - 1
	Fn3537(m, w)
	a = m.M
	c = m.StepsLeft
	x = w
	goto u
b5:
	if y != x {
		y = x
		goto b0
	}
	goto b6
b7:
	lR = *(*int32)(unsafe.Add(a, uint32(x)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	if lT == 25380976 {
		es = x
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = d - -64
	nq = m.G0
	u = nq - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = 0
	nr = 45
	*(*uint8)(unsafe.Add(a, uint32(u)+40)) = uint8(nr)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 0
	aL = u + 32
	m.StepsLeft = c - 1
	Y = Fn6851(m, l0, 25377664, 8637760, aL)
	a = m.M
	c = m.StepsLeft
	if Y != 0 {
		goto dK
	}
dL:
	m.G0 = u + 48
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = Y
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 168
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = e4
	if Y == 0 {
		goto dM
	}
	m.StepsLeft = c - 1
	nv = Fn1971(m, l0, ex, d+176)
	a = m.M
	c = m.StepsLeft
	nw = *(*int32)(unsafe.Add(a, uint32(d)+168))
	nx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	e5 = nv
	e6 = nx
	e7 = nw
dN:
	*(*int32)(unsafe.Add(a, uint32(e7))) = e6
	aM = e5
	goto I
V:
	no = *(*int32)(unsafe.Add(a, uint32(d)+172))
	np = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(no))) = np
	aM = b3
	goto I
cU:
	l4 = *(*int32)(unsafe.Add(a, uint32(ew+56)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	l8 = Fn6436(m, l7, l0, ev)
	a = m.M
	c = m.StepsLeft
	if l8 == 0 {
		goto V
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	b4 = l9
	goto cV
cW:
	ft = -532575944704
	goto cX
cY:
	fv = -532575944704
	goto cZ
c0:
	fx = -532575944704
	goto c1
c2:
	fz = -532575944704
	goto c3
c4:
	fA = base.I64_extend_i32_u(b4) | -498216206336
	goto c5
c6:
	md = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(fn)>>32)))))
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(md))))
	or = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = or&4294967167 | -541165879168
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = oq | -498216206336
	goto c7
c8:
	os = *(*int64)(unsafe.Add(a, uint32(d)+112))
	ot = *(*int64)(unsafe.Add(a, uint32(d)+120))
	if base.I32_wrap_i64(os|ot) != 0 {
		goto b
	}
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(d)+148)))
	if ou<<32 != -532575944704 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if b5 != 0 {
		goto dO
	}
dP:
	if ey&2 != 0 {
		goto dQ
	}
	eC = 40
dR:
	fD = *(*int64)(unsafe.Add(a, uint32(d - -64 + eC)))
	if fD&-4294967296 == -498216206336 {
		goto dS
	}
dT:
	m.StepsLeft = c - 1
	ml = Fn1970(m, l0, ex, d - -64)
	a = m.M
	c = m.StepsLeft
	aM = ml
	goto I
dO:
	me = *(*int32)(unsafe.Add(a, uint32(b5)))
	eA = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(eA)))
	if mf != 25380976 {
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b5+40)))
	if fC&-4294967296 != -498216206336 {
		goto W
	}
	eB = base.I32_wrap_i64(fC)
	if eB == 0 {
		goto W
	}
	mg = *(*int32)(unsafe.Add(a, uint32(eB+16)))
	if mg != 0 {
		goto b
	}
W:
	mh = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if mh != ez {
		goto b
	}
	goto dP
dQ:
	eC = 32
	goto dR
dS:
	eD = base.I32_wrap_i64(fD)
	mi = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(mi)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 25455664 {
		goto dU
	}
	b6 = eF
	eK = eE
dV:
	if b6 != 25515568 {
		goto dW
	}
dX:
	mk = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eL = mk
dY:
	if eL != ez {
		goto b
	}
	goto dT
dU:
	eG = eD
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG+16)))
	mj = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(mj)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if eJ == 25455664 {
		eG = eH
		goto dZ
	}
	b6 = eJ
	eK = eI
	goto dV
dW:
	if b6 != 25515592 {
		eL = 0
		goto dY
	}
	goto dX
c9:
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(d)+80)))
	if ow != 0 {
		goto b
	}
	goto da
db:
	mp = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	mq = *(*int32)(unsafe.Add(a, uint32(mp+56)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+12))
	if mr != base.I32_wrap_i64(fF) {
		goto b
	}
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(d)+112)))
	if ox == 0 {
		goto dc
	}
	goto b
dd:
	fH = 256
	goto de
df:
	my = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+68))
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA+172)))
	if mz != mB {
		goto k
	}
	goto dg
d0:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto dn
F:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if mH != 1 {
		goto e
	}
	mI = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if mI != 0 {
		goto e
	}
	if eP != 0 {
		goto d1
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = p
	mK = *(*int32)(unsafe.Add(a, uint32(q)+172))
	mL = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(mK) < uint32(mL) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, q, 21)
	a = m.M
	c = m.StepsLeft
	goto e
dh:
	eQ = 2
	if uint32(eQ) < uint32(V) {
		goto F
	}
	mF = *(*int32)(unsafe.Add(a, uint32(q)+196))
	b8 = eQ
	b9 = mF + V
	goto di
dj:
	ca = ao
	goto dk
dl:
	eS = b9
	goto dm
d1:
	m.StepsLeft = c - 1
	mJ = Fn1126(m, q+160, q+188)
	a = m.M
	c = m.StepsLeft
	if mJ == 0 {
		goto d0
	}
	goto d2
do:
	mQ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+68))
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS+172)))
	if mR != mT {
		goto l
	}
	goto dp
d3:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto dw
G:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if mZ != 1 {
		goto f
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if m0 != 0 {
		goto f
	}
	if eU != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = p
	m2 = *(*int32)(unsafe.Add(a, uint32(r)+172))
	m3 = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(m2) < uint32(m3) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3388(m, r, 21)
	a = m.M
	c = m.StepsLeft
	goto f
dq:
	eV = 5
	if uint32(eV) < uint32(W) {
		goto G
	}
	mX = *(*int32)(unsafe.Add(a, uint32(r)+196))
	cc = eV
	cd = mX + W
	goto dr
ds:
	ce = aq
	goto dt
du:
	eX = cd
	goto dv
d4:
	m.StepsLeft = c - 1
	m1 = Fn1126(m, r+160, r+188)
	a = m.M
	c = m.StepsLeft
	if m1 == 0 {
		goto d3
	}
	goto d5
dx:
	oB = *(*int64)(unsafe.Add(a, uint32(d)+128))
	fM = oB
	goto dA
dy:
	fL = -532575944704
	goto dz
dB:
	m9 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	na = *(*int32)(unsafe.Add(a, uint32(m9)+68))
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb+172)))
	if na != nc {
		goto m
	}
	goto dC
d6:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto dJ
H:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if ni != 1 {
		goto g
	}
	nj = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if nj != 0 {
		goto g
	}
	if eZ != 0 {
		goto d7
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = as
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = p
	nl = *(*int32)(unsafe.Add(a, uint32(s)+172))
	nm = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if uint32(nl) < uint32(nm) {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3388(m, s, 21)
	a = m.M
	c = m.StepsLeft
	goto g
dD:
	e0 = 6
	if uint32(e0) < uint32(X) {
		goto H
	}
	ng = *(*int32)(unsafe.Add(a, uint32(s)+196))
	cg = e0
	ch = ng + X
	goto dE
dF:
	ci = as
	goto dG
dH:
	e2 = ch
	goto dI
d7:
	m.StepsLeft = c - 1
	nk = Fn1126(m, s+160, s+188)
	a = m.M
	c = m.StepsLeft
	if nk == 0 {
		goto d6
	}
	goto d8
dK:
	ns = *(*int32)(unsafe.Add(a, uint32(z)+16))
	oD = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = oE
	nt = *(*int32)(unsafe.Add(a, uint32(z)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(z)+56))
	oF = *(*int64)(unsafe.Add(a, uint32(z)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(z)+80))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = oG
	m.StepsLeft = c - 1
	Fn2035(m, Y, ns, aL, u+24, nt, nu, u+16, u+8)
	a = m.M
	c = m.StepsLeft
	oH = int64(*(*uint32)(unsafe.Add(a, uint32(z)+24)))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = oH | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, Y, 9, aL)
	a = m.M
	c = m.StepsLeft
	oI = *(*int64)(unsafe.Add(a, uint32(z)+64))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = oI
	m.StepsLeft = c - 1
	Fn1121(m, Y, 10, aL)
	a = m.M
	c = m.StepsLeft
	goto dL
dM:
	e5 = 0
	e6 = e4
	e7 = E
	goto dN
b8:
	if l3 == 1 {
		goto X
	}
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(D^1 == 0)|base.B2i32(nE < 2) != 0 {
		goto X
	}
	m.StepsLeft = c - 1
	nF = Fn6703(m, l0, H)
	a = m.M
	c = m.StepsLeft
X:
	cj = 0
	nG = m.G0
	o = nG - 32
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l0 + 52
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = nH
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cj
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if nJ < 2 {
		av = cj
		goto y
	}
	e8 = o + 24
	m.StepsLeft = c - 1
	nK = Fn6741(m, l0, e8)
	a = m.M
	c = m.StepsLeft
	if nK == 0 {
		av = cj
		goto y
	}
	Z = l0 + 1128
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Z == nL {
		goto d9
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = nM
	cl = l0 + 1104
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if cl == nN {
		goto eb
	}
ec:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Z == nO {
		goto ed
	}
ee:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = co
	nP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if nP != 0 {
		goto ef
	}
Y:
	m.StepsLeft = c - 1
	nR = Fn1948(m, l0, 8637760, e8, g, o+12, 1)
	a = m.M
	c = m.StepsLeft
	if nR == 0 {
		av = co
		goto y
	}
	nS = *(*int32)(unsafe.Add(a, uint32(h)))
	oJ = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(nS-16))) = oJ | -498216206336
	av = 1
y:
	nT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nW
	m.G0 = o + 32
	t = av
	goto a
d9:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ck + 3816
	e9 = *(*int32)(unsafe.Add(a, uint32(ck)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = e9
	*(*int32)(unsafe.Add(a, uint32(e9))) = Z
	*(*int32)(unsafe.Add(a, uint32(ck)+3820)) = Z
	goto ea
eb:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = cm + 3936
	fa = *(*int32)(unsafe.Add(a, uint32(cm)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = fa
	*(*int32)(unsafe.Add(a, uint32(fa))) = cl
	*(*int32)(unsafe.Add(a, uint32(cm)+3940)) = cl
	goto ec
ed:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = cn + 3816
	fb = *(*int32)(unsafe.Add(a, uint32(cn)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = fb
	*(*int32)(unsafe.Add(a, uint32(fb))) = Z
	*(*int32)(unsafe.Add(a, uint32(cn)+3820)) = Z
	goto ee
ef:
	m.StepsLeft = c - 1
	nQ = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if nQ == 0 {
		av = co
		goto y
	}
	goto Y
	goto Y
}
